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

.PHONY: check check-go check-fmt check-vet check-test help

## check: everything. What CI runs, and what the Stop hook runs.
##
## The module-state comparison wraps the whole sequence, not just the tests.
## `go vet` loads packages and can write go.sum for a missing dependency the
## same way `go test` does, so guarding only the test step left half the
## sequence unguarded. Spec §9.3 requires analysis never to mutate the
## repository, and the same standard applies to verifying it.
##
## It lives here rather than in a hook so that the invariant holds wherever the
## canonical command runs - a developer's shell, CI, or the Stop hook - instead
## of only in the one caller that remembered to check.
check:
	@before=`shasum $(MODULE_FILES) 2>/dev/null | shasum`; \
	$(MAKE) --no-print-directory check-go; rc=$$?; \
	after=`shasum $(MODULE_FILES) 2>/dev/null | shasum`; \
	if [ "$$before" != "$$after" ]; then \
		echo "FAIL check: running the checks changed module state"; \
		echo "  restore go.mod/go.sum and resolve the dependency change deliberately"; \
		exit 1; \
	fi; \
	if [ $$rc -ne 0 ]; then exit $$rc; fi; \
	echo "OK  make check"

## check-go: gofmt, vet, test.
check-go: check-fmt check-vet check-test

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

## check-test: go test. The module-state invariant is enforced by `check`,
##             around the whole sequence, so it is not repeated here.
check-test:
ifeq ($(HAVE_GO),)
	@echo "skip check-test       (no go.mod yet)"
else
	@$(GO) test ./... || { echo "FAIL check-test"; exit 1; }
	@echo "ok  check-test"
endif

## help: list targets.
help:
	@grep -h '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
