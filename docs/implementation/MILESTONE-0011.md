# MILESTONE-0011 — JSON emission rules

**Date:** 2026-09-19
**Status:** proposed — specification text below, not applied; no code

§13.1 step 16, part 1: §8's emission rules. `spec/` is read-only to this
candidate, so the text is proposed here for the owner to apply.

## Normative sources

- `spec/depmag_spec.md` §8 (`:2001`, "One source of truth per fact"), §8.1,
  §8.2, §8.3 (`:2062`), §4.6's provenance block (`:921-929`), §4.8's fields
  (`:1182-1186`), §8's views (`:1900-1915`) and their reasoning
  (`:1919-1922`, `:1935-1939`), *Empty is stated, not implied*
  (`:1941-1968`), §2.2.2, §3.3-§3.5, §6.4, §7.1 (`:1670`), §7.7, §10.2,
  §10.3, §14.4 (`:2825-2849`), §16 principle 24.
- Line numbers at `cc065f4`. Principles are cited by number.

## Proposed specification text

Insert as a new subsection after §8.3 (after `spec/depmag_spec.md:2062`).
Every name fixed by §4.6, §4.8 or §8's views is used as fixed. The insert
is 116 lines with its leading blank, and it moves every citation below
`:2062`. Measured by inserting it into an export of this record's commit and
running `go test ./internal/docs`: `TestSpecificationCitationsAreTrue`
reports 24 problems, 22 in `DEFECTS.md` and 2 in `PENDING-DECISIONS.md`,
which is the 17 file-qualified and 7 bare `:N` citations past `:2062` that
both reviewers counted.

```markdown
### 8.4 Machine-readable documents

`--json` writes one document, and only when the command exits 0. A run that
exits 2 writes none, so no document holds a partial or unbalanced result.

A document is one envelope and exactly one payload. The envelope carries what
every result carries: `schema_version`, `target`, `effective_context` (§2.2.1,
§7.6), `config` (absent when none was selected, §8), `classification`,
`findings` (§7.7), `matched_packages`, `first_party_modules` (§4.3.1's set, the
modules owning a matched package), `modules`, and §4.8's `ownership_complete`,
`unresolved_local_boundaries` and `ownerless_external_packages`. A module
record carries §4.6's `module`, `class`, `decided_by` and `rules`. The payload
is the command's own, under the key `surface`, `impact` or `who`. A field §8,
§8.1 or §8.2 declares is emitted under the snake_case spelling of its name
unless this specification names it otherwise.

`schema_version` is one integer for the whole document, whatever the command.
It says what shape a document has, not whether two results are comparable:
two documents with the same `schema_version` are still incomparable under
§2.2.2 when a graph-affecting input differs, such as GOOS or an overlay
digest, and under §4.7 when their assertions differ. Comparability is read
from what identifies the result, `target`, `effective_context`,
`matched_packages` and the configuration's `digest`, never from the version.

Every list is emitted, `[]` when empty, except `module.rules` (§8). Package
lists are in canonical package order (§8), module lists in module-path order,
rows by `root`, edges by tail then head, and `shortest_path` in path order.

`modules` is in the envelope because classification is stated module-first.
`packages` is in the `surface` payload only. It is the graph: every package
record the load returned, each with its module and imports, at variant
identity like `matched_packages` and, like the graph, never projected (§10.2).
Every other package identifier in a payload is an underlying package path
(§10.3), which may stand for several variant nodes. An `impact` or `who`
payload carries no package's module and no `owners(p)`. What those screens
read beyond their payload is in the `surface` document of the same target and
context (§8.3): a package's module and variants from `packages`, matched on
`path`, and `owners(p)` as the roots whose `reachable_packages` contain `p`
(§4.8).

The `surface` payload carries `packages` and one row per direct root, in
`root` order (§6.2's ordering and §10.2's "sorted last" order the table):
`root`, `reachable_packages`, `lost_packages`, `retained_by_root`,
`retained_via_local`, `shared`, `affected_modules` and
`fully_removed_modules`, the per-root quantities of §14.4. The `impact`
payload is the same row for the named root, with what the table does not
show: `entry_edges_removed`, each edge `{ from, to }` with its tail in `F0`
(§2.6); `modules`, §3.5's per-module accounting; and §3.3's
`root_still_reachable` and `root_owners_after`.

Under `--tests=only` the reported sets are projected (§10.2): the rows, the
module rows, `unresolved_local_boundaries` and `ownerless_external_packages`.
`ownership_complete` is not; it is judged on everything the target reaches
with its tests.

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
union or a count of lists already present. §5.2's grouping is presentation
and is not emitted.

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

Module paths are the join key between documents: `root`, `module`, the module
lists and a module `subject` are all module paths, and a package `subject`
matches `path` in `packages`. A module path names one module within one
analysis; across documents it can name different versions, and each
document's module record gives its `version`.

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
  packages in the target, and the two can differ: a subject with root owners
  can also be reached along a path that leaves `F0` through a `local` module
  (§4.8, "Too narrow"), and then has `all_paths_root_owned` false beside
  `ownership_complete` true.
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
```

## `report.JSON` and a Result with no payload

`report.JSON` (`internal/report/report.go:159`) encodes a bare
`*collect.Result` and has no caller at `cc065f4` (`grep -rn 'report\.JSON'`
over `internal` and `cmd` finds none). It is replaced, not promoted: `Result`
carries `packages` into every document, holds no payload (an `impact` payload
is one row selected by an operand and a `who` payload is computed from a
subject, after collection), and carries `counts` and `diagnostics`, which no
ruling places. A Result with no payload is never encoded: every command that
exits 0 has exactly one payload, and a subject `impact` or `who` cannot answer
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
own `src/cmd/vendor` tree, whose `main` imports pprof's `driver`, `x/tools`' `unitchecker`, `x/telemetry`, `x/build`,
`x/mod`, `x/arch`, `x/sync` and `x/term` (306 package records, 13 modules, 8
direct roots): envelope 2,648; `packages` 66,314; surface rows 6,970; `surface`
document 75,932; largest `impact` document 4,529, and 70,843 had `packages`
been envelope. Under `--tests=include` on five variant fixtures (`testseeds`,
`testmodes`, `ownedvariant`, `localvariant`, `mixshared`) `packages` is
23,594-24,496 against envelopes of 889-1,472. `packages` would be most of any
`impact` or `who` document; the split is not absurd.

**What an `impact` or `who` document resolves on its own.** Across those
runs (32 matrix targets, five variant fixtures under `include` and `only`, the
scratch target), every package identifier in an `R_X`, `L_X`, `S_X^root` or
`S_X^local` set of `Reported().Impact` was counted: 276 occurrences, 0 at
variant identity, while the same results carry 4-6 variant records each in
`packages` on the variant fixtures. So the question "is this lost package a
test variant" does not arise for a payload: aggregation (§10.3) has already
merged variants, and which variants stand behind a path is in `packages`
only. The module of a listed package is not in an `impact` or `who` document.
A consumer can guess it by longest module-path prefix over `modules`; that
guess was right for all 276, but it is path-shape inference, which §6.4 rejects
for subject kind, so the text above sends the consumer to `packages` instead.

**Ruling 4's disagreement, re-measured.** A binary built from `cc065f4`, in
`internal/collect/testdata/whoincomplete/app`: `depmag surface ./cmd/app`
prints attribution `complete`; `depmag who ./cmd/app corp.example/y` prints
`INCOMPLETE — at least one path to this subject passes through an unresolved
local boundary (example.com/wi/tools)`.

## Rulings wrong or under-determined

One list, as asked. What was done, and what I would do.

1. **Ruling 1's envelope list omits `findings` and does not place §4.8's
   three fields.** §7.7 requires findings in every machine-readable result,
   and §4.8 says machine-readable results carry its fact. Both are in the
   envelope above. Placing §4.8's fields there is also what makes ruling 4
   observable: they sit in the same `who` document as the per-subject pair.
2. **Ruling 1a cites the wrong slice.** The `surface` table renders
   `Reported().Impact` (`internal/report/surface.go`, via
   `internal/collect/reported.go`), aggregated by path and projected under
   `--tests=only`, not `Result.impact` (`collect.go:71-80`), which is at
   variant identity and never projected. §8.3 requires JSON to expose what the
   text reporter consumes, so the rows are the reported ones. The text says
   "underlying package path (§10.3)" to pin that.
3. **Ruling 1a says one `surface` document is one §14.4 observation.** The
   per-root half is carried. Of the target half, `direct_roots` is the row
   count, and `external_packages` and `external_modules` are derivable when
   attribution is complete: the union of the rows' `reachable_packages`, and
   its modules through `packages`. Both reviewers measured it: 44 of 44 runs
   with complete attribution, `--tests=only` included (semantic review), and
   108 of 108 package counts (code review). Under incomplete attribution the
   ownerless packages are only a count, so the figures are not derivable,
   but §14.4 admits no such observation. An earlier revision of this record
   said the figures were not derivable under `--tests=only`; that was wrong.
   The text still claims only "the per-root quantities of §14.4". Whether
   the `surface` payload should carry the target figures anyway, for a
   consumer outside the corpus, is part 2's question.
4. **Ruling 1b's defence does not hold as worded.** "A PackageID is the import
   path at variant identity" is true of `matched_packages` and `packages`, and
   false of every payload set: those are underlying paths, 0 of 276 at variant
   identity (above). And `modules` in the envelope does not resolve a package
   to its module: it lists modules, not membership. The limitation is stated
   in the text with the resolution that works, `packages` of a `surface`
   document.
5. **Ruling 7b's premise.** §7.2's caveat is not printed on `impact`
   (`internal/report/impact.go:49-54` records why), and §7.2 names `REACH` and
   `SHARED` only. The screen's caveat under the module table is about scope:
   `packages_before` and `packages_after` count the target's packages of the
   module, not the root's reach, and `packages_before` is the same for every
   root (under `--tests=only`, the test-only ones). The text says why no document needs a summing caveat (no document
   carries two roots' module rows) and states the scope instead.
6. **Ruling 8: class per reading replaced by module per reading.** The ruling
   says each reading carries its class where §4.3 gives one. That duplicates
   `class` on the module record, which is the owner's third ground for
   deleting E6's class field (PENDING-DECISIONS O4, citing `:2001` and
   principle 24). A package reading carries its module instead, because a
   `who` document has no `packages` to find it from; a module reading's module
   is the subject. `null` is the standard-library case. If the owner prefers
   the class inline for the consumer's convenience, it is one field per
   reading and the principle-24 sentence goes.
7. **The ruling's label.** "O7" in `PENDING-DECISIONS.md` is the domain of
   `owners(p)`; the machine-readable form deferred to step 16 is recorded under
   O4 (*Machine-readable output: the form is undecided*). The shape above
   emits no owner field for a non-external subject, so it takes no side on
   O7. When applied, the O4 paragraph is what records the form as decided.

## Review round

One round, at `8e5e68a`: a code review and a semantic review. Every
measurement in this record reproduced in both. Blocking findings and their
repairs:

- **`packages`' identity** (both reviews). The text said every payload
  identifier is a path, then sent consumers to `packages` for variants. Now
  `packages` is defined: every record the load returned, at variant
  identity, never projected, because it is the graph (§10.2 never projects
  the graph).
- **`--tests=only`** (both reviews). The text now says which envelope and
  payload fields are projected: `ownership_complete` is not, the other two
  §4.8 fields are, as `internal/collect/reported.go` does today. The module
  rows count test-only packages. The `who` owners shape carries the projected
  counts and `test_only`. Projected counts can be 0, which
  `OwnershipResult.Assert` rejects, so part 2 cannot write them into
  `OwnershipResult`; `collect.WhoReport` already keeps them beside it.
- **Empty lists and order** (both reviews). A rule is added: every list is
  emitted, `[]` when empty, except `module.rules`, with an order for each
  kind. `config` is absent when none was selected (§8), and the envelope
  sentence says so.
- **Row order** (both reviews). §6.2's ordering and §10.2's "sorted last"
  are scoped to the table.
- **Views the rule reached but did not name** (code review): §5.2's grouped
  counts and `impact`'s retained-modules block. The views rule is narrowed,
  and §5.2's grouping is named as presentation and not emitted (MILESTONE-0010
  reached the same verdict).
- **Retained modules and §8.3** (semantic review). The text now says §8.3 is
  met across documents and names the joins: module(p) from `packages`, and
  `owners(p)` as the roots whose `reachable_packages` contain `p`.
- **The version does not fix the shape** (semantic review). "This
  specification defines version 1" is removed; the number is assigned when
  the shape is complete. A naming rule is added: a field §8, §8.1 or §8.2
  declares is emitted as the snake_case of its name unless the specification
  names it otherwise. That covers `version`, the §8.1 and §8.2 fields and
  most module-row fields. It does not cover `target`'s type, the
  build-context subkeys or package-record fields §8 does not declare (`id`,
  `for_test`); those stay on the list below.
- **Comparability read from `effective_context` alone** (semantic review).
  It is now read from `target`, `effective_context`, `matched_packages` and
  the configuration's `digest`, citing §4.7 for the assertions.
- **The first-party set** (semantic review). When an assertion matches a
  target-owning module, `decided_by` is `assertion`, and §4.3.1's set cannot
  be recovered from an `impact` or `who` document. The envelope gains
  `first_party_modules`. **This is a new field no ruling named.** It is the
  repair for a CORRECTNESS finding against §4.3.1's "the result records the
  full first-party set", and it is the one repair the owner may prefer to
  make differently.
- **The ruling-4 example was stated as general** (semantic review): "a path
  through a `local` module" is §4.8's too-broad condition, and the two
  fields can both be false. It now reads "can differ" and "a path that leaves
  `F0` through a `local` module".
- **The insert's size** (semantic review): 91 lines was wrong, and so was
  the count of citations moved. Both are re-measured above.

## Found, not acted on

1. **`impact.modules` beside the envelope's `modules`.** §8.1's field name,
   used as fixed, puts two different `modules` keys in one `impact` document:
   module records at the top, per-module accounting under `impact`. A
   rename (`module_impact`, say) is a naming decision outside the eight.
2. **Names the naming rule does not reach:** `packages`' `id` and
   `for_test`, which §8's `Package` does not declare; the key of the `surface`
   rows array; `readings` and `answer`, which the text names.
3. **Build-context field names.** `buildctx.Context` emits `context`,
   `cgo_enabled`, `effective_toolchain`; §14.4's observation uses
   `effective_context`, `cgo`, `toolchain`, and `tags: []` and
   `modfile: null` where the code omits empty values. The text takes
   `effective_context` for the envelope key; the subkeys are not settled.
   §2.2 also lists workspace mode as "go.work in effect, and its module set";
   the code records a bool.
4. **`target` is a list in code, a string in §14.4.** ADR-0003 took one
   TARGET per invocation; `Result.Target` stays `[]string`.
5. **Unplaced quantities:** the stdlib count (§5.1, printed on `surface`),
   `counts` and `diagnostics`, and the target identity cross-check `surface`
   prints. The unclassified `local` bucket (§4.4)
   needs no field: it is the `modules` whose `class` is `local`.
6. **`packages` is not the reachable set.** `Result.Packages` carries every
   record `go list` returned: on `matchednotreachable ./cmd/app`, 30 records
   against 2 reachable packages, 28 of them the runtime's standard-library
   closure (`internal/model/model.go`, `TargetIdentity` comment). A `surface`
   payload carrying it verbatim carries those.
7. **`ownerless_external_packages` is a count in §4.8 and a list in §8's
   `Attribution`.** The text takes §4.8's count.
8. **MILESTONE-0010 follow-up 5** (`Summary`'s class counts) was expected to
   trigger at step 16. It does not: nothing here gives `Summary` a caller.
9. **Standing rules and prose cap.** Neither is recorded in this repository.
   The standing rules applied are the two the records state: a count is
   written with the set it was taken over (MILESTONE-0009), and a measured
   claim names what was run (`ai-governance/roles/implementer.md`). The
   proposed text is 115 lines after the review repairs. If that exceeds the
   cap, the first to cut are the ruling-6 paragraph's last sentence and the
   §7.1 sentence (see 10).
10. **Non-blocking review findings.**
    - The harness put `root_still_reachable` and `root_owners_after` into
      the `surface` rows. The "4" in "rows 4-911" is the literal `null` of a
      rootless target. The "4-6 variant records" count includes `.test`
      mains, which are not variants.
    - The variant-fixture figures are for `testseeds` at `./a` and the other
      four at `./...`.
    - The record's own `:N` citations under *Normative sources* have no
      file-qualified antecedent.
    - The §7.1 sentence interprets §7.1 beyond what is needed. Once normative,
      it could license a future document showing `LOST` alone.
    - `workspace` is a bool in code, while the comparability sentence now
      makes it a consumer contract (see 3).
    - Cross-document joins assume that the same target and context mean the
      same graph. Nothing in a document detects an edited tree between runs.
    - A `not_third_party` document carries the §4.8 and assertion figures
      that O4's screen omits. The owner should confirm the uniform envelope.
    - An `impact` document "is not about the graph", yet it carries edges and
      `who` carries paths. The sentence is gone in the rewrite, but the
      reviewer's point stands for part 2.
