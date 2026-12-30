# DepMag v0.3.0 — release notes

The third public release of DepMag, after
[v0.2.0](RELEASE-NOTES-v0.2.0.md) and [v0.1.0](RELEASE-NOTES-v0.1.0.md).
These notes are not normative: the specification, `spec/depmag_spec.md`, and
the Accepted ADRs under `docs/decisions/` are. Where a note below explains a
rule, it names the section that states it.

## What changed since v0.2.0

- **A result that cannot be written in full now exits 2** (§6.1, ADR-0015,
  [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d73--a-screen-or-a-warning-that-cannot-be-written-is-lost-and-the-run-exits-0) D73). When standard output refused
  the write, `v0.2.0` lost the screen and still exited 0. Now a screen or a
  `--json` document that standard output does not take in full ends the run
  with exit 2 and a `depmag: ` message that gives the error. With `--json`,
  `v0.2.0` already exited 2.
  **On exit 2, discard whatever is on standard output:** it can hold the
  beginning of a result, and a document that lost only its last byte still
  parses as JSON.
- **A standard error that has no reader no longer ends the run** (§6.1,
  ADR-0015). `v0.2.0` could be ended by SIGPIPE while it wrote a warning or an
  error message. Now a failure to write to standard error changes no exit code.
  When standard *output* is a pipe whose reader has gone, as in
  `depmag ... | head`, SIGPIPE can still end the run, as before.
- **The origin of a path that no direct root controls is named, whatever it
  is** (§4.8, ADR-0016, DEFECTS.md D74). `v0.2.0` blamed a `local` module for
  every such path, even where there was none. There are two other origins: a
  standard-library package that is imported by the first-party code your target
  reaches on its own, and a package your target matched that belongs to no
  module. Both need a standard-library package that reaches external code, which
  none does in an unmodified Go toolchain; an `-overlay` in `GOFLAGS` can make
  one. Most users will never see them. `surface` names such an origin in two
  places, which do not depend on each other:
  - where external packages have no owner because of it, under a new heading,
    `Non-local origins of paths no direct root controls`;
  - where a direct root keeps packages because of it that no other direct root
    owns, in a list after the table. The table's column for those packages is
    then called `NO-ROOT` instead of `VIA-LOCAL`.

  `impact` and `who` name it too. For paths that no direct root controls, DepMag
  advises you to classify a module only where a `local` module is an origin.
- **`who` says "owns" where it said "reaches"** (§6.4, ADR-0016). For a subject
  without an owner, two sentences of the screen and the matching line under
  `--packages` said that no direct root *reaches* it. That could be false: a
  root can reach it by passing back into your own code. They now say that no
  direct root *owns* it. This changes for `local` modules too.
- **`-changed` in `GOFLAGS` no longer stops the run** (DEFECTS.md D72).
  `v0.2.0` exited 2 and said `not inside a Go module or workspace`. Now
  `-changed` is dropped and named in the warning, like any other entry DepMag
  does not apply.
- **Three lists were added to the `--json` documents** (§8.4, ADR-0016). See
  [the next section](#compatibility-of-the---json-documents).
- **The README is shorter.** Its longer analyses are now in
  [Measured examples](EXAMPLES.md), and the pilot and the corpus in
  [Validation](VALIDATION.md).

No CLI flag or configuration format changed. ADR-0016 changes which origins are
named and the words used, and no count: `REACH`, `LOST`, `SHARED`, `AFF` and
`FULL` mean what they meant and are computed as before.

## Compatibility of the `--json` documents

`schema_version` stays 1. A `v0.3.0` document has every field a `v0.2.0`
document has, with the same meaning, and three more lists:

| Field | Where | What it lists |
|---|---|---|
| `ownerless_origins` | the envelope of every command | the origins of the paths to the packages that no direct root owns, which `ownerless_external_packages` counts |
| `retained_origins` | each row of `surface`'s `roots`, and the `impact` payload | the origins of the paths that keep the packages in that root's `retained_via_local` |
| `unowned_path_origins` | the `who` payload, where its `answer` is `"owners"` | the origins of the paths to the subject that no direct root controls |

Each entry is an object with two fields: `kind`, which is `local_module`,
`matched_package` or `standard_package`, and `path`. A list is ordered by `kind`
and then `path`, and is `[]` when there is nothing to name.

- **If your reader rejects unknown fields, it must now accept these three.**
- **An older document is still valid.** A version-1 document without these lists
  does not report the origins. Their absence does not say that there are none,
  nor that a `local` module retains anything (§8.4).
- **`retained_via_local` keeps its name and its contents.** It holds the
  packages that a root keeps through no other direct root, whatever the origin
  is. Its name is not evidence of a `local` module: read `retained_origins`.
- **`unresolved_local_boundaries` and `unowned_path_boundaries` are kept.** They
  repeat the `local_module` entries of `ownerless_origins` and
  `unowned_path_origins`.
- The three lists are not part of a result's identity (§8.4).

## What DepMag does

DepMag measures the third-party code a Go build target reaches, and which of
the target's direct dependencies is responsible for it. It answers three
questions (§1):

| Command | Question |
|---|---|
| `depmag surface TARGET` | Which direct dependencies own the most third-party package surface? |
| `depmag impact TARGET DIRECT_ROOT` | What disappears if this target stops importing this dependency directly, and what stays reachable through other dependencies? |
| `depmag who TARGET MODULE_OR_PACKAGE` | Which direct dependencies keep this indirect module or package reachable, and must one or all of those paths be eliminated to remove it? |

- The unit is the **package**, and the scope is a **build target**, not a
  repository (§1, §2.1).
- Removing a dependency means cutting the target's own direct imports of it and
  recomputing what is still reachable, not deleting the module (§3.2).
- Every row of `surface` is a partition, `REACH = LOST + SHARED` (§3.4).
- Ownership of modules is explicit: what the target matched is first-party,
  a module at a version is external, and a module that resolves to a
  directory is `local` until you classify it in `.depmag.json` (§4.3, §4.6).
- It runs locally, offline by default, and invokes no program but the Go
  toolchain (§1.2, §9.2).
- `--json` writes one machine-readable document per run (§8.4).

The [user manual](USER-MANUAL.md) explains each command and screen. The
[architecture document](ARCHITECTURE.md) explains how the code is laid out.

## Install

DepMag is released as source, identified by the tag `v0.3.0`, with no prebuilt
binaries. It needs a Go toolchain at version 1.26.3 or later, the `go`
directive of its `go.mod`. Clone, check out the tag and build:

```sh
git clone https://github.com/lucaf/depmag
cd depmag
git checkout v0.3.0
go build -o depmag ./cmd/depmag
```

The README's [install section](../README.md#install) is followed by a
[first-use example](../README.md#first-use-offline) that needs no network.

**`go install` was not checked for `v0.3.0`** when these notes were written.
What was checked is `v0.2.0`: on 2026-12-23, after `v0.2.0` was published,
`go install github.com/lucaf/depmag/cmd/depmag@v0.2.0` was run with go1.27.1
and the default `GOPROXY`, on linux/arm64 and on linux/amd64 under emulation,
not on amd64 hardware. On each, the installed binary ran the first-use example
in `v0.2.0`'s README, and both runs exited 0. On a separate project, whose
dependency was not in the module cache, it exited 2 and said so. Each was run
with the network connected and again with it disconnected. The route was not
checked on any other platform, macOS included. The
[verification record of v0.2.0](implementation/RELEASE-VERIFICATION-v0.2.0.md)
says what was run. The route is optional: those checks do not make it a
supported one.

## Supported hosts

DepMag requires a POSIX host: macOS, Linux, or Windows under WSL. Native
Windows is not a supported host (§15.1).

*Added on 2026-12-26, after publication:* the two stages planned below have
since been run, on linux/arm64 in a container and on darwin/arm64, with
go1.27.1, and every step gave the expected result. The
[verification record of v0.3.0](implementation/RELEASE-VERIFICATION-v0.3.0.md)
says what was run and what stays open. The rest of this section is as it was
written before the release.

**When these notes were written, `v0.3.0` itself had not been verified as a
release.** Its verification runs on the commit its tag names, so these notes
cannot hold the results. It is planned in two stages, on linux/arm64 in a
container and on darwin/arm64: stage A on that commit before the tag is
published, and stage C on the published tag.

What had been run by then:

- the verification of `v0.2.0`, in the same two stages, on linux/arm64 and
  darwin/arm64 with go1.27.1, and further checks of it with go1.26.3 and on
  linux/amd64 under emulation
  ([record](implementation/RELEASE-VERIFICATION-v0.2.0.md));
- development measurements of the changes above on macOS (darwin/arm64), which
  DEFECTS.md records under D72, D73 and D74.

Continuous integration runs on Ubuntu with Go 1.26.3, 1.26.8 and 1.27.1. There
is none on macOS. WSL had not been tested, and is not part of the plan for
`v0.3.0`.

Whether a repository under the Windows drive mount (`/mnt/c`) is supported is
an open question, [PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o9--whether-a-repository-under-wsls-windows-drive-mount-is-in-scope--open) O9,
so keep your repositories on WSL's own Linux filesystem.

## Compatibility policy for 0.x

- **Exit codes stay stable.** `0` means that the analysis completed and its
  result was written in full, and `2` means an analysis or configuration error,
  or that standard output could not be written in full. The part about writing
  is new in this release. DepMag issues no verdicts, so it has no failure exit
  code (§6.1).
- **The documented meaning of each screen stays stable.** What each section
  and column of the `surface`, `impact` and `who` screens means does not
  change between 0.x releases.
- **Terminal formatting may change.** The exact bytes of terminal output are
  not a public promise.
- **CLI flags, the JSON output and the configuration format may change
  between 0.x releases.** A release that changes one says so in its notes.
  `schema_version` describes the shape of a document; it is not DepMag's
  version, and it never says that two results are comparable (§8.4).

## Known limitations

These come first because they can change a result, undermine a comparison
between two results, stop a Go workflow that is otherwise valid, or hide why a
run failed. All of them hold for `v0.2.0` too, unless a note says otherwise.
Every open defect, and the history of the fixed ones, is in
[DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md).

### `GOFLAGS` entries DepMag does not handle are dropped, with a warning

DepMag reads `GOFLAGS` from your environment, from a `GOENV` file and from the
toolchain's `go.env` (§2.2.1). It handles some entries itself:

- `-tags`, `-mod`, `-modfile` and `-overlay` change the graph, so it records
  them, and refuses one that disagrees with a DepMag flag or with the detected
  module mode (§2.2.1);
- a fixed list of entries that change no graph, such as `-trimpath` or `-v`,
  is passed on to the Go command;
- `-pgo` is overridden, since every package load runs with `-pgo=off`
  (ADR-0006), and the warning names it;
- ten entries are refused (below).

**Any other entry is dropped.** `-test`, `-e`, `-coverprofile`, `-work` and
`-toolexec` are examples. The analysis then runs without that entry, so a
result can describe a different build from the one your `GOFLAGS` would give
the Go command (DEFECTS.md D43). The warning on standard error is the only
sign: a saved screen or document does not show it, and it does not say which
entries change the graph.

**The warning itself can be lost.** When standard error does not take it, the
run still exits 0, and nothing reports the loss. This is by design: the result
is complete, and the warning is no part of it (§2.2.1, §6.1). If you need to
know whether an entry was not applied, keep standard error, and make sure that
it can be written. `v0.2.0` loses it in the same way, except where standard error
is a pipe whose reader has gone: that can end its run.

### Ten `GOFLAGS` entries are refused

If `GOFLAGS` holds any of `-race`, `-msan`, `-asan`, `-compiler`, `-cover`,
`-coverpkg`, `-covermode`, `-buildmode`, `-ldflags` or `-linkshared`, with one
dash or two, at any value (`-race=false` included), DepMag exits 2 before it
loads any package. Each of these selects instrumentation, a compiler, a build
mode or linker flags, which DepMag neither reproduces nor records (§2.2.1,
DEFECTS.md D43). Remove them from `GOFLAGS` for the DepMag run.

### `--tags=race`, `--tags=msan` and `--tags=asan` are not the instrumented build

The tags select the source files that a `//go:build race` (or `msan`, `asan`)
line guards, so DepMag shows the dependencies those files bring in. They do
not add what the instrumented build links. Measured on go1.27.1 on the
`twotargets` fixture, `go list -tags=race -deps ./cmd/alpha` lists the same
62 packages as without the tag, and `go list -race -deps ./cmd/alpha` adds
`runtime/race`. For `gccgo` there is no such route: `-compiler` is refused,
and DepMag analyses the `gc` build.

### A pattern that matches nothing can hide why another one failed

Take a target of two patterns, `./nosuch ./broken`, where `./nosuch` does not
exist and `./broken` imports a module that is missing from the module cache.
The run exits 2 and writes no report, as it should. But its message names only
`./nosuch` as the problem, and does not explain why `./broken` could not load.
A `go: downloading` line can still name the missing module:

```text
depmag: target matches no package: ./nosuch
go list -pgo=off -deps -json ./nosuch ./broken: go: downloading example.com/x v1.0.0
stat ./nosuch: directory not found

analysis is scoped to the target you name; it does not fall back to the repository
```

**Run the failing target alone to see the cause.** `depmag surface ./broken`
gives the file and line of the import that failed and the reason, and suggests
`--allow-download`. The missing module is named in the `go: downloading` line:

```text
depmag: go list -pgo=off -deps -json ./broken: go: downloading example.com/x v1.0.0
broken/b.go:3:8: module lookup disabled by GOPROXY=off

the default path performs no network access: the module cache or toolchain this project needs is not present locally.
re-run with --allow-download to fetch it
```

In place of `./nosuch`, the pattern `./nosuch/...`, or `./empty` for an existing
folder with no Go files, hides the cause in the same way (DEFECTS.md D62). Both
messages above were printed on 2026-12-26 by a binary built from commit
`ec1654f`, on go1.27.1, darwin/arm64, with an empty module cache.

### What the overlay fingerprint covers

An `-overlay` in effect is recorded by its relative path and the digest of
its JSON file (§2.2.1). Equal digests show only that two overlay files are
identical. They do not show that two runs used equivalent overlays: that
would also need the directory each relative entry resolved against and the
content of each replacement file, and the digest covers neither (§2.2.2,
DEFECTS.md D44). Compare two results that carry an overlay with that in
mind.

An `-overlay` or `-modfile` file outside the analysis root is recorded by its
digest alone. The screen then shows an empty path, as in
`overlay:  (4b1a5547ef0a702e)`, and does not say why (DEFECTS.md D27).

### Overlays DepMag refuses

Each of these exits 2 before any package is loaded:

- an overlay entry at or below the analysis root's `vendor` directory,
  including an overlay of one vendored source file. DepMag chooses vendor mode
  from the directory on disk, while the Go command would read it through the
  overlay (§2.2.1);
- an overlay under which the Go command would find the `-modfile` in effect
  replaced or deleted, since the result records the `-modfile` on disk (§2.2.1);
- an overlay that adds or deletes a `go.mod` or a `go.work`. DepMag finds the
  module and the workspace with `go env`, which does not read the overlay, so
  it could not follow such a change (DEFECTS.md D46). Replacing the contents
  of an existing `go.mod` is supported, and the result follows it.

**That last check has two limits** (DEFECTS.md D46):

- it refuses some overlays that would be harmless, such as one that adds a
  `go.mod` in a folder DepMag is not running in, or deletes a nested one;
- it reads only the overlay's own entries, and the record lists unusual
  spellings of a path that it does not read as the Go command does. By that
  record, none is reachable by an overlay that a tool writes from paths it
  holds: each needs a hand-written key.

### Workspace refusals you can meet in a valid workflow

- **`-overlay` in workspace mode.** An `-overlay` in `GOFLAGS` is refused
  while a `go.work` is in use (DEFECTS.md D53).
- **The workspace checksum file.** In workspace mode the Go command can add a
  missing checksum to the workspace's checksum file (`go.work.sum`) even
  under `-mod=readonly`. DepMag does not let it: an analysis that needs that
  write is refused, exit 2, with `workspace checksum update refused`, before
  the file is written, and `--allow-download` does not change this. The
  checksum file must be a regular file or absent; a symbolic link, a
  directory or any other kind of entry there is refused too, including in
  layouts the Go command alone would analyse (§9.3, DEFECTS.md D53).

### Test layouts refused under `--tests=include` and `--tests=only`

DepMag reports packages by path. When one package path belongs to two
modules, it cannot represent that and exits 2: "a layout DepMag's reporting
cannot represent". This happens when a package's tests make the Go command
generate a package path such as `p_test` or `p.test` that another package, in
a directory or a module of that name, also has. Some of these layouts build
and test with the Go command. Under `--tests=exclude` they are analysed
(DEFECTS.md D61).

### Invalid UTF-8 in a `GOFLAGS` build tag

DepMag reads `GOFLAGS` through `go env -json`, which prints a byte that is not
valid UTF-8 as U+FFFD. In a flag name, either is refused (§2.2.1). In a tag,
the result records U+FFFD where your `GOFLAGS` held the byte.

### Smaller ones

- **A Go cache inside your repository is written to.** DepMag does not write
  your `go.mod`, `go.sum` or `go.work.sum`, but the Go commands it runs write
  to `GOCACHE` and `GOMODCACHE`, wherever you put them (DEFECTS.md D54). Without
  `--allow-download` nothing is downloaded, but a lock file can still be left in
  `GOMODCACHE`, as measured on 2026-12-26 with a dependency missing from it.
- **An error message can show a path that does not exist.** DepMag shortens the
  folder it runs in to `.` in the Go command's messages, also where that text
  is part of a longer path (DEFECTS.md D34).
- **A replacement that is the analysis root itself is shown as `./.`**
  (DEFECTS.md D28).

## What `producer` reports, and its limit

Every successful result names the DepMag build that produced it (§7.6,
§8.4, ADR-0010): the document's `producer` object, and on every screen the
line below the title, such as
`produced by DepMag v0.3.0, revision <commit>`.

- `version` is the version the Go toolchain stamped into the binary,
  `(devel)` included; `revision` is the commit the build recorded; and
  `modified` is whether the build recorded its tree as modified. Each is
  `null` where the build recorded none.
- **This metadata is not proof** that the compiled source is the named
  revision or release (§8.4). ADR-0010 measured two binaries built from
  different source whose build information was identical.
- In ADR-0010's measurements, made with a scratch tag `v0.1.0` and not
  repeated for `v0.3.0`, a clean checkout of the tag built with `go build` and
  a fresh module cache stamped `v0.1.0` and the tag's commit. Other routes
  stamped other values:
  - Built from `git archive v0.1.0` output extracted into a directory that
    no version-control work tree Go recognizes contains, it reports
    `(devel)` with no revision.
  - `go run ./cmd/depmag` from a checkout, with `-buildvcs` unset, records no
    VCS state and reports `(devel)`, tagged or not. With `-buildvcs=true` it
    stamps as `go build` does.
  - Built under `GOPROXY=off` on a machine whose module cache already holds
    the release commit's pseudo-version, the tag's build stamps that
    pseudo-version, not `v0.1.0`.
  - DepMag built as a replaced module of another module's build reports no
    version (`null`).
- `producer` is not part of a result's identity. Different producers do not
  by themselves make two results incomparable, and the same producer does not
  make them comparable (§8.4).

## Keep the report, and the binary's SHA-256 when you need it

To keep a result's provenance, keep the full report: the screen or the
`--json` document, with its `producer` and its recorded Go toolchain. When
you need to identify the exact executable that produced it, keep the binary's
SHA-256 beside it, for example from `shasum -a 256 depmag` or
`sha256sum depmag`. The reason: ADR-0010
measured two binaries with identical build metadata and different SHA-256
checksums, so `producer` alone cannot tell them apart.

The fuller evidence, the source commit, a clean tree and
`go version -m depmag`, is part of verifying a release, not something users
need to keep.

## Comparing two results: compare the recorded Go toolchain

DepMag compares no two results. Two results are comparable only when every
graph-affecting input matches (§2.2, §2.2.2). The Go toolchain version is one
of them. A difference in it is a warning, not a hard incompatibility, and it
is applied by whoever holds the two results. Before comparing, check
`effective_context.toolchain` in each document, or the `analysed with` line
on each screen, and treat a difference as a warning that standard-library
boundaries or module resolution may have changed.

## What the test suite shows, and what it does not

The specification's §11 lists the cases a conforming implementation must
handle. A fixture registry checks that each §11 row maps to an existing test
or to a documented gap, and today the gap list is empty. **A passing check
does not show that each test exercises its row**: it shows that the mapping
exists (DEFECTS.md D36).
