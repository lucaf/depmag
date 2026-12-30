# DepMag v0.1.0 — release notes

The first public release of DepMag. These notes are not normative: the
specification, `spec/depmag_spec.md`, and the Accepted ADRs under
`docs/decisions/` are. Where a note below explains a rule, it names the
section that states it.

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
- Removing a dependency means cutting the imports your own code makes and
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

DepMag is released as source, identified by the tag `v0.1.0`. It needs a Go
toolchain at version 1.26.3 or later, the `go` directive of its `go.mod`.
Clone, check out the tag and build:

```sh
git clone https://github.com/lucaf/depmag
cd depmag
git checkout v0.1.0
go build -o depmag ./cmd/depmag
```

`go install github.com/lucaf/depmag/cmd/depmag@v0.1.0` is an optional route.
On 2026-12-21 it was checked only to install and launch, on linux/arm64: it
built, and the binary printed its usage. The first-use example and offline
use were not run with it, and ADR-0010 lists what it stamps from the public
proxy as unmeasured. The README's install section has the first-use example.

*Note of 2026-12-22.* The paragraph above is kept as written on 2026-12-21,
after the tag; the notes in the tag `v0.1.0` call the route not verified. On
2026-12-22, on linux/arm64, a binary installed by that command from the
default `GOPROXY` ran the README's first-use example and analysed fzf, both
online and offline, with fzf's modules downloaded beforehand. Its build
information named the module version `v0.1.0`, and its screens said
`produced by DepMag v0.1.0`. No other platform was checked. The evidence is in
[RELEASE-VERIFICATION-v0.1.0.md](implementation/RELEASE-VERIFICATION-v0.1.0.md).

*Second note of 2026-12-22.* "Unmeasured" above is what ADR-0010 said before
the tag existed. The check of 2026-12-21 had already read the module version
`v0.1.0` in the build information of the binary it installed.

## Supported hosts

DepMag requires a POSIX host: macOS, Linux, or Windows under WSL. Native
Windows is not a supported host (§15.1).

What has been run: continuous integration on Ubuntu with Go 1.26.3, 1.26.8 and
1.27.1, and development measurements on macOS (darwin/arm64). There is no
continuous integration on macOS, WSL has not been tested, and no binary built
by one Go version and run against another has been tested.

*Note of 2026-12-22.* The list above leaves out this release's own
verification, all on go1.27.1. Before the tag, stage A built the release
commit from a checkout and ran the first-use example, online and offline, on
linux/arm64 in a container and on darwin/arm64. After it, stage C did the same
from the published tag on linux/arm64. The evidence and its gaps are in
[RELEASE-VERIFICATION-v0.1.0.md](implementation/RELEASE-VERIFICATION-v0.1.0.md).
WSL is mentioned twice in this section, here above and below, for one fact: it
was not tested, because no WSL environment was available.

WSL was not verified for v0.1.0. Whether a repository under the Windows
drive mount (`/mnt/c`) is supported is an open question,
[PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o9--whether-a-repository-under-wsls-windows-drive-mount-is-in-scope--open) O9, so keep your
repositories on WSL's own Linux filesystem.

## Compatibility policy for 0.x

- **Exit codes stay stable.** `0` means the analysis completed and `2` means
  an analysis or configuration error. DepMag issues no verdicts, so it has no
  failure exit code (§6.1).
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
between two results, or stop a Go workflow that is otherwise valid. Every
open defect, and the history of the fixed ones, is in
[DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md).

### `GOFLAGS` entries DepMag does not handle are dropped without notice

DepMag reads `GOFLAGS` from your environment, from a `GOENV` file and from the
toolchain's `go.env` (§2.2.1). It handles some entries itself:

- `-tags`, `-mod`, `-modfile` and `-overlay` change the graph, so it records
  them, and refuses one that disagrees with a DepMag flag (§2.2.1);
- a fixed list of entries that change no graph, such as `-trimpath` or `-v`,
  is passed on to the Go command;
- `-pgo` is overridden, since every package load runs with `-pgo=off`
  (ADR-0006);
- ten entries are refused (below).

**Any other entry is dropped without notice.** `-e`, `-coverprofile`,
`-work` and `-toolexec` are examples. The analysis then runs without that
entry, and nothing in the result says so. So a result can describe a
different build from the one your `GOFLAGS` would give the Go command
(DEFECTS.md D43).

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

### What the overlay fingerprint covers

An `-overlay` in effect is recorded by its relative path and the digest of
its JSON file (§2.2.1). Equal digests show only that two overlay files are
identical. They do not show that two runs used equivalent overlays: that
would also need the directory each relative entry resolved against and the
content of each replacement file, and the digest covers neither (§2.2.2,
DEFECTS.md D44). Compare two results that carry an overlay with that in
mind.

### Overlays DepMag refuses

Each of these exits 2 before any package is loaded (§2.2.1):

- an overlay entry at or below the analysis root's `vendor` directory,
  including an overlay of one vendored source file. DepMag chooses vendor mode
  from the directory on disk, while the Go command would read it through the
  overlay;
- an overlay under which the Go command would find the `-modfile` in effect
  replaced or deleted, since the result records the `-modfile` on disk.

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

## What `producer` reports, and its limit

Every successful result names the DepMag build that produced it (§7.6,
§8.4, ADR-0010): the document's `producer` object, and on every screen the
line below the title, such as
`produced by DepMag v0.1.0, revision <commit>`.

- `version` is the version the Go toolchain stamped into the binary,
  `(devel)` included; `revision` is the commit the build recorded; and
  `modified` is whether the build recorded its tree as modified. Each is
  `null` where the build recorded none.
- **This metadata is not proof** that the compiled source is the named
  revision or release (§8.4). ADR-0010 measured two binaries built from
  different source whose build information was identical.
- In ADR-0010's measurements, made with a scratch tag `v0.1.0`, a clean
  checkout of the tag built with `go build` and a fresh module cache stamped
  `v0.1.0` and the tag's commit. Other routes stamp other values:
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

No requirement is excluded from this release under the first-release scope's
option B ([FIRST-RELEASE-SCOPE.md](implementation/FIRST-RELEASE-SCOPE.md)).
