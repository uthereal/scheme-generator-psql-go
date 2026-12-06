package parser_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
	"github.com/uthereal/scheme-generator-psql-go/internal/parser"
)

// findSchema returns the schema with the given name from state, failing the
// test if it is not present.
func findSchema(
	t *testing.T, state *parser.PostgresAccumulator, name string,
) *ast.Schema {
	t.Helper()
	for _, sc := range state.Schemas {
		if sc.Name == name {
			return sc
		}
	}
	require.FailNowf(t, "schema not found", "schema %q not found", name)
	return nil
}

// mustParseDDL parses ddl into a fresh PostgresAccumulator and fails the test
// on any error.
func mustParseDDL(t *testing.T, ddl string) *parser.PostgresAccumulator {
	t.Helper()
	state := parser.NewPostgresAccumulator()
	err := state.ParseDDL(ddl)
	require.NoError(t, err)
	return state
}
