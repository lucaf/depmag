// Package model holds the analysed graph.
//
// The package import graph is authoritative (spec §3.1): targets are package
// graphs, and module figures are aggregations computed over reachable packages
// afterwards. Nothing here carries a machine-local path; those are removed at
// the collection boundary (§9.4).
package model

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
)

// PackageID identifies a package node.
//
// The Go command's ImportPath is used directly, which keeps the synthetic
// variants a test-aware load produces - "p", "p [p.test]", "p_test [p.test]" -
// as distinct nodes. They carry different import edges, so merging them during
// analysis would either inject test imports into the runtime graph or erase
// test-only routes (§10.2). Merging belongs at the reporting boundary.
type PackageID string

// ModuleID identifies a module. Path alone, not path@version: within one
// analysis the Go command has already selected one version per path.
type ModuleID string

// Graph is the package import graph together with the target's first-party
// closure, computed relative to it (§2.4, §8).
//
// FirstPartyClosure sits here rather than on collect.Result. §8 places it on
// Graph, and ADR-0003 rule 2 treats that placement as settled: it corrects
// its own predecessor's claim that "Graph is target-independent" - false,
// since FirstPartyClosure is target-scoped by §2.4 - while still moving only
// the SEED (MatchedPackages) to collect.Result, for a narrower reason: the
// seed and the patterns it resolves are one fact. F0 and the edges it is
// computed over are similarly one fact, so both stay here.
type Graph struct {
	// Edges is the adjacency of the package import graph: package ->
	// imported packages present in this target's closure. This was the
	// entirety of Graph before F0 existed.
	Edges map[PackageID][]PackageID

	// FirstPartyClosure is F0 (§2.4): packages reachable from the target
	// following first-party -> first-party import edges only. Computed at
	// collection step 5 (spec §13.1) - after classification (step 4a)
	// decides every module's Ownership, and before anything derives roots
	// from it (steps 6+).
	//
	// Not emitted in canonical JSON: §8 gives F0 no emission rule and no
	// aggregation exemption (unlike matched_packages, which has both), and
	// this field lives on collect.Result's unexported `graph` field, which
	// encoding/json never sees regardless of any tag on Graph's own fields.
	// Nothing downstream needs F0 as a reported measurement yet, either - it
	// is consumed internally by the steps that build on it (direct roots,
	// owner sets, impact).
	FirstPartyClosure map[PackageID]bool
}

// Edge is one directed package import: From -> To, in the same direction as
// Graph.Edges (§2.6, §8). From is the edge's TAIL (the importing package,
// e.g. the F0 member in an entry edge) and To is its HEAD (the imported
// package, e.g. the external package an entry edge crosses into) - the
// convention §3.4's own proof text and internal/reach use ("the walk begins
// at the heads of X's entry edges" means it begins at To, not From). Edge
// exists as its own type because §2.6's entry edges and §8.1's
// EntryEdgesRemoved both need to name a specific edge, not merely a package -
// Graph's own adjacency form (package -> []PackageID) is keyed by TAIL and
// cannot be sliced down to "this one edge" without losing which head it
// pairs with.
//
// Not emitted in canonical JSON today: nothing exported yet carries a value
// of this type at the result's top level (DirectRoot.EntryEdges lives on
// Result's unexported directRoots field, exactly as Graph does for
// FirstPartyClosure), so no tag has been chosen. A JSON shape is decided when
// something downstream actually emits one, not guessed at here.
type Edge struct {
	From PackageID
	To   PackageID
}

// DirectRoot is a direct root module together with its entry edges (§2.5,
// §2.6, §13.1 step 7):
//
//	X is a direct root  ⟺  ∃ (f -> p) with f ∈ F0, p external, module(p) = X
//	E_X = { (f -> p) : f ∈ F0, p external, module(p) = X }
//
// EntryEdges is E_X, computed once by internal/reach.DirectRoots and stored
// here. §2.6 is explicit that entry edges "must be stored explicitly, not
// recomputed implicitly" - they are the object impact analysis (§13.1 step 8)
// operates on, and recomputing them per consumer would let two consumers
// disagree about what X's frontier is.
type DirectRoot struct {
	Module     ModuleID
	EntryEdges []Edge
}

// RootAttribution is one direct root's owner set and its retention split
// (§3.4, §4.8, §13.1 step 6).
//
// The three sets are all sets of EXTERNAL packages. §3.4 restricts the
// partition to external surface explicitly, and §5.1 keeps the standard
// library out of every third-party metric; a first-party or `local` package
// the walk passes through is expanded but never recorded here.
type RootAttribution struct {
	// Module is the direct root these sets belong to.
	Module ModuleID

	// ReachablePackages is R_X (§3.4, ADR-0004 rule 1), and carries §8.1's own
	// name for that quantity: the external packages reached from X's entry
	// edges by a walk that does NOT expand any package in F0.
	// A package of F0 the walk arrives at is neither recorded nor followed -
	// what lies beyond the frontier belongs to whichever root crosses there.
	//
	// Never empty for a root this package produced: a root exists only
	// because it has at least one entry edge, and that edge's head is
	// external by §2.6, so it is in R_X.
	ReachablePackages []PackageID

	// RetainedByRoot is S_X^root and RetainedViaLocal is S_X^local (§4.8):
	// the two halves of S_X = R_X ∩ after, X's reachable surface that
	// survives cutting X's entry edges.
	//
	//	S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )   retained through another root
	//	S_X^local = S_X \ S_X^root            retained through no other
	//	                                      direct root
	//
	// S_X^local is everything retained outside the other direct roots, whatever
	// retains it. Its name is no evidence of a `local` module (§4.8):
	// RetainedOrigins says what retains it.
	//
	// S_X itself is not stored: it is exactly the union of these two, which
	// partition it, and storing all three would let a future edit make them
	// disagree.
	//
	// S_X^root is written on the owner sets R_Y and NOT on a second
	// reachability computation (ADR-0004 rule 2). Read as plain graph
	// reachability from ⋃_{Y≠X} E_Y - the sense §3.2 uses the word - it is a
	// different set: it follows paths that re-enter F0 and leave again
	// elsewhere, so a package retained only along an unowned path lands in it
	// and is labelled *retained through another root*, which is the false label
	// §4.8 exists to prevent.
	RetainedByRoot   []PackageID
	RetainedViaLocal []PackageID

	// RetainedOrigins are the origins (§4.8) of the unowned paths to
	// RetainedViaLocal, sorted, each once. Empty exactly where that is.
	RetainedOrigins []Origin
}

// OriginKind is what an Origin is: one of §4.8's three kinds.
type OriginKind string

const (
	// OriginLocal is a package of a `local` module; the module is named.
	OriginLocal OriginKind = "local_module"
	// OriginMatched is a matched package that owns no module, first on the
	// path. OriginStandard is a standard-library package that a package of F0
	// imports. One package can be both, and is then two origins: the user ends
	// the two differently.
	OriginMatched  OriginKind = "matched_package"
	OriginStandard OriginKind = "standard_package"
)

// Origin is where a path that no direct root controls comes from (§4.8): the
// first package on it after its last package in F0, or its first package where
// none is in F0. Path is a module path for OriginLocal, and a package path
// otherwise.
//
// A Kind outside the three is a package the definition says cannot be an
// origin. internal/reach records one with an empty Kind rather than drop it, so
// that CheckOrigins stops the run.
type Origin struct {
	Kind OriginKind
	Path string
}

// SortedOrigins returns the origins in §8.4's order, by kind and then path,
// each compared byte by byte, and each once. The input is not changed.
func SortedOrigins(origins []Origin) []Origin {
	out := slices.Clone(origins)
	slices.SortFunc(out, func(a, b Origin) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Path, b.Path))
	})
	return slices.Compact(out)
}

// LocalOrigins are the modules of the OriginLocal entries, in list order.
func LocalOrigins(origins []Origin) []ModuleID {
	var out []ModuleID
	for _, o := range origins {
		if o.Kind == OriginLocal {
			out = append(out, ModuleID(o.Path))
		}
	}
	return out
}

// CheckOrigins checks one list of origins against what it is about: every
// origin is of a known kind, and the list is empty exactly where wantNone says
// that there is no unowned path to report. what names the list in the error.
// A failure is an implementation fault, reported rather than emitted.
func CheckOrigins(what string, origins []Origin, wantNone bool) error {
	for _, o := range origins {
		switch o.Kind {
		case OriginLocal, OriginMatched, OriginStandard:
		default:
			return fmt.Errorf("internal invariant violated (not a user error): %s: %s is the "+
				"origin of a path no direct root controls, and is neither in a `local` module nor "+
				"without a module (§4.8)", what, o.Path)
		}
	}
	if (len(origins) == 0) != wantNone {
		return fmt.Errorf("internal invariant violated (not a user error): %s: %d origins, where "+
			"the paths they are about exist: %v (§4.8)", what, len(origins), !wantNone)
	}
	return nil
}

// CheckLocalOrigins checks that the OriginLocal entries of origins are exactly
// boundaries, the older list that repeats them (§4.8, §8.4). Both are sorted.
func CheckLocalOrigins(what string, origins []Origin, boundaries []ModuleID) error {
	if local := LocalOrigins(origins); !slices.Equal(local, boundaries) {
		return fmt.Errorf("internal invariant violated (not a user error): %s: the local_module "+
			"origins are %v and the local boundaries %v; they are one set (§4.8)", what, local, boundaries)
	}
	return nil
}

// Attribution is §13.1 step 6's result: who owns each external package, how
// much surface has no root-level owner at all, and - per root - what survives
// that root's removal through another root rather than along paths no direct
// root controls (§3.4, §4.8).
//
// §8 declares this type, and Complete, OwnerlessPackages,
// UnresolvedLocalBoundaries and OwnerlessOrigins are its field names, kept
// verbatim. Roots and Owners are ADDITIONS to that sketch, not renamings of
// anything in it.
//
// Owners is §4.8's owners(p) as a map over the whole target. §8 declares no
// type for that map; §8.2 does declare an Owners field and an OwnerResult,
// but at SUBJECT scope, for one `who` query, which is a different thing.
//
// Roots carries the per-root sets. Four of RootAttribution's five fields
// are §8.1's under §8.1's own names - ReachablePackages (R_X),
// RetainedByRoot (S_X^root), RetainedViaLocal (S_X^local) and
// RetainedOrigins. The fifth, Module, is NOT: §8.1's ImpactResult spells
// that field Root, and this type takes §8's DirectRoot.Module instead,
// because it is the same identifier §2.6's entry edges are grouped by.
// Said here rather than left to be noticed, which is the failure two
// rounds of review have already caught on this type.
//
// §8.1 also declares LostPackages, EntryEdgesRemoved, RootStillReachable and
// RootOwnersAfter (step 8's), and Modules - §3.5's affected/fully-removed
// module accounting, step 9's - together with its two derived views. None of
// the six is here. RootAttribution is therefore the part of §8.1's per-root
// record that step 6 can fill, and §8.1's opening rule - "One source of truth
// per fact. Views are derived, never stored in parallel" - says what step 8
// must then do with it: build ImpactResult FROM these, never recompute R_X or
// the split alongside them.
//
// Not to be confused with §8.2's OwnershipResult, which carries a Complete
// and an UnresolvedBoundaries of its own for a SUBJECT of `who`: those are
// quantified over *unowned paths to that subject*, while these are quantified
// over *ownerless packages* in the target. The spec spells the difference
// into the field names - UnresolvedLocalBoundaries here, UnresolvedBoundaries
// there - and the two sets differ on a real graph: on
// testdata/localboundary this type's list is empty (nothing is ownerless)
// while `who --module corp.example/e` names example.com/lb/tools, since a
// path to that subject is not root-owned. internal/reach.Who computes §8.2's
// quantity, and internal/collect's
// TestWhoUnownedPathMakesASubjectWithRootOwnersIncomplete measures it on that
// graph.
//
// What it deliberately does NOT carry is step 8: no L_X, no
// REACH/LOST/SHARED partition, and no evaluation of §3.4's target-level
// identity - nor step 9's module-level affected/fully-removed accounting,
// which is one step further removed from what this type carries than step
// 8's own figures are, and it does not consume step 8's LostPackages slice:
// it is an aggregation over before/after package sets and over R_X (this
// type's own ReachablePackages). That is a fact about which values flow
// where, not about what §3.5's figures mean: `packages lost from M` is L_X
// grouped by module, which is what makes the two module quantities
// external-only (PENDING-DECISIONS O3). PackagesBefore and PackagesAfter are
// not themselves L_X.
// ADR-0004's "rather than definitions on L_X" is not cited for it: that
// phrase is the premise of the ADR note O3 records as wrong. Step 6
// does compute post-removal reachability, because §3.4 defines S_X on it
// and §4.8 defines the retention split on S_X - but it computes nothing
// else from it.
//
// Not emitted as it stands. §4.8's document example names the fields a
// document carries for these quantities: `ownership_complete`,
// `unresolved_local_boundaries`, `ownerless_external_packages` and
// `ownerless_origins`. Every document carries them (§8.4), computed by package
// path at the reporting boundary (internal/collect's Reported). Under
// --tests=only all of them but `ownership_complete` are projected (§10.2).
type Attribution struct {
	// Roots carries one entry per direct root, in Module order.
	Roots []RootAttribution

	// Owners is owners(p) = { X : p ∈ R_X } (§4.8), keyed by package and
	// sorted by module. A package with NO owner is absent from this map
	// rather than present with an empty slice: absence is the condition, and
	// two spellings of it would let a consumer test the wrong one.
	Owners map[PackageID][]ModuleID

	// Complete is §8's field of that name and §4.8's `ownership_complete`
	// JSON key. §8 glosses it "no reachable external package is ownerless";
	// §4.8 states it as the formula this implements, every reachable external
	// package having at least one owner. "Reachable" is Reachable(T, G)
	// with T the target roots (§3.2) - not "every external package the
	// collection happens to carry".
	Complete bool

	// OwnerlessPackages are the reachable EXTERNAL packages with an empty
	// owner set (§4.8): no direct root controls any path to them. The definition
	// gives no cause; OwnerlessOrigins does. Sorted. §8's field name; §4.8's
	// JSON key spells the restriction out as `ownerless_external_packages`,
	// and it is a restriction, not a widening - a first-party or `local`
	// package is never a member.
	OwnerlessPackages []PackageID

	// UnresolvedLocalBoundaries are the `local` modules that are the origin of
	// a path to one of those packages (§4.8), sorted. A `local` module that is
	// the origin of no such path is not listed: one downstream of a direct root
	// or of another origin on every such path, and one on the frontier whose
	// surface is all root-owned - which is why this list can be empty while
	// some RetainedViaLocal is not (§4.8's own rule that the two conditions are
	// related but distinct). It can also be empty while OwnerlessPackages is
	// not, where no origin is in a `local` module.
	UnresolvedLocalBoundaries []ModuleID

	// OwnerlessOrigins are the origins of the paths to OwnerlessPackages
	// (§4.8), sorted, each once. Its OriginLocal entries are
	// UnresolvedLocalBoundaries.
	OwnerlessOrigins []Origin
}

// AssertOrigins checks the origins against the sets they are about (§4.8).
// It is separate from the identity checks and runs after them: OwnerSets
// itself returns a result on an input with an origin of no kind.
func (a Attribution) AssertOrigins() error {
	const what = "the origins of the paths to ownerless packages"
	if err := CheckOrigins(what, a.OwnerlessOrigins, len(a.OwnerlessPackages) == 0); err != nil {
		return err
	}
	if err := CheckLocalOrigins(what, a.OwnerlessOrigins, a.UnresolvedLocalBoundaries); err != nil {
		return err
	}
	for _, r := range a.Roots {
		if err := CheckOrigins("the origins of what "+string(r.Module)+" retains through no other direct root",
			r.RetainedOrigins, len(r.RetainedViaLocal) == 0); err != nil {
			return err
		}
	}
	return nil
}

// ImpactResult is §8.1's edge-removal result for one direct root (§13.1
// steps 8 and 9): what cutting X's entry edges - and only its entry edges
// (§3.2) - costs the target, at package level and at module level.
//
// Modules is §8.1's fourth field, §3.5's affected/fully-removed module
// accounting (§13.1 step 9), and AffectedModules() and FullyRemovedModules()
// below are its two derived views. See Modules' own field comment and
// internal/reach.Impact's doc comment for how it is built and the trap that
// separates a correct reading from a wrong one that agrees on most graphs.
//
// Every package set below is a set of EXTERNAL packages, for the reason §3.4
// gives: cutting X's entry edges can also disconnect first-party and `local`
// packages, and those are not third-party surface. Taken unrestricted, L_X can
// contain a first-party package that no R_X contains under any definition, and
// the row does not balance.
//
// Three of the four package sets are NOT computed here. §8.1 opens with "One
// source of truth per fact. Views are derived, never stored in parallel", and
// ReachablePackages, RetainedByRoot and RetainedViaLocal, with RetainedOrigins,
// are step 6's RootAttribution values carried through unchanged.
// LostPackages is the one set this step measures.
type ImpactResult struct {
	// Root is X, the direct root whose entry edges were cut. §8.1's own field
	// name; step 6's RootAttribution spells the same identifier Module, after
	// §8's DirectRoot.Module.
	Root ModuleID

	// EntryEdgesRemoved is E_X (§2.6) - the edges the counterfactual cut,
	// carried from DirectRoot.EntryEdges rather than rederived, per §2.6's
	// requirement that entry edges be "stored explicitly, not recomputed
	// implicitly". It is what makes this value readable as a counterfactual:
	// it names the change that was made, not only its effect.
	EntryEdgesRemoved []Edge

	// ReachablePackages is R_X and LostPackages is L_X (§3.4):
	//
	//	R_X = external packages reached from X's entry edges by a walk that
	//	      does not expand any package in F0, before removal
	//	L_X = (before - after) ∩ external
	//
	// L_X is quantified over the WHOLE target's reachability, not over R_X: it
	// is what the target loses. That it lands inside R_X is ADR-0004's
	// Proposition 2 - a theorem AssertPartition checks, not a construction
	// that makes it true.
	ReachablePackages []PackageID
	LostPackages      []PackageID

	// RetainedByRoot is S_X^root and RetainedViaLocal is S_X^local (§4.8), the
	// two halves of S_X = R_X ∩ after. SharedPackages() is their union; S_X
	// itself is not stored, for the reason RootAttribution gives.
	// RetainedOrigins are the origins of the unowned paths to RetainedViaLocal
	// (§4.8).
	RetainedByRoot   []PackageID
	RetainedViaLocal []PackageID
	RetainedOrigins  []Origin

	// Modules is §3.5's affected/fully-removed module accounting (§13.1
	// step 9): one ModuleImpact per external module with at least one
	// package in R_X, sorted by Module. See ModuleImpact's doc comment for
	// what each field means and for the scoping argument, and
	// internal/reach.Impact's for how PackagesBefore/PackagesAfter are
	// measured.
	Modules []ModuleImpact

	// RootStillReachable is §3.3: after the cut, is X reachable at all?
	//
	//	RootStillReachable ⟺ ∃ p ∈ after with module(p) = X
	//
	// A question about `after`, NOT about S_X, and the two differ on a real
	// shape: a package of X that X's own frontier-stopping walk never records
	// can survive the cut while S_X is empty (MILESTONE-0006 follow-up 9).
	//
	// §3.3: a root surviving its own removal "is a correct and informative
	// result, not an error condition", and must be reported explicitly.
	RootStillReachable bool

	// RootOwnersAfter is §3.3's "Still reachable through": the OTHER direct
	// roots that own X's surviving packages,
	//
	//	{ Y ≠ X : ∃ p ∈ after, module(p) = X, Y ∈ owners(p) }
	//
	// sorted. Written on the owner sets and never on a second plain
	// reachability computation, for ADR-0004 rule 2's reason.
	//
	// It can be EMPTY while RootStillReachable is true, and that is not a
	// contradiction: X can survive along a path that no root controls.
	// §4.8 forbids describing that as retention "through other roots",
	// so the two facts are reported separately
	// rather than collapsed into one.
	RootOwnersAfter []ModuleID
}

// ModuleImpact is §3.5's module-level accounting for one external module,
// aggregated over its packages after the fact - packages are primary,
// modules are secondary aggregation computed after the fact (§3.1):
//
//	affected module        at least one of its packages became unreachable
//	fully removed module   every one of its reachable packages became
//	                        unreachable
//
// PackagesBefore and PackagesAfter are counted over the TARGET's
// reachability - `before` and `after` as §3.2 defines them - never over R_X.
// §3.5's own worked example has a module keeping packages "reachable through
// another root": those packages are in `after` and need not be in R_X at
// all, since R_X is this one root's frontier-stopping reach, not the whole
// target's. The two readings agree on a module exactly when R_X already
// contains every external package of it that `before` does, and disagree
// otherwise - NOT "when this root is the module's sole owner", a wording an
// earlier revision of this comment used and which is false in both
// directions: a second root can also reach part of a module without the
// readings disagreeing, when this root's own R_X already covers the rest of
// it by a different path; and a graph with only ONE direct root at all can
// still disagree, when an unresolved `local` boundary hides part of the
// module from that root's own R_X (internal/reach.Impact's doc comment
// gives both constructed examples). §11.3's fixture,
// internal/collect/testdata/partialmodule, is built to fail under the R_X
// reading and pass under this one: see internal/reach.Impact's doc comment
// and moduleImpacts there for the measurement.
//
// PackagesLost and FullyRemoved are redundant with PackagesBefore and
// PackagesAfter - PackagesLost = PackagesBefore - PackagesAfter, FullyRemoved
// = (PackagesBefore > 0 && PackagesAfter == 0) - which §8.1's "One source of
// truth per fact" would otherwise forbid storing. They are stored anyway
// because §8.1 declares them as struct fields here, not as methods:
// AffectedModules() and FullyRemovedModules() below are what §8.1 actually
// asks to be DERIVED, and they are methods over Modules for exactly that
// reason.
//
// Counted over EXTERNAL packages only (§3.4, §5.1), matching every other
// quantity on ImpactResult: a module's first-party or `local` packages, were
// there any, would not be third-party surface. In practice every package
// counted here IS external by construction, because a ModuleImpact row exists
// only for a module classified external (§4.3) - R_X is a set of external
// packages, and it is what puts a module in scope at all (see Impact's doc
// comment).
type ModuleImpact struct {
	Module         ModuleID
	PackagesBefore int
	PackagesAfter  int
	PackagesLost   int
	FullyRemoved   bool
}

// SharedPackages is S_X = RetainedByRoot ∪ RetainedViaLocal (§3.4, §8.1),
// sorted. Derived on demand rather than stored, per §8.1's opening rule.
func (r ImpactResult) SharedPackages() []PackageID {
	out := make([]PackageID, 0, len(r.RetainedByRoot)+len(r.RetainedViaLocal))
	out = append(out, r.RetainedByRoot...)
	out = append(out, r.RetainedViaLocal...)
	SortIDs(out)
	return out
}

// AffectedModules is §3.5's "affected module": a module losing at least one
// reachable package (PackagesLost > 0). Derived from Modules on demand,
// per §8.1's opening rule - never stored in parallel - and Modules is already
// sorted by Module, so filtering it preserves that order without a further
// sort call.
func (r ImpactResult) AffectedModules() []ModuleID {
	var out []ModuleID
	for _, m := range r.Modules {
		if m.PackagesLost > 0 {
			out = append(out, m.Module)
		}
	}
	return out
}

// FullyRemovedModules is §3.5's "fully removed module": a module losing every
// one of its reachable packages (FullyRemoved, i.e. PackagesBefore > 0 &&
// PackagesAfter == 0). Derived from Modules on demand, for the same reason
// AffectedModules is.
func (r ImpactResult) FullyRemovedModules() []ModuleID {
	var out []ModuleID
	for _, m := range r.Modules {
		if m.FullyRemoved {
			out = append(out, m.Module)
		}
	}
	return out
}

// AssertPartition is §3.4's REACH = LOST + SHARED, checked as the SET partition
// §3.4 defines it to be:
//
//	R_X = L_X ∪ S_X    and    L_X ∩ S_X = ∅
//
// §3.4 requires it "asserted at runtime, not only in tests. A row that does not
// balance indicates an implementation fault."
//
// Checked by membership rather than by counting, per GOVERNANCE.md's "Counts
// may summarize sets but never substitute for checking their membership".
// AssertCountIdentity is the count check, and it is a separate assertion
// because neither implies the other - see its comment for a graph on each side.
//
// It has four branches, enumerated here in the order the code takes them so
// that the next reader is not left inferring one of them from the code:
//
//   - L_X ⊆ R_X;
//   - S_X ⊆ R_X;
//   - L_X ∩ S_X = ∅;
//   - R_X ⊆ L_X ∪ S_X.
//
// The load-bearing one is ADR-0004's Proposition 2, L_X ⊆ R_X: a theorem, and
// nothing in the construction of the two sets makes it true. L_X is measured
// over the whole target's before/after and R_X by a frontier-stopping walk
// from X's entry-edge heads, so a mis-stated stop condition makes the two
// disagree and this fires - on today's producer, not only on a future one.
//
// S_X ⊆ R_X is the other inclusion and is a different kind of claim. In the
// present pipeline it is true BY CONSTRUCTION and cannot fire: OwnerSets
// (internal/reach/owners.go) builds both halves of S_X - RetainedByRoot and
// RetainedViaLocal - by walking reachedList, which is the sorted keys of
// R_X itself, and stores that same list as ReachablePackages; Impact's
// ImpactResult composite literal then
// assigns ReachablePackages, RetainedByRoot and RetainedViaLocal straight
// from that same RootAttribution value, unchanged.
//
// Named by FIELD here, not by line number. An earlier revision of this
// paragraph cited the composite literal's line span directly, and 63faee3
// alone moved it by inserting roughly twenty lines above it - after 1ff8d27
// had already had to re-pin the same citation once before that. A form that
// rots on every unrelated insertion above the cited span is the wrong form
// for a claim meant to outlive this file's next edit, so this one no longer
// takes that form.
//
// The rest of that composite literal is NOT carried through unchanged, each
// field for its own reason: LostPackages is what step 8 itself measures;
// EntryEdgesRemoved comes from step 7's DirectRoot; Modules is step 9's own
// moduleImpacts output, not a step-6 value at all; and RootStillReachable and
// RootOwnersAfter are measured by step 8 itself. So S_X ⊆ R_X is not
// load-bearing today, and must not be read as if it were. Its
// value is as a cross-layer agreement check on a producer of an ImpactResult
// that does not derive S_X from R_X - and that producer need not be a later
// one. Impact copies the caller-supplied ImpactInput.Attribution rather than
// deriving S_X from R_X, so the branch is already an input-contract check on
// any in-module caller that supplies a hand-built Attribution; "the present
// pipeline" above scopes out only collect.go, today's single production
// caller. AssertCountIdentity's comment below states that such a producer is
// held to that assertion - "any future producer of an ImpactResult is held to
// it, not only the one in internal/reach" is written on that method, not on
// this one - and MILESTONE-0007's "The assertions are exported methods" note
// makes the point for both. Nothing calls them on a producer's behalf:
// reach.Impact, and collect's reportingView for the reported rows, each call
// Assert on every row they build.
//
// The remaining two are weaker still: R_X ⊆ L_X ∪ S_X because S_X = R_X ∩ after
// and every member of R_X is in `before`, and disjointness because a package is
// either in `after` or not.
//
// It says nothing about multiplicity. A set here is a slice, and a slice can
// repeat an element; membership cannot see that, and AssertCountIdentity can.
func (r ImpactResult) AssertPartition() error {
	reachable := make(map[PackageID]bool, len(r.ReachablePackages))
	for _, p := range r.ReachablePackages {
		reachable[p] = true
	}

	lost := make(map[PackageID]bool, len(r.LostPackages))
	for _, p := range r.LostPackages {
		if !reachable[p] {
			return fmt.Errorf("impact partition broken for root %s: "+
				"lost package %s is not in R_X, contradicting L_X ⊆ R_X (§3.4)", r.Root, p)
		}
		lost[p] = true
	}

	shared := make(map[PackageID]bool, len(r.RetainedByRoot)+len(r.RetainedViaLocal))
	for _, p := range r.SharedPackages() {
		if !reachable[p] {
			return fmt.Errorf("impact partition broken for root %s: "+
				"retained package %s is not in R_X, and S_X = R_X ∩ after (§3.4)", r.Root, p)
		}
		if lost[p] {
			return fmt.Errorf("impact partition broken for root %s: "+
				"package %s is both lost and retained, and L_X ∩ S_X = ∅ (§3.4)", r.Root, p)
		}
		shared[p] = true
	}

	for _, p := range r.ReachablePackages {
		if !lost[p] && !shared[p] {
			return fmt.Errorf("impact partition broken for root %s: "+
				"package %s is in R_X but neither lost nor retained, "+
				"and R_X = L_X ∪ S_X (§3.4)", r.Root, p)
		}
	}
	return nil
}

// AssertCountIdentity is §8.1's
//
//	len(ReachablePackages) == len(LostPackages) + len(RetainedByRoot) + len(RetainedViaLocal)
//
// which §8.1 calls "an invariant the type asserts, not a coincidence reporters
// maintain". Hence a method on the type rather than a check inside a reporter,
// and hence exported: any future producer of an ImpactResult is held to it, not
// only the one in internal/reach.
//
// Neither this nor AssertPartition implies the other, and each has a value the
// other passes:
//
//   - counts agree, membership fails: R_X = {a,b}, L_X = {c}, S^root = {a}.
//     2 == 1+1+0, and c is in no owner set at all.
//   - membership agrees, counts fail: R_X = {a}, S^root = {a}, S^local = {a}.
//     Every member of every set is in R_X and nothing is both lost and
//     retained, yet the two halves of S_X are not disjoint and 1 != 0+1+1.
func (r ImpactResult) AssertCountIdentity() error {
	got := len(r.ReachablePackages)
	want := len(r.LostPackages) + len(r.RetainedByRoot) + len(r.RetainedViaLocal)
	if got != want {
		return fmt.Errorf("impact count identity broken for root %s: "+
			"len(ReachablePackages) = %d, want len(LostPackages) + len(RetainedByRoot) + "+
			"len(RetainedViaLocal) = %d + %d + %d = %d (§8.1)",
			r.Root, got, len(r.LostPackages), len(r.RetainedByRoot), len(r.RetainedViaLocal), want)
	}
	return nil
}

// Assert runs both of this type's runtime assertions: §3.4's set partition
// first, because a membership failure explains a count failure and not the
// other way round, then §8.1's count identity.
func (r ImpactResult) Assert() error {
	if err := r.AssertPartition(); err != nil {
		return err
	}
	return r.AssertCountIdentity()
}

// TargetIdentity is §3.4's target-level identity together with ADR-0004
// rule 3's guard on whether it may be checked at all:
//
//	distinct external packages − Σ|L_X| = packages with ownership cardinality ≥ 2
//
// §3.4 licenses the identity from the pairwise disjointness of the per-root L
// sets, and ADR-0004's Proposition 4 proves it under - and only under - rule
// 3's two conditions:
//
//	checked  ⟺  ownership_complete  AND  S_X^local = ∅ for every direct root X
//
// The second does not follow from the first. A package can have a single root
// owner and still survive that root's removal along a path that no direct root
// controls (§4.8), in which case it is lost by no root, owned by one, and the
// two sides of the identity differ by exactly the packages in that position.
// testdata/localboundary and testdata/mixedreading are both such graphs:
// attribution is complete on each and the identity fails on each.
//
// When the guard refuses, the identity is not asserted. That is a reportable
// state and not an error; refusing to produce a result would withhold exactly
// the fact the user needs. A collect.Result holds two of these values, and
// neither is emitted in canonical JSON as a value of its own. The one over the
// analysis' nodes, Result.TargetIdentity, is on no screen. The one over the
// reported sets, Reported.Identity, is `surface`'s: where its guard refused,
// that screen names each clause that did - §4.8's Rules: "when either condition
// fails the identity is not asserted, and the report states which one did".
type TargetIdentity struct {
	// Checked is whether rule 3's guard admitted the identity. True means the
	// identity was asserted at runtime and holds - a producer of this value
	// fails rather than returning Checked with a false identity. False means
	// the two fields below say which clause refused.
	Checked bool

	// AttributionIncomplete is rule 3's FIRST clause failing: some reachable
	// external package has no direct-root owner (§4.8). It is the negation of
	// Attribution.Complete, carried here so a reader of this value need not
	// hold both.
	AttributionIncomplete bool

	// RootsRetainingViaLocal is rule 3's SECOND clause failing: the direct
	// roots whose S_X^local is non-empty, sorted, and empty exactly when the
	// clause holds. Named per root rather than reduced to a bool because §4.8
	// requires S_X^local to be reported wherever it is non-empty, independently
	// of completeness - the two conditions are related but distinct.
	RootsRetainingViaLocal []ModuleID

	// DistinctExternalPackages, TotalLostPackages and CoOwnedPackages are the
	// identity's three measured quantities. They are filled in whether or not
	// the guard admitted the check: measuring them unconditionally is what lets
	// a report say how far off the identity is on a graph where it is not
	// asserted, and lets a test pin that distance rather than only the refusal.
	//
	// DistinctExternalPackages counts the EXTERNAL packages of Reachable(T, G),
	// the same set §4.8 quantifies completeness over - not every external
	// package the collection happens to carry.
	DistinctExternalPackages int

	// DistinctExternalModules counts the modules those packages belong to:
	//
	//	|{ module(p) : p ∈ Reachable(T, G), p external }|
	//
	// §6.2's header reports "external modules" beside "external packages" and
	// "direct roots", over exactly that set. It is stored here, beside the
	// package count it is the module-level view of, rather than derived in a
	// reporter from Result.Packages: those two sets are not guaranteed equal.
	// Result.Packages is every package the collection carries, and that is a
	// PROPER superset of Reachable(T, G). Recomputing the count there would put
	// a second, differently-scoped answer to one question in the output beside
	// this one, which §8.1's "One source of truth per fact" forbids.
	//
	// The superset claim, re-measured. An earlier version of this comment gave
	// as its reason "a target whose matched packages are not all reachable from
	// one another (testdata/matchednotreachable)". The claim is true; that is
	// not what makes it true on that fixture. Measured by walking
	// Result.Packages' own import lists from Result.MatchedPackages:
	// matchednotreachable ./cmd/app has ONE matched package, 30 records and 2
	// packages in Reachable(T, G), and all 28 extras are standard-library
	// packages - the implicit runtime closure `go list -deps` attaches to any
	// `main` (internal/abi, internal/cpu, runtime, unsafe and the rest), none
	// of which any import edge from the seed reaches. testdata/reentry
	// ./cmd/direct shows the identical 28. The fixture's name refers to
	// configuration-candidate discovery, not to matched packages. A test-aware
	// load (§10.2) widens the gap further: testseeds/app ./a under
	// --tests=include has 127 records against 75 reachable packages.
	//
	// What no fixture available today shows is a difference in the MODULE sets:
	// measured on those same three, the modules of Reachable(T, G) and the
	// modules of Result.Packages are equal (2/2, 4/4, 2/2).
	//
	// That third figure was first written here as 1/1, which is the wrong
	// mode. Re-measured by walking Result.Packages' import lists from
	// Result.MatchedPackages and comparing module sets: matchednotreachable
	// ./cmd/app 2/2 (example.com/dep, example.com/mnr); reentry ./cmd/direct
	// 4/4 (corp.example/x, /y, /z, example.com/re); testseeds/app ./a under
	// --tests=include - the mode the paragraph above names - 2/2
	// (example.com/app, example.com/sib, because a/a_ext_test.go imports
	// example.com/sib/s). 1/1 is that target's --tests=exclude figure.
	// Equality on all three is unaffected, and it is in fact wider than three:
	// measured over all 29 targets of internal/report's render matrix, the two
	// module sets are equal on every one, 0 separate.
	//
	// The scope of this count is therefore pinned by a constructed input
	// rather than by a fixture - internal/reach's
	// TestImpactDistinctExternalModulesIsRestrictedToReachablePackages - and
	// MILESTONE-0009 records the missing fixture as a follow-up.
	//
	// Not itself part of §3.4's identity - the identity is stated on packages
	// - but measured in the same pass over `before`, which is the only place
	// the set it counts exists.
	DistinctExternalModules int

	// TotalLostPackages is Σ_X |L_X| over every direct root. Summing is sound
	// because the per-root L sets are pairwise disjoint (§3.4, ADR-0004
	// Proposition 1); it is a sum of sizes and not the size of a union.
	TotalLostPackages int

	// CoOwnedPackages is #{ p : |owners(p)| ≥ 2 }, over the same reachable
	// external packages - §3.4's "packages with ownership cardinality ≥ 2".
	CoOwnedPackages int
}

// Holds reports whether the identity's two sides are equal as measured.
//
// Derived, not stored (§8.1's opening rule), and meaningful on a value whose
// Checked is false: that is exactly where a reader wants to see that the
// identity does not hold, and by how much. On a value whose Checked is true it
// is always true, because the producer asserted it.
func (t TargetIdentity) Holds() bool {
	return t.DistinctExternalPackages-t.TotalLostPackages == t.CoOwnedPackages
}

// Subject kinds of a `who` query (§6.4, §8.2). A kind is decided by which
// reachable set the subject string is found in, never by its shape (§6.4:
// "Subject kind is never inferred from path shape or slash count").
const (
	SubjectModule  = "module"
	SubjectPackage = "package"
)

// OwnershipResult is §8.2's `who` result for ONE subject (§6.4, §13.1 steps
// 11-13): which direct roots keep the subject reachable, and what would have
// to stop happening for it to become unreachable.
//
// Field names are §8.2's, verbatim.
//
// Complete and UnresolvedBoundaries are NOT Attribution's Complete and
// UnresolvedLocalBoundaries, and must never be filled from them. §8 declares
// the two pairs with different scopes on purpose:
//
//	Attribution.UnresolvedLocalBoundaries   `local` origins of the paths to
//	                                        OWNERLESS packages
//	OwnershipResult.UnresolvedBoundaries    `local` origins of the UNOWNED
//	                                        paths to the subject
//
// OwnerlessOrigins and UnownedPathOrigins differ in the same way.
//
// A subject can have root owners and still be reachable along a path no root
// controls (§4.8, "Too narrow"): it is then not ownerless, so Attribution
// lists no boundary for it and may well be Complete, while this result must be
// incomplete and name the boundary. testdata/whoincomplete is that graph with
// two root owners. There Attribution is complete, its
// UnresolvedLocalBoundaries is empty and no root retains a package only along
// an unowned path, and `who corp.example/y` is still incomplete. (`surface`
// does still list example.com/wi/tools as an unclassified local module, as
// §4.4 requires of every local module.)
type OwnershipResult struct {
	// SubjectKind is SubjectModule or SubjectPackage.
	SubjectKind string
	Subject     string

	// DistinctPackages are the subject's packages reachable from the target:
	// every reachable package of the module for a module subject, and every
	// reachable package whose import path is the subject for a package subject
	// (more than one only under a test-aware load, where variants are distinct
	// nodes until the reporting boundary, §10.2). Sorted. Its size is the
	// distinct total §6.4 requires beside the overlapping per-owner counts.
	DistinctPackages []PackageID

	// Owners are the direct roots whose owner set R_X contains at least one
	// subject package, sorted by Root. Read off step 6's owners(p), never
	// recomputed (§8.1's "One source of truth per fact").
	Owners []OwnerResult

	// RequiresAllOwnershipPaths is §8.2's len(Owners) >= 2: more than one
	// direct root owns the subject. It counts owners, not paths: a sole owner
	// can have more than one path, and the boolean is then false. It is not by
	// itself the removal condition, which also depends on Complete (§4.8,
	// §6.4). --all-paths neither selects nor changes it. No root subset is
	// searched: §3.7 rules that out as 2^R.
	RequiresAllOwnershipPaths bool

	// Complete is §8.2's "no unowned path reaches the subject": every path
	// from the target to a subject package leaves the first-party closure
	// through an entry edge of some direct root. When false the removal
	// condition is qualified (§4.8, "`who` under incomplete attribution").
	Complete bool

	// UnresolvedBoundaries are the `local` modules through which some path to
	// the subject leaves F0 without crossing an entry edge: the OriginLocal
	// entries of UnownedPathOrigins (§8.2). Sorted. Empty whenever Complete is
	// true, and also where no origin is in a `local` module.
	UnresolvedBoundaries []ModuleID

	// UnownedPathOrigins are the origins of the unowned paths to the subject
	// (§4.8, §8.2), sorted, each once. Empty exactly when Complete is true.
	UnownedPathOrigins []Origin
}

// OwnerResult is one direct-root owner of a `who` subject (§8.2).
type OwnerResult struct {
	Root ModuleID

	// SubjectPackagesReached is |R_Root ∩ DistinctPackages|. Counts OVERLAP
	// across owners: a package with two owners is counted under both, which
	// is why §6.4 requires the distinct total beside them.
	SubjectPackagesReached int

	// ShortestPath is one shortest path along Root's frontier-stopping walk
	// (§3.4, ADR-0004 rule 1) from the head of one of Root's entry edges to a
	// subject package - so it never passes back through F0, and is a path that
	// this root's removal actually cuts. Deterministic: heads and imports are
	// visited in package-ID order, and the first shortest path found is kept.
	ShortestPath []PackageID
}

// Assert checks the invariants an OwnershipResult carries by construction,
// at runtime, for the reason §3.4 gives for REACH = LOST + SHARED: a result
// that violates one indicates an implementation fault, and reporting it would
// be worse than failing.
//
// The load-bearing one is "no owner implies incomplete". The subject is
// reachable, so some path reaches a subject package; the last edge of that
// path with its tail in F0 either enters an external package - and then the
// subject package is in that module's R_X, so the subject has an owner - or
// it does not, or there is no such edge, since the path starts at a matched
// package outside F0 and never enters it, and then that path is unowned (§4.8).
// A subject with no owner must therefore be reported incomplete,
// and a producer that reported it complete would be telling the user
// that eliminating zero root paths removes it.
func (r OwnershipResult) Assert() error {
	if r.SubjectKind != SubjectModule && r.SubjectKind != SubjectPackage {
		return fmt.Errorf("who result for %s: subject kind %q is neither %q nor %q (§8.2)",
			r.Subject, r.SubjectKind, SubjectModule, SubjectPackage)
	}
	if len(r.DistinctPackages) == 0 {
		return fmt.Errorf("who result for %s: no reachable subject package; a subject is "+
			"resolved against the reachable set, so it has at least one (§6.4)", r.Subject)
	}
	subject := make(map[PackageID]bool, len(r.DistinctPackages))
	for _, p := range r.DistinctPackages {
		subject[p] = true
	}
	for _, o := range r.Owners {
		if o.SubjectPackagesReached < 1 || o.SubjectPackagesReached > len(r.DistinctPackages) {
			return fmt.Errorf("who result for %s: owner %s reaches %d subject packages, "+
				"outside [1, %d]", r.Subject, o.Root, o.SubjectPackagesReached, len(r.DistinctPackages))
		}
		if len(o.ShortestPath) == 0 || !subject[o.ShortestPath[len(o.ShortestPath)-1]] {
			return fmt.Errorf("who result for %s: owner %s's path %v does not end at a "+
				"subject package (§6.4)", r.Subject, o.Root, o.ShortestPath)
		}
	}
	if r.RequiresAllOwnershipPaths != (len(r.Owners) >= 2) {
		return fmt.Errorf("who result for %s: RequiresAllOwnershipPaths = %v with %d owner(s)",
			r.Subject, r.RequiresAllOwnershipPaths, len(r.Owners))
	}
	if len(r.Owners) == 0 && r.Complete {
		return fmt.Errorf("who result for %s: reported complete with no direct-root owner; "+
			"every path to a reachable subject no root owns is unowned (§4.8, §8.2)", r.Subject)
	}
	if r.Complete && len(r.UnresolvedBoundaries) > 0 {
		return fmt.Errorf("who result for %s: complete, yet names unresolved boundaries %v",
			r.Subject, r.UnresolvedBoundaries)
	}
	what := "who result for " + r.Subject + ": the origins of the unowned paths"
	if err := CheckOrigins(what, r.UnownedPathOrigins, r.Complete); err != nil {
		return err
	}
	return CheckLocalOrigins(what, r.UnownedPathOrigins, r.UnresolvedBoundaries)
}

// Package is one node.
type Package struct {
	ID PackageID `json:"id"`

	// Path is the underlying package path, which §10.3 aggregates reported
	// counts and sets by. It equals ID for every package except a synthetic
	// test variant, where ID is "p [q.test]" and Path is "p": every variant
	// of one package shares its Path. Read from the Go command's ImportMap by
	// internal/collect, never from the bracketed ID.
	Path     string      `json:"path"`
	Name     string      `json:"name,omitempty"`
	Standard bool        `json:"standard"`
	Module   ModuleID    `json:"module,omitempty"`
	Imports  []PackageID `json:"imports,omitempty"`

	// ForTest names the package under test for a synthetic test variant. It is
	// the structured signal for classifying those nodes; the bracketed display
	// form is never parsed (§10.3).
	ForTest string `json:"for_test,omitempty"`

	// Errors the Go command reported for this package. Recorded rather than
	// discarded: a package that failed to load is a fact about the analysis.
	Errors []string `json:"errors,omitempty"`
}

// OwnershipClass is what a module is, for the purpose of measuring
// third-party surface (spec §4.3).
type OwnershipClass string

const (
	FirstParty OwnershipClass = "first-party"
	External   OwnershipClass = "external"
	Local      OwnershipClass = "local"
)

// Basis is why a module carries the class it does (spec §4.3, §8).
//
// The five values cover every classification basis in §4.3; the two replace
// rows share one value, because the inside/outside distinction is a display
// concern and does not split the enum.
//
// WorkspaceMember and ReplaceLocal decide nothing about ownership. Both mean
// the class is local, and they say why the module stayed in the unresolved
// local set rather than who owns it.
type Basis string

const (
	ByTarget          Basis = "target"
	ByVersion         Basis = "version"
	ByAssertion       Basis = "assertion"
	ByWorkspaceMember Basis = "workspace-member"
	ByReplaceLocal    Basis = "replace-local"
)

// Module is a module contributing at least one reachable package.
type Module struct {
	ID        ModuleID     `json:"id"`
	Path      string       `json:"path"`
	Version   string       `json:"version,omitempty"`
	Main      bool         `json:"main,omitempty"`
	GoVersion string       `json:"go_version,omitempty"`
	Replace   *Replacement `json:"replace,omitempty"`

	// Ownership is the class this analysis decided.
	Ownership OwnershipClass `json:"ownership,omitempty"`

	// DecidedBy states why, from a closed set, so no module is classified
	// without a stated reason.
	DecidedBy Basis `json:"decided_by,omitempty"`

	// Rules is present only when DecidedBy is "assertion", and is then
	// non-empty: every matched assertion, in canonical rule order. Omitted
	// entirely otherwise - an empty list is not a value here, because
	// DecidedBy already carries the fact (§8).
	Rules []OwnershipRule `json:"rules,omitempty"`
}

// Replacement records a replace directive without leaking a local path.
//
// A target inside the analysis root is shown relative to it, which is stable
// across machines. A target outside it carries no path at all in canonical
// output (§9.4).
type Replacement struct {
	Path     string `json:"path,omitempty"`
	Version  string `json:"version,omitempty"`
	RelDir   string `json:"rel_dir,omitempty"`
	External bool   `json:"external_local,omitempty"`
}

// IsLocal reports a replacement by directory rather than by module version.
//
// Version is the discriminator, not the presence of a directory. A
// `replace old v1 => new v2` also has a directory - the module cache entry the
// replacement resolved to - and reading that as a local replacement would
// classify a perfectly ordinary versioned dependency as replace-local, taking
// it out of the external surface (§4.3).
func (r *Replacement) IsLocal() bool {
	return r != nil && r.Version == "" && (r.RelDir != "" || r.External)
}

// Counts are derived, and deliberately avoid naming anything this milestone
// cannot yet determine. "Module-associated" is not "external": distinguishing
// third-party from first-party needs ownership classification, and "direct"
// needs the first-party closure and root derivation. Both are later work.
type Counts struct {
	Packages         int `json:"packages_reachable"`
	ModulePackages   int `json:"packages_with_module"`
	Modules          int `json:"modules_represented"`
	StandardPackages int `json:"packages_standard_library"`
}

// ConfigRef identifies the selected ownership configuration (spec §4.6, §8).
//
// A nil *ConfigRef means no configuration was selected. That is distinct from
// an empty one: an empty file asserts nothing, whereas no file was never
// consulted.
type ConfigRef struct {
	// Sources is non-empty and ordered: workspace, then module origins by
	// module path, then explicit. One file can be reached by several origins -
	// a go.work containing `use .` makes the analysis root and a module root
	// one directory - and deduplication collapses candidate paths, not
	// provenance.
	Sources []ConfigSource `json:"sources"`

	// Path is relative to the analysis root, and is omitted entirely when the
	// file lies outside it. Never absolute (§9.4).
	Path string `json:"path,omitempty"`

	// Digest is the full sha256 of the bytes read, lower-case hex.
	Digest string `json:"digest"`

	// DeclaredRules are the assertions the file states, in canonical rule order
	// (spec §4.6): every first_party pattern, then every external one. What
	// actually classified a module is applied_rules, which classification
	// produces; discovery has not consulted the graph.
	//
	// Never nil and never omitted. A configuration that declares nothing is
	// still a configuration, and an absent field is indistinguishable from one
	// this version does not produce (§8). A nil slice would serialise as null,
	// so the emptiness has to be a real empty slice.
	DeclaredRules []OwnershipRule `json:"declared_rules"`
}

// ClassificationFindings are the configuration problems §4.6 records rather
// than rejects. They are per analysis, because a rule inert in this target may
// decide in another target of the same module.
//
// Both lists are emitted even when empty: an absent field cannot be told apart
// from one this version does not produce, and "checked, and there was nothing"
// is a result worth stating.
type ClassificationFindings struct {
	// UnmatchedRules matched no module in this target's graph.
	UnmatchedRules []OwnershipRule `json:"unmatched_rules"`

	// Overlapping is stated on the module rather than on a rule. On a module it
	// is symmetric; on a rule it would require naming "the redundant one",
	// which is the precedence §4.6 declines to invent.
	Overlapping []OverlappingMatch `json:"overlapping"`
}

// OverlappingMatch is one module claimed by more than one same-class rule.
type OverlappingMatch struct {
	Module ModuleID        `json:"module"`
	Rules  []OwnershipRule `json:"rules"` // canonical rule order
}

// ConfigSource is one origin a configuration was reached by.
type ConfigSource struct {
	Kind  string   `json:"kind"`            // workspace | module | explicit
	Owner ModuleID `json:"owner,omitempty"` // set only when Kind is module
}

// OwnershipRule is one assertion as the file states it.
type OwnershipRule struct {
	Class   string `json:"class"` // first_party | external
	Pattern string `json:"pattern"`
}

// SortIDs orders identifiers so serialisation is deterministic.
func SortIDs[T ~string](ids []T) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}
