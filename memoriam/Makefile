# Memoriam (https://memoriam.ravazque.info): make here, or make memoriam-<command> from the repository root.
# ravazque.info's settings: both sign in with the same 42 app (compose.yaml names the ones memoriam gets)
ENV         := ../ravazque/.env
DEV         := memoriam-dev
COMPOSE     := docker compose $(if $(wildcard $(ENV)),--env-file $(ENV)) -f compose.yaml
COMPOSE_DEV  = $(COMPOSE) -p $(DEV) -f compose.dev.yaml
GENERATED   := .live/memoriam .live/.stamp
DEV_VOLUMES :=
WIPE        := .live
include ../tools/app.mk

# dev and dev-live share memoriam/.live: the real list from 42 (~30 requests, once a day) and its photos
dev: $(ENV) # "dev: entrar sin 42" enters without 42
	@mkdir -p .live && chmod 700 .live
	@$(COMPOSE_DEV) up -d --build
	@$(call OPEN,http://localhost:8093)
	@echo "Memoriam at http://localhost:8093: \"dev: entrar sin 42\" enters without 42"

dev-live: $(ENV)
	@bash ../tools/memoriam-live.sh

test:
	@go vet ./... && go test -race ./...

production: on-main $(ENV) # served by ravazque.info's tunnel
	@docker network inspect ravazque-info_default >/dev/null 2>&1 || { echo "ravazque.info's network is missing: make production first"; exit 1; }
	@$(COMPOSE) up -d --build
	@echo "Public: https://memoriam.ravazque.info (Cloudflare: the ravazque.info tunnel's hostname memoriam.ravazque.info -> http://memoriam:8000; the 42 app's redirect URI https://memoriam.ravazque.info/auth/callback)"

$(ENV):
	@$(MAKE) --no-print-directory -C ../ravazque .env
