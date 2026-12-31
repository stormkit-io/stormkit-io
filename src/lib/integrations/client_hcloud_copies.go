package integrations

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/stormkit-io/stormkit-io/src/lib/slog"
)

// hcloudCopyTTL is how long an extracted copy may go unused before it is
// removed, the same as for copies of deployments stored on S3.
const hcloudCopyTTL = removeAfterInactivity

// hcloudSweepInterval is how often unused copies are looked for.
const hcloudSweepInterval = 10 * time.Minute

// hcloudCopyDepth is how deep extracted copies sit under the root:
// <bucket>/<app-id>/<deployment-id>/<zip name>.
const hcloudCopyDepth = 4

// hcloudCopies tracks the deployments extracted on this server, so the ones
// nobody requests any more can be removed. Without it, every deployment a
// server ever served would stay on its disk until the deployment is deleted,
// and a delete only cleans the disk of the server that runs it.
type hcloudCopies struct {
	root string

	// inUse reports whether a running server, started from a start command,
	// works inside dir. Its files must stay while it runs.
	inUse func(dir string) bool

	mu       sync.Mutex
	lastUsed map[string]time.Time
	active   map[string]int
}

func newHCloudCopies(root string, inUse func(dir string) bool) *hcloudCopies {
	return &hcloudCopies{
		root:     root,
		inUse:    inUse,
		lastUsed: map[string]time.Time{},
		active:   map[string]int{},
	}
}

// acquire marks dir as used and keeps it from being removed until the
// returned function is called. Call it before extracting or reading dir.
func (h *hcloudCopies) acquire(dir string) func() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.lastUsed[dir] = time.Now()
	h.active[dir]++

	var once sync.Once

	return func() {
		once.Do(func() {
			h.mu.Lock()
			defer h.mu.Unlock()

			h.lastUsed[dir] = time.Now()
			h.active[dir]--

			if h.active[dir] <= 0 {
				delete(h.active, dir)
			}
		})
	}
}

// sweepPeriodically removes unused copies for as long as the process runs.
func (h *hcloudCopies) sweepPeriodically(onRemove func(dir string)) {
	for range time.Tick(hcloudSweepInterval) {
		h.sweep(time.Now(), onRemove)
	}
}

// sweep removes the copies unused since before now minus the TTL and returns
// how many it removed. A copy found on disk that this process has not used,
// such as one extracted before a restart, counts as last used when it was
// extracted. onRemove runs for each removed copy, before its files go.
func (h *hcloudCopies) sweep(now time.Time, onRemove func(dir string)) int {
	removed := 0

	for _, dir := range h.onDisk() {
		trash, ok := h.detach(detachParams{dir: dir, now: now})

		if !ok {
			continue
		}

		if onRemove != nil {
			onRemove(dir)
		}

		if err := os.RemoveAll(trash); err != nil {
			slog.Errorf("cannot remove unused deployment copy %s: %v", dir, err)
		}

		removed++
	}

	return removed
}

type detachParams struct {
	dir string
	now time.Time
}

// detach moves an unused copy out of the way and returns where it went. The
// rename is atomic, so a request either finds the whole copy or none, and
// then extracts it again.
func (h *hcloudCopies) detach(p detachParams) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	last, ok := h.lastUsed[p.dir]

	if !ok {
		info, err := os.Stat(p.dir)

		if err != nil {
			return "", false
		}

		last = info.ModTime()
		h.lastUsed[p.dir] = last
	}

	if p.now.Sub(last) < hcloudCopyTTL || h.active[p.dir] > 0 {
		return "", false
	}

	if h.inUse != nil && h.inUse(p.dir) {
		return "", false
	}

	trash, err := os.MkdirTemp(h.root, ".trash-")

	if err != nil {
		slog.Errorf("cannot prepare removal of %s: %v", p.dir, err)
		return "", false
	}

	target := path.Join(trash, "copy")

	if err := os.Rename(p.dir, target); err != nil {
		slog.Errorf("cannot move unused deployment copy %s: %v", p.dir, err)
		_ = os.Remove(trash)
		return "", false
	}

	delete(h.lastUsed, p.dir)
	h.removeEmptyParents(p.dir)

	return trash, true
}

// onDisk lists the extracted copies under the root. Names starting with a
// dot are downloads in progress or copies being removed.
func (h *hcloudCopies) onDisk() []string {
	dirs := []string{h.root}

	for range hcloudCopyDepth {
		next := []string{}

		for _, dir := range dirs {
			entries, err := os.ReadDir(dir)

			if err != nil {
				continue
			}

			for _, entry := range entries {
				if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
					next = append(next, path.Join(dir, entry.Name()))
				}
			}
		}

		dirs = next
	}

	return dirs
}

// removeEmptyParents removes the deployment, app and bucket folders a copy
// leaves empty. It expects the caller to hold h.mu, and skips a folder a
// request is about to extract into. Removing a folder that is not empty
// fails, which is fine.
func (h *hcloudCopies) removeEmptyParents(dir string) {
	root := filepath.Clean(h.root)

	for parent := path.Dir(dir); parent != root && strings.HasPrefix(parent, root+"/"); parent = path.Dir(parent) {
		for active := range h.active {
			if strings.HasPrefix(active, parent+"/") {
				return
			}
		}

		if err := os.Remove(parent); err != nil {
			return
		}
	}
}
