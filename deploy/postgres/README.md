<!-- omit in toc -->
# Postgres

The `db` compose service. Run every command from the repo root. Back to
[deploy/README.md](../README.md).

- [Files](#files)
- [Major upgrade](#major-upgrade)
  - [Steps](#steps)
  - [Started the new version too early](#started-the-new-version-too-early)

## Files

| File | What |
| --- | --- |
| `Dockerfile` | the image: the Postgres major version and the `et_EE` locale |
| `postgresql.conf` | server settings, mounted at `/etc/postgresql.conf` |

- The data lives in the `db_data` volume, mounted at `/var/lib/postgresql`
  (see `docker-compose.yml`).
- `deploy/backup/Dockerfile` uses the same Postgres tag, so `pg_dump` matches
  the server: change both together.

## Major upgrade

A new major version cannot read the old data folder, so the upgrade is a dump
and a restore.

- Each version keeps its data in its own folder,
  `/var/lib/postgresql/<major>/docker`, in the same `db_data` volume.
- A new version refuses to start while an older one's folder is there: started
  too early, the db stays down instead of starting empty.
- **Never rename the volume:** under a new name the db starts empty, and the
  app with it.

`deploy/update.sh` refuses a commit that changes the Postgres image or its
volume; run these steps by hand. Steps 1 and 2 work in either order.

### Steps

1. Stop the app, so nothing is written after the dump, and dump the database
   to a file of its own, which the nightly backup neither overwrites nor
   prunes:

   ```sh
   docker compose stop app
   docker compose run --rm --entrypoint sh backup -c 'pg_dump -Fc -f /backups/roommates-pg-upgrade.dump'
   ```

   Note a few row counts, to compare in step 5:

   ```sh
   docker compose exec db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "select (select count(*) from users) users, (select count(*) from households) households, (select count(*) from expenses) expenses, (select count(*) from messages) messages"'
   ```

2. Change the major version in **both** `deploy/postgres/Dockerfile` and
   `deploy/backup/Dockerfile` (they share a tag so `pg_dump` matches the
   server). On the server, `git pull` the commit that does it.
3. Stop everything, then rename the old version's folder, so the new version
   accepts the volume. The old data stays in the volume until step 7:

   ```sh
   docker compose down
   docker compose run --rm --no-deps --entrypoint sh db -c 'for d in /var/lib/postgresql/*/docker; do [ -d "$d" ] || continue; mv -v "$d" "$d-old"; done'
   ```

4. `docker compose build db backup`, then `docker compose up -d --wait db`.
   Build `backup` too: an old `pg_restore` refuses to restore into the newer
   server.
5. Restore the dump into it (the database is created empty on first start),
   then run the row count query from step 1 again; the numbers must match:

   ```sh
   docker compose run --rm --entrypoint sh backup -c 'pg_restore --no-owner -d "$PGDATABASE" /backups/roommates-pg-upgrade.dump'
   ```

6. `APP_VERSION=$(git rev-parse --short HEAD) docker compose up -d --build --wait`,
   check the app. Check that backups work on the new version:
   `docker compose run --rm backup once`.
7. Once happy, delete the old version's folder and the dump:

   ```sh
   docker compose run --rm --no-deps --entrypoint sh db -c 'rm -rf /var/lib/postgresql/*/docker-old'
   docker compose run --rm --entrypoint rm backup /backups/roommates-pg-upgrade.dump
   ```

### Started the new version too early

If the db was built and started on the new version before step 1, it stays
down (`docker compose logs db`: "there appears to be PostgreSQL data in"), and
the dump needs the old one back:

1. `git checkout <the commit before the upgrade>`
2. `docker compose up -d --build --wait db`
3. Step 1 above
4. `git checkout main`, then go on with step 3
