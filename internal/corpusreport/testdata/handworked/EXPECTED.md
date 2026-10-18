# The hand-worked store and its expected values

The store is `hwSpec` in `handworked_test.go`, rendered by the same renderer
as the baseline. Every expected value below was calculated by hand from
§14.1, §14.2, §14.5, §14.6 and ADR-0005 before the implementation ran on
it, and `TestHandWorkedFixture` holds the generated tables to these values
as literals. Where the implementation and this file disagree, the
expectation is re-derived by hand, never edited to pass
(CORPUS-REPORT-PLAN.md §6).

## Repositories, targets and documents

Each target has one attempt. Roots are named by their module; a package
`m/n` belongs to module `M` (`fxModules`). "reach" is a root's
`reachable_packages`.

| Target | Repository (class, composition row) | Configuration | Roots: reach | External packages |
|---|---|---|---|---|
| alpha-01 | alpha (A, CLI tools) | none | A: a/1; B: a/2, b/1 | {a/1, a/2, b/1} = 3 |
| bravo-02 | bravo (B, services / APIs) | none | none | 0 |
| bravo-03 | bravo | none | X: x/1; Y: y/1, x/1; Z: z/1; W: w/1; V: v/1 | 5 |
| charlie-04 | charlie (C, libraries) | none | B: b/1 | 1 |
| delta-05 | delta (D, multi-binary or monorepo) | E | A: a/1; B: a/2, b/1 | 3 |
| delta-06 | delta | E | A: a/1 | 1 |
| delta-07 | delta | W | B: b/1; C: b/2, c/1 | 3 |
| cert-manager-08 | cert-manager (D, controller / operator; §14.5 exception) | C | C: c/1 | 1 |
| foxtrot-09 | foxtrot (A, CLI tools) | none | none | 0 |
| golf-10 | golf (B, services / APIs) | none | L: l/1, with `retained_via_local` [l/1]; M: m/1 | 2 |
| hotel-11 | hotel (A, CLI tools) | none | P: p/1; Q: p/2, q/1; R: r/1; S: s/1 | 5 |
| india-12 | india (A, CLI tools) | none | P: p/1; Q: p/2 | 2 |
| juliet-13 | juliet (B, services / APIs) | none | K: k/1, j1/1 … j9/1; J1: j1/1; … J9: j9/1 | 10 |
| kilo-14 | kilo (A, CLI tools) | none | P: p/1; Q: q/1; R: p/2 | 3 |

Aggregates, each one attempt under its targets' configuration:

| Aggregate | Roots: reach | External | Ownership complete |
|---|---|---|---|
| alpha/001 | A: a/1, a/5, a/3; B: a/2, b/4, b/1, b/3, b/2 | 8 | true |
| bravo/001 | X: x/1, y/1; Y: x/1; Z: z/1; W: w/1; V: v/1 | 5 | true |
| delta/001 (E), delta/002 (W) | A: a/1, a/2; B: b/1 | 3 | true |
| foxtrot/001 | none | 0 | true |
| golf/001 | L: l/1; M: m/1 | 2 | **false** |
| hotel/001, india/001, juliet/001, kilo/001 | the target's own roots | 5, 2, 10, 3 | true |

## §14.1 retention per target

A root is retained through another root when another root's reach holds a
package of its module; only via a local boundary when, with ownership
complete, its own `retained_via_local` holds a package of its module and no
other root's reach does; not retained otherwise.

| Target | Roots | Through another root | Only via local | Not retained | Why |
|---|---|---|---|---|---|
| alpha-01 | 2 | 1 | 0 | 1 | B reaches a/2 of A |
| bravo-02 | 0 | 0 | 0 | 0 | no roots |
| bravo-03 | 5 | 1 | 0 | 4 | Y reaches x/1 of X |
| charlie-04 | 1 | 0 | 0 | 1 | |
| delta-05 | 2 | 1 | 0 | 1 | B reaches a/2 of A |
| delta-06 | 1 | 0 | 0 | 1 | |
| delta-07 | 2 | 1 | 0 | 1 | C reaches b/2 of B |
| cert-manager-08 | 1 | 0 | 0 | 1 | |
| foxtrot-09 | 0 | 0 | 0 | 0 | |
| golf-10 | 2 | 0 | 1 | 1 | L's own l/1 in its `retained_via_local`, no other root reaches L |
| hotel-11 | 4 | 1 | 0 | 3 | Q reaches p/2 of P |
| india-12 | 2 | 1 | 0 | 1 | Q reaches p/2 of P |
| juliet-13 | 10 | 9 | 0 | 1 | K reaches a package of each J; nothing reaches k/1 |
| kilo-14 | 3 | 1 | 0 | 2 | R reaches p/2 of P |

## §14.6 verdicts and §14.5 ratios per target

| Target | Pairs only in target | Pairs only in aggregate | Verdict (exit) | Ratio aggregate/target |
|---|---|---|---|---|
| alpha-01 | 0 | 5 (A a/3, A a/5, B b/2, B b/3, B b/4) | changed (1) | 8/3 = 2.6667 |
| bravo-02 | 0 | 6 | changed (1) | N/A: target has zero external package surface |
| bravo-03 | 1 (Y y/1) | 1 (X y/1) | changed (1) | 5/5 = 1.0000 |
| charlie-04 | — | — | not_applicable | not_applicable: class C |
| delta-05 | 1 (B a/2) | 1 (A a/2) | changed (1) | 3/3 = 1.0000 |
| delta-06 | 0 | 2 (A a/2, B b/1) | changed (1) | 3/1 = 3.0000 |
| delta-07 | 2 (C b/2, C c/1) | 2 (A a/1, A a/2) | changed (1) | 3/3 = 1.0000 |
| cert-manager-08 | — | — | undefined | undefined: §14.5 exception |
| foxtrot-09 | 0 | 0 | unchanged (0) | N/A: aggregate has zero external package surface |
| golf-10 | — | — | unscored (3): the aggregate's ownership is incomplete | N/A: aggregate ownership incomplete; excluded from the ratio denominator |
| hotel-11 | 0 | 0 | unchanged (0) | 5/5 |
| india-12 | 0 | 0 | unchanged (0) | 2/2 |
| juliet-13 | 0 | 0 | unchanged (0) | 10/10 |
| kilo-14 | 0 | 0 | unchanged (0) | 3/3 |

## Per repository

Rate = Σ co-owned / Σ roots over the admitted targets (§14.2); N/A with no
root. Target scoping is ADR-0005's boolean. The descriptive ratio
presentation is the median and range of the defined target ratios.

| Repository | Σ roots | Σ co-owned | Rate | Scoping | Ratios defined / undefined | Median (middle), range |
|---|---|---|---|---|---|---|
| alpha | 2 | 1 | 1/2 = 50.00% | changed, 1 of 1 | 1 / 0 | 8/3 (alpha-01 8/3), 8/3 to 8/3 |
| bravo | 5 | 1 | 1/5 = 20.00% | changed, 2 of 2 | 1 / 1 (target zero) | 1 (bravo-03 5/5), 5/5 to 5/5 |
| cert-manager | 1 | 0 | 0/1 = 0.00% | undefined: §14.5 exception | 0 / 1 | undefined |
| charlie | 1 | 0 | 0/1 | not_applicable: class C | 0 / 0 | not_applicable |
| delta | 5 | 2 | 2/5 = 40.00% | changed, 3 of 3 | 3 / 0 | ratios 1, 3, 1 sorted 1 (delta-05), 1 (delta-07), 3 (delta-06): median 1, middle delta-07 3/3; range 3/3 to 3/1 |
| foxtrot | 0 | 0 | N/A | unchanged, 0 of 1 | 0 / 1 (aggregate zero) | none: aggregate has zero external package surface |
| golf | 2 | 0 | 0/2 = 0.00% | unscored (the one target unscored) | 0 / 1 (aggregate incomplete) | none: no defined ratio |
| hotel | 4 | 1 | 1/4 = 25.00% | unchanged, 0 of 1 | 1 / 0 | 1 (hotel-11 5/5) |
| india | 2 | 1 | 1/2 = 50.00% | unchanged | 1 / 0 | 1 (india-12 2/2) |
| juliet | 10 | 9 | 9/10 = 90.00% | unchanged | 1 / 0 | 1 (juliet-13 10/10) |
| kilo | 3 | 1 | 1/3 = 33.33% | unchanged | 1 / 0 | 1 (kilo-14 3/3) |

## Strata

Repositories are taken in name order: alpha, bravo, cert-manager, charlie,
delta, foxtrot, golf, hotel, india, juliet, kilo. A median over an even
count is the mean of the two middle values; ties keep name order.

**application** (10; defined 9, foxtrot undefined). Rates in order of
value: cert-manager 0/1, golf 0/2, bravo 1/5, hotel 1/4, kilo 1/3, delta
2/5, alpha 1/2, india 1/2, juliet 9/10. The fifth of nine is kilo 1/3:
median 1/3 = 33.33%, common. Pooled: co-owned 1+1+0+2+0+1+1+9+1 = 16 over
roots 2+5+1+5+2+4+2+10+3 = 34: 16/34 = 47.06%, common. No disagreement.
Leave-one-out over 8 values (mean of the 4th and 5th):

- cert-manager, golf, bravo or hotel out: (1/3 + 2/5)/2 = 11/30 = 36.67%
- kilo out: (1/4 + 2/5)/2 = 13/40 = 32.50%
- delta, alpha, india or juliet out: (1/4 + 1/3)/2 = 7/24 = 29.17%

so the medians range from 7/24 = 29.17% to 11/30 = 36.67%, all common.
Pooled with one out: alpha 15/32 = 46.88%; bravo 15/29 = 51.72%;
cert-manager 16/33 = 48.48%; delta 14/29 = 48.28%; golf 16/32 = 50.00%;
hotel 15/30 = 50.00%; india 15/32 = 46.88%; juliet 7/24 = 29.17%; kilo
15/31 = 48.39%: range 29.17% to 51.72%, all common.

**class A** (alpha, foxtrot, hotel, india, kilo; defined 4): sorted hotel
1/4, kilo 1/3, alpha 1/2, india 1/2; median (1/3 + 1/2)/2 = 5/12 = 41.67%,
common, from kilo 1/3; alpha 1/2. Pooled 4/11 = 36.36%, common. Sensitivity
defined at four: medians with one out: alpha 1/3, hotel 1/2, india 1/3, kilo
1/2 → 33.33% to 50.00%; pooled: alpha 3/9 = 33.33%, hotel 3/7 = 42.86%,
india 3/9, kilo 3/8 = 37.50% → 33.33% to 42.86%; all common.

**class B** (bravo, golf, juliet; defined 3): sorted golf 0/2, bravo 1/5,
juliet 9/10; median 1/5 = 20.00%, inconclusive, from bravo 1/5; pooled
10/17 = 58.82%, common: **band disagreement**. Sensitivity N/A: 3 in 3.

**class D** (cert-manager, delta; configured): median (0 + 2/5)/2 = 1/5 =
20.00%, inconclusive, from cert-manager 0/1; delta 2/5; pooled 2/6 =
33.33%, common: disagreement. N/A: 2 in 2.

**row: CLI tools** = class A. **row: controller / operator** =
cert-manager alone: median 0, rare; pooled 0/1, rare; N/A 1 in 1. **row:
multi-binary or monorepo** = delta alone: 2/5, common; N/A. **row: services
/ APIs** = class B.

**configured application** = class D. **unconfigured application** (alpha,
bravo, foxtrot, golf, hotel, india, juliet, kilo; defined 7): sorted golf
0/2, bravo 1/5, hotel 1/4, kilo 1/3, alpha 1/2, india 1/2, juliet 9/10;
median kilo 1/3 = 33.33%, common; pooled 14/28 = 50.00%, common. Sensitivity
defined at seven: medians with one out (mean of the 3rd and 4th of six):
golf, bravo or hotel out (1/3 + 1/2)/2 = 5/12; kilo out (1/4 + 1/2)/2 =
3/8; alpha, india or juliet out (1/4 + 1/3)/2 = 7/24 → 29.17% to 41.67%;
pooled: alpha 13/26 = 50.00%, bravo 13/23 = 56.52%, golf 14/26 = 53.85%,
hotel 13/24 = 54.17%, india 13/26, juliet 5/18 = 27.78%, kilo 13/25 =
52.00% → 27.78% to 56.52%; all common.

**class C** (charlie): median 0/1 = 0.00%, rare; pooled 0/1, rare; N/A 1
in 1.

## §14.6 criteria

| Stratum | Co-ownership: denominator, excluded, measured | Target scoping: denominator, excluded, measured |
|---|---|---|
| application | 9 defined; excluded foxtrot; median 1/3 = 33.33% common, pooled 16/34 = 47.06% common | scored alpha, bravo, delta, foxtrot, hotel, india, juliet, kilo = 8; excluded cert-manager (undefined) and golf (unscored); changed alpha, bravo, delta = 3 of 8 |
| configured application | 2 defined; none excluded; median 1/5 = 20.00% inconclusive, pooled 2/6 = 33.33% common | scored delta = 1; excluded cert-manager; 1 of 1 changed |
| unconfigured application | 7 defined; excluded foxtrot; median 1/3 common, pooled 14/28 = 50.00% common | scored 7; excluded golf; changed alpha, bravo = 2 of 7 |

## Labels added at the repair of 254b408

The figures above are unchanged. Three labels are worked by hand here as
well. Golf's boolean names its one admitted target and its cause, "unscored:
golf-10 unscored by the checker". Foxtrot's exclusion from the co-ownership
denominator carries its reason, "N/A: no admitted target has a root". Every
group of fewer than four repositories has its bands marked descriptive
(§14.4): the configured application group, two repositories, reads
"inconclusive, descriptive" for its median and "common, descriptive" for its
pooled rate; class B, class D, class C and the composition rows other than
"CLI tools" are descriptive too, each with fewer than four repositories.
Class A and row "CLI tools", five repositories each, the unconfigured
application group, eight, and the application set, ten, are not. A group
with one
repository with a defined rate reads "N/A: 1 repository with a defined rate
in a stratum of 1" (§14.2).

## Admitted beside preflight-passing, added at the repair of 2b52978

ADR-0005, point 4: "Every denominator states the admitted count beside the
preflight-passing count." Every row of the collection record is accepted
and every target admitted, so each repository's preflight-passing and
admitted target counts agree; counted by hand from the targets above:

| Group | Admitted repositories, targets | Preflight-passing repositories, targets, of |
|---|---|---|
| application | 10 (alpha, bravo, cert-manager, delta, foxtrot, golf, hotel, india, juliet, kilo), 13 (alpha 1, bravo 2, cert-manager 1, delta 3, foxtrot 1, golf 1, hotel 1, india 1, juliet 1, kilo 1) | 10, 13, the application set itself |
| configured application | 2 (cert-manager, delta), 4 (1 + 3) | 10, 13, of the application set, since configuration presence is read from admitted attempts |
| unconfigured application | 8, 9 (13 − 4) | 10, 13, of the application set |

The denominators themselves are unchanged: 9, 2 and 7 repositories with a
defined rate; 8, 1 and 7 with a scored boolean.
