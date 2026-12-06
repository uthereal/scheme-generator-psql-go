package emitter_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// newFixtureSchemas builds a representative schema with enums, columns, and
// relations for emitter tests.
func newFixtureSchemas(t *testing.T) []*ast.Schema {
	t.Helper()

	sc := &ast.Schema{
		Name:   "public",
		Tables: make(map[string]*ast.Table),
		Enums:  make(map[string]*ast.Enum),
	}

	statusEnum := &ast.Enum{
		Name:   "status",
		Schema: sc,
		Values: []string{"ACTIVE", "INACTIVE"},
	}
	sc.Enums["status"] = statusEnum

	idCol := &ast.Column{Name: "id", Type: "int4"}
	userIDCol := &ast.Column{Name: "user_id", Type: "int4"}
	statusCol := &ast.Column{
		Name:       "status",
		Type:       "status",
		CustomType: ast.CustomEnum,
		Enum:       statusEnum,
	}

	users := &ast.Table{
		Name:       "users",
		Schema:     sc,
		Columns:    []*ast.Column{idCol, statusCol},
		PrimaryKey: []*ast.Column{idCol},
	}
	posts := &ast.Table{
		Name:       "posts",
		Schema:     sc,
		Columns:    []*ast.Column{idCol, userIDCol},
		PrimaryKey: []*ast.Column{idCol},
	}

	posts.BelongsTo = []*ast.RelationBelongsTo{
		{
			Name:           "User",
			FieldName:      "User",
			ParentModel:    "PublicPost",
			ChildModel:     "PublicUser",
			ChildMutator:   "PublicUserMutator",
			ChildTable:     users,
			ForeignKeyCols: []*ast.Column{userIDCol},
			LocalKeyCols:   []*ast.Column{idCol},
		},
	}
	users.HasMany = []*ast.RelationHasMany{
		{
			Name:           "Posts",
			FieldName:      "Posts",
			ParentModel:    "PublicUser",
			ChildModel:     "PublicPost",
			ChildMutator:   "PublicPostMutator",
			ChildTable:     posts,
			ForeignKeyCols: []*ast.Column{userIDCol},
			LocalKeyCols:   []*ast.Column{idCol},
		},
	}

	sc.Tables["users"] = users
	sc.Tables["posts"] = posts
	return []*ast.Schema{sc}
}

// assertValidGoFile parses path with go/parser and verifies every non-string
// line fits within 80 visual columns (counting tabs as 4 columns).
func assertValidGoFile(t *testing.T, path string) string {
	t.Helper()

	raw, err := os.ReadFile(path)
	require.NoError(t, err)

	fset := token.NewFileSet()
	_, err = parser.ParseFile(fset, path, raw, parser.AllErrors)
	require.NoError(t, err, "generated file %s failed to parse", path)

	content := string(raw)
	lineNo := 0
	for line := range strings.Lines(content) {
		lineNo++
		clean := strings.TrimRight(line, "\r\n")
		expanded := strings.ReplaceAll(clean, "\t", "    ")
		assert.LessOrEqual(
			t, utf8.RuneCountInString(expanded), 80,
			"%s:%d exceeds 80 cols: %s", filepath.Base(path), lineNo, clean,
		)
	}

	return content
}
