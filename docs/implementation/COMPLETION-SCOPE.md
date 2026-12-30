# Completion scope

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Recorded:** 2026-11-06.
**Assessed baseline:** `cd5180078164e9e8c1763117fb818bab292ba8e3`, `main`
when this record was written.

This record holds the owner's completion-scope decisions of 2026-11-06 and
the evidence they were assessed against. The record is committed after the
baseline, and the commit that carries it is not the commit assessed.

It amends no specification, Accepted ADR, governance file or record of
measurement, and it adopts no new policy.

## Owner decisions, 2026-11-06

Relayed through the owner's briefs of that date. The wording below is this
record's except where quoted.

1. **Completion scope.** In the owner's words: "The agreed completion
   milestone consists of the deliverables assessed by the final inventory.
   Remaining unfinished defects and product questions outside those
   deliverables are deferred beyond this milestone. That classification does
   not declare their behaviour correct, resolve their underlying questions or
   amend product authority."
2. **Configuration discovery on a real repository.** The owner's requirement,
   by the decision of 2026-09-10, that the confirmatory corpus exercise it is
   ruled satisfied by the recorded
   corpus attempts that ran discovery without `--config` and reported no
   configuration. Recorded in `PILOT-OBSERVATIONS.md`, item 1 of *Coverage
   gaps and gates on the confirmatory corpus*, and in O2 of
   `docs/decisions/PENDING-DECISIONS.md`. The limit is under *Coverage
   limits* below.
3. **MILESTONE-0006's contested finding.** Resolved in favour of reading
   (A): `unresolved_local_boundaries` holds the `local` boundaries on paths
   to ownerless packages. Recorded, with its grounds in §4.8 and §8.4, in
   `MILESTONE-0006.md` under *Open finding*. No code, specification or
   corpus change follows.
4. **One source-documentation defect filed.** D64 in `DEFECTS.md`, outside
   this milestone and not repaired. (Status note: see *D63 and D64 after
   this record*.)
5. **O8 stays open.** No path-policy decision is made; see *O8 and the
   path-policy entries* below.

## The deliverables

The milestone's scope is the owner's instruction, given in the owner's
briefs of 2026-11-06. The final inventory of the baseline assessed it; that
inventory is preserved outside the repository and is supporting evidence,
not authority for the owner's decisions. Each commit named below is the
baseline or an ancestor of it.

1. `who --packages`: accepted on `main` through
   `703293457854e22804b0e9a67041de3dee479d01` (ADR-0007).
2. `who --all-paths`, alone and with `--packages`: implementation accepted at
   `03f94e42999bbb5d157eaa1e7348d8156f5edb57` (ADR-0008).
3. D17's multi-pattern behaviour: `surface` in
   `0d7d72479773b1e90996e6471ec51172f49ea8c7`; `impact` and `who` implemented
   in `289c7ffb33929fc9be700bec47f5e1ce9f4fcbbb` and accepted at
   `dd684ce234c210ed68eee69b1d2cee68fc31cc1b` (D17).
4. The §11 row "`go.work` workspace, target spanning two modules": its
   byte-order and suggested-command obligations, in `289c7ff`, accepted at
   `dd684ce` (D17; `CARRIED-FINDINGS.md`, *Coverage follow-ups outside the
   D52 ledger*).
5. D18's suggestion for a reachable non-external module: implemented in
   `a86708d97522c4bacd081d3e4ce1c043cc742ccf` and accepted at
   `1b743d383ff428942a68ee02d776feb3dd4d5fbe` (D18).
6. The owner's ADR cleanup:
   `5aa4e1835971f7970e55a1ea6f8863b8e79a322e`.
7. The README accuracy repairs: `cd51800`.
8. The accepted corpus and its prerequisite dispositions: `CORPUS-RESULTS.md`
   at accepted commit `594ae79434f4e3a03a1213c44ef27d42af681cf7`, and the
   continuation decision of 2026-10-23 in `CORPUS-CONCLUSION.md`, with the
   limits that record states. §11's matrix is registered with no gap, D36's
   ledger reaching `gapBudget` 0 at `d233a77` with the overlay row's repair in
   `2e99c291ac359c6a2a55b85941f058f6c17a4e3e`; `gapBudget` is 0 at the
   baseline. The discovery requirement is disposed of by decision 2 above.
9. The outside-sandbox offline canary: under *Verification and review
   evidence* below.
10. Final-tip Linux CI on Go 1.26.3, 1.26.8 and 1.27.1: under the same
    heading.

## Open defects

`DEFECTS.md`'s *Open* section at the baseline holds 33 entries, D1 to D63
as listed below, counted from its `###` headings between `## Open` and
`## Fixed`. D64 is filed with this record, so the table has 34 rows. A
classification places an entry relative to this milestone. It does not say
the entry's behaviour is correct, resolve its question, or amend authority.

| ID | Classification | Basis |
|---|---|---|
| D1 | Partly done, with stated limits | Absolute and relative patterns are rendered against the analysis root, and §9.4 states it; §9.4 leaves a pattern outside the analysis root unsettled. |
| D4 | Unfinished, outside this milestone | Governance suite; its fix is designed and deferred in the entry. |
| D5 | Unfinished, outside this milestone | Governance: network egress declared and, as measured there, neither enforced nor probed. |
| D10 | Unfinished, outside this milestone | Governance; no fix proposed. |
| D11 | Unfinished, outside this milestone | Governance and process; no fix proposed. |
| D12 | Unfinished, outside this milestone | Governance; no fix proposed. |
| D14 | Unfinished, outside this milestone | The repair is an owner's choice, to print the caveat unconditionally or amend §4.6. |
| D15 | Unfinished, outside this milestone | No command calls `report.Summary`, so no screen prints the label; the repair has a choice in it. |
| D17 | Implemented and accepted; relocation deferred | Accepted at `dd684ce`. The entry stays under *Open* by an owner's brief deferring its move to *Fixed*. |
| D18 | Implemented and accepted; relocation deferred | Accepted at `1b743d3`. The entry stays under *Open* by an owner's brief deferring its move to *Fixed*. |
| D19 | Unfinished, outside this milestone | Filed, not fixed: the replacement wording is a semantic choice. |
| D21 | Unfinished, outside this milestone | The check is enforced on five records; enforcing the rest is the backlog. |
| D23 | Unfinished, outside this milestone | A specification gap: §7.2 does not name `AFF`. |
| D26 | Partly done, with stated limits | The resolution half is fixed in `c4a7491`; the leak half waits on O8. |
| D27 | Unfinished, outside this milestone | Waits on O8. |
| D28 | Unfinished, outside this milestone | Presentation; the entry finds no rule broken. |
| D29 | Unfinished, outside this milestone | The locator hashes the path; independent of O8. |
| D34 | Unfinished, outside this milestone | The sanitizer rewrites inside a longer path. |
| D35 | Partly done, with stated limits | Citations of records in the three records then enforced were converted to anchors; the report-only records and the registration pointer are not done. |
| D36 | Prerequisite met | The matrix is registered with no gap, so §11's precondition for corpus measurement is met. The entry stays under *Open* for its ledger; moving it is the owner's. |
| D37 | Partly done, with stated limits | Three rows applied at `47610fe`; one row and two observations remain the owner's. |
| D38 | Unfinished, outside this milestone | A defect in Accepted ADR-0003, whose correction is the owner's. |
| D43 | Deferred interpretation, outside this milestone | Deferred by the owner on 2026-10-04, not answered; its 2026-10-07 ruling depends on O8. |
| D44 | Unfinished, outside this milestone | A repair would change result identity, which is the owner's. |
| D46 | Partly done, with stated limits | The guard ships with the gaps the entry lists, by the owner's ruling of 2026-10-05. |
| D49 | Unfinished, outside this milestone | The sanitizer rewrites only the directory DepMag runs in. |
| D50 | Ruled not a breach | By the owner on 2026-10-07. |
| D51 | Unfinished, outside this milestone | A missing std import is reported as a target matching no package. |
| D54 | Ruled not a breach | By the owner on 2026-10-07. |
| D55 | Unfinished, outside this milestone | A specification observation; the warning waits on §15's deferred snapshots. |
| D61 | Unfinished, outside this milestone | Deferred by the owner on 2026-10-29, as the entry records. |
| D62 | Unfinished, outside this milestone | Deferred by the owner on 2026-10-29, as the entry records. |
| D63 | Unfinished, outside this milestone | Source documentation; not repaired. Status note: see *D63 and D64 after this record*. |
| D64 | Unfinished, outside this milestone | Source documentation; not repaired. Status note: see *D63 and D64 after this record*. |

## Pending questions and ADR-0008 S8

- **O2, pilot and corpus repository selection.** Still *partially
  resolved*. The corpus work it governed is done: the twenty were registered
  on 2026-10-13 and measured. That does not close O2's remaining points,
  which its entry lists, and the discovery disposition answers only the
  discovery requirement.
- **O5, reverse imports within first-party code; O6, graph-format output;
  O7, the domain of `owners(p)`; O8, the reach of ADR-0001's absolute-path
  rule; O9, WSL's Windows-drive mount.** Open, and outside this milestone.
  None is answered here.
- **ADR-0008 S8.** Which default sole-owner sentence is printed is settled.
  The general adequacy of that wording for a sole owner with several paths
  is open, as ADR-0008 records, and is outside this milestone.

## O8 and the path-policy entries

O8 stays open. The owner's interpretation of 2026-10-07, recorded under
D43, stays the recorded one: `GOVERNANCE.md`'s completion criterion on
machine-local paths is read as excepting a filed or ruled path, and that
reading settles neither of O8's questions. It is not extended here into a
general exception for machine-local paths.

D26's leak half, D27, D34 and D49 concern machine-local paths in
diagnostics, printed whole or rewritten wrongly, and D43's ruling of
2026-10-07 depends on how O8 is answered.
Classifying them outside this milestone does not establish that DepMag
meets every path-policy requirement.

## Coverage limits

- **Discovery.** The 65 corpus attempts with no configuration exercised
  discovery's no-configuration-found path. No corpus attempt shows discovery
  selecting a configuration file present in a pinned corpus repository.
  That stays a coverage gap. The rehearsal of 2026-10-08 on a pilot clone is
  a separate exercise.
- **The matrix.** D36's check proves that every row maps to existing tests.
  It does not prove that a mapped test exercises its row.
- **The corpus.** The evidence is limited as `CORPUS-CONCLUSION.md` states.
- **This milestone** is not evidence that the product conforms to the whole
  specification or has no known defects. The table above lists open
  defects.

## Follow-ups outside this milestone

None of these blocks the milestone. Each is kept where it is already
recorded and is not repeated here, except the first, for which this record
found no existing entry.

- **A default-selected-path marker.** An optional design proposal, not a
  defect: a marker identifying, among `--all-paths`' listed paths, the one
  the default output selects. Not adopted.
- **D21's enforcement expansion**, including the queued promotion of
  `CARRIED-FINDINGS.md`, recorded in D21.
- **The ADR-date convention**, item 27 of `CARRIED-FINDINGS.md`.
- **D17 and D18's move to *Fixed***, deferred in both entries.
- **Carried test hardening**, in `CARRIED-FINDINGS.md`.
- **Governance and filesystem-boundary work**: D4, D5, D10, D11 and D12,
  and item 25 of `CARRIED-FINDINGS.md`.

## Verification and review evidence

- **CI.** The owner reported Linux CI green for `cd51800` on Go 1.26.3,
  1.26.8 and 1.27.1, the versions `.github/workflows/check.yml` names. No
  run identifier was relayed. That report covers the baseline, not the
  commit that carries this record.
- **Canary.** The owner reported an outside-sandbox canary PASS. Its output
  records no commit. The owner's report, and the point in the conversation
  at which it was given, are distinct from a verified identity of the
  product code it ran, which the output does not supply.
- **The README change.** Session-reported evidence, relayed through the
  owner's brief of 2026-11-06. Its basis is the README session's completion
  report, "README final check: three fixes committed, no blocking findings".
  That report identifies `cd5180078164e9e8c1763117fb818bab292ba8e3` and
  states that independent code and semantic reviews ran on that commit, with
  no change between or after them. The review reports themselves were not
  inspected for this record. The commit message does not mention the
  reviews, and that does not affect the evidence.

## D63 and D64 after this record

A status note added on 2026-11-06, after this record. It changes no decision,
classification or baseline above, and does not make either correction a
requirement of this milestone.

"Unfinished" in the D63 and D64 rows, and "not repaired" in those rows and in
decision 4, describe both entries' recorded state at
`60e1185b5d7a85c0864966053afc45c3cc8e7ec4`. Their comments were corrected in
`6796392d41b45469fdc2ec04e17038e80cd85586`, comments only. The accepted tip
that carries that correction and its records in `DEFECTS.md` is
`1fda48626247b0ee5e83b94a3192671db4db2cb9`. Both entries stay under *Open* in
`DEFECTS.md`, with their move to *Fixed* deferred as those entries record.

## Status note, 2026-12-24

Records only. The text above stays as recorded on 2026-11-06, with its
status note of that date. This note says what `DEFECTS.md` and
`docs/decisions/PENDING-DECISIONS.md` record on 2026-12-24 about the entries
it names and about O8. It rules on nothing and changes no decision,
classification or baseline above.

- **D17 and D18.** Both are under *Fixed* in `DEFECTS.md`, moved on the
  owner's decision of 2026-12-24. Their rows, which say each stays under
  *Open*, and the item "D17 and D18's move" under *Follow-ups outside this
  milestone* describe the state before that move; it is no longer deferred.
- **D51.** Fixed by `704e630aea81fadd91517fff74642d82d850e62e` and moved to
  *Fixed* on the same decision. Its row, "Unfinished", and that row's basis
  describe the defect before the repair.
- **D63 and D64.** Both were corrected in
  `6796392d41b45469fdc2ec04e17038e80cd85586`, as the note above records, and
  moved to *Fixed* on the same decision. Their rows, the "not repaired" of
  decision 4, and that note's last sentence, which says both stay under
  *Open*, describe the state before.
- **D1.** Under *Fixed* in `DEFECTS.md`, by an earlier move, which its entry
  records. Its row says "Partly done" and that §9.4 leaves a pattern outside
  the analysis root unsettled. §9.4 now states how such a pattern is
  recorded, by ADR-0011 as ADR-0012 and ADR-0013 amend it.
- **D14.** Under *Fixed*, on the owner's decision of 2026-12-19: §4.6 is
  amended, and the output is unchanged. Its row says that the repair is an
  owner's choice; the choice has been made.
- **D19.** Under *Fixed*, on the owner's decisions of 2026-12-19, by `4b864fa`
  and the commit that recorded it: `who` no longer calls a `local` subject
  "not third-party code". Its row says "Filed, not fixed".
- **D23.** Under *Fixed*, on the owner's decision of 2026-12-19, by `4b864fa`
  and the commit that recorded it: §7.2 and the `surface` screen now name
  `AFF`. Its row says that §7.2 does not.
- **D29.** Under *Fixed*, on the owner's decisions of 2026-12-19, by
  `a1217cc`, `35a4beb` and the commit that recorded it. An explicit
  configuration outside the analysis root is named by the digest of its bytes
  once they are read, and before that by the file name typed. Its row says
  that the locator hashes the path.
- **D37.** Fixed by the owner's specification commits `47610fe` and `0393107`,
  and moved to *Fixed* on the owner's decision of 2026-11-30. Its row says that
  one row and two observations remain; the entry records them as disposed of.
- **D44.** Under *Fixed*, fixed narrowly on the owner's rulings of 2026-12-20:
  an `-overlay` that replaces or deletes the `-modfile` in effect is refused,
  and so is one with an entry at or below the analysis root's `vendor`
  directory. The entry records a part as remaining, "documented, not
  repaired": the digest covers the overlay's JSON alone, as §2.2.2 now says.
- **D55.** Fixed by the owner's specification commit `84af988`, by which
  §2.2.2 assigns the warning to whoever holds two results, and moved to
  *Fixed* on the owner's decision of 2026-11-30. Its row says that the warning
  waits on §15; the entry says that it no longer does.
- **D61.** Fixed by `e976653` and `783a4c5`, and moved to *Fixed* on the
  owner's decision of 2026-11-30. The refusal is kept, by the owner's ruling of
  2026-11-24, and its message no longer calls the layout an internal
  invariant. Its row says that it is deferred; that deferral was superseded.
- **D26.** Its row says that the leak half waits on O8. Under *Fixed*: the
  resolution half was fixed in `c4a7491`, and the leak half was closed with no
  implementation as not a defect, under ADR-0011.
- **D27.** Its row says "Waits on O8". Still under *Open*. The entry records
  that the read-error half is not a defect, under ADR-0011, and that the
  blank-path half stays open as a question of presentation.
- **D34.** Still under *Open*. The entry records that it stays open as a
  question of the message's truth, which ADR-0011 does not decide.
- **D43.** Its row says "not answered", and that its ruling of 2026-10-07
  depends on O8. The entry is under *Fixed*, and records that O8 was answered
  and that this ruling needs no revisiting. What was fixed is narrow: ten
  `GOFLAGS` entries are refused, on the owner's rulings of 2026-12-20. The
  rest stays open, as the entry's last note and ADR-0014 say: every other
  entry DepMag dropped is still dropped and in no result, though a run that
  exits 0 now warns of it, and those that change no graph, `-work` among them,
  are still not "preserved" as §2.2.1 and §9.3 say.
- **D49.** Under *Fixed*, closed with no implementation as not a defect, under
  ADR-0011. Its row says "Unfinished".
- ***Coverage limits*** says that the table above lists open defects. The
  entries this note places under *Fixed* are no longer under *Open*.
- **O8.** Resolved by ADR-0011, as `PENDING-DECISIONS.md` records. Decision
  5, the bullet listing O5 to O9 under *Pending questions and ADR-0008 S8*,
  and the opening of *O8 and the path-policy entries* say that it is open;
  that was so on 2026-11-06. The owner's reading of 2026-10-07, described
  there, settled neither of O8's questions; ADR-0011 has since answered them.

The passage under *O8 and the path-policy entries* that names D26, D27, D34,
D43 and D49 together is to be read with the items above for those entries,
which say what each entry records and decide nothing further. Every entry of
the table that this note does not name is still under *Open* in `DEFECTS.md`;
whether its row's basis still describes it was not checked for this note.

## Status note, 2026-12-29

Records only. *Pending questions and ADR-0008 S8* says that the general adequacy
of the default sole-owner sentence, for a sole owner with several paths, is open.
ADR-0017, which the owner accepted on 2026-12-28, decides it: on a complete result
with one owner, `who` says that every path from that owner must be eliminated.
