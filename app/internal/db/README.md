# Database

PostgreSQL through [pgx/v5](https://github.com/jackc/pgx).
[sqlc](https://docs.sqlc.dev/en/latest/howto/generate.html) writes the Go code
for the queries, and our own runner applies the schema.

| Path | What |
| --- | --- |
| [migrations/](migrations) | numbered up/down SQL pairs: the schema, also read by sqlc |
| [queries/](queries) | SQL that sqlc turns into Go, see [its README](queries/README.md) |
| [dbqueries/](dbqueries) | sqlc output; never edit it, regenerate it |
| [migrations.go](migrations.go) | applies the migrations when the server starts |
| [testlock.go](testlock.go) | `TestPool` and `LockTestDB` for DB tests |
| [sqlc.yml](../../sqlc.yml) | sqlc settings |

How sqlc reads the migrations:
[Handling SQL migrations](https://docs.sqlc.dev/en/latest/howto/ddl.html#handling-sql-migrations).

## Add a query

1. Write it under `-- name: <Name> :one` (or `:many`, `:exec`, …) in
   `queries/<area>.sql`; a comment right above that line becomes the Go doc
   comment
2. Run `sqlc generate` from `app/`, or `task generate`
3. Call it from `internal/services` through `dbqueries`

## Change the schema

1. Add the next pair: `NNNNN_name.up.sql` and `NNNNN_name.down.sql`
2. Run `sqlc generate`, so the Go types follow the schema
3. Restart the server: it migrates on start

Numbers start at `00001` with no gaps, and every number needs both files, or
the server will not start.

> [!IMPORTANT]
> A committed migration never changes, because production has already run it:
> a new change gets a new pair.
> A migration that is not committed yet can still be edited. Roll it back by
> hand first, in the dev database and in `rm_test_db`: drop its objects and set
> `migration_version` to the previous number.

## How migrations run

`MigrateToLatest` runs from [cmd/server/main.go](../../cmd/server/main.go).

- One row in the `migration_version` table holds the current number.
- It holds a Postgres advisory lock, so processes that start together migrate
  one after another.
- Each file runs in one transaction with its version bump, so a failing file
  changes nothing.
- A database newer than the build stops the server: run the newer build, or
  restore the dump made before the upgrade
  ([deploy/README.md](../../../deploy/README.md#rollback)).

## Tests

DB tests run only when `TEST_POSTGRES_DB` names a throwaway database, such as
`rm_test_db`; never the dev database, because the migration test drops all
tables.

- `TestPool` opens one pool per test binary and migrates it to the latest
  version.
- `LockTestDB` makes test packages that share the database take turns, since
  `go test` runs packages in parallel.
