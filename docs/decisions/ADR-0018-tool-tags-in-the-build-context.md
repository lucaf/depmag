# ADR-0018 — The build context records the Go command's tool tags

**Status:** Proposed
**Date:** 2026-12-28

Texts are read at `c94d562`. *Measured* means run by the author on that build, on darwin/arm64, with go1.27.1 unless
another version is named. **Question:** which settings that select files through build constraints does
`effective_context` record, from what source, and how are documents without them compared?

## Context

An architecture level (`GOAMD64`, `GOARM`, …) and a Go experiment (`GOEXPERIMENT`) each set build tags, so a file
can import a package under one value and not another. §2.2 lists neither.

**Case.** Appendix B.2 of the outside review, extended and *measured*: one target under `--goarch=amd64`.
`GOAMD64=v1` reaches `dep`; `v3` also `dep/extra`, behind `amd64.v3`; `GOEXPERIMENT=nojsonv2` also `dep/nojson`,
behind `!goexperiment.jsonv2`. The three documents have a byte-identical `effective_context`.

**The source.** `go list -f '{{context.ToolTags}}'` prints the tags the Go command matches files against.
*Measured*:
- It follows both settings, `GOARCH` and the toolchain's default experiments. For linux/amd64, go1.26.3 and go1.26.8
  give the same defaults; go1.27.1 adds `jsonv2` and `sizespecializedmalloc`.
- `go env` is not equivalent. With `GOAMD64=v3` in a `GOENV` file, go1.26.3 and go1.27.1 report v3 in `go env` and
  select files as v1; `ToolTags` says v1; a `GOEXPERIMENT` there does take effect, in both. With `GOAMD64=v9`, the files selected and `ToolTags` are v1's.
- `GOARM=7,softfloat` and `GOARM=7,hardfloat` give the same tags, and byte-identical documents.
- `GOFIPS140=v1.0.0` also changes the external packages, through the tag `fips140v1.0`. The Go command puts that one
  in `context.BuildTags`, not `ToolTags` (question 2).

## Decision

1. **What.** `effective_context` gains `tool_tags`, directly after `tags`: the list above for the build that is
   analysed, without duplicates, in ascending byte order. The full values of the settings are not recorded.
2. **Why tags and not values.** A comparison of graphs needs to know whether the same files were selected, and the
   tags decide that. A value can differ where the graph cannot (`GOARM`), and can name a level that was not used
   (`GOENV`, `v9`). It would describe the compiled program, which DepMag does not analyse.
3. **How.** After the target has loaded, by one more `go list` with the environment, folder and flags of that load,
   so `--goarch` and the toolchain in use apply. If it fails, the run exits 2 with no result.
4. **Screen.** Every screen has the line `tool tags: a, b` in *Build context*, after `tags:` where there is one,
   unwrapped; `tool tags: none` for an empty list.
5. **Version.** `schema_version` stays 1, as for `producer`, `target_locations` and the origins: a field is added
   and none changes meaning. An absent `tool_tags` means not reported; `[]` means that there are none.
6. **Comparison.** S3 below. Default experiments change between Go releases, so requiring equal tags across
   toolchains would turn §2.2.2's toolchain warning into a refusal: *measured* for go1.26.8 and go1.27.1.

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
>   values that give the same tags select the same files. The tag that a `GOFIPS140` version sets is not among them
>   and is not recorded;

**S3. §2.2.2**, a paragraph after the one ending "as §14.6's checker does outside the analyzer.":
> Tool tags match when the two lists are equal. Where the toolchains differ, a difference in tags beginning
> `goexperiment.` is reported as a warning naming them, since the default experiments can change between releases;
> every other tool tag must still match. A document without `tool_tags` does not report them (§8.4), which is not an
> empty list. Where one of two documents reports them, the two are not comparable. Where neither does, they are
> compared on the other inputs, and nothing establishes that their tool tags matched.

**S4. §7.6.** Old: "including module mode, and the identity of any `-modfile` or `-overlay` in effect." New:
"including module mode, the tool tags, and the identity of any `-modfile` or `-overlay` in effect."

**S5. §8.4**, after "Their absence does not say that there are none, or that a `local` module retains anything."
add: "One whose `effective_context` has no `tool_tags` leaves the tool tags (§2.2.1) unreported, where `[]` reports
that there are none."

**S6. §9**, the commands. After the last add:
```text
go list -f '{{context.ToolTags}}' unsafe     # tool tags (§2.2.1), after the target has loaded
```
**S7. §11, row `build tags`.** Old: "graph changes with tags". New: "graph changes with tags; a file selected by an
architecture level or a Go experiment changes the external packages and the recorded `tool_tags` together"

**S8. §14.6.** Old: "while a toolchain difference produces a warning." New: "while a toolchain difference, and a
difference in Go experiments beside it, produces a warning."

S1-S6 move later lines, so the change that applies them also rebases two citations in `MATRIX-READINGS.md`,
`:906–907` and `:3128`. No §11 row is added, so the registry in `internal/docs` still matches.

## Accepted ADRs

One line is added to each, with `; **Amended:** <date> by ADR-0018` on its status line.
- **ADR-0005**, the checker's comparison rule, "Every other key of `effective_context` … must match": "Amended by
  ADR-0018: `tool_tags` is compared by §2.2.2's paragraph on tool tags, not by this rule alone."
- **ADR-0007** (C6), **ADR-0008** (S12, AC7), **ADR-0009** and **ADR-0010** (their notes on the recorded files) and
  **ADR-0016** (acceptance criterion 2): "Amended by ADR-0018: every document carries `tool_tags` and every screen
  its line; the comparisons insert them, and no recorded file is edited for it."

## Fixtures

A new vendored fixture `tooltags`: `cmd/app` imports `base`; behind `amd64.v3`, `level3`; behind
`goexperiment.greenteagc`, `greentea`, each a third-party module. That experiment is a default on all three CI
toolchains, and a scratch copy gave the first three rows' package sets on each of them (*measured*).

| Case, `--goos=linux --goarch=amd64` unless stated | External packages; `tool_tags` | Catches |
|---|---|---|
| `GOAMD64=v1` against `v3` | `level3` is added; so are `amd64.v2` and `amd64.v3`, and nothing else | the defect |
| `GOEXPERIMENT` unset against `nogreenteagc` | `greentea` goes, and its tag | reading only the variable |
| *nearest:* `GOAMD64=v9`, and v3 in a `GOENV` file only | those of v1, both times | recording `go env`'s value |
| *nearest:* ambient `GOARM64=v9.0` | no change; under `--goarch=arm64` the tags change | asking for the host |
| *nearest:* `--goarch=arm`, `GOARM=7,softfloat`, `7,hardfloat`, `6` | the first two documents equal; `6` lacks `arm.7` | recording values |
| `--tags=x` | `x` in `tags` only | mixing the two lists |
| vendor and workspace fixtures; each test mode | the line and the field, equal to the Go command's list | a run outside the load's settings |
| a `go` that fails that one command | exit 2, nothing on standard output | omitting the field |

`internal/scopecheck`, on edited documents: equal lists compare. With one toolchain, any difference is refused, and
so is `[]` against a non-empty list. With two toolchains, a `goexperiment.` difference warns and compares, and an
`amd64.` one is refused. One side absent is refused, against `[]` too, and the message says "not reported" and by
which document. Both absent compares with today's exact output.

## Reach

- **Readers.** `scopecheck` follows S3. `internal/corpusownership` accepts a document with or without `tool_tags`,
  and a registration may fix it: equal, or absent from both, is admitted; reported but not registered, or registered
  but not reported, is not (§14.4, "each equal what the registration fixed"). `internal/corpusreport` reads one
  finished registration that fixes no tool tags, so it still refuses the key; only its message, "which schema
  version 1 does not", is corrected. Archived documents and runs read as before.
- **Protected captures.** `whobaseline`, `heuristiccues` and `unownedpaths` are not edited or regenerated. Each
  comparison inserts the field after `tags`, or the line after the screen's first context line, as `producer` is
  inserted. The value is the Go command's own list for linux/amd64, asked by the test and not by the program; a
  capture that already has it fails the insertion. Check: `git diff` lists no `.stdout` file; each README gains a
  dated section.
- **Tests.** The key lists and structs of `internal/report/document_test.go`; the reader tests of the three packages
  above; the registration of S7's row. The tests over every context field cover the new one unchanged.
- **Documents.** `docs/USER-MANUAL.md`: two full screens, the table of context lines, the document diagram, *A
  report describes one build*, *Comparing two results* and the note on lines that follow the machine; `README.md`,
  *Before you rely on a result*; `docs/ARCHITECTURE.md`, the load. Earlier release notes stay.

## Alternatives rejected

- **The values `go env -json` reports**, alone or beside the tags: wrong for `GOENV` and `v9`, silent on the default
  experiments, and beside the tags a second statement of one fact, which can contradict the first.
- **Refusing non-default settings:** it would refuse builds that people ship.
- **`schema_version` 2:** all three readers refuse any version but 1, and no existing field changes.

**Consequences.** Documents of v0.3.0 and earlier are not comparable with later ones, and must be produced again.
Every screen gains a line of about 200 characters. Each analysis runs one more Go command, about 15 ms (*measured*).

## Acceptance criteria

1. The fixtures and the reader cases pass on the three CI toolchains, asserting membership, not counts.
2. Without the new line and field, every screen and document of the existing fixtures is byte-identical to the
   base's, build identification aside. The candidate compares the two builds once and reports it.
3. `Accepted` needs the owner's explicit approval, with S1-S8 and the amendments in the same change.

## Questions for the owner

1. Accept the decision and its texts, with values left out and the rule for older documents in S3?
2. `GOFIPS140` has the same defect and is outside the direction. Recommended: record its tag too. S2's last sentence
   becomes "The tag a `GOFIPS140` version sets, which the Go command reports among its build tags, is recorded with
   them;", S6's command also prints `context.BuildTags`, and one fixture row is added.
