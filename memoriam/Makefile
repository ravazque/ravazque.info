# Memoriam (https://memoriam.ravazque.info): make here, or make memoriam-<command> from the repository root.
CHROME := google-chrome-stable
.DEFAULT_GOAL := help
.PHONY: help dev-live test production down logs

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ravazque.info's settings: both sign in with the same 42 app (compose.yaml names the ones memoriam gets)
ENV     := ../ravazque/.env
COMPOSE := docker compose --env-file $(ENV) -f compose.yaml

dev-live: $(ENV) ## Memoriam on http://localhost:8092 (real list from 42, ~30 requests a day; "dev: entrar sin 42"), rebuilt on every saved change (Ctrl+C stops it)
	@bash ../tools/memoriam-live.sh

test: ## Memoriam's Go tests (go vet, go test -race)
	@go vet ./... && go test -race ./...

production: $(ENV) ## Build and start https://memoriam.ravazque.info, served by ravazque.info's tunnel (make production first)
	@docker network inspect ravazque-info_default >/dev/null 2>&1 || { echo "ravazque.info's network is missing: make production first"; exit 1; }
	@$(COMPOSE) up -d --build
	@echo "Public: https://memoriam.ravazque.info (Cloudflare: the ravazque.info tunnel's hostname memoriam.ravazque.info -> http://memoriam:8000; the 42 app's redirect URI https://memoriam.ravazque.info/auth/callback)"

down: ## Stop memoriam in production (its volume, the list and the photos, stays)
	@$(COMPOSE) down

logs: ## Follow memoriam's production logs
	@$(COMPOSE) logs -f --tail=100

$(ENV):
	@$(MAKE) --no-print-directory -C ../ravazque .env
