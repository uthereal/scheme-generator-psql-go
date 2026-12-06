package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func(t *testing.T, tmp string) (string, string)
	}{
		{
			name: "valid sql directory generates package",
			setup: func(t *testing.T, tmp string) (string, string) {
				inDir := filepath.Join(tmp, "migrations")
				outDir := filepath.Join(tmp, "out")
				require.NoError(t, os.MkdirAll(inDir, 0o755))
				err := os.WriteFile(
					filepath.Join(inDir, "01_init.sql"),
					[]byte("CREATE TABLE users (id BIGSERIAL PRIMARY KEY);"),
					0o644,
				)
				require.NoError(t, err)
				return inDir, outDir
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inDir, outDir := tt.setup(t, t.TempDir())
			var stderr bytes.Buffer
			args := []string{
				"-dir", inDir, "-package", "mydb", "-output", outDir,
			}
			err := run(t.Context(), args, &stderr)
			require.NoError(t, err)
			assert.FileExists(t, filepath.Join(outDir, "models.go"))
			assert.Contains(
				t, stderr.String(),
				"Successfully generated code for package.",
			)
		})
	}

	t.Run("help flag prints usage and returns nil", func(t *testing.T) {
		t.Parallel()

		var stderr bytes.Buffer
		err := run(t.Context(), []string{"-h"}, &stderr)
		require.NoError(t, err)
		assert.Contains(
			t, stderr.String(), "Usage of scheme-generator-psql-go:",
		)
	})

	errTests := []struct {
		name        string
		setup       func(t *testing.T, tmp string) []string
		errContains string
	}{
		{
			name: "missing required flags",
			setup: func(t *testing.T, tmp string) []string {
				return []string{"-dir", tmp}
			},
			errContains: "invalid CLI arguments",
		},
		{
			name: "unknown flag",
			setup: func(t *testing.T, _ string) []string {
				return []string{"-unknown"}
			},
			errContains: "failed to parse flags",
		},
		{
			name: "extra positional arguments rejected",
			setup: func(t *testing.T, tmp string) []string {
				return []string{
					"-dir", tmp, "-package", "mydb", "-output", tmp, "extra",
				}
			},
			errContains: "invalid CLI arguments",
		},
		{
			name: "nonexistent input directory",
			setup: func(t *testing.T, tmp string) []string {
				return []string{
					"-dir", filepath.Join(tmp, "missing"),
					"-package", "mydb",
					"-output", filepath.Join(tmp, "out"),
				}
			},
			errContains: "failed to stat input directory",
		},
		{
			name: "input path is regular file",
			setup: func(t *testing.T, tmp string) []string {
				f := filepath.Join(tmp, "not_a_dir.sql")
				require.NoError(t, os.WriteFile(f, []byte("SELECT 1;"), 0o644))
				return []string{
					"-dir", f, "-package", "mydb",
					"-output", filepath.Join(tmp, "out"),
				}
			},
			errContains: "input path is not a directory",
		},
		{
			name: "invalid sql returns generator error",
			setup: func(t *testing.T, tmp string) []string {
				inDir := filepath.Join(tmp, "migrations")
				require.NoError(t, os.MkdirAll(inDir, 0o755))
				err := os.WriteFile(
					filepath.Join(inDir, "bad.sql"),
					[]byte("NOT VALID SQL;"), 0o644,
				)
				require.NoError(t, err)
				return []string{
					"-dir", inDir, "-package", "mydb",
					"-output", filepath.Join(tmp, "out"),
				}
			},
			errContains: "failed to generate code",
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer
			err := run(t.Context(), tt.setup(t, t.TempDir()), &stderr)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}
