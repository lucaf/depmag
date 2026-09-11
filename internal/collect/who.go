package collect

import (
	"fmt"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// Who computes §8.2's ownership result for one `who` subject (§6.4, §13.1
// steps 11-13).
//
// Unlike steps 5-9 it is not run inside Collect: it depends on a subject, which
// is an argument of one command rather than a fact about the target. It is
// computed from the values Collect already stored - the graph, F0, step 7's
// entry edges and step 6's attribution - and from nothing recomputed beside
// them: owners(p) is read off Attribution, and the walk it uses to find
// unowned paths is step 6's own (reach.Who's comment).
//
// kind is "" to auto-detect the subject's kind, or model.SubjectModule /
// model.SubjectPackage. A subject `who` cannot answer for is returned as a
// *reach.SubjectError carrying the facts a reporter needs to say why.
//
// The result is REPORTED, so its counts and sets are aggregated by underlying
// package path (§10.3): DistinctPackages and each owner's
// SubjectPackagesReached count packages, not variant nodes, and a shortest
// path names each node by its path. Ownership itself was computed on the
// distinct nodes of the analysis graph. Nothing is projected under
// --tests=only: §10.2 computes ownership and the removal condition in G_test,
// and asks instead that the result say whether the subject is test-only
// (InRuntimeSurface).
func (r *Result) Who(subject, kind string) (model.OwnershipResult, error) {
	pathOf := make(map[model.PackageID]string, len(r.Packages))
	for _, p := range r.Packages {
		pathOf[p.ID] = p.Path
	}
	o, err := reach.Who(reach.WhoInput{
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
		return o, err
	}
	return aggregateWho(o, pathOf, r.attribution.Owners)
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
