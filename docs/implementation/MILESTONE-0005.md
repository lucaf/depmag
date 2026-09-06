# MILESTONE-0005 — Entry-edge direct-root derivation

**Date:** 2026-09-06
**Status:** completed

Implements §13.1 step 7 over ADR-0004 (Accepted, `cd7bf00`): direct roots and
their entry edges, derived from `F0` (§2.4, computed by MILESTONE-0004).

## Scope

Compute, for a collected target, the set of direct root modules (§2.5) and,
for each, its entry edges `E_X` (§2.6):

```text
X is a direct root  ⟺  ∃ (f -> p) with f ∈ F0, p external, module(p) = X
E_X = { (f -> p) : f ∈ F0, p external, module(p) = X }
```

Entry edges are stored explicitly on the result, per §2.6's own requirement -
"must be stored explicitly, not recomputed implicitly" - rather than
recomputed by whatever step 8 eventually does with them.

### Out of scope

No owner sets, no `R_X`, no attribution completeness, no retained-by-root vs
retained-via-local, no edge-removal impact. Those are §13.1 steps 6 and 8 and
are unbuilt. Step 7 does not need them: DEFECTS.md D7 and ADR-0004 both record
that entry edges are a closed formula over `F0` and `module(p)` alone, naming
no notion of traversal, crossing, or re-entry - the exact question steps 6 and
8 are blocked on until `R_X`'s behaviour is decided (it now is, by ADR-0004,
but step 6 itself is still not built here).

This is also why step 7 is implemented here, in `collect.go`, ahead of step 6
in code despite §13.1 listing 6 before 7: MILESTONE-0004 follow-up 10 already
flagged that ordering as a defect in the SPEC'S order, not a real dependency,
since `R_X` (step 6) is defined ON entry edges.

## Normative sources

| Section | What it governs |
|---|---|
| §2.5 | the direct-root definition and the frontier restriction |
| §2.6 | the entry-edge formula `E_X`, and the `DirectRoot` Go sketch |
| §8 | `DirectRoot`'s two fields, `Module` and `EntryEdges []Edge` |
| §13.1 | step 7's definition and its (defective) ordering relative to step 6 |
| ADR-0004 | confirms step 7 is unaffected by the re-entry decision; `R_X` and this step do not interact |
| DEFECTS.md D7 | measures the `reentry`/`./cmd/direct` graph this milestone's acceptance test uses, and states the entry-edge answer (`corp.example/y` is a root) by hand, before any code computed it |

## Deliverable

```
internal/model/model.go             +33 lines   Edge, DirectRoot types
internal/reach/reach.go            +113 lines   RootsInput, DirectRoots
internal/reach/reach_test.go       +189 lines   7 tests on constructed graphs
internal/collect/directroots_test.go (new)      2 acceptance tests on real `go list` graphs
internal/collect/collect.go         +31 lines   wiring, accessor
```

## What it decides

**`DirectRoots` scans every package in `F0`, not only the target's matched
packages.** A package can be in `F0` without being a seed - reached from a
seed by a first-party edge - and its own outgoing edges must still be
scanned for entry edges. Getting this wrong (scanning only the seeds) is
exactly the implementation the sentence ADR-0004 deleted from §3.4 would
have justified, and is what the acceptance test below catches by name.

**`p` is external exactly when `Ownership[ModuleOf[p]] == model.External`.**
A package with no `ModuleOf` entry (stdlib, `command-line-arguments`) is
silently skipped rather than treated as a candidate root - the same
fail-closed shape `FirstPartyClosure` uses for admission. `p` can never
itself be a member of `F0`, since `F0` admission requires
`Ownership == model.FirstParty`, mutually exclusive with `model.External`, so
no separate check against `F0` membership is needed on `p`'s side.

**Entry edges are grouped by owning module and sorted for determinism**:
`DirectRoots` by `Module`, `EntryEdges` by `(From, To)`. Nothing in §2.5/§2.6
orders `E_X`; the sort is this function's own contract with its callers, so
canonical output does not depend on Go's map iteration order.

**`DirectRoots` lives on `Result` directly, not on `model.Graph`.** Unlike
`FirstPartyClosure`, which ADR-0003 rule 2 explicitly places on `Graph`, §8
places `DirectRoot` as its own top-level type, not as a `Graph` field. The
unexported `directRoots` field and `DirectRoots()` accessor follow that
placement rather than extending `Graph`.

## Fixtures/tests

No new fixture data was added. Both acceptance cases specified in this
milestone's brief are already present, edge for edge, in
`internal/collect/testdata/reentry` (built for MILESTONE-0004):

- **`./cmd/direct`** - `corp.example/y` IS a direct root, with entry edges
  `cmd/direct -> x` and `f -> y`. This is the case the sentence deleted from
  §3.4 by ADR-0004 claimed was impossible, measured false in DEFECTS.md D7.
  Pinned by name in `TestDirectRootsFrontierExtendsThroughReEnteredF0Member`.

- **`./cmd/reentry`** - **decision, with evidence**: this target already IS
  §11.2's frontier-root fixture, edge for edge:

  | §11.2 shape | `reentry`, `./cmd/reentry` |
  |---|---|
  | `target -> X/x` (external) | `cmd/reentry -> corp.example/x` |
  | `X/x -> F/f` (first-party) | `corp.example/x -> example.com/re/f` |
  | `F/f -> Y/y` (external) | `example.com/re/f -> corp.example/y` |
  | `Y/y -> Z/z` (external) | `corp.example/y -> corp.example/z` |

  §11.2 expects `F0 = {target}` and `direct roots = {X}` (`Y` is NOT a root).
  The `F0` half was already pinned by name, before this milestone, by
  `TestFirstPartyClosureStopsAtExternalEvenWhenItReenters` in
  `internal/collect/firstparty_test.go`. What was missing - and is what this
  milestone adds - is any assertion about direct roots, since step 7 did not
  exist before now. `impact(X)` and `who Z` are §11.2 lines that belong to
  steps 8/11 and are correctly left unbuilt. Pinned by
  `TestDirectRootsFrontierRootFixtureExcludesReEnteredModule`, which also
  guards that `corp.example/y` and `corp.example/z` are actually reachable in
  this target's graph before asserting their exclusion, so the negative
  assertion is not vacuous.

  §11.2 illustrates `F/f` as "e.g. a workspace module asserted first-party";
  here `f` is first-party because it shares the target's own module
  (`example.com/re`), not by a separate assertion. That difference is
  immaterial to §2.4-§2.6, which classify by `Ownership` alone and name no
  mechanism for how a module became first-party - MILESTONE-0004's own
  follow-up 4 already treats a same-module first-party edge as
  interchangeable with an asserted one for the identical reason.

`internal/reach/reach_test.go` adds seven constructed-graph tests (multi-hop
F0 scanning, moduleless-package skip, local/first-party skip, multi-edge
grouping under one module, deterministic module ordering, empty-F0, and
no-external-edges), for the same reason `internal/reach`'s F0 tests are
constructed: pinning behaviour - determinism, the moduleless/local/first-party
skip conditions - that no real `go list` graph can isolate as cleanly as a
hand-built one.

## Verification

```text
make check: OK
```

`go build ./...`, `go vet ./...` and `gofmt -l` are clean. Targeted:
`go test ./internal/reach/... ./internal/collect/... -run DirectRoots -v` -
9 tests, all passing.

## Non-semantic implementation decisions

**A new `model.Edge` type**, `{From, To PackageID}`. §2.6's Go sketch names
`EntryEdges []Edge` and §8.1 names `EntryEdgesRemoved []Edge` but neither
section states `Edge`'s fields; the direction matches `Graph.Edges`'
adjacency convention (package -> imported package).

**No JSON tags on `Edge` or `DirectRoot` yet.** Consistent with `Graph.Edges`
and `Graph.FirstPartyClosure`, which also carry none: nothing exported at the
result's top level holds a value of either type yet (steps 8+ and the CLI are
the first consumers), so no emission shape is guessed at here.

## Known follow-ups

1. **§13.1's own step ordering (6 before 7) is unrepaired.** Pre-existing
   (MILESTONE-0004 follow-up 10, DEFECTS.md D7), and out of scope for a
   read-only spec: whoever takes step 6 inherits it.
2. **JSON emission for direct roots is undecided.** §8 gives `DirectRoot` no
   emission rule the way `matched_packages` has one; `Result.directRoots`
   stays unexported, exactly as `Result.graph` does for `F0`, until a
   consumer (step 8, or the CLI) needs one.
3. **`Result.DirectRoots()` hands out the live slice's live `EntryEdges`
   sub-slices.** A downstream mutation would corrupt the result. This extends
   the pre-existing pattern MILESTONE-0004 follow-up 6 already recorded for
   `Graph()`/`FirstPartyClosure()`, rather than introducing a new one.

## Commits

See `git log` for this branch's commit carrying this record.
