// Package parser parses PostgreSQL DDL statements into an intermediate AST of
// schemas, tables, columns, enums, constraints, and inferred relationships.
package parser

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/pganalyze/pg_query_go/v6"
	wasilibs "github.com/wasilibs/go-pgquery"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// defaultSchemaName defines default schema name used when none is specified.
const defaultSchemaName = "public"

// NewPostgresAccumulator initializes a new PostgresAccumulator.
func NewPostgresAccumulator() *PostgresAccumulator {
	p := &PostgresAccumulator{
		mapSchemaNameToSchema: make(map[string]*ast.Schema),
	}
	p.mapSchemaNameToSchema[defaultSchemaName] = &ast.Schema{
		Name:   defaultSchemaName,
		Enums:  make(map[string]*ast.Enum),
		Tables: make(map[string]*ast.Table),
	}
	return p
}

// ParseDDL parses PostgreSQL DDL into the PostgresAccumulator and builds
// sorted schemas and cross-table relations.
func (p *PostgresAccumulator) ParseDDL(ddl string) error {
	res, err := wasilibs.Parse(ddl)
	if err != nil {
		return fmt.Errorf("failed to parse DDL -> %w", err)
	}

	flatNodes := flattenStatements(res.Stmts)
	for _, node := range flatNodes {
		if node == nil {
			continue
		}

		err = p.processStatement(node)
		if err != nil {
			return err
		}
	}

	p.buildRelations()

	p.Schemas = slices.SortedFunc(
		maps.Values(p.mapSchemaNameToSchema),
		func(a *ast.Schema, b *ast.Schema) int {
			return cmp.Compare(a.Name, b.Name)
		},
	)
	p.resolveCustomTypes()
	return nil
}

// processStatement routes a PostgreSQL AST node to its dedicated receiver.
func (p *PostgresAccumulator) processStatement(node *pg_query.Node) error {
	var err error

	switch n := node.Node.(type) {
	case *pg_query.Node_CreateSchemaStmt:
		err = p.createSchema(n)

	case *pg_query.Node_CreateStmt:
		err = p.createTable(n)

	case *pg_query.Node_CreateEnumStmt:
		err = p.createEnum(n)

	case *pg_query.Node_CreateFunctionStmt:
		err = p.createFunction(n)

	case *pg_query.Node_IndexStmt:
		err = p.createIndex(n)

	case *pg_query.Node_RenameStmt:
		switch n.RenameStmt.RenameType {
		case pg_query.ObjectType_OBJECT_SCHEMA:
			err = p.renameSchema(n)
		case pg_query.ObjectType_OBJECT_TABLE:
			err = p.renameTable(n)
		case pg_query.ObjectType_OBJECT_COLUMN:
			err = p.renameColumn(n)
		case pg_query.ObjectType_OBJECT_TYPE:
			err = p.renameType(n)
		case pg_query.ObjectType_OBJECT_INDEX:
			err = p.renameIndex(n)
		case pg_query.ObjectType_OBJECT_TABCONSTRAINT:
			err = p.renameConstraint(n)
		}

	case *pg_query.Node_DropStmt:
		switch n.DropStmt.RemoveType {
		case pg_query.ObjectType_OBJECT_SCHEMA:
			err = p.dropSchema(n)
		case pg_query.ObjectType_OBJECT_TABLE:
			err = p.dropTable(n)
		case pg_query.ObjectType_OBJECT_TYPE:
			err = p.dropEnum(n)
		case pg_query.ObjectType_OBJECT_CAST:
			err = p.dropCast(n)
		case pg_query.ObjectType_OBJECT_INDEX:
			err = p.dropIndex(n)
		case pg_query.ObjectType_OBJECT_FUNCTION:
			err = p.dropFunction(n)
		}

	case *pg_query.Node_AlterTableStmt:
		stmt := n.AlterTableStmt
		if stmt.Objtype != pg_query.ObjectType_OBJECT_TABLE &&
			stmt.Objtype != pg_query.ObjectType_OBJECT_TYPE_UNDEFINED {
			return nil
		}
		if stmt.Relation == nil {
			return errors.New("missing relation in alter table")
		}

		schemaName := cmp.Or(stmt.Relation.Schemaname, defaultSchemaName)
		tableName := stmt.Relation.Relname
		tbl, err := p.getTable(schemaName, tableName)
		if err != nil {
			if stmt.MissingOk {
				return nil
			}
			return err
		}

		for _, cmdNode := range stmt.Cmds {
			if cmdNode == nil {
				continue
			}

			cmd, ok := cmdNode.Node.(*pg_query.Node_AlterTableCmd)
			if !ok || cmd.AlterTableCmd == nil {
				return errors.New("expected alter table command node")
			}

			atCmd := cmd.AlterTableCmd

			switch atCmd.Subtype {
			case pg_query.AlterTableType_AT_AddColumn:
				err = p.alterTableAddColumn(atCmd, tbl)

			case pg_query.AlterTableType_AT_DropColumn:
				err = p.alterTableDropColumn(atCmd, tbl)

			case pg_query.AlterTableType_AT_ColumnDefault:
				err = p.alterTableColumnDefault(atCmd, tbl)

			case pg_query.AlterTableType_AT_DropNotNull:
				err = p.alterTableColumnNullability(atCmd.Name, true, tbl)

			case pg_query.AlterTableType_AT_SetNotNull:
				err = p.alterTableColumnNullability(atCmd.Name, false, tbl)

			case pg_query.AlterTableType_AT_AlterColumnType:
				err = p.alterTableColumnType(atCmd, tbl)

			case pg_query.AlterTableType_AT_AddConstraint:
				err = p.alterTableAddConstraint(atCmd, tbl)

			case pg_query.AlterTableType_AT_DropConstraint:
				err = p.alterTableDropConstraint(atCmd, tbl)
			}

			if err != nil {
				return err
			}
		}

	case *pg_query.Node_AlterEnumStmt:
		err = p.alterEnum(n)

	case *pg_query.Node_AlterObjectSchemaStmt:
		err = p.alterObjectSchema(n)

	default:
		// Unknown or unhandled statement node type.
	}

	return err
}

// getSchema retrieves an existing schema or returns an error.
func (p *PostgresAccumulator) getSchema(
	schemaName string,
) (*ast.Schema, error) {
	schemaName = cmp.Or(schemaName, defaultSchemaName)

	sc, exists := p.mapSchemaNameToSchema[schemaName]
	if !exists {
		return nil, fmt.Errorf("schema '%s' does not exist", schemaName)
	}

	return sc, nil
}

// getTable retrieves an existing table from specified schema or returns error.
func (p *PostgresAccumulator) getTable(
	schemaName string, tableName string,
) (*ast.Table, error) {
	sc, err := p.getSchema(schemaName)
	if err != nil {
		return nil, err
	}

	tbl, exists := sc.Tables[tableName]
	if !exists {
		return nil, fmt.Errorf(
			"table '%s.%s' does not exist", sc.Name, tableName,
		)
	}

	return tbl, nil
}

// resolveCustomTypes iterates over all schema table columns and links columns
// whose type matches a registered enum to its ast.Enum definition.
func (p *PostgresAccumulator) resolveCustomTypes() {
	for _, sc := range p.Schemas {
		for _, tbl := range sc.Tables {
			for _, col := range tbl.Columns {
				if col.CustomType == ast.CustomEnum {
					col.CustomType = ast.CustomNone
					col.Enum = nil
				}
				if col.CustomType != ast.CustomNone {
					continue
				}

				enum := p.lookupEnum(col.TypeSchema, col.Type, sc.Name)
				if enum != nil {
					col.CustomType = ast.CustomEnum
					col.Enum = enum
				}
			}
		}

		for i := range sc.Functions {
			fn := &sc.Functions[i]
			for j := range fn.Params {
				param := &fn.Params[j]
				enum := p.lookupEnum(param.TypeSchema, param.PGType, sc.Name)
				if enum != nil {
					goType := enum.ToGoPascalName()
					if param.IsArray {
						goType = "[]" + goType
					}
					param.GoType = goType
				}
			}
			if fn.ReturnKind == ast.ReturnScalar {
				enum := p.lookupEnum(
					fn.ReturnTypeSchema, fn.ReturnPGType, sc.Name,
				)
				if enum != nil {
					goType := enum.ToGoPascalName()
					if fn.ReturnArray {
						goType = "[]" + goType
					}
					fn.ReturnGoType = goType
				}
			}
		}
	}
}

// lookupEnum resolves an enum by explicit schema (when provided), the table's
// schema, or the public schema.
func (p *PostgresAccumulator) lookupEnum(
	typeSchema string, typeName string, tableSchema string,
) *ast.Enum {
	if typeSchema != "" {
		sc, exists := p.mapSchemaNameToSchema[typeSchema]
		if !exists {
			return nil
		}
		enum, ok := sc.Enums[typeName]
		if !ok {
			return nil
		}
		return enum
	}

	sc, exists := p.mapSchemaNameToSchema[tableSchema]
	if exists {
		enum, ok := sc.Enums[typeName]
		if ok {
			return enum
		}
	}

	pubSc, existsPub := p.mapSchemaNameToSchema[defaultSchemaName]
	if existsPub {
		enum, okPub := pubSc.Enums[typeName]
		if okPub {
			return enum
		}
	}

	return nil
}

// flattenStatements unwraps nested schema statements, multi-command alter
// statements, and multi-object drop statements into a flat sequence.
func flattenStatements(stmts []*pg_query.RawStmt) []*pg_query.Node {
	flat := make([]*pg_query.Node, 0, len(stmts))

	for _, raw := range stmts {
		if raw == nil || raw.Stmt == nil {
			continue
		}

		flat = append(flat, flattenNode(raw.Stmt)...)
	}

	return flat
}

// flattenNode unrolls composite AST nodes (such as schemas, alter table
// commands, and multi-target drops) into individual statement nodes.
func flattenNode(node *pg_query.Node) []*pg_query.Node {
	switch n := node.Node.(type) {
	case *pg_query.Node_CreateSchemaStmt:
		if n.CreateSchemaStmt == nil {
			return nil
		}
		schemaName := n.CreateSchemaStmt.Schemaname
		if schemaName == "" && n.CreateSchemaStmt.Authrole != nil {
			schemaName = n.CreateSchemaStmt.Authrole.Rolename
		}
		flat := make([]*pg_query.Node, 0, 1+len(n.CreateSchemaStmt.SchemaElts))
		flat = append(flat, node)

		for _, elt := range n.CreateSchemaStmt.SchemaElts {
			if elt == nil {
				continue
			}
			propagateSchemaContext(elt, schemaName)
			flat = append(flat, flattenNode(elt)...)
		}
		return flat

	case *pg_query.Node_AlterTableStmt:
		stmt := n.AlterTableStmt
		if stmt == nil {
			return nil
		}
		flat := make([]*pg_query.Node, 0, len(stmt.Cmds))
		for _, cmd := range stmt.Cmds {
			if cmd == nil {
				continue
			}
			flat = append(flat, &pg_query.Node{
				Node: &pg_query.Node_AlterTableStmt{
					AlterTableStmt: &pg_query.AlterTableStmt{
						Relation:  stmt.Relation,
						Objtype:   stmt.Objtype,
						MissingOk: stmt.MissingOk,
						Cmds:      []*pg_query.Node{cmd},
					},
				},
			})
		}
		return flat

	case *pg_query.Node_DropStmt:
		stmt := n.DropStmt
		if stmt == nil {
			return nil
		}
		flat := make([]*pg_query.Node, 0, len(stmt.Objects))
		for _, obj := range stmt.Objects {
			if obj == nil {
				continue
			}
			flat = append(flat, &pg_query.Node{
				Node: &pg_query.Node_DropStmt{
					DropStmt: &pg_query.DropStmt{
						RemoveType: stmt.RemoveType,
						MissingOk:  stmt.MissingOk,
						Objects:    []*pg_query.Node{obj},
					},
				},
			})
		}
		return flat

	default:
		return []*pg_query.Node{node}
	}
}

// propagateSchemaContext assigns parent schema name to child statement nodes
// if the child statement does not explicitly define one.
func propagateSchemaContext(node *pg_query.Node, schemaName string) {
	if schemaName == "" {
		return
	}

	switch n := node.Node.(type) {
	case *pg_query.Node_CreateStmt:
		if n.CreateStmt != nil && n.CreateStmt.Relation != nil &&
			n.CreateStmt.Relation.Schemaname == "" {
			n.CreateStmt.Relation.Schemaname = schemaName
		}
	case *pg_query.Node_IndexStmt:
		if n.IndexStmt != nil && n.IndexStmt.Relation != nil &&
			n.IndexStmt.Relation.Schemaname == "" {
			n.IndexStmt.Relation.Schemaname = schemaName
		}
	case *pg_query.Node_CreateEnumStmt:
		if n.CreateEnumStmt != nil && len(n.CreateEnumStmt.TypeName) == 1 {
			origName := n.CreateEnumStmt.TypeName[0]
			n.CreateEnumStmt.TypeName = []*pg_query.Node{
				{
					Node: &pg_query.Node_String_{
						String_: &pg_query.String{
							Sval: schemaName,
						},
					},
				},
				origName,
			}
		}
	case *pg_query.Node_CreateFunctionStmt:
		if n.CreateFunctionStmt != nil &&
			len(n.CreateFunctionStmt.Funcname) == 1 {
			origName := n.CreateFunctionStmt.Funcname[0]
			n.CreateFunctionStmt.Funcname = []*pg_query.Node{
				{
					Node: &pg_query.Node_String_{
						String_: &pg_query.String{
							Sval: schemaName,
						},
					},
				},
				origName,
			}
		}
	}
}
