package file

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsafeSymlink is returned for a symlink that could lead outside the
// directory being checked.
var ErrUnsafeSymlink = errors.New("unsafe symlink")

// CheckSymlinks walks dir and returns ErrUnsafeSymlink for the first symlink
// whose target is absolute, has a ".." after a regular segment, or climbs out
// of dir. The check reads only the link text, so it holds wherever the files
// are extracted and whether or not the target exists: leading ".." segments
// climb real directories (the walk does not follow links), and every link the
// rest of the path passes through obeys the same rule. Links such as those in
// node_modules/.bin, even dangling ones, are allowed.
func CheckSymlinks(dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.Type()&fs.ModeSymlink == 0 {
			return err
		}

		target, err := os.Readlink(p)

		if err != nil {
			return err
		}

		if filepath.IsAbs(target) || !climbsFirst(target) || !IsWithin(dir, filepath.Join(filepath.Dir(p), target)) {
			rel, _ := filepath.Rel(dir, p)
			return fmt.Errorf("%w: %s -> %s", ErrUnsafeSymlink, rel, target)
		}

		return nil
	})
}

// climbsFirst reports whether every ".." in target comes before its first
// regular segment, so that no ".." can undo a step through another symlink.
func climbsFirst(target string) bool {
	climbing := true

	for _, segment := range strings.Split(filepath.ToSlash(target), "/") {
		switch {
		case segment == "" || segment == ".":
		case segment == "..":
			if !climbing {
				return false
			}
		default:
			climbing = false
		}
	}

	return true
}
