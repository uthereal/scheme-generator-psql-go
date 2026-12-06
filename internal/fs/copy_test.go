package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/fs"
)

func TestCopyFile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, tmpDir string) (string, string)
	}{
		{
			name: "successful file copy",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "source.txt")
				dst := filepath.Join(tmpDir, "dest.txt")
				err := os.WriteFile(src, []byte("hello world"), 0o644)
				require.NoError(t, err)
				return src, dst
			},
		},
		{
			name: "zero byte file copy",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "empty.txt")
				dst := filepath.Join(tmpDir, "empty_dst.txt")
				err := os.WriteFile(src, nil, 0o644)
				require.NoError(t, err)
				return src, dst
			},
		},
		{
			name: "overwrites existing longer file with truncation",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "short.txt")
				dst := filepath.Join(tmpDir, "existing.txt")
				err := os.WriteFile(src, []byte("hi"), 0o644)
				require.NoError(t, err)
				err = os.WriteFile(dst, []byte("much longer original"), 0o644)
				require.NoError(t, err)
				return src, dst
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			src, dst := tt.setup(t, tmpDir)
			err := fs.CopyFile(src, dst)
			require.NoError(t, err)

			srcContent, err := os.ReadFile(src)
			require.NoError(t, err)
			dstContent, err := os.ReadFile(dst)
			require.NoError(t, err)
			assert.Equal(t, srcContent, dstContent)
		})
	}

	errTests := []struct {
		name        string
		setup       func(t *testing.T, tmpDir string) (string, string)
		errContains string
		verify      func(t *testing.T, src string, dst string)
	}{
		{
			name: "source file does not exist",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "non_existent.txt")
				dst := filepath.Join(tmpDir, "dest.txt")
				return src, dst
			},
			errContains: "failed to open source file",
		},
		{
			name: "destination path is invalid",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "source_valid.txt")
				err := os.WriteFile(src, []byte("content"), 0o644)
				require.NoError(t, err)
				dst := filepath.Join(tmpDir, "missing_dir", "dest.txt")
				return src, dst
			},
			errContains: "failed to create target file",
		},
		{
			name: "reading from source directory fails during copy",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				srcDir := filepath.Join(tmpDir, "src_dir")
				err := os.MkdirAll(srcDir, 0o755)
				require.NoError(t, err)
				dst := filepath.Join(tmpDir, "dest.txt")
				return srcDir, dst
			},
			errContains: "failed to write file content",
		},
		{
			name: "source and destination refer to same file",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				p := filepath.Join(tmpDir, "same.txt")
				err := os.WriteFile(p, []byte("keep me"), 0o644)
				require.NoError(t, err)
				return p, p
			},
			errContains: "same file",
			verify: func(t *testing.T, src string, _ string) {
				b, err := os.ReadFile(src)
				require.NoError(t, err)
				assert.Equal(t, "keep me", string(b))
			},
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			src, dst := tt.setup(t, tmpDir)
			err := fs.CopyFile(src, dst)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
			if tt.verify != nil {
				tt.verify(t, src, dst)
			}
		})
	}
}

func TestCopyDir(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		setup  func(t *testing.T, tmpDir string) (string, string)
		verify func(t *testing.T, src string, dst string)
	}{
		{
			name: "successful nested directory copy",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				srcRoot := filepath.Join(tmpDir, "src")
				dstParent := filepath.Join(tmpDir, "dst")

				err := os.MkdirAll(filepath.Join(srcRoot, "dirA", "sub"), 0o755)
				require.NoError(t, err)
				err = os.MkdirAll(filepath.Join(srcRoot, "dirB"), 0o755)
				require.NoError(t, err)

				err = os.WriteFile(
					filepath.Join(srcRoot, "root.txt"),
					[]byte("root content"), 0o644,
				)
				require.NoError(t, err)
				err = os.WriteFile(
					filepath.Join(srcRoot, "dirA", "a.txt"),
					[]byte("a content"), 0o644,
				)
				require.NoError(t, err)
				err = os.WriteFile(
					filepath.Join(srcRoot, "dirA", "sub", "deep.txt"),
					[]byte("deep content"), 0o644,
				)
				require.NoError(t, err)
				err = os.WriteFile(
					filepath.Join(srcRoot, "dirB", "b.txt"),
					[]byte("b content"), 0o644,
				)
				require.NoError(t, err)

				return srcRoot, dstParent
			},
			verify: func(t *testing.T, src string, dst string) {
				b, err := os.ReadFile(filepath.Join(dst, "root.txt"))
				require.NoError(t, err)
				assert.Equal(t, "root content", string(b))

				b, err = os.ReadFile(filepath.Join(dst, "dirA", "a.txt"))
				require.NoError(t, err)
				assert.Equal(t, "a content", string(b))

				b, err = os.ReadFile(
					filepath.Join(dst, "dirA", "sub", "deep.txt"),
				)
				require.NoError(t, err)
				assert.Equal(t, "deep content", string(b))

				b, err = os.ReadFile(filepath.Join(dst, "dirB", "b.txt"))
				require.NoError(t, err)
				assert.Equal(t, "b content", string(b))
			},
		},
		{
			name: "overwrites existing files in existing destination",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "src")
				dst := filepath.Join(tmpDir, "dst")
				require.NoError(t, os.MkdirAll(src, 0o755))
				require.NoError(t, os.MkdirAll(dst, 0o755))
				require.NoError(t, os.WriteFile(
					filepath.Join(src, "f.txt"), []byte("new"), 0o644,
				))
				require.NoError(t, os.WriteFile(
					filepath.Join(dst, "f.txt"), []byte("old content"), 0o644,
				))
				return src, dst
			},
			verify: func(t *testing.T, src string, dst string) {
				b, err := os.ReadFile(filepath.Join(dst, "f.txt"))
				require.NoError(t, err)
				assert.Equal(t, "new", string(b))
			},
		},
		{
			name: "empty directory copy",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "empty_src")
				dst := filepath.Join(tmpDir, "empty_dst")
				err := os.MkdirAll(src, 0o755)
				require.NoError(t, err)
				return src, dst
			},
			verify: func(t *testing.T, src string, dst string) {
				assert.DirExists(t, dst)
				entries, err := os.ReadDir(dst)
				require.NoError(t, err)
				assert.Empty(t, entries)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			src, dst := tt.setup(t, tmpDir)
			err := fs.CopyDir(src, dst)
			require.NoError(t, err)
			tt.verify(t, src, dst)
		})
	}

	errTests := []struct {
		name        string
		setup       func(t *testing.T, tmpDir string) (string, string)
		errContains string
		verify      func(t *testing.T, src string, dst string)
	}{
		{
			name: "non-existent source directory leaves dst absent",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "non_existent")
				dst := filepath.Join(tmpDir, "dst")
				return src, dst
			},
			errContains: "failed to stat source directory",
			verify: func(t *testing.T, src string, dst string) {
				assert.NoDirExists(t, dst)
			},
		},
		{
			name: "source is a regular file",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "file.txt")
				require.NoError(t, os.WriteFile(src, []byte("x"), 0o644))
				return src, filepath.Join(tmpDir, "dst")
			},
			errContains: "not a directory",
		},
		{
			name: "destination inside source is rejected",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "src")
				require.NoError(t, os.MkdirAll(src, 0o755))
				return src, filepath.Join(src, "nested_dst")
			},
			errContains: "cannot be inside source",
		},
		{
			name: "destination equal to source is rejected",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "src")
				require.NoError(t, os.MkdirAll(src, 0o755))
				return src, src
			},
			errContains: "cannot be inside source",
		},
		{
			name: "destination starting with dot-dot inside source is rejected",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "src")
				require.NoError(t, os.MkdirAll(src, 0o755))
				return src, filepath.Join(src, "..nested")
			},
			errContains: "cannot be inside source",
		},
		{
			name: "symlink inside source is rejected",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "src")
				dst := filepath.Join(tmpDir, "dst")
				require.NoError(t, os.MkdirAll(src, 0o755))
				target := filepath.Join(tmpDir, "target.txt")
				require.NoError(t, os.WriteFile(target, []byte("t"), 0o644))
				link := filepath.Join(src, "link.txt")
				require.NoError(t, os.Symlink(target, link))
				return src, dst
			},
			errContains: "unsupported symlink",
		},
		{
			name: "destination directory creation fails",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				src := filepath.Join(tmpDir, "src")
				err := os.MkdirAll(src, 0o755)
				require.NoError(t, err)

				dst := filepath.Join(tmpDir, "blocked_dst")
				err = os.WriteFile(dst, []byte("blocker"), 0o644)
				require.NoError(t, err)
				return src, dst
			},
			errContains: "failed to create destination directory",
		},
		{
			name: "subdirectory creation fails during copy",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				srcRoot := filepath.Join(tmpDir, "src_with_sub")
				err := os.MkdirAll(filepath.Join(srcRoot, "sub"), 0o755)
				require.NoError(t, err)

				dstDir := filepath.Join(tmpDir, "dst_dir")
				err = os.MkdirAll(dstDir, 0o755)
				require.NoError(t, err)

				blockingSub := filepath.Join(dstDir, "sub")
				err = os.WriteFile(blockingSub, []byte("block"), 0o644)
				require.NoError(t, err)
				return srcRoot, dstDir
			},
			errContains: "failed to create destination subdirectory",
		},
		{
			name: "file copy fails during directory traversal",
			setup: func(t *testing.T, tmpDir string) (string, string) {
				srcRoot := filepath.Join(tmpDir, "src_with_file")
				err := os.MkdirAll(srcRoot, 0o755)
				require.NoError(t, err)
				err = os.WriteFile(
					filepath.Join(srcRoot, "file.txt"), []byte("test"), 0o644,
				)
				require.NoError(t, err)

				dstDir := filepath.Join(tmpDir, "dst_target_dir")
				err = os.MkdirAll(dstDir, 0o755)
				require.NoError(t, err)

				blockingFile := filepath.Join(dstDir, "file.txt")
				err = os.MkdirAll(blockingFile, 0o755)
				require.NoError(t, err)
				return srcRoot, dstDir
			},
			errContains: "failed to create target file",
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			src, dst := tt.setup(t, tmpDir)
			err := fs.CopyDir(src, dst)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
			if tt.verify != nil {
				tt.verify(t, src, dst)
			}
		})
	}
}
