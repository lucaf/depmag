# DepMag architecture

How the code of DepMag is laid out in the commit this copy belongs to, which
can be later than the newest release, and how one analysis moves through it. To
read about a release, open this document at its tag. The releases so far
differ. `v0.1.0`, `v0.2.0` and `v0.3.0` record neither the tool tags nor
GOFIPS140 (ADR-0018) and do not have `internal/gotool/tooltags.go`; their
`cmd/depmag` does not import `internal/ownership`; and they have two more
programs, `internal/corpusownership` and `internal/corpusreport`. `v0.1.0` and
`v0.2.0` do not build a screen in memory and write it once, as described below:
they report a failed write of a document, and not of a screen (ADR-0015). They
do not have the files `internal/gotool/env.go` and
`internal/report/origins.go`. `v0.1.0` also has neither the `GOFLAGS` warning
described below nor its two files, `cmd/depmag/goflags.go` and
`internal/buildctx/unapplied.go`.

**This document is not normative.** It names packages and files so you can
find your way. The rules are in `spec/depmag_spec.md` and the Accepted ADRs
under `docs/decisions/`, and every rule mentioned here points to the section
that states it. Where the code and this document disagree, read the code;
where either disagrees with the specification, the specification is right.

For how to use DepMag, read the [user manual](USER-MANUAL.md).

## The packages

| Package | Files | Job |
|---|---|---|
| `cmd/depmag` | `main.go`, `goflags.go`, `producer.go` | The command line: the three commands and their flags (§6.1), the exit codes, the warning about unapplied `GOFLAGS` entries (§2.2.1, ADR-0014), and the producer read from the binary's build information (§8.4, ADR-0010). |
| `internal/buildctx` | `buildctx.go`, `unapplied.go` | The effective build context: flags merged with what the Go command observes, `GOFLAGS` validated, disagreements and the ten refused entries rejected, the `GOFLAGS` the collection passes on, and the entries it does not apply (§2.2, §2.2.1). |
| `internal/gotool` | `gotool.go`, `env.go`, `pwd.go`, `tooltags.go`, `workfile.go` | Runs the Go command under the offline contract and decodes its JSON (§9, §9.2). One `Runner` per load, so every Go command of a load sees one environment; `--tests=only` makes two loads, and `collect/contextchange.go` refuses a run whose two loads resolved different contexts. |
| `internal/collect` | `collect.go`, `target.go`, `outsidemodule.go`, `contextchange.go`, `reported.go`, `who.go`, `allpaths.go` | Builds the target-scoped package graph and runs the analysis. `internal/gotool` and `internal/ownership` also handle machine-local paths, which the Go command reports and configuration discovery needs; `collect` keeps them out of the result (§9.4). |
| `internal/ownership` | `config.go`, `classify.go` | Finds and reads `.depmag.json` (`config.go`, §4.6), then classifies every module (`classify.go`, §4.3, ADR-0002). |
| `internal/reach` | `reach.go`, `owners.go`, `impact.go`, `who.go`, `allpaths.go` | The graph algorithms: first-party closure, direct roots and entry edges, owner sets, edge-removal impact, and `who`'s owners and paths (§2.4 to §3.7, §4.8, §6.4). |
| `internal/model` | `model.go` | The data: packages, modules, edges, and the result types (§8). No machine-local path. |
| `internal/report` | `surface.go`, `impact.go`, `who.go`, `packages.go`, `allpaths.go`, `scope.go`, `category.go`, `command.go`, `document.go`, `producer.go`, `report.go`, `origins.go` | Renders a finished result as a screen or as a `--json` document (§6.2 to §6.4, §7, §8.4). It computes nothing the analysis did not. |
| `internal/docs` | tests only | Keeps `MATRIX-READINGS.md`'s line citations and the §11 fixture registry true; run by `make check`. |
| `internal/scopecheck` | program | The checker of §14.6's target-scoping comparison, outside the analyzer: it imports no analyzer package and reads DepMag's JSON documents. |

## How the packages depend on each other

Arrows point from a package to the packages it imports. Analysis never
depends on reporting (§8.3).

```mermaid
flowchart TD
  cli["cmd/depmag"] --> report["internal/report"]
  cli --> collect["internal/collect"]
  cli --> buildctx["internal/buildctx"]
  cli --> model["internal/model"]
  cli --> ownership["internal/ownership"]
  report --> collect
  report --> reach["internal/reach"]
  report --> ownership
  report --> buildctx
  report --> model
  collect --> reach
  collect --> ownership
  collect --> gotool["internal/gotool"]
  collect --> buildctx
  collect --> model
  reach --> model
  ownership --> model
```

`internal/buildctx`, `internal/gotool` and `internal/model` import no other
DepMag package. `internal/scopecheck` is outside this picture: it reads
documents, not packages.

## One analysis, from the command line to the output

`cmd/depmag/main.go` parses the command, its flags and its arguments. For
`impact` and `who` the last argument is the subject and the rest are patterns
(§6.1). It then calls `collect.Collect` once, and hands the result to a
renderer in `internal/report`.

```mermaid
flowchart TD
  A["cmd/depmag: parse command, flags, patterns, subject"] --> B["collect: refuse reserved and unanchored spellings (stage 1, §2.1)"]
  B --> C["gotool: go env -json"]
  C --> D["collect: analysis root (§2.2), vendor-mode detection (§9.3)"]
  D --> E["buildctx: resolve the effective context, validate GOFLAGS, refuse conflicts and the ten entries (§2.2.1)"]
  E --> F["collect: overlay guards (§2.2.1)"]
  F --> G["gotool: go list -pgo=off -deps -json, with -test for --tests=include or only (§9, §10)"]
  G --> H["collect: target checks: Match values (stage 2), every pattern matched, vendor refusal, no-module target, cache stop (§2.1, §4.3.1, §9.1.1, §9.4)"]
  H --> I["ownership: discover and read .depmag.json once (§4.6)"]
  I --> J["collect: label targets outside the root (§9.4)"]
  J --> T["gotool: go list -m, for the tool tags (§2.2.1, §9)"]
  T --> U["collect: build the graph, drop machine-local paths (§9.4)"]
  U --> K["ownership: validate the rules against the graph, classify every module (§4.3, §4.6)"]
  K --> L["reach: first-party closure F0 (§2.4)"]
  L --> M["reach: direct roots and entry edges (§2.5, §2.6)"]
  M --> N["reach: owner sets and completeness (§3.4, §4.8)"]
  N --> O["reach: edge-removal impact per root (§3.2, §3.4, §3.5)"]
  O --> P["collect: reporting view, by package path (§10.2, §10.3)"]
  P --> Q["collect: check every listed package against its module (§9.4)"]
  Q --> R["report: screen or --json document"]
  R --> W["report: the whole result in one write to stdout (§6.1)"]
  W --> S["exit 0, with one warning on stderr if a GOFLAGS entry was not applied (§2.2.1)"]
  B -. "any refusal or failure" .-> X["stderr, exit 2, no result"]
  E -.-> X
  F -.-> X
  H -.-> X
  T -.-> X
  K -.-> X
  W -. "stdout did not take all of it" .-> Y["stderr, exit 2; what stdout took is not a result"]
```

Each step, with the file it lives in:

1. **Stage 1 of the anchor check** (`collect/target.go`). The pattern
   strings are checked for a reserved name or a missing literal start before
   any Go command runs (§2.1). It is an optimisation; stage 2 below is the
   guarantee.
2. **Environment** (`gotool/gotool.go`, `gotool/env.go`). `go env -json` under
   the offline contract, `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`,
   `GOTOOLCHAIN=local`, unless `--allow-download` is given (§9.2). An inherited
   `-changed` makes that answer partial, and `env.go` then asks again with
   `-changed=false` ([D72](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d72--with--changed-in-goflags-depmag-says-it-is-not-inside-a-go-module)).
   `gotool/pwd.go` sets `PWD` so the Go command sees the folder as spelled.
   Every result records the GOFIPS140 this answer reports; a run whose answer has
   none ends there (§9, ADR-0018).
3. **Analysis root and vendor mode** (`collect/collect.go`). The root is the
   `go.work` folder in a workspace, otherwise the main module's root (§2.2).
   Vendor mode is detected from the `vendor` folder on disk (§9.3).
4. **Effective context** (`buildctx/buildctx.go`, `Resolve`). Flags are merged
   with the observed environment. A disagreement is refused, naming both
   sources, never resolved by precedence; `GOFLAGS` is split and validated as
   the Go command reads it, and the ten instrumentation, compiler, build-mode
   and linker entries are refused (§2.2.1). `GoFlags` builds the `GOFLAGS`
   the collection passes on: a fixed list of entries that change no graph,
   then `-mod` at its resolved value and the `-modfile` and `-overlay` that
   were recorded; every other entry is dropped. The build tags go on each
   `go list` command line instead (`ListArgs`, [D57](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d57--a---tags-value-holding-a-goflags-separator-added-entries-to-the-collections-goflags-an-overlay-never-recorded-or--modmod-writing-gomod)).
   For the warning below, `UnappliedEntries` (`buildctx/unapplied.go`) reads
   the dropped entries, and `-pgo`, which every load overrides, and returns
   the distinct flag names that may be printed and the number of distinct
   names that may not.
5. **Overlay guards** (`collect/collect.go`). An `-overlay` that would move
   the module or workspace the Go command finds (`overlayMovesDiscovery`),
   that touches the analysis root's `vendor` folder (`overlayTouchesVendor`),
   or that replaces or deletes the `-modfile` in effect
   (`overlayReplacesModfile`) is refused before any package is loaded
   (§2.2.1). In workspace mode a user's `-overlay` is refused in `Resolve`,
   and `protectWorkspaceSum` passes the Go command an overlay of its own so
   that it cannot write the workspace's checksum file (§9.3, [D53](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d53--in-workspace-mode-the-collection-writes-goworksum)).
6. **The load** (`collect/collect.go`, `gotool/gotool.go`). `go list -pgo=off
   -deps -json` for the target, with `-test` when tests are included (§9,
   §10.2, ADR-0006). A `go list` that exits non-zero is not analysed (§9).
   Under `--tests=only` a second load without tests gives the runtime surface
   to project against (§10.1); `collect/contextchange.go` refuses a run whose
   two loads resolved different contexts. Once a load's target has passed the
   checks of step 7 and has its labels, and before its graph is built,
   `go list -m -f '{{context.ToolTags}}'` (`gotool/tooltags.go`) reads the tool
   tags in the load's own folder and environment; a workspace prints the list
   once for each member, and the lists must be equal (§2.2.1, §9, ADR-0018).
7. **Target checks** (`collect/target.go`, `collect/outsidemodule.go`). In
   the order §9.1.1 gives: stage 2 on each record's reported `Match` (§2.1);
   every pattern must match a package (§4.3.1); §9.4's vendor-layout refusal;
   a target whose matched packages all belong to no module (§4.3.1); and the
   cache stop (§9.4, ADR-0013).
8. **Configuration discovery** (`ownership/config.go`, `Discover`). Candidates
   are the workspace root and the roots of the modules owning matched
   packages; more than one is a conflict, and the file is read and hashed once
   (§4.6, ADR-0001).
9. **Target labels and the graph** (`collect/collect.go`, `collect/target.go`,
   `collect/outsidemodule.go`). Each pattern is rendered relative to the
   analysis root, a pattern outside it gets a label (§9.4, ADR-0011,
   ADR-0012), the graph is built into `model` types, and absolute paths are
   dropped.
10. **Classification** (`ownership/classify.go`, `Classify`). The rules are
    validated against this target's graph; a fatal finding ends the run, and
    the others are recorded (§4.6, §9.1.1). Each module gets its class by
    §4.3's order and any assertion (§4.3, ADR-0002).
11. **Reachability** (`reach/reach.go`, `reach/owners.go`, `reach/impact.go`).
    The first-party closure `F0`, seeded by the matched packages (§2.4); the
    direct roots and their entry edges (§2.5, §2.6); each root's `R_X` by a
    walk that stops at `F0`, and the owner sets and completeness read from
    them (§3.4, §4.8, ADR-0004); and for each root, its entry edges cut and
    reachability recomputed, giving `L_X`, `S_X` and the module counts (§3.2,
    §3.4, §3.5). `REACH = LOST + SHARED` and the target-level identity are
    asserted at run time, where §4.8 says they apply (§3.4).
12. **Reporting view** (`collect/reported.go`). Test variants are merged by
    package path, and `--tests=only` sets are projected to the test-only
    surface (§10.2, §10.3). Nothing in the analysis reads this view.
13. **Module placement check** (`collect/outsidemodule.go`). Immediately before
    the result is returned, every listed package is checked against the module
    the Go command places it in (§9.4).
14. **Rendering** (`internal/report`). `surface.go`, `impact.go` and `who.go`
    write the screens, `document.go` the `--json` documents. `who` resolves
    its subject at this point, through `collect/who.go` and `reach/who.go`, and
    `--all-paths` enumerates paths through `reach/allpaths.go` (§6.4).

Any refusal or failure on the way returns an error to `cmd/depmag`, which
prints it on standard error and exits 2 with nothing on standard output
(§6.1). `impact` on a subject that is not a direct root, and an ambiguous
`who` subject, are such errors too (§6.3, §6.4).

One failure can leave something there: standard output not taking the whole
result. A renderer builds the screen or document in memory and hands it over
in one write (`writeResult`, `report/report.go`), the last step before the
warning below, and the error of that write goes the same way, to standard
error and exit 2. What standard output took is then a beginning of the result
and not a result (§6.1, §8.4). The functions that write a screen take a
`*bytes.Buffer`, so none of them has a write error to drop (ADR-0015).

A write that fails with a broken pipe ends the run by SIGPIPE on standard
output, which is Go's own behaviour. On standard error it changes nothing:
`cmd/depmag` ignores SIGPIPE from its first write there (`errorStream`,
`main.go`). By then the result has been written or never will be, and no Go
command is started after it.

A run that exits 0 writes to standard error only the warning of §2.2.1, and
nothing where no inherited `GOFLAGS` entry was dropped or overridden. It is
one line, which names each distinct flag it may print once and, where there
are any, gives the number of distinct names it may not print (ADR-0014). `cmd/depmag` writes it
after the renderer has returned no error, from `Result.UnappliedGoflags`; no
screen or document carries it. If standard error does not take it, the run
still exits 0 (§2.2.1).

## The structure of the output

Every successful result is a screen, or with `--json` a document, for one
command (§7.6, §8.4).

```mermaid
flowchart TB
  subgraph Screen["screen (default)"]
    direction TB
    h1["title: DepMag surface | impact — ROOT | who — SUBJECT"]
    h2["produced by DepMag VERSION, revision, modified"]
    h3["Target"]
    h4["Build context"]
    h1 --> h2 --> h3 --> h4
    h4 --> sf["surface: summary, attribution,<br/>local bucket, table and legend,<br/>configuration"]
    h4 --> im["impact: attribution, edges cut,<br/>after the cut, module table,<br/>retained modules"]
    h4 --> wh["who: subject, count, owners and paths,<br/>ownership, removal condition"]
  end
  subgraph Doc["--json document"]
    direction TB
    e["envelope: schema_version, producer, target,<br/>target_locations, effective_context,<br/>config (when selected), classification,<br/>findings, matched_packages,<br/>first_party_modules, modules,<br/>ownership_complete, unresolved_local_boundaries,<br/>ownerless_external_packages,<br/>ownerless_origins"]
    e --> ps["surface"]
    e --> pi["impact"]
    e --> pw["who"]
  end
```

- **Screens** (`internal/report`). `surface.go`, `impact.go` and `who.go`
  write each screen's title and producer line; `scope.go` writes what every
  screen carries next, the target and the build context (§7.6), and the
  configuration block. `surface.go`, `impact.go`, `who.go`, `packages.go` and
  `allpaths.go` write each command's body; `origins.go` holds the rules for
  wording and naming the origins of paths no direct root controls (§4.8,
  ADR-0016); `category.go`
  writes the `golang.org/x/*` split (§5.2); `command.go` writes the commands
  DepMag suggests (§9.4). The exact bytes are not a public promise.
- **Documents** (`internal/report/document.go`). One envelope and exactly one
  payload, named after the command (§8.4). `schema_version` is 1
  (`SchemaVersion`); it is the document's shape, not DepMag's version.
  `producer.go` holds the producer object, which `cmd/depmag/producer.go`
  fills from the binary's build information (§8.4, ADR-0010).

## Where the rules are

| Topic | Specification | Main code |
|---|---|---|
| Targets and anchoring | §2.1, §4.3.1 | `collect/target.go` |
| Build context and `GOFLAGS` | §2.2, §2.2.1, §2.2.2 | `buildctx/buildctx.go`, `buildctx/unapplied.go`, `collect/collect.go`, `cmd/depmag/goflags.go` |
| Ownership classes and configuration | §2.3, §4 | `ownership/config.go`, `ownership/classify.go` |
| First-party closure, roots, entry edges | §2.4 to §2.6 | `reach/reach.go` |
| Sets, partition, impact | §3 | `reach/owners.go`, `reach/impact.go` |
| Incomplete attribution, origins | §4.8 | `reach/owners.go`, `report/surface.go`, `report/origins.go` |
| Commands and screens | §6, §7 | `cmd/depmag/main.go`, `internal/report` |
| Documents | §8.4 | `report/document.go` |
| Acquisition, offline, paths | §9 | `gotool/gotool.go`, `collect/collect.go`, `collect/outsidemodule.go` |
| Test surface | §10 | `collect/collect.go`, `collect/reported.go` |
| Fixture matrix | §11 | `internal/docs` (registry), tests beside each package |

## The repository, and how to check it

```
cmd/depmag/                  the CLI
internal/                    collection, classification, reachability, reports
spec/depmag_spec.md          normative specification
docs/USER-MANUAL.md          the user manual
docs/EXAMPLES.md             longer measured examples
docs/VALIDATION.md           what the pilot and the corpus measured
docs/STATUS.md               what is open now
docs/ARCHITECTURE.md         how the code is laid out
docs/RELEASE-NOTES-v0.3.0.md release notes; those of v0.2.0 and v0.1.0 are beside it
docs/decisions/              decision records
docs/implementation/         milestone and release records; the §11 readings
```

`GOVERNANCE.md` is the vendor-neutral agent contract. Canonical roles,
workflows, and shared enforcement live under `ai-governance/`. `AGENTS.md`,
`CLAUDE.md`, `.codex/`, and `.claude/` are client discovery adapters only.

To build and check it from a checkout:

```
make check                        gofmt, go vet, go test, governance tests;
                                  fails if running them changes module files
make help                         list targets
go build ./cmd/depmag             build the CLI as ./depmag
```
