# The commands every app has, included by ravazque/, awards/ and memoriam/Makefile. Each sets DEV (its dev's compose
# project), COMPOSE (production) and COMPOSE_DEV, writes the recipes of dev, dev-live, production and test, and names:
#   GENERATED    files the build makes: clean removes them
#   DEV_VOLUMES  dev's volumes of test data, and WIPE, its files (test databases, downloaded users): fclean removes them
CHROME ?= google-chrome-stable
OPEN    = nohup $(CHROME) $(1) >/dev/null 2>&1 &
UP     ?= dev
.DEFAULT_GOAL := help
.PHONY: help dev dev-live dev-down dev-logs ps production production-down production-logs on-main test clean fclean re

help: ## List the commands
	@awk -f ../tools/help.awk $(MAKEFILE_LIST)

##@ Dev
dev: ## Build it, start it and open it in Chrome
dev-live: ## Edit live: every saved change shows at once (Ctrl+C stops it)
dev-down: ## Stop dev (its data stays)
	@$(COMPOSE_DEV) down --remove-orphans
dev-logs: ## Follow dev's logs
	@$(COMPOSE_DEV) logs -f --tail=100
ps: ## What is running, production and dev
	@$(COMPOSE) --profile tunnel ps; $(COMPOSE_DEV) ps

##@ Production (on the EC2, branch main only)
production: on-main ## Build and start it, or update it after a git pull
production-down: ## Stop it (its volumes stay)
	@$(COMPOSE) --profile tunnel down
production-logs: ## Follow its logs
	@$(COMPOSE) --profile tunnel logs -f --tail=100
on-main:
	@[ "$$(git branch --show-current)" = main ] || { echo "Production runs main only, and this is $$(git branch --show-current): merge it first (README, CI/CD)"; exit 1; }

##@ Test and clean (never touch production, the .env files or the certificates)
test: ## Its tests (from the root: the three apps and the tools)
clean: dev-down ## dev-down + what the build made
	@rm -rf $(GENERATED)
fclean: clean ## clean + dev's image, test databases and downloaded users; the holy graph and the 42 counts stay
	@$(COMPOSE_DEV) down --rmi local --remove-orphans 2>/dev/null
	@[ -z "$(DEV_VOLUMES)" ] || docker volume rm -f $(DEV_VOLUMES) >/dev/null
	@rm -rf $(WIPE)
re: fclean $(UP) ## fclean, then start again from scratch
