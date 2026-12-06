// Package fs provides filesystem utilities for reading SQL migration files and
// copying staged generator output directories.
package fs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// resolvePath resolves path to an absolute path with symlinks evaluated for
// its deepest existing ancestor.
func resolvePath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	cur := abs
	var trailing []string
	for {
		resolved, err := filepath.EvalSymlinks(cur)
		if err == nil {
			parts := make([]string, 0, 1+len(trailing))
			parts = append(parts, resolved)
			for i := len(trailing) - 1; i >= 0; i-- {
				parts = append(parts, trailing[i])
			}
			return filepath.Join(parts...), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs, nil
		}
		trailing = append(trailing, filepath.Base(cur))
		cur = parent
	}
}

// CopyDir recursively copies files and directories from src into dst
// using iterative DFS to avoid recursion limits.
func CopyDir(src string, dst string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("failed to stat source directory -> %w", err)
	}
	if !srcInfo.IsDir() {
		return errors.New("source path is not a directory")
	}

	absSrc, err := resolvePath(src)
	if err != nil {
		return fmt.Errorf("failed to resolve source path -> %w", err)
	}
	absDst, err := resolvePath(dst)
	if err != nil {
		return fmt.Errorf("failed to resolve destination path -> %w", err)
	}
	rel, err := filepath.Rel(absSrc, absDst)
	if err == nil && filepath.IsLocal(rel) {
		return errors.New("destination directory cannot be inside source")
	}

	err = os.MkdirAll(dst, 0o755)
	if err != nil {
		return fmt.Errorf("failed to create destination directory -> %w", err)
	}

	stack := []copyEntry{{src: src, dst: dst}}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		entries, err := os.ReadDir(current.src)
		if err != nil {
			return fmt.Errorf("failed to read directory -> %w", err)
		}

		for _, entry := range entries {
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("unsupported symlink %q", entry.Name())
			}

			srcPath := filepath.Join(current.src, entry.Name())
			dstPath := filepath.Join(current.dst, entry.Name())

			if entry.IsDir() {
				err = os.MkdirAll(dstPath, 0o755)
				if err != nil {
					return fmt.Errorf(
						"failed to create destination subdirectory -> %w", err,
					)
				}
				stack = append(stack, copyEntry{src: srcPath, dst: dstPath})
				continue
			}

			err = CopyFile(srcPath, dstPath)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// CopyFile copies a single file from src to dst.
func CopyFile(src string, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file -> %w", err)
	}
	defer func() {
		_ = in.Close()
	}()

	srcInfo, err := in.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat source file -> %w", err)
	}
	dstInfo, err := os.Stat(dst)
	if err == nil && os.SameFile(srcInfo, dstInfo) {
		return errors.New("source and destination refer to the same file")
	}

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create target file -> %w", err)
	}

	_, err = io.Copy(out, in)
	if err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return fmt.Errorf("failed to write file content -> %w", err)
	}

	err = out.Close()
	if err != nil {
		return fmt.Errorf("failed to close target file -> %w", err)
	}

	return nil
}
