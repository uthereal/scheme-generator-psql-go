package parser_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/ast"
	"github.com/uthereal/scheme-generator-psql-go/internal/parser"
)

func TestParseDDL_Basic(t *testing.T) {
	t.Parallel()
	ddl := `
	CREATE SCHEMA security;
	CREATE TYPE security.user_role AS ENUM ('admin', 'member');

	CREATE TABLE security.accounts (
		id BIGSERIAL PRIMARY KEY,
		role security.user_role NOT NULL,
		email VARCHAR(255) UNIQUE,
		tags TEXT[],
		metadata JSONB NOT NULL DEFAULT '{}'
	);
	`

	state := parser.NewPostgresAccumulator()
	err := state.ParseDDL(ddl)
	require.NoError(t, err)

	require.Len(t, state.Schemas, 2)
	assert.Equal(t, "public", state.Schemas[0].Name)
	assert.Equal(t, "security", state.Schemas[1].Name)

	secSchema := state.Schemas[1]
	require.Contains(t, secSchema.Enums, "user_role")
	enum := secSchema.Enums["user_role"]
	assert.Equal(t, []string{"admin", "member"}, enum.Values)

	require.Contains(t, secSchema.Tables, "accounts")
	tbl := secSchema.Tables["accounts"]

	assert.Equal(t, "accounts", tbl.Name)
	assert.Equal(t, "security", tbl.Schema.Name)
	assert.Equal(t, secSchema, tbl.Schema)
	assert.Equal(t, []string{"id"}, ast.ColumnNames(tbl.PrimaryKey))

	assert.Len(t, tbl.Columns, 5)

	colID := tbl.Columns[0]
	assert.Equal(t, "id", colID.Name)
	assert.Equal(t, "bigserial", colID.Type)
	assert.False(t, colID.IsNullable)

	colRole := tbl.Columns[1]
	assert.Equal(t, "role", colRole.Name)
	assert.Equal(t, "user_role", colRole.Type)
	assert.Equal(t, ast.CustomEnum, colRole.CustomType)
	assert.Equal(t, "SecurityUserRole", colRole.ToModelType())
	assert.False(t, colRole.IsNullable)

	colEmail := tbl.Columns[2]
	assert.Equal(t, "email", colEmail.Name)
	assert.Equal(t, "varchar", colEmail.Type)
	assert.True(t, colEmail.IsNullable)

	colTags := tbl.Columns[3]
	assert.Equal(t, "tags", colTags.Name)
	assert.Equal(t, "text", colTags.Type)
	assert.True(t, colTags.IsArray)

	colMeta := tbl.Columns[4]
	assert.Equal(t, "metadata", colMeta.Name)
	assert.Equal(t, "jsonb", colMeta.Type)
	require.NotNil(t, colMeta.Default)
	assert.Equal(t, "default", *colMeta.Default)
}

func TestParseDDL_AlterTable(t *testing.T) {
	t.Parallel()
	ddl := `
	CREATE TABLE items (
		id INT,
		tenant_id INT,
		extra TEXT,
		status TEXT DEFAULT 'pending'
	);
	ALTER TABLE items ADD PRIMARY KEY (id, tenant_id);
	ALTER TABLE items DROP COLUMN extra;
	ALTER TABLE items ADD COLUMN note TEXT;
	ALTER TABLE items ALTER COLUMN note SET NOT NULL;
	ALTER TABLE items ALTER COLUMN status DROP DEFAULT;
	ALTER TABLE items ALTER COLUMN note TYPE VARCHAR(255);
	`

	state := parser.NewPostgresAccumulator()
	err := state.ParseDDL(ddl)
	require.NoError(t, err)

	require.Len(t, state.Schemas, 1)
	sc := state.Schemas[0]
	require.Contains(t, sc.Tables, "items")
	tbl := sc.Tables["items"]

	assert.Equal(
		t, []string{"id", "tenant_id"}, ast.ColumnNames(tbl.PrimaryKey),
	)
	require.Len(t, tbl.Columns, 4)
	assert.Equal(t, "id", tbl.Columns[0].Name)
	assert.Equal(t, "tenant_id", tbl.Columns[1].Name)
	assert.Equal(t, "status", tbl.Columns[2].Name)
	assert.Nil(t, tbl.Columns[2].Default)
	assert.Equal(t, "note", tbl.Columns[3].Name)
	assert.Equal(t, "varchar", tbl.Columns[3].Type)
	assert.False(t, tbl.Columns[3].IsNullable)
}

func TestParseDDL_Relations(t *testing.T) {
	t.Parallel()
	t.Run(
		"auto-detects 1:N BelongsTo and HasMany relations",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE TABLE users (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL
		);

		CREATE TABLE posts (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users(id),
			title TEXT NOT NULL
		);
		`

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.NoError(t, err)

			pubSchema := state.Schemas[0]
			usersTbl := pubSchema.Tables["users"]
			postsTbl := pubSchema.Tables["posts"]
			require.NotNil(t, usersTbl)
			require.NotNil(t, postsTbl)

			require.Len(t, usersTbl.HasMany, 1)
			assert.Equal(t, "Posts", usersTbl.HasMany[0].Name)
			assert.Equal(t, "PublicUser", usersTbl.HasMany[0].ParentModel)
			assert.Equal(t, "PublicPost", usersTbl.HasMany[0].ChildModel)
			assert.Equal(t, postsTbl, usersTbl.HasMany[0].ChildTable)

			require.Len(t, postsTbl.BelongsTo, 1)
			assert.Equal(t, "User", postsTbl.BelongsTo[0].Name)
			assert.Equal(t, "PublicPost", postsTbl.BelongsTo[0].ParentModel)
			assert.Equal(t, "PublicUser", postsTbl.BelongsTo[0].ChildModel)
			assert.Equal(t, usersTbl, postsTbl.BelongsTo[0].ChildTable)
		})

	t.Run(
		"auto-detects 1:1 HasOne and BelongsTo relations",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE TABLE users (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL
		);

		CREATE TABLE profiles (
			user_id BIGINT UNIQUE REFERENCES users(id),
			bio TEXT
		);
		`

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.NoError(t, err)

			pubSchema := state.Schemas[0]
			usersTbl := pubSchema.Tables["users"]
			profilesTbl := pubSchema.Tables["profiles"]
			require.NotNil(t, usersTbl)
			require.NotNil(t, profilesTbl)

			require.Len(t, usersTbl.HasOne, 1)
			assert.Equal(t, "PublicProfile", usersTbl.HasOne[0].Name)
			assert.Equal(t, "PublicUser", usersTbl.HasOne[0].ParentModel)
			assert.Equal(t, "PublicProfile", usersTbl.HasOne[0].ChildModel)
			assert.Equal(t, profilesTbl, usersTbl.HasOne[0].ChildTable)

			require.Len(t, profilesTbl.BelongsTo, 1)
			assert.Equal(t, "User", profilesTbl.BelongsTo[0].Name)
		})

	t.Run("auto-detects M:N BelongsToMany on pivot table", func(t *testing.T) {
		t.Parallel()
		ddl := `
		CREATE TABLE users (
			id BIGSERIAL PRIMARY KEY
		);

		CREATE TABLE groups (
			id BIGSERIAL PRIMARY KEY
		);

		CREATE TABLE user_groups (
			user_id BIGINT REFERENCES users(id),
			group_id BIGINT REFERENCES groups(id),
			PRIMARY KEY (user_id, group_id)
		);
		`

		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.NoError(t, err)

		pubSchema := state.Schemas[0]
		usersTbl := pubSchema.Tables["users"]
		groupsTbl := pubSchema.Tables["groups"]
		require.NotNil(t, usersTbl)
		require.NotNil(t, groupsTbl)

		require.Len(t, usersTbl.BelongsToMany, 1)
		assert.Equal(t, "Groups", usersTbl.BelongsToMany[0].FieldName)
		assert.Equal(t, "PublicUser", usersTbl.BelongsToMany[0].ParentModel)
		assert.Equal(t, "PublicGroup", usersTbl.BelongsToMany[0].ChildModel)
		assert.Equal(t, groupsTbl, usersTbl.BelongsToMany[0].ChildTable)

		require.Len(t, groupsTbl.BelongsToMany, 1)
		assert.Equal(t, "Users", groupsTbl.BelongsToMany[0].FieldName)
		assert.Equal(t, "PublicGroup", groupsTbl.BelongsToMany[0].ParentModel)
		assert.Equal(t, "PublicUser", groupsTbl.BelongsToMany[0].ChildModel)
		assert.Equal(t, usersTbl, groupsTbl.BelongsToMany[0].ChildTable)
	})

	t.Run("handles composite foreign key relations", func(t *testing.T) {
		t.Parallel()
		ddl := `
		CREATE TABLE parents (
			tenant_id INT,
			id INT,
			name VARCHAR(255),
			PRIMARY KEY (tenant_id, id)
		);

		CREATE TABLE children (
			id INT PRIMARY KEY,
			tenant_id INT,
			parent_id INT,
			FOREIGN KEY (tenant_id, parent_id)
				REFERENCES parents(tenant_id, id)
		);
		`

		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.NoError(t, err)

		pubSchema := state.Schemas[0]
		parentsTbl := pubSchema.Tables["parents"]
		childrenTbl := pubSchema.Tables["children"]
		require.NotNil(t, parentsTbl)
		require.NotNil(t, childrenTbl)

		require.Len(t, parentsTbl.HasMany, 1)
		assert.Equal(
			t, []string{"tenant_id", "parent_id"},
			ast.ColumnNames(parentsTbl.HasMany[0].ForeignKeyCols),
		)
		assert.Equal(
			t, []string{"tenant_id", "id"},
			ast.ColumnNames(parentsTbl.HasMany[0].LocalKeyCols),
		)
	})

	t.Run(
		"handles cross-schema relations and name disambiguation",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE SCHEMA auth;
		CREATE SCHEMA content;

		CREATE TABLE auth.users (
			id BIGSERIAL PRIMARY KEY,
			email TEXT NOT NULL
		);

		CREATE TABLE auth.tags (
			id BIGSERIAL PRIMARY KEY,
			name TEXT NOT NULL
		);

		CREATE TABLE content.tags (
			id BIGSERIAL PRIMARY KEY,
			label TEXT NOT NULL
		);

		CREATE TABLE content.posts (
			id BIGSERIAL PRIMARY KEY,
			author_id BIGINT NOT NULL REFERENCES auth.users(id),
			title TEXT NOT NULL
		);

		CREATE TABLE content.post_tags (
			post_id BIGINT NOT NULL REFERENCES content.posts(id),
			tag_id BIGINT NOT NULL REFERENCES content.tags(id),
			PRIMARY KEY (post_id, tag_id)
		);
		`

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.NoError(t, err)

			var authSchema *ast.Schema
			var contentSchema *ast.Schema
			for _, sc := range state.Schemas {
				if sc.Name == "auth" {
					authSchema = sc
				}
				if sc.Name == "content" {
					contentSchema = sc
				}
			}
			require.NotNil(t, authSchema)
			require.NotNil(t, contentSchema)

			authUsers := authSchema.Tables["users"]
			contentPosts := contentSchema.Tables["posts"]
			contentTags := contentSchema.Tables["tags"]
			require.NotNil(t, authUsers)
			require.NotNil(t, contentPosts)
			require.NotNil(t, contentTags)

			require.Len(t, authUsers.HasMany, 1)
			assert.Equal(t, "ContentPosts", authUsers.HasMany[0].Name)
			assert.Equal(t, contentPosts, authUsers.HasMany[0].ChildTable)

			require.Len(t, contentPosts.BelongsTo, 1)
			assert.Equal(t, "Author", contentPosts.BelongsTo[0].Name)
			assert.Equal(t, authUsers, contentPosts.BelongsTo[0].ChildTable)

			require.Len(t, contentPosts.BelongsToMany, 1)
			assert.Equal(t, "Tags", contentPosts.BelongsToMany[0].FieldName)
			assert.Equal(
				t, contentTags, contentPosts.BelongsToMany[0].ChildTable,
			)
		})

	t.Run(
		"handles custom FK suffixes and multiple FKs to same table",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE SCHEMA fleet;

		CREATE TABLE fleet.addresses (
			id UUID PRIMARY KEY NOT NULL,
			street TEXT NOT NULL
		);

		CREATE TABLE fleet.franchises (
			id UUID PRIMARY KEY NOT NULL,
			name VARCHAR(255) NOT NULL,
			address_billing_id UUID NOT NULL REFERENCES fleet.addresses (id),
			address_shipping_id UUID NOT NULL REFERENCES fleet.addresses (id)
		);
		`

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.NoError(t, err)

			var fleetSchema *ast.Schema
			for _, sc := range state.Schemas {
				if sc.Name == "fleet" {
					fleetSchema = sc
					break
				}
			}
			require.NotNil(t, fleetSchema)

			franchises := fleetSchema.Tables["franchises"]
			addresses := fleetSchema.Tables["addresses"]
			require.NotNil(t, franchises)
			require.NotNil(t, addresses)

			require.Len(t, franchises.BelongsTo, 2)
			assert.Equal(t, "AddressBilling", franchises.BelongsTo[0].FieldName)
			assert.Equal(t, "AddressBilling", franchises.BelongsTo[0].Name)
			assert.Equal(t, "FleetAddress", franchises.BelongsTo[0].ChildModel)
			assert.Equal(t, addresses, franchises.BelongsTo[0].ChildTable)

			assert.Equal(
				t, "AddressShipping", franchises.BelongsTo[1].FieldName,
			)
			assert.Equal(t, "AddressShipping", franchises.BelongsTo[1].Name)
			assert.Equal(t, "FleetAddress", franchises.BelongsTo[1].ChildModel)
			assert.Equal(t, addresses, franchises.BelongsTo[1].ChildTable)

			require.Len(t, addresses.HasMany, 2)
			assert.Equal(
				t, "AddressBillingFranchises", addresses.HasMany[0].FieldName,
			)
			assert.Equal(
				t, "AddressBillingFranchises", addresses.HasMany[0].Name,
			)
			assert.Equal(t, "FleetAddress", addresses.HasMany[0].ParentModel)
			assert.Equal(t, "FleetFranchise", addresses.HasMany[0].ChildModel)
			assert.Equal(t, franchises, addresses.HasMany[0].ChildTable)

			assert.Equal(
				t, "AddressShippingFranchises", addresses.HasMany[1].FieldName,
			)
			assert.Equal(
				t, "AddressShippingFranchises", addresses.HasMany[1].Name,
			)
			assert.Equal(t, "FleetAddress", addresses.HasMany[1].ParentModel)
			assert.Equal(t, "FleetFranchise", addresses.HasMany[1].ChildModel)
			assert.Equal(t, franchises, addresses.HasMany[1].ChildTable)
		})

	t.Run(
		"disambiguates HasMany and HasOne for multiple FKs per table pair",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE SCHEMA gateway;

		CREATE TABLE gateway.translations (
			id UUID PRIMARY KEY NOT NULL
		);

		CREATE TABLE gateway.maps (
			id UUID PRIMARY KEY NOT NULL,
			name_translation_id UUID NOT NULL
				REFERENCES gateway.translations (id)
		);

		CREATE TABLE gateway.heroes (
			id UUID PRIMARY KEY NOT NULL,
			name_translation_id UUID NOT NULL
				REFERENCES gateway.translations (id),
			title_translation_id UUID NOT NULL
				REFERENCES gateway.translations (id)
		);

		CREATE TABLE gateway.user_badges (
			id UUID PRIMARY KEY NOT NULL,
			primary_translation_id UUID UNIQUE
				REFERENCES gateway.translations (id),
			secondary_translation_id UUID UNIQUE
				REFERENCES gateway.translations (id)
		);
		`

			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.NoError(t, err)

			var gwSchema *ast.Schema
			for _, sc := range state.Schemas {
				if sc.Name == "gateway" {
					gwSchema = sc
					break
				}
			}
			require.NotNil(t, gwSchema)

			translations := gwSchema.Tables["translations"]
			require.NotNil(t, translations)

			hasManyNames := make([]string, len(translations.HasMany))
			for i, rel := range translations.HasMany {
				hasManyNames[i] = rel.FieldName
			}
			assert.ElementsMatch(
				t, []string{"Maps", "NameHeroes", "TitleHeroes"}, hasManyNames,
			)

			require.Len(t, translations.HasOne, 2)
			assert.Equal(
				t, "PrimaryGatewayUserBadge", translations.HasOne[0].FieldName,
			)
			assert.Equal(
				t, "SecondaryGatewayUserBadge",
				translations.HasOne[1].FieldName,
			)
		},
	)
}

func TestParseDDL_Rename(t *testing.T) {
	t.Parallel()
	ddl := `
	CREATE SCHEMA old_schema;
	CREATE TABLE old_schema.old_table (
		old_id BIGSERIAL PRIMARY KEY,
		val TEXT
	);
	CREATE TABLE old_schema.dependents (
		id BIGSERIAL PRIMARY KEY,
		target_id BIGINT REFERENCES old_schema.old_table(old_id)
	);

	ALTER SCHEMA old_schema RENAME TO new_schema;
	ALTER TABLE new_schema.old_table RENAME TO new_table;
	ALTER TABLE new_schema.new_table RENAME COLUMN old_id TO new_id;
	`

	state := parser.NewPostgresAccumulator()
	err := state.ParseDDL(ddl)
	require.NoError(t, err)

	var newSchema *ast.Schema
	for _, sc := range state.Schemas {
		if sc.Name == "new_schema" {
			newSchema = sc
			break
		}
	}
	require.NotNil(t, newSchema)
	require.Contains(t, newSchema.Tables, "new_table")
	require.Contains(t, newSchema.Tables, "dependents")

	newTbl := newSchema.Tables["new_table"]
	depTbl := newSchema.Tables["dependents"]

	assert.Equal(t, "new_id", newTbl.Columns[0].Name)
	assert.Equal(t, []string{"new_id"}, ast.ColumnNames(newTbl.PrimaryKey))

	require.Len(t, depTbl.ForeignKeys, 1)
	fk := depTbl.ForeignKeys[0]
	assert.Equal(t, newSchema, fk.RefSchema)
	assert.Equal(t, newTbl, fk.RefTable)
}

func TestParseDDL_Drop(t *testing.T) {
	t.Parallel()
	t.Run("drops tables and schemas correctly", func(t *testing.T) {
		t.Parallel()
		ddl := `
		CREATE SCHEMA temp_schema;
		CREATE TABLE temp_schema.t1 (id INT PRIMARY KEY);
		CREATE TABLE temp_schema.t2 (id INT PRIMARY KEY);
		DROP TABLE temp_schema.t1;
		`

		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.NoError(t, err)

		var tempSchema *ast.Schema
		for _, sc := range state.Schemas {
			if sc.Name == "temp_schema" {
				tempSchema = sc
				break
			}
		}
		require.NotNil(t, tempSchema)
		assert.NotContains(t, tempSchema.Tables, "t1")
		assert.Contains(t, tempSchema.Tables, "t2")
	})

	t.Run("drop schema removes schema", func(t *testing.T) {
		t.Parallel()
		ddl := `
		CREATE SCHEMA to_delete;
		DROP SCHEMA to_delete;
		`

		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.NoError(t, err)

		for _, sc := range state.Schemas {
			assert.NotEqual(t, "to_delete", sc.Name)
		}
	})
}

func TestParseDDL_StrictLookupErrors(t *testing.T) {
	t.Parallel()
	t.Run("Alter table in nonexistent schema", func(t *testing.T) {
		t.Parallel()
		ddl := `ALTER TABLE nonexistent_schema.items ADD COLUMN foo INT;`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.Error(t, err)
		assert.Contains(
			t, err.Error(), "schema 'nonexistent_schema' does not exist",
		)
	})

	t.Run("Create table in nonexistent schema", func(t *testing.T) {
		t.Parallel()
		ddl := `CREATE TABLE nonexistent_schema.items (id INT);`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.Error(t, err)
		assert.Contains(
			t, err.Error(), "schema 'nonexistent_schema' does not exist",
		)
	})

	t.Run("Drop table in nonexistent schema", func(t *testing.T) {
		t.Parallel()
		ddl := `DROP TABLE nonexistent_schema.items;`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.Error(t, err)
		assert.Contains(
			t, err.Error(), "table 'nonexistent_schema.items' does not exist",
		)
	})

	t.Run("Drop schema does not exist", func(t *testing.T) {
		t.Parallel()
		ddl := `DROP SCHEMA nonexistent_schema;`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.Error(t, err)
		assert.Contains(
			t, err.Error(), "schema 'nonexistent_schema' does not exist",
		)
	})

	t.Run("Drop schema IF EXISTS does not error", func(t *testing.T) {
		t.Parallel()
		ddl := `DROP SCHEMA IF EXISTS nonexistent_schema;`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.NoError(t, err)
	})
}

func TestParseDDL_CompoundSchemaStatements(t *testing.T) {
	t.Parallel()
	ddl := `
	CREATE SCHEMA app_schema
		CREATE TABLE users (id BIGSERIAL PRIMARY KEY, name TEXT)
		CREATE TABLE orders (id BIGSERIAL PRIMARY KEY, user_id BIGINT);
	`

	state := parser.NewPostgresAccumulator()
	err := state.ParseDDL(ddl)
	require.NoError(t, err)

	var appSchema *ast.Schema
	for _, sc := range state.Schemas {
		if sc.Name == "app_schema" {
			appSchema = sc
			break
		}
	}
	require.NotNil(t, appSchema)
	assert.Contains(t, appSchema.Tables, "users")
	assert.Contains(t, appSchema.Tables, "orders")
}

func TestParseDDL_RenameCollisions(t *testing.T) {
	t.Parallel()
	t.Run(
		"Rename schema into existing schema returns error",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE SCHEMA s1;
		CREATE SCHEMA s2;
		ALTER SCHEMA s1 RENAME TO s2;
		`
			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "schema 's2' already exists")
		})

	t.Run("Rename table into existing table returns error", func(t *testing.T) {
		t.Parallel()
		ddl := `
		CREATE TABLE t1 (id INT);
		CREATE TABLE t2 (id INT);
		ALTER TABLE t1 RENAME TO t2;
		`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "table 'public.t2' already exists")
	})

	t.Run(
		"Rename column into existing column returns error",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE TABLE c_table (c1 INT, c2 INT);
		ALTER TABLE c_table RENAME COLUMN c1 TO c2;
		`
			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.Error(t, err)
			assert.Contains(
				t, err.Error(),
				"column 'c2' already exists in table 'public.c_table'",
			)
		})

	t.Run("Rename type into existing type returns error", func(t *testing.T) {
		t.Parallel()
		ddl := `
		CREATE TYPE e1 AS ENUM ('a', 'b');
		CREATE TYPE e2 AS ENUM ('c', 'd');
		ALTER TYPE e1 RENAME TO e2;
		`
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(ddl)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "enum 'public.e2' already exists")
	})

	t.Run(
		"Move table to schema with existing table returns error",
		func(t *testing.T) {
			t.Parallel()
			ddl := `
		CREATE SCHEMA custom_sc;
		CREATE TABLE custom_sc.same_name (id INT);
		CREATE TABLE same_name (id INT);
		ALTER TABLE same_name SET SCHEMA custom_sc;
		`
			state := parser.NewPostgresAccumulator()
			err := state.ParseDDL(ddl)
			require.Error(t, err)
			assert.Contains(
				t, err.Error(), "table 'custom_sc.same_name' already exists",
			)
		})
}

func TestParseDDL_EnumResolution(t *testing.T) {
	t.Parallel()
	ddl := `
	CREATE SCHEMA nexus;
	CREATE TYPE nexus.franchise_inquiry_status AS ENUM (
		'pending',
		'contacted',
		'archived'
	);

	CREATE TABLE nexus.franchise_inquiries (
		id UUID PRIMARY KEY NOT NULL,
		name VARCHAR(255) NOT NULL,
		status nexus.franchise_inquiry_status NOT NULL DEFAULT 'pending',
		backup_status nexus.franchise_inquiry_status,
		all_statuses nexus.franchise_inquiry_status[] NOT NULL DEFAULT '{}'
	);
	`

	state := parser.NewPostgresAccumulator()
	err := state.ParseDDL(ddl)
	require.NoError(t, err)

	require.Len(t, state.Schemas, 2)
	nexusSc := state.Schemas[0]
	if nexusSc.Name != "nexus" {
		nexusSc = state.Schemas[1]
	}
	require.Equal(t, "nexus", nexusSc.Name)
	require.Contains(t, nexusSc.Tables, "franchise_inquiries")

	tbl := nexusSc.Tables["franchise_inquiries"]
	require.Len(t, tbl.Columns, 5)

	colStatus := tbl.Columns[2]
	assert.Equal(t, "status", colStatus.Name)
	assert.Equal(t, "franchise_inquiry_status", colStatus.Type)
	assert.Equal(t, ast.CustomEnum, colStatus.CustomType)
	assert.Equal(t, "NexusFranchiseInquiryStatus", colStatus.ToModelType())
	assert.Equal(
		t,
		"column.StringColumn[\n\t\t\t\t*NexusFranchiseInquiry,\n"+
			"\t\t\t\tNexusFranchiseInquiryStatus,\n\t\t\t]",
		colStatus.ToQueryColumnType("NexusFranchiseInquiry"),
	)

	colBackup := tbl.Columns[3]
	assert.Equal(t, "backup_status", colBackup.Name)
	assert.Equal(t, ast.CustomEnum, colBackup.CustomType)
	assert.Equal(t, "*NexusFranchiseInquiryStatus", colBackup.ToModelType())
	assert.Equal(
		t,
		"column.NullableStringColumn[\n\t\t\t\t*NexusFranchiseInquiry,\n"+
			"\t\t\t\tNexusFranchiseInquiryStatus,\n\t\t\t]",
		colBackup.ToQueryColumnType("NexusFranchiseInquiry"),
	)

	colAll := tbl.Columns[4]
	assert.Equal(t, "all_statuses", colAll.Name)
	assert.Equal(t, ast.CustomEnum, colAll.CustomType)
	assert.Equal(t, "[]NexusFranchiseInquiryStatus", colAll.ToModelType())
	assert.Equal(
		t,
		"column.ArrayColumn[\n\t\t\t\t*NexusFranchiseInquiry,\n"+
			"\t\t\t\tNexusFranchiseInquiryStatus,\n\t\t\t]",
		colAll.ToQueryColumnType("NexusFranchiseInquiry"),
	)
}

func TestParseDDL_LaravelDDL(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		ddl    string
		verify func(t *testing.T, state *parser.PostgresAccumulator)
	}{
		{
			name: "unique index and unique using index deduplicate cleanly",
			ddl: `
			CREATE TABLE users (
				id BIGSERIAL NOT NULL PRIMARY KEY
			);
			CREATE TABLE profiles (
				id BIGSERIAL NOT NULL PRIMARY KEY,
				user_id BIGINT NOT NULL
			);
			CREATE UNIQUE INDEX "profiles_user_id_unique"
				ON "profiles" USING btree ("user_id");
			ALTER TABLE "profiles"
				ADD CONSTRAINT "profiles_user_id_unique"
				UNIQUE USING INDEX "profiles_user_id_unique";
			ALTER TABLE "profiles"
				ADD CONSTRAINT "profiles_user_id_foreign"
				FOREIGN KEY ("user_id") REFERENCES "users" ("id")
				ON DELETE CASCADE;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				t.Helper()
				users := state.Schemas[0].Tables["users"]
				profiles := state.Schemas[0].Tables["profiles"]
				require.NotNil(t, users)
				require.NotNil(t, profiles)

				require.Len(t, profiles.UniqueConstraints, 1)
				assert.Equal(
					t, "profiles_user_id_unique",
					profiles.UniqueConstraints[0].Name,
				)
				assert.Equal(
					t, []string{"user_id"},
					profiles.UniqueConstraints[0].ColumnNames(),
				)
				require.Len(t, users.HasOne, 1)
				assert.Empty(t, users.HasMany)
			},
		},
		{
			name: "partial unique index does not create HasOne constraint",
			ddl: `
			CREATE TABLE users (id BIGSERIAL PRIMARY KEY);
			CREATE TABLE profiles (
				id BIGSERIAL PRIMARY KEY,
				user_id BIGINT NOT NULL REFERENCES users(id),
				deleted_at TIMESTAMP
			);
			CREATE UNIQUE INDEX profiles_active_uid_uq
				ON profiles (user_id) WHERE deleted_at IS NULL;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				t.Helper()
				users := state.Schemas[0].Tables["users"]
				profiles := state.Schemas[0].Tables["profiles"]
				assert.Empty(t, profiles.UniqueConstraints)
				assert.Empty(t, users.HasOne)
				assert.Len(t, users.HasMany, 1)
			},
		},
		{
			name: "drop primary, unique, foreign, check, and plain index",
			ddl: `
			CREATE TABLE users (
				id BIGSERIAL PRIMARY KEY,
				email VARCHAR(255) NOT NULL
			);
			ALTER TABLE "users"
				ADD CONSTRAINT "users_email_unique" UNIQUE ("email");
			CREATE TABLE posts (
				id BIGSERIAL PRIMARY KEY,
				user_id BIGINT NOT NULL,
				price INTEGER NOT NULL,
				CONSTRAINT "posts_price_check" CHECK (price >= 0)
			);
			ALTER TABLE "posts"
				ADD CONSTRAINT "posts_user_id_foreign"
				FOREIGN KEY ("user_id") REFERENCES "users" ("id");
			CREATE INDEX "posts_user_id_index" ON "posts" ("user_id");
			ALTER TABLE "posts" DROP CONSTRAINT "posts_pkey";
			ALTER TABLE "posts" DROP CONSTRAINT "posts_user_id_foreign";
			ALTER TABLE "posts" DROP CONSTRAINT "posts_price_check";
			ALTER TABLE "posts" DROP CONSTRAINT IF EXISTS "missing_chk";
			ALTER TABLE "users" DROP CONSTRAINT "users_email_unique";
			DROP INDEX "posts_user_id_index";
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				t.Helper()
				users := state.Schemas[0].Tables["users"]
				posts := state.Schemas[0].Tables["posts"]
				assert.Empty(t, users.UniqueConstraints)
				assert.Empty(t, posts.PrimaryKey)
				assert.Empty(t, posts.PrimaryKeyName)
				assert.Empty(t, posts.ForeignKeys)
			},
		},
		{
			name: "drop unique index via DROP INDEX and RENAME INDEX",
			ddl: `
			CREATE TABLE users (
				id BIGSERIAL PRIMARY KEY,
				email VARCHAR(255) NOT NULL
			);
			CREATE UNIQUE INDEX "users_email_unique"
				ON "users" ("email");
			ALTER INDEX "users_email_unique"
				RENAME TO "users_mail_unique";
			DROP INDEX "users_mail_unique";
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				t.Helper()
				users := state.Schemas[0].Tables["users"]
				assert.Empty(t, users.UniqueConstraints)
			},
		},
		{
			name: "drop column cascades across PK, FKs, and unique constraints",
			ddl: `
			CREATE TABLE users (id BIGSERIAL PRIMARY KEY);
			CREATE TABLE items (
				id BIGSERIAL NOT NULL,
				user_id BIGINT NOT NULL REFERENCES users(id),
				code VARCHAR(50) NOT NULL,
				PRIMARY KEY (id),
				UNIQUE (code)
			);
			ALTER TABLE "items"
				DROP COLUMN "id",
				DROP COLUMN "user_id",
				DROP COLUMN "code";
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				t.Helper()
				items := state.Schemas[0].Tables["items"]
				assert.Empty(t, items.Columns)
				assert.Empty(t, items.PrimaryKey)
				assert.Empty(t, items.PrimaryKeyName)
				assert.Empty(t, items.ForeignKeys)
				assert.Empty(t, items.UniqueConstraints)
			},
		},
		{
			name: "alter column type updates IsArray and resets CustomEnum",
			ddl: `
			CREATE TYPE item_status AS ENUM ('draft', 'live');
			CREATE TABLE items (
				id BIGSERIAL PRIMARY KEY,
				status item_status NOT NULL,
				tags TEXT[] NOT NULL,
				labels TEXT NOT NULL
			);
			ALTER TABLE "items"
				ALTER COLUMN "status" TYPE VARCHAR(255),
				DROP CONSTRAINT IF EXISTS "items_status_check",
				ALTER COLUMN "status" SET NOT NULL;
			ALTER TABLE "items" ALTER COLUMN "tags" TYPE TEXT;
			ALTER TABLE "items" ALTER COLUMN "labels" TYPE TEXT[];
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				t.Helper()
				items := state.Schemas[0].Tables["items"]
				require.Len(t, items.Columns, 4)

				statusCol := items.Columns[1]
				assert.Equal(t, "varchar", statusCol.Type)
				assert.Equal(t, ast.CustomNone, statusCol.CustomType)
				assert.Equal(t, "string", statusCol.ToModelType())

				tagsCol := items.Columns[2]
				assert.Equal(t, "text", tagsCol.Type)
				assert.False(t, tagsCol.IsArray)
				assert.Equal(t, "string", tagsCol.ToModelType())

				labelsCol := items.Columns[3]
				assert.Equal(t, "text", labelsCol.Type)
				assert.True(t, labelsCol.IsArray)
				assert.Equal(t, "[]string", labelsCol.ToModelType())
			},
		},
	}

	errTests := []struct {
		name        string
		ddl         string
		errContains string
	}{
		{
			name:        "create unique index on missing table returns error",
			ddl:         `CREATE UNIQUE INDEX idx_missing ON missing (email);`,
			errContains: "table 'public.missing' does not exist",
		},
		{
			name:        "drop index in missing schema returns error",
			ddl:         `DROP INDEX missing_schema.idx_one;`,
			errContains: "schema 'missing_schema' does not exist",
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

func TestParseDDL_DDLEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		ddl    string
		verify func(t *testing.T, state *parser.PostgresAccumulator)
	}{
		{
			name: "create table if not exists does not duplicate columns",
			ddl: `
			CREATE TABLE users (id BIGINT PRIMARY KEY, email TEXT NOT NULL);
			CREATE TABLE IF NOT EXISTS users (
				id BIGINT PRIMARY KEY,
				email TEXT NOT NULL
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				require.NotNil(t, pub)
				tbl := pub.Tables["users"]
				require.NotNil(t, tbl)
				assert.Len(t, tbl.Columns, 2)
				assert.Len(t, tbl.PrimaryKey, 1)
			},
		},
		{
			name: "cross-schema same-name enums resolve independently",
			ddl: `
			CREATE SCHEMA auth;
			CREATE SCHEMA billing;
			CREATE TYPE auth.status AS ENUM ('active');
			CREATE TYPE billing.status AS ENUM ('paid');
			CREATE TABLE auth.users (
				id BIGINT PRIMARY KEY,
				status auth.status NOT NULL
			);
			CREATE TABLE billing.invoices (
				id BIGINT PRIMARY KEY,
				status billing.status NOT NULL,
				user_status auth.status NOT NULL
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				authSc := findSchema(t, state, "auth")
				billSc := findSchema(t, state, "billing")
				require.NotNil(t, authSc)
				require.NotNil(t, billSc)
				assert.Equal(
					t, "AuthStatus",
					authSc.Tables["users"].Columns[1].ToModelType(),
				)
				assert.Equal(
					t, "BillingStatus",
					billSc.Tables["invoices"].Columns[1].ToModelType(),
				)
				assert.Equal(
					t, "AuthStatus",
					billSc.Tables["invoices"].Columns[2].ToModelType(),
				)
			},
		},
		{
			name: "alter type add, if not exists, rename value, and rename",
			ddl: `
			CREATE SCHEMA app;
			CREATE TYPE app.old_status AS ENUM ('draft', 'live');
			ALTER TYPE app.old_status ADD VALUE 'archived';
			ALTER TYPE app.old_status ADD VALUE IF NOT EXISTS 'archived';
			ALTER TYPE app.old_status RENAME VALUE 'live' TO 'published';
			ALTER TYPE app.old_status RENAME TO post_status;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				appSc := findSchema(t, state, "app")
				require.NotNil(t, appSc)
				assert.Nil(t, appSc.Enums["old_status"])
				enum := appSc.Enums["post_status"]
				require.NotNil(t, enum)
				assert.Equal(
					t, []string{"draft", "published", "archived"}, enum.Values,
				)
				assert.Equal(t, "AppPostStatus", enum.ToGoPascalName())
			},
		},
		{
			name: "drop type existing and if exists",
			ddl: `
			CREATE TYPE temp_enum AS ENUM ('a');
			DROP TYPE temp_enum;
			DROP TYPE IF EXISTS missing_enum;
			DROP TYPE IF EXISTS missing_schema.missing_enum;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				require.NotNil(t, pub)
				assert.Empty(t, pub.Enums)
			},
		},
		{
			name: "alter table set schema moves table and allows same schema",
			ddl: `
			CREATE SCHEMA archive;
			CREATE TABLE items (id BIGINT PRIMARY KEY);
			ALTER TABLE public.items SET SCHEMA public;
			ALTER TABLE public.items SET SCHEMA archive;
			ALTER TABLE IF EXISTS public.missing SET SCHEMA archive;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				arch := findSchema(t, state, "archive")
				assert.Nil(t, pub.Tables["items"])
				require.NotNil(t, arch.Tables["items"])
				assert.Equal(t, arch, arch.Tables["items"].Schema)
			},
		},
		{
			name: "alter column defaults, nullability, and if exists",
			ddl: `
			CREATE SCHEMA IF NOT EXISTS public;
			CREATE TABLE notes (
				id BIGINT PRIMARY KEY,
				body TEXT NULL
			);
			ALTER TABLE notes ALTER COLUMN body SET DEFAULT 'empty';
			ALTER TABLE notes ALTER COLUMN body SET NOT NULL;
			ALTER TABLE notes ALTER COLUMN body DROP NOT NULL;
			ALTER TABLE IF EXISTS missing_tbl ADD COLUMN x INT;
			DROP TABLE IF EXISTS missing_tbl;
			DROP INDEX IF EXISTS missing_schema.missing_idx;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				tbl := pub.Tables["notes"]
				require.NotNil(t, tbl)
				assert.False(t, tbl.Columns[0].IsNullable)
				assert.True(t, tbl.Columns[1].IsNullable)
				assert.NotNil(t, tbl.Columns[1].Default)
			},
		},
		{
			name: "table-level composite primary key sets columns non-nullable",
			ddl: `
			CREATE TABLE memberships (
				org_id BIGINT,
				user_id BIGINT,
				PRIMARY KEY (org_id, user_id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				tbl := pub.Tables["memberships"]
				require.NotNil(t, tbl)
				assert.False(t, tbl.Columns[0].IsNullable)
				assert.False(t, tbl.Columns[1].IsNullable)
			},
		},
		{
			name: "belongs to collision and pivot unique without pk",
			ddl: `
			CREATE TABLE users (id BIGINT PRIMARY KEY);
			CREATE TABLE tags (id BIGINT PRIMARY KEY);
			CREATE TABLE audits (
				id BIGINT PRIMARY KEY,
				user_id BIGINT REFERENCES users,
				user_uuid BIGINT REFERENCES users
			);
			CREATE TABLE user_tags (
				user_id BIGINT REFERENCES users (id),
				tag_id BIGINT REFERENCES tags (id),
				UNIQUE (user_id, tag_id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				audits := pub.Tables["audits"]
				require.Len(t, audits.BelongsTo, 2)
				assert.Equal(t, "User", audits.BelongsTo[0].FieldName)
				assert.Equal(t, "UserUserUUID", audits.BelongsTo[1].FieldName)
				require.Len(t, pub.Tables["users"].BelongsToMany, 1)
				require.Len(t, pub.Tables["tags"].BelongsToMany, 1)
			},
		},
	}

	errTests := []struct {
		name        string
		ddl         string
		errContains string
	}{
		{
			name:        "invalid sql syntax",
			ddl:         `NOT VALID SQL;`,
			errContains: "failed to parse DDL",
		},
		{
			name:        "duplicate schema",
			ddl:         `CREATE SCHEMA dup; CREATE SCHEMA dup;`,
			errContains: "schema 'dup' already exists",
		},
		{
			name:        "duplicate table",
			ddl:         `CREATE TABLE t (id INT); CREATE TABLE t (id INT);`,
			errContains: "table 'public.t' already exists",
		},
		{
			name:        "drop missing enum",
			ddl:         `DROP TYPE nonexistent;`,
			errContains: "enum 'public.nonexistent' does not exist",
		},
		{
			name:        "drop cast unsupported",
			ddl:         `DROP CAST (int AS text);`,
			errContains: "drop cast is not supported",
		},
		{
			name:        "alter enum missing schema",
			ddl:         `ALTER TYPE ghost.status ADD VALUE 'x';`,
			errContains: "schema 'ghost' does not exist",
		},
		{
			name:        "alter enum missing type",
			ddl:         `ALTER TYPE ghost ADD VALUE 'x';`,
			errContains: "enum 'public.ghost' does not exist",
		},
		{
			name: "alter enum rename missing value",
			ddl: `
			CREATE TYPE s AS ENUM ('a');
			ALTER TYPE s RENAME VALUE 'missing' TO 'b';
			`,
			errContains: "enum value 'missing' does not exist",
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

func TestParseDDL_SchemaAndConstraintEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		ddl    string
		verify func(t *testing.T, state *parser.PostgresAccumulator)
	}{
		{
			name: "forward fk before create table resolves without collision",
			ddl: `
			CREATE TABLE posts (
				id BIGINT PRIMARY KEY,
				user_id BIGINT REFERENCES app.users (id)
			);
			CREATE SCHEMA app;
			CREATE TABLE app.users (id BIGINT PRIMARY KEY);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				appSc := findSchema(t, state, "app")
				require.NotNil(t, appSc)
				users := appSc.Tables["users"]
				require.NotNil(t, users)
				require.Len(t, users.HasMany, 1)
				assert.Equal(t, "PublicPosts", users.HasMany[0].FieldName)
			},
		},
		{
			name: "alter table set schema preserves has many on moved table",
			ddl: `
			CREATE SCHEMA archive;
			CREATE TABLE users (id BIGINT PRIMARY KEY);
			CREATE TABLE posts (
				id BIGINT PRIMARY KEY,
				user_id BIGINT REFERENCES users (id)
			);
			ALTER TABLE public.users SET SCHEMA archive;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				arch := findSchema(t, state, "archive")
				require.NotNil(t, arch)
				users := arch.Tables["users"]
				require.NotNil(t, users)
				require.Len(t, users.HasMany, 1)
				assert.Equal(t, "PublicPosts", users.HasMany[0].FieldName)
			},
		},
		{
			name: "alter type rename and alter schema rename keep enum columns",
			ddl: `
			CREATE SCHEMA old_sc;
			CREATE TYPE old_sc.old_status AS ENUM ('ok');
			CREATE TABLE old_sc.items (
				id BIGINT PRIMARY KEY,
				s old_sc.old_status NOT NULL
			);
			ALTER TYPE old_sc.old_status RENAME TO new_status;
			ALTER SCHEMA old_sc RENAME TO new_sc;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				sc := findSchema(t, state, "new_sc")
				require.NotNil(t, sc)
				col := sc.Tables["items"].Columns[1]
				assert.Equal(t, ast.CustomEnum, col.CustomType)
				assert.Equal(t, "NewScNewStatus", col.ToModelType())
			},
		},
		{
			name: "alter type set schema moves enum and updates columns",
			ddl: `
			CREATE SCHEMA dst;
			CREATE TYPE status AS ENUM ('a');
			CREATE TABLE items (
				id BIGINT PRIMARY KEY,
				s public.status NOT NULL
			);
			ALTER TYPE public.status SET SCHEMA dst;
			ALTER VIEW IF EXISTS v SET SCHEMA dst;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				dst := findSchema(t, state, "dst")
				assert.Nil(t, pub.Enums["status"])
				require.NotNil(t, dst.Enums["status"])
				col := pub.Tables["items"].Columns[1]
				assert.Equal(t, ast.CustomEnum, col.CustomType)
				assert.Equal(t, "DstStatus", col.ToModelType())
			},
		},
		{
			name: "add column if not exists and drop composite pk column",
			ddl: `
			CREATE TABLE items (
				a BIGINT,
				b BIGINT,
				PRIMARY KEY (a, b)
			);
			ALTER TABLE items ADD COLUMN IF NOT EXISTS a BIGINT;
			ALTER TABLE items DROP COLUMN a;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				tbl := findSchema(t, state, "public").Tables["items"]
				assert.Len(t, tbl.Columns, 1)
				assert.Empty(t, tbl.PrimaryKey)
				assert.Empty(t, tbl.PrimaryKeyName)
			},
		},
		{
			name: "children table pluralizes cleanly without double s",
			ddl: `
			CREATE TABLE parents (id BIGINT PRIMARY KEY);
			CREATE TABLE children (
				id BIGINT PRIMARY KEY,
				parent_id BIGINT REFERENCES parents (id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				parents := findSchema(t, state, "public").Tables["parents"]
				require.Len(t, parents.HasMany, 1)
				assert.Equal(t, "Children", parents.HasMany[0].FieldName)
			},
		},
		{
			name: "pk based has one, unnamed unique index, and enum fallbacks",
			ddl: `
			CREATE TYPE shared_status AS ENUM ('on');
			CREATE SCHEMA app;
			CREATE TABLE app.users (
				id BIGINT PRIMARY KEY,
				status shared_status NOT NULL,
				email TEXT
			);
			CREATE UNIQUE INDEX ON app.users (email);
			CREATE UNIQUE INDEX ON app.users (lower(email));
			CREATE TABLE app.profiles (
				user_id BIGINT PRIMARY KEY REFERENCES app.users (id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				appSc := findSchema(t, state, "app")
				users := appSc.Tables["users"]
				assert.Equal(
					t, "PublicSharedStatus", users.Columns[1].ToModelType(),
				)
				require.Len(t, users.UniqueConstraints, 1)
				require.Len(t, users.HasOne, 1)
			},
		},
	}

	errTests := []struct {
		name        string
		ddl         string
		errContains string
	}{
		{
			name: "duplicate column on add column errors",
			ddl: `
			CREATE TABLE t (id BIGINT PRIMARY KEY);
			ALTER TABLE t ADD COLUMN id BIGINT;
			`,
			errContains: "column 'id' already exists",
		},
		{
			name: "drop not null on pk column errors",
			ddl: `
			CREATE TABLE t (id BIGINT PRIMARY KEY);
			ALTER TABLE t ALTER COLUMN id DROP NOT NULL;
			`,
			errContains: "is in a primary key",
		},
		{
			name: "duplicate create type errors",
			ddl: `
			CREATE TYPE s AS ENUM ('a');
			CREATE TYPE s AS ENUM ('b');
			`,
			errContains: "enum 'public.s' already exists",
		},
		{
			name: "duplicate alter type add value without if not exists errors",
			ddl: `
			CREATE TYPE s AS ENUM ('a');
			ALTER TYPE s ADD VALUE 'a';
			`,
			errContains: "enum value 'a' already exists",
		},
		{
			name:        "create enum in missing schema errors",
			ddl:         `CREATE TYPE ghost.s AS ENUM ('a');`,
			errContains: "schema 'ghost' does not exist",
		},
		{
			name:        "drop enum in missing schema errors",
			ddl:         `DROP TYPE ghost.s;`,
			errContains: "enum 'ghost.s' does not exist",
		},
		{
			name:        "duplicate column in create table errors",
			ddl:         `CREATE TABLE dup (id INT, id TEXT);`,
			errContains: "column 'id' already exists",
		},
		{
			name: "duplicate primary key errors",
			ddl: `
			CREATE TABLE t (id INT PRIMARY KEY);
			ALTER TABLE t ADD PRIMARY KEY (id);
			`,
			errContains: "multiple primary keys",
		},
		{
			name: "drop missing column without if exists errors",
			ddl: `
			CREATE TABLE t (id INT PRIMARY KEY);
			ALTER TABLE t DROP COLUMN missing;
			`,
			errContains: "column 'missing' does not exist",
		},
		{
			name: "alter missing column nullability errors",
			ddl: `
			CREATE TABLE t (id INT PRIMARY KEY);
			ALTER TABLE t ALTER COLUMN missing SET NOT NULL;
			`,
			errContains: "column 'missing' does not exist",
		},
		{
			name: "rename enum value to existing value errors",
			ddl: `
			CREATE TYPE s AS ENUM ('a', 'b');
			ALTER TYPE s RENAME VALUE 'a' TO 'b';
			`,
			errContains: "enum value 'b' already exists",
		},
		{
			name: "add enum value before missing neighbor errors",
			ddl: `
			CREATE TYPE s AS ENUM ('a');
			ALTER TYPE s ADD VALUE 'b' BEFORE 'missing';
			`,
			errContains: "enum value 'missing' does not exist",
		},
		{
			name: "create unique index on missing column errors",
			ddl: `
			CREATE TABLE t (id INT PRIMARY KEY);
			CREATE UNIQUE INDEX idx_t_missing ON t (missing);
			`,
			errContains: "column 'missing' does not exist",
		},
		{
			name: "rename missing column to existing column reports missing",
			ddl: `
			CREATE TABLE t (id INT PRIMARY KEY, name TEXT);
			ALTER TABLE t RENAME COLUMN missing TO name;
			`,
			errContains: "column 'missing' does not exist",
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

func TestPostgresAccumulator_ParseDDL(t *testing.T) {
	t.Parallel()

	t.Run("repeated ParseDDL clears enum after DROP TYPE", func(t *testing.T) {
		t.Parallel()
		state := parser.NewPostgresAccumulator()
		err := state.ParseDDL(`
			CREATE TYPE status AS ENUM ('a');
			CREATE TABLE items (id INT PRIMARY KEY, s status);
		`)
		require.NoError(t, err)
		pub := findSchema(t, state, "public")
		col := pub.Tables["items"].Columns[1]
		require.Equal(t, ast.CustomEnum, col.CustomType)

		err = state.ParseDDL(`DROP TYPE status;`)
		require.NoError(t, err)
		assert.Equal(t, ast.CustomNone, col.CustomType)
		assert.Nil(t, col.Enum)
	})

	tests := []struct {
		name   string
		ddl    string
		verify func(t *testing.T, state *parser.PostgresAccumulator)
	}{
		{
			name: "non-table alter statements are skipped",
			ddl: `
			CREATE TABLE items (id INT PRIMARY KEY);
			ALTER VIEW v_items OWNER TO postgres;
			ALTER SEQUENCE s_items OWNER TO postgres;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				assert.Contains(t, pub.Tables, "items")
			},
		},
		{
			name: "table level primary key declared before columns",
			ddl: `
			CREATE TABLE items (
				PRIMARY KEY (id),
				UNIQUE (code),
				id INT,
				code TEXT
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				tbl := findSchema(t, state, "public").Tables["items"]
				require.Len(t, tbl.PrimaryKey, 1)
				assert.Equal(t, "id", tbl.PrimaryKey[0].Name)
				assert.False(t, tbl.Columns[0].IsNullable)
				require.Len(t, tbl.UniqueConstraints, 1)
				assert.Equal(
					t, []string{"code"}, tbl.UniqueConstraints[0].ColumnNames(),
				)
			},
		},
		{
			name: "rename constraint updates primary key and drops cleanly",
			ddl: `
			CREATE TABLE items (
				id INT,
				CONSTRAINT pk_old PRIMARY KEY (id)
			);
			ALTER TABLE items RENAME CONSTRAINT pk_old TO pk_new;
			ALTER TABLE items DROP CONSTRAINT pk_new;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				tbl := findSchema(t, state, "public").Tables["items"]
				assert.Empty(t, tbl.PrimaryKey)
				assert.Empty(t, tbl.PrimaryKeyName)
			},
		},
		{
			name: "alter type add value before and after neighbor",
			ddl: `
			CREATE TYPE state AS ENUM ('open', 'closed');
			ALTER TYPE state ADD VALUE 'pending' BEFORE 'closed';
			ALTER TYPE state ADD VALUE 'archived' AFTER 'closed';
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				enum := findSchema(t, state, "public").Enums["state"]
				require.NotNil(t, enum)
				assert.Equal(
					t, []string{"open", "pending", "closed", "archived"},
					enum.Values,
				)
			},
		},
		{
			name: "alter type set schema updates unqualified column refs",
			ddl: `
			CREATE SCHEMA dst;
			CREATE TYPE status AS ENUM ('a', 'b');
			CREATE TABLE items (id INT PRIMARY KEY, s status);
			ALTER TYPE status SET SCHEMA dst;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				col := findSchema(t, state, "public").Tables["items"].Columns[1]
				assert.Equal(t, "dst", col.TypeSchema)
				assert.Equal(t, ast.CustomEnum, col.CustomType)
				require.NotNil(t, col.Enum)
				assert.Equal(t, "DstStatus", col.Enum.ToGoPascalName())
			},
		},
		{
			name: "rename public enum updates unqualified ref in another schema",
			ddl: `
			CREATE SCHEMA app;
			CREATE TYPE status AS ENUM ('a');
			CREATE TABLE app.items (id INT PRIMARY KEY, s status);
			ALTER TYPE public.status RENAME TO item_status;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				col := findSchema(t, state, "app").Tables["items"].Columns[1]
				assert.Equal(t, "item_status", col.Type)
				assert.Equal(t, ast.CustomEnum, col.CustomType)
			},
		},
		{
			name: "alter table if exists missing schema set schema",
			ddl: `
			CREATE SCHEMA dst;
			ALTER TABLE IF EXISTS ghost.items SET SCHEMA dst;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				assert.Empty(t, findSchema(t, state, "dst").Tables)
			},
		},
		{
			name: "primary key using index promotes unique index",
			ddl: `
			CREATE TABLE items (id INT NOT NULL);
			CREATE UNIQUE INDEX items_id_idx ON items (id);
			ALTER TABLE items ADD CONSTRAINT items_pkey
				PRIMARY KEY USING INDEX items_id_idx;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				tbl := findSchema(t, state, "public").Tables["items"]
				assert.Equal(t, []string{"id"}, tbl.PrimaryKeyColumnNames())
				assert.Equal(t, "items_pkey", tbl.PrimaryKeyName)
			},
		},
		{
			name: "create schema authorization propagates schema to child table",
			ddl: `
			CREATE SCHEMA AUTHORIZATION app_owner
				CREATE TABLE users (id INT PRIMARY KEY);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				sc := findSchema(t, state, "app_owner")
				assert.Contains(t, sc.Tables, "users")
				assert.NotContains(
					t, findSchema(t, state, "public").Tables, "users",
				)
			},
		},
		{
			name: "drop referenced column removes inbound fk on child table",
			ddl: `
			CREATE TABLE parents (id INT PRIMARY KEY, code TEXT UNIQUE);
			CREATE TABLE children (
				id INT PRIMARY KEY,
				parent_code TEXT REFERENCES parents(code)
			);
			ALTER TABLE parents DROP COLUMN code;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				assert.Empty(t, pub.Tables["children"].ForeignKeys)
				assert.Empty(t, pub.Tables["children"].BelongsTo)
				assert.Empty(t, pub.Tables["parents"].HasMany)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state := mustParseDDL(t, tt.ddl)
			tt.verify(t, state)
		})
	}
}
