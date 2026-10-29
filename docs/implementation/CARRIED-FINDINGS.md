# Findings carried from D52's reviews

Historical findings from the reviews of D52's repair and of ADR-0006, filed
so that they are not lost. The list is the owner's, relayed from the
post-r5 completion handoff in the brief of 2026-10-29 that directed this
filing. The session that filed it did not reproduce any measurement in it;
where this file says it checked something, it names the check.

What this file is not:

- **Not authorization.** Recording a finding here authorizes no repair. A
  repair of any item needs its own direction, and a product change still
  goes through `GOVERNANCE.md`'s workflow.
- **Not a defect list.** An item is a defect only if `DEFECTS.md` files it.
  Some items here are resolved; some are presentation or test-hardening
  follow-ups; some are process or governance observations for another
  workstream.
- **Not current.** Each item describes the state it was reviewed at. Its
  current status is unverified unless the item states a source check.

How references are pinned. Every path-and-line reference to reviewed code
or records is written `path:N` at `<commit>`, the notation `DEFECTS.md`
uses for a claim about a file as it stood at a commit. The pin is on each
reference; a line number here identifies the reviewed state and is never
rebased to today's file. A finding about an uncommitted authority patch
names the patch by its hash. A later resolution names its resolving commit
or artifact separately, and refers to current records by defect ID or
heading, not by line. This file is not in the citation check's enforced
set.

## Sources

The owner's relay names the reviews these abbreviations stand for. The
reviews themselves were not committed and were not consulted in filing
this.

| Mark | Review | Of |
|---|---|---|
| CR, FR, SR | the final code, fixture and semantic reviews | commit `de93f3d1dadca1b60c43efe3ef273258fe5b310a`, and owner patch r3 `c28c9ff3af1872bf3fb6e5fadd4d494071535cd0641ce6b1b2efaf193566484c` |
| r4-SR | the focused semantic review | patch r4 `d77c448882c127023a91142c1dd4e5bd8be041193ea8ff69a6db024aa997eb65` |
| r5-SR, r5-CR | the focused semantic and code reviews | patch r5 `0dc7bacd8f1c4ecfaa8a517e495f8e4f8a8d55a0225c0d2fc24d972eccd5cee0` |

The r5 patch is the one the owner adopted at `4c63cc0`
(`4c63cc0d9682d04fbb03ae3f850052f584a111cc`), as ADR-0006 and its
specification amendment.

Hash disclosure, relayed. An earlier fixture review abbreviated patch r2 as
`774e9c00…c037c`. Its actual hash is
`774e9c003f0d2783ecd36eac4168340d71e83d7c95dbe6747bcc2c48c28cb276`. The
abbreviation's tail is wrong, so it does not establish which artifact that
review examined, and no review coverage is inferred from it. The final
implementation reviews named r3's full hash, and the focused r5 reviews
r5's.

## Findings

Kinds: *record*, a statement in an implementation record; *citation*;
*test comment*; *test hardening*; *commit message*; *authority
presentation*, wording in an ADR or the specification; *process*;
*governance*. Dispositions: **resolved**, with what resolved it;
**follow-up**, recorded and not repaired; **observation**, which records a
fact, limitation, historical correction or process incident. The label does
not assert that no error or violation occurred. Whether an observation is
resolved, deferred or awaiting action is stated in the item itself.

### D52's record, as reviewed at `de93f3d`

1. *Record.* Source: SR. "Nothing in either document tells them apart"
   overstates the identity limitation. The narrower claim is that the §8.4
   identity fields can be equal while the answers differ; other contents,
   such as bracketed records in old `pgoreentry` results, can expose the
   difference. **Follow-up.**
2. *Record.* Source: CR. "Argument vector and environment" should say
   argv plus `GOFLAGS`, `GOENV` and `GOWORK`. **Follow-up.**
3. *Record.* Sources: FR and SR. Mutation provenance: the implementer's 12
   mutants ran on copies taken before the commit and are supporting
   evidence. SR's 17 mutants ran on `git archive de93f3d`, and each failed
   at least one test. FR also reran weakenings on the committed bytes.
   **Follow-up.**
4. *Record.* Sources: CR and SR. The historical "`-pgo=off` cannot help,
   being dropped (D43)" needs an explicit qualification that it is
   superseded, with the history kept. **Follow-up.**

### D43's record, as reviewed at `de93f3d`

5. *Record.* Source: SR. The sentence on quote order cites the wrong
   tests. `TestAnInheritedPgoContainingAQuoteIsRefused` is the pinning
   test: SR observed mutants N2, N2b and X3 fail it and no other test.
   **Follow-up.**
6. *Record.* Source: CR. "Not yet accepted" should tell the owner's policy
   ruling, reported as 2026-10-28, apart from the repository's adoption at
   `4c63cc0`. **Resolved by this records candidate**: D43's `-pgo`
   paragraph now draws that distinction. Only that wording was corrected;
   the rest of D43's class stays open.

### Citation

7. *Citation.* Source: CR. D1's record, at "keeping that fixture list
   from" (`docs/implementation/DEFECTS.md:151` at `de93f3d`), cited line
   517 of `cmd/depmag/printed_test.go` for
   `TestPrintedCommandsCoverEveryFixture`. That line held the comment
   "every fixture root is driven by" (`cmd/depmag/printed_test.go:517` at
   `de93f3d`); the function was `TestPrintedCommandsCoverEveryFixture`
   (`cmd/depmag/printed_test.go:519` at `de93f3d`). **Resolved by
   `e499870`** (D60's first repair commit), which changed that citation in
   D1, under *The fix, ruled*, from line 517 to line 519. Checked on
   2026-10-29 at `9148ad7` by reading: D1's citation names that function.
   The references above stay pinned to `de93f3d`.

### Test comments, as reviewed at `de93f3d`

8. *Test comment.* Source: FR. "At a8d84c2 every pair differed at least in"
   (`cmd/depmag/pgooff_test.go:75–76` at `de93f3d`) said every pair differed
   at the baseline. Four of sixty did
   not: `pgotestre ./cmd/direct` and `pgodup ./cmd/m` under `exclude`, in
   JSON and on screen, were controls. **Follow-up.**
9. *Test comment.* Source: FR. "single is a target holding one main package"
   (`internal/collect/pgovariant_test.go:68–70` at `de93f3d`) and "a target
   with two or more main packages" (`internal/collect/pgovariant_test.go:558–561`
   at `de93f3d`) said "main packages"; the condition concerned the number of
   packages named. **Follow-up.**
10. *Test comment.* Source: FR. The `who` comment should name `--package`.
    The bare spelling still exited 2, because of package/module ambiguity.
    **Follow-up.**

### Test hardening, as reviewed at `de93f3d`

11. *Test hardening.* Source: FR. An empty `GOFLAGS` passed
    `assertPgoTransport`, although Go treats empty as unset and can fall
    back to its environment file. The logged `GOENV` was not asserted.
    **Follow-up.**
12. *Test hardening.* Sources: FR and CR. `readGoLog` was less strict than
    its comment: missing keys decoded as null; `dec.More()` accepted a
    trailing `}` or `]`; invalid UTF-8 was replaced; and a path containing
    a single quote or a newline caused a skip rather than a failure.
    **Follow-up.**
13. *Test hardening.* Source: FR. Setting names obscured what was
    exercised, for the commands reviewed: "missing file" added no effect
    beyond the explicit-file case, because the tested command did not open
    the profile; and bare `-pgo` made a direct `go list` exit 2 even with
    `-pgo=off` on the command line. This is about those commands, not a
    claim that Go never reads profiles. **Follow-up.**
14. *Test hardening.* Source: FR. Three tests did not explicitly control
    `GOENV` or `GOFLAGS`: `TestAProfileChangesNoAnswer`,
    `TestTheSharedOwnerIsAnsweredWithAProfile` and
    `TestWhoIsAnsweredOnASingleProfiledMain`. **Follow-up.**

### Commit message

15. *Commit message.* Source: CR. `de93f3d`'s message said D60 was
    "corrected", but D60 was new in that commit. **Observation** of an
    inaccurate message in an accepted commit. The commit is not amended,
    and no other action is recorded.

### Authority presentation

16. *Authority presentation.* Source: CR, on patch r3. ADR-0006's reference to the
    superseded draft kept outside the repository carried no checked-on
    date. The draft's hash is
    `e29a885fbc81f80de3bf559a9c1e2128dad4aebab9f6b429e5c3cca9c0f80f89`.
    This records the observation only, and makes no claim that the draft
    exists anywhere now. **Follow-up**, owner-only.
17. *Authority presentation.* Source: SR, on patch r3. Principle 26 pointed to the
    `-pgo` exception but not to the earlier §2.2.1 exception. SR found no
    contradiction. **Observation**; no action is recorded.
18. *Authority presentation.* Source: SR, on patch r3. Shorthand commands in §9's prose
    and in §10.3 omitted `-pgo=off`. SR found no contradiction.
    **Observation**; no action is recorded.
19. *Authority presentation.* Source: r4-SR, on patch r4. The Consequences bullet's
    "cannot be told apart" was a blocking ambiguity in r4. **Resolved** in
    patch r5, confirmed by r5-CR and r5-SR, and adopted at `4c63cc0`.

### Further observations of r4-SR, on patch r4

20. *Authority presentation.* Source: r4-SR. A bracketed ID in a test-aware result does
    not alone identify an old result: genuine test variants are bracketed
    too. **Follow-up.**
21. *Authority presentation.* Source: r4-SR. A root's reachable and lost sets contain
    package paths, so the old bracketed entries there were paths, not IDs.
    Later measurements by r5-SR and r5-CR confirmed the distinction.
    **Follow-up**; whether the adopted text reflects it is not checked here.
22. *Authority presentation.* Source: r4-SR. "This is the position…" moved one sentence
    further from its antecedent. **Follow-up.**
23. *Authority presentation.* Source: r4-SR. "Quoted profile paths" used "quoted" in the
    ordinary user sense rather than describing Go's tokenization precisely.
    **Follow-up.**

### Process and governance

24. *Process.* Source: the owner's relay. An r4-SR command wrote to and
    deleted a file named `x` directly in the shared scratch root, outside
    the reviewer's owned subdirectory. Whether the file existed before was
    unknown, so whether unrelated data was affected was not established.
    The implementing session reported no subsequent cleanup. The full
    pathname is omitted because the boundary violation can be understood
    without it, not to hide the incident. **Observation** of a boundary
    violation, with the file's prior state and any effect on unrelated data
    unknown. No action on the incident itself is recorded; enforcement of
    reviewers' filesystem boundaries is item 25's separate follow-up.
25. *Governance.* Sources: the owner's relay, and r5-CR for `GOTMPDIR`.
    Reviewer filesystem-boundary enforcement is a separate governance
    follow-up. r5-CR also reported that bare Go commands create temporary
    directories at `GOTMPDIR`'s root, while overriding `GOTMPDIR` conflicts
    with the role wording. No governance, role or enforcement changed as
    part of D52. **Follow-up** for that separate workstream; nothing here
    repairs it.

### Further findings of r5, on patch r5

26. *Record.* Sources: r5-CR and r5-SR. Adoption made D43's "not yet
    accepted" and D52's "stays open until that is accepted" stale.
    **Resolved by this records candidate**: both passages now state the
    adoption at `4c63cc0`, and D52 is under *Fixed* with its history kept.
27. *Authority presentation.* Sources: r5-SR and r5-CR. ADR-0006 kept a
    conditional Acceptance section under Accepted status and had no
    Accepted-date line; ADR-0004 also lacks such a date. **Follow-up**,
    owner-only: no acceptance date is supplied here and no authority is
    amended.
28. *Test hardening.* Source: r5-SR. The `internal/docs` tests did not
    verify that an ADR's status agrees with its row in the decisions
    index; that agreement was checked by reading. **Follow-up.**

## Coverage follow-ups outside the D52 ledger

These follow-ups are not part of the 28 items above. They did not come from
the reviews of `de93f3d` or of the r3, r4 and r5 patches, and they carry no
item number in that list.

- **The §11 row "`go.work` workspace, target spanning two modules": byte
  order is implemented and not discriminated.** Source: the completion
  inventory, relayed in the owner's brief of 2026-10-29, and checked by
  reading by the session that filed it. MATRIX-READINGS.md's *Record note
  of 2026-10-29* gives the account. In short, the implementation sorts the
  rendered target strings in byte order (`slices.Sort` in `renderTarget`,
  `internal/collect/target.go`). The pair the registered tests expect,
  `./app/...` and `./sib/...`, is ordered alike in byte order and in
  path-component order. `./a-b/...` and `./a/b/...` would tell the two
  apart. No such fixture was run. The row's other obligations are not
  called untested. The row's own reading, in `internal/docs/matrix_test.go`,
  does not state the limitation. Kind: *test hardening*. Disposition:
  **follow-up**. At the next appropriate edit of
  `internal/docs/matrix_test.go`, add an assertion that discriminates byte
  order to one of the row's registered tests, for example
  `TestTargetIsSortedAndDeduplicatedAndTheTypedPatternsAreKept`
  (`internal/collect`), and update the row's reading in that file
  alongside it. Not authorized by this record.

## Authority-wording observations outside the D52 ledger

This entry is not part of the 28 items above and carries no item number. It
comes from a later review, not from the reviews of `de93f3d` or of the r3,
r4 and r5 patches.

- **ADR-0006 calls the bracketed entries in a root's reachable and lost
  sets package IDs.** Kind: *authority-wording observation*. Source: the
  code review of `462356ddf14344db9a98a1f95347ce78d33e88eb`, relayed from
  its report, which states it as a reading of the ADR's text; no runtime
  measurement is claimed for it here. ADR-0006 reads, at that commit:

  > Other document contents can: some older results carry bracketed
  > package IDs, as pgoreentry's does in `packages` and in a root's
  > reachable and lost sets.

  That is "carry bracketed package IDs, as pgoreentry's does in"
  (`docs/decisions/ADR-0006-package-loads-without-pgo.md:105–107` at
  `462356ddf14344db9a98a1f95347ce78d33e88eb`). The reviewer noted that
  this wording bears on item 21, which records, relayed from r4-SR and
  later r5 measurements, that a root's reachable and lost sets contain
  package paths, so the old bracketed entries there were paths, not IDs.
  The distinction is between how an entry is printed and what the field
  holds. An old entry is printed with a bracket, like an ID. But the field
  is a set of package paths, and D52's record explains how a bracketed
  spelling got into it: a profile variant's `ForTest` is empty, so its
  bracketed ID became its path. Calling those entries "package IDs" names
  the spelling rather than the field. This observation concerns the
  reachable and lost sets only, and says nothing about `packages`.
  Disposition: **not repaired**. It awaits a future owner-only edit of
  ADR-0006, and is not a requirement for completing the project. It does
  not reopen D52.
