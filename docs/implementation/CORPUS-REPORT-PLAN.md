# Corpus report — replacement plan (§14 results from the archived ownership collection)

**Status: plan only, 2026-10-17, corrected the same day on the owner's
brief (analysis root; the 24.99% band case; the six choices of §9 decided).
Nothing here is implemented.** This record
fixes the verification boundary and the carry-forward table for the
replacement of the unaccepted `candidate/corpus-report` branch. Implementation
begins only after the owner confirms this plan. Every test named below is
planned, not written; every table and command described below is what the
implementation will produce, not what exists.

The retained reference is `candidate/corpus-report` at tip
`e6793a69fbdeb39e30c076031ba62abf1db6937e`, unaccepted and not merged. It was
read with `git show` and `git diff`; calculations and tests from it are reused
selectively where this plan says so, which is not integration of that branch.

## 1. Authority and invariants

Product authority is `spec/depmag_spec.md` §14 and Accepted ADR-0005
(`docs/decisions/ADR-0005-corpus-sample-unit.md`). The invariants the
implementation must preserve, each with its source:

- **One observation per target** (`spec/depmag_spec.md:3080`, "One
  observation per target."), and **the repository is the sampling unit** for
  prevalence and continuation claims: "one data point per repository,
  whatever its target count, and only where it retains an admitted target"
  (`spec/depmag_spec.md:3119–3121`). "Preflight-passing patterns and admitted
  observations are counted separately and reported side by side"
  (`spec/depmag_spec.md:3122–3123`).
- **Admission**: "no confirmatory observation is admitted with
  `ownership_complete == false`" (`spec/depmag_spec.md:3107–3108`). **Registered
  identity**: "An observation is admissible only where its `target`, its
  `effective_context` and its `first_party_modules` each equal what the
  registration fixed. `matched_packages` is not registered and is not
  compared." (`spec/depmag_spec.md:3158–3161`).
- **Class D runs with configuration active**: "analyze documented application
  targets per component, with ownership configuration active"
  (`spec/depmag_spec.md:2990`).
- **Co-ownership** is retention through another root only: "Only the first
  counts as co-ownership" (`spec/depmag_spec.md:2923`).
- **Rates and bands**: "A repository's rate is the pooled ratio over its
  admitted targets" (`spec/depmag_spec.md:2971`); a zero-root repository
  "remains listed as admitted with rate `N/A`; it is excluded from the rate
  median's denominator and is never scored 0%" (`:2974–2975`); "The band is
  read off the median per-repository rate over admitted application
  repositories with a defined rate, and that denominator is reported with the
  figure" (`:2965–2967`); "Pooled and median disagreeing is itself a finding"
  (`:2954`). Bands: `< 10%` rare, `10% – 25%` inconclusive, `> 25%` common
  (`:2959–2961`); both boundaries belong to the inconclusive band.
- **Sensitivity**: "leave-one-repository-out within each figure's eligible
  stratum. Where fewer than four repositories have the quantity defined, the
  check reports `N/A` with the stratum's size" (`spec/depmag_spec.md:2977–2979`).
- **Strata and denominators**: class C "reported apart from application
  targets"; "Each application prevalence rate and each §14.6 criterion states
  its own denominator"; "Groups smaller than four repositories are
  descriptive. The origin pool … is not an outcome stratum"
  (`spec/depmag_spec.md:3125–3130`).
- **§14.5 ratio** `aggregate / target` (`spec/depmag_spec.md:3170`), "a
  surface statistic, not the §14.6 test of changed attribution" (`:3174–3175`);
  the aggregate "is a diagnostic, not an admitted observation" (`:3186`);
  incomplete aggregate ownership makes "the aggregate's ratios … `N/A` and
  excluded from their reported denominator, with the exclusion disclosed; its
  §14.6 comparison is unscored"; "A target with zero external package surface
  has ratio `N/A`. If the aggregate has zero external package surface, all its
  ratios are `N/A` and the repository has no §14.5 ratio summary"
  (`:3189–3193`). Cert-manager "is the explicit exception … its aggregate ratio
  and §14.6 target-scoping comparison are undefined. Disclose its exclusion
  from both denominators and do not count it as unchanged" (`:3204–3209`).
- **§14.6 target scoping**: "A target counts as changed if either relation has
  a (root, package) pair the other lacks; a repository counts if at least one
  of its admitted targets does" (`spec/depmag_spec.md:3233–3235`); "A
  comparison is unscored if either document has incomplete ownership or the
  aggregate has a root with non-empty `S_X^local`" (`:3237–3238`); "Where an
  aggregate cannot be obtained or the comparison cannot be scored, name the
  repository and exclude it from this criterion's denominator, never counting
  it as unchanged" (`:3241–3244`). The checker's refusals "make no comparison;
  they do not produce a negative result" (`:3251–3252`).
- **ADR-0005**: "The boolean is not the ratio" and "an N/A ratio does not make
  it N/A" (`docs/decisions/ADR-0005-corpus-sample-unit.md:#`); the checker's
  output record and exit statuses are fixed under *Implementation notes*
  there (`0, unchanged … 1, changed … 3, unscored … 2: no comparison was made`),
  and the ADR "does not say what share of repositories makes a §14.6
  criterion 'common'".
- **Governance**: "Counts may summarize sets but never substitute for checking
  their membership" (`GOVERNANCE.md:170`); "Never update a golden file or
  fixture expectation merely to make a failing test pass" (`GOVERNANCE.md:93–95`).

This is implementation-only work: it changes no normative behaviour, proposes
no ADR, and leaves every normative question it meets to the owner (§9).

## 2. What exists on `main`, determined before porting anything

Measured with `git ls-tree main` and `git diff --stat main e6793a69` on
2026-10-17, from this worktree at `09bfd0ffa32431d9c381cb6374277794c3d75a56`,
which is also `main`'s tip and the archive's tools commit:

| Record or file | On `main` | On `e6793a69` | Disposition here |
|---|---|---|---|
| `docs/implementation/CORPUS-RESULTS.md` | absent | 918 lines, with block anchors | written anew; generated blocks plus authored provenance |
| `docs/implementation/corpus-data/` (14 TSVs, `tables.md`) | absent | present | regenerated by the new command; see §6 for regression |
| `docs/implementation/CORPUS-COLLECTION.md` | present, 733 lines, ends with the coverage round-2 section | +165 lines: "Ownership collection — owner run, 2026-10-16" | a new provenance section appended; the 733 lines above it untouched; preflight and coverage records not reopened |
| `internal/corpusreport/` | absent | 23 files, 24,000+ lines including `conditions.json` | written anew, smaller; see §4 |
| `internal/docs/citations_test.go` | present; enforced list has four records | adds `CORPUS-RESULTS.md` to `enforced` and to `TestTheEnforcedSetIsWhatItClaims` | the one permitted addition outside the package and records; brings the enforced-record obligations: at least one specification citation and one file citation in `CORPUS-RESULTS.md` |
| `docs/implementation/DEFECTS.md`, `docs/decisions/PENDING-DECISIONS.md` | present | unchanged by the retained branch | untouched |
| `internal/corpusownership/manifest.json` | present, 20 repositories, 48 targets | unchanged | read as the registration's machine form (§4.1) |

## 3. Evidence, verified before planning

| Item | Value | How it was checked on 2026-10-17 |
|---|---|---|
| Archive | `ownership-20261016T164700Z.tar.gz`, member `runs/` of the owner's collection directory (`COLLECT_ROOT` as `CORPUS-COLLECTION.md` names it) | present, mode read-only |
| Expected SHA-256 | `0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4` | `shasum -a 256` over the file gives it; the sidecar `ownership-20261016T164700Z.tar.gz.sha256` states the same |
| Member count and layout | 1,237 members: one top directory `ownership/`, under it `sessions/` (269 members), `attempts/` (489), `aggregates/` (182), `comparisons/` (259), `configs/` (37); 96 `attempt.json` members | `tar -tzf`, read-only, nothing extracted |
| Tools commit | `09bfd0ffa32431d9c381cb6374277794c3d75a56` | relayed by the retained record; the implementation verifies it against every archived tool identity (§4.2) |

No collection and no corpus analysis is run. The archive and the evidence
store stay read-only; the implementation reads the whole archive file once
to verify its digest and, only if it matches, reads its members in a second
pass, and extracts nothing. If at implementation time the digest differs from the
expected value, the work stops with a blocking ACQUISITION finding; the
expected hash is not replaced and the archive is not repacked.

## 4. Verification boundary

The implementation's job is bounded: read the authenticated archive, validate
the inputs the calculations need, compute the agreed statistics, and generate
the report. It does not verify everything it could; it does not limit what a
reviewer may find. A defect affecting the stated results is in scope however
it is discovered. It classifies no English sentences.

### 4.1 What it reads

From the archive, by archive-relative member path, never by extraction:

- `sessions/<name>/session.json`, `session-end.json`, `manifest.json`,
  `runner.bin` (digest only), `tools/depmag`, `tools/scopecheck` (digests
  only) with their `.identity.json`; the admission session's `admission.json`
  and `admission.tsv`; the comparison session's `comparisons.json`.
- `attempts/<target>/<n>/attempt.json`, `command.json`, `exit`, `stdout` (the
  `surface` document) and `stderr`; the same five under
  `aggregates/<repository>/<n>/`.
- `comparisons/<target>/<n>/comparison.json`, `exit`, `stdout`, `stderr`.
- `configs/<sha256>/config.json`, `evidence.json`, `record.json`.

From the repository: the committed `internal/corpusownership/manifest.json`,
which `main` already holds to the records row for row
(`TestManifestMatchesCollectionRecord`, `TestManifestMatchesRegistration`,
`TestManifestAggregates` in `internal/corpusownership/records_test.go`,
comparing working directory, pattern, expected module set, class, pin,
effective context and aggregate command); and the collection record's target
table, read only for row numbers, repositories and dispositions, so that the
rows the manifest lacks (the `DROPPED (unbuildable)` row 22) are listed with
their disposition. *Decided by the owner (§9, Q1):* registration identity
is read from the committed manifest, and the command verifies that its digest
equals the manifest every archived session ran from (§4.2, check 1). The
existing automated fidelity tests in `internal/corpusownership`, which hold
the manifest to the registration and the collection record, are preserved
unchanged; that agreement stays automated and is not downgraded to a one-time
manual observation, and no second registration parser is introduced. The
retained branch's restated parser (`records.go`, 333 lines) is not reused.

Every record is decoded strictly: field names written out, unknown fields
refused, exactly one JSON value, so that a renamed field fails rather than
reading as zero. The field names are held to the runner's `json` tags and to
§8's document schema by test, as the retained branch did
(`TestRunnerFieldNamesMatchTheRunner`, `TestDocumentFieldNamesAreTheSpecifications`;
reused).

### 4.2 What it validates

Each check is a named predicate with a named condition; a failed check is a
finding, reported with its subject and never repaired. The verified surface
is exactly this list.

1. **Evidence identity.** The archive's SHA-256 equals the expected value, or
   nothing is written (exit 2); the digest is verified over the whole file
   before any member is read. Every member is a regular file or directory
   under one top directory, with no absolute or parent path, no empty or
   self element, no control byte in its name and no duplicate, and no name
   is both a file and a directory, in either order. Every decoded member is
   UTF-8; each JSON record names every key exactly as its field is spelt and
   no key twice.
   Every session's `manifest.json` hashes to its `session.json`'s
   `manifest_sha256`, is `embedded`, and equals the committed manifest's
   SHA-256. Every session's `runner.bin` hashes to its recorded digest and
   names the tools commit with `vcs_modified=false`; every archived `depmag`
   and `scopecheck` likewise, by bytes and by identity file; the stage's
   required tool is present. The named admission and comparison sessions are
   the archive's only ones of their stage. The digests of runner, depmag,
   scopecheck and manifest are emitted by the command, not measured by hand.
2. **Registered target membership.** The admission session's manifest holds
   exactly the target table's accepted rows, each row's repository, working
   directory, pattern, expected module set and `go.mod` location equal to the
   committed manifest's; the collection record's dropped rows are absent from
   it; `admission.json` has one entry per manifest target and no other, and
   `admission.tsv` agrees with it row for row. A manifest whose targets do
   not correspond one to one with record rows of the same repository leaves
   a target that no membership row can account, and is refused, exit 2,
   naming the row. The reporting sample is read from the record's
   disposition and the manifest alone, never from the accounting: a dropped
   row outside the manifest is outside it, its stray admission records
   findings; a dropped row the manifest includes is an integrity finding in
   the sample. An accepted row the manifest lacks has its admission
   undetermined, whatever stray `admission.json` or `admission.tsv` records
   claim, and the conflicting evidence is retained and reported.
   *Provenance of the preceding sentence alone: a reporting direction
   relayed through the owner's session brief dated 2026-10-22 and received
   2026-10-22; not a committed record of the owner's own words, and not a
   specification amendment or an ADR.* What follows is the implementation,
   with the repairs its reviews asked for. Such a row is an integrity
   finding in the sample, accounted `admission undetermined: the manifest
   lacks it`; its admission records are stray, findings kept and reported,
   each finding disclosing what its records claim, by file and attempt, and
   establish neither admission nor rejection; a comparison disposition for a
   target the manifest lacks is a finding disclosing what it claims, and no
   comparison status of the row's. Only the manifest's targets' attempts
   are read and inventoried (check 3), so a row the manifest does not hold
   counts no unreadable attempt and names no latest attempt, its `readable`
   false where the store holds a stray attempt; the zero does not say that
   no stray attempt exists. Readable, such a row counts no attempt. Read
   back without the archive, membership's
   sample cells are held to the committed collection record and manifest
   (check 12). An unreadable attempt is check 4's, for any admission
   state.
3. **Store layout.** Under `attempts/`, `aggregates/` and `comparisons/` every
   subject is a manifest target or repository and every entry under a subject
   is a numbered record directory as the runner names it (`%03d`, from 1); any
   other name — malformed, non-canonical, aliased — is a finding and is never
   read as the number it might mean. Every other member and every
   directory is where the runner writes one; anything else is a finding and
   is never read. Every `attempt.json` names its own
   directory's id, kind and subject; one that contradicts its directory is a
   finding, and nothing is computed from it or around it (§5, F4).
4. **Attempt accounting.** Every attempt in the store, target and aggregate,
   admitted or not, is listed with its purpose; the purposes are the runner's
   three, `initial`, `rerun`, `configured`, and any other value is a finding
   carrying it verbatim, its table cell `other`; per subject the purpose
   counts sum to the attempt count; each
   attempt's `previous_attempts` lists exactly the store's earlier numbered
   records of its subject; each attempt names an archived session and that
   session's archived `depmag`, whose bytes hash to the attempt's recorded
   identity; checkout at the pin and clean before and after; Rook's disposable
   copy verified; the `exit` file agrees with `attempt.json`.
5. **Admission.** Each target's admission is assessed from all its
   admission.json entries and admission.tsv rows, two facts kept apart.
   Whether the runner admitted it: admitted where every record gives
   eligible; not admitted where each gives a status the runner writes and
   none is eligible; undetermined where the target is an accepted row the
   manifest lacks, whatever records name it (check 2), where there is no
   admission.json entry, a record gives a status the runner does not write (the raw status is an
   `admission-status` finding; an internal state never reads it), or the
   records disagree on eligibility, either way, with no file, first or last
   entry preferred. Which attempt it admitted, the admission selection, for
   an admitted target only: one admission.json entry naming one of its own
   attempts, archived; one admission.tsv row naming it alike (a repeated row,
   identical or not, withdraws the selection and no later row restores it);
   the store's latest, its numerically greatest (1000 after 999), with the
   earlier ones listed. Only a validated
   selection gives an admitted attempt, and everything that reads one reads
   it from there. An admitted target without one stays admitted and in the
   accounting and supplies no measurement or configuration use. An
   undetermined target is counted in no admitted figure: its repository's
   rate is unavailable and its configuration presence unknown with it named;
   its boolean is unscored with it named unless another admitted target's
   validated comparison is changed; a repository whose only targets are
   undetermined is in no stratum and is named beside each of its registered
   population's and in every criterion's exclusions. The assessment,
   selections, populations and figures do not depend on the order of
   entries or rows; the order of one target's findings in `findings.tsv` can
   follow the input's. A finding affects only the target it concerns and what
   depends on it. For an established non-admission, whether its records agree
   on the reason or give different ones, whatever the target's
   readability: the store holds no checker record, however many
   dispositions it has; a disposition exists, one finding where none does,
   and none is read where there are several (check 11); and the one
   disposition is the comparison session's record of no comparison,
   naming no checker record, no scopecheck exit and no warning, under
   a status that session's fresh assessment can give (one the runner writes
   other than eligible and `final_exclusion`, which only the owner's
   exclusions set), with that status's outcome and the runner's ratio. The
   comparison session genuinely reassesses admission, and another
   recognised reason than the admission records give, one other than
   eligible, is disclosed as information and is no finding. *Provenance of
   the preceding sentence alone: a reporting direction relayed through the
   owner's session brief dated 2026-10-22, on the terms of check 2's.* The
   implementation discloses it in `comparison_admission` and the counts, as
   no vote on this assessment, and reports a contradiction against the
   comparison.
   Each admitted entry read its target's latest attempt and listed the
   earlier ones; its observation equals what the document gives,
   field for field (target, ownership, external packages and modules, direct
   roots, configuration presence and digest, declared and applied rules,
   per-module assertion provenance, roots retaining via local, repository,
   section, kind, context). A target not admitted is accounted as such, with
   the runner's `not_compared` disposition and no checker record.
6. **Registered identity, re-checked by the command.** For every admitted
   document: `target` equals the registered pattern rendered from its
   analysis root, which follows the accepted runner's `analysisRoot`
   (`internal/corpusownership/manifest.go:245–253`): the registered workspace
   root where a workspace is in effect (`if len(ctx.Workspace) > 0 { return
   ".", nil }`), and otherwise the main module's root, the directory of the
   target's one registered `go.mod` (`return path.Dir(gomod[0]), nil`), which
   is not necessarily the working directory; `effective_context` equals the manifest's registered
   context key by key with no key beyond schema version 1's;
   `first_party_modules` equals the registered expected set.
7. **Ownership completeness.** Every admitted document has
   `ownership_complete == true`; a false value is a finding and the target is
   not counted (§14.1, §14.4).
8. **Configuration identity and use.** For every configured attempt: the
   attempt's `config` digest names an archived `configs/<digest>/config.json`
   whose bytes hash to that digest; the document's `config.digest` equals it;
   the document's `declared_rules` are the rules parsed from those bytes in
   §8's canonical order; `ownership_assertions` is that list as strings; the
   attempt's recorded `config_digest_check` is the runner's pass value;
   applied and unmatched rules partition the declared ones, by rule
   identity and multiplicity, never by count. For every
   unconfigured attempt: no configuration in the document and an empty
   assertion list. A configuration present under `configs/` is evidence of
   nothing until an attempt names it.
9. **Class D, by membership.** The class D repositories are listed by name
   from the manifest's class letters, not counted. For each admitted target
   of a class D repository, checked beside check 8's mount checks and before
   any surface check can leave the target early, the admitted attempt is
   configured under check 8, each target, and each whose admission is
   undetermined, with its result (met, not met, or not established wherever
   its admission or its configuration use is not established),
   and the generated block names the target with the digest its run used. No
   check assumes one configuration per repository: configurations are
   recorded per target, and a repository whose targets used different digests
   is reported as such.
10. **Aggregates.** For each application repository with a registered
    aggregate command: the aggregate attempt paired with each of its targets
    is the latest aggregate attempt under that target's configuration; its
    document's `target` is the registered command rendered from the same
    analysis root rule as check 6, the runner's `analysisRoot`: the
    registered workspace root where a workspace is in effect, otherwise the
    main module's root; its context is the registered one; its `first_party_modules` is the
    union of its targets' expected sets; its `ownership_complete` and roots
    retaining via local are recorded beside its figures. Class C repositories
    and the §14.5 exception have no aggregate attempt; an exception given to
    any other repository is refused by the registration table's own row
    check before anything is written, so it is not a finding here. The set of
    repositories with an available aggregate is listed by name.
11. **Checker runs.** `comparisons.json` holds one disposition per admitted
    target; a target given several has none selected, whatever their order
    or number, a finding on that comparison alone (`comparison-dup`) that
    discloses each one's admission and outcome, and nothing else is read
    from any of them: an admitted target's outcome is the one it has with no
    disposition, `unauthenticated` only where its class, surface and
    aggregate would have had a checker run read; the store holds exactly one checker record for each target the
    dispositions name a record for and none for any other. For each run: the
    program is the comparison session's archived `scopecheck`; its two inputs
    are the admitted target document and the paired aggregate document; the
    exit status, the output's last line and both records of the outcome
    agree; standard error is exactly the warnings the two documents give, a
    toolchain difference (§14.6), and the recorded warnings are those lines;
    a warning is disclosed, as a JSON array, only as the checker printed
    it on an authenticated record; standard output is, byte for byte, the
    record ADR-0005 fixes, recomputed from the two archived documents (header
    lines, the pairs present only on each side, the verdict); the recorded
    ratio equals the one the two documents give. A refusal (exit 2, no
    output, a standard error of `scopecheck`'s own non-warning diagnostics,
    recorded as `refused: …`) and a recorded checker failure are each an
    authenticated record of no comparison. Which of the three a run is
    follows from its exit status, output and standard error as the accepted
    runner classifies it (`internal/corpusownership/compare.go`), and both
    recorded outcomes are held to that classification: a verdict exit with
    another last line is a checker failure, recorded by the runner as
    `checker_failure: exit N ` and the start error, which is empty for a
    process that exited with a status. Exit -1 is Go's for a process a signal
    terminated, with no start error, and the runner's for one that could not
    be started, with one; after `exit -1 ` either is its record, and the
    record does not say which happened. A target with no validated admission selection has
    no admitted attempt to hold its run to, and its run is not read. A class C target has
    `not_applicable` and no record; cert-manager's targets `undefined` and no
    record; anything else unexplained is a finding.
12. **Column contract of the committed tables.** Every base table has a
    declared schema: each column typed (count; optional count whose presence
    the row's other cells decide; enumeration of listed values; identifier
    pattern; boolean; digest; free text only where a runner string is
    carried verbatim and nothing is computed from it: a session's flags,
    result and error, an attempt's reason, a configuration's authority text,
    a finding's subject and detail); the absent value `-` is admitted only
    where the schema says, and never a numerical placeholder; each table's
    cross-cell invariants hold, and the tables' references to one another
    hold (`crossReferences`), among them: every target attempt
    `attempts.tsv` lists is of a target of the manifest; a target of the
    manifest's unreadable attempts and readability are its attempts' in
    `attempts.tsv`, a target with no attempt readable; a readable row's
    attempts and its counts by purpose, `configured_first` and
    `configured_reruns` among them, are its target attempts' there,
    configured first meaning that its numerically first attempt is
    configured, so that a readable row the manifest does not hold counts
    none, and an unreadable row's are absent; a target of the manifest
    accounted `unreadable: attempt … (see findings)`, the one accounting in
    the column's closed vocabulary that names unreadable attempts, names
    exactly the attempts `attempts.tsv` lists unreadable of it, in numeric
    order; membership's latest
    attempt is `attempts.tsv`'s numerically greatest target attempt of its
    subject, named where the target has an attempt and the inventory lists
    every one readable; a row the manifest does not hold counts no
    unreadable attempt and names no latest attempt; an accepted row the
    manifest lacks is undetermined and accounted so, and no row the
    manifest does not hold carries a comparison status; an authenticated
    comparison, a verdict or an authenticated record of no comparison, was
    made under eligible; the derivation reads only rows that passed. `-check` and the generate path also hold
    membership's sample cells to the committed collection record and the
    committed manifest, read by the strict reader, and `archive.tsv`'s
    manifest digest to that manifest's (`sampleAgainstRecords`). Without
    the archive, `-check` then regenerates the derived tables and every
    generated block from the committed base tables and compares them with
    the committed ones, so that they follow from those tables under these
    contracts and references. That is all it checks: a cell that no
    cross-cell invariant, reference or record binds is held to its column
    type alone, as `checker_records` is; the cause a `not counted: …`
    accounting gives is held only to the causes the vocabulary admits, not
    reconstructed from the evidence; a count the generate path
    computed from the archived records is, read back without the archive,
    held only to the committed tables a reference names, not recomputed
    from those records; the inventory is itself a committed table, and
    tables edited consistently with one another and with the records pass.
    Only the archive check, which regenerates the base tables from the
    authenticated archive and compares them, checks the tables against it.
    *Provenance: which of membership's attempt cells are held to the
    inventory (the attempts, the counts by purpose, the unreadable
    accounting's attempts, and a readable row the manifest does not hold
    having none), and that the checks and their limits are stated here in
    place of a general statement of consistency, follow a scope direction
    relayed through the owner's session brief dated 2026-10-23; not a
    committed record of the owner's own words, and not a specification
    amendment or an ADR. The references' definitions are the
    implementation's.* The vocabulary has no
    `not counted: unreadable attempt …`, a form the generator never wrote:
    it accounts a target with an unreadable attempt `unreadable: …` before
    it renders any cause. *Provenance: that form's removal follows a
    direction relayed through the owner's session brief dated 2026-10-23
    and received 2026-10-23; not a committed record of the owner's own
    words, and not a specification amendment or an ADR.*
    Every cell is encoded the same way, a backslash, tab, newline and
    carriage return escaped, so that free text is kept whole. A table that
    breaks the contract is refused, exit 2, naming the column and row. The
    generate path reads its own tables back from their encoded bytes through
    the same contract before writing anything.

Every check runs before any calculation's inputs are selected. A finding
makes the evidence its check is about not an input, and through it exactly
the calculations that read that evidence: a target's surface depends on its
admission, its admitted attempt, the session that ran it and the
configuration it mounted; its comparison depends on that surface, the
aggregate paired under its configuration, the comparison session and its own
checker record; an aggregate depends on its own checks, its attempt, its
session and its configuration. A comparison's finding takes out that
comparison alone; an aggregate's, the comparisons paired with it under that
configuration; a finding on a session or configuration nothing depends on
takes out nothing. Findings about what is never read, and statistical
findings, invalidate nothing. A target the runner admitted stays in the
accounting, its comparison `not_validated`, with the cause named, when its
surface is not an input. A target's configuration use is established only
on positive evidence: check 8's mount checks run on its admitted attempt
and document before and apart from the surface checks, and find nothing,
and nothing is found against what the use depends on; otherwise the use is
unknown and the repository is in neither presence group. What the use
depends on is listed, not discovered: the validated admission selection
(check 5), the admission and admission session as a whole, the admitted
attempt and its session, the mounted configuration and its configure
session, and the four mount checks; the observation's own checks, and
admission.tsv's cells restating it, are not among them.

Not verified here, and stated so in the report: that the registration's
module scope is what the aggregate wildcard listed (§14.5's coverage check is
the owner-run record in `CORPUS-COLLECTION.md`); that the runner's gates
G1–G9 ran correctly, beyond what checks 4–8 re-derive; anything about the
twenty repositories beyond their archived documents.

### 4.3 What it calculates

From validated inputs only, exact arithmetic (`math/big.Rat`), rounded only
where printed:

- **Per target**: external packages (§8.4's count, the distinct packages of
  the rows' `reachable_packages` plus `ownerless_external_packages`),
  external modules, direct roots; retention classes per root — *through
  another root* (another root's `reachable_packages` hold a package of the
  root's module), *only via a local boundary* (with ownership complete, the
  root's own `retained_via_local` holds a package of its module and no other
  root's reach does), *not retained* — by the equivalence in the retained
  branch's `retention.go` (reused with its proof, and held to the analyzer's
  own `RootStillReachable` and `RootOwnersAfter` on `internal/collect`'s
  fixture matrix by a reused test); the §14.6 verdict read from the checker's
  exit status; the §14.5 ratio with its N/A cases taken in this precedence:
  incomplete aggregate, zero aggregate surface, zero target surface. §14.5
  states the last two in the other order; the precedence decides only which
  reason is printed.
- **Per repository**, over every target the runner admitted: admitted,
  validated and preflight-passing counts side by side; zero-root targets; Σ
  roots, Σ co-owned, Σ retained only via local over the validated targets;
  the rate as the pooled ratio over its admitted targets, `N/A` with no root,
  and unavailable, naming the targets, where an admitted target is not
  validated; the target-scoping boolean (changed where at least one validated
  comparison is changed; unchanged only where every admitted target has a
  validated comparison scored unchanged; otherwise unscored, naming each
  admitted target without one and what it lacks, never unchanged; undefined
  for the §14.5 exception; not applicable for class C); a repository with
  configured and unconfigured admitted targets is mixed, one observation,
  in neither homogeneous part; the defined and undefined ratio counts with
  reasons; the
  **descriptive** median and range of its defined ratios, with the middle
  observation or observations named.
- **Per stratum** — the application set; each class; each composition row;
  the configured and the unconfigured application sets; each mixed stratum's
  configured and unconfigured parts; the mixed and the unknown application
  repositories, each a combined-reading diagnostic and not a separated
  group; class C apart: members; the repositories of the registered
  population whose only targets' admission is undetermined, named beside it
  and counted in none; beside each denominator, the stratum's
  admitted repositories and targets and the preflight-passing repositories
  and patterns of the registration-defined population it is drawn from
  (ADR-0005, point 4); rate defined and
  undefined by name; the median per-repository rate with its middle
  observation(s) and exact values; the pooled root-level rate; both bands;
  band disagreement; leave-one-repository-out medians and pooled rates with
  their extremes and bands, `N/A` with the stratum's size where fewer than
  four repositories have the rate defined (§14.2); and, separately, every
  group smaller than four repositories labelled descriptive (§14.4).
- **§14.6 criteria**: for the application set and for the configured and
  unconfigured sets apart, the two measured criteria with their denominators
  and named exclusions; the five unmeasured criteria listed as not evaluated
  with the reason.

Medians are the conventional ones (middle value, or the mean of the two
middle values), computed and banded from unrounded values; each median's
middle observations are kept with their exact values and their repositories
or targets.

### 4.4 What it generates

- `docs/implementation/corpus-data/*.tsv`: the base tables (archive, tools,
  sessions, membership, attempts, registration, targets, configurations,
  configs, aggregates, comparisons, findings) and the derived tables
  (repositories, strata, sensitivity, criteria). Tab-separated, one header
  line, no quoting, every cell encoded the same way (a backslash, tab,
  newline and carriage return escaped), `-` the only absent value, every
  list's separator named by its column.
- `docs/implementation/CORPUS-RESULTS.md`'s generated blocks, each delimited
  by `<!-- generated: NAME -->` … `<!-- end: NAME -->`: every table shown in
  the record; every count, rate, median, band, range and proportion in the
  record's prose, including the §14.6 criteria table and the two-reading
  table of §7 below; the class D list; the available-aggregate list; the
  evidence digests. One source — the command — produces every calculated
  result and every numerical conclusion.
- A `-check` mode that regenerates every generated block and every table from
  the committed base tables and compares them byte for byte with the
  committed files, and, with the archive, regenerates the base tables as well
  and compares them the same way. `make check` runs the first always and the
  second when `DEPMAG_COLLECT_ROOT` is set (§8).
- The exit status. Generating: 0, written with no finding; 1, written with
  findings in `findings.tsv` and on standard error; 2, an input or
  generation failure with nothing written (usage, an unreadable record or
  archive, a digest that differs, a refused member or layout, generated
  tables that break their contract, a record whose blocks cannot be
  filled), or a write failure, which names the tables already written, each
  table written through a temporary file renamed into place. An unscored,
  unavailable, refused, not validated or undefined comparison is an outcome
  in `comparisons.tsv`, not an exit status. Checking: 0 equal, 1 a
  difference named, 2 a refusal.

Archive identifiers, hashes, dates, citations, relayed owner judgements and
explicitly labelled manual observations are authored, outside generated
blocks. *Decided by the owner (§9, Q5):* no lexical guard over authored
text is planned. An allowlist of numeric forms cannot establish that authored
text contains no calculated figure, and the initial replacement needs no
further assurance mechanism. What is checked is that every numerical result
supporting the conclusions, the §14.6 criteria figures included, is
generated, and that its committed rendering equals its regeneration.
Authored interpretation and provenance are reviewed for factual accuracy by
the reviews of §8; regeneration verifies nothing about the meaning of
English prose, and the record does not claim that it does.

No machine-local path enters any output: archived evidence is named by the
archive's name, its SHA-256 and the archive-relative member path; a host path
on a session's command line, or inside archived free text such as an
evidence file's authority, is recorded as `…/<basename>`.

### 4.5 What remains manual or relayed, each with its source and method

| Observation | Kind | Source and method |
|---|---|---|
| Eight configurations (etcd, argo-cd, rook, nomad, cert-manager, loki, gatekeeper, jaeger) rest on the owner's approval in the session conversation of 2026-10-16 | relayed owner judgement | the member `ownership/configs/<digest>/evidence.json`, field `authority`, of the archive named in §3; no committed owner-authored approval exists; the record says so |
| External-secrets' configuration rests on the owner's ruling of 2026-10-13 in the registration | committed record | `docs/implementation/CORPUS-REGISTRATION.md`, the external-secrets section; the evidence file cites it; a reused test holds the evidence file to that ruling when the archive is present |
| Why each configured rerun was made | computed where the archive carries the value | the initial attempt's `ownership_complete` and `unresolved_local_boundaries` (emitted in `attempts.tsv`), the rerun's `reason` and `purpose` verbatim; the three-way categorisation of the retained record becomes a generated block |
| In etcd-01 the server rule changed a module's `decided_by` from `target` to `assertion` without changing its class | manual observation | read by hand from the `modules` of `attempts/etcd-01/001/stdout` and `attempts/etcd-01/002/stdout`; labelled so, and not used in any figure |
| The tools' build identity names the tools commit, and each tool's bytes hash to its recorded digest | computed, emitted in `tools.tsv` | §4.2 check 1, from the archived bytes and identity files; the retained record's `tar -xzOf … \| shasum -a 256` measurements are an explicitly identified cross-check, never the source of a generated value |
| The `previous_attempts` chain of every attempt lists exactly the earlier records of its subject | computed, emitted in `attempts.tsv` | §4.2 check 4; the retained record's hand reading of the 96 files is a cross-check only |
| Interpretation of the separated reading (the two groups differ in class as well as configuration) | interpretation | labelled interpretation in the record; nothing is computed from it |
| The archive's member names, layout, encoding and JSON keys, and Rook's recorded copy hashes, measured at the repair of 254b408 | manual observation | a script outside the repository reading the archive in memory with Python's `tarfile` after `shasum -a 256` gave the expected digest, nothing extracted; labelled so in the record and not used in any figure; the record states the method, member by member, and that these are facts about this archive, not guarantees for every input the reader accepts: the command's checks 1, 3 and 4 hold what their tests exercise, do not decode an attempt's standard error, Rook's `container/` files or `command.json`, and accept any member under a session directory |

### 4.6 What it does not claim

It does not claim exhaustive verification. It does not claim that a condition
not listed above is absent. It does not decide what share of repositories
makes a §14.6 criterion "common", nor which of the two readings in §7
governs, nor whether the descriptive ratio presentation is a definition. It
does not draw a continuation conclusion.

## 5. Carry-forward table

The findings carried are those the owner's brief of 2026-10-17 names for the
retained branch's reviews. **Each finding below is a summary: the reviewers'
own text is unavailable to this session; the identifiers and the one-line
descriptions are the brief's, and the mechanism column is this session's own
reading of `e6793a69`, quoted from the files it names.** Earlier rounds'
findings (C1–C8, F1–F7 of the review of `e616216`, and those of `7ca0567` and
`ca7dd3b`) are known only through the retained commit messages and are
relayed.

A finding closes only when its faulty mechanism is gone and the required
behaviour is still tested. The disappearance of the retained branch's
condition inventory and claim registry closes nothing by itself: a wrong
population or counting rule survives inside a generator, so each row names
the planned regression test that holds the behaviour.

| ID | Finding (summary) | Mechanism in `e6793a69` | Disposition in the new implementation | Planned regression test |
|---|---|---|---|---|
| S2, F3, code-3 | The runner's third attempt purpose is unhandled: an attempt of purpose `rerun`, or a first attempt of purpose `configured`, is counted in neither membership column and raises nothing | `internal/corpusownership/store.go` line 158 declares `Purpose string … // initial \| rerun \| configured`; the retained `reconcile.go` lines 1823–1828 read `if at.Purpose == "initial" { row.InitialAttempts++ }` and `if at.Purpose == "configured" && i > 0 { row.ConfiguredReruns++ }`, and no other branch exists | `attempts.tsv` lists every attempt with its purpose verbatim; `membership.tsv` carries one count per purpose plus the configured-first count; per subject the counts must sum to the attempt count or the run reports a finding; a purpose outside the runner's three is a finding naming the attempt | `TestEveryAttemptPurposeIsAccounted`: a synthetic store with one `rerun` attempt, one first attempt of purpose `configured`, one unknown purpose; expected counts written by hand; each case's finding named |
| F4, code-4 | A target or aggregate attempt whose `attempt.json` contradicts its directory is reported, then silently repaired around: the row still counts it, may name it latest, or pairs an earlier aggregate instead | retained `reconcile.go` lines 1809–1811 set `row.Attempts = len(ns)` and `row.Latest = ns[len(ns)-1]` from directory names before any `attempt.json` is read; lines 1815–1822 `continue` after `bd.find("membership-attempt", …)`, leaving those cells; `latestAggregate` (lines 1326–1353) skips a contradicting attempt with `continue` and the pairing falls to the previous matching attempt | a contradicting attempt makes its subject's membership row `unreadable` for every cell derived from attempts (attempts, purposes, latest, admission, accounting), its target yields no target row and no comparison row, and a contradicting aggregate attempt makes its repository's aggregate `unavailable: contradicting attempt <id>` rather than a fallback pairing; the run exits 1 with the finding | `TestContradictingAttemptIsRejectedNotRepaired`: one target attempt and one aggregate attempt with a wrong id, kind and subject in turn; expected membership and aggregate cells written by hand; asserts no fallback pairing and no computed figure for the subject |
| C6 | Store numbering: a directory name the runner does not write, an alias of a canonical name, a malformed name, or an unknown subject under `aggregates/` must be a finding, never read or skipped | retained `archive.go` (`recordNumber`, `badNumbers`, `numbered`) and `reconcile.go` lines 213–237 (`storeLayout`) report these; carried as a genuine requirement to keep tested | §4.2 check 3, for all three kinds and for unknown subjects under `attempts/`, `aggregates/` and `comparisons/`; the layout reader is reused after inspection | `TestStoreLayoutFindings`: entries `01`, `1`, `0001`, `001x`, an aliased `1` beside `001`, a file where a directory is expected, and `aggregates/unknown/001`; each expected finding named; asserts the bad entry is not read |
| F7, code-5 | The base-table column contract governs count columns only; the absent value `-` reaching a non-count column (`outcome`, `record`, `exit`, `ratio_status`, `class`, …) is read as a string and silently shapes the derivation | retained `tables.go` `readBase` lines 258–349: `count` and `optional` validate counts; string cells are assigned directly (`Outcome: c[2], Record: c[3], Exit: c[4]`, `RatioStatus: c[13]`), so `-` in `outcome` reaches `scoping`'s `default` branch and becomes `unscored` with no refusal | §4.2 check 12: a typed schema per base table; `-` admitted only where declared; enumerations closed; the derivation reads validated rows only | `TestColumnContract`: for every column one invalid cell, including `-` in each non-count column and an unlisted enumeration value; each refused with the column and row named; a valid table round-trips |
| C3 | The seventeen repositories with an aggregate must be checked as an exact list, not a count | retained `reconcile.go` line 1357 comments `(true of all seventeen aggregates)`; the committed record's claim rested on a count until `TestAggregateClaimMembership` (`claims_test.go` lines 702–722, `expected := "argo-cd,caddy,containerd,…"`) hard-coded the list in a test | the command generates the list by membership from the manifest (every application repository with a registered aggregate command) and from the store (every repository whose paired aggregate is available), compares the two, and emits the names in a generated block of the record; the committed record is held to regeneration | `TestAvailableAggregatesAreListedByMembership`: a synthetic store where one repository's aggregate is swapped for another's and one is missing, with the count unchanged; expected list and findings written by hand |
| (brief) | Malformed archive input must be rejected cleanly rather than crash | the retained record (`CORPUS-RESULTS.md` lines 235–242 at `e6793a69`) reports 39 mutations whose subtest failed "by a panic of the reconciliation, the record parser or the archive reader on the invalid input" | every reader validates before indexing; the command's entry converts any remaining panic into exit 2 with a diagnostic, nothing written; a panic reaching that guard is a defect to fix, not an accepted path | `TestMalformedInputIsRefusedCleanly`: table-driven over a truncated gzip, a non-tar, an absolute member, a duplicate member, a member outside the top directory, an empty `admission.json`, trailing JSON, missing and mistyped fields, unknown keys, a short `admission.tsv` row, an empty `exit` file, a document with duplicate roots, non-UTF-8 bytes; each: exit 2, no file written, stderr names the condition, no `panic` or `goroutine` text |
| (brief) | Class D must be verified by membership, per admitted target, against the configuration its run used, not by a count and not by a configuration's presence in the archive | the retained command has no class D check; the record's sentence "All seven class D repositories … are configured" was a claim-registry derivation over counts | §4.2 checks 8 and 9 | `TestClassDConfigurationByMembership`: a class D target admitted unconfigured; a configuration archived but named by no attempt; two targets of one class D repository under different digests; a document digest differing from the attempt's; each expected finding named, and the generated class D block's contents written by hand |
| (brief) | Synthetic cases must distinguish configured targets from configured reruns, and application repositories from repositories with a scored comparison | retained `claims_test.go` lines 632–700 (`TestDerivationSourcesBindTheirQuantity`) made the distinction through claim-registry source expressions, which this plan removes | the quantities are separate columns with separate generators: `configured` (admitted under a configuration) against `configured_reruns` (attempts of purpose `configured` after the first); `application repositories`, `outside the exception`, and `with a scored boolean` as three named denominators | `TestCoincidingQuantitiesDiffer`: a store with two configured targets and one configured rerun; a derivation with three application repositories of which one is scored, one undefined and one unscored; every expected figure written by hand |
| (retained) | Medians must show their middle observations with exact values; bands are read off unrounded values | retained `stats.go` `medianObs`, `band`; `TestMedianShowsItsMiddleObservations`, `TestBandsAreReadOffUnroundedValues` | reused after inspection | the two tests reused, plus the boundary cases of §6: 1/10 and 1/4 exactly (inconclusive), 2499/10000 (24.99%, inconclusive), 2501/10000 (common), 999/10000 (rare), 1001/10000 (inconclusive) |
| (retained) | A root retained only via a local boundary counts in denominators and in no numerator, end to end | `TestLocalOnlyRetentionEndToEnd` | reused | reused on the hand-worked fixture (§6) |
| (retained) | A not-admitted target is accounted and never compared; an admitted target with no comparison row is never unchanged | `TestNotAdmittedTargetIsAccounted`, `TestMissingComparisonIsNeverUnchanged` | reused | reused |
| (retained) | The archive-backed test fails closed when the archive is absent or wrong | `TestArchiveComparisonFailsClosed`, `TestArchiveTestFailsWithoutItsArchive` | reused; this is what the third `make check` status of §8 measures | reused |
| (retained) | No machine-local path in any table | `TestNoMachineLocalPathInTheTables` | reused | reused |
| (retained) | The §14.1 derivation agrees with the analyzer's own impact values on the fixture matrix | `TestRetentionAgreesWithImpact`, `TestFixtureTargetsAreTheImpactMatrix` | reused | reused |

Removed, and what replaces their obligation: `conditions.json` and
`TestConditionInventory` (391 conditions), the claim registry and
`TestClaimRegistry`, `TestDerivationClaimsAreComputed`,
`TestRenderedValuesAreWholeTokens`, `TestRecordStatesTheInventory`,
`TestInventoryCounts`, `TestEveryEntryHasItsRegressionAssertion`, and the
mutation driver `mutation_test.go`. Their obligation — that the record's
figures are the computed ones — is met by generation from one source and the
regeneration check (§4.4), with authored text reviewed; their other obligation —
that each check detects what it claims — is met by the regression tests
above, the hand-worked fixtures and the adversarial cases (§6). No mutation
sweep is committed; a mutation run by hand during verification is reported
with its causal link or not at all, and a setup failure is never counted.

## 6. Regression against the retained tables, and independent fixtures

**Regression.** The retained branch's fourteen committed tables, read with
`git show e6793a69:docs/implementation/corpus-data/<name>.tsv`, are compared
with the regenerated ones: byte equality where a table's format is unchanged
(planned unchanged: `archive.tsv`, `sessions.tsv`, `registration.tsv`,
`targets.tsv`, `configurations.tsv`, `configs.tsv`, `aggregates.tsv`,
`comparisons.tsv`, `findings.tsv`, `repositories.tsv`, `strata.tsv`,
`sensitivity.tsv`, `criteria.tsv`), numerical agreement where presentation
changes (planned changed: `membership.tsv`, which gains the per-purpose
columns of §5 row S2). Every difference is explained in the stop report; an
unexplained discrepancy is blocking. *Decided by the owner (§9, Q3):* the
retained tables are committed under
`internal/corpusreport/testdata/retained-e6793a69/` as frozen regression
fixtures, each labelled with its provenance (the branch, the tip
`e6793a69fbdeb39e30c076031ba62abf1db6937e`, the `git show` command and the
copy's SHA-256). They are comparison fixtures only: no generator reads them,
and no generated table or block is derived from them. Unchanged formats are
compared byte for byte; changed formats by named quantities, each quantity's
old and new cell named, with every difference explained.

This comparison is a strong check and not proof of correctness: both
implementations read the same archive and could share a wrong rule, so
agreement with the old implementation does not establish correctness. The
independently hand-worked fixtures below are retained for that reason:

**Hand-worked fixtures**, whose expected values are calculated by hand before
the implementation runs and recorded with their arithmetic in the fixture's
expectation file: one synthetic store (the retained `fixture_test.go`
renderer is reused after inspection; its data is new) with a class A
single-target repository, a class B repository with a zero-root target and a
target whose ratio is 1 with a `changed` verdict, a class C library, a class
D repository with two targets under one configuration and a third under
another, a §14.5-exception repository, a repository all of whose targets have
no roots, a root retained only via a local boundary, an aggregate with zero
surface, an aggregate with incomplete ownership, and a comparison of exit 3.
Expected by hand: every per-target class count, every rate and `N/A`, the
medians with their middles, both bands, the band-disagreement case (a stratum
whose median is inconclusive and whose pooled rate is common), sensitivity
defined at four and `N/A` at three, each §14.6 row, each descriptive ratio
summary and each denominator.

**Adversarial cases with independently calculated answers**, small and
named: a median over an even count with a tie; the band boundaries, derived
from exact unrounded values: 1/10 and 1/4 exactly are inconclusive, both
boundaries belonging to that band; 2499/10000 is 24.99%, inconclusive, and
2501/10000 is 25.01%, common; 999/10000 is 9.99%, rare, and 1001/10000 is
10.01%, inconclusive; a value that prints as 25.00% after rounding is banded
from its exact value, never from the printed one; a repository whose
only changed target is unscored elsewhere; a target whose pairs differ in
both directions; a checker output byte-identical except for pair order; a
configuration archived twice under two digests with one policy (the
gatekeeper and jaeger shape); an `admission.tsv` row whose `configured`
column disagrees with `admission.json`.

Where a hand-worked expectation and the implementation disagree, the
expectation is re-derived by hand, not edited to pass.

*Correction of a mutation claim, recorded at the repair of 095b9f8.* The
message of commit `095b9f8` says that each of the 46 mutations surviving
the fixture review of `254b408` "now has a killing case by its
identifier". When it was written that was not measured: each survivor had a
case aimed at it, and the mutants, written against code that commit
rewrote, were not run. The fresh fixture review of `095b9f8` re-expressed
the 46 against that commit and ran them: 45 were killed and N03c, in both
its aggregate and its target form, survived, because its case changed the
exit file and so raised another check. At the repair of `095b9f8` the N03c
cases set the attempt's recorded outcome and leave the exit file as it is,
and the two re-expressed N03c mutants, run against the repaired code, are
each killed by `TestReportedFailurePaths`. The seventeen other propagation
and scope mutants that review reported surviving, A01, A02, A03, A04, A05,
A06, A07, A08, A09, A15, A16, A17, A18, A19, A20, A21 and A28, re-expressed
against the repaired code, are each killed as well, and so is deleting the
target-input path check. (The commit message of `99feb48` and an earlier
version of this note wrote the set as "A01 to A09 and A15 to A28", which
names twenty-three identifiers; the measured set is the seventeen listed.) A11, the archive-wide clause of
a comparison's selection, is no longer in the code: an archive-wide finding
makes every target's surface not an input first, so the clause could not
be reached. These are results for those mutants only; they are no measure
of coverage beyond them.

*Two historical findings, recorded at the repair of 2b52978.* F10 and F11
of the fixture review of `254b408` are not identified. That review's text is
not available to the author, whose earlier session record could not be
read, and no further recovery is attempted; their subjects are unknown, and
nothing here says what they concerned or that they are repaired. What this
repair verifies is named behaviour only, each by its own test: admission
selection (`TestAdmissionSelection`), class D beside the mount checks
(`TestClassDBesideTheMountChecks`), mixed and unknown repositories
(`TestStratumLabelsWithMixedAndUnknown`, `TestMixedRepositoryIsNamed`), an
empty policy under class D (`TestClassDUnderAnEmptyPolicy`) and the
zero-rule disclosure (`TestZeroRuleDisclosureNeedsAParse`). The
disposition, an owner direction relayed through the session of 2026-10-22:
F10 and F11 are retired as unrecovered historical findings, accepting the
documented gap in the review record; no claim is made that their underlying
concerns were repaired. It rests on the recovery attempts recorded here and
on the nine historical probes below, last measured at `0fd6e59`, which
establish their named behaviours only; their relation to F10 and F11 stays
unknown, and no further recovery search or probe rerun was made.

At the repair of `81ccf7c` one bounded inspection was made of that
review's own working directory, another session's, read only, as it stood
on 2026-10-18: its 21 files outside the per-mutant source copies (scripts,
probe tests and outputs, fixture notes) were searched for "F10", "F11",
"AMBIGUITY" and "finding". No finding's text was recovered; the matches are
probe test output. The review's nine probes of mixed-group disclosure and
class D configuration checks, N13a, N13b, N13c, N13d, M29, N21, N15c, M38 and
M28, were each translated onto the repaired source as the one fault its
script names and run against it with `go test -overlay` beside the unmutated
suite: each is killed by named tests of `internal/corpusreport`. That
measures those behaviours now; it does not identify F10 or F11, whose
relation to these probes is not established, and the gap above stands.

## 7. Reporting instructions carried into the record

These are reporting instructions, not normative rulings; the owner decides
the normative questions.

- **Combined versus separated reporting stays unresolved.** Every application
  figure — the median, the pooled rate, both leave-one-out ranges and the
  §14.6 proportion — is generated under both readings, "one figure spanning
  both kinds" (§14.2 as written) and "configured and unconfigured apart" (the
  owner's ruling of 2026-09-25 recorded in `PENDING-DECISIONS.md`), in one
  generated two-column table, with no unconditional combined headline
  anywhere in the record. The method is fixed before the figures are seen and
  is not chosen because the observed bands agree.
- **The §14.5 median-and-range summaries are labelled descriptive
  presentation**, not a definition supplied by the specification or ADR-0005,
  in the column header and in the prose.
- **Every median names its middle observations** with their exact values and
  their repositories or targets; medians and bands are computed from
  unrounded values and rounded only where printed.
- **Every denominator is stated with its exclusions by name**, and no excluded
  repository is counted as unchanged or scored 0%.
- **Normative corrections are the owner's**: the record lists them as open
  (the combined-figure question; the undefined "ratio summary"; what share
  makes a criterion common) and resolves none.

## 8. Steps, scope, risks and completion checks

**Ordered steps, after confirmation.**

1. Verify the archive's SHA-256 again (§3); stop on a mismatch.
2. Write the reader: archive pass, strict record types, document parser,
   store layout, with the malformed-input tests of §5 first.
3. Write the validation checks of §4.2 in order, each with its synthetic case,
   the class D and attempt-purpose cases included.
4. Write the calculations of §4.3, reusing `retention.go` and `stats.go`
   after inspection, with the hand-worked fixture and adversarial cases.
5. Write the generators of §4.4: tables, generated blocks, `-check` mode.
6. Author `CORPUS-RESULTS.md` around the generated blocks and the new
   provenance section of `CORPUS-COLLECTION.md` (authored provenance only,
   no counts; every count lives in `CORPUS-RESULTS.md`); add
   `CORPUS-RESULTS.md` to the enforced citation list.
7. Run the reproduction command against the archive; commit the generated
   tables and blocks; run the regression comparison of §6 and explain each
   difference.
8. Run the focused tests uncached (`go test -count=1`) and `make check`
   unpiped three times: `DEPMAG_COLLECT_ROOT` unset; set to the collection
   directory; set to a directory holding no archive. Record all three
   statuses from the unpiped runs and name the tests that fail in the third
   (expected: the two archive-backed tests,
   `TestCommittedTablesFollowFromTheArchive` and
   `TestConfigurationAuthorityEvidence`, failing closed, and no other; with
   the variable unset both skip and say so).
9. Obtain fresh independent semantic, fixture and code reviews at the exact
   final tip, none by the author, each given this boundary, the carry-forward
   table and the retained branch's findings as summarised in §5, each asked
   to attack the calculations, the validation, the generation and the
   assurance claims; no reviewer's scope narrowed; no reviewer asked to audit
   sentence coverage. A review that cannot be obtained is reported missing.
10. Stop and report (§10).

**Files in scope.** `docs/implementation/CORPUS-REPORT-PLAN.md` (this record);
the new `internal/corpusreport/` package and its `testdata/`;
`docs/implementation/corpus-data/`; `docs/implementation/CORPUS-RESULTS.md`;
the appended section of `docs/implementation/CORPUS-COLLECTION.md`; the one
addition to `internal/docs/citations_test.go`. Any other change is reported
before it is made.

**Out of scope.** The specification, Accepted ADRs, governance files,
analyzer behaviour, `internal/scopecheck`, `internal/corpusownership`, the
root module and workspace files, the preflight and coverage sections of the
collection record, any new collection or analysis, any continuation
decision, any ADR.

**Risks.** No new dependency: standard library only (`archive/tar`,
`compress/gzip`, `crypto/sha256`, `encoding/json`, `math/big`), so module
files stay byte-identical, which `make check` asserts. No network: the
command opens one file. Canonical output: tables are deterministic (sorted
keys, fixed formats) so regeneration is byte-stable; a test regenerates
twice. Machine-local paths: refused by test. The archive-backed test writes
only under `t.TempDir()`, which reads `GOTMPDIR`; the session works in its
own subdirectory of `GOTMPDIR`. Authored text can state a figure that the
generated blocks do not support; no mechanism here detects that, and the
reviews of step 9 read the authored interpretation and provenance for factual
accuracy.

**Completion checks.** `git status --porcelain` empty; every planned test
present and passing uncached; the three `make check` statuses recorded;
regeneration byte-equal to the committed record and tables; the regression
differences explained; the three reviews obtained at the final tip with no
unresolved blocking finding; the candidate branch and full tip SHA reported.

## 9. Implementation choices, decided by the owner on 2026-10-17

Recorded from the owner's correction brief of 2026-10-17; each binds the
implementation.

- **Q1 Registration source.** Registration identity is read from the
  committed `internal/corpusownership/manifest.json`, and the command
  verifies that its digest equals the manifest the archived runner used, in
  every session. The existing automated manifest fidelity tests are
  preserved, including their agreement with the registration and the
  collection record; that agreement is not downgraded to a one-time manual
  observation, and no other registration parser is introduced (§4.1).
- **Q2 Package path.** The replacement implementation is
  `internal/corpusreport`.
- **Q3 Retained tables.** The tables from
  `e6793a69fbdeb39e30c076031ba62abf1db6937e` are committed as frozen
  regression fixtures, clearly labelled with their provenance. They are
  comparison fixtures and never a source for the generated report. Unchanged
  formats are compared byte for byte, changed formats by named quantities,
  every difference explained. The independently hand-worked fixtures are
  retained, because agreement with the old implementation does not establish
  correctness (§6).
- **Q4 Collection record section.** The new section of
  `CORPUS-COLLECTION.md` is authored provenance. Calculated counts and
  results live in generated content and are referenced from the provenance
  section, never repeated there by hand. The historical sections and their
  existing provenance are preserved (§4.4, step 6).
- **Q5 No lexical guard.** The digit-shape guard is removed from this plan.
  An allowlist of numeric forms cannot establish that authored text contains
  no calculated figure, and the initial replacement needs no further
  assurance mechanism. The numerical results supporting the conclusions,
  the §14.6 criteria figures included, are generated, and their committed
  rendering is checked against regeneration. Authored interpretation and
  provenance are reviewed for factual accuracy. Regeneration is never
  claimed to verify the meaning of English prose (§4.4).
- **Q6 New base tables.** `attempts.tsv` and `tools.tsv` are generated.
  Attempt counts are derived from validated attempt records and their actual
  purposes. Tool identities and digests are verified against the archived
  bytes. Any hand measurement retained from the earlier record is an
  explicitly identified cross-check, never the source of a generated value
  (§4.2 checks 1 and 4, §4.5).

**Owner directions relayed through the session of 2026-10-22.** Each is
relayed, not a committed record of the owner's own words, and none
amends the specification or an ADR; none closes an implementation finding
or accepts the candidate.

- **Parent-population preflight counts, approved.** Each figure states its
  own denominator beside the subgroup's admitted count and the identified
  parent population's preflight-passing count, each named and generated
  apart; for a median, the repositories with a defined rate, the admitted
  repositories of the subgroup and the preflight-passing repositories of
  the parent population. None stands for another, and no subgroup's
  admitted count over its parent's preflight count is presented as an
  admission rate (ADR-0005, "Every denominator states the admitted count
  beside the preflight-passing count",
  `docs/decisions/ADR-0005-corpus-sample-unit.md:187–188`).
- **F10 and F11 retired** as unrecovered historical findings (§6).
- **Combined versus separated, conditional.** Both readings are kept with
  no unconditional headline (§7). The tension is §14.2's median over
  admitted application repositories with a defined rate
  (`spec/depmag_spec.md:2965–2967`), §4.7's restriction of comparability
  under ownership assertions (`spec/depmag_spec.md:1134`), and the recorded
  owner ruling that configured and unconfigured observations are never
  pooled; §14.2's "settled per repository" (`spec/depmag_spec.md:2942`)
  does not make configuration states identical across repositories.
- **Empty policies, conditional grouping.** A verified empty policy
  satisfies §14.3's active-configuration requirement
  (`spec/depmag_spec.md:2990`); its statistical grouping is unresolved, and
  the configuration-presence reading is labelled conditional, not the
  owner's normative choice.

How the first direction is implemented is the implementation's, not the
direction. Each figure's own denominator is generated and named beside
the admitted and preflight-passing counts (`admittedCounts`): a median's,
the repositories with a defined rate ("over N with a defined rate"); the
pooled root-level rate's, the direct roots of those repositories, beside
its fraction ("of R direct roots over N with a defined rate" in the
*two-readings* block, the roots in the *criteria* block and the definition
in the *strata* heading, whose rate-defined column gives N), a label added
at the review of `e33b4b5`; the target-scoping criterion's, the
repositories with a scored boolean.
`TestHandWorkedFixture` holds them where a repository with no root makes
the defined count differ from the admitted one.

The remaining boundary and carry-forward obligations stand as written: the
class D configuration checks, correct population membership, admission and
identity validation, malformed-input rejection and the independent
calculation fixtures are retained through any simplification. Both readings
of configured versus combined reporting are kept with no unconditional
combined headline, and the normative question stays unresolved (§7).

## 10. The stop report after implementation

It states the branch, the full tip SHA, every commit SHA, the changed files,
the reproduction command and its exit status, the regression comparison
against `e6793a69` with every difference explained, the disposition of each
carried finding in §5, all three `make check` statuses with the failing tests
of the third named, each review's SHA and verdict with each finding in a
faithful self-contained summary (labelled a summary where the reviewer's own
text is unavailable, quoting only lines read with their file and line), and
the remaining limitations.
