#!/usr/bin/env bash
# Runs PostgreSQL, the API and the web app locally with a throwaway sign-in.
#   scripts/dev.sh          start; Ctrl-C stops the API and web server
#   scripts/dev.sh reset    also throw the local database away
# The sign-in is written to .env.dev (git-ignored) on first run.
set -euo pipefail
cd "$(dirname "$0")/.."

docker=$(command -v podman || command -v docker)
name=distributor-dev-db db_port=55433 api_port=8080 web_port=5173

if [[ ${1:-} == reset ]]; then
  "$docker" rm -f "$name" >/dev/null 2>&1 || true
  "$docker" volume rm "$name" >/dev/null 2>&1 || true
  rm -f .env.dev
fi

if [[ ! -f .env.dev ]]; then
  (umask 077 && printf 'DEV_PHONE=01700000000\nDEV_PASSWORD=%s\nDEV_TOKEN_SECRET=%s\n' \
    "$(openssl rand -hex 6)" "$(openssl rand -hex 32)" >.env.dev)
fi
set -a
# shellcheck source=/dev/null
. ./.env.dev
set +a

if ! "$docker" inspect "$name" >/dev/null 2>&1; then
  "$docker" run -d --name "$name" -e POSTGRES_PASSWORD=postgres -p "127.0.0.1:$db_port:5432" \
    -v "$name:/var/lib/postgresql" mirror.gcr.io/library/postgres:18 >/dev/null
fi
"$docker" start "$name" >/dev/null
until "$docker" exec "$name" pg_isready -q -h 127.0.0.1; do sleep 1; done

owner="postgres://postgres:postgres@127.0.0.1:$db_port/postgres?sslmode=disable"
work=$(mktemp -d)
trap 'kill $(jobs -p) 2>/dev/null || true; rm -rf "$work"' EXIT
(cd api && go build -o "$work/server" ./cmd/server)
APP_MIGRATE_DATABASE_URL=$owner "$work/server" migrate
psql_do() { "$docker" exec -i "$name" psql -qtA -U postgres -v ON_ERROR_STOP=1 "$@"; }
if [[ -z $(psql_do -c "SELECT 1 FROM pg_roles WHERE rolname = 'dev_app'") ]]; then
  psql_do -c "CREATE ROLE dev_app LOGIN PASSWORD 'dev' IN ROLE distributor_app"
fi
if [[ -z $(psql_do -c 'SELECT 1 FROM tenants LIMIT 1') ]]; then
  printf '%s\n' "$DEV_PASSWORD" |
    APP_MIGRATE_DATABASE_URL=$owner "$work/server" create-tenant 'Demo Traders' 'Demo Owner' "$DEV_PHONE"
fi

(cd app && flutter pub get >/dev/null && flutter build web --dart-define=API_URL=http://localhost:$api_port)

APP_ADDR=127.0.0.1:$api_port APP_CORS_ORIGINS=http://localhost:$web_port APP_TOKEN_SECRET=$DEV_TOKEN_SECRET \
  APP_DATABASE_URL="postgres://dev_app:dev@127.0.0.1:$db_port/postgres?sslmode=disable" "$work/server" &
python3 -m http.server "$web_port" --bind 127.0.0.1 -d app/build/web >/dev/null 2>&1 &
echo "Web app: http://localhost:$web_port  (sign-in in .env.dev)"
wait
