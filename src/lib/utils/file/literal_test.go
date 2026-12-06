package file_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stormkit-io/stormkit-io/src/lib/utils/file"
	"github.com/stretchr/testify/suite"
)

type LiteralSuite struct {
	suite.Suite
	dir string
}

func (s *LiteralSuite) BeforeTest(_, _ string) {
	dir, err := os.MkdirTemp("", "literal_test")

	s.Require().NoError(err)

	s.dir = dir
	s.Require().NoError(os.MkdirAll(filepath.Join(dir, "site", "blog"), 0755))
	s.Require().NoError(os.WriteFile(filepath.Join(dir, "site", "blog", "index.html"), []byte("blog"), 0644))
	s.Require().NoError(os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("secret"), 0644))
}

func (s *LiteralSuite) AfterTest(_, _ string) {
	os.RemoveAll(s.dir)
}

func (s *LiteralSuite) site() string {
	return filepath.Join(s.dir, "site")
}

func (s *LiteralSuite) read(name string) ([]byte, error) {
	data, _, err := file.ReadFileLiteral(s.site(), name)

	return data, err
}

func (s *LiteralSuite) Test_LiteralPath() {
	for name, want := range map[string]string{
		"/blog/index.html": "blog/index.html",
		"index.html":       "index.html",
		"/.well-known/x":   ".well-known/x",
		"/a..b/c":          "a..b/c",
		"/docs//index.md":  "docs/index.md",
		"a/":               "a",
	} {
		rel, err := file.LiteralPath(name)

		s.NoError(err, name)
		s.Equal(want, rel, name)
	}

	for _, name := range []string{"", "/", "//", "/../secret.txt", "a/./b", "a/..", "a\x00b"} {
		_, err := file.LiteralPath(name)

		s.ErrorIs(err, file.ErrUnsafePath, name)
	}
}

func (s *LiteralSuite) Test_ReadFileLiteral() {
	data, info, err := file.ReadFileLiteral(s.site(), "/blog/index.html")

	s.NoError(err)
	s.Equal("blog", string(data))
	s.Equal(int64(4), info.Size())
}

func (s *LiteralSuite) Test_ReadFileLiteral_NotFound() {
	_, err := s.read("/missing.html")

	s.ErrorIs(err, fs.ErrNotExist)

	// A directory is not a file to serve.
	_, err = s.read("/blog")

	s.ErrorIs(err, fs.ErrNotExist)
}

// Test_ReadFileLiteral_SymlinksInside verifies that symlinks which stay inside
// the directory keep working, for files and folders alike.
func (s *LiteralSuite) Test_ReadFileLiteral_SymlinksInside() {
	s.Require().NoError(os.Symlink("blog/index.html", filepath.Join(s.site(), "latest.html")))
	s.Require().NoError(os.Symlink("blog", filepath.Join(s.site(), "posts")))

	for _, name := range []string{"/latest.html", "/posts/index.html"} {
		data, err := s.read(name)

		s.NoError(err, name)
		s.Equal("blog", string(data), name)
	}
}

// Test_ReadFileLiteral_RefusesEscaping verifies that nothing outside the
// directory is read, whether through dot segments or symlinks.
func (s *LiteralSuite) Test_ReadFileLiteral_RefusesEscaping() {
	s.Require().NoError(os.Symlink("/etc/hosts", filepath.Join(s.site(), "hosts")))
	s.Require().NoError(os.Symlink("../secret.txt", filepath.Join(s.site(), "secret.txt")))
	s.Require().NoError(os.Symlink(s.dir, filepath.Join(s.site(), "up")))

	for _, name := range []string{
		"/../secret.txt",
		"/blog/../../secret.txt",
		"/blog/./index.html",
		"/hosts",
		"/secret.txt",
		"/up/secret.txt",
	} {
		_, err := s.read(name)

		s.ErrorIs(err, file.ErrUnsafePath, name)
	}
}

// Test_ReadFileLiteral_RelativeDir verifies that the directory itself may be
// relative, as a configured storage directory can be.
func (s *LiteralSuite) Test_ReadFileLiteral_RelativeDir() {
	wd, err := os.Getwd()

	s.Require().NoError(err)
	s.Require().NoError(os.Chdir(s.dir))

	defer func() { s.Require().NoError(os.Chdir(wd)) }()

	data, _, err := file.ReadFileLiteral("./site", "/blog/index.html")

	s.NoError(err)
	s.Equal("blog", string(data))
}

func TestLiteralSuite(t *testing.T) {
	suite.Run(t, new(LiteralSuite))
}
