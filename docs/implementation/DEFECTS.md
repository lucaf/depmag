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
boundary and must never reach canonical output."*

Re-measured at `6204c93`, the last commit to touch the product, from the
repository root. The stamp this entry used to carry named a commit that is not
in this repository - the transcript below was taken against a predecessor tree
- so it has been re-taken here rather than restored:

```text
$ depmag --json /Users/luca/Desktop/depmag-fixed/internal/model
  target: ["/Users/luca/Desktop/depmag-fixed/internal/model"]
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

### D4 — The gate's signal-handling case never signals during verification

A governance-suite defect rather than a product one, recorded here because
this file is what "filed separately" is allowed to mean.

`ai-governance/scripts/test.sh` has a case whose purpose is that a signal
arriving while `accept.sh` runs `make check` must not leave `main` moved. Its
killer loop fires as soon as the target process exists, which is before the
gate reaches its check.

Measured by writing a sentinel from the slow fixture's own check script and
looking for it afterwards:

```text
VACUITY: the signal arrived BEFORE make check started   (three runs of three)
```

So what the case exercises is the trap during the precondition phase, where
`main` has not moved for reasons unrelated to the trap. It passes without
measuring the property in its heading.

Found while adding the decision-ledger freeze, which shifted the suite's
timing enough to expose a second, separate defect in the same case: the signal
was sent to the wrapper subshell rather than to the gate, so the gate survived
it, finished its check and merged after the assertion had already read `main`
and passed. That half is fixed — the background job now `exec`s the gate, so
the recorded pid is the gate itself — and it accounted for an intermittent
failure of roughly one run in twenty-five.

**Severity:** the boundary it claims to test is real and is tested elsewhere by
the acceptance gate's own re-checks; what is missing is coverage of the signal
window specifically. No product behaviour is affected.

**Fix designed, deliberately deferred.** The killer must wait for evidence
that the check started — the same sentinel used to measure this — before
signalling, rather than for the process to exist. Deferred because it is a
different case from the one being changed, and because a fix written in the
same breath as the measurement would not have been reviewed against anything.

---

## Fixed

### D3 — Symlinked analysis roots were compared inconsistently

**Fixed.** One side of an analysis-root comparison was canonicalized through
symbolic links and the other was not. On macOS this appeared under `/tmp`, but
the defect applied to any checkout reached through a symlink.

Both operands are now canonicalized. The regression test
`TestAnalysisRootIsFoundThroughASymlinkedWorkingDirectory` creates its own
symlink, so the property is tested independently of host directory layout.
