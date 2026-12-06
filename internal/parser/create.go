package parser

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/pganalyze/pg_query_go/v6"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// createSchema initializes and adds a new schema to PostgresAccumulator.
func (p *PostgresAccumulator) createSchema(
	n *pg_query.Node_CreateSchemaStmt,
) error {
	stmt := n.CreateSchemaStmt
	schemaName := stmt.Schemaname
	if schemaName == "" && stmt.Authrole != nil {
		schemaName = stmt.Authrole.Rolename
	}
	if schemaName == "" {
		return errors.New("missing schema name in create schema")
	}

	_, exists := p.mapSchemaNameToSchema[schemaName]
	if exists {
		if stmt.IfNotExists {
			return nil
		}
		return fmt.Errorf("schema '%s' already exists", schemaName)
	}

	p.mapSchemaNameToSchema[schemaName] = &ast.Schema{
		Name:   schemaName,
		Enums:  make(map[string]*ast.Enum),
		Tables: make(map[string]*ast.Table),
	}

	return nil
}

// createTable adds a new table metadata entry in the specified schema.
func (p *PostgresAccumulator) createTable(n *pg_query.Node_CreateStmt) error {
	stmt := n.CreateStmt
	if stmt.Relation == nil {
		return errors.New("missing relation in create table")
	}

	schemaName := cmp.Or(stmt.Relation.Schemaname, defaultSchemaName)

	tableName := stmt.Relation.Relname
	schema, err := p.getSchema(schemaName)
	if err != nil {
		return err
	}

	_, exists := schema.Tables[tableName]
	if exists {
		if stmt.IfNotExists {
			return nil
		}
		return fmt.Errorf(
			"table '%s.%s' already exists", schemaName, tableName,
		)
	}

	tbl := &ast.Table{
		Name:   tableName,
		Schema: schema,
	}

	for _, elt := range stmt.TableElts {
		if elt == nil {
			continue
		}
		colNode, ok := elt.Node.(*pg_query.Node_ColumnDef)
		if !ok || colNode.ColumnDef == nil {
			continue
		}
		if findTableColumn(tbl, colNode.ColumnDef.Colname) != nil {
			return fmt.Errorf(
				"column '%s' already exists in table '%s.%s'",
				colNode.ColumnDef.Colname, schemaName, tableName,
			)
		}
		err = p.addColumnDef(colNode.ColumnDef, tbl)
		if err != nil {
			return err
		}
	}

	for _, elt := range stmt.TableElts {
		if elt == nil {
			continue
		}
		constrNode, ok := elt.Node.(*pg_query.Node_Constraint)
		if !ok || constrNode.Constraint == nil {
			continue
		}
		err = p.applyTableConstraint(constrNode.Constraint, tbl)
		if err != nil {
			return err
		}
	}

	schema.Tables[tableName] = tbl
	return nil
}

// createEnum parses and registers an ENUM type in the specified schema.
func (p *PostgresAccumulator) createEnum(
	n *pg_query.Node_CreateEnumStmt,
) error {
	stmt := n.CreateEnumStmt
	if len(stmt.TypeName) == 0 {
		return errors.New("missing type name in create type")
	}

	scName, typeName := extractSchemaAndName(stmt.TypeName)
	schema, err := p.getSchema(scName)
	if err != nil {
		return err
	}

	_, exists := schema.Enums[typeName]
	if exists {
		return fmt.Errorf("enum '%s.%s' already exists", scName, typeName)
	}

	enumVals := make([]string, 0, len(stmt.Vals))
	for _, valNode := range stmt.Vals {
		if valNode == nil {
			continue
		}
		switch v := valNode.Node.(type) {
		case *pg_query.Node_String_:
			if v.String_ != nil {
				enumVals = append(enumVals, v.String_.Sval)
			}
		case *pg_query.Node_AConst:
			if v.AConst == nil {
				continue
			}
			strVal, ok := v.AConst.Val.(*pg_query.A_Const_Sval)
			if ok && strVal.Sval != nil {
				enumVals = append(enumVals, strVal.Sval.Sval)
			}
		}
	}

	schema.Enums[typeName] = &ast.Enum{
		Name:   typeName,
		Schema: schema,
		Values: enumVals,
	}

	return nil
}

// createIndex registers a unique constraint for non-partial CREATE UNIQUE INDEX
// statements.
func (p *PostgresAccumulator) createIndex(n *pg_query.Node_IndexStmt) error {
	stmt := n.IndexStmt
	if !stmt.Unique || stmt.WhereClause != nil {
		return nil
	}
	if stmt.Relation == nil {
		return errors.New("missing relation in create index")
	}

	schemaName := cmp.Or(stmt.Relation.Schemaname, defaultSchemaName)

	tbl, err := p.getTable(schemaName, stmt.Relation.Relname)
	if err != nil {
		return err
	}

	cols := make([]*ast.Column, 0, len(stmt.IndexParams))
	for _, paramNode := range stmt.IndexParams {
		if paramNode == nil {
			return nil
		}
		elem, ok := paramNode.Node.(*pg_query.Node_IndexElem)
		if !ok || elem.IndexElem == nil || elem.IndexElem.Name == "" {
			return nil
		}
		col := findTableColumn(tbl, elem.IndexElem.Name)
		if col == nil {
			return fmt.Errorf(
				"column '%s' does not exist in table '%s.%s'",
				elem.IndexElem.Name, schemaName, tbl.Name,
			)
		}
		cols = append(cols, col)
	}
	if len(cols) == 0 {
		return nil
	}

	idxName := stmt.Idxname
	if idxName == "" {
		idxName = defaultConstraintName(tbl.Name, ast.ColumnNames(cols), "idx")
	}

	hasDuplicate := slices.ContainsFunc(
		tbl.UniqueConstraints,
		func(existing *ast.UniqueConstraint) bool {
			return existing.Name == idxName
		},
	)
	if hasDuplicate {
		if stmt.IfNotExists {
			return nil
		}
		return fmt.Errorf("index '%s' already exists", idxName)
	}

	tbl.UniqueConstraints = append(
		tbl.UniqueConstraints,
		&ast.UniqueConstraint{
			Name:    idxName,
			Columns: cols,
		},
	)
	return nil
}
