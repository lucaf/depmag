# ADR-0008 — `who --all-paths`: every path per owner

**Status:** Proposed
**Date:** 2026-11-01

An earlier draft of this record, at
`8c5d5de2443e7c56eca69fa16bcfa44e925a7216` on
`candidate/who-all-paths-proposal`, is withdrawn and replaced by this
proposal.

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
  proposal. None is claimed to be compelled by E.
- **X — author's clarification.** One point the owner has not ruled on,
  stated so that the owner can.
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
- **`C_X`.** The nodes of `W_X` from which some subject node can be reached
  without entering `F0`. The subject nodes of `W_X` are in it.

## Existing requirements (E)

- **E1. Paths are per owner, one shortest by default.**
  - §6.1, 1405: "`--all-paths     every path per owner instead of one
    shortest`".
  - §6.4, 1662: "Default: one shortest explanatory path per owner."
  - §6.4, 1670: "Exhaustive enumeration is available behind `--all-paths`
    and is never the default."
- **E2. `R_X`'s walk.**
  - §3.4, 447-448: "R_X = external packages reached from X's entry edges by
    a walk that does not expand any package in F0, before removal".
  - §3.4, 465-468: "`R_X`'s walk begins at the heads of `X`'s entry edges. A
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
  §10.3, 2604-2606: "These are distinct nodes during analysis and are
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
- `collect.aggregateWho` prints each shortest path by package path.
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
`varf0`). A check written on printed package paths would reject that path
wrongly.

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
  nodes are not subject nodes. It is therefore one of `X`'s paths, and none
  is shorter.
- It need not come first in S6's order. The breadth-first walk breaks ties
  by the order it discovers node IDs, and S6 orders printed package paths.

**D7. Paths of different owners never coincide.** A path's first node is a
head of its owner, in its owner's module (§2.6). Printed paths of two owners
differ at their first entry, so S5's merge never joins two owners' paths.

**D8. `RequiresAllOwnershipPaths` does not change with the flag.**
- It is computed as `len(Owners) >= 2` (quoted above), and the flag changes
  no owner (S1, S3). It does not select `--all-paths`.
- The reporter reads it only on a complete result. An incomplete result's
  condition is qualified whatever its value.
- It is false for a sole owner with several paths, although no single path's
  elimination then removes the subject. *Hand-derived:* `vendorplain`
  `--module corp.example/auth` has paths `[auth]` and `[auth/jwt]`, since
  `cmd/v` imports both and neither imports the other.
- So "no single path elimination removes the subject", §11.4's wording for
  its two-owner fixture, is true when the boolean is set and can be true when
  it is not. P4 clarifies §8.2's comment and leaves the computation alone.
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
  - For a complete result whose sole owner has several paths, the removal
    condition says that every listed path must be eliminated. With one path
    the existing sole-owned sentence is printed.
  - The default sole-owned example, "Eliminating client-go's current path to
    this module makes it unreachable", is kept unchanged. That is a narrow
    ruling about the unchanged default. It does not establish that
    eliminating any one route always makes a sole-owned subject unreachable.
- **S9. Pruning within the walk.** Enumeration expands only nodes of `C_X`.
  Plain graph reachability is not enough: it may cross `F0` and leave
  through another root.
- **S10. JSON.** `schema_version` stays 1 and default documents keep their
  bytes. With `--all-paths`, the owners payload carries `paths_reported:
  "all"` and each owner carries `paths`. Existing fields, `shortest_path`
  among them, are kept. The marker is reporting metadata, not part of
  `effective_context`, since the flag does not affect graph construction.
  Answers that are not external keep their shape. *JSON shape*, below, gives
  the presence rules.
- **S11. The screen waits for enumeration.** The successful screen is
  printed only after enumeration completes. This is the owner's choice for
  terminal output. It is separate from D9, which §8.4 compels for documents
  only.
- **S12. Defaults unchanged.** Without `--all-paths`, every screen and
  document is unchanged, byte for byte.

## Author's clarification for owner ruling (X)

**X1. A path visits no node twice.** The owner has not ruled on this; it is
stated so that "every path" names a finite set on any graph.
- It is the ordinary meaning of a path, not a cycle policy. It adds no
  refusal and no detection, and it claims no acyclicity.
- Collect refused a runtime and a test-build import cycle in the layouts
  measured (H5). On a graph with no cycle among the nodes an owner's walk
  visits, every route already visits each node once, so the clause changes
  no listed path there.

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
- **§12's second sentence.** A walk that computes `C_X` is a reachability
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
- **P2. §6.4, *Paths*.** It defines a path (D2, D3, S4, X1), printing and
  merge (S5), exhaustiveness (D5, S7), order by reference to §8.4 (S6),
  `--tests=only` (D4), pruning (S9), completion (D9, S11), the layout (S8)
  and the one changed removal sentence (S8).
- **P3. §6.4's `--packages` paragraph.** Its sentence "Paths are unchanged:
  one shortest path per owner." contradicts S2.
- **P4. §8.2.** It states the boolean's computation and limits (D8), and
  declares `Paths`, so §8.4's snake_case rule names it `paths`.
- **P5. §8.4's emission and order paragraph.** Three separate changes:
  - a list exception for `paths`. Without it, E8 requires `paths` on every
    owner of every document, as `[]` where there are none.
  - an omitted-field exception for `paths_reported`, beside `test_only`.
    E8's list of fields omitted rather than `null` is closed.
  - the order within a path and among the paths of one list. E8 orders
    `shortest_path` only, and has no order for a list of paths.
- **P6. §8.4's `owners` answer.** The two fields, their presence, the zero
  owner case, non-projection and the unchanged boolean (S10, D4, D8).
- **P7. §8.4's join sentence (additional location).** "The join does not
  reach an entry edge's ends or a `shortest_path`, which are not projected."
  It names the unprojected path data the join excludes. Left as it is, it
  would name `shortest_path` and say nothing of `paths`, which holds the same
  kind of data, so whether the join reaches `paths` would be left open.
- **P8. §10.2's `who` bullet.** It makes D4 part of the text.
- **P9. §11, three *Expected invariant* cells.** See *§11 obligations*.
- **P10. §12.** One sentence: the bound is per-root recomputation's, not
  enumeration's.

The amendment text is the block between the two marker lines below. Its
SHA-256 is:

```text
b6d334130d3735d1a663ba7f66da987d2bda12922787a64c2d9153f4c8209532
```

That is 271 lines, from the opening four-backtick `text` fence to the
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

P2. §6.4, *Paths*: the sentence at line 1670 is replaced by the seven
paragraphs and two examples below, the last paragraph being "With one path,
the sole-owned sentence above is printed."

Current:

Exhaustive enumeration is available behind `--all-paths` and is never the default.

Proposed:

Exhaustive enumeration is available behind `--all-paths` and is never the
default. The flag is accepted for a package or a module subject and selects
no subject kind: resolution and ambiguity are as above. It changes the paths
each owner lists and, in the one case below, the wording of the removal
condition. The owners and their order, the package counts, ownership,
completeness and its boundaries are as without the flag. A subject that is
not external is answered exactly as without the flag, in both formats. A
subject that no direct root owns has the same screen as without the flag: no
path is listed for an owner that does not exist, and none for a path no
direct root controls, which the qualified removal condition states (§4.8).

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

A path is printed as the sequence of its nodes' package paths (§10.3). Two
paths of one owner with the same printed sequence are listed once, so routes
through different variants that print alike are one path. The default's
shortest path is one of an owner's paths, and none is shorter.

Every path is listed, with no cap and no truncation, and no threshold on
their number refuses the answer. On the screen and in the document each
owner's paths are in §8.4's order. Under `--tests=only` they are `G_test`'s
and are not projected (§10.2): they are the paths `--tests=include` lists,
including those through or ending at a runtime package. Enumeration follows
a node's imports only when the node is not a subject node and some subject
node can be reached from it without entering `F0`. Pruning by plain
reachability does not meet this, since it counts routes through `F0`, and
what lies beyond an `F0` node belongs to whichever root crosses there
(§3.4). No bound is stated on the number of paths or on the work: both can
grow exponentially with the graph (§12). The screen is printed, and the
document written (§8.4), only once every owner's paths have been
enumerated.

On the screen each owner's paths take the place of its shortest path, each
in the form above, one after another:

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

The removal condition is worded as without the flag, except on a complete
result whose one owner has more than one path. That condition says that
every listed path must be eliminated:

```text
Removal condition
  Under the current graph, every listed path from k8s.io/client-go to this
  module must be eliminated before it becomes unreachable from the selected
  target.
```

With one path, the sole-owned sentence above is printed.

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
    // does not change it. It is not the removal condition alone, which
    // also reads Complete, and false does not mean that eliminating one
    // path suffices: a sole owner can have several paths (§6.4).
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
ordered by length, then by their package paths: at the first position where
two paths differ, the package paths there are compared byte by byte.

P6. §8.4, the `"owners"` answer: after its last sentence, at line 2233,
"... so `all_paths_root_owned` can be false where `ownership_complete` is
true.", the bullet continues:

  Each owner's `shortest_path` is its one shortest path (§6.4). With
  `--all-paths` the payload also carries `paths_reported`, whose only value
  is `"all"`, and every owner carries `paths`, the list of its paths (§6.4),
  each a list of package paths, `shortest_path` among them. Without the flag
  neither field is present. `paths_reported` is on the payload and not in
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

| reverse sole-owned module | `who` | one owner; with `--all-paths`, exactly that owner's paths and no other, in §8.4's order, and on a complete result whose owner has more than one path a removal condition saying that every listed path must be eliminated, the sole-owned sentence when it has one |

Current, line 2682:

| reverse shared module | `who` | all owners shown, all paths required; with `--packages`, exactly one row per package path in the reported distinct packages under the selected test policy and no other, rows in ascending byte order of package path, each naming exactly that path's owners, the union over its variants, in ascending byte order of root path, and a package with no owner kept as an ownerless row at its own position |

Proposed:

| reverse shared module | `who` | all owners shown, all paths required, which is the removal condition: every owner's paths must be eliminated before the subject becomes unreachable, and it does not say which paths are listed; with `--packages`, exactly one row per package path in the reported distinct packages under the selected test policy and no other, rows in ascending byte order of package path, each naming exactly that path's owners, the union over its variants, in ascending byte order of root path, and a package with no owner kept as an ownerless row at its own position; with `--all-paths`, each owner lists exactly its paths and no other, in §8.4's order, each from the head of one of its entry edges to the first subject node, through no node of `F0` and through another root's head where its walk passes one, each printed sequence once, `shortest_path` among them, and `requires_all_ownership_paths` as without the flag |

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
not check that they exercise a row's new clause. Once the cells are extended, the
matrix stays green while none of the new obligations is tested. The
implementation must add the assertions and update each registration's
reading to say which tests exercise the `--all-paths` clause.

**Obligations that fit none of the three rows.** These are carried as
implementation acceptance conditions only:
- paths for a package subject (the "reverse package query" row would be
  their natural home);
- `F0` decided at node identity, and the variant merge;
- pruning and its use;
- the JSON presence rules;
- completion before the document is written, and before the screen is
  printed;
- unchanged default output, ownerless and non-external answers, and
  composition with `--packages`.

## Implementation acceptance conditions (AC)

These are requirements for executable tests written with the
implementation. The implementation is not accepted until each is verified.
Nothing here implements or proves any of them. Every membership case
asserts exact paths and their order at the stated identity, and counts only
in addition. The smallest suitable set of fixtures is used: one case may
serve several conditions, and a new fixture is added only where no existing
one has the shape.

Package paths are abbreviated by dropping a leading `corp.example/` or
`example.com/`, except where written in full. `deadf0`, `nested` and `varf0`
use the names their records give.

### AC1. Pruning, and its use by `who`

**The graph, `deadf0`** (structure as *Evidence* gives its source). The main
module is `example.com/df`, under a runtime load, so each node is a package
path. `r`,
`s` and `y` are external modules; `f` is first-party.
- `cmd/app` imports `r` and `f`.
- `f` imports `s`, and `s` imports `y`.
- `r` imports `y`, `r/a1` and `r/b1`.
- For each `i` from 1 to `K`, `r/aᵢ` and `r/bᵢ` import `r/jᵢ`. For `i < K`,
  `r/jᵢ` imports `r/aᵢ₊₁` and `r/bᵢ₊₁`. `r/jK` imports `f`.
- `K = 6` was measured.

**Expected, for the module subject `y`:**

| | owner `r` | owner `s` |
|---|---|---|
| heads | `{r}` | `{s}` |
| `C_X` | `{r, y}` | `{s, y}` |
| nodes expanded | exactly `{r}` | exactly `{s}` |
| paths | exactly `[[r, y]]` | exactly `[[s, y]]` |

`F0` is `{cmd/app, f}`. No diamond node, `f` or `cmd/app` is in `C_r`. With
pruning by plain reachability, `r` expanded 19 nodes: itself and the 18
diamond nodes (H1).

**Required:**
- Exact membership of each `C_X`, as the production code computes it, at
  node identity. A count or a wall-clock limit is not a substitute.
- Exact membership of the nodes expanded, where expanding a node means
  reading its imports.
- The test drives the enumeration that `who` invokes, through the
  production path, not only an enumerator helper.
- The expanded nodes are observed from the traversal's actual reads, by a
  means outside the enumerator's own report. A set the enumerator returns
  about itself does not establish which nodes it expanded.
- **Excluded counter-implementation.** One that searches without pruning,
  filters the resulting paths, and reports a fabricated expanded set equal
  to `{r}`. Its paths and its reported set are both right, so the test must
  fail it on the observed reads.
- The mechanism is the implementation's choice, the smallest that meets
  these.

### AC2. The five cases

1. **A path through another root's head.** `edgeremoval ./cmd/app`,
   `--module corp.example/c`, a name that is also a package path, so the
   kind is given. *Hand-derived* from its sources (`b.go` imports
   `corp.example/a`, `a.go` imports `corp.example/c`):
   - `corp.example/a`: `[[a, c]]`;
   - `corp.example/b`: `[[b, a, c]]`, through `a`'s head.
2. **`--tests=only` at the JSON layer.** `onlyrows/app`, `who --json
   --all-paths --tests=only --module ./lib corp.example/m`. *Hand-derived:*
   - `paths_reported` is `"all"`;
   - `corp.example/a`: `[[a, m/p3]]`;
   - `corp.example/c`: `[[c, m/p1], [c, m/p3]]`;
   - `corp.example/r`: `subject_packages_reached` 0, and `[[r, m]]`, which
     ends at the runtime package `m`;
   - every owner's `paths` equal those of the same command under
     `--tests=include`.
3. **A `local` node inside an owner's walk.** `localdownstream/app
   ./cmd/app`, module `corp.example/e`: `corp.example/x` has exactly
   `[[corp.example/x, example.com/ld/tools, corp.example/e]]`. The existing
   `TestWhoLocalModuleDownstreamOfARootIsNotABoundary` already pins this as
   the shortest path.
4. **The one-path counterpart.** The same `localdownstream` case is complete,
   with one owner and one path. With `--all-paths` its removal condition is
   the sole-owned sentence, not the several-path one. The several-path
   sentence is required on `vendorplain --module ./cmd/v corp.example/auth`,
   *hand-derived* `[[auth], [auth/jwt]]`, and on `partialdepfixed .`, module
   `example.com/ext2`, *hand-derived* `[[ext/p, ext/q, ext2/r], [ext/p,
   ext/q, ext2/s]]`.
5. **`F0` re-entry, in a test-aware mode.** A graph under `--tests=include`
   or `--tests=only` in which an owner has a path and also a route from its
   head that enters a node of `F0` and continues to the subject. Exact paths
   list only the former.
   - No committed fixture does this at path level. In `reentry ./cmd/direct`
     and `pgotestre`, the root whose route re-enters `F0` owns no subject
     package, so they separate owners, not paths (source inspection).
   - *Suggested, hand-derived and unmeasured:* `pgotestre` with
     `corp.example/x` also importing `corp.example/z`, under
     `--tests=include ./cmd/...` with `--module corp.example/z`. Its owners
     are `x` and `y`. `x` has exactly `[[x, z]]` and not `[x, f, y, z]`; `y` has
     `[[y, z]]`.

### AC3. The other discriminations

Exact paths, not path counts, for each of these:
- **One owner with several routes.** `whoincomplete`, `corp.example/b`:
  *hand-derived* `[[b, y/p1], [b, y/p2]]`. This also fixes order at equal
  length.
- **Several owners.** The same subject, `corp.example/a`: `[[a, y/p1]]`; and
  `edgeremoval` (AC2.1).
- **Another head of the same owner, `nested`** (H4). `cmd/app` imports `r`
  and `r/a`, `r` imports `r/a`, and `r/a` imports `y`. Heads `{r, r/a}`;
  paths `[[r/a, y], [r, r/a, y]]`, in that order: length decides before byte
  order, although `r` sorts before `r/a`. `shortest_path` is `[r/a, y]`.
- **Stopping at the first subject node.** `partialdepfixed .`, module
  `example.com/ext`: exactly `[[ext/p]]` (S4).
- **Variant and `F0` identity, `varf0`** (H4), under `--tests=include
  ./t/...`, module `corp.example/z`.
  - `t/app` has an internal test, and an external test that imports `x`.
  - `t/m` imports `lib/q`; `lib/q` imports `z` and `t/app`; `x` imports
    `lib/q`.
  - The base node `lib/q` is in `F0`.
  - `x`'s path prints `[x, lib/q, z]` and passes through the node
    `lib/q [t/app.test]`, which is not in `F0`. `z` has `[[z]]`.
  - Any check that a path contains no `F0` node is made at node identity.
- **Variant routes that print alike.** `testmodes` `x`, `mixdirect` `e`, and
  `mixchainboth` `x` and `y`. The withdrawn draft records two variant routes
  printing as one path for each; that is historical, not re-measured here.
  The implementation derives each printed path by hand before measuring,
  asserts it listed once, and confirms the two routes at node identity, so
  the merge is exercised.
- **The boolean unchanged.** `whoincomplete` `corp.example/y` true and
  `partialdepfixed` `example.com/ext2` false, with and without the flag, in
  both formats.
- **A package subject.** `whoincomplete --package corp.example/y/p1`:
  *hand-derived* `a: [[a, y/p1]]`, `b: [[b, y/p1]]`. The auto-detected
  subject gives the same paths as `--package`.
- **`--packages --all-paths`.** `onlyrows/app ./lib corp.example/m`, under
  `--tests=include`:
  - the per-package section equals that of `--packages` alone;
  - the owners block equals that of `--all-paths` alone;
  - the `--json` output equals that of `--json --all-paths`, byte for byte.
- **Ownerless.** `ownerless/app ./cmd/app`, `--module corp.example/e`:
  - the screen is byte-identical with and without the flag;
  - the document has `owners: []` and `paths_reported: "all"`, and is
    otherwise equal to the default document.
- **Not external.** `localboundary/app ./cmd/app example.com/lb/tools`: both
  formats byte-identical with and without the flag.
- **Defaults unchanged.** `TestWhoDefaultOutputMatchesTheBaseline` passes
  with its expected files untouched. A default document carries neither new
  field.
- **Completion before output.** An enumeration failure injected after at
  least one owner's paths are computed makes the run exit 2 with nothing on
  standard output. This is required for `--json` (D9) and for the screen
  (S11). The injection mechanism is the implementation's choice.
- **On every case above:** every owner's paths are non-empty,
  `shortest_path` is one of them, and none is shorter (D6).

### AC4. §11

The registrations of the three rows in P9 are updated with tests that
exercise the new clauses, and each reading says which tests do. The owner
accepts the registrations with the implementation.

### Implementation notes (not owner-only)

These change with the implementation and are listed so they are not missed:
- `cmd/depmag/main.go`'s refusal and its comment.
- The refusal cases in `cmd/depmag/main_test.go` ("--packages --all-paths"
  and "--all-paths"), and the flag's appearances in
  `TestNoCitationInCLIOutput` and in `cmd/depmag/printed_test.go`.
- `README.md`, "`--all-paths` is refused by name, not available in this
  build."
- `internal/model/model.go`'s comment on `RequiresAllOwnershipPaths`, "With
  exactly one owner the single path is the whole condition", which is wrong
  for a sole owner with several paths (D8).

## Owner-only follow-ups to Accepted ADR-0007 (F)

ADR-0007 is not edited here. These changes are the owner's.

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
  owner.", kept as the text applied then.

## Evidence

### H. Owner-relayed historical measurements

Made at `368365d`, whose product code is main's. That carries to this
candidate's unchanged product code without re-running. They were not
measured by this session.
- **H1. `deadf0`.** The sets, expanded nodes and paths of AC1, at `K = 6`.
  Pruning by plain reachability expanded 19 nodes for `r`.
- **H2. Diamond chains.** The number of paths grows exponentially with the
  chain.
- **H3. Dead ends.** An unpruned traversal does exponentially growing wasted
  work on a graph with one output path.
- **H4. Counterexamples.**
  - *nested-head* and *variant/`F0`* (`nested`, `varf0`): structures and
    results under AC3.
  - *local-exit*: `mixedreading` with an import from `a` to the first-party
    `f` added. `a` has exactly `[a, p]`, and `all_paths_root_owned` is
    false.
  - *cross-root*: `cmd/app` imports `r` and `s`, both import `s/t`, and
    `s/t` imports `y`. `r` has `[r, s/t, y]` and `s` has `[s, s/t, y]`.
- **H5. Cycles.** Collect refused a runtime import cycle and a test-build
  import cycle.

**Where the structures come from.** The owner relayed the results above. The
graph structures of `deadf0`, `nested`, `varf0` and the local-exit and
cross-root cases are restated in this record's words from the withdrawn
draft at `8c5d5de`, which described the scratch graphs those measurements
used. That draft is not authority, and no argument or table of it is carried.

Not relayed by the owner, and not re-measured: the variant routes that print
alike (AC3) are recorded only in the withdrawn draft. The expectations
marked *hand-derived* are this record's inferences from fixture sources.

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

### Negative / tradeoffs

- Output and work can be exponential in the graph, and no bound is given. A
  large enumeration may exhaust memory, with behaviour not measured.
- Without the flag, a sole owner with several paths still reads "current
  path", by the owner's ruling (S8). This record does not claim that sentence
  holds of one route.
- A consumer of `--all-paths` documents must read `paths_reported`.

### Compatibility / migration

- Default output is unchanged (S12). The refusal and its tests change with
  the implementation.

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
