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
// Three assertions fire here on every call, not only under test:
//
//   - per root, ImpactResult.Assert - §3.4's set partition and §8.1's count
//     identity. §3.4: "REACH = LOST + SHARED must be asserted at runtime, not
//     only in tests. A row that does not balance indicates an implementation
//     fault."
//   - per target, §3.4's identity, but ONLY when ADR-0004 rule 3's guard admits
//     it: ownership_complete AND every S_X^local empty. When either clause
//     fails the identity is not asserted and the refusing clause is reported
//     (§4.8's Rules). That is a reportable state, not an error;
//   - per target, last, Attribution.AssertOrigins: §4.8's origins agree
//     with the sets they are about, and each is of a known kind.
//
// This also computes step 9: §3.5's affected/fully-removed module accounting,
// one model.ModuleImpact per external module with at least one package in
// this root's R_X (moduleImpacts, below). R_X decides SCOPE only - which
// modules get a row - and PackagesBefore/PackagesAfter are counted over
// `before`/`after`, never over R_X: counting them from R_X instead is the
// trap this step exists to avoid. The two readings agree on a module M
// exactly when `before ∩ M ⊆ R_X ∩ M` - R_X already contains every external
// package of M that `before` does - and disagree otherwise. That is not the
// same thing as this root being M's sole owner: a second root's frontier can
// also reach part of M without causing disagreement, when this root's own
// R_X already covers the rest of M by a different path (measured on a
// constructed graph, not a fixture: app -> a,b; a -> m1,m2; b -> m2, module
// M = {m1,m2} - R_A already contains both of M's packages because `a`
// imports both, so impact(A)'s M row reads {2,1,1,false} under either
// reading even though owners(m2) = {A,B}). Conversely a module can disagree
// on a graph with only ONE direct root at all, no co-ownership in sight, when
// part of it is reachable only through an unresolved `local` boundary that
// root's own R_X never records (app -> m1; app -> l (local); l -> m2, module
// M = {m1,m2}, M the sole root - impact(M)'s row reads {2,1,1,false}
// correctly and {1,0,1,true} under the R_X reading, flipping FullyRemoved).
// §11.3's fixture, internal/collect/testdata/partialmodule, is built to fail
// under the R_X reading and pass under this one, on a disagreement shape
// distinct from the second example above (the only other disagreement one):
// two roots, each owning a different package of the same module, so R_A alone
// never covers the whole module even though nothing is hidden behind a `local`
// boundary. Neither constructed example above is built as a fixture
// (MILESTONE-0008 records both as a follow-up). moduleImpacts' own doc comment
// gives the scoping argument in full.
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

	// beforeModuleCounts is step 9's BEFORE side (§3.5), computed once:
	// `before` does not depend on which root is being cut, so this count is
	// shared across every row rather than rebuilt per root.
	beforeModuleCounts := moduleExternalCounts(before, in.ModuleOf, isExternal)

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

		// Step 9 (§3.5, §13.1 step 9). afterModuleCounts is THIS root's AFTER
		// side, over the `after` just computed above for L_X - not over R_X
		// (moduleImpacts' doc comment gives the scoping argument).
		afterModuleCounts := moduleExternalCounts(after, in.ModuleOf, isExternal)
		modules := moduleImpacts(ra.ReachablePackages, in.ModuleOf, isExternal, beforeModuleCounts, afterModuleCounts)

		r := model.ImpactResult{
			Root:               ra.Module,
			EntryEdgesRemoved:  edges,
			ReachablePackages:  ra.ReachablePackages,
			LostPackages:       lost,
			RetainedByRoot:     ra.RetainedByRoot,
			RetainedViaLocal:   ra.RetainedViaLocal,
			RetainedOrigins:    ra.RetainedOrigins,
			Modules:            modules,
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

	// One pass over `before` fills every target-level quantity. The module
	// count is measured HERE, where `before` lives, rather than in a reporter
	// over collect.Result.Packages: see TargetIdentity.DistinctExternalModules
	// for why those two sets are not interchangeable.
	externalModules := map[model.ModuleID]bool{}
	for p := range before {
		if !isExternal(p) {
			continue
		}
		identity.DistinctExternalPackages++
		// isExternal already established that p has a module and that its
		// class is exactly model.External, so this lookup cannot miss.
		externalModules[in.ModuleOf[p]] = true
		if len(in.Attribution.Owners[p]) >= 2 {
			identity.CoOwnedPackages++
		}
	}
	identity.DistinctExternalModules = len(externalModules)

	identity.AttributionIncomplete = !in.Attribution.Complete
	identity.Checked = in.Attribution.Complete && len(identity.RootsRetainingViaLocal) == 0
	if identity.Checked && !identity.Holds() {
		return nil, model.TargetIdentity{}, fmt.Errorf(
			"internal invariant violated (not a user error): §3.4's target-level identity "+
				"fails where ADR-0004 rule 3 admits it: %d distinct external packages - "+
				"%d lost = %d, against %d packages of ownership cardinality >= 2; "+
				"attribution is complete and every root's S_X^local is empty, "+
				"which is exactly the hypothesis of ADR-0004 Proposition 4",
			identity.DistinctExternalPackages, identity.TotalLostPackages,
			identity.DistinctExternalPackages-identity.TotalLostPackages,
			identity.CoOwnedPackages)
	}
	// §4.8's origins against the sets they are about. After the identity,
	// whose own message says more about an attribution that breaks both.
	if err := in.Attribution.AssertOrigins(); err != nil {
		return nil, model.TargetIdentity{}, err
	}
	return results, identity, nil
}

// moduleExternalCounts counts, for one package set - `before` or one root's
// `after` - how many EXTERNAL packages of each module it contains.
//
// This is the whole of step 9's arithmetic, and the module-accounting trap
// (§11.3, model.ModuleImpact's doc comment) is exactly the difference between
// calling it on `before`/`after` (right, what moduleImpacts does) and calling
// it on R_X (wrong): R_X is one root's frontier-stopping reach, and a module
// can keep packages the target still reaches through a DIFFERENT root, which
// are in `after` and need not be in this root's R_X at all.
func moduleExternalCounts(
	set map[model.PackageID]bool,
	moduleOf map[model.PackageID]model.ModuleID,
	isExternal func(model.PackageID) bool,
) map[model.ModuleID]int {
	out := map[model.ModuleID]int{}
	for p := range set {
		if !isExternal(p) {
			continue
		}
		out[moduleOf[p]]++
	}
	return out
}

// moduleImpacts is §3.5's affected/fully-removed accounting for one root
// (§13.1 step 9): one model.ModuleImpact per external module with at least
// one package in `reachable` (this root's R_X), sorted by module.
//
// R_X decides SCOPE - which modules get a row - and nothing else. Each row's
// PackagesBefore and PackagesAfter come from beforeCounts/afterCounts, which
// moduleExternalCounts computed over the TARGET's before/after (§3.2), not
// over R_X.
//
// §3.5 and §8.1 do not say which modules get a row. This uses the narrowest
// scope that cannot omit a module either derived view would name: the
// external modules with at least one package in R_X. The argument:
//
//   - a module with PackagesLost > 0 has a package in before − after that is
//     external (§3.4's L_X = (before−after) ∩ external), hence in L_X, hence
//     in R_X by ADR-0004 Proposition 2 (L_X ⊆ R_X);
//   - a module with PackagesAfter == 0 and PackagesBefore > 0 has ALL its
//     packages in before − after, so the same argument puts at least one of
//     them - and hence the module - in R_X.
//
// So the two derived views (model.ImpactResult.AffectedModules,
// FullyRemovedModules) are IDENTICAL under this scoping and under the wider
// one - every external module of `before` - and the only thing the choice
// decides is whether a module this root's R_X does not reach at all appears
// as a zero-LOST row (PackagesLost == 0, PackagesBefore == PackagesAfter,
// still possibly > 0 for a module `before` reaches at all - not "all-zero").
// It never does here: testdata/partialmodule pins that corp.example/b is in
// NEITHER view of impact(corp.example/a), rather than appearing as such a
// row.
//
// Scope is built from `reachable` through the SAME fail-closed filter as
// every other module/class lookup in this file (the isExternal closure at
// the top of Impact): only a package that is external with a known
// module is added to scope. In the pipeline this package feeds, `reachable`
// is always R_X, which contains external packages exclusively by
// frontierReach's own contract (internal/reach/owners.go), so the filter
// changes nothing there; it is kept anyway rather than trusting that
// invariant "enforced a package away" - frontierReach's own doc comment's
// phrase for the identical situation on its own entry heads - this
// function's signature accepts a plain []model.PackageID from any
// caller, not only R_X from this package's own producer.
//
// FullyRemoved is `PackagesBefore > 0 && PackagesAfter == 0`, not simply
// `PackagesAfter == 0`. In this package's own pipeline the extra clause never
// fires: every scoped module has a package in R_X, and R_X ⊆ before (R_X's
// walk only follows real graph edges from a head that is itself reachable
// from a target root), so `beforeCounts[m]` is never zero for a scoped module
// here. The clause is written anyway so the claim holds BY CONSTRUCTION
// rather than by trusting that precondition, which this function does not
// itself check: a caller supplying beforeCounts/afterCounts that violate
// `R_X ⊆ before` - unreachable through this package's own producer, but not
// through this function's signature - would otherwise scope a module with
// `PackagesBefore == 0`, and `PackagesAfter == 0` there is vacuously "fully
// removed": a module reported as having lost everything that never had
// anything to lose.
//
// No runtime assertion checks any of this scoping or arithmetic, and that
// absence is deliberate: §3.5 mandates none, unlike §3.4's
// REACH = LOST + SHARED and §8.1's count identity, and one is not added here
// by analogy - that is this step's own decision, recorded so a later reader
// does not add an AssertModules by pattern-matching on the two that exist.
// One premise this scoping leans on IS runtime-checked, just not by this
// function: `L_X ⊆ R_X` (ADR-0004 Proposition 2, used two paragraphs above)
// is exactly what AssertPartition's first branch checks, and Impact calls
// r.Assert() on every row two statements after building Modules - so a
// producer whose L_X escapes R_X fails loudly there before this scoping
// argument could go wrong on it. The relation Σ_M PackagesLost = |L_X| this
// scoping implies is pinned in a test instead, across the whole fixture
// matrix rather than on one graph: internal/collect's
// TestPartitionBalancesOnEveryFixture.
func moduleImpacts(
	reachable []model.PackageID,
	moduleOf map[model.PackageID]model.ModuleID,
	isExternal func(model.PackageID) bool,
	beforeCounts, afterCounts map[model.ModuleID]int,
) []model.ModuleImpact {
	scope := map[model.ModuleID]bool{}
	for _, p := range reachable {
		mid, ok := moduleOf[p]
		if !ok || !isExternal(p) {
			continue
		}
		scope[mid] = true
	}
	mods := make([]model.ModuleID, 0, len(scope))
	for m := range scope {
		mods = append(mods, m)
	}
	model.SortIDs(mods)

	out := make([]model.ModuleImpact, 0, len(mods))
	for _, m := range mods {
		b, a := beforeCounts[m], afterCounts[m]
		out = append(out, model.ModuleImpact{
			Module:         m,
			PackagesBefore: b,
			PackagesAfter:  a,
			PackagesLost:   b - a,
			FullyRemoved:   b > 0 && a == 0,
		})
	}
	return out
}
