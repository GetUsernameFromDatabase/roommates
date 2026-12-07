# Roommates

Go web app: Gin + templ + htmx + Tailwind v4 / shadcn-templ + sqlc + PostgreSQL. Layout is described in README.md.

## UI changes

Use existing shadcn-templ components before building custom markup. Keep users in place after successful HTMX actions: use partial updates instead of `HX-Redirect` or a full page reload, and show feedback next to the action. Check both phone and desktop layouts. Never describe UI work as verified unless it was exercised in a browser; otherwise, state exactly what still needs manual checking. Use the `browser-check` skill for that.

## Commands

- Run from `app/` (the Go module root). `task` commands also work from the repo root, which includes `app/Taskfile.yml` and adds `setup` (vendor assets + the pre-commit hook in `.githooks/`, which runs `task fmt` and `task lint`), `update`, `logs` and `backup`.
- `task generate`, `task fmt`, `task lint` and `task test` wrap the commands below.
- Anything that touches the database (`go test`, `task dev`, the server) needs the compose `db` service on 127.0.0.1:5433, and the server also needs `rustfs` (S3 API on 127.0.0.1:9000): run `docker compose up -d --wait db rustfs` first (`task dev` does it itself, plus `mailpit`). DB tests use an in-memory store, not RustFS.

Commands:

- `task dev` — hot reload (tailwind watch + shadcn-templ bundle watch + `templ generate --watch`; `restart-watch` signals `scripts/dev-run.sh` to restart the server under dlv on :2345 when a Go or embedded `web/assets` file changes)
- `task seed` — adds example users and a household to the dev database
- `task build` — full production build → `bin/app`
- `go build ./...` / `go vet ./...` — quick check
- `sh scripts/lint.sh` — Go declared in our `.templ` files, outdated Tailwind class names, unused locale keys, then staticcheck + golangci-lint
- `sh scripts/format.sh` — `templ fmt` + `golangci-lint fmt` (gofmt + goimports + golines)
- `go test ./...` — DB tests are skipped unless `TEST_POSTGRES_DB` names a throwaway database (`rm_test_db`, with `POSTGRES_*`, `DATABASE_HOST` and `DATABASE_PORT` set; the migration test drops all tables); never point it at the dev database

Code generation (regenerate after editing the source, never edit the output):

- `sqlc generate` — `internal/db/queries/*.sql` + `internal/db/migrations/` → `internal/db/dbqueries/`
- `go tool templ generate` — `*.templ` → `*_templ.go`
- `go generate ./tools/...` — `internal/locales/{et,en}/*.yaml` → `locales-keys.go`, `locales-languages.go` (et.yaml is the baseline)
- `go tool shadcn-templ bundle` — component scripts → `web/assets/public/js/`
- `task vendor` (`go run ./tools/vendor-assets`) — downloads htmx and the fonts pinned in `web/assets/vendor.json` (hashes in `vendor.lock.json`; the files themselves are never committed); `--check` lists newer versions (exit 1 if any), `--update [pkg…]` moves to the latest

From the repo root: `docker compose up --build` runs db + app (app on https://127.0.0.1:8000). Env comes from `.env` (see `.env.example`). The server loads `./certificates/server.{pem,key}` relative to the working directory, so run it from `app/`.

## Conventions

- Commits follow [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/) (`feat:`, `fix:`, `refactor:`, `chore:`, `docs:` …).
- Name a number or string when it repeats or its meaning isn't obvious; leave it inline when it is self-describing where it's used (`hx-trigger="input delay:300ms"`, `10, time.Minute`). Put a named one in the narrowest place all its users can reach: used in one package → unexported const at the top of the file; used outside its domain → exported from the owning package (`services.MaxFileSize`); cross-cutting or ops tunable (cache headers, rate limits, server timeouts) → `internal/config`. Name durations for what they're for (`inviteValidFor`), not generic units.
- golines wraps Go code and comments at 100 columns: wrap a long comment by hand at a clause boundary (`;`, `:`, `,`, sentence end) before it does it by length, and put a `//nolint` on its own line above the statement. When golines splits a call around one argument or a multi-value assignment, restructure it: one assignment per line, or an intermediate variable.
- `web/pages/*.templ` and `web/components/*.templ` hold only `templ` components (plus `{{ }}` blocks inside them). Their Go `func`/`var`/`const`/`type` declarations, including `templ.NewOnceHandle()` vars, go in `<name>.go` next to `<name>.templ`, because `templ generate` copies Go declared in a `.templ` into its `_templ.go`, so the same code would exist twice. `scripts/lint.sh` checks this. Avoid hand-editing the shadcn-templ components in `web/components/*/`, so they stay easy to update; `templ fmt .` reformats them, which is fine (`shadcn-templ add --overwrite` replaces them whole, then rerun `scripts/format.sh`). `add --overwrite` also wipes our own edits in those files (translated text, theme variables like `--radius-button`, lint fixes): before committing, read `git diff` of the re-added folders and put back every removed line that was ours.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:
- When graphify-out/graph.json exists, run `graphify query "<question>"` before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. Read raw files only for lines the graph or an earlier read already located. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
- Run every graphify command from the repo root, never from `app/`: there it creates a stray `app/graphify-out/` and leaves the real graph stale. Keep it a separate command from the Go commands that `cd app`.
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
