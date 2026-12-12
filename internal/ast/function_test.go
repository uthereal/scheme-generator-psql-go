package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestFunction_Formatting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		fn        ast.Function
		wantName  string
		wantSQL   string
		wantArgs  string
		wantSig   string
		wantVoid  bool
		wantNames []string
	}{
		{
			name: "void function with two integer params",
			fn: ast.Function{
				Schema: "gateway_global",
				Name:   "item_auction_prices_rollup_insert",
				Params: []ast.FunctionParam{
					{Name: "min_ago", PGType: "integer", GoType: "int32"},
					{Name: "granularity", PGType: "integer", GoType: "int32"},
				},
				ReturnKind:   ast.ReturnVoid,
				ReturnPGType: "void",
			},
			wantName: "CallGatewayGlobalItemAuctionPricesRollupInsert",
			wantSQL:  "`SELECT \"gateway_global\".\"item_auction_prices_rollup_insert\"($1::integer, $2::integer)`",
			wantArgs: ", minAgo, granularity",
			wantSig: "func CallGatewayGlobalItemAuctionPricesRollupInsert(\n" +
				"\tctx context.Context, db contract.DB, minAgo int32, granularity int32,\n" +
				") error {",
			wantVoid:  true,
			wantNames: []string{"minAgo", "granularity"},
		},
		{
			name: "short void function with zero params",
			fn: ast.Function{
				Schema:       "public",
				Name:         "ping",
				ReturnKind:   ast.ReturnVoid,
				ReturnPGType: "void",
			},
			wantName:  "CallPublicPing",
			wantSQL:   "`SELECT \"public\".\"ping\"()`",
			wantArgs:  "",
			wantSig:   "func CallPublicPing(ctx context.Context, db contract.DB) error {",
			wantVoid:  true,
			wantNames: []string{},
		},
		{
			name: "scalar function with unnamed and keyword params",
			fn: ast.Function{
				Schema: "public",
				Name:   "compute",
				Params: []ast.FunctionParam{
					{Name: "", PGType: "int4", GoType: "int32"},
					{Name: "type", PGType: "text", GoType: "string"},
					{Name: "ctx", PGType: "uuid", GoType: "[]uuid.UUID", IsArray: true},
				},
				ReturnKind:   ast.ReturnScalar,
				ReturnPGType: "bigint",
				ReturnGoType: "int64",
			},
			wantName: "CallPublicCompute",
			wantSQL:  "`SELECT \"public\".\"compute\"($1::integer, $2::text, $3::uuid[])`",
			wantArgs: ", arg1, typeParam, ctxParam",
			wantSig: "func CallPublicCompute(\n" +
				"\tctx context.Context, db contract.DB, arg1 int32, typeParam string,\n" +
				"\tctxParam []uuid.UUID,\n" +
				") (int64, error) {",
			wantVoid:  false,
			wantNames: []string{"arg1", "typeParam", "ctxParam"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.wantName, tt.fn.ToGoFuncName())
			assert.Equal(t, tt.wantSQL, tt.fn.SQLCall())
			assert.Equal(t, tt.wantArgs, tt.fn.FormatCallArgs())
			assert.Equal(t, tt.wantSig, tt.fn.FormatSignature())
			assert.Equal(t, tt.wantVoid, tt.fn.IsVoid())
			assert.Equal(t, tt.wantNames, tt.fn.GoParamNames())
		})
	}
}

func TestNormalizeAndMapPgType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		pgType   string
		isArray  bool
		wantNorm string
		wantGo   string
	}{
		{
			name:     "int4 normalizes to integer and int32",
			pgType:   "int4",
			wantNorm: "integer",
			wantGo:   "int32",
		},
		{
			name:     "int8 array normalizes to bigint and []int64",
			pgType:   "int8",
			isArray:  true,
			wantNorm: "bigint",
			wantGo:   "[]int64",
		},
		{
			name:     "uuid maps to uuid.UUID",
			pgType:   "uuid",
			wantNorm: "uuid",
			wantGo:   "uuid.UUID",
		},
		{
			name:     "unknown type falls back to string",
			pgType:   "citext",
			wantNorm: "citext",
			wantGo:   "string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.wantNorm, ast.NormalizePgType(tt.pgType))
			assert.Equal(
				t, tt.wantGo, ast.MapPgTypeToGoType(tt.pgType, tt.isArray),
			)
		})
	}
}
