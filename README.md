# DepMag

A target-scoped Go dependency surface, ownership, and reverse-attribution analyzer.

## A real answer first

[fzf](https://github.com/junegunn/fzf) imports `golang.org/x/sys` directly,
from three of its packages. What would it stop reaching if it dropped those
imports?

```sh
git clone https://github.com/junegunn/fzf
cd fzf
git checkout 9438a918fbdefe05b1ead1fcfe598d906c3011f1
go mod download
depmag impact --cgo=0 . golang.org/x/sys
```

An excerpt of the answer, with lines left out between these:

```
  3 first-party -> golang.org/x/sys package edges cut

  Reachable packages                    1
  Packages lost                         0
  Retained                              1
    through other roots                 1

  Root module still reachable
    yes — cutting these edges does not remove the module from the target

  Still reachable through
    github.com/mattn/go-isatty
    golang.org/x/term
```

In this build, no external package would go away. fzf reaches one package of
`golang.org/x/sys`, and `go-isatty` and `golang.org/x/term`, which fzf also
imports directly, still reach it. By contrast, `depmag surface --cgo=0 .`
shows that `github.com/charlievieth/fastwalk` reaches 3 external packages, of
which 3 would be lost and 0 are shared.

Measured on 2026-12-22 with DepMag `v0.1.0`, installed with `go install`, on
go1.27.1, linux/arm64. The answer holds for that fzf revision and build
context; another platform or setting can give a different one. Without `--goos`
and `--goarch`, the commands above analyse for the `GOOS` and `GOARCH` your Go
environment gives: your own platform, unless either is set in the environment
or with `go env -w`. DepMag runs offline by default, which is why
`go mod download` comes first. The
[verification record](docs/implementation/RELEASE-VERIFICATION-v0.1.0.md#follow-up-2026-12-22-go-install-on-linux)
has the details. To try DepMag yourself, see
[Install and first use](#install-and-first-use).

## Status

> **Status: 0.x.** `v0.2.0` is the second public release, after `v0.1.0`.
> Interfaces may change before 1.0.0. See the
> [release notes](docs/RELEASE-NOTES-v0.2.0.md) for what changed and for known
> limitations.
>
> Target-scoped graph collection, ownership
> configuration discovery, module classification, and the `surface`, `impact`
> and `who` analyses are implemented and answer today.
> `who` accepts `--module`, `--package`, `--packages` (owners per package) and
> `--all-paths` (every path per owner, not only one shortest). `--tests` takes
> `exclude`, `include` or `only`. `--tests=only` analyzes the test-aware
> graph and projects reported sets to the test-only surface, as §10.2
> defines per command; some figures are not projected, and the
> human-readable output says which. Output is
> human-readable by default; `--json` writes §8.4's machine-readable document
> for each command. Every command takes a target of one or more
> patterns (§2.1, §4.3.1); `impact` and `who` take their subject as the last
> argument, after the patterns, as §6.1 assigns the roles by position.
> `spec/depmag_spec.md` is normative.
>
> The confirmatory corpus has been registered
> ([CORPUS-REGISTRATION.md](docs/implementation/CORPUS-REGISTRATION.md)) and
> measured ([CORPUS-RESULTS.md](docs/implementation/CORPUS-RESULTS.md)). On
> its co-ownership band finding, read from §14.2's median-based statistic,
> the owner has decided to continue developing the core analyzer
> ([CORPUS-CONCLUSION.md](docs/implementation/CORPUS-CONCLUSION.md)), with
> the report's reporting interpretations still conditional.
>
> **Known limitation.** Two repository-write defects recorded in
> [DEFECTS.md](docs/implementation/DEFECTS.md) are fixed. "D48 — An inherited
> `-mod=mod` makes the collection write go.mod or go.sum": an inherited `-mod`
> that disagrees with the detected module mode is refused, exit 2, before any
> load. "D53 — In workspace mode the collection writes go.work.sum": a
> workspace analysis that the Go command could complete only by adding
> checksums to the workspace's checksum file is refused, exit 2 with no
> result, before the file is written; measured on the three toolchains the CI
> matrix runs. Such an analysis needs the temporary directory the Go command
> itself uses, and can be refused where that checksum file cannot be
> inspected or changes while it runs, even where the Go command alone would
> analyse it. The checksum file must be a regular file or absent: a symbolic
> link (to a shared checksum file, say), a directory or any other kind of
> entry there is refused, exit 2 with no result, including layouts the Go
> command alone analyses.
> Other writes are recorded there too, among them D54's, a Go
> cache placed inside the repository, so no run is claimed to write nothing.

## Documentation

- [User manual](docs/USER-MANUAL.md): each command, its flags, what every
  part of its output means, and DepMag's limitations, with examples.
- [Architecture](docs/ARCHITECTURE.md): how one analysis flows through the
  packages, and how the output is structured.
- [Release notes for v0.2.0](docs/RELEASE-NOTES-v0.2.0.md): what changed since
  v0.1.0, the known limitations and the compatibility policy. The
  [notes for v0.1.0](docs/RELEASE-NOTES-v0.1.0.md) are kept.

## Install and first use

DepMag needs a Go toolchain at version 1.26.3 or later (the `go` directive of
its `go.mod`) and a POSIX host: macOS, Linux, or Windows under WSL. Build it
from a checkout of the release tag:

```sh
git clone https://github.com/lucaf/depmag
cd depmag
git checkout v0.2.0
go build -o depmag ./cmd/depmag
```

WSL had not been tested when v0.2.0 was prepared. Whether a repository under
the Windows drive mount (`/mnt/c`) is supported is an open question,
[PENDING-DECISIONS.md](docs/decisions/PENDING-DECISIONS.md) O9, so keep
your repositories on WSL's own Linux filesystem.

Put the `depmag` binary on your `PATH`. Optionally,
`go install github.com/lucaf/depmag/cmd/depmag@v0.2.0` builds it from the
module proxy instead. On 2026-12-23, after v0.2.0 was published, that route was
checked with go1.27.1 and the default `GOPROXY`, on linux/arm64 and on
linux/amd64 under emulation, not on amd64 hardware. On each, the installed
binary ran the first-use example below, and both runs exited 0. On a separate
project, whose dependency was not in the module cache, it exited 2 and said so.
Each was run with the network connected and again with it disconnected. The
route was not checked on any other platform, macOS included. The
[verification record](docs/implementation/RELEASE-VERIFICATION-v0.2.0.md)
says what was run. The route stays optional: these checks do not make it a
supported one.

> **Check your `GOFLAGS` first.** DepMag reads `GOFLAGS` and handles some
> entries itself, but any entry left over after its validation and its
> defined handling is **dropped**, `-e` for example. A successful report can
> then describe a different build from the one your `GOFLAGS` would give. When
> that happens in a run that exits 0, it writes one warning on standard error
> that names each flag it did not apply, and counts those whose names it does
> not print; the report itself is unchanged. `v0.1.0` writes no warning. DepMag refuses ten entries
> outright: `-race`, `-msan`, `-asan`, `-compiler`, `-cover`, `-coverpkg`,
> `-covermode`, `-buildmode`, `-ldflags` and `-linkshared`. The
> [user manual](docs/USER-MANUAL.md#limitations) explains both.

A first run, in a new folder outside the DepMag checkout. It needs no network
and starts from an empty module cache:

```sh
export GOMODCACHE="$(mktemp -d)"
unset GOFLAGS GOWORK
mkdir -p hello/dep hello/cmd/hello && cd hello
printf 'module example.com/hello\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n' > go.mod
printf 'module example.com/dep\n\ngo 1.24\n' > dep/go.mod
printf 'package dep\n\nfunc Hello() string { return "hello" }\n' > dep/dep.go
printf 'package main\n\nimport "example.com/dep"\n\nfunc main() { println(dep.Hello()) }\n' > cmd/hello/main.go
depmag surface ./cmd/hello
```

`example.com/dep` comes from a folder through `replace`, so DepMag does not
know who owns it. It reports it as an unclassified `local` module, outside
the counts:

```
Unclassified local modules: 1     (not counted above)
  example.com/dep  [replace -> ./dep]

  Classify these in .depmag.json to include or exclude them.
```

Classify it as third-party and run again:

```sh
echo '{"ownership": {"external": ["example.com/dep"]}}' > .depmag.json
depmag surface ./cmd/hello
```

Now it is a direct root of the target:

```
DIRECT ROOT       REACH   LOST  SHARED   AFF  FULL
example.com/dep       1      1       0     1     1
```

Both runs exit 0. The full screens also show the producer and the build
context. These excerpts were printed by a binary built
from this repository on go1.27.1, darwin/arm64. The
[user manual](docs/USER-MANUAL.md) goes on from here.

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
                                         module or package reachable, and what
                                         would have to stop for it to disappear
```

`TARGET` is one or more patterns. For `impact` and `who` the last argument is
the subject and every argument before it is a pattern, so
`depmag who ./cmd/app ./cmd/tool corp.example/y` asks about `corp.example/y`
for a target of two patterns.

A `who` subject that is both a reachable package and a reachable module is
checked by class first. If both readings are third-party, it is refused as
ambiguous until `--module` or `--package` names one. If only one is, `who`
says so and offers a command for that one. If neither is, `who` answers that
the subject is reachable, names its class, and says that the question it
answers is not about that subject, with no owner or package count.

Flags go between the command and its arguments. This build refuses a flag
placed among or after the positional arguments.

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

<!-- depmag-output: internal/collect/testdata/edgeremoval | surface ./cmd/app -->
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

## When removing the owners is not enough

`who` names the direct roots that keep a module or package reachable, and says
what would have to stop for it to disappear. The example below is this
repository's test fixture `internal/collect/testdata/whoincomplete`, not a real
project. Run from its `app` directory:

```
depmag who ./cmd/app corp.example/y
```

prints, after the target and build context:

<!-- depmag-output: internal/collect/testdata/whoincomplete/app | who ./cmd/app corp.example/y -->
```
Direct-root owners
  corp.example/a
    reaches 1 package in this module
    shortest path:
      corp.example/a
        -> corp.example/y/p1
  corp.example/b
    reaches 2 packages in this module
    shortest path:
      corp.example/b
        -> corp.example/y/p1

  Per-owner counts overlap: the subject has 2 reachable packages in total.
  Do not add up the counts above.

Ownership
  shared by 2 direct roots
  INCOMPLETE — at least one path to this subject passes through an unresolved
  local boundary (example.com/wi/tools)

Removal condition
  Eliminating the listed root paths is necessary but may not be sufficient.
  Resolve ownership of example.com/wi/tools to determine the full condition.
```

Two direct roots own `corp.example/y`. A third path reaches it through the
workspace module `example.com/wi/tools`, whose ownership nothing has
established, so no direct root controls that path. Cutting both roots' imports
would leave the module reachable, and the removal condition says so.
`depmag surface ./cmd/app` on the same fixture reports ownership attribution
as complete, because every package there has at least one root owner. `who`
therefore checks every path to its subject rather than relying on that
target-wide figure.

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
multi-target repository's targets combine is not registered; current §14.2
defines a repository's rate as the pooled ratio over its admitted targets.
`PILOT-OBSERVATIONS.md` computes four readings, and all four keep every rate
above in the same band.

**The bands were fixed before measuring.** §14.2 defines three bands: `< 10%`
rare, `10% – 25%` inconclusive, and `> 25%` common. Every rate above falls in
`> 25%`. The bands were written in `7b40d43` (2026-08-27), the commit that
defined the specification, and an ancestor of every registration commit. The
registration was first committed in `5b7c3b3` (2026-09-04). Its pinned commits
and four-target Prometheus list were added in `0edf2ff`, and its build context
in `dc42f22`, both on 2026-09-10. The registration did not change between
the pilot's build at `d57c2bb` and its collection at `2a594cd`. The bands
text has not changed since `7b40d43`:
`git log -L '/^Bands:/,+7:spec/depmag_spec.md'` lists no other commit.

**What this does not establish.**

- It is not evidence for the product's claim. §14's confirmatory
  measurements come from a separate corpus of twenty repositories,
  registered and measured since (above). The five pilot repositories were
  declared development-set carry-overs on 2026-09-10; the owner reversed that
  on 2026-09-25, and they are excluded from the twenty (§14.2 clause 4;
  `docs/decisions/PENDING-DECISIONS.md`, O2, which keeps both decisions).
- The pilot did not compute §14.5's `aggregate / target` statistic. Its
  repository aggregate is the packages of the repository's registered
  in-scope modules under its fixed effective context, with the command's
  package coverage verified before the result is used (§14.5). `surface` has
  taken a multi-pattern target since D17's `surface` half was repaired; no
  aggregate run is recorded here.
- Owner sets, which §14.4 requires for each direct root, are not recorded.
  The per-root files have no column for them.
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
go build ./cmd/depmag             build the CLI as ./depmag
```

No network access on the default path, no account, no API key. Every Go command
runs with `GOPROXY=off` and `GOTOOLCHAIN=local` unless `--allow-download` is
given. The only external process invoked is the Go toolchain.

## Layout

```
cmd/depmag/                  the CLI
internal/                    collection, classification, reachability, reports
spec/depmag_spec.md          normative specification
docs/USER-MANUAL.md          the user manual
docs/ARCHITECTURE.md         how the code is laid out
docs/RELEASE-NOTES-v0.2.0.md release notes; those of v0.1.0 are beside it
docs/decisions/              decision records; open questions
docs/implementation/         milestone, defect, pilot and corpus records
scripts/clone-pilot.sh       clone the pilot repositories at their pinned commits
```

`GOVERNANCE.md` is the vendor-neutral agent contract. Canonical roles,
workflows, and shared enforcement live under `ai-governance/`. `AGENTS.md`,
`CLAUDE.md`, `.codex/`, and `.claude/` are client discovery adapters only.

## License

See `LICENSE`.

## Status of open decisions

Accepted ADRs are the records under `docs/decisions/` whose status reads
`**Status:** Accepted`. Open product and acquisition questions are listed,
each with its own status, under "Open" in
[PENDING-DECISIONS.md](docs/decisions/PENDING-DECISIONS.md). The corpus
report's open reporting questions, including whether configured and
unconfigured repositories may be combined in one figure, are listed under
"Findings" in [CORPUS-RESULTS.md](docs/implementation/CORPUS-RESULTS.md).
The continuation decision resolves none of them
([CORPUS-CONCLUSION.md](docs/implementation/CORPUS-CONCLUSION.md)).
