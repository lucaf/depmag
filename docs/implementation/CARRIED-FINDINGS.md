# Carried review findings

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

Review findings from more than one workstream, filed so that they are not
lost. Each workstream's material states its own provenance. The original
provenance paragraph is retained verbatim. Its attribution applies to the
D52 material. *What this file is not* and *How references are pinned*
apply to the whole file.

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
  alongside it. Not authorized by this record. Status: implemented in
  `289c7ffb33929fc9be700bec47f5e1ce9f4fcbbb`, not yet accepted when this
  was written. It was accepted at
  `dd684ce234c210ed68eee69b1d2cee68fc31cc1b`; a later records task corrected
  this status.
  `TestTargetSortsInByteOrderNotPathOrder` (`internal/collect`) runs
  `./a/b/... ./a-b/...` through `Collect` on a new fixture, `byteorder`, and
  expects `./a-b/...`, `./a/b/...`; the row's reading is updated beside it.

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

## `who --all-paths`, carried on 2026-11-03

Provenance. These items come from the reviews of ADR-0008's
implementation and of the owner's later records correction, and from the
owner's account of a recurring worktree-hygiene incident. They are
owner-relayed: the items, their finding IDs, the reviewers' verdicts and
their mutant and run results reach this file through the owner's brief of
2026-11-03 that directed this filing. The review reports were not
available to the session that filed this section and were not consulted.
That session reproduced no mutant and ran no graph experiment. It checked
source by reading it at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`, with
`git show 03f94e42999bbb5d157eaa1e7348d8156f5edb57:<path>`. Each item says
which of its statements are such a check. Item D's test-hook check was
added in a later repair of this filing, read the same way. Each pinned
line reference identifies text at the commit it names.

Where an item has them, it keeps five things apart: **Relayed**, the
reviewers' findings and results; **Source check**, what this filing read;
**Inference**, marked as such; **Owner decision**, relayed as the owner's;
and **Remaining**, the action carried. **Owner direction** (an owner's
instruction relayed through a brief), **Worktree-state check** (a check of
the worktree, not of source) and "By reading" (an inference from reading
source) are evidence labels of the same sort, not finding kinds.

Marks. In this section `CR-n`, `FR-n` and `SR-n` are finding IDs of the
code, fixture and semantic reviews of
`03f94e42999bbb5d157eaa1e7348d8156f5edb57`, the reviews ADR-0008's
*Implementation acceptance* names as part of that acceptance's reported
basis; that attribution is this filing's reading of the relay. They are
not the D52 section's CR, FR and SR. By the same reading, the
*owner-records* code and semantic reviews are the reviews of the owner's
records correction that recorded that acceptance. The relay does not name
the commit they reviewed, and none is inferred here. Related findings are
grouped for filing; their IDs retain their separate provenance and
dispositions.

Kinds and dispositions are the *Findings* section's, with one descriptive
kind added in this section: *source comment*, a comment in production
source. Beside it, *test comment* covers comments and explanatory
annotations in test files, so a §11 reading in
`internal/docs/matrix_test.go` is a *test comment*. A kind does not decide
whether an item is a defect; the rule below does. The addition is this
section's, not the D52 ledger's. The items are lettered so that none is
read as an item of the D52 ledger.

Classification. "An item is a defect only if"
(`docs/implementation/CARRIED-FINDINGS.md:14` at
`03f94e42999bbb5d157eaa1e7348d8156f5edb57`) `DEFECTS.md` files it. No item
in this section is filed as a defect. One comment beside item I is:
`DEFECTS.md` D63.

### A. The several-path sentence for a package subject

*Test hardening.* Sources: CR-2, FR-1, SR-1. **Follow-up.**

- Relayed: a mutant that always prints "module" in the several-path removal
  sentence survived the suite.
- Source check: the sentence names the subject's kind, "every listed path
  from %s to this %s " (`internal/report/allpaths.go:67` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), filled from `o.SubjectKind`
  (`:69` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). The test's
  expected sentence is fixed text, "to this\n" + "  module must be
  eliminated" (`cmd/depmag/allpaths_test.go:40–41` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). In `allPathsCases`, every
  case that sets `several` passes `--module`: `diamond`, `vendorplain`,
  `partialdepfixed ext2` and `nested`, each with `severalSentence`
  (`:60` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`,
  `:83` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`,
  `:90` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57` and
  `:137` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). This is a fact
  about that table only.
- Inference: that table cannot tell the kind-naming code from the mutant.
  That agrees with the relayed result; it is not a measurement of it.
- Remaining: a case of a complete result with one owner, several listed
  paths and a package subject, expecting §6.4's "For a package subject it
  reads" wording (`spec/depmag_spec.md:1744`).

### B. Ordinal references in two §11 readings

*Test comment.* Sources: FR-2, CR-5, SR-5. **Follow-up.**

- Relayed: the readings of two §11 rows refer to their registered tests by
  ordinal, and those references are ambiguous or incorrect. The surviving
  relay does not say which ordinal was found wrong, or, for each, whether
  the finding was ambiguity or error. That detail is not recovered here.
- Source check, row "test-only route passing through a runtime package":
  its registered tests are, in order,
  `TestWhoTestOnlyRouteThroughARuntimePackageHasNoFalseOwner`,
  `TestWhoPackagesRows`, `TestWhoAllPathsCases`,
  `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` and
  `TestWhoAllPathsKeepsTheFlagOffValues`
  (`internal/docs/matrix_test.go:196–200` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). Its reading says that
  onlysurvive's document equals the baseline capture "(the second; the zero
  counts and the empty distinct_packages by the third)" (`:201` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
- Source check, row "reverse shared module": its registered tests are, in
  order, `TestWhoSharedOwnerFixture`, `TestWhoScreensTakeTheSpecsShapes`,
  `TestWhoPackagesRows`, `TestWhoPackagesAgreesWithTheDocuments`,
  `TestWhoAllPathsCases`, `TestWhoAllPathsKeepsTheFlagOffValues` and
  `TestAllPathsDoesTheSelectedStrategysWork` (`:285–291` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). Its reading writes "(the
  second)" after the boolean on whoincomplete and "(the first)" after
  partialdepfixed's `[[ext/p]]` (`:292` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
- Source check: neither reading says what its ordinals count, the whole
  list or only the tests its `--all-paths` clause names. The assertions
  themselves are here: the baseline comparison in
  `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline`, "withoutAllPaths(doc),
  baseline" (`cmd/depmag/allpaths_test.go:513` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`); onlysurvive's zero counts
  and empty `distinct_packages`, and the boolean with and without the flag,
  in `TestWhoAllPathsKeepsTheFlagOffValues`, "distinct_packages %v, want []"
  (`:409–420` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) and
  "requires_all_ownership_paths %v, want %v" (`:421–438` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`); and partialdepfixed's
  `[[ext/p]]` in the `TestWhoAllPathsCases` case "partialdepfixed ext"
  (`:115–116` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). These locate the assertions. They are
  not the reviewers' finding, and no replacement reading is proposed.
- Remaining: each reading's references to its tests made unambiguous, at
  the next edit of that file. The wording is not decided here.

### C. Four fixtures in three target lists

*Test hardening.* Source: FR-4. **Follow-up.**

- Relayed: `deadf0`, `diamond`, `nested` and `variantorder` are absent from
  `renderTargets`, from `modeTargets` and from the printed-command list for
  `--tests=only`.
- Source check: none of the four is in `renderTargets`
  (`internal/report/render_test.go:28–65` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), in `modeTargets`
  (`internal/report/payloads_test.go:52–63` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), or in the `only` list of the
  print context "tests=only" (`cmd/depmag/printed_test.go:129–130` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). All four are in
  `printedTargets`: `deadf0` and `diamond` (`:57` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), `nested` (`:71` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) and `variantorder` (`:94` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). By reading, their printed
  commands are driven in the contexts that have no `only` list. These are facts
  about three lists, not a claim that the fixtures are covered nowhere.
  `renderTargets`' own comment says that a fixture missing from it "is
  simply not rendered" (`internal/report/render_test.go:25` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
- Remaining: which of the four each list should take. That is not decided
  here.

### D. An injected enumeration failure through `run()`

*Test hardening.* Source: FR-6. **Follow-up.**

- Relayed: the reviewer measured exit 2 with nothing on standard output for
  an injected enumeration failure. How it was injected, and through which
  entry point, is not in the relay. The experiment was not repeated here.
- Source check: `TestAnEnumerationFailureWritesNothing` calls the renderers
  directly, `report.WhoJSONWith` and `report.WhoWith`
  (`internal/reach/allpaths_test.go:288–295` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), not `run()`. The failure is
  installed by the test hook, "obs := reach.Observe(t, func(model.ModuleID)
  error { return errInjected })" (`:299` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). Its comment gives the exit
  status as "a reading of that code" (`:280–281` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). The code it reads is
  `who`, which after a failed render reaches "return exitError"
  (`cmd/depmag/main.go:236` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
  The comment is a pointer to source, not evidence of the reviewer's run.
- Remaining: a committed test that injects an enumeration failure, drives
  it through `run()`, and asserts exit 2 and an empty standard output.

### E. AllPaths's "not changed" and the input it receives

*Source comment.* Source: SR-3. **Follow-up.**

- Relayed: SR-3. An earlier assessment, relayed with it, found behaviour
  apparently unaffected.
- Source check: AllPaths's comment says its argument "is Who(in)'s result,
  read for its subject nodes and its owners and not changed"
  (`internal/reach/allpaths.go:10–11` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). Its caller passes `full`,
  "reach.AllPaths(in, full)" (`internal/collect/who.go:152` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). Before that call,
  "aggregateWho(full, pathOf, r.attribution.Owners)" (`:146` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) takes `full` by value. The
  copy's `Owners`
  shares `full`'s backing array, and its loop writes each owner's
  `SubjectPackagesReached` and `ShortestPath` through "ow := &o.Owners[i]"
  (`:265–272` at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). By reading,
  when AllPaths is called, `full.Owners` holds the aggregated counts and the
  package-path shortest paths, not Who's. "Not changed" describes what
  AllPaths does. "Who(in)'s result" does not exactly describe what it is
  given.
- Not established: any runtime error. This filing ran no experiment for this item.
- Remaining: the comment, or the call, made to state the input exactly.
  Which is not decided here.

### F. The testmodes tdep case: provenance and discrimination

*Test comment* and *test hardening.* Sources: CR-4, and FR-3 as related.
**Follow-up.**

- Relayed: CR-4, that the case's provenance is overstated; FR-3, related,
  that it discriminates an enumeration or `F0` fault only weakly. Both are
  the reviewers' assessments.
- Source check: the case's comment attributes it to a §11 row and states a
  route, "x [app.test] reaches tdep only through the first-party app
  [app.test]" (`cmd/depmag/allpaths_test.go:95–97` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). It expects one owner,
  `corp.example/tdep`, whose one path is the subject alone,
  `{{"corp.example/tdep"}}` (`:100` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
  The file's preamble says its expectations are ADR-0008's, "hand-derived
  there from the fixtures' sources (AC2-AC6)" (`:16–17` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). At the same
  commit ADR-0008 names this command once, by `grep -n tdep`: as AC7's
  baseline case 11, where "the head `tdep` is itself the subject node"
  (`docs/decisions/ADR-0008-who-all-paths.md:1422–1423` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
- Whether that makes the attribution overstated, and how far the case
  discriminates such a fault, stay the reviewers' assessments, relayed.
- Remaining: the comment's provenance stated as what it is, and, if the
  case is to discriminate such a fault, an expectation that does.

### G. The paths' host type: CR-1 resolved, SR-2 remaining

*Source comment*, for SR-2's follow-up. Sources: CR-1 and SR-2.

- Owner decision: CR-1, on where each owner's paths are held, is
  **resolved** by the owner's decision, relayed, recorded in ADR-0008 under
  *Implementation representation* at
  `59e77692f4297856452dc2e51148d5fd0817e763`.
- Source check: the field's comment explains its placement, "Carried beside
  the result, as Packages and Reached are" (`internal/collect/who.go:73` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), in the comment that begins
  "Paths is `who --all-paths`' every path per owner" (`:70–75` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). It names
  neither §8.2 nor `OwnerResult`, the type on which §8.2 declares `Paths`
  (`spec/depmag_spec.md:2179`).
- Remaining, SR-2: an explicit cross-reference in the code to §8.2's host
  type. **Follow-up.** ADR-0008's note records the same and adds none.

### H. A stale caller name in CheckRows' comment

*Source comment.* Source: owner-records code review, CR NIT 5.
**Follow-up.**

- Source check: the comment names the screen by "the one output that prints
  the rows (report.WhoPackages)" (`internal/collect/who.go:224–225` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). The non-test path that
  evaluates `CheckRows` starts in `cmd/depmag`'s `who`, at
  "render(stdout, r, subject, kind, opt)" (`cmd/depmag/main.go:234` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`), where the screen's renderer
  is `report.WhoWith`. That calls "return whoScreen(w, r, subject, kind,
  opt)" (`internal/report/allpaths.go:29–30` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`); `whoScreen` calls "rep, err
  := whoReport(r, subject, kind, opt)" (`internal/report/who.go:35–36` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`); and `whoReport`, when
  `--packages` is given, reaches "return rep, rep.CheckRows()"
  (`internal/report/packages.go:36` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). "func WhoPackages"
  (`internal/report/packages.go:18` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) still reaches the check too,
  but by `git grep` at that commit only tests call it.
- Remaining: the comment's caller name corrected. Not changed here.

### I. "Field names are §8.2's, verbatim."

*Source comment.* Source: owner-records semantic review, a residual.
**Observation**, awaiting a clarification, by the owner's direction below.
It is not filed as a defect.

- Source check: `OwnershipResult`'s comment says "Field names are §8.2's,
  verbatim." (`internal/model/model.go:715` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). At that commit the
  declaration "type OwnerResult struct" (`:772–786` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) has no `Paths` field, while
  §8.2 declares one on `OwnerResult`. Item G's accepted representation
  ruling permits that departure.
- Owner direction, relayed through the brief of 2026-11-03: this is a
  clarification prompted by that ruling, which leaves the naming comment
  incomplete about the host-type departure, and it is carried as an
  observation, not filed as a defect in this task. The direction contrasts it with the
  `RequiresAllOwnershipPaths` comment, which asserts false result
  semantics and is filed as `DEFECTS.md` D63.
- Under this file's rule above, item I is not a defect, since `DEFECTS.md`
  does not file it.
- Remaining: the comment to say that `Paths` is held at the reporting
  boundary, as the ruling permits.

### J. Empty client directories in fixture trees

*Process.* Source: the owner's relay. **Observation.**

- Relayed: five occurrences of one pattern. A persistent shell's working
  directory moved into a fixture tree, and empty `.claude/.cc-writes`
  directories were found there. The relay reports the two together and
  gives no order or cause between them. The relay gives no date, path or
  process for each occurrence, and none is supplied here, so no incident
  path is cited.
- Relayed, the established handling: the directories were found, in some
  cases through a fixture-coverage test failure; they were verified to be
  empty and created in the session; they were removed with a
  non-recursive `rmdir`; and the `.claude/.cc-writes` directories at
  worktree roots that existed before the session were kept.
- Inference, not measured: that the client created the directories.
- Worktree-state check, on 2026-11-03: `find . -name
  .cc-writes -not -path './.git/*'`, run from the worktree root, lists only
  `./.claude/.cc-writes`.
- `DEFECTS.md` D36 records earlier occurrences, in the §11 gap batches.
  Whether any of the five is among them is not established.
- Relayed: repeated instructions have not prevented recurrence.

### K. Mechanical prevention of item J

*Governance.* Source: the owner's relay. **Follow-up** for a separate
workstream. Mechanical prevention of item J's pattern is not implemented
here, and no policy, hook, role or adapter changed in this filing.

## D17 leading dash diagnostic

*Diagnostic accuracy.* Source: the D17 grammar assessment, where this is
the D17 assessment's F7, not an F7 of any other document.
**Follow-up**, not repaired.

- Measured in that assessment, with a binary built from
  `d1001bbf60b8fbf666aa894e30c7506d39c2aff0`: `depmag impact -- -x
  corp.example/a` exits 2 with `depmag: "-x" looks like a flag but follows
  the arguments; flags must precede TARGET DIRECT_ROOT`. Go's flag package
  consumes the leading `--` as the end of the options, so `-x` is the first
  positional argument, not one that follows the others.
- Source: `fs.Parse(args[1:])` (`cmd/depmag/main.go:116` at
  `d1001bbf60b8fbf666aa894e30c7506d39c2aff0`) and the refusal of every
  positional argument that begins with `-`, "looks like a flag but follows
  the arguments" (`cmd/depmag/main.go:123–129` at
  `d1001bbf60b8fbf666aa894e30c7506d39c2aff0`).
- Disposition: **follow-up**. The diagnostic is unchanged, and
  `TestImpactAndWhoKeepTheirOptionHandling` (`cmd/depmag`) keeps the
  refusal as it is.

## D18's implementation, carried on 2026-11-05

Provenance. These items are findings of the reviews of D18's
implementation, relayed by the owner through the brief of 2026-11-05 that
directed this filing. Their IDs, the reviewers' verdicts and their mutant
and sweep results reach this file only through that relay; the review
reports were not consulted. Its **Source check** bullets are readings of
`1b743d383ff428942a68ee02d776feb3dd4d5fbe` by `git show` and `git grep`.

The IDs are the relay's, and are not the marks of the D52 section or of
*`who --all-paths`, carried on 2026-11-03*. Where the relay pairs two IDs,
as in `N1` / `NIT-1`, they are filed together; each keeps its own
provenance, and the pairing does not make them one original finding. The
items are titled by ID and are not numbered or lettered, so none is read as
an item of another section. Kinds, dispositions and evidence labels are
those of the sections above, with two descriptive kinds added here: *error
handling*, how production source handles an error; and *presentation*, how
a record or comment is laid out. No item is filed as a defect. The relay's
`CR-1` / `NEW-4`, `CR-2` / `NEW-3`, `NEW-1` and `PRES-1` were corrected in
`DEFECTS.md` D18 and D19 by the records task that filed this section, and
are not carried here.

### NEW-2: the "Checked:" explanation in impact's final branch

*Diagnostic accuracy*: the wording of a diagnostic message. Source: NEW-2.
**Follow-up**, at a later touch of `internal/report/impact.go`, which this
filing does not edit.

- Relayed: the explanation understates the work performed, because `r.Who`
  also scans package paths. The reviewers found that it makes no false
  claim.
- Source check: the text is part of the final branch's message, "Checked:
  this target's direct roots, the modules of every class it reaches,"
  (`internal/report/impact.go:455` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`), and the module check it
  names is `notExternalModule`'s call "r.Who(subject, model.SubjectModule)"
  (`:484` at `1b743d383ff428942a68ee02d776feb3dd4d5fbe`).
- Remaining: the explanation made to state what is checked. The wording is
  not decided here.

### N1 / NIT-1: the "collection does carry a module" branch

*Test hardening.* Sources: N1, NIT-1. **Follow-up.**

- Relayed: the branch was not reached in the reviewers' fixture sweeps.
  This does not establish that it is universally unreachable.
- Source check: the branch appends "The collection does carry a module %s,
  classified `%s`." (`internal/report/impact.go:468` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`). `git grep "does carry a
  module"` at that commit matches no `*_test.go` file, so no test pins it.
  Its comment says that a module reaching it "is not one the target
  reaches, or it would have been redirected above" (`:464–465` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`).
- Remaining: a fixture that reaches the branch, and a test that pins it, or
  an account of why none can.

### N2 / NIT-2: "the target as typed"

*Record* and *test comment.* Sources: N2, NIT-2. **Follow-up.**

- Relayed: "the target as typed" is imprecise as a description of the
  suggested command, because an absolute pattern can be rendered relative to
  the working directory.
- Source check: the phrase occurs in D18's *Implemented* paragraph, "the
  target as typed and the subject" (`docs/implementation/DEFECTS.md:1322` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`), and in the comment of
  `TestImpactRedirectsAReachableNonExternalModule`, "the target as typed"
  (`cmd/depmag/impactredirect_test.go:82` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`). The relay does not say which
  it concerns. `CommandTarget`'s comment says of a pattern "An absolute one
  is rendered relative to it, never kept" (`internal/collect/collect.go:1124`
  at `1b743d383ff428942a68ee02d776feb3dd4d5fbe`).
- Remaining: the description made exact. `CommandTarget`'s behaviour is
  kept; only the wording is carried.

### CR-4 / NIT-3: test modes and mixedlocal through run()

*Test hardening.* Sources: CR-4, NIT-3. **Follow-up.**

- Relayed: the printed-command crawl covers further test modes and
  `mixedlocal`, but the `run()`-level impact tests do not pin those cases.
  The exact `--module` argument vector is asserted in `byteorder`'s default
  context.
- Source check: `TestImpactRedirectsAReachableNonExternalModule` runs on
  `byteorder`, "fixtureDir(t, "byteorder")"
  (`cmd/depmag/impactredirect_test.go:88` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`); its three cases set no
  flags or `--cgo=0` and no `--tests` mode (`:99–104` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`); and it compares the recorded
  vector exactly, "slices.Equal(argv, want)" (`:150` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`). This is a fact about that
  test, not a claim that the cases are covered nowhere.
- Remaining: `run()`-level cases under the other test modes and on
  `mixedlocal`. Which are added is not decided here.

### NIT-4: an error notExternalModule does not report

*Error handling.* Source: NIT-4. **Observation**, carried for a later touch
of the code.

- Relayed: `notExternalModule` suppresses a non-subject error. The
  reviewers narrowed this to a possible broken-invariant case, not a
  demonstrated failure.
- Source check: `notExternalModule` returns a class only for a subject
  error of reason not-external and module kind, "se.Reason ==
  reach.SubjectNotExternal && se.Kind == model.SubjectModule"
  (`internal/report/impact.go:485` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`), and otherwise "return "",
  false" (`:488` at `1b743d383ff428942a68ee02d776feb3dd4d5fbe`), whatever
  the error was.
- Not established: any current observable defect.
- Remaining: whether such an error should be reported. Not decided here.

### CR-6: wrapping, and MILESTONE-0009's historical descriptions

*Presentation* and *record*. Source: CR-6. **Observation.**

- Relayed: some wrapping remains, and `MILESTONE-0009.md` retains
  historical descriptions of older assertions. The relay does not say which
  lines are wrapped.
- Source check: one such description, which may or may not be the one the
  reviewers meant, lists `TestImpactSaysWhatItCheckedForAnUnmatchedSubject`
  and `TestImpactDoesNotCallALocalOrFirstPartySubjectUnreachable` together
  as asserting "no unreachability"
  (`docs/implementation/MILESTONE-0009.md:395–398` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`); D18's *Implemented* paragraph
  records that the second test now expects the redirect for two of its
  subjects.
- `MILESTONE-0009.md` is not changed here, and its historical evidence is
  not rewritten.

### Presence versus reachability

*Test hardening.* Source: the relayed reviews. **Follow-up.**

- Relayed: a mutant that decides the module reading by its presence in the
  collection, rather than by reachability, survives the suite. The
  reviewers found no collected but unreachable module in their sweeps, and
  inferred from how the collection is built that the mutant may be
  equivalent; equivalence was not proved. No separating fixture was added.
- Source check: `notExternalModule`'s comment says membership is decided by
  reachability, "never by a module merely being in the build list"
  (`internal/report/impact.go:479–480` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`).
- Inference, not measured: a fixture that separated the mutant would also
  reach the branch carried under `N1` / `NIT-1`.
- Remaining: a separating fixture, or a proof that none exists.

## The release candidates rel1 and rel2, carried on 2026-12-21

*Source and limit.* The owner's brief of 2026-12-21 for the candidate rel3
names four pure nits from the reviews of rel1 and rel2 and carries them,
unchanged, to after the release. The reviews were not committed and were
not consulted in filing this, and no commit message lists their
non-blocking findings. **This section holds six items: the four that brief
names and the two the owner added, below. It is not established that they
are every non-blocking item deferred from rel1 and rel2.** *Corrected
2026-12-21, rel3's final review, N2:* it said it held "only the four items
that brief names". Each is a **follow-up**, carried to after the
release by the owner's decision, and not repaired. On 2026-12-21 the owner
accepted this list as bounded, with these limits stated, and added the two
actionable items at the end of it, relayed.

- **D14's "That" nit.** *Record.* A sentence of `DEFECTS.md` D14 opening
  with "That". Source check, 2026-12-21: D14's closing paragraph has the
  sentence "The JSON document is as §8 states. That is what" followed by
  its continuation (`DEFECTS.md`, under D14); whether this is the sentence
  the review meant is not established here.
- **An ADR-0012 annotation.** *Authority presentation.* Named by the brief
  only; its content was not available to this filing.
- **D21's citation backlog.** *Citation.* `DEFECTS.md` D21 records that the
  citation check is enforced on five files and that the rest of `docs/`
  carries a backlog. Source check, 2026-12-21: `enforced` in
  `internal/docs/citations_test.go` lists five files at `dfd94df`. Carried
  with it, by the owner's decision of 2026-12-21: ADR-0007's unpinned
  citations of the README's line on "`who` accepts `--module`"
  (`README.md:8` at `2111d8d`), at its lines 1062 and 1080, named the line its
  implementation changed; the README's status lines added in the candidate
  rel3 moved "`who` accepts `--module`" (`README.md:12` at `996b44b`) to line
  12. Measured by rel3's code re-review; ADR-0007 is Accepted and not edited.
  *Closed 2026-12-28:* D21, and its follow-up that proposed to enforce this
  file, as not planned, by the owner's decision. D21 gives the reason. ADR-0007's
  citations stay as described here.
- **A specification sentence for D53.** *Authority presentation.* The
  refusal of a workspace analysis that needs a write to the workspace's
  checksum file (`DEFECTS.md` D53) has no sentence in the specification.
  Source check, 2026-12-21: `spec/depmag_spec.md` at `dfd94df` contains
  neither "checksum" nor "go.work.sum".
- **An invalid byte in a `GOFLAGS` build tag recorded as U+FFFD.** *Relayed*,
  from the owner's decision of 2026-12-21 on rel3's reviews. A tag holding
  a byte that is not valid UTF-8 is recorded with U+FFFD in its place,
  because `go env -json` prints the byte so. *Observed*, relayed: two
  reviews in rel2's third repair round, at tip `c550a16`, found
  `-tags=a\xffb` admitted and recorded as `a�b`. Only a build tag was
  observed; entries passed through to the Go command are a separate,
  unmeasured item under rel3 below. *Title corrected 2026-12-21, rel3's
  final review, N3:* it said "a `GOFLAGS` value". rel3's semantic re-review
  did not examine whether this fits §9.4's sentence that a value such as a build
  tag "is shown with its bytes unchanged".
- **No vendor-guard tests for symbolic links and letter case.** *Test
  hardening.* *Relayed*, as above. *Noted 2026-12-22:* it came from rel3's
  reviews, not from those of rel1 or rel2, and stands here because the owner
  added it to this list. §2.2.1 says the vendor guard compares entries "links not
  resolved and letter case kept". rel3's code and fixture reviews measured
  that a mutant resolving links and a mutant folding case each pass every
  test in `internal/collect`; `DEFECTS.md` D44 records a by-hand measurement
  of both spellings.

## The release candidate rel3, carried on 2026-12-21

*Source.* The non-blocking findings of rel3's code, fixture and semantic
reviews and re-reviews, of `2111d8d..f5a1947` and of the repairs after it.
That range is what those reviews examined. The rebase that followed left
`f5a1947` off the branch: it is not an ancestor of `main`, checked on
2026-12-21 with `git merge-base --is-ancestor f5a1947 main`. rel3's final
edits were reviewed at `996b44b`; that review's items are at the end of
this section.
The reviews were not committed. Each is a **follow-up**, carried to after
the release by the owner's decision of 2026-12-21, and not repaired. Items
named above, and those the owner's final pass of 2026-12-21 repaired, are
not repeated.

- *Citation.* `CORPUS-COLLECTION.md`'s citations `spec/depmag_spec.md:3312–3314`
  and `:3310–3312` are stale in the same way as the two pinned at `e025f2f`.
- *Record.* Wording in rel3's own corrections: `CORPUS-COLLECTION.md`'s
  "the last commit to change this file" is no longer true of its own
  section; MILESTONE-0010's "the parenthesis is no longer true" overstates,
  since one of its three claims became untrue; and this file's D14 item
  places the sentence in D14's closing paragraph, where it is in the
  paragraph before it.
- *Record.* `FIRST-RELEASE-SCOPE.md`: decision 1 and two *Unresolved
  questions* items read as open where they stand, with their answers in
  *Notes of 2026-12-21* and no pointer to them; rows 1 and 13 refer to
  "decision 1's dated note" and to *Unresolved questions* for the answers.
- *Test comment.* `cmd/depmag/main_test.go`'s comment that the rider "stays
  unpinned, as PENDING-DECISIONS O7 leaves it" contradicts O7's correction
  of 2026-12-21.
- *Code comment.* `internal/report/surface.go` quotes §7.2 as "Only LOST sets
  are pairwise disjoint", a sentence the specification no longer contains.
- *Test hardening.* The vendor guard's cleaning case has no mirror: nothing
  fails a guard that also refuses an uncleaned spelling such as
  `vendor/../extra.txt`. rel3's new refusal cases do not assert that no
  package was loaded; the earlier cases of the same test do.
- *Presentation, release notes.* "Refuses one that disagrees with a DepMag
  flag": only `-tags` has a DepMag flag, and `-mod` is refused against
  vendor detection. "A release that changes one says so in its notes" goes
  beyond the owner's 0.x wording.
- *Presentation, manual.* The producer line's pattern shows the revision as
  always present; mode `mod` is listed though DepMag resolves only readonly
  and vendor; "everything else external is indirect" leaves out ownerless
  packages; §2.1's "pure" `go.work` qualifier is missing; the ownership
  diagram does not show §4.3's refusal of a target-owning module asserted
  external; the `impact` question is a paraphrase in quotation marks; §6.4's
  mixed ambiguous case is not described; "DepMag never modifies your
  repository" is unqualified; and the hand-written `.depmag.json` example
  falls under "every example was printed by a DepMag binary".
- *Presentation, architecture.* Configuration discovery's "more than one is
  a conflict" counts candidates where the code counts accepted files, and
  omits `--config`; step 9 cites ADR-0011 and ADR-0012 but not ADR-0013;
  the flow draws failure edges from five steps only; and the list of
  packages handling machine-local paths leaves out `internal/buildctx`.

*rel3's final review.* The fresh review of rel3's final edits at
`996b44bc11fe0342c83153e4d2399087efc1056b`, relayed from rel3's final
report; N1 to N6 non-blocking, none repaired before the release. N1 to
N3 are applied in this file on 2026-12-21, in the rel1 and rel2 section and
in this section's source paragraph. N4 to N6 are relayed summaries, each a
**follow-up**, not repaired:

- *N4.* *Record.* Item kinds outside this file's list.
- *N5.* *Citation.* The note on the README's line 8, under D21's citation
  backlog above, lacks its "at `<commit>`" pins. *2026-12-22:* pinned there.
- *N6.* *Record.* A shortened quotation of the manual.

From the same review, outside N1 to N6, and kept apart from the observed
build-tag substitution above:

- *Record.* An inference, unmeasured: entries DepMag passes through to the Go
  command may reach it with U+FFFD in place of a byte that is not valid UTF-8,
  as a build tag is recorded. A **follow-up**, not repaired. Whether the
  review called it non-blocking was not recorded. *Corrected 2026-12-22:* this
  section's opening extended "non-blocking" to it.
