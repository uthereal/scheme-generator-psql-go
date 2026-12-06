package fs_test

import (
	"errors"
	"io/fs"
)

// errFS is a mock fs.FS implementation that triggers errors during Open.
type errFS struct{}

// brokenFileFS delegates directory traversal to an underlying FS,
// but fails when opening actual files.
type brokenFileFS struct {
	fs.FS
}

// errMockOpen is returned by errFS when opening any path.
var errMockOpen = errors.New("open error")

// errMockFileOpen is returned by brokenFileFS when opening non-root paths.
var errMockFileOpen = errors.New("open failed for file")

// Open implements the fs.FS interface for errFS.
func (e *errFS) Open(name string) (fs.File, error) {
	return nil, errMockOpen
}

// Open intercepts file opens to return an error for non-directory paths.
func (b *brokenFileFS) Open(name string) (fs.File, error) {
	if name == "." {
		return b.FS.Open(name)
	}
	return nil, errMockFileOpen
}
