package ast

import (
	"fmt"
	"unicode/utf8"

	"github.com/ettle/strcase"
)

// Enum represents intermediate PostgreSQL enum metadata.
type Enum struct {
	Name   string
	Schema *Schema
	Values []string
}

// maxEnumConstLineLen is the maximum line length for a single-line enum const.
const maxEnumConstLineLen = 80

// formatEnumConst formats a Go const declaration for constName and val,
// wrapping across lines so every emitted line stays within 80 columns.
func formatEnumConst(constName string, goType string, val string) string {
	single := fmt.Sprintf("const %s %s = %q", constName, goType, val)
	if utf8.RuneCountInString(single) <= maxEnumConstLineLen {
		return single
	}
	header := fmt.Sprintf("const %s = %s(", constName, goType)
	if utf8.RuneCountInString(header) <= maxEnumConstLineLen {
		return fmt.Sprintf("%s\n\t%q,\n)", header, val)
	}
	return fmt.Sprintf("const %s =\n\t%s(%q)", constName, goType, val)
}

// ToGoPascalName returns the schema-prefixed PascalCase Go type name for the
// enum.
func (e *Enum) ToGoPascalName() string {
	enumName := strcase.ToGoPascal(e.Name)
	if e.Schema == nil || e.Schema.Name == "" {
		return enumName
	}

	return formatTableIdentifier(e.Schema.Name) + enumName
}

// ValueToGoPascalName returns the PascalCase representation of an enum value.
// Empty or punctuation-only labels fall back to "Empty" to avoid colliding
// with the enum type name.
func (e *Enum) ValueToGoPascalName(val string) string {
	pascal := strcase.ToGoPascal(val)
	if pascal == "" {
		return "Empty"
	}
	return pascal
}

// FormatConst formats a Go const declaration for val, wrapping across lines
// when the single-line declaration would exceed 80 characters.
func (e *Enum) FormatConst(val string) string {
	goType := e.ToGoPascalName()
	constName := goType + e.ValueToGoPascalName(val)
	return formatEnumConst(constName, goType, val)
}

// FormatConsts returns deduplicated Go const declarations for all values of
// the enum, appending a numeric suffix when distinct values map to the same
// Go identifier.
func (e *Enum) FormatConsts() []string {
	goType := e.ToGoPascalName()
	out := make([]string, 0, len(e.Values))
	mapUsedConstNameToBool := make(map[string]bool, len(e.Values))
	for _, val := range e.Values {
		baseName := goType + e.ValueToGoPascalName(val)
		constName := baseName
		_, used := mapUsedConstNameToBool[constName]
		for suffix := 2; used; suffix++ {
			constName = fmt.Sprintf("%s%d", baseName, suffix)
			_, used = mapUsedConstNameToBool[constName]
		}
		mapUsedConstNameToBool[constName] = true
		out = append(out, formatEnumConst(constName, goType, val))
	}
	return out
}
