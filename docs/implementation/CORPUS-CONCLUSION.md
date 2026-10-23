# Corpus conclusion: the core analyzer continues

**Recorded:** 2026-10-23.
**Evidence baseline:** commit `594ae79434f4e3a03a1213c44ef27d42af681cf7`
and its accepted corpus report, [CORPUS-RESULTS.md](CORPUS-RESULTS.md).

This record holds the owner's continuation decision under §14.6 and the
grounds it rests on. It computes nothing and states no figure; every figure
it relies on is in the report's generated blocks.

## Decision

The owner has directed that development of DepMag's core analyzer continue
on the strength of the accepted corpus evidence. The direction was relayed
through the owner's session on 2026-10-23. The wording here is this
record's, not a quotation of the owner.

## Grounds

**Co-ownership.** §14.2 specifies that the band is read off the median
per-repository rate over admitted application repositories with a defined
rate, with that denominator reported beside the figure. Under the report's
combined reading, which is conditional, that statistic falls in the
*common* band. Under its separated reading, the configured and unconfigured
medians also fall in that band. This is an additional observation and not
the band's source. The pooled root-level rate is reported beside the median
and is not read as the band. The figures, their denominators and both
readings are in the report's "Corpus figures" section (its *two-readings*
block) and in the co-ownership row of its "§14.6 continuation criteria"
section.

**Target scoping.** The report also establishes that, in the measured
corpus, target-scoped attribution frequently differs from
repository-aggregate attribution. The test is ADR-0005's: each admitted
target's per-root `reachable_packages` relation is compared with its
repository aggregate's. The scored application repositories include both
single-target and multi-target repositories. The report gives the
proportion under both readings, with its denominator and exclusions, in its
"§14.6 continuation criteria" section, and applies no threshold for
"common" (question 3 under its "Findings" section).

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
