# DepMag

A target-scoped Go dependency surface, ownership, and reverse-attribution analyzer.

> **Status: early implementation.** Target-scoped graph collection, ownership
> configuration discovery, module classification, and the `surface` and
> `impact` analyses are implemented and answer today (§13.1 step 10).
> `who` is declared by the §6.1 grammar and produces no result yet: the
> invocation is accepted and exits 2 saying `who` is not built. §6.4 requires
> every `who` result to state its removal condition, and removal-condition
> reporting is §13.1 step 12. Output is human-readable only; `--json` is
> refused as not implemented, and machine-readable output is step 16. Each
> command takes exactly one target pattern: a multi-pattern target, which §2.1
> and §4.3.1 define, is refused (`docs/implementation/DEFECTS.md`, D17).
> `spec/depmag_spec.md` is normative.

## The problem

`go.mod` lists the modules your repository requires. It does not tell you what a
particular binary actually reaches, which dependency is responsible for it, or
what you would get back by dropping one.

Those are different questions, and the difference is large enough to invert a
ranking: the same dependency can look small counted by modules and large
counted by packages. [One target, measured](#one-target-measured) shows such a
pair.

## What it does

```
depmag surface TARGET                    rank direct dependencies by the surface
                                         they own
depmag impact  TARGET DIRECT_ROOT        what disappears, and what stays, if the
                                         target stops importing this dependency
depmag who     TARGET MODULE_OR_PACKAGE  which dependencies keep this indirect
                                         module reachable, and whether removing
                                         one is enough
                                         NOT BUILT: the grammar accepts it,
                                         then it exits 2 with "`who` is not
                                         built in this build" (see Status)
```

Flags go between the command and its arguments. This build refuses a flag
placed after `TARGET`.

Three properties distinguish it from reading the manifest:

**Target-scoped.** Analysis is scoped to a build target, not a repository.
`./cmd/server` and `./cmd/migrate` have different answers.

**Marginal, not subtree.** Removing a dependency means cutting the imports your
own code makes, then recomputing what is still reachable — not pretending the
module never existed. A dependency whose whole surface other dependencies also
reach costs you nothing to drop, and the tool says so. One whose module stays
reachable through another dependency can still cost packages.

**Ownership is explicit.** Every row is a partition: `REACH = LOST + SHARED`.
Where a dependency's surface is currently paid for by something else, that shows
as `LOST 0 / SHARED 111` for `google.golang.org/grpc` below, which is a very
different statement from *this is free*.

## One target, measured

The `gh` binary of `cli/cli`, target `./cmd/gh`, at commit
`cebba8ca6c71e85a6bbac445de411690802298ac`, run from the clone's root:

```
env -u GOWORK -u GOFLAGS depmag surface --goos=linux --goarch=amd64 --cgo=0 --tests=exclude ./cmd/gh
env -u GOWORK -u GOFLAGS depmag impact  --goos=linux --goarch=amd64 --cgo=0 --tests=exclude ./cmd/gh DIRECT_ROOT
```

The target reaches 597 external packages in 165 modules through 53 direct
roots. Six of the 53 `surface` rows follow. The last column is `impact`'s
answer to whether the root's own module stays reachable once the target's
imports of it are cut. `surface` prints this legend for REACH beside its table
(the `reachGloss` text in `internal/report/surface.go`):

```
  REACH      external packages this root reaches, on routes that never pass
             back into first-party code your target reaches on its own
```

| Direct root | REACH | LOST | SHARED | AFF | FULL | Root module still reachable |
|---|--:|--:|--:|--:|--:|---|
| `github.com/sigstore/sigstore-go` | 326 | 171 | 155 | 57 | 48 | no |
| `github.com/cli/go-gh/v2` | 126 | 42 | 84 | 18 | 15 | no |
| `github.com/google/go-containerregistry` | 45 | 40 | 5 | 6 | 4 | yes, through `github.com/sigstore/sigstore-go` and `github.com/theupdateframework/go-tuf/v2` |
| `charm.land/huh/v2` | 39 | 14 | 25 | 7 | 6 | no |
| `github.com/charmbracelet/glamour` | 64 | 0 | 64 | 0 | 0 | yes, through `github.com/cli/go-gh/v2` |
| `google.golang.org/grpc` | 111 | 0 | 111 | 0 | 0 | yes, through `github.com/sigstore/sigstore-go` |

- `grpc` reaches 111 packages, and cutting the target's imports of it loses
  none of them. All 111 stay reachable through other roots, and its module
  stays reachable through `sigstore-go`.
- `go-containerregistry` shows that the two facts are separate. Cutting its
  imports loses 40 packages, but the module stays in the build through two
  other roots.
- Counted by modules fully removed, `huh` (6) ranks above
  `go-containerregistry` (4). Counted by packages lost, the order reverses
  (14 against 40).

These figures were re-run with depmag built from `d0260d3` and
`go1.27.1 darwin/arm64`. The two commands above produced them. The re-run's
53 `surface` rows, and the 53 `impact` records as parsed into the file's 12
columns, equal the pilot's record for this target,
`docs/implementation/pilot-data/4-cli--cmd-gh.tsv`. That record was collected
with the build from `d57c2bb`, and `cmd/`, `internal/` and `go.mod` do not
differ between the two commits. The default path is offline, so the Go module
cache must already hold the target's dependencies (§9.2).

## What the pilot measured

**Development set. Not cited as evidence** (§14.2). The pilot is five
repositories and ten targets. The targets, pinned commits and build context
were pre-registered in `docs/implementation/PILOT-REGISTRATION.md` before any
collection. The run, and the one deviation from the registration's procedure
that it records, are in `docs/implementation/PILOT-OBSERVATIONS.md`.

It measures co-ownership as §14.1 defines it. A direct root is co-owned when,
after its entry edges are cut, its module is still reachable through another
direct root. Retention through an unresolved `local` boundary would not count.
It was 0 in every one of the 591 `impact` runs, and every target's ownership
attribution was complete.

| Repository | §14.3 class | Targets | Co-owned roots | Rate |
|---|---|--:|--:|--:|
| kubernetes | D, monorepo | 3 | 95/188 | 50.53% |
| consul | A, one primary binary | 1 | 50/98 | 51.02% |
| prometheus | B, several binaries | 4 | 95/229 | 41.48% |
| cli | A, one primary binary | 1 | 33/53 | 62.26% |
| grpc-go | C, `library_aggregate` | 1 | 13/23 | 56.52% |

Across the four application repositories, the pooled rate is
273/568 = 48.06% and the median per-repository rate is 50.78%. grpc-go is a
library aggregate, which §14.3 C keeps as its own stratum. It is not pooled
with the other four.

Each fraction counts the rows reading `yes` in the `root_still_reachable`
column of the committed per-root files. Their `retained_via_unresolved_local`
column is 0 in every row. From the repository root:

```
for r in kubernetes consul prometheus cli grpc-go; do
  awk -F'\t' -v r=$r 'FNR>1 {n++; y += ($9 == "yes")} END {print r, y "/" n}' \
    docs/implementation/pilot-data/*-$r--*.tsv
done
```

For kubernetes and prometheus the rate sums roots across targets. How a
multi-target repository's targets combine is not registered.
`PILOT-OBSERVATIONS.md` computes four readings, and all four keep every rate
above in the same band.

**The bands were fixed before measuring.** §14.2 defines three bands: `< 10%`
rare, `10% – 25%` inconclusive, and `> 25%` common. Every rate above falls in
`> 25%`. The bands were written in `7b40d43` (2026-08-27), the commit that
defined the specification, and an ancestor of every registration commit. The
registration was first committed in `5b7c3b3` (2026-09-04). Its pinned commits
and four-target Prometheus list were added in `0edf2ff`, and its build context
in `dc42f22`, both on 2026-09-10. Its last edit is `d57c2bb` (2026-09-10
21:35 +0200), which is also the pilot's build commit. The collection was
recorded in `2a594cd` (2026-09-10 22:30 +0200). The bands text has not changed
since `7b40d43`: `git log -L '/^Bands:/,+7:spec/depmag_spec.md'` lists
no other commit.

**What this does not establish.**

- It is not evidence for the product's claim. The confirmatory corpus is
  twenty repositories, not yet chosen (O2). The five pilot repositories are
  declared development-set carry-overs, so any of them selected into the
  twenty is reported separately (§14.2 clause 4; registration,
  "Recorded gaps and constraints").
- §14.5's `aggregate / target` statistic is not computed. It needs one run
  over all of a multi-target repository's registered targets, and the CLI
  refuses a multi-pattern target (D17).
- Owner sets, which §14.4 requires for each direct root, are not recorded,
  because `who` is not built.
- Configuration discovery was not exercised. The two configured repositories
  were given their configuration with `--config`.

## What it is not

Not a vulnerability scanner, a binary-size analyzer, a dependency updater, a
license scanner, or a health-score service. Mature tools exist for each.
Integrations may consume their output; DepMag does not reimplement them.

It issues no scores and no verdicts. Whether a dependency is worth its surface
is a human decision.

## Running locally

```
make check                        gofmt, go vet, go test, governance tests;
                                  fails if running them changes module files
make help                         list targets
go build -o depmag ./cmd/depmag   build the CLI
```

No network access on the default path, no account, no API key. Every Go command
runs with `GOPROXY=off` and `GOTOOLCHAIN=local` unless `--allow-download` is
given. The only external process invoked is the Go toolchain.

## Layout

```
cmd/depmag/                  the CLI
internal/                    collection, classification, reachability, reports
spec/depmag_spec.md          normative specification
docs/decisions/              decision records; open questions
docs/implementation/         milestone, defect and pilot records
scripts/clone-pilot.sh       clone the pilot repositories at their pinned commits
```

`GOVERNANCE.md` is the vendor-neutral agent contract. Canonical roles,
workflows, and shared enforcement live under `ai-governance/`. `AGENTS.md`,
`CLAUDE.md`, `.codex/`, and `.claude/` are client discovery adapters only.

## License

See `LICENSE`.

## Status of open decisions

One decision remains open and is recorded in
`docs/decisions/PENDING-DECISIONS.md`:

- **O2**: which repositories form the validation corpus. It is partially
  resolved. The five pilot repositories are pre-registered and the pilot has
  run. The twenty confirmatory repositories are not chosen.

ADR-0003 — which packages matched by a target seed the first-party closure —
was listed here as open after it was accepted. It is **Accepted**
(`docs/decisions/ADR-0003-matched-packages.md`, `**Status:** Accepted`) and is
recorded as resolved in `PENDING-DECISIONS.md`.
