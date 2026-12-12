# ADR-0013 — How a `...` pattern outside the analysis root is named, and when a run stops instead

**Status:** Proposed
**Date:** 2026-12-12

Would amend §§2.1, 9.1.1, 9.4, 11 and 16 and the Accepted ADR-0001,
ADR-0003, ADR-0011 and ADR-0012 on acceptance. This record proposes the
specification text and lists the ADR lines that change. It applies none of
them, and it changes no product code: this is phase 1 of the candidate
`candidate/d69c`, which writes this draft, the search DEFECTS.md D69 calls
for, and a focused set of regression tests, and then stops for the owner.
Every measurement here used go1.27.1 and no other Go version, and the Go
command's source was read at go1.27.1 only, most of it by the reviews,
whose reading is relayed.

Every citation of the specification, the ADRs, the code and the tests is
pinned to `b533899` (`b5338990d6a93eacb9e4e4a57d88e4f31c8fa7e3`), the commit
this candidate branched from. Every measurement used go1.27.1,
darwin/arm64, with `GOPROXY=off GONOPROXY=none GOSUMDB=off
GOTOOLCHAIN=local`.

The file system the tests ran on folds letter case (**measured**: on it
`o/MC` and `o/mc` are one folder, by `os.SameFile`). Nothing here was run on
Linux, on a file system that keeps letter case apart, or with Go 1.26.x:
that coverage is owed before release (the owner's answer of 2026-12-11,
below). Native Windows is not supported (`spec/depmag_spec.md:3449-3451`,
read).

Each fact below is labelled: **measured** (run by this candidate at the
commit named), **read** (read by this candidate in the file named),
**relayed** (taken from another record or from a search agent's report, and
not re-run here) or **inferred**.

## Decision question

§9.4 writes the label of a `...` pattern outside the analysis root "as the
import path of the directory before its first element containing `...`"
(within `spec/depmag_spec.md:2590`, read). That rule has no answer where the
folder the pattern starts in is not a package of the module the pattern's
packages belong to, as for `../o/modcache/...` where a member `o` holds a
module cache. On such stable projects main either fails with an internal
invariant, stops with a message that is false, or records a label naming
the wrong module (measured, below). DEFECTS.md D69 also records that the
one-directory stop of D68 contradicts sentences of the specification and of
ADR-0011 and ADR-0012 that say no outside target is refused.

How is such a pattern named, and when does a run stop instead of naming it?

## The rulings this record drafts

The owner's first ruling of 2026-12-11, verbatim:

> Start d69c from main. Close the wording defect and fix the demonstrated
> outside-target naming failures on clean projects. DepMag uses the package
> and module information Go supplies for the selected target. The user is
> responsible for verifying that the dependency copies and vendor metadata
> are trustworthy.
>
> Keep D68 and D25. If Go assigns a package to a module and the package's
> import path falls outside that module's path, report the package and
> module, including when the package was only imported. Describe the
> inconsistency without attributing it to a hand edit. If Go reports the
> edited parent-module assignment in EDITP, DepMag uses it and documents
> that limitation.
>
> Keep D24 for folder and workspace facts the outside-target label depends
> on. If a folder needed for the label disappears, or the workspace records
> needed for the label disagree, report what DepMag observed. Say that
> something changed during the run only when the observations establish it.
>
> Defer comparisons against downloaded sources, vendor rebuilds, and cache
> fingerprints. Track the evidence about writes separately. Do the full
> search of the spec, Accepted ADRs and tests that D69 calls for, and give
> the new candidate a focused set of regression tests.

The owner's two answers of 2026-12-11 that followed it, verbatim:

> Yes. Approve the list with the three corrections. E2 belongs at naming,
> limited to workspace facts the label depends on.

> A. Run B′ after existing collection and configuration validation succeed,
> before returning a result. With --tests=only, run it once over both
> successful listings. Keep D68 and the agreed stop for directly matched ...
> targets at naming.

The owner's second ruling of 2026-12-11. This is an **excerpt**, from the
ruling's second sentence on, verbatim, as the handoff relays it:

> Assume the project and its paths stay stable during a DepMag run. Fix the
> demonstrated naming errors on stable projects. Keep the existing errors
> and the agreed package-to-module check on Go's records. If DepMag cannot
> name a target from the information it has, give a clear error. Drop the
> proposed checks for changes during a run, along with their tests and
> precedence rules.

The owner's three answers of 2026-12-11 to this candidate's questions on
its first draft, verbatim:

> 1. Yes. Keep B’s previously approved wording. B′ and the fallback naming
> error can come back as drafts.

> 2. Yes, for this draft round. Record exactly what was tested. Linux and
> Go 1.26.x coverage is still owed before release.

> 3. Yes, with a filesystem check. Skip the case-alias test when the two
> spellings don’t refer to the same folder. Use what the fixture observes
> on disk to decide whether the case applies.

The owner's three decisions of 2026-12-12, verbatim, each after the
question it answers (the questions as the handoff relays them):

1. Which module names a `...` pattern when more than one reported module
   folder holds its start folder. Option 3 was "the module the Go command
   places the start folder's own package in, with D14 where the start
   folder is not a package".

> 3. Use the start folder’s own package when Go’s existing listing
> identifies it unambiguously. If the listing gives no unique answer, use
> D14’s nearest-folder rule and byte-order tie-break.

2. The error for a pattern the naming rules give no label. Option 2 was "an
   internal error in main's form for conditions that should never happen,
   its message still saying what DepMag has, with no §11 row".

> 2. Keep it as an internal consistency guard. The evidence so far says Go
> rejects the pattern before this point. If Go accepts it and DepMag still
> can’t name it, the message should state those two facts and name the
> starting folder. That gives the user something useful to report.

3. B′'s message.

> Approve with B’s verb. Use the same wording for the same
> package-to-module relationship.

> The existing depmag: CLI prefix stays.

The owner's fourth decision of 2026-12-12, verbatim, after its question as
the handoff relays it. The words in square brackets are the handoff's. The
rerun the answer reports is relayed.

4. Does "Go's existing listing identifies it unambiguously" cover a package
   the Go command reports in the vendor directory? Option (a) was "by the
   package's reported directory only"; option (b) was "also by the module's
   reported folder joined with the package's path within the module".

> (b). I reran all four vendor-mode layouts with Go 1.27.1 on macOS. In
> each, the module folder and the package’s path within it uniquely
> identify the starting package in a.example/x. That gives the same label
> with and without /..., using information Go already returned. Use only
> packages matched by that specific pattern. If those records give no
> unique answer, use D14. Claude [the owner's advisor] is right that,
> under (b), these four fixtures test the starting-package rule. D14 needs
> separate coverage.

### What the second ruling replaces (the handoff's reading, relayed)

The reading below is the handoff's, not the owner's words; the
owner's words govern, and a place that reads otherwise goes to the owner.

- **Replaced:** the third paragraph of the first ruling ("Keep D24 for
  folder and workspace facts …"), and with it the second sentence of the
  first answer above ("E2 belongs at naming …").
- **Dropped, with their tests, cases and order rules:** the first draft's stops C,
  F and E2, and E1 as a stop saying the workspace changed; D24's stops;
  D27's lookups before and after the listing; D9.4; D17's clause "; it was
  removed or changed while DepMag ran"; D37; D54's order between a project
  problem and a change, with its limit; D14's fifth item; D22's tests; and
  every other test, case or wrapper that changes a file or a link during a
  run or asserts a stop for such a change. A stable layout among them stays
  as a control.
- **D20's limit becomes an assumption:** the project and its paths stay
  stable during a run.
- **Kept:** every existing error in its place, main's check that the two
  loads of `--tests=only` agree on the build context included (read:
  `internal/collect/reported.go:165-170`, "A file changed between the two
  loads reaches this (DEFECTS.md D67)"); B; B′ where the owner's answer A
  puts it, with D53 and D55; D9.3's typed order among B stops and D14; the
  naming rules; D11; D12 and D26; D6, D9.7, D18, D42; D31; D35; section 4.4.
- **Fixed, not kept:** main's internal invariants "a matched package's
  directory is not below the pattern's" and "a matched package's import
  path is shorter than its directory", and the false "DepMag cannot label
  it and stops", wherever they occur on a stable project.
- **Added:** an error for a pattern the naming rules give no label, which
  the owner's decision 2 of 2026-12-12 makes an internal consistency guard.

"The three corrections" the first answer approves are, as the owner
approved them with the list (relayed from the handoff, verbatim):

> 1. D14 stays whole. My entry kept only its stop order, but D14 also fixes
> how the label is chosen (d69 record 165-173 at 4efe355): "remainders are
> counted in path elements; a tie goes to the module path first in byte
> order, with `std` counted as such". Corrected entry: keep D14. Only "R4's
> order within one pattern" narrows, to the stops that remain. "The first
> folder whose lookup failed" now reads as the first folder that is gone
> (d69b record 232-236).
>
> 2. D24, D27 and E2 narrow to what the label can depend on, and D22's
> tests get their expected results worked out again. My trigger for E2,
> "runs that name an outside target", was too broad. Your ruling ties it to
> "the workspace records needed for the label". Some old tests stop even
> where the label can't change, for example d69 dotsroute_test.go:1190-1191
> at 4efe355: "D21: a pattern whose label would not use q's folder stops
> all the same". Those layouts stay as controls, now expecting the normal
> label. That change follows from your narrowing of 2026-12-11, not from
> wanting a test to pass.
>
> 3. D54 keeps its condition. d69b record 885-888: "When both findings are
> established and independent, report the project problem first. If a check
> discovers that a folder it relied on has disappeared, report that change
> before drawing a conclusion from what it read there." D9.3's typed order
> still applies among the B stops.

After the second ruling (the handoff's reading): correction 1 stands
without its last sentence; correction 2 is replaced; of correction 3 the
last sentence stands.

Nothing else in this record is an owner decision. The wordings of B and of
B′ are approved. The rule's wording, the guard's message, the proposed
specification text and the definitions this record gives the decisions'
terms are this candidate's proposals.

## Evidence

Two earlier candidates worked on D69. Both are evidence only and neither is
merged or changed by this candidate:

- `candidate/d69` at `4efe355fd2465acc585cbbfe259ad95ba7839ff9`, record
  `docs/decisions/ADR-0013-outside-module-stop.md` at that commit.
- `candidate/d69b` at `5139a19dfee28bdb32f0a556c7bbd834db3bbffe`, record
  `docs/decisions/ADR-0013-outside-module-stop.md` at that commit.

The decision numbers D1 to D60 and P1 to P3 used below are those records'
(read in `candidate/d69b`'s record). They are not DEFECTS.md's numbers,
except D68 and D69, which are DEFECTS.md's.

## The rule proposed

### The assumption

The project and its paths stay stable during a DepMag run (the second
ruling). This record adds no detection of a change during a run. It does
not say that DepMag detects none: main's check that the two loads of
`--tests=only` agree on the build context stays as it is, with its tests.

### Scope

The rule names a filesystem-path pattern that contains `...`, whose
rendering lies outside the analysis root, and that §9.4's vendor rule
(ADR-0012) does not label. A pattern naming one directory keeps §9.4's
rule: the import path the Go command gives its package (D5, D7, D8).

### Naming

The **start folder** is the directory before the pattern's first element
containing `...`, as the Go command's canonical form of the pattern spells
it, taken with the directory the pattern was typed in.

1. **The start folder's own package** (the owner's decision 1 of
   2026-12-12). Where the Go command's listing identifies it unambiguously,
   that package names the pattern: the label is formed from its import
   path as the Go command reports it, as §9.4 forms a `...` label today.
   That is `module:`, the path of the module the Go command places the
   package in, `:`, and the import path below the module's path followed by
   the rest of the pattern; for a standard-library package, `std:`, the
   import path and the rest of the pattern.

   **"Identifies it unambiguously", defined** (the owner's decisions 1 and
   4 of 2026-12-12). Take the records of the listings DepMag already
   takes; no Go command is added.

   - **Which records count.** A record counts only where that specific
     pattern matched the package itself (the pattern's canonical form is in
     the record's `Match`) and the record is no copy built for a test
     (`ForTest` is empty: main's `targetLabel` leaves those out, read,
     `internal/collect/target.go:277-284`). A package another typed pattern
     matched does not count for this one.
   - **The one folder each counting record gives**, by the kind of record:
     - a regular package: the package directory the Go command reports
       (`Dir`);
     - a vendored package: the folder the Go command reports for its
       module (`Module.Dir`, or `Replace.Dir` where the module is replaced
       by a directory), joined with the package's import path below the
       module's path. Where the Go command supplies no module folder, the
       record gives no starting-package match. A vendored record is never
       compared by the vendor copy's reported directory.
   - **How a vendored record is recognised (proposed).** Its module is not
     a main module, and the Go command reports no directory for the module
     itself (`Module.Dir` is empty). **Measured:** in vendor mode that is
     every package of another module, a directory replacement's included,
     for which only `Replace.Dir` is reported; in module mode it is none,
     since `Module.Dir` is reported there for the cache's modules and for
     replacements alike. So the module folder a vendored record gives is,
     in what was measured, always `Replace.Dir`.
   - **When it matches.** A record's folder **is** the start folder where
     the two are the same folder: equal as written, or equal once symbolic
     links are resolved on both sides.
   - The listing identifies the start folder's own package where exactly
     one counting record's folder is the start folder. It gives **no
     unique answer** where none is, or where more than one is. None is
     where the start folder holds no package the pattern matched, and
     where the package there is vendored and its module has no reported
     folder, as a module-cache folder's package in vendor mode (measured,
     below): the pattern then keeps the member's form.

2. **A module's folder (D14).** Where the listing gives no unique answer:
   take the folder the Go command reports for the module of each package
   the pattern matched itself (`Module.Dir`, or `Replace.Dir` where the
   module is replaced by a directory), and `GOROOT/src` where the pattern
   matched a standard-library package. A folder holds the start folder
   where the start folder is that folder or lies below it by whole path
   elements, under one of the Go command's own four comparisons, tried in
   the Go command's order (`search.InDir`; relayed from the earlier records
   and from the semantic review, which read it in go1.27.1's source): both
   as written; the start folder resolved through symbolic links against the
   folder as written; the start folder as written against the folder
   resolved; both resolved. The first of the four that succeeds supplies
   the path below the folder: the start folder's as the pattern spells it
   where that comparison takes the start folder as written (the first and
   the third), and the resolved start folder's where it resolves it (the
   second and the fourth). A main module's folder is compared as written
   only (relayed: the earlier candidates measured on go1.27.1 that the Go
   command matches a main module's directory lexically). Among the folders
   that hold the start folder, the one with the fewest path elements below
   it names the pattern; on a tie, the module whose path sorts first in
   byte order, `std` counted as a path. The label is `module:`, the
   module's path, `:`, and the start folder's path below that folder
   followed by the rest of the pattern; for `GOROOT/src` it is `std:` and
   that path.
3. **A workspace member's folder.** Where no module folder holds it, the
   workspace member whose folder holds the start folder as written names
   it, the innermost where members nest, in the same form.

Where none of the three gives a label, DepMag's internal guard reports it
(below).

In step 3, and in step 2 where the comparison that succeeds takes the start
folder as written, the path below the folder is written as the pattern
spells it: its letter case, `@`, a version and the module cache's `!`
escapes are kept (D8, D39). Where the typed spelling and the spelling on
disk differ, as `MC` typed for a folder `mc` on a file system that folds
letter case, the typed one is written, so two spellings of one folder give
two labels (D8); so do two spellings through a link inside a module (D3).
Where step 2's comparison resolves the start folder through a link, the
path is the resolved folder's, which the pattern need not spell: for
`../o/r/q@v1/lnk/x...`, where `o/r` links to the replacement's parent and
`lnk` to `sub`, the label is `module:dep.example/q:sub/x...` (layout LREPR;
the Go command's records measured, the label worked by hand).

Unchanged: a pattern naming one directory, a pattern the vendor rule labels
(ADR-0012), and B, which is checked before a pattern is named.

### Two module folders that hold one start folder (measured)

A semantic review of this record's draft found layouts the Go
command accepts in which one `...` pattern matches packages of two modules
and both modules' reported folders hold the start folder. This candidate
built them (`TestTheStartFoldersOwnPackageNamesThePattern`). m requires
`a.example/x` and `b.example/y`, replaced by the directories
`o/third/x@v1` and `o/other/y@v1`; y holds `c/c.go` and `c/p/p.go`, x holds
`real/vendor/v.go` and `real/vendor/p/p.go`; one link joins them:

| Layout | Link | Pattern | Packages matched, with the directory the Go command reports |
|---|---|---|---|
| V1 | `x@v1/vendor` → `y@v1/c` | `../o/third/x@v1/vendor/...` | `a.example/x/vendor` at `x@v1/vendor`; `b.example/y/c/p` at `y@v1/c/p` |
| V3 | `x@v1/a/vendor` → `y@v1/c` | `../o/third/x@v1/a/vendor/...` | `a.example/x/a/vendor` at `x@v1/a/vendor`; `b.example/y/c/p` at `y@v1/c/p` |
| V4 | `y@v1/k` → `x@v1/real/vendor` | `../o/other/y@v1/k/...` | `a.example/x/real/vendor` at `x@v1/real/vendor`; `b.example/y/k/p` at `y@v1/k/p` |
| V5 | `y@v1/k` → `x@v1/vendor`, a real directory holding `v.go` and `p/p.go` | `../o/other/y@v1/k/...` | `a.example/x/vendor` at `x@v1/vendor`; `b.example/y/k/p` at `y@v1/k/p` |

**Measured**, per layout (`go list -pgo=off -deps`, exit 0 each):

| Layout | The start folder's own package | How its directory is reported | Identified? | Label under step 1 | The folder rule alone | Main today |
|---|---|---|---|---|---|---|
| V1 | `a.example/x/vendor` | as the start folder is typed (the link itself) | yes, as written | `module:a.example/x:vendor/...` | the same (a tie, byte order) | the same, exit 0 |
| V3 | `a.example/x/a/vendor` | as typed | yes, as written | `module:a.example/x:a/vendor/...` | `module:b.example/y:c/...` | step 1's label, exit 0 |
| V4 | `a.example/x/real/vendor` | as the link's target, not as typed | yes, once links are resolved | `module:a.example/x:real/vendor/...` | `module:b.example/y:k/...` | internal invariant, "a matched package's directory is not below the pattern's" |
| V5 | `a.example/x/vendor` | as the link's target | yes, once links are resolved | `module:a.example/x:vendor/...` | the same (a tie) | the same internal invariant |

The "folder rule alone" column is worked by hand from step 2 (inferred; the
semantic review worked the same labels).

**In vendor mode (measured).** The same four layouts with `go work vendor`
run in `w`; m imports the two packages each pattern matches, since the Go
command refuses a pattern matching a package the vendor directory lacks.
`go list -pgo=off -deps` exits 0 for all four. Each pattern matches the
same two packages. The Go command reports both in `w/vendor/…`, reports no
directory for either module itself, and reports the replacement
directories, `o/third/x@v1` and `o/other/y@v1`:

| Layout | Record of `a.example/x` | Its module's folder joined with its path within the module | Is it the start folder? | Record of `b.example/y`, joined the same way | Label | Main today |
|---|---|---|---|---|---|---|
| V1 | `a.example/x/vendor` | `o/third/x@v1/vendor` | yes, as written | `o/other/y@v1/c/p`: no | `module:a.example/x:vendor/...` | internal invariant, "a matched package's directory is not below the pattern's" |
| V3 | `a.example/x/a/vendor` | `o/third/x@v1/a/vendor` | yes, as written | `o/other/y@v1/c/p`: no | `module:a.example/x:a/vendor/...` | the same invariant |
| V4 | `a.example/x/real/vendor` | `o/third/x@v1/real/vendor` | yes, once links are resolved | `o/other/y@v1/k/p`: no | `module:a.example/x:real/vendor/...` | the same invariant |
| V5 | `a.example/x/vendor` | `o/third/x@v1/vendor` | yes, once links are resolved | `o/other/y@v1/k/p`: no | `module:a.example/x:vendor/...` | the same invariant |

So in vendor mode too exactly one counting record is the start folder's
own, in `a.example/x`, and the labels are those of module mode. Compared by
the vendor copy's reported directory, no record would match, and the
folder rule would name `b.example/y` for V3 and V4 (worked by hand by both
reviews, relayed).

**V1, V3, V4 and V5 agree with their one-directory controls in both
modes.** The pattern naming the start folder as one directory is labelled
`module:a.example/x:vendor`, `module:a.example/x:a/vendor`,
`module:a.example/x:real/vendor` and `module:a.example/x:vendor` (measured
at main, exit 0, in module mode and in vendor mode). This record does not
claim that every pattern on a folder gets that module. Each pattern is
named from the packages it matched itself, so a narrower wildcard on the
same start folder can get another: in V3,
`../o/third/x@v1/a/vendor/p...` matches `b.example/y/c/p` alone, no
counting record is the start folder's own, and the folder rule names it
`module:b.example/y:c/p...` (records measured, label worked by hand); in
V4, `../o/other/y@v1/k/p...` is `module:b.example/y:k/p...` (measured at
main, exit 0, typed alone and typed after `../o/other/y@v1/k`). So one
start folder is named by `a.example/x` with `/...` and by `b.example/y`
with `p...`. That follows "Each pattern is labelled from the packages it
matched itself" (`spec/depmag_spec.md:2590`, read) and the owner's "Use
only packages matched by that specific pattern".

**Which records count, measured.**

- *A copy built for a test.* V3 and V4 with a test file in each package a
  start folder can be, listed with `-test`: the Go command lists the start
  folder's package twice, the second, `a.example/x/a/vendor
  [a.example/x/a/vendor.test]`, with the same directory, the same pattern
  in `Match`, and `ForTest` set. Counting it would give two records, no
  unique answer, and the folder rule's `b.example/y`. At main V3 with
  `--tests=include` and with `--tests=only` gives
  `module:a.example/x:a/vendor/...`, exit 0, which the rule keeps; V4 gives
  the internal invariant.
- *A package another pattern matched.* V3 with
  `../o/third/x@v1/a/vendor` and `../o/third/x@v1/a/vendor/p...` typed
  together: `a.example/x/a/vendor` carries only the one-directory pattern
  in `Match`, `b.example/y/c/p` only `p...`. Counting the first for
  `p...` would name `a.example/x`.

**A vendor tree made by hand (measured).** Layout MCV with
`w/vendor/dep.example/q/sub` replaced by a link to
`o/modcache/dep.example/q@v1.0.0`. `go list -pgo=off -deps
../o/modcache/dep.example/q@v1.0.0/...` exits 0 and lists `dep.example/q`
at `w/vendor/dep.example/q` and `dep.example/q/sub` at
`w/vendor/dep.example/q/sub`, with no directory for the module and no
replacement. Followed through the link, sub's reported directory is the
start folder, so comparing a vendored record by its directory would name
`module:dep.example/q:sub/...`, where the folder is q's own. Under the
definition both records are vendored and their module has no reported
folder: neither matches, no module folder holds the start folder, and the
member names it, `module:example.com/o:modcache/dep.example/q@v1.0.0/...`,
as in MCV (the records measured; the label follows from the rule, and is
pinned by `MCV-a-vendor-copy-linked-by-hand`). Main gives the internal
invariant. This checks naming from the Go command's records only; it
verifies nothing about the vendor tree, which is the user's responsibility
(the first ruling).

**The two methods differ** for V3 and V4: step 1 names `a.example/x`, the
folder rule `b.example/y`. Step 1 governs by the owner's decision. This
candidate found no other approved rule the difference conflicts with:
"Each pattern is labelled from the packages it matched itself"
(`spec/depmag_spec.md:2590`, read) holds under steps 1 and 2. Under step
3 the member that names a pattern need not be the module of a package it
matched, as for `../o/modcache/...`; S8 rewrites that sentence.

**Existing expectations, re-derived (measured).** With a temporary probe,
not committed, each `...` filesystem pattern a test types was listed with
the Go command and step 1 applied by the definition above, before this
round's new cases were added.

- This candidate's two files, through `drLabels`: 215 patterns. For 127
  the listing identifies the start folder's own package and its label is
  the one the test already expects, two of them through a vendored record
  and its replacement's folder (REPV and RWORKV, `../o/third/q@v1/...`).
  For 86 no counting record's folder is the start folder, and the
  expectation is steps 2 and 3's. Two are vendor-rule patterns,
  `../o/vendor/...` and `../o/vendor/corp.example/y/...`, which keep their
  `vendor:` labels.
- Main's own label tests, through `outsideFixture.run`
  (`TestOutsideTargetsAndTypedPathsFixture`, which holds
  `outsidetarget_test.go`'s runs, 13 and 19 among them, and
  `vendorlabel_test.go`'s cases, 9, 23, 30, 46 and 49 among them): 69
  `...` patterns in runs that exit 0, those inside the analysis root
  included. For 6 the listing identifies the start folder's own package
  and its label is the recorded one. For 61 it gives no unique answer.
  For 2, both `./app/vendor/example.com/dep/...`, a package is identified
  and the recorded target is the pattern itself: that pattern lies inside
  the analysis root, outside this rule's scope. The test passes at the
  tip.
- `internal/collect/rebase_test.go` feeds `renderTarget` records without
  directories or module folders, so it cannot be listed; it is in "The
  search", below.

No listing gave more than one. **No expectation changes.**

**Not tested by a layout, stated:**

- **"More than one counting record"** was produced by no layout. The code
  round's unit test, with controlled records, pins that it goes to step 2.
- **D14's choice among several folders** has no layout of its own. V1, V3,
  V4 and V5 do not test it, in either mode: the listing identifies the
  start folder's own package in all eight, so step 2 is never reached
  there (the owner's decision 4: "these four fixtures test the
  starting-package rule. D14 needs separate coverage"). Compared by the
  vendor copy's directory instead, the vendored four would reach it; the
  definition does not compare that way. This candidate looked for a layout the Go command accepts in
  which more than one reported module folder holds the start folder and
  the listing gives no unique answer, and found none. **Inferred** why, and
  not a proof: in every layout measured, the packages a pattern matched
  below its start folder all belong to one module, and only the start
  folder's own package can belong to another; that package is identified
  whenever its module has a reported folder, and where it has none it adds
  no folder to choose among. A pattern that leaves the start folder's own
  package out, as `p...`, matched one module's packages in each layout.
  D14's choice is therefore pinned only by the code round's unit test,
  with controlled records: the nearest folder, the byte-order tie, and
  `std` counted.
- **Step 1 before D14, where the two would differ and byte order would
  not side with step 1.** In V3 and V4 the folder rule would name
  `b.example/y`, and `a.example/x` also sorts first in byte order, so
  these layouts cannot tell step 1 from "the first module in byte order
  among the holding folders". With x renamed to sort after y the Go
  command gives each pattern to y's packages alone (relayed from the
  fixture review, which measured it). The same unit test pins that step 1
  decides where the start folder's own package's module does not sort
  first.

**The folder rule's comparisons, each reached by a layout (the Go
command's records measured; main gives the internal invariant; the labels
follow from step 2):**

| Layout | Pattern | Package matched, and its module's reported folder | Comparison | Label |
|---|---|---|---|---|
| MCLK (`o/mc` links to `../gmc`, the module cache) | `../o/mc/dep.example/q@v1.0.0/s...` | `dep.example/q/sub`; `gmc/dep.example/q@v1.0.0` | the second: the start folder resolved, the folder as written | `module:dep.example/q:s...` |
| MCOL (GOMODCACHE set through the link `olink`) | `../o/modcache/dep.example/q@v1.0.0/s...` | `dep.example/q/sub`; `olink/modcache/dep.example/q@v1.0.0` | the third: the folder resolved, the start folder as written | `module:dep.example/q:s...` |
| MCOL (`o/mcl` links to `modcache`) | `../o/mcl/dep.example/q@v1.0.0/s...` | the same | the fourth: both resolved | `module:dep.example/q:s...` |
| LREPX (replacement written through `olink`; `lnk` links to `sub`) | `../o/third/q@v1/lnk/x...` | `dep.example/q/lnk/x`; `olink/third/q@v1` | the third, which gives `lnk/x...`; the fourth first would give `sub/x...` | `module:dep.example/q:lnk/x...` |
| LREPR (`o/r` links to `../third`; `lnk` links to `sub`) | `../o/r/q@v1/lnk/x...` | `dep.example/q/sub/x`; `third/q@v1` | the second, which gives `sub/x...` | `module:dep.example/q:sub/x...` |

Each pattern matches no package in its start folder, so step 1 gives no
unique answer. The patterns ending in `/...` on the same start folders are
named by step 1 since decision 1.

### The stops

Each is exit 2 with nothing on standard output and no result.

| Stop | When | Checked | Wording |
|---|---|---|---|
| B | The Go command places a package that a filesystem-path pattern outside the analysis root matched itself in a module whose path its import path is not within, by whole path elements. Patterns naming one directory (D68) and `...` patterns (D5), the vendor rule's included. | At naming, before the pattern is named | Approved |
| B′ | B's condition for any other package the Go command lists, one only imported included (D25), in `surface`, `impact` and `who`. | Once, after every collection the run takes and graph-dependent validation succeed; immediately before the result is returned | Approved |

"Within, by whole path elements" is: the import path equals the module's
path, or begins with it followed by `/`. A standard-library package and a
package the Go command gives no module are not compared (§4.3.1's
no-module packages keep their handling).

No message attributes what it reports: none says a file was edited by hand
(the first ruling), and none says anything changed while DepMag ran (the
second).

### The internal guard

The owner's decision 2 of 2026-12-12. Where the Go command accepted a
`...` pattern in the rule's scope and none of the three naming steps gives
a label, DepMag reports an internal consistency error, in the form main
uses for internal invariants (read, `internal/collect/target.go:173-174`:
"internal invariant violated (not a user error): target pattern %d has no
Match value, although every pattern resolved"). Its message states that the
Go command accepted the pattern, that DepMag cannot name it, and the start
folder; it attributes nothing and claims no change. It is not a user-facing
stop: it has no §11 row and is not among §9.4's stops.

**No accepted layout reached it in the go1.27.1 evidence**, and why:

- **Relayed** from both reviews' reading of go1.27.1's source
  (`cmd/go/internal/search/search.go:313-342`, `MatchDirs`): the Go command
  refuses a `...` directory pattern, "directory … is outside module
  root", unless the directory it starts in lies, as written, at or below a
  main module's root, which in a workspace are the members.
- **Measured:** `TestAPatternAboveEveryMemberIsTheGoCommandsRefusal`
  (members `w/m` and `x/o`, patterns `../x/...` and `../x/modcache/...`,
  in vendor mode too: "directory prefix ../x does not contain modules
  listed in go.work or their selected dependencies") and
  `TestTheDotsRouteReportsTheGoCommandsRefusal/outside-every-member`.
- **Inferred:** for every `...` pattern the Go command accepts, a member's
  folder holds the start folder as written, so step 3 names it; the guard
  is reached only if DepMag and the Go command read a folder differently.

Go 1.26.x was neither read nor tested. D2 of the earlier records, no error
on a valid setup, therefore holds on the go1.27.1 evidence (inferred).

The code round's unit test, with controlled records, pins the guard's
message and that it claims no change, and that B comes before it on one
pattern.

### Order of errors

- Today's errors before naming keep their order and place: stage 2, the
  zero-match check, the vendor refusal, configuration discovery (read:
  `internal/collect/collect.go:428-441` calls `ownership.Discover` and then
  `renderTarget`).
- At naming, in the first collection, patterns are taken in typed order,
  and the first that stops ends the run; its position counts every typed
  pattern. Within one pattern B comes first, naming the first failing
  package in byte order of import path; then naming: the start folder's
  own package, the folder rule, the workspace member, and last the guard.
- Graph-dependent validation runs after naming, as today
  (`spec/depmag_spec.md:2487-2488`, read: "Graph-dependent validation of
  the configuration (§4.6) runs after this"). So a stop at naming is
  reported before a validation finding, for a pattern naming one directory
  and for a `...` pattern.
- With `--tests=only`, an error met in the second collection, a naming
  error included, is reported through the existing diagnostic of that load
  (read, `internal/collect/reported.go:159-163`: "--tests=only reports the
  surface this target reaches only because tests are enabled, which needs
  the same target loaded without its tests, and that load failed: %w").
  Main's check that the two loads agree on the build context
  (`reported.go:165-170`) stays.
- B′ runs once, after every collection the run takes has succeeded and
  after graph-dependent validation, immediately before the result is
  returned. It names the first failing package in byte order of import
  path over every record it covers. It therefore runs before `impact` and
  `who` handle their subjects, which they do after collection returns
  (read, `cmd/depmag/main.go:171-198`).
- So a naming error and a B′ condition in one run give the naming error; a
  validation finding and a B′ condition give the finding; a B′ condition
  and a subject `impact` or `who` rejects give B′.

### Where B′ runs, and what it covers

(a) After `ownership.Classify`'s graph-dependent validation and the rest of
collection succeed, immediately before `Collect` returns its result (read:
the return is after `internal/collect/collect.go:640-644`). It is not a
step of §9.1.1's order block, which ends before graph-dependent validation.

(b) It covers every record of every listing the run took. With
`--tests=include` that is the one test-aware listing. With `--tests=only`
DepMag takes two listings (read: `runtimeSurface`,
`internal/collect/reported.go:156-183`, calls `Collect` again with the
tests excluded), and B′ runs once, over the records of both, after both
succeeded.

(c) Today `runtimeSurface` keeps only a set of import paths from the second
listing. For B′ to run once over both, the inner collection must not run
B′ itself and must hand its records' package and module paths back. That
needs a change in `internal/collect/reported.go`, a non-test Go file beyond
the three the earlier record's D6 named. The owner's approval of the code
round is asked to cover it. On a stable project the listing with tests
holds every package the other holds (**inferred**), so no layout separates
the two listings; the code round adds a unit test with controlled records
of two successful listings, and one of an error met only in the second
collection.

(d) No listing is added: B′ reads the records of the listings §10 already
requires. §9.1.1's "No second collection is required"
(`spec/depmag_spec.md:2485`, read) is about configuration discovery and
stays true as written.

(e) A record of a package built for a test (D53) is compared by the import
path of the package it is a copy of, taken from the record's structured
fields (`ForTest`, and the importer's `ImportMap`), never from the
bracketed name (§10.3). No layout can tell the two sources apart, since
both give the same path. The generated test program (`p.test`) and a
package's tests written as a separate package (`p_test`) are no package of
any module path and are left out. **Measured:** `go list -deps -test ./p`
on the layout of `TestAPackageListedOnlyAsATestCopyIsRecognised` lists
`dep.example/q [example.com/m/p.test]`, placed in module `dep.example/r`,
and no plain `dep.example/q`; `go list -deps -test ./m` on the layout of
`TestTestProgramsAndExternalTestPackagesAreNotCompared` lists
`example.com/m_test [example.com/m.test]` and `example.com/m.test`, placed
in module `example.com/m`, whose path neither is within by whole elements.

(f) **Listing orders** the byte-order tests rest on, measured by this
candidate except the first row (`go list
-pgo=off -deps`, packages the Go command places in `dep.example/r`
marked):

| Test case | Listing order of the packages concerned | First in byte order |
|---|---|---|
| B, `EDIT-two-packages`, `../o/modcache/...` (relayed from the fixture review, which measured it) | `dep.example/q`, `dep.example/q/sub` (r), `dep.example/r`, `dep.example` (r) | `dep.example`, listed last of the two |
| B, `EDIT-the-first-listed-is-first-in-byte-order`, `../o/modcache/dep.example/q@v1.0.0/...` | `dep.example/q` (r), `dep.example/q/sub` (r) | `dep.example/q`, listed first |
| B′, `the-first-in-byte-order-is-named`, `./m` | `dep.example/q/sub` (r), `dep.example/b`, `dep.example` (r), `dep.example/c`, `dep.example/r` | `dep.example`, listed last of the two |
| B′, `the-first-listed-is-first-in-byte-order`, `./m` | `dep.example` (r), `dep.example/a`, `dep.example/r`, `dep.example/q/sub` (r), `dep.example/z` | `dep.example`, listed first |

So neither "the first failing package listed" nor "the last" passes both
cases of either stop. In each of those four the package named is a prefix
of the other failing one, so "the shortest path first" would pass them.
`EDIT-two-unrelated-packages` (B, `../o/modcache/dep.example/...`) and
`two-unrelated-packages` (B′, `./m`) place `dep.example/a/z` and
`dep.example/b` in `dep.example/r`: neither path begins the other, and the
first in byte order, `a/z`, is the longer.

### Limits, stated

- **The parent-module assignment (EDITP).** **Measured**: with
  `vendor/modules.txt` changed to list `dep.example/q/sub` under module
  `dep.example`, the Go command places the package in module
  `dep.example` (`go list -deps`). The import path is within that module's path, so no stop
  applies; DepMag uses the assignment, and `depmag who ./m
  dep.example/q/sub` prints `sole owner: dep.example` where the layout as
  vendored gives `sole owner: dep.example/q` (pinned by
  `TestTheParentModuleAssignmentTheGoCommandReportsIsUsed`). DepMag does
  not detect it.
- **No comparison with sources.** DepMag does not compare a vendor
  directory with the module sources, rebuild it, run `go mod verify`, or
  fingerprint a cache. The user is responsible for the dependency copies
  and the vendor metadata (the first ruling). Deferred, not in this
  candidate: the earlier records' D28 to D30, D32 to D34, D36, D38, D40,
  D41, D43, D44, D49 to D52, D56, D60 and P2.
- **Changes during a run** are outside the rule: see the assumption.
- **A reported folder that does not exist** is not by itself an error.
  **Measured:** in vendor mode, with a replacement directory removed before
  the run, `go list -deps ./m ../o/...` exits 0 and prints the directory as
  `Replace.Dir`, and DepMag returns `../o/...`'s label, by the package of
  the folder it starts in
  (`TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget`, which
  passes at main). The folder that does not exist is that of a module the
  pattern did not match, so naming never reads it. **Inferred** by both
  reviews: no layout in the rule's scope can do better, since a folder
  that does not exist cannot hold a start folder that exists, and the Go
  command matches no package below it.
- **Writes.** The evidence about what a run writes (the earlier records'
  D45 to D48 and D57 to D59) is the owner's separate item, outside this
  candidate; its record has not been filed yet. D23 went to the owner's
  defect about test time, not to that record.

## Open question for the owner

### Q1. The internal guard's message

A draft, below. It needs the owner's approval before code is written. It
states what decision 2 asks and no more: that the Go command accepted the
pattern, that DepMag cannot name it, and the start folder. It gives
no reason, since none holds in every arm: where more than one counting
record is the start folder's own, "no package is" would be false.

## Messages

After main's `depmag: ` prefix, on standard error. N is the pattern's
position among the typed patterns; P a package's import path; M a module
path; S the start folder as DepMag spelled it.

| Message | Status | Text |
|---|---|---|
| B | **Approved** (D17 of the earlier records; the owner's answer of 2026-12-11: "Keep B’s previously approved wording") | "target pattern N lies outside the analysis root, and DepMag stops: it matched package P, which the Go command places in module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| B′ | **Approved** (the owner's decision 3 of 2026-12-12) | "DepMag stops: the Go command places package P in module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| The internal guard | Draft | "internal invariant violated (not a user error): the Go command accepted target pattern N, which lies outside the analysis root, and DepMag cannot name it; its `...` begins in folder S" |

B replaces main's "DepMag cannot label it and stops" (D9.3: one message for
both kinds of pattern). Wherever this record, the proposed text or a test
states the relationship, the Go command "places" a package "in" a module.
The tests pin B's and B′'s whole messages, with nothing on standard output.
§9.4 permits an error message to show a path (read, within
`spec/depmag_spec.md:2588`: "An error message may show any of these paths,
whole or rewritten").

## The defect at main, measured

Measured at this candidate's tip by running the added and changed tests on
main's code (the candidate changes no product code, so its tree runs
main's code): one run of `go test -v` over the 18 top-level tests named in
"The tests this candidate adds". 13 failed and 5 passed. They have 93 leaf
cases (a test or subtest with no subtest of its own): 59 failed and 34
passed. A leaf's result counts the assertions a parent test makes outside
its subtests with the parent, not as leaves:
`TestAnyListedPackageOutsideItsModuleStopsEveryCommand` makes its seven B′
assertions and their seven controls that way. Failed assertions, 191, by
what main does:

| What main does | Where | Failed assertions |
|---|---|---|
| Internal invariant, "a matched package's directory is not below the pattern's" | a label is due, or the packages a pattern matched are asserted | 84 |
| The same invariant | stop B is due | 14 |
| Internal invariant, "a matched package's import path is shorter than its directory" | a label is due | 25 |
| False stop, "DepMag cannot label it and stops", which says that the import path of the directory the pattern starts in is not within a module's path, where the rule gives a label | a label is due | 8 |
| Wrong label, exit 0, naming a module whose folder does not hold the start folder, as `module:dep.example/q:...` for `../o/modcache/...` | another label is due | 26 |
| Exit 0 with a result | a stop is due: B on a `...` pattern (2, one of them on a vendor-rule pattern, labelled `vendor:other.example/...`) and B′ (14) | 16 |
| The subject's error of `impact` or `who` | B′ is due first | 2 |
| B with main's words, "DepMag cannot label it and stops" | B's approved words are due (D9.3) | 16 |

Every failure is expected until the code round. The 34 passing leaves:

- the Go command's own refusals, 17 layouts, one of which, ENV, also holds
  DepMag's own "conflicting module mode" stop, which comes before the Go
  command lists packages;
- the controls and the cases main has no check for, as
  `a-configuration-error-comes-first`, which passes at main because main
  has no B′;
- patterns naming one directory;
- eleven `...` label leaves where main's label from import paths equals
  the rule's (RMOD, TDIR-VEND, REPLNK, VENDV, REP, RWORK, NREPZ, RINCA,
  RINCZ, and V1 and V3 of the two-folder layouts): they guard against a
  regression and do not tell the rule from main;
- the three tests that pin a boundary rather than a change
  (`TestTestProgramsAndExternalTestPackagesAreNotCompared`,
  `TestAPatternAboveEveryMemberIsTheGoCommandsRefusal`,
  `TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget`).

All of them must keep passing after the code round.

## Proposed specification text

Not applied. The text between the markers is what this record proposes;
its hash is reported with each revision, by:

```text
awk '/^<!-- BEGIN PROPOSED TEXT -->$/{f=1;next} /^<!-- END PROPOSED TEXT -->$/{f=0} f' \
  docs/decisions/ADR-0013-outside-target-naming.md | shasum -a 256
```

Every quoted anchor occurs exactly once in `spec/depmag_spec.md` at
`b533899`, except S18's, which occurs once in each of the two rows it names
(**measured** by a count of each quoted string).

<!-- BEGIN PROPOSED TEXT -->

**S1. §9.4, within line 2590. Replace** "a `...` pattern, as the import
path of the directory before its first element containing `...`, followed
by the rest of the pattern, except where the vendor rule below labels it
instead." **with:**

> a `...` pattern, by its starting folder, the directory before its first
> element containing `...`, except where the vendor rule below labels it
> instead. A package the pattern matched itself, a copy built for a test
> not counting, is the starting folder's own where its folder and the
> starting folder are one folder, as written or once symbolic links are
> resolved. Its folder is the directory the Go command reports for it; for
> a package the Go command loads from a vendor directory it is instead the
> folder the Go command reports for the package's module, joined with the
> package's path within that module, and such a package whose module has
> no reported folder is not the starting folder's own. Where exactly one
> package is the starting folder's own, the module is the one the Go
> command places it in, and the pattern is written as that package's
> import path, with the module path and the `/` after it removed, followed
> by the rest of the pattern. Otherwise a folder names it. Among the
> folders the Go command reports for the modules of the packages the
> pattern matched, and the standard library's source folder where it
> matched a standard-library package, a folder holds the starting folder
> where the starting folder is that folder or lies below it by whole path
> elements, under the first that succeeds of the Go command's comparisons
> in the Go command's order: both as written; the starting folder resolved
> through symbolic links; the reported folder resolved; both resolved. A
> main module's folder is compared as written only. Among several, the
> folder with the fewest path elements between it and the starting folder
> names the pattern, and on a tie the module whose path sorts first in
> byte order, `std` counted as a path: the module is that folder's, or the
> label is `std:`, and the pattern is written as the path below the folder
> followed by the rest of the pattern. Where no such folder holds it, the
> workspace member whose folder holds the starting folder as written names
> it, the innermost where members nest, in the same form. The path below a
> folder is the one the comparison that succeeded gives: where it took the
> starting folder as written, the path as the pattern spells it, with its
> letter case and with any version or escape a folder's name carries;
> where it resolved the starting folder through symbolic links, the
> resolved folder's path.

**S2. §9.4, within line 2590. Replace** "`module:`, then the path of the
module the Go command reports for the packages the pattern matched, then
`:`, then the pattern written as an import path within that module with the
module path and the `/` after it removed, which is `.` for the module's own
directory" **with:**

> `module:`, then the path of the module that names the pattern, then `:`,
> then the pattern as written within that module. For a pattern naming one
> directory the module is the one the Go command reports for the package it
> matched, and the pattern is written as an import path within that module
> with the module path and the `/` after it removed, which is `.` for the
> module's own directory; for a `...` pattern both are given below

**S3. §9.4, within line 2590. Replace** "So spellings the Go command
resolves to one package give one label, through symbolic links or not,
while a link inside a module that gives the package a second import path
gives it a second label, as it gives `matched_packages` a second entry; and
a package loaded from `vendor/` is labelled as its import path names it."
**with:**

> So spellings of one directory, or of a `...` pattern's starting folder
> where a package names it, that the Go command resolves to one package
> give one label, through symbolic links or not, while a link inside a
> module that gives the package a second import path gives it a second
> label, as it gives `matched_packages` a second entry; and a package
> loaded from `vendor/` that a pattern naming one directory matched is
> labelled as its import path names it. Where a folder names a `...`
> pattern, two spellings give one label where they give one path below
> that folder, and otherwise two, as two spellings that differ in letter
> case do on a file system that folds case.

**S4. §9.4, within line 2590. Replace** "Outside vendor mode the Go command
matches a directory pattern within one module." **with:**

> A `...` pattern can match packages of more than one module, in vendor
> mode and outside it.

**S5. §9.4, within line 2590. Replace** "the module meant is then the one
whose path sorts first among the modules of the packages that pattern
matched, and the other packages are in `matched_packages`." **with:**

> for the vendor rule below the module meant is then the one whose path
> sorts first among the modules of the packages that pattern matched, and
> the other packages are in `matched_packages`.

**S6. §9.4, within line 2590. Replace** "no version is part of a label."
**with:**

> no version is part of a label's module path; where a folder names a `...`
> pattern, the path below it carries each folder's name as it is, which in
> a module cache includes a version.

**S7. §9.4, within line 2590. Replace** "A label's text after its prefix
names no folder of this machine: it is read from import paths, or, for a
`...` pattern into a member's vendor directory in vendor mode, from the
pattern below that directory, read lexically." **with:**

> A label's text after its prefix names no folder above a module's or a
> member's own: it is read from import paths; or, for a `...` pattern that
> a folder names, from the pattern below the module's or the member's
> folder; or, for a `...` pattern into a member's vendor directory in
> vendor mode, from the pattern below that directory, read lexically.

**S8. §9.4, within line 2590. Replace** "Each pattern is labelled from the
packages it matched itself," **with:**

> Each pattern is labelled from the packages it matched itself, or, for a
> `...` pattern that no package and no module folder names, from the
> workspace member whose folder holds its starting folder,

**S9. §9.4, within line 2590. Replace** "No pattern is refused for lying
outside the analysis root; the refusal above is for the layout it names."
**with:**

> No pattern is refused for lying outside the analysis root. The refusal
> above is for the layout it names, and a run stops, exit 2 with no result,
> in two more cases. First, at naming and before the pattern is named: the
> Go command places a package that a filesystem-path pattern outside the
> analysis root matched itself in a module whose path the package's import
> path is not within, by whole path elements, that is, it neither equals
> the module's path nor begins with it followed by `/`. The diagnostic
> names the pattern's position among the typed patterns, the package and
> the module; patterns are taken in typed order and the first that stops
> ends the run, and within one pattern the package named is the first in
> byte order of import path. This comes before graph-dependent validation
> of the configuration (§9.1.1). Second: the Go command places any other
> package it lists, one only imported included, in a module whose path its
> import path is not within, in any command. The diagnostic names the
> package and the module, the first in byte order of import path, and the
> check is made once, after every collection the run takes and every
> validation of the configuration succeed, immediately before a result is
> returned and so before `impact` and `who` resolve their subject. A
> package listed only as a copy built for a test is compared by the import
> path of the package it copies; a generated test program and a package of
> external tests are not compared; neither is a package the Go command
> gives no module. With `--tests=only`, an error met in the collection
> without tests is reported through that load's own diagnostic. No
> diagnostic attributes what it reports. DepMag uses the package and module
> information the Go command supplies and does not compare a vendor
> directory or a module cache with any other source: where the Go command
> places a package in a module whose path its import path is within, DepMag
> uses that module. The project and its paths are assumed not to change
> while DepMag runs.

**S10. §9.4, within line 2590. Replace** "Paths are read as spelled, not
through symbolic links:" **with:**

> Paths are read as spelled, not through symbolic links, except where a
> `...` pattern's starting folder is compared with a package's directory or
> with a module's folder, below:

**S11. §9.4, within line 2590. Replace** "Its `target` entry is a label,"
**with:**

> Its `target` entry, unless the run stops as below, is a label,

**S12. §2.1, line 118. Replace** "no other filesystem-path pattern that
resolves outside the analysis root is refused for where it lies, and each
is recorded by a label, however far its rendering climbs" **with:**

> no other filesystem-path pattern that resolves outside the analysis root
> is refused for where it lies, however far its rendering climbs, and each
> is recorded by a label unless the run stops over the module of a package,
> as §9.4 says

**S13. §9.1.1, the order block at lines 2453-2461. After the line** "->
read and hash the selected configuration, once" **add:**

> -> label each target pattern outside the analysis root, in typed order
>    (§9.4); a pattern that matched a package placed in a module its import
>    path is not within stops the run

**S14. §9.1.1, after the paragraph that begins at line 2487,**
"Graph-dependent validation of the configuration (§4.6) runs after this",
**add a paragraph:**

> After graph-dependent validation succeeds, and after every collection
> the run takes, every package the run's listings hold is checked against
> the module the Go command places it in (§9.4), immediately before a
> result is returned.

**S15. §9.4, within line 2588. Replace** "Outside it, one is shown only as a
target: as the relative path written beside the label of a target outside
the analysis root, however far that path climbs, and as a suggested
command's target, written relative to the directory it was typed in (both
below)" **with:**

> Outside it, one is shown only as a target: as the path below a module's
> or a member's folder in the label of a `...` pattern that a folder names,
> as the relative path written beside the label of a target outside the
> analysis root, however far that path climbs, and as a suggested command's
> target, written relative to the directory it was typed in (all three
> below)

**S16. §11, line 2825, third cell. Replace** "other than a target's
relative path beside its label and a suggested command's target (§9.4)"
**with:**

> other than the path below a folder in a `...` pattern's label, a target's
> relative path beside its label and a suggested command's target (§9.4)

**S17. §16, principle 27, line 3522. After** "beside the label of a target
outside it, however far that path climbs;" **add:**

> below a module's or a member's folder, in the label of a `...` pattern
> outside it that a folder names;

**S18. §11, lines 2881 and 2882.** In each third cell, **replace** "for a
target the vendor-refusal row does not refuse" **with:**

> for a target that neither the vendor-refusal row nor a stop of §9.4 ends

**S19. §11, line 2884, third cell. Replace** "exit 0; `vendor:` and the
pattern below that directory" **with:**

> exit 0, unless the Go command places a package it matched in a module its
> import path is not within (the stop's row); `vendor:` and the pattern
> below that directory

**S20. §11, new rows:**

> | a `...` pattern outside the analysis root, outside a member's vendor directory | label by starting folder | exit 0; where exactly one package it matched itself is the starting folder's own, through a symbolic link or not, in vendor mode by its module's reported folder and its path within the module, that package's module and import path; otherwise `module:` and the path below the folder of the matched module that holds the starting folder, the nearest and then the first module path in byte order, else below the innermost workspace member's that holds it as written; a pattern above every matched module's folder takes the member's form; letter case and versions kept as typed |
> | a filesystem-path pattern outside the analysis root that matched a package the Go command places in a module its import path is not within | stop | exit 2 with no result, in every command and test mode, for a pattern naming one directory and for a `...` pattern, one the vendor row labels included; before graph-dependent validation; the diagnostic names the pattern's position, the package, the first in byte order of import path, and the module; patterns in typed order |
> | any other listed package the Go command places in a module its import path is not within | stop | exit 2 with no result in every command, after every validation of the configuration and before `impact` and `who` resolve their subject; a package only imported, and one listed only as a copy built for a test, included; the generated test program and external test packages not compared |

Line 2885 keeps its cell whole. Its last clause, "nor for a pattern naming
one directory, which keeps §9.4's import-path rule", stays true.

<!-- END PROPOSED TEXT -->

Places D69 lists, or the rule touches, that are left as they are, each read
at `b533899`:

- `spec/depmag_spec.md:54`, "which for a filesystem-path pattern outside
  the analysis root is a label rather than a pattern": true of every
  result; a run that stops has no result.
- Lines 2575 to 2583, "These must be stripped or normalized at the
  collection boundary and must never reach canonical output" and the list
  "Canonical output excludes: absolute package and module directories,
  GOROOT, module-cache paths, workspace absolute paths, hostnames,
  timestamps": left as they are, read under the existing rules on
  machine-local paths. Canonical output excludes absolute cache
  locations, and still does. A target label may include relative folder
  names beneath the module or member that names it, a folder's name kept
  whole, its version and the module cache's `!` escapes included (D39), as
  `module:example.com/o:modcache/dep.example/q@v1.0.0/...`; S15, S16 and
  S17 say where such a path is shown, and S7's "no version is part of a
  label" is narrowed there. This disposition is the handoff's, relayed.
- Line 118's "§9.4 adds a third": it counts the refusals of a pattern for
  what it is or where it lies, and stays three. §9.4's two stops are about
  the module of a package, and S12 names them where the line says each
  pattern is recorded by a label. That reading is this candidate's
  (inferred); the alternative is to recount the line.
- Within line 2590: the re-basing sentences; "A pattern naming one
  directory is written as the import path the Go command gives the package
  it matched"; the vendor rule's two sentences and its refusal, "a pattern
  naming one directory there, labelled by the import path the Go command
  gives its package, is not refused" included (it is not refused; B can
  still stop it, which S9 and S19 say); the `std:` sentence, "A pattern
  into the standard library … is labelled `std:` followed by that import
  path", which holds under S1 where a package or `GOROOT/src` names the
  pattern (**relayed**, ADR-0011:478-480: the Go command refuses a `...`
  folder pattern below `GOROOT`'s `src` in the layouts measured there;
  this candidate's GRT layout, a `GOROOT` inside a member, is accepted and
  labelled `std:`); "A label contains `:`"; the `target_locations`
  sentences. The examples `module:example.com/dep:q/vendor/...` and
  `module:example.com/olib:VENDOR/example.com/dep/...` are `...` labels
  outside the vendor rule; their fixture cases are unchanged and pass at
  the tip (measured).

## Changes to Accepted ADRs (proposed, not applied)

Each Accepted ADR would gain a dated amendment paragraph, as ADR-0001 and
ADR-0003 did for ADR-0011, and the lines below would be marked as amended
by this record. The amendment paragraphs' text is not drafted here and is
outside the hash: it follows the rule, which still awaits the owner's
approval of the guard's message and of the code round. It is to be written,
inside the hashed block, in the round that puts this record forward for
acceptance, for the owner's approval with it. The lines are those of D69's
list (DEFECTS.md:4017-4072, checked by the search: all 25 ADR-0011 items
and all 18 ADR-0012 items are still at the lines given) together with the
places the search adds.

| Record | Lines | What changes |
|---|---|---|
| ADR-0001 | 215; 420-429 | "only relatively … outside it only as the relative path written beside the label": add the path below a folder in a `...` label that a folder names. |
| ADR-0001 | 257-268 | The acquisition order gains the naming step and the final check; "No second collection is required" stays. |
| ADR-0003 | 260-261; 896-900; 1417-1430 | "recorded by its label": unless the run stops as §9.4 says. |
| ADR-0003 | 360-366 | An absolute `...` pattern outside the root is governed by §9.4's naming too. |
| ADR-0011 | D69's 25 items; and 293-299, 348-350, 363-369, 470-480, 502-528, 535-568, 576-600, 646-659, 866-868, 960, 978, 1004-1006, 1016-1018 | 478-480, "No `std:` label ends in `...`": false where `GOROOT` lies inside a workspace member, which the Go command accepts (layout GRT, measured: `std:errors/...`). 508-520, "The folder part": for a `...` pattern, the import path of the start folder's own package where the listing identifies it, and otherwise a path below a module's or a member's folder, which is read from directories. 524-529, "The owning module": for a `...` pattern, the module of the start folder's own package, else of the folder that names it, else the member; a pattern can match several modules outside vendor mode. A label can carry a version and the cache's escapes in a path below a folder; links are followed for the comparisons; a run can stop. Re-read against decisions 1 and 4 (relayed, one agent, every range read at `b533899`), these also change: 540-563 and 861-865, "spellings the Go command resolves to one package give one label" and one `target` per analysis: where a folder names a `...` pattern, two spellings can give two labels (D8). 569-570 and the vendor clause of 978, "A package loaded from `vendor/` is labelled by its import path and module path as the Go command reports them": true of a pattern naming one directory; a `...` pattern into a module-cache folder in vendor mode is named by the member, version included, and one into a directory replacement by the start folder's own package through the replacement's folder. 488-494, 648, 650 and 655: a `...` pattern in the cache is accepted in vendor mode, and versions and spellings then give separate labels. 293-299, 502-504 and 576-578 are covered by the clauses above; 348-350, 960, 1004-1006 and 1016-1018 stay true. |
| ADR-0011 | 1188-1291 (fixture runs 8 to 22) | Runs with a `...` pattern (13, 19) are re-derived under the rule; runs naming one directory are unchanged. |
| ADR-0012 | D69's 18 items; and 46-50, 345, 535-551, 598, 622-623, 719-721, 778-780, 946-953 | "Outside vendor mode … within one module" is false; "Patterns outside vendor mode are unchanged" no longer holds for `...` patterns; lines 946-953 expect a label for a pattern that matched a package whose import path is not within its module (`example.com/dep/p` in module `example.com/de`), which B now stops (the package is matched, so the stop is B, at naming). Re-read against decisions 1 and 4 (relayed, the same agent): 345, "Outside D1's scope, S1 leaves §9.4's `module:` rule as it is", is superseded for `...` patterns. 719-721, "it is read from import paths" and "no version is part of a label", are false where a folder names a `...` pattern. 404-405 and 587, "labelled from the packages that pattern matched": step 3's member need not be the module of a matched package. 808 is as ADR-0011:569-570. 622-623 quotes "No pattern is refused for lying outside the analysis root", which stays true; a run can still stop. 535-551's "its own packages, not every package loaded" agrees with decision 4. |
| ADR-0012 | 875, 889, 896, 913, 916 (V9, V23, V30, V46, V49) | `...` patterns not vendor-labelled: named by the new rule. V9, V23 and V30 have no package at the start folder and the member olib's folder names them; V46 is the start folder's own package; the labels are unchanged (measured with the probe of "Existing expectations, re-derived"). |

## The search D69 calls for

Eight read-only agents searched: five with one brief over the
specification, the ADRs and the tests; one read ADR-0004, 0005 and 0007 to
0010 whole; two searched the tests by behaviour. This candidate
spot-checked nine quotations against the files (all nine found at the lines
given). Everything in this section is **relayed** from their reports except
where marked. Categories: (a) an outside target is recorded by a label; (b)
no target is refused; (c) how a label is formed; (d) how many modules a
pattern matches; (e) machine-local paths, versions and the module cache in
output; (f) links and spellings; (g) the package-in-module condition; (h)
the acquisition order and the two listings; (j) §11 rows and their tests;
(k) lists that read as complete. Places that matter only for a change
during a run are not listed.

### `spec/depmag_spec.md` (read whole by two agents, lines 1-3532)

Places D69 already lists, all still at their lines: 54, 118, 2590 (six
quotations), 2881, 2882, 2885.

Places D69 does not list that **state** something the change touches:
118 (the clause counting the refusals, "a third"); 2575 and 2577-2586
("module-cache paths" excluded from canonical output); within 2588
("Outside it, one is shown only as a target"; "A result never shows
absolutely any of these paths"); within 2590 ("Paths are read as spelled,
not through symbolic links"; "written as an import path within that
module"; the worked label forms; the `...` rule S1 replaces; "So spellings
the Go command resolves to one package give one label"; "Outside vendor
mode the Go command matches a directory pattern within one module"; "the
module meant is then the one whose path sorts first"; "no version is part
of a label"; the `std:` sentence; "A label's text after its prefix names no
folder of this machine"; `module:example.com/olib:VENDOR/example.com/dep/...`
and `module:example.com/dep:q/vendor/...`, non-vendor `...` labels);
2453-2461 (the acquisition order, with no step for naming or for any stop);
2485; 2825; 2884; 3522 (principle 27).

Places that **depend** on it: 113-117, 120-123, 158-162, 734-738, 783-798
(no-module packages, which B and B′ must leave out), 1025-1031, 1097-1099,
1118, 1947-1951, 2192-2193, 2205-2211, 2218-2220, 2389-2401, 2403-2409,
2443-2451, 2463-2474, 2487-2506 (the fatal-findings order, which B′ follows
and is not part of), 2603-2641 and 2730-2758 (the two listings and the test
variants), 2804, 2806, 2851, 2867-2879, 2883, 2988-2993, 3013-3020,
3320-3322.

Absences: §11 has no row for D68's stop, which is in the code, nor for any
`...` label outside vendor mode. No sentence of the specification is a
complete list of DepMag's exit-2 conditions. Nothing in it mentions trust
in vendor metadata, or states that a project is assumed stable during a
run.

### ADR-0011 and ADR-0012 (each read whole by one agent)

In the table above. The agent found D69's 25 ADR-0011 items and 18 of 18
ADR-0012 items in
place, and about 130 further places in ADR-0011 and 120 in ADR-0012 that
state or quote the same rules; the table gives the ranges that state them
normatively. The rest are measurements and quotations of earlier text, to
be left as history.

### ADR-0001 to ADR-0010 and `docs/decisions/README.md`

ADR-0001, 0002, 0003 and 0006 were read whole. Places that state or depend:
ADR-0001:153-154, 215, 253-268, 318-319, 329-330, 368-369 (a module-cache
`.depmag.json` "is never a candidate", which holds for reachable modules
and not for one a `...` pattern matched); ADR-0002:67-79, 298-319, 428-429,
472-475 (graph-dependent validation, which B′ follows); ADR-0003:260-261,
360-366, 570-576 (a ground against refusing by destination), 829-834,
858-862 (no-module packages), 896-900, 1378-1380, 1417-1430;
ADR-0006:54-60, 143-144, 211-212 (the list of every package load; no load
is added). README.md:12-14 requires the index row this candidate adds.

ADR-0004, 0005, 0007, 0008, 0009 and 0010 were read whole
(8,492 lines; ADR-0004, 0005 and 0007 by one agent, ADR-0010 by a second,
ADR-0008 and 0009 by a third; the first spot-checked 17 of the others' line
ranges, all matching, and did not check their "no hits" claims). None of
the six states rule (a), (b), (c), (d) or (f), none holds a complete list
of exit-2 conditions, and no `module:`, `std:` or `vendor:` label, outside
pattern or symbolic link appears in them. The live places are:

- (h), output order, which B′ must meet and does, since it runs before a
  result is returned: ADR-0008:451-460 ("So enumeration completes before
  any byte of the document is written."), 466-467 ("E7's requirement
  applies to every exit of 2"), 561-564, 827-829, 1524-1527;
  ADR-0010:33 and 1364-1366 ("A run that exits 2 has no result and, with
  `--json`, writes no document").
- (e), principle 27 quoted or relied on, all about the `producer` member
  and not about targets, so true as written: ADR-0010:427-428 (a
  quotation of the specification at `0393107`), 793-794, 1262-1265,
  2603-2605 ("§11, §14.6, principles 25, 27 and 33", "Checked for
  consistency and not amended": checked against the principle as it then
  read). ADR-0009:155-156 and 365-367 record a replacement directory
  outside the analysis root withheld from output, the nearest precedent.
- (g), borderline: ADR-0004:187-196, 224-231 and 237, 253 depend on each
  matched package having one module, as the Go command gives it;
  ADR-0007:183-190 defines the package path a test variant stands for, the
  subject of (e) in "Where B′ runs".
- Byte-pinned baselines (ADR-0008:1379-1381, 1573-1575; ADR-0009:757-766)
  use targets inside the analysis root only, so pin no label.

No line of the six needs an amendment (**inferred** from the above).

### `docs/decisions/PENDING-DECISIONS.md`, lines 2083-2095

D69 names line 2091 as not read. **Read** by this candidate at `b533899`:
the paragraph is the resolution note of entry O8, whose heading (line 1845,
relayed) is marked "Resolved (§§2.1, 4.6, 8.4, 9.4, 11 and 16)". It opens
"**Resolved** by the owner's ruling of 2026-11-25" and holds the sentence
"a target typed as a folder outside the analysis root is recorded by a
label naming its module and folder, or `std:` and its import path for
standard-library code". It is history, written in the present tense.

**Proposed, not applied** (this candidate does not edit the file): on
acceptance of this record, a dated annotation after line 2095, saying that
since ADR-0013 a `...` pattern outside the analysis root is labelled by
the package of the folder it starts in where the Go command's listing
identifies one, and otherwise by a module's or a workspace member's
folder, and that a run stops in the two cases §9.4 adds instead of
recording a label. Lines 2105-2110, in the open entry O9, quote
§9.4's condition on one `target` per analysis and depend on S10 (relayed).
The rest of the file was not read.

### Tests

Searched by behaviour, not by the rule's words: labels of outside targets,
the one-directory stop, the two internal invariants this record fixes, and
the exit codes of outside patterns. **Method** (relayed, two agents; nothing
was run):

- 167 test files under `cmd` and `internal`; the two this candidate adds
  were left out. `grep -nE` for label prefixes (`module:`, `std:`,
  `vendor:`), the invariants' and the stops' phrases, `labelError`,
  `outsideModuleError`, `ErrVendorMember`, `renderTarget(`, `RawModule`,
  `Patterns:`, `target_locations`, `../`, patterns built with `+"/..."` or
  `filepath.Join`, and the exit-code names.
- Read whole: `outsidemodule_test.go`, `outsidetarget_test.go`,
  `rebase_test.go`, `vendorlabel_test.go` from line 150, and
  `internal/docs/matrix_test.go:568-1031`. Read around their hits: about 33
  more files. Classified from their `grep` lines alone: about 37 files,
  whose every pattern hit is a literal `./...`, `./x` or `.`, or a path
  that is no pattern.
- Golden captures: the four `testdata` directories under `cmd/depmag`,
  `internal/collect`, `internal/scopecheck` and `internal/corpusreport`
  (725 files) hold no `module:`, `std:` or `vendor:` target label, none of
  the stops' or invariants' phrases, and no `target` entry other than `.`
  or a `./` path; `cmd/depmag/testdata/whobaseline/README.md:101-116` and
  `heuristiccues/README.md:124-135` say every captured target lies inside
  the analysis root.

What the rule or a stop reaches:

- `cmd/depmag/outsidemodule_test.go`: D68's two tests. One expectation
  changes (below). Neither is registered in `internal/docs/matrix_test.go`.
- `cmd/depmag/outsidetarget_test.go`, runs 8 to 24: labels of patterns
  naming one directory, unchanged; runs 13 and 19 use `...` patterns into a
  workspace member, where the start folder's own package or the member's
  folder names them and the label is the same (**measured** with the
  probe of "Existing expectations, re-derived").
- `cmd/depmag/vendorlabel_test.go`, vendor cases: `vendor:` labels are the
  vendor rule's and unchanged; the non-vendor `...` labels (cases 9, 23,
  30, 46, 49) keep their text (measured with the same probe).
- `internal/collect/rebase_test.go:256-336`,
  `TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`: the one test
  that feeds `renderTarget` records built with a module path, no module
  folder and no directory (`mod(p)` at line 260, 13 records), and a member
  list of `nil`. Under the rule its `...` cases have no package directory
  to identify and no folder to hold the start folder, which is the guard's
  condition. Lines 299-303 are a record whose import path is not within
  its module's path, which the pattern matched: stop B.
- `internal/collect/goflags_test.go:662-665`: a pattern naming one
  directory outside the main module's root, `../cmd/app` typed in `tools`,
  whose test asserts only the overlay refusal that comes before any
  target is named (:751-765). The order of today's errors before naming is
  unchanged, so it is not reached (inferred).
- `internal/docs/matrix_test.go:551-567` registers §11's five
  outside-target rows; a new §11 row must be registered or that test fails
  (MX:590-597). Lines 601-1031 are the registry's own machinery and hold no
  row about outside targets.
- No other test types a pattern outside the analysis root. No test asserts
  either internal invariant's text for a target, and `labelError`,
  `outsideModuleError` and "cannot label it and stops" appear in no test
  other than this candidate's change.

**Inferred, for the code round:** `rebase_test.go`'s unit cases cannot keep
passing unchanged under a rule that reads directories and folders; their
expectations stay, and their records need directories and module folders.
That is a test change the code round must make and name.

### Code comments

Comments that state a rule this record changes (relayed):
`internal/collect/outsidemodule.go:8-18, 50-53`;
`internal/collect/target.go:124-160, 249-263, 293-297` ("Outside vendor mode
the Go command matches a directory pattern within one module."), `328-329,
400-403` (member roots exist only in workspace vendor mode today),
`469-483`; `internal/collect/collect.go:3-5, 198-203` ("§9.4's one
refusal"), `377-380`; `internal/collect/reported.go:150-164`;
`internal/report/surface.go:257-259`. By the earlier record's section 4.4,
kept, the code round corrects each comment it makes false.

### Not searched

- `PENDING-DECISIONS.md` outside lines 2060-2110.
- Non-test Go code beyond the comments above, which are keyword hits.
- About 37 test files beyond their `grep` lines; a pattern a test
  assembles at run time other than with `+"/..."` or `filepath.Join`; the
  `go.work` files of fixtures other than `workoutside`, `workspace` and
  `onlyownerless`, on which "inside the analysis root" rests for the tests
  that use them.
- `DEFECTS.md` other than D69, `README.md` at the repository root,
  `docs/` outside `docs/decisions`, `GOVERNANCE.md` and `ai-governance/`.
- For the owner's decisions 1 and 4 of 2026-12-12, the places that state
  how a `...` label is chosen or read were taken from the lists above, not
  from a new search of whole files: in the specification, line 2590's
  sentences (S1 to S3, S7, S8 and the list after the proposed text); in
  ADR-0011 and ADR-0012, every range of the amendments table and D69's 25
  and 18 items, re-read against both decisions by one agent (relayed; the
  table says what changes). Lines of the two ADRs outside those ranges
  were not re-read against the decisions.
- A search by reading and by phrase can miss a place worded otherwise.

## The tests this candidate adds

All in `cmd/depmag`. Layouts are the earlier candidates' and the semantic
review's, built offline from a file-system proxy under each test's own
directory, each built once where cases share it (D18). No test changes a
layout while DepMag runs.

| What is pinned | Test | Nearest case that differs |
|---|---|---|
| Naming on stable projects: the folder rule and the member; links; letter case | `dotsroute_test.go`: `TestTheDotsRouteOnAModuleCacheInsideAMember`, `…ThroughLinks` (with P3's layout LMEM-LDEEP-LMC), `…InVendorMode`, `…ThroughReplacementsAndNestedMembers`, `…KeepsTheTypedLetterCase` | `TestTheDotsRouteReportsTheGoCommandsRefusal` (17 layouts the Go command refuses, one with DepMag's "conflicting module mode" stop; they pass at main). An outside pattern naming one directory is typed in MCV only; MC and GRT type `./m`, inside the root |
| The start folder's own package names the pattern, in module mode and in vendor mode (decisions 1 and 4); each test asserts the packages its pattern matched | `TestTheStartFoldersOwnPackageNamesThePattern`, V1, V3, V4, V5 and the four in vendor mode | The pattern naming the start folder as one directory, in each, in both modes; a start folder that is no package, as `../o/modcache/...` in the layouts above; MCV's member form |
| Which records count: no test copy, and no package another pattern matched | `TestWhichRecordsCountForTheStartFoldersOwnPackage`, V3 and V4 | `p...` typed alone; the same patterns without tests, above |
| A vendored record is compared by its module's folder, and gives no match without one | `TestTheDotsRouteInVendorMode/MCV-a-vendor-copy-linked-by-hand` | MCV; REPV and RWORKV, where the replacement's folder identifies the package |
| The folder rule reached through each link comparison | `TestTheDotsRouteThroughLinks`: MCLK-ATLNK and MCOL-MCOLD, `…/s...`; LREPX and LREPR, `…/lnk/x...` | The `/...` patterns on the same start folders, named by step 1 |
| B on one directory, through a vendor directory, the module cache and a replacement | `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main's, wording changed by D9.3); `TestAPackageAPatternMatchedOutsideItsModuleStops`: `EDIT` and `through-a-replacement` | `TestAPackageWithinItsModuleOutsideTheRootIsLabelled` (main's, unchanged); the replacement as vendored |
| B on `...`, the vendor rule's included; typed order; byte order | the same test: `EDIT`, `EDIT-every-command-and-test-mode`, `EDIT-two-stopping-patterns`, `EDIT-two-packages`, `EDIT-the-first-listed-is-first-in-byte-order`, `EDIT-two-unrelated-packages`, `a-vendor-rule-pattern` | `EDIT-nearest-patterns-that-do-not-stop`, with q's own folder `../o/modcache/dep.example/q@v1.0.0`; `../o/vendor/corp.example/y/...` |
| B′'s whole message in `surface` in each test mode, `impact` and `who`; byte order | `TestAnyListedPackageOutsideItsModuleStopsEveryCommand` | The same commands on the layout as vendored |
| The order of errors: a configuration error before B′ and before B, on one directory and on `...`; a validation finding before B′; B, on one directory and on `...`, before a validation finding; a naming error before B′; B′ before a subject `impact` or `who` rejects | the same test: `a-configuration-error-comes-first`, `a-finding-of-graph-dependent-validation-comes-first`, `before-a-subject-impact-or-who-rejects`; `EDIT-two-packages`, last assertion | The same configuration and the same subject on the layout as vendored |
| B′ over the listing with tests | `TestBPrimeCoversTheListingWithTests` | `--tests=exclude`; the layout as vendored in the three modes |
| Test copies (D53) | `TestAPackageListedOnlyAsATestCopyIsRecognised`; `TestTestProgramsAndExternalTestPackagesAreNotCompared` | The layout as vendored, in the three test modes |
| The guard's boundary: the Go command's refusal | `TestAPatternAboveEveryMemberIsTheGoCommandsRefusal` | `../x/o/...`, named by the package of the member's folder |
| A reported folder that does not exist | `TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget` | |
| EDITP, the stated limit | `TestTheParentModuleAssignmentTheGoCommandReportsIsUsed` | the owner as vendored, `dep.example/q`; `TestAPackageAPatternMatchedOutsideItsModuleStops/EDIT` |

`EDIT-every-command-and-test-mode` at main: its `...` cases fail with the
internal invariant, and only its one-directory `--tests=only` case differs
from B's message by wording alone (measured).

**Left to the code round's unit tests**, each needing controlled records,
which need product code: B′ once over two successful listings that differ;
an error met only in the second collection of `--tests=only`; the guard's
message, that it claims no change, and B before it on one pattern; "more
than one counting record" under decision 1; D14's choice among several
folders (the nearest, the byte-order tie, `std` counted); and step 1
deciding before D14 where the start folder's own package's module does not
sort first in byte order.

`TestTheDotsRouteKeepsTheTypedLetterCase` checks on disk, with
`os.SameFile`, whether its two spellings reach one folder; where they do
not it skips and says why (the owner's answer of 2026-12-11).

Expectations that differ from the earlier candidates' or from main's, each
with the ruling that changes it:

| Case | Before | Now | Ruling |
|---|---|---|---|
| `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main) | "DepMag cannot label it and stops" | "DepMag stops" | D9.3, kept by the approved list |
| EDITP | a stop of the vendor check | exit 0, the Go command's assignment used | first ruling, second paragraph |
| a replacement directory that does not exist | a stop | the label | second ruling |
| B and B′ | what the stop names | the whole message | the owner's answer of 2026-12-11 and decision 3 of 2026-12-12 |
| every earlier test, case and wrapper that changed a layout during a run | a stop | removed | second ruling |

No expectation changed with decisions 1 and 4 of 2026-12-12 (measured,
above).

Not carried from the earlier candidates' tests: everything for the deferred
checks (the vendor comparison, `--check-dependency-edits`, `go mod verify`,
the notes line) and the write-evidence tests.

## The carry-over list

Approved by the owner on 2026-12-11 with the three corrections, then
changed by the second ruling of that day as the handoff reads it, and by
the decisions of 2026-12-12. As it now stands:

- **Kept:** D1, D2 (it holds on the go1.27.1 evidence, inferred: the guard
  was reached by no accepted layout), D5; D3, D4, D7, D8, D9.1, D13, D39
  and P3's fixture; D9.2's "compare in Go's own order"; D9.3 and its typed
  order among B stops; D11; D12 and D26's §11 rows; D17 without its clause
  on a change during the run; D6, D9.7, D18, D42; D25; D31 (process); D35
  (two notes); D53; D55; section 4.4.
- **Narrowed by decisions 1 and 4 of 2026-12-12:** D14's first four items. Its
  choice of the label applies where the listing does not identify the
  start folder's own package; its stop order stands. R4's order within one
  pattern is B, then naming, and last the guard.
- **Became an assumption:** D20's limit.
- **Dropped by the second ruling:** D9.4, D14's fifth item, D22's tests,
  D24's stops, D27's lookups, D37, D54's order and limit.
- **Added:** the internal guard (second ruling; decision 2 of 2026-12-12).
- **Deferred:** D28 to D30, D32 to D34, D36, D38, D40, D41, D43, D44, D49
  to D52, D56, D60, P2.
- **The owner's separate items, outside this candidate:** D45 to D48 and
  D57 to D59 (write evidence; no record filed yet); D23 (the owner's defect
  about test time).
- **History, not carried:** D9.5, D9.6's ban, D10, D15, D16, D19, D21, P1.

## For the code round

Not started. It needs the owner's explicit approval of the semantics and
of the guard's draft message. Non-test Go files it would change:
`internal/collect/collect.go`, `internal/collect/target.go`,
`internal/collect/outsidemodule.go` (the earlier record's D6) and
`internal/collect/reported.go` (this record, (c) above). It would add no Go
command: the member list, the packages' directories, the module folders and
`GOROOT` come from the commands DepMag already runs (`go env`, `go list -m
-json`, `go list -deps`). It adds the unit tests named above, changes the
records of `rebase_test.go`'s unit cases, registers the new §11 rows in
`internal/docs/matrix_test.go`, and corrects each code comment it makes
false.
