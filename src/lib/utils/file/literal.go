package file

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// ErrUnsafePath is returned for a file name that cannot be read as written:
// one with "." or ".." segments or a NUL byte, or one that leads outside the
// directory it is read from, through a symlink or otherwise.
var ErrUnsafePath = errors.New("unsafe file path")

// LiteralPath checks that name can be read as written, without resolving
// "." or ".." segments, and returns it relative: without its leading slash
// and with repeated slashes collapsed.
func LiteralPath(name string) (string, error) {
	if strings.ContainsRune(name, 0) {
		return "", ErrUnsafePath
	}

	segments := []string{}

	for _, segment := range strings.Split(name, "/") {
		if segment == "." || segment == ".." {
			return "", ErrUnsafePath
		}

		if segment != "" {
			segments = append(segments, segment)
		}
	}

	if len(segments) == 0 {
		return "", ErrUnsafePath
	}

	return strings.Join(segments, "/"), nil
}

// HasDotSegments reports whether p contains a "." or ".." segment.
func HasDotSegments(p string) bool {
	for _, segment := range strings.Split(p, "/") {
		if segment == "." || segment == ".." {
			return true
		}
	}

	return false
}

// ReadFileLiteral reads the regular file name below dir. dir is trusted as
// given; name must pass LiteralPath. The read goes through an os.Root opened
// on dir: symlinks are followed only while they stay inside it, and one that
// leads out (relative or absolute) is refused with ErrUnsafePath, even if it
// is swapped in during the read. Returns an error matching fs.ErrNotExist
// when there is no regular file by that name.
func ReadFileLiteral(dir, name string) ([]byte, fs.FileInfo, error) {
	rel, err := LiteralPath(name)

	if err != nil {
		return nil, nil, err
	}

	root, err := os.OpenRoot(dir)

	if err != nil {
		return nil, nil, err
	}

	defer root.Close()

	f, err := root.Open(rel)

	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}

	// os.Root does not export the error it returns for a path that escapes.
	// Any other failure to open counts as unsafe: the file is not served.
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrUnsafePath, err)
	}

	defer f.Close()

	info, err := f.Stat()

	if err != nil {
		return nil, nil, err
	}

	if !info.Mode().IsRegular() {
		return nil, nil, fs.ErrNotExist
	}

	// Sized up front, as os.ReadFile does, so a large file is not copied
	// through a growing buffer.
	data := make([]byte, info.Size())

	if _, err := io.ReadFull(f, data); err != nil {
		return nil, nil, err
	}

	return data, info, nil
}
