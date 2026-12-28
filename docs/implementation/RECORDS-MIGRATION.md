# Records migration checklist

What `DEFECTS.md`, `PENDING-DECISIONS.md`, `CORPUS-REGISTRATION.md` and
`CORPUS-RESULTS.md` still owe, read at
`cb7d4ca9b63eecfcd250a5a71e95da65748d02cc` (`archive/records-cb7d4ca`). Each
item needs a destination or a decision to drop it. Delete this file when the
migration completes. "(n)" counts live line citations, 55 in all; items without
one were found by reading, and there may be more. "(recheck)": not confirmed to
be still true.

**`DEFECTS.md`, Open**

- Governance: D4 signal test vacuous; D5 network egress unenforced; D10 review
  that never ran; D11 claims without a check; D12 reviewers share the author's
  worktree.
- Product: D15 "packages reachable" label (2); D27 how the screen names a
  withheld `-overlay` or `-modfile` (5, some on its closed half); D28 `./.`
  shown for the root (2); D34 sanitizer rewrites inside a longer path; D46
  overlay guard's stated gaps; D62 repaired, its §9.2 question open (6).
- Records: D38 ADR-0003's and §11's `all` counterfactual, the owner's to
  correct (1); D35 the cost of citing records by line; D21 closed, its one live
  citation on a comment now corrected (1); its limits of the scanner still
  apply.
- Rulings to keep: D50 and D54, not breaches of §9.3.
- D36, the fixture registry's rules: what registers a row, which clauses need
  no test, when `gapBudget` may rise, how a finding on a record is classed, the
  scratch-citation ceiling. Five more citations are unresolved and follow D36's
  status. Also the TMPDIR pin's open acceptance blocker: D56 repaired, the live
  Codex check, a neutral review.
- The header's rules for filing a defect and moving it to *Fixed*.

**`DEFECTS.md`, Fixed**

- D6, *Listed, not repaired*: `who` tests check stderr in four places only (7),
  digits and not number words (2), nothing above the Subject heading (2) and no
  digest line (2); shape checks miss the both-readings screen (2);
  removal-condition strings copied between packages (1); exit 2 for a name with
  one external reading (1); eight stale comments, some reworded since (8). Its
  uncited items, and untested internal error branches (recheck).
- D6, the owner's list of five, opening with the exclusion merge untested under
  `--tests=only`; `Assert` against a projected count of 0, met by the JSON
  document's own field (1).
- D29, *Hygiene*: `locator`'s unreachable branch and unused parameter (6).
- D25 old wording in a test's text (2), and the standing cost of outside
  replacements; D33 the standing cost of two spellings (1); D58 cgo validation
  order, nothing owed (1).
- D2: ADR-0003's Alternative D and §4.3.1 example, for the owner to revisit.
- D43 dropped `GOFLAGS` entries not in the result; D44 equal overlay digests,
  documented; D47 whether a build tag is shown quoted; D22 no fixture failing
  only under the test-aware load; D16 two of its three comments; D53 refusal
  naming `go.work (detected)`, and two routes untested (recheck); D60 untested
  conflict sites (recheck); D56 `launch.sh codex` does not start.

**`PENDING-DECISIONS.md`**

- O2: the continuation questions listed under *O11, 2026-12-24*; no corpus run
  had discovery select a repository's own configuration; its points marked
  *Still open* (recheck). O5; O6; O9 (2), its sentence on CI out of date.
- O14: nothing detects a Go release that reads an empty `CGO_ENABLED` as set.
- *Maintenance*: how an item is resolved. Its paragraph on rebasing has lapsed.

**Corpus records**

- `CORPUS-RESULTS.md`, *Findings*: five questions for the owner. One citation,
  of §14.6's "common", is unresolved with them.
- `CORPUS-REGISTRATION.md`, *Open for the owner*: the go1.27.2 pin, and the
  context-independence wording.

**What reads or points at the four records**

- `internal/scopecheck`, `TestDocumentedInvocation`: O12's command lines in
  `PENDING-DECISIONS.md`.
- `internal/corpusownership`, `records_test.go` and `manifest.json`:
  `CORPUS-REGISTRATION.md`.
- `internal/corpusreport`, the command and its tests: both corpus records; it
  regenerates `CORPUS-RESULTS.md`.
- `internal/docs`: `MATRIX-READINGS.md`'s checked citation of
  `PENDING-DECISIONS.md` ("is not implementable until it has been resolved"),
  and its mentions of D21, D29, D36, D37 and D40; readings in `matrix_test.go`.
- `internal/gotool`, `toolchain_facts_test.go`: failure messages naming D2.
- `GOVERNANCE.md`, *Reviews*: an open finding may be recorded in the register
  or as a defect record.
- Comments by entry ID in Go files, `Makefile`, `scripts/derive-corpus.sh` and
  `ai-governance/scripts/test.sh`; links in `README.md` and `docs/`, Accepted
  ADRs included.
