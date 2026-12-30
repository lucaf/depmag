# MILESTONE-0001 — Target-scoped package graph collection

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-08-27
**Status:** completed

Steps 1–3 of the implementation order in §13.1, delivered as one vertical
slice: effective context resolution, package graph collection through the Go
toolchain, and path canonicalization.

## Normative sources

| Section | What it governs |
|---|---|
| §2.1 | analysis is scoped to a build target, not a repository |
| §2.2 | which inputs belong to a result's identity |
| §2.2.1 | effective context: merge flags with the environment, reject conflicts |
| §2.2.2 | comparability: toolchain is metadata, overlay/modfile are identity |
| §3.1 | the package graph is authoritative; modules are aggregation |
| §5.1 | stdlib excluded from surface figures |
| §6.1 | exit codes: 0 completed, 2 could not analyse |
| §8.3 | analysis never depends on reporting |
| §9–§9.4 | the Go command as boundary, offline contract, module mode, canonicalization |
| §10.2 | test variants stay distinct nodes during analysis |

## Implemented

**`internal/gotool`** owns one environment for an analysis, so `go env`,
`go mod edit -json` and `go list` all observe the same one under the same
offline constraints. Discovering the context under different constraints than
the collection runs under would describe a different program than the one
measured.

**`internal/buildctx`** resolves the effective context. The distinction that
makes it correct: `go env` always reports a value, so an ambient default is a
*fallback a flag overrides*, while a value the user set explicitly is a
*competing assertion*. Only the second can conflict. Treating the first as an
assertion would have made every use of `--goos` or `--cgo` an error — the test
suite caught exactly that.

`declared_go`, `declared_toolchain` and `effective_toolchain` are recorded
separately. `go list -m -json` exposes the `go` directive but not `toolchain`;
`go mod edit -json` exposes both and does not write go.mod, verified by hash.

`-modfile` and `-overlay` become a repository-relative path plus a content
digest. The digest is what makes them comparable: the same path with different
contents is not the same input.

**`internal/collect`** is the only place that sees machine-local paths. It
imposes the resolved context back onto `go list`, so what was recorded and what
was measured cannot drift apart, and drops `Dir`, `Root`, `GoMod` and
`Replace.Dir` at the boundary.

**`internal/report`** renders. Reporting depends on results, never the reverse.

**`cmd/depmag`** parses flags and returns 0 or 2.

## Key code locations

```
internal/gotool/gotool.go     Runner, offline contract, go list decoding
internal/buildctx/buildctx.go Context, Resolve, ConflictError, FileRef
internal/model/model.go       PackageID, Package, Module, Graph, Counts
internal/collect/collect.go   Collect, canonicalization, ErrNoMatch
internal/report/report.go     Summary, JSON
cmd/depmag/main.go            flags, exit codes
```

## Fixtures and tests

Fixtures under `internal/collect/testdata/`: `twotargets`, `missingdep`,
`workspace`, `vendored`, `cgo`, `tags`.

Acceptance criteria and where each is proved:

| # | Criterion | Test |
|---|---|---|
| 1,2 | two targets reach different packages, asserted by membership | `TestTargetScopingIsByMembershipNotCount` |
| 3 | a pattern matching nothing is an error, no repository fallback | `TestZeroMatchTargetIsAnError`, `TestExitCodes` |
| 4 | the offline contract reaches the Go command | `TestOfflineContractReachesTheGoCommand` |
| 4 | no request is made to a module proxy, proved against a canary | `TestOfflineContractPreventsRequests` |
| 4 | a missing dependency fails and writes nothing | `TestMissingDependencyFailsOfflineWithoutDownloading` |
| 5 | module and workspace state byte-identical across a collection | `TestCollectionDoesNotMutateModuleState` |
| 6 | no machine-local path in either output | `TestNoMachineLocalPathsInOutput`, `TestDiagnosticsCarryNoMachineLocalPath` |
| 7 | cgo, tags, vendor, workspace, effective toolchain detected | `TestContextDetection` |
| 8 | conflicts rejected naming both sources | `TestConflictNamesBothSources`, `TestFlagConflictsOnlyWithAnExplicitEnvironmentValue` |
| 9 | JSON identical between equivalent runs | `TestJSONIsDeterministic` |
| 10 | `make check` green | verified |

Membership rather than counts, for criterion 2: two targets with equal counts
would pass a count-only test while the collector silently analysed the
repository.

## Verification

```text
make check:  OK   (gofmt, vet, test)
```

End to end against a six-dependency repository:

```text
depmag ./cmd/server     753 reachable, 529 with a module, 79 modules
depmag ./cmd/migrate    210 reachable,  20 with a module, 19 modules
```

Same repository, two binaries: **26.45× apart in packages associated with a
module**, 4.16× in modules, 3.59× in packages reachable. Naming the metric
matters — the largest ratio is 7.4× the smallest, so an unqualified "26×" would
be quoting the most favourable of three very different numbers.

A manifest-derived module count would report the same repository-wide value for
both targets.

```text
depmag ./cmd/nope                          exit 2
depmag                                     exit 2
GOFLAGS=-tags=oss depmag --tags enterprise exit 2, naming both sources
depmag --json ./cmd/migrate | shasum       identical across runs
```

**Three of those four invocations no longer run as written, from §13.1 step
10's commit onward.** The same note D1 and D6 carry, applied here for the same
reason: a recorded measurement whose command no longer runs, with nothing
saying so, is what that note exists to prevent. The measurements above are left
exactly as taken.

Step 10 replaced the bare `depmag TARGET...` positional form with §6.1's
subcommand grammar and refused `--json` by name pending step 16. Re-measured at
the step-10 repair commit on `internal/collect/testdata/tags`:

- `depmag ./cmd/nope` still exits 2, now as an unknown command rather than as a
  target matching nothing;
- `depmag` still exits 2, unchanged — no command, usage on stderr;
- `GOFLAGS=-tags=oss depmag --tags enterprise` exits 2 with `"--tags" is a
  flag, not a command; flags follow the command`, naming **neither** source.
  The §2.2.1 behaviour this line was evidence for is intact under the new
  grammar: `GOFLAGS=-tags=oss depmag surface --tags enterprise ./cmd/t` prints
  `conflicting build tags: --tags says "enterprise", GOFLAGS says "oss"; both
  change the analysed graph, so neither is chosen`. Stale transcript, not a
  regression;
- `depmag --json ./cmd/migrate | shasum` produces no canonical document at all:
  `--json` before a subcommand is a flag where a command belongs, and after one
  it is refused by name. Machine-readable output returns at step 16, and the
  determinism this line measured cannot be re-measured until then.

## A weak test found by the review, not by the suite

The `missingdep` fixture fails with *missing go.sum entry*, which happens
identically with and without the offline contract: it fails before a download
is ever attempted. As evidence that the contract works, it proved nothing.

The contract is proved on two levels. Reading `go env` shows it was
propagated: a Runner built without `--allow-download` reports `GOPROXY=off` and
`GOTOOLCHAIN=local`. That is necessary and not sufficient — a value can be set
and ignored, or another code path can reach the network.

`TestOfflineContractPreventsRequests` closes the gap with a canary module
proxy that counts what it is asked. The control runs the same tool on the same
fixture with `--allow-download`, and the canary **is** reached; the subject
runs the default path, and the canary receives **zero** requests while the
analysis exits 2. Without the control the subject would prove only that the
fixture cannot resolve.

The `missingdep` fixture still earns its place, for what it actually shows:
that a failed collection writes nothing and creates no go.sum.

Inferring a guarantee from a failure that has another cause is the same
mistake as testing a guard with inputs it already handles.

## Two defects found by the tests, not by inspection

**Ambient defaults treated as assertions.** `--cgo 0` conflicted with
`go env CGO_ENABLED=1`, making the flag unusable. Fixed by separating the
effective value from the explicitly set one.

**Machine paths in the failure path.** The zero-match diagnostic printed the
absolute path of the analysed directory. §9.4 applies to diagnostics too, and
the success-path test could not see it. Go command errors are now sanitized,
and a test covers the failure path.

## Non-semantic implementation decisions

- `PackageID` is the Go command's `ImportPath` verbatim, which keeps the
  synthetic variants a test-aware load produces as distinct nodes. They carry
  different import edges, so merging them during analysis would corrupt the
  graph; merging belongs at the reporting boundary (§10.2).
- Edges are kept only between packages inside the target's closure. An import
  leading outside it is not reachable from the target, and recording it would
  describe a graph the target does not have.
- `go list -e` is deliberately not used: a package the Go command cannot load
  is a fact about the analysis, and swallowing it would produce a graph that
  silently omits part of the program. Load errors are recorded as diagnostics.
- The summary avoids "external packages" and "direct dependencies". Separating
  third-party from first-party needs ownership classification, and "direct"
  needs the first-party closure and root derivation. Both are later work, and
  using the words now would claim a distinction this build has not made.

## Known follow-ups

- Resolved: the repository's own `PreToolUse` guard denied `go mod edit -json`,
  which is read-only. The rule now permits that exact form and nothing else,
  and normalizes go's global `-C` flag and an absolute path to the binary
  before deciding — `go -C . mod tidy` and `/usr/local/go/bin/go get x` were
  both permitted by the guard that shipped.
- Workspace collection resolves the context from the workspace root. Which
  modules are first-party in a workspace is ownership classification, and is
  the next milestone.
- `vendorPresent` checks `vendor/modules.txt` beside `go.mod` and treats an
  active workspace as disabling vendoring. Deeper vendor semantics arrive with
  the fixtures that need them.
- No `--config`, `--packages`, `--all-paths` yet; §6.1 declares them and they
  arrive with the commands that use them.

## Commits

Single commit; see `git log` for this milestone.
