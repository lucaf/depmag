# ADR-0002 — Classification contract

**Status:** Accepted
**Date:** 2026-08-27
**Accepted:** 2026-08-27, by explicit human instruction
**Supersedes:** the provisional singular classification provenance of ADR-0001

Narrow by design. The three ownership classes and their defaults are normative
in §4.3 and are not reopened. What is undecided is the *contract* around them:
when graph-dependent validation runs, what it treats as fatal, and how a
classification records why it happened.

## Decision question

1. When does validation that needs the graph run, and against which graph?
2. Which findings are fatal, and which are recorded?
3. Which transitions may an assertion make, and what happens to one that changes nothing?
4. What is the complete `DecidedBy` enum, including the `local` defaults?
5. What is the exact relation between `declared_rules` and `applied_rules`?
6. Is provenance carried per module, or in a registry — one, not both.
7. What is produced when a configuration is invalid?
8. With plural provenance, what does "how much this assertion excluded" mean?

## Context

MILESTONE-0002 established which file speaks. Nothing yet makes it mean
anything: `declared_rules` is recorded, no module is classified, and no rule is
matched against anything.

§4.6 already states that four things are configuration errors. Two of them can
only be judged against a graph, and the graph they are judged against is
target-scoped (§2.1). That interaction has a consequence §4.6 did not consider.

## Minimal counterexample or motivating case

A multi-binary module — the shape DepMag exists to distinguish — with one
configuration, which is what discovery selects for every target in it:

```text
example.com/app
  .depmag.json      first_party: ["corp.example/tools/*"]
  cmd/server/       reaches grpc, otel; never reaches corp.example/tools
  cmd/tools/        reaches corp.example/tools
```

`depmag surface ./cmd/tools` — the pattern matches. Correct.

`depmag surface ./cmd/server` — the pattern matches nothing in this target's
graph. Under §4.6 as accepted, that is a configuration error and the analysis
exits 2.

So a configuration that is correct for the repository is fatal for most of its
targets. The two accepted rules — one configuration per module, zero-match is
an error — cannot both hold for a multi-binary module. A configuration would
have to be written per target, which discovery has no way to select.

§4.6's stated worry is right: *a stale assertion that silently stops matching
would quietly return code to the external surface, with no signal either way*.
The worry is about **silence**, and the instrument chosen for it was rejection.
A recorded unmatched rule is also a signal, and it is one that does not make a
shared configuration unusable.

## Decision

### 1. When validation runs

After discovery, against the **target-scoped** graph, before any module is
classified. Not against a repository-wide module set: a rule's effect is a
property of the analysis, and judging it against modules this target does not
reach would report on a program nobody asked about.

### 2. What is fatal, and what is recorded

**Fatal, exit 2:**

```text
a module matched by patterns of both classes
a target-owning module asserted external          (decision 3)
```

Irreconcilable, for two different reasons. The first is **ambiguous**: two
contradictory instructions for one module, and no precedence rule to break the
tie, which §2.2.1 refuses to invent. The second is unambiguous and **false** —
one instruction, denying a fact of this analysis. Neither is resolvable by
choosing, so both stop the run.

**Recorded, not fatal:**

```text
a declared rule matching no module in this target's graph
distinct rules of the same class matching one module
```

Neither is ambiguous. The first is inert here and may be meaningful in another
target of the same module; the second produces one unambiguous answer twice. A
broad `corp.example/*` beside a specific `corp.example/auth` is a reasonable
way to write a configuration, not a defect.

**The four cases §4.6 lists are not one category.** They separate by *what*
decides them and *when*, and the separation is what the change turns on:

| Case | Decided by | When | Outcome |
|---|---|---|---|
| the same pattern text twice, in one class or across both | the file alone | discovery | exit 2, unchanged |
| a malformed pattern | the file alone | discovery | exit 2, unchanged |
| distinct same-class patterns matching one module | the graph | classification | recorded, **was** exit 2 |
| a pattern matching no module in this target | the graph | classification | recorded, **was** exit 2 |
| a module matched by patterns of both classes | the graph | classification | exit 2, unchanged |
| a target-owning module asserted external | the graph | classification | exit 2, **new** |

Only the two middle rows change, and both are the graph-dependent ones the
motivating case breaks. The file-alone cases are already enforced at discovery
and stay exactly as they are.

### 3. Transitions, and assertions that change nothing

An assertion may move a module out of `local`, and may move a
version-resolved module to `first-party` — the private-proxy case §4.3 exists
for. It may not contradict a fact:

| From | To | Outcome |
|---|---|---|
| `local` | `first-party` or `external` | applied |
| `external` (version-resolved) | `first-party` | applied; §4.3 |
| `external` (version-resolved) | `external` | applied, changes nothing |
| `first-party` (target-owning) | `first-party` | applied, changes nothing |
| `first-party` (target-owning) | `external` | **exit 2** |

The last is fatal, though not for the both-classes reason: nothing is ambiguous
here. The module owns packages this target matched, and the assertion denies
that fact. It is a contradiction, not a preference.

An assertion whose outcome equals the default is recorded and applied: it
matched, so it appears in the module's `Rules`, and it simply changes nothing.
A rule inert in one target may decide in another, which is why it is not an
error.

### 4. `DecidedBy` is complete

Every module carries exactly one:

```text
target             owns at least one package matched by the target
version            resolved at a version
assertion          an ownership rule decided it
workspace-member   a go.work member owning no matched package
replace-local      resolves to a directory through replace
```

Five values cover every classification basis in §4.3, so no module is
classified without a stated reason. The two `replace` rows share one value:
the inside/outside distinction is a display concern (§9.4) and does not split
the enum.

**An admitted assertion sets `DecidedBy`, even when it changes nothing.**

```text
if at least one admitted assertion matches the module:
    DecidedBy = assertion
    Rules     = every matched same-class assertion, in canonical rule order
                including when the resulting class equals the default
otherwise:
    DecidedBy = the default, by the order below
    Rules     = absent
```

Without this the two "applied, changes nothing" rows leave it open whether the
module keeps `version` or `target`, or takes `assertion`. It takes `assertion`.
`DecidedBy` answers *why is this module classified this way*, and once a person
has written a rule that matches it, that rule is the reason; the default merely
agreed. It also preserves the invariant that `Rules` is non-empty exactly when
`DecidedBy` is `assertion`.

**Defaults are ordered, because a module can satisfy several rows.** A module
resolved at a version and carrying a local `replace` satisfies two:

```text
target > replace-local > version > workspace-member
```

`target` first: owning a matched package is a fact about this analysis, not an
inference. `replace-local` before `version`: the replacement is what actually
supplies the code, so classifying by the version would describe a module the
build does not use. `workspace-member` last: a member owning matched packages
is `target`, so this value applies only to one owning none.

The default is decided first, then an admitted assertion may move it. No module
can end with an empty `DecidedBy`.

`Rules` is present **only** when `DecidedBy` is `assertion`, and is **plural**.
A default carries none, and an empty list is not one.

Plural because `corp.example/*` and `corp.example/auth` can both match one
module, and both are true. Singular attribution would need a rule for choosing
between them — most-specific, or longest-prefix — and that is a precedence
rule. ADR-0001 refused to invent precedence between configurations for the same
reason §2.2.1 refuses it for graph-affecting inputs, and an ownership assertion
changes reported surface just as surely.

The cost is that "which rule decided" has no single answer. That is the
accurate answer: two rules did. Provenance exists to audit a surface reduction,
and naming every rule that claims a module audits it better than naming one
chosen by a tiebreak nobody wrote down.

### 5. `declared_rules` and `applied_rules`

`declared_rules` is what the file states, in canonical rule order (below).

`applied_rules` is a **derived view**, not a stored field: the declared rules
that decided at least one module, filtered from `declared_rules` and therefore
still in canonical rule order. It is derivable from per-module provenance, and §16
principle 24 requires one source of truth per fact with the views derived.

Each declared rule is in exactly one of two states, and the two partition
`declared_rules` for this target:

```text
applied                matched at least one module in this target's graph
unmatched_for_target   matched none
```

Two, not three, because attribution is plural: a rule that matches a module is
applied to it, whether or not another rule matches it too. A rule applied to
one module and overlapping on another is `applied`; there is no state in which
a matching rule fails to apply.

Overlap is still worth reporting, and is reported as a finding about a module
rather than a state of a rule:

```text
overlapping   { module, rules[] }  more than one same-class rule matched it
```

Stated on the module it is symmetric and needs no tiebreak. Stated on a rule it
would need one — which rule is "the redundant one" — and that is the precedence
this decision declines to invent.

`applied_rules` is then the declared rules whose state is `applied`.

#### Canonical rule order

"File order" is ambiguous: `ownership` is a JSON object, and the order of its
two keys is not meaningful. The canonical order is fixed instead:

```text
every first_party rule, in the order of its array
then every external rule, in the order of its array
```

`declared_rules`, `applied_rules` and a module's `Rules` all use it, so the
derived views are filters of one sequence rather than three orderings that
could disagree.

#### Shape in the machine-readable result

```text
config.declared_rules          [ { class, pattern } ]   canonical order
classification.applied_rules   [ { class, pattern } ]   filter of the above
findings.unmatched_rules       [ { class, pattern } ]   the complement
findings.overlapping           [ { module, rules[] } ]  by module path
module.decided_by              one of the five values
module.rules                   [ { class, pattern } ]   only when decided_by
                                                        is assertion
```

`declared_rules` stays under `config` because it is a property of the file. The
other two are properties of this analysis, so they do not join it there;
`findings` carries exactly the two recorded problems, which is what the output
rule requires.

#### Empty is stated, not implied

Each classification-related list is omitted only when another field of the same
result already determines that it is empty; lists elsewhere in the model are
untouched by this rule. `module.rules` qualifies — `decided_by` already carries it,
and emitting `[]` beside a `decided_by` of `version` would encode one fact
twice. Nothing plays that role for `declared_rules`, `applied_rules`,
`unmatched_rules` or `overlapping`, so all four are emitted, empty as `[]`.

An absent field is indistinguishable from one this version does not produce;
`[]` is the reassurance principle 22 permits, *checked, and there was nothing*.

`applied_rules` and `unmatched_rules` are derived views over
`declared_rules` and per-module provenance, presented for the reader rather
than stored twice (§16 principle 24).

### 6. Provenance lives on the module

Per module, not in a registry. The question asked is *why is this module
classified this way*, and it is asked module-first; a registry would require a
join to answer it. §4.6's own example is a per-module record.

The registry direction — which modules a rule decided — is derived from the
same data when needed.

### 7. An invalid configuration produces no classification

Validation completes before any module is classified, collects every fatal
finding rather than stopping at the first, reports them in the order below, and
exits 2 with no result.

A partially classified result would be worse than none: it reports a surface
computed under a configuration the tool has already judged unusable.

#### The order, stated rather than called deterministic

```text
1. by module path, ascending
2. within a module, by finding type in this fixed order:
     a. matched by patterns of both classes
     b. target-owning module asserted external
3. within a finding, rules in canonical rule order
```

**One module can produce both.** A target-owning module matched by a
`first_party` rule and an `external` rule satisfies (a), and the same `external`
rule makes it satisfy (b). Both are reported. Suppressing the second because the
first fired would mean fixing one to discover the other, two rounds where the
information for one round already existed.

### 8. What an assertion excluded

Plural provenance turns "how much did this rule remove" into a set question:
two `first_party` patterns can claim one module, so their exclusions overlap.

```text
excluded_by_rule(r) =
    { p : p is a package in this target's graph,
          p belongs to a module matched by r,
          that module's default class is external,
          and its final class is first-party }
```

Only a versioned module was in the external surface to begin with. Promoting a
`local` module removes nothing from it — `local` is already outside the counts
(§4.4) — so the rule is applied and excludes zero. The final-class clause is
true by construction, since a module matched by both classes is fatal; it is
written down so no implementer invents a third case.

The per-rule sets are **inclusive, overlapping and non-additive**. Every rule
claiming a module is credited with it, because choosing one would be the
tiebreak decision 4 refused. Output therefore also carries the **distinct
total** — the union — and says the rows overlap. A per-rule number is not
comparable with a surface count; only the distinct total is.

*Note added by the commit that applies the owner's decision of 2026-12-19 on
DEFECTS.md D14.* §4.6 now states this for the "Ownership assertions" block of
the human-readable output: it always shows the distinct total, and the
statement that the rows overlap is required only where two or more per-rule
rows are shown, a rule that excluded nothing counted.

`applied` and *excluded something* are different predicates. A no-op assertion
on an already-first-party module is applied and excludes nothing, and reporting
it as a broken rule would be wrong.

## Relation to ADR-0001

ADR-0001 recorded `classification.Rule`, singular, while stating that
classification was out of its scope: it was placeholder shape, not a decision
about attribution, and nothing was implemented against it. Decision 4 replaces
it with `Rules`.

**ADR-0001 is not modified.** It stays `Accepted` and keeps its text: it
records what was decided then, and rewriting it would erase the fact that
plural attribution was reached rather than assumed. This ADR is where the
change is recorded; §8 of the specification is where the result is normative.

## Alternatives considered

### A — keep zero-match fatal, require a configuration per target

Rejected: discovery selects one configuration per module root and has no
notion of a per-target one. Adopting this would require reopening ADR-0001.

### B — zero-match fatal, evaluated across every target of the module

Would need every target analysed to judge one, turning a single analysis into a
repository sweep. It also makes a result depend on targets the user did not
name, which §2.1 rejects.

### C — store `applied_rules` alongside per-module provenance

Rejected: two representations of one fact, which principle 24 forbids and which
drift the moment one is updated without the other.

## Consequences

### Positive

- A shared configuration works for every target of its module.
- Fatal is reserved for the undecidable; the merely inert is reported.
- Every classified module states why, from a closed enum.
- One representation of provenance, with the other direction derived.

### Negative / tradeoffs

- A typo in a pattern is now a recorded finding rather than a hard stop. It is
  visible in both output formats, but a caller ignoring output will not notice.
- The applied/unmatched partition is per target, so the same
  configuration reports differently for different targets. That is accurate and
  may still surprise.
- Narrowing §4.6 changes accepted normative text, which is why this is an ADR
  and not an implementation detail.

### Compatibility / migration

Nothing to migrate: no classification exists.

## Specification impact

- **§4.6** — replace the single error list with the full taxonomy, so no case
  is left to inference:

  ```text
  fatal at discovery, a property of the file alone
    the same pattern text twice, within a class or across both
    a malformed pattern

  fatal at classification, a property of the graph
    a module matched by patterns of both classes
    a target-owning module asserted external          (new)

  recorded at classification, a property of the graph
    distinct same-class patterns matching one module  (was fatal)
    a pattern matching no module in this target       (was fatal)
  ```

  with the reason the instrument changed for the last two while the worry did
  not.
- **§4.3** — add the order of the defaults, the transition table, and that a
  target-owning module cannot be asserted external.
- **§8** — `DecidedBy` enum, `Rules` plural and present only for `assertion`, the
  two-state partition of `declared_rules`, provenance on `Module`.
- **§9.1.1** — graph-dependent validation runs after discovery and before
  classification.
- **§7.7** — a new rule: recorded findings appear in both output formats. A
  finding nobody sees is the silence §4.6 was trying to prevent.
- **§4.6** — also `excluded_by_rule`, the non-additivity of the per-rule sets,
  and the distinct total beside them.
- **§8** — also that `workspace-member` and `replace-local` explain why a
  module stayed `local` and decide no ownership, so principle 9 is intact; and
  the emission rule for empty lists.
- **§16 principle 10** — currently reads *conflicting, dead, or malformed rules
  are rejected*. "Dead" no longer is; the principle must say that contradictory
  and malformed rules are rejected while inert ones are reported.
- **§11** — fixtures below.

## Required fixtures

- pattern matching in one target and not another, same configuration → both
  analyses succeed; the second records it unmatched
- module matched by both classes → exit 2
- target-owning module asserted external → exit 2
- version-resolved module asserted first-party → applied
- version-resolved module asserted external → applied, class unchanged,
  `decided_by` becomes `assertion`
- two same-class rules matching one module → both applied, both in the module's
  `Rules`, one `overlapping` finding naming the module and both rules
- the same pattern text twice in one class → still rejected at discovery, not a
  classification finding
- a module both version-resolved and locally replaced → `replace-local`
- a module for each `DecidedBy` value → the enum is exhausted by a real graph
- `Rules` set for `assertion` and absent for every default
- several fatal findings at once → all reported, deterministically ordered,
  one exit
- invalid configuration → no classification in the result at all
- `applied_rules` derived → equals the declared rules present in per-module
  provenance, in canonical rule order
- two overlapping `first_party` rules on one versioned module → both per-rule
  counts include it, the distinct total counts it once and is below their sum
- an assertion on an already-first-party module, and one promoting a `local`
  module → both `applied`, both excluding zero packages
- no findings and no applied rule → the three analysis-level lists present as
  `[]`; a configuration declaring nothing → `declared_rules` present as `[]`

## Implementation notes

Validation and classification are one pass over the target's modules, but the
result is produced only after validation has completed: collecting findings and
classifying in the same loop must not emit a partial result on the first fatal
finding.

`declared_rules` currently carries `omitempty`, which the emission rule
replaces. Dropping the tag is not sufficient: a nil slice marshals to `null`,
not `[]`, so the rule requires the slice to be non-nil as well — `parse` must
return an empty slice rather than nil when a configuration declares nothing.
The same applies to every list the emission rule covers. This is one of the
few places where the Go zero value and the specified output disagree, so it
needs a fixture asserting the bytes, not the length.

`excluded_by_rule` is a set operation and must be computed as one. Counting
per-rule and summing would produce the number the specification says is wrong,
and the two agree whenever no rules overlap — which is the common case, and
therefore the one where the bug survives testing.

## Acceptance

Accepted by explicit human instruction, together with the normative update to
`spec/depmag_spec.md` §4.3, §4.6, §7.7, §8, §9.1.1, §11 and §16 principle 10.
All applied in one commit, so no session sees the decision accepted without the
specification that carries it.

`PENDING-DECISIONS.md` is untouched: this decision was never registered there
as an open item, and O2 remains the only open one. ADR-0001 is untouched, for
the reason stated above.

The same commit carries two changes to live code that this decision makes
false the moment it lands: the `DeclaredRules` comment and the test name, both
of which say *file order*. Neither changes behaviour — the implementation
already produces canonical order — and leaving them would invite
MILESTONE-0003 to implement the text rather than the decision.

The `omitempty` on `declared_rules` is **not** in this commit. It is not a
false statement, it is unimplemented output contract, which is what the whole
of this ADR is until MILESTONE-0003; and changing serialization here would ship
behaviour with no fixture behind it. It is listed below as implementation work.
