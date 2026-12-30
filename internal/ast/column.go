package ast

import (
	"fmt"
	"strings"

	"github.com/ettle/strcase"
)

// ColumnCustomType represents custom PostgreSQL types such as enums and
// domains. It is used by Column.CustomType to indicate the presence of a custom
// type.
type ColumnCustomType int

// Column represents intermediate column metadata.
type Column struct {
	Name       string
	Type       string
	TypeSchema string
	CustomType ColumnCustomType
	Enum       *Enum
	IsNullable bool
	IsArray    bool
	Default    *string
}

// queryColumnFunc formats the query column type expression for a column.
type queryColumnFunc func(
	modelName string, col *Column, modelType string,
) string

// columnTypeDefinition defines the model type and the query column formatter
// for a PostgreSQL data type.
type columnTypeDefinition struct {
	ModelType       string
	QueryColumnFunc queryColumnFunc
}

// customTypeDefinition defines model type generation and query column
// formatting for user-defined PostgreSQL custom types.
type customTypeDefinition struct {
	ModelTypeFunc   func(col *Column) string
	QueryColumnFunc queryColumnFunc
}

// CustomNone indicates a standard built-in column type.
const CustomNone ColumnCustomType = 0

// CustomEnum indicates a user-defined PostgreSQL enum type.
const CustomEnum ColumnCustomType = 1

// CustomDomain indicates a user-defined PostgreSQL domain type.
const CustomDomain ColumnCustomType = 2

// pgTypeToModelTypeFallback is the fallback Go type when no mapping is found.
const pgTypeToModelTypeFallback = "string"

// maxInlineColumnLen is the maximum length of a single-line column type
// expression before wrapping type arguments across lines.
const maxInlineColumnLen = 60

// schemaFieldOverhead is the column width of 3 tabs (12), ": " (2), and "{" (1)
// around a column field initialization in generated schema.go files.
const schemaFieldOverhead = 15

// mapCustomTypeToDef maps ColumnCustomType identifiers to their definitions.
var mapCustomTypeToDef = map[ColumnCustomType]customTypeDefinition{
	CustomEnum: {
		ModelTypeFunc: func(col *Column) string {
			if col.Enum != nil {
				return col.Enum.ToGoPascalName()
			}
			return strcase.ToGoPascal(col.Type)
		},
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	CustomDomain: {
		ModelTypeFunc: func(col *Column) string {
			return strcase.ToGoPascal(col.Type)
		},
		QueryColumnFunc: formatTypedColumn("Column"),
	},
}

// mapPgTypeToColumnTypeDefinition maps PostgreSQL type names to their
// columnTypeDefinition.
var mapPgTypeToColumnTypeDefinition = map[string]columnTypeDefinition{
	// UUID
	"uuid": {
		ModelType:       "uuid.UUID",
		QueryColumnFunc: formatSingleParamColumn("UUIDColumn"),
	},

	// Numeric
	"bigint": {
		ModelType:       "int64",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"bigserial": {
		ModelType:       "int64",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"double precision": {
		ModelType:       "float64",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"float4": {
		ModelType:       "float32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"float8": {
		ModelType:       "float64",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"int": {
		ModelType:       "int32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"int2": {
		ModelType:       "int16",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"int4": {
		ModelType:       "int32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"int8": {
		ModelType:       "int64",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"integer": {
		ModelType:       "int32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"real": {
		ModelType:       "float32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"serial": {
		ModelType:       "int32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"serial2": {
		ModelType:       "int16",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"serial4": {
		ModelType:       "int32",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"serial8": {
		ModelType:       "int64",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"smallint": {
		ModelType:       "int16",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},
	"smallserial": {
		ModelType:       "int16",
		QueryColumnFunc: formatTypedColumn("NumericColumn"),
	},

	// String
	"bpchar": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	"char": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	"name": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	"character": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	"character varying": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	"text": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
	"varchar": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},

	// Date / Time
	"date": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},
	"time": {
		ModelType:       "pgtype.Time",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"time without time zone": {
		ModelType:       "pgtype.Time",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"time with time zone": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},
	"timestamp": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},
	"timestamp with time zone": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},
	"timestamp without time zone": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},
	"timestamptz": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},
	"timetz": {
		ModelType:       "time.Time",
		QueryColumnFunc: formatTypedColumn("TimestampColumn"),
	},

	// Decimal & Duration
	"decimal": {
		ModelType:       "pgtype.Numeric",
		QueryColumnFunc: formatTypedColumn("DecimalColumn"),
	},
	"numeric": {
		ModelType:       "pgtype.Numeric",
		QueryColumnFunc: formatTypedColumn("DecimalColumn"),
	},
	"interval": {
		ModelType:       "pgtype.Interval",
		QueryColumnFunc: formatTypedColumn("IntervalColumn"),
	},

	// Geometry
	"box": {
		ModelType:       "pgtype.Box",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},
	"circle": {
		ModelType:       "pgtype.Circle",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},
	"line": {
		ModelType:       "pgtype.Line",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},
	"lseg": {
		ModelType:       "pgtype.Lseg",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},
	"path": {
		ModelType:       "pgtype.Path",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},
	"point": {
		ModelType:       "pgtype.Point",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},
	"polygon": {
		ModelType:       "pgtype.Polygon",
		QueryColumnFunc: formatTypedColumn("GeoColumn"),
	},

	// JSON
	"json": {
		ModelType:       "[]byte",
		QueryColumnFunc: formatTypedColumn("JSONColumn"),
	},
	"jsonb": {
		ModelType:       "[]byte",
		QueryColumnFunc: formatTypedColumn("JSONColumn"),
	},

	// Boolean & Binary
	"bool": {
		ModelType:       "bool",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"boolean": {
		ModelType:       "bool",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"bytea": {
		ModelType:       "[]byte",
		QueryColumnFunc: formatSingleParamColumn("ByteColumn"),
	},

	// Network & System IDs
	"cidr": {
		ModelType:       "netip.Prefix",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"inet": {
		ModelType:       "netip.Addr",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"macaddr": {
		ModelType:       "net.HardwareAddr",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"macaddr8": {
		ModelType:       "net.HardwareAddr",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"cid": {
		ModelType:       "uint32",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"oid": {
		ModelType:       "uint32",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"xid": {
		ModelType:       "uint32",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"xid8": {
		ModelType:       "uint64",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"pg_lsn": {
		ModelType:       "uint64",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"tid": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"bit": {
		ModelType:       "pgtype.Bits",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"bit varying": {
		ModelType:       "pgtype.Bits",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"varbit": {
		ModelType:       "pgtype.Bits",
		QueryColumnFunc: formatTypedColumn("Column"),
	},
	"money": {
		ModelType:       "string",
		QueryColumnFunc: formatTypedColumn("StringColumn"),
	},
}

// formatSingleParamColumn returns a formatter closure for single-type-parameter
// query columns such as UUIDColumn and ByteColumn.
func formatSingleParamColumn(baseColType string) queryColumnFunc {
	return func(modelName string, col *Column, _ string) string {
		colType := baseColType
		if col.IsNullable {
			colType = "Nullable" + baseColType
		}
		return fmt.Sprintf("column.%s[*%s]", colType, modelName)
	}
}

// formatTwoParamColumn formats a 2-type-parameter column expression, wrapping
// type arguments across lines when the inline form would exceed 80 columns in
// generated schema files or maxInlineColumnLen.
func formatTwoParamColumn(
	colType string, modelName string, elemType string, colFieldLen int,
) string {
	inline := fmt.Sprintf("column.%s[*%s, %s]", colType, modelName, elemType)
	if len(inline) <= maxInlineColumnLen &&
		schemaFieldOverhead+colFieldLen+len(inline) <= 80 {
		return inline
	}
	return fmt.Sprintf(
		"column.%s[\n\t\t\t\t*%s,\n\t\t\t\t%s,\n\t\t\t]",
		colType, modelName, elemType,
	)
}

// formatTypedColumn returns a formatter closure for strongly typed query
// column representations.
func formatTypedColumn(baseColType string) queryColumnFunc {
	return func(modelName string, col *Column, modelType string) string {
		colType := baseColType
		if col.IsNullable {
			switch baseColType {
			case "NumericColumn", "StringColumn", "JSONColumn",
				"GeoColumn", "IntervalColumn":
				colType = "Nullable" + baseColType
			default:
				colType = "NullableColumn"
			}
		}
		return formatTwoParamColumn(
			colType, modelName, modelType, len(col.ToGoPascalName()),
		)
	}
}

// formatArrayColumn formats a 2-type-parameter ArrayColumn definition.
func formatArrayColumn(modelName string, col *Column) string {
	colType := "ArrayColumn"
	if col.IsNullable {
		colType = "Nullable" + colType
	}
	elemType, _ := col.typeDefinition()
	return formatTwoParamColumn(
		colType, modelName, elemType, len(col.ToGoPascalName()),
	)
}

// isSliceType reports whether modelType has reference/slice semantics.
func isSliceType(modelType string) bool {
	return strings.HasPrefix(modelType, "[]") || modelType == "net.HardwareAddr"
}

// typeDefinition resolves the base model type and query column formatter.
func (c *Column) typeDefinition() (string, queryColumnFunc) {
	customDef, okCustomDef := mapCustomTypeToDef[c.CustomType]
	if okCustomDef {
		return customDef.ModelTypeFunc(c), customDef.QueryColumnFunc
	}

	lowerType := strings.ToLower(c.Type)
	pgDef, okPgDef := mapPgTypeToColumnTypeDefinition[lowerType]
	if okPgDef {
		return pgDef.ModelType, pgDef.QueryColumnFunc
	}

	return pgTypeToModelTypeFallback, formatTypedColumn("Column")
}

// ToModelType returns the Go type representation for model and mutator fields.
func (c *Column) ToModelType() string {
	modelType, _ := c.typeDefinition()
	if c.IsArray {
		modelType = "[]" + modelType
	}
	if c.IsNullable && !isSliceType(modelType) {
		return "*" + modelType
	}
	return modelType
}

// ToQueryColumnType returns the type-safe schema query column definition.
func (c *Column) ToQueryColumnType(modelName string) string {
	if c.IsArray {
		return formatArrayColumn(modelName, c)
	}

	modelType, queryFunc := c.typeDefinition()
	return queryFunc(modelName, c, modelType)
}

// ToGoPascalName returns the PascalCase name of the column.
func (c *Column) ToGoPascalName() string {
	return strcase.ToGoPascal(c.Name)
}

// ColumnNames extracts the column names from a slice of *Column.
func ColumnNames(cols []*Column) []string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.Name
	}
	return names
}
