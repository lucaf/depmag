package collect

import (
	"fmt"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// WhoReport is a `who` result at the reporting boundary (§6.4, §8.2, §10.3).
//
// Its OwnershipResult is aggregated by underlying package path (§10.3):
// DistinctPackages and each owner's SubjectPackagesReached count packages, not
// variant nodes, and a shortest path names each node by its path.
//
// Its OwnershipResult is never projected. Under --tests=only the subject, its
// owners, the paths, completeness with its boundaries and the removal
// condition all come from G_test: §10.2's `who` bullet computes ownership and
// the removal condition there, "because a test-only route may pass through
// runtime packages and truncating those paths would produce false owners".
// That reason protects WHICH owners appear. It does not reach the counts, and
// projecting a count cannot invent an owner, so the counts are projected: the
// owner's decision, reversing reading A (DEFECTS.md D6, fourth round), which
// projected nothing. The projected counts are carried beside the result in
// Packages and Reached rather than written into it, because
// OwnershipResult.Assert holds of G_test's result and a projected count can
// be zero - on onlysurvive, corp.example/r owns module corp.example/m and
// reaches only its runtime package.
//
// The one other --tests=only addition is the statement §10.2's `who` bullet
// requires: "The result states whether the subject is test-only or also
// present in P_runtime." That is TestOnly.
type WhoReport struct {
	model.OwnershipResult

	// Projected is true under --tests=only, the one mode with a runtime load.
	Projected bool

	// TestOnly, when Projected, is §10.2's statement: the runtime load
	// reaches no package of the subject.
	TestOnly bool

	// Packages are the subject's reported packages, by path: DistinctPackages
	// projected to P_test_only under --tests=only, equal to it otherwise.
	// Reached is each owner's reported count, keyed by root: the subject
	// paths in Packages that owner reaches. Every owner of OwnershipResult has
	// an entry, zero included. Both are intersected with the same set, so no
	// owner's count exceeds len(Packages).
	Packages []model.PackageID
	Reached  map[model.ModuleID]int
}

// Who is WhoReport's ownership result. A subject `who` cannot answer for is
// returned as a *reach.SubjectError carrying the facts a reporter needs to say
// why.
func (r *Result) Who(subject, kind string) (model.OwnershipResult, error) {
	w, err := r.WhoReport(subject, kind)
	return w.OwnershipResult, err
}

// WhoReport computes §8.2's ownership result for one `who` subject (§6.4,
// §13.1 steps 11-13) and reports it (§13.1 step 14).
//
// Unlike steps 5-9 it is not run inside Collect: it depends on a subject, which
// is an argument of one command rather than a fact about the target. It is
// computed from the values Collect already stored - the graph, F0, step 7's
// entry edges and step 6's attribution - and from nothing recomputed beside
// them: owners(p) is read off Attribution, and the walk it uses to find
// unowned paths is step 6's own (reach.Who's comment).
//
// kind is "" to auto-detect the subject's kind, or model.SubjectModule /
// model.SubjectPackage.
func (r *Result) WhoReport(subject, kind string) (WhoReport, error) {
	pathOf := make(map[model.PackageID]string, len(r.Packages))
	for _, p := range r.Packages {
		pathOf[p.ID] = p.Path
	}
	full, err := reach.Who(reach.WhoInput{
		OwnerSetsInput: reach.OwnerSetsInput{
			F0:        r.graph.FirstPartyClosure,
			Edges:     r.graph.Edges,
			ModuleOf:  packageModules(r.Packages),
			Ownership: moduleOwnership(r.Modules),
			Roots:     r.directRoots,
			Seeds:     r.MatchedPackages,
		},
		PathOf:      pathOf,
		Attribution: r.attribution,
		Subject:     subject,
		Kind:        kind,
	})
	if err != nil {
		return WhoReport{}, err
	}
	rep := WhoReport{Projected: r.runtime != nil, TestOnly: r.runtime != nil}
	for _, id := range full.DistinctPackages {
		if r.runtime[pathOf[id]] {
			rep.TestOnly = false
		}
	}
	rep.OwnershipResult, err = aggregateWho(full, pathOf, r.attribution.Owners)
	if err != nil {
		return WhoReport{}, err
	}
	rep.Packages, rep.Reached = projectWho(full, pathOf, r.attribution.Owners, r.runtime)
	return rep, nil
}

// projectWho is the reported package counts of a `who` result (§10.2): the
// subject paths in P_test_only when runtime is P_runtime by path, every
// subject path when it is nil, and per owner the paths of those it reaches.
// A subject is external (reach.Who returns any other as a SubjectError), so a subject path is in
// P_test_only exactly when the runtime load does not reach it.
func projectWho(o model.OwnershipResult, pathOf map[model.PackageID]string,
	owners map[model.PackageID][]model.ModuleID, runtime map[string]bool) ([]model.PackageID, map[model.ModuleID]int) {
	keep := map[model.PackageID]bool{}
	reached := map[model.ModuleID]map[model.PackageID]bool{}
	for _, id := range o.DistinctPackages {
		p := pathOf[id]
		if p == "" {
			p = string(id)
		}
		if runtime != nil && runtime[p] {
			continue
		}
		keep[model.PackageID(p)] = true
		for _, m := range owners[id] {
			if reached[m] == nil {
				reached[m] = map[model.PackageID]bool{}
			}
			reached[m][model.PackageID(p)] = true
		}
	}
	counts := make(map[model.ModuleID]int, len(o.Owners))
	for _, ow := range o.Owners {
		counts[ow.Root] = len(reached[ow.Root])
	}
	return sortedPackages(keep), counts
}

// aggregateWho merges a `who` result's variant nodes by underlying package path
// (§10.3) and asserts the result again. An owner's count is the number of
// subject PATHS any of whose nodes that owner reaches, read off the same
// owners(p) reach.Who read.
func aggregateWho(o model.OwnershipResult, pathOf map[model.PackageID]string,
	owners map[model.PackageID][]model.ModuleID) (model.OwnershipResult, error) {
	path := func(id model.PackageID) model.PackageID {
		if p := pathOf[id]; p != "" {
			return model.PackageID(p)
		}
		return id
	}
	distinct := map[model.PackageID]bool{}
	reached := map[model.ModuleID]map[model.PackageID]bool{}
	for _, id := range o.DistinctPackages {
		p := path(id)
		distinct[p] = true
		for _, m := range owners[id] {
			if reached[m] == nil {
				reached[m] = map[model.PackageID]bool{}
			}
			reached[m][p] = true
		}
	}
	o.DistinctPackages = sortedPackages(distinct)
	for i := range o.Owners {
		ow := &o.Owners[i]
		ow.SubjectPackagesReached = len(reached[ow.Root])
		sp := make([]model.PackageID, len(ow.ShortestPath))
		for j, id := range ow.ShortestPath {
			sp[j] = path(id)
		}
		ow.ShortestPath = sp
	}
	if err := o.Assert(); err != nil {
		return model.OwnershipResult{}, fmt.Errorf("reporting who by package path (§10.3): %w", err)
	}
	return o, nil
}
