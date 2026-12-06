package ast

import (
	"fmt"
)

// RelationBelongsTo represents an auto-detected belongs-to relationship.
type RelationBelongsTo struct {
	Name           string
	FieldName      string
	ParentModel    string
	ChildModel     string
	ChildMutator   string
	ChildTable     *Table
	ForeignKeyCols []*Column
	LocalKeyCols   []*Column
}

// RelationHasOne represents an auto-detected has-one relationship.
type RelationHasOne struct {
	Name           string
	FieldName      string
	ParentModel    string
	ChildModel     string
	ChildMutator   string
	ChildTable     *Table
	ForeignKeyCols []*Column
	LocalKeyCols   []*Column
}

// RelationHasMany represents an auto-detected has-many relationship.
type RelationHasMany struct {
	Name           string
	FieldName      string
	ParentModel    string
	ChildModel     string
	ChildMutator   string
	ChildTable     *Table
	ForeignKeyCols []*Column
	LocalKeyCols   []*Column
}

// RelationBelongsToMany represents an auto-detected belongs-to-many relation.
type RelationBelongsToMany struct {
	Name               string
	FieldName          string
	ParentModel        string
	ChildModel         string
	ChildMutator       string
	ChildTable         *Table
	JoinTableSchema    string
	JoinTable          string
	JoinTableFK1       string
	JoinTableFK2       string
	ChildForeignKeyCol *Column
	ParentKeyCol       *Column
}

// formatQueryRelationType formats a 3-type-parameter schema relation type.
func formatQueryRelationType(
	kind string, parentModel string, childModel string, childMutator string,
) string {
	return fmt.Sprintf(
		"relation.%s[\n\t\t\t\t%s,\n\t\t\t\t%s,\n\t\t\t\t%s,\n\t\t\t]",
		kind, parentModel, childModel, childMutator,
	)
}

// ToQueryRelationType returns the type-safe schema relation type.
func (r *RelationBelongsTo) ToQueryRelationType() string {
	return formatQueryRelationType(
		"BelongsTo", r.ParentModel, r.ChildModel, r.ChildMutator,
	)
}

// ToQueryRelationType returns the type-safe schema relation type.
func (r *RelationHasOne) ToQueryRelationType() string {
	return formatQueryRelationType(
		"HasOne", r.ParentModel, r.ChildModel, r.ChildMutator,
	)
}

// ToQueryRelationType returns the type-safe schema relation type.
func (r *RelationHasMany) ToQueryRelationType() string {
	return formatQueryRelationType(
		"HasMany", r.ParentModel, r.ChildModel, r.ChildMutator,
	)
}

// ToQueryRelationType returns the type-safe schema relation type.
func (r *RelationBelongsToMany) ToQueryRelationType() string {
	return formatQueryRelationType(
		"BelongsToMany", r.ParentModel, r.ChildModel, r.ChildMutator,
	)
}
