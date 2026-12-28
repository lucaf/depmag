# Records migration checklist

What `DEFECTS.md`, `PENDING-DECISIONS.md`, `CORPUS-REGISTRATION.md` and
`CORPUS-RESULTS.md` leave open or in force at
`cb7d4ca9b63eecfcd250a5a71e95da65748d02cc` (`archive/records-cb7d4ca`). An item
says what the record says, not that it is still true: check it, then give it a
destination or drop it. Delete this file when the migration completes. "(n)"
counts line citations phase 1 classed as live, 55 in all; other items were
found by reading, and there may be more.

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
  status. Also the TMPDIR pin's open acceptance blocker, until D56 is repaired,
  the live Codex check runs and a neutral review sees it; and whether the
  scratch-directory rule works.
- The header's rules for filing a defect and moving it to *Fixed*.

**`DEFECTS.md`, Fixed**

- D6, *Listed, not repaired*: holes in the no-number guard of `who`'s tests, on
  stderr (7), number words (2), the title (2) and digest lines (2), later tests
  catching at least the stderr, title and digest examples; shape checks miss
  the both-readings screen (2); removal-condition strings copied between
  packages (1); exit 2 for a name with one external reading (1); eight stale
  comments, some reworded since (8); its uncited items. Also untested internal
  error branches.
- D6, the owner's list of five, opening with the exclusion merge untested under
  `--tests=only`; `Assert` against a projected count of 0, met by the JSON
  document's own field (1).
- D29, *Hygiene*: `locator`'s unreachable branch and unused parameter (6); its
  observation on what the locator's digest hashes.
- D25 old wording in a test's text (2), and the standing cost of outside
  replacements; D33 the standing cost of two spellings (1); D58 cgo validation
  order, nothing owed (1).
- For the owner: D2, ADR-0003's Alternative D and §4.3.1 example; D42, the
  ruled edit to §4.3's default order, not applied, on which the basis of the
  "staging-module monorepo" row waits.
- D43 dropped `GOFLAGS` entries not in the result; D47 whether a build tag is
  shown quoted and an unknown `GOFLAGS` name refused; D22 no fixture failing
  only under the test-aware load; D16 two of its three comments, and two
  undefined terms, "vendor context" and "vendored repository"; D53 refusal
  naming `go.work (detected)`, and two routes untested; D60 untested conflict
  sites; D56 `launch.sh codex` does not start.

**`PENDING-DECISIONS.md`**

- O2: the continuation questions listed under *O11, 2026-12-24*; no corpus run
  had discovery select a repository's own configuration; its points marked
  *Still open*, the corpus-analyst role's "before measurement" among them. O5;
  O6; O9 (2), its sentence on CI out of date.
- O14: nothing detects a Go release that reads an empty `CGO_ENABLED` as set.
- The header on what is normative, and *Maintenance* on resolving an item; its
  paragraph on rebasing has lapsed.

**Corpus records**

- `CORPUS-RESULTS.md`, *Findings*: five questions for the owner. One citation,
  of §14.6's "common", is unresolved with them.
- `CORPUS-REGISTRATION.md`, *Open for the owner*: the go1.27.2 pin, the
  context-independence wording, and noted build tags.

**What reads or points at the four records**

- `internal/scopecheck`, `TestDocumentedInvocation`: O12's command lines in
  `PENDING-DECISIONS.md`.
- `internal/corpusownership`, `records_test.go` and `manifest.json`:
  `CORPUS-REGISTRATION.md`. `internal/corpusreport`, the command and its tests:
  both corpus records; it regenerates `CORPUS-RESULTS.md`.
- `internal/docs`: `MATRIX-READINGS.md`'s checked citation of
  `PENDING-DECISIONS.md` ("is not implementable until it has been resolved"),
  and its mentions of D21, D29, D36, D37 and D40; readings in `matrix_test.go`.
- `internal/gotool`, `toolchain_facts_test.go`: failure messages naming D2.
- `GOVERNANCE.md`, *Reviews*, on recording an open finding; comments by entry
  ID in Go files, `Makefile`, `scripts/derive-corpus.sh` and
  `ai-governance/scripts/test.sh`; links in `README.md` and `docs/`, Accepted
  ADRs included.
