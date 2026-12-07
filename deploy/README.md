<!-- omit in toc -->
# Deploy

Running Roommates on a server with Docker Compose behind a Cloudflare Tunnel.
Run every command from the repo root.

- [At a glance](#at-a-glance)
- [Settings](#settings)
- [Set up a server](#set-up-a-server)
  - [1. Code and .env](#1-code-and-env)
  - [2. Domain on Cloudflare](#2-domain-on-cloudflare)
  - [3. Tunnel](#3-tunnel)
  - [4. App address](#4-app-address)
  - [5. Web push keys](#5-web-push-keys)
  - [6. Email (SMTP)](#6-email-smtp)
  - [7. RustFS key for the app](#7-rustfs-key-for-the-app)
  - [8. Backups](#8-backups)
  - [9. Start it](#9-start-it)
- [Upgrade](#upgrade)
- [Rollback](#rollback)
- [Good to know](#good-to-know)
- [Postgres major upgrade](#postgres-major-upgrade)

## At a glance

- **Settings:** what production needs in `.env`, and which setup step explains
  each value: [Settings](#settings).
- **First time:** [Set up a server](#set-up-a-server), once, top to bottom.
  Costs: a domain; Cloudflare's free plan and a free-tier mail provider are
  enough for one flat.
- **Upgrade:** `sh deploy/update.sh` (backup, `git pull`, rebuild, wait until
  healthy). See [Upgrade](#upgrade).
- **Rollback:** previous commit + rebuild; if the new version migrated the
  database, restore the pre-upgrade dump. See [Rollback](#rollback).
- **Postgres major upgrade:** dump, move the old version's folder aside,
  restore into the same volume. Never rename the volume. See
  [Postgres major upgrade](#postgres-major-upgrade).
- **Never** forward or publish port 8000: it is plain HTTP that trusts
  Cloudflare's header. See [Good to know](#good-to-know).

## Settings

All in `.env` at the repo root. What each value must be, and the rules the app
checks, are in the setup step.

| Variable | Required | Set up in |
| --- | --- | --- |
| `POSTGRES_*`, `SESSION_*`, `S3_*` root keys | yes | [1](#1-code-and-env) |
| `CLOUDFLARE_TUNNEL_TOKEN` | yes | [3](#3-tunnel) |
| `COMPOSE_PROFILES=prod` | yes | [4](#4-app-address) |
| `TRUSTED_PLATFORM=cloudflare` | yes | [4](#4-app-address) |
| `APP_BASE_URL` | yes | [4](#4-app-address) |
| `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` | yes | [5](#5-web-push-keys) |
| `SMTP_HOST`, `_PORT`, `_USERNAME`, `_PASSWORD`, `_FROM` | yes | [6](#6-email-smtp) |
| `APP_S3_ACCESS_KEY`, `APP_S3_SECRET_KEY` | yes | [7](#7-rustfs-key-for-the-app) |
| `BACKUP_ALERT_EMAIL` | recommended | [8](#8-backups) |
| `BACKUP_DIR`, `BACKUP_KEEP_DAYS` | no | [backup README](./backup/README.md#config-env) |
| `DATABASE_MAX_CONNS` | no, default 10 | connection pool size |

- An empty value (`KEY=`) counts as unset.
- The app container gets only the keys listed under `app.environment` in
  `docker-compose.yml`, not the whole `.env`.
- Every key, grouped by who reads it, with a comment:
  [.env.example](../.env.example).

## Set up a server

Do these once, in order. Every value goes in `.env` at the repo root.

### 1. Code and .env

On the server, with Docker and git installed:

```sh
git clone <this repo> && cd <the folder>
cp .env.example .env
```

Nothing fills `.env` for you:

- replace each `` `openssl …` `` value with the output of that command, run
  in a shell (session keys and the RustFS root keys);
- replace each `REPLACE_WITH_*` with your own value (the database login).

The steps below fill in the rest.

### 2. Domain on Cloudflare

1. Create a Cloudflare account and add your domain (or buy one there).
2. If the domain was bought elsewhere, set its nameservers to the two
   Cloudflare shows you, and wait until Cloudflare marks the domain active.

The free plan lets uploads up to 100 MB through; the app's own limit is 25 MB
per file.

### 3. Tunnel

Follow Cloudflare's
[Create a tunnel (dashboard)](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/get-started/create-remote-tunnel/),
with two differences for this setup:

1. Don't run the install command: copy only its token, the long string after
   `--token`, into `.env` as `CLOUDFLARE_TUNNEL_TOKEN=<the token>`. The
   `cloudflared` service runs the connector.
2. The published application route's **Service URL** is `http://app:8080`.
   The app always listens on 8080 inside its container.

You do not open any port on your router.

### 4. App address

```txt
COMPOSE_PROFILES=prod
APP_BASE_URL=https://flat.example.com
TRUSTED_PLATFORM=cloudflare
```

- `COMPOSE_PROFILES=prod` starts the tunnel (`cloudflared`) and leaves out the
  dev mail catcher (`mailpit`).
- `APP_BASE_URL` is what links in emails point at; it must be a public
  `https` address, a localhost one is refused.
- `TRUSTED_PLATFORM=cloudflare`: TLS ends at Cloudflare, and the app speaks
  plain HTTP. With it set, the app refuses to start on the development
  defaults: a localhost `APP_BASE_URL`, Mailpit, a sender at `localhost`.

### 5. Web push keys

From `app/`:

```sh
go run ./tools/vapid-keys
```

Put the two values in `.env` as `VAPID_PUBLIC_KEY` and `VAPID_PRIVATE_KEY`.
Generate them once and keep them: new keys silently break every phone that
already turned notifications on. In production the app refuses to start
without them, on purpose.

### 6. Email (SMTP)

1. Make an account at a mail provider that offers SMTP with STARTTLS on port
   587. `.env.example` uses Resend as its example.
2. Verify your domain there. The provider gives you DNS records (SPF, DKIM):
   add them in Cloudflare → DNS, with the proxy (orange cloud) **off** for
   those records.
3. In `.env`:

   ```txt
   SMTP_HOST=<provider host>
   SMTP_PORT=587
   SMTP_USERNAME=<from the provider>
   SMTP_PASSWORD=<from the provider>
   SMTP_FROM=Roommates <noreply@your-domain>
   ```

   For Resend:

   ```txt
   SMTP_HOST=smtp.resend.com
   SMTP_USERNAME=resend
   SMTP_PASSWORD=<API key>
   ```

The app checks these at start:

- `SMTP_FROM` must be set and on the domain you verified; one at `localhost`
  is refused.
- `mailpit` as the host is refused.
- A non-local host without STARTTLS fails to send.

Test: register a new account on the real address and check that the
verification email arrives and its link opens your domain.

### 7. RustFS key for the app

1. `docker compose up -d --wait rustfs`, then `sh deploy/rustfs/app-key.sh`.
2. Paste the two printed lines (`APP_S3_ACCESS_KEY`, `APP_S3_SECRET_KEY`) into
   `.env`, then `docker compose up -d`.

The script creates the RustFS user `roommates-app` for the bucket `S3_BUCKET`
of `.env`. Its policy, near the top of the script, allows only what the app
does: list, read, write and delete in that bucket, and create the bucket if it
is missing. It allows no other bucket and nothing admin. It always works on
the RustFS of the checkout it lives in, whatever folder you run it from.

- **Changed the policy:** run it again. It re-applies the policy and keeps the
  secret.
- **Secret leaked:** `sh deploy/rustfs/app-key.sh rotate`, paste the new
  lines, `docker compose up -d`. The old secret stops working at once.
- **New RustFS volume** (new server, restore onto an empty volume): the user
  lives in the volume, not in the backup, so run the script again and paste.

The app refuses to start without these. The root keys (`S3_ACCESS_KEY`,
`S3_SECRET_KEY`) stay with RustFS and the backup service.

### 8. Backups

1. In `.env`: `BACKUP_ALERT_EMAIL=<your address>`.
2. Recommended: point `BACKUP_DIR` at a different drive than the one holding
   the data.
3. Read [deploy/backup/README.md](./backup/README.md) once, so the restore
   steps are familiar before you need them.

### 9. Start it

```sh
APP_VERSION=$(git rev-parse --short HEAD) docker compose up -d --build
docker compose ps
```

`APP_VERSION` is the commit, logged by the app at startup and set as the image
label.

1. Wait until `db`, `rustfs` and `app` show `healthy` (`cloudflared` starts
   once the app is healthy, `backup` has no healthcheck). The database is
   migrated on start.
2. Open your hostname in a browser.
3. Send a test alert: `docker compose run --rm backup test-alert`.

## Upgrade

```sh
sh deploy/update.sh
```

It runs the steps below and stops at the first that fails, printing the
commit you were on:

```sh
git fetch
# stops when the Postgres image or its volume changes: see Postgres major upgrade
# asks continue? [y/N] when the new commits change app/internal/db/migrations
docker compose run --rm backup once
git merge --ff-only '@{u}'
export APP_VERSION=$(git rev-parse --short HEAD)
docker compose build --pull
docker compose up -d --wait
```

- **New migrations:** when the commits since the running version change files
  in `app/internal/db/migrations`, it warns that the update migrates the
  database and a rollback needs the dump, and waits for `y`.
- **Running version unknown:** it asks you to check that folder yourself
  first.
- Anything but `y` cancels before the backup and the pull, so nothing changes.
- The backup makes a fresh dump in `BACKUP_DIR` (it replaces today's dump if
  there already is one).
- Running it with nothing new is cheap and still applies `.env` changes and
  base image updates.
- Migrations run when the app starts, one process at a time: see
  [How migrations run](../app/internal/db/README.md#how-migrations-run).

## Rollback

```sh
git checkout <previous commit>
APP_VERSION=$(git rev-parse --short HEAD) docker compose up -d --build
```

Migrations are **not** rolled back automatically. If the new version migrated
the database, the old code may not work with it: stop the app and restore the
dump made before the upgrade, see [Restore](./backup/README.md#restore).

To move forward again later: `git checkout main`, then `sh deploy/update.sh`.
The checkout leaves git on no branch, and the update needs one.

## Good to know

- **Port 8000:** compose publishes the app on `127.0.0.1:8000` (loopback only)
  for local checks. Never forward it on the router or change it to a public
  address: with `TRUSTED_PLATFORM` the app speaks plain HTTP and trusts the
  client-IP header Cloudflare sets, which anyone reaching the port directly
  could fake. Only the tunnel should reach the app.
- **Logs:** `docker compose logs <service>` (add `-f` to follow), or
  `task logs -- app` from the repo root. Each service's log is rotated at
  10 MB, 3 files kept.
- **Certificates:** only needed without `TRUSTED_PLATFORM`. The app image runs
  as a non-root user (uid 1000), so on a Linux host the bind-mounted
  `./app/certificates` must be readable by that user.
- **Backups:** what runs, the alert and how to restore:
  [deploy/backup/README.md](./backup/README.md).
- **Second copy on one machine:** give it its own folder name or
  `COMPOSE_PROJECT_NAME`, otherwise both share containers and volumes. To run
  both at once, give it other host ports too: `DATABASE_PORT`, `APP_PORT`,
  `RUSTFS_PORT`, `RUSTFS_CONSOLE_PORT`, `MAILPIT_SMTP_PORT`,
  `MAILPIT_WEB_PORT`, see `.env.example`. `task dev`'s server port (8090) and
  debugger (2345) are fixed, so only one `task dev` runs at a time.

## Postgres major upgrade

A new major version cannot read the old data folder, so it is a dump and a
restore, done by hand: `deploy/update.sh` refuses a commit that changes the
Postgres image or its volume. Never rename the `db_data` volume. Steps:
[deploy/postgres/README.md](./postgres/README.md#major-upgrade).
