# ADR-0013 — How a `...` pattern outside the analysis root is named, and when a run stops instead

**Status:** Proposed
**Date:** 2026-12-11

Would amend §§2.1, 9.1.1, 9.4, 11 and 16 and the Accepted ADR-0001,
ADR-0003, ADR-0011 and ADR-0012 on acceptance. This record proposes the
specification text and lists the ADR lines that change. It applies none of
them, and it changes no product code: this is phase 1 of the candidate
`candidate/d69c`, which writes this draft, the search DEFECTS.md D69 calls
for, and a focused set of regression tests, and then stops for the owner.

Every citation of the specification, the ADRs, the code and the tests is
pinned to `b533899` (`b5338990d6a93eacb9e4e4a57d88e4f31c8fa7e3`), the commit
this candidate branched from. Every measurement used go1.27.1,
darwin/arm64, with `GOPROXY=off GONOPROXY=none GOSUMDB=off
GOTOOLCHAIN=local`.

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
module cache. On such clean projects main either fails with an internal
invariant, stops with a message that is false, or records a label naming
the wrong module (measured, below). DEFECTS.md D69 also records that the
one-directory stop of D68 contradicts sentences of the specification and of
ADR-0011 and ADR-0012 that say no outside target is refused.

How is such a pattern named, and when does a run stop instead of naming it?

## The rulings this record drafts

The owner's ruling of 2026-12-11, verbatim:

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

The owner's two later answers of 2026-12-11, verbatim:

> Yes. Approve the list with the three corrections. E2 belongs at naming,
> limited to workspace facts the label depends on.

> A. Run B′ after existing collection and configuration validation succeed,
> before returning a result. With --tests=only, run it once over both
> successful listings. Keep D68 and the agreed stop for directly matched ...
> targets at naming.

"The list" is the carry-over list below. The cost stated with option A
(relayed from the handoff): a configuration error, or a stop found at
naming, is reported before a B′ problem in an imported package.

Nothing else in this record is an owner decision. The rule's wording, the
stops' wording, the proposed specification text and every answer to an open
question are this candidate's proposals.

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

### Scope

The rule names a filesystem-path pattern that contains `...`, whose
rendering lies outside the analysis root, and that §9.4's vendor rule
(ADR-0012) does not label. A pattern naming one directory keeps §9.4's
rule: the import path the Go command gives its package (D5, D7, D8).

### Naming (kept from the earlier candidates: D1, D2, D3, D4, D9.1, D13, D14, D39)

The **start folder** is the directory before the pattern's first element
containing `...`, as the Go command's canonical form of the pattern spells
it, taken with the directory the pattern was typed in.

1. **A module's folder.** Take the folder the Go command reports for the
   module of each package the pattern matched itself (`Module.Dir`, or
   `Replace.Dir` where the module is replaced by a directory), and
   `GOROOT/src` where the pattern matched a standard-library package. A
   folder holds the start folder where the start folder is that folder or
   lies below it by whole path elements, under any of the Go command's own
   four comparisons: both as written; the start folder resolved through
   symbolic links against the folder as written; the start folder as written
   against the folder resolved; both resolved. A main module's folder is
   compared as written only (measured by the earlier candidates on
   go1.27.1, relayed: the Go command matches a main module's directory
   lexically). Among the folders that hold the start folder, the one with
   the shortest remainder in path elements names it; on a tie, the module
   whose path sorts first in byte order, `std` counted as a path. The label
   is `module:`, the module's path, `:`, and the start folder's path below
   that folder followed by the rest of the pattern; for `GOROOT/src` it is
   `std:` and that path.
2. **A workspace member's folder.** Otherwise the workspace member whose
   folder holds the start folder as written names it, the innermost where
   members nest, in the same form.

The path below the folder is written with the folder names as they are on
disk and as typed: letter case, `@`, a version and the module cache's `!`
escapes are kept (D8, D39). Two spellings of one folder that differ in
letter case therefore give two labels on a file system that folds case
(D8); so do two spellings through a link inside a module (D3).

### The stops

Each stop is exit 2 with nothing on standard output and no result.

| Stop | When | Checked |
|---|---|---|
| B | A package a filesystem-path pattern outside the analysis root matched itself is placed by the Go command in a module whose path its import path is not within, by whole path elements. Patterns naming one directory (D68) and `...` patterns (D5), the vendor rule's included. | At naming |
| B′ | The same condition for any other package the Go command lists, one only imported included (D25), in `surface`, `impact` and `who`. | After collection, configuration discovery and graph-dependent validation succeed; before a result is returned |
| C | A folder the label depends on does not exist when DepMag looks. | At naming |
| F | A folder the label depends on, looked up before the Go command listed the packages, leads somewhere else when DepMag looks again at naming (D27). | At naming |
| E1 | No folder of step 1 holds the start folder and no workspace member DepMag listed holds it. | At naming |
| E2 | The Go command reports, for a package the pattern matched, a main module that is not among the workspace members DepMag listed. | At naming |

C, F, E1 and E2 are made only for a pattern in the rule's scope, and only
for the facts its label depends on (the ruling's third paragraph; the
owner's answer on E2). A run with no such pattern makes none of them.

"Within, by whole path elements" is: the import path equals the module's
path, or begins with it followed by `/`. A standard-library package and a
package the Go command gives no module are not compared (§4.3.1's
no-module packages keep their handling).

B and B′ describe the inconsistency and attribute it to nothing: no message
says a file was edited by hand (the ruling's second paragraph).

A stop says that something changed while DepMag ran only where two of
DepMag's own observations establish it: F, whose two lookups differ, and C
for the start folder, which existed at the first lookup. C for a folder the
Go command reported and DepMag never found says only that the Go command
reported it and DepMag does not find it: **measured**, the Go command
reports `Replace.Dir` for a replacement directory that does not exist, in
vendor mode (layout REPV with `third/` removed before the listing: `go list
-deps ./m` exits 0 and prints the folder), so the report alone does not
establish that the folder existed. E1 and E2 report the two records that
disagree and do not say which changed.

### Order (D14, D54, D55, as far as kept)

- Today's errors keep their order: stage 2, the zero-match check, the
  vendor refusal, configuration discovery, then naming (read:
  `internal/collect/collect.go:428-441` calls `ownership.Discover` and then
  `renderTarget`).
- At naming, patterns are taken in typed order and the first that stops is
  reported; its position counts every typed pattern. Within one pattern: B,
  then C, then F, then E1, then E2. B names the first failing package in
  byte order of import path. C names the start folder if it is gone, else
  the first gone folder in byte order of module path.
- Graph-dependent validation runs after naming, as today, so a stop at
  naming is reported before a validation finding, and a validation finding
  before B′ (option A).
- B′ names the first failing package in byte order of import path over
  every record it covers.

### Where B′ runs, and what it covers

(a) After `ownership.Classify`'s graph-dependent validation and the rest of
collection succeed, immediately before `Collect` returns its result (read:
the return is after `internal/collect/collect.go:640-644`).

(b) It covers every record of every listing the run took. With
`--tests=include` that is the one test-aware listing. With `--tests=only`
DepMag takes two listings (read: `runtimeSurface`,
`internal/collect/reported.go:156-183`, calls `Collect` again with the
tests excluded), and B′ runs once, over the records of both, after both
succeeded.

(c) Today `runtimeSurface` keeps only a set of import paths from the second
listing, and a failure inside it is wrapped in "and that load failed" (read:
`internal/collect/reported.go:161-163`). For B′ to run once over both, the
inner collection must not run B′ itself and must hand its records' package
and module paths back. That needs a change in
`internal/collect/reported.go`, a non-test Go file beyond the three the
earlier record's D6 named (`collect.go`, `target.go`, `outsidemodule.go`).
The owner's approval of the code round is asked to cover it.

(d) No listing is added: B′ reads the records of the listings §10 already
requires. §9.1.1's "No second collection is required"
(`spec/depmag_spec.md:2485`, read) is about configuration discovery and
stays true as written; the proposed text says so.

(e) A record of a package built for a test (D53) is compared by the import
path of the package it is a copy of, taken from the record's structured
fields (`ForTest`, and the importer's `ImportMap`), never from the
bracketed name (§10.3). The generated test program (`p.test`) and a
package's tests written as a separate package (`p_test`) are no package of
any module path and are left out. **Measured** on the layout of
`TestAPackageListedOnlyAsATestCopyIsRecognised`: `go list -deps -test ./p`
lists `dep.example/q [example.com/m/p.test]` under module `dep.example/r`
and lists no plain `dep.example/q`.

### Limits, stated

- **The parent-module assignment (EDITP).** **Measured**: with
  `vendor/modules.txt` changed to list `dep.example/q/sub` under module
  `dep.example`, `go list -deps` reports the package under module
  `dep.example` for `./m`, for `../o/modcache/...` and for the directory
  itself. The import path is within that module's path, so no stop applies;
  DepMag uses the assignment, and the result attributes the package to
  `dep.example`. DepMag does not detect it.
- **No comparison with sources.** DepMag does not compare a vendor
  directory with the module sources, rebuild it, run `go mod verify`, or
  fingerprint a cache. The user is responsible for the dependency copies
  and the vendor metadata (the ruling's first paragraph). Deferred, not in
  this candidate: the earlier records' D28 to D30, D32 to D34, D36, D38,
  D40, D41, D43, D44, D49 to D52, D56, D60 and P2.
- **A folder DepMag learns of only from the Go command (D20, narrowed;
  D27's "still not caught").** A module folder reached through a link that
  is re-pointed while the folder keeps existing is not caught: nothing
  DepMag looked up before the listing changed, and the label follows the
  folders as DepMag finds them.
- **A folder emptied while it keeps existing (D54's limit)** is not caught.
- **Writes.** The evidence about what a run writes (the earlier records'
  D23, D45 to D48, D57 to D59) is tracked separately by the owner's ruling
  and is not recorded here.

## Open questions for the owner

Each has options, their measured or inferred effect, and a recommendation.
The tests assert only what every option gives.

### Q1. A module folder the Go command reported that DepMag does not find

Layout MCOL: the module cache is spelled through a link, `olink` → `o`, and
`olink` is removed after the Go command listed the packages. The Go command
reported q's folder as `<abs>/olink/modcache/dep.example/q@v1.0.0`. DepMag
cannot look that folder up, and no existing part of its path relates it to
the start folder. With the link in place (**measured** by the earlier
candidate, relayed) `../o/modcache/dep.example/q@v1.0.0/...` is named by q's
module, through the comparison that resolves the folder, and
`../o/modcache/...` by the member. With the link gone the two patterns look
the same to DepMag: a reported folder that cannot be found, and a member
that holds the start folder.

The handoff cites `../o/modcache/...` here as a case where the missing
folder cannot change the label. That is true of what the label would have
been; DepMag cannot observe it, because the same observations fit the other
pattern, whose label the folder does change.

- **Option 1, stop.** Where a reported module folder of a matched package
  cannot be found, and it does not lie at or below the start folder as
  written, stop with C and say what was observed. Both patterns stop.
  Cost: `../o/modcache/...` stops although its label did not depend on the
  folder.
- **Option 2, compare as written.** Compare a folder that cannot be found
  as written only, and go on. Both patterns are named by the member. Cost:
  `../o/modcache/dep.example/q@v1.0.0/...` gets a label that differs from
  the one the intact layout gives, silently.
- **Option 3, the handoff's reading**, where one stops and the other does
  not: this candidate found no observation that separates them, so it has
  no rule to propose for it.

**Recommendation: option 1.** It is the only one of the three that never
records a label the intact project would not get, and §16's principle 33,
"Unknown is preferable to a misleading value" (`spec/depmag_spec.md:3531`,
read), favours a stop over a wrong label. It reaches only a project
whose folders change between the Go command's listing and DepMag's lookup,
or whose replacement directory does not exist; a clean project is not
affected.

In every option a reported folder that cannot be found but lies, as
written, below the start folder with no link between is ignored: it cannot
hold the start folder (`MC-q-removed-below-the-start`). The earlier
candidates stopped there; the ruling's third paragraph changes that.

### Q2. Whether DepMag looks the start folder up before the listing

F and C's "changed while DepMag ran" need a first lookup of the start
folder before the Go command lists the packages. The start folder is known
from the pattern, so the lookup costs one `Lstat` and one resolution per
pattern in scope, and no Go command. **Recommendation:** make it. Without
it F cannot exist and C can never say that the folder was removed during
the run.

### Q3. The stops' wording

The drafts below need the owner's approval before code is written. B's
wording is the earlier record's, which the owner approved there (D9.3, D17,
relayed); the others are narrowed by the ruling of 2026-12-11 and are new
drafts.

## Draft messages (not approved)

After `depmag: `, on standard error. N is the pattern's position among the
typed patterns; P a package's import path; M a module path; S the start
folder and F a folder, as DepMag spelled them; ERR the lookup's error.

| Stop | Draft |
|---|---|
| B | "target pattern N lies outside the analysis root, and DepMag stops: it matched package P, which the Go command places in module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| B′ | "DepMag stops: the Go command lists package P under module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| C, start folder | "target pattern N lies outside the analysis root, and DepMag stops: S, the folder where the pattern's `...` begins, existed before the Go command listed the packages and does not exist now: ERR" |
| C, reported folder | "target pattern N lies outside the analysis root, and DepMag stops: the Go command reports folder F for module M, and DepMag does not find it: ERR" |
| F | "target pattern N lies outside the analysis root, and DepMag stops: S, the folder where the pattern's `...` begins, led to X before the Go command listed the packages and leads to Y now" |
| E1 | "target pattern N lies outside the analysis root, and DepMag stops: no module folder the Go command reported and no workspace member DepMag listed holds S, the folder where the pattern's `...` begins" |
| E2 | "target pattern N lies outside the analysis root, and DepMag stops: it matched package P, which the Go command places in main module M, and M is not among the workspace members DepMag listed" |

B replaces main's "DepMag cannot label it and stops" (D9.3: one message for
both kinds of pattern). §9.4 permits an error message to show a path
(within `spec/depmag_spec.md:2588`, relayed: "An error message may show any
of these paths, whole or rewritten").

## The defect at main, measured

Measured at `b533899` by running this candidate's tests on main's code (the
candidate changes no product code, so its tree runs main's code). Counts
are of failed assertions in one run of the new and changed tests:

| Class | What main does | Failed assertions |
|---|---|---|
| Internal invariant, "a matched package's directory is not below the pattern's" | exit 2 where a label is due | 67 |
| Internal invariant, "a matched package's import path is shorter than its directory" | exit 2 where a label is due | 27 |
| False stop, "DepMag cannot label it and stops" | exit 2 where a label is due; the message says a package's import path is not within its module, which is not so | 9 |
| Wrong label | exit 0 with a label naming a module whose folder does not hold the start folder, as `module:dep.example/q:...` for `../o/modcache/...` | 28 |
| No stop | exit 0 where B on a `...` pattern, B′, C, F or E1 is due | 15 |

In that run 14 top-level tests failed, all of them tests this candidate
adds or changes, and the other 83 top-level tests of `cmd/depmag` passed.
Of the 101 leaf cases of the added and changed tests, 70 failed and 31
passed; the 31 are the cases main already gets right (the Go command's own
refusals, patterns naming one directory, replacement directories, the
controls). Every failure is expected until the code round: the candidate
changes no product code. Three more assertions, the cases of open question
Q1, fail with the first internal invariant in either option.

The first three are the failures D69's candidates were started for; they
occur on clean projects. The fourth and fifth are the stops main does not
have.

## Proposed specification text

Not applied. The text between the markers is what this record proposes;
its hash is reported with each round, by:

```text
awk '/^<!-- BEGIN PROPOSED TEXT -->$/{f=1;next} /^<!-- END PROPOSED TEXT -->$/{f=0} f' \
  docs/decisions/ADR-0013-outside-target-naming.md | shasum -a 256
```

<!-- BEGIN PROPOSED TEXT -->

**S1. §9.4, within line 2590. Replace** "and a `...` pattern, as the import
path of the directory before its first element containing `...`, followed
by the rest of the pattern, except where the vendor rule below labels it
instead" **with:**

> and a `...` pattern, by the folder it starts in, except where the vendor
> rule below labels it instead. The folder it starts in is the directory
> before its first element containing `...`. Where a folder the Go command
> reports for the module of a package the pattern matched holds it, the
> label is `module:`, that module's path, `:`, and the path of the starting
> folder below the module's folder followed by the rest of the pattern;
> where the standard library's source folder holds it, `std:` and that
> path. A folder holds the starting folder where the starting folder is
> that folder or lies below it by whole path elements, as written or
> through symbolic links on either side, a main module's folder as written
> only. Among several, the folder nearest the starting folder names it,
> and on a tie the module whose path sorts first in byte order. Where none
> does, the workspace member whose folder holds the starting folder as
> written names it, the innermost where members nest, in the same form.
> The path below the folder is written as it is on disk and as typed, with
> its letter case and with any version or escape a folder's name carries.

**S2. §9.4, within line 2590. Replace** "Outside vendor mode the Go command
matches a directory pattern within one module." **with:**

> A `...` pattern can match packages of more than one module, in vendor
> mode and outside it.

**S3. §9.4, within line 2590. Replace** "no version is part of a label."
**with:**

> no version is part of a label's module path; the folder part of a `...`
> pattern's label carries a folder's name as it is, which in a module cache
> includes a version.

**S4. §9.4, within line 2590. Replace** "A label's text after its prefix
names no folder of this machine: it is read from import paths, or, for a
`...` pattern into a member's vendor directory in vendor mode, from the
pattern below that directory, read lexically." **with:**

> A label's text after its prefix names no folder above a module's or a
> member's own: for a pattern naming one directory it is read from import
> paths; for a `...` pattern, from the folders below the module's or the
> member's folder; and for a `...` pattern into a member's vendor directory
> in vendor mode, from the pattern below that directory, read lexically.

**S5. §9.4, within line 2590. Replace** "No pattern is refused for lying
outside the analysis root; the refusal above is for the layout it names."
**with:**

> No pattern is refused for lying outside the analysis root. The refusal
> above is for the layout it names, and a run stops, exit 2 with no result,
> in these cases. A filesystem-path pattern outside the analysis root
> matched a package that the Go command places in a module whose path the
> package's import path is not within, by whole path elements: the
> diagnostic names the pattern's position, the package and the module. The
> Go command lists any other package so placed, one only imported included,
> in any command: the diagnostic names the package and the module, and the
> check is made after collection and configuration validation succeed and
> before a result is returned, once over every listing the run took. For a
> `...` pattern named by the folder it starts in: a folder its label
> depends on does not exist, or leads somewhere else than it did before the
> Go command listed the packages; no reported module folder and no listed
> workspace member holds the folder it starts in; or the Go command places
> a package it matched in a main module that is not among the listed
> workspace members. Each diagnostic says what DepMag observed, attributes
> it to no one, and says that something changed while DepMag ran only where
> two of its own observations establish it. DepMag uses the package and
> module information the Go command supplies and does not compare a vendor
> directory or a module cache with any other source: where the Go command
> reports a package under a module whose path its import path is within,
> DepMag uses that module.

**S6. §2.1, line 118. Replace** "no other filesystem-path pattern that
resolves outside the analysis root is refused for where it lies, and each
is recorded by a label, however far its rendering climbs" **with:**

> no other filesystem-path pattern that resolves outside the analysis root
> is refused for where it lies, however far its rendering climbs, and each
> is recorded by a label unless the run stops as §9.4 says

**S7. §9.1.1, the order block at lines 2453-2461. After the line** "->
read and hash the selected configuration, once" **add:**

> -> name each target pattern outside the analysis root, in typed order
>    (§9.4); the first that cannot be named stops the run

**and after the last step add:**

> -> check every listed package's module against its import path (§9.4)

**S8. §9.4, within line 2590. Replace** "Paths are read as spelled, not
through symbolic links:" **with:**

> Paths are read as spelled, not through symbolic links, except where a
> `...` pattern outside the analysis root is named by the folder it starts
> in, below:

**S9. §9.4, within line 2588. Replace** "Outside it, one is shown only as a
target: as the relative path written beside the label of a target outside
the analysis root" **with:**

> Outside it, one is shown only as a target: as the folder part of a `...`
> pattern's label, which is a path below a module's or a member's folder,
> as the relative path written beside the label of a target outside the
> analysis root

**S10. §11, line 2825, third cell. Replace** "other than a target's
relative path beside its label and a suggested command's target (§9.4)"
**with:**

> other than the folder part of a `...` pattern's label, a target's
> relative path beside its label and a suggested command's target (§9.4)

**S11. §16, principle 27, line 3522. After** "beside the label of a target
outside it, however far that path climbs;" **add:**

> below a module's or a member's folder, in the label of a `...` pattern
> outside it;

**S12. §11, new rows:**

> | a `...` pattern outside the analysis root, outside a member's vendor directory | label by starting folder | exit 0; `module:` and the path below the folder of the matched module that holds the starting folder, else below the workspace member's; a pattern above every matched module's folder takes the member's form; letter case and versions kept |
> | a package the Go command places in a module its import path is not within | stop | exit 2 with no result in every command: named with its pattern where a pattern outside the analysis root matched it, otherwise after configuration validation; a package only imported, and one listed only as a copy built for a test, included; the generated test program and external test packages not compared |
> | a folder or workspace record a `...` pattern's label depends on changes during the run | stop | exit 2 with no result, saying what was observed; a run with no such pattern is not checked |

**S13. §11, lines 2881, 2882 and 2885:** each keeps its cell; "for a target
the vendor-refusal row does not refuse" becomes "for a target that neither
the vendor-refusal row nor a stop of §9.4 ends".

<!-- END PROPOSED TEXT -->

Other places of the specification that state or depend on what changes are
in the search results below with the change each needs. Their wording is
not drafted in this round; it follows from S1 to S13 once the owner has
ruled on the open questions.

## Changes to Accepted ADRs (proposed, not applied)

Each Accepted ADR would gain a dated amendment paragraph, as ADR-0001 and
ADR-0003 did for ADR-0011, and the lines below would be marked as amended
by this record. The lines are those of D69's list (DEFECTS.md:4017-4072,
checked by the search: all 26 ADR-0011 items and all 18 ADR-0012 items are
still at the lines given) together with the places the search adds.

| Record | Lines | What changes |
|---|---|---|
| ADR-0001 | 215; 420-429 | "only relatively … outside it only as the relative path written beside the label": add the folder part of a `...` label. |
| ADR-0001 | 257-268 | The acquisition order gains the naming step and the final check; "No second collection is required" stays. |
| ADR-0003 | 260-261; 896-900; 1417-1430 | "recorded by its label": unless the run stops as §9.4 says. |
| ADR-0003 | 360-366 | An absolute `...` pattern outside the root is governed by §9.4's naming too. |
| ADR-0011 | D69's 26 items; and 293-299, 348-350, 363-369, 470-480, 502-528, 535-568, 576-600, 646-659, 866-868, 960, 978, 1004-1006, 1016-1018 | The `...` label is formed from folders, not import paths; a pattern can match several modules outside vendor mode; a label can carry a version and the cache's escapes in its folder part; links are followed for the comparison; a run can stop. |
| ADR-0011 | 1188-1291 (fixture runs 8 to 22) | Runs with a `...` pattern (13, 19) are re-derived under the rule; runs naming one directory are unchanged. |
| ADR-0012 | D69's 18 items; and 46-50, 345, 535-551, 598, 622-623, 719-721, 778-780, 946-953 | "Outside vendor mode … within one module" is false; "Patterns outside vendor mode are unchanged" no longer holds for `...` patterns; lines 946-953 expect a label for a package whose import path is not within its module (`example.com/dep/p` in module `example.com/de`), which B′ now stops. |
| ADR-0012 | 875, 889, 896, 913 (V9, V23, V30, V46) | `...` patterns at an outside member, not vendor-labelled: named by the new rule; the expected labels are unchanged where the member's folder names them. |

## The search D69 calls for

Five read-only agents searched, each with the same brief, and this
candidate spot-checked nine quotations against the files (all nine found at
the lines given). Everything in this section is **relayed** from their
reports except where marked. Categories: (a) an outside target is recorded
by a label; (b) no target is refused; (c) how a label is formed; (d) how
many modules a pattern matches; (e) machine-local paths, versions and the
module cache in output; (f) links and spellings; (g) the package-in-module
condition; (h) the acquisition order and the two listings; (i) workspace
members and files changing during a run; (j) §11 rows and their tests; (k)
lists that read as complete.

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
complete list of DepMag's exit-2 conditions. Nothing in it mentions a
folder or `go.work` changing during a run, or trust in vendor metadata.

### ADR-0011 and ADR-0012 (each read whole by one agent)

In the table above. The agent found 26 of 26 and 18 of 18 of D69's items in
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

ADR-0004, 0005, 0007, 0008, 0009 and 0010 were **not read whole**: the
agent read their headings, ran two keyword sweeps and read each hit's
section. It found only quotations and adjacent text (ADR-0008:451-460 and
1524-1527, on a failure after `who` starts enumerating, is the nearest:
B′ runs before a result is returned, so before any output). A place in
those six worded unlike the sweep's terms is not found.

### `docs/decisions/PENDING-DECISIONS.md`, lines 2083-2095

D69 names line 2091 as not read. **Finding:** the paragraph is the
resolution note of entry O8, whose heading (line 1845) is marked "Resolved
(§§2.1, 4.6, 8.4, 9.4, 11 and 16)"; it opens "**Resolved**" and summarises
the rulings of 2026-11-25 to 2026-11-27, with the sentence "a target typed
as a folder outside the analysis root is recorded by a label naming its
module and folder, or `std:` and its import path for standard-library
code". It is history, written in the present tense. It needs a dated
annotation at most, not a rewrite. Lines 2105-2110, in the open entry O9,
quote §9.4's condition on one `target` per analysis and depend on S8. The
rest of the file was not read.

### Tests

Tests whose expectations the rule or a stop reaches, all in the search's
report with their lines: `cmd/depmag/outsidemodule_test.go` (D68's two
tests; one expectation changes, below); `cmd/depmag/outsidetarget_test.go`
runs 8 to 24 (labels of one-directory patterns, unchanged; runs 13 and 19
use `...` patterns into a workspace member, where the member's folder names
them and the label is the same); `cmd/depmag/vendorlabel_test.go` vendor
cases 9, 23, 30, 46 and 49 (non-vendor `...` labels, same reason);
`internal/collect/rebase_test.go:260-316`, which builds records with a
module path and no module folder, and no folder on disk: every `...` case
there needs the label formed from import paths alone, and its member list
is `nil`, which is E1's condition; and RB:299-303, a record whose import
path is not within its module's path. `internal/docs/matrix_test.go:551-567`
registers §11's five outside-target rows; a new §11 row must be registered
or that test fails (MX:590-597). No test pins D68's stop against a
configuration error or against graph-dependent validation, a folder or
`go.work` changing during a run, or the `...` variant of main's message
(`internal/collect/outsidemodule.go:32-35`).

**Inferred, for the code round:** `rebase_test.go`'s unit cases cannot keep
passing unchanged under a rule that reads folders; their expectations stay,
and their records need module folders. That is a test change the code round
must make and name.

### Code comments

Comments that state a rule this record changes (relayed):
`internal/collect/outsidemodule.go:8-18, 50-53`;
`internal/collect/target.go:124-160, 249-263, 293-297` ("Outside vendor mode
the Go command matches a directory pattern within one module."), `328-329,
400-403` (member roots exist only in workspace vendor mode today),
`469-483`; `internal/collect/collect.go:3-5, 198-203` ("§9.4's one
refusal"), `377-380`; `internal/collect/reported.go:150-168`;
`internal/report/surface.go:257-259`. By the earlier record's section 4.4,
kept, the code round corrects each comment it makes false.

### Not searched

- ADR-0004, 0005, 0007 to 0010 beyond headings, sweeps and hit sections.
- `PENDING-DECISIONS.md` outside lines 2060-2110.
- `internal/collect/collect.go` and `reported.go` comments beyond keyword
  hits; other non-test Go files likewise; 86 of the test files beyond a
  grep; `internal/corpusownership` and `internal/corpusreport` tests not at
  all; `internal/docs/matrix_test.go:601-1031`.
- `DEFECTS.md` other than D69, `README.md` at the repository root,
  `docs/` outside `docs/decisions`, `GOVERNANCE.md` and `ai-governance/`.
- A search by reading and by phrase can miss a place worded otherwise.

## The tests this candidate adds

All in `cmd/depmag`. Layouts are the earlier candidates', built offline
from a file-system proxy under each test's own directory, each built once
where cases share it (D18).

| Check | Test | Nearest case that differs |
|---|---|---|
| 1, 10: naming on clean projects; ties; links; letter case | `dotsroute_test.go`: `TestTheDotsRouteOnAModuleCacheInsideAMember`, `…ThroughLinks` (with P3's layout LMEM-LDEEP-LMC), `…InVendorMode`, `…ThroughReplacementsAndNestedMembers`, `…KeepsTheTypedLetterCase` | In each layout, a pattern naming one directory, and `TestTheDotsRouteReportsTheGoCommandsRefusal` (17 layouts the Go command refuses, which pass at main) |
| 2: B on one directory | `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main's, wording changed by D9.3) | `TestAPackageWithinItsModuleOutsideTheRootIsLabelled` (main's, unchanged; **measured**: its listings hold no package outside its module, so B′ does not reach it) |
| 3, 9: B on `...`; order | `TestAPackageAPatternMatchedOutsideItsModuleStops` | `EDIT-nearest-patterns-that-do-not-stop` |
| 4, 5(a): B′ in every command; after validation | `TestAnyListedPackageOutsideItsModuleStopsEveryCommand` | The same commands on the layout as vendored |
| 5(b), 5(c): both listings, once | `TestBPrimeCoversBothListingsOnce` | `--tests=exclude` on the same layout |
| 6: D53 | `TestAPackageListedOnlyAsATestCopyIsRecognised` | The layout as vendored, in the three test modes |
| 7: C and F | `TestAFolderTheLabelDependsOnThatIsGoneStops`, `…ThatLeadsElsewhereStops` | `MC-q-removed-below-the-start`, `intact`, `replacement-link-re-pointed-is-not-caught` |
| 8: E1, E2 | `TestWorkspaceRecordsTheLabelDependsOnThatDisagreeStop` | `imported-only-member-with-no-pattern-outside-the-root` |
| 11: EDITP | `TestTheParentModuleAssignmentTheGoCommandReportsIsUsed` | `TestAPackageAPatternMatchedOutsideItsModuleStops/EDIT` |

5(c) has no layout at rest that separates the two listings, since the
listing with tests holds every package the other holds. The test changes
`vendor/modules.txt` between the two listings with a `go` wrapper on
`PATH`. A unit test with controlled records would need product code, which
this phase does not write.

Expectations that differ from the earlier candidates' or from main's, each
with the ruling that changes it:

| Case | Before | Now | Ruling |
|---|---|---|---|
| `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main) | "DepMag cannot label it and stops" | "DepMag stops" | D9.3, kept by the approved list |
| `MC-q-removed-below-the-start` (four patterns) | stop C | the member's label | 2026-12-11, third paragraph |
| `MCOL-olink-removed` (three patterns) | stop C | label or stop C (Q1) | 2026-12-11, third paragraph; open |
| `imported-only-member-with-no-pattern-outside-the-root` | stop E2 | exit 0 | the owner's answer on E2 |
| EDITP | a stop of the vendor check | exit 0, the Go command's assignment used | 2026-12-11, second paragraph |
| every stop | whole messages | what a stop names and must not say | the wording is not approved |

Not carried from the earlier candidates' tests: everything for the deferred
checks (the vendor comparison, `--check-dependency-edits`, `go mod verify`,
the notes line), the write-evidence tests, and the route builders of the
one-directory stop through a replacement and through the module cache,
which the layouts above cover for `...` patterns only. That last is a
narrowing of coverage and is named as a residual risk.

## The carry-over list (approved by the owner, 2026-12-11)

- **Kept:** D1, D2, D5; D3, D4, D7, D8, D9.1, D13, D39 and P3's fixture;
  D9.2's "compare in Go's own order"; D12 and D26's §11 rows; D14 whole;
  D20's limit; D22's four tests with expectations re-derived; D6, D9.7,
  D18, D42; D11; D25; section 4.4.
- **Narrowed:** D9.3 and D17 (one message, no hand edit, a change said only
  where established); D9.4, D24, D27 and D37 (only the facts a label
  depends on); D22's layouts as controls; D31 (process); D35 (two notes);
  D53; D54; D55.
- **Deferred:** D28 to D30, D32 to D34, D36, D38, D40, D41, D43, D44, D49
  to D52, D56, D60, P2.
- **Transferred to the separate record of write evidence:** D45 to D48,
  D57 to D59, D23.
- **History, not carried:** D9.5, D9.6's ban, D10, D15, D16, D19, D21, P1.

## For the code round

Not started. It needs the owner's explicit approval of the semantics and
the messages. Non-test Go files it would change:
`internal/collect/collect.go`, `internal/collect/target.go`,
`internal/collect/outsidemodule.go` (the earlier record's D6) and
`internal/collect/reported.go` (this record, (c) above). It would add no Go
command: the member list, the module folders and `GOROOT` come from the
commands DepMag already runs (`go env`, `go list -m -json`, `go list
-deps`).
