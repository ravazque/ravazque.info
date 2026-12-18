#!/usr/bin/env bash
# Run another branch's dev beside this one, to compare them: make dev|dev-build|dev-real|dev-live|dev-down|fclean
# BRANCH=<branch>, and make awards-dev-live or memoriam-dev-live BRANCH=<branch>. Each branch gets a git worktree in
# .branches/<branch> (this checkout is left alone), its own compose project and its own ports: https://localhost:8443+N,
# Vite on 5173+N, the awards on 8100+N and memoriam on 8200+N, N a slot kept in .branches/<branch>/.dev-slot. They share
# this checkout's .env files, the local certificates and web/preview's profiles; the branch checked out here keeps the
# usual ports. fclean drops its dev like the plain one (the holy graph and the count stay in its volume) and the worktree.
# usage: tools/branch-dev.sh ravazque|awards|memoriam <command> <branch>   ·   tools/branch-dev.sh list
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root"
chrome=${CHROME:-google-chrome-stable}
web=${1:-}; level=${2:-}; branch=${3:-}

project() { echo "ravazque-info-br-$1"; }
slug() { echo "$1" | tr 'A-Z' 'a-z' | sed 's/[^a-z0-9]/-/g'; }

if [ "$web" = list ]; then
  found=0
  for d in .branches/*/; do
    [ -f "$d.dev-slot" ] || continue
    found=1; s=$(basename "$d"); n=$(cat "$d.dev-slot")
    state=$(docker inspect -f '{{.State.Status}}' "$(project "$s")-api-1" 2>/dev/null | tr -d '\n'); [ -n "$state" ] || state=stopped
    printf "  %-24s https://localhost:%s  vite :%s  (%s, %s)\n" "$(git -C "$d" branch --show-current)" $((8443 + n)) $((5173 + n)) "$state" "$d"
  done
  [ $found = 1 ] || echo "  no other branch set up yet: make dev-build BRANCH=<branch>"
  exit 0
fi

case "$web $level" in
  "ravazque dev"|"ravazque dev-build"|"ravazque dev-real"|"ravazque dev-live"|"ravazque dev-down"|"ravazque fclean") ;;
  "awards dev-live"|"memoriam dev-live") ;;
  *) echo "BRANCH= is for ravazque.info's dev, dev-build, dev-real, dev-live, dev-down and fclean, and awards-dev-live and memoriam-dev-live" >&2; exit 2 ;;
esac

# the branch checked out here: the plain command, on the usual ports
[ "$branch" != "$(git branch --show-current)" ] || exec make --no-print-directory -C "$web" "$level"

s=$(slug "$branch"); dir=".branches/$s"; app="$dir/ravazque"; proj=$(project "$s")
compose() { docker compose -p "$proj" --project-directory "$app" -f "$app/compose.yaml" -f "$app/compose.dev.yaml" -f "$app/compose.branch.yaml" "$@"; }

if [ "$level" = fclean ]; then
  [ ! -d "$dir" ] || [ -z "$(git -C "$dir" status --porcelain)" ] || { echo "$dir has uncommitted changes: commit them first" >&2; exit 1; }
  make --no-print-directory -C ravazque fclean DEV="$proj" GENERATED= WIPE=
  [ ! -d "$dir" ] || git worktree remove "$dir"
  echo "Removed $branch's dev and worktree (the branch itself stays)"
  exit 0
fi
if [ "$level" = dev-down ]; then
  [ -d "$dir" ] || { echo "$branch has no dev here"; exit 0; }
  compose down
  echo "Stopped $branch (make fclean BRANCH=$branch also removes its data and worktree)"
  exit 0
fi

if ! git show-ref -q --verify "refs/heads/$branch" && ! git show-ref -q --verify "refs/remotes/origin/$branch"; then
  echo "No branch '$branch' here or on origin. Branches:" >&2
  git branch -a --format='  %(refname:short)' | grep -v HEAD >&2
  exit 1
fi

# the worktree: made once, then left as it is (you may work in it; it is on the branch itself)
if [ ! -d "$dir" ]; then
  mkdir -p .branches
  git worktree add -q "$dir" "$branch"
  echo "Worktree for $branch in $dir"
fi
echo "$branch at $(git -C "$dir" log --oneline -1 | cut -c1-90)"

# its slot: the smallest free one from 1
if [ ! -f "$dir/.dev-slot" ]; then
  n=1; while grep -qx "$n" .branches/*/.dev-slot 2>/dev/null; do n=$((n + 1)); done
  echo "$n" > "$dir/.dev-slot"
fi
n=$(cat "$dir/.dev-slot"); https=$((8443 + n)); vite=$((5173 + n))

# what it shares with this checkout (all git-ignored): the .env, the local certificates, the saved profiles, node_modules
[ -f ravazque/.env ] || { echo "No ravazque/.env: make dev-build here creates it first" >&2; exit 1; }
[ -d "$app" ] || { echo "$branch is from before the ravazque/ folder: run its own make in its worktree ($dir)" >&2; exit 1; }
for a in ravazque awards; do [ ! -f "$a/.env" ] || ln -sfn "$root/$a/.env" "$dir/$a/.env"; done
case "$web" in
  awards) AWARDS_LIVE_PORT=$((8100 + n)) exec bash "$dir/tools/awards-live.sh" ;;
  memoriam) MEMORIAM_LIVE_PORT=$((8200 + n)) exec bash "$dir/tools/memoriam-live.sh" ;;
esac
mkdir -p "$app/web/certs"; cp -n "$root"/ravazque/web/certs/*.pem "$app/web/certs/" 2>/dev/null || true # copies: a link would point outside the container
[ -e "$app/web/preview" ] || ln -s "$root/ravazque/web/preview" "$app/web/preview"
[ -f ravazque/web/Caddyfile.local ] || make -s -C ravazque web/Caddyfile.local
[ -d "$app/web/Caddyfile.local" ] && rmdir "$app/web/Caddyfile.local" # docker made it a folder when it was missing
[ -e "$app/web/Caddyfile.local" ] || ln -s "$root/ravazque/web/Caddyfile.local" "$app/web/Caddyfile.local"
if [ ! -e "$app/web/node_modules" ]; then
  if cmp -s ravazque/web/package-lock.json "$app/web/package-lock.json"; then ln -s "$root/ravazque/web/node_modules" "$app/web/node_modules"
  else (cd "$app/web" && npm ci --no-audit --no-fund --silent); fi
fi
cat > "$app/compose.branch.yaml" <<EOF
# made by tools/branch-dev.sh: $branch on its own port
services:
  caddy:
    ports: !override ["$https:443"]
  api:
    environment:
      BASE_URL: https://localhost:$https
EOF
# the worktree's own files stay out of its git status (info/exclude is shared by every worktree)
ex="$(git rev-parse --git-common-dir)/info/exclude"
for f in compose.branch.yaml .dev-slot .dev-data node_modules ravazque/web/preview 'ravazque/web/certs/*.pem' ravazque/web/Caddyfile.local; do grep -qx "$f" "$ex" 2>/dev/null || echo "$f" >> "$ex"; done

case "$level" in dev) profiles= ;; dev-build) profiles="/preview/test-*.json" ;; *) profiles="/preview/test-*.json /preview/real-*.json" ;; esac
[ -n "$(ls ravazque/web/preview/test-*.json 2>/dev/null)" ] || echo "No test profiles in ravazque/web/preview yet: make dev-build here makes them"
DEV_PROFILES="$profiles" compose up -d --build
timeout 90 sh -c "until curl -sfk -o /dev/null https://localhost:$https/healthz; do sleep 1; done" || { echo "$branch did not answer: docker compose -p $proj logs api" >&2; exit 1; }

# the first time, the campus count and the holy graph drawn in this checkout's dev, so 42 Madrid compares too
api="$proj-api-1"; mine="ravazque-info-dev-api-1"
if docker inspect "$mine" >/dev/null 2>&1 && [ ! -f "$dir/.dev-data" ]; then
  tmp=$(mktemp -d); got=0
  for f in campus.json holygraph.json; do
    if docker cp -a "$mine:/data/$f" "$tmp/$f" 2>/dev/null; then docker cp -a "$tmp/$f" "$api:/data/$f" && got=1; fi
  done
  rm -rf "$tmp"; touch "$dir/.dev-data"
  if [ $got = 1 ]; then docker restart "$api" >/dev/null; timeout 60 sh -c "until curl -sfk -o /dev/null https://localhost:$https/healthz; do sleep 1; done"; fi
fi

echo "Up: $branch at https://localhost:$https (this checkout: https://localhost) · stop it with make dev-down BRANCH=$branch"
if [ "$level" = dev-live ]; then
  cd "$app/web"
  API="https://localhost:$https" BROWSER="$chrome" exec node_modules/.bin/vite --port "$vite" --strictPort --open
else
  nohup "$chrome" "https://localhost:$https" >/dev/null 2>&1 &
fi
