#!/usr/bin/env bash
# make production: is 42 Madrid's weekly count in the production volume? With none kept, the server counts 42 Madrid a
# minute after it starts (requests to 42, the site closed to all but the owner while it counts). This says what is
# missing, where, and how to bring one instead, then asks. Prints "1" on stdout when the server must wait for Monday's
# count (CAMPUS_WAIT), nothing when it may count now; every message goes to stderr.
set -u
vol=ravazque-info_consent
main=server/cmd/ravazque-info/main.go

if docker volume inspect "$vol" >/dev/null 2>&1 && docker run --rm -v "$vol:/d:ro" alpine test -s /d/campus.json 2>/dev/null; then
  # a count over a week old is counted again a minute after the start, whatever is answered here: only said
  if [ -n "$(docker run --rm -v "$vol:/d:ro" alpine find /d/campus.json -mtime +7 2>/dev/null)" ]; then
    echo "42 Madrid's count in production is over a week old: the server counts again a minute after it starts (import a newer one from make dev to avoid it)." >&2
  fi
  exit 0
fi

if grep -q 's.CursusOnly = true' "$main"; then
  cost="about 1,800 requests to 42 (the Cursus), the site closed to all but you for up to an hour"
else
  cost="about 4,500 requests to 42 (the Cursus and the C Piscine), the site closed to all but you for about two hours, then about 2,550 more for the pool with the site open"
fi

cat >&2 <<EOF

42 Madrid's weekly count is missing in production: no campus.json in the volume $vol
(the api container's /data/campus.json, CAMPUS_STATS).
Without it the server counts 42 Madrid a minute after it starts: $cost.

To bring a count instead (no requests to 42, the site stays open):
  1. In make dev (https://localhost), signed in as the owner: Server stats (/app/stats) > Download the count.
     That downloads campus.json.
  2. Then either, once production is up, signed in as the owner on https://ravazque.info:
     Server stats (/app/stats) > Import a count…, and pick that campus.json;
     or put the file in the volume yourself (from the folder that holds campus.json), then restart the api:
       docker run --rm -v $vol:/d -v "\$PWD":/s alpine sh -c 'cp /s/campus.json /d/campus.json && chown 1000:1000 /d/campus.json && chmod 600 /d/campus.json'
       (cd ravazque && docker compose restart api)
EOF

answer=n
if [ -t 0 ]; then
  read -r -p "Count 42 Madrid now, when the server starts? [y/N] " answer >&2
else
  echo "No terminal to ask: the server waits for Monday's count." >&2
fi
case "$answer" in
  [yY]*) echo "The server counts 42 Madrid a minute after it starts." >&2 ;;
  *) echo "The server waits for Monday 04:00 (Madrid) to count: import a count before then to show the figures now." >&2; echo 1 ;;
esac
