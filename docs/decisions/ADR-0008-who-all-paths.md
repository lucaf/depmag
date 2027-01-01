# ADR-0008 — `who --all-paths`: every path per owner

**Status:** Accepted; **Amended:** 2026-12-24 by ADR-0015 (the section "Amended by ADR-0015"); 2026-12-25 by ADR-0016 (the section "Amended by ADR-0016"); 2026-12-28 by ADR-0017 (the section "Amended by ADR-0017"); 2027-01-01 by ADR-0018 (the section "Amended by ADR-0018")
**Date:** 2026-11-01

## Owner acceptance

The owner accepted this record in the change that sets its status. That
change does three different things, kept apart here.

- **Adopted normative contract.** The block under *Proposed specification
  amendments (P)*, P1-P10, is applied to `spec/depmag_spec.md` in the same
  change. The block is kept byte for byte, so its hash below still holds.
  Its "Current" excerpts and its line numbers are historical: they state the
  specification at `703293457854e22804b0e9a67041de3dee479d01`, before
  adoption, not the current text.
  - The words and their order are the block's. P1, P2, P4, P5, P6 and the
    three P9 cells are the block's lines byte for byte, and P2's eight
    paragraphs and two examples keep the block's line breaks. P3's and P10's
    sentences are joined onto the one-line paragraphs they extend. P7's
    sentence and P8's phrase are each rewrapped onto one more line than they
    had; P8 leaves one short line.
  - ADR-0007 is edited in the same change. F1-F3 amend C5 and C6, with their
    accepted wording quoted as historical. F4 clarifies C1, whose policy is
    unchanged. F5 annotates the owner-acceptance note, which also completes
    F9. The same change records the accepted `--packages` implementation
    and A3's selected scope, and notes that implementation's acceptance
    beside the §11 coverage sentence.
- **Implementation acceptance conditions.** AC2-AC8 and *§11 obligations* are
  requirements on the implementation. AC1 is planning and acceptance
  guidance: it records the selected strategy, which has not been
  implemented, and the runtime checks written against it. None of this is
  behaviour of this build.
  The three §11 cells P9 extends keep their keys and stay registered against
  tests that do not use the flag. That registration does not establish the
  new clauses; AC8 requires the tests that will.
- **Still to be done.** `--all-paths` is not implemented, and this build
  still refuses it by name, with exit 2. The implementation, its tests, its
  independent reviews and its acceptance are pending, and so are F6-F8,
  F10 and the implementation notes.

**Written at adoption.** These were edited after the proposal's reviews,
which did not see them. They change no specification text:
- AC1 as a whole, which replaces the proposal's AC1:
  - the selected implementation strategy, its status, and the reporting
    rule for a different strategy;
  - the runtime checks and the named graphs;
  - the diamond's direct edge from `a` to `a/d` and the expectations it
    changes, together with the sentence marking the diamond as a future
    fixture;
  - the `variantorder` reconvergence fact;
  - the retirement of `partialdepfixed` from AC1's work checks;
- S9's *Implementation plan*, and the sentences of the AC preamble that
  mention AC1 and the diamond;
- S8's and *Consequences*' statement of the default sentence;
- this section, the opening sentences of *F*, and F9's status.

The rest of this record was written while it was `Proposed`, and reads
accordingly.

An earlier draft of this record, at
`8c5d5de2443e7c56eca69fa16bcfa44e925a7216` on
`candidate/who-all-paths-proposal`, is withdrawn and replaced by this
proposal.

### Implementation acceptance

*Added by a later owner records correction.* It supplements *Owner
acceptance* and leaves the text above unchanged. Three events are kept
apart:
- **Adoption.** The record became `Accepted`, and P1-P10 were applied, in
  `ee7490135a7774d612a6add00b9f5dc84f0d9e03`.
- **Implementation acceptance.** The owner accepted the implementation at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`. Since then `who --all-paths`
  is answered, alone or with `--packages`, and is no longer refused. The
  acceptance includes the §11 registrations accepted with the
  implementation (AC8). Its reported basis, relayed by the owner, is the
  implementation report's AC1-AC8 correspondence between obligations,
  production code and tests; the code, fixture and semantic reviews of
  `03f94e4`; and the owner's resolution of CR-1 on the internal
  representation (below). The source facts this note states were checked
  at `03f94e4` by this records correction.
- **This note.** It was written in a later owner change. The implementation
  commit changed no file under `docs/`, so the passages below kept their
  wording through it and until this note.

These passages are historical, overtaken by that acceptance, and are kept as
written:
- *Owner acceptance*: "which has not been implemented" and "None of this is
  behaviour of this build", and the whole *Still to be done* bullet;
- *Decision question*: "This build refuses the flag by name, with exit 2.";
- *What the build does*, which describes `7032934`, as its heading says;
- S9's and AC1's "Implementation has not started.";
- the registration status: *Owner acceptance*'s "stay registered against
  tests that do not use the flag. That registration does not establish the
  new clauses; AC8 requires the tests that will.", and *§11 obligations*'
  "The three rows are registered today against tests that do not use the
  flag" and "The implementation must add the assertions and update each
  registration's reading to say which tests exercise the `--all-paths`
  clause." The implementation commit updated `internal/docs/matrix_test.go`
  with `--all-paths` registrations for the three rows. Registration alone
  is not proof of coverage. At `03f94e4` that file says so itself (lines
  18-19): "It proves that a mapping exists and that the tests it names
  exist. It cannot prove that a mapped test exercises its row". The
  following registry-limit sentences remain current: "The registry checks
  that a mapping exists and that its tests exist. It does not check that
  they exercise a row's new clause.";
- the amended diamond's "a requirement on a future fixture": the fixture
  `diamond` is part of the implementation;
- *Implementation notes*: the refusal, its comment, the usage string, the
  refusal tests and `README.md` were changed by the implementation. Its
  follow-up on the `RequiresAllOwnershipPaths` comment in
  `internal/model/model.go` was not: that comment is unchanged at
  `03f94e4`;
- *F*'s "F6-F8 and F10 wait for the implementation", and the heading
  "to annotate when the implementation ships". ADR-0007's note *Status at
  ADR-0008's implementation* takes them up;
- *Compatibility / migration*: "The refusal and its tests change with the
  implementation."

This note records the acceptance and its basis; it does not reperform the
implementation review. It claims no verification on native Linux and no
completion of the project as a whole.

#### Implementation representation

This supplements *Owner acceptance*. It is the owner's resolution of CR-1,
an implementation-review finding on where each owner's paths are held. The
decision below is the owner's, relayed through the task brief for this
correction. Neither it nor CR-1 is measured here. The code locations after
it were checked against `03f94e4`. The owner's decision:

> For exhaustive per-owner paths, §8.2's OwnerResult.Paths defines the
> required semantic data and owner-level document field. The implementation
> may store that data in collect.WhoReport.Paths at the reporting boundary,
> provided owner association, values, presence rules and reporting behavior
> match. This decision does not relax placement requirements backed by an
> explicit correctness rationale, including MatchedPackages.

At `03f94e4` the data is `collect.WhoReport`'s field `Paths`
(`internal/collect/who.go`), a map from each owner's root to its listed
paths, set only with `--all-paths`. `model.OwnerResult` has no `Paths`
field. The document emits each owner's entry as that owner's `paths`
(`ownerDoc`, `internal/report/document.go`).

The basis is §8.3 (line 2183 of `spec/depmag_spec.md` at `03f94e4`):
"Analysis never depends on reporting. Result types are the interface
between them, and terminal formatting never leaks into the model." Listed
paths are a reported view: printed by package path, merged where they print
alike, and ordered by printed sequence (§6.4, §8.4, §10.3). The
implementation builds that view at the reporting boundary and holds it
there, beside the analysis result. `model.OwnershipResult` is unchanged, and
each of its fields has the same value with and without the flag. Keeping
that separation supports this representation. It is a reason for this
placement only. It does not say that every flag-dependent semantic field
breaks §8.3, and it sets no general rule for concrete layouts.

What remains for the code: SR-2, an implementation-review finding relayed
by the owner, is that the code lacks an explicit cross-reference to the
host type §8.2 declares. The code does explain the placement:
`internal/collect/who.go:70-75` at `03f94e4` says the paths are "Carried
beside the result, as Packages and Reached are", but names neither §8.2 nor
`OwnerResult`. This note records the decision and does not add that
cross-reference.

### At ADR-0010's adoption

ADR-0010 annotates S10, S12, AC3, AC7, *JSON shape*'s compatibility line and
*Consequences* for the producer identification it adds to every result, each
marked where it stands. `schema_version` stays 1. Producer identification is
adopted, not implemented: the program on `main` reports no producer until
ADR-0010's implementation is accepted.

## Decision question

§6.1 declares `--all-paths` for `who`, and §6.4 says exhaustive enumeration
"is available behind `--all-paths` and is never the default". This build
refuses the flag by name, with exit 2. What is an owner's path, which paths
are listed and in what order, how are they printed and emitted, how does the
flag combine with `--packages`, `--tests=only`, a package subject, an
ownerless subject and a subject that is not external, and what must the
eventual implementation establish before it is accepted?

## How this record is organised

Each statement is one of these kinds, and is labelled:

- **E — existing requirements.** What the specification already says,
  quoted at the cited lines.
- **D — derived consequences.** What follows from E, with the derivation.
  None is a choice.
- **S — owner-selected decisions.** What the owner selected for this
  proposal. None is claimed to be compelled by E. Clauses that come from the
  owner's repair brief of 2026-11-01 say so.
- **X — the no-repeated-node description.** Kept at the owner's direction,
  with the explanation the owner's repair brief asks for.
- **P — proposed amendments.** The exact specification text, in one
  delimited block.
- **AC — implementation acceptance conditions.** What the eventual
  implementation must establish by executable test. Nothing here implements
  or proves any of them.
- **F — owner-only follow-ups to Accepted ADR-0007.**

Evidence is kept apart: **H** is owner-relayed historical measurement, and
**N** is what this session inspected. Expectations derived by hand from
fixture sources are marked *hand-derived*; they are inferences until an
implementation measures them.

Citations are to `spec/depmag_spec.md` at
`703293457854e22804b0e9a67041de3dee479d01` (sha256
`ec05a11d4f8ccfed8591e890a0229f08d9737bc8de1d4a329e3b7a38282c821c`), by line,
with the text quoted beside them. Code citations are source inspection at the
same commit.

## Identities

- **Node.** A node of the analysis graph, a `model.PackageID`, at variant
  identity. §10.2, 2587: "graph construction   variants are distinct nodes,
  keyed by (path, variant)".
- **`F0`** is a set of nodes. §8, 1830: "FirstPartyClosure
  map[PackageID]bool   // F0, §2.4". Membership is a property of a node, not
  of a package path.
- **Package path.** The underlying import path a node stands for. §10.2,
  2588: "reporting            counts and sets aggregate by underlying package
  path".
- **Head.** The head of an entry edge. §2.6: "`E_X = { (f -> p) : f ∈ F0, p
  external, module(p) = X }`". A head is external, so it is never in `F0`.
- **Subject node.** A node whose package path is the subject, for a package
  subject, or whose module is the subject, for a module subject. In code,
  `reach.Who` matches `in.PathOf[p]` or `in.ModuleOf[p]` against the subject
  string, over node IDs.
- **`W_X`.** The nodes `R_X`'s walk visits: those reachable from `X`'s heads
  without entering `F0`.
- **`B`.** The subject's co-reachable set: the nodes outside `F0` from which
  some subject node can be reached without entering `F0`. The subject nodes
  are in it. It depends on the subject, the graph and `F0`, not on an owner.
- **`C_X`.** `B ∩ W_X`, the owner-local view of `B`: the nodes of `W_X` from
  which some subject node can be reached without entering `F0`.

## Existing requirements (E)

- **E1. Paths are per owner, one shortest by default.**
  - §6.1, 1405: "`--all-paths     every path per owner instead of one
    shortest`".
  - §6.4, 1662: "Default: one shortest explanatory path per owner."
  - §6.4, 1670: "Exhaustive enumeration is available behind `--all-paths`
    and is never the default."
- **E2. `R_X`'s walk.**
  - §3.4, 448-449: "R_X = external packages reached from X's entry edges by
    a walk that does not expand any package in F0, before removal".
  - §3.4, 463-467: "`R_X`'s walk begins at the heads of `X`'s entry edges. A
    package of `F0` that the walk reaches is not added to `R_X` — it is
    first-party, not external — and its imports are not followed: the walk
    has arrived back at the frontier, and what lies beyond it belongs to
    whichever root crosses there. Packages outside `F0` are expanded normally
    whatever their class, first-party ones included".
- **E3. Owners and their paths.**
  - §4.8, 1238: "owners(p) = { X : p ∈ R_X }".
  - §6.4, 1658: "Their *paths* to the subject must be eliminated, which may
    happen through an upgrade or a refactor."
- **E4. Variant identity.** The two §10.2 lines under *Identities*, and
  §10.3, 2604-2605: "These are distinct nodes during analysis and are
  aggregated by underlying package path only when a count or set is reported
  (§10.2)."
- **E5. Ownership under `--tests=only`.**
  - §10.2, 2540-2546: "**`who`** — the subject is resolved against
    `G_test`. "Ownership" here means which direct roots own the subject and
    what follows from that: the owners, one shortest path per owner, the
    removal condition, and whether that condition is complete, with the
    boundaries that make it incomplete. It does not mean the package counts.
    Ownership in this sense is computed in `G_test` and is not projected,
    because a test-only route may pass through runtime packages and
    truncating those paths would produce false owners."
  - §10.2, 2549-2552: "The reason for keeping ownership in `G_test` protects
    which owners appear, and projecting a count cannot add or remove an
    owner, so an owner that reaches only runtime packages of the subject
    stays listed with a count of zero."
  - §10.2, 2558-2559: "Projection is applied to reported sets only. It is
    never applied to the graph before analysis."
- **E6. A subject that is not external.** §6.4, 1573-1575: "It reports no
  owners, no package count and no removal condition, and no zero or empty
  list in their place." §8.4, 2239-2241 says the same of the
  `not_third_party` payload.
- **E7. Exit codes and documents.**
  - §6.1, 1414-1415: "0  analysis completed" and "2  analysis or
    configuration error".
  - §8.4, 2097-2098: "`--json` writes one document, and only when the
    command exits 0. A run that exits 2 writes none, so no document holds a
    partial or unbalanced result."
- **E8. Emission and order.** §8.4, 2134-2143:
  - "Every list is emitted, `[]` when empty, except `module.rules` (§8) and
    the lists a `not_third_party` answer does not carry (below)."
  - "A field with no value is `null`, not omitted […] The exceptions are
    `config` and its `path`, omitted by §8, a source's `owner`, which §8
    sets only on a module source, and `test_only` (below)".
  - "Package lists are in canonical package order (§8), module lists in
    module-path order, `roots` and `owners` by root, module rows by module,
    edges by tail then head, and `shortest_path` in path order."
- **E9. Identity and shape.**
  - §8.4, 2122-2123: "A result's identity is its `target`,
    `effective_context`, `matched_packages`, `first_party_modules` and the
    configuration's `digest`."
  - §8.4, 2130-2132: "`schema_version` is one integer for the whole
    document, whatever the command. It says what shape a document has, and
    never that two results are comparable."
- **E10. Reporting boundary.** §8.3, 2090: "JSON exposes the same semantic
  objects the text reporter consumes."
- **E11. Removal conditions.**
  - Shared, §6.4, 1627-1629: "No single root is sufficient. Under the
    current graph, all paths from these direct roots to golang.org/x/net
    must be eliminated before the module becomes unreachable from
    ./cmd/server."
  - Sole-owned, §6.4, 1650-1651: "Eliminating client-go's current path to
    this module makes it unreachable" / "from the selected target."
  - Qualified, §4.8, 1305: "Eliminating the listed root paths is necessary
    but may not be sufficient."
- **E12. Cost.** §12, 2843: "Naive per-root recomputation is `O(R · (V +
  E))`." §12, 2845: "Do not implement dominator analysis, reference
  counting, or subgraph memoization before profiling demonstrates a need."
- **E13. A failed load is not analysed.** §9, 2268-2275: "`go list` is run
  without `-e`, and a non-zero exit is the guard against a truncated graph.
  […] So on a non-zero exit DepMag reads none of the records `go list`
  printed on standard output, and exits 2 with no result."

### What the build does (source inspection at `7032934`)

- `cmd/depmag/main.go`, function `who`, refuses the flag before subject
  resolution: "depmag: --all-paths is not available in this build.", exit 2.
- `reach.Who` reads owners from `Attribution.Owners` over the subject's
  nodes. For each owner it calls `frontierShortestPath(heads, in.Edges,
  in.F0, isSubject)`, a breadth-first walk from that root's heads that never
  enqueues a node of `F0` and returns at the first subject node it dequeues.
  Its comment: "It must be the frontier-stopping walk and not plain
  reachability, for the reason R_X is (ADR-0004 rule 1)".
- `internal/reach/who.go:230`: "`out.RequiresAllOwnershipPaths =
  len(out.Owners) >= 2`". `OwnershipResult.Assert` checks the same equality
  (`internal/model/model.go:823`: "`if r.RequiresAllOwnershipPaths !=
  (len(r.Owners) >= 2) {`").
- `removalCondition` (`internal/report/who.go`) chooses among four wordings
  in this order: incomplete with no owner; incomplete; then, on a complete
  result, `RequiresAllOwnershipPaths` for the shared sentence; otherwise the
  sole-owned sentence. The boolean is read only on a complete result.
- `collect.aggregateWho` maps each node of a shortest path to its package
  path.
- `internal/collect/collect.go` builds the graph's edges from each record's
  `Imports` as `go list` reports them, keeping only imports of loaded
  packages and removing duplicates. It adds no other edge.
- The result is computed before anything is written, for the screen
  (`whoScreen` calls `whoReport` first) and for the document
  (`writeDocument` marshals the whole document, then makes one `Write`).

## Derived consequences (D)

**D1. Paths are listed per owner only.** E1 says "every path per owner".
- A route that no direct root controls is listed under no owner. Such a
  route leaves `F0` through a `local` module, or starts at a matched package
  outside `F0`. The qualified removal condition already states that one
  exists (§4.8).
- A subject with no owner has no path to list.

**D2. The traversal boundary is `R_X`'s walk.** An owner's paths explain why
it is an owner: why `R_X` contains a subject node (E3).
- By E2, that walk starts at `X`'s heads and never expands a node of `F0`.
  What lies beyond an `F0` node "belongs to whichever root crosses there".
- By E2, it expands every other node "whatever their class". So a path may
  contain a `local` package, a first-party package outside `F0`, or the head
  of another entry edge, of `X` or of another root.
- A head is expanded like any other node outside `F0`. Reaching one
  therefore does not of itself end a path or transfer it to that head's
  root.
- **Seed handling.** Paths start only at heads. The target's matched
  packages are not path starts: a matched package outside `F0` begins a
  route no root controls, counted by completeness (D1). The walk would skip
  a head in `F0`; none exists, since a head is external (§2.6).
- Plain reachability would cross `F0` and list routes that leave it through
  another root's entry edge or a `local` module. ADR-0004 rule 1 rejects it
  for `R_X`, and the code's default path follows `R_X`'s walk for that
  reason (quoted above).

This boundary is derived. Where a path *ends* is not: that is S4.

**D3. `F0` is decided per node.** `F0` is a set of nodes (E4). So "contains no
node of `F0`" is decided at variant identity. A variant of a package can lie
on a path while another node of the same package path is in `F0` (H4,
`varf0`; AC5, `variantorder`). A check written on printed package paths
would reject that path wrongly.

**D4. Under `--tests=only`, paths are `G_test`'s and are not projected.**
- E5 counts "one shortest path per owner" as part of ownership.
- E5 gives the reason ownership is not projected: "a test-only route may pass
  through runtime packages and truncating those paths would produce false
  owners".
- That reason is about paths as routes. It holds for every path of an owner,
  not only for a shortest one.
- So each owner's paths are computed in `G_test` and are not projected, as
  under `--tests=include`. They are exactly the paths `--tests=include`
  lists for the same target and subject, including paths through or ending
  at runtime packages. They are not truncated to test-only packages.
- E5 also keeps an owner that reaches only runtime packages "listed with a
  count of zero". Such an owner keeps its paths, since paths are not
  projected, so its `paths` list is not empty (AC3).

This is a derivation from existing authority, not an owner-selected
alternative. P8 makes §10.2 say it.

**D5. A successful answer is exhaustive.** E1's "every path" and
"Exhaustive enumeration" exclude a successful answer that lists some paths
and omits others. They do not by themselves exclude a refusal, with no
result, above a threshold. S7 decides that.

**D6. Every owner has a path, and the default's is one of them.**
- `X` owns the subject when its walk reaches a subject node. That route, cut
  at its first subject node (S4), is a path of `X`.
- The default's breadth-first path starts at a head, enters no node of
  `F0`, and returns at the first subject node it reaches, so its earlier
  nodes are not subject nodes. Printed, it is therefore one of `X`'s listed
  paths.
- No path of `X` has fewer nodes, because the breadth-first walk finds a
  minimum over every head and every subject node. A printed path has one
  package path per node, and S6 puts the fewest first. So the default's
  path has as many package paths as the first of `X`'s listed paths.
- It need not be that first path. §6.4 fixes that the default path is a
  shortest one, "Default: one shortest explanatory path per owner" (1662),
  and fixes no tie-break. The breadth-first walk breaks ties in the order it
  discovers node IDs; S6 orders printed package paths. AC5's
  `variantorder` graph is a case where the two differ.
- These two cross-checks, membership and equal length, are consequences of
  the definitions. They compare printed sequences after S5's merge. No
  contradiction with the existing field was found.

**D7. Paths of different owners never coincide.** A path's first node is a
head of its owner, in its owner's module (§2.6). Printed paths of two owners
differ at their first entry, so S5's merge never joins two owners' paths.

**D8. `RequiresAllOwnershipPaths` does not change with the flag.**
- It is computed as `len(Owners) >= 2` (quoted above), and the flag changes
  no owner (S1, S3). It does not select `--all-paths`.
- The reporter reads it only on a complete result. An incomplete result's
  condition is qualified whatever its value.
- It counts owners, not paths: a sole owner can have several listed paths
  and the boolean is then false. *Hand-derived:* `vendorplain`
  `--module ./cmd/v corp.example/auth` has `[auth]` and `[auth/jwt]`, since
  `cmd/v` imports both and neither imports the other.
- This record makes no general claim about what eliminating one path, or
  removing one edge, accomplishes. It does not equate the boolean with any
  reading of "no single path elimination removes the subject", §11.4's
  wording for its two-owner fixture.
- P4 states the computation in §8.2's comment and leaves it unchanged.
- No evidence that any consumer has misread the field is claimed.

**D9. Enumeration completes before the document is written.**
- E7: an exit of 0 means the analysis completed, an exit of 2 is an
  analysis error, and a run that exits 2 writes no document.
- An enumeration can fail after it starts, for example on an internal
  invariant check, which returns an error and exit 2.
- If the document were written while enumeration ran, such a failure would
  leave part of a document on the standard output of a run that exits 2.
- So enumeration completes before any byte of the document is written. This
  follows from E7. It is not an implementation preference. How the result is
  held meanwhile is left to the implementation.

Its limits:
- It removes enumeration as a cause of a partial document. It does not make
  standard output atomic, and it does not prevent every failure after
  writing has begun.
- E7's requirement applies to every exit of 2, including one a fatal Go
  runtime error causes. This record neither relaxes it nor claims that it is
  met in every such case. Fatal-error behaviour, out-of-memory among it, has
  not been measured.
- Termination by an external signal is not an ordinary DepMag exit status.
  No exit code is added, and nothing is promised after a termination the
  program cannot catch.
- No cancellation feature is added, and §6.1's exit codes are not amended.

## Owner-selected decisions (S)

- **S1. Subjects.** The flag is accepted for a package and for a module
  subject. Subject resolution, ambiguity handling and their errors are
  unchanged: an ambiguous or unreachable subject exits 2 as it does without
  the flag.
- **S2. Composition with `--packages`.** `--packages` selects the existing
  per-package owner section. `--all-paths` expands the owners' paths. Neither
  selects a subject kind. With `--json`, `--packages` still changes nothing
  (ADR-0007), so `--json --packages --all-paths` writes what
  `--json --all-paths` writes.
- **S3. Answers kept.** A subject that is not external is answered as now,
  in both formats. A subject with no owner keeps its screen, and no path is
  invented for an owner that does not exist.
- **S4. A path stops at the first subject node.** A route that continues
  past one subject node to another is not listed; its prefix up to the first
  is. *Hand-derived witness:* `partialdepfixed`, module `example.com/ext`,
  whose head `ext/p` is itself a subject node, has exactly `[ext/p]`; a
  continuing rule would add `[ext/p, ext/q]`.
- **S5. Printing.** Paths are printed by underlying package path. Routes of
  one owner whose printed sequences are equal are one path.
- **S6. Order.** An owner's paths are ordered by number of nodes, then by
  their printed sequences compared lexicographically, each position's
  package paths compared byte by byte. Owners keep their existing order.
- **S7. No cap, no truncation, no threshold.** Every distinct printed path is
  listed. No threshold is selected, because the available evidence does not
  justify a number.
- **S8. Terminal output.**
  - The existing path idiom is used, with one exact example of the flag-on
    layout.
  - On the screen the flag changes only how the owners' paths are rendered
    and, in one case, the removal sentence. Everything else is as without
    the flag. *(Owner's repair brief.)*
  - The several-path sentence, saying that every listed path must be
    eliminated, is printed only when the result is complete, it has exactly
    one owner, and that owner has more than one listed path, counted after
    S5's merge. With one listed path the existing sole-owned sentence is
    printed. An incomplete result keeps its qualified condition however many
    paths its owner has. *(The three conditions are the owner's repair
    brief's.)*
  - The default sole-owned example is "Eliminating client-go's current path
    to this module makes it unreachable". A narrow ruling of the owner
    preserved that example unchanged, so which wording is printed is
    settled. What remains open is the general adequacy of that wording for
    a sole owner with several paths, where "current path" names one of
    them. The owner's ruling, in the owner's words: "The owner chose to
    preserve the default sole-owner example unchanged. This does not
    establish that eliminating any one route always makes a sole-owned
    subject unreachable."
- **S9. Pruning within the walk.** Enumeration expands only nodes from which
  a subject node can be reached without entering `F0`. Plain graph
  reachability is not enough: it may cross `F0` and leave through another
  root.
  - *(Owner's repair brief.)* Those nodes may be found once for the subject,
    as a co-reachable set `B` shared by every owner, because all owners use
    the same graph and the same `F0` cut. Separately stored sets per owner
    are not required; an implementation may derive the owner-local views
    `C_X = B ∩ W_X`.
  - *Implementation plan.* AC1 records the selected implementation
    strategy:
    - reverse adjacency;
    - a backward walk with global processed-node tracking that does not
      enter `F0`;
    - forward enumeration through the qualifying graph, run only with
      `--all-paths`.

    It also records the runtime checks written against that strategy, among
    them that each node's reverse adjacency is processed at most once per
    invocation. That is planning and acceptance guidance, not a measured
    complexity result. Implementation has not started.
- **S10. JSON.** `schema_version` stays 1 and default documents keep their
  bytes. With `--all-paths`, the owners payload carries `paths_reported:
  "all"` and each owner carries `paths`. Existing fields, `shortest_path`
  among them, are kept. The marker is reporting metadata, not part of
  `effective_context`, since the flag does not affect graph construction.
  Answers that are not external keep their shape. *JSON shape*, below, gives
  the presence rules.
  - *(Owner's repair brief.)* For otherwise identical invocations with and
    without the flag, every existing field keeps its exact value. The marker
    and the `paths` lists are additions. Each owner's `shortest_path` is
    exactly its value without the flag, not a replacement chosen from the
    enumerated paths. D6's two cross-checks hold of it; equality with
    `paths[0]` is not required.
  - *Annotated at ADR-0010's adoption.* Default documents keep their bytes
    except for the producer identification ADR-0010 adds to every result: the
    document's `producer` member, where ADR-0010 places it.
- **S11. The screen waits for enumeration.** The successful screen is
  printed only after enumeration completes. This is the owner's choice for
  terminal output. It is separate from D9, which §8.4 compels for documents
  only.
- **S12. Defaults unchanged.** Without `--all-paths`, every screen and
  document is unchanged, byte for byte.
  - *Annotated at ADR-0010's adoption.* Except for the producer identification
    ADR-0010 adds to every result: the document's `producer` member and the
    screen's producer line, where ADR-0010 places them.

## The no-repeated-node description (X)

**X1. A path visits no node twice.** The block defines a path as "a sequence
of distinct nodes". The owner's repair brief keeps that description and
directs the explanation below. It is not a cycle-handling feature, and no
ruling on cycle semantics is claimed.
- For the successful Go import graphs DepMag analyses, the description adds
  no separate traversal policy. The Go command rejects import cycles, and a
  load it rejects produces no analysis result (E13).
- Supporting evidence, not a universal proof: Collect refused a runtime
  import cycle and a test-build import cycle in the layouts measured (H5).
- Collect's edges are exactly the imports `go list` reports, filtered and
  deduplicated (source inspection above), so Collect adds no edge that could
  close a cycle the Go command did not see. Source inspection found no
  accepted graph that contradicts the description.
- "Distinct" is at variant identity. Different variant nodes can print the
  same package path; S5's merge is about printed paths, not about this
  description.
- No visited set per route is required to enforce it. Bookkeeping that the
  backward walk needs, such as a visited set over nodes, is not affected.

## JSON shape

**Presence rules.**
- `paths_reported` is present, with its only value `"all"`, exactly on an
  `"owners"` payload of a run given `--all-paths`. It is absent otherwise,
  and never on a `not_third_party` payload.
- `paths` is present on every owner exactly when its payload carries
  `paths_reported`, and absent otherwise. When present it is never empty
  (D6).
- The marker's own omission rule does not exempt `paths` from E8's "Every
  list is emitted". `paths` needs its own exception there, and P5 adds both.
- With no owner, `owners` is `[]` and `paths_reported` is still present.
- **Exact values** (S10). For otherwise identical invocations, removing
  `paths_reported` and every `paths` from the flag-on document leaves the
  flag-off document's values exactly, `shortest_path` included.
- **Cross-checks** (D6). For every owner, `shortest_path` is a member of
  `paths`, and its length equals that of `paths[0]`. Both compare printed
  sequences after S5's merge. `shortest_path == paths[0]` is not required.

*Hand-derived illustration*, the owner `corp.example/b` of `whoincomplete`'s
`corp.example/y`, whose default document is
`cmd/depmag/testdata/whobaseline/05.json.stdout`:

```json
{
  "root": "corp.example/b",
  "subject_packages_reached": 2,
  "shortest_path": ["corp.example/b", "corp.example/y/p1"],
  "paths": [
    ["corp.example/b", "corp.example/y/p1"],
    ["corp.example/b", "corp.example/y/p2"]
  ]
}
```

The payload beside it carries `"paths_reported": "all"`. Key placement is
left to the implementation.

**Compatibility, checked against the readers rather than inferred from the
version.**
- Default documents keep their bytes (S12), so no reader of a default
  document sees a change.
  - *Annotated at ADR-0010's adoption.* Historical: ADR-0010 requires
    default documents to carry `producer` (S12). ADR-0010's *Readers of the
    documents* inspects the three readers' source at `0393107` and measures
    one, `internal/scopecheck`, on documents into which a script inserted a
    `producer` member.
- ADR-0005's checker reads `surface` documents only. ADR-0005, 714-716:
  "Every other field is ignored. A document with no `surface.roots` array
  is not a `surface` document and is refused".
- `internal/corpusownership/document.go` refuses a document without a
  surface payload ("no surface payload with roots and external_modules"),
  and so does `internal/corpusreport/evidence.go` ("no surface payload").
- No non-test code in the repository decodes a `who` document. A search for
  the payload's keys outside the producer finds none.
- So no reader in the repository changes behaviour. A strict reader outside
  it that refuses unknown keys in `who` documents would refuse an
  `--all-paths` document, which exists only when the flag is given.
- Under version 1 the owners payload already has shapes told apart by a
  discriminator: `test_only` by `effective_context`. `paths_reported` is a
  further discriminator, stated where it applies. E9's sentence on
  `schema_version` is left unchanged.

No contradiction with ADR-0005 or the readers was found.

## What this proposal leaves unamended

- **Identity**, §8.4, 2122-2124. The subject is not part of a result's
  identity. Documents with one identity may differ in subject and payload,
  which is what lets them be joined. No identity sentence is added.
- **Shape**, §8.4, 2130-2132. The global sentence stays as it is. The
  existing presence discriminators are `effective_context` for `test_only`,
  a source's kind for its `owner`, and `answer` for the `not_third_party`
  fields. None is listed or restated, and the new one is stated locally.
- **§6.1's exit codes.** No cancellation feature, no new code (D9).
- **"Nothing else is emitted"**, §8.4, 2246-2249. The new fields are named in
  §8.4 itself.
- **§12's second sentence.** A walk that computes `B` is a reachability
  computation, not dominator analysis, reference counting or subgraph
  memoization. Requiring it needs no exemption.
- **§11.4's "no single path elimination removes Y".** It is true of its
  two-owner fixture.
- **ADR-0005.**

## Proposed specification amendments (P)

Each amendment, and why it is needed. Every location is one the owner
expected, except P7, which is justified on its own.

- **P1. §6.1's flag line.** "instead of one shortest" conflicts with S10,
  which keeps `shortest_path` beside `paths` in the document. The new line
  also names §6.4.
- **P2. §6.4, *Paths*.** It states what the flag leaves unchanged (S1, S3,
  S8, S10), defines a path (D2, D3, S4, X1), printing and merge (S5), the
  preserved shortest path and its cross-checks (S10, D6), exhaustiveness
  (D5, S7), order by reference to §8.4 (S6), `--tests=only` (D4), pruning
  and the shared set (S9), completion (D9, S11), the layout (S8) and the one
  changed removal sentence with its three conditions (S8).
- **P3. §6.4's `--packages` paragraph.** Its sentence "Paths are unchanged:
  one shortest path per owner." contradicts S2.
- **P4. §8.2.** It states the boolean's computation (D8), and declares
  `Paths`, so §8.4's snake_case rule names it `paths`.
- **P5. §8.4's emission and order paragraph.** Three separate changes:
  - a list exception for `paths`. Without it, E8 requires `paths` on every
    owner of every document, as `[]` where there are none.
  - an omitted-field exception for `paths_reported`, beside `test_only`.
    E8's list of fields omitted rather than `null` is closed.
  - the order within a path and among the paths of one list. E8 orders
    `shortest_path` only, and has no order for a list of paths.
- **P6. §8.4's `owners` answer.** The two fields, their presence, the exact
  values of every other field, the preserved `shortest_path` and its
  cross-checks, the zero-owner case, non-projection and the unchanged
  boolean (S10, D4, D6, D8).
- **P7. §8.4's join sentence (additional location).** "The join does not
  reach an entry edge's ends or a `shortest_path`, which are not projected."
  This is a parallel clarification, not a compelled one. The join's list of
  fields (2156-2157) is closed, so the join does not reach `paths` without
  it. It is kept so that the sentence naming the unprojected path data does
  not name `shortest_path` alone.
- **P8. §10.2's `who` bullet.** It makes D4 part of the text.
- **P9. §11, three *Expected invariant* cells.** See *§11 obligations*.
- **P10. §12.** One sentence: the bound is per-root recomputation's, not
  enumeration's.

The amendment text is the block between the two marker lines below. Its
SHA-256 is:

```text
9001ba32b64bbd0e2e4a240c1d426abd1e0b135540024efbb3792572ae0d05f1
```

That is 291 lines, from the opening four-backtick `text` fence to the
closing four-backtick fence.

**What is hashed.** Every line strictly between the begin marker line and the
end marker line, each with its newline, the last included. The marker lines
are excluded. The fence lines inside them are included.

**The command.** It is run from the repository root. A marker matches only as
a whole line, byte for byte, so the command, which names the markers inside
longer lines, does not match itself. Unless the file has exactly one begin
line before exactly one end line, it prints nothing on standard output,
writes a diagnostic to standard error and exits 1.

```sh
python3 -I -c '
import hashlib, sys
B = b"<!-- adr-0008-proposed-spec:begin -->"
E = b"<!-- adr-0008-proposed-spec:end -->"
ls = open(sys.argv[1], "rb").read().split(b"\n")
b = [i for i, l in enumerate(ls) if l == B]
e = [i for i, l in enumerate(ls) if l == E]
if len(b) != 1 or len(e) != 1 or b[0] > e[0]:
    sys.exit("ADR-0008: need exactly one begin line before exactly one end line")
print(hashlib.sha256(b"".join(l + b"\n" for l in ls[b[0] + 1:e[0]])).hexdigest())
' docs/decisions/ADR-0008-who-all-paths.md
```

<!-- adr-0008-proposed-spec:begin -->
````text
Amendments to spec/depmag_spec.md at
703293457854e22804b0e9a67041de3dee479d01. Each names the text it replaces,
quoted, and gives the replacement in full.

P1. §6.1, line 1405.

Current:

--all-paths     every path per owner instead of one shortest

Proposed:

--all-paths     every path per owner, not only one shortest   (§6.4)

P2. §6.4, *Paths*: the sentence at line 1670 is replaced by the eight
paragraphs and two examples below, the last paragraph beginning "With one
listed path".

Current:

Exhaustive enumeration is available behind `--all-paths` and is never the default.

Proposed:

Exhaustive enumeration is available behind `--all-paths` and is never the
default. The flag is accepted for a package or a module subject and selects
no subject kind. It does not change subject resolution or ambiguity
handling, the owners or their order, the package counts, ownership, or
completeness and its boundaries: each is exactly as without the flag. A
subject that is not external is answered exactly as without the flag, in
both formats. A subject that no direct root owns has the same screen as
without the flag: no path is listed for an owner that does not exist, and
none for a path no direct root controls, which the qualified removal
condition states (§4.8). On the screen the flag changes only how each
owner's paths are rendered and, in the one case below, the removal
sentence; everything else on the screen is as without the flag. In the
document every field written without the flag keeps its exact value, and
the flag adds only the fields §8.4 names for it.

Paths are defined on the analysis graph, whose nodes are packages at
variant identity (§10.2). Membership of `F0` is a property of a node, not of
a package path: a variant of a package can lie on a path while another node
of the same package is in `F0`. A path of an owner `X` is a sequence of
distinct nodes. It starts at the head of one of `X`'s entry edges and follows
import edges as `R_X`'s walk does (§3.4), so no node of it is in `F0`. Any
other node can lie on it, whatever its class: a `local` package, a
first-party package outside `F0`, or the head of another entry edge, of `X`
or of another root. Reaching a head does not of itself end a path or make it
that head's root's. A path ends at the first subject node it reaches: a node
of a package of the module, for a module subject, or a node of the package,
for a package subject.

A path is printed as the sequence of its nodes' package paths (§10.3).
Different nodes can print the same package path, so two paths of one owner
can print alike. Such paths are listed once, as one path, and an owner's
paths below are its paths as listed. Each owner's shortest path is exactly
the one reported without the flag: it is not chosen again from the listed
paths. It is one of them, and it has as many package paths as the first of
them in §8.4's order, which need not be the same path.

Every path is listed, with no cap and no truncation, and no threshold on
their number refuses the answer. On the screen and in the document each
owner's paths are in §8.4's order. Under `--tests=only` they are `G_test`'s
and are not projected (§10.2): they are the paths `--tests=include` lists,
including those through or ending at a runtime package, and an owner listed
with a count of zero keeps them.

Enumeration follows a node's imports only when the node is not a subject
node and some subject node can be reached from it without entering `F0`.
Which nodes qualify may be found once for the subject, by a walk back from
its nodes that does not enter `F0`, and shared by every owner, since all of
them use the same graph and the same `F0`. Pruning by plain reachability
does not meet this, since it counts routes through `F0`, and what lies
beyond an `F0` node belongs to whichever root crosses there (§3.4). No bound
is stated on the number of paths or on the work of listing them: both can
grow exponentially with the graph (§12). The screen is printed, and the
document written (§8.4), only once every owner's paths have been
enumerated.

On the screen, with the flag, each owner lists every path, each in the form
above, one after another, where without the flag it shows its one shortest
path:

```text
Direct-root owners
  corp.example/a
    reaches 1 package in this module
    every path:
      corp.example/a
        -> corp.example/y/p1
  corp.example/b
    reaches 2 packages in this module
    every path:
      corp.example/b
        -> corp.example/y/p1
      corp.example/b
        -> corp.example/y/p2
```

The removal condition is worded as without the flag, with one exception.
When the result is complete, it has exactly one owner, and that owner has
more than one listed path, the condition says that every listed path must be
eliminated. For a package subject it reads "this package":

```text
Removal condition
  Under the current graph, every listed path from k8s.io/client-go to this
  module must be eliminated before it becomes unreachable from the selected
  target.
```

With one listed path, the sole-owned sentence above is printed, also when
paths that print alike were merged into it. An incomplete result keeps its
qualified condition (§4.8), however many paths its owner has.

P3. §6.4, in the paragraph at line 1672, one sentence.

Current:

Paths are unchanged: one shortest path per owner.

Proposed:

The owners' paths are as without `--packages`: one shortest path per owner,
or with `--all-paths` every path (above).

P4. §8.2, the code block at lines 2067-2086.

Current:

```go
type OwnershipResult struct {
    SubjectKind string   // "module" | "package"
    Subject     string

    DistinctPackages []PackageID
    Owners           []OwnerResult

    RequiresAllOwnershipPaths bool

    Complete            bool         // no unowned path reaches the subject
    UnresolvedBoundaries []ModuleID  // local boundaries on unowned paths
}

type OwnerResult struct {
    Root                   ModuleID
    SubjectPackagesReached int
    ShortestPath           []PackageID
}
```

Proposed:

```go
type OwnershipResult struct {
    SubjectKind string   // "module" | "package"
    Subject     string

    DistinctPackages []PackageID
    Owners           []OwnerResult

    // len(Owners) >= 2. It does not select --all-paths, and --all-paths
    // does not change it. It is not by itself the removal condition,
    // which also depends on Complete (§4.8, §6.4).
    RequiresAllOwnershipPaths bool

    Complete            bool         // no unowned path reaches the subject
    UnresolvedBoundaries []ModuleID  // local boundaries on unowned paths
}

type OwnerResult struct {
    Root                   ModuleID
    SubjectPackagesReached int
    ShortestPath           []PackageID
    Paths                  [][]PackageID // only with --all-paths: every path (§6.4)
}
```

P5. §8.4, the paragraph at lines 2134-2143.

Current:

Every list is emitted, `[]` when empty, except `module.rules` (§8) and the
lists a `not_third_party` answer does not carry (below). A field with no
value is `null`, not omitted: an unversioned module's `version`, an
unreplaced module's `replace`, a standard-library package's `module`. The
exceptions are `config` and its `path`, omitted by §8, a source's `owner`,
which §8 sets only on a module source, and `test_only` (below); a
`not_third_party` answer carries only its own fields. Package lists are in
canonical package order (§8), module lists in module-path order,
`roots` and `owners` by root, module rows by module, edges by tail then head,
and `shortest_path` in path order.

Proposed:

Every list is emitted, `[]` when empty, except `module.rules` (§8), an
owner's `paths`, which is present only beside `paths_reported` (below), and
the lists a `not_third_party` answer does not carry (below). A field with no
value is `null`, not omitted: an unversioned module's `version`, an
unreplaced module's `replace`, a standard-library package's `module`. The
exceptions are `config` and its `path`, omitted by §8, a source's `owner`,
which §8 sets only on a module source, and `test_only` and `paths_reported`
(below); a `not_third_party` answer carries only its own fields. Package
lists are in canonical package order (§8), module lists in module-path
order, `roots` and `owners` by root, module rows by module, edges by tail
then head, and `shortest_path` and each path in `paths` in path order, from
the head of an entry edge to the subject. The paths in one `paths` list are
in ascending order: fewer package paths first, then, at the first position
where two paths differ, by the package paths there, compared byte by byte.

P6. §8.4, the `"owners"` answer: after its last sentence, at line 2233,
"... so `all_paths_root_owned` can be false where `ownership_complete` is
true.", the bullet continues:

  Each owner's `shortest_path` is its one shortest path (§6.4). With
  `--all-paths` the payload also carries `paths_reported`, whose only value
  is `"all"`, and every owner carries `paths`, the list of its paths (§6.4),
  each a list of package paths. Those two are additions: for otherwise
  identical invocations every other field keeps the exact value it has
  without the flag. In particular each owner's `shortest_path` is exactly
  its value without the flag, not a path chosen again from `paths`. It is
  one of the owner's `paths` and has as many entries as the first of them,
  which need not be the same path. Without the flag neither added field is
  present. `paths_reported` is on the payload and not in
  `effective_context`, because the flag selects what is reported and does
  not change the graph. It is present whatever the number of owners, so a
  subject with none has `owners: []` beside it. Under `--tests=only`,
  `paths` is not projected (§10.2). `requires_all_ownership_paths` is the
  same with or without the flag. A `not_third_party` answer carries neither
  field.

P7. §8.4, the last sentence of the paragraph at lines 2145-2159.

Current:

The join does not reach an entry edge's ends or a `shortest_path`, which are
not projected.

Proposed:

The join does not reach an entry edge's ends, a `shortest_path` or a path in
`paths`, which are not projected.

P8. §10.2, the `who` bullet, lines 2541-2543: one phrase.

Current:

the owners, one shortest path per owner, the removal condition, and whether
that condition is complete

Proposed:

the owners, one shortest path per owner or, with `--all-paths`, every path
per owner (§6.4), the removal condition, and whether that condition is
complete

P9. §11, three rows. Each first cell, the row's registry key, is unchanged.

Current, line 2659:

| test-only route passing through a runtime package | `--tests=only` `who` | ownership computed in `G_test`; no false owners; with `--packages`, the rows are exactly the subject's reported packages in `P_test_only`, each naming its `G_test` owner set, not projected, with no false owner |

Proposed:

| test-only route passing through a runtime package | `--tests=only` `who` | ownership computed in `G_test`; no false owners; with `--packages`, the rows are exactly the subject's reported packages in `P_test_only`, each naming its `G_test` owner set, not projected, with no false owner; with `--all-paths`, each owner's paths are exactly its `G_test` paths, not projected, a path through or ending at a runtime package listed whole, and an owner at count zero keeps its paths |

Current, line 2681:

| reverse sole-owned module | `who` | one owner |

Proposed:

| reverse sole-owned module | `who` | one owner; with `--all-paths`, exactly that owner's paths and no other, in §8.4's order, and on a complete result whose owner has more than one listed path, paths that print alike counted once, a removal condition saying that every listed path must be eliminated, the sole-owned sentence when it has one listed path, and the qualified condition on an incomplete result however many paths it has |

Current, line 2682:

| reverse shared module | `who` | all owners shown, all paths required; with `--packages`, exactly one row per package path in the reported distinct packages under the selected test policy and no other, rows in ascending byte order of package path, each naming exactly that path's owners, the union over its variants, in ascending byte order of root path, and a package with no owner kept as an ownerless row at its own position |

Proposed:

| reverse shared module | `who` | all owners shown, all paths required, which is the removal condition: every owner's paths must be eliminated before the subject becomes unreachable, and it does not say which paths are listed; with `--packages`, exactly one row per package path in the reported distinct packages under the selected test policy and no other, rows in ascending byte order of package path, each naming exactly that path's owners, the union over its variants, in ascending byte order of root path, and a package with no owner kept as an ownerless row at its own position; with `--all-paths`, each owner lists exactly its paths and no other, in §8.4's order, each from the head of one of its entry edges to the first subject node, through no node of `F0` and through another root's head where its walk passes one, each printed sequence once, `shortest_path` exactly as without the flag and among them, and `requires_all_ownership_paths` as without the flag |

P10. §12, after the sentence at line 2843, "Naive per-root recomputation is
`O(R · (V + E))`. On a target with 6 roots and 528 external packages this is
effectively instant.", add:

That bound is for per-root recomputation and does not cover `who
--all-paths`, whose number of paths can grow exponentially with the graph
(§6.4).
````
<!-- adr-0008-proposed-spec:end -->

## §11 obligations

The owner's adoption commit extends the three *Expected invariant* cells in
P9, before any implementation branch is cut.
- It adds no row. Each row's first cell, its key in
  `internal/docs/matrix_test.go`, is unchanged.
- No change to the gap budget is proposed. Longer cell text is not a reason
  for one.
- In "reverse shared module", the existing words "all owners shown, all paths
  required" are kept and given their meaning in the same cell. They state
  the removal condition: every owner's paths must be eliminated before the
  subject becomes unreachable. They do not say which paths the reporter
  lists. The enumeration obligation is a separate clause of the same cell,
  after the `--packages` clause.

**What registration does not prove.** The three rows are registered today
against tests that do not use the flag:
- "reverse sole-owned module": `internal/collect:TestWhoSoleOwnedModule`;
- "reverse shared module": `internal/collect:TestWhoSharedOwnerFixture`,
  `internal/report:TestWhoScreensTakeTheSpecsShapes`,
  `internal/report:TestWhoPackagesRows` and
  `internal/report:TestWhoPackagesAgreesWithTheDocuments`;
- "test-only route passing through a runtime package":
  `internal/collect:TestWhoTestOnlyRouteThroughARuntimePackageHasNoFalseOwner`
  and `internal/report:TestWhoPackagesRows`.

The registry checks that a mapping exists and that its tests exist. It does
not check that they exercise a row's new clause. So once the cells are
extended, the matrix stays green whether or not the registered tests
exercise the new clauses. The implementation must add the assertions and
update each registration's reading to say which tests exercise the
`--all-paths` clause.

**Obligations that fit none of the three rows.** These are carried as
implementation acceptance conditions only:
- paths for a package subject (the "reverse package query" row would be
  their natural home);
- `F0` decided at node identity, and the variant merge;
- pruning and the work it saves;
- the JSON presence rules, and the exact values of the existing fields;
- completion before the document is written, and before the screen is
  printed;
- unchanged resolution, ambiguity, counts and completeness, unchanged
  default output, ownerless and non-external answers, and composition with
  `--packages`.

## Implementation acceptance conditions (AC)

These are requirements for executable tests written with the
implementation. The implementation is not accepted until each is verified.
AC1 is implementation planning and acceptance guidance: the selected strategy
and the runtime checks written against it.
Nothing here implements or proves any of them, and every expected value
below is hand-derived from fixture sources or relayed, as marked, until an
implementation measures it.

Every membership case asserts exact paths and their order at the stated
identity, and counts only in addition. The smallest suitable set of
fixtures is used: one case may serve several conditions, and a new fixture
is added only where no committed one has the shape. A case that needs a
changed fixture works on an owned copy; no committed fixture is modified.

Package paths are abbreviated by dropping a leading `corp.example/` or
`example.com/`, except where written in full. `deadf0`, the diamond,
`nested`, `varf0` and `variantorder` use the names given where they are
described. Each
invocation runs `depmag` in the named directory under
`internal/collect/testdata`, from the directory the fixture's existing
tests use.

### AC1. The selected implementation strategy and its runtime checks

*Implementation planning and acceptance guidance, not normative text.* AC1
supports the requirements it serves without adding to them:
- §6.4, "Enumeration follows a node's imports only when the node is not a
  subject node and some subject node can be reached from it without
  entering `F0`";
- `R_X`'s walk (§3.4);
- S9.

**Status.** Implementation has not started. The strategy below is the
selected implementation strategy, and the runtime acceptance tests below
are written against it.

**The selected strategy.**
1. The accepted attribution and shortest-path algorithms are kept
   unchanged.
2. The new path-enumeration work runs only with `--all-paths`.
3. Reverse adjacency is built for the permitted graph, the import edges
   that `R_X`'s walk may follow.
4. The co-reachable set `B` is found by a backward walk from the subject
   nodes. The walk tracks processed nodes globally, across the whole walk,
   and does not enter `F0`.
5. Each owner's paths are enumerated forward from its heads through the
   qualifying graph. Imports are followed only from nodes of `B` that are
   not subject nodes, and a path ends at the first subject node it reaches.
6. Each owner's existing `shortest_path` is kept as it is. Printed paths are
   merged and ordered as §6.4 and §8.4 require.

**A different strategy.** If a genuine obstacle requires a different
strategy, the implementer reports the concrete obstacle, and the reason, to
the owner before using that strategy. The runtime acceptance tests below do
not transfer automatically to it. Its consistency with the normative
contract, and the tests appropriate to it, are settled explicitly before the
work proceeds.

**How the strategy is checked.** Runtime tests check the selected strategy;
source review checks that the code implements it.
- Source review against `703293457854e22804b0e9a67041de3dee479d01` checks
  that the accepted computations are unchanged: subject resolution, owner
  attribution, the default shortest path and completeness. It also
  identifies the actual differences of the implementation.
- Runtime tests check the new algorithm.
- The accepted baseline is not instrumented.

On each named graph's invocation with `--all-paths`, the runtime tests
check:
- each node's reverse adjacency is processed at most once per invocation;
- the pruning set's non-subject membership, exactly, at node identity, where
  a graph below states it;
- the nodes whose imports enumeration reads, exactly, where a graph below
  states them;
- each owner's paths, exactly, in order.

Without `--all-paths`, the same invocation builds no reverse adjacency and
enumerates no path.

The tests drive the production path that `who` calls, not an enumerator
helper alone. They observe the reverse-adjacency processing and the
enumeration's reads by a means outside the code's own report. Counts and
wall-clock limits are not substitutes for the stated sets. This record
prescribes no tracing mechanism. The implementation brief names the
complete invocations, and any further cases that the implementation's
actual code branches need.

**The subject-node convention is the implementation's.** Its pruning set may
include the subject nodes, each reaching itself by a route of length zero,
or it may handle subject endpoints separately and leave them out. Either is
admitted. The non-subject membership is fixed. A test compares the observed
set without its subject nodes, or adjoins the subject endpoints to the
observed set before comparing. Either way a subject node is still admitted
as an endpoint, and enumeration stops there.

The values marked H1 are historical, relayed measurements.

**`deadf0`: `F0`-respecting pruning and actual forward expansions.** The
structure is as *Evidence* gives its source. The main module is
`example.com/df`, under a runtime load, so each node is a package path.
`r`, `s` and `y` are external modules; `f` is first-party.
- `cmd/app` imports `r` and `f`.
- `f` imports `s`, and `s` imports `y`.
- `r` imports `y`, `r/a1` and `r/b1`.
- For each `i` from 1 to `K`, `r/aᵢ` and `r/bᵢ` import `r/jᵢ`. For `i < K`,
  `r/jᵢ` imports `r/aᵢ₊₁` and `r/bᵢ₊₁`. `r/jK` imports `f`.
- The relayed measurement used `K = 6` (H1).

*Expected,* for the module subject `y`:
- `F0` is `{cmd/app, f}`. `r`'s only head is `r`. `s`'s only head is `s`,
  since `f -> s` is an entry edge.
- The shared co-reachable set is `B = {r, s, y}`. No diamond node is in it,
  and neither is `f` or `cmd/app`: every diamond node's routes to `y` cross
  `f`, which is in `F0`.
- `B` without its subject node `y` is exactly `{r, s}`. Leaving `y` out of
  an internal pruning set must not drop `[r, y]` or `[s, y]`.
- Owner-local views derived from `B` are permitted, not required: `{r, y}`
  for `r` and `{s, y}` for `s`, or `{r}` and `{s}` without the subject node.
- The nodes whose forward imports enumeration reads: exactly `{r}` for `r`
  and `{s}` for `s`.
- Paths: `r` has exactly `[[r, y]]`, and `s` exactly `[[s, y]]`.
- Historical contrast (H1): pruning by plain reachability expanded 19 nodes
  for `r`, itself and the 18 diamond nodes.

**The amended diamond: backward reconvergence at different depths.** An
owned construction, *hand-derived and unmeasured*. It is a requirement on a
future fixture, not an implemented or measured test.
- The main module is `example.com/dia`, whose `cmd/app` imports
  `corp.example/a`.
- In the external module `corp.example/a`:
  - `a` imports `a/b`, `a/c` and `a/d`;
  - `a/b` and `a/c` import `a/d`;
  - `a/d` imports `corp.example/y`, the one package of the subject module.
- Invocation: `who --all-paths --module ./cmd/app corp.example/y`. The name
  is also a package path, so the kind is given.
- `F0` is `{cmd/app}`. The one owner is `corp.example/a`, with head `a`.
  `a`, `a/b`, `a/c` and `a/d` all reach `y` within the permitted graph.
- The shared set is `{a, a/b, a/c, a/d, y}`. Its non-subject members are
  exactly `{a, a/b, a/c, a/d}`, under either subject-node convention.
- Walking back from the subject node `y`:
  - the walk reaches `a/d` at depth 1;
  - it reaches `a` at depth 2 through the direct edge `a -> a/d`, and at
    depth 3 through `a/b` and through `a/c`;
  - so `a` is reached by three backward routes, at two depths.
- `a`'s reverse adjacency is processed at most once. A walk without global
  processed-node tracking would process it three times, once per backward
  route. A walk that removes duplicates only within one depth would process
  it twice, once at each depth.
- The nodes whose forward imports enumeration reads: exactly
  `{a, a/b, a/c, a/d}`. Enumeration expands `a/d` once under each of the
  prefixes `[a]`, `[a, a/b]` and `[a, a/c]`, as the selected strategy does.
- Paths: `[[a, a/d, y], [a, a/b, a/d, y], [a, a/c, a/d, y]]`, in that order:
  first the path with three package paths, then the two with four, `a/b`
  before `a/c` at the second position.
- `shortest_path`: `[a, a/d, y]`, the only path with three package paths.

**`onlysurvive`: unprojected paths for zero-count owners under
`--tests=only`.** The invocation, the fixture's structure and the exact
expectations are AC3's, and AC3's expected values are the ones the runtime
checks use.

**`variantorder`: variant identity, merging and order, in text and JSON.**
The structure, the two invocations and the exact expectations are AC5's.
One further fact is *hand-derived* from that structure for the
reverse-adjacency check:
- The subject has two nodes, `z/a` and `z/b`.
- Their importers outside `F0` are `m [a/t.test]` and `zz.example/k`. The
  base `m`, `a/t` and `a/t [a/t.test]` are in `F0`.
- `m [a/t.test]` is imported by `w [a/t.test]`. `zz.example/k` is imported
  by `w` and by `w [a/t.test]`.
- So the backward walks from the two subject nodes meet at `w [a/t.test]`.
  A walk that tracked processed nodes separately for each subject node
  would process `w [a/t.test]`'s reverse adjacency twice.

**`partialdepfixed` is not one of AC1's work-check graphs.** Each work
failure identified for these checks is covered by a named graph:
- a backward walk without global processed-node tracking, by the diamond
  and by `variantorder`;
- a backward walk that removes duplicates only within one depth, by the
  diamond;
- a backward walk that tracks processed nodes separately for each subject
  node, by `variantorder`;
- an unpruned forward route search, by `deadf0`, where such a search reads
  `r/jK`'s imports once per route reaching it, 2^K times (hand-derived).

So `partialdepfixed` adds no necessary discriminator for these checks.
Its other roles are unchanged:
- AC2.4, the several-path sentence;
- AC4, the count case;
- AC6, stopping at the first subject node, and the boolean;
- AC7, the default output's byte pin.

### AC2. The five cases

1. **A path through another root's head.** `edgeremoval`:
   `who --all-paths --module ./cmd/app corp.example/c`. The name is also a
   package path, so the kind is given. *Hand-derived* from its sources
   (`b.go` imports `corp.example/a`, and `a.go` imports `corp.example/c`):
   - `corp.example/a`: `[[a, c]]`;
   - `corp.example/b`: `[[b, a, c]]`, through `a`'s head.
2. **`--tests=only` at the JSON layer.** `onlyrows/app`:
   `who --json --all-paths --tests=only --module ./lib corp.example/m`.
   *Hand-derived:*
   - `paths_reported` is `"all"`;
   - `corp.example/a`: `[[a, m/p3]]`;
   - `corp.example/c`: `[[c, m/p1], [c, m/p3]]`;
   - `corp.example/r`: `subject_packages_reached` 0, and `[[r, m]]`, which
     ends at the runtime package `m`;
   - every owner's `paths` equal those of the same command under
     `--tests=include`.

   AC3 adds the case where the projection is empty.
3. **A `local` node inside an owner's walk.** `localdownstream/app`:
   `who --all-paths --module ./cmd/app corp.example/e`. `corp.example/x` has
   exactly `[[corp.example/x, example.com/ld/tools, corp.example/e]]`. The
   existing `TestWhoLocalModuleDownstreamOfARootIsNotABoundary` already pins
   this as the shortest path.
4. **The removal sentence, with its one-path counterpart.** Each case
   asserts the whole removal condition.
   - *Complete, one owner, several listed paths: the several-path
     sentence.*
     - `vendorplain`: `who --all-paths --module ./cmd/v corp.example/auth`,
       *hand-derived* `[[auth], [auth/jwt]]`, since `cmd/v` imports both and
       neither imports the other.
     - `partialdepfixed`: `who --all-paths --module . example.com/ext2`,
       *hand-derived* `[[ext/p, ext/q, ext2/r], [ext/p, ext/q, ext2/s]]`.
   - *The one-path counterpart: the sole-owned sentence, not the
     several-path one.*
     - `localdownstream`, case 3 above: one route.
     - `testmodes`: `who --all-paths --tests=include --module ./...
       corp.example/x`. `corp.example/x` has two heads, `x`, which
       `cmd/tool` imports, and `x [app.test]`, which `app_test [app.test]`
       imports, rebuilt because `x` imports `example.com/tm/app`. Both are
       subject nodes, so the two routes print alike and the owner has
       exactly one listed path, `[[x]]` (*hand-derived*). An implementation
       that counts routes instead of listed paths prints the several-path
       sentence here and fails.
   - *Incomplete, one owner, several listed paths: the qualified condition.*
     An owned copy of `whoincomplete` in which `app/cmd/app/main.go` imports
     only `corp.example/b` and `example.com/wi/tools`, run from the copy's
     `app` directory: `who --all-paths --module ./cmd/app corp.example/y`.
     *Hand-derived:* the one owner `b` has `[[b, y/p1], [b, y/p2]]`, the
     route through `tools` makes the result incomplete, and the condition is
     the qualified one, "Eliminating the listed root paths is necessary but
     may not be sufficient.", not the several-path sentence.
5. **`F0` re-entry in a test-aware mode.** AC5's `variantorder` graph under
   `--tests=include`. Routes from `x`'s heads re-enter `F0` at the node `m`,
   or at `a/t [a/t.test]`, and continue to `z/b`. `x`'s listed paths exclude
   them: `[x, w, example.com/vo/m, example.com/vo/a/t, z/b]` is not listed.
   In `reentry ./cmd/direct` and in `pgotestre`, the root whose route
   re-enters `F0` owns no subject package, so those fixtures separate owners
   rather than paths (source inspection).

### AC3. A zero-count owner keeps its paths under `--tests=only`

`onlysurvive`:

```sh
depmag who --json --all-paths --tests=only --package ./app corp.example/m
```

Grounding: §10.2 keeps an owner that reaches only runtime packages "listed
with a count of zero" (E5), and ownership, its paths included, is not
projected (D4).

*Hand-derived* from the sources:
- `app/app.go` imports `corp.example/m` and `corp.example/r`.
- `app/app_test.go`, package `app_test`, imports `corp.example/m/m2`.
- `corp.example/r` imports `corp.example/m`; `m` and `m/m2` import nothing.
- So `m`'s heads are `m` and `m/m2`, and `r`'s head is `r`. The subject's one
  node is `m`, which is in `P_runtime`, so the projection empties
  `distinct_packages`.

**Required:**
- `distinct_packages` is `[]`;
- both owners, `corp.example/m` and `corp.example/r`, remain present, each
  with `subject_packages_reached` 0;
- `corp.example/m`: `paths` is exactly `[["corp.example/m"]]`. Its head
  `m/m2` reaches no subject node.
- `corp.example/r`: `paths` is exactly
  `[["corp.example/r", "corp.example/m"]]`;
- each `paths` is non-empty, each unchanged `shortest_path` belongs to it,
  and its length equals the minimum path length;
- `paths_reported` is `"all"`;
- every other field equals the flag-off document,
  `cmd/depmag/testdata/whobaseline/12.json.stdout`, which records
  `distinct_packages: []`, `m` at 0 with `["corp.example/m"]` and `r` at 0
  with `["corp.example/r", "corp.example/m"]`. For that comparison the run
  adds the file's `--goos=linux --goarch=amd64 --cgo=0` controls, and the
  toolchain version is substituted as the baseline README describes.
  - *Annotated at ADR-0010's adoption.* It will be reconciled as AC7's is:
    the file will stay as captured, and before it is decoded the producer
    will be inserted into it as ADR-0010 describes, with the test binary's
    own producer. `producer` will not be removed from the program's document.

An implementation that truncates paths to test-only packages emits `[]` for
both owners and fails. The baseline file is the historical flag-off capture.
The `paths` values are hand-derived expectations, not measurements.

### AC4. Unchanged values, the cross-checks, and the screen

- **Exact values.** On every AC case with owners, the flag-on document with
  `paths_reported` and every `paths` removed equals the flag-off document,
  as a JSON value.
- **Cross-checks.** For every owner of every case: `paths` is non-empty,
  `shortest_path` is a member of `paths`, and its length equals that of
  `paths[0]`, comparing printed sequences after S5's merge.
  `shortest_path == paths[0]` is not asserted.
- **The old field is not replaced.** On `variantorder` (AC5),
  `shortest_path` for `x` stays `[x, w, zz.example/k, z/b]` while
  `paths[0]` is `[x, w, example.com/vo/m, z/a]`. An implementation that
  takes `shortest_path` from the enumerator fails here.
- **Counts.** `partialdepfixed`: `who --json --all-paths --module .
  example.com/ext` has `subject_packages_reached` 2 while `paths` is exactly
  `[[ext/p]]` (S4), since `ext/q` is also a subject package. A count derived
  from where paths end gives 1 and fails.
- **Resolution and ambiguity.** `edgeremoval`:
  `who --all-paths ./cmd/app corp.example/c`, with no kind given, and its
  `--json` form exit 2 with nothing on standard output and the same standard
  error as without `--all-paths`. So does an unreachable subject, for
  example `corp.example/nosuch`.
- **The screen.** On every case with owners, the flag-on screen equals the
  flag-off screen except for each owner's path block and, where AC2.4's
  condition holds, the removal sentence.
- **The layout example.** `whoincomplete/app`:
  `who --all-paths --module ./cmd/app corp.example/y` prints P2's
  `Direct-root owners` example byte for byte.

### AC5. Order, variant identity and the merge: `variantorder`

A new fixture, or an owned construction, *hand-derived and unmeasured*. The
structure follows the shape of `varf0` (H4), which this record restates from
the withdrawn draft.
- **Main module `example.com/vo`:**
  - `a/cmd`, package `main`, imports `corp.example/x` and
    `example.com/vo/m`;
  - `m` imports `example.com/vo/a/t` and `corp.example/z/a`;
  - `a/t` imports `corp.example/z/b`. It has an internal test file, and an
    external test, package `t_test`, that imports `corp.example/x`.
- **Vendored modules:**
  - `corp.example/x` imports `corp.example/w`;
  - `corp.example/w` imports `example.com/vo/m` and `zz.example/k`;
  - `zz.example/k` imports `corp.example/z/b`;
  - `corp.example/z/a` and `corp.example/z/b` import nothing.
- **Invocations,** both required, both with target `./a/...`, mode
  `--tests=include` and the module subject `corp.example/z`, named with
  `--module`:
  - the document: `who --json --all-paths --tests=include --module ./a/...
    corp.example/z`;
  - the screen: `who --all-paths --tests=include --module ./a/...
    corp.example/z`.

  The target is the one pattern `./a/...`, which matches `a/cmd` and `a/t`
  but not `m`.
- **Derivation.**
  - `a/t`'s test rebuilds what depends on `a/t`: `x [a/t.test]`,
    `w [a/t.test]` and `m [a/t.test]`.
  - `F0` is `{a/cmd, m, a/t, a/t [a/t.test], a/t_test [a/t.test]}`. The base
    `m` is in it because `a/cmd` imports it. `m [a/t.test]` is not: only
    `w [a/t.test]` imports it, and it is not matched.
  - The roots are `x`, with heads `x` and `x [a/t.test]`, and `z`, with
    heads `z/a` and `z/b`.
  - The result is complete, with two owners.
- **Expected,** with `m` and `k` written in full:
  - `x`: `paths` exactly
    `[[x, w, example.com/vo/m, z/a], [x, w, zz.example/k, z/b]]`, in that
    order. At the third position `example.com/vo/m` sorts before
    `zz.example/k`.
  - The second path is reached both from `x` and from `x [a/t.test]`,
    through `w [a/t.test]`. The two routes print alike and are listed once.
  - The first path passes through `m [a/t.test]`, whose base node `m` is in
    `F0`. A check that decides `F0` by package path drops it.
  - `x`'s `shortest_path` is `[x, w, zz.example/k, z/b]`, the breadth-first
    choice, which reaches `z/b` first. It is a member of `paths` and as long
    as `paths[0]`, and not equal to it.
  - `z`: `paths` exactly `[[z/a], [z/b]]`; `shortest_path` `[z/a]`.
  - On the screen, `x`'s owner entry lists exactly two paths, each once and
    in the document's order: first `x`, `w`, `example.com/vo/m`, `z/a`,
    then `x`, `w`, `zz.example/k`, `z/b`.
- **What it separates:**
  - *ordering by node IDs instead of printed paths*, which puts the `k`
    path first, since `x` sorts before `x [a/t.test]`. A renderer that
    lists routes in node-ID order fails on the screen even if the document
    is right;
  - *taking `shortest_path` from the enumerator* (AC4);
  - *deciding `F0` by package path*, which drops the `m` path;
  - *not merging*, which lists the `k` path twice;
  - *enumerating across `F0`*, or using the runtime `F0` under a test-aware
    load, which adds `[x, w, example.com/vo/m, example.com/vo/a/t, z/b]`
    (AC2.5).

`testmodes`' `corp.example/x` (AC2.4) is the committed case of two heads
that print alike. `varf0` (H4) is historical evidence of the variant shape,
recorded in the withdrawn draft, and need not be rebuilt if `variantorder`
is.

### AC6. The other discriminations

Exact paths, not path counts, for each of these:
- **One owner with several routes, and several owners.**
  `whoincomplete/app`: `who --all-paths --module ./cmd/app corp.example/y`.
  *Hand-derived:* `a` has `[[a, y/p1]]`, and `b` has `[[b, y/p1], [b, y/p2]]`.
  `edgeremoval` (AC2.1) is a second several-owner case.
- **Another head of the same owner, `nested`** (H4), as a new fixture or an
  owned construction. `cmd/app` imports `r` and `r/a`, `r` imports `r/a`, and
  `r/a` imports `y`. Heads `{r, r/a}`; paths `[[r/a, y], [r, r/a, y]]`, in
  that order: fewer package paths first, although `r` sorts before `r/a`.
  `shortest_path` is `[r/a, y]`.
- **Stopping at the first subject node.** `partialdepfixed`:
  `who --all-paths --module . example.com/ext`: exactly `[[ext/p]]` (S4).
- **The boolean unchanged.** `requires_all_ownership_paths` is true for
  `whoincomplete`'s `corp.example/y` and false for `partialdepfixed`'s
  `example.com/ext2`, with and without the flag, in both formats.
- **A package subject.** `whoincomplete/app`:
  `who --all-paths --package ./cmd/app corp.example/y/p1`. *Hand-derived:*
  `a` has `[[a, y/p1]]` and `b` has `[[b, y/p1]]`. The same command without
  `--package` resolves to the same subject and gives the same paths.
- **`--packages --all-paths`.** `onlyrows/app`, target `./lib`,
  `--tests=include`, `--module corp.example/m`:
  - with `--packages --all-paths`, the per-package section equals that of
    `--packages` alone;
  - the owners block equals that of `--all-paths` alone;
  - `--json --packages --all-paths` equals `--json --all-paths`, byte for
    byte.
- **Ownerless.** `ownerless/app`:
  `who --all-paths --module ./cmd/app corp.example/e`.
  - The screen is byte-identical with and without the flag.
  - The document has `owners: []` and `paths_reported: "all"`, and is
    otherwise equal to the default document.
- **Not external.** `localboundary/app`:
  `who --all-paths ./cmd/app example.com/lb/tools`. Both formats are
  byte-identical with and without the flag.
- **Completion before output.** An enumeration failure injected after at
  least one owner's paths are computed makes the run exit 2 with nothing on
  standard output. This is required for `--json` (D9) and for the screen
  (S11). The injection mechanism is the implementation's choice.

### AC7. Default output for a sole owner with several paths

- `TestWhoDefaultOutputMatchesTheBaseline` passes with its expected files
  untouched, and a default document carries neither new field.
  - *Annotated at ADR-0010's adoption.* The files will stay untouched, and
    the comparison will insert the producer as ADR-0010 describes.
- **The baseline's sole-owner cases.** The baseline
  (`cmd/depmag/testdata/whobaseline/cases.json`) pins the default
  sole-owned sentence on three complete cases, 01, 07 and 11. In each, the
  sole owner has one printed path, from the sources:
  - case 01, `onlyrows/app`,
    `who --tests=exclude --module ./lib corp.example/m`: under `exclude`
    only `lib` imports `corp.example/r`, and `r` imports only
    `corp.example/m`, so `r` has the one path `[r, m]`. Its sentence is
    `01.text.stdout:28`: "Eliminating corp.example/r's current path to this
    module makes it unreachable".
  - case 07, `sharedmodule`, `--module corp.example/a`: the head `a` is
    itself the subject node.
  - case 11, `testmodes`, `--tests=only --module corp.example/tdep`: the
    head `tdep` is itself the subject node.
- **Existing coverage of the two several-path sole owners:**
  - *A shape check.* The test `TestEveryWhoScreenStatesItsRemovalCondition`
    (`internal/report/who_test.go:379`) renders every `who` subject of the
    render matrix, which includes `{"vendorplain", []string{"./cmd/v"}}`
    (`internal/report/render_test.go:58`). On each screen it requires
    exactly one condition sentence ("want exactly one", `who_test.go:393`).
    On a complete result with one owner that sentence must be `condSole`
    (`who_test.go:398`, `want := condSole`), which is "makes it unreachable
    from the selected target." (`who_test.go:33`). So it checks the
    sole-owned sentence's shape on `vendorplain --module corp.example/auth`.
  - *A command check.* The test `TestEveryPrintedCommandRunsAsPromised`
    (`cmd/depmag/printed_test.go:175`) runs, among its targets,
    `{"partialdepfixed", "."}` (`cmd/depmag/printed_test.go:80`). Through
    `driveReport` it renders each subject's `who` answer with `report.Who`
    (`cmd/depmag/printed_test.go:453`), `example.com/ext2` included, to
    check the commands those screens print.
- **The obligation: a full-byte expectation.** The default screen and
  document of both sole owners are pinned byte for byte, each in text and
  JSON with the baseline's `--goos=linux --goarch=amd64 --cgo=0` controls:
  - `vendorplain`: `who --module ./cmd/v corp.example/auth`;
  - `partialdepfixed`: `who --module . example.com/ext2`.

  The expected output is what a build without `--all-paths` prints, captured
  by the baseline README's procedure, never by the implementation under
  test. The comparison is the baseline's: exit status, standard output and
  standard error, byte for byte, with the toolchain version substituted as
  the README describes. By source inspection, `removalCondition`'s last
  branch prints "Eliminating corp.example/auth's current path to this module
  makes it unreachable" for the first, and the same with `example.com/ext`
  for the second. This obligation stands on its own, whatever other tests
  render these screens. The baseline's case count changes with the
  addition, and so does the count its test checks, now "16 cases, text and
  JSON each" (`cmd/depmag/whobaseline_test.go:53`).

  *Annotated at ADR-0010's adoption.* The comparison will also insert the
  producer as ADR-0010 describes, after the toolchain substitution.

### AC8. §11

The registrations of the three rows in P9 are updated with tests that
exercise the new clauses, and each reading says which tests do. The owner
accepts the registrations with the implementation.

### Implementation notes (not owner-only)

These change with the implementation and are listed so they are not missed:
- `cmd/depmag/main.go`'s refusal and its comment.
- The flag's usage string at `cmd/depmag/main.go:110`, "every path per owner
  instead of one shortest", which repeats the §6.1 line that P1 changes.
- The refusal cases in `cmd/depmag/main_test.go` ("--packages --all-paths"
  and "--all-paths"), and the flag's appearances in
  `TestNoCitationInCLIOutput` and in `cmd/depmag/printed_test.go`.
- `README.md`, "`--all-paths` is refused by name, not available in this
  build."
- **A follow-up outside this proposal's scope.** The comment on
  `RequiresAllOwnershipPaths` in `internal/model/model.go` makes route
  claims this record does not support: "every owner's path is
  independently a route to it" and "With exactly one owner the single path
  is the whole condition". *Hand-derived* counterexamples:
  - in `edgeremoval` (AC2.1), `b`'s only path passes through `a`'s head;
  - in `vendorplain` (AC2.4), the sole owner has two paths.

  The code is not edited here.

## Owner-only follow-ups to Accepted ADR-0007 (F)

The proposal did not edit ADR-0007. F1-F5 are applied to it in the adoption
change, and F5's annotation also completes F9. F6-F8 and F10 wait for the
implementation.

**Current authority to amend at adoption:**
- **F1. C5's refusal.** "`--all-paths` is outside this feature and stays
  refused, including together with `--packages`." S2 replaces it: the two
  flags compose.
- **F2. C5's path wording.** "Each owner keeps its one shortest path (E3)."
  It holds without `--all-paths` only. "No per-package path is added" stays
  true.
- **F3. C6's preservation boundary.** "Without `--packages`, every screen
  and document is byte-identical to `3c0f22a`'s." That build refused
  `--all-paths`, so `who --all-paths` without `--packages` now differs from
  it. The boundary becomes "without `--packages` and without `--all-paths`".
  Condition D's baseline, whose invocations carry neither flag, is
  unaffected.
- **F4. C1's comparison.** "`who --json --packages` writes the same canonical
  document as `who --json`, byte for byte." It stays true when both carry the
  same other arguments, `--all-paths` among them. The owner may clarify it.
- **F5. The owner-acceptance note.** "its words are the block's, unchanged."
  After P3 one sentence of that §6.4 paragraph differs, so the note needs an
  annotation at adoption.

**Historical or planning text, to annotate when the implementation ships:**
- **F6.** *Context*, *What the build does today*, which says that
  `main.go` refuses `--packages` and `--all-paths` after collection, citing
  lines of that build.
- **F7.** *Implementation scope*, step 1: "keep refusing `--all-paths`,
  including with `--packages`."
- **F8.** *Acceptance plan*, *Refusals kept*: "`--packages --all-paths` exits
  2 and names `--all-paths`."
- **F9.** The applied block's "Paths are unchanged: one shortest path per
  owner.", kept as the text applied then. *Completed at adoption* by F5's
  annotation.
- **F10.** *D3*, "A zero-count owner stays in the owners block, with its
  count and its shortest path". With `--all-paths` the screen lists that
  owner's every path instead, and the document keeps `shortest_path` beside
  `paths` (AC3).

## Evidence

### H. Owner-relayed historical measurements

Made at `368365d`, whose product code is main's. That carries to this
candidate's unchanged product code without re-running. They were not
measured by this session.
- **H1. `deadf0`.** The owner relayed, per owner, `r`'s co-reachable set
  `{r, y}` and `s`'s `{s, y}`, the expanded nodes `{r}` and `{s}`, and the
  paths `[[r, y]]` and `[[s, y]]`, at `K = 6`. Pruning by plain reachability
  expanded 19 nodes for `r`. The shared set `{r, s, y}` in AC1 is not a
  measurement: it follows from the same structure, and the owner's repair
  brief states it.
- **H2. Diamond chains.** The number of paths grows exponentially with the
  chain.
- **H3. Dead ends.** An unpruned traversal does exponentially growing wasted
  work on a graph with one output path.
- **H4. Counterexamples.** The owner relayed that the local-exit,
  nested-head, cross-root and variant/`F0` counterexamples exist. Their exact
  values below are those the withdrawn draft recorded, and this session
  re-derived each by hand from the stated structure. They are not relayed
  values.
  - *nested-head* (`nested`): structure and values under AC6.
  - *variant/`F0`* (`varf0`), under `--tests=include ./t/...`, module
    `corp.example/z`. `t/app` has an internal test, and an external test
    that imports `x`. `t/m` imports `lib/q`; `lib/q` imports `z` and
    `t/app`; `x` imports `lib/q`. The base node `lib/q` is in `F0`. `x`'s
    path prints `[x, lib/q, z]` and passes through the node
    `lib/q [t/app.test]`, which is not in `F0`. `z` has `[[z]]`. AC5's
    `variantorder` has the same shape.
  - *local-exit*: `mixedreading` with an import from `a` to the first-party
    `f` added. `a` has exactly `[a, p]`, since `f` is in `F0` and stops the
    route to `tools`, and `all_paths_root_owned` is false.
  - *cross-root*: `cmd/app` imports `r` and `s`, both import `s/t`, and
    `s/t` imports `y`. `r` has `[r, s/t, y]` and `s` has `[s, s/t, y]`.
- **H5. Cycles.** Collect refused a runtime import cycle and a test-build
  import cycle. This is supporting evidence for X1, not a universal proof.

**Where the structures come from.** The graph structures of `deadf0`,
`nested`, `varf0` and the local-exit and cross-root cases are restated in
this record's words from the withdrawn draft at `8c5d5de`, which described
the scratch graphs the measurements used. That draft is not authority, and no
argument or table of it is carried. `variantorder` (AC5) is this record's
own construction, hand-derived and unmeasured.

The expectations marked *hand-derived* are this record's inferences from
fixture sources. None of the new `paths` values is a measurement.

**Their limits:**
- no general proof that work is proportional to output;
- no general proof that test-aware graphs are acyclic;
- no authorized path counts on real corpus targets;
- no measured behaviour on out-of-memory or interruption.

### N. This session

- Source inspection at `7032934` of the specification sections, ADR-0005,
  ADR-0007, and the code cited above.
- The fixtures' import shapes, read from their sources, for the
  hand-derived expectations.
- `git diff --stat 7032934 368365d` lists only this record and the index
  row, so `368365d`'s product code is main's.
- A search for the `who` payload's JSON keys outside
  `internal/report/document.go` found no non-test reader.
- The `who` baseline's committed cases, read from
  `cmd/depmag/testdata/whobaseline/cases.json` and its expected files, with
  the fixture sources of its sole-owner cases (AC7).
- `internal/collect/collect.go`'s edge construction, and §9's failed-load
  rule, for X1.
- No `depmag` or `go run` was invoked by hand, on the corpus or on a
  fixture. The only execution is `make check` on the committed candidate,
  reported with it.

## Alternatives considered

- **Continuing past subject nodes**, listing every route to every subject
  node. Not selected (S4). It lists routes whose prefix is already listed.
- **A size threshold that refuses with no result.** Not selected (S7). No
  number is justified by the evidence.
- **A truncated successful answer with a notice.** Excluded (D5).
- **Paths printed at variant identity.** Not selected (S5).
- **The marker in `effective_context`.** Not selected (S10): the flag does
  not change the graph.
- **`schema_version` 2.** Not selected (S10). No reader in the repository
  reads `who` documents.
- **`paths` on every document.** Not selected: default documents would
  change (S12).
- **Writing as enumeration proceeds.** Excluded for documents (D9) and not
  selected for the screen (S11).
- **Pruning by plain reachability.** Not sufficient (S9).
- **Refusing package subjects, or making `--all-paths` imply a kind.** Not
  selected (S1, S2).

## Consequences

### Positive

- §6.1's declared flag gets a contract, and an owner's routes become visible
  for removal planning.
- The default screen and document do not change.
  - *Annotated at ADR-0010's adoption.* Except for the producer identification
    ADR-0010 adds to every result (S12).

### Negative / tradeoffs

- Output and work can be exponential in the graph, and no bound is given. A
  large enumeration may exhaust memory, with behaviour not measured.
- Without the flag, a sole owner with several paths still reads "current
  path". A narrow ruling of the owner preserved the default example (S8).
  The general adequacy of that wording for a sole owner with several paths
  remains open.
- A consumer of `--all-paths` documents must read `paths_reported`.

### Compatibility / migration

- Default output is unchanged (S12). The refusal and its tests change with
  the implementation.
  - *Annotated at ADR-0010's adoption.* Except for the producer identification
    ADR-0010 adds to every result (S12).

## Sequencing

1. The owner accepts or rejects this proposal candidate while the record is
   `Proposed`.
2. The owner adopts P1-P10 and F1-F5, with this record's `Accepted` status,
   as one change on `main`. The §11 cells are extended in that change, before
   implementation branches.
3. Implementation starts on a fresh candidate from that `main`.

Applying a specification change to `main` first would leave this candidate
unable to fast-forward. It should be accepted first, or superseded, not
rebased.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.

## Exception — the non-external answer for a `local` subject or reading

Added by the commit that applies the owner's decisions of 2026-12-19 on
DEFECTS.md D19, option A. S12 is excepted, and with it its restatements
under *Consequences* and *Compatibility / migration*, for the corrected
`local` wording and nothing else: where `who` answers a subject that is `local`, or one of whose two readings
is `local`, the heading reads "Reachable, and not external"; the sentence
reads "This subject is not external, so that question is not about it.";
and the sentence after it reads "`who` reports direct-root owners only for
subjects in the target's external surface." in place of the one that said
direct-root ownership is defined only for third-party code. On the
ambiguous-name screen whose reading that is not external is `local`, the
first sentence ends "only one reading is external." and the explanation says
that the reading's ownership is not established. That reading's class and
the suggested command are as they were. Every
other default screen and document is as S12 states.

AC7 says `TestWhoDefaultOutputMatchesTheBaseline` passes with its expected
files untouched. That no longer holds of `14.text.stdout`, the text answer
for a `local` subject, whose changed lines were edited on these decisions.
It holds of the other 35 expected files, among them those of the sole-owner
cases AC7 concerns.

## Exception — a target ending in "." where a sentence ends with it

Added by the commit that applies the owner's decision of 2026-12-22 on
DEFECTS.md D71. S12 is excepted, and with it its restatements under
*Consequences* and *Compatibility / migration*, for this quoting and nothing
else, beside the exception above: where a sentence ends with the displayed
target and then the sentence's full stop, and the displayed target itself
ends in ".", the whole displayed target is written in double quotes, as in
`unreachable from "./...".` With several patterns the displayed target is the
sorted, deduplicated string as rendered, and it is quoted as one. In `who`'s
default output these are the shared subject's removal condition, the
subject-not-found error in its three forms, and the direct-root sentence for
a module and for a package subject. A target not ending in "." is written as
it was. Where the sentence continues after the target, with a comma or a
colon, the target is written as it was, whatever it ends in. The suggested
commands are as they were. The same decision quotes the target in `impact`'s
five not-a-direct-root diagnostics, which DEFECTS.md D71 lists. Every
other default screen and document is as S12 states, with the exception above.

AC7 says `TestWhoDefaultOutputMatchesTheBaseline` passes with its expected
files untouched. That no longer holds of `10.text.stdout`, whose lines 47
and 50 were edited on this decision, or of `11.text.stdout`, whose line 40
was; nor, as the exception above says, of `14.text.stdout`. So the statement
above that it holds of the other 35 expected files no longer holds of these
two; it holds of the other 33. Case 11 is one of the sole-owner cases AC7
concerns: its edited line is the direct-root sentence, and the sole-owned
sentence AC7 pins there is as captured.

## Amended by ADR-0015

D9 says that "an exit of 2 is an analysis error". It is also the exit of a
run whose standard output could not be written in full: ADR-0015 amends
§6.1's exit codes, which D9 left as they were. D9 also says that E7's
requirement, that a run that exits 2 writes no document, applies to every
exit of 2. Where the run exits 2 because standard output did not take the
document in full, standard output can hold a beginning of it, which is not
a document (§8.4). The rest of D9 is unchanged: enumeration still completes
before any byte is written.

## Amended by ADR-0016

**D1.** A route that no direct root controls leaves `F0` through a `local`
module or through a standard-library package, or starts at a matched package
outside `F0` and never enters it. `who` names its origin (§4.8). It is still
listed under no owner.

**S10 and S12**, with their restatements, are excepted for everything that
ADR-0007's exception for ADR-0016 changes, with `--packages` as without it, and
no further: the added fields, the screens where some origin is not a `local`
module, `who`'s two sentences on a subject without an owner, and the row of
`--packages`. The origins are the same with and without `--all-paths`.

**S3** says that a subject with no owner "keeps its screen". That is said of the
flag, and holds: the screen is the same with `--all-paths` as without it. The
screen itself changes as S12's exception says.

The passages of §6.4, §8.2, §8.4 and §10.2 quoted in this record are quoted as
they stood before ADR-0016.

**AC7** says `TestWhoDefaultOutputMatchesTheBaseline` passes with its expected
files untouched. Once ADR-0016 is implemented, that does not hold of
`09.text.stdout`, whose lines 18, 27 and 28 are edited on the owner's decision,
or of `15.text.stdout`, whose lines 28, 37 and 38 are. So the statement above
that it holds of the other 33 expected files does not then hold of these two; it
holds of the other 31.

## Amended by ADR-0017

Once ADR-0017 is implemented, a complete result with one owner says that every
path from that owner must be eliminated: S8, S12, AC7, *Consequences* and the
later sections' statements on untouched files are superseded where ADR-0017
lists them, and 27 of the 36 expected files are as captured.

## Amended by ADR-0018

Once ADR-0018 is implemented, every document carries `tool_tags` and `gofips140`
and every screen a line for each, and nothing else changes: the comparisons
insert them, and no recorded file is edited. S10, S12, AC3 and AC7 are
excepted for this alone, and with them the restatements of S10 and S12: "Default
documents keep their bytes (S12)", "The default screen and document do not
change", "Default output is unchanged (S12)" and, in the exceptions for D19 and
D71, "Every other default screen and document is as S12 states".
