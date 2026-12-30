# Release verification: v0.3.0

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

The evidence for stages A, B and C of `FIRST-RELEASE-SCOPE.md`'s *Installation
and first-use verification*, for the release `v0.3.0`; what is known of the
checks of the release commit; what was observed on the way; and what stays
open. This record is not normative.

*Commit.* `d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3`. Stage A ran on this
commit, before the tag was made, by the tag's date measured under *Stage B*.
Stage C ran on the published tag, which names the same commit. Both ran on
linux/arm64, in a container, and on darwin/arm64.

*Sources.* Each fact below has one of these sources, named beside it or in the
heading or paragraph that introduces it:

- **A log or script**, cited by its name as *Logs and scripts* explains. A value
  cited this way was read from the file. The author of this record did not run
  the commands that produced it.
- **Measured for this record**, on 2026-12-26: the author ran the command named,
  in a worktree of this repository or on the files listed.
- **Relayed by the advisor**, from the owner's pasted terminal output or from
  what the owner reported, as each place says.
- **Relayed from the outside agent**: the public CI run only. The brief for this
  record names that agent so, and speaks separately of the agent that ran the
  stages. Whether they are the same is not recorded.
- **The owner's statement**: that the network was disabled for the macOS offline
  phases.
- **The owner's decision.** These are listed under *The owner's decisions*, and
  reached this record in the brief for it.

What is inferred says so. `[…]` marks an omitted name or local path.

## Result

| What | linux/arm64, in a container | darwin/arm64 | WSL |
|---|---|---|---|
| Stage A: the commit, before the tag, go1.27.1 | Run; every step as expected | Run; every step as expected. That the network was disabled for the offline phase is the owner's statement, not a measurement | Not run |
| Stage C: the published tag, go1.27.1 | Run; every step as expected | Run; every step as expected, with the same reservation | Not run |

"As expected" is this record's summary of the tables below, against the steps
that `FIRST-RELEASE-SCOPE.md:397-405` at `d13d8d9` lists for stage A. Stage C
records the same evidence (`FIRST-RELEASE-SCOPE.md:412-414` at `d13d8d9`). In
the eight phases, no `summary.log` has a `STOP` or a `NOT AS EXPECTED` line, and
each ends with `END: every exit status was the expected one` (measured for this
record, with `grep`).

## The owner's decisions

All of 2026-12-26:

- the identifier is `v0.3.0`;
- stages A and C run on linux/arm64, in a container, and on darwin/arm64;
- WSL is not verified for `v0.3.0`;
- the README is restructured before the release;
- for the macOS offline phases, the owner's statement that the network is
  disabled suffices, and nothing probes it.

## Gaps

- **WSL is not verified**, by the owner's decision above, which covers `v0.3.0`
  only. Whether a repository under WSL's Windows-drive mount is in scope is
  still the open question O9 (`docs/decisions/PENDING-DECISIONS.md:2101` at
  `d13d8d9`, measured for this record).
- **That the network was disabled for the macOS offline phases was not
  measured**, in stage A or in stage C. See *The macOS offline phases*.
- **No output of the check before the tag was kept** (relayed by the advisor).
  So this record does not show that the remote held no `v0.3.0` before the push.
- **The push of the tag is not shown.** This record holds neither its command nor
  its output, only what the remote listed afterwards.
- **How the identifier was found to be unused is not recorded.**
  `FIRST-RELEASE-SCOPE.md:1244-1245` at `d13d8d9` says that the owner reported
  it unused, and that the brief did not say how that was checked.
- **No output of CI on the release commit is held here.** Both reports of it are
  relayed, and neither says whether the run ended before the tag was made. See
  *The checks of the release commit*.
- **No log of the two acceptance-gate runs is held here**, and the cause of the
  first one's slowness is open. See *The checks of the release commit*.
- **Coverage is narrow** (read from `A/scripts/online.sh:43-52`,
  `C/scripts/online.sh:52-61` and `A/scripts/common.sh:53-88`). The binary ran
  with no arguments and as `surface` only, never as `impact` or `who`, and only
  on the README's example and one fixture. One Go version was used, 1.27.1.
- **Not run for `v0.3.0`:** `go install`; a build with Go 1.26.3, the version of
  the `go` directive, outside CI; a binary built with one Go version analysing
  with another; linux/amd64, outside CI; and darwin/amd64. The stage scripts
  contain none of these, and no other run is known to this record. What
  `RELEASE-VERIFICATION-v0.2.0.md` says of some of them is for `v0.2.0`.
- **Who ran each phase is not shown by the logs.** The brief says that an agent
  ran the stages. `macos-offline.sh` says it is for the owner, in the owner's own
  terminal (`A/scripts/macos-offline.sh:2-3`), but its log cannot show who
  answered `yes`: that the statement is the owner's rests on the brief.
- **No online phase of stage A probes the network.** "Online" is the scripts'
  name for the phase. In stage C the clone from GitHub succeeded in the same
  phase, so the network was reachable then, by inference.
- **How the bundle was made is not recorded.** What it holds was measured; see
  *Logs and scripts*.
- **An unlogged rehearsal.** Each stage's macOS work folder also holds a folder
  named `rehearsal-network-on`, with a first-use example and the two
  missing-dependency copies in it, made after the online phase and before the
  offline one: 2026-12-26 19:33:51 UTC in stage A and 19:46:26 UTC in stage C
  (measured for this record, with `stat`). By its name, it is a rehearsal of the
  offline script with the network on. No log of it is among the files, and it is
  not counted here.

## Logs and scripts

The files are outside the repository, under `/tmp`, where they were read on
2026-12-26: `depmag-v030-stage-a`, `depmag-v030-stage-c` and
`depmag-v030-main.bundle`. In this record:

- `A/` and `C/` stand for the two stage folders. Scripts are cited as
  `A/scripts/online.sh:25`.
- A log folder is cited without the `logs` folder that holds it:
  `A/linux-online` is `logs/linux-online` of stage A. `A/macos-offline` stands for
  `logs/macos-offline-20261226T194113Z` and `C/macos-offline` for
  `logs/macos-offline-20261226T195116Z`.
- Each command *NAME* left *NAME*`.cmd`, the command; *NAME*`.out` and
  *NAME*`.err`, its standard output and standard error, kept apart; and
  *NAME*`.exit`, its exit status; a `.cwd` file has the folder it ran in
  (`A/scripts/common.sh:2`, `:13-24`). In the
  tables, a name in parentheses is that command's files in the folder the
  table's heading names.
- Each folder's `summary.log` lists the commands in order, with the status each
  gave and the one expected. The script stops at the first that differs
  (`A/scripts/common.sh:7-11`).

| Folder or file | What it is |
|---|---|
| `A/linux-host`, `C/linux-host` | The host's side of the Linux phases: the image, the container, its networks. |
| `A/linux-online`, `A/linux-offline` | Stage A, linux/arm64. |
| `A/macos-online`, `A/macos-offline` | Stage A, darwin/arm64. |
| `C/linux-online`, `C/linux-offline` | Stage C, linux/arm64. |
| `C/macos-online`, `C/macos-offline` | Stage C, darwin/arm64. |
| `A/scripts`, `C/scripts` | `linux.sh`, `macos-online.sh` and `macos-offline.sh` start the phases; `online.sh` and `offline.sh` are the phases; `common.sh` is shared, and is the same file in both stages (measured for this record, with `diff`). |
| `depmag-v030-main.bundle` | The Git bundle stage A cloned. |

Stage A's folder also holds `reading`, with a checkout of `d13d8d9`, and
`toolcheck.HhqL`, with an almost empty home folder. No log or script names them,
and nothing here rests on them (measured for this record, with `grep`).

*The bundle, measured for this record.* `git bundle list-heads` prints one line,
`d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3 refs/heads/main`. `git bundle verify`
reports a complete history. Its SHA-256 is
`9e395764f66846cd08748b097f2682bc9a1730a99a978ba3c1155078f0db0e30`, the one stage
A logged on the host, in the container and on macOS (`bundle-sha256.out` in
`A/linux-host`, `A/linux-online` and `A/macos-online`).

*The environment of every phase.* The commands of a phase ran from an emptied
environment that kept `PATH` (`A/scripts/linux.sh:28`, `:37`,
`A/scripts/macos-online.sh:4`, `A/scripts/macos-offline.sh:15`, and the
corresponding lines in `C/scripts`), with `HOME`, `GOPATH`, `GOMODCACHE` and
`GOCACHE` in folders made for the stage, `GOENV=off` and `GOTOOLCHAIN=local`
(`A/scripts/common.sh:90-93`). Unlike the macOS phases of `v0.2.0`, none set
`GOPROXY`, `GONOPROXY` or `GOSUMDB`: no script and no logged environment names
them, except the script line that prints `GOPROXY` (measured for this record,
with `grep`). The offline phases reuse the online phase's folders and binary.

*Comparisons, measured for this record* with `cmp`, against `README.md` at
`d13d8d9`:

- In all eight phases, the first-use commands run (`first-use.commands`) are
  byte-identical to `README.md:77-84` followed by `README.md:108-109`. Run 1 is
  the command `first-use-08` and run 2 is `first-use-10`.
- In all eight, the lines of run 1 that the README quotes, `first-use-08.out:25-28`,
  are byte-identical to `README.md:99-102`, and those of run 2,
  `first-use-10.out:25-26`, to `README.md:116-117`.
- In both online phases of stage C, the install commands run
  (`install.commands`) are byte-identical to `README.md:50-53`.
- On each platform and in each stage, every first-use and missing-dependency
  command gave the same standard output, standard error and exit status online
  and offline. The offline scripts made this comparison, and their logs give it
  (`A/scripts/offline.sh:26-30`; lines 30-66 of each offline `summary.log`).
- Between the stages, on each platform, the two first-use screens differ in one
  line, the one that names the producer. Between the platforms, within a stage,
  they differ in the platform's name and in the number of standard-library
  packages loaded, 30 on linux/arm64 and 28 on darwin/arm64.

## Stage A, Linux

A new container from `golang:1.27.1`, with nothing mounted
(`A/scripts/linux.sh:21`; `container-image` in `A/linux-host`), image ID
`sha256:162be5298a40ed317005c8339c6de4d10d3eef336d66dc8e9259b03ab9d3a6d2`, the
one the record of `v0.2.0` names. Names in parentheses are in `A/linux-online`,
unless the row says otherwise.

| Step | Evidence |
|---|---|
| Time | Online phase `Sat Dec 26 19:33:12 UTC 2026`; offline phase `Sat Dec 26 19:33:26 UTC 2026` (`date` in each folder). |
| Environment | `Debian GNU/Linux 13 (trixie)`, `DEBIAN_VERSION_FULL=13.7` (`os-release`); aarch64 (`arch`); `go version go1.27.1 linux/arm64` (`go-version`); `git version 2.47.3` (`git-version`). `go env`: GOOS `linux`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOFLAGS empty, GOTOOLCHAIN `local` (`go-env`). |
| Acquisition | `git clone` of the bundle, then `git checkout --detach` of the full SHA (`A/scripts/online.sh:25-27`). Git warned `remote HEAD refers to nonexistent ref, unable to checkout` (`clone.err`); the checkout by SHA then succeeded, and `git rev-parse HEAD` printed `d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3` (`rev-parse`). |
| Build | `go build -o depmag ./cmd/depmag`: exit 0 (`build`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing (`status-before-build`). SHA-256 `ec5844439f82c4d4c47707b9195f128780aeb384897db89e0205b28810161fac` (`binary-sha256`). `go version`: `depmag: go1.27.1` (`binary-go-version`). `go version -m`: `mod github.com/lucaf/depmag v0.0.0-20261226161532-d13d8d9f6052`, `vcs.revision=d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3`, `vcs.modified=false` (`binary-go-version-m`). |
| Invocation outside the checkout | In a folder where `go env GOMOD` prints `/dev/null` (`outside-gomod`): `depmag` printed usage on standard error, exit 2 (`no-arguments`). `depmag surface -h` printed the flags on standard error and nothing on standard output, exit 2 (`surface-h`). |
| First use | Run 1: exit 0, with the README's lines (`first-use-08`). Run 2: exit 0, with the README's row (`first-use-10`). Before them, the README's `mktemp -d` gave a new module cache with no entry in it (`summary.log:28`). Both screens say `produced by DepMag v0.0.0-20261226161532-d13d8d9f6052, revision d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3`. |
| Missing dependency | Two copies of `internal/collect/testdata/missingdep`: as it is, exit 2 (`missing-plain`); with a placeholder `go.sum` added, exit 2 (`missing-with-go-sum`). Nothing on standard output in either. The messages are under *Missing dependency*. |
| Offline | `docker network disconnect`: exit 0 (`disconnect` in `A/linux-host`). `docker inspect` of the container's networks printed `{}` before the phase and again after it (`networks-after`, `networks-end` in `A/linux-host`). In `A/linux-offline`: the same binary, by its SHA-256 (`summary.log:6`); run 1 exit 0 and run 2 exit 0, with the README's lines; both missing-dependency runs exit 2; the same output as online. |

## Stage A, macOS

On the Mac itself, not in a container. Names in parentheses are in
`A/macos-online`, unless the row says otherwise.

| Step | Evidence |
|---|---|
| Time | Online phase `Sat Dec 26 19:32:36 UTC 2026`; offline phase `Sat Dec 26 19:41:13 UTC 2026` (`date` in each folder). |
| Environment | `Darwin 25.5.0 arm64` (`arch`); macOS 26.5, build 25F71 (`os-release`); `go version go1.27.1 darwin/arm64` (`go-version`); `git version 2.50.1 (Apple Git-155)` (`git-version`). `go env`: GOOS `darwin`, GOARCH `arm64`, GOPROXY `https://proxy.golang.org,direct`, GOFLAGS empty, GOTOOLCHAIN `local` (`go-env`). |
| Acquisition | The same clone and checkout commands; HEAD `d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3` (`rev-parse`). |
| Build | `go build -o depmag ./cmd/depmag`: exit 0 (`build`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing (`status-before-build`). SHA-256 `6d84bb3e1c9552d4c2314e3911347511c5a7b92ddf61f0c1208ca97fa145bbb7` (`binary-sha256`). `go version`: `depmag: go1.27.1` (`binary-go-version`). `go version -m`: the same `mod`, `vcs.revision` and `vcs.modified=false` as on Linux (`binary-go-version-m`). |
| Invocation outside the checkout | As on Linux: usage, exit 2 (`no-arguments`); the flags on standard error, exit 2 (`surface-h`). |
| First use | Run 1: exit 0, with the README's lines (`first-use-08`). Run 2: exit 0, with the README's row (`first-use-10`). The new module cache had no entry in it (`summary.log:28`). The producer line is the one on Linux. |
| Missing dependency | The same two cases: exit 2 (`missing-plain`), exit 2 (`missing-with-go-sum`), nothing on standard output. |
| Offline phase, results | In `A/macos-offline`: the same binary, by its SHA-256 (`summary.log:6`); run 1 exit 0 and run 2 exit 0, with the README's lines; both missing-dependency runs exit 2; the same output as online. That the network was disabled is the owner's statement: see *The macOS offline phases*. |

## Stage A, WSL

Not run. See *Gaps*.

## Stage B

The tag `v0.3.0` is an annotated tag.

*Measured for this record*, on the local tag: `git rev-parse v0.3.0` prints
`cb25f8f2bf41e5ec8319f575054993e41e8f6a48`; `git cat-file -t v0.3.0` prints
`tag`; `git rev-parse 'v0.3.0^{commit}'` prints
`d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3`; its message is `DepMag v0.3.0`. The
tag object's own date, read with `git for-each-ref` and converted to UTC, is
2026-12-26 19:44:04. That is after every phase of stage A above and before
every phase of stage C.

*Relayed by the advisor*, from the owner's pasted terminal output: after
publication, the remote listed

```text
cb25f8f2bf41e5ec8319f575054993e41e8f6a48 refs/tags/v0.3.0
d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3 refs/tags/v0.3.0^{}
```

No output of the check before the tag was kept (*Gaps*). Stage C, which cloned
from GitHub, got the same tag object and the same commit (`rev-parse-tag` and
`rev-parse` in `C/linux-online` and `C/macos-online`).

### The checks of the release commit

- **The acceptance gate, first run.** *Relayed by the advisor*, from the owner's
  pasted terminal output. The first run on `d13d8d9` failed, with
  `panic: test timed out after 30m0s` and
  `FAIL github.com/lucaf/depmag/cmd/depmag 1800.598s`. In the same run
  `internal/collect` took 1456.722s, `internal/docs` 973.633s and
  `internal/report` 735.954s. Meanwhile the Mac showed `fseventsd` at 14G of
  memory and 100% CPU, 108M of memory unused, and battery power.
- **The acceptance gate, second run.** After `fseventsd` no longer held that
  memory, the second run accepted the commit (*relayed by the advisor*, from the
  same output). Its times, and whether the Mac was still on battery power, were
  not relayed.
- **What this does not settle.** This is the order in which things were
  observed. The cause of the slowness is open: no test of
  `fseventsd`, the memory or the battery power as a cause was relayed.
- **What the 30 minutes limit.** `make check` runs
  `go test -timeout=30m ./...` (`Makefile:141` at `d13d8d9`). The limit applies to
  each test binary, one for each package, not to `make check` as a whole:
  `go help testflag` says `If a test binary runs longer than duration d, panic.`
  (both measured for this record).
- **How `main` reached `d13d8d9`.** Measured for this record, from the local
  reflog: `main` moved to it at 2026-12-26 19:15:00 UTC, with the subject
  `merge d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3: Fast-forward`, and
  `refs/remotes/origin/main` followed at 19:19:29 UTC, `update by push`. The
  gate makes such a merge only after its `make check` has passed
  (`ai-governance/scripts/accept.sh:252`, `:263` at `d13d8d9`). That agrees with
  the relayed second run, and puts it, by inference, before stage A and before
  the tag. `FIRST-RELEASE-SCOPE.md:968-971` at `d13d8d9` lists stage A first and
  the final-tip `make check` after it; here both came before the tag, in the
  other order.
- **CI.** The owner reported CI green on the release commit (*relayed by the
  advisor*). *Relayed from the outside agent:* in the public run
  <https://github.com/lucaf/depmag/actions/runs/51996065535>, on `d13d8d9`, all
  three Go jobs passed. What CI runs, measured for this record at `d13d8d9`: one
  job, `make check` on `ubuntu-latest`, once each with Go 1.26.3, 1.26.8 and
  1.27.1 (`.github/workflows/check.yml`).
- **The candidate that adds this record** has its own `make check`, on its own
  tip. That is not a check of `d13d8d9`, and is reported with the candidate, not
  here.

## Stage C, Linux

A new container from `golang:1.27.1`, with nothing mounted
(`C/scripts/linux.sh:20`; `container-image` in `C/linux-host`), with the image ID
stage A used. Names in parentheses are in `C/linux-online`, unless the row says
otherwise.

| Step | Evidence |
|---|---|
| Time | Online phase `Sat Dec 26 19:45:57 UTC 2026`; offline phase `Sat Dec 26 19:46:11 UTC 2026` (`date` in each folder). |
| Environment | The same values as in stage A on Linux (`os-release`, `arch`, `go-version`, `git-version`, `go-env`). |
| Acquisition | The README's commands: `git clone https://github.com/lucaf/depmag`, `cd depmag`, `git checkout v0.3.0` (`clone`, `enter`, `checkout`). `git rev-parse HEAD`: `d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3` (`rev-parse`). `git rev-parse v0.3.0`: `cb25f8f2bf41e5ec8319f575054993e41e8f6a48` (`rev-parse-tag`), the tag object of stage B. |
| Build | The README's command, `go build -o depmag ./cmd/depmag`: exit 0 (`build`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing (`status-before-build`). SHA-256 `f9304a7c82b4d6aa74da569017d5f8bfff819a04cb8d2216ad80965d60c32deb` (`binary-sha256`). `go version`: `depmag: go1.27.1` (`binary-go-version`). `go version -m`: `mod github.com/lucaf/depmag v0.3.0`, `vcs.revision=d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3`, `vcs.modified=false` (`binary-go-version-m`). |
| Invocation outside the checkout | As in stage A: usage, exit 2 (`no-arguments`); the flags on standard error, exit 2 (`surface-h`). |
| First use | Run 1: exit 0, with the README's lines (`first-use-08`). Run 2: exit 0, with the README's row (`first-use-10`). The new module cache had no entry in it (`summary.log:32`). Both screens say `produced by DepMag v0.3.0, revision d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3`. |
| Missing dependency | The same two cases as in stage A: exit 2 (`missing-plain`), exit 2 (`missing-with-go-sum`), nothing on standard output. |
| Offline | `docker network disconnect`: exit 0 (`disconnect` in `C/linux-host`). `docker inspect` of the container's networks printed `{}` before the phase and again after it (`networks-after`, `networks-end` in `C/linux-host`). In `C/linux-offline`: the same binary, by its SHA-256 (`summary.log:6`); run 1 exit 0 and run 2 exit 0, with the README's lines; both missing-dependency runs exit 2; the same output as online. |

## Stage C, macOS

On the Mac itself, not in a container. Names in parentheses are in
`C/macos-online`, unless the row says otherwise.

| Step | Evidence |
|---|---|
| Time | Online phase `Sat Dec 26 19:45:56 UTC 2026`; offline phase `Sat Dec 26 19:51:16 UTC 2026` (`date` in each folder). |
| Environment | The same values as in stage A on macOS (`os-release`, `arch`, `go-version`, `git-version`, `go-env`). |
| Acquisition | The README's commands, as on Linux (`clone`, `enter`, `checkout`). HEAD `d13d8d9f6052392b6b71a4692b0111ebcc7b8cd3` (`rev-parse`); `git rev-parse v0.3.0`: `cb25f8f2bf41e5ec8319f575054993e41e8f6a48` (`rev-parse-tag`), the tag object of stage B. |
| Build | The README's command: exit 0 (`build`). |
| Producer provenance | `git status --porcelain`, before the build, printed nothing (`status-before-build`). SHA-256 `a15404f20aded83831b2d5022af7a9428c9513aa0ca118cd793b17c763ad989e` (`binary-sha256`). `go version`: `depmag: go1.27.1` (`binary-go-version`). `go version -m`: the same `mod`, `vcs.revision` and `vcs.modified=false` as on Linux in this stage (`binary-go-version-m`). |
| Invocation outside the checkout | As in stage A: usage, exit 2 (`no-arguments`); the flags on standard error, exit 2 (`surface-h`). |
| First use | Run 1: exit 0, with the README's lines (`first-use-08`). Run 2: exit 0, with the README's row (`first-use-10`). The new module cache had no entry in it (`summary.log:32`). The producer line is the one on Linux in this stage. |
| Missing dependency | The same two cases: exit 2 (`missing-plain`), exit 2 (`missing-with-go-sum`), nothing on standard output. |
| Offline phase, results | In `C/macos-offline`: the same binary, by its SHA-256 (`summary.log:6`); run 1 exit 0 and run 2 exit 0, with the README's lines; both missing-dependency runs exit 2; the same output as online. That the network was disabled is the owner's statement: see *The macOS offline phases*. |

## Stage C, WSL

Not run. See *Gaps*.

## The macOS offline phases

*What was measured:* the results in the two *Offline phase, results* rows above,
at the times given there.

*What was stated:* that the network was disabled. In both stages the script asks
`Have you disabled the network on this Mac (Wi-Fi off, no other connection)?`
and runs nothing unless the answer is `yes` (`A/scripts/macos-offline.sh:10-12`,
and the same lines in `C/scripts/macos-offline.sh`). The log then begins with
the script's own sentence, `network: network disabled by the owner (the owner's
statement; not probed)` (`summary.log:1` in `A/macos-offline` and
`C/macos-offline`). There is no probe of the network in these phases, by the
owner's decision that the statement suffices.

So the macOS results show what DepMag did in those two phases. They do not show
by themselves that no network was there. The Linux offline phases did not probe
either. There the evidence is Docker's listing of the container's networks, `{}`
before and after each phase.

## Missing dependency

`internal/collect/testdata/missingdep` holds a `go.mod` and a `main.go`, and no
`go.sum`. Its `main.go` imports `example.com/absent/pkg`, a module that does
not exist (`internal/collect/offline_test.go:50` at `d13d8d9`). Each standard
error below is byte-identical in all eight phases (measured for this record,
with `cmp`).

The copy as it is (`missing-plain.err`):

```text
depmag: go list -pgo=off -deps -json .: main.go:3:8: missing go.sum entry for module providing package example.com/absent/pkg (imported by example.com/missingdep); to add:
	go get example.com/missingdep

the default path performs no network access: the module cache or toolchain this project needs is not present locally.
re-run with --allow-download to fetch it
```

The copy with a placeholder `go.sum`, the case the records of the earlier
releases used (`A/scripts/common.sh:81-83`; `missing-with-go-sum.err`):

```text
depmag: go list -pgo=off -deps -json .: go: downloading example.com/absent/pkg v1.4.2
main.go:3:8: module lookup disabled by GOPROXY=off

the default path performs no network access: the module cache or toolchain this project needs is not present locally.
re-run with --allow-download to fetch it
```

DepMag sets `GOPROXY=off` itself (`internal/gotool/gotool.go:57-62` at
`d13d8d9`, measured for this record), and the environment did not (*Logs and
scripts*). So, by inference, the second message shows DepMag's own setting
stopping the lookup, on both platforms.

## Observations

Made by the agent that ran the stages, and checked for this record as each entry
says. None is fixed here, and none changes a result above.

1. **The advice after a missing `go.sum` entry.** With the plain copy, the run
   stops at a missing `go.sum` entry, and DepMag still suggests
   `--allow-download` (*Missing dependency*, first message). A comment in
   `internal/collect/offline_test.go:46-51` at `d13d8d9` says that in the
   default readonly mode Go refuses a module missing from `go.sum` without
   fetching it. If so, `--allow-download` alone would not help there. That was
   not tested.
2. **The placeholder `go.sum`.** With it, the run gets past that point and stops
   at the disabled module lookup (*Missing dependency*, second message).
3. **The built binary is untracked.** After the documented build,
   `git status --porcelain` prints `?? depmag` (`status-after-build.out` in the
   four online phases). `.gitignore` at `d13d8d9` has no rule for it (measured
   for this record: `git check-ignore depmag` finds none).
4. **The detached-HEAD advice.** `git checkout v0.3.0` prints Git's note that
   begins `Note: switching to 'v0.3.0'.` and explains the detached HEAD state
   (`checkout.err` in `C/linux-online` and `C/macos-online`). The README does not
   mention it (measured for this record, at `d13d8d9`, with `grep`).
5. **Where the example's module cache goes on macOS.** The README's
   `export GOMODCACHE="$(mktemp -d)"` (`README.md:77` at `d13d8d9`) made the new
   module cache in the system's temporary directory, under
   `/var/folders/[…]/T/` (`summary.log:28` in `A/macos-online`, `:10` in
   `A/macos-offline`, `:32` in `C/macos-online`, `:10` in `C/macos-offline`). No
   phase had `TMPDIR` set (measured for this record, in the logged
   environments). On Linux it was under `/tmp`.
