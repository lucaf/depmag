# MILESTONE-0010 — Category grouping

**Date:** 2026-09-18
**Status:** completed

Implements §13.1 step 15: §5.2's grouping of `golang.org/x/*` modules for
interpretation. Presentation only; no count, set or JSON field changes.

## Normative sources

- `spec/depmag_spec.md` §5.2, §3.4 (runtime assertion precedent), §4.6 (the
  `/*` pattern rule), §8 *Empty is stated, not implied* (by analogy, below),
  §10.2 (`--tests=only` projection), §11 row `golang.org/x/*`, §16 principles
  20, 22, 24.

## Implemented

Three standalone module counts carry a breakdown directly beneath them:

```text
surface   external modules:      3
            golang.org/x/*:      1
            other external:      2

impact    Affected modules          3
            golang.org/x/*          1
            other external          2
          Modules fully removed     2
            golang.org/x/*          0
            other external          2
```

- **Membership** is §4.6's `/*` rule, reused rather than restated:
  `ownership.MatchesPattern` (exported by this step). `golang.org/xyz` and
  `golang.org/x-net` are other external.
- **Runtime assertion.** `splitModules` (`internal/report/category.go`)
  counts the split over the distinct members of the set the screen counts
  and returns an error unless group + other equals the total the screen
  prints. It runs before the screen writes anything. At both call sites the
  total and the set are the same slice, so on today's code it can fail only
  on a duplicate member; a split whose total and set both come from the wrong
  set balances, and the fixture test is what catches that (below). `Surface` therefore now returns `error`;
  `cmd/depmag` maps it to exit 2 like `impact`'s errors. No panic, for the
  reason `internal/collect`'s F0 assertion gives.
- **`--tests=only`.** Every split is over the set its count prints: the
  projected `Reported().ExternalModules` and the projected `ImpactResult`'s
  module views.

## Decisions

- **Screens not split.** The `surface` table's AFF/FULL cells: per-root
  cells, not standalone counts, and a split would double two columns; the same
  figures are split on each root's `impact` screen. (§7.2's rule names `REACH`
  and `SHARED`, not AFF/FULL, so it is not relied on.) The
  per-module table on `impact`: rows are single named modules. The package
  count on `surface`: §5.2 groups modules. Two module counts are neither
  split nor excluded with a reason: see *Open item*.
- **Empty group printed** (owner ruling): `golang.org/x/*: 0` is shown. Ground:
  principle 22 as §8 applies it to `[]` — a suppressed zero is
  indistinguishable from a grouping this version does not do. By analogy
  only: §8's rule governs six JSON lists (the reading `localBucket` already
  relies on to suppress an empty `local` bucket). Reversible if the §14
  corpus shows the zero line is noise.
- **One prefix.** `google.golang.org/*`, `gopkg.in/*`, `github.com/golang/*`
  are other external; `TestGroupingUsesThePatternBoundary` pins them there,
  so widening is a visible test change. No widening is proposed here.
- **No JSON field.** §5.2 is presentation; a grouped field would be a second
  source of truth for something derivable from module paths (principle 24).
  JSON is step 16.

## Fixtures/tests

`internal/collect/testdata/xgroup`, target `./...`, vendored:

```text
cmd/app -> app -> corp.example/c -> golang.org/x/text/unicode, golang.org/xyz
               -> golang.org/x/text
app_test.go    -> golang.org/x/sync/errgroup      (test-only)
```

Registered in `impactTargets`, `renderTargets`, `printedTargets` and the
`--tests=only` print context.

`internal/report/category_test.go`:

- `TestGroupingUsesThePatternBoundary` — §4.6 boundary and one-prefix scope.
- `TestUnbalancedSplitIsAnError` — larger set, smaller set, duplicate member.
- `TestEveryGroupedCountBalancesOnEveryScreen` — every `surface` screen of the
  render matrix has one grouped count, every `impact` screen two, every `who`
  none; each balances; the matrix shows both an empty and a non-empty group.
- `TestGoXIsCountedExternalAndGroupedSeparately` — §11's row on `xgroup`:
  `golang.org/*` modules classified external; exclude 3 = 1 + 2; impact
  `corp.example/c` 3 = 1 + 2 and 2 = 0 + 2; `--tests=only` surface 1 = 1 + 0,
  impact `golang.org/x/sync` 1 = 1 + 0 twice, impact `corp.example/c`
  0 = 0 + 0 twice (analysed: 3 and 2); a split over the analysed modules
  (2 + 2) against the projected total fails the assertion.

Mutations, run by hand at this step's first commit and reverted: splitting
`surface` over `AnalysedExternalModules` fails
`TestGoXIsCountedExternalAndGroupedSeparately` with the assertion's own error
("golang.org/x/* 2 + other external 2 = 4 distinct modules, but the count
printed is 1"); replacing the matcher with
`strings.HasPrefix(m, "golang.org/x")` fails
`TestGroupingUsesThePatternBoundary` (`golang.org/xyz`, `golang.org/x-net`)
and the fixture test (exclude split 2 + 1). Added after the fixture review:
taking `impact`'s split and its total from the analysed `r.Impact()` entry,
printed counts left projected, passed all of `go test ./...` at e9cf7ce. At
2d985d8 it fails the fixture test with `grouped [[0 1 2] [0 0 2]]`; taking
the printed counts from the analysed entry too fails it with
`[[3 1 2] [2 0 2]]` (fresh fixture review at 2d985d8).

## Verification

```text
make check: OK at 33e75c6
```

## Open item (owner ruling needed)

Semantic review at e9cf7ce, rated AMBIGUITY (blocking): §5.2 does not say
which counts it groups, and two printed module counts are outside the three
this step splits:

- `surface` `direct roots: N` — direct roots are external modules. On
  `xgroup ./...`: 2 under exclude (one is `golang.org/x/text`), 3 under
  `--tests=only` (two are `golang.org/x/*`).
- `who --module` `shared by N direct roots` (`internal/report/who.go`). On
  `xgroup ./...`, `who --module golang.org/x/text`: 2.

The step-15 brief listed three standalone module counts and said `who`
prints none. Splitting or excluding these two is the ruling asked for; the
code splits neither.

## Proposed specification text (not applied)

§5.2, after "Grouping changes presentation only. …":

> The grouped counts are `surface`'s external-module count and `impact`'s
> affected and fully-removed module counts. A module is in the group when
> `golang.org/x/*` matches its path under §4.6's pattern rule. The group is
> shown when empty. The per-root table cells are not split. The breakdown
> must sum to the count it sits under, asserted at runtime as §3.4's identity
> is.

§11 row `golang.org/x/*`: name the fixture, `testdata/xgroup`, if the matrix
takes fixture names.

## Known follow-ups (not acted on)

1. §5.1's illustrative line reads `stdlib packages reachable: 119`; the tool
   prints `stdlib packages loaded: N   (not third-party surface)`
   (`internal/report/surface.go`, deliberate, reasoned in the comment above
   that line). A spec edit, outside this step.
2. §5.2's example uses `Label: N` with a colon; `impact` prints its counts in
   its existing aligned-column style without colons. Presentation; recorded so
   the difference is not re-found as a defect.
3. §7.2 names `REACH` and `SHARED` as the columns that overlap and do not
   sum. AFF also overlaps across roots, and §7.2 does not name it: on
   `xgroup ./...` `golang.org/x/text` is in both roots' AFF (`surface` at
   33e75c6: `corp.example/c` AFF 3, `golang.org/x/text` AFF 1). The step-15
   brief stated AFF/FULL were already governed by §7.2.
4. `cmd/depmag/printed_test.go`: the `--tests=only` context's comment says it
   is "driven on the two fixtures" whose test-aware graph differs; its list
   held eight before this step and nine now.
