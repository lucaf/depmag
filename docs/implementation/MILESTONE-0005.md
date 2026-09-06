# MILESTONE-0005 — Entry-edge direct-root derivation

**Date:** 2026-09-06
**Status:** completed

Implements §13.1 step 7 over ADR-0004 (Accepted, `cd7bf00`): direct roots and
their entry edges, derived from `F0` (§2.4, computed by MILESTONE-0004).

This record covers five commits: the initial implementation, and three
rounds of repair against an independent code, fixture and semantic review -
round 1 raised findings B1-B5, round 2 raised B6-B9 (B6 a second BLOCKER,
found only after B1's under-reporting half was closed). Across all three
review rounds every reviewer independently found the shipped `DirectRoots`
function correct; what did not survive review, twice, was the claim that
the test suite ESTABLISHED that - round 1 closed one direction of an
under-reporting mutant and left the other (B6); round 2 closed that one and
also found a new dimension entirely untested (B7, §4.6's assertion
contract) and two committed claims about the *tests themselves* that
remeasurement contradicted (B8, B9). Nothing in `internal/reach/reach.go`'s
LOGIC changed across any of the repairs beyond comment corrections and one
defensive guard (below); every blocking finding was closed with tests and
fixture extensions, none with a code change to `DirectRoots` itself.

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
internal/reach/reach_test.go         10 DirectRoots tests on constructed graphs
internal/collect/directroots_test.go 7 tests on real `go list` graphs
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
on `localthrough`, whose graph has no external module at all (that mutant
also fails `TestDirectRootsExcludesEdgesFromOutsideF0`, since `localboundary`'s
`tools` head is `local` too - the milestone's mutation table records both).
`p` can never itself be a member of `F0`, since `F0` admission requires
`Ownership == model.FirstParty`, mutually exclusive with `model.External`, so
no separate check against `F0` membership is needed on `p`'s side.

**"External" means the decided Ownership class, `model.External` - never a
proxy for it such as "the module has a version".** Round 2 review (finding
B7) found that swapping the head test for "has a resolved version" - leaving
`F0` untouched - passed the whole suite, because every fixture's external
modules happened to be exactly its versioned ones. §2.3 and §4.6 are explicit
that version resolution is provenance, not authorship, and only an
assertion, never a heuristic, may move a versioned module out of the
external surface. Closed by `TestDirectRootsAssertedVersionedModuleIsNeverARoot`
on the existing `versioned` fixture (`corp.example/auth`, still versioned,
asserted first-party): correctly zero direct roots, where a version-based
head test would still call it one. `assertedtail` cannot substitute - there
the versioned module IS the external one, so the two readings coincide.

**`E_X` is a SET OF EDGES - not of heads, not of (module, tail) pairs, and
not merely of root modules.** Review found the original suite unpinned
against three distinct dedup shapes, in two rounds:

- round 1 (finding B1, under-reporting): one entry edge per `(module, tail)`
  - two heads sharing one tail (e.g. `cmd/v` importing both
  `corp.example/auth` and `corp.example/auth/jwt` directly) silently
  collapsed to one edge. Closed by `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule`
  on `vendorplain`.
- round 1 (finding B1, over-reporting): scanning every tail in the whole
  graph rather than only `F0` members - an edge from OUTSIDE `F0` wrongly
  counted once its head's module was already a root. Closed by
  `TestDirectRootsExcludesEdgesFromOutsideF0` on the new `localboundary`
  fixture.
- round 2 (finding B6, BLOCKER): one entry edge per external HEAD - two
  DIFFERENT `F0` tails reaching the SAME external package silently
  collapsed to one edge. This is the shape round 1's own B1 named
  explicitly ("...or one per head, each left the whole suite green") and an
  earlier version of this milestone record left closed only on paper: an
  earlier draft of this very sentence claimed `E_X` was pinned "both
  directions" while this shape was still unpinned. Closed by extending
  `assertedtail` so `cmd/app` ALSO imports `corp.example/e` directly (in
  addition to `lib`), giving two tails into one head on a real graph, and
  updating `TestDirectRootsTailOutsideTargetModuleByAssertion` to assert
  both edges. This is not a coverage nit: §3.4's last-crossing disjointness
  proof (accepted at `cd7bf00`) needs `E_X` complete as a set of edges, and
  head-dedup can discard exactly the edge the proof's splice depends on,
  which would falsify `L_A ∩ L_B = ∅` and `L_X ⊆ R_X` once step 8 exists.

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
  (`example.com/re`), not by a separate assertion. That difference is
  immaterial to §2.4-§2.6 (MILESTONE-0004 follow-up 4: "admission is
  class-only").

  **Correction, round 2.** An earlier draft of this record additionally
  claimed this same-module fact makes `reentry` "strictly stronger" than
  §11.2's drawn graph, because it would also rule out "tails restricted to
  the target's own module" and "tails restricted to any module with a
  matched package" as accounts of entry-edge derivation. Checked and
  WITHDRAWN: `f` already shares the target's own module on this fixture, so
  a mutant that restricted tails to that module is not distinguishable from
  the correct answer here at all, and the semantic reviewer measured the
  second mutant failing only `TestDirectRootsTailOutsideTargetModuleByAssertion`
  - no `reentry` test. Both tail-restriction mutants are closed by
  `assertedtail` alone (finding B5, below); that gap - no fixture with an
  entry-edge tail outside the target's own module - was real regardless of
  this correction, which is why `assertedtail` was built. `reentry`'s own
  separating power over a DIFFERENT mutant family, `F0`-SEEDING ("`F0` =
  every first-party package", "`F0` = the target's module"), is real but is
  MILESTONE-0004's `firstparty_test.go` result, not something this milestone
  adds.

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
  this candidate's to change. `DEFECTS.md`'s D8 entry is the right channel
  for this correction (`PENDING-DECISIONS.md` names it as such: "defects
  found in the specification after a resolution was written are filed in
  `docs/implementation/DEFECTS.md`") and has been updated there; this
  paragraph is a pointer to that entry, not a duplicate authority for it.

- **`internal/collect/testdata/assertedtail`** is a `go.work` mirror of
  `classified`'s asserted-first-party shape (module `example.com/at/lib`
  promoted to first-party by `.depmag.json`, owning no matched package) with
  one vendored external module (`corp.example/e`) downstream of the asserted
  module rather than a leaf. `F0 = {cmd/app, lib}`. Built for B5 with a
  single entry edge (`lib -> e`), then extended for B6 (round 2, below) so
  `cmd/app` ALSO imports `e` directly: `E_e = {cmd/app -> e, lib -> e}`, two
  DIFFERENT `F0` tails into the SAME head, with one tail (`lib`) neither in
  the target's own module (`example.com/at/app`) nor an owner of a matched
  package. Pinned by `TestDirectRootsTailOutsideTargetModuleByAssertion`,
  which now closes both findings.

`internal/reach/reach_test.go` carries 10 `DirectRoots` tests on constructed
graphs (6 from the initial implementation: multi-hop F0 scanning,
moduleless-package skip, local/first-party skip, multi-edge grouping,
empty-F0, no-external-edges; plus, added during repair: an
unclassified-module guard, `TestDirectRootsUnclassifiedModuleNeverBecomesARoot`
- the `DirectRoots` counterpart to `reach.go`'s own
`TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted` - and the two
deterministic order tests described above).

`internal/collect/directroots_test.go` carries 7 real-graph tests: the two
`reentry`-based acceptance tests, `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule`
(`vendorplain`), `TestDirectRootsExcludesEdgesFromOutsideF0` (`localboundary`),
`TestDirectRootsNoRootsWhenTheOnlyBoundaryIsLocal` (`localthrough`),
`TestDirectRootsTailOutsideTargetModuleByAssertion` (`assertedtail`, now
pinning both B5 and B6), and
`TestDirectRootsAssertedVersionedModuleIsNeverARoot` (`versioned`, B7).

## Verification

```text
make check: OK
```

`go build ./...`, `go vet ./...` and `gofmt -l` are clean.

Round-1 and round-2 review each identified mutations; the table below is the
FULL, remeasured set, replacing an earlier version of this table that
undercounted one row (see *round 2 corrections* below). Round 1's mutations
were built directly in the shared worktree and reverted with
`git checkout -- internal/reach/reach.go`; round 2's were built in an
isolated `git archive <sha> | tar -x` extraction under `$TMPDIR` and
discarded, never touching the worktree, per the round-2 review's own
instruction (a round-1 mutate/restore cycle in the shared worktree had
contaminated other reviewers' checkouts - not a defect in this milestone's
own commits, but the reason the method changed):

| Mutation (finding) | Result (fully remeasured) |
|---|---|
| one entry edge per `(module, tail)` (B1, under-reporting) | `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule` fails, plus `TestDirectRootsEntryEdgeOrderIsDeterministic` (same single-tail-into-one-module shape); no other test fails |
| scan every tail in the graph, not only `F0` (B1, over-reporting) | `TestDirectRootsExcludesEdgesFromOutsideF0` fails, along with the two `reentry` acceptance tests and `TestDirectRootsEmptyF0IsNoRoots` (all graphs where a non-`F0` tail reaches an already-rooted module) |
| head test widened to `!= model.FirstParty` (B4) | FOUR tests fail: `TestDirectRootsNoRootsWhenTheOnlyBoundaryIsLocal`, `TestDirectRootsExcludesEdgesFromOutsideF0` (localboundary's `tools` head is also `local`), `TestDirectRootsSkipsNonExternalPackages`, `TestDirectRootsUnclassifiedModuleNeverBecomesARoot` |
| one entry edge per external HEAD, dropping a second tail into it (B6, blocker) | `TestDirectRootsTailOutsideTargetModuleByAssertion` fails (assertedtail's `cmd/app -> e` and `lib -> e`); no other test fails |
| head admission keyed on "module has a version" instead of decided Ownership (B7) | `TestDirectRootsAssertedVersionedModuleIsNeverARoot` fails; no other test fails |

**Round 2 corrections to this table and to committed prose, both now fixed**:
the B4 row previously named three tests and was remeasured (by two
reviewers and independently here) to be four - `TestDirectRootsExcludesEdgesFromOutsideF0`
was missing. The B4 test's own comment in `directroots_test.go` had
additionally claimed the mutant was invisible elsewhere in the file ("produces
no root distinguishable... it merely adds an extra, unasserted one") - false
on both clauses: `assertDirectRoots`'s exact-count check means an extra root
is never unasserted, and `TestDirectRootsExcludesEdgesFromOutsideF0` in the
same file does fail under it. Both corrected in place rather than only here.

A mutation for B5 (restricting tails to the target's own module) was not
independently re-verified through build/mutate/revert; `assertedtail`'s
behaviour was instead confirmed directly (`F0`, module classification, and
the resulting direct root all inspected and matched the fixture's design).
This is a real, disclosed gap in verification depth, not a claim of
equivalent rigor to the rows above.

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
   other. Not fixed here.

   **Consistency with the `RootsInput.F0` value-check guard, addressed
   directly rather than left for a reader to notice the tension.** Both this
   case and that guard are defensive code for a condition no known input
   produces. The distinction this record draws between them is not "guard
   vs. don't guard" as a blanket policy - it is whether a THREAT MODEL is
   already named elsewhere in the codebase. The `F0` guard answers a
   specific, already-documented hazard: `Result.FirstPartyClosure()` hands
   out ITS OWN live map (MILESTONE-0004 follow-up 6), so a future step-6/8
   consumer mutating that exact map via `f0[p] = false` is a named,
   plausible path, not a hypothetical one. No analogous path is named here:
   nothing in this codebase hands out a mutable `Imports`-like slice for a
   caller to inject a duplicate into, and `Match`'s documented repetition is
   evidence about a different field's different code path, not about this
   one. Guarding a condition with no named path to it would be exactly the
   unverified robustness this project's conventions warn against; the two
   decisions differ on that test, applied the same way to both.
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
9fd64f2  Repair B6 (blocker): E_X unpinned against head-dedup, two F0 tails one head
5439ba7  Repair B7: pin §4.6's assertion contract at step 7, not "module has a version"
```

The commit(s) recording this update to MILESTONE-0005 itself are not listed
above by SHA. MILESTONE-0004 carries no self-SHA at its own recording commit
either - that is this project's convention, not an oversight here: a commit
cannot state its own final hash before it exists, and an earlier draft of
this section learned that the hard way - it named `095917e`, produced by
committing first and amending the SHA in afterward, which changed the hash
the amend was trying to record. That commit object exists on no branch and
will not exist in any clone. `git log` on this branch is the authority for
which commit(s) carry this record.
