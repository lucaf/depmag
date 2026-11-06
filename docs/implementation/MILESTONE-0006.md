# MILESTONE-0006 — Owner sets, attribution completeness, and the retained split

**Date:** 2026-09-07
**Status:** partial — the work is finished and verified; one contested review
finding is open and only the owner can resolve it (see *Open finding* below),
and `GOVERNANCE.md` says an author in that position "reports it as open and
does not declare the task complete". *Resolved by the owner, 2026-11-06:*
that finding is resolved in favour of the reading the code implements (see
*Open finding* below). It was the only open item this status named.

Implements §13.1 step 6 over ADR-0004 (Accepted, `cd7bf00`): the owner set
`R_X` of every direct root, §4.8's attribution-completeness condition, and the
split of `S_X` into what is retained through another root and what is retained
only via an unresolved `local` boundary.

Step 8 is **not** implemented and was explicitly out of scope: no `L_X`, no
`REACH`/`LOST`/`SHARED` partition, no module-level accounting, and no
evaluation of §3.4's target-level identity.

## Normative sources

- `spec/depmag_spec.md` §2.3, §2.4, §2.5, §2.6 (classes, `F0`, roots, entry
  edges), §3.2 (target roots, edge removal), §3.4 (`R_X`, `L_X`, `S_X`, the
  partition and the identity), §4.3/§4.6 (classification and assertions),
  §4.8 (completeness, the `S_X` split, the Rules list), §5.1 (stdlib), §8.
- `docs/decisions/ADR-0004-frontier-stopping-traversal.md` (Accepted), rules
  1-5, and its *Required fixtures* F1/F2/F3.
- `docs/decisions/ADR-0003-matched-packages.md` rule 8 (a matched package
  owning no module is a target root and is never in `F0`).

## Implemented

```text
R_X       = external packages reached from X's entry edges by a walk that
            does not expand any package in F0, before removal   (§3.4, rule 1)
owners(p) = { X : p ∈ R_X }                                              (§4.8)
ownership_complete ⟺ ∀ reachable external p : owners(p) ≠ ∅               (§4.8)
S_X       = R_X ∩ after                                                  (§3.4)
S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )                              (§4.8, rule 2)
S_X^local = S_X \ S_X^root                                               (§4.8)
unresolved local boundaries = the `local` modules on ownerless paths      (§4.8)
```

`before` and each `after` are `Reachable(T, ·)` in §3.2's plain sense, seeded
by `T` = the target's matched packages (rule 4).

## Key code locations

- `internal/reach/owners.go` — `OwnerSets`, and the two traversals the ADR
  exists to keep apart: `frontierReach` (rule 1, stops at `F0`) and
  `reachableFrom` (§3.2's plain reachability, with an optional cut set). They
  are separate functions rather than one function with a flag, deliberately.
- `internal/model/model.go` — `Attribution` and `RootAttribution`.
  `Attribution` is §8's declared type, and `Complete`, `OwnerlessPackages` and
  `UnresolvedLocalBoundaries` are §8's field names verbatim. `Roots` and
  `Owners` are additions to *that* sketch. Three of `RootAttribution`'s four
  fields are §8.1's under §8.1's names — `ReachablePackages` (`R_X`),
  `RetainedByRoot`, `RetainedViaLocal`; the fourth, `Module`, is §8's
  `DirectRoot.Module`, where §8.1 spells the same field `Root`. §8.1 also
  declares `LostPackages`, `EntryEdgesRemoved`, the module accounting,
  `RootStillReachable` and `RootOwnersAfter`, all step 8's and all absent
  here. §8.1's opening rule, *"One source of truth per fact.
  Views are derived, never stored in parallel"*, is then binding on step 8: it
  must build `ImpactResult` from these rather than recompute `R_X` beside
  them. Code review caught an earlier draft that renamed two of §8's fields
  without saying so, and a second that claimed §8 had no place for `R_X` at
  all.
  Not to be confused with §8.2's `OwnershipResult.UnresolvedBoundaries`, which
  is a different quantity for a `who` subject — see follow-up 1.
- `internal/collect/collect.go` — step 6 runs immediately after step 7, with
  a runtime guard that every root's `R_X` is non-empty.

## What it decides

**`S_X^root` is computed on the owner sets, never on a second reachability
call.** ADR-0004 rule 2. There is no reachability call in the split at all;
`ownedByAnother` is a membership test over `owners(p)`. The mixed reading —
rule 1 for `R_X`, plain reachability for §4.8's `Reachable` — is the reading a
careful implementer arrives at by default, and it labels a package retained
only through an unresolved `local` boundary as *retained through another
root*. `testdata/mixedreading` is the graph where the two answers differ.

**Post-removal reachability is computed here, and nothing else is derived from
it.** `S_X = R_X ∩ after` (§3.4) cannot be evaluated without `after`, so step 6
computes one per root by cutting exactly that root's entry edges. `L_X`, the
partition, the runtime `REACH = LOST + SHARED` assertion and the identity are
step 8 and are absent. This is the one place step 6 touches edge removal, and
the boundary is stated rather than left to be inferred.

**Completeness is quantified over `Reachable(T, G)`, not over every external
package collected.** An external package no path from a target root reaches is
not this target's surface.

**Two `local`-module conditions, deliberately not merged.** `S_X^local` is
reported wherever it is non-empty; the unresolved-boundary list contains only
the `local` modules lying on *ownerless* paths (§4.8's own words). On
`localboundary` the first is non-empty and the second is empty, and §4.8's
Rules say exactly that: the two conditions are related but distinct. The
boundary list is empty whenever attribution is complete; the converse does
**not** hold, and `owners.go` says so and names two inputs that break it —
"at least two", since every other input that breaks it violates a
precondition that file states.
An earlier draft of this paragraph asserted the biconditional under a §2.3
exhaustiveness premise, which round-2 review measured false and round-3
review found still standing here after the code comment had been corrected —
a repair that fixed one copy of a false statement and left another in the
record describing the repair.

**The result is not emitted.** §8 gives none of these quantities an emission
rule, and §4.8's JSON block is a report shape for a command that does not
exist yet (§6.2, step 10). `Result.attribution` is unexported with an
`Attribution()` accessor, exactly as `graph`/`FirstPartyClosure()` and
`directRoots`/`DirectRoots()` already are. ADR-0004's implementation note that
"the `S_X^local` condition needs [a JSON field], and naming it is step 6's
business" is answered at the Go level — `RootAttribution.RetainedViaLocal` —
and the emission shape is left to whichever step first emits one.

## Fixtures/tests

`internal/reach/owners_test.go` builds graphs directly, including shapes no Go
build can produce (an import cycle, a module with no decided class, an `F0`
map carrying an explicit `false`). Two of its tests exist because both
independent reviews measured the same gap: the boundary rule's two
discriminating conditions — that a boundary's tail is an `F0` member, and that
the walk deciding whether an ownerless package lies beyond it is
frontier-stopping — were pinned by nothing. Three mutations passed the whole
suite. The three tests whose comments claimed the property all reached
`unresolvedBoundaries`' `len(ownerless) == 0` early return first, so they held
for a different reason than they stated. `TestOwnerSetsBoundaryTailMustBeAnF0Member`
and `TestOwnerSetsBoundaryWalkStopsAtF0` have an ownerless package, so the
early return does not fire; each mutation was re-run against them and each is
now caught by exactly one.

The review of that repair found three more conditions of the same function
and of `after`'s seeding that no test reached, each measured as a mutation
surviving the whole suite, and each now has a test verified to catch it:
`TestOwnerSetsBoundaryWalksEveryHeadOfAModule` (two mirrored `local` modules,
each with two frontier heads — keeping one head per module drops an
unresolved boundary silently, in the under-reporting direction, whether it
keeps the first or the last),
`TestOwnerSetsBoundaryOrderIsSorted` (no test had ever produced two
boundaries, so the "sorted" contract rested on nothing), and
`TestOwnerSetsAfterIsSeededFromTargetRoots` (the `before` half of ADR-0004
rule 4 was pinned, the `after` half was not).

A third round found that the first of those three pinned its condition in one
direction only: an accumulation keeping one head per module is wrong whether
it keeps the first or the last, and the test's graph caught only the first
while its comment named the second. Its graph now mirrors two `local` modules,
so the head that reaches an ownerless package is first for one and last for
the other, and both shapes fail. The same round found the `S_X` split's own
sort pinned by luck rather than by construction — measured at 267 failures in
300 runs — so the split is now built by walking the already-sorted `R_X` list
instead of the map, which orders both halves by construction and leaves no
sort to pin. `internal/collect/ownersets_test.go` pins
the same function over real `go list` graphs.

Five new fixtures. Every set below was measured on the fixture, not derived
from the code:

- **`mixedreading`** — ADR-0004's Alternative B, its required fixture F2. The
  only fixture that separates rule 2 from the mixed reading: `R_A = {a, p}`,
  `R_B = {b}` (B's walk halts at `f ∈ F0`), and cutting `E_A` leaves `p`
  reachable through `cmd/app → f → tools → p`, so `S_A^root = ∅` and
  `S_A^local = {p}` where plain `Reachable(E_B)` would put `p` in the first
  set. Measured across every fixture module directory under `testdata` against
  `./...`, `./cmd/...` and `.`: three fixtures reach two or more direct roots
  — this one, `reentry` and `sharedowner` — and neither of the other two has a
  `local` module anywhere in its graph.
- **`ownerless`** — §4.8's opening graph, `F0 → local → external`, reached from
  the target side. Zero roots, `ownership_complete` false, two ownerless
  packages from one module (so a module-keyed count of
  `ownerless_external_packages` is distinguishable from the package count
  §4.8 specifies), and the `local` module named as the boundary.
- **`assertedexternal`** — `ownerless`'s graph plus one `.depmag.json` line
  asserting the workspace member `external`. Closes MILESTONE-0005 follow-up 6
  ("No fixture asserts a module `external`"), which step-7 review named the
  highest-value remaining gap. It is load-bearing for step 6 as well as step
  7: the asserted module carries **no version**, so an implementation reading
  "external" as "version-resolved" gets a different answer for the root set,
  every owner set, and `ownership_complete`. Its `tools` directory is also the
  first real-graph instance of §11's *a target-owning module asserted external
  → exit 2* row; the only prior coverage was over a constructed `Input`.
- **`sharedowner`** — §11's *two roots share a transitive* row.
  `owners(s) = {A, B}` and `S_A^root = {s}`. Fixture review measured that
  before this fixture every real-graph `S_X^root` expectation in the
  repository was empty and no real-graph `owners(p)` had cardinality above
  one, so the positive case for the split had no real graph at all. It is
  **not** §11.4's fixture — semantic review caught an earlier draft of this
  record claiming it was. §11.4 is `A → Y/p1`, `B → Y/p2`: two roots reaching
  two *different* packages of one module, so the module is co-owned while each
  package has cardinality 1, and its expected `Y reachable packages: 2 (A
  reaches 1, B reaches 1)` is not reproducible here. §11.4 stays uncovered;
  see follow-up 8.
- **`localdownstream`** — §4.8's "too broad" case: a `local` module downstream
  of a root. `R_x = {x, e}` (the walk passes *through* the `local` package),
  `owners(e) = {X}`, complete, and no boundary listed. It also measures an
  acquisition fact this repository had not produced before: a vendored
  external package importing a workspace member, which is what puts a `local`
  module downstream of a root at all. `reentry`'s vendored package imports
  back into the target's own first-party module, which is a different shape.

Existing fixtures gained owner-set assertions with no change to the fixture:
`localboundary` (the acceptance case — `S_e^local = {e}` while
`ownership_complete` is true), `reentry` under both targets (ADR-0004's F3 —
`R_x = {x}` under `./cmd/direct`, `R_x = {x, y, z}` under `./cmd/reentry`),
`vendorplain`, `versioned` and `localthrough`.

## Verification

```text
make check: OK
```

`go build ./...`, `go vet ./...` and `gofmt -l` are clean. Module and
workspace files are unchanged.

## Non-semantic implementation decisions

**Step 6 runs after step 7 in code**, as MILESTONE-0005 follow-up 1 and
ADR-0004's implementation notes both predicted: `R_X`'s walk starts at the
heads of the entry edges step 7 derives. §13.1's own order (6 before 7) is a
defect in the spec's list, unrepaired here — `spec/` is read-only to an agent
under `GOVERNANCE.md`.

**`S_X` is not stored, only its two halves.** They partition it, and storing
all three would let a future edit make them disagree.

**A package with no owner is absent from `Owners`, never present with an empty
slice.** Absence is the condition `ownership_complete` tests; two spellings of
it would let a consumer test the wrong one.

**One runtime guard, in `collect.go`, labelled per D6's convention:** every
direct root's `R_X` is non-empty. A root exists only because an entry edge
enters it and that edge's head is external, so the head is in `R_X`. It cannot
fire against any fixture today; it exists because the failure it catches — a
walk that stops at its own starting point — is silent, and prints `REACH = 0`
for a root the target demonstrably imports.

## Open finding (contested, for the owner)

The first independent semantic review of `0aef2f0` raised an **AMBIGUITY**:
that reading §4.8's *"Only the local boundaries lying on ownerless paths are
reported as unresolved"* as *paths to ownerless packages* — which is what
`unresolvedBoundaries` implements — is contradicted by §8.2 and by ADR-0004's
Alternative B line *"and the local boundary is reported"*.

Contested, on these grounds:

- §8 declares `Attribution` with `Complete // no reachable external package is
  ownerless` and `UnresolvedLocalBoundaries // only boundaries on ownerless
  paths`. That is the type this step computes.
- §8.2 declares a *different* type, `OwnershipResult`, for a `who` subject,
  with `Complete // no unowned path reaches the subject` and
  `UnresolvedBoundaries // local boundaries on unowned paths` — a different
  quantity, a different scope, and a field name one word apart.
- So the spec separates the two where it declares types. §4.8's prose is what
  uses one phrase for both.

The second, independent semantic review — of the repair, shown both the
finding and the contest — raised no ambiguity of its own, on three further
grounds: §4.8 defines "ownerless" as a predicate on packages and never on
paths; the spec says "unowned" for the other quantity and does not interchange
the two; and §11's matrix row for exactly this shape (*"package reachable via
a root and via a local boundary"*) specifies the retention outcome and says
nothing about listing a boundary. On ADR-0004's Alternative B line it observed
that the sentence sits in a rejection rationale, while the ADR's own
*Implementation notes* say the `S_X^local` condition needs a **new** field,
and its *Specification impact* leaves §4.8's boundary sentence untouched.

The strongest text on the other side, which belongs here so the owner is not
reading only one direction, is §4.8's *"too narrow"* paragraph: *"a package
may be reachable both through a root and through `F0 -> L -> E`. It has an
owner, yet a path exists that no root controls."* That is `localboundary`
exactly. It argues against a completeness condition written on `local`
imports, and §4.8 answers it with the `S_X^local` split rather than with the
boundary list — which is what this step computes and reports — but a reader
could take it as describing what "unresolved" is meant to cover.

That agreement is not a resolution. A contested finding is the owner's to
resolve, and it stays open until then. What turns on it: if the other reading
is correct, `UnresolvedLocalBoundaries` must also name the `local` modules on
non-root-owned paths to packages that *have* owners, which would make it
non-empty on `localboundary` and `mixedreading`, where the tests currently pin
it empty.

**Resolved by the owner, 2026-11-06, in favour of reading (A).** Reading (A)
is the owner's label for the reading `unresolvedBoundaries` implements:
`unresolved_local_boundaries` holds the `local` boundaries on paths to
ownerless packages. The finding and the contest above are kept as the
history of the question. The resolution rests on two passages of the
specification. §4.8: "Only the local boundaries lying on ownerless paths are
reported as unresolved; a `local` module sitting downstream of a root is not
a boundary and is not listed." (`spec/depmag_spec.md:1244–1246`). And §8.4
separates two quantities explicitly. `who`'s `all_paths_root_owned` and
`unowned_path_boundaries` are about one subject, and "They are about paths
to this subject, while §4.8's `ownership_complete` and
`unresolved_local_boundaries`, in the same envelope, are about ownerless
packages in the target" (`spec/depmag_spec.md:2326–2329`). §8.4 then states
the case the "too narrow" paragraph describes: "`all_paths_root_owned` can be
false where `ownership_complete` is true" (`spec/depmag_spec.md:2330–2331`).
The two lists are distinct quantities. For a `who` subject, a `local` module
on a path no root controls is what §8.2's `UnresolvedBoundaries` reports,
"local boundaries on unowned paths" (`spec/depmag_spec.md:2170`), and not
what the target-wide list holds, so the contradiction the finding alleged
does not require changing the implementation. The tests that pin the
target-wide list empty on `localboundary` and `mixedreading` stand. No code,
specification or corpus change follows from this resolution.

This is not the earlier Q1 ruling. The second set of rulings of 2026-09-26
(`MATRIX-READINGS.md`, *Rulings of 2026-09-26, second set*) gave in Q1 what
"unresolved" means in §11's row "direct root retained only via an unresolved
local boundary": a boundary appearing in `unresolved_local_boundaries`. That
ruling said which list the row refers to. It did not say what the list
contains, which is the question resolved here.

The review was right about one thing regardless, and it is repaired: §8.2
already names and shapes the quantity `who` will need, so follow-up 1's
earlier claim that inventing it now would be guessing was wrong.

## Known follow-ups

1. **§4.8's phrase "unresolved local boundary" is overloaded, and `who` cannot
   be built on the field this step produces.** Fixture review raised this as
   an AMBIGUITY. `UnresolvedLocalBoundaries` implements §4.8's operative
   sentence — "Only the local boundaries lying on ownerless paths are reported
   as unresolved" — so it is empty whenever attribution is complete. But
   §4.8's own `who` subsection requires naming the boundary module for a
   subject with a non-root-owned path (*"1 path to this subject passes through
   an unresolved local boundary (example.com/foo)"*), and on `localboundary`
   that subject has an owner, so the list is empty exactly when `who` needs a
   name. §4.8's `SHARED` subsection and §11's *direct root retained only via
   an unresolved local boundary* row use the words the same way. Step 11/12
   needs a second, separately named quantity — the `local` modules that
   `S_X^local`'s surviving paths pass through — and must not reuse this one.
   The shape is **not** a guess, and an earlier draft of this record was wrong
   to say so — semantic review pointed at §8.2, which already declares it:
   `OwnershipResult.Complete` (*"no unowned path reaches the subject"*) and
   `OwnershipResult.UnresolvedBoundaries` (*"local boundaries on unowned
   paths"*), one word apart from this step's `UnresolvedLocalBoundaries` and
   quantified differently on purpose. So the spec is not ambiguous about the
   two quantities where it declares types; §4.8's prose is, because it uses
   one phrase for both. Nothing here is deferred for want of a shape: §8.2's
   quantity is a per-subject computation for a command (`who`, step 11) that
   does not exist, and computing it now would produce a field no caller can
   reach.
2. **JSON emission is still undecided** (MILESTONE-0005 follow-up 2, extended
   to `Attribution`). §4.8 names three keys (`ownership_complete`,
   `unresolved_local_boundaries`, `ownerless_external_packages`) but §8 gives
   them no emission rule and no command emits them yet.
3. **`Result.Attribution()` hands out live slices and the live `Owners` map.**
   Same pre-existing pattern as `Graph()`, `FirstPartyClosure()` and
   `DirectRoots()` (MILESTONE-0004 follow-up 6, MILESTONE-0005 follow-up 3);
   extended, not introduced.
4. **`assertedexternal` produces a state new to this codebase: a module with
   `Ownership == external` and no version.** Correct per §4.6 — an assertion,
   not a version, decides the class — but any later surface that renders an
   external module as `path@version` (§7, §8) must handle it.
5. **Step 8's positive and negative controls, named now so they are not
   rediscovered.** All derived by hand from the measured graphs, not computed
   by any code here, in the form `distinct external − Σ|L_X|` against
   `#{p : |owners(p)| ≥ 2}`. The identity **holds** on `sharedowner`
   (3 − 2 = 1 against 1, the only case anywhere with a non-zero right-hand
   side), on `assertedexternal` (3 − 3 = 0 against 0) and on
   `reentry ./cmd/direct` (3 − 3 = 0 against 0). It **fails** on
   `localboundary` (1 − 0 = 1 against 0) and `mixedreading` (3 − 2 = 1 against
   0), which are the two graphs where rule 3's *second* clause is what stops
   it being asserted — attribution is complete on both — and on `ownerless`
   (2 − 0 = 2 against 0), where the first clause stops it.
6. **MILESTONE-0005 follow-up 8 is answered, not closed.** It asked whether
   `DirectRoots`' two fail-closed conditions share a safety argument once
   `ownerless` is computable. They do not, and the same asymmetry now applies
   to `OwnerSets`: an unrecognised class fails out of `F0` (over-reporting
   surface, §4.1's safe direction) and fails out of `external` (under-counting
   surface, §4.1's defect direction). What makes the second safe is not the
   direction but the source: `OwnerSets` never invents surface a
   classification did not decide, and reports what it cannot attribute as
   ownerless instead. `TestOwnerSetsUnclassifiedModuleIsNeverExternalSurface`
   pins that. It is also one of the two inputs on which the converse of
   `owners.go`'s boundary-list/completeness relation fails — code review
   measured a second, a seed outside `F0` that reaches external code, where
   there is no crossing out of `F0` to name at all. That comment now says the
   converse is false and names both, rather than offering a premise that
   would make it true.
7. **MILESTONE-0005 follow-up 7 (no real-graph moduleless head) is still
   open.** Untouched here. MILESTONE-0005 follow-up 4 — no real-graph fixture
   for §4.8's `F0 → local → external` shape reached from the target side — is
   **closed** by `ownerless`; both reviews noted this record credited only
   follow-up 6.
8. **§11.4's shared-owner fixture does not exist.** See `sharedowner` above
   for why it is a different graph. Its expectations are `who` output, so it
   belongs to step 11/13.
9. **`RootStillReachable` (§3.3, §8.1, §14.1) is not derivable from this
   step's output**, and step 8 must not compute it over `RetainedByRoot`.
   Semantic review's counterexample, with the seeding stated because it does
   not follow from the edges: `app` **and** `f` are matched packages, so
   `F0 = {app, f}`; `app → a` (module A), `a → f`, `f → b` (module B),
   `b → a2` (module A). (Seeded from `app` alone, `f` is reached only through
   the external `a`, `F0` is `{app}`, and the counterexample collapses.) Then
   `E_A = {app → a}`, `R_A = {a}` and `S_A = ∅`, yet `a2` — another package
   of A — survives the cut. §3.3 asks whether any package of X is reachable
   after removal, which is a question about `after`, not about `S_X`.
10. **The new `R_X`-empty guard joins `opt.Patterns` into its diagnostic**,
    the same D1-class shape MILESTONE-0004 follow-up 9 already records as open
    for the `F0` guard beside it. Both guards are unreachable today, for
    different reasons — the `F0` one by three invariants `collect.go` names
    jointly (§4.3.1's rejection of an all-moduleless target, §4.3's
    target-first default order, and `FindingTargetOwningExternal`), this one
    by §2.6's external head — so what they share is the diagnostic's shape, not
    their unreachability. Recorded because this change extends the pattern
    rather than introducing it.
11. **No owner-set assertion runs under `--tests=include|only`.** `R_X`,
    `S_X^root`, `S_X^local` and the ownerless set are variant-keyed sets that
    §10.3 will require aggregating at the reporting boundary and §10.2 will
    require projecting under `only`. Nothing is emitted yet, so no rule is
    violated; the existing D6 defect covers the general case, and step 6's
    sets are new members of that class with no coverage.

## Commits

```
0aef2f0  Implement §13.1 step 6: owner sets, completeness, retained split
```

That is the commit that implemented step 6. **No list of the commits that
write this record is kept**, and the omission is the point: every version of
this paragraph before the present one carried a false or stale claim about
such lists — four of them, in the four commits that wrote the record before
this one, and each after the first was written while correcting its
predecessor. A record that enumerates the commits which write it is wrong
again the moment one more edits it, and this file has now demonstrated that at
its own expense.

`git log --follow -- docs/implementation/MILESTONE-0006.md` is the authority,
and it cannot go stale.

The four failures, recorded because deleting them silently would be its own
version of the defect:

1. `0aef2f0` wrote *"per the convention MILESTONE-0004 and MILESTONE-0005 both
   follow, a commit does not state its own hash"* — false of MILESTONE-0004's
   list, which states its own, marked "(this record)".
2. `7efdbe3` replaced that with MILESTONE-0004 and MILESTONE-0005 *"each
   omitting only its own recording SHA"*. Both reviews measured it false:
   MILESTONE-0004's list names two commits, of which only `b040c1f` is among
   the eight that wrote the file, while `88aa93d` is the implementation commit
   and touched no part of the record; MILESTONE-0005's list omits two of the
   ten that wrote it.
3. `f37bb75` then wrote *"MILESTONE-0004's list names two commits of the
   eight that wrote it"* — false by the same measurement item 2 quotes, since
   only `b040c1f` is among the eight. `13ac121`'s own commit message records
   this as a code-review finding; an earlier version of this list omitted it,
   which round-5 review caught as the same defect one level up: a post-mortem
   that drops the commit whose failure it is reporting.
4. `13ac121` corrected that post-mortem precisely — and left the hash list two
   lines above it naming two of the four commits that had by then written this
   file. That is the one that settled whether the construct is worth keeping.

All four are D11 instance 3 item 4's class, and instance 3 was itself recorded
at `0aef2f0`, whose own version of this paragraph carried failure 1.

One correction that belongs here rather than in an unamendable commit message:
`13ac121`'s message states that deleting `R_X`'s sort is *"caught by seven
tests"*. Measured here, with the mutant applied and the counts stated because
the figure is a distribution and not a constant: **16 distinct tests** catch it
at least once across the suite — 9 of them in `internal/reach` over
`-count=60`, 7 more in `internal/collect` over `-count=40` — and exactly one,
`TestOwnerSetsOutputIsSorted`, catches it on every run. "Seven" was a sample
from one low-repetition run, written down without its count. It is a running
tally stated as a measurement, in the commit whose argument is that a contract
pinned by luck is not pinned. Two earlier versions of this correction were
themselves wrong — one gave "nine" without saying it was `internal/reach`
only, and one guessed at which `-count` produces seven, which does not survive
measurement either.
