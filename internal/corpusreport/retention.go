package main

import "errors"

// Retention is §14.1's classification of one target's direct roots. Reused
// from candidate/corpus-report at e6793a69 after inspection, with its
// proof; TestRetentionAgreesWithImpact holds it to the analyzer's own
// RootStillReachable and RootOwnersAfter on internal/collect's fixture
// matrix.
//
// §14.1 defines retention as §3.3's RootStillReachable: "a direct root is
// retained ⟺ after cutting its entry edges, at least one package of that
// module is still reachable", with two causes, "retained through another
// root" and "retained through no other root", of which "Only the first
// counts as co-ownership". A surface document does not emit
// root_still_reachable or root_owners_after (§8.4 puts them in the impact
// payload), so they are read off what it does emit, the owner sets:
// owners(p) is "the roots whose `reachable_packages` contain `p`" (§8.4).
//
// Through another root. §3.3's RootOwnersAfter is
// { Y ≠ X : ∃ p ∈ after, module(p) = X, Y ∈ owners(p) }. Every p in some R_Y
// with Y ≠ X is in `after`: the path that reaches it is a first-party-only
// path to the tail of one of Y's entry edges, that edge, and a walk that
// expands no package of F0 and so crosses no further entry edge, and cutting
// E_X removes none of it. So RootOwnersAfter is non-empty exactly when some
// other root's reachable_packages hold a package of X's module.
//
// Through no other root, which the reports label "via local".
// With ownership complete every reachable external package has an owner.
// A package of X in `after` owned by no other root is therefore owned
// by X alone, so it is in R_X ∩ after = S_X and not in S_X^root:
// it is in X's retained_via_local. That field holds what X retains through
// no other direct root, whatever retains it, and its name is no evidence
// of a `local` module (§4.8). So X is retained through no other root
// exactly when X's retained_via_local holds a package of X's module
// and no other root's reachable_packages do. With ownership incomplete
// an ownerless package of X can survive without appearing in any row,
// so the classification is refused there; §14.1 excludes such targets anyway.
//
// Not S_X. Whether X's own retained_by_root holds a package of X is a
// different and weaker question: a package of X that X's own
// frontier-stopping walk never records can survive the cut while S_X lacks it
// (internal/model/model.go, RootStillReachable). OwnInRetainedByRoot counts
// that weaker reading so that the difference is visible, and nothing is
// computed from it.
type Retention struct {
	Roots int
	// ThroughAnotherRoot is the co-owned roots, §14.1's phenomenon.
	ThroughAnotherRoot int
	// LocalOnly is the roots retained through no other root, only along paths
	// no direct root controls: an unresolved local, or another origin (§4.8,
	// §14.1). Not co-ownership.
	LocalOnly int
	// NotRetained is the roots whose module is unreachable after the cut.
	NotRetained int
	// WithLocal is the roots with a non-empty S_X^local, whatever their
	// own module's fate.
	WithLocal int
	// OwnInRetainedByRoot is the roots whose retained_by_root holds a
	// package of their own module; diagnostic only.
	OwnInRetainedByRoot int
}

var errIncomplete = errors.New("ownership_complete is false: §14.1 excludes the target and retention is not classified")

// The three classes a direct root falls in.
const (
	throughAnotherRoot = "through_another_root"
	localOnly          = "local_only"
	notRetained        = "not_retained"
)

// RootClass is one direct root's classification, with the two facts beside
// it that are reported and not classified.
type RootClass struct {
	Class               string
	WithLocal           bool
	OwnInRetainedByRoot bool
}

// classify gives every direct root of a document its class, by root. Its
// refusals are conditions of check "retention": incomplete ownership, and a
// package named in a root row that surface.packages does not record, at each
// of the three places a row names packages.
func classify(d *Doc) (map[string]RootClass, error) {
	if !d.OwnershipComplete {
		return nil, refuse("retention", "incomplete", "%v", errIncomplete)
	}
	// reachers[M] is the roots whose reachable_packages hold a package of
	// module M: the owners of M's packages.
	reachers := map[string]map[string]bool{}
	for _, r := range d.Roots {
		for _, p := range r.Reachable {
			m, ok := d.Module[p]
			if !ok {
				return nil, refuse("retention", "unknown-reachable", "package %s is in %s's reachable_packages but not in surface.packages", p, r.Root)
			}
			if reachers[m] == nil {
				reachers[m] = map[string]bool{}
			}
			reachers[m][r.Root] = true
		}
	}
	out := map[string]RootClass{}
	for _, r := range d.Roots {
		other := false
		for y := range reachers[r.Root] {
			if y != r.Root {
				other = true
			}
		}
		viaLocal, inRoot := false, false
		for _, p := range r.RetainedViaLocal {
			m, ok := d.Module[p]
			if !ok {
				return nil, refuse("retention", "unknown-retained-via-local", "package %s is in %s's retained_via_local but not in surface.packages", p, r.Root)
			}
			viaLocal = viaLocal || m == r.Root
		}
		for _, p := range r.RetainedByRoot {
			m, ok := d.Module[p]
			if !ok {
				return nil, refuse("retention", "unknown-retained-by-root", "package %s is in %s's retained_by_root but not in surface.packages", p, r.Root)
			}
			inRoot = inRoot || m == r.Root
		}
		c := RootClass{Class: notRetained, WithLocal: len(r.RetainedViaLocal) > 0, OwnInRetainedByRoot: inRoot}
		if viaLocal {
			c.Class = localOnly
		}
		if other {
			c.Class = throughAnotherRoot
		}
		out[r.Root] = c
	}
	return out, nil
}

// retention counts a document's roots by class.
func retention(d *Doc) (Retention, error) {
	classes, err := classify(d)
	if err != nil {
		return Retention{}, err
	}
	ret := Retention{Roots: len(d.Roots)}
	for _, c := range classes {
		switch c.Class {
		case throughAnotherRoot:
			ret.ThroughAnotherRoot++
		case localOnly:
			ret.LocalOnly++
		default:
			ret.NotRetained++
		}
		if c.WithLocal {
			ret.WithLocal++
		}
		if c.OwnInRetainedByRoot {
			ret.OwnInRetainedByRoot++
		}
	}
	return ret, nil
}
