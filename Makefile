COMPOSE     := docker compose
COMPOSE_DEV := $(COMPOSE) -p ravazque-info-dev -f compose.yaml -f compose.dev.yaml
# the awards (awards/): their own projects, image and volume; production behind their own tunnel
COMPOSE_AWARDS     := $(COMPOSE) --env-file .env -f awards/compose.yaml
COMPOSE_MEMORIAM   := $(COMPOSE) --env-file .env -f memoriam/compose.yaml
COMPOSE_AWARDS_DEV := $(COMPOSE) --env-file .env -p awards-dev -f awards/compose.yaml -f awards/compose.dev.yaml
# nothing but production's own targets (production, production-down, logs) ever touches production's containers, image or volumes
# the dev tools run here (Go); fetch reads the 42 apps from the root .env itself, without printing them
DEVTOOLS := cd server && go run ./cmd/devtools
CHROME := google-chrome-stable
OPEN_DEV := nohup $(CHROME) https://localhost >/dev/null 2>&1 &
TEST_PROFILES := /preview/test-*.json
REAL_PROFILES := /preview/real-*.json
.DEFAULT_GOAL := help
.PHONY: help branches dev dev-build dev-real dev-live dev-up dev-vite profiles-test profiles-real dev-down dev-fclean dev-logs production production-recount production-down logs down ps test preview snapshot site-sync holygraph certs clean fclean re update awards-dev awards-dev-reset awards-test awards-production awards-down awards-logs memoriam-dev-live memoriam-test memoriam-production memoriam-down memoriam-logs

help: ## Show this help
	@echo "ravazque.info — dev at https://localhost, production at https://ravazque.info (both sign in with FT_UID)"
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# each level serves what the one before serves, plus its own; a single build and start, not one per level
dev: dev-up ## Build, start and open https://localhost in Chrome with no saved profiles: real 42 sign-in only (FT_UID)
	@$(OPEN_DEV)
	@echo "Up at https://localhost — sign in with 42 (the FT_UID app needs the redirect URI https://localhost/auth/callback)"

dev-build: SERVE := $(TEST_PROFILES)
dev-build: profiles-test dev-up ## dev + the synthetic test profiles (made again, 0 requests)
	@$(OPEN_DEV)
	@echo "Up at https://localhost — 'Test · …' on the landing enters as a synthetic profile"
	@echo "Real sign-in: the FT_UID app needs the redirect URI https://localhost/auth/callback"

dev-real: SERVE := $(TEST_PROFILES) $(REAL_PROFILES)
dev-real: profiles-real dev-up ## dev-build + the real profiles of DEV_REAL_LOGINS (fetched only when missing, ~120 requests each)
	@$(OPEN_DEV)
	@echo "Up at https://localhost — 'Test · …' and 'Real · …' on the landing (delete web/preview/real-<login>.json to fetch it again)"

dev-live: SERVE := $(TEST_PROFILES) $(REAL_PROFILES)
dev-live: profiles-real dev-up dev-vite ## dev-real + edit live: opens http://localhost:5173 in Chrome, a saved change in web/src shows at once (Ctrl+C stops Vite)

# another branch beside this one, to compare (tools/branch-dev.sh): its own worktree in .branches/, compose project and ports
dev-build-%: ; @bash tools/branch-dev.sh build $*
dev-real-%: ; @bash tools/branch-dev.sh real $*
dev-live-%: ; @bash tools/branch-dev.sh live $*
dev-down-%: ; @bash tools/branch-dev.sh down $*
branches: ## Other branches' devs: make dev-build-<branch>, dev-real-<branch>, dev-live-<branch> (https://localhost:8444…, Vite 5174…), dev-down-<branch>
	@bash tools/branch-dev.sh list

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
	@(timeout 60 bash tools/update.sh check >/dev/null 2>&1 &)
	@mkdir -p web/preview
	@set -f; api=ravazque-info-dev-api-1; state() { docker inspect -f "$$1" $$api 2>/dev/null; }; \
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
	@[ ! -s .update-check ] || sed 's/^/  /' .update-check

dev-down: ## Stop dev and remove its containers (its sessions and server copies go; browsers keep theirs)
	@$(COMPOSE_DEV) down --remove-orphans

dev-fclean: ## dev-down + delete dev's image, volumes and saved reports (web/preview): dev-build starts from scratch
	@$(COMPOSE_DEV) down --volumes --rmi local --remove-orphans
	@rm -rf web/preview

dev-logs: ## Follow dev's logs
	@$(COMPOSE_DEV) logs -f --tail=100

production: .env web/Caddyfile.local ## Build and start production at https://ravazque.info through the Cloudflare tunnel
	@grep -q '^TUNNEL_TOKEN=.' .env || { echo "TUNNEL_TOKEN is empty in .env: create the tunnel in Cloudflare first (README)"; exit 1; }
	@wait=$$(bash tools/campus-check.sh) || exit 1; CAMPUS_WAIT=$$wait $(COMPOSE) --profile tunnel up -d --build
	@echo "Public: https://ravazque.info (the FT_UID app needs the redirect URI https://ravazque.info/auth/callback)"

production-recount: .env ## Production: count 42 Madrid again now (~1,800 requests to 42, the site closed to all but you up to an hour); the old count kept as campus.json.bak
	@$(COMPOSE) ps -q --status running api | grep -q . || { echo "Production is not running: make production first"; exit 1; }
	@read -r -p "Count 42 Madrid again now in production (about 1,800 requests, the site closed to all but you up to an hour)? [y/N] " a; case "$$a" in [yY]*) ;; *) echo "Nothing done."; exit 1 ;; esac
	@docker run --rm -v ravazque-info_consent:/d alpine sh -c 'if [ -f /d/campus.json ]; then mv -f /d/campus.json /d/campus.json.bak; fi'
	@CAMPUS_WAIT= $(COMPOSE) up -d --no-deps --force-recreate api
	@echo "The api counts 42 Madrid a minute after it starts: follow it with make logs (Server stats shows it too). To go back: put campus.json.bak back as campus.json in the volume and recreate the api."

production-down: ## Stop production and its tunnel (its volumes, the consent log among them, stay)
	@$(COMPOSE) --profile tunnel down

logs: ## Follow production's logs
	@$(COMPOSE) --profile tunnel logs -f --tail=100

awards-dev: .env ## The awards at http://localhost:8090 in dev mode: enter as dev-admin, dev-student or dev-staff without 42
	@$(COMPOSE_AWARDS_DEV) up -d --build
	@nohup $(CHROME) http://localhost:8090 >/dev/null 2>&1 &
	@echo "Awards at http://localhost:8090 — the landing's dev profiles enter without 42 (synthetic data)"

awards-dev-live: .env ## The awards in dev mode on http://localhost:8091, rebuilt on every saved change; pages reload by themselves (Ctrl+C stops it)
	@bash tools/awards-live.sh

awards-dev-reset: ## Drop the awards' dev database and start again with fresh synthetic data
	@$(COMPOSE_AWARDS_DEV) down -v
	@$(MAKE) --no-print-directory awards-dev

awards-test: ## The awards' Go tests (go vet, go test -race)
	@cd awards && go vet ./... && go test -race ./...

awards-production: .env ## Build and start the awards at https://awards.ravazque.info through their own tunnel
	@grep -q '^AWARDS_TUNNEL_TOKEN=.' .env || { echo "AWARDS_TUNNEL_TOKEN is empty in .env: create the awards' tunnel in Cloudflare first"; exit 1; }
	@grep -q '^AWARDS_NAME=.' .env || { echo "AWARDS_NAME is empty in .env"; exit 1; }
	@$(COMPOSE_AWARDS) --profile tunnel up -d --build
	@echo "Public: https://awards.ravazque.info (the 42 app needs the redirect URI https://awards.ravazque.info/auth/callback)"

awards-down: ## Stop the awards' dev and production (the awards volume, the votes, stays)
	@$(COMPOSE_AWARDS_DEV) down; $(COMPOSE_AWARDS) --profile tunnel down

awards-logs: ## Follow the awards' production logs
	@$(COMPOSE_AWARDS) --profile tunnel logs -f --tail=100

memoriam-dev-live: .env ## Memoriam on http://localhost:8092 (real list from 42, ~30 requests a day; "dev: entrar sin 42"), rebuilt on every saved change (Ctrl+C stops it)
	@bash tools/memoriam-live.sh

memoriam-test: ## Memoriam's Go tests (go vet, go test -race)
	@cd memoriam && go vet ./... && go test -race ./...

memoriam-production: .env ## Build and start https://memoriam.ravazque.info, served by ravazque.info's tunnel (make production first)
	@docker network inspect ravazque-info_default >/dev/null 2>&1 || { echo "ravazque.info's network is missing: make production first"; exit 1; }
	@$(COMPOSE_MEMORIAM) up -d --build
	@echo "Public: https://memoriam.ravazque.info (Cloudflare: the ravazque.info tunnel's hostname memoriam.ravazque.info -> http://memoriam:8000; the 42 app's redirect URI https://memoriam.ravazque.info/auth/callback)"

memoriam-down: ## Stop memoriam in production (its volume, the list and the photos, stays)
	@$(COMPOSE_MEMORIAM) down

memoriam-logs: ## Follow memoriam's production logs
	@$(COMPOSE_MEMORIAM) logs -f --tail=100

down: dev-down production-down ## Stop dev and production

ps: ## Show the services of both
	@$(COMPOSE) --profile tunnel ps; $(COMPOSE_DEV) ps

test: ## Run every test: Go (server), the browser app (web) and tools/update.sh
	@bash tools/update.sh selftest
	@cd server && go vet ./... && go test ./...
	@cd web && npm ci --no-audit --no-fund --silent && npx vue-tsc --noEmit && npx vitest run
	@cd awards && go vet ./... && go test ./...
	@cd memoriam && go vet ./... && go test ./...

# the make dev* targets list what is out of date (asked at most once a day, in the background); this applies it
update: ## Update base images, npm packages and Actions (patch and minor; majors are only listed), then make test
	@bash tools/update.sh apply
	@$(MAKE) --no-print-directory test
	@git status --short -- Dockerfile compose.yaml .github/workflows web/package.json web/package-lock.json
	@echo "Next: make dev-build to try it, commit, push; on the EC2: git pull && make production"

preview: .env ## Save a real extraction to web/preview/data.json for make snapshot (UID=<42 user id>, about 120 requests)
	@mkdir -p web/preview && $(DEVTOOLS) fetch $(UID) $(CURDIR)/web/preview/data.json

holygraph: .env ## Rebuild server/core/data/holygraph.json from the API's project catalog (14 requests; the structure lives in tools/holygraph/build.py)
	@$(DEVTOOLS) catalog $(CURDIR)/.holygraph-raw.json && python3 -I tools/holygraph/build.py $(CURDIR)/.holygraph-raw.json server/core/data/holygraph.json > server/core/data/holygraph.json.tmp \
		&& mv server/core/data/holygraph.json.tmp server/core/data/holygraph.json && rm -f $(CURDIR)/.holygraph-raw.json && echo "server/core/data/holygraph.json rebuilt"

# the CV site lives in its own repository (ravazque/ravazque.github.io), checked out beside this one
SITE_DIR ?= ../ravazque.github.io
snapshot: ## Write the site's data/42.json from web/preview/data.json (what the publish button would send; SITE_DIR=../ravazque.github.io)
	@test -d $(SITE_DIR) || { echo "No site checkout at $(SITE_DIR): git clone git@github.com:ravazque/ravazque.github.io.git $(SITE_DIR)"; exit 1; }
	@$(DEVTOOLS) snapshot $(CURDIR)/web/preview/data.json $(abspath $(SITE_DIR))/data/42.json

site-sync: ## Write the site's ui.css and fonts.css from this app's look (SITE_DIR=../ravazque.github.io), then commit there
	@test -d $(SITE_DIR) || { echo "No site checkout at $(SITE_DIR): git clone git@github.com:ravazque/ravazque.github.io.git $(SITE_DIR)"; exit 1; }
	@cd server && go run ./cmd/uicss > $(abspath $(SITE_DIR))/ui.css
	@cp web/src/styles/fonts.css $(SITE_DIR)/shared/fonts.css
	@git -C $(SITE_DIR) status --short -- ui.css shared/fonts.css; echo "accent.js and the controls are kept in step by hand (web/src/legacy ↔ shared/)"

certs: ## Create the HTTPS certificates for https://localhost in web/certs/
	@sh web/scripts/certs.sh

web/Caddyfile.local: web/Caddyfile.tmpl $(wildcard web/certs/localhost.pem)
	@if [ -f web/certs/localhost.pem ]; then line='tls /certs/localhost.pem /certs/localhost-key.pem'; else line='tls internal'; fi; \
	 sed "s|TLS_LINE|$$line|" web/Caddyfile.tmpl > $@

# clean and fclean never touch production: its containers, image, volumes (the consent log), Caddyfile.local and certs
clean: dev-down ## dev-down + delete generated files (the app's build); production keeps running
	@find server/internal/web/dist -mindepth 1 ! -name .gitkeep -exec rm -rf {} +

fclean: clean dev-fclean ## clean + dev-fclean + web/node_modules: everything but production and web/certs
	@rm -rf web/node_modules

re: fclean dev-build ## fclean + dev-build

.env:
	@cp .env.example .env && chmod 600 .env
	@echo "Created .env from .env.example: fill FT_UID, FT_SECRET, SESSION_SECRET, CONTROLLER_NAME and CONTACT_EMAIL, then run make again"
	@exit 1
