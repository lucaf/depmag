# ADR-0012 — How a `...` pattern into an outside workspace member's vendor directory is labelled

**Status:** Proposed
**Date:** 2026-11-28, repaired the same day after its first semantic and fixture reviews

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
(go1.27.1 `src/cmd/go/internal/modload/load.go:610`). It does so only in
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
match packages of a parent module and of a module nested under its path.

### Measurements of 2026-11-28

Each case was run from the directory named, with `GOWORK` unset unless
stated, and with GOPROXY=off, GONOPROXY=none, GOSUMDB=off,
GOTOOLCHAIN=local and an empty GOFLAGS. Three commands were run for each
pattern, each with its output redirected to a file and its exit status read
unpiped:

- `go list -e -f '{{.ImportPath}} mod={{with .Module}}{{.Path}}{{end}} dir={{.Dir}} err={{with .Error}}{{.Err}}{{end}}' PATTERN`;
- `go list PATTERN`;
- `depmag surface --json PATTERN`, with the binary built from `cbe6ac3`.

This record's first draft gave the Go command's exit statuses from a
pipeline, so they were `sed`'s, and it named a template it had not run. Both
reviews of that draft found this. Every status below was re-read unpiped.
`go list -e` exits 0 on every row. `go list` exits 0 on every row except the
three marked *exit 1*.

Every layout has the same skeleton, except where noted. The workspace root
`ws/` is the analysis root:

- `ws/go.work` uses `./app` and `../olib`, and replaces `example.com/dep`
  with `../depsrc`;
- `ws/app` is module `example.com/app` and imports the vendored packages;
- `olib/` is module `example.com/olib`;
- `go work vendor` was run in `ws/`. Then the package files of the
  workspace's `vendor/` tree were copied into `olib/vendor/`.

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
  `example.com/dep/sub`, replaced with `../depsrc/sub`, has package `s`.
  `app` imports both. The parent's package `t` sorts after the nested
  module's `sub/s`, so module order and package order differ.
- **subonly**: as **two**, but `app` imports only `example.com/dep/sub/s`, so
  only that module's packages are vendored.
- **split**: module `example.com/dep` has packages `p` and `sub/t`, with no
  `go.mod` in `sub`. Module `example.com/dep/sub`, replaced with
  `../subsrc`, has package `s`. `app` imports all three.
- **splitonly**: as **split**, but `app` imports only `example.com/dep/sub/s`.
- **vend**: as **one** without `q` or `x`, with the member at
  `../vendor/olib`, a folder named `vendor` above the member.
- **onek**: as **vend**, with the member at `../olib`, but `go.work` uses it
  as `../lnk`, a symbolic link to `olib`.
- **one2**: as **vend**, with two outside members, `../olib` and `../olib2`,
  each holding the vendor tree.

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
| split | `ws`, `../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` (module `example.com/dep/sub`), `example.com/dep/sub/t` (module `example.com/dep`) | exit 0, `module:example.com/dep:sub/...` |
| splitonly | `ws`, `../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` | exit 0, `module:example.com/dep/sub:...` |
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
| one | `ws`, `vendor:example.com/...` | no package, warning `matched no packages` | exit 2, "target matches no package" |
| one | `ws`, `vendor:...` | no package, the same warning | exit 2, "target is an unanchored wildcard" (§2.1's stage 1) |
| one | `ws`, `module:example.com/dep:...` | no package, the same warning | exit 2, "target matches no package" |
| one | `ws`, `module:example.com/dep:p/...` | no package, the same warning | exit 2, the same |
| one | `ws`, `vendor:example.com/dep/p` | *exit 1*, `invalid char ':'` | exit 2, Go's message |
| one, with a folder `ws/app/vendor:example.com` holding a package | `ws`, `./app/vendor:example.com`, and `ws/app`, `./vendor:example.com` | *exit 1* each, `invalid char ':'` | exit 2 each, Go's message |

With the label-shaped folder present, `go work vendor` exits 1, so that case
is built after vendoring, on its own copy.

Of the patterns the Go command lists, DepMag refuses seven distinct spellings
(eight rows). It mislabels ten rows that exit 0: `../olib/vendor/...` in
**one**, **two** and **subonly**, `.../p`, the nested `q/vendor` from each of
its three directories, **vend**'s `../vendor/olib/vendor/...`, **onek**'s
`../lnk/vendor/...` and **one2**'s pair. That is DEFECTS.md D1, reopened by this
record's first commit.

## Decision

**D1. The `vendor:` label.** Take a `...` pattern into the directory spelled
`vendor` directly below the module root of a workspace member, in vendor
mode. Call the module meant the one whose path sorts first among the modules
of the packages the pattern matched. Where the pattern starts above that
module's root, it is labelled `vendor:`, followed by the pattern below that
vendor directory, with its wildcard kept: `vendor:...`,
`vendor:example.com/...`, `vendor:example.com/d...`.

**D2. Otherwise `module:`.** Where the pattern starts at or below that
module's root, it keeps §9.4's `module:` label:
`module:example.com/dep:...`, `module:example.com/dep:p/...`, and, for a
nested vendor directory, `module:example.com/dep:q/vendor/...`.

The pattern's start is the import path of the directory before its first
element containing `...`, read below the vendor directory. That is the path
`load.go:610` produces. It is empty for `vendor/...` and `vendor/.../p`, and
`example.com` for `vendor/example.com/dep...`. "At or below" compares whole
elements: the start equals the module path, or begins with the module path
and `/`. Anything else is above.

**D3. The label follows what is matched.** With the vendored modules
`example.com/dep` and `example.com/dep/sub`,
`../olib/vendor/example.com/dep/...` starts at the parent's root and above
the nested module's root.

- Where it matches packages of both, the module meant is `example.com/dep`
  and the label is `module:example.com/dep:...`.
- Where only `example.com/dep/sub`'s packages are vendored, it matches only
  them. The module meant is then `example.com/dep/sub`, the pattern starts
  above its root, and the label is `vendor:example.com/dep/...`.

So a pattern that starts at or below a parent module's root, and above the
root of a module nested under it, changes its label when it stops matching
the parent's packages. A pattern that starts above both roots, as
`../olib/vendor/...` does, is `vendor:...` either way. A pattern that starts
at the nested module's root, as `../olib/vendor/example.com/dep/sub/...`
does, is `module:` either way, naming the parent or the nested module by
which sorts first among those matched (the **split** layouts).

Where the label changes, the pattern's `matched_packages` changes too, and
that is already part of identity: "A result's identity is its `target`,
`effective_context`, `matched_packages`," (`spec/depmag_spec.md:2218` at
`112802f`). For one pattern, then, the label splits no identity that
`matched_packages` does not already split. Across patterns typed together
it can: `matched_packages` is the union over the patterns, so two
invocations whose unions are equal can record different labels. The
semantic review of the first draft measured such a pair; the same holds for
every label of §9.4.

### Settled under the decision

- **Which vendor directory counts.** Only the directory spelled `vendor`,
  byte for byte, directly below a workspace member's module root, the
  directory `load.go:610` reads as import paths.
  - A `vendor` directory anywhere else is a folder of its module. This
    answers finding 2: `../olib/vendor/example.com/dep/q/vendor/...` is
    `module:example.com/dep:q/vendor/...`, and the member's own
    `../olib/x/vendor/...` is `module:example.com/olib:x/vendor/...`.
  - A `vendor` element above the member's root is not it either:
    `../vendor/olib/vendor/...` is `vendor:...`, read below the member's
    vendor directory, not below the first `vendor` element.
  - A directory spelled otherwise is not it, though a case-folding file
    system opens the same directory. On such a volume
    `../olib/VENDOR/example.com/dep/...` makes the Go command load the
    member's own copy of the files as the member's packages,
    `example.com/olib/VENDOR/example.com/dep/p` in module `example.com/olib`
    (measured above). §9.4's `module:` rule then gives it
    `module:example.com/olib:VENDOR/example.com/dep/...`, which is what
    `cbe6ac3` prints. On a case-sensitive file system the directory does not
    exist, and the pattern matches nothing.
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
    (go1.27.1 `src/cmd/go/internal/modload/load.go:608`). A member used
    through a symbolic link is matched only through that spelling
    (**onek**): `../lnk/vendor/...` is `vendor:...` with relative path
    `./../lnk/vendor/...`, and `../olib/vendor/...` is refused by the Go
    command.
- **What each label is read from.**
  - A `module:` label's folder part is read from import paths, as ADR-0011's
    *The folder part* has it: "It is read from import paths, not
    directories" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:500`
    at `112802f`).
  - A `vendor:` label is read from the pattern below the vendor directory.
    That is not a folder of this machine, because the Go command reads the
    path below `vendor/` as an import path (`load.go:610`). The label stays
    the same in every checkout, as the other labels do.
  - ADR-0011:500 is a general statement, so it is amended (A1, below), as
    are the other ADR-0011 sentences that name only two label forms (A5 to
    A7).
- **The false premise.** "The Go command matches a directory pattern within
  one module" holds outside vendor mode, through the Go command's walk
  (ADR-0011, *The owning module*). In vendor mode it is false: the **two**
  and **split** layouts above match packages of two modules. The
  specification text below limits the sentence to outside vendor mode and
  states the vendor case. ADR-0011's "No pattern whose packages belong to
  more than one module was found … That fallback is an inference with no
  measured case."
  (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:512–516` at
  `112802f`) is now false, and is amended (A2). The fallback it described,
  the module whose path sorts first, becomes the module meant in D1 to D3.
  It is the first by module path, not by package: in **two** the first
  package listed, `example.com/dep/sub/s`, belongs to the module that sorts
  second.
- **The grammar.**
  - A `vendor:` label contains `:`, so it keeps "A label contains `:`, which
    no import path the toolchain accepts contains, so no typed pattern
    records one." (within `spec/depmag_spec.md:2590` at `112802f`).
  - The pattern after `vendor:` is an import-path pattern, so it holds no
    `:` of its own.
  - It follows the `std:` precedent, "is labelled `std:` followed by that
    import path" (within `spec/depmag_spec.md:2590` at `112802f`): a prefix
    and `:`, then a path the Go command reads as an import path, with no
    module named.
  - Measured above, a typed label is refused by the route its `...` decides,
    not its prefix:
    - a spelling without `...` (`vendor:example.com/dep/p`, and ADR-0011's
      `module:example.com/rdep:x`) is refused by the Go command,
      `invalid char ':'`;
    - one with `...` (`vendor:example.com/...`, `module:example.com/dep:...`,
      `module:example.com/dep:p/...`) matches no package, and DepMag exits 2;
    - one whose first element holds the `...` (`vendor:...`) is refused at
      §2.1's "A target is anchored" (`spec/depmag_spec.md:70` at `112802f`).
  - A folder inside the analysis root named `vendor:example.com` exits 2 with
    Go's `invalid char ':'`.
  - So no typed pattern and no inside folder records a `vendor:` entry.
    `vendor:` sorts after `module:` and `std:` in byte order, which needs no
    new rule.
- **The shared form.** ADR-0011 says of a `module:` label and §4.6's locator:
  "The form is shared on purpose: both name a place inside a module without
  naming a folder on this machine."
  (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:565–566` at
  `112802f`). That holds for `module:` labels. A `vendor:` label does not
  name a place inside a module; it names an import-path pattern in a vendor
  directory, above the module it matches. So the sentence is amended (A3).
- **Two members' vendor directories.** The same pattern below two outside
  members' vendor directories gives one label, with its two relative paths in
  `target_locations`, because the Go command loads both from the
  workspace's own vendor copy. That was measured above for the label
  `cbe6ac3` writes. That the label is `vendor:...` is the rule's, not a
  measurement; fixture case V22 pins it.
- **A member inside the analysis root.** A `vendor/` directory inside the
  analysis root renders inside, as `./app/vendor/...` does today, and takes
  no label. S1's sentences apply to a rendering outside the root, as the
  label sentences before them do.
- **Unchanged.** A pattern naming one directory keeps the import path the
  Go command gives its package. Patterns outside vendor mode are unchanged.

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
  directory gives a result with a defined label, the same in every checkout
  and from every working directory that names the same directory as
  spelled.
- Findings 1 to 5 each get a stated expected value (*Required fixtures*).

### Negative / tradeoffs

- A third label form. The screen, the document and any reader of `target`
  must accept `vendor:` beside `module:` and `std:`.
- The label depends on what the pattern matched (D3). Adding or removing a
  vendored package can move `vendor/example.com/dep/...` between
  `module:example.com/dep:...` and `vendor:example.com/dep/...`. Identity
  already changes then, through `matched_packages`.

### Compatibility / migration

- Schema version 1 is unchanged: `target` was already a list of strings.
- Only `candidate/o8-code` produced a result for these patterns, and no
  released version did. A result it recorded with `module:example.com/dep:...`,
  `module:example.com/dep/sub:...` or `module:example.com/dep:.../p` for a
  pattern that starts above the module records `vendor:` and its pattern
  instead.

## Specification impact

The proposed text is the block below.

- **S1** replaces §9.4's target paragraph, line 2590, one line for one.
- **S2** rewrites the third cell of the §11 row at line 2883. Its first cell
  does not change, so its registry key stands.
- **S3** adds one §11 row after line 2883, and removes the blank line at 2931,
  between §11.2's closing code fence and the paragraph after it. That renders
  the same, as ADR-0011's N11 did for 2892, 2902 and 2917. So no line from
  2932 on moves.

Searched at this record's commit with `grep -rnoE` over every Markdown and Go
file: no record cites a specification line from 2884 to 2931. The citations
of line 2590 quote "Paths are read as spelled, not through symbolic links",
"An absolute pattern never reaches `target`." and "they share". S1 keeps all
three unchanged.

Nothing else in the specification is left inaccurate:

- §2.1's line 54, "a label rather than a pattern", and line 118, "recorded by
  a label", hold for a `vendor:` label;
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
the current one byte for byte, except for three changes:

- the sentence replaced;
- three sentences added after "no version is part of a label.";
- one sentence added after the `std:` sentence.

*Current*, the sentence replaced: "The Go command matches a directory pattern within one module; were the packages to belong to more than one, the label names the module whose path sorts first."

*Proposed*: "The same normalization covers `target` (§8.4). A pattern that is not a filesystem path passes through unchanged. A filesystem-path pattern, relative or absolute, is re-based to the analysis root from its canonical form, the form the toolchain reports for it in `Match` (§2.1): that form, a relative one taken with the directory it was typed in, is rendered as `./` followed by its path relative to the analysis root, cleaned as the toolchain cleans a `./`-prefixed pattern, so the analysis root itself is `.` (§11). Paths are read as spelled, not through symbolic links: patterns the toolchain resolves alike render alike wherever they were typed, provided the analysis root and the pattern are spelled through the same resolution of whatever path they share. An absolute pattern never reaches `target`. A rendering whose first element after `./` is not `..` lies inside the analysis root and is the `target` entry: `../sibling/...` typed from a workspace member is inside it and records `./sibling/...`. A rendering whose first element after `./` is `..` lies outside the analysis root. Its `target` entry is a label, because `target` is part of result identity (§8.4) and two checkouts at different locations must remain comparable (§2.2): `module:`, then the path of the module the Go command reports for the packages the pattern matched, then `:`, then the pattern written as an import path within that module with the module path and the `/` after it removed, which is `.` for the module's own directory, as in `module:corp.example/dep:p`, `module:corp.example/dep:.`, `module:corp.example/dep:...` and `module:corp.example/dep:p/...`. A pattern naming one directory is written as the import path the Go command gives the package it matched; a `...` pattern, as the import path of the directory before its first element containing `...`, followed by the rest of the pattern. So spellings the Go command resolves to one package give one label, through symbolic links or not, while a link inside a module that gives the package a second import path gives it a second label, as it gives `matched_packages` a second entry; and a package loaded from `vendor/` is labelled as its import path names it. Outside vendor mode the Go command matches a directory pattern within one module. In vendor mode a pattern into a vendor directory can match packages of more than one module, since vendoring strips each module's `go.mod`; the module meant is then the one whose path sorts first, and the other packages are in `matched_packages`. The module path is the one the build uses, a replaced module's and not its replacement's, as written; no version is part of a label. A `...` pattern into the directory spelled `vendor`, byte for byte, directly below the module root of a workspace member, whose contents the Go command reads as import paths in vendor mode, is labelled by where it starts against the module meant, the one whose path sorts first among the modules of the packages it matched: where the import path of the directory before its first element containing `...`, read below that vendor directory, is that module's path or begins with it and `/`, the label is `module:` as above, as in `module:example.com/dep:...` and `module:example.com/dep:p/...`; otherwise the pattern starts above the module's root, and it is labelled `vendor:` followed by the pattern below that vendor directory, its wildcard kept, as in `vendor:...`, `vendor:example.com/...`, `vendor:example.com/d...` and `vendor:.../p`. Whether a pattern lies in that vendor directory is read from the directory it names, its canonical form taken with the directory it was typed in and read as spelled, not from the elements it was typed with, so `./dep/...` typed in a member's `vendor/example.com` is labelled as the same directory typed from the analysis root; a `vendor` directory anywhere else, above the member's root or inside a module, and a directory spelled otherwise, such as `VENDOR` on a file system that folds case, is a folder of its module, as in `module:example.com/dep:q/vendor/...` and `module:example.com/olib:VENDOR/example.com/dep/...`. So a pattern that starts at or below one module's root and above the root of a module nested under its path takes the first module's `module:` label while it matches packages of both, and is labelled `vendor:` once it matches only the nested module's packages, whose root it starts above. A pattern into the standard library, whose packages belong to no module (§4.3.1), is labelled `std:` followed by that import path, as in `std:errors`. A label's text after its prefix is read from import paths, the pattern below a vendor directory included, and names no folder of this machine. A label contains `:`, which no import path the toolchain accepts contains, so no typed pattern records one. The rendering of a pattern outside the analysis root, its relative path, is written beside its label and is not part of identity, however far it climbs, to the filesystem root included, where after its `..` it spells the directory from there: in the document as `target_locations`, a list with one object per distinct pair of label and relative path, `target` the label and `relative_path` the rendering, sorted by `target` and then `relative_path`, and `[]` where no entry is a label; on the screen under `Target`, the label's line followed, indented by two more spaces, by one line per relative path in `target_locations`' order, as `at ./../rdep/x`. Where no rendering exists (on Windows, a pattern on another volume), the label is recorded, `relative_path` is `null` and sorts first, and the screen line reads `at no path relative to the analysis root`. No pattern is refused for lying outside the analysis root. After rendering each pattern, sort the `target` entries in byte order and remove exact duplicate strings. Distinct entries remain distinct; typed argument order and repeats do not change `target`. The typed arguments are retained for a suggested command."

**S2. §11 row, line 2883, third cell.**

*Current*: "| a pattern spelled as a label, and a folder inside the analysis root named like one | label grammar | each exits 2, refused by the Go command; no typed pattern records a label |"

*Proposed*: "| a pattern spelled as a label, and a folder inside the analysis root named like one | label grammar | each exits 2 with no result: a spelling without `...` is refused by the Go command, and one with `...` as a pattern that matches no package or, where its first element holds the `...`, is not anchored (§2.1); no typed pattern records a label |"

**S3. §11, one new row after line 2883, and the blank line at 2931 removed.**

*Proposed row*: "| a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode | target identity | exit 0; `vendor:` and the pattern below that directory where it starts above the root of the module whose path sorts first among those matched, otherwise that module's `module:` label, a nested `vendor` directory included; one label for one directory typed from the analysis root and from inside the member |"

<!-- END ADR-0012 PROPOSED TEXT -->

## ADR-0011's changed lines

The owner's patch replaces these lines of
`docs/decisions/ADR-0011-machine-local-paths-in-output.md`. Line numbers are
at `112802f`. Each block replaces the lines named. Each line is quoted
without its leading indentation, which the patch keeps.

**A1. Lines 500–502**, in *The folder part*.

*Current*: "`s...`. It is read from import paths, not directories, so it names no" / "folder of this machine, and spellings the Go command resolves to one" / "package give one label."

*Proposed*: "`s...`. It is read from import paths, not directories, so it names no" / "folder of this machine, and spellings the Go command resolves to one" / "package give one label. A `vendor:` label, ADR-0012's, is read from the" / "pattern below a workspace member's vendor directory, which the Go command" / "reads as an import-path pattern, and names no folder of this machine" / "either."

**A2. Lines 512–516**, in *The owning module*.

*Current*: "and a folder above two modules is refused by Go (R2). No pattern whose" / "packages belong to more than one module was found; were one to occur, the" / "label names the module whose path sorts first, and the other packages are" / "in `matched_packages`, which identity already carries. That fallback is an" / "inference with no measured case."

*Proposed*: "and a folder above two modules is refused by Go (R2). That holds outside" / "vendor mode. In vendor mode a pattern into a vendor directory can match" / "packages of more than one module, since vendoring strips each module's" / "`go.mod`: measured by ADR-0012, `../olib/vendor/example.com/dep/...`" / "matches packages of `example.com/dep` and `example.com/dep/sub`. The label" / "then names the module whose path sorts first, and the other packages are" / "in `matched_packages`, which identity already carries; where the pattern" / "starts above that module's root, the label is ADR-0012's `vendor:`."

**A3. Lines 565–566**, at the end of *The label is never taken for a typed
target*.

*Current*: "a configuration, each saying which it names. The form is shared on purpose: both name a place inside a" / "module without naming a folder on this machine."

*Proposed*: "a configuration, each saying which it names. The form is shared on purpose: a `module:` label and a" / "locator both name a place inside a module without naming a folder on this" / "machine. A `vendor:` label (ADR-0012) names an import-path pattern in a" / "vendor directory, above the module it matches, and shares no locator's form."

**A4. Line 3**, the status line, gains "; amended by ADR-0012" after its
existing text.

**A5. Line 295**, in D4's *Outside*.

*Current*: "for the standard library, `std:` and the package's import path."

*Proposed*: "for the standard library, `std:` and the package's import path; for a" / "`...` pattern that starts above the vendored module it matches, in a" / "workspace member's vendor directory, `vendor:` and the pattern below that" / "directory (ADR-0012)."

**A6. Lines 341–342**, in R1.

*Current*: "is always written. The label is not a path: it names a module and a folder" / "inside it, by names that are the same on every machine. The ground is the"

*Proposed*: "is always written. The label is not a path: it names a module and a folder" / "inside it, or, as ADR-0012's `vendor:` label, an import-path pattern in a" / "vendor directory, by names that are the same on every machine. The ground is the"

**A7. Line 547**, in *Vendor mode*.

*Current*: "path and module path as the Go command reports them; R3 names the case."

*Proposed*: "path and module path as the Go command reports them; R3 names the case." / "A `...` pattern that starts above the vendored module it matches, in a" / "member's vendor directory, is labelled `vendor:` and its pattern instead" / "(ADR-0012)."

The B5 table's *vendoring* row (line 625) stays true and is not changed. It
is about a target inside the root and an outside `replace` directory.

## Required fixtures

One run per case, as subtests of `cmd/depmag`'s
`TestOutsideTargetsAndTypedPathsFixture`, named `vendor01` to `vendor25`.
Each runs through the binary's run, on the layouts of *Measurements*, built
at run time under `T`, each in its own directory. Run 25 becomes case V6 and
is removed as a separate run. A case that changes a layout after vendoring
(V22's second member, V25's folder) has a layout of its own, so no other case
sees the change. Adding `olib2` changes `effective_context.workspace`, so
V22 cannot share **one**.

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
| V14 | split, `ws`, `../olib/vendor/example.com/dep/sub/...` | `module:example.com/dep:sub/...` | `./../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s`, `example.com/dep/sub/t` |
| V15 | splitonly, `ws`, `../olib/vendor/example.com/dep/sub/...` | `module:example.com/dep/sub:...` | `./../olib/vendor/example.com/dep/sub/...` | `example.com/dep/sub/s` |
| V16 | one, from `ws` (`../olib/vendor/example.com/dep/...`) and, with `GOWORK` set, from `olib/vendor/example.com` (`./dep/...`), `olib/vendor` (`./example.com/dep/...`) and `olib` (`./vendor/example.com/dep/...`) | as V6 from each | as V6 from each | as V6; the four documents byte-identical |
| V17 | one, from `ws` (`../olib/vendor/...`) and, with `GOWORK` set, from `olib/vendor` (`./...`) | as V1 from both | as V1 | as V1; the two documents byte-identical |
| V18 | subonly, from `ws` (`../olib/vendor/example.com/dep/...`) and, with `GOWORK` set, from `olib/vendor/example.com` (`./dep/...`) | as V12 from both | as V12 | as V12; the two documents byte-identical |
| V19 | one, from `ws` (`../olib/vendor/example.com/dep/q/vendor/...`) and, with `GOWORK` set, from `olib/vendor/example.com/dep/q` (`./vendor/...`) and `olib/vendor/example.com/dep` (`./q/vendor/...`) | as V8 from each | as V8 | as V8; the three documents byte-identical |
| V20 | vend, `ws`, `../vendor/olib/vendor/...`, then `../vendor/olib/vendor/example.com/dep/...` | `vendor:...`, then `module:example.com/dep:...` | `./../vendor/olib/vendor/...`, then `./../vendor/olib/vendor/example.com/dep/...` | `example.com/dep/p` each |
| V21 | onek, `ws`, `../lnk/vendor/...`, then `../olib/vendor/...` | `vendor:...`, then exit 2 with standard output empty and Go's "does not contain modules listed in go.work" on standard error | `./../lnk/vendor/...` | `example.com/dep/p` |
| V22 | one2, `ws`, `../olib/vendor/...` and `../olib2/vendor/...` in one invocation | `vendor:...` | two objects, `./../olib/vendor/...` then `./../olib2/vendor/...` | `example.com/dep/p` |
| V23 | one, `ws`, `../olib/VENDOR/example.com/dep/...`; skipped where `olib/VENDOR` cannot be opened, as on a case-sensitive file system | `module:example.com/olib:VENDOR/example.com/dep/...` | `./../olib/VENDOR/example.com/dep/...` | `example.com/olib/VENDOR/example.com/dep/p` |
| V24 | one, `ws`, each of `vendor:example.com/...`, `vendor:...`, `module:example.com/dep:...`, `module:example.com/dep:p/...` and `vendor:example.com/dep/p` | exit 2 each, standard output empty; standard error holds "matches no package" for the first, third and fourth, "unanchored wildcard" for the second, and Go's `invalid char ':'` for the fifth | — | — |
| V25 | a copy of one with a folder `ws/app/vendor:example.com` holding a package, made after vendoring; from `ws` `./app/vendor:example.com`, and from `ws/app` `./vendor:example.com` | exit 2 each, standard output empty, Go's `invalid char ':'` on standard error | — | — |

V1, V11 and V12 also check the surface screen. The `Target` section must be
exactly the label's line, then `    at ` followed by the relative path, then
the blank line.

The cases that reject each finding's likely wrong repairs. Where a wrong
repair's output is given, it is worked out by hand, not measured, unless it
is `cbe6ac3`'s:

| Finding | Cases | A wrong repair each case rejects |
|---|---|---|
| 1, ACQUISITION | V1, V11, V13 | `cbe6ac3`'s code, which labels `vendor/...` with a `module:` label (measured above) |
| 2, C1 | V8, V9, V20 | the last `vendor` element (`cbe6ac3`, measured: V8 gives `module:example.com/dep:...`); the first `vendor` element (V20 would give `vendor:olib/vendor/...` and V9 `vendor:...`) |
| 3, C2 | V16, V17, V18, V19 | the typed elements (`cbe6ac3`, measured: exit 2 on V16 to V18); the typed elements where they hold `vendor`, else the full directory (V19 would give `vendor:...`) |
| 4, F2/A1 | V2, V3, V4, V5, V12; V10 against V12; V14 against V15 | refusing a start above the module (`cbe6ac3`, measured: exit 2 on V2 to V4 and V12); the sorting-first module's folder part (alternative A; `cbe6ac3` gives V5 `module:example.com/dep:.../p`, measured); a string prefix for "at or below" (V4 would give V6's label); the first matched package's module for the module meant (V10 would give `vendor:example.com/dep/...`) |
| 5, run 25 | V6 with V7 and V8 | The fixture review of `cbe6ac3` found that run 25 alone does not separate the rule from two wrong repairs, and asked for V7 (relayed from that review's report). A rule that gives `...` to every vendored `...` pattern passes V6 and fails V7. A rule that takes the last `vendor` element fails V8. |

V21 pins "read as spelled" with a positive case. V23 pins the
case-sensitive comparison.

`internal/collect`'s `TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`
keeps its vendor unit case, and gains V1, V8 and V12 on fixed paths as
`renderTarget` inputs, with the member root given as the code takes it.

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
  - It tests the pattern's full directory, as spelled, against each
    workspace member's module root followed by the element `vendor`, byte
    for byte. It no longer tests the typed elements or takes any `vendor`
    element by position.
  - It takes the module meant from the matched packages' modules, sorted by
    module path.
  - It compares the start with the module path by whole elements.
  - It writes `vendor:` or `module:` as D1 and D2 say.
  - The member roots must come from what the Go command reports. Whether the
    loaded data already carries them, or one more `go list -m` or
    `go env GOWORK` read is needed, is the implementation's choice. Either
    way it adds no dependency and changes no module file.
- **The fixture.** Cases V1 to V25 above, replacing run 25.
- **The comments.** The comments the code review named false
  (`internal/collect/target.go:261–266` at `cbe6ac3`, "as the Go command
  reads a vendored directory") are rewritten to match.
- **D1** stays *Open* on the branch.

### The order of the patch, and what its final review checks

By the owner's order of 2026-11-28, no draft patch is applied before the
gate accepts the repaired branch. The draft patch prepared with this record
is not applied at any draft tip. After the repair round, the patch is
rebuilt against the repaired tip and checked with `git apply --check`. The
owner applies that patch on `main` once the gate accepts the branch. It:

- registers S3's row against the tests the repair round wrote, and rewrites
  the reading of the row S2 changes to name them, so `gapBudget` stays 0;
- records D1 as fixed;
- does not use the gap list.

The registry check sees only a test function's name: the entry names
`cmd/depmag:TestOutsideTargetsAndTypedPathsFixture`, and
`testRefProblems` (`internal/docs/matrix_test.go:829–866` at `cbe6ac3`)
checks only that this function exists. It does not see the subtests named
in the reading. So **the final review of the rebuilt patch must confirm that
every subtest the patch names exists at the repaired tip**, and that each
asserts what the reading says. A green registry check is not that
confirmation.

## Acceptance

Change to `Accepted` only after explicit human approval. The owner's patch,
rebuilt as above, carries it, as for ADR-0011:

- this record's status;
- S1 to S3 applied to the specification;
- A1 to A7 applied to ADR-0011;
- the README index row's status;
- S3's row registered in `internal/docs/matrix_test.go`, and the reading of
  S2's row rewritten;
- D1 recorded as fixed.

It is applied on `main` directly after the gate accepts the repaired branch.
