package collect

import (
	"errors"
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
)

// Fixtures for spec §3.4, §4.8 and §13.1 step 6: owner sets, attribution
// completeness, and the retained-by-root / retained-via-local split, over
// real `go list` graphs. internal/reach/owners_test.go pins the same function
// on constructed graphs, including shapes no Go build can produce.
//
// See each test's own comment for what it pins. Following this package's
// convention, every test first guards that the packages it reasons about are
// nodes of THIS target's graph: an assertion about a package the target does
// not reach proves nothing.

func pkgStrings(ids []model.PackageID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

func moduleStrings(ids []model.ModuleID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// attributionOf returns one root's attribution by module path, and fails if
// that root has none: a missing root read as a zero value would turn "the
// root was dropped" into "the root owns nothing".
func attributionOf(t *testing.T, res *Result, module string) model.RootAttribution {
	t.Helper()
	a := res.Attribution()
	for _, r := range a.Roots {
		if string(r.Module) == module {
			return r
		}
	}
	t.Fatalf("no attribution for root %q; got %v", module, moduleStrings(attributedModules(a)))
	return model.RootAttribution{}
}

func attributedModules(a model.Attribution) []model.ModuleID {
	out := make([]model.ModuleID, 0, len(a.Roots))
	for _, r := range a.Roots {
		out = append(out, r.Module)
	}
	return out
}

// assertReachable is this package's standing guard, applied to owner-set
// tests: the packages an assertion reasons about must be in the target's
// graph before the assertion means anything.
func assertReachable(t *testing.T, res *Result, target string, want ...string) {
	t.Helper()
	for _, p := range want {
		if !paths(res)[p] {
			t.Fatalf("fixture broken: %q must be reachable under %s "+
				"for this test's assertions to mean anything", p, target)
		}
	}
}

func assertSet(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// --- Acceptance: S_X^local is non-empty while ownership_complete is TRUE ---
//
// testdata/localboundary is ADR-0004's F1 geometry, which is DEFECTS.md D8's
// graph with its `x` and `e` collapsed into one package - D8 keeps them
// separate to show the root need not itself be the shared package, and
// ADR-0004 says exactly that where it specifies F1. Same failure, smaller
// fixture:
//
//	cmd/app -> corp.example/e          (external, one entry edge, one root)
//	cmd/app -> example.com/lb/tools    (workspace member, `local`)
//	tools   -> corp.example/e
//	F0 = {cmd/app}
//
// e has an owner - the root corp.example/e itself - so no reachable external
// package is ownerless and ownership_complete is TRUE. Yet cutting that
// root's single entry edge leaves e reachable through cmd/app -> tools -> e,
// a path no root controls: S_e = {e}, S_e^root = ∅, S_e^local = {e}.
//
// That pair of facts is D8: the state in which §3.4's target-level identity
// fails while §4.8's pre-ADR guard (ownership_complete alone) says to check
// it. ADR-0004 rule 3 adds the second clause - every S_X^local empty - and
// this is the graph that made it necessary. Step 8 will gate the identity on
// both; step 6's job is to produce the two facts, and this test pins that
// they come out as D8 says.
//
// The two conditions are also reported independently here, per §4.8's Rules:
// UnresolvedLocalBoundaries is EMPTY on this graph, because §4.8 lists only
// the `local` origins of paths to ownerless packages and nothing here is
// ownerless. A non-empty S_X^local with no unresolved boundary listed is not
// a contradiction; it is exactly what "related but distinct" means.
func TestOwnerSetsLocalBoundaryRetainsWhileAttributionIsComplete(t *testing.T) {
	res := collectFixture(t, "localboundary/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/lb/app/cmd/app", "example.com/lb/tools", "corp.example/e")

	a := res.Attribution()
	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true: e is owned by corp.example/e",
			pkgStrings(a.OwnerlessPackages))
	}
	assertSet(t, "ownerless", pkgStrings(a.OwnerlessPackages), nil)
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries), nil)
	assertSet(t, "owners(corp.example/e)", moduleStrings(a.Owners["corp.example/e"]),
		[]string{"corp.example/e"})

	e := attributionOf(t, res, "corp.example/e")
	assertSet(t, "R_e", pkgStrings(e.ReachablePackages), []string{"corp.example/e"})
	assertSet(t, "S_e^root", pkgStrings(e.RetainedByRoot), nil)
	assertSet(t, "S_e^local", pkgStrings(e.RetainedViaLocal), []string{"corp.example/e"})
}

// --- The two readings of §4.8's `Reachable` give different answers here ----
//
// testdata/mixedreading is ADR-0004's Alternative B (its required fixture
// F2), measured rather than quoted:
//
//	cmd/app -> corp.example/a      (external A)      a -> corp.example/p
//	cmd/app -> corp.example/b      (external B)      b -> app/f
//	cmd/app -> app/f               (first-party)     f -> tools (`local`)
//	tools   -> corp.example/p                        F0 = {cmd/app, f}
//
// Entry edges are cmd/app -> a and cmd/app -> b; f -> tools is not one,
// because tools is not external (§2.6).
//
// Rule 1 (R_X's walk does not expand a package in F0) is what makes
// R_B = {b}: B's walk arrives at f, which IS in F0 through the independent
// edge cmd/app -> f, and stops. Under plain reachability it would continue
// through f -> tools -> p and R_B would be {b, p}.
//
// Rule 2 (S_X^root is intersected with the owner sets R_Y, not with a fresh
// plain-reachability computation from ⋃_{Y≠X} E_Y) is what makes
// S_A^local = {p}. Cutting E_A leaves p reachable through
// cmd/app -> f -> tools -> p. Under the mixed reading - rule 1 here, plain
// reachability there - plain Reachable(E_B) = {b, f, tools, p} contains p, so
// p would be reported as *retained through another root* when the only
// surviving path to it leaves F0 through an unresolved `local` module. That
// is the false label §4.8's SHARED discussion exists to prevent, and it is
// why ADR-0004 states rule 2 separately from rule 1 rather than letting it
// follow.
//
// No other fixture in this repository separates those two readings, and the
// reason is structural: the separation needs a SECOND root, since with one
// root ⋃_{Y≠X} E_Y is empty and both readings agree on ∅. Measured, by
// collecting every directory under testdata that carries its own `go.mod`
// against `./...`, `./cmd/...` and `.`: five produce two or more direct roots
// (via `./...` in every case) - edgeremoval, this one, reentry, sharedmodule
// and sharedowner - and none of the other four has a `local` module
// anywhere in its graph, so in all four, every surviving path is root-owned
// under either reading. localboundary - D8's own graph, and the one the
// acceptance criteria name - has a single root and therefore cannot separate
// them either; what it separates is rule 3's two-clause guard from the
// one-clause guard §4.8 had before ADR-0004.
//
// Derived by hand from the graph above, not computed by any code here, since
// L_X and the identity are step 8: L_a = {a}, L_b = {b}, and the identity
// reads 3 distinct external packages − (1 + 1) = 1 against 0 packages of
// ownership cardinality ≥ 2. It fails, with ownership_complete true - which
// is what rule 3's second clause, asserted below as S_a^local ≠ ∅, is there
// to catch.
func TestOwnerSetsRetainedViaLocalIsNotRetainedByAnotherRoot(t *testing.T) {
	res := collectFixture(t, "mixedreading/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/mr/app/cmd/app", "example.com/mr/app/f", "example.com/mr/tools",
		"corp.example/a", "corp.example/b", "corp.example/p")

	a := res.Attribution()
	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true",
			pkgStrings(a.OwnerlessPackages))
	}
	// Nothing is ownerless, so no `local` module lies on an ownerless path and
	// the boundary list is empty - on the very graph whose S_A^local is not.
	// The same decision as localboundary's, pinned on the second real graph
	// that exhibits it (§4.8's two conditions are related but distinct).
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries), nil)
	assertSet(t, "owners(corp.example/p)", moduleStrings(a.Owners["corp.example/p"]),
		[]string{"corp.example/a"})

	rootA := attributionOf(t, res, "corp.example/a")
	assertSet(t, "R_a", pkgStrings(rootA.ReachablePackages), []string{"corp.example/a", "corp.example/p"})
	assertSet(t, "S_a^root", pkgStrings(rootA.RetainedByRoot), nil)
	assertSet(t, "S_a^local", pkgStrings(rootA.RetainedViaLocal), []string{"corp.example/p"})

	rootB := attributionOf(t, res, "corp.example/b")
	assertSet(t, "R_b", pkgStrings(rootB.ReachablePackages), []string{"corp.example/b"})
	assertSet(t, "S_b^root", pkgStrings(rootB.RetainedByRoot), nil)
	assertSet(t, "S_b^local", pkgStrings(rootB.RetainedViaLocal), nil)
}

// --- §4.8's opening graph: external surface with no root-level owner -------
//
// testdata/ownerless:
//
//	cmd/app -> example.com/ol/tools   (workspace member, `local`)
//	tools   -> corp.example/e         (external)
//	F0 = {cmd/app}
//
// No edge into e leaves F0 - its importer is `local` - so e can have no
// direct root, and §4.8's headline state follows: external surface present,
// direct roots zero, ownership_complete false. The `local` module is named as
// the unresolved boundary because the ownerless package lies beyond it.
//
// Paired with testdata/assertedexternal below, which is this graph with one
// assertion added and nothing else changed.
func TestOwnerSetsExternalSurfaceBehindALocalBoundaryIsOwnerless(t *testing.T) {
	res := collectFixture(t, "ownerless/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/ol/app/cmd/app", "example.com/ol/tools",
		"corp.example/e", "corp.example/e/sub")

	a := res.Attribution()
	if a.Complete {
		t.Error("Complete = true, want false: corp.example/e is reachable external surface with no owner")
	}
	// TWO ownerless packages from ONE module, deliberately: §4.8's
	// `ownerless_external_packages` counts packages, and a module-keyed
	// implementation would report 1 here. Every other ownerless assertion in
	// this repository - constructed graphs included - uses a single-package
	// module, so this fixture is where the two countings differ.
	assertSet(t, "ownerless", pkgStrings(a.OwnerlessPackages),
		[]string{"corp.example/e", "corp.example/e/sub"})
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries),
		[]string{"example.com/ol/tools"})
	assertSet(t, "direct roots", moduleStrings(attributedModules(a)), nil)
	if len(a.Owners) != 0 {
		t.Errorf("Owners = %v, want empty: an ownerless package is absent from the map", a.Owners)
	}
}

// --- An `external` assertion decides a root, an owner set, and completeness
//
// testdata/assertedexternal is testdata/ownerless' graph, edge for edge, plus
// one line of `.depmag.json`:
//
//	{"ownership": {"external": ["example.com/ae/tools"]}}
//
// The workspace member defaults to `local` (§4.3, workspace-member basis) and
// the assertion moves it to `external` - a transition §4.6 and ADR-0002 both
// allow, since it owns no matched package. Every step-6 answer changes with
// it: the module becomes a direct root, its own package and everything beyond
// it become that root's owner set, the ownerless set empties, attribution
// becomes complete, and no boundary is left to report.
//
// MILESTONE-0005 follow-up 6 recorded that no fixture in this repository
// asserted a module `external` - every `external` rule in every testdata
// `.depmag.json` matched nothing (`absent.example/*`) - and named it the
// highest-value gap left by step 7. It is load-bearing for step 6 as well as
// step 7: R_X, owners(p) and ownership_complete are all defined on "p
// external" (§2.5, §3.4, §4.8), so an implementation that read "external" as
// "version-resolved" rather than as the decided Ownership would compute a
// different answer for every one of them here - the asserted module carries
// no version at all, being a workspace member.
func TestOwnerSetsExternalAssertionMakesARootAndAnOwner(t *testing.T) {
	res := collectFixture(t, "assertedexternal/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/ae/app/cmd/app", "example.com/ae/tools",
		"corp.example/e", "corp.example/e/sub")

	// The assertion is what this test turns on, so it is asserted rather than
	// assumed: the module is external, by assertion, and carries no version.
	var tools *model.Module
	for i := range res.Modules {
		if res.Modules[i].ID == "example.com/ae/tools" {
			tools = &res.Modules[i]
		}
	}
	if tools == nil {
		t.Fatal("fixture broken: example.com/ae/tools must be a module of this graph")
	}
	if tools.Ownership != model.External || tools.DecidedBy != model.ByAssertion || tools.Version != "" {
		t.Fatalf("example.com/ae/tools = {ownership:%s decided_by:%s version:%q}, "+
			"want {external assertion \"\"}: this test's point is an UNVERSIONED module made external by assertion",
			tools.Ownership, tools.DecidedBy, tools.Version)
	}

	a := res.Attribution()
	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true", pkgStrings(a.OwnerlessPackages))
	}
	assertSet(t, "ownerless", pkgStrings(a.OwnerlessPackages), nil)
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries), nil)
	assertSet(t, "direct roots", moduleStrings(attributedModules(a)), []string{"example.com/ae/tools"})
	assertSet(t, "owners(corp.example/e)", moduleStrings(a.Owners["corp.example/e"]),
		[]string{"example.com/ae/tools"})

	root := attributionOf(t, res, "example.com/ae/tools")
	assertSet(t, "R_tools", pkgStrings(root.ReachablePackages),
		[]string{"corp.example/e", "corp.example/e/sub", "example.com/ae/tools"})
	// The sole entry edge is the only route into everything the root reaches,
	// so nothing survives its removal: both retained sets are empty, and e is
	// step 8's L_X rather than any part of S_X.
	assertSet(t, "S_tools^root", pkgStrings(root.RetainedByRoot), nil)
	assertSet(t, "S_tools^local", pkgStrings(root.RetainedViaLocal), nil)
}

// TestExternalAssertionOnATargetOwningModuleIsStillFatal: the same fixture,
// analysed from the asserted module's own directory. `example.com/ae/tools`
// then owns the matched packages, and §4.3's transition table refuses to
// assert a target-owning module external - "no assertion makes that untrue" -
// so classification fails and no result is produced at all.
//
// Two reasons this is here rather than left implicit. It states why
// assertedexternal's other target is unanalysable, so a later reader does not
// take the failure for a broken fixture. And it is the first instance of
// §11's "a target-owning module asserted external | classification | exit 2"
// row over a real `go list` graph: measured by grep, the only other coverage
// of FindingTargetOwningExternal in this repository is
// internal/ownership/classify_test.go, which exercises it on a constructed
// Input. The rule matters to step 6 specifically because internal/reach's
// Input doc relies on it: a module can gain first-party status between its
// default and the final classification, never lose one it had by default,
// which is what lets F0 - and every owner set derived from it - be computed
// once, after classification.
func TestExternalAssertionOnATargetOwningModuleIsStillFatal(t *testing.T) {
	opt := Options{Patterns: []string{"./..."}, Dir: fixture(t, "assertedexternal/tools")}
	res, err := Collect(opt)
	if err == nil {
		t.Fatalf("collecting assertedexternal/tools ./... succeeded with %d modules; "+
			"want the fatal target-owning-asserted-external finding", len(res.Modules))
	}
	var fatal *ownership.FatalFindings
	if !errors.As(err, &fatal) {
		t.Fatalf("error = %v, want a *ownership.FatalFindings", err)
	}
	if len(fatal.Findings) != 1 ||
		fatal.Findings[0].Module != "example.com/ae/tools" ||
		fatal.Findings[0].Kind != ownership.FindingTargetOwningExternal {
		t.Fatalf("findings = %+v, want exactly one %s on example.com/ae/tools",
			fatal.Findings, ownership.FindingTargetOwningExternal)
	}
}

// --- ADR-0004's F3: the same chain, two targets, two owner sets ------------
//
// testdata/reentry needs no new fixture (ADR-0004 says so explicitly: "What
// is missing is an R_x assertion, which needs step 6"). The two targets share
// the chain x -> f -> y -> z and differ by one edge, and that edge decides
// whether f is in F0:
//
//	./cmd/direct   F0 = {cmd/direct, f}   roots {x, y}
//	./cmd/reentry  F0 = {cmd/reentry}     roots {x}
//
// Under ./cmd/direct, x's walk arrives at f ∈ F0 and stops, so R_x = {x}
// alone and y and z belong to the root that actually crosses the frontier to
// them. This is the one place ADR-0004's own quoted figure appears - "REACH
// for corp.example/x on ./cmd/direct is 1, not 3". The consequence itself,
// REACH shrinking under rule 1, is visible in at least two other assertions:
// R_b on mixedreading above ({b}, not {b, p}) and R_A in internal/reach's
// TestOwnerSetsWalkStopsAtAnF0Member ({a}, not {a, b, c}).
//
// Plain reachability (Alternative A) would give R_x = {x, y, z} here, making
// y and z doubly owned while both are lost with corp.example/y alone - the
// state in which who and impact contradict each other on one graph.
func TestOwnerSetsWalkStopsAtAReEnteredF0Member(t *testing.T) {
	res := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/direct"}})
	assertReachable(t, res, "./cmd/direct",
		"example.com/re/cmd/direct", "example.com/re/f",
		"corp.example/x", "corp.example/y", "corp.example/z")

	a := res.Attribution()
	assertSet(t, "R_x", pkgStrings(attributionOf(t, res, "corp.example/x").ReachablePackages),
		[]string{"corp.example/x"})
	assertSet(t, "R_y", pkgStrings(attributionOf(t, res, "corp.example/y").ReachablePackages),
		[]string{"corp.example/y", "corp.example/z"})
	assertSet(t, "owners(corp.example/y)", moduleStrings(a.Owners["corp.example/y"]),
		[]string{"corp.example/y"})
	assertSet(t, "owners(corp.example/z)", moduleStrings(a.Owners["corp.example/z"]),
		[]string{"corp.example/y"})
	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true",
			pkgStrings(a.OwnerlessPackages))
	}
}

// TestOwnerSetsWalkContinuesThroughFirstPartyOutsideF0 is the other half of
// F3, and the fixture ADR-0004 uses to reject Alternative C ("stop at any
// first-party package"). Under ./cmd/reentry the same package f is
// first-party and NOT in F0 - nothing reaches it by a first-party-only path -
// so x's walk continues through it: R_x = {x, y, z}.
//
// Alternative C would give R_x = {x} and report y and z as ownerless on a
// graph containing no `local` module at all, printing §4.8's ownerless gloss
// ("every path to them leaves first-party code your target reaches on its own,
// through a local module") over packages every path to which leaves F0 through an external
// root. Both halves are asserted here: the owner set AND that nothing is
// ownerless.
func TestOwnerSetsWalkContinuesThroughFirstPartyOutsideF0(t *testing.T) {
	res := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/reentry"}})
	assertReachable(t, res, "./cmd/reentry",
		"example.com/re/cmd/reentry", "example.com/re/f",
		"corp.example/x", "corp.example/y", "corp.example/z")

	a := res.Attribution()
	assertSet(t, "R_x", pkgStrings(attributionOf(t, res, "corp.example/x").ReachablePackages),
		[]string{"corp.example/x", "corp.example/y", "corp.example/z"})
	assertSet(t, "direct roots", moduleStrings(attributedModules(a)), []string{"corp.example/x"})
	assertSet(t, "ownerless", pkgStrings(a.OwnerlessPackages), nil)
	if !a.Complete {
		t.Error("Complete = false, want true: x owns y and z here")
	}
}

// --- Two roots owning one package: the shared half of the partition -------
//
// testdata/sharedowner is §11's "two roots share a transitive" row:
//
//	cmd/app -> corp.example/a    a -> corp.example/s
//	cmd/app -> corp.example/b    b -> corp.example/s
//
// It is NOT §11.4's shared-owner fixture, which is a different graph -
// `A -> Y/p1`, `B -> Y/p2`: two roots reaching two DIFFERENT packages of one
// module, so the MODULE is co-owned while each package has ownership
// cardinality 1, and §11.4's expected `Y reachable packages: 2 (A reaches 1,
// B reaches 1)` is not reproducible here. Here one package is reached by
// both, cardinality 2. §11.4's underlying graph fact is now covered, by
// testdata/sharedmodule (added for §13.1 step 8) and
// internal/collect/impact_test.go's
// TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots, which pins the
// module-level fact §11.4 states and the per-package owner sets underneath
// it. Measured, by collecting every directory under testdata that carries
// its own `go.mod` against `./...`, `./cmd/...` and `.`: five reach two or
// more direct roots (via `./...` in every case) - edgeremoval, this one,
// mixedreading/app, reentry and sharedmodule - and of those, sharedmodule is
// the only one where the two roots reach DIFFERENT packages of the same
// downstream module; here, in sharedowner, both roots reach the very same
// package. §11.4's own expectations are `who` output (§6.4, step 11), which
// sharedmodule does not close - only the graph fact underneath it - so that
// row remains step 11/13's to close, not step 6's.
//
// s is reached from both roots' entry edges, so owners(s) has cardinality 2 -
// and cutting either root leaves s reachable through the other, so s is
// genuinely retained THROUGH ANOTHER ROOT: S_a^root = {s}, S_a^local = ∅.
//
// This is the positive case for the split, and it was missing: fixture review
// measured that before this fixture every real-graph S_X^root expectation in
// the repository was empty and no real-graph owners(p) had cardinality above
// one, because the only two multi-root fixtures - reentry and mixedreading -
// have disjoint owner sets. An implementation that put every surviving
// package into S_X^local, passing localboundary and mixedreading for the
// wrong reason, is caught here and nowhere else on a real graph.
//
// corp.example/s is also required directly in the fixture's go.mod while not
// being a direct root, which is §2.5's "never read from go.mod `// indirect`
// markers" from the other side: go.mod directness neither makes nor unmakes a
// root, and the entry edges here are the two the package graph carries.
func TestOwnerSetsTwoRootsShareOneTransitivePackage(t *testing.T) {
	res := collectFixture(t, "sharedowner", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/so/cmd/app", "corp.example/a", "corp.example/b", "corp.example/s")

	a := res.Attribution()
	assertSet(t, "owners(corp.example/s)", moduleStrings(a.Owners["corp.example/s"]),
		[]string{"corp.example/a", "corp.example/b"})
	assertSet(t, "owners(corp.example/a)", moduleStrings(a.Owners["corp.example/a"]),
		[]string{"corp.example/a"})

	rootA := attributionOf(t, res, "corp.example/a")
	assertSet(t, "R_a", pkgStrings(rootA.ReachablePackages), []string{"corp.example/a", "corp.example/s"})
	assertSet(t, "S_a^root", pkgStrings(rootA.RetainedByRoot), []string{"corp.example/s"})
	assertSet(t, "S_a^local", pkgStrings(rootA.RetainedViaLocal), nil)

	rootB := attributionOf(t, res, "corp.example/b")
	assertSet(t, "R_b", pkgStrings(rootB.ReachablePackages), []string{"corp.example/b", "corp.example/s"})
	assertSet(t, "S_b^root", pkgStrings(rootB.RetainedByRoot), []string{"corp.example/s"})
	assertSet(t, "S_b^local", pkgStrings(rootB.RetainedViaLocal), nil)

	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true",
			pkgStrings(a.OwnerlessPackages))
	}
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries), nil)
}

// --- A `local` module DOWNSTREAM of a root is not a boundary --------------
//
// testdata/localdownstream is §4.8's "too broad" case, the one that
// subsection rejects an informal completeness condition for:
//
//	cmd/app -> corp.example/x     (external; the only entry edge)
//	x       -> example.com/ld/tools   (workspace member, `local`)
//	tools   -> corp.example/e     (external)
//	F0 = {cmd/app}
//
// §4.8: "`E` is perfectly attributable: every path to it begins with `X`'s
// entry edge. The presence of `L` downstream of a root changes nothing." So
// R_x = {x, e} - the walk passes THROUGH the `local` package, recording only
// the external ones - owners(e) = {corp.example/x}, and attribution is
// complete. The boundary list is empty as a CONSEQUENCE of that, not
// independently of it: with nothing ownerless, unresolvedBoundaries returns
// before it looks at any tail, so the assertion below does not pin the
// F0-tail rule. internal/reach's TestOwnerSetsBoundaryTailMustBeAnF0Member
// does.
//
// The mutant this catches is the natural misreading of §4.8's own vocabulary:
// a walk that treats `local` as a stop condition because `local` modules are
// what "unresolved boundaries" are made of. It would give R_x = {x}, report e
// as ownerless on a graph where every path to e begins at an entry edge, and
// print §4.8's ownerless gloss over a package that has an owner. ADR-0004
// rule 1 is explicit that the stop condition is F0 membership and nothing
// else - "a first-party package outside F0 is walked through, exactly as a
// `local` one is".
//
// The fixture also measures an acquisition fact this repository had never
// produced: a VENDORED external package importing a workspace member, which
// is what puts a `local` module downstream of a root at all. Its nearest
// neighbour, testdata/reentry, has a vendored package importing back into the
// target's own (first-party) module; nothing before this fixture had one
// importing a `local` one.
func TestOwnerSetsLocalModuleDownstreamOfARootIsNotABoundary(t *testing.T) {
	res := collectFixture(t, "localdownstream/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/ld/app/cmd/app", "corp.example/x",
		"example.com/ld/tools", "corp.example/e")

	// The `local` class is what the test turns on, so it is asserted.
	var tools *model.Module
	for i := range res.Modules {
		if res.Modules[i].ID == "example.com/ld/tools" {
			tools = &res.Modules[i]
		}
	}
	if tools == nil || tools.Ownership != model.Local {
		t.Fatalf("example.com/ld/tools = %+v, want a module classified `local`", tools)
	}

	a := res.Attribution()
	assertSet(t, "R_x", pkgStrings(attributionOf(t, res, "corp.example/x").ReachablePackages),
		[]string{"corp.example/e", "corp.example/x"})
	assertSet(t, "owners(corp.example/e)", moduleStrings(a.Owners["corp.example/e"]),
		[]string{"corp.example/x"})
	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true: every path to e begins at x's entry edge",
			pkgStrings(a.OwnerlessPackages))
	}
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries), nil)
}

// --- A `local` module alone does not make attribution incomplete ----------
//
// testdata/localthrough has a `local` workspace member on F0's frontier
// (cmd/app -> tools) and no external module anywhere in its graph. §4.8's
// completeness condition is quantified over reachable EXTERNAL packages, so
// it holds vacuously, and the boundary is not listed: it lies on no ownerless
// path because there is no ownerless package.
//
// This is the negative case for the boundary report. An implementation
// reading §4.8's condition as "some reachable `local` module imports an
// external package" - or, more crudely, as "a `local` module is on the
// frontier" - is what §4.8's "The condition is computed from owner sets"
// subsection rejects as too broad, and this fixture is where the cruder
// version shows: it would name example.com/lt/tools with nothing beyond it to
// attribute to anyone.
func TestOwnerSetsLocalFrontierWithNoExternalSurfaceIsComplete(t *testing.T) {
	res := collectFixture(t, "localthrough/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app", "example.com/lt/app/cmd/app", "example.com/lt/tools")

	a := res.Attribution()
	if !a.Complete {
		t.Errorf("Complete = false (ownerless %v), want true",
			pkgStrings(a.OwnerlessPackages))
	}
	assertSet(t, "unresolved local boundaries", moduleStrings(a.UnresolvedLocalBoundaries), nil)
	assertSet(t, "direct roots", moduleStrings(attributedModules(a)), nil)
}

// --- Two entry edges into one module, one owner set -----------------------
//
// testdata/vendorplain: cmd/v imports two packages of ONE external module, so
// E_X has two edges and R_X's walk starts at both heads. An implementation
// that walked from only the first head would report R_X = {corp.example/auth}
// and leave corp.example/auth/jwt ownerless - the same class of defect §2.6's
// "stored explicitly, not recomputed implicitly" exists to prevent, one step
// downstream of where step 7 already pins it.
func TestOwnerSetsWalkStartsAtEveryEntryEdgeHead(t *testing.T) {
	res := collectFixture(t, "vendorplain", Options{Patterns: []string{"./cmd/v"}})
	assertReachable(t, res, "./cmd/v", "corp.example/auth", "corp.example/auth/jwt")

	assertSet(t, "R_auth", pkgStrings(attributionOf(t, res, "corp.example/auth").ReachablePackages),
		[]string{"corp.example/auth", "corp.example/auth/jwt"})
	assertSet(t, "ownerless", pkgStrings(res.Attribution().OwnerlessPackages), nil)
}

// --- A first-party assertion removes the surface entirely -----------------
//
// testdata/versioned asserts `corp.example/*` first-party, so the
// version-resolved module leaves the external surface (§4.6) and joins F0.
// There is then no external package to attribute and no root to attribute it
// to, and attribution is complete because nothing is unattributed. This is
// the mirror of the assertedexternal fixture above: the same mechanism, the
// same step-6 quantities, the opposite direction.
func TestOwnerSetsFirstPartyAssertionLeavesNoExternalSurface(t *testing.T) {
	res := collectFixture(t, "versioned", Options{Patterns: []string{"./cmd/v"}})
	assertReachable(t, res, "./cmd/v", "corp.example/auth", "corp.example/auth/jwt")

	a := res.Attribution()
	assertSet(t, "direct roots", moduleStrings(attributedModules(a)), nil)
	assertSet(t, "ownerless", pkgStrings(a.OwnerlessPackages), nil)
	if !a.Complete {
		t.Error("Complete = false, want true: this target has no external surface at all")
	}
}

// §11 "shared dep becomes sole-owned after another root changes", under the
// owner's ruling of 2026-09-27, gap batch 2: 6a and 6b. The row is a shared
// dependency's own owner set shrinking when a different root changes, so it
// is observed across two analyses of one repository: DepMag emits no post-cut
// owner map, and root_owners_after, quantified over the removed root's own
// packages, cannot express it.
//
// testdata/localvariant under --tests=include:
//
//	./...        roots x and y (y through a's external test); e owned by both
//	./cmd/tool   root x only; y is not a root, and e is owned by x alone
//
// e is a root in neither analysis, so the dependency whose owners change is
// not the root that changes. Owners is by underlying path (§4.8, §10.3).
func TestASharedDependencyBecomesSoleOwnedWhenAnotherRootChanges(t *testing.T) {
	shared := collectTests(t, "localvariant/app", "./...", "include")
	sole := collectTests(t, "localvariant/app", "./cmd/tool", "include")
	for target, res := range map[string]*Result{"./...": shared, "./cmd/tool": sole} {
		assertReachable(t, res, target, "corp.example/e")
	}

	roots := func(res *Result) []string {
		var out []string
		for _, dr := range res.DirectRoots() {
			out = append(out, string(dr.Module))
		}
		slices.Sort(out)
		return out
	}
	assertSet(t, "direct roots of ./...", roots(shared), []string{"corp.example/x", "corp.example/y"})
	assertSet(t, "direct roots of ./cmd/tool", roots(sole), []string{"corp.example/x"})

	assertSet(t, "owners(corp.example/e) under ./...",
		moduleStrings(shared.Reported().Owners["corp.example/e"]),
		[]string{"corp.example/x", "corp.example/y"})
	assertSet(t, "owners(corp.example/e) under ./cmd/tool",
		moduleStrings(sole.Reported().Owners["corp.example/e"]),
		[]string{"corp.example/x"})
}
