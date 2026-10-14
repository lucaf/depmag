# ADR-0005 — The corpus sampling unit for §14.4's sample clause, and §14.6's target-scoping test

**Status:** Proposed
**Date:** 2026-10-14

Drafted by an agent. `Proposed` is the only status an agent may assign; only
the owner accepts (`GOVERNANCE.md`, *Authority*). Nothing below is the
project's method until the owner accepts it and `spec/depmag_spec.md` is
updated to match, and nothing here permits measurement to begin.

Carries the open note *§14.4's sample clause — open* in
`docs/implementation/CORPUS-REGISTRATION.md`, which stays open while this
record is Proposed, and the narrower points that note lists. Its §14.5
dependency is recorded as O11 in `docs/decisions/PENDING-DECISIONS.md`.

## Decision question

Two questions, decided together because the second reads its denominators
from the first.

- **(a)** How do corpus statistics satisfy §14.4's "Corpus statistics must
  prevent one monorepo from dominating the sample"
  (`spec/depmag_spec.md:3097`)? That covers what one data point is, how a
  repository's rate is formed from its targets, what a repository with no
  roots contributes, how the corpus is stratified, how §14.2's bands are
  read, what sensitivity check accompanies them, and what the corpus's
  counts are called.
- **(b)** What is the operational test for §14.6's "target scoping changes
  attribution" (`spec/depmag_spec.md:3150`), which §14.6 lists and no
  section defines?

## Context

**What the specification says.** §14.2 reports three figures, the "pooled
root-level rate", "per-repository rates" and the "median per-repository
rate" (`spec/depmag_spec.md:2948–2950`), and reads the result against three
bands (`:2957–2960`). §14.3 classifies repositories A–D and gives each class
its own target rule; class B's is to "analyze all buildable `main` packages"
(`:2970`), and class C's targets are "never pooled with application targets
without stratification" (`:2971`). §14.4 fixes "One observation per target"
(`:3062`), admits no confirmatory observation with `ownership_complete ==
false` (§14.4), and closes its admission paragraph with the sample clause.
§14.5 asks, "For multi-target repositories", for target-level and
repository-aggregate surface and their ratio (`:3134`). §14.6 lists seven
continuation criteria.

**What is open.** The registration's note states the question: "The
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
(`docs/decisions/PENDING-DECISIONS.md:#`). Point 3 below restates that
reading as part of the proposal.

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
(`spec/depmag_spec.md:237–238`), and §2.5 works a path that leaves and
re-enters first-party territory (`:273–283`).

## Decision

Proposed. These seven points and the §14.6 test become the project's method
only on the owner's acceptance together with the corresponding update to
`spec/depmag_spec.md` (*Acceptance*, below).

### 1. Timing

The method is fixed and recorded before any corpus analysis result is
computed or seen and, where it bears on admission, before admission begins.
This restates the registration's own timing (*Context*, above).

### 2. Scope and unit

The clause governs corpus prevalence and continuation claims. For those, the
repository is the sampling unit: one data point per repository whatever its
target count, and only where it retains at least one admitted target.
§14.2's pooled rate, "Σ co-owned roots / Σ total roots"
(`spec/depmag_spec.md:2948`), is still reported, labelled a root-level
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
(`spec/depmag_spec.md:3089–3090`) `ownership_complete == false`. Every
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
application targets without stratification" (`spec/depmag_spec.md:2971`).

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
finding" (`spec/depmag_spec.md:2953`) — and is not resolved in favour of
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
(`spec/depmag_spec.md:3140`). The test compares a target with its
repository's aggregate on the per-root `reachable_packages` relation —
equivalently, on each package's owner set, which §8.4 reads as "`owners(p)`
as the roots whose `reachable_packages` contain `p` (§4.8)"
(`spec/depmag_spec.md:2130–2131`).

**Its inputs are two surface documents.** The rows are already emitted:
the surface payload carries, "under `roots` one row per direct root"
(`spec/depmag_spec.md:2135`), each with its `reachable_packages`. An impact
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

**What the aggregate is — open, and bound by point 1.** "Repository
aggregate" has two readings. (a) The union of the repository's registered,
or admitted, target patterns. (b) Every package of its in-scope modules, as
a `./...` over them matches. Earlier records use (a): the pilot's
registration says §14.5's statistic "is computed over the target set this
criterion produces" (`docs/implementation/PILOT-REGISTRATION.md:#`). The
candidate aggregate commands relayed under O11 are spelled as (b), etcd's
wildcard possibly matching more than its in-scope modules. The readings
differ in substance, not only in spelling: under (b) a first-party package
that is in no registered target's `F0` can enter the aggregate's `F0` and
move the frontier with no second target at all — the fixture review of
2026-10-14 measured this on `internal/collect/testdata/testmodes`, relayed
here — and under (a) a single-target repository's aggregate is the target
itself, so its comparison is empty, and its ratio is 1 where its external
surface is nonzero and N/A where it is zero. This record does not choose.
The choice is recorded as open under O11, and under point 1 it is made and
recorded before any corpus result is computed or seen.

**Single-target repositories.** §14.5 requires the aggregate only "For
multi-target repositories" (`spec/depmag_spec.md:3134`). The check extends to
single-target application repositories as well, wherever a repository
aggregate can be obtained under the fixed effective context: it is
computable there and says how much flat attribution would overcharge that
one target. The extension has content only under reading (b) above, and is
conditional on O11's answer. Under reading (a), whether single-target
repositories enter this criterion's denominator at all, or enter as
defined and unchanged, is also part of O11's answer. Single-target
repositories are not among the nine O11 lists, and one of them, rook, has a
root `go.work` in effect, so its aggregate raises the workspace questions
O11 records for etcd.

**The per-repository boolean.** §14.6 asks whether a criterion remains
"common across real repositories" (`spec/depmag_spec.md:3144`), which needs
a yes or no per repository. Proposed: a target counts as changed attribution
where the relation differs in either direction — not merely where the sets
differ — and a repository counts where at least one admitted target does.
The alternatives are under *Alternatives considered*.

**The boolean is not the ratio.** The surface ratio above is N/A where the
aggregate's external surface is zero; that convention stands as proposed.
The boolean is a separate quantity, and an N/A ratio does not make it N/A.
It compares the target's and the aggregate's per-root relations in both
directions: changed where they differ, unchanged where they are equal,
including where both are empty. That holds only where both relations are
complete. An empty relation can be a genuinely empty external closure or the
trace of an unresolved `local` boundary, and a comparison in which either
side's ownership is incomplete, or the aggregate's `S_X^local` is non-empty,
is not scored changed or unchanged by default; it is the case left open
under *Negative / tradeoffs*.

**No wider availability problem for the nine.** For the multi-pattern
repositories the test reads the same aggregate surface document the ratio
needs, so whatever bounds the ratio's availability bounds the test
identically. The single-target extension needs aggregates §14.5 does not.
That bound is recorded as O11 in the decision
register: the aggregate's spelling is unmeasured for the eight candidate
repositories, and cert-manager has none proposed.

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

The proposal is "any admitted target's relation differs". Recorded rather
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
this is a normative amendment, and it would reach etcd as well. Left to O11.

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
  data point. Until O11 is resolved, a report states §14.5, and the §14.6
  target-scoping reading, for the repositories where the aggregate was
  obtained, names the unresolved ones, and does not claim §14.5 complete.
- This record proposes the per-repository boolean for the target-scoping
  criterion and the denominator rule for every criterion. It does not say
  what share of repositories makes a §14.6 criterion "common"; §14.2's
  bands are written for the co-ownership rate.
- The comparison needs a second surface document per repository, under the
  same effective context.
- Not addressed, and noted by the semantic review: having no direct roots
  does not by itself make a target admissible. §4.8 states
  `ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅`
  (`spec/depmag_spec.md:1213`), and a package is ownerless only where
  "every path to it leaves `F0` through an unresolved `local` module"
  (`spec/depmag_spec.md:1216–1217`); "a `local` module sitting downstream
  of a root is not a boundary" (`spec/depmag_spec.md:1218–1219`). An
  unresolved `local` path alone therefore does not make ownership
  incomplete. In the zero-direct-root case it does: no root exists to own a
  package, so any reachable external package is ownerless,
  `ownership_complete` is false, and §14.4 excludes the target
  (`spec/depmag_spec.md:3089–3090`). Where no external package is
  reachable, `ownership_complete` holds vacuously and the target can be
  admitted, the case point 5 names. Point 5 covers only that case.
- Not addressed: an aggregate whose own `ownership_complete` is false, or
  whose `S_X^local` is non-empty, while the target is admitted. A difference
  between such an aggregate's relation and the target's may reflect an
  attribution gap, a scoping effect, or both, and this record does not say
  how to tell them apart.
- Under either reading of the aggregate, nearly every multi-target
  repository may count as changed: any pair the aggregate has and the
  target lacks sets the boolean, as does any pair the target has and the
  aggregate lacks, and where a repository's targets' relations are not
  all equal, one aggregate cannot equal every one of them. Under reading (b),
  first-party packages in no target's `F0` can add or remove further
  pairs.
  Whether that is what "target scoping changes attribution" means is part
  of what the owner accepts or refuses.
- §4.3.1 holds that a target spanning two modules is not comparable with one
  spanning a different pair. etcd's targets each match one module and its
  aggregate would match several; the comparison this record proposes is
  across exactly that boundary, a tension already present in §14.5.

### Compatibility / migration

No code changes. No observation exists, so nothing is re-scored. The pilot is
a development set (§14.2) and is not re-reported under this method.

## Specification impact

An acceptance would update, together with this record:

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

- **§11, the matrix.** A row for the fixture below, following from the
  fixture review; §11 requires the matrix green "before any corpus
  measurement" (`spec/depmag_spec.md:2602`). The row asserts the two
  surface documents' per-root relations; it does not by itself test the
  comparison between them, whose verification is open as O12 (*Required
  fixtures*, below).

§14.5 may also be touched where the single-target extension and the N/A
rules for a zero surface are written. Which section carries them is for the
specification update. This record proposes no specification text.

## Required fixtures

Whether a fixture is required was put to the fixture review and is recorded
here from it. The candidate put to it was the second case above — equal root
sets and equal external package sets with a differing `owners(q)` —
compared there with the multi-pattern fixture ADR-0003 requires, "two
patterns into different modules; union, deduplicated, ordered"
(`docs/decisions/ADR-0003-matched-packages.md:#`).

*Fixture review, 2026-10-14, relayed:* a fixture is needed at acceptance,
not before. It belongs to the accepted change as a §11 matrix row with a
registered test, green before the §14.6 test is applied to any corpus
document. It is not added now: the "changed" verdict and the boolean are
Proposed, and an expected value would encode an unresolved choice.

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
this record proposes between them: the pairs found only on one side, both
directions, and the boolean. Where that comparison is verified is open as
O12 in `docs/decisions/PENDING-DECISIONS.md`: as analyzer behaviour,
implemented and covered by an executable fixture, or as a reporting
procedure outside the analyzer with a specified independent check. This
record does not choose. While O12 is open, the fixture obligation for
accepting this record is not complete.

## Implementation notes

Nothing here is implemented. The comparison reads two surface documents the
product already emits; no product code is proposed. The aggregate commands
for the nine multi-pattern repositories are not drafted here: drafting a
measurement decision inside the record that proposes the method would defeat
point 1. They follow O11.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.
