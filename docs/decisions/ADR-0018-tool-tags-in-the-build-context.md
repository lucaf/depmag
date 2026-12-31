# ADR-0018 — The build context records the Go command's tool tags

**Status:** Proposed
**Date:** 2026-12-28; revised 2026-12-31

Texts are read at `976df26`. *Measured* means run for this revision at that commit, on darwin/arm64, with go1.26.3,
go1.26.8 and go1.27.1 (CI's three versions) unless one is named; every measurement of the first text was repeated or
replaced. Go ran offline, in the environment DepMag gives `go list` (`Offline`, `internal/gotool/gotool.go`), with
`GOENV=off` and no `GOFLAGS` unless a case sets them. **Question:** which settings that select files through build
constraints does `effective_context` record, from what source, and how are documents without them compared?

## Context

An architecture level (`GOAMD64`, `GOARM`, …) and a Go experiment (`GOEXPERIMENT`) each set build tags, so a file
can import a package under one value and not another. §2.2 lists neither. The owner's outside review of v0.3.0 reported
it (its Appendix B.2). *Measured* on a scratch target, `depmag surface --json --goos=linux --goarch=amd64 ./cmd/app`,
go1.27.1: `GOAMD64=v1` reaches `dep`; `v3` also `dep/extra`, behind `amd64.v3`; `GOEXPERIMENT=nojsonv2` also
`dep/nojson`, behind `!goexperiment.jsonv2`. The three documents have a byte-identical `effective_context`.

The Go command's template value `{{context.ToolTags}}` is the list of tags it sets from both and matches files against
(*measured*, each point):
- It follows `GOARCH` and the toolchain's default experiments. For linux/amd64, go1.26.3 and go1.26.8 have the same
  defaults; go1.27.1 adds `jsonv2` and `sizespecializedmalloc`.
- `go env` is not equivalent. With `GOAMD64=v3` in a `GOENV` file, `go env` reports v3, files are selected as v1, and
  `ToolTags` says v1. With `GOAMD64=v9`, `go env` reports v9, and the files selected and `ToolTags` are v1's.
- `GOARM=7,softfloat` and `GOARM=7,hardfloat` give the same tags, and byte-identical documents.
- `GOFIPS140=v1.0.0` also changes the external packages, through the tag `fips140v1.0`. The Go command puts that one
  in `context.BuildTags`, among the user's own tags, and not in `ToolTags` (question 6).

## Decision

1. **What.** `effective_context` gains `tool_tags`, directly after `tags`: the list above for the build that is
   analysed, without duplicates, in ascending byte order. The full values of the settings are not recorded.
2. **Why tags and not values.** A comparison of graphs needs to know whether the same files were selected, and the
   tags decide that. A value can differ where the graph cannot (`GOARM`), or name a level not used (`GOENV`, `v9`).
3. **How.** Once a load has succeeded and its target is accepted, `go list -m -f '{{context.ToolTags}}'` runs as DepMag
   runs every `go list`: in that load's folder and environment, with its `-tags` and, in a workspace, DepMag's checksum
   overlay. So `--goarch` and the toolchain in use apply. It loads no package, so it takes no `-pgo` (ADR-0006, rule
   2). In a workspace it prints the list once for each member; DepMag requires the lists to be equal and records one.
   If it fails, or prints anything else, the run exits 2 with no result (question 5).
4. **Screen.** Every screen has the line `tool tags: a, b` in its build context, unwrapped, directly after `tags:`
   or, where there is no such line, after the context's first line. For an empty list it is `tool tags: none`
   (question 4).
5. **Version.** `schema_version` stays 1: a field is added and none changes meaning, and §8.4 already lets a
   version-1 document lack a later field. An absent `tool_tags` means not reported; `[]` means that there are none.
6. **Comparison.** S3 below. Default experiments change between releases, so refusing every difference would turn
   §2.2.2's toolchain warning into a refusal for, among others, go1.26.8 against go1.27.1 (question 2).

## How the command was chosen

*Measured* with a `go` that logs each call of DepMag, runs the real one, and after each load that succeeded runs the
candidates in the same folder and environment, with the same `-tags` and checksum overlay. The expected list is the
load's own: `go list -pgo=off -deps [-test] -f '{{context.ToolTags}}' PATTERNS`. **M** is `go list -m -f
'{{context.ToolTags}}'`; **U** is the first text's `go list -pgo=off -f '{{context.ToolTags}}' unsafe`.

| Layout or mode, on each of the three versions | M | U |
|---|---|---|
| the 82 targets of `printedTargets`, module, vendor and workspace, each test mode: 984 loads | exit 0, the load's list: one line on 624 loads, one equal line for each member on 360 | the same list |
| an overlay in `GOFLAGS` that hides `unsafe/unsafe.go`, its folder or `GOROOT/src`, on a library that does not reach `unsafe`: each test mode, vendored, with `-modfile`, and with a replaced source file or `go.mod` | exit 0, the load's list | **exit 1** |
| a workspace whose members declare go 1.21, go 1.26.3 with a `toolchain` line, and no `go` line: each test mode, and from a member's folder | exit 0, three equal lines, the load's list | the same list |
| `-modfile`; `overlayplain` with its `ov.json`; `-mod=readonly`; `-mod=vendor`; `--tags`; each `GOFLAGS` entry DepMag passes on; a requirement in no cache that the target does not reach | exit 0, the load's list | the same list |
| `toolchain go1.99.0` in `go.mod`, inherited `GOTOOLCHAIN=auto` | exit 0, the list of the toolchain in use | the same list |
| go1.26.3 and go1.26.8 switching to an installed go1.27.1 (`--allow-download`, `GOTOOLCHAIN=path`, `GOPROXY=off`) | exit 0, go1.27.1's list | the same list |
| each value under *Context* and in the table under *Fixtures* | exit 0, the load's list | the same list |

M gave the load's list after all 1,189 loads that succeeded; U failed after 60 of them. For darwin/arm64 the list is
`arm64.v8.0` and, each with the prefix `goexperiment.`, `greenteagc`, `randomizedheapbase64`, `regabiargs` and
`regabiwrappers`; for linux/amd64 `amd64.v1`, those four and `dwarf5`. go1.27.1 adds its two to both.
- *Not a case for M.* Where the target or its tests reach `unsafe`, that overlay makes the load itself fail, and DepMag
  exits 2 as today. DepMag refuses, before any load, an overlay in a workspace, `-mod=mod` and `GO111MODULE=off`.
- *Members that report different lists.* None was found. *By reading* `cmd/go/internal/list/list.go` of the three
  versions, one run has one build context, which it prints for every member. Decision 3 checks it all the same.
- *Not measured:* another host, and `missingdep`, `partialdep`, `cfgmodcache` and `newtoolchain`, which do not load
  offline.

## Specification text

**S1. §2.2**, the list. After the line `effective build tags` add:
```text
tool tags            (from the architecture level and Go experiments, §2.2.1)
```
**S2. §2.2.1**, a rule after the one ending "with a disagreeing flag as above;":
> - the tool tags are the build tags the Go command sets from the architecture level of the resolved GOARCH
>   (`GOAMD64`, `GOARM` and the others) and from `GOEXPERIMENT`, the toolchain's default experiments included. They
>   are the list the Go command reports (§9) for the build that is analysed, recorded without duplicates in
>   ascending byte order; DepMag does not derive them from the settings. The settings' values are not recorded: two
>   values that give the same tags select the same files. `GOFIPS140` also selects files, through a tag that is not
>   among these, and is not recorded;

**S3. §2.2.2**, a paragraph after the one ending "as §14.6's checker does outside the analyzer.":
> Tool tags match when the two lists are equal. Where both documents report them and the toolchains differ, a
> difference in tags beginning `goexperiment.` is reported as a second warning, which names them, since the default
> experiments can change between releases. The warning covers an experiment that was set or switched off as well,
> because the list does not tell the two apart. Every other tool tag must match. A document without `tool_tags` does
> not report them (§8.4), which is not an empty list. Where only one of two documents reports them, the two are not
> comparable, whatever their toolchains. Where neither does, they are compared on the other inputs, and nothing
> establishes that their tool tags matched.

**S4. §7.6.** Old: "including module mode, and the identity of any `-modfile` or `-overlay` in effect." New:
"including module mode, the tool tags, and the identity of any `-modfile` or `-overlay` in effect."

**S5. §8.4**, after "Their absence does not say that there are none, or that a `local` module retains anything."
add: "One whose `effective_context` has no `tool_tags` leaves the tool tags (§2.2.1) unreported, where `[]` reports
that there are none."

**S6. §9**, the commands. After the last add:
```text
go list -m -f '{{context.ToolTags}}'         # tool tags, §2.2.1
```
and, after the paragraph ending "must state what guards against the truncated graph instead.", a paragraph:
> **The tool tags.** `go list -m`, the last command above, prints the tool tags (§2.2.1) of the Go command's build
> context. It names no module and loads no package, so it takes no `-pgo`, and §9.1's rule on module queries is not
> about it. It runs once a load has succeeded and its target is accepted, in that load's folder and under its settings.
> In a workspace it prints the list once for each member, and the lists must be equal. Where it fails, or prints
> anything but one list or equal ones, the run exits 2 with no result.

**S7. §11, row `build tags`.** Old: "graph changes with tags". New: "graph changes with tags; a file selected by an
architecture level or a Go experiment changes the external packages and the recorded `tool_tags` together"

**S8. §14.6.** Old: "while a toolchain difference produces a warning." New: "while a toolchain difference produces a
warning, and a difference in Go experiments beside it a second one."

§8.4's summary of §2.2.2 stays true. §14.4's example is an observation without `tool_tags`, which S5 reads as not
reported, and stays. S1-S6 move later lines, so the change that applies them also rebases two citations in
`docs/implementation/MATRIX-READINGS.md`: `spec/depmag_spec.md:906–907`, at its line 393, and
`spec/depmag_spec.md:3129`, at its line 447. No §11 row is added, so the registry in `internal/docs` still matches.

## Accepted ADRs

One line is appended at the end of each, under the heading "Amended by ADR-0018". ADR-0005's status line also gains
`; **Amended:** <date> by ADR-0018 (the section "Amended by ADR-0018")`, and ADR-0008's, which has an "Amended", gains
`; <date> by ADR-0018 (the section "Amended by ADR-0018")`. ADR-0006 needs none: its rule 2 already says that `go list
-m` loads no package and receives no `-pgo`.
- **ADR-0005**, "Every other key of `effective_context` … must match": "Once ADR-0018 is implemented, `tool_tags` is
  compared by §2.2.2's paragraph on tool tags, and not by the rule for every other key."
- **ADR-0007** (C6), **ADR-0009** and **ADR-0010** (their notes on the recorded files) and **ADR-0016** (acceptance
  criterion 2): "Once ADR-0018 is implemented, every document carries `tool_tags` and every screen its line, and nothing
  else changes: the comparisons insert them, and no recorded file is edited."
- **ADR-0008**: the same sentence, and "S10, S12, AC3 and AC7 are excepted for this alone, and with them the
  restatements of S10 and S12: "Default documents keep their bytes (S12)", "The default screen and document do not
  change", "Default output is unchanged (S12)" and, in the exceptions for D19 and D71, "Every other default screen and
  document is as S12 states"."

## Fixtures

All of these are proposed: neither the fixture nor a case is in the tree. `tooltags`, vendored: `cmd/app` imports
`base`; behind `amd64.v3`, `level3`; behind `goexperiment.greenteagc`, `greentea`, each a third-party module; `lib`, a
library without tests, imports `base` alone. That experiment is a default on all three CI toolchains. A scratch copy
gave the package sets of the rows down to `--tags`, and the Go command the lists of every row down to the vendor and
workspace one, on each of the three (*measured*). Every case first clears `GOAMD64`, `GOARM`, `GOARM64` and
`GOEXPERIMENT`, and sets `GOENV` to `off` or to its own file. The rows with a stand-in `go` are required behaviour and
cannot be measured before the implementation.

| Case, `--goos=linux --goarch=amd64` unless stated | External packages; `tool_tags` | Catches |
|---|---|---|
| `GOAMD64=v1` against `v3` | `level3` is added; so are `amd64.v2` and `amd64.v3`, and nothing else | the defect |
| `GOEXPERIMENT` unset against `nogreenteagc` | `greentea` goes, and its tag | reading only the variable |
| *nearest:* `GOAMD64=v9`, and v3 in a `GOENV` file only | those of v1, both times | recording `go env`'s value |
| *nearest:* ambient `GOARM64=v9.0` | no change; under `--goarch=arm64` the tags change | asking for the host |
| *nearest:* `--goarch=arm`, `GOARM=7,softfloat`, `7,hardfloat`, `6` | the first two documents equal; `6` lacks `arm.7` | recording values |
| *nearest:* `--tags=amd64.v3` with `GOAMD64=v1` | `level3` is added; `amd64.v3` in `tags` only | sorting tags into the lists by their names |
| `./lib`, each test mode, under an overlay the test writes, which hides the toolchain's `unsafe/unsafe.go` | exit 0; `base`; the list the same target has without the overlay | a command that loads `unsafe` |
| *nearest:* that overlay on `./cmd/app`, which reaches `unsafe` | exit 2 from the load, as today | reading a failed load |
| a requirement in no module cache that the target does not reach, no vendor directory | exit 0; the list | `go list -m all` |
| `toolchain go1.99.0` in `go.mod`, ambient `GOTOOLCHAIN=auto` | exit 0; the list of the toolchain in use | a run outside the load's environment |
| the vendor and workspace fixtures; each test mode | the line and the field, the Go command's list in S2's order, once whatever the number of members | a layout or a load that is left out; a list repeated for each member |
| a `go` that fails that one command | exit 2, nothing on standard output | omitting the field |
| a `go` that prints two different lists for that one command | exit 2, nothing on standard output | reading the first line unchecked |
| a `go` that prints `[]` for that one command | `[]` and `tool tags: none` | a list of one empty string |
| `internal/report`, a constructed context: nil list, empty list; *nearest:* one tag | `[]` and `tool tags: none`, twice; the tag | `null`, or no line for an empty list |

`internal/scopecheck`, on edited documents:
- One toolchain: equal lists, and `[]` against `[]`, compare; any difference is refused, `[]` against a tag included.
- Two toolchains: equal lists give today's toolchain warning and no other. A `goexperiment.` difference compares with
  a second warning that names it, also where the two have the same defaults (go1.26.3, and go1.26.8 with
  `nogreenteagc`). An `amd64.` difference is refused, alone or beside one.
- Absent against `[]`, and against `["goexperiment.x"]`, under one toolchain and under two: refused, and the message
  says "not reported" and by which document. Absent from both: today's exact output.

## Reach

*Measured* by searching every file of the tree for `effective_context`, `EffectiveContext`, "build context",
`corpusownership` and `corpusreport`, and by running the existing tests of all ten packages on a scratch copy that has
the field, the line and the command, and no other change.
- **Reader.** `internal/scopecheck` is the only one in the tree outside the analyzer, and follows S3. Today it refuses
  two documents that differ in `tool_tags`, or of which one has it, as it refuses any unknown key. The corpus readers
  that the first text also named are no longer in the tree; archived documents read as before.
- **Protected captures.** `whobaseline`, `heuristiccues` and `unownedpaths` are not edited or regenerated. Each
  comparison inserts the field after `tags`, or the line after the screen's first context line, as `producer` is
  inserted. The value is the Go command's own list, in S2's order, asked by the test and not by the program, with
  `GOOS=linux`, `GOARCH=amd64` and `GOTOOLCHAIN=local` in its environment. A capture that already has the field fails
  the insertion. Check: `git diff` against the base lists no `.stdout` file; each README gains a dated section.
- **Tests that fail until they change** (*measured*, go1.27.1): the key list of
  `TestEveryListIsEmittedAndEveryFieldIsPresent` in `internal/report`; and in `cmd/depmag`, which compare captures,
  `TestWhoDefaultOutputMatchesTheBaseline`, `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline`,
  `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`, `TestDirectChildOutputReachesItsAssertion` and
  `TestScreensWithLocalOriginsAreTheBase`. Every other test passed, `TestBuiltProgramReportsItsOwnBuild` aside, which
  needs a Git checkout and fails on an unchanged scratch copy too.
- **Tests to extend.** The structs of `internal/report/document_test.go`; `internal/scopecheck`'s; entries for the new
  fixture in `TestPrintedCommandsCoverEveryFixture` and `TestEveryFixtureRootIsCoveredOrExcluded`; in `internal/docs`,
  the registration of S7's row and the reading that lists what is inserted into `12.json.stdout`. `goRunKind` already
  sorts `go list -m` apart from the package loads, so `TestEveryPackageLoadRunsWithPgoOff` needs no change.
- **Documents.** `docs/USER-MANUAL.md`: two full screens, the table of context lines, the document diagram, *A
  report describes one build*, *Comparing two results* and the note on lines that follow the machine; `README.md`,
  *Before you rely on a result*; `docs/ARCHITECTURE.md`, the load; the entry in `docs/STATUS.md`, which is then
  deleted. `docs/EXAMPLES.md` shows no build context, and earlier release notes stay.

## Alternatives rejected

- **The values `go env -json` reports**, alone or beside the tags: wrong for `GOENV` and `v9`, silent on the default
  experiments, and beside the tags a second statement of one fact, which can contradict the first.
- **`go list -pgo=off -f '{{context.ToolTags}}' unsafe`**, this record's first text, also with `-find`: exit 1 under an
  overlay that DepMag admits and that hides `unsafe`, so a target analysed today would be refused (*measured*).
- **The same with `-e`**: the right list in every case, but it loads a package nobody asked for, and §9 runs `go list`
  without `-e`.
- **The target's own patterns**, with `-f` in place of `-deps` and `-json`: the right list in every case, but a second
  load of the target, which prints the list once for each package. On `./...` of the Go distribution's `cmd` module it
  took 231 to 260 ms, against 7 ms (*measured*, medians).
- **Refusing non-default settings**, which refuses builds that people ship, and **`schema_version` 2**:
  `internal/scopecheck` refuses any version but 1, and no existing field changes.

**Consequences.** Documents of v0.3.0 and earlier are not comparable with later ones, and must be produced again.
Across toolchains, experiments that differ by someone's choice give a warning, not a refusal. A new refusal: a run whose
load succeeded and whose tool tags cannot be read exits 2, where today it gives a result; no load measured is one. Two
results that differ only in `GOFIPS140` still have one context. Every screen gains a line, of 113 to 287 characters in
the builds measured (question 4). Each load costs one more Go command, about 7 ms (*measured*, medians of 40 runs on
`edgeremoval`: 6.6, 6.8 and 6.7 ms); `--tests=only` has two loads.

## Acceptance criteria

1. The fixtures and the reader cases pass on the three CI toolchains, asserting membership and order, not counts.
2. Without the new line and field, every command over `printedTargets`, in both formats, gives the bytes that the
   base's build gives, build identification aside. The candidate compares the two builds once and reports it.
3. `Accepted` needs the owner's explicit approval, with S1-S8 and the amendments in the same change.

## Open before acceptance

Recorded at the owner's request on 2026-12-29. Each item now has its disposition. The texts above carry this record's
proposal on each point that waits on the owner; none of those is decided.

1. **The regression under an overlay that hides `unsafe/unsafe.go`.** Resolved: reproduced on the three versions, and
   Decision 3 and S6 use a command that succeeds there. *Fixtures* pins it, in the `./lib` row. What a run does if the
   command fails all the same waits on the owner: question 5.
2. **`go list -m` as the source.** Resolved: chosen by measurement, under *How the command was chosen*. Its one list for
   each workspace member is dealt with in Decision 3 and S6.
3. **A shorter screen.** Waits on the owner: question 4.
4. **S8 and the number of warnings.** Resolved: S3, S8 and the `internal/scopecheck` cases all say a second warning. If
   question 2 is answered the other way, all three change together.
5. **Warn or refuse for experiments that differ between two toolchains.** Waits on the owner: question 2.
6. **Three small points of the last review.** The message of `corpusreport` no longer applies: that package left the
   tree, and is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`. ADR-0008's status-line entry now names its section,
   and the restatements of its S10 and S12 are named, both under *Accepted ADRs*.

## Questions for the owner

Background for all six. Go can build one program in different ways: for a newer processor (`GOAMD64=v3`), or with an
experimental feature of Go switched on or off (`GOEXPERIMENT`). Either can bring in other packages. DepMag's report does
not say which was in force, so two reports can list different packages and still look as if they described one build.

1. **Should DepMag record this, as proposed above?** Every screen would gain a line, `tool tags: …`, and every JSON
   document a field. A report made with DepMag v0.3.0 or earlier could no longer be compared with a new one: it would
   have to be made again. If not, nothing changes for a user, and the fault stays.
2. **Two reports made with different Go versions, whose Go experiments differ: warn, or refuse to compare?** DepMag
   itself compares nothing; the repository's checker, `scopecheck`, does. Go changes its default experiments between
   versions: go1.27.1 has two that go1.26.8 has not, and go1.26.3 and go1.26.8 have the same (*measured*, linux/amd64).
   - *Warn* (proposed): the checker compares them, and prints a second warning that names the experiments. Someone who
     switched an experiment by hand between the two also gets only the warning. On the target under *Context*, with the
     defaults alone, go1.26.8 reaches one package that go1.27.1 does not (*measured*).
   - *Refuse*: a go1.26.8 report and a go1.27.1 report never compare as they come, where today they do, with one
     warning. They could if one run set `GOEXPERIMENT` to match the other: `nojsonv2,nosizespecializedmalloc` on
     go1.27.1 gives go1.26.8's list (*measured*). It changes S3, S8 and the checker's cases.
3. **Two old reports, neither of which says how it was built: compare in silence, or with a warning?**
   - *In silence* (proposed): as today. Two reports made with `GOAMD64=v1` and `v3` compare as "changed", with nothing
     on standard error (*measured*).
   - *With a warning*: the checker says that neither report records these tags. It would say so for every pair of
     reports from v0.3.0 or earlier, since it cannot tell which are affected. The first text held against this that an
     archived corpus tool required the old output; that tool is no longer in the tree. It changes S3.
4. **How long may the new line on the screen be?** The full list is always in the JSON document, and only that is
   compared. Lengths in characters, with the two spaces before the line (*measured*):

   | Build | Full list, go1.26.3 and go1.26.8 | Full list, go1.27.1 | Short form |
   |---|---|---|---|
   | darwin/arm64, the default; every fixture on this host | 137 | 194 | 41 |
   | linux/amd64, the default | 156 | 213 | 39 |
   | linux/amd64, `GOAMD64=v3` | 176 | 233 | 59 |
   | linux/arm, `GOARM=7,hardfloat` | 113 | 170 | 50 |
   | linux/arm64, `GOARM64=v9.0` | 230 | 287 | 113 |

   - *Full* (proposed): the screen says everything, on a line that wraps in most terminals.
   - *Short*, such as `tool tags: amd64.v1, 7 Go experiments`: the processor level in full and a count. Two builds
     with one experiment exchanged for another then read the same on the screen, and only the document tells them apart.
     It changes Decision 4 and the screens expected under *Fixtures*.
5. **If DepMag cannot learn the tags although the analysis succeeded: stop, or report without them?** No case measured
   does this: the command worked after all 1,189 loads that did.
   - *Stop* (proposed): exit 2 and no report, as for other failures of the Go command. The user loses a report they
     would get today.
   - *Report without them*: the user gets the report. By S3 it cannot be compared with one that has the tags, and two
     such reports compare in silence, or with question 3's warning, which is the fault this record is about. It changes
     Decision 3, S6 and two cases under *Fixtures*.
6. **What about `GOFIPS140`, the setting that builds with a frozen version of Go's cryptography?** It has the same
   fault: with `GOFIPS140=v1.0.0` the target under *Context* reaches one more package, the recorded context is the same,
   and the checker compares the two reports without a warning (*measured*, go1.27.1).
   - *A decision record of its own* (proposed): until then the specification says that this setting is not recorded, and
     a user has to keep track of it. Go lists its tag among the user's own `--tags`, so DepMag needs a way to tell the
     two apart; and the tag, `fips140v1.0`, says less than the names of the packages used, such as
     `crypto/internal/fips140/v1.0.0-c2097c7c/sha256` (*measured*).
   - *In this record*: one change closes both, and it waits until those two points are designed and measured.
   - *Not at all*: the sentence in S2 stays as a permanent limit.
