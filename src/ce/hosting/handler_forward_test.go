package hosting_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/authwall"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/redirects"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user"
	"github.com/stormkit-io/stormkit-io/src/ce/hosting"
	jobs "github.com/stormkit-io/stormkit-io/src/ce/workerserver"
	"github.com/stormkit-io/stormkit-io/src/ee/api/analytics"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/pool"
	"github.com/stormkit-io/stormkit-io/src/lib/rediscache"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gopkg.in/guregu/null.v3"
)

type HandlerForwardSuite struct {
	suite.Suite

	mockClient  *mocks.ClientInterface
	mockRequest *mocks.RequestInterface
	host        *hosting.Host
	tmpDir      string
	adminConfig *admin.InstanceConfig
}

func (s *HandlerForwardSuite) SetupSuite() {
	tmpDir, err := os.MkdirTemp("", "tmp-test-handler-forward-")

	if err != nil {
		panic(err)
	}

	s.tmpDir = tmpDir
}

func (s *HandlerForwardSuite) BeforeTest(_, _ string) {
	rds := rediscache.Client()
	rds.Del(context.Background(), s.mockImageKey())
	rds.Del(context.Background(), "1-/image.jpg") // This is the max image variant

	// Drain any artifacts goroutines still running from a previous test before
	// swapping in a fresh Batcher, otherwise a leaked push lands in this test's
	// buffer and pollutes Items(0).
	hosting.WaitArtifacts()

	hosting.ResetBatcher(pool.New(
		pool.WithSize(1000),
		pool.WithFlushInterval(time.Hour),
		pool.WithFlusher(pool.FlusherFunc(func(items []any) {})),
	))

	s.mockClient = &mocks.ClientInterface{}
	s.mockRequest = &mocks.RequestInterface{}

	integrations.SetDefaultClient(s.mockClient)

	utils.NewUnix = factory.MockNewUnix
	shttp.DefaultRequest = s.mockRequest

	s.host = &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/static/index.js": {FileName: "/static/index.js"},
			},
			Redirects: []deploy.Redirect{
				{From: "/_nuxt/*", To: "/*", Assets: true},
				{From: "stormkit.io", To: "www.stormkit.io", Status: 301},
				{From: "staging.stormkit.io", To: "www.stormkit.io/*", Status: 301},
				{From: "/docs/configuration/*", To: "/docs/configuration", Status: 300},
				{From: "/old-blog/*", To: "/new-blog/*", Status: 300},
				{From: "/invalid-(url/*", To: "/invalid", Status: 300},
				{From: "/match", To: "", Status: 300},
				{From: "/test", To: "/static/index.js", Assets: true},
				{From: "/*/metrics/*/metric", To: "/$1/charts/$2/chart", Status: 302},
				{From: "/*/metrics", To: "/$1/charts", Status: 302},
				{From: "/*/metrics/?*", To: "/$1/charts/$2", Status: 302},
				{From: "/api/v1/*", To: "https://test-api.example.com/api/v1/$1"},
				{From: "/api/v2/*", To: "https://test-api.example.com/api/v2/$1", Status: 200},
			},
		},
	}

	// Required for snippet injections and analytics
	admin.SetMockLicense()
}

func (s *HandlerForwardSuite) AfterTest(_, _ string) {
	admin.ResetMockLicense()
	hosting.QueueName = jobs.HostingQueueName
	hosting.SetLocalProxyAddr("")
	hosting.ResetFetchConfigFn()

	if s.adminConfig != nil {
		admin.SetConfig(s.adminConfig)
		s.adminConfig = nil
	}
	config.Get().TrustProxyHeaders = false
}

func (s *HandlerForwardSuite) TearDownSuite() {
	if strings.Contains(s.tmpDir, os.TempDir()) {
		os.RemoveAll(s.tmpDir)
	}

	utils.NewUnix = factory.OriginalNewUnix
	shttp.DefaultRequest = nil
	integrations.SetDefaultClient(nil)
}

func (s *HandlerForwardSuite) newRequest(host *hosting.Host, path string, headers ...http.Header) *hosting.RequestContext {
	var h http.Header

	if len(headers) > 0 {
		h = headers[0]
	} else {
		h = make(http.Header)
	}

	pieces := strings.Split(path, "?")
	path = pieces[0]
	query := ""

	if len(pieces) > 1 {
		query = pieces[1]
	}

	rq := &hosting.RequestContext{
		Host: host,
		RequestContext: shttp.NewRequestContext(&http.Request{
			Header: h,
			URL: &url.URL{
				Host:     host.Name,
				Path:     path,
				RawQuery: query,
				RawPath:  strings.Split(strings.Split(path, "?")[0], "#")[0],
			},
		}),
	}

	rq.OriginalPath = path
	rq.OriginalQuery = query

	return rq
}

func (s *HandlerForwardSuite) Test_InjectingHeaders_XRobotsTag() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Hello world"),
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/some/url/index.html": {FileName: "/some/url/index.html"},
			},
		},
		IsStormkitSubdomain: true,
	}

	req := s.newRequest(host, "/some/url")
	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("1", res.Headers.Get("x-sk-version"))
	s.Equal("noindex", res.Headers.Get("x-robots-tag"))

	// Now try with a pre-existing x-robots-tag header
	host.Config.StaticFiles["/some/url/index.html"].Headers = map[string]string{
		"x-robots-tag": "index, follow",
	}

	req = s.newRequest(host, "/some/url")
	res = hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("1", res.Headers.Get("x-sk-version"))
	s.Equal("index, follow", res.Headers.Get("x-robots-tag"))

	// Now try with a non stormkit subdomain
	host.IsStormkitSubdomain = false
	host.Config.StaticFiles["/some/url/index.html"].Headers = nil

	req = s.newRequest(host, "/some/url")
	res = hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("1", res.Headers.Get("x-sk-version"))
	s.Equal("", res.Headers.Get("x-robots-tag"))
}

func (s *HandlerForwardSuite) Test_ServeStatic_Success() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			EnvID:           types.ID(1),
			StorageLocation: "local:/deployments/deployment-1",
			StaticFiles: appconf.StaticFileConfig{
				"/blog/index.html": &appconf.StaticFile{
					FileName: "/blog/index.html",
					Headers: map[string]string{
						"X-Message":    "Hello-World",
						"content-type": "text/html; charset=utf-8",
					},
				},
			},
		},
	}

	req := s.newRequest(host, "/blog")

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "local:/deployments/deployment-1",
		FileName:     "/blog/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Hello world"),
	}, nil)

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal([]byte("Hello world"), res.Data)
	s.Equal("text/html; charset=utf-8", res.Headers.Get("content-type"))
	s.Equal("Hello-World", res.Headers.Get("x-message"))
}

// staticHost returns a host whose deployment lists /blog/index.html.
func (s *HandlerForwardSuite) staticHost() *hosting.Host {
	return &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			EnvID:           types.ID(1),
			StorageLocation: "local:/deployments/deployment-1",
			StaticFiles: appconf.StaticFileConfig{
				"/blog/index.html": &appconf.StaticFile{FileName: "/blog/index.html"},
			},
		},
	}
}

// Test_ServeStatic_RepeatedSlashes verifies that a directory index is still
// found when the request path repeats a slash.
func (s *HandlerForwardSuite) Test_ServeStatic_RepeatedSlashes() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "local:/deployments/deployment-1",
		FileName:     "/blog/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{Content: []byte("Hello world")}, nil)

	res := hosting.HandlerForward(s.newRequest(s.staticHost(), "/blog//"))

	s.Equal(http.StatusOK, res.Status)
	s.Equal([]byte("Hello world"), res.Data)
}

// Test_ServeStatic_MissingFromStorage verifies that a listed file storage does
// not serve, such as a symlink leading outside the deployment, is a 404 and
// not an empty page.
func (s *HandlerForwardSuite) Test_ServeStatic_MissingFromStorage() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "local:/deployments/deployment-1",
		FileName:     "/blog/index.html",
		DeploymentID: types.ID(1),
	}).Return(nil, nil)

	res := hosting.HandlerForward(s.newRequest(s.staticHost(), "/blog"))

	s.Equal(http.StatusNotFound, res.Status)
	s.NotEmpty(res.Data)
}

// Test_ServeStatic_DotSegments verifies that request paths are matched as
// written: one with "." or ".." segments is never resolved into a file name.
func (s *HandlerForwardSuite) Test_ServeStatic_DotSegments() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			EnvID:           types.ID(1),
			StorageLocation: "local:/deployments/deployment-1",
			StaticFiles: appconf.StaticFileConfig{
				"/blog/index.html": &appconf.StaticFile{FileName: "/blog/index.html"},
			},
		},
	}

	for _, requestPath := range []string{"/blog/x/..", "/blog/.", "/x/../blog"} {
		res := hosting.HandlerForward(s.newRequest(host, requestPath))

		s.Equal(http.StatusNotFound, res.Status, requestPath)
	}

	s.mockClient.AssertNotCalled(s.T(), "GetFile", mock.Anything)
}

func (s *HandlerForwardSuite) Test_ServeDynamic_ServerCmd() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:     types.ID(1),
			EnvID:            types.ID(1),
			AppID:            types.ID(2),
			FunctionLocation: "local:my-function/10",
			ServerCmd:        "node index.js",
			APIPathPrefix:    "/my/prefix",
		},
	}

	req := s.newRequest(host, "/some/url")

	returnHeaders := make(http.Header)
	returnHeaders.Add("content-type", "text")

	s.mockClient.On("Invoke", mock.MatchedBy(func(args integrations.InvokeArgs) bool {
		s.Equal("www.stormkit.io", args.HostName)
		s.Equal("local:my-function/10", args.ARN)
		s.Equal("node index.js", args.Command)
		s.Equal("/some/url", args.URL.Path)
		s.Equal("/my/prefix", args.Context["apiPrefix"])
		s.Equal(types.ID(2), args.AppID)
		s.Equal(types.ID(1), args.EnvID)
		s.Equal(types.ID(1), args.DeploymentID)
		s.NotNil(args.QueueLog)
		s.True(args.CaptureLogs)
		return true
	})).Return(&integrations.InvokeResult{
		Headers:    returnHeaders,
		StatusCode: http.StatusCreated,
		Body:       []byte(`Hello World`),
	}, nil)

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusCreated, res.Status)
	s.Equal([]byte("Hello World"), res.Data)
	s.Equal("text", res.Headers.Get("content-type"))
	s.Equal("1", res.Headers.Get("x-sk-version"))
}

type forwardedForParams struct {
	remoteAddr string
	headers    http.Header
}

// forwardedFor serves a request through the server app and returns the
// X-Forwarded-For and X-Real-IP the app was given.
func (s *HandlerForwardSuite) forwardedFor(p forwardedForParams) (string, string) {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:     types.ID(1),
			FunctionLocation: "local:my-function/10",
			ServerCmd:        "node index.js",
		},
	}

	req := s.newRequest(host, "/", p.headers)
	req.Request.RemoteAddr = p.remoteAddr

	var forwardedFor, realIP string

	s.mockClient.On("Invoke", mock.MatchedBy(func(args integrations.InvokeArgs) bool {
		forwardedFor = args.Headers.Get("X-Forwarded-For")
		realIP = args.Headers.Get("X-Real-IP")
		return true
	})).Return(&integrations.InvokeResult{StatusCode: http.StatusOK}, nil).Once()

	hosting.HandlerForward(req)

	return forwardedFor, realIP
}

// Test_ServeDynamic_ForwardsVisitorIP verifies that the app sees the
// visitor's address from the connection, whatever the visitor claimed.
func (s *HandlerForwardSuite) Test_ServeDynamic_ForwardsVisitorIP() {
	config.Get().TrustProxyHeaders = false

	xff, realIP := s.forwardedFor(forwardedForParams{
		remoteAddr: "203.0.113.5:4321",
		headers:    http.Header{"X-Forwarded-For": {"6.6.6.6"}, "X-Real-Ip": {"6.6.6.6"}},
	})

	s.Equal("203.0.113.5", xff)
	s.Equal("203.0.113.5", realIP)

	xff, realIP = s.forwardedFor(forwardedForParams{remoteAddr: "[2001:db8::1]:4321", headers: http.Header{}})

	s.Equal("2001:db8::1", xff)
	s.Empty(realIP, "not added when the visitor sent none")
}

// Test_ServeDynamic_ForwardsVisitorIPBehindProxy verifies that behind a
// trusted proxy the app gets the client the proxy saw, not the chain with the
// address the visitor wrote at its start.
func (s *HandlerForwardSuite) Test_ServeDynamic_ForwardsVisitorIPBehindProxy() {
	config.Get().TrustProxyHeaders = true

	xff, _ := s.forwardedFor(forwardedForParams{
		remoteAddr: "10.0.0.2:4321",
		headers:    http.Header{"X-Forwarded-For": {"6.6.6.6, 203.0.113.5"}},
	})

	s.Equal("203.0.113.5", xff)

	xff, realIP := s.forwardedFor(forwardedForParams{
		remoteAddr: "10.0.0.2:4321",
		headers:    http.Header{"X-Forwarded-For": {"not-an-ip"}, "X-Real-Ip": {"not-an-ip"}},
	})

	s.Empty(xff, "a value that is not an IP is dropped")
	s.Empty(realIP)
}

func (s *HandlerForwardSuite) Test_CustomHeaders_AppliedToDynamic() {
	customHeaders, err := deploy.ParseHeaders("/api/*\nAccess-Control-Allow-Origin: *\nX-Custom: yes")
	s.NoError(err)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:     types.ID(1),
			EnvID:            types.ID(1),
			AppID:            types.ID(2),
			FunctionLocation: "local:my-function/10",
			ServerCmd:        "node index.js",
			CustomHeaders:    customHeaders,
		},
	}

	req := s.newRequest(host, "/api/users")

	s.mockClient.On("Invoke", mock.Anything).Return(&integrations.InvokeResult{
		Headers:    http.Header{"Content-Type": []string{"application/json"}},
		StatusCode: http.StatusOK,
		Body:       []byte(`{}`),
	}, nil)

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("*", res.Headers.Get("Access-Control-Allow-Origin"))
	s.Equal("yes", res.Headers.Get("X-Custom"))
	s.Equal("application/json", res.Headers.Get("Content-Type"))
}

func (s *HandlerForwardSuite) Test_CustomHeaders_AppliedToStatic() {
	customHeaders, err := deploy.ParseHeaders("/*\nX-Frame-Options: DENY")
	s.NoError(err)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			EnvID:           types.ID(1),
			StorageLocation: "local:/deployments/deployment-1",
			StaticFiles: appconf.StaticFileConfig{
				"/blog/index.html": &appconf.StaticFile{
					FileName: "/blog/index.html",
					Headers: map[string]string{
						"content-type": "text/html; charset=utf-8",
					},
				},
			},
			CustomHeaders: customHeaders,
		},
	}

	req := s.newRequest(host, "/blog")

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "local:/deployments/deployment-1",
		FileName:     "/blog/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Hello world"),
	}, nil)

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("DENY", res.Headers.Get("X-Frame-Options"))
}

func (s *HandlerForwardSuite) Test_CustomHeaders_EmptyValueDeletes() {
	customHeaders, err := deploy.ParseHeaders("/*\n!X-Powered-By")
	s.NoError(err)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:     types.ID(1),
			EnvID:            types.ID(1),
			AppID:            types.ID(2),
			FunctionLocation: "local:my-function/10",
			ServerCmd:        "node index.js",
			CustomHeaders:    customHeaders,
		},
	}

	req := s.newRequest(host, "/")

	returnHeaders := make(http.Header)
	returnHeaders.Set("Content-Type", "text/html")
	returnHeaders.Set("X-Powered-By", "Express")

	s.mockClient.On("Invoke", mock.Anything).Return(&integrations.InvokeResult{
		Headers:    returnHeaders,
		StatusCode: http.StatusOK,
		Body:       []byte(``),
	}, nil)

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	_, present := res.Headers["X-Powered-By"]
	s.False(present, "X-Powered-By should be removed, not emitted with empty value")
}

func (s *HandlerForwardSuite) Test_CustomHeaders_AppliedToMiddlewareResponse() {
	// Verifies headers apply to responses returned by middlewares
	// (e.g. WithRedirect) that short-circuit before Handle() runs.
	customHeaders, err := deploy.ParseHeaders("/old\nX-Custom: yes")
	s.NoError(err)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID: types.ID(1),
			EnvID:        types.ID(1),
			Redirects: []redirects.Redirect{
				{From: "/old", To: "/new", Status: 301},
			},
			CustomHeaders: customHeaders,
		},
	}

	req := s.newRequest(host, "/old")
	res := hosting.HandlerForward(req)

	s.Equal(http.StatusMovedPermanently, res.Status)
	s.Equal("yes", res.Headers.Get("X-Custom"))
}

func (s *HandlerForwardSuite) Test_CustomHeaders_LocationDoesNotMatch() {
	customHeaders, err := deploy.ParseHeaders("/api/*\nX-Custom: yes")
	s.NoError(err)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Request: &shttp.RequestContext{
			Request: &http.Request{},
		},
		Config: &appconf.Config{
			DeploymentID:     types.ID(1),
			EnvID:            types.ID(1),
			AppID:            types.ID(2),
			FunctionLocation: "local:my-function/10",
			ServerCmd:        "node index.js",
			CustomHeaders:    customHeaders,
		},
	}

	req := s.newRequest(host, "/not-api/users")

	s.mockClient.On("Invoke", mock.Anything).Return(&integrations.InvokeResult{
		Headers:    http.Header{"Content-Type": []string{"application/json"}},
		StatusCode: http.StatusOK,
		Body:       []byte(`{}`),
	}, nil)

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("", res.Headers.Get("X-Custom"))
}

func (s *HandlerForwardSuite) Test_Redirects_Rewrite() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location: "aws:my-bucket/my-key-prefix",
		FileName: "/static/index.js",
	}).Return(&integrations.GetFileResult{
		Content: []byte("Hello world"),
	}, nil)

	req := s.newRequest(s.host, "/_nuxt/static/index.js")
	res := hosting.HandlerForward(req)

	s.Nil(res.Redirect)
	s.Equal("/static/index.js", req.URL().Path)
	s.Equal(http.StatusOK, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_Rewrite_WithParams() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location: "aws:my-bucket/my-key-prefix",
		FileName: "/static/index.js",
	}).Return(&integrations.GetFileResult{
		Content: []byte("Hello world"),
	}, nil)

	req := s.newRequest(s.host, "/test?name=savas&surname=vedova")
	res := hosting.HandlerForward(req)

	s.Equal("/static/index.js", req.URL().Path)
	s.Equal("name=savas&surname=vedova", req.URL().RawQuery)
	s.Equal(http.StatusOK, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_MultipleEndpointsToSingleEndpoint() {
	req := s.newRequest(s.host, "/docs/configuration/deployments/nuxt")
	res := hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/docs/configuration", *res.Redirect)
	s.Equal(300, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_RewriteAndRedirectWithQueryParams() {
	req := s.newRequest(s.host, "/old-blog/post-1?sk=1")
	res := hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/new-blog/post-1?sk=1", *res.Redirect)
	s.Equal(300, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_DomainRewrite() {
	s.host.Name = "stormkit.io"
	req := s.newRequest(s.host, "/some-url/with?query=string")
	res := hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/some-url/with?query=string", *res.Redirect)
	s.Equal(301, res.Status)

	s.host.Name = "staging.stormkit.io"
	req = s.newRequest(s.host, "/some-url/with?query=string")
	res = hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/some-url/with?query=string", *res.Redirect)
	s.Equal(301, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_NoMatchURL() {
	req := s.newRequest(s.host, "/docs/config/deployments")
	res := hosting.HandlerForward(req)

	s.Equal("/docs/config/deployments", req.URL().Path)
	s.Equal(http.StatusNotFound, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_MatchWithNoToStatement() {
	// Testing match with no `To` statement
	req := s.newRequest(s.host, "/match")
	res := hosting.HandlerForward(req)

	s.Equal("/match", req.URL().Path)
	s.Equal(http.StatusNotFound, res.Status)
}

// func (s *HandlerForwardSuite) Test_Redirects_APIUrl_WithAPILocation() {
// 	s.host.Config.APILocation = "aws:function:location/41"
// 	s.host.Config.APIPathPrefix = "/api"
// 	s.host.Config.Redirects = []deploy.Redirect{{
// 		From: "/*", To: "/index.html", Status: 300,
// 	}}

// 	s.mockServerlessFn.On("Invoke", mock.MatchedBy(func(_args integrations.AWSInvokeArgs) bool {
// 		return _args.FunctionName == "function:location" && _args.FunctionVersion == "41"
// 	})).Return(&integrations.InvokeResult{
// 		Payload: []byte(`{"statusCode":201,"body":"Hello World","headers":{"content-type":"text"}}`),
// 	}, nil)

// 	req := s.newRequest(s.host, "/api/user/delete")
// 	res := hosting.HandlerForward(req)

// 	s.Nil(res.Redirect)

// 	s.Equal("/api/user/delete", req.URL().Path)
// 	s.Equal(http.StatusCreated, res.Status)
// 	s.host.Config.APILocation = ""
// }

func (s *HandlerForwardSuite) Test_Redirects_APIUrl_WithoutAPILocation() {
	s.host.Config.Redirects = []deploy.Redirect{{
		From: "/*", To: "/index.html", Status: 300,
	}}

	req := s.newRequest(s.host, "/api/user/delete")
	res := hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/index.html", *res.Redirect)
	s.Equal(300, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_RegexpToPattern() {
	// Test regexp `to` pattern
	req := s.newRequest(s.host, "/stormkitio/metrics")
	res := hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/stormkitio/charts", *res.Redirect)
	s.Equal(302, res.Status)

	req = s.newRequest(s.host, "/stormkitio/metrics/4391919/metric")
	res = hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/stormkitio/charts/4391919/chart", *res.Redirect)
	s.Equal(302, res.Status)

	req = s.newRequest(s.host, "/stormkitio/metrics/4391919")
	res = hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/stormkitio/charts/4391919", *res.Redirect)
	s.Equal(302, res.Status)
}

func (s *HandlerForwardSuite) Test_Redirects_RedirectingToDifferentDomain_ProxyWithStatus() {
	req := s.newRequest(s.host, "/api/v2/my-endpoint")
	req.Body = io.NopCloser(strings.NewReader("my-payload"))

	s.mockRequest.On("URL", "https://test-api.example.com/api/v2/my-endpoint").Return(s.mockRequest).Once()
	s.mockRequest.On("Method", "").Return(s.mockRequest).Once()
	s.mockRequest.On("Headers", shttp.HeadersFromMap(map[string]string{"X-Stormkit-Proxy-Hops": "1"})).Return(s.mockRequest).Once()
	s.mockRequest.On("Stream", req.Body, int64(0)).Return(s.mockRequest).Once()
	s.mockRequest.On("Do").Return(&shttp.HTTPResponse{
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("my-response")),
			Header:     make(http.Header),
		},
	}, nil).Once()

	res := hosting.HandlerForward(req)
	data, ok := res.Data.([]byte)

	s.Nil(res.Redirect)
	s.True(ok)
	s.Equal([]byte("my-response"), data)
	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
}

func (s *HandlerForwardSuite) Test_Redirects_RedirectingToDifferentDomain_ProxyWithContentLength() {
	req := s.newRequest(s.host, "/api/v2/my-endpoint")
	req.Body = io.NopCloser(strings.NewReader("my-payload"))
	req.ContentLength = int64(len("my-payload"))

	s.mockRequest.On("URL", "https://test-api.example.com/api/v2/my-endpoint").Return(s.mockRequest).Once()
	s.mockRequest.On("Method", "").Return(s.mockRequest).Once()
	s.mockRequest.On("Headers", shttp.HeadersFromMap(map[string]string{"X-Stormkit-Proxy-Hops": "1"})).Return(s.mockRequest).Once()
	s.mockRequest.On("Stream", req.Body, int64(10)).Return(s.mockRequest).Once()
	s.mockRequest.On("Do").Return(&shttp.HTTPResponse{
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("my-response")),
			Header:     make(http.Header),
		},
	}, nil).Once()

	res := hosting.HandlerForward(req)
	data, ok := res.Data.([]byte)

	s.Nil(res.Redirect)
	s.True(ok)
	s.Equal([]byte("my-response"), data)
	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
}

func (s *HandlerForwardSuite) Test_Redirects_RedirectingToDifferentDomain_ProxyWithoutStatus() {
	req := s.newRequest(s.host, "/api/v1/my-endpoint/")
	req.Body = io.NopCloser(strings.NewReader("my-payload"))

	s.mockRequest.On("URL", "https://test-api.example.com/api/v1/my-endpoint/").Return(s.mockRequest).Once()
	s.mockRequest.On("Method", "").Return(s.mockRequest).Once()
	s.mockRequest.On("Headers", shttp.HeadersFromMap(map[string]string{"X-Stormkit-Proxy-Hops": "1"})).Return(s.mockRequest).Once()
	s.mockRequest.On("Stream", req.Body, int64(0)).Return(s.mockRequest).Once()
	s.mockRequest.On("Do").Return(&shttp.HTTPResponse{
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("my-response")),
			Header:     make(http.Header),
		},
	}, nil).Once()

	res := hosting.HandlerForward(req)
	data, ok := res.Data.([]byte)

	s.Nil(res.Redirect)
	s.True(ok)
	s.Equal([]byte("my-response"), data)
	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
}

// mockProxyCall sets up the request mock for a proxied GET to target.
func (s *HandlerForwardSuite) mockProxyCall(req *hosting.RequestContext, target string) {
	s.mockRequest.On("URL", target).Return(s.mockRequest).Once()
	s.mockRequest.On("Method", "").Return(s.mockRequest).Once()
	s.mockRequest.On("Headers", shttp.HeadersFromMap(map[string]string{"X-Stormkit-Proxy-Hops": "1"})).Return(s.mockRequest).Once()
	s.mockRequest.On("Stream", req.Body, int64(0)).Return(s.mockRequest).Once()
	s.mockRequest.On("Do").Return(&shttp.HTTPResponse{
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("my-response")),
			Header:     make(http.Header),
		},
	}, nil).Once()
}

// servedHosts makes the config lookup report the given host names as served
// by this instance, each with the given config.
func (s *HandlerForwardSuite) servedHosts(confs map[string]*appconf.Config) {
	hosting.SetFetchConfigFn(func(name string) ([]*appconf.Config, error) {
		if c, ok := confs[name]; ok {
			return []*appconf.Config{c}, nil
		}

		return nil, nil
	})
}

// localDial turns on local dialling with stormkit.dev as the dev domain.
func (s *HandlerForwardSuite) localDial() {
	original := admin.MustConfig().Clone()
	s.adminConfig = &original

	cnf := original.Clone()
	cnf.DomainConfig = &admin.DomainConfig{Dev: "https://stormkit.dev"}
	admin.SetConfig(&cnf)

	hosting.SetLocalProxyAddr("127.0.0.1:8443")
}

// proxyRule adds a proxy rule from /<prefix>/* to target and returns a request
// that matches it.
func (s *HandlerForwardSuite) proxyRule(prefix, target string) *hosting.RequestContext {
	s.host.Config.Redirects = append(s.host.Config.Redirects, deploy.Redirect{
		From: "/" + prefix + "/*", To: target + "/$1", Status: 200, Assets: true,
	})

	req := s.newRequest(s.host, "/"+prefix+"/img.png")
	req.Body = io.NopCloser(strings.NewReader(""))

	return req
}

// Test_Redirects_ProxyToDevDomain_DialsLocally verifies a proxy rule whose
// target is a dev domain served here is dialled on the local address.
func (s *HandlerForwardSuite) Test_Redirects_ProxyToDevDomain_DialsLocally() {
	s.localDial()
	s.servedHosts(map[string]*appconf.Config{"landing.stormkit.dev": {DeploymentID: 1}})

	req := s.proxyRule("landing", "https://landing.stormkit.dev")

	s.mockProxyCall(req, "https://landing.stormkit.dev/img.png")
	s.mockRequest.On("DialAddr", "127.0.0.1:8443").Return(s.mockRequest).Once()

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal([]byte("my-response"), res.Data)
	s.mockRequest.AssertExpectations(s.T())
}

// Test_Redirects_ProxyToCustomDomain_DialsNormally verifies a custom domain is
// resolved through DNS even when it is served here: it may point elsewhere now.
func (s *HandlerForwardSuite) Test_Redirects_ProxyToCustomDomain_DialsNormally() {
	s.localDial()
	s.servedHosts(map[string]*appconf.Config{"landing.example.org": {DeploymentID: 1, DomainID: 5}})

	req := s.proxyRule("landing", "https://landing.example.org")

	s.mockProxyCall(req, "https://landing.example.org/img.png")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
	s.mockRequest.AssertNotCalled(s.T(), "DialAddr", mock.Anything)
}

// Test_Redirects_ProxyToCustomDomainUnderDevDomain_DialsNormally verifies a
// custom domain that happens to end with the dev domain is not treated as one.
func (s *HandlerForwardSuite) Test_Redirects_ProxyToCustomDomainUnderDevDomain_DialsNormally() {
	s.localDial()
	s.servedHosts(map[string]*appconf.Config{"www.stormkit.dev": {DeploymentID: 1, DomainID: 7}})

	req := s.proxyRule("www", "https://www.stormkit.dev")

	s.mockProxyCall(req, "https://www.stormkit.dev/img.png")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
	s.mockRequest.AssertNotCalled(s.T(), "DialAddr", mock.Anything)
}

// Test_Redirects_ProxyToExternalDomain_DialsNormally verifies a proxy rule
// whose target is not served here goes through the network as before.
func (s *HandlerForwardSuite) Test_Redirects_ProxyToExternalDomain_DialsNormally() {
	s.localDial()
	s.servedHosts(map[string]*appconf.Config{})

	req := s.newRequest(s.host, "/api/v2/external-dial")
	req.Body = io.NopCloser(strings.NewReader(""))

	s.mockProxyCall(req, "https://test-api.example.com/api/v2/external-dial")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
	s.mockRequest.AssertNotCalled(s.T(), "DialAddr", mock.Anything)
}

// Test_Redirects_ProxyLocalDialDisabled verifies nothing is dialled locally
// when the local address is not set, e.g. STORMKIT_PROXY_LOCAL_DIAL=false.
func (s *HandlerForwardSuite) Test_Redirects_ProxyLocalDialDisabled() {
	s.servedHosts(map[string]*appconf.Config{"landing.stormkit.dev": {DeploymentID: 1}})

	req := s.proxyRule("landing", "https://landing.stormkit.dev")

	s.mockProxyCall(req, "https://landing.stormkit.dev/img.png")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
	s.mockRequest.AssertNotCalled(s.T(), "DialAddr", mock.Anything)
}

// Test_Redirects_Proxy_DropsForwardedHost verifies the visitor's
// X-Forwarded-Host is not sent to the target, which would otherwise serve this
// site again instead of its own.
func (s *HandlerForwardSuite) Test_Redirects_Proxy_DropsForwardedHost() {
	req := s.proxyRule("landing", "https://landing.example.org")
	req.Header.Set("X-Forwarded-Host", s.host.Name)

	s.mockProxyCall(req, "https://landing.example.org/img.png")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
}

// Test_Redirects_Proxy_IncrementsHops verifies a request that already passed
// through a proxy rule carries the next hop count.
func (s *HandlerForwardSuite) Test_Redirects_Proxy_IncrementsHops() {
	req := s.proxyRule("landing", "https://landing.example.org")
	req.Header.Set("X-Stormkit-Proxy-Hops", "2")

	s.mockRequest.On("URL", "https://landing.example.org/img.png").Return(s.mockRequest).Once()
	s.mockRequest.On("Method", "").Return(s.mockRequest).Once()
	s.mockRequest.On("Headers", shttp.HeadersFromMap(map[string]string{"X-Stormkit-Proxy-Hops": "3"})).Return(s.mockRequest).Once()
	s.mockRequest.On("Stream", req.Body, int64(0)).Return(s.mockRequest).Once()
	s.mockRequest.On("Do").Return(&shttp.HTTPResponse{
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("my-response")),
			Header:     make(http.Header),
		},
	}, nil).Once()

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
}

// Test_Redirects_Proxy_NegativeHopsStartAtZero verifies a negative hop count
// sent by the visitor cannot raise the loop limit.
func (s *HandlerForwardSuite) Test_Redirects_Proxy_NegativeHopsStartAtZero() {
	req := s.proxyRule("landing", "https://landing.example.org")
	req.Header.Set("X-Stormkit-Proxy-Hops", "-1000000")

	s.mockProxyCall(req, "https://landing.example.org/img.png")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())
}

// Test_Redirects_Proxy_StopsLoop verifies a request that has passed through
// too many proxy rules is answered right away instead of proxied again.
func (s *HandlerForwardSuite) Test_Redirects_Proxy_StopsLoop() {
	req := s.proxyRule("landing", "https://landing.example.org")
	req.Header.Set("X-Stormkit-Proxy-Hops", "5")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusLoopDetected, res.Status)
	s.mockRequest.AssertNotCalled(s.T(), "Do")
}

func (s *HandlerForwardSuite) Test_Redirects_UI_Defined_Redirects() {
	req := s.newRequest(s.host, "/docs/configuration/deployments/nuxt")
	req.Host.Config.Redirects = []redirects.Redirect{
		{
			From:   "/docs/configuration/deployments/nuxt",
			To:     "/overwrite",
			Status: 300,
		},
	}

	res := hosting.HandlerForward(req)

	s.Equal("http://www.stormkit.io/overwrite", *res.Redirect)
	s.Equal(300, res.Status)
}

func (s *HandlerForwardSuite) Test_Analytics_ExcludesReservedPaths() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			IsEnterprise: true,
			AppID:        types.ID(25),
			EnvID:        types.ID(100),
			DomainID:     types.ID(501),
		},
	}

	res := &shttp.Response{Status: http.StatusOK}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	// Stormkit's own reserved endpoints must never be counted as page views.
	for _, path := range []string{"/_stormkit/auth/verify", "/_stormkit/collect"} {
		req := s.newRequest(host, path, header)
		s.Nil(hosting.AnalyticsRecord(req, res), "expected %s to be excluded from analytics", path)
	}

	// A normal page view is still recorded.
	req := s.newRequest(host, "/about", header)
	record := hosting.AnalyticsRecord(req, res)

	s.Require().NotNil(record)
	s.Equal("/about", record.RequestPath)
}

// Test_Analytics_Prefetch verifies that speculative document fetches are
// skipped only when the client script is on the page to record them once shown,
// whether it comes from a snippet or the site's own HTML.
func (s *HandlerForwardSuite) Test_Analytics_Prefetch() {
	tag := `<script src="/_stormkit/analytics.js" async></script>`
	ua := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	prefetchHeaders := [][2]string{
		{"Sec-Purpose", "prefetch"},
		{"Sec-Purpose", "prefetch;prerender"},
		{"Purpose", "prefetch"},
		{"X-Moz", "prefetch"},
	}

	newHost := func(snippets appconf.Snippets) *hosting.Host {
		return &hosting.Host{
			Name: "www.stormkit.io",
			Config: &appconf.Config{
				IsEnterprise: true,
				AppID:        types.ID(25),
				EnvID:        types.ID(100),
				DomainID:     types.ID(501),
				Snippets:     snippets,
			},
		}
	}

	snippet := appconf.Snippets{{Content: tag, Location: "head"}}

	cases := []struct {
		name     string
		host     *hosting.Host
		body     string
		recorded bool
	}{
		{name: "no client script", host: newHost(nil), body: "<html><head></head></html>", recorded: true},
		{name: "snippet", host: newHost(snippet), body: "<html><head></head></html>", recorded: false},
		{name: "tag in the page", host: newHost(nil), body: "<html><head>" + tag + "</head></html>", recorded: false},
		{name: "absolute src", host: newHost(nil), body: `<head><script async src='https://www.stormkit.io/_stormkit/analytics.js'></script></head>`, recorded: false},
		{name: "docs mentioning the tag", host: newHost(nil), body: "<pre><code>&lt;script src=\"/_stormkit/analytics.js\"&gt;&lt;/script&gt;</code></pre>", recorded: true},
		{name: "link to the script", host: newHost(nil), body: `<a href="/_stormkit/analytics.js">source</a>`, recorded: true},
		{name: "snippet without the script", host: newHost(appconf.Snippets{{Content: "<!-- /_stormkit/analytics.js -->", Location: "head"}}), body: "<html></html>", recorded: true},
	}

	for _, c := range cases {
		for _, h := range prefetchHeaders {
			header := http.Header{}
			header.Set("User-Agent", ua)
			header.Set(h[0], h[1])

			res := &shttp.Response{
				Status:  http.StatusOK,
				Headers: http.Header{"Content-Type": []string{"text/html"}},
				Data:    c.body,
			}

			record := hosting.AnalyticsRecord(s.newRequest(c.host, "/about", header), res)

			s.Equal(c.recorded, record != nil, "%s with %s: %s", c.name, h[0], h[1])
		}
	}

	// A normal page load is always recorded.
	header := http.Header{}
	header.Set("User-Agent", ua)

	res := &shttp.Response{Status: http.StatusOK, Headers: http.Header{}}

	s.NotNil(hosting.AnalyticsRecord(s.newRequest(newHost(snippet), "/about", header), res))
}

// Test_Analytics_Campaign verifies that campaign parameters are read from the
// landing URL while the recorded path stays query-less.
func (s *HandlerForwardSuite) Test_Analytics_Campaign() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			IsEnterprise: true,
			AppID:        types.ID(25),
			EnvID:        types.ID(100),
			DomainID:     types.ID(501),
		},
	}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	res := &shttp.Response{Status: http.StatusOK}
	record := hosting.AnalyticsRecord(s.newRequest(host, "/launch?utm_source=x&utm_campaign=launch&ref=hn", header), res)

	s.Require().NotNil(record)
	s.Equal("/launch", record.RequestPath)
	s.Equal("x", record.Campaign.Source.ValueOrZero())
	s.False(record.Campaign.Medium.Valid)
	s.Equal("launch", record.Campaign.Name.ValueOrZero())
	s.Equal("hn", record.Campaign.Ref.ValueOrZero())

	// A rewrite whose target carries its own query must not erase the
	// visitor's campaign.
	req := s.newRequest(host, "/launch?utm_source=x", header)
	req.URL().RawQuery = "lang=en"
	record = hosting.AnalyticsRecord(req, res)

	s.Require().NotNil(record)
	s.Equal("x", record.Campaign.Source.ValueOrZero())
}

func (s *HandlerForwardSuite) Test_Analytics_ExcludedDomain() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			IsEnterprise:      true,
			AppID:             types.ID(25),
			EnvID:             types.ID(100),
			DomainID:          types.ID(501),
			AnalyticsExcluded: true,
		},
	}

	res := &shttp.Response{Status: http.StatusOK}

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	req := s.newRequest(host, "/about", header)
	s.Nil(hosting.AnalyticsRecord(req, res))

	// The access log is deliberately unaffected by the analytics opt-out.
	log := hosting.AccessLogRecord(hosting.AccessLogRecordParams{Req: req, Res: res})

	s.Require().NotNil(log)
	s.Equal("/about", log.RequestPath)
	s.Equal(types.ID(501), log.DomainID)
}

func (s *HandlerForwardSuite) Test_Analytics() {
	config.Get().TrustProxyHeaders = true

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			IsEnterprise: true,
			DeploymentID: types.ID(1),
			AppID:        types.ID(25),
			EnvID:        types.ID(100),
			DomainID:     types.ID(501),
		},
	}

	// Use a realistic, non-bot user agent. A UA containing a bot keyword such as
	// "test" is dropped by analytics.IsBot, which would make analyticsRecord
	// return nil and is not what this test is about.
	const userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

	header := http.Header{}
	header.Set("User-Agent", userAgent)
	header.Set("X-Forwarded-For", "1.24.15.16")

	req := s.newRequest(host, "/analytics?w=1", header)
	res := &shttp.Response{Status: http.StatusOK}

	// Assert the recorded page view directly from analyticsRecord; routing it
	// through the async batcher only adds timing flakiness and isn't what this
	// test verifies.
	s.Equal(&analytics.Record{
		AppID:       types.ID(25),
		EnvID:       types.ID(100),
		RequestTS:   utils.NewUnix(),
		RequestPath: "/analytics",
		VisitorIP:   "1.24.15.16",
		StatusCode:  http.StatusOK,
		DomainID:    types.ID(501),
		UserAgent:   null.StringFrom(userAgent),
		Source:      null.StringFrom("server"),
	}, hosting.AnalyticsRecord(req, res))
}

// htmlCaseHost builds a deployment whose manifest spells the page's content
// type unconventionally. Custom header rules pass values through verbatim (see
// deploy.ParseHeaders), so this is a shape a real build can publish.
func (s *HandlerForwardSuite) htmlCaseHost(contentType string) *hosting.Host {
	return &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			IsEnterprise:    true,
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			DomainID:        types.ID(501),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/some/url/index.html": {
					FileName: "/some/url/index.html",
					Headers:  map[string]string{"content-type": contentType},
				},
			},
		},
	}
}

func (s *HandlerForwardSuite) Test_CacheControl_UnusuallyCasedHTMLGetsThePagePolicy() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("<html><head></head><body></body></html>"),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.htmlCaseHost("Text/HTML; charset=utf-8"), "/some/url"))

	s.Equal(http.StatusOK, res.Status)
	// Without the shared content-type test this page silently fell into the
	// 24 hour asset policy (issue #495).
	s.Equal("no-cache, must-revalidate", res.Headers.Get("Cache-Control"))
}

func (s *HandlerForwardSuite) Test_CacheControl_NonHTMLKeepsTheAssetPolicy() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("{}"),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.htmlCaseHost("application/json"), "/some/url"))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("public, max-age=86400", res.Headers.Get("Cache-Control"))
}

// Test_CacheControl_AuthWallAssetIsPrivate verifies that an asset served to a
// logged-in visitor cannot be stored by a shared cache.
func (s *HandlerForwardSuite) Test_CacheControl_AuthWallAssetIsPrivate() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("{}"),
	}, nil)

	host := s.htmlCaseHost("application/json")
	host.Config.AuthWall = "all"

	token, err := authwall.Token{EnvID: host.Config.EnvID}.Session(authwall.Session{})
	s.Require().NoError(err)

	req := s.newRequest(host, "/some/url")
	req.Header.Set("Cookie", fmt.Sprintf("%s=%s", hosting.SESSION_COOKIE_NAME, token))
	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal("private, max-age=86400", res.Headers.Get("Cache-Control"))
}

// Test_CacheControl_AuthWallDevModeCustomDomainIsPublic verifies that a custom
// domain, which the dev mode leaves open, keeps the shared asset policy.
func (s *HandlerForwardSuite) Test_CacheControl_AuthWallDevModeCustomDomainIsPublic() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("{}"),
	}, nil)

	host := s.htmlCaseHost("application/json")
	host.Config.AuthWall = "dev"

	res := hosting.HandlerForward(s.newRequest(host, "/some/url"))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("public, max-age=86400", res.Headers.Get("Cache-Control"))
}

func (s *HandlerForwardSuite) Test_Analytics_RecordsUnusuallyCasedHTML() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("<html><head></head><body></body></html>"),
	}, nil)

	records := make(chan *analytics.Record, 1)

	hosting.WaitArtifacts()
	hosting.ResetBatcher(pool.New(
		pool.WithSize(1),
		pool.WithFlushInterval(time.Hour),
		pool.WithFlusher(pool.FlusherFunc(func(items []any) {
			for _, item := range items {
				if rec, ok := item.(*jobs.HostingRecord); ok {
					records <- rec.Analytics
				}
			}
		})),
	))

	header := http.Header{}
	header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	hosting.HandlerForward(s.newRequest(s.htmlCaseHost("Text/HTML; charset=utf-8"), "/some/url", header))
	hosting.WaitArtifacts()

	select {
	case record := <-records:
		// The page view used to be dropped because the gate compared the raw
		// header against a lowercase prefix (issue #495).
		s.Require().NotNil(record)
		s.Equal("/some/url", record.RequestPath)
	case <-time.After(5 * time.Second):
		s.Fail("expected a hosting record to be flushed")
	}
}

func (s *HandlerForwardSuite) Test_CacheControl_LastModified() {
	updatedAt := utils.NewUnix()
	updatedAt.Time = time.Unix(1700489144, 0).UTC()

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			UpdatedAt:       updatedAt,
			StaticFiles: appconf.StaticFileConfig{
				"/some/url/index.html": {
					FileName: "/some/url/index.html",
					Headers: map[string]string{
						"content-type": "text/html; charset=utf-8",
						"etag":         "123",
					},
				},
			},
		},
	}

	req := s.newRequest(host, "/some/url?w=1")
	req.Header.Add("If-Modified-Since", "Sat, 19 Dec 2023 11:25:44 GMT")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusNotModified, res.Status)
	s.Equal("no-cache, must-revalidate", res.Headers.Get("Cache-Control"))
	s.Equal("Mon, 20 Nov 2023 14:05:44 GMT", res.Headers.Get("Last-Modified"))
	s.Nil(res.Data)
}

func (s *HandlerForwardSuite) Test_CacheControl_ETag() {
	updatedAt := utils.NewUnix()
	updatedAt.Time = time.Unix(1700489144, 0).UTC()

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			UpdatedAt:       updatedAt,
			StaticFiles: appconf.StaticFileConfig{
				"/some/url/index.html": {
					FileName: "/some/url/index.html",
					Headers: map[string]string{
						"content-type": "text/html; charset=utf-8",
						"etag":         "123",
					},
				},
			},
		},
	}

	req := s.newRequest(host, "/some/url?w=1")
	req.Header.Add("If-None-Match", "123")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusNotModified, res.Status)
	s.Equal("no-cache, must-revalidate", res.Headers.Get("Cache-Control"))
	s.Equal("Mon, 20 Nov 2023 14:05:44 GMT", res.Headers.Get("Last-Modified"))
	s.Nil(res.Data)
}

func (s *HandlerForwardSuite) Test_CacheControl_ETag_WithIFModifiedSince() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/some/url/index.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Hello world"),
	}, nil)

	updatedAt := utils.NewUnix()
	updatedAt.Time = time.Unix(1700489144, 0).UTC()

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			UpdatedAt:       updatedAt,
			StaticFiles: appconf.StaticFileConfig{
				"/some/url/index.html": {
					FileName: "/some/url/index.html",
					Headers: map[string]string{
						"content-type": "text/html; charset=utf-8",
						"etag":         "123",
					},
				},
			},
		},
	}

	req := s.newRequest(host, "/some/url?w=1")
	req.Header.Add("If-None-Match", "123")
	req.Header.Add("If-Modified-Since", "Sat, 19 Dec 2022 11:25:44 GMT")

	res := hosting.HandlerForward(req)

	// The entity tag matches, so the answer is 304 even though the
	// If-Modified-Since date is older than the deployment. RFC 9110 §13.2.2
	// requires the weaker validator to be ignored whenever the request carries
	// an entity tag, and this used to assert the opposite.
	s.Equal(http.StatusNotModified, res.Status)
	s.Equal("no-cache, must-revalidate", res.Headers.Get("Cache-Control"))
	s.Equal("Mon, 20 Nov 2023 14:05:44 GMT", res.Headers.Get("Last-Modified"))
	s.Nil(res.Data)
}

func (s *HandlerForwardSuite) Test_404() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/404.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Not found"),
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/404.html": {
					FileName: "/404.html",
				},
			},
		},
	}

	req := s.newRequest(host, "/some/url")
	res := hosting.HandlerForward(req)

	s.Equal(http.StatusNotFound, res.Status)
	s.Equal([]byte("Not found"), res.Data.([]byte))
}

// A deployment with API functions but no server function serves those
// functions under their prefix and nothing else. Forwarding an unmatched path
// to the API function costs an invocation and answers with whatever the
// function runtime emits for an unknown route — typically a bodyless 404 —
// instead of the deployment's own error page.
func (s *HandlerForwardSuite) Test_UnmatchedPathDoesNotReachApiFunction() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/404.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Not found"),
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			APILocation:     "aws:my-api-function",
			APIPathPrefix:   "/api",
			StaticFiles: appconf.StaticFileConfig{
				"/404.html": {FileName: "/404.html"},
			},
		},
	}

	res := hosting.HandlerForward(s.newRequest(host, "/no-such-page"))

	s.Equal(http.StatusNotFound, res.Status)
	s.Equal([]byte("Not found"), res.Data.([]byte))
	s.mockClient.AssertNotCalled(s.T(), "Invoke")
}

// The prefix column is only defaulted against NULL, so an environment can
// carry an empty one. That must not turn the API function back into a
// catch-all for every unmatched path.
func (s *HandlerForwardSuite) Test_EmptyApiPrefixDoesNotReachApiFunction() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/404.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Not found"),
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			APILocation:     "aws:my-api-function",
			APIPathPrefix:   "",
			StaticFiles: appconf.StaticFileConfig{
				"/404.html": {FileName: "/404.html"},
			},
		},
	}

	res := hosting.HandlerForward(s.newRequest(host, "/no-such-page"))

	s.Equal(http.StatusNotFound, res.Status)
	s.mockClient.AssertNotCalled(s.T(), "Invoke")
}

// A path under the prefix still reaches the API function, whatever its case.
func (s *HandlerForwardSuite) Test_ApiPathReachesApiFunction() {
	s.mockClient.On("Invoke", mock.Anything).Return(&integrations.InvokeResult{
		StatusCode: http.StatusOK,
		Body:       []byte(`{"ok":true}`),
		Headers:    http.Header{"Content-Type": []string{"application/json"}},
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			APILocation:     "aws:my-api-function",
			APIPathPrefix:   "/api",
		},
	}

	res := hosting.HandlerForward(s.newRequest(host, "/API/users"))

	s.Equal(http.StatusOK, res.Status)
}

// A deployment with a server function keeps serving every unmatched path from
// it — this change must not turn server-rendered apps into 404s.
func (s *HandlerForwardSuite) Test_ServerFunctionHandlesUnmatchedPaths() {
	s.mockClient.On("Invoke", mock.Anything).Return(&integrations.InvokeResult{
		StatusCode: http.StatusOK,
		Body:       []byte("<h1>Rendered</h1>"),
		Headers:    http.Header{"Content-Type": []string{"text/html; charset=utf-8"}},
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:     types.ID(1),
			AppID:            types.ID(25),
			EnvID:            types.ID(100),
			StorageLocation:  "aws:my-bucket/my-key-prefix",
			FunctionLocation: "aws:my-server-function",
			APILocation:      "aws:my-api-function",
			APIPathPrefix:    "/api",
		},
	}

	res := hosting.HandlerForward(s.newRequest(host, "/some/ssr/route"))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("<h1>Rendered</h1>", string(res.Data.([]byte)))
}

func (s *HandlerForwardSuite) Test_404_CustomErrorFile() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/custom-404.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte("Not found"),
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			ErrorFile:       "/custom-404.html",
			StaticFiles: appconf.StaticFileConfig{
				"/custom-404.html": {FileName: "/custom-404.html"},
			},
		},
	}

	req := s.newRequest(host, "/some/url")
	res := hosting.HandlerForward(req)

	s.Equal(http.StatusNotFound, res.Status)
	s.Equal([]byte("Not found"), res.Data.([]byte))
}

func (s *HandlerForwardSuite) mockImageKey() string {
	return "1:10x10/image.jpg"
}

func (s *HandlerForwardSuite) mockImage() []byte {
	// Create a minimal PNG image (1x1 red pixel)
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255}) // Red pixel

	// Encode to PNG
	var buf bytes.Buffer

	s.NoError(png.Encode(&buf, img))

	// Get the raw bytes
	return buf.Bytes()
}

func (s *HandlerForwardSuite) Test_ImageOptimization() {
	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/image.jpg",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: s.mockImage(),
	}, nil)

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/image.jpg": {
					FileName: "/image.jpg",
					Headers: map[string]string{
						"content-type": "image/jpeg",
					},
				},
			},
		},
	}

	req := s.newRequest(host, "/image.jpg?size=10x10")
	res := hosting.HandlerForward(req)

	// Should be cached
	content, err := rediscache.Client().Get(context.Background(), s.mockImageKey()).Result()
	s.NoError(err)
	s.NotNil(content)

	s.Equal(http.StatusOK, res.Status)
	s.Equal([]byte(content), res.Data.([]byte))
}

func (s *HandlerForwardSuite) Test_ImageOptimization_PreviouslyCached() {
	s.NoError(rediscache.Client().Set(context.Background(), s.mockImageKey(), "Image Content", time.Second*20).Err())

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			AppID:           types.ID(25),
			EnvID:           types.ID(100),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/image.jpg": {
					FileName: "/image.jpg",
					Headers: map[string]string{
						"content-type": "image/jpeg",
					},
				},
			},
		},
	}

	req := s.newRequest(host, "/image.jpg?size=10x10")
	req.Header.Add("Accept", "image/webp")

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Equal([]byte("Image Content"), res.Data.([]byte))
}

func (s *HandlerForwardSuite) Test_AuthWall_LoginPage() {
	admin.MustConfig().SetURL("http://stormkit:8888")

	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			AuthWall: "all",
		},
	}

	req := s.newRequest(host, "/my-page?with=query")
	res := hosting.HandlerForward(req)
	data := string(res.Data.([]byte))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("text/html; charset=utf-8", res.Headers.Get("Content-Type"))
	s.Contains(data, `method="POST"`)
	s.Contains(data, `action="http://api.stormkit:8888/auth-wall/login"`)
	s.Contains(data, `<form`)
	s.Contains(data, `</form>`)
	s.Contains(data, `<button class="submit-button" type="submit">Login</button>`)
	s.Contains(data, `<input type="hidden" name="token" value="`)
}

func (s *HandlerForwardSuite) Test_AuthWall_DevDomainOnly() {
	host := &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			AuthWall: "dev",
		},
	}

	req := s.newRequest(host, "/my-page?with=query")
	res := hosting.HandlerForward(req)

	s.Equal(http.StatusNotFound, res.Status)
	s.Equal("text/html; charset=utf-8", res.Headers.Get("Content-Type"))
	s.NotContains(res.Data, `method="POST"`)

	// This one should display a login page
	host = &hosting.Host{
		Name: "http://bunny-boe.stormkit:8888",
		Config: &appconf.Config{
			AuthWall: "dev",
		},
		IsStormkitSubdomain: true,
	}

	req = s.newRequest(host, "/my-page?with=query")
	res = hosting.HandlerForward(req)
	data := string(res.Data.([]byte))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("text/html; charset=utf-8", res.Headers.Get("Content-Type"))
	s.Contains(data, `method="POST"`)
}

// authWallHost returns a host protected by the Auth Wall of env 5.
func (s *HandlerForwardSuite) authWallHost() *hosting.Host {
	return &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			EnvID:    types.ID(5),
			AuthWall: "all",
		},
	}
}

func (s *HandlerForwardSuite) Test_AuthWall_LoginSuccess() {
	host := s.authWallHost()

	token, err := authwall.Token{EnvID: types.ID(5)}.Session(authwall.Session{})
	s.Require().NoError(err)

	req := s.newRequest(host, fmt.Sprintf("/my-page?a=b&stormkit_success=%s", token))
	res := hosting.HandlerForward(req)

	s.Empty(res.Data)
	s.Equal(http.StatusFound, res.Status)
	s.Equal("http://www.stormkit.io/my-page?a=b", *res.Redirect)
	s.Equal(http.Cookie{
		Name:     hosting.SESSION_COOKIE_NAME,
		Value:    token,
		Path:     "/",
		Expires:  utils.NewUnix().Add(time.Hour * 24),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}, res.Cookies[0])
}

func (s *HandlerForwardSuite) Test_AuthWall_AlreadyLoggedIn() {
	host := s.authWallHost()

	token, err := authwall.Token{EnvID: types.ID(5)}.Session(authwall.Session{})
	s.Require().NoError(err)

	req := s.newRequest(host, "/my-page?a=b")
	req.Header.Set("Cookie", fmt.Sprintf("%s=%s", hosting.SESSION_COOKIE_NAME, token))
	res := hosting.HandlerForward(req)
	data := string(res.Data.([]byte))

	// 404 because the host does not contain any information on the CDN file
	s.Equal(http.StatusNotFound, res.Status)
	s.Equal("text/html; charset=utf-8", res.Headers.Get("Content-Type"))
	s.Contains(data, "Whoops! We've got nothing under this link.")
}

// Test_AuthWall_FormReturnsToPage verifies that the login form token carries
// the protected page's URL, without a previous login error, while the page
// still shows that error.
func (s *HandlerForwardSuite) Test_AuthWall_FormReturnsToPage() {
	res := hosting.HandlerForward(s.newRequest(s.authWallHost(), "/my-page?a=b&stormkit_error=invalid_credentials"))
	page := string(res.Data.([]byte))

	s.Contains(page, "Credentials are invalid")

	formToken := regexp.MustCompile(`name="token" value="([^"]+)"`).FindStringSubmatch(page)
	s.Require().Len(formToken, 2)

	form := authwall.Token{EnvID: types.ID(5)}.ParseForm(formToken[1])
	s.Require().NotNil(form)
	s.False(form.Expired)
	s.Equal("http://www.stormkit.io/my-page?a=b", form.ReturnTo)
}

// Test_AuthWall_FormKeepsQueryOrder verifies that the page's own parameters
// keep their order, while a stale login result is removed.
func (s *HandlerForwardSuite) Test_AuthWall_FormKeepsQueryOrder() {
	for target, expected := range map[string]string{
		"/search?z=1&a=2":                      "http://www.stormkit.io/search?z=1&a=2",
		"/search?z=1&stormkit_success=expired": "http://www.stormkit.io/search?z=1",
	} {
		page := string(hosting.HandlerForward(s.newRequest(s.authWallHost(), target)).Data.([]byte))
		formToken := regexp.MustCompile(`name="token" value="([^"]+)"`).FindStringSubmatch(page)
		s.Require().Len(formToken, 2)

		form := authwall.Token{EnvID: types.ID(5)}.ParseForm(formToken[1])
		s.Require().NotNil(form)
		s.Equal(expected, form.ReturnTo)
	}
}

// Test_AuthWall_RejectsOtherTokens verifies that only a session of the
// protected environment opens the Auth Wall: not the login page's own token,
// not other tokens signed by the instance, and not another environment's
// session.
func (s *HandlerForwardSuite) Test_AuthWall_RejectsOtherTokens() {
	page := string(hosting.HandlerForward(s.newRequest(s.authWallHost(), "/my-page")).Data.([]byte))
	formToken := regexp.MustCompile(`name="token" value="([^"]+)"`).FindStringSubmatch(page)
	s.Require().Len(formToken, 2)

	anonymous, err := user.JWT(user.JWTParams{Purpose: user.PurposeOAuthState, Claims: jwt.MapClaims{"provider": "github"}})
	s.Require().NoError(err)

	otherEnv, err := authwall.Token{EnvID: types.ID(6)}.Session(authwall.Session{})
	s.Require().NoError(err)

	for _, token := range []string{formToken[1], anonymous, otherEnv} {
		res := hosting.HandlerForward(s.newRequest(s.authWallHost(), "/my-page?stormkit_success="+token))

		s.Equal(http.StatusOK, res.Status)
		s.Empty(res.Cookies)
		s.Contains(string(res.Data.([]byte)), `name="token"`)

		req := s.newRequest(s.authWallHost(), "/my-page")
		req.Header.Set("Cookie", fmt.Sprintf("%s=%s", hosting.SESSION_COOKIE_NAME, token))
		res = hosting.HandlerForward(req)

		s.Equal(http.StatusOK, res.Status)
		s.Contains(string(res.Data.([]byte)), `name="token"`)
	}
}

func TestHandlerForward(t *testing.T) {
	suite.Run(t, &HandlerForwardSuite{})
}

// pageDataHost serves a single static document that every /v/* path rewrites
// to, with a loader pointed at the given test server.
func (s *HandlerForwardSuite) pageDataHost(loaderURL string, passthrough bool) *hosting.Host {
	return &hosting.Host{
		Name: "www.stormkit.io",
		Config: &appconf.Config{
			DeploymentID:    types.ID(1),
			StorageLocation: "aws:my-bucket/my-key-prefix",
			StaticFiles: appconf.StaticFileConfig{
				"/videos.html": {
					FileName: "/videos.html",
					Headers:  map[string]string{"content-type": "text/html; charset=utf-8", "etag": "file-hash"},
				},
			},
			Redirects: []deploy.Redirect{
				{
					From: "/v/*",
					To:   "/videos.html",
					Data: &redirects.Loader{URL: loaderURL + "/v/$1.json", PassthroughStatus: passthrough},
				},
			},
		},
	}
}

func (s *HandlerForwardSuite) Test_PageDataLoader_RendersTheDeploymentsOwnDocument() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	var requested string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = r.URL.Path
		w.Write([]byte(`{"title":"My video","thumbnail":""}`))
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{.title}}</title>` +
			`<meta property="og:image" content="{{.thumbnail | default "/og.png"}}">` +
			`<meta name="robots" content="{{.robots | default "noindex"}}"></head></html>`),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.pageDataHost(server.URL, false), "/v/abc123"))

	s.Equal(http.StatusOK, res.Status)
	s.Equal("/v/abc123.json", requested)

	body, ok := res.Data.([]byte)

	s.Require().True(ok)
	s.Contains(string(body), "<title>My video</title>")
	s.Contains(string(body), `content="/og.png"`)
	s.Contains(string(body), `content="noindex"`)
}

// An unreachable upstream still serves the page, with its defaults rather than
// raw placeholders.
func (s *HandlerForwardSuite) Test_PageDataLoader_FailedFetchRendersDefaults() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`not json`))
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{.title | default "Videos"}}</title>` +
			`<meta name="description" content="{{.description}}"></head></html>`),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.pageDataHost(server.URL, false), "/v/abc123"))

	s.Equal(http.StatusOK, res.Status)

	body, ok := res.Data.([]byte)

	s.Require().True(ok)
	s.Contains(string(body), "<title>Videos</title>")
	s.Contains(string(body), `content=""`)
	s.NotContains(string(body), "{{")
}

// A page filled by a loader changes with its data, so the file's validators
// must not let a client skip the fetch with a 304.
func (s *HandlerForwardSuite) Test_PageDataLoader_IgnoresFileValidators() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"title":"Fresh title"}`))
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{.title}}</title></head></html>`),
	}, nil)

	host := s.pageDataHost(server.URL, false)
	host.Config.UpdatedAt = utils.UnixFrom(time.Now().Add(-time.Hour))

	headers := http.Header{}
	headers.Set("If-None-Match", "file-hash")

	res := hosting.HandlerForward(s.newRequest(host, "/v/abc123", headers))

	s.Equal(http.StatusOK, res.Status)
	s.Empty(res.Headers.Get("ETag"))
	s.Empty(res.Headers.Get("Last-Modified"))
	s.Contains(fmt.Sprintf("%s", res.Data), "<title>Fresh title</title>")

	headers = http.Header{}
	headers.Set("If-Modified-Since", time.Now().UTC().Format(http.TimeFormat))

	res = hosting.HandlerForward(s.newRequest(host, "/v/abc123", headers))

	s.Equal(http.StatusOK, res.Status)
}

// Without passthrough, an error body is the API's rather than the record's, so
// the page falls back to its defaults instead of rendering it.
func (s *HandlerForwardSuite) Test_PageDataLoader_ErrorStatusRendersDefaults() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"title":"Not found"}`))
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{.title | default "Videos"}}</title></head></html>`),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.pageDataHost(server.URL, false), "/v/gone"))

	s.Equal(http.StatusOK, res.Status)
	s.Contains(fmt.Sprintf("%s", res.Data), "<title>Videos</title>")
}

// The API sees the visitor, not Stormkit: a view counter has to tell a person
// from a link unfurler.
func (s *HandlerForwardSuite) Test_PageDataLoader_ForwardsVisitorHeaders() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	var received http.Header

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r.Header.Clone()
		w.Write([]byte(`{"title":"My video"}`))
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{.title}}</title></head></html>`),
	}, nil)

	headers := http.Header{}
	headers.Set("User-Agent", "Slackbot-LinkExpanding 1.0")

	req := s.newRequest(s.pageDataHost(server.URL, false), "/v/abc123", headers)
	req.Request.RemoteAddr = "203.0.113.7:51234"

	res := hosting.HandlerForward(req)

	s.Equal(http.StatusOK, res.Status)
	s.Require().NotNil(received)
	s.Equal("Slackbot-LinkExpanding 1.0", received.Get("User-Agent"))
	s.Equal("203.0.113.7", received.Get("X-Forwarded-For"))
	s.Equal("203.0.113.7", received.Get("X-Real-IP"))
}

// The loader speaks for the record behind the page: the visitor gets the API's
// status, and the page's own markup decides what to show for it.
func (s *HandlerForwardSuite) Test_PageDataLoader_PassthroughStatus() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{if eq status 404}}Demo not found{{else}}{{.title}}{{end}}</title></head></html>`),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.pageDataHost(server.URL, true), "/v/gone"))

	s.Equal(http.StatusNotFound, res.Status)
	s.Equal("<html><head><title>Demo not found</title></head></html>", fmt.Sprintf("%s", res.Data))
}

// A template the author broke is an error, not a half-rendered page.
func (s *HandlerForwardSuite) Test_PageDataLoader_TemplateErrorIsAnError() {
	s.T().Setenv("STORMKIT_PAGE_DATA_INSECURE", "true")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"title":"My video"}`))
	}))

	defer server.Close()

	s.mockClient.On("GetFile", integrations.GetFileArgs{
		Location:     "aws:my-bucket/my-key-prefix",
		FileName:     "/videos.html",
		DeploymentID: types.ID(1),
	}).Return(&integrations.GetFileResult{
		Content: []byte(`<html><head><title>{{.owner.name}}</title></head></html>`),
	}, nil)

	res := hosting.HandlerForward(s.newRequest(s.pageDataHost(server.URL, false), "/v/abc123"))

	s.Equal(http.StatusInternalServerError, res.Status)
	s.Contains(fmt.Sprintf("%s", res.Data), "page data template /videos.html")
}
