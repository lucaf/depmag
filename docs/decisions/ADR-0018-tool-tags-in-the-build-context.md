# ADR-0018 — The build context records the Go command's tool tags and GOFIPS140

**Status:** Accepted
**Accepted:** by the owner on 2027-01-01, with S1 to S9 and the amendments to Accepted ADRs in the same change
**Date:** 2026-12-28; revised 2026-12-31 and 2027-01-01

Texts are read at `acffde5`. *Measured* means run on darwin/arm64 with go1.26.3, go1.26.8 and go1.27.1 (CI's three
versions) unless one is named. Whatever concerns GOFIPS140, and whatever is marked *measured 2027-01-01*, was run at
`acffde5`. Every other measurement was run for the revision of 2026-12-31 at `976df26` and is kept from it; the two
commits differ only in this record and `docs/STATUS.md`. Go ran offline, in the environment DepMag gives `go list`
(`Offline`, `internal/gotool/gotool.go`), with `GOENV=off` and no `GOFLAGS` unless a case sets them. **Question:**
which settings that select files does `effective_context` record, from what source, and how are documents without them
compared?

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

`GOFIPS140` also selects files. *By reading* `cmd/go/internal/fips140/fips140.go` of the three versions: `off`, the
default, and `latest` use the toolchain's own cryptography; any other value the Go command accepts names, by one of
several names, a frozen version in the toolchain's `lib/fips140`. That version takes the place of the standard-library
packages below `crypto/internal/fips140`, and the Go command sets one tag from its major and minor number. *Measured*:

| Value, on each of the three versions | Frozen version | Tag |
|---|---|---|
| unset, empty, `off`, `latest` | none | none |
| `certified`, `v1.0.0`, `v1.0.0-c2097c7c` | `v1.0.0-c2097c7c` | `fips140v1.0` |
| `inprocess`, `v1.26.0` | `v1.26.0` | `fips140v1.26` |

- On a target that reaches `crypto/tls`, `go list -deps` lists the same packages, source files and imports for the
  values of one row, and different ones for two rows (*measured*).
- The tag is not in `ToolTags`. The Go command puts it in `context.BuildTags`, after the user's own tags, and DepMag's
  `tags` records only the user's. So with `GOFIPS140=v1.0.0` a file behind `fips140v1.0` adds a package, `tags` is
  `[]`, and the whole `effective_context` is that of `off` (*measured*).
- Here `go env` is reliable. A value in a `GOENV` file is reported and applied, one in the process environment wins over
  it, and after a toolchain switch the value and the files are those of the toolchain in use. With a value the Go
  command does not accept, `go env -json` itself fails, and DepMag exits 2 as today (*measured*, each).
- *A published case.* `golang.org/x/mod` v0.44.0 has `sumdb/note/mldsa.go` behind `go1.27 && !fips140v1.0`, and that
  file imports `golang.org/x/mod/sumdb/tlog`. On go1.27.1 a program that imports `sumdb/note` reaches `note` and `tlog`,
  and with `GOFIPS140=v1.0.0` only `note`. The two contexts are equal, and the checker exits 1, "changed", with nothing
  on standard error. On go1.26.3 and go1.26.8 it reaches `note` alone under both (*measured*).

## Decision

1. **What.** `effective_context` gains `tool_tags`, directly after `tags`: the list above for the build that is
   analysed, without duplicates, in ascending byte order. The full values of the settings are not recorded.
2. **Why tags and not values.** A comparison of graphs needs to know whether the same files were selected, and the
   tags decide that. A value can differ where the graph cannot (`GOARM`), or name a level not used (`GOENV`, `v9`).
3. **How.** Once a load has succeeded and its target is accepted, `go list -m -f '{{context.ToolTags}}'` runs as DepMag
   runs every `go list`: in that load's folder and environment, with its `-tags` and, in a workspace, DepMag's checksum
   overlay. So `--goarch` and the toolchain in use apply. It loads no package, so it takes no `-pgo` (ADR-0006, rule
   2). It runs once for each load that is analysed, so twice under `--tests=only`, whose two lists must be equal, as the
   rest of the two contexts must already; the document has that one list. In a workspace the command prints the list
   once for each member; DepMag requires these to be equal and records one. If it fails, or prints anything else, the
   run exits 2 with no result.
4. **Screen.** Every screen has the line `tool tags: a, b` in its build context, unwrapped, directly after `tags:`
   or, where there is no such line, after the context's first line. For an empty list it is `tool tags: none`.
5. **Version.** `schema_version` stays 1: fields are added and none changes meaning, and §8.4 already lets a
   version-1 document lack a later field. An absent `tool_tags` means not reported; `[]` means that there are none.
6. **Comparison.** S3 below. Default experiments change between releases, so refusing every difference would turn
   §2.2.2's toolchain warning into a refusal for, among others, go1.26.8 against go1.27.1.
7. **GOFIPS140.** `effective_context` gains `gofips140`, directly after `tool_tags`: the value that `go env -json`
   reports, as it reports it.
   - *Why the value.* The tag does not identify the files. Two frozen versions with one major and minor number share it
     (*by reading*), as `v1.26.0` here and `v1.26.0-cd900eea` in go1.27.5's `lib/fips140` do, and a user can give the
     same tag with `--tags`. Under one toolchain a value names one frozen version, or none, so equal contexts selected
     files alike; under two, the contexts differ in `toolchain` already. The converse does not hold: two values can
     differ and select the same files (the owner's decision 7).
   - *How.* No command is added. DepMag already runs `go env -json` in the load's folder, once for each of the two
     loads of `--tests=only`, whose contexts must be equal; what it sets for the load, GOOS, GOARCH, CGO_ENABLED,
     `GOFLAGS` and `-tags`, is not that setting (*by reading* `internal/collect/collect.go`). If that command fails or
     reports no value, the run exits 2 with no result.
   - *Screen.* Every screen has the line `GOFIPS140: off`, with the value in full, directly after the `tool tags:` line.
   - *Comparison.* The two values must be equal, whatever the toolchains. That is ADR-0005's rule for every key it
     does not except, as it stands.
   - *Version.* As point 5: an absent `gofips140` means not reported, which is not `off`.

## How the sources were chosen

**The tool tags.** *Measured* with a `go` that logs each call of DepMag, runs the real one, and after each load that
succeeded runs the candidates in the same folder and environment, with the same `-tags` and checksum overlay. The
expected list is the load's own: `go list -pgo=off -deps [-test] -f '{{context.ToolTags}}' PATTERNS`. **M** is `go list
-m -f '{{context.ToolTags}}'`; **U** is the first text's `go list -pgo=off -f '{{context.ToolTags}}' unsafe`.

| Layout or mode, on each of the three versions | M | U |
|---|---|---|
| the 82 targets of `printedTargets`, module, vendor and workspace, each test mode: 984 loads | exit 0, the load's list: one line on 624 loads, one equal line for each member on 360 | the same list |
| an overlay in `GOFLAGS` that hides `unsafe/unsafe.go`, its folder or `GOROOT/src`, on a library that does not reach `unsafe`: each test mode, vendored, with `-modfile`, and with a replaced source file or `go.mod` | exit 0, the load's list | **exit 1** |
| a workspace whose members declare go 1.21, go 1.26.3 with a `toolchain` line, and no `go` line: each test mode, and from a member's folder | exit 0, three equal lines, the load's list | the same list |
| `-modfile`; `overlayplain` with its `ov.json`; `-mod=readonly`; `-mod=vendor`; `--tags`; each `GOFLAGS` entry DepMag passes on; a requirement in no cache that the target does not reach | exit 0, the load's list | the same list |
| `toolchain go1.99.0` in `go.mod`, inherited `GOTOOLCHAIN=auto` | exit 0, the list of the toolchain in use | the same list |
| go1.26.3 and go1.26.8 switching to an installed go1.27.1 (`--allow-download`, `GOTOOLCHAIN=path`, `GOPROXY=off`) | exit 0, go1.27.1's list | the same list |
| each value under *Context* but GOFIPS140's, and in the table under *Fixtures* down to `--tags=amd64.v3` | exit 0, the load's list | the same list |

M gave the load's list after all 1,189 loads that succeeded; U failed after 60 of them. For darwin/arm64 the list is
`arm64.v8.0` and, each with the prefix `goexperiment.`, `greenteagc`, `randomizedheapbase64`, `regabiargs` and
`regabiwrappers`; for linux/amd64 `amd64.v1`, those four and `dwarf5`. go1.27.1 adds its two to both.
- *Not a case for M.* Where the target or its tests reach `unsafe`, that overlay makes the load itself fail, and DepMag
  exits 2 as today. DepMag refuses, before any load, an overlay in a workspace, `-mod=mod` and `GO111MODULE=off`.
- *Members that report different lists.* None was found. *By reading* `cmd/go/internal/list/list.go` of the three
  versions, one run has one build context, which it prints for every member. Decision 3 checks it all the same.
- *Not measured:* another host, and `missingdep`, `partialdep`, `cfgmodcache` and `newtoolchain`, which do not load
  offline.

**GOFIPS140.** *Measured* on a module, a vendored module and a workspace, for the values under *Context*:

| Candidate | Result |
|---|---|
| the value of `go env -json` | right in every case; the names of one frozen version stay apart, and so do `off` and `latest` |
| the tag, in `go list -m -f '{{context.BuildTags}}'` | `off` with `--tags=fips140v1.0` and `v1.0.0` without it print one list, `[fips140v1.0]`, for different standard-library files |
| the packages of the load | they name the frozen version only where the target reaches one of them |
| `go list -find -f '{{.ImportPath}}' crypto/internal/fips140/sha256` | the frozen version, as part of the path, also under an overlay that hides `GOROOT/src` or its `crypto`; for `off` and `latest`, exit 1 under those two overlays |

- *Established as selecting the same files*, on the three versions: unset, empty and `off`, for which `go env` reports
  `off`; and the values of each row of the table under *Context*. Of these only the first three are recorded as equal.
- *Not established:* that a name stands for one frozen version on other toolchains. `inprocess` and `v1.26.0` do not:
  both are `v1.26.0` on the three versions and `v1.26.0-cd900eea`, an archive with other contents, in go1.27.5's
  `lib/fips140` (*by reading* that folder; go1.27.5 was not run). Nor is anything established of another host, of a
  toolchain built with another default, of one whose files were changed under the same version string, or of a Go command
  whose `go env -json` has no `GOFIPS140`; none is installed.

## Specification text

**S1. §2.2**, the list. After the line `effective build tags` add:
```text
tool tags            (from the architecture level and Go experiments, §2.2.1)
GOFIPS140            (the version of Go's FIPS 140 cryptography, §2.2.1)
```
**S2. §2.2.1**, two rules after the one ending "with a disagreeing flag as above;":
> - the tool tags are the build tags the Go command sets from the architecture level of the resolved GOARCH
>   (`GOAMD64`, `GOARM` and the others) and from `GOEXPERIMENT`, the toolchain's default experiments included. They
>   are the list the Go command reports (§9) for the build that is analysed, recorded without duplicates in
>   ascending byte order; DepMag does not derive them from the settings. The settings' values are not recorded: two
>   values that give the same tags select the same files;
> - GOFIPS140 selects the toolchain's own FIPS 140 cryptography, as `off` and `latest` do, or a frozen version of it. A
>   frozen version takes the place of standard-library packages and sets one build tag, which two frozen versions can
>   share, so the tag does not identify the files selected. The value recorded is the one the Go command reports (§9),
>   wherever it was set, and as reported: where a toolchain gives one frozen version two names, they are two values,
>   and so are `off` and `latest`. The tag is recorded neither among the tool tags nor among the effective build tags,
>   which are those given by `--tags` or `GOFLAGS`;

**S3. §2.2.2**, two paragraphs after the one ending "as §14.6's checker does outside the analyzer.":
> Tool tags match when the two lists are equal. Where both documents report them and the toolchains differ, a
> difference in tags beginning `goexperiment.` is reported as a second warning, which names them, since the default
> experiments can change between releases. The warning covers an experiment that was set or switched off as well,
> because the list does not tell the two apart. Every other tool tag must match. A document without `tool_tags` does
> not report them (§8.4), which is not an empty list. Where only one of two documents reports them, the two are not
> comparable, whatever their toolchains. Where neither does, they are compared on the other inputs, and nothing
> establishes that their tool tags matched.
>
> GOFIPS140 matches when the two values are equal, whatever the toolchains. Under one toolchain, equal values name one
> frozen version, or none. Under two, one name can stand for two versions. GOFIPS140 adds no warning of its own for
> that: the toolchain warning is given, and the second one where the Go experiments differ. A document without
> `gofips140` does not report it (§8.4), which is not `off`, and is compared as one without `tool_tags` is.

**S4. §7.6.** Old: "including module mode, and the identity of any `-modfile` or `-overlay` in effect." New:
"including module mode, the tool tags, GOFIPS140, and the identity of any `-modfile` or `-overlay` in effect."

**S5. §8.4**, after "Their absence does not say that there are none, or that a `local` module retains anything."
add: "One whose `effective_context` has no `tool_tags` leaves the tool tags (§2.2.1) unreported, where `[]` reports
that there are none, and one whose `effective_context` has no `gofips140` leaves GOFIPS140 unreported."

**S6. §9**, the commands. After the last add:
```text
go list -m -f '{{context.ToolTags}}'         # tool tags, §2.2.1
```
and, after the paragraph ending "must state what guards against the truncated graph instead.", two paragraphs:
> **The tool tags.** `go list -m`, the last command above, prints the tool tags (§2.2.1) of the Go command's build
> context. It names no module and loads no package, so it takes no `-pgo`, and §9.1's rule on module queries is not
> about it. It runs once for each load whose records are analysed, after that load has succeeded and its target is
> accepted, in that load's folder and under its settings. In a workspace it prints the list once for each member, and
> the lists must be equal. `--tests=only` has two such loads (§10.1), whose lists must be equal too, and the result
> records that one list. Where the command fails, or prints anything but one list or equal ones, or the two loads'
> lists differ, the run exits 2 with no result.
>
> **GOFIPS140.** Its value (§2.2.1) is the one `go env -json`, the first command above, reports in the folder of the
> load. No command is added for it. The two loads of `--tests=only` must have equal values. Where `go env -json` fails
> or reports no value, or the two loads' values differ, the run exits 2 with no result.

**S7. §11, row `build tags`.** Old: "graph changes with tags". New: "graph changes with tags; a file selected by an
architecture level or a Go experiment changes the external packages and the recorded `tool_tags` together, and one
selected by a frozen GOFIPS140 version the external packages and the recorded `gofips140`"

**S8. §14.6.** Old: "while a toolchain difference produces a warning." New: "while a toolchain difference produces a
warning, and a difference in Go experiments beside it a second one." A difference in GOFIPS140 is among the context
inputs that sentence already refuses.

**S9. §9, the paragraph *Toolchain floor*.** After its last sentence, which ends "a total outage rather than a wrong
result.", add: "GOFIPS140 (§2.2.1) is the same: the first Go version whose `go env -json` reports it is not established
here, and a Go command that does not report it makes every run that analyses a target exit 2 with no result."

§8.4's summary of §2.2.2 stays true. §14.4's example is an observation without the two fields, which S5 reads as not
reported, and stays. S1-S6, S8 and S9 add lines, so the change that applies them also rebases two citations in
`docs/implementation/MATRIX-READINGS.md`: `spec/depmag_spec.md:906–907`, at its line 393, and
`spec/depmag_spec.md:3129`, at its line 447. No §11 row is added, so the registry in `internal/docs` still matches.

## Accepted ADRs

One paragraph is appended at the end of each, under the heading "Amended by ADR-0018". ADR-0005's status line also gains
`; **Amended:** <date> by ADR-0018 (the section "Amended by ADR-0018")`, and ADR-0008's, which has an "Amended", gains
`; <date> by ADR-0018 (the section "Amended by ADR-0018")`. ADR-0006 needs none: its rule 2 already says that `go env`
and `go list -m` load no package and receive no `-pgo`. GOFIPS140 needs no other Accepted ADR amended.
- **ADR-0005**, "Every other key of `effective_context` … must match": "Once ADR-0018 is implemented, `tool_tags` is
  compared by §2.2.2's paragraph on tool tags, and not by the rule for every other key. `gofips140` is compared by that
  rule as it stands."
- **ADR-0007** (C6), **ADR-0009** and **ADR-0010** (their notes on the recorded files) and **ADR-0016** (acceptance
  criterion 2): "Once ADR-0018 is implemented, every document carries `tool_tags` and `gofips140` and every screen a
  line for each, and nothing else changes: the comparisons insert them, and no recorded file is edited."
- **ADR-0008**: the same sentence, and "S10, S12, AC3 and AC7 are excepted for this alone, and with them the
  restatements of S10 and S12: "Default documents keep their bytes (S12)", "The default screen and document do not
  change", "Default output is unchanged (S12)" and, in the exceptions for D19 and D71, "Every other default screen and
  document is as S12 states"."

## Fixtures

All of these are proposed for the implementation: neither a fixture nor a case is in the tree.
- `tooltags`, vendored: `cmd/app` imports `base`; behind `amd64.v3`, `level3`; behind `goexperiment.greenteagc`,
  `greentea`; behind `fips140v1.0`, `frozen`, each a third-party module; `lib`, a library without tests, imports `base`
  alone. That experiment is a default on all three CI toolchains, and all three have the frozen version.
- `tooltagsreq`, without a vendor directory: `cmd/solo` imports one package of its own module, whose `go.mod` requires
  `corp.example/absent v1.0.0`, which is in no module cache.

A build of `acffde5` with the two fields, the two lines and the command, and no other change, gave the table's rows
from the first to `GOFIPS140=v9`, the two overlay rows, `tooltagsreq`'s and the last two under `--tests=only` on
scratch copies of both (*measured 2027-01-01*). Every case first clears `GOAMD64`, `GOARM`, `GOARM64`, `GOEXPERIMENT`
and `GOFIPS140`, and sets `GOENV` to `off` or to its own file. The Go command unpacks a frozen version from the
toolchain into the module cache, offline, so each such case sets a `GOMODCACHE` of its own; the folder it makes is
read-only, also under `-modcacherw` (*measured*). The other rows with a stand-in `go` are required behaviour and cannot
be measured before the implementation.

| Case, `tooltags`, `--goos=linux --goarch=amd64`, `./cmd/app` unless stated | External packages; what is recorded | Catches |
|---|---|---|
| `GOAMD64=v1` against `v3` | `level3` is added; so are `amd64.v2` and `amd64.v3`, and nothing else | the defect |
| `GOEXPERIMENT` unset against `nogreenteagc` | `greentea` goes, and its tag | reading only the variable |
| *nearest:* `GOAMD64=v9`, and v3 in a `GOENV` file only | those of v1, both times | recording `go env`'s value as the level |
| *nearest:* ambient `GOARM64=v9.0` | no change; under `--goarch=arm64` the tags change | asking for the host |
| *nearest:* `--goarch=arm`, `GOARM=7,softfloat`, `7,hardfloat`, `6` | the first two documents equal; `6` lacks `arm.7` | recording values as tags |
| *nearest:* `--tags=amd64.v3` with `GOAMD64=v1` | `level3` is added; `amd64.v3` in `tags` only | sorting tags into the lists by their names |
| `GOFIPS140` unset against `v1.0.0` | `frozen` is added; `gofips140` is `off`, then `v1.0.0`; `tags` and `tool_tags` are equal | the defect |
| `GOFIPS140=v1.0.0` in a `GOENV` file only; then with `GOFIPS140=off` in the environment | `frozen` and `v1.0.0`; then neither, and `off` | reading only the variable |
| *nearest:* `latest`, `inprocess`, `v1.26.0` | the packages of `off`; each value as given | leaving the setting out where no package changes |
| *nearest:* `certified`, `v1.0.0-c2097c7c` | the packages of `v1.0.0`; each value as given | recording the tag, or a name DepMag resolved |
| *nearest:* `--tags=fips140v1.0`, `GOFIPS140` unset, then `v1.0.0` | `frozen`, both times; the tag in `tags` once, `gofips140` `off`, then `v1.0.0` | reading the setting from the tag, or the tag into `tags` |
| *nearest:* `GOFIPS140=v9` | exit 2, nothing on standard output, as today | recording a value the Go command refuses |
| `./lib`, under an overlay the test writes, which hides the toolchain's `unsafe/unsafe.go` | exit 0; under `--tests=exclude` and `include` the surface is `base`, and under `only` the test-only surface is empty; in each, the list the same target has without the overlay | a command that loads `unsafe` |
| *nearest:* that overlay on `./cmd/app`, which reaches `unsafe` | exit 2 from the load, as today | reading a failed load |
| `tooltagsreq`, `./cmd/solo` | exit 0; no external package; the list | `go list -m all`, which exits 1 there |
| `toolchain go1.99.0` in `go.mod`, ambient `GOTOOLCHAIN=auto` | exit 0; the list of the toolchain in use | a run outside the load's environment |
| the vendor and workspace fixtures; each test mode | the two lines and the two fields; the Go command's list in S2's order, once whatever the number of members; `go env`'s value | a layout or a load that is left out; a list repeated for each member |
| a `go` that fails that one `go list -m` | exit 2, nothing on standard output | omitting the field |
| a `go` that prints two different lists for it | exit 2, nothing on standard output | reading the first line unchecked |
| a `go` that prints one list for the first load of `--tests=only` and another for the second | exit 2, nothing on standard output | recording one load's list unchecked |
| a `go` that prints `[b a b]` for it | `["a","b"]` and `tool tags: a, b` | recording the list as printed, a repeated tag included |
| a `go` that prints `[]` for it | `[]` and `tool tags: none` | a list of one empty string |
| a `go` whose `go env -json` has no `GOFIPS140` | exit 2, nothing on standard output | recording an empty value, or `off` |
| `--tests=only`, a `go` that, after the load with tests, changes `GOFIPS140` from `certified` to `off` in the case's own `GOENV` file | exit 2, nothing on standard output | analysing two builds as one: the target has no tests, and DepMag at `acffde5` reports `frozen` as its test-only surface, exit 0 (*measured 2027-01-01*) |
| *nearest:* `--tests=only`, the same with the file left at `certified` | exit 0; the test-only surface is empty; `gofips140` is `certified` | refusing a frozen version under `--tests=only` |
| `internal/report`, a constructed context: nil list, empty list; *nearest:* one tag | `[]` and `tool tags: none`, twice; the tag | `null`, or no line for an empty list |

*Reference, not a fixture:* the published case under *Context*, which needs go1.27 and a module from the network.

`internal/scopecheck`, on edited documents:
- One toolchain: equal lists, and `[]` against `[]`, compare; any difference is refused, `[]` against a tag included.
- Two toolchains: equal lists give today's toolchain warning and no other. A `goexperiment.` difference compares with
  a second warning that names it, also where the two have the same defaults (go1.26.3, and go1.26.8 with
  `nogreenteagc`). An `amd64.` difference is refused, alone or beside one.
- Absent against `[]`, and against `["goexperiment.x"]`, under one toolchain and under two: refused, and the message
  says "not reported" and by which document. Absent from both: today's exact output.
- `gofips140`, under one toolchain and under two: equal values compare and add no warning; under two, today's toolchain
  warning is given, and the second one as well where the `goexperiment.` tags differ. `off` against `v1.0.0`, `off`
  against `latest` and `certified` against `v1.0.0` are refused, alone or beside a `goexperiment.` difference. Absent
  against `off`: refused, with the message above. Absent from both: today's exact output.

## Reach

*Measured* by searching every file of the tree for `effective_context`, `EffectiveContext`, "build context",
`corpusownership` and `corpusreport`, and, 2027-01-01, by running the existing tests of all ten packages on a scratch
copy that has the two fields, the two lines and the command, and no other change.
- **Reader.** `internal/scopecheck` is the only one in the tree outside the analyzer, and follows S3. Today it refuses
  two documents that differ in `tool_tags` or `gofips140`, or of which only one has the field: `compareContexts`
  refuses a mismatch in a key it does not know, and passes over such a key where the two values are equal. So for
  `gofips140` only the message for an absent field changes. The corpus readers that the first text also named are no
  longer in the tree; archived documents read as before.
- **Protected captures.** `whobaseline`, `heuristiccues` and `unownedpaths` are not edited or regenerated. Each
  comparison inserts the fields after `tags`, or the lines after the screen's first context line, as `producer` is
  inserted. The values are the Go command's own list, in S2's order, and its own `GOFIPS140`, asked by the test and not
  by the program, with `GOOS=linux`, `GOARCH=amd64` and `GOTOOLCHAIN=local` in its environment. A capture that already
  has either field fails the insertion. Check: `git diff` against the base lists no `.stdout` file; each README gains a
  dated section.
- **Tests that fail until they change** (*measured 2027-01-01*, go1.27.1): the key list of
  `TestEveryListIsEmittedAndEveryFieldIsPresent` in `internal/report`; and in `cmd/depmag`, which compare captures,
  `TestWhoDefaultOutputMatchesTheBaseline`, `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline`,
  `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`, `TestDirectChildOutputReachesItsAssertion` and
  `TestScreensWithLocalOriginsAreTheBase`. Every other test passed.
- **Tests to extend.** The structs of `internal/report/document_test.go`; `internal/scopecheck`'s; entries for the two
  new fixtures in `TestPrintedCommandsCoverEveryFixture` and `TestEveryFixtureRootIsCoveredOrExcluded`; in
  `internal/docs`, the registration of S7's row and the reading that lists what is inserted into `12.json.stdout`.
  `goRunKind` already sorts `go list -m` apart from the package loads, so `TestEveryPackageLoadRunsWithPgoOff` needs no
  change.
- **Comment.** The one on `buildContext` in `internal/report/scope.go` quotes the sentence of §7.6 that S4 changes,
  "including module mode, and the identity of any -modfile or -overlay in effect", and lists the inputs printed.
- **Documents.** `docs/USER-MANUAL.md`: two full screens, the table of context lines, the document diagram, *A
  report describes one build*, *Comparing two results* and the note on lines that follow the machine; `README.md`,
  *Before you rely on a result*; `docs/ARCHITECTURE.md`, the load; the entry in `docs/STATUS.md`, which is then
  deleted. `docs/EXAMPLES.md` shows no build context, and earlier release notes stay.

## Alternatives rejected

Options the owner did not choose, each by the number of its decision below, with what this record holds against it:
- **1. Recording nothing.** Nothing changes for a user, and two reports that list different packages still look as if
  they described one build.
- **2. Refusing two toolchains whose experiments differ.** A go1.26.8 report and a go1.27.1 report would never compare as
  they come, where today they do, with one warning; one run would have to set `GOEXPERIMENT` to match the other, as
  `nojsonv2,nosizespecializedmalloc` on go1.27.1 does (*measured*). What the warning leaves in: on the target under
  *Context*, with the defaults alone, go1.26.8 reaches one package that go1.27.1 does not (*measured*).
- **3. A warning where neither document has `tool_tags`.** It would come with every pair of reports from v0.3.0 or
  earlier, since the checker cannot tell which are affected.
- **4. A short line**, such as `tool tags: amd64.v1, 7 Go experiments`, of 39 to 113 characters in the builds measured.
  Two builds with one experiment exchanged for another would read the same on the screen.
- **5. Reporting without the tags where they cannot be read.** By S3 such a report could not be compared with one that
  has them, and two such reports would compare in silence, which is the fault this record is about.
- **6. GOFIPS140 in a record of its own, or not at all.** Either leaves the same fault in place, for a time or for good,
  and a published module shows it. What a record of its own was to settle, telling the tag from the user's own and
  naming the frozen version, does not arise when the value is recorded.
- **7. The version that GOFIPS140's name stands for**, and "none" for `off` and `latest`. Reports that selected the
  same files would compare, and `inprocess` on go1.27.1 and on go1.27.5 would be refused. `go env` does not print that
  version, so for any value but `off` and `latest` DepMag would run one more command, `go list -find -f
  '{{.ImportPath}}' crypto/internal/fips140/sha256`, 8 to 10 ms (*measured*, medians), and read the version from the
  package's path. It gave the right version in every layout measured, but it rests on the name of a package internal to
  Go, and a run would exit 2 if a later Go changed that. ADR-0006 does not cover it either: `-find` makes `go list`
  identify the named packages "but not resolve their dependencies" (its documentation, *by reading* the three
  versions), so it is neither one of the graph loads of rule 1 nor one of the commands that rule 2 says load no
  packages. It would need a classification of its own, and tests for it; `goRunKind` calls it "unknown", and
  `assertPgoTransport` fails on such a run (*by reading* `internal/collect/pgovariant_test.go`). That `off` and
  `latest` are one would be a rule of DepMag's own, and the screen would not say which of them was set.

Others:
- **The values `go env -json` reports for the architecture level and the experiments**, alone or beside the tags: wrong
  for `GOENV` and `v9`, silent on the default experiments, and beside the tags a second statement of one fact, which can
  contradict the first.
- **`go list -pgo=off -f '{{context.ToolTags}}' unsafe`**, this record's first text, also with `-find`: exit 1 under an
  overlay that DepMag admits and that hides `unsafe`, so a target analysed today would be refused (*measured*).
- **The same with `-e`**: the right list in every case, but it loads a package nobody asked for, and §9 runs `go list`
  without `-e`.
- **The target's own patterns**, with `-f` in place of `-deps` and `-json`: the right list in every case, but a second
  load of the target, which prints the list once for each package. On `./...` of the Go distribution's `cmd` module it
  took 231 to 260 ms, against 7 ms (*measured*, medians).
- **GOFIPS140's tag in `tags` or `tool_tags`**: two frozen versions can share it, and in `tags` it could not be told from
  one the user gave. **The tag beside the value**: a second statement of one fact.
- **A warning for a difference in GOFIPS140**: a further exception to ADR-0005's rule. Unlike the default experiments,
  this setting changes only where someone changes it.
- **Refusing non-default settings**, which refuses builds that people ship, and **`schema_version` 2**:
  `internal/scopecheck` refuses any version but 1, and no existing field changes.

**Consequences.** Documents of v0.3.0 and earlier are not comparable with later ones, and must be produced again.
Across toolchains, experiments that differ by someone's choice give a warning, not a refusal, so a comparison made
under that warning can still mix a change of experiments with a change of target. New refusals, each where a run gives
a result today: the load succeeded and the tool tags cannot be read; workspace members, or the two loads of
`--tests=only`, report different lists; those two loads see two values of GOFIPS140; `go env -json` has no `GOFIPS140`,
as with a Go command older than that setting, with which every run that analyses a target is then refused (S9). The
three versions have it, and §9 establishes no minimum for the Go command that DepMag invokes. No load under *How the
sources were chosen* is one of these. Reports made with two spellings of GOFIPS140 that select the same files are not
comparable (the owner's decision 7). One name under two toolchains can stand for two frozen versions, and GOFIPS140
adds no warning of its own for that: the toolchain warning is given, and the second one where the experiments differ.
The two versions can have different major or minor numbers, and so different tags, and then third-party files can
differ, not only standard-library ones. This is *inferred*: a file `x.txt` in the toolchain's `lib/fips140` "defines
the meaning of the FIPS version alias x", and the Go command builds the tag from the version that file names (*by
reading* that folder's `README.md` and `cmd/go/internal/fips140/fips140.go` of the three versions). No such pair was
found: `certified` has one tag, and `inprocess` one, on the three versions and, *by reading* its `lib/fips140`, on
go1.27.5. §2.2.2 warns of a toolchain difference and does not refuse it "because most minor upgrades do not change
reachability"; this is a change that can. Every screen gains two lines: the tool tags, of 113 to 287 characters in the
builds measured, and GOFIPS140, of 16 for `off` to 28 for `v1.0.0-c2097c7c`. Each load costs one more Go command, about
7 ms (*measured*, medians of 40 runs on `edgeremoval`: 6.6, 6.8 and 6.7 ms); `--tests=only` has two loads. Under a
frozen version `who` knows a frozen package only by the name the Go command gives it, such as
`crypto/internal/fips140/v1.0.0-c2097c7c/sha256`, as today.

## Acceptance criteria

1. The fixtures and the reader cases pass on the three CI toolchains, asserting membership and order, not counts.
2. Without the two new lines and fields, every command over `printedTargets`, in both formats, gives the bytes that the
   base's build gives, build identification aside. The candidate compares the two builds once and reports it.
3. S1-S9, the amendments and the status `Accepted` enter in one change, which the owner applies.

## What the reviews raised before acceptance

Recorded at the owner's request on 2026-12-29, with what became of each.
1. **The regression under an overlay that hides `unsafe/unsafe.go`.** Reproduced on the three versions; Decision 3 and S6
   use a command that succeeds there, and *Fixtures* pins it, in the `./lib` row. What a run does if the command fails
   all the same is decision 5 below.
2. **`go list -m` as the source.** Chosen by measurement, under *How the sources were chosen*. Its one list for each
   workspace member is dealt with in Decision 3 and S6.
3. **A shorter screen.** Not chosen: decision 4.
4. **S8 and the number of warnings.** S3, S8 and the `internal/scopecheck` cases all say a second warning.
5. **Warn or refuse for experiments that differ between two toolchains.** Warn: decision 2.
6. **Three small points.** The message of `corpusreport` no longer applies: that package left the tree, and is read at
   `99c929fa51b328d686a76be721a3ce42c9dfe4c5`. ADR-0008's status-line entry names its section, and the restatements of
   its S10 and S12 are named, both under *Accepted ADRs*.

## The owner's decisions

Each was stated by the owner on 2027-01-01, the first six after an explanation in plain words. The options not chosen are
under *Alternatives rejected*. *Where* names every place that rests on the decision.

Background. Go can build one program in different ways: for a newer processor (`GOAMD64=v3`), with an experimental
feature of Go switched on or off (`GOEXPERIMENT`), or with a frozen version of Go's cryptography (`GOFIPS140`). Each can
change which packages a program brings in. Before this record DepMag's report did not say which was in force.

1. **DepMag records the tool tags.** Every screen gains a line and every document a field, and a report made with DepMag
   v0.3.0 or earlier has to be made again to be compared with a new one. *Where:* Decision 1 to 5; S1, S2 and S4 to S7;
   the amendments; *Fixtures*; *Reach*; *Consequences*.
2. **Two reports made with different Go versions, whose Go experiments differ, are compared with a second warning.**
   DepMag itself compares nothing; the repository's checker, `scopecheck`, does. Someone who switched an experiment by
   hand between the two also gets only the warning. *Where:* Decision 6; S3 and S8; ADR-0005's amendment; the
   `internal/scopecheck` cases under two toolchains; *Consequences*, its second sentence.
3. **Two reports that both lack `tool_tags` are compared with no additional warning, as today.** A toolchain difference
   between them still gives its warning. Two reports made with `GOAMD64=v1` and `v3` so compare as "changed", with
   nothing on standard error (*measured*). *Where:* S3, the last sentence of each of its paragraphs; the
   `internal/scopecheck` cases for a field absent from both; the reason given for rejecting option 5.
4. **The screen shows the full list.** Its length in characters, with the two spaces before the line (*measured*):

   | Build | go1.26.3 and go1.26.8 | go1.27.1 |
   |---|---|---|
   | darwin/arm64, the default; every fixture on this host | 137 | 194 |
   | linux/amd64, the default | 156 | 213 |
   | linux/amd64, `GOAMD64=v3` | 176 | 233 |
   | linux/arm, `GOARM=7,hardfloat` | 113 | 170 |
   | linux/arm64, `GOARM64=v9.0` | 230 | 287 |

   It wraps in most terminals. *Where:* Decision 4 and the screen of Decision 7; the lines expected under *Fixtures* and
   inserted under *Reach*; *Consequences*, the lengths.
5. **If the tool tags cannot be read, or workspace members report different lists, the run exits 2 with no result.**
   The user loses a report they would get today; the command worked after all 1,189 loads measured. *Where:* Decision 3
   and the source of Decision 7; S6 and S9; the cases under *Fixtures* with a `go` that fails, prints different lists,
   has no `GOFIPS140` or changes it between two loads; *Consequences*, the new refusals.
6. **GOFIPS140 is recorded in this record.** The owner first chose not to record it at all, and chose this after a
   review found the published case and reported that `go env -json` gives the setting reliably. The owner's terms: it
   is recorded, it is shown in full on the screen, and a run that cannot obtain it exits 2 with no result. So with a Go
   command whose `go env -json` has no `GOFIPS140`, every run that analyses a target exits 2, where today it can give a
   result (*inferred*; no such Go command was run). *Where:* *Context*; Decision 7; *How the sources were chosen*; S1
   to S7 and S9; the amendments; *Fixtures*; *Reach*; *Alternatives rejected*; *Consequences*.
7. **DepMag records the name given to GOFIPS140, the value `go env -json` reports, and not the version it stands for.**
   With Go 1.26.3, 1.26.8 and 1.27.1, `certified`, `v1.0.0` and `v1.0.0-c2097c7c` are one version, `inprocess` and
   `v1.26.0` another, and `off` and `latest` both mean no frozen version (*measured*). Two reports of one build, one
   made with `certified` and one with `v1.0.0`, are refused by the checker, exit 2, and so are `off` and `latest`
   (*measured*); one of the two has to be made again with the other's spelling. With two Go versions the same name can
   stand for two frozen versions: `inprocess` is `v1.26.0` in Go 1.27.1 and `v1.26.0-cd900eea` in Go 1.27.5 (*by
   reading* their files). The checker then compares the two reports, and GOFIPS140 adds no warning of its own. *Where:*
   Decision 7; S2's second rule, S3's second paragraph and S6's second paragraph, with no command added to its block;
   *How the sources were chosen*, the part on GOFIPS140; *Fixtures*, every row and reader case that gives a value of
   `gofips140`; *Reach*, the value the tests insert; *Alternatives rejected*, 7 and the tag beside the value;
   *Consequences*, the sentences on spellings and on one name under two toolchains, the length of the line and the
   cost.
