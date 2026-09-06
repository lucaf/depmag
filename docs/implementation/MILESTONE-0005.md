# MILESTONE-0005 — Entry-edge direct-root derivation

**Date:** 2026-09-06
**Status:** completed

Implements §13.1 step 7 over ADR-0004 (Accepted, `cd7bf00`): direct roots and
their entry edges, derived from `F0` (§2.4, computed by MILESTONE-0004).

This record covers the initial implementation and several rounds of repair
against independent code, fixture and semantic review. Every review round
found the shipped `DirectRoots` function itself correct; what did not
survive review was the claim, made in this record and in code comments,
that the test suite already ESTABLISHED that - each round found tests
missing or mis-described, not a wrong answer from the function. `git log`
on this branch is the record of what happened in which commit; this
document does not restate a per-round tally, because that tally is exactly
the kind of claim earlier drafts of this record got wrong on the very next
edit. `internal/reach/reach.go`'s `DirectRoots` logic itself has not changed
since it was first written - every repair was a test, a fixture, a comment,
or a defensive guard (below).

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
internal/reach/reach_test.go         DirectRoots tests on constructed graphs
internal/collect/directroots_test.go tests on real `go list` graphs
internal/collect/collect.go          wiring, accessor
internal/collect/testdata/localboundary/  fixture (ADR-0004 F1 geometry)
internal/collect/testdata/assertedtail/   fixture (cross-module asserted tail)
```

Test and fixture counts are deliberately not given here: they are read
directly from the files above, and every count previously written in this
document has gone stale by the next commit that touched either file.

## What it decides

**`DirectRoots` scans every package in `F0`, not only the target's matched
packages.** A package can be in `F0` without being a seed - reached from a
seed by a first-party edge - and its own outgoing edges must still be
scanned for entry edges. Getting this wrong (scanning only the seeds) is
exactly the implementation the sentence ADR-0004 deleted from §3.4 would
have justified, and is what the acceptance test catches by name.

**`p` is external exactly when `Ownership[ModuleOf[p]] == model.External`,
checked as a positive condition, not as a negation of "first-party" and not
as a proxy such as "the module has a version".** A package with no
`ModuleOf` entry (stdlib, `command-line-arguments`) is silently skipped
rather than treated as a candidate root. `p` can never itself be a member of
`F0`, since `F0` admission requires `Ownership == model.FirstParty`,
mutually exclusive with `model.External`, so no separate check against `F0`
membership is needed on `p`'s side. Review found this correct but under-
exercised on real graphs in two distinct ways - a `local` head admitted by a
too-wide condition, and a versioned-but-asserted module admitted by a
version-based proxy for "external" - both now pinned on real `go list`
graphs; see the test file for which fixtures.

**`E_X` is a SET OF EDGES - not of heads, not of (module, tail) pairs, and
not merely of a set of root modules.** This is load-bearing beyond step 7
itself: §3.4's last-crossing disjointness proof (accepted at `cd7bf00`)
needs `E_X` complete as a set of edges, and a dedup that collapses two edges
sharing a tail, a head, or both into one would silently under-report `E_X`
while leaving the correct set of root MODULES unchanged - invisible to any
test that checks roots without checking their edges. Review found this
direction under-tested more than once, in more than one specific shape
(two heads from one tail; two tails into one head; a tail outside `F0`
counted because its head's module was already a root elsewhere). Each shape
is now pinned by a real-graph test; the verification table below is the one
place that records which test catches which mutation, and is kept there
rather than re-derived here or in `reach.go`'s comments, both of which have
gone stale doing exactly that.

**Entry edges are grouped by owning module and sorted for determinism**:
`DirectRoots` by `Module`, `EntryEdges` by `(From, To)`. Nothing in §2.5/§2.6
orders `E_X`; the sort is this function's own contract with its callers, so
canonical output does not depend on Go's map iteration order. Review found
an early version of this ordering pinned only probabilistically - two
constructed tests whose pre-sort order happened to come from a small map,
which sometimes already agrees with sorted order even with the sort
removed. `internal/reach/reach_test.go` now also carries two tests built
specifically to make that agreement either impossible
(`TestDirectRootsEntryEdgeOrderIsDeterministic`, a single tail, so no map
governs pre-sort order at all) or overwhelmingly unlikely
(`TestDirectRootsRootOrderIsAlwaysSorted`, many independent map-seeded
calls, asserting sortedness itself rather than a fixed expected slice).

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
  class-only"). It does mean `reentry` alone does not separate every
  mutation of "which tails count" from the correct answer - in particular,
  nothing about this fixture excludes a mutant that restricted tails to the
  target's own module or to any module owning a matched package, since `f`
  already satisfies both here. `assertedtail`, below, is what separates
  those.

**`internal/collect/testdata/localboundary` and `internal/collect/testdata/assertedtail`**
were added during repair, both offline and vendored:

- **`localboundary`** is ADR-0004's own "Required fixtures" F1 geometry:
  `localthrough`'s local-member-imports-back-into-external shape, plus one
  vendored external module (`corp.example/e`) reachable from BOTH the target
  (`cmd/app`) and the local workspace member (`tools`), vendor at the
  workspace root as `wsvendor` requires. `F0 = {cmd/app}` (`tools` is
  `local`, never admitted); `cmd/app -> e` is an entry edge, `tools -> e` is
  not, since `tools` is outside `F0`.

  ADR-0004's F1 section said this geometry would, before step 7 existed,
  pin "nothing... a legal-graph check only". Step 7 now exists and this
  fixture pins a real step-7 fact on it (`cmd/app -> e` is an entry edge,
  `tools -> e` is not); what F1 was originally scoped for - pinning D8's
  identity failure and `S_E^local` - still needs steps 6 and 8, unbuilt
  here. `DEFECTS.md`'s D8 entry carries this correction, per
  `PENDING-DECISIONS.md`'s own statement that a specification-defect
  correction belongs there; this paragraph points at it rather than
  restating it.

- **`assertedtail`** is a `go.work` mirror of `classified`'s
  asserted-first-party shape (module `example.com/at/lib` promoted to
  first-party by `.depmag.json`, owning no matched package), with one
  vendored external module (`corp.example/e`) reachable from BOTH the
  target (`cmd/app`) and `lib` directly - not a leaf downstream of `lib`
  alone. `F0 = {cmd/app, lib}`; both `cmd/app -> e` and `lib -> e` are entry
  edges into the same module, with `lib` neither in the target's own module
  (`example.com/at/app`) nor an owner of a matched package.

  This pair is deliberate: `localboundary` and `assertedtail` are the same
  geometry, differing only in whether the workspace member is `local` or
  asserted first-party - together they separate "workspace membership
  admits to `F0`" from "an assertion admits to `F0`". Keep them in sync if
  either changes; see the test comments for the specific mutants each one
  catches, not restated here.

See `internal/reach/reach_test.go` and `internal/collect/directroots_test.go`
for the current test list; both files carry more tests than the fixtures
named above suggest (ordering, moduleless/unclassified-module guards, and
constructed-graph cases with no real-graph equivalent), and repeating a
count or an enumeration here has gone stale on every previous attempt.

## Verification

```text
make check: OK
```

`go build ./...`, `go vet ./...` and `gofmt -l` are clean.

Independent review has repeatedly built mutations of `DirectRoots` directly
in an isolated `git archive <sha> | tar -x` extraction under `$TMPDIR`
(never the shared worktree - an early round's mutate/restore cycle in the
worktree itself contaminated other reviewers' checkouts) and run the suite
against them. The table below is this project's record of that exercise. It
has been wrong before, in specific and re-measurable ways - a row naming the
wrong count of failing tests, a table and a code comment giving two
different accounts of one mutation - and each time the fix was to correct
the FIGURE, which then went stale again on the next change nearby. This
version states results without a claim of finality about future edits:
treat it as the record as of this commit, re-measurable by anyone who
doubts it, not as a promise that stays true regardless of what changes
around it.

| Mutation | Result, as measured when this row was last checked |
|---|---|
| one entry edge per `(module, tail)` | `TestDirectRootsCollectsEveryEntryEdgeIntoOneModule` fails |
| scan every tail in the graph, not only `F0` | `TestDirectRootsExcludesEdgesFromOutsideF0` fails, along with both `reentry`-based tests |
| head test widened from `== model.External` to `!= model.FirstParty` | several tests fail, on both real and constructed graphs; more than the smallest plausible guess |
| one entry edge per external head, dropping a second tail into it | `TestDirectRootsTailOutsideTargetModuleByAssertion` fails |
| head admission keyed on "module has a version" instead of decided Ownership | `TestDirectRootsAssertedVersionedModuleIsNeverARoot` fails |
| tails restricted to the target's own module, or to a module owning a matched package | `TestDirectRootsTailOutsideTargetModuleByAssertion` fails; independently confirmed by review not to weaken any existing pin |

Each row names at least one failing test; none claims an exhaustive list of
every test that fails, because that exact figure is what has gone stale
repeatedly. A reader who needs the exhaustive list for a specific mutation
should re-run it in an isolated extraction, the same way every row above
was produced.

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
   an external module reachable from the test-aware graph. Review measured
   this directly on a throwaway fixture (not committed): once tests are
   enabled, `E_auth` for `vendorplain`-like `cmd/v` gains a third edge from
   the synthetic test variant `cmd/v [cmd/v.test]`, two distinct tails into
   one module - confirming that multi-edge `E_X` is the ORDINARY case under
   tests, not the exception `vendorplain` was built to exercise without
   them.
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
   a future change is unverified). Relatedly: the assertedtail/localboundary
   pin (follow-up entry above, and B5/B6 both) and several other tests all
   go through this one helper's exact-edge comparison; weakening it to a
   module-set comparison would silently un-pin more than one finding at
   once, with no test failure to announce it.
8. **No fixture asserts a module `external`.** Every `external` rule in
   every `.depmag.json` under this package's `testdata` matches nothing
   (`absent.example/*`). So "an asserted-external module must be a root" is
   unpinned, and a head test of `Ownership == External && Version != ""`
   would pass every test here while silently making a real `external`
   assertion do nothing. Named by review as the highest-value gap left.
9. **No real-graph coverage of a moduleless (stdlib) head.** Measured:
   `twotargets ./cmd/alpha` already reaches `fmt` and already has zero
   direct roots, so asserting that would close this with no new fixture -
   left as a follow-up rather than built here because it was not part of
   this task's brief.

## Commits

```
fcca3c6  Implement §13.1 step 7: entry-edge direct-root derivation
33a7ca2  Repair review findings B2/B3 and non-blocking doc issues on fcca3c6
b456d09  Repair review findings B1, B4 and B5 with real-graph tests and two fixtures
9fd64f2  Repair B6 (blocker): E_X unpinned against head-dedup, two F0 tails one head
5439ba7  Repair B7: pin §4.6's assertion contract at step 7, not "module has a version"
aac22e6  Repair round-2 false-statement findings B8, B9, and presentation items
61b6377  Reduce R1: delete the per-test mutant attribution from DirectRoots' doc
ea3f100  Reduce R2 and fix three round-3 nits in directroots_test.go
ecf7079  Reduce: drop the (1/120)^200 probability claim in TestDirectRootsRootOrderIsAlwaysSorted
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
