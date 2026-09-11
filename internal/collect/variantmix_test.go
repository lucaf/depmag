package collect

import (
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/model"
)

// Fixtures for the step-14 repair round, each a minimal equivalent of a graph
// the independent review of 21d85a0 reproduced:
//
//	mixshared     review CE2  cmd/tool -> e -> app; app_test -> y, z; y, z -> e
//	mixdirect     review CE1  cmd/tool -> e -> app; app_test -> e, y; y -> e
//	mixchain      review A1   cmd/tool -> y -> x -> app; app_test -> x, app
//	mixchainboth  review A2   mixchain, and app_test -> y too
//	onlysurvive   review CE4  ./app: app -> m, r; r -> m; app_test -> m/m2
//	onlyownerless             lib -> tools (local) -> e; lib_test -> tt (local) -> t
//
// In the first four an external package imports the package under test, so a
// test binary rebuilds it, and the plain package and its variant are cut by
// different roots: one variant is lost and another survives. At 21d85a0 the
// reported sets were images of the per-variant sets, so such a path was lost
// and retained at once: mixdirect, mixchain and mixchainboth failed with
// exit 2, and mixshared reported e fully removed beside "still reachable
// through y, z".
//
// The owner's ruling R1 decides them: a path is reachable iff some variant of
// it is, so it is lost only when EVERY variant is lost. Retained wins.

func collectTests(t *testing.T, dir, pattern, tests string) *Result {
	t.Helper()
	return collectFixture(t, dir, Options{Patterns: []string{pattern}, Flags: buildctx.Flags{Tests: tests}})
}

func TestRetainedWinsWhenVariantsOfOnePathDiffer(t *testing.T) {
	for _, c := range []struct {
		dir, root, lostNode, survivingNode string
		reach, lost, byRoot                []string
	}{
		{"mixshared", "corp.example/e",
			"corp.example/e", "corp.example/e [example.com/ms/app.test]",
			[]string{"corp.example/e"}, []string{}, []string{"corp.example/e"}},
		// y imports e, which imports the package under test, so y exists only
		// as its test variant.
		{"mixshared", "corp.example/y",
			"corp.example/y [example.com/ms/app.test]", "corp.example/e [example.com/ms/app.test]",
			[]string{"corp.example/e", "corp.example/y"}, []string{"corp.example/y"}, []string{"corp.example/e"}},
		{"mixdirect", "corp.example/e",
			"corp.example/e", "corp.example/e [example.com/md/app.test]",
			[]string{"corp.example/e"}, []string{}, []string{"corp.example/e"}},
		{"mixchain", "corp.example/x",
			"corp.example/x [example.com/lt/app.test]", "corp.example/x",
			[]string{"corp.example/x"}, []string{}, []string{"corp.example/x"}},
		{"mixchain", "corp.example/y",
			"corp.example/x", "corp.example/x [example.com/lt/app.test]",
			[]string{"corp.example/x", "corp.example/y"}, []string{"corp.example/y"}, []string{"corp.example/x"}},
		{"mixchainboth", "corp.example/x",
			"", "corp.example/x [example.com/lt2/app.test]",
			[]string{"corp.example/x"}, []string{}, []string{"corp.example/x"}},
		{"mixchainboth", "corp.example/y",
			"corp.example/x", "corp.example/x [example.com/lt2/app.test]",
			[]string{"corp.example/x", "corp.example/y"}, []string{"corp.example/y"}, []string{"corp.example/x"}},
	} {
		res := collectTests(t, c.dir, "./...", "include")
		label := c.dir + " " + c.root
		an := analysedRow(t, res, c.root)
		// The precondition that makes the case: in the ANALYSIS a variant of
		// the path is lost while another is not.
		if c.lostNode != "" && !slices.Contains(an.LostPackages, model.PackageID(c.lostNode)) {
			t.Fatalf("%s: fixture drifted: %s is not lost in the analysis: %v", label, c.lostNode, an.LostPackages)
		}
		if slices.Contains(an.LostPackages, model.PackageID(c.survivingNode)) {
			t.Fatalf("%s: fixture drifted: %s is lost in the analysis", label, c.survivingNode)
		}
		r := reportedRow(t, res, c.root)
		assertSet(t, label+" reported R", pkgStrings(r.ReachablePackages), c.reach)
		assertSet(t, label+" reported L", pkgStrings(r.LostPackages), c.lost)
		assertSet(t, label+" reported S^root", pkgStrings(r.RetainedByRoot), c.byRoot)
		assertSet(t, label+" reported S^local", pkgStrings(r.RetainedViaLocal), []string{})
	}

	// The module row agrees with the root-survival facts beside it (review
	// F1): e keeps its package, so it is affected by nothing and not removed.
	res := collectTests(t, "mixshared", "./...", "include")
	e := reportedRow(t, res, "corp.example/e")
	want := []model.ModuleImpact{{Module: "corp.example/e", PackagesBefore: 1, PackagesAfter: 1}}
	if !slices.Equal(e.Modules, want) {
		t.Errorf("mixshared e module rows = %+v, want %+v", e.Modules, want)
	}
	if !e.RootStillReachable || !slices.Equal(e.RootOwnersAfter, []model.ModuleID{"corp.example/y", "corp.example/z"}) {
		t.Errorf("mixshared e survival = %v through %v, want true through y, z", e.RootStillReachable, e.RootOwnersAfter)
	}
}

// Under --tests=exclude nothing is aggregated or projected - no load has a
// variant - so every reported impact row must equal the analysed one. A guard
// on the whole fixture matrix: a reporting view that changed a runtime result
// would fail here.
func TestReportedEqualsAnalysedWithoutTests(t *testing.T) {
	rows := 0
	for _, tgt := range impactTargets {
		res := collectFixture(t, tgt.dir, Options{Patterns: slices.Clone(tgt.patterns)})
		rep := res.Reported()
		for i, an := range res.Impact() {
			r := rep.Impact[i]
			rows++
			label := tgt.dir + " " + string(an.Root)
			assertSet(t, label+" R", pkgStrings(r.ReachablePackages), pkgStrings(an.ReachablePackages))
			assertSet(t, label+" L", pkgStrings(r.LostPackages), pkgStrings(an.LostPackages))
			assertSet(t, label+" S^root", pkgStrings(r.RetainedByRoot), pkgStrings(an.RetainedByRoot))
			assertSet(t, label+" S^local", pkgStrings(r.RetainedViaLocal), pkgStrings(an.RetainedViaLocal))
			if !slices.Equal(r.Modules, an.Modules) {
				t.Errorf("%s modules = %+v, analysed %+v", label, r.Modules, an.Modules)
			}
		}
		assertSet(t, tgt.dir+" ownerless", pkgStrings(rep.OwnerlessPackages),
			pkgStrings(res.Attribution().OwnerlessPackages))
		assertSet(t, tgt.dir+" boundaries", moduleStrings(rep.UnresolvedLocalBoundaries),
			moduleStrings(res.Attribution().UnresolvedLocalBoundaries))
	}
	if rows < 20 {
		t.Fatalf("only %d rows compared across the matrix", rows)
	}
}

// Review CE4, the parts the rulings decide. Under --tests=only m's reported
// surface is m/m2 alone, lost with m's entry edges, so the module is fully
// removed from the test-only surface (R2). What the root-survival block says
// beside it is the open question (a) in DEFECTS.md D6 and is not asserted.
func TestOnlySurviveProjectsTheModuleRow(t *testing.T) {
	res := collectTests(t, "onlysurvive", "./app", "only")
	m := reportedRow(t, res, "corp.example/m")
	assertSet(t, "projected R_m", pkgStrings(m.ReachablePackages), []string{"corp.example/m/m2"})
	assertSet(t, "projected L_m", pkgStrings(m.LostPackages), []string{"corp.example/m/m2"})
	want := []model.ModuleImpact{{Module: "corp.example/m", PackagesBefore: 1, PackagesLost: 1, FullyRemoved: true}}
	if !slices.Equal(m.Modules, want) {
		t.Errorf("projected module rows = %+v, want %+v", m.Modules, want)
	}
}

// Ruling R4 on the attribution sets: under --tests=only the ownerless packages
// and the boundaries on the paths to them are projected; completeness, a
// yes/no, is not.
func TestAttributionSetsAreProjectedAndCompletenessIsNot(t *testing.T) {
	include := collectTests(t, "onlyownerless/app", "./...", "include")
	only := collectTests(t, "onlyownerless/app", "./...", "only")
	assertSet(t, "include ownerless", pkgStrings(include.Reported().OwnerlessPackages),
		[]string{"corp.example/e", "corp.example/t"})
	assertSet(t, "include boundaries", moduleStrings(include.Reported().UnresolvedLocalBoundaries),
		[]string{"example.com/oo/tools", "example.com/oo/tt"})
	assertSet(t, "only ownerless", pkgStrings(only.Reported().OwnerlessPackages), []string{"corp.example/t"})
	assertSet(t, "only boundaries", moduleStrings(only.Reported().UnresolvedLocalBoundaries),
		[]string{"example.com/oo/tt"})
	if only.Attribution().Complete || include.Attribution().Complete {
		t.Error("attribution is complete; both loads have an ownerless package")
	}
}

// Review F3: `who` aggregates by path. On testmodes corp.example/x has two
// nodes under --tests=include, the package and its test variant, and is one
// reachable package. At 21d85a0 replacing the aggregation with the raw result
// still passed every test.
func TestWhoCountsAPackageNotItsVariants(t *testing.T) {
	res := testmodes(t, "include")
	nodes := 0
	for _, p := range res.Packages {
		if p.Path == "corp.example/x" {
			nodes++
		}
	}
	if nodes != 2 {
		t.Fatalf("fixture drifted: corp.example/x has %d nodes, want 2", nodes)
	}
	o, err := res.Who("corp.example/x", model.SubjectPackage)
	if err != nil {
		t.Fatal(err)
	}
	assertSet(t, "who x subject packages", pkgStrings(o.DistinctPackages), []string{"corp.example/x"})
	if len(o.Owners) != 1 || o.Owners[0].SubjectPackagesReached != 1 {
		t.Errorf("who x owners = %+v, want corp.example/x reaching 1 package", o.Owners)
	}
	for _, ow := range o.Owners {
		for _, p := range ow.ShortestPath {
			if p != "corp.example/x" {
				t.Errorf("who x path names %s, want the package path", p)
			}
		}
	}
}

// Ruling R3: `who` under --tests=only is projected. The subject's packages are
// its test-only ones, and the owners and their counts are those of these
// packages; each owner is read off ownership as analysed in G_test.
func TestWhoUnderTestsOnlyReportsTheTestOnlyPackages(t *testing.T) {
	include, only := testmodes(t, "include"), testmodes(t, "only")

	inc, err := include.WhoReport("corp.example/both", model.SubjectModule)
	if err != nil {
		t.Fatal(err)
	}
	assertSet(t, "include who both", pkgStrings(inc.DistinctPackages),
		[]string{"corp.example/both", "corp.example/both/testkit"})
	if inc.Projected {
		t.Error("--tests=include produced a projected who result")
	}

	for _, c := range []struct {
		subject, kind string
		pkgs          []string
		owners        map[string]int
		testOnly      bool
	}{
		{"corp.example/both", model.SubjectModule, []string{"corp.example/both/testkit"},
			map[string]int{"corp.example/both": 1, "corp.example/only": 1}, false},
		{"corp.example/tdep", model.SubjectPackage, []string{"corp.example/tdep"},
			map[string]int{"corp.example/tdep": 1}, true},
		{"corp.example/x", model.SubjectPackage, []string{}, map[string]int{}, false},
	} {
		w, err := only.WhoReport(c.subject, c.kind)
		if err != nil {
			t.Fatalf("who %s: %v", c.subject, err)
		}
		if !w.Projected || w.TestOnly != c.testOnly {
			t.Errorf("who %s: projected=%v testOnly=%v, want true, %v", c.subject, w.Projected, w.TestOnly, c.testOnly)
		}
		assertSet(t, "only who "+c.subject, pkgStrings(w.DistinctPackages), c.pkgs)
		got := map[string]int{}
		for _, ow := range w.Owners {
			got[string(ow.Root)] = ow.SubjectPackagesReached
			if last := ow.ShortestPath[len(ow.ShortestPath)-1]; !slices.Contains(w.DistinctPackages, last) {
				t.Errorf("who %s: %s's path ends at %s, not a reported subject package", c.subject, ow.Root, last)
			}
		}
		if len(got) != len(c.owners) {
			t.Errorf("who %s owners = %v, want %v", c.subject, got, c.owners)
		}
		for o, n := range c.owners {
			if got[o] != n {
				t.Errorf("who %s owners = %v, want %v", c.subject, got, c.owners)
			}
		}
	}
}
