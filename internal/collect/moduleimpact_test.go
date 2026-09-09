package collect

import (
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// §11.3's partial-module fixture, closing MILESTONE-0007 follow-up 1's "the
// fixture does not exist" record. Built at
// internal/collect/testdata/partialmodule, modelled on testdata/sharedmodule
// with the one edge sharedmodule lacks - corp.example/y/p1 -> corp.example/h.
//
// That edge is NOT what separates a correct module-level reading from the
// R_X one this file's test exists to catch: sharedmodule's own
// corp.example/y already keeps one of its two packages reachable when either
// root's entry edge is cut (measured: {PackagesBefore:2 PackagesAfter:1
// FullyRemoved:false} there too), so it already distinguishes the readings
// on that module - it simply has no test asserting so, since
// TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots predates step 9. What
// this fixture adds is §11.3's own geometry, pinned by name below, and
// corp.example/h: a module strictly downstream of a direct root that
// impact(A) genuinely removes in full - the FullyRemoved positive control
// sharedmodule has no module for (its own fully-removed modules under either
// root are the roots themselves, corp.example/a and corp.example/b).
//
//	cmd/app -> corp.example/a -> corp.example/y/p1 -> corp.example/h
//	cmd/app -> corp.example/b -> corp.example/y/p2
//
// impactModuleOf finds one module's row in an ImpactResult.Modules, and fails
// rather than returning a zero value: a missing module read as a zero
// ModuleImpact would turn "the module has no row" into "the module lost
// nothing", the same failure mode impactRootOf and attributionOf guard
// against for their own types.
func impactModuleOf(t *testing.T, r model.ImpactResult, module string) model.ModuleImpact {
	t.Helper()
	for _, m := range r.Modules {
		if string(m.Module) == module {
			return m
		}
	}
	var have []string
	for _, m := range r.Modules {
		have = append(have, string(m.Module))
	}
	t.Fatalf("no ModuleImpact for %q in impact(%s).Modules; got %v", module, r.Root, have)
	return model.ModuleImpact{}
}

// TestPartialModuleFixturePinsSection113 measures §11.3's expectations by
// name, on both roots, over a graph verified by `go list` before this test
// was written (see docs/implementation/MILESTONE-0008.md for the exact
// command and its output) to have:
//
//	F0 = {cmd/app}
//	direct roots = {corp.example/a, corp.example/b}   (y and h are NOT roots:
//	                no entry edge has a tail in F0 landing in either)
//	R_A = {a, y/p1, h}      R_B = {b, y/p2}
//
// impact(A) - §11.3's own case:
//
//	corp.example/y/p1 lost, corp.example/y/p2 retained     (package level)
//	packages lost from corp.example/y: 1
//	corp.example/y affected: yes        (in AffectedModules)
//	corp.example/y fully removed: no    (NOT in FullyRemovedModules)
//
// pinned alongside the trap this fixture exists to catch: corp.example/y's
// PackagesBefore is 2 and PackagesAfter is 1, where R_A ∩ corp.example/y is
// the single package y/p1. An implementation that counted PackagesBefore and
// PackagesAfter from R_A instead of from the target's before/after would
// report PackagesBefore = 1, PackagesAfter = 0 and FullyRemoved = true for
// corp.example/y - exactly the failure §11.3 rejects, measured by temporarily
// making moduleImpacts count over `reachable` instead of `beforeCounts`/
// `afterCounts` and confirming this test is the first failure in `go test
// ./...` (MILESTONE-0008 records the run).
//
// The positive control sits on the same row: corp.example/h and
// corp.example/a ARE fully removed by impact(A).
//
// The mirror row, impact(B), is asserted on the same graph: without it this
// test would pass against an implementation that special-cases the first root
// it sees. It also pins the scoping decision negatively: corp.example/b gets
// no row at all in impact(A) - not a zero row, absent - and corp.example/a
// and corp.example/h get none in impact(B).
func TestPartialModuleFixturePinsSection113(t *testing.T) {
	res := collectFixture(t, "partialmodule", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app", "example.com/pm/cmd/app",
		"corp.example/a", "corp.example/b", "corp.example/y/p1", "corp.example/y/p2",
		"corp.example/h")

	// --- impact(A) ----------------------------------------------------------
	a := impactRootOf(t, res, "corp.example/a")
	assertSet(t, "R_A", pkgStrings(a.ReachablePackages),
		[]string{"corp.example/a", "corp.example/h", "corp.example/y/p1"})
	assertSet(t, "L_A", pkgStrings(a.LostPackages),
		[]string{"corp.example/a", "corp.example/h", "corp.example/y/p1"})
	assertSet(t, "S_A", pkgStrings(a.SharedPackages()), nil)

	y := impactModuleOf(t, a, "corp.example/y")
	if y.PackagesBefore != 2 || y.PackagesAfter != 1 || y.PackagesLost != 1 || y.FullyRemoved {
		t.Errorf("impact(A) corp.example/y = %+v, want {PackagesBefore:2 PackagesAfter:1 "+
			"PackagesLost:1 FullyRemoved:false} - the R_X trap would report "+
			"{PackagesBefore:1 PackagesAfter:0 FullyRemoved:true}, since R_A ∩ "+
			"corp.example/y is the single package y/p1 (§11.3)", y)
	}

	// §11.3's own text is "M/p1 lost, M/p2 retained (package level)". M/p1
	// lost is pinned by L_A's assertSet above; M/p2 retained follows from it
	// together with y.PackagesAfter == 1 but was never named by membership -
	// named here instead (GOVERNANCE.md: "Counts may summarize sets but
	// never substitute for checking their membership"). LostPackages is the
	// TARGET-wide L_X = (before-after) ∩ external (internal/reach/impact.go),
	// not restricted to R_A, so a module-y package absent from it is exactly
	// a package still reachable once A's entry edge is cut.
	var yRetained []string
	for _, p := range []string{"corp.example/y/p1", "corp.example/y/p2"} {
		if !slices.Contains(pkgStrings(a.LostPackages), p) {
			yRetained = append(yRetained, p)
		}
	}
	assertSet(t, "corp.example/y packages retained by impact(A)", yRetained,
		[]string{"corp.example/y/p2"})

	h := impactModuleOf(t, a, "corp.example/h")
	if h.PackagesBefore != 1 || h.PackagesAfter != 0 || h.PackagesLost != 1 || !h.FullyRemoved {
		t.Errorf("impact(A) corp.example/h = %+v, want {PackagesBefore:1 PackagesAfter:0 "+
			"PackagesLost:1 FullyRemoved:true}", h)
	}

	aMod := impactModuleOf(t, a, "corp.example/a")
	if aMod.PackagesBefore != 1 || aMod.PackagesAfter != 0 || aMod.PackagesLost != 1 || !aMod.FullyRemoved {
		t.Errorf("impact(A) corp.example/a = %+v, want {PackagesBefore:1 PackagesAfter:0 "+
			"PackagesLost:1 FullyRemoved:true}", aMod)
	}

	assertSet(t, "AffectedModules(A)", moduleStrings(a.AffectedModules()),
		[]string{"corp.example/a", "corp.example/h", "corp.example/y"})
	assertSet(t, "FullyRemovedModules(A)", moduleStrings(a.FullyRemovedModules()),
		[]string{"corp.example/a", "corp.example/h"})

	for _, m := range a.Modules {
		if m.Module == "corp.example/b" {
			t.Fatalf("impact(A).Modules contains corp.example/b, which A's R_A never reaches "+
				"(%+v)", a.Modules)
		}
	}

	// --- impact(B), the mirror -----------------------------------------------
	b := impactRootOf(t, res, "corp.example/b")
	assertSet(t, "R_B", pkgStrings(b.ReachablePackages),
		[]string{"corp.example/b", "corp.example/y/p2"})
	assertSet(t, "L_B", pkgStrings(b.LostPackages),
		[]string{"corp.example/b", "corp.example/y/p2"})

	yFromB := impactModuleOf(t, b, "corp.example/y")
	if yFromB.PackagesBefore != 2 || yFromB.PackagesAfter != 1 || yFromB.PackagesLost != 1 ||
		yFromB.FullyRemoved {
		t.Errorf("impact(B) corp.example/y = %+v, want {PackagesBefore:2 PackagesAfter:1 "+
			"PackagesLost:1 FullyRemoved:false} - corp.example/y/p1 survives cutting B's "+
			"entry edge, retained through A", yFromB)
	}

	bMod := impactModuleOf(t, b, "corp.example/b")
	if bMod.PackagesBefore != 1 || bMod.PackagesAfter != 0 || bMod.PackagesLost != 1 || !bMod.FullyRemoved {
		t.Errorf("impact(B) corp.example/b = %+v, want {PackagesBefore:1 PackagesAfter:0 "+
			"PackagesLost:1 FullyRemoved:true}", bMod)
	}

	assertSet(t, "AffectedModules(B)", moduleStrings(b.AffectedModules()),
		[]string{"corp.example/b", "corp.example/y"})
	assertSet(t, "FullyRemovedModules(B)", moduleStrings(b.FullyRemovedModules()),
		[]string{"corp.example/b"})

	for _, m := range b.Modules {
		if m.Module == "corp.example/a" || m.Module == "corp.example/h" {
			t.Fatalf("impact(B).Modules contains %s, which B's R_B never reaches (%+v)",
				m.Module, b.Modules)
		}
	}

	// Every module in R_X has PackagesBefore ≥ 1 (R_X ⊆ before) on every row
	// measured here, so FullyRemoved is never vacuously true. Not specific to
	// this fixture - it follows from R_X's walk only ever following real
	// graph edges from a head reachable from a target root - but cheap to
	// check where the rows are already being read.
	for _, r := range []model.ImpactResult{a, b} {
		for _, m := range r.Modules {
			if m.PackagesBefore < 1 {
				t.Errorf("impact(%s) module %s has PackagesBefore = %d, want >= 1 (R_X ⊆ before)",
					r.Root, m.Module, m.PackagesBefore)
			}
		}
	}
}

// TestReentryModuleAccountingExcludesFirstPartyModules pins, by measurement,
// what ADR-0004's A2 already decides: the first-party module example.com/re
// is NOT *affected* by impact(corp.example/x) on testdata/reentry
// ./cmd/reentry, though its own package f becomes unreachable. Modules, and
// so both derived views, never contains a first-party module, because
// moduleImpacts scopes and counts EXTERNAL packages only.
//
// This is not a reading step 9 picks. §3.5's figures are read off `packages
// lost`, which §3.4 names as L_X and A2 restricts to external packages
// ("EXTERNAL packages lost when X's entry edges are cut", at the definition
// site), so a first-party module has nothing in L_X and cannot be affected.
// §3.5's one-line definition still says "at least one of its packages became
// unreachable", naming no quantity - stale text predating A2, and what
// ADR-0004's own "deliberately not decided" bullet mistook for an open
// question. Both texts are drafted for repair in PENDING-DECISIONS O3, which
// records this DECIDED, with the specification text not yet caught up.
//
// Measured: impact(corp.example/x)'s Modules names exactly
// corp.example/{x,y,z}, the three external modules on this graph, and
// example.com/re - whose own package f becomes unreachable when x's entry
// edge is cut, per ADR-0004's own account of this fixture - is absent.
func TestReentryModuleAccountingExcludesFirstPartyModules(t *testing.T) {
	res := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/reentry"}})
	assertReachable(t, res, "./cmd/reentry", "example.com/re/cmd/reentry", "example.com/re/f",
		"corp.example/x", "corp.example/y", "corp.example/z")

	x := impactRootOf(t, res, "corp.example/x")
	assertSet(t, "impact(corp.example/x).Modules", moduleImpactModules(x),
		[]string{"corp.example/x", "corp.example/y", "corp.example/z"})
	for _, m := range x.Modules {
		if string(m.Module) == "example.com/re" {
			t.Fatalf("impact(corp.example/x).Modules contains the first-party module "+
				"example.com/re: %+v", x.Modules)
		}
	}
}

// moduleImpactModules is the module names of an ImpactResult's Modules, as
// strings, for comparison with assertSet.
func moduleImpactModules(r model.ImpactResult) []string {
	out := make([]string, 0, len(r.Modules))
	for _, m := range r.Modules {
		out = append(out, string(m.Module))
	}
	return out
}
