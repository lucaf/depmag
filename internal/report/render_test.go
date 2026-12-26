package report

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// renderTargets is one target per fixture root that Collect can analyse.
//
// It mirrors internal/collect's own impactTargets, which is unexported test
// data in another package and cannot be imported. Kept as a matrix rather than
// a handful of chosen fixtures for the reason
// TestPartitionBalancesOnEveryFixture gives: the output rules below are
// properties of every screen this build can produce, and a per-fixture golden
// would pin the ones a test author happened to look at.
//
// Drift between the two lists costs coverage here and nothing else - a fixture
// missing from this one is simply not rendered - so the lists are not asserted
// equal. What IS asserted is that this list produces enough screens to be
// worth calling a matrix (TestRenderMatrixIsNotVacuous).
var renderTargets = []struct {
	dir      string
	patterns []string
}{
	{"assertedexternal/app", []string{"./cmd/app"}},
	{"assertedtail/app", []string{"./cmd/app"}},
	{"byteorder", []string{"./a/b/...", "./a-b/..."}},
	{"cgo", []string{"./cmd/c"}},
	{"classified", []string{"./app/cmd/app"}},
	{"dupimport", []string{"./cmd/app"}},
	{"edgeremoval", []string{"./cmd/app"}},
	{"localboundary/app", []string{"./cmd/app"}},
	{"localdownstream/app", []string{"./cmd/app"}},
	{"localthrough/app", []string{"./cmd/app"}},
	{"matchednotreachable", []string{"./cmd/app"}},
	{"mixedreading/app", []string{"./cmd/app"}},
	{"outsider", []string{"."}},
	{"onlyrows/app", []string{"./lib"}},
	{"ownerless/app", []string{"./cmd/app"}},
	{"partialmodule", []string{"./cmd/app"}},
	{"reentry", []string{"./cmd/direct"}},
	{"reentry", []string{"./cmd/reentry"}},
	{"sharedmodule", []string{"./cmd/app"}},
	{"sharedowner", []string{"./cmd/app"}},
	{"tags", []string{"./cmd/t"}},
	{"testmodes", []string{"./..."}},
	{"testseeds/app", []string{"./a"}},
	{"tooldir", []string{"./..."}},
	{"toolsubject", []string{"./cmd/app", "./cmd/b"}},
	{"twotargets", []string{"./cmd/alpha"}},
	{"twotargets", []string{"./cmd/beta"}},
	{"vendored", []string{"./cmd/v"}},
	{"vendorplain", []string{"./cmd/v"}},
	{"versioned", []string{"./cmd/v"}},
	{"whoincomplete/app", []string{"./cmd/app"}},
	{"workoutside/app", []string{"./...", "../sib/..."}},
	{"workspace", []string{"./app/..."}},
	{"wsvendor", []string{"./app/cmd/app"}},
	{"xgroup", []string{"./..."}},
}

// screen is one rendered output together with the collection behind it, so a
// property can be stated against both the words and the measured values they
// are supposed to describe.
type screen struct {
	name string
	out  string
	res  *collect.Result

	// who is the result a `who` screen rendered, nil on the other two.
	who *model.OwnershipResult
}

func collectTarget(t *testing.T, dir string, patterns []string) *collect.Result {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata", dir))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: abs, Patterns: patterns})
	if err != nil {
		t.Fatalf("collecting %s %v: %v", dir, patterns, err)
	}
	return res
}

// screens renders every screen this build can produce for the whole matrix:
// one `surface` per target, and one `impact` per direct root of it.
//
// Collected once per target and rendered from that one Result, so the matrix
// costs the same `go list` invocations TestPartitionBalancesOnEveryFixture
// already pays for and not one per screen.
// cachedScreens memoizes the matrix. Every property below renders the same
// screens, and re-collecting 29 fixtures once per property costs `go list`
// invocations that measure nothing new.
var cachedScreens []screen

func screens(t *testing.T) []screen {
	t.Helper()
	if cachedScreens != nil {
		return cachedScreens
	}
	var out []screen
	for _, tgt := range renderTargets {
		res := collectTarget(t, tgt.dir, tgt.patterns)
		label := tgt.dir + " " + strings.Join(tgt.patterns, " ")

		var b bytes.Buffer
		mustSurface(t, &b, res)
		out = append(out, screen{"surface " + label, b.String(), res, nil})

		for _, im := range res.Impact() {
			var ib bytes.Buffer
			if err := Impact(&ib, renderProducer, res, string(im.Root)); err != nil {
				t.Fatalf("impact %s %s: %v", label, im.Root, err)
			}
			out = append(out, screen{"impact " + label + " " + string(im.Root), ib.String(), res, nil})
		}

		// One `who` per reachable external module and package, each named
		// by kind so an ambiguous path is still rendered both ways.
		for _, q := range whoSubjects(res) {
			o, err := res.Who(q[1], q[0])
			if err != nil {
				t.Fatalf("who --%s %s %s: %v", q[0], label, q[1], err)
			}
			var wb bytes.Buffer
			if err := Who(&wb, renderProducer, res, q[1], q[0]); err != nil {
				t.Fatalf("rendering who --%s %s %s: %v", q[0], label, q[1], err)
			}
			out = append(out, screen{"who " + label + " --" + q[0] + " " + q[1], wb.String(), res, &o})
		}
	}
	cachedScreens = out
	return out
}

// TestRenderMatrixIsNotVacuous keeps every property below from passing because
// nothing was rendered. A floor, not a pinned count: measured at the commit
// that added it, the matrix yields more screens than this.
func TestRenderMatrixIsNotVacuous(t *testing.T) {
	all := screens(t)
	if len(all) < 40 {
		t.Fatalf("only %d rendered screens across the fixture matrix; the output rules "+
			"are being checked on almost nothing", len(all))
	}
}

// TestLostIsNeverShownAlone is §7.1: "never display LOST without REACH and
// SHARED on the same row".
//
// Checked on the header rather than on prose, because the header is what
// decides which columns the rows carry, and then on every data row: a header
// naming five columns above rows carrying four would satisfy a
// header-only check while showing LOST beside the wrong figure.
//
// The retained side is one column or two, and §4.8 decides which (see
// TestRetainedIsRelabelledOverAnUnresolvedBoundary). Both spellings satisfy
// §7.1: what the rule protects is that the partition is visible on the row,
// not that it is spelled SHARED.
func TestLostIsNeverShownAlone(t *testing.T) {
	checked := 0
	for _, s := range screens(t) {
		for _, header := range headerLines(s.out) {
			checked++
			if !strings.Contains(header, "REACH") {
				t.Errorf("%s: a LOST column without REACH (§7.1):\n%s", s.name, header)
			}
			retained := strings.Contains(header, "SHARED") ||
				(strings.Contains(header, "RETAINED") && strings.Contains(header, "VIA-LOCAL"))
			if !retained {
				t.Errorf("%s: a LOST column without the retained side (§7.1, §4.8):\n%s", s.name, header)
			}
		}
		checkRowWidths(t, s)

		// The impact screen shows the same partition as a block rather than a
		// row. §7.1 governs it the same way: the marginal figure is only
		// interpretable as part of its partition.
		if strings.Contains(s.out, "Packages lost") {
			checked++
			for _, want := range []string{"Reachable packages", "Retained"} {
				if !strings.Contains(s.out, want) {
					t.Errorf("%s: 'Packages lost' shown without %q (§7.1)", s.name, want)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no screen showed a LOST figure at all; §7.1 was checked on nothing")
	}
}

// headerLines returns every table header line carrying a LOST column.
func headerLines(out string) []string {
	var found []string
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "DIRECT ROOT") && strings.Contains(l, "LOST") {
			found = append(found, l)
		}
	}
	return found
}

// checkRowWidths asserts every data row under a DIRECT ROOT header carries one
// field per header column. A row short by one column puts LOST's number under
// SHARED's heading, which no prose check can see.
func checkRowWidths(t *testing.T, s screen) {
	t.Helper()
	lines := strings.Split(s.out, "\n")
	for i, l := range lines {
		if !strings.Contains(l, "DIRECT ROOT") || !strings.Contains(l, "LOST") {
			continue
		}
		want := len(strings.Fields(l)) - 1 // "DIRECT ROOT" is two words, one column
		for _, row := range lines[i+1:] {
			if strings.TrimSpace(row) == "" {
				break
			}
			if got := len(strings.Fields(row)); got != want {
				t.Errorf("%s: row %q has %d fields, header declares %d columns (§7.1)",
					s.name, row, got, want)
			}
		}
	}
}

// TestOverlapIsStatedWhereverReachOrSharedIsShown is §7.2: "Per-root REACH and
// SHARED sets overlap between roots. Summing them down a column produces a
// number larger than the distinct target surface. Every table that shows them
// states this."
//
// UNCONDITIONAL, including a table with exactly one row. §7.2's sentence
// carries no row-count condition, and the reason survives one row: a reader
// cannot tell from a single row whether the same target analysed under another
// build context would add a second. internal/report's per-rule caveat is gated
// on more than one row; that gate belongs to §4.6, over different quantities,
// whose rule it is by the owner's decision of 2026-12-19 on DEFECTS.md D14. It
// is deliberately NOT the model for this one.
func TestOverlapIsStatedWhereverReachOrSharedIsShown(t *testing.T) {
	oneRow, manyRows, splitTables, plainTables := 0, 0, 0, 0
	for _, s := range screens(t) {
		headers := headerLines(s.out)
		if len(headers) == 0 {
			continue
		}
		switch n := len(s.res.Impact()); {
		case n == 1:
			oneRow++
		case n > 1:
			manyRows++
		}
		for _, want := range []string{"Rows overlap across roots", "do not sum"} {
			if !strings.Contains(s.out, want) {
				t.Errorf("%s: a table shows REACH/SHARED without %q (§7.2):\n%s", s.name, want, s.out)
			}
		}
		// The columns the reader must not sum, AFF among them: one module can
		// lose packages under several roots (DEFECTS.md D23). The whole line
		// is compared, so FULL is not named. TestAFFOverlapsAcrossRoots
		// measures the overlap.
		want := "  Rows overlap across roots; do not sum REACH, SHARED or AFF down the columns.\n"
		if strings.Contains(s.out, "VIA-LOCAL") {
			want = "  Rows overlap across roots; do not sum REACH, RETAINED or AFF down the columns.\n"
		}
		if !strings.Contains(s.out, want) {
			t.Errorf("%s: the table does not state %q (§7.2):\n%s", s.name, want, s.out)
		}
		// The disjointness half is shape-dependent. §7.2's own sentence -
		// "Only LOST sets are pairwise disjoint" - is written for the
		// REACH/LOST/SHARED table. On the split table it is FALSE, because
		// S_X^local is pairwise disjoint too - proved by membership over
		// internal/reach/owners.go, see TestDisjointnessClaimMatchesTheSets,
		// whose VIA-LOCAL arm walks that family but cannot confirm the claim
		// on the shipped fixtures. So requiring §7.2's sentence here is
		// requiring a false statement. This test used to do exactly that.
		if strings.Contains(s.out, "VIA-LOCAL") {
			splitTables++
			if strings.Contains(s.out, "Only LOST sets are pairwise disjoint") {
				t.Errorf("%s: the split table claims only LOST is pairwise disjoint, "+
					"which is false of VIA-LOCAL (§7.2, §4.8):\n%s", s.name, s.out)
			}
			if !strings.Contains(s.out, "LOST and VIA-LOCAL sets are each pairwise disjoint") {
				t.Errorf("%s: the split table states no disjointness at all (§7.2):\n%s", s.name, s.out)
			}
			continue
		}
		plainTables++
		if !strings.Contains(s.out, "Only LOST sets are pairwise disjoint") {
			t.Errorf("%s: a REACH/LOST/SHARED table omits §7.2's sentence:\n%s", s.name, s.out)
		}
	}
	// Every arm must actually have been exercised, or the rule it carries is
	// the one nothing measured.
	if oneRow == 0 {
		t.Error("no single-row table in the matrix; §7.2's unconditional reading is unmeasured")
	}
	if manyRows == 0 {
		t.Error("no multi-row table in the matrix")
	}
	// The shape branch needs the same guard as the row-count one. Measured at
	// 28b14e5: 2 split tables and 12 unsplit ones. Drift to zero on either
	// side would silently retire that side's assertion - and the split side is
	// the one the §7.2 repair added.
	if splitTables == 0 {
		t.Error("no split REACH/LOST/RETAINED/VIA-LOCAL table in the matrix; the " +
			"split-shape disjointness sentence is unmeasured")
	}
	if plainTables == 0 {
		t.Error("no REACH/LOST/SHARED table in the matrix; §7.2's own sentence is unmeasured")
	}
}

// TestDisjointnessClaimMatchesTheSets checks the sentence the table prints
// against the sets it is about.
//
// The two halves of that sentence are NOT equally supported here, and an
// earlier version of this comment said they were.
//
// LOST is measured. It is §3.4's and ADR-0004 Proposition 1's, and the loop
// below compares real sets: measured at 28b14e5, 6 multi-root `surface`
// screens carrying 17 LOST packages between them.
//
// VIA-LOCAL rests on a proof, not on this loop. internal/reach/owners.go
// builds owners(p) from the R_X sets alone, so p ∈ R_X implies X ∈ owners(p),
// and it files p under viaLocal exactly when no module other than X owns p -
// so p ∈ S_X^local implies owners(p) = {X}, hence p ∉ R_Y and p ∉ S_Y^local
// for every Y ≠ X. That is what the split table's sentence stands on.
//
// Correction: this comment said the fixture matrix contains exactly ONE
// VIA-LOCAL package in total. ONE is the figure scoped to the 6 MULTI-ROOT
// screens - the only ones the loop below walks. As a whole-matrix count it is
// wrong, because that scoping silently excludes single-root localboundary.
// Re-measured at c98835d by a throwaway test walking screens(t) over all 29
// `surface` screens and their 20 direct roots, the matrix holds TWO VIA-LOCAL
// packages, one in each of two fixtures:
//
//	surface localboundary/app ./cmd/app  1 root, corp.example/e
//	surface mixedreading/app ./cmd/app   2 roots, corp.example/p under
//	                                     root corp.example/a
//
// Both counts agree on what this loop needs, which is the load-bearing part:
// no target has two roots EACH with a non-empty S_X^local - localboundary has
// a single root, and only one of mixedreading's two roots carries VIA-LOCAL -
// so the VIA-LOCAL loop below never compares two non-empty sets. It cannot
// fail on the shipped fixtures. It is kept as a live guard for a future
// fixture that would violate the claim, and it is thin today; building a
// fixture that would thicken it was out of scope for this step.
//
// What the arm CAN assert without a new fixture is that it is not walking an
// empty family - that VIA-LOCAL exists somewhere in the matrix at all. That
// floor is asserted below, and it is a strictly weaker statement than
// pairwise disjointness.
//
// RETAINED is asserted NOT to be disjoint somewhere in the matrix, or the
// "do not sum" half of §7.2 would be a warning against a thing that never
// happens and this test would be passing on an accident.
func TestDisjointnessClaimMatchesTheSets(t *testing.T) {
	multiRoot, overlap, lostSeen, localSeen := 0, 0, 0, 0
	for _, s := range screens(t) {
		if !strings.HasPrefix(s.name, "surface ") {
			continue
		}
		impacts := s.res.Impact()
		if len(impacts) < 2 {
			continue
		}
		multiRoot++
		seenLost := map[model.PackageID]model.ModuleID{}
		seenLocal := map[model.PackageID]model.ModuleID{}
		seenRetained := map[model.PackageID]bool{}
		for _, im := range impacts {
			for _, p := range im.LostPackages {
				if other, dup := seenLost[p]; dup {
					t.Errorf("%s: %s is LOST for both %s and %s, and the table says LOST "+
						"sets are pairwise disjoint (§3.4)", s.name, p, other, im.Root)
				}
				seenLost[p] = im.Root
				lostSeen++
			}
			for _, p := range im.RetainedViaLocal {
				localSeen++
				if other, dup := seenLocal[p]; dup {
					t.Errorf("%s: %s is VIA-LOCAL for both %s and %s, and the split table "+
						"says VIA-LOCAL sets are pairwise disjoint (§4.8)", s.name, p, other, im.Root)
				}
				seenLocal[p] = im.Root
			}
			for _, p := range im.RetainedByRoot {
				if seenRetained[p] {
					overlap++
				}
				seenRetained[p] = true
			}
		}
	}
	if multiRoot == 0 {
		t.Fatal("no multi-root target in the matrix; pairwise disjointness is unmeasured")
	}
	if lostSeen == 0 {
		t.Error("no LOST package on any multi-root screen, so the LOST arm compared nothing")
	}
	// The floor described above: not pairwise disjointness, only that the
	// VIA-LOCAL family is non-empty on a multi-root screen, so the arm is
	// walking something. Scoped to the multi-root screens this loop walks it
	// was 1 package at 28b14e5 and is still 1 at c98835d; the whole matrix
	// holds 2, for the reason given above the test.
	if localSeen == 0 {
		t.Error("no VIA-LOCAL package on any multi-root screen, so the VIA-LOCAL arm " +
			"walked an empty family and the split table's disjointness sentence rests " +
			"on its proof alone")
	}
	if overlap == 0 {
		t.Error("no RETAINED package is shared between two roots anywhere in the matrix, " +
			"so the 'do not sum' half of §7.2 is unmeasured and the disjointness half " +
			"above could pass on sets that never meet")
	}
}

// TestAFFOverlapsAcrossRoots is the measurement under the AFF half of the
// overlap statement: AFF counts modules, LOST sets are disjoint by package, and
// two roots can each lose a package of one module, which then counts toward
// both roots' AFF (§7.2, DEFECTS.md D23). If no screen of the matrix showed it,
// the statement would name a column for a thing that never happens.
func TestAFFOverlapsAcrossRoots(t *testing.T) {
	overlap := 0
	for _, s := range screens(t) {
		if !strings.HasPrefix(s.name, "surface ") {
			continue
		}
		seen := map[model.ModuleID]model.ModuleID{}
		for _, im := range s.res.Impact() {
			for _, m := range im.AffectedModules() {
				if _, dup := seen[m]; dup {
					overlap++
				}
				seen[m] = im.Root
			}
		}
	}
	if overlap == 0 {
		t.Error("no module is affected under two roots anywhere in the matrix, so the " +
			"AFF half of the overlap statement is unmeasured")
	}
}

// TestReachGlossSaysWhatRuleOneMakesItMean pins the REACH gloss against the
// sets the column actually shows, on the two targets that separate rule 1 from
// each of the readings it is not.
//
// ADR-0004 (Accepted) reserved the wording for §13.1 step 10: "the `REACH`
// column's gloss, wherever it is written, must say what rule 1 makes it mean …
// writing its wording before step 10 would be guessing." That mandate is the
// authority here, not the ADR's Negative-consequences phrasing "external
// packages this root reaches without going back through your own code", which
// read strictly is the ADR's own description of the REJECTED Alternative C
// ("the walk never enters your own code") and is false of ./cmd/reentry below.
//
// testdata/reentry is the fixture ADR-0004 argues on, and it carries both
// targets on purpose. corp.example/x is a direct root of each:
//
//	./cmd/direct   F0 = {cmd/direct, re/f}. R_x = {x}, REACH 1, because
//	               x -> f re-enters F0. Plain reachability says 3, so this
//	               target separates rule 1 from plain reachability.
//	./cmd/reentry  F0 = {cmd/reentry}. R_x = {x, y, z}, REACH 3, because f
//	               is first-party but OUTSIDE F0 and is walked through.
//	               Alternative C says 1, so this target separates rule 1
//	               from Alternative C - the one the previous gloss named.
//
// One sentence must be true of both rows. A gloss that stops the walk at
// first-party code in general is true of the first row and false of the
// second, which is exactly why the second row is asserted here.
func TestReachGlossSaysWhatRuleOneMakesItMean(t *testing.T) {
	cases := []struct {
		target string
		// reach is |R_x| under rule 1 - the number the REACH column prints.
		reach int
		// plain is the external reach ignoring rule 1's frontier stop.
		plain int
		why   string
	}{
		{
			"./cmd/direct", 1, 3,
			"F0 = {cmd/direct, re/f}, so the walk from x stops on re-entry at f",
		},
		{
			"./cmd/reentry", 3, 3,
			"F0 = {cmd/reentry}, so f is first-party but outside F0 and is walked " +
				"through to y and z; a gloss that halts at first-party code says 1 here",
		},
	}
	// The pair is the whole point: if the two targets stop being expected to
	// differ, the second stops distinguishing rule 1 from a gloss that halts
	// at any first-party package, and this test is back to measuring one
	// reading. This guard reads the table's own constants, so it can only
	// fire if an editor equalizes them; it is the per-case `got != c.reach`
	// check below that holds the fixtures to those constants.
	if cases[0].reach == cases[1].reach {
		t.Fatal("the two targets are no longer expected to print different REACH " +
			"figures, so they no longer separate rule 1 from Alternative C")
	}

	want := flatten(strings.Join(reachGloss, " "))

	for _, c := range cases {
		res := collectTarget(t, "reentry", []string{c.target})

		var im *model.ImpactResult
		for i := range res.Impact() {
			if res.Impact()[i].Root == "corp.example/x" {
				im = &res.Impact()[i]
			}
		}
		if im == nil {
			t.Fatalf("fixture drifted: corp.example/x is not a direct root of reentry %s", c.target)
		}
		if got := len(im.ReachablePackages); got != c.reach {
			t.Fatalf("%s: REACH(corp.example/x) = %d, want %d: %s", c.target, got, c.reach, c.why)
		}
		if got := plainExternalReach(res, im.ReachablePackages); got != c.plain {
			t.Fatalf("%s: plain reachability from corp.example/x covers %d external "+
				"packages, want %d; the fixture has drifted and the readings this test "+
				"separates are no longer the ones it names", c.target, got, c.plain)
		}

		var surf, imp bytes.Buffer
		mustSurface(t, &surf, res)
		if err := Impact(&imp, renderProducer, res, "corp.example/x"); err != nil {
			t.Fatal(err)
		}
		for _, s := range []screen{
			{c.target + " surface", surf.String(), res, nil},
			{c.target + " impact", imp.String(), res, nil},
		} {
			if !strings.Contains(flatten(s.out), want) {
				t.Errorf("%s: the REACH gloss is not on the screen:\n%s", s.name, s.out)
			}
			if strings.Contains(flatten(s.out), "packages reachable from this root") {
				t.Errorf("%s: the stale plain-reachability gloss is back:\n%s", s.name, s.out)
			}
			if strings.Contains(flatten(s.out), "without going back through your own code") {
				t.Errorf("%s: the gloss states ADR-0004's rejected Alternative C, which is "+
					"false on ./cmd/reentry:\n%s", s.name, s.out)
			}
		}
	}
}

// flatten collapses every run of whitespace to one space, so a sentence can be
// asserted independently of where it was wrapped for the column it sits in.
func flatten(s string) string { return strings.Join(strings.Fields(s), " ") }

// plainExternalReach counts the external packages reachable from a starting
// set WITHOUT rule 1's frontier stop - the number the old gloss described.
// Written over collect.Result.Packages, which carries every collected node's
// import list, so it needs nothing from internal/reach.
func plainExternalReach(r *collect.Result, from []model.PackageID) int {
	edges := map[model.PackageID][]model.PackageID{}
	external := map[model.PackageID]bool{}
	class := map[model.ModuleID]model.OwnershipClass{}
	for _, m := range r.Modules {
		class[m.ID] = m.Ownership
	}
	for _, p := range r.Packages {
		edges[p.ID] = p.Imports
		external[p.ID] = p.Module != "" && class[p.Module] == model.External
	}
	seen := map[model.PackageID]bool{}
	var walk func(model.PackageID)
	walk = func(p model.PackageID) {
		if seen[p] {
			return
		}
		seen[p] = true
		for _, q := range edges[p] {
			walk(q)
		}
	}
	for _, p := range from {
		walk(p)
	}
	n := 0
	for p := range seen {
		if external[p] {
			n++
		}
	}
	return n
}

// scoreWords is §7.3's list, plus the two shapes it forbids by construction: a
// percentage sign, and a letter grade. "Ratios may be shown as evidence" - so
// `lost/reach: 71 / 111` is permitted and is not matched here - "but are never
// ranked on, and never converted into a judgement".
var scoreWords = regexp.MustCompile(`(?i)\b(score|scored|scoring|grade|graded|grading|` +
	`risk|risky|rating|rated|efficiency|efficient|health|healthy|severity|severe)\b|%`)

// TestNoScoreVocabulary is §7.3: "DepMag emits no score, grade, risk rating, or
// efficiency percentage."
func TestNoScoreVocabulary(t *testing.T) {
	for _, s := range screens(t) {
		if m := scoreWords.FindString(s.out); m != "" {
			t.Errorf("%s: rendered output contains scoring vocabulary %q (§7.3)", s.name, m)
		}
	}
}

// citationMarks are the two shapes a reference to the specification or the
// decision ledger takes in text: a section sign and an ADR number.
var citationMarks = regexp.MustCompile(`§|ADR-`)

// TestNoCitationOnScreen: no rendered screen cites the specification or an
// ADR. Code comments and test failure messages keep their citations - they are
// how a line is traced to the rule it satisfies - but a screen is read by
// users. cmd/depmag's TestNoCitationInCLIOutput covers the text written
// outside this package.
func TestNoCitationOnScreen(t *testing.T) {
	for _, s := range screens(t) {
		if m := citationMarks.FindString(s.out); m != "" {
			t.Errorf("%s: rendered output cites %q:\n%s", s.name, m, s.out)
		}
	}
}

// TestTotalsCrossCheckIsMentionedOnlyWhenNotRun: when the guard admits the
// §3.4 identity it is asserted at runtime and holds, and the screen says
// nothing about it; when the guard refuses, §4.8 requires the screen to say
// so. Only `surface` renders the block.
//
// The refusal must also say which clause refused. For the second clause that
// means two things inside the block. It must give the reason, "survives only
// across", so a block that lists roots without saying why they are listed
// fails here. And it must name every root in RootsRetainingViaLocal, read from
// the result rather than from the words, so a block that loses its root list
// fails here too. mixedreading/app ./cmd/app is the pinned instance:
// corp.example/a retains corp.example/p only across example.com/mr/tools.
func TestTotalsCrossCheckIsMentionedOnlyWhenNotRun(t *testing.T) {
	const heading = "Totals cross-check not run, because:"
	var checked, refused, expected int
	sawPinned := false
	for _, s := range screens(t) {
		if !strings.HasPrefix(s.name, "surface ") {
			continue
		}
		mentioned := strings.Contains(s.out, "cross-check")
		if s.res.Reported().Identity.Checked {
			checked++
			if mentioned {
				t.Errorf("%s: the identity held and the screen still mentions the check:\n%s", s.name, s.out)
			}
			continue
		}
		refused++
		i := strings.Index(s.out, heading)
		if i < 0 {
			t.Errorf("%s: the guard refused and the screen does not say so (§4.8):\n%s", s.name, s.out)
			continue
		}
		block := s.out[i:]
		if j := strings.Index(block, "\n\n"); j >= 0 {
			block = block[:j]
		}
		block += "\n"
		if len(s.res.Reported().Identity.RootsRetainingViaLocal) > 0 &&
			!strings.Contains(block, "survives only across") {
			t.Errorf("%s: the refusal lists roots without saying why they are listed (§4.8):\n%s",
				s.name, block)
		}
		for _, root := range s.res.Reported().Identity.RootsRetainingViaLocal {
			expected++
			if !strings.Contains(block, "\n    "+string(root)+"\n") {
				t.Errorf("%s: the refusal does not name %s, a root retaining only across a "+
					"local boundary (§4.8):\n%s", s.name, root, block)
			}
		}
		if s.name == "surface mixedreading/app ./cmd/app" {
			sawPinned = strings.Contains(block, "\n    corp.example/a\n")
		}
	}
	if checked == 0 || refused == 0 {
		t.Fatalf("the matrix has %d checked and %d refused `surface` screens; both halves "+
			"need at least one", checked, refused)
	}
	if expected == 0 || !sawPinned {
		t.Fatalf("the second clause is unmeasured: %d root(s) across the matrix retain only "+
			"across a local boundary, and the mixedreading refusal naming corp.example/a is %v",
			expected, sawPinned)
	}
}

// TestEveryScreenCarriesItsScope is §7.6: "Target and effective build context
// (§2.2.1) appear in every output format, human and machine - including module
// mode, and the identity of any -modfile or -overlay in effect."
//
// The target is asserted to be the string Result.Target carries, not merely
// some path: DEFECTS.md D1's repair normalizes that one field at the
// collection boundary, and a renderer echoing anything else would be a second
// instance the repair does not close.
func TestEveryScreenCarriesItsScope(t *testing.T) {
	for _, s := range screens(t) {
		for _, tgt := range s.res.Target {
			if !strings.Contains(s.out, tgt) {
				t.Errorf("%s: the target %q is not on the screen (§7.6)", s.name, tgt)
			}
		}
		ctx := s.res.Context
		for _, want := range []string{
			ctx.GOOS + "/" + ctx.GOARCH,
			"cgo=",
			"mode=" + string(ctx.Mode),
			"tests=" + ctx.Tests,
		} {
			if !strings.Contains(s.out, want) {
				t.Errorf("%s: the effective build context omits %q (§7.6, §2.2.1)", s.name, want)
			}
		}
	}
}

// TestScopeCarriesModfileAndOverlayIdentity is the half of §7.6 the fixture
// matrix cannot reach: no fixture is analysed under a -modfile or an -overlay,
// so rendering every fixture would leave that clause unmeasured while looking
// covered.
//
// The identity is injected into the resolved context rather than produced by a
// new fixture, because what is under test is the RENDERER: buildctx already
// has its own tests for resolving and digesting those files, and a fixture
// would re-measure those instead of this.
func TestScopeCarriesModfileAndOverlayIdentity(t *testing.T) {
	res := collectTarget(t, "twotargets", []string{"./cmd/alpha"})
	res.Context.ModFile = &buildctx.FileRef{RelPath: "go.alt.mod", Digest: "d1d1d1d1"}
	res.Context.Overlay = &buildctx.FileRef{RelPath: "overlay.json", Digest: "0ver1ay0"}

	var b bytes.Buffer
	mustSurface(t, &b, res)
	for _, want := range []string{"go.alt.mod", "d1d1d1d1", "overlay.json", "0ver1ay0"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("§7.6 requires -modfile and -overlay identity on every screen; %q missing:\n%s",
				want, b.String())
		}
	}
}

// TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom is §4.4: "`local`
// exists to be seen. It is rendered on the same screen as the counts it is
// excluded from", and "A count that excludes an unclassified bucket must say so
// beside the count."
//
// Both halves are checked. The list alone would satisfy a reader who already
// knows the counts exclude it; the disclaimer is what tells one who does not.
// Over EVERY screen, not only `surface`. §4.4's sentence carries no command
// condition, and `impact` shows four counts that exclude the bucket -
// Reachable packages, Packages lost, Affected modules, Modules fully removed.
// The earlier form of this test skipped every screen whose name did not begin
// "surface ", which encoded the narrower reading rather than measuring it.
func TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom(t *testing.T) {
	withLocal, onImpact := 0, 0
	for _, s := range screens(t) {
		locals := localModules(s)
		if len(locals) == 0 {
			if strings.Contains(s.out, "Unclassified local modules") {
				t.Errorf("%s: a local bucket is shown for a target that has none", s.name)
			}
			continue
		}
		withLocal++
		if !strings.Contains(s.out, "Unclassified local modules") {
			t.Errorf("%s: %d local module(s) and no bucket (§4.4):\n%s", s.name, len(locals), s.out)
		}
		if !strings.Contains(s.out, "not counted above") {
			t.Errorf("%s: the bucket does not say the counts exclude it (§4.4):\n%s", s.name, s.out)
		}
		// The counts the bucket is excluded from, named per screen: §6.2's
		// three surface figures, §6.3's partition and module quantities.
		counts := "external packages:"
		if !strings.HasPrefix(s.name, "surface ") {
			counts = "Reachable packages"
			onImpact++
		}
		if !strings.Contains(s.out, counts) {
			t.Errorf("%s: the bucket is not on the same screen as %q (§4.4)", s.name, counts)
		}
		for _, m := range locals {
			if !strings.Contains(s.out, m) {
				t.Errorf("%s: the local module %q is not named in the bucket (§4.4)", s.name, m)
			}
		}
	}
	if withLocal == 0 {
		t.Fatal("no fixture in the matrix has an unclassified local module; §4.4 is unmeasured")
	}
	if onImpact == 0 {
		t.Fatal("no `impact` screen in the matrix has an unclassified local module; §4.4 " +
			"on that screen is unmeasured. localboundary/app and mixedreading/app supply it.")
	}
}

func localModules(s screen) []string {
	var out []string
	for _, m := range s.res.Modules {
		if m.Ownership == "local" {
			out = append(out, string(m.ID))
		}
	}
	return out
}

// TestRetainedIsRelabelledOverAnUnresolvedBoundary is §4.8's display rule and
// the exclusivity claim it rests on:
//
//	"when any root's reported S_X^local is non-empty, the column is split, or
//	 SHARED is relabelled RETAINED with the packages of S_X^local reported
//	 separately. The 'through other roots' wording is never used over them"
//
// Every target here has `local` origins alone; origins_test.go in cmd/depmag
// holds the screens where some origin is of another kind.
//
// Stated as a NEGATIVE over every screen of such a target, not only over the
// row that retains via the boundary: one target described in two vocabularies
// on two screens is the confusion the rule exists to prevent.
//
// The positive arm is asserted too. A negative that no fixture can violate
// passes on an implementation that never renders the split at all.
func TestRetainedIsRelabelledOverAnUnresolvedBoundary(t *testing.T) {
	exercised := 0
	for _, s := range screens(t) {
		local := false
		for _, im := range s.res.Impact() {
			if len(im.RetainedViaLocal) > 0 {
				local = true
			}
		}
		if !local {
			continue
		}
		exercised++
		if strings.Contains(s.out, "through other roots") {
			t.Errorf("%s: 'through other roots' used on a target with a non-empty "+
				"S_X^local (§4.8):\n%s", s.name, s.out)
		}
		if !strings.Contains(s.out, "local") {
			t.Errorf("%s: the packages of S_X^local are not reported at all (§4.8):\n%s", s.name, s.out)
		}
	}
	if exercised == 0 {
		t.Fatal("no fixture in the matrix has a non-empty S_X^local; §4.8's display " +
			"rule is unmeasured. testdata/localboundary and testdata/mixedreading " +
			"are the two that supply it.")
	}
	// And the wording IS used where it is true, so the negative above is not
	// passing because the phrase was removed from the tool.
	used := false
	for _, s := range screens(t) {
		if strings.Contains(s.out, "through other roots") {
			used = true
		}
	}
	if !used {
		t.Error("no screen uses 'through other roots' anywhere; §6.2's legend is the " +
			"accurate label when every reported S_X^local is empty, and the negative above " +
			"would pass vacuously without it")
	}
}

// §11 "local replace to a vendored fork": classified `local`, listed as
// unclassified. vendoredfork replaces github.com/upstream/lib v1.4.0 with
// ./third_party/lib, a copy inside the repository that keeps its upstream
// path; its requirement carries a real version. The module is local, decided
// by the replacement and not by its version or path; on the surface screen
// the external counts are zero, and the module is in the unclassified-local
// bucket beside them, with its replacement shown.
func TestALocalReplaceToAVendoredForkIsListedAsUnclassified(t *testing.T) {
	const fork = "github.com/upstream/lib"
	res := collectTarget(t, "vendoredfork", []string{"./cmd/app"})

	var got *model.Module
	for i := range res.Modules {
		if res.Modules[i].Path == fork {
			got = &res.Modules[i]
		}
	}
	if got == nil {
		t.Fatalf("%s is not in modules: %v", fork, res.Modules)
	}
	if got.Version != "v1.4.0" || got.Replace == nil || got.Replace.RelDir != "third_party/lib" {
		t.Fatalf("fixture broken: %s = %+v, want v1.4.0 replaced => ./third_party/lib", fork, got)
	}
	if got.Ownership != model.Local || got.DecidedBy != model.ByReplaceLocal {
		t.Errorf("%s = %s decided_by %s, want local decided_by replace-local", fork, got.Ownership, got.DecidedBy)
	}
	out := renderSurface(t, res)
	for _, want := range []string{
		"external packages:     0",
		"external modules:      0",
		"Unclassified local modules: 1     (not counted above)",
		"  " + fork + "  [replace -> ./third_party/lib]",
		"Classify these in .depmag.json",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("surface screen lacks %q:\n%s", want, out)
		}
	}
}
