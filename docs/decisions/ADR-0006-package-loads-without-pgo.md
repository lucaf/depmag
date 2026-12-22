# ADR-0006 — Package loads disable profile-guided optimization

**Status:** Accepted
**Date:** 2026-10-28; **Amended:** 2026-12-20 — ten of D43's other entries are refused (the owner's rulings on DEFECTS.md D43; the section "Amendment — ten of D43's other entries are refused"); **Amended:** 2026-12-22 — a run that exits 0 reports the override (ADR-0014; the section "Amended by ADR-0014")

## Decision question

A main package can carry a `default.pgo`. Under the Go command's default,
`-pgo=auto`, the package loads then return records that do not stand for
source packages of their own:

- When the target matches two or more packages, Go lists a copy of each
  package a profiled main reaches. The copy's ID is suffixed with that
  main, and its `ForTest` is empty.
- In a test load, Go also copies the dependencies of a profiled main's test
  binary. These copies are suffixed with the main's test binary, and their
  `ForTest` names the main.
- When a profiled main with tests is the whole target, the runtime load is
  unchanged, but these test-load copies appear and replace the plain records.

DepMag counts the first kind as distinct packages. It reports the second
kind as test variants. It loses records when a copy's ID collides with a
genuine record (DEFECTS.md D52).

Should DepMag analyse the graph the Go command lists under profile-guided
optimization, or the one it lists with profile-guided optimization off?

## Context

- §9 lists the commands that load the graph. Neither the spec nor any ADR
  mentions profile-guided optimization.
- An inherited `-pgo` reaches DepMag through the environment's `GOFLAGS`, a
  `GOENV` file or `$GOROOT/go.env`.
- DepMag's existing `GOFLAGS` validation refuses some entries outright, any
  entry containing a quote among them (D45). It drops entries outside its
  preserved allowlist, `-pgo` included (D43, where `-pgo`'s class was left
  provisional on D52).
- DepMag sets a non-empty `GOFLAGS` on its package loads, `go list -m` and
  directive reads. A value persisted in a `GOENV` file or `$GOROOT/go.env`
  therefore does not reach those commands. `go env -json`, which observes
  the inherited context, does see it.

## Minimal counterexample

```text
cmd/direct (default.pgo) -> x, f     cmd/reentry -> x     x -> f -> y -> z
target ./cmd/direct ./cmd/reentry, --tests=exclude
without the profile:                 x {x}/{x}/∅          y {y,z}/{y,z}/∅
with an empty profile, at a8d84c2:   x REACH = LOST = {x, x [cmd/direct], y, z}
```

## Decision

1. DepMag's package loads, `go list -deps -json` and
   `go list -deps -test -json`, pass `-pgo=off` as a separate command-line
   argument. This covers every load a mode runs, both loads of
   `--tests=only` included, and the per-pattern probe of an unresolved
   target.
2. `go env`, `go mod edit`, `go work edit` and `go list -m` load no packages
   and receive no `-pgo` argument.
3. Test loading still follows the selected test policy. Genuine test
   variants are unchanged.
4. An inherited `-pgo` is handled in this order:
   - DepMag's existing `GOFLAGS` validation runs first, unchanged. It may
     refuse the entry. An entry containing a quote, single or double, is
     refused with exit 2, a `-pgo` entry as any other, even where the Go
     command accepts the spelling. The Go command treats a quote as quoting
     only at the start of an entry (measured on go1.27.1): `'-pgo=<path>'`
     can carry a profile path containing a space, while in `-pgo="<path>"`
     the quotes are part of the value and a space splits the entry. This
     decision does not add support for quoted profile paths.
   - An admitted `-pgo` entry is dropped from the `GOFLAGS` DepMag passes on.
     That includes a bare `-pgo` with no value. DepMag admits and drops it,
     although the Go command itself rejects it ("flag needs an argument").
     No missing-value policy is added for this flag.
   - The package load uses the command-line `-pgo=off`.
5. This is an explicit exception to §16 principle 26 for `-pgo` only. An
   inherited `-pgo` is graph-affecting to the Go command, DepMag overrides
   it, and the override is not reported. It is not called non-graph-affecting,
   and §2.2.1's "preserved and passed through" rule does not apply to it.
   D43's other entries stay open.
6. No profile selection is recorded in `effective_context` (see below).
7. `packages`, `matched_packages`, `schema_version` 1 and the identity and
   comparability rules are unchanged.

## Recording, and its scope

The argument: the setting is fixed by the product rather than selected per
invocation. Within this policy, PGO selection cannot vary between
invocations, so it cannot distinguish their effective contexts.

§2.2.2 makes two results comparable *only* when every graph-affecting input
matches. That is a necessary condition. A key whose value is the same in
every result under the policy adds no case where that condition fails. An
inherited profile selection is validated, and one containing a quote ends
the run, but an admitted one does not shape the graph, so recording it
would describe an input that did not shape the result.

The argument holds only between results produced under this policy. A
result produced before it, with a profile present, analysed the profiled
graph. Measured on pgoreentry: that result and one produced under the policy
have identical §8.4 identity fields (target, `effective_context`,
`matched_packages`, `first_party_modules`, config), and their `lost_packages`
differ. Those identity fields do not tell the two results apart, so §8.4
would permit joining them. Other document contents can: some older results
carry bracketed package IDs, as pgoreentry's does in `packages` and in a
root's reachable and lost sets.
This is the position of any behavioural correction between
DepMag versions, which the identity does not record either.

The archived corpus has 96 documents, all `--tests=exclude` on go1.27.1.
None has a bracketed ID, and no profile was found in the inspected tracked
trees. Historical untracked files are not covered, the Jaeger and Loki
submodules could not be read, and the dropped containerd target 22 has no
archived document.

## Evidence

All measured on darwin/arm64 with go1.26.3, go1.26.8 and go1.27.1. No other
platform or toolchain is claimed.

- **Precedence, direct `go list`.** 216 runs: 192 cells plus 24 reference
  loads.
  - All 96 cells with the command-line `-pgo=off` equal the PGO-disabled
    reference and the profile-free load.
  - Of the 96 cells without it, 36 differ from the reference. These are the
    discriminating cells: the default and inherited `-pgo=auto` in both
    loads, and an inherited `-pgo=<file>` (environment or `GOENV` file) in
    the test load.
  - An explicit file in a runtime load is attached to every package in
    place, so no record field shows it.
- **Results.** The prototype's whole `--json` document with a profile equals
  the one without it. This held on every profile pair measured, in every
  mode, and it equals the baseline's profile-free document. The baseline
  differs on every pair, at least in `packages`.
- **No profile.** Baseline and prototype documents are equal on 21 no-profile
  fixtures, genuine-test counterexamples included.
- **Regression tests,** committed with the change: the Go command's own
  records with and without the profile, per load
  (`TestTheProfileChangesTheGoCommandsRecords`); hand-worked answers
  (`TestAProfileChangesNoAnswer`); whole documents
  (`TestAProfileChangesNoDocument`); every package load's arguments and
  `GOFLAGS`, logged from the Go command's side
  (`TestEveryPackageLoadRunsWithPgoOff`); inherited `-pgo`
  (`TestAnInheritedPgoChangesNoDocument`); and the refusal of an inherited
  `-pgo` containing a quote (`TestAnInheritedPgoContainingAQuoteIsRefused`).

## Toolchains without `-pgo`

The flag does not exist before go1.20 [I, from Go release history; not
measured]. There, every package load fails with a usage error, and under
§9's rule that a failed load is not analysed DepMag exits 2 with no result.
This decision adds no fallback to `-pgo=auto` and no floor on the invoked
toolchain. go1.20, where `-pgo` exists with default `off`, is not measured.

## Alternatives considered

### Merge profile copies into their base (protoQ5, `node` field, schema 2)
Not adopted. It needs a partition rule resting on Go-internal facts, a new
JSON field, a schema version and two refusals. The `dupb` fixture showed it
is not profile-neutral. Superseded draft: `ADR-0006-PROPOSED.md`, SHA-256
`e29a885fbc81f80de3bf559a9c1e2128dad4aebab9f6b429e5c3cca9c0f80f89`, kept
outside the repository.

### Records as nodes with profile metadata (model B)
Not adopted. Answers would change with profile presence.

### Pass an inherited `-pgo` through and record it
DepMag's graph would then vary with an optimisation setting, and the profile
selection would have to be recorded and compared (§2.2.2).

### Refuse an admitted inherited `-pgo`
This would refuse a setting that cannot shape DepMag's graph under this
policy.

## Consequences

### Positive
- Answers no longer depend on whether a profile exists.
- `packages` is again exactly the records analysed.
- No schema, identity or JSON change.

### Negative / tradeoffs
- The inherited-`-pgo` override is a stated exception to principle 26.
- The failed-load diagnostic names `go list -pgo=off …`.
- Results produced before and after this decision can have identical §8.4
  identity fields while reporting different answers, as measured for the
  profiled pgoreentry case. Other document contents can distinguish them.

### Compatibility / migration
Without a profile, results are unchanged on the measured toolchains. With a
profile, results change to the profile-free answer.

## Specification impact

- §9: the two package-loading command lines gain `-pgo=off`, in place.
- §16 principle 26: the scoped exception, added after the principle's two
  existing lines.

## Required fixtures

Committed profile-free under `internal/collect/testdata/`, each given an
empty `default.pgo` in a copy by the test: pgovariant, pgoshared, pgostd,
pgotests, pgoreentry, pgotestre (also with `./cmd/direct`, a single profiled
main with tests), pgodup (the reviews' dupb, with `./cmd/m ./cmd/other` and
`./cmd/m`) and pgowork (n1a, a workspace).

Measured during review and not committed: pgotestinv, pgotestvend,
pgotestlib, pmt, pgostill, pgotestsub, repl, n1b and xre2.

Also required, and committed: genuine-test variants asserted in both arms,
and witnesses of every acquisition route covering both argv and `GOFLAGS`.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.

## Amendment — ten of D43's other entries are refused

On the owner's rulings of 2026-12-20 on DEFECTS.md D43. *Context* says that
DepMag's `GOFLAGS` validation drops entries outside its preserved allowlist,
and Decision 5 says that D43's other entries stay open. Both are read with
this amendment: `-race`, `-msan`, `-asan`, `-compiler`, `-cover`,
`-coverpkg`, `-covermode`, `-buildmode`, `-ldflags` and `-linkshared` are
refused with exit 2 at any value, after `GOFLAGS` validation and §2.2.1's
conflicts and before any package is loaded, as §2.2.1 states in the commit
that applies this text. `-pgo` is not one of them, and what this record
decides for `-pgo` is unchanged: an admitted `-pgo` entry is still dropped
and overridden, and beside one of the ten the run is refused for that
entry. Every other entry outside the allowlist is still dropped, and its
class stays open.

## Amended by ADR-0014

Decision 5 says that the override of an inherited `-pgo` "is not reported".
That no longer holds for a run that exits 0: §2.2.1's warning names `-pgo`,
at any value, and says that DepMag always loads packages with its own `-pgo=off`.
The rest of the decision is unchanged: every package load passes
`-pgo=off`, an admitted `-pgo` entry is dropped, no profile selection is
recorded, and no document changes.
