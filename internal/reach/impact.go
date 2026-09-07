package reach

import (
	"fmt"

	"github.com/lucaf/depmag/internal/model"
)

// ImpactInput is what §13.1 step 8 needs, and nothing more - plain values, for
// the same reason Input, RootsInput and OwnerSetsInput are.
type ImpactInput struct {
	// Edges is the package import graph, exactly as OwnerSetsInput.Edges, with
	// the same duplicate-free precondition.
	Edges map[model.PackageID][]model.PackageID

	// ModuleOf maps a package to the module that owns it. A package absent
	// from this map owns no module (§2.3) - stdlib, or the synthetic
	// command-line-arguments package - so it is never external and never a
	// package of a direct root.
	ModuleOf map[model.PackageID]model.ModuleID

	// Ownership is the class classification decided for each module (§4.3).
	Ownership map[model.ModuleID]model.OwnershipClass

	// Roots are the direct roots with their entry edges (§2.5, §2.6), as
	// DirectRoots returned them. E_X is the set this step cuts, and it is read
	// from step 7's stored result rather than rederived: §2.6 requires entry
	// edges to be stored explicitly "not recomputed implicitly", precisely so
	// two consumers cannot disagree about what X's frontier is.
	//
	// At most one entry per module, which DirectRoots guarantees by keying its
	// own accumulation on the module. A second entry is rejected rather than
	// silently shadowing the first: E_X is what the counterfactual cuts, so
	// keeping only one of two entries would cut fewer edges than §2.6 defines
	// and report the difference as retained surface. OwnerSetsInput documents
	// the same precondition and states the consequence rather than checking
	// it; here the check is one map lookup on a map this function builds
	// anyway.
	Roots []model.DirectRoot

	// Seeds is T, the target roots of §3.2 - the target's matched packages
	// (ADR-0004 rule 4), the same value FirstPartyClosure and OwnerSets were
	// seeded with. Both `before` and each `after` are computed from it, and
	// seeding from F0 instead would silently analyse a smaller graph than the
	// one §3.2 names.
	Seeds []model.PackageID

	// Attribution is step 6's result, and this step's ONLY source for R_X,
	// S_X^root, S_X^local, owners(p) and the completeness condition. §8.1
	// opens with "One source of truth per fact. Views are derived, never
	// stored in parallel", which binds this step: it builds ImpactResult FROM
	// these values and never recomputes one beside them.
	Attribution model.Attribution
}

// Impact computes §13.1 step 8: the edge-removal impact of every direct root,
// the R_X = L_X ∪ S_X partition with its runtime assertion, and §3.4's
// target-level identity under ADR-0004 rule 3's guard.
//
//	before = Reachable(T, G)                                          (§3.2)
//	after  = Reachable(T, G - E_X)                                    (§3.2)
//	L_X    = (before - after) ∩ external                              (§3.4)
//	R_X = L_X ∪ S_X,  L_X ∩ S_X = ∅,  REACH = LOST + SHARED           (§3.4)
//
// Removal is EDGE removal. Only X's entry edges are cut, never X's packages:
// deleting the module's nodes answers a different and much stronger
// counterfactual - what if X ceased to exist anywhere - and produces wrong
// answers whenever X is also reachable through another root (§3.2, and §11.1's
// normative fixture, which the specification says "must fail loudly").
//
// Two assertions fire here on every call, not only under test:
//
//   - per root, ImpactResult.Assert - §3.4's set partition and §8.1's count
//     identity. §3.4: "REACH = LOST + SHARED must be asserted at runtime, not
//     only in tests. A row that does not balance indicates an implementation
//     fault."
//   - per target, §3.4's identity, but ONLY when ADR-0004 rule 3's guard admits
//     it: ownership_complete AND every S_X^local empty. When either clause
//     fails the identity is not asserted and the refusing clause is reported
//     (§4.8's Rules). That is a reportable state, not an error.
//
// What this function does NOT compute is step 9: no ModuleImpact, no affected
// or fully-removed module accounting. §8.1's ImpactResult.Modules and its two
// derived module views are absent from model.ImpactResult for that reason.
//
// `before` and each `after` are recomputed here rather than carried over from
// step 6, which computes an `after` of its own for S_X. Both are the same pure
// function of values this input already carries, so they cannot differ on equal
// inputs; and if a future edit ever makes them differ, the per-root assertion
// is what fires - L_X is measured on this step's `after` while S_X arrives from
// step 6's, so a disagreement between the two shows up as a package that is
// neither lost nor retained, or as one that is both.
func Impact(in ImpactInput) ([]model.ImpactResult, model.TargetIdentity, error) {
	// Fail-CLOSED on the condition, the shape FirstPartyClosure's admission,
	// DirectRoots' head test and OwnerSets all use: a package is external only
	// when its module's class is EXACTLY model.External. An unrecognised or
	// missing class is never counted as surface.
	isExternal := func(id model.PackageID) bool {
		mid, ok := in.ModuleOf[id]
		if !ok {
			return false
		}
		c, ok := in.Ownership[mid]
		return ok && c == model.External
	}

	entryEdges := make(map[model.ModuleID][]model.Edge, len(in.Roots))
	for _, r := range in.Roots {
		if _, dup := entryEdges[r.Module]; dup {
			return nil, model.TargetIdentity{}, fmt.Errorf(
				"internal invariant violated (not a user error): two direct-root entries "+
					"for module %s; §2.6 groups E_X by module and DirectRoots emits one "+
					"entry per module", r.Module)
		}
		entryEdges[r.Module] = r.EntryEdges
	}
	if len(entryEdges) != len(in.Attribution.Roots) {
		return nil, model.TargetIdentity{}, fmt.Errorf(
			"internal invariant violated (not a user error): %d direct roots against %d "+
				"attributed roots; step 8 partitions exactly the roots step 6 attributed",
			len(entryEdges), len(in.Attribution.Roots))
	}

	before := reachableFrom(in.Seeds, in.Edges, nil)

	results := make([]model.ImpactResult, 0, len(in.Attribution.Roots))
	var identity model.TargetIdentity
	for _, ra := range in.Attribution.Roots {
		edges, ok := entryEdges[ra.Module]
		if !ok {
			return nil, model.TargetIdentity{}, fmt.Errorf(
				"internal invariant violated (not a user error): no entry edges for "+
					"attributed root %s; R_X is walked from those edges' heads, so an "+
					"attribution without them cannot have been computed", ra.Module)
		}

		// after = Reachable(T, G - E_X): only this root's entry edges are cut.
		after := reachableFrom(in.Seeds, in.Edges, edgeSet(edges))

		// L_X = (before - after) ∩ external (§3.4). Quantified over the whole
		// target's reachability and not over R_X - it is what the TARGET loses,
		// and that it lands inside R_X is ADR-0004's Proposition 2, which the
		// assertion below checks rather than assumes.
		//
		// The ∩ external restriction is §3.4's and is load-bearing: the
		// difference routinely contains first-party and `local` packages, which
		// are not third-party surface and which no R_X contains under any
		// definition, so an unrestricted difference makes the row not balance.
		var lost []model.PackageID
		for p := range before {
			if !after[p] && isExternal(p) {
				lost = append(lost, p)
			}
		}
		model.SortIDs(lost)

		// §3.3. RootStillReachable asks whether any package of X survives the
		// cut, which is a question about `after` - NOT about S_X, and the two
		// differ: a package of X that X's own frontier-stopping walk never
		// records can survive while S_X is empty.
		//
		// RootOwnersAfter is §3.3's "Still reachable through", read off the
		// owner sets rather than off a second reachability computation
		// (ADR-0004 rule 2). It is empty when X survives only through a path no
		// root controls, which is the case §4.8 forbids labelling "through
		// other roots".
		stillReachable := false
		ownersAfter := map[model.ModuleID]bool{}
		for p := range after {
			if in.ModuleOf[p] != ra.Module {
				continue
			}
			stillReachable = true
			for _, o := range in.Attribution.Owners[p] {
				if o != ra.Module {
					ownersAfter[o] = true
				}
			}
		}
		var ownersAfterList []model.ModuleID
		for m := range ownersAfter {
			ownersAfterList = append(ownersAfterList, m)
		}
		model.SortIDs(ownersAfterList)

		r := model.ImpactResult{
			Root:               ra.Module,
			EntryEdgesRemoved:  edges,
			ReachablePackages:  ra.ReachablePackages,
			LostPackages:       lost,
			RetainedByRoot:     ra.RetainedByRoot,
			RetainedViaLocal:   ra.RetainedViaLocal,
			RootStillReachable: stillReachable,
			RootOwnersAfter:    ownersAfterList,
		}
		if err := r.Assert(); err != nil {
			return nil, model.TargetIdentity{}, err
		}

		identity.TotalLostPackages += len(lost)
		if len(ra.RetainedViaLocal) > 0 {
			// Appended in Attribution.Roots order, which OwnerSets sorts by
			// module, so the result is sorted by construction and no sort call
			// follows it.
			identity.RootsRetainingViaLocal = append(identity.RootsRetainingViaLocal, ra.Module)
		}
		results = append(results, r)
	}

	for p := range before {
		if !isExternal(p) {
			continue
		}
		identity.DistinctExternalPackages++
		if len(in.Attribution.Owners[p]) >= 2 {
			identity.CoOwnedPackages++
		}
	}

	identity.AttributionIncomplete = !in.Attribution.Complete
	identity.Checked = in.Attribution.Complete && len(identity.RootsRetainingViaLocal) == 0
	if identity.Checked && !identity.Holds() {
		return nil, model.TargetIdentity{}, fmt.Errorf(
			"internal invariant violated (not a user error): §3.4's target-level identity "+
				"fails where ADR-0004 rule 3 admits it: %d distinct external packages - "+
				"%d lost = %d, against %d packages of ownership cardinality >= 2; "+
				"attribution is complete and no root retains only via a local boundary, "+
				"which is exactly the hypothesis of ADR-0004 Proposition 4",
			identity.DistinctExternalPackages, identity.TotalLostPackages,
			identity.DistinctExternalPackages-identity.TotalLostPackages,
			identity.CoOwnedPackages)
	}
	return results, identity, nil
}
