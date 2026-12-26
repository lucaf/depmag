package collect

import (
	"maps"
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
// §10.3 with the owner's ruling R1 decides them: a path is reachable iff some variant of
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
		if rep.Complete != res.Attribution().Complete {
			t.Errorf("%s complete: reported %v, analysed %v", tgt.dir, rep.Complete, res.Attribution().Complete)
		}
		for i, an := range res.Impact() {
			r := rep.Impact[i]
			if r.RootStillReachable != an.RootStillReachable ||
				!slices.Equal(moduleStrings(r.RootOwnersAfter), moduleStrings(an.RootOwnersAfter)) {
				t.Errorf("%s %s survival: reported %v %v, analysed %v %v", tgt.dir, an.Root,
					r.RootStillReachable, r.RootOwnersAfter, an.RootStillReachable, an.RootOwnersAfter)
			}
		}
		an := res.TargetIdentity()
		if rep.Identity.Checked != an.Checked ||
			!slices.Equal(rep.Identity.RootsRetainingViaLocal, an.RootsRetainingViaLocal) {
			t.Errorf("%s identity: reported %+v, analysed %+v", tgt.dir, rep.Identity, an)
		}
	}
	if rows < 20 {
		t.Fatalf("only %d rows compared across the matrix", rows)
	}
}

// Review CE4 and the owner's reversal of decision B (DEFECTS.md D6). Under
// --tests=only m's reported surface is m/m2 alone, lost with m's entry edges,
// so the module row reads fully removed. Root survival is computed over the
// same projected `after`: no test-only package of m survives, so it is not
// still reachable on the test-only surface, while under --tests=include it
// survives through corp.example/r. This test pinned the reversed decision B
// until the owner reversed it; its expectation changes for that reason.
func TestOnlySurviveProjectsTheModuleRow(t *testing.T) {
	res := collectTests(t, "onlysurvive", "./app", "only")
	m := reportedRow(t, res, "corp.example/m")
	assertSet(t, "projected R_m", pkgStrings(m.ReachablePackages), []string{"corp.example/m/m2"})
	assertSet(t, "projected L_m", pkgStrings(m.LostPackages), []string{"corp.example/m/m2"})
	want := []model.ModuleImpact{{Module: "corp.example/m", PackagesBefore: 1, PackagesLost: 1, FullyRemoved: true}}
	if !slices.Equal(m.Modules, want) {
		t.Errorf("projected module rows = %+v, want %+v", m.Modules, want)
	}
	if m.RootStillReachable || len(m.RootOwnersAfter) != 0 {
		t.Errorf("--tests=only root survival = %v through %v, want false through none",
			m.RootStillReachable, m.RootOwnersAfter)
	}
	inc := reportedRow(t, collectTests(t, "onlysurvive", "./app", "include"), "corp.example/m")
	if !inc.RootStillReachable || !slices.Equal(inc.RootOwnersAfter, []model.ModuleID{"corp.example/r"}) {
		t.Errorf("--tests=include root survival = %v through %v, want true through corp.example/r",
			inc.RootStillReachable, inc.RootOwnersAfter)
	}
}

// model.ImpactResult's RootOwnersAfter can be empty while RootStillReachable is
// true: X survives across a local boundary no root controls. On onlylocal ./lib
// the test imports corp.example/t directly and through the local module tt,
// so t survives the cut of its own entry edge only through tt. The relation
// holds under --tests=only too, where both facts are projected.
func TestRootSurvivesOnlyAcrossALocalBoundaryInBothModes(t *testing.T) {
	for _, tests := range []string{"include", "only"} {
		r := reportedRow(t, collectTests(t, "onlylocal/app", "./lib", tests), "corp.example/t")
		if !r.RootStillReachable || len(r.RootOwnersAfter) != 0 {
			t.Errorf("--tests=%s: root survival = %v through %v, want true through none",
				tests, r.RootStillReachable, r.RootOwnersAfter)
		}
		assertSet(t, "--tests="+tests+" S_t^local", pkgStrings(r.RetainedViaLocal), []string{"corp.example/t"})
	}
}

// §11's "direct root retained only via an unresolved local boundary", its
// assertable clause the per-root value (owner's ruling of 2026-09-26: ruling
// 7), "unresolved" meaning a boundary listed in unresolved_local_boundaries
// (second set: Q1). onlylocal above has the survival but not the listing: its
// boundary tt leads to nothing ownerless, so no boundary is unresolved.
//
// onlyownerless ./lib2 under --tests=include has both. lib2 imports the local
// module tools, which imports corp.example/e; lib2's external test imports
// corp.example/e/et, so corp.example/e is the one direct root and e/et its
// R_X. Cutting e's entry edge loses e/et; module e keeps one package, and the
// survivor is corp.example/e, which no direct root owns. Each link is asserted
// by membership rather than inferred: the survivor is ownerless, every one of
// its importers is a package of tools, and tools is the one listed boundary.
// So the root survives, through no other root, and only across that boundary.
func TestARootRetainedOnlyAcrossAListedUnresolvedBoundary(t *testing.T) {
	res := collectTests(t, "onlyownerless/app", "./lib2", "include")
	const root, survivor, boundary = "corp.example/e", "corp.example/e", "example.com/oo/tools"

	var roots []model.ModuleID
	for _, d := range res.DirectRoots() {
		roots = append(roots, d.Module)
	}
	assertSet(t, "direct roots", moduleStrings(roots), []string{root})

	rep := res.Reported()
	if rep.Complete {
		t.Error("ownership_complete is true; corp.example/e has no owner")
	}
	assertSet(t, "unresolved_local_boundaries", moduleStrings(rep.UnresolvedLocalBoundaries), []string{boundary})
	assertSet(t, "ownerless", pkgStrings(rep.OwnerlessPackages), []string{survivor})

	r := impactRootOf(t, res, root)
	if !r.RootStillReachable || len(r.RootOwnersAfter) != 0 {
		t.Errorf("root survival = %v through %v, want true through no other root",
			r.RootStillReachable, r.RootOwnersAfter)
	}
	assertSet(t, "L_e", pkgStrings(r.LostPackages), []string{"corp.example/e/et"})

	// The surviving package of module e is corp.example/e: the module has
	// two packages in the graph, one is lost and one remains.
	var inModule []string
	for _, p := range res.Packages {
		if p.Module == root {
			inModule = append(inModule, string(p.ID))
		}
	}
	assertSet(t, "packages of module e", inModule, []string{survivor, "corp.example/e/et"})
	var row *model.ModuleImpact
	for i := range r.Modules {
		if r.Modules[i].Module == root {
			row = &r.Modules[i]
		}
	}
	if row == nil || row.PackagesBefore != 2 || row.PackagesAfter != 1 {
		t.Fatalf("module e accounting = %+v, want 2 before and 1 after", row)
	}

	// Every importer of the survivor is a package of the listed boundary.
	module := map[model.PackageID]model.ModuleID{}
	for _, p := range res.Packages {
		module[p.ID] = p.Module
	}
	var importers []string
	for from, tos := range res.Graph().Edges {
		if slices.Contains(tos, survivor) {
			importers = append(importers, string(from))
			if module[from] != boundary {
				t.Errorf("%s imports %s and is not in %s", from, survivor, boundary)
			}
		}
	}
	if len(importers) == 0 {
		t.Errorf("nothing imports %s; it cannot have survived", survivor)
	}
}

// Review finding 1 (c197b76): ownership by path. On ownedvariant node
// corp.example/e is reached only through the local module l and is ownerless,
// while its test variant is owned by corp.example/y. A path's owner set is the
// union over its variants (R1 applied to owners(p), §4.8), so the path e is
// owned, attribution is complete per path, and e is in y's VIA-LOCAL set.
// c197b76 reported e ownerless and attribution incomplete beside "sole owner:
// corp.example/y".
func TestOwnershipIsDecidedPerPath(t *testing.T) {
	res := collectTests(t, "ownedvariant/app", "./...", "include")
	if res.Attribution().Complete || !slices.Contains(res.Attribution().OwnerlessPackages, "corp.example/e") {
		t.Fatalf("fixture drifted: node corp.example/e must be ownerless in the analysis: %v",
			res.Attribution().OwnerlessPackages)
	}
	rep := res.Reported()
	if !rep.Complete {
		t.Error("reported attribution is incomplete; every path has an owner")
	}
	assertSet(t, "reported ownerless", pkgStrings(rep.OwnerlessPackages), []string{})
	assertSet(t, "reported boundaries", moduleStrings(rep.UnresolvedLocalBoundaries), []string{})
	assertSet(t, "owners(e) by path", moduleStrings(rep.Owners["corp.example/e"]), []string{"corp.example/y"})
	y := reportedRow(t, res, "corp.example/y")
	assertSet(t, "reported S_y^local", pkgStrings(y.RetainedViaLocal), []string{"corp.example/e"})
	if id := rep.Identity; id.AttributionIncomplete || id.Checked ||
		!slices.Equal(id.RootsRetainingViaLocal, []model.ModuleID{"corp.example/y"}) {
		t.Errorf("reported identity = %+v, want complete, not checked, y retaining via local", id)
	}
}

// Attribution under --tests=only: the ownerless packages and the `local`
// origins of the paths to them are a reported set and project (§10.2);
// completeness is a yes/no over reachable external packages (§4.8)
// and does not.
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

	// ./lib2: the test-only surface (corp.example/e/et) is owned, and the
	// runtime package corp.example/e is reached only through tools. The
	// projected ownerless set and its boundaries are empty; completeness, a
	// yes/no over reachable external packages (§4.8), is still false.
	lib2 := collectTests(t, "onlyownerless/app", "./lib2", "only")
	assertSet(t, "./lib2 only ownerless", pkgStrings(lib2.Reported().OwnerlessPackages), []string{})
	assertSet(t, "./lib2 only boundaries", moduleStrings(lib2.Reported().UnresolvedLocalBoundaries), []string{})
	if lib2.Attribution().Complete {
		t.Error("./lib2: attribution is complete, and corp.example/e has no owner")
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

// `who` under --tests=only keeps ownership in G_test and projects the counts:
// the owner's decision on §10.2's `who` bullet (DEFECTS.md D6, fourth round),
// reversing reading A. The subject, owners, paths, completeness and
// boundaries are G_test's in both modes - review findings 1 (onlysurvive:
// 21d85a0 and f406b51 printed "sole owner: corp.example/m" under --tests=only,
// against "shared by 2 direct roots") and 3 (onlyownerless: the INCOMPLETE line
// dropped) stay fixed. The ./lib2 case has an owned test-only package beside a
// runtime package reached only through a local module, so a completeness
// computed over the test-only packages alone would read complete.
//
// The reported counts are projected to P_test_only. The discriminating case is
// onlysurvive: corp.example/r owns module corp.example/m and reaches only its
// runtime package, so its count is 0 under --tests=only and it is still an
// owner. corp.example/tdep is a test-only subject, on which the projection
// changes nothing: a subject §10.2 calls test-only has no package in P_runtime.
func TestWhoProjectsCountsNotOwnershipUnderTestsOnly(t *testing.T) {
	for _, c := range []struct {
		dir, pattern, subject, kind string
		pkgs, projected             []string
		owners, projectedOwners     map[string]int
		complete, testOnly          bool
	}{
		{"onlysurvive", "./app", "corp.example/m", model.SubjectModule,
			[]string{"corp.example/m", "corp.example/m/m2"}, []string{"corp.example/m/m2"},
			map[string]int{"corp.example/m": 2, "corp.example/r": 1},
			map[string]int{"corp.example/m": 1, "corp.example/r": 0}, true, false},
		{"onlyownerless/app", "./...", "corp.example/e", model.SubjectPackage,
			[]string{"corp.example/e"}, []string{}, map[string]int{}, map[string]int{}, false, false},
		{"onlyownerless/app", "./lib2", "corp.example/e", model.SubjectModule,
			[]string{"corp.example/e", "corp.example/e/et"}, []string{"corp.example/e/et"},
			map[string]int{"corp.example/e": 1}, map[string]int{"corp.example/e": 1}, false, false},
		{"testmodes", "./...", "corp.example/both", model.SubjectModule,
			[]string{"corp.example/both", "corp.example/both/testkit"}, []string{"corp.example/both/testkit"},
			map[string]int{"corp.example/both": 2, "corp.example/only": 1},
			map[string]int{"corp.example/both": 1, "corp.example/only": 1}, true, false},
		{"testmodes", "./...", "corp.example/tdep", model.SubjectPackage,
			[]string{"corp.example/tdep"}, []string{"corp.example/tdep"},
			map[string]int{"corp.example/tdep": 1}, map[string]int{"corp.example/tdep": 1}, true, true},
	} {
		label := c.dir + " " + c.pattern + " " + c.subject
		var reports []WhoReport
		for _, tests := range []string{"include", "only"} {
			w, err := collectTests(t, c.dir, c.pattern, tests).WhoReport(c.subject, c.kind)
			if err != nil {
				t.Fatalf("%s --tests=%s: %v", label, tests, err)
			}
			assertSet(t, label+" --tests="+tests+" subject", pkgStrings(w.DistinctPackages), c.pkgs)
			got := map[string]int{}
			for _, ow := range w.Owners {
				got[string(ow.Root)] = ow.SubjectPackagesReached
			}
			if !maps.Equal(got, c.owners) {
				t.Errorf("%s --tests=%s owners = %v, want %v", label, tests, got, c.owners)
			}
			if w.Complete != c.complete {
				t.Errorf("%s --tests=%s complete = %v, want %v", label, tests, w.Complete, c.complete)
			}

			// The reported counts: every subject package and G_test's count
			// under include, the test-only ones under only - for every owner
			// the result names, zero included.
			wantPkgs, wantOwners := c.pkgs, c.owners
			if tests == "only" {
				wantPkgs, wantOwners = c.projected, c.projectedOwners
			}
			assertSet(t, label+" --tests="+tests+" reported subject packages", pkgStrings(w.Packages), wantPkgs)
			reached := map[string]int{}
			for m, n := range w.Reached {
				reached[string(m)] = n
			}
			if !maps.Equal(reached, wantOwners) {
				t.Errorf("%s --tests=%s reported owner counts = %v, want %v", label, tests, reached, wantOwners)
			}
			reports = append(reports, w)
		}
		inc, only := reports[0], reports[1]
		if !slices.Equal(moduleStrings(inc.UnresolvedBoundaries), moduleStrings(only.UnresolvedBoundaries)) {
			t.Errorf("%s boundaries differ: include %v, only %v", label, inc.UnresolvedBoundaries, only.UnresolvedBoundaries)
		}
		if len(inc.Owners) != len(only.Owners) || inc.RequiresAllOwnershipPaths != only.RequiresAllOwnershipPaths {
			t.Errorf("%s: the owner set differs between modes: include %v, only %v", label, inc.Owners, only.Owners)
		}
		for i := range inc.Owners {
			if i < len(only.Owners) && (inc.Owners[i].Root != only.Owners[i].Root ||
				!slices.Equal(inc.Owners[i].ShortestPath, only.Owners[i].ShortestPath)) {
				t.Errorf("%s: owner %d differs between modes: %+v against %+v", label, i, inc.Owners[i], only.Owners[i])
			}
		}
		if inc.Projected || !only.Projected || only.TestOnly != c.testOnly {
			t.Errorf("%s: include projected=%v, only projected=%v testOnly=%v, want false, true, %v",
				label, inc.Projected, only.Projected, only.TestOnly, c.testOnly)
		}
	}
}

// Review finding 2: the totals cross-check's list of roots retaining only via
// a local boundary is read off the reported S_X^local (§8.1: views are
// derived), not off the node-level sets. On localvariant, node e is retained
// after x's cut only through the local module l, so the ANALYSIS lists x; the
// path e is retained through y, which owns e's test variant, so the reported
// table has no via-local package and the cross-check runs. f406b51 printed
// "Totals cross-check not run" naming x beside a table with no VIA-LOCAL
// column.
func TestCrossCheckIsReadOffTheReportedSets(t *testing.T) {
	res := collectTests(t, "localvariant/app", "./...", "include")
	if got := res.TargetIdentity().RootsRetainingViaLocal; !slices.Equal(got, []model.ModuleID{"corp.example/x"}) {
		t.Fatalf("fixture drifted: node-level roots retaining via local = %v, want [corp.example/x]", got)
	}
	x := reportedRow(t, res, "corp.example/x")
	assertSet(t, "reported S_x^root", pkgStrings(x.RetainedByRoot), []string{"corp.example/e"})
	assertSet(t, "reported S_x^local", pkgStrings(x.RetainedViaLocal), []string{})
	id := res.Reported().Identity
	if !id.Checked || len(id.RootsRetainingViaLocal) != 0 || !id.Holds() {
		t.Errorf("reported identity = %+v, want checked, no root retaining via local, holding", id)
	}
}
