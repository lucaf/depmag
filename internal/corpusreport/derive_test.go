package main

import (
	"math/big"
	"strings"
	"testing"
)

// Every expected value below was worked by hand from §14.2, §14.5, §14.6 and
// ADR-0005 and is written as a literal; none is computed by the code under
// test. Reused from candidate/corpus-report at e6793a69 after inspection,
// with the adversarial band cases of CORPUS-REPORT-PLAN.md §6 and the
// coinciding-quantities case of §5 added.

func meta(name, class string) RepoMeta {
	agg := ". ./..."
	switch {
	case class == "C":
		agg = "none: class C, the target is already ./..."
	case name == "cert-manager":
		agg = "exception (§14.5)"
	}
	return RepoMeta{Repository: name, Class: class, Composition: "row-" + class, Origin: "landscape", Preflight: 1, Aggregate: agg}
}

func tgt(repo, id string, roots, co int, configured bool) TargetRow {
	cfg := "none"
	if configured {
		cfg = "digest-" + repo
	}
	return TargetRow{Target: id, Repository: repo, Configured: configured, Config: cfg, OwnershipComplete: true,
		Retention: Retention{Roots: roots, ThroughAnotherRoot: co, NotRetained: roots - co}}
}

func comp(repo, id, outcome string, aggExt, targetExt int, status string) ComparisonRow {
	return ComparisonRow{Target: id, Repository: repo, Outcome: outcome, AggregateExternal: aggExt, TargetExternal: targetExt, RatioStatus: status}
}

func mustDerive(t *testing.T, m []RepoMeta, ts []TargetRow, cs []ComparisonRow) *Derived {
	t.Helper()
	d, err := derive(m, ts, cs)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func stratumNamed(t *testing.T, d *Derived, name string) StratumResult {
	t.Helper()
	for _, s := range d.Strata {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("no stratum %q", name)
	return StratumResult{}
}

func repoNamed(t *testing.T, d *Derived, name string) RepoResult {
	t.Helper()
	for _, r := range d.Repos {
		if r.Repository == name {
			return r
		}
	}
	t.Fatalf("no repository %q", name)
	return RepoResult{}
}

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic(s)
	}
	return r
}

func eqRat(a, b *big.Rat) bool { return a != nil && b != nil && a.Cmp(b) == 0 }

func TestMedianIsExact(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{[]string{"1/3", "3/4", "1/2", "2/3"}, "7/12"},
		{[]string{"5", "1", "3"}, "3"},
		{[]string{"296/263", "296/159"}, "62456/41817"},
		{[]string{"2/7"}, "2/7"},
	} {
		var vs []*big.Rat
		for _, s := range c.in {
			vs = append(vs, rat(s))
		}
		got, ok := median(vs)
		if !ok || !eqRat(got, rat(c.want)) {
			t.Errorf("median %v = %v, want %s", c.in, got, c.want)
		}
	}
	if _, ok := median(nil); ok {
		t.Error("the median of nothing is defined")
	}
}

// TestBands (plan §6): §14.2's bands from exact unrounded values. 1/10 and
// 1/4 exactly are inconclusive, both boundaries belonging to that band;
// 2499/10000 is 24.99%, inconclusive, and 2501/10000 is 25.01%, common;
// 999/10000 is 9.99%, rare, and 1001/10000 is 10.01%, inconclusive; a value
// that prints as 25.00% after rounding is banded from its exact value.
func TestBands(t *testing.T) {
	for in, want := range map[string]string{
		"0": "rare", "99/1000": "rare", "999/10000": "rare", "1001/10000": "inconclusive",
		"1/10": "inconclusive", "1/4": "inconclusive", "2/8": "inconclusive",
		"2499/10000": "inconclusive", "2501/10000": "common", "251/1000": "common", "1": "common",
		// 250004/1000000 = 25.0004% prints as 25.00% and is common;
		// 249996/1000000 = 24.9996% prints as 25.00% and is inconclusive.
		"250004/1000000": "common", "249996/1000000": "inconclusive",
		// 99996/1000000 = 9.9996% prints as 10.00% and is rare.
		"99996/1000000": "rare",
	} {
		if got := band(rat(in)); got != want {
			t.Errorf("band(%s) = %s, want %s", in, got, want)
		}
	}
	for in, want := range map[string]string{"250004/1000000": "25.00%", "249996/1000000": "25.00%", "99996/1000000": "10.00%", "2499/10000": "24.99%"} {
		if got := pct(rat(in)); got != want {
			t.Errorf("pct(%s) = %s, want %s", in, got, want)
		}
	}
}

// TestRepositoryIsTheUnit: one repository's targets cannot outweigh two
// others (ADR-0005 point 2), and a repository's rate is the pooled ratio over
// its targets, not a mean of their rates (point 3).
func TestRepositoryIsTheUnit(t *testing.T) {
	m := []RepoMeta{meta("big", "B"), meta("s1", "A"), meta("s2", "A")}
	var ts []TargetRow
	for i := 0; i < 10; i++ {
		ts = append(ts, tgt("big", "big-"+string(rune('a'+i)), 10, 10, false))
	}
	ts = append(ts, tgt("s1", "s1-1", 10, 0, false), tgt("s2", "s2-1", 10, 0, false))
	d := mustDerive(t, m, ts, nil)
	app := stratumNamed(t, d, "application")
	if !eqRat(app.Median, rat("0")) || app.MedianBand != "rare" {
		t.Errorf("median %v (%s), want 0 (rare)", app.Median, app.MedianBand)
	}
	if *app.Pooled != (Frac{100, 120}) || app.PooledBand != "common" {
		t.Errorf("pooled %v (%s), want 100/120 (common)", app.Pooled, app.PooledBand)
	}
	if app.Disagreement != "yes: median rare, pooled common" {
		t.Errorf("disagreement %q", app.Disagreement)
	}
	d = mustDerive(t, []RepoMeta{meta("r", "B")}, []TargetRow{tgt("r", "r-1", 10, 9, false), tgt("r", "r-2", 90, 0, false)}, nil)
	if r := repoNamed(t, d, "r"); *r.Rate != (Frac{9, 100}) || r.Admitted != 2 {
		t.Errorf("rate %v over %d targets, want 9/100 over 2", r.Rate, r.Admitted)
	}
}

// TestZeroRootRepositories: a target with no roots contributes to neither side;
// a repository with no roots stays listed, at N/A, outside the median's
// denominator only, and is never 0% (ADR-0005 point 5).
func TestZeroRootRepositories(t *testing.T) {
	m := []RepoMeta{meta("a", "A"), meta("b", "A"), meta("z", "A")}
	ts := []TargetRow{tgt("a", "a-1", 2, 1, false), tgt("a", "a-2", 0, 0, false), tgt("b", "b-1", 4, 1, false), tgt("z", "z-1", 0, 0, false)}
	d := mustDerive(t, m, ts, nil)
	if r := repoNamed(t, d, "a"); *r.Rate != (Frac{1, 2}) || r.ZeroRoot != 1 || r.Admitted != 2 {
		t.Errorf("a: rate %v, zero-root %d, admitted %d; want 1/2, 1, 2", r.Rate, r.ZeroRoot, r.Admitted)
	}
	z := repoNamed(t, d, "z")
	if z.Rate != nil || z.Admitted != 1 {
		t.Errorf("z: rate %v admitted %d, want N/A and 1", z.Rate, z.Admitted)
	}
	app := stratumNamed(t, d, "application")
	if !eqRat(app.Median, rat("3/8")) || strings.Join(app.Defined, ",") != "a,b" || strings.Join(app.Undefined, ",") != "z" {
		t.Errorf("median %v over %v, undefined %v; want 3/8 over a,b, undefined z", app.Median, app.Defined, app.Undefined)
	}
	if strings.Join(app.Members, ",") != "a,b,z" {
		t.Errorf("members %v: the zero-root repository left the sample record", app.Members)
	}
	if *app.Pooled != (Frac{2, 6}) {
		t.Errorf("pooled %v, want 2/6", app.Pooled)
	}
	d = mustDerive(t, []RepoMeta{meta("z", "A")}, []TargetRow{tgt("z", "z-1", 0, 0, false)}, nil)
	if app := stratumNamed(t, d, "application"); app.Median != nil || app.Pooled != nil || app.MedianBand != "N/A" {
		t.Errorf("an all-zero-root stratum has median %v, pooled %v, band %s", app.Median, app.Pooled, app.MedianBand)
	}
}

// TestSensitivity: leave-one-repository-out within the stratum, N/A with the
// stratum's size below four repositories with the rate defined.
func TestSensitivity(t *testing.T) {
	m := []RepoMeta{meta("a", "A"), meta("b", "A"), meta("c", "A"), meta("d", "A"), meta("z", "A"), meta("x", "B"), meta("y", "B")}
	ts := []TargetRow{tgt("a", "a-1", 10, 1, false), tgt("b", "b-1", 10, 2, false), tgt("c", "c-1", 10, 3, false),
		tgt("d", "d-1", 10, 4, false), tgt("z", "z-1", 0, 0, false), tgt("x", "x-1", 10, 5, false), tgt("y", "y-1", 0, 0, false)}
	d := mustDerive(t, m, ts, nil)
	a := stratumNamed(t, d, "class A")
	if a.Sensitivity != "defined: 4 left out in turn" {
		t.Fatalf("class A sensitivity %q", a.Sensitivity)
	}
	// Leaving out a, b, c, d: medians 3/10, 3/10, 2/10, 2/10; pooled 9/30,
	// 8/30, 7/30, 6/30.
	want := map[string][2]string{"a": {"3/10", "9/30"}, "b": {"3/10", "8/30"}, "c": {"1/5", "7/30"}, "d": {"1/5", "6/30"}}
	var leftOut []string
	for _, l := range d.Sensitivity {
		if l.Stratum != "class A" {
			continue
		}
		leftOut = append(leftOut, l.LeftOut)
		w := want[l.LeftOut]
		if !eqRat(l.Median, rat(w[0])) || l.Pooled.String() != w[1] {
			t.Errorf("leaving out %s: median %v pooled %v, want %s and %s", l.LeftOut, l.Median, l.Pooled, w[0], w[1])
		}
	}
	// The rows are one per defined repository, each left out once.
	if strings.Join(leftOut, ",") != "a,b,c,d" || !eqRat(a.LOOMedianLo, rat("1/5")) || !eqRat(a.LOOMedianHi, rat("3/10")) {
		t.Errorf("rows leaving out %v, median range %v–%v; want a,b,c,d and 1/5–3/10", leftOut, a.LOOMedianLo, a.LOOMedianHi)
	}
	if !eqRat(a.LOOPooledLo, rat("1/5")) || !eqRat(a.LOOPooledHi, rat("3/10")) {
		t.Errorf("pooled range %v–%v, want 1/5–3/10", a.LOOPooledLo, a.LOOPooledHi)
	}
	if b := stratumNamed(t, d, "class B"); b.Sensitivity != "N/A: 1 repository with a defined rate in a stratum of 2" {
		t.Errorf("class B sensitivity %q", b.Sensitivity)
	}
	if app := stratumNamed(t, d, "application"); app.Sensitivity != "defined: 5 left out in turn" {
		t.Errorf("application sensitivity %q", app.Sensitivity)
	}
	d = mustDerive(t, []RepoMeta{meta("a", "A"), meta("b", "A"), meta("c", "A"), meta("z", "A")},
		[]TargetRow{tgt("a", "a-1", 1, 1, false), tgt("b", "b-1", 1, 1, false), tgt("c", "c-1", 1, 1, false), tgt("z", "z-1", 0, 0, false)}, nil)
	if a := stratumNamed(t, d, "class A"); a.Sensitivity != "N/A: 3 repositories with a defined rate in a stratum of 4" || a.LOOMedianLo != nil {
		t.Errorf("four members, three defined: %q", a.Sensitivity)
	}
	d = mustDerive(t, []RepoMeta{meta("a", "A"), meta("b", "A"), meta("c", "A")},
		[]TargetRow{tgt("a", "a-1", 1, 1, false), tgt("b", "b-1", 1, 1, false), tgt("c", "c-1", 1, 1, false)}, nil)
	if a := stratumNamed(t, d, "class A"); a.Sensitivity != "N/A: 3 repositories with a defined rate in a stratum of 3" || a.LOOMedianLo != nil {
		t.Errorf("three repositories: %q", a.Sensitivity)
	}
}

// TestClassCAndConfigurationAreSeparate: class C is never in the application
// figures, and configured and unconfigured repositories are each their own
// stratum.
func TestClassCAndConfigurationAreSeparate(t *testing.T) {
	m := []RepoMeta{meta("lib", "C"), meta("cfg", "D"), meta("plain", "A"), meta("mix", "B")}
	ts := []TargetRow{tgt("lib", "lib-1", 10, 10, false), tgt("cfg", "cfg-1", 10, 5, true), tgt("plain", "plain-1", 10, 1, false),
		tgt("mix", "mix-1", 10, 2, true), tgt("mix", "mix-2", 10, 2, false)}
	d := mustDerive(t, m, ts, nil)
	app := stratumNamed(t, d, "application")
	if strings.Join(app.Members, ",") != "cfg,plain,mix" {
		t.Errorf("application members %v", app.Members)
	}
	if *app.Pooled != (Frac{10, 40}) {
		t.Errorf("application pooled %v, want 10/40 without the library", app.Pooled)
	}
	if c := stratumNamed(t, d, "class C"); c.Kind != "library_aggregate" || strings.Join(c.Members, ",") != "lib" || *c.Pooled != (Frac{10, 10}) {
		t.Errorf("class C stratum %+v", c)
	}
	for name, members := range map[string]string{"configured application": "cfg", "unconfigured application": "plain", "mixed application": "mix"} {
		if s := stratumNamed(t, d, name); strings.Join(s.Members, ",") != members {
			t.Errorf("%s: %v, want %s", name, s.Members, members)
		}
	}
	if r := repoNamed(t, d, "lib"); r.Stratum != "library_aggregate" || r.Scoping != "not_applicable: class C" || r.RatioSummary != "not_applicable: class C" {
		t.Errorf("library row %+v", r)
	}
}

// TestRatioSummaries: §14.5's aggregate/target per comparison, exact, and the
// repository's median and range of its defined ratios with both counts.
func TestRatioSummaries(t *testing.T) {
	m := []RepoMeta{meta("ctr", "B"), meta("etcd", "D"), meta("empty", "A"), meta("cert-manager", "D"), meta("lib", "C")}
	ts := []TargetRow{tgt("ctr", "ctr-1", 1, 0, false), tgt("ctr", "ctr-2", 1, 0, false), tgt("ctr", "ctr-3", 1, 0, false),
		tgt("ctr", "ctr-4", 0, 0, false), tgt("etcd", "etcd-1", 1, 0, true), tgt("etcd", "etcd-2", 1, 0, true),
		tgt("empty", "empty-1", 0, 0, false), tgt("cert-manager", "cm-1", 1, 0, true), tgt("lib", "lib-1", 1, 0, false)}
	cs := []ComparisonRow{
		comp("ctr", "ctr-1", "changed", 581, 555, "defined"), comp("ctr", "ctr-2", "changed", 581, 287, "defined"),
		comp("ctr", "ctr-3", "changed", 581, 34, "defined"),
		comp("ctr", "ctr-4", "changed", 581, 0, "N/A: target has zero external package surface"),
		comp("etcd", "etcd-1", "changed", 296, 263, "defined"), comp("etcd", "etcd-2", "changed", 296, 159, "defined"),
		comp("empty", "empty-1", "unchanged", 0, 0, "N/A: aggregate has zero external package surface"),
		{Target: "cm-1", Repository: "cert-manager", Outcome: "undefined", RatioStatus: "undefined: §14.5 exception"},
		{Target: "lib-1", Repository: "lib", Outcome: "not_applicable", RatioStatus: "not_applicable: class C"},
	}
	d := mustDerive(t, m, ts, cs)
	ctr := repoNamed(t, d, "ctr")
	if ctr.RatioSummary != "defined" || ctr.RatioDefined != 3 || ctr.RatioUndefined != 1 ||
		!eqRat(ctr.RatioMedian, rat("581/287")) || *ctr.RatioMin != (Frac{581, 555}) || *ctr.RatioMax != (Frac{581, 34}) {
		t.Errorf("ctr: %s %d/%d median %v range %v–%v", ctr.RatioSummary, ctr.RatioDefined, ctr.RatioUndefined, ctr.RatioMedian, ctr.RatioMin, ctr.RatioMax)
	}
	if ctr.RatioUndefinedWhy != "1 × N/A: target has zero external package surface" {
		t.Errorf("ctr undefined: %q", ctr.RatioUndefinedWhy)
	}
	if e := repoNamed(t, d, "etcd"); !eqRat(e.RatioMedian, rat("62456/41817")) || *e.RatioMin != (Frac{296, 263}) || *e.RatioMax != (Frac{296, 159}) {
		t.Errorf("etcd: median %v range %v–%v", e.RatioMedian, e.RatioMin, e.RatioMax)
	}
	if e := repoNamed(t, d, "empty"); e.RatioSummary != "none: aggregate has zero external package surface" || e.RatioMedian != nil || e.RatioDefined != 0 || e.RatioUndefined != 1 {
		t.Errorf("empty: %+v", e)
	}
	if c := repoNamed(t, d, "cert-manager"); !strings.HasPrefix(c.RatioSummary, "undefined: §14.5 exception") || c.RatioMedian != nil || c.RatioUndefined != 1 {
		t.Errorf("cert-manager: %+v", c)
	}
}

// TestScopingBoolean: ADR-0005's per-repository boolean and its denominator.
// A changed target makes the repository changed whatever its ratio; an
// unscored target with none changed excludes the repository; the exception
// is excluded and never counted unchanged; a repository whose only changed
// target is unscored elsewhere is still changed.
func TestScopingBoolean(t *testing.T) {
	m := []RepoMeta{meta("one", "A"), meta("two", "B"), meta("three", "B"), meta("cert-manager", "D"), meta("lib", "C"), meta("four", "B")}
	ts := []TargetRow{tgt("one", "one-1", 1, 0, false), tgt("two", "two-1", 1, 0, false), tgt("two", "two-2", 1, 0, false),
		tgt("three", "three-1", 1, 0, false), tgt("three", "three-2", 1, 0, false), tgt("cert-manager", "cm-1", 1, 0, true),
		tgt("lib", "lib-1", 1, 0, false), tgt("four", "four-1", 1, 0, false), tgt("four", "four-2", 1, 0, false)}
	cs := []ComparisonRow{
		comp("one", "one-1", "unchanged", 5, 5, "defined"),
		comp("two", "two-1", "unchanged", 9, 9, "defined"),
		comp("two", "two-2", "changed", 9, 0, "N/A: target has zero external package surface"),
		comp("three", "three-1", "unchanged", 9, 9, "defined"), comp("three", "three-2", "unscored", 9, 3, "defined"),
		{Target: "cm-1", Repository: "cert-manager", Outcome: "undefined", RatioStatus: "undefined: §14.5 exception"},
		{Target: "lib-1", Repository: "lib", Outcome: "not_applicable", RatioStatus: "not_applicable: class C"},
		// four: one target changed, the other unscored: changed.
		comp("four", "four-1", "changed", 9, 9, "defined"), comp("four", "four-2", "unscored", 9, 3, "defined"),
	}
	d := mustDerive(t, m, ts, cs)
	for name, want := range map[string]string{"one": "unchanged", "two": "changed", "three": "unscored: three-2 unscored by the checker", "four": "changed",
		"cert-manager": "undefined: §14.5 exception", "lib": "not_applicable: class C"} {
		if got := repoNamed(t, d, name).Scoping; got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	var c CriterionRow
	for _, x := range d.Criteria {
		if x.Stratum == "application" && x.Criterion == "target scoping changes attribution" {
			c = x
		}
	}
	if c.Measured != "2 of 3 changed" || c.Denominator != "3 admitted repositories with a scored boolean, beside 5 repositories and 8 targets admitted, and 5 repositories and 5 targets preflight-passing" ||
		c.Excluded != "2: three (unscored: three-2 unscored by the checker),cert-manager (undefined: §14.5 exception)" {
		t.Errorf("criterion %+v", c)
	}
}

func TestIncompleteOwnershipIsRefused(t *testing.T) {
	ts := []TargetRow{tgt("a", "a-1", 1, 1, false)}
	ts[0].OwnershipComplete = false
	if _, err := derive([]RepoMeta{meta("a", "A")}, ts, nil); err == nil {
		t.Error("a target with incomplete ownership entered the statistic")
	}
}

// TestMissingComparisonIsNeverUnchanged: a repository whose admitted target
// has no comparison row is not scored unchanged, whatever its other targets
// say, and the target is named with what it lacks. (readBase refuses such
// tables, crossReferences; derive alone reports the repository unscored.)
func TestMissingComparisonIsNeverUnchanged(t *testing.T) {
	m := []RepoMeta{meta("r", "B"), meta("s", "A")}
	ts := []TargetRow{tgt("r", "r-1", 1, 0, false), tgt("r", "r-2", 1, 0, false), tgt("s", "s-1", 1, 0, false)}
	cs := []ComparisonRow{comp("r", "r-1", "unchanged", 5, 5, "defined"), comp("s", "s-1", "unchanged", 5, 5, "defined")}
	d := mustDerive(t, m, ts, cs)
	r := repoNamed(t, d, "r")
	if r.Scoping != "unscored: r-2 no comparison row" || r.ScopingTargets != 2 || r.ScopingScored != 1 {
		t.Errorf("r: %q, %d scored of %d admitted", r.Scoping, r.ScopingScored, r.ScopingTargets)
	}
	var c CriterionRow
	for _, x := range d.Criteria {
		if x.Stratum == "application" && x.Criterion == "target scoping changes attribution" {
			c = x
		}
	}
	if c.Measured != "0 of 1 changed" || c.Excluded != "1: r (unscored: r-2 no comparison row)" {
		t.Errorf("criterion %+v", c)
	}
	cs[0].Outcome = "changed"
	d = mustDerive(t, m, ts, cs)
	if r := repoNamed(t, d, "r"); r.Scoping != "changed" {
		t.Errorf("with one changed target: %q", r.Scoping)
	}
}

// TestUncountedAdmittedTargetIsAccounted is semantic finding 1's
// counterexample at 254b408: a repository with one validated unchanged
// target and one runner-admitted target the command could not validate was
// scored unchanged over the reduced set. Every admitted target is in the
// boolean and the rate: unchanged needs every one; a validated changed
// target is changed whatever the other lacks; the rate is unavailable,
// naming the target, and the repository adds nothing to the pooled rate.
func TestUncountedAdmittedTargetIsAccounted(t *testing.T) {
	m := []RepoMeta{meta("r", "B"), meta("s", "A"), meta("u", "A"), meta("v", "A")}
	ts := []TargetRow{tgt("r", "r-1", 4, 1, false), tgt("s", "s-1", 2, 1, false), tgt("u", "u-1", 2, 2, false), tgt("v", "v-1", 2, 0, false)}
	cs := []ComparisonRow{comp("r", "r-1", "unchanged", 5, 5, "defined"), comp("s", "s-1", "unchanged", 5, 5, "defined"),
		comp("u", "u-1", "unchanged", 5, 5, "defined"), comp("v", "v-1", "unchanged", 5, 5, "defined")}
	admitted := []AdmittedTarget{
		{Target: "r-1", Repository: "r", Configured: "false"},
		{Target: "r-2", Repository: "r", Configured: "false", Why: "findings on its admitted attempt r-2/001"},
		{Target: "s-1", Repository: "s", Configured: "false"}, {Target: "u-1", Repository: "u", Configured: "false"},
		{Target: "v-1", Repository: "v", Configured: "false"},
	}
	d, err := deriveWith(m, admitted, ts, cs)
	if err != nil {
		t.Fatal(err)
	}
	r := repoNamed(t, d, "r")
	if r.Scoping != "unscored: r-2 target not validated: findings on its admitted attempt r-2/001" || r.ScopingTargets != 2 || r.ScopingScored != 1 {
		t.Errorf("r: %q, %d scored of %d admitted", r.Scoping, r.ScopingScored, r.ScopingTargets)
	}
	if r.Rate != nil || r.RateWhy != "unavailable: admitted targets not validated: r-2" || r.Admitted != 2 || r.Validated != 1 {
		t.Errorf("r: rate %v %q, %d admitted, %d validated", r.Rate, r.RateWhy, r.Admitted, r.Validated)
	}
	var app StratumResult
	for _, s := range d.Strata {
		if s.Name == "application" {
			app = s
		}
	}
	// s 1/2, u 2/2, v 0/2 defined; r unavailable and out of both figures.
	if app.Pooled == nil || app.Pooled.String() != "3/6" || strings.Join(app.Undefined, ",") != "r" {
		t.Errorf("application: pooled %v, undefined %v; want 3/6 without r", app.Pooled, app.Undefined)
	}
	cs[0].Outcome = "changed"
	d, _ = deriveWith(m, admitted, ts, cs)
	if r := repoNamed(t, d, "r"); r.Scoping != "changed" || r.ScopingChanged != 1 {
		t.Errorf("with the validated target changed: %q", r.Scoping)
	}
}

// TestRepositoryBooleanNamesEachCause: an unscored repository names every
// admitted target without a validated scored comparison and what it lacks.
func TestRepositoryBooleanNamesEachCause(t *testing.T) {
	m := []RepoMeta{meta("r", "B")}
	ts := []TargetRow{tgt("r", "r-1", 1, 0, false), tgt("r", "r-2", 1, 0, false), tgt("r", "r-3", 1, 0, false), tgt("r", "r-4", 1, 0, false),
		tgt("r", "r-5", 1, 0, false), tgt("r", "r-6", 1, 0, false)}
	cs := []ComparisonRow{comp("r", "r-1", "unchanged", 5, 5, "defined"), comp("r", "r-2", "unscored", 5, 5, "defined"),
		comp("r", "r-3", "refused", 5, 5, "defined"), comp("r", "r-4", "checker_failure", 5, 5, "defined"),
		comp("r", "r-5", "unauthenticated", 5, 5, "defined"), comp("r", "r-6", "unavailable", 5, 5, "N/A: no aggregate available")}
	d := mustDerive(t, m, ts, cs)
	want := "unscored: r-2 unscored by the checker; r-3 refused by the checker; r-4 checker failure; r-5 comparison not authenticated; r-6 no validated aggregate"
	if r := repoNamed(t, d, "r"); r.Scoping != want {
		t.Errorf("r: %q\nwant %q", r.Scoping, want)
	}
}

// TestMixedRepositoryIsInNeitherPart: a repository whose admitted targets
// are configured and unconfigured is one repository observation, mixed,
// named in both separated criteria as excluded, and in neither part.
func TestMixedRepositoryIsInNeitherPart(t *testing.T) {
	m := []RepoMeta{meta("r", "B"), meta("s", "A")}
	ts := []TargetRow{tgt("r", "r-1", 2, 1, true), tgt("r", "r-2", 2, 1, false), tgt("s", "s-1", 2, 1, false)}
	cs := []ComparisonRow{comp("r", "r-1", "changed", 5, 5, "defined"), comp("r", "r-2", "unchanged", 5, 5, "defined"), comp("s", "s-1", "unchanged", 5, 5, "defined")}
	d := mustDerive(t, m, ts, cs)
	if r := repoNamed(t, d, "r"); r.Configured != "mixed" || r.Rate == nil || r.Rate.String() != "2/4" {
		t.Errorf("r: %q, rate %v", r.Configured, r.Rate)
	}
	for _, c := range d.Criteria {
		if c.Stratum == "application" {
			if strings.Contains(c.Excluded, "mixed") {
				t.Errorf("the combined reading excludes the mixed repository: %+v", c)
			}
			continue
		}
		if !strings.Contains(c.Excluded, "r (mixed: admitted targets with a configuration present and with none, so it is in neither homogeneous part)") {
			t.Errorf("%s %s does not name r's exclusion: %q", c.Stratum, c.Criterion, c.Excluded)
		}
	}
	for _, s := range d.Strata {
		if (s.Name == "configured application" || s.Name == "unconfigured application") && containsString(s.Members, "r") {
			t.Errorf("%s holds the mixed repository", s.Name)
		}
	}
}

// TestMedianShowsItsMiddleObservations: the median is the middle value of an
// odd count and the arithmetic mean of the two middle values of an even
// count, and it carries the observations it is read from; a tie among the
// middles keeps the input order.
func TestMedianShowsItsMiddleObservations(t *testing.T) {
	obs := func(pairs ...string) []Obs {
		var out []Obs
		for i := 0; i < len(pairs); i += 2 {
			out = append(out, Obs{pairs[i], rat(pairs[i+1]), pairs[i+1]})
		}
		return out
	}
	m, mids := medianObs(obs("a", "1/3", "b", "3/4", "c", "1/2"))
	if !eqRat(m, rat("1/2")) || middles(mids) != "c 1/2" {
		t.Errorf("odd: %v from %q, want 1/2 from c", m, middles(mids))
	}
	m, mids = medianObs(obs("a", "1/3", "b", "3/4", "c", "1/2", "d", "2/3"))
	if !eqRat(m, rat("7/12")) || middles(mids) != "c 1/2; d 2/3" {
		t.Errorf("even: %v from %q, want 7/12 from c 1/2; d 2/3", m, middles(mids))
	}
	// An even count with a tie at the middle: 1/4, 1/2, 1/2, 3/4; the two
	// middles are the tied observations in input order, b then c, and the
	// median is 1/2.
	m, mids = medianObs(obs("b", "1/2", "a", "1/4", "c", "1/2", "d", "3/4"))
	if !eqRat(m, rat("1/2")) || middles(mids) != "b 1/2; c 1/2" {
		t.Errorf("tie: %v from %q, want 1/2 from b 1/2; c 1/2", m, middles(mids))
	}
}

// TestBandsAreReadOffUnroundedValues: an even-sized stratum whose two middle
// rates straddle §14.2's 10% boundary. The band is read off the exact mean,
// and a mean that prints as 10.00% after rounding is still below 10%.
func TestBandsAreReadOffUnroundedValues(t *testing.T) {
	m := []RepoMeta{meta("a", "A"), meta("b", "A"), meta("c", "A"), meta("d", "A")}
	ts := []TargetRow{tgt("a", "a-1", 100, 1, false), tgt("b", "b-1", 100, 9, false), tgt("c", "c-1", 100, 12, false), tgt("d", "d-1", 100, 30, false)}
	s := stratumNamed(t, mustDerive(t, m, ts, nil), "class A")
	if !eqRat(s.Median, rat("21/200")) || s.MedianBand != "inconclusive" || s.MedianMiddle != "b 9/100; c 12/100" {
		t.Errorf("median %v (%s) from %q; want 21/200 (inconclusive) from b 9/100; c 12/100", s.Median, s.MedianBand, s.MedianMiddle)
	}
	ts = []TargetRow{tgt("a", "a-1", 100, 1, false), tgt("b", "b-1", 200000, 19990, false), tgt("c", "c-1", 10, 1, false), tgt("d", "d-1", 100, 30, false)}
	s = stratumNamed(t, mustDerive(t, m, ts, nil), "class A")
	if !eqRat(s.Median, rat("3999/40000")) || pct(s.Median) != "10.00%" || s.MedianBand != "rare" {
		t.Errorf("median %v printed %s, band %s; want 3999/40000 printed 10.00%%, rare", s.Median, pct(s.Median), s.MedianBand)
	}
	// Middles 2499/10000 and 2501/10000: the mean is exactly 1/4, printed
	// 25.00%, inconclusive; a stratum of one at 2501/10000 is common.
	ts = []TargetRow{tgt("a", "a-1", 10000, 1, false), tgt("b", "b-1", 10000, 2499, false), tgt("c", "c-1", 10000, 2501, false), tgt("d", "d-1", 10000, 9999, false)}
	s = stratumNamed(t, mustDerive(t, m, ts, nil), "class A")
	if !eqRat(s.Median, rat("1/4")) || pct(s.Median) != "25.00%" || s.MedianBand != "inconclusive" {
		t.Errorf("median %v printed %s, band %s; want 1/4 printed 25.00%%, inconclusive", s.Median, pct(s.Median), s.MedianBand)
	}
	s = stratumNamed(t, mustDerive(t, m[:1], []TargetRow{tgt("a", "a-1", 10000, 2501, false)}, nil), "class A")
	if s.MedianBand != "common" || s.PooledBand != "common" {
		t.Errorf("2501/10000 is banded %s and %s, want common", s.MedianBand, s.PooledBand)
	}
}

// A stratum whose repositories mix configured and unconfigured results is
// reported whole, labelled mixed, and in one part per status, each with its
// own floor; a stratum of one status is labelled homogeneous and not split.
func TestStrataSplitByConfiguration(t *testing.T) {
	repo := func(name, class, row, configured string, co, roots int64) RepoResult {
		return RepoResult{Repository: name, Class: class, Composition: row, Configured: configured, Stratum: "application",
			Admitted: 1, Validated: 1, CoOwned: int(co), Roots: int(roots), Rate: &Frac{co, roots}}
	}
	repos := []RepoResult{
		repo("a1", "A", "r", "configured", 1, 2), repo("a2", "A", "r", "configured", 1, 3), repo("a3", "A", "r", "configured", 1, 4),
		repo("a4", "A", "r", "configured", 1, 5), repo("a5", "A", "r", "unconfigured", 1, 10),
		repo("b1", "B", "s", "unconfigured", 1, 2),
	}
	got := map[string]stratumDef{}
	var order []string
	for _, s := range strata(repos) {
		got[s.name] = s
		order = append(order, s.name)
	}
	want := []string{"application", "class A", "class A, configured", "class A, unconfigured", "class B", "row: r",
		"row: r, configured", "row: r, unconfigured", "row: s", "configured application", "unconfigured application", "class C"}
	if strings.Join(order, "|") != strings.Join(want, "|") {
		t.Fatalf("strata %q, want %q", order, want)
	}
	if c := got["class A"].configuration; c != "split: class A, configured; class A, unconfigured" {
		t.Fatalf("class A is labelled %q", c)
	}
	if c := got["application"].configuration; c != "split: configured application; unconfigured application" {
		t.Fatalf("the mixed application set is labelled %q", c)
	}
	for _, s := range strata(repos[:4]) {
		if s.name == "application" && s.configuration != "homogeneous: configuration present" {
			t.Fatalf("an all-configured application set is labelled %q", s.configuration)
		}
	}
	if c := got["class B"].configuration; c != "homogeneous: configuration absent" {
		t.Fatalf("class B is labelled %q", c)
	}
	if c := got["class C"].configuration; c != "no repositories" {
		t.Fatalf("an empty class C is labelled %q", c)
	}
	if m := strings.Join(got["class A, configured"].members, ","); m != "a1,a2,a3,a4" {
		t.Fatalf("class A's configured part is %s", m)
	}
	s, loo := stratum("class A, configured", "application", got["class A, configured"].members, repos)
	if !strings.HasPrefix(s.Sensitivity, "defined: 4") || len(loo) != 4 {
		t.Fatalf("class A's configured part: %q, %d rows", s.Sensitivity, len(loo))
	}
	s, loo = stratum("class A, unconfigured", "application", got["class A, unconfigured"].members, repos)
	if s.Sensitivity != "N/A: 1 repository with a defined rate in a stratum of 1" || loo != nil {
		t.Fatalf("class A's unconfigured part: %q, %d rows", s.Sensitivity, len(loo))
	}
}
