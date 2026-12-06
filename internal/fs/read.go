package fs

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// sqlSuffix defines standard suffix for SQL files matched in filesystem.
const sqlSuffix = ".sql"

// ReadSQLFiles walks the given filesystem, reads and concatenates
// all .sql files inside sorted alphabetically.
func ReadSQLFiles(fSys fs.FS) (string, error) {
	var sqlFiles []string
	err := fs.WalkDir(
		fSys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			nameLower := strings.ToLower(p)
			if !strings.HasSuffix(nameLower, sqlSuffix) {
				return nil
			}

			sqlFiles = append(sqlFiles, p)
			return nil
		},
	)
	if err != nil {
		return "", fmt.Errorf("failed to walk sql directory -> %w", err)
	}

	slices.Sort(sqlFiles)

	var sb strings.Builder
	for _, f := range sqlFiles {
		data, err := fs.ReadFile(fSys, f)
		if err != nil {
			return "", fmt.Errorf("failed to read sql file %q -> %w", f, err)
		}
		sb.Write(data)
		sb.WriteByte('\n')
	}

	return sb.String(), nil
}
