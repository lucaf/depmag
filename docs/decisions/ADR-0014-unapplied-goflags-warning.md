# ADR-0014 — A warning for inherited `GOFLAGS` entries DepMag drops or overrides

**Status:** Proposed
**Date:** 2026-12-21

This record proposes specification text and appended amendments to ADR-0006
and ADR-0011. It applies none of them. Every line cited is at `730d938`
(`730d9381986d1910233f97b605c540a4362877f0`).

## Decision question

DepMag drops every inherited `GOFLAGS` entry outside its handling, and
overrides `-pgo`, without saying so. Should a successful run say so, and how?

## Context

- §2.2.1 (`spec/depmag_spec.md:181–237`) records `-tags`, `-mod`, `-modfile`
  and `-overlay`, passes on non-graph-affecting entries, and refuses ten.
  Of the ten-entry rule it says "it does not refuse or record any other
  entry, graph-affecting or not". Nothing tells the user about the rest.
- In code, `GoFlags` (`internal/buildctx/buildctx.go:234`) passes on only the
  thirteen names in `preserved` (`:364`), then `-mod`, `-modfile` and
  `-overlay`; `ListArgs` (`:276`) carries the tags. Everything else admitted
  is dropped. `DEFECTS.md` D43 records the class.
- *Relayed*, an independent review of `730d938` (the owner's file, its P1)
  asked that build-context divergence be impossible to miss.

*Measured* with a binary built from `730d938`, go1.27.1 darwin/arm64, on
`internal/collect/testdata/testmodes`, target `./app`, `GOENV=off`:

- `GOFLAGS=-test go list -deps ./app` lists `corp.example/tdep`, which only a
  test file imports. Without the flag it does not.
- `GOFLAGS=-test depmag surface --json ./app` exits 0, omits
  `corp.example/tdep`, equals the document without the flag, and writes
  nothing to standard error. With `--tests=include` the package is there.
- On `./cmd/tool`, each of `-e`, `-find`, `-work`, `-toolexec=x`,
  `-debug-trace=t`, `-bogusname`, `-pgo`, `-pgo=off` and `-pgo=auto` exits 0
  with the document of an empty `GOFLAGS` and an empty standard error.

`v0.1.0` has the same code: `git diff v0.1.0 730d938 -- cmd internal go.mod`
is empty.

## Minimal counterexample or motivating case

```text
app/app.go            -> corp.example/aaa, corp.example/both
app/*_test.go         -> corp.example/tdep, corp.example/only, ...

GOFLAGS=-test go list -deps ./app      includes corp.example/tdep
GOFLAGS=-test depmag surface ./app     exit 0, without it, and says nothing
```

## Decision

The owner's direction of 2026-12-21, *relayed* in this candidate's brief, is
the starting point of items 1 to 5. It is not their acceptance.

1. **One warning.** A run that exits 0 writes one warning, on one line, to
   standard error when DepMag dropped or deliberately overrode at least one
   inherited `GOFLAGS` entry, wherever `GOFLAGS` came from. It names each flag
   once, with one dash, in the order `GOFLAGS` first sets it, never its value:
   D43's convention (`internal/buildctx/buildctx.go:297–299`). Standard output
   is unchanged, as text and under `--json`. A run that exits 0 with nothing
   to warn about writes nothing to standard error. A run that exits 2 is
   unchanged and gets no warning, whether it is refused before the load,
   fails in it, fails on its subject after it, or fails writing its result.
2. **What triggers it.** Every dropped entry, among them `-test`, `-e`,
   `-find`, `-work`, `-toolexec`, the `-debug-*` entries and any name DepMag
   does not know; and every inherited `-pgo`, `-pgo=off` included. For `-pgo`
   the warning states ADR-0006's fixed policy and does not suggest that the
   value changed the graph. What DepMag honours does not trigger it: `-tags`,
   `-mod`, `-modfile`, `-overlay` and the thirteen preserved entries, in
   whatever form they reach the Go command.
3. **`-test`.** `--tests` stays the only control of test selection. The
   warning says that `-test` was ignored and that `--tests` chooses whether
   tests are included. **Honouring `-test`, or refusing it as a conflict with
   `--tests`, is a separate decision that this record does not make.**
4. **Unchanged.** The ten refused entries and every refusal, its message and
   its order; ADR-0006's policy that every package load runs with `-pgo=off`;
   the D44, D46 and vendor-overlay refusals.
5. **Boundary.** The warning does not judge which entries change the graph.
   It reports that DepMag did not apply them, not that the result is wrong.

### Wording

Item 1's convention and items 2 and 3 fix what the warning says. The
specification would fix that content, and that the line begins
`depmag: warning:`; it would not fix the bytes. Proposed wording, for
`GOFLAGS="-e -test -pgo=off"`, one line, wrapped here:

```text
depmag: warning: GOFLAGS sets -e, -test, -pgo, which DepMag did not pass to
the Go commands that load packages; -test was ignored, and --tests chooses
whether tests are included; for -pgo, DepMag always loads packages with its
own -pgo=off
```

The `-test` and `-pgo` clauses appear only where that flag is named. The
prefix follows `depmag: ` on every diagnostic (`cmd/depmag/main.go:176`) and
`scopecheck: warning:`.

## Alternatives considered

### Keep dropping silently, and document it
What ships, stated in `README.md:83` and `docs/USER-MANUAL.md:701`. A reader
of a result is not told, which is the review's finding.

### Refuse every entry DepMag does not honour
Runs that exit 0 today would exit 2, among them ones whose entry changes no
graph, such as `-work`. DepMag would be judging entries it does not know.

### Record the entries in the document
This changes §2.2's identity list or adds a field, and a consumer would have
to decide whether two results differing in it are comparable. D43 leaves
recording to the owner. The direction keeps standard output unchanged.

### Warn only for entries known to change the graph
DepMag keeps no copy of the Go command's flag registry
(`internal/buildctx/buildctx.go:701–702`), so an unknown entry would stay
silent.

### Honour `-test`
Outside this record (item 3).

## Consequences

### Positive
- A successful run no longer hides that part of the build context was not
  applied.
- No schema, identity, exit-code or standard-output change.

### Negative / tradeoffs
- The warning is not in the document. A saved document, or a screen with
  standard error discarded, still does not show the entry.
- A caller that treats any standard error as failure sees a change on runs
  that exit 0.
- A user with a harmless dropped entry set for good, such as `-work`, sees
  the warning on every run.
- D43 stays open: the entries are reported, still neither recorded nor
  classified. Those that change no graph, such as `-work`, are still not
  "preserved" as §2.2.1 and §9.3 say (D43 files that breach).

### Compatibility / migration
Results are unchanged. Only standard error of a run that exits 0 changes.

## Specification impact

- §2.2.1: a rule added after the ten-entry rule.
- §9.4, `spec/depmag_spec.md:2730`: the definition of an error message.

### Proposed specification text

**S1. §2.2.1, a new rule after the one ending at `spec/depmag_spec.md:237`.**

> - a run that exits 0 writes one warning to standard error, one line
>   beginning `depmag: warning:`, when the inherited `GOFLAGS`, from the
>   environment, a `GOENV` file or `$GOROOT/go.env`, holds an entry DepMag
>   dropped or overrode. That is every entry, a flag DepMag does not know
>   included, except `-tags`, `-mod`, `-modfile` and `-overlay`, which are
>   applied as this section says, and `-a`, `-asmflags`, `-buildvcs`,
>   `-gccgoflags`, `-gcflags`, `-installsuffix`, `-modcacherw`, `-n`, `-p`,
>   `-pkgdir`, `-trimpath`, `-v` and `-x`, which are passed through. So
>   `-test`, `-e`, `-find`, `-work`, `-toolexec` and the `-debug-` entries
>   are among those it names, and so is an inherited `-pgo` at any value,
>   `-pgo=off` included, since §16 principle 26 overrides it. The
>   warning says `GOFLAGS` and names each such flag once, with one dash, in
>   the order `GOFLAGS` first sets it, and never its value. Where it names
>   `-test`, it says that `-test` was ignored and that `--tests` chooses
>   whether tests are included. Where it names `-pgo`, it says that DepMag
>   always loads packages with its own `-pgo=off`, and does not suggest that
>   the inherited value changed the graph. It says neither where that flag is
>   not named. It does not say which entries change
>   the graph, which DepMag does not determine. Standard output is the same
>   as without those entries, as text and under `--json`. A run that exits 0
>   with no such entry writes nothing to standard error, and a run that
>   exits 2 writes no warning;

S1 names the thirteen because §2.2.1 describes them only as the
"non-graph-affecting" entries. By that description alone `-work`, which
changes no graph and is dropped, would be passed through and S1 would require
silence for it. S1 does not settle whether `-work` should be passed through:
that is D43's filed breach.

**S2. §9.4, within `spec/depmag_spec.md:2730`, in place.**

*Current*: "an error message is what DepMag writes to standard error, which
is all a run that exits 2 prints (§9)."

*Proposed*: "an error message is what a run that exits 2 writes to standard
error, which is all it prints (§9). The warning a run that exits 0 can write
to standard error (§2.2.1) is neither a result nor an error message. It shows
no `GOFLAGS` entry's value, and so no path an entry carries as its value; a
flag's name is not treated as a path and is shown as written."

S1 inserts lines, so unpinned citations of the specification below line 237
move. *Measured* by applying S1, S2, A1 and A2 to a scratch clone:
`TestSpecificationCitationsAreTrue` (`internal/docs`) then reports 277 of them
in the five enforced records. The acceptance patch updates them.

## Existing promises this touches

### Amended

| Promise | Where | Amendment |
|---|---|---|
| An error message is what DepMag writes to standard error | `spec/depmag_spec.md:2730` | S2 |
| "it, and the override is not reported" | `docs/decisions/ADR-0006-package-loads-without-pgo.md:79`, decision 5 (`:77–81`) | A1 |
| "An *error message* is anything DepMag writes to standard error" | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:246–247`, D1; and the same sentence in N1, `:968` | A2 |

Both are appended sections, so no line of either record moves. Two header
lines would then be out of date, and could be edited in place, moving no line:
`docs/decisions/ADR-0006-package-loads-without-pgo.md:4` lists the amendments
and calls the existing one "the last section below", which A1 would make
false, and `docs/decisions/ADR-0011-machine-local-paths-in-output.md:3` lists
the records that amend it. Whether to edit them is choice 3 below.

**A1, appended to ADR-0006:**

> ## Amended by ADR-0014
>
> Decision 5 says that the override of an inherited `-pgo` "is not reported".
> That no longer holds for a run that exits 0: §2.2.1's warning names `-pgo`,
> at any value, and says that DepMag always loads packages with its own `-pgo=off`.
> The rest of the decision is unchanged: every package load passes
> `-pgo=off`, an admitted `-pgo` entry is dropped, no profile selection is
> recorded, and no document changes.

**A2, appended to ADR-0011:**

> ## Amended by ADR-0014
>
> D1 and N1 define an error message as anything DepMag writes to standard
> error. Read both as: what a run that exits 2 writes to standard error,
> which is all it prints. A run that exits 0 can also write §2.2.1's warning
> about inherited `GOFLAGS` entries there. That warning is neither a result
> nor an error message: it shows no entry's value, and a flag's name is
> shown as written. What a result and an error message may show is unchanged.

### Read and found to hold

| Promise | Where | Why it holds |
|---|---|---|
| The ten-entry rule "does not refuse or record any other entry" | `spec/depmag_spec.md:236–237` | The warning does neither |
| The effective context "is recorded in full" | `spec/depmag_spec.md:189–190` | Unchanged; a dropped entry is still unrecorded (D43, open) |
| Non-graph-affecting entries are preserved | `spec/depmag_spec.md:197`, `:2709` | Unchanged, D43's filed breach included |
| Comparability, and its toolchain warning | `spec/depmag_spec.md:288–294` | No input is added; that warning is applied by whoever holds two results |
| `0  analysis completed` | `spec/depmag_spec.md:1533` | Unchanged |
| Findings are reported in both formats | `spec/depmag_spec.md:1963` | A finding is a configuration problem (§4.6); this warning is not one |
| One document, only on exit 0 | `spec/depmag_spec.md:2322` | Unchanged |
| Principle 26 and its `-pgo` exception | `spec/depmag_spec.md:3656–3667` | It says the entry is overridden and unrecorded, not that this goes unreported |
| "No other inherited `GOFLAGS` entry is decided here" | `spec/depmag_spec.md:3666` | True of principle 26; S1 is §2.2.1's |
| §11 | `spec/depmag_spec.md:2904–3031` | No row requires an empty standard error of a run that exits 0 |
| ADR-0006's amendment: the other entries are "still dropped", their class open | `docs/decisions/ADR-0006-package-loads-without-pgo.md:231` | Unchanged |
| The baseline comparison includes standard error | `docs/decisions/ADR-0008-who-all-paths.md:1573` | Holds where the effective `GOFLAGS` holds no unapplied entry |
| Every heuristiccues invocation has "empty stderr" | `docs/decisions/ADR-0009-no-heuristic-suggestion.md:138`, `:759` | The same condition; `:763` clears `GOFLAGS`, not a persisted one |
| Exit-2 standard error names no producer; case 08 is byte-identical | `docs/decisions/ADR-0010-producer-identification.md:33`, `:1637`, `:2086` | Exit 2 is unchanged, and the warning is no result, so it carries no producer |
| Item 5: the child processes get the inherited environment "plus three groups of settings" | `docs/decisions/ADR-0010-producer-identification.md:2112–2113` | Holds if the test controls its own process's environment, which its children inherit, rather than adding a fourth group |
| Exit-0 runs "wrote nothing to standard error" | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:191`, `docs/decisions/PENDING-DECISIONS.md:1989`, `:2039` | Records of past measurements |

No sentence of the specification or an Accepted ADR states, as a rule for
every run, that a run that exits 0 writes nothing to standard error. S1 states
it for the first time, with its one exception.

### Tests that require an empty standard error of a run that exits 0

None contradicts the decision: each expects silence of a run that inherits
nothing to warn about. But a test that does not control the effective
`GOFLAGS` would fail on a machine whose environment holds an unapplied entry.
"Controls" says what each sets today: `GOFLAGS` alone leaves a persisted entry
in effect.

| Test | Assertion (`cmd/depmag/`) | Controls | With `-e` persisted, prototype |
|---|---|---|---|
| `TestWhoAnswersANonExternalSubjectEndToEnd` (`:535`) | `main_test.go:559` | neither | fails |
| `TestWhoAnswersThroughRun` | `main_test.go:206` | neither | fails |
| `TestWhoAnswersANonExternalSubjectARootPathReaches` | `main_test.go:622` | neither | fails |
| `TestWhoMixedClassNamesThroughRun` | `printed_test.go:339` | neither | fails |
| `TestWhoPackagesThroughRun` | `packages_test.go:24` | neither | fails |
| `TestWhoPackagesChangesNoDocumentAndNoOtherAnswer` | `packages_test.go:85` | neither | fails |
| `TestJSONWritesOneDocumentOnlyOnSuccess` | `json_test.go:32` | neither | fails |
| `TestWhoAllPathsCases`, `TestWhoAllPathsKeepsTheFlagOffValues`, `TestWhoAllPathsLayoutIsTheSpecsExample`, `TestWhoAllPathsWithPackages`, `TestWhoAllPathsOwnerlessAndNotExternal` | `allpaths_test.go:187`, in `runOK` | neither | fail |
| `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` | the same | `GOFLAGS` (`allpaths_test.go:481`) | fails |
| `TestImpactRedirectKeepsItsOtherBranches`, its direct-root case | `impactredirect_test.go:261` | neither | fails |
| `TestImpactRedirectsAReachableNonExternalModule` | `impactredirect_test.go:180`, through `runOK` | neither | fails |
| `TestAPackageWithinItsModuleOutsideTheRootIsLabelled` | `outsidemodule_test.go:117` | `GOFLAGS` (`:33`) | fails |
| `TestWhoDefaultOutputMatchesTheBaseline` (whobaseline) | `whobaseline_test.go:111` | `GOFLAGS` (`:99`) | fails |
| `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` | `heuristiccues_test.go:136`, `:360` | `GOFLAGS` (`:247`) | fails |
| `TestDirectChildOutputReachesItsAssertion` | `heuristiccues_test.go:228`, `:232` | `GOFLAGS` (`:247`) | fails |
| `TestBuiltProgramReportsItsOwnBuild` | `producerbuild_test.go:213` | `GOFLAGS`, through `heuristicCuesEnviron` | fails, once the prototype is committed: it builds a clone of the committed HEAD (*relayed*) |
| `TestReplacedBuildReportsNoProducerVersion` | `producerbuild_test.go:285` | `GOFLAGS`, the same way | fails (*relayed*) |
| `TestOutsideTargetsAndTypedPathsFixture`, `run05` | `outsidetarget_test.go:174`: equal standard error of a run with an empty `GOFLAGS` and one with `-tags`, which hides a persisted entry | `GOFLAGS` (`:60`); keeps the user's `GOENV` on purpose (`:58`) | fails |
| the `...`-pattern tests that use `drFirstParty`, `drExternal`, `drLabels`, `drMatched` or `drExitsZero`, or assert it themselves | `dotscache_test.go:73`, `:157`, `:542`; `dotscarried_test.go:303`; `dotsroute_test.go:253`, `:274`; `dotsstops_test.go:145`, `:475` | both, in `routeEnv` (`dotsstops_test.go:58`) | pass |

*Measured* with the scratch prototype described below, a `GOENV` file holding
`GOFLAGS=-e`, and the process `GOFLAGS` unset; the two rows marked *relayed*
are the semantic review's measurements. Every failing test passes at
`730d938` in the same environment, so the warning is the cause. The
implementation gives each of them the environment control below; no expected
output changes. *Relayed* from the two reviews: the package's other tests pass
there, except `TestEveryPrintedCommandRunsAsPromised`, which was not run in
full; by reading, it does not require an empty standard error.
`cmd/depmag/testdata/heuristiccues/README.md:6–7` states the heuristiccues
requirement in prose and stays true under that control.

### Other documents

`README.md:83`, `docs/USER-MANUAL.md:14`, `:144` and `:701`, and
`docs/ARCHITECTURE.md:83`, `:110` and `:164` say or imply that the drop is
silent, or that standard error is used on exit 2 only. They change with the
implementation. `docs/RELEASE-NOTES-v0.1.0.md:91` describes `v0.1.0` and
stays true of it. `DEFECTS.md` D43 gains a note and stays open.

## Required fixtures

Existing fixtures suffice; no golden file changes. The cases run through
`run()` in `cmd/depmag`.

**Environment control.** Each case sets `GOFLAGS`, `GOENV`, `GOWORK`, `GOOS`,
`GOARCH` and `CGO_ENABLED`, then asserts that `go env GOFLAGS` prints exactly
the value it intends, and fails as a broken precondition otherwise. Clearing
`GOFLAGS` is not enough: *measured*, with a `GOENV` file holding `GOFLAGS=-e`,
both an unset and an empty process `GOFLAGS` give `-e`. `GOENV=off` excludes
that file but not `$GOROOT/go.env`, which the precondition covers.

"The warning" below means that standard error is exactly one line, beginning
`depmag: warning:`, whose list of names equals the expected list, in order.
Checking the whole stream is what makes "once" and "nothing else" testable.

"A clause" is the `-test` or the `-pgo` sentence of S1.

Unless a row says otherwise, a case runs on testmodes with target `./app`.

| Case | Setup | Expected | At `730d938` |
|---|---|---|---|
| W1 | `GOFLAGS=-test`; `surface`, `impact` of `corp.example/aaa` and `who --module` of it, each as text and `--json`, each with `--tests` omitted, `exclude`, `include` and `only`; and `--test` and `-test=false` for `surface` | exit 0; one warning, naming `-test`, with its clause and not `-pgo`'s, also under `only`, which loads twice; standard output byte-identical to the same run with an empty `GOFLAGS`, and one valid document under `--json`; in the `surface` document `corp.example/tdep` is absent when `--tests` is omitted or `exclude`, present under `include` and `only` | fails: no warning |
| W2 | twotargets, `surface ./cmd/alpha`; each alone: empty, `-tags=x`, `--tags=x`, `-tags=`, `-mod=readonly`, `--mod=readonly`, `-mod=`, an absolute `-modfile`, an absolute `-overlay`, each of the thirteen, `--trimpath` | exit 0, standard error empty | passes |
| W3 | pgotestre with a `default.pgo`, target `./cmd/...`, `surface --json --tests=include`; `-pgo=auto`, `-pgo=off`, `-pgo`, `--pgo=<file>` | exit 0; the warning names `-pgo`, with its clause and not `-test`'s, and prints no value but the clause's own `-pgo=off`; the document equals that of the copy without a profile and with an empty `GOFLAGS`, so the load ran with `-pgo=off` | fails: no warning |
| W4 | `surface --json --tests=only`; `-toolexec=zqva --work -trimpath -e=true -pgo=off -test -tags=zqvb -debug-trace=zqvc -find -nosuch=zqvd --e -test=false -coverprofile=zqve` | exit 0; one warning, naming exactly `-toolexec, -work, -e, -pgo, -test, -debug-trace, -find, -nosuch, -coverprofile`, with both clauses; no `zqv` and no `=true` | fails: no warning |
| W5 | `-test -race` against `-race`, and `-test '-x'` against `'-x'`, for `surface`; `-test` against empty for an unmatched target, for an unreachable `impact` and `who` subject, and for a `--json` run whose standard output refuses the write | exit 2, nothing on standard output, standard error byte-identical to the run without the dropped entry | passes |
| W6 | `surface --json`; process `GOFLAGS` empty and a temporary `GOENV` file with `GOFLAGS=-test -trimpath`; the same file with `-trimpath` alone; and a process `-trimpath` over a file with `-test` | the warning names `-test`; silence; silence | first arm fails, the others pass |
| W7 | `surface --json`; each alone: `-e`, `-find`, `-work`, `-toolexec=zqv`, `-debug-trace=zqv`, `-nosuch=zqv` | exit 0; the warning names exactly that flag, with neither clause and no `zqv`; the document of an empty `GOFLAGS` | fails: no warning |

W5's subject and write arms matter because they fail after the analysis
completes. Its write arm uses `--json` only: *measured* at `730d938`, a text
screen whose standard output refuses the write exits 0, which this record
does not change. W2 is W1's nearest negative, and W6's third arm W6's own.
That the `-pgo` clause does not suggest a changed graph is left to reading the
approved wording; no substring test can settle it.

**Evidence.** *Measured* by the author on 2026-12-21, go1.27.1 darwin/arm64,
in scratch clones of `730d938`; neither the prototype nor the tests are part
of this candidate. The seven cases written as Go tests: at `730d938` W1, W3,
W4, W6 and W7 fail, and W2 and W5 pass; with a prototype of the Decision all
seven pass. Each wrong implementation below was built from the prototype and
fails the cases named:

| Wrong implementation | Fails |
|---|---|
| also warns on exit 2 | W5 |
| warns before `surface` is rendered | W5, write arm |
| prints the entry as typed, value included | W1, W3, W4, W7 |
| names only `-test` and `-pgo` | W4, W7 |
| warns only when `-test` or `-pgo` is present | W7 |
| always prints both clauses | W1, W3, W7 |
| drops the clauses when several flags are named | W4 |
| stays silent for `-pgo=off` | W3, W4 |
| treats `-modfile` as dropped | W2 |
| knows the four applied entries by one dash only | W2 |
| reads the process `GOFLAGS`, not the effective one | W6 |
| sorts the names | W4 |
| warns on standard output | W1, W3, W4, W6, W7 |
| warns once per load | W1, W4 |
| honours `-test` | W1, W5 |
| refuses a typed `--tests=exclude` beside `-test` | W1 |

W3 rests on `TestEveryPackageLoadRunsWithPgoOff` (`internal/collect`) for the
arguments of each load, which this change must leave passing. That test has no
inherited `-pgo=off` setting (`internal/collect/pgovariant_test.go:826–833`);
the implementation adds one.

## Implementation notes

- Compute the names once, from the effective `GOFLAGS` that `Resolve`
  validated, and carry them on the result outside its document fields.
- Write the warning in `cmd/depmag` only after the renderer has succeeded:
  whether the run exits 0 is not known before.
- Classify by the same name sets that `GoFlags` uses, so the warning and what
  is passed on cannot drift apart.
- A few entries make the first `go env -json` itself fail, `-C=/tmp` and `-u`
  among them, and `-changed` makes it print too little, so that DepMag reports
  "not inside a Go module or workspace" (*measured*). Those runs exit 2 today
  and stay as they are.

## Choices this record leaves to the owner

1. **A §11 row.** The direction names §2.2.1 and §9.4 only. A row would make
   the warning part of the fixture matrix, and needs a registration in
   `internal/docs/matrix_test.go` or a raised `gapBudget`. None is proposed.
2. **The wording**, and the one line and `depmag: warning:` prefix that S1
   fixes.
3. **The header lines** of ADR-0006 (`:4`) and ADR-0011 (`:3`). The direction
   says amendments are appended sections. Left alone, ADR-0006's "the last
   section below" points at A1.
4. **A flag name that spells a path.** The convention prints a flag's name, and
   an unknown name can spell anything: *measured*, `GOFLAGS=-/abs/dir=1` is
   admitted and dropped, so the warning would show `-/abs/dir`. S2 permits
   it. `GOVERNANCE.md:165` says "no machine-local path or secret enters output
   or committed configuration". This record follows the convention as directed
   and does not decide an exception.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`: S1 and S2, A1 and A2, and the index
row's status, in one change. The implementation and W1 to W7 follow it.
