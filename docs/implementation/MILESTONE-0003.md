# MILESTONE-0003 — The classification contract

**Date:** 2026-08-27
**Status:** completed
**Record written:** 2026-08-28

Implements ADR-0002, accepted 2026-08-27.

> This record was written after the work, not before it. MILESTONE-0001 and
> -0002 were planned documents that the implementation then followed; this one
> reconstructs what was built, from the commit and the code. It is filed
> because MILESTONE-0002 names MILESTONE-0003 as the other half of its own
> scope, and a numbered milestone that exists in commit messages and nowhere
> else breaks the chain the directory is for. Sections that would have been
> forecasts — *Estimate*, *Risks* — are omitted rather than invented; what
> would have gone in *Risks* is recorded under *Defects the tests found*, where
> it actually happened.

Implemented in `00e13b1`.

## Scope

Apply the classification contract. MILESTONE-0002 located, read and recorded
the ownership configuration as `declared_rules`; nothing consulted it. This
decides every module against the target-scoped graph and reports what that
decision was based on.

The split from MILESTONE-0002 is the one that milestone states: discovery is a
decision about *which file speaks*, classification about *what the file means*.
Building both together would make a failure ambiguous between them.

### Out of scope

No first-party closure, no direct roots, no `surface`, no `impact`, no `who`.
Classification produces the ownership of each module and the provenance of that
decision; what is then computed over the graph belongs to later milestones.

## Normative sources

| Section | What it governs |
|---|---|
| ADR-0002 | when validation runs, fatal vs recorded, admitted transitions, the `DecidedBy` enum, `declared_rules` vs `applied_rules` |
| §4 | ownership classification, including the 4.3 table and the default order |
| §4.6 | configuration format and pattern language |
| §8 | data model and the emission rule |
| §6.1 | exit codes |

## Deliverable

```
internal/ownership/classify.go     420 lines   classification against the graph
internal/model/model.go                        Basis enum, Module.Ownership/DecidedBy/Rules
internal/collect/collect.go                    classification wired into acquisition
```

`Basis` is the closed enum: `target`, `version`, `assertion`,
`workspace-member`, `replace-local`.

## What it decides

The default comes first, in the order `target` > `replace-local` > `version` >
`workspace-member`. An admitted assertion may then move the module, which sets
`DecidedBy` to `assertion`.

`Rules` is non-empty exactly when `DecidedBy` is `assertion`, **including when
the assertion changes nothing**. Once a person has written a rule that matches
a module, that rule is why the module is classified as it is, whether or not
it moved.

A module fitting no row of §4.3 is refused rather than defaulted: choosing a
value there would invent a basis the contract does not define.

Fatal is reserved for the irreconcilable, and the two fatal cases are not
irreconcilable for the same reason — a module matched by both classes is
*ambiguous*, while a target-owning module asserted external is *unambiguous and
false*. Every fatal finding is collected and reported in the accepted order,
and none produces a result: a surface computed under a configuration already
judged unusable is worse than none.

An unmatched rule and a same-class overlap are **recorded, not rejected**. That
is what lets one configuration serve every target of its module. Both findings
reach both output formats — a finding nobody sees would be the silence that
rejection was meant to prevent, with the rejection removed as well.

`applied_rules` is derived from per-module provenance rather than stored beside
it, and the tests check the derivation in both directions.

What an assertion excluded is computed as sets and reported as figures. The
per-rule sets are inclusive and overlap, so **they never sum**; the distinct
union is the only figure comparable with a surface count, and the output says
so.

## Fixtures

Two added, both offline, under `internal/collect/testdata/`:

- **`versioned`** — vendors a real version-resolved module, the only shape that
  can exclude anything at all, and produces positive exclusions through
  `go list`.
- **`classified`** — a workspace with an asserted sibling, an unclaimed member,
  and a rule that matches nothing there.

Every `Basis` value is exercised over a graph `go list` produced rather than
over a constructed `Input`, taking the union across those two and
`matchednotreachable`, plus `versioned` reclassified without its configuration
— the one place `version` is observable, since its own rule moves the module to
`assertion`.

No single graph carries all five, and the reason is structural rather than
incidental: workspace mode never runs in vendor mode here, so a
version-resolved module in a workspace would need the module cache, which the
offline default does not populate.

## Tests

```
internal/ownership/classify_test.go
internal/ownership/contract_test.go
internal/ownership/emission_test.go
internal/collect/classify_test.go
internal/collect/replace_test.go
internal/collect/versioned_test.go
```

Emission is asserted on the bytes. `declared_rules`, `applied_rules`,
`excluded_by_rule`, `unmatched_rules` and `overlapping` are emitted empty as
`[]`; `module.rules` is the only one omitted, because `decided_by` already
carries the fact. `excluded_total` is an object and is always present, zeroes
included. Removing `omitempty` was not sufficient — a nil slice serialises as
`null` — so parse returns an empty slice.

## Defects the tests found

**A module replacement is not a local replacement.** `replace old v1 => new v2`
resolves to the module cache and so reports a directory, and reading "has a
directory" as replace-local took an ordinary versioned dependency out of the
external surface without a word. Verified against a real replacement rather
than assumed: `Replace.Dir` was set to a cache path outside any analysis root.
Version is now the discriminator, canonicalisation drops the cache directory
entirely, and `internal/collect/replace_test.go` holds the regression at the
line where the fact is decided.

**A diagnostic describing a contradiction the file did not contain.** Within
one class a repeated pattern is a duplicate; across the classes it is a
contradiction. Reporting both as *"appears under both first_party and
first_party"* named the wrong fault.

## Specification changes in the same commit

`OwnershipClass` is a string, because the observable contract is the JSON
value; `excluded_by_rule` and `excluded_total` are named, shaped and brought
under the emission rule; the worked example renders what the tool actually
prints rather than a caveat no build produces; and the enum fixture is several
real graphs rather than one.

## Verification

```text
make check:  OK
```
