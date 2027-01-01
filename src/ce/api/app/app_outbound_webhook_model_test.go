package app_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/ce/api/app"
	"github.com/stretchr/testify/suite"
)

type OutboundWebhookSuite struct {
	suite.Suite
}

// Test_Dispatch_RefusesPrivateAddress verifies that a webhook cannot read a
// service that only the instance can reach.
func (s *OutboundWebhookSuite) Test_Dispatch_RefusesPrivateAddress() {
	hits := 0

	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = io.WriteString(w, "internal")
	}))

	defer internal.Close()

	wh := app.OutboundWebhook{RequestMethod: http.MethodGet, RequestURL: internal.URL}
	out := wh.Dispatch(app.OutboundWebhookSettings{})

	s.Contains(out.Error, "is not a public address")
	s.Empty(out.Result.Body)
	s.Zero(out.Result.Status)
	s.Zero(hits)
}

func TestOutboundWebhookSuite(t *testing.T) {
	suite.Run(t, new(OutboundWebhookSuite))
}
