package parser

import (
	"cmp"
	"errors"
	"fmt"

	"github.com/pganalyze/pg_query_go/v6"
)

// renameSchema renames an existing schema in PostgresAccumulator.
func (p *PostgresAccumulator) renameSchema(
	stmt *pg_query.Node_RenameStmt,
) error {
	oldName := stmt.RenameStmt.Subname
	if oldName == "" && stmt.RenameStmt.Relation != nil {
		oldName = stmt.RenameStmt.Relation.Relname
	}
	if oldName == "" && stmt.RenameStmt.Object != nil {
		oldName = pgQueryObjectToString(stmt.RenameStmt.Object)
	}

	newName := stmt.RenameStmt.Newname
	sc, exists := p.mapSchemaNameToSchema[oldName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("schema '%s' does not exist", oldName)
	}

	_, targetExists := p.mapSchemaNameToSchema[newName]
	if targetExists {
		return fmt.Errorf("schema '%s' already exists", newName)
	}

	sc.Name = newName
	p.mapSchemaNameToSchema[newName] = sc
	delete(p.mapSchemaNameToSchema, oldName)

	for _, schema := range p.mapSchemaNameToSchema {
		for _, tbl := range schema.Tables {
			for _, col := range tbl.Columns {
				if col.TypeSchema == oldName {
					col.TypeSchema = newName
				}
			}
			for _, fk := range tbl.ForeignKeys {
				if fk.RefSchema != nil && fk.RefSchema.Name == oldName {
					fk.RefSchema.Name = newName
				}
			}
		}
	}

	return nil
}

// renameTable renames a table in its schema and updates forward-FK stubs.
func (p *PostgresAccumulator) renameTable(
	stmt *pg_query.Node_RenameStmt,
) error {
	if stmt.RenameStmt.Relation == nil {
		return errors.New("missing relation in rename table")
	}

	scName := cmp.Or(stmt.RenameStmt.Relation.Schemaname, defaultSchemaName)
	schema, exists := p.mapSchemaNameToSchema[scName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("schema '%s' does not exist", scName)
	}

	oldName := stmt.RenameStmt.Relation.Relname
	newName := stmt.RenameStmt.Newname
	tbl, exists := schema.Tables[oldName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("table '%s.%s' does not exist", scName, oldName)
	}

	_, targetExists := schema.Tables[newName]
	if targetExists {
		return fmt.Errorf("table '%s.%s' already exists", scName, newName)
	}

	tbl.Name = newName
	schema.Tables[newName] = tbl
	delete(schema.Tables, oldName)

	for _, sc := range p.mapSchemaNameToSchema {
		for _, other := range sc.Tables {
			for _, fk := range other.ForeignKeys {
				if fk.RefTable != nil && fk.RefTable != tbl &&
					fk.RefTable.Name == oldName &&
					fk.RefSchema != nil && fk.RefSchema.Name == scName {
					fk.RefTable = tbl
					fk.RefSchema = schema
				}
			}
		}
	}

	return nil
}

// renameColumn renames a column on the specified table and updates forward-FK
// stub references.
func (p *PostgresAccumulator) renameColumn(
	stmt *pg_query.Node_RenameStmt,
) error {
	if stmt.RenameStmt.Relation == nil {
		return errors.New("missing relation in rename column")
	}

	scName := cmp.Or(stmt.RenameStmt.Relation.Schemaname, defaultSchemaName)
	schema, exists := p.mapSchemaNameToSchema[scName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("schema '%s' does not exist", scName)
	}

	tblName := stmt.RenameStmt.Relation.Relname
	tbl, exists := schema.Tables[tblName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("table '%s.%s' does not exist", scName, tblName)
	}

	oldCol := stmt.RenameStmt.Subname
	newCol := stmt.RenameStmt.Newname
	col := findTableColumn(tbl, oldCol)
	if col == nil {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf(
			"column '%s' does not exist in table '%s.%s'",
			oldCol, scName, tblName,
		)
	}

	if findTableColumn(tbl, newCol) != nil {
		return fmt.Errorf(
			"column '%s' already exists in table '%s.%s'",
			newCol, scName, tblName,
		)
	}

	col.Name = newCol

	for _, sc := range p.mapSchemaNameToSchema {
		for _, other := range sc.Tables {
			for _, fk := range other.ForeignKeys {
				if fk.RefTable == nil || fk.RefTable.Name != tblName ||
					fk.RefSchema == nil || fk.RefSchema.Name != scName {
					continue
				}
				for _, refCol := range fk.RefColumns {
					if refCol != nil && refCol != col && refCol.Name == oldCol {
						refCol.Name = newCol
					}
				}
			}
		}
	}

	return nil
}

// renameType renames an enum type in the specified schema.
func (p *PostgresAccumulator) renameType(stmt *pg_query.Node_RenameStmt) error {
	scName := defaultSchemaName
	if stmt.RenameStmt.Relation != nil {
		scName = cmp.Or(stmt.RenameStmt.Relation.Schemaname, defaultSchemaName)
	}

	oldName := stmt.RenameStmt.Subname
	if oldName == "" && stmt.RenameStmt.Object != nil {
		scName, oldName = splitSchemaAndName(
			pgQueryObjectToStrings(stmt.RenameStmt.Object),
		)
	}
	newName := stmt.RenameStmt.Newname

	schema, exists := p.mapSchemaNameToSchema[scName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("schema '%s' does not exist", scName)
	}

	enum, exists := schema.Enums[oldName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("enum '%s.%s' does not exist", scName, oldName)
	}

	_, targetExists := schema.Enums[newName]
	if targetExists {
		return fmt.Errorf("enum '%s.%s' already exists", scName, newName)
	}

	enum.Name = newName
	schema.Enums[newName] = enum
	delete(schema.Enums, oldName)

	for _, sc := range p.mapSchemaNameToSchema {
		_, shadowed := sc.Enums[oldName]
		for _, tbl := range sc.Tables {
			for _, col := range tbl.Columns {
				if col.Type != oldName {
					continue
				}
				if col.TypeSchema == scName ||
					(col.TypeSchema == "" && sc.Name == scName) ||
					(col.TypeSchema == "" && scName == defaultSchemaName &&
						!shadowed) {
					col.Type = newName
				}
			}
		}
	}

	return nil
}

// renameIndex renames a matching unique constraint index within its schema.
func (p *PostgresAccumulator) renameIndex(
	stmt *pg_query.Node_RenameStmt,
) error {
	if stmt.RenameStmt.Relation == nil {
		return nil
	}

	scName := cmp.Or(stmt.RenameStmt.Relation.Schemaname, defaultSchemaName)
	schema, exists := p.mapSchemaNameToSchema[scName]
	if !exists {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return fmt.Errorf("schema '%s' does not exist", scName)
	}

	oldName := stmt.RenameStmt.Relation.Relname
	newName := stmt.RenameStmt.Newname
	for _, tbl := range schema.Tables {
		for _, uc := range tbl.UniqueConstraints {
			if uc.Name == oldName {
				uc.Name = newName
			}
		}
	}

	return nil
}

// renameConstraint renames a primary key, foreign key, or unique constraint on
// the specified table.
func (p *PostgresAccumulator) renameConstraint(
	stmt *pg_query.Node_RenameStmt,
) error {
	if stmt.RenameStmt.Relation == nil {
		return errors.New("missing relation in rename constraint")
	}

	scName := cmp.Or(stmt.RenameStmt.Relation.Schemaname, defaultSchemaName)
	tblName := stmt.RenameStmt.Relation.Relname
	tbl, err := p.getTable(scName, tblName)
	if err != nil {
		if stmt.RenameStmt.MissingOk {
			return nil
		}
		return err
	}

	oldName := stmt.RenameStmt.Subname
	newName := stmt.RenameStmt.Newname
	if tbl.PrimaryKeyName == oldName {
		tbl.PrimaryKeyName = newName
		return nil
	}

	for _, fk := range tbl.ForeignKeys {
		if fk.Name == oldName {
			fk.Name = newName
			return nil
		}
	}

	for _, uc := range tbl.UniqueConstraints {
		if uc.Name == oldName {
			uc.Name = newName
			return nil
		}
	}

	return nil
}
