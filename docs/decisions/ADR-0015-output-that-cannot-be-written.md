# ADR-0015 — What a run does when its result or its warning cannot be written

**Status:** Proposed
**Date:** 2026-12-23

This record proposes specification text and appended amendments to ADR-0008,
ADR-0011 and ADR-0014. It applies none of them. Every line cited is at
`d18b1d0` (`d18b1d0e08d400bf2bcb4e062488790f8d393278`). It concerns the
`depmag` command only, not the corpus checkers.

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
- A run that exits 2 for another reason, a target that matches nothing, still
  exits 2 where its error message is refused.

`--json` encodes the whole document and then makes one write
(`writeDocument`, `internal/report/document.go`). The screens are written
piece by piece, and no error of those writes is read.

**Not measured:** a disk that is really full, Linux, and Windows. The file
size limit gives the same shape, a write that takes part and then fails.

## Minimal counterexample or motivating case

```text
depmag surface ./app > report.txt      the file takes 600 of 1274 bytes

today:  exit 0, report.txt ends in the middle of the screen, nothing says so
```

## Decision

Items 1 and 2 are the owner's direction of 2026-12-23, *relayed* in this
candidate's brief. They are not an acceptance of this record. Items 3 to 5 are
this draft's, and *Points for the owner* lists them.

1. **A result that cannot be written in full exits 2**, as text and with
   `--json`, also where the write fails after part of the result was written.
   Standard error then holds an error message that gives the failure, and no
   warning.
2. **A warning that cannot be written does not change the exit code** of a
   run whose result was written in full. The run exits 0, the result stays
   valid, and the warning is lost, whole or in part. Its delivery is
   best-effort: DepMag tries once and reports the loss nowhere.
3. **What was written before the failure is not a result.** It is neither a
   screen nor a document, even where it parses as JSON. DepMag writes nothing
   more to standard output after a write to it has failed, so what is there is
   a beginning of the result and never one with a hole.
4. **A pipe whose reader has gone.** On standard error it is one more way to
   lose the warning, so the run exits 0. On standard output the run is ended
   by SIGPIPE, as today, on systems that have that signal; D73 says of this
   case that it "is not this defect". ADR-0008 already holds that
   "Termination by an external signal is not an ordinary DepMag exit status."
   (`docs/decisions/ADR-0008-who-all-paths.md:470`).
5. **Unchanged.** A run that exits 2 for any reason still exits 2 where its
   error message is itself lost. A standard output that accepts and discards
   what it is given, `/dev/null` or one closed at the start, takes the result.
   "Written in full" means that standard output accepted every byte without
   reporting an error. A failure the system reports only later, after the last
   write, is not detected.

## Alternatives considered

### Exit 2 for a lost warning
The result is already on standard output, so a run that exits 2 would have
printed more than its error message, against `spec/depmag_spec.md:2760`; with
`--json` a complete document would stand beside exit 2, against `:2352-2353`.
A caller would throw away a correct result because of a warning about it.

### Write the warning before the result
A lost warning could then exit 2 with nothing on standard output, and no rule
broken. The case that breaks is the other one: the warning is written, and
then the result fails. That run exits 2 and has written a warning, against "a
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
- `2` covers one more cause. Only the error message tells them apart.

### Compatibility / migration
A text run whose output is cut or refused exits 2 instead of 0. With
`--json` nothing changes but the lost warning on a broken pipe. Where both
streams work, no byte changes.

## Specification impact

- §6.1, `spec/depmag_spec.md:1563-1567`: the exit codes. S1.
- §2.2.1, `spec/depmag_spec.md:238` and `:266-267`: the warning. S2.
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
> `2  analysis or configuration error, or a result not written in full`
>
> DepMag issues no verdicts, so it has no failure exit code.
>
> A result is written in full when standard output accepted every byte of it
> without reporting an error. Where it did not, the run exits 2, as text and
> with `--json`, also where part of the result was already written: standard
> error gives the failure, DepMag writes nothing more to standard output, and
> what standard output took is not a result. A pipe on standard output whose
> reader has gone ends the run by SIGPIPE instead, on a system that has that
> signal, and then there is no exit code. §2.2.1's warning is no part of the
> result, and failing to write it does not change the exit code.

**S2. §2.2.1, the warning, lines 238 and 266-267.** Two replacements; the rest
of the rule is unchanged.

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
where standard error does not take it, whole or in part, a pipe whose reader
has gone included, the run still exits 0, its result stands, and DepMag
reports the loss nowhere;"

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
output did not take its result in full (§6.1). What standard output took is
then a beginning of that result, is neither a result nor an error message, and
shows no path that a result does not show."

<!-- END ADR-0015 PROPOSED TEXT -->

S1, S2 and S3 add lines, so unpinned citations of the specification below
line 238 move. *Measured* by applying S1 to S4, wrapped at 78 columns, to a
scratch clone of `d18b1d0`: `TestSpecificationCitationsAreTrue`
(`internal/docs`) then reports 264 problems in the five enforced records. The
acceptance patch updates them.

## Existing promises this touches

### Amended

| Promise | Where | Amendment |
|---|---|---|
| The two exit codes | `spec/depmag_spec.md:1563-1564` | S1 |
| A run that exits 0 writes the warning | `spec/depmag_spec.md:238` | S2 |
| A run that exits 2 writes no document | `spec/depmag_spec.md:2352-2353` | S3 |
| Its error message is all that a run that exits 2 prints | `spec/depmag_spec.md:2760` | S4 |
| "E7's requirement applies to every exit of 2" | `docs/decisions/ADR-0008-who-all-paths.md:466`, D9 | A1 |
| An error message "is all that a run exiting 2 prints" | `docs/decisions/ADR-0011-machine-local-paths-in-output.md:247`, D1, and `:1485-1486` | A2 |
| "A run that exits 0 writes one warning" | `docs/decisions/ADR-0014-unapplied-goflags-warning.md:67`, decision 1 | A3 |
| "a text screen whose standard output refuses the write exits 0, which this record does not change" | `docs/decisions/ADR-0014-unapplied-goflags-warning.md:426-427` | A3 |

Each amendment is a section appended to its record, so no line of it moves.
Each record's status line, line 3 of all three, gains at its end, in place:
`; **Amended:** <date> by ADR-0015 (the section "Amended by ADR-0015")`.

**A1, appended to ADR-0008:**

> ## Amended by ADR-0015
>
> D9 says that E7's requirement, that a run that exits 2 writes no document,
> applies to every exit of 2. Where the run exits 2 because standard output
> did not take the document in full, standard output can hold a beginning of
> it, which is not a document (§8.4). The rest of D9 is unchanged:
> enumeration still completes before any byte is written.

**A2, appended to ADR-0011:**

> ## Amended by ADR-0015
>
> D1, N1 and the section above say that an error message is all that a run
> that exits 2 prints. A run that exits 2 because standard output did not
> take its result in full can also have written a beginning of that result.
> That is neither a result nor an error message, and it shows no path that a
> result does not show. What a result and an error message may show is
> unchanged.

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
| "A run that exits 2 has no result and, with `--json`, writes no document" | `docs/decisions/ADR-0010-producer-identification.md:1365-1366` | S3 keeps both |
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

Existing fixtures suffice, and no golden file changes. Every case runs on
testmodes with target `./app`, under ADR-0014's environment control. **The ten
runs** are `surface`; `impact` and `who --module` of `corp.example/aaa`; `who
--packages --all-paths --module` of it; and `who --module` of `example.com/tm`,
which is not third-party; each as text and with `--json`.

R1 to R6 go through `run()` with a writer that takes the first *n* bytes it is
given and refuses what crosses them. **The full result** is standard output of
the same run with both streams working. R7 runs the built program, because
R1 to R6 do not see what `main` does with its descriptors.

| Case | Setup | Expected | At `d18b1d0` |
|---|---|---|---|
| R1, a refused write | the ten runs, standard output takes 0 bytes, `GOFLAGS` empty and `-test` | exit 2; standard output empty; standard error exactly one line, `depmag: ` and the writer's error | text fails, `--json` passes |
| R2, a partial write | the ten, `-test`; standard output takes 1 byte, half, and all but the last byte, where a document still parses | exit 2; standard output exactly that beginning; standard error as in R1 | text fails, `--json` passes |
| R3, the nearest counterexample of R1 and R2 | the ten, `-test`; standard output takes exactly the length of the full result, and refuses any further write, an empty one included | exit 0; the full result; exactly the warning | passes |
| R4, a write fails and later ones would succeed | the ten, `-test`; standard output takes 0 bytes, and half, then recovers | as R1 and R2: exit 2, and nothing after the failure | text fails, `--json` passes |
| R5, a lost warning, the counterexample of R1 and R2 on the other stream | the ten, `-test`; standard error takes 0 bytes and 20, and each again recovering afterwards | exit 0; the full result; standard error exactly the first 0 or 20 bytes of the warning | passes |
| R6, a lost error message | the ten, both streams take 0 bytes; and `surface ./nosuch` with standard error taking 0 | exit 2, both streams empty | the text runs fail |
| R7, the built program (Unix) | the ten, `-test`: (a) standard output a descriptor open for reading only; (b) standard error such a descriptor; (c) standard error a pipe whose reader has gone; (d) standard output such a pipe | (a) exit 2 and one line beginning `depmag: write `; (b), (c) exit 0 and the full result; (d) ended by SIGPIPE, standard error empty | (a) fails as text, (c) fails |

W5's write arm (`cmd/depmag/goflagswarning_test.go`) gains its three text
runs. A test that a run with `/dev/null` as standard output exits 0 is not
required: no write fails there.

**Evidence.** *Measured* by the author on 2026-12-23, go1.27.1 darwin/arm64;
neither the prototypes nor the tests are part of this candidate. R1 to R7 were
written as Go tests. Two prototypes of the Decision pass all of them: one
renders the result in memory and writes it once, one passes each write through
and stops at the first error. Each wrong implementation below was built and
fails the cases named.

| Wrong implementation | Fails |
|---|---|
| `d18b1d0`, unchanged | R1, R2, R4, R6, R7(a), R7(c) |
| repairs `surface` only | R1, R2, R4, R6, R7(a) |
| exits 2 only where nothing was written | R2, R4 |
| accepts a result short of its last byte | R2 |
| reads only the last write's error | R4 |
| goes on writing after a failed write | R4 |
| writes once more after the full result | R3 |
| exits 2 without saying why | R1, R2, R4, R7(a) |
| exits 2 and warns too | R1, R2, R4, R7(a) |
| writes the warning before the result | R1, R2, R4, R7(a), R7(d) |
| exits 2 for a lost warning | R5, R7(b), R7(c) |
| exits 2 for a warning written in part | R5 |
| tries the warning a second time | R5 |
| exits 0 where the result and its error message are both lost | R6 |
| exits 0 where another error message is lost | R6 |
| `main` buffers standard output and drops the error of the last flush | R7(a), R7(d) |
| leaves SIGPIPE to end a run whose warning has no reader | R7(c) |
| ignores SIGPIPE from the start | R7(d) |

## Implementation notes

- Render the whole result before the first write and write it once, as
  `writeDocument` does. A screen then cannot be left with a hole, and one
  error is all there is to read.
- For R7(c), SIGPIPE is ignored after the result is written and before the
  warning is: earlier, and R7(d) changes.

## Points for the owner

The direction does not settle these. Each has this draft's proposal.

1. **The warning's pipe has no reader.** Proposed: exit 0, as item 2 reads
   literally. The other choice leaves today's SIGPIPE; S2 then loses "a pipe
   whose reader has gone included" and says that such a pipe ends the run by
   SIGPIPE, and R7(c) expects that. A user of that choice gets status 141 for
   a complete result.
2. **The result's pipe has no reader.** Proposed: SIGPIPE, as D73 scopes it.
   Item 1 read literally would say exit 2 with an error message; S1 then loses
   its sentence on SIGPIPE, S1 and S3 need no other change, and R7(d) expects
   exit 2. `depmag … | head` would then print an error where it is silent now.
3. **An error message that is lost.** Proposed: exit 2, as today (R6).
4. **A failure reported only after the last write**, as some network file
   systems do on close. Proposed: not detected. Detecting it means closing or
   syncing standard output, which was not measured.
5. **§11.** Proposed: no row, as the owner chose for ADR-0014's warning.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`: S1 to S4, A1 to A3, the three
status lines and the index row's status, in one change. The implementation and
R1 to R7 follow it.
