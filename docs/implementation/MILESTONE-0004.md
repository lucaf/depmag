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
the tests outweigh the algorithm roughly five to one.

## What it decides

**Seeds are the matched packages.** Never "every first-party package", never
"the target's module" — §2.4 names both, and both widen `F0`, move the
frontier outward and falsify §3.4.

**A seed enters `F0` only if it is itself first-party.** §2.4 alone is silent
here; ADR-0003 rule 8 is the deciding text. A moduleless package *can* be a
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
  through a local head exists, and so the only test of "the children of a
  stopped head are not admitted either".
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
| Seed from every first-party package | `reentry` + 4 others |
| Seed from every package of the seeds' modules | same |
| Walk *through* a `local` head without admitting it | `localthrough` — only |
| Admit a first-party head but never expand it | `versioned` chain — only |
| Fail *open* on an unclassified module | `reach` unit test — only |
| Reverse edge direction | 5 tests |
| Admit a moduleless head | 4 tests |
| Push every visited node, filter at admission | `reach` cycle test |

Three of those rows are pinned by exactly one test apiece. Weakening any of
the three reopens a hole a review already found once.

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
   one the spec gives.
2. **What `R_X`'s traversal does on re-entry is undecided, and blocks step 6.**
   Read literally, §3.4's plain reachability from the entry edges gives
   `owners(y) = {x, y}` on the graph above, and the target-level identity
   computes `2 − 2 = 0` against one package of cardinality ≥ 2 — failing with
   `ownership_complete == true`, exactly the state §4.8 says it is checked in.
   Stopping on re-entry makes it consistent but changes what `REACH` means.
   `F0` is identical under both readings, which is why step 5 was unblocked
   and step 6 is not. A Proposed ADR is the route.
3. **Clause-1 seeding of a test variant is not independently proven.** In
   `testseeds ./a`, `b [a.test]` imports `a [a.test]`, so it enters `F0`
   transitively whether seeded or not; a mutant dropping that seeding leaves
   the suite green. Measured and disclosed in the test's own comment. Closing
   it needs a fixture whose target has only an *internal* test file, where
   `p [p.test]`'s only first-party importer is `p.test` — which ADR-0003
   rule 4 excludes as a seed.
4. **Two behaviours are untested, and step 7 builds on both:** traversal
   continuing past an admitted *external* head, and traversal across a
   first-party edge between two *target-owning* modules. Test names were
   corrected so they no longer claim otherwise.
5. **The moduleless-seed rule rests on a rationale sentence** inside ADR-0003
   rule 8, whose heading concerns the all-moduleless rejection rather than the
   mixed case. Unobservable downstream today; it belongs in that ADR if the
   owner wants it airtight.
6. **`Result.Graph()` and `Result.FirstPartyClosure()` hand out live maps.** A
   downstream step that mutates them corrupts the result. This extends a
   pre-existing pattern rather than introducing one.
7. **§8's `Graph` sketch still names `Packages` and `Reverse`**, while the
   implementation carries `Edges`. That divergence predates this milestone and
   is untouched by it; only `FirstPartyClosure`'s placement was taken from §8.

## Commits

```
88aa93d  Compute the first-party closure F0
```
