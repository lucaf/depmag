package reach

import (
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
	moduleFP  = model.ModuleID("example.com/fp")
	moduleExt = model.ModuleID("example.com/ext")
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
