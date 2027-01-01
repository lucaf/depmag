# ADR-0005 — The corpus sampling unit for §14.4's sample clause, and §14.6's target-scoping test

**Status:** Accepted; **Amended:** 2027-01-01 by ADR-0018 (the section "Amended by ADR-0018")
**Date:** 2026-10-14
**Accepted:** 2026-10-15

Drafted as Proposed by an agent and accepted by the owner together with the
corresponding normative update to `spec/depmag_spec.md`. This record closes
the registration's §14.4 sample-clause note and resolves O11 and O12 in
`docs/decisions/PENDING-DECISIONS.md`. It fixes the reporting method;
remaining aggregate acquisition and corpus admission gates still apply.

## Decision question

Two questions, decided together because the second reads its denominators
from the first.

- **(a)** How do corpus statistics satisfy §14.4's "Corpus statistics must
  prevent one monorepo from dominating the sample"
  (`spec/depmag_spec.md:3277`)? That covers what one data point is, how a
  repository's rate is formed from its targets, what a repository with no
  roots contributes, how the corpus is stratified, how §14.2's bands are
  read, what sensitivity check accompanies them, and what the corpus's
  counts are called.
- **(b)** What is the operational test for §14.6's "target scoping changes
  attribution" (`spec/depmag_spec.md:3383`), which §14.6 lists and no
  section defines?

## Context

**What the specification says.** §14.2 reports three figures, the "pooled
root-level rate", "per-repository rates" and the "median per-repository
rate" (`spec/depmag_spec.md:3111–3113`), and reads the result against three
bands (`:3120–3123`). §14.3 classifies repositories A–D and gives each class
its own target rule; class B's is to "analyze all buildable `main` packages"
(`:3150`), and class C's targets are "never pooled with application targets
without stratification" (`:3151`). §14.4 fixes "One observation per target"
(`:3242`), admits no confirmatory observation with `ownership_complete ==
false` (§14.4), and closes its admission paragraph with the sample clause.
§14.5 asks, "For multi-target repositories", for target-level and
repository-aggregate surface and their ratio (`:3329`). §14.6 lists seven
continuation criteria.

**The question this decision closed.** The registration's note stated: "The
mechanism is not chosen, and it is not necessarily a weighting formula"
(`docs/implementation/CORPUS-REGISTRATION.md:#`). It separates §14.2's
rate-skew concern, which the median answers, from §14.4's sample concern,
"which the owner's fourth rulings distinguish"
(`docs/implementation/CORPUS-REGISTRATION.md:#`), and lists three narrower
points: a repository whose admitted targets have no roots has no §14.2
ratio; that per-repository sums run over admitted targets is not stated;
and §14.5's aggregate has no specified combination method.

**What the register already records.** A repository's one §14.2 ratio is
formed as the pooled one is, over the sums of its targets' roots. The
decision register records the owner's direction of 2026-09-25 that §14.2
decides this, and, as its own reading rather than a ruling, "the one ratio
of a repository formed the same way as the pooled one"
(`docs/decisions/PENDING-DECISIONS.md:#`). Point 3 below adopts that
reading.

**Where the corpus stands.** The target preflight is closed: forty-eight
patterns across twenty repositories passed it, which the collection record
calls "an eligibility count, not a count of admitted observations or
measured results" (`docs/implementation/CORPUS-COLLECTION.md:#`). No
observation is admitted and no corpus analysis result exists. The method
must be fixed before one does: "The method for each is fixed before any
result is seen" (`docs/implementation/CORPUS-REGISTRATION.md:#`).

### Facts versus policy

| | |
|---|---|
| **Fact, counted** | per-repository pattern counts, from the target table of `docs/implementation/CORPUS-COLLECTION.md`, rows whose disposition is `MATCH` or `MATCH (supplement)` |
| **Fact, counted** | class, composition-row and origin-pool sizes, from the registration's summary table and class headings |
| **Fact, derived** | every figure in the two graphs below, by hand from §2.4, §2.5 and ADR-0004's `R_X` |
| **Policy** | everything under *Decision* |

## Minimal counterexample or motivating case

### Counting targets lets a class rule reweight the sample

Counted from the collection record's target table:

```text
forty-eight preflight-passing patterns over twenty repositories

containerd (class B)               14 of 48 patterns    1 of 20 repositories
containerd, nomad, flannel (B)     21 of 48 patterns    3 of 20 repositories
the eleven single-pattern ones     11 of 48 patterns   11 of 20 repositories
```

Containerd's fourteen are what class B's rule produced over its in-scope
module, not a sampling choice: the registration says "Provisional target
counts are neither quotas nor weights"
(`docs/implementation/CORPUS-REGISTRATION.md:#`). A statistic taken over
targets would give the one repository more weight than eleven others
together.

### Equal root sets and equal package sets, different attribution

Modules `A` and `B` are external; `t` is the target's matched package, and
`u` is a first-party package in another target of the same repository, so
`u` is in the aggregate's `F0` and not in the target's.

```text
A owns a, p        B owns b, q

edges, both loads:   t -> a,  t -> b,  b -> p,  p -> q
aggregate only:      u -> p                      (u in the aggregate's F0)

                     target                 aggregate
roots                {A, B}                 {A, B}
external packages    {a, b, p, q}           {a, b, p, q}
reach(A)             {a}                    {a, p, q}
reach(B)             {b, p, q}              {b, p, q}
owners(p)            {B}                    {A, B}
owners(q)            {B}                    {A, B}
```

The root sets match and the package sets match; `owners(q)` differs. A test
on either set reports no change, and with four external packages in each the
surface ratio `aggregate / target` is 1.

### The difference runs in both directions

A wider `F0` moves the frontier, and ADR-0004's `R_X` does not expand a
package of `F0` (rule 1). Here `g` is first-party, outside the target's
`F0`, and inside the aggregate's.

```text
A owns a           B owns q            g first-party

edges, both loads:   t -> a,  t -> q,  a -> g,  g -> q
aggregate only:      u -> g                      (g in the aggregate's F0)

                     target                 aggregate
roots                {A, B}                 {A, B}
external packages    {a, q}                 {a, q}
reach(A)             {a, q}                 {a}
owners(q)            {A, B}                 {B}
```

The target's relation is not contained in the aggregate's. §2.4 states the
mechanism: "a widened `F0` moves the frontier outward (§2.5)"
(`spec/depmag_spec.md:264–265`), and §2.5 works a path that leaves and
re-enters first-party territory (`:300–310`).

## Decision

Accepted by the owner together with the corresponding update to
`spec/depmag_spec.md`. These seven points and the §14.6 test are the corpus
reporting method.

### 1. Timing

The method is fixed and recorded before any corpus analysis result is
computed or seen and, where it bears on admission, before admission begins.
This restates the registration's own timing (*Context*, above).

### 2. Scope and unit

The clause governs corpus prevalence and continuation claims. For those, the
repository is the sampling unit: one data point per repository whatever its
target count, and only where it retains at least one admitted target.
§14.2's pooled rate, "Σ co-owned roots / Σ total roots"
(`spec/depmag_spec.md:3111`), is still reported, labelled a root-level
figure, and is not the repository-sample headline.

The ground: the sample was designed per repository, one section per
repository recording "Ruling 4's nine items"
(`docs/implementation/CORPUS-REGISTRATION.md:#`); target counts are
neither quotas nor weights, and class B's rule generates targets, so
counting targets would let a class rule reweight the sample (*Minimal
counterexample*, first case).

### 3. The repository rate

A repository's rate is the pooled ratio over that repository's admitted
targets — §14.2's pooled ratio restricted to it — not a mean or median of its
targets' rates.

### 4. Terminology and denominators

The forty-eight are preflight-passing patterns, never "admissible". Admission
is still pending under §14.4: "no confirmatory observation is admitted with"
(`spec/depmag_spec.md:3269–3270`) `ownership_complete == false`. Every
denominator states the admitted count beside the preflight-passing count.

### 5. Zero-root cases

A target reaching no external package has no roots, so its ratio is 0/0. It
remains admissible, `ownership_complete` holding vacuously. It contributes to
neither side of a pooled ratio and has no rate.

A repository all of whose admitted targets have no roots stays listed in the
sample record as admitted, with rate N/A. It is excluded from the rate
median's denominator only — not from the sample record — and is never scored
0%.

### 6. Stratification

The registered distribution, counted from the registration:

```text
class               A 8    B 3    C 2    D 7
composition rows    4, 4, 4, 2, 2, 2, 2
origin pools        landscape 14, awesome-go 6
```

Class C is reported separately: its targets are "never pooled with
application targets without stratification" (`spec/depmag_spec.md:3151`).

Eighteen is the starting count of application repositories, not a
denominator. Every rate and every §14.6 criterion carries its own reported
denominator — the admitted application repositories for which that quantity
is defined — together with the number excluded as undefined. An admitted
repository at N/A is never counted as a negative result.

Small class and composition groups are descriptive only: three repositories
in B, two in C, and four rows of two. The origin pool is bookkeeping for how
the twenty were drawn, not a substantive outcome stratum.

### 7. Bands and sensitivity

§14.2's bands are read off the median per-repository rate over the admitted
application repositories with a defined rate, that denominator reported with
the figure. The pooled root-level figure is reported beside it. A
disagreement between the two that crosses a band boundary is reported as the
finding §14.2 anticipates — "Pooled and median disagreeing is itself a
finding" (`spec/depmag_spec.md:3116`) — and is not resolved in favour of
either.

Sensitivity is leave-one-repository-out within each figure's own eligible
stratum, never across all admitted repositories. Where fewer than four
repositories have the quantity defined, the check reports N/A with the
stratum's size. On the registered distribution that makes class A, class D,
the three rows of four and the
application set eligible, and class B, class C and the four rows of two N/A
by construction.

### §14.6's target-scoping test

**The comparison.** §14.5's own purpose line is the criterion restated:
"This quantifies the error introduced by flat repository-level attribution"
(`spec/depmag_spec.md:3335`). The test compares a target with its
repository's aggregate on the per-root `reachable_packages` relation —
equivalently, on each package's owner set, which §8.4 reads as "`owners(p)`
as the roots whose `reachable_packages` contain `p` (§4.8)"
(`spec/depmag_spec.md:2274–2275`).

**Its inputs are two surface documents.** The rows are already emitted:
the surface payload carries, "under `roots` one row per direct root"
(`spec/depmag_spec.md:2280`), each with its `reachable_packages`. An impact
payload carries no owner sets (§8.4), so the comparison reads the target's
surface document and the aggregate's.

**Neither set is sufficient.** The root set and the external package set can
both be equal while attribution has changed (*Minimal counterexample*,
second case).

**The difference is reported in both directions.** Neither relation extends
the other in general, because a wider closure moves the frontier: in the
second case the aggregate's relation strictly contains the target's, and in
the third the target's strictly contains the aggregate's. The report gives,
per target, the (root, package) pairs present only
in the target and those present only in the aggregate.

**The ratio stays what §14.5 defines.** `aggregate / target` is the surface
ratio and is reported beside the comparison as a surface statistic. It is
not the magnitude of an ownership difference and is not presented as one:
in the second case it is 1 while two owner sets changed. Where a target's
external surface is zero its ratio is N/A; where a repository's aggregate
surface is zero, all its ratios are N/A and it has no §14.5 summary.

**What the aggregate is — the owner's rulings of 2026-10-15.** "Repository
aggregate" had two readings. (a) The union of the repository's registered,
or admitted, target patterns, which the pilot's registration uses: §14.5's
statistic "is computed over the target set this criterion produces"
(`docs/implementation/PILOT-REGISTRATION.md:#`). (b) Every package of its
in-scope modules. They differ in substance: under (b) a first-party package
that is in no registered target's `F0` can enter the aggregate's `F0` and
move the frontier with no second target at all — the fixture review of
2026-10-14 measured this on `internal/collect/testdata/testmodes`, relayed
here. The owner's rulings, recorded under O11 in
`docs/decisions/PENDING-DECISIONS.md` and carried here as given:

1. "Repository aggregate" in §14.5 means every package in the repository's
   registered in-scope modules, under that repository's fixed context —
   reading (b). Where only the root module is in scope, the aggregate is the
   package set `./...` reports there; wildcard-skipped directories are outside
   it. It is a §14.5 diagnostic rather than another admitted corpus
   target, so §14.4's admission gate for registered targets does not reach
   it. That exemption settles nothing about incompleteness: each aggregate's
   ownership status is recorded beside its figures; an aggregate whose own
   ownership is incomplete cannot score the §14.6 comparison; its §14.5
   ratios are `N/A`, excluded from that figure's denominator with the
   exclusion disclosed. This does not change admission of its targets.
   Each aggregate command's coverage against the in-scope set is verified
   before its result is used.
2. No synthetic workspace. The aggregate is not obtained by adding a
   `go.work` the repository does not have: workspace mode is graph-affecting
   — "workspace mode (go.work in effect, and its members' module paths)"
   (`spec/depmag_spec.md:153`) — so a ratio taken that way would mix a
   context change with the scope change §14.5 measures: "This quantifies
   the error introduced by flat repository-level attribution" (`:3335`).
3. No union of separate results. A repository's aggregate surface is
   computed from one closure over the combined package set, never by summing
   per-module analyses. Each run seeds its closure from its own matched
   packages. Separate analyses can use different first-party closures and
   frontiers. Adding their surfaces cannot in general reproduce one
   combined analysis: shared external surface may be counted twice,
   while paths stopped at a local sibling may be missed. The aggregate
   therefore requires one closure over the combined matched packages: "a
   widened `F0` moves the frontier outward (§2.5)"
   (`spec/depmag_spec.md:264–265`). The mechanism clause is the owner's
   correction of 2026-10-15, grounded in "Everything else in the workspace
   is `local` until asserted" (`spec/depmag_spec.md:732`); the explanation
   that follows it is the owner's second correction of the same day,
   grounded in "Only `external` contributes to third-party surface"
   (`spec/depmag_spec.md:239`) and in the traversal of `F0`, which "stops
   at the first edge leaving it, in either direction: an external package,
   or a `local` package whose ownership has not been established"
   (`spec/depmag_spec.md:257–259`). The rule itself is unchanged.
4. Etcd: one aggregate over its three in-scope modules — server, etcdctl and
   etcdutl — under its existing workspace context. No conforming
   single-pattern spelling is established for a set of three of its fourteen
   modules, so the chosen path is a multi-pattern aggregate. D17 still
   blocked that CLI path when this ADR was accepted: "A target made of more
   than one pattern therefore cannot be given to any command"
   (`docs/implementation/DEFECTS.md:#`). This ADR did not repair D17. Its
   `surface` half was later repaired at `0d7d724`. Etcd's per-command
   package coverage passed in the owner's 2026-10-16 run, recorded under
   *Availability* below; no DepMag aggregate analysis is recorded.
5. Cert-manager: under its registered no-workspace contexts no conforming
   repository aggregate is established. An explicit §14.5 exception: its
   target surfaces are reported; its aggregate ratio and its §14.6
   target-scoping comparison are undefined; its exclusion from both
   denominators is disclosed. It is not counted as "unchanged".

Point 1's timing binds these as it binds the rest: they are recorded before
any corpus result is computed or seen.

**Single-target repositories.** §14.5 requires the aggregate only "For
multi-target repositories" (`spec/depmag_spec.md:3329`). The check extends to
single-target application repositories as well, wherever a repository
aggregate can be obtained under the fixed effective context: it is
computable there and says how much flat attribution would overcharge that
one target. This extension is accepted. Under ruling 1 it
has content: a single-target repository's aggregate is its in-scope modules,
not the target itself, so the question reading (a) raised — whether such
repositories enter this criterion's denominator at all, or enter as defined
and unchanged — does not arise. Single-target repositories are not among
the nine O11 lists, and one of them, rook, has a root `go.work` in effect.
Rulings 1 and 2 fix the context any aggregate is taken in as the
repository's own. Rook's `./...` passed the owner's 2026-10-16 package
coverage check under its registered workspace, using a verified disposable
copy as the collection record describes. That establishes package
coverage; no DepMag aggregate analysis is recorded.

**The per-repository boolean.** §14.6 asks whether a criterion remains
"common across real repositories" (`spec/depmag_spec.md:3377`), which needs
a yes or no per repository. A target counts as changed attribution
where the relation differs in either direction — not merely where the sets
differ — and a repository counts where at least one admitted target does.
The alternatives are under *Alternatives considered*.

**The boolean is not the ratio.** The surface ratio above is N/A where the
aggregate's external surface is zero; that convention applies.
The boolean is a separate quantity, and an N/A ratio does not make it N/A.
It compares the target's and the aggregate's per-root relations in both
directions: changed where they differ, unchanged where they are equal,
including where both are empty. That holds only where both relations are
complete. An empty relation can be a genuinely empty external closure or the
trace of an unresolved `local` boundary, and a comparison in which either
side's ownership is incomplete, or the aggregate's `S_X^local` is non-empty,
is unscored, rather than changed or unchanged.

**Availability.** For the multi-pattern repositories the test reads the
same aggregate surface document the ratio needs, so whatever bounds the
ratio's availability bounds the test, with one difference ruling 1 makes:
an aggregate whose own ownership is incomplete cannot score the test, and
its ratios are `N/A`, excluded from their denominator with disclosure.
The single-target extension needs aggregates §14.5 does not. The bounds are recorded under O11
in the decision register. The seven root-module `./...` aggregates passed
the first owner-run package coverage check, on 2026-10-15, recorded in
`docs/implementation/CORPUS-COLLECTION.md`:
all loaded without error, remained in the root module, and included every
preflight-passing target package. The script SHA-256 is
`08e708f497d3f2935c12151eff3f336c5a74781300f0b3990cf91279c4c45258`;
the run archive SHA-256 is
`2b54732d341ec4d7259c55bcfdb3f26a58fe674ba3d74b3b7a0386e4a0e14b83`.
The second owner-run package coverage check, on 2026-10-16, passed for
etcd's three-pattern aggregate and the nine single-target application
repositories' `./...` aggregates. Its archived script SHA-256 is
`5bc147ee2f4bd47ab6e69c375fdf64c6dd3fb24e155c4e911ac5aa0d504bd3e4`;
its run archive SHA-256 is
`e705fa1f6db3a5c2cba5af9a1a97149f372b225213fbb823b40d38c0e6ea26dd`.
The collection record states: "All seventeen application repositories
with conforming aggregates have passed package coverage"
(`docs/implementation/CORPUS-COLLECTION.md:#`).
Both runs are package inventories, not DepMag graph analyses.
Cert-manager's comparison and ratio remain undefined under ruling 5's
exception, its exclusion from both denominators disclosed.
All seventeen coverage results were verified by their commands, not by
the registration's module scope.
Scope establishes which modules are in scope, not what a wildcard lists.
A wildcard can under-cover. The preflight records that "The Windows-only
containerd directory is in the registration's static inventory but not
buildable on Linux" (`docs/implementation/CORPUS-COLLECTION.md:#`): `./...`
skipped `integration/images/volume-ownership/tools`.

## Alternatives considered

### Alternative A — the target as the unit

Pool the forty-eight, or whatever is admitted, as equal observations.
Rejected: containerd would weigh fourteen times a single-target repository,
and class B's three repositories would supply 21 of 48. The weight would
follow §14.3's class rule, not the sample design.

### Alternative B — a repository's rate as the mean or median of its targets' rates

Weights each target of a repository equally inside it, rather than each
root. Rejected for point 3: the decision register's reading of §14.2 forms
the per-repository ratio the way the pooled one is formed (*Context*), and a
mean would leave a zero-root target's 0/0 inside an average. The register
also records two further readings, over distinct root modules, under which
a module that is a root of several targets enters the repository's ratio
once; they are not proposed here either, for the same reading of §14.2.

### Alternative C — score a zero-root repository at 0%

Rejected for point 5: no root means no co-ownership question, not a
negative answer. Scoring it 0% would pull the median towards *rare* on
repositories that say nothing about co-ownership.

### Alternative D — sensitivity across all admitted repositories

Rejected for point 7: drops of repositories outside a figure's stratum
leave the figure unchanged, so the check would report stability it never
tested; and a stratum of three, such as class B, would pass the
four-repository threshold on repositories that are not in it.

### Alternative E — the §14.6 test on root sets or package sets

Rejected: both sets are equal in the second case while `owners(q)` changes.

### Alternative F — the §14.6 test as `aggregate / target ≠ 1`

Rejected: the ratio is 1 in the second case. It measures how much surface a
flat attribution would charge, not whether attribution moved.

### Alternative G — the per-repository boolean, other readings

The adopted rule is "any admitted target's relation differs". Recorded rather
than settled silently:

- **Sets differ.** Counts a target only where its root set or its external
  package set differs from the aggregate's. Cheaper to read, and blind to
  the second and third cases.
- **A threshold.** Counts a target only where some share of its (root,
  package) pairs differs. Needs a number that nothing in §14 supplies, and
  the number would be chosen after seeing how pairs distribute unless chosen
  in advance.
- **Every admitted target, or a majority.** Counts a repository only where
  attribution moves for all or most of its targets. Makes a repository with
  one atypical target count as unchanged, and gives a single-target
  repository the same rule as a fourteen-target one only by accident.

### Alternative H — §14.5's unit as the module

Would let cert-manager's three single-module targets each be their own
aggregate. Rejected as a conforming reading: §14.5 names the repository, so
this is a normative amendment, and it would reach etcd as well. This alternative was not adopted.

## Consequences

### Positive

- One repository cannot dominate a prevalence or continuation claim by its
  target count.
- The co-ownership headline (the median) and the root-level pooled figure
  are both reported, and their disagreement is a finding rather than a
  choice.
- §14.6's target-scoping criterion gets a test that detects the cases sets
  and ratios miss.
- Zero-root repositories are neither scored nor dropped from the record.

### Negative / tradeoffs

- Small strata are descriptive only. Class B and class C carry no
  sensitivity check, and neither do the four composition rows of two.
- A repository whose aggregate cannot be obtained has no target-scoping
  data point. A report states §14.5, and the §14.6 target-scoping reading,
  for the repositories where the aggregate was obtained, names the others,
  and does not claim §14.5 complete. Cert-manager is one of them by ruling
  5. Etcd's command has passed package coverage; its DepMag aggregate
  analysis remains to be run before any surface or comparison is reported.
- This record adopts the per-repository boolean for the target-scoping
  criterion and the denominator rule for every criterion. It does not say
  what share of repositories makes a §14.6 criterion "common"; §14.2's
  bands are written for the co-ownership rate.
- The comparison needs a second surface document per repository, under the
  same effective context.
- Not addressed, and noted by the semantic review: having no direct roots
  does not by itself make a target admissible. §4.8 states
  `ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅`
  (`spec/depmag_spec.md:1236`), and a package is ownerless only where
  "every path to it leaves `F0` through an unresolved `local` module"
  (`spec/depmag_spec.md:1239–1240`); "a `local` module sitting downstream
  of a root is not a boundary" (`spec/depmag_spec.md:1241–1242`). An
  unresolved `local` path alone therefore does not make ownership
  incomplete. In the zero-direct-root case it does: no root exists to own a
  package, so any reachable external package is ownerless,
  `ownership_complete` is false, and §14.4 excludes the target
  (`spec/depmag_spec.md:3269–3270`). Where no external package is
  reachable, `ownership_complete` holds vacuously and the target can be
  admitted, the case point 5 names. Point 5 covers only that case.
- An aggregate whose own `ownership_complete` is false, or whose
  `S_X^local` is non-empty, while the target is admitted. A difference
  between such an aggregate's relation and the target's may reflect an
  attribution gap, a scoping effect, or both. Ruling 1 settles the first
  half for the comparison: an aggregate whose own ownership is incomplete
  cannot score it. Its §14.5 ratios are `N/A`, excluded from their
  denominator with disclosure. No attribution conclusion is drawn from
  the unscored pair differences.
- Nearly every multi-target repository may count as changed: any pair the
  aggregate has and the target lacks sets the boolean, as does any pair the
  target has and the aggregate lacks, and where a repository's targets'
  relations are not all equal, one aggregate cannot equal every one of them.
  Under ruling 1's reading, first-party packages in no target's `F0` can add
  or remove further pairs.
  Whether that is what "target scoping changes attribution" means is part
  of what the owner accepts or refuses.
- §4.3.1 holds that a target spanning two modules is not comparable with one
  spanning a different pair. etcd's targets each match one module and its
  aggregate would match several; the comparison this record defines is
  across exactly that boundary, a tension already present in §14.5.

### Compatibility / migration

No analyzer code changes. The comparison's checker is code outside the
analyzer (*Implementation notes*). No observation exists, so nothing is
re-scored. The pilot is a development set (§14.2) and is not re-reported
under this method.

## Specification impact

The owner updated these specification sections with this acceptance:

- **§14.2, reporting.** The pooled figure labelled root-level and not the
  repository-sample headline; the per-repository rate as the pooled ratio
  over a repository's admitted targets; zero-root targets and repositories
  (N/A, never 0%); bands read off the median over the admitted application
  repositories with a defined rate; leave-one-repository-out sensitivity
  within each figure's stratum, N/A below four.
- **§14.4, the sample clause.** The repository as the sampling unit for
  prevalence and continuation claims, one data point per repository with an
  admitted target; preflight-passing and admitted counts named and reported
  side by side; class C reported separately; small strata descriptive; the
  origin pool not an outcome stratum.
- **§14.6, the criteria.** The operational test for "target scoping changes
  attribution": the per-root `reachable_packages` relation of target and
  aggregate, in both directions; the per-repository boolean; every criterion
  with its own reported denominator and its undefined count.

- **§14.5, the aggregate (O11's rulings).** The aggregate's definition:
  every package in the repository's registered in-scope modules, under that
  repository's fixed context, a §14.5 diagnostic outside §14.4's admission
  gate, with each aggregate's ownership status recorded beside its figures.
  The no-synthetic-workspace rule. The no-union rule: one closure over the
  combined package set, never a sum of per-module analyses. Cert-manager's
  exception: target surfaces reported, aggregate ratio and target-scoping
  comparison undefined, exclusion from both denominators disclosed, never
  counted as unchanged. The incomplete-aggregate rule: such an aggregate
  cannot score the §14.6 comparison, and its §14.5 ratios are `N/A`,
  excluded from their denominator with disclosure.
- **§14.6, the comparison and its availability (O12's ruling).** The
  comparison runs outside the analyzer, by the checker under
  *Implementation notes*; it is available only where an aggregate was
  obtained and scored, and where it is not, the repository is named and
  excluded from the criterion's reported denominator.
- **§11, the matrix.** The row the checker needs: the fixture below, with a
  registered test that runs the checker's entry point on the analyzer's
  own surface documents. §11 requires the matrix green "before any corpus
  measurement" (`spec/depmag_spec.md:2764`). A row asserting only the two
  documents' per-root relations would not test the comparison between
  them; this one does, through the checker.

The single-target extension and the zero-surface N/A rules are in the
normative update. The executable comparison remains outside the analyzer.

## Required fixtures

Whether a fixture is required was put to the fixture review and is recorded
here from it. The candidate put to it was the second case above — equal root
sets and equal external package sets with a differing `owners(q)` —
compared there with the multi-pattern fixture ADR-0003 requires, "two
patterns into different modules; union, deduplicated, ordered"
(`docs/decisions/ADR-0003-matched-packages.md:#`).

*Fixture review, 2026-10-14, relayed:* a fixture was required at acceptance.
The §11 matrix now registers the checker's executable fixtures. They run on
analyzer-produced surface documents and must remain green before any corpus
measurement.

The review found no existing fixture with equal root sets and a differing
relation, and found the second case alone insufficient: it shows one
direction only, its per-root counts change, so a comparison of counts would
pass it, and it has no negative. The minimal shape it measured, with
`depmag surface --json` built from `6dc0400`'s code (the candidate changes
no code):

```text
module example.com/ts (first-party)
A = corp.example/a owns a, a/p        B = corp.example/b owns b, b/q
cmd/t -> a, b         cmd/u -> a, a/p, b, g
g -> b/q              a -> g           b -> a/p, b/q

                    ./cmd/t             ./...  (./cmd/u identical)
roots               {A,B}               {A,B}
external pkgs       {a,a/p,b,b/q}       same
R_A                 {a, b/q}            {a, a/p}
R_B                 {a/p, b, b/q}       same
only in ./cmd/t: (A, b/q)        only in ./...: (A, a/p)
./cmd/u against ./...: no difference
```

Per-root counts are equal on both sides, each direction holds one pair, and
`./cmd/u` is the negative. `internal/collect/testdata/reentry` supplies a
case with different root sets and pairs in both directions, and a second
negative.

**What a §11 row covers, and what it does not.** A §11 row can assert each
surface document's per-root relations — here `R_A` and `R_B` for `./cmd/t`,
`./cmd/u` and the aggregate. It does not, by itself, test the comparison
this record defines between them: the pairs found only on one side, both
directions, and the boolean.

**O12's ruling, 2026-10-15.** The comparison stays outside the analyzer and
is executable: a checker that reads two completed surface documents and
tests the per-root `reachable_packages` relation difference in both
directions. The rows it reads are already emitted, "under `roots` one row
per direct root" (`spec/depmag_spec.md:2280`), and the equivalence is the
spec's, "`owners(p)` as the roots whose `reachable_packages` contain `p`
(§4.8)" (`spec/depmag_spec.md:2274–2275`). **Deadline:** the checker and its
fixtures must exist and pass before this record becomes Accepted, hence
before any corpus result is computed or seen.

The checker's fixtures run its entry point (*Implementation notes*) on
surface documents the analyzer produces from fixture modules, not only its
internal functions. They cover:

- the shape above: per-root counts equal, one pair in each direction, and
  `./cmd/u` against the aggregate as the negative;
- the case that defeats the weaker tests: equal direct-root sets {A, B} and
  equal reachable-package sets {p, q}, with `q` reachable only through `B`
  on one side and through both on the other;
- a comparison not scored because a document's ownership is incomplete;
- the documented invocation, built and run as a corpus report runs it, so
  that each exit status is the process's;
- a comparison not scored with pairs on both sides, which is still not
  scored "changed" and still prints them; and each unscored condition on
  one side only;
- root sets that differ, `internal/collect/testdata/reentry`; package sets
  that differ under one root; and owner sets that differ where every owner
  count is equal;
- a toolchain difference, which is a warning, against graph-affecting
  differences, which are refused; and a configuration on one side only, or
  two different configuration digests, both refused;
- an unscored comparison, by `S_X^local`, whose relations differ; and a
  difference lying wholly under a root only one side has;
- refusals: two documents from different effective contexts, a document
  that is not a `surface` document, a malformed one, and usage errors.

The checker and its fixtures exist and passed before this record was
accepted. The §11 matrix keeps that obligation testable.

## Implementation notes

The reporting method is in force. The comparison reads two
surface documents the product already emits; no analyzer code is proposed.
The registered aggregate package coverage checks have passed for all
seventeen application repositories with conforming aggregates, as recorded
under *Availability* above. Per-target ownership checks and DepMag target
and aggregate analysis remain. Cert-manager's exception remains explicit.

**The checker, by O12's ruling.** A `package main` at `internal/scopecheck`.
It is a reporting checker outside the analyzer: it imports no analyzer
package, decodes the documents itself, and is not a depmag subcommand. It
does not belong in `cmd/depmag`, and a later change should not move it
there.

- **Invocation.** From the DepMag module root, build the program, then run
  the binary, `BIN` being a path the report chooses:

  ```text
  go build -o BIN ./internal/scopecheck
  BIN TARGET.json AGGREGATE.json
  ```

  Exactly two arguments, each a file holding one complete `depmag surface
  --json` document as a successful run writes it: the target's first, its
  repository aggregate's second. There are no flags. Not `go run`: it
  reports every non-zero status of the program it runs as 1, so exits 2 and
  3 would read as 1, `changed` — measured by the code review of 2026-10-15
  with go1.27.1, relayed. The checker's test reads the block above from this
  record and runs it.
- **What it reads.** `schema_version`, which must be 1; `target`;
  `effective_context`, compared by §2.2.2's rule (*Two rules about the
  toolchain*, below); `config`, compared by its `digest` (the same section);
  `ownership_complete`; and under `surface.roots` each row's
  `root`, `reachable_packages` and `retained_via_local`. Every other field
  is ignored. A document with no `surface.roots` array is not a `surface`
  document and is refused; a root listed twice, or a package listed twice
  in one row, is refused as malformed.
- **What it prints.** On standard output, one record per line, fields
  separated by a tab, in this order:

  ```text
  target              <the target document's target, as JSON>
  aggregate           <the aggregate document's target, as JSON>
  ownership_complete  target=<bool>  aggregate=<bool>
  toolchain           target=<version>  aggregate=<version>
  retaining_via_local target=<roots>  aggregate=<roots>
  pairs               target=<n>  aggregate=<n>
  only_in_target      <root>  <package>      one line per pair
  only_in_aggregate   <root>  <package>      one line per pair
  verdict             unchanged | changed | unscored
  ```

  `retaining_via_local` counts the roots whose `retained_via_local` is
  non-empty, the roots with a non-empty `S_X^local`. Pairs are sorted by
  root, then package, in byte order.
- **Exit status.** 0, `unchanged`: both relations are equal, including both
  empty. 1, `changed`: they differ in either direction. 3, `unscored`:
  either document's `ownership_complete` is false, or the aggregate has a
  root with a non-empty `S_X^local` (*The boolean is not the ratio*, above);
  the pairs are still printed. 2: no comparison was made — a usage error, an
  unreadable or malformed file, a document that is not a `surface`
  document, a `schema_version` other than 1, effective contexts that
  are not comparable, or configurations whose digests differ or are present
  on only one side; a diagnostic goes to standard error and nothing to
  standard output. A toolchain difference changes no exit status: its
  warning goes to standard error. A corpus report reads the verdict from the
  exit status and the pairs from the output.

**Comparison and corpus identity rules.** These checks serve different
purposes and do not stand in for one another.

- *The checker follows §2.2.2.* "Two results are comparable only when every
  graph-affecting input above matches" (`spec/depmag_spec.md:212–213`), and
  of the toolchain, "A difference is reported as a warning rather than a
  hard incompatibility" (`spec/depmag_spec.md:215–216`). So a `toolchain`
  difference is a warning on standard error, and the comparison proceeds.
  Every other key of `effective_context` — GOOS, GOARCH, cgo, tags, module
  mode, modfile and overlay identity, workspace, test policy, and any key
  the checker does not know — must match, or the comparison is refused with
  exit 2. A `go.work` the repository does not have, ruling 2's case, is
  refused there. `declared_go` and `declared_toolchain`, the directives of
  the analysis root's file, are not compared. That is this checker's
  choice under §2.2, not something the specification settles: §2.2's list
  defines comparability as matching every graph-affecting input above
  (`spec/depmag_spec.md:212–213`); the declared directives are not on that
  list while the running toolchain version is. It is
  not a claim that the two analyses read the same files: a multi-module
  target and its aggregate can read different `go.mod` files at the same
  pin.
- *The checker conservatively compares configuration identity.* §8.4 puts
  the configuration's `digest` in a result's identity. As a corpus rule
  stricter than §4.7's comparability rule for assertions, the checker
  refuses a pair with a configuration on only one side or with different
  `config.digest` values. Even an empty assertion set can therefore cause
  a refusal. This deliberate choice can yield a spurious exit 2 rather
  than an incorrect attribution verdict; the checker does not interpret
  assertion sets. No comparison output is produced on exit 2.
- *The corpus protocol requires a registered toolchain.* A result must be
  under its registered toolchain before that result is used. That is a check of each document against the registration, not
  of two documents against each other, and the checker does not make it: a
  pair of documents it compares with a warning, or without one, may still
  fail it.

The checker computes no ratio and no per-repository boolean: the ratio is
§14.5's and is read from the surface documents; a report forms the
per-repository boolean over its admitted targets' scored verdicts.

## Acceptance

The owner accepted this record with the corresponding normative update to
`spec/depmag_spec.md`, after the checker and its fixtures passed. This fixes
the corpus method before any corpus result is computed or seen. Acceptance
does not waive the remaining admission, aggregate-acquisition or coverage
requirements.

## Note — ownerless packages and `retained_via_local` since ADR-0016

The sentence of §4.8 quoted above, "every path to it leaves `F0` through an
unresolved `local` module", is replaced: an ownerless package is an external
one with an empty owner set, whatever its paths. `retained_via_local` keeps
its set, so what the checker reads, counts and calls `unscored` is unchanged.
An empty relation can likewise be the trace of another origin that §4.8 names.
The checker ignores the three fields ADR-0016 adds. §2.4's sentence on where
traversal stops, and §4.8's on a `local` module downstream of a root, are quoted
above as they stood before ADR-0016.

## Amended by ADR-0018

Once ADR-0018 is implemented, `tool_tags` is compared by §2.2.2's paragraph on
tool tags, and not by the rule for every other key. `gofips140` is compared by
that rule as it stands.
