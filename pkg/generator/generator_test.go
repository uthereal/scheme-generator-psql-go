package generator_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/pkg/generator"
)

func TestRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		ddl     string
		pkgName string
		files   []string
		verify  func(t *testing.T, outDir string)
	}{
		{
			name:    "core postgres types and relations",
			ddl:     testDDL,
			pkgName: "testdb",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
				"enums.go",
			},
			verify: func(t *testing.T, outDir string) {
				modelsBytes, err := os.ReadFile(
					filepath.Join(outDir, "models.go"),
				)
				require.NoError(t, err)
				modelsStr := string(modelsBytes)
				assert.Contains(t, modelsStr, `"net"`)
				assert.Contains(t, modelsStr, `"net/netip"`)
				assert.Regexp(t, `IPAddress\s+netip\.Addr`, modelsStr)
				assert.Regexp(t, `OptionalIP\s+\*netip\.Addr`, modelsStr)
				assert.Regexp(t, `Subnet\s+netip\.Prefix`, modelsStr)
				assert.Regexp(t, `OptionalSubnet\s+\*netip\.Prefix`, modelsStr)
				assert.Regexp(t, `MacAddr\s+net\.HardwareAddr`, modelsStr)
				assert.Regexp(t, `OptionalMac\s+net\.HardwareAddr`, modelsStr)
				assert.Regexp(t, `LogSeq\s+\*uint64`, modelsStr)
				assert.Regexp(t, `Flags\s+\*pgtype\.Bits`, modelsStr)
				assert.Regexp(
					t, `ActiveInterval\s+\*pgtype\.Interval`, modelsStr,
				)
				assert.Regexp(t, `Preferences\s+\[\]byte`, modelsStr)

				schemaBytes, err := os.ReadFile(
					filepath.Join(outDir, "schema.go"),
				)
				require.NoError(t, err)
				schemaStr := string(schemaBytes)
				assert.Contains(
					t, schemaStr, "column.Column[*PublicDevice, netip.Addr]",
				)
				assert.Contains(
					t, schemaStr,
					"column.NullableColumn[*PublicDevice, netip.Addr]",
				)
				assert.Contains(
					t, schemaStr, "column.Column[*PublicDevice, netip.Prefix]",
				)
				assert.Contains(
					t, schemaStr,
					"column.NullableColumn[*PublicDevice, netip.Prefix]",
				)
				assert.Contains(
					t, schemaStr,
					"column.Column[*PublicDevice, net.HardwareAddr]",
				)
				assert.Contains(t, schemaStr, "NullableIntervalColumn")

				relBytes, err := os.ReadFile(
					filepath.Join(outDir, "relations.go"),
				)
				require.NoError(t, err)
				relStr := string(relBytes)
				assert.Contains(
					t, relStr,
					"LocalKeyColumns: []contract.Column[*PublicPost]{\n"+
						"\t\t\t\tPublicPostSchema.AuthorID,\n\t\t\t}",
				)
				assert.Contains(
					t, relStr,
					"LocalKeyColumns: []contract.Column[*PublicUser]{\n"+
						"\t\t\t\tPublicUserSchema.ID,\n\t\t\t}",
				)
				assert.Regexp(
					t, `LocalKeyColumn:\s+PublicUserSchema\.ID,`,
					relStr,
				)
				assert.Regexp(
					t, `LocalKeyColumn:\s+PublicGroupSchema\.ID,`,
					relStr,
				)
			},
		},
		{
			name:    "composite keys",
			ddl:     compositeDDL,
			pkgName: "testcomp",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
			},
			verify: func(t *testing.T, outDir string) {
				relBytes, err := os.ReadFile(
					filepath.Join(outDir, "relations.go"),
				)
				require.NoError(t, err)
				content := string(relBytes)
				assert.Contains(t, content, "PublicChildSchema.TenantID")
				assert.Contains(t, content, "PublicChildSchema.ParentID")
				assert.Contains(t, content, "[]any{")
				assert.Contains(
					t, content,
					"LocalKeyColumns: []contract.Column[*PublicChild]{\n"+
						"\t\t\t\tPublicChildSchema.TenantID,\n"+
						"\t\t\t\tPublicChildSchema.ParentID,\n\t\t\t}",
				)
				assert.Contains(
					t, content,
					"LocalKeyColumns: []contract.Column[*PublicParent]{\n"+
						"\t\t\t\tPublicParentSchema.TenantID,\n"+
						"\t\t\t\tPublicParentSchema.ID,\n\t\t\t}",
				)
			},
		},
		{
			name:    "nexus schema",
			ddl:     nexusDDL,
			pkgName: "nexusdb",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
			},
			verify: func(t *testing.T, outDir string) {
				modelsBytes, err := os.ReadFile(
					filepath.Join(outDir, "models.go"),
				)
				require.NoError(t, err)
				assert.Contains(
					t, string(modelsBytes), "type NexusUser struct {",
				)
				assert.NotContains(t, string(modelsBytes), "NexuUser")

				schemaBytes, err := os.ReadFile(
					filepath.Join(outDir, "schema.go"),
				)
				require.NoError(t, err)
				assert.Contains(
					t, string(schemaBytes),
					"var NexusUserSchema = schemaTableNexusUser{",
				)
				assert.Contains(
					t, string(schemaBytes), "column.UUIDColumn[*NexusUser]",
				)
			},
		},
		{
			name:    "franchise inquiries enum",
			ddl:     franchiseInquiriesDDL,
			pkgName: "nexus",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
				"enums.go",
			},
			verify: func(t *testing.T, outDir string) {
				enumsBytes, err := os.ReadFile(
					filepath.Join(outDir, "enums.go"),
				)
				require.NoError(t, err)
				enumsStr := string(enumsBytes)
				assert.Contains(
					t, enumsStr, "type NexusFranchiseInquiryStatus string",
				)
				assert.Contains(
					t, enumsStr,
					`const NexusFranchiseInquiryStatusPending NexusFranchiseInquiryStatus = "pending"`,
				)
				assert.Contains(
					t, enumsStr,
					"const NexusFranchiseInquiryStatusContacted = NexusFranchiseInquiryStatus(\n\t\"contacted\",\n)",
				)
				assert.Contains(
					t, enumsStr,
					"const NexusFranchiseInquiryStatusArchived = NexusFranchiseInquiryStatus(\n\t\"archived\",\n)",
				)
			},
		},
		{
			name:    "fleet custom relation",
			ddl:     fleetDDL,
			pkgName: "fleetdb",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
			},
			verify: func(t *testing.T, outDir string) {
				modelsBytes, err := os.ReadFile(
					filepath.Join(outDir, "models.go"),
				)
				require.NoError(t, err)
				assert.Regexp(
					t, `AddressBilling\s+\*FleetAddress`, string(modelsBytes),
				)
				assert.NotContains(
					t, string(modelsBytes), "FleetAddress *FleetAddress",
				)
			},
		},
		{
			name:    "laravel blueprint ddl",
			ddl:     laravelDDL,
			pkgName: "models",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
			},
			verify: func(t *testing.T, outDir string) {
				modelsBytes, err := os.ReadFile(
					filepath.Join(outDir, "models.go"),
				)
				require.NoError(t, err)
				modelsStr := string(modelsBytes)
				assert.Contains(t, modelsStr, "type PublicUser struct {")
				assert.Contains(t, modelsStr, "type PublicPost struct {")
				assert.Regexp(t, `Posts\s+\[\]\*PublicPost`, modelsStr)
				assert.Regexp(t, `User\s+\*PublicUser`, modelsStr)
				assert.NotContains(t, modelsStr, "LegacyNote")

				queryBytes, err := os.ReadFile(
					filepath.Join(outDir, "query.go"),
				)
				require.NoError(t, err)
				queryStr := string(queryBytes)
				assert.Contains(t, queryStr, "func NewPublicUserQuery(")
				assert.Contains(t, queryStr, "func NewPublicPostQuery(")
				assert.Contains(t, queryStr, "grammar.NewPostgresGrammar()")

				relBytes, err := os.ReadFile(
					filepath.Join(outDir, "relations.go"),
				)
				require.NoError(t, err)
				relStr := string(relBytes)
				assert.Contains(
					t, relStr, "ChildQueryFactory: NewPublicPostQuery",
				)
				assert.Contains(
					t, relStr, "ChildQueryFactory: NewPublicUserQuery",
				)
			},
		},
		{
			name:    "empty schema and zero-column table",
			ddl:     `CREATE TABLE empty_tbl ();`,
			pkgName: "models",
			files: []string{
				"models.go", "mutator.go", "schema.go", "table.go",
				"hydrate.go", "dehydrate.go", "relations.go", "query.go",
			},
			verify: func(t *testing.T, outDir string) {
				modelsBytes, err := os.ReadFile(
					filepath.Join(outDir, "models.go"),
				)
				require.NoError(t, err)
				assert.Contains(t, string(modelsBytes), "type PublicEmptyTbl")
			},
		},
	}

	errTests := []struct {
		name           string
		fSys           fs.FS
		pkgName        string
		emptyOutputDir bool
		wantErr        error
		wantContains   string
		checkUntouched bool
	}{
		{
			name:    "nil filesystem",
			fSys:    nil,
			pkgName: "models",
			wantErr: generator.ErrNilFS,
		},
		{
			name:    "empty package name",
			fSys:    fstest.MapFS{},
			pkgName: "",
			wantErr: generator.ErrEmptyPackageName,
		},
		{
			name:           "empty output dir",
			fSys:           fstest.MapFS{},
			pkgName:        "models",
			emptyOutputDir: true,
			wantErr:        generator.ErrEmptyOutputDir,
		},
		{
			name: "invalid sql syntax",
			fSys: fstest.MapFS{
				"bad.sql": &fstest.MapFile{Data: []byte("NOT VALID SQL;")},
			},
			pkgName:        "models",
			wantContains:   "failed to parse DDL",
			checkUntouched: true,
		},
		{
			name:           "filesystem read error",
			fSys:           failingFS{},
			pkgName:        "models",
			wantContains:   "failed to read SQL files",
			checkUntouched: true,
		},
		{
			name:           "invalid package name fails emitter",
			fSys:           fstest.MapFS{},
			pkgName:        "invalid package!",
			wantContains:   "failed to emit schemas",
			checkUntouched: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			outDir := t.TempDir()
			fSys := fstest.MapFS{
				"schema.sql": &fstest.MapFile{Data: []byte(tt.ddl)},
			}
			opts := generator.Options{
				PackageName: tt.pkgName,
				OutputDir:   outDir,
			}

			err := generator.Run(fSys, opts)
			require.NoError(t, err)

			entries, err := os.ReadDir(outDir)
			require.NoError(t, err)
			gotNames := make([]string, 0, len(entries))
			for _, entry := range entries {
				gotNames = append(gotNames, entry.Name())
			}
			assert.ElementsMatch(t, tt.files, gotNames)

			assertLineLength(t, outDir, tt.files)
			assertNoStructTags(t, filepath.Join(outDir, "models.go"))
			tt.verify(t, outDir)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			outDir := ""
			if !tt.emptyOutputDir {
				outDir = filepath.Join(t.TempDir(), "out")
			}
			opts := generator.Options{
				PackageName: tt.pkgName,
				OutputDir:   outDir,
			}

			err := generator.Run(tt.fSys, opts)
			require.Error(t, err)
			if tt.checkUntouched {
				assert.NoDirExists(t, outDir)
			}
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.ErrorContains(t, err, tt.wantContains)
		})
	}

	t.Run("empty filesystem generates boilerplate", func(t *testing.T) {
		t.Parallel()

		outDir := t.TempDir()
		err := generator.Run(fstest.MapFS{}, generator.Options{
			PackageName: "emptydb",
			OutputDir:   outDir,
		})
		require.NoError(t, err)
		assertLineLength(t, outDir, []string{
			"models.go", "mutator.go", "schema.go", "table.go",
			"hydrate.go", "dehydrate.go", "relations.go", "query.go",
		})
	})

	t.Run("multi-file alphabetical sql ordering", func(t *testing.T) {
		t.Parallel()

		outDir := t.TempDir()
		fSys := fstest.MapFS{
			"02_alter.sql": &fstest.MapFile{
				Data: []byte(
					`ALTER TABLE items ADD COLUMN title TEXT NOT NULL;`,
				),
			},
			"01_init.sql": &fstest.MapFile{
				Data: []byte(`CREATE TABLE items (id INT PRIMARY KEY);`),
			},
		}
		err := generator.Run(fSys, generator.Options{
			PackageName: "ordereddb",
			OutputDir:   outDir,
		})
		require.NoError(t, err)
		raw, err := os.ReadFile(filepath.Join(outDir, "models.go"))
		require.NoError(t, err)
		assert.Contains(t, string(raw), "Title string")
	})

	t.Run("blocked output dir fails directory creation", func(t *testing.T) {
		t.Parallel()

		blocker := filepath.Join(t.TempDir(), "blocker")
		err := os.WriteFile(blocker, []byte("x"), 0o644)
		require.NoError(t, err)

		err = generator.Run(fstest.MapFS{}, generator.Options{
			PackageName: "models",
			OutputDir:   filepath.Join(blocker, "models"),
		})
		require.Error(t, err)
		assert.ErrorContains(t, err, "failed to create output directory")
	})

	t.Run("blocked output file fails copy", func(t *testing.T) {
		t.Parallel()

		outDir := t.TempDir()
		err := os.MkdirAll(filepath.Join(outDir, "models.go"), 0o755)
		require.NoError(t, err)

		err = generator.Run(fstest.MapFS{}, generator.Options{
			PackageName: "models",
			OutputDir:   outDir,
		})
		require.Error(t, err)
		assert.ErrorContains(
			t, err, "failed to copy staged files to output directory",
		)
	})

	t.Run("removes stale enums.go when regenerated without enums", func(
		t *testing.T,
	) {
		t.Parallel()

		outDir := t.TempDir()
		withEnumFS := fstest.MapFS{
			"01_init.sql": &fstest.MapFile{
				Data: []byte(`
					CREATE TYPE status AS ENUM ('active');
					CREATE TABLE items (id BIGINT PRIMARY KEY, s status);
				`),
			},
		}
		err := generator.Run(withEnumFS, generator.Options{
			PackageName: "models",
			OutputDir:   outDir,
		})
		require.NoError(t, err)
		assert.FileExists(t, filepath.Join(outDir, "enums.go"))

		noEnumFS := fstest.MapFS{
			"01_init.sql": &fstest.MapFile{
				Data: []byte(`CREATE TABLE items (id BIGINT PRIMARY KEY);`),
			},
		}
		err = generator.Run(noEnumFS, generator.Options{
			PackageName: "models",
			OutputDir:   outDir,
		})
		require.NoError(t, err)
		assert.NoFileExists(t, filepath.Join(outDir, "enums.go"))
		raw, err := os.ReadFile(filepath.Join(outDir, "models.go"))
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "PublicStatus")
	})

	t.Run("stale enums.go removal failure returns error", func(t *testing.T) {
		t.Parallel()

		outDir := t.TempDir()
		staleDir := filepath.Join(outDir, "enums.go")
		require.NoError(t, os.MkdirAll(staleDir, 0o755))
		require.NoError(t, os.WriteFile(
			filepath.Join(staleDir, "keep"), []byte("x"), 0o644,
		))

		err := generator.Run(fstest.MapFS{}, generator.Options{
			PackageName: "models",
			OutputDir:   outDir,
		})
		require.Error(t, err)
		assert.ErrorContains(t, err, "failed to remove stale enums.go")
	})
}
