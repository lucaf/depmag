# Known defects

Verified defects in the implementation, each reproduced before being recorded.

This file exists because ADR-0003 r7 scoped two defects out of its own change
as "filed separately" when no filing existed anywhere in the repository. A
defect scoped out on the strength of a filing that does not exist is a defect
lost. Recording one here is what "filed separately" is allowed to mean.

An entry states what was measured, not what was inferred. When a defect is
fixed, move it to **Fixed** with the commit that fixed it and the test that
pins it; a defect list that outlives its fixes misleads the next session
exactly as a stale pending-decisions list does.

---

## Open

### D1 — Absolute path reaches the canonical `target` field

Violates `spec/depmag_spec.md` §9.4 — *"`go list -json` emits machine-local
absolute paths … These must be stripped or normalized at the collection
boundary and must never reach canonical output"* — and the `CLAUDE.md` core
constraint *"Canonical output must not contain machine-local absolute paths."*

Measured at `00c3afd`, from the repository root:

```text
$ depmag --json /Users/luca/Desktop/luca/Desktop/MyCode/DepCrawl/internal/model
  target: ["/Users/luca/Desktop/luca/Desktop/MyCode/DepCrawl/internal/model"]
```

The pattern is echoed verbatim into the canonical output. §9.4 is about
`Dir`, `Root`, `GoMod` and `Replace.Dir` — the fields `go list` emits — and the
target field is a separate path into the same canonical document, which the
normalization at the collection boundary does not cover.

**Severity:** the canonical output is not machine-independent, so two runs of
the same analysis on different machines differ. Anything comparing canonical
documents across machines is affected.

**Not in scope for ADR-0003.** That ADR neither creates nor widens this:
`matched_packages` carries import paths only, and `Match` reports absolute
patterns in *cleaned* form — measured, `<abs>/x/../cmd/...` yields
`Match=["<abs>/cmd/..."]` — so rule 5's comparison is unaffected either way.

### D2 — The tool cannot run from a pure workspace root

`(*gotool.Runner).Directives` invokes `go mod edit -json` unconditionally
(`internal/gotool/gotool.go:190`). That subcommand requires a `go.mod`, which
a pure workspace root — a directory holding `go.work` and no `go.mod` — does
not have.

Measured: from such a root, the tool fails with `go mod edit -json: go.mod
file not found`. From a member directory it runs normally.

Related toolchain behaviour, measured on go1.26.3, and *not* itself a defect:

```text
$ cd <workspace root> && go list ./...
pattern ./...: directory prefix . does not contain modules listed in go.work
or their selected dependencies
```

so `./...` does not span a workspace from its root regardless of this defect.

**Severity:** the workspace geometry the spec describes is unusable from its
natural working directory.

**Shapes two arguments in ADR-0003** — Alternative D's pricing argument, and
the §4.3.1 example respell — both of which assume the workspace root is not a
usable working directory today. If this is fixed, both must be revisited.

---

## Fixed

None yet.
