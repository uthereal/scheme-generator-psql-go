package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestTable_AlignedModelFields(t *testing.T) {
	t.Parallel()

	sc := &ast.Schema{
		Name:   "public",
		Tables: make(map[string]*ast.Table),
	}
	tbl := &ast.Table{
		Name:   "items",
		Schema: sc,
		Columns: []*ast.Column{
			{Name: "active", Type: "bool"},
			{Name: "id", Type: "uuid"},
			{Name: "code", Type: "int2"},
			{Name: "count", Type: "int4"},
			{Name: "score", Type: "int8"},
			{Name: "name", Type: "text"},
			{Name: "created_at", Type: "timestamptz"},
			{Name: "tags", Type: "text", IsArray: true},
			{Name: "opt_score", Type: "int8", IsNullable: true},
		},
		BelongsTo: []*ast.RelationBelongsTo{
			{
				Name:       "Owner",
				FieldName:  "Owner",
				ChildModel: "PublicUser",
			},
		},
		HasMany: []*ast.RelationHasMany{
			{
				Name:       "Entries",
				FieldName:  "Entries",
				ChildModel: "PublicEntry",
			},
		},
	}

	got := tbl.AlignedModelFields()
	gotNames := make([]string, len(got))
	for i, field := range got {
		gotNames[i] = field.Name
	}

	// Order: align=8 pointerful (tail 0: time.Time, *T; tail 8: string;
	// tail 16: []T), then align=8 pointer-free (int64), align=4 (int32),
	// align=2 (int16), align=1 (uuid.UUID 16B, bool 1B).
	wantNames := []string{
		"CreatedAt",
		"OptScore",
		"Owner",
		"Name",
		"Entries",
		"Tags",
		"Score",
		"Count",
		"Code",
		"ID",
		"Active",
	}
	assert.Equal(t, wantNames, gotNames)
}

func TestTable_AlignedMutatorFields(t *testing.T) {
	t.Parallel()

	sc := &ast.Schema{
		Name:   "public",
		Tables: make(map[string]*ast.Table),
	}
	tbl := &ast.Table{
		Name:   "items",
		Schema: sc,
		Columns: []*ast.Column{
			{Name: "active", Type: "bool"},
			{Name: "id", Type: "uuid"},
			{Name: "count", Type: "int4"},
			{Name: "score", Type: "int8"},
			{Name: "name", Type: "text"},
			{Name: "created_at", Type: "timestamptz"},
			{Name: "opt_id", Type: "uuid", IsNullable: true},
		},
	}

	got := tbl.AlignedMutatorFields()
	gotNames := make([]string, len(got))
	for i, field := range got {
		gotNames[i] = field.Name
	}

	wantNames := []string{
		"CreatedAt",
		"OptID",
		"Name",
		"Score",
		"Count",
		"ID",
		"Active",
	}
	assert.Equal(t, wantNames, gotNames)
}
