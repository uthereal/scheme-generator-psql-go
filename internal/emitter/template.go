package emitter

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"text/template"

	"golang.org/x/tools/imports"
)

// dehydrateTemplateFile is the template filename for dehydration logic.
const dehydrateTemplateFile = "dehydrate.go.tmpl"

// enumTemplateFile is the template filename for enum definitions.
const enumTemplateFile = "enum.go.tmpl"

// functionsTemplateFile is the template filename for stored function wrappers.
const functionsTemplateFile = "functions.go.tmpl"

// hydrateTemplateFile is the template filename for hydration logic.
const hydrateTemplateFile = "hydrate.go.tmpl"

// modelTemplateFile is the template filename for model structs.
const modelTemplateFile = "model.go.tmpl"

// mutatorTemplateFile is the template filename for mutator structs.
const mutatorTemplateFile = "mutator.go.tmpl"

// queryTemplateFile is the template filename for query builders.
const queryTemplateFile = "query.go.tmpl"

// relationTemplateFile is the template filename for relation bindings.
const relationTemplateFile = "relations.go.tmpl"

// schemaTemplateFile is the template filename for schema definitions.
const schemaTemplateFile = "schema.go.tmpl"

// tableTemplateFile is the template filename for table mappings.
const tableTemplateFile = "table.go.tmpl"

// outFileUnixPermission defines default file permissions for generated files.
const outFileUnixPermission fs.FileMode = 0o644

// templateFS embeds the template directory containing codegen templates.
//
//go:embed template/*.tmpl
var templateFS embed.FS

// parsedTemplates holds all pre-parsed code generation templates.
var parsedTemplates = template.Must(
	template.ParseFS(templateFS, "template/*.tmpl"),
)

// renderTemplate executes, formats, and writes a pre-parsed template.
func (e *Emitter) renderTemplate(
	tmplFile string, data any, targetPath string,
) error {
	var buf bytes.Buffer
	err := parsedTemplates.ExecuteTemplate(&buf, tmplFile, data)
	if err != nil {
		return fmt.Errorf(
			"failed to execute template '%s' -> %w", tmplFile, err,
		)
	}

	formatted, err := imports.Process(targetPath, buf.Bytes(), nil)
	if err != nil {
		return fmt.Errorf(
			"failed to format generated '%s' -> %w", tmplFile, err,
		)
	}

	err = os.WriteFile(targetPath, formatted, outFileUnixPermission)
	if err != nil {
		return fmt.Errorf(
			"failed to write generated '%s' -> %w", targetPath, err,
		)
	}

	return nil
}
