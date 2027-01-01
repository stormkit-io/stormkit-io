package apphandlers_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/apphandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stretchr/testify/suite"
)

type AppProxySuite struct {
	suite.Suite
	*factory.Factory

	conn          databasetest.TestDB
	preview       *httptest.Server
	previewStatus int
	previewHost   atomic.Value
	transport     http.RoundTripper
	config        admin.InstanceConfig
}

// BeforeTest points preview URLs (*.stormkit.test) at a local test server and
// records the Host it receives. Other addresses are dialed as usual.
func (s *AppProxySuite) BeforeTest(suiteName, _ string) {
	s.conn = databasetest.InitTx(suiteName)
	s.Factory = factory.New(s.conn)
	s.previewStatus = http.StatusOK
	s.previewHost.Store("")

	s.preview = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.previewHost.Store(r.Host)
		w.WriteHeader(s.previewStatus)
	}))

	addr := s.preview.Listener.Addr().String()

	s.transport = http.DefaultTransport
	http.DefaultTransport = &http.Transport{
		DialContext: func(ctx context.Context, network, dialAddr string) (net.Conn, error) {
			if host, _, _ := net.SplitHostPort(dialAddr); strings.HasSuffix(host, ".stormkit.test") {
				dialAddr = addr
			}

			return (&net.Dialer{}).DialContext(ctx, network, dialAddr)
		},
	}

	s.config = admin.MustConfig().Clone()
	cnf := admin.MustConfig().Clone()
	cnf.DomainConfig = &admin.DomainConfig{Dev: "http://stormkit.test"}
	admin.SetConfig(&cnf)
}

func (s *AppProxySuite) AfterTest(_, _ string) {
	http.DefaultTransport = s.transport
	admin.SetConfig(&s.config)
	s.preview.Close()
	s.conn.CloseTx()
}

// post sends a POST to /app/proxy as userID with the given body.
func (s *AppProxySuite) post(userID types.ID, body map[string]string) shttptest.Response {
	return shttptest.RequestWithHeaders(
		shttp.NewRouter().RegisterService(apphandlers.Services).Router().Handler(),
		shttp.MethodPost,
		"/app/proxy",
		body,
		map[string]string{
			"Authorization": usertest.Authorization(userID),
		},
	)
}

func (s *AppProxySuite) Test_Success() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl, map[string]any{"Name": "staging"})
	s.previewStatus = http.StatusPaymentRequired

	response := s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
	})

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "status": 402 }`, response.String())
	s.Equal(appl.DisplayName+"--staging.stormkit.test", s.previewHost.Load())
}

// Test_IgnoresURL verifies that a URL in the body no longer picks the host.
func (s *AppProxySuite) Test_IgnoresURL() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)

	response := s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
		"url":   "http://127.0.0.1:6379",
	})

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "status": 200 }`, response.String())
	s.Equal(appl.DisplayName+".stormkit.test", s.previewHost.Load())
}

// Test_DoesNotFollowRedirects verifies that a preview redirecting elsewhere is
// reported as a redirect and the target is never requested.
func (s *AppProxySuite) Test_DoesNotFollowRedirects() {
	var hits atomic.Int32

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))

	defer target.Close()

	s.preview.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	})

	appl := s.MockApp(nil)
	env := s.MockEnv(appl)

	response := s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
	})

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "status": 302 }`, response.String())
	s.Equal(int32(0), hits.Load())
}

func (s *AppProxySuite) Test_BadRequest_MissingEnv() {
	appl := s.MockApp(nil)

	response := s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
	})

	s.Equal(http.StatusBadRequest, response.Code)
	s.Equal("", s.previewHost.Load())
}

// Test_NotFound_OtherTeam verifies that a user cannot check an environment of
// an app they are not a member of.
func (s *AppProxySuite) Test_NotFound_OtherTeam() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	other := s.MockUser()

	response := s.post(other.ID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
	})

	s.Equal(http.StatusNotFound, response.Code)
	s.Equal("", s.previewHost.Load())
}

func (s *AppProxySuite) Test_NotFound_NoDomainConfig() {
	cnf := admin.MustConfig().Clone()
	cnf.DomainConfig = nil
	admin.SetConfig(&cnf)

	appl := s.MockApp(nil)
	env := s.MockEnv(appl)

	response := s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
	})

	s.Equal(http.StatusNotFound, response.Code)
	s.Equal("", s.previewHost.Load())
}

func TestAppProxy(t *testing.T) {
	suite.Run(t, &AppProxySuite{})
}
