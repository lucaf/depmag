# ADR-0015 — What a run does when its result or its warning cannot be written

**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text
**Date:** 2026-12-23

This record proposes specification text and appended amendments to ADR-0008,
ADR-0011 and ADR-0014. It applies none of them. Every line cited is at
`d18b1d0` (`d18b1d0e08d400bf2bcb4e062488790f8d393278`). It concerns the
`depmag` command only, not the corpus checkers.

*Note added on acceptance, 2026-12-24.* The owner accepted this record as
proposed at `7dde5ceec02e66f419e13fc22daad9e9b0ebe2f8`, its nine points
included, with three corrections, none of them in the marked block. The
evidence row on the writes from `impact.go:101` to `who.go:304` names R2
beside R4. No case of R4 may be dropped, where the record allowed a cut.
R7(e) runs its error cases with a Unix stream socket whose peer has gone as
well as with the pipe; the evidence below is from before that correction,
with the pipe alone. The commit that sets this status applies S1 to S4 and
A1 to A3, amends the three status lines, and updates the specification
citations S1 to S4 move in the enforced records. "It applies none of them"
above, and what is said below of the acceptance as still to come, describe
the record as proposed. The implementation and R1 to R7 are not in that
commit: they are the implementation candidate's.

## Decision question

When standard output does not take a run's result in full, or standard error
does not take §2.2.1's warning, what is the run's exit code, and what is the
part that was written?

## Context

`DEFECTS.md` D73 files the defect. The specification does not answer it:

- §2.2.1 says "a run that exits 0 writes one warning to standard error"
  (`spec/depmag_spec.md:238`), and "a run that exits 2 writes no warning"
  (`:267`). It does not say what happens if the warning cannot be written.
- §9.4 says "an error message is what a run that exits 2 writes to standard
  error, which is all it prints (§9)" (`spec/depmag_spec.md:2760`). A run
  that wrote part of its result and then exits 2 has printed more.
- §8.4 says "A run that exits 2 writes none, so no document holds a partial or
  unbalanced result." (`spec/depmag_spec.md:2352-2353`).
- §6.1 gives two codes, "0  analysis completed" and "2  analysis or
  configuration error" (`spec/depmag_spec.md:1563-1564`). Where only the write
  failed, the analysis completed, and the error is of neither kind.

The warning is written after the result, because "whether the run exits 0 is
not known before" (`docs/decisions/ADR-0014-unapplied-goflags-warning.md:485`).
So when it is found that the warning cannot be written, the result is out.

### Measured

A binary built from `d18b1d0`, go1.27.1, darwin/arm64, in
`internal/collect/testdata/testmodes`, `GOENV=off`, `GOWORK=off`; `surface
./app`, and `impact` and `who --module` of `corp.example/aaa`, each as text
and with `--json`. Each row holds for all three commands.

| What fails | As text | With `--json` |
|---|---|---|
| standard output refuses every write (`1</dev/null`) | exit 0, standard error empty | exit 2, `depmag: write /dev/stdout: bad file descriptor` |
| standard output is a file that takes 1 byte, 600 bytes or all but the last byte (`RLIMIT_FSIZE`), under `GOFLAGS=-test` | exit 0, that beginning of the screen in the file, and the warning about `-test` as if nothing had failed | exit 2, `depmag: write /dev/stdout: file too large`, no warning, and that beginning of the document in the file |
| the same file takes exactly the whole result | exit 0, complete, and the warning | the same |
| standard error refuses the warning (`2</dev/null`) | exit 0, the result complete | the same |
| standard error is a file that takes 20 bytes | exit 0, the result complete, `depmag: warning: GOF` | the same |
| standard output and standard error both refuse | exit 0 | exit 2 |
| standard output is a pipe whose reader has gone | ended by SIGPIPE | the same |
| standard error is a pipe whose reader has gone, under `GOFLAGS=-test` | the result complete, then ended by SIGPIPE | the same |
| standard output closed at the start (`>&-`) | exit 0 | the same |

- **A partial document can be valid JSON.** Cut before its last byte, the
  newline, each of the three documents still parses, and the run exits 2. The
  exit code tells it from a result; the bytes do not.
- **A lost warning can end the run by a signal.** Go raises SIGPIPE when a
  write to standard output or standard error meets a pipe with no reader
  (`epipecheck`, `os/file_unix.go`, read in go1.27.1). A shell shows that as
  status 141, although the result was written in full. The parent having set
  SIGPIPE to ignored did not change it.
- **A lost error message can too.** A run that exits 2 for another reason, a
  target that matches nothing, still exits 2 where standard error refuses its
  message (`2</dev/null`), but is ended by SIGPIPE where standard error is a
  pipe whose reader has gone. So are an unknown command, `impact` on a
  subject that is not reachable, and the `--json` runs of the first row.
- **The signal follows the error, not the descriptor.** A Unix stream socket
  whose peer has gone gives `EPIPE`, and ends `surface ./app` by SIGPIPE like
  the pipe, on either stream. A Unix datagram socket on standard output gives
  "connection reset by peer" and no signal: the run exits 0 as text and 2 with
  `--json`.

`--json` encodes the whole document and then makes one write
(`writeDocument`, `internal/report/document.go`). The screens are written
piece by piece, and no error of those writes is read.

**Not measured:** a disk that is really full, and Linux. The file size limit
gives the same shape, a write that takes part and then fails.

## Minimal counterexample or motivating case

```text
depmag surface ./app > report.txt      the file takes 600 of 1274 bytes

today:  exit 0, report.txt ends in the middle of the screen, nothing says so
```

## Decision

The owner's direction of 2026-12-23, *relayed* in this candidate's brief, is:

- a result that cannot be written in full exits 2, as text and with `--json`,
  also where the write fails after part of it was written;
- a warning that cannot be written does not change the exit status of a run
  whose result was written in full: the run exits 0, the result stays valid,
  and the warning is lost. Delivery of the warning is best-effort.

It is not an acceptance of this record. What the items below add to it, or
except from it, is this draft's, and *Points for the owner* lists each.

1. **A result that cannot be written in full exits 2**, as text and with
   `--json`, also where the write fails after part of it was written. Standard
   error then holds an error message, and no warning. The message begins
   `depmag: ` and holds the error the write gave; its other words, and its
   number of lines, are open.
2. **A warning that cannot be written does not change the exit code** of a
   run whose result was written in full. The run exits 0, the result stays
   valid, and the warning is lost, whole or in part. DepMag tries once and
   reports the loss nowhere.
3. **What was written before the failure is not a result**, neither a screen
   nor a document, even where it parses as JSON. DepMag writes nothing more to
   standard output after a write to it has failed, so what is there is a
   beginning of what it would have written and never one with a hole.
4. **An error message that cannot be written does not change the exit code**
   either: a run that exits 2 for any reason still does.
5. **A pipe whose reader has gone.** On standard error it is one more way to
   lose what is written there, so items 2 and 4 hold: the run exits 0 or 2,
   where today SIGPIPE ends it. On standard output SIGPIPE ends the run, as
   today; D73 says of this case that it "is not this defect". What decides is
   the error, not the kind of descriptor: SIGPIPE follows a write to standard
   output that the system answers with a broken pipe (`EPIPE`). Any other
   error is item 1's.
6. **"Written in full"** means that standard output accepted every byte without
   reporting an error. `/dev/null`, or a standard output closed at the start,
   accepts and discards the result, and the run exits 0 as today. A failure
   the system reports only later, after the last write, is not detected.

## Alternatives considered

### Exit 2 for a lost warning
The result is already on standard output, so a run that exits 2 would have
printed more than its error message, against `spec/depmag_spec.md:2760`; with
`--json` a complete document would stand beside exit 2, against `:2352-2353`.
A caller would throw away a correct result because of a warning about it.

### Write the warning before the result
A lost warning could then exit 2 with nothing on standard output, which keeps
`spec/depmag_spec.md:2760`. But an entry DepMag dropped would then cost the
user the result, against "Standard output is the same as without those
entries" (`:265`). And another case breaks: the warning is written, and then
the result fails. That run exits 2 and has written a warning, against "a
run that exits 2 writes no warning" (`spec/depmag_spec.md:267`), and its
standard error is no longer that of the run without the dropped entry, which
ADR-0014's W5 requires. No order of the two writes avoids both cases.

### Exit 2 only where nothing was written
A partial result would exit 0. That is the more harmful half of D73: a
truncated screen looks like a finished one.

### A third exit code
It would tell "not analysed" from "analysed and not written". §6.1 has two
codes, `--json` already exits 2 for this, and the error message says which.

### Test standard output before writing
A descriptor that takes a first byte can refuse a later one, so the test
settles nothing.

### Report the lost warning on standard output
Against "Standard output is the same as without those entries"
(`spec/depmag_spec.md:265`).

### Leave it, and document it
What ships (`docs/USER-MANUAL.md`, "Two defects you can meet"). A script that
reads the exit code takes a truncated screen for a complete one.

## Consequences

### Positive
- Exit 0 means the same in both formats: the analysis completed and standard
  output took the whole result.
- A lost warning never costs the user a correct result.

### Negative / tradeoffs
- A lost warning is not reported anywhere. A caller that needs it must keep
  standard error.
- A run that exits 2 can leave bytes on standard output. A caller must read
  the exit code before the output, JSON included.
- `2` covers one more cause. Only the error message tells them apart, and
  where standard error does not take it, nothing does.

### Compatibility / migration
A text run whose output is cut or refused exits 2 instead of 0. With
`--json` that is so already. In both formats, a run whose standard error is a
pipe with no reader exits 0 or 2 instead of being ended by SIGPIPE. Where both
streams work, no byte changes.

## Specification impact

- §6.1, `spec/depmag_spec.md:1563-1567`: the exit codes. S1.
- §2.2.1, `spec/depmag_spec.md:238-239` and `:266-267`: the warning. S2.
- §8.4, `spec/depmag_spec.md:2352-2353`: a partial document. S3.
- §9.4, `spec/depmag_spec.md:2760`: what a run that exits 2 prints. S4.

### Proposed specification text

The text between the markers is hashed with:

```sh
sed -n '/^<!-- BEGIN ADR-0015 PROPOSED TEXT -->$/,/^<!-- END ADR-0015 PROPOSED TEXT -->$/p' \
  docs/decisions/ADR-0015-output-that-cannot-be-written.md | shasum -a 256
```

<!-- BEGIN ADR-0015 PROPOSED TEXT -->

**S1. §6.1, the exit codes, lines 1563-1567.** The first two lines are inside
the code block.

*Current*:

> `0  analysis completed`
>
> `2  analysis or configuration error`
>
> DepMag issues no verdicts, so it has no failure exit code.

*Proposed*:

> `0  analysis completed, and its result written in full`
>
> `2  analysis or configuration error, or standard output could not be written in full`
>
> DepMag issues no verdicts, so it has no failure exit code.
>
> A result is written in full when standard output accepted every byte of it
> without reporting an error. Where it did not, what was written is not a
> result, and the run exits 2, as text and with `--json`, also where part was
> already written: standard error holds a message that begins `depmag: ` and
> gives the error of the write, and DepMag writes nothing more to standard
> output. A write to standard output that the system answers with a broken
> pipe (`EPIPE`), as it does for a pipe whose reader has gone, ends the run by
> SIGPIPE instead, and then there is no exit code. Failing to write to standard
> error, with a broken pipe or any other error, does not change the exit code:
> a run that exits 2 does so also where its error message is lost, and
> §2.2.1's warning is no part of the result.

**S2. §2.2.1, the warning, lines 238-239 and 266-267.** Two
replacements; the rest of the rule is unchanged.

*Current*, its opening: "a run that exits 0 writes one warning to standard
error, one line beginning `depmag: warning:`, when"

*Proposed*: "a run that exits 0 writes one warning to standard error, as far
as standard error takes it (below), one line beginning `depmag: warning:`,
when"

*Current*, its end: "A run that exits 0 with no such entry writes nothing to
standard error, and a run that exits 2 writes no warning;"

*Proposed*: "A run that exits 0 with no such entry writes nothing to standard
error, and a run that exits 2 writes no warning. The warning is written once,
after the result was written in full (§6.1), and its delivery is best-effort:
where standard error does not take it, whole or in part, with a broken pipe or
any other error, the run still exits 0, its result stands, and DepMag reports
the loss nowhere;"

**S3. §8.4, lines 2352-2353.**

*Current*: "`--json` writes one document, and only when the command exits 0. A
run that exits 2 writes none, so no document holds a partial or unbalanced
result."

*Proposed*: "`--json` writes one document, and only when the command exits 0.
A run that exits 2 writes none, so no document holds a partial or unbalanced
result. Where the run exits 2 because standard output did not take the
document in full (§6.1), the bytes it did take are not a document, even where
they parse as JSON: the exit code tells the two apart, and the bytes need
not."

**S4. §9.4, within line 2760.**

*Current*: "an error message is what a run that exits 2 writes to standard
error, which is all it prints (§9)."

*Proposed*: "an error message is what a run that exits 2 writes to standard
error, which is all it prints (§9), except where it exits 2 because standard
output could not be written in full (§6.1). What standard output took is then
the beginning of what it would have printed, is neither a result nor an error
message, and shows none of the paths that a result never shows."

<!-- END ADR-0015 PROPOSED TEXT -->

S1, S2 and S3 add lines, so unpinned citations of the specification below
line 238 move. *Measured* by applying S1 to S4 to a scratch clone:
`TestSpecificationCitationsAreTrue` (`internal/docs`) then reports some 265
problems in the five enforced records; the number depends on how the text is
wrapped. The acceptance patch updates them.

## Existing promises this touches

### Amended

| Promise | Where | Amendment |
|---|---|---|
| The two exit codes | `spec/depmag_spec.md:1563-1564` | S1 |
| A run that exits 0 writes the warning | `spec/depmag_spec.md:238` | S2 |
| A run that exits 2 writes no document | `spec/depmag_spec.md:2352-2353` | S3 |
| Its error message is all that a run that exits 2 prints | `spec/depmag_spec.md:2760` | S4 |
| "an exit of 2 is an analysis error", and "E7's requirement applies to every exit of 2" | `docs/decisions/ADR-0008-who-all-paths.md:452-453` and `:466`, D9 | A1 |
| An error message "is all that a run exiting 2 prints", in these words or near ones | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:247`, D1; N1, `:968`; and `:1485-1486` | A2 |
| "A run that exits 0 writes one warning" | `docs/decisions/ADR-0014-unapplied-goflags-warning.md:67`, decision 1 | A3 |
| "a text screen whose standard output refuses the write exits 0, which this record does not change" | `docs/decisions/ADR-0014-unapplied-goflags-warning.md:426-428` | A3 |

Each amendment is a section appended to its record, so no line of it moves.
Each record's status line, line 3 of all three, gains at its end, in place:
`; **Amended:** <date> by ADR-0015 (the section "Amended by ADR-0015")`.

**A1, appended to ADR-0008:**

> ## Amended by ADR-0015
>
> D9 says that "an exit of 2 is an analysis error". It is also the exit of a
> run whose standard output could not be written in full: ADR-0015 amends
> §6.1's exit codes, which D9 left as they were. D9 also says that E7's
> requirement, that a run that exits 2 writes no document, applies to every
> exit of 2. Where the run exits 2 because standard output did not take the
> document in full, standard output can hold a beginning of it, which is not
> a document (§8.4). The rest of D9 is unchanged: enumeration still completes
> before any byte is written.

**A2, appended to ADR-0011:**

> ## Amended by ADR-0015
>
> D1, N1 and the section above say that an error message is all that a run
> that exits 2 prints. A run that exits 2 because standard output could not be
> written in full can also have written a beginning of what it would have
> printed. That is neither a result nor an error message, and it shows none of
> the paths that a result never shows. What a result and an error message may
> show is unchanged.

**A3, appended to ADR-0014:**

> ## Amended by ADR-0015
>
> Decision 1's warning is best-effort: where standard error does not take it,
> whole or in part, a run whose result was written in full still exits 0. A
> text screen that standard output does not take in full now exits 2, as a
> document already did, so W5's write arm holds as text too. The rest of the
> decision is unchanged, that a run that exits 2 writes no warning among it.

### Read and found to hold

| Promise | Where | Why it holds |
|---|---|---|
| A failed load "exits 2 with no result" | `spec/depmag_spec.md:2569` | It ends before anything is written, as does every refusal of §§2.1, 9.1.1 and 9.4 |
| §11's "exits 2 with no result and nothing on standard output" | `spec/depmag_spec.md:3055` | The same |
| A run that fails §3.4's assertion "writes no document" | `spec/depmag_spec.md:2479` | The assertion precedes the write |
| "Standard output is the same as without those entries" | `spec/depmag_spec.md:265` | A failed write depends on standard output, not on `GOFLAGS` |
| Every result carries its target and context | `spec/depmag_spec.md:1981-1984`, `:3684` | What was written before a failure is not a result |
| "A run that exits 2 has no result and, with `--json`, writes no document" | `docs/decisions/ADR-0010-producer-identification.md:1365-1366` | It holds of a failed write too: S1 says that what was written is not a result, S3 that it is not a document |
| "Termination by an external signal is not an ordinary DepMag exit status." | `docs/decisions/ADR-0008-who-all-paths.md:470` | S1 gives a run ended by SIGPIPE no exit code. That bullet speaks of a termination the program cannot catch; this one it could, and item 5 chooses not to on standard output |
| ADR-0013's order rule, which quotes ADR-0008 and ADR-0010 | `docs/decisions/ADR-0013-outside-target-naming.md:2825-2831` | Its check still runs before any write |
| "Write the warning in `cmd/depmag` only after the renderer has succeeded" | `docs/decisions/ADR-0014-unapplied-goflags-warning.md:484` | S2 states it as a rule |
| §2.2.1's warning names `-pgo` in "a run that exits 0" | `docs/decisions/ADR-0006-package-loads-without-pgo.md:237` | It says what the warning says, which is unchanged; whether it arrives is S2's |

The remaining Accepted ADRs, 0001 to 0005, 0007, 0009, 0012, were searched by
pattern for "exit", "standard output", "standard error", "stdout", "stderr"
and "no document", and not reread whole. No hit speaks of a write that fails.

### Other documents

They change with the implementation: `docs/USER-MANUAL.md` (*Exit codes* and
*Two defects you can meet*), `docs/ARCHITECTURE.md` (its account of a refusal
or failure), and the comment on W5's test in
`cmd/depmag/goflagswarning_test.go`. `docs/RELEASE-NOTES-v0.2.0.md` describes
`v0.2.0` and stays true of it. `DEFECTS.md` D73 is closed by the owner.

## Required fixtures

Existing fixtures suffice but for one that the test makes, and no golden file
changes. Every case runs under
ADR-0014's environment control, and on testmodes with target `./app` unless it
says otherwise. **The ten runs** are `surface`; `impact` and `who --module` of
`corp.example/aaa`; `who --packages --all-paths --module` of it; and `who
--module` of `example.com/tm`, which is not third-party; each as text and with
`--json`.

**The 28 further screens** have the parts that the ten do not print, such as
configuration, findings, local modules and the test-only projection. All are
text. `GOWORK` is `off` for testmodes in the ten, and unset for these; those
that need one have the flag named beside `-test` in `GOFLAGS`:

| Fixture | Runs |
|---|---|
| `cfgroot` | `surface ./...` |
| `impactlocal/app` | `surface ./...`; `impact ./... corp.example/x`; `who --all-paths --module ./... corp.example/x` |
| `classified/app` | `surface --tests=only ./...`; `who --all-paths --module ./... example.com/cl/tools` |
| `pgowork/app` | `surface --tests=only ./...` |
| `wsvendor/app` | `who --all-paths --module ./... example.com/wsv/app` |
| `nested` | `who --all-paths --module ./... corp.example/r` |
| `ownedvariant/app` | `surface ./...` |
| `onlysurvive` | `who --all-paths --module ./app corp.example/m` |
| `localboundary/app` | `impact ./... corp.example/e` |
| `testmodes` | `who --tests=only --module ./app corp.example/aaa`, and of `corp.example/tdep`; `who --tests=only --packages --package ./app corp.example/tdep`; `impact --tests=only ./... corp.example/both`; `surface --tags=zq ./app` |
| `deadf0` | `impact --tests=only ./... corp.example/s` |
| `replacemodule` | `who --tests=only --module ./... example.com/a`; `who --tests=only --packages --package ./... example.com/a` |
| `ownerless/app` | `who --packages --module ./cmd/app corp.example/e` |
| `workoutside/app` | `surface ../../outsider/...` |
| `overlayplain` | `surface ./...`, `-overlay=ov.json` |
| `twotargets` | `surface ./cmd/alpha`, `-modfile=` a copy of its `go.mod` made outside the tree, with the line `toolchain go1.26.0` added |
| `mixedlocal` | `who ./cmd/app example.com/ml/tools` |
| `onlylocal/app` | `impact --tests=only ./lib corp.example/t` |
| `testmodes` | `who --tests=include --module ./app corp.example/aaa`, `-overlay=` a file made outside the tree that adds to the standard library's `testing` a file importing `corp.example/aaa` |
| a copy of `testmodes` made by the test, with eleven packages under `many/` that import `corp.example/aaa` | `impact ./many/... corp.example/aaa` |

The toolchain line must differ from the running toolchain and be no newer; the
oldest that CI runs is go1.26.3.

*Measured* by coverage, `internal/report` has 168 blocks of code that call
`Fprint*`, `para`, `table` or `Write`. The ten and the 28 reach 146. Of the
other 22, 13 write to memory, 7 are in `Summary` and `classCounts`, which only
tests reach, and 2 write to a screen. *Inferred* from reading `d18b1d0`, no
run reaches those: `scope.go:91` needs two absolute paths with no relative
path between them, which no supported host has, and `impact.go:250` needs a
direct root whose own reach holds no external module, though the root itself
is external.

R1 to R6 go through `run()` with a writer that takes the first *n* bytes it is
given and refuses what crosses them. **The full result** is standard output of
the same run with both streams working. R7 runs the built program, because
R1 to R6 do not see what `main` does with its descriptors. Each case asserts
that the effective `GOFLAGS` is the one it sets, `-test` included: otherwise
"no warning" could hold for want of anything to warn about.

**The failure message** is a standard error that begins `depmag: `, holds the
error the write gave, and has no line that begins `depmag: warning:`.

| Case | Setup | Expected | At `d18b1d0` |
|---|---|---|---|
| R1, a refused write | the ten runs, standard output takes 0 bytes, `GOFLAGS` empty and `-test` | exit 2; standard output empty; the failure message | text fails, `--json` passes |
| R2, a partial write | the ten, `-test`; standard output takes 1 byte, half, and all but the last byte, where a document still parses; the 28 further screens, the same; and the ten where it takes every byte of each write and still reports an error | exit 2; the failure message; where it took a part, standard output exactly that beginning; where it took every byte with an error, exactly the first write | text fails, `--json` passes |
| R3, the nearest counterexample of R1 and R2 | the ten, `-test`; standard output takes exactly the length of the full result, and refuses any further write, an empty one included | exit 0; the full result; exactly the warning | passes |
| R4, a write fails and later ones would succeed | the ten and the 28 further screens, `-test`; standard output takes nothing, and in a second run half, of the *k*-th write it is given, fails it, and takes every other write whole; for each *k* from 1 until a run makes fewer writes | exit 2; exactly what was taken up to the failure, which begins the full result; the failure message. Where no write failed: exit 0 and the full result | text fails, `--json` passes |
| R5, a lost warning, the counterexample of R1 and R2 on the other stream | the ten, `-test`; standard error takes 0 bytes and 20, and each again recovering afterwards | exit 0; the full result; standard error exactly the first 0 or 20 bytes of the warning | passes |
| R6, a lost error message | the ten, standard output takes 0 bytes and standard error 0, and 5; and `surface ./nosuch` with standard error taking 0 | exit 2; standard output empty; standard error at most those bytes | the text runs of the ten fail |
| R7, the built program (Unix) | the ten, `-test`, unless said: (a) standard output a descriptor open for reading only; (b) standard error such a descriptor; (c) standard error a pipe whose reader has gone, and a Unix stream socket whose peer has gone; (d) standard output such a pipe, and a Unix stream socket whose peer has gone; (e) with each of two standard errors, the pipe and the socket of (c): standard output as in (a), and twelve other runs that exit 2: no command, an unknown one, `-json` in place of one, `who` with both `--module` and `--package`, `surface` with no target, with `-h`, with an unknown flag, and with a flag after the target, `impact` with no subject, `surface ./nosuch`, and `impact` and `who` of `corp.example/tdep`; (f) standard output a file with room for 1 byte, half, all but the last byte, and exactly the full result; (g) standard output `/dev/null` open for writing, the counterexample of (a); (h) standard output closed at the start | (a) exit 2 and the failure message; (b), (c) exit 0 and the full result; (d) ended by SIGPIPE, standard error empty; (e) exit 2; (f) as R2 for the first three and as R3 for the last; (g), (h) exit 0 and exactly the warning | (a) and (f) fail as text; (c) and (e) fail; (b), (d), (g), (h) pass |

For (f), the test binary runs itself again, lowers its own `RLIMIT_FSIZE` to a
round size far above what the Go commands DepMag starts write, and becomes
depmag; the file is a sparse one that ends *n* bytes below that size.

R4 asks nothing of how many writes a run makes. One that renders first and
writes once needs three runs for each command. R7 needs a build tag: it uses
Unix descriptors and signals, and §15.1 supports no other host. With such an
implementation R1 to R7 took about 100 seconds of test time on the author's
machine, other work running beside them. One that writes piece by piece needs
two runs for each write, and took about 20 minutes. Added to the 12
minutes that `cmd/depmag` takes today, that is more than the 30 minutes
`make check` allows a package. Even so, no case may be dropped.

W5's write arm (`cmd/depmag/goflagswarning_test.go`) gains its three text
runs.

**Evidence.** *Measured* by the author on 2026-12-23 and 24, go1.27.1 darwin/arm64;
neither the prototypes nor the tests are part of this candidate. R1 to R7 were
written as Go tests. Five builds of the Decision pass all of them: one renders
the result in memory and writes it once, one passes each write through and
stops at the first error, one does so through a small buffer, one words the
error message otherwise, and one adds a second line to it. Each wrong
implementation below was built and fails the cases named.

| Wrong implementation | Fails |
|---|---|
| `d18b1d0`, unchanged | R1, R2, R4, R6, R7(a, c, e, f) |
| repairs `surface` only | R1, R2, R4, R6, R7(a, e, f) |
| exits 2 only where nothing was written | R2, R4, R7(f) |
| accepts a result short of its last byte | R2, R7(f) |
| reads only the last write's error | R2, R4 |
| goes on writing after a failed write | R2, R4 |
| reads no error of the writes in `scope` and `buildContext` | R4 |
| reads no error of the writes in `assertions`, `findings`, `configuration`, `localBucket`, `emptyTable` and `projectionNote` | R2, R4 |
| reads no error of the writes in 28 blocks: those the first twelve further screens do not reach | R2, R4 |
| reads no error of the writes at `impact.go:101`, `:221` and `:250`, `scope.go:51` and `:91`, and `who.go:115`, `:266` and `:304` | R2, R4 |
| reads the count of bytes and not the error | R2 |
| writes on after a write that took every byte and gave an error | R2 |
| tries the rest of the result a second time | R4 |
| tries the result a second time only where nothing of it was taken | R4 |
| writes once more after the full result | R3, R4 |
| exits 2 without saying why | R1, R2, R4, R7(a, f) |
| exits 2 with a message that leaves out the error | R1, R2, R4, R7(a, f) |
| exits 2 with a message that does not begin `depmag: ` | R1, R2, R4, R7(a, f) |
| exits 2 and warns too | R1, R2, R4, R7(a, f) |
| writes the warning before the result | R1, R2, R4, R7(a, d, f) |
| exits 2 for a lost warning | R5, R7(b, c) |
| exits 2 for a warning written in part | R5 |
| tries the warning a second time | R5 |
| exits 0 where the result and its error message are both lost | R6, R7(e) |
| exits 0 where another error message is lost | R6, R7(e) |
| exits 0 where the error message is taken in part | R6 |
| `main` buffers standard output and drops the error of the last flush | R7(a, d, e, f) |
| `main` reports a failed write only where nothing was taken | R7(f) |
| `main` makes the write itself and does not read its count | R7(f) |
| leaves SIGPIPE to end a run whose standard error has no reader | R7(c, e) |
| ignores SIGPIPE for the warning only | R7(e) |
| ignores SIGPIPE everywhere but for a usage error | R7(e) |
| ignores SIGPIPE everywhere but for `-json` as the command and `--module` with `--package` | R7(e) |
| ignores SIGPIPE from the start | R7(d) |
| raises SIGPIPE for a pipe and not for a socket | R7(d) |
| ignores SIGPIPE only where standard error is a pipe | R7(c) |

## Implementation notes

- Render the whole result before the first write and write it once, as
  `writeDocument` does. A screen then cannot be left with a hole, and one
  error is all there is to read. Let the functions that write a screen take a
  `*bytes.Buffer` and not an `io.Writer`: no write in them can then fail, so
  none leaves an error unread, in the blocks no fixture reaches either.
- For R7(c) and (e), ignore SIGPIPE before the first write to standard error,
  whatever is written there. Nothing goes to standard output after it, so
  R7(d) is unchanged; ignoring it from the start changes R7(d).

## Points for the owner

The direction does not settle these. Each has this draft's proposal. Another
choice in points 1 to 7 changes the hashed text, which is then redrafted and
reviewed again; the points name where. In points 1 and 2 a pipe stands for
anything that gives `EPIPE`, a stream socket included.

1. **The warning's pipe has no reader** (items 2 and 5). Proposed: exit 0, as
   the direction reads literally. The other choice leaves today's SIGPIPE,
   status 141 in a shell for a complete result. S2, S1's last sentence and
   A3 then except this case, and R7(c) expects the signal.
2. **The error message's pipe has no reader, or refuses it** (items 4 and 5).
   Proposed: exit 2 in both cases. It is today's exit where the message is
   refused, and a change where the pipe has no reader. The other choice leaves
   SIGPIPE where the pipe has no reader. S1's last sentence then excepts that
   case, and R7(e) expects the signal. Points 1 and 2 can be decided
   differently; the same pipe then ends one run and not the other.
3. **The result's pipe has no reader** (item 5). Proposed: SIGPIPE, as D73
   scopes it, and for every write to standard output that gives `EPIPE`, which
   is Go's own rule. A stream socket whose peer has gone is then included,
   where D73 names only the pipe. This is an exception to the direction read
   literally, which would say exit 2 with an error message. If the owner
   chooses that, S1 loses its sentence on SIGPIPE, the ADR-0008 `:470` row
   falls, and R7(d) expects exit 2; `depmag … | head` could then print an
   error where it is silent now. If the owner keeps SIGPIPE for the pipe
   alone, S1's sentence, item 5 and R7(d)'s socket change.
4. **Nothing more is written after a failed write** (item 3). Proposed: yes.
   The other choice tries the rest again and exits 0 if standard output then
   takes it. S1 then loses "and DepMag writes nothing more to standard output"
   and the "without reporting an error" of its definition, item 6 changes with
   it, and so do R2 and R4. That the bytes already written are not a result,
   even where they parse as JSON, follows from exit 2 and §9.4's definition of
   a result.
5. **The error message** (item 1). Proposed: required, beginning `depmag: ` as
   the warning does and today's message, and holding the error the write gave,
   so that a full disk can be told from a closed descriptor; the other words
   and the number of lines open. `--json` prints `depmag: write /dev/stdout:
   …` today. The other choices are to fix the words, or to leave the prefix or
   the error out; S1 and the failure message of R1, R2, R4 and R7 then change.
   Words that say the output is incomplete would serve a user who finds a
   partial file, and the proposal allows them.
6. **One try, and no report of a lost warning; a warning written in part
   counts as lost** (item 2, S2). Proposed: so. S2 also makes a rule of
   ADR-0014's implementation note that the warning follows the result.
   Another choice changes S2 and R5.
7. **What "written in full" means** (item 6). Proposed: every byte accepted
   without an error, so `/dev/null` and a standard output closed at the start
   exit 0, as today. Exit 2 for the second would need a check before Go
   replaces the closed descriptor with `/dev/null`, which was not looked for.
   A failure reported only after the last write, as some network file systems
   do on close, is not detected, an exception to the direction read
   literally. Detecting it means closing or syncing standard output, which was
   not measured. Another choice changes S1's definition, and R7(g) or (h).
8. **§11.** Proposed: no row, as the owner chose for ADR-0014's warning.
9. **The status lines** of ADR-0008, ADR-0011 and ADR-0014, as given above.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`: S1 to S4, A1 to A3, the three
status lines and the index row's status, in one change. The implementation and
R1 to R7 follow it.
