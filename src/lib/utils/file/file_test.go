package file_test

import (
	"os"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"github.com/stretchr/testify/suite"
)

type FileSuite struct {
	suite.Suite
	tmpdir string
}

func (s *FileSuite) BeforeTest(_, _ string) {
	var err error
	s.tmpdir, err = os.MkdirTemp("", "file_test")
	s.Require().NoError(err)
}

func (s *FileSuite) AfterTest(_, _ string) {
	os.RemoveAll(s.tmpdir)
}

func (s *FileSuite) Test_JoinWithin() {
	joined, ok := file.JoinWithin("/tmp/app", "/config/redirects.json")
	s.True(ok)
	s.Equal("/tmp/app/config/redirects.json", joined)

	_, ok = file.JoinWithin("/tmp/app", "config/../_headers")
	s.True(ok)

	_, ok = file.JoinWithin("/tmp/app", "/../../../etc/hosts")
	s.False(ok)

	_, ok = file.JoinWithin("/tmp/app", "../app-other/file")
	s.False(ok)

	_, ok = file.JoinWithin("/tmp/app", "..")
	s.False(ok)
}

func TestFileSuite(t *testing.T) {
	suite.Run(t, new(FileSuite))
}
