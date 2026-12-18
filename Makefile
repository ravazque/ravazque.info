# The three webs, each in its folder with its own Makefile (the commands they share: tools/app.mk), compose files and settings:
#   ravazque/  https://ravazque.info           settings ravazque/.env
#   awards/    https://awards.ravazque.info    settings awards/.env
#   memoriam/  https://memoriam.ravazque.info  settings ravazque/.env (same 42 app)
APPS   := ravazque awards memoriam
SHARED := dev dev-live dev-down dev-logs ps production production-down production-logs test clean fclean re
OWN    := dev-build dev-real production-recount holygraph preview snapshot site-sync certs
ALL    := dev dev-down ps production production-down test clean fclean re
.DEFAULT_GOAL := help
.PHONY: help test update branches $(OWN) $(SHARED) $(foreach a,$(APPS),$(SHARED:%=$a-%)) $(ALL:%=all-%)

# BRANCH=<branch> runs a dev command on another branch, in its own worktree and ports, beside this one
run = $(if $(BRANCH),bash tools/branch-dev.sh $(1) $(2) '$(BRANCH)',$(MAKE) --no-print-directory -C $(1) $(2))

help: ## Show this help
	@echo "make <command>             ravazque.info      https://localhost"
	@echo "make awards-<command>      the awards         http://localhost:8090 (live 8091)"
	@echo "make memoriam-<command>    memoriam           http://localhost:8093 (live 8092)"
	@echo "make all-<command>         the three          $(ALL)"
	@echo "make dev… BRANCH=<branch>  another branch beside this one, on its own ports (fclean BRANCH=<branch> removes it)"
	@awk -f tools/help.awk tools/app.mk | grep -v ' help '
	@echo; echo "Only ravazque.info"; awk -f tools/help.awk ravazque/Makefile | grep .
	@echo; echo "Everything"; awk -f tools/help.awk Makefile | grep -v ' help '

$(filter-out test,$(SHARED)) $(OWN): ; @$(call run,ravazque,$@)
$(foreach a,$(APPS),$(foreach c,$(SHARED),$(eval $a-$c: ; @$$(call run,$a,$c))))
$(ALL:%=all-%): all-%: ; @for a in $(APPS); do echo "== $$a"; $(MAKE) --no-print-directory -C $$a $* || exit 1; done

test: ## Every test: the three apps, tools/update.sh and the Makefiles
	@bash tools/update.sh selftest
	@bash tools/make-test.sh
	@$(MAKE) --no-print-directory all-test

# the dev commands list what is out of date (asked at most once a day, in the background); this applies it
update: ## Update base images, npm packages and Actions (patch and minor; majors are only listed), then make test
	@bash tools/update.sh apply
	@$(MAKE) --no-print-directory test
	@git status --short -- '*Dockerfile' '*compose.yaml' .github/workflows ravazque/web/package.json ravazque/web/package-lock.json
	@echo "Next: make dev-build to try it, commit and push develop, then main (README, CI/CD)"

branches: ## The other branches set up with BRANCH=, with their ports
	@bash tools/branch-dev.sh list
