# Measured examples

Three longer answers from DepMag. The first two are of real projects, each with
the commit, the commands and the build it was measured with. The third is of a
test fixture in this repository, and a test checks its output. This document is
not normative. The
[user manual](USER-MANUAL.md) explains the columns and terms used here.

- [fzf: dropping a direct import](#fzf-dropping-a-direct-import)
- [gh: one target, measured](#gh-one-target-measured)
- [When removing the owners is not enough](#when-removing-the-owners-is-not-enough)

The fzf and `gh` figures were measured with the DepMag builds named beside them
and were not measured again for `v0.3.0`.

## fzf: dropping a direct import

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
[verification record](implementation/RELEASE-VERIFICATION-v0.1.0.md#follow-up-2026-12-22-go-install-on-linux)
has the details.

## gh: one target, measured

What `go.mod` lists, what a binary reaches, which dependency is responsible and
what dropping one would give back are different questions, and the difference is
large enough to invert a ranking: the same dependency can look small counted by
modules and large counted by packages. This target shows such a pair.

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
  stays reachable through `sigstore-go`. The surface of `grpc` is currently
  paid for by something else, and `LOST 0 / SHARED 111` shows that. It is a
  very different statement from *this is free*.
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
[its per-root file](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/pilot-data/4-cli--cmd-gh.tsv).
That record was collected with the build from `d57c2bb`, and `cmd/`,
`internal/` and `go.mod` do not differ between the two commits. The default path
is offline, so the Go module cache must already hold the target's dependencies
(§9.2). The pilot and its limits are described in
[Validation](VALIDATION.md#the-pilot).

## When removing the owners is not enough

For a third-party module or package, `who` names the direct roots that keep it
reachable and states a removal condition: what would have to stop for it to
disappear. Where some path to it is controlled by no direct root, that condition
is qualified. The example below shows such a case. It is this repository's test
fixture `internal/collect/testdata/whoincomplete`, not a real project. Run from
its `app` directory:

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
would leave the module reachable. The removal condition is qualified for that
reason: it says that eliminating the listed paths may not be sufficient, and
which module's ownership has to be settled to know the full condition.
`depmag surface ./cmd/app` on the same fixture reports ownership attribution
as complete, because every package there has at least one root owner. `who`
therefore checks every path to its subject rather than relying on that
target-wide figure.

`make check` runs the two commands whose output is marked in this file, on
their fixtures, and fails if either no longer prints what is quoted
(`TestReadmeQuotesRealOutput`, `cmd/depmag/readme_test.go`). The fzf and `gh`
figures cannot be checked that way, since each needs a clone of another
repository; their provenance is stated beside them instead.
