package parser_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
	"github.com/uthereal/scheme-generator-psql-go/internal/parser"
)

func TestParseDDL_Functions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		ddl    string
		verify func(t *testing.T, state *parser.PostgresAccumulator)
	}{
		{
			name: "create void function with schema and parameters",
			ddl: `
			CREATE SCHEMA gateway_global;
			CREATE OR REPLACE FUNCTION gateway_global.item_auction_prices_rollup_insert(
				min_ago INTEGER,
				granularity INTEGER DEFAULT 5
			) RETURNS VOID AS $$
			BEGIN
				NULL;
			END;
			$$ LANGUAGE plpgsql;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				require.Len(t, state.Schemas, 2)
				gw := state.Schemas[0]
				assert.Equal(t, "gateway_global", gw.Name)
				require.Len(t, gw.Functions, 1)

				fn := gw.Functions[0]
				assert.Equal(t, "gateway_global", fn.Schema)
				assert.Equal(t, "item_auction_prices_rollup_insert", fn.Name)
				assert.Equal(t, ast.ReturnVoid, fn.ReturnKind)
				assert.Equal(t, "void", fn.ReturnPGType)
				require.Len(t, fn.Params, 2)
				assert.Equal(t, ast.FunctionParam{
					Name:       "min_ago",
					PGType:     "integer",
					GoType:     "int32",
					HasDefault: false,
				}, fn.Params[0])
				assert.Equal(t, ast.FunctionParam{
					Name:       "granularity",
					PGType:     "integer",
					GoType:     "int32",
					HasDefault: true,
				}, fn.Params[1])
			},
		},
		{
			name: "create scalar function returning bigint",
			ddl: `
			CREATE FUNCTION add_numbers(a INTEGER, b INTEGER)
			RETURNS BIGINT AS $$
				SELECT (a + b)::BIGINT;
			$$ LANGUAGE sql;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				require.Len(t, state.Schemas, 1)
				pub := state.Schemas[0]
				require.Len(t, pub.Functions, 1)

				fn := pub.Functions[0]
				assert.Equal(t, "public", fn.Schema)
				assert.Equal(t, "add_numbers", fn.Name)
				assert.Equal(t, ast.ReturnScalar, fn.ReturnKind)
				assert.Equal(t, "bigint", fn.ReturnPGType)
				assert.Equal(t, "int64", fn.ReturnGoType)
				require.Len(t, fn.Params, 2)
				assert.Equal(t, "a", fn.Params[0].Name)
				assert.Equal(t, "int32", fn.Params[0].GoType)
				assert.Equal(t, "b", fn.Params[1].Name)
				assert.Equal(t, "int32", fn.Params[1].GoType)
			},
		},
		{
			name: "create or replace overwrites existing function",
			ddl: `
			CREATE FUNCTION calc(a INTEGER) RETURNS INTEGER AS $$
				SELECT a;
			$$ LANGUAGE sql;
			CREATE OR REPLACE FUNCTION calc(a BIGINT, b TEXT) RETURNS TEXT AS $$
				SELECT b;
			$$ LANGUAGE sql;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := state.Schemas[0]
				require.Len(t, pub.Functions, 1)

				fn := pub.Functions[0]
				assert.Equal(t, "calc", fn.Name)
				assert.Equal(t, "text", fn.ReturnPGType)
				assert.Equal(t, "string", fn.ReturnGoType)
				require.Len(t, fn.Params, 2)
				assert.Equal(t, "int64", fn.Params[0].GoType)
				assert.Equal(t, "string", fn.Params[1].GoType)
			},
		},
		{
			name: "drop function removes function from IR",
			ddl: `
			CREATE FUNCTION keep_me() RETURNS VOID AS $$
			BEGIN NULL; END;
			$$ LANGUAGE plpgsql;
			CREATE FUNCTION drop_me(x INTEGER) RETURNS INTEGER AS $$
				SELECT x;
			$$ LANGUAGE sql;
			DROP FUNCTION drop_me(INTEGER);
			DROP FUNCTION IF EXISTS missing_fn();
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := state.Schemas[0]
				require.Len(t, pub.Functions, 1)
				assert.Equal(t, "keep_me", pub.Functions[0].Name)
			},
		},
		{
			name: "returns trigger and event_trigger are skipped silently",
			ddl: `
			CREATE FUNCTION touch_updated_at() RETURNS TRIGGER AS $$
			BEGIN
				NEW.updated_at = NOW();
				RETURN NEW;
			END;
			$$ LANGUAGE plpgsql;
			CREATE FUNCTION audit_ddl() RETURNS EVENT_TRIGGER AS $$
			BEGIN
				NULL;
			END;
			$$ LANGUAGE plpgsql;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := state.Schemas[0]
				assert.Empty(t, pub.Functions)
			},
		},
		{
			name: "enum parameter and return type resolve to Go enum type",
			ddl: `
			CREATE TYPE job_status AS ENUM ('pending', 'done');
			CREATE FUNCTION next_status(cur job_status) RETURNS job_status AS $$
				SELECT cur;
			$$ LANGUAGE sql;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := state.Schemas[0]
				require.Len(t, pub.Functions, 1)
				fn := pub.Functions[0]
				assert.Equal(t, "PublicJobStatus", fn.ReturnGoType)
				require.Len(t, fn.Params, 1)
				assert.Equal(t, "PublicJobStatus", fn.Params[0].GoType)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(tt.ddl)
			require.NoError(t, err)
			tt.verify(t, state)
		})
	}

	errTests := []struct {
		name        string
		ddl         string
		errContains string
	}{
		{
			name: "returns setof fails with clear error",
			ddl: `
			CREATE FUNCTION list_ids() RETURNS SETOF INTEGER AS $$
				SELECT 1;
			$$ LANGUAGE sql;
			`,
			errContains: "returns SETOF which is not supported",
		},
		{
			name: "returns table fails with clear error",
			ddl: `
			CREATE FUNCTION list_pairs()
			RETURNS TABLE (id INTEGER, label TEXT) AS $$
				SELECT 1, 'a';
			$$ LANGUAGE sql;
			`,
			errContains: "returns TABLE which is not supported",
		},
		{
			name: "duplicate create function without replace fails",
			ddl: `
			CREATE FUNCTION dup() RETURNS VOID AS $$
			BEGIN NULL; END;
			$$ LANGUAGE plpgsql;
			CREATE FUNCTION dup() RETURNS VOID AS $$
			BEGIN NULL; END;
			$$ LANGUAGE plpgsql;
			`,
			errContains: "already exists",
		},
		{
			name:        "drop nonexistent function without if exists fails",
			ddl:         `DROP FUNCTION no_such_fn(INTEGER);`,
			errContains: "does not exist",
		},
		{
			name: "create function in nonexistent schema fails",
			ddl: `
			CREATE FUNCTION ghost.ping() RETURNS VOID AS $$
			BEGIN NULL; END;
			$$ LANGUAGE plpgsql;
			`,
			errContains: "schema 'ghost' does not exist",
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(tt.ddl)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}
