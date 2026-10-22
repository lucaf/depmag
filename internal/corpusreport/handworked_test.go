package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The hand-worked store of CORPUS-REPORT-PLAN.md §6. Its expected values
// are in testdata/handworked/EXPECTED.md with their arithmetic, calculated
// by hand before the implementation ran, and repeated here as literals.

const (
	hwPinE = "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"
	hwPinF = "ffffffffffffffffffffffffffffffffffffffff"
	hwPin0 = "0000000000000000000000000000000000000000"
	hwPin1 = "1111111111111111111111111111111111111111"
	hwPin2 = "2222222222222222222222222222222222222222"
	hwPin3 = "3333333333333333333333333333333333333333"
	hwPin4 = "4444444444444444444444444444444444444444"
)

func hwSpec() *fxSpec {
	app := func(name, class, pin, row string) *fxRepo {
		return &fxRepo{name: name, class: class, pin: pin, aggWorkdir: ".", aggPatterns: []string{"./..."}, composition: row}
	}
	alpha := app("alpha", "A", fxPinA, "CLI tools")
	bravo := app("bravo", "B", fxPinB, "services / APIs")
	charlie := &fxRepo{name: "charlie", class: "C", pin: fxPinC, composition: "libraries"}
	delta := app("delta", "D", fxPinD, "multi-binary or monorepo")
	cm := &fxRepo{name: "cert-manager", class: "D", pin: hwPinE, exception: true, composition: "controller / operator"}
	foxtrot := app("foxtrot", "A", hwPinF, "CLI tools")
	golf := app("golf", "B", hwPin0, "services / APIs")
	hotel := app("hotel", "A", hwPin1, "CLI tools")
	india := app("india", "A", hwPin2, "CLI tools")
	juliet := app("juliet", "B", hwPin3, "services / APIs")
	kilo := app("kilo", "A", hwPin4, "CLI tools")
	fp := func(repo string) []string { return []string{"example.com/" + repo} }
	target := func(id, repo, pattern string, row int, config, verdict string, roots ...map[string]any) *fxTarget {
		return &fxTarget{id: id, repo: repo, workdir: ".", pattern: pattern, row: row, firstParty: fp(repo), gomod: []string{"go.mod"},
			config: config, verdict: verdict, doc: fxDoc([]string{pattern}, fp(repo), nil, config, roots...)}
	}
	agg := func(repo string, n int, config string, roots ...map[string]any) *fxAggregate {
		return &fxAggregate{repo, n, config, fxDoc([]string{"./..."}, fp(repo), nil, config, roots...)}
	}
	hotelRoots := func() []map[string]any {
		return []map[string]any{fxRoot("P", "p/1"), fxRoot("Q", "p/2", "q/1"), fxRoot("R", "r/1"), fxRoot("S", "s/1")}
	}
	indiaRoots := func() []map[string]any { return []map[string]any{fxRoot("P", "p/1"), fxRoot("Q", "p/2")} }
	kiloRoots := func() []map[string]any {
		return []map[string]any{fxRoot("P", "p/1"), fxRoot("Q", "q/1"), fxRoot("R", "p/2")}
	}
	julietRoots := func() []map[string]any {
		k := []string{"k/1"}
		var out []map[string]any
		for i := 1; i <= 9; i++ {
			p := "j" + string(rune('0'+i)) + "/1"
			k = append(k, p)
			out = append(out, fxRoot("J"+string(rune('0'+i)), p))
		}
		return append([]map[string]any{fxRoot("K", k...)}, out...)
	}
	golfL := fxRoot("L", "l/1")
	golfL["retained_via_local"] = []string{"l/1"}
	golfAgg := agg("golf", 1, "none", fxRoot("L", "l/1"), fxRoot("M", "m/1"))
	golfAgg.doc["ownership_complete"] = false
	golfAgg.doc["unresolved_local_boundaries"] = []string{"example.com/elsewhere"}
	cmTarget := target("cert-manager-08", "cert-manager", ".", 8, fxDigestC, "", fxRoot("C", "c/1"))
	cmTarget.workdir, cmTarget.gomod, cmTarget.firstParty = "cmd/c", []string{"cmd/c/go.mod"}, []string{"example.com/cm/c"}
	cmTarget.doc = fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, fxDigestC, fxRoot("C", "c/1"))
	return &fxSpec{
		repos: []*fxRepo{alpha, bravo, charlie, delta, cm, foxtrot, golf, hotel, india, juliet, kilo},
		targets: []*fxTarget{
			target("alpha-01", "alpha", "./cmd/a", 1, "none", "changed", fxRoot("A", "a/1"), fxRoot("B", "a/2", "b/1")),
			target("bravo-02", "bravo", "./cmd/zero", 2, "none", "changed"),
			target("bravo-03", "bravo", "./cmd/b", 3, "none", "changed", fxRoot("X", "x/1"), fxRoot("Y", "y/1", "x/1"), fxRoot("Z", "z/1"), fxRoot("W", "w/1"), fxRoot("V", "v/1")),
			target("charlie-04", "charlie", "./...", 4, "none", "", fxRoot("B", "b/1")),
			target("delta-05", "delta", "./cmd/a", 5, fxDigestE, "changed", fxRoot("A", "a/1"), fxRoot("B", "a/2", "b/1")),
			target("delta-06", "delta", "./cmd/b", 6, fxDigestE, "changed", fxRoot("A", "a/1")),
			target("delta-07", "delta", "./cmd/c", 7, fxDigestW, "changed", fxRoot("B", "b/1"), fxRoot("C", "b/2", "c/1")),
			cmTarget,
			target("foxtrot-09", "foxtrot", "./cmd/f", 9, "none", "unchanged"),
			target("golf-10", "golf", "./cmd/g", 10, "none", "unscored", golfL, fxRoot("M", "m/1")),
			target("hotel-11", "hotel", "./cmd/h", 11, "none", "unchanged", hotelRoots()...),
			target("india-12", "india", "./cmd/i", 12, "none", "unchanged", indiaRoots()...),
			target("juliet-13", "juliet", "./cmd/j", 13, "none", "unchanged", julietRoots()...),
			target("kilo-14", "kilo", "./cmd/k", 14, "none", "unchanged", kiloRoots()...),
		},
		aggregates: []*fxAggregate{
			agg("alpha", 1, "none", fxRoot("A", "a/1", "a/5", "a/3"), fxRoot("B", "a/2", "b/4", "b/1", "b/3", "b/2")),
			agg("bravo", 1, "none", fxRoot("X", "x/1", "y/1"), fxRoot("Y", "x/1"), fxRoot("Z", "z/1"), fxRoot("W", "w/1"), fxRoot("V", "v/1")),
			agg("delta", 1, fxDigestE, fxRoot("A", "a/1", "a/2"), fxRoot("B", "b/1")),
			agg("delta", 2, fxDigestW, fxRoot("A", "a/1", "a/2"), fxRoot("B", "b/1")),
			agg("foxtrot", 1, "none"),
			golfAgg,
			agg("hotel", 1, "none", hotelRoots()...),
			agg("india", 1, "none", indiaRoots()...),
			agg("juliet", 1, "none", julietRoots()...),
			agg("kilo", 1, "none", kiloRoots()...),
		},
		configs: []fxArchivedConfig{
			{fxDigestE, "delta", sConfE, "delta/001"}, {fxDigestW, "delta", sConfW, "delta-07/001"}, {fxDigestC, "cert-manager", sConfC, "cert-manager-08/001"},
		},
	}
}

func TestHandWorkedFixture(t *testing.T) {
	b := hwSpec().render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("the hand-worked store has findings:\n%s", findingsOf(b))
	}
	d, err := deriveBase(b)
	if err != nil {
		t.Fatal(err)
	}
	tables := append(baseTables(b), derivedTables(d)...)
	cellsOf := func(name, key string) map[string]string { return tsvRow(t, tableNamed(t, tables, name), key) }
	check := func(name, key string, want map[string]string) {
		t.Helper()
		got := cellsOf(name, key)
		for col, w := range want {
			if got[col] != w {
				t.Errorf("%s %s %s = %q, want %q", name, key, col, got[col], w)
			}
		}
	}

	// Retention per target (EXPECTED.md, §14.1 table).
	for id, w := range map[string][4]string{
		"alpha-01": {"2", "1", "0", "1"}, "bravo-02": {"0", "0", "0", "0"}, "bravo-03": {"5", "1", "0", "4"}, "charlie-04": {"1", "0", "0", "1"},
		"delta-05": {"2", "1", "0", "1"}, "delta-06": {"1", "0", "0", "1"}, "delta-07": {"2", "1", "0", "1"}, "cert-manager-08": {"1", "0", "0", "1"},
		"foxtrot-09": {"0", "0", "0", "0"}, "golf-10": {"2", "0", "1", "1"}, "hotel-11": {"4", "1", "0", "3"}, "india-12": {"2", "1", "0", "1"},
		"juliet-13": {"10", "9", "0", "1"}, "kilo-14": {"3", "1", "0", "2"},
	} {
		check("targets.tsv", id, map[string]string{"direct_roots": w[0], "retained_through_another_root": w[1], "retained_only_via_local": w[2], "not_retained": w[3]})
	}
	check("targets.tsv", "golf-10", map[string]string{"roots_with_s_local": "1"})

	// Verdicts and ratios per target.
	for id, w := range map[string][5]string{
		"alpha-01":        {"changed", "0", "5", "defined", "8/3"},
		"bravo-02":        {"changed", "0", "6", "N/A: target has zero external package surface", "-"},
		"bravo-03":        {"changed", "1", "1", "defined", "5/5"},
		"charlie-04":      {"not_applicable", "-", "-", "not_applicable: class C", "-"},
		"delta-05":        {"changed", "1", "1", "defined", "3/3"},
		"delta-06":        {"changed", "0", "2", "defined", "3/1"},
		"delta-07":        {"changed", "2", "2", "defined", "3/3"},
		"cert-manager-08": {"undefined", "-", "-", "undefined: §14.5 exception", "-"},
		"foxtrot-09":      {"unchanged", "0", "0", "N/A: aggregate has zero external package surface", "-"},
		"golf-10":         {"unscored", "0", "0", "N/A: aggregate ownership incomplete; excluded from the ratio denominator", "-"},
		"hotel-11":        {"unchanged", "0", "0", "defined", "5/5"},
		"india-12":        {"unchanged", "0", "0", "defined", "2/2"},
		"juliet-13":       {"unchanged", "0", "0", "defined", "10/10"},
		"kilo-14":         {"unchanged", "0", "0", "defined", "3/3"},
	} {
		check("comparisons.tsv", id, map[string]string{"outcome": w[0], "only_in_target": w[1], "only_in_aggregate": w[2], "ratio_status": w[3], "ratio": w[4]})
	}
	check("comparisons.tsv", "golf-10", map[string]string{"exit": "3", "authenticated": "yes"})
	check("comparisons.tsv", "alpha-01", map[string]string{"ratio_decimal": "2.6667", "exit": "1"})
	check("comparisons.tsv", "foxtrot-09", map[string]string{"exit": "0", "aggregate_external": "0", "target_external": "0"})

	// Per repository.
	rep := map[string]map[string]string{
		"alpha":        {"rate": "1/2", "rate_percent": "50.00%", "target_scoping": "changed", "targets_changed": "1", "targets_compared": "1", "ratios_defined": "1", "ratios_undefined": "0", "descriptive_ratio_median": "8/3", "descriptive_ratio_median_decimal": "2.6667", "descriptive_ratio_median_middle": "alpha-01 8/3", "descriptive_ratio_min": "8/3", "descriptive_ratio_max": "8/3", "configuration": "unconfigured"},
		"bravo":        {"rate": "1/5", "rate_percent": "20.00%", "zero_root_targets": "1", "admitted_targets": "2", "target_scoping": "changed", "targets_changed": "2", "ratios_defined": "1", "ratios_undefined": "1", "ratios_undefined_why": "1 × N/A: target has zero external package surface", "descriptive_ratio_median": "1", "descriptive_ratio_median_middle": "bravo-03 5/5"},
		"cert-manager": {"rate": "0/1", "rate_percent": "0.00%", "target_scoping": "undefined: §14.5 exception", "ratios_defined": "0", "ratios_undefined": "1", "descriptive_ratio_summary": "undefined: §14.5 exception; no aggregate ratio", "configuration": "configured"},
		"charlie":      {"stratum": "library_aggregate", "rate": "0/1", "target_scoping": "not_applicable: class C", "descriptive_ratio_summary": "not_applicable: class C", "ratios_defined": "0", "ratios_undefined": "0"},
		"delta":        {"rate": "2/5", "rate_percent": "40.00%", "direct_roots": "5", "co_owned_roots": "2", "target_scoping": "changed", "targets_changed": "3", "targets_compared": "3", "ratios_defined": "3", "ratios_undefined": "0", "descriptive_ratio_median": "1", "descriptive_ratio_median_decimal": "1.0000", "descriptive_ratio_median_middle": "delta-07 3/3", "descriptive_ratio_min": "3/3", "descriptive_ratio_max": "3/1", "configuration": "configured", "configs": sortedDigests(fxDigestE, fxDigestW)},
		"foxtrot":      {"rate": "N/A: no admitted target has a root", "rate_percent": "N/A", "zero_root_targets": "1", "target_scoping": "unchanged", "targets_scored": "1", "ratios_undefined": "1", "ratios_undefined_why": "1 × N/A: aggregate has zero external package surface", "descriptive_ratio_summary": "none: aggregate has zero external package surface"},
		"golf":         {"rate": "0/2", "rate_percent": "0.00%", "retained_only_via_local": "1", "target_scoping": "unscored: golf-10 unscored by the checker", "targets_scored": "0", "targets_compared": "1", "ratios_undefined": "1", "ratios_undefined_why": "1 × N/A: aggregate ownership incomplete; excluded from the ratio denominator", "descriptive_ratio_summary": "none: no defined ratio"},
		"hotel":        {"rate": "1/4", "rate_percent": "25.00%", "target_scoping": "unchanged", "descriptive_ratio_median_middle": "hotel-11 5/5"},
		"india":        {"rate": "1/2", "rate_percent": "50.00%", "target_scoping": "unchanged", "descriptive_ratio_median_middle": "india-12 2/2"},
		"juliet":       {"rate": "9/10", "rate_percent": "90.00%", "target_scoping": "unchanged", "descriptive_ratio_median_middle": "juliet-13 10/10"},
		"kilo":         {"rate": "1/3", "rate_percent": "33.33%", "target_scoping": "unchanged", "descriptive_ratio_median_middle": "kilo-14 3/3"},
	}
	for repo, want := range rep {
		check("repositories.tsv", repo, want)
	}

	// Strata.
	strata := map[string]map[string]string{
		"application": {"descriptive": "no", "configuration": "split: configured application; unconfigured application", "repositories": "alpha,bravo,cert-manager,delta,foxtrot,golf,hotel,india,juliet,kilo",
			"rate_defined": "9: alpha,bravo,cert-manager,delta,golf,hotel,india,juliet,kilo", "rate_undefined": "1: foxtrot",
			"median": "1/3", "median_percent": "33.33%", "median_band": "common", "median_middle": "kilo 1/3",
			"pooled": "16/34", "pooled_percent": "47.06%", "pooled_band": "common", "band_disagreement": "no",
			"sensitivity": "defined: 9 left out in turn", "loo_median_min": "29.17%", "loo_median_max": "36.67%", "loo_median_bands": "common",
			"loo_pooled_min": "29.17%", "loo_pooled_max": "51.72%", "loo_pooled_bands": "common"},
		"class A": {"descriptive": "no", "configuration": "homogeneous: configuration absent", "rate_defined": "4: alpha,hotel,india,kilo", "rate_undefined": "1: foxtrot",
			"median": "5/12", "median_percent": "41.67%", "median_band": "common", "median_middle": "kilo 1/3; alpha 1/2",
			"pooled": "4/11", "pooled_percent": "36.36%", "pooled_band": "common", "band_disagreement": "no",
			"sensitivity": "defined: 4 left out in turn", "loo_median_min": "33.33%", "loo_median_max": "50.00%", "loo_pooled_min": "33.33%", "loo_pooled_max": "42.86%", "loo_pooled_bands": "common"},
		"class B": {"descriptive": "yes", "configuration": "homogeneous: configuration absent", "rate_defined": "3: bravo,golf,juliet", "rate_undefined": "0",
			"median": "1/5", "median_percent": "20.00%", "median_band": "inconclusive", "median_middle": "bravo 1/5",
			"pooled": "10/17", "pooled_percent": "58.82%", "pooled_band": "common", "band_disagreement": "yes: median inconclusive, pooled common",
			"sensitivity": "N/A: 3 repositories with a defined rate in a stratum of 3", "loo_median_min": "-"},
		"class D": {"configuration": "homogeneous: configuration present", "rate_defined": "2: cert-manager,delta",
			"median": "1/5", "median_percent": "20.00%", "median_band": "inconclusive", "median_middle": "cert-manager 0/1; delta 2/5",
			"pooled": "2/6", "pooled_percent": "33.33%", "pooled_band": "common", "band_disagreement": "yes: median inconclusive, pooled common",
			"sensitivity": "N/A: 2 repositories with a defined rate in a stratum of 2"},
		"row: CLI tools":                {"median": "5/12", "pooled": "4/11", "sensitivity": "defined: 4 left out in turn", "configuration": "homogeneous: configuration absent", "descriptive": "no"},
		"row: controller / operator":    {"median": "0", "median_percent": "0.00%", "median_band": "rare", "median_middle": "cert-manager 0/1", "pooled": "0/1", "pooled_band": "rare", "sensitivity": "N/A: 1 repository with a defined rate in a stratum of 1"},
		"row: multi-binary or monorepo": {"median": "2/5", "median_band": "common", "pooled": "2/5", "sensitivity": "N/A: 1 repository with a defined rate in a stratum of 1"},
		"row: services / APIs":          {"median": "1/5", "median_band": "inconclusive", "pooled": "10/17", "band_disagreement": "yes: median inconclusive, pooled common"},
		"configured application":        {"configuration": "homogeneous: configuration present", "repositories": "cert-manager,delta", "median": "1/5", "pooled": "2/6", "band_disagreement": "yes: median inconclusive, pooled common", "descriptive": "yes"},
		"unconfigured application": {"descriptive": "no", "configuration": "homogeneous: configuration absent", "repositories": "alpha,bravo,foxtrot,golf,hotel,india,juliet,kilo", "rate_defined": "7: alpha,bravo,golf,hotel,india,juliet,kilo", "rate_undefined": "1: foxtrot",
			"median": "1/3", "median_percent": "33.33%", "median_band": "common", "median_middle": "kilo 1/3", "pooled": "14/28", "pooled_percent": "50.00%", "pooled_band": "common",
			"sensitivity": "defined: 7 left out in turn", "loo_median_min": "29.17%", "loo_median_max": "41.67%", "loo_pooled_min": "27.78%", "loo_pooled_max": "56.52%", "loo_pooled_bands": "common"},
		"class C": {"kind": "library_aggregate", "repositories": "charlie", "median": "0", "median_band": "rare", "median_middle": "charlie 0/1", "pooled": "0/1", "pooled_band": "rare", "sensitivity": "N/A: 1 repository with a defined rate in a stratum of 1"},
	}
	for name, want := range strata {
		check("strata.tsv", name, want)
	}
	var order []string
	for _, s := range d.Strata {
		order = append(order, s.Name)
	}
	if want := "application|class A|class B|class D|row: CLI tools|row: controller / operator|row: multi-binary or monorepo|row: services / APIs|configured application|unconfigured application|class C"; strings.Join(order, "|") != want {
		t.Errorf("strata %q", order)
	}
	// Leave-one-out rows of the application stratum, by repository left out.
	loo := map[string][2]string{"alpha": {"7/24", "15/32"}, "bravo": {"11/30", "15/29"}, "cert-manager": {"11/30", "16/33"}, "delta": {"7/24", "14/29"},
		"golf": {"11/30", "16/32"}, "hotel": {"11/30", "15/30"}, "india": {"7/24", "15/32"}, "juliet": {"7/24", "7/24"}, "kilo": {"13/40", "15/31"}}
	var leftOut []string
	for _, l := range d.Sensitivity {
		if l.Stratum != "application" {
			continue
		}
		leftOut = append(leftOut, l.LeftOut)
		w := loo[l.LeftOut]
		if exact(l.Median) != w[0] || l.Pooled.String() != w[1] {
			t.Errorf("application, %s left out: median %s pooled %s, want %s and %s", l.LeftOut, exact(l.Median), l.Pooled, w[0], w[1])
		}
	}
	// One row per defined repository, each left out once, in name order.
	if strings.Join(leftOut, ",") != "alpha,bravo,cert-manager,delta,golf,hotel,india,juliet,kilo" {
		t.Errorf("the application stratum's leave-one-out rows leave out %v", leftOut)
	}

	// §14.6 criteria.
	crit := map[string]CriterionRow{}
	for _, c := range d.Criteria {
		crit[c.Stratum+"|"+c.Criterion] = c
	}
	for key, want := range map[string]CriterionRow{
		"application|a direct root is also reachable transitively":              {Denominator: "9 admitted repositories with a defined rate, beside 10 repositories and 13 targets admitted, and 10 repositories and 13 targets preflight-passing", Excluded: "1: foxtrot (N/A: no admitted target has a root)", Measured: "median per-repository co-ownership rate 1/3 = 33.33%, band common; pooled root-level 16/34 = 47.06%, band common"},
		"application|target scoping changes attribution":                        {Denominator: "8 admitted repositories with a scored boolean, beside 10 repositories and 13 targets admitted, and 10 repositories and 13 targets preflight-passing", Excluded: "2: cert-manager (undefined: §14.5 exception),golf (unscored: golf-10 unscored by the checker)", Measured: "3 of 8 changed"},
		"configured application|a direct root is also reachable transitively":   {Denominator: "2 admitted repositories with a defined rate, beside 2 repositories and 4 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from", Excluded: "0", Measured: "median per-repository co-ownership rate 1/5 = 20.00%, band inconclusive; pooled root-level 2/6 = 33.33%, band common"},
		"configured application|target scoping changes attribution":             {Denominator: "1 admitted repository with a scored boolean, beside 2 repositories and 4 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from", Excluded: "1: cert-manager (undefined: §14.5 exception)", Measured: "1 of 1 changed"},
		"unconfigured application|a direct root is also reachable transitively": {Denominator: "7 admitted repositories with a defined rate, beside 8 repositories and 9 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from", Excluded: "1: foxtrot (N/A: no admitted target has a root)", Measured: "median per-repository co-ownership rate 1/3 = 33.33%, band common; pooled root-level 14/28 = 50.00%, band common"},
		"unconfigured application|target scoping changes attribution":           {Denominator: "7 admitted repositories with a scored boolean, beside 8 repositories and 9 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from", Excluded: "1: golf (unscored: golf-10 unscored by the checker)", Measured: "2 of 7 changed"},
	} {
		got := crit[key]
		if got.Denominator != want.Denominator || got.Excluded != want.Excluded || got.Measured != want.Measured {
			t.Errorf("%s:\n  got  %+v\n  want %+v", key, got, want)
		}
	}
	// The generated blocks carry the same: the two-readings table names the
	// disagreement-free application figures and the configured stratum's
	// inconclusive median, each denominator beside the admitted and
	// preflight-passing counts (ADR-0005, point 4; EXPECTED.md).
	blocks := renderBlocks(b, d)
	if !strings.Contains(blocks["two-readings"], "| Median per-repository co-ownership rate, band | 33.33% over 9 with a defined rate (beside 10 repositories and 13 targets admitted, and 10 repositories and 13 targets preflight-passing), *common*, from kilo 1/3 | "+
		"configured: 20.00% over 2 with a defined rate (beside 2 repositories and 4 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from), *inconclusive, descriptive*, from cert-manager 0/1; delta 2/5; "+
		"unconfigured: 33.33% over 7 with a defined rate (beside 8 repositories and 9 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from), *common*, from kilo 1/3 |") {
		t.Errorf("two-readings block:\n%s", blocks["two-readings"])
	}
	if !strings.Contains(blocks["strata"], "Strata whose median and pooled bands disagree: class B; class D; row: services / APIs; configured application.") {
		t.Errorf("strata block's disagreement line:\n%s", blocks["strata"])
	}
	// The pooled rate's own denominator, the direct roots of the
	// repositories with a defined rate, beside the admitted and
	// preflight-passing counts (the owner direction of 2026-10-22, Decision
	// 1): foxtrot, admitted with no root, makes the application set's 9
	// defined repositories differ from its 10 admitted ones, and the
	// unconfigured part's 7 from its 8.
	if !strings.Contains(blocks["two-readings"], "| Pooled root-level rate, band | 16/34 = 47.06% of 34 direct roots over 9 with a defined rate (beside 10 repositories and 13 targets admitted, and 10 repositories and 13 targets preflight-passing), *common* | "+
		"configured: 2/6 = 33.33% of 6 direct roots over 2 with a defined rate (beside 2 repositories and 4 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from), *common, descriptive*; "+
		"unconfigured: 14/28 = 50.00% of 28 direct roots over 7 with a defined rate (beside 8 repositories and 9 targets admitted, and 10 repositories and 13 targets preflight-passing of application, the population it is drawn from), *common* |") {
		t.Errorf("two-readings block's pooled row:\n%s", blocks["two-readings"])
	}
	if !strings.Contains(blocks["criteria"], "| a direct root is also reachable transitively | measured | median 33.33%, *common*; pooled 16/34 = 47.06% of 34 direct roots, *common* | "+
		"configured: median 20.00%, *inconclusive, descriptive*; pooled 2/6 = 33.33% of 6 direct roots, *common, descriptive*; unconfigured: median 33.33%, *common*; pooled 14/28 = 50.00% of 28 direct roots, *common* | "+
		"all: 9 admitted repositories with a defined rate, beside 10 repositories and 13 targets admitted, and 10 repositories and 13 targets preflight-passing; excluded 1: foxtrot (N/A: no admitted target has a root); ") {
		t.Errorf("criteria block's co-ownership row:\n%s", blocks["criteria"])
	}
}

// sortedDigests joins two digests in the order the configs column sorts
// them, which is byte order.
func sortedDigests(a, b string) string {
	if a < b {
		return a + "," + b
	}
	return b + "," + a
}

// TestFindingsSummaryNamesStatisticalFindings (semantic review S-E at
// 99feb48): the central Findings block separates input validation from the
// figures' own findings, and names the band disagreements the strata block
// computes; it never says "No finding" beside one. The hand-worked store has
// no input finding and four disagreements, worked by hand in EXPECTED.md:
// class B and row "services / APIs" (bravo, golf and juliet: median 1/5,
// inconclusive; pooled 10/17, common), class D and the configured
// application group (cert-manager and delta: median 1/5, inconclusive;
// pooled 2/6, common). Generated, then held to its regeneration by -check.
func TestFindingsSummaryNamesStatisticalFindings(t *testing.T) {
	f := hwSpec().render()
	root := t.TempDir()
	write := func(rel string, b []byte) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(collectionRecord, []byte(f.collection))
	write(registrationRecord, []byte(f.registration))
	write(committedManifest, f.options().CommittedManifest)
	write(resultsRecord, readFile(t, resultsDoc))
	code, stderr, _ := runCommand(t, f, "-out", filepath.Join(root, dataDirRel), "-record", filepath.Join(root, resultsRecord))
	if code != 0 {
		t.Fatalf("generate exits %d:\n%s", code, stderr)
	}
	doc := string(readFile(t, filepath.Join(root, resultsRecord)))
	want := "Input validation: no finding; `findings.tsv` is empty.\n\n" +
		"Statistical findings, which invalidate no observation: median and pooled bands disagree in 4 strata: " +
		"class B (median inconclusive, pooled common); class D (median inconclusive, pooled common); " +
		"row: services / APIs (median inconclusive, pooled common); configured application (median inconclusive, pooled common).\n"
	if !strings.Contains(doc, "<!-- generated: findings -->\n"+want+"<!-- end: findings -->") {
		t.Errorf("the findings block is not\n%s", want)
	}
	var buf bytes.Buffer
	if code := run([]string{"-check", "-root", root}, &buf); code != 0 {
		t.Errorf("-check of the generated record exits %d:\n%s", code, buf.String())
	}
}
