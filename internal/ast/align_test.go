package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestTable_AlignedModelFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		table     func() *ast.Table
		wantNames []string
	}{
		{
			name: "columns and all relation kinds",
			table: func() *ast.Table {
				sc := &ast.Schema{
					Name:   "public",
					Tables: make(map[string]*ast.Table),
				}

				return &ast.Table{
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
					HasOne: []*ast.RelationHasOne{
						{
							Name:       "Detail",
							FieldName:  "Detail",
							ChildModel: "PublicDetail",
						},
					},
					HasMany: []*ast.RelationHasMany{
						{
							Name:       "Entries",
							FieldName:  "Entries",
							ChildModel: "PublicEntry",
						},
					},
					BelongsToMany: []*ast.RelationBelongsToMany{
						{
							Name:       "Labels",
							FieldName:  "Labels",
							ChildModel: "PublicLabel",
						},
					},
				}
			},
			wantNames: []string{
				"CreatedAt",
				"Detail",
				"OptScore",
				"Owner",
				"Name",
				"Entries",
				"Labels",
				"Tags",
				"Score",
				"Count",
				"Code",
				"ID",
				"Active",
			},
		},
		{
			name: "pgtype and custom enum fallback types",
			table: func() *ast.Table {
				sc := &ast.Schema{
					Name:   "public",
					Tables: make(map[string]*ast.Table),
				}
				statusEnum := &ast.Enum{Name: "status", Schema: sc}

				return &ast.Table{
					Name:   "metrics",
					Schema: sc,
					Columns: []*ast.Column{
						{Name: "duration", Type: "interval"},
						{Name: "price", Type: "numeric"},
						{Name: "flags", Type: "varbit"},
						{
							Name:       "status",
							Type:       "status",
							CustomType: ast.CustomEnum,
							Enum:       statusEnum,
						},
					},
				}
			},
			wantNames: []string{
				"Price",
				"Status",
				"Flags",
				"Duration",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.table().AlignedModelFields()
			gotNames := make([]string, len(got))
			for i, field := range got {
				gotNames[i] = field.Name
			}

			assert.Equal(t, tt.wantNames, gotNames)
		})
	}
}

func TestTable_AlignedMutatorFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		columns   []*ast.Column
		wantNames []string
	}{
		{
			name: "mixed scalar, pointer, uuid, and bool fields",
			columns: []*ast.Column{
				{Name: "active", Type: "bool"},
				{Name: "id", Type: "uuid"},
				{Name: "count", Type: "int4"},
				{Name: "score", Type: "int8"},
				{Name: "name", Type: "text"},
				{Name: "created_at", Type: "timestamptz"},
				{Name: "opt_id", Type: "uuid", IsNullable: true},
			},
			wantNames: []string{
				"CreatedAt",
				"OptID",
				"Name",
				"Score",
				"Count",
				"ID",
				"Active",
			},
		},
		{
			name: "pgtype numeric and interval fields",
			columns: []*ast.Column{
				{Name: "duration", Type: "interval"},
				{Name: "price", Type: "numeric"},
				{Name: "active", Type: "bool"},
			},
			wantNames: []string{
				"Price",
				"Duration",
				"Active",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sc := &ast.Schema{
				Name:   "public",
				Tables: make(map[string]*ast.Table),
			}

			tbl := &ast.Table{
				Name:    "items",
				Schema:  sc,
				Columns: tt.columns,
			}

			got := tbl.AlignedMutatorFields()
			gotNames := make([]string, len(got))
			for i, field := range got {
				gotNames[i] = field.Name
			}

			assert.Equal(t, tt.wantNames, gotNames)
		})
	}
}
