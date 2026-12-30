# MILESTONE-0009 — The `surface` / `impact` / `who` CLI

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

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

*Since `candidate/strip-citations` the identity block prints only when the
guard refuses, as "Totals cross-check not run, because:" and the clause or
clauses that refused. The two are printed independently (`identityStatement`
in `internal/report/surface.go`), so both appear when attribution is
incomplete and a root also has surface that survives only across an
unresolved local boundary. An identity that is checked and holds is not
shown.*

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
superset of `Reachable(T, G)` — and would put a second, differently-scoped
answer to one question on the screen beside this one (§8.1).

**Corrected, with the measurement this claim was owed.** The sentence above
first read "a proper superset … under a test-aware load and on
`testdata/matchednotreachable`". The superset claim is true; the fixture was
not the reason. Measured at the repair commit by walking `Result.Packages`'
import lists from `Result.MatchedPackages`:

| target | matched | records | `Reachable(T, G)` | extras |
| --- | --- | --- | --- | --- |
| `matchednotreachable ./cmd/app` | 1 | 30 | 2 | 28, all stdlib |
| `reentry ./cmd/direct` | 1 | 33 | 5 | 28, all stdlib |
| `testseeds/app ./a --tests=include` | 3 | 127 | 75 | 52 |

That `matched` column read **4** when this table was first written, and the
value is 3. Re-measured over the same walk: `len(res.MatchedPackages)` for
`testseeds/app ./a --tests=include` is 3 — `example.com/app/a`,
`example.com/app/a [example.com/app/a.test]` and
`example.com/app/a_test [example.com/app/a.test]`. `example.com/app/a.test`
IS a collected node (it appears in `Result.Packages`, checked in the same run)
and is NOT in `MatchedPackages`, which is this row's own point rather than an
exception to it. The other three columns of that row (127 / 75 / 52) and the
other two rows' `matched` = 1 were re-measured and are unchanged.

`matchednotreachable` has ONE matched package, so nothing about its matched set
being mutually unreachable is doing any work; its 28 extras are the implicit
runtime closure `go list -deps` attaches to any `main`, which `reentry` shows
identically. The test-aware load is a real second cause and is measured above.
The fixture's name refers to configuration-candidate discovery
(`internal/collect/collect_test.go`), not to matched packages.

**And what still separates nothing.** On all three targets above the MODULE
sets of the two scopes are equal (2/2, 4/4, 2/2), so no fixture available today
distinguishes them for this field. Its scope is pinned by a constructed
`reach.Impact` input instead — see *Fixtures/tests* — and the missing fixture
is follow-up 5 below.

That third figure was first written as **1/1**, which is the wrong mode: 1/1 is
`testseeds/app ./a` under `--tests=exclude`, and under `--tests=include` — the
mode this table's own row names — the module sets are 2/2 (`example.com/app`,
`example.com/sib`, because `a/a_ext_test.go` imports `example.com/sib/s`).
"Equal on all three" is unaffected, and is in fact narrower than what holds:
re-measured over **all 29** targets of `internal/report`'s render matrix by a
throwaway test comparing the two module sets per target, they are equal on
every one — **0 separate**.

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

*Since `candidate/strip-citations` the message names neither: it says every
`who` result must state its removal condition, and that removal-condition
reporting is not implemented yet. The test asserts those words instead.*

### Decision B — `--json` is refused by name, naming step 16

All three commands accept `--json` as the §6.1 flag it is, and exit 2 stating
that machine-readable output is §13.1 step 16.

*Since `candidate/strip-citations` the refusal names no step: it says
machine-readable output is planned but not implemented yet, and that the flag
is part of the command grammar.*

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

**Correction: at `ac0a593` that constraint held in `internal/report` and not in
`cmd/depmag`.** The `who` diagnostic rendered `fs.Arg(0)` — the raw argument —
from the dispatch switch's default branch, with the collected result unused on
that branch. Measured at `ac0a593` on
`internal/collect/testdata/twotargets`: `who "$PWD/x/../cmd/alpha"
example.com/subject` echoed `target:  <ABS>/x/../cmd/alpha`.

What follows from it, and what does not. Nothing in that output was wrong:
`Collect` copies `Options.Patterns` into `Target` verbatim
(`internal/collect/collect.go`'s `Collect`), so the two strings coincide today.
Nor is it a second D1 instance or a §9.4 violation — §9.4's prohibition is on
*canonical* output, and this is stderr at exit 2. What was wrong is that four
durable records asserted a constraint the code did not keep: `ac0a593`'s commit
message, D1's amendment in `DEFECTS.md`, `internal/report/scope.go`'s comment,
and this section. The three that can be edited are corrected beside their prior
text; `ac0a593`'s message cannot be rewritten, so the correction is stated
here and in the repair commit.

`whoNotBuilt` now takes the `*collect.Result`, `who` dispatches from its own
`case`, and `cmd/depmag`'s
`TestWhoEchoesTheCollectedTargetNotTheArgumentVector` fails on any form that
renders something narrower than `Result.Target`.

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

**Owner-side question, in the same form §6.2's legend got below: §7.2's
disjointness sentence is deviated from on the split table, and the spec does
not carry the reading that permits it.** `spec/depmag_spec.md:1615` at `c98835d` states,
unqualified, "Only `LOST` sets are pairwise disjoint (§3.4)". On the
`REACH/LOST/RETAINED/VIA-LOCAL` table that sentence is false — see *The split
table's disjointness sentence was false* below for the membership proof — so
`internal/report/surface.go` prints a different sentence there, and
`render_test.go` now actively FAILS if the spec's own sentence appears on a
split screen. **The output is right; what is missing is authority for the
deviation.** This record argued elsewhere, as settled fact, that §7.2's
sentence "is written for the `REACH/LOST/SHARED` table". That is a defensible
reading and it is only a reading: §7.2's text does not carry it, and the same
spec defines the split table at lines 1247-1249. §6.2's stale legend was
recorded as needing an owner-side normative update on exactly this reasoning —
the spec is read-only to an agent — and §7.2 line 1615 was given no such note.
It has one now. **A normative update to §7.2 (scoping its sentence to the
unsplit table, or stating the split table's rule) is the owner's.** Recorded,
not resolved; no code change.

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
| `TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom` | §4.4, both the list and the "not counted above" clause, on `surface` AND `impact` |
| `TestRetainedIsRelabelledOverAnUnresolvedBoundary` | §4.8's exclusivity claim, with a positive arm so the negative is not vacuous |
| `TestDisjointnessClaimMatchesTheSets` | the printed disjointness sentence, against `L_X` and `S_X^local`. Measured for `L_X`; for `S_X^local` the arm is a live guard and not a measurement — see the correction below |
| `TestReachGlossSaysWhatRuleOneMakesItMean` | rule 1's gloss, on the two `reentry` targets that separate it from plain reachability (`./cmd/direct`, REACH 1) and from Alternative C (`./cmd/reentry`, REACH 3) |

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
- `TestStdlibContributesToNoThirdPartyMetric` — §5.1, including that the
  stdlib line does not claim a reachability scope its number is not counted
  over;
- `TestImpactSaysWhatItCheckedForAnUnmatchedSubject` and
  `TestImpactDoesNotCallALocalOrFirstPartySubjectUnreachable` — the redirect's
  alternative states what it checked and asserts no unreachability, on
  `localboundary/app`'s local module, own module and matched seed;
- `TestExternalModuleCountIsPinnedAtANonZeroValue` — `ownerless/app` renders
  `external packages: 2` against `external modules: 1`.

**In `internal/reach/impact_test.go`:**

- `TestImpactDistinctExternalModulesIsRestrictedToReachablePackages` — mutation
  coverage for the new count's scope, on a constructed input, beside the
  existing sibling for `DistinctExternalPackages`.

**End to end through `run()`** (`cmd/depmag/main_test.go`):

- `TestExitCodes` — per-command arity, unknown command, the bare positional
  form no longer being one, `--json`, a flag after the arguments;
- `TestWhoIsRegisteredAndReadsAsUnbuiltNotRejected` — Decision A's constraint,
  with the rejected-invocation contrast;
- `TestJSONIsRefusedByNameAsNotYetBuilt` — Decision B, on all three commands.
  Named `TestJSONIsRefusedByNameNamingTheStepThatBuildsIt` until
  `candidate/strip-citations`, when the refusal stopped naming a step;
- `TestSubcommandsRenderThroughRun` — the screens reach stdout and the
  redirect reaches stderr;
- `TestWhoEchoesTheCollectedTargetNotTheArgumentVector` and
  `TestWhoEchoesExactlyWhatCollectRecorded` — the target comes from
  `Result.Target`. The first is written on a two-pattern `Result`, which is
  where the two candidate sources separate observably; §6.1's grammar gives
  `who` one TARGET, so it is not reachable through `run()` and the test
  measures the renderer;
- `TestEveryDeclaredCommandDispatchesAnImplementation` — no command declared
  in the §6.1 grammar reaches the dispatch switch's default branch. Renamed
  from `...HasItsOwnDispatch`, which claimed more than the assertion sees.
  Measured by two mutations of `cmd/depmag/main.go`, each applied and
  reverted: a fourth `commands` entry with no `case` FAILS it; restoring the
  pre-repair shape — `who` deleted from the switch, the default calling
  `whoNotBuilt` again — leaves `go test ./cmd/depmag/` **ok**, because that
  shape prints byte-identical output and is not observable from outside
  `run`;
- `TestDiagnosticsCarryNoMachineLocalPath` — extended to **three** fixtures and
  to the success paths. With `--json` gone the human screens are the only
  output this build produces, so they are the only remaining place a
  machine-local path can reach a user. `classified` was added for the one code
  path that prints a path other than the target — `configuration()`, the
  selected ownership file's locator — which neither of the other two fixtures
  reaches. No leak exists there (`internal/ownership/config.go` sets `Path`
  only when `filepath.Rel` succeeds without escaping the analysis root, and the
  fixture renders `ownership configuration selected: .depmag.json`); what was
  missing was anything measuring it.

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
  `report.JSON` did. `Summary` keeps its four tests in
  `internal/report/report_test.go`. **Correction:** this line first read "Both
  keep their tests". `report.JSON` has none and never had any — measured,
  `grep -rn "JSON(" --include='*_test.go' .` returns nothing and exits 1, and
  this candidate does not touch `internal/report/report_test.go`. It is kept
  for the reasons *Decision B* gives, which are about the shape step 16 starts
  from, not about coverage. That it is now an untested and uncalled function is
  follow-up 6 below.
- **The scope block is a `Target` block rather than a title suffix.** §6.2's
  example puts the target in the title; a block loops over `Result.Target`
  without assuming it holds exactly one element, which keeps the renderer
  honest about a field that is a slice.
- **The entry-edge list is capped at ten** with "... and N more". §6.3 shows
  only the count; the edges are shown because §2.6 makes them the object of
  the counterfactual, and the cap keeps a real repository's screen readable.
- **The matrix is memoized** across the property tests: re-collecting 29
  fixtures once per property measures nothing new.

## Repairs after review

Two independent reviews — a semantic reviewer and a code reviewer, neither
supplied by the author — ran on the `ac0a593` diff. What follows is what their
blocking findings changed. The corrections to statements this document itself
made are written beside the original text above, not in place of it.

### ADR-0004's `REACH` gloss, which this step was the one reserved to write

ADR-0004 (Accepted) says under *Specification impact*: "**§6.2 / §7** — the
`REACH` column's gloss, wherever it is written, must say what rule 1 makes it
mean. Not drafted here … writing its wording before step 10 would be
guessing," and lists it under *Acceptance*. `ac0a593` shipped the gloss the ADR
replaced — "external packages reachable from this root".

Measured at `ac0a593` on `internal/collect/testdata/reentry`, `surface
./cmd/direct`: the row reads `corp.example/x  REACH 1`, while by import edges
`corp.example/x -> example.com/re/f` (first-party) `-> corp.example/y ->
corp.example/z` that root reaches three external packages. The label named the
second number beside the first, on a fixture already in the render matrix.

A gloss stating rule 1 is now held in one place
(`internal/report/surface.go`'s `reachGloss`) and printed wherever the quantity
is documented: `surface`'s legend, `impact`'s partition block, and `impact`'s
module table, whose header changed from "Modules reachable from this root" to
"Modules in this root's REACH" for the same reason.

**Second repair round: the first gloss written here was ADR-0004's REJECTED
reading, and this record said it was the ADR's own sentence.** The first repair
shipped *external packages this root reaches without going back through your
own code: the walk stops on re-entry to your own code*, taken from ADR-0004's
*Negative / tradeoffs* paragraph. Read strictly that is the ADR's description
of **Alternative C** — "`R_X`'s walk halts at every first-party package, not
only at those in `F0` … the walk never enters your own code" — which the ADR
rejects, and it is FALSE on the shipped numbers. Reproduced at `28b14e5` by
running `depmag surface ./cmd/reentry` inside
`internal/collect/testdata/reentry`: the row prints `corp.example/x  REACH 3`
directly beneath that gloss, because there `F0 = {cmd/reentry}` and
`example.com/re/f` is first-party but OUTSIDE `F0`, so the walk goes
`x -> f -> y -> z`. Rule 1 stops on re-entry to `F0`, not at first-party code
in general (`spec/depmag_spec.md:466-470`).

The gloss now reads *external packages this root reaches by paths that do not
re-enter the first-party closure of the target itself (§2.4); first-party code
outside that closure is walked through (§3.4, ADR-0004 rule 1)*, and one
sentence is true of both rows: `./cmd/direct` REACH 1 and `./cmd/reentry`
REACH 3. `TestReachGlossSaysWhatRuleOneMakesItMean` now asserts **both**
targets — the divergent one is what the finding turned on — and fails if the
Alternative C phrasing returns or if the gloss stops naming the closure.

*Since `candidate/strip-citations` the gloss reads "external packages this
root reaches, on routes that never pass back into first-party code your target
reaches on its own", and the check that it names the closure is deleted (see
follow-up 15). Both REACH figures are still asserted.*

**Owner-side question, beside the §6.2 one below: ADR-0004 is internally
inconsistent about this sentence.** Three of its paragraphs disagree:
*Negative / tradeoffs* supplies the "without going back through your own code"
phrasing and says it "has to appear wherever the column is documented (§6.2,
§7)"; *Alternative C* identifies that same phrasing as the reading the ADR
rejects and names `./cmd/reentry` as the target that separates them;
*Specification impact* says the wording is "Not drafted here" and requires only
that the gloss "must say what rule 1 makes it mean". The code follows the third,
which is the binding mandate. **Reconciling the ADR's own text is the owner's,
and `docs/decisions/` is read-only to an agent.** Recorded, not resolved.

**§6.2's own legend in `spec/depmag_spec.md` carries the stale wording and is
stale against §3.4 as ADR-0004 restated it.** This is spec against spec, not an
Accepted ADR outranking the spec: §3.4's **normative** text says packages
outside `F0` "are expanded normally whatever their class, first-party ones
included", because "a first-party package outside `F0` is not part of the
region the target controls (§2.4)" — which is rule 1 and agrees with the gloss
the code prints — while §6.2's legend is a stale **illustrative example** in the
same document. Normative text outranks an illustrative example, and ADR-0004
confirms rule 1 rather than overriding the specification. The specification is
read-only to an agent (`GOVERNANCE.md`), so the code follows the higher
authority and the legend stands uncorrected. **This needs an owner-side
normative update to §6.2 (and §7 wherever the column is glossed), and it is not
something a candidate can make.**

*Since `0a961a4` §6.2's legend reads "external packages this root reaches
without re-entering the first-party closure (§3.4)".*

**Correction (round 3).** This paragraph and the matching comment in
`internal/report/surface.go` previously said "the authority order puts an
Accepted ADR above the spec's illustrative example". `GOVERNANCE.md` ranks
`spec/depmag_spec.md` **first** and Accepted ADRs **second**, so that framing
inverted the authority order — the same defect class commit `3110697` repaired
in D11. The substantive justification was and is sound; only the framing was
wrong, and it is restated above as spec-versus-spec.

### §4.4's bucket is on both screens

§4.4: "`local` exists to be seen. It is rendered on the same screen as the
counts it is excluded from", and "A count that excludes an unclassified bucket
must say so beside the count." Neither sentence names a command.

`ac0a593` rendered the bucket on `surface` only, and the reading was encoded in
`render_test.go`'s `strings.HasPrefix(s.name, "surface ")` skip rather than
argued. `impact` shows four counts that exclude it — `Reachable packages`,
`Packages lost`, `Affected modules`, `Modules fully removed`. Measured at
`ac0a593` on `localboundary/app`, where attribution is complete and one
unclassified local module exists: `surface ./cmd/app` named
`example.com/lb/tools [go.work]`, while `impact ./cmd/app corp.example/e` said
"via an unresolved local boundary  1" and never named the module. Same on
`mixedreading/app`. §6.3's own incomplete-attribution example names it —
"(example.com/foo)".

`localBucket` is now called from both, under the counts it is excluded from so
"(not counted above)" stays true, and the test measures both screens.

This is **not** a claim about which boundary retains a given package.
`Attribution.UnresolvedLocalBoundaries` is computed over ownerless paths only
and is empty on `localboundary` while `RetainedViaLocal` is not; that mapping
is undecided and is follow-up 8.

### The split table's disjointness sentence was false

`surface` printed §7.2's "Only LOST sets are pairwise disjoint (§3.4)" in both
table shapes. That sentence is written for the `REACH/LOST/SHARED` table. On
the `REACH/LOST/RETAINED/VIA-LOCAL` table it is false: `S_X^local` is pairwise
disjoint too. `internal/reach/owners.go` builds `owners(p)` from the `R_X` sets
alone, so `p ∈ R_X ⟹ X ∈ owners(p)`, and files `p` under `viaLocal` exactly
when no module other than `X` owns it — so `p ∈ S_X^local ⟹ owners(p) = {X} ⟹
p ∉ R_Y ⟹ p ∉ S_Y^local` for every `Y ≠ X`.

The split table now reads "LOST and VIA-LOCAL sets are each pairwise disjoint
(§3.4, §4.8)". *(Since `candidate/strip-citations` both sentences print
without citations: "LOST and VIA-LOCAL sets are each pairwise disjoint." and
"Only LOST sets are pairwise disjoint.")* `TestOverlapIsStatedWhereverReachOrSharedIsShown` actively
required the false form on split screens and no longer does;
`TestDisjointnessClaimMatchesTheSets` walks both families across the matrix,
and fails if no `RETAINED` package is ever shared between two roots — which
would make the "do not sum" half vacuous.

**Correction: this paragraph said that test "measures both families … instead
of trusting the proof", and for the VIA-LOCAL family that is not true.**
Re-measured over the render matrix by a throwaway test, **scoped to the 6
multi-root `surface` screens that loop walks**: they carry **17** LOST packages
between them and **one** VIA-LOCAL package (`mixedreading/app ./cmd/app`,
`corp.example/p` under root `corp.example/a`). No target has two roots each
with a non-empty `S_X^local`, so that loop never compares two non-empty sets
and cannot fail on the shipped fixtures. **The split table's VIA-LOCAL sentence
rests on the proof above, not on a measurement.** The loop is kept as a live
guard against a future fixture that would violate it, and the comments at
`internal/report/surface.go` and on the test itself now say so in those terms.
What the arm can assert without a new fixture, and now does, is the weaker
floor that the VIA-LOCAL family is non-empty somewhere in the matrix — so it is
walking something. Building a fixture with two `S_X^local`-bearing roots was
out of scope for this repair round and is follow-up 11.

**Second correction (round 3): the replacement above was itself written without
its scope.** As first written, four records — this paragraph, follow-up 11,
`internal/report/surface.go` and the comment on
`TestDisjointnessClaimMatchesTheSets` — said the fixture matrix holds **one**
VIA-LOCAL package **in total**. One is the figure scoped to the 6 multi-root
screens; as a whole-matrix count it is wrong, because that scoping excludes
single-root `localboundary`. Re-measured at `c98835d` by a throwaway test
walking `screens(t)` over all **29** `surface` screens and their **20** direct
roots (`go test -count=1 -run … -v ./internal/report/`), and independently by
the round-3 code and semantic reviews over `renderTargets`:

| screen | roots | VIA-LOCAL |
| --- | --- | --- |
| `surface localboundary/app ./cmd/app` | 1 | `corp.example/e` |
| `surface mixedreading/app ./cmd/app` | 2 | `corp.example/p` (root `corp.example/a`) |

**The matrix holds TWO VIA-LOCAL packages, in two fixtures.** The same commit
already contradicted the "one" figure: `internal/report/render_test.go` records
"2 split tables and 12 unsplit ones", and a table splits exactly when some root
has a non-empty `S_X^local`.

**The load-bearing conclusion is unchanged and still true.** No target has two
roots *each* with a non-empty `S_X^local` — `localboundary` has one root, and
only one of `mixedreading`'s two roots carries VIA-LOCAL — so the arm never
compares two non-empty sets, and withdrawing the "measured" label was right.

**Provenance.** The wrong number entered through the round-2 repair brief, not
through the implementation: the round-2 code review stated it correctly ("6
multi-root screens … the VIA-LOCAL family has 1 in total") and the brief
paraphrased it into "measured across the matrix … 1 package in total", dropping
the scope. This is the fourth "number written as measured is wrong" defect in
this candidate and the third that arrived through a correction of that same
class. Two of the four originated in briefs. The standing rule this leaves
behind: **a count is written with the set it was taken over, or it is not
written.**

### `impact` no longer tells the user reachable things are unreachable

`notADirectRoot` built its reachability from `Owners ∪ OwnerlessPackages`,
which is the **external** projection of `Reachable(T, G)` and nothing else,
then printed "%s is not reachable from %s". Measured at `ac0a593` on
`localboundary/app`, all three printing "is not reachable from ./cmd/app":
`example.com/lb/tools`, a module `cmd/app/main.go` imports **directly**;
`example.com/lb/app`, the target's own module; and
`example.com/lb/app/cmd/app`, the matched seed package itself. On
`ownerless/app`, `example.com/ol/tools` got the same answer while `surface`
named it as the unresolved local boundary on the reachable path. §4.8 makes a
local module a legitimate `who` subject, so that was the one answer certainly
wrong.

The message now states what it established — not a direct root, not in the
external projection — names the sets it looked in, and says which kinds of
subject it did not check. It adds one thing it can measure without a second
traversal: whether `Result.Modules` carries a module of that name, and its §4.3
class.

**It was not widened.** `Reachable(T, G)` is not stored on `collect.Result` —
only its external projection is — so a message that positively asserted
reachability would need a second reachability computation or a stored `before`.
That is analysis-side (§8.3) and was left alone. `impact` on a stdlib subject
was not re-measured and is not claimed here: no fixture `main` imports a
standard-library package.

### The stdlib line says what it counts

`Counts.StandardPackages` is incremented by `internal/collect`'s `build()` over
every record the load returned, not over `Reachable(T, G)`. The line labelled it
"stdlib packages reachable", §5.1's illustrative spelling. Measured at the
repair commit on `testseeds/app ./a --tests=include`: the line prints **121**
while the standard packages of `Reachable(T, G_test)` number **70**, the other
51 being reachable only from `a.test`, a graph node that is not a seed
(ADR-0004 rule 4). On `reentry ./cmd/direct` and `matchednotreachable
./cmd/app` under `exclude` it prints **28** against **0**.

The label moved to the number, not the number to the label: the second reading
needs a stdlib projection of `Reachable(T, G)` that `collect.Result` does not
store, which is the same analysis-side change §8.3 keeps out of a reporter. It
now reads "stdlib packages loaded: N   (every standard package the load
carried, not a reachability figure; in no third-party metric, §5.1)". §5.1 asks
for a count and does not require that particular one.

*Since `candidate/strip-citations` it reads "stdlib packages loaded: N   (not
third-party surface)". The label still says "loaded".*

### `who` renders the target from `Result.Target`, and dispatches from its own case

See *The human target echo is inside D1* above for the full correction. `who`
also moved out of the `switch` default: a fourth entry added to the `commands`
map would have silently printed the `who` message, and the default now reports
an internal error instead.

### One new measured quantity, now measured by the suite

`model.TargetIdentity.DistinctExternalModules` was pinned by no test at any
non-zero value. Measured at `ac0a593`: `grep -rn "DistinctExternalModules"
internal cmd` returned six hits, none in a `_test.go`; the only assertion
touching the rendered figure was `hasFigure(out, "external modules:", 0)` on
`twotargets`. Replacing the measurement with a constant `0` left all 8 packages
`ok`. Scoping it to the whole collection instead of to `Reachable(T, G)`
survived too, and produced byte-identical output on all **29** targets of the
render matrix. (Written here as 28; re-counted, `internal/report`'s
`renderTargets` literal holds 29 entries, and it is byte-identical at
`ac0a593`, at `28b14e5` and in this tree, so 28 was never right rather than
having gone stale. `screens()` yields 29 `surface` screens and 20 `impact`
ones.)

Both mutations now fail:
`internal/reach`'s `TestImpactDistinctExternalModulesIsRestrictedToReachablePackages`
(a constructed input, since no fixture separates the two module scopes — see
the corrected note above), and `internal/report`'s
`TestExternalModuleCountIsPinnedAtANonZeroValue` on `ownerless/app`, which
renders `external packages: 2` against `external modules: 1`.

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
5. **No fixture separates `Reachable(T, G)`'s module set from
   `Result.Packages`' module set.** First recorded as equal on three targets
   (2/2, 4/4, 1/1). Re-measured, and both figures and scope were wrong in the
   direction that makes this follow-up *stronger*: `testseeds/app ./a` is 2/2
   under `--tests=include` and 1/1 only under `--tests=exclude`, and the two
   module sets are equal not on three targets but on **all 29** targets of
   `internal/report`'s render matrix — **0 separate**. So this is a property of
   the whole fixture tree, not of a chosen three.
   `DistinctExternalModules`' scope is pinned by a constructed `reach.Impact`
   input as a result. A fixture whose collection carries an external module no
   path from the seeds reaches would close it.
6. **`report.JSON` is uncalled and untested.** Measured: `grep -rn "JSON("
   --include='*_test.go' .` returns nothing, exit 1. It is kept as the shape
   step 16 starts from (*Decision B*), not as covered code, and step 16 is
   where it gets both a caller and tests.
7. **No fixture has incomplete attribution AND at least one direct root.**
   §4.8's "`surface` still runs, still ranks the roots it can attribute" is
   therefore exercised only on the empty ranking (`ownerless/app`, zero direct
   roots), and §6.2's legend caveat and §4.8's Display-rules condition are
   never separated. Reported and deliberately left open at this step; the
   fixture is the repair.
8. **Which unresolved boundary is responsible for a given `S_X^local`
   retention is undecided.** `Attribution.UnresolvedLocalBoundaries` is
   computed over ownerless paths only (`internal/reach/owners.go`) and is empty
   on `localboundary` while `RetainedViaLocal` is not, so the two cannot be
   joined today. §4.4's bucket names the unclassified modules; it does not
   claim which one retains what. Going to the owner as a question.
9. **`RETAINED` means `S_X^root` on `surface` and `S_X` on `impact`.** Each
   legend is accurate on its own screen, so neither is a false label, but one
   word carrying two quantities across two screens of one tool is a
   consistency question. Reported and going to the owner; not repaired here.
10. **`renderTargets` is not held to the testdata tree** the way
    `internal/collect`'s `impactTargets` is. A fixture missing from the list is
    simply not rendered. The trade-off is stated where the list is written and
    is accepted, not overlooked.
11. **No fixture gives one target two roots each with a non-empty
    `S_X^local`.** Measured at `c98835d` over the render matrix, with both
    scopes stated: across the **whole matrix** — 29 `surface` screens, 20
    direct roots — there are **two** VIA-LOCAL packages, `corp.example/e` on
    single-root `localboundary/app ./cmd/app` and `corp.example/p` under root
    `corp.example/a` on two-root `mixedreading/app ./cmd/app`; **scoped to the
    6 multi-root screens** the arm actually walks there is **one**, plus 17
    LOST packages. Those two fixtures are the entire VIA-LOCAL inventory, and
    whoever builds the missing fixture starts from both of them.
    `TestDisjointnessClaimMatchesTheSets`' VIA-LOCAL arm therefore never
    compares two non-empty sets, and the split table's VIA-LOCAL disjointness
    sentence rests on its proof. The fixture is the repair; a new fixture was
    out of scope for this repair round. (An earlier wording of this item gave
    the multi-root figure as a whole-matrix total; see *Second correction
    (round 3)* above.)
12. **ADR-0004 contradicts itself about the `REACH` gloss sentence.** See
    *ADR-0004's `REACH` gloss* above. Going to the owner as a question;
    `docs/decisions/` is read-only to an agent.
13. **§7.2's "Only `LOST` sets are pairwise disjoint" (`spec/depmag_spec.md:1615` at `c98835d`)
    is unqualified and false on the split table this build renders.** See
    *§7.2 is unconditional on §6.2's table* above. Going to the owner as a
    normative question; `spec/` is read-only to an agent.
14. **Durable records cite line numbers where they should cite content, and
    two have already gone stale inside this candidate.** D15 cited
    `internal/model/model.go:788` for the `json:"packages_reachable"` tag; the
    same commit that wrote the citation moved the tag to line 801. It also
    cited `internal/collect/collect.go:617-618` for an increment that has been
    at line 619 at every commit on this branch. A line number is invalidated by
    any edit above it, including one in the same commit, so a line citation in
    a record that outlives its commit is fragile by construction. Both were
    repaired in round 3 and D15's negative claim was re-anchored to content
    (`git log -L`), but the rest of the records were **not** swept — that was
    deliberately out of scope for this round. The repair is a convention:
    quote the identifying text, or name the commit the line number was measured
    at, whenever a record has to point into code.
15. **`TestReachGlossSaysWhatRuleOneMakesItMean`'s `strings.Contains(want,
    "closure")` guard is lexical in both directions and cannot decide English
    truth.** Measured by the round-3 code review at `c98835d`: a semantically
    identical gloss written with "first-party set" instead of "closure" fails
    the guard, and a false Alternative C restatement that happens to contain
    the word "closure" passes it. No string test can do better, and the
    commit's own claim for the guard is correspondingly narrow — it asserts
    only that the word carrying the distinction has not been dropped. The
    REACH figures the same test asserts on `./cmd/direct` (1) and
    `./cmd/reentry` (3) are what actually hold the two readings apart. Recorded
    as a **residual risk**, not a defect; the limit is now stated at the guard.
    **Closed by removal in `candidate/strip-citations` (`a317187`):** the owner
    deleted the guard as a test that measured nothing. The two REACH figures
    remain asserted.

## Observation: REACH on a workspace member, without an ownership configuration

Recorded in `candidate/strip-citations`; no action. A `go.work` member that
owns none of the target's matched packages is `local` until an ownership
configuration asserts it (§4.3). So it is not
first-party, it is not in `F0`, and rule 1's walk goes through it. A user who
counts such a member as their own code will read the legend's "first-party
code your target reaches on its own" as including it, and predict the wrong
number.

Measured on a scratch copy of `mixedreading` whose `corp.example/a` imports
only `example.com/mr/tools`: REACH(a) = 2 (`a`, and `corp.example/p` beyond
`tools`), where that reading predicts 1. The same screen lists
`example.com/mr/tools  [go.work]` under
`Unclassified local modules: 1     (not counted above)`, which is §4.4's
disclosure. This is the classification model
working as designed, not a legend defect.
