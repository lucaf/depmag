# `who` default-output baseline (ADR-0007 condition D)

`TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag/whobaseline_test.go`)
runs each invocation in `cases.json` through `run()` in its fixture under
`internal/collect/testdata` and compares exit status, stdout and stderr byte
for byte with the files named there. An empty name means empty output.

The expected bytes were not produced by this build. They were printed by a
binary built from the commit before `--packages` existed:

```text
git archive 46452cc20cca0de9c6b8a6704372008c121dddc7 | tar -x -C BASE
cd BASE && GOTOOLCHAIN=local go build -trimpath -o depmag ./cmd/depmag   # go1.27.1
```

and run, from a copy of `internal/collect/testdata` at
`1606e6cd0bf327ee5e19bed02385e5bc4de48902`, as
`depmag ARGS` in `internal/collect/testdata/DIR` for each invocation, with
`GOTOOLCHAIN=local`, the invoked `go` first on `PATH`, and `GOFLAGS`, `GOOS`,
`GOARCH`, `CGO_ENABLED` and `GOROOT` unset.

## Controlled and substituted fields

- **Build context.** Every invocation carries `--goos=linux --goarch=amd64
  --cgo=0`, the controls `printed_test.go`'s `goos=linux` and `cgo=0`
  contexts already use, so the context fields do not follow the host. No C
  compiler is needed. The test empties `GOFLAGS`, `GOOS`, `GOARCH`, `GOWORK`
  and `CGO_ENABLED`, sets `GOENV=off`, and requires an empty `go env GOFLAGS`.
- **Invoked toolchain version.** §11 requires it in every result. No flag
  sets it, so the one occurrence in each non-empty stdout - the text scope
  line's `analysed with` value and the document's
  `effective_context.toolchain` - is stored as `{{GOVERSION}}`. The test
  puts back `go env GOVERSION`, run under `GOTOOLCHAIN=local`, so the
  version is still compared in place. Nothing else is substituted, and the
  candidate's output is never altered.
  `TestTheToolchainVersionIsRecordedInEveryResultInBothFormats`
  (`internal/report`) checks the same value on every result independently.

## Measurements behind it (2026-10-31, darwin/arm64)

- The same baseline binary was run under three invoked toolchains,
  go1.26.3, go1.26.8 and go1.27.1, with the build toolchain fixed at
  go1.27.1. Only the version field differed: one line in each non-empty
  stdout. A second go1.27.1 run was byte-identical to the first.
- Without the context flags, the 16 cases' stdout hashes equal those the
  2,610-case comparison recorded (`original_context_check` in `cases.json`).
  That comparison kept no stderr, so the stderr files are new measurements.
  The committed bytes are a new controlled capture: they are not the bytes
  those hashes describe.
- The captures were not run on Linux. That the cross-context load succeeds
  on Linux, and gives these bytes there, is for CI to show.

## Cases 17 and 18 (2026-11-03, darwin/arm64)

ADR-0008 AC7 adds the default screen and document of the two complete sole
owners with several paths: `vendorplain`, `who --module ./cmd/v
corp.example/auth`, and `partialdepfixed`, `who --module . example.com/ext2`,
each with the same context flags and no `--tests` flag, as AC7 states them.
They were captured by the procedure above, from the same baseline build and
the same fixture commit, whose two fixture directories are unchanged since.
The baseline build was run under the invoked go1.26.3, go1.26.8 and go1.27.1;
only the version field differed, and a second go1.27.1 run was
byte-identical to the first. The 2,610-case comparison was not repeated, so
neither case has an `original_context_check` record. They were not run on
Linux either.

## Regenerating

Build the baseline as above, run each invocation, and replace only the one
version occurrence per non-empty stdout with `{{GOVERSION}}`. Compare with
the committed files. Do not edit an expected file to agree with a newer
build: a difference is either an unintended change to default output or a
decision that this baseline no longer describes.

## The producer insertion (2026-11-19, ADR-0010)

ADR-0010 adds `producer` to every result: every document carries it directly
after `"schema_version": 1,`, and every screen carries the line
`  produced by DepMag VERSION...` directly below its title. The captures
predate it, and they are kept as captured: no expected file and not
`cases.json` was edited or regenerated, and the sections above still
describe how they were made.

So the expectation is no longer the file with only the version put back.
After the `{{GOVERSION}}` substitution, `TestWhoDefaultOutputMatchesTheBaseline`
inserts the producer into each non-empty expected stdout: the producer block
after a document's `"schema_version": 1,` line, or the producer line after a
screen's title. `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` inserts it
into `12.json.stdout` the same way before decoding it. The value is the test
binary's own, which `run()` reports in that process, read with
`debug.ReadBuildInfo` and mapped by the test's own restatement of ADR-0010's
mapping, not by the program's; it differs with how the test binary was built
and is never assumed. A capture that already carries a producer, or that
does not open with `schema_version` or a title, fails the insertion. Every
other byte is the capture's. Standard error gets no insertion: a run that
exits 2 reports no producer, so case 08's two stderr files compare as before.

"Nothing else is substituted", above, describes the test as it was before
this insertion, and the candidate's output is still never altered.

## The target_locations insertion (2026-11-27, ADR-0011)

ADR-0011 adds `target_locations` to every document, directly after `target`
(§8.4, §9.4): beside each label of a target outside the analysis root, its
relative path, and `[]` where no `target` entry is a label. Every target
these captures record lies inside the analysis root, so in each document the
field is `[]`, and no screen changes, since an `at` line follows only a
label. They are kept as captured: no expected file and not `cases.json` was
edited or regenerated.

After the producer insertion, each expected document gets
`"target_locations": [],` on its own line directly after the closing `],` of
its `target` member, which must be followed by `effective_context`, as
§8.4's order puts it (`insertTargetLocations`,
`cmd/depmag/outsidetarget_test.go`).
`TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` does the same to
`12.json.stdout` before decoding it. A capture that already carries the
field, or whose `target` member is not followed by `effective_context`,
fails the insertion. "Every other byte is the capture's", above, excepts
this field as well, and the program's output is still never altered.

## Case 14, edited on the owner's decision of 2026-12-19 on D19

`14.text.stdout` is no longer the capture throughout. Its subject,
`example.com/lb/tools`, is a `local` module, whose ownership is not
established, and on the owner's decision on [D19](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d19--the-non-external-who-answer-calls-a-local-subject-not-third-party-code) the screen no
longer calls it "not third-party code". Three statements changed, on lines
14 and 21 to 23: the heading reads "Reachable, and not external"; the
sentence reads "This subject is not external, so that question is not about
it."; and the sentence after it reads "`who` reports direct-root owners only
for subjects in the target's external surface." in place of the one that
said direct-root ownership is defined only for third-party code.

This is the second case named under *Regenerating*: a decision that this
baseline no longer describes, for those lines only. They are what a build of
the commit that edits them prints, with the producer line taken out and the
version put back as `{{GOVERSION}}`. Every other line of the file, the other
35 files and `cases.json` are as captured. `14.json.stdout` does not change:
the document's `not_third_party` answer is the same. The text hash that
`original_context_check` records for this invocation describes the
2,610-case comparison's output, as before, and not this file.

## Cases 10 and 11, edited on the owner's decision of 2026-12-22 on D71

`10.text.stdout` and `11.text.stdout` are no longer the captures throughout.
Their target, `./...`, ends in ".", and on the owner's decision on
[D71](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d71--a-sentence-that-ends-with-a-target-ending-in--runs-the-targets-dots-into-its-full-stop) a sentence that ends with such a target writes it in double quotes, so
that its dots do not run into the full stop. Three lines changed: line 47 of
`10.text.stdout`, from `unreachable from ./....` to
`unreachable from "./...".`, and line 50 of `10.text.stdout` and line 40 of
`11.text.stdout`, from `is itself a direct root of ./....` to
`is itself a direct root of "./...".`

This too is the second case named under *Regenerating*: a decision that this
baseline no longer describes, for those lines only. They are what a build of
the commit that edits them prints. Every other line of the two files, the
suggested commands among them, is as captured, and so are the other files and
`cases.json`, except for case 14's lines, edited as the section above says.
That section's "the other 35 files" no longer holds of these two files.
The JSON files do not change: no document holds these sentences. The text
hashes that `original_context_check` records for these two invocations
describe the 2,610-case comparison's output, as before, and not these files.

## Cases 09 and 15, and the origins, on ADR-0016 (2026-12-26)

`09.text.stdout` and `15.text.stdout` are no longer the captures throughout.
Their subjects have no direct-root owner, and the captured screens said that no
direct root "reaches" such a subject. A direct root can reach one, by re-entering
the target's own first-party code, and does not own it. On the owner's decision
of 2026-12-25, recorded in ADR-0016, both say "owns". Three lines changed in each
file, lines 18, 27 and 28 of `09.text.stdout` and lines 28, 37 and 38 of
`15.text.stdout`, and in both they now read:

```text
  none: no direct root owns this subject. Every path to it leaves
  No direct root owns this subject, so cutting the direct-root entry edges alone
  cannot remove it.
```

This too is the second case named under *Regenerating*: a decision that this
baseline no longer describes, for those lines only. This section is their
provenance. They are what a build of the commit that edits them prints. Every
other line of the two files is as captured. The sections above say that the files
they do not name are as captured; that no longer holds of these two. The text
hashes that `original_context_check` records for these two invocations describe
the 2,610-case comparison's output, as before, and not these files.

The "about" text of `cases.json` said that the files hold the output "as the
baseline build printed it", which is untrue of every line edited here or in the
sections above. On the owner's decision it now excepts the lines this README
records as edited. No other member of that file changed, and the sections above
that say `cases.json` is as captured no longer hold of that one text.

ADR-0016 also adds two lists to these documents: `ownerless_origins`, directly
after `ownerless_external_packages`, and in an `"owners"` answer
`unowned_path_origins`, directly after `unowned_path_boundaries`. No expected
document is edited for it. After the insertions above, each gets the first
list, and the second where its answer is `"owners"`, as in all but cases 14 and 16
(`insertOrigins`, `cmd/depmag/origins_test.go`), with the values
`whoBaselineOrigins` in `cmd/depmag/whobaseline_test.go` states for its case,
`[]` where it states none. They are written there, not computed from the document
under test. `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` does the same to
`12.json.stdout` before decoding it. A capture that already carries either list
fails the insertion, and so does one without `ownerless_external_packages`, or,
where an origin is stated for its answer, without `unowned_path_boundaries`.
"Every other byte is the capture's", above, excepts these two lists as well, and
the program's output is still never altered.

## Cases 01, 07, 11, 17 and 18, on ADR-0017 (2026-12-29)

The text files of these five cases are no longer the captures throughout. Each
subject has one owner and a complete answer, and the captured screens said that
eliminating that owner's "current path" makes the subject unreachable. An owner
can have more paths than the one shown, as in cases 17 and 18, so ADR-0017,
which the owner accepted on 2026-12-28, says "every path". Two lines changed in
each file: lines 28 and 29 of `01.text.stdout`, 26 and 27 of `07.text.stdout`,
36 and 37 of `11.text.stdout`, 26 and 27 of `17.text.stdout`, and 28 and 29 of
`18.text.stdout`. In 01, 07 and 18 they now read, with `corp.example/r`,
`corp.example/a` and `example.com/ext` for ROOT:

```text
  Under the current graph, every path from ROOT to this module must
  be eliminated before it becomes unreachable from the selected target.
```

and in 11 and 17, with `corp.example/tdep` and `corp.example/auth`:

```text
  Under the current graph, every path from ROOT to this module
  must be eliminated before it becomes unreachable from the selected target.
```

This too is the second case named under *Regenerating*: a decision that this
baseline no longer describes, for those lines only. This section is their
provenance. They were written from ADR-0017, which gives the words and where
each line breaks, and not taken from a build. Every other line of the five files
is as captured, but for line 40 of `11.text.stdout`, which the section on D71
gives. The sections above say that the lines and files they do not name are as
captured, and that cases 17 and 18 are the captures of 2026-11-03; that no longer
holds of these lines. The text hashes that `original_context_check` records for cases
01, 07 and 11 describe the 2,610-case comparison's output, as before, and not
these files. The JSON files do not change: no document holds the sentence.

## The tool_tags and gofips140 insertion (2027-01-01, ADR-0018)

ADR-0018 adds two fields to every document's `effective_context`, `tool_tags` and
`gofips140`, directly after `tags`, and two lines to every screen's build context,
`tool tags:` and `GOFIPS140:`, which here follow its first line, since no case gives
a tag. The captures predate them and are kept: no `.stdout` or `.stderr` file and
not `cases.json` was edited or regenerated for it.

Each non-empty expected stdout gets them, a document after the insertions above and
a screen after the producer's (`insertToolTags`, `cmd/depmag/tooltags_test.go`), and
`TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` does the same to `12.json.stdout`
before decoding it. The values are not stated here, since they follow the toolchain.
The test asks the Go command for them, with `GOOS=linux`, `GOARCH=amd64` and
`GOTOOLCHAIN=local` in its environment: `go list -pgo=off -deps -f
'{{context.ToolTags}}' unsafe`, each tag once and in ascending byte order, and `go
env GOFIPS140`. Neither comes from the program under test.

A capture that already carries either field or line fails the insertion, and so does
a document without an empty `tags` after `cgo`, or a screen with a `tags:` line or
without a build context. "Every other byte is the capture's", above, excepts these
as well, and the program's output is still never altered.
