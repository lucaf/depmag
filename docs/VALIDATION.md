# Validation

What DepMag has been measured on beyond its own fixtures: an exploratory pilot
and a confirmatory corpus. This document is not normative. The protocol is the
specification's §14.

## The pilot

**Development set. Not cited as evidence** (§14.2). The pilot is five
repositories and ten targets. The targets, pinned commits and build context
were pre-registered in
[PILOT-REGISTRATION.md](implementation/PILOT-REGISTRATION.md) before any
collection. The run, and the one deviation from the registration's procedure
that it records, are in
[PILOT-OBSERVATIONS.md](implementation/PILOT-OBSERVATIONS.md).

It measures co-ownership as §14.1 defines it. A direct root is co-owned when,
after its entry edges are cut, its module is still reachable through another
direct root. Retention through an unresolved `local` boundary would not count.
It was 0 in every one of the 591 `impact` runs, and every target's ownership
attribution was complete.

| Repository | §14.3 class | Targets | Co-owned roots | Rate |
|---|---|--:|--:|--:|
| kubernetes | D, monorepo | 3 | 95/188 | 50.53% |
| consul | A, one primary binary | 1 | 50/98 | 51.02% |
| prometheus | B, several binaries | 4 | 95/229 | 41.48% |
| cli | A, one primary binary | 1 | 33/53 | 62.26% |
| grpc-go | C, `library_aggregate` | 1 | 13/23 | 56.52% |

Across the four application repositories, the pooled rate is
273/568 = 48.06% and the median per-repository rate is 50.78%. grpc-go is a
library aggregate, which §14.3 C keeps as its own stratum. It is not pooled
with the other four.

Each fraction counts the rows reading `yes` in the `root_still_reachable`
column of the committed per-root files. Their `retained_via_unresolved_local`
column is 0 in every row. From the repository root:

```
for r in kubernetes consul prometheus cli grpc-go; do
  awk -F'\t' -v r=$r 'FNR>1 {n++; y += ($9 == "yes")} END {print r, y "/" n}' \
    docs/implementation/pilot-data/*-$r--*.tsv
done
```

For kubernetes and prometheus the rate sums roots across targets. How a
multi-target repository's targets combine is not registered; current §14.2
defines a repository's rate as the pooled ratio over its admitted targets.
`PILOT-OBSERVATIONS.md` computes four readings, and all four keep every rate
above in the same band.

**The bands were fixed before measuring.** §14.2 defines three bands: `< 10%`
rare, `10% – 25%` inconclusive, and `> 25%` common. Every rate above falls in
`> 25%`. The bands were written in `7b40d43` (2026-08-27), the commit that
defined the specification, and an ancestor of every registration commit. The
registration was first committed in `5b7c3b3` (2026-09-04). Its pinned commits
and four-target Prometheus list were added in `0edf2ff`, and its build context
in `dc42f22`, both on 2026-09-10. The registration did not change between
the pilot's build at `d57c2bb` and its collection at `2a594cd`. The bands
text has not changed since `7b40d43`:
`git log -L '/^Bands:/,+7:spec/depmag_spec.md'` lists no other commit.

**What this does not establish.**

- It is not evidence for the product's claim. §14's confirmatory
  measurements come from a separate corpus of twenty repositories,
  registered and measured since ([below](#the-confirmatory-corpus)). The five
  pilot repositories were declared development-set carry-overs on 2026-09-10;
  the owner reversed that on 2026-09-25, and they are excluded from the twenty
  (§14.2 clause 4;
  [PENDING-DECISIONS.md](decisions/PENDING-DECISIONS.md), O2, which keeps both
  decisions).
- The pilot did not compute §14.5's `aggregate / target` statistic. Its
  repository aggregate is the packages of the repository's registered
  in-scope modules under its fixed effective context, with the command's
  package coverage verified before the result is used (§14.5). `surface` has
  taken a multi-pattern target since D17's `surface` half was repaired; no
  aggregate run is recorded here.
- Owner sets, which §14.4 requires for each direct root, are not recorded.
  The per-root files have no column for them.
- Configuration discovery was not exercised. The two configured repositories
  were given their configuration with `--config`.

## The confirmatory corpus

The confirmatory corpus has been registered
([CORPUS-REGISTRATION.md](implementation/CORPUS-REGISTRATION.md)) and
measured ([CORPUS-RESULTS.md](implementation/CORPUS-RESULTS.md)). On
its co-ownership band finding, read from §14.2's median-based statistic,
the owner has decided to continue developing the core analyzer
([CORPUS-CONCLUSION.md](implementation/CORPUS-CONCLUSION.md)), with
the report's reporting interpretations still conditional.

The report's open reporting questions, including whether configured and
unconfigured repositories may be combined in one figure, are listed under
"Findings" in [CORPUS-RESULTS.md](implementation/CORPUS-RESULTS.md).
The continuation decision resolves none of them
([CORPUS-CONCLUSION.md](implementation/CORPUS-CONCLUSION.md)).
