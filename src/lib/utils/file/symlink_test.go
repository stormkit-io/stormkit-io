package file_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"github.com/stretchr/testify/suite"
)

type CheckSymlinksSuite struct {
	suite.Suite
	dir string
}

func (s *CheckSymlinksSuite) BeforeTest(_, _ string) {
	dir, err := os.MkdirTemp("", "symlink_test")
	s.Require().NoError(err)

	s.dir = filepath.Join(dir, "archive")
	s.Require().NoError(os.MkdirAll(filepath.Join(s.dir, "node_modules", ".bin"), 0o755))
	s.Require().NoError(os.MkdirAll(filepath.Join(s.dir, "node_modules", "pkg"), 0o755))
	s.Require().NoError(os.WriteFile(filepath.Join(s.dir, "node_modules", "pkg", "cli.js"), []byte("x"), 0o644))
	s.Require().NoError(os.WriteFile(filepath.Join(dir, "secret"), []byte("x"), 0o644))
}

func (s *CheckSymlinksSuite) AfterTest(_, _ string) {
	os.RemoveAll(filepath.Dir(s.dir))
}

func (s *CheckSymlinksSuite) link(target, name string) {
	s.Require().NoError(os.Symlink(target, filepath.Join(s.dir, name)))
}

func (s *CheckSymlinksSuite) Test_RelativeInside() {
	s.link("../pkg/cli.js", "node_modules/.bin/cli")
	s.link("node_modules/pkg", "pkg")

	s.NoError(file.CheckSymlinks(s.dir))
}

func (s *CheckSymlinksSuite) Test_Absolute() {
	s.link("/etc/passwd", "_headers")

	s.True(errors.Is(file.CheckSymlinks(s.dir), file.ErrUnsafeSymlink))
}

func (s *CheckSymlinksSuite) Test_RelativeOutside() {
	s.link("../secret", "_redirects")

	s.True(errors.Is(file.CheckSymlinks(s.dir), file.ErrUnsafeSymlink))
}

// Test_OutsideThroughInsideLink verifies that a chain of links that looks
// relative and local at each step but ends outside the directory is refused.
func (s *CheckSymlinksSuite) Test_OutsideThroughInsideLink() {
	s.link("..", "up")
	s.link("up/secret", "leak")

	s.True(errors.Is(file.CheckSymlinks(s.dir), file.ErrUnsafeSymlink))
}

// Test_DotDotAfterLink verifies that a ".." after a link that climbs is
// refused, though the path looks inside once cleaned: the kernel applies the
// ".." to the link's target, not to the link.
func (s *CheckSymlinksSuite) Test_DotDotAfterLink() {
	s.link("../..", "node_modules/pkg/root")
	s.link("node_modules/pkg/root/../missing", "leak")

	s.True(errors.Is(file.CheckSymlinks(s.dir), file.ErrUnsafeSymlink))
}

// Test_BrokenInside verifies that a dangling link whose target would be inside
// the directory, like a .bin link of a dependency that was not installed, is
// allowed.
func (s *CheckSymlinksSuite) Test_BrokenInside() {
	s.link("../missing/cli.js", "node_modules/.bin/missing")

	s.NoError(file.CheckSymlinks(s.dir))
}

func (s *CheckSymlinksSuite) Test_BrokenOutside() {
	s.link("../missing", "dangling")

	s.True(errors.Is(file.CheckSymlinks(s.dir), file.ErrUnsafeSymlink))
}

func (s *CheckSymlinksSuite) Test_BrokenAbsolute() {
	s.link("/nonexistent/file", "dangling")

	s.True(errors.Is(file.CheckSymlinks(s.dir), file.ErrUnsafeSymlink))
}

// Test_LoopInside verifies that links pointing at each other inside the
// directory are allowed: following them fails without leaving it.
func (s *CheckSymlinksSuite) Test_LoopInside() {
	s.link("b", "a")
	s.link("a", "b")

	s.NoError(file.CheckSymlinks(s.dir))
}

func TestCheckSymlinksSuite(t *testing.T) {
	suite.Run(t, new(CheckSymlinksSuite))
}
