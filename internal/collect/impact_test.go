package collect

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// Fixtures for spec §3.2, §3.3, §3.4, §4.8 and §13.1 step 8: edge-removal
// impact, the R_X = L_X ∪ S_X partition, §3.3's two root-survival facts and
// ADR-0004 rule 3's guard on §3.4's target-level identity, over real `go list`
// graphs. internal/reach/impact_test.go pins the same function on constructed
// graphs, including shapes no Go build can produce.
//
// Every set below was measured on the fixture, not derived from the code.
// Following this package's convention, each test first guards that the
// packages it reasons about are nodes of THIS target's graph.

// impactRootOf returns one root's impact result by module path, and fails if
// that root has none: a missing root read as a zero value would turn "the root
// was dropped" into "the root loses nothing".
func impactRootOf(t *testing.T, res *Result, module string) model.ImpactResult {
	t.Helper()
	for _, r := range res.Impact() {
		if string(r.Root) == module {
			return r
		}
	}
	var have []string
	for _, r := range res.Impact() {
		have = append(have, string(r.Root))
	}
	t.Fatalf("no impact result for root %q; got %v", module, have)
	return model.ImpactResult{}
}

// assertBalance is §3.4's REACH = LOST + SHARED read off one row, by
// membership and then by count. Written here rather than delegated to
// model.ImpactResult.AssertPartition so the production assertion is not its
// own witness: Collect has already run that one by the time a test sees a
// Result.
func assertBalance(t *testing.T, r model.ImpactResult) {
	t.Helper()
	union := append(pkgStrings(r.LostPackages), pkgStrings(r.SharedPackages())...)
	slices.Sort(union)
	assertSet(t, string(r.Root)+": L_X ∪ S_X", union, pkgStrings(r.ReachablePackages))
	if len(union) != len(r.ReachablePackages) {
		t.Errorf("%s: REACH = %d, LOST + SHARED = %d (§3.4, §8.1)",
			r.Root, len(r.ReachablePackages), len(union))
	}
}

// --- §11.1's edge-removal fixture, which the spec says must fail loudly -----

// TestEdgeRemovalFixtureLosesNothing is §11.1, the normative fixture:
//
//	cmd/app -> corp.example/a          cmd/app -> corp.example/b
//	corp.example/b -> corp.example/a   corp.example/a -> corp.example/c
//
// impact(A) removes only cmd/app -> corp.example/a. After it,
// cmd/app -> b -> a -> c still stands:
//
//	lost_packages        = 0
//	root_still_reachable = true, through corp.example/b
//
// §11.1: "The expected value is exactly zero. A nonzero result means the
// implementation is deleting module nodes instead of cutting entry edges."
//
// §11.1 also expects fully_removed_modules = 0, and now that step 9's module
// accounting exists that figure is asserted directly, by name, rather than
// only through L_A being empty (MILESTONE-0007's own *Fixtures/tests*
// section, on this fixture: "what step 8 can say is that L_A is empty, so no
// module lost a package at all" - not follow-up 1, which is a separate item
// about §11.3's then-missing fixture and is closed by testdata/partialmodule,
// not by this assertion).
func TestEdgeRemovalFixtureLosesNothing(t *testing.T) {
	res := collectFixture(t, "edgeremoval", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app",
		"example.com/er/cmd/app", "corp.example/a", "corp.example/b", "corp.example/c")

	a := impactRootOf(t, res, "corp.example/a")
	assertSet(t, "L_A", pkgStrings(a.LostPackages), nil)
	assertSet(t, "R_A", pkgStrings(a.ReachablePackages),
		[]string{"corp.example/a", "corp.example/c"})
	assertSet(t, "S_A^root", pkgStrings(a.RetainedByRoot),
		[]string{"corp.example/a", "corp.example/c"})
	assertSet(t, "S_A^local", pkgStrings(a.RetainedViaLocal), nil)
	if !a.RootStillReachable {
		t.Error("root_still_reachable = false, want true (§11.1, §3.3)")
	}
	assertSet(t, "RootOwnersAfter(A)", moduleStrings(a.RootOwnersAfter),
		[]string{"corp.example/b"})
	assertSet(t, "AffectedModules(A)", moduleStrings(a.AffectedModules()), nil)
	assertSet(t, "FullyRemovedModules(A)", moduleStrings(a.FullyRemovedModules()), nil)
	if len(a.EntryEdgesRemoved) != 1 ||
		a.EntryEdgesRemoved[0] != (model.Edge{From: "example.com/er/cmd/app", To: "corp.example/a"}) {
		t.Errorf("EntryEdgesRemoved = %v, want exactly cmd/app -> corp.example/a (§2.6)",
			a.EntryEdgesRemoved)
	}

	// The mirror case, on the same graph. Without it this test would pass
	// against an implementation reporting zero lost packages for every root.
	b := impactRootOf(t, res, "corp.example/b")
	assertSet(t, "L_B", pkgStrings(b.LostPackages), []string{"corp.example/b"})
	if b.RootStillReachable {
		t.Error("root_still_reachable = true for B, want false: nothing else imports b")
	}
	assertSet(t, "RootOwnersAfter(B)", moduleStrings(b.RootOwnersAfter), nil)
	assertSet(t, "AffectedModules(B)", moduleStrings(b.AffectedModules()),
		[]string{"corp.example/b"})
	assertSet(t, "FullyRemovedModules(B)", moduleStrings(b.FullyRemovedModules()),
		[]string{"corp.example/b"})
}

// TestEdgeRemovalFixtureIdentityIsCheckedAndHolds is the positive control for
// ADR-0004 rule 3 on the same graph: attribution is complete, no root retains
// only via a `local` boundary, so the guard admits the identity and it holds.
//
//	3 distinct external − 1 lost = 2, against 2 packages of cardinality ≥ 2
//	                                    (corp.example/a and corp.example/c)
func TestEdgeRemovalFixtureIdentityIsCheckedAndHolds(t *testing.T) {
	res := collectFixture(t, "edgeremoval", Options{Patterns: []string{"./cmd/app"}})

	id := res.TargetIdentity()
	if !id.Checked {
		t.Errorf("Checked = false, want true (incomplete = %v, local retention by %v)",
			id.AttributionIncomplete, moduleStrings(id.RootsRetainingViaLocal))
	}
	if !id.Holds() {
		t.Error("Holds() = false; Collect asserts the identity where Checked is true, " +
			"so this cannot be reached without that assertion also being broken")
	}
	if id.DistinctExternalPackages != 3 || id.TotalLostPackages != 1 || id.CoOwnedPackages != 2 {
		t.Errorf("identity = (%d distinct, %d lost, %d co-owned), want (3, 1, 2)",
			id.DistinctExternalPackages, id.TotalLostPackages, id.CoOwnedPackages)
	}
}

// --- §11.4's shared-owner fixture -------------------------------------------

// TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots is §11.4:
//
//	A -> Y/p1     B -> Y/p2
//
// Two roots reach two DIFFERENT packages of one module, so §11.4's "Y
// reachable packages: 2 (A reaches 1, B reaches 1)" holds while every package
// of Y has ownership cardinality exactly 1. testdata/sharedowner is a
// different graph - both roots there reach the SAME package - and §11.4's
// expectation is not reproducible on it.
//
// §11.4's own expectations are `who` output (§6.4), which
// TestWhoSharedOwnerFixture pins. This test measures the graph fact underneath
// them: the per-package owner sets, and that each root loses its own half of Y
// (§13.1 steps 6 and 8). The module-level reading - "owners: A, B" - is
// computed here from the packages each root reaches, not read from `who`.
func TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots(t *testing.T) {
	res := collectFixture(t, "sharedmodule", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app", "example.com/sm/cmd/app",
		"corp.example/a", "corp.example/b", "corp.example/y/p1", "corp.example/y/p2")

	owners := res.Attribution().Owners
	for pkg, want := range map[model.PackageID][]string{
		"corp.example/y/p1": {"corp.example/a"},
		"corp.example/y/p2": {"corp.example/b"},
	} {
		if got := moduleStrings(owners[pkg]); !slices.Equal(got, want) {
			t.Errorf("owners(%s) = %v, want %v: each package of Y is reached through one "+
				"root only", pkg, got, want)
		}
	}

	// The module-level fact §11.4 states, derived here and not by any code
	// under test: both roots own some package of corp.example/y.
	var yOwners []string
	for _, r := range res.Attribution().Roots {
		for _, p := range r.ReachablePackages {
			if p == "corp.example/y/p1" || p == "corp.example/y/p2" {
				yOwners = append(yOwners, string(r.Module))
				break
			}
		}
	}
	assertSet(t, "roots reaching a package of corp.example/y", yOwners,
		[]string{"corp.example/a", "corp.example/b"})

	a := impactRootOf(t, res, "corp.example/a")
	assertSet(t, "L_A", pkgStrings(a.LostPackages),
		[]string{"corp.example/a", "corp.example/y/p1"})
	assertSet(t, "S_A", pkgStrings(a.SharedPackages()), nil)
	if a.RootStillReachable {
		t.Error("root_still_reachable = true for A, want false")
	}

	b := impactRootOf(t, res, "corp.example/b")
	assertSet(t, "L_B", pkgStrings(b.LostPackages),
		[]string{"corp.example/b", "corp.example/y/p2"})

	// Every package of Y is lost by exactly one root, so the identity's
	// right-hand side is zero: co-ownership of a MODULE is not co-ownership of
	// a package (§3.5's terminology note reserves "unique"/"sole-owned" for
	// ownership cardinality exactly 1).
	id := res.TargetIdentity()
	if !id.Checked || !id.Holds() {
		t.Errorf("identity: Checked = %v, Holds = %v, want both true", id.Checked, id.Holds())
	}
	if id.DistinctExternalPackages != 4 || id.TotalLostPackages != 4 || id.CoOwnedPackages != 0 {
		t.Errorf("identity = (%d distinct, %d lost, %d co-owned), want (4, 4, 0)",
			id.DistinctExternalPackages, id.TotalLostPackages, id.CoOwnedPackages)
	}
}

// --- ADR-0004 rule 3's guard, on the two graphs where it must refuse --------

// TestIdentityGuardRefusesOnLocalBoundaryAndMixedReading is the load-bearing
// acceptance criterion for this step, named on the two fixtures by name.
//
// On both, attribution is COMPLETE, so §4.8's pre-ADR guard would have
// admitted the identity - and on both the identity is false. Rule 3's second
// clause, every S_X^local empty, is what refuses. Step 8 must skip the check
// and report the condition rather than abort, and §3.4's per-row assertion is
// unconditional and must still balance.
//
// Measured on the fixtures. localboundary:
//
//	cmd/app -> corp.example/e ; cmd/app -> tools (`local`) ; tools -> e
//	R_E = {e}, L_E = ∅, S_E^local = {e};  1 − 0 = 1 against 0 co-owned
//
// mixedreading (ADR-0004's Alternative B):
//
//	cmd/app -> a, b, f ; a -> p ; b -> f (first-party, in F0) ; f -> tools -> p
//	R_A = {a, p}, L_A = {a}, S_A^local = {p};  R_B = {b}, L_B = {b}
//	3 − 2 = 1 against 0 co-owned
func TestIdentityGuardRefusesOnLocalBoundaryAndMixedReading(t *testing.T) {
	for _, tc := range []struct {
		fixture           string
		reachable         []string
		refusingRoots     []string
		distinct          int
		lost              int
		coOwned           int
		rowsRetainedLocal map[string][]string
	}{
		{
			fixture: "localboundary/app",
			reachable: []string{"example.com/lb/app/cmd/app", "example.com/lb/tools",
				"corp.example/e"},
			refusingRoots:     []string{"corp.example/e"},
			distinct:          1,
			lost:              0,
			coOwned:           0,
			rowsRetainedLocal: map[string][]string{"corp.example/e": {"corp.example/e"}},
		},
		{
			fixture: "mixedreading/app",
			reachable: []string{"example.com/mr/app/cmd/app", "example.com/mr/app/f",
				"example.com/mr/tools", "corp.example/a", "corp.example/b", "corp.example/p"},
			refusingRoots: []string{"corp.example/a"},
			distinct:      3,
			lost:          2,
			coOwned:       0,
			rowsRetainedLocal: map[string][]string{
				"corp.example/a": {"corp.example/p"},
				"corp.example/b": nil,
			},
		},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			res := collectFixture(t, tc.fixture, Options{Patterns: []string{"./cmd/app"}})
			assertReachable(t, res, "./cmd/app", tc.reachable...)

			if !res.Attribution().Complete {
				t.Fatalf("fixture broken: attribution must be COMPLETE here for this test to "+
					"separate rule 3's two clauses; ownerless = %v",
					pkgStrings(res.Attribution().OwnerlessPackages))
			}

			id := res.TargetIdentity()
			if id.Checked {
				t.Error("Checked = true, want false: rule 3's second clause refuses here")
			}
			if id.AttributionIncomplete {
				t.Error("AttributionIncomplete = true, want false: only the SECOND clause " +
					"refuses, and the report must say which one did")
			}
			assertSet(t, "RootsRetainingViaLocal", moduleStrings(id.RootsRetainingViaLocal),
				tc.refusingRoots)
			if id.DistinctExternalPackages != tc.distinct || id.TotalLostPackages != tc.lost ||
				id.CoOwnedPackages != tc.coOwned {
				t.Errorf("identity = (%d distinct, %d lost, %d co-owned), want (%d, %d, %d)",
					id.DistinctExternalPackages, id.TotalLostPackages, id.CoOwnedPackages,
					tc.distinct, tc.lost, tc.coOwned)
			}
			if id.Holds() {
				t.Error("Holds() = true, want false: this is a graph on which the identity " +
					"is false, which is why the guard must refuse it")
			}

			// REACH = LOST + SHARED still balances on every row here. The
			// per-row assertion is unconditional; only the target-level
			// identity is guarded.
			if len(res.Impact()) != len(tc.rowsRetainedLocal) {
				t.Fatalf("got %d impact rows, want %d", len(res.Impact()), len(tc.rowsRetainedLocal))
			}
			for _, r := range res.Impact() {
				assertBalance(t, r)
				assertSet(t, "S_"+string(r.Root)+"^local", pkgStrings(r.RetainedViaLocal),
					tc.rowsRetainedLocal[string(r.Root)])
			}
		})
	}
}

// TestOwnerlessTargetRefusesTheIdentityOnTheFirstClause is rule 3's other
// clause over a real graph: testdata/ownerless has no direct root at all and
// two ownerless external packages, so there is nothing to partition and
// `ownership_complete` is what refuses.
func TestOwnerlessTargetRefusesTheIdentityOnTheFirstClause(t *testing.T) {
	res := collectFixture(t, "ownerless/app", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app", "corp.example/e", "corp.example/e/sub")

	if got := len(res.Impact()); got != 0 {
		t.Errorf("got %d impact rows, want 0: the target has no direct root", got)
	}
	id := res.TargetIdentity()
	if id.Checked || !id.AttributionIncomplete {
		t.Errorf("Checked = %v, AttributionIncomplete = %v, want false and true",
			id.Checked, id.AttributionIncomplete)
	}
	assertSet(t, "RootsRetainingViaLocal", moduleStrings(id.RootsRetainingViaLocal), nil)
	if id.DistinctExternalPackages != 2 || id.TotalLostPackages != 0 {
		t.Errorf("identity = (%d distinct, %d lost), want (2, 0)",
			id.DistinctExternalPackages, id.TotalLostPackages)
	}
}

// TestSharedOwnerIdentityIsCheckedAndHolds is the second positive control,
// on §11's *two roots share a transitive* fixture:
//
//	cmd/app -> a, b ; a -> s ; b -> s
//	3 distinct external − 2 lost = 1, against 1 package of cardinality ≥ 2 (s)
//
// It is the complement of sharedmodule: there co-ownership is of a MODULE and
// the identity's right-hand side is zero, here it is of a PACKAGE and the
// right-hand side is not. edgeremoval also has packages of cardinality 2, so
// this is not the only graph exercising a non-zero right-hand side - it is the
// one where the co-owned package is a pure transitive, reached by neither root
// directly.
func TestSharedOwnerIdentityIsCheckedAndHolds(t *testing.T) {
	res := collectFixture(t, "sharedowner", Options{Patterns: []string{"./cmd/app"}})
	assertReachable(t, res, "./cmd/app", "corp.example/a", "corp.example/b", "corp.example/s")

	id := res.TargetIdentity()
	if !id.Checked || !id.Holds() {
		t.Errorf("identity: Checked = %v, Holds = %v, want both true", id.Checked, id.Holds())
	}
	if id.DistinctExternalPackages != 3 || id.TotalLostPackages != 2 || id.CoOwnedPackages != 1 {
		t.Errorf("identity = (%d distinct, %d lost, %d co-owned), want (3, 2, 1)",
			id.DistinctExternalPackages, id.TotalLostPackages, id.CoOwnedPackages)
	}

	a := impactRootOf(t, res, "corp.example/a")
	assertSet(t, "L_A", pkgStrings(a.LostPackages), []string{"corp.example/a"})
	assertSet(t, "S_A^root", pkgStrings(a.RetainedByRoot), []string{"corp.example/s"})
	assertSet(t, "S_A^local", pkgStrings(a.RetainedViaLocal), nil)
	if a.RootStillReachable {
		t.Error("root_still_reachable = true for A, want false: nothing else imports a")
	}
}

// --- REACH = LOST + SHARED on every fixture ---------------------------------

// impactTarget is one collectible fixture target. The `dir` is the directory
// Collect analyses in: a member for some workspace fixtures, and the
// workspace root for seven: cfgescape, cfgmember, cfgroot, classified,
// stagingwork, workspace, wsvendor.
type impactTarget struct {
	dir      string
	patterns []string
}

// impactTargets is one target per fixture root that Collect can analyse, plus
// the second target of the two fixtures that have one.
//
// TestEveryFixtureRootIsCoveredOrExcluded holds this list to the testdata tree,
// so a fixture added later cannot silently escape the balance check below.
var impactTargets = []impactTarget{
	{"assertedexternal/app", []string{"./cmd/app"}},
	{"assertedtail/app", []string{"./cmd/app"}},
	{"byteorder", []string{"./a/b/...", "./a-b/..."}},
	{"cgo", []string{"./cmd/c"}},
	{"classified", []string{"./app/cmd/app"}},
	{"cfgescape", []string{"example.com/esc/..."}}, {"cfgmember", []string{"./a/..."}},
	{"cfgmember", []string{"./c/..."}},
	{"cfgoutside", []string{"."}},
	{"cfgroot", []string{"./cmd/app"}},
	{"contextroots", []string{"./cmd/app"}},
	{"deadf0", []string{"./cmd/app"}},
	{"diamond", []string{"./cmd/app"}},
	{"dupimport", []string{"./cmd/app"}},
	{"edgeremoval", []string{"./cmd/app"}}, {"heuristiccues", []string{"./cmd/app"}}, {"impactlocal/app", []string{"./cmd/app"}},
	{"localboundary/app", []string{"./cmd/app"}},
	{"localdownstream/app", []string{"./cmd/app"}},
	{"localthrough/app", []string{"./cmd/app"}},
	{"matchednotreachable", []string{"./cmd/app"}},
	{"mixedclass", []string{"./cmd/app"}},
	{"mixedexternal/app", []string{"./cmd/app"}},
	{"mixedlocal", []string{"./cmd/app"}}, {"mixed", []string{"./..."}}, {"mixed", []string{"./both"}}, {"mixed", []string{"./reloc"}},
	{"mixchain", []string{"./..."}},
	{"mixchainboth", []string{"./..."}},
	{"mixdirect", []string{"./..."}},
	{"mixedreading/app", []string{"./cmd/app"}},
	{"localvariant/app", []string{"./..."}},
	{"mixshared", []string{"./..."}},
	{"nested", []string{"./cmd/app"}},
	{"outsider", []string{"."}},
	{"onlyownerless/app", []string{"./..."}},
	{"onlyownerless/app", []string{"./lib2"}},
	{"onlyownerless/app", []string{"./lib3"}},
	{"onlylocal/app", []string{"./lib"}},
	{"onlyrows/app", []string{"./lib"}},
	{"onlysurvive", []string{"./app"}}, {"overlayplain", []string{"./cmd/v"}},
	{"ownerless/app", []string{"./cmd/app"}},
	{"ownedvariant/app", []string{"./..."}},
	{"partialdepfixed", []string{"."}},
	{"partialmodule", []string{"./cmd/app"}}, {"rankflip", []string{"./cmd/app"}},
	{"pgodup", []string{"./cmd/m", "./cmd/other"}},
	{"pgoreentry", []string{"./cmd/direct", "./cmd/reentry"}},
	{"pgoshared", []string{"./..."}}, {"pgostd", []string{"./..."}},
	{"pgotestre", []string{"./cmd/..."}},
	{"pgotests", []string{"./..."}}, {"pgovariant", []string{"./..."}},
	{"pgowork/app", []string{"./cmd/..."}},
	{"reentry", []string{"./cmd/direct"}},
	{"reentry", []string{"./cmd/reentry"}}, {"replacemodule", []string{"./cmd/app"}}, {"replacewithheld/app", []string{"./cmd/app"}},
	{"sharedmodule", []string{"./cmd/app"}},
	{"sharedowner", []string{"./cmd/app"}}, {"stagingmono", []string{"./cmd/app"}}, {"stagingwork", []string{"./cmd/app"}},
	{"tags", []string{"./cmd/t"}},
	{"testmodes", []string{"./..."}},
	{"testseeds/app", []string{"./a"}},
	{"tooldir", []string{"./..."}}, {"toolvend", []string{"./..."}},
	{"toolsubject", []string{"./cmd/app", "./cmd/b"}},
	{"tooltags", []string{"./cmd/app"}}, {"tooltagsreq", []string{"./cmd/solo"}},
	{"twotargets", []string{"./cmd/alpha"}},
	{"twotargets", []string{"./cmd/beta"}},
	{"variantorder", []string{"./a/..."}},
	{"vendored", []string{"./cmd/v"}}, {"vendoredfork", []string{"./cmd/app"}},
	{"vendorplain", []string{"./cmd/v"}},
	{"versioned", []string{"./cmd/v"}},
	{"whoincomplete/app", []string{"./cmd/app"}},
	{"workoutside/app", []string{"./...", "../sib/..."}},
	{"workspace", []string{"./app/..."}},
	{"wsvendor", []string{"./app/cmd/app"}},
	{"xgroup", []string{"./..."}},
}

// impactFixturesWithNoTarget names the fixture roots deliberately absent from
// impactTargets, each with the reason. A fixture whose whole purpose is that
// collection FAILS has no impact row to balance.
var impactFixturesWithNoTarget = map[string]string{
	"missingdep": "its purpose is that collection fails offline with a missing module " +
		"(§9.2); there is no successful Result to read an impact row off",
	"partialdep": "its purpose is that collection fails when a dependency fails to " +
		"load (§9); there is no successful Result to read an impact row off",
	"cfgmodcache": "its one dependency is resolved from a module cache its own test " +
		"builds; with any other cache, collection fails offline (§9.2), so there is no " +
		"successful Result to read an impact row off",
	"newtoolchain": "its go.mod requires a toolchain newer than any local one, so " +
		"collection fails offline by design (§9.2); there is no successful Result to " +
		"read an impact row off",
}

// TestEveryFixtureRootIsCoveredOrExcluded keeps the claim "on every fixture"
// honest. Without it, a fixture added later - or one added by the same change
// that breaks the partition - would simply not be checked, and the balance
// test below would pass by not looking.
func TestEveryFixtureRootIsCoveredOrExcluded(t *testing.T) {
	covered := map[string]bool{}
	for _, tgt := range impactTargets {
		covered[strings.Split(tgt.dir, "/")[0]] = true
	}

	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	roots := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if !hasModuleFile(t, filepath.Join("testdata", e.Name())) {
			continue
		}
		roots++
		if covered[e.Name()] {
			if why, also := impactFixturesWithNoTarget[e.Name()]; also {
				t.Errorf("testdata/%s is both in impactTargets and excluded (%q)", e.Name(), why)
			}
			continue
		}
		if _, excluded := impactFixturesWithNoTarget[e.Name()]; !excluded {
			t.Errorf("testdata/%s is a fixture root with no entry in impactTargets and no "+
				"stated reason in impactFixturesWithNoTarget; §3.4's partition must be "+
				"measured on every fixture", e.Name())
		}
	}
	if roots < 20 {
		t.Fatalf("found only %d fixture roots under testdata; the walk is not seeing the "+
			"tree it is supposed to hold impactTargets to", roots)
	}
}

// hasModuleFile reports whether a directory is a fixture ROOT - the outermost
// directory of one fixture - which is what carries a go.mod or a go.work.
func hasModuleFile(t *testing.T, dir string) bool {
	t.Helper()
	for _, name := range []string{"go.mod", "go.work"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
}

// TestPartitionBalancesOnEveryFixture is §3.4's "REACH = LOST + SHARED
// (always, by construction)" measured across the whole fixture matrix,
// together with step 9's own cross-check: Σ_M PackagesLost(M) ==
// len(LostPackages) on every row.
//
// Collect already asserts the partition at runtime on every collection, so
// that half cannot fail while Collect succeeds - which is the point: it
// states that the assertion is reached on every fixture rather than only on
// the ones a test happens to read an impact row from. The membership
// comparison is written here rather than delegated to
// model.ImpactResult.AssertPartition, so the production assertion is not its
// own witness. The module-lost sum has NO runtime assertion (moduleImpacts'
// doc comment in internal/reach/impact.go records that as step 9's own
// decision, since §3.5 mandates none), so this loop is the only place it is
// checked at all - it follows from every package of LostPackages belonging to
// exactly one module in R_X's scope (ADR-0004 Proposition 2) and contributing
// exactly one to that module's PackagesLost, and this is that argument
// measured on every fixture rather than derived by hand on one.
func TestPartitionBalancesOnEveryFixture(t *testing.T) {
	rows := 0
	for _, tgt := range impactTargets {
		res := collectFixture(t, tgt.dir, Options{Patterns: slices.Clone(tgt.patterns)})
		for _, r := range res.Impact() {
			rows++
			union := append(pkgStrings(r.LostPackages), pkgStrings(r.SharedPackages())...)
			slices.Sort(union)
			assertSet(t, tgt.dir+" "+string(r.Root)+": L_X ∪ S_X",
				union, pkgStrings(r.ReachablePackages))
			if len(union) != len(r.ReachablePackages) {
				t.Errorf("%s %s: REACH = %d, LOST + SHARED = %d (§3.4, §8.1)",
					tgt.dir, r.Root, len(r.ReachablePackages), len(union))
			}

			var moduleLostSum int
			for _, m := range r.Modules {
				moduleLostSum += m.PackagesLost
			}
			if moduleLostSum != len(r.LostPackages) {
				t.Errorf("%s %s: Σ_M PackagesLost = %d, len(LostPackages) = %d (§3.5, §13.1 step 9)",
					tgt.dir, r.Root, moduleLostSum, len(r.LostPackages))
			}
		}
	}
	// Guards against the whole loop passing vacuously. Measured: the table
	// above yields more rows than this floor; the floor is a tripwire for a
	// change that stops producing impact rows, not a pinned count.
	if rows < 15 {
		t.Fatalf("only %d impact rows across the fixture matrix; the partition is being "+
			"asserted on almost nothing", rows)
	}
}

// TestFrontierFixtureImpactLosesTheModulesBeyondTheReEntry is §11.2's
// "impact(X): Y, Z lost", by membership, on reentry ./cmd/reentry: cutting
// x's one entry edge loses x and, through the first-party f outside F0, y and
// z. The fixture's other §11.2 values are asserted beside it: F0 and the
// direct roots in firstparty_test.go and directroots_test.go, `who Z` in
// who_test.go.
func TestFrontierFixtureImpactLosesTheModulesBeyondTheReEntry(t *testing.T) {
	res := collectFixture(t, "reentry", Options{Patterns: []string{"./cmd/reentry"}})
	x := impactRootOf(t, res, "corp.example/x")
	assertSet(t, "L_x", pkgStrings(x.LostPackages),
		[]string{"corp.example/x", "corp.example/y", "corp.example/z"})
	for _, m := range []model.ModuleID{"corp.example/y", "corp.example/z"} {
		if !slices.Contains(x.FullyRemovedModules(), m) {
			t.Errorf("%s is not fully removed by impact(x): %+v", m, x.Modules)
		}
	}
	assertBalance(t, x)
}
