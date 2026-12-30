# MILESTONE-0008 — Affected vs fully-removed module accounting

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-09-08
**Status:** completed

Implements §13.1 step 9 over step 8 (MILESTONE-0007): §8.1's `Modules
[]ModuleImpact` field on `model.ImpactResult`, and its two derived views,
`AffectedModules()` and `FullyRemovedModules()` (§3.5).

## Normative sources

- `spec/depmag_spec.md` §3.1 (modules are secondary aggregation, computed
  after the fact), §3.4 (`R_X`, `L_X`, the partition, ADR-0004 Proposition 2),
  §3.5 (the two module-level quantities and their terminology), §5.1
  (stdlib excluded from every third-party metric), §6.3 (`impact`'s reported
  module figures), §8.1 (`ModuleImpact` and its two derived views), §11.1 and
  §11.3 (fixtures), §13.1 step 9.
- `docs/decisions/ADR-0004-frontier-stopping-traversal.md` (Accepted),
  Proposition 2 (`L_X ⊆ R_X`).
- `docs/implementation/MILESTONE-0007.md` follow-up 1, closed by this step
  (see *Known follow-ups* below).

## Implemented

```text
PackagesBefore(M) = |{ p : p external, module(p) = M, p ∈ before }|         (§3.2, §3.5)
PackagesAfter(M)  = |{ p : p external, module(p) = M, p ∈ after_X }|        (§3.2, §3.5)
PackagesLost(M)   = PackagesBefore(M) − PackagesAfter(M)
FullyRemoved(M)   ⟺ PackagesBefore(M) > 0 ∧ PackagesAfter(M) == 0

scope(X) = { M : ∃ p ∈ R_X, module(p) = M, M external }
(implementation decision, below)

AffectedModules(X)     = { M ∈ scope(X) : PackagesLost(M) > 0 }             (§3.5)
FullyRemovedModules(X) = { M ∈ scope(X) : FullyRemoved(M) }                 (§3.5)
```

`FullyRemoved`'s extra `PackagesBefore(M) > 0` clause and `scope(X)`'s
explicit `M external` are both repairs made during review, not part of this
step's first cut - see *What it decides* for what each closes and how it was
verified.

`before` and `after_X` are step 8's, over external packages only, for §3.4's
reason and §5.1's. No new set is introduced; module figures are aggregations
over `before`/`after_X`, computed after the fact (§3.1), exactly as they were
in `R_X`, `L_X`, `S_X` themselves.

## Key code locations

- `internal/model/model.go` — `ModuleImpact` with §8.1's field names
  verbatim, `ImpactResult.Modules`, and the two derived methods,
  `AffectedModules()` and `FullyRemovedModules()`.
- `internal/reach/impact.go` — `moduleExternalCounts` (counts one package set,
  `before` or one root's `after`, by module) and `moduleImpacts` (the scoping
  and per-module arithmetic), both called from `Impact`.
- `internal/collect/collect.go` — step 9 is folded into the existing step 8
  call site: `reach.Impact` fills `Modules` on every row it already builds,
  so no separate call or field exists on `collect.Result`.

## What it decides

**`Modules`'s scope is the external modules with at least one package in
`R_X`, sorted by `ModuleID`.** §3.5 and §8.1 do not say which modules get a
row. The chosen scope is checked, not merely asserted, to be unable to omit a
module either derived view would name: a module with `PackagesLost > 0` has a
package in `before − after` that is external, hence in `L_X`, hence in `R_X`
by ADR-0004 Proposition 2; a module with `PackagesAfter == 0` and
`PackagesBefore > 0` has *all* its packages in `before − after`, so the same
argument puts at least one of them - and hence the module - in `R_X`. So
`AffectedModules()` and `FullyRemovedModules()` are identical under this
scoping and under the wider one (every external module of `before`); the
choice only decides whether a module this root's `R_X` does not reach at all
appears as a ZERO-**LOST** row (`PackagesLost == 0`, `PackagesBefore ==
PackagesAfter`, and that shared value can be positive for a module `before`
reaches at all - not an all-zero row). It never does: `TestPartialModuleFixturePinsSection113`
pins that `corp.example/b` is absent from `impact(corp.example/a).Modules`
entirely, not present with zeroes.

`moduleImpacts` builds this scope through the same fail-closed filter every
other module/class lookup in `internal/reach/impact.go` uses (the `isExternal`
closure at the top of `Impact`): a package is added to scope only when it has
a known module AND that module's class is exactly `external`. In the pipeline
this package feeds, `reachable` is always `R_X`, whose contents are external
by `frontierReach`'s own contract, so the filter changes nothing there - it
is kept anyway rather than trusting that invariant across a call boundary,
matching `internal/reach/owners.go`'s own stated reason for the identical
choice on `frontierReach`'s entry heads ("rather than trusting one enforced a
package away").

**`PackagesBefore`/`PackagesAfter` are counted over the target's
reachability, never over `R_X`.** This is the whole difficulty of the step,
and the reason `testdata/partialmodule` had to be built and measured against
both readings before the production code was written (see *Fixtures/tests*).
`R_X` decides scope only.

**The two readings agree on a module `M` exactly when `before ∩ M ⊆ R_X ∩
M`, and disagree otherwise - this is NOT the same thing as this root being
`M`'s sole owner**, a claim an earlier revision of this comment made and
which is false in both directions, measured on two constructed graphs (not
fixtures - neither is built as one in this commit; see *Known follow-ups*):

- *Agreement despite a second owner.* `app -> a,b; a -> m1,m2; b -> m2`,
  `module(m1) = module(m2) = M`. `owners(m2) = {A,B}` (both `A` and `B` reach
  `m2`), yet `impact(A)`'s `M` row reads `{PackagesBefore:2 PackagesAfter:1
  PackagesLost:1 FullyRemoved:false}` under both the correct reading AND the
  `R_X` one, because `R_A` already contains both of `M`'s packages - `a`
  imports both directly.
- *Disagreement with only ONE direct root in the whole graph, no
  co-ownership in sight.* `app -> m1; app -> l (local, unresolved); l -> m2`,
  `module(m1) = module(m2) = M`, `M` the sole direct root. `impact(M)`'s `M`
  row reads `{PackagesBefore:2 PackagesAfter:1 PackagesLost:1
  FullyRemoved:false}` correctly and `{PackagesBefore:1 PackagesAfter:0
  PackagesLost:1 FullyRemoved:true}` under the `R_X` reading - the identical
  failure shape `partialmodule` was built to catch, on a graph with a single
  root and an unresolved `local` boundary hiding part of `M` from that root's
  own `R_X`. (`m2` is itself ownerless here - `owners(m2) = ∅`, since `R_M`
  never reaches it - which is a second reason "sole owner" does not fit: the
  concept does not even apply cleanly to a package with no owner at all.)

Both examples were measured directly against `Impact`/`OwnerSets` via a
throwaway scratch test (not committed), under the production code and again
under the same hand-applied `R_X` mutation used in *Mutation evidence* below;
both readings' figures quoted above are what that test printed. No fixture
under `testdata/` exercises the second (local-boundary) shape today:
`localboundary` and `mixedreading` both carry single-package external
modules, so their module-level rows cannot separate the two readings even in
principle - see *Known follow-ups*.

**Every module in scope has `PackagesBefore ≥ 1` in the pipeline this
implementation feeds, so `FullyRemoved` is never vacuously true there** -
`R_X ⊆ before` because `R_X`'s walk only follows real graph edges from a
head that is itself reachable from a target root, so a module with a package
in `R_X` has that same package in `before`. Checked in
`TestPartialModuleFixturePinsSection113`, which asserts `PackagesBefore ≥ 1`
on every row of both `impact(A)` and `impact(B)`.

That is a fact about this pipeline's inputs, not a guarantee `moduleImpacts`
itself enforces - and an earlier revision of this step wrote `FullyRemoved`
as plain `PackagesAfter == 0`, relying on the precondition rather than
checking it. Both the code reviewer and the semantic reviewer reproduced a
forged `{PackagesBefore:0 PackagesAfter:0 FullyRemoved:true}` row from an
input that violates `R_X ⊆ before` - unreachable through `Collect`, but not
through `moduleImpacts`' own signature. Repaired: `FullyRemoved` is now
`PackagesBefore > 0 && PackagesAfter == 0`, which changes nothing on any
value this pipeline itself produces (verified: the whole fixture matrix and
every constructed-graph test still pass unchanged) and makes THAT FIELD hold
BY CONSTRUCTION on any input, not only a well-formed one - not the row's
existence: a `{0,0,0,false}` ghost row is still emitted for a scoped module
with no `before` packages, on such a forged input; `FullyRemoved` no longer
lies about it, but the row itself is not suppressed, and the claim above is
scoped to that field alone. This is the definition §3.5 means for
`FullyRemoved` - "every one of its reachable packages became unreachable" is
vacuous, not true, for a module that had no reachable packages to begin with
- not a new runtime assertion; §3.5 still mandates none, and the instruction
not to add one stands (see next paragraph).

**A related fail-closed gap, same review round.** `moduleImpacts`' scope
loop originally keyed on `moduleOf[p]` with no presence check and no
`isExternal` test, unlike every other module/class lookup in
`internal/reach/impact.go`. The code reviewer reproduced it with a forged
`Attribution` carrying `R_X` entries for an unmodularised package and a
`local`-classified one, getting `FullyRemovedModules() = [example.com/local]`
and `AffectedModules() = []` - a module reported fully removed but not
affected, contradicting §3.5's own definitions, with `Impact` returning no
error because both of `ImpactResult`'s assertions accept the value. Repaired
by filtering scope to packages that are external with a known module, the
same fail-closed shape `isExternal` already gives every other lookup in this
file; verified with the same forged input that the local-module and
no-module rows are now absent from scope entirely rather than present and
wrong.

Both repairs are on inputs unreachable through `Collect` - every fixture and
every existing constructed-graph test passed unchanged before and after -
which is why they are recorded here as repairs to the accounting's
guarantees rather than as changes to any measured figure.

**No new runtime assertion checks this scoping or arithmetic.** §3.5 mandates
none, unlike §3.4's `REACH = LOST + SHARED` and §8.1's count identity, and
none is added here by analogy - `moduleImpacts`' doc comment in
`internal/reach/impact.go` records this as a deliberate decision of this
step, not an oversight, so a later reader does not add an `AssertModules` by
pattern-matching on the two assertions that do exist. One premise this
scoping leans on IS runtime-checked, just not by `moduleImpacts` itself:
`L_X ⊆ R_X` (ADR-0004 Proposition 2) is exactly what
`ImpactResult.AssertPartition`'s first branch checks, and `Impact` calls
`r.Assert()` on every row immediately after building `Modules` - so a
producer whose `L_X` escapes `R_X` fails loudly there before this scoping
argument could go wrong on it. The relation `Σ_M PackagesLost(M) = |L_X|` that this
scoping and arithmetic imply - every package of `L_X` belongs to exactly one
module in scope and contributes exactly one to that module's `PackagesLost` -
is checked in a test instead, and across the whole fixture matrix rather than
on one graph: `TestPartitionBalancesOnEveryFixture`
(`internal/collect/impact_test.go`) now sums `PackagesLost` over every row's
`Modules` and compares it against `len(LostPackages)`, for every root of
every fixture in `impactTargets`. Measured to hold on every row it currently
covers; and measured, separately, that it is not what catches the `R_X`
mutation of *Mutation evidence* below - `TestPartitionBalancesOnEveryFixture`
passes unchanged under that mutation on every fixture, because the sum is
provably equal under either reading (§ARGUMENT below), so this test pins a
structural identity, not the trap.

ARGUMENT, checked rather than only asserted: for a scoped module `M`, the
correct reading's `PackagesLost(M)` is
`|external M-packages in before| − |external M-packages in after|`, which
(since `after ⊆ before`) equals the count of `M`'s external packages in
`before \ after`, i.e. in `L_X`. The `R_X` reading's `PackagesLost(M)` is
`|R_X ∩ M| − |R_X ∩ after ∩ M|`, i.e. the count of `M`'s `R_X` packages not in
`after`; since `R_X \ after = L_X` (`L_X ⊆ R_X` is ADR-0004 Proposition 2, and
every element of `R_X \ after` is external and in `before \ after`, i.e. in
`L_X`, by `R_X ⊆ before`), that count is also the count of `M`'s packages in
`L_X`. The two readings differ in `PackagesBefore`/`PackagesAfter`
individually, never in their difference - which is exactly why the trap this
step exists for is a `FullyRemoved`/`PackagesBefore`/`PackagesAfter` failure
(pinned by `TestPartialModuleFixturePinsSection113`) and not a
`PackagesLost`-sum failure.

**`Modules` is stored, `AffectedModules()`/`FullyRemovedModules()` are
derived.** §8.1's opening rule, "One source of truth per fact. Views are
derived, never stored in parallel", governs the two module VIEWS, which are
methods over `Modules` and store nothing themselves. `Modules` itself is
stored because §8.1 declares it as a field, exactly as `PackagesLost` and
`FullyRemoved` are stored on `ModuleImpact` despite being redundant with
`PackagesBefore`/`PackagesAfter` - `ModuleImpact`'s doc comment states the
redundancy explicitly rather than leaving it to be noticed.

**Whether a first-party module can be *affected* is already decided by
ADR-0004's A2, and step 9 implements that decision.** An earlier draft of
this record treated it as an open question, following ADR-0004's own
*Implementation notes*, whose last bullet calls it "deliberately not decided
here". That bullet is wrong about its own ADR: A2, four appendices earlier,
restricted `L_X` to external packages, and §3.5's figures are read off `L_X`.

The chain is entirely inside the specification. §3.4 defines
`L_X = (before - after) ∩ external` and glosses it at the definition site as
"EXTERNAL packages lost when `X`'s entry edges are cut"; it then sets
`LOST = |L_X|`. §5.1 lists `packages lost` among the third-party metrics the
standard library contributes to none of. §3.5's worked example computes
`packages lost from M: 1` and reads `M affected: yes` off it, and its
Terminology line fixes `packages lost` as the term. So §3.5's module rollup
IS `L_X` grouped by module, a first-party module has no packages in `L_X`
under any graph, and it can never be affected.

What misled the earlier draft is §3.5's one-line definition, "at least one of
its packages became unreachable", which names no quantity and read alone
admits a first-party module. That line is stale text written before A2
existed, not a second reading with standing against it.

Measured on `testdata/reentry` `./cmd/reentry`: `impact(corp.example/x)`'s
`Modules` names exactly `corp.example/{x,y,z}` - the target's three EXTERNAL
modules - and `example.com/re` is absent, though `example.com/re/f` does
become unreachable. Pinned by
`TestReentryModuleAccountingExcludesFirstPartyModules`
(`internal/collect/moduleimpact_test.go`), on the `reentry ./cmd/reentry`
target already present in `impactTargets`.

**The disposition, and who set it.** This record reported the question as
open through four review rounds. The owner ruled that A2 settles it and
directed that the ruling be checked rather than taken; it was, and it holds.
Two stale texts remain and only the owner can repair them: §3.5's one-line
definition, and ADR-0004's "deliberately not decided" bullet. Both are
drafted as proposed blocks in `docs/decisions/PENDING-DECISIONS.md`'s O3
entry, which records the question DECIDED but not yet normative, with its
*Maintenance* step 1 outstanding; the stale text itself is filed as
`DEFECTS.md` D13. `spec/` is refused to this role, and the acceptance gate
separately refuses a candidate touching an ADR already Accepted on `main`,
so neither could be applied from here.

## Fixtures/tests

Every figure below was measured on the fixture, not derived from the code.

**One new fixture, `partialmodule`.** §11.3's fixture, which MILESTONE-0007
follow-up 1 recorded did not exist: "`sharedmodule` plus one edge into a
further module." Built at `internal/collect/testdata/partialmodule`, modelled
on `testdata/sharedmodule`'s vendored `corp.example` shape (`go.mod` +
`vendor/modules.txt`), with the one edge `sharedmodule` lacks:
`corp.example/y/p1 -> corp.example/h`. `sharedmodule` itself is untouched -
it is §11.4's fixture and MILESTONE-0007 records measured identity figures
for it (`4 − 4 = 0`) that an added edge would invalidate.

Verified by `go list -deps` before any test was written, per this task's own
instruction to build the fixture and confirm it separates the two readings
before writing the code:

```text
$ cd internal/collect/testdata/partialmodule && go list -deps -f '{{if not .Standard}}{{.ImportPath}} -> {{join .Imports " "}}{{end}}' ./cmd/app
corp.example/h -> 
corp.example/y/p1 -> corp.example/h
corp.example/a -> corp.example/y/p1
corp.example/y/p2 -> 
corp.example/b -> corp.example/y/p2
example.com/pm/cmd/app -> corp.example/a corp.example/b
```

(The `{{if not .Standard}}` guard, taken from ADR-0004's own transcript
command, is required to reproduce this: without it the same command also
prints the ~28 stdlib packages `runtime` pulls in, none of which bear on this
fixture's shape - measured, `go list -deps` without the guard on this fixture
emits 34 lines total, only six of them the ones shown here.)

`F0 = {cmd/app}`; direct roots `= {corp.example/a, corp.example/b}` - `y` and
`h` are not roots, since no entry edge has a tail in `F0` landing in either;
`R_A = {a, y/p1, h}`, `R_B = {b, y/p2}`.

**`TestPartialModuleFixturePinsSection113`** measures §11.3's stated
expectations by name on `impact(corp.example/a)`:

```text
corp.example/y/p1 lost, corp.example/y/p2 retained          (package level)
packages lost from corp.example/y: 1
corp.example/y affected: yes           (in AffectedModules())
corp.example/y fully removed: no       (NOT in FullyRemovedModules())
```

and pins the trap by name: `corp.example/y`'s `PackagesBefore` is **2** and
`PackagesAfter` is **1**, where `R_A ∩ corp.example/y` is the single package
`y/p1`. Measured, both under this implementation and under the rejected
reading (see *Mutation evidence* below):

| reading | `y.PackagesBefore` | `y.PackagesAfter` | `y.FullyRemoved` |
|---|---:|---:|---|
| target before/after (this implementation) | 2 | 1 | false |
| `R_X` (rejected) | 1 | 0 | true |

The positive control sits on the same row: `corp.example/a` and
`corp.example/h` **are** fully removed by `impact(corp.example/a)`, measured
as `PackagesBefore=1, PackagesAfter=0` for each.

The mirror row, `impact(corp.example/b)`, is asserted on the same graph -
without it the test would pass against an implementation that special-cases
the first root it sees - and it pins the scoping decision negatively:
`corp.example/b` is absent, not zeroed, from `impact(corp.example/a).Modules`,
and `corp.example/a`/`corp.example/h` are absent from
`impact(corp.example/b).Modules`.

Measured figures, both roots:

```text
impact(corp.example/a):
  R_A = {a, h, y/p1}         L_A = {a, h, y/p1}         S_A = {}
  Modules: a{1,0,1,true}  h{1,0,1,true}  y{2,1,1,false}
  AffectedModules      = [a, h, y]
  FullyRemovedModules  = [a, h]

impact(corp.example/b):
  R_B = {b, y/p2}            L_B = {b, y/p2}            S_B = {}
  Modules: b{1,0,1,true}  y{2,1,1,false}
  AffectedModules      = [b, y]
  FullyRemovedModules  = [b]

TargetIdentity: Checked=true Holds=true
  distinct external = 5, Σ|L_X| = 5, co-owned = 0   (5 − 5 = 0)
```

(`Modules` entries above are `{PackagesBefore, PackagesAfter, PackagesLost,
FullyRemoved}`.) `y` is not co-owned as a *package* despite being affected by
both roots: `owners(y/p1) = {a}` and `owners(y/p2) = {b}`, cardinality 1 each
- §3.5's terminology note is exactly this distinction, module-level
"affected" is not package-level "shared".

**Mutation evidence.** Before writing `moduleImpacts`, and again after, the
`R_X`-based reading was measured directly: `internal/reach/impact.go`'s
per-root construction was changed by hand to compute `PackagesBefore` from
`R_X` membership and `PackagesAfter` from `R_X ∩ after` (i.e. from `S_X`)
instead of from `before`/`after`, `go test ./...` was run, and
`TestPartialModuleFixturePinsSection113` was the only failure in the whole
suite:

```text
--- FAIL: TestPartialModuleFixturePinsSection113 (0.09s)
    moduleimpact_test.go:102: impact(A) corp.example/y = {Module:corp.example/y PackagesBefore:1 PackagesAfter:0 PackagesLost:1 FullyRemoved:true}, want {PackagesBefore:2 PackagesAfter:1 PackagesLost:1 FullyRemoved:false} - the R_X trap would report {PackagesBefore:1 PackagesAfter:0 FullyRemoved:true}, since R_A ∩ corp.example/y is the single package y/p1 (§11.3)
    moduleimpact_test.go:139: FullyRemovedModules(A) = [corp.example/a corp.example/h corp.example/y], want [corp.example/a corp.example/h]
    moduleimpact_test.go:159: impact(B) corp.example/y = {Module:corp.example/y PackagesBefore:1 PackagesAfter:0 PackagesLost:1 FullyRemoved:true}, want {PackagesBefore:2 PackagesAfter:1 PackagesLost:1 FullyRemoved:false} - corp.example/y/p1 survives cutting B's entry edge, retained through A
    moduleimpact_test.go:172: FullyRemovedModules(B) = [corp.example/b corp.example/y], want [corp.example/b]
```

(Re-taken against the tip of this repair round, since a review round's own
edits to `moduleimpact_test.go` had already moved these lines once - a line
citation into a file this same change edits is retaken each time rather than
incremented by guesswork.)

The mutation was then reverted and `go test ./...` and `gofmt -l .` were
re-run clean.

`testdata/sharedmodule`, which has the same A/B/Y shape without the `H` edge,
DOES distinguish the two readings on module `corp.example/y`: measured under
the correct implementation, `impact(a).Modules["corp.example/y"]` is
`{PackagesBefore:2 PackagesAfter:1 PackagesLost:1 FullyRemoved:false}` there
too (`corp.example/y/p2` survives cutting `A`'s entry edge, through `B`,
exactly as `corp.example/y/p1` survives cutting `B`'s in the mirror row); and
measured under the same hand-applied `R_X` mutation as above, that same row
reads `{PackagesBefore:1 PackagesAfter:0 PackagesLost:1 FullyRemoved:true}` -
the identical failure shape `partialmodule` was built to catch. What
`sharedmodule` lacks is not the geometry but an assertion of it:
`TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots` predates step 9 and
asserts nothing about `Modules`, `AffectedModules()` or
`FullyRemovedModules()`, so it cannot fail under a module-accounting mutation
regardless of the fixture's shape - measured, it does not fail under the
mutation above, and neither does `TestPartitionBalancesOnEveryFixture`, for
the reason given in *What it decides* (the `PackagesLost` sum is identical
under both readings; only `PackagesBefore`/`PackagesAfter`/`FullyRemoved`
differ). A test not failing is evidence about the test, not about the
fixture.

What `partialmodule` genuinely adds over `sharedmodule`, then, is not the
ability to distinguish the two readings at all - both fixtures do, on module
`corp.example/y` - but two other things: §11.3's own geometry with its
expectations pinned by name, and `corp.example/h`, a module strictly
downstream of a direct root that `impact(A)` genuinely removes in full.
`sharedmodule`'s own fully-removed modules under `impact(a)` and `impact(b)`
are `corp.example/a` and `corp.example/b` - the roots themselves - so it has
no `FullyRemoved` positive control beyond a root's own single package;
`partialmodule` measures one, on `corp.example/h`.

**§11.1's `edgeremoval` fixture, now assertable.** MILESTONE-0007 recorded
that step 8 could only say `L_A` is empty; step 9 asserts the figure §11.1
actually states, by name. Measured on `impact(corp.example/a)` over
`edgeremoval ./cmd/app`: `AffectedModules()` and `FullyRemovedModules()` are
both empty. The mirror row is measured too:
`impact(corp.example/b).AffectedModules() = [corp.example/b]`,
`FullyRemovedModules() = [corp.example/b]` - `corp.example/b` loses its own
sole package and nothing survives it.

**`Modules`'s ordering was pinned by luck until this review round.**
`model.SortIDs(mods)` in `moduleImpacts` was the only thing making `Modules`
- and so both derived views - deterministic. What is true, checked, is
narrower than "nothing exercised the nondeterminism": no fixture gives one
root six or more distinct external modules in `R_X` - the maximum
`len(Modules)` measured across every root of all 29 `impactTargets` is 3 -
so this SHAPE of the nondeterminism went unexercised, the same "contract
pinned by luck" class a comment inside `OwnerSets`' body
(`internal/reach/owners.go`) names for `reachedList`, and that
`TestImpactRootOwnersAfterIsSorted` already closed for `RootOwnersAfter`
(correctly claiming "never exercised" there, because a list that never had
more than one element genuinely cannot be misordered - a different situation
from this one). The nondeterminism ITSELF was already being exercised,
unreliably: with `model.SortIDs(mods)` deleted by hand, the pre-existing
`TestPartialModuleFixturePinsSection113` and
`TestReentryModuleAccountingExcludesFirstPartyModules` (`internal/collect`,
`slices.Equal` on a `Modules`-derived slice of length 2 or 3) failed 9 of 30
and 8 of 30 separate `go test -count=1` process invocations respectively - a
flaky assertion, which "pinned by luck" already names accurately.

Closed by removing the luck rather than relying on it, in
`internal/reach/impact_test.go`: `TestImpactModulesIsSorted` builds a
single-root graph (`moduleSortInput`) whose six distinct modules are
inserted into `moduleImpacts`' `scope` map in the EXACT REVERSE of sorted
order - by design, not by chance, so that no cyclic rotation Go's small-map
iteration can produce equals the sorted output for `k ≥ 3` (at `k = 2`,
`(b,a)` rotates to `(a,b)`, so the test's `k = 6` matters, not just `k ≥ 2`).
That makes the failure deterministic rather than probabilistic, unlike
`TestImpactRootOwnersAfterIsSorted`'s `(9-k)/8` argument: verified by
deleting `model.SortIDs(mods)` by hand and running the test in **15
separate `go test -count=1` process invocations**: **15 of 15 failed**, on
the first call every time. Restored, all calls in all 15 runs passed.

## Verification

```text
make check: OK
```

`gofmt -l .` and `go vet ./...` clean. Module and workspace files are
unchanged.

## Non-semantic implementation decisions

**`moduleExternalCounts` is called `1 + len(roots)` times per collection, not
memoised across roots for the `after` side.** Once for `before`, reused by
every root since `before` does not change; then once more per root for that
root's own `after`, which is necessarily distinct each time. Same complexity
class as the existing `RootStillReachable`/`RootOwnersAfter` scan
(MILESTONE-0007 follow-up 6): O(roots × |after|), not profiled as a problem on
any fixture.

**`moduleImpacts` takes `reachable []model.PackageID` rather than the whole
`RootAttribution`,** matching `Impact`'s existing style of passing plain
values (`ImpactInput`'s own doc comment) rather than a wider struct a caller
would have to partially ignore.

## Known follow-ups

MILESTONE-0007 follow-up 1 is **closed**: §11.3's fixture now exists at
`internal/collect/testdata/partialmodule`, and it pins §3.5's expectations by
name - packages lost from `corp.example/y`, affected, not fully removed - on
both roots, together with the `PackagesBefore`/`PackagesAfter` trap the
follow-up did not yet have code to distinguish.

1. **JSON emission is still undecided**, extended from MILESTONE-0007
   follow-up 3 to `ImpactResult.Modules`. §8.1 declares the Go shape and no
   emission rule; naming JSON keys for it is the business of whichever step
   first emits an `impact` result (§6.3, step 10). One more decision that
   step will need, found during this round: `AffectedModules()` and
   `FullyRemovedModules()` return `nil` when empty (`var out []ModuleID` with
   no append), while `SharedPackages()` returns a non-nil empty slice
   (`make([]PackageID, 0, ...)`) - `null` versus `[]` under `encoding/json` if
   either were marshalled today. §8's own "empty is stated, not implied" rule
   does not already settle this: it names six specific classification lists
   and says explicitly it "governs these six lists and no others", so this
   inconsistency is a fresh decision for step 10 to make, not one the
   existing rule already resolves.
2. **`Modules` is exempt from MILESTONE-0007 follow-up 2's ALIASING clause,
   but not from its "hands out live slices" one.** `EntryEdgesRemoved`,
   `ReachablePackages`, `RetainedByRoot` and `RetainedViaLocal` alias values
   borrowed from `DirectRoot`/`RootAttribution`; `Modules` is a freshly built
   slice of value types on every call and aliases nothing upstream, so that
   specific concern does not apply to it. It is still a live slice a caller
   can mutate through, because `Result.Impact()` (`internal/collect/collect.go`)
   returns `r.impact` directly rather than a copy - so a caller holding the
   returned `[]model.ImpactResult` and mutating one element's `Modules` in
   place would corrupt `collect.Result`'s own stored state, the same class of
   exposure follow-up 2 names for `Graph()`, `FirstPartyClosure()`,
   `DirectRoots()` and `Attribution()`. An earlier revision of this bullet
   claimed exemption from follow-up 2 outright rather than from only its
   aliasing half; corrected here.
3. **`moduleExternalCounts`'s per-root `after` computation duplicates
   `Impact`'s own `RootStillReachable`/`RootOwnersAfter` scan** in the sense
   that both iterate `after` once per root; they are not merged into one pass,
   for the same reason `reachableFrom` and `frontierReach` are kept as
   separate functions rather than one with a flag (`internal/reach/owners.go`)
   - two different quantities computed over the same set, kept textually
   apart so an edit to one is not read as touching the other. Not measured as
   a performance problem on any fixture.
4. **Neither of *What it decides*'s two constructed-graph examples - the
   ones separating "sole owner" from the actual agreement/disagreement
   condition - is committed as a test**, fixture or constructed-graph
   either. Both are ordinary acyclic shapes a real `go list` graph could
   produce (unlike the cycle shapes `internal/reach/reach_test.go`'s own
   comment says fixtures can never exercise - neither example here needs
   that); they simply are not built as one yet. This round verified both
   directly against `Impact`/`OwnerSets` with a throwaway scratch test, not
   committed, per the explicit instruction to record rather than build a new
   fixture in this commit. `TestImpactModulesIsSorted`
   (`internal/reach/impact_test.go`) IS a committed step-9 constructed-graph
   test, added this round for the ordering property, so this is narrower
   than a blanket "no step-9 unit test" claim; what remains open is a
   committed test - fixture or constructed-graph - for either
   agreement/disagreement example, and for `testdata/localboundary`'s and
   `testdata/mixedreading`'s module-accounting rows, which cannot separate
   the readings today because both fixtures carry only single-package
   external modules.
5. **MILESTONE-0007 follow-up 5 (`--tests=include|only` impact rows
   untested) now widens to `Modules`**, whose counts are variant-keyed the
   same way `LostPackages` and the rest of `ImpactResult` already are: no
   test in this repository collects a fixture under `include` or `only` and
   reads a `Modules` row off the result, any more than it did for the
   package-level fields follow-up 5 named. That follow-up's own figure - "all
   28 `impactTargets`" - predates `partialmodule`, the target this round adds
   to that table; the count is not restated here, since restating it without
   re-measuring is exactly D11's failure mode, and re-measuring it is this
   follow-up's own business when it is taken up, not this record's.
6. **Two pre-existing comments mislabeled the module accounting "step 8"**,
   found and repaired this round rather than left open:
   `internal/model/model.go`'s `RootAttribution` doc and
   `internal/reach/owners.go`'s `OwnerSets` doc both listed "no module-level
   [...] accounting" inside a sentence enumerating what step 8 does not
   compute, which was already imprecise when written (module accounting is
   step 9's) and became actively wrong once `Modules` existed for anything to
   compare against. Both now separate step 8's items from step 9's
   explicitly. Listed here rather than only in the commit message because
   both sites are pre-existing and were not otherwise touched by this
   milestone's own diff.
