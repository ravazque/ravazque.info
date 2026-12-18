#!/usr/bin/env bash
# make awards-dev-live: the awards in dev mode on http://localhost:8091, built from the working tree and rebuilt on
# every saved change (Go, templates, CSS, JS, texts, images); open pages reload by themselves (static/live.js). Its own
# database in awards/.live (git- and docker-ignored): dev's synthetic data the first time, kept after.
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f awards/.env ] || { echo "awards/.env is missing"; exit 1; }
# the .env's plain KEY=value lines, without running it as a script
while IFS= read -r line; do
  [[ $line =~ ^([A-Z_][A-Z0-9_]*)=(.*)$ ]] || continue
  v=${BASH_REMATCH[2]}; v=${v%\"}; v=${v#\"}; v=${v%\'}; v=${v#\'}
  export "${BASH_REMATCH[1]}=$v"
done < awards/.env
PORT=${AWARDS_LIVE_PORT:-8091}
export AWARDS_DEV=1 AWARDS_LIVE=1 AWARDS_BASE_URL=http://localhost:$PORT AWARDS_ADDR=127.0.0.1:$PORT AWARDS_DB=$PWD/awards/.live/awards.db
export AWARDS_NAME=${AWARDS_NAME:-Los X}
mkdir -p awards/.live

pid=
stop() { if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; pid=; fi; }
start() {
  if (cd awards && go build -o .live/awards ./cmd/awards); then
    stop
    awards/.live/awards & pid=$!
    echo "awards-dev-live: running at $AWARDS_BASE_URL ($(date +%T))"
  else
    echo "awards-dev-live: the build failed; the last good one keeps running"
  fi
}
stamp() { find awards -path awards/.live -prune -o -type f -newer awards/.live/.stamp -print -quit; }
trap 'stop; exit 0' INT TERM
touch awards/.live/.stamp
start
[ -n "${NO_BROWSER:-}" ] || (sleep 1; nohup "${CHROME:-google-chrome-stable}" "$AWARDS_BASE_URL" >/dev/null 2>&1 &)
while sleep 0.7; do
  if [ -n "$(stamp)" ]; then
    touch awards/.live/.stamp
    start
  fi
done
