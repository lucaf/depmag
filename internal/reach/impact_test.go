package reach

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// Constructed graphs for §13.1 step 8 (§3.2, §3.3, §3.4, §4.8, §8.1, ADR-0004
// rule 3), plus the two assertions model.ImpactResult carries.
//
// They build F0, the graph and the entry edges directly, for the reason
// owners_test.go gives: the property under test is what Impact does GIVEN
// those inputs. Real `go list` graphs pin the same function in
// internal/collect/impact_test.go, including §11.1's normative fixture and the
// two fixtures on which ADR-0004 rule 3's guard must refuse.
//
// The module constants come from reach_test.go and owners_test.go: moduleFP,
// moduleExt, moduleExt2, moduleExt3, moduleLoc.

// impactOf runs the real step 6 -> step 8 composition on one input. Step 8's
// three package sets ARE step 6's (§8.1's "One source of truth per fact"), so
// a test that hand-fed an Attribution would be testing a shape rather than the
// pipeline; the tests that need an inconsistent Attribution build one
// deliberately and say so.
func impactOf(t *testing.T, in OwnerSetsInput) ([]model.ImpactResult, model.TargetIdentity) {
	t.Helper()
	got, id, err := Impact(impactInput(in, OwnerSets(in)))
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	return got, id
}

func impactInput(in OwnerSetsInput, a model.Attribution) ImpactInput {
	return ImpactInput{
		Edges:       in.Edges,
		ModuleOf:    in.ModuleOf,
		Ownership:   in.Ownership,
		Roots:       in.Roots,
		Seeds:       in.Seeds,
		Attribution: a,
	}
}

// impactRootOf finds one root's result, failing rather than returning a zero
// value: a missing root read as a zero ImpactResult would turn "the root was
// dropped" into "the root loses nothing", which is a different defect with the
// same test output.
func impactRootOf(t *testing.T, got []model.ImpactResult, mid model.ModuleID) model.ImpactResult {
	t.Helper()
	for _, r := range got {
		if r.Root == mid {
			return r
		}
	}
	var have []model.ModuleID
	for _, r := range got {
		have = append(have, r.Root)
	}
	t.Fatalf("no impact result for root %s; got roots %v", mid, have)
	return model.ImpactResult{}
}

func assertModules(t *testing.T, what string, got, want []model.ModuleID) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// --- The two assertions on model.ImpactResult -------------------------------
//
// §3.4 requires REACH = LOST + SHARED "asserted at runtime, not only in
// tests", and §8.1 requires its count identity to be "an invariant the type
// asserts, not a coincidence reporters maintain". They are two assertions and
// not one wearing two names: the first two tests below measure that each
// catches a value the other accepts, in both directions. The AssertPartition
// tests after them pin its remaining branches one at a time - and the
// S_X ⊆ R_X one is pinned by the inclusion its error names, not by the counts
// accepting its value, because they do not.

// TestImpactPartitionCatchesWhatTheCountsAccept: L_X ⊄ R_X with the counts
// agreeing. This is the direction GOVERNANCE.md's "Counts may summarize sets
// but never substitute for checking their membership" exists for, and the
// failure it names is ADR-0004's Proposition 2 breaking - a package lost with
// X that X's own walk never reached.
func TestImpactPartitionCatchesWhatTheCountsAccept(t *testing.T) {
	r := model.ImpactResult{
		Root:              moduleExt,
		ReachablePackages: []model.PackageID{"a", "b"},
		LostPackages:      []model.PackageID{"c"},
		RetainedByRoot:    []model.PackageID{"a"},
	}
	if err := r.AssertCountIdentity(); err != nil {
		t.Fatalf("AssertCountIdentity = %v, want nil: 2 == 1+1+0, the counts do agree", err)
	}
	err := r.AssertPartition()
	if err == nil {
		t.Fatal("AssertPartition = nil, want an error: c is lost and is in no owner set")
	}
	if !strings.Contains(err.Error(), "c") || !strings.Contains(err.Error(), "L_X ⊆ R_X") {
		t.Errorf("the error must name the package and the broken inclusion, got: %v", err)
	}
}

// TestImpactCountsCatchWhatThePartitionAccepts: the two halves of S_X
// overlapping. Every member of every set is in R_X and nothing is both lost
// and retained, so membership is satisfied; §8.1's identity is not. §4.8
// defines S_X^local as S_X \ S_X^root, so an overlap means the split itself is
// wrong.
func TestImpactCountsCatchWhatThePartitionAccepts(t *testing.T) {
	r := model.ImpactResult{
		Root:              moduleExt,
		ReachablePackages: []model.PackageID{"a"},
		RetainedByRoot:    []model.PackageID{"a"},
		RetainedViaLocal:  []model.PackageID{"a"},
	}
	if err := r.AssertPartition(); err != nil {
		t.Fatalf("AssertPartition = %v, want nil: every member of every set is in R_X", err)
	}
	err := r.AssertCountIdentity()
	if err == nil {
		t.Fatal("AssertCountIdentity = nil, want an error: 1 != 0+1+1")
	}
	if !strings.Contains(err.Error(), "§8.1") {
		t.Errorf("the error must cite the invariant's source, got: %v", err)
	}
}

// TestImpactPartitionCatchesAPackageBothLostAndRetained is L_X ∩ S_X ≠ ∅,
// which §3.4 forbids outright: a package is either in `after` or it is not.
func TestImpactPartitionCatchesAPackageBothLostAndRetained(t *testing.T) {
	r := model.ImpactResult{
		Root:              moduleExt,
		ReachablePackages: []model.PackageID{"a"},
		LostPackages:      []model.PackageID{"a"},
		RetainedByRoot:    []model.PackageID{"a"},
	}
	err := r.AssertPartition()
	if err == nil || !strings.Contains(err.Error(), "both lost and retained") {
		t.Fatalf("AssertPartition = %v, want an error naming the contradiction", err)
	}
}

// TestImpactPartitionCatchesAnUnaccountedReachablePackage is R_X ⊄ L_X ∪ S_X:
// a package X reaches that is reported neither lost nor retained. That is the
// shape a dropped row takes - the package silently vanishes from both columns
// while REACH still names it.
func TestImpactPartitionCatchesAnUnaccountedReachablePackage(t *testing.T) {
	r := model.ImpactResult{
		Root:              moduleExt,
		ReachablePackages: []model.PackageID{"a", "b"},
		LostPackages:      []model.PackageID{"a"},
	}
	err := r.AssertPartition()
	if err == nil || !strings.Contains(err.Error(), "neither lost nor retained") {
		t.Fatalf("AssertPartition = %v, want an error naming the unaccounted package", err)
	}
}

// TestImpactPartitionCatchesARetainedPackageOutsideRX is S_X ⊆ R_X: a package
// reported retained by X that X's own walk never reached. It closes the
// mutation MILESTONE-0007 follow-up 7 recorded as (D) - deleting that branch
// of AssertPartition left the whole suite green.
//
// What is true of this value and what is not. It is NOT a value the counts
// accept, and the test measures that rather than assuming it: for
// AssertPartition to return nil once the branch is gone, every member of R_X
// must be in L_X ∪ S_X while S_X holds something outside R_X, which on
// duplicate-free, pairwise disjoint slices forces |L_X| + |S_X| > |R_X| - so
// AssertCountIdentity, which sums len(LostPackages), len(RetainedByRoot) and
// len(RetainedViaLocal), rejects it too. (Follow-up 4 records the
// duplicated-element values on which both assertions can be satisfied at once;
// this test does not use one.) So this is not a fifth "catches what the other
// accepts" case, and the branch is pinned by the inclusion the error names
// instead: with the branch deleted AssertPartition returns nil here, and the
// assertion below fails.
func TestImpactPartitionCatchesARetainedPackageOutsideRX(t *testing.T) {
	r := model.ImpactResult{
		Root:              moduleExt,
		ReachablePackages: []model.PackageID{"a"},
		RetainedByRoot:    []model.PackageID{"a", "b"},
	}
	err := r.AssertPartition()
	if err == nil {
		t.Fatal("AssertPartition = nil, want an error: b is retained and is not in R_X")
	}
	if !strings.Contains(err.Error(), "retained package b") ||
		!strings.Contains(err.Error(), "S_X = R_X ∩ after") {
		t.Errorf("the error must name the package and the definition the broken "+
			"inclusion rests on, got: %v", err)
	}
	if err := r.AssertCountIdentity(); err == nil {
		t.Error("AssertCountIdentity = nil, want an error: 1 != 0+2+0. " +
			"The comment above claims the counts reject this value; this is that claim measured")
	}
}

// TestImpactSharedPackagesIsTheSortedUnion pins §8.1's derived view. It is
// sorted rather than concatenated: the two halves are each sorted, but every
// member of one can sort before every member of the other, so appending them
// is not a sorted list.
func TestImpactSharedPackagesIsTheSortedUnion(t *testing.T) {
	r := model.ImpactResult{
		RetainedByRoot:   []model.PackageID{"b", "d"},
		RetainedViaLocal: []model.PackageID{"a", "c"},
	}
	assertPackages(t, "SharedPackages()", r.SharedPackages(),
		[]model.PackageID{"a", "b", "c", "d"})
}

// --- §11.1: removal cuts entry edges, not module nodes ----------------------

// TestImpactCutsEntryEdgesNotModuleNodes is §11.1's normative fixture as a
// constructed graph - the specification says that fixture "must fail loudly":
//
//	F0 = {app}   app -> a (module A)   app -> b (module B)
//	             b   -> a              a    -> c (module C)
//
// Cutting E_A = {app -> a} leaves a reachable through app -> b -> a, so A
// loses exactly nothing and is still reachable, through B. A nonzero LOST here
// means the implementation deleted A's package nodes instead of cutting its
// entry edges (§3.2), which answers a different and much stronger
// counterfactual.
//
// The mirror case is asserted on the same graph: cutting E_B does lose b, and
// B is then not reachable at all. Without it the test would pass against an
// implementation that reported zero lost packages for every root.
func TestImpactCutsEntryEdgesNotModuleNodes(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a", "b"},
			"b":   {"a"},
			"a":   {"c"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "b": moduleExt2, "c": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP:   model.FirstParty,
			moduleExt:  model.External,
			moduleExt2: model.External,
			moduleExt3: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
			{Module: moduleExt2, EntryEdges: []model.Edge{entry("app", "b")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got, id := impactOf(t, in)

	a := impactRootOf(t, got, moduleExt)
	assertPackages(t, "L_A", a.LostPackages, nil)
	assertPackages(t, "R_A", a.ReachablePackages, []model.PackageID{"a", "c"})
	assertPackages(t, "S_A^root", a.RetainedByRoot, []model.PackageID{"a", "c"})
	assertPackages(t, "S_A^local", a.RetainedViaLocal, nil)
	if !a.RootStillReachable {
		t.Error("RootStillReachable = false for A, want true: app -> b -> a survives the cut (§3.3)")
	}
	assertModules(t, "RootOwnersAfter(A)", a.RootOwnersAfter, []model.ModuleID{moduleExt2})
	if !slices.Equal(a.EntryEdgesRemoved, []model.Edge{entry("app", "a")}) {
		t.Errorf("EntryEdgesRemoved = %v, want exactly E_A (§2.6)", a.EntryEdgesRemoved)
	}

	b := impactRootOf(t, got, moduleExt2)
	assertPackages(t, "L_B", b.LostPackages, []model.PackageID{"b"})
	if b.RootStillReachable {
		t.Error("RootStillReachable = true for B, want false: nothing else imports b")
	}
	assertModules(t, "RootOwnersAfter(B)", b.RootOwnersAfter, nil)

	if !id.Checked || !id.Holds() {
		t.Errorf("identity: Checked = %v, Holds = %v, want both true on a complete graph "+
			"with no local retention", id.Checked, id.Holds())
	}
	if id.DistinctExternalPackages != 3 || id.TotalLostPackages != 1 || id.CoOwnedPackages != 2 {
		t.Errorf("identity = (%d distinct, %d lost, %d co-owned), want (3, 1, 2)",
			id.DistinctExternalPackages, id.TotalLostPackages, id.CoOwnedPackages)
	}
}

// --- §3.3: RootStillReachable is a question about `after` -------------------

// TestImpactRootStillReachableIsNotDerivedFromRetained is MILESTONE-0006
// follow-up 9's counterexample, recorded there precisely so step 8 would not
// compute §3.3 over S_X:
//
//	F0 = {app, f}  (both are matched packages)
//	app -> a (module A)   a -> f   f -> b (module B)   b -> a2 (module A)
//
// E_A = {app -> a}, and A's frontier-stopping walk halts at f, so R_A = {a}
// and cutting E_A leaves S_A = ∅. Yet a2 - another package of A - survives,
// through f -> b -> a2. §3.3 asks whether X is still reachable, which is a
// question about `after`; reading it off S_X answers "no" here, and that is
// false.
func TestImpactRootStillReachableIsNotDerivedFromRetained(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "f": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
			"a":   {"f"},
			"f":   {"b"},
			"b":   {"a2"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP,
			"a": moduleExt, "a2": moduleExt, "b": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
			{Module: moduleExt2, EntryEdges: []model.Edge{entry("f", "b")}},
		},
		Seeds: []model.PackageID{"app", "f"},
	}
	got, _ := impactOf(t, in)

	a := impactRootOf(t, got, moduleExt)
	assertPackages(t, "R_A", a.ReachablePackages, []model.PackageID{"a"})
	assertPackages(t, "S_A^root", a.RetainedByRoot, nil)
	assertPackages(t, "S_A^local", a.RetainedViaLocal, nil)
	if !a.RootStillReachable {
		t.Error("RootStillReachable = false, want true: a2 is a package of A and survives " +
			"the cut, even though S_A is empty (§3.3, MILESTONE-0006 follow-up 9)")
	}
	assertModules(t, "RootOwnersAfter(A)", a.RootOwnersAfter, []model.ModuleID{moduleExt2})
}

// --- §3.4: L_X counts external packages only --------------------------------

// TestImpactLostIsRestrictedToExternalPackages pins §3.4's restriction, which
// it calls out as "what makes L_X ⊆ R_X true":
//
//	F0 = {app}   app -> x (external, X)   x -> l (`local`)   l -> e (external, E)
//
// Cutting E_X = {app -> x} disconnects l as well as x and e, and l is not
// third-party surface: no R_X contains it under any definition. An
// unrestricted `before - after` would put it in L_X, and the row would not
// balance - which is what the partition assertion would then report.
func TestImpactLostIsRestrictedToExternalPackages(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"x"},
			"x":   {"l"},
			"l":   {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "x": moduleExt, "l": moduleLoc, "e": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
			moduleLoc: model.Local, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "x")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	got, id := impactOf(t, in)

	x := impactRootOf(t, got, moduleExt)
	assertPackages(t, "L_X", x.LostPackages, []model.PackageID{"e", "x"})
	if slices.Contains(x.LostPackages, model.PackageID("l")) {
		t.Error("L_X contains the `local` package l; §3.4 restricts L_X to external packages")
	}
	assertPackages(t, "R_X", x.ReachablePackages, []model.PackageID{"e", "x"})
	if !id.Checked || !id.Holds() {
		t.Errorf("identity: Checked = %v, Holds = %v, want both true: e is root-owned "+
			"because the `local` module sits downstream of the root (§4.8's \"too broad\")",
			id.Checked, id.Holds())
	}
}

// --- ADR-0004 rule 3: when the target-level identity may be checked ---------

// localBoundaryInput is ADR-0004's F1 geometry as a constructed graph, and the
// same shape testdata/localboundary has:
//
//	F0 = {app}   app -> e (external, E)   app -> l (`local`)   l -> e
//
// e has an owner - the root E itself - so attribution is COMPLETE, and yet
// cutting E's single entry edge leaves e reachable through app -> l -> e, a
// path no root controls. Two tests read different facts off it.
func localBoundaryInput() OwnerSetsInput {
	return OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"e", "l"},
			"l":   {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "e": moduleExt, "l": moduleLoc,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleLoc: model.Local,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "e")}},
		},
		Seeds: []model.PackageID{"app"},
	}
}

// TestImpactIdentityGuardRefusesOnRetainedViaLocal is rule 3's SECOND clause,
// the one `ownership_complete` alone does not give: DEFECTS.md D8's state.
// The identity must not be asserted, the refusing clause must be named, and
// the per-root row must still balance - §3.4's assertion is unconditional,
// only the target-level identity is guarded.
func TestImpactIdentityGuardRefusesOnRetainedViaLocal(t *testing.T) {
	got, id := impactOf(t, localBoundaryInput())

	if id.Checked {
		t.Error("Checked = true, want false: S_E^local is non-empty (ADR-0004 rule 3)")
	}
	if id.AttributionIncomplete {
		t.Error("AttributionIncomplete = true, want false: e is owned by E, so rule 3's " +
			"FIRST clause holds and only the second refuses")
	}
	assertModules(t, "RootsRetainingViaLocal", id.RootsRetainingViaLocal,
		[]model.ModuleID{moduleExt})
	if id.Holds() {
		t.Errorf("Holds() = true, want false: %d - %d against %d co-owned; this is the "+
			"graph rule 3 exists for", id.DistinctExternalPackages, id.TotalLostPackages,
			id.CoOwnedPackages)
	}

	e := impactRootOf(t, got, moduleExt)
	assertPackages(t, "L_E", e.LostPackages, nil)
	assertPackages(t, "S_E^local", e.RetainedViaLocal, []model.PackageID{"e"})
	if err := e.Assert(); err != nil {
		t.Errorf("the row must balance even where the identity is not checked: %v", err)
	}
}

// TestImpactRootOwnersAfterIsEmptyOverALocalBoundary is §4.8's rule that
// retention over an unresolved boundary is never labelled "through other
// roots", read on §3.3's pair of fields: E survives its own removal, and there
// is no other root to name. Reporting the survival without the empty list
// would be correct; reporting a root there would be the false label §4.8
// exists to prevent.
func TestImpactRootOwnersAfterIsEmptyOverALocalBoundary(t *testing.T) {
	got, _ := impactOf(t, localBoundaryInput())

	e := impactRootOf(t, got, moduleExt)
	if !e.RootStillReachable {
		t.Error("RootStillReachable = false, want true: e survives through app -> l -> e")
	}
	assertModules(t, "RootOwnersAfter", e.RootOwnersAfter, nil)
}

// TestImpactIdentityGuardRefusesOnIncompleteAttribution is rule 3's FIRST
// clause, on §4.8's opening graph:
//
//	F0 = {app}   app -> l (`local`)   l -> e (external, E)
//
// No edge leaves F0 into external code, so there is no direct root and e is
// ownerless. There is nothing to partition and the identity is not asserted.
func TestImpactIdentityGuardRefusesOnIncompleteAttribution(t *testing.T) {
	got, id := impactOf(t, OwnerSetsInput{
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
	})

	if len(got) != 0 {
		t.Errorf("got %d impact rows, want 0: the graph has no direct root", len(got))
	}
	if id.Checked {
		t.Error("Checked = true, want false: e is ownerless (ADR-0004 rule 3, first clause)")
	}
	if !id.AttributionIncomplete {
		t.Error("AttributionIncomplete = false, want true")
	}
	assertModules(t, "RootsRetainingViaLocal", id.RootsRetainingViaLocal, nil)
	if id.DistinctExternalPackages != 1 || id.CoOwnedPackages != 0 {
		t.Errorf("identity = (%d distinct, %d co-owned), want (1, 0)",
			id.DistinctExternalPackages, id.CoOwnedPackages)
	}
}

// mixedReadingInput is ADR-0004's Alternative B geometry - the abstract
// two-root graph on which the rejected "mixed reading" (rule 1's
// frontier-stopping R_X with §4.8's `Reachable` read as plain graph
// reachability) genuinely diverges from rule 2's answer, unlike
// localBoundaryInput's single root, where ⋃_{Y≠X} E_Y is empty and both
// readings agree on ∅. It is the constructed counterpart of
// internal/reach/owners_test.go's TestOwnerSetsRetainedViaLocalUnderTheMixedReading
// and of internal/collect's `mixedreading` fixture:
//
//	F0 = {app, f}   app -> a (external A)   app -> b (external B)   app -> f
//	a -> p (external P)   b -> f (first-party, in F0)   f -> l (`local`)   l -> p
//
// Entry edges are app -> a and app -> b; f -> l is not one, l is not
// external. R_A = {a, p} (the walk from a continues into p); R_B = {b} (the
// walk from b halts at f ∈ F0). Cutting E_A leaves p reachable through
// app -> f -> l -> p, so S_A = {p}:
//
//	rule 2 (correct):        S_A^root = ∅,   S_A^local = {p}
//	mixed reading:           S_A^root = {p}, S_A^local = ∅
//
// because plain Reachable(E_B) = {b, f, l, p} contains p while rule 2's
// Reachable(⋃_{Y≠A} E_Y) uses R_B = {b}, which does not.
func mixedReadingInput() OwnerSetsInput {
	return OwnerSetsInput{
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
}

// TestImpactIdentityAssertionFiresUnderTheMixedReading feeds Impact the
// Attribution that ADR-0004's rejected "mixed reading" would produce on
// mixedReadingInput's two-root graph, by taking rule 2's correct split and
// moving A's S_A^local into S_A^root - exactly the value the mixed reading's
// plain Reachable(E_B) computes, per mixedReadingInput's own comment, and
// unlike a single-root graph this is not also rule 2's own answer. It labels
// p *retained through another root* (B) when the only surviving path to it
// leaves F0 through an unresolved `local` module.
//
// Rule 2 is what keeps internal/reach from producing that value; this measures
// what happens if something ever does. Rule 3's guard is satisfied by the
// forged split - every S_X^local is empty and attribution is complete (owners
// (a)={A}, owners(b)={B}, owners(p)={A}, none ownerless) - so the identity IS
// checked, and it must fail loudly rather than be reported as holding: 3
// distinct external packages - 2 lost (a, b) = 1, against 0 packages of
// ownership cardinality >= 2 (p has exactly one owner, A, forged or not). The
// per-root rows balance under the forgery, so nothing else catches it.
func TestImpactIdentityAssertionFiresUnderTheMixedReading(t *testing.T) {
	in := mixedReadingInput()
	forged := OwnerSets(in)
	for i := range forged.Roots {
		if forged.Roots[i].Module != moduleExt {
			continue
		}
		forged.Roots[i].RetainedByRoot = forged.Roots[i].RetainedViaLocal
		forged.Roots[i].RetainedViaLocal = nil
	}

	_, _, err := Impact(impactInput(in, forged))
	if err == nil {
		t.Fatal("Impact = nil error, want the target-level identity to fail loudly")
	}
	for _, want := range []string{"§3.4", "ADR-0004"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the diagnostic must cite %s, got: %v", want, err)
		}
	}
}

// --- Input guards -----------------------------------------------------------

// TestImpactRejectsTwoEntriesForOneRoot: §2.6 groups E_X by module and
// DirectRoots emits one entry per module. A second entry would make the root
// set and the attributed set disagree about what X's frontier is, and Impact
// can see that because it holds both.
func TestImpactRejectsTwoEntriesForOneRoot(t *testing.T) {
	in := localBoundaryInput()
	a := OwnerSets(in)
	in.Roots = append(in.Roots, model.DirectRoot{
		Module: moduleExt, EntryEdges: []model.Edge{entry("app", "e")},
	})

	_, _, err := Impact(impactInput(in, a))
	if err == nil || !strings.Contains(err.Error(), string(moduleExt)) {
		t.Fatalf("Impact = %v, want an error naming the duplicated root", err)
	}
}

// TestImpactRejectsARootWithNoAttribution: R_X is walked from the entry edges,
// so an attributed root without them cannot have been computed, and a root
// without an attribution has no R_X to partition. Either way the two inputs
// describe different root sets and no answer over them is meaningful.
func TestImpactRejectsARootWithNoAttribution(t *testing.T) {
	in := localBoundaryInput()
	a := OwnerSets(in)
	a.Roots = nil

	_, _, err := Impact(impactInput(in, a))
	if err == nil || !strings.Contains(err.Error(), "attributed roots") {
		t.Fatalf("Impact = %v, want an error naming the mismatch", err)
	}
}

// --- Mutation coverage: the identity's DistinctExternalPackages count ------

// TestImpactDistinctExternalCountIsRestrictedToReachablePackages closes a
// surviving mutation: computing DistinctExternalPackages and CoOwnedPackages
// by iterating in.ModuleOf instead of `before` survives the whole suite.
// model/model.go's own comment on Reachable calls the restriction to
// reachable packages load-bearing: "the EXTERNAL packages of Reachable(T, G)
// ... not every external package the collection happens to carry."
//
// Through Collect the two sets always coincide, because the graph comes from
// `go list -deps <target>`: every key of ModuleOf is a package the tool
// itself found reachable. Only a constructed reach.Impact input can carry an
// external package that ModuleOf knows about but that no edge from Seeds
// reaches - here, "extra", which has no incoming or outgoing edge at all.
func TestImpactDistinctExternalCountIsRestrictedToReachablePackages(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "extra": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	_, id := impactOf(t, in)

	if id.DistinctExternalPackages != 1 {
		t.Errorf("DistinctExternalPackages = %d, want 1: only `a` is reachable from Seeds; "+
			"`extra` is external and known to ModuleOf but reachable from nothing, and must "+
			"not be counted", id.DistinctExternalPackages)
	}
	if !id.Checked || !id.Holds() {
		t.Errorf("identity: Checked = %v, Holds = %v, want both true", id.Checked, id.Holds())
	}
}

// --- Mutation coverage: RootOwnersAfter is sorted ---------------------------

// rootOwnersAfterSortInput builds a graph with k OTHER root modules
// (example.com/other0 .. example.com/otherK-1), all reaching x2, a package
// of root module X:
//
//	app -> x (module X, root)   app -> other0 (root)  ...  app -> other{k-1} (root)
//	x -> x2 (module X)          other0 -> x2   ...   other{k-1} -> x2
//
// Cutting E_X leaves x2 reachable through every other{i} -> x2 edge: x2 is a
// package of X, so RootStillReachable(X) is true, and its owners other than
// X are all k other roots.
func rootOwnersAfterSortInput(k int) (in OwnerSetsInput, want []model.ModuleID) {
	edges := map[model.PackageID][]model.PackageID{"x": {"x2"}}
	moduleOf := map[model.PackageID]model.ModuleID{"app": moduleFP, "x": moduleExt, "x2": moduleExt}
	ownership := map[model.ModuleID]model.OwnershipClass{moduleFP: model.FirstParty, moduleExt: model.External}
	appEdges := []model.PackageID{"x"}
	roots := []model.DirectRoot{{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "x")}}}
	for i := 0; i < k; i++ {
		pkg := model.PackageID(fmt.Sprintf("other%d", i))
		mod := model.ModuleID(fmt.Sprintf("example.com/other%d", i))
		appEdges = append(appEdges, pkg)
		edges[pkg] = []model.PackageID{"x2"}
		moduleOf[pkg] = mod
		ownership[mod] = model.External
		roots = append(roots, model.DirectRoot{Module: mod, EntryEdges: []model.Edge{entry("app", pkg)}})
		want = append(want, mod)
	}
	edges["app"] = appEdges
	in = OwnerSetsInput{
		F0:        map[model.PackageID]bool{"app": true},
		Edges:     edges,
		ModuleOf:  moduleOf,
		Ownership: ownership,
		Roots:     roots,
		Seeds:     []model.PackageID{"app"},
	}
	return in, want
}

// TestImpactRootOwnersAfterIsSorted closes a surviving mutation: deleting
// model.SortIDs(ownersAfterList) survives the whole suite, because
// ownersAfterList is built by ranging over a map (ownersAfter), whose
// iteration order Go randomises, and no fixture or prior constructed test
// produces a RootOwnersAfter with more than one element - so the
// nondeterminism was never exercised - genuinely never, since a list of at
// most one element cannot be misordered. Same "contract pinned by luck"
// class a comment inside OwnerSets' body (internal/reach/owners.go) names
// for `reachedList`.
//
// Go's small-map iteration does not pick uniformly among the k! permutations
// of k keys: for a map with at most 8 entries in one group it picks a
// uniformly random START SLOT among 8 and walks cyclically, so only the k
// cyclic rotations of the insertion order ever occur - and ownersAfter's
// pre-mutation insertion order is already sorted HERE, because exactly one
// package of X survives the cut (x2; x itself goes with the entry edge), so
// insertion is driven by that one package's in.Attribution.Owners[p], which
// OwnerSets already sorts (`model.SortIDs(owners[p])` in owners.go). That is a
// property of this input and not of Impact: the enclosing walk over `after` is
// itself a map range, so a graph where several packages of X carried different
// owner sets would
// concatenate sorted lists in an arbitrary order. One of the k rotations (the
// identity rotation) reproduces the sorted order, so the single-call
// coincidence rate is not 1/k! but (9-k)/8.
//
// Measured with a throwaway probe that called Impact through
// rootOwnersAfterSortInput (with the mutation applied by hand) 20000 times
// per k, go1.26.3 darwin/arm64:
// k=2 -> 0.8753, k=3 -> 0.7534, k=4 -> 0.6231, k=5 -> 0.4957, k=6 -> 0.3700 -
// matching (9-k)/8 (0.875, 0.75, 0.625, 0.5, 0.375) within sampling noise. A
// single call is therefore NOT unlikely to coincidentally match sorted
// order, at any k measured here; what makes the margin negligible is
// compounding many independent calls. At k=6 the measured per-call rate is
// close to 3/8, and 40 independent calls give a margin of (3/8)^40 ≈ 9.1e-18.
// That is arithmetic on (9-k)/8 - the rate the probe above confirms, not the
// probe's own figure and not a further measurement, since 10^17 trials is not
// a runnable probe.
//
// Compounding one probe's own sample instead of (9-k)/8 is deliberately not
// quoted. Raising a rate to the 40th power roughly multiplies its relative
// error by 40 - a 1% error in the rate is a 49% error in the margin
// (1.01^40 = 1.49) - so the compounded value of a 20000-trial estimate is
// dominated by that estimate's sampling noise and characterises the sample
// rather than the test. (9-k)/8 is what the samples agree on and what the
// margin uses. An earlier revision of this comment did quote such a figure
// and stated it wrongly, which is how this paragraph came to say so.
//
// k=6 with 40 calls was chosen over k=3 with ~100 calls (margin
// (3/4)^100 ≈ 3.2e-13, about 35,000x weaker) because it is the cheaper way to
// reach a negligible margin: one argument raised from 3 to 6, rather than 60
// more calls.
func TestImpactRootOwnersAfterIsSorted(t *testing.T) {
	in, want := rootOwnersAfterSortInput(6)

	for i := 0; i < 40; i++ {
		got, _ := impactOf(t, in)
		x := impactRootOf(t, got, moduleExt)
		if !x.RootStillReachable {
			t.Fatal("RootStillReachable = false for X, want true: x2 survives through every other{i}")
		}
		if !slices.Equal(x.RootOwnersAfter, want) {
			t.Fatalf("RootOwnersAfter(X) = %v, want %v (sorted) on call %d", x.RootOwnersAfter, want, i)
		}
	}
}

// moduleSortInput builds a graph whose single direct root's R_X spans six
// distinct external modules - p1..p6, one direct import each from the entry
// edge's head p1 - inserted into moduleImpacts' `scope` map (internal/reach
// /impact.go) in an order fixed by package-ID sort (p1 < p2 < ... < p6, the
// order ra.ReachablePackages is already sorted in), while the modules
// themselves run the ALPHABETICALLY OPPOSITE way: p1 belongs to
// example.com/mF, p2 to example.com/mE, ..., p6 to example.com/mA. A cyclic
// rotation of a strictly descending sequence of k >= 3 distinct elements is
// never equal to its strictly ascending sort (at k = 2 it is: (b,a) rotates to
// (a,b)) - unlike rootOwnersAfterSortInput above, whose insertion order
// happens to already BE sorted - so with the production sort removed this
// input's expected failure is deterministic on every call, not merely
// probable: verified by deleting model.SortIDs(mods) in moduleImpacts by hand
// (MILESTONE-0008 records the run).
func moduleSortInput() (in OwnerSetsInput, want []model.ModuleID) {
	const k = 6
	edges := map[model.PackageID][]model.PackageID{}
	moduleOf := map[model.PackageID]model.ModuleID{"app": moduleFP}
	ownership := map[model.ModuleID]model.OwnershipClass{moduleFP: model.FirstParty}
	var p1Imports []model.PackageID
	for i := 1; i <= k; i++ {
		pkg := model.PackageID(fmt.Sprintf("p%d", i))
		mod := model.ModuleID(fmt.Sprintf("example.com/m%c", rune('A'+k-i))) // p1->mF ... p6->mA
		moduleOf[pkg] = mod
		ownership[mod] = model.External
		if i > 1 {
			p1Imports = append(p1Imports, pkg)
		}
	}
	edges["app"] = []model.PackageID{"p1"}
	edges["p1"] = p1Imports
	roots := []model.DirectRoot{{Module: moduleOf["p1"], EntryEdges: []model.Edge{entry("app", "p1")}}}
	in = OwnerSetsInput{
		F0:        map[model.PackageID]bool{"app": true},
		Edges:     edges,
		ModuleOf:  moduleOf,
		Ownership: ownership,
		Roots:     roots,
		Seeds:     []model.PackageID{"app"},
	}
	for i := 1; i <= k; i++ {
		want = append(want, model.ModuleID(fmt.Sprintf("example.com/m%c", rune('A'+i-1)))) // mA..mF
	}
	return in, want
}

// TestImpactModulesIsSorted closes the same "contract pinned by luck" gap
// TestImpactRootOwnersAfterIsSorted closes for RootOwnersAfter, here for
// model.SortIDs(mods) in moduleImpacts (internal/reach/impact.go): `mods` is
// built by ranging over a `scope` map, whose iteration order Go randomises.
//
// The narrower claim is what is true and was checked: no fixture gives one
// root six or more distinct external modules in R_X - the maximum len(Modules)
// measured across every root of all 29 targets in internal/collect's
// impactTargets is 3 - so this specific SHAPE of the nondeterminism was never
// exercised before this test. It is not true that the nondeterminism itself
// went unexercised: with model.SortIDs(mods) deleted, the pre-existing
// TestPartialModuleFixturePinsSection113 and
// TestReentryModuleAccountingExcludesFirstPartyModules (internal/collect) both
// use slices.Equal on a Modules-derived slice of length 2 or 3, and measured
// over 30 separate `go test -count=1` process invocations each, they failed
// 9/30 and 8/30 respectively - a flaky assertion, exactly what "pinned by
// luck" already names, not an absence of coverage. This test's own
// contribution is removing the luck: making the mutation's detection reliable
// rather than merely possible.
//
// Verified, not merely argued: deleting model.SortIDs(mods) in moduleImpacts
// by hand and running this test in 15 separate `go test -count=1` process
// invocations failed all 15/15, on the first call every time - expected, since
// moduleSortInput's insertion order is the exact reverse of sorted order and
// no rotation of it can equal the sort, so failure is not a per-call
// coincidence to accumulate evidence against but a certainty; the loop below
// still runs the call several times rather than once, matching this file's
// TestImpactRootOwnersAfterIsSorted in shape. Restored, all calls in all 15
// runs passed.
func TestImpactModulesIsSorted(t *testing.T) {
	in, want := moduleSortInput()

	for i := 0; i < 10; i++ {
		got, _ := impactOf(t, in)
		r := impactRootOf(t, got, in.Roots[0].Module)
		var gotMods []model.ModuleID
		for _, m := range r.Modules {
			gotMods = append(gotMods, m.Module)
		}
		if !slices.Equal(gotMods, want) {
			t.Fatalf("Modules order = %v, want %v (sorted) on call %d", gotMods, want, i)
		}
	}
}

// --- moduleImpacts' two scoping guards, forced by a hand-built Attribution --
//
// moduleImpacts (internal/reach/impact.go) is reachable with a
// caller-supplied Attribution that Collect would never produce, and
// model.ImpactResult's own assertions (Assert, AssertPartition,
// AssertCountIdentity) do not catch it: they check ReachablePackages,
// LostPackages, RetainedByRoot and RetainedViaLocal, never Modules. The two
// tests below force a package into one root's R_X after computing the real
// Attribution - the same technique
// TestImpactIdentityAssertionFiresUnderTheMixedReading uses on a different
// field - each pinning one of moduleImpacts' two guards against a shape only
// a forged ImpactInput can reach.

// forgedModuleScopeInput is shared by both tests below: F0 = {app},
// app -> x, x in module moduleExt (External, the one direct root). A second
// package, "ghost", is declared in ModuleOf/Ownership under the caller-given
// module and class but is not an edge endpoint or a seed anywhere in Edges,
// so no real reachability walk - before or after - ever reaches it. Each test
// appends "ghost" to R_X by hand; it is never part of the real graph.
func forgedModuleScopeInput(ghostModule model.ModuleID, ghostClass model.OwnershipClass) OwnerSetsInput {
	return OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"x"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "x": moduleExt, "ghost": ghostModule,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, ghostModule: ghostClass,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "x")}},
		},
		Seeds: []model.PackageID{"app"},
	}
}

// forceGhostIntoRX takes the real Attribution OwnerSets computes on `in` and
// appends "ghost" to root's ReachablePackages (R_X) AND RetainedByRoot
// (S_X^root), so the forged value still satisfies AssertPartition and
// AssertCountIdentity - R_X = L_X ∪ S_X stays true because "ghost" lands in
// both R_X and S_X, and the count identity stays true because both sides grow
// by one. Impact's own per-root Assert() call therefore still passes; only
// moduleImpacts, which is not asserted (impact.go says so explicitly), can
// still disagree with the real graph.
func forceGhostIntoRX(t *testing.T, in OwnerSetsInput, root model.ModuleID) model.Attribution {
	t.Helper()
	a := OwnerSets(in)
	for i := range a.Roots {
		if a.Roots[i].Module != root {
			continue
		}
		a.Roots[i].ReachablePackages = append(a.Roots[i].ReachablePackages, "ghost")
		a.Roots[i].RetainedByRoot = append(a.Roots[i].RetainedByRoot, "ghost")
	}
	return a
}

// TestModuleImpactsExcludesANonExternalPackageForcedIntoRX pins the
// isExternal filter in moduleImpacts' scope loop
// (`if !ok || !isExternal(p) { continue }`). "ghost" belongs to moduleLoc,
// classified `local`, and IS present in ModuleOf (ok == true), so a scope
// loop that checked only `ok` would admit it; §3.5 scopes Modules to
// EXTERNAL modules only. This is a forged input Collect cannot produce:
// R_X only ever holds external packages from frontierReach's own contract,
// and no real reachability walk here ever visits "ghost" at all.
func TestModuleImpactsExcludesANonExternalPackageForcedIntoRX(t *testing.T) {
	in := forgedModuleScopeInput(moduleLoc, model.Local)
	forged := forceGhostIntoRX(t, in, moduleExt)

	got, _, err := Impact(impactInput(in, forged))
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	x := impactRootOf(t, got, moduleExt)
	for _, m := range x.Modules {
		if m.Module == moduleLoc {
			t.Fatalf("Modules contains a row for %s (%+v): moduleLoc is classified `local`, "+
				"not external, and must never get a row even when forced into R_X",
				moduleLoc, m)
		}
	}
	if len(x.Modules) != 1 || x.Modules[0].Module != moduleExt {
		t.Fatalf("Modules = %v, want exactly one row, for %s", x.Modules, moduleExt)
	}
}

// TestModuleImpactsRequiresPackagesBeforeForFullyRemoved pins moduleImpacts'
// `FullyRemoved: b > 0 && a == 0` clause. "ghost" belongs to moduleExt2,
// genuinely External, so it passes the isExternal filter and scopes moduleExt2
// in - but moduleExt2 has zero packages in `before` (moduleExternalCounts
// never counts "ghost": it is not reachable from Seeds in the real graph at
// all), so PackagesBefore == 0. `FullyRemoved: a == 0` alone would report a
// module that never had anything as having lost everything. This is a forged
// input Collect cannot produce: it violates R_X ⊆ before, which moduleImpacts'
// own doc comment says this function does not itself check.
func TestModuleImpactsRequiresPackagesBeforeForFullyRemoved(t *testing.T) {
	in := forgedModuleScopeInput(moduleExt2, model.External)
	forged := forceGhostIntoRX(t, in, moduleExt)

	got, _, err := Impact(impactInput(in, forged))
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	x := impactRootOf(t, got, moduleExt)
	var ghostRow model.ModuleImpact
	found := false
	for _, m := range x.Modules {
		if m.Module == moduleExt2 {
			ghostRow, found = m, true
		}
	}
	if !found {
		t.Fatalf("Modules has no row for %s; the forced package should still scope it in "+
			"(it is external and in R_X)", moduleExt2)
	}
	if ghostRow.PackagesBefore != 0 {
		t.Fatalf("PackagesBefore(%s) = %d, want 0: \"ghost\" is not part of the real graph "+
			"and no other package of %s is reachable", moduleExt2, ghostRow.PackagesBefore, moduleExt2)
	}
	if ghostRow.FullyRemoved {
		t.Fatalf("FullyRemoved(%s) = true, want false: PackagesBefore is 0, so %s never had "+
			"anything to lose; FullyRemoved must require PackagesBefore > 0, not merely "+
			"PackagesAfter == 0", moduleExt2, moduleExt2)
	}
	if slices.Contains(x.FullyRemovedModules(), moduleExt2) {
		t.Fatalf("FullyRemovedModules() contains %s, want it absent: it never had a package "+
			"to lose", moduleExt2)
	}
}

// --- Mutation coverage: the identity's DistinctExternalModules count -------

// TestImpactDistinctExternalModulesIsRestrictedToReachablePackages closes the
// mutations that survived the suite when the field was added at ee53979.
//
// Measured on a copy of ac0a593 extracted with `git archive`: replacing
// `identity.DistinctExternalModules = len(externalModules)` with `= 0` left
// all 8 packages ok, because no _test.go file read the field at any non-zero
// value - the only assertion touching it was
// TestStdlibContributesToNoThirdPartyMetric's `hasFigure(out, "external
// modules:", 0)`. Scoping the count to every module of in.ModuleOf instead of
// to the modules of `before` also survived, and produced byte-identical output
// on all 29 targets of internal/report's render matrix.
//
// (That was written as "28 targets" and the matrix has 29. Re-counted:
// internal/report's renderTargets literal holds 29 entries, and `screens()`
// yields 29 `surface` screens and 20 `impact` ones - measured by a throwaway
// test in package report that ranged over renderTargets and screens(t). The
// literal itself is byte-identical at ac0a593, at 28b14e5 and in this tree
// (`git show <rev>:internal/report/render_test.go`, the `var renderTargets`
// block, diffed), so 28 was never right rather than having gone stale.)
//
// Both die here. The graph carries an external module reachable from Seeds
// with TWO packages, and a second external module reachable from nothing:
//
//	app -> a -> a2      (a, a2 in moduleExt)
//	extra               (moduleExt2, no edge in or out)
//
// so DistinctExternalPackages is 2, DistinctExternalModules is 1, and the
// whole-collection reading would say 2. The two figures differ from each
// other, which also kills an implementation that aliases one onto the other.
//
// A constructed input rather than a fixture, for the reason the sibling test
// above gives: through Collect the two scopes coincide, because the graph
// comes from `go list -deps <target>`. Measured over
// internal/collect/testdata/matchednotreachable ./cmd/app, reentry
// ./cmd/direct and testseeds/app ./a, the module set of Reachable(T, G) and
// the module set of Result.Packages are equal on all three (2/2, 4/4, 2/2),
// so no fixture available today separates them for this field.
//
// The third figure was first written here as 1/1. That is testseeds/app ./a
// under --tests=exclude; under --tests=include - the mode model.go's own
// paragraph on this names - it is 2/2, because a/a_ext_test.go imports
// example.com/sib/s. Equality on all three is unaffected. Re-measured, and
// wider than three: over all 29 targets of internal/report's render matrix
// the two module sets are equal on every one, 0 separate - so the follow-up
// this comment feeds is true of the whole matrix, not of a chosen three.
func TestImpactDistinctExternalModulesIsRestrictedToReachablePackages(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a"},
			"a":   {"a2"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "a2": moduleExt, "extra": moduleExt2,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
		},
		Roots: []model.DirectRoot{
			{Module: moduleExt, EntryEdges: []model.Edge{entry("app", "a")}},
		},
		Seeds: []model.PackageID{"app"},
	}
	_, id := impactOf(t, in)

	if id.DistinctExternalPackages != 2 {
		t.Errorf("DistinctExternalPackages = %d, want 2 (`a` and `a2`)", id.DistinctExternalPackages)
	}
	if id.DistinctExternalModules != 1 {
		t.Errorf("DistinctExternalModules = %d, want 1: only %s has a package in "+
			"Reachable(T, G). %s is external and known to ModuleOf, and its only package "+
			"is reachable from nothing, so counting it would count the collection rather "+
			"than the reachable set", id.DistinctExternalModules, moduleExt, moduleExt2)
	}
	if !id.Checked || !id.Holds() {
		t.Errorf("identity: Checked = %v, Holds = %v, want both true", id.Checked, id.Holds())
	}
}
