package collect

import (
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
)

// Fixtures for spec §2.5, §2.6 and §13.1 step 7: direct roots and their
// entry edges, derived from F0 alone (§2.4) and stored explicitly (§2.6:
// "must be stored explicitly, not recomputed implicitly").
//
// See each test's own comment for what it pins. This file has more than
// once stated a summary of its own coverage that turned out wrong within a
// commit or two - nothing here substitutes for reading the tests below.

// rootEdges reads DirectRoots as module -> "from->to" edge strings, for
// readable assertions, preserving whatever order DirectRoots returns rather
// than re-sorting here - a real `go list` graph does not reliably exercise
// DirectRoots' own sort, so an exact-order expectation in this file is not
// itself that sort's pin.
func rootEdges(res *Result) map[string][]string {
	out := make(map[string][]string, len(res.DirectRoots()))
	for _, dr := range res.DirectRoots() {
		edges := make([]string, 0, len(dr.EntryEdges))
		for _, e := range dr.EntryEdges {
			edges = append(edges, string(e.From)+"->"+string(e.To))
		}
		out[string(dr.Module)] = edges
	}
	return out
}

// assertDirectRoots checks direct roots by NAME - both that `want`'s modules
// are present with exactly `want`'s edges, and that no other module is a
// root at all. A count-only check here would pass an implementation that
// finds the right NUMBER of roots for the wrong reason.
func assertDirectRoots(t *testing.T, res *Result, want map[string][]string) {
	t.Helper()
	got := rootEdges(res)
	for mod, edges := range want {
		gotEdges, ok := got[mod]
		if !ok {
			t.Errorf("direct roots missing module %q; got %v", mod, got)
			continue
		}
		if !slices.Equal(gotEdges, edges) {
			t.Errorf("module %q entry edges = %v, want %v", mod, gotEdges, edges)
		}
	}
	if len(got) != len(want) {
		t.Errorf("direct roots = %v, want exactly %v", got, want)
	}
}

// --- Acceptance: corp.example/y IS a direct root under ./cmd/direct --------
//
// This is the case the sentence deleted from §3.4 by ADR-0004 claimed was
// impossible: "Later re-entries into first-party code do not produce further
// entry edges, because the re-entered packages are not in F0." Measured false
// in DEFECTS.md D7 - f IS in F0 here, by the independent edge
// cmd/direct -> f, so f's own edge to y IS an entry edge under §2.6's closed
// formula, whatever any path re-entering f did on the way.
//
// The graph (identical to D7's and ADR-0004's hand-derivation):
//
//	cmd/direct -> {x, f}    x -> f    f -> y    y -> z
//	cmd/direct, f  example.com/re      first-party (target's own module)
//	x, y, z        corp.example/{x,y,z}  external, one module each
//	F0 = {cmd/direct, f}
//
// Concretely, this catches an implementation that derives entry edges by
// scanning only the target's OWN package (or the matched/seed packages),
// rather than every package in F0. Such an implementation gets F0 itself
// right (F0's algorithm is unaffected by any of this - DEFECTS.md D7) and
// gets ./cmd/direct's FIRST entry edge right (cmd/direct -> x, since
// cmd/direct is a seed), but stops there: f is in F0 without being a seed,
// reached from it by the first-party edge cmd/direct -> f, and an
// implementation that never re-scans an F0 member discovered mid-traversal
// never visits f's own edges, so it silently drops corp.example/y as a
// direct root. That is exactly the implementation the deleted §3.4 sentence
// would have justified.
func TestDirectRootsFrontierExtendsThroughReEnteredF0Member(t *testing.T) {
	res := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/direct"}})

	// Reachability guard: a negative or positive assertion about a package
	// absent from the target's own graph proves nothing (the standing
	// project defect this file's own review checklist calls out). Confirm
	// the packages this test reasons about are actually nodes of THIS
	// target's graph before trusting any root/edge assertion below.
	for _, want := range []string{
		"example.com/re/cmd/direct", "example.com/re/f",
		"corp.example/x", "corp.example/y", "corp.example/z",
	} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/direct "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/x": {"example.com/re/cmd/direct->corp.example/x"},
		"corp.example/y": {"example.com/re/f->corp.example/y"},
	})
	// corp.example/z is reachable (guarded above) and deliberately absent
	// from `want`: y -> z is external -> external, its tail y is never in
	// F0, so it is not an entry edge under any reading and z is not a root.
	// assertDirectRoots' exact-count check already enforces this; spelled
	// out here because a reader checking "is z a root" should find the
	// answer stated, not merely implied by a count.
}

// --- §11.2's frontier-root fixture: Y must NOT be a root under ./cmd/reentry
//
// DECISION, recorded prominently per this task's brief: testdata/reentry's
// existing ./cmd/reentry target ALREADY IS §11.2's fixture, edge for edge.
// No new fixture was built. The correspondence, checked against §11.2's text:
//
//	§11.2 shape                          reentry, ./cmd/reentry
//	target [first-party] -> X/x          cmd/reentry -> corp.example/x       (only edge cmd/reentry has)
//	X/x -> F/f (first-party)             corp.example/x -> example.com/re/f  (vendored external importing back into the target's own module)
//	F/f -> Y/y (external)                example.com/re/f -> corp.example/y
//	Y/y -> Z/z (external)                corp.example/y -> corp.example/z
//
// §11.2 expects `F0 = {target}` (f not first-party-reachable) and
// `direct roots = {X}` (Y is NOT a root). The F0 half is already pinned,
// by name, in firstparty_test.go's
// TestFirstPartyClosureStopsAtExternalEvenWhenItReenters, which asserts
// exactly F0 = {"example.com/re/cmd/reentry"} with f, x, y, z all excluded.
// What was MISSING - and is what this test adds - is any assertion about
// direct roots, since step 7 did not exist before this change: §11.2's
// `impact(X)` and `who Z` lines are step 8/11 territory and are correctly
// left unbuilt here.
//
// §11.2 illustrates F/f as "e.g. a workspace module asserted first-party";
// here f is first-party because it shares the target's own module
// (example.com/re) rather than by a separate assertion. That difference is
// immaterial to §2.4/§2.5/§2.6, which classify by Ownership alone and name no
// mechanism for how a module came to be first-party. MILESTONE-0004 follow-up
// 4 makes the general point this relies on, of a different pair of cases
// ("a first-party edge between two target-owning modules"): "admission is
// class-only", so what decided a module's Ownership does not change how §2.4
// or §2.6 treat it once decided.
//
// Concretely, this catches an implementation using §2.5's OTHER named-wrong
// rule: "any external module imported by any first-party package" instead of
// "imported by a package in F0". Under that rule f - first-party, just not
// in F0 for this target - would qualify as a source of entry edges because it
// IS first-party, and f -> y would be wrongly counted, making
// corp.example/y a second direct root here. §2.5's own worked example (the
// abstract target->X->F->Y->Z graph) makes exactly this point in prose; this
// fixture is the same shape, measured on a real `go list` graph rather than
// quoted.
func TestDirectRootsFrontierRootFixtureExcludesReEnteredModule(t *testing.T) {
	res := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/reentry"}})

	for _, want := range []string{
		"example.com/re/cmd/reentry", "example.com/re/f",
		"corp.example/x", "corp.example/y", "corp.example/z",
	} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/reentry "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/x": {"example.com/re/cmd/reentry->corp.example/x"},
	})
	// corp.example/y and corp.example/z are reachable (guarded above) and
	// deliberately absent from `want`: this is §11.2's "Y is NOT a root"
	// assertion. assertDirectRoots' exact-count check enforces it; the
	// weaker rule this test exists to catch is described above, not merely
	// asserted against.
}

// --- Real-graph coverage: E_X is the WHOLE set of qualifying edges, not one
// edge per (module, tail) --------------------------------------------------
//
// vendorplain/./cmd/v is the only fixture in this package where a single
// package imports TWO packages of the SAME external module directly:
// cmd/v -> corp.example/auth and cmd/v -> corp.example/auth/jwt. §2.6 defines
// E_X as a set-builder expression over every qualifying edge; an
// implementation that keeps only one entry edge per (module, tail) - a
// dedup that looks harmless, since it never changes which MODULES are roots
// - would silently drop jwt's edge here, and no other fixture in this
// package would notice: every other real-graph entry edge in this file has a
// tail that reaches its module through exactly one package.
func TestDirectRootsCollectsEveryEntryEdgeIntoOneModule(t *testing.T) {
	res := collectFixture(t, "vendorplain", Options{Patterns: []string{"./cmd/v"}})

	for _, want := range []string{"corp.example/auth", "corp.example/auth/jwt"} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/v "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/auth": {
			"example.com/vend/cmd/v->corp.example/auth",
			"example.com/vend/cmd/v->corp.example/auth/jwt",
		},
	})
}

// --- Real-graph coverage: an edge whose TAIL is outside F0 is never an
// entry edge, even into a module some other edge already made a root -------
//
// testdata/localboundary is ADR-0004's "Required fixtures" F1 geometry: a
// go.work workspace with a local member (`tools`) alongside the target,
// plus one vendored external module (`corp.example/e`) reachable from BOTH
// the target and that local member, vendor/ at the workspace root as
// wsvendor requires. `cmd/app` imports `corp.example/e` directly AND
// imports `tools`, which ALSO imports `e`. `tools` is `local` (owns no
// matched package, no assertion) and is never admitted to F0, so its edge
// into `e` must not appear, however tempting "e is already a root, so count
// every edge into any of its packages" is as an implementation shortcut -
// §2.6 is explicit: "Edges into X originating outside F0 are not entry
// edges."
//
// ADR-0004's F1 text about this geometry predates step 7 and is now stale;
// see DEFECTS.md D8 for the correction.
//
// Paired with testdata/assertedtail: same geometry, differing only in
// whether the workspace member is `local` or asserted first-party - see
// that fixture's test for the other half.
func TestDirectRootsExcludesEdgesFromOutsideF0(t *testing.T) {
	res := collectFixture(t, "localboundary/app", Options{Patterns: []string{"./cmd/app"}})

	for _, want := range []string{
		"example.com/lb/app/cmd/app", "example.com/lb/tools", "corp.example/e",
	} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/app "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/e": {"example.com/lb/app/cmd/app->corp.example/e"},
	})
	// tools -> e is reachable (guarded above) and deliberately absent: tools
	// is never in F0 (it is `local`), so its edge into e is not an entry
	// edge under §2.6, regardless of e already being a root through cmd/app's
	// own edge.
}

// --- Real-graph coverage: a `local` head is never an entry edge, on a graph
// with no external module at all --------------------------------------------
//
// A head test widened from "== model.External" to "!= model.FirstParty" -
// which would wrongly admit a `local` head too - is caught by more than
// this one test: it also fails TestDirectRootsExcludesEdgesFromOutsideF0,
// because localboundary's `tools` is ALSO a `local` head reachable from an
// F0 member, and assertDirectRoots' exact-count check turns that extra root
// into a failure, not a silent pass. What THIS test adds is not
// distinguishing-power the mutant otherwise lacks - it is a graph with NO
// external module anywhere, so its failure has one cause: localthrough's
// only edge leaving F0 (cmd/app -> tools) is into a `local` module, and the
// correct answer, zero direct roots, cannot be confused with an
// external-module assertion going right for the wrong reason.
func TestDirectRootsNoRootsWhenTheOnlyBoundaryIsLocal(t *testing.T) {
	res := collectFixture(t, "localthrough/app", Options{Patterns: []string{"./cmd/app"}})

	if !paths(res)["example.com/lt/tools"] {
		t.Fatal("fixture broken: example.com/lt/tools must be reachable under " +
			"./cmd/app for this test's assertion to mean anything")
	}

	assertDirectRoots(t, res, nil)
}

// --- Real-graph coverage: an entry-edge tail outside the target's own
// module, first-party BY ASSERTION rather than by owning a matched package --
//
// Every OTHER entry-edge tail in every real-graph test in this package is in
// the TARGET'S OWN module: example.com/vend/cmd/v, example.com/re/cmd/direct,
// example.com/re/cmd/reentry, example.com/re/f, example.com/lb/app/cmd/app -
// all under the target's own module path. So "a tail must be an F0 member
// that also owns a matched package, or shares the target's module" -
// §2.4's second named-wrong SEEDING ("the target's module"), transposed one
// step downstream to entry-edge derivation - passes every other test in this
// file, because nothing here distinguishes "f is in F0" from the narrower
// "f is in F0 and is target-owned".
//
// testdata/assertedtail separates them: `lib` is first-party PURELY by
// `.depmag.json` assertion (MILESTONE-0004 follow-up 4: "admission is
// class-only" - what decided lib's Ownership does not change how §2.6 reads
// it), owns no matched package, and is a DIFFERENT module from the target
// (example.com/at/app vs example.com/at/lib) - yet lib's own edge into
// corp.example/e is exactly as much an entry edge as cmd/v's or cmd/direct's.
//
// `cmd/app` ALSO imports corp.example/e directly, so this fixture carries a
// second load-bearing shape (review finding B6): two DIFFERENT F0 tails
// (cmd/app and lib) both entering the SAME external package. §2.6 defines
// E_X as a set of edges, not of heads; an implementation that records only
// the first edge into each external PACKAGE - dropping cmd/app -> e or
// lib -> e, whichever it visits second - would still compute the right
// SET of root modules and the right SET of heads, and would be caught by no
// other fixture in this package, since vendorplain's two entry edges (B1)
// share one tail and localboundary's (B1 over-reporting) has only one
// F0-side edge into e. B6's escalation is why this matters beyond coverage:
// §3.4's last-crossing disjointness proof takes THE edge whose tail is the
// path's last F0 member, and head-deduping can discard exactly that edge,
// which is what the last-crossing argument does not allow for - it assumes
// E_X is complete as a SET of edges, not a set of reachable heads.
func TestDirectRootsTailOutsideTargetModuleByAssertion(t *testing.T) {
	res := collectFixture(t, "assertedtail/app", Options{Patterns: []string{"./cmd/app"}})

	for _, want := range []string{
		"example.com/at/app/cmd/app", "example.com/at/lib", "corp.example/e",
	} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/app "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/e": {
			"example.com/at/app/cmd/app->corp.example/e",
			"example.com/at/lib->corp.example/e",
		},
	})
}

// --- Real-graph coverage: §4.6's assertion contract, not "the module has a
// version", decides admission at step 7 ---------------------------------
//
// §2.3 warns that version resolution is provenance, not authorship. §4.6
// says a versioned module leaves the external surface only through an
// explicit assertion or an anchored target naming it - "no heuristic may
// do it" - not through the module simply having a version. Review (finding
// B7) found that replacing DirectRoots' head test with "the module has a
// version" - leaving F0 untouched - passed every test in this package: in
// vendorplain, reentry and localboundary alike, the external modules happen
// to be exactly the versioned ones, so a version-based reading and an
// Ownership-based reading of "external" never disagreed anywhere.
//
// `versioned/./cmd/v` separates them on a real graph: `cmd/v` imports
// `corp.example/auth`, which in turn imports `corp.example/auth/jwt` (a
// chain - see firstparty_test.go, where this same fixture's chain shape is
// independently load-bearing for a different reason; it is not
// vendorplain's fan of two direct imports). versioned's `.depmag.json`
// asserts `corp.example/*` first-party: `corp.example/auth` (one module,
// owning both packages) is STILL version-resolved, and a version-based
// head test would still call it an external root. Correctly, per §4.6, the
// assertion moves both packages into F0 and out of the external surface
// entirely: zero direct roots. `assertedtail` cannot substitute for this -
// there the version-resolved module (corp.example/e) IS the external one,
// so a version-based reading and the correct one coincide.
func TestDirectRootsAssertedVersionedModuleIsNeverARoot(t *testing.T) {
	res := collectFixture(t, "versioned", Options{Patterns: []string{"./cmd/v"}})

	for _, want := range []string{"corp.example/auth", "corp.example/auth/jwt"} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/v "+
				"for this test's assertion to mean anything", want)
		}
	}

	// The whole point of this test is that corp.example/auth is STILL a
	// version-resolved module despite the assertion - guard that directly,
	// not just its reachability, or a future edit to this fixture (a
	// replace, a workspace member) could silently stop this test from
	// discriminating anything while still passing.
	versioned := false
	for _, m := range res.Modules {
		if m.Path == "corp.example/auth" && m.Version != "" {
			versioned = true
		}
	}
	if !versioned {
		t.Fatal("fixture broken: corp.example/auth must still be a version-resolved " +
			"module (Version != \"\") for this test's assertion to mean anything")
	}

	assertDirectRoots(t, res, nil)
}

// --- Real-graph coverage: E_X stays a SET of edges under --tests=include and
// --tests=only, where a test variant's raw Imports repeats an import its
// base package already has -------------------------------------------------
//
// `go list -deps -test` builds a test variant's Imports as
// p.TestImports++p.Imports with no deduplication - measured on this
// fixture, `cmd/app [cmd/app.test]`'s raw Imports contains corp.example/e
// TWICE, because both cmd/app/main.go and the in-package
// cmd/app/main_test.go import it. §2.6 gives exactly two entry edges here -
// one per F0 tail (cmd/app and its test variant) - not three. This is what
// closes the `--tests=include`/`--tests=only` coverage gap retired from
// MILESTONE-0005's *Known follow-ups* in this same change: `dupimport` is
// the only fixture in this file with BOTH `_test.go` files AND an external
// module reachable under a test-aware load: every other fixture used in
// this file has an external module, but none of them has any `_test.go`
// file at all - and the shape that exposed the multiset defect
// TestTestVariantImportsAreDeduplicated (collect_test.go) pins at the
// package/graph level - these tests pin the same fact one layer up, at
// DirectRoots' own output. The siting choice (dedup in collect.go's build(),
// not in DirectRoots) is itself pinned by this pair: relocating the dedup
// into DirectRoots was measured to leave this test green while
// TestTestVariantImportsAreDeduplicated fails, which is why the fix lives
// where a duplicate cannot reach graph.Edges at all rather than only being
// filtered on the way out of DirectRoots.
func TestDirectRootsUnderTestsIncludeHasExactlyTwoEntryEdges(t *testing.T) {
	res := collectFixture(t, "dupimport", Options{
		Patterns: []string{"./cmd/app"},
		Flags:    buildctx.Flags{Tests: "include"},
	})

	for _, want := range []string{
		"example.com/dp/cmd/app", "example.com/dp/cmd/app [example.com/dp/cmd/app.test]",
		"corp.example/e",
	} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/app "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/e": {
			"example.com/dp/cmd/app->corp.example/e",
			"example.com/dp/cmd/app [example.com/dp/cmd/app.test]->corp.example/e",
		},
	})
}

// TestDirectRootsUnderTestsOnlyHasExactlyTwoEntryEdges: `only` differs from
// `include` in what §10.2 requires to be REPORTED, never in what is
// analysed - both modes load and derive DirectRoots from the same `G_test`.
// This is the same assertion as
// TestDirectRootsUnderTestsIncludeHasExactlyTwoEntryEdges above, under
// `--tests=only`, so that the fix is not pinned under `include` alone while
// `only` - which §10.2 forbids projecting the GRAPH for, only the reported
// sets - silently relies on the same, unverified code path.
func TestDirectRootsUnderTestsOnlyHasExactlyTwoEntryEdges(t *testing.T) {
	res := collectFixture(t, "dupimport", Options{
		Patterns: []string{"./cmd/app"},
		Flags:    buildctx.Flags{Tests: "only"},
	})

	for _, want := range []string{
		"example.com/dp/cmd/app", "example.com/dp/cmd/app [example.com/dp/cmd/app.test]",
		"corp.example/e",
	} {
		if !paths(res)[want] {
			t.Fatalf("fixture broken: %q must be reachable under ./cmd/app "+
				"for this test's assertions to mean anything", want)
		}
	}

	assertDirectRoots(t, res, map[string][]string{
		"corp.example/e": {
			"example.com/dp/cmd/app->corp.example/e",
			"example.com/dp/cmd/app [example.com/dp/cmd/app.test]->corp.example/e",
		},
	})
}
