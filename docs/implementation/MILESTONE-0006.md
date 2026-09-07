# MILESTONE-0006 — Owner sets, attribution completeness, and the retained split

**Date:** 2026-09-07
**Status:** completed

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
Rules say exactly that: the two conditions are related but distinct. Under
inputs where every module carries one of §2.3's three classes, the boundary
list is empty exactly when attribution is complete; `owners.go` states that
relation and the one premise it needs.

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
map carrying an explicit `false`). `internal/collect/ownersets_test.go` pins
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
- **`sharedowner`** — §11.4's shared-owner shape. `owners(s) = {A, B}` and
  `S_A^root = {s}`. Fixture review measured that before this fixture every
  real-graph `S_X^root` expectation in the repository was empty and no
  real-graph `owners(p)` had cardinality above one, so the positive case for
  the split had no real graph at all.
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
   Recorded rather than acted on: it is a reporting question for a command
   that does not exist, and inventing the quantity now would be guessing at
   its shape.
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
   pins that, and is also the one input where the boundary-list/completeness
   relation in `owners.go` does not hold — which is why that relation states
   its premise.
7. **MILESTONE-0005 follow-up 7 (no real-graph moduleless head) is still
   open.** Untouched here.

## Commits

`git log` on this branch is the authority for which commits carry this record;
per the convention MILESTONE-0004 and MILESTONE-0005 both follow, a commit
does not state its own hash.
