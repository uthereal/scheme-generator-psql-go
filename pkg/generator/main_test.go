package generator_test

import (
	"errors"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// failingFS is a test fs.FS that always returns an error from Open.
type failingFS struct{}

// testDDL exercises core PostgreSQL data types and relations.
const testDDL = `
CREATE DATABASE test_db;

CREATE TYPE user_status AS ENUM ('active', 'inactive');

CREATE TABLE users (
	id BIGSERIAL PRIMARY KEY,
	status user_status NOT NULL,
	email VARCHAR(255) NOT NULL UNIQUE,
	preferences JSONB
);

CREATE TABLE profiles (
	user_id BIGINT UNIQUE REFERENCES users(id),
	bio TEXT,
	location POINT
);

CREATE TABLE posts (
	id SERIAL PRIMARY KEY,
	author_id BIGINT NOT NULL REFERENCES users(id),
	title VARCHAR(255) NOT NULL
);

CREATE TABLE groups (
	id UUID PRIMARY KEY,
	name VARCHAR(255) NOT NULL
);

CREATE TABLE user_groups (
	user_id BIGINT REFERENCES users(id),
	group_id UUID REFERENCES groups(id),
	PRIMARY KEY (user_id, group_id)
);

CREATE TABLE devices (
	id UUID PRIMARY KEY,
	ip_address INET NOT NULL,
	optional_ip INET,
	subnet CIDR NOT NULL,
	optional_subnet CIDR,
	mac_addr MACADDR NOT NULL,
	optional_mac MACADDR,
	log_seq PG_LSN,
	flags VARBIT(8),
	active_interval INTERVAL
);
`

// compositeDDL exercises composite primary and foreign keys.
const compositeDDL = `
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
	FOREIGN KEY (tenant_id, parent_id) REFERENCES parents(tenant_id, id)
);
`

// nexusDDL exercises non-public schema naming and unique index detection.
const nexusDDL = `
CREATE SCHEMA IF NOT EXISTS nexus;

CREATE TABLE IF NOT EXISTS nexus.users
(
    id                        UUID PRIMARY KEY NOT NULL DEFAULT uuidv7(),
    name                      VARCHAR(255)     NOT NULL,
    email                     VARCHAR(255)     NOT NULL,
    password                  VARCHAR(255)     NOT NULL,
    two_factor_secret         VARCHAR(512),
    two_factor_recovery_codes VARCHAR(128)[],
    created_at                TIMESTAMPTZ(6) NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ(6) NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX uq_b36ae3d17c33fcb518047247480b2e31
    ON nexus.users (email);
`

// franchiseInquiriesDDL exercises custom schema enum resolution.
const franchiseInquiriesDDL = `
CREATE SCHEMA IF NOT EXISTS nexus;

CREATE TYPE nexus.franchise_inquiry_status AS ENUM (
	'pending',
	'contacted',
	'archived'
);

CREATE TABLE IF NOT EXISTS nexus.franchise_inquiries
(
    id         UUID PRIMARY KEY         NOT NULL,
    name       VARCHAR(255)             NOT NULL,
    email      VARCHAR(255)             NOT NULL,
    phone      VARCHAR(50)              NOT NULL,
    message    TEXT                     NOT NULL,
    status     nexus.franchise_inquiry_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ(6)           NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ(6)           NOT NULL DEFAULT NOW()
);
`

// fleetDDL exercises multiple foreign keys to the same target table.
const fleetDDL = `
CREATE SCHEMA IF NOT EXISTS fleet;

CREATE TABLE IF NOT EXISTS fleet.addresses
(
    id     UUID PRIMARY KEY NOT NULL DEFAULT uuidv7(),
    street VARCHAR(255)     NOT NULL
);

CREATE TABLE IF NOT EXISTS fleet.franchises
(
    id                 UUID PRIMARY KEY NOT NULL DEFAULT uuidv7(),
    name               VARCHAR(255)     NOT NULL UNIQUE,
    address_billing_id UUID NOT NULL REFERENCES fleet.addresses (id)
);
`

// laravelDDL exercises go.laravel.com/db PostgreSQL Blueprint DDL output.
const laravelDDL = `
create table "users" (
	"id" bigserial not null primary key,
	"email" varchar(255) not null,
	"status" varchar(255) check ("status" in ('pending', 'active')) not null,
	"created_at" timestamp(6) without time zone null,
	"updated_at" timestamp(6) without time zone null
);
create unique index "users_email_unique"
	on "users" using btree ("email");
alter table "users" add constraint "users_email_unique"
	unique using index "users_email_unique";
comment on table "users" is 'Application users';

create table "posts" (
	"id" bigserial not null primary key,
	"user_id" bigint not null,
	"title" varchar(255) not null,
	"legacy_note" text null
);
alter table "posts" add constraint "posts_user_id_foreign"
	foreign key ("user_id") references "users" ("id") on delete cascade;
create index "posts_user_id_index" on "posts" ("user_id");

alter table "users"
	alter column "status" type varchar(64),
	drop constraint if exists "users_status_check",
	alter column "status" set not null;
alter table "posts" drop column "legacy_note";
`

// Open always fails to exercise filesystem read error handling.
func (failingFS) Open(_ string) (fs.File, error) {
	return nil, errors.New("boom")
}

// assertLineLength verifies generated files are gofmt-clean and satisfy the
// 80-column limit (counting tabs as 4 visual columns).
func assertLineLength(t *testing.T, dir string, files []string) {
	t.Helper()

	for _, f := range files {
		p := filepath.Join(dir, f)
		require.FileExists(t, p)

		b, err := os.ReadFile(p)
		require.NoError(t, err)

		formatted, err := format.Source(b)
		require.NoError(t, err)
		assert.Equal(
			t, string(formatted), string(b),
			"File %s is not gofmt-formatted", f,
		)

		lineNo := 0
		for line := range strings.Lines(string(b)) {
			lineNo++
			clean := strings.TrimRight(line, "\r\n")
			expanded := strings.ReplaceAll(clean, "\t", "    ")
			assert.LessOrEqual(
				t, utf8.RuneCountInString(expanded), 80,
				"Line %d in %s exceeds 80 cols: %q", lineNo, f, clean,
			)
		}
	}
}

// assertNoStructTags parses modelsPath and verifies generated model structs
// contain no struct tags.
func assertNoStructTags(t *testing.T, modelsPath string) {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, modelsPath, nil, parser.AllErrors)
	require.NoError(t, err)

	ast.Inspect(file, func(n ast.Node) bool {
		st, ok := n.(*ast.StructType)
		if !ok || st.Fields == nil {
			return true
		}
		for _, field := range st.Fields.List {
			assert.Nil(t, field.Tag, "unexpected struct tag on generated model")
		}
		return true
	})
}
