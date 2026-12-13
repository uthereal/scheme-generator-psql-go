package parser

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/ettle/strcase"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
	"github.com/uthereal/scheme-generator-psql-go/internal/inflection"
)

// stripFKSuffix removes a single common foreign-key suffix (_id, _uuid, _fk)
// from a lowercased column name.
func stripFKSuffix(colName string) string {
	lower := strings.ToLower(colName)
	for _, suffix := range []string{"_id", "_uuid", "_fk"} {
		trimmed, ok := strings.CutSuffix(lower, suffix)
		if ok {
			return trimmed
		}
	}
	return lower
}

// deriveBelongsToFieldName extracts a clean PascalCase field name from the
// foreign key column name by stripping common suffixes (_id, _uuid, _fk).
func deriveBelongsToFieldName(
	fk *ast.ForeignKey, fallbackModelName string,
) string {
	if len(fk.FKColumns) == 1 && fk.FKColumns[0] != nil {
		trimmed := stripFKSuffix(fk.FKColumns[0].Name)
		if trimmed != "" {
			return strcase.ToGoPascal(trimmed)
		}
	}
	return fallbackModelName
}

// deriveRelationFKPrefix extracts a PascalCase disambiguation prefix from a
// foreign key's column name(s), stripping common FK suffixes and the
// referenced table's singular name when present as a suffix.
func deriveRelationFKPrefix(fk *ast.ForeignKey, refTable *ast.Table) string {
	if len(fk.FKColumns) == 0 || fk.FKColumns[0] == nil {
		return ""
	}
	if len(fk.FKColumns) > 1 {
		parts := make([]string, 0, len(fk.FKColumns))
		for _, col := range fk.FKColumns {
			if col != nil {
				parts = append(parts, strcase.ToGoPascal(col.Name))
			}
		}
		return strings.Join(parts, "")
	}

	trimmed := stripFKSuffix(fk.FKColumns[0].Name)
	if refTable != nil && refTable.Name != "" {
		refSingular := strings.ToLower(inflection.Singular(refTable.Name))
		candidate, ok := strings.CutSuffix(trimmed, "_"+refSingular)
		if ok && candidate != "" {
			trimmed = candidate
		}
	}
	return strcase.ToGoPascal(trimmed)
}

// resolveFKTarget resolves the qualified name and target Table for a foreign
// key.
func resolveFKTarget(
	fk *ast.ForeignKey, mapQualifiedTableNameToTable map[string]*ast.Table,
) (qualifiedName string, target *ast.Table, ok bool) {
	if fk.RefTable == nil {
		return "", nil, false
	}

	hasExplicitSchema := fk.RefSchema != nil && fk.RefSchema.Name != ""
	refScName := defaultSchemaName
	if hasExplicitSchema {
		refScName = fk.RefSchema.Name
	} else if fk.RefTable.Schema != nil && fk.RefTable.Schema.Name != "" {
		refScName = fk.RefTable.Schema.Name
	}

	refQualifiedName := fmt.Sprintf("%s.%s", refScName, fk.RefTable.Name)
	refTable, exists := mapQualifiedTableNameToTable[refQualifiedName]
	if exists {
		return refQualifiedName, refTable, true
	}

	if hasExplicitSchema {
		return "", nil, false
	}

	refTable, exists = mapQualifiedTableNameToTable[fk.RefTable.Name]
	if !exists {
		return "", nil, false
	}
	if refTable.Schema != nil {
		refQualifiedName = fmt.Sprintf(
			"%s.%s", refTable.Schema.Name, refTable.Name,
		)
	}
	return refQualifiedName, refTable, true
}

// equalColumnSets reports whether two column-name slices contain the same set
// of column names regardless of order.
func equalColumnSets(a []string, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) <= 1 {
		return slices.Equal(a, b)
	}
	sortedA := slices.Clone(a)
	sortedB := slices.Clone(b)
	slices.Sort(sortedA)
	slices.Sort(sortedB)
	return slices.Equal(sortedA, sortedB)
}

// isUniqueFK reports whether fk's columns match a unique constraint or the
// primary key of tbl.
func isUniqueFK(tbl *ast.Table, fk *ast.ForeignKey) bool {
	fkCols := fk.FKColumnNames()
	for _, unique := range tbl.UniqueConstraints {
		if equalColumnSets(unique.ColumnNames(), fkCols) {
			return true
		}
	}
	return equalColumnSets(ast.ColumnNames(tbl.PrimaryKey), fkCols)
}

// isPivotTable reports whether tbl is a many-to-many junction table whose two
// foreign keys match its composite primary key or a composite unique key.
func isPivotTable(tbl *ast.Table) bool {
	if len(tbl.ForeignKeys) != 2 {
		return false
	}
	fkCols := make(
		[]string, 0,
		len(tbl.ForeignKeys[0].FKColumns)+len(tbl.ForeignKeys[1].FKColumns),
	)
	fkCols = append(fkCols, tbl.ForeignKeys[0].FKColumnNames()...)
	fkCols = append(fkCols, tbl.ForeignKeys[1].FKColumnNames()...)
	if len(fkCols) < 2 {
		return false
	}

	if len(tbl.PrimaryKey) >= 2 {
		return equalColumnSets(ast.ColumnNames(tbl.PrimaryKey), fkCols)
	}
	if len(tbl.PrimaryKey) == 0 {
		for _, uc := range tbl.UniqueConstraints {
			if equalColumnSets(uc.ColumnNames(), fkCols) {
				return true
			}
		}
	}
	return false
}

// resolvePivotKeyCol resolves the referenced key column for one side of a
// pivot table foreign key.
func resolvePivotKeyCol(
	fk *ast.ForeignKey, refTable *ast.Table,
) *ast.Column {
	switch {
	case len(fk.RefColumns) > 0:
		matched := findTableColumn(refTable, fk.RefColumns[0].Name)
		if matched != nil {
			return matched
		}
		return fk.RefColumns[0]
	case len(refTable.PrimaryKey) > 0:
		return refTable.PrimaryKey[0]
	case len(refTable.Columns) > 0:
		return refTable.Columns[0]
	default:
		return nil
	}
}

// buildPivotRelations registers BelongsToMany relations for a junction table.
func buildPivotRelations(
	tbl *ast.Table,
	mapQualifiedTableNameToTable map[string]*ast.Table,
	mapTableToBelongsToMany map[string][]*ast.RelationBelongsToMany,
) {
	fk1 := tbl.ForeignKeys[0]
	fk2 := tbl.ForeignKeys[1]

	q1, refT1, ok1 := resolveFKTarget(fk1, mapQualifiedTableNameToTable)
	q2, refT2, ok2 := resolveFKTarget(fk2, mapQualifiedTableNameToTable)
	if !ok1 || !ok2 {
		return
	}

	col1 := ""
	if len(fk1.FKColumns) > 0 && fk1.FKColumns[0] != nil {
		col1 = fk1.FKColumns[0].Name
	}
	col2 := ""
	if len(fk2.FKColumns) > 0 && fk2.FKColumns[0] != nil {
		col2 = fk2.FKColumns[0].Name
	}

	m1 := refT1.ToGoModelName()
	m2 := refT2.ToGoModelName()
	childCol1 := resolvePivotKeyCol(fk2, refT2)
	parentCol1 := resolvePivotKeyCol(fk1, refT1)

	name1 := strcase.ToGoPascal(inflection.Plural(refT2.Name))
	name2 := strcase.ToGoPascal(inflection.Plural(refT1.Name))
	if q1 == q2 {
		prefix2 := deriveRelationFKPrefix(fk2, refT2)
		if prefix2 != "" {
			name1 = prefix2 + name1
		}
		prefix1 := deriveRelationFKPrefix(fk1, refT1)
		if prefix1 != "" {
			name2 = prefix1 + name2
		}
	}

	r1 := &ast.RelationBelongsToMany{
		Name:               name1,
		FieldName:          name1,
		ParentModel:        m1,
		ChildModel:         m2,
		ChildMutator:       m2 + "Mutator",
		ChildTable:         refT2,
		JoinTableSchema:    tbl.Schema.Name,
		JoinTable:          tbl.Name,
		JoinTableFK1:       col1,
		JoinTableFK2:       col2,
		ChildForeignKeyCol: childCol1,
		ParentKeyCol:       parentCol1,
	}
	existing1, _ := mapTableToBelongsToMany[q1]
	mapTableToBelongsToMany[q1] = append(existing1, r1)

	r2 := &ast.RelationBelongsToMany{
		Name:               name2,
		FieldName:          name2,
		ParentModel:        m2,
		ChildModel:         m1,
		ChildMutator:       m1 + "Mutator",
		ChildTable:         refT1,
		JoinTableSchema:    tbl.Schema.Name,
		JoinTable:          tbl.Name,
		JoinTableFK1:       col2,
		JoinTableFK2:       col1,
		ChildForeignKeyCol: parentCol1,
		ParentKeyCol:       childCol1,
	}
	existing2, _ := mapTableToBelongsToMany[q2]
	mapTableToBelongsToMany[q2] = append(existing2, r2)
}

// buildDirectRelations registers BelongsTo, HasOne, and HasMany relations for
// a non-pivot table.
func buildDirectRelations(
	tbl *ast.Table,
	tblQualifiedName string,
	mapQualifiedTableNameToTable map[string]*ast.Table,
	mapQualifiedTableNameToBelongsTo map[string][]*ast.RelationBelongsTo,
	mapQualifiedTableNameToHasOne map[string][]*ast.RelationHasOne,
	mapQualifiedTableNameToHasMany map[string][]*ast.RelationHasMany,
) {
	mapRefNameToHasOneCount := make(map[string]int, len(tbl.ForeignKeys))
	mapRefNameToHasManyCount := make(map[string]int, len(tbl.ForeignKeys))
	for _, fk := range tbl.ForeignKeys {
		refQualifiedName, _, exists := resolveFKTarget(
			fk, mapQualifiedTableNameToTable,
		)
		if !exists {
			continue
		}
		if isUniqueFK(tbl, fk) {
			mapRefNameToHasOneCount[refQualifiedName]++
		} else {
			mapRefNameToHasManyCount[refQualifiedName]++
		}
	}

	for _, fk := range tbl.ForeignKeys {
		refQualifiedName, refTable, exists := resolveFKTarget(
			fk, mapQualifiedTableNameToTable,
		)
		if !exists {
			continue
		}

		bModel := tbl.ToGoModelName()
		aModel := refTable.ToGoModelName()
		isUnique := isUniqueFK(tbl, fk)

		localKeys := make([]*ast.Column, 0, len(fk.RefColumns))
		for _, col := range fk.RefColumns {
			matched := findTableColumn(refTable, col.Name)
			if matched != nil {
				localKeys = append(localKeys, matched)
			}
		}
		if len(fk.RefColumns) == 0 {
			localKeys = refTable.PrimaryKey
		}
		if len(localKeys) == 0 && len(refTable.Columns) > 0 {
			localKeys = []*ast.Column{refTable.Columns[0]}
		}

		belongsToFieldName := deriveBelongsToFieldName(fk, aModel)
		existingBT, _ := mapQualifiedTableNameToBelongsTo[tblQualifiedName]
		isBTCollision := slices.ContainsFunc(
			existingBT,
			func(rel *ast.RelationBelongsTo) bool {
				return rel.FieldName == belongsToFieldName
			},
		)
		if isBTCollision && len(fk.FKColumns) > 0 && fk.FKColumns[0] != nil {
			belongsToFieldName = fmt.Sprintf(
				"%s%s", belongsToFieldName,
				strcase.ToGoPascal(fk.FKColumns[0].Name),
			)
		}

		bRel := &ast.RelationBelongsTo{
			Name:           belongsToFieldName,
			FieldName:      belongsToFieldName,
			ParentModel:    bModel,
			ChildModel:     aModel,
			ChildMutator:   aModel + "Mutator",
			ChildTable:     refTable,
			ForeignKeyCols: fk.FKColumns,
			LocalKeyCols:   localKeys,
		}
		mapQualifiedTableNameToBelongsTo[tblQualifiedName] = append(
			existingBT, bRel,
		)

		if isUnique {
			hasOneName := bModel
			hasOneCount, _ := mapRefNameToHasOneCount[refQualifiedName]
			if hasOneCount > 1 {
				prefix := deriveRelationFKPrefix(fk, refTable)
				if prefix != "" {
					hasOneName = prefix + bModel
				}
			}
			existingHO, _ := mapQualifiedTableNameToHasOne[refQualifiedName]
			isHOCollision := slices.ContainsFunc(
				existingHO,
				func(rel *ast.RelationHasOne) bool {
					return rel.FieldName == hasOneName
				},
			)
			if isHOCollision && len(fk.FKColumns) > 0 &&
				fk.FKColumns[0] != nil {
				hasOneName = strcase.ToGoPascal(fk.FKColumns[0].Name) + bModel
			}
			aRel := &ast.RelationHasOne{
				Name:           hasOneName,
				FieldName:      hasOneName,
				ParentModel:    aModel,
				ChildModel:     bModel,
				ChildMutator:   bModel + "Mutator",
				ChildTable:     tbl,
				ForeignKeyCols: fk.FKColumns,
				LocalKeyCols:   localKeys,
			}
			mapQualifiedTableNameToHasOne[refQualifiedName] = append(
				existingHO, aRel,
			)
			continue
		}

		isCrossSchema := tbl.Schema != nil &&
			refTable.Schema != nil &&
			tbl.Schema.Name != refTable.Schema.Name
		schemaPrefix := ""
		if isCrossSchema {
			schemaPrefix = tbl.Schema.ToGoPascalName()
		}

		pluralTbl := strcase.ToGoPascal(inflection.Plural(tbl.Name))
		hasManyName := schemaPrefix + pluralTbl
		hasManyCount, _ := mapRefNameToHasManyCount[refQualifiedName]
		if hasManyCount > 1 {
			prefix := deriveRelationFKPrefix(fk, refTable)
			if prefix != "" {
				hasManyName = schemaPrefix + prefix + pluralTbl
			}
		}
		existingHM, _ := mapQualifiedTableNameToHasMany[refQualifiedName]
		isHMCollision := slices.ContainsFunc(
			existingHM,
			func(rel *ast.RelationHasMany) bool {
				return rel.FieldName == hasManyName
			},
		)
		if isHMCollision {
			if hasManyCount > 1 && len(fk.FKColumns) > 0 &&
				fk.FKColumns[0] != nil {
				hasManyName = schemaPrefix +
					strcase.ToGoPascal(fk.FKColumns[0].Name) + pluralTbl
			} else if !isCrossSchema && tbl.Schema != nil &&
				tbl.Schema.Name != "" {
				hasManyName = tbl.Schema.ToGoPascalName() + pluralTbl
			}
		}
		aRel := &ast.RelationHasMany{
			Name:           hasManyName,
			FieldName:      hasManyName,
			ParentModel:    aModel,
			ChildModel:     bModel,
			ChildMutator:   bModel + "Mutator",
			ChildTable:     tbl,
			ForeignKeyCols: fk.FKColumns,
			LocalKeyCols:   localKeys,
		}
		mapQualifiedTableNameToHasMany[refQualifiedName] = append(
			existingHM, aRel,
		)
	}
}

// buildRelations analyzes foreign keys and constraints across all schemas and
// tables to populate BelongsTo, BelongsToMany, HasOne, and HasMany relations.
func (p *PostgresAccumulator) buildRelations() {
	totalTables := 0
	for _, sc := range p.mapSchemaNameToSchema {
		totalTables += len(sc.Tables)
	}

	tables := make([]*ast.Table, 0, totalTables)
	mapQualifiedTableNameToTable := make(map[string]*ast.Table, totalTables*2)

	for _, sc := range p.mapSchemaNameToSchema {
		for _, tbl := range sc.Tables {
			tables = append(tables, tbl)
		}
	}
	slices.SortFunc(tables, func(a *ast.Table, b *ast.Table) int {
		return cmp.Or(
			cmp.Compare(a.Schema.Name, b.Schema.Name),
			cmp.Compare(a.Name, b.Name),
		)
	})

	for _, tbl := range tables {
		qualifiedName := fmt.Sprintf("%s.%s", tbl.Schema.Name, tbl.Name)
		mapQualifiedTableNameToTable[qualifiedName] = tbl
		_, exists := mapQualifiedTableNameToTable[tbl.Name]
		if !exists {
			mapQualifiedTableNameToTable[tbl.Name] = tbl
		}
	}

	mapQualifiedTableNameToBelongsTo := make(
		map[string][]*ast.RelationBelongsTo, totalTables,
	)
	mapQualifiedTableNameToBelongsToMany := make(
		map[string][]*ast.RelationBelongsToMany, totalTables,
	)
	mapQualifiedTableNameToHasOne := make(
		map[string][]*ast.RelationHasOne, totalTables,
	)
	mapQualifiedTableNameToHasMany := make(
		map[string][]*ast.RelationHasMany, totalTables,
	)
	mapQualifiedTableNameToIsPivot := make(map[string]bool, totalTables)

	for _, tbl := range tables {
		if isPivotTable(tbl) {
			qualifiedName := fmt.Sprintf("%s.%s", tbl.Schema.Name, tbl.Name)
			mapQualifiedTableNameToIsPivot[qualifiedName] = true
		}
	}

	for _, tbl := range tables {
		tblQualifiedName := fmt.Sprintf("%s.%s", tbl.Schema.Name, tbl.Name)
		isPivot, _ := mapQualifiedTableNameToIsPivot[tblQualifiedName]
		if isPivot {
			buildPivotRelations(
				tbl, mapQualifiedTableNameToTable,
				mapQualifiedTableNameToBelongsToMany,
			)
			continue
		}

		buildDirectRelations(
			tbl, tblQualifiedName, mapQualifiedTableNameToTable,
			mapQualifiedTableNameToBelongsTo, mapQualifiedTableNameToHasOne,
			mapQualifiedTableNameToHasMany,
		)
	}

	for _, tbl := range tables {
		qName := fmt.Sprintf("%s.%s", tbl.Schema.Name, tbl.Name)
		tbl.BelongsTo, _ = mapQualifiedTableNameToBelongsTo[qName]
		tbl.BelongsToMany, _ = mapQualifiedTableNameToBelongsToMany[qName]
		tbl.HasOne, _ = mapQualifiedTableNameToHasOne[qName]
		tbl.HasMany, _ = mapQualifiedTableNameToHasMany[qName]
	}
}
