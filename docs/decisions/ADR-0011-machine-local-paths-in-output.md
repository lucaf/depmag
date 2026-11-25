# ADR-0011 — Which paths output may show: results, error messages, typed text and targets

**Status:** Proposed
**Date:** 2026-11-26

Resolves **O8** in `PENDING-DECISIONS.md` on acceptance. It amends one
sentence of the Accepted ADR-0001 and proposes specification text; the owner
accepts this record and applies both. This record applies neither.

Every citation in this record without another pin is at `7d939d4`, the
commit this record was drafted against.

## The ruling

The owner's ruling on O8, 2026-11-25, quoted:

> Results never show your machine's folders. Error messages may. What you
> type comes back as you typed it, except targets, which are always shown
> relative.

This record turns the ruling into wording. It settles below the details the
ruling leaves to wording, and states each one as settled here, so that
acceptance accepts it or sends it back.

## Decision question

O8 asks two questions
(`docs/decisions/PENDING-DECISIONS.md`, O8's opening paragraph):

- how far "An absolute path never appears in output, on any path, success or
  failure." reaches (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:215`);
- what §9.4's "the path appears only in diagnostics" does, read as a
  permission or as a limit (`spec/depmag_spec.md:2588`, "A `replace` target
  outside the analysis root is displayed without a path in canonical output;
  the path appears only in diagnostics.").

The ruling answers both. The rule reaches results and not error messages,
and §9.4's clause is a permission.

## Context

The facts the ruling rests on, each with the line it is read from.

- **Paths DepMag finds are dropped at collection.** "`go list -json` reports
  Dir, Root, GoMod and Replace.Dir as absolute paths on this machine; they
  are dropped here and never travel further (spec §9.4)."
  (`internal/collect/collect.go:3–5`). §9.4 lists what canonical output
  excludes: "absolute package and module directories / GOROOT /
  module-cache paths / workspace absolute paths" (`spec/depmag_spec.md:2580–2583`).
- **A replace target outside the analysis root is shown without a path.**
  The sentence quoted above, `spec/depmag_spec.md:2588`; measured on both
  HOME runs as `[replace -> a directory outside the analysis root]` and
  `"path_withheld": true` (the first O8 measurements table, at `7129a06`).
- **A configuration is named by locator, and one outside the analysis root
  by digest.** "--config:<relative path, or the digest when outside the
  analysis root>" (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:212`).
- **Targets are re-based.** "An absolute pattern never reaches `target`."
  (within `spec/depmag_spec.md:2590`). A suggested command's target is
  written "relative to the directory the target was typed in"
  (within `spec/depmag_spec.md:2592`), the fix of `DEFECTS.md` D30.
- **A failed load produces no result.** "So on a non-zero exit DepMag reads
  none of the records `go list` printed on standard output, and exits 2 with
  no result." (`spec/depmag_spec.md:2407–2409`). Every exit-2 run measured
  under O8 wrote nothing to standard output, as the first O8 measurement
  paragraph and that of 2026-11-26 record.
- **Error messages carry paths today.** The first O8 table records, at
  `7129a06`, DepMag's own refusals wrapping an OS error
  (`reading alt.mod named in GOFLAGS: open <abs>/m/cmd/app/alt.mod`), the Go
  command's load errors (`stat <abs>/tt/nope.go`, `WORK=<gotmp>/go-build<n>`,
  `<GOROOT>/src/nosuchstd/pkg`), and DepMag's echo of a typed absolute
  pattern (`target matches no package: <abs>/m/nosuch/...`).
- **Typed text already comes back in a result.** At `33c0533`
  (`docs/decisions/PENDING-DECISIONS.md:2012–2014`): a configuration pattern
  `<abs>/cfgabs` under `declared_rules` and `findings.unmatched_rules`; a tag
  `tags: [<abs>/tagx]` and `"tags": ["<abs>/tagx"]`; a declared toolchain
  `"declared_toolchain": "go1.27.1-<abs>/tcx"`; each whole.
- **Typed text reaches a suggested command.** Measured at `7d939d4`
  (O8's paragraph of 2026-11-26): `who --tags=<abs>/tagx` prints, in its
  result, `depmag impact --goos=darwin --goarch=arm64 --cgo=1
  --tags=<abs>/tagx --tests=exclude ./cmd/app example.com/dep`; `impact`'s
  refusal prints the same command in its error message; `GOFLAGS=-tags=<abs>/tagx`
  gives byte-identical output. The source: "argv = append(argv,
  r.Context.Flags().Args()...)" (`internal/report/command.go:86`), whose
  flags are `goos`, `goarch`, `cgo`, `tags` and `tests`
  (`internal/buildctx/buildctx.go:413`). A declared toolchain reaches the
  build-context block and the document, and no command. The one
  path-shaped `toolchain` line measured in a go.mod was refused by the Go
  command before any record was read; that the spelling is the cause is an
  inference, as that paragraph says.
- **The completion criterion.** "no machine-local path or secret enters
  output or committed configuration;" (`GOVERNANCE.md:165`), read by the
  owner on 2026-10-07 "as excepting a filed or ruled path"
  (`docs/decisions/PENDING-DECISIONS.md:1881–1882`); `DEFECTS.md` D43
  records that reading and its grounds.

## Minimal counterexample or motivating case

One string, two treatments. In a module whose `replace` names
`<abs>/out/dep` and whose `--tags` names the same `<abs>/out/dep`:

```text
surface --tags=<abs>/out/dep ./cmd/app      (exit 0)
  tags: [<abs>/out/dep]                      shown: typed, not a path to DepMag
  example.com/dep  [replace -> a directory outside the analysis root]
                                             withheld: a path DepMag resolved
```

ADR-0001's sentence, read as covering all output, forbids the first line,
which the user typed and must recognise; read as covering results only, it
says nothing about the error messages that today carry such paths. Neither
reading states why the second line withholds what the first shows. The
ruling does: the difference is whether DepMag treats the bytes as a path.

## Decision

The ruling, as wording. D1 to D6 are settled here under it.

**D1. A result and an error message.** A *result* is what a run that exits
0 prints on standard output: the screen, or the document under `--json`,
with every suggested command in it. An *error message* is anything DepMag
writes to standard error, which is all that a run exiting 2 prints (§9's
"exits 2 with no result"). The ruling's "results" is the first and its
"error messages" the second. A refusal that follows a completed analysis,
such as `impact` on a subject that is not a direct root, exits 2 and is an
error message.

**D2. Your machine's folders.** Any path DepMag finds on disk or resolves to
a file or directory: package and module directories, GOROOT, the module
cache, the build cache and the Go command's work directory, a `replace`
target, the location of a configuration file, of a `-modfile` or of an
`-overlay`, the analysis root, the working directory, the home directory,
and a version-control repository's root. Whoever wrote the path, a value
DepMag resolves is one of these: `--config`, a `replace` directive and a
`GOFLAGS` `-modfile` or `-overlay` are typed and are still paths. A target
is the one exception, by the ruling's "except targets": it resolves to
packages on this machine and is still shown, relative, under D4.

- In a result such a path, a target apart, is never shown absolutely. Inside the analysis
  root it may be shown relative to it, as §9.4 and §2.2.1 already provide
  for a `replace` target, a configuration and a `-modfile` or `-overlay`.
  Outside the root it is not shown at all: a `replace` target is shown
  without a path, a configuration by its digest, and a `-modfile` or
  `-overlay` file by its digest with `rel_path` null. That supplies the
  premise `DEFECTS.md` D27 reports no sentence states for the last.
- In an error message such a path may be shown: whole, under the home
  directory as `~/…`, or rewritten by DepMag's sanitizer. The sanitizer is
  permitted and not required. No rule obliges it to rewrite a path, and
  none forbids the rewrites it makes today.
- Whether a rewrite leaves the message true is not a question of which paths
  may appear, and this record does not decide it: `DEFECTS.md` D34's
  `/private.`, and the module path rewritten to `"."` in O8's measurements of
  `33c0533` (the `modabs` rows), are questions of a message's truth.

**D3. What you type.** A value DepMag does not treat as a path: a build tag,
from `--tags` or from `GOFLAGS`; a configuration pattern; a toolchain name,
as a go.mod or go.work declares it; and a subject operand. It comes back with
its bytes unchanged, in a result and in a suggested command, whatever it
spells, an absolute path included. Where a value is one of a set, the set
keeps the order the record gives it: tags are recorded sorted, and each tag
keeps its bytes.

**D4. Targets.** In a result, `target` and every sentence that names it are
written against the analysis root (§9.4), and a suggested command's target
against the directory it was typed in (D30), wherever the command is
printed, in a result or in an error message. "Always shown relative"
includes a target outside the analysis root, written with a leading `..`
as `./../outsider/...` is today (measured at `33c0533`: `surface
../wsout/lib` from `ws` records `./../wsout/lib`). It includes a target
in one of D2's places, which D2 would otherwise keep out: a pattern typed
into the module cache records `./../modcache/corp.example/dep@v1.0.0/p`
(`DEFECTS.md` D1, measured at `74d42d9`), and that is what the ruling's
"always shown relative" gives. §9.4's list of what canonical output
excludes, "module-cache paths" among them, is read with this exception, and
N2 states it. That settles the question
§9.4 leaves open for such a pattern, for which "§4.6's withholding is
unavailable because `target` is part of result identity (§8.4)" (within
`spec/depmag_spec.md:2590`): it is shown, relative. The refusal of a pattern
whose rendering would climb to the filesystem root stays, since no relative
form that stops short of it exists.

**D5. A typed pattern quoted in an error message.** DepMag's echo of the Go
command's arguments (`go list -pgo=off -deps -json <abs>/m/...: …`) and its
no-match message (`target matches no package: <abs>/m/nosuch/...`) quote the
pattern as typed, before any target is rendered. They are error messages
showing a folder, which the ruling permits, and not a target in D4's sense.
D4's "targets" are the recorded `target` and a suggested command's target.
The ground is the ruling's own structure: "except targets" qualifies "What
you type comes back as you typed it", which governs where typed text comes
back, a result and a suggested command (D3), while an error message is
governed by "Error messages may". The owner's brief for this record
(relayed) glosses "targets" the same way, as `target` and the suggested
command (D30). Read the other way, as every appearance of a typed pattern
anywhere, two measured messages would become defects. Acceptance confirms
this reading or reverses it.

**D6. What stays as it is.** No implementation change follows from the
ruling. Every result measured under O8 meets D2 to D4 already, its
targets outside the analysis root under D4's exception. Every error
message measured meets D2 by permission, and every suggested command meets
D3 and D4. The tests that hold error messages free of a path stay, and pin
behaviour the ruling permits rather than requires: they are listed under
*Required fixtures*.

### The completion criterion

`GOVERNANCE.md:165` is unchanged. Under the owner's reading of 2026-10-07,
that it excepts "a filed or ruled path", the ruling is a ruling, and it
reaches every path D2 permits in an error message and every typed value D3
returns. A candidate whose output carries only those meets the criterion
without filing anything. A path DepMag found that reaches a result is a
defect under D2, and the reading still excepts it for completion once filed,
as before. The criterion's other half, committed configuration, is not
output, and the ruling does not reach it: committed records keep writing
such paths as `<abs>`.

What `DEFECTS.md` D43 should then say, for a later records candidate,
proposed and not applied here:

> *O8 answered, 2026-11-25 (ADR-0011).* ADR-0001's rule reaches results,
> not error messages. The paths this ruling passed through — `WORK=…`,
> repository roots, `-buildvcs=true`'s `main package is in repository …`,
> and D26's `stat <abs>/nope.go` — are permitted in an error message, so the
> candidate that fixed D31 is not in breach and this ruling needs no
> revisiting. They are now ruled paths under the criterion's reading above,
> not only filed ones. The reading itself is unchanged.

### ADR-0001's sentence

The owner's amendment replaces line 215 of
`docs/decisions/ADR-0001-ownership-configuration-discovery.md`,

> An absolute path never appears in output, on any path, success or failure.

with:

> A result never shows a path DepMag found or resolved on this machine absolutely, and shows one only relative to the analysis root and only where it lies inside it; an error message may show any (ADR-0011). Text the user wrote that DepMag does not treat as a path, such as a build tag or a configuration pattern, comes back as written. A target is always shown relative, wherever it lies (§9.4).

It replaces line 207,

> Diagnostics name a configuration by locator, never by directory:

with:

> Diagnostics name a configuration by locator, never by directory, though an error the operating system reports about the file may show its path (ADR-0011):

Both replacements are written as one line each, and the `**Amended:**`
entry, "; 2026-11-26 — the absolute-path rule's scope (ADR-0011)", is
appended to the end of line 7, so that no line of ADR-0001 moves and the
bare "line 367" and "lines 363-366" of its earlier amendment stay true. A
section is appended after the existing amendment:

> ## Amendment — the absolute-path rule's scope
>
> The rule at line 215 is replaced by its scope as the owner ruled it on
> 2026-11-25 (ADR-0011): results, not error messages. The previous amendment
> left that scope open, and whether §9.4's diagnostics clause permits or
> limits; ADR-0011 answers both, and the paragraph above stays as the record
> of what was open until then.

## Alternatives considered

### A — All output, as ADR-0001 is worded

Rejected by the ruling. It would make every error message measured under
O8 a defect, including the Go command's own text, which DepMag cannot
rewrite in general (`DEFECTS.md` D49), and a typed tag a defect in its own
result.

### B — Results only, every path-shaped string withheld

Rejected by the ruling's "What you type comes back as you typed it". It
would rewrite or withhold a tag or pattern the user must recognise, and a
suggested command whose tag were rewritten would analyse another build
context.

### C — "Targets" read as every appearance of a typed pattern

Not taken; see D5.

## Consequences

### Positive

- One test decides each string: does DepMag treat it as a path.
- O8 closes, and with it the entries that wait on it (below).
- No implementation change: the specification is brought to what DepMag
  does.

### Negative / tradeoffs

- An error message can show a machine's layout. A user who pastes one into
  a public report pastes the path. The ruling accepts that.
- A typed value that spells a private path is published by any result that
  carries it. The user typed it.
- The tests that hold error messages free of paths no longer guard a rule,
  so a change that loosens the sanitizer breaks a test that no specification
  sentence backs. They are kept as pins of present behaviour.

### Compatibility / migration

None. No output changes.

## Specification impact

The proposed text is the block below, N1 to N6. §4.6, §9.4 and §16 are
edited, and one §11 row. Nothing else in the specification is left inaccurate by the
ruling:

- §2.2.1's "recorded by identity (canonical relative path and content
  digest), never by absolute path (§9.4)" (`spec/depmag_spec.md:185–186`),
  §8's "Never absolute." (`spec/depmag_spec.md:1973`) and §8.4's "which §9.4
  keeps out of canonical output where it is absolute"
  (`spec/depmag_spec.md:2206–2207`) are about results and stay true;
- §8.4's "the Go command's load errors, whose text is not normalized
  (§9.4)" (`spec/depmag_spec.md:2382–2383`) stays true and gains its ground in N2;
- §9's "A failed load is not analysed." (`spec/depmag_spec.md:2403`) is the
  ground of D1's "a run that exits 2 prints no result" and is unchanged;
- the §11 rows at `spec/depmag_spec.md:2789` and `:2825` are about the
  document and stay true.

## Proposed normative text

The block below is the proposal's only normative text. Line numbers in its
*Current* excerpts are at `7d939d4`. It is extracted and hashed with:

```sh
sed -n '/^<!-- BEGIN ADR-0011 PROPOSED TEXT -->$/,/^<!-- END ADR-0011 PROPOSED TEXT -->$/p' \
  docs/decisions/ADR-0011-machine-local-paths-in-output.md | shasum -a 256
```

<!-- BEGIN ADR-0011 PROPOSED TEXT -->

**N1. §9.4, the `replace` sentence.**

*Current*, line 2588: "A `replace` target outside the analysis root is
displayed without a path in canonical output; the path appears only in
diagnostics."

*Proposed*: "A `replace` target outside the analysis root is displayed
without a path in canonical output; an error message may name it."

**N2. §9.4, a new paragraph after line 2588.**

*Proposed*: "A result is what a run that exits 0 prints on standard output,
the screen or the document, suggested commands included; an error message is
what DepMag writes to standard error, which is all a run that exits 2 prints
(§9). A result never shows a path DepMag found on disk or resolved, other than
a target: a package or module directory, GOROOT, the module cache, the Go command's build or
work directory, a `replace` target, the location of a configuration,
`-modfile` or `-overlay` file, the analysis root, the working directory, the
home directory or a repository root, whoever wrote it. Inside the analysis
root such a path may be shown relative to it, as this section and §2.2.1
provide; outside it, none is shown. An error message may show such a path,
whole or rewritten. A value DepMag does not treat as a path, such as a build
tag, a configuration pattern, a declared toolchain or a subject, is shown
with its bytes unchanged, in a result and in a suggested command, whatever it
spells. A target is always shown relative, as the next two paragraphs give it,
wherever it resolves, the module cache included; the list above is read
with that exception."

**N3. §9.4, the open question on a target outside the analysis root.**

*Current*, within line 2590: "One question is not settled here: a pattern
that resolves outside the analysis root, for which §4.6's withholding is
unavailable because `target` is part of result identity (§8.4). Re-basing
confines it to patterns outside the root: `../sibling/...` typed from a
workspace member is inside it and records `./sibling/...`. The refusal below
narrows it further. A pattern whose rendering would climb every directory of
the analysis root, and so name its directory from the filesystem root, is
refused, exit 2 with no result: a pattern whose only common ancestor with the
analysis root is `/` is refused, while a shorter climb such as
`./../outsider/...` still renders, and it is that case the open question
concerns."

*Proposed*: "A pattern that resolves outside the analysis root is rendered
the same way, with a leading `..`: §4.6's withholding is unavailable to it
because `target` is part of result identity (§8.4), and a target is always
shown relative. `../sibling/...` typed from a workspace member is inside the
root and records `./sibling/...`. A pattern whose rendering would climb every
directory of the analysis root, and so name its directory from the filesystem
root, is refused, exit 2 with no result: a pattern whose only common ancestor
with the analysis root is `/` is refused, while a shorter climb such as
`./../outsider/...` renders."

**N4. §9.4, the suggested command's paths.**

*Current*, within line 2592: "A suggested command carries no absolute path."

*Proposed*: "A suggested command carries no path DepMag found or
resolved, other than its target, written as follows; its build tags are written as the effective context records them, with each
tag's bytes as typed, even where a tag spells an absolute path."

**N5. §11 row and §16 principle 27.**

*Current*, line 2804: "| local replace outside the analysis root | ownership
inference | classified `local`, absolute path never emitted |"

*Proposed*: "| local replace outside the analysis root | ownership inference
| classified `local`; no result shows its path, in either format |"

*Current*, line 3522: "27. Canonical output contains no machine-local
paths."

*Proposed*: "27. No result shows a machine-local path, except a target,
which is always relative; text the user wrote that DepMag does not treat as a path is carried
as written (§9.4)."


**N6. §4.6, the locator sentence.**

*Current*, line 1118: "Diagnostics name a configuration by locator, never
by directory:"

*Proposed*: "Diagnostics name a configuration by locator, never by
directory, though an error the operating system reports about the file may
show its path (§9.4):"

<!-- END ADR-0011 PROPOSED TEXT -->

## Required fixtures

### The boundaries, and what pins each today

| Boundary | Pinned today by | Gap |
|---|---|---|
| a result shows no path DepMag found: screen and document | `TestNoMachineLocalPathsInOutput` (`internal/collect/collect_test.go:171`), `TestNoMachineLocalPathInADocument` (`internal/report/document_test.go:847`), the screens in `TestDiagnosticsCarryNoMachineLocalPath` (`cmd/depmag/main_test.go:80`) | no fixture puts a typed value spelling a path beside them, so a guard that strips every path-shaped string passes |
| a `replace` target outside the root is withheld | `TestALocalReplaceOutsideTheRootIsLocalAndItsPathIsNeverRendered` (`internal/report/figures_test.go:74`), `TestDirectoryReplacementShapes` (`internal/report/document_test.go:656`) | none |
| a configuration outside the root is named by digest | `TestAConfigOutsideTheAnalysisRootHasNoPathAndNoOwner` (`internal/collect/configrows_test.go:391`), `TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath` (`internal/collect/discoveryrows_test.go:128`) | none |
| a `-modfile` or `-overlay` outside the root has no path | `TestModfileAndOverlayIdentityIsEmitted` (`internal/report/document_test.go:1124`), `"rel_path": null` in the document; `TestGoflagsFilesFollowTheGoCommandAcrossLinks` (`internal/collect/goflags_test.go:424`), which wants an outside `-modfile`'s "digest and no path" | no screen assertion for an outside overlay |
| a tag comes back as typed, from `--tags` and from `GOFLAGS`, in a suggested command | `TestEveryPrintedCommandRunsAsPromised` (`cmd/depmag/printed_test.go:175`), contexts `--tags=gated` and `GOFLAGS=-tags=gated` | no tag spells a path |
| a configuration pattern comes back as typed | none found that asserts a pattern's bytes in `declared_rules` or `findings.unmatched_rules`; `internal/ownership/emission_test.go` checks an empty list and duplicates | a pattern's bytes, and a pattern that spells a path |
| a declared toolchain comes back as declared | `TestDeclaredDirectivesAreTheAnalysisRootFiles` (`internal/collect/rebase_test.go:69`) | no toolchain name spells a path; nothing asserts it is absent from a command |
| a target is relative in a result, and outside the root with `..` | `TestTargetIsTheMatchFormRebasedToTheAnalysisRoot` (`internal/collect/rebase_test.go:18`), `TestAnAbsoluteTargetIsRenderedAgainstTheAnalysisRoot` (`internal/collect/render_test.go:23`), `TestAnAbsoluteTargetReachesNoScreen` (`cmd/depmag/main_test.go:851`) | none |
| a target that climbs to `/` is refused | `TestNoTargetIsRecordedFromTheFilesystemRoot` (`internal/collect/rebase_test.go:206`) | none |
| a suggested command's target is relative to where it was typed | `TestAPrintedCommandRunsWhereItWasTyped` (`cmd/depmag/printed_test.go:555`) | none |
| a run that exits 2 prints no result | `TestZeroMatchExplainsTargetScoping` (`cmd/depmag/main_test.go:59`, "a failed analysis must not print a result") | not asserted for a refusal that carries a suggested command |
| an error message may show a folder | nothing, by design: a permission is not asserted | — |

Four tests pin more than the ruling requires, holding an error message
free of a path: `TestDiagnosticsCarryNoMachineLocalPath`
(`cmd/depmag/main_test.go:80`), `TestARefusedModfileNamesNoAbsolutePath`
(`internal/collect/goflags_test.go:192`), `TestErrorsAreSanitized`
(`internal/gotool/gotool_test.go:62`), and the exit-2 `who` case of
`TestAnAbsoluteTargetReachesNoScreen` (`cmd/depmag/main_test.go:851`), which
checks `out.String() + errb.String()`. They stay. The first's comment, "§9.4
applies to the failure path too." (`cmd/depmag/main_test.go:77`), makes the
attribution `DEFECTS.md` D66 files for `gotool.Error`'s comment, and is
false under N2; a records candidate adds it to D66.

### The fixture

One test, built at run time in `t.TempDir()` because its inputs must be
absolute, so nothing machine-local is committed. Call the temporary
directory `T`, and set HOME to `T`, with `GOCACHE`, `GOMODCACHE` and
`GOENV` kept at their values, as O8's method keeps them, so that the
sanitizer's home rewrite would reach every absolute string if it were
applied to a result.

```text
T/root/                    the analysis root, module example.com/o8b
  go.mod                   require example.com/dep v0.0.0, example.com/side v0.0.0
                           replace example.com/dep => T/out/dep      (absolute, outside)
                           replace example.com/side => T/out/side    (absolute, outside)
  .depmag.json             external ["example.com/dep"]; first_party ["T/out/side"]
  cmd/app/main.go          imports example.com/dep/x and example.com/side/s
T/out/dep/                 module example.com/dep, package x
T/out/side/                module example.com/side, package s
T/out/ov.json              {"Replace":{}}                            (outside the root)
T/rootw/                   T/root's files, plus go.work:
                           go 1.27 / toolchain <runtime version>-T/out/side / use .
```

`example.com/dep` is asserted external, so it is a direct root and `who`
and `impact` print commands for it. `example.com/side` is not asserted, so
it is an unclassified `local` module, the only kind whose screen line reads
`[replace -> a directory outside the analysis root]`. `T/out/side` is the
adversarial string: it is that `replace` target, which the user wrote in
go.mod and DepMag resolves, and it is also a configuration pattern, the tag
and the toolchain suffix, which DepMag does not resolve. One needle
separates the two roles. Each run is from `T/root/cmd`, with the target
typed as `T/root/cmd/app`:

1. `surface --json --tags=T/out/side` → exit 0; `target` `["./cmd/app"]`;
   `tags` `["T/out/side"]`; the pattern `T/out/side` in `declared_rules`
   and in `findings.unmatched_rules`; both replacements `"path_withheld":
   true`; `T` occurs in the document exactly three times, as those three
   values; and `~/` not at all.
2. The same without `--json` → exit 0; `tags: [T/out/side]`;
   `example.com/side  [replace -> a directory outside the analysis root]`;
   the pattern under `Findings`; `T` exactly twice, on the tag's line and the
   pattern's; and `~/` not at all.
3. `who --tags=T/out/side T/root/cmd/app example.com/dep` → exit 0; the
   suggested command is `depmag impact --goos=… --goarch=… --cgo=…
   --tags=T/out/side --tests=exclude ./app example.com/dep`: the tag
   absolute and verbatim, the target relative to `T/root/cmd`; and the
   command runs as printed.
4. `impact --tags=T/out/side T/root/cmd/app example.com/dep/x` → exit 2;
   nothing on standard output; standard error carries the same command,
   byte for byte.
5. Runs 1 to 4 with `GOFLAGS=-tags=T/out/side` and no `--tags` → output
   byte-identical to the same run with `--tags`.
6. `GOFLAGS=-overlay=T/out/ov.json surface --json`, and the same on the
   screen → exit 0; the overlay's `rel_path` null; `T/out/ov.json` on
   neither stream.
7. From `T/rootw/cmd`, `surface --json T/rootw/cmd/app` and `who
   T/rootw/cmd/app example.com/dep` → `declared_toolchain` `<runtime
   version>-T/out/side` verbatim; the suggested command's line carries no
   toolchain and no `T`.

Each run is a counterexample to one wrong rule. A guard that strips or
rewrites every absolute string fails 1 to 5 on the tag and the pattern. A
rule that shows what the user wrote, whether or not DepMag resolves it,
fails 1 and 2 on the `side` replacement, whose bytes the user wrote too; the
exact counts catch a leaked package directory below it. A sanitizer applied
to results fails 1 and 2 on `~/`. A command that drops the tag, or re-bases
it, fails 3 to 5. A recorded overlay path fails 6. A toolchain added to a
command fails 7. Run 4 also pins that a refusal carrying a command prints no
result. The fixture asserts nothing about a path in standard error: the
ruling permits one.

Measured on 2026-11-26 with the binary built from `7d939d4`, on a scratch
build of this layout with HOME set to `T` and the three Go settings kept
(not committed), on darwin/arm64: runs 1, 2, 3, 4, 6 and 7 print what they
state, the command run 3 prints exits 0 when run from `T/root/cmd`, and run
5 was made for runs 3 and 4 only, byte-identical. Runs 1 and 2 under
`GOFLAGS` were not made.

The `go.work` toolchain line needs a release toolchain, as
`TestDeclaredDirectivesAreTheAnalysisRootFiles` skips without one. A go.mod
toolchain line spelling a path is not in the fixture: the one measured was
refused by the Go command before DepMag read a record, by inference for its
spelling (O8's measurements of 2026-11-26).

## Defect entries whose status the ruling changes

For a later records candidate. Proposed, not applied: `DEFECTS.md` is not
edited here.

- **D1** (open): its last question, a target outside the analysis root, is
  answered by D4 and N3. The implementation renders it relative already, so
  it closes on N3's application with no implementation.
- **D26** (open, the leak half): not a defect under D2; closes with no
  implementation. The resolution half was fixed in `c4a7491`.
- **D27** (open): the read-error half is not a defect under D2 and N6. The
  blank-path half keeps its presentation question, now with its premise
  stated, by D2 and N2.
- **D49** (open): not a defect under D2, since nothing requires the
  sanitizer to rewrite more; closes with no implementation.
- **D66** (open): stays open, and is no longer blocked. The comment's claim
  is now false in substance as well as in attribution, and its repair may
  state that the failure path is permitted to show a path. The test comment
  above joins it.
- **D43**: its contingency on O8 resolves as proposed under *The completion
  criterion*; nothing else in it changes.
- **D31** (fixed): "revisitable when `PENDING-DECISIONS.md` O8 is settled"
  resolves: its echo of an absolute `-modfile` or `-overlay` is a permitted
  error message, and the decision stands.
- **D34** (open): stays open, as a question of the message's truth (D2). Its
  aside on the echoed absolute pattern, "D26's and O8's question", resolves
  under D5.
- **D45**, **D46** and **D47**: a refusal naming a `GOFLAGS` entry that holds
  an absolute path is a permitted error message; their O8 caveats resolve
  and their status does not change.
- **D62**: its note "this settles no other diagnostic-path question (O8)"
  resolves; status unchanged.
- **D25**, **D29** and **D30** are unchanged. N1 rewords the clause D25
  kept, and N4 the sentence D30's fix added.

In `PENDING-DECISIONS.md`, O8 moves to Resolved, citing this record.

## Implementation notes

None. No code changes. A records candidate applies the entries above after
acceptance.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`: N1 to N6, ADR-0001's amendment
and this record's status, in one commit, so that no session sees the
decision accepted without the specification that carries it (as ADR-0001
did: `docs/decisions/ADR-0001-ownership-configuration-discovery.md:390–392`).
