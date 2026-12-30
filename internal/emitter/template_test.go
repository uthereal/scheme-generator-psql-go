package emitter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestEmitter_renderTemplate(t *testing.T) {
	t.Parallel()

	sc := &ast.Schema{
		Name:   "public",
		Tables: make(map[string]*ast.Table),
		Enums:  make(map[string]*ast.Enum),
	}
	sc.Enums["role"] = &ast.Enum{
		Name:   "role",
		Schema: sc,
		Values: []string{"admin", "member"},
	}
	idCol := &ast.Column{Name: "id", Type: "int4"}
	nameCol := &ast.Column{Name: "name", Type: "text"}
	tbl := &ast.Table{
		Name:       "users",
		Schema:     sc,
		Columns:    []*ast.Column{idCol, nameCol},
		PrimaryKey: []*ast.Column{idCol},
	}
	sc.Tables["users"] = tbl

	tablePayload := tablesTemplateData{
		PackageName:  "testpkg",
		Tables:       []*ast.Table{tbl},
		HasRelations: false,
	}
	schemaPayload := schemasTemplateData{
		PackageName: "testpkg",
		Schemas:     []*ast.Schema{sc},
	}

	tests := []struct {
		name     string
		tmplFile string
		outFile  string
		data     any
		want     []string
		notWant  []string
	}{
		{
			name:     "enum template",
			tmplFile: enumTemplateFile,
			outFile:  "enums.go",
			data:     schemaPayload,
			want: []string{
				"type PublicRole string",
				`const PublicRoleAdmin PublicRole = "admin"`,
			},
		},
		{
			name:     "model template prunes unused imports",
			tmplFile: modelTemplateFile,
			outFile:  "models.go",
			data:     tablePayload,
			want: []string{
				"type PublicUser struct", "ID   int32", "Name string",
			},
			notWant: []string{`"time"`, `"net"`, `"github.com/google/uuid"`},
		},
		{
			name:     "mutator template",
			tmplFile: mutatorTemplateFile,
			outFile:  "mutator.go",
			data:     tablePayload,
			want: []string{
				"type PublicUserMutator struct", "contract.Set[int32]",
			},
		},
		{
			name:     "schema template",
			tmplFile: schemaTemplateFile,
			outFile:  "schema.go",
			data:     schemaPayload,
			want: []string{
				"type schemaTablePublicUser struct",
				"var PublicUserSchema = schemaTablePublicUser{",
				`Schema: "public"`,
				`Table:  "users"`,
			},
			notWant: []string{"var Schema = struct", "schemaNamespace"},
		},
		{
			name:     "table template",
			tmplFile: tableTemplateFile,
			outFile:  "table.go",
			data:     schemaPayload,
			want: []string{
				"var PublicUserTable = contract.TableMetadata[*PublicUser]{",
				`SchemaName: "public"`,
				`TableName:  "users"`,
			},
			notWant: []string{"var Table = struct"},
		},
		{
			name:     "hydrate template",
			tmplFile: hydrateTemplateFile,
			outFile:  "hydrate.go",
			data:     tablePayload,
			want: []string{
				"func HydratePublicUser(",
				"tbl := PublicUserSchema",
			},
			notWant: []string{"var Hydrate = struct"},
		},
		{
			name:     "dehydrate template",
			tmplFile: dehydrateTemplateFile,
			outFile:  "dehydrate.go",
			data:     tablePayload,
			want: []string{
				"func DehydratePublicUser(",
				"tbl := PublicUserSchema",
				"mutator.ID.IsSet",
			},
			notWant: []string{"var Dehydrate = struct"},
		},
		{
			name:     "query template returns builder directly",
			tmplFile: queryTemplateFile,
			outFile:  "query.go",
			data:     tablePayload,
			want: []string{
				"func NewPublicUserQuery(",
				"return orm.NewQueryBuilder[",
				"PublicUserTable,",
				"HydratePublicUser,",
				"DehydratePublicUser,",
			},
		},
		{
			name:     "relations template without relations omits init",
			tmplFile: relationTemplateFile,
			outFile:  "relations.go",
			data:     tablePayload,
			want:     []string{"package testpkg"},
			notWant:  []string{"func init()"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			outDir := t.TempDir()
			target := filepath.Join(outDir, tt.outFile)
			em := NewEmitter(outDir, "testpkg")
			err := em.renderTemplate(tt.tmplFile, tt.data, target)
			require.NoError(t, err)

			raw, err := os.ReadFile(target)
			require.NoError(t, err)
			content := string(raw)
			for _, w := range tt.want {
				assert.Contains(t, content, w)
			}
			for _, nw := range tt.notWant {
				assert.NotContains(t, content, nw)
			}
		})
	}

	errTests := []struct {
		name        string
		tmplFile    string
		data        any
		target      func(t *testing.T) string
		errContains string
	}{
		{
			name:     "nonexistent template",
			tmplFile: "does_not_exist.go.tmpl",
			data:     nil,
			target: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "x.go")
			},
			errContains: "failed to execute template",
		},
		{
			name:     "invalid go package fails formatting",
			tmplFile: enumTemplateFile,
			data:     schemasTemplateData{PackageName: "123 bad"},
			target: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "x.go")
			},
			errContains: "failed to format generated",
		},
		{
			name:     "unwritable target path fails write",
			tmplFile: enumTemplateFile,
			data:     schemaPayload,
			target: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "missing", "enums.go")
			},
			errContains: "failed to write generated",
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			em := NewEmitter(t.TempDir(), "testpkg")
			err := em.renderTemplate(tt.tmplFile, tt.data, tt.target(t))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}
