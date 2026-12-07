# Queries

SQL that
[sqlc](https://docs.sqlc.dev/en/latest/tutorials/getting-started-postgresql.html#schema-and-queries)
turns into Go in [dbqueries](../dbqueries), one `<file>.sql.go` per file here.
Steps for adding one: [Add a query](../README.md#add-a-query).

## Annotations

The `:<kind>` after `-- name: <Name>` sets what the Go function returns. The
ones in use:

| Annotation | Go returns |
| --- | --- |
| `:one` | `(Row, error)`; the column's type for one column |
| `:many` | `([]Row, error)`; a slice of the column's type for one column |
| `:exec` | `error` |
| `:execrows` | `(int64, error)`: the number of rows affected |

All annotations:
[query annotations](https://docs.sqlc.dev/en/latest/reference/query-annotations.html).

## Parameters

All three styles are in use. One parameter becomes a plain argument; more
become a `<Name>Params` struct.

| Style | Go name |
| --- | --- |
| `$1` | usually the column it is compared with; else `Column1` |
| `@name` or `sqlc.arg(name)` | `name` |
| `sqlc.narg(name)` | `name`, nullable: a pointer (see below) |

Nullable parameters and columns become pointers because of
`emit_pointers_for_null_types` in [sqlc.yml](../../../sqlc.yml). More:
[named parameters](https://docs.sqlc.dev/en/latest/howto/named_parameters.html).

> [!NOTE]
> A comment right above `-- name:` becomes the doc comment of the generated
> function.
