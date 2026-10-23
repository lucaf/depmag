# Corpus conclusion: the core analyzer continues

**Recorded:** 2026-10-23.
**Evidence baseline:** the corpus report
[CORPUS-RESULTS.md](CORPUS-RESULTS.md) as it stands at accepted commit
`594ae79434f4e3a03a1213c44ef27d42af681cf7`.

This record holds the owner's continuation decision under §14.6 and the
ground it rests on. It computes nothing and states no figure; every figure
it relies on is in the report's generated blocks.

## Decision

The owner has directed that development of DepMag's core analyzer continue
on the strength of the accepted corpus evidence. The owner regards the
co-ownership band finding below, read from §14.2's prescribed median-based
statistic, as sufficient grounds for that decision. Both were relayed
through the owner's session on 2026-10-23. The wording here is this
record's, not a quotation of the owner.

## Ground: the co-ownership band

§14.2 specifies that the band is read off the median per-repository rate
over admitted application repositories with a defined rate, with that
denominator reported beside the figure. Under the report's
combined reading, which is conditional, that statistic falls in the
*common* band. Under its separated reading, which is also conditional, the
configured and unconfigured medians each fall in that band as well. This is
an additional observation and not the band's source. The pooled root-level
rate is reported beside the median and is not a source for the band. The
figures, their denominators and both readings are in the report's "Corpus
figures" section (its *two-readings* block) and in the co-ownership row of
its "§14.6 continuation criteria" section.

Resting the decision on this finding does not settle whether configured and
unconfigured results may be combined in one figure.

## Additional evidence: target scoping

This measurement is reported as additional evidence. The continuation
decision does not rely on it as a second ground.

The report measures target scoping by comparing admitted application
targets' per-root `reachable_packages` relations with their repository
aggregates' where a comparison can be scored, as ADR-0005 specifies. Its
"§14.6 continuation criteria" section reports the outcomes, the scored
population and the exclusions under both conditional readings. That
population includes both single-target and multi-target repositories. No
threshold for calling this criterion "common" is applied; that remains an
open question under the report's "Findings" section (question 3).

## Limits

- The evidence concerns the registered corpus, the twenty repositories of
  [CORPUS-REGISTRATION.md](CORPUS-REGISTRATION.md) at their pinned
  revisions and registered contexts.
- It does not establish that users make better decisions with DepMag, or
  that they work faster.
- Not every §14.6 continuation criterion was evaluated. The report's
  criteria table names each one that was not and what it lacks. The report
  does not evaluate §14.6's reconsideration conditions A and B either.
- The class C libraries are reported apart from the applications and are
  not among these grounds.

## What stays conditional

- Whether configured and unconfigured repositories may be combined in one
  figure is unresolved (question 1 under the report's "Findings"). This
  decision does not resolve it and does not authorize an unconditional
  combined headline.
- How a verified configuration that declares no rule is grouped under the
  separated reading is unresolved (question 5 there).
- The report's other reporting interpretations remain as conditional as it
  states them.

This decision does not amend the specification or any Accepted ADR. It
selects no statistical reporting method and authorizes no corpus repair. It
does not declare the product complete or ready for a public release.
