# MILESTONE-0010 — Category grouping

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-09-18
**Status:** complete — every count has a verdict, and §5.2's text is applied

Implements §13.1 step 15: §5.2's grouping of `golang.org/x/*` modules for
interpretation. Presentation only; no count, set or JSON field changes.

## Normative sources

- `spec/depmag_spec.md` §5.2, §3.4 (runtime assertion precedent), §4.6 (the
  `/*` pattern rule), §8 *Empty is stated, not implied* (by analogy, below),
  §10.2 (`--tests=only` projection), §11 row `golang.org/x/*`, §16 principles
  20, 22, 24.

## Implemented

Four standalone module counts carry a breakdown directly beneath them:

```text
surface   external modules:      3
            golang.org/x/*:      1
            other external:      2
          direct roots:          2
            golang.org/x/*:      1
            other external:      1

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
  prints. It runs before the screen writes anything. At every call site (two in `surface`,
  two in `impact`) the total is the length of the set's own source - the same
  slice, or for direct roots `len(DirectRoots())` beside a slice built one
  element per root - so on today's code it can fail only on a duplicate
  member; a split whose total and set both come from the wrong
  set balances, and the fixture test is what catches that (below).
  `Surface` therefore now returns `error`; `cmd/depmag` maps it to exit 2
  like `impact`'s errors. No panic, for the reason `internal/collect`'s F0
  assertion gives.
- **Which set each split is over** is the set that produced its count:
  - `surface` external modules: `Reported().ExternalModules`, projected
    under `--tests=only`;
  - `surface` direct roots: `DirectRoots()`, never projected (§10.2 lists
    every root of F0(G_test));
  - `impact` affected / fully removed: the reported `ImpactResult`'s module
    views, projected under `--tests=only`.

  Under `--tests=only` the two `surface` splits therefore have different
  denominators on one screen (`xgroup`: 1 = 1 + 0 and 3 = 2 + 1). The
  projection note names which set each is over: the direct-root split among
  what is not projected, the external-modules split among what is. `impact`'s
  note names its two splits as projected.

## Decisions

- **Counts not split** — the verdicts are in *Sweep* below; the grounds:
  - `surface` table AFF/FULL cells: per-root cells, not standalone counts, and
    a split would double two columns; the same figures are split on each
    root's `impact` screen. (§7.2 is not a ground: it names `REACH` and
    `SHARED` only, and `AFF` overlaps across roots — `DEFECTS.md` D23.)
    *Corrected, 2026-12-21 (records only):* the parenthesis is no longer
    true. Since `6cd25c4`, on the owner's decision of 2026-12-19 on D23,
    §7.2 names `AFF` too: "`AFF` counts modules, and it overlaps too"
    (`spec/depmag_spec.md:1918` at `2111d8d`). It still does not name
    `FULL`. The verdict stands on the grounds before the parenthesis.
  - `who` `shared by N direct roots` (owner ruling): every owner is already
    named, with its package count, under *Direct-root owners*, higher on the
    same screen; on `xgroup` one of the two is `golang.org/x/text`. §5.2 groups for
    interpretation, and there is nothing left to interpret.
  - `Unclassified local modules` (owner ruling): §5.2's modules "are external
    modules", and a `local` module is not external (§2.3); §4.4 places the
    bucket outside the counts ("(not counted above)"). A `golang.org/x/*`
    module can land there through a `replace` to a directory, so this is a
    decision, not a vacuous case.
  - Assertions block, excluded-module counts: the ruling's ground for the
    local bucket, applied by this candidate — an excluded module's final
    class is first-party (§4.6, `excluded_by_rule`), so it is not external.
  - `impact`'s per-module table: rows are single named modules.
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
  render matrix has two grouped counts, every `impact` screen two, every `who`
  none; each balances; the matrix shows both an empty and a non-empty group.
- `TestProjectionNoteSaysWhichSetEachSplitIsOver` — on `xgroup` under
  `--tests=only`, `surface`'s projected sentence names the external-modules
  split and not the direct roots, its not-projected sentence names the
  direct-root split, and `impact`'s names its splits. Three note mutants
  (fixture review at c011418: wording reverted, direct roots claimed
  projected, `impact`'s clause dropped) passed `go test ./...` there; each
  now fails this test. So does the direct-roots claim spelled "direct-root
  count" (fresh review at 4ae30da: passed there, the check matched only
  "direct root").
- `TestImpactRetainsAPathWhoseVariantSurvives` (`mixshared`,
  `--tests=include`, `impact corp.example/e`) — grouped counts pinned at
  0 = 0 + 0 twice. A split read from the analysed result outside
  `--tests=only` (fixture review's M2f) passed `go test ./...` at 2d985d8;
  it now fails there with `grouped [[0 0 1] [0 0 0]]`.
- `TestGoXIsCountedExternalAndGroupedSeparately` — §11's row on `xgroup`:
  `golang.org/*` modules classified external; exclude 3 = 1 + 2 and direct
  roots 2 = 1 + 1; `--tests=only` direct roots 3 = 2 + 1 (unprojected); impact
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
make check: OK at 33e75c6; OK at 7794a5d after the step-15 ruling
```

## Sweep of printed counts

Every count `internal/report` prints, at 9f5733d (lines at that commit, each
named by content). Found with `grep -n '%[0-9-]*d\|line('` over the
non-test files, `grep -n 'plural('` for counts rendered through `plural`, and
`grep -n 'Itoa\|Sprint(\|%v'` for any other path (none is a count).

| Site at 9f5733d | Count | Verdict |
|---|---|---|
| surface.go:63 | `external modules` | splits |
| surface.go:85 | `direct roots` | splits (owner ruling) |
| impact.go:109 `line()`, called :143, :146 | `Affected modules`, `Modules fully removed` | splits |
| surface.go:210 | `Unclassified local modules` | excluded (owner ruling) |
| who.go:107 | `shared by N direct roots` | excluded (owner ruling) |
| surface.go:456, :462 | AFF / FULL table cells | excluded |
| report.go:97, :101 (`plural`) | per-rule / total excluded modules | excluded (ruling's ground applied, above) |
| impact.go:267 | per-module BEFORE / AFTER / LOST | package counts of one named module |
| surface.go:62, :117, :166; who.go:67; impact.go:110-133 `line()`; who.go:76, :91 (`plural`); surface.go:456, :462 REACH / LOST / SHARED / RETAINED / VIA-LOCAL cells | package counts | not module counts |
| who.go:103, :105 | the 0- and 1-owner branches (`no direct-root owner`, `sole owner: … (ownership cardinality 1)`) | no count printed; the 1-owner line names its owner |
| impact.go:92 (`plural`) | direct-import edges cut | not a module count |
| scope.go:183; impact.go:99 | rule count, truncation | not module counts |
| category.go:57 | the assertion's own error | not a screen count |
| report.go:29-32, :42, :45, :70 | `Summary` / `classCounts` | dead: `Summary` has no caller (D15) |
| impact.go:443 | not-a-direct-root diagnostic, "N external module(s)" | excluded (owner ruling) |

`impact.go:443` is `notADirectRoot`'s message for a subject outside the
checked sets: "the %d external package(s) in %d external module(s) of its
reachable set" (`AnalysedExternalModules`, never projected). Not split, by
the owner's ruling, on three grounds, the third decisive:

- it states the extent of a search, not an inventory; the next sentence names
  what was not checked;
- its module count is paired with a package count in the same clause, and
  package counts are not split;
- decisive: it is not §5.2's shape. §5.2's example is a standalone count with
  a breakdown beneath it; this is an inline number in a prose sentence on an
  error path, with nowhere to put a breakdown, and a breakdown would say
  nothing about why the subject was not found.

`report.go:70` prints `ownership: %d first-party, %d external, %d local`,
which holds an external module count. It prints nowhere today. It needs a
verdict when `Summary` acquires a caller, likely step 16.

## Specification text, applied by the owner

§5.2 now carries the grouped counts, after "Grouping changes presentation
only. …". The applied text states the CRITERION as well as the enumeration,
which this draft did not: the grouped counts are the standalone module counts
of the third-party surface, and a per-root table cell, an inline count in a
sentence, a per-subject owner cardinality and the unclassified-local bucket are
named as not grouped. The enumeration alone would have left the next screen a
list to extend and no rule to apply, which is what cost this step three rounds.

§11 gained a row for the case `xgroup` already constructs and the matrix did
not name: a module path adjacent to the group prefix, `golang.org/xyz`, counted
in other external. This draft instead proposed naming the fixture in the
existing row; that was not taken, because §11's first column carries
descriptions and never `testdata/` paths.

## Known follow-ups (not acted on)

1. §5.1's illustrative line reads `stdlib packages reachable: 119`; the tool
   prints `stdlib packages loaded: N   (not third-party surface)`
   (`internal/report/surface.go`, deliberate, reasoned in the comment above
   that line). A spec edit, outside this step.
2. §5.2's example uses `Label: N` with a colon; `impact` prints its counts in
   its existing aligned-column style without colons. Presentation; recorded so
   the difference is not re-found as a defect.
3. `AFF` overlaps across roots and §7.2 does not name it: filed as
   `DEFECTS.md` D23, with the `xgroup` measurement.
4. `cmd/depmag/printed_test.go`: the `--tests=only` context's comment says it
   is "driven on the two fixtures" whose test-aware graph differs; its list
   held eight before this step and nine now.
5. `report.go:70` (at 9f5733d), `ownership: %d first-party, %d external,
   %d local`: an external module count with no §5.2 verdict. Trigger:
   `Summary` acquiring a caller, likely step 16.
6. `TestProjectionNoteSaysWhichSetEachSplitIsOver` rejects any "root" in
   the projected sentence (lower-cased), but a wording that claims the
   direct-root split is projected without the word "root" ("and the other
   split") passes. Pinning the exact sentence would close it; not done, for
   the cost `DEFECTS.md` D19 measured of pinning product sentences verbatim —
   "Seven sites in six test functions" to reword one printed sentence, plus a
   helper-signature change, measured at `1188f29` (at `14097d1`,
   `grep -n "not third-party code"` over the test files finds eight lines,
   the extra being `cmd/depmag/printed_test.go:305`, the same format for a
   first-party reading). A related listing is in D6's listed items
   (`DEFECTS.md`, under *Fixed*; find it by `condQualified`):
   `cmd/depmag/main_test.go` duplicates `internal/report`'s removal-condition
   strings, which package `main` cannot import, so "a reworded removal
   condition would silently stop being checked there".
7. A `replace`d `golang.org/x` module. §4.6 matches "on the module path as
   recorded, before any `replace` is applied" (spec §4.6, its last rule), and
   `category.go` inherits §4.6's boundary rule by calling `MatchesPattern`;
   which path reaches it depends on the caller's module set. Measured at
   `14097d1` on two scratch copies of `xgroup` (not committed):
   - `replace golang.org/x/text => example.com/fork/text v1.0.0` (`go list -m`
     confirms it in effect): `surface ./...` prints external modules
     3 = 1 + 2 and direct roots 2 = 1 + 1, the table naming
     `golang.org/x/text` — grouped under its recorded path.
   - `replace golang.org/x/text => ./fork/text`: the module is `local`;
     external modules 2 = 0 + 2, direct roots 1 = 0 + 1, and it is listed
     under *Unclassified local modules* `[replace -> ./fork/text]` — the case
     the local-bucket exclusion names.

   §5.2 says nothing of `replace`. The proposed text's "under §4.6's pattern
   rule" would carry §4.6's "before any `replace`" with it, which is what the
   first case measures.
