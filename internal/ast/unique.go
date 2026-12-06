package ast

// UniqueConstraint represents a unique constraint on one or more columns.
type UniqueConstraint struct {
	Name    string
	Columns []*Column
}

// ColumnNames returns a slice of column names from the unique constraint
// columns.
func (uc *UniqueConstraint) ColumnNames() []string {
	return ColumnNames(uc.Columns)
}
