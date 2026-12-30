package ast_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
)

func TestColumn_ToModelType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		col  ast.Column
		want string
	}{
		{
			name: "basic integer",
			col: ast.Column{
				Name: "id",
				Type: "integer",
			},
			want: "int32",
		},
		{
			name: "nullable uuid",
			col: ast.Column{
				Name:       "user_id",
				Type:       "uuid",
				IsNullable: true,
			},
			want: "*uuid.UUID",
		},
		{
			name: "array nullable text",
			col: ast.Column{
				Name:       "tags",
				Type:       "text",
				IsArray:    true,
				IsNullable: true,
			},
			want: "[]string",
		},
		{
			name: "custom enum without schema",
			col: ast.Column{
				Name:       "status",
				Type:       "status_enum",
				CustomType: ast.CustomEnum,
			},
			want: "StatusEnum",
		},
		{
			name: "custom enum with resolved schema enum",
			col: ast.Column{
				Name:       "status",
				Type:       "status_enum",
				CustomType: ast.CustomEnum,
				Enum: &ast.Enum{
					Name:   "status_enum",
					Schema: &ast.Schema{Name: "billing"},
				},
			},
			want: "BillingStatusEnum",
		},
		{
			name: "money maps to string",
			col: ast.Column{
				Name: "amount",
				Type: "money",
			},
			want: "string",
		},
		{
			name: "custom domain",
			col: ast.Column{
				Name:       "pos_int",
				Type:       "positive_int",
				CustomType: ast.CustomDomain,
			},
			want: "PositiveInt",
		},
		{
			name: "nullable custom domain",
			col: ast.Column{
				Name:       "pos_int",
				Type:       "positive_int",
				CustomType: ast.CustomDomain,
				IsNullable: true,
			},
			want: "*PositiveInt",
		},
		{
			name: "fallback unknown type",
			col: ast.Column{
				Name:       "extra",
				Type:       "custom_type_unknown",
				CustomType: ast.CustomNone,
			},
			want: "string",
		},
		{
			name: "fallback unknown type array nullable",
			col: ast.Column{
				Name:       "extras",
				Type:       "custom_type_unknown",
				CustomType: ast.CustomNone,
				IsArray:    true,
				IsNullable: true,
			},
			want: "[]string",
		},
		{
			name: "inet column",
			col: ast.Column{
				Name: "ip",
				Type: "inet",
			},
			want: "netip.Addr",
		},
		{
			name: "nullable inet column",
			col: ast.Column{
				Name:       "ip",
				Type:       "inet",
				IsNullable: true,
			},
			want: "*netip.Addr",
		},
		{
			name: "cidr column",
			col: ast.Column{
				Name: "net",
				Type: "cidr",
			},
			want: "netip.Prefix",
		},
		{
			name: "nullable cidr column",
			col: ast.Column{
				Name:       "net",
				Type:       "cidr",
				IsNullable: true,
			},
			want: "*netip.Prefix",
		},
		{
			name: "macaddr column",
			col: ast.Column{
				Name: "mac",
				Type: "macaddr",
			},
			want: "net.HardwareAddr",
		},
		{
			name: "nullable macaddr column (slice type, no pointer)",
			col: ast.Column{
				Name:       "mac",
				Type:       "macaddr",
				IsNullable: true,
			},
			want: "net.HardwareAddr",
		},
		{
			name: "pg_lsn column",
			col: ast.Column{
				Name: "lsn",
				Type: "pg_lsn",
			},
			want: "uint64",
		},
		{
			name: "nullable pg_lsn column",
			col: ast.Column{
				Name:       "lsn",
				Type:       "pg_lsn",
				IsNullable: true,
			},
			want: "*uint64",
		},
		{
			name: "varbit column",
			col: ast.Column{
				Name: "bits",
				Type: "varbit",
			},
			want: "pgtype.Bits",
		},
		{
			name: "nullable varbit column",
			col: ast.Column{
				Name:       "bits",
				Type:       "varbit",
				IsNullable: true,
			},
			want: "*pgtype.Bits",
		},
		{
			name: "interval column",
			col: ast.Column{
				Name: "duration",
				Type: "interval",
			},
			want: "pgtype.Interval",
		},
		{
			name: "nullable interval column",
			col: ast.Column{
				Name:       "duration",
				Type:       "interval",
				IsNullable: true,
			},
			want: "*pgtype.Interval",
		},
		{
			name: "nullable bytea column (slice type, no pointer)",
			col: ast.Column{
				Name:       "data",
				Type:       "bytea",
				IsNullable: true,
			},
			want: "[]byte",
		},
		{
			name: "nullable jsonb column (slice type, no pointer)",
			col: ast.Column{
				Name:       "raw_json",
				Type:       "jsonb",
				IsNullable: true,
			},
			want: "[]byte",
		},
		{
			name: "time maps to pgtype.Time",
			col:  ast.Column{Name: "opens_at", Type: "time"},
			want: "pgtype.Time",
		},
		{
			name: "serial2 maps to int16",
			col:  ast.Column{Name: "id", Type: "serial2"},
			want: "int16",
		},
		{
			name: "serial4 maps to int32",
			col:  ast.Column{Name: "id", Type: "serial4"},
			want: "int32",
		},
		{
			name: "serial8 maps to int64",
			col:  ast.Column{Name: "id", Type: "serial8"},
			want: "int64",
		},
		{
			name: "uppercase postgres type is normalized",
			col:  ast.Column{Name: "count", Type: "INTEGER"},
			want: "int32",
		},
		{
			name: "nullable custom enum",
			col: ast.Column{
				Name:       "status",
				Type:       "status",
				CustomType: ast.CustomEnum,
				Enum: &ast.Enum{
					Name:   "status",
					Schema: &ast.Schema{Name: "public"},
				},
				IsNullable: true,
			},
			want: "*PublicStatus",
		},
		{
			name: "array custom enum",
			col: ast.Column{
				Name:       "statuses",
				Type:       "status",
				CustomType: ast.CustomEnum,
				Enum: &ast.Enum{
					Name:   "status",
					Schema: &ast.Schema{Name: "public"},
				},
				IsArray: true,
			},
			want: "[]PublicStatus",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.col.ToModelType())
		})
	}
}

func TestColumn_ToQueryColumnType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		modelName string
		col       ast.Column
		want      string
	}{
		{
			name:      "uuid column",
			modelName: "User",
			col: ast.Column{
				Name: "id",
				Type: "uuid",
			},
			want: "column.UUIDColumn[*User]",
		},
		{
			name:      "nullable uuid column",
			modelName: "User",
			col: ast.Column{
				Name:       "parent_id",
				Type:       "uuid",
				IsNullable: true,
			},
			want: "column.NullableUUIDColumn[*User]",
		},
		{
			name:      "nullable numeric",
			modelName: "User",
			col: ast.Column{
				Name:       "age",
				Type:       "integer",
				IsNullable: true,
			},
			want: "column.NullableNumericColumn[*User, int32]",
		},
		{
			name:      "non-nullable numeric",
			modelName: "User",
			col: ast.Column{
				Name: "count",
				Type: "bigint",
			},
			want: "column.NumericColumn[*User, int64]",
		},
		{
			name:      "string column",
			modelName: "User",
			col: ast.Column{
				Name: "email",
				Type: "varchar",
			},
			want: "column.StringColumn[*User, string]",
		},
		{
			name:      "nullable string column",
			modelName: "User",
			col: ast.Column{
				Name:       "bio",
				Type:       "text",
				IsNullable: true,
			},
			want: "column.NullableStringColumn[*User, string]",
		},
		{
			name:      "timestamp column",
			modelName: "User",
			col: ast.Column{
				Name: "created_at",
				Type: "timestamptz",
			},
			want: "column.TimestampColumn[*User, time.Time]",
		},
		{
			name:      "array column",
			modelName: "User",
			col: ast.Column{
				Name:    "tags",
				Type:    "text",
				IsArray: true,
			},
			want: "column.ArrayColumn[*User, string]",
		},
		{
			name:      "nullable array column",
			modelName: "User",
			col: ast.Column{
				Name:       "tags",
				Type:       "text",
				IsArray:    true,
				IsNullable: true,
			},
			want: "column.NullableArrayColumn[*User, string]",
		},
		{
			name:      "json column",
			modelName: "User",
			col: ast.Column{
				Name: "metadata",
				Type: "jsonb",
			},
			want: "column.JSONColumn[*User, []byte]",
		},
		{
			name:      "nullable json column",
			modelName: "User",
			col: ast.Column{
				Name:       "preferences",
				Type:       "jsonb",
				IsNullable: true,
			},
			want: "column.NullableJSONColumn[*User, []byte]",
		},
		{
			name:      "bytea column",
			modelName: "User",
			col: ast.Column{
				Name: "data",
				Type: "bytea",
			},
			want: "column.ByteColumn[*User]",
		},
		{
			name:      "nullable bytea column",
			modelName: "User",
			col: ast.Column{
				Name:       "data",
				Type:       "bytea",
				IsNullable: true,
			},
			want: "column.NullableByteColumn[*User]",
		},
		{
			name:      "custom enum column",
			modelName: "User",
			col: ast.Column{
				Name:       "status",
				Type:       "user_status",
				CustomType: ast.CustomEnum,
			},
			want: "column.StringColumn[*User, UserStatus]",
		},
		{
			name:      "nullable custom enum column",
			modelName: "User",
			col: ast.Column{
				Name:       "status",
				Type:       "user_status",
				CustomType: ast.CustomEnum,
				IsNullable: true,
			},
			want: "column.NullableStringColumn[*User, UserStatus]",
		},
		{
			name:      "custom domain column",
			modelName: "User",
			col: ast.Column{
				Name:       "pos_int",
				Type:       "positive_int",
				CustomType: ast.CustomDomain,
			},
			want: "column.Column[*User, PositiveInt]",
		},
		{
			name:      "nullable custom domain column",
			modelName: "User",
			col: ast.Column{
				Name:       "pos_int",
				Type:       "positive_int",
				CustomType: ast.CustomDomain,
				IsNullable: true,
			},
			want: "column.NullableColumn[*User, PositiveInt]",
		},
		{
			name:      "inet column",
			modelName: "User",
			col: ast.Column{
				Name: "ip",
				Type: "inet",
			},
			want: "column.Column[*User, netip.Addr]",
		},
		{
			name:      "nullable inet column",
			modelName: "User",
			col: ast.Column{
				Name:       "ip",
				Type:       "inet",
				IsNullable: true,
			},
			want: "column.NullableColumn[*User, netip.Addr]",
		},
		{
			name:      "cidr column",
			modelName: "User",
			col: ast.Column{
				Name: "net",
				Type: "cidr",
			},
			want: "column.Column[*User, netip.Prefix]",
		},
		{
			name:      "nullable cidr column",
			modelName: "User",
			col: ast.Column{
				Name:       "net",
				Type:       "cidr",
				IsNullable: true,
			},
			want: "column.NullableColumn[*User, netip.Prefix]",
		},
		{
			name:      "macaddr column",
			modelName: "User",
			col: ast.Column{
				Name: "mac",
				Type: "macaddr",
			},
			want: "column.Column[*User, net.HardwareAddr]",
		},
		{
			name:      "nullable macaddr column",
			modelName: "User",
			col: ast.Column{
				Name:       "mac",
				Type:       "macaddr",
				IsNullable: true,
			},
			want: "column.NullableColumn[*User, net.HardwareAddr]",
		},
		{
			name:      "pg_lsn column",
			modelName: "User",
			col: ast.Column{
				Name: "lsn",
				Type: "pg_lsn",
			},
			want: "column.Column[*User, uint64]",
		},
		{
			name:      "nullable pg_lsn column",
			modelName: "User",
			col: ast.Column{
				Name:       "lsn",
				Type:       "pg_lsn",
				IsNullable: true,
			},
			want: "column.NullableColumn[*User, uint64]",
		},
		{
			name:      "varbit column",
			modelName: "User",
			col: ast.Column{
				Name: "bits",
				Type: "varbit",
			},
			want: "column.Column[*User, pgtype.Bits]",
		},
		{
			name:      "nullable varbit column",
			modelName: "User",
			col: ast.Column{
				Name:       "bits",
				Type:       "varbit",
				IsNullable: true,
			},
			want: "column.NullableColumn[*User, pgtype.Bits]",
		},
		{
			name:      "interval column",
			modelName: "User",
			col: ast.Column{
				Name: "duration",
				Type: "interval",
			},
			want: "column.IntervalColumn[*User, pgtype.Interval]",
		},
		{
			name:      "nullable interval column",
			modelName: "User",
			col: ast.Column{
				Name:       "duration",
				Type:       "interval",
				IsNullable: true,
			},
			want: "column.NullableIntervalColumn[*User, pgtype.Interval]",
		},
		{
			name:      "long custom enum wraps type parameters",
			modelName: "NexusFranchiseInquiry",
			col: ast.Column{
				Name:       "status",
				Type:       "franchise_inquiry_status",
				CustomType: ast.CustomEnum,
				Enum: &ast.Enum{
					Name:   "franchise_inquiry_status",
					Schema: &ast.Schema{Name: "nexus"},
				},
			},
			want: "column.StringColumn[\n\t\t\t\t*NexusFranchiseInquiry,\n\t\t\t\tNexusFranchiseInquiryStatus,\n\t\t\t]",
		},
		{
			name:      "time maps to Column with pgtype.Time",
			modelName: "Shop",
			col:       ast.Column{Name: "opens_at", Type: "time"},
			want:      "column.Column[*Shop, pgtype.Time]",
		},
		{
			name:      "nullable timestamp maps to NullableColumn",
			modelName: "Post",
			col: ast.Column{
				Name:       "published_at",
				Type:       "timestamptz",
				IsNullable: true,
			},
			want: "column.NullableColumn[*Post, time.Time]",
		},
		{
			name:      "numeric maps to DecimalColumn",
			modelName: "Item",
			col:       ast.Column{Name: "price", Type: "numeric"},
			want:      "column.DecimalColumn[*Item, pgtype.Numeric]",
		},
		{
			name:      "nullable numeric maps to NullableColumn",
			modelName: "Item",
			col: ast.Column{
				Name:       "price",
				Type:       "numeric",
				IsNullable: true,
			},
			want: "column.NullableColumn[*Item, pgtype.Numeric]",
		},
		{
			name:      "point maps to GeoColumn",
			modelName: "Place",
			col:       ast.Column{Name: "loc", Type: "point"},
			want:      "column.GeoColumn[*Place, pgtype.Point]",
		},
		{
			name:      "nullable point maps to NullableGeoColumn",
			modelName: "Place",
			col: ast.Column{
				Name:       "loc",
				Type:       "point",
				IsNullable: true,
			},
			want: "column.NullableGeoColumn[*Place, pgtype.Point]",
		},
		{
			name:      "money maps to StringColumn",
			modelName: "Order",
			col:       ast.Column{Name: "total", Type: "money"},
			want:      "column.StringColumn[*Order, string]",
		},
		{
			name:      "unknown type falls back to Column",
			modelName: "Doc",
			col:       ast.Column{Name: "body", Type: "tsvector"},
			want:      "column.Column[*Doc, string]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.col.ToQueryColumnType(tt.modelName))
		})
	}
}

func TestColumn_ToGoPascalName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		col  ast.Column
		want string
	}{
		{
			name: "snake case name",
			col: ast.Column{
				Name: "user_id",
			},
			want: "UserID",
		},
		{
			name: "name with multiple and empty segments",
			col: ast.Column{
				Name: "__user__id__",
			},
			want: "UserID",
		},
		{
			name: "single word",
			col: ast.Column{
				Name: "name",
			},
			want: "Name",
		},
		{
			name: "empty string",
			col: ast.Column{
				Name: "",
			},
			want: "",
		},
		{
			name: "unicode accented string",
			col: ast.Column{
				Name: "über_größe",
			},
			want: "ÜberGröße",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.col.ToGoPascalName())
		})
	}
}

func TestColumnNames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		cols []*ast.Column
		want []string
	}{
		{
			name: "multiple columns",
			cols: []*ast.Column{
				{Name: "id"},
				{Name: "name"},
			},
			want: []string{"id", "name"},
		},
		{
			name: "empty slice",
			cols: []*ast.Column{},
			want: []string{},
		},
		{
			name: "nil slice",
			cols: nil,
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, ast.ColumnNames(tt.cols))
		})
	}
}
