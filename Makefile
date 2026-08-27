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

## check: everything. What CI runs.
check: check-go
	@echo "OK  make check"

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

## check-test: go test, and prove the run did not mutate module state.
##             `go test` writes go.sum when a dependency is missing; spec §9.3
##             requires analysis never to mutate the repository, and the same
##             standard applies to verifying it.
check-test:
ifeq ($(HAVE_GO),)
	@echo "skip check-test       (no go.mod yet)"
else
	@before=`shasum $(MODULE_FILES) 2>/dev/null | shasum`; \
	$(GO) test ./...; rc=$$?; \
	after=`shasum $(MODULE_FILES) 2>/dev/null | shasum`; \
	if [ "$$before" != "$$after" ]; then \
		echo "FAIL check-test: running the tests changed module state"; \
		echo "  restore go.mod/go.sum and resolve the dependency change deliberately"; \
		exit 1; \
	fi; \
	if [ $$rc -ne 0 ]; then echo "FAIL check-test"; exit $$rc; fi; \
	echo "ok  check-test"
endif

## help: list targets.
help:
	@grep -h '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
