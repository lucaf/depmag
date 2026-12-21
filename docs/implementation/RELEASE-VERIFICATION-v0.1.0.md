# Release verification: v0.1.0

The evidence for stages A and C of `FIRST-RELEASE-SCOPE.md`'s
*Installation and first-use verification*, for the release `v0.1.0`, on the
owner's decisions of 2026-12-21. This record is not normative.

*Commit.* `996b44bc11fe0342c83153e4d2399087efc1056b`, the final
release-preparation commit. Measured on 2026-12-21 in this repository:
`git rev-parse main` and `git rev-parse 'v0.1.0^{commit}'` both print it.
That the published tag points to it is relayed, from stage C below.

*Source and limit.* Every fact in the tables below is **relayed**, from the
owner's terminal output as pasted to the advisor session on 2026-12-21. The
raw logs were not kept, and this record reproduced none of it. Where a
value is inferred rather than printed, the table says so.

## Gaps

- **WSL is not verified.** Stage A was not run on WSL: no WSL environment
  was available. The owner decided on 2026-12-21 to publish `v0.1.0`
  without it, and may run it later. Whether a repository under the Windows
  drive mount is in scope is the open question
  `docs/decisions/PENDING-DECISIONS.md` O9.
- **The Linux build's exit status was not captured** in stage A. That the
  build succeeded is inferred from the binary and its build information.
- **On macOS, `GOPROXY` was `off`**, inherited from the owner's shell, not
  the default the Linux runs used.
- **The first Linux offline attempt does not count.** It ran while the
  container was still connected: `docker inspect` showed the bridge
  network. It was redone after `docker network disconnect`.
- **`go install` was checked to install and launch only.** The first-use
  and offline cases were not run with that binary.
- **The raw logs were not kept.**

## Stage A, Linux

A fresh `golang:1.27.1` Docker container on the owner's Mac.

| Step | Evidence |
|---|---|
| Environment | Debian GNU/Linux 13 (trixie) 13.7, aarch64; `go1.27.1 linux/arm64`; git 2.47.3. `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOFLAGS empty, GOTOOLCHAIN `local`. Fresh `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`; `GOENV=off`. |
| Acquisition | A git bundle of `main` made on the owner's Mac; `git checkout --detach 996b44b`; `git rev-parse HEAD` printed `996b44bc11fe0342c83153e4d2399087efc1056b`. |
| Build | `go build -o depmag ./cmd/depmag`. Exit status not captured; success inferred from the binary and its build information. |
| Producer provenance | `git status --porcelain` empty. SHA-256 `0465df60612dce471130719bd5a31b34557f1a2261033e00288bd5d2aa25829c`. `go version -m`: mod `v0.0.0-20261221131547-996b44bc11fe`, `vcs.revision` 996b44b…, `vcs.modified=false`. |
| Invocation outside the checkout | From a directory outside any module: `depmag` with no arguments printed usage, exit 2; `depmag surface -h` printed the flags, exit 2. |
| First use | The README's example. Run 1: exit 0, with `Unclassified local modules: 1     (not counted above)` and `example.com/dep  [replace -> ./dep]`. Run 2: exit 0, with the row `example.com/dep       1      1       0     1     1`. Standard-library packages loaded: 30. |
| Missing dependency | The `missingdep` fixture (`internal/collect/testdata/missingdep`) with a placeholder `go.sum`: exit 2, with `module lookup disabled by GOPROXY=off` and `re-run with --allow-download to fetch it`. |
| Offline | After `docker network disconnect`, `docker inspect` printed `{}`: run 1 exit 0, run 2 exit 0, missing dependency exit 2, with the same screens. An earlier attempt, made while connected, does not count (*Gaps*). |

## Stage A, macOS

| Step | Evidence |
|---|---|
| Environment | macOS 26.5 (25F71), arm64; `go1.27.1 darwin/arm64`; git 2.50.1 (Apple Git-155). `go env`: GOOS `darwin`, GOARCH `arm64`, GOPROXY `off` (inherited from the owner's shell), GOFLAGS empty, GOTOOLCHAIN `local`. Fresh `HOME` and caches; `GOENV=off`. |
| Acquisition | The same bundle; `git rev-parse HEAD` printed 996b44b…. |
| Build | `go build -o depmag ./cmd/depmag`, exit 0. |
| Producer provenance | `git status --porcelain` empty. SHA-256 `63715a6270b94f7587975b0450be34d4a9553b5869d001d0427087a1d2c543da`. `go version -m`: mod `v0.0.0-20261221131547-996b44bc11fe`, `vcs.modified=false`. |
| Invocation outside the checkout | Usage, exit 2, for both invocations. |
| First use | Run 1 and run 2: exit 0, with the README's lines. Standard-library packages loaded: 28. |
| Missing dependency | Exit 2. |
| Offline | With Wi-Fi off, on the owner's statement: the same results. |

## Stage A, WSL

Not run. See *Gaps*.

## Stage C, Linux

A fresh `golang:1.27.1` container with the default `GOPROXY`; Debian 13,
aarch64; go1.27.1; git 2.47.3.

| Step | Evidence |
|---|---|
| Acquisition | `git clone https://github.com/lucaf/depmag`, `git checkout v0.1.0`; `git rev-parse HEAD` printed 996b44b…. |
| Build | `go build -o depmag ./cmd/depmag`, exit 0. |
| Producer provenance | `git status --porcelain` empty. SHA-256 `900c52f07ba2535bd035820d27daa84be3ebd6e13db37fbe09d14533363cb9df`. `go version -m`: mod `github.com/lucaf/depmag v0.1.0`, `vcs.modified=false`. The screen's producer line: `produced by DepMag v0.1.0, revision 996b44b…`. |
| Invocation outside the checkout | Usage, exit 2, for both invocations. |
| First use | Run 1 and run 2: exit 0. |
| Missing dependency | Exit 2. |
| Offline | After `docker network disconnect`, `docker inspect` printed `{}`: run 1 and run 2 exit 0, missing dependency exit 2. |

### `go install`, in the same container

An install-and-launch check only.
`go install github.com/lucaf/depmag/cmd/depmag@v0.1.0`: exit 0.
`go version -m`: mod `v0.1.0`
`h1:+SlTx7MXas51PQedcEpGbs8turnzzs7RXI+f1vdjnJU=`. SHA-256
`6bc361bc1aead2a1cf6614c33c2618a7e9352f6edc20e1fc5f21c31117a23ab4`. The
binary printed usage, exit 2. The first-use and offline cases were not run
with it.
