# ADR-0017 — The removal condition of a sole owner names every path

**Status:** Accepted
**Accepted:** by the owner on 2026-12-28, as proposed at `bce9fe6`, with the §8.4 sentence of question 2 as proposed there
**Date:** 2026-12-28

Texts and line numbers are read at `c94d562`. *Measured* means run on a build of that commit with go1.27.1.
**Question:** what must be eliminated, when `who`'s result is complete and has exactly one owner?

## Context

§6.4's sole-owned example says "Eliminating client-go's current path to this module makes it unreachable from the
selected target." Ordinary `who` shows one shortest path per owner, and an owner can have many, so a reader takes the
path shown for "the current path". The owner's outside review of v0.3.0 (2026-12-26, its finding B2) reports 144 paths
for `go.opentelemetry.io/otel` on gh's `./cmd/gh` (relayed). ADR-0008 left the adequacy of the wording open (S8).

In `vendorplain`, `cmd/v` imports `corp.example/auth` and `corp.example/auth/jwt`. `who --module ./cmd/v
corp.example/auth` shows the path `[auth]` and prints that sentence. *Measured* on a copy: with that import removed
the module is still reachable, through `[auth/jwt]`. The sentence is false.

## Decision

1. Where the result is complete and has exactly one owner, the condition says that every path from that owner must
   be eliminated. It is the same sentence for one path or many, and gives no number.
2. Nothing else changes. Ordinary `who` shows one shortest path per owner and enumerates no others. The shared,
   qualified and ownerless conditions keep their words. With `--all-paths` and more than one listed path, the
   condition still says "every listed path"; with one, it is the sentence of point 1. No JSON document changes, and
   `requires_all_ownership_paths` keeps its meaning (question 2).

The sentence is exact: in a complete result no path to the subject escapes the direct roots (§4.8), so with one
owner every path is that owner's. All must go, and once they have, the subject is unreachable.

## Specification text

**S1. §6.4, *Sole-owned subject***, the last two lines of the example, old and then new.
```text
  Eliminating client-go's current path to this module makes it unreachable
  from the selected target.
```
```text
  Under the current graph, every path from k8s.io/client-go to this module
  must be eliminated before it becomes unreachable from the selected target.
```
**S2. §6.4, *Removal condition is mandatory***, the paragraph beginning "Precision:", on its one line. Old: "Their
*paths* to the subject must be eliminated, which may happen through an upgrade or a refactor." New: the same, then
"A complete result with exactly one owner says that every path from that owner must be eliminated, whether it has
one or many, and does not say how many; for a package subject it reads "this package"."

**S3. §11, row `reverse sole-owned module`**, second cell's opening. Old: "one owner; with `--all-paths`, exactly
that owner's paths" New: "one owner; on a complete result without `--all-paths`, a removal condition saying that
every path from that owner must be eliminated; with `--all-paths`, exactly that owner's paths" No line is added or
removed, so no citation of the specification moves.

## Accepted ADRs

One line is appended at the end of each, under a heading that names ADR-0017. No existing line is edited, except
that ADR-0008's status line gains `; <date> by ADR-0017 (the section "Amended by ADR-0017")`.
- **ADR-0008**: "Once ADR-0017 is implemented, a complete result with one owner says that every path from that owner
  must be eliminated: S8, S12, AC7, *Consequences* and the later sections' statements on untouched files are
  superseded where ADR-0017 lists them, and 27 of the 36 expected files are as captured." Superseded are:
  - S8, "The default sole-owned example is …" to the end of that bullet, with the ruling it quotes and the question
    it leaves open. S8's rule for one listed path stands, with the new sentence;
  - S12, "Without `--all-paths`, every screen and document is unchanged, byte for byte", and its restatements "The
    default screen and document do not change" and "Default output is unchanged", for this sentence only;
  - *Negative / tradeoffs*, "Without the flag, a sole owner with several paths still reads "current path"" to the
    end of that bullet;
  - AC7, "passes with its expected files untouched", with its annotation "The files will stay untouched"; the old
    sentence where it quotes it for case 01, for `condSole` and for cases 17 and 18; and, for the lines under *Reach*,
    "what a build without `--all-paths` prints, captured by the baseline README's procedure". Its next words, "never
    by the implementation under test", stand: those lines are written from this record;
  - in the exceptions for D19 and D71, "among them those of the sole-owner cases AC7 concerns" and "the sole-owned
    sentence AC7 pins there is as captured"; and "it holds of the other 31", under ADR-0016. E11, P2 and P9
    give the specification's text of their time and stay as history.
- **ADR-0007** (C6, condition D), **ADR-0009** (its notes on the `who` baseline) and **ADR-0010** (*The who-baseline
  captures and their provenance*, "are not edited or regenerated"): "Once ADR-0017 is implemented, the removal
  condition of a complete result with one owner is excepted, and nothing else: its two lines in cases 01, 07, 11, 17
  and 18 of the `who` baseline are edited, and that baseline's README is their provenance. The statements above that
  other expected files are as captured, or that the capture is their provenance, do not hold of these lines."

## Fixtures

Each case asserts the whole condition, on the ordinary screen unless it says otherwise. The two copies are built by
the test; every other graph exists.

| Case | Expected | Wrong implementation it catches |
|---|---|---|
| `vendorplain`, `--module ./cmd/v corp.example/auth`; paths `[auth]`, `[auth/jwt]` | new sentence; one path shown | the old words |
| `diamond`, `--module ./cmd/app corp.example/y`; three paths of `a` from one head | new sentence; one path shown | one that looks at the owner's heads, not its paths |
| `sharedmodule`, `--module ./cmd/app corp.example/a`; one path | the same sentence | one that keeps the old words for one path |
| `sharedmodule`, `./cmd/app corp.example/y/p1`, a package | "to this package" | a fixed "module" |
| a copy of `vendorplain` importing only `auth/jwt` | reachable; owner `corp.example/auth`, path `[auth/jwt]`; the sentence names the owner | one that names the path's head |
| a copy of `vendorplain` importing neither | exit 2, "no module named corp.example/auth is reachable" | none: it shows that eliminating every path is enough |
| *nearest:* `sharedmodule`, `./cmd/app corp.example/y`; owners `a`, `b` | the shared condition, unchanged | one that tests completeness only |
| *nearest:* `whoincompleteBOnly`, `--module ./cmd/app corp.example/y` | one owner, "may not be sufficient" | one that tests the owner count before completeness |
| *nearest:* `F3 who` of `origins_test.go`; one owner, origin `testing` | "necessary but not sufficient" | the same, for an origin that is not `local` |
| `--all-paths`, one listed path: `localdownstream` as in `TestWhoAllPathsCases`; `testmodes`, `--tests=include --module ./... corp.example/x` | byte-equal to the ordinary condition | one that counts routes before merging those that print alike |
| `--all-paths` on the first two rows | "every listed path", the same owner | one that drops ADR-0008's sentence |

`TestNoAllPathsWorkWithoutTheFlag` already shows that ordinary `who` enumerates no path, and must still pass.

## Reach

*Measured* by searching every tracked file for the sentence, line breaks ignored.
- **Protected captures, `cmd/depmag/testdata/whobaseline`.** Two lines in each of five files, and no other:
  `01.text.stdout` 28-29, `07` 26-27, `11` 36-37, `17` 26-27, `18` 28-29. The README forbids editing a file "to
  agree with a newer build" except for "a decision that this baseline no longer describes"; the exceptions above are
  that approval. The new lines come from here and not from a build: S1's sentence with the case's owner, for "this
  module", wrapped at 78 columns as the "every listed path" sentence is. So the first line ends "to this module must"
  in 01, 07 and 18, and "to this module" in 11 and 17. They are edited in place and nothing is regenerated. A dated
  README section gives them, and says that the `original_context_check` hashes of 01, 07 and 11 are not of these files.
  Check: `git diff -U0 <base> -- cmd/depmag/testdata` has one hunk in each of the five files, at those lines, no other
  capture, and `TestWhoDefaultOutputMatchesTheBaseline` passes. No other recorded output holds the sentence.
- **Tests.** `condSole` and one literal in `internal/report/who_test.go`; the `sole` literal in
  `cmd/depmag/allpaths_test.go`; `whoRemovalConditions` in `cmd/depmag/main_test.go`, whose old pattern would
  otherwise match nothing and check nothing; the comment of `whobaseline_test.go`, which lists the edited cases and says
  that 17 and 18 are as the older build printed them; the registration of S3's row in `internal/docs/matrix_test.go`.
- **Code and documents.** `removalCondition` and its comments; the *Sole owner* bullet of `docs/USER-MANUAL.md` and
  its section *Where the examples come from*; a status note in `docs/implementation/COMPLETION-SCOPE.md`, which calls
  the question open. `README.md`, `docs/EXAMPLES.md` and the release notes do not quote the sentence.

## Alternatives rejected

- **Count the paths, or change the words only when there are several.** Either has to look for further paths, and
  the wording is exact without that. A count needs `--all-paths`' enumeration (§12).
- **One sentence with and without `--all-paths`.** It would remove a rule, but the change would reach past the
  ordinary answer, and "listed" is true beside a full list.

**Consequences.** The condition no longer suggests that cutting the path shown is enough. It does not say whether
other paths exist: `--all-paths` does. Scripts that match the old words must change.

## Acceptance criteria

1. The fixtures above pass, and those marked *nearest* also pass before the change.
2. The three recorded sets (`whobaseline`, `heuristiccues`, `unownedpaths`) and `TestWhoAllPathsCases` show no change
   but this sentence, and none in a JSON document. The captures change as *Reach* says.
3. `Accepted` needs the owner's explicit approval, with S1-S3 and the amendments in the same change.

## Questions for the owner

1. Accept the decision and its texts?
2. `requires_all_ownership_paths` is `len(owners) >= 2`. It invites the same misreading: for a sole owner with many
   paths it is `false`, beside a screen that says every path must go. Recommended, as a separate change to §8.4's
   text alone: after "is the same with or without the flag." add "It is true where the subject has two owners or
   more; false does not say that eliminating one path is enough." A new name or value would break version 1's readers.
