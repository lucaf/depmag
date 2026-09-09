package report

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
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
	{"ownerless/app", []string{"./cmd/app"}},
	{"partialmodule", []string{"./cmd/app"}},
	{"reentry", []string{"./cmd/direct"}},
	{"reentry", []string{"./cmd/reentry"}},
	{"sharedmodule", []string{"./cmd/app"}},
	{"sharedowner", []string{"./cmd/app"}},
	{"tags", []string{"./cmd/t"}},
	{"testseeds/app", []string{"./a"}},
	{"tooldir", []string{"./..."}},
	{"twotargets", []string{"./cmd/alpha"}},
	{"twotargets", []string{"./cmd/beta"}},
	{"vendored", []string{"./cmd/v"}},
	{"vendorplain", []string{"./cmd/v"}},
	{"versioned", []string{"./cmd/v"}},
	{"workoutside/app", []string{"./...", "../sib/..."}},
	{"workspace", []string{"./app/..."}},
	{"wsvendor", []string{"./app/cmd/app"}},
}

// screen is one rendered output together with the collection behind it, so a
// property can be stated against both the words and the measured values they
// are supposed to describe.
type screen struct {
	name string
	out  string
	res  *collect.Result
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
		Surface(&b, res)
		out = append(out, screen{"surface " + label, b.String(), res})

		for _, im := range res.Impact() {
			var ib bytes.Buffer
			if err := Impact(&ib, res, string(im.Root)); err != nil {
				t.Fatalf("impact %s %s: %v", label, im.Root, err)
			}
			out = append(out, screen{"impact " + label + " " + string(im.Root), ib.String(), res})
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
// and DEFECTS.md D14 records that it is wrong even there. It is deliberately
// NOT the model for this one.
func TestOverlapIsStatedWhereverReachOrSharedIsShown(t *testing.T) {
	oneRow, manyRows := 0, 0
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
		for _, want := range []string{
			"Rows overlap across roots",
			"do not sum",
			"Only LOST sets are pairwise disjoint",
		} {
			if !strings.Contains(s.out, want) {
				t.Errorf("%s: a table shows REACH/SHARED without %q (§7.2):\n%s", s.name, want, s.out)
			}
		}
	}
	// Both arms must actually have been exercised, or the unconditional half
	// of this rule is the half nothing measured.
	if oneRow == 0 {
		t.Error("no single-row table in the matrix; §7.2's unconditional reading is unmeasured")
	}
	if manyRows == 0 {
		t.Error("no multi-row table in the matrix")
	}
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
	Surface(&b, res)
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
func TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom(t *testing.T) {
	withLocal := 0
	for _, s := range screens(t) {
		if !strings.HasPrefix(s.name, "surface ") {
			continue
		}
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
		if !strings.Contains(s.out, "external packages:") {
			t.Errorf("%s: the bucket is not on the same screen as the counts (§4.4)", s.name)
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
//	"when any S_X^local is non-empty, the column is split, or SHARED is
//	 relabelled RETAINED with the local portion reported separately. The
//	 'through other roots' wording is never used over an unresolved boundary."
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
			t.Errorf("%s: the local portion is not reported at all (§4.8):\n%s", s.name, s.out)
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
			"accurate label when every S_X^local is empty, and the negative above " +
			"would pass vacuously without it")
	}
}
