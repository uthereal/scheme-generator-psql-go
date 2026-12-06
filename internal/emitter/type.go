package emitter

import (
	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// Emitter generates Go files from the intermediate database state.
type Emitter struct {
	OutputDir   string
	PackageName string
}

// tablesTemplateData holds template inputs for table-oriented generated files.
type tablesTemplateData struct {
	PackageName  string
	Tables       []*ast.Table
	HasRelations bool
}

// schemasTemplateData holds template inputs for schema-oriented files.
type schemasTemplateData struct {
	PackageName string
	Schemas     []*ast.Schema
}

// emitSpec pairs a template filename with its output filename and payload.
type emitSpec struct {
	tmplFile string
	outFile  string
	data     any
}
