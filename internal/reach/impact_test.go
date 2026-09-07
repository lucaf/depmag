package reach

import (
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
// not one wearing two names: the four tests below measure that each catches a
// value the other accepts, in both directions.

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

// TestImpactIdentityAssertionFiresUnderTheMixedReading feeds Impact the
// Attribution that ADR-0004's rejected "mixed reading" would produce on the
// local-boundary graph - rule 1's frontier-stopping R_X with §4.8's
// `Reachable` read as plain graph reachability, which puts e in S_E^root and
// labels it *retained through another root* although no other root exists.
//
// Rule 2 is what keeps internal/reach from producing that value; this measures
// what happens if something ever does. Rule 3's guard is satisfied by the
// forged split - S^local is empty and attribution is complete - so the
// identity IS checked, and it must fail loudly rather than be reported as
// holding. The per-root row balances (1 == 0+1+0), so nothing else catches it.
func TestImpactIdentityAssertionFiresUnderTheMixedReading(t *testing.T) {
	in := localBoundaryInput()
	forged := OwnerSets(in)
	for i := range forged.Roots {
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
