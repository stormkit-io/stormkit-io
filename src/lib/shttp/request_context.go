package shttp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/model"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp/shttperr"
	"github.com/stormkit-io/stormkit-io/src/lib/utils"
)

// File is a struct that represent an uploaded file.
type File struct {
	Name     string
	Contents []byte
	Length   int64
	Error    error
}

// RequestContext is the context for the current request.
type RequestContext struct {
	*http.Request
	writer http.ResponseWriter

	// StartTime is the time when the request was first received.
	StartTime time.Time

	parsedURL url.Values
}

// NewRequestContext returns a new context object.
func NewRequestContext(req *http.Request) *RequestContext {
	if req == nil {
		req = &http.Request{}
	}

	return &RequestContext{
		Request: req,
	}
}

// Http methods
const (
	MethodPost    = http.MethodPost
	MethodGet     = http.MethodGet
	MethodPut     = http.MethodPut
	MethodDelete  = http.MethodDelete
	MethodOptions = http.MethodOptions
	MethodHead    = http.MethodHead
	MethodPatch   = http.MethodPatch
)

// SetWriter allows setting a different writer than http.ResponseWriter.
// It is mostly used for test purposes.
func (r *RequestContext) SetWriter(w http.ResponseWriter) {
	r.writer = w
}

// Writer returns the ResponseWriter object.
func (r *RequestContext) Writer() http.ResponseWriter {
	return r.writer
}

// Vars returns the route parameters.
func (r *RequestContext) Vars() map[string]string {
	if r.Request == nil {
		return map[string]string{}
	}

	return mux.Vars(r.Request)
}

// URL returns the current request's url. Its host is HostName(), the same
// host hosting picks the site with, so links built from it always point back
// to that site, whatever the Host header or an absolute request URI says.
func (r *RequestContext) URL() *url.URL {
	if r.Request == nil {
		return &url.URL{}
	}

	u := r.Request.URL

	// In case it is localhost, the scheme will be empty.
	if r.Request.TLS != nil {
		u.Scheme = "https"
	} else if u.Scheme == "" {
		u.Scheme = "http"
	}

	if host := r.HostName(); host != "" {
		u.Host = host
	}

	return u
}

// RemoteAddr returns the remote address. It first checks for X-Fowarded-*
// headers and if either the ip or the port is missing returns the request.RemoteAddr.
func (r *RequestContext) RemoteAddr() string {
	return RemoteAddr(r.Request)
}

// RemoteIP returns only the IP part of the remote address, guaranteed to be a
// plain IP string with no port suffix.
func (r *RequestContext) RemoteIP() string {
	addr := r.RemoteAddr()

	if ip, _, err := net.SplitHostPort(addr); err == nil {
		addr = ip
	}

	return strings.TrimSpace(addr)
}

// RemotePort returns only the port part of the remote address, or an empty
// string if the port cannot be determined.
func (r *RequestContext) RemotePort() string {
	addr := r.RemoteAddr()

	if _, port, err := net.SplitHostPort(addr); err == nil {
		return port
	}

	return ""
}

// Query returns the query parameters.
func (r *RequestContext) Query() url.Values {
	if r.Request == nil {
		return url.Values{}
	}

	if r.parsedURL == nil && r.Request.URL != nil {
		r.parsedURL = r.Request.URL.Query()
	}

	return r.parsedURL
}

// ResetQuery clears the cached parsed query so that the next call to Query()
// re-parses Request.URL.RawQuery. Call this after mutating RawQuery directly.
func (r *RequestContext) ResetQuery() {
	r.parsedURL = nil
}

// Headers returns the request headers in a map[string]string.
func (r *RequestContext) Headers() http.Header {
	if r.Request == nil {
		return http.Header{}
	}

	return r.Request.Header
}

// HostName returns the host name from the request: the X-Forwarded-Host
// header, the Host header or the URL host, the first that is a valid host.
// Links are built from it, so a value that could carry a user, a path or
// another host into a URL (app--env--@evil.example/.stormkit.dev) is skipped.
//
// X-Forwarded-Host is read only when STORMKIT_TRUST_PROXY_HEADERS is true:
// otherwise the visitor sets it, and could pick a site other than the one
// the Host header names.
func (r *RequestContext) HostName() string {
	if r.Request == nil {
		return ""
	}

	candidates := []string{}

	if config.Get().TrustProxyHeaders {
		candidates = append(candidates, r.Request.Header.Get("X-Forwarded-Host"))
	}

	candidates = append(candidates, r.Request.Host)

	if r.Request.URL != nil {
		candidates = append(candidates, r.Request.URL.Host)
	}

	for _, host := range candidates {
		if IsValidHost(host) {
			return host
		}
	}

	return ""
}

// IsValidHost reports whether host is a non-empty host name, IPv4 or
// bracketed IPv6 address, with an optional port, and nothing else.
func IsValidHost(host string) bool {
	if host == "" {
		return false
	}

	for _, c := range host {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '-', c == '.', c == '_', c == ':', c == '[', c == ']':
		default:
			return false
		}
	}

	return true
}

// Post parses the request body and returns the post data.
func (r *RequestContext) Post(out any) error {
	if r.Request == nil || r.Request.Body == nil {
		return nil
	}

	contents, err := io.ReadAll(r.Request.Body)

	if err != nil {
		return err
	}

	defer func() {
		r.Request.Body = io.NopCloser(bytes.NewBuffer(contents))
	}()

	if err = json.Unmarshal(contents, out); err != nil {
		verr := &shttperr.ValidationError{}
		verr.SetError("error", fmt.Sprintf("Cannot unmarshal request: %s", err.Error()))
		return verr
	}

	if m, ok := out.(model.Model); ok {
		if errs := m.Validate(); errs != nil {
			return errs
		}
	}

	return nil
}

// UploadedFile returns
func (r *RequestContext) UploadedFile(key string) (*File, error) {
	var Buf bytes.Buffer
	file, header, err := r.Request.FormFile(key)

	if err != nil {
		return nil, err
	}

	defer file.Close()
	name := strings.Split(header.Filename, ".")

	f := &File{
		Name:     name[0],
		Contents: Buf.Bytes(),
	}

	f.Length, f.Error = io.Copy(&Buf, file)
	Buf.Reset()
	return f, nil
}

// Redirect redirects the url.
func (r *RequestContext) Redirect(url string, status int) {
	if status == 0 {
		status = http.StatusFound
	}

	http.Redirect(r.writer, r.Request, url, status)
}

// RemoteAddr returns the remote address. When STORMKIT_TRUST_PROXY_HEADERS is
// true it reads from X-Forwarded-For / X-Real-IP set by an upstream proxy.
// Otherwise it uses the real socket address so clients cannot spoof it, except
// on loopback connections: those come from this server proxying a request to
// a site it serves itself, and carry the visitor's address in the headers.
//
// A proxy appends to X-Forwarded-For what the client sent, so the client IP is
// taken from the right of the list (see utils.ForwardedClientIP), not the left.
func RemoteAddr(r *http.Request) string {
	if !config.Get().TrustProxyHeaders && !isLoopback(r.RemoteAddr) {
		return r.RemoteAddr
	}

	trusted := config.Get().TrustedProxies
	addr := utils.ForwardedClientIP(utils.ForwardedClientIPParams{
		Header:         r.Header.Get("X-Forwarded-For"),
		TrustedProxies: trusted,
	})
	port := r.Header.Get("X-Forwarded-Port")

	if addr == "" {
		addr = utils.ForwardedClientIP(utils.ForwardedClientIPParams{
			Header:         r.Header.Get("X-Real-IP"),
			TrustedProxies: trusted,
		})
	}

	if port == "" {
		port = r.Header.Get("X-Real-Port")
	}

	if addr == "" && port == "" {
		return r.RemoteAddr
	}

	if port == "" {
		return addr
	}

	return net.JoinHostPort(addr, port)
}

// isLoopback reports whether addr (host:port) is a loopback address.
func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)

	if err != nil {
		return false
	}

	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}
