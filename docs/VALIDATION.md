# Validation

What DepMag has been measured on beyond its own fixtures: an exploratory pilot
and a confirmatory corpus. This document is not normative. The protocol is the
specification's §14.

Their records and data, and the collection and report-generation tools, are no
longer in the tree. They are read at
`99c929fa51b328d686a76be721a3ce42c9dfe4c5`, the commit the links below name. The
target-scoping checker, `internal/scopecheck`, remains.

## The pilot

**Development set. Not cited as evidence** (§14.2). The pilot is five
repositories and ten targets. The targets, pinned commits and build context
were pre-registered in
[the pilot registration](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/PILOT-REGISTRATION.md)
before any collection. The run, and the one deviation from the registration's
procedure that it records, are in
[the pilot observations](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/PILOT-OBSERVATIONS.md).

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
column of the per-root files. Their `retained_via_unresolved_local` column is 0
in every row. The files are at the commit named above, so run this from the root
of a checkout of it:

```
for r in kubernetes consul prometheus cli grpc-go; do
  awk -F'\t' -v r=$r 'FNR>1 {n++; y += ($9 == "yes")} END {print r, y "/" n}' \
    docs/implementation/pilot-data/*-$r--*.tsv
done
```

For kubernetes and prometheus the rate sums roots across targets. How a
multi-target repository's targets combine is not registered; current §14.2
defines a repository's rate as the pooled ratio over its admitted targets.
[The observations](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/PILOT-OBSERVATIONS.md#statistic-142)
compute four readings, and all four keep every rate above in the same band.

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
  [PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o2--pilot-and-corpus-repository-selection--partially-resolved), O2, which keeps both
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

The confirmatory corpus was
[registered](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-REGISTRATION.md)
and [measured](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md).
On 2026-10-23 the owner decided to continue developing the core analyzer, on the
report's co-ownership band finding, read from §14.2's median-based statistic
([the decision](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-CONCLUSION.md#decision)).
The report's reporting interpretations are still conditional.

One limit of the evidence is configuration discovery. The owner ruled on
2026-11-06 that the requirement to exercise it on the corpus is satisfied, by the
attempts that ran without `--config` and found no configuration
([the ruling](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/PILOT-OBSERVATIONS.md#coverage-gaps-and-gates-on-the-confirmatory-corpus)).
A separate rehearsal, on a clone of a pilot repository, selected the intended
file. No corpus run had discovery select a configuration file present in a pinned
corpus repository, and that remains a coverage gap.

The report was generated from the owner's collection archive,
`ownership-20261016T164700Z.tar.gz`
([its name](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#evidence)),
whose SHA-256 is
`0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4`
([its digest](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#evidence)).
The archive is not in this repository, and full regeneration needs it. The check
that the report's derived tables and generated blocks follow from its committed
base tables does not. It runs from the root of a checkout of the commit named
above, where both tests passed on 2026-12-30:

```
go test -count=1 -v ./internal/corpusreport -run \
  '^(TestCommittedRecordFollowsFromCommittedTables|TestEveryGeneratedBlockIsInTheRecord)$'
```

The report's open reporting questions, including whether configured and
unconfigured repositories may be combined in one figure, are in
[Status](STATUS.md). The continuation decision resolves none of them
([what it leaves conditional](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-CONCLUSION.md#what-stays-conditional)).
