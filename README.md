<p align="center">
  <img src=".github/gopher.png" alt="Turbo Gopher" width="480" />
</p>

# scheme-generator-psql-go

## Introduction

`scheme-generator-psql-go` is a DDL-driven Go code generator for PostgreSQL. It parses SQL migration files in order and emits type-safe models, mutators, query builders, hydrators, and relationship bindings for [`scheme-runtime-psql-go`](https://github.com/uthereal/scheme-runtime-psql-go).

## Installation

Download a prebuilt binary from [GitHub Releases](https://github.com/uthereal/scheme-generator-psql-go/releases) or install with Go (requires Go 1.27 or later):

```bash
go install github.com/uthereal/scheme-generator-psql-go/cmd@latest
```

> Note: `go install .../cmd@latest` installs the binary as `cmd`; use a release binary or `go build -o scheme-generator-psql-go ./cmd` to name it `scheme-generator-psql-go`.

## Usage

### CLI

```bash
scheme-generator-psql-go \
  -dir ./migrations \
  -package mydb \
  -output ./internal/mydb
```

### Library (`pkg/generator`)

```go
err := generator.Run(os.DirFS("./migrations"), generator.Options{
	PackageName: "mydb",
	OutputDir:   "./internal/mydb",
})
```

| Flag | Description |
| --- | --- |
| `-dir` | Directory containing SQL migration files (read in alphabetical order) |
| `-package` | Go package name for generated files |
| `-output` | Destination directory for generated files |

## Features

- **DDL-driven**: parses standard PostgreSQL `CREATE`, `ALTER`, `DROP`, and `RENAME` statements with no custom schema DSL.
- **Migration replay**: replays numbered migrations in order to derive the final schema state.
- **Relation detection**: infers `BelongsTo`, `HasOne`, `HasMany`, and `BelongsToMany` from foreign keys and pivot tables.
- **Cross-schema & composite keys**: resolves foreign keys across PostgreSQL schemas and supports composite primary and foreign keys.
- **Enum types**: generates typed Go enums from `CREATE TYPE ... AS ENUM`.
- **Atomic writes**: stages generated output in a temporary directory before copying it into the output directory so broken DDL never leaves partial files, and removes stale `enums.go` when no enums remain.

## Generated files

| File | Contents |
| --- | --- |
| `models.go` | Model structs for each table |
| `mutator.go` | Insert and update payload structs |
| `schema.go` | Typed schema namespace and column references |
| `table.go` | Table metadata and column definitions |
| `hydrate.go` | Row scanner and hydration helpers |
| `dehydrate.go` | Mutator-to-SQL value extractors |
| `relations.go` | Runtime relationship bindings |
| `query.go` | Query builder constructors |
| `enums.go` | Go enum types and constants (when enums exist) |

## Testing

Unit tests run without Docker; integration tests in `example/` use `testcontainers-go` (Docker required):

```bash
go run ./cmd -dir ./example/migrations -package generated -output ./example/generated
gofmt -l .
go vet ./...
go test -count=1 -race ./...
```

## Security

If you discover a security vulnerability, report it privately through [GitHub's private vulnerability reporting](https://github.com/uthereal/scheme-generator-psql-go/security/advisories/new).

## License

`scheme-generator-psql-go` is open-sourced software licensed under the [MIT license](LICENSE).
