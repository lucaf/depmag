# ADR-0012 — How a `...` pattern into an outside workspace member's vendor directory is labelled

**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text; amended on 2026-12-18 by ADR-0013
**Date:** 2026-11-28, repaired six times, on 2026-11-28 and 2026-11-29, after its semantic and fixture reviews

Amends §9.4 and the Accepted ADR-0011 on acceptance. This record proposes
the specification text and ADR-0011's changed lines. It applies none of
them; the owner's patch does, together with this record's status.

Every citation of the specification and of ADR-0011 in this record is
pinned to `112802f`, where both are as they are at this record's commit.
Citations of the code are pinned to `cbe6ac3`, the candidate tip this record
was drafted against. Citations of the Go command's source are of go1.27.1,
the toolchain every measurement below used (darwin/arm64).

## Decision question

§9.4 labels a filesystem-path pattern outside the analysis root by its
module: "`module:`, then the path of the module the Go command reports for
the packages the pattern matched, then `:`, then the pattern written as an
import path within that module" (within `spec/depmag_spec.md:2590` at
`112802f`). In workspace vendor mode a `...` pattern into the `vendor/`
directory of a workspace member outside the analysis root can start above
every module it matches, as `../olib/vendor/...` and
`../olib/vendor/example.com/...` do. Such a pattern has no "pattern written
as an import path within that module", so §9.4 gives it no label. How is it
labelled?

The owner ruled on 2026-11-28 to label it `vendor:` followed by the pattern
below that vendor directory. This record drafts that ruling for acceptance.

## Context

ADR-0011's implementation on `candidate/o8-code` labels every other outside
target. For these patterns its reviews found five blocking findings, still
open at `cbe6ac3`:

1. **ACQUISITION.** A re-check was told that `../olib/vendor/...` still
   exits 2. That had not been measured, and it is false.
2. **CORRECTNESS (C1).** The code reads a vendored import path from below the
   *last* `vendor` element (`internal/collect/target.go:360–363` at
   `cbe6ac3`), so a nested `vendor` directory of a vendored module is
   mislabelled.
3. **CORRECTNESS (C2).** The same folder typed from inside the member with
   `GOWORK` set exits 2.
4. **AMBIGUITY and CORRECTNESS (F2/A1).** A pattern that starts above the
   vendored module exits 2 even with one module, and §9.4 defines no label
   for it. The premise "The Go command matches a directory pattern within
   one module" (within `spec/depmag_spec.md:2590` at `112802f`) is false in
   workspace vendor mode.
5. **CORRECTNESS (fixture).** Run 25 does not tell the rule apart from wrong
   repairs.

### How the Go command reads a member's vendor directory

The Go command turns a directory into an import path in
`modload/load.go`. For a directory below a main module's root, it removes
the root and then a leading `vendor/`, and the rest is the import path:
`if pkg, found := strings.CutPrefix(suffix, "vendor/"); found {`
(go1.27.1 `src/cmd/go/internal/modload/load.go:610`). A directory that is
itself a main module's root is read first, as that module's path
(`:591–599`): in **aaa**, `../olib/vendor/example.com/dep` is
`example.com/aaa` in both `go.work` orders (measured). It does so only in
vendor mode, and only for a package listed in `vendor/modules.txt`
(`:611–619`). The loop runs over `ld.MainModules`, the workspace members in
workspace mode (`:606`). The comparison is byte for byte, so it is
case-sensitive: a directory spelled `VENDOR` is not stripped, even on a file
system that folds case.

So only the directory spelled `vendor` directly below a member's module root
is read this way. A `vendor` directory deeper inside a module is a folder of
that module. Vendoring removes each module's `go.mod`: "As of Go 1.17, we
strip go.mod and go.sum files from dependency modules."
(go1.27.1 `src/cmd/go/internal/modcmd/vendor.go:440`). So the vendor tree no
longer marks where one module ends and another begins. One pattern can then
match packages of several modules nested under one another's paths.

### Measurements of 2026-11-28

The **vx** rows, and the **aaa** and **avd** rows that type more than one
pattern or a `--config` file, below were measured on 2026-11-29.

Each case was run from the directory named, with `GOWORK` unset unless
stated, and with GOPROXY=off, GONOPROXY=none, GOSUMDB=off,
GOTOOLCHAIN=local and an empty GOFLAGS. Three commands were run for each
pattern, each with its output redirected to a file and its exit status read
unpiped:

- `go list -e -f '{{.ImportPath}} mod={{with .Module}}{{.Path}}{{end}} dir={{.Dir}} err={{with .Error}}{{.Err}}{{end}}' PATTERN`;
- `go list PATTERN`;
- `depmag surface --json PATTERN`, with the binary built from `cbe6ac3`. No
  Go file differs between `cbe6ac3` and this record's commits.

This record's first draft gave the Go command's exit statuses from a
pipeline, so they were `sed`'s, and it named a template it had not run. Both
reviews of that draft found this. Every status below was re-read unpiped.
`go list -e` exits 0 on every row. `go list` exits 0 on every row except the
ones marked *exit 1*.

Every layout has the same skeleton, except where noted. The workspace root
`ws/` is the analysis root:

- `ws/go.work` uses `./app` and `../olib`, and replaces each vendored module
  with a directory beside `ws`;
- `ws/app` is module `example.com/app` and imports the vendored packages;
- `olib/` is module `example.com/olib`;
- `go work vendor` was run in `ws/`. Then the package files of the
  workspace's `vendor/` tree were copied into `olib/vendor/`, all of them
  unless the layout says otherwise.

The layouts:

- **one**:
  - module `example.com/dep` has packages `p` and `q/vendor/example.com/z`,
    and `app` imports both;
  - `olib` also has a package of its own in `x/vendor/y`.
  - `go build ./app` exits 1, "use of vendored package not allowed", on the
    import of `example.com/dep/q/vendor/example.com/z`, while
    `go work vendor` exits 0. The layout is meant this way: the nested
    `vendor` directory must be vendored for its cases. Nothing in it needs to
    build.
- **two**: module `example.com/dep` has package `t`. Module
  `example.com/dep/sub` has package `s`. `app` imports both. The parent's
  package `t` sorts after the nested module's `sub/s`, so module order and
  package order differ.
- **subonly**: as **two**, but `app` imports only `example.com/dep/sub/s`, so
  only that module's packages are vendored.
- **split**: module `example.com/dep` has packages `p` and `sub/t`, with no
  `go.mod` in `sub`. Module `example.com/dep/sub`, replaced with
  `../subsrc`, has packages `s` and `u`. `app` imports all four. The parent's
  `sub/t` sorts between the nested module's `sub/s` and `sub/u`.
- **splitonly**: as **split** without `u`, with `app` importing only
  `example.com/dep/sub/s`.
- **deep**: modules `example.com/a`, `example.com/a/b` and
  `example.com/a/b/c`. `a` owns package `b/x` (no `go.mod` in its `b`),
  `a/b` owns `y` and `a/b/c` owns `z`. `app` imports all three.
- **deep2**: as **deep**, with a second outside member `../olib2` whose
  `vendor/` holds only `example.com/a/b/c/z`.
- **vend**: module `example.com/dep` with package `p`, and the member at
  `../vendor/olib`, under a folder named `vendor`.
- **onek**: as **vend**, with the member at `../olib`, but `go.work` uses it
  as `../lnk`, a symbolic link to `olib`.
- **one2**: as **vend**, with two outside members, `../olib` and `../olib2`,
  each holding the whole vendor tree.
- **vlink**: as **vend**, with the member at `../olib`, whose `vendor` is a
  symbolic link to `../vstore`, a directory outside the member holding the
  vendor tree.
- **inside**: as **vend**, with the member at `../olib`, and the vendor tree
  copied into `ws/app/vendor/` as well, inside the analysis root.
- **vendored**: as **vend**, with the member at `../olib`, which also has a
  package of its own in `vendored/y`.
- **deps**: as **vend**, with the member at `../olib`, where
  `example.com/dep/p` imports `example.com/aaa/a`, a module also vendored,
  whose path sorts before `example.com/dep`.
- **folder**: as **vend**, with the member at `../olib`, and a folder
  `ws/app/vendor:example.com` holding a package, made after vendoring:
  `go work vendor` exits 1 with `invalid char ':'` while it is present.
- **imp**: as **subonly**, where `example.com/dep/sub/s` imports
  `example.com/dep/t`, so `t` is loaded as a dependency without being
  matched.
- **aaa**: as **vend**, with the member at `../olib`, and a third workspace
  member `example.com/aaa`, whose root is `olib/vendor/example.com/dep`,
  holding a `go.mod` and a Go file. Its path sorts before `example.com/dep`.
  Each layout below with an inner member, except **nest**, was built and measured in two `go.work` orders:
  *o1*, `./app`, `../olib`, then the inner member; and *o2*, the inner member
  first, then `./app` and `../olib`.
- **zzz**: as **aaa**, with that member named `example.com/zzz`, whose path
  sorts after `example.com/dep`.
- **pfx**: as **aaa**, with that member named `example.com`.
- **de**: as **aaa**, with that member named `example.com/de`.
- **vroot**: as **aaa**, with the inner member `example.com/vroot` rooted at
  `olib/vendor` itself.
- **beside**: as **aaa**, with a second vendored module `example.com/other`,
  package `q`, beside `example.com/dep` in the vendor tree.
- **avd**: as **aaa**, with the vendor tree copied into `aaa`'s own `vendor/`
  as well, `olib/vendor/example.com/dep/vendor/`.
- **gomod**: as **aaa**, but `olib/vendor/example.com/dep/go.mod` is not a
  workspace member: `go.work` uses only `./app` and `../olib`.
- **gomodx**: as **gomod**, with **beside**'s `example.com/other` too.
- **sib**: as **aaa**, with a fourth member `../olib2` holding its own copy of
  the vendor tree and no other member's root; in o1 `../olib2` is used before
  the inner member, in o2 after it.
- **nestv**: as **vend** with the member at `../olib`, the vendor tree in
  `olib/vendor`, and a second member `../olib/sub` (module
  `example.com/olibsub`, no vendor directory) inside `olib`; in o1
  `../olib/sub` is used after `../olib`, in o2 first.
- **novend**: as **aaa**, without `go work vendor`, so there is no
  `ws/vendor` and the build is not in vendor mode; `olib/vendor/example.com/dep`
  holds the inner member's files and a package `p`.
- **insd4**: as **aaa**, with the inner member at
  `ws/app/vendor/example.com/dep`, inside the analysis root, and the vendor
  tree copied into `ws/app/vendor`.
- **vx**: as **vend** with the member at `../olib` and the vendor tree in
  `olib/vendor`, and a second member `example.com/vx` rooted at
  `olib/vendorx`, beside the vendor directory; in o1 `../olib/vendorx` is
  used last, in o2 first.
- **nest**: as **vend**, with members `../olib` and `../olib/sub` (module
  `example.com/olibsub`), in that order in `go.work`, and the vendor tree in
  `olib/sub/vendor`.
- **empty**: as **folder**, with the folder `ws/app/vendor:example.com`
  holding no Go file.

| Layout | Directory, pattern | Go lists | DepMag at `cbe6ac3` |
|---|---|---|---|
| one | `ws`, `../olib/vendor/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:...` |
| one | `ws`, `../olib/vendor/example.com/...` | `example.com/dep/p` | exit 2, "a matched package's import path is not within its module" |
| one | `ws`, `../olib/vendor/example.com/d...` | `example.com/dep/p` | exit 2, the same |
| one | `ws`, `../olib/vendor/example.com/dep...` | `example.com/dep/p` | exit 2, the same |
| one | `ws`, `../olib/vendor/.../p` | `example.com/dep/p` | exit 0, `module:example.com/dep:.../p` |
| one | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:...` |
| one | `ws`, `../olib/vendor/example.com/dep/p/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:p/...` |
| one | `ws`, `../olib/vendor/example.com/dep/q/vendor/...` | `example.com/dep/q/vendor/example.com/z`, module `example.com/dep` | exit 0, `module:example.com/dep:...` |
| one | `ws`, `../olib/x/vendor/...` | `example.com/olib/x/vendor/y`, module `example.com/olib`, its directory in `olib` | exit 0, `module:example.com/olib:x/vendor/...` |
| one | `ws`, `../olib/VENDOR/example.com/dep/...`, on this case-folding volume | `example.com/olib/VENDOR/example.com/dep/p`, module `example.com/olib`, its directory in `olib/VENDOR` | exit 0, `module:example.com/olib:VENDOR/example.com/dep/...` |
| two | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/dep/sub/s` (module `example.com/dep/sub`), then `example.com/dep/t` (module `example.com/dep`) | exit 0, `module:example.com/dep:...` |
| two | `ws`, `../olib/vendor/...` | the same two | exit 0, `module:example.com/dep:...` |
| subonly | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/dep/sub/s` | exit 2, "not within its module" |
| subonly | `ws`, `../olib/vendor/...` | `example.com/dep/sub/s` | exit 0, `module:example.com/dep/sub:...` |
| split | `ws`, `../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` (module `example.com/dep/sub`), `example.com/dep/sub/t` (module `example.com/dep`), `example.com/dep/sub/u` (module `example.com/dep/sub`) | exit 0, `module:example.com/dep:sub/...` |
| splitonly | `ws`, `../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` | exit 0, `module:example.com/dep/sub:...` |
| deep | `ws`, `../olib/vendor/example.com/a/b/...` | `example.com/a/b/c/z` (module `example.com/a/b/c`), `example.com/a/b/x` (module `example.com/a`), `example.com/a/b/y` (module `example.com/a/b`) | exit 0, `module:example.com/a:b/...` |
| deep2 | `ws`, `../olib2/vendor/example.com/a/b/...` alone | `example.com/a/b/c/z` | exit 2, "not within its module" |
| deep2 | `ws`, `../olib/vendor/example.com/a/b/...` and `../olib2/vendor/example.com/a/b/...` | the three of **deep** | exit 2, "target pattern 2 … not within its module" |
| one | `olib/vendor/example.com`, `./dep/...`, `GOWORK=<abs>/ws/go.work` | `example.com/dep/p` | exit 2, "a matched package's directory is not below the pattern's" |
| one | `olib/vendor`, `./example.com/dep/...`, the same `GOWORK` | `example.com/dep/p` | exit 2, the same |
| one | `olib/vendor`, `./...`, the same `GOWORK` | `example.com/dep/p` | exit 2, the same |
| one | `olib`, `./vendor/example.com/dep/...`, the same `GOWORK` | `example.com/dep/p` | exit 0, `module:example.com/dep:...`, `./../olib/vendor/example.com/dep/...`; the document is byte-identical to the one from `ws` (`cmp`, exit 0) |
| subonly | `olib/vendor/example.com`, `./dep/...`, the same `GOWORK` | `example.com/dep/sub/s` | exit 2, "not below the pattern's" |
| one | `olib/vendor/example.com/dep/q`, `./vendor/...`, the same `GOWORK` | `example.com/dep/q/vendor/example.com/z` | exit 0, `module:example.com/dep:...`; byte-identical to the one from `ws` for `.../dep/q/vendor/...` (`cmp`, exit 0) |
| one | `olib/vendor/example.com/dep`, `./q/vendor/...`, the same `GOWORK` | the same | exit 0, the same; byte-identical (`cmp`, exit 0) |
| vend | `ws`, `../vendor/olib/vendor/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:...` |
| vend | `ws`, `../vendor/olib/vendor/example.com/dep/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:...` |
| onek | `ws`, `../lnk/vendor/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:...`, `./../lnk/vendor/...` |
| onek | `ws`, `../olib/vendor/...` | *exit 1*, "directory prefix ../olib/vendor does not contain modules listed in go.work or their selected dependencies" | exit 2, Go's message |
| one2 | `ws`, `../olib/vendor/...` and `../olib2/vendor/...` | `example.com/dep/p` | exit 0, one label `module:example.com/dep:...` with both relative paths in `target_locations`, `matched_packages` `["example.com/dep/p"]` |
| one2 | `ws`, `../olib/vendor/example.com/dep/...` and `../olib2/vendor/example.com/dep/...` | `example.com/dep/p` | exit 0, one label `module:example.com/dep:...` with both relative paths |
| vlink | `ws`, `../olib/vendor/...` | `example.com/dep/p`, its directory in `ws/vendor` | exit 0, `module:example.com/dep:...`, `./../olib/vendor/...` |
| inside | `ws`, `./app/vendor/...`, and `ws/app`, `./vendor/...` | `example.com/dep/p` each | exit 0 each, `target` `["./app/vendor/..."]`, `target_locations` `[]` |
| vendored | `ws`, `../olib/vendored/...` | `example.com/olib/vendored/y`, module `example.com/olib` | exit 0, `module:example.com/olib:vendored/...` |
| deps | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:...`, `matched_packages` `["example.com/dep/p"]` |
| deps | `ws`, `../olib/vendor/example.com/dep/p` | `example.com/dep/p` | exit 0, `module:example.com/dep:p` |
| one | `ws`, `vendor:example.com/...` | no package, warning `matched no packages` | exit 2, "target matches no package" |
| one | `ws`, `vendor:...` | no package, the same warning | exit 2, "target is an unanchored wildcard" (§2.1's stage 1) |
| one | `ws`, `module:example.com/dep:...` | no package, the same warning | exit 2, "target matches no package" |
| one | `ws`, `module:example.com/dep:p/...` | no package, the same warning | exit 2, the same |
| one | `ws`, `vendor:example.com/dep/p` | *exit 1*, `invalid char ':'` | exit 2, Go's message |
| folder | `ws`, `./app/vendor:example.com`, and `ws/app`, `./vendor:example.com` | *exit 1* each, `invalid char ':'` | exit 2 each, Go's message, nothing on standard output |
| folder | `ws`, `./app/vendor:example.com/...`, and `ws/app`, `./vendor:example.com/...` | *exit 1* each, `invalid char ':'` | exit 2 each, Go's message, nothing on standard output |
| imp | `ws`, `../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s`, matched; with `-deps`, also `example.com/dep/t` (module `example.com/dep`) with an empty `Match` | exit 0, `module:example.com/dep/sub:...`, `matched_packages` `["example.com/dep/sub/s"]` |
| aaa o1 | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/aaa` (module `example.com/aaa`, its directory `olib/vendor/example.com/dep`), `example.com/dep/p` (module `example.com/dep`) | exit 0, `module:example.com/aaa:...` |
| aaa o2 | the same | `example.com/aaa`, `example.com/aaa/p` (module `example.com/aaa`, its directory `olib/vendor/example.com/dep/p`) | exit 0, `module:example.com/aaa:...` |
| aaa o1 | `ws`, `../olib/vendor/example.com/dep/p/...` | `example.com/dep/p` | exit 0, `module:example.com/dep:p/...` |
| aaa o2 | the same | `example.com/aaa/p` | exit 0, `module:example.com/aaa:p/...` |
| aaa o1, o2 | `ws`, `../olib/vendor/...` and `../olib/vendor/example.com/...` | no package, warning `matched no packages` | exit 2 each, "target matches no package" |
| aaa o1, o2 | `ws`, `../olib/vendor/example.com/dep` | `example.com/aaa` | exit 0, `module:example.com/aaa:.` |
| aaa o1 / o2 | `ws`, `../olib/vendor/example.com/dep/p` | `example.com/dep/p` / `example.com/aaa/p` | exit 0, `module:example.com/dep:p` / `module:example.com/aaa:p` |
| zzz o1 | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/zzz` (module `example.com/zzz`, its directory `olib/vendor/example.com/dep`), `example.com/dep/p` | exit 0, `module:example.com/dep:...` |
| zzz o2 | the same | `example.com/zzz`, `example.com/zzz/p` | exit 0, `module:example.com/zzz:...` |
| zzz o1 / o2 | `ws`, `../olib/vendor/example.com/dep/p/...` | `example.com/dep/p` / `example.com/zzz/p` | exit 0, `module:example.com/dep:p/...` / `module:example.com/zzz:p/...` |
| pfx o1 / o2 | `ws`, `../olib/vendor/example.com/dep/...` | `example.com`, then `example.com/dep/p` / `example.com/p`, all but `example.com/dep/p` in module `example.com` | exit 0, `module:example.com:...` each |
| de o1 / o2 | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/de`, then `example.com/dep/p` / `example.com/de/p` | exit 0, `module:example.com/de:...` each |
| vroot o1 / o2 | `ws`, `../olib/vendor/...` | `example.com/vroot` (its directory `olib/vendor`), then `example.com/dep/p` / `example.com/vroot/example.com/dep/p` | exit 0, `module:example.com/dep:...` / `module:example.com/vroot:...` |
| vroot o1 / o2 | `ws`, `../olib/vendor/example.com/dep/...` | `example.com/dep/p` / `example.com/vroot/example.com/dep/p` | exit 0, `module:example.com/dep:...` / `module:example.com/vroot:example.com/dep/...` |
| beside o1, o2 | `ws`, `../olib/vendor/example.com/other/...` | `example.com/other/q`, its directory in `ws/vendor` | exit 0, `module:example.com/other:...` |
| avd o1 | `ws`, `../olib/vendor/example.com/dep/vendor/...`, `../olib/vendor/example.com/dep/vendor/example.com/dep/...` and the one directory `../olib/vendor/example.com/dep/vendor/example.com/dep/p` | *exit 1* each, "is not a package listed in vendor/modules.txt" | exit 2 each, Go's message |
| avd o2 | the same three | `example.com/dep/p` each, its directory in `ws/vendor` | exit 0, `module:example.com/dep:...`, `module:example.com/dep:...` and `module:example.com/dep:p` |
| gomod | `ws`, `../olib/vendor/...` | no package, warning `matched no packages` | exit 2, "target matches no package" |
| gomod | `ws`, `../olib/vendor/example.com/dep/...` | *exit 1*, "directory prefix … does not contain modules listed in go.work or their selected dependencies" | exit 2, Go's message |
| gomod | `ws`, `../olib/vendor/example.com/dep/p` | `example.com/dep/p` | exit 0, `module:example.com/dep:p` |
| gomodx | `ws`, `../olib/vendor/example.com/other/...` | `example.com/other/q` | exit 0, `module:example.com/other:...` |
| gomodx | `ws`, `../olib/vendor/example.com/dep/p/...` | *exit 1*, "directory prefix … does not contain modules listed in go.work …" | exit 2, Go's message |
| gomodx | `ws`, `../olib/vendor/...` | `example.com/other/q` only; the walk does not enter the directory holding the `go.mod` | exit 0, `module:example.com/other:...` |
| gomodx | `ws`, `../olib/vendor/example.com/...` | `example.com/other/q` | exit 2, "internal invariant violated … not within its module" |
| beside o1, o2 | `ws`, `../olib/vendor/example.com/...` | `example.com/other/q` | exit 2 each, "internal invariant violated … not within its module" |
| sib o1, o2 | `ws`, `../olib2/vendor/...`, then `../olib2/vendor/example.com/dep/...` | `example.com/dep/p` each | exit 0 each, `module:example.com/dep:...` each |
| nestv o1, o2 | `ws`, `../olib/vendor/...`, then `../olib/vendor/example.com/dep/...` | `example.com/dep/p` each | exit 0 each, `module:example.com/dep:...` each |
| aaa o1, o2 | `ws`, `../olib/...` | `example.com/olib` only | exit 0, `module:example.com/olib:...` |
| insd4 o1 / o2 | `ws`, `./app/vendor/example.com/dep/...` | `example.com/aaa` and `example.com/dep/p` / `example.com/aaa` and `example.com/aaa/p` | exit 0, `target` `["./app/vendor/example.com/dep/..."]`, `target_locations` `[]` |
| novend o1 | `ws`, `../olib/vendor/example.com/dep/...` and `../olib/vendor/example.com/dep/p/...` | *exit 1* each, "without -mod=vendor, directory … has no package path" | exit 2 each, Go's message |
| novend o2 | the same two | `example.com/aaa` and `example.com/aaa/p` / `example.com/aaa/p`, module `example.com/aaa` | exit 0, `module_mode` `readonly`, `module:example.com/aaa:...` / `module:example.com/aaa:p/...` |
| pfx o1, o2 | `ws`, `../olib/vendor/example.com/dep` | `example.com` | exit 0, `module:example.com:.` |
| pfx o1 / o2 | `ws`, `../olib/vendor/example.com/dep/p` | `example.com/dep/p` / `example.com/p` | exit 0, `module:example.com/dep:p` / `module:example.com:p` |
| vx o1, o2 | `ws`, `../olib/vendor/...`, then `../olib/vendor/example.com/dep/...` | `example.com/dep/p` each | exit 0 each, `module:example.com/dep:...` each |
| aaa o1, o2 | `ws`, `../olib/vendor/example.com/dep/... ../olib/vendor/...` in one invocation, in either argument order | `../olib/vendor/example.com/dep/...`'s packages; warning `matched no packages` for `../olib/vendor/...` | exit 2, "target matches no package: ../olib/vendor/..." |
| aaa o1, o2 | `ws`, `--config nosuch.json ../olib/vendor/example.com/dep/...`, the file absent | — | exit 2, "--config nosuch.json: no such file" |
| aaa o1, o2 | `ws`, `--config nosuch.json ../olib/vendor/...`, the file absent | no package | exit 2, "target matches no package: ../olib/vendor/..." |
| aaa o1, o2 | `ws`, `../olib/vendor/example.com/dep/... ../olib/...` in one invocation, in either argument order | `../olib/vendor/example.com/dep/...`'s packages and `example.com/olib` | exit 0, `module:example.com/aaa:...` and `module:example.com/olib:...` |
| aaa o1, o2 | `ws`, `../olib/vendor/example.com/dep/... ../olib/vendor/example.com/dep/p/...` in one invocation | the packages of both | exit 0, `module:example.com/aaa:...` and `module:example.com/dep:p/...` in o1, `module:example.com/aaa:p/...` in o2 |
| aaa o1, o2 | `ws`, `../olib/vendor/example.com/dep/... ./app/broken`, where `ws/app/broken` imports a package no module provides | the packages of both; `go list` *exit 1*, "cannot find module providing package" | exit 2, the Go command's failure |
| aaa o1, o2 | `ws`, `../olib/vendor/... ./nosuch` | no package; `go list` *exit 1*, "directory not found" for `./nosuch` | exit 2, "target matches no package: ../olib/vendor/... ./nosuch" alone |
| avd o1 | `ws`, `../olib/vendor/example.com/dep/... ../olib/vendor/... ../olib/vendor/example.com/dep/vendor/...`, then with the first and last swapped | the first pattern's packages; `matched no packages` for the second; *exit 1*, "is not a package listed in vendor/modules.txt", for the third | exit 2, "target matches no package: ../olib/vendor/...", then the Go command's failure, once |
| avd o1 | `ws`, `../olib/vendor/... ../olib/vendor/example.com/dep/vendor/...` in one invocation, in either argument order | *exit 1*, warning `matched no packages` for the first, "is not a package listed in vendor/modules.txt" for the second | exit 2, "target matches no package: ../olib/vendor/...", then the Go command's failure, once |
| nest | `ws`, `../olib/sub/vendor/...`, then `../olib/sub/vendor/example.com/dep/...` | `example.com/dep/p` each | exit 0 each, `module:example.com/dep:...` |
| empty | `ws`, `./app/vendor:example.com/...`, and `ws/app`, `./vendor:example.com/...` | no package, warning `matched no packages` | exit 2 each, "target matches no package", nothing on standard output |

The folder rows without `...` were first measured on layout one, with the
folder made last, after every other case had run on it. The rows of
**folder** are its own layout.

Outside D4's layouts (**aaa**, **zzz**, **pfx**, **de**, **vroot**, **beside**
and **avd**), of the patterns the Go command lists in the rows above, DepMag
at `cbe6ac3` refuses nine distinct
spellings or spelling pairs (eleven rows), **gomodx**'s
`../olib/vendor/example.com/...` among them. It mislabels sixteen rows that
exit 0: `../olib/vendor/...` in **one**, **two** and **subonly**, `.../p`, the
nested `q/vendor` from each of its three directories, **vend**'s
`../vendor/olib/vendor/...`, **onek**'s `../lnk/vendor/...`, **one2**'s
`vendor/...` pair, **vlink**'s `../olib/vendor/...`, **nest**'s
`../olib/sub/vendor/...`, and the `vendor/...` pattern of **gomodx**, **sib**,
**nestv** and **vx**. For each `...` pattern of D4's layouts measured here,
typed alone and without `--config`, that the Go command lists, it prints a
label, except **beside**'s `../olib/vendor/example.com/...`, where it fails
with an internal invariant error. That is DEFECTS.md
D1, reopened by this record's first commit.

## Decision

**D1. The `vendor:` label.** Take a `...` pattern whose rendering lies
outside the analysis root, into the directory spelled `vendor` directly
below the module root of a workspace member, in vendor mode. Call the module
meant the one whose path sorts first among the modules of the packages that
pattern matched. Where the pattern starts above that module's root, it is
labelled `vendor:`, followed by the pattern below that vendor directory, with
its wildcard kept: `vendor:...`, `vendor:example.com/...`,
`vendor:example.com/d...`.

**D2. Otherwise `module:`.** Where the pattern starts at or below that
module's root, it keeps §9.4's `module:` label:
`module:example.com/dep:...`, `module:example.com/dep:p/...`, and, for a
nested vendor directory, `module:example.com/dep:q/vendor/...`. Its folder
part is read the same way as the start: the pattern's path below the vendor
directory, with the module meant's path and the `/` after it removed, then
the rest of the pattern.

The pattern's start is its path below the vendor directory, up to the
element before its first element containing `...`, read lexically by whole
elements. It is empty for `vendor/...` and `vendor/.../p`, and
`example.com` for `vendor/example.com/dep...`. "At or below" compares whole
elements: the start equals the module path, or begins with the module path
and `/`. Anything else is above.

The start and the folder part are read lexically from the pattern's path
below the vendor directory. The import path the Go command reports for the
starting directory is not used. Outside D1's scope, S1 leaves §9.4's
`module:` rule as it is.

**D4. Refused: a vendor directory holding another member's root.** A `...`
pattern in D1's scope is refused, exit 2 with no result, when any vendor
directory it lies in holds, at or below it, the vendor directory itself
included, the root of another workspace member. Every such pattern is
refused, in any `go.work` order, including one that never reaches that
member's directory, such as `../olib/vendor/example.com/other/...` in
**beside**. Only a workspace member's root counts: a `go.mod` in the vendor
directory that is not a workspace member does not trigger the refusal, so
**gomodx**'s `../olib/vendor/example.com/other/...` is
`module:example.com/other:...`.

The reason: D1 and D2 read a `...` pattern by its path below the vendor
directory, and in such a vendor directory that path need not name the
packages the pattern matches as the Go command names them. In **aaa**,
`../olib/vendor/example.com/dep/p/...` matches `example.com/dep/p` in order
o1 and `example.com/aaa/p` in order o2 (measured in both). A pattern naming
one directory is not refused. It keeps ADR-0011's rule, the import path the
Go command gives the package it matched, and reads no path below the vendor
directory, so the reason does not reach it. In **aaa**,
`../olib/vendor/example.com/dep` is `module:example.com/aaa:.` in both
orders, and `../olib/vendor/example.com/dep/p` is `module:example.com/dep:p`
in o1 and `module:example.com/aaa:p` in o2, as the Go command reports it.

D4 runs once the zero-match check has passed for every pattern, and before
configuration discovery (§9.1.1, S6). D4 adds no diagnostic to an invocation
an earlier step refuses, and those steps report as they already do. Under
the owner's reporting rule of 2026-11-08, written in DEFECTS.md D62
(`docs/implementation/DEFECTS.md:4238–4246` at `c54d460`), a pattern matching nothing
typed beside one whose own load failed without establishing anything gives
the zero-match line and then the Go command's failure, and where every
failed pattern is established as matching nothing the zero-match line comes
alone. **avd** in o1, with `../olib/vendor/...` and
`../olib/vendor/example.com/dep/vendor/...` typed together in either
argument order, exits 2 with "target matches no package: ../olib/vendor/..."
and then the Go command's failure, and so does that pair typed with
`../olib/vendor/example.com/dep/...`; **aaa**'s `../olib/vendor/... ./nosuch`
exits 2 with "target matches no package: ../olib/vendor/... ./nosuch" alone
(each measured). A `...` pattern in D1's scope that the Go command refuses
exits with the Go command's error, as **avd**'s do in o1, and so does an
invocation whose every pattern matched packages but whose load the Go
command refuses, as **aaa**'s `../olib/vendor/example.com/dep/...` typed with
a package whose import no module provides does (measured in both orders). A pattern that matches no package exits with
"target matches no package", as **aaa**'s `../olib/vendor/...` does, alone,
typed with `../olib/vendor/example.com/dep/...` in either argument order, or
with a `--config` file that does not exist (measured in both `go.work`
orders). D4's own diagnostic is for an invocation whose every pattern has
passed the zero-match check (§9.1.1). It names every refused pattern of the
invocation and says why each is refused, and never says that a refused
pattern matches no package, which would be false for a pattern that matched
packages (§2.1's precedent). It comes before a
configuration's: **aaa**'s
`../olib/vendor/example.com/dep/...` with a missing `--config` file is
refused by D4.

D4's refusal is for that layout, not for lying outside the analysis root.
It replaces the labels the earlier draft gave **aaa** and **zzz**.

**D3. The label follows what is matched, pattern by pattern.** Each pattern
is labelled from the packages that pattern matched, which is the Go
command's `Match` for it, not the union over every pattern typed. Worked
by D1 and D2 on the layouts measured above (M is the module meant):

- **two**: `../olib/vendor/example.com/dep/...` matches packages of
  `example.com/dep` and `example.com/dep/sub`. M is `example.com/dep`, the
  start is at its root, so it is `module:example.com/dep:...`.
- **subonly**: the same pattern matches only `example.com/dep/sub`'s
  packages. M is `example.com/dep/sub`, the start `example.com/dep` is above
  its root, so it is `vendor:example.com/dep/...`.
- **two** and **subonly**: `../olib/vendor/...` has an empty start, above M's
  root in both, so it is `vendor:...` in both.
- **split**: `../olib/vendor/example.com/dep/sub/...` matches packages of
  `example.com/dep` and `example.com/dep/sub`. M is `example.com/dep`, the
  start `example.com/dep/sub` is below its root, so it is
  `module:example.com/dep:sub/...`.
- **splitonly**: the same pattern matches only `example.com/dep/sub`'s
  packages. M is `example.com/dep/sub`, the start is at its root, so it is
  `module:example.com/dep/sub:...`.
- **imp**: the same pattern matches only `example.com/dep/sub/s`.
  `example.com/dep/t` is loaded as its dependency and not matched, so M is
  `example.com/dep/sub` and the label `module:example.com/dep/sub:...`.
- **deep**: `../olib/vendor/example.com/a/b/...` matches packages of
  `example.com/a`, `example.com/a/b` and `example.com/a/b/c`. M is
  `example.com/a`, the start `example.com/a/b` is below its root, so it is
  `module:example.com/a:b/...`.
- **deep2**: typed together with that pattern, `../olib2/vendor/example.com/a/b/...`
  matches only `example.com/a/b/c/z`. M is `example.com/a/b/c`, the start
  `example.com/a/b` is above its root, so it is `vendor:example.com/a/b/...`.
  The invocation records both labels.
- **one2**: two members whose trees hold the same packages give one label.
  `../olib/vendor/example.com/dep/...` and
  `../olib2/vendor/example.com/dep/...` both have M `example.com/dep` and
  are both `module:example.com/dep:...`.
- **aaa** and **zzz**: refused (D4).

So, for one pattern that stays in D1's scope, the label can change only
when the module meant changes, that is, when the modules of the packages it
matched change.

Where the label of a pattern typed alone changes, either it matches
different packages, or the same packages belong to different modules. The first changes
`matched_packages`, and the second changes `first_party_modules`, which
lists the matched packages' modules. Both are part of identity: "A result's
identity is its `target`, `effective_context`, `matched_packages`,"
(`spec/depmag_spec.md:2218` at `112802f`), with `first_party_modules` on
the next line. That the second always reaches `first_party_modules` is an
inference from the matched packages being first-party by target. For one
pattern, then, the label splits no identity that the rest of it does not
already split. Across patterns typed together it can: `matched_packages` is
the union over the patterns, so two invocations whose unions are equal can
record different labels. The semantic review of the first draft measured
such a pair, and the same holds for every label of §9.4.

### Settled under the decision

- **Which vendor directory counts.** Only the directory spelled `vendor`,
  byte for byte, directly below a workspace member's module root, the
  directory below which `load.go:610` strips `vendor/`. The test is on whole
  elements: the member's root, then the element `vendor`.
  - A `vendor` directory inside a module is a folder of that module. This
    answers finding 2: `../olib/vendor/example.com/dep/q/vendor/...` is
    `module:example.com/dep:q/vendor/...`, and the member's own
    `../olib/x/vendor/...` is `module:example.com/olib:x/vendor/...`.
  - A folder directly below the member's root whose name only begins with
    `vendor` is a folder of the member: `../olib/vendored/...` is
    `module:example.com/olib:vendored/...`.
  - A `vendor` element above the member's root is part of the member's path,
    not its vendor directory: `../vendor/olib/vendor/...` is `vendor:...`,
    read below the member's vendor directory.
  - A member whose root lies inside another member is a member of its own:
    in **nest**, `../olib/sub/vendor/...` is in `example.com/olibsub`'s vendor
    directory, so it is `vendor:...`, though `olib`'s root contains it too.
  - A directory spelled otherwise is not it, though a case-folding file
    system opens the same directory. On such a volume
    `../olib/VENDOR/example.com/dep/...` makes the Go command load the
    member's own copy of the files as the member's packages,
    `example.com/olib/VENDOR/example.com/dep/p` in module `example.com/olib`
    (measured above). §9.4's `module:` rule then gives it
    `module:example.com/olib:VENDOR/example.com/dep/...`, which is what
    `cbe6ac3` prints. On a case-sensitive file system the directory
    `olib/VENDOR` does not exist. That was not measured here. As a proxy, the
    second semantic review measured a directory that does not exist,
    `../olib/NOPE/example.com/dep/...`: `go list` exits 1 and DepMag exits 2
    with no label (relayed).
- **Where to look for it.** In the full directory the pattern names: §9.4's
  canonical form, "that form, a relative one taken with the directory it was
  typed in" (within `spec/depmag_spec.md:2590` at `112802f`), read as
  spelled, not through symbolic links. It is not looked for among the
  elements the pattern was typed with, whether or not they hold a `vendor`
  element.
  - `./dep/...` typed in `../olib/vendor/example.com` holds no `vendor`
    element, yet the directory it names lies in `olib`'s vendor directory. It
    is labelled as `../olib/vendor/example.com/dep/...` typed from the
    analysis root is, and its rendering is the same. This answers finding 3.
  - `./vendor/...` typed in `../olib/vendor/example.com/dep/q` holds a
    `vendor` element, but not the member's. It is the nested directory,
    `module:example.com/dep:q/vendor/...`.
  - "As spelled" agrees with the Go command, which compares the directory
    with the module root lexically: `str.HasFilePathPrefix(absDir, modRoot)`
    (go1.27.1 `src/cmd/go/internal/modload/load.go:608`). Its module root is
    spelled as `go.work` spells it: in **onek**, `go list -m` reports
    `example.com/olib` at `lnk` (relayed from the first fixture re-check),
    and the member is matched only through that spelling. `../lnk/vendor/...` is
    `vendor:...` with relative path `./../lnk/vendor/...`, and
    `../olib/vendor/...` is refused by the Go command.
  - A vendor directory that is itself a symbolic link to a directory outside
    the member (**vlink**) is still the member's vendor directory as spelled:
    `../olib/vendor/...` is `vendor:...` with relative path
    `./../olib/vendor/...`. Resolved through the link, it would lie outside
    the member.
- **A vendor directory inside the analysis root.** Its rendering lies
  inside, so it records the rendering and takes no label, as every inside
  target does: in **inside**, `./app/vendor/...` from `ws` and `./vendor/...`
  from `ws/app` record `./app/vendor/...`, with `target_locations` `[]`. D1
  applies only to a rendering outside the analysis root.
- **What each label is read from.**
  - A `module:` label's folder part is read from import paths, as ADR-0011's
    *The folder part* has it: "It is read from import paths, not
    directories" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:500`
    at `112802f`). The exception is a `...` pattern in D1's scope: its
    folder part is read from the pattern's path below the vendor directory,
    lexically (D2).
  - A `vendor:` label's text is the pattern below the vendor directory, read
    lexically.
  - Both are relative to the member's vendor directory, so they are the same
    in every checkout and name no folder of this machine.
  - ADR-0011:500 is a general statement, so it is amended (A1, below), as
    are the other ADR-0011 sentences that name only two label forms (A5 to
    A7).
- **The false premise.** "The Go command matches a directory pattern within
  one module" holds outside vendor mode, through the Go command's walk
  (ADR-0011, *The owning module*). In vendor mode it is false: the **two**,
  **split** and **deep** layouts above match packages of two and three
  modules. The specification text below limits the sentence to outside
  vendor mode and states the vendor case. ADR-0011's "No pattern whose
  packages belong to more than one module was found … That fallback is an
  inference with no measured case."
  (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:512–516` at
  `112802f`) is now false, and is amended (A2). The fallback it described,
  the module whose path sorts first, becomes the module meant in D1 and D2.
  It is the first by module path among the pattern's own packages:
  - not by package (in **two** the first package listed belongs to the
    module that sorts second, and in **split** the last does);
  - not over every package loaded: in **imp**, `example.com/dep/t` is loaded
    as a dependency of the matched package and is not matched, so its module
    is not counted; in **deps**, likewise, `example.com/aaa`.
- **The grammar.**
  - A `vendor:` label contains `:`, so it keeps "A label contains `:`, which
    no import path the toolchain accepts contains, so no typed pattern
    records one." (within `spec/depmag_spec.md:2590` at `112802f`).
  - The text after `vendor:` is the pattern's path below the vendor
    directory, its canonical form read lexically.
  - It follows the `std:` precedent, "is labelled `std:` followed by that
    import path" (within `spec/depmag_spec.md:2590` at `112802f`): a prefix
    and `:`, then a path, with no module named.
  - Measured above, a pattern typed as a label is refused by the route its
    `...` decides, not its prefix:
    - a spelling without `...` (`vendor:example.com/dep/p`, and ADR-0011's
      `module:example.com/rdep:x`) is refused by the Go command,
      `invalid char ':'`;
    - one with `...` (`vendor:example.com/...`, `module:example.com/dep:...`,
      `module:example.com/dep:p/...`) matches no package, and DepMag exits 2;
    - one whose first element holds the `...` (`vendor:...`) is refused at
      §2.1's "A target is anchored" (`spec/depmag_spec.md:70` at `112802f`).
  - A folder inside the analysis root named like a label exits 2 with
    nothing on standard output. Holding a package, it is refused by the Go
    command, typed with or without `...`: `./app/vendor:example.com` and
    `./app/vendor:example.com/...` each give `invalid char ':'`. Holding none
    and typed with `...`, it matches no package, and DepMag refuses it
    (**empty**).
  - So no typed pattern and no inside folder records a `vendor:` entry.
    `vendor:` sorts after `module:` and `std:` in byte order, which needs no
    new rule.
- **The shared form.** ADR-0011 says of a `module:` label and §4.6's locator:
  "The form is shared on purpose: both name a place inside a module without
  naming a folder on this machine."
  (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:565–566` at
  `112802f`). That holds for `module:` labels. A `vendor:` label does not
  name a place inside a module; it names a pattern below a vendor
  directory, whose path there, read lexically, does not lie at or below the
  module meant's path. So the sentence is amended (A3).
- **Two members' vendor directories.** Each pattern is labelled from its own
  matches (D3). The same pattern below two outside members' vendor
  directories gives one label, with its two relative paths in
  `target_locations`, where the two trees hold the same packages (**one2**,
  measured for both `vendor/...` and `vendor/example.com/dep/...`). Where
  the trees differ it can give two (**deep2**). The labels of **one2**'s
  `vendor/...` pair and of **deep2** are the rule's, worked by hand; the
  code at `cbe6ac3` prints `module:example.com/dep:...` for the first and
  exits 2 on the second.
- **Unchanged.** A pattern naming one directory keeps the import path the
  Go command gives its package (**deps**, `module:example.com/dep:p`).
  Patterns outside vendor mode are unchanged.

## Alternatives considered

### A — Label by module only, the sorting-first module's folder part

This alternative writes the sorting-first module's `module:` label with the
folder part `...` for every pattern that starts above it. `cbe6ac3` does
this for `../olib/vendor/...`:

- In **one** it labels `vendor/...` and `vendor/example.com/dep/...` alike,
  `module:example.com/dep:...`, though one pattern names the whole vendor
  directory and the other one module's folder.
- In **subonly** it labels `vendor/...` `module:example.com/dep/sub:...`. That
  is a folder the pattern does not start in.
- It gives `vendor/example.com/...` no folder part at all, which is why
  `cbe6ac3` refuses it.

Rejected by the owner's ruling.

### B — Refuse a pattern that starts above the module

This alternative refuses such a pattern with exit 2. The Go command accepts
it. Refusing it contradicts "No pattern is refused for lying outside the
analysis root." (within `spec/depmag_spec.md:2590` at `112802f`). Lying
outside the analysis root is the only reason it would be refused. Rejected.

### C — Read the label from the typed elements

This alternative looks for a `vendor` element in the pattern as typed. It is
the cause of finding 3 (`./dep/...` holds no `vendor` element) and of
finding 2 (the last `vendor` element is not the one the Go command reads).
Taking the first `vendor` element instead fails `../vendor/olib/vendor/...`
and `../olib/x/vendor/...`. Taking the typed elements only when they hold
`vendor` fails `./vendor/...` typed in a vendored module's `q`. Rejected.

## Consequences

### Positive

- Every pattern the Go command accepts into an outside member's vendor
  directory, in vendor mode, and that matches a package gives, typed alone
  and with a valid configuration, either a result with a defined
  label or, in D4's layouts, D4's refusal, the same in
  every checkout and from every working directory that names the same
  directory as spelled.
- Findings 1 to 5 each get a stated expected value (*Required fixtures*).

### Negative / tradeoffs

- A third label form. The screen, the document and any reader of `target`
  must accept `vendor:` beside `module:` and `std:`.
- The label depends on what the pattern matched (D3). Adding or removing a
  vendored package can move `vendor/example.com/dep/...` between
  `module:example.com/dep:...` and `vendor:example.com/dep/...`. Identity
  already changes then, through `matched_packages` or `first_party_modules`.

### Compatibility / migration

- Schema version 1 is unchanged: `target` was already a list of strings.
- Only `candidate/o8-code` produced a result for these patterns, and no
  released version did. Where it recorded a `module:` label for a pattern
  whose path below the vendor directory, read lexically, does not lie at or
  below the module meant's path, the rule records
  `vendor:` and its pattern instead. Examples are `module:example.com/dep:...`,
  `module:example.com/dep/sub:...` and `module:example.com/dep:.../p`. A
  pattern D4 refuses records no result, whether `candidate/o8-code` labelled
  it or failed on it.

## Specification impact

The proposed text is the block below.

- **S1** replaces §9.4's target paragraph, line 2590, one line for one.
- **S2** rewrites the third cell of the §11 row at line 2883. Its first cell
  does not change, so its registry key stands.
- **S3** and **S5** add two §11 rows after line 2883, and S3 removes the
  blank lines at 2931 and 2942, each between a closing code fence of §11.2 or
  §11.3 and the paragraph after it. That renders the same, as ADR-0011's N11
  did for 2892, 2902 and 2917. So no line from 2943 on moves.
- **S4** replaces §2.1's line 118, one line for one.
- **S6** replaces §9.1.1's line 2456, and **S7** and **S8** the third cells
  of the §11 rows at 2881 and 2882, one line for one.

Searched at this record's commit with `grep -rnoE` over every Markdown and Go
file: no record cites a specification line from 2884 to 2942, nor line 118,
nor lines 2453 to 2461. The citations
of line 2590 quote "Paths are read as spelled, not through symbolic links",
"An absolute pattern never reaches `target`." and "they share". S1 keeps all
three unchanged.

Nothing else in the specification is left inaccurate:

- §2.1's line 54, "a label rather than a pattern", holds for a `vendor:`
  label, and S4 states D4's refusal at line 118;
- §8.4's identity sentence (line 2218) names `target`;
- §16 principle 27 is about paths, and a `vendor:` label holds none.

## Proposed normative text

The block below is the proposal's only normative text for the
specification. It is extracted and hashed with:

```sh
sed -n '/^<!-- BEGIN ADR-0012 PROPOSED TEXT -->$/,/^<!-- END ADR-0012 PROPOSED TEXT -->$/p' \
  docs/decisions/ADR-0012-vendor-labels.md | shasum -a 256
```

<!-- BEGIN ADR-0012 PROPOSED TEXT -->

**S1. §9.4, the rendering of `target`, line 2590.** The proposed line keeps
the current one byte for byte, except for five changes:

- a clause added at the end of the `...` pattern's sentence, "except where
  the vendor rule below labels it instead";
- the sentence replaced, by two;
- five sentences added after "no version is part of a label.";
- one sentence added after the `std:` sentence;
- a clause added to "No pattern is refused for lying outside the analysis
  root", "; the refusal above is for the layout it names".

*Current*, the sentence replaced: "The Go command matches a directory pattern within one module; were the packages to belong to more than one, the label names the module whose path sorts first."

*Proposed*: "The same normalization covers `target` (§8.4). A pattern that is not a filesystem path passes through unchanged. A filesystem-path pattern, relative or absolute, is re-based to the analysis root from its canonical form, the form the toolchain reports for it in `Match` (§2.1): that form, a relative one taken with the directory it was typed in, is rendered as `./` followed by its path relative to the analysis root, cleaned as the toolchain cleans a `./`-prefixed pattern, so the analysis root itself is `.` (§11). Paths are read as spelled, not through symbolic links: patterns the toolchain resolves alike render alike wherever they were typed, provided the analysis root and the pattern are spelled through the same resolution of whatever path they share. An absolute pattern never reaches `target`. A rendering whose first element after `./` is not `..` lies inside the analysis root and is the `target` entry: `../sibling/...` typed from a workspace member is inside it and records `./sibling/...`. A rendering whose first element after `./` is `..` lies outside the analysis root. Its `target` entry is a label, because `target` is part of result identity (§8.4) and two checkouts at different locations must remain comparable (§2.2): `module:`, then the path of the module the Go command reports for the packages the pattern matched, then `:`, then the pattern written as an import path within that module with the module path and the `/` after it removed, which is `.` for the module's own directory, as in `module:corp.example/dep:p`, `module:corp.example/dep:.`, `module:corp.example/dep:...` and `module:corp.example/dep:p/...`. A pattern naming one directory is written as the import path the Go command gives the package it matched; a `...` pattern, as the import path of the directory before its first element containing `...`, followed by the rest of the pattern, except where the vendor rule below labels it instead. So spellings the Go command resolves to one package give one label, through symbolic links or not, while a link inside a module that gives the package a second import path gives it a second label, as it gives `matched_packages` a second entry; and a package loaded from `vendor/` is labelled as its import path names it. Outside vendor mode the Go command matches a directory pattern within one module. In vendor mode a pattern into a vendor directory can match packages of more than one module, since vendoring strips each module's `go.mod`; the module meant is then the one whose path sorts first among the modules of the packages that pattern matched, and the other packages are in `matched_packages`. The module path is the one the build uses, a replaced module's and not its replacement's, as written; no version is part of a label. A `...` pattern whose rendering lies outside the analysis root, into the directory spelled `vendor`, byte for byte, directly below the module root of a workspace member, in vendor mode, is labelled by where it starts against the module meant: where its path below that vendor directory, up to the element before its first element containing `...`, read lexically by whole elements and not as the import path the Go command reports for that directory, is that module's path or begins with it and `/`, the label is `module:`, that module's path, `:`, and the pattern's path below the vendor directory with that module's path and the `/` after it removed, as in `module:example.com/dep:...` and `module:example.com/dep:p/...`; otherwise it is labelled `vendor:` followed by the pattern below that vendor directory, its wildcard kept, as in `vendor:...`, `vendor:example.com/...`, `vendor:example.com/d...` and `vendor:.../p`. Whether a pattern lies in that vendor directory is read from the directory it names, its canonical form taken with the directory it was typed in and read as spelled, on whole elements, not from the elements it was typed with, so `./dep/...` typed in a member's `vendor/example.com` is labelled as the same directory typed from the analysis root; a `vendor` element anywhere else does not make a directory the member's vendor directory: inside a module it is a folder of that module, as in `module:example.com/dep:q/vendor/...`, and above the member's root it is part of the member's path, so `../vendor/olib/vendor/...` is `vendor:...`, while a directory directly below the member's root spelled otherwise, such as `VENDOR` on a file system that folds case or `vendored`, is a folder of the member, as in `module:example.com/olib:VENDOR/example.com/dep/...`. Such a `...` pattern, in vendor mode, is refused instead, exit 2 with no result, in any `go.work` order, when any vendor directory it lies in holds, at or below it, the vendor directory itself included, the root of another workspace member, whether or not the pattern reaches that member's directory: there its path below the vendor directory, which this rule reads, need not name its packages as the Go command does; a pattern naming one directory there, labelled by the import path the Go command gives its package, is not refused, and a `go.mod` that is no workspace member's does not count. Where every pattern of the invocation has passed the zero-match check (§9.1.1), the refusal has its own diagnostic, which names every refused pattern of the invocation, says why each is refused, and never says that a refused pattern matches no package. Each pattern is labelled from the packages it matched itself, so the same pattern below two members' vendor directories gives one label where both trees hold the same packages, and can give two where they differ. A pattern into the standard library, whose packages belong to no module (§4.3.1), is labelled `std:` followed by that import path, as in `std:errors`. A label's text after its prefix names no folder of this machine: it is read from import paths, or, for a `...` pattern into a member's vendor directory in vendor mode, from the pattern below that directory, read lexically. A label contains `:`, which no import path the toolchain accepts contains, so no typed pattern records one. The rendering of a pattern outside the analysis root, its relative path, is written beside its label and is not part of identity, however far it climbs, to the filesystem root included, where after its `..` it spells the directory from there: in the document as `target_locations`, a list with one object per distinct pair of label and relative path, `target` the label and `relative_path` the rendering, sorted by `target` and then `relative_path`, and `[]` where no entry is a label; on the screen under `Target`, the label's line followed, indented by two more spaces, by one line per relative path in `target_locations`' order, as `at ./../rdep/x`. Where no rendering exists (on Windows, a pattern on another volume), the label is recorded, `relative_path` is `null` and sorts first, and the screen line reads `at no path relative to the analysis root`. No pattern is refused for lying outside the analysis root; the refusal above is for the layout it names. After rendering each pattern, sort the `target` entries in byte order and remove exact duplicate strings. Distinct entries remain distinct; typed argument order and repeats do not change `target`. The typed arguments are retained for a suggested command."

**S2. §11 row, line 2883, third cell.**

*Current*: "| a pattern spelled as a label, and a folder inside the analysis root named like one | label grammar | each exits 2, refused by the Go command; no typed pattern records a label |"

*Proposed*: "| a pattern spelled as a label, and a folder inside the analysis root named like one | label grammar | each exits 2 with no result and nothing on standard output; no typed pattern records a label |"

**S3. §11, one new row after line 2883, and the blank lines at 2931 and 2942 removed.**

*Proposed row*: "| a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, where no vendor directory it lies in holds, at or below it, itself included, another workspace member's root | target identity | exit 0; `vendor:` and the pattern below that directory where its path there, read lexically, does not lie at or below the path of the module whose path sorts first among the modules of the packages it matched, otherwise that module's `module:` label with its folder part read from the same path, a nested `vendor` directory included; one label for one directory typed from the analysis root and from inside the member |"

**S4. §2.1, line 118.**

*Current*: "§9.4 adds no third: a filesystem-path pattern that resolves outside the analysis root is recorded by a label, however far its rendering climbs, and is not refused for where it lies."

*Proposed*: "§9.4 adds a third, applied after resolution and not by the two stages below: a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, is refused, exit 2, where a vendor directory it lies in holds, at or below it, itself included, another workspace member's root, although it is anchored and resolved; no other filesystem-path pattern that resolves outside the analysis root is refused for where it lies, and each is recorded by a label, however far its rendering climbs."

**S5. §11, a second new row, after S3's.**

*Proposed row*: "| a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, where a vendor directory it lies in holds, at or below it, itself included, another workspace member's root | vendor refusal | exit 2 with no result, in every `go.work` order, whether or not the pattern reaches that member's directory, with the refusal's own diagnostic where every pattern of the invocation has passed the zero-match check (§9.1.1), one that names every refused pattern and says why each is refused and never says that a refused pattern matches no package; not for a `go.mod` that is no workspace member's, nor for a pattern naming one directory, which keeps §9.4's import-path rule |"

**S6. §9.1.1, line 2456**, the order within acquisition.

*Current*: "  -> target zero-match check, per pattern (§4.3.1)"

*Proposed*: "  -> target zero-match check, per pattern (§4.3.1), then the vendor-directory refusal, per pattern (§9.4)"

**S7. §11 row, line 2881, third cell.**

*Current*: "| a target outside the analysis root, typed from two copies of one repository at different depths | target identity | exit 0 from both; the same label in `target` from both, each copy's relative path in `target_locations`, and nothing else differing |"

*Proposed*: "| a target outside the analysis root, typed from two copies of one repository at different depths | target identity | exit 0 from both, for a target the vendor-refusal row does not refuse; the same label in `target` from both, each copy's relative path in `target_locations`, and nothing else differing |"

**S8. §11 row, line 2882, third cell.**

*Current*: "| a target outside the analysis root whose rendering climbs to the filesystem root | target identity | exit 0, not refused; the label in `target`, and the relative path, spelling the directory from the filesystem root, in `target_locations` |"

*Proposed*: "| a target outside the analysis root whose rendering climbs to the filesystem root | target identity | exit 0, not refused for its climb, for a target the vendor-refusal row does not refuse; the label in `target`, and the relative path, spelling the directory from the filesystem root, in `target_locations` |"

<!-- END ADR-0012 PROPOSED TEXT -->

## ADR-0011's changed lines

The owner's patch replaces these lines of
`docs/decisions/ADR-0011-machine-local-paths-in-output.md`. Line numbers are
at `112802f`. Each block replaces the lines named. Each line is quoted
without its leading indentation, which the patch keeps.

**A1. Lines 500–502**, in *The folder part*.

*Current*: "`s...`. It is read from import paths, not directories, so it names no" / "folder of this machine, and spellings the Go command resolves to one" / "package give one label."

*Proposed*: "`s...`. It is read from import paths, not directories, so it names no" / "folder of this machine, and spellings the Go command resolves to one" / "package give one label. For a `...` pattern into a workspace member's" / "vendor directory, in vendor mode, ADR-0012 reads the folder part instead from the" / "pattern's path below that directory, lexically, and a `vendor:` label is" / "that pattern below the directory; neither names a folder of this machine."

**A2. Lines 512–516**, in *The owning module*.

*Current*: "and a folder above two modules is refused by Go (R2). No pattern whose" / "packages belong to more than one module was found; were one to occur, the" / "label names the module whose path sorts first, and the other packages are" / "in `matched_packages`, which identity already carries. That fallback is an" / "inference with no measured case."

*Proposed*: "and a folder above two modules is refused by Go (R2). That holds outside" / "vendor mode. In vendor mode a pattern into a vendor directory can match" / "packages of more than one module, since vendoring strips each module's" / "`go.mod`: measured by ADR-0012, `../olib/vendor/example.com/dep/...`" / "matches packages of `example.com/dep` and `example.com/dep/sub`. The label" / "then names the module whose path sorts first, and the other packages are" / "in `matched_packages`, which identity already carries; where the pattern's" / "path below the vendor directory, read lexically, does not lie at or below" / "that module's path, the label is ADR-0012's `vendor:`."

**A3. Lines 565–566**, at the end of *The label is never taken for a typed
target*.

*Current*: "a configuration, each saying which it names. The form is shared on purpose: both name a place inside a" / "module without naming a folder on this machine."

*Proposed*: "a configuration, each saying which it names. The form is shared on purpose: a `module:` label and a" / "locator both name a place inside a module without naming a folder on this" / "machine. A `vendor:` label (ADR-0012) names a pattern below a vendor" / "directory whose path there, read lexically, does not lie at or below the" / "path of the module whose path sorts first among the modules of the" / "packages it matches, and shares no locator's form."

**A4. Line 3**, the status line, gains "; amended by ADR-0012" after its
existing text.

**A5. Line 295**, in D4's *Outside*.

*Current*: "for the standard library, `std:` and the package's import path."

*Proposed*: "for the standard library, `std:` and the package's import path; for a" / "`...` pattern in a workspace member's vendor directory, in vendor mode," / "whose path there, read lexically, does not lie at or below the path of the module whose path" / "sorts first among the modules of the packages it matches, `vendor:` and" / "that path (ADR-0012)."

**A6. Lines 341–342**, in R1.

*Current*: "is always written. The label is not a path: it names a module and a folder" / "inside it, by names that are the same on every machine. The ground is the"

*Proposed*: "is always written. The label is not a path: it names a module and a folder" / "inside it, or, as ADR-0012's `vendor:` label, a pattern below a vendor" / "directory, by names that are the same on every machine. The ground is the"

**A7. Line 547**, in *Vendor mode*.

*Current*: "path and module path as the Go command reports them; R3 names the case."

*Proposed*: "path and module path as the Go command reports them; R3 names the case." / "A `...` pattern in a member's vendor directory, in vendor mode, whose path" / "there, read lexically, does not lie at or below the path of the module whose path" / "sorts first among the modules of the packages it matches is labelled" / "`vendor:` and that path instead, and one in a vendor directory holding," / "at or below it, another workspace member's root is refused (ADR-0012)."

**A8. Lines 552–553**, in *The label is never taken for a typed target*.

*Current*: "the root is recorded with its `./`; a pattern typed as an import path is" / "checked by the Go command, whose `module.CheckImportPath` allows "ASCII"

*Proposed*: "the root is recorded with its `./`; a pattern spelled as a label with" / "`...` matches no package or is not anchored, and DepMag refuses it" / "(ADR-0012); any other pattern typed as an import path is checked by the" / "Go command, whose `module.CheckImportPath` allows "ASCII"

**A9. Lines 301–302**, in D4's *However far it climbs*.

*Current*: "`..` elements. No pattern is refused for lying outside the analysis root," / "D33's cross-top-level case included (R3)."

*Proposed*: "`..` elements. No pattern is refused for lying outside the analysis root," / "D33's cross-top-level case included (R3). ADR-0012 refuses a `...` pattern" / "into a workspace member's vendor directory, in vendor mode, that holds, at" / "or below it, itself included, another workspace member's root, for that" / "layout and not for lying outside the root."

**A10. Lines 351–353**, R2.

*Current*: "**R2. No refusal of DepMag's own for an outside target.** DepMag adds no" / "refusal for a target outside the analysis root, so no command that works" / "today becomes an error, and DepMag's own refusals measured above become"

*Proposed*: "**R2. No refusal of DepMag's own for an outside target, but one.** DepMag" / "adds no refusal for a target outside the analysis root, but ADR-0012's for a" / "`...` pattern into a workspace member's vendor directory, in vendor mode," / "that holds, at or below it, itself included, another workspace member's" / "root. That one is a trade made openly, by the owner's ruling 4 (ADR-0012):" / "a pattern in that layout that exits 0 today becomes an error. “Today” is" / "`cbe6ac3`, the unreleased candidate, and this record's accepted rule:" / "`../olib/vendor/example.com/dep/...` in ADR-0012's layout **aaa** exits 0" / "in both `go.work` orders at `cbe6ac3`. No released version gave such a" / "pattern a result, so no released command breaks. Otherwise no command that works" / "today becomes an error, and DepMag's own refusals measured above become"

**A11. Line 357**, in R2.

*Current*: "relayed. The owner did not state this. It follows D30's reason for not"

*Proposed*: "relayed. The owner did not state the no-refusal rule. Outside ADR-0012's layout it follows D30's reason for not"

**A12. Lines 832–833**, in *Positive*.

*Current*: "- No command that works today becomes an error, and DepMag's own refusals" / "  measured above become results."

*Proposed*: "- No released command becomes an error. One that works today, at `cbe6ac3`," / "  does in ADR-0012's layout, by the owner's ruling 4 (R2), and DepMag's own" / "  refusals measured above become results."

The B5 table's *vendoring* row (line 625) stays true and is not changed. It
is about a target inside the root and an outside `replace` directory.

## Required fixtures

One run per case, as subtests of `cmd/depmag`'s
`TestOutsideTargetsAndTypedPathsFixture`, named `vendor01` to `vendor56`.
Each runs through the binary's run, on the layouts of *Measurements*, built
at run time under `T`, each in its own directory. Run 25 becomes case V6 and
is removed as a separate run. A case that changes a layout after vendoring
(**folder**'s label-named folder, V25) has a layout of its own, so no other
case sees the change. Adding a second member changes
`effective_context.workspace`, so V22 has layouts of its own.

Every case asserts, unless it says otherwise:

- exit 0;
- `target` as listed, exactly;
- `target_locations` exactly the one object of that label and that
  relative path;
- `matched_packages` exactly as listed.

Each "from" names the directory the pattern is typed in. Where `GOWORK` is
set, it is the layout's `ws/go.work`.

| Case | Layout, from, pattern | `target` | `relative_path` | `matched_packages` |
|---|---|---|---|---|
| V1 | one, `ws`, `../olib/vendor/...` | `vendor:...` | `./../olib/vendor/...` | `example.com/dep/p` only; Go's wildcard skips the nested `vendor` |
| V2 | one, `ws`, `../olib/vendor/example.com/...` | `vendor:example.com/...` | `./../olib/vendor/example.com/...` | `example.com/dep/p` |
| V3 | one, `ws`, `../olib/vendor/example.com/d...` | `vendor:example.com/d...` | `./../olib/vendor/example.com/d...` | `example.com/dep/p` |
| V4 | one, `ws`, `../olib/vendor/example.com/dep...` | `vendor:example.com/dep...` | `./../olib/vendor/example.com/dep...` | `example.com/dep/p` |
| V5 | one, `ws`, `../olib/vendor/.../p` | `vendor:.../p` | `./../olib/vendor/.../p` | `example.com/dep/p` |
| V6 | one, `ws`, `../olib/vendor/example.com/dep/...` | `module:example.com/dep:...` | `./../olib/vendor/example.com/dep/...` | `example.com/dep/p` |
| V7 | one, `ws`, `../olib/vendor/example.com/dep/p/...` | `module:example.com/dep:p/...` | `./../olib/vendor/example.com/dep/p/...` | `example.com/dep/p` |
| V8 | one, `ws`, `../olib/vendor/example.com/dep/q/vendor/...` | `module:example.com/dep:q/vendor/...` | `./../olib/vendor/example.com/dep/q/vendor/...` | `example.com/dep/q/vendor/example.com/z` |
| V9 | one, `ws`, `../olib/x/vendor/...` | `module:example.com/olib:x/vendor/...` | `./../olib/x/vendor/...` | `example.com/olib/x/vendor/y` |
| V10 | two, `ws`, `../olib/vendor/example.com/dep/...` | `module:example.com/dep:...` | `./../olib/vendor/example.com/dep/...` | `example.com/dep/sub/s`, `example.com/dep/t` |
| V11 | two, `ws`, `../olib/vendor/...` | `vendor:...` | `./../olib/vendor/...` | the same two |
| V12 | subonly, `ws`, `../olib/vendor/example.com/dep/...` | `vendor:example.com/dep/...` | `./../olib/vendor/example.com/dep/...` | `example.com/dep/sub/s` |
| V13 | subonly, `ws`, `../olib/vendor/...` | `vendor:...` | `./../olib/vendor/...` | `example.com/dep/sub/s` |
| V14 | split, `ws`, `../olib/vendor/example.com/dep/sub/...` | `module:example.com/dep:sub/...` | `./../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s`, `example.com/dep/sub/t`, `example.com/dep/sub/u` |
| V15 | splitonly, `ws`, `../olib/vendor/example.com/dep/sub/...` | `module:example.com/dep/sub:...` | `./../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` |
| V16 | one, from `ws` (`../olib/vendor/example.com/dep/...`) and, with `GOWORK` set, from `olib/vendor/example.com` (`./dep/...`), `olib/vendor` (`./example.com/dep/...`) and `olib` (`./vendor/example.com/dep/...`) | as V6 from each | as V6 from each | as V6; the four documents byte-identical |
| V17 | one, from `ws` (`../olib/vendor/...`) and, with `GOWORK` set, from `olib/vendor` (`./...`) | as V1 from both | as V1 | as V1; the two documents byte-identical |
| V18 | subonly, from `ws` (`../olib/vendor/example.com/dep/...`) and, with `GOWORK` set, from `olib/vendor/example.com` (`./dep/...`) | as V12 from both | as V12 | as V12; the two documents byte-identical |
| V19 | one, from `ws` (`../olib/vendor/example.com/dep/q/vendor/...`) and, with `GOWORK` set, from `olib/vendor/example.com/dep/q` (`./vendor/...`) and `olib/vendor/example.com/dep` (`./q/vendor/...`) | as V8 from each | as V8 | as V8; the three documents byte-identical |
| V20 | vend, `ws`, `../vendor/olib/vendor/...`, then `../vendor/olib/vendor/example.com/dep/...` | `vendor:...`, then `module:example.com/dep:...` | `./../vendor/olib/vendor/...`, then `./../vendor/olib/vendor/example.com/dep/...` | `example.com/dep/p` each |
| V21 | onek, `ws`, `../lnk/vendor/...`, then `../olib/vendor/...` | `vendor:...`; then exit 2 with standard output empty and Go's "does not contain modules listed in go.work" on standard error | `./../lnk/vendor/...` | `example.com/dep/p` |
| V22 | three invocations, each with two patterns: deep2, `../olib/vendor/example.com/a/b/...` and `../olib2/vendor/example.com/a/b/...`; one2, `../olib/vendor/example.com/dep/...` and `../olib2/vendor/example.com/dep/...`; one2, `../olib/vendor/...` and `../olib2/vendor/...` | deep2: `module:example.com/a:b/...` and `vendor:example.com/a/b/...`; one2: `module:example.com/dep:...`; one2: `vendor:...` | deep2: one object per label, `./../olib/vendor/example.com/a/b/...` under the first, `./../olib2/vendor/example.com/a/b/...` under the second; one2: one label with two objects, `./../olib/…` then `./../olib2/…` | deep2: **deep**'s three; one2: `example.com/dep/p` |
| V23 | one, `ws`, `../olib/VENDOR/example.com/dep/...`; skipped where `olib/VENDOR` cannot be opened, as on a case-sensitive file system | `module:example.com/olib:VENDOR/example.com/dep/...` | `./../olib/VENDOR/example.com/dep/...` | `example.com/olib/VENDOR/example.com/dep/p` |
| V24 | one, `ws`, each of `vendor:example.com/...`, `vendor:...`, `module:example.com/dep:...`, `module:example.com/dep:p/...` and `vendor:example.com/dep/p` | exit 2 each, standard output empty; standard error holds "matches no package" for the first, third and fourth, "unanchored wildcard" for the second, and Go's `invalid char ':'` for the fifth | — | — |
| V25 | folder; from `ws` `./app/vendor:example.com` and `./app/vendor:example.com/...`, and from `ws/app` `./vendor:example.com` and `./vendor:example.com/...` | exit 2 each, standard output empty, Go's `invalid char ':'` on standard error | — | — |
| V26 | deep, `ws`, `../olib/vendor/example.com/a/b/...` | `module:example.com/a:b/...` | `./../olib/vendor/example.com/a/b/...` | `example.com/a/b/c/z`, `example.com/a/b/x`, `example.com/a/b/y` |
| V27 | vlink, `ws`, `../olib/vendor/...` | `vendor:...` | `./../olib/vendor/...` | `example.com/dep/p` |
| V28 | inside, from `ws` `./app/vendor/...`, and from `ws/app` `./vendor/...` | `./app/vendor/...` from both; `target_locations` `[]` | — | `example.com/dep/p` |
| V29 | deps, `ws`, `../olib/vendor/example.com/dep/...`, then `../olib/vendor/example.com/dep/p` | `module:example.com/dep:...`, then `module:example.com/dep:p` | `./../olib/vendor/example.com/dep/...`, then `./../olib/vendor/example.com/dep/p` | `example.com/dep/p` each |
| V30 | vendored, `ws`, `../olib/vendored/...` | `module:example.com/olib:vendored/...` | `./../olib/vendored/...` | `example.com/olib/vendored/y` |
| V31 | imp, `ws`, `../olib/vendor/example.com/dep/sub/...` | `module:example.com/dep/sub:...` | `./../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` |
| V32 | aaa, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/...` and `../olib/vendor/example.com/dep/p/...`, the second matching a package in both readings by the order; then `../olib/vendor/...` and `../olib/vendor/example.com/...` | exit 2 each, standard output empty: the first two with D4's diagnostic; the last two with "target matches no package" | — | — |
| V33 | zzz, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/...` and `../olib/vendor/example.com/dep/p/...` | exit 2 each, standard output empty, D4's diagnostic | — | — |
| V34 | nest, `ws`, `../olib/sub/vendor/...`, then `../olib/sub/vendor/example.com/dep/...` | `vendor:...`, then `module:example.com/dep:...` | `./../olib/sub/vendor/...`, then `./../olib/sub/vendor/example.com/dep/...` | `example.com/dep/p` each |
| V35 | empty; from `ws` `./app/vendor:example.com/...`, and from `ws/app` `./vendor:example.com/...` | exit 2 each, standard output empty, "target matches no package" on standard error | — | — |
| V36 o2 | avd in o2, `ws`, `../olib/vendor/example.com/dep/vendor/...` and `../olib/vendor/example.com/dep/vendor/example.com/dep/...` | exit 2 each, standard output empty, D4's diagnostic | — | — |
| V36 o1 | the same two in o1 | exit 2 each, standard output empty, Go's "is not a package listed in vendor/modules.txt" | — | — |
| V37 | pfx, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/...` | exit 2 each, standard output empty, D4's diagnostic | — | — |
| V38 | vroot, in o1 and in o2, `ws`, `../olib/vendor/...` and `../olib/vendor/example.com/dep/...` | exit 2 each, standard output empty, D4's diagnostic | — | — |
| V39 | beside, in o1 and in o2, `ws`, `../olib/vendor/example.com/other/...`, which never reaches `aaa`'s directory, and `../olib/vendor/example.com/...` | exit 2 each, standard output empty, D4's diagnostic | — | — |
| V40 | de, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/...` | exit 2 each, standard output empty, D4's diagnostic | — | — |
| V41 | gomodx, `ws`, `../olib/vendor/example.com/other/...`; then `../olib/vendor/example.com/dep/p/...` | `module:example.com/other:...`, not refused; then exit 2, standard output empty, Go's "does not contain modules listed in go.work" (Go's diagnostic) | `./../olib/vendor/example.com/other/...` | `example.com/other/q` |
| V42 | aaa, one directory: `../olib/vendor/example.com/dep` in o1 and in o2; `../olib/vendor/example.com/dep/p` in o1, then in o2 | `module:example.com/aaa:.` in both; `module:example.com/dep:p` in o1, `module:example.com/aaa:p` in o2 | `./../olib/vendor/example.com/dep`; `./../olib/vendor/example.com/dep/p` | `example.com/aaa`; `example.com/dep/p` in o1, `example.com/aaa/p` in o2 |
| V43 | avd, one directory, `../olib/vendor/example.com/dep/vendor/example.com/dep/p`, in o2, then in o1 | `module:example.com/dep:p` in o2; in o1 exit 2, standard output empty, Go's "is not a package listed in vendor/modules.txt" (Go's diagnostic) | `./../olib/vendor/example.com/dep/vendor/example.com/dep/p` | `example.com/dep/p` |
| V44 | sib, in o1 and in o2, `ws`, `../olib2/vendor/...`, then `../olib2/vendor/example.com/dep/...`, into a member whose vendor directory holds no member's root | `vendor:...`, then `module:example.com/dep:...` | `./../olib2/vendor/...`, then `./../olib2/vendor/example.com/dep/...` | `example.com/dep/p` each |
| V45 | nestv, in o1 and in o2, `ws`, `../olib/vendor/...`, then `../olib/vendor/example.com/dep/...`; a member root lies inside `olib`, not in its vendor directory | `vendor:...`, then `module:example.com/dep:...` | `./../olib/vendor/...`, then `./../olib/vendor/example.com/dep/...` | `example.com/dep/p` each |
| V46 | aaa, in o1 and in o2, `ws`, `../olib/...`, outside the vendor directory | `module:example.com/olib:...` | `./../olib/...` | `example.com/olib` |
| V47 | insd4, in o1 and in o2, `ws`, `./app/vendor/example.com/dep/...`, inside the analysis root | `./app/vendor/example.com/dep/...`; `target_locations` `[]` | — | `example.com/aaa`, `example.com/dep/p` in o1; `example.com/aaa`, `example.com/aaa/p` in o2 |
| V48 | gomodx, `ws`, `../olib/vendor/...`, then `../olib/vendor/example.com/...`, each a pattern whose tree holds the non-member `go.mod` | `vendor:...`, then `vendor:example.com/...` | `./../olib/vendor/...`, then `./../olib/vendor/example.com/...` | `example.com/other/q` each |
| V49 | novend, not in vendor mode: in o2, `ws`, `../olib/vendor/example.com/dep/...`, then `../olib/vendor/example.com/dep/p/...`; in o1, the same two | in o2, `module:example.com/aaa:...`, then `module:example.com/aaa:p/...`, by §9.4's import-path rule; in o1, exit 2 each, standard output empty, Go's "without -mod=vendor … has no package path" (Go's diagnostic) | `./../olib/vendor/example.com/dep/...`, then `./../olib/vendor/example.com/dep/p/...` | in o2, `example.com/aaa` and `example.com/aaa/p`, then `example.com/aaa/p` |
| V50 | pfx, one directory: `../olib/vendor/example.com/dep` in o1 and in o2; `../olib/vendor/example.com/dep/p` in o1, then in o2 | `module:example.com:.` in both; `module:example.com/dep:p` in o1, `module:example.com:p` in o2 | `./../olib/vendor/example.com/dep`; `./../olib/vendor/example.com/dep/p` | `example.com`; `example.com/dep/p` in o1, `example.com/p` in o2 |
| V51 | vx, in o1 and in o2, `ws`, `../olib/vendor/...`, then `../olib/vendor/example.com/dep/...`; a member's root, `olib/vendorx`, lies beside the vendor directory, not in it | `vendor:...`, then `module:example.com/dep:...` | `./../olib/vendor/...`, then `./../olib/vendor/example.com/dep/...` | `example.com/dep/p` each |
| V52 | aaa, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/... ../olib/vendor/...` in one invocation, then the reverse argument order | exit 2 each, standard output empty, "target matches no package: ../olib/vendor/...", and not D4's diagnostic | — | — |
| V53 | aaa, in o1 and in o2, `ws`, `--config nosuch.json ../olib/vendor/example.com/dep/...` with the file absent; then `--config nosuch.json ../olib/vendor/...` | exit 2 each, standard output empty: D4's diagnostic for the first, not the configuration's; "target matches no package" for the second | — | — |
| V54 | aaa, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/... ../olib/...` in one invocation, then the reverse argument order | exit 2 each, standard output empty, D4's diagnostic naming `../olib/vendor/example.com/dep/...`; no result for `../olib/...` either | — | — |
| V55 | avd, in o1, `ws`, `../olib/vendor/example.com/dep/... ../olib/vendor/... ../olib/vendor/example.com/dep/vendor/...`, then with the first and last swapped | exit 2 each, standard output empty, "target matches no package: ../olib/vendor/...", then the Go command's failure once, and not D4's diagnostic | — | — |
| V56 | aaa, in o1 and in o2, `ws`, `../olib/vendor/example.com/dep/... ../olib/vendor/example.com/dep/p/...` in one invocation | exit 2 each, standard output empty, D4's diagnostic naming both patterns | — | — |

"D4's diagnostic" in these rows is a message that names every refused
pattern of the invocation and says why each is refused, and never says that
a refused pattern matches no package (S1, S5).

V1, V11 and V12 also check the surface screen. The `Target` section must be
exactly the label's line, then `    at ` followed by the relative path, then
the blank line.

`internal/collect`'s `TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`
keeps its vendor unit case, and gains these on fixed paths as `renderTarget`
inputs, with the member root given as the code takes it and the analysis
root `/w/ws`, so that each runs on every host whose path separator is `/`:

- V1, V8 and V12;
- V23's comparison: the member root `/w/olib`, the pattern
  `/w/olib/VENDOR/example.com/dep/...`, and the package
  `example.com/olib/VENDOR/example.com/dep/p` in module `example.com/olib`
  with its directory in `/w/olib/VENDOR/example.com/dep/p`, giving
  `module:example.com/olib:VENDOR/example.com/dep/...`;
- V30's comparison, `/w/olib/vendored/...`, giving
  `module:example.com/olib:vendored/...`;
- the whole-element comparison of the start with the module path, on a
  constructed input the Go command does not produce for an accepted pattern
  (its layout, **de**, is refused by D4): the member root `/w/olib`, the
  pattern `/w/olib/vendor/example.com/dep/...`, and the package
  `example.com/dep/p` in module `example.com/de` with its directory in
  `/w/ws/vendor/example.com/dep/p`, giving `vendor:example.com/dep/...`, since
  `example.com/de` is a prefix of `example.com/dep` as text but not by whole
  elements.

### The wrong repairs, and the case that rejects each

What a wrong repair gives is worked out by hand from the cases' values,
except where it says *measured*, which is `cbe6ac3`'s own output.

| Finding | Wrong repair | Rejected by | What the wrong repair gives there |
|---|---|---|---|
| 1 | `cbe6ac3`'s code | V1, V11, V13 | a `module:` label (*measured*) |
| 2 | the last `vendor` element | V8 | `module:example.com/dep:...` (*measured*) |
| 2 | the first `vendor` element | V20, V9 | `vendor:olib/vendor/...`; `vendor:...` |
| 2 | any `vendor` element taken as the vendor directory | V8, V9, V19, V20 | a `vendor:` label for a folder of a module, or the wrong text after `vendor:` |
| 2 | a plain text-prefix test, the member's root followed by the characters `vendor` | V30 | the member's `vendored` taken as its vendor directory: a `vendor:` label, not `module:example.com/olib:vendored/...` |
| 2 | resolving both paths through symbolic links | V27 | the vendor directory resolved to `vstore`, outside the member: not the member's vendor directory, so no `vendor:` label |
| 2 | the vendor test made before the inside-or-outside test | V28 | a `vendor:` label for `./app/vendor/...`, which renders inside |
| 3 | the typed elements | V16, V17, V18 | exit 2 (*measured*, from inside the vendor directory; V16's run from `olib` exits 0) |
| 3 | the typed elements where they hold `vendor`, otherwise the full directory | V19 | `vendor:...` |
| 4 | refusing a start above the module | V2, V3, V4, V12 | exit 2 (*measured*) |
| 4 | the sorting-first module's folder part (alternative A) | V5, V13 | `module:example.com/dep:.../p` and `module:example.com/dep/sub:...` (*measured*) |
| 4 | the start taken from the text before `...`, not whole elements | V4 | the start `example.com/dep`, so V6's label |
| 4 | the module meant taken from the first matched package | V10 | `example.com/dep/sub`, so `vendor:example.com/dep/...` |
| 4 | the module meant taken from the last matched package | V14 | `example.com/dep/sub` (`sub/u` is last), so `module:example.com/dep/sub:...` |
| 4 | the module meant taken as the longest path at or above the start | V14, V26 | `module:example.com/dep/sub:...`; `module:example.com/a/b:...` |
| 4 | the module meant taken over every typed pattern's packages | V22 (deep2) | one label for both patterns |
| 4 | the module meant taken over every loaded package, dependencies included | V31, V29 | V31: `example.com/dep`, the module of the loaded `t`, so `module:example.com/dep:sub/...`; V29: `example.com/aaa`, so `vendor:example.com/dep/...` |
| ruling 2 | the start taken from the import path the Go command reports for the starting directory | V32 | a label, not the refusal: `module:example.com/aaa:...` (*measured*) |
| ruling 3 | the folder part taken from that import path | V33, V37 | a label, not the refusal: in **pfx**, `module:example.com:...` (*measured*) |
| ruling 4 | D4's layouts labelled by D1 and D2 instead of refused | V32, V33, V36–V40 | a label, such as **aaa** o1's `vendor:example.com/dep/...` |
| ruling 4 | refusing only a pattern that reaches the member's directory | V39 | **beside**'s `module:example.com/other:...` (*measured*) |
| ruling 4 | refusing only where the lexical reading and the Go command's import path differ | V39, and V32's and V33's `../olib/vendor/example.com/dep/p/...` in o1 | a label: **beside**'s `module:example.com/other:...` (*measured* at `cbe6ac3`) |
| ruling 4 | refusing whenever any member's vendor directory in the workspace holds a member's root | V44 | the refusal, not `vendor:...` |
| ruling 4 | testing the owning member's root, not its vendor directory, for another member's root | V45 | the refusal, not `vendor:...` |
| ruling 4 | refusing every pattern into the member, outside its vendor directory too | V46 | the refusal, not `module:example.com/olib:...` |
| ruling 4 | D4 tested before the inside-or-outside test | V47 | the refusal, not `./app/vendor/example.com/dep/...` |
| ruling 4 | a non-member `go.mod` the pattern reaches counted | V48 | the refusal, not `vendor:...` |
| ruling 4 | D4 applied outside vendor mode | V49 (o2) | the refusal, not `module:example.com/aaa:...` |
| ruling 4 | D4's containment of a member's root compared as text, not by whole elements | V51 | the refusal, not `vendor:...` |
| ruling 4 | D4 run per pattern in the order typed, interleaved with the zero-match check | V52 | D4's diagnostic for `../olib/vendor/example.com/dep/...` where it is typed first, not "target matches no package" alone |
| ruling 4 | D4's diagnostic added beside an earlier step's | V52, V55 | both messages, not the earlier step's alone: beside the zero-match line (V52), and beside the zero-match line and the Go command's failure (V55) |
| ruling 4 | D4 applied only to an invocation of one pattern, or the refused pattern dropped and the rest analysed | V54 | exit 0 with `module:example.com/olib:...` (*measured* at `cbe6ac3`, with both labels) |
| point 2 | D4's diagnostic naming only the first refused pattern | V56 | a diagnostic that leaves out `../olib/vendor/example.com/dep/p/...` |
| ruling 4 | D4 run after configuration discovery | V53 | the configuration's diagnostic, not D4's (*measured* at `cbe6ac3`) |
| ruling 4 | any `go.mod` in the vendor directory taken as a member's root | V41 | the refusal, not `module:example.com/other:...` |
| ruling 4 | refusing a pattern naming one directory | V42, V43, V50 | the refusal, not ADR-0011's label |
| 4 | a text-prefix comparison of the start with the module path | the fixed-path whole-element case | `module:example.com/de:…`, not `vendor:example.com/dep/...` |
| 2 | the member found as the first whose root contains the directory | V34 | `olib`, whose next element is `sub`, not `vendor`, so no `vendor:` label (worked by hand; `cbe6ac3`, which takes the last `vendor` element, prints `module:example.com/dep:...`, *measured*) |
| 5 | a rule that gives `...` to every vendored `...` pattern | V7 | `module:example.com/dep:...`. The fixture review of `cbe6ac3` found that run 25 alone does not separate the rule from two wrong repairs, and asked for V7 (relayed from that review's report) |
| 5 | the last `vendor` element | V8 | as above |

V21 and V27 pin "read as spelled" with positive cases. V23 and its
fixed-path case pin the case-sensitive comparison.

## Defect entries whose status the decision changes

- **D1** returned to *Open* in this record's first commit. Its status
  paragraph names the measured cases. It stays open on `candidate/o8-code`
  through the repair round. The owner's patch, applied once the gate accepts
  the repaired branch, records it as fixed.
- No other entry changes. D33's lexical reading is what *Where to look for
  it* applies, and its status is untouched.

## Implementation notes

After the owner approves this draft, one repair round on `candidate/o8-code`:

- **`renderTarget` (`internal/collect/target.go`).**
  - It applies the vendor rule, D1 to D4, only in vendor mode and to a
    rendering outside the analysis root, after the inside-or-outside test.
  - It tests the pattern's full directory, as spelled, against each
    workspace member's module root followed by the element `vendor`, on
    whole elements, byte for byte. It no longer tests the typed elements or
    takes any `vendor` element by position.
  - It takes the module meant from the modules of the packages that pattern
    matched, by the Go command's `Match` for it, sorted by module path.
  - It reads the start, and a `module:` label's folder part, from the
    pattern's path below the vendor directory, lexically, not from the import
    path the Go command reports for that directory.
  - It refuses a `...` pattern in D1's scope where any vendor directory it
    lies in holds, at or below it, itself included, another workspace
    member's root, from the member roots the Go command reports, once the
    zero-match check has passed for every pattern and before configuration
    discovery (S6), so not where `renderTarget` runs today, after
    `ownership.Discover` (`internal/collect/collect.go:409` and `:419` at
    `cbe6ac3`).
  - It compares the start with the module path by whole elements.
  - It writes `vendor:` or `module:` as D1 and D2 say.
  - The member roots must come from what the Go command reports, spelled as
    it spells them. Whether the loaded data already carries them, or one more
    `go list -m` or `go env GOWORK` read is needed, is the implementation's
    choice. Either way it adds no dependency and changes no module file.
- **The fixture.** Cases V1 to V56 above, replacing run 25, and the
  fixed-path cases.
- **The comments.** The comments that state what this record replaces are
  rewritten to match:
  - `internal/collect/target.go:261–266` at `cbe6ac3`, "as the Go command
    reads a vendored directory", which the code review named false;
  - `internal/collect/target.go:284–286` at `cbe6ac3`, which restates the
    one-module premise;
  - `internal/collect/target.go:130` at `cbe6ac3`, "no pattern is refused
    for", which D4 makes false;
  - `internal/collect/rebase_test.go:230` at `cbe6ac3`, "No target is refused
    for where it lies", which D4 makes false;
  - `internal/collect/target.go:336–339` and `:360–362` at `cbe6ac3`, which
    document the last-`vendor` reading the repair replaces;
  - `internal/collect/rebase_test.go:245–248` at `cbe6ac3`, "read from the
    import path below `vendor`", which ruling 2 makes false.
- **D1** stays *Open* on the branch.

### The order of the patch, and what its final review checks

By the owner's order of 2026-11-28, no draft patch is applied before the
gate accepts the repaired branch. The draft patches prepared with this
record are not applied at any draft tip. After the repair round, the patch
is rebuilt against the repaired tip and checked with `git apply --check`.
The owner applies that patch on `main` once the gate accepts the branch. It:

- applies S1 to S8 to the specification, S4 at §2.1's line 118 and S6 at
  §9.1.1's line 2456 among them, and A1 to A12 to ADR-0011, A9 and A10 (R2)
  among them;
- registers S3's row against the tests the repair round wrote, `cmd/depmag`'s
  `TestOutsideTargetsAndTypedPathsFixture` and `internal/collect`'s
  `TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`, which holds the
  fixed-path cases, and S5's row against `cmd/depmag`'s test; and rewrites
  the readings of the rows S2, S7 and S8 change to name them, so
  `gapBudget` stays 0;
- records D1 as fixed;
- does not use the gap list.

The registry check sees only a test function's name: the entry names
`cmd/depmag:TestOutsideTargetsAndTypedPathsFixture`, and
`testRefProblems` (`internal/docs/matrix_test.go:829–866` at `cbe6ac3`)
checks only that this function exists. It does not see the subtests named
in the reading. So **the final review of the rebuilt patch must confirm that
every subtest the patch names exists at the repaired tip**, that each
asserts what the reading says, and that each showed PASS, not SKIP, in
`go test -count=1 -v -run '^TestOutsideTargetsAndTypedPathsFixture$' ./cmd/depmag`
on the gate's host. The fixture's link helper skips the whole test where a
symbolic link cannot be made. V23 skips on a case-sensitive host; there its
fixed-path case must show PASS instead. A green registry check is not that
confirmation.

## Acceptance

Change to `Accepted` only after explicit human approval. The owner's patch,
rebuilt as above, carries it, as for ADR-0011:

- this record's status;
- S1 to S8 applied to the specification: §9.4's target paragraph (S1), the
  §11 rows S2, S7 and S8 changed, S3's and S5's rows added, §2.1's line 118
  (S4) and §9.1.1's line 2456 (S6);
- A1 to A12 applied to ADR-0011, among them D4's line (A9), R2 (A10, A11)
  and *Positive* (A12);
- the README index row's status;
- S3's and S5's rows registered in `internal/docs/matrix_test.go`, and the
  readings of the rows S2, S7 and S8 change rewritten;
- D1 recorded as fixed.

It is applied on `main` directly after the gate accepts the repaired branch.

## Amended by ADR-0013

2026-12-18.

ADR-0013 amends this record. Outside the vendor rule's scope a `...`
pattern is named by ADR-0013's rule and not from import paths alone, and
"Outside vendor mode the Go command matches a directory pattern within
one module" does not hold for it. The vendor refusal keeps its place
before configuration discovery; the check of ADR-0013's cache stop
comes after it, where §9.1.1 places it, and ADR-0013's other two stops
after discovery. A pattern this record labels can still stop a run:
where it matched a package the Go command places in a module its
import path is not within, and where the cache stop of §9.4 ends it.
