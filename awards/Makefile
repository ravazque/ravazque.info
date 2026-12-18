# The awards (https://awards.ravazque.info): make here, or make awards-<command> from the repository root.
CHROME := google-chrome-stable
.DEFAULT_GOAL := help
.PHONY: help dev dev-live dev-reset test production down logs

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

COMPOSE     := docker compose -f compose.yaml
COMPOSE_DEV := docker compose -p awards-dev -f compose.yaml -f compose.dev.yaml

dev: .env ## The awards at http://localhost:8090 in dev mode: enter as dev-admin, dev-student or dev-staff without 42
	@$(COMPOSE_DEV) up -d --build
	@nohup $(CHROME) http://localhost:8090 >/dev/null 2>&1 &
	@echo "Awards at http://localhost:8090 — the landing's dev profiles enter without 42 (synthetic data)"

dev-live: .env ## The awards in dev mode on http://localhost:8091, rebuilt on every saved change; pages reload by themselves (Ctrl+C stops it)
	@bash ../tools/awards-live.sh

dev-reset: ## Drop the awards' dev database and start again with fresh synthetic data
	@$(COMPOSE_DEV) down -v
	@$(MAKE) --no-print-directory dev

test: ## The awards' Go tests (go vet, go test -race)
	@go vet ./... && go test -race ./...

production: .env ## Build and start the awards at https://awards.ravazque.info through their own tunnel
	@grep -q '^AWARDS_TUNNEL_TOKEN=.' .env || { echo "AWARDS_TUNNEL_TOKEN is empty in awards/.env: create the awards' tunnel in Cloudflare first"; exit 1; }
	@grep -q '^AWARDS_NAME=.' .env || { echo "AWARDS_NAME is empty in awards/.env"; exit 1; }
	@$(COMPOSE) --profile tunnel up -d --build
	@echo "Public: https://awards.ravazque.info (the 42 app needs the redirect URI https://awards.ravazque.info/auth/callback)"

down: ## Stop the awards' dev and production (the awards volume, the votes, stays)
	@$(COMPOSE_DEV) down; $(COMPOSE) --profile tunnel down

logs: ## Follow the awards' production logs
	@$(COMPOSE) --profile tunnel logs -f --tail=100

.env:
	@cp .env.example .env && chmod 600 .env
	@echo "Created awards/.env from .env.example: fill AWARDS_NAME, AWARDS_ADMINS, AWARDS_FT_UID, AWARDS_FT_SECRET, CONTROLLER_NAME and CONTACT_EMAIL, then run make again"
	@exit 1
