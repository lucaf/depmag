package collect

import (
	"fmt"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// WhoReport is a `who` result at the reporting boundary (§6.4, §8.2, §10.2,
// §10.3).
//
// Its OwnershipResult is aggregated by underlying package path (§10.3):
// DistinctPackages and each owner's SubjectPackagesReached count packages, not
// variant nodes, and a shortest path names each node by its path.
//
// Under --tests=only it is also projected, by the owner's ruling R3: the
// subject's reachable-package count is a reported set, and the only exemption
// §8 states is matched_packages. DistinctPackages are then the subject's
// packages in P_test_only, and the owners, their counts and their paths are
// those of these packages - the module set and counts derived from the
// projected package set (R4). Each owner is read off owners(p) as analysed in
// G_test, which §10.2 requires "because a test-only route may pass through
// runtime packages". Complete and UnresolvedBoundaries are not projected: they
// are a yes/no about every path to the whole subject and the modules that
// answer it (R4; docs/implementation/DEFECTS.md D6 records the question this
// leaves). A subject with no test-only package has an empty result.
type WhoReport struct {
	model.OwnershipResult

	// Projected is true under --tests=only.
	Projected bool

	// TestOnly, when Projected, is §10.2's statement: the runtime load
	// reaches no package of the subject.
	TestOnly bool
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
	in := reach.WhoInput{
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
	}
	full, err := reach.Who(in)
	if err != nil {
		return WhoReport{}, err
	}
	if r.runtime == nil {
		o, err := aggregateWho(full, pathOf, r.attribution.Owners, false)
		return WhoReport{OwnershipResult: o}, err
	}

	rep := WhoReport{Projected: true, TestOnly: true}
	for _, id := range full.DistinctPackages {
		if r.runtime[pathOf[id]] {
			rep.TestOnly = false
		}
	}
	in.Restrict = func(id model.PackageID) bool { return r.testOnly[pathOf[id]] }
	o, err := reach.Who(in)
	if err != nil {
		return WhoReport{}, err
	}
	rep.OwnershipResult, err = aggregateWho(o, pathOf, r.attribution.Owners, true)
	return rep, err
}

// aggregateWho merges a `who` result's variant nodes by underlying package path
// (§10.3) and asserts the result again. An owner's count is the number of
// subject PATHS any of whose nodes that owner reaches, read off the same
// owners(p) reach.Who read. allowEmpty admits the empty result of a projected
// subject with no test-only package, which Assert would reject.
func aggregateWho(o model.OwnershipResult, pathOf map[model.PackageID]string,
	owners map[model.PackageID][]model.ModuleID, allowEmpty bool) (model.OwnershipResult, error) {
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
	if allowEmpty && len(o.DistinctPackages) == 0 {
		return o, nil
	}
	if err := o.Assert(); err != nil {
		return model.OwnershipResult{}, fmt.Errorf("reporting who by package path (§10.3): %w", err)
	}
	return o, nil
}
