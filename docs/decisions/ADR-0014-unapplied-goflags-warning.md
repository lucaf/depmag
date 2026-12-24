# ADR-0014 — A warning for inherited `GOFLAGS` entries DepMag drops or overrides

**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text; **Amended:** 2026-12-24 by ADR-0015 (the section "Amended by ADR-0015")
**Date:** 2026-12-21

This record proposes specification text and appended amendments to ADR-0006
and ADR-0011. It applies none of them. Every line cited is at `730d938`
(`730d9381986d1910233f97b605c540a4362877f0`).

*Note added on acceptance, 2026-12-22.* The owner accepted this record as
proposed at `31546cd3e469b87b71357be7c36ed4c16cb517df`. The commit that sets
this status applies S1, S2, A1, A2, H1 and H2 and updates the specification
citations S1 moves in the enforced records. The paragraph above, and "would"
below, describe the record as proposed. The warning and W1 to W8 are not in
that commit: they are the implementation candidate's.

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
the starting point of items 1 to 5. Item 6, and the choices recorded at the
end, are their later decisions on this draft, *relayed* the same way. Neither
is their acceptance.

1. **One warning.** A run that exits 0 writes one warning, on one line, to
   standard error when DepMag dropped or deliberately overrode at least one
   inherited `GOFLAGS` entry, wherever `GOFLAGS` came from. It names each flag
   once, with one dash, in the order `GOFLAGS` first sets it, never its value:
   D43's convention (`internal/buildctx/buildctx.go:297–299`), except a name
   item 6 withholds. Standard output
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
   whatever form they reach the Go command: an absolute `-modfile` or
   `-overlay` path may be rewritten (`internal/buildctx/buildctx.go:250–257`).
3. **`-test`.** `--tests` stays the only control of test selection. The
   warning says that `-test` was ignored and that `--tests` chooses whether
   tests are included. **Honouring `-test`, or refusing it as a conflict with
   `--tests`, is a separate decision that this record does not make.**
4. **Unchanged.** The ten refused entries and every refusal, its message and
   its order; ADR-0006's policy that every package load runs with `-pgo=off`;
   the D44, D46 and vendor-overlay refusals.
5. **Boundary.** The warning does not judge which entries change the graph.
   It reports that DepMag did not apply them, not that the result is wrong.
   It reports what the program drops today and makes none of those drops
   policy: `spec/depmag_spec.md:197` is unchanged, and D43's breach of it
   stays filed and open.
6. **Withheld names.** An unknown flag's name can spell anything, a path
   included. A name is what follows the one or two leading dashes, up to any
   `=`. One that matches `[A-Za-z0-9][A-Za-z0-9_-]*` whole is printed. Each
   distinct name that does not is not printed; where there is at least one, the
   same warning says how many were withheld, and otherwise it gives no count.
   A withheld name triggers the warning like any other, also
   where it is the only unapplied entry.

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

The `-test` and `-pgo` clauses appear only where that flag is named. Withheld
names are counted at the end: for `GOFLAGS="-e -/abs/dir=1"`,

```text
depmag: warning: GOFLAGS sets -e, which DepMag did not pass to the Go
commands that load packages; 1 flag name withheld
```

For two it reads `2 flag names withheld`. Where every name is withheld, the
line begins `depmag: warning: GOFLAGS sets flags which DepMag did not pass`.
The prefix follows `depmag: ` on every diagnostic (`cmd/depmag/main.go:176`) and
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

### Print every name as written
`GOFLAGS=-/abs/dir=1` exits 0 (*measured*), so a successful run would print
`-/abs/dir`, against `GOVERNANCE.md:165`: "no machine-local path or secret
enters output or committed configuration". `internal/buildctx/buildctx.go:358–359`
records the owner's reading of 2026-10-07 that this excepts "a filed or ruled
path". Item 6 needs no such exception for a path.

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
  "preserved" as §2.2.1 and §9.3 say (D43 files that breach; it drops
  `-work` on the owner's ruling of 2026-10-07, because of §9.3's "Analysis
  never modifies the repository").
- Item 6 tests spelling, not meaning. A name inside the pattern is printed
  even if a user put something private in it, and a withheld name must be
  looked up in `go env GOFLAGS`.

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
>   dropped or overrode. The warning reports what the program does with an
>   entry; it does not decide which entries are to be passed through, which
>   the rule on non-graph-affecting entries above still does. As the program
>   stands, it applies `-tags`, `-mod`, `-modfile` and `-overlay` as this
>   section says, passes through `-a`, `-asmflags`, `-buildvcs`,
>   `-gccgoflags`, `-gcflags`, `-installsuffix`, `-modcacherw`, `-n`, `-p`,
>   `-pkgdir`, `-trimpath`, `-v` and `-x`, and drops every other entry this
>   section does not refuse, among them `-test`, `-e`, `-find`, `-work`,
>   `-toolexec`, the `-debug-` entries and any flag it does not know. It drops
>   some that change no graph, `-work` among them, against that rule. An
>   inherited `-pgo` is overridden at any value, `-pgo=off` included (§16
>   principle 26). The warning says `GOFLAGS` and names each dropped or
>   overridden flag once, with one dash, in the order `GOFLAGS` first sets
>   it, and never its value. A flag's name, without its one or two leading
>   dashes, is printed only if it is one ASCII letter or digit followed by
>   none or more ASCII letters, digits, `_` or `-`; the warning does not
>   print any other. Where it withholds at least one name, and only there, it
>   says how many distinct names it withheld; it is written also where it
>   withholds every name. Where it names `-test`, it says that
>   `-test` was ignored and that `--tests` chooses whether tests are
>   included. Where it names `-pgo`, it says that DepMag always loads
>   packages with its own `-pgo=off`, and does not suggest that the inherited
>   value changed the graph. It says neither where that flag is not named. It
>   does not say which entries change the graph, which DepMag does not
>   determine. Standard output is the same as without those entries, as text
>   and under `--json`. A run that exits 0 with no such entry writes nothing
>   to standard error, and a run that exits 2 writes no warning;

The two lists are facts about the program at `730d938`, not policy. A change
to what it passes through changes them, not the rule. S1 leaves the rule at
`spec/depmag_spec.md:197` as it is, and D43's breach of it filed and open.

**S2. §9.4, within `spec/depmag_spec.md:2730`, in place.**

*Current*: "an error message is what DepMag writes to standard error, which
is all a run that exits 2 prints (§9)."

*Proposed*: "an error message is what a run that exits 2 writes to standard
error, which is all it prints (§9). The warning a run that exits 0 can write
to standard error (§2.2.1) is neither a result nor an error message. It shows
no `GOFLAGS` entry's value, and withholds a flag's name that §2.2.1 does not
let it print, so it shows no path spelled with a separator."

S1 inserts lines, so unpinned citations of the specification below line 237
move. *Measured* by applying S1, S2, A1, A2, H1 and H2 to a scratch clone:
`TestSpecificationCitationsAreTrue` (`internal/docs`) then reports 283
problems, on 281 distinct citations, in the five enforced records. The acceptance patch updates them.

## Existing promises this touches

### Amended

| Promise | Where | Amendment |
|---|---|---|
| An error message is what DepMag writes to standard error | `spec/depmag_spec.md:2730` | S2 |
| "it, and the override is not reported" | `docs/decisions/ADR-0006-package-loads-without-pgo.md:79`, decision 5 (`:77–81`) | A1 |
| "An *error message* is anything DepMag writes to standard error" | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:246–247`, D1; and the same sentence in N1, `:968` | A2 |

Both are appended sections, so no line of either record moves. Each record's
existing header line changes in place at acceptance, which moves no line
either; `<date>` is the day of acceptance.

**H1, `docs/decisions/ADR-0006-package-loads-without-pgo.md:4`.** The
existing amendment is named by its title, since A1 follows it.

*Current*:

> `**Date:** 2026-10-28; **Amended:** 2026-12-20 — ten of D43's other entries are refused (the owner's rulings on DEFECTS.md D43; the last section below)`

*Proposed*:

> `**Date:** 2026-10-28; **Amended:** 2026-12-20 — ten of D43's other entries are refused (the owner's rulings on DEFECTS.md D43; the section "Amendment — ten of D43's other entries are refused"); **Amended:** <date> — a run that exits 0 reports the override (ADR-0014; the section "Amended by ADR-0014")`

**H2, `docs/decisions/ADR-0011-machine-local-paths-in-output.md:3`.**

*Current*:

> `**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text; amended by ADR-0012 and, on 2026-12-18, by ADR-0013`

*Proposed*:

> `**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text; amended by ADR-0012 and, on 2026-12-18, by ADR-0013; **Amended:** <date> by ADR-0014 (the section "Amended by ADR-0014")`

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
> nor an error message: it shows no entry's value, and it withholds a flag's
> name that §2.2.1 does not let it print. What a result and an error message may show is unchanged.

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
| The fixture keeps "`GOCACHE` and `GOENV`" at "their values" | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:1110–1111` | Holds: `run05` leaves `GOENV` alone and isolates a persisted setting through `GOFLAGS`, below |
| Run 5: under `GOFLAGS=-tags=T/out/side`, "output byte-identical to the same run with `--tags`" | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:1187–1188` | Holds. Once the typed arm is changed as below, both arms set a non-empty process `GOFLAGS`, so no persisted setting reaches either and neither prints the warning (*measured* below) |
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
| `TestOutsideTargetsAndTypedPathsFixture`, `run05` | `outsidetarget_test.go:174`: equal standard error of a run with an empty `GOFLAGS` and one with `-tags`, which hides a persisted entry | `GOFLAGS` (`:60`); keeps the user's `GOENV` (`:58`), as ADR-0011 requires | fails |
| the `...`-pattern tests that use `drFirstParty`, `drExternal`, `drLabels`, `drMatched` or `drExitsZero`, or assert it themselves | `dotscache_test.go:73`, `:157`, `:542`; `dotscarried_test.go:303`; `dotsroute_test.go:253`, `:274`; `dotsstops_test.go:145`, `:475` | both, in `routeEnv` (`dotsstops_test.go:58`) | pass |

*Measured* with the scratch prototype described below, a `GOENV` file holding
`GOFLAGS=-e`, and the process `GOFLAGS` unset; the two rows marked *relayed*
are the semantic review's measurements. Every failing test passes at
`730d938` in the same environment, so the warning is the cause. The
implementation gives each of them the environment control below, except
`run05`; no expected output changes. *Relayed* from the two reviews: the package's other tests pass
there, except `TestEveryPrintedCommandRunsAsPromised`, which was not run in
full; by reading, it does not require an empty standard error.
`cmd/depmag/testdata/heuristiccues/README.md:6–7` states the heuristiccues
requirement in prose and stays true under that control.

**`run05` keeps `GOENV` at its value**, by the owner's decision. Its arm that
types `--tags` sets the process `GOFLAGS=-tags=` in place of an empty one. That
is non-empty, so it hides a persisted setting, and it is honoured, so W2
expects silence for it. No precedence rule is involved
(`spec/depmag_spec.md:191–194`): an empty `-tags=` sets nothing, and the
conflict check needs both sides non-empty
(`internal/buildctx/buildctx.go:543`). *Measured*
with `-e` persisted: the whole fixture passes with that arm changed, at
`730d938` and with the prototype, and no run of either arm prints the
warning; unchanged, `run05` fails with the prototype only.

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
`depmag: warning:`, that says `GOFLAGS`, and whose list of names equals the
expected list, in order; and that it mentions withheld names only where a row
gives their number.
Checking the whole stream is what makes "once" and "nothing else" testable.

"A clause" is the `-test` or the `-pgo` sentence of S1.

Unless a row says otherwise, a case runs on testmodes with target `./app`.

| Case | Setup | Expected | At `730d938` |
|---|---|---|---|
| W1 | `GOFLAGS=-test`; `surface`, `impact` of `corp.example/aaa` and `who --module` of it, each as text and `--json`, each with `--tests` omitted, `exclude`, `include` and `only`; and, with `--tests` omitted only, `--test` and `-test=false` for `surface` in both formats | exit 0; one warning, naming `-test`, with its clause and not `-pgo`'s, also under `only`, which loads twice; standard output byte-identical to the same run with an empty `GOFLAGS`, and one valid document under `--json`; in the `surface` document `corp.example/tdep` is absent when `--tests` is omitted or `exclude`, present under `include` and `only` | fails: no warning |
| W2 | twotargets, `surface ./cmd/alpha`; each alone: empty, `-tags=x`, `--tags=x`, `-tags=`, `-mod=readonly`, `--mod=readonly`, `-mod=`, `-modfile=`, `-overlay=`, an absolute `-modfile` and `-overlay`, each also with two dashes, each of the thirteen, `--trimpath` | exit 0, standard error empty | passes |
| W3 | pgotestre with a `default.pgo`, target `./cmd/...`, `surface --json --tests=include`; `-pgo=auto`, `-pgo=off`, `-pgo`, `--pgo=<file>` | exit 0; the warning names `-pgo`, with its clause and not `-test`'s, and prints no value but the clause's own `-pgo=off`; the document equals that of the copy without a profile and with an empty `GOFLAGS`, so the load ran with `-pgo=off` | fails: no warning |
| W4 | `surface --json --tests=only`; `-toolexec=zqva<NBSP>-zqvsecret<TAB>--work<TAB>-trimpath -e=true -pgo=off -test -tags=zqvb -debug-trace=zqvc -find -nosuch=zqvd --e -test=false -coverprofile=zqve`, where `<TAB>` is a tab, which separates entries, and `<NBSP>` a no-break space, which does not | exit 0; one warning, naming exactly `-toolexec, -work, -e, -pgo, -test, -debug-trace, -find, -nosuch, -coverprofile`, with both clauses; no `zqv` and no `=true` | fails: no warning |
| W5 | `-test -race` against `-race`, and `-test '-x'` against `'-x'`, for `surface`; `-test` against empty for an unmatched target, for an unreachable `impact` and `who` subject, and for a `surface --json`, an `impact --json` and a `who --json` run whose standard output refuses the write | exit 2, nothing on standard output, standard error byte-identical to the run without the dropped entry | passes |
| W6 | `surface --json`; process `GOFLAGS` empty and a temporary `GOENV` file with `GOFLAGS=-test -trimpath`; the same file with `-trimpath` alone; and a process `-trimpath` over a file with `-test` | the warning names `-test`, with its clause; silence; silence | first arm fails, the others pass |
| W7 | `surface --json`; each alone: `-e`, `-find`, `-work`, `-toolexec=zqv`, `-debug-trace=zqv`, `-nosuch=zqv-test-pgo`, `-testx`, `-pgox` | exit 0; the warning names exactly that flag, with neither clause and no `zqv`; the document of an empty `GOFLAGS` | fails: no warning |
| W8 | `surface --json`; (a) each alone: `-/zqv/dir=1`, `-_zqv`, `-zqvé`, `-zqv٣` (a non-ASCII digit); (b) `-e -/zqv/a=1 --/zqv/a=2 -zqv.b -trimpath -zqv:c -test`; (c) `-Ab-c_9- --9x`; (d) `-e -/zqv/dir=1`; (e) `-/zqv/a -/zqv/b` | exit 0 and the document of an empty `GOFLAGS`; one warning, no `zqv` in it; (a) names no flag, `1 flag name withheld`, neither clause; (b) names exactly `-e, -test`, with `-test`'s clause, `3 flag names withheld`; (c) names exactly `-Ab-c_9-, -9x`, nothing withheld; (d) names exactly `-e`, `1 flag name withheld`, neither clause; (e) names no flag, `2 flag names withheld`, neither clause | fails: no warning |

W5's subject and write arms matter because they fail after the analysis
completes. Its write arm uses `--json` only: *measured* at `730d938`, a text
screen whose standard output refuses the write exits 0, which this record
does not change. W2 is W1's nearest negative, and W6's third arm W6's own.
That the `-pgo` clause does not suggest a changed graph is left to reading the
approved wording; no substring test can settle it.

**Evidence.** *Measured* by the author on 2026-12-21 and 2026-12-22, go1.27.1 darwin/arm64,
in scratch clones of `730d938`; neither the prototype nor the tests are part
of this candidate. The eight cases written as Go tests: at `730d938` W1, W3,
W4, W6, W7 and W8 fail, and W2 and W5 pass; with a prototype of the Decision
all eight pass. Each wrong implementation below was built from the prototype and
fails the cases named:

| Wrong implementation | Fails |
|---|---|
| also warns on exit 2 | W5 |
| warns for `surface` even when writing its result fails | W5, write arm |
| prints the entry as typed, value included | W1, W3, W4, W7, W8 |
| names only `-test` and `-pgo` | W4, W7, W8 |
| warns only when `-test` or `-pgo` is present | W7, W8 |
| always prints both clauses | W1, W3, W7, W8 |
| drops the clauses when several flags are named | W4, W8 |
| stays silent for `-pgo=off` | W3, W4 |
| treats `-modfile` as dropped | W2 |
| knows the four applied entries by one dash only | W2 |
| knows `-modfile` and `-overlay` by one dash only | W2 |
| splits `GOFLAGS` at any Unicode space | W4 |
| splits `GOFLAGS` at a space only | W4 |
| reads the process `GOFLAGS`, not the effective one | W6 |
| sorts the names | W4, W8 |
| warns on standard output | W1, W3, W4, W6, W7, W8 |
| warns once per load | W1, W4 |
| honours `-test` | W1, W5, W8 |
| refuses a typed `--tests=exclude` beside `-test` | W1 |
| prints a name outside the pattern | W8 |
| withholds only a name that holds `/` | W8 |
| admits any Unicode letter | W8 |
| admits `_` or `-` as the first character | W8 |
| admits only lower-case letters and `-` | W8 |
| stays silent when every name is withheld | W8 |
| withholds a single name without saying so | W8 |
| counts a withheld name once per entry | W8 |
| writes the withheld count as a second line | W8 |
| omits the count of one withheld name beside a printed one | W8 |
| admits any Unicode digit | W8 |
| warns for an empty `-modfile=` or `-overlay=` | W2 |
| chooses a clause by searching the text of `GOFLAGS` | W7 |
| warns for `impact` when only writing its result fails | W5, write arm |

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
  among them (*measured*). Those runs exit 2 today and stay as they are.

## Choices the owner has made on this draft

*Relayed*, 2026-12-21 and 2026-12-22; none is acceptance of this record.

1. **No §11 row.** The warning is not part of the fixture matrix.
2. **The wording** proposed above, with its `depmag: warning:` prefix.
3. **Withheld names**: item 6, and the words "1 flag name withheld".
4. **The header lines** of ADR-0006 and ADR-0011: H1 and H2.
5. **What S1 states**: the passed-through flags and the drops as facts about
   the program, `spec/depmag_spec.md:197` unchanged, D43's breach open.
6. **`run05`** keeps `GOENV` at its value and uses `GOFLAGS=-tags=`.
7. **The other two wordings**: "2 flag names withheld", and, where every name
   is withheld, "GOFLAGS sets flags which DepMag did not pass".

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`: S1 and S2, A1 and A2, H1 and H2, and
the index row's status, in one change. The implementation and W1 to W8
follow it.

## Amended by ADR-0015

Decision 1's warning is best-effort: where standard error does not take it,
whole or in part, a run whose result was written in full still exits 0. A
text screen that standard output does not take in full now exits 2, as a
document already did, so W5's write arm holds as text too. The rest of the
decision is unchanged, that a run that exits 2 writes no warning among it.
