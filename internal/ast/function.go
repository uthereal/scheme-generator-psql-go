package ast

import (
	"fmt"
	"go/token"
	"strings"
	"unicode/utf8"

	"github.com/ettle/strcase"
)

// FunctionReturnKind classifies the return kind of a PostgreSQL function.
type FunctionReturnKind string

// FunctionParam represents a single parameter of a PostgreSQL stored function.
type FunctionParam struct {
	Name       string
	PGType     string
	TypeSchema string
	GoType     string
	IsArray    bool
	HasDefault bool
}

// Function represents intermediate PostgreSQL stored function metadata.
type Function struct {
	Schema           string
	Name             string
	Params           []FunctionParam
	ReturnKind       FunctionReturnKind
	ReturnPGType     string
	ReturnTypeSchema string
	ReturnGoType     string
	ReturnArray      bool
}

// ReturnVoid indicates a PostgreSQL function returning VOID.
const ReturnVoid FunctionReturnKind = "void"

// ReturnScalar indicates a PostgreSQL function returning a single scalar value.
const ReturnScalar FunctionReturnKind = "scalar"

// maxFuncSigLineLen is the maximum line length for a single-line signature.
const maxFuncSigLineLen = 80

// mapPgCatalogTypeToSQLCast maps PostgreSQL internal type aliases to standard
// SQL type names for casts.
var mapPgCatalogTypeToSQLCast = map[string]string{
	"int2":   "smallint",
	"int4":   "integer",
	"int8":   "bigint",
	"float4": "real",
	"float8": "double precision",
	"bool":   "boolean",
	"bpchar": "char",
}

// NormalizePgType converts internal PostgreSQL catalog aliases (such as int4)
// into their standard SQL type names (such as integer).
func NormalizePgType(pgType string) string {
	lower := strings.ToLower(pgType)
	canonical, ok := mapPgCatalogTypeToSQLCast[lower]
	if ok {
		return canonical
	}
	return lower
}

// MapPgTypeToGoType maps a PostgreSQL type name to its Go representation
// using mapPgTypeToColumnTypeDefinition.
func MapPgTypeToGoType(pgType string, isArray bool) string {
	lowerType := strings.ToLower(pgType)
	pgDef, ok := mapPgTypeToColumnTypeDefinition[lowerType]
	goType := pgTypeToModelTypeFallback
	if ok {
		goType = pgDef.ModelType
	}
	if isArray {
		return "[]" + goType
	}
	return goType
}

// quoteSQLIdent quotes a PostgreSQL identifier with double quotes.
func quoteSQLIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

// formatParamCast formats the PostgreSQL type cast suffix for a parameter.
func formatParamCast(p FunctionParam) string {
	castType := NormalizePgType(p.PGType)
	if p.TypeSchema != "" {
		castType = quoteSQLIdent(p.TypeSchema) + "." + quoteSQLIdent(p.PGType)
	}
	if p.IsArray {
		castType += "[]"
	}
	return castType
}

// ToGoFuncName returns the exported Go wrapper name for the stored function.
func (f Function) ToGoFuncName() string {
	funcName := strcase.ToGoPascal(f.Name)
	if f.Schema == "" {
		return "Call" + funcName
	}
	return "Call" + strcase.ToGoPascal(f.Schema) + funcName
}

// IsVoid reports whether the function returns VOID.
func (f Function) IsVoid() bool {
	return f.ReturnKind == ReturnVoid
}

// GoParamNames returns unique, valid camelCase Go parameter names for f.
func (f Function) GoParamNames() []string {
	names := make([]string, len(f.Params))
	mapUsedNameToBool := make(map[string]bool, len(f.Params)+2)
	mapUsedNameToBool["ctx"] = true
	mapUsedNameToBool["db"] = true

	for i, p := range f.Params {
		base := strcase.ToGoCamel(p.Name)
		if base == "" {
			base = fmt.Sprintf("arg%d", i+1)
		}
		if token.IsKeyword(base) || base == "ctx" || base == "db" {
			base += "Param"
		}
		candidate := base
		_, used := mapUsedNameToBool[candidate]
		for suffix := 2; used; suffix++ {
			candidate = fmt.Sprintf("%s%d", base, suffix)
			_, used = mapUsedNameToBool[candidate]
		}
		mapUsedNameToBool[candidate] = true
		names[i] = candidate
	}
	return names
}

// FormatSignature formats the Go function declaration header for f, keeping it
// on a single line if within 80 columns or wrapping parameters densely.
func (f Function) FormatSignature() string {
	goName := f.ToGoFuncName()
	paramNames := f.GoParamNames()

	params := make([]string, 0, 2+len(f.Params))
	params = append(params, "ctx context.Context", "db contract.DB")
	for i, p := range f.Params {
		params = append(params, fmt.Sprintf("%s %s", paramNames[i], p.GoType))
	}

	retStr := "error"
	if f.ReturnKind == ReturnScalar {
		retStr = fmt.Sprintf("(%s, error)", f.ReturnGoType)
	}

	single := fmt.Sprintf(
		"func %s(%s) %s {", goName, strings.Join(params, ", "), retStr,
	)
	if utf8.RuneCountInString(single) <= maxFuncSigLineLen {
		return single
	}

	var b strings.Builder
	fmt.Fprintf(&b, "func %s(\n", goName)
	var line strings.Builder
	for _, param := range params {
		if line.Len() == 0 {
			line.WriteString("\t")
			line.WriteString(param)
			line.WriteString(",")
			continue
		}
		// Count a leading tab as 4 columns.
		projected := 4 + (line.Len() - 1) + 1 + len(param) + 1
		if projected <= maxFuncSigLineLen {
			line.WriteString(" ")
			line.WriteString(param)
			line.WriteString(",")
		} else {
			b.WriteString(line.String())
			b.WriteString("\n")
			line.Reset()
			line.WriteString("\t")
			line.WriteString(param)
			line.WriteString(",")
		}
	}
	if line.Len() > 0 {
		b.WriteString(line.String())
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, ") %s {", retStr)
	return b.String()
}

// FormatDoc formats the Godoc comment for f, wrapping across two lines if the
// single-line comment would exceed 80 columns.
func (f Function) FormatDoc() string {
	target := f.Name
	if f.Schema != "" {
		target = f.Schema + "." + f.Name
	}
	single := fmt.Sprintf("// %s invokes %s.", f.ToGoFuncName(), target)
	if utf8.RuneCountInString(single) <= maxFuncSigLineLen {
		return single
	}
	return fmt.Sprintf("// %s invokes\n// %s.", f.ToGoFuncName(), target)
}

// sqlParts returns the target identifier expression and placeholder list for f.
func (f Function) sqlParts() (string, []string) {
	var target string
	if f.Schema != "" {
		target = quoteSQLIdent(f.Schema) + "." + quoteSQLIdent(f.Name)
	} else {
		target = quoteSQLIdent(f.Name)
	}

	placeholders := make([]string, len(f.Params))
	for i, p := range f.Params {
		placeholders[i] = fmt.Sprintf("$%d::%s", i+1, formatParamCast(p))
	}
	return target, placeholders
}

// SQLCall returns the raw Go string literal containing the SELECT invocation
// of the PostgreSQL stored function with positional casts.
func (f Function) SQLCall() string {
	target, placeholders := f.sqlParts()
	query := fmt.Sprintf(
		"SELECT %s(%s)", target, strings.Join(placeholders, ", "),
	)
	return "`" + query + "`"
}

// formatSQLArg formats the SQL string argument at two-tab indentation,
// splitting across concatenated raw literals if needed to stay within 80 cols.
func (f Function) formatSQLArg() string {
	single := f.SQLCall()
	// Two tabs = 8 cols, plus trailing comma = 1 col.
	if 8+utf8.RuneCountInString(single)+1 <= maxFuncSigLineLen {
		return "\t\t" + single + ","
	}

	target, placeholders := f.sqlParts()
	prefix := fmt.Sprintf("SELECT %s(", target)
	var chunks []string
	var cur strings.Builder
	cur.WriteString(prefix)

	for i, ph := range placeholders {
		sep := ""
		if i > 0 {
			sep = ", "
		}
		// Continuation lines use 3 tabs (12 cols) + 2 backticks + "+" (3).
		maxChunk := maxFuncSigLineLen - 15
		if len(chunks) == 0 {
			// First line uses 2 tabs (8 cols) + 2 backticks + "+" (3).
			maxChunk = maxFuncSigLineLen - 11
		}
		if cur.Len()+len(sep)+len(ph) > maxChunk && cur.Len() > 0 {
			chunks = append(chunks, cur.String())
			cur.Reset()
			if i > 0 {
				cur.WriteString(", ")
			}
			cur.WriteString(ph)
		} else {
			cur.WriteString(sep)
			cur.WriteString(ph)
		}
	}
	cur.WriteString(")")
	chunks = append(chunks, cur.String())

	var b strings.Builder
	for i, ch := range chunks {
		if i == 0 {
			b.WriteString("\t\t`")
		} else {
			b.WriteString("\t\t\t`")
		}
		b.WriteString(ch)
		if i < len(chunks)-1 {
			b.WriteString("` +\n")
		} else {
			b.WriteString("`,")
		}
	}
	return b.String()
}

// formatWrappedArgs packs Go argument names onto indented lines up to 80 cols.
func (f Function) formatWrappedArgs() string {
	names := f.GoParamNames()
	if len(names) == 0 {
		return ""
	}
	var b strings.Builder
	var line strings.Builder
	for _, name := range names {
		if line.Len() == 0 {
			line.WriteString("\t\t")
			line.WriteString(name)
			line.WriteString(",")
			continue
		}
		// Two tabs = 8 cols.
		projected := 8 + (line.Len() - 2) + 1 + len(name) + 1
		if projected <= maxFuncSigLineLen {
			line.WriteString(" ")
			line.WriteString(name)
			line.WriteString(",")
		} else {
			b.WriteString(line.String())
			b.WriteString("\n")
			line.Reset()
			line.WriteString("\t\t")
			line.WriteString(name)
			line.WriteString(",")
		}
	}
	if line.Len() > 0 {
		b.WriteString(line.String())
		b.WriteString("\n")
	}
	return b.String()
}

// FormatExecCall formats the db.Exec invocation for a VOID function within 80
// columns.
func (f Function) FormatExecCall() string {
	single := fmt.Sprintf(
		"\t_, err := db.Exec(ctx, %s%s)", f.SQLCall(), f.FormatCallArgs(),
	)
	// Leading tab counts as 4 columns.
	if 4+utf8.RuneCountInString(single)-1 <= maxFuncSigLineLen {
		return single
	}
	return fmt.Sprintf(
		"\t_, err := db.Exec(\n\t\tctx,\n%s\n%s\t)",
		f.formatSQLArg(), f.formatWrappedArgs(),
	)
}

// FormatQueryRowCall formats the db.QueryRow(...).Scan(&result) invocation for
// a scalar function within 80 columns.
func (f Function) FormatQueryRowCall() string {
	single := fmt.Sprintf(
		"\terr := db.QueryRow(ctx, %s%s).Scan(&result)",
		f.SQLCall(), f.FormatCallArgs(),
	)
	// Leading tab counts as 4 columns.
	if 4+utf8.RuneCountInString(single)-1 <= maxFuncSigLineLen {
		return single
	}
	return fmt.Sprintf(
		"\terr := db.QueryRow(\n\t\tctx,\n%s\n%s\t).Scan(&result)",
		f.formatSQLArg(), f.formatWrappedArgs(),
	)
}

// FormatCallArgs returns the comma-prefixed argument list for db.Exec or
// db.QueryRow, or an empty string when the function has no parameters.
func (f Function) FormatCallArgs() string {
	if len(f.Params) == 0 {
		return ""
	}
	return ", " + strings.Join(f.GoParamNames(), ", ")
}
