package hosting

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app/appconf"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stormkit-io/stormkit-io/src/lib/slog"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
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

// computeDialTimeout bounds connecting to a machine. Machines sit on the
// same private network as Cloud hosting, so a healthy one answers at once; an
// unreachable one would otherwise hold the visitor for the default 30 seconds.
const computeDialTimeout = 3 * time.Second

var errComputeSignature = errors.New("invalid compute signature")

// Errors visitors see when forwarding to the app's machine fails. The
// underlying errors name the machine's private address, so they are logged
// instead.
var (
	errComputeUnreachable = errors.New("The server running this app is not reachable. Please try again shortly.")
	errComputeTimeout     = errors.New("The server running this app took too long to respond.")
	errComputeFailed      = errors.New("The server running this app returned an invalid response.")
)

// computeErrorLogInterval is how often a failing app's forwarding errors are
// logged. A machine that is down fails every request to its apps.
const computeErrorLogInterval = time.Minute

// computeErrorLog limits forwarding error logs to one per app per interval.
type computeErrorLog struct {
	mu   sync.Mutex
	last map[types.ID]time.Time
}

var computeErrors = &computeErrorLog{last: map[types.ID]time.Time{}}

// allow reports whether an error of the app may be logged at now.
func (l *computeErrorLog) allow(appID types.ID, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if last, ok := l.last[appID]; ok && now.Sub(last) < computeErrorLogInterval {
		return false
	}

	l.last[appID] = now

	return true
}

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

// forwardsToCompute reports whether this request runs on the team's own
// machine rather than here.
func (r *RequestServer) forwardsToCompute() bool {
	cnf := r.req.Host.Config

	return !config.IsCompute() && cnf != nil && cnf.ComputeAddress != "" && cnf.ComputeSecret != ""
}

// forwardToCompute proxies the request to the app's machine, with the host
// config and links to the deployment's zips attached and signed. Its logs
// come back in a header, which is stored and removed.
func (r *RequestServer) forwardToCompute() *shttp.Response {
	cnf := *r.req.Host.Config

	// The machine serves plain HTTP behind Stormkit Cloud; the certificate
	// stays here. Snippets are injected here, like custom headers, when the
	// response comes back.
	cnf.CertKey = ""
	cnf.CertValue = ""
	cnf.Snippets = nil

	links := map[string]string{}

	if client, ok := integrations.Provider().(*integrations.HCloudClient); ok {
		for _, location := range []string{cnf.StorageLocation, cnf.FunctionLocation, cnf.APILocation} {
			if !strings.HasPrefix(location, "hcloud:") {
				continue
			}

			zip, link, err := client.DownloadLink(r.req.Context(), location)

			if err != nil {
				return r.Error(err)
			}

			links[zip] = link
		}
	}

	data, err := json.Marshal(ComputeConfig{Config: &cnf, Links: links})

	if err != nil {
		return r.Error(err)
	}

	value := base64.StdEncoding.EncodeToString(data)

	r.req.Header.Set(ComputeConfigHeader, value)
	r.req.Header.Set(ComputeSignatureHeader, SignComputeConfig(SignComputeConfigParams{
		Secret: cnf.ComputeSecret,
		Host:   r.req.Host.Name,
		Config: value,
		Time:   time.Now(),
	}))

	res := shttp.Proxy(r.req.RequestContext, shttp.ProxyArgs{
		Target:          "http://" + r.req.Host.Name + r.req.URL().RequestURI(),
		DialAddr:        cnf.ComputeAddress,
		DialTimeout:     computeDialTimeout,
		FollowRedirects: utils.Ptr(false),
	})

	if res.Error != nil {
		return r.computeError(computeErrorParams{AppID: cnf.AppID, Err: res.Error})
	}

	r.logs = readLogsHeader(res.Headers)

	return res
}

type computeErrorParams struct {
	AppID types.ID
	Err   error
}

// computeError tells visitors whether the app's machine could not be reached
// or was too slow, without revealing its address.
func (r *RequestServer) computeError(p computeErrorParams) *shttp.Response {
	visible, status := errComputeFailed, http.StatusBadGateway

	var dialErr *shttp.DialError
	var netErr net.Error

	switch {
	case errors.As(p.Err, &dialErr):
		visible = errComputeUnreachable
	case errors.As(p.Err, &netErr) && netErr.Timeout():
		visible, status = errComputeTimeout, http.StatusGatewayTimeout
	}

	if computeErrors.allow(p.AppID, time.Now()) {
		slog.Errorf("compute forwarding failed for app %d (logged at most once per %s): %v", p.AppID, computeErrorLogInterval, p.Err)
	}

	res := r.Error(visible)
	res.Status = status

	return res
}

// readLogsHeader returns the logs a compute runner attached, and removes
// them from the response.
func readLogsHeader(headers http.Header) []integrations.Log {
	value := headers.Get(LogsHeader)
	headers.Del(LogsHeader)

	if value == "" {
		return nil
	}

	data, err := base64.StdEncoding.DecodeString(value)

	if err != nil {
		return nil
	}

	logs := []integrations.Log{}

	if err := json.Unmarshal(data, &logs); err != nil {
		return nil
	}

	return logs
}
