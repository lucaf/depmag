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
  analysed for linux/amd64. No C compiler is needed. The test removes
  `GOFLAGS`, `GOOS`, `GOARCH` and `CGO_ENABLED` from the child's environment.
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
