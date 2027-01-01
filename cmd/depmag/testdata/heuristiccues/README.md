# `heuristiccues` recorded output

`TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`
(`cmd/depmag/heuristiccues_test.go`) builds `depmag` for the host, runs each
invocation below as a child process from the root of
`internal/collect/testdata/heuristiccues`, and requires exit status 0, an
empty stderr and a stdout equal byte for byte to the file named. It is a
regression check on current output. The files record what the program
printed; they were not derived from the specification.

| File | Arguments |
|---|---|
| `A1.stdout` | `surface --goos=linux --goarch=amd64 --cgo=0 ./cmd/app` |
| `A2.stdout` | `surface --goos=linux --goarch=amd64 --cgo=0 --json ./cmd/app` |
| `A3.stdout` | `who --goos=linux --goarch=amd64 --cgo=0 ./cmd/app corp.example/libs/kit` |
| `A4.stdout` | `impact --goos=linux --goarch=amd64 --cgo=0 ./cmd/app corp.example/platform` |
| `B1.stdout` | `surface --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app` |
| `B2.stdout` | `surface --goos=linux --goarch=amd64 --cgo=0 --json --config ownership-libs.json ./cmd/app` |
| `B3.stdout` | `who --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app github.com/upstream/lib` |
| `B4.stdout` | `who --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app corp.example/libs/kit` |
| `C1.stdout` | `surface --goos=linux --goarch=amd64 --cgo=0 --config ownership-domain.json ./cmd/app` |
| `C2.stdout` | `surface --goos=linux --goarch=amd64 --cgo=0 --json --config ownership-domain.json ./cmd/app` |

A has no configuration. B and C pass one of the fixture's two configuration
files, which are committed beside its `go.mod` and read where they are. The
documents B2 and C2 carry the whole sha256 of the bytes read, and the screens
its first 16 digits, so a change to either file changes these expectations.

## The capture

The bytes were printed by a binary built from
`7b933f7b988a4e804f48f7d96f579db1d7af2a0f`, which was `main`:

```text
GOTOOLCHAIN=local go build -trimpath -o depmag ./cmd/depmag   # go1.27.1, darwin/arm64
```

and run from the fixture's root as `depmag ARGS` for each row above, with
`GOTOOLCHAIN=local`, the invoked `go` first on `PATH`, and `GOFLAGS`, `GOOS`,
`GOARCH`, `CGO_ENABLED`, `GOROOT` and `GOAMD64` unset. Every invocation exited
0 with an empty stderr and left the fixture's tree, every directory and every
file's sha256, as it was. The files were first written on 2026-11-10 from a
run that passed `--json` ahead of the context flags; the run of 2026-11-11,
with each row as written above, printed the same bytes.

## Controlled and substituted fields

- **Build context.** Every invocation carries `--goos=linux --goarch=amd64
  --cgo=0`, the who baseline's controls (`../whobaseline/README.md`), so the
  context fields do not follow the host. The program ran on darwin/arm64 and
  analysed for linux/amd64. No C compiler is needed. The test sets `GOENV` to
  `off` and `GOWORK` to empty, removes `GOFLAGS`, `GOOS`, `GOARCH` and
  `CGO_ENABLED` from the child's environment, and fails unless the effective
  `GOFLAGS` is empty.
- **Invoked toolchain version.** No flag sets it, so the one occurrence in
  each stdout, the text scope line's `analysed with` value or the document's
  `effective_context.toolchain`, is stored as `{{GOVERSION}}`. The test puts
  back `go env GOVERSION`, run under `GOTOOLCHAIN=local`, so the version is
  still compared in place. Nothing else is substituted, and the program's
  output is never altered.
- **Standard library.** None is loaded, so nothing in these files follows the
  invoked toolchain's standard library. The fixture's target is a library
  package and no package in it imports the standard library: the three
  `surface` screens print `stdlib packages loaded: 0`, the other four print
  no such count, and no document holds a record with `"standard": true`.

## Measurements behind it (2026-11-11, darwin/arm64)

Each run was offline, with the rows and the environment above.

- From the fixture itself: binaries built from the commit above by go1.26.3,
  go1.26.8 and go1.27.1 were each run under the toolchain that built it, and
  the go1.27.1 binary also under the other two. Across the five runs only the
  version field differed: one line in each stdout. A second go1.27.1 run was
  byte-identical to the first.
- From a copy of the fixture in which `cmd/app` is a `main` package, its
  package clause and its function's name the only bytes changed: the three
  binaries, each under the toolchain that built it, load 30 standard-library
  packages, the closure the Go command adds for the runtime. Against these
  files, the screens A1, B1 and C1 then differ only in that count; A3, A4, B3
  and B4 are byte-identical; and the documents A2, B2 and C2 differ only by
  carrying the 30 records. One of the 30 follows the toolchain:
  `internal/runtime/maps` imports eight packages under go1.26.3 and go1.26.8
  and twelve under go1.27.1, which adds `internal/byteorder`, `internal/cpu`,
  `internal/goexperiment` and `math/bits`. With a `main` target the three
  documents would therefore need a second substitution or one expectation per
  toolchain; with a library target they need neither.
- The captures were not run on Linux. That the host-native build and the
  cross-context load give these bytes there is for CI to show.

## Regenerating

Build the commit above as shown, run each row from the fixture's root, and
replace only the one version occurrence per stdout with `{{GOVERSION}}`.
Compare with the committed files. Do not edit a recorded file to agree with a
newer build: a difference is either an unintended change to current output,
or a deliberate one, which changes the file in the commit that makes it and
says why.

## The producer insertion (2026-11-19, ADR-0010)

ADR-0010 adds `producer` to every result: every document carries it directly
after `"schema_version": 1,`, and every screen carries the line
`  produced by DepMag VERSION...` directly below its title. These recordings
predate it, and they are kept as captured: none of the ten files was edited
or re-captured, and the capture above is still their provenance. ADR-0009
had forecast that they would be updated; ADR-0010's adoption chose this
insertion instead.

After the `{{GOVERSION}}` substitution, each expectation gets the producer
of the child that ran: the producer block after the `"schema_version": 1,`
line of A2, B2 and C2, and the producer line after the title of the seven
screens. `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` reads it with
`debug/buildinfo` from the program it built, which it builds with
`-buildvcs=false`, a build ADR-0010 measured as `(devel)` with no revision
(its F3), the same on every commit;
`TestDirectChildOutputReachesItsAssertion` reads it in the same way from the
test binary, which is its child. Either value is mapped by the test's own
restatement of ADR-0010's mapping, not by the program's. A recording that
already carries a producer, or that does not open with `schema_version` or a
title, fails the insertion. Every other byte is the recording's.

"Nothing else is substituted", above, describes the tests as they were
before this insertion, and the program's output is still never altered.

## The target_locations insertion (2026-11-27, ADR-0011)

ADR-0011 adds `target_locations` to every document, directly after `target`
(§8.4, §9.4): beside each label of a target outside the analysis root, its
relative path, and `[]` where no `target` entry is a label. Every target
these recordings record lies inside the analysis root, so in each document
the field is `[]`, and no screen changes, since an `at` line follows only a
label. They are kept as captured: none of the ten files was edited or
re-captured.

After the producer insertion, each expected document gets
`"target_locations": [],` on its own line directly after the closing `],` of
its `target` member, which must be followed by `effective_context`, as
§8.4's order puts it (`insertTargetLocations`,
`cmd/depmag/outsidetarget_test.go`). Of the ten, A2, B2 and C2 are
documents. A recording that already carries the field, or whose `target`
member is not followed by `effective_context`, fails the insertion. "Every
other byte is the recording's", above, excepts this field as well, and the
program's output is still never altered.

## The owner's decisions of 2026-12-19 on D23 and D19

These are deliberate changes to current output, made in the commit that
makes them, as *Regenerating* above requires. Four recordings were edited;
the capture above is still the provenance of every other byte.

- **A1 and B1, D23.** The table's overlap statement names `AFF`: "Rows
  overlap across roots; do not sum REACH, SHARED or AFF down the columns."
  It had named `REACH` and `SHARED` only. C1 has no table and does not
  change.
- **A3 and B3, D19.** Each subject is a `local` module, whose ownership is
  not established, so the screen no longer calls it "not third-party code".
  The heading reads "Reachable, and not external"; the sentence reads "This
  subject is not external, so that question is not about it."; and the
  sentence after it reads "`who` reports direct-root owners only for
  subjects in the target's external surface." in place of the one that said
  direct-root ownership is defined only for third-party code. B4's subject
  is first-party, and it does not change.

The edited lines are what a build of the commit that makes them prints, with
the producer line taken out and the version put back as `{{GOVERSION}}`; no
other line of those four files changed.

## The origins insertion (2026-12-26, ADR-0016)

ADR-0016 adds `ownerless_origins` to every document, directly after
`ownerless_external_packages`, and `retained_origins` to each `surface` row,
directly after `retained_via_local`: where the paths that no direct root controls
come from (§4.8). No package of these recordings is ownerless or is retained
outside the direct roots, so every such list is `[]`, and no screen changes. The
files are kept as they are: none of the ten was edited or re-captured for it.

After the insertions above, A2, B2 and C2 each get `"ownerless_origins": [],`, and
A2 and B2, in every row, `"retained_origins": [],` (`insertOrigins`,
`cmd/depmag/origins_test.go`). The values are stated in the test and not computed
from the document under test. A recording that already carries either list,
or lacks `ownerless_external_packages`, fails the insertion.
"Every other byte is the recording's", above, excepts these lists as well, and
the program's output is still never altered.

## The tool_tags and gofips140 insertion (2027-01-01, ADR-0018)

ADR-0018 adds two fields to every document's `effective_context`, `tool_tags` and
`gofips140`, directly after `tags`, and two lines to every screen's build context,
`tool tags:` and `GOFIPS140:`, which here follow its first line, since no invocation
gives a tag. The files are kept as they are: none of the ten was edited or
re-captured for it.

After the insertions above, each of the ten expectations gets them
(`insertToolTags`, `cmd/depmag/tooltags_test.go`). The values are not stated here,
since they follow the toolchain. The test asks the Go command for them, with
`GOOS=linux`, `GOARCH=amd64` and `GOTOOLCHAIN=local` in its environment: `go list
-pgo=off -deps -f '{{context.ToolTags}}' unsafe`, each tag once and in ascending
byte order, and `go env GOFIPS140`. Neither comes from the program under test.

A recording that already carries either field or line fails the insertion, and so
does a document without an empty `tags` after `cgo`, or a screen with a `tags:` line
or without a build context. "Every other byte is the recording's", above, excepts
these as well, and the program's output is still never altered.
