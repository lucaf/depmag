package reach

import (
	"sort"

	"github.com/lucaf/depmag/internal/model"
)

// OwnerSetsInput is what §13.1 step 6 needs, and nothing more - plain values,
// for the same reason Input and RootsInput are: the semantics are about F0,
// the package graph, ownership classes and the entry edges step 7 already
// stored, not about how collect.Result happens to hold them.
type OwnerSetsInput struct {
	// F0 is the target's first-party closure (§2.4), as FirstPartyClosure
	// returned it. It is a stop set here, not an admission predicate: R_X's
	// walk refuses to expand a package in F0 (ADR-0004 rule 1).
	F0 map[model.PackageID]bool

	// Edges is the package import graph, exactly as Input.Edges and
	// RootsInput.Edges. Each adjacency list is assumed duplicate-free, the
	// precondition internal/collect's build() enforces; nothing here
	// deduplicates defensively. A duplicated adjacency entry would not change
	// any set this function returns - every set is built as a map - but it
	// would already have turned E_X into a multiset one step earlier
	// (DEFECTS.md D11 instance 1).
	Edges map[model.PackageID][]model.PackageID

	// ModuleOf maps a package to the module that owns it. A package absent
	// from this map owns no module - the standard library, or the synthetic
	// command-line-arguments package - and so has no ownership class (§2.3):
	// it is never external, never `local`, and never in F0.
	ModuleOf map[model.PackageID]model.ModuleID

	// Ownership is the class classification decided for each module (§4.3),
	// read after classification completes.
	Ownership map[model.ModuleID]model.OwnershipClass

	// Roots are the direct roots with their entry edges (§2.5, §2.6), as
	// DirectRoots returned them. R_X's walk starts at the HEADS of these
	// edges (model.Edge.To), and the edges themselves are what post-removal
	// reachability cuts (§3.2). They are taken from step 7's stored result
	// rather than recomputed here: §2.6 requires entry edges to be stored
	// explicitly, "not recomputed implicitly", precisely so two consumers
	// cannot disagree about what X's frontier is.
	//
	// At most one entry per module, which DirectRoots guarantees by keying
	// its own accumulation on the module. Two entries for one module would
	// not be rejected here: the second's R_X silently replaces the first's,
	// and packages reachable only from the first root's entry edges are then
	// reported OWNERLESS while having an entry edge - a wrong answer that
	// collect.go's non-empty-R_X guard does not catch, since both entries
	// still have a non-empty set. Same class as MILESTONE-0005 follow-up 5,
	// and stated rather than defended against for the same reason
	// RootsInput.Edges' duplicate-free precondition is.
	Roots []model.DirectRoot

	// Seeds is T, the target roots of §3.2 - the target's matched packages
	// (ADR-0004 rule 4), the same value FirstPartyClosure was seeded with.
	// Both `before` and each `after` are computed from it.
	//
	// It is NOT the same set as F0's members: §2.4 admits a seed to F0 only
	// if it is itself first-party, so F0 ∩ T is a proper subset of T whenever
	// a matched package owns no module (ADR-0003 rule 8). Seeding the
	// reachability below from F0 instead would silently analyse a smaller
	// graph than the one §3.2 names.
	//
	// Never empty in a successful collection (§8: MatchedPackages is never
	// empty, an invariant collect.Collect enforces). Empty Seeds beside a
	// non-empty Roots would make `before` empty and Complete true vacuously,
	// which is a wrong answer rather than an error; unreachable through
	// Collect, stated here for a future direct caller.
	Seeds []model.PackageID
}

// OwnerSets computes §13.1 step 6: the owner set R_X of every direct root,
// the attribution-completeness condition of §4.8, and the retained-by-root /
// retained-via-local split of S_X.
//
//	R_X       = external packages reached from X's entry edges by a walk
//	            that does not expand any package in F0, before removal (§3.4)
//	owners(p) = { X : p ∈ R_X }                                       (§4.8)
//	ownership_complete ⟺ ∀ reachable external p : owners(p) ≠ ∅       (§4.8)
//	S_X       = R_X ∩ after                                           (§3.4)
//	S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )                               (§4.8)
//	S_X^local = S_X \ S_X^root                                        (§4.8)
//
// and, for the ownerless packages and for each S_X^local, the origins of the
// unowned paths to them (§4.8).
//
// Two rules of ADR-0004 (Accepted) decide the two ways this is easy to write
// wrongly, and they are separate rules because each fails on its own graph:
//
// Rule 1 is frontierReach below. Under plain reachability a package can be
// reached from A's entry edges by a path that re-enters F0 and leaves again
// through B's, so it counts as owned by A while being lost with B, and §3.4's
// target-level identity fails with attribution reported complete
// (testdata/reentry under ./cmd/direct is that graph).
//
// Rule 2 is that S_X^root is intersected with the OWNER SETS R_Y, never with
// a second, plain reachability computation from ⋃_{Y≠X} E_Y. §3.2 uses the
// word "Reachable" for plain graph reachability and §4.8 reuses it, so the
// mixed reading - rule 1 here, plain reachability there - is the one a
// careful implementer arrives at by default, and it is wrong:
// testdata/mixedreading is ADR-0004's Alternative B, where the plain reading
// puts corp.example/p in S_A^root and labels it *retained through another
// root* when the only surviving path to it leaves F0 through an unresolved
// `local` module. There is no reachability call in this function's S-split at
// all; the formula is written on R_Y so the wrong version is hard to write by
// accident.
//
// What this function does NOT compute is step 8: no L_X, no
// REACH/LOST/SHARED, and no evaluation of §3.4's target-level identity -
// which §4.8 gates on Attribution.Complete AND on every RetainedViaLocal
// being empty, both of which this function returns for that later step to
// gate on - nor step 9's module-level accounting. Step 9 is not built on
// step 8's L_X either, despite following it in §13.1's order: it is an
// aggregation over before/after package sets and over R_X (this function's
// own output), and never reads the LostPackages slice. That is about value
// flow, not meaning: `packages lost from M` is L_X grouped by module, which
// is what makes the two module quantities external-only (PENDING-DECISIONS
// O3); PackagesBefore and PackagesAfter are not themselves L_X. ADR-0004's
// "rather than definitions on L_X" is deliberately not quoted here - O3 and
// DEFECTS.md D13 record that phrase as a false premise. It does compute
// post-removal reachability, because S_X is defined on it (§3.4) and there
// is no other way to know whether a
// package X reaches survives X's own removal; it computes nothing else from
// it.
func OwnerSets(in OwnerSetsInput) model.Attribution {
	// Fail-CLOSED on the condition, the shape FirstPartyClosure's admission
	// and DirectRoots' head test both use: a package is external only when
	// its module's class is EXACTLY model.External. An unrecognised or
	// missing class is not external, and so is walked through without being
	// recorded as surface - never recorded as surface it is not.
	isLocal, isExternal := classTests(in)

	// R_X, one frontier-stopping walk per root, from that root's own entry
	// edge heads.
	reached := make(map[model.ModuleID]map[model.PackageID]bool, len(in.Roots))
	for _, r := range in.Roots {
		heads := make([]model.PackageID, 0, len(r.EntryEdges))
		for _, e := range r.EntryEdges {
			heads = append(heads, e.To)
		}
		reached[r.Module] = frontierReach(heads, in.Edges, in.F0, isExternal)
	}

	// owners(p). Built from the R_X sets and from nothing else, so that
	// "p has an owner" and "p ∈ some R_X" cannot drift apart.
	owners := map[model.PackageID][]model.ModuleID{}
	for _, r := range in.Roots {
		for p := range reached[r.Module] {
			owners[p] = append(owners[p], r.Module)
		}
	}
	for p := range owners {
		model.SortIDs(owners[p])
	}

	// before = Reachable(T, G) (§3.2). Completeness is quantified over the
	// external packages of THIS set, not over every external package the
	// collection carries: an external package no path from a target root
	// reaches is not this target's surface, and calling it ownerless would
	// report incomplete attribution for a package that is not attributable
	// because it is not there.
	//
	// Uncut, and it makes no difference to the answer: computing `before`
	// over the graph with EVERY root's entry edges removed yields the same
	// ownerless set and the same Complete on any input whose F0 is
	// FirstPartyClosure's output. Let p be ownerless and take any path to it
	// from a seed. Two cases, and neither needs an entry edge:
	//
	//   - no vertex of the path is in F0. Every entry edge has its tail in
	//     F0, so the path uses none.
	//   - some vertex is. Let (u -> v) be the LAST edge with u ∈ F0. v is not
	//     external: were it, (u -> v) would be an entry edge into module(v),
	//     and the walk from v - which never returns to F0, by the choice of
	//     the last crossing - is exactly a walk of frontierReach, so p would
	//     be in R_module(v) and would have an owner. So (u -> v) is no entry
	//     edge, nor is anything after it. Before it, u is reachable from a
	//     seed by a path lying wholly inside F0 (that is what
	//     FirstPartyClosure's output means), and no F0 member is external, so
	//     that prefix carries no entry edge either.
	//
	// Only "not external" is needed of v, which the definition of an entry
	// edge gives outright. v need not be `local`: it can be a standard-library
	// package (§4.8, ADR-0016). Conversely a package that DOES need an
	// entry edge is owned by the module at its last crossing,
	// so it is not ownerless either way.
	//
	// Measured as well as argued: zero differences over 40,000 random graphs
	// whose F0 and roots were derived by FirstPartyClosure and DirectRoots,
	// and independent review reported zero over every 4-package digraph under
	// every class assignment and seed set - 20.6 million inputs, of which
	// roughly 940,000 are cases where the cut does shrink `before`.
	//
	// Round-4 review reported this as a surviving mutation with a
	// counterexample; it separates the two only with F0 = {app, f} declared
	// beside Seeds = {app}, where f is in F0 without being first-party-
	// reachable from any seed. That is an F0 this package's own field
	// documentation excludes. Recorded because "no test catches it" is true
	// and is not a coverage gap: no test CAN, on a legal input.
	//
	// Corollary for step 8: no ownerless EXTERNAL package lies in
	// `before \ after`, so edge removal never moves a package into or out of
	// the ownerless set. Stated on external packages deliberately - the
	// difference routinely contains first-party and `local` packages that
	// have no owner, since owners(p) is built from the R_X sets and those
	// record external packages only, and review measured 161,280 such cases
	// in the sweep above against zero external ones. §3.4 restricts L_X to
	// external packages for the same reason.
	before := reachableFrom(in.Seeds, in.Edges, nil)

	var ownerless []model.PackageID
	for p := range before {
		if isExternal(p) && len(owners[p]) == 0 {
			ownerless = append(ownerless, p)
		}
	}
	model.SortIDs(ownerless)

	out := model.Attribution{
		Roots:                     make([]model.RootAttribution, 0, len(in.Roots)),
		Owners:                    owners,
		Complete:                  len(ownerless) == 0,
		OwnerlessPackages:         ownerless,
		UnresolvedLocalBoundaries: unresolvedBoundaries(in, frontierExits(in, isLocal, isExternal), isExternal, ownerless),
	}
	origins := NewOrigins(in)
	out.OwnerlessOrigins = origins.Reaching(ownerless)

	for _, r := range in.Roots {
		rx := reached[r.Module]

		// S_X = R_X ∩ after, with `after` the reachability that remains once
		// exactly this root's entry edges are cut (§3.2) - only its entry
		// edges, never its packages: deleting the module's nodes answers a
		// different and much stronger counterfactual (§3.2's worked case).
		after := reachableFrom(in.Seeds, in.Edges, edgeSet(r.EntryEdges))

		// One ordered source for all three sets: R_X sorted once, and the
		// split walked over that list rather than over the map. The two
		// halves are then sorted BY CONSTRUCTION, which is why no sort call
		// follows them. Building them from `range rx` and sorting afterwards
		// gives the same answer, but its sort is a knob whose removal a test
		// can only catch on the runs where map iteration happens to come out
		// unsorted - measured by review at 267 failures in 300 runs, i.e. a
		// contract pinned by luck. Deriving the order instead of restoring it
		// leaves nothing to pin. Named reachedList rather than reached: the
		// per-root owner-set map declared above the loop is `reached`, and it
		// is read two statements up as `rx := reached[r.Module]`; two names
		// for two kinds of thing in one block is a trap for the next edit.
		reachedList := sortedKeys(rx)

		var byRoot, viaLocal []model.PackageID
		for _, p := range reachedList {
			if !after[p] {
				continue // lost with X; step 8's L_X, not step 6's business
			}
			if ownedByAnother(owners[p], r.Module) {
				byRoot = append(byRoot, p)
			} else {
				viaLocal = append(viaLocal, p)
			}
		}

		out.Roots = append(out.Roots, model.RootAttribution{
			Module:            r.Module,
			ReachablePackages: reachedList,
			RetainedByRoot:    byRoot,
			RetainedViaLocal:  viaLocal,
			RetainedOrigins:   origins.Reaching(viaLocal),
		})
	}
	sort.Slice(out.Roots, func(i, j int) bool { return out.Roots[i].Module < out.Roots[j].Module })
	return out
}

// ownedByAnother reports whether some root OTHER than self owns p - that is,
// whether p ∈ ⋃_{Y ≠ X} R_Y (§4.8).
//
// Written as a membership test over owners(p) rather than by building the
// union set per root, which would be the same answer computed len(Roots)
// times.
func ownedByAnother(owners []model.ModuleID, self model.ModuleID) bool {
	for _, o := range owners {
		if o != self {
			return true
		}
	}
	return false
}

// frontierReach is ADR-0004 rule 1's walk: from heads, following import
// edges, refusing to expand any package in f0, returning the EXTERNAL
// packages it reached.
//
// Three separate behaviours, and each is load-bearing:
//
//   - a package in F0 is neither recorded nor followed. It is first-party,
//     so it is not external surface, and the walk has arrived back at the
//     frontier: what lies beyond it belongs to whichever root crosses there
//     (§3.4). This is what makes per-root owner sets attribute a package to
//     the root that actually crosses the frontier to it.
//   - a package OUTSIDE F0 is expanded whatever its class - `local`,
//     first-party or moduleless alike. The rule is about F0 membership, not
//     about first-party-ness: a first-party package outside F0 is not part of
//     the region the target controls (§2.4), and halting at it would leave
//     genuinely attributable surface with no owner (ADR-0004's Alternative C,
//     measured on testdata/reentry under ./cmd/reentry, where it invents two
//     ownerless packages on a graph with no `local` module at all).
//   - only external packages are RECORDED. R_X is a set of external
//     packages; the `local` and first-party packages the walk passes through
//     are routes, not surface (§3.4, §5.1).
//
// A head that is itself in f0 is skipped rather than expanded. No entry edge
// has such a head - §2.6 requires an external one, and external is mutually
// exclusive with the first-party membership F0 requires - so this is
// unreachable through OwnerSets today; it keeps the traversal's own
// invariant true for any future direct caller rather than trusting one
// enforced a package away.
func frontierReach(
	heads []model.PackageID,
	edges map[model.PackageID][]model.PackageID,
	f0 map[model.PackageID]bool,
	isExternal func(model.PackageID) bool,
) map[model.PackageID]bool {
	seen := make(map[model.PackageID]bool, len(heads))
	out := map[model.PackageID]bool{}
	var stack []model.PackageID

	push := func(id model.PackageID) {
		if f0[id] || seen[id] {
			return
		}
		seen[id] = true
		if isExternal(id) {
			out[id] = true
		}
		stack = append(stack, id)
	}

	for _, h := range heads {
		push(h)
	}
	for len(stack) > 0 {
		n := len(stack) - 1
		id := stack[n]
		stack = stack[:n]
		for _, next := range edges[id] {
			push(next)
		}
	}
	return out
}

// reachableFrom is plain graph reachability from seeds, with the edges in cut
// removed - §3.2's Reachable, in the sense §3.2 uses the word.
//
// It is deliberately a different function from frontierReach, not a flag on
// one: the two senses of "reachable" in this specification are what ADR-0004
// rules 1 and 2 exist to keep apart, and one function with a boolean would
// put both a call site away from each other.
//
// A seed is reachable from itself, including a seed with no outgoing edge and
// a seed absent from the graph's adjacency map altogether.
func reachableFrom(
	seeds []model.PackageID,
	edges map[model.PackageID][]model.PackageID,
	cut map[model.Edge]bool,
) map[model.PackageID]bool {
	seen := make(map[model.PackageID]bool, len(seeds))
	var stack []model.PackageID
	for _, s := range seeds {
		if seen[s] {
			continue
		}
		seen[s] = true
		stack = append(stack, s)
	}
	for len(stack) > 0 {
		n := len(stack) - 1
		id := stack[n]
		stack = stack[:n]
		for _, next := range edges[id] {
			if cut[model.Edge{From: id, To: next}] || seen[next] {
				continue
			}
			seen[next] = true
			stack = append(stack, next)
		}
	}
	return seen
}

// unresolvedBoundaries names the `local` modules §4.8 reports as unresolved:
// those that are the origin of a path to an ownerless package.
//
// A candidate is a module owning the head of an edge that leaves F0 into
// `local` code - (u -> v) with u ∈ F0 and v `local`. It is reported only when
// a frontier-stopping walk from v reaches an ownerless external package.
// Both halves are §4.8's:
//
//   - the F0 tail is what makes it an ORIGIN rather than an ordinary `local`
//     module. An L that is reached from an external package or from a
//     standard-library one, and from no F0 member, never becomes a candidate
//     here.
//   - the ownerless requirement is what makes it UNRESOLVED. A boundary all of
//     whose surface is also root-owned is not listed - which is why this list
//     can be empty while a RetainedViaLocal set is not (testdata/localboundary
//     is exactly that graph, and §4.8's Rules state the two conditions are
//     related but distinct).
//
// The walk is frontier-stopping for the same reason R_X's is, and it is
// exactly the right one: after the last crossing out of F0 a path never
// returns to F0, so the suffix from the crossing's head to p is precisely a
// walk of this shape, and conversely any such walk splices onto a
// first-party-only prefix to F0's tail (ADR-0004 Lemma 2) to give a real path.
// So the list is sound and complete OF `local` ORIGINS, and only of them.
//
// One direction relates this list to Complete, and only one: when attribution
// is complete the list is empty. The CONVERSE IS FALSE, and no caller may read
// an empty list as "attribution is complete". An ownerless package's origins
// can all be of another kind (ADR-0016): a standard-library package that F0
// imports, or a matched package that owns no module. Collect reaches both, on
// a target whose standard library imports external code, as an -overlay in
// GOFLAGS can make it. Origins.Reaching below names every kind.
func unresolvedBoundaries(
	in OwnerSetsInput,
	exits frontierExit,
	isExternal func(model.PackageID) bool,
	ownerless []model.PackageID,
) []model.ModuleID {
	if len(ownerless) == 0 {
		return nil
	}
	return boundariesReaching(in, isExternal, exits.local, ownerless)
}

// LocalBoundariesReaching names the `local` modules through which some path
// leaves F0 without crossing an entry edge and reaches a package of targets,
// sorted. With targets = Attribution.OwnerlessPackages it is exactly
// Attribution.UnresolvedLocalBoundaries (§4.8). internal/collect's reporting
// view calls it with the ownerless packages it REPORTS, so that under
// --tests=only the boundaries listed are the `local` origins of the projected
// ownerless set's paths (§10.2) - the module set derived from that package set.
func LocalBoundariesReaching(in OwnerSetsInput, targets []model.PackageID) []model.ModuleID {
	if len(targets) == 0 {
		return nil
	}
	isLocal, isExternal := classTests(in)
	return boundariesReaching(in, isExternal, frontierExits(in, isLocal, isExternal).local, targets)
}

// classTests are the two class tests this file's walks use, fail-closed: a
// package has a class only when its module's class is exactly that one.
func classTests(in OwnerSetsInput) (isLocal, isExternal func(model.PackageID) bool) {
	has := func(want model.OwnershipClass) func(model.PackageID) bool {
		return func(id model.PackageID) bool {
			mid, ok := in.ModuleOf[id]
			return ok && in.Ownership[mid] == want
		}
	}
	return has(model.Local), has(model.External)
}

// frontierExit is where a walk can leave F0 WITHOUT crossing an entry edge, or
// begin outside it: exactly where a path no direct root controls has its
// origin (§4.8).
type frontierExit struct {
	// local groups by module the `local` heads of edges (u -> v) with u ∈ F0.
	local map[model.ModuleID][]model.PackageID
	// imported are the other heads of such edges that are neither in F0 nor
	// external. Each owns no module; one that reaches an external package is a
	// standard-library package.
	imported []model.PackageID
	// matched are the seeds outside F0. Each owns no module, since a matched
	// package that owns one is first-party (§4.3.1) and so in F0.
	matched []model.PackageID
}

// frontierExits finds them. A package can be both imported and matched, and
// the two are kept apart because the user ends them differently.
//
// "Each owns no module" is true of what Collect produces and is not assumed: a
// module in ModuleOf with no class puts its package in imported, and
// Origins.Reaching gives it no kind.
//
// Shared by step 6 and `who` so the two cannot disagree about what an origin
// IS. What they quantify over differs, and deliberately: step 6 asks which
// exits reach an OWNERLESS package, or one a root retains, `who` which reach
// the SUBJECT.
func frontierExits(
	in OwnerSetsInput,
	isLocal func(model.PackageID) bool,
	isExternal func(model.PackageID) bool,
) frontierExit {
	out := frontierExit{local: map[model.ModuleID][]model.PackageID{}}
	for u, member := range in.F0 {
		// Read the VALUE, not merely key presence, exactly as DirectRoots
		// does: a caller that wrote f0[p] = false to mean "not in F0" rather
		// than deleting the key must not make p a boundary tail here.
		if !member {
			continue
		}
		for _, v := range in.Edges[u] {
			switch {
			case isLocal(v):
				mid := in.ModuleOf[v]
				out.local[mid] = append(out.local[mid], v)
			case in.F0[v] || isExternal(v):
				// Still inside F0, or an entry edge (§2.6): a root controls it.
			default:
				out.imported = append(out.imported, v)
			}
		}
	}
	for _, s := range in.Seeds {
		if !in.F0[s] {
			out.matched = append(out.matched, s)
		}
	}
	return out
}

// Origins finds the origins (§4.8) of the unowned paths to packages of one
// target. NewOrigins builds what every query shares, on the first that has a
// package to ask about.
type Origins struct {
	in    OwnerSetsInput
	exits *frontierExit
	rev   map[model.PackageID][]model.PackageID
}

// NewOrigins returns the finder for in's target.
func NewOrigins(in OwnerSetsInput) *Origins { return &Origins{in: in} }

// Reaching is every origin of an unowned path to a package of targets, in
// §8.4's order and each once, at NODE identity: Path of an OriginMatched or
// OriginStandard entry is a package ID, which the reporting boundary turns
// into a package path (§10.3). An exit of neither a `local` module nor no
// module has an empty Kind (model.Origin).
//
// One backward walk from targets, never entering F0, meets every exit from
// which a path reaches them without returning to F0, which is what makes the
// exit the path's origin. A package that has an owner can have origins too.
func (o *Origins) Reaching(targets []model.PackageID) []model.Origin {
	if len(targets) == 0 {
		return nil
	}
	if o.exits == nil {
		isLocal, isExternal := classTests(o.in)
		exits := frontierExits(o.in, isLocal, isExternal)
		o.exits, o.rev = &exits, importersOutside(o.in.Edges, o.in.F0)
	}
	reaches := make(map[model.PackageID]bool, len(targets))
	var stack []model.PackageID
	push := func(id model.PackageID) {
		if !o.in.F0[id] && !reaches[id] {
			reaches[id] = true
			stack = append(stack, id)
		}
	}
	for _, p := range targets {
		push(p)
	}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, from := range o.rev[id] {
			push(from)
		}
	}

	var out []model.Origin
	for mid, heads := range o.exits.local {
		for _, h := range heads {
			if reaches[h] {
				out = append(out, model.Origin{Kind: model.OriginLocal, Path: string(mid)})
				break
			}
		}
	}
	add := func(kind model.OriginKind, ids []model.PackageID) {
		for _, id := range ids {
			if !reaches[id] {
				continue
			}
			k := kind
			if _, owned := o.in.ModuleOf[id]; owned {
				k = "" // of no kind: the run stops on it (model.CheckOrigins)
			}
			out = append(out, model.Origin{Kind: k, Path: string(id)})
		}
	}
	add(model.OriginStandard, o.exits.imported)
	add(model.OriginMatched, o.exits.matched)
	return model.SortedOrigins(out)
}

// importersOutside maps each package outside F0 to its importers outside F0.
func importersOutside(edges map[model.PackageID][]model.PackageID,
	f0 map[model.PackageID]bool) map[model.PackageID][]model.PackageID {
	rev := map[model.PackageID][]model.PackageID{}
	for from, tos := range edges {
		if f0[from] {
			continue
		}
		for _, to := range tos {
			if !f0[to] {
				rev[to] = append(rev[to], from)
			}
		}
	}
	return rev
}

// boundariesReaching names the modules of `local` whose frontier-stopping walk
// reaches at least one package of targets, sorted. The walk is the one R_X
// uses, for the reason unresolvedBoundaries gives: after the last crossing out
// of F0 a path never returns to it, so the suffix from the boundary head is
// exactly a walk of this shape.
//
// Kept beside Origins.Reaching, which finds the same modules by a walk the
// other way: the run asserts that the two agree (§4.8).
func boundariesReaching(
	in OwnerSetsInput,
	isExternal func(model.PackageID) bool,
	local map[model.ModuleID][]model.PackageID,
	targets []model.PackageID,
) []model.ModuleID {
	var out []model.ModuleID
	for mid, hs := range local {
		walk := frontierReach(hs, in.Edges, in.F0, isExternal)
		for _, p := range targets {
			if walk[p] {
				out = append(out, mid)
				break
			}
		}
	}
	model.SortIDs(out)
	return out
}

// sortedKeys is the deterministic list form of a package set. Nothing in
// §3.4 or §4.8 orders R_X; the sort is this package's contract with its
// callers, since a map-keyed computation with no sort would make output order
// an accident of Go's map iteration and canonical output (§8) cannot depend
// on that.
func sortedKeys(set map[model.PackageID]bool) []model.PackageID {
	out := make([]model.PackageID, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	model.SortIDs(out)
	return out
}

// edgeSet is E_X as a membership test, for reachableFrom's cut.
func edgeSet(edges []model.Edge) map[model.Edge]bool {
	out := make(map[model.Edge]bool, len(edges))
	for _, e := range edges {
		out[e] = true
	}
	return out
}
