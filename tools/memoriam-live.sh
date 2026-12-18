#!/usr/bin/env bash
# make memoriam-dev-live: memoriam on http://localhost:8092, built from the working tree and rebuilt on every saved
# change. Dev mode: "dev: entrar sin 42" signs in without 42. The list is real (42 Madrid read with the app tokens, ~30
# requests, once a day) and kept with the photos in memoriam/.live (git- and docker-ignored: other students' data).
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f ravazque/.env ] || { echo "ravazque/.env is missing"; exit 1; }
while IFS= read -r line; do
  [[ $line =~ ^([A-Z_][A-Z0-9_]*)=(.*)$ ]] || continue
  v=${BASH_REMATCH[2]}; v=${v%\"}; v=${v#\"}; v=${v%\'}; v=${v#\'}
  export "${BASH_REMATCH[1]}=$v"
done < ravazque/.env
PORT=${MEMORIAM_LIVE_PORT:-8092}
export MEMORIAM_DEV=1 MEMORIAM_BASE_URL=http://localhost:$PORT MEMORIAM_ADDR=127.0.0.1:$PORT MEMORIAM_DATA=$PWD/memoriam/.live
mkdir -p memoriam/.live && chmod 700 memoriam/.live

pid=
stop() { if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; pid=; fi; }
start() {
  if (cd memoriam && go build -o .live/memoriam ./cmd/memoriam); then
    stop
    memoriam/.live/memoriam & pid=$!
    echo "memoriam-dev-live: running at $MEMORIAM_BASE_URL ($(date +%T))"
  else
    echo "memoriam-dev-live: the build failed; the last good one keeps running"
  fi
}
stamp() { find memoriam -path memoriam/.live -prune -o -type f -newer memoriam/.live/.stamp -print -quit; }
trap 'stop; exit 0' INT TERM
touch memoriam/.live/.stamp
start
[ -n "${NO_BROWSER:-}" ] || (sleep 1; nohup "${CHROME:-google-chrome-stable}" "$MEMORIAM_BASE_URL" >/dev/null 2>&1 &)
while sleep 0.7; do
  if [ -n "$(stamp)" ]; then
    touch memoriam/.live/.stamp
    start
  fi
done
