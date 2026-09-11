package collect

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/model"
)

// --- Fixture testmodes: §11's test-set rows over an external surface --------
//
// testmodes is one module, example.com/tm, with five vendored modules. The
// target is ./..., which matches example.com/tm/app and example.com/tm/cmd/tool.
//
//	app/app.go                 package app       imports aaa, both
//	app/app_internal_test.go   package app       imports tdep
//	app/app_test.go            package app_test  imports aaa, both, both/testkit,
//	                                             only, x, example.com/tm/app
//	cmd/tool/main.go           package main      imports x
//	corp.example/only          imports corp.example/both/testkit
//	corp.example/x             imports example.com/tm/app
//
// Measured with `go list -deps -test -json ./...` (go1.27.1, -mod=vendor), the
// non-standard records:
//
//	example.com/tm/app                             ForTest=""                  imports aaa both
//	example.com/tm/app [example.com/tm/app.test]   ForTest=example.com/tm/app  imports tdep testing aaa both
//	example.com/tm/app_test [example.com/tm/app.test]                          imports aaa both both/testkit only
//	                                                                             x [app.test] app [app.test] testing
//	corp.example/x                                 ForTest=""                  imports app
//	corp.example/x [example.com/tm/app.test]       ForTest=example.com/tm/app  imports app [app.test]
//	example.com/tm/app.test                        ForTest=""                  the generated test main
//
// plus aaa, both, both/testkit, only, tdep and example.com/tm/cmd/tool. Every
// variant's underlying path is named by its importer's ImportMap.
//
// Without -test the target reaches aaa, both and x: P_runtime. With it,
// P_test adds both/testkit, only and tdep, which are P_test_only.
//
// corp.example/x is the one external package with a test variant: it imports
// the package under test, so the test binary rebuilds it. That is what puts a
// variant on the external surface, which testseeds cannot do (D6).

func testmodes(t *testing.T, tests string) *Result {
	t.Helper()
	return collectFixture(t, "testmodes", Options{
		Patterns: []string{"./..."}, Flags: buildctx.Flags{Tests: tests},
	})
}

func reportedRow(t *testing.T, res *Result, root string) model.ImpactResult {
	t.Helper()
	for _, im := range res.Reported().Impact {
		if string(im.Root) == root {
			return im
		}
	}
	t.Fatalf("no reported impact row for %s", root)
	return model.ImpactResult{}
}

func analysedRow(t *testing.T, res *Result, root string) model.ImpactResult {
	t.Helper()
	for _, im := range res.Impact() {
		if string(im.Root) == root {
			return im
		}
	}
	t.Fatalf("no analysed impact row for %s", root)
	return model.ImpactResult{}
}

func edgeStrings(es []model.Edge) []string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		out = append(out, string(e.From)+"->"+string(e.To))
	}
	return out
}

// §11 "test-only dependency" (in P_test_only, absent from P_runtime) and
// "dependency imported by both tests and runtime" (absent from P_test_only),
// on the reported surface of §10.2: under --tests=only the reported external
// packages are P_test_only, compared by underlying path.
func TestTestOnlySurfaceIsTheTestLoadMinusTheRuntimeLoad(t *testing.T) {
	only := testmodes(t, "only")
	rep := only.Reported()
	if !rep.Projected {
		t.Fatal("--tests=only produced an unprojected report")
	}
	assertSet(t, "--tests=only reported external packages", pkgStrings(rep.ExternalPackages),
		[]string{"corp.example/both/testkit", "corp.example/only", "corp.example/tdep"})
	assertSet(t, "--tests=only reported external modules", moduleStrings(rep.ExternalModules),
		[]string{"corp.example/both", "corp.example/only", "corp.example/tdep"})

	for p, want := range map[string]bool{
		"corp.example/aaa": true, "corp.example/both": true, "corp.example/x": true,
		"corp.example/both/testkit": false, "corp.example/only": false, "corp.example/tdep": false,
	} {
		in, ok := only.InRuntimeSurface(model.PackageID(p))
		if !ok || in != want {
			t.Errorf("InRuntimeSurface(%s) = %v, %v; want %v, true", p, in, ok, want)
		}
	}

	// The analysis still ran on G_test (§10.2): the analysed surface under
	// only is the include one, and it is the REPORT that differs.
	include := testmodes(t, "include")
	if include.Reported().Projected {
		t.Error("--tests=include produced a projected report")
	}
	if _, ok := include.InRuntimeSurface("corp.example/tdep"); ok {
		t.Error("--tests=include took a runtime load; only --tests=only projects")
	}
	all := []string{"corp.example/aaa", "corp.example/both", "corp.example/both/testkit",
		"corp.example/only", "corp.example/tdep", "corp.example/x"}
	assertSet(t, "--tests=include reported external packages",
		pkgStrings(include.Reported().ExternalPackages), all)
	assertSet(t, "--tests=only analysed external packages",
		pkgStrings(rep.AnalysedExternalPackages), all)
}

// §11 "package variant with imports absent from its base": variants are
// distinct in the graph and merged only at reporting (§10.2, §10.3).
func TestVariantsAreDistinctInTheGraphAndMergedOnlyWhenReported(t *testing.T) {
	res := testmodes(t, "include")
	edges := res.Graph().Edges

	const (
		base    = "example.com/tm/app"
		variant = "example.com/tm/app [example.com/tm/app.test]"
		x       = "corp.example/x"
		xv      = "corp.example/x [example.com/tm/app.test]"
	)
	if slices.Contains(edges[base], "corp.example/tdep") {
		t.Errorf("%s imports corp.example/tdep; only its test variant does", base)
	}
	if !slices.Contains(edges[variant], "corp.example/tdep") {
		t.Errorf("%s does not import corp.example/tdep: %v", variant, edges[variant])
	}
	for _, p := range res.Packages {
		if (p.ID == xv || p.ID == x) && p.Path != x {
			t.Errorf("%s has path %q, want %q", p.ID, p.Path, x)
		}
		if p.ID == "example.com/tm/app.test" && p.Path != "example.com/tm/app.test" {
			t.Errorf("the test main is not a variant of %s and keeps its own path, got %q", base, p.Path)
		}
	}

	// Two nodes during analysis, one package when reported.
	assertSet(t, "analysed R_x", pkgStrings(analysedRow(t, res, x).ReachablePackages), []string{x, xv})
	rx := reportedRow(t, res, x)
	assertSet(t, "reported R_x", pkgStrings(rx.ReachablePackages), []string{x})
	assertSet(t, "reported L_x", pkgStrings(rx.LostPackages), []string{x})
	if len(rx.Modules) != 1 || rx.Modules[0].PackagesBefore != 1 || !rx.Modules[0].FullyRemoved {
		t.Errorf("reported module rows for %s = %+v, want one row of 1 package, fully removed", x, rx.Modules)
	}

	// Edges merge by the paths of both ends: app and its variant import
	// corp.example/both, and are one importer when reported.
	assertSet(t, "analysed E_both", edgeStrings(analysedRow(t, res, "corp.example/both").EntryEdgesRemoved),
		[]string{
			"example.com/tm/app->corp.example/both",
			"example.com/tm/app [example.com/tm/app.test]->corp.example/both",
			"example.com/tm/app_test [example.com/tm/app.test]->corp.example/both",
			"example.com/tm/app_test [example.com/tm/app.test]->corp.example/both/testkit",
		})
	assertSet(t, "reported E_both", edgeStrings(reportedRow(t, res, "corp.example/both").EntryEdgesRemoved),
		[]string{
			"example.com/tm/app->corp.example/both",
			"example.com/tm/app_test->corp.example/both",
			"example.com/tm/app_test->corp.example/both/testkit",
		})
}

// §11 "root used by both runtime and tests": listed with its projected, possibly
// zero, test-only surface (§10.2 surface). corp.example/both keeps a non-zero
// projected row; corp.example/aaa - imported by app.go and by app_test.go,
// with no test-only package - keeps a row of zeroes.
func TestRootUsedByRuntimeAndTestsKeepsItsProjectedRow(t *testing.T) {
	res := testmodes(t, "only")
	var roots []string
	for _, im := range res.Reported().Impact {
		roots = append(roots, string(im.Root))
	}
	assertSet(t, "reported roots", roots, []string{"corp.example/aaa", "corp.example/both",
		"corp.example/only", "corp.example/tdep", "corp.example/x"})

	both := reportedRow(t, res, "corp.example/both")
	assertSet(t, "projected R_both", pkgStrings(both.ReachablePackages), []string{"corp.example/both/testkit"})
	assertSet(t, "projected L_both", pkgStrings(both.LostPackages), []string{})
	assertSet(t, "projected S_both^root", pkgStrings(both.RetainedByRoot), []string{"corp.example/both/testkit"})
	// In G_test the package corp.example/both is lost and its module affected;
	// neither is test-only surface, so the projected module row shows neither.
	assertSet(t, "analysed L_both", pkgStrings(analysedRow(t, res, "corp.example/both").LostPackages),
		[]string{"corp.example/both"})
	if got := both.AffectedModules(); len(got) != 0 {
		t.Errorf("projected affected modules of corp.example/both = %v, want none", got)
	}

	aaa := reportedRow(t, res, "corp.example/aaa")
	if len(aaa.ReachablePackages)+len(aaa.LostPackages)+len(aaa.RetainedByRoot)+
		len(aaa.RetainedViaLocal)+len(aaa.Modules) != 0 {
		t.Errorf("corp.example/aaa has no test-only surface and reports %+v", aaa)
	}
	assertSet(t, "analysed R_aaa", pkgStrings(analysedRow(t, res, "corp.example/aaa").ReachablePackages),
		[]string{"corp.example/aaa"})

	// Module rows are recomputed from the projected sets (§3.1, §3.5, §8.1).
	o := reportedRow(t, res, "corp.example/only")
	want := []model.ModuleImpact{
		{Module: "corp.example/both", PackagesBefore: 1, PackagesAfter: 1},
		{Module: "corp.example/only", PackagesBefore: 1, PackagesLost: 1, FullyRemoved: true},
	}
	if !slices.Equal(o.Modules, want) {
		t.Errorf("projected module rows of corp.example/only = %+v, want %+v", o.Modules, want)
	}
}

// §11 "test-only route passing through a runtime package": `who` under
// --tests=only computes ownership in G_test, with no false owners.
//
// corp.example/tdep is test-only. G_test holds a route to it through the
// runtime package corp.example/x: x's test variant imports app's test variant,
// which imports tdep. Plain reachability from x's entry edges follows it and
// names x an owner of tdep. The frontier-stopping walk (§3.4) stops at app's
// variant, a member of F0, so the only owner is tdep's own module, whose entry
// edge leaves F0 at that variant.
func TestWhoTestOnlyRouteThroughARuntimePackageHasNoFalseOwner(t *testing.T) {
	res := testmodes(t, "only")
	edges := res.Graph().Edges
	const (
		xv      = "corp.example/x [example.com/tm/app.test]"
		variant = "example.com/tm/app [example.com/tm/app.test]"
	)
	if !slices.Contains(edges[xv], variant) || !slices.Contains(edges[variant], "corp.example/tdep") {
		t.Fatalf("fixture drifted: the route %s -> %s -> corp.example/tdep is gone", xv, variant)
	}
	if in, ok := res.InRuntimeSurface("corp.example/x"); !ok || !in {
		t.Fatal("fixture drifted: corp.example/x must be reached without tests")
	}

	o, err := res.Who("corp.example/tdep", model.SubjectPackage)
	if err != nil {
		t.Fatal(err)
	}
	var owners []string
	for _, ow := range o.Owners {
		owners = append(owners, string(ow.Root))
	}
	assertSet(t, "owners of corp.example/tdep under --tests=only", owners, []string{"corp.example/tdep"})
	if in, ok := res.InRuntimeSurface(o.DistinctPackages[0]); !ok || in {
		t.Errorf("corp.example/tdep: InRuntimeSurface = %v, %v; want false, true", in, ok)
	}
}

// §10.3 on the exclusion audit (§4.6): a reported count, so a package and its
// test variant are one excluded package. assert-x.json asserts corp.example/x
// first-party; under a test-aware load x has two nodes. Keyed by node, the
// base build counted 2.
func TestExcludedPackagesCountAVariantOnce(t *testing.T) {
	dir := fixture(t, "testmodes")
	for _, tests := range []string{"exclude", "include"} {
		res, err := Collect(Options{
			Dir: dir, Patterns: []string{"./..."}, Flags: buildctx.Flags{Tests: tests},
			Config: filepath.Join(dir, "assert-x.json"),
		})
		if err != nil {
			t.Fatalf("--tests=%s: %v", tests, err)
		}
		nodes := 0
		for _, p := range res.Packages {
			if p.Module == "corp.example/x" {
				nodes++
			}
		}
		if tests == "include" && nodes != 2 {
			t.Fatalf("fixture drifted: corp.example/x has %d nodes under include, want 2", nodes)
		}
		c := res.Classification
		assertSet(t, "--tests="+tests+" excluded packages", pkgStrings(c.ExcludedPackages()),
			[]string{"corp.example/x"})
		if c.ExcludedTotal.Packages != 1 || c.ExcludedTotal.Modules != 1 {
			t.Errorf("--tests=%s: excluded total = %+v, want 1 module, 1 package", tests, c.ExcludedTotal)
		}
		if len(c.ExcludedByRule) != 1 || c.ExcludedByRule[0].Packages != 1 {
			t.Errorf("--tests=%s: excluded by rule = %+v, want one row of 1 package", tests, c.ExcludedByRule)
		}
	}
}

// §10.3 on Result.Counts, which D6 measured unaggregated on testseeds. Checked
// by membership: the set of underlying paths of the module-owning packages is
// named, and the count must be its size.
//
// example.com/app/a.test, the generated test main, is counted under its own
// path. It carries no ForTest and is not a variant of example.com/app/a; §8
// calls it "a graph node, not a seed".
func TestReportedPackageCountsAggregateVariantsByPath(t *testing.T) {
	res := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"}, Flags: buildctx.Flags{Tests: "include"},
	})
	nodes := 0
	got := map[string]bool{}
	for _, p := range res.Packages {
		if p.Standard || p.Module == "" {
			continue
		}
		nodes++
		got[p.Path] = true
	}
	var gotPaths []string
	for p := range got {
		gotPaths = append(gotPaths, p)
	}
	slices.Sort(gotPaths)
	assertSet(t, "underlying paths of module packages", gotPaths, []string{
		"example.com/app/a", "example.com/app/a.test", "example.com/app/a_test",
		"example.com/app/b", "example.com/sib/s",
	})
	if nodes != 6 {
		t.Errorf("fixture drifted: %d module-owning nodes, want the 6 D6 lists", nodes)
	}
	if res.Counts.ModulePackages != len(gotPaths) {
		t.Errorf("Counts.ModulePackages = %d, want %d", res.Counts.ModulePackages, len(gotPaths))
	}

	// Counts.Packages, emitted as packages_reachable (§8, step 16), counts
	// every loaded package once per underlying path: the six variant nodes
	// above are five paths, so the count is one below the number of nodes.
	allPaths := map[string]bool{}
	for _, p := range res.Packages {
		allPaths[p.Path] = true
	}
	if len(allPaths) != len(res.Packages)-1 {
		t.Fatalf("fixture drifted: %d paths over %d nodes, want exactly one variant merged",
			len(allPaths), len(res.Packages))
	}
	if res.Counts.Packages != len(allPaths) {
		t.Errorf("Counts.Packages = %d, want %d distinct package paths (%d nodes)",
			res.Counts.Packages, len(allPaths), len(res.Packages))
	}
}
