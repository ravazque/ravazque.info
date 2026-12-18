# The awards (https://awards.ravazque.info): make here, or make awards-<command> from the repository root.
DEV         := awards-dev
COMPOSE     := docker compose -f compose.yaml
COMPOSE_DEV  = docker compose -p $(DEV) -f compose.yaml -f compose.dev.yaml
GENERATED   := .live/awards .live/.stamp
DEV_VOLUMES  = $(DEV)_awards
WIPE        := .live
include ../tools/app.mk

dev: .env # in dev mode: enter as dev-admin, dev-student or dev-staff without 42
	@$(COMPOSE_DEV) up -d --build
	@$(call OPEN,http://localhost:8090)
	@echo "Awards at http://localhost:8090: the landing's dev profiles enter without 42 (synthetic data)"

dev-live: .env # its own database, awards/.live
	@bash ../tools/awards-live.sh

test:
	@go vet ./... && go test -race ./...

production: on-main .env
	@grep -q '^AWARDS_TUNNEL_TOKEN=.' .env || { echo "AWARDS_TUNNEL_TOKEN is empty in awards/.env: create the awards' tunnel in Cloudflare first"; exit 1; }
	@grep -q '^AWARDS_NAME=.' .env || { echo "AWARDS_NAME is empty in awards/.env"; exit 1; }
	@$(COMPOSE) --profile tunnel up -d --build
	@echo "Public: https://awards.ravazque.info (the 42 app needs the redirect URI https://awards.ravazque.info/auth/callback)"

.env:
	@cp .env.example .env && chmod 600 .env
	@echo "Created awards/.env from .env.example: fill AWARDS_NAME, AWARDS_ADMINS, AWARDS_FT_UID, AWARDS_FT_SECRET, CONTROLLER_NAME and CONTACT_EMAIL, then run make again"
	@exit 1
