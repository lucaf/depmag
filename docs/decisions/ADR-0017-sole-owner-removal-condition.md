# ADR-0017 — The removal condition of a sole owner names every path

**Status:** Proposed
**Date:** 2026-12-28

Texts and line numbers are read at `c94d562`. *Measured* means run by the author on that build with go1.27.1.
**Question:** what must be eliminated, when `who`'s answer is complete and has exactly one owner?

## Context

§6.4's sole-owned example says "Eliminating client-go's current path to this module makes it unreachable from the
selected target." Ordinary `who` shows one shortest path per owner, and an owner can have many. The reader takes the
path shown for "the current path". An outside review found 144 paths for `go.opentelemetry.io/otel` on gh's
`./cmd/gh`, and more than one for 53 of its 89 sole-owned modules (relayed). ADR-0008 left the adequacy of this
wording open (S8, *Consequences*).

**Case.** `vendorplain`: `cmd/v` imports `corp.example/auth` and `corp.example/auth/jwt`. `who --module ./cmd/v
corp.example/auth` shows the path `[auth]` and prints the sentence above. *Measured* on a copy: with that import
removed the module is still reachable, through `[auth/jwt]`. The sentence is false.

## Decision

1. Where the answer is complete and has exactly one owner, the condition says that every path from that owner must
   be eliminated. It is the same sentence for one path or many, and gives no number.
2. Nothing else changes. Ordinary `who` shows one shortest path per owner and enumerates no others. The shared,
   qualified and ownerless conditions keep their words. With `--all-paths` and more than one listed path, the
   condition still says "every listed path"; with one, it is the sentence of point 1. No document changes, and
   `requires_all_ownership_paths` keeps its meaning (question 2).

The sentence is exact: in a complete answer no path to the subject escapes the direct roots (§4.8), so with one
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
"A complete answer with exactly one owner says that every path from that owner must be eliminated, whether it has
one or many, and does not say how many; for a package subject it reads "this package"."

**S3. §11, row `reverse sole-owned module`**, second cell's opening. Old: "one owner; with `--all-paths`, exactly
that owner's paths" New: "one owner; on a complete result without `--all-paths`, a removal condition saying that
every path from that owner must be eliminated; with `--all-paths`, exactly that owner's paths"

No line is added or removed, so no citation of the specification moves.

## Accepted ADRs

One line is added to each, with `; **Amended:** <date> by ADR-0017` on its status line.
- **ADR-0008**: "Amended by ADR-0017: a complete answer with one owner says that every path from that owner must be
  eliminated; S8, S12, AC7 and *Consequences* are superseded where they say otherwise." Superseded are:
  - S8, "The default sole-owned example is …" to the end of that bullet, with the ruling it quotes and the question
    it leaves open. S8's rule for one listed path stands, with the new sentence;
  - S12, "Without `--all-paths`, every screen and document is unchanged, byte for byte", and its restatements "The
    default screen and document do not change" and "Default output is unchanged", for this sentence only;
  - *Negative / tradeoffs*, "Without the flag, a sole owner with several paths still reads "current path"" to the
    end of that bullet;
  - AC7, "passes with its expected files untouched"; the old sentence where it quotes it for case 01, for `condSole`
    and for cases 17 and 18; and "never by the implementation under test", for the lines below;
  - the exception for D71, "the sole-owned sentence AC7 pins there is as captured"; and the counts of untouched
    files in the later sections: "the other 31" becomes 27. E11 and P2 quote the specification of their time and
    stay as history.
- **ADR-0007** (C6, condition D), **ADR-0009** (its notes on the `who` baseline) and **ADR-0010** (*The who-baseline
  captures and their provenance*, "are not edited or regenerated"): "Amended by ADR-0017: a sole owner's removal
  condition is excepted; its two lines in cases 01, 07, 11, 17 and 18 of the `who` baseline are edited, and that
  baseline's README is their provenance."

## Fixtures

All graphs exist. Each case asserts the whole condition, on the ordinary screen unless it says otherwise.

| Case | Expected | Wrong implementation it catches |
|---|---|---|
| `vendorplain` `corp.example/auth`, paths `[auth]`, `[auth/jwt]` | new sentence; one path shown | the old words |
| `diamond` `corp.example/y`, three paths of `a` from one head | new sentence; one path shown | one that looks at the owner's heads, not its paths |
| `sharedmodule` `--module corp.example/a`, one path | the same sentence | one that counts paths and keeps the old words for one |
| `sharedmodule` `corp.example/y/p1`, a package | "to this package" | a fixed "module" |
| *nearest:* `sharedmodule` `corp.example/y`, owners `a`, `b` | the shared condition, unchanged | one that tests completeness only |
| *nearest:* the copy of `whoincomplete` where `cmd/app` imports only `b` and `tools` | one owner, `may not be sufficient`, not the new sentence | one that tests the owner count before completeness |
| *nearest:* ADR-0016's F3, one owner and `testing` as origin | `necessary but not sufficient` | the same, for an origin that is not `local` |
| `--all-paths` on `localdownstream` and on `testmodes` `corp.example/x`, one listed path | byte-equal to the ordinary condition | one that counts routes before merging |
| `--all-paths` on `vendorplain` and `diamond` | "every listed path", the same owner | one that drops ADR-0008's sentence |
| the copy of `vendorplain` above | the module is still reachable, one owner | shows why the old sentence was false |

## Reach

*Measured* by searching the tree for the sentence and for "makes it unreachable".

- **Protected captures, `cmd/depmag/testdata/whobaseline`.** Two lines in each of five files, and no other:
  `01.text.stdout` 28-29, `07` 26-27, `11` 36-37, `17` 26-27, `18` 28-29. The README forbids editing a file "to
  agree with a newer build" except for "a decision that this baseline no longer describes"; the exceptions above are
  that approval. The lines are edited in place, nothing is regenerated, and a dated README section names them.
  Check: `git diff --numstat` gives `2 2` for these five and lists no other capture, and
  `TestWhoDefaultOutputMatchesTheBaseline` passes. No JSON capture, `heuristiccues` or `unownedpaths` file holds the
  sentence.
- **Tests.** `condSole` and one literal in `internal/report/who_test.go`; the `sole` literal in
  `cmd/depmag/allpaths_test.go`; `whoRemovalConditions` in `cmd/depmag/main_test.go`, whose old pattern would
  otherwise match nothing and check nothing; the case list in `whobaseline_test.go`'s comment; the registration of
  S3's row in `internal/docs/matrix_test.go`.
- **Code and documents.** `removalCondition` and its comments; the *Sole owner* bullet of `docs/USER-MANUAL.md` and
  the note there on when its examples were printed. `README.md`, `docs/EXAMPLES.md` and the release notes do not
  quote the sentence.

## Alternatives rejected

- **Count the paths, or change the words only when there are several.** Either has to look for further paths, and
  the wording is exact without that. A count needs `--all-paths`' enumeration (§12).
- **One sentence with and without `--all-paths`.** It would remove a rule, but the change would reach past the
  ordinary answer, and "listed" is true beside a full list.

**Consequences.** The condition no longer suggests that cutting the path shown is enough. It does not say whether
other paths exist: `--all-paths` does. Scripts that match the old words must change.

## Acceptance criteria

1. The fixtures above pass, and those marked *nearest* also pass before the change.
2. No JSON document changes, and no screen but for this sentence. The captures change as *Reach* says.
3. `Accepted` needs the owner's explicit approval, with S1-S3 and the amendments in the same change.

## Questions for the owner

1. Accept the decision and its texts?
2. `requires_all_ownership_paths` is `len(owners) >= 2`. It invites the same misreading: for a sole owner with many
   paths it is `false`, beside a screen that says every path must go. Recommended, as a separate change to §8.4's
   text alone: after "is the same with or without the flag." add "It is true where the subject has two owners or
   more; false does not say that eliminating one path is enough." A new name or value would break readers of version
   1.
