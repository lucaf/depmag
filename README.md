# DepMag

DepMag shows what third-party code one Go build target reaches, which of its
direct dependencies brings that code in, and what would go away if the target
stopped importing one of them directly.

`go.mod` lists the modules your repository requires. It does not tell you what
a particular binary actually reaches, which dependency is responsible for it,
or what you would get back by dropping one.

## A real answer first

[fzf](https://github.com/junegunn/fzf) imports `golang.org/x/sys` directly,
from three of its packages. What would it stop reaching if it dropped those
imports? An excerpt of what `depmag impact --cgo=0 . golang.org/x/sys` answers,
with lines left out between these:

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

In this build, no external package would go away: `go-isatty` and
`golang.org/x/term`, which fzf also imports directly, still reach the one
package of `golang.org/x/sys` that fzf reaches.

Measured on 2026-12-22 with DepMag `v0.1.0`, at one fzf commit, on go1.27.1,
linux/arm64. [Measured examples](docs/EXAMPLES.md#fzf-dropping-a-direct-import)
has the commit, the commands to repeat it, and what can change the answer.

## Install

DepMag needs a Go toolchain at version 1.26.3 or later (the `go` directive of
its `go.mod`) and a POSIX host: macOS, Linux, or Windows under WSL. It is
released as source, with no prebuilt binaries. Build it from a checkout of the
release tag:

```sh
git clone https://github.com/lucaf/depmag
cd depmag
git checkout v0.3.0
go build -o depmag ./cmd/depmag
```

Then put the `depmag` binary on your `PATH`.

- **What is verified.** On 2026-12-26 the build and the first-use example below
  were run with go1.27.1 on linux/arm64, in a container, and on darwin/arm64: on
  the release commit before the tag was published, and on the published tag after.
  Each build succeeded, and the example gave the output shown here. WSL was not
  verified. The
  [verification record](docs/implementation/RELEASE-VERIFICATION-v0.3.0.md) says
  what was run and what stays open.
- **WSL.** Whether a repository under the Windows drive mount (`/mnt/c`) is
  supported is an open question,
  O9 in [Status](docs/STATUS.md), so keep your repositories on WSL's own Linux
  filesystem.
- **`go install`** is not a supported route, and was not checked for `v0.3.0`.
  The [release notes](docs/RELEASE-NOTES-v0.3.0.md#install) say what was
  checked of it for `v0.2.0`.

## First use, offline

This needs no network and starts from an empty module cache. Run it in a new
folder outside the DepMag checkout, in a shell you can close afterwards, since
it changes `GOMODCACHE`, `GOFLAGS` and `GOWORK` there:

```sh
export GOMODCACHE="$(mktemp -d)"
unset GOFLAGS GOWORK
mkdir -p hello/dep hello/cmd/hello && cd hello
printf 'module example.com/hello\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n' > go.mod
printf 'module example.com/dep\n\ngo 1.24\n' > dep/go.mod
printf 'package dep\n\nfunc Hello() string { return "hello" }\n' > dep/dep.go
printf 'package main\n\nimport "example.com/dep"\n\nfunc main() { println(dep.Hello()) }\n' > cmd/hello/main.go
GOFLAGS=' ' GOWORK=off depmag surface ./cmd/hello
```

In both commands, `GOWORK=off` makes Go ignore a `go.work` in a parent folder,
if there is one, and `GOFLAGS=' '` makes it ignore flags saved with
`go env -w`. A saved `-mod=mod`, for example, would make both runs exit 2. The
single space is needed: where `GOFLAGS` is unset or empty, Go reads the saved
value. In your own project, use neither setting, unless you want the `go.work`
that Go finds, or your `GOFLAGS`, to be ignored.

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
GOFLAGS=' ' GOWORK=off depmag surface ./cmd/hello
```

Now it is a direct root of the target: a third-party module imported directly
by the first-party code that the target reaches on its own:

```
DIRECT ROOT       REACH   LOST  SHARED   AFF  FULL
example.com/dep       1      1       0     1     1
```

It reaches one third-party package, and that package would be lost if the target
stopped importing it directly. Both runs exit 0. The full screens also show the
producer and the build context. These excerpts were printed on 2026-12-26 by a
binary built from this repository on go1.27.1, darwin/arm64.

In your own project the Go module cache must already hold the target's
dependencies, or the project must be vendored: run `go mod download` first if
needed.

## The three commands

```
depmag surface TARGET                    rank direct dependencies by the surface
                                         they own
depmag impact  TARGET DIRECT_ROOT        what disappears, and what stays, if the
                                         target stops importing this dependency
depmag who     TARGET MODULE_OR_PACKAGE  which dependencies keep this third-party
                                         module or package reachable, and the
                                         condition, qualified where it has to be,
                                         for it to disappear
```

- **`TARGET` is a build target, not a repository:** one or more package
  patterns, such as `./cmd/server`. `./cmd/server` and `./cmd/migrate` have
  different answers.
- **The last argument of `impact` and `who` is the subject,** and every
  argument before it is a pattern:
  `depmag who ./cmd/app ./cmd/tool corp.example/y` asks about `corp.example/y`
  for a target of two patterns.
- **Flags go between the command and its arguments.** `--json` writes one
  machine-readable document instead of the screen.

How to read the answers:

- **`impact` cuts the target's own imports. It does not remove a module.**
  DepMag takes away the direct imports of the dependency, those made by the
  first-party code that the target reaches on its own, and recomputes what is
  still reachable. A package that the target can still reach some other way
  stays, and so can the module itself. A module that stays can still lose
  packages.
- **`REACH`, `LOST` and `SHARED` count packages,** and `REACH = LOST + SHARED`
  for every direct root. `LOST` would go away with those direct imports; `SHARED`
  would stay, because something else still reaches it. `LOST 0` does not mean
  that a dependency is free: something else is paying for it today.
- **`AFF` and `FULL` count modules:** those that would lose at least one
  package, and those that would lose every one.
- **`who` gives a removal condition only for a third-party module or package.**
  Where direct roots control every path to the subject, the condition says which
  of their paths would have to go for it to disappear. Where some path is
  controlled by no direct root, the condition is qualified: `who` says where such
  a path comes from, and that eliminating the paths of any owners it lists is
  not enough or may not be. Asked about anything else the target
  reaches (your own code, a module whose owner is not established, or a
  standard-library package), `who` says what the subject is, and gives no owners
  and no condition.

The [user manual](docs/USER-MANUAL.md) explains every flag, column and line,
and [Measured examples](docs/EXAMPLES.md) has longer answers: the GitHub CLI's
`gh`, where counting modules and counting packages rank two dependencies in
opposite orders, and a `who` answer that eliminating the listed owners' paths
may not settle.

## Before you rely on a result

- **It describes one build:** one target, under one platform and architecture
  level, cgo setting, set of build tags and Go experiments, GOFIPS140 value, test
  mode and Go toolchain. Another can reach other packages.
- **It does not predict `go.mod`.** DepMag measures what the target reaches,
  not which modules Go selects. After you remove an import, still build and
  test on every platform you ship.
- **Check your `GOFLAGS` first.** DepMag drops any entry it does not handle,
  `-e` for example, so a successful report can describe a different build from
  the one your `GOFLAGS` would give. The only sign is one warning on standard
  error; the report itself does not show it. Ten entries, `-race` and
  `-ldflags` among them, are refused.
- **A dependency that Go takes from a folder is not counted** until you classify
  it: one behind a `replace` to a folder, as in the example above, or another
  member of your `go.work`. DepMag lists it and never guesses its owner.
- **Read the exit code before the output.** `0` means that the analysis
  completed and standard output took the whole result. On `2`, discard whatever
  is on standard output.
- **Some valid setups are refused,** exit 2: among them any `-overlay` in
  `GOFLAGS` while a `go.work` is in use, a workspace analysis that would need to
  write the workspace's checksum file, and some test layouts under
  `--tests=include` and `--tests=only`.
- **If a target of several patterns fails, run each pattern alone.** A pattern
  that matches nothing can hide why another one could not load.

For more, see the
[known limitations](docs/RELEASE-NOTES-v0.3.0.md#known-limitations) in the
release notes, what DepMag refuses and why in the
[user manual](docs/USER-MANUAL.md#limitations), and what is still open in
[Status](docs/STATUS.md).

DepMag needs no account and no API key. By default it uses no network: every Go
command it runs has `GOPROXY=off` and `GOTOOLCHAIN=local`, unless you give
`--allow-download`. The only external process it invokes is the Go toolchain.

## Status

> **Status: 0.x.** `v0.3.0` is the third public release, after `v0.2.0` and
> `v0.1.0`. Interfaces may change before 1.0.0. See the
> [release notes](docs/RELEASE-NOTES-v0.3.0.md) for what changed, for known
> limitations and for the compatibility policy.

All three commands are implemented, as a screen and as a `--json` document.
What was measured on real repositories, and what those measurements do and do
not support, is in [Validation](docs/VALIDATION.md).

## What it is not

Not a vulnerability scanner, a binary-size analyzer, a dependency updater, a
license scanner, or a health-score service. Mature tools exist for each.
Integrations may consume their output; DepMag does not reimplement them.

It issues no scores and no verdicts. Whether a dependency is worth its surface
is a human decision.

## Documentation

- [User manual](docs/USER-MANUAL.md): each command, its flags, what every
  part of its output means, and DepMag's limitations, with examples.
- [Measured examples](docs/EXAMPLES.md): the longer analyses, with the commands
  and commits behind them.
- [Release notes for v0.3.0](docs/RELEASE-NOTES-v0.3.0.md). Those of
  [v0.2.0](docs/RELEASE-NOTES-v0.2.0.md) and
  [v0.1.0](docs/RELEASE-NOTES-v0.1.0.md) are kept.
- [Validation](docs/VALIDATION.md): the pilot and the corpus.
- [Status](docs/STATUS.md): what is open now, and the next step for each item.
- [Architecture](docs/ARCHITECTURE.md): how one analysis flows through the
  packages, how the output is structured, and how the repository is laid out
  and checked.
- [Specification](spec/depmag_spec.md). It is normative; the
  [decision records](docs/decisions/README.md) explain why.

## License

See `LICENSE`.
