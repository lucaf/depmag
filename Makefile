# DepMag verification.
#
# `make check` answers one question: is DepMag correct?
#
# CI runs it, and a human runs it before trusting a change.
#
# Every target no-ops until the project has a go.mod.

SHELL := /bin/sh
GO ?= go
GOFMT ?= gofmt

MODULE_FILES := go.mod go.sum go.work go.work.sum
HAVE_GO := $(wildcard go.mod)

# Fixture and vendored trees are data, not project source: fixture .go files
# are deliberately malformed or unformatted, and vendor/ is not ours to format.
# They are excluded at traversal, not filtered from the output: gofmt reports a
# parse error on a malformed fixture, and filtering the list would hide it.
FIND_EXCLUDE := -not -path './vendor/*' -not -path '*/vendor/*' \
                -not -path './testdata/*' -not -path '*/testdata/*'

# A governed session's client may reset TMPDIR after the launcher exports it
# (DEFECTS.md D36), so recipe shells take the candidate's directory from
# GOTMPDIR, which the launcher sets alike and which survives. Outside a
# governed session the developer's own TMPDIR is correct and is left alone.
# A governed session with no GOTMPDIR is a misconfiguration, not a case to
# degrade through: every target fails, `help` included, rather than leaving
# temporary files at the shared root. `strip` tests emptiness only; the
# exported value is GOTMPDIR verbatim, since stripping collapses repeated
# spaces inside a path.
ifeq ($(DEPMAG_GOVERNED),1)
ifeq ($(strip $(GOTMPDIR)),)
$(error governed session with no GOTMPDIR; start the session through ai-governance/scripts/launch.sh rather than leaving TMPDIR at the shared root)
endif
override TMPDIR := $(GOTMPDIR)
export TMPDIR
endif

.PHONY: check check-go check-nonexec check-fmt check-vet check-yaml check-test check-governance check-enforcement help

## check: everything. What CI and the agent completion adapters run.
##
## The module-state comparison wraps the whole sequence, not just the tests.
## `go vet` loads packages and can write go.sum for a missing dependency the
## same way `go test` does, so guarding only the test step left half the
## sequence unguarded. Spec §9.3 requires analysis never to mutate the
## repository, and the same standard applies to verifying it.
##
## It lives here rather than in a client hook so that the invariant holds
## wherever the canonical command runs: a developer's shell, CI, or an agent
## completion adapter.
check:
	@before=`shasum $(MODULE_FILES) 2>/dev/null | shasum`; \
	$(MAKE) --no-print-directory check-nonexec check-test; rc=$$?; \
	after=`shasum $(MODULE_FILES) 2>/dev/null | shasum`; \
	if [ "$$before" != "$$after" ]; then \
		echo "FAIL check: running the checks changed module state"; \
		echo "  restore go.mod/go.sum and resolve the dependency change deliberately"; \
		exit 1; \
	fi; \
	if [ $$rc -ne 0 ]; then exit $$rc; fi; \
	echo "OK  make check"

## check-go: gofmt, vet, test. A convenience for iterating on Go code.
##
## `check` does not use it. The composition there is check-nonexec plus
## check-test, and this target straddles both sides of that split, so it is
## reachable only by typing it. Kept because the fast path is worth having
## while the governance suite is the slow part; named here so the next reader
## does not wire it back into `check` on the assumption that it belongs.
check-go: check-fmt check-vet check-test

## check-nonexec: everything in `check` that does not execute candidate code.
##
## Hooks run outside the sandbox, and there is no per-hook sandbox setting: a
## Claude Code hook entry is type/command/timeout/async/asyncRewake/shell/if/
## statusMessage/args, and nothing in it isolates the process. So the
## completion hook must not be the thing that runs `go test`. Measured on
## Claude Code 2.1.259: the same _test.go writes spec/, GOVERNANCE.md, go.mod
## and .claude/settings.json when the Stop hook invokes it, and is refused
## when the agent invokes it through the Bash tool. Codex is documented the
## same way and expected to behave the same; that was not measured here.
##
## Of the five targets only check-test executes candidate code. check-fmt
## parses, check-vet compiles without running, check-yaml reads text, and check-governance runs
## authority-owned scripts.
##
## This also reorders which failure surfaces first, deliberately: `check`
## stops at its first failing goal, so a broken test used to hide a broken
## governance suite and now does not.
check-nonexec: check-fmt check-vet check-yaml check-governance

## check-fmt: gofmt, excluding fixture and vendored trees.
check-fmt:
ifeq ($(HAVE_GO),)
	@echo "skip check-fmt        (no go.mod yet)"
else
	@files=`find . -name '*.go' $(FIND_EXCLUDE)`; \
	if [ -z "$$files" ]; then echo "ok  check-fmt        (no go files)"; exit 0; fi; \
	errs=`$(GOFMT) -l $$files 2>&1 >/dev/null`; \
	if [ -n "$$errs" ]; then echo "$$errs"; echo "FAIL check-fmt: gofmt could not parse"; exit 1; fi; \
	out=`$(GOFMT) -l $$files`; \
	if [ -n "$$out" ]; then echo "unformatted:"; echo "$$out"; echo "FAIL check-fmt"; exit 1; fi; \
	echo "ok  check-fmt"
endif

## check-vet: go vet.
check-vet:
ifeq ($(HAVE_GO),)
	@echo "skip check-vet        (no go.mod yet)"
else
	@$(GO) vet ./... || { echo "FAIL check-vet"; exit 1; }
	@echo "ok  check-vet"
endif

## check-yaml: no tabs in workflow YAML.
##
## YAML forbids tabs for indentation. A tab makes GitHub
## Actions refuse to parse the workflow, so the checks stop
## running rather than fail -- the one failure mode CI
## cannot report on itself.
##
## awk, not grep: BSD grep has no -P, and a grep line ending
## in || echo ok prints the reassurance when the tool itself
## errors. awk exits non-zero only when it matched.
##
## FNR, not NR: NR counts across every file in the glob, so a
## second workflow would make the reported line wrong.
check-yaml:
	@awk '/\t/{print FILENAME ":" FNR ": tab in YAML"; b=1} END{exit b}' \
		.github/workflows/*.yml || { echo "FAIL check-yaml"; exit 1; }
	@echo "ok  check-yaml"

## check-test: go test. The module-state invariant is enforced by `check`,
##             around the whole sequence, so it is not repeated here.
check-test:
ifeq ($(HAVE_GO),)
	@echo "skip check-test       (no go.mod yet)"
else
	@$(GO) test -timeout=30m ./... || { echo "FAIL check-test"; exit 1; }
	@echo "ok  check-test"
endif

## check-governance: shared launcher, boundary, verification, and acceptance tests.
check-governance:
	@ai-governance/scripts/test.sh

## check-enforcement: measure that the installed client enforces the adapter.
##
## Deliberately outside `check`. The conformance suite proves the launcher says
## the right thing to a mock client; this asks whether a real one does it. That
## needs the client installed, and settles a claim about a version rather than
## about the code, so CI has no reason to carry it.
check-enforcement:
	@ai-governance/enforcement/run.sh

## help: list targets.
help:
	@grep -h '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
