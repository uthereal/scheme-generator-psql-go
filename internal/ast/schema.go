// Package ast defines the intermediate PostgreSQL schema, table, column, enum,
// constraint, and relationship metadata used during code generation.
package ast

import (
	"cmp"
	"maps"
	"slices"

	"github.com/ettle/strcase"
)

// Schema represents intermediate schema metadata.
type Schema struct {
	Name      string
	Tables    map[string]*Table
	Enums     map[string]*Enum
	Functions []Function
}

// ToGoPascalName returns the PascalCase representation of the schema name.
func (s *Schema) ToGoPascalName() string {
	return strcase.ToGoPascal(s.Name)
}

// SortedTables returns the schema tables sorted by name.
func (s *Schema) SortedTables() []*Table {
	return slices.SortedFunc(
		maps.Values(s.Tables),
		func(a *Table, b *Table) int {
			return cmp.Compare(a.Name, b.Name)
		},
	)
}

// SortedEnums returns the schema enums sorted by name.
func (s *Schema) SortedEnums() []*Enum {
	return slices.SortedFunc(
		maps.Values(s.Enums),
		func(a *Enum, b *Enum) int {
			return cmp.Compare(a.Name, b.Name)
		},
	)
}

// SortedFunctions returns a copy of the schema functions sorted by name.
func (s *Schema) SortedFunctions() []Function {
	sorted := slices.Clone(s.Functions)
	slices.SortFunc(sorted, func(a Function, b Function) int {
		return cmp.Compare(a.Name, b.Name)
	})
	return sorted
}
