# MILESTONE-0007 — Edge-removal impact, the package partition, and rule 3's guard

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-09-07
**Status:** completed

Implements §13.1 step 8 over ADR-0004 (Accepted): `L_X`, the
`R_X = L_X ∪ S_X` partition with its runtime assertion, §3.3's two
root-survival facts, and §3.4's target-level identity under ADR-0004 rule 3's
guard.

Step 9 is **not** implemented and was explicitly out of scope: no
`ModuleImpact`, no affected/fully-removed module accounting, and no
`Modules` field on `ImpactResult`.

## Normative sources

- `spec/depmag_spec.md` §2.6 (entry edges are stored, not recomputed),
  §3.2 (edge removal, target roots, the worked case), §3.3 (a root may
  survive its own removal), §3.4 (`R_X`, `L_X`, `S_X`, the partition, the
  runtime assertion, the target-level identity), §3.5 (the module accounting
  this step does not do), §4.8 (the `S_X` split and the Rules that gate the
  identity), §5.1 (stdlib), §8.1 (`ImpactResult` and its count invariant),
  §11.1 and §11.4 (fixtures), §13.1 step 8, §14.1 (the corpus co-ownership
  statistic, stated on `RootStillReachable` and requiring its two retention
  causes kept separate).
- `docs/decisions/ADR-0004-frontier-stopping-traversal.md` (Accepted),
  rules 1-3 and Propositions 1-4.
- `docs/implementation/MILESTONE-0006.md` follow-ups 5 and 9, both of which
  this step consumes.

## Implemented

```text
before = Reachable(T, G)                                              (§3.2)
after  = Reachable(T, G − E_X)                                        (§3.2)
L_X    = (before − after) ∩ external                                  (§3.4)
R_X = L_X ∪ S_X,  L_X ∩ S_X = ∅,  REACH = LOST + SHARED               (§3.4)

RootStillReachable  ⟺  ∃ p ∈ after with module(p) = X                 (§3.3)
RootOwnersAfter     =  { Y ≠ X : ∃ p ∈ after, module(p) = X, Y ∈ owners(p) }

identity checked  ⟺  ownership_complete AND S_X^local = ∅ for every X
                                                      (§4.8, ADR-0004 rule 3)
distinct external − Σ|L_X|  =  #{ p : |owners(p)| ≥ 2 }               (§3.4)
```

`T` is the target's matched packages (ADR-0004 rule 4), the same value `F0`
and step 6 were seeded with.

## Key code locations

- `internal/model/model.go` — `ImpactResult` with §8.1's field names verbatim,
  its derived `SharedPackages()`, and the two assertions the type carries:
  `AssertPartition` (§3.4, by membership) and `AssertCountIdentity` (§8.1).
  `TargetIdentity` is new; §8 declares no type for the target-level identity,
  and its `Holds()` is derived rather than stored.
- `internal/reach/impact.go` — `Impact`, which builds every `ImpactResult`
  **from** step 6's `Attribution` and measures only `L_X`, `RootStillReachable`
  and `RootOwnersAfter` itself.
- `internal/collect/collect.go` — step 8 runs immediately after step 6; the
  results and the identity are stored unexported with `Impact()` and
  `TargetIdentity()` accessors, exactly as `attribution` and `directRoots`
  already are.

## What it decides

**The four package sets are not recomputed.** §8.1's opening rule — "One
source of truth per fact. Views are derived, never stored in parallel" —
binds this step, as MILESTONE-0006 said it would. `ReachablePackages`,
`RetainedByRoot` and `RetainedViaLocal` are step 6's `RootAttribution` values
carried through unchanged. `LostPackages` is the only set step 8 measures.

**`RootStillReachable` is read off `after`, never off `S_X`.**
MILESTONE-0006 follow-up 9 recorded the counterexample before this step
existed: a package of `X` that `X`'s own frontier-stopping walk never records
can survive the cut while `S_X` is empty. §3.3 asks whether `X` is still
reachable, which is a question about `after`.
`TestImpactRootStillReachableIsNotDerivedFromRetained` builds follow-up 9's
graph and fails against the `S_X` reading.

**`RootOwnersAfter` is read off the owner sets, and is empty over an
unresolved boundary.** §4.8 forbids labelling retention over a `local`
boundary as "through other roots", and §3.3's "Still reachable through" is
that label. On `localboundary` the root survives its own removal with no other
root to name, and the two fields say so separately rather than collapsing into
one.

**§14.1's statistic is exactly this pair.** §14.1 states the corpus
co-ownership measurement directly on `RootStillReachable`
("a direct root is retained ⟺ ... at least one package of that module is
still reachable") and requires the two retention causes kept apart: "retained
through another root" (the phenomenon of interest) versus "retained via an
unresolved local" (an artefact of incomplete ownership). `RootStillReachable`
and `RootOwnersAfter` are that split, already present here rather than needing
new plumbing at the corpus step: `RootStillReachable` true with a non-empty
`RootOwnersAfter` is the first cause, and `RootStillReachable` true with an
empty `RootOwnersAfter` is the second, per
`TestImpactRootOwnersAfterIsEmptyOverALocalBoundary`. §14.1 does not change
this step's design; it is the reason this pair, and not some other reading of
§3.3, is what a later validation step will need.

**Two assertions, not one wearing two names.** §3.4's partition is checked by
membership, per `GOVERNANCE.md`'s "Counts may summarize sets but never
substitute for checking their membership"; §8.1's is the count identity it
calls "an invariant the type asserts, not a coincidence reporters maintain".
Neither implies the other, and each has a value the other accepts —
`TestImpactPartitionCatchesWhatTheCountsAccept` and
`TestImpactCountsCatchWhatThePartitionAccepts` are those two values. Both are
methods on `model.ImpactResult` rather than checks inside `reach.Impact`, so
any future producer of one is held to them.

**Both assertions run on every collection.** §3.4 requires the first
"asserted at runtime, not only in tests". `reach.Impact` calls
`ImpactResult.Assert` on every row it builds and `collect.Collect` propagates
the error, so a row that does not balance fails the collection rather than
being reported.

**The target-level identity is guarded, and a refusal is a reportable state.**
Rule 3's two clauses are separate fields, so a report can state which one
refused (§4.8: "the report states which one did"). Where the guard admits the
identity, `Impact` asserts it and fails the collection if it is false. Where
it refuses, the three quantities are still measured, so a report — and a test
— can say how far off the identity is rather than only that it was not
checked.

**`before` and each `after` are recomputed here rather than carried over from
step 6.** They are the same pure function of values this input already
carries, so they cannot differ on equal inputs. If a future edit makes them
differ, the per-root assertion is what fires: `L_X` is measured on this step's
`after` while `S_X` arrives from step 6's, so a disagreement surfaces as a
package that is neither lost nor retained, or as one that is both.

**The result is not emitted.** §8 gives none of these quantities an emission
rule and no command consumes one; `Result.impact` and `Result.identity` are
unexported with accessors, following `graph`, `directRoots` and
`attribution`.

## Fixtures/tests

Every figure below was measured on the fixture, not derived from the code.

**Two new fixtures.**

- **`edgeremoval`** — §11.1, which the specification marks normative and says
  "must fail loudly". `cmd/app → a`, `cmd/app → b`, `b → a`, `a → c`. It did
  not exist: no fixture in this repository had an external package that is
  both the head of an entry edge and imported by another external package,
  which is what makes a root survive its own removal *through another root*.
  (`localboundary` has a root surviving through a `local` module, which is a
  different fact and the one §4.8 exists for. `assertedtail` does not: it has
  no `local` module at all - `lib` is asserted first-party, so
  `E_{corp.example/e}` contains both `cmd/app -> e` and `lib -> e`; cutting
  both disconnects `e` entirely, so `root_still_reachable` is false there and
  `S_e^local` is empty.) Measured:
  `impact(corp.example/a)` loses nothing, `root_still_reachable` is true and
  `RootOwnersAfter = {corp.example/b}`; the mirror row `impact(corp.example/b)`
  loses `b` and is not still reachable, without which the test would pass
  against an implementation reporting zero lost packages for every root.
  §11.1 also expects `fully_removed_modules = 0`; that figure is §3.5's
  accounting and step 9, and what step 8 can say is that `L_A` is empty, so no
  module lost a package at all.
- **`sharedmodule`** — §11.4, MILESTONE-0006 follow-up 8. `A → Y/p1`,
  `B → Y/p2`: two roots reach two *different* packages of one module, so the
  module is co-owned while each of its packages has ownership cardinality
  exactly 1. `sharedowner` is a different graph — both roots there reach the
  same package — and §11.4's expected "Y reachable packages: 2 (A reaches 1,
  B reaches 1)" is not reproducible on it. §11.4's own expectations are `who`
  output (§6.4, step 11); what step 8 pins is the graph fact underneath them,
  the per-package owner sets and each root losing its own half of `Y`.

**Positive and negative controls for the identity.** MILESTONE-0006
follow-up 5 derived these by hand before any code computed them; step 8 now
computes them, and every figure it named is reproduced:

| target | checked | distinct − lost | co-owned |
|---|---|---|---|
| `edgeremoval ./cmd/app` | yes | 3 − 1 = 2 | 2 |
| `sharedowner ./cmd/app` | yes | 3 − 2 = 1 | 1 |
| `sharedmodule ./cmd/app` | yes | 4 − 4 = 0 | 0 |
| `assertedexternal ./cmd/app` | yes | 3 − 3 = 0 | 0 |
| `reentry ./cmd/direct` | yes | 3 − 3 = 0 | 0 |
| `localboundary ./cmd/app` | **no**, clause 2 | 1 − 0 = 1 | 0 |
| `mixedreading ./cmd/app` | **no**, clause 2 | 3 − 2 = 1 | 0 |
| `ownerless ./cmd/app` | **no**, clause 1 | 2 − 0 = 2 | 0 |

`edgeremoval` and `sharedmodule` are new rows; the other six are
follow-up 5's, each now measured rather than derived. `edgeremoval` is a
second graph with a non-zero right-hand side, which before this change only
`sharedowner` had.

**The guard fires on `localboundary` and `mixedreading`, by name.**
`TestIdentityGuardRefusesOnLocalBoundaryAndMixedReading` is this step's
load-bearing acceptance criterion. On both fixtures attribution is
**complete** — the test asserts that first, because it is what separates
rule 3's second clause from its first — and the identity is nonetheless
false. The test pins that the identity is not checked, that
`AttributionIncomplete` is false so the report names the right clause, which
roots refuse, the measured distance from the identity, and that
`REACH = LOST + SHARED` still balances on every row of both: the per-row
assertion is unconditional and only the target-level identity is guarded.

**`REACH = LOST + SHARED` on every fixture.**
`TestPartitionBalancesOnEveryFixture` collects a table of 28 targets covering
every fixture root and checks the partition by membership on each of the 18
impact rows they produce, writing the comparison in the test rather than
calling the production assertion, so it is not its own witness.
`TestEveryFixtureRootIsCoveredOrExcluded` holds that table to the `testdata`
tree, but only at the fixture-root level: it lists `testdata`'s immediate
children (non-recursively) and checks each one for a `go.mod` or `go.work`
directly inside it, keying coverage on `impactTargets`' first path segment.
So what it actually enforces is "every top-level `testdata` entry that is a
fixture root is either in the table or in a list of exclusions with a stated
reason" - not every module anywhere in the tree. A second member module added
inside an already-covered fixture (for example a new `go.mod` nested under an
existing `testdata/<fixture>/...` directory) would not add a new top-level
entry and would escape this check. There is exactly one exclusion,
`missingdep`, whose purpose is that collection *fails* offline, so there is no
successful result to read a row off.

**Constructed graphs.** `internal/reach/impact_test.go` covers the two
assertions on hand-built values, §11.1's shape abstractly, follow-up 9's
`RootStillReachable` counterexample, §3.4's restriction of `L_X` to external
packages, both clauses of rule 3's guard, the input guards, and (added on
review) `DistinctExternalPackages`' restriction to reachable packages and
`RootOwnersAfter`'s sort order.

`TestImpactIdentityAssertionFiresUnderTheMixedReading` feeds `Impact` the
`Attribution` that ADR-0004's rejected mixed reading would produce on
`mixedReadingInput`'s two-root graph (ADR-0004's Alternative B abstract
shape) — `S_A^local` moved into `S_A^root`. Unlike the local-boundary graph,
which has a single root, this graph's `⋃_{Y≠A} E_Y` is non-empty, so the mixed
reading genuinely diverges from rule 2's answer instead of agreeing with it
vacuously. Rule 3's guard is then satisfied by the forged split, so the
identity **is** checked, and it must fail loudly: 3 distinct external
packages − 2 lost = 1, against 0 packages of ownership cardinality ≥ 2. The
per-root rows balance under that forgery, so nothing else catches it. Rule 2
is what keeps `internal/reach` from producing that value; this measures what
happens if something ever does.

**Mutation evidence.** Eleven mutations were introduced one at a time and each
was measured to fail at least one test, and to fail no test before the
mutation: `L_X` unrestricted to external; `RootStillReachable` derived from
`S_X`; rule 3 guarded on `ownership_complete` alone; `RootOwnersAfter`
including `X` itself; co-ownership counted at cardinality `> 2`; the distinct
count not restricted to external; `Σ|L_X|` overwritten instead of summed;
`after` computed without cutting `E_X`; the second clause of rule 3 never
recording a root; `DistinctExternalPackages`/`CoOwnedPackages` counted by
iterating `in.ModuleOf` instead of `before` (caught by
`TestImpactDistinctExternalCountIsRestrictedToReachablePackages`, added on
review - through `Collect` the two always coincide, so only a constructed
input carrying an external package unreachable from Seeds separates them);
and `model.SortIDs(ownersAfterList)` deleted (caught by
`TestImpactRootOwnersAfterIsSorted`, added on review - no fixture or prior
constructed test produced a `RootOwnersAfter` with more than one element, so
`ownersAfter`'s map-iteration order was never exercised). That map's
iteration order is not uniform over the k! permutations of k keys: Go's
small-map iteration picks a uniformly random start slot among 8 and walks
cyclically, so only k cyclic rotations of the insertion order ever occur, and
the identity rotation reproduces sorted order at a measured rate of `(9-k)/8`
for k keys - not a rare coincidence. That insertion order is already sorted
**on this input**, because exactly one package of X survives the cut, so
insertion is driven by that one package's owner set, which
`internal/reach/owners.go:158-159` sorts; it is a property of this input and
not of `Impact`, since a graph where several packages of X carried different
owner sets would concatenate sorted lists in arbitrary order. That test's own
comment gives the argument in full; this record does not restate it in full.
Measured with a throwaway probe (20000 calls per k, go1.26.3 darwin/arm64):
0.8753, 0.7534, 0.6231, 0.4957, 0.3700 for k = 2..6, matching `(9-k)/8`
within sampling noise. The test uses k = 6 other owners and 40 independent
calls, giving a margin of `(3/8)^40 ≈ 9.1e-18` - arithmetic on `(9-k)/8`,
the rate the probe confirms, not a further measurement - chosen over k = 3
with roughly 100 calls (margin `(3/4)^100 ≈ 3.2e-13`, about 35,000x weaker)
as the cheaper route to a negligible margin.

## Verification

```text
make check: OK
```

Module and workspace files are unchanged (`make check` compares them around
the whole sequence). `gofmt -l`, `go vet ./...` clean.

## Non-semantic implementation decisions

**Three returns rather than a container type.** `Impact` returns
`([]model.ImpactResult, model.TargetIdentity, error)`. §8 declares
`ImpactResult` and no wrapper, and inventing one to hold a per-root slice
beside a per-target fact would add a type the specification does not name.

**The assertions are exported methods.** §8.1 says the *type* asserts the
count invariant. A constructor would be the other way to enforce it, but
`ImpactResult`'s fields are §8.1's own names and exported, so a hand-built
value is constructible regardless; exported assertions are what a future
producer can be held to, and what a test can point at a deliberately broken
value.

**`Impact` runs after step 6 in `collect.go`,** where §13.1 also places it.
Unlike the step 6/7 inversion MILESTONE-0006 records, there is no ordering
defect here: step 8 consumes step 6's output directly.

## Known follow-ups

1. **§11.3's partial-module fixture still does not exist.** It is `root A →
   M/p1`, `root B → M/p2`, `M/p1 → H` — `sharedmodule` plus one edge into a
   further module. Its expectations are §3.5's *packages lost from M: 1, M
   affected: yes, M fully removed: no*, which is step 9's accounting, so the
   fixture and the code that would make it assert anything land together.
   `sharedmodule` already produces the module-level shape underneath it —
   `impact(A)` loses `Y/p1`, and module `Y` is not fully removed because
   `Y/p2` survives, owned by `B` (not by `A`:
   `TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots` asserts `S_A` is
   empty, so this is §3.5's module-level fact, not a claim about `A`'s
   `S_X`) — and pins it at package level only.
2. **`ImpactResult` hands out live slices**, and `EntryEdgesRemoved`,
   `ReachablePackages`, `RetainedByRoot` and `RetainedViaLocal` alias the
   `DirectRoot` and `RootAttribution` values they came from. Same pre-existing
   pattern as `Graph()`, `FirstPartyClosure()`, `DirectRoots()` and
   `Attribution()` (MILESTONE-0004 follow-up 6, MILESTONE-0005 follow-up 3,
   MILESTONE-0006 follow-up 3); extended, not introduced.
3. **JSON emission is still undecided**, extended from MILESTONE-0006
   follow-up 2 to `ImpactResult` and `TargetIdentity`. §8.1 declares the
   Go shape and no emission rule; §4.8 names three JSON keys and none of them
   is the `S_X^local` condition or the identity's refusal. Naming those keys
   is the business of whichever step first emits one (§6.2/§6.3, step 10).
4. **`AssertPartition` and `AssertCountIdentity` do not jointly rule out a
   duplicated element.** A value repeating one package in both `R_X` and
   `L_X` satisfies both. Every value `reach.Impact` produces is built from
   map keys and is duplicate-free, and no assertion here claims otherwise;
   recorded so the pair is not read as stronger than it is.
5. **No TEST covers the impact assertions under `--tests=include|only`.**
   `Collect` runs `reach.Impact` unconditionally in every tests mode - only
   which graph is listed (`G_runtime` vs `G_test`) changes, never whether
   step 8 runs - so §3.4's runtime assertion is exercised there too; measured
   across all 28 `impactTargets` under both `include` and `only`, every
   collection succeeds with figures unchanged from `exclude`. Same class as
   MILESTONE-0006 follow-up 11 and DEFECTS.md D6: `L_X` and the identity are
   variant-keyed quantities that §10.3 will require aggregating and §10.2
   projecting, and no test in this repository collects a fixture under
   `include` or `only` and reads an impact row off the result. Nothing is
   emitted yet, so no rule is violated.
6. **`RootStillReachable` and `RootOwnersAfter` scan the whole `after` set
   per root.** `O(roots × |after|)`, where a module-to-packages index would
   be `O(|after|)` once. Not measured as a problem on any fixture, and §12's
   complexity budget is written on the graph traversals rather than on this;
   named so it is a decision rather than an oversight.
7. **Four mutants remain unpinned across `internal/reach/impact.go` and
   `internal/collect/collect.go`, confirmed still open by review and recorded
   rather than attempted this round:**
   (A) reversing `results` before `return` (`impact.go:233` at `b03a35e`); (B) reversing
   `identity.RootsRetainingViaLocal` (`impact.go:205` at `b03a35e`) - the structural twin
   of the `RootOwnersAfter` sort gap this round closed, since no test here
   produces a multi-element value either, confirmed by instrumenting `Impact`
   to panic on `len > 1` and running the whole suite; (C) collapsing the "no
   entry edges for attributed root" guard (`impact.go:129-135` at `b03a35e`); (E)
   discarding `reach.Impact`'s error in `collect.go:474-484` at `b03a35e`. Left for a
   future round rather than closed alongside this one's two, to keep that
   round's diff reviewable on its own. The letters are the ones this list was
   filed with, so (D)'s slot is empty rather than reused; four is the length of
   the list above, counted by naming its members and not by decrementing five
   (DEFECTS.md D11), and `internal/model/model.go` left the "across" clause for
   the same reason - (D) was its only entry.

   **(D) is closed.** Deleting the `S_X ⊆ R_X` branch of `AssertPartition` is
   now pinned by `TestImpactPartitionCatchesARetainedPackageOutsideRX`
   (`internal/reach/impact_test.go`). Measured: with the branch deleted by hand
   the new test is the only failure in `go test ./...`; with it restored the
   whole suite passes. It was singled out from this list because it is not a
   separate check: `S_X ⊆ R_X` is one of the four branches by which
   `AssertPartition` establishes §3.4's partition `R_X = L_X ∪ S_X`,
   `L_X ∩ S_X = ∅` - the statement §3.4's runtime-asserted
   `REACH = LOST + SHARED` rests on.
