#!/bin/sh
# Updates the server to the latest commit: backup, pull, rebuild, wait until healthy.
# Run from anywhere: sh deploy/update.sh (see deploy/README.md 3. Upgrade)
set -eu
cd "$(dirname "$0")/.."

before=$(git rev-parse --short HEAD)
trap '[ $? -eq 0 ] || echo "update failed, was on $before: check docker compose logs app, rollback in deploy/README.md 4" >&2' EXIT

docker compose run --rm backup once
git pull --ff-only
# --wait fails when a service turns unhealthy instead of returning at once
docker compose up -d --build --wait
echo "updated $before -> $(git rev-parse --short HEAD)"
