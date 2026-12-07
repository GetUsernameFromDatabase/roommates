<!-- omit in toc -->
# Roommates

A web app for a shared household: chat, expenses, shopping lists, notes,
files, chores and a calendar.

Go · Gin · templ · htmx · Tailwind v4 + shadcn-templ · sqlc · PostgreSQL ·
RustFS (S3 file storage)

<!-- omit in toc -->
## Contents

- [Prerequisites](#prerequisites)
- [Quick start](#quick-start)
- [Development](#development)
- [Docker and deploy](#docker-and-deploy)

## Prerequisites

| Tool | What it's for |
| --- | --- |
| [Go](https://go.dev/doc/install) | the app |
| [Docker](https://docs.docker.com/get-started/get-docker/) with compose | PostgreSQL, RustFS and Mailpit |
| [mkcert](https://github.com/FiloSottile/mkcert#installation) | the local TLS certificate |
| [task](https://taskfile.dev/docs/installation#build-from-source) | task runner, like make |
| [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html) `v1.31.1` | Go code from SQL queries |
| [delve](https://github.com/go-delve/delve/tree/master/Documentation/installation) | debugger, `task dev` runs the server under it (:2345) |
| [staticcheck](https://staticcheck.dev/docs/getting-started/) | `task lint` |
| [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) | `task lint` and `task fmt` |
| [tailwindcss](https://github.com/tailwindlabs/tailwindcss/releases) standalone CLI | CSS, see below |

- tailwindcss must be the `TAILWIND_VERSION` pinned in
  [app/Taskfile.yml](./app/Taskfile.yml): `task tailwind` and `task build`
  refuse other versions.
- [templ](https://templ.guide) and [shadcn-templ](https://shadcn-templ.com)
  need no install: they are pinned as `tool` in [go.mod](./app/go.mod) and run
  with `go tool templ` / `go tool shadcn-templ`.

<details>
<summary>Install the Go tools</summary>

```sh
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
go install github.com/go-task/task/v3/cmd/task@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
```

</details>

## Quick start

From the repo root:

1. `cp .env.example .env`, then fill in the `REPLACE_WITH_*` and
   `` `openssl …` `` values
2. `docker compose up -d --wait rustfs`, then `sh deploy/rustfs/app-key.sh`
   and paste its `APP_S3_*` lines into `.env`
3. Create the TLS certificate:
   [app/certificates/README.md](./app/certificates/README.md)
4. `task setup`
5. `task dev`: the app on <https://localhost:8090>, emails in Mailpit on
   <http://127.0.0.1:8025>
6. `task seed`: example users and a household

<details>
<summary>What the steps do</summary>

- Step 2 creates the app's own RustFS user, its key for file storage.
- `task setup` runs `task vendor`, which downloads htmx, the other
  third-party scripts and the fonts (not committed; `task dev` does not fetch
  them, see [app/web/assets/README.md](./app/web/assets/README.md)).
  It also turns on the pre-commit hook, which runs `task fmt` and `task lint`
  when a commit touches `app/`.
- `task dev` starts db, rustfs and mailpit, then serves the app with hot
  reload. The database is migrated on start. Every email the app sends lands
  in Mailpit.

</details>

## Development

`task` works from the repo root or `app/` (`task --list` shows all). Go
commands run from `app/`.

| Command | What it does |
| --- | --- |
| `task dev` | hot reload: templ, Tailwind, scripts and the server |
| `task seed` | example users and a household in the dev database |
| `task generate` | sqlc, locale keys, templ and script bundles |
| `task fmt` | `templ fmt` + `golangci-lint fmt` |
| `task lint` | `scripts/lint.sh`: our checks, staticcheck, golangci-lint |
| `task test` | `go test ./...` |
| `task build` | production build → `bin/app` |

<details>
<summary>Tests and the throwaway database</summary>

DB tests are skipped unless `TEST_POSTGRES_DB` names a throwaway database. The
migration test drops all tables, so never point it at the dev database.

</details>

<details>
<summary>Code generation</summary>

Regenerate after editing the source and never edit the output;
`task generate` covers it. Each generator and its input and output:
[CLAUDE.md#commands](./CLAUDE.md#commands).

</details>

<details>
<summary>Project structure</summary>

```txt
roommates/
├─ Taskfile.yml         task entry point (includes app/Taskfile.yml), plus update, logs, backup
├─ docker-compose.yml   db, rustfs, backup, mailpit and app services
├─ deploy/              PostgreSQL, RustFS, backup, Mailpit and app images
└─ app/                 Go module (run go commands from here; task works from here or the root)
   ├─ cmd/server/       entry point (main.go) and routes
   ├─ internal/         application code
   │  ├─ config/        env, routes, cookie/header keys
   │  ├─ db/            migrations, queries/, sqlc output (dbqueries/)
   │  ├─ handlers/      HTTP layer
   │  ├─ services/      business logic used by handlers
   │  ├─ storage/       file contents in an S3 API (RustFS)
   │  ├─ mailer/        SMTP email (Mailpit in development)
   │  ├─ push/          web push notifications
   │  ├─ events/ images/ middleware/ models/ validators/ sessions/ logger/ utils/
   │  └─ locales/       translations (en, et) and generated keys
   ├─ web/
   │  ├─ components/    shared templ components (shadcn-templ ui)
   │  ├─ pages/         full pages (home, chat, expenses, files, notes, shopping, …)
   │  ├─ renderer/      gin <-> templ renderer
   │  └─ assets/        css, favicon, pwa, public/ (embedded static files)
   ├─ tools/            dev and build time programs, see tools/README.md
   ├─ scripts/          dev, format and lint scripts
   └─ certificates/     local mkcert TLS cert/key (not committed)
```

</details>

## Docker and deploy

`docker compose up --build` from the repo root runs the whole stack, with the
app on <https://127.0.0.1:8000>. It includes the `backup` service (db dump and
files into `./backups`): [deploy/backup/README.md](./deploy/backup/README.md).

Running it on a server (Cloudflare Tunnel, updates, rollback):
[deploy/README.md](./deploy/README.md).
