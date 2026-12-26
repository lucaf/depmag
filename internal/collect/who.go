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
// owners, the paths, completeness with its boundaries and origins, and the
// removal condition all come from G_test: §10.2's `who` bullet computes ownership
// and the removal condition there, "because a test-only route may pass through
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

	// Rows is `who --packages`' detail (§6.4, ADR-0007): one row per path of
	// Packages, in the same order, each naming owners(p), the union of
	// Attribution.Owners over the subject's variants with that path, in root
	// order. An ownerless path has a row with no owners. Under --tests=only
	// the rows are projected with Packages and the owner sets are not.
	//
	// projectWho builds Rows, Packages and Reached in one pass over the same
	// variants and the same owner map, so two identities hold by
	// construction and are not checked at run time: there is a row for every
	// path of Packages and no other (ADR-0007 A1), and the rows naming an
	// owner number exactly its Reached count (A2). Neither proves an owner
	// is assigned to the right row. CheckRows checks the one property that
	// reads an independent source, completeness (A3). WhoReport does not call
	// it: the terminal `who --packages` screen does, before it prints, and
	// nothing else - not plain `who`, not `--json` with or without
	// --packages, not Who - so no answer without the detail gains a failure.
	Rows []PackageOwners

	// Paths is `who --all-paths`' every path per owner, keyed by root, nil
	// without the flag (§6.4). Each is printed by package path, the paths of
	// one owner that print alike are listed once, and each owner's are in
	// §8.4's order. Carried beside the result, as Packages and Reached are:
	// they are not projected under --tests=only (§10.2), and OwnershipResult,
	// every field of which keeps its value without the flag, is not touched.
	Paths map[model.ModuleID][][]model.PackageID
}

// PackageOwners is one row of `who --packages`: a package path and its
// owners(p) (§4.8), empty for an ownerless package.
type PackageOwners struct {
	Package model.PackageID
	Owners  []model.ModuleID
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
	return r.whoReport(subject, kind, false)
}

// WhoReportAllPaths is WhoReport with `--all-paths` (§6.4): the same report,
// field for field, with Paths, every path per owner, computed in full before
// it returns. Without the flag no path is enumerated.
func (r *Result) WhoReportAllPaths(subject, kind string) (WhoReport, error) {
	return r.whoReport(subject, kind, true)
}

func (r *Result) whoReport(subject, kind string, allPaths bool) (WhoReport, error) {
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
	rep.Packages, rep.Reached, rep.Rows = projectWho(full, pathOf, r.attribution.Owners, r.runtime)
	if allPaths {
		routes, err := reach.AllPaths(in, full)
		if err != nil {
			return WhoReport{}, err
		}
		if rep.Paths, err = reportPaths(rep.OwnershipResult, routes, pathOf); err != nil {
			return WhoReport{}, err
		}
	}
	return rep, nil
}

// projectWho is the reported package counts of a `who` result (§10.2): the
// subject paths in P_test_only when runtime is P_runtime by path, every
// subject path when it is nil, and per owner the paths of those it reaches.
// A subject is external (reach.Who returns any other as a SubjectError), so a subject path is in
// P_test_only exactly when the runtime load does not reach it.
//
// The rows are the same reading turned around: per reported path, the owners
// that reach it. They are keyed by path, never looked up by it - a test
// variant's owners are under its bracketed ID, so a lookup by path string
// would read an owned path as ownerless.
func projectWho(o model.OwnershipResult, pathOf map[model.PackageID]string,
	owners map[model.PackageID][]model.ModuleID, runtime map[string]bool,
) ([]model.PackageID, map[model.ModuleID]int, []PackageOwners) {
	keep := map[model.PackageID]bool{}
	reached := map[model.ModuleID]map[model.PackageID]bool{}
	rowOwners := map[model.PackageID]map[model.ModuleID]bool{}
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
			if rowOwners[model.PackageID(p)] == nil {
				rowOwners[model.PackageID(p)] = map[model.ModuleID]bool{}
			}
			rowOwners[model.PackageID(p)][m] = true
		}
	}
	counts := make(map[model.ModuleID]int, len(o.Owners))
	for _, ow := range o.Owners {
		counts[ow.Root] = len(reached[ow.Root])
	}
	packages := sortedPackages(keep)
	rows := make([]PackageOwners, len(packages))
	for i, p := range packages {
		ms := make([]model.ModuleID, 0, len(rowOwners[p]))
		for m := range rowOwners[p] {
			ms = append(ms, m)
		}
		model.SortIDs(ms)
		rows[i] = PackageOwners{Package: p, Owners: ms}
	}
	return packages, counts, rows
}

// CheckRows is ADR-0007's A3: a row with no owner is a path to the subject
// that no direct root controls, so the subject's removal condition cannot be
// complete. Complete is reach.Who's, computed from the walks that leave F0
// other than through an entry edge, or begin outside it, while the rows read
// the owner sets built from the entry edges, so this is the one row property
// with a second source. The converse does not hold - §4.8's "Too narrow" subject is owned
// on every row and still incomplete - and is not checked.
//
// It is evaluated for the terminal `who --packages` screen only, the one
// output that prints the rows (report.WhoPackages), by the owner's scope
// decision of 2026-10-31. A failure is an internal error, as Assert's are.
func (rep WhoReport) CheckRows() error {
	if !rep.Complete {
		return nil
	}
	for _, row := range rep.Rows {
		if len(row.Owners) == 0 {
			return fmt.Errorf("internal invariant violated (not a user error): who %s lists %s "+
				"as ownerless, but every path to the subject is root-owned", rep.Subject, row.Package)
		}
	}
	return nil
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
	o.UnownedPathOrigins = originsByPath(o.UnownedPathOrigins, path)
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
