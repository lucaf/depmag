# ADR-0007 — `who --packages`: package-keyed owner detail for a module subject

**Status:** Proposed
**Date:** 2026-10-30

## Decision question

§6.1 declares `--packages`, "per-package detail for a module subject (§6.4)",
and §6.4 ends: "Module-level `who` summarizes at module granularity.
Per-package detail is available behind `--packages`." This build refuses the
flag by name, with exit 2. What must `who --packages` report, for which
subjects, and what does `--json --packages` write?

Most of the answer is already fixed by the specification. This record
separates what is settled from the four questions that are not, and
recommends an answer to three of them. It makes no recommendation on the
JSON question (U3). There it sets out what the cited authority supports and
what each reading would cost.

Citations are to `spec/depmag_spec.md` at `3c0f22a5c9acfdc36194be4684d5ff841eb8916c`
(sha256 `9d98d6837ecfaf12c4e7629994d3f733eb72cd34a6a62f1bfe8786455ef9e17b`).
They give line numbers there, with the quoted text beside them.

## Context

### What the build does today

- `cmd/depmag/main.go:213-227` refuses `--packages` and `--all-paths`, after
  collection. It prints `depmag: --packages is not available in this build.`
  and exits 2. With `--json` it writes no document. Measured on
  `whoincomplete/app`, `who --packages ./cmd/app corp.example/y` and the same
  command with `--json` both exit 2, and both write 0 bytes to stdout.
- Tests pin that refusal: `cmd/depmag/main_test.go:220-221` and `:400`, and
  `cmd/depmag/printed_test.go:201`. `README.md:8` states it as well.
- `reach.Who` (`internal/reach/who.go`) resolves the subject at variant
  identity. It reads `owners(p)` off step 6's `Attribution.Owners`, which
  is keyed by variant `PackageID`. `collect.WhoReport`
  (`internal/collect/who.go`) aggregates by underlying path in
  `aggregateWho` and projects in `projectWho`. Both functions already build
  `reached[root] = set of subject paths`. Per-package detail is the transpose
  of that map, `path -> set of roots`, built from the same `owners` map.
  **No new graph computation is needed.**
- The text reporter (`internal/report/who.go`) prints the owners in
  root-path order, each with a projected count and one shortest path, and
  then the overlap note. The JSON reporter (`internal/report/document.go`,
  `whoOwnersPayload`) emits `distinct_packages` and
  `owners[{root, subject_packages_reached, shortest_path}]`. It emits no
  per-package owner sets.

### Governing passages (quoted)

- §4.8, 1238: `owners(p) = { X : p ∈ R_X }`.
- §4.8, 1248-1250: "`p` above is the package path, not the node. A path's
  owners are the union of the owners of its variants. A path is ownerless
  only when no variant of it has an owner".
- §10.3, 2615: "A path's owner set is merged the same way (§4.8)."
- §6.4, 1632: "Per-owner package counts overlap. The distinct total must be
  shown alongside them so `8 + 11 + 4` is not read as 23."
- §6.4, 1573-1575: a subject that is not external gets "no owners, no package
  count and no removal condition, and no zero or empty list in their place."
- §6.4, 1662 and 1670: "Default: one shortest explanatory path per owner." and
  "Exhaustive enumeration is available behind `--all-paths` and is never the
  default."
- §8.2, 2081-2085: `OwnerResult { Root; SubjectPackagesReached int;
  ShortestPath []PackageID }`. The shortest path belongs to the owner.
- §10.2, 2544-2552: ownership "is computed in `G_test` and is not projected";
  "The package counts are projected"; "an owner that reaches only runtime
  packages of the subject stays listed with a count of zero."
- §8.4, 2223-2226: "Under `--tests=only`, `distinct_packages` and each owner's
  `subject_packages_reached` are projected (§10.2), so an owner can reach 0".

The JSON passages are quoted in full under U3.

## Settled requirements

Each item below follows from the cited authority. None is a new decision.
Items marked *inference* are my reading and are flagged for review.

- **S1. The rows are keyed by package.** The detail has one row for each
  package path in the subject's reported distinct packages, and each row
  carries `owners(p)` (§4.8, 1238). A package with `owners(p) = ∅` gets a row
  that states it is ownerless. It is not left out. A view keyed by owner,
  listing the packages each root reaches, would drop such a package without
  saying so. `onlyownerless` below shows this happening.
- **S2. Owner sets are path unions.** A row's owner set is the union over the
  package's variants (§4.8, 1248-1250; §10.3, 2615). It is never taken from
  one chosen variant. Rows are keyed by underlying import path, never by a
  variant `PackageID`.
- **S3. No new ownership computation.** The rows read the same
  `Attribution.Owners` that the per-owner counts already read. Every owner
  count therefore equals the number of rows containing that owner. That is
  an identity, and the tests assert it.
- **S4. Subjects that are not external.** The `not_third_party` answer is
  unchanged, in both text and JSON. It gains no per-package section and no
  zero or empty list (§6.4, 1573-1575; §8.4, 2239-2241). U2 decides only
  whether the flag is *accepted* in this case. The output rule is already
  fixed.
- **S5. Paths do not change.** Each owner keeps exactly one shortest path, as
  today (§6.4, 1662; §8.2). The detail adds no path per package and no new
  way of choosing paths. `--all-paths` stays refused, including alongside
  `--packages`.
- **S6. The distinct total stays on screen.** The distinct total appears next
  to the overlapping per-owner counts (§6.4, 1632). The per-package section
  states that each package is listed once.
- **S7. `--tests=only`.** Owner sets are computed in `G_test` and are not
  projected (§10.2, 2544). Owners whose projected count is zero stay listed,
  with that count (§10.2, 2550-2552; §8.4, 2225). *Inference:* the rows are
  the projected `distinct_packages`. §10.2 projects "the subject's distinct
  package count", and the rows are the set behind that count. Listing runtime
  packages would make the row count disagree with the distinct total printed
  next to it. One consequence: an owner whose projected count is 0 appears in
  no row.
- **S8. Defaults and subject resolution do not change.** Without
  `--packages`, every screen and every document stays byte-identical. Subject
  resolution and its precedence, including the O4 class-before-ambiguity
  ordering, are untouched. `--packages` does not imply `--module`.
- **S9. Ordering.** Rows follow canonical package order: ascending, byte by
  byte (§8, 2004-2005). Owners within a row follow root-path order, as the
  owner list does (§8.4, 2142; `internal/report/who.go`, "Owners are listed
  in root-path order").

## Unresolved decisions

### U1. `--packages` on a package subject

§6.1 describes the flag as detail "for a module subject" and says nothing
about package subjects. Neither §6.4 nor any ADR covers the case. It arises
from `--package`, and also from auto-detection resolving to a package (§6.4
rule 1). A user cannot always tell in advance which way auto-detection will
go.

**Recommended:** accept the flag and exit 0. The per-package section has
exactly one row, the subject path, with its owner set. Under `--tests=only`,
the section reads `none` when the package is not test-only. Every other
part of the screen is as without the flag. Under JSON, see U3.

**Alternative:** exit 2 with this diagnostic on stderr and no document:

```text
depmag: --packages gives per-package detail for a module subject; <subject>
resolved as a package, whose owners are listed without it. Re-run without
--packages.
```

**Grounds for the recommendation.** The detail for one path is well defined
(S1, S2), so answering it ignores nothing. Exit 2 means "analysis or
configuration error" (§6.1, 1415), and this situation is neither. A refusal
would also make the flag's exit status depend on how the subject resolved.

### U2. `--packages` on a subject that is not external

The output is settled by S4. What remains open is whether the flag is
accepted.

**Recommended:** accept the flag and exit 0. Text and JSON are byte-identical
to the same command without `--packages`. The answer already states that the
subject "has no owner set, which is not the same as having no owner"
(`internal/report/who.go`, `notThirdParty`), and that statement is what a
per-package owner question returns here. O4 made this a well-formed question
answered with exit 0 (PENDING-DECISIONS O4). Refusing only when `--packages`
is given would bring back an exit 2 that depends on the subject's class.

**Alternative:** exit 2, with a message saying per-package owner detail
exists only for third-party subjects.

### U3. What `--json --packages` writes

The question is whether §8.4 *requires* a new emitted view, or whether the
existing document and join already carry the detail. Neither reading is
favoured below.

**The passages, quoted at `3c0f22a`:**

- **P1. The join, §8.4, 2150-2159.** "Every other package identifier in a
  payload is an underlying package path (§10.3) … Apart from a
  `not_third_party` reading's `module`, an `impact` or `who` payload does not
  say which module a package belongs to, and an `impact` payload carries no
  owner sets. What those screens read beyond their payload is in the
  `surface` document with the same identity (§8.3): a package's module and
  variants from `packages`, matched on `path`, and, for a package in a
  payload's `reachable_packages`, `lost_packages`, `retained_by_root`,
  `retained_via_local` or `distinct_packages`, `owners(p)` as the roots whose
  `reachable_packages` contain `p` (§4.8)."
- **P2. The emission test, §8.4, 2189-2192.** "Beyond those three, a view is
  emitted when deriving it from the document would restate a rule of this
  specification, as §3.5's predicates are, and not when it is a union or a
  count of what the document already carries."
- **P3. The boundary, §8.3, 2090.** "JSON exposes the same semantic objects
  the text reporter consumes."
- **P4. Ownerless information, §8.4, 2192-2195.** "So `external_modules` is
  emitted, since which packages are ownerless is in no document (§4.8 emits
  their count) and recovering them restates reachability, under
  `--tests=only` from a `P_runtime` no document carries".
- **P5. The restriction, §8.4, 2246-2249.** "Nothing else is emitted: not
  `F0`, the per-pattern provenance (§8), the analysis-level results the
  reported ones are built from (§10.3), Go's `Main` flag … or the Go
  command's load errors".

**What each passage supports:**

- **P1** names `owners(p)` for a package in `distinct_packages` as
  something the `who` screen reads beyond its payload, from the `surface`
  document with the same identity, and cites §8.3 for it. That is exactly
  the per-package detail. P1 already specifies how the screen obtains it.
- **P2.** On the join, each row is a membership filter over lists the
  documents carry: `{ row.root : p ∈ row.reachable_packages }`. It restates
  no rule. **Path versus variant:** the surface rows' `reachable_packages`
  are already aggregated by path by the producer (§10.3, 2608-2615), which
  applies the union rule of §4.8. A consumer of the join never sees variants
  and restates neither rule. Restating would happen only if a consumer
  rebuilt owner sets from `surface.packages` at variant identity, and the
  specified join does not do that.
- **P3** supports emission when it is read *per document*: the
  `--packages` text reporter would consume per-package owner sets that the
  `who` document does not carry. P1, however, cites §8.3 as the way that
  boundary is met for data "beyond their payload". The build already
  depends on that reading twice. `impact`'s text "also reachable through"
  block reads owner sets that the `impact` payload "carries no" of (P1). The
  `who` direct-root note reads a package's module, which a `who` payload
  "does not say" (P1).
- **P4** concerns the *target's* ownerless set. Recovering that set needs
  reachability over `surface.packages`. The *subject's* ownerless packages
  are already recoverable from carried data, as `distinct_packages` minus
  every row's `reachable_packages`. In `ownerless/app` the join returns
  `[]` for both `corp.example/e` and `corp.example/e/sub`. An emitted owner
  map would therefore expose nothing that is absent from the document pair
  today. It would expose something absent from the `who` document *alone*.
- **P5** rules out unlisted emissions. Under either reading, the
  per-package detail is emitted only if §8.4 is amended to name it.

**Where the readings conflict.** P3, read per document, against P1, which
treats the identity-joined pair as the place where §8.3 is satisfied for
`impact` and `who`. P1 names `distinct_packages` and `owners(p)` explicitly.
P2 says that a derivation which is a filter of carried lists is not emitted.
The cited authority, read together, therefore supports J1 below without
amendment. A per-document reading of P3 supports J2. Choosing between them
is the owner's decision.

**Measured to check that the join is enough.** At `3c0f22a` with go1.27.1,
I ran `depmag surface --json` and `depmag who --json --module` with the same
flags. The identities were equal field for field. I computed
`owners(p) = { r.root : p ∈ r.reachable_packages }` for every `p` in
`distinct_packages`. Coverage was six fixtures under all three `--tests`
modes, plus `onlyownerless` subject `corp.example/t` under include and only.
That gives the rows of the table under *Worked membership*. In every case,
each owner's `subject_packages_reached` equalled the number of joined rows
containing that owner. For every package in the projected rows, the joined
set also equalled the owners list of `who --json --package` for that package.
The scratch harness that ran this has been discarded. To reproduce, run the
two commands above from the fixture directory and evaluate the formula.

#### J1: no emitted field

`who --json --packages` is accepted and writes a document byte-identical to
`who --json`. The detail is the P1 join. §8.2 and §8.4 need no amendment,
the schema does not change, and `schema_version` stays 1. For `not_third_party`
the document carries only its own fields (S4). Cost: a consumer that wants
the detail needs a second run (`surface --json`) with the same identity.
That is the same cost `impact` consumers already accept for owner sets.

#### J2: an emitted view

Example payload for `whoincomplete/app`, `who --json --module ./cmd/app
corp.example/y` (other keys unchanged):

```json
"package_owners": [
  { "package": "corp.example/y/p1", "owners": ["corp.example/a", "corp.example/b"] },
  { "package": "corp.example/y/p2", "owners": ["corp.example/b"] }
]
```

An ownerless package is emitted with `"owners": []`. That is permitted,
because the subject is external and S4 does not apply. Under `--tests=only`
the rows are the projected `distinct_packages` and `owners` is not projected.

J2 requires these amendments:

1. §8.4's `"owners"` bullet (2222-2227) names `package_owners`, its shape,
   its order and its `--tests=only` rule.
2. P1 (2155-2158) removes `distinct_packages` from the join list. Otherwise
   the document pair holds `owners(p)` twice: the "two sources" that §8.1
   (2029) and §16 principle 24 forbid.
3. P2's paragraph (2189-2198) gains the ground for emitting a view that is
   not a restatement. As P2 stands, a filter of carried data is not emitted,
   so P2 has to be qualified or P3 cited as an overriding ground.
4. §8.2 (2065-2086) gains nothing if the view is derived, like
   `SharedPackages()` in §8.1. A field may not be stored in parallel (§8.1,
   2029). A method line beside `OwnerResult` would declare the derivation.
5. Either sub-variant below needs one further amendment.

**J2a — always emitted.** Every `owners` document changes shape, including
default `who --json`, which breaks S8 for JSON. §8.4, 2130-2131 says
`schema_version` "says what shape a document has", and it is "one integer for
the whole document, whatever the command". Bumping it to 2 would also change
every `surface` document. Accepted ADR-0005 (lines 710 and 742) and the code
implementing it (`internal/corpusownership/document.go:122`,
`internal/corpusreport/evidence.go:580`) refuse any `schema_version` other
than 1. A bump therefore also requires amending ADR-0005, which is Accepted.
Not bumping leaves two `who` shapes under version 1, against 2130's
"says what shape". Neither choice is free, and the owner decides.

**J2b — emitted only with `--packages`.** The document's shape then depends
on an argument that is in neither its identity (2122-2124) nor its content.
Every current omission exception is decided by a field of the document,
e.g. `test_only` "as `effective_context` determines" (2226-2227). J2b needs a
new exception sentence in §8.4 (2134-2139), but no `schema_version`
question arises for defaults.

### U4. The terminal layout

This is presentation. §6.4 fixes no layout, and the owner approves the one
recommended below.

## Recommended terminal contract

Without `--packages`, nothing changes (S8). With `--packages`, an external
subject's screen is the default screen plus one section. The section goes
after the direct-root owners block and its overlap note, and before
`Ownership`. Everything else is unchanged: scope, subject, total, owners with
counts and paths, ownership, `INCOMPLETE`, removal condition, direct-root
note, local bucket, configuration and findings.

```text
Per-package owners
  <N> reachable package(s) in this module, each listed once
  <package path>
    <root>
    <root>
  <package path>
    ownerless: no direct root reaches it
```

- For a package subject, "in this module" reads "at this import path", as on
  the existing screen.
- Under `--tests=only`, the header is `Per-package owners on the test-only
  surface`. The count line adds "on the test-only surface". When no row
  remains, the section reads `none: no package of this <kind> is on the
  test-only surface`. This is a statement about an external subject, and the
  zero total is already printed above it.
- No count is printed per row, and no row is summed. The count line repeats
  the distinct total that S6 requires.
- Each row names roots only. A row is not a per-package removal condition
  or a completeness statement. Those remain stated once, for the subject.

## Worked membership

Each row was hand-computed from the fixture sources under
`internal/collect/testdata/`. The measured join and the package-subject
comparison (U3) agree with every row.

| fixture, target, subject (`--module`) | mode | rows `package -> owners(p)` | per-owner counts | distinct |
|---|---|---|---|---|
| `whoincomplete/app ./cmd/app corp.example/y` | exclude | `y/p1 -> {a, b}`, `y/p2 -> {b}` | a 1, b 2 | 2 |
| `onlyownerless/app ./... corp.example/e` | include | `e -> ∅`, `e/et -> {e}` | e 1 | 2 |
| `ownerless/app ./cmd/app corp.example/e` | exclude | `e -> ∅`, `e/sub -> ∅` | (no owners) | 2 |
| `onlysurvive ./app corp.example/m` | exclude | `m -> {m, r}` | m 1, r 1 | 1 |
| `onlysurvive ./app corp.example/m` | include | `m -> {m, r}`, `m/m2 -> {m}` | m 2, r 1 | 2 |
| `onlysurvive ./app corp.example/m` | only | `m/m2 -> {m}` | m 1, **r 0** | 1 |
| `localvariant/app ./... corp.example/e` | exclude | `e -> {x}` | x 1 | 1 |
| `localvariant/app ./... corp.example/e` | include | `e -> {x, y}` | x 1, y 1 | 1 |
| `localvariant/app ./... corp.example/e` | only | (none) | x 0, y 0 | 0 |
| `ownedvariant/app ./... corp.example/e` | exclude | `e -> ∅` | (no owners) | 1 |
| `ownedvariant/app ./... corp.example/e` | include | `e -> {y}` | y 1 | 1 |
| `onlyownerless/app ./... corp.example/t` | only | `t -> ∅` (test_only true) | (no owners) | 1 |

Package paths are abbreviated after `corp.example/`. Owners are module paths
under `corp.example/`.

How each required case is covered:

- **Different owner sets, and a package shared by two roots.**
  `whoincomplete`: `main` imports `a` and `b`, and `tools` is `local`.
  `R_a = {a, y/p1}`, `R_b = {b, y/p1, y/p2}`, so `y/p1` has `{a, b}` and
  `y/p2` has `{b}`. The counts 1 + 2 sum to 3, while the distinct total is 2.
  `tools -> y/p1` makes the subject `INCOMPLETE`, and still no package is
  ownerless. The subject-level qualification and per-package ownership are
  independent.
- **An ownerless package inside an owned subject.** `onlyownerless`
  under include: `lib2_test [lib2.test]`, a clause-2 seed, imports `e/et`.
  That is an entry edge of root `corp.example/e`. `e` is imported only by
  `tools` (`local`). An owner-keyed view would print only `e/et`, under root
  `e`, with count 1 of 2, and omit `e`. A package-keyed view states it. A
  wholly ownerless module: `ownerless`.
- **A package that is in the test-only surface.** `onlysurvive`: `m/m2` is
  imported only by `app_test`, so `P_test_only = {m/m2}` and `test_only`
  is false (the runtime load reaches `m`). `onlyownerless` `t` under only is
  test-only and ownerless, with `test_only` true.
- **Variant aggregation.** `localvariant` under include has two nodes for
  path `e`. `corp.example/e` is reached from `x`, and from `l` (`local`).
  `corp.example/e [example.com/lv/app/a.test]` is reached from
  `y [a.test]`, which is reached from `a_test [a.test]`. These are
  `x -> e` and `y [a.test] -> e [a.test]`, measured from `surface.packages`.
  The path's owners are `{x} ∪ {y} = {x, y}`. Taking either node alone gives
  a wrong set. `ownedvariant` under include is §4.8's "too narrow" case. The
  base node `e` is reached only through `l` (`local`), and the variant node
  is owned by `y`. The path is owned, `{y}`, and is not ownerless, while the
  same path under exclude is ownerless.
- **`--tests=only` with a zero owner and nonempty rows.** `onlysurvive`
  under only. `r` stays listed with `subject_packages_reached` 0, because
  `r -> m` reaches only a runtime package. The rows are `{m/m2 -> {m}}`, and
  `r` appears in no row. `r`'s shortest path `[r, m]` ends outside the rows,
  as it does today (MILESTONE-0011's note).
- **Comparison with package subjects.** For every package that is in the
  rows, the row's set equalled the owners of `who --package` for that
  package. Of the 28 package-and-mode combinations measured, 20 had the
  package in the rows, and all 20 agreed (S3). It follows
  from current semantics: both are `⋃ owners(variant)` over the same path. It
  does *not* hold for a package that is outside the rows. Under only,
  `who --package ./app corp.example/m` in `onlysurvive` lists owners
  `{m, r}`, each with count 0, while the module's rows omit `m`. This is S7:
  owners are not projected, and the rows are.

No new fixture is needed. Every case above is an existing registered
fixture. Ordering is exercised by `whoincomplete`, where root order (a, b)
differs from count order (b, a), and by `onlyownerless`, where `e` sorts
before `e/et`.

## Proposed specification text (only if U1-U3 are accepted as recommended, with J1)

This replaces the last paragraph of §6.4 (1672). §6.1, §8.2 and §8.4 are
unchanged under J1. Under J2, the amendments listed under U3 are needed
instead of the last sentence below.

<!-- proposed-spec-text:begin -->
```text
Module-level `who` summarizes at module granularity. Per-package detail is
available behind `--packages`: one row per package of the subject's reported
distinct packages, in canonical package order, each naming `owners(p)` (§4.8)
in root order, an ownerless package stated as such rather than omitted. Under
`--tests=only` the rows are the projected packages and each owner set is
`G_test`'s, not projected (§10.2). A package subject's detail is its one row.
A subject that is not external is answered as above, with or without the
flag. Paths are unchanged: one shortest path per owner. `--json` writes the
same document with or without `--packages`; a package's owners are the
`distinct_packages` join of §8.4.
```
<!-- proposed-spec-text:end -->

## Alternatives considered

- **Detail keyed by owner** (each root followed by its packages). Rejected by
  S1, because it loses ownerless packages silently.
- **One path per package.** Rejected by S5. It is a new path selection that
  belongs neither to `OwnerResult` nor to `--all-paths`.
- **Keeping the refusal.** It leaves §6.1's grammar and §6.4's sentence
  unimplemented, and it is not the selected feature.
- U1, U2 and U3 alternatives are given in place above.

## Consequences

### Positive

- §6.4's last sentence is implemented with no new graph computation (S3).
- Ownerless packages inside a module become visible per package.

### Negative / tradeoffs

- A large module produces a long section. No cap is proposed, because a cap
  would omit packages without saying so, against S1. `impact`'s ten-edge cap
  covers a default screen. This section appears only on request.
- A reader may take a row's roots as that package's removal condition. The
  layout states the condition only once, for the subject (U4).
- Under J1, a JSON consumer needs a second document to get the detail.

### Compatibility / migration

- Default outputs do not change (S8). Under J1, `--json` documents do not
  change. Under J2, see J2a and J2b.
- When the feature is implemented, the refusal tests named under *Context*
  and `README.md:8` change. They are not changed by this record.

## Implementation scope (after acceptance; not authorized now)

1. `cmd/depmag/main.go`: stop refusing `--packages`, keep refusing
   `--all-paths` (including the two together), and pass the flag to the
   reporter.
2. `internal/collect/who.go`: `WhoReport` gains the per-path owner sets for
   its reported packages. These are the transpose built in `projectWho` from
   the same `owners` map, so that the counts and the rows cannot disagree.
3. `internal/report/who.go`: the section above, printed only for the
   `owners` answer with the flag set. `notThirdParty` is untouched (S4/U2).
4. JSON: under J1, no change. Under J2, the field and the amendments listed
   under U3.
5. `README.md:8`.

## Acceptance tests (to be written at implementation)

- **Preservation controls.** For every target in
  `cmd/depmag/printed_test.go`, in every mode, `who` text and `who --json`
  without `--packages` stay byte-identical to `3c0f22a`'s output. Under J1,
  `who --json --packages` is byte-identical to `who --json`.
- **New behaviour, by membership.** For each row of the table above, assert
  the exact row set and order, the exact owner set and order for each row,
  and the ownerless wording. Counts are asserted in addition to rows and
  never instead of them.
- **Properties, across every printed target, mode and external module.**
  The union of the rows equals the reported distinct packages, with no row
  missing and none duplicated. Each owner's count equals the number of rows
  containing it. Each row's set equals the P1 join over `surface --json` of
  the same identity. For each package in the rows, the row's set equals the
  owners of `who --package` for that package.
- **Subject handling.** A package subject gets one row (U1 as decided).
  `not_third_party` subjects (`localboundary`, `mixedlocal`, `dupimport`
  stdlib, `versioned`) produce output identical to the run without the flag
  (U2 as decided). Ambiguous and unreachable subjects keep exit 2 and their
  current messages. `--packages --all-paths` exits 2 and names `--all-paths`.
- **`--tests=only`.** The `onlysurvive` rows, the zero owner `r` that is
  listed and in no row, and `test_only` false. The `localvariant` empty
  section. The `onlyownerless` `t`, ownerless, with `test_only` true.

## Sequencing

1. The owner accepts or rejects this reviewed proposal candidate while the
   ADR is still `Proposed`.
2. The owner decides U1-U4. If the decisions need specification text (the
   §6.4 paragraph, plus the U3 amendments under J2), the owner adopts it
   together with this ADR's `Accepted` status, as one change on `main`.
3. Implementation starts on a fresh candidate from that updated `main`.

Applying a specification commit to `main` first would make this candidate no
longer fast-forwardable. It should therefore be accepted first, or
superseded, rather than rebased.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.
