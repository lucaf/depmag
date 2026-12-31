# Readings that govern §11 registrations

This record holds the owner's rulings on how §11's fixture-matrix rows are
read and what a test must do to be registered against one. The registry that
applies them is `internal/docs/matrix_test.go`; [D36](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d36--the-11-fixture-matrix-is-not-green-so-no-corpus-may-yet-be-measured) records how
the registry came to be and its counts.

**What this record is.** Settled and authoritative for the registry, and
deliberately not headed for the specification: a reading decides how a row is
tested, not what the product does. It is therefore not a pending decision and
did not belong in
[PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md),
whose items were "not implementable until" they were "resolved and written into
the spec". Where a ruling here finds a row itself wrong, the row is filed as a
specification defect, as [D37](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d37--seven-11-rows-were-filed-as-overtaken-contradicted-wrong-or-duplicated-as-written)
and [D40](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d40--11s-stdcmd-row-carried-a-stale-observation-that-contradicted-21)
were, and that filing, not this record, is the spec-bound part.

**What checks it, and what does not.** The citation check
(`internal/docs/citations_test.go`) checks the citations of only the records
its `enforced` list names, and this file is the only one there, so a stale line
citation here fails the check. What this file cites is opened wherever it is, a
record that has left active work included. This file was first report-only,
and was added to `enforced` by the owner's direction of 2026-09-27, when it
reported no problem. The entry cannot silently point at a missing file, since
the check asserts that every entry in `enforced` can be read, and it cannot
silently leave, since the enforced set is itself asserted. What is still not
checked is the registry: no Go file is scanned as a citing file, so the
registry's references into this record are by identifier only. Read in the
check as this entry was last changed: `enforced` lists "the only records whose
citations are checked" (`internal/docs/citations_test.go:41`); the list itself,
`var enforced` (`:58`); and the assertion "is in `enforced` but cannot be
read" (`:1669`).

**How a ruling is cited.** By its identifier, the date and the ruling's
label, as the registry's references already are: "owner's ruling of
2026-09-27, gap batch 1: 4b". Never by a line of this file. No Go file is
scanned as a citing file, so a line citation from the registry into this file
would drift unnoticed (ruled 2026-09-27, gap batch 2: 1).

**Where the text comes from.** The rulings of 2026-09-26 below are stated as
the repository applied them, in the registry's readings and gap reasons, D36
and the commit messages that applied them (`ad7671a`, `d58919c`, `b8d5ce5`);
the owner's own words were not committed and are not reconstructed. The
rulings of 2026-09-27 were given on the reports and reviews each subsection
names, one of them in the brief that opened gap batch 2, and are stated as
recorded when they were applied. Where a brief's own facts were
measured and found wrong, the entry says so; those corrections are the
record's, not the owner's. The owner's clarification of 2026-10-02, under the
second set's Q4, is stated as relayed from the brief that gave it, and every
note added on that date is marked as the record's. Of the rulings of
2026-10-03, the first is stated as relayed from the brief that opened gap
batch 5, and the second and third as relayed from the owner's answers their
own subsection names; those of gap batch 6 are stated as relayed from the
brief that opened it, and every note beside them is marked as the record's. The
direction of 2026-10-08 is stated as the registry's reading, added at
`4a66a52`, and D36's, added at `084cb90`; the commit that applied it,
`d233a77`, records neither, and the brief that gave it was not committed
and is not reconstructed. The ruling of 2026-10-09 is stated as
relayed from the brief that gave it, and every note beside it is marked as
the record's. The note of 2026-10-29 is no ruling; it is the record's,
relayed from the brief that asked for it.

## Rulings of 2026-09-26, first set

Given on the report at `aeec316`. "Q1" to "Q6" and "ruling 7" are its labels;
a commit message's "ruling N" for N from 1 to 6 means QN.

- **Q1 — what registers a row.** A row is registered only when at least one
  of its tests drives the row's own case from a real repository fixture,
  through the real pipeline, to the component asserted. A test on hand-built
  input (an `ownership.Input` or `Options`, a `buildctx.Observed`, a
  constructed graph) may carry clauses beside it, never the row alone. D36
  states the rule in full, under *The rule*.
- **Q2 — a counterfactual clause is no obligation on a test.** "With the rule
  removed the same fixture reports …" claims the fixture discriminates, not
  anything about the product: a row whose only shortfall is one is registered
  on its positive clause, with the counterfactual's status beside it.
- **Q3.** Recorded in one place, the gap reason of "config in the target's
  owning module only" from `ad7671a` until the row was registered in
  `077489d`, whose reading keeps the reference: where the owning module's
  directory is the analysis root, "owning module only" cannot be told from
  "analysis root only", and a test there asserts nothing for the row. Any
  wider statement of Q3 would be an inference from that application, and is
  not made here.
- **Q4a.** "config pattern matches under both `first_party` and `external`"
  is one pattern text under both classes, rejected when the configuration is
  validated; distinct from two patterns matching one module, and from the same
  text twice within a class.
- **Q4b.** "an invalid configuration" is invalidity found at validation,
  after discovery has selected a configuration.
- **Q4c.** "config promotes local → first-party" is read with the invariant
  "an assertion promoting a `local` module" states; "leave external surface"
  is wrong for a local module and is filed in D37.
- **Q4d.** "cgo / GOOS-specific dependency" needs both arms, cgo and GOOS
  being different mechanisms.
- **Q4e.** "low-lost / high-shared root" is registered on the relation, with
  no size.
- **Q4f.** "local replace to a vendored fork" is a replace directive pointing
  at a directory inside the repository that holds a copy of a third-party
  module.
- **Q5 — two keys over one row, and the frontier row.** "versioned module
  asserted first-party" and "config asserts a versioned module first-party"
  are one row reached from two clusters, filed as a specification
  observation. The frontier-root row states the invariant while §11.2 adds
  explicit values, so the row registers on `reentry` and §11.2 stays a gap
  while its impact(X) assertion is absent. The record's note, written on
  2026-10-02: gap batch 3 added that assertion, L_x by membership, and
  registered §11.2 at `5da45d5`.
- **Q6 — the ratchet.** Lowering `gapBudget` is free; raising it needs a named
  cause. D36 states the rule under *The ratchet*, with the second set's Q4.
- **Ruling 7 — rows overtaken or wrong as written** are on the gap list as
  unmappable and filed in D37. A clause naming a corpus-level statistic, as
  the two co-ownership rows' "not counted as co-owned" and "excluded from the
  co-ownership statistic" do, names §14.1's count, which no product test
  owns. The record's note, not the ruling's words, written on 2026-10-02:
  the owner's specification commit `47610fe` repaired the three rows filed
  as unmappable, the file-argument, stdlib-only and backslash rows, and since
  the commit after it none is on the gap list as unmappable.

## Rulings of 2026-09-26, second set

Given on the report at `70f0212`, and cited as the second set.

- **Q1.** "Unresolved" in "direct root retained only via an unresolved local
  boundary" means §4.8's list, a boundary appearing in
  `unresolved_local_boundaries`. The ruling was given on a claim that no
  fixture has the shape; the review of `b8d5ce5` found the claim false, and
  the gap reason names `onlyownerless` (D36). The record's note, written on
  2026-10-02: gap batch 3 registered the row on `onlyownerless` at `5da45d5`,
  asserting the retention by membership rather than by inference.
- **Q2.** "The result" is `Collect`'s return value, which must never be
  half-classified whatever the CLI does with it.
- **Q3.** A row that pairs a refusal with a pattern that must keep working is
  satisfied only when both halves run on one fixture: only that excludes a
  refusal triggered by something else in the repository. Applied, it demoted
  "`tool` as the target"; the same day the owner ruled that row satisfiable
  by a new fixture carrying a tool directive and a vendored
  `corp.example/auth` (D36).
- **Q4.** `gapBudget` may also rise for a new §11 row no test exercises,
  named with the specification commit that added it, and the raise
  accompanies the registry's new key, never substitutes for it. Clarified by
  the owner on 2026-10-02: the cause is a new §11 row that is not registered,
  whatever its gap kind. The clarification was given in an owner's brief of
  that date, which is not in the repository; its reasoning, as relayed from
  that brief: read literally, "no test exercises" would exclude a partial new
  row and leave the key-set check failing with no legal way to add its key;
  D36's *The ratchet* gives the intent, that the raise accompanies the new key
  "on the gap list". The record's note, not the ruling's words, written on
  2026-10-02: the clarification widens the cause. Read literally, "no test
  exercises" admitted only a new row of D36's gap kind "none", and the
  clarification admits a new row of any kind on the gap list; stated on
  registration, the cause no longer shares its words with that kind. The
  owner's brief described the clarification as narrowing the wording rather
  than changing the rule; that wording was the owner's, the semantic review
  of the commit that applied it found it backwards, and the owner accepted the
  correction. It was first applied to "the same external package imported by
  the target and by a local module the target imports", added at `47610fe`
  and put on the gap list as partial.

## Rulings of 2026-09-27

### Gap batch 1: 4a, 4b and 4c

Given on the report of gap batch 1 (`09e919f`).

- **4a — withdrawn by gap batch 2: 6a.** It read "another root changes" in
  "shared dep becomes sole-owned after another root changes" as `impact`'s
  post-removal graph, with `root_owners_after` shrinking to a single owner as
  the row's cardinality claim, and rejected a fixture pair differing in one
  root as a comparison the product never performs.
- **4b.** "Deduplicated" is vacuous for "two patterns into different
  modules", whose resolutions are disjoint. The row's content is the union and
  canonical order; deduplication is what the overlapping-patterns row tests.
  Closing the row requires the union asserted on `matched_packages`, not on
  F0.
- **4c.** In "`std`, `cmd`, `main` alone, and `std`/`cmd` among several
  patterns", "the mixed forms succeed today" is a dated observation about an
  earlier binary, and is false now. See D40 and gap batch 2, closing round: 2.
  The record's note, written on 2026-10-02: the owner's specification commit
  `47610fe` removed the clause from the row.

### B3: "`--config` outside the analysis root" is the record's config

Ruled on the semantic review of `09e919f`, whose finding was labelled B3, and
applied in `6cc6dcd`. The row means the result record's `config`, not the
diagnostic locator: its invariant names record fields, as its sibling
"workspace `use` naming a module outside the analysis root" identifies by
`sources`, and "locators" in that cluster means how a configuration is
identified in the result, §4.6's subject. The ruling holds while the record's
digest is the sha256 of the bytes and not of the path; D29 records what keeps
that true.

### D29: no §11 home, a specification observation, two pointers

Ruled on the semantic review of `6cc6dcd`, applied in `617fcb1`. The text of
record is D29, under *No §11 home*. In brief: the home D29 was given in
"config at the analysis root and in the owning module" is withdrawn, since
that row's conflict is between two discovered candidates and never renders
the `--config` locator; the missing row is an observation for the owner, with
no wording proposed; and two rows are named where the locator is observable,
neither an obligation.

### Gap batch 2: 1 and 6a to 6e

Given in the brief that opened gap batch 2, cut from `a012e72`.

- **1 — cite rulings by identifier; defer Go-file scanning.** Stated above,
  under *How a ruling is cited*. Extending the citation check to scan Go
  files as citing files is the same shape of change as D21's bounded
  enforcement and gets its own round. Measured at `a012e72` by grep over the
  registry file: 43 references by §-section, 10 by defect number (nine
  written with the ledger's name before the number, one a bare D29), 29 "ruling of 2026-…" references
  (25 to rulings of 2026-09-26, 4 to rulings of 2026-09-27), no specification
  line citation, one `path:N` citation (config_test.go:320) and one bare `:N`
  continuation (:119). Sections, defect numbers and ruling identifiers do not
  move when lines do, so the exposure that scanning would close is one line
  citation and one continuation, which argues for deferring it.
- **6a — 4a withdrawn.** It is wrong on the model. The field it relied on is
  defined as "{ Y ≠ X : ∃ p ∈ after, module(p) = X, Y ∈ owners(p) }"
  (`internal/model/model.go:437–450`), and the quantifier module(p) = X
  confines it to the removed root's own packages. It cannot express a third
  module owned by {X, Y} before a cut and by {Y} after. The row's reading is
  the one 4a rejected: a shared dependency's own owner set shrinking when a
  different root changes. The deciding word is "another": under 4a's reading
  the root that changes is the dependency itself, which is not another root.
  The quantity that expresses the row is owners(p), which `who`'s ownership
  cardinality reports and `CoOwnedPackages` counts. 4a was ruled from §11's
  prose without opening the field's contract; the owner records the error as
  the owner's.
- **6b — 4a's objection and 6a's reading, reconciled.** 4a's objection was
  to inventing a second repository, not to comparing two analyses of one.
  DepMag emits no post-cut owner map, so any test of a change in cardinality
  must observe two states: the two-analysis comparison is forced by the row,
  not chosen. owners(p) is assertable per analysis: "Owners is owners(p) = {
  X : p ∈ R_X } (§4.8), keyed by package" (`internal/model/model.go:303`),
  and by underlying path in the collection's reported sets, "Owners is
  owners(p) (§4.8) by underlying path" (`internal/collect/reported.go:118`).
- **6c — the written-configuration limit of gap batch 1**, with its mechanism
  as restated in the closing round. Six of the twelve rows batch 1 closed
  rest on a configuration the test writes outside the analysis root and
  passes as `--config` (the registry's `writtenConfig` reading, and "a
  configuration declaring nothing"); a seventh, "`applied_rules` against
  per-module provenance", runs one beside four committed ones. A mutant
  treating explicit configurations differently from discovered ones would
  survive for those six. That is legitimate for the eleven rows about a
  configuration's content or its emission — classification, transitions,
  derived views, default order, quantification, atomicity twice, zero match,
  emission, locators, enum completeness — because of what they consume:
  `load` in `internal/ownership` takes the digest and the declared rules from
  the bytes it reads whatever the origin, and only `sources` and `path` come
  from the origin. Measured at `5eb3e40` by reading each registered test:
  nine of the eleven read neither `sources` nor `path`. Two do: the locators
  row's `TestAConfigOutsideTheAnalysisRootHasNoPathAndNoOwner`, and the
  emission row's `TestAConfigurationDeclaringNothingIsEmitted`, which is
  registered on the locators row too; both assert that an explicit file
  outside the analysis root has no path and the explicit source alone. For
  the locators row the explicit origin is the case the row names, so origin
  is what it asserts. The emission row's own invariant, `config` present and
  `declared_rules` present as `[]`, names no origin: those two tests' origin
  clauses serve the locators row, and the emission row's other test,
  `TestAConfigurationDeclaringNothingIsKept`, reads neither. Found by the
  semantic review of `4fb8c1d`. The twelfth, "the same pattern text
  twice within a class", reads "discovery", but it rejects the duplicate
  pattern, not the file's provenance, and validation runs inside `load`
  whatever the origin. (The brief said `load` produces the same `ConfigRef`
  whatever the origin; measured, `sources` and `path` differ.) The
  origin-sensitive mutant is caught by the rows whose subject is the origin,
  most of which gap batch 2 closed; two were already registered before it,
  "config at the analysis root only" and "`--config` outside the analysis
  root". Batch 1 did not settle that a configuration means the same whatever
  its origin.
- **6d — the `std`/`cmd` wording question is filed** as D40, since narrowed
  by gap batch 2, closing round: 2.
- **6e — D36's shared-scratch finding, third occurrence and resolution.**
  Recorded in D36.

### Gap batch 2, closing round: 1 and 2

Given on the report of `5eb3e40`.

- **1 — this record.** The ledger's own model is that an item "is not
  implementable until it has been resolved and written into the spec"
  (`docs/decisions/PENDING-DECISIONS.md:14–15` at
  `99c929fa51b328d686a76be721a3ce42c9dfe4c5`), and a §11 reading is settled
  and not headed there, so it does not fall under the ledger's *Maintenance*
  rule and the ledger is the wrong home for one. In the owner's words,
  relayed from the closing-round brief, the instruction that placed the
  2026-09-27 rulings there "was wrong in shape, not merely in scope. The error
  is the owner's." What `9177391` placed in the
  ledger, and the 2026-09-26 rulings, which were cited 25 times and recorded
  nowhere, are this record's content.
- **2 — `std`, `cmd` and `main` in mixed position.** §11's general phrase
  "every rejected spelling in mixed position" governs; it is derived from
  §2.1, not competing with the `std`/`cmd` row. The specification states it
  outright: "It applies to a rejected spelling in any `TARGET` pattern
  position, not only as the sole pattern"
  (`spec/depmag_spec.md:113–117`), and `std`, `cmd` and `main` are reserved
  names in §2.1's table, which "is normative for reserved names"
  (`spec/depmag_spec.md:105`). The `std`/`cmd` row's closing clause "the mixed
  forms succeed today" therefore contradicts normative text, and an invariant
  column states what must hold, not what a build once did. Two consequences,
  both the owner's to apply: that row loses the clause, and the next row's
  phrasing is made to show its list is illustrative. D40 records it; neither
  row is edited here. The record's note, written on 2026-10-02: both
  consequences were applied by the owner in the specification commit
  `47610fe`.

## Rulings of 2026-10-03

### Gap batch 5: 1 — a copy of a committed fixture

Given in the brief that opened gap batch 5, answering the QUESTION the
discovered-configuration row's gap reason carried after the reviews of
`82fc55a`.

- **1.** A test's temporary copy of a committed fixture, with the discovered
  configuration written into the copy, counts as a real repository fixture
  under Q1 of the first set. The ground is the rule's own stated reason, in
  D36 under *The rule*: "§11's rows name repository shapes, and a
  constructed input never establishes that `go list` records become the
  right graph, which is where a corpus diverges from fixtures." A copy is a
  real tree, `go list` runs on it and the pipeline is real, so the reason is
  satisfied; and the rule's exclusion names hand-built data structures, "an
  `ownership.Input` or `Options`, a `buildctx.Observed`, a constructed
  graph", which a directory is not. One bound: the copy is the committed
  fixture plus the configuration. A fixture reshaped to fit the row is no
  longer that fixture's case and does not count. "an assertion on an
  already-first-party module" keeps its registration under this ruling.
  The record's note, not the ruling's words: that registration's
  Collect-level case, `assertedVend` in `internal/report`, writes its
  configuration over the one `versioned` commits rather than beside it; the
  ruling's "with the discovered configuration written into the copy" covers
  that, and the ruling names the row as kept.

### Gap batch 5: 2 and 3 — the staging-module monorepo

Given in answer to the implementer's questions on the semantic review of
`134b017`, and stated as relayed from those answers.

- **2.** "staging-module monorepo" needs a workspace arm. The question put
  was whether the replace-only fixture, `stagingmono`, was the row's own
  case, beside §4.7's "A large-workspace repository (for example, one using
  staging modules under a shared prefix)" and the corpus pilot's large
  repository, whose staging modules are `go.work` members and named by
  in-repository `replace` directives. Of three options, to add a workspace
  arm, to accept the replace form, or to withdraw the row, the owner chose
  the first, described in the question as a `go.work` using the root and the
  staging modules. The record's note, not the ruling's words: measured on
  `stagingwork`, the arm built under this ruling, Go reports each staging
  module as a main module with no replacement, so the root's `replace`
  directives, kept as the pilot's repository keeps them, do not change which
  code the build uses.
- **3.** "Large" in that row's "large `local` bucket" is every staging
  module, with no count. The record's note, not the ruling's words: the
  option the owner chose was described, in the implementer's words, as the
  bucket holding "every module the shared prefix contains beyond the target's
  own module". On a repository whose prefix also holds version-resolved
  modules, as the pilot's does, that description and "every staging module"
  name different sets; the ruling is the option's label, every staging
  module.

### Gap batch 6: 1 and 2 — incomplete attribution, and a file argument

Given in the brief that opened gap batch 6, and stated as relayed from it.

- **1.** "`impact` under incomplete attribution" does not withdraw §6.3's
  zero-collapse permission; it describes the case where that permission does
  not apply. §6.3: "When `via unresolved local` is zero — the common case — a
  reporter may collapse the two lines into a single `Shared packages` row
  using the 'through other roots' wording. It may not do so when the local
  portion is non-zero." §6.3's own incomplete-attribution example shows "via
  unresolved local 12", non-zero, so "retained split shown" is a requirement
  there, not a choice. What was missing is the fixture the row's gap reason
  named first: a direct root whose S_X^local is non-empty while
  `ownership_complete` is false. The record's note, not the ruling's words:
  the owner stated that the ruling could be wrong and directed that both
  passages be read before it was built on. They were, and they read as relayed
  (`spec/depmag_spec.md:1673–1676` at `539f6a3`, and the example at `:1683–1695`). The gap
  reason had offered a second route, a ruling that the row withdraws the
  permission under incomplete attribution; this ruling declines that route.
  Gap batch 6 built the fixture, `impactlocal`, and registered the row on it.
- **2.** For "a file argument", a fixture's file argument is the row's own
  case. §4.3.1 defines the case as a species, not a path: "the synthetic
  file-argument package, `command-line-arguments`, which carries `Match` and
  a null `Module`". Any `.go` file in any fixture produces it, and
  `versioned` is a real repository fixture under Q1 of the first set. The
  row's `./cmd/depmag/main.go` is illustrative, written when the tool took
  bare patterns. So the row is partial on its naming clause only: that the
  diagnostic names `command-line-arguments` and the missing module, as the
  stdlib-only row's test does for `fmt`. The record's note, not the ruling's
  words: the passage was read before being built on, and it is in §4.3.1 as
  relayed (`spec/depmag_spec.md:906–907`). The ruling answers the QUESTION
  the row's gap reason carried and moves the row from doubt to partial, in a
  commit of its own, before any test is added for the naming clause. That
  commit is `7f73f76`; gap batch 6 then closed the clause on `versioned` and
  registered the row.

## Direction of 2026-10-08 and ruling of 2026-10-09

### Gap batch 7: 1 — a test-written overlay

Given in the brief that opened gap batch 7, and in the brief that refused
the registration's reading of it.

- **1.** The direction of 2026-10-08: a test-written overlay is test input,
  on the footing the registry's `writtenConfig` reading gives a
  configuration the test writes. The registration, at `d233a77` and
  `4a66a52`, extended it: it read a copy of a committed fixture holding a
  written overlay as satisfying the owner's ruling of 2026-10-03, gap batch
  5: 1, whose bound names the committed fixture plus the configuration, and
  recorded that extension as its author's, "recorded for the owner to
  confirm or refuse". **The owner refuses it, 2026-10-09.** The ground: the
  overlay's bytes were assembled from `t.TempDir()` paths, and the test
  asserted the recorded digest equal to the sha256 of exactly those bytes,
  so the identity under test differed on every run and on every machine and
  could not be inspected as a checked-out fixture. The replacement source
  was a literal string and reconstructable; the overlay JSON was not. So
  §11's overlay row must rest on committed, inspectable input. The row stays
  registered throughout, with no `gaps` entry and no change to `gapBudget`;
  the repair and this record land in one commit; and §11's corpus gate is
  closed until the repair is verified and accepted (D36). The record's
  note, not the ruling's words: both reviews of `4a66a52` asked that this
  record carry the direction of 2026-10-08, and until this entry it did not.
  The record's note, not the ruling's words: the footing the row now rests
  on is the committed fixture `overlayplain`, which is `vendorplain` with
  three files added: `ov.json`, whose entry is relative to the module root;
  `ovcmdv.json`, whose entry is relative to `cmd/v`, because the Go command
  takes an overlay's relative entries in its own working directory and the
  test runs it from both; and `_overlay/main.go`, the replacement, which
  drops the `corp.example/auth/jwt` import and lies where `./...` does not
  reach. The test copies the fixture and writes nothing into the copy or
  outside it; the digests it asserts are literals, each checked against the
  sha256 of the committed file in the source tree. `vendorplain` itself was
  left unchanged, since other tests collect it on `./...`.

## Record note of 2026-10-29

### "`go.work` workspace, target spanning two modules": byte order implemented, not discriminated

The record's note, not a ruling: it changes no reading, registration, test
or fixture. Relayed from the owner's brief of 2026-10-29, which carried the
completion inventory's result, and checked against the current test and
source by the session that filed it, by reading alone.

The row asks that reversed and repeated target patterns "give one entry per
distinct rendered string in byte order" (`spec/depmag_spec.md:3129`).

- `TestTargetIsSortedAndDeduplicatedAndTheTypedPatternsAreKept`
  (`internal/collect`) expects the target `./app/...`, `./sib/...`. Byte
  order and path-component order put that pair in the same order, so the
  test establishes an ordering and does not tell the two apart.
  `TestSurfaceTakesAMultiPatternTarget` (`cmd/depmag`) expects the same pair
  on the same fixture.
- `./a-b/...` and `./a/b/...` are a distinguishing pair: by byte, `-` sorts
  before `/`, so `./a-b/...` comes first; by path component, `a` sorts
  before `a-b`, so `./a/b/...` comes first.
- By source inspection, not by a run, the implementation sorts the rendered
  strings in byte order, `slices.Sort(out)` (`internal/collect/target.go:215`),
  and then removes repeats.

So the required property is implemented, by reading, and this test does not
discriminate it. No fixture holding the distinguishing pair has been
written or executed, and nothing here is a runtime measurement.

The row's own reading is the `reading` of its entry in the registry,
`internal/docs/matrix_test.go`, under the key "`go.work` workspace, target
spanning two modules". That reading does not state this limitation. The
records-only change that added this note does not edit that test file. The
follow-up, to add the discriminating assertion and update the row's own
reading beside it at the next edit of that file, is recorded in
`CARRIED-FINDINGS.md` under *Coverage follow-ups outside the D52 ledger*.
The row's
other obligations, which the registry's reading records as asserted, are
not in question here. Nor does this note reinterpret an accepted corpus
result or show that §11's corpus gate failed when it was passed.

*Later status.* The discriminating assertion is
`TestTargetSortsInByteOrderNotPathOrder` (`internal/collect`), in
`289c7ffb33929fc9be700bec47f5e1ce9f4fcbbb`, with the row's reading updated
beside it; the paragraphs above are kept as the note was written.
