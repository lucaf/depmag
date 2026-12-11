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

The file system the tests ran on folds letter case (**measured**: on it
`o/MC` and `o/mc` are one folder, by `os.SameFile`). Nothing here was run on
Linux, on a file system that keeps letter case apart, or with Go 1.26.x:
that coverage is owed before release (the owner's answer of 2026-12-11,
below). Native Windows is not supported (`spec/depmag_spec.md:3449-3451`,
read).

This is the record's second round. Round 1 is commit `409be2e` of this
branch; the owner's second ruling of 2026-12-11, below, replaced part of
what it drafted.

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
ruling's second sentence on, verbatim, as the round-2 handoff relays it:

> Assume the project and its paths stay stable during a DepMag run. Fix the
> demonstrated naming errors on stable projects. Keep the existing errors
> and the agreed package-to-module check on Go's records. If DepMag cannot
> name a target from the information it has, give a clear error. Drop the
> proposed checks for changes during a run, along with their tests and
> precedence rules.

The owner's three answers of 2026-12-11 to round 1's questions, verbatim:

> 1. Yes. Keep B’s previously approved wording. B′ and the fallback naming
> error can come back as drafts.

> 2. Yes, for this draft round. Record exactly what was tested. Linux and
> Go 1.26.x coverage is still owed before release.

> 3. Yes, with a filesystem check. Skip the case-alias test when the two
> spellings don’t refer to the same folder. Use what the fixture observes
> on disk to decide whether the case applies.

### What the second ruling replaces (the handoff's reading, relayed)

The reading below is the round-2 handoff's, not the owner's words; the
owner's words govern, and a place that reads otherwise goes to the owner.

- **Replaced:** the third paragraph of the first ruling ("Keep D24 for
  folder and workspace facts …"), and with it the second sentence of the
  first answer above ("E2 belongs at naming …").
- **Dropped, with their tests, cases and order rules:** round 1's stops C,
  F and E2, and E1 as a stop saying the workspace changed; D24's stops;
  D27's lookups before and after the listing; D9.4; D17's clause "; it was
  removed or changed while DepMag ran"; D37; D54's order between a project
  problem and a change, with its limit; D14's fifth item; D22's tests; and
  every other test, case or wrapper that changes a file or a link during a
  run or asserts a stop for such a change. A stable layout among them stays
  as a control. Round 1's open questions Q1 and Q2 are dropped with them.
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
- **Added:** the fallback naming error, below.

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

Nothing else in this record is an owner decision. B's wording is approved
(the third set of answers, 1). The rule's wording, the wording of B′ and of
the fallback naming error, the proposed specification text and every answer
to an open question are this candidate's proposals.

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

### Naming (D1 to D4, D9.1, D9.2, D13, D14, D39)

The **start folder** is the directory before the pattern's first element
containing `...`, as the Go command's canonical form of the pattern spells
it, taken with the directory the pattern was typed in.

1. **A module's folder.** Take the folder the Go command reports for the
   module of each package the pattern matched itself (`Module.Dir`, or
   `Replace.Dir` where the module is replaced by a directory), and
   `GOROOT/src` where the pattern matched a standard-library package. A
   folder holds the start folder where the start folder is that folder or
   lies below it by whole path elements, under one of the Go command's own
   four comparisons, tried in the Go command's order (relayed from the
   earlier records, which read `search.InDir` in the Go command's source):
   both as written; the start folder resolved through symbolic links
   against the folder as written; the start folder as written against the
   folder resolved; both resolved. **The first of the four that succeeds
   supplies the path below the folder** (repair of round 1's A1). A main
   module's folder is compared as written only (relayed: the earlier
   candidates measured on go1.27.1 that the Go command matches a main
   module's directory lexically). Among the folders that hold the start
   folder, the one with the shortest path below it, counted in path
   elements, names the pattern; on a tie, the module whose path sorts first
   in byte order, `std` counted as a path. The label is `module:`, the
   module's path, `:`, and the start folder's path below that folder
   followed by the rest of the pattern; for `GOROOT/src` it is `std:` and
   that path.
2. **A workspace member's folder.** Otherwise the workspace member whose
   folder holds the start folder as written names it, the innermost where
   members nest, in the same form.
3. **Otherwise** the run stops with the fallback naming error, below.

The path below the folder is written with the folder names as they are on
disk and as typed: letter case, `@`, a version and the module cache's `!`
escapes are kept (D8, D39). Two spellings of one folder that differ in
letter case therefore give two labels on a file system that folds case
(D8); so do two spellings through a link inside a module (D3).

A folder the Go command reports that does not exist is not by itself an
error. **Measured:** in vendor mode, with a replacement directory removed
before the run, `go list -deps ./m ../o/...` exits 0 and prints the
directory as `Replace.Dir`; the naming rules still name `../o/...`, by its
member, and DepMag returns that label
(`TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget`, which passes
at main). **Inferred:** such a folder cannot hold a start folder that
exists; a pattern whose start folder does not exist is the Go command's
refusal or the zero-match diagnostic, as today.

**Untested, stated (repair of round 1's F1):** the choice among several
folders, by the shortest path below and then by byte order, is exercised by
no layout here. In every layout this candidate and the two earlier ones
built, one pattern's matched packages gave at most one folder that holds
the start folder (**relayed** from round 1's fixture review: layouts
TWOPLZ, TWOPLA, RINCA and RINCZ each match one module only; **measured**:
the Go command refuses two modules replaced by one directory, "used for two
different module paths"). **Inferred** from how the Go command matches a
directory pattern, which does not descend into a nested module: no layout
the Go command accepts gives two such folders. This candidate has not
proved that. The code round's unit test, with controlled records, is where
the choice can be pinned.

### The stops

Each is exit 2 with nothing on standard output and no result.

| Stop | When | Checked | Wording |
|---|---|---|---|
| B | A package a filesystem-path pattern outside the analysis root matched itself is placed by the Go command in a module whose path its import path is not within, by whole path elements. Patterns naming one directory (D68) and `...` patterns (D5), the vendor rule's included. | At naming | Approved |
| Fallback naming error | A `...` pattern in the rule's scope that steps 1 and 2 give no label: no module folder the Go command reports and no workspace member DepMag listed holds the start folder. | At naming | Draft |
| B′ | B's condition for any other package the Go command lists, one only imported included (D25), in `surface`, `impact` and `who`. | After collection and configuration validation, graph-dependent validation included, succeed; before a result is returned | Draft |

"Within, by whole path elements" is: the import path equals the module's
path, or begins with it followed by `/`. A standard-library package and a
package the Go command gives no module are not compared (§4.3.1's
no-module packages keep their handling).

No message attributes what it reports: none says a file was edited by hand
(the first ruling), and none says anything changed while DepMag ran (the
second).

### The fallback naming error, and its boundary

The second ruling: "If DepMag cannot name a target from the information it
has, give a clear error." It says what DepMag has (the start folder, and
that no reported module folder and no listed member holds it), and stops.

**No layout the Go command accepts was found to reach it.** The handoff
gives, as an inferred example, a workspace whose members lie outside the
`go.work` folder with a pattern above them all. **Measured**
(`TestAPatternAboveEveryMemberIsTheGoCommandsRefusal`, go1.27.1): with
members `w/m` and `x/o` and the module cache at `x/modcache`, the Go
command refuses `../x/...` and `../x/modcache/...` itself, in vendor mode
too: "directory prefix ../x does not contain modules listed in go.work or
their selected dependencies". DepMag reports that refusal, as today, and
the fallback error is not reached. That a stable project the Go command
accepts can reach it stays **inferred and not reproduced**.

So the error stands as the rule's defined third outcome, in place of
main's internal invariant, and its tests (acceptance checks 7 and 9, and
F4) are a unit test with controlled records, which needs product code and
is the code round's. See open question Q1.

D2 of the earlier records asked for no error on a valid setup. No rule
gives a pattern in that condition a label, so "give a clear error"
governs (the handoff's reading).

### Order (D9.3, D14; repair of round 1's A6)

- Today's errors keep their order: stage 2, the zero-match check, the
  vendor refusal, configuration discovery, then naming (read:
  `internal/collect/collect.go:428-441` calls `ownership.Discover` and then
  `renderTarget`). Naming stays after the configuration is read, as in
  main.
- At naming, patterns are taken in typed order, and the first that stops
  ends the run; its position counts every typed pattern. Within one
  pattern, B comes before the fallback naming error. B names the first
  failing package in byte order of import path.
- Graph-dependent validation runs after naming, as today
  (`spec/depmag_spec.md:2487-2488`, read: "Graph-dependent validation of
  the configuration (§4.6) runs after this"). So a stop at naming is
  reported before a validation finding, and a validation finding before B′.
- B′ names the first failing package in byte order of import path over
  every record it covers.
- A naming error and a B′ condition in one run give the naming error
  (check 5(e); `EDIT-two-packages`, last assertion).

### Where B′ runs, and what it covers

(a) After `ownership.Classify`'s graph-dependent validation and the rest of
collection succeed, immediately before `Collect` returns its result (read:
the return is after `internal/collect/collect.go:640-644`). It is not a
step of §9.1.1's order block, which ends before graph-dependent validation
(repair of round 1's C1).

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
earlier record's D6 named. The owner's approval of the code round is asked
to cover it. On a stable project the listing with tests holds every package
the other holds (**inferred**), so no layout separates the two listings;
round 1's test that changed `vendor/modules.txt` between them is dropped,
and the code round adds a unit test with controlled records of two
successful listings.

(d) No listing is added: B′ reads the records of the listings §10 already
requires. §9.1.1's "No second collection is required"
(`spec/depmag_spec.md:2485`, read) is about configuration discovery and
stays true as written. The proposed text does not touch it.

(e) A record of a package built for a test (D53) is compared by the import
path of the package it is a copy of, taken from the record's structured
fields (`ForTest`, and the importer's `ImportMap`), never from the
bracketed name (§10.3). The generated test program (`p.test`) and a
package's tests written as a separate package (`p_test`) are no package of
any module path and are left out. **Measured:** `go list -deps -test ./p`
on the layout of `TestAPackageListedOnlyAsATestCopyIsRecognised` lists
`dep.example/q [example.com/m/p.test]` under module `dep.example/r` and no
plain `dep.example/q`; `go list -deps -test ./m` on the layout of
`TestTestProgramsAndExternalTestPackagesAreNotCompared` lists
`example.com/m_test [example.com/m.test]` and `example.com/m.test` under
module `example.com/m`, whose path neither is within by whole elements.

### A naming error and the second listing of `--tests=only` (round 1's A7)

The second listing is a whole collection of the same patterns with the
tests excluded, so it names the targets again. **Proposal:** naming is
decided once, by the outer collection, which runs first and stops the run
before the second listing is taken; the inner collection does not report a
naming error of its own. Should the inner collection still meet one, which
a stable project does not produce (**inferred**: its patterns match no
package the listing with tests does not), the error is reported as itself
and is not wrapped in "and that load failed". **Tested here** as far as a
layout can: `surface --tests=only` with a stopping pattern gives exactly
B's message, once (`EDIT-every-command-and-test-mode`; this passes at main
but for B's wording, since the outer naming already runs first). The inner
case is the code round's unit test.

### Limits, stated

- **The parent-module assignment (EDITP).** **Measured**: with
  `vendor/modules.txt` changed to list `dep.example/q/sub` under module
  `dep.example`, `go list -deps` reports the package under module
  `dep.example`. The import path is within that module's path, so no stop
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
- **Writes.** The evidence about what a run writes (the earlier records'
  D45 to D48 and D57 to D59) is the owner's separate item, outside this
  candidate; its record has not been filed yet. D23 went to the owner's
  defect about test time, not to that record.

## Open questions for the owner

### Q1. The fallback naming error has no layout that reaches it

- **Option 1 (recommended): keep it as a user-facing error, exit 2, with
  the draft message, and test it by the code round's unit test.** It meets
  the second ruling's words ("give a clear error") and replaces an
  internal invariant with a message a user can act on. Cost: its
  acceptance check 7 is met by a unit test, not by a run of the program.
- **Option 2: keep main's form, an internal invariant, for that
  condition.** Honest about no known way to reach it. Cost: it contradicts
  the ruling's "clear error" if a layout does reach it, and the handoff
  lists the invariant among what is fixed, not kept.

Both reject the condition as an error and add no further case; option 1 is
the one the ruling's words give. Unknown: whether any accepted layout
reaches it, on any Go version or platform.

### Q2. The draft messages of B′ and of the fallback naming error

Below. They need the owner's approval before code is written.

## Messages

After `depmag: `, on standard error. N is the pattern's position among the
typed patterns; P a package's import path; M a module path; S the start
folder as DepMag spelled it.

| Stop | Status | Text |
|---|---|---|
| B | **Approved** (D17; the owner's answer 1: "Keep B’s previously approved wording") | "target pattern N lies outside the analysis root, and DepMag stops: it matched package P, which the Go command places in module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| B′ | Draft | "DepMag stops: the Go command lists package P under module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| Fallback naming error | Draft | "target pattern N lies outside the analysis root, and DepMag cannot name it: no module folder the Go command reports for the packages it matched, and no workspace member, holds S, the folder where the pattern's `...` begins" |

B replaces main's "DepMag cannot label it and stops" (D9.3: one message for
both kinds of pattern). The tests pin B's whole message; they assert of B′
what it names and what it must not say. §9.4 permits an error message to
show a path (within `spec/depmag_spec.md:2588`, relayed: "An error message
may show any of these paths, whole or rewritten").

## The defect at main, measured

Measured at this round's tip by running the added and changed tests on
main's code (the candidate changes no product code, so its tree runs
main's code): one run of `go test -v` over the 16 top-level tests named in
"The tests this candidate adds". 11 failed and 5 passed. They have 77 leaf
cases (a test or subtest with no subtest of its own): 45 failed and 32
passed. Failed assertions, by what main does:

| What main does | Where | Failed assertions |
|---|---|---|
| Internal invariant, "a matched package's directory is not below the pattern's" | a label is due | 62 |
| The same invariant | stop B is due | 11 |
| Internal invariant, "a matched package's import path is shorter than its directory" | a label is due | 25 |
| False stop, "DepMag cannot label it and stops", saying a package's import path is not within its module, which is not so | a label is due | 8 |
| Wrong label, exit 0, naming a module whose folder does not hold the start folder, as `module:dep.example/q:...` for `../o/modcache/...` | another label is due | 26 |
| Exit 0 with a result | a stop is due: B on a `...` pattern (2, one of them on a vendor-rule pattern, labelled `vendor:other.example/...`) and B′ (12) | 14 |
| B with main's words, "DepMag cannot label it and stops" | B's approved words are due (D9.3) | 16 |

The first five rows are on stable projects whose packages all lie within
their modules, or are stops main lacks. Every failure is expected until
the code round. The 32 passing leaves are what main already gets right:
the Go command's own refusals, patterns naming one directory, the controls,
and the three tests that pin a boundary rather than a change
(`TestTestProgramsAndExternalTestPackagesAreNotCompared`,
`TestAPatternAboveEveryMemberIsTheGoCommandsRefusal`,
`TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget`), which must
keep passing after the code round.

Round 1 gave "101 leaf cases, 70 failed and 31 passed". That count was
wrong: it counted parent lines and one unchanged test (round 1's P1).

## Proposed specification text

Not applied. The text between the markers is what this record proposes;
its hash is reported with each round, by:

```text
awk '/^<!-- BEGIN PROPOSED TEXT -->$/{f=1;next} /^<!-- END PROPOSED TEXT -->$/{f=0} f' \
  docs/decisions/ADR-0013-outside-target-naming.md | shasum -a 256
```

Every quoted anchor occurs exactly once in `spec/depmag_spec.md` at
`b533899`, except S17's, which occurs once in each of the two rows it names
(**measured** by a count of each quoted string; repair of round 1's C2).

<!-- BEGIN PROPOSED TEXT -->

**S1. §9.4, within line 2590. Replace** "a `...` pattern, as the import
path of the directory before its first element containing `...`, followed
by the rest of the pattern, except where the vendor rule below labels it
instead." **with:**

> a `...` pattern, by the folder it starts in, except where the vendor rule
> below labels it instead. The folder it starts in is the directory before
> its first element containing `...`. Where a folder the Go command reports
> for the module of a package the pattern matched holds it, the label is
> `module:`, that module's path, `:`, and the path of the starting folder
> below the module's folder followed by the rest of the pattern; where the
> standard library's source folder holds it, `std:` and that path. A folder
> holds the starting folder where the starting folder is that folder or
> lies below it by whole path elements, under the first that succeeds of
> the Go command's comparisons in the Go command's order: both as written;
> the starting folder resolved through symbolic links; the module's folder
> resolved; both resolved. That comparison supplies the path below the
> folder. A main module's folder is compared as written only. Among
> several folders, the one with the fewest path elements between it and the
> starting folder names it, and on a tie the module whose path sorts first
> in byte order, `std` counted as a path. Where none holds it, the
> workspace member whose folder holds the starting folder as written names
> it, the innermost where members nest, in the same form. Where no member
> does either, the run stops, as below. The path below the folder is
> written as it is on disk and as typed, with its letter case and with any
> version or escape a folder's name carries.

**S2. §9.4, within line 2590. Replace** "then the pattern written as an
import path within that module with the module path and the `/` after it
removed, which is `.` for the module's own directory" **with:**

> then, for a pattern naming one directory, the pattern written as an
> import path within that module with the module path and the `/` after it
> removed, which is `.` for the module's own directory, and for a `...`
> pattern the folder part the rule below gives

**S3. §9.4, within line 2590. Replace** "So spellings the Go command
resolves to one package give one label, through symbolic links or not"
**with:**

> So spellings of one directory that the Go command resolves to one package
> give one label, through symbolic links or not; two spellings of a `...`
> pattern give one label where they give one path below the naming folder,
> and otherwise two, as two spellings that differ in letter case do on a
> file system that folds case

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

> no version is part of a label's module path; the folder part of a `...`
> pattern's label carries a folder's name as it is, which in a module cache
> includes a version.

**S7. §9.4, within line 2590. Replace** "A label's text after its prefix
names no folder of this machine: it is read from import paths, or, for a
`...` pattern into a member's vendor directory in vendor mode, from the
pattern below that directory, read lexically." **with:**

> A label's text after its prefix names no folder above a module's or a
> member's own: for a pattern naming one directory it is read from import
> paths; for a `...` pattern, from the folders below the module's or the
> member's folder; and for a `...` pattern into a member's vendor directory
> in vendor mode, from the pattern below that directory, read lexically.

**S8. §9.4, within line 2590. Replace** "No pattern is refused for lying
outside the analysis root; the refusal above is for the layout it names."
**with:**

> No pattern is refused for lying outside the analysis root. The refusal
> above is for the layout it names, and a run stops, exit 2 with no result,
> in three more cases. A filesystem-path pattern outside the analysis root
> matched a package that the Go command places in a module whose path the
> package's import path is not within, by whole path elements: the
> diagnostic names the pattern's position, the package and the module.
> Neither a module folder the Go command reports nor a workspace member
> holds the folder a `...` pattern outside the analysis root starts in: the
> diagnostic names the pattern's position and that folder. Patterns are
> taken in typed order and the first that stops ends the run; within one
> pattern the first of these two comes first. The Go command lists any
> other package placed in a module whose path its import path is not
> within, one only imported included, in any command: the diagnostic names
> the package and the module, the first in byte order of import path, and
> the check is made after collection and every validation of the
> configuration succeed and before a result is returned, once over every
> listing the run took. A package listed only as a copy built for a test is
> compared by the import path of the package it copies; a generated test
> program and a package of external tests are not compared. No diagnostic
> attributes what it reports. DepMag uses the package and module
> information the Go command supplies and does not compare a vendor
> directory or a module cache with any other source: where the Go command
> reports a package under a module whose path its import path is within,
> DepMag uses that module. The project and its paths are assumed not to
> change while DepMag runs.

**S9. §9.4, within line 2590. Replace** "Paths are read as spelled, not
through symbolic links:" **with:**

> Paths are read as spelled, not through symbolic links, except where a
> `...` pattern outside the analysis root is named by the folder it starts
> in, below:

**S10. §2.1, line 118. Replace** "no other filesystem-path pattern that
resolves outside the analysis root is refused for where it lies, and each
is recorded by a label, however far its rendering climbs" **with:**

> no other filesystem-path pattern that resolves outside the analysis root
> is refused for where it lies, however far its rendering climbs, and each
> is recorded by a label unless the run stops as §9.4 says

**S11. §9.1.1, the order block at lines 2453-2461. After the line** "->
read and hash the selected configuration, once" **add:**

> -> name each target pattern outside the analysis root, in typed order
>    (§9.4); the first that cannot be named stops the run

**S12. §9.1.1, after the paragraph that begins at line 2487,**
"Graph-dependent validation of the configuration (§4.6) runs after this",
**add a paragraph:**

> After graph-dependent validation succeeds and before a result is
> returned, every package the run's listings hold is checked against the
> module the Go command places it in (§9.4).

**S13. §9.4, within line 2588. Replace** "Outside it, one is shown only as a
target: as the relative path written beside the label of a target outside
the analysis root" **with:**

> Outside it, one is shown only as a target: as the folder part of a `...`
> pattern's label, which is a path below a module's or a member's folder,
> as the relative path written beside the label of a target outside the
> analysis root

**S14. §11, line 2825, third cell. Replace** "other than a target's
relative path beside its label and a suggested command's target (§9.4)"
**with:**

> other than the folder part of a `...` pattern's label, a target's
> relative path beside its label and a suggested command's target (§9.4)

**S15. §16, principle 27, line 3522. After** "beside the label of a target
outside it, however far that path climbs;" **add:**

> below a module's or a member's folder, in the label of a `...` pattern
> outside it;

**S16. §11, new rows:**

> | a `...` pattern outside the analysis root, outside a member's vendor directory | label by starting folder | exit 0; `module:` and the path below the folder of the matched module that holds the starting folder, else below the innermost workspace member's that holds it as written; a pattern above every matched module's folder takes the member's form; letter case and versions kept |
> | a filesystem-path pattern outside the analysis root that matched a package the Go command places in a module its import path is not within | stop | exit 2 with no result, in every command and test mode, for a pattern naming one directory and for a `...` pattern, one the vendor row labels included; the diagnostic names the pattern's position, the package and the module; patterns in typed order |
> | any other listed package the Go command places in a module its import path is not within | stop | exit 2 with no result in every command, after every validation of the configuration; a package only imported, and one listed only as a copy built for a test, included; the generated test program and external test packages not compared |
> | a `...` pattern outside the analysis root whose starting folder no reported module folder and no workspace member holds | stop | exit 2 with no result; the diagnostic names the pattern's position and the folder, and claims no change |

**S17. §11, lines 2881 and 2882.** In each third cell, **replace** "for a
target the vendor-refusal row does not refuse" **with:**

> for a target that neither the vendor-refusal row nor a stop of §9.4 ends

**S18. §11, line 2884, third cell. Replace** "exit 0; `vendor:` and the
pattern below that directory" **with:**

> exit 0, unless a package it matched is placed in a module its import path
> is not within (the stop's row); `vendor:` and the pattern below that
> directory

Line 2885 keeps its cell whole. Its last clause, "nor for a pattern naming
one directory, which keeps §9.4's import-path rule", stays true.

<!-- END PROPOSED TEXT -->

Sentences of line 2590 checked against the rule and left as they are
(repair of round 1's A8 and P2; the line was read whole, sentence by
sentence): the re-basing sentences; "A pattern naming one directory is
written as the import path the Go command gives the package it matched";
the vendor rule's two sentences and its refusal; "Each pattern is labelled
from the packages it matched itself"; the `std:` sentence, whose example
names one directory; "A label contains `:`"; the `target_locations`
sentences. The examples `module:example.com/dep:q/vendor/...` and
`module:example.com/olib:VENDOR/example.com/dep/...` are `...` labels
outside the vendor rule; the folder rule gives the same text where the
module's or the member's folder holds the start folder (**inferred**; the
fixture's cases with those labels are unchanged and pass).

## Changes to Accepted ADRs (proposed, not applied)

Each Accepted ADR would gain a dated amendment paragraph, as ADR-0001 and
ADR-0003 did for ADR-0011, and the lines below would be marked as amended
by this record. The lines are those of D69's list (DEFECTS.md:4017-4072,
checked by the search: all 25 ADR-0011 items and all 18 ADR-0012 items are
still at the lines given; round 1 wrote 26, miscounted) together with the places the search adds.

| Record | Lines | What changes |
|---|---|---|
| ADR-0001 | 215; 420-429 | "only relatively … outside it only as the relative path written beside the label": add the folder part of a `...` label. |
| ADR-0001 | 257-268 | The acquisition order gains the naming step and the final check; "No second collection is required" stays. |
| ADR-0003 | 260-261; 896-900; 1417-1430 | "recorded by its label": unless the run stops as §9.4 says. |
| ADR-0003 | 360-366 | An absolute `...` pattern outside the root is governed by §9.4's naming too. |
| ADR-0011 | D69's 25 items; and 293-299, 348-350, 363-369, 470-480, 502-528, 535-568, 576-600, 646-659, 866-868, 960, 978, 1004-1006, 1016-1018 | The `...` label is formed from folders, not import paths; a pattern can match several modules outside vendor mode; a label can carry a version and the cache's escapes in its folder part; links are followed for the comparison; a run can stop. |
| ADR-0011 | 1188-1291 (fixture runs 8 to 22) | Runs with a `...` pattern (13, 19) are re-derived under the rule; runs naming one directory are unchanged. |
| ADR-0012 | D69's 18 items; and 46-50, 345, 535-551, 598, 622-623, 719-721, 778-780, 946-953 | "Outside vendor mode … within one module" is false; "Patterns outside vendor mode are unchanged" no longer holds for `...` patterns; lines 946-953 expect a label for a pattern that matched a package whose import path is not within its module (`example.com/dep/p` in module `example.com/de`), which B now stops (the package is matched, so the stop is B, at naming; round 1 wrote B′). |
| ADR-0012 | 875, 889, 896, 913 (V9, V23, V30, V46) | `...` patterns at an outside member, not vendor-labelled: named by the new rule; the expected labels are unchanged where the member's folder names them. |

## The search D69 calls for

In round 1 five read-only agents searched, each with the same brief, and
this candidate spot-checked nine quotations against the files (all nine
found at the lines given). In round 2 two more searched: one read ADR-0004,
0005 and 0007 to 0010 whole, and one searched the tests by behaviour.
Everything in this section is **relayed** from their reports except where
marked. Categories: (a) an outside target is recorded by a label; (b) no
target is refused; (c) how a label is formed; (d) how many modules a
pattern matches; (e) machine-local paths, versions and the module cache in
output; (f) links and spellings; (g) the package-in-module condition; (h)
the acquisition order and the two listings; (j) §11 rows and their tests;
(k) lists that read as complete. Round 1's category (i), workspace members
and files changing during a run, drops out with the second ruling, and the
places found only for it are no longer listed.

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

ADR-0004, 0005, 0007, 0008, 0009 and 0010 were read whole in round 2
(8,492 lines; ADR-0004, 0005 and 0007 by one agent, ADR-0010 by a second,
ADR-0008 and 0009 by a third; the first spot-checked 17 of the others' line
ranges, all matching, and did not check their "no hits" claims). None of
the six states rule (a), (b), (c), (d) or (f), none holds a complete list
of exit-2 conditions, and no `module:`, `std:` or `vendor:` label, outside
pattern or symbolic link appears in them. Round 1's sentence that the six
hold "only quotations and adjacent text" was too wide; the live places are:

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
since ADR-0013 the label of a `...` pattern outside the analysis root is
formed from folders, and that a run stops in the three cases §9.4 names
instead of recording a label. Lines 2105-2110, in the open entry O9, quote
§9.4's condition on one `target` per analysis and depend on S9 (relayed).
The rest of the file was not read.

### Tests

Searched in round 2 by behaviour, not by the rule's words: labels of
outside targets, the one-directory stop, the two internal invariants this
record fixes, and the exit codes of outside patterns. **Method** (relayed):
165 test files under `cmd` and `internal`, the two files this candidate
adds left out, were searched with `grep -nE` for label prefixes
(`module:`, `std:`, `vendor:`), the invariants' and the stops' phrases,
`labelError`, `outsideModuleError`, `ErrVendorMember`, `renderTarget(`,
`RawModule`, `Patterns:`, `target_locations`, `../` and the exit-code
names; 73 files had a hit. `outsidemodule_test.go`, `outsidetarget_test.go`
and `rebase_test.go` were read whole, `vendorlabel_test.go` from line 150;
eleven more files around their hits; about 45 files were classified from
their `grep` lines alone. Nothing was run.

What the rule or a stop reaches:

- `cmd/depmag/outsidemodule_test.go`: D68's two tests. One expectation
  changes (below). Neither is registered in `internal/docs/matrix_test.go`.
- `cmd/depmag/outsidetarget_test.go`, runs 8 to 24: labels of patterns
  naming one directory, unchanged; runs 13 and 19 use `...` patterns into a
  workspace member, where the member's folder names them and the label is
  the same (**measured**: `TestOutsideTargetsAndTypedPathsFixture` passes
  at the tip, on main's code; the rule's effect on them is inferred).
- `cmd/depmag/vendorlabel_test.go`, vendor cases: `vendor:` labels are the
  vendor rule's and unchanged; the non-vendor `...` labels (cases 9, 23,
  30, 46, 49) keep their text for the same reason as above.
- `internal/collect/rebase_test.go:256-336`,
  `TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`: the one test
  that feeds `renderTarget` records built with a module path and no module
  folder (`mod(p)` at line 260, 13 records). Its `...` cases need the label
  formed from import paths alone, and its member list is `nil`: under the
  rule that is the fallback error's condition. Lines 299-303 are a record
  whose import path is not within its module's path, which the pattern
  matched: stop B.
- `internal/docs/matrix_test.go:551-567` registers §11's five
  outside-target rows; a new §11 row must be registered or that test fails
  (MX:590-597).
- No test asserts either internal invariant's text for a target, and
  `labelError`, `outsideModuleError` and "cannot label it and stops" appear
  in no test other than this candidate's change.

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
refusal"), `377-380`; `internal/collect/reported.go:150-164`;
`internal/report/surface.go:257-259`. By the earlier record's section 4.4,
kept, the code round corrects each comment it makes false.

### Not searched

- `PENDING-DECISIONS.md` outside lines 2060-2110.
- Non-test Go code beyond the comments above, which are keyword hits.
- Test fixtures' contents beyond five `go.work` files; the committed golden
  captures under `cmd/depmag/testdata`, for `module:` strings; about 45
  test files beyond their `grep` lines; `internal/docs/matrix_test.go:601-1031`.
- `DEFECTS.md` other than D69, `README.md` at the repository root,
  `docs/` outside `docs/decisions`, `GOVERNANCE.md` and `ai-governance/`.
- A search by reading and by phrase can miss a place worded otherwise.

## The tests this candidate adds

All in `cmd/depmag`. Layouts are the earlier candidates', built offline
from a file-system proxy under each test's own directory, each built once
where cases share it (D18). No test changes a layout while DepMag runs.

| Check | Test | Nearest case that differs |
|---|---|---|
| 1, 10: naming on stable projects; links; letter case | `dotsroute_test.go`: `TestTheDotsRouteOnAModuleCacheInsideAMember`, `…ThroughLinks` (with P3's layout LMEM-LDEEP-LMC), `…InVendorMode`, `…ThroughReplacementsAndNestedMembers`, `…KeepsTheTypedLetterCase` | In each layout, a pattern naming one directory; and `TestTheDotsRouteReportsTheGoCommandsRefusal` (17 layouts the Go command refuses, which pass at main) |
| 2: B on one directory | `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main's, wording changed by D9.3); `TestAPackageAPatternMatchedOutsideItsModuleStops`: `EDIT` (through the module cache) and `through-a-replacement` | `TestAPackageWithinItsModuleOutsideTheRootIsLabelled` (main's, unchanged); the replacement as vendored |
| 3, 9: B on `...`, the vendor rule's included; typed order | the same test: `EDIT`, `EDIT-every-command-and-test-mode`, `EDIT-two-stopping-patterns`, `EDIT-two-packages`, `a-vendor-rule-pattern` | `EDIT-nearest-patterns-that-do-not-stop`; `../o/vendor/corp.example/y/...` |
| 4, 5(a), 5(d): B′ in every command; after validation; byte order | `TestAnyListedPackageOutsideItsModuleStopsEveryCommand` | The same commands, and the same configuration, on the layout as vendored |
| 5(b): the listing with tests | `TestBPrimeCoversTheListingWithTests` | `--tests=exclude`; the layout as vendored in the three modes |
| 5(e): a naming error before B′ | `EDIT-two-packages`, last assertion | |
| 6: D53 | `TestAPackageListedOnlyAsATestCopyIsRecognised`; `TestTestProgramsAndExternalTestPackagesAreNotCompared` | The layout as vendored, in the three test modes |
| 7 (boundary only) | `TestAPatternAboveEveryMemberIsTheGoCommandsRefusal` | `../x/o/...`, named by its member |
| 8: a reported folder that does not exist | `TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget` | |
| 11: EDITP | `TestTheParentModuleAssignmentTheGoCommandReportsIsUsed` | the owner as vendored, `dep.example/q`; `TestAPackageAPatternMatchedOutsideItsModuleStops/EDIT` |

**Not met by a test in this round**, each needing a unit test with
controlled records, which needs product code: check 5(c) (B′ once over two
successful listings that differ); check 7 and F4 (the fallback naming
error, its message claiming no change, and its counterexample where a
member holds the start folder); check 9's second case (B before the
fallback error on one pattern); F1 (the choice among several folders). The
code round adds them.

`TestTheDotsRouteKeepsTheTypedLetterCase` checks on disk, with
`os.SameFile`, whether its two spellings reach one folder; where they do
not it skips and says why (the owner's answer 3).

Expectations that differ from the earlier candidates' or from main's, each
with the ruling that changes it:

| Case | Before | Now | Ruling |
|---|---|---|---|
| `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main) | "DepMag cannot label it and stops" | "DepMag stops" | D9.3, kept by the approved list |
| EDITP | a stop of the vendor check | exit 0, the Go command's assignment used | first ruling, second paragraph |
| a replacement directory that does not exist | stop C | the member's label | second ruling |
| B | what the stop names | the whole message | the owner's answer 1 |
| every test, case and wrapper of round 1 that changed a layout during a run | stop C, F, E1 or E2 | removed | second ruling |

Removed in round 2: `TestAFolderTheLabelDependsOnThatIsGoneStops`,
`TestAFolderTheLabelDependsOnThatLeadsElsewhereStops`,
`TestWorkspaceRecordsTheLabelDependsOnThatDisagreeStop`, the case
`EDIT-B-before-C`, the wrapper case of `TestBPrimeCoversBothListingsOnce`
(the test is renamed `TestBPrimeCoversTheListingWithTests`), and the `go`
wrapper on `PATH` itself. Their stable layouts are already among the
controls of `dotsroute_test.go` (MC, MCOL, REPV, the vendored MC).

Not carried from the earlier candidates' tests: everything for the deferred
checks (the vendor comparison, `--check-dependency-edits`, `go mod verify`,
the notes line) and the write-evidence tests.

## The carry-over list

Approved by the owner on 2026-12-11 with the three corrections, then
changed by the second ruling of that day as the handoff reads it (above).
As it now stands:

- **Kept:** D1, D2 (but for the fallback error's condition), D5; D3, D4,
  D7, D8, D9.1, D13, D39 and P3's fixture; D9.2's "compare in Go's own
  order"; D9.3 and its typed order among B stops; D11; D12 and D26's §11
  rows; D14's first four items; D17 without its clause on a change during
  the run; D6, D9.7, D18, D42; D25; D31 (process); D35 (two notes); D53;
  D55; section 4.4. R4's order within one pattern is B, then the fallback
  naming error.
- **Became an assumption:** D20's limit.
- **Dropped by the second ruling:** D9.4, D14's fifth item, D22's tests,
  D24's stops, D27's lookups, D37, D54's order and limit.
- **Added by the second ruling:** the fallback naming error.
- **Deferred:** D28 to D30, D32 to D34, D36, D38, D40, D41, D43, D44, D49
  to D52, D56, D60, P2.
- **The owner's separate items, outside this candidate:** D45 to D48 and
  D57 to D59 (write evidence; no record filed yet); D23 (the owner's defect
  about test time).
- **History, not carried:** D9.5, D9.6's ban, D10, D15, D16, D19, D21, P1.

## For the code round

Not started. It needs the owner's explicit approval of the semantics and
of the two draft messages. Non-test Go files it would change:
`internal/collect/collect.go`, `internal/collect/target.go`,
`internal/collect/outsidemodule.go` (the earlier record's D6) and
`internal/collect/reported.go` (this record, (c) above). It would add no Go
command: the member list, the module folders and `GOROOT` come from the
commands DepMag already runs (`go env`, `go list -m -json`, `go list
-deps`). It adds the unit tests named above, changes the records of
`rebase_test.go`'s unit cases, registers the new §11 rows in
`internal/docs/matrix_test.go`, and corrects each code comment it makes
false.
