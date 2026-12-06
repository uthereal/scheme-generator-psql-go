package parser

import (
	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

// PostgresAccumulator holds the parsed intermediate state for all schemas.
type PostgresAccumulator struct {
	Schemas               []*ast.Schema
	mapSchemaNameToSchema map[string]*ast.Schema
}
