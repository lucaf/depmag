# Release verification: v0.2.0

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

The evidence for stages A, B and C of `FIRST-RELEASE-SCOPE.md`'s *Installation
and first-use verification*, for the release `v0.2.0`; checks made after
publication, of `go install` and the checksum database, of Go 1.26.3, of
emulated linux/amd64, and of `make check` on the released commit; and what they
leave open. This record is not normative.

*Commit.* `3f0065ecb6a03dfe2410f3a3b6750107dbd35132`. Stage A ran on this commit
(`stageA-linux.log:38`, `stageA-macos-2.log:18`) before the tag was made, by the
tag's date measured under *Stage B*. Stage C ran on the published tag
(`stageC-linux.log:45-47`, `stageC-macos.log:35-37`), on linux/arm64 and
darwin/arm64 only (relayed by the advisor). Later checks also built the
published tag, on linux/arm64 with two Go versions (`extra-go1263.log:76-78`,
`:154-156`) and on linux/amd64 under emulation (`extra-amd64.log:74-76`).

*Sources.* Each fact below has one of these sources, named beside it or in the
heading or paragraph that introduces it:

- **A transcript or script**, cited as `file:line`. The files are listed under
  *Transcripts and scripts*; they are kept outside the repository. A value cited
  this way was read from the file. The author of this record did not run the
  checks that produced it.
- **Measured for this record**, on 2026-12-23: the author ran the command named,
  in a worktree of this repository or on the files listed.
- **Relayed by the advisor**, who ran none of it, except the reading of one ref
  that *Final-tip checks* names.
- **The owner's decision**, or explicit request. These are listed under *The
  owner's decisions*, and are relayed by the advisor.
- **Source not recorded.**

What is inferred says so. In quoted lines, `[…]` marks an omitted host name or
local path, and tabs are shown as single spaces.

## Result

| What | linux/arm64 | darwin/arm64 | linux/amd64, emulated | WSL |
|---|---|---|---|---|
| Stage A: the commit, before the tag | Run; every step as expected | Run; every step as expected, except that the network being disabled for the offline step is not shown (*Gaps*) | Not run | Not run |
| Stage C: the published tag, go1.27.1 | Run; every step as expected | Run; every step as expected, with the same exception | Not run as a stage; see the next row | Not run |
| Later check: the published tag, built and run | Run with go1.26.3, and with a go1.27.1 binary on go1.26.3; every step as expected | Not run | Run with go1.27.1; every step as expected | Not run |
| Later check: `go install` at `v0.2.0` | Run with go1.27.1; every step as expected | Not run | Run with go1.27.1; every step as expected | Not run |

"As expected" is this record's summary of the tables below, against the steps
`FIRST-RELEASE-SCOPE.md:397-405` at `3f0065e` lists for stage A. Stage C records
the same evidence (`FIRST-RELEASE-SCOPE.md:412-414` at `3f0065e`). The later
checks are not stages; they are compared with the same list. For `go install`,
the comparison leaves out the steps about a checkout and the documented `go
build` command. "Not run" is relayed by the advisor. One detail of those steps
is not shown on any platform: that `depmag surface -h` writes the flags to
standard error. The scripts send both streams to one log (`run-linux.sh:8`,
`macos-online.sh:5`, `run-linux-c.sh:7`, `macos-c-online.sh:5`,
`run-goinstall.sh:7`, `run-extra.sh:29`). In two Linux logs the flags appear
after the exit status, which the scripts print once the command has ended
(`stageA-linux.log:78-94`, `stageC-linux.log:73-103`). That suggests, by
inference, that the flags came through the other stream.

## The owner's decisions

Decisions and explicit requests of the owner, all of 2026-12-23, relayed by the
advisor:

- to publish `v0.2.0` without verifying it on WSL;
- after stage C on linux/arm64, to run stage C on darwin/arm64, and to check `go
  install` and the checksum database;
- from seven further checks the advisor listed, to run three: emulated
  linux/amd64, Go 1.26.3, and a go1.27.1 binary analysing with go1.26.3;
- to rerun `docker manifest inspect` once, after it failed (*Transcripts and
  scripts*);
- to let the candidate that adds this record also append a note to
  `FIRST-RELEASE-SCOPE.md` and correct the `go install` paragraph of
  `README.md`;
- to run `make check` on `3f0065e` on the owner's Mac (*Final-tip checks*);
- to write everything in this record, `FIRST-RELEASE-SCOPE.md` and `README.md` in
  English.

## Gaps

- **WSL is not verified.** Asked whether to publish `v0.2.0` without verifying
  it on WSL, the owner answered yes on 2026-12-23 (the owner's decision). The
  decision covers `v0.2.0` only. Whether a repository under WSL's Windows-drive
  mount is in scope is still the open question O9
  (`docs/decisions/PENDING-DECISIONS.md:2101` at `3f0065e`, measured for this
  record).
- **The published tag was verified on linux/arm64, on darwin/arm64 and on
  linux/amd64 under emulation only** (relayed by the advisor), the first two in
  stage C. Stage C ran on linux/arm64 first, on the advisor's recommendation;
  the owner had then stated no decision about other platforms (relayed by the
  advisor). The owner later asked for darwin/arm64 and chose emulated
  linux/amd64 (*The owner's decisions*).
- **Four checks the advisor listed were not chosen by the owner, and were not
  run:** `go install` on macOS, darwin/amd64, Linux with musl (Alpine), and WSL
  (relayed by the advisor).
- **linux/amd64 was not verified on amd64 hardware.** It ran under emulation on
  the owner's arm64 Mac; whether QEMU or Rosetta did the emulation was not
  recorded (relayed by the advisor).
- **`go install` at `v0.2.0` was checked on linux/arm64 and on emulated
  linux/amd64 only** (relayed by the advisor). It is not verified anywhere else,
  darwin included. It was not run on macOS because Go commands on the owner's
  Mac run with `GOPROXY=off`, a standing instruction of the owner to the
  advisor, and the owner gave no exception for this check (relayed by the
  advisor).
- **`go install` is not a supported route.** `FIRST-RELEASE-SCOPE.md:386-388` at
  `3f0065e`, written for `v0.1.0`, asks for a separate verification plan,
  approved and completed, before the route is advertised as supported;
  `:1160-1163` applies that to the route in general. No such plan exists
  (relayed by the advisor), and the checks recorded here are not one.
- **The release-identifier check did not query the checksum database.** That
  check, of `v0.2.0`, was made before publication
  (`FIRST-RELEASE-SCOPE.md:1182-1188` at `3f0065e`, itself relayed there). The
  lookup under *`go install`, Linux* was made after publication and does not
  change that.
- **Whether the proxy or the `direct` fallback served `go install` is not
  shown.** The logs say only `go: downloading github.com/lucaf/depmag v0.2.0`
  (`goinstall-linux.log:49`, `extra-amd64.log:102`).
- **No output of CI on `3f0065e` is held here.** The owner reported CI green;
  the advisor saw no CI page (relayed by the advisor). See *Final-tip checks*.
- **No `make check` result on `3f0065e` from before the tag is held here.**
  `FIRST-RELEASE-SCOPE.md:970-971` at `3f0065e` puts "final-tip `make check` and
  CI" before tag publication. For the time before the tag there is only an
  inference, from the owner's report of CI, the reflog and the workflow, that
  `make check` passed in CI. The available evidence contains no acceptance-gate
  run for `3f0065e`.
- **The local `make check` on `3f0065e` ran after the tag.** It started at
  13:41:14 UTC (`makecheck-3f0065e-2.log:24`) and the tag is dated 09:15:09 UTC
  on the same day (*Stage B*). So it is not the final-tip `make check` that
  `FIRST-RELEASE-SCOPE.md:970-971` places before the tag.
- **Whether any test was skipped in that run is not shown.** `make check` runs
  `go test` without `-v` (`Makefile:141` at `3f0065e`, measured for this
  record), which does not print skipped tests. Some tests can skip themselves,
  for example where a symbolic link cannot be made
  (`cmd/depmag/dotsroute_test.go:217` at `3f0065e`, measured for this record).
- **That run's environment is neither the acceptance gate's nor CI's.** It used
  an emptied environment and a fresh clone, on darwin/arm64 with go1.27.1 only
  (`makecheck-2.sh:8-13`, `:23`; `makecheck-3f0065e-2.log:9`). The gate runs
  `make check` in a detached worktree of the main checkout and empties no
  environment (`ai-governance/scripts/accept.sh:251-252` at `3f0065e`); CI runs
  it on `ubuntu-latest` with three Go versions
  (`.github/workflows/check.yml:23`, `:31-34` at `3f0065e`) (both measured for
  this record).
- **How the bundle was made is not recorded** (relayed by the advisor). Stage A
  cloned from `main.bundle` (`stageA.sh:4`, `:27`). What it holds was measured;
  see *Transcripts and scripts*.
- **An earlier macOS attempt stopped partway and is not counted.** The SHA-256
  of its binary differs from the counted run's; the cause was not investigated
  (relayed by the advisor). See *Earlier macOS attempt*.
- **Two go1.27.1 builds of the tag on linux/arm64 differ.** The SHA-256 in
  `extra-go1263.log:83` is not the one in `stageC-linux.log:52`, although the
  commit (`extra-go1263.log:76`, `stageC-linux.log:45`), the image ID
  (`extra-go1263.log:30`, `stageC-linux.log:2`) and the toolchain
  (`extra-go1263.log:47`, `stageC-linux.log:17`) are the same. The cause was not
  investigated (relayed by the advisor).
- **That the network was disabled for the macOS offline phases is not shown**,
  in stage A or in stage C. Each transcript shows a DNS resolution timeout and
  `curl exit 28` in one probe (`stageA-macos-2.log:182-183`,
  `stageC-macos.log:201-202`), and nothing about any interface. That Wi-Fi was
  off, in either: source not recorded.
- **Who ran the macOS offline phase of stage C is not recorded.** Claude asked
  the owner to turn Wi-Fi off, run `macos-c-offline.sh` in the owner's own
  terminal, and turn Wi-Fi back on (relayed by the advisor). That the owner did
  so: source not recorded.
- **On macOS the environment already had DepMag's own offline settings.** DepMag
  applies `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off` and `GOTOOLCHAIN=local`
  itself (`internal/gotool/gotool.go:57-72` at `3f0065e`, measured for this
  record). On macOS the scripts set the first three in every phase
  (`macos-online.sh:4`, `macos-offline.sh:4`, `macos-c-online.sh:4`,
  `macos-c-offline.sh:8`); on every platform they set the fourth
  (`stageA.sh:15`, `stageC.sh:16`, `stageC-macos.sh:16`, `goinstall.sh:15`,
  `extra.sh:19`). So, by inference, the macOS missing-dependency results do not
  show that DepMag's own setting stopped the lookup. On Linux the scripts set
  none of the first three where the binary runs (measured for this record, by
  searching every script), and `GOPROXY` was `https://proxy.golang.org,direct`
  (`stageA-linux.log:21`, `stageC-linux.log:21`, `goinstall-linux.log:21`,
  `extra-go1263.log:51`, `:130`, `extra-amd64.log:49`).
- **No online phase of stage A or C, or of the Go 1.26.3 and linux/amd64 checks,
  probes the network.** Their scripts probe in the offline phase only
  (`stageA.sh:47-52`, `stageC.sh:53-58`, `stageC-macos.sh:53-58`,
  `extra.sh:120-121`, `:136-137`). In stage A, "online" is the scripts' name for
  the phase. In the others the clones from GitHub succeeded (`stageC.sh:29`,
  `stageC-linux.log:25-26`; `stageC-macos.sh:29`, `stageC-macos.log:16-35`;
  `extra.sh:39`, `extra-go1263.log:56-76`, `:135-154`, `extra-amd64.log:54-74`),
  so the network was reachable then, by inference.
- **Coverage is narrow** (read from `stageA.sh:21-67`, `stageC.sh:21-73`,
  `stageC-macos.sh:21-73`, `goinstall.sh:22-76` and `extra.sh:59-139`). The
  scripts run the binary with no arguments and as `surface` only, never as
  `impact` or `who`, and only on the README's example and one fixture. Two Go
  versions were used: 1.27.1 on every platform run (`stageA-linux.log:17`,
  `stageA-macos-2.log:8`, `stageA-macos.log:19`, `stageC-linux.log:17`,
  `stageC-macos.log:8`, `goinstall-linux.log:17`, `extra-go1263.log:47`,
  `extra-amd64.log:45`), and 1.26.3 on linux/arm64 only
  (`extra-go1263.log:126`).
- **One mixed pair of Go versions was run, in one direction:** a binary built
  with go1.27.1, analysing with go1.26.3, on linux/arm64. The reverse direction
  and every other pair were not run (relayed by the advisor).

## Transcripts and scripts

| File | What it is |
|---|---|
| `stageA.sh`, `run-linux.sh`, `macos-online.sh`, `macos-offline.sh` | The scripts behind `stageA-linux.log` and `stageA-macos-2.log`. |
| `stageA-linux.log` | Stage A, linux/arm64. |
| `stageA-macos-2.log` | Stage A, darwin/arm64: the counted run. |
| `stageA-macos.log` | The earlier macOS attempt, not counted. |
| `stageC.sh`, `run-linux-c.sh` | The scripts behind `stageC-linux.log`. |
| `stageC-linux.log` | Stage C, linux/arm64. |
| `stageC-macos.sh`, `macos-c-online.sh`, `macos-c-offline.sh` | The scripts behind `stageC-macos.log`. |
| `stageC-macos.log` | Stage C, darwin/arm64. |
| `goinstall.sh`, `run-goinstall.sh` | The scripts behind `goinstall-linux.log`. |
| `goinstall-linux.log` | `go install` and the checksum database, linux/arm64. |
| `extra.sh`, `run-extra.sh` | The scripts behind the next two logs. |
| `extra-go1263.log` | The Go 1.26.3 and mixed-version checks, linux/arm64. |
| `extra-amd64.log` | The published tag and `go install`, linux/amd64 under emulation. |
| `extra-manifest.json` | The manifest list of `golang:1.27.1`, from `docker manifest inspect`. |
| `makecheck.sh`, `makecheck-3f0065e.log` | The first attempt at `make check` on `3f0065e`, and its log: `make check exit 2`. |
| `makecheck-2.sh`, `makecheck-3f0065e-2.log` | The second attempt, and its log: `make check exit 0`. |
| `main.bundle` | The Git bundle stage A cloned from. |

*Relayed by the advisor:* stages A and C, the `go install` check and the checks
of Go 1.26.3 and linux/amd64 were run on 2026-12-23 (UTC). Claude was used
outside this project, from the advisor's prompts, to write the scripts and to
run or coordinate the checks. How many sessions there were is not recorded, and
neither is who actually ran the macOS offline phase of stage C (*Gaps*). The
descriptions in the table are relayed too, except the two `make check` exit
statuses, which are read from the logs (*Final-tip checks*).

*Also relayed by the advisor:* the first attempt at the checks of Go 1.26.3 and
linux/amd64 stopped at `docker manifest inspect golang:1.27.1`, on an EOF from
Docker Hub's CDN, and left `extra-manifest.json` empty. On the owner's
instruction that one command was rerun once, overwriting the empty file, and the
checks continued. The wrapper then printed "all done", which
`run-extra.sh:84-86` prints only if both parts pass. `extra.sh` stops at the
first unexpected exit status among those it checks (`extra.sh:27-29`) and
`run-extra.sh` checks the disconnect before each offline phase
(`run-extra.sh:31-38`). Neither log contains a `STOP` line (measured for this
record, with `grep`).

*Relayed by the advisor:* at the owner's request, `make check` was run on
`3f0065e` on 2026-12-23, after publication, on the owner's Mac, by Claude used
outside this project, from the advisor's prompt. The advisor's script for the
first attempt set `GOWORK=off`. What the two attempts show is under *Final-tip
checks*.

*The bundle, measured for this record.* `git bundle list-heads` prints one line,
`3f0065ecb6a03dfe2410f3a3b6750107dbd35132 refs/heads/main`.
`git bundle verify` reports a complete history. That it is unchanged since stage
A cloned it is not shown.

*Comparisons, measured for this record* with `cmp`, against `README.md` at
`3f0065e`:

- The commands each log prints as run (`stageA-linux.log:96-105`,
  `stageA-macos-2.log:76-85`, `stageC-linux.log:105-114`,
  `stageC-macos.log:95-104`, `goinstall-linux.log:118-127`,
  `extra-go1263.log:265-274`, `extra-amd64.log:184-193`) are byte-identical to
  `README.md:156-163` followed by `README.md:180-181`.
- In all seven of those logs, online and offline, the run 1 lines cited below
  are byte-identical to `README.md:171-174`, and the run 2 lines to
  `README.md:187-188`.
- In each log, everything printed from `-- run 1` to the missing dependency's
  exit status is byte-identical online and offline: `stageA-linux.log:107-197`
  and `208-298`; `stageA-macos-2.log:87-177` and `185-275`;
  `stageC-linux.log:116-206` and `217-307`; `stageC-macos.log:106-196` and
  `204-294`; `goinstall-linux.log:129-219` and `230-320`;
  `extra-go1263.log:276-366` and `471-561`, and `369-459` and `564-654`;
  `extra-amd64.log:288-378` and `483-573`. The exception is the built binary in
  `extra-amd64.log`, `195-285` and `390-480`: the same lines, with `exit 2` in
  another place (see *linux/amd64, emulated*).

## Stage A, Linux

A new container from `golang:1.27.1` (`run-linux.sh:5`), image ID
`sha256:162be5298a40ed317005c8339c6de4d10d3eef336d66dc8e9259b03ab9d3a6d2`
(`stageA-linux.log:2`).

| Step | Evidence |
|---|---|
| Time | Online phase `Wed Dec 23 00:36:19 UTC 2026` (`stageA-linux.log:4`); offline phase `Wed Dec 23 00:36:41 UTC 2026` (`stageA-linux.log:203`). |
| Environment | `Debian GNU/Linux 13 (trixie)`, `DEBIAN_VERSION_FULL=13.7` (`stageA-linux.log:7`, `:12`); aarch64 (`:6`); `go version go1.27.1 linux/arm64` (`:17`); `git version 2.47.3` (`:18`). `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOFLAGS empty, GOTOOLCHAIN `local` (`:19-23`). New `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`stageA.sh:7-15`). |
| Acquisition | `git clone` of `main.bundle`, then `git checkout --detach` of the full SHA (`stageA.sh:27-29`). Git warned `remote HEAD refers to nonexistent ref, unable to checkout` (`stageA-linux.log:36`); the checkout by SHA then succeeded, and `git rev-parse HEAD` printed `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:38`). |
| Build | `go build -o depmag ./cmd/depmag` (`stageA.sh:34`): `build exit 0` (`stageA-linux.log:42`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`stageA-linux.log:39-40`). SHA-256 `5792a0fade7f77e60a11ca259a84f1d04cd9fbf3f5d35f9cc9b28fdacf35d559` (`:43`). `go version`: `depmag: go1.27.1` (`:44`). `go version -m`: `mod github.com/lucaf/depmag v0.0.0-20261222234601-3f0065ecb6a0` (`:47`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:60`), `vcs.modified=false` (`:62`). |
| Invocation outside the checkout | `depmag`: usage (`stageA-linux.log:65-72`), `exit 2` (`:64`). `depmag surface -h`: the flags (`:73-94`), `exit 2` (`:78`). The log interleaves these lines with the statuses; which status belongs to which command is inferred from `stageA.sh:40-41`, and both are 2. |
| First use | Run 1: `exit 0` (`stageA-linux.log:140`), with the README's lines (`:132-135`). Run 2: `exit 0` (`:189`), with the README's row (`:166-167`). Both screens say `produced by DepMag v0.0.0-20261222234601-3f0065ecb6a0, revision 3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:109`, `:143`). |
| Missing dependency | A copy of `internal/collect/testdata/missingdep` with a placeholder `go.sum` (`stageA.sh:60-67`): `exit 2` (`stageA-linux.log:197`). The diagnostic is quoted under *Missing dependency*. |
| Offline | `docker network disconnect`: `disconnect exit 0` (`stageA-linux.log:200`); `docker inspect` of the container's networks: `{}` (`:201`). Probe: `curl: (6) Could not resolve host: proxy.golang.org`, `curl exit 6` (`:205-206`). Run 1 `exit 0` (`:241`), with `:233-236`; run 2 `exit 0` (`:290`), with `:267-268`; missing dependency `exit 2` (`:298`). |

## Stage A, macOS

The counted run. It ran on the Mac itself, not in a container, with an emptied
environment that kept `PATH` (`macos-online.sh:3-5`, `macos-offline.sh:3-5`).

| Step | Evidence |
|---|---|
| Time | Online phase `Wed Dec 23 00:37:02 UTC 2026` (`stageA-macos-2.log:2`); offline phase `Wed Dec 23 00:43:02 UTC 2026` (`:180`). |
| Environment | `Darwin […] 25.5.0`, arm64 (`stageA-macos-2.log:4`); macOS 26.5, build 25F71 (`:5-7`); `go version go1.27.1 darwin/arm64` (`:8`); `git version 2.50.1 (Apple Git-155)` (`:9`). `go env`: GOOS `darwin`, GOARCH `arm64`, GOPROXY `off`, GOFLAGS empty, GOTOOLCHAIN `local` (`:10-14`). The script sets `GOPROXY=off GONOPROXY=none GOSUMDB=off` in both phases (`macos-online.sh:4`, `macos-offline.sh:4`), unlike Linux. New `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`stageA.sh:7-15`). |
| Acquisition | The same clone and checkout commands (`stageA.sh:27-29`); HEAD `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`stageA-macos-2.log:18`). |
| Build | `go build -o depmag ./cmd/depmag` (`stageA.sh:34`): `build exit 0` (`stageA-macos-2.log:22`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`stageA-macos-2.log:19-20`). SHA-256 `c0866e2603239d7bfcd8a65fbc947c42704c4ce7a779519d82631ec32f702194` (`:23`). `go version`: `depmag: go1.27.1` (`:24`). `go version -m`: `mod github.com/lucaf/depmag v0.0.0-20261222234601-3f0065ecb6a0` (`:27`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:40`), `vcs.modified=false` (`:42`). |
| Invocation outside the checkout | `depmag`: usage, `exit 2` (`stageA-macos-2.log:44-52`). `depmag surface -h`: the flags, `exit 2` (`:53-74`). |
| First use | Run 1: `exit 0` (`stageA-macos-2.log:120`), with the README's lines (`:112-115`). Run 2: `exit 0` (`:169`), with the README's row (`:146-147`). The producer line is the one on Linux (`:89`, `:123`). |
| Missing dependency | The same case (`stageA.sh:60-67`): `exit 2` (`stageA-macos-2.log:177`). |
| Offline | Probe: `curl: (28) Resolving timed out after 5002 milliseconds`, `curl exit 28` (`stageA-macos-2.log:182-183`). Run 1 `exit 0` (`:218`), with `:210-213`; run 2 `exit 0` (`:267`), with `:244-245`; missing dependency `exit 2` (`:275`). |

### Earlier macOS attempt

`stageA-macos.log`, not the counted run (relayed by the advisor). By the same
relay, the owner typed it into an interactive shell. It starts at
`Wed Dec 23 01:10:53 2026` and ends at `Wed Dec 23 01:45:56 2026`, with no time
zone printed (`stageA-macos.log:1`, `:189`). The file was last modified at
2026-12-23 00:45:56 UTC (measured for this record, with `stat`), so those times
are inferred to be UTC+1: the attempt began at about 00:10:53 UTC, before the
counted run, and its shell was closed after the counted run's offline phase had
begun.

It shows these steps completed: the environment (`:14-26`), with GOPROXY
`https://proxy.golang.org,direct` (`:24`) where the counted run had `off`; HEAD
`3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:33`); `status exit 0` (`:35`);
`build exit 0` (`:37`); the same `mod` line (`:44`) and `vcs.modified=false`
(`:59`); and usage, `exit 2`, twice (`:70`, `:93`).

It then stopped short of the first-use step. What follows in the log is text
being entered as a script file (`:94-177`): the whole of stage A again from the
start, partly garbled, and none of it run. The shell could not create the file:
`bash: […]: No such file or directory` (`:178`). The shell was left, with
`Command exit status: 1` (`:185-188`). There is no first-use, missing-dependency
or offline result.

Its binary's SHA-256 is
`8b121f1089fd648f71feea7f36e9ed74e30a74f3b1cf9dcc163f0a41abf5d75d` (`:39`), not
the counted run's. The cause was not investigated (relayed by the advisor).

## Stage A, WSL

Not run. See *Gaps*.

## Stage B

*Relayed by the advisor*, from the owner's pasted terminal output of 2026-12-23,
except where a line says otherwise.

1. Before the tag, `git --no-pager ls-remote --tags origin` printed only:

   ```text
   540c5e9e9c23d1c90168da112f832e8537e31bef refs/tags/v0.1.0
   996b44bc11fe0342c83153e4d2399087efc1056b refs/tags/v0.1.0^{}
   ```

2. `git --no-pager tag -a v0.2.0 -m "DepMag v0.2.0" "$SHA"` ran with `SHA` set
   to `3f0065ecb6a03dfe2410f3a3b6750107dbd35132`.
   `git --no-pager rev-parse 'v0.2.0^{commit}'` then printed
   `3f0065ecb6a03dfe2410f3a3b6750107dbd35132`.
3. `git --no-pager -c core.hooksPath=/dev/null push origin refs/tags/v0.2.0`,
   without `--force`, printed ` * [new tag]         v0.2.0 -> v0.2.0`.
4. Afterwards, `ls-remote` printed the two `v0.1.0` lines and:

   ```text
   932b5f81dc0c2eb959c17e1a6aedbfe3c113daac refs/tags/v0.2.0
   3f0065ecb6a03dfe2410f3a3b6750107dbd35132 refs/tags/v0.2.0^{}
   ```

*Measured for this record*, on the local tag: `git rev-parse v0.2.0` prints
`932b5f81dc0c2eb959c17e1a6aedbfe3c113daac`; `git cat-file -t v0.2.0` prints
`tag`; `git rev-parse 'v0.2.0^{commit}'` prints
`3f0065ecb6a03dfe2410f3a3b6750107dbd35132`. The tag object's own date, read with
`git for-each-ref` and converted to UTC, is 2026-12-23 09:15:09, which is after
both stage A runs above and before stage C and every later check.

### Final-tip checks

- **What the owner confirmed.** On 2026-12-23, relayed by the advisor: that
  everything in the repository had passed the check, and that CI was green. The
  owner named neither the command nor the commit, so this is not recorded as a
  confirmation of `make check` on `3f0065e`.
- **CI, as reported.** The owner reported "Done. CI green" after pushing `main`;
  by the order of the conversation, that was after stage A and before the tag
  was created. Afterwards the advisor read `refs/remotes/origin/main` as
  `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (all relayed by the advisor).
- **What CI runs.** Measured for this record, at `3f0065e`: `.github/workflows`
  holds one file, `check.yml`. It runs on every push to `main` and on pull
  requests (`check.yml:13-16`), and its one job runs `make check` (`:45`) on
  `ubuntu-latest` (`:23`), once each with Go 1.26.3, 1.26.8 and 1.27.1
  (`:31-34`).
- **How `main` reached `3f0065e`.** Measured for this record, from the local
  reflog of `main`: the newest entry is `3f0065e`, with the subject `commit:
  Append the v0.2.0 notes to ADR-0007, ADR-0009, ADR-0010`, so it entered as a
  direct commit and `main` has not moved since. The entry before it is `merge
  a373acc1bf6816b06cc557fa53f041134efc48d5: Fast-forward`. The reflog shows only
  how `main` moved. The acceptance gate runs `make check` before its merge
  (`ai-governance/scripts/accept.sh:251-263` at `3f0065e`), so a run that did
  not move `main` would leave no entry. The available evidence contains no
  acceptance-gate run for `3f0065e`.
- **`make check` in CI, inferred.** Since `main` has not moved from `3f0065e`,
  the CI run the owner reported was on `3f0065e`; since CI runs `make check`,
  `make check` passed in CI on `3f0065e` before the tag. This is an inference
  from the owner's report, the reflog and the workflow. No CI output was seen.
- **`make check` locally, after publication.** It passed on `3f0065e`, on the
  second attempt, on the owner's Mac (the table below). Who ran it is relayed
  (*Transcripts and scripts*). It ran after the tag, so it is not a pre-tag
  check (*Gaps*).
- **Earlier `make check` results, on other trees.** Relayed by the advisor, from
  the report of 2026-12-22 by an earlier records candidate, whose tip was
  `a373acc1bf6816b06cc557fa53f041134efc48d5`: `make check` passed on that tip,
  and in a clone of it with a further patch applied, called "the owner patch".
  Whether that patched tree equals `3f0065e`'s was not checked (relayed by the
  advisor), so neither is a result for `3f0065e`. Measured for this record:
  `a373acc` is the parent of `3f0065e`, and `git diff --stat` between them lists
  three files, ADR-0007, ADR-0009 and ADR-0010.
- **The candidate that adds this record** has its own `make check`, on its own
  tip. That is not a check of `3f0065e` either, and is reported with the
  candidate, not here.

The local run that passed. Everything here is read from the script and the log
named. The times this record gives from the two `make check` logs are
transcribed from them, not quoted:

| Step | Evidence |
|---|---|
| Environment | Emptied with `env -i`, keeping `PATH` (`makecheck-2.sh:9`). New `HOME`, `GOPATH`, `GOMODCACHE`, `GOCACHE` and `TMPDIR` (`:7-10`); `GOENV=off`, `GOFLAGS` empty, `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local` (`:11-12`). |
| Host and tools | `Darwin 25.5.0 arm64` (`makecheck-3f0065e-2.log:4`); macOS 26.5, build 25F71 (`:5-7`); `go version go1.27.1 darwin/arm64` (`:9`); `git version 2.50.1 (Apple Git-155)` (`:10`); `GNU Make 3.81` (`:11`). `go env`: GOOS `darwin`, GOARCH `arm64`, GOPROXY `off`, GOFLAGS empty, GOTOOLCHAIN `local` (`:13-17`). |
| Acquisition | `git clone -q https://github.com/lucaf/depmag src`, then `git checkout -q --detach` of the full SHA (`makecheck-2.sh:23`, `:27`): `clone exit 0`, `checkout exit 0` (`makecheck-3f0065e-2.log:19-20`). `HEAD 3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:21`). |
| Clean tree | `git status --porcelain` printed nothing before or after: `status before: []` (`makecheck-3f0065e-2.log:22`), `status after: []` (`:56`). |
| Time | Start 2026-12-23 13:41:14 UTC (`makecheck-3f0065e-2.log:24`); end 2026-12-23 13:56:46 UTC (`:54`). |
| Checks before the tests | `ok  check-fmt`, `ok  check-vet`, `ok  check-yaml` (`makecheck-3f0065e-2.log:25-27`); `OK  governance scripts` (`:39`). |
| Result | `ok  check-test` (`makecheck-3f0065e-2.log:52`), `OK  make check` (`:53`), `make check exit 0` (`:55`). |

`makecheck-3f0065e-2.log:38` reads
`accepted candidate/probe at 2641b57229df19b67976d2b2ebeeaca08ef93258`. That
commit and branch belong to a throwaway repository that the governance tests
make; the line is not an acceptance of `3f0065e` (measured for this record, from
`ai-governance/scripts/test.sh` at `3f0065e`).

The package lines (`makecheck-3f0065e-2.log:40-51`):

```text
ok   github.com/lucaf/depmag/cmd/depmag 838.241s
ok   github.com/lucaf/depmag/internal/buildctx 1.622s
ok   github.com/lucaf/depmag/internal/collect 379.949s
ok   github.com/lucaf/depmag/internal/corpusownership 32.255s
ok   github.com/lucaf/depmag/internal/corpusreport 89.917s
ok   github.com/lucaf/depmag/internal/docs 118.825s
ok   github.com/lucaf/depmag/internal/gotool 4.653s
?    github.com/lucaf/depmag/internal/model [no test files]
ok   github.com/lucaf/depmag/internal/ownership 1.796s
ok   github.com/lucaf/depmag/internal/reach 12.005s
ok   github.com/lucaf/depmag/internal/report 138.757s
ok   github.com/lucaf/depmag/internal/scopecheck 34.362s
```

*The first attempt.* `makecheck-3f0065e.log` has the same HEAD (`:21`), started
at 2026-12-23 13:24:30 UTC (`:24`), and ends with `FAIL check-test` (`:1417`)
and `make check exit 2` (`:1421`). The two scripts differ in two lines (measured
for this record, with `diff`): the log's name (`makecheck.sh:4`,
`makecheck-2.sh:4`), and `GOWORK=off`, which only the first sets
(`makecheck.sh:11`, `makecheck-2.sh:11`). `GOWORK=off` turns Go workspaces off.
The first log reports 150 failed tests, not counting subtests
(`makecheck-3f0065e.log:40-1406`). Each one, and each failed subtest, uses a
fixture with a `go.work` file: one kept under `internal/collect/testdata`, a
copy of one, or one the test writes itself (measured for this record, by
matching each failure to its fixture in the log or in the test's source at
`3f0065e`). That `GOWORK=off` caused the failures is an inference.

## Stage C, Linux

A new container from `golang:1.27.1` (`run-linux-c.sh:4`), with the image ID
stage A used (`stageC-linux.log:2`).

| Step | Evidence |
|---|---|
| Time | Online phase `Wed Dec 23 09:20:55 UTC 2026` (`stageC-linux.log:4`); offline phase `Wed Dec 23 09:21:27 UTC 2026` (`:212`). |
| Environment | `Debian GNU/Linux 13 (trixie)`, `DEBIAN_VERSION_FULL=13.7` (`stageC-linux.log:7`, `:12`); aarch64 (`:6`); `go version go1.27.1 linux/arm64` (`:17`); `git version 2.47.3` (`:18`). `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOFLAGS empty, GOTOOLCHAIN `local` (`:19-23`). New `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`stageC.sh:8-16`). |
| Acquisition | `git clone https://github.com/lucaf/depmag`, then `git checkout v0.2.0` (`stageC.sh:29-31`). `git rev-parse HEAD`: `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`stageC-linux.log:45`). `git rev-parse v0.2.0`: `932b5f81dc0c2eb959c17e1a6aedbfe3c113daac` (`:46`), the tag object of stage B. `git cat-file -t v0.2.0`: `tag` (`:47`). |
| Build | `go build -o depmag ./cmd/depmag` (`stageC.sh:40`): `build exit 0` (`stageC-linux.log:51`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`stageC-linux.log:48-49`). SHA-256 `3fa2aedafd270e8a0fd1d17eacdaf66dd043bb144141ff8f7eb848d3c6d12229` (`:52`). `go version`: `depmag: go1.27.1` (`:53`). `go version -m`: `mod github.com/lucaf/depmag v0.2.0` (`:56`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:69`), `vcs.modified=false` (`:71`). |
| Invocation outside the checkout | `depmag`: usage (`stageC-linux.log:75-82`), `exit 2`. `depmag surface -h`: the flags (`:83-103`), `exit 2`. The log prints both statuses first (`:73-74`); which belongs to which is inferred from `stageC.sh:46-47`, and both are 2. |
| First use | Run 1: `exit 0` (`stageC-linux.log:149`), with the README's lines (`:141-144`). Run 2: `exit 0` (`:198`), with the README's row (`:175-176`). Both screens say `produced by DepMag v0.2.0, revision 3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:118`, `:152`). |
| Missing dependency | The same case as stage A (`stageC.sh:66-73`): `exit 2` (`stageC-linux.log:206`). |
| Offline | `docker network disconnect`: `disconnect exit 0` (`stageC-linux.log:209`); `docker inspect` of the container's networks: `{}` (`:210`). Probe: `curl: (6) Could not resolve host: proxy.golang.org`, `curl exit 6` (`:214-215`). Run 1 `exit 0` (`:250`), with `:242-245`; run 2 `exit 0` (`:299`), with `:276-277`; missing dependency `exit 2` (`:307`). |

## Stage C, macOS

On the Mac itself, not in a container, with an emptied environment that kept
`PATH` (`macos-c-online.sh:3-5`, `macos-c-offline.sh:7-9`).

| Step | Evidence |
|---|---|
| Time | Online phase `Wed Dec 23 10:01:54 UTC 2026` (`stageC-macos.log:2`); offline phase `Wed Dec 23 10:09:41 UTC 2026` (`:199`). |
| Environment | `Darwin […] 25.5.0`, arm64 (`stageC-macos.log:4`); macOS 26.5, build 25F71 (`:5-7`); `go version go1.27.1 darwin/arm64` (`:8`); `git version 2.50.1 (Apple Git-155)` (`:9`). `go env`: GOOS `darwin`, GOARCH `arm64`, GOPROXY `off`, GOFLAGS empty, GOTOOLCHAIN `local` (`:10-14`). The scripts set `GOPROXY=off GONOPROXY=none GOSUMDB=off` in both phases (`macos-c-online.sh:4`, `macos-c-offline.sh:8`), unlike Linux. New `HOME`, `GOPATH`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`stageC-macos.sh:8-16`). |
| Acquisition | `git clone https://github.com/lucaf/depmag`, then `git checkout v0.2.0` (`stageC-macos.sh:29-31`). `git rev-parse HEAD`: `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`stageC-macos.log:35`). `git rev-parse v0.2.0`: `932b5f81dc0c2eb959c17e1a6aedbfe3c113daac` (`:36`), the tag object of stage B. `git cat-file -t v0.2.0`: `tag` (`:37`). |
| Build | `go build -o depmag ./cmd/depmag` (`stageC-macos.sh:40`): `build exit 0` (`stageC-macos.log:41`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`stageC-macos.log:38-39`). SHA-256 `c4b76873069d0bcef24dacbe8740d26d6937673f573896288b586066b1312213` (`:42`). `go version`: `depmag: go1.27.1` (`:43`). `go version -m`: `mod github.com/lucaf/depmag v0.2.0` (`:46`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:59`), `vcs.modified=false` (`:61`). |
| Invocation outside the checkout | `depmag`: usage, `exit 2` (`stageC-macos.log:63-71`). `depmag surface -h`: the flags, `exit 2` (`:72-93`). |
| First use | Run 1: `exit 0` (`stageC-macos.log:139`), with the README's lines (`:131-134`). Run 2: `exit 0` (`:188`), with the README's row (`:165-166`). Both screens say `produced by DepMag v0.2.0, revision 3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:108`, `:142`). |
| Missing dependency | The same case as stage A (`stageC-macos.sh:66-73`): `exit 2` (`stageC-macos.log:196`). |
| Offline | Probe: `curl: (28) Resolving timed out after 5003 milliseconds`, `curl exit 28` (`stageC-macos.log:201-202`). Run 1 `exit 0` (`:237`), with `:229-232`; run 2 `exit 0` (`:286`), with `:263-264`; the same producer line in both (`:206`, `:240`); missing dependency `exit 2` (`:294`). |

## Stage C, WSL

Not run. See *Gaps*.

## `go install`, Linux

A check made after publication, on linux/arm64. For emulated linux/amd64 see
*linux/amd64, emulated*. It is not part of stage C, and does not make the route
a supported one (*Gaps*). A new container from `golang:1.27.1`
(`run-goinstall.sh:4`), with the image ID stage A used
(`goinstall-linux.log:2`).

| Step | Evidence |
|---|---|
| Time | Online phase `Wed Dec 23 10:13:17 UTC 2026` (`goinstall-linux.log:4`); offline phase `Wed Dec 23 10:13:58 UTC 2026` (`:225`). |
| Environment | `Debian GNU/Linux 13 (trixie)`, `DEBIAN_VERSION_FULL=13.7` (`goinstall-linux.log:7`, `:12`); aarch64 (`:6`); `go version go1.27.1 linux/arm64` (`:17`); `git version 2.47.3` (`:18`). `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOSUMDB `sum.golang.org`, GONOSUMDB, GOPRIVATE and GOFLAGS empty, GOTOOLCHAIN `local` (`:19-26`). The script unsets GOPROXY and GOSUMDB, so these are the defaults (`goinstall.sh:15-17`). New `HOME`, `GOPATH`, `GOBIN`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`goinstall.sh:7-15`). |
| Proxy | Version list: `v0.1.0` and `v0.2.0` (`goinstall-linux.log:28-29`), `curl exit 0` (`:31`). The info for `v0.2.0` (`:33`), `curl exit 0` (`:34`), is quoted below. |
| Checksum database | Lookup of `github.com/lucaf/depmag@v0.2.0` (`goinstall.sh:36`): record number `74597767` and two hash lines (`goinstall-linux.log:36-38`), quoted below; `curl exit 0` (`:47`). |
| Install | `go install github.com/lucaf/depmag/cmd/depmag@v0.2.0` (`goinstall.sh:3`, `:39`): `install exit 0` (`goinstall-linux.log:50`). |
| Producer provenance | SHA-256 of the executable `2f35b14c420dfd0346b23b2745c359a958f5b0b007c515d3eeff65af5af54ccd` (`goinstall-linux.log:51`). `go version`: `[…]: go1.27.1` (`:52`). `go version -m`: `mod github.com/lucaf/depmag v0.2.0 h1:NfSZ8wqhG6koznbk3BujFW1i0pWu45H/i1mtcthMXPI=` (`:55`), and no `vcs` line (`:53-66`). |
| Hash from GitHub | `go mod download -json` with `GOPROXY=direct`, `GOSUMDB=off` and a separate module cache (`goinstall.sh:44-45`): `download exit 0` (`goinstall-linux.log:84`). Its values are below. |
| Invocation outside any module | `depmag`: usage, `exit 2` (`goinstall-linux.log:86-94`). `depmag surface -h`: the flags, `exit 2` (`:95-116`). |
| First use | Run 1: `exit 0` (`goinstall-linux.log:162`), with the README's lines (`:154-157`). Run 2: `exit 0` (`:211`), with the README's row (`:188-189`). Both screens say `produced by DepMag v0.2.0` and name no revision (`:131`, `:165`). |
| Missing dependency | `exit 2` (`goinstall-linux.log:219`). The script writes the fixture itself (`goinstall.sh:69-76`). Its `go.mod` and `main.go` are byte-identical to those of `internal/collect/testdata/missingdep` at `3f0065e`, which holds no other file (measured for this record, by running `goinstall.sh:70-71` and comparing with `cmp`). |
| Offline | `docker network disconnect`: `disconnect exit 0` (`goinstall-linux.log:222`); `docker inspect` of the container's networks: `{}` (`:223`). Probe: `curl: (6) Could not resolve host: proxy.golang.org`, `curl exit 6` (`:227-228`). Run 1 `exit 0` (`:263`), with `:255-258`; run 2 `exit 0` (`:312`), with `:289-290`; the same producer line in both (`:232`, `:266`); missing dependency `exit 2` (`:320`). |

The proxy's info for `v0.2.0` (`goinstall-linux.log:33`):

```text
{"Version":"v0.2.0","Time":"2026-12-22T23:46:01Z","Origin":{"VCS":"git","URL":"https://github.com/lucaf/depmag","Hash":"3f0065ecb6a03dfe2410f3a3b6750107dbd35132","Ref":"refs/tags/v0.2.0"}}
```

The checksum database's two hash lines (`goinstall-linux.log:37-38`):

```text
github.com/lucaf/depmag v0.2.0 h1:NfSZ8wqhG6koznbk3BujFW1i0pWu45H/i1mtcthMXPI=
github.com/lucaf/depmag v0.2.0/go.mod h1:9/251gnKaRJLb5ayMEzegbjUcJXBfO4DbTKOZ/jeNH0=
```

The direct download from GitHub (`goinstall-linux.log:75-82`):

| Field | Value |
|---|---|
| `Sum` | `h1:NfSZ8wqhG6koznbk3BujFW1i0pWu45H/i1mtcthMXPI=` |
| `GoModSum` | `h1:9/251gnKaRJLb5ayMEzegbjUcJXBfO4DbTKOZ/jeNH0=` |
| `Origin.VCS` | `git` |
| `Origin.URL` | `https://github.com/lucaf/depmag` |
| `Origin.Hash` | `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` |
| `Origin.Ref` | `refs/tags/v0.2.0` |

*What the hashes show.* The module hash is the same in the checksum database, in
the direct download and in the installed binary's build information
(`goinstall-linux.log:37`, `:75`, `:55`), and the `go.mod` hash is the same in
the first two (`:38`, `:76`) (measured for this record, by comparing those
lines). The direct download names `refs/tags/v0.2.0` and commit `3f0065e`. So,
by inference, the module content that the checksum database records and the
binary reports is the content of the published tag. The executable's SHA-256 is
a hash of the binary, a different thing from the module hash, and is not
expected to equal it.

## Go 1.26.3, Linux

A check made after publication, on linux/arm64. Go 1.26.3 is the version of the
`go` directive (`go.mod:3` at `3f0065e`, measured for this record). In a
`golang:1.27.1` container the tag was built with go1.27.1; in a `golang:1.26.3`
container it was built with go1.26.3, and the go1.27.1 binary was copied in
(`run-extra.sh:50-66`). In the second container both binaries ran the same
cases, analysing with that container's go1.26.3.

| Step | Evidence |
|---|---|
| Images | `golang:1.27.1`: image ID `sha256:162be5298a40ed317005c8339c6de4d10d3eef336d66dc8e9259b03ab9d3a6d2`, linux/arm64 (`extra-go1263.log:30`), the one stage A used. `golang:1.26.3`, pulled for this check (`:2-28`): image ID `sha256:2d6c80227255c3112a4d08e67ba98e58efd3846daf15d9d7d4c389565d881b1a`, linux/arm64 (`:29`). |
| Time | go1.27.1 build `Wed Dec 23 10:51:49 UTC 2026` (`extra-go1263.log:34`); online phase `Wed Dec 23 10:52:42 UTC 2026` (`:113`); offline phase `Wed Dec 23 10:53:12 UTC 2026` (`:466`). |
| Environment, go1.27.1 container | `Debian GNU/Linux 13 (trixie)`, `DEBIAN_VERSION_FULL=13.7` (`extra-go1263.log:37`, `:42`); aarch64 (`:36`); `go version go1.27.1 linux/arm64` (`:47`); `git version 2.47.3` (`:48`). `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOSUMDB `sum.golang.org`, GOFLAGS empty, GOTOOLCHAIN `local` (`:49-54`). |
| Environment, go1.26.3 container | `Debian GNU/Linux 13 (trixie)` (`extra-go1263.log:116`), but `DEBIAN_VERSION_FULL=13.5` (`:121`), where every `golang:1.27.1` container reports 13.7 (`:42`, `stageA-linux.log:12`, `stageC-linux.log:12`, `goinstall-linux.log:12`, `extra-amd64.log:40`); aarch64 (`extra-go1263.log:115`); `go version go1.26.3 linux/arm64` (`:126`); `git version 2.47.3` (`:127`). `go env`: the same values (`:128-133`). In both containers, new `HOME`, `GOPATH`, `GOBIN`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`extra.sh:12-19`). |
| Acquisition | `git clone https://github.com/lucaf/depmag`, then `git checkout v0.2.0` (`extra.sh:39-41`), in each container. HEAD `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`extra-go1263.log:76`, `:154`); `git rev-parse v0.2.0`: `932b5f81dc0c2eb959c17e1a6aedbfe3c113daac` (`:77`, `:155`); `git cat-file -t v0.2.0`: `tag` (`:78`, `:156`). |
| Build | `go build -o depmag ./cmd/depmag` (`extra.sh:52`): `build exit 0` with go1.27.1 (`extra-go1263.log:82`) and with go1.26.3 (`:160`). |
| Provenance, go1.27.1 build | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`extra-go1263.log:79-80`). SHA-256 `8d5b19f49c42e7595ac7db82e0d30d3eca2938147952dd75116377069ca644a4` (`:83`), not stage C's (*Gaps*). `go version`: `depmag: go1.27.1` (`:84`). `go version -m`: `mod github.com/lucaf/depmag v0.2.0` (`:87`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:100`), `vcs.modified=false` (`:102`). |
| Provenance, go1.26.3 build | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`extra-go1263.log:157-158`). SHA-256 `f7725a73b6d0a089f19a8f424c77c6222b8afd0a9c78bc2f13185bdb60b85566` (`:161`). `go version`: `depmag: go1.26.3` (`:162`). `go version -m`: `mod github.com/lucaf/depmag v0.2.0` (`:165`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:177`), `vcs.modified=false` (`:179`). |
| Copy of the go1.27.1 binary | `copy exit 0` (`extra-go1263.log:108`). The SHA-256 is that of the go1.27.1 build in both containers (`:109-110`), and again before the runs (`:181`). There `go version -m` reports `go1.27.1` (`:182`), the same `mod` (`:184`), revision (`:197`) and `vcs.modified=false` (`:199`). |
| Invocation outside the checkout | go1.26.3 build: usage, `exit 2` (`extra-go1263.log:201-209`); the flags, `exit 2` (`:210-231`). go1.27.1 build: usage, `exit 2` (`:233-241`); the flags, `exit 2` (`:242-263`). |
| First use, go1.26.3 build | Run 1: `exit 0` (`extra-go1263.log:309`), with the README's lines (`:301-304`). Run 2: `exit 0` (`:358`), with the README's row (`:335-336`). |
| First use, go1.27.1 build | Run 1: `exit 0` (`extra-go1263.log:402`), with the README's lines (`:394-397`). Run 2: `exit 0` (`:451`), with the README's row (`:428-429`). |
| Missing dependency | The same case as stage A (`extra.sh:84-91`): `exit 2` with the go1.26.3 build (`extra-go1263.log:366`) and with the go1.27.1 build (`:459`). |
| Offline | `disconnect exit 0` (`extra-go1263.log:463`); `docker inspect` of the container's networks: `{}` (`:464`). Probe: `curl: (6) Could not resolve host: proxy.golang.org`, `curl exit 6` (`:468-469`). go1.26.3 build: run 1 `exit 0` (`:504`), with `:496-499`; run 2 `exit 0` (`:553`), with `:530-531`; missing dependency `exit 2` (`:561`). go1.27.1 build: run 1 `exit 0` (`:597`), with `:589-592`; run 2 `exit 0` (`:646`), with `:623-624`; missing dependency `exit 2` (`:654`). |
| Screens | All eight say `produced by DepMag v0.2.0, revision 3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`extra-go1263.log:278`, `:312`, `:371`, `:405`, `:473`, `:507`, `:566`, `:600`) and `go 1.24, analysed with go1.26.3` (`:285`, `:319`, `:378`, `:412`, `:480`, `:514`, `:573`, `:607`). |

Online, the two binaries printed the same bytes from `-- run 1` to the missing
dependency's exit status (`extra-go1263.log:276-366` and `369-459`, measured for
this record, with `cmp`). Only this direction and this pair of versions were run
(*Gaps*).

## linux/amd64, emulated

A check made after publication, of the published tag and of `go install`, in a
linux/amd64 container under emulation on the owner's arm64 Mac, not on amd64
hardware (relayed by the advisor).

| Step | Evidence |
|---|---|
| Image | `golang@sha256:8b6d507b46291cf17022e79e4edcc7fefb0ee1cd66ad40088a55e429552d6f05` (`extra-amd64.log:2`), the linux/amd64 entry of `extra-manifest.json:8-11`. The local image is linux/amd64 (`extra-amd64.log:28`). |
| Time | Online phase `Wed Dec 23 10:54:32 UTC 2026` (`extra-amd64.log:32`); offline phase `Wed Dec 23 10:57:04 UTC 2026` (`:385`). |
| Environment | `Debian GNU/Linux 13 (trixie)`, `DEBIAN_VERSION_FULL=13.7` (`extra-amd64.log:35`, `:40`); x86_64 (`:34`); `go version go1.27.1 linux/amd64` (`:45`); `git version 2.47.3` (`:46`). `go env`: GOOS `linux`, GOARCH `amd64`, GOPROXY `https://proxy.golang.org,direct`, GOSUMDB `sum.golang.org`, GOFLAGS empty, GOTOOLCHAIN `local` (`:47-52`). The script unsets GOPROXY and GOSUMDB, so these are the defaults (`extra.sh:19-21`). New `HOME`, `GOPATH`, `GOBIN`, `GOMODCACHE` and `GOCACHE`, and `GOENV=off` (`extra.sh:12-19`). |
| Acquisition | `git clone https://github.com/lucaf/depmag`, then `git checkout v0.2.0` (`extra.sh:39-41`). HEAD `3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`extra-amd64.log:74`); `git rev-parse v0.2.0`: `932b5f81dc0c2eb959c17e1a6aedbfe3c113daac` (`:75`); `git cat-file -t v0.2.0`: `tag` (`:76`). |
| Build | `go build -o depmag ./cmd/depmag` (`extra.sh:52`): `build exit 0` (`extra-amd64.log:80`). |
| Provenance, built | `git status --porcelain`, before the build, printed nothing: `status exit 0` (`extra-amd64.log:77-78`). SHA-256 `a1b54e9290a66169e7f02107dc17e198ed623cf34498010cba0db808051a9811` (`:81`). `go version`: `depmag: go1.27.1` (`:82`). `go version -m`: `mod github.com/lucaf/depmag v0.2.0` (`:85`), `vcs.revision=3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`:98`), `vcs.modified=false` (`:100`). |
| Install | `go install github.com/lucaf/depmag/cmd/depmag@v0.2.0` (`extra.sh:6`, `:127`): `install exit 0` (`extra-amd64.log:103`). |
| Provenance, installed | SHA-256 of the executable `25ca6fab8b2f0f1e436774e1e597af425dca51bfd8fbb181c6551f7b186980bc` (`extra-amd64.log:104`). `go version -m`: `[…]: go1.27.1` (`:105`), `mod github.com/lucaf/depmag v0.2.0 h1:NfSZ8wqhG6koznbk3BujFW1i0pWu45H/i1mtcthMXPI=` (`:107`), the module hash of `goinstall-linux.log:37`, and no `vcs` line (`extra-amd64.log:105-118`). |
| Invocation outside the checkout | Built: usage, `exit 2` (`extra-amd64.log:120-128`); the flags, `exit 2` (`:129-150`). Installed: usage, `exit 2` (`:152-160`); the flags, `exit 2` (`:161-182`). |
| First use, built | Run 1: `exit 0` (`extra-amd64.log:228`), with the README's lines (`:220-223`). Run 2: `exit 0` (`:277`), with the README's row (`:254-255`). |
| First use, installed | Run 1: `exit 0` (`extra-amd64.log:321`), with the README's lines (`:313-316`). Run 2: `exit 0` (`:370`), with the README's row (`:347-348`). |
| Missing dependency | The same case as stage A (`extra.sh:84-91`): `exit 2`, built (`extra-amd64.log:285`) and installed (`:378`). |
| Offline | `disconnect exit 0` (`extra-amd64.log:382`); `docker inspect` of the container's networks: `{}` (`:383`). Probe: `curl: (6) Could not resolve host: proxy.golang.org`, `curl exit 6` (`:387-388`). Built: run 1 `exit 0` (`:423`), with `:415-418`; run 2 `exit 0` (`:472`), with `:449-450`; missing dependency `exit 2` (`:475`). Installed: run 1 `exit 0` (`:516`), with `:508-511`; run 2 `exit 0` (`:565`), with `:542-543`; missing dependency `exit 2` (`:573`). |
| Screens | Built, all four: `produced by DepMag v0.2.0, revision 3f0065ecb6a03dfe2410f3a3b6750107dbd35132` (`extra-amd64.log:197`, `:231`, `:392`, `:426`). Installed, all four: `produced by DepMag v0.2.0`, with no revision (`:290`, `:324`, `:485`, `:519`). |

*The order of the lines at `extra-amd64.log:475`.* In the built binary's offline
missing-dependency case, `exit 2` is printed before the diagnostic (`:476-480`),
not after it as in the other missing-dependency cases. The text of the lines is
the same as in the other runs (measured for this record, with `cmp`), and the
script required exit status 2 (`extra.sh:90-91`). The cause was not measured
(relayed by the advisor). The advisor's inference, also relayed, is that
standard output and standard error travel separately through `docker exec` and
can interleave, as at `stageA-linux.log:64` and `:78`.

## The release notes

`docs/RELEASE-NOTES-v0.2.0.md`, read at `3f0065e`, describes what had been run
when the notes were written (`:88`). In that frame it says that `go install` was
not verified for `v0.2.0` (`:70-71`), and that no binary built by one Go version
and run against another had been tested as part of verifying a release
(`:94-95`). The `go install` runs and the mixed-version run recorded here came
later and extend that evidence; they do not contradict those statements.

## Missing dependency

The placeholder `go.sum` has two lines, for `example.com/absent/pkg v1.4.2` and
`example.com/absent/pkg v1.4.2/go.mod` (`stageA.sh:65-66`, `stageC.sh:71-72`,
`stageC-macos.sh:71-72`, `goinstall.sh:74-75`, `extra.sh:88-89`), each with the
hash `h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=` (`stageA-linux.log:191`,
`stageA-macos-2.log:171`, `stageC-linux.log:200`, `stageC-macos.log:190`,
`goinstall-linux.log:213`, `extra-go1263.log:360`, `extra-amd64.log:279`).

The diagnostic, from `stageA-linux.log:192-196`:

```text
depmag: go list -pgo=off -deps -json ./...: go: downloading example.com/absent/pkg v1.4.2
main.go:3:8: module lookup disabled by GOPROXY=off

the default path performs no network access: the module cache or toolchain this project needs is not present locally.
re-run with --allow-download to fetch it
```

The same five lines are at `stageA-macos-2.log:172-176`,
`stageC-linux.log:201-205`, `stageC-macos.log:191-195`,
`goinstall-linux.log:214-218`, `extra-go1263.log:361-365` and `:454-458`, and
`extra-amd64.log:280-284` and `:373-377`; and offline at
`extra-go1263.log:556-560` and `:649-653`, and `extra-amd64.log:476-480` and
`:568-572` (measured for this record, with `cmp`). Offline in the other logs,
they are the same by the comparison under *Transcripts and scripts*.
