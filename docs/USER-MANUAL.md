# DepMag user manual

This manual explains how to use DepMag and how to read what it prints. It
describes DepMag as built from the commit this copy belongs to, which can be later
than the newest release. To read about a release, open the manual at its tag. The
releases so far differ from this copy:

- `v0.1.0`, `v0.2.0` and `v0.3.0` record neither the [tool tags nor
  GOFIPS140](#comparing-two-results), on a screen or in a document. Where a
  subject has one owner that controls every path to it, their `who` says,
  without `--all-paths`, that eliminating the owner's *current path* is enough,
  which can be false where the owner has more than one path. They accept some
  [configuration files](#writing-depmagjson) that do not have exactly the shape
  given there, such as one that spells a key `External`, and give no hint about
  [where a relative `--config` starts](#where-a-relative---config-starts).
- `v0.1.0` and `v0.2.0` can exit 0 when a screen
  [could not be written](#exit-codes), can end by SIGPIPE when what they write to
  standard error has no reader, and exit 2 on `-changed` in `GOFLAGS`, which is
  now
  [handled like any other entry](#what-the-report-does-not-show-leftover-goflags-entries)
  DepMag does not apply. Of a path that no direct root controls, they name only
  a `local` module as the [origin](#when-attribution-is-incomplete), even where
  it is another, and their documents have none of the three lists of origins.
  Of a subject that no direct root owns, their `who` says that none *reaches*
  it, which can be false.
- `v0.1.0` also does not write the
  [warning about `GOFLAGS`](#what-the-report-does-not-show-leftover-goflags-entries),
  and where a sentence ends with a target that itself ends in ".", such as
  `./...`, it does not write the target in double quotes.

**It is not normative.** The rules are in the specification,
`spec/depmag_spec.md`, and in the Accepted ADRs under `docs/decisions/`. Each
explanation below names the section (§) it comes from, so you can check the
exact rule there. Where this manual and the specification disagree, the
specification is right.

The exact bytes of the output are not a public promise: spacing and wording
can change between 0.x releases. The exit codes and the documented meaning of
each screen stay stable (see the [release notes](RELEASE-NOTES-v0.3.0.md)).

> **Before you start: check your `GOFLAGS`.** DepMag reads `GOFLAGS` and
> handles some entries itself. Any entry left over after its validation and
> its defined handling is **dropped**, so a successful report can describe a
> different build from the one your `GOFLAGS` would give. A
> `depmag: warning:` line on standard error then names each flag that was not
> applied, and counts those whose names it does not print. Ten entries are
> refused outright. See [Limitations](#limitations).

## Contents

1. [The idea in one picture](#the-idea-in-one-picture)
2. [Running DepMag](#running-depmag)
3. [`surface`](#surface)
4. [`impact`](#impact)
5. [`who`](#who)
6. [Machine-readable output: `--json`](#machine-readable-output---json)
7. [How ownership is decided](#how-ownership-is-decided)
8. [Limitations](#limitations)
9. [Where the examples come from](#where-the-examples-come-from)

## The idea in one picture

You name a **target**: one or more Go package patterns, such as `./cmd/app`
(§2.1). DepMag asks the Go command for the target's package graph and works
on packages, not modules (§3.1).

- The **first-party closure** is every package the target reaches through
  its own code alone, following first-party imports only (§2.4).
- A **direct root** is an external module that a package of the first-party
  closure imports directly (§2.5). It is a dependency your code chose.
- An **entry edge** is one of those imports, from your code into the root
  (§2.6).
- Everything else external is **indirect**: it is reached through some
  direct root.

```mermaid
flowchart LR
  subgraph F0["first-party closure (your code)"]
    app["example.com/er/cmd/app"]
  end
  a["corp.example/a<br/>direct root"]
  b["corp.example/b<br/>direct root"]
  c["corp.example/c<br/>indirect"]
  app -- "entry edge" --> a
  app -- "entry edge" --> b
  b --> a
  a --> c
```

This is the `edgeremoval` fixture used in the examples below. `app` imports
`a` and `b` directly, so both are direct roots. `b` also imports `a`, and `a`
imports `c`. `c` is indirect: no package of your code imports it.

DepMag answers "what if my target stopped importing this root?" by **cutting
that root's entry edges and recomputing what is still reachable** (§3.2). It
does not pretend the module never existed. In the picture, cutting
`app -> a` leaves `a` reachable through `b`, so dropping your import of `a`
removes nothing.

## Running DepMag

```text
depmag surface [flags] TARGET
depmag impact  [flags] TARGET DIRECT_ROOT
depmag who     [flags] TARGET MODULE_OR_PACKAGE
```

- `TARGET` is one or more patterns. For `impact` and `who` the **last**
  argument is the subject and every argument before it is a pattern (§6.1).
  So `depmag who ./cmd/app ./cmd/tool corp.example/y` asks about
  `corp.example/y` for a target of two patterns.
- Flags go **between the command and the arguments**. A flag after the
  arguments is refused, exit 2.
- Run DepMag inside the module or workspace you are analysing. Relative
  patterns are read from the folder you are in, as the Go command reads them.

### Patterns DepMag refuses

A target must name packages, not a role or a scan (§2.1). These are refused,
exit 2:

| Pattern | Why |
|---|---|
| `all`, `tool`, `work`, `std`, `cmd`, `main` | A reserved name: it enrols whatever fills a role, not packages you named. |
| `...`, `...auth` | No literal start: a scan of the whole load. |
| A pattern that matches no package | Every pattern must match something (§4.3.1). |
| A target whose matched packages all belong to no module, such as only standard-library packages | There is no first-party module to start from (§4.3.1). |

`./...`, `./cmd/app` and `corp.example/...` are fine. From the folder that
holds a `go.work`, `./...` does not resolve, so name the members instead,
such as `./app/... ./tools/...` (§2.1).

### Flags

Every command takes these (§6.1):

| Flag | What it does |
|---|---|
| `--goos=OS` | Analyse for this GOOS, as the Go command would build for it. |
| `--goarch=ARCH` | Analyse for this GOARCH. |
| `--tags=LIST` | Build tags, separated by commas or spaces. |
| `--cgo=0` or `--cgo=1` | Set CGO_ENABLED for the analysis. An empty `--cgo=` is treated as omitted; any other value is refused, exit 2. Without it, DepMag uses your environment's `CGO_ENABLED` if it is exactly `0` or `1`, and otherwise the Go command's own choice for the target platform (§2.2.1). |
| `--tests=exclude` | Analyse the program without tests. The default. |
| `--tests=include` | Analyse the program with its tests (§10.2). |
| `--tests=only` | Analyse with tests, then report only what exists because tests are enabled (§10.2). |
| `--config=FILE` | Use this ownership configuration file (§4.6). A relative `FILE` starts at the analysis root, [not at the folder you are in](#where-a-relative---config-starts). |
| `--allow-download` | Let the Go command download modules and toolchains for this run. Without it, DepMag never touches the network (§9.2). |
| `--json` | Write one machine-readable document instead of the screen, on exit 0 only (§8.4). |

`who` also takes:

| Flag | What it does |
|---|---|
| `--module` | Read the subject as a module path. |
| `--package` | Read the subject as a package path. Give at most one of the two. |
| `--packages` | Add a line per package of the subject, naming the roots that own it (§6.4). |
| `--all-paths` | Show every path from each owner to the subject, not only one shortest (§6.4). |

`depmag COMMAND -h` prints the flags and exits 2.

**A flag that disagrees with your environment is refused.** If `--tags`
disagrees with a `-tags` in `GOFLAGS`, or vendor detection disagrees with a
`-mod` in `GOFLAGS`, DepMag exits 2 and names both. It does not pick one
(§2.2.1). The same holds for `--cgo` against a `CGO_ENABLED` of `0` or `1` in
the environment. A GOOS, GOARCH or CGO_ENABLED saved with `go env -w` is a
default that the flag overrides.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | The analysis completed, and standard output took the whole screen or document. Standard error is empty, or holds one warning about [`GOFLAGS` entries DepMag did not apply](#what-the-report-does-not-show-leftover-goflags-entries). |
| `2` | DepMag could not analyse, or the configuration is wrong; nothing is on standard output. Or standard output did not take the whole result, as on a full disk; the beginning of it can be there. The reason is on standard error. |

There is no failure code: DepMag gives no verdicts, so a large or worrying
result still exits 0 (§6.1).

**On exit 2, discard standard output**, with `--json` too. What is there is
not a result, even where it parses as JSON: a document that lost only its last
byte, the newline, still parses (§6.1, §8.4). Read the exit code before the
output, and when you save a report to a file, keep the file only on exit 0.
DepMag sees the errors of its writes: a failure the system reports only after
the last one, as some network file systems do, is not detected.

- When standard output is a pipe whose reader has gone, as in
  `depmag ... | head`, the run can be ended by SIGPIPE instead, and then it has
  no exit code; a shell shows 141 (§6.1).
- When standard error cannot be written, the exit code does not change (§6.1).
  See [A warning can be lost](#a-warning-can-be-lost).
- `v0.1.0` and `v0.2.0` exit 0 when a screen could not be written or was cut
  short; with `--json` they exit 2, as now. They end by SIGPIPE when what
  they write to standard error has no reader.

### Offline by default

Every Go command DepMag runs uses `GOPROXY=off`, `GONOPROXY=none`,
`GOSUMDB=off` and `GOTOOLCHAIN=local` (§9.2). The Go module cache must
already hold the target's dependencies, or the folder must be vendored. If
something is missing, DepMag exits 2, and the message should name it (§9.2). In a
target of several patterns it does not always do so: a pattern that matches
nothing can
[hide why another one could not load](#a-pattern-that-matches-nothing-can-hide-another-failure).
Run each pattern alone to see its own cause.

`--allow-download` restores your normal Go settings for that run. DepMag never
writes `go.mod` or `go.sum` (§9.3).

## `surface`

"Which direct dependencies own the most third-party package surface?" (§6.2)

```sh
depmag surface ./cmd/app
```

Run in `internal/collect/testdata/edgeremoval` (see
[Where the examples come from](#where-the-examples-come-from)), it prints:

```text
DepMag surface
  produced by DepMag v0.0.0-20261221105254-dfd94df88863, revision dfd94df888630610e254b6efcf8d2c3db34671be

Target
  ./cmd/app

Build context
  darwin/arm64, cgo=true, mode=vendor, tests=exclude
  tool tags: arm64.v8.0, goexperiment.greenteagc, goexperiment.jsonv2, goexperiment.randomizedheapbase64, goexperiment.regabiargs, goexperiment.regabiwrappers, goexperiment.sizespecializedmalloc
  GOFIPS140: off
  go 1.24, analysed with go1.27.1

Distinct third-party surface
  external packages:     3
  external modules:      3
    golang.org/x/*:      0
    other external:      3
  direct roots:          2
    golang.org/x/*:      0
    other external:      2

  stdlib packages loaded: 28   (not third-party surface)

Ownership attribution
  complete

DIRECT ROOT      REACH   LOST  SHARED   AFF  FULL
corp.example/b       3      1       2     1     1
corp.example/a       2      0       2     0     0

  REACH      external packages this root reaches, on routes that never pass
             back into first-party code your target reaches on its own
  LOST       packages lost if this target's direct-import edges to the root are cut
  SHARED     packages that remain reachable through other roots
  AFF        modules losing at least one package
  FULL       modules losing every reachable package

  Every row satisfies REACH = LOST + SHARED.
  Rows overlap across roots; do not sum REACH, SHARED or AFF down the columns.
  Only LOST sets are pairwise disjoint.
```

### The header, on every screen

| Line | Meaning |
|---|---|
| `DepMag surface` (or `impact — ROOT`, `who — SUBJECT`) | The command, and for `impact` and `who` the subject. |
| `produced by DepMag VERSION, revision COMMIT[, modified]` | The DepMag build that wrote this, from the build information the Go toolchain stamped into the binary (§7.6, §8.4). It is informational and not proof of the source. `(version not reported)` where the build recorded no version. |
| `Target` | The target's patterns, rewritten relative to the analysis root, so the same target reads the same from any folder (§9.4). A pattern outside the analysis root shows as a label, such as `module:corp.example/dep:p`, with its relative path below it as `at ./../...`. |
| `Build context`, first line | GOOS/GOARCH, `cgo`, the module mode (`readonly`, `vendor` or `mod`) and the test mode. These are inputs that change the graph (§2.2). |
| `tags: [...]` | The build tags in effect, when there are any. |
| `tool tags: ...` | The build tags the Go command sets itself, from the architecture level (`GOAMD64`, `GOARM` and the others) and from Go's experiments (`GOEXPERIMENT`), the toolchain's default ones included. Files are selected by them as by your own tags. `none` when there are none (§2.2.1). |
| `GOFIPS140: VALUE` | Which version of Go's own FIPS 140 cryptography the build uses, as the Go command reports the setting: `off`, for example, or `v1.0.0`. A frozen version can select other files (§2.2.1). |
| `workspace: ...` | The module paths of the `go.work` members, when a workspace is in use. |
| `modfile: PATH (DIGEST)`, `overlay: PATH (DIGEST)` | A `-modfile` or `-overlay` in effect, by relative path and the start of its content digest (§2.2.1). See [the overlay fingerprint](#what-an-overlay-fingerprint-shows). |
| `go 1.24, analysed with go1.27.1` | The `go` directive of the module (or workspace), any `toolchain` directive that differs, and the Go toolchain that ran the analysis. Compare the toolchain before comparing two results (§2.2.2). |

### The summary

| Line | Meaning |
|---|---|
| `external packages` | Distinct third-party packages the target reaches (§2.3). |
| `external modules` | Distinct third-party modules those packages belong to. |
| `golang.org/x/*`, `other external` | The module count split for reading: `golang.org/x` modules are external and counted, only grouped (§5.2). The two lines add up to the count above them. |
| `direct roots` | How many direct roots the target has, split the same way. |
| `stdlib packages loaded` | Standard-library packages in the load. They are never third-party surface (§5.1). |
| `Ownership attribution` | `complete` when every external package has at least one direct root that owns it; `INCOMPLETE` otherwise (§4.8, see below). |

### The table

One row per direct root, ordered by `LOST` (largest first), then `FULL`
(largest first), then root path (§6.2).

| Column | Counts | Meaning |
|---|---|---|
| `DIRECT ROOT` | — | The direct root module. |
| `REACH` | packages | External packages this root reaches from its entry edges, without passing back into your first-party closure (§3.4). |
| `LOST` | packages | Of those, the ones that become unreachable if your target's entry edges to this root are cut. |
| `SHARED` | packages | Of those, the ones that stay reachable, through other direct roots. `REACH = LOST + SHARED` on every row. |
| `AFF` | modules | Affected modules: modules that lose at least one package when this root is cut (§3.5). |
| `FULL` | modules | Fully removed modules: modules that lose every package the target reached (§3.5). |

```mermaid
flowchart TB
  subgraph R["REACH of corp.example/b = 3 packages"]
    subgraph L["LOST = 1"]
      pb["corp.example/b"]
    end
    subgraph S["SHARED = 2: still reachable through corp.example/a"]
      pa["corp.example/a"]
      pc["corp.example/c"]
    end
  end
```

Read the `edgeremoval` rows with the first picture:

- `corp.example/b` reaches `b`, `a` and `c` (REACH 3). Cut `app -> b` and
  only `b` goes (LOST 1). `a` and `c` stay, because `app -> a` still reaches
  them (SHARED 2). One module, `b`, loses a package and loses all of it, so
  AFF 1 and FULL 1.
- `corp.example/a` reaches `a` and `c` (REACH 2). Cut `app -> a` and both
  stay through `b` (LOST 0, SHARED 2). **LOST 0 does not mean "free"**: the
  surface is paid for by `b` today, and if `b` went, `a` would cost all of it
  (§7.1). That is why `LOST` is never shown without `REACH` and `SHARED`.

### Packages and modules, and what you may add up

`REACH`, `LOST` and `SHARED` count **packages**. `AFF` and `FULL` count
**modules**. A module can lose some packages and keep others, so it can be
affected without being fully removed (§3.5).

`LOST` sets never overlap between roots: a package is lost with at most one
root (§3.4). `REACH` and `SHARED` overlap. **`AFF` overlaps too**, because
`LOST` is disjoint by package and not by module: two roots can each lose a
different package of the same module, and that module then counts in both
roots' `AFF` (§7.2). So do not add up `REACH`, `SHARED` or `AFF` down the
columns. The `sharedmodule` fixture shows it:

```mermaid
flowchart LR
  app["your code"] --> a["corp.example/a"]
  app --> b["corp.example/b"]
  a --> p1["corp.example/y/p1"]
  b --> p2["corp.example/y/p2"]
  subgraph Y["module corp.example/y"]
    p1
    p2
  end
```

```text
DIRECT ROOT      REACH   LOST  SHARED   AFF  FULL
corp.example/a       2      2       0     2     1
corp.example/b       2      2       0     2     1
```

Cutting `a` loses `a` and `y/p1`; cutting `b` loses `b` and `y/p2`. The two
`LOST` sets share nothing. But module `corp.example/y` loses a package either
way, so it is in both rows' `AFF`: the column sums to 4, while the target has
only 3 external modules. `y` is in neither row's `FULL`, because each cut
leaves one of its packages.

### When attribution is incomplete

A module whose ownership is not established, a `local` module (see
[How ownership is decided](#how-ownership-is-decided)), can sit between your
code and external code. External code reached only through it has no direct
root, because no edge from your first-party closure leads to it (§4.8).
DepMag then says so on the same screen, instead of presenting the ranking as
complete.

A `local` module is the usual **origin** of a path that no direct root controls,
and there are two others (§4.8). Both need a standard-library package that reaches
external code, which none does in an unmodified Go toolchain; an `-overlay` in
`GOFLAGS` can make one:

- a **standard-library package** that a package of your first-party closure
  imports;
- a **matched package that belongs to no module**, such as `testing` in
  `depmag surface testing ./...`: the path starts there.

| Block | Meaning |
|---|---|
| `Ownership attribution` / `INCOMPLETE` | Some external package has no direct root owner. |
| `Unresolved local boundaries` | The `local` modules those paths leave your first-party closure through, with how each became `local`. |
| `Non-local origins of paths no direct root controls` | The origins of the other two kinds. Printed only where there is one. |
| `Ownerless external packages` | How many external packages no direct root owns. |
| `Resolve ownership in .depmag.json before relying on root-level rankings.` | What to do about it: classify the boundaries. Printed only where a `local` module is an origin. Where another origin is too, the screen adds that its paths may still have no direct root. |
| `Unclassified local modules: N (not counted above)` | Every `local` module, with its basis: `[go.work]` for a workspace member, `[replace -> ./dir]` for a replacement inside the analysis root, `[replace -> a directory outside the analysis root]` otherwise (§4.4). They are not in any count above. |
| `Totals cross-check not run, because:` | DepMag checks at run time that the per-root `LOST` sets add up as §3.4 says. It prints this line only when that check could not run, and says why. |
| `Direct roots` / `none. ...` | No direct root at all; the sentence says whether there is no external surface or no owner for it. |

When a root keeps packages that no other direct root owns, the `SHARED` column
splits in two (§4.8):

| Column | Meaning |
|---|---|
| `RETAINED` | Packages that stay reachable through another direct root. |
| `VIA-LOCAL` | Packages that stay reachable only across an unresolved `local` module, which no direct root controls. |
| `NO-ROOT` | The same column where, for some root, an origin is not a `local` module: packages that stay reachable through no direct root. A list after the table names the origins, root by root. |

Each row then satisfies `REACH = LOST + RETAINED + VIA-LOCAL` (or `+ NO-ROOT`),
and the sets of that column, like `LOST` sets, never overlap between roots (§7.2).
A list of origins on a screen shows every `local` module and the first ten of the
others, then `... and N more`; the `--json` document lists them all. From
`internal/collect/testdata/localboundary/app`:

```text
Unclassified local modules: 1     (not counted above)
  example.com/lb/tools  [go.work]

  Classify these in .depmag.json to include or exclude them.

Totals cross-check not run, because:
  these roots have surface that survives only across an unresolved local boundary:
    corp.example/e

DIRECT ROOT      REACH   LOST  RETAINED  VIA-LOCAL   AFF  FULL
corp.example/e       1      0         0          1     0     0
```

### Configuration, assertions and findings

When a configuration is in use, the screen ends with it (§4.6, §7.7):

| Line | Meaning |
|---|---|
| `ownership configuration selected: FILE` | The `.depmag.json` that was used. |
| `reached as:` | How it was found: `workspace` for the one beside `go.work`, `module:PATH` for one at the root of a module your target matched, `explicit` for one named with `--config`. A file found more than one way lists each. |
| `digest:` | The start of the file's content digest, so two results can be checked for the same configuration. |
| `declares:` | How many rules the file declares. |
| `Ownership assertions` | Each rule that applied, its class, and how many modules and packages it took out of the external surface. |
| `excluded in total` | The distinct total those rules took out. Rows can overlap, so use this, not their sum. |
| `Findings` | Rules that are not errors but deserve a look: a rule matching no module in this target, or a module claimed by more than one rule of the same class. A rule inert here may decide in another target. |

### `--tests=only` on `surface`

The roots and their sets are computed with tests, then cut down to the
packages that exist only because tests are enabled (§10.2). A root that adds
no test-only surface is listed last with zeroes: that is a result. The
standard-library count, the unclassified `local` modules and what each
assertion excluded are not cut down, and the screen says which figures are.

## `impact`

"What disappears if this target stops importing this direct root, and what
stays?" (§6.3)

```sh
depmag impact ./cmd/app corp.example/a
```

In `edgeremoval`:

```text
DepMag impact — corp.example/a
  produced by DepMag v0.0.0-20261221105254-dfd94df88863, revision dfd94df888630610e254b6efcf8d2c3db34671be

Target
  ./cmd/app

Build context
  darwin/arm64, cgo=true, mode=vendor, tests=exclude
  tool tags: arm64.v8.0, goexperiment.greenteagc, goexperiment.jsonv2, goexperiment.randomizedheapbase64, goexperiment.regabiargs, goexperiment.regabiwrappers, goexperiment.sizespecializedmalloc
  GOFIPS140: off
  go 1.24, analysed with go1.27.1

Ownership attribution
  complete

Direct import edges
  1 first-party -> corp.example/a package edge cut
    IMPORTING PACKAGE -> PACKAGE OF corp.example/a
    example.com/er/cmd/app -> corp.example/a

After removing those direct-import edges

  Reachable packages                    2
  Packages lost                         0
  Retained                              2
    through other roots                 2
    via unresolved local                0

  Affected modules                      0
    golang.org/x/*                      0
    other external                      0
  Modules fully removed                 0
    golang.org/x/*                      0
    other external                      0

  Reachable packages is this root's REACH:
    external packages this root reaches, on routes that never pass
    back into first-party code your target reaches on its own

  Root module still reachable
    yes — cutting these edges does not remove the module from the target

  Still reachable through
    corp.example/b

Modules in this root's REACH
  MODULE          BEFORE  AFTER  LOST  FULLY REMOVED
  corp.example/a       1      1     0  no
  corp.example/c       1      1     0  no

  BEFORE and AFTER count this TARGET's reachable external packages of the
  module, not this root's own reach: a module can keep packages that are
  reachable through another root.

Retained modules
  corp.example/a
    also reachable through:
      corp.example/b
  corp.example/c
    also reachable through:
      corp.example/b
```

| Block or line | Meaning |
|---|---|
| `Ownership attribution` | As on `surface`. Under `INCOMPLETE`, `LOST` is still exact: it depends only on this root's entry edges (§6.3). |
| `Direct import edges` | The entry edges that are cut: each import from your first-party closure into this root, importing package first. Up to ten are listed, then `... and N more`. |
| `Reachable packages` | This root's `REACH`. |
| `Packages lost` | Its `LOST`. |
| `Retained`, `through other roots`, `via unresolved local` | Its `SHARED`, always shown split (§6.3, §4.8). Where some root of the target keeps packages that no other root owns, the two lines read `through another direct root` and `via an unresolved local boundary`; or `through no direct root` for the second, where an origin is not a `local` module. This root's origins are then named below the split. |
| `Affected modules`, `Modules fully removed` | Its `AFF` and `FULL`, split into `golang.org/x/*` and `other external` (§5.2). |
| `Root module still reachable` | Whether the root's own module is still in the target after the cut. A root can survive its own removal (§3.3). |
| `Still reachable through` | The other direct roots that keep it, or a statement that only a path no direct root controls keeps it. |
| `Modules in this root's REACH` | One row per module in this root's `REACH`. `BEFORE` and `AFTER` count the **target's** reachable external packages of that module before and after the cut, `LOST` the difference, and `FULLY REMOVED` whether none is left. |
| `Retained modules` | Modules that keep packages after the cut, with the roots that keep them, or a statement that a path no direct root controls does. |

The cut here removes no package: everything `a` reaches is still reached
through `b`. Compare `depmag impact ./cmd/app corp.example/b` in the same
folder, where `Packages lost` is 1, `corp.example/b` is fully removed, and
`Root module still reachable` reads `no`.

**`impact` takes direct roots only.** Ask it about an indirect module and it
exits 2 and suggests the `who` command to run instead (§6.3). In
`edgeremoval`, `depmag impact ./cmd/app corp.example/c` prints on standard
error:

```text
depmag: corp.example/c is reachable but is not a direct root for ./cmd/app.
No package of the first-party code your target reaches on its own imports it
directly.

Use:
  depmag who --goos=darwin --goarch=arm64 --cgo=1 --tests=exclude --module ./cmd/app corp.example/c
  (Run from this directory, under the same build context and configuration: not all of either can be passed as a flag.)
```

Under `--tests=only`, `impact` cuts the edges in the test-aware graph and
reports only test-only packages and modules, and says that its
still-reachable facts are about the test-only surface (§10.2).

## `who`

"Which direct roots keep this indirect module or package reachable, and what
must stop for it to disappear?" (§6.4)

```sh
depmag who ./cmd/app corp.example/y
```

In `sharedmodule` (header omitted):

```text
Subject
  module corp.example/y

Reachable packages in this module
  2

Direct-root owners
  corp.example/a
    reaches 1 package in this module
    shortest path:
      corp.example/a
        -> corp.example/y/p1
  corp.example/b
    reaches 1 package in this module
    shortest path:
      corp.example/b
        -> corp.example/y/p2

  Per-owner counts overlap: the subject has 2 reachable packages in total.
  Do not add up the counts above.

Ownership
  shared by 2 direct roots

Removal condition
  No single root is sufficient. Under the current graph, all paths from these
  direct roots to corp.example/y must be eliminated before the module becomes
  unreachable from ./cmd/app.
```

| Block | Meaning |
|---|---|
| `Subject` | What was asked about, as a `module` or a `package`. |
| `Reachable packages in this module` (or `at this import path`) | The distinct number of the subject's packages the target reaches. |
| `Direct-root owners` | Each direct root whose `REACH` contains the subject, with how many of its packages it reaches, and one shortest path from the root to the subject. The per-owner counts overlap; the distinct total is the line above (§6.4). |
| `Per-package owners` | With `--packages`: each package of the subject and the roots that own it, or that it is ownerless. |
| `Ownership` | `sole owner: ROOT (ownership cardinality 1)` or `shared by N direct roots`. Where a path to the subject is controlled by no direct root it adds `INCOMPLETE` and the `local` module the path passes through, or, where an origin is of another kind, the list of the origins. |
| `Removal condition` | What must stop for the subject to become unreachable. The roots themselves need not go: their **paths** to the subject must, which an upgrade or a refactor can do (§6.4). |

The removal condition has these forms:

- **Sole owner.** Ask about `corp.example/y/p1` in the same folder: only `a`
  reaches it, and the condition reads "Under the current graph, every path
  from corp.example/a to this package must be eliminated before it becomes
  unreachable from the selected target." It says "every path" whether that root
  has one path or many. `--all-paths` lists them, and where it lists more than
  one the condition says "every listed path".
- **Shared.** As above: no single root is enough, all of their paths must go.
  DepMag does not search which subset of roots to drop; it lists the owners
  so you can see that yourself (§3.7).
- **Incomplete.** When a path passes through an unresolved `local` module,
  the condition says that eliminating the listed paths "is necessary but may
  not be sufficient", and names the module to classify (§4.8). The
  [`whoincomplete` example](EXAMPLES.md#when-removing-the-owners-is-not-enough)
  shows this screen. Where an origin is not a `local`
  module, the condition says "necessary but not sufficient": the paths through
  the origins must go as well.
- **No owner.** No direct root owns the subject, so cutting the roots' entry
  edges alone cannot remove it. A direct root can still reach such a subject, by
  passing back into your first-party closure.

**Paths.** By default each owner shows one shortest path. `--all-paths` lists
every path, with no cap; this can be slow on a large graph (§6.4, §12). In
`edgeremoval`, `depmag who --all-paths --module ./cmd/app corp.example/c`
shows:

```text
Direct-root owners
  corp.example/a
    reaches 1 package in this module
    every path:
      corp.example/a
        -> corp.example/c
  corp.example/b
    reaches 1 package in this module
    every path:
      corp.example/b
        -> corp.example/a
        -> corp.example/c
```

A path starts at a root and never passes back into your first-party closure.
A path may pass through another root, as `b`'s does through `a` (§6.4).

**How the subject is read** (§6.4):

1. If it is exactly a reachable package, it is a package question.
2. If it is exactly a reachable module, it is a module question.
3. If it is both and both readings are external, DepMag exits 2 and asks you
   to choose with `--package` or `--module`, printing both commands. In
   `edgeremoval`, `corp.example/c` is both a package and a module. If only one
   reading is external, DepMag exits 2 too, says so, and offers the command for
   that one. If neither is, it gives the short answer below.
4. If it is neither, DepMag exits 2.

A subject that is reachable but not external (your own code, a `local`
module, or a standard-library package) is a fair question with a short
answer, exit 0: DepMag says it is reachable, says what it is, and says that
`who` reports direct-root owners only for external subjects. Your own code and
`local` code are named by the class of their module, `first-party` or `local`; a
standard-library package is named as one that belongs to no module. The answer
shows no owners, no count and no removal condition, because zero would read as
"no root keeps it", which can be false.

## Machine-readable output: `--json`

With `--json`, a run that exits 0 writes one JSON document to standard output
and nothing else there. It can also write one
[warning about `GOFLAGS`](#what-the-report-does-not-show-leftover-goflags-entries)
to standard error, so read the two streams separately.
A run that exits 2 writes no document (§8.4); if standard output holds
anything then, [discard it](#exit-codes). The document has one envelope
and one payload, named after the command:

```mermaid
flowchart TB
  doc["document"] --> env["envelope (every command)"]
  doc --> pay["payload: surface, impact or who"]
  env --> sv["schema_version: 1"]
  env --> pr["producer: version, revision, modified"]
  env --> tg["target, target_locations"]
  env --> ec["effective_context: goos, goarch, cgo, tags,<br/>tool_tags, gofips140, module_mode, modfile,<br/>overlay, workspace, tests, toolchain,<br/>declared_go, declared_toolchain"]
  env --> cf["config, when one was selected"]
  env --> cl["classification, findings"]
  env --> mp["matched_packages, first_party_modules"]
  env --> mo["modules: class and how it was decided"]
  env --> oc["ownership_complete, unresolved_local_boundaries,<br/>ownerless_external_packages, ownerless_origins"]
  pay --> sp["surface: packages, external_modules,<br/>roots with their package sets"]
```

- `schema_version` is the shape of the document, not DepMag's version, and
  never says two results are comparable (§8.4).
- A result's identity is its `target`, `effective_context`,
  `matched_packages`, `first_party_modules` and configuration digest (§8.4).
  `producer` is not part of it.
- A field with no value is `null`, not left out, with a few exceptions
  that §8.4 lists: `config`, for one, is absent when no configuration was
  selected.
- Three lists name the origins of the paths no direct root controls (§4.8, §8.4),
  each as a `kind` (`local_module`, `matched_package` or `standard_package`) and a
  `path`: `ownerless_origins` for the ownerless packages, `retained_origins` in
  each root's row and in `impact` for what the root keeps through no other root,
  and `unowned_path_origins` in `who`. The field `retained_via_local` holds those
  kept packages whatever the origin is: its name alone is no sign of a `local`
  module.
- `--packages` does not change the `who` document: a package's owners are read
  from the package lists (§6.4).

Exact field rules are in §8.4. Under 0.x the JSON format may change between
releases, and each release's notes say how.

## How ownership is decided

Every module in the graph gets exactly one class (§2.3):

| Class | Meaning | Counted as third-party? |
|---|---|---|
| `first-party` | Your own code. | No. |
| `external` | A module resolved at a version. | Yes. |
| `local` | A module that resolves to a folder, whose ownership nobody has established. | No, and shown on its own line so you see it (§4.4). |

The default comes from facts about the analysis, in this order: the first
rule that applies wins (§4.3):

```mermaid
flowchart TD
  m["a module in the graph"] --> t{"owns a package your<br/>target matched?"}
  t -- yes --> fp["first-party<br/>(decided by: target)"]
  t -- no --> r{"replaced by a folder?"}
  r -- yes --> loc1["local<br/>(replace-local)"]
  r -- no --> v{"resolved at a version?"}
  v -- yes --> ext["external<br/>(version)"]
  v -- no --> loc2["local<br/>(workspace member)"]
  fp --> cfg{"a .depmag.json<br/>rule matches it?"}
  loc1 --> cfg
  ext --> cfg
  loc2 --> cfg
  cfg -- no --> keep["keep the default"]
  cfg -- yes --> asserted["apply the rule<br/>(decided by: assertion)"]
```

- **First-party is defined by your target**, not by Go's `Main` flag or by the
  workspace: the modules that own the packages your target matched (§4.3.1).
  A sibling workspace module your target does not match is `local`.
- **`replace` to a folder is `local`**, inside the analysis root or outside
  it. A fork of someone else's code often lives in your repository, so being
  nearby proves nothing (§4.2).
- **DepMag never guesses** ownership from a path prefix or a folder's
  location (§4.5). Only a rule you write moves a module.

### Writing `.depmag.json`

```json
{
  "ownership": {
    "first_party": ["example.com/company/*"],
    "external": ["github.com/vendor/lib"]
  }
}
```

- A pattern is an exact module path, or a prefix ending in `/*`.
  `example.com/company/*` matches `example.com/company` and
  `example.com/company/auth`, not `example.com/company-internal/auth`
  (§4.6).
- A rule may move a `local` module to either class, and a versioned module to
  `first_party` (your own code consumed through a private proxy). It may not
  make a module your target matched `external`: that is refused, exit 2.
- A module matched by rules of both classes is refused, exit 2. The same
  pattern written twice, or a malformed pattern, is refused when the file is
  read.
- The file must have exactly the shape shown above, in UTF-8, or it is refused
  when it is read, exit 2. The keys are `ownership`, `first_party` and
  `external`, spelled exactly so, each at most once: `External` is an unknown
  key. `null` is not accepted for an object, a list or a pattern. Before and
  after the object there may be only spaces, tabs and line breaks, so a byte
  order mark is refused too. An escape such as `\ud83d`, which is half of a
  surrogate pair, is accepted only in a whole pair: a high surrogate immediately
  followed by a low one in the same string, as in `\ud83d\ude00`. Any key may be
  left out, and a list may be empty.
- Every rule that takes code out of the external surface is shown, with how
  much it took out (§4.6).

**Where DepMag looks** (§4.6): `.depmag.json` at the workspace root when a
`go.work` is in use, and at the root of each module that owns a package your
target matched. If it finds more than one, it stops with a conflict, exit 2;
it does not merge them. `--config=FILE` names one explicitly; it must agree
with any file found. A file that cannot be read is an error, never "no
configuration".

#### Where a relative `--config` starts

A relative `FILE` starts at the **analysis root**, not at the folder you are in
(§4.6). The analysis root is the folder that holds the `go.work` in use or,
where none is in use, the main module's `go.mod`. So in a module at `/src/app`,
from the folder `/src/app/cmd/server`:

| You type | DepMag reads |
|---|---|
| `--config=c.json` | `/src/app/c.json` |
| `--config=cmd/server/c.json` | `/src/app/cmd/server/c.json` |
| `--config="$PWD/c.json"` | `/src/app/cmd/server/c.json` |

This differs from a target such as `./...`, which is read from the folder you
are in. If the analysis root is reached through a symbolic link, the path
starts at the folder the link leads to, so a leading `..` climbs from there.

If there is no such file, and you are in another folder where the same `FILE`
names one, a hint after the error tells you to give its absolute path. There is
no hint if DepMag would not load that file either: it does not have the shape
above, or it conflicts with a `.depmag.json` that DepMag found. Whether its
rules fit your target is checked only when you run it. If both files exist,
DepMag reads the one at the analysis root and says nothing about the other.

## Limitations

This section says, in plain words, what DepMag refuses, what its
report can leave out, and what its results do and do not show. What is still
open is listed in [Status](STATUS.md).

### What the report does not show: leftover `GOFLAGS` entries

DepMag reads `GOFLAGS` from your environment, a `GOENV` file and the
toolchain's `go.env`, and handles entries as follows (§2.2.1):

| Entries | What DepMag does |
|---|---|
| `-tags`, `-mod`, `-modfile`, `-overlay` | Uses and records them. Refuses one that disagrees with a DepMag flag or with the detected module mode. |
| A fixed list that changes no graph, such as `-trimpath`, `-v`, `-x` | Passes them on to the Go command. |
| `-pgo` | Overrides it: package loads always run with `-pgo=off` (ADR-0006). Warns, at any value. |
| The ten below | Refuses the run. |
| **Anything else**, such as `-test`, `-e`, `-coverprofile`, `-work`, `-toolexec` | **Drops it, and warns.** |

So a successful report can describe a different build from the one your
`GOFLAGS` would give the Go command. When a run that exits 0 dropped or
overrode an entry, it writes one line to standard error (§2.2.1), here for
`GOFLAGS="-e -test"` and wrapped to fit:

```text
depmag: warning: GOFLAGS sets -e, -test, which DepMag did not pass to the Go
commands that load packages; -test was ignored, and --tests chooses whether
tests are included
```

- It names each flag once and never its value. A name that is not made of
  ASCII letters, digits, `_` and `-`, starting with a letter or digit, is
  counted and not printed, as in `1 flag name withheld`; `go env GOFLAGS`
  shows it.
- It says what DepMag did not apply, not that your result is wrong: DepMag
  does not determine which of these entries change the graph.
- It is on standard error only. The screen and the `--json` document are the
  same as without the entry, so a saved report does not show it.
- A run that exits 2 does not write it. Neither does `v0.1.0`, which drops
  these entries without notice.
- `-changed` is one of these entries. `v0.1.0` and `v0.2.0` exit 2 on it
  instead, unless it is `-changed=false`, and say `not inside a Go module or
  workspace` even inside one.

If you rely on an entry outside the lists above, check whether it changes
your build before trusting the report ([D43](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d43--a-goflags-entry-that-changes-the-graph-and-that-22-does-not-name-is-dropped-without-record-ten-now-refused-the-rest-still-dropped)).

### What DepMag refuses, and why

Each of these ends the run with exit 2 and a message saying why.

- **Ten `GOFLAGS` entries:** `-race`, `-msan`, `-asan`, `-compiler`, `-cover`,
  `-coverpkg`, `-covermode`, `-buildmode`, `-ldflags`, `-linkshared`, with one
  dash or two, at any value, even `-race=false`. Each selects
  instrumentation, a compiler, a build mode or linker flags, which DepMag
  neither reproduces nor records (§2.2.1). Remove them for the DepMag run.
- **A malformed `GOFLAGS`:** an entry holding a quote, an entry that is not a
  flag, or a flag name holding white space, an invisible character, U+FFFD or
  a byte that is not UTF-8 (§2.2.1).
- **An overlay inside `vendor/`:** an `-overlay` entry at or below the
  analysis root's `vendor` folder, even one vendored source file. DepMag
  decides vendor mode from the folder on disk, while the Go command would read
  it through the overlay (§2.2.1).
- **An overlay affecting the active `-modfile`:** an overlay under which the
  Go command would read a replaced or deleted `-modfile`. DepMag records the
  file on disk, so the record would name a file the graph was not built from
  (§2.2.1).
- **An overlay that adds or deletes a `go.mod` or a `go.work`:** an `-overlay`
  entry that adds one where there is none, or deletes one. DepMag finds the
  module and the workspace without reading the overlay, so it could not follow
  such a change. Replacing the contents of an existing `go.mod` is supported.
  The check also refuses some harmless overlays, and it does not catch every
  case: see the
  [release notes](RELEASE-NOTES-v0.3.0.md#overlays-depmag-refuses)
  ([D46](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d46--an-overlay-can-add-or-delete-a-gomod-or-gowork-and-the-record-does-not-follow)).
- **An overlay in workspace mode:** an `-overlay` in `GOFLAGS` while a
  `go.work` is in use ([D53](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d53--in-workspace-mode-the-collection-writes-goworksum)).
- **The workspace checksum file:** in workspace mode the Go command can add a
  missing checksum to `go.work.sum` even in read-only mode. DepMag never
  modifies your repository, so a run that needs that write is refused with
  `workspace checksum update refused`, before the file is written, and
  `--allow-download` does not change that. This was measured on the three
  toolchains the CI matrix runs. The checksum file must be a regular file or
  absent; a symbolic link (to a shared checksum file, say), a folder or any
  other kind of entry there is refused too, including layouts the Go command
  alone analyses. A workspace analysis also needs the temporary directory the
  Go command itself uses, and can be refused where the checksum file cannot be
  inspected or changes while DepMag runs, even where the Go command alone would
  analyse it (§9.3, [D53](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d53--in-workspace-mode-the-collection-writes-goworksum)).
- **Some test layouts under `--tests=include` and `--tests=only`:** when a
  package's tests make the Go command generate a package path such as
  `p_test` or `p.test` that another package, from a folder or module of that
  name, also has. DepMag reports packages by path and cannot show one path in
  two modules, so it stops with "a layout DepMag's reporting cannot
  represent". Some of these layouts build and test fine with the Go command.
  `--tests=exclude` analyses them ([D61](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d61--a-layout-a-user-can-write-is-refused-as-internal-invariant-violated-not-a-user-error)).

### A pattern that matches nothing can hide another failure

In a target of several patterns, such as `./nosuch ./broken`, one pattern can
match nothing while another fails to load, for example because a module is
missing from the module cache. The run exits 2 with no report, but its message
can give only the pattern that matched nothing as the problem, and not explain
why the other one could not load. A `go: downloading` line can still name the
missing module. Run each pattern alone to see its own cause. The
[release notes](RELEASE-NOTES-v0.3.0.md#a-pattern-that-matches-nothing-can-hide-why-another-one-failed)
show both messages ([D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d62--beside-a-pattern-matching-nothing-a-pattern-whose-load-failed-otherwise-is-reported-as-matching-nothing)).

### What a run can still write

DepMag writes neither `go.mod` nor `go.sum` (§9.3). Two ways in which the Go
command would have written a module file during a run are refused, exit 2. One is
an inherited `-mod` that disagrees with the detected module mode, such as
`-mod=mod`: it is refused before any load ([D48](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d48--an-inherited--modmod-makes-the-collection-write-gomod-or-gosum)). The other is a write
to the workspace's checksum file (above). Other writes are on record, among
them the Go command's own writes to a Go cache placed inside the repository
([D54](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d54--a-go-cache-inside-the-repository-receives-the-collections-writes)), so no run is claimed to write nothing.

### What an overlay fingerprint shows

An `-overlay` is recorded by its relative path and the digest of its JSON
file (§2.2.1). **Equal digests show only that the two overlay files are
identical.** They do not show that two runs used the same overlay in effect:
the digest covers neither the folder each relative entry was resolved in nor
the content of the replacement files (§2.2.2). Two results with the same
overlay digest can describe different programs.

### Build tags are not instrumented builds

`--tags=race`, `--tags=msan` and `--tags=asan` select the source files that a
`//go:build race` (or `msan`, `asan`) line guards, so DepMag shows the
dependencies those files bring in. They do not add what an instrumented
build links: on go1.27.1, `go list -race` adds `runtime/race` to the
`twotargets` fixture's `./cmd/alpha`, and `--tags=race` does not. There is no
such route for `gccgo`: `-compiler` is refused and DepMag analyses the `gc`
build.

### An invalid byte in a `GOFLAGS` build tag

DepMag reads `GOFLAGS` through `go env -json`, which prints a byte that is not
valid UTF-8 as U+FFFD. A tag holding such a byte is recorded with U+FFFD in
its place.

### A warning can be lost

When standard error does not take the [`GOFLAGS` warning](#what-the-report-does-not-show-leftover-goflags-entries),
whole or in part, a run whose result was written in full still exits 0, and
nothing reports the loss. This is by design: the result is complete and
stands, and the warning is no part of it (§2.2.1, §6.1). If you need to know
whether an entry was not applied, keep standard error, and make sure that it
can be written.

### A report describes one build

A result describes one target under one build context: one GOOS, GOARCH and
architecture level, cgo setting, set of tags and of Go experiments, GOFIPS140
value, module mode, test mode and Go toolchain (§2.2).
Other platforms, tags or test modes can reach other packages. And DepMag
measures what the target **reaches**, not what `go.mod` will contain after a
change: module selection can keep a requirement whose packages are no longer
reached, or change versions (§3.6). **After removing a dependency, still
build and test the project** on every platform and configuration you ship.

### Comparing two results

DepMag compares no two results. Two results are comparable only when every
graph-affecting input matches: GOOS, GOARCH, CGO_ENABLED, tags, tool tags,
GOFIPS140, module mode, `-modfile` and `-overlay` identity, workspace, test mode
and the Go toolchain (§2.2, §2.2.2). A different toolchain is a warning rather
than a hard mismatch, and it is yours to apply: compare the `analysed with` line,
or `effective_context.toolchain`, first.

Under two toolchains, a difference in tool tags that begin `goexperiment.` is a
second warning, because Go's default experiments can change between releases.
Any other tool tag must match, and so must the value of GOFIPS140, whatever the
toolchains.

DepMag v0.3.0 and earlier record neither the tool tags nor GOFIPS140. A document
without `tool_tags` or `gofips140` does not report it, which is not the same as
`[]` or `off`: it is not comparable with a document that does. Two documents that
both leave it out are compared on the rest, and nothing then shows that it
matched.

### Windows under WSL

WSL had not been tested when v0.3.0 was prepared. Whether a repository under
the Windows drive mount (`/mnt/c`) is supported is an open question,
O9 in [Status](STATUS.md), so keep your repositories on WSL's own Linux
filesystem.

## Where the examples come from

Every example in this manual but the last two rows' and the sole owner's removal
condition was printed on 2026-12-21 by a DepMag binary built from commit
`dfd94df888630610e254b6efcf8d2c3db34671be` of this repository with
`go build -o depmag ./cmd/depmag`, on go1.27.1, darwin/arm64.
Each ran with `GOFLAGS` empty, `GOWORK` unset, and `GOMODCACHE` an empty
folder; the fixtures are vendored, so no download was needed.

They were run again on 2026-12-26 with a binary built from commit
`ec1654fdc51e220e7c9370d12f25086e4e8b7b05`, on the same toolchain and platform,
and printed the same words, apart from the `produced by` line. So did the
example of the `GOFLAGS` warning and the `go list` runs, below.

The sole owner's removal condition is newer than both commits: ADR-0017 gave it
its words. It was printed on 2026-12-29, run as above, by a binary built from the
change that implements that decision.

The `tool tags:` and `GOFIPS140:` lines of the two full screens are newer than all
of these: ADR-0018 added them. They were printed on 2027-01-01, run as above, by a
binary built from the change that implements that decision, and the rest of each
screen was the same but for its `produced by` line.

The `GOFLAGS` warning is newer than the first of these commits. It was printed
on 2026-12-22 by a binary built with the same command and toolchain from commit
`3ff30b1c14eca631caa0c62b37337e0e7ffbd4d3`, and ran with
`GOFLAGS="-e -test"`, `GOWORK` unset and `GOMODCACHE` an empty folder. The
last row is a `go list` run.

| Example | Working directory (from the repository root) | Command |
|---|---|---|
| `surface`, full screen | `internal/collect/testdata/edgeremoval` | `depmag surface ./cmd/app` |
| `AFF` overlap | `internal/collect/testdata/sharedmodule` | `depmag surface ./cmd/app` (table excerpt) |
| `VIA-LOCAL` split | `internal/collect/testdata/localboundary/app` | `depmag surface ./cmd/app` (excerpt) |
| `impact`, full screen | `internal/collect/testdata/edgeremoval` | `depmag impact ./cmd/app corp.example/a` |
| `impact` redirect | `internal/collect/testdata/edgeremoval` | `depmag impact ./cmd/app corp.example/c` (exit 2, standard error) |
| `who`, shared module | `internal/collect/testdata/sharedmodule` | `depmag who ./cmd/app corp.example/y` (header omitted) |
| `who`, sole owner | `internal/collect/testdata/sharedmodule` | `depmag who ./cmd/app corp.example/y/p1` |
| `who --all-paths` | `internal/collect/testdata/edgeremoval` | `depmag who --all-paths --module ./cmd/app corp.example/c` (excerpt) |
| `who`, ambiguous subject | `internal/collect/testdata/edgeremoval` | `depmag who ./cmd/app corp.example/c` (exit 2) |
| `GOFLAGS` warning | `internal/collect/testdata/testmodes` | `depmag surface ./app` (standard error only, wrapped) |
| `--tags=race` | `internal/collect/testdata/twotargets` | `go list -deps ./cmd/alpha`, with `-tags=race` and with `-race`, `GOWORK=off` |

Some lines follow the machine, the toolchain and the build: the first line
of each build context (`darwin/arm64, cgo=true`), the `tool tags:` line, which
follows the architecture and the toolchain, the `analysed with` line, the
`produced by` line, the `--goos`, `--goarch` and `--cgo` of each command
DepMag suggests, and counts of standard-library packages, which depend on
the platform. Run on another host, with another Go toolchain or from another
commit, those lines can differ.
