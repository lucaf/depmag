// Package model holds the analysed graph.
//
// The package import graph is authoritative (spec §3.1): targets are package
// graphs, and module figures are aggregations computed over reachable packages
// afterwards. Nothing here carries a machine-local path; those are removed at
// the collection boundary (§9.4).
package model

import "sort"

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
// recomputed implicitly" - they are the object impact analysis (§13.1 step 8,
// unbuilt) operates on, and recomputing them per consumer would let two
// consumers disagree about what X's frontier is.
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
	//	S_X^local = S_X \ S_X^root            retained only via an
	//	                                      unresolved local boundary
	//
	// S_X itself is not stored: it is exactly the union of these two, which
	// partition it, and storing all three would let a future edit make them
	// disagree.
	//
	// S_X^root is written on the owner sets R_Y and NOT on a second
	// reachability computation (ADR-0004 rule 2). Read as plain graph
	// reachability from ⋃_{Y≠X} E_Y - the sense §3.2 uses the word - it is a
	// different set: it follows paths that re-enter F0 and leave again
	// elsewhere, so a package retained only through an unresolved `local`
	// boundary lands in it and is labelled *retained through another root*,
	// which is the false label §4.8 exists to prevent.
	RetainedByRoot   []PackageID
	RetainedViaLocal []PackageID
}

// Attribution is §13.1 step 6's result: who owns each external package, how
// much surface has no root-level owner at all, and - per root - what survives
// that root's removal through another root rather than through an unresolved
// `local` boundary (§3.4, §4.8).
//
// §8 declares this type, and Complete, OwnerlessPackages and
// UnresolvedLocalBoundaries are its field names, kept verbatim. Roots and
// Owners are ADDITIONS to that sketch, not renamings of anything in it.
//
// Owners is §4.8's owners(p) as a map over the whole target. §8 declares no
// type for that map; §8.2 does declare an Owners field and an OwnerResult,
// but at SUBJECT scope, for one `who` query, which is a different thing.
//
// Roots carries the per-root sets. Three of RootAttribution's four fields are
// §8.1's under §8.1's own names - ReachablePackages (R_X), RetainedByRoot
// (S_X^root), RetainedViaLocal (S_X^local). The fourth, Module, is NOT:
// §8.1's ImpactResult spells that field Root, and this type takes §8's
// DirectRoot.Module instead, because it is the same identifier §2.6's entry
// edges are grouped by. Said here rather than left to be noticed, which is
// the failure two rounds of review have already caught on this type.
//
// §8.1 also declares LostPackages, EntryEdgesRemoved, the module accounting,
// RootStillReachable and RootOwnersAfter. All are step 8's and none is here.
// RootAttribution is therefore the part of §8.1's per-root record that step 6
// can fill, and §8.1's opening rule - "One source of truth per fact. Views
// are derived, never stored in parallel" - says what step 8 must then do with
// it: build ImpactResult FROM these, never recompute R_X or the split
// alongside them.
//
// Not to be confused with §8.2's OwnershipResult, which carries a Complete
// and an UnresolvedBoundaries of its own for a SUBJECT of `who`: those are
// quantified over *unowned paths to that subject*, while these are quantified
// over *ownerless packages* in the target. The spec spells the difference
// into the field names - UnresolvedLocalBoundaries here, UnresolvedBoundaries
// there - and the two sets differ on a real graph: on
// testdata/localboundary this type's list is empty (nothing is ownerless)
// while `who corp.example/e` will have to name example.com/lb/tools, since a
// path to that subject is not root-owned. That last is derived from §4.8's
// `who` subsection and §8.2, not measured: nothing computes §8.2's quantity,
// which is step 11/12's to build.
//
// What it deliberately does NOT carry is step 8: no L_X, no
// REACH/LOST/SHARED partition, no module-level affected/fully-removed
// accounting, and no evaluation of §3.4's target-level identity. Step 6 does
// compute post-removal reachability, because §3.4 defines S_X on it and §4.8
// defines the retention split on S_X - but it computes nothing else from it.
//
// Not emitted in canonical JSON. §8 gives none of these quantities an
// emission rule, and §4.8's illustrative JSON block is a report shape for a
// command (§6.2) that does not exist yet; the field names a reporter will
// need (`ownership_complete`, `unresolved_local_boundaries`,
// `ownerless_external_packages`) are §4.8's, and the one §4.8 does not name -
// the S_X^local condition - is RetainedViaLocal above. This follows
// Graph.FirstPartyClosure and DirectRoot, which are also computed, stored
// unexported on collect.Result and left unemitted until a consumer needs a
// shape.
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
	// owner set: every path to them leaves F0 through an unresolved `local`
	// module, so no direct root owns them. Sorted. §8's field name; §4.8's
	// JSON key spells the restriction out as `ownerless_external_packages`,
	// and it is a restriction, not a widening - a first-party or `local`
	// package is never a member.
	OwnerlessPackages []PackageID

	// UnresolvedLocalBoundaries are the `local` modules that lie on those
	// ownerless paths (§4.8), sorted. A `local` module sitting downstream of
	// a direct root is not a boundary and is not listed, and neither is one
	// on the frontier whose surface is all root-owned - which is why this
	// list can be empty while some RetainedViaLocal is not (§4.8's own rule
	// that the two conditions are related but distinct).
	UnresolvedLocalBoundaries []ModuleID
}

// Package is one node.
type Package struct {
	ID       PackageID   `json:"id"`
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
