#!/usr/bin/env bash
# The Makefiles' promises, without starting anything (make test): every command exists for the three apps, production
# runs main only, BRANCH= never reaches production, and fclean names nothing that must stay.
set -euo pipefail
cd "$(dirname "$0")/.."
unset MAKEFLAGS MFLAGS MAKELEVEL BRANCH
fail() { echo "make-test: $1" >&2; exit 1; }
for a in ravazque awards memoriam; do
  for c in dev dev-live dev-down dev-logs ps production production-down production-logs test clean fclean re; do
    grep -qE "^$a-$c:" <(make -pnq help 2>/dev/null) || fail "make $a-$c is missing"
  done
  # a copy of the repository's Makefiles on another branch: production must stop before anything else
  t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
  mkdir "$t/tools" "$t/$a"; cp tools/app.mk tools/help.awk "$t/tools/"; cp "$a/Makefile" "$t/$a/"; git -C "$t" init -q -b other
  out=$(make -C "$t/$a" on-main 2>&1) && fail "$a: production accepted the branch other"
  grep -q "Production runs main only" <<<"$out" || fail "$a: production stopped for another reason: $out"
  plan=$(make -s -C "$t/$a" -n production 2>/dev/null || true) # the copy has no settings, so the plan stops early: only its start counts
  [[ ${plan%%$'\n'*} == *"branch --show-current"* ]] || fail "$a: production does not check the branch first"
  git -C "$t" symbolic-ref HEAD refs/heads/main; make -s -C "$t/$a" on-main || fail "$a: production refused main"
  wipe=$(make -s -C "$t/$a" -f - show <<<$'include Makefile\nshow: ; @echo \'$(GENERATED) $(WIPE) $(DEV_VOLUMES)\'')
  for w in $wipe; do case "$w" in *.env*|*certs*|*holygraph*|*campus*|*pool*|*_consent|*compose*|/*|.|..) fail "$a: clean or fclean would delete $w" ;; esac; done
  rm -rf "$t"
done
out=$(make production BRANCH=x 2>&1) && fail "BRANCH= reached production"
grep -q "^BRANCH= is for" <<<"$out" || fail "BRANCH= with production stopped for another reason: $out"
echo "make-test: ok"
