package shttp_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/lib/config"
	"github.com/stormkit-io/stormkit-io/src/lib/shttp"
	"github.com/stretchr/testify/suite"
)

type RemoteIPSuite struct {
	suite.Suite
}

func (s *RemoteIPSuite) AfterTest(_, _ string) {
	config.Get().TrustProxyHeaders = false
	config.Get().TrustedProxies = nil
}

func (s *RemoteIPSuite) newReq(remoteAddr string, headers map[string]string) *shttp.RequestContext {
	h := http.Header{}

	for k, v := range headers {
		h.Set(k, v)
	}

	return &shttp.RequestContext{
		Request: &http.Request{
			RemoteAddr: remoteAddr,
			Header:     h,
		},
	}
}

func (s *RemoteIPSuite) Test_RemoteIP_SocketAddr() {
	req := s.newReq("1.2.3.4:5678", nil)

	s.Equal("1.2.3.4", req.RemoteIP())
	s.Equal("5678", req.RemotePort())
}

func (s *RemoteIPSuite) Test_RemoteIP_NoPort() {
	req := s.newReq("1.2.3.4", nil)

	s.Equal("1.2.3.4", req.RemoteIP())
	s.Equal("", req.RemotePort())
}

func (s *RemoteIPSuite) Test_RemoteIP_TrustProxy_XForwardedFor() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("10.0.0.1:9999", map[string]string{
		"X-Forwarded-For":  "1.2.3.4",
		"X-Forwarded-Port": "443",
	})

	s.Equal("1.2.3.4", req.RemoteIP())
	s.Equal("443", req.RemotePort())
}

func (s *RemoteIPSuite) Test_RemoteIP_TrustProxy_CommaSeparated() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("10.0.0.1:9999", map[string]string{
		"X-Forwarded-For": "1.2.3.4, 5.6.7.8, 9.10.11.12",
	})

	s.Equal("9.10.11.12", req.RemoteIP(), "the entry the trusted proxy appended")
}

// Test_RemoteIP_TrustProxy_SkipsPrivateHops verifies that an internal proxy
// appending its own private address does not hide the visitor.
func (s *RemoteIPSuite) Test_RemoteIP_TrustProxy_SkipsPrivateHops() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("10.0.0.1:9999", map[string]string{
		"X-Forwarded-For":  "6.6.6.6, 203.0.113.7, 10.0.0.5",
		"X-Forwarded-Port": "443",
	})

	s.Equal("203.0.113.7", req.RemoteIP())
	s.Equal("443", req.RemotePort())
}

// Test_RemoteIP_TrustProxy_SkipsTrustedProxies verifies that a public proxy
// in STORMKIT_TRUSTED_PROXIES (e.g. a CDN in front of the load balancer) is
// skipped like an internal hop.
func (s *RemoteIPSuite) Test_RemoteIP_TrustProxy_SkipsTrustedProxies() {
	config.Get().TrustProxyHeaders = true
	config.Get().TrustedProxies = config.ParseTrustedProxies("104.16.0.0/13")

	req := s.newReq("10.0.0.1:9999", map[string]string{
		"X-Forwarded-For": "6.6.6.6, 198.51.100.9, 104.16.0.1",
	})

	s.Equal("198.51.100.9", req.RemoteIP())
}

func (s *RemoteIPSuite) Test_RemoteIP_TrustProxy_IPv6WithPort() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("10.0.0.1:9999", map[string]string{
		"X-Forwarded-For":  "2001:db8::1",
		"X-Forwarded-Port": "443",
	})

	s.Equal("2001:db8::1", req.RemoteIP())
	s.Equal("443", req.RemotePort())
}

func (s *RemoteIPSuite) Test_RemoteIP_TrustProxy_NoProxyHeaders() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("1.2.3.4:5678", nil)

	s.Equal("1.2.3.4", req.RemoteIP())
	s.Equal("5678", req.RemotePort())
}

func (s *RemoteIPSuite) Test_RemoteIP_NoTrustProxy_IgnoresXFF() {
	req := s.newReq("1.2.3.4:5678", map[string]string{
		"X-Forwarded-For": "9.9.9.9",
	})

	s.Equal("1.2.3.4", req.RemoteIP())
	s.Equal("5678", req.RemotePort())
}

// Test_RemoteIP_NoTrustProxy_LoopbackUsesXFF verifies a loopback connection,
// which is this server proxying to a site it serves, carries the visitor's
// address even when proxy headers are not trusted.
func (s *RemoteIPSuite) Test_RemoteIP_NoTrustProxy_LoopbackUsesXFF() {
	for _, addr := range []string{"127.0.0.1:51234", "[::1]:51234"} {
		req := s.newReq(addr, map[string]string{
			"X-Forwarded-For":  "203.0.113.7",
			"X-Forwarded-Port": "40000",
		})

		s.Equal("203.0.113.7", req.RemoteIP(), addr)
		s.Equal("40000", req.RemotePort(), addr)
	}
}

func (s *RemoteIPSuite) Test_RemoteIP_NoTrustProxy_LoopbackWithoutXFF() {
	req := s.newReq("127.0.0.1:51234", nil)

	s.Equal("127.0.0.1", req.RemoteIP())
	s.Equal("51234", req.RemotePort())
}

func TestRemoteIPSuite(t *testing.T) {
	suite.Run(t, new(RemoteIPSuite))
}

type RequestURLSuite struct {
	suite.Suite
}

func (s *RequestURLSuite) AfterTest(_, _ string) {
	config.Get().TrustProxyHeaders = false
}

// newReq builds a request the way net/http parses an origin-form request
// line: an empty URL host and the Host header in Request.Host.
func (s *RequestURLSuite) newReq(host string, headers map[string]string) *shttp.RequestContext {
	h := http.Header{}

	for k, v := range headers {
		h.Set(k, v)
	}

	return &shttp.RequestContext{
		Request: &http.Request{
			Host:   host,
			Header: h,
			URL:    &url.URL{Path: "/docs"},
		},
	}
}

func (s *RequestURLSuite) Test_URL_HostHeader() {
	req := s.newReq("app.example.com", nil)

	s.Equal("http://app.example.com/docs", req.URL().String())
}

// Test_URL_ForwardedHostWinsOverHost verifies that, behind a trusted proxy,
// the URL carries the host the site was picked with, so a forged Host header
// cannot end up in links.
func (s *RequestURLSuite) Test_URL_ForwardedHostWinsOverHost() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("attacker.example", map[string]string{
		"X-Forwarded-Host": "app.example.com",
	})

	s.Equal("app.example.com", req.URL().Host)
}

// Test_URL_AbsoluteFormIgnoresRequestURIHost verifies that an absolute request
// URI (GET https://attacker.example/ HTTP/1.1) does not set the URL host.
func (s *RequestURLSuite) Test_URL_AbsoluteFormIgnoresRequestURIHost() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("attacker.example", map[string]string{
		"X-Forwarded-Host": "app.example.com",
	})

	req.Request.URL.Host = "attacker.example"

	s.Equal("app.example.com", req.URL().Host)
}

// Test_HostName_SkipsInvalidForwardedHost verifies that a forwarded host that
// would put a user part and another host into a link is ignored.
func (s *RequestURLSuite) Test_HostName_SkipsInvalidForwardedHost() {
	config.Get().TrustProxyHeaders = true

	req := s.newReq("app.stormkit.dev", map[string]string{
		"X-Forwarded-Host": "app--production--@evil.example.net/.stormkit.dev",
	})

	s.Equal("app.stormkit.dev", req.HostName())
	s.Equal("http://app.stormkit.dev/docs", req.URL().String())
}

// Test_HostName_UntrustedForwardedHost verifies that without a trusted proxy
// the visitor's X-Forwarded-Host is ignored and the Host header is used.
func (s *RequestURLSuite) Test_HostName_UntrustedForwardedHost() {
	req := s.newReq("app.example.com", map[string]string{
		"X-Forwarded-Host": "other.example.com",
	})

	s.Equal("app.example.com", req.HostName())
	s.Equal("http://app.example.com/docs", req.URL().String())
}

func (s *RequestURLSuite) Test_HostName_NoValidHost() {
	req := s.newReq("evil.example@app.stormkit.dev", nil)

	s.Equal("", req.HostName())
}

func (s *RequestURLSuite) Test_IsValidHost() {
	valid := []string{"app.example.com", "app--production.stormkit.dev", "localhost:8080", "127.0.0.1:443", "[::1]:8080", "my_service"}
	invalid := []string{"", "a@b.com", "a.com/x", "a.com?x", "a.com#x", `a.com\x`, "a.com, b.com", "a%2Fb.com", "a .com"}

	for _, host := range valid {
		s.True(shttp.IsValidHost(host), host)
	}

	for _, host := range invalid {
		s.False(shttp.IsValidHost(host), host)
	}
}

func TestRequestURLSuite(t *testing.T) {
	suite.Run(t, new(RequestURLSuite))
}
