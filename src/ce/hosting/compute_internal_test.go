package hosting

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stormkit-io/stormkit-io/src/lib/integrations"
	"github.com/stormkit-io/stormkit-io/src/lib/types"
	"github.com/stretchr/testify/suite"
)

type ComputeLogsSuite struct {
	suite.Suite
}

func (s *ComputeLogsSuite) decode(headers http.Header) []integrations.Log {
	data, err := base64.StdEncoding.DecodeString(headers.Get(LogsHeader))
	s.Require().NoError(err)

	logs := []integrations.Log{}
	s.Require().NoError(json.Unmarshal(data, &logs))

	return logs
}

// Test_ReplacesFunctionHeader verifies that a function cannot set the header
// itself.
func (s *ComputeLogsSuite) Test_ReplacesFunctionHeader() {
	headers := withLogsHeader(withLogsHeaderParams{Headers: http.Header{LogsHeader: {"forged"}}, Logs: []integrations.Log{{Message: "hi"}}})

	s.Equal([]integrations.Log{{Message: "hi"}}, s.decode(headers))
	s.Empty(withLogsHeader(withLogsHeaderParams{Headers: http.Header{LogsHeader: {"forged"}}}).Get(LogsHeader))
}

// Test_KeepsNewestLogs verifies that logs too large for a header are cut from
// the oldest.
func (s *ComputeLogsSuite) Test_KeepsNewestLogs() {
	logs := []integrations.Log{}

	for i := range 100 {
		logs = append(logs, integrations.Log{Timestamp: int64(i), Message: strings.Repeat("x", 2<<10)})
	}

	headers := withLogsHeader(withLogsHeaderParams{Logs: logs})
	kept := s.decode(headers)

	s.LessOrEqual(len(headers.Get(LogsHeader)), maxLogsHeaderBytes)
	s.Less(len(kept), len(logs))
	s.Equal(int64(99), kept[len(kept)-1].Timestamp)
}

func TestComputeLogsSuite(t *testing.T) {
	suite.Run(t, new(ComputeLogsSuite))
}

type ComputeErrorLogSuite struct {
	suite.Suite
}

// Test_Allow verifies that an app's forwarding errors are logged at most once
// per interval, independently of other apps.
func (s *ComputeErrorLogSuite) Test_Allow() {
	log := &computeErrorLog{last: map[types.ID]time.Time{}}
	now := time.Now()

	s.True(log.allow(1, now))
	s.False(log.allow(1, now.Add(time.Second)))
	s.True(log.allow(2, now.Add(time.Second)))
	s.True(log.allow(1, now.Add(computeErrorLogInterval)))
}

func TestComputeErrorLogSuite(t *testing.T) {
	suite.Run(t, new(ComputeErrorLogSuite))
}
