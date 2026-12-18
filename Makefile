# Every web of this repository, each in its folder with its own Makefile, compose files and settings:
#   ravazque/  https://ravazque.info           make <command>            settings ravazque/.env
#   awards/    https://awards.ravazque.info    make awards-<command>     settings awards/.env
#   memoriam/  https://memoriam.ravazque.info  make memoriam-<command>   settings ravazque/.env (same 42 app)
APPS     := ravazque awards memoriam
RAVAZQUE := dev dev-build dev-real dev-live dev-down dev-fclean dev-logs production production-recount production-down logs down ps preview holygraph snapshot site-sync certs clean fclean re
.DEFAULT_GOAL := help
.PHONY: help test update branches $(RAVAZQUE)

help: ## Show this help
	@echo "ravazque.info — dev at https://localhost, production at https://ravazque.info (both sign in with FT_UID)"
	@for a in $(APPS); do p=; [ $$a = ravazque ] || p=$$a-; echo; echo "$$a/"; \
	   awk -v p="$$p" 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / && $$1 != "help" && !(p == "" && $$1 == "test") {printf "  make %-19s %s\n", p $$1, $$2}' $$a/Makefile; done
	@echo; echo "everything"; awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-19s %s\n", $$1, $$2}' Makefile

$(RAVAZQUE):
	@$(MAKE) --no-print-directory -C ravazque $@
awards-%: ; @$(MAKE) --no-print-directory -C awards $*
memoriam-%: ; @$(MAKE) --no-print-directory -C memoriam $*

# another branch beside this one, to compare (tools/branch-dev.sh): its own worktree in .branches/, compose project and ports
dev-build-%: ; @bash tools/branch-dev.sh build $*
dev-real-%: ; @bash tools/branch-dev.sh real $*
dev-live-%: ; @bash tools/branch-dev.sh live $*
dev-down-%: ; @bash tools/branch-dev.sh down $*
branches: ## Other branches' devs: make dev-build-<branch>, dev-real-<branch>, dev-live-<branch> (https://localhost:8444…, Vite 5174…), dev-down-<branch>
	@bash tools/branch-dev.sh list

test: ## Run every test: the three apps and tools/update.sh
	@bash tools/update.sh selftest
	@for a in $(APPS); do $(MAKE) --no-print-directory -C $$a test || exit 1; done

# the make dev* targets list what is out of date (asked at most once a day, in the background); this applies it
update: ## Update base images, npm packages and Actions (patch and minor; majors are only listed), then make test
	@bash tools/update.sh apply
	@$(MAKE) --no-print-directory test
	@git status --short -- '*Dockerfile' '*compose.yaml' .github/workflows ravazque/web/package.json ravazque/web/package-lock.json
	@echo "Next: make dev-build to try it, commit, push; on the EC2: git pull && make production awards-production memoriam-production"
