package reach

import (
	"slices"
	"testing"
	"time"

	"github.com/lucaf/depmag/internal/model"
)

// A real `go list -deps` graph is a DAG: the Go compiler refuses a package
// import cycle, so collect's fixtures can never exercise termination on one.
// This file constructs graphs directly - the same reason internal/ownership
// takes a plain Input rather than a collect.Result - to pin behaviour no
// fixture under internal/collect/testdata could ever produce.

const (
	moduleFP   = model.ModuleID("example.com/fp")
	moduleExt  = model.ModuleID("example.com/ext")
	moduleExt2 = model.ModuleID("example.com/ext2")
	moduleLoc  = model.ModuleID("example.com/local")
)

func firstPartyOnly(mods ...model.ModuleID) map[model.ModuleID]model.OwnershipClass {
	out := make(map[model.ModuleID]model.OwnershipClass, len(mods))
	for _, m := range mods {
		out[m] = model.FirstParty
	}
	return out
}

// withTimeout runs FirstPartyClosure on a separate goroutine and fails the
// test rather than hanging forever if it does not return. A real `go list`
// graph is acyclic and so can never exercise this path; a regression that
// reintroduces unconditional pushing (any node onto the stack regardless of
// membership, with no visited-check) would spin forever on a cycle, and a
// bug like that deserves a loud, bounded failure - not a suite that stalls
// until the test binary's own deadline kills it.
func withTimeout(t *testing.T, in Input) map[model.PackageID]bool {
	t.Helper()
	done := make(chan map[model.PackageID]bool, 1)
	go func() { done <- FirstPartyClosure(in) }()
	select {
	case got := <-done:
		return got
	case <-time.After(2 * time.Second):
		t.Fatal("FirstPartyClosure did not return within 2s; suspect an infinite loop on a cycle")
		return nil
	}
}

// TestFirstPartyClosureTerminatesOnACycle: a -> b -> c -> a, all first-party.
// F0 must be exactly {a, b, c} - every node in the cycle is reachable from
// the seed by a first-party-only path - and the call must return.
func TestFirstPartyClosureTerminatesOnACycle(t *testing.T) {
	in := Input{
		Edges: map[model.PackageID][]model.PackageID{
			"a": {"b"},
			"b": {"c"},
			"c": {"a"},
		},
		ModuleOf:  map[model.PackageID]model.ModuleID{"a": moduleFP, "b": moduleFP, "c": moduleFP},
		Ownership: firstPartyOnly(moduleFP),
		Seeds:     []model.PackageID{"a"},
	}
	got := withTimeout(t, in)
	want := map[model.PackageID]bool{"a": true, "b": true, "c": true}
	if len(got) != len(want) {
		t.Fatalf("F0 = %v, want %v", got, want)
	}
	for id := range want {
		if !got[id] {
			t.Errorf("F0 missing %s; got %v", id, got)
		}
	}
}

// TestFirstPartyClosureSelfLoopIsIdempotent: a -> a. Must not crash, loop, or
// duplicate; F0 = {a}.
func TestFirstPartyClosureSelfLoopIsIdempotent(t *testing.T) {
	in := Input{
		Edges:     map[model.PackageID][]model.PackageID{"a": {"a"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"a": moduleFP},
		Ownership: firstPartyOnly(moduleFP),
		Seeds:     []model.PackageID{"a"},
	}
	got := withTimeout(t, in)
	if len(got) != 1 || !got["a"] {
		t.Fatalf("F0 = %v, want exactly {a}", got)
	}
}

// TestFirstPartyClosureCycleThroughAnExternalNodeStaysExcluded: a -> b -> a
// (b EXTERNAL, cycle) AND b -> c (c FIRST-PARTY, behind the external node).
//
// A mutant that pushes every VISITED node (admitted or not) onto the
// traversal stack, filtering only at the point of ADDING to F0 - rather than
// at the point of EXPANDING - would visit b (rejected for F0, since it is
// external), but would still walk b's OWN edges because it was pushed onto
// the stack regardless of rejection, wrongly admitting c. The earlier version
// of this test used a -> b -> a alone: re-entering a through b's back-edge
// changes nothing (a is already admitted), so that mutant passed all five
// tests in this file. Measured. c is the node that actually depends on
// EXPANSION being gated on admission, not merely on the final F0 membership
// check - which is exactly the property internal/collect's
// TestFirstPartyClosureDoesNotAdmitAPackageOnlyReachableThroughALocalHead pins
// on a real (local, not external) graph; this is its constructed-graph,
// external-head, cycle-hardened counterpart.
func TestFirstPartyClosureCycleThroughAnExternalNodeStaysExcluded(t *testing.T) {
	in := Input{
		Edges: map[model.PackageID][]model.PackageID{
			"a": {"b"},
			"b": {"a", "c"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{"a": moduleFP, "b": moduleExt, "c": moduleFP},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP:  model.FirstParty,
			moduleExt: model.External,
		},
		Seeds: []model.PackageID{"a"},
	}
	got := withTimeout(t, in)
	if len(got) != 1 || !got["a"] {
		t.Fatalf("F0 = %v, want exactly {a}", got)
	}
}

// TestFirstPartyClosureEmptySeedsIsEmptyF0: no seeds, no crash, empty result.
// Collect never calls this with empty seeds (matched_packages is never empty
// in a successful result - §8), but the function itself must not assume a
// non-empty Seeds slice.
func TestFirstPartyClosureEmptySeedsIsEmptyF0(t *testing.T) {
	got := FirstPartyClosure(Input{
		Edges:     map[model.PackageID][]model.PackageID{"a": {"b"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"a": moduleFP, "b": moduleFP},
		Ownership: firstPartyOnly(moduleFP),
		Seeds:     nil,
	})
	if len(got) != 0 {
		t.Fatalf("F0 = %v, want empty", got)
	}
}

// TestFirstPartyClosureModulelessSeedIsDropped: a seed with no entry in
// ModuleOf (the stdlib / command-line-arguments case) is never admitted, and
// - since it is never pushed onto the traversal stack either - its edges are
// never explored, so a first-party package reachable only through it stays
// out of F0 too.
func TestFirstPartyClosureModulelessSeedIsDropped(t *testing.T) {
	in := Input{
		Edges:     map[model.PackageID][]model.PackageID{"fmt": {"a"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"a": moduleFP}, // "fmt" absent: no module
		Ownership: firstPartyOnly(moduleFP),
		Seeds:     []model.PackageID{"fmt"},
	}
	got := FirstPartyClosure(in)
	if len(got) != 0 {
		t.Fatalf("F0 = %v, want empty: a moduleless seed must not be admitted, "+
			"and must not be expanded either", got)
	}
}

// TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted: "a" owns a module -
// it has an entry in ModuleOf - but that module has no entry in Ownership at
// all (as opposed to an entry of model.External or model.Local). The rule is
// fail-closed (§4.1): admission requires Ownership[mid] == model.FirstParty
// exactly, so a module this function has no classification for must stop
// traversal exactly like an external or local one would, not fall through as
// the zero OwnershipClass value ("") were somehow safe.
//
// collect.Collect can never actually produce this shape - every module it
// passes to reach.Input has been classified - but the fail-closed behaviour
// on this surface was, before this test, neither documented precisely nor
// pinned anywhere: verified (§4.1's own reasoning about the ownership
// contract, not by any fixture), replacing the admission condition with
// `cls != model.External && cls != model.Local` leaves collect's entire
// fixture set green, because nothing under internal/collect/testdata builds
// a module with an unclassified Ownership entry.
func TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted(t *testing.T) {
	in := Input{
		Edges:     map[model.PackageID][]model.PackageID{"seed": {"a"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"seed": moduleFP, "a": "example.com/unclassified"},
		Ownership: firstPartyOnly(moduleFP), // "example.com/unclassified" has no entry
		Seeds:     []model.PackageID{"seed"},
	}
	got := FirstPartyClosure(in)
	if len(got) != 1 || !got["seed"] {
		t.Fatalf("F0 = %v, want exactly {seed}: a package whose module carries "+
			"no Ownership entry must not be admitted", got)
	}
}

// --- DirectRoots (§13.1 step 7, §2.5, §2.6) ---------------------------------
//
// These tests construct F0 and the graph directly rather than deriving F0
// via FirstPartyClosure first, for the same reason the F0 tests above build
// graphs by hand: the property under test is what DirectRoots does GIVEN an
// F0, not how F0 itself is computed. internal/collect's
// directroots_test.go pins the same function against real `go list` graphs,
// including the two named in this task's acceptance criteria.

func rootModules(roots []model.DirectRoot) []model.ModuleID {
	out := make([]model.ModuleID, 0, len(roots))
	for _, r := range roots {
		out = append(out, r.Module)
	}
	return out
}

func edgeStrings(edges []model.Edge) []string {
	out := make([]string, 0, len(edges))
	for _, e := range edges {
		out = append(out, string(e.From)+"->"+string(e.To))
	}
	return out
}

// TestDirectRootsScansEveryF0MemberNotOnlyTheEntryPoint: seed -> g -> f, all
// first-party and all in F0 (constructed directly, not derived); f -> y,
// external. The entry edge f -> y must be found even though f is neither
// "the target" nor a graph root in any sense - it is an ordinary F0 member
// reached two hops in. This is the constructed-graph counterpart of
// internal/collect's TestDirectRootsFrontierExtendsThroughReEnteredF0Member.
// Named precisely: RootsInput carries no Seeds-like field for a mutant to
// walk from instead, so what this test genuinely catches is a GRAPH-DERIVED
// entry-point heuristic - e.g. treating only "seed" (the one package with no
// incoming edge within this input) as the traversal's start, rather than
// scanning every package IN F0 - which would miss g and f's own edges
// exactly as such a heuristic would miss cmd/direct -> f -> y on the real
// fixture.
func TestDirectRootsScansEveryF0MemberNotOnlyTheEntryPoint(t *testing.T) {
	in := RootsInput{
		F0: map[model.PackageID]bool{"seed": true, "g": true, "f": true},
		Edges: map[model.PackageID][]model.PackageID{
			"seed": {"g"},
			"g":    {"f"},
			"f":    {"y"},
		},
		ModuleOf:  map[model.PackageID]model.ModuleID{"seed": moduleFP, "g": moduleFP, "f": moduleFP, "y": moduleExt},
		Ownership: map[model.ModuleID]model.OwnershipClass{moduleFP: model.FirstParty, moduleExt: model.External},
	}
	got := DirectRoots(in)
	if len(got) != 1 || got[0].Module != moduleExt {
		t.Fatalf("DirectRoots = %v, want exactly one root, module %s", got, moduleExt)
	}
	if want := []string{"f->y"}; !slices.Equal(edgeStrings(got[0].EntryEdges), want) {
		t.Fatalf("entry edges = %v, want %v", edgeStrings(got[0].EntryEdges), want)
	}
}

// TestDirectRootsSkipsAModulelessPackage: an F0 member imports "fmt" (no
// entry in ModuleOf at all - the stdlib / command-line-arguments shape).
// A moduleless package owns no class (§2.3) and so is never external; it
// must not be treated as a root.
func TestDirectRootsSkipsAModulelessPackage(t *testing.T) {
	in := RootsInput{
		F0:        map[model.PackageID]bool{"seed": true},
		Edges:     map[model.PackageID][]model.PackageID{"seed": {"fmt"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"seed": moduleFP}, // "fmt" absent
		Ownership: firstPartyOnly(moduleFP),
	}
	got := DirectRoots(in)
	if len(got) != 0 {
		t.Fatalf("DirectRoots = %v, want none: a moduleless package must never become a root", got)
	}
}

// TestDirectRootsSkipsNonExternalPackages: an F0 member imports a `local`
// package and a first-party package outside F0. §2.6 restricts entry edges
// to (f -> p) with p EXTERNAL; neither qualifies, so neither module appears.
// This is what makes an edge between two F0 members impossible to
// mis-classify as an entry edge too - a first-party target is exactly one of
// the two classes this test excludes.
func TestDirectRootsSkipsNonExternalPackages(t *testing.T) {
	in := RootsInput{
		F0: map[model.PackageID]bool{"seed": true},
		Edges: map[model.PackageID][]model.PackageID{
			"seed": {"loc", "other-fp"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"seed": moduleFP, "loc": moduleLoc, "other-fp": moduleFP,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP:  model.FirstParty,
			moduleLoc: model.Local,
		},
	}
	got := DirectRoots(in)
	if len(got) != 0 {
		t.Fatalf("DirectRoots = %v, want none: local and first-party heads are never entry edges", got)
	}
}

// TestDirectRootsGroupsMultipleEntryEdgesUnderOneModule: two different F0
// members each import a different package of the SAME external module. §2.6
// defines E_X as the whole set of such edges, so both must appear under one
// DirectRoot, not as two single-edge roots or with one silently dropped.
func TestDirectRootsGroupsMultipleEntryEdgesUnderOneModule(t *testing.T) {
	in := RootsInput{
		F0: map[model.PackageID]bool{"a": true, "b": true},
		Edges: map[model.PackageID][]model.PackageID{
			"a": {"x1"},
			"b": {"x2"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"a": moduleFP, "b": moduleFP, "x1": moduleExt, "x2": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
		},
	}
	got := DirectRoots(in)
	if len(got) != 1 || got[0].Module != moduleExt {
		t.Fatalf("DirectRoots = %v, want exactly one root, module %s", got, moduleExt)
	}
	want := []string{"a->x1", "b->x2"}
	if !slices.Equal(edgeStrings(got[0].EntryEdges), want) {
		t.Fatalf("entry edges = %v, want %v (both, sorted)", edgeStrings(got[0].EntryEdges), want)
	}
}

// TestDirectRootsTwoModulesAreBothReturnedInModuleOrder: two distinct direct
// roots, inserted here in the opposite of sorted order, must come back sorted
// by Module - canonical output cannot depend on Go's map iteration order.
func TestDirectRootsTwoModulesAreBothReturnedInModuleOrder(t *testing.T) {
	in := RootsInput{
		F0: map[model.PackageID]bool{"seed": true},
		Edges: map[model.PackageID][]model.PackageID{
			"seed": {"z", "a"}, // moduleExt2 sorts after moduleExt; z/a order is irrelevant to the point
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"seed": moduleFP, "z": moduleExt2, "a": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
	}
	got := DirectRoots(in)
	want := []model.ModuleID{moduleExt, moduleExt2}
	gotMods := rootModules(got)
	if len(gotMods) != len(want) || gotMods[0] != want[0] || gotMods[1] != want[1] {
		t.Fatalf("DirectRoots modules = %v, want %v in that order", gotMods, want)
	}
}

// TestDirectRootsEmptyF0IsNoRoots: no F0 members at all (Collect never calls
// this with an empty F0 - the guard beside reach.FirstPartyClosure in
// collect.go makes that impossible in a successful result - but the function
// itself must not assume a non-empty F0).
func TestDirectRootsEmptyF0IsNoRoots(t *testing.T) {
	got := DirectRoots(RootsInput{
		F0:        map[model.PackageID]bool{},
		Edges:     map[model.PackageID][]model.PackageID{"seed": {"x"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"seed": moduleFP, "x": moduleExt},
		Ownership: map[model.ModuleID]model.OwnershipClass{moduleFP: model.FirstParty, moduleExt: model.External},
	})
	if len(got) != 0 {
		t.Fatalf("DirectRoots = %v, want none: no F0 member means no entry edge can exist", got)
	}
}

// TestDirectRootsNoExternalEdgesIsNoRoots: an F0 member exists and has
// outgoing edges, but none reach an external package. A target with zero
// external dependencies has zero direct roots (§11's "no external deps"
// fixture row) - not an error, and not a nil-vs-empty distinction this
// function needs to care about.
func TestDirectRootsNoExternalEdgesIsNoRoots(t *testing.T) {
	got := DirectRoots(RootsInput{
		F0:        map[model.PackageID]bool{"seed": true, "f": true},
		Edges:     map[model.PackageID][]model.PackageID{"seed": {"f"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"seed": moduleFP, "f": moduleFP},
		Ownership: firstPartyOnly(moduleFP),
	})
	if len(got) != 0 {
		t.Fatalf("DirectRoots = %v, want none", got)
	}
}

// TestDirectRootsUnclassifiedModuleNeverBecomesARoot: "p" owns a module - it
// has an entry in ModuleOf - but that module has no entry in Ownership at
// all (neither model.External nor model.Local nor model.FirstParty). The
// admission condition is fail-closed on the CONDITION "== model.External",
// not on a negation of the other two classes, so an unclassified module must
// never become a root - the DirectRoots counterpart of reach.go's own
// TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted. collect.Collect can
// never actually produce this shape (every module it passes to
// reach.RootsInput has been classified), so this is a defence for the
// function's own contract, not a real-graph regression.
func TestDirectRootsUnclassifiedModuleNeverBecomesARoot(t *testing.T) {
	got := DirectRoots(RootsInput{
		F0:        map[model.PackageID]bool{"seed": true},
		Edges:     map[model.PackageID][]model.PackageID{"seed": {"p"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"seed": moduleFP, "p": "example.com/unclassified"},
		Ownership: firstPartyOnly(moduleFP), // "example.com/unclassified" has no entry
	})
	if len(got) != 0 {
		t.Fatalf("DirectRoots = %v, want none: a package whose module carries "+
			"no Ownership entry must never become a root", got)
	}
}

// TestDirectRootsFalseF0ValueIsNeverATail: RootsInput.F0 is a
// map[PackageID]bool used as a set; a key present with value false must
// read the same as an absent key, not as membership. Without this check
// (e.g. `_ = member` in place of `if !member { continue }`), the whole
// suite stays green - nothing else in this file or in internal/collect
// ever builds an F0 map with a false value, so this is a defence for the
// function's own contract, not a real-graph regression, the same
// unreachable-today shape TestDirectRootsUnclassifiedModuleNeverBecomesARoot
// above and FirstPartyClosure's own TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted
// pin for their own admission conditions.
func TestDirectRootsFalseF0ValueIsNeverATail(t *testing.T) {
	got := DirectRoots(RootsInput{
		F0:       map[model.PackageID]bool{"p": false},
		Edges:    map[model.PackageID][]model.PackageID{"p": {"x"}},
		ModuleOf: map[model.PackageID]model.ModuleID{"p": moduleFP, "x": moduleExt},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
		},
	})
	if len(got) != 0 {
		t.Fatalf("DirectRoots = %v, want none: a package with F0[p] == false "+
			"must never become a tail", got)
	}
}

// TestDirectRootsEntryEdgeOrderIsDeterministic: a SINGLE F0 tail, so map
// iteration over F0 (a one-element map) cannot influence pre-sort order at
// all - the heads come from a plain slice, written here in the REVERSE of
// sorted order. The pre-existing multi-tail grouping test detects removal
// of DirectRoots' (From, To) sort only sometimes, because with two F0
// members the pre-sort order is itself map-seeded and can happen to already
// agree with the sorted answer. This test cannot pass by accident: with one
// tail and a hand-reversed slice, an unsorted result is never equal to the
// expected (sorted) one.
func TestDirectRootsEntryEdgeOrderIsDeterministic(t *testing.T) {
	in := RootsInput{
		F0: map[model.PackageID]bool{"seed": true},
		Edges: map[model.PackageID][]model.PackageID{
			"seed": {"z", "y", "x"}, // deliberately the reverse of sorted order
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"seed": moduleFP, "x": moduleExt, "y": moduleExt, "z": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
		},
	}
	got := DirectRoots(in)
	if len(got) != 1 || got[0].Module != moduleExt {
		t.Fatalf("DirectRoots = %v, want exactly one root, module %s", got, moduleExt)
	}
	want := []string{"seed->x", "seed->y", "seed->z"}
	if !slices.Equal(edgeStrings(got[0].EntryEdges), want) {
		t.Fatalf("entry edges = %v, want %v (sorted, not the input's reverse order)",
			edgeStrings(got[0].EntryEdges), want)
	}
}

// TestDirectRootsEntryEdgeOrderIsPrimaryByFrom: TestDirectRootsEntryEdgeOrderIsDeterministic
// above has a single tail, so every From is equal and cannot exercise the
// From comparison at all; a mutant that sorts EntryEdges by To alone passes
// it. This test uses two F0 tails, each with one head, both heads in the
// SAME module: F0 = {a, b}, a -> y, b -> x. Correct (From, To) order sorts
// PRIMARILY by From: [a->y, b->x]; a To-only mutant produces [b->x, a->y],
// since "x" < "y". Two F0 tails make byModule's pre-sort order map-seeded,
// so the call is repeated to rule out an accidental agreement rather than
// trusting one run.
func TestDirectRootsEntryEdgeOrderIsPrimaryByFrom(t *testing.T) {
	in := RootsInput{
		F0: map[model.PackageID]bool{"a": true, "b": true},
		Edges: map[model.PackageID][]model.PackageID{
			"a": {"y"},
			"b": {"x"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"a": moduleFP, "b": moduleFP, "x": moduleExt, "y": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
		},
	}
	for i := 0; i < 200; i++ {
		got := DirectRoots(in)
		if len(got) != 1 || got[0].Module != moduleExt {
			t.Fatalf("iteration %d: DirectRoots = %v, want exactly one root, module %s",
				i, got, moduleExt)
		}
		want := []string{"a->y", "b->x"}
		if !slices.Equal(edgeStrings(got[0].EntryEdges), want) {
			t.Fatalf("iteration %d: entry edges = %v, want %v",
				i, edgeStrings(got[0].EntryEdges), want)
		}
	}
}

// TestDirectRootsRootOrderIsAlwaysSorted: root order is decided by iterating
// a map keyed by Module (byModule, inside DirectRoots), so it is ALWAYS
// map-seeded and cannot be made deterministic by construction the way the
// entry-edge test above is. A two-module version of this test was measured
// (review) to detect sort removal only some of the time, since a 2-element
// map's iteration order agrees with sorted order by chance often enough to
// matter. Five modules and ~200 independently rebuilt calls (byModule is
// fresh every call) are used instead of a bigger asymptotic claim about the
// odds - Go's small-map iteration is not a uniform random permutation, and a
// precise probability here would be a claim about the runtime's internals
// this test does not need and should not depend on. The assertion is
// sortedness itself, not a fixed slice, so it needs no case-by-case expected
// value, and 200 independent chances to disagree is enough margin in
// practice without pinning exactly how much.
func TestDirectRootsRootOrderIsAlwaysSorted(t *testing.T) {
	mods := []model.ModuleID{
		"example.com/ext-a", "example.com/ext-b", "example.com/ext-c",
		"example.com/ext-d", "example.com/ext-e",
	}
	moduleOf := map[model.PackageID]model.ModuleID{"seed": moduleFP}
	ownership := map[model.ModuleID]model.OwnershipClass{moduleFP: model.FirstParty}
	heads := make([]model.PackageID, 0, len(mods))
	for _, m := range mods {
		p := model.PackageID(m) // one leaf package per module is enough here
		heads = append(heads, p)
		moduleOf[p] = m
		ownership[m] = model.External
	}
	in := RootsInput{
		F0:        map[model.PackageID]bool{"seed": true},
		Edges:     map[model.PackageID][]model.PackageID{"seed": heads},
		ModuleOf:  moduleOf,
		Ownership: ownership,
	}
	for i := 0; i < 200; i++ {
		got := DirectRoots(in)
		gotMods := rootModules(got)
		if len(gotMods) != len(mods) {
			t.Fatalf("iteration %d: DirectRoots = %v, want %d roots", i, got, len(mods))
		}
		if !slices.IsSorted(gotMods) {
			t.Fatalf("iteration %d: DirectRoots modules = %v, not sorted", i, gotMods)
		}
	}
}
