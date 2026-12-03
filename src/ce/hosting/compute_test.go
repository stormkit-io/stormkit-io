package hosting_test

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/ce/hosting"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stretchr/testify/suite"
)

const computeSecret = "0123456789abcdef0123456789abcdef"

// computeFunction answers like Stormkit's function wrapper, which returns
// the function's console output as logs.
const computeFunction = `
export const handler = async (event) => ({
  status: 200,
  body: "rendered " + event.path + " " + (process.env.GREETING || ""),
  logs: [{ ts: 1, msg: "rendering " + event.path, level: "info" }],
});
`

type ComputeSuite struct {
	suite.Suite

	storage *httptest.Server
	handler http.Handler
}

func (s *ComputeSuite) SetupTest() {
	zips := map[string][]byte{
		"/sk-client.zip": s.zip("index.html", "<h1>Hello</h1>"),
		"/sk-server.zip": s.zip("server.mjs", computeFunction),
	}

	s.storage = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(zips[r.URL.Path])
	}))

	s.T().Setenv("STORMKIT_COMPUTE", "true")
	s.T().Setenv("STORMKIT_COMPUTE_SECRET", computeSecret)

	integrations.CachedClient = integrations.HCloudLinks(s.T().TempDir())

	router := shttp.NewRouter()
	router.RegisterService(hosting.Services)
	s.handler = router.Handler()
}

func (s *ComputeSuite) TearDownTest() {
	s.storage.Close()
	integrations.CachedClient = nil
}

func (s *ComputeSuite) zip(name, content string) []byte {
	buf := &bytes.Buffer{}
	w := zip.NewWriter(buf)

	f, err := w.Create(name)
	s.Require().NoError(err)

	_, err = f.Write([]byte(content))
	s.Require().NoError(err)
	s.Require().NoError(w.Close())

	return buf.Bytes()
}

// forward sends a request as Stormkit Cloud forwards it, with the host's
// config attached and signed with secret.
func (s *ComputeSuite) forward(path, secret string) *httptest.ResponseRecorder {
	data, err := json.Marshal(hosting.ComputeConfig{
		Config: &appconf.Config{
			AppID:            1,
			EnvID:            2,
			DeploymentID:     3,
			Domains:          []string{"www.example.org"},
			IsPublished:      true,
			StorageLocation:  "hcloud:artifacts/1/3/sk-client.zip",
			FunctionLocation: "hcloud:artifacts/1/3/sk-server.zip/server.mjs:handler",
			EnvVariables:     map[string]string{"GREETING": "hi"},
			StaticFiles:      appconf.StaticFileConfig{"/index.html": {FileName: "index.html"}},
		},
		Links: map[string]string{
			"hcloud:artifacts/1/3/sk-client.zip": s.storage.URL + "/sk-client.zip",
			"hcloud:artifacts/1/3/sk-server.zip": s.storage.URL + "/sk-server.zip",
		},
	})

	s.Require().NoError(err)

	value := base64.StdEncoding.EncodeToString(data)

	r := httptest.NewRequest(http.MethodGet, "http://www.example.org"+path, nil)
	r.Header.Set(hosting.ComputeConfigHeader, value)
	r.Header.Set(hosting.ComputeSignatureHeader, hosting.SignComputeConfig(hosting.SignComputeConfigParams{
		Secret: secret,
		Host:   "www.example.org",
		Config: value,
		Time:   time.Now(),
	}))

	w := httptest.NewRecorder()
	s.handler.ServeHTTP(w, r)

	return w
}

func (s *ComputeSuite) Test_ServesStaticFiles() {
	w := s.forward("/", computeSecret)

	s.Equal(http.StatusOK, w.Code)
	s.Contains(w.Body.String(), "<h1>Hello</h1>")
}

// Test_RunsFunctions verifies that the function runs with the environment's
// variables, and that its logs return in a header for Stormkit Cloud.
func (s *ComputeSuite) Test_RunsFunctions() {
	w := s.forward("/about", computeSecret)

	s.Equal(http.StatusOK, w.Code)
	s.Equal("rendered /about hi", w.Body.String())

	data, err := base64.StdEncoding.DecodeString(w.Header().Get(hosting.LogsHeader))
	s.Require().NoError(err)

	logs := []integrations.Log{}
	s.Require().NoError(json.Unmarshal(data, &logs))
	s.Equal([]integrations.Log{{Timestamp: 1, Message: "rendering /about", Level: "info"}}, logs)
}

// Test_RejectsUnsigned verifies that only Stormkit Cloud can attach a config.
func (s *ComputeSuite) Test_RejectsUnsigned() {
	s.Equal(http.StatusNotFound, s.forward("/", "another-secret-another-secret-xx").Code)

	r := httptest.NewRequest(http.MethodGet, "http://www.example.org/", nil)
	w := httptest.NewRecorder()
	s.handler.ServeHTTP(w, r)

	s.Equal(http.StatusNotFound, w.Code)
}

func TestComputeSuite(t *testing.T) {
	suite.Run(t, new(ComputeSuite))
}
