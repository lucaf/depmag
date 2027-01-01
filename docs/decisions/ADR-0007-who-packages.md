# ADR-0007 — `who --packages`: package-keyed owner detail for an external subject

**Status:** Accepted
**Date:** 2026-10-30

## Owner acceptance

The owner accepted the selected contract (C1-C6, with J1) on 2026-10-30.
Its normative text is the block under *Authority amendment assessment*,
applied to §6.1 and §6.4 of `spec/depmag_spec.md` in the same change as this
status. The specification carries the §6.4 paragraph on one line, as the
paragraphs around it were when it was applied; its words are the block's,
unchanged.
*At ADR-0008's adoption* one sentence of that paragraph, "Paths are
unchanged: one shortest path per owner.", was replaced by ADR-0008's P3. The
block below keeps the text applied on 2026-10-30.

The rest of this record was written and reviewed while it was `Proposed`,
and reads accordingly. The derivations (E, D) and measurements (M) are the
reviewed reasoning for the contract. The planned assertions (A), the
*Implementation scope* and the *Acceptance plan* are non-normative planning
guidance: nothing in them is implemented or verified, and the plan is not
complete.

*Status at ADR-0008's adoption.* The previous paragraph describes this record
when its contract was accepted.
- The `--packages` implementation has since been accepted on `main`, through
  `7032934`. A3's scope was selected by the owner and implemented there; see
  *Proposed completeness cross-check (A3, proposed)*.
- ADR-0008 amends C5 and C6, clarifies C1, whose policy is unchanged, and
  annotates the note above, each marked where it stands. It does not
  implement `--all-paths`. Until that implementation is accepted, the build
  refuses `--all-paths`, with or without `--packages`.
- The planning text below is kept as written.

*Status at ADR-0008's implementation.* Added by a later owner records
correction. The owner accepted ADR-0008's implementation at
`03f94e42999bbb5d157eaa1e7348d8156f5edb57`. Since then `--all-paths` is
answered, alone or with `--packages`. The previous paragraph's "Until that
implementation is accepted, the build refuses `--all-paths`, with or without
`--packages`." is historical. So are these passages, which ADR-0008 lists as
F6-F8 and F10, kept as written:
- *Context*, *What the build does today*, which describes `3c0f22a`, as its
  heading says, refusals included;
- *Implementation scope*, step 1: "keep refusing `--all-paths`, including
  with `--packages`.";
- *Acceptance plan*, *Refusals kept*: "`--packages --all-paths` exits 2 and
  names `--all-paths`.";
- D3's "A zero-count owner stays in the owners block, with its count and its
  shortest path". That still holds without `--all-paths`. With it, the
  screen lists that owner's every path in place of the shortest one, and the
  document keeps `shortest_path` beside `paths` (ADR-0008, AC3).

Three passages written in `515156e` still read as they did then. Two are
summaries that refer to C6: under *Recommended terminal contract*, "Without
`--packages`, nothing changes (C6)."; and under *Compatibility /
migration*, "Without `--packages`, outputs do not change (C6).". They do
not override C6. ADR-0008's adoption,
`ee7490135a7774d612a6add00b9f5dc84f0d9e03`, amended C6's boundary to
"Without `--packages` and without `--all-paths`", so it excludes
`--all-paths`. The third is the *Acceptance plan*'s *Preservation* line,
"`who` without `--packages` is byte-identical to `3c0f22a`'s output". It
does not refer to C6. It is non-normative planning guidance, and the plan's
preamble says condition D replaces its comparisons with "`3c0f22a`'s
output". The implementation accepted at `03f94e4` made the flag available.
This correction annotates the three passages, which were left unchanged by
both of those changes. The policy is unchanged.

*Status at ADR-0010's adoption.* ADR-0010 amends C6 with an exception for the
producer identification it adds to every result, and annotates C6's summaries
and the *Acceptance plan*'s *Preservation*, each marked where it stands. C1 is
unchanged. Producer identification is adopted, not implemented: the program on
`main` reports no producer until ADR-0010's implementation is accepted.

### Disposition of the open acceptance-plan findings

The fixture review of the proposal at
`515156eb4314e0138cdfb8b6527b326e2fb1e85a` left four blocking findings, all
in the acceptance plan:

- N1, CORRECTNESS: the overlapping-counts case is missing from the plan;
- N2, CORRECTNESS: assertion failure paths are not demonstrated;
- N3, CORRECTNESS: the package-subject cases do not discriminate enough;
- N4, AMBIGUITY: the preservation comparison method is unspecified.

The owner accepted their factual substance and contested them as reasons to
keep revising the contract. Each is **owner-resolved for contract adoption;
carried as a required implementation acceptance condition.** None is
repaired here. The semantic and code reviews of the same commit reported no
blocking finding.

### Implementation acceptance conditions

The feature candidate is not accepted until each is verified:

- **A. Overlapping counts (N1).** Under `--tests=only`, `testmodes`
  `./... --module corp.example/both`, or an independently verified
  equivalent: exact memberships, and a distinct total (1) smaller than the
  sum of the per-owner counts (1 + 1). `onlyrows` alone does not show this.
- **B. Package subjects (N3).** `onlyrows --package corp.example/m/p3` and
  `--package corp.example/m/p2` under `--tests=include`; `ownerless
  --package corp.example/e`; the empty projected package subject
  (`onlysurvive --tests=only --package corp.example/m`). Together they
  distinguish a package query from showing every package of its module, and
  catch an omitted ownerless package row.
- **C. Consistency checks (N2).** A1-A3 remain acceptance properties. The
  implementation establishes whether A1 and A2 are structural or executable.
  Each executable check it introduces is tested against a deliberately
  inconsistent input. A3's implication is exercised on a complete subject,
  and the "Too narrow" counterexample to its converse is kept. Exact
  hand-computed memberships stay mandatory; cardinality identities do not
  prove owner assignment.
- **D. Preservation (N4).** The implementation chooses and documents an
  executable comparison that detects an unintended change to default
  output, from independently obtained baseline output or another concrete
  mechanism. Expected output generated only by the new implementation is not
  baseline evidence. The JSON with-and-without-flag and non-external cases
  stay explicit.

### §11 obligations extended at adoption

The adoption extends the *Expected invariant* cells of four existing §11
rows. It adds no row and no registry key: each row's first cell, its key in
`internal/docs/matrix_test.go`, is unchanged.

- `local module on the only path to external code`: ownerless packages keep
  their rows. Its fixture, `ownerless`, has ownerless packages.
- `test-only route passing through a runtime package`: under `--tests=only`
  the rows are the projected packages, with `G_test`'s owner sets and no
  false owner.
- `reverse shared module`: one row per reported package path and no other,
  in package-path order, each with exactly its owners in root-path order,
  an ownerless package kept in its place.
- `reverse package query`: zero or one row, for the package itself.

*Authority amendment assessment* says no fixture-matrix row is required.
That remains true of rows; it does not mean that no §11 obligation is
extended. The existing registrations of these four rows predate
`--packages` and do not establish the added obligations. Their coverage
awaits the implementation, its independent review and the acceptance of
`candidate/who-packages-implementation`. *At ADR-0008's adoption:* that
implementation has been accepted, through `7032934`.

## Decision question

§6.1 declares `--packages`, "per-package detail for a module subject (§6.4)",
and §6.4 ends: "Module-level `who` summarizes at module granularity.
Per-package detail is available behind `--packages`." This build refuses the
flag by name, with exit 2. What does `who --packages` report, for which
subjects, and what does `--json --packages` write?

*Historical quotation.* The two quotations above are the specification text
as it stood at `515156eb4314e0138cdfb8b6527b326e2fb1e85a`. This decision's
adoption replaces that wording in §6.1 and §6.4 with the block under
*Authority amendment assessment*. They are kept as the question was asked,
not as the current specification.

The specification fixes some of the answer and leaves the rest open. The
owner has selected the open parts (C1-C6 below). This record keeps five
kinds of statement apart, and labels each:

- **E — existing requirements:** what the specification at the cited lines
  already requires, quoted.
- **C — proposal choices:** what this record proposes, as the owner directed
  on 2026-10-30. A choice is not claimed to be compelled by the
  specification. Where a rationale is given, it is a reason for the choice,
  not a proof that the alternative was forbidden.
- **D — derived consequences:** what follows from E together with C. Each
  carries its derivation.
- **M — measurements:** what was run, on what, with what result.
- **A — planned assertions:** checks the eventual implementation is to make.
  None is implemented by this record.

Citations are to `spec/depmag_spec.md` at
`3c0f22a5c9acfdc36194be4684d5ff841eb8916c` (sha256
`9d98d6837ecfaf12c4e7629994d3f733eb72cd34a6a62f1bfe8786455ef9e17b`), by line,
with the quoted text beside them.

## Identities used below

Three kinds of identifier occur, and they are not interchangeable.

- **Variant ID.** A node of the analysis graph, `model.PackageID`. Under a
  test-aware load one package can be several nodes, such as
  `corp.example/e` and `corp.example/e [example.com/lv/app/a.test]`
  (§10.3, 2604-2606). Step 6's `Attribution.Owners` is keyed by variant ID.
- **Package path.** The underlying import path a variant ID stands for. Every
  reported package set and count is by path (§10.3, 2604-2606: "aggregated by
  underlying package path only when a count or set is reported"). A path's
  owner set is the union over its variants (§4.8, 1248-1250).
- **Root.** A direct root, named by module path.

`P_runtime`, `P_test` and `P_test_only` are sets of external package paths
(§10.1, 2468-2475). Projection under `--tests=only` intersects a reported set
of paths with `P_test_only` (§10.2, 2540-2556).

Write `Subj` for the subject's reachable package paths in the analysis graph:
`G_runtime` under `exclude`, `G_test` otherwise. Write `D` for the subject's
*reported* distinct packages: `D = Subj` under `exclude` and `include`, and
`D = Subj ∩ P_test_only` under `only`. `D` is the set behind
`distinct_packages` in every mode.

## Context

### What the build does today (source inspection at `3c0f22a`)

- `cmd/depmag/main.go:214-226` refuses `--packages` and `--all-paths` after
  collection, before subject resolution. It prints
  `depmag: --packages is not available in this build.` and returns exit 2.
- One existing test pins that refusal: `cmd/depmag/main_test.go:220-221`, a
  case of `TestWhoAnswersThroughRun` whose exit status is checked at `:229`
  and whose stderr must contain "--packages is not available in this build".
  Two other tests mention the flag without pinning the refusal.
  `main_test.go:400` is in `TestNoCitationInCLIOutput`, which checks only that
  output carries no spec citation. `cmd/depmag/printed_test.go:201`, in
  `TestEveryPrintedCommandRunsAsPromised`, ignores the exit status (`:210`).
  `README.md:8` states the refusal.
- `reach.Who` (`internal/reach/who.go`) resolves the subject at variant
  identity and reads owners from `Attribution.Owners`, keyed by variant ID.
  `collect.WhoReport` (`internal/collect/who.go`) builds the reported result
  by path. `aggregateWho` merges variants by path. `projectWho` computes `D`
  and, for each owner, the number of paths in `D` for which some variant has
  that owner in `Attribution.Owners`.
- The text reporter (`internal/report/who.go`) prints the owners in root-path
  order (comment at `:32`: "§6.4 gives them no order"), each with its
  reported count and one shortest path, then the overlap note (`:96-97`),
  then `Ownership` (`:100`). The JSON reporter
  (`internal/report/document.go`, `whoOwnersPayload`) emits
  `distinct_packages` and `owners[{root, subject_packages_reached,
  shortest_path}]`, and no per-package owner sets.

The per-package owner sets are therefore available without new graph
computation. For each path `p ∈ D`, the row's owners are the union of
`Attribution.Owners[v]` over the subject's variants `v` with path `p`. This
is not the inverse of the per-owner map: that map has no entry for a path no
owner reaches, while the detail has a row for it (C4).

### Governing passages (quoted in full)

**§4.8, completeness and owner sets, 1217-1255.**

> Completeness is **not** "some reachable `local` module imports an external
> package". That condition is both too broad and too narrow. […]
> Too narrow, because a package may be reachable *both* through a root and
> through `F0 -> L -> E`. It has an owner, yet a path exists that no root
> controls.
>
> The correct definition is stated on the owner sets the tool already
> computes:
>
> `owners(p) = { X : p ∈ R_X }`
> `ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅`
>
> A package with no frontier-root owner is **ownerless**: every path to it
> leaves `F0` through an unresolved `local` module. […]
>
> Under a test-aware load one package can be several variant nodes (§10.3),
> and `p` above is the package path, not the node. A path's owners are the
> union of the owners of its variants. A path is ownerless only when no
> variant of it has an owner, and `ownership_complete` is judged on those
> merged owner sets, one per reachable external package path. A variant
> reached only through a `local` module does not make its package ownerless
> when another variant of the same package has a root owner: that is the
> "too narrow" case above, with the two routes arriving at different
> variants of one package.

**§4.8, `who` under incomplete attribution, 1294-1296.** "When an external
subject has any reachable path that is not root-owned, `who` states it, and
its removal condition is explicitly qualified".

**§6.1, 1404.** `--packages      per-package detail for a module subject   (§6.4)`

**§6.4, subject resolution, 1555-1560.**

```text
1. exact reachable package match   -> package query
2. exact reachable module match    -> module query
3. both match                      -> report ambiguity, require --package / --module
4. no match                        -> error, with near candidates if cheap to compute
```

**§6.4, 1594-1602.** "Rule 3 is applied after the class of each reading is
known. […] When exactly one reading is `external`, the ambiguity is reported
and only that reading's `--package` or `--module` form is offered. When both
are `external`, rule 3 applies as written. Subject kind is never inferred
from path shape or slash count."

**§6.4, a subject that is not external, 1573-1575.** "It reports no owners,
no package count and no removal condition, and no zero or empty list in
their place."

**§6.4, 1632.** "Per-owner package counts overlap. The distinct total must be
shown alongside them so `8 + 11 + 4` is not read as 23."

**§6.4, 1662 and 1670.** "Default: one shortest explanatory path per owner."
"Exhaustive enumeration is available behind `--all-paths` and is never the
default."

**§6.4, 1672.** "Module-level `who` summarizes at module granularity.
Per-package detail is available behind `--packages`."

**§8, canonical package order, 2003-2005.** "in canonical package order —
ascending by `PackageID` at variant identity, compared byte by byte". This
definition is stated for `matched_packages`, at variant identity.

**§8.2, 2065-2086.** `OwnershipResult { SubjectKind; Subject;
DistinctPackages []PackageID; Owners []OwnerResult;
RequiresAllOwnershipPaths bool; Complete bool // no unowned path reaches the
subject; UnresolvedBoundaries []ModuleID // local boundaries on unowned paths
}` and `OwnerResult { Root ModuleID; SubjectPackagesReached int;
ShortestPath []PackageID }`.

**§8.3, 2090.** "Analysis never depends on reporting. Result types are the
interface between them, and terminal formatting never leaks into the model.
JSON exposes the same semantic objects the text reporter consumes."

**§8.4, list order, 2140-2143.** "Package lists are in canonical package order
(§8), module lists in module-path order, `roots` and `owners` by root, module
rows by module, edges by tail then head, and `shortest_path` in path order."

**§8.4, the join, 2149-2159 (P1).** "Every other package identifier in a
payload is an underlying package path (§10.3), which may stand for several
variant nodes. Apart from a `not_third_party` reading's `module`, an `impact`
or `who` payload does not say which module a package belongs to, and an
`impact` payload carries no owner sets. What those screens read beyond their
payload is in the `surface` document with the same identity (§8.3): a
package's module and variants from `packages`, matched on `path`, and, for a
package in a payload's `reachable_packages`, `lost_packages`,
`retained_by_root`, `retained_via_local` or `distinct_packages`, `owners(p)`
as the roots whose `reachable_packages` contain `p` (§4.8). The join does not
reach an entry edge's ends or a `shortest_path`, which are not projected."

**§8.4, projection, 2172-2180.** "Under `--tests=only` the reported sets are
projected (§10.2): the rows, the module rows, `external_modules`,
`root_still_reachable`, `root_owners_after` and
`ownerless_external_packages`, and `unresolved_local_boundaries` holds the
boundaries on paths to the projected ownerless packages.
`ownership_complete` is not projected; it is judged on everything the target
reaches with its tests. Nor is `entry_edges_removed` […]".

**§8.4, emitted views, 2189-2198 (the emission test).** "Beyond those three, a
view is emitted when deriving it from the document would restate a rule of
this specification, as §3.5's predicates are, and not when it is a union or
a count of what the document already carries. So `external_modules` is
emitted, since which packages are ownerless is in no document (§4.8 emits
their count) and recovering them restates reachability, under
`--tests=only` from a `P_runtime` no document carries; and the target's
external package count is not […]. §5.2's grouping is presentation and is
not emitted."

**§8.4, the `owners` answer, 2222-2233.** "`"owners"`: an external subject.
§8.2's result as reported, with `subject_kind` and `subject`. Under
`--tests=only`, `distinct_packages` and each owner's
`subject_packages_reached` are projected (§10.2), so an owner can reach 0,
and `test_only` states whether no package of the subject is in `P_runtime`;
in other modes `test_only` is omitted, as `effective_context` determines.
§8.2's `Complete` and `UnresolvedBoundaries` are emitted as
`all_paths_root_owned` and `unowned_path_boundaries`. They are about paths
to this subject, while §4.8's `ownership_complete` and
`unresolved_local_boundaries`, in the same envelope, are about ownerless
packages in the target. A subject with root owners can still be reachable
along a path no root controls (§4.8, "Too narrow"), so
`all_paths_root_owned` can be false where `ownership_complete` is true."

**§8.4, the `not_third_party` answer, 2234-2241.** "[…] It carries no owners,
no package count and no removal condition, and no zero or empty list in
their place (§6.4)."

**§8.4, 2246-2249.** "Nothing else is emitted: not `F0`, the per-pattern
provenance (§8), the analysis-level results the reported ones are built from
(§10.3), Go's `Main` flag, which decides nothing (§4.3.1), or the Go
command's load errors, whose text is not normalized (§9.4)."

**§10.2, the `who` bullet, 2540-2556.** "**`who`** — the subject is resolved
against `G_test`. "Ownership" here means which direct roots own the subject
and what follows from that: the owners, one shortest path per owner, the
removal condition, and whether that condition is complete, with the
boundaries that make it incomplete. It does not mean the package counts.
Ownership in this sense is computed in `G_test` and is not projected,
because a test-only route may pass through runtime packages and truncating
those paths would produce false owners. The package counts are projected:
the subject's distinct package count and each owner's
`SubjectPackagesReached` (§8.2) count only the subject's packages in
`P_test_only`. The reason for keeping ownership in `G_test` protects which
owners appear, and projecting a count cannot add or remove an owner, so an
owner that reaches only runtime packages of the subject stays listed with a
count of zero. Both counts are intersected with the same set, so no owner's
count exceeds the subject's. […]"

**§10.2, 2558-2559.** "Projection is applied to reported sets only. It is
never applied to the graph before analysis."

**§10.3, 2608-2615.** "Aggregation decides a path's status from its variants,
and retained wins. A path is reachable when some variant of it is reachable
[…]. A path's owner set is merged the same way (§4.8)."

## Existing requirements (E)

- **E1. Owner sets by path.** `owners(p) = { X : p ∈ R_X }` (§4.8, 1238). A
  path's owners are the union of its variants' owners, and a path is
  ownerless only when no variant has an owner (§4.8, 1248-1250; §10.3, 2615).
  E1 says what an owner set is. It does not say that the detail consists of
  owner sets; that is C4.
- **E2. Non-external subjects.** Such a subject gets no owners, no package
  count and no removal condition, and no zero or empty list in their place,
  in text (§6.4, 1573-1575) and JSON (§8.4, 2234-2241).
- **E3. Paths.** One shortest path per owner by default; exhaustive
  enumeration only behind `--all-paths`, never the default (§6.4, 1662 and
  1670). `OwnerResult` carries the path (§8.2).
- **E4. Distinct total.** Wherever per-owner counts are shown, the distinct
  total is shown alongside them (§6.4, 1632).
- **E5. Ownership under `--tests=only`.** Ownership — the owners, their paths,
  the removal condition and its completeness — is computed in `G_test` and
  is not projected. The subject's distinct count and each owner's count are
  projected to `P_test_only`. An owner reaching only runtime packages stays
  listed with count 0 (§10.2, 2540-2556; §8.4, 2222-2226). Projection is
  applied to reported sets only (§10.2, 2558-2559).
- **E6. Subject resolution.** Rules 1-4 and their class-first refinement
  (§6.4, 1555-1560 and 1594-1602; PENDING-DECISIONS O4). Ambiguity is
  resolved only by `--package` or `--module` ("require --package /
  --module").
- **E7. The JSON join.** For a package in a `who` payload's
  `distinct_packages`, `owners(p)` is read as the roots whose
  `reachable_packages`, in the `surface` document with the same identity,
  contain `p` (§8.4, 2149-2159).
- **E8. Emission is closed.** "Nothing else is emitted" (§8.4, 2246).
- **E9. Completeness of the removal condition.** §8.2's `Complete` holds when
  "no unowned path reaches the subject" (2077). `who` states any reachable
  path that is not root-owned (§4.8, 1294-1296). `all_paths_root_owned` and
  `ownership_complete` are distinct; the first can be false where the
  second is true (§8.4, 2227-2233).

## Selected proposal choices (C)

These are owner directions for the proposed contract.

- **C1. JSON: J1.** `who --json --packages` writes the same canonical
  document as `who --json`, byte for byte. No field is added,
  `schema_version` stays 1 and ADR-0005 is not amended. The detail is
  obtained from that document and the `surface` document with the same
  identity, through E7. Grounds are under *JSON* below.
  - *Clarified at ADR-0008's adoption.* The two invocations carry the same
    other arguments, `--all-paths` among them: `who --json --packages
    --all-paths` writes what `who --json --all-paths` writes (ADR-0008, S2).
- **C2. Package subjects.** `--packages` is accepted on a package subject.
  Subject resolution and ambiguity handling are unchanged (E6). The detail
  has a row for the package exactly when the package is in `D` under the
  selected test policy, so a package subject has zero or one detail rows.
  - *Rationale.* The subject's kind is decided by the existing
    reachable-package and reachable-module rules (E6), sometimes by
    auto-detection that a user cannot predict from the string. Accepting the
    flag on both kinds keeps the flag's validity independent of which kind
    that resolution selects. This is a reason for the choice, not a proof
    that refusing was forbidden.
  - **`--packages` does not imply `--module`.** Existing ambiguity handling
    reserves the choice between the package and module readings to
    `--package` and `--module` (E6, rule 3: "require --package / --module").
    A detail flag that silently preselected a kind would bypass that rule.
    `--packages` therefore selects no kind. It is combined with
    `--package`, `--module` or neither, and an ambiguous subject stays
    ambiguous, exit 2, with its current message.
- **C3. Non-external subjects.** `--packages` is accepted. The
  `not_third_party` answer is unchanged in terminal and JSON output, exit 0.
  No detail section, owners, package count, removal condition, or zero or
  empty list is printed or emitted in their place (E2).
- **C4. Terminal layout.** The detail is a section of package-keyed rows,
  one per path in `D`, each naming that path's owner set, including rows
  whose owner set is empty.
  - Rows are sorted byte by byte by underlying package path. Variant IDs,
    raw or bracketed, are not the sort key. This proposal does not claim
    that sorting variant IDs gives the same order.
  - Owners within a row are sorted byte by byte by root path, the order of
    the existing owners block.
  - Ownerless rows take their place in that order. They are not gathered
    into a separate group, first or last.
  - The section follows the owners block and its overlap note, and precedes
    `Ownership`.
  - The distinct total stays beside the overlapping per-owner counts (E4).
    No per-row count is introduced.
- **C5. Paths unchanged.** No per-package path is added. Without
  `--all-paths`, each owner keeps its one shortest path (E3). With it, each
  owner lists every path (§6.4), and `--all-paths` composes with `--packages`
  (ADR-0008, S2).
  - *Amended at ADR-0008's adoption.* As accepted, C5 read: "Each owner keeps
    its one shortest path (E3). `--all-paths` is outside this feature and
    stays refused, including together with `--packages`."
- **C6. Defaults unchanged.** Without `--packages` and without
  `--all-paths`, every screen and document is byte-identical to `3c0f22a`'s,
  except for the producer identification ADR-0010 adds to every result: the
  document's `producer` member and the screen's producer line, where
  ADR-0010 places them.
  - *Amended at ADR-0010's adoption.* As amended at ADR-0008's adoption, C6
    read: "Without `--packages` and without `--all-paths`, every screen and
    document is byte-identical to `3c0f22a`'s."
  - *Amended at ADR-0008's adoption.* As accepted, C6 read: "Without
    `--packages`, every screen and document is byte-identical to
    `3c0f22a`'s." That build refused `--all-paths`. Condition D's baseline,
    whose invocations carry neither flag, is unaffected.

## Derived consequences (D)

### D1. Rows under each test policy

From C4 (rows are the paths of `D`) and E5 (the distinct count is the count
of `D`, projected under `only`):

- **`exclude`, `include`.** The rows are every path of `Subj`. Under
  `include` this includes the subject's runtime packages and its test-only
  packages. The only-mode projection is not applied.
- **`only`.** The rows are `D = Subj ∩ P_test_only`. Listing a path of
  `Subj` outside `P_test_only` would make the row count disagree with the
  projected distinct total that E4 requires beside it.

This split is derived from E5's projection of the distinct count together
with C4's choice of rows. It is not a separate policy. That a detail exists
at all, and what a row contains, remain proposal choices (C4).

### D2. Owner sets under each test policy

A row's owner set is `owners(p)` for its path `p`, computed in the analysis
graph, with E1's variant-to-path union:
`owners(p) = ⋃ { Attribution.Owners[v] : v a subject variant with path p }`.
Under `only` this is `G_test`'s owner set, not projected, by E5: ownership is
computed in `G_test`. Only the row set is projected (D1), never an owner set.

### D3. Zero-count owners

Under `only`, an owner `X` is listed when `X` owns some variant of the
subject in `G_test` (E5). Its count is
`|{ p ∈ D : X ∈ owners(p) }|` (E5: the count covers "only the subject's
packages in `P_test_only`"). So `X`'s count is 0 exactly when no row lists
`X`. A zero-count owner stays in the owners block, with its count and its
shortest path, and appears in no detail row. Its shortest path can end at a
package outside the rows, as it does today.

### D4. The JSON join reproduces the detail

E7's join gives, for `p ∈ D`, `J(p) = { r.root : p ∈ r.reachable_packages }`
over the `surface` document of the same identity.

- **`reachable_packages` is by path.** A path is in a row's
  `reachable_packages` when some variant of it is in `R_X` (§10.3,
  2604-2615). So `p ∈ r.reachable_packages ⟺ X ∈ owners(p)` in E1's merged
  sense, with no projection under `exclude` and `include`.
- **Under `only`,** `surface` rows are projected (§8.4, 2172-2173), so
  `r.reachable_packages = R_X ∩ P_test_only`, by path. For `p ∈ D ⊆
  P_test_only`, `p ∈ R_X ∩ P_test_only ⟺ p ∈ R_X`. Restricting `R_X` to the
  reported package set does not change membership for a package already in
  that set.
- So `J(p) = owners(p)` for every row, in every mode. A consumer obtains the
  detail by the join without restating §4.8's union, because the producer has
  already aggregated `reachable_packages` by path.

## JSON (C1, J1)

The detail is not emitted. The grounds:

1. **The join is already specified for exactly these packages.** E7 names
   `distinct_packages` among the payload lists whose packages' `owners(p)` a
   screen reads "beyond their payload", from the `surface` document with the
   same identity. The per-package detail is that `owners(p)`, for those
   packages (D4).
2. **"Nothing else is emitted"** (E8). No clause of §8.4 names a per-package
   owner view. Emitting one would need an amendment to §8.4. The project's
   own record anticipated this: "'Nothing else is emitted' would exclude
   future `--all-paths` and `--packages` data; those flags are refused today"
   (`docs/implementation/MILESTONE-0011.md:#`, "would exclude future `--all-paths` and `--packages` data", a level-5 record).
   Under J1 nothing new is emitted, so that restriction is respected rather
   than amended.
3. **Relationship to §8.3.** §8.3 requires JSON to expose the semantic
   objects the text reporter consumes (2090). P1 is where §8.4 states how that
   requirement is met for what a `who` or `impact` screen reads beyond its
   payload: P1 cites §8.3 and points to the `surface` document with the same
   identity. The `--packages` section consumes owner sets that P1 places
   there. The build already relies on this reading in two places.
   `retainedModules` (`internal/report/impact.go:293-299`) reads
   `Reported().Owners` for `impact`'s "also reachable through" block
   (`:335`), although an `impact` payload "carries no owner sets" (P1).
   `directRootNote` (`internal/report/who.go:329-338`) reads a package's
   module, which a `who` payload "does not say" (P1).

**What the emission test does not establish.** The emission test (2189-2192)
alone does not prove J1. It names one class that is emitted (views whose
derivation would restate a rule, "as §3.5's predicates are") and one that is
not (unions and counts of carried data). Those two do not exhaust all views.
The per-package owner map is neither a union nor a count. It is a membership
filter that applies §4.8's definition, and §3.5's predicates, the emitted
example, are themselves filters over carried rows. Read alone, the emission
test therefore admits emitting the map at least as readily as it excludes
it. J1 rests on grounds 1-3, not on that test. The previous revision of this
record argued the opposite from the emission test, and that argument was
wrong.

**Consequence.** `who --json --packages` writes exactly the document
`who --json` writes. For a `not_third_party` answer that document carries
only its own fields (E2), with no empty detail field. A consumer that wants
the detail needs the `surface --json` document with the same identity, as
`impact` consumers already do for owner sets.

### J2, not selected

J2 would add a per-package owner field to the `owners` payload, emitted
always (J2a) or only with `--packages` (J2b). Either would need §8.4 amended
to name the field (its shape, order and `--tests=only` rule) and to admit it
past "Nothing else is emitted" (2246). Either also raises a `schema_version`
question:
- `schema_version` "says what shape a document has" (§8.4, 2130-2131).
- Accepted ADR-0005 (`docs/decisions/ADR-0005-corpus-sample-unit.md:#`, "`schema_version`, which must be 1", and `:#`, "a `schema_version` other than 1") and its implementation
  (`internal/corpusownership/document.go:122`,
  `internal/corpusreport/evidence.go:580`) refuse any version but 1.
- J2a and J2b would each put two `owners` shapes under version 1 unless the
  version changed. They differ in what decides the field's presence: the
  document itself under J2a, an argument outside the document's identity
  under J2b.

The owner selected J1, which needs none of this.

## Planned runtime consistency assertions (A)

The eventual implementation is to assert, on every `who --packages` result
for an external subject, in every mode:

- **A1.** The number of detail rows equals the reported distinct package
  total, `|distinct_packages|`.
- **A2.** For each owner `X` in the owners block, the number of detail rows
  listing `X` equals `X`'s `subject_packages_reached`.

**Derivation, with one set and one identity on both sides.** Both sides
range over `D`, the same set of package paths (D1), and over the same
merged owner sets (D2).
- **A1.** The rows are keyed by path, one per element of `D`, and
  `|distinct_packages| = |D|`.
- **A2.** `subject_packages_reached(X) = |{ p ∈ D : X ∈ owners(p) }|`. This
  holds under `exclude` and `include` by §8.2 as aggregated by path
  (`aggregateWho`), and under `only` by E5 (`projectWho`). The number of rows
  listing `X` is the same expression.
- Under `only`, both sides are counted over `D = Subj ∩ P_test_only`. An
  owner with count 0 is listed in no row (D3), and A2 holds for it with 0 on
  both sides.

**What A1 and A2 do not do.** They do not change ownership or count
semantics. They read the result the reporter already builds and fail the run
if the two disagree, as `REACH = LOST + SHARED` does. They are consistency
checks, not a proof of correct ownership. An assignment that preserves
cardinalities passes both. Two examples, from the *Measurements* section:
- `whoincomplete`'s `y/p1 → {a, b}`, `y/p2 → {b}` swapped to `y/p1 → {b}`,
  `y/p2 → {a, b}` keeps one row per package, a at 1 and b at 2.
- `onlyrows` include's `m/p2 → ∅`, `m/p3 → {a, c}` replaced by
  `m/p2 → {c}`, `m/p3 → {a}` keeps a 1, c 2, r 1.

A1 and A2 also say nothing about row order. Exact expected memberships stay
in the acceptance plan, and these identities do not replace them.

### Proposed completeness cross-check (A3, proposed)

**A3.** If some detail row's owner set is empty, the subject's
`all_paths_root_owned` (§8.2 `Complete`) is false.

**Derivation of the implication.**
1. Let `p` be a row with `owners(p) = ∅`. By E1 no variant of `p` has an
   owner.
2. `p ∈ D ⊆ Subj`, so some variant of `p` is reachable in the analysis graph.
3. By §4.8, an ownerless package is one where "every path to it leaves `F0`
   through an unresolved `local` module". So at least one path reaches the
   subject, and every such path to that variant is not root-owned.
4. §8.2's `Complete` is "no unowned path reaches the subject", and §4.8
   (1294-1296) has `who` state any reachable path that is not root-owned. So
   `Complete` is false.
5. Under `only`, `p ∈ D` is still a subject path of `G_test`, and `Complete`
   is not projected (E5: "whether that condition is complete … is not
   projected"). The implication holds in every mode.

**The converse fails.** §4.8's "Too narrow" case is a package with an owner
that is also reachable by a path no root controls. §8.4 (2231-2233) applies
it to subjects: "A subject with root owners can still be reachable along a
path no root controls (§4.8, 'Too narrow'), so `all_paths_root_owned` can be
false where `ownership_complete` is true." So `all_paths_root_owned = false`
does not imply an ownerless row. Measured example: `whoincomplete`, subject
`corp.example/y` under `exclude`.
- Rows `y/p1 → {a, b}`, `y/p2 → {b}`, so no row is ownerless.
- `all_paths_root_owned` false, with boundary `example.com/wi/tools`.
- `ownership_complete` true.

**Not to be confused with `ownership_complete`.**
- A3 is about the subject's `all_paths_root_owned`, which concerns paths to
  this subject.
- The envelope's `ownership_complete` concerns ownerless packages anywhere
  in the target (E9).
- An ownerless row also makes `ownership_complete` false: `p` is a reachable
  external ownerless package, judged unprojected under `only` (§8.4,
  2176-2177). A3 does not use that fact.
- Neither value implies the other in general. In the example just given,
  one is false and the other true.

**Computational dependency (source inspection at `3c0f22a`).** The value
emitted as `all_paths_root_owned` is computed in `reach.Who`
(`internal/reach/who.go`):
- It is set as `out.Complete = len(out.UnresolvedBoundaries) == 0 &&
  !unnamed`.
- `UnresolvedBoundaries` comes from `boundariesReaching`
  (`internal/reach/owners.go:553`). That function runs `frontierReach` from
  the `local` heads `frontierExits` returns (`owners.go:515`): the places a
  walk leaves `F0` without crossing an entry edge.
- `unnamed` comes from the same walk, started from `frontierExits`' other
  non-entry exits.
- It is computed once, in `G_test` under `only`, on the unaggregated,
  unprojected result. `aggregateWho` and `projectWho` leave it unchanged.

The owner sets come from `OwnerSets` (`owners.go:125`), which runs
`frontierReach` from each root's entry-edge heads.

So:
- **Independent of the owner sets.** `Complete` reads neither
  `Attribution.Owners` nor `R_X`, and the detail's owner sets are read from
  `Attribution.Owners`. The two start from disjoint sets of exits from `F0`:
  entry edges for owners, and non-entry exits for `Complete`.
- **Not independent of the shared inputs.** Both use the same `Edges`, `F0`,
  module classification (`isExternal`, `isLocal`), subject variant set and
  `frontierReach` walk. An error in any of those can affect both sides
  alike, and A3 cannot detect it.
- **What A3 adds.** It can detect a detail that reports a path ownerless when
  no unowned path reaches the subject. For example, a lookup of
  `Attribution.Owners` by path string instead of variant ID would empty the
  owner set of a path reached only through a bracketed variant. A3 fires
  only on a subject whose `all_paths_root_owned` is true. In the fixtures
  measured here, those are `onlysurvive` `corp.example/m` in all three modes
  and `onlyrows` under `exclude`.
- **What A3 does not detect.** A wrong but nonempty owner set. A spurious
  ownerless row on a subject that is already incomplete. For example, taking
  only the base variant on `ownedvariant` include yields `e → ∅`, but that
  subject's `all_paths_root_owned` is already false.
- **Relation to `OwnershipResult.Assert`.** `Assert` already enforces the
  subject-level form, "no owners ⇒ not complete"
  (`internal/model/model.go:827-830`). A3 is the per-row refinement.

A3 stays *proposed*. Its derivation is above. Whether the owner adopts it,
and where the implementation evaluates it, is decided at implementation.

*Historical, overtaken at implementation.* The paragraph above was written
while this record was `Proposed`. The owner's scope decision, implemented in
`7032934`, settled it: A3 is evaluated for the terminal `who --packages`
screen, and not for plain `who`, for JSON output or for impact's hint. This
note records that decision at ADR-0008's adoption; the adoption changes no
production behaviour.
- *Attribution corrected after ADR-0008's implementation.* As written at
  adoption, the note also said "including when that screen is combined with
  `--all-paths`", attributed to `7032934`. That build refused `--all-paths`,
  with or without `--packages`, so it established the scope above for the
  terminal `--packages` screen alone. The combination is established by
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57` and its test
  `TestWhoAllPathsKeepsA3OnThePackagesScreenOnly`
  (`internal/report/allpaths_test.go`): the terminal `--packages
  --all-paths` screen evaluates A3 and writes nothing when it fails, and the
  `--all-paths` screen without `--packages` does not evaluate it. A3's
  behaviour and scope are unchanged.

## Recommended terminal contract (C4)

*Annotated at ADR-0010's adoption.* The next sentence's "nothing changes" is
C6's guarantee, with C6's exception for the producer identification ADR-0010
adds to every result.

Without `--packages`, nothing changes (C6). With `--packages`, the screen for
an external subject is the default screen plus one section. The section
follows the owners block and its overlap note, and precedes `Ownership`:

```text
Per-package owners
  <N> reachable package(s) in this module, each listed once
  <package path>
    <root>
    <root>
  <package path>
    ownerless: no direct root reaches it
```

- `<N>` is `|D|`, the distinct total already printed above (E4). No count is
  printed per row, and no row is summed.
- Rows are in byte order of package path. Within a row, roots are in byte
  order of root path. An ownerless row sits at its path's position.
- For a package subject, "in this module" reads "at this import path", as on
  the existing screen.
- Under `--tests=only`:
  - The header reads `Per-package owners on the test-only surface`, and the
    count line adds "on the test-only surface".
  - The existing `Test-only` paragraph is unchanged (C6).
    - *Annotated at ADR-0010's adoption.* Still true: the producer line
      ADR-0010 adds sits directly below the screen's title, not in this
      paragraph.
  - When `D` is empty, the section reads
    `none: no package of this subject is on the test-only surface`. That
    happens for a module subject with no test-only package, and for a package
    subject that is not test-only.
- A row names roots only. It is not a per-package removal condition or a
  completeness statement. Those are stated once, for the subject, as today.

## Measurements (M)

All measured on 2026-10-30, at `afffdd3810ee007a4fc41df350be34d05fb0dcba`,
whose code is identical to `3c0f22a`'s.
- **Setup.** `depmag` was built from the worktree with go1.27.1
  darwin/arm64. `internal/collect/testdata` was copied to a scratch directory
  (`diff -r` exit 0). `onlyrows`, below, was created only in that copy.
- **Harness.** A Python harness ran each command with its working directory
  inside the copy. For each case and mode it did the following:
  - ran `depmag surface --json --tests=M T` and
    `depmag who --json --module --tests=M T S`, and compared their identities
    field for field;
  - computed the join `J(p)` for each `p` in `distinct_packages`;
  - checked A1 and A2 against the join;
  - checked A3's implication;
  - ran `depmag who --json --package --tests=M T p` for each row and compared
    its owners with `J(p)`.
- **Result.** 23 case-mode runs, no identity mismatch, no A2 mismatch, no A3
  violation. All 30 row comparisons with the package subject agree.

### Worked membership

Package paths are abbreviated after `corp.example/`. Owners are module paths
under `corp.example/`. "apro" is `all_paths_root_owned`, and "oc" is the
envelope's `ownership_complete`.

| fixture, target, subject (`--module`) | mode | rows `package → owners(p)` | per-owner counts | distinct | apro | oc |
|---|---|---|---|---|---|---|
| `whoincomplete/app ./cmd/app y` | exclude | `y/p1 → {a, b}`, `y/p2 → {b}` | a 1, b 2 | 2 | false | true |
| `whoincomplete/app ./cmd/app y` | include | `y/p1 → {a, b}`, `y/p2 → {b}` | a 1, b 2 | 2 | false | true |
| `whoincomplete/app ./cmd/app y` | only | (none) | a 0, b 0 | 0 | false | true |
| `onlyownerless/app ./... e` | exclude | `e → ∅` | (no owners) | 1 | false | false |
| `onlyownerless/app ./... e` | include | `e → ∅`, `e/et → {e}` | e 1 | 2 | false | false |
| `onlyownerless/app ./... e` | only | `e/et → {e}` | e 1 | 1 | false | false |
| `onlyownerless/app ./... t` | include | `t → ∅` | (no owners) | 1 | false | false |
| `onlyownerless/app ./... t` | only | `t → ∅` (`test_only` true) | (no owners) | 1 | false | false |
| `ownerless/app ./cmd/app e` | exclude | `e → ∅`, `e/sub → ∅` | (no owners) | 2 | false | false |
| `ownerless/app ./cmd/app e` | include | `e → ∅`, `e/sub → ∅` | (no owners) | 2 | false | false |
| `ownerless/app ./cmd/app e` | only | (none) | (no owners) | 0 | false | false |
| `onlysurvive ./app m` | exclude | `m → {m, r}` | m 1, r 1 | 1 | true | true |
| `onlysurvive ./app m` | include | `m → {m, r}`, `m/m2 → {m}` | m 2, r 1 | 2 | true | true |
| `onlysurvive ./app m` | only | `m/m2 → {m}` | m 1, **r 0** | 1 | true | true |
| `localvariant/app ./... e` | exclude | `e → {x}` | x 1 | 1 | false | true |
| `localvariant/app ./... e` | include | `e → {x, y}` | x 1, y 1 | 1 | false | true |
| `localvariant/app ./... e` | only | (none) | x 0, y 0 | 0 | false | true |
| `ownedvariant/app ./... e` | exclude | `e → ∅` | (no owners) | 1 | false | false |
| `ownedvariant/app ./... e` | include | `e → {y}` | y 1 | 1 | false | true |
| `ownedvariant/app ./... e` | only | (none) | y 0 | 0 | false | true |
| `onlyrows/app ./lib m` | exclude | `m → {r}` | r 1 | 1 | true | true |
| `onlyrows/app ./lib m` | include | `m → {r}`, `m/p1 → {c}`, `m/p2 → ∅`, `m/p3 → {a, c}` | a 1, c 2, r 1 | 4 | false | false |
| `onlyrows/app ./lib m` | only | `m/p1 → {c}`, `m/p2 → ∅`, `m/p3 → {a, c}` | a 1, c 2, **r 0** | 3 | false | false |

### `onlyrows` (proposed fixture, built in scratch only)

The construction is the fixture reviewer's, from the review of `afffdd3`. Its
memberships were derived by hand from the sources before measurement, and the
measurement agrees.

- **Files.**
  - `go.work`: `go 1.24`, `use ./app ./tools`.
  - `app/go.mod`: `module example.com/or/app`, requiring
    `corp.example/{a,c,m,r} v1.0.0` and `example.com/or/tools v0.0.0`.
  - `app/lib/lib.go` imports `corp.example/r`.
  - `app/lib/lib_test.go` (package `lib_test`) imports `corp.example/a`,
    `corp.example/c` and `example.com/or/tools`.
  - `tools/go.mod`: `module example.com/or/tools`, requiring
    `corp.example/m`.
  - `tools/tools.go` imports `corp.example/m/p2`.
- **Vendored modules.**
  - `a` imports `m/p3`.
  - `c` imports `m/p1` and `m/p3`.
  - `r` imports `m`.
  - `m`, `m/p1`, `m/p2` and `m/p3` import nothing.
  - `vendor/modules.txt` begins with `## workspace` and lists `a`, `c`, `m`
    (with `m`, `m/p1`, `m/p2`, `m/p3`) and `r`, each `## explicit; go 1.24`,
    and `example.com/or/tools v0.0.0` with no packages.
- **Hand derivation.**
  - `example.com/or/app` is first-party. `example.com/or/tools` is a
    workspace module with no configuration, so it is `local`.
  - Under `exclude`: `F0 = {lib}`, and the one entry edge is `lib → r`.
    `R_r = {r, m}`. `Subj = {m}`, giving the row `m → {r}`. The only exit
    from `F0` is an entry edge, so `all_paths_root_owned` is true.
  - Under `include`: `F0` adds `lib [lib.test]` and `lib_test [lib.test]`.
    The entry edges are `→ r`, `→ a` and `→ c`. `lib_test → tools` is a
    non-entry exit.
    - `R_a = {a, m/p3}`, `R_c = {c, m/p1, m/p3}`, `R_r = {r, m}`.
    - The walk from `tools` reaches `m/p2`, which no `R_X` contains.
    - `Subj = {m, m/p1, m/p2, m/p3}`, which gives the four include rows. The
      counts are a 1, c 2, r 1.
    - `all_paths_root_owned` is false (the `tools` path reaches `m/p2`), and
      so is `ownership_complete` (`m/p2` is ownerless).
  - Under `only`: `P_runtime = {r, m}`, and
    `P_test_only = {a, c, m/p1, m/p2, m/p3}`.
    - `D = {m/p1, m/p2, m/p3}`, with owner sets unchanged (D2).
    - `r` owns only `m`, which is outside `D`, so it is listed at 0 and in no
      row (D3).
    - `test_only` is false, because `m ∈ P_runtime`.
- **No test variant of an external package arises.** `onlyrows` does not
  exercise variant aggregation; `localvariant` and `ownedvariant` do.

### Package subjects (C2)

- **One row, from the per-row comparison above.**
  - `localvariant` include, `who --json --package ./... corp.example/e`:
    `distinct_packages [corp.example/e]`, owners `{x, y}`, which is the
    variant union.
  - `ownedvariant` include, `corp.example/e`: owners `{y}`.
  - `onlysurvive` only, `corp.example/m/m2`: owners `{m}`, `test_only` true.
- **Empty projection.** `onlysurvive`,
  `who --json --package --tests=only ./app corp.example/m` exits 0 with:
  - `subject_kind "package"`;
  - `distinct_packages []`;
  - owners `corp.example/m` at 0 and `corp.example/r` at 0;
  - `test_only` false;
  - `all_paths_root_owned` true.

  Under C2 this subject's detail has no row, and the section reads `none`.

### Non-external subject (C3)

`localboundary/app`, `who --json --module ./cmd/app example.com/lb/tools`
exits 0 with the payload
`{"answer": "not_third_party", "subject": "example.com/lb/tools",
"readings": [{"kind": "module"}]}`. The text answer is the existing "Reachable,
and not third-party code" screen. Under C3, both are what `--packages` must
reproduce byte for byte. That cannot be measured until the refusal is removed.

### Current refusal

`onlysurvive`, `who --packages --tests=include ./app corp.example/m` and
`who --json --packages ./app corp.example/m` each exit 2, write 0 bytes to
stdout and print `depmag: --packages is not available in this build.`

### Coverage figures

The previous revision stated "28 combinations, 20 in rows", which was wrong.
Recomputed here:
- "Combinations" are each package of the subject module in
  `surface.packages`, in each mode measured.
- Over the six original fixtures plus `onlyownerless` `t` under include and
  only, there are 30 combinations, 22 of them in the rows.
- Adding `onlyrows` gives 39 combinations, 30 in the rows.
- Every in-row package agrees with `who --package`.
- The 9 out-of-row combinations are runtime packages under `only`. For those
  the package subject lists its `G_test` owners at count 0, while the
  module's rows omit the package (D1, D3).

### Separation of wrong implementations (on measured rows, not a renderer)

No renderer exists, so this is not mutation testing of an implementation.
It applies wrong transformations to the measured expected rows and asks
whether exact membership and order, and A1 and A2, tell each one apart from
the expected rows.

| wrong implementation | case | exact rows detect | A1/A2 detect |
|---|---|---|---|
| ownerless rows first | `onlyrows` include | yes | no |
| ownerless rows last | `onlyrows` only | yes | no |
| owner-keyed, dropping ownerless | `onlyrows` only | yes | yes |
| only-mode projection applied under include | `onlyrows` include; `onlysurvive` include | yes | yes |
| `G_test` rows under only (lists `m`) | `onlyrows` only | yes | yes |
| every owner on every row | `onlyrows` only | yes | yes |
| cardinality-preserving reassignment | `onlyrows` include | yes | no |
| swapped memberships | `whoincomplete` exclude | yes | no |

## Authority amendment assessment

The smallest set of authority changes the selected contract needs:

1. **§6.1, 1404.**
   - Current: `--packages      per-package detail for a module subject   (§6.4)`.
   - This limits the flag to module subjects, which conflicts with C2.
   - Proposed:
     `--packages      per-package owner detail for the subject   (§6.4)`.
2. **§6.4, 1672.** Replace the paragraph with the text below.

Assessed and not needed:
- **§8.2.** No field changes; the rows are a reporter view of the existing
  result.
- **§8.4.** Under J1 no field is emitted. E7's join already names
  `distinct_packages`, and "Nothing else is emitted" stays true. A
  cross-reference from §8.4 to `--packages` would be optional; the §6.4
  text below already states the JSON behaviour.
- **§10.2.** D1-D3 follow from it unchanged.
- **§11.** No fixture-matrix row is required, although the owner may add
  one.
- **`schema_version`.** Unchanged.
- **ADR-0005.** Unchanged.

The proposed text's sha256 is recorded by the command
`awk '/proposed-spec-text:begin/{f=1;next}/proposed-spec-text:end/{f=0}f' docs/decisions/ADR-0007-who-packages.md | shasum -a 256`.

<!-- proposed-spec-text:begin -->
```text
§6.1, line 1404:

--packages      per-package owner detail for the subject   (§6.4)

§6.4, replacing the paragraph at line 1672:

Module-level `who` summarizes at module granularity. Per-package detail is
available behind `--packages`, for an external subject of either kind: one
row for each package path of the subject's reported distinct packages, naming
that package's `owners(p)` (§4.8), the union over its variants, and stating a
package no direct root owns as ownerless rather than omitting it. A module
subject has a row per such package; a package subject has one row, or none
under `--tests=only` when it is not test-only. Rows are in ascending order of
package path and the owners within a row in ascending order of root path,
both compared byte by byte. Under `--tests=only` the rows are the projected
packages and each owner set is `G_test`'s, not projected (§10.2), so an owner
listed with a count of zero is named in no row. The detail adds no count of
its own; the distinct total stays beside the per-owner counts. Paths are
unchanged: one shortest path per owner. `--packages` selects no subject kind.
A subject that is not external is answered as above, with or without the
flag. `--json` writes the same document with or without `--packages`; a
package's owners are read through §8.4's `distinct_packages` join.
```
<!-- proposed-spec-text:end -->

## Alternatives considered

- **Detail keyed by owner**, each root followed by its packages. Not
  selected. With package-keyed rows (C4), every reported package appears once,
  including an ownerless one. An owner-keyed list would have to state the
  ownerless packages separately or omit them. This is a reason for C4, not a
  consequence of it.
- **One path per package.** Not selected (C5). It would be a new path
  selection that belongs neither to `OwnerResult` nor to `--all-paths`.
- **Refusing `--packages` on a package subject**, with exit 2. Not selected
  (C2). The build does use exit 2 for usage refusals, so a refusal would have
  been possible. It would make the flag's validity depend on how the subject
  resolved.
- **`--packages` implies `--module`**, with `--packages --package` refused as
  `--module --package` is today. Not selected (C2). It would preselect a kind
  outside the ambiguity rule that reserves that choice to `--package` and
  `--module`.
- **Refusing `--packages` on a non-external subject.** Not selected (C3). It
  would bring back an exit 2 that depends on the subject's class, which O4
  removed for the answer itself.
- **J2.** Not selected (C1); see *JSON*.

## Consequences

### Positive

- §6.4's last sentence is implemented with no new graph computation. The
  rows read the same `Attribution.Owners` map the counts read.
- Ownerless packages inside an owned subject become visible per package.

### Negative / tradeoffs

- A large module produces a long section. No cap is proposed, because a cap
  would omit rows without saying so.
- A reader may take a row's roots as that package's removal condition. The
  layout states the condition once, for the subject.
- Under J1, a JSON consumer needs the `surface` document with the same
  identity to obtain the detail.

### Compatibility / migration

- Without `--packages`, outputs do not change (C6).
  - *Annotated at ADR-0010's adoption.* Except for the producer identification
    ADR-0010 adds to every result, as C6 states.
- With `--packages`, `--json` documents equal those without it (C1).
- When the feature is implemented, `cmd/depmag/main_test.go:220-221` (the
  refusal case) and `README.md:8` change. `main_test.go:400` and
  `printed_test.go:201` still run, and now reach subject resolution. Their
  subjects are unreachable (or, for `contextroots` under `--tests=include`,
  ambiguous), so the commands exit 2; measured in review without the flag.
  Neither test reads the exit status. This record changes none of them.

## Implementation scope (after acceptance; not authorized now)

1. `cmd/depmag/main.go`: stop refusing `--packages`; keep refusing
   `--all-paths`, including with `--packages`. Pass the flag to the
   reporter. Resolution and ambiguity are untouched.
2. `internal/collect/who.go`: `WhoReport` gains, for each path in `Packages`
   (`D`), the union of `Attribution.Owners` over the subject variants with
   that path. Build it in `projectWho` from the same set and map as
   `Reached`, so that A1 and A2 hold by construction and are asserted.
3. `internal/report/who.go`: print the section for the `owners` answer with
   the flag set. `notThirdParty` is untouched.
4. JSON: no change (J1).
5. `README.md:8`.
6. Register `onlyrows` under `internal/collect/testdata`, adding it to:
   - `printedTargets` (`cmd/depmag/printed_test.go`);
   - the `--tests=only` print context;
   - `modeTargets` (`internal/report/payloads_test.go`).

   This happens at implementation, not in this record.

## Acceptance plan (tests to be written at implementation)

Planned, not existing, and not complete: non-normative guidance, extended
by the implementation acceptance conditions under *Owner acceptance*. Where
they differ, the conditions govern; in particular, condition D replaces the
comparisons with "`3c0f22a`'s output" below. Each membership case asserts
the exact rows, their order, each row's exact owner set and order, and the
ownerless wording. Counts and A1/A2 are checked in addition, never instead.

**Membership under `--tests=only`:**
- `onlyrows`, `--module corp.example/m`: rows `m/p1 → {c}`, `m/p2 → ∅`,
  `m/p3 → {a, c}`, in that order. This exercises:
  - several reported rows with different owner sets;
  - an ownerless row placed between owned rows, which catches both
    ownerless-first and ownerless-last;
  - the zero-count owner `r`, listed at 0 and in no row, with a nonempty
    projection;
  - the overlapping counts a 1 and c 2 beside the distinct total 3.
- `onlysurvive`, `--module corp.example/m`: the row `m/m2 → {m}`, and `r` at
  0 in no row; `test_only` false.
- `onlyownerless`, `--module corp.example/t`: `t → ∅`, `test_only` true.
- `localvariant` and `ownedvariant`, `--module corp.example/e`: the `none`
  section.

**Membership under `--tests=include`:**
- `onlyrows`, `--module corp.example/m`: rows `m → {r}`, `m/p1 → {c}`,
  `m/p2 → ∅`, `m/p3 → {a, c}`. Both the runtime-only `m` and the test-only
  `m/p1` are asserted, so an implementation that applies the only-mode
  projection unconditionally fails.
- `onlysurvive`, `--module corp.example/m`: the runtime `m → {m, r}` and the
  test-only `m/m2 → {m}`.
- Variant aggregation:
  - `localvariant` `corp.example/e`: `e → {x, y}`, the union of two variant
    nodes.
  - `ownedvariant` `corp.example/e`: `e → {y}`, owned although its base
    variant is reached only through `local`.
- `onlyownerless` `corp.example/e`: `e → ∅` before `e/et → {e}`.

**Membership under `--tests=exclude`:**
- `whoincomplete` `corp.example/y`: `y/p1 → {a, b}`, `y/p2 → {b}`. Root
  order (a, b) differs from count order (b, a). The counts 1 + 2 differ from
  the distinct total 2. The swapped assignment from *A1 and A2* fails here.
- `ownerless` `corp.example/e`: `e → ∅`, `e/sub → ∅`.
- `ownedvariant` `corp.example/e`: `e → ∅`.

**Runtime consistency.** A1 and A2 are asserted on every case above, and on
every printed target, mode and external module subject.

**Proposed completeness cross-check (if A3 is adopted).**
- An ownerless row with `all_paths_root_owned` false:
  - `onlyrows` include `m/p2`;
  - `onlyownerless` include `e`;
  - `ownerless` `e`.
- The converse is invalid: `whoincomplete` exclude `corp.example/y` has no
  ownerless row, `all_paths_root_owned` false and `ownership_complete` true.
  The test asserts that A3 does not fire.

**Package subjects (C2):**
- One row, under include:
  - `localvariant` `--package corp.example/e`: `e → {x, y}`;
  - `ownedvariant` `--package corp.example/e`: `e → {y}`.
- One row, under only: `onlysurvive` `--package corp.example/m/m2`:
  `m/m2 → {m}`, `test_only` true.
- Empty projection: `onlysurvive` `--package --tests=only corp.example/m`:
  the `none` section, with owners `m` and `r` at 0 still listed.
- An auto-detected package subject gives the same detail as `--package`.

**Non-external subjects (C3).** These are the subjects existing tests use:
- `localboundary/app ./cmd/app`: `example.com/lb/tools` with `--module`,
  `--package` and neither; `example.com/lb/app` with `--module`;
  `example.com/lb/app/cmd/app`;
- `versioned ./cmd/v corp.example/auth`;
- `mixedlocal ./cmd/app example.com/ml/tools`;
- `dupimport ./cmd/app testing` under include and only.

These are listed in `internal/report/payloads_test.go:141-148`,
`internal/report/who_test.go:245-252` and `cmd/depmag/main_test.go:536-546`.
For each, two assertions:
- terminal output with `--packages` is byte-identical to the output without
  it;
- `--json --packages` is byte-identical to `--json`, and contains no detail
  field, empty or otherwise.

**Preservation:**
- Default text unchanged: for every target in `printedTargets`, in every
  mode, `who` without `--packages` is byte-identical to `3c0f22a`'s output.
- J1: for the same targets and modes, `who --json --packages` is
  byte-identical to `who --json`, and `who --json` is byte-identical to
  `3c0f22a`'s.
- *Annotated at ADR-0010's adoption.* Both comparisons with `3c0f22a`'s output
  would differ by the producer identification ADR-0010 adds. Condition D
  governs them, and ADR-0010's declared insertion is to reconcile its
  baseline.

**The join.** For every case above, each row's owner set equals the E7 join
over `surface --json` of the same identity. For every row, it also equals the
owners of `who --package` for that package.

**Refusals kept:**
- `--packages --all-paths` exits 2 and names `--all-paths`.
- An ambiguous subject with `--packages` exits 2 with the current ambiguity
  message.
- An unreachable subject keeps exit 2 and its message.

**Dependencies:**
- Every `--tests=only` expectation depends on D1-D3.
- The wording of the section and of `none` depends on C4.

## Sequencing

1. The owner accepts or rejects this reviewed proposal candidate while the
   ADR is still `Proposed`.
2. The owner decides on and adopts the authority changes above (§6.1 and
   §6.4), together with this ADR's `Accepted` status, as one change on
   `main`.
3. Implementation starts on a fresh candidate from that updated `main`.

Applying a specification commit to `main` first would make this candidate no
longer fast-forwardable. It should therefore be accepted first, or
superseded, rather than rebased.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.

## Exception — the non-external answer for a `local` subject or reading

Added by the commit that applies the owner's decisions of 2026-12-19 on
DEFECTS.md D19, option A. C6 is excepted for the corrected `local` wording
and nothing else: where `who` answers a subject that is `local`, or one of whose two readings
is `local`, the heading reads "Reachable, and not external"; the sentence
reads "This subject is not external, so that question is not about it.";
and the sentence after it reads "`who` reports direct-root owners only for
subjects in the target's external surface." in place of the one that said
direct-root ownership is defined only for third-party code. On the
ambiguous-name screen whose reading that is not external is `local`, the
first sentence ends "only one reading is external." and the explanation says
that the reading's ownership is not established. That reading's class and
the suggested command are as they were. Every screen
without a `local` reading, every other byte of the screens above, every
document and every exit status are as C6 states.

*Non-external subject (C3)* calls `localboundary/app`'s text answer for
`example.com/lb/tools`, a `local` module, the existing "Reachable, and not
third-party code" screen. That screen now carries the wording above; its
JSON payload is unchanged. Condition D's baseline holds that answer as case
14; its changed lines were edited on these decisions, as
`cmd/depmag/testdata/whobaseline/README.md` records, and every other
expected file is as captured.

## Exception — a target ending in "." where a sentence ends with it

Added by the commit that applies the owner's decision of 2026-12-22 on
DEFECTS.md D71. C6 is excepted for this quoting and nothing else, beside the
exception above: where a sentence ends with the displayed target and then the
sentence's full stop, and the displayed target itself ends in ".", the whole
displayed target is written in double quotes, as in
`unreachable from "./...".` With several patterns the displayed target is the
sorted, deduplicated string as rendered, and it is quoted as one. In `who`'s
default output these are the shared subject's removal condition, the
subject-not-found error in its three forms, and the direct-root sentence for
a module and for a package subject. A target not ending in "." is written as
it was. Where the sentence continues after the target, with a comma or a
colon, the target is written as it was, whatever it ends in. The suggested
commands are as they were. The same decision quotes the target in `impact`'s
five not-a-direct-root diagnostics, which DEFECTS.md D71 lists. Every
other byte of these screens, every other screen, every document and every
exit status are as C6 states, with the exception above.

Condition D's baseline holds three such lines, in cases 10 and 11: lines 47
and 50 of `10.text.stdout` and line 40 of `11.text.stdout`. They were edited
on this decision, as `cmd/depmag/testdata/whobaseline/README.md` records. So
the statement above that every expected file other than case 14's is as
captured no longer holds of these two; it holds of the rest.

## Note — C6 and condition D's comparison since ADR-0011

Added by the commit that applies the owner's patch for the release `v0.2.0`.
C6 excepts the producer identification from "byte-identical to `3c0f22a`'s",
and the two exceptions above add the `local` wording and a target ending in
".". Since ADR-0011 every document also carries `target_locations`, directly
after `target`, so a default document differs from `3c0f22a`'s in that field
too. ADR-0011 decides the field and does not name C6.

Condition D's comparison follows it. Beside the producer insertion, the test
inserts `"target_locations": [],` into each expected document. The expected
files were not edited for it. `cmd/depmag/testdata/whobaseline/README.md`,
*The target_locations insertion (2026-11-27, ADR-0011)*, gives the rule. No
screen of the baseline changes with it.

## Exception — origins of paths no direct root controls (ADR-0016)

C6 is excepted for this and nothing else, beside the exceptions above. The
implementation of ADR-0016 makes the changes. Every document carries
`ownerless_origins`, and `who`'s `"owners"` answer carries
`unowned_path_origins`. `surface` rows and the `impact` payload carry
`retained_origins`. A screen changes only where some origin of the paths §4.8
calls concerned is not a `local` module, and, whatever the origins, in the row
of `--packages` named below and in two sentences of `who` about a subject
without an owner:

- "none: no direct root reaches this subject." reads "none: no direct root owns
  this subject.";
- "No direct root's path reaches this subject, so eliminating root paths cannot
  remove it." reads "No direct root owns this subject, so cutting the
  direct-root entry edges alone cannot remove it."

A root can reach such a subject by re-entering `F0`, and does not own it. For
the same reason the row of `--packages`, in the layout above, reads "ownerless:
no direct root owns it" in place of "ownerless: no direct root reaches it".

Condition D's baseline holds the two sentences in cases 09 and 15: lines 18, 27
and 28 of `09.text.stdout`, and lines 28, 37 and 38 of `15.text.stdout`. The
implementation of ADR-0016 edits them, on the owner's decision, and records the
edit in `cmd/depmag/testdata/whobaseline/README.md`. From then on the statements
above that the other expected files are as captured do not hold of these two. No
other line of an expected file is edited for this record: the comparison then
inserts `ownerless_origins` and `unowned_path_origins`, as it inserts
`target_locations`.

Step 3 of A3's derivation quotes §4.8's former definition. It now reads: by
§4.8 every path to an ownerless package is unowned. Its conclusion, and A3,
are unchanged. The other passages of §4.8, §8.2, §8.4 and §10.2 quoted in this
record are quoted as they stood before ADR-0016.

## Exception — the removal condition of a sole owner (ADR-0017)

Once ADR-0017 is implemented, the removal condition of a complete result with
one owner is excepted, and nothing else: its two lines in cases 01, 07, 11, 17
and 18 of the `who` baseline are edited, and that baseline's README is their
provenance. The statements above that other expected files are as captured, or
that the capture is their provenance, do not hold of these lines.

## Amended by ADR-0018

Once ADR-0018 is implemented, every document carries `tool_tags` and `gofips140`
and every screen a line for each, and nothing else changes: the comparisons
insert them, and no recorded file is edited.
