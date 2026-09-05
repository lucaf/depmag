# MILESTONE-0004 — The first-party closure

**Date:** 2026-09-05
**Status:** completed

Implements §13.1 step 5 over ADR-0003, accepted 2026-09-04.

## Scope

Compute `F0`, the target's first-party closure (§2.4), seeded by the matched
packages ADR-0003 made normative. MILESTONE-0003 decided every module's
ownership class; this walks the graph under those classes and produces the
region every later definition is expressed relative to.

### Out of scope

No direct roots, no entry edges, no owner sets, no impact. `F0` changes no
user-visible output: §8 gives it no emission rule and no §10.3 aggregation
exemption — unlike `matched_packages`, which has both — so it is consumed
internally by steps 6+ and never reported. That falls out rather than being
arranged: the field sits on `Result`'s unexported `graph`, which
`encoding/json` never sees regardless of any tag.

## Normative sources

| Section | What it governs |
|---|---|
| §2.4 | the definition of `F0`, its seed, and the two seedings it names as wrong |
| §2.5 | the frontier, and why a widened `F0` moves it outward |
| §4.1 | the safe direction: over-reporting third-party surface is a nuisance, under-reporting it a defect |
| §4.3, §4.3.1 | the ownership classes traversal reads, and the spanning case |
| §8 | `FirstPartyClosure`'s placement on `Graph` |
| §13.1 | step 5's position: after classification (4a), before roots (6+) |
| ADR-0003 rule 2 | placement of the seed on the collection result, and of `F0` on `Graph` |
| ADR-0003 rule 8 | a package owning no module receives no ownership class, so it cannot be inside a first-party closure |

## Deliverable

```
internal/reach/reach.go            155 lines   the algorithm
internal/reach/reach_test.go       188 lines   6 tests on constructed graphs
internal/collect/firstparty_test.go 430 lines  14 tests on real `go list` graphs
internal/collect/collect.go                    wiring, accessor, non-emptiness guard
internal/model/model.go                        Graph becomes a struct
```

The ratio is the point. `F0`'s whole acceptance is membership assertions, so
the tests outweigh the algorithm four to one — 618 test lines against 155.

## What it decides

**Seeds are the matched packages.** Never "every first-party package", never
"the target's module" — §2.4 names both, and both widen `F0`, move the
frontier outward and falsify §3.4.

**A seed enters `F0` only if it is itself first-party.** §2.4 does not address
the seed's own class directly — which is what the code comments mean by calling
it silent — and ADR-0003 rule 8 is the text that settles it. §2.3 supports the
same answer independently, by making ownership a property of modules; see
follow-up 5. A moduleless package *can* be a
seed — `ownsNoModule` rejects a target only when *every* matched package lacks
a module — so `depmag fmt ./cmd/v` produces exactly that shape, and `fmt` must
be dropped rather than carried into the initial state.

**Admission is fail-closed:** `Ownership == model.FirstParty` exactly. Not
"stop if external or local", which admits the zero value of an unclassified
module and is backwards for the direction §4.1 requires. Written as one
admission condition rather than three exclusions for that reason.

**Variant identity is preserved.** `app/a` and `app/a [app/a.test]` are
distinct members; the bracketed display form is never parsed (§10.3).

## Fixtures/tests

Two fixtures added and one changed, all offline, under
`internal/collect/testdata/`:

- **`reentry`** — a vendored external module importing back into first-party
  code. `./cmd/reentry` reaches `f` only through `corp.example/x`, so `f`
  stays out; the mirror target `./cmd/direct` imports `f` directly, so it
  enters. Both wrong seedings §2.4 names get this fixture wrong. It is the
  frontier-restriction case of §2.5, measured rather than quoted.
- **`localthrough`** — a `go.work` whose local member imports back into the
  target's own module. It is the only graph where a package reachable *only*
  through a **local** head exists, and so the only test of "the children of a
  stopped head are not admitted" for the *local* stop clause. The external
  stop clause has its own tests — see follow-up 4.
- **`versioned`** (changed) — `cmd/v` now imports only `auth`, and `auth`
  imports `jwt`. The chain looks incidental and is not: it is the only
  real-graph test of expansion *past* an admitted head, as opposed to
  admission of one.

`internal/reach/reach_test.go` constructs graphs directly, for the same reason
`internal/ownership` takes a plain `Input`: a real `go list` graph is a DAG, so
no fixture can exercise termination on a cycle, and none builds a module with
no `Ownership` entry.

Three fixtures carry **reachability guards**. A negative assertion about a
package absent from the graph proves nothing, and all three were measured to
pass with their own discriminating edge removed before the guards were added.
Deleting that edge from `reentry`, `localthrough` or `vendorplain` now fails
by name.

## Verification

Eight wrong implementations were each built, run and confirmed to fail; every
mutation was reverted byte-identical and re-verified.

| Wrong implementation | Caught by |
|---|---|
| Seed from every first-party package | `reentry`, and several others |
| Seed from every package of the seeds' modules | `reentry`, and several others |
| Walk *through* a `local` head without admitting it | `localthrough` — **only** |
| Admit a first-party head but expand only the seeds' own modules | `versioned` chain — **only** |
| Fail *open* on an unclassified module | `reach` unit test — **only** |
| Reverse edge direction | 5 tests |
| Admit a moduleless head | 4 tests |
| Push every visited node, filter at admission | the `reach` cycle test, and real-graph tests too |

The load-bearing rows are the three marked **only**: each is pinned by exactly
one test, and weakening any of them reopens a hole a review already found once.
All three were reproduced independently at review. Row 4's label is the
mutant that was pinned: spelled more bluntly as "never expand anything", it
also fails the `reach` cycle test, so the exclusivity is the label's, not just
the row's. The counts in the other rows
are not exact — how many tests a mutant fails depends on how the mutant is
spelled, and two reviewers measured different numbers for the same description
— so read those rows as "caught, broadly" rather than as a measurement.

```text
make check:  OK
```

## Non-semantic implementation decisions

**A new package, `internal/reach`.** `collect`'s own doc claims two things: it
builds the canonical target-scoped graph, and it is the only place that sees
machine-local paths (§9.4). Reachability is a pure function of the model
`collect` already produced and touches no local state, so it is neither — and
steps 6–9 now have somewhere to live that is not a third concern on a 461-line
file.

**`model.Graph` becomes a struct** carrying `Edges` and `FirstPartyClosure`,
following §8's placement. `collect` is the only consumer; `internal/report`
and `cmd/depmag` never touch it, and canonical JSON is byte-for-byte
unaffected.

**The non-emptiness check is a guard, not a validation.** `F0` is non-empty in
a successful result by construction, but only because three invariants hold,
each enforced far from that line: `ownsNoModule`, §4.3's target-first default
order, and `FindingTargetOwningExternal`. Relaxing any one without revisiting
it would empty `F0` silently — a wrong answer to every one of steps 6–9 that
looks like a merely small one. Returned as an error rather than a panic: a Go
trace prints the machine-local absolute path §9.4 forbids and D1 already
tracks. No sentinel, since no user input reaches the condition.

## Known follow-ups

1. **§3.4's "exactly once" claim is false**, measured on a legal graph. Every
   path from the target to an external package does *not* cross out of `F0`
   exactly once: in `reentry` under `./cmd/direct`, the path
   `direct → x → f → y` leaves at `x`, re-enters at `f` — which is
   independently a member, by the separate edge `direct → f` — and leaves
   again at `y`. Nothing in this milestone depends on the claim; `reach.go`
   disclaims it rather than restating it, and §3.4's disjointness theorem
   still holds by a **last-crossing** argument rather than the first-crossing
   one the spec gives. Read as a constraint on `F0` the boxed claim would put
   `f` outside it, which §2.4 contradicts and §2.5's own worked text confirms
   — reachability through first-party edges alone is the criterion — so the
   definition governs and this milestone's `F0` is the only consistent one.
   The spec is read-only here: repairing §3.4's proof text is the owner's.
   Filed as **D7**, with the measured graph and both readings.
2. **What `R_X`'s traversal does on re-entry is undecided, and blocks step 6.**
   Measured on `reentry` under `./cmd/direct`, whose non-stdlib chain is
   `direct → x → f → y → z` (`f` first-party, the rest external), with entry
   edges `direct→x` and `f→y`:

   | | plain reachability | stopping at `F0` |
   |---|---|---|
   | `R_x`, `R_y` | `{x,y,z}`, `{y,z}` | `{x}`, `{y,z}` |
   | `L_x`, `L_y` | `{x}`, `{y,z}` | `{x}`, `{y,z}` |
   | `owners(y)`, `owners(z)` | `{x,y}` both | `{y}` both |
   | identity `3 − (1+2) = 0` vs cardinality ≥ 2 | **0 vs 2 — fails** | 0 vs 0 — holds |

   The literal reading fails with `ownership_complete == true`, exactly the
   state §4.8 says the identity is checked in. Stopping on re-entry makes it
   consistent but changes what `REACH` means. `REACH = LOST + SHARED` balances
   under both. `F0` is identical under both, which is why step 5 was unblocked
   and step 6 is not. A Proposed ADR is the route; this record is not one, and
   recording the question here resolves nothing. Filed as **D7** with
   follow-up 1, so it outlives this record.
3. **Clause-1 seeding of a test variant is not independently proven.** In
   `testseeds ./a`, `b [a.test]` imports `a [a.test]`, so it enters `F0`
   transitively whether seeded or not; a mutant dropping it from `F0`'s seed
   set leaves the suite green. (Dropping clause-1 variant seeding from
   `matchedPackages` itself is a different mutation and fails three tests —
   the gap is in what `F0` proves, not in what the seed rule proves.) Measured and disclosed in the test's own comment. Closing
   it needs a fixture whose target has only an *internal* test file, where
   `p [p.test]`'s only first-party importer is `p.test` — which ADR-0003
   rule 4 excludes as a seed.
4. **One shape is untested on a real graph: a first-party edge between two
   *target-owning* modules.** Step 7 builds on it. In `workoutside` both
   modules are target-owning, but no edge joins their packages; every other
   cross-module first-party edge here has exactly one target-owning end —
   `versioned`'s `cmd/v → corp.example/auth` and `classified`'s
   `cmd/app → sibling`, both admitted by assertion and both traversed. Since
   admission is class-only, this is fixture coverage rather than a suspected
   defect — and closing it costs a test, not a fixture. Measured: both
   `classified ./... ../sibling/...` and `versioned ./vendor/... ./cmd/v` make
   both ends of an existing first-party edge own matched packages. In each the
   far module's basis is still recorded as `assertion`, because that fixture's
   config also matches it.

   Test names were corrected so they no longer claim more than they pin. B3 is
   named for *excluding* an external head, because `vendorplain`'s `auth` and
   `jwt` are leaves with nothing past them to continue into — a limitation of
   that fixture alone, since `reentry` (`x → f`) and the `reach` cycle test
   (`b → c`) both pin that traversal stops at an external head which does have
   a first-party child.
5. **The moduleless-seed rule leans on a rationale sentence** inside ADR-0003
   rule 8, whose heading concerns the all-moduleless rejection rather than the
   mixed case. It is not the sole support, and the record earlier overstated
   this: §2.3 makes ownership a property of *modules*, so a package owning no
   module has no class and is not first-party under §2.4's own wording, and
   rule 8's rejection of `depmag fmt` is only justified if such a package
   cannot be in `F0` — the sentence is the premise the rule stands on. The
   consequence is unobservable today because `F0` is not emitted at all, and
   would stay unobservable if it were: measured on go1.26.3, all 317 records
   in `cmd/go`'s GOROOT closure report `Standard=true` with no module, and
   `command-line-arguments` can only ever be the sole matched package, which
   rule 8 already rejects. A one-line clarification in §2.4 would close it,
   and that is owner text.
6. **`Result.Graph()` and `Result.FirstPartyClosure()` hand out live maps.** A
   downstream step that mutates them corrupts the result. This extends a
   pre-existing pattern rather than introducing one.
7. **§8's `Graph` sketch still names `Packages` and `Reverse`**, while the
   implementation carries `Edges`. That divergence predates this milestone and
   is untouched by it; only `FirstPartyClosure`'s placement was taken from §8.
8. **Two predicates decide "owns a module".** `ownsNoModule` reads the raw
   record (`Module != nil`); `packageModules` reads the built model
   (`Module != ""`). They agree on every record `go list` emits today, and
   disagree only on a record carrying a module with an empty path. Latent, not
   live — and it is the same latent condition as follow-up 9, seen from the
   other end: such a record for every matched package is precisely what would
   pass `ownsNoModule`, be dropped by `packageModules`, and reach the guard.
9. **The empty-`F0` guard's diagnostic joins `opt.Patterns`**, so an absolute
   pattern would reach output — the D1 class, and the same shape `ErrNoMatch`
   already has. Unreachable today, since no input reaches the guard — which
   rests on follow-up 8 holding.
10. **§13.1 orders owner sets (6) before entry-edge derivation (7)**, yet
   `R_X` is defined on entry edges. Pre-existing, and it lands on whoever
   takes step 6.

## Commits

```
88aa93d  Compute the first-party closure F0
b040c1f  Record the first-party closure as MILESTONE-0004   (this record)
```

Every later commit on this branch repairs this record against a review of it.
The code, tests and fixtures are unchanged since `88aa93d`; `git log` is the
list, so that it cannot go stale here.
