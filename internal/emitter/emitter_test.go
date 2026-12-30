package emitter_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
	"github.com/uthereal/scheme-generator-psql-go/internal/emitter"
)

func TestEmitter_EmitSchemas(t *testing.T) {
	t.Parallel()

	baseFiles := []string{
		"dehydrate.go", "hydrate.go", "models.go", "mutator.go",
		"query.go", "relations.go", "schema.go", "table.go",
	}

	tests := []struct {
		name    string
		schemas func(t *testing.T) []*ast.Schema
		files   []string
		verify  func(t *testing.T, outDir string)
	}{
		{
			name:    "full schema with enums and relations",
			schemas: newFixtureSchemas,
			files:   append([]string{"enums.go"}, baseFiles...),
			verify: func(t *testing.T, outDir string) {
				enums := assertValidGoFile(t, filepath.Join(outDir, "enums.go"))
				assert.Contains(t, enums, "type PublicStatus string")
				assert.Contains(t, enums, `PublicStatusActive`)

				rels := assertValidGoFile(
					t, filepath.Join(outDir, "relations.go"),
				)
				assert.Contains(t, rels, "func init()")
				assert.Contains(t, rels, "func initRelationsPublicPost()")
				assert.Contains(t, rels, "func initRelationsPublicUser()")
				assert.Contains(t, rels, "PublicPostSchema.User")
				assert.Contains(
					t, rels,
					"LocalKeyColumns: []contract.Column[*PublicPost]{\n"+
						"\t\t\t\tPublicPostSchema.UserID,\n\t\t\t}",
				)
				assert.Contains(
					t, rels,
					"LocalKeyColumns: []contract.Column[*PublicUser]{\n"+
						"\t\t\t\tPublicUserSchema.ID,\n\t\t\t}",
				)

				models := assertValidGoFile(
					t, filepath.Join(outDir, "models.go"),
				)
				assert.Contains(t, models, "type PublicUser struct")
				assert.Contains(t, models, "type PublicPost struct")
			},
		},
		{
			name: "composite HasOne/BelongsTo and BelongsToMany emit local keys",
			schemas: func(t *testing.T) []*ast.Schema {
				sc := &ast.Schema{
					Name:   "public",
					Tables: make(map[string]*ast.Table),
				}
				tenantIDCol := &ast.Column{Name: "tenant_id", Type: "int4"}
				idCol := &ast.Column{Name: "id", Type: "int4"}
				parentIDCol := &ast.Column{Name: "parent_id", Type: "int4"}

				parents := &ast.Table{
					Name:       "parents",
					Schema:     sc,
					Columns:    []*ast.Column{tenantIDCol, idCol},
					PrimaryKey: []*ast.Column{tenantIDCol, idCol},
				}
				details := &ast.Table{
					Name:       "details",
					Schema:     sc,
					Columns:    []*ast.Column{idCol, tenantIDCol, parentIDCol},
					PrimaryKey: []*ast.Column{idCol},
				}
				tags := &ast.Table{
					Name:       "tags",
					Schema:     sc,
					Columns:    []*ast.Column{idCol},
					PrimaryKey: []*ast.Column{idCol},
				}

				details.BelongsTo = []*ast.RelationBelongsTo{
					{
						Name:           "Parent",
						FieldName:      "Parent",
						ParentModel:    "PublicDetail",
						ChildModel:     "PublicParent",
						ChildMutator:   "PublicParentMutator",
						ChildTable:     parents,
						ForeignKeyCols: []*ast.Column{tenantIDCol, parentIDCol},
						LocalKeyCols:   []*ast.Column{tenantIDCol, idCol},
					},
				}
				parents.HasOne = []*ast.RelationHasOne{
					{
						Name:           "PublicDetail",
						FieldName:      "PublicDetail",
						ParentModel:    "PublicParent",
						ChildModel:     "PublicDetail",
						ChildMutator:   "PublicDetailMutator",
						ChildTable:     details,
						ForeignKeyCols: []*ast.Column{tenantIDCol, parentIDCol},
						LocalKeyCols:   []*ast.Column{tenantIDCol, idCol},
					},
				}
				details.BelongsToMany = []*ast.RelationBelongsToMany{
					{
						Name:               "Tags",
						FieldName:          "Tags",
						ParentModel:        "PublicDetail",
						ChildModel:         "PublicTag",
						ChildMutator:       "PublicTagMutator",
						ChildTable:         tags,
						JoinTableSchema:    "public",
						JoinTable:          "detail_tags",
						JoinTableFK1:       "detail_id",
						JoinTableFK2:       "tag_id",
						ChildForeignKeyCol: idCol,
						ParentKeyCol:       idCol,
					},
				}

				sc.Tables["parents"] = parents
				sc.Tables["details"] = details
				sc.Tables["tags"] = tags
				return []*ast.Schema{sc}
			},
			files: baseFiles,
			verify: func(t *testing.T, outDir string) {
				rels := assertValidGoFile(
					t, filepath.Join(outDir, "relations.go"),
				)
				assert.Contains(
					t, rels,
					"LocalKeyColumns: []contract.Column[*PublicDetail]{\n"+
						"\t\t\t\tPublicDetailSchema.TenantID,\n"+
						"\t\t\t\tPublicDetailSchema.ParentID,\n\t\t\t}",
				)
				assert.Contains(
					t, rels,
					"LocalKeyColumns: []contract.Column[*PublicParent]{\n"+
						"\t\t\t\tPublicParentSchema.TenantID,\n"+
						"\t\t\t\tPublicParentSchema.ID,\n\t\t\t}",
				)
				assert.Regexp(
					t, `LocalKeyColumn:\s+PublicDetailSchema\.ID,`, rels,
				)
			},
		},
		{
			name: "empty schemas slice emits valid boilerplate without enums",
			schemas: func(t *testing.T) []*ast.Schema {
				return []*ast.Schema{nil}
			},
			files: baseFiles,
			verify: func(t *testing.T, outDir string) {
				assert.NoFileExists(t, filepath.Join(outDir, "enums.go"))
				rels := assertValidGoFile(
					t, filepath.Join(outDir, "relations.go"),
				)
				assert.NotContains(t, rels, "func init()")
			},
		},
		{
			name: "zero column table omits dangling Model fields comment",
			schemas: func(t *testing.T) []*ast.Schema {
				sc := &ast.Schema{
					Name:   "public",
					Tables: make(map[string]*ast.Table),
				}
				sc.Tables["empty_tbl"] = &ast.Table{
					Name:   "empty_tbl",
					Schema: sc,
				}
				return []*ast.Schema{sc}
			},
			files: baseFiles,
			verify: func(t *testing.T, outDir string) {
				models := assertValidGoFile(
					t, filepath.Join(outDir, "models.go"),
				)
				assert.NotContains(t, models, "// Model fields")
				hydrate := assertValidGoFile(
					t, filepath.Join(outDir, "hydrate.go"),
				)
				assert.NotContains(t, hydrate, "switch col")
			},
		},
		{
			name: "schema and table name collision avoids duplicate struct",
			schemas: func(t *testing.T) []*ast.Schema {
				scPub := &ast.Schema{
					Name:   "public",
					Tables: make(map[string]*ast.Table),
				}
				scPub.Tables["users"] = &ast.Table{
					Name:    "users",
					Schema:  scPub,
					Columns: []*ast.Column{{Name: "id", Type: "int4"}},
				}
				scCollision := &ast.Schema{
					Name:   "public_user",
					Tables: make(map[string]*ast.Table),
				}
				return []*ast.Schema{scCollision, scPub}
			},
			files: baseFiles,
			verify: func(t *testing.T, outDir string) {
				scSrc := assertValidGoFile(
					t, filepath.Join(outDir, "schema.go"),
				)
				assert.Contains(t, scSrc, "type schemaTablePublicUser")
				assert.Contains(
					t, scSrc, "var PublicUserSchema = schemaTablePublicUser{",
				)
				assert.NotContains(t, scSrc, "var Schema = struct")
			},
		},
		{
			name: "schema with void and scalar stored functions emits functions.go",
			schemas: func(t *testing.T) []*ast.Schema {
				sc := &ast.Schema{
					Name:   "gateway_global",
					Tables: make(map[string]*ast.Table),
					Functions: []ast.Function{
						{
							Schema: "gateway_global",
							Name:   "item_auction_prices_rollup_insert",
							Params: []ast.FunctionParam{
								{Name: "min_ago", PGType: "integer", GoType: "int32"},
								{Name: "granularity", PGType: "integer", GoType: "int32"},
							},
							ReturnKind:   ast.ReturnVoid,
							ReturnPGType: "void",
						},
						{
							Schema: "gateway_global",
							Name:   "count_items",
							Params: []ast.FunctionParam{
								{Name: "item_id", PGType: "uuid", GoType: "uuid.UUID"},
							},
							ReturnKind:   ast.ReturnScalar,
							ReturnPGType: "bigint",
							ReturnGoType: "int64",
						},
					},
				}
				return []*ast.Schema{sc}
			},
			files: append([]string{"functions.go"}, baseFiles...),
			verify: func(t *testing.T, outDir string) {
				fns := assertValidGoFile(
					t, filepath.Join(outDir, "functions.go"),
				)
				assert.Contains(
					t, fns, "func CallGatewayGlobalItemAuctionPricesRollupInsert(",
				)
				assert.Contains(
					t, fns,
					`"gateway_global"."item_auction_prices_rollup_insert"`,
				)
				assert.Contains(t, fns, "$1::integer, $2::integer")
				assert.Contains(t, fns, "db.Exec(")
				assert.Contains(t, fns, "func CallGatewayGlobalCountItems(")
				assert.Contains(t, fns, "db.QueryRow(")
				assert.Contains(t, fns, ".Scan(&result)")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			outDir := t.TempDir()
			em := emitter.NewEmitter(outDir, "testdb")
			err := em.EmitSchemas(tt.schemas(t))
			require.NoError(t, err)

			entries, err := os.ReadDir(outDir)
			require.NoError(t, err)
			gotNames := make([]string, 0, len(entries))
			for _, entry := range entries {
				gotNames = append(gotNames, entry.Name())
			}
			assert.ElementsMatch(t, tt.files, gotNames)

			for _, f := range tt.files {
				assertValidGoFile(t, filepath.Join(outDir, f))
			}
			tt.verify(t, outDir)
		})
	}

	t.Run(
		"removes stale enums.go when re-emitted without enums",
		func(t *testing.T) {
			t.Parallel()

			outDir := t.TempDir()
			em := emitter.NewEmitter(outDir, "testdb")
			require.NoError(t, em.EmitSchemas(newFixtureSchemas(t)))
			assert.FileExists(t, filepath.Join(outDir, "enums.go"))

			noEnumSc := &ast.Schema{
				Name:   "public",
				Tables: make(map[string]*ast.Table),
			}
			require.NoError(t, em.EmitSchemas([]*ast.Schema{noEnumSc}))
			assert.NoFileExists(t, filepath.Join(outDir, "enums.go"))
		})

	t.Run(
		"removes stale functions.go when re-emitted without functions",
		func(t *testing.T) {
			t.Parallel()

			outDir := t.TempDir()
			em := emitter.NewEmitter(outDir, "testdb")
			withFnSc := &ast.Schema{
				Name:   "public",
				Tables: make(map[string]*ast.Table),
				Functions: []ast.Function{
					{
						Schema:       "public",
						Name:         "ping",
						ReturnKind:   ast.ReturnVoid,
						ReturnPGType: "void",
					},
				},
			}
			require.NoError(t, em.EmitSchemas([]*ast.Schema{withFnSc}))
			assert.FileExists(t, filepath.Join(outDir, "functions.go"))

			noFnSc := &ast.Schema{
				Name:   "public",
				Tables: make(map[string]*ast.Table),
			}
			require.NoError(t, em.EmitSchemas([]*ast.Schema{noFnSc}))
			assert.NoFileExists(t, filepath.Join(outDir, "functions.go"))
		})

	errTests := []struct {
		name        string
		pkgName     string
		setup       func(t *testing.T) string
		errContains string
	}{
		{
			name:    "output path blocked by regular file",
			pkgName: "testdb",
			setup: func(t *testing.T) string {
				blocked := filepath.Join(t.TempDir(), "file")
				require.NoError(t, os.WriteFile(blocked, []byte("x"), 0o644))
				return blocked
			},
			errContains: "failed to create directory",
		},
		{
			name:    "invalid package name fails formatting",
			pkgName: "123 invalid pkg",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			errContains: "failed to format generated",
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			em := emitter.NewEmitter(tt.setup(t), tt.pkgName)
			err := em.EmitSchemas(newFixtureSchemas(t))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
		})
	}
}
