package reach

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lucaf/depmag/internal/model"
)

// Constructed graphs for §13.1 step 6 (§3.4, §4.8, ADR-0004 rules 1-4).
//
// They build F0, the graph and the entry edges directly rather than deriving
// them, for the reason the DirectRoots tests in reach_test.go give: the
// property under test is what OwnerSets does GIVEN those inputs. Real `go
// list` graphs pin the same function in internal/collect/ownersets_test.go,
// including the two fixtures ADR-0004 names.
//
// The module constants come from reach_test.go: moduleFP, moduleExt,
// moduleExt2, moduleLoc.

const moduleExt3 = model.ModuleID("example.com/ext3")

// rootOf finds one root's attribution by module, failing rather than
// returning a zero value: a missing root that reads as an empty owner set
// would turn "the root was dropped" into "the root owns nothing", which is a
// different defect with the same test output.
func rootOf(t *testing.T, got model.Attribution, mid model.ModuleID) model.RootAttribution {
	t.Helper()
	for _, r := range got.Roots {
		if r.Module == mid {
			return r
		}
	}
	t.Fatalf("no attribution for root %s; got roots %v", mid, rootAttributionModules(got))
	return model.RootAttribution{}
}

func rootAttributionModules(got model.Attribution) []model.ModuleID {
	out := make([]model.ModuleID, 0, len(got.Roots))
	for _, r := range got.Roots {
		out = append(out, r.Module)
	}
	return out
}

func assertPackages(t *testing.T, what string, got, want []model.PackageID) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func entry(from, to model.PackageID) model.Edge { return model.Edge{From: from, To: to} }

// ownerSetsWithTimeout runs OwnerSets on a separate goroutine, for the reason
// withTimeout gives for FirstPartyClosure: a real `go list` graph is acyclic,
// so no fixture can exercise termination on a cycle, and a traversal
// regression that stops checking its visited set should fail loudly and
// bounded rather than stall the suite until the test binary's deadline.
func ownerSetsWithTimeout(t *testing.T, in OwnerSetsInput) model.Attribution {
	t.Helper()
	done := make(chan model.Attribution, 1)
	go func() { done <- OwnerSets(in) }()
	select {
	case got := <-done:
		return got
	case <-time.After(2 * time.Second):
		t.Fatal("OwnerSets did not return within 2s; suspect an infinite loop on a cycle")
		return model.Attribution{}
	}
}

// --- Rule 1: R_X's walk does not expand a package in F0 ---------------------

// TestOwnerSetsWalkStopsAtAnF0Member is ADR-0004 rule 1 on the abstract shape
// of testdata/reentry's ./cmd/direct:
//
//	app -> a (external, A)    app -> f (first-party)    F0 = {app, f}
//	a   -> f                  f   -> b (external, B)    b -> c (external, B)
//
// Entry edges: app -> a (into A) and f -> b (into B). A's walk reaches f,
// which is in F0, and must stop there: R_A = {a}, not {a, b, c}.
//
// Under plain reachability - ADR-0004's Alternative A, the literal reading of
// §3.4's pre-ADR text - R_A would be {a, b, c}, giving b and c two owners
// each while b and c are lost with B alone, which is the state where §3.4's
// target-level identity fails with attribution reported complete.
func TestOwnerSetsWalkStopsAtAnF0Member(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "f": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a", "f"},
			"a":   {"f"},
			"f":   {"b"},
			"b":   {"c"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP,
			"a": moduleExt, "b": moduleExt2, "c": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
			{Module: moduleExt2, EntryEdges: []model.Edge{entry("f", "b")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "R_A", rootOf(t, got, moduleExt).ReachablePackages, []model.PackageID{"a"})
	assertPackages(t, "R_B", rootOf(t, got, moduleExt2).ReachablePackages, []model.PackageID{"b", "c"})
	if owners := got.Owners["b"]; !slices.Equal(owners, []model.ModuleID{moduleExt2}) {
		t.Errorf("owners(b) = %v, want only %s: A's walk must not reach b through f", owners, moduleExt2)
	}
	if owners := got.Owners["c"]; !slices.Equal(owners, []model.ModuleID{moduleExt2}) {
		t.Errorf("owners(c) = %v, want only %s", owners, moduleExt2)
	}
}

// TestOwnerSetsWalkExpandsFirstPartyOutsideF0 is the other half of rule 1,
// and is what separates it from ADR-0004's Alternative C ("stop at any
// first-party package"). Same chain as above with the app -> f edge removed,
// so f is first-party and NOT in F0:
//
//	app -> a (external, A)   a -> f (first-party, outside F0)   f -> b -> c
//
// The walk must pass through f and keep going: R_A = {a, b, c}. Alternative C
// would give {a} and report b and c as ownerless on a graph with no `local`
// module in it at all.
func TestOwnerSetsWalkExpandsFirstPartyOutsideF0(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
			"a":   {"f"},
			"f":   {"b"},
			"b":   {"c"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP,
			"a": moduleExt, "b": moduleExt2, "c": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "R_A", rootOf(t, got, moduleExt).ReachablePackages,
		[]model.PackageID{"a", "b", "c"})
	if !got.Complete {
		t.Errorf("Complete = false, want true: every external package here is reached from A")
	}
	// f is first-party and is walked THROUGH, never recorded: R_X is a set of
	// external packages (§3.4).
	if slices.Contains(rootOf(t, got, moduleExt).ReachablePackages, model.PackageID("f")) {
		t.Error("R_A contains the first-party package f; R_X records external packages only")
	}
}

// TestOwnerSetsWalkExpandsALocalPackage: the same shape with f `local`
// instead of first-party. Rule 1 is about F0 membership, not about
// first-party-ness, so a `local` package outside F0 is expanded exactly as
// the first-party one above is - which is what makes §4.8's "too broad" case
// (a `local` module downstream of a root) attributable rather than ownerless.
func TestOwnerSetsWalkExpandsALocalPackage(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
			"a":   {"l"},
			"l":   {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "l": moduleLoc, "a": moduleExt, "e": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local,
			moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "R_A", rootOf(t, got, moduleExt).ReachablePackages, []model.PackageID{"a", "e"})
	if !got.Complete {
		t.Error("Complete = false, want true: e is reached from A's entry edge")
	}
	// §4.8's "too broad" rejection: "The presence of L downstream of a root
	// changes nothing." What this test pins is the half that is observable
	// here - the walk goes THROUGH l, so e is owned and nothing is ownerless.
	// The boundary list is empty as a consequence of that, not independently
	// of it: with nothing ownerless, unresolvedBoundaries returns before it
	// looks at any tail, so this assertion does not pin the F0-tail rule. See
	// TestOwnerSetsBoundaryTailMustBeAnF0Member, which does.
	if len(got.UnresolvedLocalBoundaries) != 0 {
		t.Errorf("UnresolvedLocalBoundaries = %v, want none: a local module downstream of a root is not a boundary",
			got.UnresolvedLocalBoundaries)
	}
}

// --- Rule 2: S_X^root is the owner sets, not a second reachability ---------

// TestOwnerSetsRetainedViaLocalUnderTheMixedReading is ADR-0004's
// Alternative B, constructed - the graph on which rule 1 without rule 2
// produces the false label §4.8 exists to prevent:
//
//	app -> f (first-party)   app -> a (external A)   app -> b (external B)
//	a -> p (external P)      b -> f                  f -> l (local)   l -> p
//	F0 = {app, f}
//
// Entry edges: app -> a, app -> b. f -> l is not one (l is not external).
//
// R_A = {a, p}; R_B = {b}, because B's walk halts at f ∈ F0. Cutting E_A
// leaves p reachable through app -> f -> l -> p, so S_A = {p}. That p is
// retained only through an unresolved `local` boundary:
//
//	rule 2 (S_A^root = S_A ∩ R_B):            S_A^root = ∅,   S_A^local = {p}
//	plain Reachable(E_B) = {b, f, l, p}:      S_A^root = {p}, S_A^local = ∅
//
// The second answer labels p *retained through another root* when no root
// controls the surviving path. This test is the constructed counterpart of
// internal/collect's mixedreading fixture, which is the same graph under
// `go list`.
func TestOwnerSetsRetainedViaLocalUnderTheMixedReading(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "f": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a", "b", "f"},
			"a":   {"p"},
			"b":   {"f"},
			"f":   {"l"},
			"l":   {"p"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP, "l": moduleLoc,
			"a": moduleExt, "b": moduleExt2, "p": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local,
			moduleExt: model.External, moduleExt2: model.External, moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
			{Module: moduleExt2, EntryEdges: []model.Edge{entry("app", "b")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	a := rootOf(t, got, moduleExt)
	assertPackages(t, "R_A", a.ReachablePackages, []model.PackageID{"a", "p"})
	assertPackages(t, "R_B", rootOf(t, got, moduleExt2).ReachablePackages, []model.PackageID{"b"})
	assertPackages(t, "S_A^root", a.RetainedByRoot, nil)
	assertPackages(t, "S_A^local", a.RetainedViaLocal, []model.PackageID{"p"})

	// The guard §4.8 gates §3.4's identity on has two clauses, and this graph
	// is why: attribution is complete here and the identity still fails.
	if !got.Complete {
		t.Error("Complete = false, want true: a, b and p all have an owner")
	}
	if len(got.UnresolvedLocalBoundaries) != 0 {
		t.Errorf("UnresolvedLocalBoundaries = %v, want none: no package here is ownerless",
			got.UnresolvedLocalBoundaries)
	}
}

// TestOwnerSetsRetainedByAnotherRoot is the mirror of the test above, and the
// case its assertions would be vacuous without: the same shape with the
// surviving path running through a second ROOT rather than through a `local`
// module.
//
//	app -> a (external A)   app -> b (external B)   a -> p   b -> p
//
// Cutting E_A leaves p reachable through b, and p ∈ R_B, so p is genuinely
// retained through another root: S_A^root = {p}, S_A^local = ∅. An
// implementation that put everything surviving into S_X^local - passing the
// test above for the wrong reason - fails here.
func TestOwnerSetsRetainedByAnotherRoot(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a", "b"},
			"a":   {"p"},
			"b":   {"p"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "b": moduleExt2, "p": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
			moduleExt2: model.External, moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
			{Module: moduleExt2, EntryEdges: []model.Edge{entry("app", "b")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	a := rootOf(t, got, moduleExt)
	assertPackages(t, "S_A^root", a.RetainedByRoot, []model.PackageID{"p"})
	assertPackages(t, "S_A^local", a.RetainedViaLocal, nil)
	if owners := got.Owners["p"]; !slices.Equal(owners, []model.ModuleID{moduleExt, moduleExt2}) {
		t.Errorf("owners(p) = %v, want both roots in module order", owners)
	}
}

// TestOwnerSetsRemovalCutsEveryEntryEdgeOfTheRoot: one root with TWO entry
// edges, both of which reach p.
//
//	app -> a1   app -> a2   (both in module A)    a1 -> p   a2 -> p
//
// §3.2 removes E_X, the whole set of X's entry edges, so `after` here is
// {app} and nothing of A's survives: both retained sets are empty. An
// implementation that cut one entry edge per root - the first, or one per
// (module, tail) pair - would leave a2 and p reachable through the surviving
// edge and report both retained, with no other root to attribute them to, as
// S_A^local = {a2, p} (measured against that mutant, not inferred): a false
// retained-via-local report on a graph with no `local` module in it.
//
// The complementary mutant, cutting EVERY root's entry edges rather than this
// root's, is caught by TestOwnerSetsRetainedByAnotherRoot above, where p
// survives A's removal only because B's own entry edge is left in place.
func TestOwnerSetsRemovalCutsEveryEntryEdgeOfTheRoot(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a1", "a2"},
			"a1":  {"p"},
			"a2":  {"p"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a1": moduleExt, "a2": moduleExt, "p": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a1"), entry("app", "a2")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	a := rootOf(t, got, moduleExt)
	assertPackages(t, "R_A", a.ReachablePackages, []model.PackageID{"a1", "a2", "p"})
	assertPackages(t, "S_A^root", a.RetainedByRoot, nil)
	assertPackages(t, "S_A^local", a.RetainedViaLocal, nil)
}

// --- §4.8 completeness and boundaries --------------------------------------

// TestOwnerSetsOwnerlessThroughALocalBoundary is §4.8's opening graph:
//
//	F0 -> l (local, ownership unknown)    l -> e (external)
//
// No edge into e leaves F0, so e has no direct root and no owner. The module
// owning l is the unresolved boundary, and it is named because an ownerless
// package lies beyond it.
func TestOwnerSetsOwnerlessThroughALocalBoundary(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"l"},
			"l":   {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "l": moduleLoc, "e": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local, moduleExt: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	if got.Complete {
		t.Error("Complete = true, want false: e is reachable external surface with no owner")
	}
	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e"})
	if !slices.Equal(got.UnresolvedLocalBoundaries, []model.ModuleID{moduleLoc}) {
		t.Errorf("UnresolvedLocalBoundaries = %v, want [%s]", got.UnresolvedLocalBoundaries, moduleLoc)
	}
	if len(got.Roots) != 0 {
		t.Errorf("Roots = %v, want none", rootAttributionModules(got))
	}
	if len(got.Owners) != 0 {
		t.Errorf("Owners = %v, want empty: an ownerless package is ABSENT from the map, not present with an empty list", got.Owners)
	}
}

// TestOwnerSetsOnlyBoundariesOnOwnerlessPathsAreListed: two `local` modules
// on F0's frontier, only one of which leads to an ownerless package.
//
//	app -> l1   l1 -> e   (e external, reached no other way: ownerless)
//	app -> l2   l2 -> q   (q external, ALSO reached from the root A)
//	app -> a    a  -> q
//
// §4.8 lists as unresolved the `local` modules that are the origin of a path to
// an ownerless package. l2's surface is entirely root-owned, so l2 is not listed
// even though it is a `local` module sitting exactly on the frontier. An
// implementation that listed every `local` head of an F0 edge - the condition
// §4.8's "The condition is computed from owner sets" subsection rejects as
// too broad - would name both.
func TestOwnerSetsOnlyBoundariesOnOwnerlessPathsAreListed(t *testing.T) {
	const moduleLoc2 = model.ModuleID("example.com/local2")
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a", "l1", "l2"},
			"l1":  {"e"},
			"l2":  {"q"},
			"a":   {"q"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "l1": moduleLoc, "l2": moduleLoc2,
			"a": moduleExt, "e": moduleExt2, "q": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local, moduleLoc2: model.Local,
			moduleExt: model.External, moduleExt2: model.External, moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e"})
	if !slices.Equal(got.UnresolvedLocalBoundaries, []model.ModuleID{moduleLoc}) {
		t.Errorf("UnresolvedLocalBoundaries = %v, want only %s: l2 leads to no ownerless package",
			got.UnresolvedLocalBoundaries, moduleLoc)
	}
	// q is §4.8's "too narrow" case: reachable both through a root and
	// through a local boundary. It has an owner, and it is retained via the
	// local path when its owner is cut.
	if owners := got.Owners["q"]; !slices.Equal(owners, []model.ModuleID{moduleExt}) {
		t.Errorf("owners(q) = %v, want [%s]", owners, moduleExt)
	}
	assertPackages(t, "S_A^local", rootOf(t, got, moduleExt).RetainedViaLocal, []model.PackageID{"q"})
}

// TestOwnerSetsBoundaryTailMustBeAnF0Member: two `local` modules in a chain,
// only the first of which is on F0's frontier.
//
//	F0 = {app}   (l1 carries an EXPLICIT false entry, not merely absence)
//	app -> l1 (local L1)    l1 -> e (external, ownerless)
//	                        l1 -> l2 (local L2)    l2 -> e
//
// Nothing is external at the head of an edge leaving F0, so there are no
// roots and e is ownerless. The boundary is L1 and only L1: every path to e
// leaves F0 at app -> l1, and L2 sits BEHIND that crossing, so resolving L2
// alone would attribute nothing (§4.8's boundary is the last crossing out of
// F0, ADR-0004 Lemma 3).
//
// Both reviews measured that the F0-tail requirement was pinned by no test:
// scanning every package in the graph as a boundary tail, and separately
// dropping unresolvedBoundaries' `if !member` guard, each passed the entire
// suite. The three tests whose comments claimed the property all reach the
// `len(ownerless) == 0` early return first, so they hold for a different
// reason than they state - this project's recurring defect, and D4's exact
// shape. This graph has an ownerless package, so the early return does not
// fire and both mutants report L2 as well.
//
// The explicit `false` value carries the second mutant: read as mere key
// presence, l1 becomes an F0 member, l1 -> l2 becomes an edge leaving F0, and
// L2 is listed.
func TestOwnerSetsBoundaryTailMustBeAnF0Member(t *testing.T) {
	const moduleLoc2 = model.ModuleID("example.com/local2")
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "l1": false},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"l1"},
			"l1":  {"e", "l2"},
			"l2":  {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "l1": moduleLoc, "l2": moduleLoc2, "e": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local,
			moduleLoc2: model.Local, moduleExt: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e"})
	if !slices.Equal(got.UnresolvedLocalBoundaries, []model.ModuleID{moduleLoc}) {
		t.Errorf("UnresolvedLocalBoundaries = %v, want only %s: L2's only tail is l1, which is not in F0",
			got.UnresolvedLocalBoundaries, moduleLoc)
	}
}

// TestOwnerSetsBoundaryWalkStopsAtF0: the walk that decides whether an
// ownerless package lies beyond a boundary is frontier-stopping, like R_X's,
// and not plain reachability.
//
//	F0 = {app, f}
//	app -> f (first-party)   app -> l1 (local L1)   l1 -> f
//	f -> l2 (local L2)       l2 -> e (external, ownerless)
//
// No edge leaving F0 has an external head, so there are no roots and e is
// ownerless. Two edges leave F0 into `local` code - app -> l1 and f -> l2 -
// so both modules are candidates, and which of them is REPORTED is decided
// entirely by the walk:
//
//	frontier-stopping from l1:  l1 -> f, and f ∈ F0, so it halts. Reaches no
//	                            ownerless package. L1 is not listed.
//	plain from l1:              l1 -> f -> l2 -> e. L1 is listed too.
//
// Listing L1 would be wrong in the user's terms as well as the spec's:
// resolving L1's ownership attributes nothing, because every path to e leaves
// F0 for the last time at f -> l2 whichever way it got to f. Review measured
// that swapping this one call for plain reachability passed the entire suite
// before this test existed.
func TestOwnerSetsBoundaryWalkStopsAtF0(t *testing.T) {
	const moduleLoc2 = model.ModuleID("example.com/local2")
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "f": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"f", "l1"},
			"l1":  {"f"},
			"f":   {"l2"},
			"l2":  {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP, "l1": moduleLoc,
			"l2": moduleLoc2, "e": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local,
			moduleLoc2: model.Local, moduleExt: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e"})
	if !slices.Equal(got.UnresolvedLocalBoundaries, []model.ModuleID{moduleLoc2}) {
		t.Errorf("UnresolvedLocalBoundaries = %v, want only %s: L1's walk halts at f ∈ F0",
			got.UnresolvedLocalBoundaries, moduleLoc2)
	}
}

// TestOwnerSetsBoundaryWalksEveryHeadOfAModule: two `local` modules, each
// with TWO packages on F0's frontier, mirrored so that the head which reaches
// an ownerless package is the FIRST for one module and the LAST for the
// other.
//
//	F0 = {app}    app -> l1, l2, m1, m2   (l1,l2 ∈ L;  m1,m2 ∈ M)
//	l1 -> e1 (external, ownerless)   l2 -> (nothing)
//	m1 -> (nothing)                  m2 -> e2 (external, ownerless)
//
// §4.8 names the MODULE as the boundary, so every crossing into it has to be
// walked, and both L and M are unresolved boundaries here.
//
// The mirroring is the point. An accumulation that keeps ONE head per module
// is wrong in either shape it can take, and each shape is wrong on a
// different half of this graph: written as an assignment it keeps the LAST
// head and loses L; written with a first-wins guard it keeps the first and
// loses M. Either way an unresolved local boundary is silently dropped, which
// is §4.1's defect direction.
//
// An earlier version of this test had only the first-wins half and a comment
// naming the assignment shape - which it did not catch, because on that graph
// the assignment happened to keep the head that mattered. Round-3 review
// measured that; the test now fails on both shapes, every run. The heads
// share one F0 tail, so they are ordered by Edges[app], a slice, rather than
// by F0's map iteration.
func TestOwnerSetsBoundaryWalksEveryHeadOfAModule(t *testing.T) {
	const moduleLoc2 = model.ModuleID("example.com/local2")
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"l1", "l2", "m1", "m2"},
			"l1":  {"e1"},
			"m2":  {"e2"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP,
			"l1":  moduleLoc, "l2": moduleLoc,
			"m1": moduleLoc2, "m2": moduleLoc2,
			"e1": moduleExt, "e2": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP:  model.FirstParty,
			moduleLoc: model.Local, moduleLoc2: model.Local,
			moduleExt: model.External, moduleExt2: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e1", "e2"})
	if want := []model.ModuleID{moduleLoc, moduleLoc2}; !slices.Equal(got.UnresolvedLocalBoundaries, want) {
		t.Errorf("UnresolvedLocalBoundaries = %v, want %v: every frontier head of a module must be walked",
			got.UnresolvedLocalBoundaries, want)
	}
}

// TestOwnerSetsBoundaryOrderIsSorted: three `local` modules on the frontier,
// each with an ownerless package behind it, declared in reverse order.
//
// Nothing in §4.8 orders this list; the sort is this package's own contract,
// and canonical output (§8) cannot depend on Go's map iteration order -
// unresolvedBoundaries accumulates into a map keyed by module, so without the
// sort the order is an accident. Review measured, at 7efdbe3 - the tree
// before this test existed - and by instrumenting the function to panic on a
// second boundary, that no test then produced two at once, so the "sorted"
// contract on model.Attribution.UnresolvedLocalBoundaries rested on nothing.
// An earlier version of this sentence anchored that measurement to f37bb75,
// where it is false: this test landed in that commit and produces three.
// TestOwnerSetsBoundaryWalksEveryHeadOfAModule now produces two as well.
//
// A reversed comparator fails this every run, and so does a DELETED sort:
// review measured 1000 runs of 1000. The reason it is not probabilistic here
// is specific to this input and not a general property - the three modules
// enter the accumulating map in Edges[app] order (lc, lb, la), Go's
// small-map iteration yields only rotations of that insertion order, and
// none of the three rotations is sorted. An earlier version of this comment
// said a deleted sort would be caught "most of the time but not all", which
// is the clause the measurement contradicts.
func TestOwnerSetsBoundaryOrderIsSorted(t *testing.T) {
	const (
		locA = model.ModuleID("example.com/a-local")
		locB = model.ModuleID("example.com/b-local")
		locC = model.ModuleID("example.com/c-local")
	)
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"lc", "lb", "la"},
			"la":  {"ea"},
			"lb":  {"eb"},
			"lc":  {"ec"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "la": locA, "lb": locB, "lc": locC,
			"ea": moduleExt, "eb": moduleExt2, "ec": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty,
			locA:     model.Local, locB: model.Local, locC: model.Local,
			moduleExt: model.External, moduleExt2: model.External, moduleExt3: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	if want := []model.ModuleID{locA, locB, locC}; !slices.Equal(got.UnresolvedLocalBoundaries, want) {
		t.Errorf("UnresolvedLocalBoundaries = %v, want %v", got.UnresolvedLocalBoundaries, want)
	}
	assertPackages(t, "ownerless", got.OwnerlessPackages,
		[]model.PackageID{"ea", "eb", "ec"})
}

// TestOwnerSetsAfterIsSeededFromTargetRoots: the post-removal reachability
// S_X is defined on is seeded from T, exactly as `before` is (§3.2, ADR-0004
// rule 4).
//
//	F0 = {app}   T = {app, moduless}   (moduless owns no module: ADR-0003 r8)
//	app -> a (external A)   a -> e (external)   moduless -> e
//
// Cutting E_A leaves e reachable from the second target root, so S_A = {e}
// and, with no other root, S_A^local = {e}. Seeded from F0 instead, `after`
// would be {app} and both retained sets would come back empty - X reported as
// taking its whole surface with it when the target still reaches part of it.
//
// The `before` half of the same rule is pinned by
// TestOwnerSetsSeedsAreTargetRootsNotF0Members; review measured that the
// `after` half was not, so seeding it from F0 passed the whole suite. Both pin
// the definition §3.2 states, and Collect reaches both where an overlay makes a
// matched standard-library package import an external one (ADR-0016, case 3;
// cmd/depmag's origins_test.go, F4 and F5).
func TestOwnerSetsAfterIsSeededFromTargetRoots(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app":      {"a"},
			"a":        {"e"},
			"moduless": {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "e": moduleExt2, // "moduless" absent
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app", "moduless"},
	}
	got := ownerSetsWithTimeout(t, in)

	a := rootOf(t, got, moduleExt)
	assertPackages(t, "R_A", a.ReachablePackages, []model.PackageID{"a", "e"})
	assertPackages(t, "S_A^root", a.RetainedByRoot, nil)
	assertPackages(t, "S_A^local", a.RetainedViaLocal, []model.PackageID{"e"})
}

// TestOwnerSetsCompletenessIsQuantifiedOverReachablePackages: an external
// package present in the graph's adjacency but not reachable from the target
// roots is not this target's surface, and must not be reported ownerless.
// §4.8 quantifies over "reachable external p", and §3.2 fixes what reachable
// means: Reachable(T, G).
func TestOwnerSetsCompletenessIsQuantifiedOverReachablePackages(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app":       {"a"},
			"unrelated": {"orphan"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "unrelated": moduleFP, "orphan": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	if !got.Complete {
		t.Errorf("Complete = false with ownerless %v, want true: orphan is not reachable from the target roots",
			got.OwnerlessPackages)
	}
}

// TestOwnerSetsSeedsAreTargetRootsNotF0Members: a moduleless matched package
// (the `fmt` shape - ADR-0003 rule 8) is a target root and is never in F0.
// Seeding the reachability from F0 rather than from T would drop whatever it
// reaches; here the moduleless seed reaches an external package that no root
// owns, and that package must be reported ownerless rather than silently
// dropped from the analysis.
func TestOwnerSetsSeedsAreTargetRootsNotF0Members(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app":      {"a"},
			"moduless": {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "e": moduleExt2, // "moduless" absent
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app", "moduless"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e"})
	if got.Complete {
		t.Error("Complete = true, want false")
	}
	// "The boundary list is empty" does NOT imply "attribution is complete":
	// there is no crossing out of F0 on the path to e, so there is no `local`
	// module to name, and the list is empty while Complete is false. The path's
	// origin is the matched package it starts at (§4.8).
	if len(got.UnresolvedLocalBoundaries) != 0 {
		t.Errorf("UnresolvedLocalBoundaries = %v, want none", got.UnresolvedLocalBoundaries)
	}
}

// TestOwnerSetsUnclassifiedModuleIsNeverExternalSurface: a package whose
// module is in ModuleOf but absent from Ownership has no class this contract
// recognises. The admission test is fail-closed on the CONDITION - exactly
// model.External - so such a package is walked through without being recorded
// as surface, and is never reported ownerless. §4.1's safe direction is about
// not UNDER-reporting third-party surface; inventing surface for a module
// with no decided class would be reporting a measurement the classification
// never made.
func TestOwnerSetsUnclassifiedModuleIsNeverExternalSurface(t *testing.T) {
	const unclassified = model.ModuleID("example.com/unclassified")
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"u"},
			"u":   {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "u": unclassified, "e": moduleExt,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
			// unclassified deliberately absent
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	if slices.Contains(got.OwnerlessPackages, model.PackageID("u")) {
		t.Error("u is reported as ownerless external surface; a module with no decided class is not external")
	}
	// e beyond it IS external, is reachable, and has no root: ownerless. The
	// unclassified module is not a `local` boundary either - `local` is also
	// tested exactly - so nothing is named as the boundary here.
	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e"})
	if len(got.UnresolvedLocalBoundaries) != 0 {
		t.Errorf("UnresolvedLocalBoundaries = %v, want none: an unclassified module is not `local`",
			got.UnresolvedLocalBoundaries)
	}
	// The path to e leaves F0 by none of §4.8's three routes, and the origin
	// says so rather than borrow a kind: the run then stops on it.
	if err := got.AssertOrigins(); err == nil || !strings.Contains(err.Error(), "internal invariant violated") {
		t.Errorf("AssertOrigins = %v, want an internal error on an origin of no known kind: %v", err, got.OwnerlessOrigins)
	}
}

// TestOwnerSetsFalseF0ValueIsNeverAStopOrABoundaryTail: F0 is a
// map[PackageID]bool used as a set, and a caller that writes f0[p] = false to
// mean "not in F0" - rather than deleting the key - must not have p treated
// as a member. Unreachable through Collect today (FirstPartyClosure never
// stores false), and the counterpart of DirectRoots' own such test.
func TestOwnerSetsFalseF0ValueIsNeverAStopOrABoundaryTail(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "f": false},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
			"a":   {"f"},
			"f":   {"e", "l"},
			"l":   {"q"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP, "l": moduleLoc,
			"a": moduleExt, "e": moduleExt2, "q": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local,
			moduleExt: model.External, moduleExt2: model.External, moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	// f is not a member, so the walk goes through it: e and q are A's.
	assertPackages(t, "R_A", rootOf(t, got, moduleExt).ReachablePackages,
		[]model.PackageID{"a", "e", "q"})
	// The boundary list is empty, but this assertion pins nothing about the
	// false value: nothing here is ownerless, so unresolvedBoundaries returns
	// before it looks at any tail. Stated rather than left to be assumed -
	// review measured that deleting the `if !member` guard passes this test.
	// TestOwnerSetsBoundaryTailMustBeAnF0Member is where the false value is
	// pinned against a non-vacuous assertion.
	if len(got.UnresolvedLocalBoundaries) != 0 {
		t.Errorf("UnresolvedLocalBoundaries = %v, want none", got.UnresolvedLocalBoundaries)
	}
}

// TestOwnerSetsTerminatesOnACycle: external a -> b -> a beyond one entry
// edge, plus a cycle back through an F0 member. A real `go list` graph is
// acyclic, so no fixture can reach this.
func TestOwnerSetsTerminatesOnACycle(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
			"a":   {"b"},
			"b":   {"a", "app"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "b": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)
	assertPackages(t, "R_A", rootOf(t, got, moduleExt).ReachablePackages, []model.PackageID{"a", "b"})
}

// TestOwnerSetsNoRootsAndNoExternalSurfaceIsCompleteVacuously: a graph whose
// only boundary is `local` and which contains no external package at all.
// There is no unattributed external surface, so attribution is complete, and
// the `local` module is not listed - it lies on no ownerless path because
// there is no ownerless package. This is testdata/localthrough's shape.
func TestOwnerSetsNoRootsAndNoExternalSurfaceIsCompleteVacuously(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"l"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{"app": moduleFP, "l": moduleLoc},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local,
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	if !got.Complete {
		t.Errorf("Complete = false with ownerless %v, want true", got.OwnerlessPackages)
	}
	if len(got.UnresolvedLocalBoundaries) != 0 {
		t.Errorf("UnresolvedLocalBoundaries = %v, want none", got.UnresolvedLocalBoundaries)
	}
	if len(got.Roots) != 0 {
		t.Errorf("Roots = %v, want none", rootAttributionModules(got))
	}
}

// TestOwnerSetsOutputIsSorted: roots in module order, every package list in
// package order, owners in module order. Nothing in §3.4 or §4.8 orders these
// sets; canonical output (§8) cannot depend on Go's map iteration order, so
// the sort is this package's own contract. Input order is deliberately
// reversed here so a pass cannot come from the caller having sorted already.
func TestOwnerSetsOutputIsSorted(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"b", "a"},
			"a":   {"q", "p"},
			"b":   {"p", "q"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "b": moduleExt2,
			"p": moduleExt3, "q": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
			moduleExt2: model.External, moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt2, EntryEdges: []model.Edge{entry("app", "b")}},
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got := ownerSetsWithTimeout(t, in)

	if want := []model.ModuleID{moduleExt, moduleExt2}; !slices.Equal(rootAttributionModules(got), want) {
		t.Errorf("root order = %v, want %v", rootAttributionModules(got), want)
	}
	assertPackages(t, "R_A", rootOf(t, got, moduleExt).ReachablePackages, []model.PackageID{"a", "p", "q"})
	assertPackages(t, "S_A^root", rootOf(t, got, moduleExt).RetainedByRoot, []model.PackageID{"p", "q"})
	if owners := got.Owners["p"]; !slices.Equal(owners, []model.ModuleID{moduleExt, moduleExt2}) {
		t.Errorf("owners(p) = %v, want module order", owners)
	}
}

// TestOriginsNameTheRouteOutOfF0 is §4.8's three kinds of origin on one graph,
// decided by the exit and by whether it belongs to a module, never by what the
// path passes through afterwards:
//
//	app -> t -> l -> e1      t is a standard-library package, l is `local`
//	app -> l
//	t is matched too, and so is m, which belongs to no module: m -> back -> e2
//	app -> back              back is first-party and in F0
//
// e1 is reached from t both ways, as a start and from app, and through l. m's
// one path re-enters F0 at back, and back imports e2 of a root, so m is no
// origin of anything.
func TestOriginsNameTheRouteOutOfF0(t *testing.T) {
	const root = model.ModuleID("corp.example/r")
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "back": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"t", "l", "back"}, "t": {"l"}, "l": {"e1"}, "m": {"back"}, "back": {"e2"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "back": moduleFP, "l": moduleLoc, "e1": moduleExt, "e2": root,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleLoc: model.Local, moduleExt: model.External, root: model.External,
		},
		Roots: []model.DirectRoot{{Module: root, EntryEdges: []model.Edge{entry("back", "e2")}}},
		Seeds: []model.PackageID{"app", "m", "t"},
	}
	got := ownerSetsWithTimeout(t, in)

	assertPackages(t, "ownerless", got.OwnerlessPackages, []model.PackageID{"e1"})
	want := []model.Origin{
		{Kind: model.OriginLocal, Path: string(moduleLoc)},
		{Kind: model.OriginMatched, Path: "t"},
		{Kind: model.OriginStandard, Path: "t"},
	}
	if !slices.Equal(got.OwnerlessOrigins, want) {
		t.Errorf("OwnerlessOrigins = %v, want %v", got.OwnerlessOrigins, want)
	}
	if r := rootOf(t, got, root); len(r.RetainedOrigins) != 0 || len(r.RetainedViaLocal) != 0 {
		t.Errorf("r retains %v from %v, want nothing: m's path re-enters F0", r.RetainedViaLocal, r.RetainedOrigins)
	}
	if err := got.AssertOrigins(); err != nil {
		t.Error(err)
	}
}
