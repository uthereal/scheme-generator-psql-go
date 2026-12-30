package ast

import (
	"cmp"
	"slices"
	"strings"
)

// StructField represents a single generated Go struct field with its name, Go
// type expression, and 64-bit memory layout.
type StructField struct {
	Name   string
	GoType string
	layout fieldLayout
}

// fieldLayout describes a Go type's 64-bit size, alignment, and pointer prefix
// in bytes.
type fieldLayout struct {
	size     int
	align    int
	ptrBytes int
}

// wordSize64 is the pointer and word size on 64-bit targets (amd64, arm64).
const wordSize64 = 8

// sliceSize64 is the size of a Go slice header on 64-bit targets.
const sliceSize64 = 24

// stringSize64 is the size of a Go string header on 64-bit targets.
const stringSize64 = 16

// mapModelTypeToFieldLayout maps non-pointer, non-slice Go model types to
// their 64-bit memory layout. Unknown names (enums, domains) default to string.
var mapModelTypeToFieldLayout = map[string]fieldLayout{
	"bool":             {size: 1, align: 1, ptrBytes: 0},
	"int16":            {size: 2, align: 2, ptrBytes: 0},
	"int32":            {size: 4, align: 4, ptrBytes: 0},
	"uint32":           {size: 4, align: 4, ptrBytes: 0},
	"float32":          {size: 4, align: 4, ptrBytes: 0},
	"int64":            {size: 8, align: 8, ptrBytes: 0},
	"uint64":           {size: 8, align: 8, ptrBytes: 0},
	"float64":          {size: 8, align: 8, ptrBytes: 0},
	"uuid.UUID":        {size: 16, align: 1, ptrBytes: 0},
	"string":           {size: stringSize64, align: wordSize64, ptrBytes: wordSize64},
	"net.HardwareAddr": {size: sliceSize64, align: wordSize64, ptrBytes: wordSize64},
	"time.Time":        {size: 24, align: wordSize64, ptrBytes: 24},
	"netip.Addr":       {size: 24, align: wordSize64, ptrBytes: 24},
	"netip.Prefix":     {size: 32, align: wordSize64, ptrBytes: 24},
	"pgtype.Numeric":   {size: 16, align: wordSize64, ptrBytes: wordSize64},
	"pgtype.Bits":      {size: 32, align: wordSize64, ptrBytes: wordSize64},
	"pgtype.Time":      {size: 16, align: wordSize64, ptrBytes: 0},
	"pgtype.Interval":  {size: 24, align: wordSize64, ptrBytes: 0},
	"pgtype.Point":     {size: 24, align: wordSize64, ptrBytes: 0},
	"pgtype.Line":      {size: 32, align: wordSize64, ptrBytes: 0},
	"pgtype.Circle":    {size: 32, align: wordSize64, ptrBytes: 0},
	"pgtype.Box":       {size: 40, align: wordSize64, ptrBytes: 0},
	"pgtype.Lseg":      {size: 40, align: wordSize64, ptrBytes: 0},
	"pgtype.Path":      {size: 32, align: wordSize64, ptrBytes: wordSize64},
	"pgtype.Polygon":   {size: 32, align: wordSize64, ptrBytes: wordSize64},
}

// fieldLayoutForGoType resolves the 64-bit layout of a generated Go type.
func fieldLayoutForGoType(goType string) fieldLayout {
	if strings.HasPrefix(goType, "*") {
		return fieldLayout{
			size:     wordSize64,
			align:    wordSize64,
			ptrBytes: wordSize64,
		}
	}
	if strings.HasPrefix(goType, "[]") {
		return fieldLayout{
			size:     sliceSize64,
			align:    wordSize64,
			ptrBytes: wordSize64,
		}
	}
	layout, ok := mapModelTypeToFieldLayout[goType]
	if ok {
		return layout
	}
	return fieldLayout{
		size:     stringSize64,
		align:    wordSize64,
		ptrBytes: wordSize64,
	}
}

// mutatorFieldLayout computes the 64-bit layout of contract.Set[T]
// (struct { IsSet bool; Value T }).
func mutatorFieldLayout(val fieldLayout) fieldLayout {
	ptrBytes := 0
	if val.ptrBytes > 0 {
		ptrBytes = val.align + val.ptrBytes
	}
	return fieldLayout{
		size:     val.align + val.size,
		align:    val.align,
		ptrBytes: ptrBytes,
	}
}

// compareStructFields orders fields using the optimalOrder criteria from
// golang.org/x/tools/go/analysis/passes/fieldalignment.
func compareStructFields(a StructField, b StructField) int {
	aZero := a.layout.size == 0
	bZero := b.layout.size == 0
	if aZero != bZero {
		if aZero {
			return -1
		}
		return 1
	}

	alignCmp := cmp.Compare(b.layout.align, a.layout.align)
	if alignCmp != 0 {
		return alignCmp
	}

	aHasPtr := a.layout.ptrBytes > 0
	bHasPtr := b.layout.ptrBytes > 0
	if aHasPtr != bHasPtr {
		if aHasPtr {
			return -1
		}
		return 1
	}

	if aHasPtr {
		aTail := a.layout.size - a.layout.ptrBytes
		bTail := b.layout.size - b.layout.ptrBytes
		tailCmp := cmp.Compare(aTail, bTail)
		if tailCmp != 0 {
			return tailCmp
		}
	}

	sizeCmp := cmp.Compare(b.layout.size, a.layout.size)
	if sizeCmp != 0 {
		return sizeCmp
	}
	return cmp.Compare(a.Name, b.Name)
}

// AlignedModelFields returns all model column and relation fields sorted for
// optimal 64-bit memory alignment.
func (t *Table) AlignedModelFields() []StructField {
	total := len(t.Columns) + len(t.BelongsTo) + len(t.HasOne) +
		len(t.HasMany) + len(t.BelongsToMany)
	fields := make([]StructField, 0, total)

	for _, col := range t.Columns {
		goType := col.ToModelType()
		fields = append(fields, StructField{
			Name:   col.ToGoPascalName(),
			GoType: goType,
			layout: fieldLayoutForGoType(goType),
		})
	}
	for _, rel := range t.BelongsTo {
		goType := "*" + rel.ChildModel
		fields = append(fields, StructField{
			Name:   rel.FieldName,
			GoType: goType,
			layout: fieldLayoutForGoType(goType),
		})
	}
	for _, rel := range t.HasOne {
		goType := "*" + rel.ChildModel
		fields = append(fields, StructField{
			Name:   rel.FieldName,
			GoType: goType,
			layout: fieldLayoutForGoType(goType),
		})
	}
	for _, rel := range t.HasMany {
		goType := "[]*" + rel.ChildModel
		fields = append(fields, StructField{
			Name:   rel.FieldName,
			GoType: goType,
			layout: fieldLayoutForGoType(goType),
		})
	}
	for _, rel := range t.BelongsToMany {
		goType := "[]*" + rel.ChildModel
		fields = append(fields, StructField{
			Name:   rel.FieldName,
			GoType: goType,
			layout: fieldLayoutForGoType(goType),
		})
	}

	slices.SortFunc(fields, compareStructFields)
	return fields
}

// AlignedMutatorFields returns all mutator column fields sorted for optimal
// 64-bit memory alignment.
func (t *Table) AlignedMutatorFields() []StructField {
	fields := make([]StructField, 0, len(t.Columns))
	for _, col := range t.Columns {
		valType := col.ToModelType()
		fields = append(fields, StructField{
			Name:   col.ToGoPascalName(),
			GoType: "contract.Set[" + valType + "]",
			layout: mutatorFieldLayout(fieldLayoutForGoType(valType)),
		})
	}

	slices.SortFunc(fields, compareStructFields)
	return fields
}
