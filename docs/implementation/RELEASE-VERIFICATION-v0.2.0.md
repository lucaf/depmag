# Release verification: v0.2.0

The evidence for stages A, B and C of `FIRST-RELEASE-SCOPE.md`'s
*Installation and first-use verification*, for the release `v0.2.0`, a check of
`go install` and the checksum database made after publication, and what they
leave open. This record is not normative.

*Commit.* `3f0065ecb6a03dfe2410f3a3b6750107dbd35132`. Stage A ran on this
commit (`stageA-linux.log:38`, `stageA-macos-2.log:18`) before the tag was made,
by the tag's date measured under *Stage B*. Stage C ran on the published tag
(`stageC-linux.log:45-47`, `stageC-macos.log:35-37`), on linux/arm64 and
darwin/arm64 only (relayed by the advisor).

*Sources.* Each fact below has one of these sources, named beside it or in the
heading or paragraph that introduces it:

- **A transcript or script**, cited as `file:line`. The files are listed under
  *Transcripts and scripts*; they are kept outside the repository. A value cited
  this way was read from the file. The author of this record did not run the
  checks that produced it.
- **Measured for this record**, on 2026-12-23: the author ran the command named,
  in a worktree of this repository or on the files listed.
- **Relayed by the advisor**, who ran none of it, except one reading of a ref
  that *Final-tip checks* names.
- **The owner's decision.** There is one here, on WSL.
- **Source not recorded.**

What is inferred says so. In quoted lines, `[…]` marks an omitted host name or
local path, and tabs are shown as single spaces.

## Result

| Stage | linux/arm64 | darwin/arm64 | WSL |
|---|---|---|---|
| A, the commit, before the tag | Run; every step as expected | Run; every step as expected, except that the network being disabled for the offline step is not shown (*Gaps*) | Not run |
| C, the published tag | Run; every step as expected | Run; every step as expected, with the same exception | Not run |
| `go install` at `v0.2.0`, after publication, not a stage | Run; every step as expected | Not run | Not run |

"As expected" is this record's summary of the tables below, against the steps
`FIRST-RELEASE-SCOPE.md:397-405` at `3f0065e` lists for stage A. Stage C records
the same evidence (`FIRST-RELEASE-SCOPE.md:412-414`). For `go install`, the
comparison leaves out the steps about a checkout and the documented `go build`
command. "Not run" is relayed by the advisor. One detail of those steps is not
shown on any platform: that `depmag surface -h` writes the flags to standard
error. The scripts send both streams to one log (`run-linux.sh:8`,
`macos-online.sh:5`, `run-linux-c.sh:7`, `macos-c-online.sh:5`,
`run-goinstall.sh:7`). In two Linux logs the flags appear after the exit status,
which the scripts print once the command has ended (`stageA-linux.log:78-94`,
`stageC-linux.log:73-103`). That suggests, by inference, that the flags came
through the other stream.

## Gaps

- **WSL is not verified.** Asked whether to publish `v0.2.0` without verifying
  it on WSL, the owner answered "si" on 2026-12-23 (the owner's decision). The
  decision covers `v0.2.0` only. Whether a repository under WSL's Windows-drive
  mount is in scope is still the open question O9
  (`docs/decisions/PENDING-DECISIONS.md:2101` at `3f0065e`, measured for this
  record).
- **Stage C was run on linux/arm64 and darwin/arm64 only** (relayed by the
  advisor). It ran on linux/arm64 first, on the advisor's recommendation, and on
  darwin/arm64 later the same day; the owner stated no decision about other
  platforms (relayed by the advisor).
- **`go install` at `v0.2.0` was checked on linux/arm64 only** (relayed by the
  advisor). It is not verified on any other platform, darwin/arm64 included. It
  was not run on macOS because Go commands on the owner's Mac run with
  `GOPROXY=off`, a standing instruction of the owner to the advisor, and the
  owner gave no exception for this check (relayed by the advisor).
- **`go install` is not a supported route.** `FIRST-RELEASE-SCOPE.md:386-388` at
  `3f0065e`, written for `v0.1.0`, asks for a separate verification plan,
  approved and completed, before the route is advertised as supported;
  `:1160-1163` applies that to the route in general. No such plan exists
  (relayed by the advisor), and the check recorded here is not one.
- **The release-identifier check did not query the checksum database.** That
  check, of `v0.2.0`, was made before publication
  (`FIRST-RELEASE-SCOPE.md:1182-1188` at `3f0065e`, itself relayed there). The
  lookup under *`go install`, Linux* was made after publication and does not
  change that.
- **Whether the proxy or the `direct` fallback served `go install` is not
  shown.** The log says only `go: downloading github.com/lucaf/depmag v0.2.0`
  (`goinstall-linux.log:49`).
- **CI on `3f0065e` was not seen.** After pushing `main` the owner wrote "Done.
  CI green"; the advisor saw no CI page (relayed by the advisor). When that was,
  relative to the tag, is not recorded.
- **No `make check` result for `3f0065e` was reported or seen** (relayed by the
  advisor). This is separate from CI. What exists is for other commits or trees;
  see *Final-tip checks*.
- **The final-tip step is not shown to have been met before the tag.**
  `FIRST-RELEASE-SCOPE.md:970-971` at `3f0065e` puts "final-tip `make check` and
  CI" before tag publication. By the two gaps above, this record has no `make
  check` result for that commit, and only a relayed statement about CI, whose
  time relative to the tag is not recorded. It has no record of a waiver.
- **How the bundle was made is not recorded** (relayed by the advisor). Stage A
  cloned from `main.bundle` (`stageA.sh:4`, `:27`). What it holds was measured;
  see *Transcripts and scripts*.
- **An earlier macOS attempt stopped partway and is not counted.** The SHA-256
  of its binary differs from the counted run's; the cause was not investigated.
  See *Earlier macOS attempt*.
- **That the network was disabled for the macOS offline phases is not shown**,
  in stage A or in stage C. Each transcript shows a DNS resolution timeout and
  `curl exit 28` in one probe (`stageA-macos-2.log:182-183`,
  `stageC-macos.log:201-202`), and nothing about any interface. That Wi-Fi was
  off, in either: source not recorded.
- **Who ran the macOS offline phase of stage C is not recorded.** The session
  asked the owner to turn Wi-Fi off, run `macos-c-offline.sh` in the owner's own
  terminal, and turn Wi-Fi back on (relayed by the advisor). That the owner did
  so: source not recorded.
- **On macOS the environment already had DepMag's own offline settings.** DepMag
  applies `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off` and `GOTOOLCHAIN=local`
  itself (`internal/gotool/gotool.go:57-72` at `3f0065e`, measured for this
  record). On macOS the scripts set the first three in every phase
  (`macos-online.sh:4`, `macos-offline.sh:4`, `macos-c-online.sh:4`,
  `macos-c-offline.sh:8`); on every platform they set the fourth
  (`stageA.sh:15`, `stageC.sh:16`, `stageC-macos.sh:16`, `goinstall.sh:15`). So,
  by inference, the macOS missing-dependency results do not show that DepMag's
  own setting stopped the lookup. On Linux the scripts set none of the first
  three where the binary runs (measured for this record, by searching every
  script), and `GOPROXY` was `https://proxy.golang.org,direct`
  (`stageA-linux.log:21`, `stageC-linux.log:21`, `goinstall-linux.log:21`).
- **No online phase of stage A or C probes the network.** The stage scripts
  probe in the offline phase only (`stageA.sh:47-52`, `stageC.sh:53-58`,
  `stageC-macos.sh:53-58`). In stage A, "online" is the scripts' name for the
  phase. In stage C the clones from GitHub succeeded (`stageC.sh:29`,
  `stageC-linux.log:25-26`; `stageC-macos.sh:29`, `stageC-macos.log:16-35`), so
  the network was reachable then, by inference.
- **Coverage is narrow** (read from `stageA.sh:21-67`, `stageC.sh:21-73`,
  `stageC-macos.sh:21-73` and `goinstall.sh:22-76`). The scripts run the binary
  with no arguments and as `surface` only, never as `impact` or `who`, and only
  on the README's example and one fixture. The Go version is 1.27.1 in every
  transcript (`stageA-linux.log:17`, `stageA-macos-2.log:8`,
  `stageA-macos.log:19`, `stageC-linux.log:17`, `stageC-macos.log:8`,
  `goinstall-linux.log:17`), not the minimum 1.26.3 (`README.md:114-115` at
  `3f0065e`), and each of those lines says arm64, so none is from an amd64
  machine.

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
| `main.bundle` | The Git bundle stage A cloned from. |

*Relayed by the advisor:* stages A and C and the `go install` check were run on
2026-12-23 (UTC) by one Claude session outside this project and without its
governance. The owner started it with prompts the advisor wrote; the session
wrote the scripts from those prompts and ran them, except for the macOS offline
phase of stage C (*Gaps*). The descriptions in the table are relayed too.

*The bundle, measured for this record.* `git bundle list-heads` prints one line,
`3f0065ecb6a03dfe2410f3a3b6750107dbd35132 refs/heads/main`.
`git bundle verify` reports a complete history. That it is unchanged since stage
A cloned it is not shown.

*Comparisons, measured for this record* with `cmp`, against `README.md` at
`3f0065e`:

- The commands each log prints as run (`stageA-linux.log:96-105`,
  `stageA-macos-2.log:76-85`, `stageC-linux.log:105-114`,
  `stageC-macos.log:95-104`, `goinstall-linux.log:118-127`) are byte-identical to
  `README.md:156-163` followed by `README.md:180-181`.
- In all five of those logs, online and offline, the run 1 lines cited below are
  byte-identical to `README.md:171-174`, and the run 2 lines to
  `README.md:187-188`.
- In each log, everything printed from `-- run 1` to the missing dependency's
  exit status is byte-identical online and offline: `stageA-linux.log:107-197`
  and `208-298`; `stageA-macos-2.log:87-177` and `185-275`;
  `stageC-linux.log:116-206` and `217-307`; `stageC-macos.log:106-196` and
  `204-294`; `goinstall-linux.log:129-219` and `230-320`.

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
the counted run's. The cause was not investigated.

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
both stage A runs above and before both stage C runs and the `go install` check.

### Final-tip checks

- **CI.** Relayed by the advisor: after pushing `main` the owner wrote "Done. CI
  green", and the advisor saw no CI page. Afterwards the advisor read
  `refs/remotes/origin/main` as `3f0065ecb6a03dfe2410f3a3b6750107dbd35132`.
- **`make check`.** Relayed by the advisor: no result for `3f0065e` was reported
  or seen. Separately, relayed from the records candidate's report of
  2026-12-22: `make check` passed on that candidate's tip
  `a373acc1bf6816b06cc557fa53f041134efc48d5`, and in a clone of `a373acc` with
  the owner patch applied. Nobody checked whether that patched tree equals
  `3f0065e`'s, so neither result is a result for `3f0065e`. Measured for this
  record: `a373acc` is the parent of `3f0065e`, and `git diff --stat` between
  them lists three files, ADR-0007, ADR-0009 and ADR-0010.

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

A check made after publication, on linux/arm64 only. It is not part of stage C,
and does not make the route a supported one (*Gaps*). A new container from
`golang:1.27.1` (`run-goinstall.sh:4`), with the image ID stage A used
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
lines). The direct download names `refs/tags/v0.2.0` and commit `3f0065e`. So, by
inference, the module content that the checksum database records and the binary
reports is the content of the published tag. The executable's SHA-256 is a hash
of the binary, a different thing from the module hash, and is not expected to
equal it.

## Missing dependency

The placeholder `go.sum` has two lines, for `example.com/absent/pkg v1.4.2` and
`example.com/absent/pkg v1.4.2/go.mod` (`stageA.sh:65-66`, `stageC.sh:71-72`,
`stageC-macos.sh:71-72`, `goinstall.sh:74-75`), each with the hash `h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=`
(`stageA-linux.log:191`, `stageA-macos-2.log:171`, `stageC-linux.log:200`,
`stageC-macos.log:190`, `goinstall-linux.log:213`).

The diagnostic, from `stageA-linux.log:192-196`:

```text
depmag: go list -pgo=off -deps -json ./...: go: downloading example.com/absent/pkg v1.4.2
main.go:3:8: module lookup disabled by GOPROXY=off

the default path performs no network access: the module cache or toolchain this project needs is not present locally.
re-run with --allow-download to fetch it
```

The same five lines are at `stageA-macos-2.log:172-176`,
`stageC-linux.log:201-205`, `stageC-macos.log:191-195` and
`goinstall-linux.log:214-218` (measured for this record, with `cmp`), and offline
in each log, by the comparison under *Transcripts and scripts*.
