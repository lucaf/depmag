package collect

import (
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
func (r *Result) Who(subject, kind string) (model.OwnershipResult, error) {
	pathOf := make(map[model.PackageID]string, len(r.Packages))
	for _, p := range r.Packages {
		pathOf[p.ID] = p.Path
	}
	return reach.Who(reach.WhoInput{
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
}
