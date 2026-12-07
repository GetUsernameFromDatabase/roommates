# Services

The app's logic and database work. [Handlers](../handlers/) call it through
`DefaultService` ([services.go](services.go)), which holds the sqlc queries,
the pool for transactions, the mailer, file storage and the web push sender.

- One file per area, `services-<area>.go`, with its test next to it.
- Queries come from [dbqueries](../db/dbqueries/); add one as in
  [Add a query](../db/README.md#add-a-query).
- Lists that load more pages use `Cursor` / `ParseCursor`: the time and id of
  the last row shown, newest first.

## Tests

Tests use `newTestService` on the shared `db.TestPool`, so they need
`TEST_POSTGRES_DB` and are skipped without it: see
[Tests](../db/README.md#tests).

See also: [templ service layer](https://templ.guide/project-structure/project-structure/#service-layer).
