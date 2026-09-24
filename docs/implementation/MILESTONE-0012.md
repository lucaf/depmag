# MILESTONE-0012 — `--json`: the envelope and the `surface` payload

**Date:** 2026-09-25
**Status:** candidate — §13.1 step 16 part 2, second of three. `impact` and
`who` payloads are the third.

## Normative sources

- `spec/depmag_spec.md` §8.4, §8's *Derived views* and *Empty is stated, not
  implied*, §2.2.1, §4.3.1, §4.8's fields (`spec/depmag_spec.md:1182-1186`),
  §7.6, §7.7, §9.4, §10.2, §10.3, §14.4.
- MILESTONE-0011's field sweep, reconciled below.

## Implemented

- `internal/report/document.go`: `SurfaceJSON` builds the document from
  emission types that state §8.4's shape, and encodes it in full before
  writing, so a failure writes nothing. Nothing encodes `collect.Result` or a
  model type.
- `report.JSON` is deleted (below).
- `cmd/depmag`: `surface --json` writes the document; `impact --json` and
  `who --json` are refused by name until their payloads exist.
- `collect.Result`'s `json:"context"` renamed `effective_context`, §8.4's
  name. Result is no longer the document; the rename keeps its tag from
  contradicting the specification.
- Fixture `internal/collect/testdata/replacewithheld`: one directory
  replacement inside the analysis root, one outside it, for §8.4's two
  directory shapes. Round 5 of MILESTONE-0011 recorded that none existed.

The envelope and payload fields are §8.4's list. The `surface` rows are
`Reported().Impact` (MILESTONE-0011 correction 1), so they are aggregated by
path and projected under `--tests=only`; `packages` is `Result.Packages`,
unprojected.

`effective_context` carries `buildctx.Context`'s subkey names, with `tags`
and `workspace` as `[]` when empty and `modfile`, `overlay` and the three
toolchain strings as `null` without a value. `target` is `Result.Target`, a
list, as §9.4 leaves it.

## `schema_version`

A constant, 1. Its comment (`SchemaVersion`) carries the sentence: two
documents can carry the same `schema_version` and still be incomparable
results under §2.2.2 — a different GOOS, a different overlay digest — and the
version must not be read as saying otherwise.

## Why `report.JSON` is replaced, not promoted

A bare `Result` carries `packages`, the whole graph, into every document.
Measured at `bccb5b5` plus this change, by a harness deleted after the run
(`json.Marshal`, unindented), on a scratch module built as MILESTONE-0011
describes, from go1.27.1's `src/cmd/vendor` tree (306 package records, 8
direct roots): envelope 2,285 bytes, `packages` 69,981, all `surface` rows
6,480, `surface` document 78,801, envelope plus its largest row 3,871. The
last is a lower bound on an `impact` document, which step 3 builds.

Relayed from the part-1 candidate, not measured here: on the same module,
`packages` 66,314 against a "largest `impact` document 4,529"
(`docs/implementation/MILESTONE-0011.md:241-242`). The same harness encoding `Result.Packages` through the
model's `omitempty` tags gives 66,309 on this build, so the gap to 69,981 is
§8.4's `null` and `[]` fields.

## Field sweep, reconciled

MILESTONE-0011's sweep has 69 table rows (counted over its *Field sweep*
tables). Each verdict matches §8.4 as applied. Two fields exist in the code
that the sweep, drawn at `2127a89`, does not list:

- `collect.Result.invoked`, added for DEFECTS.md D30: not emitted. It is what
  the user typed and where, for printed commands; `target` is the identity.
- `buildctx.Context.Workspace`, now the members' module paths rather than a
  bool (part-2 gate item 3): emitted under `effective_context.workspace`.

## What step 3 inherits

The envelope carries §4.8's `ownership_complete` and
`unresolved_local_boundaries` under the names fixed at
`spec/depmag_spec.md:1182-1186`: a fact about ownerless packages in the
target. `OwnershipResult`'s `Complete` and `UnresolvedBoundaries` are a
different fact, about paths to one subject, and §8.4 names them
`all_paths_root_owned` and `unowned_path_boundaries`. Step 3's per-subject
fields must not be readable as the envelope's. They disagree on one target,
measured with a binary built from this change in
`internal/collect/testdata/whoincomplete/app`: `surface --json ./cmd/app`
writes `"ownership_complete": true` and `"unresolved_local_boundaries": []`,
while `who ./cmd/app corp.example/y` prints INCOMPLETE.

Also inherited: `rootRow` is the row §8.4 says the `impact` payload repeats
for one root, so step 3 extends it rather than drawing a second one.

## Fixtures/tests

- `internal/report/document_test.go`, over the render matrix plus
  `testmodes ./...` and `testseeds/app ./a` under `include` and `only`, and
  `replacewithheld`: top-level keys; no list `null` and no field omitted;
  canonical order; rows, `external_modules` and §4.8's fields equal to the
  reported view by membership; `packages` unprojected; `first_party_modules`
  against a module first-party by assertion (`versioned`); both directory
  replacement shapes and the module one; variant identity; no machine-local
  path; determinism.
- `cmd/depmag/json_test.go`: one document on exit 0, none on exit 2.
  `cmd/depmag/main_test.go`: `impact` and `who` refuse `--json` by name.
  `replacewithheld` joins the printed-commands matrix.
