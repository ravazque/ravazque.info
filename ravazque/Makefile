# ravazque.info: make here, or the same commands from the repository root.
DEV         := ravazque-info-dev
COMPOSE     := docker compose -f compose.yaml
COMPOSE_DEV  = $(COMPOSE) -p $(DEV) -f compose.dev.yaml
GENERATED   := server/internal/web/dist/* web/dist-offline
DEV_VOLUMES  = $(DEV)_caddy_data $(DEV)_reports
WIPE        := web/preview/test-*.json web/preview/real-*.json web/preview/data.json web/node_modules
UP          := dev-build
include ../tools/app.mk
# the dev tools run here (Go); fetch reads the 42 apps from .env itself, without printing them
DEVTOOLS := cd server && go run ./cmd/devtools
TEST_PROFILES := /preview/test-*.json
REAL_PROFILES := /preview/real-*.json
.PHONY: dev-build dev-real dev-vite profiles-test profiles-real dev-up dev-forget production-recount preview holygraph snapshot site-sync certs

# each level serves what the one before serves, plus its own; a single build and start, not one per level
dev: dev-up # no saved profiles: real 42 sign-in only (FT_UID)
	@$(call OPEN,https://localhost)
	@echo "Up at https://localhost — sign in with 42 (the FT_UID app needs the redirect URI https://localhost/auth/callback)"

dev-build: SERVE := $(TEST_PROFILES)
dev-build: profiles-test dev-up ## dev + the synthetic test profiles (made again, 0 requests)
	@$(call OPEN,https://localhost)
	@echo "Up at https://localhost — 'Test · …' on the landing enters as a synthetic profile"
	@echo "Real sign-in: the FT_UID app needs the redirect URI https://localhost/auth/callback"

dev-real: SERVE := $(TEST_PROFILES) $(REAL_PROFILES)
dev-real: profiles-real dev-up ## dev-build + the real profiles of DEV_REAL_LOGINS (fetched only when missing, ~120 requests each)
	@$(call OPEN,https://localhost)
	@echo "Up at https://localhost — 'Test · …' and 'Real · …' on the landing (delete web/preview/real-<login>.json to fetch it again)"

dev-live: SERVE := $(TEST_PROFILES) $(REAL_PROFILES)
dev-live: profiles-real dev-up dev-vite # dev-real + Vite at http://localhost:5173

dev-vite:
	@if curl -s -o /dev/null -m 2 http://localhost:5173/; then \
	   echo "Vite is already running: attached"; nohup $(CHROME) http://localhost:5173 >/dev/null 2>&1 & \
	 else \
	   cd web && { test -x node_modules/.bin/vite || npm ci --no-audit --no-fund --silent; } && API=https://localhost BROWSER=$(CHROME) node_modules/.bin/vite --port 5173 --strictPort --open; \
	 fi

# made again only when missing, from another day (they are moved to today) or older than the server's code and data
profiles-test: .env
	@mkdir -p web/preview
	@oldest=$$(ls -t web/preview/test-*.json 2>/dev/null | tail -1); \
	 if [ -z "$$oldest" ] || [ -n "$$(find "$$oldest" ! -newermt 'today 00:00')" ] || [ -n "$$(find server -type f -newer "$$oldest" -print -quit)" ]; then \
	   $(DEVTOOLS) profiles $(CURDIR)/web/preview; \
	 fi

profiles-real: profiles-test
	@$(DEVTOOLS) real $(CURDIR)/web/preview || echo "Starting without them: run make dev-real again later (only the missing ones are fetched)"

# compose's build cache and config hash leave a running dev alone when the code and settings have not changed.
# It keeps a running dev that already serves this level's profiles, replaces one that does not answer, and restarts
# the server when a profile changed after it started (it reads them only at the start).
dev-up: .env web/Caddyfile.local
	@(timeout 60 bash ../tools/update.sh check >/dev/null 2>&1 &)
	@mkdir -p web/preview
	@set -f; api=$(DEV)-api-1; state() { docker inspect -f "$$1" $$api 2>/dev/null; }; \
	 before=$$(state '{{.State.StartedAt}}'); serve='$(SERVE)'; force=; \
	 if [ "$$(state '{{.State.Running}}')" = true ]; then \
	   running=$$(state '{{range .Config.Env}}{{println .}}{{end}}' | sed -n 's/^DEV_PROFILES=//p'); covers=yes; \
	   for g in $$serve; do case " $$running " in *" $$g "*) ;; *) covers=no ;; esac; done; \
	   [ $$covers = no ] || serve=$$running; \
	   curl -sfk -m 3 -o /dev/null https://localhost/healthz || force=--force-recreate; \
	 fi; \
	 DEV_PROFILES="$$serve" $(COMPOSE_DEV) up -d --build $$force || exit 1; \
	 if [ -n "$$(find web/preview \( -name 'test-*.json' -o -name 'real-*.json' \) -newermt "$$(state '{{.State.StartedAt}}')")" ]; then $(COMPOSE_DEV) restart api; fi; \
	 timeout 60 sh -c 'until curl -sfk -o /dev/null https://localhost/healthz; do sleep 1; done' || { echo "Dev did not answer in 60 s: make dev-logs"; exit 1; }; \
	 [ "$$before" != "$$(state '{{.State.StartedAt}}')" ] || echo "Nothing to update: attached to the running dev"
	@[ ! -s ../.update-check ] || sed 's/^/  /' ../.update-check

production: on-main .env web/Caddyfile.local
	@grep -q '^TUNNEL_TOKEN=.' .env || { echo "TUNNEL_TOKEN is empty in ravazque/.env: create the tunnel in Cloudflare first (README)"; exit 1; }
	@wait=$$(bash ../tools/campus-check.sh) || exit 1; CAMPUS_WAIT=$$wait $(COMPOSE) --profile tunnel up -d --build
	@echo "Public: https://ravazque.info (the FT_UID app needs the redirect URI https://ravazque.info/auth/callback)"

production-recount: on-main .env ## Production: count 42 Madrid again now (~1,800 requests; site closed up to an hour)
	@$(COMPOSE) ps -q --status running api | grep -q . || { echo "Production is not running: make production first"; exit 1; }
	@read -r -p "Count 42 Madrid again now in production (about 1,800 requests, the site closed to all but you up to an hour)? [y/N] " a; case "$$a" in [yY]*) ;; *) echo "Nothing done."; exit 1 ;; esac
	@docker run --rm -v ravazque-info_consent:/d alpine sh -c 'if [ -f /d/campus.json ]; then mv -f /d/campus.json /d/campus.json.bak; fi'
	@CAMPUS_WAIT= $(COMPOSE) up -d --no-deps --force-recreate api
	@echo "The api counts 42 Madrid a minute after it starts: follow it with make production-logs (Server stats shows it too). To go back: put campus.json.bak back as campus.json in the volume and recreate the api."

test: # the server's Go tests, the browser app's type check and its tests
	@cd server && go vet ./... && go test -race ./...
	@cd web && npm ci --no-audit --no-fund --silent && npx vue-tsc --noEmit && npx vitest run

preview: .env ## A real extraction for make snapshot (UID=<42 user id>, ~120 requests)
	@mkdir -p web/preview && $(DEVTOOLS) fetch $(UID) $(CURDIR)/web/preview/data.json

holygraph: .env ## The built-in holy graph from 42's project catalogue (14 requests; structure: tools/holygraph/build.py)
	@$(DEVTOOLS) catalog $(CURDIR)/.holygraph-raw.json && python3 -I ../tools/holygraph/build.py $(CURDIR)/.holygraph-raw.json server/core/data/holygraph.json > server/core/data/holygraph.json.tmp \
		&& mv server/core/data/holygraph.json.tmp server/core/data/holygraph.json && rm -f $(CURDIR)/.holygraph-raw.json && echo "server/core/data/holygraph.json rebuilt"

# the CV site lives in its own repository (ravazque/ravazque.github.io), checked out beside this one
SITE_DIR ?= ../../ravazque.github.io
snapshot: ## The .io's data/42.json from that extraction (what the publish button sends)
	@test -d $(SITE_DIR) || { echo "No site checkout at $(SITE_DIR): git clone git@github.com:ravazque/ravazque.github.io.git $(SITE_DIR)"; exit 1; }
	@$(DEVTOOLS) snapshot $(CURDIR)/web/preview/data.json $(abspath $(SITE_DIR))/data/42.json

site-sync: ## The .io's ui.css and fonts.css from this app's look; commit them there
	@test -d $(SITE_DIR) || { echo "No site checkout at $(SITE_DIR): git clone git@github.com:ravazque/ravazque.github.io.git $(SITE_DIR)"; exit 1; }
	@cd server && go run ./cmd/uicss > $(abspath $(SITE_DIR))/ui.css
	@cp web/src/styles/fonts.css $(SITE_DIR)/shared/fonts.css
	@git -C $(SITE_DIR) status --short -- ui.css shared/fonts.css; echo "accent.js and the controls are kept in step by hand (web/src/legacy ↔ shared/)"

certs: ## HTTPS certificates for https://localhost
	@sh web/scripts/certs.sh

web/Caddyfile.local: web/Caddyfile.tmpl $(wildcard web/certs/localhost.pem)
	@if [ -f web/certs/localhost.pem ]; then line='tls /certs/localhost.pem /certs/localhost-key.pem'; else line='tls internal'; fi; \
	 sed "s|TLS_LINE|$$line|" web/Caddyfile.tmpl > $@

# dev's volume also holds what cannot be made again for free: the holy graph drawn in the editor and 42 Madrid's count
fclean: dev-forget
dev-forget: clean
	@! docker volume inspect $(DEV)_consent >/dev/null 2>&1 || docker run --rm -v $(DEV)_consent:/d alpine find /d -type f ! -name holygraph.json ! -name 'campus.json*' -delete

.env:
	@cp .env.example .env && chmod 600 .env
	@echo "Created ravazque/.env from .env.example: fill FT_UID, FT_SECRET, SESSION_SECRET, CONTROLLER_NAME and CONTACT_EMAIL, then run make again"
	@exit 1
