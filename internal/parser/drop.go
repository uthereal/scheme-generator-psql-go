package parser

import (
	"errors"
	"fmt"
	"slices"

	"github.com/pganalyze/pg_query_go/v6"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// dropSchema removes a schema from PostgresAccumulator and cleans up dangling
// foreign keys pointing into the dropped schema.
func (p *PostgresAccumulator) dropSchema(stmt *pg_query.Node_DropStmt) error {
	for _, objNode := range stmt.DropStmt.Objects {
		if objNode == nil {
			continue
		}

		schemaName := pgQueryObjectToString(objNode)
		if schemaName == "" {
			continue
		}

		_, exists := p.mapSchemaNameToSchema[schemaName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf("schema '%s' does not exist", schemaName)
		}

		delete(p.mapSchemaNameToSchema, schemaName)
		p.removeForeignKeysToSchema(schemaName)
	}

	return nil
}

// dropTable removes a table from its schema and cleans up dangling foreign keys
// pointing to the dropped table.
func (p *PostgresAccumulator) dropTable(stmt *pg_query.Node_DropStmt) error {
	for _, objNode := range stmt.DropStmt.Objects {
		if objNode == nil {
			continue
		}

		scName, tblName := splitSchemaAndName(pgQueryObjectToStrings(objNode))
		if tblName == "" {
			continue
		}

		schema, exists := p.mapSchemaNameToSchema[scName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf("table '%s.%s' does not exist", scName, tblName)
		}

		_, exists = schema.Tables[tblName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf("table '%s.%s' does not exist", scName, tblName)
		}

		delete(schema.Tables, tblName)
		p.removeForeignKeysToTable(scName, tblName)
	}

	return nil
}

// dropEnum removes an enum type from its schema.
func (p *PostgresAccumulator) dropEnum(stmt *pg_query.Node_DropStmt) error {
	for _, objNode := range stmt.DropStmt.Objects {
		if objNode == nil {
			continue
		}

		scName, typeName := splitSchemaAndName(pgQueryObjectToStrings(objNode))
		if typeName == "" {
			continue
		}

		schema, exists := p.mapSchemaNameToSchema[scName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf("enum '%s.%s' does not exist", scName, typeName)
		}

		_, exists = schema.Enums[typeName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf("enum '%s.%s' does not exist", scName, typeName)
		}

		delete(schema.Enums, typeName)
	}

	return nil
}

// dropCast returns an error as DROP CAST is not supported.
func (p *PostgresAccumulator) dropCast(_ *pg_query.Node_DropStmt) error {
	return errors.New("drop cast is not supported")
}

// dropIndex removes a matching unique constraint by index name from any table
// in the target schema, acting as a no-op for non-unique indexes.
func (p *PostgresAccumulator) dropIndex(stmt *pg_query.Node_DropStmt) error {
	for _, objNode := range stmt.DropStmt.Objects {
		if objNode == nil {
			continue
		}

		scName, idxName := splitSchemaAndName(pgQueryObjectToStrings(objNode))
		if idxName == "" {
			continue
		}

		schema, exists := p.mapSchemaNameToSchema[scName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf("schema '%s' does not exist", scName)
		}

		for _, tbl := range schema.Tables {
			tbl.UniqueConstraints = slices.DeleteFunc(
				tbl.UniqueConstraints,
				func(uc *ast.UniqueConstraint) bool {
					return uc.Name == idxName
				},
			)
		}
	}

	return nil
}

// removeForeignKeysToSchema removes FKs across surviving tables targeting sc.
func (p *PostgresAccumulator) removeForeignKeysToSchema(schemaName string) {
	for _, sc := range p.mapSchemaNameToSchema {
		for _, tbl := range sc.Tables {
			tbl.ForeignKeys = slices.DeleteFunc(
				tbl.ForeignKeys,
				func(fk *ast.ForeignKey) bool {
					return fk.RefSchema != nil &&
						fk.RefSchema.Name == schemaName
				},
			)
		}
	}
}

// removeForeignKeysToTable removes FKs across surviving tables targeting
// schemaName.tableName.
func (p *PostgresAccumulator) removeForeignKeysToTable(
	schemaName string, tableName string,
) {
	for _, sc := range p.mapSchemaNameToSchema {
		for _, tbl := range sc.Tables {
			tbl.ForeignKeys = slices.DeleteFunc(
				tbl.ForeignKeys,
				func(fk *ast.ForeignKey) bool {
					if fk.RefTable == nil || fk.RefTable.Name != tableName {
						return false
					}
					if fk.RefSchema != nil {
						return fk.RefSchema.Name == schemaName
					}
					return schemaName == defaultSchemaName
				},
			)
		}
	}
}
