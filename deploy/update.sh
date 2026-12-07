#!/bin/sh
# Updates the server to the latest commit: backup, pull, rebuild, wait until healthy.
# Run from anywhere: sh deploy/update.sh (see deploy/README.md, Upgrade)
set -eu
cd "$(dirname "$0")/.."

# doc <commit> <path> [anchor]: path as an OSC 8 link to it on GitHub at that commit,
# plain when stderr is not a terminal or origin is not on GitHub
doc() {
  repo=$(git remote get-url origin 2>/dev/null | sed -E 's#^git@github\.com:#https://github.com/#; s#\.git$##')
  case $repo in https://github.com/*) [ -t 2 ] ;; *) false ;; esac ||
    { printf '%s' "$2"; return; }
  # BEL ends the sequence: no backslash for echo to read as an escape
  printf '\033]8;;%s/blob/%s/%s%s\a%s\033]8;;\a' "$repo" "$1" "$2" "${3:+#$3}" "$2"
}

before=$(git rev-parse --short HEAD)
trap '[ $? -eq 0 ] || echo "update failed, was on $before: check docker compose logs app, rollback in $(doc "$before" deploy/README.md rollback), Rollback" >&2' EXIT

# asks before a database change; anything but y (or no terminal) cancels before the backup and the pull
confirm() {
  printf 'warning: %s\ncontinue? [y/N] ' "$1" >&2
  read -r answer || answer=
  if [ "$answer" != y ] && [ "$answer" != Y ]; then
    echo "cancelled, nothing changed" >&2
    exit 0
  fi
}

git fetch
after=$(git rev-parse --short '@{u}')
# the commit the running app was built from (image label set from APP_VERSION), not what is checked out,
# so a hand-run git pull is still compared. Empty when there is no container, or the label is unknown
label=$(docker inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$(docker compose ps -aq app)" 2>/dev/null || true)
deployed=$(git rev-parse -q --verify "$label^{commit}" 2>/dev/null || true)
# a new Postgres image may be a new major version, which refuses the old data folder;
# a renamed volume starts the db empty, and the app with it
pg_setup() {
  git show "$1:deploy/postgres/Dockerfile" | grep '^FROM'
  git show "$1:docker-compose.yml" | grep ':/var/lib/postgresql'
}
if [ "$(pg_setup "${deployed:-HEAD}")" != "$(pg_setup '@{u}')" ]; then
  echo "the Postgres image or its volume changes: follow $(doc "$after" deploy/postgres/README.md major-upgrade), Major upgrade instead; nothing changed" >&2
  exit 0
fi
if [ -z "$deployed" ]; then
  # their dates tell whether any came after the running version
  echo "latest migration commits:" >&2
  git log --format='%h %as %s' -3 '@{u}' -- app/internal/db/migrations >&2
  confirm "the running version is unknown, check app/internal/db/migrations for new files yourself"
elif ! git diff --quiet "$deployed" '@{u}' -- app/internal/db/migrations; then
  confirm "this update migrates the database; rolling back then needs the pre-update dump ($(doc "$before" deploy/README.md rollback), Rollback)"
fi

docker compose run --rm backup once
git merge --ff-only '@{u}'
# logged at startup and set as the image label, see deploy/app/Dockerfile
export APP_VERSION=$after
# --pull refreshes the base images that --build alone would take from the cache
docker compose build --pull
# --wait fails when a service turns unhealthy instead of returning at once
docker compose up -d --wait
echo "updated $(git rev-parse --short "${deployed:-$before}") -> $after"
