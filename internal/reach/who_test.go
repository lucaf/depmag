package reach

import (
	"errors"
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// Constructed graphs for §13.1 steps 11-13 (§6.4, §4.8, §8.2): `who`.
//
// Built directly, for the reason owners_test.go gives, and fed through
// OwnerSets and DirectRoots rather than with hand-written owner sets, so that
// `who` is exercised on exactly the step-6 values it is specified to read.
// internal/collect's who_test.go pins the same function on real graphs.

// whoOn derives step 7's roots and step 6's attribution from a graph and asks
// `who` about one subject. Every package's import path is its ID: nothing here
// is a test variant.
func whoOn(t *testing.T, in OwnerSetsInput, subject, kind string) (model.OwnershipResult, error) {
	t.Helper()
	in = withRoots(in)
	pathOf := map[model.PackageID]string{}
	add := func(p model.PackageID) { pathOf[p] = string(p) }
	for p, next := range in.Edges {
		add(p)
		for _, q := range next {
			add(q)
		}
	}
	for _, s := range in.Seeds {
		add(s)
	}
	return Who(WhoInput{
		OwnerSetsInput: in,
		PathOf:         pathOf,
		Attribution:    OwnerSets(in),
		Subject:        subject,
		Kind:           kind,
	})
}

// withRoots fills Roots from step 7, as Collect does before step 6 runs.
func withRoots(in OwnerSetsInput) OwnerSetsInput {
	in.Roots = DirectRoots(RootsInput{
		F0: in.F0, Edges: in.Edges, ModuleOf: in.ModuleOf, Ownership: in.Ownership,
	})
	return in
}

func owners(o model.OwnershipResult) []model.ModuleID {
	out := make([]model.ModuleID, 0, len(o.Owners))
	for _, ow := range o.Owners {
		out = append(out, ow.Root)
	}
	return out
}

// TestWhoIsIncompleteWhereAttributionIsComplete is §4.8's `who` example:
//
//	app -> a (A)    a -> y
//	app -> b (B)    b -> y
//	app -> l (local) l -> y
//
// "shared by 2 direct roots", and "1 path to this subject passes through an
// unresolved local boundary". y has two owners, so it is not ownerless:
// step 6's Attribution is Complete and lists no boundary, and after cutting
// either root y survives through the other, so no S_X^local is non-empty.
// §8.2's result must still be incomplete and name l's module. Reading
// Attribution's pair instead - the substitution §8 declares two types to
// prevent - reports Complete and names nothing.
func TestWhoIsIncompleteWhereAttributionIsComplete(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"a", "b", "l"},
			"a":   {"y"},
			"b":   {"y"},
			"l":   {"y"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "a": moduleExt, "b": moduleExt2, "l": moduleLoc, "y": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
			moduleExt3: model.External, moduleLoc: model.Local,
		},
		Seeds: []model.PackageID{"app"},
	}

	att := OwnerSets(withRoots(in))
	if !att.Complete || len(att.UnresolvedLocalBoundaries) != 0 {
		t.Fatalf("precondition: Attribution.Complete = %v, UnresolvedLocalBoundaries = %v; want "+
			"complete and empty, or this graph cannot separate the two types",
			att.Complete, att.UnresolvedLocalBoundaries)
	}
	for _, r := range att.Roots {
		if len(r.RetainedViaLocal) != 0 {
			t.Fatalf("precondition: %s retains %v via local", r.Module, r.RetainedViaLocal)
		}
	}

	o, err := whoOn(t, in, string(moduleExt3), "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(owners(o), []model.ModuleID{moduleExt, moduleExt2}) {
		t.Errorf("owners = %v, want [%s %s]", owners(o), moduleExt, moduleExt2)
	}
	if !o.RequiresAllOwnershipPaths {
		t.Error("RequiresAllOwnershipPaths = false with two owners")
	}
	if o.Complete {
		t.Error("Complete = true: app -> l -> y is a path to the subject no root controls (§4.8)")
	}
	if !slices.Equal(o.UnresolvedBoundaries, []model.ModuleID{moduleLoc}) {
		t.Errorf("UnresolvedBoundaries = %v, want [%s]", o.UnresolvedBoundaries, moduleLoc)
	}
}

// TestWhoResolvesByMembershipNotByShape is §6.4's precedence and its rule that
// "Subject kind is never inferred from path shape or slash count".
//
// The graph puts both kinds at every depth. With one slash, corp.example/q is
// only a package (of module corp.example) while corp.example/y is only a
// module; with two, corp.example/y/p1 is only a package while
// corp.example/m/n is only a module; with none, corp.example is a module. Any
// rule reading the kind off the string gets at least one of each pair wrong.
// corp.example/a is both, and must be refused as ambiguous.
func TestWhoResolvesByMembershipNotByShape(t *testing.T) {
	const (
		modRoot = model.ModuleID("corp.example")
		modA    = model.ModuleID("corp.example/a")
		modY    = model.ModuleID("corp.example/y")
		modMN   = model.ModuleID("corp.example/m/n")
	)
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app":            {"corp.example/q", "corp.example/a"},
			"corp.example/a": {"corp.example/y/p1", "corp.example/m/n/p"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app":                moduleFP,
			"corp.example/q":     modRoot,
			"corp.example/a":     modA,
			"corp.example/y/p1":  modY,
			"corp.example/m/n/p": modMN,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, modRoot: model.External, modA: model.External,
			modY: model.External, modMN: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	for _, c := range []struct {
		subject, kind string
		pkgs          []model.PackageID
	}{
		{"corp.example/q", model.SubjectPackage, []model.PackageID{"corp.example/q"}},
		{"corp.example/y", model.SubjectModule, []model.PackageID{"corp.example/y/p1"}},
		{"corp.example/y/p1", model.SubjectPackage, []model.PackageID{"corp.example/y/p1"}},
		{"corp.example/m/n", model.SubjectModule, []model.PackageID{"corp.example/m/n/p"}},
		{"corp.example", model.SubjectModule, []model.PackageID{"corp.example/q"}},
	} {
		o, err := whoOn(t, in, c.subject, "")
		if err != nil {
			t.Errorf("%s: %v", c.subject, err)
			continue
		}
		if o.SubjectKind != c.kind || !slices.Equal(o.DistinctPackages, c.pkgs) {
			t.Errorf("%s resolved as %s %v, want %s %v", c.subject, o.SubjectKind,
				o.DistinctPackages, c.kind, c.pkgs)
		}
	}

	_, err := whoOn(t, in, "corp.example/a", "")
	var se *SubjectError
	if !errors.As(err, &se) || se.Reason != SubjectAmbiguous {
		t.Errorf("corp.example/a: %v, want ambiguous (§6.4 rule 3)", err)
	}

	// Not found, with the near candidate a prefix relation finds.
	_, err = whoOn(t, in, "corp.example/zz", "")
	if !errors.As(err, &se) || se.Reason != SubjectNotFound {
		t.Fatalf("corp.example/zz: %v, want not found (§6.4 rule 4)", err)
	}
	if !slices.Contains(se.Near, "corp.example") {
		t.Errorf("near candidates %v omit corp.example, the module the subject would sit in", se.Near)
	}

	// An unknown kind is a caller's bug, not a user's subject.
	if _, err := whoOn(t, in, "corp.example/q", "directory"); err == nil || errors.As(err, &se) {
		t.Errorf("an unknown kind must be an internal error, got %v", err)
	}
}

// TestWhoReportsANonExternalSubject: a package that owns no module (the
// standard library) and a first-party package are reachable, are reported as
// such, and are not third-party surface.
func TestWhoReportsANonExternalSubject(t *testing.T) {
	in := OwnerSetsInput{
		F0:        map[model.PackageID]bool{"app": true, "app/lib": true},
		Edges:     map[model.PackageID][]model.PackageID{"app": {"fmt", "app/lib"}},
		ModuleOf:  map[model.PackageID]model.ModuleID{"app": moduleFP, "app/lib": moduleFP},
		Ownership: firstPartyOnly(moduleFP),
		Seeds:     []model.PackageID{"app"},
	}
	for subject, class := range map[string]model.OwnershipClass{
		"fmt":     "",
		"app/lib": model.FirstParty,
	} {
		_, err := whoOn(t, in, subject, model.SubjectPackage)
		var se *SubjectError
		if !errors.As(err, &se) || se.Reason != SubjectNotExternal || se.Class != class {
			t.Errorf("%s: %v, want not external with class %q", subject, err, class)
		}
	}
}

// TestWhoShortestPathStaysOnTheFrontierWalk: the path shown under an owner is
// one that owner's removal cuts. x reaches y two ways - x -> f -> y through
// f ∈ F0, and x -> m -> n -> y outside it. The first is shorter and is Y's
// path, not X's: f -> y is Y's entry edge. Plain breadth-first search would
// show it under X.
func TestWhoShortestPathStaysOnTheFrontierWalk(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true, "f": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"x", "f"},
			"x":   {"f", "m"},
			"m":   {"n"},
			"n":   {"y"},
			"f":   {"y"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{
			"app": moduleFP, "f": moduleFP, "x": moduleExt, "m": moduleExt2, "n": moduleExt2, "y": moduleExt3,
		},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External, moduleExt2: model.External,
			moduleExt3: model.External,
		},
		Seeds: []model.PackageID{"app"},
	}
	o, err := whoOn(t, in, "y", model.SubjectPackage)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(owners(o), []model.ModuleID{moduleExt, moduleExt3}) {
		t.Fatalf("owners = %v, want [%s %s]", owners(o), moduleExt, moduleExt3)
	}
	want := map[model.ModuleID][]model.PackageID{
		moduleExt:  {"x", "m", "n", "y"},
		moduleExt3: {"y"},
	}
	for _, ow := range o.Owners {
		if !slices.Equal(ow.ShortestPath, want[ow.Root]) {
			t.Errorf("%s's path = %v, want %v", ow.Root, ow.ShortestPath, want[ow.Root])
		}
	}
}

// TestWhoCompletenessFailsClosedOnAStartNoBoundaryNames: a seed outside F0
// that reaches the subject is an unowned path with no `local` module on it to
// name. Collect produces one where a matched standard-library package imports
// external code, as an overlay can make it (§4.8, ADR-0016's F5): the origin
// is then the matched package. `who` must report such a subject incomplete,
// and name that origin, rather than read an empty boundary list as "complete".
func TestWhoCompletenessFailsClosedOnAStartNoBoundaryNames(t *testing.T) {
	in := OwnerSetsInput{
		F0: map[model.PackageID]bool{"app": true},
		Edges: map[model.PackageID][]model.PackageID{
			"app": {"e"},
			"s":   {"e"},
		},
		ModuleOf: map[model.PackageID]model.ModuleID{"app": moduleFP, "e": moduleExt},
		Ownership: map[model.ModuleID]model.OwnershipClass{
			moduleFP: model.FirstParty, moduleExt: model.External,
		},
		Seeds: []model.PackageID{"app", "s"},
	}
	o, err := whoOn(t, in, "e", model.SubjectPackage)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(owners(o), []model.ModuleID{moduleExt}) {
		t.Errorf("owners = %v, want [%s]", owners(o), moduleExt)
	}
	if o.Complete || len(o.UnresolvedBoundaries) != 0 {
		t.Errorf("Complete = %v, boundaries = %v; want incomplete with no boundary to name",
			o.Complete, o.UnresolvedBoundaries)
	}
	if want := []model.Origin{{Kind: model.OriginMatched, Path: "s"}}; !slices.Equal(o.UnownedPathOrigins, want) {
		t.Errorf("origins = %v, want %v", o.UnownedPathOrigins, want)
	}
}

// TestOwnershipResultAssertRejectsEachViolation: one broken invariant per
// case, so a removed branch in Assert fails exactly one of them.
func TestOwnershipResultAssertRejectsEachViolation(t *testing.T) {
	good := func() model.OwnershipResult {
		return model.OwnershipResult{
			SubjectKind:      model.SubjectModule,
			Subject:          "y",
			DistinctPackages: []model.PackageID{"y/p1", "y/p2"},
			Owners: []model.OwnerResult{
				{Root: "a", SubjectPackagesReached: 1, ShortestPath: []model.PackageID{"a", "y/p1"}},
				{Root: "b", SubjectPackagesReached: 2, ShortestPath: []model.PackageID{"b", "y/p2"}},
			},
			RequiresAllOwnershipPaths: true,
			Complete:                  true,
		}
	}
	if err := good().Assert(); err != nil {
		t.Fatalf("the valid result is rejected: %v", err)
	}
	for name, breakIt := range map[string]func(*model.OwnershipResult){
		"unknown kind":             func(r *model.OwnershipResult) { r.SubjectKind = "directory" },
		"no subject package":       func(r *model.OwnershipResult) { r.DistinctPackages = nil },
		"owner reaching nothing":   func(r *model.OwnershipResult) { r.Owners[0].SubjectPackagesReached = 0 },
		"owner reaching too many":  func(r *model.OwnershipResult) { r.Owners[1].SubjectPackagesReached = 3 },
		"path not ending at y":     func(r *model.OwnershipResult) { r.Owners[0].ShortestPath = []model.PackageID{"a"} },
		"empty path":               func(r *model.OwnershipResult) { r.Owners[0].ShortestPath = nil },
		"requires-all, one owner":  func(r *model.OwnershipResult) { r.Owners = r.Owners[:1] },
		"not requires-all, two":    func(r *model.OwnershipResult) { r.RequiresAllOwnershipPaths = false },
		"complete with no owner":   func(r *model.OwnershipResult) { r.Owners = nil; r.RequiresAllOwnershipPaths = false },
		"complete with a boundary": func(r *model.OwnershipResult) { r.UnresolvedBoundaries = []model.ModuleID{"l"} },
	} {
		r := good()
		breakIt(&r)
		if err := r.Assert(); err == nil {
			t.Errorf("%s: Assert accepted %+v", name, r)
		}
	}
}
