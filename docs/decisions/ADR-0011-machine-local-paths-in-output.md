# ADR-0011 — Which paths output may show, and how a target outside the analysis root is recorded

**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text; amended by ADR-0012 and, on 2026-12-18, by ADR-0013; **Amended:** 2026-12-22 by ADR-0014 (the section "Amended by ADR-0014"); **Amended:** 2026-12-24 by ADR-0015 (the section "Amended by ADR-0015")
**Date:** 2026-11-26, revised 2026-11-27 around the owner's decisions of 2026-11-26 and 2026-11-27

Resolves **O8** in `PENDING-DECISIONS.md` on acceptance. It amends sentences
of the Accepted ADR-0001 and ADR-0003 and proposes specification text; the
owner accepts this record and applies them. This record applies none of them.

Every citation in this record without another pin is at `7d939d4`, the
commit this record was drafted against, except those of
`docs/decisions/PENDING-DECISIONS.md`, which are at this record's own commit:
this branch adds O8's measurement paragraph of 2026-11-26 there and moves no
earlier line. Citations of the o8-identity assessment are of its report as
read on 2026-11-27, `o8-identity-report.md`, a scratch file outside the
repository, which the assessment's branch `candidate/o8-identity` produced at
`7d939d4` and did not commit; nothing in this record depends on it that is
not also measured or marked relayed here.

## The rulings

The owner's ruling on O8, 2026-11-25, quoted:

> Results never show your machine's folders. Error messages may. What you
> type comes back as you typed it, except targets, which are always shown
> relative.

The owner's decision of 2026-11-26 on a target outside the analysis root.
The proposal, in the owner's words:

> the information of external package MUST be retained (relative paths
> perhaps as done already) as it's relevant, however what is important for
> the comparisons of the result is the package itself, not where it resides.
>
> You can use a placeholder for external packages in the label in place of
> the full path like <esternal-package>/package, so they could still be
> compared as part of the label. Then somewhere else (not in the label), that
> place holder is resolved, so one know exactly where the external package
> resided.

The form put to the owner, which the owner answered "ok":

> - Outside code is labelled module:corp.example/dep:p, and that label is
>   part of what gets compared.
> - The relative path, for example ../../../../opt/lib, is always written
>   next to it, but not compared.
> - A result is always given, however deep the copy sits.

On today's refusal of a rendering that climbs to the filesystem root: "../../../../opt/lib is not a full address!". Asked whether to write the
relative path where it climbs to `/` as well, the owner chose to: "What
privacy has to do with a tool like depmag????". The ground, which the owner
ruled on 2026-11-26 "cannot be broken": "two checkouts of one repository at
different locations must remain comparable." (`spec/depmag_spec.md:161–162`).
These are relayed from the owner's brief for the revision committed as
`a6afc96`.

The owner's decision of 2026-11-27 on D33's cross-top-level case (R3). What
was put to the owner, verbatim:

> dare il risultato, ma con un nome diverso da quello che avresti usando
> l'indirizzo vero. Quindi quei due risultati non si possono confrontare tra
> loro.

That is, give the result, under a name other than the one the real address
would give, so that the two results cannot be compared with each other. The
owner answered "ok". Relayed from the owner's brief of 2026-11-27, applied
in the revision committed as `b8b1305`; the
English gloss is this record's.

This record turns the rulings into wording. It settles below every detail
they leave to wording and states each as settled here, so that acceptance
accepts it or sends it back. D33's cross-top-level case is the owner's
decision above; D5 and the rest of R1–R7 are settled readings that acceptance
confirms or reverses.

## Decision question

O8 asks
(`docs/decisions/PENDING-DECISIONS.md`, O8's opening paragraph):

- how far "An absolute path never appears in output, on any path, success or
  failure." reaches (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:215`);
- what §9.4's "the path appears only in diagnostics" does, read as a
  permission or as a limit (`spec/depmag_spec.md:2588` at `7d939d4`, "A `replace` target
  outside the analysis root is displayed without a path in canonical output;
  the path appears only in diagnostics.").

The 2026-11-25 ruling answers both: the rule reaches results and not error
messages, and §9.4's clause is a permission. A third question follows from
its "except targets", which §9.4 leaves open: "One question is not settled
here: a pattern that resolves outside the analysis root, for which §4.6's
withholding is unavailable because `target` is part of result identity
(§8.4)." (within `spec/depmag_spec.md:2590`). The 2026-11-26 decision answers
it.

## Context

The facts the rulings rest on, each with the line it is read from.

- **Paths DepMag finds are dropped at collection.** "`go list -json` reports
  Dir, Root, GoMod and Replace.Dir as absolute paths on this machine; they
  are dropped here and never travel further (spec §9.4)."
  (`internal/collect/collect.go:3–5`). §9.4 lists what canonical output
  excludes: "absolute package and module directories / GOROOT /
  module-cache paths / workspace absolute paths" (`spec/depmag_spec.md:2580–2583`).
- **A replace target outside the analysis root is shown without a path.**
  The sentence quoted above, `spec/depmag_spec.md:2588`; measured on both
  HOME runs as `[replace -> a directory outside the analysis root]` and
  `"path_withheld": true` (the first O8 measurements table, at `7129a06`).
- **A configuration is named by locator, and one outside the analysis root
  by digest.** "--config:<relative path, or the digest when outside the
  analysis root>" (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`).
  A module's configuration is named `module:example.com/app:.depmag.json`
  (`spec/depmag_spec.md:1122`).
  *Note added by the commit that applies the owner's decisions of 2026-12-19
  on DEFECTS.md D29.* The digest names a file DepMag has read. One outside
  the analysis root that DepMag has not read, because a conflict with a
  discovered candidate is reported first, or cannot read, is named by the
  file name typed after `--config`, as ADR-0001's amendment on those
  decisions states. This bullet, and the boundary "a configuration outside
  the root is named by digest" under *Required fixtures*, hold for a file
  DepMag has read.
- **Targets are re-based, and one outside the root keeps its climb.** "An
  absolute pattern never reaches `target`." (within `spec/depmag_spec.md:2590`).
  Outside the root the rendering keeps a leading `..`: `surface ../wsout/lib`
  from `ws` records "`Target` `./../wsout/lib`"
  (`docs/decisions/PENDING-DECISIONS.md:#`, a run made with a binary built
from `33c0533`).
- **Today's rendering differs between copies.** The o8-identity assessment
  measured at `7d939d4`, typed in two copies of one fixture two folders
  apart: "`./../../../gomodcache/corp.example/dep@v1.0.0/p`" in one and
  "`./../../../../../gomodcache/…`" in the other, the rest "identical"
  (`o8-identity-report.md:118`), and so for an absolute `replace` directory and
  an absolute workspace member (`:121`, `:123`). Relayed.
- **Today a rendering that climbs to `/` is refused.** "a pattern whose only
  common ancestor with the analysis root is `/` is refused" (within
  `spec/depmag_spec.md:2590`); the check is `climbsToFilesystemRoot`
  (`internal/collect/target.go:189–214`), which reads such a rendering as one
  that "names its directory from the filesystem root down, an absolute path
  spelled relatively" (`:190–192`).
- **A suggested command is built from what was typed.** "Not Result.Target:
  an absolute pattern there is rendered against the" (`internal/report/command.go:77`).
- **A failed load produces no result.** "So on a non-zero exit DepMag reads
  none of the records `go list` printed on standard output, and exits 2 with
  no result." (`spec/depmag_spec.md:2407–2409`). The runs the first O8
  measurement paragraph records and the runs of O8's paragraph of 2026-11-26
  wrote nothing to standard output where they exited 2: "Every exit-2 run
  wrote nothing to standard output." (`docs/decisions/PENDING-DECISIONS.md:#`)
  and "every exit-2 run nothing to standard output"
  (`docs/decisions/PENDING-DECISIONS.md:#`). So did every exit-2 run
  of this record's measurements, below.
- **Error messages carry paths today.** The first O8 table records, at
  `7129a06`, DepMag's own refusals wrapping an OS error
  (`reading alt.mod named in GOFLAGS: open <abs>/m/cmd/app/alt.mod`), the Go
  command's load errors (`stat <abs>/tt/nope.go`, `WORK=<gotmp>/go-build<n>`,
  `<GOROOT>/src/nosuchstd/pkg`), and DepMag's echo of a typed absolute
  pattern (`target matches no package: <abs>/m/nosuch/...`).
- **Typed text already comes back in a result.** At `33c0533`
  (`docs/decisions/PENDING-DECISIONS.md:2012–2014`): a configuration pattern
  `<abs>/cfgabs` under `declared_rules` and `findings.unmatched_rules`; a tag
  `tags: [<abs>/tagx]` and `"tags": ["<abs>/tagx"]`; a declared toolchain
  `"declared_toolchain": "go1.27.1-<abs>/tcx"`; each whole.
- **Typed text reaches a suggested command.** Measured at `7d939d4`
  (O8's paragraph of 2026-11-26): `who --tags=<abs>/tagx` prints, in its
  result, `depmag impact --goos=darwin --goarch=arm64 --cgo=1
  --tags=<abs>/tagx --tests=exclude ./cmd/app example.com/dep`; `impact`'s
  refusal prints the same command in its error message; `GOFLAGS=-tags=<abs>/tagx`
  gives byte-identical output. The source: "argv = append(argv,
  r.Context.Flags().Args()...)" (`internal/report/command.go:86`), whose
  flags are `goos`, `goarch`, `cgo`, `tags` and `tests`
  (`internal/buildctx/buildctx.go:413`). A declared toolchain reaches the
  build-context block and the document, and no command. The one
  path-shaped `toolchain` line measured in a go.mod was refused by the Go
  command before any record was read; that the spelling is the cause is an
  inference, as that paragraph says.
- **The completion criterion.** "no machine-local path or secret enters
  output or committed configuration;" (`GOVERNANCE.md:#`), read by the
  owner on 2026-10-07 "as excepting a filed or ruled path"
  (`docs/decisions/PENDING-DECISIONS.md:#`, "the owner's ruling of 2026-10-07, which reads `GOVERNANCE.md`'s completion criterion as excepting a filed or ruled path"); `DEFECTS.md` D43
  records that reading and its grounds.

### Measurements of 2026-11-27

Binary built from `7d939d4` (`vcs.revision=7d939d4a7e2c8b19f0d4fddcced72f679cea71d6`,
`vcs.modified=false`), go1.27.1 darwin/arm64. Every command was run twice by
O8's method (`docs/decisions/PENDING-DECISIONS.md:#`, "with HOME an empty directory inside the scratch tree, `GOCACHE`, `GOMODCACHE` and `GOENV` set to the values `go env` gave before"): once with the
real HOME, once with HOME an empty directory and `GOCACHE`, `GOMODCACHE` and
`GOENV` at the values `go env` gave, with `GOPROXY=off`, `GONOPROXY=none`,
`GOSUMDB=off`, `GOTOOLCHAIN=local`. The two runs of each command gave
byte-identical standard output and standard error, compared with `shasum`.
Every exit-0 run wrote nothing to standard error; every exit-2 run wrote
nothing to standard output. `<W>` is a scratch tree under the home directory
holding the module `example.com/o8r` at `<W>/root`, with `replace
example.com/rdep => ../rdep`, `<W>/L` a symbolic link to `<W>/rdep`, a link
`<W>/groot` to GOROOT, and a copy of `root/go.mod` at `<W>/alt.mod`; `<W>/root2`
is a module replacing `example.com/far` by an absolute directory under
`/private/tmp`, whose only common ancestor with `<W>/root2` is `/`; `<X>/wsabs`,
under `/private/tmp`, holds a go.work whose `use` names its member
`<X>/wsabs/app` by its `/private/tmp` path, and `<XT>` is the same directory
spelled through `/tmp`, a symbolic link to `private/tmp`.

| From | Command | Exit | What it gives |
|---|---|---|---|
| `<W>/root` | `surface --json ../rdep/x`, and without `--json` | 0 | `target` `["./../rdep/x"]`; screen `Target` / `./../rdep/x` |
| `<W>/root` | `surface --json ../L/x`, and `<W>/L/x` typed whole | 0 | `["./../L/x"]` both: a replace directory reached through a link |
| `<W>/root` | `surface --json ./cmd/app ../groot/src/errors` | 0 | `["./../groot/src/errors", "./cmd/app"]`: a GOROOT folder through a link |
| `<W>/root` | `surface --json ./cmd/app <GOROOT>/src/errors`, GOROOT under `/opt` | 2 | `target pattern 2 would be recorded as a path from the filesystem root, which output never carries; no result is recorded` |
| `<W>/root2` | `surface --json` with `<X>/far/f`, and with `<XT>/far/f` | 2 | the same refusal, `pattern 1`; `surface --json ./cmd/app` exits 0 |
| `<XT>/wsabs` | `surface --json <X>/wsabs/app/...` | 2 | the same refusal: D33's cross-top-level case |
| `<XT>/wsabs` | `surface --json ./app/...` | 2 | Go: `directory prefix app does not contain modules listed in go.work or their selected dependencies` |
| `<X>/wsabs` | `surface --json ./app/...` | 0 | `["./app/..."]` |
| `<W>/root` | `surface module:example.com/rdep:x` | 2 | Go: `malformed import path "module:example.com/rdep:x": invalid char ':'` |
| `<W>/root` | `surface --json ./module:example.com/dep:p`, a folder with a package | 2 | Go: `malformed import path "example.com/o8r/module:example.com/dep:p": invalid char ':'` |
| `<W>/root` | `GOFLAGS=-modfile=<W>/alt.mod surface --json ./cmd/app`, and without `--json` | 0 | `"modfile": {"rel_path": null, "digest": …}`; screen `modfile:  (2c487dafeb1f9b29)`; `<W>` and the home directory in neither |

Also read on 2026-11-27: `go list` reports `errors`, `cmd/go` and
`vendor/golang.org/x/net/http/httpguts` with `Standard` true and no module,
and GOROOT's `src/go.mod` declares `module std`. Not measured here, and
relayed from the assessment where it rests on them: two module-cache
versions of one module, a cache inside the analysis root, and `impact`'s
refusal naming an outside target (each marked below).

## Minimal counterexample or motivating case

Two copies of one repository, one at `<a>/proj` and one at
`<a>/x/y/proj`, each with `replace corp.example/dep => <a>/fixed/dep`:

```text
surface <a>/fixed/dep/p      from <a>/proj        target ./../fixed/dep/p
surface <a>/fixed/dep/p      from <a>/x/y/proj    target ./../../../fixed/dep/p
```

One analysis, two identities, against §2.2, though the ruling's "always
shown relative" is met by both. And a copy whose only common ancestor with
the replaced directory is `/` gets no result at all. The decision keeps the
relative path and moves it out of what is compared.

## Decision

D1 to D6 are settled here under the owner's rulings and decisions; R1 to R7
are the advisor's readings, settled here, R3's D33 case apart, which the owner
decided.

**D1. A result and an error message.** A *result* is what a run that exits
0 prints on standard output: the screen, or the document under `--json`,
with every suggested command in it. An *error message* is anything DepMag
writes to standard error, which is all that a run exiting 2 prints (§9's
"exits 2 with no result"). The ruling's "results" is the first and its
"error messages" the second. A refusal that follows a completed analysis,
such as `impact` on a subject that is not a direct root, exits 2 and is an
error message.

**D2. Your machine's folders.** Any path DepMag finds on disk or resolves to
a file or directory: package and module directories, GOROOT, the module
cache, the build cache and the Go command's work directory, a `replace`
target, the location of a configuration file, of a `-modfile` or of an
`-overlay`, the analysis root, the working directory, the home directory,
and a version-control repository's root. Whoever wrote the path, a value
DepMag resolves is one of these: `--config`, a `replace` directive and a
`GOFLAGS` `-modfile` or `-overlay` are typed and are still paths.

- In a result such a path is never shown absolutely. Inside the analysis
  root it may be shown relative to it, as §9.4 and §2.2.1 already provide
  for a `replace` target, a configuration and a `-modfile` or `-overlay`, and
  as §9.4 provides for a target. Outside the root it is shown only as a
  target, by the ruling's "except targets": as the relative path written
  beside the label of a target outside the root (D4), and as a suggested
  command's target, written relative to the directory it was typed in
  (D30). Everywhere else outside the root it is not shown: a `replace` target is shown without a path, a
  configuration by its digest, and a `-modfile` or `-overlay` file by its
  digest with `rel_path` null. That supplies the premise `DEFECTS.md` D27
  reports no sentence states for the last.
- In an error message such a path may be shown: whole, under the home
  directory as `~/…`, or rewritten by DepMag's sanitizer. The sanitizer is
  permitted and not required. No rule obliges it to rewrite a path, and
  none forbids the rewrites it makes today.
- Whether a rewrite leaves the message true is not a question of which paths
  may appear, and this record does not decide it: `DEFECTS.md` D34's
  `/private.`, and the module path rewritten to `"."` in O8's measurements of
  `33c0533` (the `modabs` rows), are questions of a message's truth.

**D3. What you type.** A value DepMag does not treat as a path: a build tag,
from `--tags` or from `GOFLAGS`; a configuration pattern; a toolchain name,
as a go.mod or go.work declares it; and a subject operand. It comes back with
its bytes unchanged, in a result and in a suggested command, whatever it
spells, an absolute path included. Where a value is one of a set, the set
keeps the order the record gives it: tags are recorded sorted, and each tag
keeps its bytes.

**D4. Targets.** A pattern that is not a filesystem path, an import path such
as `corp.example/dep/p`, passes through unchanged, as today, wherever its code
lies (R7). A filesystem-path pattern is rendered against the analysis root as
§9.4 renders it today: `./` followed by its path relative to the analysis
root, read lexically, as spelled. Then:

- *Inside.* A rendering whose first element after `./` is not `..` lies
  inside the analysis root and is the `target` entry, unchanged from today.
  A suggested command's target stays relative to the directory it was typed
  in (D30), wherever the command is printed.
- *Outside.* A rendering whose first element after `./` is `..` lies outside
  it. Its `target` entry is a *label*: `module:`, the module path, `:`, and
  the pattern's folder inside that module, as in `module:corp.example/dep:p`;
  for the standard library, `std:` and the package's import path; for a
  `...` pattern in a workspace member's vendor directory, in vendor mode,
  whose path there, read lexically, does not lie at or below the path of the module whose path
  sorts first among the modules of the packages it matches, `vendor:` and
  that path (ADR-0012).
  The label is part of result identity, as `target` is. The rendering itself,
  the *relative path*, is written beside the label in the document and on
  the screen, and is not part of identity.
- *However far it climbs.* The relative path is written where it climbs to
  `/` too, and then spells the directory from the filesystem root after its
  `..` elements. No pattern is refused for lying outside the analysis root,
  D33's cross-top-level case included (R3). ADR-0012 refuses a `...` pattern
  into a workspace member's vendor directory, in vendor mode, that holds, at
  or below it, itself included, another workspace member's root, for that
  layout and not for lying outside the root.

The folder part and the other details are settled under *Settled under the
decision*, below.

**D5. A typed pattern quoted in an error message.** DepMag's echo of the Go
command's arguments (`go list -pgo=off -deps -json <abs>/m/...: …`) and its
no-match message (`target matches no package: <abs>/m/nosuch/...`) quote the
pattern as typed, before any target is rendered. They are error messages
showing a folder, which the ruling permits, and not a target in D4's sense.
D4's "targets" are the recorded `target` and a suggested command's target.
The ground is the ruling's own structure: "except targets" qualifies "What
you type comes back as you typed it", which governs where typed text comes
back, a result and a suggested command (D3), while an error message is
governed by "Error messages may". The owner's brief for the first draft
(relayed) glosses "targets" the same way, as `target` and the suggested
command (D30). Read the other way, as every appearance of a typed pattern
anywhere, two measured messages would become defects. Acceptance confirms
this reading or reverses it.

**D6. What changes, and what stays.** The decision needs an implementation:
the label, the relative path beside it in the document and on three screens,
and the removal of the refusal for outside code. It is assigned to the next
candidate under *Implementation notes*. Everything else stays: every
result measured under O8 meets D2 and D3 already, every error message
measured meets D2 by permission, and every suggested command meets D3 and
D4. The tests that hold error messages free of a path stay, and pin
behaviour the ruling permits rather than requires: they are listed under
*Required fixtures*.

### The advisor's readings

These are not owner rulings. Each is settled here, so that acceptance
confirms or reverses it, except R3's D33 case, which the owner decided on
2026-11-27.

**R1. How the decision fits the 2026-11-25 ruling.** "…except targets, which
are always shown relative" refers to the relative path beside the label: it
is the target as the ruling shows it, relative to the analysis root, and it
is always written. The label is not a path: it names a module and a folder
inside it, or, as ADR-0012's `vendor:` label, a pattern below a vendor
directory, by names that are the same on every machine. The ground is the
owner's "relative paths perhaps as done already". The objection, which the
assessment states and this record records: for outside code the relative
path "differs between copies in 4 of 6 cases, matching only where the code
moves with the project [rev]. That is against "Results never show your
machine's folders"" (`o8-identity-report.md:63`). This record reads the
ruling's "except targets" as the exception that admits it, and says so in
the completion criterion below.

**R2. No refusal of DepMag's own for an outside target, but one.** DepMag
adds no refusal for a target outside the analysis root, but ADR-0012's for a
`...` pattern into a workspace member's vendor directory, in vendor mode,
that holds, at or below it, itself included, another workspace member's
root. That one is a trade made openly, by the owner's ruling 4 (ADR-0012):
a pattern in that layout that exits 0 today becomes an error. “Today” is
`cbe6ac3`, the unreleased candidate, and this record's accepted rule:
`../olib/vendor/example.com/dep/...` in ADR-0012's layout **aaa** exits 0
in both `go.work` orders at `cbe6ac3`. No released version gave such a
pattern a result, so no released command breaks. Otherwise no command that works
today becomes an error, and DepMag's own refusals measured above become
results. Go's own refusals stay, as the assessment measured them: "wrong case;
non-selected version; `...` in cache; folder above two members; folder in no
module; link to a member | refused by Go" (`o8-identity-report.md:46`),
relayed. The owner did not state the no-refusal rule. Outside ADR-0012's layout it follows D30's reason for not
refusing absolute targets: "turning a working invocation into an error to
save one unexported field is not a trade to make."
(`docs/implementation/DEFECTS.md:10464–10465` at `7d939d4`). It is the costly part of the
code: "A real version also needs [I][rev]: link spellings (B5), outside
no-module packages" (`o8-identity-report.md:81`).

**R3. Two-label cases.**

- *D33's cross-top-level case: the owner's decision of 2026-11-27.*
  Today the refusal turns it into "an error rather than a second identity"
  (`docs/implementation/DEFECTS.md:7848–7849` at `7d939d4`). Measured above:
  from `<XT>/wsabs`, `<X>/wsabs/app/...` exits 2 with the refusal, and from
  `<X>/wsabs`, `./app/...` records `./app/...`. Under the decision the first
  lies outside (its rendering starts with `..`) and is labelled
  `module:example.com/app:...` (expected, not measured), beside the real
  spelling's `./app/...`: two results for one analysis, which cannot be
  compared with each other, as the owner was told. D33's ruling of the
  cross-top-level case is reversed.

  The ground is not the owner's "A result is always given, however deep the
  copy sits." (above): that is about how deep a copy sits, and D33's case is
  about how a directory is spelled. It is:
  - it treats the case as R3 already treats the same shape within one
    top-level directory, the first exception below, which gives a second
    label too;
  - keeping the error would need a check through symbolic links that D33's
    ruling excluded: "Ruled: the lexical reading"
    (`docs/implementation/DEFECTS.md:7825` at `7d939d4`).

  Keeping the error for that case alone is a rejected alternative
  (*Alternatives considered*, H).
- *The other cases, remaining exceptions.* Each exists today in another
  form, and the decision does not make it worse:
  - "an inside member labelled outside, a second identity"
    (`o8-identity-report.md:55`): a member inside the root, typed by its real
    path under a root spelled through a link within one top-level directory,
    renders today as `./../../real/ws/app/...`
    (`internal/collect/rebase_test.go:317`), a second identity; under the
    decision it is labelled `module:example.com/app:...`, still a second
    identity.
  - code inside one copy's analysis root and outside the other's: inside, it
    keeps its rendering, and outside it is labelled. Examples, not a complete
    list: a module cache inside the root, `./.modcache/…@v1.0.0/p`, where "it
    splits from the outside form" (`o8-identity-report.md:54`), relayed;
    GOROOT, inferred and not measured; a `replace` directory, as measured by the semantic re-check of
    `2f26fde` (relayed: two identical copies `c1/ws` and `c2/x/y/ws` replacing
    `example.com/sdep` by `c1`'s directory record `./sdep/x` from `c1` and
    `./../../../../c1/ws/sdep/x` from `c2`, which becomes a label); and a
    go.work member listed by an absolute path, inferred and not measured.

  - vendor mode, found by the semantic review of `35f81dc` (relayed): an
    outside `replace` directory typed as a target in a module with a
    `vendor/` directory records `./../rdep/x` today, while the package is
    loaded from `vendor/`; under the decision it is labelled
    `module:example.com/rdep:x`, while the same package typed as
    `./vendor/example.com/rdep/x` is inside the root and keeps that rendering,
    a second identity, as today's two renderings are. Its relative path names
    the directory typed, not the vendored copy that was analysed.
  - a link inside an outside module, which gives the package a second import
    path and so a second label (*Settled under the decision*, the link
    bullet).

  The precedent is D33's ruling, "is answered in most cases and not in one,
  which is a standing cost." (`docs/implementation/DEFECTS.md:7844–7845` at
  `7d939d4`).

So §2.2's promise, "two checkouts of one repository at different locations
must remain comparable." (`spec/depmag_spec.md:161–162`), now has named
exceptions, each of which gives one analysis two `target` entries: D33's
cross-top-level case; a member inside the root typed by its real path under a
linked root; code inside one copy's analysis root and outside the other's,
such as a module cache, GOROOT, a `replace` directory or a go.work member
listed by an absolute path; vendor mode; and a link inside an outside module.
These are the cases found, not a proof that no other exists.

**R4. Release row 12.** The code change is required before the tag: option
A, "Meet the requirement before release."
(`docs/implementation/FIRST-RELEASE-SCOPE.md:#`), as rows 10 and 11 read
"Required before the tag".

**R5. A `replace` directory outside the root, typed as a target.** Its
relative path is written beside its label, by the ruling's "except targets",
although the module's own record and line withhold it: "A `replace` target
outside the analysis root is displayed without a path in canonical output"
(`spec/depmag_spec.md:2588`). It is so today in the document: ""path_withheld": true beside
"target":["./../rdep"]" (`o8-identity-report.md:26`), and measured above,
`surface --json ../rdep/x` records `target` `["./../rdep/x"]` beside the
module's `"path_withheld": true`. The screen has no line to withhold it on:
typed as a target, the module owns a matched package and is first-party,
`decided_by` `target`, and only an unclassified `local` module's line reads
`[replace -> a directory outside the analysis root]` (as *The fixture* says);
the measured screen of `surface ../rdep/x` names the module on no line. The
decision keeps the document half; N1 states it.

**R6. No module, or no relative path.**

- Outside code in no module, which §4.3.1 keeps ("A no-module package
  **among** the matched packages of an otherwise valid anchored target is
  neither an error nor filtered out.", `spec/depmag_spec.md:794–795`), gets a
  label built only from names that are the same on every machine. The only
  no-module code a folder pattern reaches is the standard library: Go
  refuses a folder in no module (R2), and reports GOROOT's packages with no
  module (measured above). It is labelled `std:` followed by the import path
  the Go command gives it, which is its folder below GOROOT's `src`:
  `std:errors`, `std:cmd/go`, through a link to GOROOT too. No `std:` label
  ends in `...`: the Go command refuses a `...` folder pattern below GOROOT's
  `src`, "outside module root" (the semantic review of `35f81dc`, relayed).
- Where no relative path exists, "A pattern filepath.Rel cannot render (on
  Windows, another volume) is an error" today
  (`internal/collect/target.go:139–140`). Under the decision the label and
  the result are given, and no relative path is written: `null` in the
  document, and a line saying so on the screen.

**R7. Accepted consequences of "the package itself, not where it resides".**
They hold for code outside the analysis root, which is labelled. Each of
these, distinct today, gets one label, except the last, which stays two:

- "different folders replacing one module | distinct labels | collision"
  (`o8-identity-report.md:47`);
- "cache v1.0.0 vs v1.1.0; cache vs local replace | distinct | collision"
  (`:48`), relayed; only `modules[].version` or the graph tells them apart;
- a module replacement, labelled by the name the build uses: "module
  replacement `example.com/alias => corp.example/dep v1.1.0` | — | named
  `example.com/alias`" (`:50`);
- and one split stays: "folder vs package-name spelling | split | split
  stays" (`:51`): `module:corp.example/dep:p` typed as a folder and
  `corp.example/dep/p` typed as an import path are two identities.

Identity already carries no version: "across other documents it can name
different versions, and each document's module record gives its version."
(`spec/depmag_spec.md:2334–2335`).

### Settled under the decision

- **The folder part.** The pattern written as an import path within its
  module, with the module path and the `/` after it removed. For a pattern
  naming one directory that is the import path the Go command gives the
  package it matched; for a `...` pattern, the import path of the directory
  before its first element containing `...`, followed by the rest of the
  pattern. So the module's own folder is `.`, `module:corp.example/dep:.`; a
  folder below it `p`; a `...` pattern at the module's own folder `...`,
  `module:corp.example/dep:...`, and below it `p/...`; and `s...` stays
  `s...`. It is read from import paths, not directories, so it names no
  folder of this machine, and spellings the Go command resolves to one
  package give one label. For a `...` pattern into a workspace member's
  vendor directory, in vendor mode, ADR-0012 reads the folder part instead from the
  pattern's path below that directory, lexically, and a `vendor:` label is
  that pattern below the directory; neither names a folder of this machine.
- **What counts as outside.** As today: a rendering whose first element after
  `./` is `..`, read lexically. Nothing else changes category; a module
  cache, GOROOT or a `replace` directory inside the root is inside.
- **The owning module.** The module the Go command reports for the packages
  the pattern matched. A directory pattern matches within one module: the Go
  command's walk ignores "other modules found in subdirectories"
  (go1.27.1 `src/cmd/go/internal/search/search.go:387–393`), so `../olib/...`
  does not match a nested module `../olib/sub` even where it is a workspace
  member (measured by the semantic and fixture reviews of `35f81dc`, relayed),
  and a folder above two modules is refused by Go (R2). That holds outside
  vendor mode. In vendor mode a pattern into a vendor directory can match
  packages of more than one module, since vendoring strips each module's
  `go.mod`: measured by ADR-0012, `../olib/vendor/example.com/dep/...`
  matches packages of `example.com/dep` and `example.com/dep/sub`. The label
  then names the module whose path sorts first, and the other packages are
  in `matched_packages`, which identity already carries; where the pattern's
  path below the vendor directory, read lexically, does not lie at or below
  that module's path, the label is ADR-0012's `vendor:`.
- **A folder reached through a symbolic link.** It exits 0 today, measured
  above for a `replace` directory and for GOROOT, and relayed for the cache
  (`o8-identity-report.md:53`); the prototype refused it, comparing
  directories. Under R2 it exits 0, and since the folder part is read from
  import paths, spellings the Go command resolves to one package give one
  label: `<W>/L/x` and `../rdep/x` both match `example.com/rdep/x` and give
  `module:example.com/rdep:x`. A link inside an outside module does not: the
  Go command gives the package a second import path, and so a second label.
  Measured by the re-check of `ba180d8` (relayed): with `aa/lnk2` a link to
  `aa/x` in a module replaced by `../aa`, `surface --json ../aa/lnk2 ../aa/x`
  exits 0 with `matched_packages` `["example.com/aa/lnk2","example.com/aa/x"]`,
  so under the decision one directory records `module:example.com/aa:lnk2`
  and `module:example.com/aa:x`. Changing the rule would not remove that
  split: `matched_packages` is part of identity as well ("A result's identity
  is its `target`, `effective_context`, `matched_packages`,",
  `spec/depmag_spec.md:2218`) and would still differ. Inside the root the same
  link already gives two results today, since "Paths are read as spelled, not
  through symbolic links" (within `spec/depmag_spec.md:2590`). R3 names it. A
  link inside an outside module that points out of it is labelled by the
  import path the Go command gives the package, as its rendering exits 0
  today with that import path (the semantic review of `35f81dc`, relayed). The relative path is the
  lexical rendering, so it shows the spelling typed. Nothing here reads a
  path through links; D33's lexical ruling decides inside and outside and is
  untouched.
- **The label for no-module code.** `std:` and the package's import path
  (R6).
- **A module replaced under another module's name.** The label names the
  module path the build uses, `example.com/alias`, not its replacement's
  (R7), and not a path read from the cache's directory name.
- **Vendor mode.** A package loaded from `vendor/` is labelled by its import
  path and module path as the Go command reports them; R3 names the case.
  A `...` pattern in a member's vendor directory, in vendor mode, whose path
  there, read lexically, does not lie at or below the path of the module whose path
  sorts first among the modules of the packages it matches is labelled
  `vendor:` and that path instead, and one in a vendor directory holding,
  at or below it, another workspace member's root is refused (ADR-0012).
- **Upper case.** It is kept as written: `module:corp.example/Dep:p`, distinct
  from `module:corp.example/dep:p`; the cache's `!dep` escaping is not in the
  label (`o8-identity-report.md:45`, relayed).
- **The label is never taken for a typed target.** A folder target inside
  the root is recorded with its `./`; a pattern spelled as a label with
  `...` matches no package or is not anchored, and DepMag refuses it
  (ADR-0012); any other pattern typed as an import path is checked by the
  Go command, whose `module.CheckImportPath` allows "ASCII
  letters, ASCII digits, and limited ASCII punctuation: - . _ and ~." and `+`
  (`x/mod/module/module.go:244`, `:270`, read through
  `cmd/go/internal/modload/import.go:296`, relayed from the owner's brief),
  and no `:`. Measured above: `surface module:example.com/rdep:x` and a folder
  `./module:example.com/dep:p` holding a package both exit 2 with Go's
  `invalid char ':'`, so no typed pattern and no inside folder records a
  label-shaped entry. A test must pin this; it is fixture run 15. On the
  screen a label and §4.6's locator `module:example.com/app:.depmag.json` have
  the same form and are told apart by their line, not their bytes: a label
  appears under `Target` and in sentences and error messages that name the
  target, a locator in a configuration line and in error messages that name
  a configuration, each saying which it names. The form is shared on purpose: a `module:` label and a
  locator both name a place inside a module without naming a folder on this
  machine. A `vendor:` label (ADR-0012) names a pattern below a vendor
  directory whose path there, read lexically, does not lie at or below the
  path of the module whose path sorts first among the modules of the
  packages it matches, and shares no locator's form.
- **Where the relative path goes.**
  - *Document.* A new envelope field, `target_locations`: a list with one
    object per distinct pair of label and relative path, `{"target": <the
    label>, "relative_path": <the rendering, "./" included, or null>}`,
    sorted by `target` and then `relative_path`, `null` first. It is `[]`
    where no `target` entry is a label. It is not part of identity. It keeps
    the rendering's leading `./`, as `target` does, unlike `rel_dir`.
  - *Screen.* Under `Target`, the label's line, then, indented two more
    spaces, one line per relative path the label has, in `target_locations`'
    order: `at ./../rdep/x`, or `at no path relative to the analysis root`
    where none exists, on all three screens. Two spellings in one invocation
    of a folder outside the analysis root that the Go command resolves to one
    package give one label, with one object and one `at` line per distinct
    relative path: two for `T/lnk` and `T/fixed/fixdep` (fixture run 17), one
    for an absolute and a relative spelling that render alike. A link inside a
    module gives a second label instead (fixture run 22). A spelling inside
    the root is not labelled, so in vendor mode `../rdep/x` and
    `./vendor/example.com/rdep/x` give two `target` entries (R3).
  - *`schema_version`.* Stays 1. The field is added as `producer` was: "A
    version-1 document without `producer` has the earlier shape of version 1
    and is not malformed" (`spec/depmag_spec.md:2229–2230` at `7d939d4`), and N7 states the
    same for `target_locations`. The label is a new value form in `target`,
    which the `producer` precedent does not cover: "The `producer` precedent
    covers an added field, but not a new grammar for `target`"
    (`o8-identity-report.md:27`). This record takes that cost rather than
    raise the version, because the readers in this repository refuse any
    other version (`internal/scopecheck/compare.go:84`,
    `internal/corpusownership/document.go:122`,
    `internal/corpusreport/evidence.go:580`) and corpus targets lie inside the
    root (`o8-identity-report.md:30`, relayed), where nothing changes. Raising
    it to 2 is the alternative, at the cost of those readers.
    Acceptance confirms this reading or reverses it.
- **Error messages that name a target.** They name it as `target` records
  it: the label, as "…not a direct root for ./../rdep/sub." becomes the same
  sentence with the label (`o8-identity-report.md:34`, relayed). They may
  add the relative path, which an error message may show (D2); nothing
  requires it.
- **Suggested commands.** Built from the typed arguments, "Not
  Result.Target" (`internal/report/command.go:77`), and unchanged: a command
  never carries a label.
- **The assessment's table B5**, case by case (`o8-identity-report.md:44–57`;
  its "Placeholder" column is the prototype's, not this decision's):

| B5 case | Today | Under the decision |
|---|---|---|
| module cache at different depth | split | one label, `module:corp.example/dep:p`; relative paths differ |
| upper-case `corp.example/Dep` | `!dep` in the rendering | `module:corp.example/Dep:p`, distinct |
| wrong case; non-selected version; `...` in cache; folder above two members; folder in no module; link to a member | refused by Go | refused by Go, unchanged |
| different folders replacing one module | distinct | one label (R7) |
| cache v1.0.0 vs v1.1.0; cache vs local replace | distinct | one label (R7); `modules[].version` differs |
| different code at the same relative place; package-name spelling | one rendering already | outside the analysis root, one label, unchanged |
| module replacement `example.com/alias => corp.example/dep` | — | `module:example.com/alias:p` |
| folder vs package-name spelling | split | split stays (R7) |
| nested module, outside member `/...` | one module | the nested module's own label when its folder is typed; its parent's folder with `...` matches only the parent's packages and takes the parent's label |
| replace or cache folder typed through another link spelling | exit 0 | exit 0, the same label as the plain spelling where the Go command resolves both to one package; a link inside the module gives a second label (R3) |
| module cache inside the root | `./.modcache/…@v1.0.0/p` | unchanged, inside; splits from the outside label, as any code inside one copy's root and outside the other's does (R3) |
| member inside the root, typed by real path under a linked root | `./../../real/…` | labelled, still a second identity (R3) |
| copy where the climb reaches `/` | refused | a result, with the relative path written; D33's cross-top-level case included, a second label (R3) |
| vendoring | inside the root | unchanged for a target inside the root; an outside `replace` directory typed in vendor mode is labelled, a second identity beside `./vendor/…` (R3) |

### The completion criterion

`GOVERNANCE.md:#` ("no machine-local path or secret enters output or committed configuration") is unchanged. Under the owner's reading of 2026-10-07,
that it excepts "a filed or ruled path", the rulings are rulings, and they
reach every path D2 permits in an error message, every typed value D3
returns, a suggested command's target, and the relative path written beside
an outside target's label. That last is a ruled path, and it is machine-local: it differs from machine to
machine and from copy to copy, and where it climbs to `/` it spells the
directory's full path from the filesystem root, `..` elements first. A
candidate whose output carries only those meets the criterion without
filing anything. A path DepMag found that reaches a result anywhere else is a
defect under D2, and the reading still excepts it for completion once filed,
as before. The criterion's other half, committed configuration, is not
output, and the rulings do not reach it: committed records keep writing
such paths as `<abs>`.

What `DEFECTS.md` D43 should then say, for the next candidate, proposed and
not applied here:

> *O8 answered, 2026-11-25 and 2026-11-26 (ADR-0011).* ADR-0001's rule
> reaches results, not error messages. The paths this ruling passed through
> — `WORK=…`, repository roots, `-buildvcs=true`'s `main package is in
> repository …`, and D26's `stat <abs>/nope.go` — are permitted in an error
> message, so the candidate that fixed D31 is not in breach and this ruling
> needs no revisiting. They are now ruled paths under the criterion's
> reading above, not only filed ones, and so is the relative path beside an
> outside target's label, which can spell a full path. The reading itself is
> unchanged.

### ADR-0001's sentences

The owner's amendment replaces line 215 of
`docs/decisions/ADR-0001-ownership-configuration-discovery.md`,

> An absolute path never appears in output, on any path, success or failure.

with:

> A result shows a path DepMag found or resolved on this machine only relatively: relative to the analysis root, inside it wherever the specification provides and outside it only as the relative path written beside the label of a target that lies outside the root, however far it climbs, to the filesystem root included; or, as a suggested command's target, relative to the directory it was typed in (§9.4); an error message may show any path (ADR-0011). Text the user wrote that DepMag does not treat as a path, such as a build tag or a configuration pattern, comes back as written.

It replaces line 207,

> Diagnostics name a configuration by locator, never by directory:

with:

> Diagnostics name a configuration by locator, never by directory, though an error the operating system reports about the file may show its path (ADR-0011):

It replaces line 7,

> `MatchedPackages`, not `DepOnly` alone; 2026-09-24 — the analysis root (below).

with:

> `MatchedPackages`, not `DepOnly` alone; 2026-09-24 — the analysis root (below); 2026-11-26 — the absolute-path rule's scope, and targets outside the analysis root (ADR-0011).

Each replacement is one line, so that no line of ADR-0001 moves and the bare
"line 367" and "lines 363-366" of its earlier amendment stay true. The date
is the owner's decision's. A section is appended after the existing
amendment. It quotes the replaced rule whole, so that the records citing
that sentence by its words (`docs/decisions/PENDING-DECISIONS.md`, O8's
opening, and `DEFECTS.md`) still find it, once, in ADR-0001;
the records citing it by line 215 are pinned to `7d939d4` in the patch
(`docs/implementation/FIRST-RELEASE-SCOPE.md:#`, "ADR-0001-ownership-configuration-discovery.md:215 at 7d939d4", and `DEFECTS.md`'s D26):

> ## Amendment — the absolute-path rule's scope
>
> The rule at line 215, "An absolute path never appears in output, on any path, success or failure.",
> and the locator sentence at line 207, are replaced by their scope as the
> owner ruled it on 2026-11-25 and decided it for targets on 2026-11-26
> (ADR-0011): results, not error messages, with a
> filesystem-path target outside the analysis root recorded by a label and
> its relative path written beside it. The previous amendment left that scope open, and
> whether §9.4's diagnostics clause permits or limits; ADR-0011 answers both,
> and the paragraph above stays as the record of what was open until then.

### ADR-0003's sentences

Sentences of `docs/decisions/ADR-0003-matched-packages.md` say that no
path pattern can express a workspace member outside the analysis root, which
is false today and stays false under this record. The owner's amendment
replaces each on its own lines, so that no line of ADR-0003 moves, and marks
the amendment on line 6. It replaces line 6,

> **Accepted:** 2026-09-04

with:

> **Accepted:** 2026-09-04; **Amended:** 2026-11-26 — sentences on a member outside the analysis root (ADR-0011)

line 261,

> which no path pattern can even express.

with:

> which a path pattern names only by climbing out of the analysis root (amended, ADR-0011).

line 899,

> case. A member outside the analysis root is enrolled silently, which no

with:

> case. A member outside the analysis root is enrolled silently, which an

and line 900,

> accepted pattern can express. And the intent keeps a working spelling:

with:

> accepted pattern names only by climbing out of the analysis root (amended, ADR-0011). And the intent keeps a working spelling:

A section is appended at the end:

> ## Amendment — a member outside the analysis root
>
> Its sentences at lines 260–261 and 899–900 said that no path pattern can express a workspace member
> outside the analysis root: "The member outside the analysis root is
> enrolled too, which no path pattern can even express." and "A member
> outside the analysis root is enrolled silently, which no accepted pattern
> can express." Neither holds: measured with a binary built from `33c0533`,
> `surface ../wsout/lib` from a workspace using `../wsout/lib` exits 0 and
> records `./../wsout/lib` (`PENDING-DECISIONS.md`, O8's measurements), and
> under ADR-0011 such a pattern is recorded by its label. They now say that a
> path pattern names the member only by climbing out of the analysis root;
> the rejections they support keep the rest of their grounds. Each was
> replaced on its own lines, and the mark added to line 6, so that no line of
> this record moves.

## Alternatives considered

### A — All output, as ADR-0001 is worded

Rejected by the 2026-11-25 ruling. It would make every error message
measured under O8 a defect, including the Go command's own text, which
DepMag cannot rewrite in general (`DEFECTS.md` D49), and a typed tag a defect
in its own result.

### B — Results only, every path-shaped string withheld

Rejected by the ruling's "What you type comes back as you typed it". It
would rewrite or withhold a tag or pattern the user must recognise, and a
suggested command whose tag were rewritten would analyse another build
context.

### C — "Targets" read as every appearance of a typed pattern

Not taken; see D5.

### D — Today's relative rendering as the identity

The previous draft of this record. Rejected by the 2026-11-26 decision. Its
measured cost: two copies of one repository record different targets for
outside code that stays put, `./../../../gomodcache/…` against
`./../../../../../gomodcache/…` (`o8-identity-report.md:118`, relayed), and
"it differs between copies in 4 of 6 cases" (`:63`); and a copy whose only
common ancestor with the code is `/` gets no result, measured above.

### E — Refusing outside targets

Rejected by R2. Its cost, relayed from the assessment: "3 lines; ≥5
`internal/collect` failures, incl. the only test of §11 row `:2839`"; and
"`../outsider/...` and D33's case exit 2; cuts against D30's "turning a
working invocation into an error"" (`o8-identity-report.md:102–103`).

### F — Taking `target` out of identity

Rejected: the decision keeps the label in what is compared. Its cost,
relayed: it rewrites §8.4's identity (`spec/depmag_spec.md:2218`), and
"`./...` and an explicit list matching the same packages become one
identity [I]" (`o8-identity-report.md:103`).

### G — Withholding the relative path where it climbs to `/`

Rejected by the owner, who chose to write it and rejected privacy as a
reason: "What privacy has to do with a tool like depmag????". Its cost: the
information the owner ruled "MUST be retained" would be lost for exactly the
copies that today get no result.

### H — Keeping the error for D33's cross-top-level case

Rejected by the owner on 2026-11-27, who chose the result under a second
label (R3). A rendering
that climbs to `/` would be refused where the pattern's directory, read
through symbolic links, lies inside the analysis root read the same way, so
that one analysis keeps one identity or none, as today. Its costs: a
real-path reading enters a rule D33 ruled lexical ("Ruled: the lexical
reading", `docs/implementation/DEFECTS.md:7825` at `7d939d4`); one analysis
still gets a result from one spelling and none from another
(`spec/depmag_spec.md:161–162`); and the same shape within one top-level
directory keeps its second label, so the two halves of D33 would be treated
differently.

## Consequences

### Positive

- One test decides each string: does DepMag treat it as a path.
- Two copies of one repository record one `target` for outside code that
  lies outside both copies' analysis roots, wherever each copy sits (§2.2),
  with only the relative path beside it differing, except in R3's
  exceptions, which are the cases found and not a proof that no other
  exists.
- No released command becomes an error. One that works today, at `cbe6ac3`,
  does in ADR-0012's layout, by the owner's ruling 4 (R2), and DepMag's own
  refusals measured above become results.
- O8 closes, and with it the entries that wait on it (below).

### Negative / tradeoffs

- The cases of R7 match where they are told apart today, and R3's exceptions
  remain.
- The relative path is machine-local and can spell a full path. A user who
  shares a document shares it. The owner accepts that.
- An error message can show a machine's layout. A user who pastes one into
  a public report pastes the path. The ruling accepts that.
- A typed value that spells a private path is published by any result that
  carries it. The user typed it.
- `target` stops being a list of patterns one can re-run: a label is not a
  pattern. The typed arguments remain in every suggested command.
- The tests that hold error messages free of paths no longer guard a rule,
  so a change that loosens the sanitizer breaks a test that no specification
  sentence backs. They are kept as pins of present behaviour.

### Compatibility / migration

A document of a target inside the root changes by one field,
`target_locations: []`; readers in this repository admit unknown keys
(`o8-identity-report.md:36`, relayed). A document of an outside target
changes its `target` entries to labels, which a reader that re-runs `target`
cannot run. `schema_version` stays 1 (settled above). Screens of an outside
target change their `Target` block and every sentence that names the target.

## Specification impact

The proposed text is the block below, N1 to N11, applied by the patch. §2.1,
§4.6, §8.4, §9.4 and §16 are edited, §11 rows are rewritten (N8, N10), and
rows are added (N11). Each change but N11 replaces lines one for one. N11 adds
its rows after the table's last row, line 2880, and removes the blank lines
that follow a closing code fence in §11.1 and §11.2, lines 2892, 2902 and
2917, which renders the same, a layout change the owner accepted on
2026-11-27: §11's table must end at a blank line, which
`internal/docs/matrix_test.go`'s `matrixRows` asserts, so the rows cannot
take a line that exists. Lines 2881 to 2917 move, and nothing from 2918 on.
No record cites a specification line from 2881 to 2972: searched at this
record's commit, every citation of the specification in every Markdown file,
by the citation checker's own scanner. So no citation of the specification
needs a new line number. Nothing else in the specification is
left inaccurate by the rulings:

- §2.1's "Every result, in every output format, carries its target."
  (`spec/depmag_spec.md:68`) stays true: the label is the target as recorded;
- §2.2.1's "recorded by identity (canonical relative path and content
  digest), never by absolute path (§9.4)" (`spec/depmag_spec.md:185–186`),
  §8's "Never absolute." (`spec/depmag_spec.md:1973`) and §8.4's "which §9.4
  keeps out of canonical output where it is absolute"
  (`spec/depmag_spec.md:2206–2207`) are about results and stay true; so does
  `path_withheld`'s "true where canonical output displays none"
  (`spec/depmag_spec.md:2209–2210`), read with N1: it is the replacement's
  record and line that display no path, even where the same directory,
  typed as a target, has its relative path beside its label;
- §4.3.1's "directories are read and canonicalized, never emitted verbatim
  (§9.4)" (`spec/depmag_spec.md:738`) stays true: the relative path is
  re-based, not verbatim;
- §4.3.1's no-module sentence (`spec/depmag_spec.md:794–795`) stays true, and
  N4 gives such a target its label;
- §8.4's identity sentence (`spec/depmag_spec.md:2218–2219`) is unchanged: it
  names `target`, which holds the label, and not `target_locations`;
- §8.4's "the Go command's load errors, whose text is not normalized
  (§9.4)" (`spec/depmag_spec.md:2382–2383`) stays true and gains its ground in N1;
- §9's "A failed load is not analysed." (`spec/depmag_spec.md:2403`) is the
  ground of D1's "a run that exits 2 prints no result" and is unchanged;
- §9.4's list of what canonical output excludes (`spec/depmag_spec.md:2580–2583`)
  is a code block, kept, and read with N1's exception;
- the §11 row at `spec/depmag_spec.md:2789` is about the document and stays
  true; the row at `:2825`, "no machine-local path in canonical output", does
  not, and N10 rewrites its third cell. No row's first cell changes. N11's
  new rows go on the registry's gap list until the next candidate
  registers their tests (*Implementation notes*).

## Proposed normative text

The block below is the proposal's only normative text. Line numbers in its
*Current* excerpts are at `7d939d4`; each *Proposed* text replaces the line
or lines named, one for one. It is extracted and hashed with:

```sh
sed -n '/^<!-- BEGIN ADR-0011 PROPOSED TEXT -->$/,/^<!-- END ADR-0011 PROPOSED TEXT -->$/p' \
  docs/decisions/ADR-0011-machine-local-paths-in-output.md | shasum -a 256
```

<!-- BEGIN ADR-0011 PROPOSED TEXT -->

**N1. §9.4, the `replace` sentences and what output may show, line 2588.**

*Current*: "A `replace` target inside the analysis root (§2.2) is displayed as a path relative to it. A `replace` target outside the analysis root is displayed without a path in canonical output; the path appears only in diagnostics."

*Proposed*: "A `replace` target inside the analysis root (§2.2) is displayed as a path relative to it. A `replace` target outside the analysis root is displayed without a path in canonical output, in its module's record and line, even where the same directory, typed as a target, has its relative path written beside its label (below); an error message may name it. A result is what a run that exits 0 prints on standard output, the screen or the document, suggested commands included; an error message is what DepMag writes to standard error, which is all a run that exits 2 prints (§9). A result never shows absolutely any of these paths, whoever wrote them: a package or module directory, GOROOT, the module cache, the Go command's build or work directory, a `replace` target, the location of a configuration, `-modfile` or `-overlay` file, the analysis root, the working directory, the home directory and a repository root. Inside the analysis root one may be shown relative to it, as this section and §2.2.1 provide. Outside it, one is shown only as a target: as the relative path written beside the label of a target outside the analysis root, however far that path climbs, and as a suggested command's target, written relative to the directory it was typed in (both below); the list above is read with that exception. An error message may show any of these paths, whole or rewritten, though it names a configuration as §4.6 does. A value DepMag does not treat as a path, such as a build tag, a configuration pattern, a declared toolchain or a subject, is shown with its bytes unchanged, in a result and in a suggested command, whatever it spells; the document writes it as a JSON string and a command quotes it as a shell word."

**N2. §2.1, line 54.**

*Current*: "Every analysis is scoped to one **target**: a Go package pattern that defines a build."

*Proposed*: "Every analysis is scoped to one **target**: a Go package pattern that defines a build. A result records it as §9.4 renders it, which for a filesystem-path pattern outside the analysis root is a label rather than a pattern."

**N3. §2.1, line 118.**

*Current*: "§9.4 adds a third, applied after resolution and not by the two stages below: a pattern whose `target` would be written from the filesystem root is refused, exit 2, although it is anchored and resolved."

*Proposed*: "§9.4 adds no third: a filesystem-path pattern that resolves outside the analysis root is recorded by a label, however far its rendering climbs, and is not refused for where it lies."

**N4. §9.4, the rendering of `target`, line 2590.**

*Current*: "The same normalization covers `target` (§8.4). A pattern that is not a filesystem path passes through unchanged. A filesystem-path pattern, relative or absolute, is re-based to the analysis root from its canonical form, the form the toolchain reports for it in `Match` (§2.1): that form, a relative one taken with the directory it was typed in, is written as `./` followed by its path relative to the analysis root, cleaned as the toolchain cleans a `./`-prefixed pattern, so the analysis root itself is `.` (§11). Paths are read as spelled, not through symbolic links: patterns the toolchain resolves alike record one `target` wherever they were typed, provided the analysis root and the pattern are spelled through the same resolution of whatever path they share. An absolute pattern never reaches `target`. One question is not settled here: a pattern that resolves outside the analysis root, for which §4.6's withholding is unavailable because `target` is part of result identity (§8.4). Re-basing confines it to patterns outside the root: `../sibling/...` typed from a workspace member is inside it and records `./sibling/...`. The refusal below narrows it further. A pattern whose rendering would climb every directory of the analysis root, and so name its directory from the filesystem root, is refused, exit 2 with no result: a pattern whose only common ancestor with the analysis root is `/` is refused, while a shorter climb such as `./../outsider/...` still renders, and it is that case the open question concerns. After rendering each pattern, sort the `target` entries in byte order and remove exact duplicate rendered strings. Distinct rendered strings remain distinct; typed argument order and repeats do not change `target`. The typed arguments are retained for a suggested command."

*Proposed*: "The same normalization covers `target` (§8.4). A pattern that is not a filesystem path passes through unchanged. A filesystem-path pattern, relative or absolute, is re-based to the analysis root from its canonical form, the form the toolchain reports for it in `Match` (§2.1): that form, a relative one taken with the directory it was typed in, is rendered as `./` followed by its path relative to the analysis root, cleaned as the toolchain cleans a `./`-prefixed pattern, so the analysis root itself is `.` (§11). Paths are read as spelled, not through symbolic links: patterns the toolchain resolves alike render alike wherever they were typed, provided the analysis root and the pattern are spelled through the same resolution of whatever path they share. An absolute pattern never reaches `target`. A rendering whose first element after `./` is not `..` lies inside the analysis root and is the `target` entry: `../sibling/...` typed from a workspace member is inside it and records `./sibling/...`. A rendering whose first element after `./` is `..` lies outside the analysis root. Its `target` entry is a label, because `target` is part of result identity (§8.4) and two checkouts at different locations must remain comparable (§2.2): `module:`, then the path of the module the Go command reports for the packages the pattern matched, then `:`, then the pattern written as an import path within that module with the module path and the `/` after it removed, which is `.` for the module's own directory, as in `module:corp.example/dep:p`, `module:corp.example/dep:.`, `module:corp.example/dep:...` and `module:corp.example/dep:p/...`. A pattern naming one directory is written as the import path the Go command gives the package it matched; a `...` pattern, as the import path of the directory before its first element containing `...`, followed by the rest of the pattern. So spellings the Go command resolves to one package give one label, through symbolic links or not, while a link inside a module that gives the package a second import path gives it a second label, as it gives `matched_packages` a second entry; and a package loaded from `vendor/` is labelled as its import path names it. The Go command matches a directory pattern within one module; were the packages to belong to more than one, the label names the module whose path sorts first. The module path is the one the build uses, a replaced module's and not its replacement's, as written; no version is part of a label. A pattern into the standard library, whose packages belong to no module (§4.3.1), is labelled `std:` followed by that import path, as in `std:errors`. A label contains `:`, which no import path the toolchain accepts contains, so no typed pattern records one. The rendering of a pattern outside the analysis root, its relative path, is written beside its label and is not part of identity, however far it climbs, to the filesystem root included, where after its `..` it spells the directory from there: in the document as `target_locations`, a list with one object per distinct pair of label and relative path, `target` the label and `relative_path` the rendering, sorted by `target` and then `relative_path`, and `[]` where no entry is a label; on the screen under `Target`, the label's line followed, indented by two more spaces, by one line per relative path in `target_locations`' order, as `at ./../rdep/x`. Where no rendering exists (on Windows, a pattern on another volume), the label is recorded, `relative_path` is `null` and sorts first, and the screen line reads `at no path relative to the analysis root`. No pattern is refused for lying outside the analysis root. After rendering each pattern, sort the `target` entries in byte order and remove exact duplicate strings. Distinct entries remain distinct; typed argument order and repeats do not change `target`. The typed arguments are retained for a suggested command."

**N5. §9.4, a suggested command's base and paths, line 2592.**

*Current*: "A suggested command's target — the target of a command the tool prints for the reader to run, as in §6.3's `Use:` — is written against a different base, and for a reason. A filesystem-path pattern in `target`, and a `replace` directory inside the analysis root, are written against the analysis root so that canonical output does not vary with where the caller stood (§2.2). A suggested command is the only one of these that someone executes, so its target is written relative to the directory the target was typed in, to run where its reader stands. A suggested command carries no absolute path. A typed pattern that is not an absolute filesystem path is carried unchanged; a typed absolute one is written as `./` followed by its path below that directory, `.` for the directory itself, or with a leading `..` for a path outside its subtree. Where no such form exists, no command is suggested."

*Proposed*: "A suggested command's target — the target of a command the tool prints for the reader to run, as in §6.3's `Use:` — is written against a different base, and for a reason. A filesystem-path pattern's rendering, whether it is the `target` entry or the relative path beside a label, and a `replace` directory inside the analysis root, are written against the analysis root so that canonical output does not vary with where the caller stood (§2.2). A suggested command is the only one of these that someone executes, so its target is written from the typed arguments, never from a label, relative to the directory the target was typed in, to run where its reader stands. A suggested command carries no path DepMag found or resolved, other than its target, written as follows; its build tags are written as the effective context records them, with each tag's bytes as typed, even where a tag spells an absolute path. A typed pattern that is not an absolute filesystem path is carried unchanged; a typed absolute one is written as `./` followed by its path below that directory, `.` for the directory itself, or with a leading `..` for a path outside its subtree. Where no such form exists, no command is suggested."

**N6. §8.4, the envelope list, line 2196.**

*Current*: "every result carries: `schema_version`, `producer` (below), `target`,"

*Proposed*: "every result carries: `schema_version`, `producer` (below), `target`, `target_locations` (§9.4),"

**N7. §8.4, an earlier version-1 shape, lines 2230–2231.**

*Current*: "`producer` has the earlier shape of version 1 and is not malformed, and a reader" / "of version 1 does not require `producer`."

*Proposed*: "`producer`, or without `target_locations`, has an earlier shape of version 1 and is not" / "malformed, and a reader of version 1 requires neither."

**N8. §11 row, line 2804, and §16 principle 27, line 3522.**

*Current*, line 2804: "| local replace outside the analysis root | ownership inference | classified `local`, absolute path never emitted |"

*Proposed*: "| local replace outside the analysis root | ownership inference | classified `local`; its module's record and line show no path, in either format |"

*Current*, line 3522: "27. Canonical output contains no machine-local paths."

*Proposed*: "27. A result shows a machine-local path only relatively: relative to the analysis root, inside it or beside the label of a target outside it, however far that path climbs; or, as a suggested command's target, relative to the directory it was typed in; text the user wrote that DepMag does not treat as a path is carried as written (§9.4)."

**N9. §4.6, the locator sentence, line 1118.**

*Current*: "Diagnostics name a configuration by locator, never by directory:"

*Proposed*: "Diagnostics name a configuration by locator, never by directory, though an error the operating system reports about the file may show its path (§9.4):"

**N10. §11 row, line 2825.**

*Current*: "| absolute paths in `go list` output | canonicalization | no machine-local path in canonical output |"

*Proposed*: "| absolute paths in `go list` output | canonicalization | no machine-local path in canonical output, other than a target's relative path beside its label and a suggested command's target (§9.4) |"

**N11. §11, three new rows after line 2880, and the blank lines at 2892, 2902 and 2917 removed.**

*Proposed row*: "| a target outside the analysis root, typed from two copies of one repository at different depths | target identity | exit 0 from both; the same label in `target` from both, each copy's relative path in `target_locations`, and nothing else differing |"

*Proposed row*: "| a target outside the analysis root whose rendering climbs to the filesystem root | target identity | exit 0, not refused; the label in `target`, and the relative path, spelling the directory from the filesystem root, in `target_locations` |"

*Proposed row*: "| a pattern spelled as a label, and a folder inside the analysis root named like one | label grammar | each exits 2, refused by the Go command; no typed pattern records a label |"

<!-- END ADR-0011 PROPOSED TEXT -->

## Required fixtures

### The boundaries, and what pins each today

| Boundary | Pinned today by | Gap |
|---|---|---|
| a result shows no path DepMag found: screen and document | `TestNoMachineLocalPathsInOutput` (`internal/collect/collect_test.go:171`), `TestNoMachineLocalPathInADocument` (`internal/report/document_test.go:847`), the screens in `TestDiagnosticsCarryNoMachineLocalPath` (`cmd/depmag/main_test.go:80`) | no fixture puts a typed value spelling a path beside them, so a guard that strips every path-shaped string passes |
| a `replace` target outside the root is withheld | `TestALocalReplaceOutsideTheRootIsLocalAndItsPathIsNeverRendered` (`internal/report/figures_test.go:74`), `TestDirectoryReplacementShapes` (`internal/report/document_test.go:656`) | none for the module's own record and line; nothing puts the same directory in `target` beside it (R5) |
| a configuration outside the root is named by digest | `TestAConfigOutsideTheAnalysisRootHasNoPathAndNoOwner` (`internal/collect/configrows_test.go:391`), `TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath` (`internal/collect/discoveryrows_test.go:128`) | none |
| an `-overlay` outside the root has no path | `TestModfileAndOverlayIdentityIsEmitted` (`internal/report/document_test.go:1124`), `"rel_path": null` in the document for an overlay outside the root, and its screen's 16-character digest | nothing asserts the path is absent from the screen |
| a `-modfile` outside the root has no path | nothing: `TestModfileAndOverlayIdentityIsEmitted` injects its `-modfile`, and inside the root ("a -modfile inside it is injected, since no fixture has one", `internal/report/document_test.go:1122–1123`), and `TestGoflagsFilesFollowTheGoCommandAcrossLinks` (`internal/collect/goflags_test.go:424`) applies one inside the root ("The file applied and digested is m/x/alt.mod, so the record names no path rather than m/alt.mod's beside m/x/alt.mod's digest.", `:445–446`) | the whole boundary; the code drops the path at `rel = ""` (`internal/buildctx/buildctx.go:576`); measured above, exit 0 with `"rel_path": null`; fixture run 16 |
| a tag comes back as typed, from `--tags` and from `GOFLAGS`, in a suggested command | `TestEveryPrintedCommandRunsAsPromised` (`cmd/depmag/printed_test.go:175`), contexts `--tags=gated` and `GOFLAGS=-tags=gated` | no tag spells a path |
| a configuration pattern comes back as typed | `TestFindingsAndExclusionFiguresReachTheDocument` (`internal/report/document_test.go:1087`), which asserts `"pattern": "absent.example/*"` under `"unmatched_rules"` (`:1093–1096`) | a pattern that spells a path |
| a declared toolchain comes back as declared | `TestDeclaredDirectivesAreTheAnalysisRootFiles` (`internal/collect/rebase_test.go:69`) | no toolchain name spells a path; nothing asserts it is absent from a command |
| a target inside the root is relative | `TestTargetIsTheMatchFormRebasedToTheAnalysisRoot` (`internal/collect/rebase_test.go:18`), its inside cases; `TestAnAbsoluteTargetIsRenderedAgainstTheAnalysisRoot` (`internal/collect/render_test.go:23`); `TestAnAbsoluteTargetReachesNoScreen` (`cmd/depmag/main_test.go:851`) | none |
| a target outside the root is labelled, its relative path beside the label and not in identity | nothing; these tests assert today's rendering instead and change with the code: the `../../outsider/...` case of `TestTargetIsTheMatchFormRebasedToTheAnalysisRoot` (`internal/collect/rebase_test.go:36`, `./../outsider/...`) and the last case of `TestTargetReadsSymlinksLexically` (`internal/collect/rebase_test.go:317`, `./../../real/ws/app/...`) | the whole boundary; fixture runs 8 to 15, 17 to 19, 21 and 22 |
| no target is refused for lying outside the root | nothing; `TestNoTargetIsRecordedFromTheFilesystemRoot` (`internal/collect/rebase_test.go:206`) asserts the refusal and changes with the code | the whole boundary; fixture runs 9, 10 and 13 |
| a suggested command's target is relative to where it was typed | `TestAPrintedCommandRunsWhereItWasTyped` (`cmd/depmag/printed_test.go:555`) | no outside target, whose command must not carry the label |
| a run that exits 2 prints no result | `TestZeroMatchExplainsTargetScoping` (`cmd/depmag/main_test.go:59`, "a failed analysis must not print a result"); for a refusal carrying a suggested command, §6.3's redirect in `cmd/depmag/main_test.go:470–481` ("a redirected subject must not print a result") and `cmd/depmag/impactredirect_test.go:131–133` | none; run 4 adds a tag that spells a path |
| an error message may show a folder | nothing, by design: a permission is not asserted | — |

Other tests whose expectations change with the code, though they pin no
boundary above: `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload`
(`internal/report/document_test.go:241`), which asserts the envelope's exact
key set; `TestWhoDefaultOutputMatchesTheBaseline`
(`cmd/depmag/whobaseline_test.go:33`),
`TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline`
(`cmd/depmag/allpaths_test.go:479`) and
`TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`
(`cmd/depmag/heuristiccues_test.go:106`), against committed captures that
gain `target_locations: []` (the assessment's list, `o8-identity-report.md:87`,
relayed, confirmed by the fixture review of `35f81dc`); and
`TestTargetUnderSymlinksIsNeverMachineLocal`, whose cross-spelled case turns
from a refusal into a result under the decision. The captures change because N6
and N4 change every document's shape, not to make a test pass, so
`GOVERNANCE.md:#` ("Never update a golden file or fixture expectation merely to make a failing test pass") does not bar it: the next candidate either inserts the
field when it loads a capture, as `mustInsertProducer`
(`cmd/depmag/producer_test.go:151`) inserts `producer`, or regenerates the
captures and shows the diff is that field alone.

None of the tests in the outside-target rows above is registered against a
§11 row: `internal/docs/matrix_test.go` names none of
`TestTargetIsTheMatchFormRebasedToTheAnalysisRoot`,
`TestTargetReadsSymlinksLexically` and
`TestNoTargetIsRecordedFromTheFilesystemRoot` (searched at this record's
commit). So no registered test asserts the opposite of the patch's text. The
registry "cannot prove that a mapped test exercises its row"
(`internal/docs/matrix_test.go:19–20`); the rows whose registered tests come
nearest were read: "local replace outside the analysis root" (N8 changes its
third cell; its tests assert the module's record and screen lines, with
target `./cmd/app`, which N8 keeps), "workspace `use` naming a module outside
the analysis root" (its test types `../cfgoutside/...` and asserts only the
configuration record, `internal/collect/discoveryrows_test.go:128–153`), and
"`go.work` workspace, target spanning two modules" and "`work` in a workspace
with a member outside the analysis root" (their targets lie inside the root).
None asserts a target outside the root.

These tests pin more than the ruling requires, holding an error message
free of a path: `TestDiagnosticsCarryNoMachineLocalPath`
(`cmd/depmag/main_test.go:80`), `TestARefusedModfileNamesNoAbsolutePath`
(`internal/collect/goflags_test.go:192`), `TestErrorsAreSanitized`
(`internal/gotool/gotool_test.go:62`), and the exit-2 `who` case of
`TestAnAbsoluteTargetReachesNoScreen` (`cmd/depmag/main_test.go:851`), which
checks `out.String() + errb.String()`. They stay. The first's comment, "§9.4
applies to the failure path too." (`cmd/depmag/main_test.go:77`), makes the
attribution `DEFECTS.md` D66 files for `gotool.Error`'s comment, and is
false under N1; the next candidate adds it to D66.

### The fixture

One test, built at run time in `t.TempDir()` because its inputs must be
absolute, so nothing machine-local is committed. Call the temporary
directory `T`, and set HOME to `T`, with `GOCACHE` and `GOENV` kept at their
values and `GOMODCACHE` set to `T/gomodcache`, built by the test, so that the
sanitizer's home rewrite would reach every absolute string if it were
applied to a result.

```text
T/root/                    the analysis root, module example.com/o8b
  go.mod                   require example.com/dep v0.0.0, example.com/side v0.0.0
                           replace example.com/dep => T/out/dep      (absolute, outside)
                           replace example.com/side => T/out/side    (absolute, outside)
  .depmag.json             external ["example.com/dep"]; first_party ["T/out/side"]
  cmd/app/main.go          imports example.com/dep/x and example.com/side/s
T/out/dep/                 module example.com/dep, package x, and lnk2, a
                           symbolic link to x inside the module
T/out/side/                module example.com/side, package s
T/out/ov.json              {"Replace":{}}                            (outside the root)
T/out/alt.mod              a copy of T/root/go.mod                   (outside the root)
T/rootw/                   T/root's files, plus go.work:
                           go 1.27 / toolchain <runtime version>-T/out/side / use .
T/gomodcache/              corp.example/dep@v1.0.0 and corp.example/Dep@v1.0.0,
                           each with package p, built by the test
T/fixed/fixdep/            module example.com/fixdep, package at its root
T/fixed/fixlib/            module example.com/fixlib, package at its root
                           (T/gomodcache also holds corp.example/dep@v1.1.0)
T/fixed/fixlib/sub/        package sub of example.com/fixlib
T/lnk                      a symbolic link to T/fixed/fixdep
T/c1/proj/, T/c2/x/y/proj/ two copies of one workspace, module example.com/proj:
                           go.work use . and use T/fixed/fixlib;
                           go.mod require corp.example/dep v1.0.0,
                           corp.example/Dep v1.0.0, example.com/fixdep,
                           example.com/alias v1.1.0; replace example.com/fixdep
                           => T/fixed/fixdep; replace example.com/alias =>
                           corp.example/dep v1.1.0; cmd/app imports
                           corp.example/dep/p, example.com/fixdep and
                           example.com/alias/p; cmd/up imports corp.example/Dep/p
                           (one package cannot import both spellings: Go
                           refuses a case-insensitive import collision)
T/wsi/                     go.work use ./app; app/go.mod require
                           example.com/sdep v0.0.0 and replace example.com/sdep
                           => ../sdep (Go ignores a replace with no require);
                           T/wsi/sdep/ module
                           example.com/sdep, package x, inside the root and
                           not a main module
```

`example.com/dep` is asserted external, so it is a direct root and `who`
and `impact` print commands for it. `example.com/side` is not asserted, so
it is an unclassified `local` module, the only kind whose screen line reads
`[replace -> a directory outside the analysis root]`. `T/out/side` is the
adversarial string: it is that `replace` target, which the user wrote in
go.mod and DepMag resolves, and it is also a configuration pattern, the tag
and the toolchain suffix, which DepMag does not resolve. One needle
separates the two roles. Runs 1 to 7 are from `T/root/cmd`, with the target
typed as `T/root/cmd/app`.

Runs 1 to 7 were measured on a scratch build of their layout (below). Runs 8
to 22 are expected, not measured: they cannot be measured before the code
exists, and each is stated as the outcome the proposed text gives.

1. `surface --json --tags=T/out/side` → exit 0; `target` `["./cmd/app"]`;
   `target_locations` `[]` (expected: the field does not exist yet); `tags`
   `["T/out/side"]`; the pattern `T/out/side` in `declared_rules` and in
   `findings.unmatched_rules`; both replacements `"path_withheld": true`; `T`
   occurs in the document exactly three times, as those three values; and
   `~/` not at all.
2. The same without `--json` → exit 0; `tags: [T/out/side]`;
   `example.com/side  [replace -> a directory outside the analysis root]`;
   the pattern under `Findings`; `T` exactly twice, on the tag's line and the
   pattern's; and `~/` not at all.
3. `who --tags=T/out/side T/root/cmd/app example.com/dep` → exit 0; the
   suggested command is `depmag impact --goos=… --goarch=… --cgo=…
   --tags=T/out/side --tests=exclude ./app example.com/dep`: the tag
   absolute and verbatim, the target relative to `T/root/cmd`; and the
   command runs as printed.
4. `impact --tags=T/out/side T/root/cmd/app example.com/dep/x` → exit 2;
   nothing on standard output; standard error carries the same command,
   byte for byte.
5. Runs 1 to 4 with `GOFLAGS=-tags=T/out/side` and no `--tags` → output
   byte-identical to the same run with `--tags`.
6. `GOFLAGS=-overlay=T/out/ov.json surface --json`, and the same on the
   screen → exit 0; the overlay's `rel_path` null; `T/out/ov.json` on
   neither stream.
7. From `T/rootw/cmd`, `surface --json T/rootw/cmd/app` and `who
   T/rootw/cmd/app example.com/dep` → `declared_toolchain` `<runtime
   version>-T/out/side` verbatim; the suggested command's line carries no
   toolchain and no `T`.
8. *Two copies.* From `T/c1/proj` and from `T/c2/x/y/proj`, each of `surface
   --json T/gomodcache/corp.example/dep@v1.0.0/p`, `surface --json
   T/fixed/fixdep` and `surface --json T/fixed/fixlib` → exit 0; `target`
   `["module:corp.example/dep:p"]`, `["module:example.com/fixdep:."]` and
   `["module:example.com/fixlib:."]`, the same from both copies;
   `target_locations[0].relative_path` `./../../gomodcache/corp.example/dep@v1.0.0/p`
   from `c1` and `./../../../../gomodcache/corp.example/dep@v1.0.0/p` from
   `c2`, and likewise for the other two; with `target_locations` removed,
   the two documents of each pair are byte-identical. The same on the screen:
   the `Target` block's label line identical, its `at` line different.
9. *Climb to `/`.* From `T/root/cmd`, `surface --json ./app <GOROOT>/src/errors`
   → exit 0; `target` `["./cmd/app", "std:errors"]`; `relative_path` the
   rendering, which climbs every directory of `T/root` and then spells
   GOROOT's directory. Skipped where GOROOT and `T` share their first
   directory, so that the climb reaches `/`; it runs where they do not, as on
   the host measured here (GOROOT under `/opt`, `T` under the home
   directory), and not for a GOROOT under the home directory. Today this exits 2 (measured
   above). It is also Go's own package by folder path.
10. *A GOROOT folder through a link.* The same with a link `T/groot` to
    GOROOT, `T/groot/src/errors` → exit 0, `std:errors`, `relative_path`
    `./../groot/src/errors`. Today exit 0 with that rendering as `target`
    (measured above).
11. *Upper case.* From `T/c1/proj`, `surface --json
    T/gomodcache/corp.example/!dep@v1.0.0/p` → exit 0, `target`
    `["module:corp.example/Dep:p"]`, distinct from run 8's.
12. *A link.* From `T/c1/proj`, `surface --json T/lnk` → exit 0, `target`
    `["module:example.com/fixdep:."]`, run 8's label, and `relative_path`
    `./../../lnk`, the spelling typed.
13. *D33's cross-top-level case.* Decided at unit level, on fixed paths as
    `TestNoTargetIsRecordedFromTheFilesystemRoot` is: the analysis root
    `/tmp/ws` as spelled, the pattern `/private/tmp/ws/app/...`, and its
    module `example.com/app` → `["module:example.com/app:..."]`, with the
    relative path `./../../private/tmp/ws/app/...`, and not the refusal. End to end the case needs a symbolic link crossing a top-level
    directory above `T`, and it is skipped where there is none: in every
    governed session, since `t.TempDir()` reads GOTMPDIR, which the launcher
    sets under the home directory (`ai-governance/scripts/launch.sh:213–216`),
    as `TestTargetUnderSymlinksIsNeverMachineLocal` already skips (the
    fixture review of `35f81dc`, relayed). Where it runs: go.work at `T/ws`
    with `use <real T>/ws/app`, from `T/ws`, `surface --json <real T>/ws/app/...`,
    beside `./app/...` from `<real T>/ws` recording `["./app/..."]`.
14. *The outside `replace`, typed.* From `T/root`, `surface --json T/out/dep/x`
    → exit 0; `target` `["module:example.com/dep:x"]`; `relative_path`
    `./../out/dep/x`; the module record of `example.com/dep` still
    `"path_withheld": true` and `rel_dir` null (R5). The document half only:
    typed as the target, the module is first-party, `decided_by` `target`,
    and no screen line names it.
15. *The label is not a typed target.* From `T/root`, `surface
    module:example.com/dep:x` → exit 2, Go's `invalid char ':'`; and a folder
    `T/root/module:example.com/dep:p` holding a package, typed as
    `./module:example.com/dep:p` → exit 2, the same, so no inside folder
    records a label-shaped entry. Both measured above on the same shape.
16. *An outside `-modfile`.* From `T/root`, `GOFLAGS=-modfile=T/out/alt.mod
    surface --json ./cmd/app`, and on the screen → exit 0; `modfile`
    `"rel_path": null` and the file's digest; `T/out/alt.mod` on neither
    stream. Measured above on the same shape.
17. *Two spellings in one invocation.* From `T/c1/proj`, `surface --json
    T/lnk T/fixed/fixdep` → exit 0; `target` `["module:example.com/fixdep:."]`,
    one entry; `target_locations` two objects, `./../../fixed/fixdep` then
    `./../../lnk`; on the screen one label line and two `at` lines in that
    order. Today it records two entries (the fixture review of `35f81dc`,
    relayed).
18. *A module replaced under another name.* From `T/c1/proj`, `surface --json
    T/gomodcache/corp.example/dep@v1.1.0/p` → exit 0; `target`
    `["module:example.com/alias:p"]`, not `module:corp.example/dep:p`.
19. *`...` patterns.* From `T/c1/proj`, `surface --json T/fixed/fixlib/...`,
    `T/fixed/fixlib/sub/...` and `T/fixed/fixlib/s...` → exit 0; `target`
    `["module:example.com/fixlib:..."]`, `["module:example.com/fixlib:sub/..."]`
    and `["module:example.com/fixlib:s..."]`.
20. *Inside, not a main module.* From `T/wsi/app`, `surface --json ../sdep/x`
    → exit 0; `target` `["./sdep/x"]`, `target_locations` `[]`: inside the
    root, though in no main module, it is not labelled.
21. *An import path to outside code.* From `T/c1/proj`, `surface --json
    example.com/fixdep` → exit 0; `target` `["example.com/fixdep"]`,
    `target_locations` `[]`, distinct from run 8's `module:example.com/fixdep:.`
    (R7's split).
22. *A link inside an outside module.* From `T/root`, `surface --json
    T/out/dep/lnk2 T/out/dep/x` → exit 0; `target`
    `["module:example.com/dep:lnk2","module:example.com/dep:x"]`, two labels,
    as `matched_packages` `["example.com/dep/lnk2","example.com/dep/x"]` holds
    two entries. Today's side is measured on the same shape (2026-11-27,
    binary from `7d939d4`, both HOME runs' method): with `rdep/lnk2` a link to
    `x` in a module replaced by `../rdep`, `surface --json ../rdep/lnk2
    ../rdep/x` exits 0 with `target` `["./../rdep/lnk2","./../rdep/x"]` and
    `matched_packages` `["example.com/rdep/lnk2","example.com/rdep/x"]`; the
    re-check of `ba180d8` measured it with `aa/lnk2` (relayed).

Each run is a counterexample to one wrong rule. A guard that strips or
rewrites every absolute string fails 1 to 5 on the tag and the pattern. A
rule that shows what the user wrote, whether or not DepMag resolves it,
fails 1 and 2 on the `side` replacement, whose bytes the user wrote too; the
exact counts catch a leaked package directory below it. A sanitizer applied
to results fails 1 and 2 on `~/`. A command that drops the tag, or re-bases
it, fails 3 to 5. A recorded overlay or `-modfile` path fails 6 or 16. A
toolchain added to a command fails 7. A label that carries the location, or
a relative path in identity, fails 8. A kept refusal fails 9 and 13. A label read
lexically, or a refusal of link spellings, fails 10 and 12. Case folding or
the cache's escaping fails 11. A relative path withheld because the
directory is also a withheld replacement fails 14. A label grammar a typed
pattern can produce fails 15. Duplicates removed before labelling, or
`target_locations` keyed by label, fail 17. A module path read from the
cache's directory name fails 18. A `...` dropped or kept as `./...` fails 19.
A label for every non-main module fails 20, and a label for an import-path
pattern fails 21. A label read through symbolic links, which gives one label
to a directory the Go command gives two import paths, fails 22. Run 4 also
pins that a refusal carrying a
command prints no result. The fixture asserts nothing about a path in
standard error: the ruling permits one.

Measured on 2026-11-26 with the binary built from `7d939d4`, on a scratch
build of the layout of runs 1 to 7 with HOME set to `T` and `GOCACHE`,
`GOMODCACHE` and `GOENV` kept at the values `go env` gave (not committed), on darwin/arm64: runs 1, 2, 3, 4, 6 and 7
print what they state, the command run 3 prints exits 0 when run from
`T/root/cmd`, and run 5 was made for runs 3 and 4 only, byte-identical. Runs
1 and 2 under `GOFLAGS` were not made. Of those runs, the outputs kept are
of runs 3, 4, 6 and 7 and run 5's forms of 3 and 4; runs 1 and 2, and their
`GOFLAGS` forms, were reproduced on their own builds of the layout by the
semantic, fixture and code reviews of `35f81dc` (relayed): `T` three times in
the document and twice on the screen, no `~/`. The shapes of runs 15 and 16, and the
today-side of runs 9, 10 and 13, are measured above, on 2026-11-27.

The `go.work` toolchain line needs a release toolchain, as
`TestDeclaredDirectivesAreTheAnalysisRootFiles` skips without one. A go.mod
toolchain line spelling a path is not in the fixture: the one measured was
refused by the Go command before DepMag read a record, by inference for its
spelling (O8's measurements of 2026-11-26).

## Defect entries whose status the decision changes

For the next candidate. Proposed, not applied: `DEFECTS.md` is edited here
only by the patch's note on D1 and its citation pins (*Acceptance*).

- **D1** (open): its last question, a target outside the analysis root, is
  answered by D4 and N4. It closes when the next candidate's code lands, not
  on N4's application.
- **D26** (open, the leak half): not a defect under D2; closes with no
  implementation. The resolution half was fixed in `c4a7491`.
- **D27** (open): the read-error half is not a defect under D2 and N9. The
  blank-path half keeps its presentation question, now with its premise
  stated, by D2 and N1.
- **D33** (ruled): its ruling of the cross-top-level case is reversed by the
  owner's decision of 2026-11-27 (R3): that case now gives a result under a
  second label, so its statement "so the incomparable case is an error rather
  than a second identity" (`docs/implementation/DEFECTS.md:7848–7849` at
  `7d939d4`) is false. Its lexical reading stands, and its within-one-branch
  cost stands, now as a second label.
- **D49** (open): not a defect under D2, since nothing requires the
  sanitizer to rewrite more; closes with no implementation.
- **D66** (open): stays open, and is no longer blocked. The comment's claim
  is now false in substance as well as in attribution, and its repair may
  state that the failure path is permitted to show a path. The test comment
  above joins it.
- **D43**: its contingency on O8 resolves as proposed under *The completion
  criterion*; nothing else in it changes.
- **D31** (fixed): "revisitable when `PENDING-DECISIONS.md` O8 is settled"
  resolves: its echo of an absolute `-modfile` or `-overlay` is a permitted
  error message, and the decision stands.
- **D34** (open): stays open, as a question of the message's truth (D2). Its
  aside on the echoed absolute pattern, "D26's and O8's question", resolves
  under D5.
- **D45**, **D46** and **D47**: a refusal naming a `GOFLAGS` entry that holds
  an absolute path is a permitted error message; their O8 caveats resolve
  and their status does not change.
- **D62**: its note "this settles no other diagnostic-path question (O8)"
  resolves; status unchanged.
- **D25** and **D29** are unchanged. N1 rewords the clause D25 kept.
- **D30** (fixed): unchanged in status; its "which `target` spells `./../x`"
  (`docs/implementation/DEFECTS.md:10453` at `7d939d4`) becomes false for a target outside
  the root, which records a label.

Other records the decision makes false. ADR-0003's sentences are fixed
by the owner's patch, because only the owner changes an Accepted ADR: "An
accepted decision is changed by the owner directly, outside this gate."
(`ai-governance/scripts/accept.sh:125`). The rest are for the next candidate.

- ADR-0003's "The member outside the analysis root is enrolled too, which no
  path pattern can even express." (`docs/decisions/ADR-0003-matched-packages.md:260–261` at `7d939d4`).
  It is false already: `../wsout/lib` records "`Target` `./../wsout/lib`"
  (`docs/decisions/PENDING-DECISIONS.md:#`). Under the decision such a
  member is expressed by a path pattern and recorded by its label. So is
  "A member outside the analysis root is enrolled silently, which no
  accepted pattern can express." (`docs/decisions/ADR-0003-matched-packages.md:899–900` at `7d939d4`).
  The patch replaces each passage line for line, marks the
  amendment on ADR-0003's existing `**Accepted:**` line (line 6), and
  appends an amendment section, so that no line of ADR-0003 moves.
- The code comments that ground a relative command target on ADR-0001's
  rule: "an absolute path never appears in output (ADR-0001)"
  (`internal/collect/collect.go:1138–1139`) and "an absolute one would put a
  machine-local path into output (ADR-0001)" (`internal/report/command.go:33–34`),
  which then rest on the amended sentence.
- The comments in `internal/collect/target.go` that state §9.4 leaves an
  outside target open (`internal/collect/target.go:121–122`) or that a climb
  to the filesystem root is refused (`internal/collect/target.go:139–143`,
  `internal/collect/target.go:189–195`), and those the assessment names at
  `scope.go:59–60` and `main.go:226–229` (`o8-identity-report.md:81`, relayed).

In `PENDING-DECISIONS.md`, O8 moves to Resolved, citing this record, in the
owner's commit (*Acceptance*).

## Implementation notes

The next candidate, after acceptance, implements this record. It holds:

- the code: the label and the folder part in `renderTarget`
  (`internal/collect/target.go`), the removal of the refusal for outside code,
  `target_locations` in the document
  (`internal/report/document.go`), the `at` line on the three screens
  (`internal/report/scope.go`), and error messages that name the target;
- the fixture test above, "One test, built at run time in `t.TempDir()`",
  runs 1 to 22, run 13's unit half beside it, and the changed expectations of
  the tests named under *Required fixtures*;
- the registrations of N11's §11 rows. The owner's patch adds the rows
  to the specification and their keys to the registry's gap list in
  `internal/docs/matrix_test.go`, and raises `gapBudget` from 0 to 3
  (`internal/docs/matrix_test.go:613`), as "§11 gains a row that is not
  registered, whatever its gap kind, the record naming the new row and the
  specification commit that added it" (`internal/docs/matrix_test.go:595–597`)
  permits; the registry fails "a row with no entry"
  (`internal/docs/matrix_test.go:9`), so the keys cannot wait. The next
  candidate writes the rows' tests (fixture runs 8, 9 and 15), registers the
  rows and lowers the budget to 0 again: "Lowering it — closing gaps by
  writing the tests they lack — is free, and is the deliverable of the step
  after the one that introduced it." (`internal/docs/matrix_test.go:588–589`).
  Until then the matrix is not green, "the matrix is NOT green"
  (`internal/docs/matrix_test.go:645`), and since §11 makes a green matrix
  the precondition of any corpus measurement, none is made before the code
  lands;
- the defect entries above.

Against `GOVERNANCE.md:#`, "5. update the accepted ADR, spec and fixtures
as one coherent semantic change": the owner's commit accepts this record,
the specification and the fixture design together; the fixture's test lands
with the code, because it fails until then, as step 6, "implement the
smallest code change that satisfies them", follows step 5. Between the two,
the specification states behaviour the code does not have, and the patch's
note on D1 records that on `main`.

The size, as an estimate only: the assessment's prototype added 68
production lines and removed 7, and changed 7 tests
(`o8-identity-report.md:9`, `:79`, relayed). It understates the work: it used
a different label, "The prototype's stable part is `<outside:MODULE>/SUBDIR`."
(`o8-identity-report.md:40`); it kept the refusal, "copy where the climb
reaches `/` | refused | still refused" (`:56`); and it refused link
spellings (`:53`), which this record requires to exit 0. It also had no label
for no-module code, no screen line for a missing relative path, and no
fixture.

## Acceptance

Accepted by explicit human instruction, together with the normative update to
`spec/depmag_spec.md` §§2.1, 4.6, 8.4, 9.4, 11 and 16 (N1 to N11),
ADR-0001's and ADR-0003's amendments, the README index row, the move of O8
from Open to Resolved in `PENDING-DECISIONS.md`, release row 12, N11's
row keys on the §11 registry's gap list with `gapBudget` raised to 3, a note
on `DEFECTS.md` D1 that the accepted specification is not yet implemented, and
the citation pins in `DEFECTS.md` D26 and `FIRST-RELEASE-SCOPE.md`. All applied
in one commit, so no session sees the decision accepted without the
specification that carries it. The implementation, its fixture test and the
registration of its rows are the next candidate's (*Implementation
notes*); until it lands the matrix is not green, and no corpus measurement is
made.

## Amended by ADR-0013

2026-12-18.

ADR-0013 amends this record. A `...` pattern outside the analysis root
is named, where it is its starting folder followed by `/...` alone, by
the package of that folder where the Go command's listing identifies
that package reliably; otherwise, and for every other `...` pattern, by
the nearest module folder that holds that folder, otherwise by the
workspace member; a pattern naming one directory keeps this record's
rule. "A
directory pattern matches within one module" does not hold for a `...`
pattern: the Go command matches packages of several modules where a
module cache that holds a module's files without a `go.mod` lies below
the starting folder. R2's "No refusal of
DepMag's own for an outside target, but one" becomes: ADR-0012's
refusal, and the two refusals of a target that ADR-0013 adds to §2.1's
list, one for the module the Go command places a matched package in and
the other the cache stop of §9.4; ADR-0013's
check of every listed package is a check on the collected build and not
a refusal of a target; no pattern is refused merely for lying outside
the analysis root. "No
`std:` label ends in
`...`" does not hold where `GOROOT` lies inside a workspace member.

## Amended by ADR-0014

D1 and N1 define an error message as anything DepMag writes to standard
error. Read both as: what a run that exits 2 writes to standard error,
which is all it prints. A run that exits 0 can also write §2.2.1's warning
about inherited `GOFLAGS` entries there. That warning is neither a result
nor an error message: it shows no entry's value, and it withholds a flag's
name that §2.2.1 does not let it print. What a result and an error message may show is unchanged.

## Amended by ADR-0015

D1, N1 and the section above say that an error message is all that a run
that exits 2 prints. A run that exits 2 because standard output could not be
written in full can also have written a beginning of what it would have
printed. That is neither a result nor an error message, and it shows none of
the paths that a result never shows. What a result and an error message may
show is unchanged.
