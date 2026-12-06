// Package generator parses PostgreSQL DDL migration files from an [fs.FS],
// stages formatted Go ORM code in a temporary directory, and writes it to
// [Options.OutputDir] for scheme-runtime-psql-go.
//
//	err := generator.Run(os.DirFS("./migrations"), generator.Options{
//		PackageName: "mydb",
//		OutputDir:   "./internal/mydb",
//	})
//
// Generated files are staged in a temporary directory first so parsing,
// emission, and formatting errors leave [Options.OutputDir] untouched.
//
// [fs.FS]: https://pkg.go.dev/io/fs#FS
package generator

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/uthereal/scheme-generator-psql-go/internal/emitter"
	internalfs "github.com/uthereal/scheme-generator-psql-go/internal/fs"
	"github.com/uthereal/scheme-generator-psql-go/internal/parser"
)

// Run parses SQL DDL files from fSys, stages formatted Go files in a temporary
// directory, and writes them according to opts.
func Run(fSys fs.FS, opts Options) error {
	switch {
	case fSys == nil:
		return ErrNilFS
	case opts.PackageName == "":
		return ErrEmptyPackageName
	case opts.OutputDir == "":
		return ErrEmptyOutputDir
	}

	ddl, err := internalfs.ReadSQLFiles(fSys)
	if err != nil {
		return fmt.Errorf("failed to read SQL files -> %w", err)
	}

	state := parser.NewPostgresAccumulator()
	err = state.ParseDDL(ddl)
	if err != nil {
		return fmt.Errorf("failed to parse DDL -> %w", err)
	}

	tempDir, err := os.MkdirTemp("", "scheme-gen-*")
	if err != nil {
		return fmt.Errorf("failed to create staging directory -> %w", err)
	}
	defer func() {
		_ = os.RemoveAll(tempDir)
	}()

	err = emitter.NewEmitter(tempDir, opts.PackageName).
		EmitSchemas(state.Schemas)
	if err != nil {
		return fmt.Errorf("failed to emit schemas -> %w", err)
	}

	err = os.MkdirAll(opts.OutputDir, 0o755)
	if err != nil {
		return fmt.Errorf("failed to create output directory -> %w", err)
	}

	err = internalfs.CopyDir(tempDir, opts.OutputDir)
	if err != nil {
		return fmt.Errorf(
			"failed to copy staged files to output directory -> %w", err,
		)
	}

	_, err = os.Stat(filepath.Join(tempDir, "enums.go"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to stat staged enums.go -> %w", err)
	}
	if errors.Is(err, fs.ErrNotExist) {
		err = os.Remove(filepath.Join(opts.OutputDir, "enums.go"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to remove stale enums.go -> %w", err)
		}
	}

	return nil
}
