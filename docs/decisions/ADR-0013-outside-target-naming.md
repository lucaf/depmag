# ADR-0013 — How a `...` pattern outside the analysis root is named, and when a run stops instead

**Status:** Accepted, by explicit human instruction, in the commit that applies its specification text
**Date:** 2026-12-17

Would amend §§2.1, 9.1.1, 9.4, 11 and 16 and the Accepted ADR-0001,
ADR-0003, ADR-0011 and ADR-0012 on acceptance. This record proposes the
specification text and the amendment paragraphs, and lists the ADR lines
that change. It applies none of them. Phase 1 of the candidate
`candidate/d69c` wrote this draft, the search DEFECTS.md D69 calls for, and
a focused set of regression tests, and changed no product code. Phase 2,
the code round, implements the proposed text the owner approved on
2026-12-17 ("For the code round"). This record stays Proposed in the
candidate: the specification text and the amendment paragraphs are applied
by the owner's acceptance patch. One of its stops, the cache stop, covers `...`
patterns inside the analysis root too (the owner's decision of 2026-12-13).
Every measurement here used go1.27.1 and no other Go version, and the Go
command's source was read at go1.27.1 only, most of it by the reviews,
whose reading is relayed.

**Note of 2026-12-19.** The owner accepted this record on 2026-12-18, in
`3797550` (`37975501b180345c4879378db2ea8bce63198b1c`), which applies its
specification text in §§2.1, 9.1.1, 9.4, 11 and 16, S23's amendment
paragraphs in ADR-0001, ADR-0003, ADR-0011 and ADR-0012, and an
annotation to `PENDING-DECISIONS.md`'s entry O8. The sentences here and
below that say the record would amend them, applies none of them, stays
Proposed, or is not applied describe it before that commit and are left
as written. So does "main" where it names the code DepMag had, as in "The
defect at main, measured" and the column "At main": that is the code at
`b533899`, which `main` no longer is. The Go 1.26 facts in "Limits,
stated" were not measured for this record: they are relayed, with the
version each was measured on.

Every citation of the specification, the ADRs, the code and the tests is
pinned to `b533899` (`b5338990d6a93eacb9e4e4a57d88e4f31c8fa7e3`), the commit
this candidate branched from. Every measurement used go1.27.1,
darwin/arm64, with `GOPROXY=off GONOPROXY=none GOSUMDB=off
GOTOOLCHAIN=local`, except that the fixture builders fill their caches
from a proxy of files they write in the test's own temporary folder,
and the two first-download subtests run with `--allow-download`
against that proxy, the first run of each downloading from it. No measurement used the network.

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

A second question came up while answering the first. A `...` pattern that
starts above the Go module cache, as `./...` typed in a module that keeps
its cache in `modcache/`, can match the packages of a downloaded
dependency. Inside the analysis root main then exits 0 and reports that
dependency as first-party; outside it main fails with an internal
invariant (measured, below). What does DepMag do with such a pattern?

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

The owner's fourth decision of 2026-12-12, after its question as the
handoff relays it. It is verbatim but for one omission, marked `[…]`: a
clause that names the owner's advisor, left out by the owner's decision of
2026-12-13 (relayed: the owner chose to drop only those words and mark the
omission). The rerun the answer reports is relayed.

4. Does "Go's existing listing identifies it unambiguously" cover a package
   the Go command reports in the vendor directory? Option (a) was "by the
   package's reported directory only"; option (b) was "also by the module's
   reported folder joined with the package's path within the module".

> (b). I reran all four vendor-mode layouts with Go 1.27.1 on macOS. In
> each, the module folder and the package’s path within it uniquely
> identify the starting package in a.example/x. That gives the same label
> with and without /..., using information Go already returned. Use only
> packages matched by that specific pattern. If those records give no
> unique answer, use D14. […] under (b), these four fixtures test the
> starting-package rule. D14 needs separate coverage.

The owner's naming choice of 2026-12-12, made after those four decisions,
verbatim. It answers which of the records' ways of naming to keep where
layouts were found in which the start folder's own package is misleading
or absent (the question as the handoff relays it):

> Choose the existing package list. Use the starting folder's package when
> Go's records identify it reliably. Otherwise use the nearest module
> folder, then the workspace member. In unusual layouts, folder/... can
> have a different label from folder alone. That's a reasonable limit and
> keeps your decision to use the information Go already returned.

The owner's decision of 2026-12-13 on a pattern that starts above the
module cache, verbatim. Its "option 1" is the stop this record calls the
cache stop (the handoff's reading):

> I agree with option 1 for every filesystem pattern containing ..., inside
> and outside the analysis root. Stop only when the same pattern starts
> strictly above the configured Go module cache and directly matches a
> versioned dependency supplied without a directory replacement. Name the
> pattern and dependency in the error, and return no report. This covers
> the silent misclassification we reproduced with both ./... and ./.../sub.
> An explicit cache target such as ./modcache/... remains allowed when Go
> accepts it. If another pattern in the same command independently triggers
> the stop, the command still stops. Existing Go refusals keep their place.

Its words "inside and outside the analysis root" take this record beyond
the first ruling's "outside-target naming failures".

Three readings of that decision are the handoff's, stated to the owner and
not separate owner decisions; the owner's words govern:

- "Configured Go module cache" is the cache the Go command uses, as `go env
  GOMODCACHE` reports it, the default included. (Superseded for "as
  `go env GOMODCACHE` reports it" by the owner's decision 18 of
  2026-12-16, below: the module cache's path is that value cleaned by
  text. What the Go command reads at that path is no part of the rule,
  by decision 22 of 2026-12-17.)
- "Starts strictly above" holds compared as typed or with both paths
  resolved through symbolic links. (Superseded by the owner's decision
  12 of 2026-12-16, below: the resolved paths decide where both
  resolve.)
- Where several patterns or dependencies qualify, the message names the
  first typed pattern and the first dependency in byte order of import
  path.

The owner's answers of 2026-12-15 to five questions this record's previous
draft and its reviews raised, verbatim. A checker drafted them and the
owner approved them on that date (relayed from the handoff). `[…]` marks
pointers to temporary log files on the checker's machine, left out by the
handoff. The measurements they mention are the checker's; what this record
relies on it measures itself, below. The questions: Q1, the internal
guard's message; Q2, the cache stop's message; Q3, where the cache stop
comes among the errors; Q4, how far the starting-package step and its
safeguard reach; Q5, how §2.1 counts the refusals of a target.

> Q1: Keep the guard message. The draft gives the user the three facts they
> need to report the problem: Go accepted the pattern, DepMag could not
> name it, and where it started.

> Q2: Include one fix-it line. Let the candidate draft the final wording.
> Both remedies were measured: naming the packages individually kept
> dep.example/q external, and moving the cache outside the scanned folder
> did the same with ./.... […]

The checker's follow-up on Q2, approved with it:

> I verified both remedies in vendor mode, in a standalone module and in a
> workspace. Naming the project's packages individually worked. Moving the
> cache outside the scanned folder and pointing GOMODCACHE to its new
> location also worked. All four runs succeeded and reported the
> dependency as external. […] Changing GOMODCACHE alone failed when the old
> cache was still inside the scanned folder. That distinction belongs in
> the advice. […] 'Move the module cache outside the scanned folder and set
> GOMODCACHE to its new location, or name the intended packages
> individually.' Ask the candidate to keep the vendor-mode controls for
> both remedies.

> Q3: Check for the cache overlap before configuration discovery. Keep the
> earlier Go and target eligibility checks first. Pin that the cache
> refusal wins over an unreadable --config and over B on pattern 1 when
> pattern 2 triggers the cache refusal. Also pin the deliberate
> ./modcache/... scan that still reports a broken config. The inputs are
> already available at that point: Collect receives the effective
> GOMODCACHE from runner.Env() and the package matches from go list before
> calling ownership.Discover. GOMODCACHE is in the Go environment record.
> The proposed precedence still needs a test. […]

> Q4: Use the starting-package step only for exact folder/.... Other
> wildcards go to D14, then the workspace member, then the internal guard
> if neither can name the scan. For the consistency check, compare ordinary
> matches from the same module and treat Go's standard-library packages as
> one group. Use that group only for checking the label. The existing rule
> that a successful target must match at least one module-owning package
> still applies.

> Q5: Name the target refusal grounds and define what the list covers.
> Include reserved names, unanchored patterns, a pattern that matches
> nothing, a target whose matched packages all belong to no module, the
> vendor-layout refusal, B, and the cache refusal. The no-match check
> applies per pattern. The no-module check applies to the combined target.
> Keep B′ with the checks on the collected build, where it also covers
> imported packages.

With them (relayed from the handoff) Q1 to Q5 are resolved; the cache
stop's final message and the revised hashed text go back to the owner for
approval.

**The owner's decisions of 2026-12-16** (relayed from the handoff, which
states them in these words; the measurements behind them are a checker's,
relayed, and this candidate measured what its tests rely on):

> 1. `./vendor/...` keeps working. In vendor mode, a filesystem `...`
> pattern, read in its canonical form, whose text after the start folder
> is exactly `...` (an exact `folder/...`), and whose start folder is at
> or below the vendor directory the Go command reads in that run (beside
> go.work in a workspace, at the main module's root otherwise), does not
> get the cache stop for a matched package whose reported directory is at
> or below that start folder and outside the module cache. It applies per
> package: a matched package that does not meet it still gives the cache
> stop. Containment in the cache uses the comparisons already approved:
> whole path elements, as written or with symbolic links resolved on
> both. Every other case keeps the cache stop as approved.

> 2. The cache stop's message: shorten the explanation to say that the Go
> command directly matched package P from module M V, and that this would
> count that module as first-party in this analysis. Keep the quoted
> pattern, the cache's location and the fix-it line. The final wording
> comes back to the owner.

> 3. Fix the untrue statements listed below in this pass. By the owner's
> ruling (DEFECTS.md:2465-2466 at b533899: "A finding that a record
> asserts something untrue is CORRECTNESS and blocks, in prose or in
> code"), each blocks.

**The owner's decisions 4 to 6 of 2026-12-16** (relayed from the handoff,
which states them as approved in these words; "you" in decision 6 is the
owner; decisions 1 to 3 stand):

> 4. The four answers:
> - folder names are compared as written, so `./vlink/...` stops in the
>   measured layout;
> - "DepMag stops" goes back into the message;
> - the full cache message, fix-it line included, comes before the
>   duplicate-ID error;
> - the message names the first package that is not exempt and meets the
>   stop conditions, in import-path byte order.

> 5. The rule written once:
> - the full rule goes in §9.4, and §9.1.1 says only when the check runs;
> - every other place points to §9.4;
> - the examples and tests are checked against §9.4.

> 6. One repair pass. Each fix cites the decision behind it, or is flagged
> to you as a new product choice. An independent review checks the
> repairs, then the round stops and reports what's left.

How far they reach is the handoff's reading and not the owner's words
(relayed); this candidate found no place that reads otherwise:

- Decision 4, first point, covers the two comparisons decision 1 did not
  name: the start folder against the vendor directory the Go command
  reads, and a package's reported directory against the start folder.
  The measured layout is a link `o/vlink` to `o/vendor` with the cache at
  `o/vendor/mc`. Comparisons with the module cache keep decision 1's
  rule. (Superseded for the last sentence by decisions 8 and 12, below:
  the one comparison with the module cache left is the start folder's,
  and decision 12 governs it.)
- Decision 4, third point, applies to the cache stop the owner's ruling
  of 2026-10-29 (read, `docs/implementation/DEFECTS.md:5827-5831` at `b533899`: "a
  conflict does not displace any other target finding its records
  establish, each kept in its existing order"), and settles where the
  fix-it line stands.
- Decision 4, fourth point, leaves the order of patterns as it was: the
  first typed.
- Decision 5 covers the cache stop. The naming rule, B and B′ are not
  changed by it.
- One reading of decision 1's "resolved on both" is a checker's, shared
  by the handoff, and not an owner decision (relayed): either the
  written comparison or the resolved comparison can establish that a
  directory is inside the module cache, and the resolved comparison is
  made only where both paths resolve. (Superseded by decision 12, below;
  S9 no longer states it so.)

**The owner's decisions 7 to 11 of 2026-12-16** (relayed from the
handoff). The handoff gives the owner's words, verbatim: "I trust you
guys, just bear in mind the goal of the project and make sure that the
decisions are in line with it and the scope. If you can ensure that,
print the prompt". With them, by the handoff, the owner approved the
five recommendations below, made by an advisor and a checker, after the
advisor checked them against §1, §2.1 and principles 8, 24 and 34 of the
specification (all relayed). The five, in the handoff's words; decisions
1 to 6 stand except where decision 8 amends decision 1:

> 7. Where the written and the resolved comparison disagree on whether a
> start folder starts above the module cache or is the cache or lies
> inside it, it counts as the cache or inside it, and the run is not
> stopped. […]

> 8. Decision 1's "and outside the module cache" is dropped from the
> vendor exception. The exception keeps:
> - the canonical pattern's text after its start folder exactly `...`;
> - the start folder at or below the vendor directory the Go command
>   reads;
> - the package's reported directory at or below the start folder,
>   compared as written;
> - judgment per package.
>
> This amends decision 1.

> 9. Decision 4's third point (the whole cache message before the
> duplicate-ID error) stays in the record and its test, not in the hashed
> text.

> 10. A module replaced by another module at a version is named as the
> module required. The basis: DepMag's module identity is the required
> path (internal/collect/collect.go:852-856 at b533899, read: `ID:
> model.ModuleID(m.Path), Path: m.Path, Version: m.Version`), with the
> replacement recorded beside it.

> 11. The cache stop's message as drafted at bc06d2e ("Messages") is
> approved.

What they change here:

- Decision 7 settled which sentence of S9 governed where its two
  comparisons disagreed about a start folder. Decision 12, below,
  replaces it.
- Decision 8 removes the exception's fourth condition and the sentence
  that said how it was compared.
- Decisions 9 and 10 change no hashed text: each confirms what this
  record already did.
- Decision 11 approves the message in "Messages".

**Measured before they were applied** (this candidate, at `bc06d2e`,
main's code; the handoff asked for the three layouts and gave what it
expected of each, inferred from the Go command's source). The records are
those of `go list -e -pgo=off -deps -json` that carry a `Match`; DepMag
runs the Go command without `-e`, and that form's result is given too.

| Layout, typed in `o` | Pattern | The Go command | Main | The handoff expected |
|---|---|---|---|---|
| T1. Vendored alone; q's module also holds `q/extra`, which `o` does not import and `vendor/` does not hold; the cache at `vendor/dep.example` | `./vendor/...` | without `-e`: exit 1, "cannot find module providing package dep.example/q/extra: import lookup disabled by -mod=vendor". With `-e`: q and q/sub in `vendor/dep.example/q`, module `dep.example/q v1.0.0`, and a record for `dep.example/q/extra` with that error, no module and no directory | exit 2, nothing on standard output, the Go command's error | that refusal |
| T2. Vendored alone; the cache at `vendor/dep.example` also holds `dep.example/q@v0.9.0` | `./vendor/...` | without `-e`: exit 1, "pattern ./vendor/...: directory vendor/dep.example/dep.example/q@v0.9.0 outside main module or its selected dependencies". With `-e`: q and q/sub as in T1, and a record for the pattern with that error | exit 2, nothing on standard output, the Go command's error | that refusal, or the vendored copies alone |
| T3. Module mode; the cache is `o/modcache`; a link `o/modcache/dep.example/q@v1.0.0/up` leads to `o/modcache`, and GOMODCACHE is spelled through it | `./modcache/dep.example/q@v1.0.0/...` | exit 0 in both forms: q and q/sub, module `dep.example/q v1.0.0`, reported at `<the cache as spelled>/dep.example/q@v1.0.0` and below | exit 0, q and q/sub matched, `dep.example/q` first-party | the Go command's refusal, or exit 0 by decision 7 |

Each agrees with what the handoff expected. In T3 the start folder as
written holds the cache one element below it, and with links resolved in
both paths it lies inside the cache: it does not start above the cache,
by decision 7 then and by decision 12 now, and S9 gives exit 0
(inferred). A second form of T3, with the link at
`o/modcache/dep.example/up` and the pattern `./modcache/dep.example/...`,
gave the same (measured; not pinned).

**The owner's decisions 12 and 13 of 2026-12-16** (relayed from the
handoff). The handoff gives the owner's words, verbatim: "Produce the
prompt, make sure that we won't get further issues as much as possible".
They followed a checker's recommendation, which the advisor shared
(relayed): "Approve 1B and the original module's selected version as
decisions". The two, in the handoff's words:

> 12. Where the written and the resolved comparison disagree about a
> `...` pattern's starting folder and the module cache, the resolved one
> decides. Compare the resolved starting folder and module cache when
> both paths resolve; otherwise compare them as written. The vendor
> exception keeps its written-path comparisons. This replaces decision
> 7, and with it the reading that either comparison is enough

(the handoff then names the two readings replaced, the handoff's of
2026-12-13 and the checker's applied in round 8, and asks that their
quotes be kept and marked superseded, as they are above).

> 13. Where another module at a version replaces the module, the
> diagnostic names the module and version the Go command reports in the
> package's Module field, which is the original module's path and
> selected version, not the replacement's. This sharpens decision 10.

Their basis, as the handoff gives it (relayed; the measurements are a
checker's, and this candidate measured each layout again for its tests):

- Decision 12: one scan gets one answer. With the cache at
  `o/x/modcache` and a link `o/x/modcache/up` to `o/x`,
  `./x/modcache/up/...` gives the Go command the records `./x/...`
  gives, and main counts `dep.example/q` first-party in both. The rules
  it serves are the first-party set (`spec/depmag_spec.md:724-725`) and
  principle 7 (`spec/depmag_spec.md:3466`). And a cache link that leads
  out of `vendor/` no longer stops a scan that never reaches the cache.
- Decision 13: for `dep.example/q v1.0.0` replaced by `dep.example/q2
  v1.3.0` the Go command reports the package's module as `dep.example/q
  v1.0.0` with the replacement beside it, and DepMag's module identity
  takes the path and the version from that field (read,
  `internal/collect/collect.go:854-855`).

**Checked before they were applied** (this candidate, at `5f3a3c3`,
main's code). Every run of the CLI that the tests of `cmd/depmag` make
with a filesystem-path `...` pattern was logged with its start folder
and the module cache the Go command reported, each compared as written
and with links resolved: 1,400 pattern runs. In 57 the two comparisons
differ, in two of them because the cache's path does not resolve. In
none does the rule of decision 12 give another answer than
the rule this record had under decision 7 on whether the start folder
is above the cache (measured), so no existing expectation changes
(inferred). Two layouts that no test held get another outcome, and
both are now pinned: the link that leads from inside the cache to a
folder above it, which now stops
(`a-link-inside-the-cache-that-leads-above-it`), and, in vendor mode, a
cache link that leads out of the start folder, which no longer stops
(the leaf `vendor-mode` of
`a-cache-link-that-leads-outside-the-start-folder`). That subtest's
leaf `module-mode` is a control and pins no rule: its pattern matched
nothing of the dependency, so it exits 0 under every comparison (the
fixture review of round 10, relayed).

Which directions the tests pin, each with what the two comparisons
give for the start folder:

| As written | Resolved | S9 | Pinned by |
|---|---|---|---|
| not above the cache | above it | above: the stop | `a-linked-start-folder`, MCWL, MCOL, MCCW and GWL; `vendor-mode-a-link-to-the-vendor-directory` |
| above the cache | the cache, or inside it | not above | `the-cache-spelled-through-a-link-inside-it` |
| inside the cache | above it | above: the stop | `a-link-inside-the-cache-that-leads-above-it` |
| above the cache | apart from it | not above | `a-cache-link-that-leads-outside-the-start-folder`, its leaf `vendor-mode` |
| apart from the cache | the cache, or inside it | not above | MCOL, MCLK, MCWL, MCCW, the layouts of `TestTheDotsRouteThroughLinks` |

The table has the directions the tests pin and not every one that
can be built. A link inside the cache that leads to the main module's
root is refused by the Go command (measured;
`a-link-inside-the-cache-to-the-module-root`). So are links to a
workspace member's root and to the root of a nested module that is not
a member (the fixture review of round 10, relayed). A link to the root
of a directory replacement is accepted where the replacement holds no
package the Go command's `...` would match there, as where it holds
none or holds its only package below `_x/` or `testdata/`, and S9 then
gives the stop for a pattern typed through it; in the three layouts
measured where the replacement holds such a package, at its root or
below, the Go command fails the run and S9 is not reached (the reviews
of rounds 10 and 11, relayed; not pinned). Two more directions are reachable and stopped by no rule this
record has had: a start folder inside the cache as written that is the
cache, or apart from it, once resolved (the fixture review, relayed;
not pinned). Some directions cannot occur, since one path cannot
resolve to two folders: among them a start folder that is the cache as
written and above it once resolved.

Where a path does not resolve, decision 15, below, settles what S9
does.

**The owner's decisions 14 to 17 of 2026-12-16** (relayed from the
handoff). The handoff gives the owner's words, verbatim: "approve 1–4
with Codex's clarification". By the handoff they approve the four items
below, which the advisor recommended and a checker agreed with,
together with the checker's clarification. The four, in the handoff's
words:

> 14. Drop S21's explanatory sentence, "Where a pattern does so, the
> enrolment is not visible in it." […] No rule changes.

> 15. Do not stop when the module cache is confirmed not to exist,
> including a symbolic link to a missing folder. Any other failure to
> resolve the cache's path keeps the current rule, the comparison as
> written. This amends decision 12.

> 16. Keep the approved message. "Starts in a folder that holds the Go
> module cache" describes the folder the scan starts in once links are
> followed, which is the folder decision 12 makes decisive. […] the
> wording does not change.

> 17. Fix R2 and the trivial notes now. Tests that only add coverage
> wait for the code round. The checker's clarification, as approved,
> replaces "new findings outside the approved text don't block approval
> of the hash": "A new typo or missing test can go into the code round
> if the rule is clear and the existing evidence supports it. But if a
> test or note reveals that the rule gives the wrong result, settle that
> before approving the hash. The location of the finding doesn't change
> what it proves."

Each "[…]" here stands for the handoff's pointer to the finding of the
review of the repairs of round 10 that the decision answers, R1 for
decision 14 and its question on the message for decision 16.

The basis of decision 15, as the handoff gives it (a checker's
measurements, relayed; this candidate measured each again for its
tests): with GOMODCACHE naming a folder below `vendor/` that does not
exist, or a link below `vendor/` to a folder that does not exist, the
Go command lists the vendored q and q/sub alone for `./vendor/dep...`,
and the cache is still absent after the run. Where the Go command
downloads into an empty cache, the cache exists when its listing
returns, so the check sees it; on that first run `./...` matched the
project's packages alone, q being listed as an import only, and on the
next run `./...` matched q, which is the run the stop is for. That
holds for a run with one listing in which `./...` is typed alone or
first: typed after `dep.example/q/...`, `./...` matched q and q/sub in
the one listing of a first download, and S9 stops that run on pattern 2
(the semantic review of round 12, measured there, relayed; inferred
for S9). With `--tests=only` a first download
takes two listings, the second matched q and q/sub, and that first run
is a run the stop is for too: main's report in it is wrong, giving
`dep.example/q` test-only surface (the review of the repairs of round
11, measured there, relayed). Decision 20, below, answers it.

What they change here:

- Decision 14 removes one sentence of S21. No rule changes.
- Decision 15 adds to S9 the case of a module cache confirmed not to
  exist, and keeps the comparison as written for a path that does not
  resolve for another reason. Two runs pin its first case
  (`vendor-mode-a-module-cache-that-does-not-exist`, two layouts);
  beside them the same pattern with the cache physically at `vendor/mc`
  stops (`vendor-mode-a-narrower-wildcard-beside-the-cache`).
  `a-first-download-into-an-empty-cache` pins nothing of decision 15:
  its first run is a control, since the cache exists when the check
  runs and no package qualifies, and its second run is the stop every
  earlier text gave (the two reviews of round 11, relayed). It holds
  the layout of the decision's basis. Decisions 18 to 20, below, amend
  this decision and say what the other reasons are.
- Decision 16 keeps the message and gives its reading: the folder a
  pattern "starts in" is the one its scan starts in once links are
  followed. For `./x/modcache/up/...` that is `o/x`, which holds the
  cache.
- Decision 17 sorts the findings of a review: one that shows the rule
  giving a wrong result is settled before the hash is approved, and a
  slip or a missing test that leaves the rule and its evidence standing
  can go to the code round. "For the code round" lists what was carried
  forward, each with its reason.

**The owner's decisions 18 to 21 of 2026-12-16** (relayed from the
handoff). The handoff gives the owner's words, verbatim: "approve 1-4".
By the handoff they approve the four items below, which a checker
proposed and the advisor endorsed with one precision on the fourth. In
the owner's words quoted with decisions 14 to 17, "Codex" names that
checker. The four, in the handoff's words:

> 18. Use the folder Go uses. Clean the cache path the way Go does, by
> text, before following links or checking whether it exists. A
> relative path counts from the folder Go ran in, and any refusal by Go
> is passed on.

> 19. No cache, no stop. The scan runs when there is definitely no
> cache folder: a missing folder, a link to one, a file, or a path
> through a file. A permission or link error keeps the cautious
> comparison. This amends decision 15.

> 20. Check after each listing. Stop only when the cache is inside the
> scanned folder and that listing directly selected a qualifying
> package, with the vendor exception unchanged. The whole sequence is
> written in one place, S9.

> 21. Name the cleaned path in the error: the cache's path as decision
> 18 cleans it, not the path reached by following links. The approved
> wording (decisions 11 and 16) does not change.

The order of the checks came as the advisor's and the checker's
reading of decisions 18 to 20, given in the handoff of round 12 and
not a decision of its own (relayed). For the resolver and for what
follows where it gives up, that attribution is history: the owner's
decision 22 of 2026-12-17, below, is now their authority. The rest of
the order stays that reading. After each listing: the starting folder
and the cache's path are cleaned by text, a relative value of
GOMODCACHE being first joined to the working directory as the Go
command spells it and then cleaned (decision 22); symbolic links are
resolved by Go's standard resolver (decision 22, whose words are "Go’s
standard link resolver"; that it is `filepath.EvalSymlinks` is this
record's identification); the cache is confirmed absent, and there is no stop, where the
resolution reports that the path does not exist or that a component is
not a directory, or where the resolved cache is not a directory; where
the resolution fails for any other reason, as permission denied or too
many links, the cleaned paths are compared as written, which is the
fallback decision 22 applies where the resolver gives up; otherwise
the resolved paths are compared. S9 states that order without naming a
function. That function follows 255 links and fails at the next with
the error it gives a loop (the semantic review of round 12, measured
there, relayed). The 255 count every link met in resolving one path,
not the links of one chain: through one more link in the path before a
chain, a chain of 254 resolves and one of 255 does not (the review of
round 12b, measured there, relayed). "As the Go command spells it" is
the spelling DepMag gives the Go command for its working directory,
which follows the PWD variable DepMag is started with (that review,
read there in main's code, relayed), so the code round needs no Go
command to learn it. In the layout the review of round 12's repairs
measured for its R4, the working directory spelled through a link and
GOMODCACHE `../o/vendor/mc`, the joined and cleaned path names no
folder, the cache is confirmed absent and the run exits 0 (inferred by
the review of round 12b; pinned by the code round, below). S9 says that a resolution which gives up on the
number of links has not resolved the path, so such a chain takes the
comparison as written, by decision 19's "link error" and by decision
22.

Their basis, as the handoff gives it (relayed; each layout measured
again by this candidate, below):

- Decision 18: `go env GOMODCACHE` prints the value as set, while the
  Go command uses it cleaned. (Qualified by the review of round 12's
  repairs, measured there, relayed: the folders below the cache's root
  are read and written at the cleaned path, while the root itself is
  made at the path as set; and for a relative value the Go command
  reads no cache folder at all.) With GOMODCACHE `<o>/lnk/../modcache` it
  reads the cache at `<o>/modcache`, and main counts `dep.example/q`
  first-party. The Go command builds each cache folder by joining
  GOMODCACHE with the folder's name, which cleans the path (the Go
  source installed with go1.27.1, `cmd/go/internal/modfetch/cache.go:97`,
  read by the advisor, relayed). The test helpers clean paths
  themselves, so no earlier fixture met an uncleaned spelling.
- Decision 19: the Go command treats a cache entry that is not a
  directory as unusable (`cache.go:102-103`, relayed). A path through a
  file gives "not a directory", and a loop "too many levels of symbolic
  links". For a chain of links that ends outside `vendor/` one lookup
  of the path gives the loop's error, while resolving link by link
  reaches the folder outside, and the Go command lists the vendored q
  and q/sub alone.
- Decision 20: with `--tests=only` a first download takes two
  listings, and the second alone matched q; main's report in that run
  is wrong.

**Measured before they were applied** (this candidate, at `f4957be`,
main's code, go1.27.1, darwin/arm64). "Before" is what S9 gave at
`f4957be`, "now" what it gives under decisions 18 to 21; both are
inferred, and the Go command's records and main's results are
measured. Unless said otherwise the module is `o` alone, requiring
`dep.example/q v1.0.0`.

| Layout | Run | The Go command | Main | Before | Now |
|---|---|---|---|---|---|
| the cache at `o/modcache`, a link `o/lnk` to `far/a/b`, GOMODCACHE the string `<o>/lnk/../modcache`; nothing at `far/a/modcache` | `./...` | `go env` prints the string as set; q and q/sub listed from `o/modcache`, matched by `./...` | exit 0, q first-party | unsaid: no stop read as printed, the stop read as cleaned | the stop, naming `<o>/modcache` |
| the same, an empty folder at `far/a/modcache` | `./...` | the same | the same | unsaid: no stop read as printed | the stop, naming `<o>/modcache` |
| vendored, the cache at `o/vendor/mc`, GOMODCACHE the relative `vendor/mc` | `./vendor/dep...` | accepted; the vendored q and q/sub | exit 0, q first-party | unsaid for a relative path | the stop, naming `<o>/vendor/mc` |
| the same | `./vendor/m.../sub` | refused: "directory vendor/mc/dep.example/q@v1.0.0/sub outside main module or its selected dependencies" | exit 2, the refusal | the refusal | the refusal |
| the same | `./...` | o's two packages matched; q imported only | exit 0, q external | exit 0 | exit 0 |
| module mode, GOMODCACHE the relative `modcache` or `./modcache` | `./...` | refused: "GOMODCACHE entry is relative; must be absolute path" | exit 2, the refusal | the refusal | the refusal |
| vendored, GOMODCACHE a regular file `vendor/afile` | `./vendor/dep...` | accepted; the vendored q and q/sub | exit 0, q first-party | the stop, naming a file | exit 0: confirmed absent |
| vendored, GOMODCACHE `vendor/modules.txt/cache`, a path through a file (the test spells it `vendor/afile/cache`) | `./vendor/dep...` | the same | the same | exit 0 by "names nothing"; the system's error is "not a directory" | exit 0: confirmed absent |
| vendored, GOMODCACHE below `vendor/` through a chain of forty links that ends in `outside/cache` (the test uses sixty-four, more than the forty a Linux lookup follows; the fixture review of round 12, relayed) | `./vendor/dep...` | the same | the same | unsaid: one lookup gives "too many levels of symbolic links", link by link it resolves outside | exit 0: resolved, apart |
| vendored, GOMODCACHE `vendor/_a/cache`, `_a` and `_b` links to each other | `./vendor/dep...` | the same | the same | unsaid | the stop: the cautious comparison |
| vendored, GOMODCACHE `vendor/_locked/cache`, `_locked` of mode 000 | `./vendor/dep...` | the same | the same | the stop | the stop: the cautious comparison |
| the same | `./vendor/...` | the same | the same | exit 0, exempt | exit 0, exempt |
| the cache at `o/modcache`, GOMODCACHE `<o>/MODCACHE`, or `<lay>/O/modcache`, on a file system that folds case | `./...` | refused: "directory modcache/dep.example/q@v1.0.0 outside main module or its selected dependencies" | exit 2, the refusal | the refusal | the refusal |
| GOMODCACHE `<o>/modcache/`; also `//` at its end, `<o>/./modcache`, `<o>//modcache` | `./...` | q and q/sub listed from `o/modcache`, matched | exit 0, q first-party | the stop; the path named unsaid | the stop, naming `<o>/modcache` |
| GOMODCACHE `o/newcache`, absent; `--allow-download --tests=only`, first run | `./...` | two listings: the first, with tests, downloads and has q as an import only; the second has q and q/sub matched | exit 0 with a report | the stop, by "each of the two loads" | the stop, met after the second listing, through that load's words |
| the same with `--tests=include`, first run | `./...` | one listing; q an import only | exit 0 | exit 0 | exit 0 |

In no run did a listing directly select a package that is not exempt
from a cache inside the start folder without S9 now stopping it
(measured for the listings; inferred for S9). Each row is pinned by a
test except these, which are measured and in no test: the spelling
`<lay>/O/modcache`, the relative `./modcache`, the three further
spellings beside the trailing slash, `./...` and `./vendor/...` in the
vendored rows, and the row with `--tests=include`.

What they change here:

- Decision 18 fixes which path the module cache's is, and S9 says it.
  Pinned by `a-cache-path-the-go-command-cleans` (three leaves) and
  `vendor-mode-a-relative-cache-path`; the refusals by
  `a-cache-path-the-go-command-refuses`.
- Decision 19 widens "confirmed absent" to a file and a path through a
  file, and names the other reasons. Pinned by
  `vendor-mode-a-module-cache-that-does-not-exist`,
  `vendor-mode-a-module-cache-path-that-is-no-folder`,
  `vendor-mode-a-chain-of-links-that-ends-outside-the-start-folder`
  and the two leaves of
  `vendor-mode-a-cache-path-that-does-not-resolve-for-another-reason`.
  The leaf with a folder of mode 000 is skipped where the mode does
  not deny the path, as for root.
- Decision 20 has the whole sequence in S9, with the check after each
  listing. S13 keeps the check's place in the order of one listing and
  is unchanged: §9.1.1's order is that of each listing. Pinned by
  `a-first-download-with-tests-only`; beside it the first run without
  the flag exits 0 (`a-first-download-into-an-empty-cache`).
- Decision 21: C in "Messages" is the cleaned path. No earlier test's
  C changes, each having set a cleaned absolute GOMODCACHE.

**The owner's decision 22 of 2026-12-17** (relayed from the handoff of
round 12b). The owner's words, verbatim:

> Choose B. Delete the claim about where Go reads and writes the cache
> from S9 and “Messages.” Keep the absolute diagnostic path for
> relative settings. Join the relative path to the working directory as
> Go spells it, then clean it. Use Go’s standard link resolver and
> apply the existing fallback if it gives up.

By the handoff, "B" was the advisor's option: delete the claim, get one
fresh review, then put the new hash to the owner. A checker had
recommended approving the hash of round 12 as it stood, and the owner
chose B (relayed).

It answers four findings of the review of round 12's repairs (relayed):

- R2. S9 said the module cache's path "is the path at which the Go
  command reads and writes the folders of the cache", and "Messages"
  called C the path "as the Go command uses it". Both are untrue of a
  relative GOMODCACHE, for which the Go command reads no cache folder
  (that review, measured there, relayed). Both claims are deleted.
- R3. For a relative GOMODCACHE the diagnostic names the absolute
  path. S9 already said so by this candidate's reading of decisions 18
  and 21; it is now the owner's ruling.
- R4. "The folder the Go command ran in" has two spellings where the
  working directory is reached through a link. The relative value is
  joined to the working directory as the Go command spells it, and the
  result is then cleaned.
- R1. S9 gives no number at which a resolution gives up on links. The
  resolver is Go's standard one, `filepath.EvalSymlinks`, and where it
  gives up the existing fallback applies: the cleaned paths are
  compared as written.

What it changes here:

- The hashed text loses one clause of S9, ", which is the path at
  which the Go command reads and writes the folders of the cache", and
  nothing else. No outcome of S9 changes and no test changes.
- "Messages" loses "as the Go command uses it" from C's definition.
- The answers to R4 and R1 are recorded in the paragraph on the order
  of the checks, above, and are not added to S9. That reach is the
  advisor's reading of the decision, given in the handoff (relayed,
  inferred there), and not the owner's words: S9's words already allow
  both answers, and the record settles the two corner cases. It is
  listed in "Still for the owner".

**The owner's decision 23 of 2026-12-17** (relayed from the handoff of
the code round). The owner's words, verbatim:

> I'd choose A and approve this hash, with the approval explicitly
> recording that an empty effective cache path means there's no cache to
> check.

What it settles, by the handoff (relayed):

- "This hash" is the hash of the proposed text as decision 22 left it,
  at the commit the review of round 12b read. The proposed text has not
  changed since, and the code round may not change it.
- "A" was the advisor's option: decision 22's two corner answers stay
  in this record and not in S9, as decision 9 kept the order beside the
  conflict in the record. Those answers are that a relative value is
  joined to the working directory as the Go command spells it and then
  cleaned, and that links are resolved by Go's standard resolver, with
  the comparison as written where it gives up. It answers the first
  finding of the review of round 12b, on the reach of decision 22.
- An empty value of GOMODCACHE, as the Go command reports it, means
  there is no module cache: no cache stop. It answers that review's
  second finding. Basis, relayed from that review and measured there:
  with HOME, GOPATH and GOMODCACHE unset, `go env GOMODCACHE` prints an
  empty value, and in vendor mode the Go command still lists the
  vendored packages. Measured again by this candidate, in the test
  named next: the empty value, and exit 0 for both runs.

What it changes here: nothing in the hashed text. The code round's
check treats an empty value as no cache before it joins or cleans
anything. Pinned by `vendor-mode-no-value-for-the-module-cache` in
`TestTheCacheStopOnTheCasesCarriedToTheCodeRound`, which first asserts,
with a `go env` of its own, that the value is empty, and then that
`./vendor/dep...` typed in `o` and `../dep...` typed in `o/vendor/x`
exit 0; and by the unit test `TestAnEmptyModuleCacheValueStopsNothing`.
Joined to the working directory as a relative value is, the empty
value would be that directory, and the second run would stop (measured:
with the rule removed both tests fail). The nearest case that still
stops is a relative value that names a folder that exists,
`vendor-mode-a-relative-cache-path`.

**Two sentences of the proposed text reworded for one claim.** S9 said
until round 10 that a run with a qualifying package "would count a
downloaded dependency as first-party without the pattern naming it",
which is untrue of the conservative stop in vendor mode ("Limits,
stated"). The handoff of round 10 asked that the claim be corrected
wherever it stood. Two more places made it. In S23's paragraph for
ADR-0003, "the enrolment that `./vendor/...` makes visible in the
pattern is not visible in a pattern that stop ends" became "such a
pattern can enrol a downloaded dependency without the enrolment being
visible in it, as `./vendor/...` makes it visible". In S21, "The
enrolment is then not visible in the pattern" was reworded once and
then dropped by decision 14.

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

Nothing else in this record is an owner decision. The wordings of B, of B′,
of the internal guard and of the cache stop's message with its fix-it
line are approved (the last by decision 11 of 2026-12-16). The rule's
wording, the proposed specification text and
the definitions this record gives the decisions' terms are this
candidate's proposals. The definition of "reliably" in step 1 was the
handoff's (relayed); the owner's answer Q4 now states its scope and its
check.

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

The naming rule names a filesystem-path pattern that contains `...`, whose
rendering lies outside the analysis root, and that §9.4's vendor rule
(ADR-0012) does not label. A pattern naming one directory keeps §9.4's
rule: the import path the Go command gives its package (D5, D7, D8).

The cache stop has a scope of its own, stated with its rule in S9 of the
proposed text (§9.4) and not here. Stops B and B′ keep their scope.

### Naming

The **start folder** is the directory before the pattern's first element
containing `...`, as the Go command's canonical form of the pattern spells
it, taken with the directory the pattern was typed in.

1. **The start folder's own package** (the owner's decision 1 of
   2026-12-12, naming choice, and answer Q4 of 2026-12-15). This step
   applies only where the pattern's text after the start folder is exactly
   `...`, that is to `folder/...`. Every other `...` pattern, as
   `folder/p...`, `folder/.../sub` or `folder/.../...`, goes to step 2.
   Where the Go command's listing identifies it reliably, that package
   names the pattern: the label is formed from its import
   path as the Go command reports it, as §9.4 forms a `...` label today.
   That is `module:`, the path of the module the Go command places the
   package in, `:`, and the import path below the module's path followed by
   the rest of the pattern; for a standard-library package, `std:`, the
   import path and the rest of the pattern.

   **"Identifies it reliably", defined** (the owner's decisions 1 and 4 of
   2026-12-12, naming choice, and answer Q4). Take the records of the listings DepMag already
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
   - **The candidate.** Where exactly one counting record's folder is the
     start folder, that record is the candidate.
   - **The safeguard** (the owner's answer Q4: "For the consistency
     check, compare ordinary matches from the same module and treat Go's
     standard-library packages as one group. Use that group only for
     checking the label."). The candidate is reliable only where every
     other counting record of the candidate's group has the candidate's
     import path or one below it, by whole path elements. The candidate's
     group is the counting records the Go command places in the same
     module as the candidate; for a standard-library candidate, which the
     Go command places in no module, it is the standard-library counting
     records. The group serves this check and nothing else: it does not
     make the standard library a module, and §4.3.1's rule that a target
     must match at least one package that belongs to a module is
     unchanged. The check reads the counting records only, so a copy built
     for a test and a generated test program cannot make a candidate fail
     it, and it does not look at packages of another module.
   - **Why only `folder/...`** (read in go1.27.1's source by a review,
     relayed; three instances measured by this candidate, below): the Go
     command lets only a trailing `/...` match the start folder's own
     directory. For every other wildcard a package whose folder is the
     start folder can only be one the Go command found below the start
     folder and reports through a link that leads back to it. By Q4 such
     a pattern never takes step 1. For `folder/...` the safeguard looks
     at the other packages the pattern matched in the candidate's module:
     each must have the candidate's import path or one below it. NEST3
     has such a package beside the candidate and is rejected; in
     NEST3-below every one lies below the candidate, which is accepted.
   - The listing identifies the start folder's own package where there is
     a candidate and the safeguard does not reject it. It gives **no
     reliable unique answer** where no counting record's folder is the
     start folder, where more than one is, or where the safeguard rejects
     the candidate. None is where the start folder holds no package the
     pattern matched, and where the package there is vendored and its
     module has no reported folder, as a module-cache folder's package in
     vendor mode (measured, below). The pattern then goes to step 2, as a
     pattern step 1 does not apply to does, and from there to step 3 where
     no module folder holds the start folder.

2. **A module's folder (D14).** Where step 1 does not apply, or the
   listing gives no reliable unique answer:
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

The Go command accepts layouts in which one `...` pattern matches packages
of two modules and both modules' reported folders hold the start folder
(built and measured by this candidate,
`TestTheStartFoldersOwnPackageNamesThePattern`). m requires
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

**Existing expectations under decisions 1 and 4 alone (measured).** With a
temporary probe, not committed, each `...` filesystem pattern a test then
typed was listed with the Go command and step 1 applied by the definition
above, without the safeguard and without the cache stop. What the
safeguard and the cache stop change is in "Existing expectations under the
whole rule", below.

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

No listing gave more than one, and no expectation changed with decisions 1
and 4.

### Layouts with no reliable starting package (measured)

These layouts, all accepted by the Go
command with go1.27.1 and none with a file edited by hand, are ones in which the
start folder's own package is absent, doubled or misleading. This
candidate built each (`TestWhereNoStartingPackageIsReliableAFolderOrTheMemberNames`)
and measured the Go command's records and main's result; the labels follow
from the rule. In every one m replaces modules by directories below member
`o`, and the module cache lies outside `o`.

| Layout | What is nested or linked | Pattern | Packages matched, with the directory or folder the Go command reports | Step that names it | Label | Main today |
|---|---|---|---|---|---|---|
| V4C | V4 with `a.example/x` supplied by the module cache; `o/other/y@v1/k` links to x's `real/vendor` in the cache | `../o/other/y@v1/k/...` | `a.example/x/real/vendor` in the cache, which is the start folder once links are resolved; `b.example/y/k/p` at `y@v1/k/p` | 1 | `module:a.example/x:real/vendor/...` | internal invariant |
| V4C, vendor mode | the same after `go work vendor` | the same | both in `w/vendor`; x has no reported folder, y has its replacement's, `o/other/y@v1` | 2: y's folder holds the start folder as written | `module:b.example/y:k/...` | internal invariant |
| NEST3, one link | `ex.example/q` is `o/t/q@1`, whose `k` holds a go.mod; `ex.example/q/k` is `o/n@2`; `o/n@2/c/x` links to `o/t/q@1/k/c` | `../o/t/q@1/k/c/...` | `ex.example/q/k/c`, `…/c/x` and `…/c/y`, reported at `o/n@2/c`, `o/n@2/c/x` and `o/n@2/c/y` | 3: `…/c/x` is the one candidate and the safeguard rejects it, since `…/c` and `…/c/y` are in its module and not below it; `o/n@2` does not hold the start folder | `module:example.com/o:t/q@1/k/c/...` | internal invariant |
| NEST3, two links | the same, and `o/n@2/c/y` links there too | the same | the same three | 3: two candidates | the same | internal invariant |
| NEST3-below | NEST3 with one link and a third replacement, `ex.example/q/k/c` at `o/d`; `…/c/x/z` is a package below x, and `o/t/q@1/k/c/z` links outside | the same | `ex.example/q/k/c` at `o/d`, in module `ex.example/q/k/c`; `…/c/x` at `o/n@2/c/x`, the link back to the start folder, and `…/c/x/z` at `o/n@2/c/x/z`, both in module `ex.example/q/k` | 1: `…/c/x` is the one candidate, and the one other match in its module lies below it | `module:ex.example/q/k:c/x/...` | internal invariant |
| FORK | `ex.example/q` is `o/third/q@1`, whose `k` holds a go.mod; `ex.example/q/k` is `o/other/k@2` | `../o/third/q@1/k/...` | `ex.example/q/k` and `…/k/p`, reported below `o/other/k@2` | 3: no candidate; `o/other/k@2` does not hold the start folder | `module:example.com/o:third/q@1/k/...` | internal invariant |
| NEST2 | `ex.example/q/k` is `o/t`, `ex.example/q/k/c` is `o/t/u`, `ex.example/q` is `o/t/u/q@1`, whose `k` holds a go.mod | `../o/t/u/q@1/k/c/...` | `ex.example/q/k/c/x` at `o/t/u/x`; `ex.example/q/k/c/y` at `o/t/c/y` | 2: no candidate; `o/t/u` holds the start folder three path elements above it and `o/t` four, and the nearer names it | `module:ex.example/q/k/c:q@1/k/c/...` | internal invariant |
| NEST2, vendor mode | the same after `go work vendor`, m importing the two packages | the same | both in `w/vendor`; the replacements' directories reported | 2, by the replacements' directories | the same | internal invariant |
| NEST2T | NEST2 with `ex.example/q/k` replaced through the link `o/t/ul`, which leads to `o/t/u` | the same | `…/c/x` at `o/t/u/x`; `…/c/y` at `o/t/ul/c/y` | 2: `o/t/u` holds the start folder as written and `o/t/ul` once it is resolved, both three elements above it; the tie goes to the module path first in byte order | `module:ex.example/q/k:q@1/k/c/...` | internal invariant |
| STEP1Z | `b.example` is `o/t`, `b.example/x` is `o/t/x@1`, `b.example/y` is `o/t/b@2`, whose `v` holds a go.mod and a link `w` to x's `a/real/vendor` | `../o/t/b@2/v/w/...` | `b.example/x/a/real/vendor`, which is the start folder once links are resolved; `b.example/y/v/w/p`, which the Go command places in module `b.example` | 1: one candidate, and no other match in its module | `module:b.example/x:a/real/vendor/...` | internal invariant |

What these layouts pin:

- **D14's choice among several folders:** the nearest folder (NEST2, in
  both modes) and the byte-order tie (NEST2T). A tie with the standard
  library's folder was produced by no layout: a link from a replacement's
  folder into `GOROOT/src` gave standard-library records only (measured),
  so `std` counted in the tie stays with the code round's unit test.
- **More than one candidate:** NEST3 with two links.
- **The safeguard:** NEST3 with one link, the one layout found that it
  rejects. With tests, a valid candidate still names its pattern: V3 with
  `--tests=include` and `--tests=only`
  (`TestWhichRecordsCountForTheStartFoldersOwnPackage`), and
  `../o/modcache/dep.example/q@v1.0.0/...` in MC, where the Go command
  also lists `dep.example/q [dep.example/q.test]` and `dep.example/q.test`.
- **"Or one below it":** NEST3-below. A safeguard that rejected every
  other match of the candidate's module would give the member's form,
  `module:example.com/o:t/q@1/k/c/...` (inferred). MC's
  `dep.example/q/sub` under `dep.example/q` does not tell the two apart,
  since steps 2 and 3 give the same label there.
- **Step 1 for exact `folder/...` only** (the owner's answer Q4): NEST3,
  with one link and with two. `../o/t/q@1/k/c/x...` matched
  `ex.example/q/k/c/x` alone; `../o/t/q@1/k/c/.../...` matched `…/c/x`
  and `…/c/y`; `../o/t/q@1/k/c/x.../...` matched `…/c/x` alone
  (measured). None matched the start folder's `ex.example/q/k/c`. Step 1
  does not apply, `o/n@2` does not hold the start folder, and the member
  names each: `module:example.com/o:t/q@1/k/c/x...` and the like. With
  step 1 applied to them the first would be
  `module:ex.example/q/k:c/x/x...` (inferred).
- **The standard library as one group:** GRT, a `GOROOT` inside a member
  (`TestTheDotsRouteThroughLinks`). `…/src/errors/...` has the candidate
  `errors`, every other match is a standard-library package below it, and
  the label is `std:errors/...`. No layout gave a standard-library
  candidate with a standard-library match beside it and not below it; a
  rejection in that group stays with the code round's unit test.
- **Step 1 before D14 where byte order would not side with it:** STEP1Z.
  The folders of `b.example` and of `b.example/x` both hold the start
  folder three elements above it, and `b.example` sorts first.
- **A vendored record without a module folder goes to step 2 before the
  member:** V4C in vendor mode.

**One folder alone and the same folder with `/...` can differ**, the limit
the owner's naming choice states. Measured at main for the one-directory
patterns, which keep their rule; the `...` labels follow from the rule:

| Layout | One directory | With `/...` |
|---|---|---|
| V4C, vendor mode | `../o/other/y@v1/k`: `module:a.example/x:real/vendor` | `module:b.example/y:k/...` |
| NEST3 | `../o/t/q@1/k/c`: `module:ex.example/q/k:c` | `module:example.com/o:t/q@1/k/c/...` |
| FORK | `../o/third/q@1/k`: `module:ex.example/q/k:.` | `module:example.com/o:third/q@1/k/...` |
| NEST2 | `../o/t/u/q@1/k/c/x`: `module:ex.example/q/k/c:x` | `module:ex.example/q/k/c:q@1/k/c/x/...` |

**Not tested by a layout, stated:** the standard library's folder in a
D14 tie, and a rejection in the standard-library group, above; and the
guard, below.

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

None of these patterns is `folder/...`, so step 1 does not apply to it
(the owner's answer Q4); each also matches no package in its start folder.
The patterns `folder/...` on the same start folders are named by step 1
since decision 1.

### Existing expectations under the whole rule (measured)

Every expectation was derived again under the whole rule: step 1 for
exact `folder/...` with its safeguard, the cache stop, and the order of
errors below. The method: a model of the rule written as test code, not
committed, was put in front of the CLI's entry point in a copy of the
tree. It lists each run's patterns with the Go command (`go list -pgo=off
-deps`, with `-test` where the run has tests), applies the cache stop, B,
the three naming steps and B′ in the order below, and keeps main's own
result for everything else. All of `cmd/depmag`'s tests were run through
it. The model shares this candidate's reading of the rule, so it checks
the expectations against that reading and not the reading itself; a
reviewer's independent model of the cache stop agreed with every cache
stop asserted at the previous draft (relayed).

- **Main's own label tests** (`TestOutsideTargetsAndTypedPathsFixture`,
  with `outsidetarget_test.go`'s runs and `vendorlabel_test.go`'s cases):
  no expectation changes. They passed through the model, and no collection
  of theirs met the cache stop. Their one module cache inside a fixture
  lies beside the folders their `...` patterns start in (relayed from a
  search agent, which read the fixture).
- **The rest of the suite:** no collection outside this candidate's tests
  met the cache stop. Measured for the previous draft by a probe in
  `internal/collect` over the whole suite, and again by two reviews with
  their own probes over `cmd/depmag`, `internal/collect`,
  `internal/report`, `internal/reach` and `internal/scopecheck` (relayed).
  Since then the stop has been narrowed by the exception of decision 1
  of 2026-12-16 and by decision 8, and decision 12 changed its
  comparison of a start folder with the cache, which can give another
  answer only where a link lies on one of the two paths. Some of those
  collections have one, and in none does the answer change: measured
  for `cmd/depmag` by the check recorded with decisions 12 and 13, and
  for six `internal` packages by the semantic review of round 10, over
  523 pattern collections (relayed). So a collection that did not meet
  it then does not meet it now (inferred). A search agent found
  the same by reading the 164 other test files (relayed): every other test
  keeps its module cache beside the project, and every cached module it
  builds has a go.mod.
- **The safeguard** changes no existing expectation: the model rejected a
  candidate in NEST3 with one link only.
- **The cache stop changed 32 assertions of this candidate's own tests**
  from a label to the stop, in the draft of 2026-12-13, and removed one:
  the rows are in "The tests this candidate adds". Each typed a `...`
  pattern starting in a folder that holds the module cache and expected a
  label: `../o/...` and its spellings in MC, MCA, ATMEM, ONEWSI, MCOL,
  MCWL, MCCW, GWL, MCV, MCAV, NPATH2 and EDITP; `../o/p/...` in NEST;
  `../o/third/z…/...` in NCZ, NCZA and NCZAZZ; `./...` typed in `o` in
  WIM. Patterns above the cache keep a label on MCG, a layout the stop
  does not reach: MC with a go.mod in q's cached copy.
- **The owner's answers of 2026-12-15 change ten assertions**: eight by
  Q3's order, where the cache stop now comes before an unreadable
  `--config` and before B, and two by Q4, NEST3's `x...` with one link
  and with two. The rows are in the same table.

### The stops

Each is exit 2 with nothing on standard output and no result.

| Stop | When | Checked | Wording |
|---|---|---|---|
| B | The Go command places a package that a filesystem-path pattern outside the analysis root matched itself in a module whose path its import path is not within, by whole path elements. Patterns naming one directory (D68) and `...` patterns (D5), the vendor rule's included. | At naming, before the pattern is named | Approved |
| B′ | B's condition for any other package the Go command lists, one only imported included (D25), in `surface`, `impact` and `who`. | Once, after every collection the run takes and graph-dependent validation succeed; immediately before the result is returned | Approved |
| The cache stop | Stated once, in S9 of the proposed text (§9.4), and not repeated here (the owner's decision 5 of 2026-12-16). | Where S13 (§9.1.1) places it: after the target's earlier checks and immediately before configuration discovery, so before B (the owner's answer Q3) | Approved, with its fix-it line (the owner's decision 11 of 2026-12-16) |

"Within, by whole path elements" is: the import path equals the module's
path, or begins with it followed by `/`. A standard-library package and a
package the Go command gives no module are not compared (§4.3.1's
no-module packages keep their handling).

No message attributes what it reports: none says a file was edited by hand
(the first ruling), and none says anything changed while DepMag ran (the
second).

### The cache stop

**The rule is S9 of the proposed text (§9.4), stated there once** (the
owner's decision 5 of 2026-12-16). This section does not restate it, and
where a sentence here and S9 differ, S9 governs. When the check runs is
S13 (§9.1.1), with "Order of errors" below. This section gives where each
part of S9 comes from, why the stop exists, what was measured and what
the stop does not do.

**Where each part of S9 comes from.**

- The patterns it covers, what makes a pattern start above the module
  cache, which matched packages qualify, and that each pattern is judged
  alone, so that a second pattern naming the cache does not prevent the
  stop: the owner's decision of 2026-12-13, quoted above.
- The module cache as the one the Go command uses, the default
  included, and the first typed pattern as the one named: the handoff's
  readings of that decision, quoted with it. Its path as the value
  cleaned by text, a relative value counted from the folder the Go
  command ran in, and the Go command's refusal passed on: decision 18
  of 2026-12-16. That path as the one the message names: decision 21.
  That path as absolute for a relative value, and so the message's:
  decision 22 of 2026-12-17, which also has the relative value joined
  to the working directory as the Go command spells it and then
  cleaned, an order S9 does not spell out.
- A module that another module at a version replaces qualifies, by this
  candidate's reading of "supplied without a directory replacement"
  (inferred), and is named as the module required, with that module's
  selected version, by the owner's decisions 10 and 13 of 2026-12-16.
  `a-module-replaced-by-a-version` tells that module's version from
  its replacement's, which is another. It does not tell the selected
  version from the version a go.mod requires, which are one in its
  layout: that test is owed to the code round.
- The exception in vendor mode: the owner's decision 1 of 2026-12-16, as
  decision 8 amends it.
- That the exception's two comparisons of folders, the start folder
  with the vendor directory the Go command reads and a package's
  reported directory with the start folder, are made as written:
  decision 4 of 2026-12-16, first point.
- The comparison of a start folder with the module cache, of the
  resolved paths where both resolve and otherwise of the paths as
  written: decision 12 of 2026-12-16, which replaces decision 7 and the
  two earlier readings marked superseded above. A module cache
  confirmed absent does not stop the run, and which findings confirm
  it: decisions 15 and 19. The cleaned paths compared as written where
  a path does not resolve for another reason: decisions 12, 15 and 19.
  The one way of resolving links: Go's standard resolver, by decision
  22, with the comparison as written where it gives up. S9 names no
  function and no number of links; the order of the checks given with
  decisions 18 to 21 does.
- The check after each listing, and a listing stopping the run only by
  what it reported: decision 20.
- The sentence that the stop does not establish that the cache supplied
  a qualifying package: the conservative stop in vendor mode, in
  "Limits, stated" below.
- The package the diagnostic names, the first in byte order of import
  path that qualifies and is not exempt: decision 4, fourth point.
- The diagnostic and its fix-it line: the answer Q2 of 2026-12-15,
  decision 2 and decision 4, second point. The message, approved by
  decision 11, is in "Messages".
- Its place among the errors: the answer Q3 of 2026-12-15, and, beside
  two records under one ID, decision 4, third point, which decision 9
  keeps in this record and its test and out of the proposed text.

**What S9 gives in vendor mode, case by case** (the owner's decision 5:
the examples are checked against §9.4). "Vendored alone" is the module
`o` of its own, in vendor mode, requiring `dep.example/q`; the Go command
reports q and q/sub in `o/vendor/dep.example/q` whatever the cache's
place. Every "S9 gives" is **inferred** from the Go command's records,
since no implementation exists. What main does is **measured** by this
candidate's tests for the exit status; the packages the Go command lists
and main's first-party sets in the rows marked ‡ are **relayed** from a
checker's probes of 2026-12-16, those in the rows marked § from the two
reviews of round 8, and the other rows' are measured.

| Layout | Pattern | S9 gives | By which part of S9 | At main |
|---|---|---|---|---|
| vendored alone, the cache at `vendor/mc` | `./vendor/...` | exit 0 | it starts above the cache; its text after the start folder is exactly `...`; the start folder is the vendor directory the Go command reads; q and q/sub are reported below it: both exempt | exit 0, q first-party |
| the same | `./vendor/dep.example/q/...` | exit 0 | it does not start above the cache, which does not lie below its start folder: no package qualifies, and the exception is not needed | exit 0, q first-party |
| vendored alone, the cache at `vendor/dep.example/q/mc` | `./vendor/...` and `./vendor/dep.example/q/...` | exit 0 | both start above the cache; for the second the start folder lies below the vendor directory, q is reported at the start folder itself and q/sub below it: exempt | exit 0, q first-party |
| vendored alone, the cache at `vendor/mc` | `./vendor/m.../sub` | the stop, naming `dep.example/q/sub` | the text after the start folder `vendor` is not exactly `...`: not exempt | exit 0, q first-party; with the cache outside `vendor/` the pattern matches no package |
| vendored alone with a second vendored module `dep.example/z`, the cache at `vendor/dep.example/q/mc` ‡ | `./vendor/dep.example/q/...` | the stop, naming `dep.example/z` of `dep.example/z v1.0.0` | through the cache the pattern also matched z, reported at `vendor/dep.example/z`, which is not the start folder or below it: z is not exempt. q sorts first and is exempt, so z is the first that is not | exit 0, q and z first-party |
| the same ‡ | `./vendor/...` | exit 0 | all three packages are reported below the start folder | exit 0, q and z first-party |
| the same, the cache outside `o` ‡ | `./vendor/dep.example/q/...` | exit 0 | it does not start above the cache; it matched q and q/sub alone | exit 0, q first-party |
| vendored alone, the cache at `vendor/x/mc` ‡ | `./vendor/x/...` | the stop, naming `dep.example/q` | it matched q and q/sub through the cache alone, reported in `vendor/dep.example/q`, not at `vendor/x` or below it | exit 0, q first-party |
| the same ‡ | `./vendor/...`; `./vendor/x/mc/...` | exit 0 | the first: both packages exempt; the second starts at the cache | exit 0, q first-party |
| vendored alone, the cache at `vendor/dep.example`, the folder that holds the vendored q § | `./vendor/...` | exit 0 | it starts above the cache; q and q/sub are reported in `vendor/dep.example/q`, below the start folder: both exempt. That this directory lies inside the cache does not matter (decision 8) | exit 0, q first-party |
| the same § | `./vendor/dep.example/...`; `./vendor/dep.example/q/...` | exit 0 | the first starts at the cache and the second inside it: neither starts above it | exit 0, q first-party |
| vendored alone, the cache at `vendor/dep.example/q/sub/mc` § | `./vendor/dep.example/q/sub/...` | the stop, naming `dep.example/q` | q/sub is reported at the start folder and is exempt; through the cache the pattern also matched q, reported at `vendor/dep.example/q`, above the start folder: not exempt, though of the same module | exit 0, q first-party |
| the same § | `./vendor/dep.example/q/...` | exit 0 | both packages are reported at the start folder or below it | exit 0, q first-party |
| vendored alone, the cache at `vendor/mc`, and a link `o/vlink` to `vendor` ‡ | `./vlink/...` | the stop, naming `dep.example/q` | with links resolved on both, `o/vlink` holds the cache, so it starts above it; as written `o/vlink` is not the vendor directory, and `o/vendor/dep.example/q` is not below `o/vlink`: not exempt (decision 4, first point) | exit 0, q and `example.com/o` first-party |
| the same ‡ | `./vendor/...` | exit 0 | as in the first row | exit 0, q first-party |
| workspace vendor mode; member `o2` lies below the workspace directory `w` and its own folder `o2/vendor` holds the cache ‡ | `./vendor/...` typed in `o2`; `./o2/vendor/...` typed in `w` | the stop, naming `dep.example/q` | the Go command reads `w/vendor`, beside `go.work`; `o2/vendor` is not that directory or below it, and q is reported in `w/vendor` | exit 0, target `./o2/vendor/...`, q first-party |
| workspace vendor mode; `w` is itself a member, the cache at `w/vendor/mc` ‡ | `./vendor/...` typed in `w` | exit 0 | `w/vendor` is the vendor directory beside `go.work`; q and q/sub are reported below it | exit 0, q first-party |
| workspace vendor mode; member `o` outside `w`, the cache at `o/vendor/mc` | `../o/vendor/...`, `../o/vendor/m.../sub` | the stop | `o/vendor` is not the vendor directory the Go command reads, and q is reported in `w/vendor`; the second pattern's text is also not exactly `...` | exit 0, labelled `vendor:...` and `vendor:m.../sub`, q first-party |
| vendored alone, requiring `dep.example/r`, which has no vendored copy, the cache at `vendor/mc` or at `vendor/dep.example` | `./vendor/...` | the Go command's own refusal passes through | the refused record carries no module and no directory and does not qualify; q and q/sub qualify and are exempt | exit 2, "… import lookup disabled by -mod=vendor" |
| T1 above: the cache at `vendor/dep.example` holds a package of q that `vendor/` does not | `./vendor/...` | the same | the same: the refused record does not qualify; q and q/sub qualify and are exempt | exit 2, "… import lookup disabled by -mod=vendor" |
| T2 above: the cache at `vendor/dep.example` holds an older version of q | `./vendor/...` | the same | the Go command lists nothing for the cached folder | exit 2, "… outside main module or its selected dependencies" |
| vendored alone, the cache at `vendor/dep.example` | `./vendor/.../sub`; `./vendor/d.../...` | the stop, naming `dep.example/q/sub` and `dep.example/q` | each starts above the cache, and its text after the start folder is not exactly `...`: not exempt, though the packages are reported inside the cache | exit 0, q first-party |
| the same, and a link `o/vlink` to `vendor` | `./vlink/...` | the stop, naming `dep.example/q` | resolved, `o/vlink` holds the cache; as written it is not the vendor directory | exit 0, q and `example.com/o` first-party |
| vendored alone, the cache at `vendor/mc` | `./vendor/dep...` | the stop, naming `dep.example/q` | it starts above the cache, and its text after the start folder is not exactly `...`. It matched the vendored q and q/sub that it matches with the cache elsewhere: the stop is conservative here ("Limits, stated") | exit 0, q first-party |
| vendored alone, the cache outside `o`, GOMODCACHE spelled through a link `vendor/cache-link` to it | `./vendor/dep...` | exit 0 | resolved, the cache does not lie below `o/vendor`: it does not start above the cache (decision 12) | exit 0, q first-party |

Each row is pinned by a subtest of `dotscache_test.go`. In
`TestAPatternAboveTheModuleCacheThatMatchedADependencyStops`:
`vendor-mode-a-package-outside-the-start-folder`,
`vendor-mode-no-package-at-or-below-the-start-folder`,
`vendor-mode-a-package-of-the-same-module-outside-the-start-folder`,
`vendor-mode-a-link-to-the-vendor-directory`,
`vendor-mode-a-members-own-vendor-folder-inside-the-root`,
`vendor-mode-the-cache-at-a-folder-that-holds-a-vendored-module`,
`vendor-mode-a-narrower-wildcard-beside-the-cache` and
`a-pattern-the-vendor-rule-labels`. In
`TestTheCacheStopDoesNotReachItsNearestCases`:
`vendor-mode-at-or-below-the-vendor-directory`, which also holds the
stop on `./vendor/m.../sub`,
`vendor-mode-the-cache-at-a-folder-that-holds-a-vendored-module`,
`vendor-mode-the-cache-holds-what-the-vendor-directory-does-not`,
`workspace-vendor-mode-the-vendor-directory-beside-go-work`,
`a-package-in-the-cache-with-no-vendored-copy` and
`a-cache-link-that-leads-outside-the-start-folder`.

The three rows of the Go command's refusals do not pin an order: no order of the checks makes
the cache stop apply to their layouts. With the cache at
`vendor/dep.example`, every run measured in which `./vendor/...` reached
a cached folder that `vendor/` does not also hold was refused by the Go
command; the run it accepted matched the vendored packages alone, and
S9 keeps it. The comparison of a start folder with the module cache
where a path does not resolve for another reason than the cache's
absence, in a case where the written paths put the start folder above
the cache, is pinned since round 12 by the two leaves of
`vendor-mode-a-cache-path-that-does-not-resolve-for-another-reason`.

**Why.** The module of a package a pattern matched is first-party (read,
`spec/depmag_spec.md:724-725`: "The default first-party set is the set of
modules that **own the packages matched by the selected target**"). So a
downloaded dependency the pattern
matched leaves the external surface without the user having named it.
In vendor mode the stop also ends runs in which the cache supplied
nothing ("Limits, stated", below).
`./vendor/...` is different: the specification says the vendored modules
"become first-party" there, and that "the enrolment is visible in the
pattern the user wrote" (read, `spec/depmag_spec.md:125-135`). The same
holds for `./modcache/...`, which names the cache, and not for `./...`.

**Measured at main** (go1.27.1; `TestAPatternAboveTheModuleCacheThatMatchedADependencyStops`
and its neighbours). The fixture is MC with member `o` requiring
`dep.example/q v1.0.0`, importing `q` and `q/sub` and holding `app/sub`;
the cache is `o/modcache`, and q's cached copy has no go.mod.

| Where typed | Pattern | What main does |
|---|---|---|
| in `o`, no workspace above it | `./...` | exit 0; `matched_packages` holds `dep.example/q` and `dep.example/q/sub`; `first_party_modules` is `dep.example/q`, `example.com/o`; the module is listed with class `first-party`, decided by `target`, version `v1.0.0` |
| the same | `./.../sub` | exit 0, target `./.../sub`, 0 external packages |
| the same | `.` and `./app/sub`, o's packages named one by one | exit 0, 2 external packages, direct root `dep.example/q` |
| in `o`, vendored alone, cache then filled inside `o` | `./...`, `./.../sub` | exit 0, 0 external packages |
| the same | `./vendor/...` | exit 0, 0 external packages, as §2.1 says |
| the same, the cache outside `o` | `./...` | exit 0; it matches o's two packages alone |
| the workspace directory | `../o/...`, `../o/.../sub`, `../o/modcache...` | internal invariant, "a matched package's import path is shorter than its directory" |
| the workspace directory, workspace vendor mode | `../o/...` | internal invariant, "a matched package's directory is not below the pattern's" |
| the workspace directory | `../o/modcache/...` | exit 0, labelled `module:dep.example/q:...`; the rule names it `module:example.com/o:modcache/...` |
| the workspace directory, workspace vendor mode, the cache at `o/vendor/mc` | `../o/vendor/...`, `../o/vendor/m.../sub` | exit 0, labelled `vendor:...` and `vendor:m.../sub`, with `dep.example/q` first-party: a pattern the vendor rule labels that S9 stops |
| the same | `../o/vendor/mc/...` | exit 0, labelled `vendor:mc/...`; its start folder is the cache, and S9 does not stop it |
| in `o`, vendored alone, the cache at `o/vendor/dep.example/q/mc` | `./vendor/dep.example/q`, one directory | exit 0, matching `dep.example/q`; not a `...` pattern, and S9 does not cover it |
| vendor mode with the cache at or below a vendor directory | | the table "What S9 gives in vendor mode", above |
| in `o`, with packages `cmd/m`, which has a test, and `cmd/m.test` | `./...` with `--tests=include` | exit 2, the conflict alone: "the Go command listed two different packages with the ID "example.com/o/cmd/m.test"" |
| in `o`, the cached module holding a malformed `.depmag.json` | `./...` | exit 2, "module:dep.example/q:.depmag.json: not a valid configuration: …" |
| the same, with a valid one there and a second at o's root | `./...` | exit 2, "more than one ownership configuration applies to this analysis: module:dep.example/q:.depmag.json, module:example.com/o:.depmag.json; …" |

**The two remedies of the fix-it line (measured at main;
`TestTheCacheStopsTwoRemedies`).** In a module of its own, in a vendored
module of its own and in workspace vendor mode:

- the project's packages named one by one (`. ./app/sub`; `./m ../o` in
  the workspace) exit 0 and list `dep.example/q` with class `external`;
- the fixture's cache moved out of the scanned folder, with GOMODCACHE set
  to its new location, then `./...` (`./m ../o/...` in the workspace)
  exits 0 and lists `dep.example/q` with class `external`;
- GOMODCACHE set to another folder while the old cache stays inside the
  scanned folder is no remedy in the two vendor-mode layouts, the ones
  tested for it: the Go command refuses the run, exit 2. (In the module
  of its own it is refused too, by the fixture review of round 6,
  relayed and not pinned.) In
  the vendored module of its own: "pattern ./...: directory
  modcache/dep.example/q@v1.0.0 outside main module or its selected
  dependencies". In workspace vendor mode: "directory
  ../o/modcache/dep.example/q@v1.0.0 is contained in a module that is not
  one of the workspace modules listed in go.work". That is why the line
  says to move the cache and set GOMODCACHE together.

So in vendor mode both conditions are needed for the Go command to match
q through `./...`: the vendored copy and the cache inside the start folder
(measured: with the cache outside, `./...` matches nothing of q).
**Inferred:** under the naming rule without this stop, `../o/...` and
`../o/.../sub` would be named from `o` and succeed with q first-party, so
the stop is what keeps the naming fix from adding a silent wrong report
outside the root.

**Not stopped under S9, each pinned beside a stop** (`TestTheCacheStopDoesNotReachItsNearestCases`
and the layouts of `dotsroute_test.go`):

- a start folder that is the cache or lies inside it: `../o/modcache/...`,
  `../o/modcache/.../sub`, `../o/modcache/d.../...`,
  `../o/modcache/dep.example/q...`, the cached module's own folder with
  `/...`, and `./modcache/...` typed in `o`;
- a start folder that holds the cache as written and is the cache, or
  lies inside it, once links are resolved (decision 12 of 2026-12-16),
  with GOMODCACHE spelled through a link inside the cache that leads
  back to it: `./modcache/...` with the link `o/modcache/self`, and T3
  above (`the-cache-spelled-through-a-link-inside-it`; main exits 0 in
  both with `dep.example/q` first-party, measured). Typed from the
  workspace directory the same two patterns are named,
  `module:example.com/o:modcache/...` by member `o` and
  `module:dep.example/q:...` by the package of the start folder, which
  the Go command reports through the link (inferred from S1; main fails
  both with an internal invariant, measured). `./...` typed in `o` in
  the two layouts stops;
- GOMODCACHE spelled through a link below the start folder that leads
  to a cache outside it: `./vendor/dep...` in vendor mode, which
  decision 12 keeps, and `./...` in module mode, with `dep.example/q`
  external, which matched nothing of the dependency and is a control
  (`a-cache-link-that-leads-outside-the-start-folder`; both results are
  main's, measured);
- a module cache confirmed absent (decisions 15 and 19):
  `./vendor/dep...` with GOMODCACHE naming, below `vendor/`, a missing
  folder or a link to one
  (`vendor-mode-a-module-cache-that-does-not-exist`), or a regular
  file or a path through one
  (`vendor-mode-a-module-cache-path-that-is-no-folder`); the results
  are main's (measured);
- a cache path below `vendor/` through a chain of links that ends
  outside it, resolved link by link
  (`vendor-mode-a-chain-of-links-that-ends-outside-the-start-folder`;
  main's result, measured);
- a control, which no rule ever stopped: the first run of `./...` with
  `--allow-download` into a cache inside `o` that does not exist yet,
  whose one listing matched o's packages alone
  (`a-first-download-into-an-empty-cache`, whose second run stops);
- a pattern naming one directory, into the cache or onto a folder that
  holds it (`./vendor/dep.example/q` with the cache below that folder);
- in vendor mode, the exit-0 rows of "What S9 gives in vendor mode",
  above, each with the part of S9 that keeps it;
- a pattern above the cache that matched none of its packages: `../o/a...`;
  the cache in a folder the Go command's walk skips (a hidden
  `.modcache`); a cached module with its own go.mod, which the walk does
  not enter; a member that ignores its cache with go.mod's `ignore`
  (IGN); a nested member holding the cache, which the walk from the outer
  member does not enter (NEST);
- the cache outside the start folder, and a link inside the start folder
  to a cache outside it, which the walk does not follow (MCLK);
- a package of a directory replacement whose folder holds the cache:
  `../o/third/z@v1/z.../...` matches `dep.example/z/zz` alone and is
  named, while `../o/third/z@v1/...`, which also matched q in the cache
  below, stops;
- the Go command's own refusals, which keep their place: with an unused
  version of q also in the cache it refuses `../o/...` ("not one of the
  workspace modules"; layout STALE,
  `TestTheDotsRouteReportsTheGoCommandsRefusal`).

**Through links (measured).** `go.work` using `../olink`, a link to `o`:
`../olink/...` starts in a folder that holds `o/modcache` only once links
are resolved, and stops (MCWL). GOMODCACHE set through such a link, and
the pattern typed through the real folder, stops the same way (MCOL).
A link inside the cache that leads to a folder above it:
`./x/modcache/up/...` is, once resolved, `./x/...`, the Go command
lists the same packages for both, and both stop
(`a-link-inside-the-cache-that-leads-above-it`). The table with
decisions 12 and 13 above has the directions the tests pin, and the
notes below it the ones they do not.

**Limits, stated.**

- In vendor mode the Go command reports a matched package under
  `vendor/` also where the pattern reached it through the cache, and the
  stop does not establish which way it was reached. It rests on S9's
  conditions and S9's exception and on nothing else; the table "What S9
  gives in vendor mode" has the patterns near `./vendor/...` that still
  stop. `./...` typed in a vendored module whose cache lies in a folder
  beside `vendor/` stops (`vendor-mode-inside-the-analysis-root`). With
  the cache inside `vendor/`, `./...` matched the module's own packages
  alone and nothing of the dependency (relayed from a checker's probe of
  2026-12-16), so S9 does not stop it.
- So the stop is conservative in vendor mode, and that is accepted:
  with the cache at `vendor/mc`, `./vendor/dep...` matched the vendored
  q and q/sub that it matches with the cache outside `o` (measured), the
  cache supplied nothing, and S9 stops it all the same
  (`vendor-mode-a-narrower-wildcard-beside-the-cache`). S9 says that the
  stop does not establish that the cache supplied a package.
- It does not look for a cache the Go command is not using, as an old
  cache directory left in the project.
- Only the layouts above were measured. A module cache whose modules all
  carry a go.mod is not matched by a walk from above it (measured for one
  module), so the stop is reached, in module mode, only through cached
  modules without one.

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

The order is settled by the owner's answer Q3 of 2026-12-15 for the cache
stop ("Check for the cache overlap before configuration discovery. Keep
the earlier Go and target eligibility checks first."); the rest is as
approved before.

1. **The target's earlier checks**, as today and in today's order: stage 1
   (the reserved and unanchored spellings, before any Go command); the Go
   command's own refusals; stage 2; the per-pattern zero-match check; the
   vendor refusal; the check that the matched packages do not all belong
   to no module (read at this record's base:
   `internal/collect/collect.go:218`, `:331-388`, `:399-408`, `:411-421`).
2. **The cache stop**, immediately before configuration discovery:
   patterns in typed order, the first that S9 stops ends the run; its
   position counts every typed pattern. Both inputs are there (read):
   `runner.Env()` has returned the Go environment at `collect.go:226`,
   whose record has the field `GOMODCACHE`
   (`internal/gotool/gotool.go:297`), and the listing's records, with
   their `Match` values and modules, are read at `collect.go:331`, while
   `ownership.Discover` is called at `collect.go:428`.
3. Configuration discovery, as today.
4. **B and naming**, in the first collection: patterns are taken in typed
   order, and the first that stops ends the run; its position counts every
   typed pattern. Within one pattern B comes first, naming the first
   failing package in byte order of import path; then naming: the start
   folder's own package for exact `folder/...`, the folder rule, the
   workspace member, and last the guard.
5. Graph-dependent validation, as today (`spec/depmag_spec.md:2487-2488`,
   read: "Graph-dependent validation of the configuration (§4.6) runs
   after this").
6. **B′**, once, after every collection the run takes has succeeded and
   after graph-dependent validation, immediately before the result is
   returned. It names the first failing package in byte order of import
   path over every record it covers. It therefore runs before `impact` and
   `who` handle their subjects, which they do after collection returns
   (read, `cmd/depmag/main.go:171-198`).

With `--tests=only` the same order holds in each of the two loads, the
cache stop's check following each listing (decision 20 of 2026-12-16;
`a-first-download-with-tests-only` pins a stop met in the second). An
error met in the second, a naming error or the cache stop included, is
reported through the existing diagnostic of that load (read,
`internal/collect/reported.go:159-163`: "--tests=only reports the surface
this target reaches only because tests are enabled, which needs the same
target loaded without its tests, and that load failed: %w"). On a stable
project the cache stop is met in the first load, so it is said once, in
its own words (measured: `surface --tests=only ./...`, pinned). Main's
check that the two loads agree on the build context
(`reported.go:165-170`) stays.

Where the Go command's listing also holds two different records under one
ID (DEFECTS.md D60), the cache stop is one of the target's own findings:
its whole message, the fix-it line included, is reported first and the
conflict after it (the owner's decision 4 of 2026-12-16, third point,
which applies the ruling of 2026-10-29 quoted with it; main does so for
the other findings, read, `collect.go:332-336`: "Its records still
establish the target's own findings, every one of which is reported
first, in the order below, and the conflict after it"). One layout of
this candidate reaches both
(`TestTheCacheStopsPlaceAmongTheErrors/with-two-records-under-one-id`):
member `o` holds `cmd/m`, which has a test, and `cmd/m.test`, and
`./...` with `--tests=include` meets the cache stop in a listing that
holds two records under the ID `example.com/o/cmd/m.test`. The test
asserts that standard error begins with the cache stop's whole message
and holds the conflict after it, so a fix-it line placed after the
conflict fails it; at main the conflict is reported alone (measured).
The specification does not describe the conflict (read: a search of
`spec/depmag_spec.md` for its wording found nothing), so this order is in
this record and its test and not in the proposed text.

What the order means, each pinned by `TestTheCacheStopsPlaceAmongTheErrors`
or by the tests of B and B′, with the run that shows the other error
alone beside it:

- a reserved name (`all`), an unanchored wildcard (`...`), a pattern that
  matches no package, a folder that does not exist (`../nowhere`,
  DepMag's zero-match too) and a folder outside every member that the Go
  command refuses (`../elsewhere/...`, "directory prefix ../elsewhere does
  not contain modules listed in go.work"), each typed after a pattern that
  meets the cache stop, give the earlier check's error; so does the Go command's refusal of an unused cached version
  (STALE);
- the vendor refusal comes first: with a third member's root inside
  member `o`'s vendor directory, which also holds the cache,
  `../o/vendor/...` is refused for the layout; without that member the
  same pattern is the cache stop's;
- **an unreadable `--config` and a pattern S9 stops give the cache
  stop**, with that pattern typed alone and typed second;
- **a `.depmag.json` in the cached module `./...` matched, malformed or in
  conflict with a second one at the member's root, gives the cache stop**;
  beside it `./modcache/...`, which names the cache, still gives the
  configuration's error, and `. ./modcache/...` the conflict;
- **B on pattern 1 and the cache stop on pattern 2 give the cache stop**,
  for a one-directory pattern and for a `...` pattern in first place;
- **B and the cache stop on one pattern give the cache stop.** In the
  layout EDIT `../o/...` matched `dep.example/q/sub`, which the Go command
  places in `dep.example/r`, and starts above the cache: the run names
  `dep.example`, the first package of a versioned dependency in byte
  order, and not the package B would name;
- the cache stop comes before a finding of graph-dependent validation and
  before B′;
- a naming error and a B′ condition give the naming error; a validation
  finding and a B′ condition give the finding; a B′ condition and a
  subject `impact` or `who` rejects give B′.

The no-module error and the cache stop cannot meet (inferred): a target
whose matched packages all belong to no module matched no package of a
versioned module. `surface errors` typed in a member whose folder holds
the cache still gives §4.3.1's stop; it is a control, not an order case.

**What this order costs, stated.** B is no longer the first of DepMag's
own stops about a pattern outside the analysis root: where one command
meets both, the user sees the cache stop first and B after the cache is
moved. A user who fixes the cache stop may then meet a configuration
error, B, a validation finding or B′ that was there all along. What it
buys: a file inside a dependency in the module cache, which the user does
not control, is never the reason given for a run that the cache stop
would have ended.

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
- **One folder replacing two modules (TWOP)**, added on 2026-12-19:
  `dep.example/q` and `dep.example/q9` both replaced by the folder
  `o/third/q@v1`, inside a workspace, the pattern `../o/third/q@v1/...`.
  With go1.27.1 the Go command refuses the listing ("used for two
  different module paths"; relayed from `9ffccb2`'s message), and DepMag
  passes the refusal on (the TWOP subtest asserts it; measured passing
  through that branch with go1.27.1 on darwin/arm64 by this patch's
  review, 2026-12-19). **Relayed** from the final report of
  `candidate/d69g` to the owner (2026-12-18), measured there natively
  with go1.26.8 on darwin/arm64: `go list` accepts, with one record,
  `dep.example/q`, in module `dep.example/q`, replaced by
  `../o/third/q@v1`; DepMag reports the label `module:dep.example/q:...`,
  and its matched packages and first-party modules are both
  `[dep.example/q]`; in the run with the pattern typed beside `./m`, the
  other module, `dep.example/q9`, stayed local. **Relayed** there from
  its semantic review, with go1.26.8 on darwin/arm64: outside a
  workspace, go1.26.8 refuses that go.mod; inside one, which of the two
  modules gets the shared folder follows the build list's order, the
  other stays local, and no external code is hidden. As with EDITP,
  DepMag uses the Go command's choice and does not detect it
  (`TestTheDotsRouteReportsTheGoCommandsRefusal`, subtest TWOP, accepts
  the go1.27.1 refusal or the go1.26.8 record, and fails on any other
  outcome, a folder given to `dep.example/q9` included).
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

## The five questions the owner answered on 2026-12-15

The answers are quoted with the rulings. What each settles here:

- **Q1, the guard's message: approved as drafted.** Its pin stays owed to
  the code round's unit test, since no accepted layout reaches the guard.
- **Q2, the cache stop's message: one fix-it line**, with both remedies,
  the first as moving the cache and setting GOMODCACHE together. The
  wording in "Messages" is this candidate's, and the owner approved it
  (decision 11 of 2026-12-16).
  Choices it makes:
  - the fix-it line is a second line after a blank line, in lower case,
    as main prints the one second line it has today (read,
    `cmd/depmag/main.go:176-180`: after the zero-match error, "\nanalysis
    is scoped to the target you name; it does not fall back to the
    repository");
  - the typed pattern is quoted, since a pattern can hold a comma or a
    space and the sentence sets it between commas;
  - it shows the cache's path, cleaned as decision 18 says (decision
    21), which an
    error message may do (read, within `spec/depmag_spec.md:2588`: "An
    error message may show any of these paths, whole or rewritten", the
    module cache among them). In vendor mode the Go command reports the
    matched package under `vendor/`, so the cache's location is the one
    fact that explains the stop;
  - it says "that folder" for the folder the pattern starts in, which the
    first line has just described, and does not print it;
  - it says "module M V" for the module required, also where that
    module is replaced by another module at a version;
  - it says "and DepMag stops" after the cache's location, where B says
    it after "lies outside the analysis root" (decision 4 of 2026-12-16:
    "'DepMag stops' goes back into the message"; the place in the
    sentence is this candidate's);
  - B and B′ keep their approved words, with no fix-it line.
- **Q3, the order:** "Order of errors", above.
- **Q4, step 1 for exact `folder/...` only, with the safeguard and the
  standard library as one group:** "Naming", above.
- **Q5, the refusal grounds named in §2.1:** S12 of the proposed text, and
  "The count of refusals", in the search below.

## Still for the owner

**Note of 2026-12-19.** Nothing: the owner accepted the record in
`3797550`.

Answered by the owner's decision 23 of 2026-12-17, which approves the
hashed proposed text and keeps decision 22's two corner answers in this
record. Nothing of the proposed text is open. What is left for the
owner is the acceptance itself: the specification text and S23's
paragraphs are applied by the owner's acceptance patch, with the date
of acceptance the owner confirms. The two items as they stood before
that decision:

- The hashed proposed text as revised for decisions 8, 12 to 15 and 18
  to 21 of 2026-12-16 and for decision 22 of 2026-12-17. It has one
  change that follows no decision in the owner's words: S10's list of
  the comparisons made through links names the standard library's
  source folder, which S1 already compared so (the handoff of round
  11, on an observation of the semantic review of round 10). Two
  points that followed a reading until round 12 now follow the owner's
  words, by decision 22: the absolute path named for a relative
  GOMODCACHE, and S9's one way of resolving links with what it does at
  the resolver's limit.
- The reach of decision 22 as applied: the order of joining and
  cleaning a relative value, and the resolver's name with its limit of
  255 links, are in this record and not in S9, by the advisor's reading
  given in the handoff. S9's words allow both answers and state
  neither.

The two points the reviews of round 11 raised are answered: which path
the module cache's is, by decision 18, and a GOMODCACHE that names a
regular file, by decision 19.

Settled on 2026-12-16: S9 has an exception in vendor mode, by which
`./vendor/...` keeps working on the conditions S9 states (decision 1;
the earlier drafts stopped it);
the exception's two comparisons of folders are made as written, the
message says that DepMag stops, the whole message comes before the
conflict of two records under one ID, and the package named is the first
that qualifies and is not exempt (decision 4); the rule is written once,
in §9.4 (decision 5); the exception
has three conditions and no longer a fourth (decision 8); the order
beside the conflict stays out of the proposed text (decision 9); a
module replaced by another module at a version is named as the module
required (decision 10), with that module's selected version (decision
13); the cache stop's message is approved (decision 11); and a start
folder is compared with the module cache by the resolved paths where
both resolve (decision 12, which replaces decision 7); S21 loses its
sentence on what is visible in a pattern (decision 14); a module cache
confirmed not to exist does not stop a run, and a path that does not
resolve for another reason keeps the comparison as written (decision
15, which settles the question the reviews of round 10 raised); the
approved message stands, its "starts in" being the folder the scan
starts in once links are followed (decision 16); a review's
findings are sorted by whether they call the rule or its evidence into
question (decision 17); the module cache's path is GOMODCACHE cleaned
by text, before any link is followed (decision 18); a cache is
confirmed absent, with no stop, where its path is a missing folder, a
link to one, a file or a path through a file, and a permission or link
error keeps the comparison as written (decision 19, which amends
decision 15); the check follows each listing (decision 20); and the
message names the cleaned path (decision 21).

Settled on 2026-12-17 (decision 22): S9 and "Messages" make no claim
about where the Go command reads and writes the cache; for a relative
GOMODCACHE the message names the absolute path; a relative value is
joined to the working directory as the Go command spells it and then
cleaned; and links are resolved by Go's standard resolver, with the
comparison as written where it gives up. By decision 23 the hashed
proposed text is approved, those two answers stay in this record, and
an empty value of GOMODCACHE means there is no module cache to check.

## Two recommendations of a checker, and what this record does with each

Neither is an owner decision (relayed from the handoff).

- **Remove round bookkeeping from the permanent record: adopted in
  part.** Removed: which review found which layout, and which draft a
  measurement was added in. Kept: the owner's answers with their dates,
  and what each replaces, since the rule cannot be read without them; the
  owner's answer 2 of 2026-12-11, whose own words are "for this draft
  round"; and "the code round", which names work this record leaves
  open. On acceptance the sections "The search D69 calls for", "The tests
  this candidate adds" and "For the code round" can be cut down to what
  stays true; that is for the round that puts the record forward.
- **Write the Accepted-ADR amendment wording inside the hashed proposal
  now: adopted.** S23. The owner then approves one hashed text, and the
  paragraphs cannot drift from the rule between rounds. Its cost: they
  are redrafted when the rule changes, as they were for the answers of
  2026-12-15.

## Messages

After main's `depmag: ` prefix, on standard error. N is the pattern's
position among the typed patterns; P a package's import path; M a module
path; S the start folder as DepMag spelled it; T the pattern as typed,
between double quotation marks with Go's escapes; C the module cache's
path, which is GOMODCACHE cleaned by text, a
relative value first counted from the folder the Go command ran in, so
that C is absolute, and not the path its links lead to (decisions 18
and 21 of 2026-12-16; the absolute path for a relative value by
decision 22 of 2026-12-17); V a
module version.

| Message | Status | Text |
|---|---|---|
| B | **Approved** (D17 of the earlier records; the owner's answer of 2026-12-11: "Keep B’s previously approved wording") | "target pattern N lies outside the analysis root, and DepMag stops: it matched package P, which the Go command places in module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| B′ | **Approved** (the owner's decision 3 of 2026-12-12) | "DepMag stops: the Go command places package P in module M, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash" |
| The internal guard | **Approved** (the owner's answer Q1 of 2026-12-15: "Keep the guard message") | "internal invariant violated (not a user error): the Go command accepted target pattern N, which lies outside the analysis root, and DepMag cannot name it; its `...` begins in folder S" |
| The cache stop | **Approved** (the owner's decision 11 of 2026-12-16; the fix-it line by the owner's answer Q2 of 2026-12-15; the shorter explanation by decision 2 of 2026-12-16; "DepMag stops" by decision 4 of 2026-12-16) | "target pattern N, T, starts in a folder that holds the Go module cache, C, and DepMag stops: the Go command directly matched package P from module M V, which would count that module as first-party in this analysis", then a blank line, then "move the module cache outside that folder and set GOMODCACHE to its new location, or name the intended packages individually" |

B replaces main's "DepMag cannot label it and stops" (D9.3: one message for
both kinds of pattern). Wherever this record, the proposed text or a test
states the relationship, the Go command "places" a package "in" a module.
The tests pin B's and B′'s whole messages, with nothing on standard output.
They pin the cache stop's message whole too, both lines, through one
function (`drCacheSaid`), so that a change of wording is made in one
place; a test that expects another error tells the cache stop's absence
by a part of that same text (`drCacheMark`). The quoting is pinned by a
pattern spelled through a folder named `x"y`, which the message shows as
`"./../x\"y/../o/..."`. The guard's message is pinned by the code round's unit test,
`TestTheGuardSaysThatDepMagCannotNameAPatternTheGoCommandAccepted`, on
controlled records: no accepted layout reaches it.
§9.4 permits an error message to show a path (read, within
`spec/depmag_spec.md:2588`: "An error message may show any of these paths,
whole or rewritten").

## The defect at main, measured

Measured at this candidate's tip by running the added and changed tests on
main's code (the candidate changes no product code, so its tree runs
main's code): one run of `go test -v` over the 23 top-level tests named in
"The tests this candidate adds", go1.27.1 on macOS. 18 failed and 5
passed. They have 165 leaf cases (a test or subtest with no subtest of its
own): 109 failed and 56 passed. A leaf's result counts the assertions a
parent test makes outside its subtests with the parent, not as leaves.
Failed runs, 319, by what main does; a failed run is one invocation of
the CLI whose exit status, output or message is not what the test
expects:

| What main does | What is due | Failed runs |
|---|---|---|
| Internal invariant, "a matched package's directory is not below the pattern's" | a label, or the packages a pattern matched | 113 |
| The same invariant | stop B | 15 |
| The same invariant | the cache stop | 18 |
| Internal invariant, "a matched package's import path is shorter than its directory" | the cache stop | 46 |
| The same invariant | a label: the two patterns into a cache spelled through a link inside it, typed from the workspace directory | 2 |
| False stop, "DepMag cannot label it and stops", which says that the import path of the directory the pattern starts in is not within a module's path | a label | 9 |
| Wrong label, exit 0, naming a module whose folder does not hold the start folder, as `module:dep.example/q:...` for `../o/modcache/...` | another label | 30 |
| Exit 0 with a result | the cache stop: inside the analysis root, the Go command's default cache included; in vendor mode; in MCA, outside the root in module mode; on a pattern the vendor rule labels; on `./vendor/m.../sub` above the cache; and on the seven vendor-mode runs added for decisions 1 and 4 of 2026-12-16 (`./vendor/dep.example/q/...` with a second vendored module, `./vendor/x/...`, `./vlink/...`, a member's own vendor folder typed two ways, `./vendor/dep.example/q/sub/...`, and `./vendor/m.../sub` typed second); and on the eight runs added in round 10, for decisions 8 and 12 and for the conservative stop in vendor mode (`./x/modcache/up/...` and `./x/...`; `./...` in the two layouts with the cache spelled through a link inside it; `./vendor/.../sub`, `./vendor/d.../...` and `./vlink/...` with the cache at `vendor/dep.example`; `./vendor/dep...` with the cache at `vendor/mc`); on the second run of `./...` after a first download into a cache inside `o` (the layout of decision 15's basis); and on the seven runs added for decisions 18 to 20 (`./...` with GOMODCACHE spelled with `..` after a link, in two layouts, and with a trailing slash; `./vendor/dep...` with a relative GOMODCACHE, with a loop of links and with a folder without permission; the first download with `--tests=only`) | 44 |
| Exit 0 with a result | B on a `...` pattern, or B′ | 16 |
| A configuration's error: an unreadable `--config`, or a malformed or conflicting `.depmag.json` in the matched cached module | the cache stop first | 4 |
| The subject's error of `impact` or `who` | B′ first (2), the cache stop first (1) | 3 |
| B with main's words, "DepMag cannot label it and stops" | B's approved words (D9.3) | 17 |
| The same | the cache stop on a later pattern first | 1 |
| The conflict of two records under one ID, alone | the cache stop's whole message first and the conflict after it | 1 |

Every failure was expected until the code round, whose implementation
makes each of the 23 tests and 165 leaves pass (measured at the
candidate's tip, go1.27.1 on macOS). The 56 leaves that passed at main:

- the Go command's own refusals, 19 leaves: the 17 layouts of
  `TestTheDotsRouteReportsTheGoCommandsRefusal`, one of which, ENV, also
  holds DepMag's own "conflicting module mode" stop, which comes before
  the Go command lists packages, and the two of
  `TestAPatternAboveEveryMemberIsTheGoCommandsRefusal`;
- nineteen controls of the cache stop, where main's result is already
  the one due: the cache or a folder inside it named from inside the
  analysis root, the cache outside the start folder, a hidden cache, a
  cached module with its own go.mod, the two vendor-mode controls, one
  directory that holds the cache, the Go command's refusal of a package
  in the cache with no vendored copy, `./vendor/...` at the vendor
  directory beside `go.work` in a workspace, `./vendor/...` with the
  cache at the folder that holds a vendored module, the Go command's two
  refusals of what that cache holds and `vendor/` does not,
  a link inside the cache to the module root, which the Go command
  refuses, the cache link that leads outside the start folder, in
  module mode and in vendor mode, a module cache that does not
  exist, a cache path that is no folder, a chain of links that ends
  outside the start folder, and a cache path the Go command refuses;
- `a-configuration-error-comes-first`, which passes at main because main
  has no B′;
- two cases of the cache stop's place where the other error is main's
  already: `the-vendor-refusal-comes-first` and
  `a-target-whose-packages-belong-to-no-module`;
- twelve `...` label leaves where main's label from import paths equals
  the rule's (RMOD, TDIR-VEND, REPLNK, VENDV, REP, RWORK, NREPZ, RINCA,
  RINCZ, V1 and V3 of the two-folder layouts, and MCG): they guard
  against a regression and do not tell the rule from main. MCG is among
  them: with a go.mod in q's cached copy the patterns above the cache
  match o's packages alone, and main names them from `o` as the rule
  does. The naming of a pattern that matched packages in the cache is
  told from main by the patterns that start inside the cache, in MC;
- the three tests that pin a boundary or a one-directory pattern rather
  than a change
  (`TestTestProgramsAndExternalTestPackagesAreNotCompared`,
  `TestAPackageWithinItsModuleOutsideTheRootIsLabelled`,
  `TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget`).

All of them keep passing after the code round (measured).

## Proposed specification text

**Note of 2026-12-19.** Applied in `3797550`. The text between the
markers is kept as approved, and its hash is unchanged.

Not applied. The text between the markers is what this record proposes;
its hash is reported with each revision, by:

```text
awk '/^<!-- BEGIN PROPOSED TEXT -->$/{f=1;next} /^<!-- END PROPOSED TEXT -->$/{f=0} f' \
  docs/decisions/ADR-0013-outside-target-naming.md | shasum -a 256
```

Every quoted anchor occurs exactly once in `spec/depmag_spec.md` at
`b533899`, except S18's, which occurs once in each of the two rows it names
(**measured** by a count of each quoted string, S21's with line breaks
read as spaces). S12 gives the first and the last words of the one line it
replaces, and S13 the two lines of the order block it adds after; each of
those four strings occurs once.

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
> no reported folder is not the starting folder's own. A package names the
> pattern only where the pattern's text after its starting folder is
> exactly `...`, where exactly one package is the starting folder's own,
> and where every other package the pattern matched itself, a copy built
> for a test not counting, that the Go command places in that one
> package's module has that one package's import path or one below it by
> whole path elements; for this comparison alone the standard library's
> packages are taken as one group, as if of one module. The module is then
> the one the Go command places that package in, or the label is `std:`,
> and the pattern is written as that package's import path, with the
> module path and the `/` after it removed, followed by the rest of the
> pattern. Every other `...` pattern is named by a folder. Among the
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
> a folder names, from the path below the module's or the member's
> folder, which is the pattern's or, where the starting folder was
> resolved through symbolic links, the resolved folder's; or, for a `...` pattern into a member's vendor directory in
> vendor mode, from the pattern below that directory, read lexically.

**S8. §9.4, within line 2590. Replace** "Each pattern is labelled from the
packages it matched itself," **with:**

> Each pattern is labelled from the packages it matched itself, or, for a
> `...` pattern that no package and no module folder names, from the
> workspace member whose folder holds its starting folder,

**S9. §9.4, within line 2590. Replace** "No pattern is refused for lying
outside the analysis root; the refusal above is for the layout it names."
**with:**

> No pattern is refused merely for lying outside the analysis root. The
> refusal above is for the layout it names, and a run stops, exit 2 with
> no result, in three more cases, here in the order in which they are
> checked. First, the cache stop. Its rule is stated here and in no
> other place, and §9.1.1 says when its check runs. It covers every
> filesystem-path pattern containing `...`, read in its canonical form,
> inside the analysis root or outside it, one the vendor rule labels
> included, in every command and test mode. Such a pattern starts above
> the module cache where its starting folder holds the module cache, at
> least one whole path element below it. The module cache's path is the
> value the Go command uses for GOMODCACHE, cleaned by text: `.` elements, repeated and
> trailing separators and `..` elements are removed, a `..` element
> taking the element before it with it whether or not that element is a
> symbolic link, before any symbolic link is followed and before the
> path is looked up. A relative value counts from the folder the Go
> command ran in, and the module cache's path is then the absolute path
> so reached. Where the Go command refuses the value, its refusal is
> passed on as any refusal of its is. The check is made after each
> listing the run takes, the two listings of `--tests=only` included, at
> the place §9.1.1 gives it, on what that listing reported, in the
> steps (a) to (c). (a) The starting folder and the cleaned path of the module
> cache are each resolved through symbolic links, in one way: element by
> element from the root, each symbolic link replaced by its target, so
> that a chain of links that ends in a folder resolves to that folder
> even where the operating system refuses to open the path for the
> number of its links; a resolution that itself gives up on the number
> of links has not resolved the path. (b) The module cache is confirmed absent
> where that resolution finds that its path does not exist, a symbolic
> link to a missing folder included, or that an element of the path is
> not a directory, or where what the path resolves to is not a
> directory; no pattern then starts above the module cache, and that
> listing does not stop the run. (c) Otherwise the two paths are
> compared by whole path elements: the resolved paths where both
> resolved, and the cleaned paths as written where either could not be
> resolved for any other reason, as where permission is denied, the
> links form a loop or the resolution gives up on their number. So where the paths as written and the resolved
> paths would give different answers, the resolved paths decide. In a
> listing, a
> package qualifies where the pattern starts above the module cache,
> matched the package itself, and the Go command places the package in a
> module that is not a main module, has a version and is not replaced by
> a directory. The stop is for a run that would count a downloaded
> dependency as first-party without the pattern naming it; it does not
> establish that the module cache supplied a qualifying package, and in
> vendor mode it also ends a run whose qualifying packages the vendor
> directory supplied, where they are not exempt. In vendor mode
> a qualifying package is exempt where all three of these hold: the
> pattern's text after its starting folder is exactly `...`; the starting
> folder is the vendor directory the Go command reads in that run, which
> is the one beside `go.work` in a workspace and the one at the main
> module's root otherwise, or lies below it; and the directory the Go
> command reports for the package is the starting folder or lies below
> it. The second and the third of these compare the paths as written
> only, by whole path elements, and not through symbolic links. A
> listing stops the run where a pattern
> has in it a qualifying package that is not exempt. The exception is judged
> for each qualifying package alone, so one qualifying package that is
> not exempt stops the run whatever else the pattern matched. Patterns are taken in typed order,
> and the first that has such a package ends the run. The diagnostic
> names that pattern, by its position among the typed patterns and as
> typed; the first of its qualifying packages that is not exempt, in byte
> order of import path, with its module and version, which are the path
> and the version the Go command reports as the package's module: where
> another module at a version replaces that module, they are the
> replaced module's path and its selected version and not the
> replacement's; and the module cache, by its cleaned path and not by
> the path its symbolic links lead to. It says that DepMag stops, and it ends with a
> line that gives two remedies: to move the module cache out of the
> folder the pattern starts in and set GOMODCACHE to its new location, or to name the intended
> packages individually. So these are not stopped: a pattern whose
> starting folder, by the same comparison, is the module cache or lies
> inside it; a pattern naming
> one directory; a pattern whose qualifying packages are all exempt, as
> `./vendor/...` is where it starts at the vendor directory the Go
> command reads and the packages it matched are reported in that
> directory; a run whose module cache is confirmed absent; and a run in
> which such a
> dependency is only imported. Second, at naming and
> before the pattern is named: the Go command places a package that a
> filesystem-path pattern outside the analysis root matched itself in a
> module whose path the package's import path is not within, by whole
> path elements, that is, it neither equals the module's path nor begins
> with it followed by `/`. The diagnostic names the pattern's position
> among the typed patterns, the package and the module; patterns are
> taken in typed order and the first that stops ends the run, and within
> one pattern the package named is the first in byte order of import
> path. This comes after configuration discovery and before
> graph-dependent validation of the configuration (§9.1.1). Third: the Go
> command places any other package it lists, one only imported included,
> in a module whose path its import path is not within, in any command.
> The diagnostic names the package and the module, the first in byte
> order of import path, and the check is made once, after every
> collection the run takes and every validation of the configuration
> succeed, immediately before a result is returned and so before `impact`
> and `who` resolve their subject. A package listed only as a copy built
> for a test is compared by the import path of the package it copies; a
> generated test program and a package of external tests are not
> compared; neither is a package the Go command gives no module. With
> `--tests=only`, an error met in the collection without tests is
> reported through that load's own diagnostic.
> No diagnostic attributes what it reports. DepMag uses the package and module
> information the Go command supplies and does not compare a vendor
> directory or a module cache with any other source: where the Go command
> places a package in a module whose path its import path is within, DepMag
> uses that module. The project and its paths are assumed not to change
> while DepMag runs.

**S10. §9.4, within line 2590. Replace** "Paths are read as spelled, not
through symbolic links:" **with:**

> Paths are read as spelled, not through symbolic links, except in the
> comparisons for which the text below names symbolic links, which are
> these: of a `...` pattern's starting folder with a package's folder,
> with a module's folder or with the standard library's source folder,
> to name the pattern, and of a `...` pattern's
> starting folder with the module cache, for the cache stop:

**S11. §9.4, within line 2590. Replace** "Its `target` entry is a label,"
**with:**

> Its `target` entry, unless the run stops as below, is a label,

**S12. §2.1, line 118. Replace the whole line, from** "§9.4 adds a third,
applied after resolution and not by the two stages below:" **to** "and each
is recorded by a label, however far its rendering climbs." **with:**

> DepMag itself refuses a target on the grounds listed here, each exit 2
> with no result. The grounds are: a reserved name, and an
> unanchored pattern, by the two stages below; a pattern that matches no
> package, checked for each pattern (§4.3.1); a target whose matched
> packages all belong to no module, checked for the target as a whole
> (§4.3.1); the vendor-layout refusal, by which a `...` pattern into the
> vendor directory of a workspace member outside the analysis root, in
> vendor mode, is refused where a vendor directory it lies in holds, at or
> below it, itself included, another workspace member's root, although it
> is anchored and resolved (§9.4); a filesystem-path pattern outside the
> analysis root that matched a package the Go command places in a module
> whose path the package's import path is not within (§9.4); and the
> cache stop, for a filesystem-path pattern containing `...`, on the
> conditions that §9.4 states and this list does not repeat. The list
> covers what is refused for the target the user typed: how it is
> spelled, what it matched and where it starts. It does not cover the Go command's own refusals, which are
> reported as the Go command gives them, nor errors of the configuration
> or of the build; and the check of every package the Go command lists
> against its module, imported packages included, belongs to the checks
> on the collected build (§9.4). No filesystem-path pattern that resolves
> outside the analysis root is refused merely for lying there, however far
> its rendering climbs: unless a ground above ends the run, it is recorded
> by a label.

**S13. §9.1.1, the order block at lines 2453-2461. After the line** "->
identify matched packages and their owning module roots" **add:**

> -> the cache stop's check (§9.4), once the target is known to have
>    matched a package that belongs to a module (§4.3.1)

**and after the line** "-> read and hash the selected configuration, once"
**add:**

> -> label each target pattern outside the analysis root, in typed order
>    (§9.4); a pattern that matched a package placed in a module its import
>    path is not within stops the run

**S14. §9.1.1, after the paragraph that begins at line 2487,**
"Graph-dependent validation of the configuration (§4.6) runs after this",
**add a paragraph:**

> After graph-dependent validation succeeds, and after every collection
> the run takes, the packages the run's listings hold, those only
> imported included, are checked against the module the Go command places
> each in, immediately before a result is returned; §9.4 says which
> packages are not compared.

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

> exit 0, unless a stop of §9.4 ends the run (the stops' rows); `vendor:`
> and the pattern below that directory

**S20. §11, new rows:**

> | a `...` pattern outside the analysis root, outside a member's vendor directory | label by starting folder | exit 0 unless a stop of §9.4 ends the run; for a pattern whose text after its starting folder is exactly `...`, where exactly one package it matched itself, a copy built for a test not counting, is the starting folder's own, through a symbolic link or not, in vendor mode by its module's reported folder and its path within the module, and every other such package in that package's module has that package's import path or one below it, the standard library's packages taken as one group, that package's module and import path, or `std:` and its import path; otherwise, and for every other `...` pattern, `module:` and the path below the folder of the matched module that holds the starting folder, the nearest and then the first module path in byte order, or `std:` where that folder is the standard library's source folder, else below the innermost workspace member's that holds it as written; a pattern above every matched module's folder takes the member's form; letter case and versions kept as the pattern spells them, or the resolved folder's path where the starting folder was resolved through symbolic links |
> | a filesystem-path pattern outside the analysis root that matched a package the Go command places in a module its import path is not within | stop | exit 2 with no result, in every command and test mode, for a pattern naming one directory and for a `...` pattern, one the vendor row labels included; before graph-dependent validation; the diagnostic names the pattern's position, the package, the first in byte order of import path, and the module; patterns in typed order |
> | any other listed package the Go command places in a module its import path is not within | stop | exit 2 with no result in every command, after every validation of the configuration and before `impact` and `who` resolve their subject; a package only imported, and one listed only as a copy built for a test, included; the generated test program and external test packages not compared |
> | a filesystem-path pattern containing `...` that the cache stop of §9.4 ends | stop | exit 2 with no result, in every command and test mode; which patterns it ends, its exception in vendor mode and what its diagnostic names are stated in §9.4 alone; its check runs where §9.1.1 places it |

**S21. §2.1, after the paragraph that ends** "so it fails as an unresolved
pattern (§4.3.1) rather than as a rejection." **add a paragraph:**

> A `...` pattern can also match the packages of a downloaded
> dependency, where the Go module cache lies below the folder the pattern
> starts in, as `./...` typed in a module that keeps its cache in a
> folder of its own. The cache stop ends a run, exit 2, where its conditions
> hold, whether or not the cache supplied the packages.
> The conditions, and the stop's one exception, which is in vendor mode,
> are stated in §9.4 alone. `./modcache/...`, which starts at the cache,
> is not ended by that stop and stays a valid target with
> `./vendor/...`'s consequence.

**S22. §11, line 2831, first cell. Replace** "dependency carrying
`.depmag.json` in the module cache" **with:**

> dependency, reachable and not matched, carrying `.depmag.json` in the
> module cache

Line 2885 keeps its cell whole. Its last clause, "nor for a pattern naming
one directory, which keeps §9.4's import-path rule", stays true.

**S23. Amendment paragraphs for the Accepted ADRs.** Each is added to its
record under a heading "Amended by ADR-0013", with this record's date of
acceptance; the lines it amends are in "Changes to Accepted ADRs".

For ADR-0001:

> ADR-0013 amends this record in three places. The acquisition order
> gains, before configuration discovery, the check of the cache stop,
> whose rule is §9.4's and whose place is §9.1.1's; after discovery, the naming of each pattern outside the analysis root, with
> the stop for a matched package the Go command places in a module its
> import path is not within; and, last before a result is returned, the
> check of every other listed package. A path outside the analysis root can also appear
> in a label, as the part of a `...` pattern below the folder that names
> it. And a dependency's `.depmag.json` in the module cache is never a
> candidate while the dependency is only reachable; a cached module a
> target matched is a candidate, as it was, in a run the cache stop does
> not end first.

For ADR-0003:

> ADR-0013 amends this record. A filesystem-path pattern outside the
> analysis root is recorded by its label unless the run stops as §9.4
> says. An anchored `...` pattern, `./...` included, stays a valid target
> by its spelling. After resolution the cache stop can end a run that
> types one, on the conditions stated in §9.4 alone: such a pattern can
> enrol a downloaded dependency without the enrolment being visible in
> it, as `./vendor/...` makes it visible. This record's conclusion on `./vendor/...` stands: the
> cache stop has an exception in vendor mode, stated in §9.4 with its
> conditions. A pattern that starts at the cache, as `./modcache/...`, is
> not ended by that stop and is a valid target with `./vendor/...`'s
> consequence. Rule 1's list of what is refused is §2.1's list as ADR-0013
> rewrites it.

For ADR-0011:

> ADR-0013 amends this record. A `...` pattern outside the analysis root
> is named, where it is its starting folder followed by `/...` alone, by
> the package of that folder where the Go command's listing identifies
> that package reliably; otherwise, and for every other `...` pattern, by
> the nearest module folder that holds that folder, otherwise by the
> workspace member; a pattern naming one directory keeps this record's
> rule. "A
> directory pattern matches within one module" does not hold for a `...`
> pattern: the Go command matches packages of several modules where a
> module cache that holds a module's files without a `go.mod` lies below
> the starting folder. R2's "No refusal of
> DepMag's own for an outside target, but one" becomes: ADR-0012's
> refusal, and the two refusals of a target that ADR-0013 adds to §2.1's
> list, one for the module the Go command places a matched package in and
> the other the cache stop of §9.4; ADR-0013's
> check of every listed package is a check on the collected build and not
> a refusal of a target; no pattern is refused merely for lying outside
> the analysis root. "No
> `std:` label ends in
> `...`" does not hold where `GOROOT` lies inside a workspace member.

For ADR-0012:

> ADR-0013 amends this record. Outside the vendor rule's scope a `...`
> pattern is named by ADR-0013's rule and not from import paths alone, and
> "Outside vendor mode the Go command matches a directory pattern within
> one module" does not hold for it. The vendor refusal keeps its place
> before configuration discovery; the check of ADR-0013's cache stop
> comes after it, where §9.1.1 places it, and ADR-0013's other two stops
> after discovery. A pattern this record labels can still stop a run:
> where it matched a package the Go command places in a module its
> import path is not within, and where the cache stop of §9.4 ends it.

<!-- END PROPOSED TEXT -->

Places D69 lists, or the rule touches, that are left as they are, each read
at `b533899`:

- `spec/depmag_spec.md:56-66` and `:102` (read): "Repository-wide
  analysis is not a special mode; it is the target `./...`" and the row
  "`./cmd/app`, `./...` | the file system under the pattern | accepted".
  Both are about the anchoring test, which `./...` still passes; the cache
  stop is applied after resolution, as the vendor refusal is, and S12 and
  S21 state it in the same section.
- `spec/depmag_spec.md:1037-1043` (read), "Deriving candidates from
  reachable packages would make every dependency's configuration a
  candidate, including modules in the module cache that the user does not
  control": the reason given for matched over reachable, which stands. A
  cached module a pattern matched is a candidate today and stays one
  (`../o/modcache/...` names it); S22 narrows the §11 row that reads as if
  none ever were.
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
- `spec/depmag_spec.md:2882`, "exit 0, not refused for its climb": stays
  true; S18 changes the clause after it.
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

**Note of 2026-12-19.** Applied in `3797550`: each of the four ADRs
carries its paragraph under "Amended by ADR-0013".

Each Accepted ADR would gain a dated amendment paragraph, as ADR-0001 and
ADR-0003 did for ADR-0011, and the lines below would be marked as amended
by this record. The paragraphs are drafted as S23, inside the hashed
block, so that the owner approves their words with the rest; they follow
the rule as drafted and change with it. The lines are those of D69's list
(`docs/implementation/DEFECTS.md`, the D69 entry, checked by the search:
all 25 ADR-0011 items and all 18 ADR-0012 items are still at the lines
given) together with the places the searches add.

| Record | Lines | What changes |
|---|---|---|
| ADR-0001 | 215; 420-429 | "only relatively … outside it only as the relative path written beside the label": add the path below a folder in a `...` label that a folder names. |
| ADR-0001 | 257-268 | The acquisition order gains the cache stop before configuration discovery, the naming step after it and the final check; "No second collection is required" stays. |
| ADR-0003 | 260-261; 896-900; 1417-1430 | "recorded by its label": unless the run stops as §9.4 says. |
| ADR-0003 | 360-366 | An absolute `...` pattern outside the root is governed by §9.4's naming too. |
| ADR-0011 | D69's 25 items; and 293-299, 348-350, 363-369, 470-480, 502-528, 535-568, 576-600, 646-659, 866-868, 960, 978, 1004-1006, 1016-1018 | 478-480, "No `std:` label ends in `...`": false where `GOROOT` lies inside a workspace member, which the Go command accepts (layout GRT, measured: `std:errors/...`). 508-520, "The folder part": for a `...` pattern, the import path of the start folder's own package where the listing identifies it, and otherwise a path below a module's or a member's folder, which is read from directories. 524-529, "The owning module": for a `...` pattern, the module of the start folder's own package, else of the folder that names it, else the member; a pattern can match several modules outside vendor mode. A label can carry a version and the cache's escapes in a path below a folder; links are followed for the comparisons; a run can stop. Re-read against decisions 1 and 4 (relayed, one agent, every range read at `b533899`), these also change: 540-563 and 861-865, "spellings the Go command resolves to one package give one label" and one `target` per analysis: where a folder names a `...` pattern, two spellings can give two labels (D8). 569-570 and the vendor clause of 978, "A package loaded from `vendor/` is labelled by its import path and module path as the Go command reports them": true of a pattern naming one directory; a `...` pattern into a module-cache folder in vendor mode is named by the member, version included, and one into a directory replacement by the start folder's own package through the replacement's folder. 488-494, 648, 650 and 655: a `...` pattern in the cache is accepted in vendor mode, and versions and spellings then give separate labels. 293-299, 502-504 and 576-578 are covered by the clauses above; 348-350, 960, 1004-1006 and 1016-1018 stay true. |
| ADR-0011 | 1188-1291 (fixture runs 8 to 22) | Runs with a `...` pattern (13, 19) are re-derived under the rule; runs naming one directory are unchanged. |
| ADR-0012 | D69's 18 items; and 46-50, 345, 535-551, 598, 622-623, 719-721, 778-780, 946-953 | "Outside vendor mode … within one module" is false; "Patterns outside vendor mode are unchanged" no longer holds for `...` patterns; lines 946-953 expect a label for a pattern that matched a package whose import path is not within its module (`example.com/dep/p` in module `example.com/de`), which B now stops (the package is matched, so the stop is B, at naming). Re-read against decisions 1 and 4 (relayed, the same agent): 345, "Outside D1's scope, S1 leaves §9.4's `module:` rule as it is", is superseded for `...` patterns. 719-721, "it is read from import paths" and "no version is part of a label", are false where a folder names a `...` pattern. 404-405 and 587, "labelled from the packages that pattern matched": step 3's member need not be the module of a matched package. 808 is as ADR-0011:569-570. 622-623 quotes "No pattern is refused for lying outside the analysis root", which stays true; a run can still stop. 535-551's "its own packages, not every package loaded" agrees with decision 4. |
| ADR-0001 | 368-369 | "a dependency carrying `.depmag.json` in the module cache is never a candidate": true of a dependency that is only reachable; a cached module a target matched is a candidate (the cache stop: relayed from the search, read by this candidate at the spec's line 2831). |
| ADR-0003 | 338-340, 348-354, 368-377, 942-950, 956-966, 970-978, 1019-1026 | Rule 1's grounds, the table row "`./cmd/app`, `./...` … accepted", the lists of what stops working and the order with stage 2: each stays true of the spelling and is incomplete as a list of what ends a run; the cache stop is applied after resolution (relayed). |
| ADR-0003 | 570-576 | The conclusion on `./vendor/...` stays, with the cache stop's exception in vendor mode, whose conditions are S9's (decision 1 of 2026-12-16, as decision 8 amends it); its argument against refusing "by destination" is narrowed: the cache stop is for what a pattern can match without naming it, on S9's conditions, which in vendor mode also end runs in which the cache supplied nothing (relayed, and "Limits, stated"). |
| ADR-0011 | 359-369, 525-531, 972, 1022-1026, 1045-1046 | For the cache stop: R2's "but one" and "no command that works today becomes an error"; "A directory pattern matches within one module … outside vendor mode", which the stop's own case contradicts; N3, N11 and the row "no target is refused for lying outside the root" (relayed). 866-868, "No released command becomes an error", is false only if a released version gave such a run a result, which was not established. |
| ADR-0012 | 18-21, 370-372, 638-643, 737, 747, 753, 759, 820, 826, 838 | For the cache stop: the order "before configuration discovery" gains the cache stop after the vendor refusal and before discovery, and the two other stops after discovery; "§9.4 adds a third"; "exit 0 … for a target the vendor-refusal row does not refuse" (relayed). |
| ADR-0012 | 875, 889, 896, 913, 916 (V9, V23, V30, V46, V49) | `...` patterns not vendor-labelled: named by the new rule. V9, V23 and V30 have no package at the start folder and the member olib's folder names them; V46 is the start folder's own package; the labels are unchanged (measured with the probe of "Existing expectations under decisions 1 and 4 alone", and again through the model of "Existing expectations under the whole rule"). |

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
folder, and that a run stops in the three cases §9.4 adds instead of
recording a label. Lines 2105-2110 at `b533899`, in the open entry O9, quote
§9.4's condition on one `target` per analysis and depend on S10 (relayed).
The rest of the file was not read.

**Note of 2026-12-19.** The annotation applied in `3797550`, after line
2095, is not the one proposed above: it does not summarize the rule, and
only says that ADR-0013 amends the treatment of filesystem targets
outside the analysis root and points to §9.4 for the current naming rules
and when a run stops. It moves the file's later lines down by four, so
this record's line numbers in `PENDING-DECISIONS.md` are those at
`b533899`.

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
  probe of "Existing expectations under decisions 1 and 4 alone").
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

### For the cache stop (searched on 2026-12-13)

Three more read-only agents searched for every place that says no target
or pattern is refused, defines matched packages or first-party modules,
describes `./...` inside the analysis root, lists exit-2 conditions or an
order of errors, or speaks of the module cache. Everything here is
**relayed** except where marked read.

- **The specification** (one agent, lines 1-3532 read). Places that state
  something the stop changes or adds to: 56-66 and 102 (`./...`
  accepted; read), 118, 1037-1043 (read), 1947-1951, 2447-2461 and
  2487-2491 (the order), 2590, 2831 (read), 2881, 2882. S9, S12, S13,
  S20, S21 and S22 cover them; 56-66, 102 and 1037-1043 are left as they
  are, for the reasons in the list that follows the proposed text, "Places
  D69 lists, or the rule touches, that are left as they are". Absences: no complete list of exit-2 conditions; `GOMODCACHE`
  does not occur; no list of the `go env` values DepMag reads.
- **The ADRs and `docs/`** (one agent: ADR-0001, 0003, 0011 and 0012 read
  whole; ADR-0002 and 0004 to 0010, both indexes, `PENDING-DECISIONS.md`,
  the root `README.md` and `docs/implementation/*.md` by `grep` and
  around the hits). The lines are in the amendments table. Outside the
  Accepted ADRs, not amended by an ADR and named for the owner:
  `PENDING-DECISIONS.md:75`, `:2086-2093` and `:2168-2178` at `b533899`;
  `docs/implementation/DEFECTS.md:5417-5423` (D1, "no pattern is refused
  for lying outside the analysis root") and `:3034-3055` (D54, "No record
  names GOCACHE or GOMODCACHE"), both at `b533899`; `FIRST-RELEASE-SCOPE.md:1074`;
  `MILESTONE-0002.md:69-71`; and `MILESTONE-0012.md:196-202`, which says
  §2.1's paragraph was edited "so that its list of fatal grounds is the
  whole list", which S12 now makes it by the owner's answer Q5.
  No searched file measures a `...` pattern over a cache inside the
  analysis root; ADR-0011:210-213 lists that layout as not measured.
- **Tests and code** (one agent: 164 test files by `grep`, each hit's
  test read; nothing run). No existing test would meet the stop: every
  test other than this candidate's keeps its module cache beside the
  folders its `...` patterns start in, and every cached module such a
  test builds has a go.mod. Measured by this candidate with a probe over
  the whole suite: the same. A new §11 row needs a registry entry in
  `internal/docs/matrix_test.go` naming a top-level test, which the code
  round adds with the row. Code comments the stop makes incomplete:
  `internal/collect/collect.go:198`, `:377-380`, `:402-405`;
  `internal/collect/target.go:130-133`, `:481-483`;
  `internal/collect/outsidemodule.go:13-18`.

### The count of refusals (the owner's answer Q5 of 2026-12-15)

Searched by this candidate with `grep` on 2026-12-15, over
`spec/depmag_spec.md`, ADR-0001, ADR-0003, ADR-0011, ADR-0012 and this
record, for every place that counts DepMag's refusals of a target or says
a pattern is not refused for where it lies: the phrases "refused for
where", "refused for lying", "refused for its climb", "adds a third",
"adds no third", "but one", "refusal of DepMag's own", "no target is
refused" and "fatal ground", letter case ignored. Each hit was read
(**read**, at this record's base). ADR-0001 and ADR-0003 have none.

| Place | What it says | Disposition |
|---|---|---|
| `spec/depmag_spec.md:118` | "§9.4 adds a third … no other filesystem-path pattern that resolves outside the analysis root is refused for where it lies, and each is recorded by a label" | S12 replaces the whole line with the named list of seven grounds, what the list covers, and "refused merely for lying there" |
| `spec/depmag_spec.md:2590` | "No pattern is refused for lying outside the analysis root; the refusal above is for the layout it names." | S9: "refused merely for lying outside", then the three stops |
| `spec/depmag_spec.md:2882` | "exit 0, not refused for its climb" | stays; S18 changes the clause after it |
| ADR-0011:303-309 | "No pattern is refused for lying outside the analysis root, D33's cross-top-level case included" | amended by S23's paragraph: no pattern is refused merely for lying outside it |
| ADR-0011:359-369 | "R2. No refusal of DepMag's own for an outside target, but one." | amended by S23's paragraph, which counts ADR-0012's refusal and the two refusals of a target this record adds to §2.1's list, and says B′ is a check on the collected build |
| ADR-0011:970-972, 978 (N3, N4, proposed text since replaced by ADR-0012) | "§9.4 adds no third"; "No pattern is refused for lying outside the analysis root." | history of a superseded text; the amendment paragraph covers the record |
| ADR-0011:1045-1046 | the row "no target is refused for lying outside the root" | amended by S23's paragraph |
| ADR-0012:620-623 | "Refusing it contradicts 'No pattern is refused for lying outside the …'" | a ground for D4's narrow refusal; stays as an argument, and S23's paragraph says what else can end such a run |
| ADR-0012:716-721, 735-737 (S1, S4) | "§9.4 adds a third, applied after resolution …" | amended by S23's paragraph: §2.1 now names the grounds |
| ADR-0012:759 | "exit 0, not refused for its climb, for a target the vendor-refusal row does not refuse" | amended: S18's clause |
| ADR-0012:818-826 | R2 as ADR-0012 rewrote it, "but one" | amended with ADR-0011's R2 |
| ADR-0012:1054 | a citation of `rebase_test.go:230`, "No target is refused …" | a test's name in a list of tests; the code round renames or keeps it with the comment it corrects |
| this record | "stays three", in the list of places left as they are; S12's former clause; S23's "not for where a pattern lies"; the annotation proposal's "the two cases §9.4 adds" | removed or corrected in this draft. S9 says a run stops "in three more cases"; S12 and S23's paragraph for ADR-0011 count two of them, B and the cache stop, as refusals of a target, and the third, B′, as a check on the collected build |

Not searched for this count: ADR-0002 and ADR-0004 to ADR-0010,
`PENDING-DECISIONS.md`, `docs/implementation/`, and the code's comments,
beyond the places the cache stop's search above already names
(`PENDING-DECISIONS.md:75`, `DEFECTS.md:5417-5423` at `b533899`,
`FIRST-RELEASE-SCOPE.md:1074`, `internal/collect/collect.go:198` and
`internal/collect/target.go:130-133`). A place that counts the refusals in
other words than the phrases searched can have been missed.

### Not searched

- For the cache stop: `docs/implementation/DEFECTS.md` beyond the lines
  its `grep` hits led to (677 broad hits, read around the narrower ones);
  `GOVERNANCE.md`, `AGENTS.md` and `ai-governance/`; the corpus records'
  data files; non-test Go code beyond the functions and comments named;
  ADR-0002 and ADR-0004 to ADR-0010 beyond their `grep` hits.

- `PENDING-DECISIONS.md` outside lines 2060-2110 at `b533899`.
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

All in `cmd/depmag`. Layouts are the earlier candidates' and the
reviews', built offline from a file-system proxy under each test's own
directory, each built once where cases share it (D18). No test changes a
layout while DepMag runs.

| What is pinned | Test | Nearest case that differs |
|---|---|---|
| Naming on stable projects: the folder rule and the member; links; letter case | `dotsroute_test.go`: `TestTheDotsRouteOnAModuleCacheInsideAMember`, `…ThroughLinks` (with P3's layout LMEM-LDEEP-LMC), `…InVendorMode`, `…ThroughReplacementsAndNestedMembers`, `…KeepsTheTypedLetterCase` | `TestTheDotsRouteReportsTheGoCommandsRefusal` (17 layouts the Go command refuses, one with DepMag's "conflicting module mode" stop; they pass at main). An outside pattern naming one directory is typed in MCV only; MC and GRT type `./m`, inside the root |
| The start folder's own package names the pattern, in module mode and in vendor mode (decisions 1 and 4); each test asserts the packages its pattern matched | `TestTheStartFoldersOwnPackageNamesThePattern`, V1, V3, V4, V5 and the four in vendor mode | The pattern naming the start folder as one directory, in each, in both modes; a start folder that is no package, as `../o/modcache/...` in the layouts above; MCV's member form |
| Which records count: no test copy, and no package another pattern matched | `TestWhichRecordsCountForTheStartFoldersOwnPackage`, V3 and V4 | `p...` typed alone; the same patterns without tests, above |
| A vendored record is compared by its module's folder, and gives no match without one | `TestTheDotsRouteInVendorMode/MCV-a-vendor-copy-linked-by-hand` | MCV; REPV and RWORKV, where the replacement's folder identifies the package |
| The folder rule reached through each link comparison | `TestTheDotsRouteThroughLinks`: MCLK-ATLNK and MCOL-MCOLD, `…/s...`; LREPX and LREPR, `…/lnk/x...` | The `folder/...` patterns on the same start folders, named by step 1 |
| B on one directory, through a vendor directory, the module cache and a replacement | `TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` (main's, wording changed by D9.3); `TestAPackageAPatternMatchedOutsideItsModuleStops`: `EDIT` and `through-a-replacement` | `TestAPackageWithinItsModuleOutsideTheRootIsLabelled` (main's, unchanged); the replacement as vendored |
| B on `...`, the vendor rule's included; typed order; byte order | the same test: `EDIT`, `EDIT-every-command-and-test-mode`, `EDIT-two-stopping-patterns`, `EDIT-two-packages`, `EDIT-the-first-listed-is-first-in-byte-order`, `EDIT-two-unrelated-packages`, `a-vendor-rule-pattern` | `EDIT-nearest-patterns-that-do-not-stop`, with q's own folder `../o/modcache/dep.example/q@v1.0.0`; `../o/vendor/corp.example/y/...` |
| B′'s whole message in `surface` in each test mode, `impact` and `who`; byte order | `TestAnyListedPackageOutsideItsModuleStopsEveryCommand` | The same commands on the layout as vendored |
| The order of errors: a configuration error before B′ and before B, on one directory and on `...`; a validation finding before B′; B, on one directory and on `...`, before a validation finding; a naming error before B′; B′ before a subject `impact` or `who` rejects | the same test: `a-configuration-error-comes-first`, `a-finding-of-graph-dependent-validation-comes-first`, `before-a-subject-impact-or-who-rejects`; `EDIT-two-packages`, last assertion | The same configuration and the same subject on the layout as vendored |
| B′ over the listing with tests | `TestBPrimeCoversTheListingWithTests` | `--tests=exclude`; the layout as vendored in the three modes |
| Test copies (D53) | `TestAPackageListedOnlyAsATestCopyIsRecognised`; `TestTestProgramsAndExternalTestPackagesAreNotCompared` | The layout as vendored, in the three test modes |
| No reliable starting package: the safeguard and its "or one below it", two candidates, step 1 for exact `folder/...` only, D14's nearest folder and tie, a vendored record without a module folder, and step 1 before D14 | `TestWhereNoStartingPackageIsReliableAFolderOrTheMemberNames`: V4C in both modes, NEST3 with one link and with two, NEST3-below, FORK, NEST2 in both modes, NEST2T, STEP1Z | The pattern naming the start folder as one directory in V4C, NEST3, FORK and STEP1Z, and one naming a folder below it in NEST2; in NEST3, `x...`, `.../...` and `x.../...` beside `/...`; `p...` in V4C and STEP1Z; FORK's `../o/other/k@2/...`, named by its own package; NEST3 with one link beside NEST3-below |
| Patterns above the cache that keep a label | `TestTheDotsRouteOnAModuleCacheInsideAMember/MCG`: `../o/...`, `../o/.../sub`, `../o/m.../sub`, the absolute path with `/...` and `./../o/./modcache/../...`, typed alone; `../o/...`, the absolute path and `../o/.../sub` typed together; with tests; from `w/m` | MC, where the first five stop |
| The cache stop: inside and outside the analysis root, module mode and vendor mode, every command and test mode, through a link, several patterns and dependencies, byte order and not the shortest path, a module replaced by a version, a pattern the vendor rule labels; in vendor mode, a package outside the start folder beside exempt ones, no package at or below the start folder, a package of the same module outside the start folder, a narrower wildcard beside the cache, three patterns with the cache at a folder that holds a vendored module (decision 8), a link inside the cache that leads above it (decision 12), a replacement at another version (decision 13), the second run after a first download into a cache that did not exist (the layout of decision 15's basis), a cache path the Go command cleans and a relative one (decision 18), a cache path that does not resolve for another reason than absence (decision 19), a first download with `--tests=only` (decision 20), a link to the vendor directory, and a member's own vendor folder in a workspace (decisions 1 and 4 of 2026-12-16) | `dotscache_test.go`: `TestAPatternAboveTheModuleCacheThatMatchedADependencyStops`; and `drCacheStop` in the layouts of `dotsroute_test.go`, in EDIT and in EDITP | `TestTheCacheStopDoesNotReachItsNearestCases`: the cache or a folder inside it, one directory into the cache and one directory that holds it, o's packages one by one, `./vendor/...` beside the cache, and the exit-0 rows of "What S9 gives in vendor mode" (decision 1 of 2026-12-16), which are in `vendor-mode-at-or-below-the-vendor-directory`, in `workspace-vendor-mode-the-vendor-directory-beside-go-work`, in `vendor-mode-the-cache-at-a-folder-that-holds-a-vendored-module` (decision 8) and inside the subtests of the vendor-mode stops other than the member's own vendor folder; GOMODCACHE spelled through a link inside the cache, with the stop on `./...` beside it and the labels from the workspace directory, a link inside the cache to the module root, and a cache link that leads outside the start folder (decision 12); a module cache that does not exist, as a missing folder and as a link to one (decision 15); a cache path that is a file or runs through one, and a chain of links that ends outside the start folder (decision 19); a cache path the Go command refuses (decision 18); a package in the cache with no vendored copy, a cached package or version that `vendor/` does not hold, the Go command's refusals; the cache outside, hidden, or with a go.mod in the cached module, a directory replacement; `../o/vendor/mc/...` beside the vendor-rule stop; IGN, NEST's `../o/...` and MCLK in `dotsroute_test.go`; STALE, the Go command's refusal |
| The cache stop's place (the owner's answer Q3): after a reserved name, an unanchored wildcard, a zero-match, the Go command's refusal and the vendor refusal; before an unreadable `--config`, before a configuration in the matched cached module, before B on an earlier pattern and on the same pattern, before a validation finding and before B′; its whole message first, with the conflict after it, where the listing holds two records under one ID (decision 4 of 2026-12-16) | `TestTheCacheStopsPlaceAmongTheErrors`; `TestAPackageAPatternMatchedOutsideItsModuleStops`: `EDIT`, `EDIT-two-stopping-patterns` | Each other error alone, in the same subtest; `./modcache/...` and `. ./modcache/...`, which still give the configuration's errors; `surface errors`, §4.3.1's stop |
| The two remedies of the fix-it line (the owner's answer Q2), and GOMODCACHE changed alone | `TestTheCacheStopsTwoRemedies`: a module of its own, a vendored module of its own, workspace vendor mode | The cache stop on the same layout before the remedy, in each |
| The guard's boundary: the Go command's refusal | `TestAPatternAboveEveryMemberIsTheGoCommandsRefusal` | `../x/o/...`, named by the package of the member's folder |
| A reported folder that does not exist | `TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget` | |
| EDITP, the stated limit | `TestTheParentModuleAssignmentTheGoCommandReportsIsUsed` | the owner as vendored, `dep.example/q`; `TestAPackageAPatternMatchedOutsideItsModuleStops/EDIT` |

`EDIT-every-command-and-test-mode` at main: its `...` cases fail with the
internal invariant, and only its one-directory `--tests=only` case differs
from B's message by wording alone (measured).

**Left to the code round's unit tests**, each needing controlled records,
which need product code: B′ once over two successful listings that differ;
a naming error met only in the second collection of `--tests=only` (the
cache stop met only there is reached through the CLI and pinned,
`a-first-download-with-tests-only`); the guard's
message, that it claims no change, and B before it on one pattern; `std`
counted in D14's byte-order tie; the safeguard rejecting a
standard-library candidate.
Owed to the code round and reachable by a CLI fixture with the Go
command's own records: a module replaced at a version where the
selected version differs from the one a go.mod requires (decision 13).

The code round added each of these, and the tests this record carried
forward: "For the code round" names every one. Its CLI tests are in
`cmd/depmag/dotscarried_test.go` and its unit tests in
`internal/collect/outsidenaming_test.go`.

The module-mode runs made in member `o` set `GOWORK=off`, so that no
`go.work` in a folder above the test's own directory can change the
analysis root.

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
| MC: `../o/...`, `../o/.../sub`, `../o/m.../sub`, the absolute path of `o` with `/...`, `./../o/./modcache/../...`; `../o/...` with `--tests=include` and `--tests=only`; `../../o/...` typed in `w/m` (8 assertions) | a label from `o` | the cache stop | the owner's decision of 2026-12-13 |
| MC: `../o/...`, the absolute path of `o` with `/...` and `../o/modcache/...` typed together | two labels | removed: its first pattern stops. In its place, new: three spellings of `../o/modcache/...` typed together give the one label `module:example.com/o:modcache/...` (main: `module:dep.example/q:...`) | the same |
| MCA: `../o/...`, `../o/.../sub`; ATMEM: `../o/...`; ONEWSI: `../om/...` | a label from the member | the cache stop | the same |
| MCOL: `../o/...`; MCWL: `../olink/...`; MCCW: `../o/...` under each of two spellings of the cache; GWL: the absolute path of `o` through the link, with `/...` | a label from `o` | the cache stop | the same |
| MCV and MCAV: `../o/...` | a label from the member | the cache stop | the same |
| NEST, in both orders of `go.work`: `../o/p/...`, `../o/p/m.../...` | a label from `p` | the cache stop | the same |
| NCZ and NCZA: the replacement's folder with `/...` and with `/m.../sub`; NCZAZZ: `../o/third/z@v1/...`, `../o/third/z@v1/m.../...` | a label from `o`, or in NCZAZZ from `dep.example/z` | the cache stop | the same |
| NPATH2: `../o/...`; WIM: `./...` typed in `o` | a label from `o` | the cache stop | the same |
| EDITP: `../o/...` | a label from `o` | the cache stop, naming `dep.example` | the same |
| MCG: the five patterns of the MC row typed alone; `../o/...`, the absolute path and `../o/.../sub` typed together; with tests; from `w/m` | (new) | a label from `o` | kept naming coverage |
| `TestTheCacheStopsPlaceAmongTheErrors`: an unreadable `--config` typed with a pattern that meets the cache stop | the configuration's error | the cache stop | the owner's answer Q3 of 2026-12-15 |
| the same test, layout EDIT: `../o/...`, which meets B and the cache stop | B | the cache stop, naming `dep.example` | the same |
| the same test: the cache stop on pattern 1 with B on pattern 2, for a one-directory pattern and for a `...` pattern (2 assertions) | B, pattern 2 | removed with the order they pinned; in their place, B on pattern 1 and the cache stop on pattern 2 give the cache stop | the same |
| `TestAPackageAPatternMatchedOutsideItsModuleStops/EDIT`: `../o/...` alone, and typed second after a pattern into the cache (2 assertions) | B | the cache stop; B's position count is kept on `../o/modcache/dep.example/r@v1.0.0/... ../o/modcache/...` | the same |
| the same test, `EDIT-two-stopping-patterns`: `../o/modcache/...` and `../o/...` in each order (2 assertions) | B, pattern 1 | the cache stop, at `../o/...`'s position; B's two stopping patterns are kept on `../o/modcache/...` and q's folder with `/...` | the same |
| the cache stop's message, in every assertion of it | one line, the pattern bare | the pattern quoted, and the fix-it line after a blank line | the owner's answer Q2 of 2026-12-15 |
| NEST3 with one link and with two: `../o/t/q@1/k/c/x...` (2 assertions) | `module:ex.example/q/k:c/x/x...`, by step 1 | `module:example.com/o:t/q@1/k/c/x...`, by the member | the owner's answer Q4 of 2026-12-15 |

No expectation changed with decisions 1 and 4 of 2026-12-12, and none with
the safeguard (measured, above). The 32 assertions of the rows from MC's
first to EDITP are the ones the cache stop changed from a label to the
stop. The answers of 2026-12-15 change ten assertions, in the rows
from "an unreadable `--config`" on, and the message in every assertion of
the cache stop. Of these ten, none was changed toward what main does. Nine of
the ten failed at main before and fail after; the tenth, the unreadable
`--config`, passed at main before, where main reports the configuration's
error, and fails now, by Q3's words (measured by the fixture review of
round 6 at `7eec8b6`, relayed; the nine measured in the runs of "The
defect at main").

The decisions of 2026-12-16 change these expectations:

| Case | Before | Now | Decision |
|---|---|---|---|
| A vendored module of its own, the cache at `vendor/dep.example/q/mc`: `./vendor/dep.example/q/...` and `./vendor/...` (2 assertions) | the cache stop | exit 0, matching `dep.example/q` and `dep.example/q/sub`, first-party `dep.example/q` | decision 1 |
| The cache stop's message, in every assertion of it | "…, C, and it matched package P of the dependency M V itself: DepMag stops, because its result would count that dependency as the project's own code" | "…, C: the Go command directly matched package P from module M V, which would count that module as first-party in this analysis" | decision 2 |

The two assertions of decision 1 now state what main does, and pass at
main: that is the decision's content, "`./vendor/...` keeps working", and
not an expectation moved to make a test pass. New with the decisions, and
failing at main, four: `./vendor/m.../sub` above a cache at `vendor/mc`
(the cache stop; main exits 0); the quoted pattern through `x"y` (main's
invariant); in the layout with two records under one ID, `./...` with
`--tests=exclude` (the cache stop alone; main exits 0) and with
`--tests=include` (the cache stop with the conflict after it; main
reports the conflict alone).

The decisions 4 to 6 of 2026-12-16 change these expectations:

| Case | Before | Now | Decision |
|---|---|---|---|
| The cache stop's message, in every assertion of it | "…, C: the Go command directly matched package P from module M V, …" | "…, C, and DepMag stops: the Go command directly matched package P from module M V, …" | decision 4, second point |
| Two records under one ID, `./...` with `--tests=include` | the cache stop's first line first, the conflict somewhere after it | the cache stop's whole message, the fix-it line included, first, and the conflict after it | decision 4, third point |

Both failed at main before and fail after (measured). New with these
decisions, and failing at main, five runs, each exit 0 at main where S9
gives the cache stop (measured): `./vendor/dep.example/q/...` with a
second vendored module, naming `dep.example/z`; `./vendor/x/...`;
`./vlink/...`; and a member's own vendor folder in a workspace, typed as
`./vendor/...` in the member and as `./o2/vendor/...` in the workspace
directory. New controls, passing at main (measured): the exit-0 pattern
beside each of the first three, and `./vendor/...` at the vendor
directory beside `go.work` in a workspace.

Added in the repair pass for the reviews of round 8, each by decision 1
of 2026-12-16 as S9 states it, and failing at main with exit 0
(measured), three runs: `./vendor/...` with the cache at
`vendor/dep.example`; `./vendor/dep.example/q/sub/...` with the cache
below q/sub's folder, naming `dep.example/q`; and `./vendor/...
./vendor/m.../sub`, which stops at position 2. Controls added with them,
passing at main (measured): the exit-0 patterns of the two new layouts,
and three other spellings of `./vendor/...`, which S9 reads in its
canonical form. The first of the three runs is changed again by
decision 8, below.

The decisions 7 to 11 of 2026-12-16 change one expectation:

| Case | Before | Now | Decision |
|---|---|---|---|
| `./vendor/...` with the cache at `vendor/dep.example` | the cache stop, naming `dep.example/q` | exit 0, q and q/sub matched, `dep.example/q` first-party | decision 8 |

It failed at main before, with exit 0, and passes now: the result is
main's (measured). Its subtest moved to
`TestTheCacheStopDoesNotReachItsNearestCases` as
`vendor-mode-the-cache-at-a-folder-that-holds-a-vendored-module`, with
its two controls. New with these decisions, all passing at main
(measured): the two layouts measured for decision 7, which decision 12
now governs (`the-cache-spelled-through-a-link-inside-it`); T1 and T2, where the Go
command refuses
(`vendor-mode-the-cache-holds-what-the-vendor-directory-does-not`); and
the layout of `a-package-in-the-cache-with-no-vendored-copy` with the
cache at `vendor/dep.example`, where it refuses too. No expectation
follows from decisions 9, 10 and 11: the tests they concern are
unchanged.

The decisions 12 and 13 of 2026-12-16 change no expectation of an
earlier assertion (the check recorded with them). One assertion's
layout changed: `a-module-replaced-by-a-version` now replaces q by
`dep.example/q2 v1.3.0`, so that the version named, `v1.0.0`, tells the
module required from its replacement (decision 13); it failed at main
before and fails now, with the internal invariant (measured). New with
them, each stop failing at main (measured) and each "S9 gives"
inferred:

| Layout | Run | S9 gives | At main |
|---|---|---|---|
| the cache at `o/x/modcache`, a link `x/modcache/up` to `o/x` | `./x/modcache/up/...`; `./x/...` | the stop, naming `dep.example/q` (decision 12) | exit 0, q first-party |
| the same | `./x/modcache/...` | exit 0 | the same result |
| a link `o/modcache/up` to `o` | `./modcache/up/...` | the Go command's refusal | exit 2, "directory prefix modcache/up does not contain main module or its selected dependencies" |
| the two layouts of `the-cache-spelled-through-a-link-inside-it` | `./...` typed in `o` | the stop, naming `dep.example/q` | exit 0, q and `example.com/o` first-party |
| the same two | the pattern into the cache, typed from the workspace directory | `module:example.com/o:modcache/...`; `module:dep.example/q:...` | the internal invariant, "a matched package's import path is shorter than its directory" |
| the cache at `vendor/dep.example` | `./vendor/.../sub`; `./vendor/d.../...`; `./vlink/...` | the stop | exit 0 |
| the cache at `vendor/mc` | `./vendor/dep...` | the stop | exit 0, q first-party |
| the cache outside `o`, GOMODCACHE through `vendor/cache-link` | `./vendor/dep...` | exit 0 (decision 12) | the same result |
| module mode, the cache outside `o`, GOMODCACHE through `o/cache-link` | `./...` | exit 0, `dep.example/q` external; a control, since no package qualifies under any comparison | the same result |

The decisions 14 to 17 of 2026-12-16 change no expectation of an
earlier assertion. New with decision 15, each "S9 gives" inferred and
main's results measured:

| Layout | Run | S9 gives | At main |
|---|---|---|---|
| vendored alone, GOMODCACHE naming a missing folder `vendor/nocache` | `./vendor/dep...` | exit 0: the cache is confirmed not to exist | exit 0, q first-party; the cache still absent |
| vendored alone, GOMODCACHE a link `vendor/cache-link` to a missing folder | `./vendor/dep...` | exit 0, the same | the same |
| module mode, GOMODCACHE naming `o/newcache`, which does not exist; `--allow-download` | `./...`, first run | exit 0, `dep.example/q` external: the listing created the cache, and the pattern matched o's packages alone | the same result |
| the same, the cache now filled | `./...`, second run | the stop, naming `dep.example/q` | exit 0, q and `example.com/o` first-party |

The first run of the last layout is a control, which exits 0 under
every text this record has had.

The decisions 18 to 21 of 2026-12-16 change no expectation of an
earlier assertion. One layout changed: in
`vendor-mode-a-module-cache-that-does-not-exist` the link's missing
target now lies below `vendor/`, so that neither the link nor its text
puts the cache apart from the start folder (the review of the repairs
of round 11); main's result is the same (measured). The new
expectations are the rows of "Measured before they were applied", with
decisions 18 to 21 above; each "now" there that a test pins is pinned
as that table gives it.

The Go command's default cache is pinned by
`…ThatMatchedADependencyStops/the-go-commands-default-cache`: GOMODCACHE
is empty and GOPATH lies inside the fixture, so the cache the Go command
reports is `o/gp/pkg/mod` and no real cache is read (a layout the
semantic review of round 6 measured). The position among typed patterns
counts an import-path pattern too (`example.com/m ../o/...`, position
2, in `outside-the-analysis-root`).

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
- **Narrowed by decisions 1 and 4 of 2026-12-12, the naming choice and
  the answer Q4 of 2026-12-15:** D14's first four items. Its choice of
  the label applies to every `...` pattern that is not exact
  `folder/...`, and to `folder/...` where the listing gives no reliable
  unique starting package; its stop order stands. R4's order within one
  pattern is B, then naming, and last the guard.
- **Became an assumption:** D20's limit.
- **Dropped by the second ruling:** D9.4, D14's fifth item, D22's tests,
  D24's stops, D27's lookups, D37, D54's order and limit.
- **Added:** the internal guard (second ruling; decision 2 of 2026-12-12);
  the safeguard of step 1 (the naming choice of 2026-12-12; the answer Q4
  of 2026-12-15); the cache stop (the decision of 2026-12-13; the answers
  Q2 and Q3 of 2026-12-15; the decisions 1, 2, 4, 5, 8 and 10 to 15 of
  2026-12-16, decision 12 replacing decision 7, the decisions 18 to
  21, and the decisions 22 and 23 of 2026-12-17); §2.1's named list of refusal grounds (the
  answer Q5 of 2026-12-15).
- **Deferred:** D28 to D30, D32 to D34, D36, D38, D40, D41, D43, D44, D49
  to D52, D56, D60, P2.
- **The owner's separate items, outside this candidate:** D45 to D48 and
  D57 to D59 (write evidence; no record filed yet); D23 (the owner's defect
  about test time).
- **History, not carried:** D9.5, D9.6's ban, D10, D15, D16, D19, D21, P1.

## For the code round

Started on 2026-12-17 and carried out by this candidate, on the owner's
approval of the hashed proposed text (decision 23). The order of errors and
the guard's message were approved before it (the answers Q3 and Q1 of
2026-12-15), and so was the cache stop's message (decision 11 of
2026-12-16). What it did, each read by this candidate in the code at the
candidate's tip:

- **The files.** The non-test Go files changed are the four this record
  named: `internal/collect/collect.go`, `internal/collect/target.go`,
  `internal/collect/outsidemodule.go` (the earlier record's D6) and
  `internal/collect/reported.go` ("Where B′ runs", (c)). No other non-test
  Go file changed.
- **The cache stop** is `cacheStop`, in `outsidemodule.go`. `Collect` calls
  it after the no-module check and before the conflict alone is returned
  and `ownership.Discover` is called, with the conflict after the stop's
  whole message where there is one. Its steps are S9's, in the order of
  the checks given with decisions 18 to 21, with decision 22's two
  answers and decision 23's: an empty value is no cache; a relative value
  is joined to the working directory, as DepMag gives it to the Go
  command, and cleaned; links are resolved by `filepath.EvalSymlinks`.
  With `--tests=only` the collection without tests is a whole collection,
  so the check follows its listing too.
- **No Go command is added.** The module cache and `GOROOT` are read from
  the `go env` record the collection already has, the members' folders
  from the `go list -m -json` a workspace already runs, and outside a
  workspace the main module's folder from the listing's own records.
  `TestTheCgoSettingIsTheGoCommandsSelectionForTheResolvedTarget`, which
  counts the `go env` commands of a collection, passes unchanged
  (measured).
- **B and naming** are in `target.go`: `targetLabel` checks B first, for a
  pattern naming one directory, a `...` pattern and one the vendor rule
  labels; `dotsLabel` then takes the three steps, and where none names
  the pattern the guard reports it.
- **B′** is `outsideListed`, called once at the end of `Collect`. The
  collection without tests that `--tests=only` takes does not run it and
  hands its records back (`runtimeSurface`, in `reported.go`), so the
  check is made once over both listings.
- **The messages** are those of "Messages", each pinned whole.
- **Code comments** that the change made false are corrected in those
  four files: `outsidemodule.go`'s on the stop and on `labelError`;
  `target.go`'s on `renderTarget`, `targetLabel`, the vendor scope and
  the vendor refusal; `collect.go`'s package comment, `ErrVendorMember`'s
  and the order within acquisition; `reported.go`'s on the second load.
  The comment on `basisOf` in `internal/report/surface.go`, which the
  search listed, is about a replacement's directory and stays true
  (read).
- **The unit tests left to it** are in
  `internal/collect/outsidenaming_test.go`, on controlled records: the
  guard's message, that it claims no change, and B before it on one
  pattern (`TestTheGuardSaysThatDepMagCannotNameAPatternTheGoCommandAccepted`);
  `std` counted in D14's byte-order tie
  (`TestStdCountsAsAPathWhereTwoFoldersHoldAStartFolderAtOneDistance`);
  the safeguard rejecting a standard-library candidate
  (`TestTheSafeguardRejectsAStandardLibraryCandidateWithAPackageBesideIt`);
  B′ over the records of two successful listings that differ, with a
  test copy compared by the package it copies
  (`TestEveryListedPackageIsCheckedOnceOverTheRecordsOfBothListings`,
  which gives the check both listings' records itself and runs no
  collection);
  and a naming error met only in the collection without tests
  (`TestAnErrorMetOnlyInTheCollectionWithoutTestsIsReportedThroughThatLoad`,
  which replaces that collection through a variable kept for the test).
- **Added on the reviews of the code round** (2026-12-18), each failing
  under the change its review made to the code and passing without it
  (measured). That the one check of B′ reads the records the collection
  without tests hands back, which the test above does not show:
  `TestTheCheckOfEveryListedPackageReadsTheCollectionWithoutTests`, a
  real collection on a fixture with `--tests=only`, where the collection
  without tests hands back one more record. And the nearest case to the
  cache stop's comparison by whole path elements:
  `vendor-mode-a-cache-folder-whose-name-begins-with-the-start-folders`,
  in `TestTheCacheStopOnTheCasesCarriedToTheCodeRound`, where the cache
  is `o/vendor/dep.example/q-cache`, `./vendor/dep.example/q/s...` is
  not stopped and `./vendor/dep.example/q...` is.
- **`rebase_test.go`'s unit cases** keep their expectations, and their
  records now carry the folder the Go command reports for a module, none
  for a vendored one. One constructed record, whose import path was not
  within its module's path, is now within it, so that the case still
  pins the whole-element comparison of the vendor rule; that such a
  record stops a pattern the vendor rule labels is
  `TestAPatternTheVendorRuleLabelsStopsForAPackageOutsideItsModule`.
- **The §11 rows** exist only with the proposed text, so their
  registration in `internal/docs/matrix_test.go` is in the owner's
  acceptance patch and not in the candidate's commits, whose tests pass
  against the specification as it stands.

**Carried forward to it under decision 17, and done**, in
`cmd/depmag/dotscarried_test.go` unless another file is named. The
subtests are those of `TestTheCacheStopOnTheCasesCarriedToTheCodeRound`,
and each result is measured:

- A module replaced at a version whose selected version differs from the
  one a go.mod requires (decision 13):
  `the-selected-version-and-not-the-one-a-go-mod-requires`. Member m
  requires v1.0.0, member o v1.1.0, and the message names v1.1.0.
- The spelling `<lay>/O/modcache`, where the file system folds case:
  `a-cache-folder-below-a-parent-in-another-letter-case`, the Go
  command's refusal. On a file system that keeps case apart the test
  skips. That side stays owed with the rest of what is unmeasured there:
  this candidate had no such file system and wrote no expectation it
  could not measure.
- A check made after each listing and not before it:
  `the-check-follows-the-listing-and-does-not-precede-it`, the first run
  of `surface --allow-download dep.example/q/... ./...` into an absent
  cache inside `o`, which stops for the second pattern.
- A relative GOMODCACHE with DepMag run from a folder below the module's
  root: `vendor-mode-a-relative-cache-path-counts-from-the-working-directory`.
- The working directory spelled through a link, with a cache path that
  does not resolve for another reason:
  `vendor-mode-a-cache-path-that-does-not-resolve-with-a-linked-working-directory`.
  The earlier wording of this item, "a start folder typed through a
  link", misdescribed it: a pattern typed through a link was measured
  not to serve (the review of round 12's repairs, its R5, relayed).
- A cache path that is a link to a regular file:
  `vendor-mode-a-cache-path-that-is-a-link-to-a-file`.
- A chain of more links than the resolver follows, which the semantic
  review of round 12 found missing and not the fixture review, as this
  list said (R5): `vendor-mode-a-chain-of-links-at-the-resolvers-limit`,
  with 255 links, which resolve, and 256, which do not. It is also the
  second of decision 22's two corner cases.
- Decision 22's first corner case, a relative GOMODCACHE beginning with
  `..` with the working directory reached through a link:
  `vendor-mode-a-relative-cache-path-is-joined-to-the-working-directory-as-spelled`.
- S10's comparison through links with the standard library's source
  folder deciding a label:
  `TestTheStandardLibrarysSourceFolderThroughALinkNamesAPattern`,
  `…/goroot/src/e...` in the layout of GRTR.
- The link directions the notes with decisions 12 and 13 called not
  pinned: `a-link-inside-the-cache-to-the-root-of-a-directory-replacement`,
  which stops; and a start folder inside the cache as written that is
  the cache, or apart from it, once resolved, neither of which stops
  (`a-start-folder-inside-the-cache-as-written-that-is-the-cache-once-resolved`
  and `…-that-is-apart-from-it-once-resolved`).
- The slips of this record that the review of round 12's repairs found.
  R5 is corrected in this list. R6: the sentence under "The cache stop"
  now names the two leaves that pin the comparison. R7: the test file's
  paragraph on the order says that the check follows each listing, and
  the basis of decision 18 carries the measurement that qualifies it.
- The findings N3 to N6 of the review of round 12b (relayed). N3: the
  deleted claim in other words is reworded in the reading of 2026-12-13,
  in "Still for the owner" and in the comment of `drCacheSaid`. N4: the
  test files' lists of decisions, C in "Messages", the helper's comment
  and "The carry-over list" name decision 22, and decision 23 where it
  applies. N5 and N6: the paragraph on the order of the checks says
  whose identification the function's name is, what its limit counts,
  whose spelling the working directory's is, and what decision 22 gives
  in the layout measured for R4.
