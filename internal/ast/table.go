package ast

import (
	"strings"

	"github.com/ettle/strcase"

	"github.com/uthereal/scheme-generator-psql-go/internal/inflection"
	"github.com/uthereal/scheme-generator-psql-go/internal/pipe"
)

// Table represents intermediate table metadata.
type Table struct {
	Name              string
	Schema            *Schema
	PrimaryKeyName    string
	Columns           []*Column
	PrimaryKey        []*Column
	ForeignKeys       []*ForeignKey
	UniqueConstraints []*UniqueConstraint
	BelongsTo         []*RelationBelongsTo
	BelongsToMany     []*RelationBelongsToMany
	HasOne            []*RelationHasOne
	HasMany           []*RelationHasMany
}

// formatTableIdentifier inflects and formats a table identifier into
// PascalCase.
func formatTableIdentifier(rawName string) string {
	return pipe.NewPipe(rawName).
		DoUnary(inflection.Singular).
		DoUnary(strcase.ToGoPascal).
		Unwrap()
}

// ToGoTableName converts a table state to a Go table name for scoped
// accessors.
func (t *Table) ToGoTableName() string {
	rawName := t.Name
	if t.Schema == nil || t.Schema.Name == "" {
		return formatTableIdentifier(rawName)
	}

	prefix := strings.ToLower(t.Schema.Name) + "_"
	lowerName := strings.ToLower(rawName)
	lowerCandidate, hasPrefix := strings.CutPrefix(lowerName, prefix)
	if !hasPrefix || lowerCandidate == "" {
		return formatTableIdentifier(rawName)
	}

	candidate := lowerCandidate
	if len(rawName) == len(lowerName) {
		candidate = rawName[len(prefix):]
	}
	candidateGoName := formatTableIdentifier(candidate)
	if candidateGoName == "" {
		return formatTableIdentifier(rawName)
	}

	for otherName, otherTbl := range t.Schema.Tables {
		if otherTbl == t || otherName == rawName {
			continue
		}
		if formatTableIdentifier(otherName) == candidateGoName {
			return formatTableIdentifier(rawName)
		}
	}

	return candidateGoName
}

// ToGoModelName converts a table state to a Go model name.
func (t *Table) ToGoModelName() string {
	tblName := t.ToGoTableName()
	if t.Schema == nil || t.Schema.Name == "" {
		return tblName
	}

	return formatTableIdentifier(t.Schema.Name) + tblName
}

// ColumnNames retrieves the names of all columns from the table.
func (t *Table) ColumnNames() []string {
	return ColumnNames(t.Columns)
}

// PrimaryKeyColumnNames returns a slice of column names that form the primary
// key of the table.
func (t *Table) PrimaryKeyColumnNames() []string {
	return ColumnNames(t.PrimaryKey)
}
