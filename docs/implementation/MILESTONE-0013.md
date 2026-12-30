# MILESTONE-0013 — `--json`: the `impact` and `who` payloads

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-09-26
**Status:** candidate — §13.1 step 16 part 2, third of three. This step closes
part 2; the next step is the owner's to choose.

## Normative sources

- `spec/depmag_spec.md` §8.4 (the two payloads, `spec/depmag_spec.md:2284-2288`
  and `:2337-2378`; the cross-payload rules, `:2247-2260`, `:2263-2277`,
  `:2290-2297`, `:2324-2329`, `:2380-2383`), §8.1, §8.2, §3.3, §3.5, §6.4,
  §10.2, §10.3.
- MILESTONE-0011's field sweep (`ImpactResult`, `ModuleImpact`, `Edge`,
  `WhoReport`, `OwnershipResult`, `OwnerResult`, `SubjectError` tables) and
  MILESTONE-0012's *What step 3 inherits*.
- PENDING-DECISIONS O4 for the `not_third_party` answer.

## Implemented

- `internal/report/document.go`: `ImpactJSON` and `WhoJSON`, built on the
  envelope and `rootRow` step 2 wrote, encoded in full before writing. Each
  payload has its own emission type, as `surface` has: the six result types
  the sweep verdicts (`model.ImpactResult`, `model.ModuleImpact`,
  `model.Edge`, `model.OwnershipResult`, `model.OwnerResult`,
  `reach.SubjectError`) carry no JSON tags, verified at `b34a563`
  (`grep -n 'json:"' internal/model/model.go internal/reach/who.go`), and
  gain none: the brief described the work as tagging them, and step 2's form
  is emission types, which this step follows.
- The `impact` payload is `rootRow` promoted, then `entry_edges_removed`
  (`{from, to}`, by tail then head), `module_impact` (§8.1's five fields, by
  module), `root_still_reachable` and `root_owners_after`. Read off
  `Reported().Impact` for the named root, so the row and the module rows are
  aggregated by path and projected under `--tests=only`, and the edges are
  the reported, path-merged edges, not projected. A subject that is not a
  direct root is `notADirectRoot`'s error, exit 2, no document.
- The `who` payload is one of two shapes under `answer`. `"owners"` carries
  `subject_kind`, `subject`, `distinct_packages` and each owner's
  `subject_packages_reached` from `WhoReport.Packages` and `.Reached` (the
  reported counts, projected under `--tests=only`), `owners` by root with
  `shortest_path`, `requires_all_ownership_paths`, `all_paths_root_owned`
  and `unowned_path_boundaries` from `Complete` and `UnresolvedBoundaries`,
  and `test_only` under `--tests=only` only. `"not_third_party"` carries
  `subject` and `readings`: `{kind: "package", module: M}`, `M` null for a
  standard-library package, then `{kind: "module"}`; nothing else. A reading's
  module is read off `Reported().ModuleOf` by path. An ambiguous or unknown
  subject is `whoSubjectError`'s error, exit 2, no document.
- `cmd/depmag`: the by-name refusal of `--json` on `impact` and `who` is
  removed; each dispatches to its document. The `--json` help text no longer
  says `surface` only.

Nothing else changed: not the text reporters, the analysis, the envelope or
the `surface` payload. `SurfaceJSON`'s write moved into `writeDocument`,
shared by the three, with no change to its bytes: measured with binaries
built from `b34a563` and from the tip, `surface --json` is byte-identical on
`whoincomplete/app ./cmd/app`, `partialmodule ./cmd/app`, `mixedlocal
./cmd/app`, `testmodes --tests=only ./...`, `onlysurvive --tests=include
./app` and `versioned ./cmd/v` (the code review measured ten targets the same
way). `TestImpactAndWhoDocumentsCarryTheSurfaceEnvelopeAndOnePayload`
compares each new document's envelope to the `surface` document's of the
same collection, byte for byte.

## Which readings a `not_third_party` answer names

§8.4 says "one per reading the answer names", and §6.4 says which the answer
names (`spec/depmag_spec.md:1589-1593`): when both readings match and
neither is external, "if the two readings have one class the subject is
answered as a module, as above, and if their classes differ the answer names
each reading with its class". The readings are taken from `reach.SubjectError`
as the screen takes them (`internal/report/who.go`, `notThirdParty`): both,
package first, when `BothReadings` is set, which `resolveSubject` sets only
when the two classes differ; otherwise the one kind the subject resolved to.
So `versioned`'s `corp.example/auth`, first-party as a package and as a
module, carries one reading, the module, which is §6.4's count for that
case. The semantic review of `60b44b5` read the rule the same way and
measured it on `versioned` and on `mixedlocal` under a configuration making
both readings first-party; an earlier draft of this record called the case a
place where the code follows the screen rather than the specification, which
was wrong.

## Fixtures/tests

No new fixture. `internal/report/payloads_test.go`, in document_test.go's
form: one `impact` document per direct root and one `who` document per
reachable external module and package (named by kind) over the render matrix
and eight test-aware collections, plus seven `not_third_party` cases
(`localboundary`, `versioned`, `mixedlocal`) and a standard-library subject
(`testing`, reachable on `testseeds/app ./a` under `--tests=include`).

- Envelope byte-identical to the `surface` document's; exactly one payload.
- Payload, edge, module-row, owner and reading key sets, exact.
- The row equal to the `surface` row for the root; edges, module rows and
  §3.3's facts equal to the reported result; every list `[]` when empty and
  in §8.4's order.
- `entry_edges_removed` beside an empty projected `reachable_packages`
  (`testmodes ./... --tests=only`, `corp.example/x`: 0 packages, 2 edges),
  equal to the `--tests=include` document's edges.
- `packages_before` recomputed from the reported external packages by module
  on every document, and on `partialmodule` `corp.example/y` 2/1/1/false
  under `impact corp.example/a`, where the root's reach holds one of its two.
- `answer` discriminates; the `not_third_party` shape has no `subject_kind`,
  no owners, no count, no condition; `mixedlocal` carries both readings,
  package first, module `example.com/ml`; `testing` carries `module: null`.
- `all_paths_root_owned` false beside `ownership_complete` true on
  `whoincomplete` (`unowned_path_boundaries` `[example.com/wi/tools]`,
  `unresolved_local_boundaries` `[]`), and at least one such document across
  the set.
- `--tests=only`: `onlysurvive` `corp.example/m`, owner `corp.example/r`
  reaching 0 and still listed, `test_only` false, owners, paths and condition
  equal to the `include` document's; `test_only` absent under `include`.
- Determinism; no machine-local path (the existing test now covers all three
  commands' documents); a non-root `impact` subject, an unknown and an
  ambiguous `who` subject write nothing.
- `cmd/depmag/json_test.go`: through `run()`, one document per command on
  exit 0 and none on exit 2, on `partialmodule`. `main_test.go`'s refusal test
  becomes a check that no command reports `--json` unknown.

## Where §8.4, the sweep and the code were compared

- The sweep's `who` table and §8.4 agree on every field. The sweep's
  `RequiresAllOwnershipPaths` row is "emitted" with no name; §8.4's naming
  rule gives `requires_all_ownership_paths`.
- §8.4 (`spec/depmag_spec.md:2345-2346`) and the sweep agree on the two
  renamings; §8.4 (`:2287`) and the sweep's `Modules` row agree on
  `module_impact`.
- Relayed claim 1 (what the sweep contains): verified, the sweep's tables
  from `model.ImpactResult` to `reach.SubjectError`
  (`docs/implementation/MILESTONE-0011.md:488-515`) give every field a
  verdict.
  Relayed claim 2 (no tags): verified as above.
- No disagreement between §8.4 and the sweep, or between either and the
  code, was found.

## Verification

```text
make check: recorded in the candidate report with the tip SHA.
```

## Citations re-pinned

Removing the refusal block shifted `cmd/depmag/main.go` by 14 lines from
its collection call on, and the refusal test's replacement shifted
`cmd/depmag/main_test.go` by 10 from `TestJSONIsDeclaredOnEveryCommand` on.
DEFECTS.md carries fifteen enforced code citations into those two files past
the shift: D17's `main.go` citation, and fourteen `main_test.go` citations,
four under D19 and ten under D6. Each is re-pinned to the same anchor text at
its new line, and `go test ./internal/docs` passes. No other cited file
moved.

## Reviews

A code review and a semantic review of `60b44b5`, both fresh, found nothing
blocking. Both measured the payloads on the fixtures above with their own
binaries; the code review ran 21 mutants of `document.go` and `main.go`
against the tests, of which 20 were killed and one was equivalent
(`root_owners_after` without the sorted copy, which `collect.sortedModules`
already never leaves nil). Non-blocking findings acted on here: this
record's DEFECTS.md section names and its byte-identity ground (above); O4's
sentence; the `shortest_path` comment in `payloads_test.go`, which claimed a
check the code does not make; and a `not_third_party` document under
`--tests=only` (`testing` on `testseeds/app ./a`), which no test built. Not
acted on: `ImpactJSON` does not run §5.2's `splitModules` balance check that
the text screen runs, which can fail only on a duplicate module row and
`moduleRows` emits one row per module; and README.md's "`--json` is refused
as not implemented", which was already stale for `surface` at `b34a563`,
is outside the two payloads and is left for the owner.

## Known follow-ups

- README.md still says `--json` is refused as not implemented (above).
- PENDING-DECISIONS O4's lead paragraph describes the step-10 build; the
  sentence appended there records the chosen form. DEFECTS.md D1 and D6
  describe the same refusal as history, at the step-10 commit, and are left
  as written.
