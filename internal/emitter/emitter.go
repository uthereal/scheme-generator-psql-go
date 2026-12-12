// Package emitter renders intermediate PostgreSQL AST metadata into formatted
// Go source files for scheme-runtime-psql-go.
package emitter

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// outDirectoryUnixPermission defines default Unix file permissions for output
// directory creation.
const outDirectoryUnixPermission fs.FileMode = 0o755

// NewEmitter initializes a new Emitter.
func NewEmitter(outDir string, pkgName string) *Emitter {
	return &Emitter{
		OutputDir:   outDir,
		PackageName: pkgName,
	}
}

// hasRenderableRelation reports whether tbl has at least one relation that
// relations.go.tmpl will emit into init().
func hasRenderableRelation(tbl *ast.Table) bool {
	if tbl.Schema == nil {
		return false
	}
	for _, rel := range tbl.BelongsTo {
		if rel.ChildTable != nil && rel.ChildTable.Schema != nil {
			return true
		}
	}
	for _, rel := range tbl.HasOne {
		if rel.ChildTable != nil && rel.ChildTable.Schema != nil {
			return true
		}
	}
	for _, rel := range tbl.HasMany {
		if rel.ChildTable != nil && rel.ChildTable.Schema != nil {
			return true
		}
	}
	for _, rel := range tbl.BelongsToMany {
		if rel.ChildTable != nil && rel.ChildTable.Schema != nil &&
			rel.ChildForeignKeyCol != nil && rel.ParentKeyCol != nil {
			return true
		}
	}
	return false
}

// EmitSchemas generates all Go files for the provided schemas.
func (e *Emitter) EmitSchemas(schemas []*ast.Schema) error {
	targetDir := e.OutputDir
	err := os.MkdirAll(targetDir, outDirectoryUnixPermission)
	if err != nil {
		return fmt.Errorf("failed to create directory -> %w", err)
	}

	sortedSchemas := make([]*ast.Schema, 0, len(schemas))
	totalTables := 0
	for _, sc := range schemas {
		if sc == nil {
			continue
		}
		sortedSchemas = append(sortedSchemas, sc)
		totalTables += len(sc.Tables)
	}
	slices.SortFunc(sortedSchemas, func(a *ast.Schema, b *ast.Schema) int {
		return cmp.Compare(a.Name, b.Name)
	})

	tables := make([]*ast.Table, 0, totalTables)
	for _, sc := range sortedSchemas {
		tables = append(tables, sc.SortedTables()...)
	}

	hasRelations := slices.ContainsFunc(tables, hasRenderableRelation)

	tableData := tablesTemplateData{
		PackageName:  e.PackageName,
		Tables:       tables,
		HasRelations: hasRelations,
	}
	schemaData := schemasTemplateData{
		PackageName: e.PackageName,
		Schemas:     sortedSchemas,
	}

	specs := make([]emitSpec, 0, 10)
	specs = append(specs,
		emitSpec{
			tmplFile: modelTemplateFile,
			outFile:  "models.go",
			data:     tableData,
		},
		emitSpec{
			tmplFile: mutatorTemplateFile,
			outFile:  "mutator.go",
			data:     tableData,
		},
		emitSpec{
			tmplFile: schemaTemplateFile,
			outFile:  "schema.go",
			data:     schemaData,
		},
		emitSpec{
			tmplFile: tableTemplateFile,
			outFile:  "table.go",
			data:     schemaData,
		},
		emitSpec{
			tmplFile: hydrateTemplateFile,
			outFile:  "hydrate.go",
			data:     tableData,
		},
		emitSpec{
			tmplFile: dehydrateTemplateFile,
			outFile:  "dehydrate.go",
			data:     tableData,
		},
		emitSpec{
			tmplFile: relationTemplateFile,
			outFile:  "relations.go",
			data:     tableData,
		},
		emitSpec{
			tmplFile: queryTemplateFile,
			outFile:  "query.go",
			data:     tableData,
		},
	)

	hasEnums := slices.ContainsFunc(sortedSchemas, func(sc *ast.Schema) bool {
		return len(sc.Enums) > 0
	})
	if hasEnums {
		specs = append(specs, emitSpec{
			tmplFile: enumTemplateFile,
			outFile:  "enums.go",
			data:     schemaData,
		})
	} else {
		err = os.Remove(filepath.Join(targetDir, "enums.go"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to remove stale enums.go -> %w", err)
		}
	}

	hasFunctions := slices.ContainsFunc(
		sortedSchemas,
		func(sc *ast.Schema) bool {
			return len(sc.Functions) > 0
		},
	)
	if hasFunctions {
		specs = append(specs, emitSpec{
			tmplFile: functionsTemplateFile,
			outFile:  "functions.go",
			data:     schemaData,
		})
	} else {
		err = os.Remove(filepath.Join(targetDir, "functions.go"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to remove stale functions.go -> %w", err)
		}
	}

	for _, spec := range specs {
		err = e.renderTemplate(
			spec.tmplFile, spec.data,
			filepath.Join(targetDir, spec.outFile),
		)
		if err != nil {
			return err
		}
	}

	return nil
}
