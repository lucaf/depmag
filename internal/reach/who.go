package reach

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lucaf/depmag/internal/model"
)

// WhoInput is what §13.1 steps 11-13 need: the values step 6 was given, step
// 6's own result, and the subject.
type WhoInput struct {
	// OwnerSetsInput is exactly what OwnerSets was called with. `who` walks the
	// same graph from the same frontier, and taking the same value is what
	// keeps the two from disagreeing about either.
	OwnerSetsInput

	// PathOf maps a package to its import path. Subject matching compares the
	// subject string against it, never against a PackageID: a synthetic test
	// variant's ID carries a bracketed suffix, and §10.3 forbids parsing it.
	// Every variant of one package shares its path, so a package subject names
	// all of them.
	PathOf map[model.PackageID]string

	// Attribution is step 6's result, and `who`'s only source for owners(p).
	// Owner sets already exist; this step reports them (§8.1: "One source of
	// truth per fact"). Its Complete and UnresolvedLocalBoundaries are NOT
	// read: they are quantified over ownerless packages, while §8.2's are over
	// unowned paths to the subject (see model.OwnershipResult).
	Attribution model.Attribution

	// Subject is the string the user typed. Kind is "" to auto-detect (§6.4),
	// or model.SubjectModule / model.SubjectPackage when --module or --package
	// named it.
	Subject string
	Kind    string

	// Restrict, when non-nil, narrows the subject to its REPORTED packages
	// after the subject has been resolved against the whole graph: under
	// --tests=only, the packages in P_test_only (§10.2). DistinctPackages,
	// the owners, their counts and their paths are then computed for the
	// restricted packages, each owner read off owners(p) as analysed in
	// G_test. Complete and UnresolvedBoundaries are not narrowed: they are a
	// yes/no about every path to the subject and the modules that answer it,
	// and a yes/no is not projected (the owner's ruling R4, recorded in
	// docs/implementation/DEFECTS.md D6). A result whose restricted subject is
	// empty carries no packages and no owners and is not Assert-ed, since
	// Assert requires a reachable subject package.
	Restrict func(model.PackageID) bool
}

// SubjectReason is why a subject produced no ownership result.
type SubjectReason string

const (
	// SubjectAmbiguous: the subject is both a reachable package and a
	// reachable module, and no kind was named (§6.4 precedence rule 3).
	SubjectAmbiguous SubjectReason = "ambiguous"
	// SubjectNotFound: nothing reachable matches (§6.4 rule 4), or nothing of
	// the kind that was named.
	SubjectNotFound SubjectReason = "not found"
	// SubjectNotExternal: the subject is reachable but is not external, so it
	// is not third-party surface and has no owner set (§2.3, §3.4).
	SubjectNotExternal SubjectReason = "not external"
)

// SubjectError reports a subject `who` cannot answer for. It carries facts,
// not wording: the text is the reporter's (§8.3).
type SubjectError struct {
	Reason  SubjectReason
	Subject string

	// Kind is the kind that was named, for SubjectNotFound ("" when
	// auto-detected), and the kind the subject resolved to, for
	// SubjectNotExternal.
	Kind string

	// OtherKindMatches is set for SubjectNotFound under a named kind when the
	// OTHER kind does match: `--package X` where X is only a reachable module.
	OtherKindMatches bool

	// Class is the subject's ownership class, for SubjectNotExternal. Empty
	// when the subject owns no module (the standard library).
	Class model.OwnershipClass

	// BothReadings is set when the subject is both a reachable package and a
	// reachable module and the error concerns both readings: SubjectAmbiguous,
	// and SubjectNotExternal when the two readings' classes differ.
	// PackageClass and ModuleClass are then each reading's class; an empty
	// PackageClass means the package belongs to no module.
	BothReadings              bool
	PackageClass, ModuleClass model.OwnershipClass

	// Near are reachable package and module paths either containing the
	// subject as a path prefix or contained in it, for SubjectNotFound -
	// §6.4's "near candidates if cheap to compute". Sorted, at most maxNear.
	Near []string
}

func (e *SubjectError) Error() string {
	return fmt.Sprintf("who subject %s: %s", e.Subject, e.Reason)
}

const maxNear = 5

// Who computes §8.2's OwnershipResult for one subject: §13.1 step 11 (reverse
// ownership with subject auto-detection), step 12 (the completeness of the
// removal condition) and step 13 (the shared-owner set).
//
//	subject resolution  §6.4: exact reachable package match, exact reachable
//	                    module match, both -> ambiguous, none -> not found.
//	                    Matched by membership in Reachable(T, G), never by
//	                    the shape of the string.
//	owners              { X : R_X ∩ subject ≠ ∅ }, read off step 6's owners(p)
//	complete            no path to a subject package leaves F0 other than
//	                    through an entry edge
//	boundaries          the `local` modules such a path leaves F0 through
//
// Completeness is quantified over PATHS TO THE SUBJECT, and that is the whole
// difference from step 6's Attribution.Complete, which is quantified over
// ownerless packages. A subject package can be owned (so it is not ownerless
// and step 6 lists no boundary for it) and still be reachable along a path no
// root controls - §4.8's "Too narrow" case, and its `who` example is exactly
// that: two root owners and one path through a local boundary. Reusing step
// 6's pair would report that removal condition as complete.
//
// The unowned paths are found the way step 6 finds boundaries, by a
// frontier-stopping walk from every place a walk can leave F0 without an entry
// edge (frontierExits). That is sound and complete by the last-crossing
// argument unresolvedBoundaries gives: for any path to a subject package, the
// last edge with its tail in F0 either enters an external package, in which
// case the path is that module's to control, or it does not, in which case the
// suffix is precisely such a walk. Equivalently - and internal/report's matrix
// test checks this independently - the subject is complete iff no subject
// package is reachable once EVERY direct root's entry edges are cut.
//
// Assert runs on every result before it is returned, as ImpactResult's does.
func Who(in WhoInput) (model.OwnershipResult, error) {
	class := func(id model.PackageID) (model.OwnershipClass, bool) {
		mid, ok := in.ModuleOf[id]
		if !ok {
			return "", false
		}
		c, ok := in.Ownership[mid]
		return c, ok
	}
	// Fail-closed, as in OwnerSets: external means EXACTLY model.External.
	isExternal := func(id model.PackageID) bool {
		c, ok := class(id)
		return ok && c == model.External
	}
	isLocal := func(id model.PackageID) bool {
		c, ok := class(id)
		return ok && c == model.Local
	}

	// Reachable(T, G), §3.2's `before`, over every class: a subject is
	// resolved against what the target reaches, not against what the
	// collection happens to carry, and not against the external projection
	// alone - a reachable first-party or `local` subject must be reported as
	// such, never as absent.
	before := reachableFrom(in.Seeds, in.Edges, nil)

	var byPath, byModule []model.PackageID
	for p := range before {
		if path, ok := in.PathOf[p]; ok && path == in.Subject {
			byPath = append(byPath, p)
		}
		if mid, ok := in.ModuleOf[p]; ok && string(mid) == in.Subject {
			byModule = append(byModule, p)
		}
	}
	model.SortIDs(byPath)
	model.SortIDs(byModule)

	classOnly := func(id model.PackageID) model.OwnershipClass { c, _ := class(id); return c }
	kind, subject, err := resolveSubject(in, byPath, byModule, before, isExternal, classOnly)
	if err != nil {
		return model.OwnershipResult{}, err
	}

	// A module has one class, and every variant of a package has its
	// package's module, so one non-external member decides the subject.
	for _, p := range subject {
		if !isExternal(p) {
			c, _ := class(p)
			return model.OwnershipResult{}, &SubjectError{
				Reason: SubjectNotExternal, Subject: in.Subject, Kind: kind, Class: c,
			}
		}
	}

	reported := subject
	if in.Restrict != nil {
		reported = nil
		for _, p := range subject {
			if in.Restrict(p) {
				reported = append(reported, p)
			}
		}
	}

	out := model.OwnershipResult{
		SubjectKind:      kind,
		Subject:          in.Subject,
		DistinctPackages: reported,
	}

	// Owners: step 6's owners(p), aggregated over the subject's reported
	// packages.
	reached := map[model.ModuleID]int{}
	for _, p := range reported {
		for _, o := range in.Attribution.Owners[p] {
			reached[o]++
		}
	}
	rootOf := make(map[model.ModuleID]model.DirectRoot, len(in.Roots))
	for _, r := range in.Roots {
		rootOf[r.Module] = r
	}
	owners := make([]model.ModuleID, 0, len(reached))
	for m := range reached {
		owners = append(owners, m)
	}
	model.SortIDs(owners)

	isSubject := make(map[model.PackageID]bool, len(reported))
	for _, p := range reported {
		isSubject[p] = true
	}
	for _, m := range owners {
		r, ok := rootOf[m]
		if !ok {
			return model.OwnershipResult{}, fmt.Errorf("internal invariant violated (not a user "+
				"error): %s owns a package of subject %s but is not a direct root", m, in.Subject)
		}
		heads := make([]model.PackageID, 0, len(r.EntryEdges))
		for _, e := range r.EntryEdges {
			heads = append(heads, e.To)
		}
		path := frontierShortestPath(heads, in.Edges, in.F0, isSubject)
		if path == nil {
			return model.OwnershipResult{}, fmt.Errorf("internal invariant violated (not a user "+
				"error): owners(p) names %s for subject %s, but no frontier-stopping walk from "+
				"its entry edges reaches the subject; owners(p) and R_X disagree", m, in.Subject)
		}
		out.Owners = append(out.Owners, model.OwnerResult{
			Root:                   m,
			SubjectPackagesReached: reached[m],
			ShortestPath:           path,
		})
	}
	out.RequiresAllOwnershipPaths = len(out.Owners) >= 2

	// Unowned paths to THIS subject, and the boundaries they leave F0 through.
	local, other := frontierExits(in.OwnerSetsInput, isLocal, isExternal)
	out.UnresolvedBoundaries = boundariesReaching(in.OwnerSetsInput, isExternal, local, subject)
	unnamed := false
	if len(other) > 0 {
		walk := frontierReach(other, in.Edges, in.F0, isExternal)
		for _, p := range subject {
			if walk[p] {
				unnamed = true
				break
			}
		}
	}
	out.Complete = len(out.UnresolvedBoundaries) == 0 && !unnamed

	if len(reported) == 0 && in.Restrict != nil {
		return out, nil
	}
	if err := out.Assert(); err != nil {
		return model.OwnershipResult{}, err
	}
	return out, nil
}

// resolveSubject is §6.4's precedence, over the reachable packages whose import
// path, and whose module, equal the subject string.
func resolveSubject(
	in WhoInput,
	byPath, byModule []model.PackageID,
	before map[model.PackageID]bool,
	isExternal func(model.PackageID) bool,
	class func(model.PackageID) model.OwnershipClass,
) (string, []model.PackageID, error) {
	notFound := func(kind string, other bool) error {
		return &SubjectError{
			Reason: SubjectNotFound, Subject: in.Subject, Kind: kind,
			OtherKindMatches: other, Near: near(in, before),
		}
	}
	switch in.Kind {
	case model.SubjectPackage:
		if len(byPath) == 0 {
			return "", nil, notFound(model.SubjectPackage, len(byModule) > 0)
		}
		return model.SubjectPackage, byPath, nil
	case model.SubjectModule:
		if len(byModule) == 0 {
			return "", nil, notFound(model.SubjectModule, len(byPath) > 0)
		}
		return model.SubjectModule, byModule, nil
	case "":
		switch {
		case len(byPath) > 0 && len(byModule) > 0:
			// Both readings exist, and their classes are read separately: each
			// from the module the Go command attributed its packages to
			// (ModuleOf, from each record's Module). Nothing here assumes the
			// two agree, because they need not. The Go command places a
			// package in the module whose directory holds its files, and a
			// nested module's directory is excluded from its parent, so
			// package P can belong to module Q while a module P with no
			// package at its own root is also in the build: testdata/mixedclass
			// (first-party package, external module) and testdata/mixedlocal
			// (first-party package, `local` module).
			//
			// The class is checked before ambiguity is reported, a departure
			// from §6.4 rule 3's literal order that the owner ruled on (O4 in
			// docs/decisions/PENDING-DECISIONS.md):
			//   - both external: ambiguous, as before;
			//   - neither external, one class: resolved as the module, and
			//     Who's class check refuses it directly;
			//   - neither external, two classes: refused, naming both;
			//   - one external: ambiguous, and the reporter offers a command
			//     for the external reading only.
			pe, me := anyExternal(isExternal, byPath), anyExternal(isExternal, byModule)
			pc, mc := class(byPath[0]), class(byModule[0])
			switch {
			case pe && me:
				return "", nil, &SubjectError{Reason: SubjectAmbiguous, Subject: in.Subject,
					BothReadings: true, PackageClass: pc, ModuleClass: mc}
			case !pe && !me && pc == mc:
				return model.SubjectModule, byModule, nil
			case !pe && !me:
				return "", nil, &SubjectError{Reason: SubjectNotExternal, Subject: in.Subject,
					Kind: model.SubjectModule, Class: mc,
					BothReadings: true, PackageClass: pc, ModuleClass: mc}
			default:
				return "", nil, &SubjectError{Reason: SubjectAmbiguous, Subject: in.Subject,
					BothReadings: true, PackageClass: pc, ModuleClass: mc}
			}
		case len(byPath) > 0:
			return model.SubjectPackage, byPath, nil
		case len(byModule) > 0:
			return model.SubjectModule, byModule, nil
		default:
			return "", nil, notFound("", false)
		}
	default:
		return "", nil, fmt.Errorf("internal error (not a user error): subject kind %q is "+
			"neither %q nor %q", in.Kind, model.SubjectModule, model.SubjectPackage)
	}
}

func anyExternal(isExternal func(model.PackageID) bool, sets ...[]model.PackageID) bool {
	for _, s := range sets {
		for _, p := range s {
			if isExternal(p) {
				return true
			}
		}
	}
	return false
}

// near lists reachable package and module paths related to the subject by a
// path-segment prefix in either direction: a package of a module the subject
// names too little of, or a module the subject is a package of. One pass over
// the reachable set, which is what makes it cheap enough for §6.4 to ask for.
func near(in WhoInput, before map[model.PackageID]bool) []string {
	related := func(c string) bool {
		return c != "" && c != in.Subject &&
			(strings.HasPrefix(c, in.Subject+"/") || strings.HasPrefix(in.Subject, c+"/"))
	}
	set := map[string]bool{}
	for p := range before {
		if path := in.PathOf[p]; related(path) {
			set[path] = true
		}
		if mid := string(in.ModuleOf[p]); related(mid) {
			set[mid] = true
		}
	}
	out := make([]string, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	sort.Strings(out)
	if len(out) > maxNear {
		out = out[:maxNear]
	}
	return out
}

// frontierShortestPath is a breadth-first form of frontierReach's walk: from
// heads, refusing to expand any package in f0, it returns one shortest path to
// a package in target, or nil if the walk reaches none.
//
// It must be the frontier-stopping walk and not plain reachability, for the
// reason R_X is (ADR-0004 rule 1): a path that re-enters F0 and leaves again
// leaves through another root's entry edge, so it is that root's path, and
// showing it under this owner would explain a route this owner's removal does
// not cut. testdata/reentry ./cmd/direct is the graph where the two differ.
//
// Deterministic: heads, and each package's imports, are visited in ID order,
// so among equally short paths the one found first in that order is returned.
func frontierShortestPath(
	heads []model.PackageID,
	edges map[model.PackageID][]model.PackageID,
	f0 map[model.PackageID]bool,
	target map[model.PackageID]bool,
) []model.PackageID {
	hs := append([]model.PackageID(nil), heads...)
	model.SortIDs(hs)

	parent := map[model.PackageID]model.PackageID{}
	seen := map[model.PackageID]bool{}
	var queue []model.PackageID
	for _, h := range hs {
		if f0[h] || seen[h] {
			continue
		}
		seen[h] = true
		queue = append(queue, h)
	}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		if target[id] {
			var path []model.PackageID
			for p := id; ; {
				path = append(path, p)
				q, ok := parent[p]
				if !ok {
					break
				}
				p = q
			}
			for l, r := 0, len(path)-1; l < r; l, r = l+1, r-1 {
				path[l], path[r] = path[r], path[l]
			}
			return path
		}
		next := append([]model.PackageID(nil), edges[id]...)
		model.SortIDs(next)
		for _, n := range next {
			if f0[n] || seen[n] {
				continue
			}
			seen[n] = true
			parent[n] = id
			queue = append(queue, n)
		}
	}
	return nil
}
