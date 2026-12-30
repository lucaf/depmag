# MILESTONE-0012 — `--json`: the envelope and the `surface` payload

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-09-25
**Status:** candidate — §13.1 step 16 part 2, second of three. `impact` and
`who` payloads are the third.

## Normative sources

- `spec/depmag_spec.md` §8.4, §8's *Derived views* and *Empty is stated, not
  implied*, §2.2.1, §4.3.1, §4.8's fields (`spec/depmag_spec.md:1206-1210`),
  §7.6, §7.7, §9.4, §10.2, §10.3, §14.4.
- MILESTONE-0011's field sweep, reconciled below.

## Implemented

- `internal/report/document.go`: `SurfaceJSON` builds the document from
  emission types that state §8.4's shape, and encodes it in full before
  writing, so a failure writes nothing. `collect.Result`, `model.Module`,
  `model.Replacement` and `model.Package` are not encoded; the model types
  whose tags are §8's names (`OwnershipRule`, `ConfigSource`,
  `OverlappingMatch`, `ClassificationFindings`) are.
- `report.JSON` is deleted (below).
- `cmd/depmag`: `surface --json` writes the document; `impact --json` and
  `who --json` are refused by name until their payloads exist.
- `collect.Result`'s `json:"context"` renamed `effective_context`, §8.4's
  name. Result is no longer the document; the rename keeps its tag from
  contradicting the specification.
- Fixture `internal/collect/testdata/replacewithheld`: directory
  replacements inside the analysis root, two of them spelled so the go.mod
  text is not the displayed path, and one outside it, for §8.4's two
  directory shapes. Round 5 of MILESTONE-0011 recorded that none existed.
- Fixture `internal/collect/testdata/replacemodule`: a module replacement,
  resolved offline from `vendor/`.

The envelope and payload fields are §8.4's list. The `surface` rows are
`Reported().Impact` (MILESTONE-0011 correction 1), so they are aggregated by
path and projected under `--tests=only`; `packages` is `Result.Packages`,
unprojected.

`effective_context` carries §14.4's `cgo` and `toolchain` and
`buildctx.Context`'s other names, with `tags` and `workspace` as `[]` when
empty and `toolchain`, `declared_go` and `declared_toolchain` `null` without a
value. `target` is `Result.Target`, a list, re-based to the analysis root
(*The owner's rulings*, 1).

## Stopped

`modfile` and `overlay`, two `buildctx.Context` fields, are not emitted, and
stay stopped until DEFECTS.md D31 (`-overlay`) and D32 (`-modfile`) are fixed
(ruling 3). Collection runs `go list` with GOFLAGS replaced by `-mod` and
`-tags` (`ctx.GoFlags()`), so a recorded `-modfile` or `-overlay` is not
applied, and emitted, the fields would name as identity an input the graph did
not have. Both halves are measured, with a binary built from `dcb2681`, in D31
and D32; the `-modfile` half was first reported by the review of `571a4ab`.
The text screen still prints both as in effect, so the two formats differ
there on purpose until D31 and D32 land.

`declared_go` and `declared_toolchain` were stopped in the first repair and
are emitted again under ruling 2 (below).

## The owner's rulings

Seven, on the report at `dcb2681`.

1. **`target` is re-based to the analysis root, from `Match`.** Measured
   before relying on it, go1.27.1, in `replacewithheld/app`: `go list -json`
   reports `Match` `./cmd/app` for `./dep/../cmd/app`, `./cmd/app/`,
   `./cmd//app` and `./cmd/app`, and `./cmd/...` for `./x/../cmd/...`; from a
   workspace member, `../sibling/...` stays `../sibling/...`, relative to the
   working directory. So `renderTarget` takes the `Match` value each pattern
   resolved to, joins a relative one to the working directory, and writes it
   against the analysis root. The typed pattern
   selects its `Match` value through the `cleanPattern` correspondence the
   zero-match check already verifies; a pattern without one is an invariant
   failure. A pattern that is not a filesystem path is kept as typed, as §9.4
   says, not as `Match` cleans it. Everything is read lexically, as the toolchain reads it: the Go
   command is given the working directory as its PWD (`gotool.withPWD`), so
   the root it reports is spelled as that directory is. The first
   implementation resolved symlinks on the two bases instead; its review
   measured a machine-local path in an outside-root `target` and
   `./../elsewhere/app/...` for a symlinked workspace member, both pinned now
   by `TestTargetReadsASymlinkedWorkingDirectoryAsSpelled`. Reading lexically
   is itself an answer to D33's question for `target`, and has its own failing
   shape, recorded in D33 (open item 3). `withPWD` changes nothing for the CLI,
   which already runs where PWD says; for a library caller passing another
   `Options.Dir` it is what keeps the root and the directory in one spelling,
   and there it also makes an absolute replacement written with its real path
   withheld, as the CLI already did (D33). The proposed text below says nothing
   about symbolic links. Four tests on `main` changed their expected target (DEFECTS.md
   D1). The outside-root question stays open, narrowed: `../sib/...` from
   `workoutside/app` records `./sib/...`; only `./../outsider/...`, outside the
   root, carries `..`. Proposed §9.4 text below.
2. **`declared_go`, `declared_toolchain` follow the analysis root's file**:
   `go work edit -json` when a go.work is in effect, `go mod edit -json`
   otherwise. Measured, a scratch workspace with go.work `go 1.25` and
   `toolchain go1.27.1` and members at `go 1.24` and `go 1.23`: from the root
   and from each member, the document writes `1.25` and `go1.27.1`. `go work
   edit -json` reports `Go` and `Toolchain`; a go.work with no `go` line (the
   toolchain accepts one only when no member needs a Go newer than 1.18)
   writes `null`, and the text screen, which printed `go , analysed with`,
   now prints `declares no go version`. Read with the inherited GOFLAGS
   cleared, so a `-modfile` the graph does not use (D32) does not supply
   them. The read is pinned by `TestDeclaredDirectivesAreTheAnalysisRootFiles`,
   its toolchain half against a member declaring its own; the `null` and the
   screen line by `TestUndeclaredDirectivesAreNullAndSaidSo`. A side effect: DEFECTS.md
   D2, "the tool cannot run from a pure workspace root", no longer
   reproduces, since its cause was `go mod edit -json` at such a root; the
   same test runs from one. D2 says two ADR-0003 arguments must then be
   revisited; that is the owner's.
3. **`modfile`, `overlay` stay stopped**; the `-modfile` half is filed as its
   own entry, D32, rather than by widening D31, whose measurement is the
   overlay's. D32 is measured, not relayed.
4. **Subkeys renamed** to §14.4's: `cgo`, `toolchain`.
5. **`path_withheld` and symlinks**: not ruled; filed as D33, beside D25,
   measured.
6. **D15 and D6**: both now say step 16's trigger was overtaken, not fired.
   The records were stale, not §8.4: `packages_reachable` was a struct tag on
   `model.Counts`, never a name the specification declares, and §8.4's views
   rule withholds a count of a list the document carries.
7. **The sweep**: MILESTONE-0011's table gains `invoked` and
   `Context.Workspace`, and its `Context` row states the renamed subkeys and
   the two stopped fields.

### Second rulings

Four, on the report at `5dc13b4`.

1. **No `target` from the filesystem root.** `renderTarget` returns an error
   for any rendering that is absolute or climbs every directory of the
   analysis root, per element, at runtime; `Collect` already propagates its
   error, so both callers exit 2 with no result. The ruling named
   `filepath.IsAbs`; measured first, it is not enough: the shape it is for,
   `./../../../../private/tmp/claude-501/bs/ws/app/...` (binary from
   `5dc13b4`), is relative, and `filepath.IsAbs` reports false. So the check
   is both: absolute, or `..` elements at least as many as the root's
   directories (`climbsToFilesystemRoot`). Neither reading of D33 is decided
   by it: it refuses a rendering from the filesystem root whichever reading
   produced it. It also refuses, for the same reason, an outside-root pattern
   whose only common ancestor with the root is `/`, the part of §9.4's open
   outside-root question an absolute rendering would answer; an outside-root
   pattern that climbs less far still passes. The ruling expected the symlink
   test to pin a shared failure; measured, the symlinked-member case fails
   under neither reading (`./app/...` lexically; `./../elsewhere/app/...`,
   the real-path answer, as the `6410079` binary printed it), so `TestTargetUnderSymlinksIsNeverMachineLocal` pins the
   property both share, no machine-local path in any recorded target, and
   `TestNoTargetIsRecordedFromTheFilesystemRoot` pins the backstop on fixed
   paths. D33 now compares the two readings, and records the half-resolved one as a
   third option worse than both. `filepath.IsAbs` is in fact inert on a
   rendered filesystem target, since `filepath.Rel` never returns an absolute
   path; it is kept as the ruling's check, and the climb condition does the
   work. Edit A now states the refusal (third rulings, 2).
2. **D2** records that ruling 2 closed it as a side effect, and what it says
   must be revisited; ADR-0003 is the owner's own round.
3. **D34** filed: the sanitizer's `/private./cmd/app`, measured here and
   first by the review of `b3a9118`.
4. **The `FileRef` truncation** is in D32, for whoever un-stops the fields.

### Third rulings

Three, on the report at `c521aa9`.

1. **D33 takes the lexical reading**, on the toolchain boundary (argued from
   §9's principle, not its text) and on avoidability. The residual §2.2
   cost was measured before recording it, with a binary from `c521aa9`: it
   reproduces, narrower than a symlink anywhere in one top-level branch. A
   go.work naming its member by absolute path in one spelling, analysed from
   the other, records `./../../real/wsabs/app/...` against `./app/...`; every
   other cross-spelled shape measured is refused by the toolchain. D33
   records it as a standing cost, with the table, which half of its evidence
   is measured and which modelled, and moves to *Fixed* as ruled. The code
   already read lexically; `TestTargetReadsSymlinksLexically` now pins the
   renderings, the standing cost included.
2. **§9.4 states the refusal**: Edit A amended and re-hashed below.
3. **ADR-0003** is the owner's round; nothing done here.

### Proposed §9.4 text

Three edits, two in `spec/depmag_spec.md` §9.4 and one in §2.1, for the owner
to apply.

Edit A replaces the paragraph opening "The same normalization covers
`target`" (`spec/depmag_spec.md:2590`) with:

```text
The same normalization covers `target` (§8.4). A pattern that is not a filesystem path passes through unchanged. A filesystem-path pattern, relative or absolute, is re-based to the analysis root from its canonical form, the form the toolchain reports for it in `Match` (§2.1): that form, a relative one taken with the directory it was typed in, is written as `./` followed by its path relative to the analysis root, cleaned as the toolchain cleans a `./`-prefixed pattern, so the analysis root itself is `.` (§11). Paths are read as spelled, not through symbolic links: patterns the toolchain resolves alike record one `target` wherever they were typed, provided the analysis root and the pattern are spelled through the same resolution of whatever path they share. An absolute pattern never reaches `target`. One question is not settled here: a pattern that resolves outside the analysis root, for which §4.6's withholding is unavailable because `target` is part of result identity (§8.4). Re-basing confines it to patterns outside the root: `../sibling/...` typed from a workspace member is inside it and records `./sibling/...`. The refusal below narrows it further. A pattern whose rendering would climb every directory of the analysis root, and so name its directory from the filesystem root, is refused, exit 2 with no result: a pattern whose only common ancestor with the analysis root is `/` is refused, while a shorter climb such as `./../outsider/...` still renders, and it is that case the open question concerns.
```

Edit B, in the next paragraph, the one opening "A suggested command's target"
(`spec/depmag_spec.md:2592`), replaces "An absolute pattern in `target`, and a
`replace` directory" with:

```text
A filesystem-path pattern in `target`, and a `replace` directory
```

Edit C, in §2.1, adds one line after the paragraph opening "Rejection is
fatal: exit 2, with the diagnostic naming the pattern as a reserved name or
as unanchored" (`spec/depmag_spec.md:113-117`), inside that paragraph, so
that its list of fatal grounds is the whole list:

```text
§9.4 adds a third, applied after resolution and not by the two stages below: a pattern whose `target` would be written from the filesystem root is refused, exit 2, although it is anchored and resolved.
```

Each block is one line. Its sha256, line and newline, from
`awk 'index($0,k)==1{f=1} f&&/^```text$/{getline; print; exit}'
docs/implementation/MILESTONE-0012.md | shasum -a 256` with `k` set to the
block's opening words (`Edit A replaces`, `Edit B, in the next`, `Edit C, in
§2.1`): A `622c3dfd121092c038e144e829c42f7ac1e167bf2417ae2ca0f20238f9e088e9`,
B `b2f6ccf7abae5aec827feaacd966785d221388f2473b3e051ac4661c0fdf6c27`, C
`99bb8c61205fd9374eaab1badb8bac887b0cbe474a9af06203064dc3e5b8f4e6`. Edit A
has been amended four times: to state the refusal (`a503f464…c3392`), to
narrow "Spellings the toolchain resolves alike record one `target`, wherever
they were typed", which D33's standing cost contradicted (`458a80f1…29937`),
and to state the condition the owner gave, the analysis root and the pattern
spelled through the same resolution of whatever they share, which also covers
a pattern beside the root (`6c14dcb5…ba52`); on review of that text, one name
for the directory a relative pattern is taken with, and "An absolute pattern
never reaches `target`" as its own sentence rather than a clause a reader could
take as part of the proviso. Edit C, on the same review, says its ground
applies after resolution and not by the two stages that follow it
(`7589a3d7…f54e` before). `42fab833…638e6` is Edit A's first text. Edits A and B replace a line each and add none; Edit C adds one line,
so every specification citation below it moves by one. The apply patch that
carried the move was kept on the candidate branch and removed by the owner's
apply commit.

## `schema_version`

A constant, 1. Its comment (`SchemaVersion`) carries the sentence: two
documents can carry the same `schema_version` and still be incomparable
results under §2.2.2 — a different GOOS, a different overlay digest — and the
version must not be read as saying otherwise. The overlay digest is not
emitted in this build (*Stopped*), so a document does not show that second
difference; the sentence stands, since §2.2.2 still rules it.

## Why `report.JSON` is replaced, not promoted

A bare `Result` carries `packages`, the whole graph, into every document.
Measured on `571a4ab`'s tree, by a harness deleted after the run
(`json.Marshal` of the envelope, `packages`, the rows and the document,
unindented), on a scratch module: go1.27.1's `src/cmd/vendor` copied as
`vendor/`, its `src/cmd/go.mod` require blocks under `module example.com/tv`,
and a `main` blank-importing `github.com/google/pprof/driver`,
`golang.org/x/arch/x86/x86asm`, `golang.org/x/build/relnote`,
`golang.org/x/mod/modfile`, `golang.org/x/sync/semaphore`,
`golang.org/x/telemetry`, `golang.org/x/term` and
`golang.org/x/tools/go/analysis/unitchecker` (306 package records, 8 direct
roots), target `./cmd/tv`, darwin/arm64. Envelope 2,208 bytes, `packages`
69,981, all `surface` rows 6,480, `surface` document 78,724, envelope plus its
largest row 3,794. The
last is a lower bound on an `impact` document, which step 3 builds.

Relayed from the part-1 candidate, not measured here: on the same module,
`packages` 66,314 against a "largest `impact` document 4,529"
(`docs/implementation/MILESTONE-0011.md:#`, "`packages` 66,314; surface rows 6,970; `surface` document 75,932; largest `impact` document 4,529"). The same harness encoding `Result.Packages` through the
model's `omitempty` tags gives 66,309 on this build. The gap to 69,981 is
net: §8.4's `null` and `[]` fields added, the model's `name` dropped.

## Field sweep, reconciled

MILESTONE-0011's sweep has 69 table rows (counted over its *Field sweep*
tables). Each verdict matches §8.4 as applied, except that
`Context`'s row sends all of it to `effective_context` and four of its
fields are now stopped (above). The sweep never listed `buildctx.Context`'s fields
(its plain list 6). Two fields exist in the types it does list, drawn at
`2127a89`, that it does not:

- `collect.Result.invoked`, added for DEFECTS.md D30: not emitted. It is what
  the user typed and where, for printed commands; `target` is the identity.
- `buildctx.Context.Workspace`, now the members' module paths rather than a
  bool (part-2 gate item 3): emitted under `effective_context.workspace`.

## What step 3 inherits

The envelope carries §4.8's `ownership_complete` and
`unresolved_local_boundaries` under the names fixed at
`spec/depmag_spec.md:1206-1210`: a fact about ownerless packages in the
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
- The same file: `onlyownerless/app` under `include` and `only` and
  `ownedvariant/app` under `include` for the envelope's projection; `tags`
  with `--tags=gated` for a non-empty tag set; a configuration outside the root declaring nothing;
  `versioned` with its target-owning module asserted first-party; an
  absolute replacement path inside a temporary root; the key set of every
  record kind and of every rule, exclusion and overlap entry, and `null`
  against `""`.
- `internal/collect/rebase_test.go`: `target` from `Match`, re-based, over
  equivalent spellings, member directories, a symlinked working directory, an
  outside-root pattern and an import path; no machine-local target under
  symlinks (`TestTargetUnderSymlinksIsNeverMachineLocal`) and the backstop on
  fixed paths (`TestNoTargetIsRecordedFromTheFilesystemRoot`); the declared `go` and `toolchain`
  from the go.work across three working directories, and none recorded for a
  go.work declaring none. `TestUndeclaredDirectivesAreNullAndSaidSo`
  (`internal/report`) pins the `null` and the screen line.
- `cmd/depmag/json_test.go`: one document on exit 0, none on exit 2.
  `cmd/depmag/main_test.go`: `impact` and `who` refuse `--json` by name.
  `replacewithheld` and `replacemodule` join the printed-commands matrix.

## Review round

One round at `2bf3a9f`: semantic, code and fixture reviews, fresh. Blocking
findings and what was done:

- `declared_go` varies with the working directory (semantic): stopped, above.
- `target` emits a value on §9.4's two open questions (semantic): not
  stopped; open item 1, for the owner.
- The envelope's values, its `--tests=only` rules, `null` against `""`, the
  six empty lists, `rel_dir` against the go.mod text, `first_party_modules`
  against `decided_by`, and the module replacement had no test that could fail
  (code, fixture): each now has one, and each reviewer's surviving mutation
  was re-run against it and fails.
- `path_withheld` depends on how the working directory is spelled (fixture):
  older than this change, open item 4.

A fresh review of the repairs at `d803976` rated them resolved and raised one
blocking finding, `modfile` and `overlay` recorded but not applied: stopped,
above. A code and fixture review of the same repairs raised two test gaps,
a non-empty `tags` and the keys of exclusion entries, closed at `571a4ab`. A
fresh review of `d803976..571a4ab` found nothing blocking.

## Open items

1. **`target` outside the analysis root**, §9.4's remaining question, and
   the text of ruling 1 awaiting the owner's apply.
2. **`modfile`, `overlay`** until D31 and D32.
3. **D33**, ruled lexical; its standing cost, a second identity for a
   go.work naming a member by absolute path in the other spelling, stays.
4. **D2**, fixed at `b03d7aa` as a side effect of ruling 2 and moved to
   *Fixed*: ADR-0003's two arguments that assume the workspace root unusable,
   the owner's own round.
5. **`FileRef` digests** are 16 hex characters where `config.digest` is a
   full sha256; recorded in D32, moot while `modfile` and `overlay` are
   stopped.
6. **`collect.Result`'s remaining tags** and the collect tests marshalling it
   no longer describe any output.
7. **`--config` with a relative path** resolves against the analysis root,
   not the working directory (relayed from the repair round's semantic
   review, `internal/ownership/config.go`; not measured here).
8. **D34**, the sanitizer rewriting the root inside a longer path.
