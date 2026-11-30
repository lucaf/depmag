# Pilot observations (§14.2)

**Development set. Not cited as evidence.** This file records the results of
running the pilot registered in `docs/implementation/PILOT-REGISTRATION.md`
(fixed, unmodified) against the five clones at the pinned commits. Nothing
here amends the registration; where a run produced something worth noting
against it, it is recorded under [Failures and anomalies](#failures-and-anomalies)
rather than folded back into the registered targets or configuration. One
deviation from the registration's procedure, directed before collection, is
recorded there: where the two configurations were placed.

Every clone lives outside this repository, at `DIR/<name>` (`kubernetes`,
`consul`, `prometheus`, `cli`, `grpc-go`). Raw command output, one file per
run, is kept outside this repository in the collector's scratch directory and
is not committed; its location was reported to the coordinator separately.

## Corpus re-confirmation

Before collection, each clone's `HEAD` and working-tree state were
re-confirmed:

```text
$ git -C DIR/<name> rev-parse HEAD
$ git -C DIR/<name> status --porcelain
```

| Repository | `git rev-parse HEAD` | Matches registration | `git status --porcelain` |
|---|---|---|---|
| kubernetes | `8a1ebaa4eb27b6ba1cbfab00fd927cd7ea230606` | yes | (empty) |
| consul | `c115f1d08666ccd319ffda35f28adea5e162b7ab` | yes | (empty) |
| prometheus | `5a078d9d2e0b9a8342cdd56585306904a409511f` | yes | (empty) |
| cli | `cebba8ca6c71e85a6bbac445de411690802298ac` | yes | (empty) |
| grpc-go | `d2c52f09240164947994c73e544b697a878cee3c` | yes | (empty) |

All five match the registered SHAs and all five working trees are clean.

## Tool build

Built once, from the candidate branch, with:

```text
$ go build -o <bin> ./cmd/depmag
```

- **Source commit:** `d57c2bb710727a001841c9d5f44f514d64172c73` (candidate
  `candidate/pilot-collect`, equal to `main` at the time of this run).
- **`go version` used to build and to run every collection command:**
  `go version go1.27.1 darwin/arm64`.
- **`--json` is refused by this build**, confirmed by `depmag surface -h`,
  which prints `-json  machine-readable output (not implemented yet)`; human
  output was used throughout, as instructed.
- **`who` is in the command grammar but not built.** This build accepts a
  `who` invocation and then exits 2 with *"`who` is not built in this
  build"* (`cmd/depmag/main.go:178–180`, `whoNotBuilt`; read, not run
  against the pilot). No `who` command was run.
- **Flag order.** This build refuses a flag placed after the positional
  arguments (`depmag: "--goos=linux" looks like a flag but follows the
  arguments; flags must precede TARGET`; `cmd/depmag/main.go:115–124`).
  §6.1's grammar does not fix the order. The collector's first invocation
  put the flags last and was refused with that message; every command
  recorded below puts them first. No analysis ran in the refused
  invocation.

## Pre-collection checks

All checks below were run before any `surface`/`impact` invocation. None
failed; no stop condition fired.

### 1. `go env`, toolchain

From the collector's scratch directory (outside every clone):

```text
$ go env -changed
(no output — nothing persisted)
$ go env GOFLAGS
(empty)
$ echo "${GOFLAGS-unset}"
unset
$ go version
go version go1.27.1 darwin/arm64
$ go env GOTOOLCHAIN GOMODCACHE GOENV
auto
<GOMODCACHE path>
<GOENV path>
$ ls "<GOENV path>"
No such file or directory
```

`GOTOOLCHAIN=auto` is the host default; it does not govern collection, because
`depmag` appends `GOTOOLCHAIN=local` to every Go command it runs on its
default path (registration, pre-run fact 3) and `--allow-download` was never
passed. No `-tags`, `-mod`, `-modfile` or `-overlay` is present in `GOFLAGS`
because `GOFLAGS` is empty and no `GOENV` file exists to persist one.

The same five commands were repeated from inside each of the five clones,
with identical results (`go env -changed` empty, `GOFLAGS` empty,
`go version go1.27.1 darwin/arm64` in every clone). Additionally, from each
clone, with `GOWORK` unset:

```text
$ env -u GOWORK go env GOWORK
```

| Repository | `go env GOWORK` (unset) |
|---|---|
| kubernetes | `DIR/kubernetes/go.work` |
| consul | (empty) |
| prometheus | `DIR/prometheus/go.work` |
| cli | (empty) |
| grpc-go | (empty) |

Matches the registration's expectation exactly: rows 1 and 3 report their own
`go.work`; rows 2, 4 and 5 report none.

### 2. No `go.work` above `DIR`

```text
$ test -e <ancestor>/go.work   # for DIR, DIR's parent, ..., up to /
```

Every ancestor of the directory holding the five clones, up to and including
`/`, was checked with `test -e <ancestor>/go.work`. None exists. (The two
`go.work` files that do exist, in the kubernetes and prometheus clones
themselves, are accounted for under check 1 and are the registered,
expected case, not an ancestor case.)

### 3. Module cache priming (consul, prometheus, cli, grpc-go)

```text
$ cd <clone> && env -u GOWORK -u GOFLAGS GOPROXY=off GOSUMDB=off \
    GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
    go list -deps <registered targets>
```

| Repository | Targets passed | Exit code |
|---|---|---|
| consul | `.` | 0 |
| cli | `./cmd/gh` | 0 |
| grpc-go | `./...` | 0 |
| prometheus | `./cmd/prometheus ./cmd/promtool ./documentation/examples/custom-sd/adapter-usage ./promql/promqltest/cmd/migrate` | 0 |

All four exit 0 with full dependency listings printed (consul 2066, cli 1143,
grpc-go 799 and prometheus 1533 lines, by `wc -l` of each saved listing) and no network error, demonstrating the caches are
primed for fully offline resolution under the registered context. `-mod=mod`
was not used and nothing was written into any clone (`GOFLAGS` unset,
`-mod` never passed, so mode is resolved by vendor detection per §9.3 — see
the per-target `mode=` values below).

**How the caches were primed: not recorded.** The registration requires the
priming step to be "recorded: what was run, when, and against which
`GOPROXY`" (`PILOT-REGISTRATION.md:#`). This collection ran no
priming step and does not know what did. The check above shows only that
the caches were complete. What could be read afterwards:

- `go env GOPROXY` reads `https://proxy.golang.org,direct`, the default,
  and `GONOPROXY`, `GOPRIVATE` and `GONOSUMDB` are empty. That is the value
  now, not necessarily the value when the caches were filled.
- Of the 1428 `.zip` archives under the module cache's `cache/download`,
  944 carry a modification time on 2026-09-10, between 15:28:48 and
  16:11:55 (`find -newermt`, then `stat`). That the caches were primed then
  is an inference from file times, which do not show what command wrote
  them.

**Settled by the owner, 2026-09-10: the offline claim is verified, and the
priming invocation was not recorded.** The claim the precondition protects
is that the measured run was offline. That rests on two measurements:

- The `GOPROXY=off` check above resolved every registered target of the
  four rows.
- No `.zip` or `.mod` file under the module cache's `cache/download` is
  newer than 16:11:56 on 2026-09-10, several hours before collection
  (`find -newermt '2026-09-10 16:11:56'`). The collection's raw output
  was written between 22:09:46 and 22:18:32 by file time. The only
  later files are 12 `.info` files, each named for a main module's
  pseudo-version. Five are the pilot repositories at their pinned commits;
  four of those five were written between 22:07:58 and 22:14:23. Seven are
  `depmag`'s own. No `.zip` accompanies any of them, per the
  `find` above. That they are local version stamps rather than downloads
  is an inference from their names.

What was not recorded is the priming invocation itself: its command, its
time and the proxy it used. The archive times and the proxy setting above
are what could be read afterwards, and no command is reconstructed from
them. The pilot is a development set that §14.2 says is not cited as
evidence.

### 4. No `.depmag.json` present

```text
$ find <clone> -name .depmag.json     # prometheus, cli, grpc-go
$ test -e <ancestor>/.depmag.json     # DIR and every ancestor up to /
```

`find` returned nothing (exit 0, empty output) for prometheus, cli and
grpc-go. The same `find` was also run for kubernetes and consul, per the
brief's "costs nothing" instruction, and also returned nothing. `test -e`
found no `.depmag.json` at the clones' parent directory or any ancestor up to
`/`.

### 5. Pre-run fact 4 — `corpus_gen` buildability

```text
$ cd prometheus && env -u GOWORK -u GOFLAGS GOPROXY=off GOSUMDB=off \
    GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
    go list ./util/fuzzing/corpus_gen
package github.com/prometheus/prometheus/util/fuzzing/corpus_gen: build
constraints exclude all Go files in <clone>/util/fuzzing/corpus_gen
EXIT: 1
```

Confirmed **not buildable** under `tags=[]`, exactly as the registration's
pre-run fact 4 expected. No amendment to row 3's target list is triggered;
`util/fuzzing/corpus_gen` stays excluded.

**No stop condition fired in any pre-collection check.**

## Configuration verification

```text
$ shasum -a 256 docs/implementation/pilot-config/kubernetes.depmag.json
cf00f2117ed17e4754695f75ca7b456d61b0d0bbfd57a0c520db79fa7cb20cfa
$ shasum -a 256 docs/implementation/pilot-config/consul.depmag.json
e435818ac9f684f0d634f407f1f3fd158c99ea9c4ebd1ad680a0bf928264cf67
```

Both match the registration's recorded digests exactly. Each configuration
was passed to `depmag` with `--config <absolute path>` for its own row only
(kubernetes, consul); rows 3–5 received no `--config`, as registered. Every
row-1 and row-2 run below printed a `digest:` line reading the first 16 hex
digits of the full digest; every one read `cf00f2117ed17e47` (kubernetes) or
`e435818ac9f684f0` (consul), which are exactly the first 16 hex characters of
the two digests above. No row discovered any other configuration and no run
refused the explicit file.

## Per-observation records

One `surface` and one `impact` per direct root were run for every registered
target, all with `--goos=linux --goarch=amd64 --cgo=0 --tests=exclude`, no
`--tags`, `env -u GOWORK -u GOFLAGS`, cwd at the clone root, matching the
registered context in every run. `module_mode` and `workspace` below are read
from each run's own "Build context" line; `toolchain` is the "analysed with"
value, `go1.27.1` in every run. Every `surface` and every `impact` exited 0;
none timed out (longest single target's total wall time — one `surface` plus
all its `impact` runs — was 3.3 minutes, for consul; see
[wall time](#wall-time-and-run-counts)).

**The kind labels are the collector's, not registered.** The registration
fixes each row's class (A–D), its targets and row 3's primaries. It does
not fix `repository_kind` or `target_kind` strings. §14.4's example shows
`multi_binary_application` and `primary_binary`, and §14.3 C fixes
`library_aggregate`. The collector chose the other labels below —
`monorepo_workspace`, `single_binary_application`, `library`,
`application_binary` and `secondary_binary` — to name the registered class
and primary designation. They add nothing the registration does not already
say.

### Row 1 — kubernetes

Repository kind: `monorepo_workspace` (class D). Ownership configuration:
`docs/implementation/pilot-config/kubernetes.depmag.json`, digest
`cf00f2117ed17e4754695f75ca7b456d61b0d0bbfd57a0c520db79fa7cb20cfa`
(33 rules, all exact `k8s.io/*` module paths, first-party).

| Field | `./cmd/kube-apiserver` | `./cmd/kubelet` | `./cmd/kube-scheduler` |
|---|---|---|---|
| target_kind | application_binary | application_binary | application_binary |
| selection_basis | one of three control-plane/node components kept by owner decision from `hack/lib/golang.sh` `server_targets` (registration, row 1 evidence) | same | same |
| ownership_complete | true | true | true |
| module_mode | vendor | vendor | vendor |
| workspace | true | true | true |
| go declared / analysed with | go1.27.0 / go1.27.1 | go1.27.0 / go1.27.1 | go1.27.0 / go1.27.1 |
| config digest (16-hex prefix printed) | `cf00f2117ed17e47` | `cf00f2117ed17e47` | `cf00f2117ed17e47` |
| external_packages | 445 | 505 | 408 |
| external_modules | 103 | 112 | 91 |
| direct_roots | 64 | 69 | 55 |
| unmatched_rules (of 33) | 8 | 13 | 19 |
| co-owned roots (RootStillReachable=yes, via-local=0 for all) | 32 | 34 | 29 |
| surface exit / wall time | 0 / 4.86s | 0 / 2.37s | 0 / 1.82s |

Every row-1 target reaches only some of the 33 asserted staging modules; the
rest print in a `Findings` block as `first-party matched no module in this
target`, exactly the `unmatched_rules` finding the registration expected.
None is fatal (§4.6). `REACH = LOST + SHARED` holds on every one of the
64+69+55 = 188 `surface` rows and every one of the 188 `impact` records
(checked programmatically over the raw output; see
[statistic](#statistic-142)). No `local` module appears in any row-1
observation.

### Row 2 — consul

Repository kind: `single_binary_application` (class A). Ownership
configuration: `docs/implementation/pilot-config/consul.depmag.json`, digest
`e435818ac9f684f0d634f407f1f3fd158c99ea9c4ebd1ad680a0bf928264cf67` (5 rules,
`api`, `envoyextensions`, `proto-public`, `sdk`, `troubleshoot`, all
first-party).

| Field | `.` |
|---|---|
| target_kind | primary_binary |
| selection_basis | root package is the one documented `consul` binary; release archive, Dockerfile and Makefile all build it (registration, row 2 evidence) |
| ownership_complete | true |
| module_mode | readonly |
| workspace | false |
| go declared / analysed with | go1.26.7 / go1.27.1 |
| config digest (16-hex prefix printed) | `e435818ac9f684f0` |
| external_packages | 1480 |
| external_modules | 262 |
| direct_roots | 98 |
| unmatched_rules (of 5) | 0 — all five asserted modules matched a module in the target's graph |
| co-owned roots | 50 |
| surface exit / wall time | 0 / 2.44s |

`REACH = LOST + SHARED` holds on all 98 `surface` rows and all 98 `impact`
records. No `local` module appears.

### Row 3 — prometheus

Repository kind: `multi_binary_application` (class B). No ownership
configuration is registered for this row; none was passed, and none was
printed as discovered — no `ownership configuration selected` line appears
in any row-3 output.

| Field | `./cmd/prometheus` (primary) | `./cmd/promtool` (primary) | `./documentation/…/adapter-usage` | `./promql/promqltest/cmd/migrate` |
|---|---|---|---|---|
| target_kind | primary_binary | primary_binary | secondary_binary | secondary_binary |
| selection_basis | `.promu.yml`, `Dockerfile`, `README.md` name it a release binary (row 3 evidence) | same | in-repo README documents it; not a release artifact, but registered because class B takes every buildable `main` of the root module (row 3 evidence) | same |
| ownership_complete | true | true | true | true |
| module_mode | readonly | readonly | readonly | readonly |
| workspace | true | true | true | true |
| go declared / analysed with | go1.26.0 / go1.27.1 | go1.26.0 / go1.27.1 | go1.26.0 / go1.27.1 | go1.26.0 / go1.27.1 |
| external_packages | 1169 | 1030 | 85 | 511 |
| external_modules | 239 | 196 | 28 | 93 |
| direct_roots | 105 | 85 | 7 | 32 |
| co-owned roots | 47 | 32 | 3 | 13 |
| surface exit / wall time | 0 / 1.78s | 0 / 1.41s | 0 / 0.71s | 0 / 0.79s |

No row-3 `surface` output prints an `Unclassified local modules` section,
and this build prints that section whenever the count is non-zero
(`internal/report/surface.go:144–151`, read). So no module in any row-3
target's graph classified `local`, although the workspace is active and its
four other members (`compliance`, `documentation/examples/remote_storage`,
`internal/tools`, `web/ui/mantine-ui/src/promql/tools`) are unconfigured.
That no registered target reaches any of them is an inference from §4.3's
`workspace-member` default, under which a reached member would have
classified `local`. `ownership_complete` reads `true` for all four targets,
and none is excluded from the statistic. The same absence of the section
underlies "No `local` module appears" for the other rows. `REACH = LOST + SHARED` holds on all
105+85+7+32 = 229 `surface` rows and all 229 `impact` records.

### Row 4 — cli

Repository kind: `single_binary_application` (class A). No configuration
registered or used.

| Field | `./cmd/gh` |
|---|---|
| target_kind | primary_binary |
| selection_basis | the one binary all three goreleaser builds produce (`.goreleaser.yml`), and the one `README.md` offers precompiled (row 4 evidence) |
| ownership_complete | true |
| module_mode | readonly |
| workspace | false |
| go declared (toolchain) / analysed with | go1.26.0 (toolchain go1.26.8) / go1.27.1 |
| external_packages | 597 |
| external_modules | 165 |
| direct_roots | 53 |
| co-owned roots | 33 |
| surface exit / wall time | 0 / 0.86s |

`REACH = LOST + SHARED` holds on all 53 `surface` rows and all 53 `impact`
records. No `local` module appears.

### Row 5 — grpc-go

Repository kind: `library` (class C), labelled `library_aggregate`. No
configuration registered or used. Per §14.3 C, this row is its own stratum
and is not pooled with the four application rows without stratification —
see [statistic](#statistic-142).

| Field | `./...` |
|---|---|
| target_kind | library_aggregate |
| selection_basis | root module ships no binary on any release path read; consumed as a library (`README.md`, `go.mod`) (row 5 evidence) |
| ownership_complete | true |
| module_mode | readonly |
| workspace | false |
| go declared / analysed with | go1.25.0 / go1.27.1 |
| external_packages | 301 |
| external_modules | 40 |
| direct_roots | 23 |
| co-owned roots | 13 |
| surface exit / wall time | 0 / 1.24s |

`REACH = LOST + SHARED` holds on all 23 `surface` rows and all 23 `impact`
records. No `local` module appears.

### Retained-split note, all ten targets

Every `impact` run's "Retained" line splits as `through other roots N` /
`via unresolved local 0`. `via unresolved local` reads exactly `0` in **every
one of the 591 `impact` runs** across all ten targets (checked
programmatically: `grep -l "via unresolved local"` matches every impact file,
and every matched value is `0`). So for every root where "Root module still
reachable" prints `yes`, the "Still reachable through" list names only other
direct roots (module names), never an unresolved local boundary, and the
classification below is unambiguous everywhere: a root retained "yes" is
retained through another root, never only via `local`, because no observation
in this pilot has a non-empty `local` bucket to retain anything through.
Every printed "Root module still reachable" line is what decided each root's
classification; none was unobtainable.

### Per-direct-root records

§14.4 requires, per direct root, `REACH`, `LOST`, `SHARED`, affected
modules, fully removed modules and owner sets. The first five, and the
retention, are in one tab-separated file per target under
`docs/implementation/pilot-data/`, named `<row>-<repository>--<target>.tsv`:
591 rows in all, in `surface`'s default order (§6.2).

| Column | Source |
|---|---|
| `direct_root`, `REACH`, `LOST`, `SHARED`, `AFF`, `FULL` | the target's `surface` table |
| `retained_through_other_roots`, `retained_via_unresolved_local` | that root's `impact` run, the `Retained` split |
| `root_still_reachable` | `impact`, `Root module still reachable` |
| `still_reachable_through` | `impact`, `Still reachable through`; `;`-separated, `-` when absent |
| `affected_modules` | `impact`, `Modules in this root's REACH`: every module whose `LOST` is above 0; `;`-separated, `-` when none |
| `fully_removed_modules` | the same table: every module whose `FULLY REMOVED` reads `yes`; `;`-separated, `-` when none |

The files were produced by a parsing script run over the saved raw output,
not typed. For every root, the same script checked the following, and found
no exception:

- the set of roots in `surface` equals the set of roots given an `impact`
  run;
- `impact`'s `Reachable packages`, `Packages lost`, `Retained`,
  `Affected modules` and `Modules fully removed` equal `surface`'s `REACH`,
  `LOST`, `SHARED`, `AFF` and `FULL` for the same root;
- `REACH = LOST + SHARED`, and `Retained = through other roots + via
  unresolved local`;
- `Still reachable through` is printed exactly when `Root module still
  reachable` reads `yes`, and names only direct roots of the same target,
  never the root itself;
- every `impact` run reports attribution `complete`;
- `affected_modules` has exactly `AFF` entries and
  `fully_removed_modules` exactly `FULL`.

**Owner sets: UNOBTAINABLE AT THIS STEP.** Neither `surface` nor `impact`
prints them. `surface` prints `|R_X|` as `REACH`. `impact` prints a
per-module count of the root's reach and, for each retained module, the
roots it is *also reachable through*. Neither is the package membership of
`R_X`, nor `owners(p)` (§4.8), and neither is substituted for it. The
command that reports direct-root owners is `who` (§6.4), which this build
does not provide. The `still_reachable_through` column is recorded as what
`impact` prints under §3.3, not as an owner set. §14.4 and the registration
(`PILOT-REGISTRATION.md:#`, "fully removed modules and owner sets") both
require owner sets. *Settled by
the owner, 2026-09-10:* the gap is recorded and nothing is substituted.
The consequence: §14.4's per-observation record cannot be fully satisfied
until §13.1 steps 11–13 build `who`. Those steps are reverse ownership
with subject auto-detection, removal-condition reporting, and shared-owner
ownership sets (`spec/depmag_spec.md:3000–3002`). That is a gate on the
confirmatory corpus; see
[Coverage gaps and gates](#coverage-gaps-and-gates-on-the-confirmatory-corpus).

**§14.5 `aggregate / target`: not computed; the package-level aggregate is
UNOBTAINABLE WITH THIS BUILD.** The
registration says the statistic *"is computed over the target set this
criterion produces"* (`PILOT-REGISTRATION.md:#`). This collection does
not meet that. Rows 1 and 3 are multi-target, and the statistic needs a
surface over each registered target set. This build's `surface` takes one
`TARGET` pattern. Given row 3's four registered patterns, from the
prometheus clone's root under the registered context, it refuses:

```text
$ depmag surface --goos=linux --goarch=amd64 --cgo=0 --tests=exclude \
    ./cmd/prometheus ./cmd/promtool \
    ./documentation/examples/custom-sd/adapter-usage \
    ./promql/promqltest/cmd/migrate
depmag: surface takes exactly 1 argument(s), TARGET; got 4
exit 2
```

The per-target outputs do not replace that run for all three of §6.2's
quantities:

- **External packages: not derivable.** No output lists them. Each prints
  the count, and `impact` prints per-module counts.
- **External modules and direct roots: derivable, not reported.** Both are
  printed by name: modules in each `impact` run's `Modules in this root's
  REACH` table, and roots in each `surface` table. A union across a
  repository's targets can therefore be formed. The four-reading table
  under [Statistic](#statistic-142) already uses the root union, 73 for
  kubernetes and 107 for prometheus. That such a union equals what one
  aggregate run would report is an inference: it assumes an aggregate's
  first-party closure and reachability are the unions of the per-target
  ones. This record does not report module- or root-level ratios as §14.5's
  statistic. *Settled by the owner, 2026-09-10:* §14.5 stays uncomputed,
  and no partial, derived figure is reported.

The refusal above is a product defect, filed as **D17** in `DEFECTS.md` and
not fixed here. §2.1 and §4.3.1 define multi-pattern targets, and ADR-0003
requires a multi-pattern fixture. §14.5 is blocked on it.

A single pattern such as `./...` would name a different target set from the
registered one, so it is not substituted.

## Failures and anomalies

**No tool failure.** Every `surface` and `impact` invocation across all ten targets
(591 direct roots total: 64+69+55 kubernetes, 98 consul, 105+85+7+32
prometheus, 53 cli, 23 grpc-go) exited 0. No target showed `ownership_complete
== false`. No row showed a `local` module. No `REACH = LOST + SHARED`
imbalance was found on any of the 591 `surface` rows or 591 `impact` records
(checked programmatically over every raw output file). No context, module
mode or digest deviated from what the registration expected: kubernetes ran
`mode=vendor`, `workspace=true`; prometheus ran `mode=readonly`,
`workspace=true`; consul, cli and grpc-go ran `mode=readonly`,
`workspace=false`; the two configured rows' printed digest prefixes matched
the registered digests in every run. No run exceeded 60 minutes; the longest
single target's total collection time (one `surface` plus every `impact`)
was consul's, at 3.3 minutes. Only the CLI-grammar note under
[Tool build](#tool-build) — flags must precede the positional argument in
this build — is worth naming as a shape fact distinct from the spec excerpt
read before collection; it did not block anything once the command order was
corrected, and no command was run with the wrong order after that was
discovered.

### Deviation from the registration: configuration placement

The registration places each configuration at the clone's root, as
`DIR/kubernetes/.depmag.json` and `DIR/consul/.depmag.json`, to be found by
discovery (`PILOT-REGISTRATION.md:#`, "The file is placed at
`DIR/kubernetes/.depmag.json` before the run. The registered context leaves
`GOWORK` unset (pre-run fact 5), so the workspace is active, and the file is
both the analysis-root candidate", for the first; `PILOT-REGISTRATION.md:801–808`
for the second). This collection did
not. The clones lie outside this candidate's writable area. The brief for
this step, given before collection, directed that no file be written into
them, and that the two registered configurations be committed here and
passed with `--config`. Every row-1 and row-2 run printed
`ownership configuration selected: outside the analysis root` and
`reached as: explicit`.

- **What is unchanged.** The bytes. Both files' sha256 equal the registered
  digests (see [Configuration verification](#configuration-verification)).
- **What changes.** The admission basis. The registration argues that
  §14.4's archive clause does not apply because the file is inside the
  analysis root (`PILOT-REGISTRATION.md:#`, "archive clause is written for
  a configuration outside the analysis root, which this is not"). It is now
  outside, so the
  clause applies: §14.4 admits such an observation once its bytes are
  *"archived with the observation and verified against the recorded
  digest"* (`spec/depmag_spec.md:3272–3274`).
  `docs/implementation/pilot-config/` is that archive, and the digests are
  verified.
- **What is not exercised.** Configuration discovery, including the
  collapse of row 1's workspace and module candidates to one file, which
  the registration lists as exercised (`PILOT-REGISTRATION.md:#`,
  "configuration discovery collapsing the workspace and module candidates
  to one file").
  Whether a discovered file would have produced identical output was not
  measured. That it would, the bytes being identical, is an inference.

**Accepted by the owner, 2026-09-10.** The instruction to pass `--config`
was the owner's, because a candidate cannot write into the clones. §14.4
admits an archived, digest-verified configuration from outside the
analysis root. The bytes and digests match the registration, so the figures
are unaffected. That discovery went unexercised is not a caveat on these
figures. It is recorded as a coverage gap, and as a requirement on the
confirmatory corpus, under
[Coverage gaps and gates](#coverage-gaps-and-gates-on-the-confirmatory-corpus).

### Wall time and run counts

Per target: one `surface` run plus one `impact` run per direct root, timed
individually with `/usr/bin/time -p`; totals below sum the `surface` time and
every `impact` time for that target.

| Target | Runs (1 surface + N impact) | Total wall time |
|---|---|---|
| kubernetes `./cmd/kube-apiserver` | 65 | 163.4s (2.7 min) |
| kubernetes `./cmd/kubelet` | 70 | 157.0s (2.6 min) |
| kubernetes `./cmd/kube-scheduler` | 56 | 109.8s (1.8 min) |
| consul `.` | 99 | 195.6s (3.3 min) |
| prometheus `./cmd/prometheus` | 106 | 123.1s (2.1 min) |
| prometheus `./cmd/promtool` | 86 | 98.3s (1.6 min) |
| prometheus `./documentation/…/adapter-usage` | 8 | 5.3s |
| prometheus `./promql/promqltest/cmd/migrate` | 33 | 23.5s |
| cli `./cmd/gh` | 54 | 30.8s |
| grpc-go `./...` | 24 | 24.2s |
| **Total** | **601** | **931.1s (~15.5 min)** |

No run exceeded 60 minutes. Consul's target took the longest in total,
195.6s for 99 runs. `./cmd/prometheus` has more direct roots (105) and took
123.1s for 106 runs.

## Statistic (§14.2)

**Co-owned**, per §14.1, means `RootStillReachable = yes` *and* retained
through another root rather than only via an unresolved local boundary. As
recorded above, every observation's `via unresolved local` figure is `0`, so
here "`RootStillReachable = yes`" and "co-owned" coincide exactly; no root's
classification is ambiguous or unobtainable. All ten targets have
`ownership_complete == true`, so none is excluded from the statistic.

**How a multi-target repository's rate is formed: not settled.** §14.2 asks
for per-repository rates and does not say how several targets combine, and
the registration does not either. The figures below sum co-owned roots and
total roots across a repository's targets, then divide. That choice was
made after collection, by the collector, and is not registered. Four
readings were computed from the committed TSVs by a script, with exact
fractions. Only rows 1 and 3 have more than one target, so rows 2, 4 and 5
read the same under all four.

| Reading | kubernetes | prometheus | application median |
|---|---|---|---|
| sum across targets (used below) | 95/188 = 50.53% | 95/229 = 41.48% | 50.78% |
| mean of per-target rates | 50.67% | 41.47% | 50.84% |
| distinct root modules, co-owned in any target | 37/73 = 50.68% | 47/107 = 43.93% | 50.85% |
| distinct root modules, co-owned in every target | 46.58% | 39.25% | 48.80% |

The two distinct-module readings need a rule for a root module retained in
some targets and not in others. The spec gives none. That happens for 3 of
kubernetes' 73 distinct root modules and 5 of prometheus' 107. **Every
reading keeps every repository, and both medians, in §14.2's `> 25%` band.**
Which reading the confirmatory corpus uses is the owner's decision.

**Answered.** Ruled 2026-09-25: §14.2 already settles this, so no ruling was
needed; the reading adopted is the first in the table above. Recorded under O2
in `docs/decisions/PENDING-DECISIONS.md`.

### Per-repository roots and co-ownership

| Repository | Targets | Total roots (Σ) | Co-owned roots (Σ) | Repository rate |
|---|---|---|---|---|
| kubernetes | 3 | 64+69+55 = 188 | 32+34+29 = 95 | 95/188 = 50.53% |
| consul | 1 | 98 | 50 | 50/98 = 51.02% |
| prometheus | 4 | 105+85+7+32 = 229 | 47+32+3+13 = 95 | 95/229 = 41.48% |
| cli | 1 | 53 | 33 | 33/53 = 62.26% |
| grpc-go (own stratum, class C) | 1 | 23 | 13 | 13/23 = 56.52% |

### Application rows only (§14.3 C: never pool a `library_aggregate` with application targets without stratification)

Pooled root-level rate:

```text
Σ co-owned roots = 95 + 50 + 95 + 33 = 273
Σ total roots     = 188 + 98 + 229 + 53 = 568
pooled rate       = 273 / 568 = 0.48063... ≈ 48.06%
```

Per-repository rates (application rows): kubernetes 50.53%, consul 51.02%,
prometheus 41.48%, cli 62.26%.

Median per-repository rate: sorted 41.48%, 50.53%, 51.02%, 62.26% — with an
even count (4), the median is the mean of the two middle values:

```text
median = (50.53% + 51.02%) / 2 = 50.775% ≈ 50.78%
```

**Pooled 48.06%, median 50.78%.** Both fall in §14.2's `> 25%` band, so
they do not disagree about the band. The median is 2.71 points higher.
§14.2 calls a disagreement between the two a finding but sets no threshold,
so whether 2.71 points counts as one is not decided here; the figures are
stated instead. Prometheus contributes the largest application denominator
(229 of 568 roots, against Kubernetes' 188) and the lowest rate (41.48%).
Kubernetes is not the largest denominator once Prometheus' four targets are
summed.

### Row 5 (grpc-go), its own stratum

```text
rate = 13 / 23 = 0.56521... ≈ 56.52%
```

Also in the `> 25%` "common" band. Higher than the pooled application rate
(48.06%) and higher than three of the four individual application rates.

### No figure pools row 5 with the application rows

§14.3 C says a `library_aggregate` is *"never pooled with application
targets without stratification"*. §14.2's pooled rate is the application
stratum's, above, and row 5 is reported as its own stratum. No figure
combining the two is reported.

### Development-set carry-over (registration)

All five repositories are pre-registered development-set carry-overs
(registration, "Recorded gaps and constraints", 2026-09-10 owner
decision), not excluded from the future confirmatory corpus. This pilot's
status line applies: **development set, not cited as evidence** (§14.2).

*Reversed by the owner, 2026-09-25, after this collection:* the five are
excluded from the confirmatory corpus. The paragraph above records their
standing when these figures were collected and is kept; the reversal and its
reason are in `docs/decisions/PENDING-DECISIONS.md` under O2. The status line
is unchanged: it is §14.2's own and does not depend on which option clause 4
takes.

## Coverage gaps and gates on the confirmatory corpus

Items 1–3 follow from the owner's decisions of 2026-09-10, made after the
figures above were collected. Where an item goes beyond the words of a
decision, it says so. Item 4 is recorded and unanswered. None of the four
changes a figure.

1. **Configuration discovery was never exercised on a real repository.**
   Both configured rows passed `--config`, and every run printed
   `reached as: explicit`. The pilot therefore exercises neither ADR-0001's
   configuration discovery nor the collapse of row 1's workspace and module
   candidates to one file that the registration expected to exercise
   (`PILOT-REGISTRATION.md:#`, "configuration discovery collapsing the
   workspace and module candidates to one file"). **Requirement on the confirmatory
   corpus, by the owner's decision:** configuration discovery is exercised
   on a real repository. **Rehearsed 2026-10-08, not the discharge.** The
   requirement is on the confirmatory corpus, so one of the twenty still has
   to be collected by discovery; what follows is evidence that it works. On a
   `kubernetes/kubernetes` clone at `8a1ebaa4`, with
   `docs/implementation/pilot-config/kubernetes.depmag.json` and its 33
   `first_party` assertions, `surface` was run twice on `./cmd/kube-apiserver`
   under `--goos=linux --goarch=amd64 --cgo=0 --tests=exclude`, with `GOWORK`
   and `GOFLAGS` unset: once with that file passed as `--config`, once with it
   copied into the clone root as `.depmag.json` and no `--config`. The two
   outputs differ in two lines only, the configuration block —
   `outside the analysis root` and `reached as: explicit` against
   `.depmag.json` and `reached as: workspace, module:k8s.io/kubernetes`. Every
   reported figure is identical, so discovery selected the file that was
   meant. It is also the first exercise outside fixtures of ADR-0001's
   collapse of a workspace and a module candidate onto one file, and of its
   fixed source order, `workspace` before `module` origins. Binary built from
   `084cb907debc431facb14153cf586524540a1ac8`.

   **Ruled satisfied by the owner, 2026-11-06.** The owner's disposition:
   the requirement above is met by the recorded corpus attempts that ran
   discovery without `--config` and reported no configuration. Those are
   the 65 attempts in `docs/implementation/corpus-data/attempts.tsv` whose
   `config` is `none`, 48 of targets and 17 of aggregates, covering all
   twenty registered repositories; each has the check result
   `ok: no configuration discovered and none in the document`. Counted
   from that file at `cd51800`. They exercise discovery's
   no-configuration-found path. They do not show discovery selecting a
   configuration file present in a pinned corpus repository: every
   configured corpus run passed its archived file with `--config`
   (`CORPUS-OWNERSHIP.md`, *Configured rerun*). That selected-file case
   stays a coverage gap. The rehearsal of 2026-10-08 above is a separate
   exercise on a pilot clone and is not among the 65. The sentence above
   that one of the twenty "still has to be collected by discovery" is kept
   as written then; under this disposition it is no longer an outstanding
   requirement. No figure changes, and nothing was collected again.
2. **Owner sets: gated on `who`.** §14.4's per-observation record cannot be
   fully satisfied until §13.1 steps 11–13 build `who`
   ([Per-direct-root records](#per-direct-root-records)). **Gate on the
   confirmatory corpus, by the owner's decision:** the confirmatory corpus
   is gated on those steps building `who`.
3. **§14.5 `aggregate / target`: blocked on D17.** The CLI refuses a
   multi-pattern target, so no repository-aggregate surface can be
   produced. The owner decided that §14.5 stays
   uncomputed here and that D17 is filed. That D17 therefore blocks §14.5 for
   every multi-target repository of the confirmatory corpus is this record's
   inference from that decision. It is not the owner's words.
4. **The per-repository rate of a multi-target repository is undefined.**
   §14.2 does not say how targets combine. The four readings under
   [Statistic](#statistic-142) all stay in one band here. **Recorded and
   unanswered:** the confirmatory registration has to fix one reading before
   collection.
   **Ruled.** The owner decided on 2026-09-25 that §14.2 decides this, and O2
   in `docs/decisions/PENDING-DECISIONS.md` records the reading.

---

## INTERPRETATION

*Everything below is inference and discussion, not measurement. It is
development-set exploration, not evidence (§14.2).*

**Co-ownership is common in this pilot, not rare.** Each of the four
application repositories and the library stratum lands in the `> 25%` band,
from prometheus' 41.48% to cli's 62.26%. Just under half the application
roots (273 of 568) are retained through another root when their entry edges
are cut. If that held in the confirmatory corpus, §14.1's retention would be
a routine condition rather than an edge case. Ten targets in five
repositories, chosen as a development set, cannot establish that.

**Why the pooled rate sits below the median.** Prometheus has the most roots
of the four application repositories and the lowest rate, so it weighs most
in the pooled figure and pulls it down. All four of its targets are below
the application median (37.6%–44.8%, next paragraph). Five repositories
cannot tell whether that is a property of Prometheus, of class-B
repositories, or of summing four targets of one module into one
denominator.

**The multi-target aggregation choice is not neutral in general.** Summing
roots across targets weights each target by its root count; averaging
per-target rates would weight the targets equally. For Prometheus the
per-target rates are close — `cmd/prometheus` 47/105 = 44.8%,
`adapter-usage` 3/7 = 42.9%, `migrate` 13/32 = 40.6%, `cmd/promtool`
32/85 = 37.6% — and their unweighted mean, 41.47%, is within a hundredth of
a point of the summed 41.48%. Kubernetes' three are 32/64 = 50.0%,
34/69 = 49.3% and 29/55 = 52.7%, mean 50.67% against the summed 50.53%. A
repository whose targets differ more would show a gap. In both methods a
root module reached by several targets of one repository is counted once per
target.

**cli has the highest rate (62.26%) and the fewest application roots
(53).** No explanation is offered. Its per-root file records which roots are
retained and through which roots. Why they are retained is a question about
paths, which `who` answers and this build does not provide.

**grpc-go, the one library stratum, sits mid-pack (56.52%) rather than at an
extreme.** There is no a priori reason a library aggregate should have
systematically higher or lower co-ownership than an application binary — a
library's `./...` target is itself just a large first-party closure with its
own direct roots — and this pilot's single data point is consistent with
"no systematic difference," though again one repository proves nothing.

**What this pilot does and does not exercise, per the registration's own
recorded gaps.** Every row 1–5 observation here has `ownership_complete ==
true` and zero non-empty `local` buckets, so this pilot exercises none of
the "retained via unresolved local" branch of §14.1's classification, the
`local`-sibling retention case, or the harder half of §4.8's incompleteness
reporting. The registration lists the `local`-sibling case as fixture-only unless a
row-3 target reached a workspace member (*Recorded gaps and constraints*);
no row-3 observation reports one. If the
confirmatory corpus is meant to give the tool's incomplete-attribution
reporting a real workout, none of these five targets did, and this pilot's
"common" co-ownership finding says nothing about how common co-ownership is
*specifically through an unresolved local boundary*, because that condition
never arose here.

**Continuation criteria (§14.6), read against this pilot only.** "A direct
root is also reachable transitively" was common here (all five strata,
41–62% of roots), which is one of the seven listed conditions for continuing.
Ten targets is not enough to assess "edge-removal impact differs from
subtree size" or "shared ownership changes removal conclusions" without
per-root subtree-size comparison, which was not collected. This file does
not recommend stopping or continuing; it reports what these ten targets show
and leaves the recommendation to whoever reviews the confirmatory corpus
against §14.6's two-part reconsideration test.
