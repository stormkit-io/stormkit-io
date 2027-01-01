package hosting_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/hosting"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type WithHostProxySuite struct {
	suite.Suite
	mockRequest *mocks.RequestInterface
	adminConfig admin.InstanceConfig
}

func (s *WithHostProxySuite) BeforeTest(_, _ string) {
	s.mockRequest = &mocks.RequestInterface{}
	shttp.DefaultRequest = s.mockRequest

	s.adminConfig = admin.MustConfig()
	cnf := s.adminConfig.Clone()
	cnf.ProxyConfig = &admin.ProxyConfig{
		Rules: map[string]*admin.ProxyRule{
			"proxy.example.com": {
				Target:  "https://backend.internal",
				Headers: map[string]string{"Authorization": "Bearer rule-secret"},
			},
		},
	}

	admin.SetConfig(&cnf)
}

func (s *WithHostProxySuite) AfterTest(_, _ string) {
	admin.SetConfig(&s.adminConfig)
	shttp.DefaultRequest = nil
	config.Get().TrustProxyHeaders = false
}

// serve sends a GET for path to the proxy rule's host with the given
// X-Forwarded-Host, and returns the URL the proxy called.
func (s *WithHostProxySuite) serve(path, forwardedHost string) string {
	called := ""

	s.mockRequest.On("URL", mock.Anything).Run(func(args mock.Arguments) {
		called = args.String(0)
	}).Return(s.mockRequest).Once()
	s.mockRequest.On("Method", http.MethodGet).Return(s.mockRequest).Once()
	s.mockRequest.On("Headers", mock.Anything).Return(s.mockRequest).Once()
	s.mockRequest.On("Do").Return(&shttp.HTTPResponse{
		Response: &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("ok")),
			Header:     make(http.Header),
		},
	}, nil).Once()

	u, err := url.Parse(path)
	s.Require().NoError(err)

	req := &http.Request{
		Method: http.MethodGet,
		Host:   "proxy.example.com",
		URL:    u,
		Header: http.Header{},
	}

	if forwardedHost != "" {
		req.Header.Set("X-Forwarded-Host", forwardedHost)
	}

	res := hosting.WithHost(func(*hosting.RequestContext) *shttp.Response {
		s.Fail("the site handler must not run for a proxy rule")
		return nil
	})(&shttp.RequestContext{Request: req})

	s.Require().NotNil(res)
	s.Equal(http.StatusOK, res.Status)
	s.mockRequest.AssertExpectations(s.T())

	return called
}

func (s *WithHostProxySuite) Test_Success_PathAndQuery() {
	s.Equal("https://backend.internal/api/users?page=2", s.serve("/api/users?page=2", ""))
}

// Test_ForwardedHost_DoesNotPickTarget verifies that a visitor's
// X-Forwarded-Host, which starts with the rule's host, cannot turn the target
// into a host of the visitor's choice.
func (s *WithHostProxySuite) Test_ForwardedHost_DoesNotPickTarget() {
	s.Equal("https://backend.internal/latest", s.serve("/latest", "proxy.example.com.attacker.example"))
}

// Test_ForwardedHost_DoesNotPickPort verifies that a forwarded host with a
// port does not send the request to another port of the target.
func (s *WithHostProxySuite) Test_ForwardedHost_DoesNotPickPort() {
	s.Equal("https://backend.internal/", s.serve("/", "proxy.example.com:6379"))
}

// Test_ForwardedHost_TrustedProxy verifies that the target stays the rule's
// even when X-Forwarded-Host is trusted.
func (s *WithHostProxySuite) Test_ForwardedHost_TrustedProxy() {
	config.Get().TrustProxyHeaders = true

	s.Equal("https://backend.internal/latest", s.serve("/latest", "proxy.example.com.attacker.example"))
}

func TestWithHostProxySuite(t *testing.T) {
	suite.Run(t, new(WithHostProxySuite))
}
