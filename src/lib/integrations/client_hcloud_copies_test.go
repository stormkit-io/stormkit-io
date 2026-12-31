package integrations

import (
	"os"
	"path"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type HCloudCopiesSuite struct {
	suite.Suite
	root   string
	copies *hcloudCopies
	inUse  map[string]bool
}

func (s *HCloudCopiesSuite) SetupTest() {
	s.root = s.T().TempDir()
	s.inUse = map[string]bool{}
	s.copies = newHCloudCopies(s.root, func(dir string) bool { return s.inUse[dir] })
}

// extracted creates an extracted copy of a deployment, last modified at
// modTime, and returns its folder.
func (s *HCloudCopiesSuite) extracted(deploymentID string, modTime time.Time) string {
	dir := path.Join(s.root, "bucket", "17", deploymentID, "sk-client")

	s.Require().NoError(os.MkdirAll(dir, 0774))
	s.Require().NoError(os.WriteFile(path.Join(dir, "index.html"), []byte("hi"), 0664))
	s.Require().NoError(os.Chtimes(dir, modTime, modTime))

	return dir
}

func (s *HCloudCopiesSuite) Test_Sweep_RemovesUnused() {
	now := time.Now()
	dir := s.extracted("1", now.Add(-7*time.Hour))
	removed := []string{}

	s.Equal(1, s.copies.sweep(now, func(dir string) { removed = append(removed, dir) }))
	s.Equal([]string{dir}, removed)
	s.NoDirExists(dir)

	// The empty deployment, app and bucket folders go with it.
	s.NoDirExists(path.Join(s.root, "bucket"))

	entries, err := os.ReadDir(s.root)
	s.NoError(err)
	s.Empty(entries)
}

func (s *HCloudCopiesSuite) Test_Sweep_KeepsRecent() {
	now := time.Now()
	dir := s.extracted("1", now.Add(-time.Hour))

	s.Equal(0, s.copies.sweep(now, nil))
	s.DirExists(dir)
}

// Test_Sweep_UsesLastRequest verifies that a request keeps an old copy, and
// that the copy goes once it has been unused for the TTL.
func (s *HCloudCopiesSuite) Test_Sweep_UsesLastRequest() {
	now := time.Now()
	dir := s.extracted("1", now.Add(-30*24*time.Hour))

	s.copies.acquire(dir)()

	s.Equal(0, s.copies.sweep(now.Add(time.Hour), nil))
	s.DirExists(dir)

	s.Equal(1, s.copies.sweep(now.Add(hcloudCopyTTL+time.Minute), nil))
	s.NoDirExists(dir)
}

func (s *HCloudCopiesSuite) Test_Sweep_KeepsActive() {
	now := time.Now()
	dir := s.extracted("1", now.Add(-7*time.Hour))
	release := s.copies.acquire(dir)

	s.Equal(0, s.copies.sweep(now.Add(7*time.Hour), nil))
	s.DirExists(dir)

	release()
	release() // A second call does nothing.

	s.Equal(1, s.copies.sweep(now.Add(14*time.Hour), nil))
	s.NoDirExists(dir)
}

// Test_Sweep_KeepsRunningServer verifies that the copy a start command runs
// from stays, however long it goes without requests.
func (s *HCloudCopiesSuite) Test_Sweep_KeepsRunningServer() {
	now := time.Now()
	dir := s.extracted("1", now.Add(-7*time.Hour))
	s.inUse[dir] = true

	s.Equal(0, s.copies.sweep(now, nil))
	s.DirExists(dir)

	s.inUse[dir] = false

	s.Equal(1, s.copies.sweep(now, nil))
	s.NoDirExists(dir)
}

func (s *HCloudCopiesSuite) Test_Sweep_KeepsSiblings() {
	now := time.Now()
	old := s.extracted("1", now.Add(-7*time.Hour))
	recent := s.extracted("2", now)

	s.Equal(1, s.copies.sweep(now, nil))
	s.NoDirExists(old)
	s.NoDirExists(path.Dir(old))
	s.DirExists(recent)
}

// Test_Sweep_SkipsHiddenFolders verifies that downloads in progress are left
// alone.
func (s *HCloudCopiesSuite) Test_Sweep_SkipsHiddenFolders() {
	now := time.Now()
	fetch := path.Join(s.root, "bucket", "17", "1", ".fetch-123", "files")

	s.Require().NoError(os.MkdirAll(fetch, 0774))
	s.Require().NoError(os.Chtimes(path.Dir(fetch), now.Add(-7*time.Hour), now.Add(-7*time.Hour)))

	s.Equal(0, s.copies.sweep(now, nil))
	s.DirExists(fetch)
}

// Test_Sweep_KeepsParentOfExtraction verifies that the deployment folder a
// request is about to extract into is not removed with an old sibling copy.
func (s *HCloudCopiesSuite) Test_Sweep_KeepsParentOfExtraction() {
	now := time.Now()
	old := s.extracted("1", now.Add(-7*time.Hour))
	next := path.Join(path.Dir(old), "sk-server")

	release := s.copies.acquire(next)
	defer release()

	s.Equal(1, s.copies.sweep(now, nil))
	s.NoDirExists(old)
	s.DirExists(path.Dir(old))
}

func TestHCloudCopiesSuite(t *testing.T) {
	suite.Run(t, &HCloudCopiesSuite{})
}

type WorkDirInUseSuite struct {
	suite.Suite
}

func (s *WorkDirInUseSuite) Test_WorkDirInUse() {
	pm := &ProcessManager{spawned: map[*Service]struct{}{}}
	running := &Service{workDir: "/deployments/bucket/17/1/sk-server/.output"}
	stopped := &Service{workDir: "/deployments/bucket/17/2/sk-server", killed: true}

	pm.spawned[running] = struct{}{}
	pm.spawned[stopped] = struct{}{}

	s.True(pm.WorkDirInUse("/deployments/bucket/17/1/sk-server"))
	s.False(pm.WorkDirInUse("/deployments/bucket/17/2/sk-server"))
	s.False(pm.WorkDirInUse("/deployments/bucket/17/1/sk-serv"))
	s.False(pm.WorkDirInUse("/deployments/bucket/17/3/sk-server"))
}

func TestWorkDirInUseSuite(t *testing.T) {
	suite.Run(t, &WorkDirInUseSuite{})
}
