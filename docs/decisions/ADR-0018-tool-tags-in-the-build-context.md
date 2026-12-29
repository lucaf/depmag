# ADR-0018 — The build context records the Go command's tool tags

**Status:** Proposed
**Date:** 2026-12-28

Texts are read at `c94d562`. *Measured* means run on a build of that commit, on darwin/arm64, with go1.27.1 unless
another version is named. **Question:** which settings that select files through build constraints does
`effective_context` record, from what source, and how are documents without them compared?

## Context

An architecture level (`GOAMD64`, `GOARM`, …) and a Go experiment (`GOEXPERIMENT`) each set build tags, so a file
can import a package under one value and not another. §2.2 lists neither. *Measured* on one target under
`--goarch=amd64`, after the owner's outside review of v0.3.0 (its Appendix B.2): `GOAMD64=v1` reaches `dep`; `v3`
also `dep/extra`, behind `amd64.v3`; `GOEXPERIMENT=nojsonv2` also `dep/nojson`, behind `!goexperiment.jsonv2`. The
three documents have a byte-identical `effective_context`.

`go list -f '{{context.ToolTags}}'` prints the tags the Go command sets from both and matches files against:
- It follows `GOARCH` and the toolchain's default experiments. For linux/amd64, go1.26.3 and go1.26.8 have the same
  defaults; go1.27.1 adds `jsonv2` and `sizespecializedmalloc` (*measured*, as are the points below).
- `go env` is not equivalent. With `GOAMD64=v3` in a `GOENV` file, go1.26.3 and go1.27.1 report v3 in `go env` and
  select files as v1, and `ToolTags` says v1. With `GOAMD64=v9`, the files selected and `ToolTags` are v1's.
- `GOARM=7,softfloat` and `GOARM=7,hardfloat` give the same tags, and byte-identical documents.
- `GOFIPS140=v1.0.0` also changes the external packages, through the tag `fips140v1.0`. The Go command puts that one
  in `context.BuildTags`, among the user's own tags, and not in `ToolTags` (question 2).

## Decision

1. **What.** `effective_context` gains `tool_tags`, directly after `tags`: the list above for the build that is
   analysed, without duplicates, in ascending byte order. The full values of the settings are not recorded.
2. **Why tags and not values.** A comparison of graphs needs to know whether the same files were selected, and the
   tags decide that. A value can differ where the graph cannot (`GOARM`), or name a level not used (`GOENV`, `v9`).
3. **How.** Once a load has succeeded and its target is accepted, one more `go list` runs in that load's folder and
   environment, with its command line except that `-f` and `unsafe` replace `-deps`, `-test`, `-json` and the
   patterns. So `--goarch`, the toolchain in use and `-pgo=off` apply. If it fails, the run exits 2 with no result.
4. **Screen.** Every screen has the line `tool tags: a, b` in its build context, unwrapped, directly after `tags:`
   or, where there is no such line, after the context's first line. For an empty list it is `tool tags: none`.
5. **Version.** `schema_version` stays 1: a field is added and none changes meaning, and §8.4 already lets a
   version-1 document lack a later field. An absent `tool_tags` means not reported; `[]` means that there are none.
6. **Comparison.** S3 below. Default experiments change between releases, so refusing every difference would turn
   §2.2.2's toolchain warning into a refusal for, among others, go1.26.8 against go1.27.1 (*measured*).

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
> difference in tags beginning `goexperiment.` is reported as a warning naming them, since the default experiments
> can change between releases. The warning covers an experiment that was set or switched off as well, because the
> list does not tell the two apart. Every other tool tag must match. A document without `tool_tags` does not report
> them (§8.4), which is not an empty list. Where only one of two documents reports them, the two are not comparable,
> whatever their toolchains. Where neither does, they are compared on the other inputs, and nothing establishes that
> their tool tags matched.

**S4. §7.6.** Old: "including module mode, and the identity of any `-modfile` or `-overlay` in effect." New:
"including module mode, the tool tags, and the identity of any `-modfile` or `-overlay` in effect."

**S5. §8.4**, after "Their absence does not say that there are none, or that a `local` module retains anything."
add: "One whose `effective_context` has no `tool_tags` leaves the tool tags (§2.2.1) unreported, where `[]` reports
that there are none."

**S6. §9**, the commands. After the last add:
```text
go list -pgo=off -f '{{context.ToolTags}}' unsafe  # tool tags, §2.2.1, after each load above
```
**S7. §11, row `build tags`.** Old: "graph changes with tags". New: "graph changes with tags; a file selected by an
architecture level or a Go experiment changes the external packages and the recorded `tool_tags` together"

**S8. §14.6.** Old: "while a toolchain difference produces a warning." New: "while a toolchain difference, and a
difference in Go experiments beside it, produces a warning."

§8.4's summary of §2.2.2 stays true. §14.4's example shows a registration that fixes no tool tags, as the finished one
does, and stays. S1-S6 move later lines, so the change that applies them also rebases two citations in
`MATRIX-READINGS.md`, `:906–907` and `:3128`. No §11 row is added, so the registry in `internal/docs` still matches.

## Accepted ADRs

One line is appended at the end of each, under a heading that names ADR-0018. ADR-0005's status line also gains
`; **Amended:** <date> by ADR-0018`. ADR-0006's date line and ADR-0008's status line, which have an "Amended", gain
`; <date> by ADR-0018`.
- **ADR-0005**, "Every other key of `effective_context` … must match": "Once ADR-0018 is implemented, `tool_tags` is
  compared by §2.2.2's paragraph on tool tags, and not by the rule for every other key."
- **ADR-0006**, rules 1 and 2: "Once ADR-0018 is implemented, `go list -f '{{context.ToolTags}}' unsafe` also passes
  `-pgo=off`: it loads a package, and rule 2 does not name it."
- **ADR-0007** (C6), **ADR-0008** (S10, S12, AC3, AC7), **ADR-0009** and **ADR-0010** (their notes on the recorded files)
  and **ADR-0016** (acceptance criterion 2): "Once ADR-0018 is implemented, every document carries `tool_tags` and
  every screen its line, and nothing else changes: the comparisons insert them, and no recorded file is edited."

## Fixtures

A new vendored fixture `tooltags`: `cmd/app` imports `base`; behind `amd64.v3`, `level3`; behind
`goexperiment.greenteagc`, `greentea`, each a third-party module. That experiment is a default on all three CI
toolchains, and a scratch copy gave the first six rows' package sets on each (*measured*). Every case first clears
`GOAMD64`, `GOARM`, `GOARM64` and `GOEXPERIMENT`, and sets `GOENV` to `off` or to its own file.

| Case, `--goos=linux --goarch=amd64` unless stated | External packages; `tool_tags` | Catches |
|---|---|---|
| `GOAMD64=v1` against `v3` | `level3` is added; so are `amd64.v2` and `amd64.v3`, and nothing else | the defect |
| `GOEXPERIMENT` unset against `nogreenteagc` | `greentea` goes, and its tag | reading only the variable |
| *nearest:* `GOAMD64=v9`, and v3 in a `GOENV` file only | those of v1, both times | recording `go env`'s value |
| *nearest:* ambient `GOARM64=v9.0` | no change; under `--goarch=arm64` the tags change | asking for the host |
| *nearest:* `--goarch=arm`, `GOARM=7,softfloat`, `7,hardfloat`, `6` | the first two documents equal; `6` lacks `arm.7` | recording values |
| *nearest:* `--tags=amd64.v3` with `GOAMD64=v1` | `level3` is added; `amd64.v3` in `tags` only | sorting tags into the lists by their names |
| `toolchain go1.99.0` in `go.mod`, ambient `GOTOOLCHAIN=auto` | exit 0; the list of the toolchain in use | a run outside the load's environment |
| the vendor and workspace fixtures; each test mode | the line and the field, the Go command's list in S2's order | a layout or a load that is left out |
| a `go` that fails that one command | exit 2, nothing on standard output | omitting the field |
| a `go` that prints `[]` for that one command | `[]` and `tool tags: none` | a list of one empty string |
| `internal/report`, a constructed context: nil list, empty list; *nearest:* one tag | `[]` and `tool tags: none`, twice; the tag | `null`, or no line for an empty list |

`internal/scopecheck`, on edited documents:
- One toolchain: equal lists, and `[]` against `[]`, compare; any difference is refused, `[]` against a tag included.
- Two toolchains: equal lists give today's toolchain warning and no other. A `goexperiment.` difference compares with
  a second warning that names it, also where the two have the same defaults (go1.26.3, and go1.26.8 with
  `nogreenteagc`). An `amd64.` difference is refused, alone or beside one.
- Absent against `[]`, and against `["goexperiment.x"]`, under one toolchain and under two: refused, and the message
  says "not reported" and by which document. Absent from both: today's exact output.

`internal/corpusownership`, registered against reported: `[]` and `[]`, equal lists, and absent from both are
admitted. Different lists, `[]` reported but not registered, and `[]` registered but not reported are not.
`internal/corpusreport`: a document with `tool_tags` is refused, with the corrected message.

## Reach
- **Readers.** `scopecheck` follows S3. `internal/corpusownership` accepts a document with or without `tool_tags`,
  and a registration may fix it; one side alone is a mismatch, which keeps that reader's own rule that a key the
  registration does not fix is refused. `internal/corpusreport` reads one finished registration that fixes no tool
  tags, so it still refuses the key; only its message, "which schema version 1 does not", is corrected. Archived
  documents and runs read as before.
- **Protected captures.** `whobaseline`, `heuristiccues` and `unownedpaths` are not edited or regenerated. Each
  comparison inserts the field after `tags`, or the line after the screen's first context line, as `producer` is
  inserted. The value is the Go command's own list, in S2's order, asked by the test and not by the program, with
  `GOOS=linux`, `GOARCH=amd64` and `GOTOOLCHAIN=local` in its environment. A capture that already has the field fails
  the insertion. Check: `git diff` against the base lists no `.stdout` file; each README gains a dated section.
- **Tests.** The key lists and structs of `internal/report/document_test.go`; the reader tests of the three packages
  above; `goRunKind` for `TestEveryPackageLoadRunsWithPgoOff`; entries for the new fixture in
  `TestPrintedCommandsCoverEveryFixture` and `TestEveryFixtureRootIsCoveredOrExcluded`; in `internal/docs`, S7's row
  and the reading that lists what is inserted into `12.json.stdout`. Tests over every context field need no change.
- **Documents.** `docs/USER-MANUAL.md`: two full screens, the table of context lines, the document diagram, *A
  report describes one build*, *Comparing two results* and the note on lines that follow the machine; `README.md`,
  *Before you rely on a result*; `docs/ARCHITECTURE.md`, the load; `docs/implementation/CORPUS-OWNERSHIP.md`, gates G6
  and R14 and the text on G6. Earlier release notes stay.

## Alternatives rejected

- **The values `go env -json` reports**, alone or beside the tags: wrong for `GOENV` and `v9`, silent on the default
  experiments, and beside the tags a second statement of one fact, which can contradict the first.
- **Refusing non-default settings**, which refuses builds that people ship, and **`schema_version` 2**: all three
  readers refuse any version but 1, and no existing field changes.

**Consequences.** Documents of v0.3.0 and earlier are not comparable with later ones, and must be produced again.
Across toolchains, experiments that differ by someone's choice give a warning, not a refusal. Two results that differ
only in `GOFIPS140` still have one context. Every screen gains a line of about 200 characters, and each load one more
Go command, about 15 ms (*measured*); `--tests=only` has two loads.

## Acceptance criteria

1. The fixtures and the reader cases pass on the three CI toolchains, asserting membership and order, not counts.
2. Without the new line and field, every command over `printedTargets`, in both formats, gives the bytes that the
   base's build gives, build identification aside. The candidate compares the two builds once and reports it.
3. `Accepted` needs the owner's explicit approval, with S1-S8 and the amendments in the same change.

## Open before acceptance

Recorded at the owner's request on 2026-12-29. Nothing here is decided, and the texts above do not follow it yet.

1. **A regression to fix, and to pin by a fixture.** An admitted overlay that hides `unsafe/unsafe.go` makes S6's
   command, `go list -pgo=off -f '{{context.ToolTags}}' unsafe`, exit 1, so by Decision 3 the run would exit 2. The
   analysis itself exits 0 today where the target does not reach `unsafe`. An outside reviewer measured it; reproduced
   on go1.26.3 and go1.27.1 with a library package as the target.
2. **An alternative source.** `go list -m -f '{{context.ToolTags}}'` loads no package, succeeds under that overlay and
   still follows `GOAMD64` and `GOEXPERIMENT`. Another reviewer measured it; reproduced on the same two versions. In a
   workspace it prints the list once for each member (*measured*).
3. **A shorter screen:** the architecture tags and a count of the experiments, with the full list in the document only.
   The comparison uses the tags themselves.
4. **S8, §14.6.** It says one warning where the test cases expect two.
5. **An open question:** whether a difference in experiment tags between two different toolchains warns or refuses.
6. **Three small points of the last review.** The corrected `corpusreport` message is not written out. ADR-0008's
   status-line entry does not name the section it points to. The restatements of ADR-0008's S10 and S12 are not named.

## Questions for the owner

1. Accept the decision and its texts? Two rules of S3 have an alternative. Refusing every experiment difference also
   refuses go1.26.8 against go1.27.1 under their defaults. Warning where neither document reports tool tags changes
   what the checker prints on the archived corpus documents, and `corpusreport` requires what it printed then.
2. `GOFIPS140` has the same defect and is outside the direction. Recommended: its own ADR. Its tag has to be told
   apart from a user's equal `--tags` value, and the setting also renames standard-library packages by a version that
   the tag does not carry. Until then the omission stands as S2 states it.
