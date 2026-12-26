package collect

import (
	"errors"
	"testing"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// Fixtures for spec §6.4, §4.8's "`who` under incomplete attribution" and
// §8.2, over real `go list` graphs (§13.1 steps 11-13). internal/reach's
// who_test.go pins the same function on constructed graphs, including inputs
// no Go build produces.
//
// Every expected value below was derived by hand, from the fixture's own
// import graph (its .go files and vendor/modules.txt) and the specification's
// definitions: R_X (§3.4), owners(p) and completeness (§4.8, §8.2), subject
// resolution and the shortest path (§6.4), and the ownership classes (§4.3).
// They come from those definitions, not from any one section's worked
// example. One exception: the outcome
// TestWhoReportsAReachableSubjectThatIsNotExternal expects for a non-external
// subject is owner ruling O4 (docs/decisions/PENDING-DECISIONS.md), not yet the spec.
// They were not read off the code under test and are not called
// measured. They were also compared with `depmag who` output; that comparison
// runs the code under test, so it shows agreement, not correctness.

func whoOf(t *testing.T, res *Result, subject, kind string) model.OwnershipResult {
	t.Helper()
	o, err := res.Who(subject, kind)
	if err != nil {
		t.Fatalf("who %s (kind %q): %v", subject, kind, err)
	}
	return o
}

func whoErr(t *testing.T, res *Result, subject, kind string) *reach.SubjectError {
	t.Helper()
	o, err := res.Who(subject, kind)
	var se *reach.SubjectError
	if !errors.As(err, &se) {
		t.Fatalf("who %s (kind %q): want a *reach.SubjectError, got result %+v, error %v",
			subject, kind, o, err)
	}
	return se
}

func ownerRoots(o model.OwnershipResult) []string {
	out := make([]string, 0, len(o.Owners))
	for _, ow := range o.Owners {
		out = append(out, string(ow.Root))
	}
	return out
}

func ownerCounts(o model.OwnershipResult) map[string]int {
	out := map[string]int{}
	for _, ow := range o.Owners {
		out[string(ow.Root)] = ow.SubjectPackagesReached
	}
	return out
}

func ownerPath(t *testing.T, o model.OwnershipResult, root string) []string {
	t.Helper()
	for _, ow := range o.Owners {
		if string(ow.Root) == root {
			return pkgStrings(ow.ShortestPath)
		}
	}
	t.Fatalf("%s is not an owner of %s; owners %v", root, o.Subject, ownerRoots(o))
	return nil
}

// TestWhoSharedOwnerFixture pins §11.4 on its fixture, testdata/sharedmodule:
//
//	A -> Y/p1     B -> Y/p2
//
//	who Y:
//	  owners: A, B
//	  removal condition: no single path elimination removes Y
//	  Y reachable packages: 2   (A reaches 1, B reaches 1)
//
// Before `who` existed, TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots
// pinned only the graph fact underneath these - the per-package owner sets -
// and derived "owners: A, B" in test code. None of the three expectations was
// pinned on a result production code computes. Here each one is: "owners: A,
// B" by Owners; "no single path elimination removes Y" by
// RequiresAllOwnershipPaths together with Complete, which is what makes the
// shared sentence the one rendered (internal/report's
// TestWhoScreensTakeTheSpecsShapes pins its words); and "2 (A reaches 1, B
// reaches 1)" by DistinctPackages and each owner's SubjectPackagesReached.
//
// corp.example/y has no package at its own path, so the subject auto-detects
// as a module (§6.4 precedence rule 2).
func TestWhoSharedOwnerFixture(t *testing.T) {
	res := collectFixture(t, "sharedmodule", Options{Patterns: []string{"./cmd/app"}})
	o := whoOf(t, res, "corp.example/y", "")

	if o.SubjectKind != model.SubjectModule {
		t.Errorf("SubjectKind = %q, want %q: corp.example/y is a reachable module and no "+
			"reachable package has that path (§6.4 rule 2)", o.SubjectKind, model.SubjectModule)
	}
	assertSet(t, "owners of corp.example/y (§11.4: owners: A, B)", ownerRoots(o),
		[]string{"corp.example/a", "corp.example/b"})
	if !o.RequiresAllOwnershipPaths {
		t.Error("RequiresAllOwnershipPaths = false; §11.4: no single path elimination removes Y")
	}
	if !o.Complete {
		t.Errorf("Complete = false (boundaries %v); every path to y is root-owned here",
			o.UnresolvedBoundaries)
	}
	assertSet(t, "DistinctPackages (§11.4: Y reachable packages: 2)", pkgStrings(o.DistinctPackages),
		[]string{"corp.example/y/p1", "corp.example/y/p2"})
	if got := ownerCounts(o); got["corp.example/a"] != 1 || got["corp.example/b"] != 1 {
		t.Errorf("per-owner counts = %v, want A reaches 1, B reaches 1 (§11.4)", got)
	}
	assertSet(t, "A's path", ownerPath(t, o, "corp.example/a"),
		[]string{"corp.example/a", "corp.example/y/p1"})
	assertSet(t, "B's path", ownerPath(t, o, "corp.example/b"),
		[]string{"corp.example/b", "corp.example/y/p2"})
}

// TestWhoPackageQueryIsExactPackageOwnership is §11's "reverse package query |
// exact package ownership" row, on the same graph as §11.4: the MODULE
// corp.example/y is shared by two roots, while each of its packages has one.
// A package query that answered with the module's owners would pass a test
// written on a graph where the two coincide.
func TestWhoPackageQueryIsExactPackageOwnership(t *testing.T) {
	res := collectFixture(t, "sharedmodule", Options{Patterns: []string{"./cmd/app"}})
	for pkg, owner := range map[string]string{
		"corp.example/y/p1": "corp.example/a",
		"corp.example/y/p2": "corp.example/b",
	} {
		o := whoOf(t, res, pkg, "")
		if o.SubjectKind != model.SubjectPackage {
			t.Errorf("%s: SubjectKind = %q, want %q (§6.4 rule 1)", pkg, o.SubjectKind, model.SubjectPackage)
		}
		assertSet(t, pkg+" owners", ownerRoots(o), []string{owner})
		assertSet(t, pkg+" DistinctPackages", pkgStrings(o.DistinctPackages), []string{pkg})
		if o.RequiresAllOwnershipPaths || !o.Complete {
			t.Errorf("%s: RequiresAllOwnershipPaths = %v, Complete = %v; want a complete "+
				"sole-owned result", pkg, o.RequiresAllOwnershipPaths, o.Complete)
		}
	}
}

// TestWhoSoleOwnedModule is §11's "reverse sole-owned module | one owner" row.
// testdata/partialmodule's corp.example/h is reached only through
// a -> y/p1 -> h. The module path is also a package path, so --module names it.
func TestWhoSoleOwnedModule(t *testing.T) {
	res := collectFixture(t, "partialmodule", Options{Patterns: []string{"./cmd/app"}})
	o := whoOf(t, res, "corp.example/h", model.SubjectModule)
	assertSet(t, "owners of corp.example/h", ownerRoots(o), []string{"corp.example/a"})
	if o.RequiresAllOwnershipPaths || !o.Complete {
		t.Errorf("RequiresAllOwnershipPaths = %v, Complete = %v; want a complete sole-owned result",
			o.RequiresAllOwnershipPaths, o.Complete)
	}
	assertSet(t, "a's path", ownerPath(t, o, "corp.example/a"),
		[]string{"corp.example/a", "corp.example/y/p1", "corp.example/h"})
}

// TestWhoAmbiguousSubjectDemandsAKind is §11's "ambiguous module/package
// subject | explicit disambiguation demanded" row, and §6.4 rule 3: "both
// match -> report ambiguity, require --package / --module".
//
// corp.example/a in testdata/sharedmodule is both: module corp.example/a has a
// package at its own path. Named either way, it answers.
func TestWhoAmbiguousSubjectDemandsAKind(t *testing.T) {
	res := collectFixture(t, "sharedmodule", Options{Patterns: []string{"./cmd/app"}})
	if e := whoErr(t, res, "corp.example/a", ""); e.Reason != reach.SubjectAmbiguous {
		t.Errorf("reason = %q, want %q (§6.4 rule 3)", e.Reason, reach.SubjectAmbiguous)
	}
	for _, kind := range []string{model.SubjectModule, model.SubjectPackage} {
		o := whoOf(t, res, "corp.example/a", kind)
		if o.SubjectKind != kind {
			t.Errorf("--%s: SubjectKind = %q", kind, o.SubjectKind)
		}
		assertSet(t, "--"+kind+" owners", ownerRoots(o), []string{"corp.example/a"})
	}
}

// TestWhoAmbiguousNonExternalNameIsAnsweredDirectly: when a name is both a
// reachable module and a reachable package and neither reading is external,
// auto-detection reports it as not external under O4 (PENDING-DECISIONS)
// instead of reporting ambiguity, since both named kinds would get that same
// answer. The precondition is checked first: each named kind resolves - to the
// not-external answer, not to "not found" - so the name really does read both
// ways.
func TestWhoAmbiguousNonExternalNameIsAnsweredDirectly(t *testing.T) {
	for _, c := range []struct {
		fixture, target, subject string
		class                    model.OwnershipClass
	}{
		{"versioned", "./cmd/v", "corp.example/auth", model.FirstParty},
		{"localboundary/app", "./cmd/app", "example.com/lb/tools", model.Local},
	} {
		res := collectFixture(t, c.fixture, Options{Patterns: []string{c.target}})
		for _, kind := range []string{model.SubjectModule, model.SubjectPackage} {
			if e := whoErr(t, res, c.subject, kind); e.Reason != reach.SubjectNotExternal {
				t.Fatalf("fixture drifted: who --%s %s is %q, want not external: the name must "+
					"resolve both ways", kind, c.subject, e.Reason)
			}
		}
		e := whoErr(t, res, c.subject, "")
		if e.Reason != reach.SubjectNotExternal || e.Class != c.class || e.Kind != model.SubjectModule {
			t.Errorf("who %s: %+v, want the not-external answer for the %s module", c.subject, e, c.class)
		}
	}
}

// TestWhoReadingsOfDifferentClasses pins two cases in which a name's two
// readings differ in class, and what `who` does then. A third,
// testdata/mixedexternal (external package, `local` module), is tested
// through run() in cmd/depmag's TestWhoMixedClassNamesThroughRun.
//
//	mixedclass  package example.com/app/lib is first-party (the main
//	            module's lib/); module example.com/app/lib is external. Both
//	            readings are reported, and only the module answers.
//	mixedlocal  package example.com/ml/tools is first-party; module
//	            example.com/ml/tools is `local`. Refused, naming both.
//
// Each case first checks, on the collection's own records, which module the
// Go command attributed each reading's packages to - that attribution is
// what makes the classes differ.
func TestWhoReadingsOfDifferentClasses(t *testing.T) {
	moduleOf := func(res *Result, path string) model.ModuleID {
		for _, p := range res.Packages {
			if p.Path == path {
				return p.Module
			}
		}
		t.Fatalf("fixture drifted: no package %s", path)
		return ""
	}

	res := collectFixture(t, "mixedclass", Options{Patterns: []string{"./cmd/app"}})
	if m := moduleOf(res, "example.com/app/lib"); m != "example.com/app" {
		t.Fatalf("fixture drifted: package example.com/app/lib is in %s, want example.com/app", m)
	}
	if m := moduleOf(res, "example.com/app/lib/sub"); m != "example.com/app/lib" {
		t.Fatalf("fixture drifted: package example.com/app/lib/sub is in %s, want example.com/app/lib", m)
	}
	e := whoErr(t, res, "example.com/app/lib", "")
	if e.Reason != reach.SubjectAmbiguous || !e.BothReadings ||
		e.PackageClass != model.FirstParty || e.ModuleClass != model.External {
		t.Errorf("who example.com/app/lib: %+v, want ambiguous with a first-party package "+
			"reading and an external module reading", e)
	}
	o := whoOf(t, res, "example.com/app/lib", model.SubjectModule)
	assertSet(t, "owners of module example.com/app/lib", ownerRoots(o), []string{"corp.example/a"})
	if e := whoErr(t, res, "example.com/app/lib", model.SubjectPackage); e.Reason != reach.SubjectNotExternal ||
		e.Class != model.FirstParty {
		t.Errorf("who --package example.com/app/lib: %+v, want the first-party not-external answer", e)
	}

	res = collectFixture(t, "mixedlocal", Options{Patterns: []string{"./cmd/app"}})
	if m := moduleOf(res, "example.com/ml/tools"); m != "example.com/ml" {
		t.Fatalf("fixture drifted: package example.com/ml/tools is in %s, want example.com/ml", m)
	}
	if m := moduleOf(res, "example.com/ml/tools/sub"); m != "example.com/ml/tools" {
		t.Fatalf("fixture drifted: package example.com/ml/tools/sub is in %s, want example.com/ml/tools", m)
	}
	e = whoErr(t, res, "example.com/ml/tools", "")
	if e.Reason != reach.SubjectNotExternal || !e.BothReadings ||
		e.PackageClass != model.FirstParty || e.ModuleClass != model.Local {
		t.Errorf("who example.com/ml/tools: %+v, want the not-external answer naming a first-party package "+
			"reading and a `local` module reading", e)
	}
}

// TestWhoNamedKindMustMatch: --package names a package and nothing else, and
// saying which other kind DOES match is what lets the user recover.
func TestWhoNamedKindMustMatch(t *testing.T) {
	res := collectFixture(t, "sharedmodule", Options{Patterns: []string{"./cmd/app"}})
	for _, c := range []struct{ subject, kind string }{
		{"corp.example/y", model.SubjectPackage},
		{"corp.example/y/p1", model.SubjectModule},
	} {
		e := whoErr(t, res, c.subject, c.kind)
		if e.Reason != reach.SubjectNotFound || e.Kind != c.kind || !e.OtherKindMatches {
			t.Errorf("who --%s %s: %+v, want not found under %s with the other kind matching",
				c.kind, c.subject, e, c.kind)
		}
	}
}

// TestWhoResolvesAgainstReachablePackagesOnly is §6.4's "exact REACHABLE
// match". "runtime" is a record of this collection - `go list -deps` attaches
// the runtime closure to any main - and no import edge from the target
// reaches it, so it is not a subject. And a string matching nothing is not
// found.
func TestWhoResolvesAgainstReachablePackagesOnly(t *testing.T) {
	res := collectFixture(t, "sharedmodule", Options{Patterns: []string{"./cmd/app"}})
	carried := false
	for _, p := range res.Packages {
		if p.Path == "runtime" {
			carried = true
		}
	}
	if !carried {
		t.Fatal("fixture drifted: the collection no longer carries `runtime`, so this test " +
			"no longer separates the collection from the reachable set")
	}
	for _, s := range []string{"runtime", "example.com/absent"} {
		if e := whoErr(t, res, s, ""); e.Reason != reach.SubjectNotFound {
			t.Errorf("who %s: reason %q, want %q", s, e.Reason, reach.SubjectNotFound)
		}
	}
}

// TestWhoReportsAReachableSubjectThatIsNotExternal: a reachable first-party or
// `local` subject is not third-party surface, owns no R_X membership, and is
// reported as what it is - never as absent from the graph, which is the error
// MILESTONE-0009 repaired in `impact`.
func TestWhoReportsAReachableSubjectThatIsNotExternal(t *testing.T) {
	res := collectFixture(t, "localboundary/app", Options{Patterns: []string{"./cmd/app"}})
	for _, c := range []struct {
		subject, kind string
		class         model.OwnershipClass
	}{
		{"example.com/lb/tools", model.SubjectModule, model.Local},
		{"example.com/lb/tools", model.SubjectPackage, model.Local},
		{"example.com/lb/app", model.SubjectModule, model.FirstParty},
		{"example.com/lb/app/cmd/app", "", model.FirstParty},
	} {
		e := whoErr(t, res, c.subject, c.kind)
		if e.Reason != reach.SubjectNotExternal || e.Class != c.class {
			t.Errorf("who %s (kind %q): %+v, want not external, class %s", c.subject, c.kind, e, c.class)
		}
	}
}

// TestWhoUnownedPathMakesASubjectWithRootOwnersIncomplete is the reason §8.2
// has its own Complete and UnresolvedBoundaries.
//
// §8 declares two boundary sets with different scopes:
//
//	Attribution.UnresolvedLocalBoundaries   `local` origins of ownerless packages' paths
//	OwnershipResult.UnresolvedBoundaries    `local` origins of the subject's unowned paths
//
// On each graph below the subject HAS a root owner - so it is not ownerless -
// and one path to it leaves F0 through a `local` module, which no root
// controls. §4.8: "When the subject has any reachable path that is not
// root-owned, `who` states it, and its removal condition is explicitly
// qualified."
//
// Each case first asserts that the TARGET-level pair says the opposite:
// Attribution is complete and lists no boundary. That precondition is what
// makes the test fail if Attribution's pair were substituted for §8.2's - the
// substitution would report Complete and name nothing.
//
//	whoincomplete  §4.8's own `who` example: two root owners and one local
//	               path. No S_X^local is non-empty either, so all three
//	               target-level indicators asserted below are clear
//	               (surface still lists tools as an unclassified local
//	               module, which none of the three is about).
//	localboundary  §11's "`who` subject with one root path and one local path"
//	mixedreading   an indirect subject, whose local path starts at a
//	               first-party package that is not a seed
func TestWhoUnownedPathMakesASubjectWithRootOwnersIncomplete(t *testing.T) {
	for _, c := range []struct {
		fixture, subject, kind string
		owners                 []string
		counts                 map[string]int
		boundaries             []string
		distinct               []string
	}{
		{"whoincomplete/app", "corp.example/y", "",
			[]string{"corp.example/a", "corp.example/b"},
			map[string]int{"corp.example/a": 1, "corp.example/b": 2},
			[]string{"example.com/wi/tools"},
			[]string{"corp.example/y/p1", "corp.example/y/p2"}},
		{"localboundary/app", "corp.example/e", model.SubjectModule,
			[]string{"corp.example/e"},
			map[string]int{"corp.example/e": 1},
			[]string{"example.com/lb/tools"},
			[]string{"corp.example/e"}},
		{"mixedreading/app", "corp.example/p", model.SubjectPackage,
			[]string{"corp.example/a"},
			map[string]int{"corp.example/a": 1},
			[]string{"example.com/mr/tools"},
			[]string{"corp.example/p"}},
	} {
		t.Run(c.fixture, func(t *testing.T) {
			res := collectFixture(t, c.fixture, Options{Patterns: []string{"./cmd/app"}})

			a := res.Attribution()
			if !a.Complete || len(a.UnresolvedLocalBoundaries) != 0 {
				t.Fatalf("fixture drifted: Attribution.Complete = %v, UnresolvedLocalBoundaries = %v; "+
					"this test needs the target-level pair to say complete and name nothing, so "+
					"that substituting it for §8.2's is observable", a.Complete, a.UnresolvedLocalBoundaries)
			}

			o := whoOf(t, res, c.subject, c.kind)
			assertSet(t, "owners", ownerRoots(o), c.owners)
			if len(o.Owners) == 0 {
				t.Fatal("the subject has no owner, so this is the ownerless case, not the one under test")
			}
			for root, n := range c.counts {
				if got := ownerCounts(o)[root]; got != n {
					t.Errorf("%s reaches %d subject packages, want %d", root, got, n)
				}
			}
			assertSet(t, "DistinctPackages", pkgStrings(o.DistinctPackages), c.distinct)
			if o.Complete {
				t.Errorf("Complete = true for %s, which is reachable along a path no root controls "+
					"(§4.8, §8.2)", c.subject)
			}
			assertSet(t, "OwnershipResult.UnresolvedBoundaries", moduleStrings(o.UnresolvedBoundaries),
				c.boundaries)
		})
	}

	// The strongest form of the precondition, on the fixture built for it:
	// not even the retained-via-local split warns.
	res := collectFixture(t, "whoincomplete/app", Options{Patterns: []string{"./cmd/app"}})
	for _, r := range res.Attribution().Roots {
		if len(r.RetainedViaLocal) != 0 {
			t.Errorf("fixture drifted: %s retains %v only via a local boundary; whoincomplete is "+
				"meant to show complete target-level attribution, with no retained-via-local "+
				"package, and an incomplete subject", r.Module, r.RetainedViaLocal)
		}
	}
}

// TestWhoOwnerlessSubjectIsIncompleteWithNoOwner: every path to the subject
// leaves F0 through example.com/ol/tools, so no root owns it at all. Here the
// two boundary sets happen to agree - the subject is ownerless, so the
// target-level list names the same module - which is exactly why the case
// above, where they disagree, is the one that needed its own fixture.
func TestWhoOwnerlessSubjectIsIncompleteWithNoOwner(t *testing.T) {
	res := collectFixture(t, "ownerless/app", Options{Patterns: []string{"./cmd/app"}})
	for _, c := range []struct {
		subject, kind string
		distinct      []string
	}{
		{"corp.example/e/sub", "", []string{"corp.example/e/sub"}},
		{"corp.example/e", model.SubjectModule, []string{"corp.example/e", "corp.example/e/sub"}},
	} {
		o := whoOf(t, res, c.subject, c.kind)
		if len(o.Owners) != 0 || o.Complete || o.RequiresAllOwnershipPaths {
			t.Errorf("%s: owners %v, Complete %v, RequiresAll %v; want no owner and incomplete",
				c.subject, ownerRoots(o), o.Complete, o.RequiresAllOwnershipPaths)
		}
		assertSet(t, c.subject+" boundaries", moduleStrings(o.UnresolvedBoundaries),
			[]string{"example.com/ol/tools"})
		assertSet(t, c.subject+" DistinctPackages", pkgStrings(o.DistinctPackages), c.distinct)
	}
}

// TestWhoLocalModuleDownstreamOfARootIsNotABoundary is §4.8's "Too broad":
//
//	F0 -> X (external root) -> L (local) -> E (external)
//
// "E is perfectly attributable: every path to it begins with X's entry edge.
// The presence of L downstream of a root changes nothing." A completeness
// condition written on "some reachable local module imports the subject" would
// call this incomplete. The owner's path legitimately passes through L.
func TestWhoLocalModuleDownstreamOfARootIsNotABoundary(t *testing.T) {
	res := collectFixture(t, "localdownstream/app", Options{Patterns: []string{"./cmd/app"}})
	o := whoOf(t, res, "corp.example/e", model.SubjectModule)
	assertSet(t, "owners", ownerRoots(o), []string{"corp.example/x"})
	if !o.Complete || len(o.UnresolvedBoundaries) != 0 {
		t.Errorf("Complete = %v, boundaries %v; a local module downstream of a root is not a "+
			"boundary (§4.8)", o.Complete, o.UnresolvedBoundaries)
	}
	assertSet(t, "x's path", ownerPath(t, o, "corp.example/x"),
		[]string{"corp.example/x", "example.com/ld/tools", "corp.example/e"})
}

// TestWhoFrontierFixture is §11.2's `who Z` on testdata/reentry:
//
//	./cmd/reentry   F0 = {cmd/reentry}: x -> f -> y -> z, with f first-party
//	                but outside F0. §11.2: "owners = { X }, ownership
//	                cardinality 1" - Y is not a root and not an owner.
//	./cmd/direct    F0 = {cmd/direct, f}: f -> y is itself an entry edge, so
//	                y is a root and x's walk stops on re-entry at f. Z's owner
//	                is Y alone. Plain reachability from x would also reach z,
//	                and would name x as a second owner and show its path
//	                through f, a route cutting x does not remove.
//
// One subject, two targets, two answers: ownership is target-relative.
func TestWhoFrontierFixture(t *testing.T) {
	for _, c := range []struct {
		target, owner string
		path          []string
	}{
		{"./cmd/reentry", "corp.example/x",
			[]string{"corp.example/x", "example.com/re/f", "corp.example/y", "corp.example/z"}},
		{"./cmd/direct", "corp.example/y",
			[]string{"corp.example/y", "corp.example/z"}},
	} {
		res := collectFixture(t, "reentry", Options{Patterns: []string{c.target}})
		o := whoOf(t, res, "corp.example/z", model.SubjectModule)
		assertSet(t, c.target+" owners of z", ownerRoots(o), []string{c.owner})
		assertSet(t, c.target+" path", ownerPath(t, o, c.owner), c.path)
		if !o.Complete {
			t.Errorf("%s: Complete = false; reentry has no local module", c.target)
		}
	}
}

// TestCheckRowsRejectsAnOwnerlessRowOnACompleteSubject is ADR-0007's A3 given
// the one input it exists to refuse - an ownerless row on a subject every
// path to which is root-owned - and the two it must accept: the same row on
// an incomplete subject, and §4.8's "Too narrow" subject, owned on every row
// and still incomplete, where the converse would wrongly fire.
func TestCheckRowsRejectsAnOwnerlessRowOnACompleteSubject(t *testing.T) {
	rep := func(complete bool, rows ...PackageOwners) WhoReport {
		r := WhoReport{Rows: rows}
		r.Subject, r.Complete = "corp.example/y", complete
		return r
	}
	owned := PackageOwners{Package: "corp.example/y/p1", Owners: []model.ModuleID{"corp.example/a"}}
	ownerless := PackageOwners{Package: "corp.example/y/p2", Owners: []model.ModuleID{}}

	if err := rep(true, owned, ownerless).CheckRows(); err == nil {
		t.Error("an ownerless row on a complete subject was accepted")
	}
	if err := rep(false, owned, ownerless).CheckRows(); err != nil {
		t.Errorf("an ownerless row on an incomplete subject was refused: %v", err)
	}
	if err := rep(false, owned).CheckRows(); err != nil {
		t.Errorf("an incomplete subject with no ownerless row was refused: %v", err)
	}
	if err := rep(true, owned).CheckRows(); err != nil {
		t.Errorf("a complete subject with every row owned was refused: %v", err)
	}
}
