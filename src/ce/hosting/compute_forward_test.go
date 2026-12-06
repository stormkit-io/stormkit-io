package hosting_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/admin"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/ce/api/app/deploy"
	"github.com/stormkit-io/stormkit-io/src/ce/hosting"
	jobs "github.com/stormkit-io/stormkit-io/src/ce/workerserver"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/pool"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
	"github.com/stretchr/testify/suite"
)

type ComputeForwardSuite struct {
	suite.Suite

	vm       *httptest.Server
	received *http.Request
	records  chan *jobs.HostingRecord
	handler  http.Handler
}

func (s *ComputeForwardSuite) SetupTest() {
	s.received = nil

	s.vm = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.received = r.Clone(r.Context())

		if r.URL.Path == "/slow" {
			time.Sleep(time.Second)
		}

		logs, _ := json.Marshal([]integrations.Log{{Timestamp: 1, Message: "from the vm", Level: "info"}})

		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set(hosting.LogsHeader, base64.StdEncoding.EncodeToString(logs))
		w.Write([]byte("served by the vm"))
	}))

	s.records = make(chan *jobs.HostingRecord, 10)

	headers, err := deploy.ParseHeaders("/*\n  X-Custom: yes")
	s.Require().NoError(err)

	hosting.WaitArtifacts()
	hosting.ResetBatcher(pool.New(
		pool.WithSize(1),
		pool.WithFlushInterval(time.Hour),
		pool.WithFlusher(pool.FlusherFunc(func(items []any) {
			for _, item := range items {
				if record, ok := item.(*jobs.HostingRecord); ok {
					s.records <- record
				}
			}
		})),
	))

	hosting.SetFetchConfigFn(func(name string) ([]*appconf.Config, error) {
		return []*appconf.Config{{
			AppID:          1,
			EnvID:          2,
			DeploymentID:   3,
			BillingUserID:  types.ID(4),
			IsPublished:    true,
			CertKey:        "cert-key",
			CertValue:      "cert-value",
			ComputeAddress: strings.TrimPrefix(s.vm.URL, "http://"),
			ComputeSecret:  computeSecret,
			Redirects:      []deploy.Redirect{{From: "/old", To: "/new", Status: http.StatusFound}},
			CustomHeaders:  headers,
		}}, nil
	})

	cnf := admin.MustConfig().Clone()
	cnf.DomainConfig = &admin.DomainConfig{Dev: "https://stormkit.dev"}
	admin.SetConfig(&cnf)

	router := shttp.NewRouter()
	router.RegisterService(hosting.Services)
	s.handler = router.Handler()
}

func (s *ComputeForwardSuite) TearDownTest() {
	admin.ResetCache(context.Background())
	s.vm.Close()
	hosting.WaitArtifacts()
	hosting.ResetFetchConfigFn()
	hosting.InvalidateAppCache("app.example.org")
}

// get sends a visitor's request for path.
func (s *ComputeForwardSuite) get(path string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "http://app.example.org"+path, nil)

	for k, v := range headers {
		r.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	s.handler.ServeHTTP(w, r)

	return w
}

// Test_Forwards verifies that the request reaches the app's machine with a
// signed config, and that the response comes back with Cloud's custom
// headers and without the logs, which are stored instead.
func (s *ComputeForwardSuite) Test_Forwards() {
	w := s.get("/about?x=1", nil)

	s.Equal(http.StatusOK, w.Code)
	s.Equal("served by the vm", w.Body.String())
	s.Equal("yes", w.Header().Get("X-Custom"))
	s.Empty(w.Header().Get(hosting.LogsHeader))

	s.Require().NotNil(s.received)
	s.Equal("/about?x=1", s.received.URL.RequestURI())
	s.Equal("app.example.org", s.received.Host)

	value := s.received.Header.Get(hosting.ComputeConfigHeader)
	signature := s.received.Header.Get(hosting.ComputeSignatureHeader)
	t, _, _ := strings.Cut(strings.TrimPrefix(signature, "t="), ",")

	s.Equal(hosting.SignComputeConfig(hosting.SignComputeConfigParams{
		Secret: computeSecret,
		Host:   "app.example.org",
		Config: value,
		Time:   time.Unix(int64(utils.StringToInt(t)), 0),
	}), signature)

	data, err := base64.StdEncoding.DecodeString(value)
	s.Require().NoError(err)

	cnf := hosting.ComputeConfig{}
	s.Require().NoError(json.Unmarshal(data, &cnf))
	s.Equal(types.ID(3), cnf.Config.DeploymentID)
	s.Empty(cnf.Config.CertKey)
	s.Empty(cnf.Config.CertValue)

	select {
	case record := <-s.records:
		s.Equal([]integrations.Log{{Timestamp: 1, Message: "from the vm", Level: "info"}}, record.Logs)
		s.False(record.FunctionInvoked)
	case <-time.After(5 * time.Second):
		s.Fail("no hosting record was queued")
	}
}

// Test_RedirectsStayOnCloud verifies that redirects are answered before
// forwarding.
func (s *ComputeForwardSuite) Test_RedirectsStayOnCloud() {
	w := s.get("/old", nil)

	s.Equal(http.StatusFound, w.Code)
	s.Nil(s.received)
}

// Test_OverwritesVisitorHeaders verifies that a visitor cannot pass their own
// config to the machine.
func (s *ComputeForwardSuite) Test_OverwritesVisitorHeaders() {
	s.get("/", map[string]string{
		hosting.ComputeConfigHeader:    "forged",
		hosting.ComputeSignatureHeader: "forged",
	})

	s.Require().NotNil(s.received)
	s.NotEqual("forged", s.received.Header.Get(hosting.ComputeConfigHeader))
	s.NotEqual("forged", s.received.Header.Get(hosting.ComputeSignatureHeader))
}

// Test_MachineDown verifies that visitors get a 502 that does not reveal the
// machine's private address.
func (s *ComputeForwardSuite) Test_MachineDown() {
	address := strings.TrimPrefix(s.vm.URL, "http://")
	s.vm.Close()

	w := s.get("/", nil)
	body, err := io.ReadAll(w.Body)
	s.Require().NoError(err)

	s.Equal(http.StatusBadGateway, w.Code)
	s.Contains(string(body), "The server running this app is not reachable")
	s.NotContains(string(body), address)
}

// Test_SlowApp verifies that an app slower than the proxy timeout gets a 504
// that blames the response time, not the machine being unreachable.
func (s *ComputeForwardSuite) Test_SlowApp() {
	timeout := config.Get().HTTPTimeouts.ProxyTimeout
	config.Get().HTTPTimeouts.ProxyTimeout = 100 * time.Millisecond

	defer func() { config.Get().HTTPTimeouts.ProxyTimeout = timeout }()

	w := s.get("/slow", nil)
	body, err := io.ReadAll(w.Body)
	s.Require().NoError(err)

	s.Equal(http.StatusGatewayTimeout, w.Code)
	s.Contains(string(body), "took too long to respond")
	s.NotContains(string(body), strings.TrimPrefix(s.vm.URL, "http://"))
}

func TestComputeForwardSuite(t *testing.T) {
	suite.Run(t, new(ComputeForwardSuite))
}
