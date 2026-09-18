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
is 91 lines with its leading blank, so it moves every citation below
`:2062`: 17 file-qualified `spec/depmag_spec.md:N` citations in
`DEFECTS.md` and `PENDING-DECISIONS.md` are past it (`grep -o`, bare `:N`
continuations not counted).

```markdown
### 8.4 Machine-readable documents

`--json` writes one document, and only when the command exits 0. A run that
exits 2 writes none, so no document holds a partial or unbalanced result.

A document is one envelope and exactly one payload. The envelope carries what
every result carries: `schema_version`, `target`, `effective_context` (§2.2.1,
§7.6), `config`, `classification`, `findings` (§7.7), `matched_packages`,
`modules`, and §4.8's `ownership_complete`, `unresolved_local_boundaries` and
`ownerless_external_packages`. A module record carries §4.6's `module`,
`class`, `decided_by` and `rules`. The payload is the command's own, under the
key `surface`, `impact` or `who`.

`schema_version` is one integer for the whole document, whatever the command;
this specification defines version 1. It says what shape a document has, not
whether two results are comparable: two documents with the same
`schema_version` are still incomparable under §2.2.2 when a graph-affecting
input differs, such as GOOS or an overlay digest. Comparability is read from
`effective_context`, never from the version.

`modules` is in the envelope because classification is stated module-first.
`packages`, each record with its imports, is in the `surface` payload only: it
is the graph, and an `impact` or `who` document is not about the graph. Every
package identifier in a payload is an underlying package path (§10.3), which
may stand for several variant nodes; only `matched_packages` is at variant
identity. An `impact` or `who` document therefore names packages without their
modules. A consumer that needs a package's module or variants reads `packages`
in a `surface` document of the same target and context, matching on `path`.

The `surface` payload carries `packages` and one row per direct root, in
`root` order: `root`, `reachable_packages`, `lost_packages`,
`retained_by_root`, `retained_via_local`, `shared`, `affected_modules` and
`fully_removed_modules`, the per-root quantities of §14.4. The `impact` payload
is the same row for the named root, with what the table does not show:
`entry_edges_removed`, each edge `{ from, to }` with its tail in `F0` (§2.6);
`modules`, §3.5's per-module accounting; and §3.3's `root_still_reachable` and
`root_owners_after`.

`affected_modules` and `fully_removed_modules` are derived from the per-module
accounting by §3.5's two predicates, presented for the reader rather than
stored twice (§16 principle 24): a consumer recomputing them restates §3.5,
and a wrong restatement fails silently. `SharedPackages()` is not emitted. It
is the union of `retained_by_root` and `retained_via_local`, so it saves no
rule, and a third list beside them invites the addition that `excluded_by_rule`
withholds its sets to prevent. Its count, `shared`, is emitted, because §3.4
names `SHARED` a reported quantity beside `REACH` and `LOST`; each of the three
is emitted as its set or, where its set is not, as its count. A further view is
emitted when deriving it needs a rule, and not when it needs only arithmetic on
lists already present.

`REACH = LOST + SHARED` is not restated. §3.4 requires the producer to assert
it at runtime, and a run that fails the assertion writes no document; restated,
it would ask the consumer to re-verify what the producer has enforced. §7.1 is
a display rule and does not reach a document. `shared` is a quantity §3.4
names; the equation is an assertion about the producer.

A module row's `packages_before` and `packages_after` count the target's
reachable external packages of that module before and after the cut, not the
root's own reach (§3.5). No document carries a caveat against summing them:
only the `impact` payload carries module rows, for one root, so rows of two
roots never share a document.

Module paths are the join key between documents: `root`, `module`, the module
lists and a module `subject` are all module paths, and a package `subject`
matches `path` in `packages`. A module path names one module within one
analysis; across documents it can name different versions, and each
document's module record gives its `version`.

The `who` payload has two shapes, told apart by `answer`, which every `who`
payload carries:

- `"owners"`: an external subject. §8.2's result, with `subject_kind` and
  `subject`. §8.2's `Complete` and `UnresolvedBoundaries` are emitted as
  `all_paths_root_owned` and `unowned_path_boundaries`. They are about paths
  to this subject, while §4.8's `ownership_complete` and
  `unresolved_local_boundaries`, in the same envelope, are about ownerless
  packages in the target, and the two differ: a subject with root owners and
  a path through a `local` module (§4.8, "Too narrow") has
  `all_paths_root_owned` false beside `ownership_complete` true.
- `"not_third_party"`: a reachable subject that is not external (§6.4). It
  carries `subject` and `readings`, one per reading the answer names:
  `{ "kind": "module" }`, or `{ "kind": "package", "module": M }` with `M`
  null for a standard-library package, which belongs to no module. A reading's
  class is its module's `class` in `modules`, not repeated here (§16 principle
  24). It carries no owners, no package count and no removal condition, and no
  zero or empty list in their place (§6.4).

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
a larger real target, a scratch module built from the Go 1.27.1 toolchain's own `src/cmd/vendor` tree, whose `main`
imports pprof's `driver`, `x/tools`' `unitchecker`, `x/telemetry`, `x/build`,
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
3. **Ruling 1a says one `surface` document is one §14.4 observation; the
   per-root half is, the target half is not placed.** §14.4 also records
   `external_packages`, `external_modules` and `direct_roots`. The last is the
   row count. The first two are not derivable under `--tests=only` (projection
   needs `P_runtime`, which no document carries). The text therefore claims
   only "the per-root quantities of §14.4". I would add the reported external
   package and module sets to the `surface` payload in part 2's ruling.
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
   root. The text says why no document needs a summing caveat (no document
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

## Found, not acted on

1. **`impact.modules` beside the envelope's `modules`.** §8.1's field name,
   used as fixed, puts two different `modules` keys in one `impact` document:
   module records at the top, per-module accounting under `impact`. A
   rename (`module_impact`, say) is a naming decision outside the eight.
2. **Field-name rule.** The text names only the fields the rulings need.
   Everything else in §8.1 and §8.2 has no emitted name yet; snake_case of the
   Go name is what `decided_by` and `declared_rules` follow, but §4.6 already
   departs from it (`module`, `class` for `Path`, `Ownership`).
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
   `counts` and `diagnostics`, the target identity cross-check `surface`
   prints, and `who`'s `--tests=only` fields (projected counts, the test-only
   statement, `collect.WhoReport`). The unclassified `local` bucket (§4.4)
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
9. **Standing rules and prose cap.** Neither is recorded in this repository,
   and the session's memory directory was not readable from the sandbox. The
   standing rules applied are the two the records state: a count is written
   with the set it was taken over (MILESTONE-0009), and a measured claim names
   what was run (`ai-governance/roles/implementer.md`). The proposed text is 89
   lines; if that exceeds the cap, the paragraph on further views and the
   ruling-6 paragraph's last sentence are the first to cut.
