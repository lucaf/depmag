# MILESTONE-0008 — Affected vs fully-removed module accounting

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
FullyRemoved(M)   ⟺ PackagesAfter(M) == 0

scope(X) = { M : ∃ p ∈ R_X, module(p) = M }                     (implementation decision, below)

AffectedModules(X)     = { M ∈ scope(X) : PackagesLost(M) > 0 }             (§3.5)
FullyRemovedModules(X) = { M ∈ scope(X) : FullyRemoved(M) }                 (§3.5)
```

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
appears as an all-zero row. It never does: `TestPartialModuleFixturePinsSection113`
pins that `corp.example/b` is absent from `impact(corp.example/a).Modules`
entirely, not present with zeroes.

**`PackagesBefore`/`PackagesAfter` are counted over the target's
reachability, never over `R_X`.** This is the whole difficulty of the step,
and the reason `testdata/partialmodule` had to be built and measured against
both readings before the production code was written (see *Fixtures/tests*).
`R_X` decides scope only.

**Every module in scope has `PackagesBefore ≥ 1`, so `FullyRemoved` is never
vacuously true.** `R_X ⊆ before` because `R_X`'s walk only follows real graph
edges from a head that is itself reachable from a target root, so a module
with a package in `R_X` has that same package in `before`. Not asserted at
runtime (see below); checked in
`TestPartialModuleFixturePinsSection113`, which asserts `PackagesBefore ≥ 1`
on every row of both `impact(A)` and `impact(B)`.

**No new runtime assertion.** §3.5 mandates none, unlike §3.4's
`REACH = LOST + SHARED` and §8.1's count identity, and none is added here by
analogy - `moduleImpacts`' doc comment in `internal/reach/impact.go` records
this as a deliberate decision of this step, not an oversight, so a later
reader does not add an `AssertModules` by pattern-matching on the two
assertions that do exist. The relation `Σ_M PackagesLost(M) = |L_X|` that this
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
$ cd internal/collect/testdata/partialmodule && go list -deps -f '{{.ImportPath}} -> {{join .Imports " "}}' ./cmd/app
corp.example/h -> 
corp.example/y/p1 -> corp.example/h
corp.example/a -> corp.example/y/p1
corp.example/y/p2 -> 
corp.example/b -> corp.example/y/p2
example.com/pm/cmd/app -> corp.example/a corp.example/b
```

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
--- FAIL: TestPartialModuleFixturePinsSection113 (0.08s)
    moduleimpact_test.go:92: impact(A) corp.example/y = {... PackagesBefore:1 PackagesAfter:0 ... FullyRemoved:true}, want {PackagesBefore:2 PackagesAfter:1 ... FullyRemoved:false} ...
    moduleimpact_test.go:112: FullyRemovedModules(A) = [corp.example/a corp.example/h corp.example/y], want [corp.example/a corp.example/h]
    moduleimpact_test.go:132: impact(B) corp.example/y = {... PackagesBefore:1 PackagesAfter:0 ... FullyRemoved:true}, want {PackagesBefore:2 PackagesAfter:1 ... FullyRemoved:false} ...
    moduleimpact_test.go:145: FullyRemovedModules(B) = [corp.example/b corp.example/y], want [corp.example/b]
```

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

## Verification

```text
make check: OK
```

`gofmt -l .` and `go vet ./...` clean. Module and workspace files are
unchanged.

## Non-semantic implementation decisions

**`moduleExternalCounts` is called twice per collection, not memoised across
roots for the `after` side.** `before`'s counts are computed once and reused
by every root, since `before` does not change; each root's `after` is
necessarily distinct, so its counts are recomputed per root. Same complexity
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
   first emits an `impact` result (§6.3, step 10).
2. **`ModuleImpact` values are plain data, not aliased slices** - unlike
   `EntryEdgesRemoved`/`ReachablePackages`/etc. (MILESTONE-0007 follow-up 2),
   `Modules` is a freshly built slice of value types on every call, so it
   carries none of that follow-up's aliasing concern; noted so it is not
   mistakenly folded into follow-up 2's scope by a future reader.
3. **`moduleExternalCounts`'s per-root `after` computation duplicates
   `Impact`'s own `RootStillReachable`/`RootOwnersAfter` scan** in the sense
   that both iterate `after` once per root; they are not merged into one pass,
   for the same reason `reachableFrom` and `frontierReach` are kept as
   separate functions rather than one with a flag (`internal/reach/owners.go`)
   - two different quantities computed over the same set, kept textually
   apart so an edit to one is not read as touching the other. Not measured as
   a performance problem on any fixture.
