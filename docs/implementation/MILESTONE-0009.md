# MILESTONE-0009 — The `surface` / `impact` / `who` CLI

**Date:** 2026-09-09
**Status:** completed

Implements §13.1 step 10 over steps 1–9: §6.1's subcommand grammar, §6.2's
`surface` screen, §6.3's `impact` screen, and §6.4's `who` as a registered but
unanswered command. Human-readable output only — machine-readable output is
§13.1 step 16.

Nothing about the graph, the owner sets, the partition or the module
accounting changes here. Step 10 renders what steps 1–9 already measured and
computes exactly one new count.

## Normative sources

- `spec/depmag_spec.md` §2.2 and §2.2.1 (effective build context), §3.3 (a
  root may survive its own removal), §3.4 (the partition and the target-level
  identity), §3.5 (affected vs fully removed), §4.3 (ownership classes), §4.4
  (the `local` bucket is always visible), §4.6 (*What an assertion excluded*),
  §4.7 (records carry which assertions were in effect), §4.8 (unresolved local
  boundaries, the `S_X^local` display rules), §5.1 (standard library), §5.2
  (`golang.org/x/*`), §6.1 (grammar, flags, exit codes), §6.2 (`surface`),
  §6.3 (`impact`), §6.4 (`who`), §7.1–§7.7 (output rules), §8 (*Empty is
  stated, not implied*), §8.1 (one source of truth per fact), §8.3 (reporting
  boundary), §9.4 (path normalization), §11.1/§11.3 (fixtures), §13.1 step 10,
  §16 principles 22, 23, 24, 25.
- `docs/decisions/ADR-0003-matched-packages.md` (Accepted) — one TARGET
  pattern is not one package.
- `docs/decisions/ADR-0004-frontier-stopping-traversal.md` (Accepted) — rule 2
  (the retained split is written on the owner sets) and rule 3 (the guard on
  the §3.4 identity).

## Implemented

### §6.1 grammar

```text
depmag surface TARGET
depmag impact  TARGET DIRECT_ROOT
depmag who     TARGET MODULE_OR_PACKAGE
```

Subcommands only. The bare `depmag TARGET...` positional form earlier builds
accepted is gone: §6.1 says "Positional-only forms are not mixed with
subcommand forms" in as many words. Exit codes are §6.1's two and only those —
0 completed, 2 could not analyse — since DepMag issues no verdicts.

### §6.2 `surface`

Header counts (`external packages`, `external modules`, `direct roots`), the
optional §5.1 stdlib line, the §4.8 attribution state, the §4.4 unclassified
`local` bucket, the §3.4 identity statement under ADR-0004 rule 3's guard, the
ranking table with its legend, and §7.7's recorded findings.

Ordering is §6.2's: LOST descending, FULL descending, root path ascending.

### §6.3 `impact`

The entry-edge count and the edges themselves (§2.6 — naming the change, not
only its effect), the partition block with the retained split always shown
(§4.8), §3.5's two module quantities plus the per-module BEFORE/AFTER/LOST
table, §3.3's two root-survival facts, the retained-modules block, and §6.3's
redirect for a reachable subject that is not a direct root.

### §6.4 `who`

Registered, validated, resolved — and unanswered. See *Decision A* below.

### One new measured quantity

`model.TargetIdentity.DistinctExternalModules`:

```text
|{ module(p) : p ∈ Reachable(T, G), p external }|
```

filled in `internal/reach.Impact`'s existing pass over `before`, beside
`DistinctExternalPackages`. §6.2's header needs "external modules" over the
reachable-external set, and that set exists only where `before` does.
Re-deriving it in the renderer from `collect.Result.Packages` would be a
different set — `Packages` is everything the collection carries, a proper
superset of `Reachable(T, G)` under a test-aware load and on
`testdata/matchednotreachable` — and would put a second, differently-scoped
answer to one question on the screen beside this one (§8.1).

## Key code locations

- `cmd/depmag/main.go` — the subcommand table (§6.1's grammar as data),
  per-command flag sets and arity, the `--json` refusal, and `whoNotBuilt`.
- `internal/report/scope.go` — `buildContext` (§7.6's effective context,
  extracted from `Summary` rather than written twice), `scope` (target +
  context), `configuration` (§4.7).
- `internal/report/surface.go` — `Surface` and its parts: `attribution`
  (§4.8), `localBucket` (§4.4), `identityStatement` (§3.4 + ADR-0004 rule 3),
  `table` (§6.2 ordering, the column split, the legend, §7.2's statement),
  `emptyTable`.
- `internal/report/impact.go` — `Impact`, `anyRetainedViaLocal` (§4.8's
  quantifier), `rootSurvival` (§3.3), `moduleTable` (§3.5), `retainedModules`,
  `notADirectRoot` (§6.3's redirect), and `SubjectError`.
- `internal/report/report.go` — `Summary` refactored onto the extracted
  helpers; `ownership` split into `classCounts` and `assertions`.
- `internal/model/model.go` — `TargetIdentity.DistinctExternalModules`.
- `internal/reach/impact.go` — that field's single measurement.

## What it decides

### Decision A — `who` is registered but not answered in this build

`who` is parsed, its arity checked, its subject argument accepted, and its
target and build context resolved. Then it exits 2 saying no `who` result
exists in this build.

**It is not an unknown-subcommand error.** §6.1 declares the grammar; making
`who` unknown would make the specification's own grammar a lie about the
binary that implements it.

**Why nothing partial is printed.** §6.4 is explicit: "Listing owners is not
sufficient. The user is asking what must stop happening for the dependency to
disappear. Every `who` result states that explicitly." Subject auto-detection
is §13.1 step 11 and removal-condition reporting is step 12. A `who` that
listed owners without the removal condition would be a `who` result that
violates §6.4. A `who` that produces no result does not violate §6.4 at all,
because the rule is quantified over results. Producing none is therefore the
only conforming behaviour available to a build that stops at step 10, and step
11 does not have to re-derive that.

**The diagnostic has a constraint on it.** "Not built" and "rejected
invocation" share exit code 2 — §6.1 has only 0 and 2, and inventing a third
would be a verdict — so the whole difference is carried by the words. The
message says the capability is missing, says the command line was accepted,
echoes the target and subject that resolved, and names §6.4 and step 12.
`TestWhoIsRegisteredAndReadsAsUnbuiltNotRejected` holds the two apart,
including the contrast case: a wrong-arity `who` must not report itself as an
unbuilt capability.

### Decision B — `--json` is refused by name, naming step 16

All three commands accept `--json` as the §6.1 flag it is, and exit 2 stating
that machine-readable output is §13.1 step 16.

Reporting it as an unknown flag would misdescribe the grammar. Emitting
today's `collect.Result` dump from `impact` was rejected for a different
reason: that document does not answer the command's question, and shipping it
under `--json` would make it a de facto interface that step 16 would then have
to break. Keeping the bare positional form to carry the dump was rejected
because §6.1 forbids it in as many words.

`report.JSON` therefore has no caller until step 16. It is kept rather than
deleted: it is the shape step 16 starts from, and deleting and re-adding it
would lose the reasons written on it.

**Two defect records became non-reproducible, and both say so.**

- **D1**'s reproduction transcript is literally `depmag --json
  <abs>/internal/model`. That route no longer runs. D1 now records this,
  together with the re-measurement through the human screen — `depmag surface
  <abs>/internal/model` echoes the same absolute pattern — and the fact that
  D1's severity sentence ("two runs on different machines differ") is
  temporarily unobservable by its stated route, since there is no canonical
  output until step 16 for it to be observed on. The defect is unchanged.
- **D6**'s `include`/`only` counts were measured off the same `--json` dump.
  D6 now records that, carries a fresh measurement of its §10.2 half through
  the new surface, and says which half cannot be re-measured on the existing
  fixtures and why.

Neither measurement was deleted or rewritten. A defect record whose
reproduction no longer runs, with nothing noting it, is exactly the failure
D1's own re-measurement note exists to prevent.

### The human target echo is inside D1, not a second defect

`collect.Result.Target` is ONE field, populated once from the CLI's argument
at the collection boundary. §9.4 requires normalization "at the collection
boundary and must never reach canonical output" — upstream of every sink. The
JSON `target` field and the human echo are two sinks reading that one value,
so a correct D1 fix closes both together.

The operational consequence is written into `internal/report/scope.go`: the
target is rendered from `Result.Target` and from nothing else. No path is
re-derived in a renderer, from the working directory, from a matched package
or from anything else. Either would be a genuine second instance that D1's
collection-boundary repair would not close.

D1 is not fixed here and not widened.

### §7.2 is unconditional on §6.2's table, and not required on §6.3's

§7.2: "Per-root `REACH` and `SHARED` sets overlap between roots. Summing them
down a column produces a number larger than the distinct target surface. Every
table that shows them states this."

That sentence carries no row-count condition, and the reason survives a
one-row table: a reader cannot tell from a single row whether the same target
under another build context would add a second. So `surface` prints the
statement whenever it prints the table, at one row and at many.
`TestOverlapIsStatedWhereverReachOrSharedIsShown` asserts both arms were
actually rendered, so the unconditional half is not the half nothing measured.

`impact` prints no such statement. §7.2's rationale is about summing a column
across roots, and `impact` shows one root with no column to sum. The spec's
own worked examples separate the two: §6.2's example output carries the
statement, §6.3's normative example omits it. This reporter follows both.

**Neither reading is taken from `internal/report`'s existing caveat gate.**
That gate is `§4.6`'s, over per-rule EXCLUDED counts, and it is itself wrong —
filed as **D14**, not fixed here.

### D14 — the §4.6 caveat gate, filed rather than fixed

`internal/report/report.go`'s `assertions` prints §4.6's overlap caveat only
when `len(c.ExcludedByRule) > 1`. §4.6's own sentence — "Output therefore also
carries the distinct total — the union — and says that the rows may overlap
and must not be summed" — has no such condition. It is a conditioned reading
of an unconditional sentence, in a section step 10 does not implement, over
different quantities from §7.2's. Repairing it inside step 10 would be silent
scope creep, and the repair has a real choice in it (print unconditionally, or
amend §4.6) that is the owner's. Filed as D14 with the code verified and §4.6
quoted.

### §4.8's quantifier is taken over the target, not over one root

§4.8's table rule is "when any `S_X^local` is non-empty, the column is split,
or `SHARED` is relabelled `RETAINED` with the local portion reported
separately. The 'through other roots' wording is never used over an unresolved
boundary."

`surface` splits the column for the whole table when any root's `S_X^local` is
non-empty, which is §4.8 read directly. `impact` uses the SAME quantifier,
which is stricter than §6.3 alone requires: §6.3 would permit "through other
roots" on a root whose own local portion is zero, even on a target where
another root retains across a boundary. That permission is declined. One
target described in two vocabularies on two screens makes "which screen is
telling me the truth" a real question, and §6.3 permits the collapse rather
than requiring it, so declining it violates nothing.

The retained split is shown unconditionally on `impact`, in both states, so
one screen shape covers both and the partition is always visible.

### §5.2 needs nothing at this step

`golang.org/x/*` is grouped for interpretation and never excluded or
discounted (§5.2), and grouping is §13.1 step 15. Step 10's only obligation is
that no count excludes or discounts it — satisfied because no count on either
screen filters by module path at all. Verified: `grep -rl 'golang.org/x'
internal/collect/testdata/` returns nothing (exit 1), so §5.2's grouping
cannot be exercised against a fixture at this step either way.

## Fixtures/tests

No new fixtures. Every rule below is pinned against the existing matrix.

**Properties over the whole fixture matrix** (`internal/report/render_test.go`,
following `internal/collect`'s `TestPartitionBalancesOnEveryFixture`
precedent). Every screen this build can produce is rendered — one `surface`
per target and one `impact` per direct root — and each property is asserted
over all of them:

| Test | Rule |
| --- | --- |
| `TestRenderMatrixIsNotVacuous` | the matrix produces screens at all |
| `TestLostIsNeverShownAlone` | §7.1, on the header AND on every row's column count |
| `TestOverlapIsStatedWhereverReachOrSharedIsShown` | §7.2, including single-row tables |
| `TestNoScoreVocabulary` | §7.3 |
| `TestEveryScreenCarriesItsScope` | §7.6, target from `Result.Target` and the effective context |
| `TestScopeCarriesModfileAndOverlayIdentity` | §7.6's `-modfile`/`-overlay` clause, which no fixture supplies |
| `TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom` | §4.4, both the list and the "not counted above" clause |
| `TestRetainedIsRelabelledOverAnUnresolvedBoundary` | §4.8's exclusivity claim, with a positive arm so the negative is not vacuous |

**Targeted tests** (`internal/report/commands_test.go`), each naming the
fixture that supplies the state:

- `TestSurfaceOrdersByLostThenFullThenPath` — §6.2's three ordering keys, one
  fixture per key (`edgeremoval` for LOST against alphabetical order,
  `partialmodule`, `sharedmodule` for the path tiebreak);
- `TestRootSurvivingItsOwnRemovalIsReportedNotAnError` — §3.3 and §7.1's exact
  misreading case, on `edgeremoval`'s `corp.example/a` (LOST 0, still
  reachable);
- `TestEmptySurfaceIsStatedNotImplied` — principle 22 on `twotargets`, which
  has no external surface at all;
- `TestOwnerlessTargetStillRanksWhatItCanAndSaysWhatItCannot` — §4.8 on
  `ownerless/app`, including that the two empty-ranking messages are
  distinguishable;
- `TestImpactRedirectsAReachableNonRoot` and
  `TestImpactSaysWhenTheSubjectIsNotReachableAtAll` — §6.3;
- `TestModuleAccountingKeepsBothQuantities` — §3.5 on §11.3's
  `partialmodule`, where the two quantities differ (3 affected, 2 fully
  removed);
- `TestStdlibContributesToNoThirdPartyMetric` — §5.1.

**End to end through `run()`** (`cmd/depmag/main_test.go`):

- `TestExitCodes` — per-command arity, unknown command, the bare positional
  form no longer being one, `--json`, a flag after the arguments;
- `TestWhoIsRegisteredAndReadsAsUnbuiltNotRejected` — Decision A's constraint,
  with the rejected-invocation contrast;
- `TestJSONIsRefusedByNameNamingTheStepThatBuildsIt` — Decision B, on all
  three commands;
- `TestSubcommandsRenderThroughRun` — the screens reach stdout and the
  redirect reaches stderr;
- `TestDiagnosticsCarryNoMachineLocalPath` — extended to two fixtures and to
  the success paths. With `--json` gone the human screens are the only output
  this build produces, so they are the only remaining place a machine-local
  path can reach a user.

## Verification

```text
make check:  OK  make check
```

## Non-semantic implementation decisions

- **One spelling of the build context.** §6.2's illustrative example writes
  `cgo=off, tests=excluded` and omits module mode, which §7.6 does not permit.
  The example is followed for its shape and `Summary`'s existing spelling for
  its content, so the tool has one spelling of `cgo` and of `tests` across its
  screens.
- **`Summary` is kept.** It renders collection-level counts §6.2 does not, and
  it lost its production caller with the bare positional form exactly as
  `report.JSON` did. Both keep their tests.
- **The scope block is a `Target` block rather than a title suffix.** §6.2's
  example puts the target in the title; a block loops over `Result.Target`
  without assuming it holds exactly one element, which keeps the renderer
  honest about a field that is a slice.
- **The entry-edge list is capped at ten** with "... and N more". §6.3 shows
  only the count; the edges are shown because §2.6 makes them the object of
  the counterfactual, and the cap keeps a real repository's screen readable.
- **The matrix is memoized** across the property tests: re-collecting 29
  fixtures once per property measures nothing new.

## Known follow-ups

1. **D14** — the §4.6 caveat gate. Filed, not fixed.
2. **D6's §10.3 half cannot currently be re-measured through a rendered
   screen.** No fixture has external surface with test variants, and every
   §6.2 figure except the stdlib line is quantified over external surface. A
   fixture for it belongs with §13.1 step 14.
3. **`--all-paths`, `--packages`, `--module`, `--package` are registered and
   read by nothing.** They exist so a grammatical `who` invocation is not
   refused as an unknown flag. Steps 11 and 12 give them behaviour.
4. **§5.2 grouping is unexercised by any fixture.** Step 15's work, and it
   will need a fixture with a `golang.org/x/*` path — there is none today.
