// Package reach implements the graph-reachability algorithms of spec
// §2.4-§3.7: the first-party closure, direct-root/entry-edge derivation, owner
// sets and edge-removal impact (§13.1 steps 5, 7, 6 and 8), and - in a later
// implementation step (§13.1 step 9: the affected/fully-removed module
// accounting over impact) - the analysis that is computed relative to them.
//
// Three traversals live here, and ADR-0004 exists because the specification
// uses one word for two of them. reachableFrom is plain graph reachability
// (§3.2's Reachable, optionally with a set of edges cut). frontierReach,
// which computes R_X, walks the whole graph but refuses to expand any package
// in F0 - a STOP SET (§3.4, ADR-0004 rule 1). FirstPartyClosure is neither:
// it follows first-party -> first-party edges only, an ADMISSION PREDICATE
// (§2.4), so it never leaves the region it is computing. owners.go says at
// each call site which of the three it means and why.
//
// It is separate from internal/collect, whose own package doc states two
// things: it "builds a canonical, target-scoped package graph", and it "is
// the only place that sees machine-local paths" (§9.4). Reachability is a
// pure function of the already-canonical model that collect's first job
// already produced - the package import graph and the ownership classes
// classification already decided - and touches no machine-local state at
// all, so it is neither of the two things collect's doc says collect is for.
// Growing collect.go (461 lines before this package existed) with steps 6-9
// as well would pile a third, unrelated concern onto a file that already
// carries two.
package reach

import (
	"sort"

	"github.com/lucaf/depmag/internal/model"
)

// Input is what the first-party closure needs, and nothing more: plain
// values rather than collect.Result, so the algorithm can be exercised on a
// constructed graph exactly as internal/ownership's Classify is (its own
// Input is plain values for the identical reason - the semantics are about
// sets of packages, modules and edges, not about how the Go command reported
// them).
type Input struct {
	// Edges is the package import graph: package -> imported packages
	// present in this target's closure (model.Graph.Edges).
	Edges map[model.PackageID][]model.PackageID

	// ModuleOf maps a package to the module that owns it. A package absent
	// from this map owns no module - the standard library, or the synthetic
	// command-line-arguments package - and therefore has no ownership class.
	// It can still be a seed of the TARGET's matched set (§4.3.1 keeps a
	// no-module package among otherwise-valid matched packages), but it can
	// never be inside F0 (ADR-0003 rule 8: "fmt owns no module and receives
	// no ownership class, so it cannot be inside a first-party closure").
	ModuleOf map[model.PackageID]model.ModuleID

	// Ownership is the class classification decided for each module (§4.3).
	// F0 must be computed after classification completes (spec §13.1 step 5
	// runs immediately after step 4a) - it needs every module's FINAL
	// Ownership, not its default, since an assertion can move a module INTO
	// first-party (a local module promoted, or a versioned module promoted
	// per §4.3's private-proxy case). Nothing moves a module OUT of
	// first-party once classification decided it that way by default: only a
	// target-owning module defaults to first-party (§4.3's `target >
	// replace-local > version > workspace-member` order), and asserting a
	// target-owning module external is rejected outright, exit 2 (ADR-0002's
	// transition table; internal/ownership/classify.go's
	// FindingTargetOwningExternal). So the ordering this field's timing
	// depends on is one-directional: a module can gain first-party status
	// between the default and the final answer, never lose one it already
	// had by default.
	Ownership map[model.ModuleID]model.OwnershipClass

	// Seeds is the target's matched packages (§2.4) - collect.Result's
	// MatchedPackages, unchanged. Keyed at variant identity: "app/a" and
	// "app/a [app/a.test]" are distinct entries, and the bracketed display
	// form is never parsed (§10.3).
	Seeds []model.PackageID
}

// FirstPartyClosure computes F0 (§2.4):
//
//	F0 = packages reachable from the target
//	     following first-party -> first-party import edges only
//
// Seeded by in.Seeds, the target's matched packages (ADR-0003) - never by
// "every first-party package" and never by "the target's module". Both of
// those widen F0 and move the frontier outward (§2.5), producing roots whose
// LOST sets overlap and falsifying §3.4's identity.
//
// A seed enters F0 only if it is ITSELF first-party. A seed that owns no
// module is dropped rather than being admitted into the initial state: the
// classic way to write this wrong is `f0 := set(seeds)` as the traversal's
// starting point, which silently carries a moduleless seed like `fmt` (in a
// target such as `fmt ./cmd/v`) into F0 alongside the genuinely first-party
// ones. §2.4 alone is silent on this; ADR-0003 rule 8 is the deciding text.
//
// The rule is stated FAIL-CLOSED, not as a list of exclusions: a package is
// admitted only when its module's Ownership is EXACTLY model.FirstParty.
// Anything else stops traversal at that edge - external, local, a module
// present in ModuleOf but absent from in.Ownership (an unclassified or
// unknown module - possible only if a caller builds Input inconsistently,
// since every module collect.Collect passes in has been classified), and a
// package absent from ModuleOf entirely (no module at all). Naming three
// stop conditions instead of one admission condition invites an
// implementation to write the two known negatives (external, local) and
// silently admit a module whose class is anything else, including the zero
// value - which is exactly backwards for the safe direction §4.1 requires:
// over-reporting third-party surface is a nuisance, under-reporting it is a
// defect, so an UNRECOGNISED class must never be treated as first-party by
// default.
//
// This function does not assume, and no caller may assume, that a path from
// a seed to an external package crosses out of F0 exactly once. An external
// module importing first-party code is not exotic (spec §2.5's own worked
// example: target -> X -> F -> Y -> Z) - but that abstract example is NOT
// itself a counterexample to "exactly once": there, F is not first-party-
// reachable and so is never admitted to F0, and the path target -> X -> F ->
// Y -> Z crosses out of F0 exactly once, at X, precisely as §2.5 says.
//
// The real counterexample - a path that leaves F0, re-enters it, and leaves
// again - is measured on this project's own testdata/reentry, target
// ./cmd/direct: cmd/direct -> corp.example/x (external) -> example.com/re/f
// (first-party) -> corp.example/y (external). Unlike the abstract example,
// f here IS in F0 - not because this path re-enters it through x, but
// because a wholly separate edge reaches it directly from the seed
// (cmd/direct -> f). So the full path direct -> x -> f -> y leaves F0 at x,
// re-enters it at f (which is independently a member), and leaves it again
// at y. The SAME chain under ./cmd/reentry (no direct edge to f) never
// re-enters at all - f stays excluded, and the path crosses out exactly
// once, exactly like the abstract example. Two real graphs, one shared
// downstream chain, two different answers for the same package - which is
// the point: F0 membership depends on whether SOME first-party-only path to
// p exists, not on what any other path through p does.
//
// testseeds is NOT either of these cases: its only re-entry (sib/s [a.test]
// -> a [a.test]) leaves F0 through a LOCAL head, not an external one, and
// lands on a package already seeded directly by clause 1 - it has no
// external module in its graph at all. This function decides only set
// membership - is p reachable from a seed by SOME path that never leaves
// first-party territory - and nothing here relies on there being just one
// such path.
func FirstPartyClosure(in Input) map[model.PackageID]bool {
	firstParty := func(id model.PackageID) bool {
		mid, ok := in.ModuleOf[id]
		return ok && in.Ownership[mid] == model.FirstParty
	}

	f0 := make(map[model.PackageID]bool, len(in.Seeds))
	var stack []model.PackageID
	for _, s := range in.Seeds {
		if f0[s] || !firstParty(s) {
			continue
		}
		f0[s] = true
		stack = append(stack, s)
	}

	for len(stack) > 0 {
		n := len(stack) - 1
		id := stack[n]
		stack = stack[:n]
		for _, next := range in.Edges[id] {
			if f0[next] || !firstParty(next) {
				continue
			}
			f0[next] = true
			stack = append(stack, next)
		}
	}
	return f0
}

// RootsInput is what direct-root/entry-edge derivation needs (§13.1 step 7) -
// plain values, for the same reason Input is: the semantics are about F0,
// the package graph and ownership classes, not about how collect.Result
// happens to store them.
type RootsInput struct {
	// F0 is the target's first-party closure (§2.4), already computed by
	// FirstPartyClosure. Step 7 is defined ON F0, not as a second way of
	// computing it - a caller passes the same value FirstPartyClosure
	// returned.
	F0 map[model.PackageID]bool

	// Edges is the package import graph, exactly as Input.Edges: §2.6's entry
	// edges are drawn directly from it. Each adjacency list is assumed
	// duplicate-free - a package that imports the same package twice is not
	// a graph this function can correct. That precondition is enforced one
	// package away, in internal/collect's build(), which deduplicates
	// go list's raw Imports (a real producer of duplicates for a test
	// variant, not merely a hypothetical caller) before this field is ever
	// populated; DirectRoots itself performs no defensive dedup of its own.
	Edges map[model.PackageID][]model.PackageID

	// ModuleOf maps a package to the module that owns it. A package absent
	// from this map owns no module and so is never external (§2.3 classifies
	// modules; a moduleless package has no class) - it can never be the head
	// of an entry edge.
	ModuleOf map[model.PackageID]model.ModuleID

	// Ownership is the class classification decided for each module (§4.3).
	Ownership map[model.ModuleID]model.OwnershipClass
}

// DirectRoots computes §13.1 step 7: the target's direct roots and, for each,
// its entry edges (§2.5, §2.6).
//
//	X is a direct root  ⟺  ∃ (f -> p) with f ∈ F0, p external, module(p) = X
//	E_X = { (f -> p) : f ∈ F0, p external, module(p) = X }
//
// The formula is closed over F0 and module(p) alone - it names no notion of
// "first" or "last" crossing, and needs nothing §13.1 steps 6 or 8 would add
// (owner sets, R_X, edge-removal impact). DEFECTS.md D7 records that step 7
// "was never blocked" by the re-entry ambiguity that blocked steps 6 and 8;
// ADR-0004 and MILESTONE-0004 follow-up 10 are the sources for WHY step 7 is
// implemented ahead of step 6 in code despite §13.1 listing 6 first - an
// entry edge is decided by F0 membership of the edge's OWN tail, not by any
// traversal (R_X's included) that could re-enter F0.
//
// f ranges over every package in F0, not over the target's seeds (matched
// packages) and not over "the first first-party package on some path". A
// package can be in F0 without being a seed - reached from a seed by a
// first-party edge, as example.com/re/f is under testdata/reentry's
// ./cmd/direct target - and that package's OWN outgoing edges must still be
// scanned: f -> corp.example/y is an entry edge into corp.example/y precisely
// because f is independently a member of F0, regardless of how the walk that
// built F0 reached it (FirstPartyClosure's own doc comment, above, works
// through this graph in full). Scanning only the seeds' own edges - the
// way to get this wrong that happens to pass on a target with no re-entry -
// would miss that edge and under-report corp.example/y as a direct root; see
// this measured by name in internal/collect's acceptance fixture for this
// function.
//
// p is external exactly when its module's Ownership is model.External. A
// package with no entry in ModuleOf owns no module, so it is stdlib or the
// synthetic command-line-arguments package - never external - and is
// silently skipped rather than treated as a candidate root. The check is
// fail-CLOSED on the CONDITION - p must be External, exactly, not merely
// "not first-party" - the same shape FirstPartyClosure's admission uses. A
// mutant widening this to "p is not first-party" would wrongly admit a
// `local` head as a root, which §4.4/§4.8 would then need to report as an
// unresolved boundary rather than a root - see internal/collect's and
// internal/reach's own tests for DirectRoots for what is currently pinned
// against it. p can never itself be a member of F0: F0 admission requires
// Ownership == model.FirstParty, which is mutually exclusive with
// model.External for the same module, so no separate check against F0
// membership is needed on p's side.
//
// Entry edges are grouped by owning module and returned one DirectRoot per
// module that has at least one, each carrying every entry edge into it -
// never fewer, since §2.6 defines E_X as a SET OF EDGES, not a set of heads,
// a set of (module, tail) pairs, or a set of root modules - and never a
// recomputation downstream: this is the one place that set is built, per
// §2.6's "must be stored explicitly, not recomputed implicitly".
//
// The returned slice, and each DirectRoot's EntryEdges, are sorted for a
// deterministic result: DirectRoots by Module, EntryEdges by (From, To).
// Nothing in §2.5/§2.6 orders E_X - the sort is this function's own contract
// with its callers, not a semantic fact - but a map-keyed computation with no
// sort would make output order an accident of Go's map iteration, and
// canonical output (§8) cannot depend on that.
func DirectRoots(in RootsInput) []model.DirectRoot {
	externalModuleOf := func(id model.PackageID) (model.ModuleID, bool) {
		mid, ok := in.ModuleOf[id]
		if !ok {
			return "", false
		}
		return mid, in.Ownership[mid] == model.External
	}

	byModule := map[model.ModuleID][]model.Edge{}
	for f, member := range in.F0 {
		// Read the VALUE, not merely key presence: F0 is a map[PackageID]bool
		// used as a set, and FirstPartyClosure's own tests and callers treat
		// it the same way (e.g. `if f0[s] ...`). A caller that ever wrote
		// f0[p] = false to mean "not in F0" - rather than deleting the key -
		// must not silently make p a tail here. Unreachable today (Collect's
		// only F0 is FirstPartyClosure's own output, which never stores
		// false, and Collect calls this function immediately, before any
		// consumer of the stored result could reach in and mutate the map
		// it came from), but a future DIRECT caller of reach.DirectRoots
		// that built or passed on an F0 map this way would otherwise hit a
		// silent correctness bug in THIS function, not a visible one where
		// the map was mutated.
		if !member {
			continue
		}
		for _, p := range in.Edges[f] {
			mid, isExternal := externalModuleOf(p)
			if !isExternal {
				continue
			}
			byModule[mid] = append(byModule[mid], model.Edge{From: f, To: p})
		}
	}

	roots := make([]model.DirectRoot, 0, len(byModule))
	for mid, edges := range byModule {
		sort.Slice(edges, func(i, j int) bool {
			if edges[i].From != edges[j].From {
				return edges[i].From < edges[j].From
			}
			return edges[i].To < edges[j].To
		})
		roots = append(roots, model.DirectRoot{Module: mid, EntryEdges: edges})
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].Module < roots[j].Module })
	return roots
}
