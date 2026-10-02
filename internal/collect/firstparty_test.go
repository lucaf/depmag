package collect

import (
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/model"
)

// Fixtures for spec §2.4 and §13.1 step 5: the first-party closure F0.
//
// Every assertion here is MEMBERSHIP, positive and negative, never a count -
// a count-only test cannot distinguish a correct F0 from either of the two
// wrong seedings §2.4 names by name ("every first-party package", "the
// target's module"), both of which widen F0 and falsify §3.4 (spec §2.4,
// ADR-0003's "the seed cannot be guessed").

// f0Set reads F0 as a set of plain strings, for readable assertions.
func f0Set(res *Result) map[string]bool {
	out := make(map[string]bool, len(res.FirstPartyClosure()))
	for id := range res.FirstPartyClosure() {
		out[string(id)] = true
	}
	return out
}

func assertF0(t *testing.T, res *Result, want []string, notWant []string) {
	t.Helper()
	got := f0Set(res)
	for _, w := range want {
		if !got[w] {
			t.Errorf("F0 missing %q; got %v", w, got)
		}
	}
	for _, nw := range notWant {
		if got[nw] {
			t.Errorf("F0 must NOT contain %q; got %v", nw, got)
		}
	}
	if len(got) != len(want) {
		t.Errorf("F0 = %v, want exactly %v", got, want)
	}
}

// --- B1: baseline and stdlib exclusion ---------------------------------------
//
// Catches: no traversal at all (F0 would be empty or seeds-only in a way that
// misses shared); stdlib admitted into F0. `encoding/hex` (resp.
// `compress/gzip`) is a real, non-vacuous negative: it IS a node of alpha's
// (resp. beta's) own graph, reached directly from onlyalpha (resp. onlybeta),
// so its exclusion is actually testing the moduleless-package stop clause.
//
// This does NOT also catch "target scoping lost, the mirror target pulling in
// the other binary's packages": `go list -deps ./cmd/alpha` never loads
// cmd/beta or onlybeta at all, so neither is ever a node of alpha's graph and
// asserting their absence from F0 would be vacuous - the same mistake the
// reachability guards elsewhere in this file exist to catch. That scoping
// property is enforced earlier, by collection itself keeping only the
// packages one `go list` invocation returned (§3.1), not by anything F0's
// algorithm decides.
func TestFirstPartyClosureBaseline(t *testing.T) {
	alpha := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})
	assertF0(t, alpha,
		[]string{
			"example.com/twotargets/cmd/alpha",
			"example.com/twotargets/internal/onlyalpha",
			"example.com/twotargets/internal/shared",
		},
		[]string{"encoding/hex"},
	)

	beta := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/beta"}})
	assertF0(t, beta,
		[]string{
			"example.com/twotargets/cmd/beta",
			"example.com/twotargets/internal/onlybeta",
			"example.com/twotargets/internal/shared",
		},
		[]string{"compress/gzip"},
	)
}

// --- B2: reentry, THE CRITICAL RUNTIME-GRAPH fixture -------------------------
//
// example.com/re/f is first-party, in the target's own module, and present in
// the graph for ./cmd/reentry - but reachable only through the external
// module corp.example/x (cmd/reentry -> x -> f). Both wrong seedings named in
// §2.4 get this fixture wrong:
//
//   - "every first-party package" would admit f into ./cmd/reentry's F0,
//     because f is first-party and present in the graph, full stop.
//   - "the target's module" would admit f too, because f is owned by
//     example.com/re, the target's own module.
//
// Only "the target's MATCHED packages, reached by first-party edges" gets
// this right: ./cmd/reentry matches only cmd/reentry itself, f is never a
// seed, and the only edge reaching f (x -> f) already left F0 at x.
//
// This is NOT the only fixture in this file that fails under both wrong
// seedings named above - B5b (the localthrough fixture, below) also fails
// under both, and is also a real runtime graph. What IS unique to THIS
// fixture: it is the only one where the re-entry happens through a genuinely
// EXTERNAL module (corp.example/x) rather than a local one or a generated
// test artifact - it is the frontier-restriction counterexample spec §2.5
// itself describes, measured rather than merely quoted.
//
// The mirror target ./cmd/direct imports f DIRECTLY (cmd/direct -> f is a
// first-party edge from a seed), so f IS in that target's F0. The mirror
// catches the over-correction of excluding any first-party package that
// happens to have an external importer somewhere in the graph - f has one in
// both targets, and only one of them puts f in F0.
func TestFirstPartyClosureStopsAtExternalEvenWhenItReenters(t *testing.T) {
	reentry := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/reentry"}})
	// A negative assertion about a package absent from the graph proves
	// nothing (measured: replacing corp.example/x's import of f with nothing
	// still passes the assertF0 below). Pin that f is actually reachable in
	// THIS target's graph before asserting it is excluded from F0.
	if !paths(reentry)["example.com/re/f"] {
		t.Fatal("the fixture is wrong: example.com/re/f must be reachable " +
			"(via corp.example/x) for the negative F0 assertion below to mean anything")
	}
	assertF0(t, reentry,
		[]string{"example.com/re/cmd/reentry"},
		[]string{
			"example.com/re/f",
			"corp.example/x",
			"corp.example/y",
			"corp.example/z",
		},
	)

	direct := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/direct"}})
	assertF0(t, direct,
		[]string{"example.com/re/cmd/direct", "example.com/re/f"},
		[]string{"corp.example/x", "corp.example/y", "corp.example/z"},
	)
}

// --- B3: an external head is excluded ----------------------------------------
//
// Named for what it pins, not for what it might suggest: corp.example/auth
// and corp.example/auth/jwt are both leaf packages here (neither imports
// anything in THIS fixture - vendorplain's auth.go has no imports, unlike
// versioned's, below), so this fixture exercises ADMISSION of an external
// head only. It does not exercise "traversal stops AT the external head and
// does not continue past it", because there is nothing past it to continue
// into - that stronger claim would need auth or jwt to import a first-party
// package, which neither does here. Renamed from "StopsAtExternal" to avoid
// overclaiming the latter.
func TestFirstPartyClosureExcludesAnExternalHead(t *testing.T) {
	res := collectFixture(t, "vendorplain", Options{Patterns: []string{"./cmd/v"}})
	// A negative assertion about a package absent from the graph proves
	// nothing (measured: replacing cmd/v's imports of auth and jwt with
	// nothing still passes the assertF0 below). Pin that both are actually
	// reachable in THIS target's graph before asserting they are excluded
	// from F0.
	for _, id := range []string{"corp.example/auth", "corp.example/auth/jwt"} {
		if !paths(res)[id] {
			t.Fatalf("the fixture is wrong: %s must be reachable "+
				"for the negative F0 assertion below to mean anything", id)
		}
	}
	assertF0(t, res,
		[]string{"example.com/vend/cmd/v"},
		[]string{"corp.example/auth", "corp.example/auth/jwt"},
	)
}

// --- B4: mirror of B3 - CLASS decides admission, not provenance --------------
//
// versioned asserts corp.example/* first-party by configuration. Once the
// module's CLASS is first-party, it is ADMITTED regardless of how it got that
// class (version-resolved + assertion, here; a target-owning module
// elsewhere). This is the mirror that proves B3 is about class, not about
// "vendored code never enters F0".
//
// UNLIKE B3, auth is NOT a leaf here: versioned's auth.go imports
// corp.example/auth/jwt, and cmd/v imports only auth directly - jwt is
// reachable from the seed ONLY through auth. So this test pins admission AND
// expansion past the admitted head: it is the only real-graph test in this
// file where a first-party head reached by assertion (rather than by target
// ownership) must itself be walked for further edges, not merely added to
// F0. Measured: a mutant that admits a first-party head to F0 but expands it
// only when its module is one of the SEEDS' own modules (i.e. treats a
// transitively-first-party module as admitted-but-inert) fails here with
// `F0 missing "corp.example/auth/jwt"`, and would NOT have failed against
// the earlier, all-leaf version of this fixture.
func TestFirstPartyClosureAdmitsAndExpandsAnAssertedFirstPartyHead(t *testing.T) {
	res := collectFixture(t, "versioned", Options{Patterns: []string{"./cmd/v"}})
	assertF0(t, res,
		[]string{
			"example.com/vend/cmd/v",
			"corp.example/auth",
			"corp.example/auth/jwt",
		},
		nil,
	)
}

// --- B4b: ./vendor/... as the target, decided_by target ----------------------
//
// ADR-0003 accepts ./vendor/... as a target: the vendored modules become
// first-party, decided_by target, with no assertion. F0 must be exactly the
// matched set here, since both packages ARE the seeds and there is no further
// edge between them to traverse. Catches keying first-party on `Main` or on
// "the main module" - vendorplain's main module (example.com/vend) matches
// NOTHING under this target, so an implementation reading first-party off
// Main would produce an empty F0 instead of the vendored pair.
func TestFirstPartyClosureUnderVendorDirectoryAsTarget(t *testing.T) {
	res := collectFixture(t, "vendorplain", Options{Patterns: []string{"./vendor/..."}})

	for _, id := range []model.PackageID{"corp.example/auth", "corp.example/auth/jwt"} {
		if !matchedSet(res)[id] {
			t.Errorf("%s must be matched under ./vendor/...; matched=%v", id, res.MatchedPackages)
		}
	}
	for _, m := range res.Modules {
		if m.Path == "corp.example/auth" && m.DecidedBy != model.ByTarget {
			t.Errorf("corp.example/auth decided_by = %s, want target", m.DecidedBy)
		}
	}
	// example.com/vend/cmd/v is not asserted absent here: it is not a node of
	// THIS target's graph at all under ./vendor/... (the pattern never
	// resolves it), so a negative assertion about it would be vacuous -
	// exactly the mistake the reachability guards elsewhere in this file
	// exist to catch. assertF0's exact-length check already fails if
	// anything unexpected shows up in F0.
	assertF0(t, res,
		[]string{"corp.example/auth", "corp.example/auth/jwt"},
		nil,
	)
}

// --- B5: stop at local, both species -----------------------------------------
//
// Two species of local in two different graphs: a workspace member owning no
// matched package (classified's tools module), and a replace-local module
// (matchednotreachable's dep module). Catches an implementation handling one
// species (say, Replace != nil) but not the other, or vice versa.
func TestFirstPartyClosureStopsAtLocalWorkspaceMember(t *testing.T) {
	res := collectFixture(t, "classified", Options{Patterns: []string{"./app/cmd/app"}})
	assertF0(t, res,
		[]string{
			"example.com/cl/app/cmd/app",
			"example.com/cl/sibling",
		},
		[]string{"example.com/cl/tools"},
	)
}

func TestFirstPartyClosureStopsAtLocalReplace(t *testing.T) {
	res := collectFixture(t, "matchednotreachable", Options{Patterns: []string{"./cmd/app"}})
	assertF0(t, res,
		[]string{"example.com/mnr/cmd/app"},
		[]string{"example.com/dep"},
	)
}

// --- B5b: a local head's children must not be admitted either ---------------
//
// localthrough: a go.work with two members, example.com/lt/app (owns the
// target) and example.com/lt/tools (a workspace member owning no matched
// package, hence local). cmd/app -> tools (local, stop) -> deep, and deep is
// a package of the TARGET'S OWN MODULE (example.com/lt/app) - first-party,
// present in the graph, reachable by an edge whose ONLY path runs through the
// local head tools.
//
// §2.4 has two stop clauses, external and local, and every other fixture in
// this file leaves the local-stop clause and the "children of a stopped head"
// question observationally identical: in every other local-boundary fixture
// here, the local head either has no first-party out-edge at all
// (matchednotreachable's dep has none; classified's tools has none either) or
// its out-edges land on a package already in F0 by another path (testseeds'
// sib/s [a.test] -> a [a.test]: a [a.test] is already seeded directly by
// clause 1, so re-entering it through sib/s reveals nothing). This fixture is
// the one where the local head has an out-edge into a first-party package
// reachable NO OTHER WAY. An implementation that walks the edges of every
// VISITED node - rather than only nodes already admitted to F0 - would expand
// tools's edge into deep and wrongly add deep to F0, without ever adding tools
// itself (tools still fails the ownership check, so a naive "did we filter
// this node" audit would not catch the bug either).
//
// The mirror target ./... (run from the app member directory) matches deep
// DIRECTLY, so deep enters F0 as its own seed there regardless of tools. That
// shows what deep looks like when it IS a seed; it does NOT by itself prove
// the negative assertion above isn't vacuous, because ./... reaches deep
// through its own pattern match whether or not the tools -> deep edge exists
// at all - the reachability guard inside the test below is what actually
// carries that proof, by pinning that deep is present in ./cmd/app's graph
// (i.e. that the tools -> deep edge is real) before asserting deep is absent
// from F0.
func TestFirstPartyClosureDoesNotAdmitAPackageOnlyReachableThroughALocalHead(t *testing.T) {
	res := collectFixture(t, "localthrough/app", Options{Patterns: []string{"./cmd/app"}})
	// A negative assertion about a package absent from the graph proves
	// nothing (measured: removing tools's import of deep still passes the
	// assertF0 below). Pin that deep is actually reachable - via tools - in
	// THIS target's graph before asserting it is excluded from F0.
	if !paths(res)["example.com/lt/app/deep"] {
		t.Fatal("the fixture is wrong: example.com/lt/app/deep must be reachable " +
			"(via tools) for the negative F0 assertion below to mean anything")
	}
	assertF0(t, res,
		[]string{"example.com/lt/app/cmd/app"},
		[]string{"example.com/lt/tools", "example.com/lt/app/deep"},
	)
}

func TestFirstPartyClosureIncludesTheDeepPackageWhenItIsDirectlyMatched(t *testing.T) {
	res := collectFixture(t, "localthrough/app", Options{Patterns: []string{"./..."}})
	assertF0(t, res,
		[]string{"example.com/lt/app/cmd/app", "example.com/lt/app/deep"},
		[]string{"example.com/lt/tools"},
	)
}

// --- B6: moduleless seed ------------------------------------------------------
//
// `fmt ./cmd/v` matches both a moduleless package (fmt, stdlib) and a
// first-party one. Catches `f0 := set(seeds)` as the traversal's initial
// state - the most natural way to write this wrong, and the one for which
// §2.4 alone is silent: ADR-0003 rule 8 is the deciding text ("fmt owns no
// module and receives no ownership class, so it cannot be inside a
// first-party closure").
func TestFirstPartyClosureExcludesAModulelessSeed(t *testing.T) {
	res := collectFixture(t, "vendorplain", Options{Patterns: []string{"fmt", "./cmd/v"}})

	if !matchedSet(res)["fmt"] {
		t.Fatalf("fmt must be matched; matched=%v", res.MatchedPackages)
	}
	assertF0(t, res,
		[]string{"example.com/vend/cmd/v"},
		[]string{"fmt"},
	)
}

// --- B7: test variants across all three test modes --------------------------
//
// testseeds/app, target ./a. Catches: running the runtime load under include
// (verified: G_runtime has no test variants at all, so none of the bracketed
// members below could appear); merging variants early (verified: an early
// merge would produce bare "example.com/app/b" rather than the bracketed
// "example.com/app/b [example.com/app/a.test]" the exact-match assertion
// requires); seeding the test binary itself as a fourth seed (verified:
// a.test would then wrongly appear in F0, which the negative assertion
// below explicitly checks).
//
// It does NOT independently verify that a [a.test] - the clause-1 VARIANT of
// the base seed a - is put into F0 BY BEING SEEDED, as opposed to being
// merely reachable some other way. Measured: dropping a [a.test] from the
// seed set entirely, while keeping a_test [a.test] (the clause-2 seed)
// unchanged, still produces the identical F0 here, because a_test [a.test]
// -> b [a.test] -> a [a.test] reaches it anyway regardless of whether it was
// ever a seed. Projection under `only` is likewise not this test's job - see
// TestFirstPartyClosureOnlyModeMembershipMatchesInclude.
func TestFirstPartyClosureExcludeModeHasNoTestVariants(t *testing.T) {
	res := collectFixture(t, "testseeds/app", Options{Patterns: []string{"./a"}})
	// assertF0's exact-length check already fails on any unexpected member -
	// a bracketed variant included.
	assertF0(t, res, []string{"example.com/app/a"}, nil)
}

func TestFirstPartyClosureIncludeModeAddsTestVariantsAndStopsAtSibling(t *testing.T) {
	res := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"},
		Flags:    buildctx.Flags{Tests: "include"},
	})
	assertF0(t, res,
		[]string{
			"example.com/app/a",
			"example.com/app/a [example.com/app/a.test]",
			"example.com/app/a_test [example.com/app/a.test]",
			"example.com/app/b [example.com/app/a.test]",
		},
		[]string{
			"example.com/sib/s [example.com/app/a.test]",
			"example.com/app/a.test",
		},
	)
}

func TestFirstPartyClosureOnlyModeMembershipMatchesInclude(t *testing.T) {
	// "only" is a projection of REPORTED sets, never of the analysis graph or
	// of F0 (spec §10.2): the membership must be identical to include's,
	// even though what gets REPORTED from it later will be projected.
	//
	// A discriminator since §13.1 step 14. "only" now takes a second,
	// runtime load and projects reported sets (internal/collect/reported.go),
	// so there is projection code that could reach F0 and a second graph that
	// could stand in for G_test. Measured at 997938a: deleting from F0, in
	// reportingView, every member the projection drops fails this test with
	// "F0 membership differs by mode". Before step 14 it was a regression
	// guard that could not fail (DEFECTS.md D6).
	include := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"},
		Flags:    buildctx.Flags{Tests: "include"},
	})
	only := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"},
		Flags:    buildctx.Flags{Tests: "only"},
	})

	gotInclude, gotOnly := f0Set(include), f0Set(only)
	if len(gotInclude) != len(gotOnly) {
		t.Fatalf("F0 membership differs by mode: include=%v only=%v", gotInclude, gotOnly)
	}
	for id := range gotInclude {
		if !gotOnly[id] {
			t.Errorf("only mode is missing %s, present under include", id)
		}
	}
}

// --- B8: multi-module seed -----------------------------------------------------
//
// A target spanning two modules in a workspace (§4.3.1's spanning case) must
// seed F0 from the matched packages of BOTH modules. workoutside/app's
// main.go and sib/lib.go both import nothing, so there is no edge between the
// two modules' packages here - this fixture pins that the SEED SET is the
// union across patterns/modules, not that traversal crosses between two
// target-owning modules over a first-party edge.
//
// No fixture in this file joins two TARGET-OWNING modules over a first-party
// edge. Cross-module first-party edges DO exist here, and are traversed: this
// file asserts two of them, and each has exactly one target-owning end -
// versioned's example.com/vend/cmd/v -> corp.example/auth (B4; the far module
// is first-party by assertion, not by target ownership) and classified's
// example.com/cl/app/cmd/app -> example.com/cl/sibling (B5, same). An earlier
// version of this comment claimed every first-party edge here stays within one
// module, which those two edges contradict. MILESTONE-0004 follow-up 4 tracks
// the remaining gap - both ends target-owning - and names the same two edges.
// Named for what it pins: the seed union, not cross-module traversal.
func TestFirstPartyClosureSeedsFromBothMatchedModules(t *testing.T) {
	res := collectFixture(t, "workoutside/app", Options{
		Patterns: []string{"./...", "../sib/..."},
	})
	assertF0(t, res,
		[]string{"example.com/wo/app", "example.com/wo/sib"},
		nil,
	)
}

// §11 "`go.work` workspace, target in one module": only the target-owning
// module is first-party; siblings are `local` despite Main=true. The
// first-party set is asserted exactly. localboundary ./cmd/app is used rather
// than workspace ./app/..., whose target imports nothing, so no sibling is in
// its graph and "siblings are local" would hold of an empty set: here the
// sibling member example.com/lb/tools is reachable, reported Main=true by the
// Go command as every workspace member is, and still local.
func TestAWorkspaceTargetInOneModuleMakesOnlyThatModuleFirstParty(t *testing.T) {
	res := collectFixture(t, "localboundary/app", Options{Patterns: []string{"./cmd/app"}})
	if !res.Context.InWorkspace() {
		t.Fatal("fixture drifted: localboundary is analysed outside workspace mode")
	}
	var first []string
	for _, m := range res.Modules {
		if m.Ownership == model.FirstParty {
			first = append(first, m.Path)
		}
	}
	assertSet(t, "first-party modules", first, []string{"example.com/lb/app"})
	tools := moduleNamed(t, res, "example.com/lb/tools")
	if !tools.Main {
		t.Fatalf("fixture drifted: example.com/lb/tools is not Main; the case needs a workspace sibling")
	}
	if tools.Ownership != model.Local || tools.DecidedBy != model.ByWorkspaceMember {
		t.Errorf("example.com/lb/tools = %s/%s, want local/workspace-member", tools.Ownership, tools.DecidedBy)
	}
}
