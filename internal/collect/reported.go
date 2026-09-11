package collect

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/model"
)

// Reported is what the three screens report, at the reporting boundary of
// §10.2 and §10.3 (§13.1 step 14). Analysis runs on distinct nodes, and
// nothing in it reads this value.
//
// Two operations, and they are different:
//
//   - AGGREGATION (§10.3), in every mode: variants are distinct nodes during
//     analysis, and a reported count or set merges them by underlying package
//     path (model.Package.Path). Every model.PackageID in this value is such
//     a path, not a node ID. The generated test main `p.test` is not a variant
//     of `p` (§8: "a graph node, not a seed") and keeps its own path; it is
//     first-party and in no external set here anyway.
//   - PROJECTION (§10.2), under --tests=only alone: a reported set of external
//     packages is intersected with P_test_only = P_test - P_runtime (§10.1),
//     compared by underlying path. Analysis still ran on G_test.
//
// Neither is applied to Result.MatchedPackages, which §8, §10.2 and §10.3
// exempt from both: it is the result's identity, not a reported measurement.
//
// Module figures are recomputed from the reported package sets rather than
// aggregated from the analysed rows. §3.1: "Module-level figures are
// aggregations over reachable packages, computed after the fact"; §3.5: both
// module quantities "range over L_X"; §8.1: AffectedModules and
// FullyRemovedModules are views derived from per-module package counts. So
// under --tests=only a module's BEFORE, AFTER and LOST count its test-only
// packages alone, and a root whose projected surface is empty has zero
// affected and zero fully removed modules, which §10.2 requires ("still
// listed, sorted last, with zeroes").
//
// What is NOT projected under --tests=only, because §10.2 names no projection
// for it and literal projection would be a choice the specification does not
// make (docs/implementation/DEFECTS.md D6 records these as open):
//
//   - the entry edges of an impact result: §10.2 projects impact's "package
//     and module sets", and an edge set is neither;
//   - RootStillReachable and RootOwnersAfter (§3.3), carried as analysed;
//   - OwnerlessPackages, beside Attribution's Complete and boundaries, which
//     are conditions of the analysis graph;
//   - everything read straight off Result: the stdlib count, the unclassified
//     local modules, the ownership assertions' exclusion figures.
//
// Those are aggregated wherever they are counts or sets of packages.
type Reported struct {
	// Projected is true under --tests=only: the package and module sets below
	// that §10.2 projects are intersected with P_test_only.
	Projected bool

	// AnalysedExternalPackages are the external packages of Reachable(T, G),
	// aggregated by path and never projected; AnalysedExternalModules are
	// their modules. What a diagnostic reports as "checked".
	AnalysedExternalPackages []model.PackageID
	AnalysedExternalModules  []model.ModuleID

	// ExternalPackages is AnalysedExternalPackages projected: under
	// --tests=only exactly P_test_only, otherwise equal to it.
	// ExternalModules are its modules (§3.1).
	ExternalPackages []model.PackageID
	ExternalModules  []model.ModuleID

	// OwnerlessPackages is Attribution.OwnerlessPackages aggregated by path,
	// not projected.
	OwnerlessPackages []model.PackageID

	// Owners is owners(p) (§4.8) by underlying path: the union of the owner
	// sets of every node with that path.
	Owners map[model.PackageID][]model.ModuleID

	// ModuleOf maps an underlying path to its module. Every variant of a
	// package belongs to that package's module.
	ModuleOf map[model.PackageID]model.ModuleID

	// Impact is one reported impact result per direct root, in Result.Impact
	// order. Its package sets are aggregated and, under --tests=only,
	// projected; its entry edges are aggregated by path pair; its Modules are
	// recomputed from the reported sets. Every element has passed Assert.
	Impact []model.ImpactResult
}

// Reported exposes the reporting view (§10.2, §10.3) Collect computed.
func (r *Result) Reported() Reported { return r.reported }

// InRuntimeSurface reports, under --tests=only, whether the target reaches the
// package at this underlying path without its tests: whether the path is in
// P_runtime (§10.1). ok is false in every other mode, where no runtime load
// was taken.
func (r *Result) InRuntimeSurface(path model.PackageID) (in, ok bool) {
	if r.runtime == nil {
		return false, false
	}
	return r.runtime[string(path)], true
}

// runtimeSurface is P_runtime (§10.1) by underlying path: the external packages
// the same target reaches in G_runtime.
//
// It is taken from a SECOND load, `--tests=exclude` over the same patterns and
// the same context, and not derived from the -test load. §10.3: "Reconciling a
// runtime load and a test-aware load may be possible from a single -test load
// plus ForTest classification. That optimization is adopted only after fixture
// equivalence with two separate loads is proven." That equivalence is not
// proven here, so the two loads are taken.
//
// The runtime result is exactly what --tests=exclude analyses, classification
// included, so "external" means what it means on that screen.
func runtimeSurface(opt Options, ctx buildctx.Context) (map[string]bool, error) {
	ro := opt
	ro.Flags.Tests = "exclude"
	rt, err := Collect(ro)
	if err != nil {
		return nil, fmt.Errorf("--tests=only reports the surface this target reaches only "+
			"because tests are enabled, which needs the same target loaded without its "+
			"tests, and that load failed: %w", err)
	}
	a, b := rt.Context, ctx
	a.Tests, b.Tests = "", ""
	if !reflect.DeepEqual(a, b) {
		return nil, fmt.Errorf("internal invariant violated (not a user error): the runtime "+
			"load resolved a different build context from the test-aware load, %+v against %+v", a, b)
	}
	pathOf := make(map[model.PackageID]string, len(rt.Packages))
	for _, p := range rt.Packages {
		pathOf[p.ID] = p.Path
	}
	out := map[string]bool{}
	for id := range rt.attribution.Owners {
		out[pathOf[id]] = true
	}
	for _, id := range rt.attribution.OwnerlessPackages {
		out[pathOf[id]] = true
	}
	return out, nil
}

// reportingView computes Reported from a finished analysis. runtime is
// P_runtime by path under --tests=only and nil otherwise.
func reportingView(res *Result, runtime map[string]bool) (Reported, error) {
	pathOf := make(map[model.PackageID]model.PackageID, len(res.Packages))
	moduleOf := map[model.PackageID]model.ModuleID{}
	for _, p := range res.Packages {
		path := model.PackageID(p.Path)
		pathOf[p.ID] = path
		if p.Module == "" {
			continue
		}
		if m, ok := moduleOf[path]; ok && m != p.Module {
			return Reported{}, fmt.Errorf("internal invariant violated (not a user error): "+
				"package path %s belongs to both %s and %s", path, m, p.Module)
		}
		moduleOf[path] = p.Module
	}

	projected := runtime != nil
	aggregate := func(ids []model.PackageID) []model.PackageID {
		return aggregateIDs(ids, pathOf)
	}

	out := Reported{Projected: projected, ModuleOf: moduleOf, Owners: map[model.PackageID][]model.ModuleID{}}

	// The external packages of Reachable(T, G) are exactly the owned ones and
	// the ownerless ones (§4.8: every reachable external package either has
	// an owner or is ownerless). Under --tests=only that is P_test.
	var analysed []model.PackageID
	owners := map[model.PackageID]map[model.ModuleID]bool{}
	for id, os := range res.attribution.Owners {
		analysed = append(analysed, id)
		p := pathOf[id]
		if owners[p] == nil {
			owners[p] = map[model.ModuleID]bool{}
		}
		for _, o := range os {
			owners[p][o] = true
		}
	}
	for p, set := range owners {
		out.Owners[p] = sortedModules(set)
	}
	analysed = append(analysed, res.attribution.OwnerlessPackages...)

	out.AnalysedExternalPackages = aggregate(analysed)
	out.AnalysedExternalModules = modulesOf(out.AnalysedExternalPackages, moduleOf)

	// P_test_only = P_test − P_runtime (§10.1), by underlying path, and the
	// projection is an intersection with it (§10.2) - written as one, so a
	// set that is not external surface cannot pass through unchanged.
	var testOnly map[string]bool
	if projected {
		testOnly = map[string]bool{}
		for _, p := range out.AnalysedExternalPackages {
			if !runtime[string(p)] {
				testOnly[string(p)] = true
			}
		}
	}
	project := func(paths []model.PackageID) []model.PackageID {
		if !projected {
			return paths
		}
		return projectPaths(paths, testOnly)
	}
	reportSet := func(ids []model.PackageID) []model.PackageID { return project(aggregate(ids)) }

	out.ExternalPackages = project(out.AnalysedExternalPackages)
	out.ExternalModules = modulesOf(out.ExternalPackages, moduleOf)
	out.OwnerlessPackages = aggregate(res.attribution.OwnerlessPackages)

	beforeByModule := map[model.ModuleID]int{}
	for _, p := range out.ExternalPackages {
		beforeByModule[moduleOf[p]]++
	}

	lostBy := map[model.PackageID]model.ModuleID{}
	for _, im := range res.impact {
		r := model.ImpactResult{
			Root:               im.Root,
			EntryEdgesRemoved:  aggregateEdges(im.EntryEdgesRemoved, pathOf),
			ReachablePackages:  reportSet(im.ReachablePackages),
			LostPackages:       reportSet(im.LostPackages),
			RetainedByRoot:     reportSet(im.RetainedByRoot),
			RetainedViaLocal:   reportSet(im.RetainedViaLocal),
			RootStillReachable: im.RootStillReachable,
			RootOwnersAfter:    im.RootOwnersAfter,
		}
		r.Modules = moduleRows(r.ReachablePackages, r.LostPackages, beforeByModule, moduleOf)

		// The partition survives projection (§10.2: "intersecting a partition
		// with a fixed set yields a partition of the intersection"). It
		// survives aggregation only while no package path has one variant
		// lost and another retained, and the specification does not say which
		// such a path would be. Checked, rather than assumed, so that case
		// fails loudly instead of printing an unbalanced row.
		if err := r.Assert(); err != nil {
			return Reported{}, fmt.Errorf("reporting by package path (§10.3): %w; "+
				"a package path with one test variant lost and another retained has no "+
				"reported status the specification defines", err)
		}
		// §3.4's per-root LOST disjointness, on the reported sets, for the
		// same reason: the surface screen states it.
		for _, p := range r.LostPackages {
			if other, dup := lostBy[p]; dup {
				return Reported{}, fmt.Errorf("reporting by package path (§10.3): %s is "+
					"lost under both %s and %s; per-root LOST sets are disjoint on nodes "+
					"(§3.4), and a path whose variants are lost under different roots has "+
					"no reported owner the specification defines", p, other, r.Root)
			}
			lostBy[p] = r.Root
		}
		out.Impact = append(out.Impact, r)
	}
	return out, nil
}

// aggregateIDs is §10.3's merge: node IDs to their underlying package paths,
// deduplicated and sorted.
func aggregateIDs(ids []model.PackageID, pathOf map[model.PackageID]model.PackageID) []model.PackageID {
	set := make(map[model.PackageID]bool, len(ids))
	for _, id := range ids {
		p, ok := pathOf[id]
		if !ok {
			p = id
		}
		set[p] = true
	}
	return sortedPackages(set)
}

// projectPaths is §10.2's projection of a set, already aggregated by path:
// its intersection with P_test_only.
func projectPaths(paths []model.PackageID, testOnly map[string]bool) []model.PackageID {
	out := make([]model.PackageID, 0, len(paths))
	for _, p := range paths {
		if testOnly[string(p)] {
			out = append(out, p)
		}
	}
	return out
}

// aggregateEdges merges edges by the underlying paths of both ends.
func aggregateEdges(edges []model.Edge, pathOf map[model.PackageID]model.PackageID) []model.Edge {
	seen := map[model.Edge]bool{}
	var out []model.Edge
	for _, e := range edges {
		a := model.Edge{From: pathOf[e.From], To: pathOf[e.To]}
		if a.From == "" {
			a.From = e.From
		}
		if a.To == "" {
			a.To = e.To
		}
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	return out
}

// moduleRows is §3.5's accounting recomputed over reported package sets: one
// row per module with a package in reached, BEFORE from the reported external
// surface, LOST from lost, AFTER as their difference. AFTER is exact because
// lost is a subset of reached and reached of the surface, which the partition
// assertion in the caller checks for the reported sets.
func moduleRows(reached, lost []model.PackageID, before map[model.ModuleID]int,
	moduleOf map[model.PackageID]model.ModuleID) []model.ModuleImpact {
	scope := map[model.ModuleID]bool{}
	for _, p := range reached {
		scope[moduleOf[p]] = true
	}
	lostBy := map[model.ModuleID]int{}
	for _, p := range lost {
		lostBy[moduleOf[p]]++
	}
	out := make([]model.ModuleImpact, 0, len(scope))
	for _, m := range sortedModules(scope) {
		b, l := before[m], lostBy[m]
		out = append(out, model.ModuleImpact{
			Module: m, PackagesBefore: b, PackagesAfter: b - l, PackagesLost: l,
			FullyRemoved: b > 0 && b == l,
		})
	}
	return out
}

func modulesOf(paths []model.PackageID, moduleOf map[model.PackageID]model.ModuleID) []model.ModuleID {
	set := map[model.ModuleID]bool{}
	for _, p := range paths {
		set[moduleOf[p]] = true
	}
	return sortedModules(set)
}

func sortedPackages(set map[model.PackageID]bool) []model.PackageID {
	out := make([]model.PackageID, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	model.SortIDs(out)
	return out
}

func sortedModules(set map[model.ModuleID]bool) []model.ModuleID {
	out := make([]model.ModuleID, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	model.SortIDs(out)
	return out
}
