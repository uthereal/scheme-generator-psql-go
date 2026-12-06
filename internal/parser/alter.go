package parser

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/pganalyze/pg_query_go/v6"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// addColumnDef parses a ColumnDef node and appends it to tbl.
func (p *PostgresAccumulator) addColumnDef(
	colDef *pg_query.ColumnDef, tbl *ast.Table,
) error {
	if colDef == nil {
		return nil
	}

	col := &ast.Column{
		Name:       colDef.Colname,
		IsNullable: true,
	}

	if colDef.TypeName != nil {
		col.TypeSchema, col.Type = extractTypeSchemaAndName(colDef.TypeName)
		col.IsArray = len(colDef.TypeName.ArrayBounds) > 0
	}

	for _, constrNode := range colDef.Constraints {
		if constrNode == nil {
			continue
		}

		constr, okConstr := constrNode.Node.(*pg_query.Node_Constraint)
		if !okConstr || constr.Constraint == nil {
			continue
		}

		err := p.applyColumnConstraint(constr.Constraint, col, tbl)
		if err != nil {
			return err
		}
	}

	tbl.Columns = append(tbl.Columns, col)
	return nil
}

// alterTableAddColumn appends a new column definition to tbl.
func (p *PostgresAccumulator) alterTableAddColumn(
	atCmd *pg_query.AlterTableCmd, tbl *ast.Table,
) error {
	if atCmd.Def == nil {
		return nil
	}

	colDefNode, ok := atCmd.Def.Node.(*pg_query.Node_ColumnDef)
	if !ok || colDefNode.ColumnDef == nil {
		return errors.New("expected column definition in add column")
	}

	if findTableColumn(tbl, colDefNode.ColumnDef.Colname) != nil {
		if atCmd.MissingOk {
			return nil
		}
		return fmt.Errorf(
			"column '%s' already exists in table '%s.%s'",
			colDefNode.ColumnDef.Colname, tbl.Schema.Name, tbl.Name,
		)
	}

	return p.addColumnDef(colDefNode.ColumnDef, tbl)
}

// alterTableDropColumn removes a column and cascades removal to primary key,
// foreign key, and unique constraints referencing it.
func (p *PostgresAccumulator) alterTableDropColumn(
	atCmd *pg_query.AlterTableCmd, tbl *ast.Table,
) error {
	if findTableColumn(tbl, atCmd.Name) == nil {
		if atCmd.MissingOk {
			return nil
		}
		return fmt.Errorf(
			"column '%s' does not exist in table '%s.%s'",
			atCmd.Name, tbl.Schema.Name, tbl.Name,
		)
	}

	tbl.Columns = slices.DeleteFunc(tbl.Columns, func(col *ast.Column) bool {
		return col.Name == atCmd.Name
	})

	if containsColumn(tbl.PrimaryKey, atCmd.Name) {
		tbl.PrimaryKey = nil
		tbl.PrimaryKeyName = ""
	}

	tbl.ForeignKeys = slices.DeleteFunc(
		tbl.ForeignKeys,
		func(fk *ast.ForeignKey) bool {
			return containsColumn(fk.FKColumns, atCmd.Name)
		},
	)

	tbl.UniqueConstraints = slices.DeleteFunc(
		tbl.UniqueConstraints,
		func(uc *ast.UniqueConstraint) bool {
			return containsColumn(uc.Columns, atCmd.Name)
		},
	)

	for _, sc := range p.mapSchemaNameToSchema {
		for _, other := range sc.Tables {
			other.ForeignKeys = slices.DeleteFunc(
				other.ForeignKeys,
				func(fk *ast.ForeignKey) bool {
					if !containsColumn(fk.RefColumns, atCmd.Name) {
						return false
					}
					if fk.RefTable == tbl {
						return true
					}
					return fk.RefTable != nil && fk.RefTable.Name == tbl.Name &&
						fk.RefSchema != nil &&
						fk.RefSchema.Name == tbl.Schema.Name
				},
			)
		}
	}

	return nil
}

// alterTableColumnDefault updates or clears a default value for a column.
func (p *PostgresAccumulator) alterTableColumnDefault(
	atCmd *pg_query.AlterTableCmd, tbl *ast.Table,
) error {
	col := findTableColumn(tbl, atCmd.Name)
	if col == nil {
		return fmt.Errorf(
			"column '%s' does not exist in table '%s.%s'",
			atCmd.Name, tbl.Schema.Name, tbl.Name,
		)
	}

	if atCmd.Def != nil {
		col.Default = new("default")
		return nil
	}

	col.Default = nil
	return nil
}

// alterTableColumnNullability alters the nullable constraint on a column.
func (p *PostgresAccumulator) alterTableColumnNullability(
	colName string, isNullable bool, tbl *ast.Table,
) error {
	col := findTableColumn(tbl, colName)
	if col == nil {
		return fmt.Errorf(
			"column '%s' does not exist in table '%s.%s'",
			colName, tbl.Schema.Name, tbl.Name,
		)
	}

	if isNullable && containsColumn(tbl.PrimaryKey, colName) {
		return fmt.Errorf(
			"column '%s' is in a primary key of table '%s.%s'",
			colName, tbl.Schema.Name, tbl.Name,
		)
	}

	col.IsNullable = isNullable
	return nil
}

// alterTableColumnType alters the data type of an existing column.
func (p *PostgresAccumulator) alterTableColumnType(
	atCmd *pg_query.AlterTableCmd, tbl *ast.Table,
) error {
	if atCmd.Def == nil {
		return nil
	}

	colDefNode, ok := atCmd.Def.Node.(*pg_query.Node_ColumnDef)
	if !ok || colDefNode.ColumnDef == nil {
		return nil
	}

	colName := cmp.Or(colDefNode.ColumnDef.Colname, atCmd.Name)
	col := findTableColumn(tbl, colName)
	if col == nil {
		return fmt.Errorf(
			"column '%s' does not exist in table '%s.%s'",
			colName, tbl.Schema.Name, tbl.Name,
		)
	}

	var newSchema string
	var newType string
	newIsArray := false
	if colDefNode.ColumnDef.TypeName != nil {
		newSchema, newType = extractTypeSchemaAndName(
			colDefNode.ColumnDef.TypeName,
		)
		newIsArray = len(colDefNode.ColumnDef.TypeName.ArrayBounds) > 0
	}

	col.TypeSchema = newSchema
	col.Type = newType
	col.IsArray = newIsArray
	col.CustomType = ast.CustomNone
	col.Enum = nil
	return nil
}

// alterTableAddConstraint adds a primary key, unique, or foreign key
// constraint to tbl.
func (p *PostgresAccumulator) alterTableAddConstraint(
	atCmd *pg_query.AlterTableCmd, tbl *ast.Table,
) error {
	if atCmd.Def == nil {
		return nil
	}

	constrNode, ok := atCmd.Def.Node.(*pg_query.Node_Constraint)
	if !ok || constrNode.Constraint == nil {
		return errors.New("expected constraint in add constraint")
	}

	return p.applyTableConstraint(constrNode.Constraint, tbl)
}

// alterTableDropConstraint drops a named constraint from tbl.
func (p *PostgresAccumulator) alterTableDropConstraint(
	atCmd *pg_query.AlterTableCmd, tbl *ast.Table,
) error {
	constrName := atCmd.Name
	if constrName == "" {
		return nil
	}

	if tbl.PrimaryKeyName == constrName {
		tbl.PrimaryKey = nil
		tbl.PrimaryKeyName = ""
		return nil
	}

	prevFKCount := len(tbl.ForeignKeys)
	tbl.ForeignKeys = slices.DeleteFunc(
		tbl.ForeignKeys,
		func(fk *ast.ForeignKey) bool {
			return fk.Name == constrName
		},
	)
	if len(tbl.ForeignKeys) < prevFKCount {
		return nil
	}

	tbl.UniqueConstraints = slices.DeleteFunc(
		tbl.UniqueConstraints,
		func(uc *ast.UniqueConstraint) bool {
			return uc.Name == constrName
		},
	)

	return nil
}

// alterEnum adds or renames a value on an existing enum type.
func (p *PostgresAccumulator) alterEnum(n *pg_query.Node_AlterEnumStmt) error {
	stmt := n.AlterEnumStmt
	if len(stmt.TypeName) == 0 {
		return errors.New("missing type name in alter type")
	}

	scName, typeName := extractSchemaAndName(stmt.TypeName)
	schema, err := p.getSchema(scName)
	if err != nil {
		return err
	}

	enum, exists := schema.Enums[typeName]
	if !exists {
		return fmt.Errorf("enum '%s.%s' does not exist", scName, typeName)
	}

	if stmt.OldVal != "" {
		idx := slices.Index(enum.Values, stmt.OldVal)
		if idx < 0 {
			return fmt.Errorf(
				"enum value '%s' does not exist on '%s.%s'",
				stmt.OldVal, scName, typeName,
			)
		}
		if stmt.NewVal != stmt.OldVal &&
			slices.Contains(enum.Values, stmt.NewVal) {
			return fmt.Errorf(
				"enum value '%s' already exists on '%s.%s'",
				stmt.NewVal, scName, typeName,
			)
		}
		enum.Values[idx] = stmt.NewVal
		return nil
	}

	if stmt.NewVal == "" {
		return nil
	}
	if slices.Contains(enum.Values, stmt.NewVal) {
		if stmt.SkipIfNewValExists {
			return nil
		}
		return fmt.Errorf(
			"enum value '%s' already exists on '%s.%s'",
			stmt.NewVal, scName, typeName,
		)
	}

	if stmt.NewValNeighbor != "" {
		idx := slices.Index(enum.Values, stmt.NewValNeighbor)
		if idx < 0 {
			return fmt.Errorf(
				"enum value '%s' does not exist on '%s.%s'",
				stmt.NewValNeighbor, scName, typeName,
			)
		}
		if stmt.NewValIsAfter {
			idx++
		}
		enum.Values = slices.Insert(enum.Values, idx, stmt.NewVal)
		return nil
	}

	enum.Values = append(enum.Values, stmt.NewVal)
	return nil
}

// alterObjectSchema moves an existing table or enum type to a new schema.
func (p *PostgresAccumulator) alterObjectSchema(
	n *pg_query.Node_AlterObjectSchemaStmt,
) error {
	stmt := n.AlterObjectSchemaStmt
	dstName := cmp.Or(stmt.Newschema, defaultSchemaName)
	dstSchema, err := p.getSchema(dstName)
	if err != nil {
		return err
	}

	switch stmt.ObjectType {
	case pg_query.ObjectType_OBJECT_TABLE:
		if stmt.Relation == nil {
			return nil
		}
		return p.moveTableSchema(stmt, dstSchema)
	case pg_query.ObjectType_OBJECT_TYPE:
		if stmt.Object == nil {
			return nil
		}
		return p.moveEnumSchema(stmt, dstSchema)
	default:
		return nil
	}
}

// moveTableSchema moves a table to dstSchema and updates referencing FKs.
func (p *PostgresAccumulator) moveTableSchema(
	stmt *pg_query.AlterObjectSchemaStmt, dstSchema *ast.Schema,
) error {
	srcName := cmp.Or(stmt.Relation.Schemaname, defaultSchemaName)
	objName := stmt.Relation.Relname
	srcSchema, err := p.getSchema(srcName)
	if err != nil {
		if stmt.MissingOk {
			return nil
		}
		return err
	}

	tbl, exists := srcSchema.Tables[objName]
	if !exists {
		if stmt.MissingOk {
			return nil
		}
		return fmt.Errorf("table '%s.%s' does not exist", srcName, objName)
	}

	if srcSchema == dstSchema {
		return nil
	}

	_, targetExists := dstSchema.Tables[objName]
	if targetExists {
		return fmt.Errorf(
			"table '%s.%s' already exists", dstSchema.Name, objName,
		)
	}

	tbl.Schema = dstSchema
	dstSchema.Tables[objName] = tbl
	delete(srcSchema.Tables, objName)

	for _, sc := range p.mapSchemaNameToSchema {
		for _, other := range sc.Tables {
			for _, fk := range other.ForeignKeys {
				if fk.RefTable == tbl {
					fk.RefSchema = dstSchema
					continue
				}
				if fk.RefTable != nil && fk.RefTable.Name == objName &&
					fk.RefSchema != nil && fk.RefSchema.Name == srcName {
					fk.RefTable = tbl
					fk.RefSchema = dstSchema
				}
			}
		}
	}

	return nil
}

// moveEnumSchema moves an enum type to dstSchema and updates column type refs.
func (p *PostgresAccumulator) moveEnumSchema(
	stmt *pg_query.AlterObjectSchemaStmt, dstSchema *ast.Schema,
) error {
	srcName, enumName := splitSchemaAndName(pgQueryObjectToStrings(stmt.Object))
	srcSchema, err := p.getSchema(srcName)
	if err != nil {
		if stmt.MissingOk {
			return nil
		}
		return err
	}

	enum, exists := srcSchema.Enums[enumName]
	if !exists {
		if stmt.MissingOk {
			return nil
		}
		return fmt.Errorf("enum '%s.%s' does not exist", srcName, enumName)
	}

	if srcSchema == dstSchema {
		return nil
	}

	_, targetExists := dstSchema.Enums[enumName]
	if targetExists {
		return fmt.Errorf(
			"enum '%s.%s' already exists", dstSchema.Name, enumName,
		)
	}

	enum.Schema = dstSchema
	dstSchema.Enums[enumName] = enum
	delete(srcSchema.Enums, enumName)

	for _, sc := range p.mapSchemaNameToSchema {
		_, shadowed := sc.Enums[enumName]
		for _, tbl := range sc.Tables {
			for _, col := range tbl.Columns {
				if col.Type != enumName {
					continue
				}
				if col.TypeSchema == srcName ||
					(col.TypeSchema == "" && sc.Name == srcName) ||
					(col.TypeSchema == "" && srcName == defaultSchemaName &&
						!shadowed) {
					col.TypeSchema = dstSchema.Name
				}
			}
		}
	}

	return nil
}

// resolveForeignKeyTarget retrieves the target schema and table for an FK,
// returning an unattached stub reference when the target is not yet defined.
func (p *PostgresAccumulator) resolveForeignKeyTarget(
	pktable *pg_query.RangeVar,
) (*ast.Schema, *ast.Table) {
	refScName := cmp.Or(pktable.Schemaname, defaultSchemaName)
	refTblName := pktable.Relname

	refSc, exists := p.mapSchemaNameToSchema[refScName]
	if !exists {
		stubSc := &ast.Schema{Name: refScName}
		return stubSc, &ast.Table{Name: refTblName, Schema: stubSc}
	}

	refTbl, existsTbl := refSc.Tables[refTblName]
	if !existsTbl {
		return refSc, &ast.Table{Name: refTblName, Schema: refSc}
	}

	return refSc, refTbl
}

// applyColumnConstraint applies an inline column constraint to column/table.
func (p *PostgresAccumulator) applyColumnConstraint(
	c *pg_query.Constraint, col *ast.Column, table *ast.Table,
) error {
	switch c.Contype {
	case pg_query.ConstrType_CONSTR_PRIMARY:
		if len(table.PrimaryKey) > 0 {
			return fmt.Errorf(
				"multiple primary keys for table '%s.%s'",
				table.Schema.Name, table.Name,
			)
		}
		col.IsNullable = false
		table.PrimaryKey = append(table.PrimaryKey, col)
		table.PrimaryKeyName = cmp.Or(c.Conname, table.Name+"_pkey")

	case pg_query.ConstrType_CONSTR_NOTNULL:
		col.IsNullable = false

	case pg_query.ConstrType_CONSTR_NULL:
		col.IsNullable = true

	case pg_query.ConstrType_CONSTR_DEFAULT:
		col.Default = new("default")

	case pg_query.ConstrType_CONSTR_UNIQUE:
		name := c.Conname
		if name == "" {
			name = defaultConstraintName(table.Name, []string{col.Name}, "key")
		}
		table.UniqueConstraints = append(
			table.UniqueConstraints,
			&ast.UniqueConstraint{
				Name:    name,
				Columns: []*ast.Column{col},
			},
		)

	case pg_query.ConstrType_CONSTR_FOREIGN:
		fk := ast.ForeignKey{
			Name:      c.Conname,
			FKColumns: []*ast.Column{col},
		}
		if fk.Name == "" {
			fk.Name = defaultConstraintName(
				table.Name, []string{col.Name}, "fkey",
			)
		}
		if c.Pktable != nil {
			fk.RefSchema, fk.RefTable = p.resolveForeignKeyTarget(c.Pktable)
		}
		appendForeignKeyReferences(&fk, c.PkAttrs)
		table.ForeignKeys = append(table.ForeignKeys, &fk)
	}

	return nil
}

// applyTableConstraint applies a table-level constraint to table metadata.
func (p *PostgresAccumulator) applyTableConstraint(
	c *pg_query.Constraint, table *ast.Table,
) error {
	switch c.Contype {
	case pg_query.ConstrType_CONSTR_PRIMARY:
		if len(table.PrimaryKey) > 0 {
			return fmt.Errorf(
				"multiple primary keys for table '%s.%s'",
				table.Schema.Name, table.Name,
			)
		}
		cols := resolveTableColumns(table, c.Keys)
		if len(cols) == 0 && c.Indexname != "" {
			for _, uc := range table.UniqueConstraints {
				if uc.Name == c.Indexname {
					cols = uc.Columns
					break
				}
			}
		}
		for _, col := range cols {
			col.IsNullable = false
		}
		table.PrimaryKey = append(table.PrimaryKey, cols...)
		table.PrimaryKeyName = cmp.Or(c.Conname, table.Name+"_pkey")

	case pg_query.ConstrType_CONSTR_UNIQUE:
		cols := resolveTableColumns(table, c.Keys)
		if len(cols) == 0 {
			if c.Indexname != "" && c.Conname != "" {
				for _, uc := range table.UniqueConstraints {
					if uc.Name == c.Indexname {
						uc.Name = c.Conname
						break
					}
				}
			}
			return nil
		}
		name := c.Conname
		if name == "" {
			name = defaultConstraintName(
				table.Name, ast.ColumnNames(cols), "key",
			)
		}
		table.UniqueConstraints = append(
			table.UniqueConstraints,
			&ast.UniqueConstraint{
				Name:    name,
				Columns: cols,
			},
		)

	case pg_query.ConstrType_CONSTR_FOREIGN:
		fk := ast.ForeignKey{
			Name: c.Conname,
		}
		if c.Pktable != nil {
			fk.RefSchema, fk.RefTable = p.resolveForeignKeyTarget(c.Pktable)
		}
		for _, fkNode := range c.FkAttrs {
			colName := pgQueryNodeToString(fkNode)
			colPtr := findTableColumn(table, colName)
			if colPtr == nil {
				colPtr = &ast.Column{Name: colName}
			}
			fk.FKColumns = append(fk.FKColumns, colPtr)
		}
		if fk.Name == "" {
			fk.Name = defaultConstraintName(
				table.Name, fk.FKColumnNames(), "fkey",
			)
		}
		appendForeignKeyReferences(&fk, c.PkAttrs)
		table.ForeignKeys = append(table.ForeignKeys, &fk)
	}

	return nil
}

// appendForeignKeyReferences populates referenced column pointers on an FK.
func appendForeignKeyReferences(fk *ast.ForeignKey, pkAttrs []*pg_query.Node) {
	for _, pkNode := range pkAttrs {
		refColName := pgQueryNodeToString(pkNode)
		var refColPtr *ast.Column
		if fk.RefTable != nil {
			refColPtr = findTableColumn(fk.RefTable, refColName)
		}
		if refColPtr == nil {
			refColPtr = &ast.Column{Name: refColName}
		}
		fk.RefColumns = append(fk.RefColumns, refColPtr)
	}
}

// defaultConstraintName builds a PostgreSQL default constraint name.
func defaultConstraintName(
	tableName string, colNames []string, suffix string,
) string {
	if len(colNames) == 0 {
		return tableName + "_" + suffix
	}
	return tableName + "_" + strings.Join(colNames, "_") + "_" + suffix
}

// findTableColumn returns the column named colName on table, or nil if absent.
func findTableColumn(table *ast.Table, colName string) *ast.Column {
	for _, col := range table.Columns {
		if col.Name == colName {
			return col
		}
	}
	return nil
}

// resolveTableColumns resolves column pointers on table matching keyNodes.
func resolveTableColumns(
	table *ast.Table, keyNodes []*pg_query.Node,
) []*ast.Column {
	cols := make([]*ast.Column, 0, len(keyNodes))
	for _, keyNode := range keyNodes {
		colName := pgQueryNodeToString(keyNode)
		colPtr := findTableColumn(table, colName)
		if colPtr != nil {
			cols = append(cols, colPtr)
		}
	}
	return cols
}

// containsColumn reports whether cols includes a column named colName.
func containsColumn(cols []*ast.Column, colName string) bool {
	return slices.ContainsFunc(cols, func(col *ast.Column) bool {
		return col != nil && col.Name == colName
	})
}
