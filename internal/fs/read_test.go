package fs_test

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	internalfs "github.com/uthereal/scheme-generator-psql-go/internal/fs"
)

func TestReadSQLFiles(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		fSys        fs.FS
		wantContent string
	}{
		{
			name: "multiple sql files sorted alphabetically",
			fSys: fstest.MapFS{
				"b_users.sql": &fstest.MapFile{
					Data: []byte("CREATE TABLE users ();"),
				},
				"a_auth.sql": &fstest.MapFile{
					Data: []byte("CREATE SCHEMA auth;"),
				},
				"c_sub/nested.sql": &fstest.MapFile{
					Data: []byte("CREATE TABLE nested ();"),
				},
			},
			wantContent: "CREATE SCHEMA auth;\nCREATE TABLE users ();\nCREATE TABLE nested ();\n",
		},
		{
			name: "ignores non-sql files, bak files, and sql directories",
			fSys: fstest.MapFS{
				"schema.SQL": &fstest.MapFile{
					Data: []byte("CREATE SCHEMA main;"),
				},
				"dir.sql": &fstest.MapFile{
					Mode: fs.ModeDir,
				},
				"backup.sql.bak": &fstest.MapFile{
					Data: []byte("DROP TABLE bad;"),
				},
				"readme.md": &fstest.MapFile{
					Data: []byte("# Schema Documentation"),
				},
				"config.json": &fstest.MapFile{
					Data: []byte(`{"version": 1}`),
				},
			},
			wantContent: "CREATE SCHEMA main;\n",
		},
		{
			name: "empty zero byte sql file",
			fSys: fstest.MapFS{
				"empty.sql": &fstest.MapFile{Data: nil},
			},
			wantContent: "\n",
		},
		{
			name: "sorts full paths lexicographically",
			fSys: fstest.MapFS{
				"001/init.sql": &fstest.MapFile{Data: []byte("SELECT 2;")},
				"001.sql":      &fstest.MapFile{Data: []byte("SELECT 1;")},
			},
			wantContent: "SELECT 1;\nSELECT 2;\n",
		},
		{
			name:        "empty filesystem",
			fSys:        fstest.MapFS{},
			wantContent: "",
		},
		{
			name: "filesystem with directories only",
			fSys: fstest.MapFS{
				"dir1": &fstest.MapFile{
					Mode: fs.ModeDir,
				},
				"dir2/subdir": &fstest.MapFile{
					Mode: fs.ModeDir,
				},
			},
			wantContent: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			content, err := internalfs.ReadSQLFiles(tt.fSys)
			require.NoError(t, err)
			assert.Equal(t, tt.wantContent, content)
		})
	}

	errTests := []struct {
		name        string
		fSys        fs.FS
		wantErr     error
		errContains string
	}{
		{
			name:        "filesystem walk error",
			fSys:        &errFS{},
			wantErr:     errMockOpen,
			errContains: "failed to walk sql directory",
		},
		{
			name: "file content read error",
			fSys: &brokenFileFS{
				FS: fstest.MapFS{
					"test.sql": &fstest.MapFile{
						Data: []byte("SELECT 1;"),
					},
				},
			},
			wantErr:     errMockFileOpen,
			errContains: `failed to read sql file "test.sql"`,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			content, err := internalfs.ReadSQLFiles(tt.fSys)
			require.Error(t, err)
			assert.Empty(t, content)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}
