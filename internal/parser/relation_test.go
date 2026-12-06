package parser_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/scheme-generator-psql-go/internal/parser"
)

func TestBuildRelations_EdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		ddl    string
		verify func(t *testing.T, state *parser.PostgresAccumulator)
	}{
		{
			name: "self referencing pivot table disambiguates field names",
			ddl: `
			CREATE TABLE users (id INT PRIMARY KEY);
			CREATE TABLE user_follows (
				follower_id INT REFERENCES users(id),
				followee_id INT REFERENCES users(id),
				PRIMARY KEY (follower_id, followee_id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				users := findSchema(t, state, "public").Tables["users"]
				require.Len(t, users.BelongsToMany, 2)
				names := []string{
					users.BelongsToMany[0].FieldName,
					users.BelongsToMany[1].FieldName,
				}
				assert.ElementsMatch(
					t, []string{"FolloweeUsers", "FollowerUsers"}, names,
				)
			},
		},
		{
			name: "multi tenant table with composite pk and unrelated fks is not pivot",
			ddl: `
			CREATE TABLE users (id INT PRIMARY KEY);
			CREATE TABLE categories (id INT PRIMARY KEY);
			CREATE TABLE items (
				tenant_id INT,
				id INT,
				user_id INT REFERENCES users(id),
				category_id INT REFERENCES categories(id),
				PRIMARY KEY (tenant_id, id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				assert.Empty(t, pub.Tables["users"].BelongsToMany)
				assert.Len(t, pub.Tables["items"].BelongsTo, 2)
				assert.Len(t, pub.Tables["users"].HasMany, 1)
			},
		},
		{
			name: "cross schema has many collision disambiguates with schema",
			ddl: `
			CREATE SCHEMA auth;
			CREATE SCHEMA blog;
			CREATE TABLE users (id INT PRIMARY KEY);
			CREATE TABLE auth.posts (
				id INT PRIMARY KEY,
				user_id INT REFERENCES public.users(id)
			);
			CREATE TABLE blog.posts (
				id INT PRIMARY KEY,
				user_id INT REFERENCES public.users(id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				users := findSchema(t, state, "public").Tables["users"]
				require.Len(t, users.HasMany, 2)
				assert.NotEqual(
					t, users.HasMany[0].FieldName, users.HasMany[1].FieldName,
				)
			},
		},
		{
			name: "same table colliding fk prefixes disambiguate has many",
			ddl: `
			CREATE TABLE users (id INT PRIMARY KEY);
			CREATE TABLE audits (
				id INT PRIMARY KEY,
				user_id INT REFERENCES users(id),
				user_uuid INT REFERENCES users(id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				users := findSchema(t, state, "public").Tables["users"]
				require.Len(t, users.HasMany, 2)
				assert.NotEqual(
					t, users.HasMany[0].FieldName, users.HasMany[1].FieldName,
				)
			},
		},
		{
			name: "dropping table referenced by pivot cleans dangling fk",
			ddl: `
			CREATE TABLE users (id INT PRIMARY KEY);
			CREATE TABLE roles (id INT PRIMARY KEY);
			CREATE TABLE user_roles (
				user_id INT REFERENCES users(id),
				role_id INT REFERENCES roles(id),
				PRIMARY KEY (user_id, role_id)
			);
			DROP TABLE roles;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				pub := findSchema(t, state, "public")
				assert.Empty(t, pub.Tables["users"].BelongsToMany)
				assert.Len(t, pub.Tables["user_roles"].ForeignKeys, 1)
			},
		},
		{
			name: "forward fk survives target table rename and set schema",
			ddl: `
			CREATE SCHEMA archive;
			CREATE TABLE posts (
				id INT PRIMARY KEY,
				author_id INT REFERENCES authors(id)
			);
			CREATE TABLE authors (id INT PRIMARY KEY);
			ALTER TABLE authors RENAME TO writers;
			ALTER TABLE writers SET SCHEMA archive;
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				writers := findSchema(t, state, "archive").Tables["writers"]
				require.NotNil(t, writers)
				require.Len(t, writers.HasMany, 1)
				assert.Equal(t, "Posts", writers.HasMany[0].FieldName)
			},
		},
		{
			name: "composite unique in reverse order still detected as has one",
			ddl: `
			CREATE TABLE parents (a INT, b INT, PRIMARY KEY (a, b));
			CREATE TABLE children (
				id INT PRIMARY KEY,
				a INT,
				b INT,
				UNIQUE (b, a),
				FOREIGN KEY (a, b) REFERENCES parents(a, b)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				parents := findSchema(t, state, "public").Tables["parents"]
				assert.Len(t, parents.HasOne, 1)
				assert.Empty(t, parents.HasMany)
			},
		},
		{
			name: "qualified fk to missing schema does not bind unrelated schema",
			ddl: `
			CREATE SCHEMA alpha;
			CREATE SCHEMA beta;
			CREATE TABLE alpha.users (id INT PRIMARY KEY);
			CREATE TABLE posts (
				id INT PRIMARY KEY,
				user_id INT REFERENCES beta.users(id)
			);
			`,
			verify: func(t *testing.T, state *parser.PostgresAccumulator) {
				alphaUsers := findSchema(t, state, "alpha").Tables["users"]
				assert.Empty(t, alphaUsers.HasMany)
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
