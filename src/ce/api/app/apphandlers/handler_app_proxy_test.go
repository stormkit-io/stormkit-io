package apphandlers_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/apphandlers"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/buildconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/api/user/usertest"
	"github.com/stormkit-io/stormkit-io/src/lib/database/databasetest"
	"github.com/stormkit-io/stormkit-io/src/lib/factory"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttptest"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stretchr/testify/suite"
	"gopkg.in/guregu/null.v3"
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

// publish inserts a deployment published to env, built with serverCmd and
// finished with exitCode.
func (s *AppProxySuite) publish(env *factory.MockEnv, serverCmd string, exitCode int64) {
	snapshot, err := json.Marshal(deploy.ConfigSnapshot{
		BuildConfig: &buildconf.BuildConf{ServerCmd: serverCmd},
	})

	s.Require().NoError(err)

	s.MockDeployment(env, map[string]any{
		"ConfigCopy": snapshot,
		"ExitCode":   null.NewInt(exitCode, true),
		"Published":  deploy.PublishedInfo{{EnvID: env.ID}},
	})
}

// check posts a status check for env as its app owner.
func (s *AppProxySuite) check(appl *factory.MockApp, env *factory.MockEnv) shttptest.Response {
	return s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
	})
}

// Test_Static_Success verifies that a static deployment is reported from its
// build result without requesting the preview.
func (s *AppProxySuite) Test_Static_Success() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	s.publish(env, "", 0)

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "static", "healthy": true }`, response.String())
	s.Equal("", s.previewHost.Load())
}

func (s *AppProxySuite) Test_Static_FailedBuild() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	s.publish(env, "", 1)

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "static", "healthy": false }`, response.String())
}

func (s *AppProxySuite) Test_NotPublished() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "none", "healthy": false }`, response.String())
	s.Equal("", s.previewHost.Load())
}

// Test_Server_NotFoundIsHealthy verifies that a server answering 404 on / is up.
func (s *AppProxySuite) Test_Server_NotFoundIsHealthy() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl, map[string]any{"Name": "staging"})
	s.publish(env, "node server.js", 0)
	s.previewStatus = http.StatusNotFound

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "server", "healthy": true, "status": 404 }`, response.String())
	s.Equal(appl.DisplayName+"--staging.stormkit.test", s.previewHost.Load())
}

func (s *AppProxySuite) Test_Server_ErrorIsUnhealthy() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	s.publish(env, "node server.js", 0)
	s.previewStatus = http.StatusInternalServerError

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "server", "healthy": false, "status": 500 }`, response.String())
}

func (s *AppProxySuite) Test_Server_NotResponding() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	s.publish(env, "node server.js", 0)
	s.preview.Close()

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "server", "healthy": false }`, response.String())
}

// Test_Server_IgnoresURL verifies that a URL in the body does not pick the host.
func (s *AppProxySuite) Test_Server_IgnoresURL() {
	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	s.publish(env, "node server.js", 0)

	response := s.post(appl.UserID, map[string]string{
		"appId": appl.ID.String(),
		"envId": env.ID.String(),
		"url":   "http://127.0.0.1:6379",
	})

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "server", "healthy": true, "status": 200 }`, response.String())
	s.Equal(appl.DisplayName+".stormkit.test", s.previewHost.Load())
}

// Test_Server_RedirectIsHealthy verifies that a redirect counts as up and its
// target is never requested.
func (s *AppProxySuite) Test_Server_RedirectIsHealthy() {
	var hits atomic.Int32

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))

	defer target.Close()

	s.preview.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	})

	appl := s.MockApp(nil)
	env := s.MockEnv(appl)
	s.publish(env, "node server.js", 0)

	response := s.check(appl, env)

	s.Equal(http.StatusOK, response.Code)
	s.JSONEq(`{ "kind": "server", "healthy": true, "status": 307 }`, response.String())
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
	s.publish(env, "node server.js", 0)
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
	s.publish(env, "node server.js", 0)

	response := s.check(appl, env)

	s.Equal(http.StatusNotFound, response.Code)
	s.Equal("", s.previewHost.Load())
}

func TestAppProxy(t *testing.T) {
	suite.Run(t, &AppProxySuite{})
}
