package shttp

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"syscall"
	"time"
)

// PublicOnlyControl returns a net.Dialer Control function that refuses to
// connect to anything but a public address: loopback, private, link-local and
// unspecified addresses are rejected. The check runs on the resolved address
// of every connection, so a redirect or a DNS name pointing inside the network
// is refused too. When allowPrivate reports true, every address is allowed.
func PublicOnlyControl(allowPrivate func() bool) func(network, address string, _ syscall.RawConn) error {
	return func(network, address string, _ syscall.RawConn) error {
		if allowPrivate != nil && allowPrivate() {
			return nil
		}

		host, _, err := net.SplitHostPort(address)

		if err != nil {
			return err
		}

		ip := net.ParseIP(host)

		if ip == nil {
			return fmt.Errorf("cannot resolve %s", address)
		}

		if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			return fmt.Errorf("%s is not a public address", ip)
		}

		return nil
	}
}

// OutboundAllowPrivate reports whether requests to user-configured URLs may
// reach private addresses. A self-hosted instance whose webhooks or triggers
// target services on its own network sets STORMKIT_OUTBOUND_ALLOW_PRIVATE=true.
func OutboundAllowPrivate() bool {
	return os.Getenv("STORMKIT_OUTBOUND_ALLOW_PRIVATE") == "true"
}

// newPublicOnlyTransport returns a transport that only connects to public
// addresses. It ignores proxy environment variables: the check would
// otherwise see the proxy's address instead of the destination's.
func newPublicOnlyTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	t.DialContext = (&net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   PublicOnlyControl(OutboundAllowPrivate),
	}).DialContext

	return t
}

var publicOnlyTransport = newPublicOnlyTransport()

// NewPublicRequestV2 returns a request that only connects to public addresses,
// unless STORMKIT_OUTBOUND_ALLOW_PRIVATE is set. Use it for requests whose URL
// a user chooses, such as webhooks and triggers, so they cannot reach the
// instance itself or its private network.
func NewPublicRequestV2(method, url string) RequestInterface {
	req := NewRequestV2(method, url)

	if r, ok := req.(*RequestV2); ok {
		r.publicOnly = true
	}

	return req
}
