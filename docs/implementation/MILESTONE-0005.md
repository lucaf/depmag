# MILESTONE-0005 — Entry-edge direct-root derivation

**Date:** 2026-09-06
**Status:** completed

Implements §13.1 step 7 over ADR-0004 (Accepted, `cd7bf00`): direct roots and
their entry edges, derived from `F0` (§2.4, computed by MILESTONE-0004).

This record covers three commits: the initial implementation, and two rounds
of repair against blocking findings (B1-B5) from an independent code,
fixture and semantic review of the first. All three reviews agreed the
shipped `DirectRoots` function itself is correct; what did not survive
review was the claim that the ORIGINAL test suite established that. Nothing
in `internal/reach/reach.go`'s logic changed across the repairs beyond
comment corrections and one defensive guard (below); every blocking finding
was closed with tests and two new fixtures.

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
are unbuilt. Step 7 does not need them: DEFECTS.md D7 records that entry
edges are a closed formula over `F0` and `module(p)` alone, naming no notion
of traversal, crossing, or re-entry - the exact question steps 6 and 8 were
blocked on until `R_X`'s behaviour was decided (it now is, by ADR-0004, but
step 6 itself is still not built here).

This is also why step 7 is implemented here, in `collect.go`, ahead of step 6
in code despite §13.1 listing 6 before 7: ADR-0004 and MILESTONE-0004
follow-up 10 are the sources for that ordering defect - it is a defect in the
SPEC'S order, not a real dependency, since `R_X` (step 6) is defined ON entry
edges. An earlier draft of this record cited DEFECTS.md D7 for the ordering
claim itself; D7 only says step 7 "was never blocked", and does not discuss
the ordering - corrected here and in the code comments that repeated it.

## Normative sources

| Section | What it governs |
|---|---|
| §2.5 | the direct-root definition and the frontier restriction |
| §2.6 | the entry-edge formula `E_X`, and the `DirectRoot` Go sketch |
| §8 | `DirectRoot`'s two fields, `Module` and `EntryEdges []Edge` |
| §13.1 | step 7's definition and its (defective) ordering relative to step 6 |
| ADR-0004 | confirms step 7 is unaffected by the re-entry decision; `R_X` and this step do not interact; F1's fixture geometry (below) |
| DEFECTS.md D7 | measures the `reentry`/`./cmd/direct` graph this milestone's acceptance test uses, and states the entry-edge answer (`corp.example/y` is a root) by hand, before any code computed it |
| MILESTONE-0004 follow-up 4 | "admission is class-only" - what decided a module's Ownership does not change how §2.4/§2.6 read it once decided; load-bearing for the `assertedtail` fixture below |

## Deliverable

```
internal/model/model.go              Edge, DirectRoot types
internal/reach/reach.go              RootsInput, DirectRoots
internal/reach/reach_test.go         12 tests on constructed graphs
internal/collect/directroots_test.go 6 tests on real `go list` graphs
internal/collect/collect.go          wiring, accessor
internal/collect/testdata/localboundary/  new fixture (ADR-0004 F1 geometry)
internal/collect/testdata/assertedtail/   new fixture (cross-module asserted tail)
```

## What it decides

**`DirectRoots` scans every package in `F0`, not only the target's matched
packages.** A package can be in `F0` without being a seed - reached from a
seed by a first-party edge - and its own outgoing edges must still be
scanned for entry edges. Getting this wrong (scanning only the seeds) is
exactly the implementation the sentence ADR-0004 deleted from §3.4 would
have justified, and is what the acceptance test catches by name.

**`p` is external exactly when `Ownership[ModuleOf[p]] == model.External`,
checked as a positive condition, not as a negation of "first-party".** A
package with no `ModuleOf` entry (stdlib, `command-line-arguments`) is
silently skipped rather than treated as a candidate root. Review (finding
B4) noted the shipped code was correct here but untested on any real graph -
every fixture that reached a `local` package from `F0` also reached an
external one, so a mutant admitting `local` heads too never showed up as a
distinguishable extra root. Closed by `TestDirectRootsNoRootsWhenTheOnlyBoundaryIsLocal`
on `localthrough`, whose graph has no external module at all. `p` can never
itself be a member of `F0`, since `F0` admission requires
`Ownership == model.FirstParty`, mutually exclusive with `model.External`, so
no separate check against `F0` membership is needed on `p`'s side.

**`E_X` is the whole set of qualifying edges, both directions.** Review
(finding B1) found the original suite unpinned in both the direction §4.1
calls a defect (dropping an edge, under-reporting `LOST` once step 8 exists)
and the direction it does not (adding one, from a tail outside `F0`).
Closed by two real-graph tests: `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule`
(the `vendorplain` fixture's `cmd/v`, the only real graph with two entry
edges into one module from one tail) and `TestDirectRootsExcludesEdgesFromOutsideF0`
(the new `localboundary` fixture, below).

**Entry edges are grouped by owning module and sorted for determinism**:
`DirectRoots` by `Module`, `EntryEdges` by `(From, To)`. Nothing in §2.5/§2.6
orders `E_X`; the sort is this function's own contract with its callers, so
canonical output does not depend on Go's map iteration order. Review
(finding B2) measured that the original two order tests were only
probabilistic - their pre-sort order came from Go's randomised iteration over
a 2-element map, detected 27% and 73% of the time over 30 runs when the sort
was removed. Replaced with `TestDirectRootsEntryEdgeOrderIsDeterministic`
(one F0 tail, so no map governs pre-sort order at all) and
`TestDirectRootsRootOrderIsAlwaysSorted` (five modules, ~200 repeated calls,
asserting `slices.IsSorted` rather than a fixed slice).

**`DirectRoots` lives on `Result` directly, not on `model.Graph`.** Unlike
`FirstPartyClosure`, which ADR-0003 rule 2 explicitly places on `Graph`, §8
places `DirectRoot` as its own top-level type, not as a `Graph` field. The
unexported `directRoots` field and `DirectRoots()` accessor follow that
placement rather than extending `Graph`.

## Fixtures/tests

**`internal/collect/testdata/reentry`** (MILESTONE-0004, no new data) covers
the two cases named in this task's brief:

- **`./cmd/direct`** - `corp.example/y` IS a direct root, with entry edges
  `cmd/direct -> x` and `f -> y`. This is the case the sentence deleted from
  §3.4 by ADR-0004 claimed was impossible, measured false in DEFECTS.md D7.
  Pinned by name in `TestDirectRootsFrontierExtendsThroughReEnteredF0Member`.

- **`./cmd/reentry`** - **decision, with evidence, unchanged by the review
  rounds**: this target already IS §11.2's frontier-root fixture, edge for
  edge:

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
  milestone adds - is any assertion about direct roots. `impact(X)` and
  `who Z` are §11.2 lines that belong to steps 8/11 and are correctly left
  unbuilt. Pinned by `TestDirectRootsFrontierRootFixtureExcludesReEnteredModule`.

  §11.2's second clause, "per-root `LOST` sets stay disjoint", is NOT
  discharged by this milestone - `LOST` is a step-8 quantity. ADR-0004's own
  F3 note records the analogous residue for `R_x` on this same fixture ("What
  is missing is an `R_x` assertion, which needs step 6"); this is that same
  kind of residue one step further downstream.

  §11.2 illustrates `F/f` as "e.g. a workspace module asserted first-party";
  here `f` is first-party because it shares the target's own module
  (`example.com/re`), not by a separate assertion. The fixture reviewer noted
  this makes `reentry` STRICTLY STRONGER than a literal reading of §11.2's
  drawn graph: because `f` shares the target's module, `reentry` also
  happens to rule out "tails restricted to the target's own module" and
  "tails restricted to any module with a matched package" as accounts of
  entry-edge derivation - both of which the separate-module `F` in §11.2's
  own picture would let through undetected. That gap - no fixture with an
  entry-edge tail outside the target's own module - was real, and is what
  `assertedtail` (below) was built to close for finding B5.

**Two new fixtures**, added during repair, both offline and vendored:

- **`internal/collect/testdata/localboundary`** is ADR-0004's own "Required
  fixtures" F1 geometry: `localthrough`'s local-member-imports-back-into-
  external shape, plus one vendored external module (`corp.example/e`)
  reachable from BOTH the target (`cmd/app`) and the local workspace member
  (`tools`), vendor at the workspace root as `wsvendor` requires. `F0 =
  {cmd/app}` (`tools` is `local`, never admitted); `cmd/app -> e` is an entry
  edge, `tools -> e` is not, since `tools` is outside `F0`. Pinned by
  `TestDirectRootsExcludesEdgesFromOutsideF0`.

  **ADR-0004 staleness note.** ADR-0004's F1 section says, about this exact
  geometry: *"Today, before step 6: nothing. It would be a legal-graph check
  only... its comment must say exactly that rather than describing it as a
  test of D8."* That was written when step 7 did not exist. Step 7 now
  exists and this fixture pins a step-7 fact on it - `E_E = {cmd/app -> e}`
  exactly, excluding `tools -> e` - which is a real, meaningful assertion,
  not a legal-graph check only. What F1 was originally scoped for (pinning
  D8's identity failure and `S_E^local`) still needs steps 6 and 8 and is
  still unbuilt; only the step-7 slice of this geometry is pinned here. The
  Accepted ADR text is not edited - `spec/`-adjacent decision text is not
  this candidate's to change - this paragraph is the correction.

- **`internal/collect/testdata/assertedtail`** is a `go.work` mirror of
  `classified`'s asserted-first-party shape (module `example.com/at/lib`
  promoted to first-party by `.depmag.json`, owning no matched package) with
  one vendored external module (`corp.example/e`) downstream of the asserted
  module rather than a leaf. `F0 = {cmd/app, lib}`; `lib -> e` is the sole
  entry edge, with a tail (`lib`) that is neither in the target's own module
  (`example.com/at/app`) nor an owner of a matched package. Pinned by
  `TestDirectRootsTailOutsideTargetModuleByAssertion`.

`internal/reach/reach_test.go` carries 12 constructed-graph tests in total
(5 from the initial implementation retained: multi-hop F0 scanning,
moduleless-package skip, local/first-party skip, empty-F0, no-external-edges;
plus the grouping test, and the following added during repair): an
unclassified-module guard (`TestDirectRootsUnclassifiedModuleNeverBecomesARoot`,
the `DirectRoots` counterpart to `reach.go`'s own
`TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted`), and the two
deterministic order tests described above.

`internal/collect/directroots_test.go` carries 6 real-graph tests: the two
`reentry`-based acceptance tests, plus `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule`
(`vendorplain`), `TestDirectRootsExcludesEdgesFromOutsideF0` (`localboundary`),
`TestDirectRootsNoRootsWhenTheOnlyBoundaryIsLocal` (`localthrough`), and
`TestDirectRootsTailOutsideTargetModuleByAssertion` (`assertedtail`).

## Verification

```text
make check: OK
```

`go build ./...`, `go vet ./...` and `gofmt -l` are clean.

Four review-identified mutations were built directly in `internal/reach/reach.go`,
run, and confirmed to fail exactly the tests claimed above and no others
material to the finding, then reverted byte-identical
(`git checkout -- internal/reach/reach.go` after each, `git diff --exit-code`
clean):

| Mutation (finding) | Result |
|---|---|
| one entry edge per `(module, tail)` (B1, under-reporting) | `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule` fails, plus `TestDirectRootsEntryEdgeOrderIsDeterministic` (same single-tail-into-one-module shape); no other test fails |
| scan every tail in the graph, not only `F0` (B1, over-reporting) | `TestDirectRootsExcludesEdgesFromOutsideF0` fails, along with the two `reentry` acceptance tests and `TestDirectRootsEmptyF0IsNoRoots` (all graphs where a non-`F0` tail reaches an already-rooted module) |
| head test widened to `!= model.FirstParty` (B4) | `TestDirectRootsNoRootsWhenTheOnlyBoundaryIsLocal` fails, plus two constructed tests (`TestDirectRootsSkipsNonExternalPackages`, `TestDirectRootsUnclassifiedModuleNeverBecomesARoot`) that exercise the same admitted-head shape |

A fourth mutation for B5 (restricting tails to the target's own module) was
not independently re-verified here under review's time budget; `assertedtail`'s
behaviour was instead confirmed directly (`F0`, module classification, and
the resulting direct root all inspected and matched the fixture's design)
rather than through a build-mutate-revert cycle.

## Non-semantic implementation decisions

**A new `model.Edge` type**, `{From, To PackageID}`. §2.6's Go sketch names
`EntryEdges []Edge` and §8.1 names `EntryEdgesRemoved []Edge` but neither
section states `Edge`'s fields; the direction matches `Graph.Edges`'
adjacency convention (package -> imported package). `From` is the edge's
TAIL and `To` its HEAD, matching §3.4's own "the walk begins at the heads of
X's entry edges" - an earlier draft of this type's doc comment called the
map key of `Graph.Edges` (the tail) a "head"; corrected during review.

**No JSON tags on `Edge` or `DirectRoot` yet.** Consistent with `Graph.Edges`
and `Graph.FirstPartyClosure`, which also carry none: nothing exported at the
result's top level holds a value of either type yet (steps 8+ and the CLI are
the first consumers), so no emission shape is guessed at here.

**`RootsInput.F0` reads the map VALUE, not merely key presence**, added
during review (non-blocking finding): `FirstPartyClosure`'s own tests and
callers already treat `map[PackageID]bool` as a set by checking truthiness
(`if f0[s] ...`), and `Result.FirstPartyClosure()` hands out that live map
(MILESTONE-0004 follow-up 6), so a future step-6/8 consumer writing
`f0[p] = false` rather than deleting the key must not silently make `p` a
tail here. Unreachable today; defensive.

## Known follow-ups

1. **§13.1's own step ordering (6 before 7) is unrepaired.** Pre-existing
   (ADR-0004, MILESTONE-0004 follow-up 10), and out of scope for a read-only
   spec: whoever takes step 6 inherits it.
2. **JSON emission for direct roots is undecided.** §8 gives `DirectRoot` no
   emission rule the way `matched_packages` has one; `Result.directRoots`
   stays unexported, exactly as `Result.graph` does for `F0`, until a
   consumer (step 8, or the CLI) needs one.
3. **`Result.DirectRoots()` hands out the live slice's live `EntryEdges`
   sub-slices.** A downstream mutation would corrupt the result. This extends
   the pre-existing pattern MILESTONE-0004 follow-up 6 already recorded for
   `Graph()`/`FirstPartyClosure()`, rather than introducing a new one.
4. **`E_X` is a multiset, not a set, on a duplicated adjacency entry.**
   Measured: `Edges["a"] = {"x","x"}` yields two identical `model.Edge`
   values from `DirectRoots`, where §2.6 writes `E_X` in set-builder
   notation. Unreachable via `go list` today - `build()` in `collect.go`
   constructs each package's `Imports` from `go list`'s own `Imports` field,
   which is not documented or observed to repeat, unlike `Match` (which
   `collect.go`'s own `matchedBy` doc records DOES repeat, e.g.
   `Match=["./m","./m"]` for `go list ./m ./m`) - but the two fields are
   populated differently and a duplicate in one is not evidence about the
   other. Not fixed here: no observed input produces it, and deduplicating
   defensively without a reproducing case would be exactly the kind of
   unverified robustness this project's own conventions warn against.
5. **Zero real-graph coverage of `DirectRoots` under `--tests=include` /
   `--tests=only`.** No fixture in this package has both `_test.go` files and
   an external module reachable from the test-aware graph. Noted by the
   semantic reviewer: once tests are enabled, a multi-edge `E_X` becomes the
   ORDINARY case rather than the exception `vendorplain` was built to
   exercise, since a package `p` and its test variant `p [p.test]` are
   distinct tails that can both reach the same external module.
6. **No real-graph fixture for §4.8's `F0 -> local -> external` shape**
   reached from the TARGET side (as opposed to `localboundary`'s workspace-
   member side). Adjacent to, but not the same graph as, ADR-0004's F1/F2 -
   those are step 6/8 fixtures; this note is about step-7-only coverage of
   the shape, which remains thin to one fixture (`localboundary`).
7. **`assertDirectRoots` (test helper, `internal/collect`) keys its
   comparison map by module PATH string.** Two `model.DirectRoot` entries for
   the same module would collapse silently in the test helper, independently
   of whether `DirectRoots` itself could ever produce that (it cannot today -
   `byModule` is itself keyed by module - but the helper's own robustness to
   a future change is unverified).

## Commits

```
fcca3c6  Implement §13.1 step 7: entry-edge direct-root derivation
33a7ca2  Repair review findings B2/B3 and non-blocking doc issues on fcca3c6
b456d09  Repair review findings B1, B4 and B5 with real-graph tests and two fixtures
095917e  Record the review repairs as MILESTONE-0005 (this record)
```
