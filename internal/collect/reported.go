package collect

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// Reported is what the three screens report, at the reporting boundary of
// §10.2 and §10.3 (§13.1 step 14). Nothing in the analysis reads it.
//
// Two operations, and they are different:
//
//   - AGGREGATION (§10.3), in every mode. Variants are distinct nodes during
//     analysis; a reported count or set is over underlying package paths
//     (model.Package.Path), and every model.PackageID in this value is such a
//     path. It is not the image of each per-variant set. A path is reachable
//     iff some variant of it is: §3.2 defines `after` as a reachability set,
//     so a path is in `after` iff some variant is, and LOST = before − after
//     at path level holds the paths whose EVERY variant is lost ("retained
//     wins", the owner's ruling R1 on §10.3). The §3.4 partition and per-root
//     LOST disjointness then hold by construction - a path lost under two
//     roots would put a variant in both node-level L sets, against
//     Proposition 1 - and both are asserted. The generated test main `p.test`
//     is not a variant of `p` (§8: "a graph node, not a seed") and keeps its
//     own path. §10.2: "Merging happens at the reporting boundary and nowhere
//     earlier", so Result.Counts and the exclusion figures are merged here
//     too (reportingView): build() leaves Counts to it, and classification
//     keys its exclusion sets by node until ownership's ReportByPath.
//   - PROJECTION (§10.2), under --tests=only alone. "Projection is applied to
//     reported sets only": the surface bullet intersects REACH, LOST and the
//     retained sets with P_test_only, and the impact bullet projects "the
//     reported package and module sets". Here that is R_X, L_X, S_X^root,
//     S_X^local, the header's external packages and modules, the ownerless
//     packages, the local boundaries on the paths to them, and the origins
//     (§4.8) of the paths to those packages and to each S_X^local. Module rows are
//     recomputed from the projected package sets: they are views of them
//     (§8.1: "Views are derived, never stored in parallel"; §3.1). So is the
//     totals cross-check's list of roots retaining through no other direct
//     root, read off the reported S_X^local. So are RootStillReachable and
//     RootOwnersAfter (§3.3), computed over the projected `after` with owners
//     by path: RootOwnersAfter is a module set the impact bullet projects, and
//     §3.3 requires the fact to be reported without fixing its basis. That is
//     the owner's choice, reversing an earlier decision whose grounds - that
//     `after` is not projected - were false, since the module rows already
//     read the projected `after` (DEFECTS.md D6).
//
// OWNERSHIP BY PATH (§4.8 read with R1). owners(p) of a path is the union over
// its variants, so a path is ownerless iff NO variant of it has an owner, and
// ownership_complete - §4.8's "∀ reachable external p : owners(p) ≠ ∅" - is
// evaluated per path on the same quantity. A package reachable both through a
// root and through F0 → L → E has an owner (§4.8, "Too narrow"), whichever
// variant the root reaches.
//
// Not projected:
//
//   - ownership_complete, a yes/no over reachable external packages, not a
//     reported set.
//   - the direct roots: §10.2's surface bullet lists every root of
//     F0(G_test), "a root whose projected surface is empty" included.
//   - entry edges: neither a package set nor a module set of §8.1.
//   - `who`'s owners, paths, completeness and removal condition (§10.2's `who`
//     bullet). Its package counts are projected, in WhoReport.
//   - the stdlib count, a collection-level count, and the unclassified local
//     modules, a classification list. No specification text classifies them;
//     leaving them unprojected rests on the owner's ruling, below the
//     specification (DEFECTS.md D6).
//   - the ownership assertions' exclusion figures (§4.6). Projection would
//     zero them on every target: P_test_only holds external packages
//     (§10.1) and an excluded package's final class is first-party (§4.6,
//     third clause of excluded_by_rule). Not projecting them is the owner's
//     stated exception, below the specification.
//
// Result.MatchedPackages goes through neither operation: §8, §10.2 and §10.3
// exempt it.
type Reported struct {
	// Projected is true under --tests=only.
	Projected bool

	// AnalysedExternalPackages are the external packages of Reachable(T, G)
	// by underlying path, never projected (under --tests=only: P_test);
	// AnalysedExternalModules are their modules. What a diagnostic reports as
	// "checked".
	AnalysedExternalPackages []model.PackageID
	AnalysedExternalModules  []model.ModuleID

	// ExternalPackages is AnalysedExternalPackages projected: P_test_only
	// under --tests=only, equal to it otherwise. ExternalModules are its
	// modules (§3.1).
	ExternalPackages []model.PackageID
	ExternalModules  []model.ModuleID

	// Complete is ownership_complete (§4.8) evaluated per path: every
	// reachable external path has an owner. Never projected. It can be true
	// where Attribution.Complete is false, when a package's only ownerless
	// variant has a sibling variant a root owns (testdata/ownedvariant).
	Complete bool

	// OwnerlessPackages are the reachable external paths with no owner, none
	// of whose variants has one, projected; UnresolvedLocalBoundaries are the
	// `local` modules that are origins of paths to those packages (§4.8), the
	// same list as Attribution's on a load with no test variant.
	OwnerlessPackages         []model.PackageID
	UnresolvedLocalBoundaries []model.ModuleID

	// OwnerlessOrigins are the origins of the paths to OwnerlessPackages
	// (§4.8), a package named by its path. AnalysedOwnerlessOrigins are those
	// of the paths to every ownerless package of the target, before the
	// projection: what §4.8's display rules choose a screen's words by, and
	// never what it names. The two are equal outside --tests=only.
	OwnerlessOrigins         []model.Origin
	AnalysedOwnerlessOrigins []model.Origin

	// Owners is owners(p) (§4.8) by underlying path: the union of the owner
	// sets of every node with that path.
	Owners map[model.PackageID][]model.ModuleID

	// ModuleOf maps an underlying path to its module. Every variant of a
	// package belongs to that package's module.
	ModuleOf map[model.PackageID]model.ModuleID

	// Impact is one reported impact result per direct root, in Result.Impact
	// order, built at path level as described above. Every element has
	// passed Assert.
	Impact []model.ImpactResult

	// Identity is §3.4's target-level identity and §4.8's guard on it, over
	// the reported sets: the cross-check a screen describes. Its
	// RootsRetainingViaLocal are the roots whose reported S_X^local is
	// non-empty, so the list and the table beside it are read off the same
	// sets; Result.TargetIdentity is the node-level check the analysis
	// asserts, which can name a root the reported table shows retaining
	// through another root (testdata/localvariant). Where Checked is true
	// the identity was asserted here and holds.
	Identity model.TargetIdentity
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

// collectWithoutTests is the second collection --tests=only takes; a test
// replaces it to give that collection a result of its own.
var collectWithoutTests func(opt Options) (*Result, error)

func init() {
	collectWithoutTests = func(opt Options) (*Result, error) { return collect(opt, true) }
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
// The second load is a whole collection, so each check of the first is made
// in it too, §9.4's cache stop after its listing included, and an error met
// in it is reported through this load's own diagnostic. One check it leaves
// out: §9.4's check of every listed package, which the caller makes once over
// the records of both listings, returned here as listed (ADR-0013).
func runtimeSurface(opt Options, ctx buildctx.Context) (surface map[string]bool, listed []listedPackage, err error) {
	ro := opt
	ro.Flags.Tests = "exclude"
	rt, err := collectWithoutTests(ro)
	if err != nil {
		return nil, nil, fmt.Errorf("--tests=only reports the surface this target reaches only "+
			"because tests are enabled, which needs the same target loaded without its "+
			"tests, and that load failed: %w", err)
	}
	a, b := rt.Context, ctx
	a.Tests, b.Tests = "", ""
	if !reflect.DeepEqual(a, b) {
		// A file changed between the two loads reaches this (DEFECTS.md D67).
		return nil, nil, contextChanged(b, a)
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
	return out, rt.listed, nil
}

// reportingView computes Reported from a finished analysis, and records
// P_test_only on res for Result.Who. runtime is P_runtime by path under
// --tests=only and nil otherwise.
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
			return Reported{}, fmt.Errorf("package path %s belongs to both %s and %s. DepMag "+
				"reports packages by path and cannot represent one path in two modules, so this "+
				"is a layout DepMag's reporting cannot represent, and there is no result. For the "+
				"tests of a package p the Go command generates packages with the paths %q and %q, "+
				"and another package whose import path is p_test or p.test, from a directory or "+
				"a module of that name, can have the same path", path, m, p.Module, "p_test", "p.test")
		}
		moduleOf[path] = p.Module
	}
	paths := func(ids []model.PackageID) map[model.PackageID]bool {
		out := make(map[model.PackageID]bool, len(ids))
		for _, id := range ids {
			if p, ok := pathOf[id]; ok {
				out[p] = true
			} else {
				out[id] = true
			}
		}
		return out
	}

	out := Reported{Projected: runtime != nil, ModuleOf: moduleOf,
		Owners: map[model.PackageID][]model.ModuleID{}}

	// Result.Counts and the exclusion figures are reported counts, merged by
	// path here and nowhere earlier (§10.2, §10.3). The generated test main
	// `p.test` counts under its own path.
	all, std, withModule := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range res.Packages {
		all[p.Path] = true
		switch {
		case p.Standard:
			std[p.Path] = true
		case p.Module != "":
			withModule[p.Path] = true
		}
	}
	res.Counts = model.Counts{Packages: len(all), ModulePackages: len(withModule),
		Modules: len(res.Modules), StandardPackages: len(std)}
	if res.Classification != nil {
		res.Classification.ReportByPath(func(id model.PackageID) model.PackageID {
			if p, ok := pathOf[id]; ok {
				return p
			}
			return id
		})
	}

	// The external packages of Reachable(T, G) are exactly the owned ones and
	// the ownerless ones (§4.8). Under --tests=only that is P_test.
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
	before := paths(analysed)

	// P_test_only = P_test − P_runtime (§10.1), by path. The projection is an
	// intersection with it (§10.2), written as one, so that a set which is
	// not external surface cannot pass through unchanged.
	keep := func(p model.PackageID) bool { return true }
	if out.Projected {
		testOnly := map[string]bool{}
		for p := range before {
			if !runtime[string(p)] {
				testOnly[string(p)] = true
			}
		}
		keep = func(p model.PackageID) bool { return testOnly[string(p)] }
	}
	project := func(set map[model.PackageID]bool) []model.PackageID {
		var out []model.PackageID
		for p := range set {
			if keep(p) {
				out = append(out, p)
			}
		}
		model.SortIDs(out)
		return out
	}

	out.AnalysedExternalPackages = sortedPackages(before)
	out.AnalysedExternalModules = modulesOf(out.AnalysedExternalPackages, moduleOf)
	out.ExternalPackages = project(before)
	out.ExternalModules = modulesOf(out.ExternalPackages, moduleOf)

	// Ownerless by path: a path is ownerless iff no variant of it has an
	// owner, since its owner set is the union over its variants (§4.8, R1).
	// Completeness is evaluated on the same quantity, over every reachable
	// external path, and is not projected; the boundaries are the `local`
	// origins of the paths to the reported ownerless packages.
	ownerless := map[model.PackageID]bool{}
	for p := range before {
		if len(out.Owners[p]) == 0 {
			ownerless[p] = true
		}
	}
	out.Complete = len(ownerless) == 0
	out.OwnerlessPackages = project(ownerless)
	var nodes, reported []model.PackageID
	for _, id := range res.attribution.OwnerlessPackages {
		if p := pathOf[id]; ownerless[p] {
			nodes = append(nodes, id)
			if keep(p) {
				reported = append(reported, id)
			}
		}
	}
	in := reach.OwnerSetsInput{
		F0:        res.graph.FirstPartyClosure,
		Edges:     res.graph.Edges,
		ModuleOf:  packageModules(res.Packages),
		Ownership: moduleOwnership(res.Modules),
		Roots:     res.directRoots,
		Seeds:     res.MatchedPackages,
	}
	out.UnresolvedLocalBoundaries = reach.LocalBoundariesReaching(in, reported)
	// §4.8: the origins reported for a package path are those of the unowned
	// paths to any of its variants, so each query is over nodes and only its
	// answer is by path.
	finder := reach.NewOrigins(in)
	origins := func(ids []model.PackageID) []model.Origin {
		return originsByPath(finder.Reaching(ids), func(id model.PackageID) model.PackageID {
			return pathOf[id]
		})
	}
	out.OwnerlessOrigins = origins(reported)
	out.AnalysedOwnerlessOrigins = origins(nodes)

	beforeByModule := countByModule(project(before), moduleOf)
	lostBy := map[model.PackageID]model.ModuleID{}
	localBy := map[model.PackageID]model.ModuleID{}
	for _, im := range res.impact {
		// after at path level (§3.2 and ruling R1): a path survives the cut
		// iff some variant of it does. The external nodes of `after` are
		// those of `before` less L_X, since L_X = (before − after) ∩ external.
		lostNode := make(map[model.PackageID]bool, len(im.LostPackages))
		for _, id := range im.LostPackages {
			lostNode[id] = true
		}
		after := map[model.PackageID]bool{}
		for _, id := range analysed {
			if !lostNode[id] {
				after[pathOf[id]] = true
			}
		}
		lost, reached := map[model.PackageID]bool{}, paths(im.ReachablePackages)
		for p := range before {
			if !after[p] {
				lost[p] = true
			}
		}
		// S_X = R_X ∩ after, split on the owner sets (§4.8) by path: retained
		// through another root when some other root owns a variant of it.
		byRoot, viaLocal := map[model.PackageID]bool{}, map[model.PackageID]bool{}
		for p := range reached {
			if !after[p] {
				continue
			}
			other := false
			for _, o := range out.Owners[p] {
				if o != im.Root {
					other = true
				}
			}
			if other {
				byRoot[p] = true
			} else {
				viaLocal[p] = true
			}
		}

		// §3.3's two facts over the reported `after` - projected under
		// --tests=only - with owners by path. RootOwnersAfter can be empty
		// while RootStillReachable is true: X can survive along a path no root
		// controls (testdata/onlylocal).
		stillReachable, ownersAfter := false, map[model.ModuleID]bool{}
		for p := range after {
			if !keep(p) || moduleOf[p] != im.Root {
				continue
			}
			stillReachable = true
			for _, o := range out.Owners[p] {
				if o != im.Root {
					ownersAfter[o] = true
				}
			}
		}

		r := model.ImpactResult{
			Root:               im.Root,
			EntryEdgesRemoved:  aggregateEdges(im.EntryEdgesRemoved, pathOf),
			ReachablePackages:  project(reached),
			LostPackages:       project(lost),
			RetainedByRoot:     project(byRoot),
			RetainedViaLocal:   project(viaLocal),
			RootStillReachable: stillReachable,
			RootOwnersAfter:    sortedModules(ownersAfter),
		}
		var retained []model.PackageID
		for _, id := range analysed {
			if p := pathOf[id]; viaLocal[p] && keep(p) {
				retained = append(retained, id)
			}
		}
		r.RetainedOrigins = origins(retained)
		r.Modules = moduleRows(r.ReachablePackages, beforeByModule,
			countByModule(project(after), moduleOf), moduleOf)

		// By construction these hold (R1); asserted so that a later change
		// that breaks the construction fails instead of printing a row that
		// does not balance.
		if err := r.Assert(); err != nil {
			return Reported{}, fmt.Errorf("internal invariant violated (not a user error): "+
				"reporting by package path (§10.3): %w", err)
		}
		for _, set := range []struct {
			ps   []model.PackageID
			seen map[model.PackageID]model.ModuleID
			what string
		}{{r.LostPackages, lostBy, "lost"}, {r.RetainedViaLocal, localBy, "retained through no other direct root"}} {
			for _, p := range set.ps {
				if other, dup := set.seen[p]; dup {
					return Reported{}, fmt.Errorf("internal invariant violated (not a user "+
						"error): reported package %s is %s under both %s and %s", p, set.what, other, r.Root)
				}
				set.seen[p] = r.Root
			}
		}
		out.Impact = append(out.Impact, r)
	}

	// §3.4's identity over the reported sets, under §4.8's guard: attribution
	// complete per path (a yes/no, not projected) and every reported S_X^local
	// empty.
	// On a path it holds pointwise, as on nodes: under the guard a path with
	// one owner is lost with that owner, and a path with two survives either
	// cut through the other owner's variant.
	id := &out.Identity
	id.AttributionIncomplete = !out.Complete
	for _, r := range out.Impact {
		id.TotalLostPackages += len(r.LostPackages)
		if len(r.RetainedViaLocal) > 0 {
			id.RootsRetainingViaLocal = append(id.RootsRetainingViaLocal, r.Root)
		}
	}
	id.DistinctExternalPackages = len(out.ExternalPackages)
	id.DistinctExternalModules = len(out.ExternalModules)
	for _, p := range out.ExternalPackages {
		if len(out.Owners[p]) >= 2 {
			id.CoOwnedPackages++
		}
	}
	id.Checked = out.Complete && len(id.RootsRetainingViaLocal) == 0
	if id.Checked && !id.Holds() {
		return Reported{}, fmt.Errorf("internal invariant violated (not a user error): §3.4's "+
			"identity fails on the reported sets where §4.8's guard admits it: %d packages - %d "+
			"lost, against %d with two or more owners", id.DistinctExternalPackages,
			id.TotalLostPackages, id.CoOwnedPackages)
	}

	// §4.8's origins against the reported sets, after the identity as in
	// reach.Impact, whose check is on the analysis' own.
	reportedAttribution := model.Attribution{
		OwnerlessPackages:         out.OwnerlessPackages,
		UnresolvedLocalBoundaries: out.UnresolvedLocalBoundaries,
		OwnerlessOrigins:          out.OwnerlessOrigins,
	}
	for _, r := range out.Impact {
		reportedAttribution.Roots = append(reportedAttribution.Roots, model.RootAttribution{
			Module: r.Root, RetainedViaLocal: r.RetainedViaLocal, RetainedOrigins: r.RetainedOrigins,
		})
	}
	err := reportedAttribution.AssertOrigins()
	if err == nil {
		err = model.CheckOrigins("the origins of the paths to every ownerless package",
			out.AnalysedOwnerlessOrigins, out.Complete)
	}
	if err != nil {
		return Reported{}, fmt.Errorf("reporting by package path (§10.3): %w", err)
	}
	return out, nil
}

// originsByPath names each origin that is a package by its path (§10.3), in
// §8.4's order and each once.
func originsByPath(origins []model.Origin, path func(model.PackageID) model.PackageID) []model.Origin {
	out := make([]model.Origin, 0, len(origins))
	for _, o := range origins {
		if o.Kind != model.OriginLocal {
			if p := path(model.PackageID(o.Path)); p != "" {
				o.Path = string(p)
			}
		}
		out = append(out, o)
	}
	return model.SortedOrigins(out)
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

// moduleRows is §3.5's accounting over reported package sets: one row per
// module with a package in reached, BEFORE and AFTER counted over the
// reported `before` and `after`, never over R_X (the trap
// internal/reach.moduleImpacts' comment describes).
func moduleRows(reached []model.PackageID, before, after map[model.ModuleID]int,
	moduleOf map[model.PackageID]model.ModuleID) []model.ModuleImpact {
	scope := map[model.ModuleID]bool{}
	for _, p := range reached {
		scope[moduleOf[p]] = true
	}
	out := make([]model.ModuleImpact, 0, len(scope))
	for _, m := range sortedModules(scope) {
		b, a := before[m], after[m]
		out = append(out, model.ModuleImpact{
			Module: m, PackagesBefore: b, PackagesAfter: a, PackagesLost: b - a,
			FullyRemoved: b > 0 && a == 0,
		})
	}
	return out
}

func countByModule(ps []model.PackageID, moduleOf map[model.PackageID]model.ModuleID) map[model.ModuleID]int {
	out := map[model.ModuleID]int{}
	for _, p := range ps {
		out[moduleOf[p]]++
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
