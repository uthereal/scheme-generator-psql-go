package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestSchema_ToGoPascalName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		schema ast.Schema
		want   string
	}{
		{
			name:   "simple schema name",
			schema: ast.Schema{Name: "public"},
			want:   "Public",
		},
		{
			name:   "snake case schema name",
			schema: ast.Schema{Name: "auth_v2"},
			want:   "AuthV2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.schema.ToGoPascalName())
		})
	}
}

func TestSchema_SortedTables(t *testing.T) {
	t.Parallel()
	tblA := &ast.Table{Name: "accounts"}
	tblB := &ast.Table{Name: "blogs"}
	tblU := &ast.Table{Name: "users"}

	tests := []struct {
		name   string
		schema ast.Schema
		want   []*ast.Table
	}{
		{
			name: "unsorted map returns sorted slice",
			schema: ast.Schema{
				Name: "public",
				Tables: map[string]*ast.Table{
					"users":    tblU,
					"accounts": tblA,
					"blogs":    tblB,
				},
			},
			want: []*ast.Table{tblA, tblB, tblU},
		},
		{
			name: "empty tables map",
			schema: ast.Schema{
				Name:   "empty",
				Tables: map[string]*ast.Table{},
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.schema.SortedTables())
		})
	}
}

func TestSchema_SortedEnums(t *testing.T) {
	t.Parallel()
	enumA := &ast.Enum{Name: "account_status"}
	enumZ := &ast.Enum{Name: "zone_type"}

	tests := []struct {
		name   string
		schema ast.Schema
		want   []*ast.Enum
	}{
		{
			name: "unsorted map returns sorted slice",
			schema: ast.Schema{
				Name: "public",
				Enums: map[string]*ast.Enum{
					"zone_type":      enumZ,
					"account_status": enumA,
				},
			},
			want: []*ast.Enum{enumA, enumZ},
		},
		{
			name: "empty enums map",
			schema: ast.Schema{
				Name:  "empty",
				Enums: map[string]*ast.Enum{},
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.schema.SortedEnums())
		})
	}
}
