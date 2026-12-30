# Release verification: v0.1.0

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

The evidence for stages A and C of `FIRST-RELEASE-SCOPE.md`'s
*Installation and first-use verification*, for the release `v0.1.0`, on the
owner's decisions of 2026-12-21. This record is not normative. A follow-up
check of `go install`, of 2026-12-22, is at the end.

*Commit.* `996b44bc11fe0342c83153e4d2399087efc1056b`, the final
release-preparation commit. Measured on 2026-12-21 in this repository:
`git rev-parse main` and `git rev-parse 'v0.1.0^{commit}'` both print it.
That the published tag points to it is relayed, from stage C below.

*Sources.* This record reproduced none of the evidence below. Each fact
has one of these sources:

- **Terminal output**, relayed by the advisor from the owner's pasted
  excerpts of 2026-12-21: every command, value and result in the tables
  and in *`go install`*, unless the cell names another source. Where a
  value is inferred rather than printed, the cell says so.
- **The owner's decision of 2026-12-21:** publishing `v0.1.0` without
  WSL verification.
- **The owner's statement:** that the raw logs were not kept, and that
  Wi-Fi was off for the macOS offline runs.
- **`docs/decisions/PENDING-DECISIONS.md`:** the O9 cross-reference.
- **Terminal output of 2026-12-22**, relayed by the advisor from the owner's
  pasted output: every command, value and result in *Follow-up, 2026-12-22*
  and in the dated note under *Gaps*. The comparisons with stage C are read
  from this record, and the remark on the excerpt's spacing from
  `internal/report/impact.go` at `v0.1.0`.
- **Source not recorded.** Relayed, without a record of who stated each or
  whether it was read from a terminal: the descriptions
  of the containers for stages A and C; that the inspect of the first
  offline attempt showed the bridge network; that no WSL environment was
  available, a circumstance and not part of the owner's decision; that the
  owner may run WSL later; and that macOS's `GOPROXY=off` came from the
  owner's shell, an explanation of the printed value.

*The record's own words, noted 2026-12-22.* Where the owner's pasted text said
"same inspect" or "same hash", this record writes the command, its result or
the hash out in full. Those words are the record's, not the owner's. Which
cells they are was not recorded.

## Gaps

- **WSL is not verified.** Stage A was not run on WSL: no WSL environment
  was available. By the owner's decision of 2026-12-21, `v0.1.0` was
  published without it; the owner may run it later. Whether a repository
  under the Windows drive mount is in scope is the open question O9, from
  `docs/decisions/PENDING-DECISIONS.md`.
- **The Linux build's exit status was not captured** in stage A. That the
  build succeeded is inferred from the binary and its build information.
- **On macOS, `GOPROXY` was `off`**, inherited from the owner's shell,
  where stage A's Linux run had `https://proxy.golang.org,direct`. That
  stage C's had the same value is this record's inference from "the default
  `GOPROXY`": its `go env` values were not recorded. Nor was the value in
  *Follow-up, 2026-12-22*, or whether the proxy or the `direct` fallback
  served the module there.
- **The first Linux offline attempt does not count.** It ran while the
  container was still connected: the inspect showed the bridge network.
  It was redone after `docker network disconnect bridge depmag-a`.
- **`go install` was checked to install and launch only.** The first-use
  and offline cases were not run with that binary. *2026-12-22:* they were
  run with a newly installed one; see *Follow-up, 2026-12-22*. This record
  contains no result for the missing-dependency case with the installed
  binary.
- **Stage C records less than stage A on Linux.** It has no `go env` values,
  no comparison of the first-use output with the README's, and no message for
  the missing dependency, only its exit status.
- **When `git status` ran was not recorded.** The build writes `depmag`, an
  untracked file that `.gitignore` does not list, into the checkout. So an
  empty status, in each of the three *Producer provenance* rows that give
  one, holds only if `git status` ran before the build.
- **The raw logs were not kept**, on the owner's statement.

## Stage A, Linux

A fresh `golang:1.27.1` Docker container on the owner's Mac.

| Step | Evidence |
|---|---|
| Environment | Debian GNU/Linux 13 (trixie) 13.7, aarch64; `go1.27.1 linux/arm64`; git 2.47.3. `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOFLAGS empty, GOTOOLCHAIN `local`. Fresh `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`; `GOENV=off`. |
| Acquisition | A git bundle of `main` made on the owner's Mac; `git checkout --detach 996b44b`; HEAD `996b44bc11fe0342c83153e4d2399087efc1056b`. |
| Build | `go build -o depmag ./cmd/depmag`. Exit status not captured; success inferred from the binary and its build information. |
| Producer provenance | `git status --porcelain` empty (order not recorded, *Gaps*). SHA-256 `0465df60612dce471130719bd5a31b34557f1a2261033e00288bd5d2aa25829c`. `go version -m`: mod `v0.0.0-20261221131547-996b44bc11fe`, `vcs.revision` 996b44b…, `vcs.modified=false`. |
| Invocation outside the checkout | From a directory outside any module: `depmag` with no arguments printed usage, exit 2; `depmag surface -h` printed the flags, exit 2. |
| First use | The README's example. Run 1: exit 0, with `Unclassified local modules: 1     (not counted above)` and `example.com/dep  [replace -> ./dep]`. Run 2: exit 0, with the row `example.com/dep       1      1       0     1     1`. `stdlib packages loaded: 30`, the label as `internal/report/surface.go` at `v0.1.0` prints it. |
| Missing dependency | `cp -R "$S/src/internal/collect/testdata/missingdep" "$S/miss"`, then wrote the placeholder `go.sum` with the two lines `example.com/absent/pkg v1.4.2 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=` and `example.com/absent/pkg v1.4.2/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=`: exit 2, with `module lookup disabled by GOPROXY=off` and `re-run with --allow-download to fetch it`. |
| Offline | After `docker network disconnect bridge depmag-a`, `docker inspect -f '{{json .NetworkSettings.Networks}}' depmag-a` printed `{}`: run 1 exit 0, run 2 exit 0, missing dependency exit 2, with the same screens. An earlier attempt, made while connected, does not count (*Gaps*). |

## Stage A, macOS

| Step | Evidence |
|---|---|
| Environment | macOS 26.5 (25F71), arm64; `go1.27.1 darwin/arm64`; git 2.50.1 (Apple Git-155). `go env`: GOOS `darwin`, GOARCH `arm64`, GOPROXY `off` (an explanation, not output: inherited from the owner's shell), GOFLAGS empty, GOTOOLCHAIN `local`. Fresh `HOME` and caches; `GOENV=off`. |
| Acquisition | The same bundle; HEAD 996b44b…. |
| Build | `go build -o depmag ./cmd/depmag; echo "build exit $?"` printed `build exit 0`. |
| Producer provenance | Status empty (order not recorded, *Gaps*). SHA-256 `63715a6270b94f7587975b0450be34d4a9553b5869d001d0427087a1d2c543da`. Mod `v0.0.0-20261221131547-996b44bc11fe`, `vcs.modified=false`. |
| Invocation outside the checkout | Usage, exit 2, twice. |
| First use | Run 1 and run 2: exit 0, with the README's lines. `stdlib packages loaded: 28`, the label likewise. |
| Missing dependency | `cp -R "$S/src/internal/collect/testdata/missingdep" "$S/miss"`, then wrote the placeholder `go.sum` with the two lines `example.com/absent/pkg v1.4.2 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=` and `example.com/absent/pkg v1.4.2/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=`: exit 2. |
| Offline | With Wi-Fi off, on the owner's statement: the same results. |

## Stage A, WSL

Not run. See *Gaps*.

## Stage C, Linux

A fresh `golang:1.27.1` container with the default `GOPROXY`, whose value was
not recorded (*Gaps*); Debian 13, aarch64; go1.27.1; git 2.47.3.

| Step | Evidence |
|---|---|
| Acquisition | `git clone https://github.com/lucaf/depmag`, `git checkout v0.1.0`; HEAD 996b44b…. |
| Build | `go build -o depmag ./cmd/depmag; echo "build exit $?"` printed `build exit 0`. |
| Producer provenance | Status empty (order not recorded, *Gaps*). SHA-256 `900c52f07ba2535bd035820d27daa84be3ebd6e13db37fbe09d14533363cb9df`. Mod `github.com/lucaf/depmag v0.1.0`, `vcs.modified=false`. The screen's producer line: `produced by DepMag v0.1.0, revision 996b44b…`. |
| Invocation outside the checkout | Usage, exit 2, twice. |
| First use | Run 1 and run 2: exit 0. |
| Missing dependency | `cp -R "$S/depmag/internal/collect/testdata/missingdep" "$S/miss"`, then wrote the placeholder `go.sum` with the two lines `example.com/absent/pkg v1.4.2 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=` and `example.com/absent/pkg v1.4.2/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=`: exit 2. |
| Offline | After `docker network disconnect bridge depmag-c`, `docker inspect -f '{{json .NetworkSettings.Networks}}' depmag-c` printed `{}`: run 1 and run 2 exit 0, missing dependency exit 2. |

### `go install`, in the same container

An install-and-launch check only.
`go install github.com/lucaf/depmag/cmd/depmag@v0.1.0`: exit 0.
Mod `v0.1.0`
`h1:+SlTx7MXas51PQedcEpGbs8turnzzs7RXI+f1vdjnJU=`. SHA-256
`6bc361bc1aead2a1cf6614c33c2618a7e9352f6edc20e1fc5f21c31117a23ab4`. The
binary printed usage, exit 2. The first-use and offline cases were not run
with it.

## Follow-up, 2026-12-22: `go install` on Linux

A later check of the `go install` route alone, on linux/arm64. It is not part
of stage C, whose result above stands as recorded on 2026-12-21. Relayed, as
*Sources* says.

| Step | Evidence |
|---|---|
| Environment | A fresh `golang:1.27.1` container: Debian 13, aarch64; `go1.27.1 linux/arm64`; git 2.47.3. `GOENV=off`; fresh `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`; `GOFLAGS` unset; default `GOPROXY`. |
| Install | `GOBIN="$S/bin" go install github.com/lucaf/depmag/cmd/depmag@v0.1.0`: exit 0; the output reads `install exit 0`. |
| Producer provenance | `go version -m`: mod `github.com/lucaf/depmag v0.1.0 h1:+SlTx7MXas51PQedcEpGbs8turnzzs7RXI+f1vdjnJU=`, the module hash stage C recorded. SHA-256 `62d6e805d97db1d4594cb86ad71576e94c2343b162d52f2aebf8e9d179642ccf`, which differs from the stage C `go install` binary's; the cause was not investigated. The screens say `produced by DepMag v0.1.0`. |
| First use | The README's example. Run 1: exit 0, with `Unclassified local modules: 1     (not counted above)` and `example.com/dep  [replace -> ./dep]`. Run 2: exit 0, with the row `example.com/dep       1      1       0     1     1`. |
| First use, offline | After `docker network disconnect`, `docker inspect` printed `{}`: the same again. |
| fzf | The three commands below, each exit 0. |
| fzf, offline | The same three results after the network was disconnected. That run reused the modules `go mod download` had fetched online in the same container. |

### fzf

`git clone https://github.com/junegunn/fzf`, checkout
`9438a918fbdefe05b1ead1fcfe598d906c3011f1` ("Quote temporary file paths in {f}
placeholders"), then `go mod download`, online, exit 0. The relayed text does
not keep the screens' spacing, so the values are given here without it. The
README's excerpt of the `impact` screen is spaced as `internal/report/impact.go`
at `v0.1.0` prints it.

**`depmag surface --cgo=0 .`**, exit 0. Build context
`linux/arm64, cgo=false, mode=readonly, tests=exclude` and
`go 1.23.0, analysed with go1.27.1`. External packages 10, external modules
7, direct roots 7:

| Direct root | REACH | LOST | SHARED | AFF | FULL |
|---|--:|--:|--:|--:|--:|
| `github.com/charlievieth/fastwalk` | 3 | 3 | 0 | 1 | 1 |
| `golang.org/x/text` | 2 | 2 | 0 | 1 | 1 |
| `github.com/junegunn/go-shellwords` | 1 | 1 | 0 | 1 | 1 |
| `github.com/mattn/go-isatty` | 2 | 1 | 1 | 1 | 1 |
| `github.com/rivo/uniseg` | 1 | 1 | 0 | 1 | 1 |
| `golang.org/x/term` | 2 | 1 | 1 | 1 | 1 |
| `golang.org/x/sys` | 1 | 0 | 1 | 0 | 0 |

Rows overlap across roots, so REACH, SHARED and AFF do not sum down the
columns.

**`depmag impact --cgo=0 . golang.org/x/sys`**, exit 0:

- `3 first-party -> golang.org/x/sys package edges cut`: from
  `github.com/junegunn/fzf/src`, `github.com/junegunn/fzf/src/tui` and
  `github.com/junegunn/fzf/src/util`, each to `golang.org/x/sys/unix`.
- `Reachable packages` 1, `Packages lost` 0, `Retained` 1,
  `through other roots` 1.
- `Root module still reachable`:
  `yes — cutting these edges does not remove the module from the target`.
- `Still reachable through` `github.com/mattn/go-isatty` and
  `golang.org/x/term`.

**`depmag who --cgo=0 --module . golang.org/x/sys`**, exit 0: owners
`github.com/mattn/go-isatty`, `golang.org/x/sys` and `golang.org/x/term`,
`shared by 3 direct roots`.

### What this does not cover

- Any platform other than linux/arm64.
- The missing-dependency case with this binary.
