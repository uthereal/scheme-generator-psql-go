package ast

// ForeignKey represents a foreign key constraint referencing target columns.
type ForeignKey struct {
	Name       string
	FKColumns  []*Column
	RefTable   *Table
	RefSchema  *Schema
	RefColumns []*Column
}

// FKColumnNames returns a slice of column names from the foreign key columns.
func (fk *ForeignKey) FKColumnNames() []string {
	return ColumnNames(fk.FKColumns)
}

// RefColumnNames returns a slice of column names from the foreign key
// reference columns.
func (fk *ForeignKey) RefColumnNames() []string {
	return ColumnNames(fk.RefColumns)
}
