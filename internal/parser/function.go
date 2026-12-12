package parser

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/pganalyze/pg_query_go/v6"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// createFunction parses and registers a PostgreSQL stored function in the
// target schema, skipping trigger functions and procedures.
func (p *PostgresAccumulator) createFunction(
	n *pg_query.Node_CreateFunctionStmt,
) error {
	stmt := n.CreateFunctionStmt
	if stmt == nil || stmt.IsProcedure {
		return nil
	}

	if len(stmt.Funcname) == 0 {
		return errors.New("missing function name in create function")
	}

	scName, funcName := extractSchemaAndName(stmt.Funcname)
	if funcName == "" {
		return errors.New("missing function name in create function")
	}

	schema, err := p.getSchema(scName)
	if err != nil {
		return err
	}

	var params []ast.FunctionParam
	for _, paramNode := range stmt.Parameters {
		if paramNode == nil {
			continue
		}
		fpNode, ok := paramNode.Node.(*pg_query.Node_FunctionParameter)
		if !ok || fpNode.FunctionParameter == nil {
			continue
		}
		fp := fpNode.FunctionParameter
		if fp.Mode == pg_query.FunctionParameterMode_FUNC_PARAM_TABLE {
			return fmt.Errorf(
				"function '%s.%s' returns TABLE which is not supported",
				scName, funcName,
			)
		}
		if fp.Mode == pg_query.FunctionParameterMode_FUNC_PARAM_OUT {
			continue
		}

		var pTypeSchema string
		var pTypeName string
		var isArray bool
		if fp.ArgType != nil {
			pTypeSchema, pTypeName = extractTypeSchemaAndName(fp.ArgType)
			isArray = len(fp.ArgType.ArrayBounds) > 0
		}

		params = append(params, ast.FunctionParam{
			Name:       fp.Name,
			PGType:     ast.NormalizePgType(pTypeName),
			TypeSchema: pTypeSchema,
			GoType:     ast.MapPgTypeToGoType(pTypeName, isArray),
			IsArray:    isArray,
			HasDefault: fp.Defexpr != nil,
		})
	}

	if stmt.ReturnType == nil {
		return fmt.Errorf(
			"function '%s.%s' is missing a return type", scName, funcName,
		)
	}
	if stmt.ReturnType.Setof {
		return fmt.Errorf(
			"function '%s.%s' returns SETOF which is not supported",
			scName, funcName,
		)
	}

	retTypeSchema, retTypeName := extractTypeSchemaAndName(stmt.ReturnType)
	lowerRetType := strings.ToLower(retTypeName)
	if lowerRetType == "trigger" || lowerRetType == "event_trigger" {
		return nil
	}

	fn := ast.Function{
		Schema: schema.Name,
		Name:   funcName,
		Params: params,
	}

	if lowerRetType == "void" {
		fn.ReturnKind = ast.ReturnVoid
		fn.ReturnPGType = "void"
	} else {
		retIsArray := len(stmt.ReturnType.ArrayBounds) > 0
		fn.ReturnKind = ast.ReturnScalar
		fn.ReturnPGType = ast.NormalizePgType(retTypeName)
		fn.ReturnTypeSchema = retTypeSchema
		fn.ReturnArray = retIsArray
		fn.ReturnGoType = ast.MapPgTypeToGoType(retTypeName, retIsArray)
	}

	idx := slices.IndexFunc(schema.Functions, func(existing ast.Function) bool {
		return existing.Name == funcName
	})
	if idx >= 0 {
		if !stmt.Replace {
			return fmt.Errorf(
				"function '%s.%s' already exists", scName, funcName,
			)
		}
		schema.Functions[idx] = fn
		return nil
	}

	schema.Functions = append(schema.Functions, fn)
	return nil
}

// dropFunction removes a stored function from its schema.
func (p *PostgresAccumulator) dropFunction(
	stmt *pg_query.Node_DropStmt,
) error {
	for _, objNode := range stmt.DropStmt.Objects {
		if objNode == nil {
			continue
		}

		var scName string
		var funcName string
		owaNode, ok := objNode.Node.(*pg_query.Node_ObjectWithArgs)
		if ok && owaNode.ObjectWithArgs != nil {
			scName, funcName = extractSchemaAndName(
				owaNode.ObjectWithArgs.Objname,
			)
		} else {
			scName, funcName = splitSchemaAndName(
				pgQueryObjectToStrings(objNode),
			)
		}
		if funcName == "" {
			continue
		}

		schema, exists := p.mapSchemaNameToSchema[scName]
		if !exists {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf(
				"function '%s.%s' does not exist", scName, funcName,
			)
		}

		idx := slices.IndexFunc(
			schema.Functions,
			func(existing ast.Function) bool {
				return existing.Name == funcName
			},
		)
		if idx < 0 {
			if stmt.DropStmt.MissingOk {
				continue
			}
			return fmt.Errorf(
				"function '%s.%s' does not exist", scName, funcName,
			)
		}

		schema.Functions = slices.Delete(schema.Functions, idx, idx+1)
	}

	return nil
}
