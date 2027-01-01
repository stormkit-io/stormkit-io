package shttp

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/suite"
)

type PublicOnlySuite struct {
	suite.Suite

	server *httptest.Server
	hits   atomic.Int32
}

func (s *PublicOnlySuite) SetupTest() {
	s.hits.Store(0)
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
}

func (s *PublicOnlySuite) TearDownTest() {
	s.server.Close()
}

func (s *PublicOnlySuite) Test_Control_RejectsNonPublicAddresses() {
	control := PublicOnlyControl(nil)

	for _, addr := range []string{
		"127.0.0.1:80",
		"10.0.0.1:80",
		"172.16.0.1:443",
		"192.168.1.1:80",
		"169.254.169.254:80",
		"0.0.0.0:80",
		"[::1]:80",
		"[fd00::1]:80",
		"[fe80::1]:80",
	} {
		s.Error(control("tcp", addr, nil), addr)
	}
}

func (s *PublicOnlySuite) Test_Control_AllowsPublicAddresses() {
	control := PublicOnlyControl(nil)

	for _, addr := range []string{"8.8.8.8:443", "[2606:4700::1111]:443"} {
		s.NoError(control("tcp", addr, nil), addr)
	}
}

func (s *PublicOnlySuite) Test_Control_AllowPrivate() {
	control := PublicOnlyControl(func() bool { return true })
	s.NoError(control("tcp", "127.0.0.1:80", nil))
}

// Test_PublicRequest_RefusesLoopback verifies that a user-configured URL
// pointing at the instance itself is never reached.
func (s *PublicOnlySuite) Test_PublicRequest_RefusesLoopback() {
	res, err := NewPublicRequestV2(MethodGet, s.server.URL).Do()

	s.Nil(res)
	s.ErrorContains(err, "is not a public address")
	s.Equal(int32(0), s.hits.Load())
}

func (s *PublicOnlySuite) Test_PublicRequest_AllowPrivateOptOut() {
	s.T().Setenv("STORMKIT_OUTBOUND_ALLOW_PRIVATE", "true")

	res, err := NewPublicRequestV2(MethodGet, s.server.URL).Do()

	s.Require().NoError(err)
	s.Equal(http.StatusOK, res.StatusCode)
	s.Equal(int32(1), s.hits.Load())
}

// Test_PooledRequest_DropsPublicOnly verifies that a pooled request reused by
// NewRequestV2 does not keep the guard from an earlier public request.
func (s *PublicOnlySuite) Test_PooledRequest_DropsPublicOnly() {
	used := NewPublicRequestV2(MethodGet, "http://example.com").(*RequestV2)
	s.Require().True(used.publicOnly)
	clientPool.Put(used)

	fresh := NewRequestV2(MethodGet, "http://example.com").(*RequestV2)

	s.False(fresh.publicOnly)
}

func TestPublicOnlySuite(t *testing.T) {
	suite.Run(t, new(PublicOnlySuite))
}
