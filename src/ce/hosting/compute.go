package hosting

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
)

// Headers between Stormkit Cloud and compute runners. Stormkit Cloud resolves
// the host as usual, then forwards the request to the team's runner with the
// config attached, signed with a secret it shares with that runner.
const (
	// ComputeConfigHeader holds the base64-encoded JSON of a ComputeConfig.
	ComputeConfigHeader = "Stormkit-Compute-Config"

	// ComputeSignatureHeader signs the config header for the request's host,
	// as t=<unix seconds>,v1=<hex HMAC-SHA256>.
	ComputeSignatureHeader = "Stormkit-Compute-Signature"

	// LogsHeader carries a function's logs back to Stormkit Cloud, which
	// stores them and removes the header. The value is base64-encoded JSON.
	LogsHeader = "Stormkit-Logs"
)

// maxComputeSignatureAge absorbs clock drift between Cloud and the runner.
const maxComputeSignatureAge = 5 * time.Minute

// maxLogsHeaderBytes keeps the logs header well under proxy limits. The
// newest logs are kept.
const maxLogsHeaderBytes = 64 << 10

var errComputeSignature = errors.New("invalid compute signature")

// ComputeConfig is what Stormkit Cloud attaches to a forwarded request.
type ComputeConfig struct {
	Config *appconf.Config `json:"config"`

	// Links are short-lived links to the deployment's zips, by location.
	Links map[string]string `json:"links,omitempty"`
}

// SignComputeConfigParams is what a compute signature covers.
type SignComputeConfigParams struct {
	Secret string
	Host   string
	Config string // Value of the config header
	Time   time.Time
}

// SignComputeConfig returns the signature header for a config header.
func SignComputeConfig(p SignComputeConfigParams) string {
	t := strconv.FormatInt(p.Time.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(p.Secret))
	fmt.Fprintf(mac, "%s.%s.%s", t, p.Host, p.Config)

	return fmt.Sprintf("t=%s,v1=%s", t, hex.EncodeToString(mac.Sum(nil)))
}

type computeConfigParams struct {
	Request *http.Request
	Host    string
}

// computeConfig returns the config Stormkit Cloud attached to the request,
// after checking its signature. The headers never reach the app.
func computeConfig(p computeConfigParams) (*appconf.Config, error) {
	value := p.Request.Header.Get(ComputeConfigHeader)
	signature := p.Request.Header.Get(ComputeSignatureHeader)

	p.Request.Header.Del(ComputeConfigHeader)
	p.Request.Header.Del(ComputeSignatureHeader)

	secret := os.Getenv("STORMKIT_COMPUTE_SECRET")

	if len(secret) < 32 || value == "" {
		return nil, errComputeSignature
	}

	t, _, _ := strings.Cut(strings.TrimPrefix(signature, "t="), ",")
	ts, err := strconv.ParseInt(t, 10, 64)

	if err != nil {
		return nil, errComputeSignature
	}

	signedAt := time.Unix(ts, 0)

	if age := time.Since(signedAt); age > maxComputeSignatureAge || age < -maxComputeSignatureAge {
		return nil, errComputeSignature
	}

	expected := SignComputeConfig(SignComputeConfigParams{Secret: secret, Host: p.Host, Config: value, Time: signedAt})

	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return nil, errComputeSignature
	}

	data, err := base64.StdEncoding.DecodeString(value)

	if err != nil {
		return nil, err
	}

	cnf := &ComputeConfig{}

	if err := json.Unmarshal(data, cnf); err != nil {
		return nil, err
	}

	integrations.AddDownloadLinks(cnf.Links)

	return cnf.Config, nil
}

type withLogsHeaderParams struct {
	Headers http.Header
	Logs    []integrations.Log
}

// withLogsHeader returns the headers with the logs attached.
func withLogsHeader(p withLogsHeaderParams) http.Header {
	headers, logs := p.Headers, p.Logs

	if headers == nil {
		headers = http.Header{}
	}

	headers.Del(LogsHeader)

	for len(logs) > 0 {
		data, err := json.Marshal(logs)

		if err != nil {
			return headers
		}

		if value := base64.StdEncoding.EncodeToString(data); len(value) <= maxLogsHeaderBytes {
			headers.Set(LogsHeader, value)
			return headers
		}

		logs = logs[len(logs)/2+len(logs)%2:]
	}

	return headers
}
