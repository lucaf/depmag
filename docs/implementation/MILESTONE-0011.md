# MILESTONE-0011 — JSON emission rules

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-09-19
**Status:** applied — §8.4 and §8's forward reference are in the
specification; no code. The review rounds and what each cost are under
*Review rounds*. Part 2, the implementation, has not started.
**Part 2 gate:** part 2 does not start until the four items under *Decide
before part 2* are settled.

§13.1 step 16, part 1: §8's emission rules. The text below is
what the owner applied; `spec/depmag_spec.md` §8.4 is authoritative wherever
the two differ.

## Normative sources

- `spec/depmag_spec.md` §8 (`:2118`, "One source of truth per fact"), §8.1,
  §8.2, §8.3 (`:2183`), §4.3.1 (`:746-747`), §4.6's provenance block
  (`:949-957`), §4.8's fields (`:1210-1214`), §8's views (`:2017-2032`) and
  their reasoning (`:2036-2039`, `:2052-2056`), *Empty is stated, not
  implied* (`:2058-2085`), §2.2.2, §3.3-§3.5, §6.4, §7.1 (`:1787`), §7.7,
  §9.4, §10.2, §10.3, §14.4 (`spec/depmag_spec.md:3240-3264`), §16
  principle 24.
- Line numbers follow the current specification. Principles are cited by number.

## Specification text, applied by the owner

Two edits, both applied. Every name fixed by §4.6, §4.8 or §8's views is
used as fixed.

**Edit 1**, `spec/depmag_spec.md:2017` before the apply, in place, no line
added. The line
that opens §8's list of views,

```text
The machine-readable result presents:
```

becomes

```text
The machine-readable result presents the following; §8.4 gives the rest of the document:
```

so a reader arriving at §8's views finds the rest, and §8.4's first sentence
points back. Both directions are needed: §8's views are where the existing
emission rules are read.

**Edit 2**, a new subsection after §8.3 (after `spec/depmag_spec.md:2183`,
before the apply).
Its size and the citations it moves are measured under *Application*.

```markdown
### 8.4 Machine-readable documents

This section completes the machine-readable result whose classification views
§8 lists under *Derived views*.

`--json` writes one document, and only when the command exits 0. A run that
exits 2 writes none, so no document holds a partial or unbalanced result.

A document is one envelope and exactly one payload. The envelope carries what
every result carries: `schema_version`, `target`, `effective_context` (§2.2.1,
§7.6), `config` (absent when none was selected, §8), `classification`,
`findings` (§7.7), `matched_packages`, `first_party_modules` (§4.3.1's set, the
modules owning a matched package), `modules`, and §4.8's `ownership_complete`,
`unresolved_local_boundaries` and `ownerless_external_packages`. A module
record carries §4.6's `module`, `class`, `decided_by` and `rules`, its
`version`, and `replace`, which is `null` on a module that is not replaced
and otherwise has `path`, `version`, `rel_dir` and `path_withheld`. A module
replacement sets `path` and `version`. A directory replacement never sets
`path`, which the Go command reports as written and which §9.4 keeps out of
canonical output where it is absolute. It always carries `path_withheld`:
false where canonical output displays a path for it, and `rel_dir` is then
that path, relative and without a leading `./`; true where canonical output
displays none, and `rel_dir` is then `null`. Which of the two a replacement
gets is §9.4's rule and is not restated here. Every other field it does not
set is `null`, so `path_withheld` is a boolean on a directory replacement and
`null` on a module one. The payload is the command's own, under the key
`surface`, `impact` or `who`. A field §8, §8.1 or §8.2 declares is named,
where emitted, by the snake_case spelling of
its name unless this specification names it otherwise.

A result's identity is its `target`, `effective_context`, `matched_packages`,
`first_party_modules` and the configuration's `digest`. A join between
documents, below, needs their identities equal field for field.
Comparability is the weaker relation, and the sections that rule it are
§2.2.2 for `effective_context`'s graph-affecting inputs, where a toolchain
difference is a warning, never silently ignored but not a hard
incompatibility; §10.2 for its `tests` policy, one mode against another;
§4.3.1 for the first-party set; and §4.7 for the assertions.
`schema_version` is one integer for the whole document, whatever the
command. It says what shape a document has, and never that two results are
comparable.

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

`modules` is in the envelope because classification is stated module-first.
`packages` is in the `surface` payload only. It is the graph: every package
record the load returned, each with `id`, `path`, `module`, `standard`,
`imports` and `for_test` (§10.3), at variant identity like
`matched_packages` and, like the graph, never projected (§10.2). Every other
package identifier in a payload is an underlying package path (§10.3), which
may stand for several variant nodes. Apart from a `not_third_party` reading's
`module`, an `impact` or `who` payload does not say which module a package
belongs to, and an `impact` payload carries no owner sets. What those screens
read beyond their payload is in the `surface` document with the same identity
(§8.3): a package's module and variants from `packages`, matched on `path`,
and, for a package in a payload's `reachable_packages`, `lost_packages`,
`retained_by_root`, `retained_via_local` or `distinct_packages`, `owners(p)`
as the roots whose `reachable_packages` contain `p` (§4.8). The join does not
reach an entry edge's ends or a `shortest_path`, which are not projected.

The `surface` payload carries `packages`, §6.2's `external_modules` count
under §14.4's name, and under `roots` one row per direct root, in `root`
order (§6.2's ordering and §10.2's "sorted last" order the table): `root`,
`reachable_packages`, `lost_packages`, `retained_by_root`,
`retained_via_local`, `shared`, `affected_modules` and
`fully_removed_modules`, the per-root quantities of §14.4. The `impact`
payload is the same row for the named root, with what the table does not
show: `entry_edges_removed`, each edge `{ from, to }` with its tail in `F0`
(§2.6); `modules`, §3.5's per-module accounting; and §3.3's
`root_still_reachable` and `root_owners_after`.

Under `--tests=only` the reported sets are projected (§10.2): the rows, the
module rows, `external_modules`, `root_still_reachable`, `root_owners_after`
and `ownerless_external_packages`, and `unresolved_local_boundaries` holds
the boundaries on paths to the projected ownerless packages.
`ownership_complete` is not projected; it is judged on everything the target
reaches with its tests. Nor is `entry_edges_removed`: it names the cut, made
in `G_test`, so a root can carry edges beside an empty projected
`reachable_packages`.

`affected_modules` and `fully_removed_modules` are derived from the per-module
accounting by §3.5's two predicates, presented for the reader rather than
stored twice (§16 principle 24): a consumer recomputing them restates §3.5,
and a wrong restatement fails silently. `SharedPackages()` is not emitted. It
is the union of `retained_by_root` and `retained_via_local`, so it saves no
rule, and a third list beside them invites the addition that `excluded_by_rule`
withholds its sets to prevent. Its count, `shared`, is emitted, because §3.4
names `SHARED` a reported quantity beside `REACH` and `LOST`; each of the three
is emitted as its set or, where its set is not, as its count. Beyond those
three, a view is emitted when deriving it from the document would restate a
rule of this specification, as §3.5's predicates are, and not when it is a
union or a count of what the document already carries. So `external_modules`
is emitted, since which packages are ownerless is in no document (§4.8 emits
their count) and recovering them restates reachability, under `--tests=only`
from a `P_runtime` no document carries; and the target's external package
count is not: it is the distinct packages of the
rows' `reachable_packages` plus `ownerless_external_packages`. §5.2's grouping
is presentation and is not emitted.

`REACH = LOST + SHARED` is not restated. §3.4 requires the producer to assert
it at runtime, and a run that fails the assertion writes no document; restated,
it would ask the consumer to re-verify what the producer has enforced. §7.1 is
a display rule and does not reach a document. `shared` is a quantity §3.4
names; the equation is an assertion about the producer.

A module row's `packages_before` and `packages_after` count the target's
reported external packages of that module, its test-only ones under
`--tests=only`, before and after the cut, not the root's own reach (§3.5). No
document carries a caveat against summing them: only the `impact` payload
carries module rows, for one root, so rows of two roots never share a
document.

Module paths are the join key between documents with the same identity:
`root`, `module`, the module lists and a module `subject` are all module
paths, and a package `subject` matches `path` in `packages`. A module path
names one module within one analysis; across other documents it can name
different versions, and each document's module record gives its `version`.

The `who` payload has two shapes, told apart by `answer`, which every `who`
payload carries:

- `"owners"`: an external subject. §8.2's result as reported, with
  `subject_kind` and `subject`. Under `--tests=only`, `distinct_packages` and
  each owner's `subject_packages_reached` are projected (§10.2), so an owner
  can reach 0, and `test_only` states whether no package of the subject is in
  `P_runtime`; in other modes `test_only` is omitted, as `effective_context`
  determines. §8.2's `Complete` and `UnresolvedBoundaries` are emitted as
  `all_paths_root_owned` and `unowned_path_boundaries`. They are about paths
  to this subject, while §4.8's `ownership_complete` and
  `unresolved_local_boundaries`, in the same envelope, are about ownerless
  packages in the target. A subject with root owners can still be reachable
  along a path no root controls (§4.8, "Too narrow"), so `all_paths_root_owned`
  can be false where `ownership_complete` is true.
- `"not_third_party"`: a reachable subject that is not external (§6.4). It
  carries `subject` and `readings`, one per reading the answer names, package
  first: `{ "kind": "package", "module": M }`, with `M` null for a
  standard-library package, which belongs to no module, or
  `{ "kind": "module" }`. A reading's class is its module's `class` in
  `modules`, not repeated here (§16 principle 24). It carries no owners, no
  package count and no removal condition, and no zero or empty list in their
  place (§6.4).

`answer` is the discriminator, not `subject_kind`: a name whose two readings
differ in class has no single kind.

Nothing else is emitted: not `F0`, the per-pattern provenance (§8), the
analysis-level results the reported ones are built from (§10.3), Go's `Main`
flag, which decides nothing (§4.3.1), or the Go command's load errors, whose
text is not normalized (§9.4).
```

## `report.JSON` and a Result with no payload

`report.JSON` (`internal/report/report.go:159`) encodes a bare
`*collect.Result` and has no caller at `cc065f4` (`grep -rn 'report\.JSON'`
over `internal` and `cmd` finds none). It is replaced, not promoted: `Result`
carries `packages` into every document, holds no payload (an `impact` payload
is one row selected by an operand and a `who` payload is computed from a
subject, after collection), and carries `counts` and `diagnostics`, which a
document does not emit (*Field sweep*). A Result with no payload is never
encoded: every command that exits 0 has exactly one payload, and a subject `impact` or `who` cannot answer
exits 2 and writes nothing.


## Measurements

Run at `cc065f4` plus a temporary harness, `internal/report/zz_measure_test.go`
(deleted, not committed), which marshals the envelope and payloads the text
above describes from `Result` and `Reported()`. Sizes are `json.Marshal`
bytes, unindented.

**Document sizes under the split.** Over the 32 targets of
`internal/report`'s render matrix (`--tests=exclude`): envelope 660-1,945;
`packages` 110-9,975; all `surface` rows 4-911; largest `impact` document
(envelope plus payload) 1,293-2,111 on the 17 targets with a direct root. On
a larger real target, a scratch module built from the Go 1.27.1 toolchain's
own `src/cmd/vendor` tree, whose `main` imports pprof's `driver`, `x/tools`'
`unitchecker`, `x/telemetry`, `x/build`, `x/mod`, `x/arch`, `x/sync` and
`x/term` (306 package records, 13 modules, 8 direct roots): envelope 2,648;
`packages` 66,314; surface rows 6,970; `surface` document 75,932; largest
`impact` document 4,529, and 70,843 had `packages` been envelope. Under
`--tests=include` on five variant fixtures (`testseeds` at `./a`;
`testmodes`, `ownedvariant`, `localvariant`, `mixshared` at `./...`)
`packages` is 23,594-24,496 against envelopes of 889-1,472. `packages` would
be most of any `impact` or `who` document; the split is not absurd.

**The limit on that ground.** The only real code measured is that one
toolchain-vendor module: the pilot clones were not reachable from this
session. The split rests on it and on the fixtures. The margin is wide —
`packages` alone is about 15 times the whole `impact` document it would have
been added to (66,314 against 4,529) — so one module suffices for "not
absurd", but it is not a measurement of how large documents are on the
pilot's repositories, and nothing here should be quoted as one.

**What an `impact` or `who` document resolves on its own.** Across those
runs (32 matrix targets, five variant fixtures under `include` and `only`, the
scratch target), every package identifier in an `R_X`, `L_X`, `S_X^root` or
`S_X^local` set of `Reported().Impact` was counted: 276 occurrences, 0 at
variant identity, while the same results carry variant records in
`packages` on the variant fixtures. So the question "is this lost package a
test variant" does not arise for a payload: aggregation (§10.3) has already
merged variants, and which variants stand behind a path is in `packages`
only. The module of a listed package is not in an `impact` or `who` document.
A consumer can guess it by longest module-path prefix over `modules`; that
guess was right for all 276, but it is path-shape inference, which §6.4 rejects
for subject kind, so the text sends the consumer to `packages` instead.

**Ruling 4's disagreement, re-measured.** A binary built from `cc065f4`, in
`internal/collect/testdata/whoincomplete/app`: `depmag surface ./cmd/app`
prints attribution `complete`; `depmag who ./cmd/app corp.example/y` prints
`INCOMPLETE — at least one path to this subject passes through an unresolved
local boundary (example.com/wi/tools)`.

## Corrections to the ruling

The text differs from the brief in six places. The owner accepted all six on
review of `2127a89`; each is recorded with what showed it.

1. **The `surface` rows are `Reported().Impact`, not `Result.impact`.** The
   brief cited `collect.go:71-80`. The table reads `r.Reported()`
   (`internal/report/surface.go:41`, and the figures' comment at `:65`),
   which is aggregated by path and projected under `--tests=only`;
   `Result.impact` is at variant identity and never projected. §8.3 requires
   JSON to expose what the text reporter consumes.
2. **Payload package identifiers are underlying paths, not variant IDs.** The
   brief defended the split with "a PackageID is the import path at variant
   identity". The reported sets are merged by path
   (`internal/collect/reported.go:381`, `aggregateEdges` at `:446`, and the
   package sets beside them); 0 of 276 identifiers measured were at variant
   identity (*Measurements*). Only `matched_packages`, exempted by name in §8
   and §10.3, and now `packages`, the graph, are at variant identity. And
   `modules` in the envelope lists modules, not which package is in which,
   so the text names the join through `packages`.
3. **`packages_before` is target-scoped, not per-root.** The brief put
   §7.2's no-summing caveat on these counts. §7.2 is not printed on `impact`
   (`internal/report/impact.go:50-55` records why) and names `REACH` and
   `SHARED` only. `packages_before` is counted once per target
   (`internal/collect/reported.go:319`), so it is the same for every root;
   the screen's caveat beneath the module table is about scope. The text
   states the scope, and says why no document needs a summing caveat.
4. **A reading carries its module, not its class.** Class is on the module
   record; repeating it per reading breaks principle 24, the owner's ground
   for deleting E6's class field (PENDING-DECISIONS O4). A package reading
   needs its module anyway, since a `who` document has no `packages`.
5. **The envelope carries `findings` and §4.8's three fields.** The brief's
   envelope list omitted both. §7.7 requires findings in every
   machine-readable result, and §4.8 says machine-readable results carry its
   fact.
6. **The label is O4, not O7.** The machine-readable form deferred to step
   16 is recorded under O4 (*Machine-readable output: the form is
   undecided*). O7 is the domain of `owners(p)`; the shape takes no side on
   it, since a non-external subject has no owner field at all.

The owner also ruled on review of `2127a89`:

- **`first_party_modules` is accepted** as a correctness repair against
  §4.3.1 (`spec/depmag_spec.md:746-747`): an assertion can make a module
  first-party without its owning a matched package, so the set is not
  recoverable from `class` or `decided_by`.

Not ruled by the owner, and corrected twice by this candidate:

- **§14.4's target figures.** The first revision said `external_packages`
  and `external_modules` were not derivable under `--tests=only`; round 1
  showed both derivable under complete attribution. The second said neither
  was derivable under incomplete attribution, and on that ground emitted
  both; round 2 showed that half false. The external package count is always
  the distinct packages of the rows' `reachable_packages` plus
  `ownerless_external_packages`, since owned and ownerless packages partition
  the external set: 141 of 141 runs in the code review, 123 of 123 in the
  semantic review, including every incomplete run. `external_modules` is not
  derivable from the rows when an ownerless package exists (9 runs). Round 3
  corrected the reason given: the ownerless package's module IS in
  `packages` (every record carries one; 18 of 18 ownerless paths in the code
  review, 13 of 13 in the semantic review). What no document carries is
  which packages are ownerless, since §4.8 emits only their count;
  recovering them restates reachability (a walk over `packages[].imports`
  rebuilt `external_modules` in 94 of 94 and 80 of 80 exclude/include runs),
  and under `--tests=only` needs `P_runtime`. If `ownerless_external_packages`
  ever became a list (plain list 3), `external_modules` would become a join
  and, by the same rule, stop being emitted. So `external_modules` is
  emitted and the package count is not, by the text's own views rule, the same ground on which the
  direct-root count is not emitted. The earlier record line implying an
  owner ruling here was wrong: the addendum did not rule on it.

## The owner's final rulings

Three changes and three confirmations, on review of `cc82983`.

1. **§8.4 carries no path boundary, in its prose or its field names.** The
   text now says a directory replacement always carries `path_withheld`,
   false where canonical output displays a path for it and true where it
   displays none, with `rel_dir` carrying that path in the first case and
   `null` in the second, and that which of the two a replacement gets is
   §9.4's rule, not restated here. Writing
   either boundary into §8.4 would have settled `DEFECTS.md` D25 as a side
   effect of a JSON edit.
   *The name.* Option (a), a neutral name, on the owner's lean. The rename
   away from the code's `external_local` was always a legibility repair, not
   a boundary claim, and `path_withheld` states the observable fact: canonical
   output carries no path for this replacement. Option (b), no field at all,
   is available — `rel_dir` and `path` both `null` inside a `replace` object
   identify the case — but deriving it restates §8.4's own shape rule, which
   field is `null` in which shape, and the views rule withholds only a union
   or a count of what the document carries, which two null tests are not.
   (An earlier revision said the derivation restates §9.4's rule. It does
   not: a consumer reading two nulls learns that this replacement got no
   path, not which directories get one, and both round-8 reviews said so.)
   §8's own sentence does not reach the question: the owner cited it as `:2074`, and the
   sentence — "`[]` is the reassurance of principle 22 … while an absent field
   is indistinguishable from a field this version does not produce" — is at
   `spec/depmag_spec.md:2085-2087`; `:2074` is the blank line above
   `excluded_total`'s paragraph. It is about an ABSENT field, and §8.4 emits `null` rather than
   omitting, so the ambiguity it names does not arise. The reading holds for
   the case it is about; it does not decide this one, and the views rule does.
2. **The divergence is filed, neither side repaired:** `DEFECTS.md` D25, as
   two definitions inside the specification disagreeing. It carries both
   readings, a measurement of each direction on real git repositories, the
   survey of where each reading is written — five further §9.4-side sites
   beyond `spec/depmag_spec.md:1866`, and the analysis-root pattern §8 uses
   for other path fields — and the reason neither side may be moved silently.
3. **D24 is re-anchored.** It then stood on §9.4's own "In-repository
   `replace` targets are displayed as repository-relative paths", the
   wording `cf275dc` replaced, rather than on §8.4's deleted rule, and said
   that D25 reaches the same `if` without pre-empting it.
4. **Load errors stay unemitted**, on §9's "A failed load is not analysed"
   (`spec/depmag_spec.md:2403`) rather than on ruling 6, with the two triggers
   that reopen it recorded. The owner's citation was `:2374`; the sentence is
   at `:2403`, and `:2374` is a line of §9's `go list` command block. A third
   trigger, from round 8: D22's guard rests on one toolchain's source, so a
   toolchain that returns such a record on a zero exit reopens it without
   either of the other two.
5. **A `not_third_party` reading carries its module, not its class.** Not
   reversed.
6. **The part-2 gate is four items**, D25 included: which replacements
   `path_withheld` is true of is what D25 left open until `cf275dc`.

## Field sweep

Every field of every type a document is built from, at `2127a89`, with one
verdict: **envelope**, a named **payload**, or **not emitted**. "Ruling"
means the owner's brief or addendum decides it; "mine" means this candidate
decided it and the review may disagree; "owner" means it needs a decision
the candidate did not take, and it is left out. Emitted names follow §8.4's
naming rule unless given.

### `collect.Result` (`internal/collect/collect.go`)

| Field | Verdict | Ground |
|---|---|---|
| `Target` | envelope `target` | ruling 1; list-versus-string is on the plain list |
| `Context` | envelope `effective_context` | ruling 1; §7.6. Key from §14.4 (mine). Subkeys since ruled §14.4's where it has one (`cgo`, `toolchain`); `modfile`, `overlay` stopped until D31/D32 (MILESTONE-0012) |
| `Packages` | payload `surface.packages` | ruling 1b |
| `Modules` | envelope `modules` | ruling 1b |
| `Counts.Packages`, `.ModulePackages`, `.Modules` | not emitted | mine: counts of `packages` and `modules` records; no screen prints them (`Summary` has no caller) |
| `Counts.StandardPackages` | not emitted | mine: §5.1's optional line, printed on `surface` only, where it is the distinct `path`s of `packages` records with `standard` set; a count of a list the document carries |
| `Config` | envelope `config`, absent when none | §8 |
| `Classification.AppliedRules`, `.ExcludedByRule`, `.ExcludedTotal` | envelope `classification` | §8's views |
| `Classification.Modules`, `.Findings` | not emitted there | already `json:"-"`; emitted as `modules` and `findings` |
| `Findings` | envelope `findings` | §7.7, §8's views (correction 5) |
| `MatchedPackages` | envelope `matched_packages` | §8 |
| (new) | envelope `first_party_modules` | owner-accepted, §4.3.1 |
| `Diagnostics` | not emitted | §9's failed-load rule, confirmed by the owner: see *Settled by the owner, recorded here* |
| `graph.Edges` | payload `surface.packages[].imports` | the graph, ruling 1b |
| `graph.FirstPartyClosure` | not emitted | mine: §8 gives `F0` no emission rule and no screen reports it; whether to emit a graph view is O6 |
| `directRoots` | payload rows' `root`; `impact.entry_edges_removed` | ruling 7a; the reported, path-merged edges |
| `attribution` | not emitted | ruling 1a's correction: the reported view is emitted instead |
| `impact` | not emitted | correction 1: `Reported().Impact` is |
| `identity` | not emitted | the analysis-level check; the screen reads `Reported().Identity` (below) |
| `reported` | see `Reported` | |
| `runtime` | not emitted | `P_runtime`; reaches a document only as `who`'s `test_only` |
| `matchedBy` | not emitted | §8: per-pattern provenance "is NOT emitted" |
| `invoked` | not emitted | added after this sweep, for D30: the patterns as typed and where, for printed commands; `target` is the identity (MILESTONE-0012) |
| `Context.Workspace` | `effective_context.workspace`, members' module paths in module-path order, `[]` outside a workspace | added after this sweep: a list since gate item 3, §2.2 "its members' module paths" (MILESTONE-0012) |

### `collect.Reported` (`internal/collect/reported.go`)

| Field | Verdict | Ground |
|---|---|---|
| `Projected` | not emitted | `effective_context.tests` determines it |
| `AnalysedExternalPackages`, `AnalysedExternalModules` | not emitted | mine: read only by `impact`'s not-a-direct-root message, which exits 2 and writes no document |
| `ExternalPackages` | not emitted | mine: its count is the distinct packages of the rows' `reachable_packages` plus `ownerless_external_packages`, in every state (round 2) |
| `ExternalModules` | payload `surface.external_modules`, a count | mine: §6.2's header prints it, §14.4 names it, and deriving it needs which packages are ownerless, which no document carries (round 3) |
| `Complete` | envelope `ownership_complete` | §4.8 (correction 5) |
| `OwnerlessPackages` | envelope `ownerless_external_packages`, a count | §4.8 fixes a count |
| `UnresolvedLocalBoundaries` | envelope `unresolved_local_boundaries` | §4.8 |
| `Owners` | not emitted | mine: `owners(p)` is the roots whose `reachable_packages` contain `p` in the same `surface` document; the text names that join |
| `ModuleOf` | not emitted | `packages[].module` |
| `Impact` | payload rows and `impact` | ruling 1a, correction 1 |
| `Identity` | not emitted | below |

`model.TargetIdentity`, the totals cross-check: `Checked`,
`AttributionIncomplete` and `RootsRetainingViaLocal` are what `surface`
prints, and only when the check did not run
(`internal/report/surface.go`, `identityStatement`). Not emitted, mine: the
last two are `ownership_complete` and the rows whose `retained_via_local` is
non-empty, a negation and a filter of fields present, and `Checked` is their
conjunction. `DistinctExternalPackages`, `DistinctExternalModules`,
`TotalLostPackages` and `CoOwnedPackages` are the identity's inputs and are
printed nowhere. Not emitted, on ruling 6's ground: the identity is an
assertion about the producer, not a quantity for the consumer.
`DistinctExternalModules` equals `surface.external_modules`, which is
emitted; `DistinctExternalPackages` equals the derivable package count.

### `model.Module`, `model.Replacement`, `model.Package`

| Field | Verdict | Ground |
|---|---|---|
| `Module.Path` | `module` | §4.6 |
| `Module.ID` | not emitted | equal to `Path`; one source of truth |
| `Module.Version` | `version` | §8's `Module` declares it; the join text relies on it |
| `Module.Ownership` | `class` | §4.6 |
| `Module.DecidedBy`, `.Rules` | `decided_by`, `rules` | §4.6, §8 |
| `Module.Main` | not emitted | mine: principle 9, "Go's `Main` flag never decides one"; emitting it invites the reading §4.3.1 forbids, and `first_party_modules` carries what it is mistaken for |
| `Module.GoVersion` | not emitted | mine: no rule or screen reads a dependency's `go` directive; the main module's is in `effective_context` |
| `Module.Replace` | `replace` | mine: §4.4's bucket prints the replacement (`[replace -> ./dir]`), so §8.3 needs it |
| `Replacement.Path`, `.Version` | `path`, `version`, set by a module replacement, `null` otherwise | mine. For a directory replacement `Path` holds the path as written in `go.mod` (`internal/collect/collect.go:748`), which can be absolute: emitting it would break §9.4 (round 2, measured on a scratch `replace … => /abs/…`) |
| `Replacement.RelDir` | `rel_dir`, the relative path canonical output displays, without the `./` the screen adds, `null` where none is displayed | mine; the model keeps a path either way (`Replacement.Path`, the row above) and the screen prints one only from `RelDir` (`internal/report/surface.go:265-268`). Which replacements get one is §9.4's, and §9.4 and §2.2 disagreed about it until `cf275dc`: `DEFECTS.md` D25 |
| `Replacement.External` | `path_withheld`, true where canonical output carries no path for the replacement | mine, renamed for legibility: the code's tag `external_local` reads as the class `external`. The name states the observable fact and takes no side in D25, which decides which replacements it is true of. Emitted rather than derived from a `path` and a `rel_dir` both `null`, which would restate §8.4's own shape rule. The code did not compute the predicate the two readings share either: `DEFECTS.md` D24, fixed at `cfe0bf4` |
| `Package.ID` | `id` | needed: `imports` and `for_test` refer to it |
| `Package.Path`, `.Module`, `.Imports` | `path`, `module`, `imports` | §8's `Package` |
| `Package.Standard` | `standard` | mine: §5.1's exclusion needs it, and an empty `module` does not say standard library on its own |
| `Package.ForTest` | `for_test`, `null` except on a test variant | §10.3's structured signal |
| `Package.Name` | not emitted | mine: no rule or screen reads it |
| `Package.Errors` | not emitted | with `Diagnostics`, above |

### `model.ImpactResult`, `model.ModuleImpact`, `model.Edge`

| Field | Verdict | Ground |
|---|---|---|
| `Root`, `ReachablePackages`, `LostPackages`, `RetainedByRoot`, `RetainedViaLocal` | rows and `impact` | ruling 1a |
| `SharedPackages()` | not emitted; `shared` count is | ruling 3 |
| `AffectedModules()`, `FullyRemovedModules()` | rows and `impact` | ruling 3 |
| `EntryEdgesRemoved` | `impact` only | ruling 7a: the `impact` screen prints them, §8.3 |
| `Modules` | `impact.module_impact` only | ruling 1a; renamed under *Decide before part 2*, item 1 |
| `RootStillReachable`, `RootOwnersAfter` | `impact` only | ruling 1a; §3.3 |
| `ModuleImpact` (all five) | `impact.module_impact[]` | §8.1 declares them as fields, redundancy included |
| `Edge.From`, `.To` | `from`, `to` | ruling 7a |

### `collect.WhoReport`, `model.OwnershipResult`, `model.OwnerResult`, `reach.SubjectError`

| Field | Verdict | Ground |
|---|---|---|
| `SubjectKind`, `Subject` | `who` owners shape | §8.2 |
| `DistinctPackages` / `WhoReport.Packages` | `distinct_packages`, the reported one | §10.2: projected under `--tests=only` |
| `Owners[].Root`, `.ShortestPath` | `owners[]` | §8.2 |
| `Owners[].SubjectPackagesReached` / `WhoReport.Reached` | `subject_packages_reached`, the reported one | §10.2 |
| `RequiresAllOwnershipPaths` | emitted | §8.2 declares it. With `all_paths_root_owned` it is the removal condition's content (§6.4: one path, all paths, qualified); the condition's prose is not emitted |
| `Complete`, `UnresolvedBoundaries` | `all_paths_root_owned`, `unowned_path_boundaries` | ruling 4 |
| `WhoReport.Projected` | not emitted | `effective_context.tests` |
| `WhoReport.TestOnly` | `test_only`, `--tests=only` only | §10.2 |
| `SubjectError.Reason` (not external) | `answer: "not_third_party"` | ruling 8 |
| `SubjectError.Subject`, `.Kind`, `.BothReadings`, `.Class`, `.PackageClass`, `.ModuleClass` | `subject`, `readings[]` | ruling 8, correction 4 |
| `SubjectError.Near`, `.OtherKindMatches`; other reasons | not emitted | exit 2, no document |

### Screen content that is no field

- `surface`'s direct-root count: the number of rows. Not emitted, mine: a
  count of a list the document carries.
- §5.2's grouped counts: not emitted, §5.2 ("presentation only") and
  MILESTONE-0010.
- §4.4's unclassified `local` bucket: the `modules` with `class` `local`. Not
  emitted, mine.
- `impact`'s retained-modules block: derived across documents; the text names
  the join.
- Projection notes, legends, caveats, suggested commands and the removal
  condition's prose: presentation. Not emitted.

### Settled by the owner, recorded here

**Load errors (`Package.Errors`, `Result.Diagnostics`) — confirmed by the
owner, not emitted.** The ground is §9's "A failed load is not analysed"
(`spec/depmag_spec.md:2403`): on a non-zero `go list` exit DepMag "reads none
of the records `go list` printed on standard output, and exits 2 with no
result", so a document never carries a load error to begin with. `DEFECTS.md`
D22 records the same guard. The text's closing sentence also notes that the
error text is the Go command's verbatim and can carry machine-local paths
(§9.4, principle 27). Two things reopen this: a change that emits a document
on a failed load, and normalization of the Go command's error text. Either
makes the question live again.

## Decide before part 2

1. **`impact.modules` beside the envelope's `modules`.** §8.1's field name,
used as fixed, puts two different `modules` keys in one `impact` document:
module records at the top, per-module accounting under `impact`. Renaming is
cheap before a consumer exists and expensive after. Not changed in this
round, on the owner's instruction. Settled since: `module_impact`, stated
beside §8.1's `Modules` as §8.4 states its other renamed fields. The pair is
redundant on purpose: §8.4 derives two views from "the per-module
accounting" (`spec/depmag_spec.md:2299-2300`) and §8.1 derives the same two
from `Modules` (`:2149-2150`), so the two names were already one field. The
owner kept the link so a reader meeting the key need not infer which it is. It is a
singular key on a list, on purpose: `impacted_modules`
mis-describes the rows that carry zero lost packages, and the singular reads
as the per-module impact data rather than a count of modules. The rename
moved no spec line: the rewrap fits the two lines it replaced
(`spec/depmag_spec.md:2287-2288`). That holds for this wording only; a later
rewording of those two lines that adds one shifts every citation below it.
The lines this item adds shift the rest of this file; nothing cites it by line.
2. **`target` normalization, `DEFECTS.md` D1 (open).** `Result.Target`
   copies the typed pattern verbatim, so an absolute pattern reaches the
   field; D1 records that it becomes live again at step 16. Implementing the
   envelope's `target` from today's type puts a machine-local path into
   canonical output (§9.4). Raised blocking by round 2's code review. The
   owner put `target`'s list-versus-string shape on the plain list; this is
   a different question, the path's normalization, and it gates part 2.
3. **`workspace` is a bool; §2.2 counts its module set.** `effective_context`
   records whether a workspace is in effect (`internal/buildctx/buildctx.go:52`),
   while §2.2 lists "go.work in effect, and its members' module paths" as
   graph-affecting. The identity sentence makes `effective_context` part of
   a consumer's comparability check, so two workspaces with different
   members would read as comparable. An inference from §2.2 and the type, not
   measured. Raised blocking by round 2's code review; the subkey names stay
   on the plain list, as ruled.
4. **Where the boundary runs for a replaced directory, `DEFECTS.md` D25.**
   Settled at `cf275dc`: the analysis root. Before it, §9.4 ruled on the
   repository, §2.2's analysis root was what the code rendered against, and
   the two differed for a module of the same repository outside the root.
   §8.4 defers to §9.4 and names the field for the observable fact, so the
   decision can be taken without renaming anything —
   but which replacements `path_withheld` is true of was exactly what D25
   left open — its meaning was settled, its extension was not — so part 2
   could not implement that field first. The owner's ruling.

## Review rounds

**Round 1**, at `8e5e68a`: a code review and a semantic review. Every
measurement reproduced in both. Blocking findings and their repairs, at
`2127a89`:

- **`packages`' identity** (both). The text said every payload identifier is
  a path, then sent consumers to `packages` for variants. Now `packages` is
  defined: every record the load returned, at variant identity, never
  projected, because it is the graph.
- **`--tests=only`** (both). The text says which envelope and payload fields
  are projected: `ownership_complete` is not, the other two §4.8 fields are,
  as `internal/collect/reported.go` does today. Module rows count test-only
  packages. `who`'s owners shape carries the projected counts and
  `test_only`. Projected counts can be 0, which `OwnershipResult.Assert`
  rejects, so part 2 cannot write them into `OwnershipResult`;
  `collect.WhoReport` already keeps them beside it.
- **Empty lists and order** (both). Every list is emitted, `[]` when empty,
  except `module.rules`, with an order for each kind; `config` is absent when
  none was selected (§8).
- **Row order** (both). §6.2's ordering and §10.2's "sorted last" are scoped
  to the table.
- **Views the rule reached but did not name** (code). The views rule is
  narrowed; §5.2's grouping is named as presentation.
- **Retained modules and §8.3** (semantic). §8.3 is met across documents, and
  the joins are named.
- **The version does not fix the shape** (semantic). "Defines version 1" is
  removed; a naming rule is added.
- **Comparability from `effective_context` alone** (semantic). It is read
  from `target`, `effective_context`, `matched_packages` and the
  configuration's `digest`, citing §4.7.
- **The first-party set** (semantic). `first_party_modules`, accepted.
- **The ruling-4 example stated as general** (semantic). Now "can differ"
  and "a path that leaves `F0` through a `local` module".
- **The insert's size** (semantic). Re-measured under *Application*.

**Round 2**, at `e79462d`, fresh, scoped to the repairs and the findings
they answer: a code review and a semantic review. Blocking findings and their
repairs:

- **`external_packages` is derivable in every state** (both). It is no
  longer emitted; `external_modules` is. See *Corrections to the ruling*.
- **Cross-document joins omitted the configuration** (code) **and
  comparability omitted the first-party set** (semantic). The text now
  defines a result's identity once (`target`, `effective_context`,
  `matched_packages`, `first_party_modules`, the configuration's `digest`)
  and uses it for both comparability and joins. The code review's
  counterexample: `sharedowner ./cmd/app` with and without a first-party
  assertion for `corp.example/b` has equal target, context and matched
  packages, and a join across them labels a first-party module as a root.
- **`--tests=only` list incomplete** (code). `root_still_reachable` and
  `root_owners_after` are added as projected, and `entry_edges_removed` is
  stated as not projected, with why (measured by the reviewer on
  `testmodes ./... --tests=only`: a root with 0 projected reach and 2 edges).
- **What projecting `unresolved_local_boundaries` means** (semantic). §10.2's
  literal intersection would empty it on every target; the text now says it
  holds the boundaries on paths to the projected ownerless packages, which
  is what `internal/collect/reported.go:304-317` computes.
- **The `who` example still general** (semantic). Two scratch fixtures broke
  both halves. The sentence now uses §4.8's "path no root controls" and
  claims only that `all_paths_root_owned` can be false where
  `ownership_complete` is true.
- **The `owners(p)` join under `--tests=only`** (semantic): wrong for a
  package not in the projected sets (21 of 41 `--tests=only` runs). It was
  limited to packages the payload lists. That was still wrong (round 3): see
  there. This entry said the reviewer measured 0 mismatches for it; the
  round-2 harness had checked only the projected sets, so that claim was
  never measured for everything a payload lists.
- **Self-contradiction on modules in payloads** (semantic). Reworded around
  the `not_third_party` reading's `module`.
- **The rows list had no key** (semantic). It is `roots`; `direct_roots`
  would collide with §14.4's count.
- **Empty scalars** (code). A field with no value is `null`, not omitted,
  matching the reading's `module: null`.
- **`Replacement.Path` in the sweep** (both). Conditional on a module
  replacement, as the text already had it.
- **The part-2 gate** (code). `target`'s normalization (D1) and the
  workspace member set are added under *Decide before part 2*.

Non-blocking round-2 findings are on the plain list.

**Round 3**, at `e6b8111`, fresh, scoped to the round-2 repairs. Both
reviews confirmed the external package derivation (141 of 141 and 120 of 120
runs, by set membership in the second), the `--tests=only` list against
`internal/collect/reported.go:366-388`, the boundaries sentence, the `who`
sentence, `roots`, the `Replacement.Path` row and the part-2 gate. Blocking
findings and their repairs:

- **The `owners(p)` join still reached unprojected packages** (both). Entry
  edges' ends and `shortest_path` are listed by payloads and not projected;
  under `--tests=only` the join gave wrong owners for 36 of 129 edge ends and
  170 of 570 path packages (semantic review), 0 under exclude and include.
  The join is now limited to the five reported package sets, where both
  reviews found 0 mismatches (`distinct_packages` 280 of 280), and the text
  says it does not reach edges or paths. This also stops it returning ∅ for
  a first-party or `local` package on a path, which would have taken O7's
  second reading.
- **The `null` rule named no exceptions** (both). It now names §8's own
  omissions (`config`, `config.path`, a source's `owner`), `test_only`, and
  says a `not_third_party` answer carries only its own fields. `replace` has
  four fields, always present, with the unused ones `null`; round 4 found
  that wording false for a directory outside the analysis root.
- **Comparability contradicted §2.2.2 on the toolchain** (semantic). The
  identity still includes all of `effective_context`, because joins need
  equality; comparability now defers to §2.2.2, where a toolchain difference
  is a warning.
- **The reason for emitting `external_modules` was false** (both). See
  *Corrections to the ruling*.

**Round 4**, at `d6402db`, fresh, scoped to the round-3 repairs. Both reviews
resolved the `owners(p)` join (the five sets measured 0 mismatches, while the
excluded edge ends and paths still mismatch 36 of 129 and 170 of 570 under
`--tests=only`, so the restriction is exactly the broken set), the
`external_modules` reason (13 of 13 and 18 of 18 ownerless paths carry a
module in `packages`; the walk rebuilds the set in 80 of 80 and 94 of 94
exclude/include runs) and the null rule's exception list. Two blocking
findings, both repaired here:

- **`replace` has three shapes, not two** (both). A directory replacement
  outside the analysis root carries no path at all: `RelDir` is empty and
  `External` true (`internal/collect/collect.go:754-762`,
  `internal/collect/replace_test.go:56-63`), which §9.4 requires, and the
  semantic review measured it on a scratch `replace … => <abs path outside
  the root>`, where the screen prints "a directory outside the analysis
  root". The text said a directory sets `rel_dir`, which would have left
  part 2 taking `rel_dir` from `Replacement.Path` — the §9.4 leak the sweep
  row exists to prevent. No fixture in the render matrix produces that
  shape. The text now states the three shapes and what `outside_analysis_root`
  is on each.
- **Joins and comparability were the same relation** (both). The identity
  includes the toolchain, which §2.2.2 rules a warning, so "incomparable when
  identities differ" both contradicted §2.2.2 and left a join across a
  toolchain bump undecided; and deferring wholesale to §2.2.2 dropped §10.2's
  rule that two test modes are not comparable. The text now says a join needs
  identities equal field for field, and names comparability as the weaker
  relation with the section that rules each part: §2.2.2, §10.2, §4.3.1,
  §4.7.

**Round 5**, at `6a366a2`, fresh, scoped to the round-4 repairs. The code
review found nothing blocking and confirmed both repairs against the code,
`make check` included; the semantic review confirmed the join-versus-
comparability split against §2.2.2, §10.2, §4.3.1 and §4.7, and the three
replacement shapes against `internal/collect/collect.go:748-762` and
`internal/collect/replace_test.go:38-63`, and rated one finding blocking:

- **"which §9.4 requires" is false for an in-repository directory outside
  the analysis root.** Measured on a scratch monorepo (`replace
  corp.example/shared => ../shared` from a sibling module): the code records
  no path, while §9.4 would display a repository-relative one. The text no
  longer attributes the rule to §9.4, states the analysis root as the
  boundary and says a directory replacement never sets `path` — which also
  closes the misread both reviews raised, where an inside-root directory
  replacement could take `path` from an absolute `Replacement.Path`. The
  divergence itself is now `DEFECTS.md` D25 (the owner's final ruling 2);
  this round it was recorded under a section since retitled.

**Round 6**, at `ac9788d`, fresh, scoped to the round-5 repair. Both reviews
rated round 5's finding resolved: the text no longer attributes the boundary
to §9.4, the owner-decision entry states the divergence accurately, and the
semantic review strengthened the measurement by making the scratch monorepo a
real git repository, where the screen still prints "a directory outside the
analysis root". Both rated one new finding blocking:

- **"true exactly when the directory lies outside the analysis root" is false
  of the code.** `internal/collect/collect.go:736` at `6cdb677` tests
  `!strings.HasPrefix(rel, "..")`, so a directory *inside* the root whose
  relative path merely begins with `..` is recorded as outside it. Reproduced
  by this candidate at `ac9788d` before filing: a scratch module holding both
  `..cache/x` and `plain/x`, replaced by `./..cache/x` and `./plain/x`, prints
  "a directory outside the analysis root" for the first and `./plain/x` for
  the second. The rule in the text is the right one and the code does not meet
  it, so the text stands and the gap is filed as `DEFECTS.md` D24, with the
  one-line test its own comment already describes; the sweep row for
  `Replacement.External` names D24, so part 2 inherits it knowingly. Repairing
  it here would be code, which part 1 does not change.

**Round 7**, at `6cdb677`, fresh, scoped to the D24 filing and the three
wording changes beside it. Both reviews rated round 6's finding resolved and
found nothing blocking. Both reproduced D24 independently, on their own
fixtures rather than this candidate's, and the code review ran the one-line
repair D24 proposes against `go test ./...` in a scratch export: every package
passes, and the rebuilt binary prints `[replace -> ./..cache/x]`. The semantic
review added a control this candidate had not measured — `./sub/..deep/z`,
where `..` is not the first component, is handled correctly — so the defect is
exactly what D24's heading says.

**Round 8**, at `9b298eb`, fresh, scoped to the three final rulings. Both
reviews reproduced D25 and D24 on their own fixtures, re-measured the apply
numbers independently, and confirmed the citations except `:2074`. Both rated
two findings blocking, and a third came from one side:

- **§8.4 contradicted itself on `path_withheld`** (both). The boundary rewrite
  left "sets `rel_dir` … or `path_withheld` true" beside "so `path_withheld`
  is a boolean on a directory replacement": under the first a displayed
  replacement leaves the field `null`, which §8.4's own discriminator reads as
  a module replacement. The field is now total — false where a path is
  displayed, true where none is — and `rel_dir` is stated against it.
- **D25's survey of the specification was wrong, and its remedy insufficient**
  (semantic). The repository reading is written in five more places than
  `spec/depmag_spec.md:1866`, including `:671` ("Only their display differs"),
  §4.3's two rows at `:650-651` — which is what `:1866` means by the
  inside/outside distinction — `:641`, and §11's two required fixtures.
  Editing §9.4's sentence alone would have left the specification holding both
  boundaries, which is what ruling 1 removed §8.4's boundary to prevent. D25
  now carries that survey, the §8 sites that use the analysis-root pattern for
  other path fields, and a second measured direction: a separate repository
  nested inside the analysis root is displayed with a path today although
  §9.4 calls it out-of-repository. Both directions are re-measured here on
  real git repositories, and D24's fixture is now one too.
- **The sweep lost its pointer to D24** (code), and with it the only statement
  of who repairs it. Both are restored: the `path_withheld` row names D24, and
  D24 says part 2 carries the repair.

**Round 9**, at `bfacea0`, fresh, scoped to the round-8 repairs. The code
review found nothing blocking and reproduced every measurement — D24, both
D25 directions, the apply and its breakdown — on its own fixtures, and
checked the citation check's teeth. Round 10 re-took that measurement and it
is narrower than round 9 recorded: D25 carries eleven specification citations
under the checker's antecedent rule, and a one-line perturbation of each is
caught for eight and missed for three — `:650-651`,
`spec/depmag_spec.md:158-162` and `spec/depmag_spec.md:2699-2700`, all
multi-line spans whose quoted anchor stays inside the shifted window. Both
round-10 reviews measured the same three, independently. So a multi-line span
can drift silently, which is on the plain list. The semantic review rated four
findings blocking, all in wording rather than in what was decided, and all
repaired here:

- **The rulings section still described §8.4's old exclusive "or"**, one
  commit after §8.4 stopped saying it. Ruling 1 now states the total field.
- **§8.4 said §9.4 keeps the replacement `path` out of canonical output**,
  without qualification. §9.4's exclusion is of machine-local absolute paths
  (`spec/depmag_spec.md:2575-2586`), and a relative as-written path is not
  one: the clause is now conditional, as the sweep row already was.
- **"`rel_dir` is then that path"** left its spelling open: canonical output
  prints `./plain/x` while the recorded value is `plain/x`
  (`internal/collect/collect.go:756`, `internal/report/surface.go:266`,
  `internal/collect/replace_test.go:52-54`). The text now says relative and
  without a leading `./`.
- **The meaning-versus-extension correction had landed in one of three
  places.** Ruling 6 and D25's closing sentence now say which replacements
  the field is true of, as *Decide before part 2* and the sweep row already
  did.

**Round 10**, at `050f52b`, fresh, scoped to the round-9 repairs. Both
reviews rated all four sound — the restated ruling 1, the conditional §9.4
attribution, `rel_dir`'s spelling (reproduced against
`internal/collect/collect.go:755-756`, `internal/report/surface.go:266` and
`internal/collect/replace_test.go:49-54`), and the unified
meaning-versus-extension wording — and confirmed that §8.4 names no boundary:
one boundary-flavoured word, "absolute", in the whole block. Both rated two
findings blocking, and both were measurements of mine rather than rules:

- **The citation count was taken before the commit that carried it.** The
  record said 37 with a 30 + 7 split; at that tip the apply moves 38, the
  extra being the citation the same commit added. Re-measured here per file,
  with the figure stated as of a tip and the stable half named, since the
  record's own half moves with any citation a later edit adds.
- **"All eight D25 citations, each caught" was false.** D25 carries eleven,
  and three multi-line spans survive a `+1` perturbation with the check
  green, because the quoted anchor stays inside the shifted window. Both
  reviews measured the same three. The sentence now says what was measured,
  and the fail-open is on the plain list, where round 11 widened it.

**Round 11**, at `a32cd85`, fresh, scoped to the round-10 re-measurements.
The code review found nothing blocking and reproduced every figure by running
it: the per-file split, D24's and D25's shares, the seven pilot citations,
the eleven-and-three perturbation result, and `make check` on both the tip and
the applied copy. It also checked what the apply does to the cited text rather
than to the check's verdict: of 121 citations in the three re-pinned files,
exactly one lands on different text, edit 1's own target, which the apply
re-words. The semantic review rated four findings blocking, all in the form of
the measurements rather than in the figures, and all repaired here:

- **Plain-list item 0 mis-scoped the fail-open.** The weakest anchor is not
  the span but the citation whose only anchor is a section reference. Item 0
  now says so, with this candidate's own sweep beside the reviews': of the 92
  citations in the two enforced records, a `+1` shift is caught for 54 and
  missed for 38, 20 of them single-line.
- **The record described the apply's output wrongly** — it reported running
  totals where the record said per-file counts. The counts are gone from the
  record entirely now, under *Application*.
- **"At this tip" named no commit.** The figures are stated at `a32cd85`, the
  commit before the line, and the day's run is named as the number to trust.
- **"The enforced 30 is the stable half" was false.** Both series are now
  given per commit under *Re-measured for the apply*. The enforced half
  moves whenever D24 or D25 gains a citation, which is this candidate's own
  writing: the six it gained on this branch are D24's 2 and D25's 4.

Non-blocking round-11 findings, acted on in one case: the round-10 entry said
"two further sites" while naming three, corrected here. Not acted on: the
same entry calls two repaired citations "unanchored" where one was unanchored
and the other silently resolved against a Go file; this commit adds four
report-only failures to this record, which no check enforces (D21); the
direction of a perturbation is now named in item 0 but not in the round-9
entry; and the wrap count stays as it is.

**Round 12**, at `94de08a`, fresh, scoped to the round-11 repairs. Both
reviews reproduced the apply, its per-file output, the 121-citation
before-and-after comparison of cited text, and `make check` on the tip and on
the applied copy. Both rated the same two findings blocking, and the code
review three more:

- **The sweep's figures were each one too high.** The two enforced records
  hold 91 specification citations, not 92; a `+1` shift is caught for 54 and
  missed for 37, 19 of them single-line. This candidate's harness matched
  tokens by position on the line, so it counted a `GOVERNANCE.md` citation
  the check never reads. Both reviews measured 91/54/37 independently.
- **"The check reports a problem only when the anchors it found all fail"
  was false.** It reports a false quote even where the section anchor holds,
  which its own comment states and a test pins, and it catches a blanked
  range before consulting an anchor. Item 0 now says what the check does.
- **The split by shape did not carry the claim** (code). Missing is explained
  by anchor kind, not by line shape: of the 37 missed, 19 are single-line
  with a section anchor only, 13 are spans with a section anchor only, and 5
  are spans that keep a live quote. Repairing the span window alone would
  catch none. Item 0 gives that breakdown.
- **"This commit adds four report-only failures"** was the delta across two
  commits (code); it is five added and one removed since round 10.
- **The two series named no commits** (code), the defect round 11 had just
  repaired one bullet earlier. Both are now given per commit.

Non-blocking round-12 findings, not acted on: "around a hundred lines" came
from the check's own comment and is replaced by the measured range; the
round-11 entry's "these are what it printed one commit ago" was true of the
apply re-run against that tree, and both are moot now that the counts are
cut; and this
record's own report-only failures grow again with item 0's `:650-651`.

Non-blocking round-10 findings, acted on where they were my own wrong
numbers: the sweep row called `rel_dir` "the displayed relative path" where
§8.4 now excludes the `./`; two of this record's citations were unanchored,
so the apply left them stale, and both are file-qualified now; and the
"two further sites" of round 9 are three, one of which uses the word. Not
acted on: the wrap count in the round-9 entry is short by one or two,
depending on whether a heading counts; `filepath.Rel(root, root)` yields
`"."`, so a replacement pointing at the analysis root itself would display
`./.`, which is pre-existing and part 2's.

Non-blocking round-9 findings, acted on in one case: the apply left this
record's own seven spec citations stale, which no check would have caught
(D21); *Application* now says they must be re-pinned with the rest. Not acted on: D25's second direction rests on
`git rev-parse` as the reading of "repository", and a containment reading
would remove that direction and the remedy clause resting on it; two further
sites bear on the repository wording — `spec/depmag_spec.md:794` at `a32cd85` uses it, and
the example outputs at `spec/depmag_spec.md:813` and
`spec/depmag_spec.md:1194` display a relative path for a replaced directory —
which strengthen the survey rather than change it — three sites, not the two
the sentence still counts; "the six sites above" counts `:1866`, which refers to §4.3's
rows rather than using the word itself; the gate item and D24 together mean
D24's repair waits on D25 in schedule though not in ground; the sweep's
legend still defines an "owner" verdict no row now uses; §8.4 uses "canonical
output", which the specification nowhere defines; and five lines are over the
wrap.

Non-blocking round-8 findings, not acted on: `path_withheld: false` sits
beside `path: null` on every displayed directory replacement, which is the one
place the new name misleads; the round-4 and round-6 entries still describe
`outside_analysis_root` and "the analysis root as the boundary" without a
superseded marker; D25 states the cost of the §9.4 reading without measuring
what a repository lookup would cost; and three added lines are over the wrap.
The grounds corrected this round — the derivation restating §8.4's shape rule
rather than §9.4's, the load-error third trigger, `:2074` being a blank line,
and the meaning-versus-extension wording — are in *The owner's final rulings*
and *Decide before part 2*.

Non-blocking round-7 findings, not acted on: D24 is stronger than filed, and
both reviews said so — `spec/depmag_spec.md:2267` at `cc82983` ("In-repository `replace`
targets are displayed as repository-relative paths") is accepted text that the
`..cache` case already breaks, so the repair does not wait on the §9.4
boundary decision; the `Replacement.RelDir` sweep row does not name D24
although the same branch breaks its direction too; D24 states its repair as
the outside test, which reads as inverted against the code's `if`; one
sentence in D24 rests on the round-6 reviews rather than on a run; the
`Application` paragraph is over the wrap; and a symlinked replacement
directory (`./link` pointing outside the root) makes "outside the analysis
root" turn on a lexical-versus-real-path reading even after D24 is repaired,
which ADR-0001 decides the other way for configuration discovery — undecided,
untested, and part 2's to choose.

Non-blocking round-6 findings, not acted on: the sweep row said "the code
records no path outside it" while the row above says the model keeps
`Replacement.Path` — reworded to "canonical output carries no path", which is
what the screen does; the round-4 entry still states "which §9.4 requires"
without a superseded marker; `spec/depmag_spec.md:1866` is a second site
pinning the inside/outside distinction to §9.4, which an owner amending the
boundary would also touch; `internal/collect/replace_test.go`'s three cases
start at `:36`, not `:38`; `model.Replacement`'s `omitempty` tags mean part 2
needs a dedicated emission type rather than marshalling the model; and the
`rel_dir` clause stated only a necessary condition, now "when and only when".

Non-blocking round-5 findings, not acted on: the record's round-4 entry says
deferring to §2.2.2 dropped §10.2's rule, while §2.2's graph-affecting list
already carries the test policy, so naming §10.2 is a precision improvement
rather than a repair; the round-4 entry gives its numbers without naming the
run they came from, and the code review reproduced them from round 3's saved
output; the round-2 entry's superseded wording is not marked as the round-3
entry's is; `declared_go` and `declared_toolchain` are in `effective_context`
but not in §2.2's list, so comparability does not rule them; two record lines
are still over the wrap; no committed fixture produces the out-of-root
replacement shape, and part 2 will need one (`replace x => ../x` from a
module subdirectory produces it with no machine-local path).

Non-blocking round-4 findings, not acted on: `subject` is a third unprojected
package identifier and is named in neither the join's list nor its exclusion;
the sweep row for `Reported.Owners` still states the join in its unbounded
form; "which are not projected" gives only the `--tests=only` half of why
edges and paths are excluded, since under the other modes such a join returns
∅ for a package that is not external; `internal/buildctx/buildctx.go:43-45`
records the opposite identity convention from §8.4's and becomes stale on
apply, and it is not among the four files of the apply.

Non-blocking round-3 findings, not acted on: "does not say which module a
package belongs to" is loose for a module subject's `distinct_packages` and
an entry edge's head, and "no owner sets" sits beside `root_owners_after`;
the identity's `target` and `matched_packages` have no comparability ground
cited, while §14.5 compares results across targets. The missing blank line
before "Not ruled by the owner" (it rendered that paragraph inside the
owner's bullet) was fixed, being the confusion the correction removes.

## Application

One commit over four files: the spec, `DEFECTS.md`,
`PENDING-DECISIONS.md` and this record, which loses its *proposed* framing
and gains the applied wording. §8.4 no longer states a boundary, so applying
it puts no second boundary in the specification: D25 records the one already
there.

### Re-measured for the apply

Taken on the final text, by applying both edits to a copy of the
specification and running the checks against it: edit 1 adds no line; edit 2
is 159 lines with its leading blank; the specification goes from 2,985 to
3,144 lines. Every specification citation below the insert point then names a
line 159 higher, in `DEFECTS.md`, `PENDING-DECISIONS.md` and this record.

The figure to work from is the one taken on the day, not one written here:
apply the text to a copy, re-pin the citations, and run
`go test ./internal/docs/`. It prints the citation count per file and fails
on any that drifted, and it is the check that gates the apply, so it needs
nothing beyond the repository. How many citations move is not recorded here,
because a record that states counts about itself has no fixed point: the
commit that corrects the count changes it. Recorded so the absence is not
re-found as a defect, as MILESTONE-0010 records its own (`MILESTONE-0010.md:#`, "the difference is not re-found as a defect").

**The record's own applied wording.** Four replacements, so the apply is one
commit:

- the status line becomes "**Status:** applied — §8.4 and §8's forward
  reference are in the specification; no code. The review rounds and what
  each cost are under *Review rounds*. Part 2, the implementation, has not
  started.";
- the sentence under it, "`spec/` is read-only to this candidate, so the
  text is proposed here for the owner to apply", becomes "The text below is
  what the owner applied; `spec/depmag_spec.md` §8.4 is authoritative
  wherever the two differ.";
- the heading *Proposed specification text* becomes *Specification text,
  applied by the owner*, and "Two edits." under it becomes "Two edits, both
  applied.";
- edit 1's and edit 2's line references gain "before the apply", since both
  name lines of the specification as it stood.

Two things the check will not tell the owner. Seven citations past `:2183`,
in `PILOT-OBSERVATIONS.md` and `PILOT-REGISTRATION.md`, are not re-pinned by
anything: they already fail the report-only half of that check today, so the
apply makes nothing true become false. And this record is report-only too
(D21), so its own citations drift silently unless they are re-pinned with
the rest. `make check` passes on the applied copy, which needs `git init`
first, because `check-governance` refuses to run outside a repository.

## Plain list

0. **A citation can drift a line without the check catching it, and spans
   are not the main case.** The check reports a problem only when the
   anchors it found all fail. A citation whose only anchor is a section
   reference is checked for nothing narrower than "is that line still in
   that section", which is around a hundred lines; a multi-line span keeps
   its quoted anchor inside a window shifted by one. Measured by shifting
   each citation of the two enforced records up one line in a scratch copy
   and running the check's own `collectProblems`: of 92 citations, 54 are
   caught and 38 are not — 20 of them single-line, 18 spans. The direction
   matters and the figure is for a shift of `+1`; `:650-651` in D25, for
   one, is caught at `-1` and not at `+1`. Both round-11 reviews measured
   the same shape on their own sweeps. It affects any record the check
   enforces, not this change; repairing it belongs to whoever takes up
   `DEFECTS.md` D21.
1. **Build-context names and `target`'s type disagree with §14.4.**
   `buildctx.Context` emits `cgo_enabled`, `effective_toolchain`, omits
   empty `tags` and absent `modfile`; §14.4's observation uses `cgo`,
   `toolchain`, `tags: []`, `modfile: null`. `Result.Target` is a list,
   §14.4's `target` a string. (The workspace member set and `target`'s
   normalization are gating items, above.)
2. **`packages` carries unreachable records.** On `matchednotreachable
   ./cmd/app`, 30 records against 2 reachable packages, 28 of them the
   runtime's standard-library closure (`internal/model/model.go`,
   `TargetIdentity` comment). A §5.1 question, not a shape question.
3. **`ownerless_external_packages` is a count in §4.8 and a list in §8's
   `Attribution`.** The text takes §4.8's count.
4. **MILESTONE-0010 follow-up 5** (`Summary`'s class counts) was expected to
   trigger at step 16. It does not: nothing here gives `Summary` a caller.
5. **Non-blocking round-1 findings.**
   - The harness put `root_still_reachable` and `root_owners_after` into
     the `surface` rows; the "4" in "rows 4-911" is the literal `null` of a
     rootless target; its variant-record count included `.test` mains.
   - The record's own `:N` citations under *Normative sources* have no
     file-qualified antecedent.
   - The §7.1 sentence interprets §7.1 beyond what is needed; once normative
     it could be read as licensing a document showing `LOST` alone.
   - Cross-document joins assume that the same target and context mean the
     same graph; nothing in a document detects an edited tree between runs.
   - A `not_third_party` document carries the §4.8 and assertion figures
     that O4's screen omits; the owner should confirm the uniform envelope.
   - `impact` carries edges and `who` carries paths, so neither is free of
     the graph; part 2 should not reintroduce "not about the graph".
6. **Non-blocking round-2 findings.**
   - "Go's `Main` flag, which decides nothing": `ownership/classify.go:299`
     reads `Main` to pick the `workspace-member` basis. "Decides no class
     (principle 9)" would be exact.
   - §10.3's "`matched_packages` is the stated exception"
     (`spec/depmag_spec.md:2752`) becomes
     incomplete once `packages` is at variant identity; it could be amended
     in the same apply.
   - Load errors: `DEFECTS.md` D22 records that no record carrying `Error` or
     `DepsErrors` reaches an exit-0 run on go1.27.1, and `Diagnostics` was
     empty on all 141 successful runs of the code review. The owner decision
     under *Settled by the owner, recorded here* is therefore about a state that today
     only exits 2.
   - Under `--tests=only`, a `shortest_path` can end outside the projected
     `distinct_packages` (`onlysurvive`, `who --module corp.example/m`), the
     other `OwnershipResult.Assert` invariant projection breaks.
   - `who`'s direct-root note (`internal/report/who.go:326-358`) is not
     among the listed joins; the retained-modules derivation arguably
     restates §4.8, so the views rule reaches it.
   - "Nothing else is emitted" would exclude future `--all-paths` and
     `--packages` data; those flags are refused today.
   - The sweep leaves out `buildctx.Context`/`FileRef` and the
     `Classification`/`ConfigRef` subtypes, all emitted under §8's names or
     the plain list's subkeys.
7. **Standing rules and prose cap** are conventions of the owner's prompts.
   The substitutes applied — a count is written with the set it was taken
   over, and a measured claim names what was run — are confirmed.
