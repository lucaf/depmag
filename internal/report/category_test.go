package report

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// §5.2 and §11's `golang.org/x/*` row: "counted external, grouped
// separately". Grouping changes presentation only and never a count.

func mustSurface(t *testing.T, w io.Writer, res *collect.Result) {
	t.Helper()
	if err := Surface(w, renderProducer, res); err != nil {
		t.Fatal(err)
	}
}

// TestGroupingUsesThePatternBoundary is §4.6's `/*` rule applied to §5.2's
// one prefix: the prefix itself or the prefix followed by `/`, never
// mid-element. The last three are the neighbouring categories no site naming
// this rule includes; they are pinned as other external so that widening the
// group is a visible change to this test, not a side effect.
func TestGroupingUsesThePatternBoundary(t *testing.T) {
	in := []model.ModuleID{"golang.org/x", "golang.org/x/text", "golang.org/x/net/v2"}
	out := []model.ModuleID{"golang.org/xyz", "golang.org/x-net", "golang.org",
		"google.golang.org/grpc", "gopkg.in/yaml.v3", "github.com/golang/protobuf"}
	for _, m := range in {
		if s, err := splitModules("t", 1, []model.ModuleID{m}); err != nil || s.group != 1 {
			t.Errorf("%s: got %+v, %v; want it in %s", m, s, err, groupPattern)
		}
	}
	for _, m := range out {
		if s, err := splitModules("t", 1, []model.ModuleID{m}); err != nil || s.other != 1 {
			t.Errorf("%s: got %+v, %v; want it in %s", m, s, err, otherExternal)
		}
	}
}

// TestUnbalancedSplitIsAnError is the runtime assertion's own contract: a
// split over a set other than the one counted, or over a count that holds a
// module twice, is returned as an error rather than printed.
func TestUnbalancedSplitIsAnError(t *testing.T) {
	for _, c := range []struct {
		name  string
		total int
		mods  []model.ModuleID
	}{
		{"total from a larger set", 2, []model.ModuleID{"golang.org/x/text"}},
		{"total from a smaller set", 0, []model.ModuleID{"golang.org/x/text"}},
		{"a module counted twice", 2, []model.ModuleID{"golang.org/x/text", "golang.org/x/text"}},
	} {
		if _, err := splitModules("t", c.total, c.mods); err == nil ||
			!strings.Contains(err.Error(), "internal invariant violated") {
			t.Errorf("%s: got %v, want an internal-invariant error", c.name, err)
		}
	}
}

// groupedCounts reads every grouped count off a screen: a count line
// immediately followed by the group line and the other-external line. It
// returns the three figures per grouped count, in screen order.
func groupedCounts(t *testing.T, out string) [][3]int {
	t.Helper()
	last := func(l string) (int, bool) {
		f := strings.Fields(l)
		if len(f) == 0 {
			return 0, false
		}
		n, err := strconv.Atoi(f[len(f)-1])
		return n, err == nil
	}
	lines := strings.Split(out, "\n")
	var got [][3]int
	for i := 0; i+2 < len(lines); i++ {
		g, o := strings.TrimSpace(lines[i+1]), strings.TrimSpace(lines[i+2])
		if !strings.HasPrefix(g, groupPattern) || !strings.HasPrefix(o, otherExternal) {
			continue
		}
		total, ok1 := last(lines[i])
		gn, ok2 := last(g)
		on, ok3 := last(o)
		if !ok1 || !ok2 || !ok3 {
			t.Fatalf("unparseable grouped count at %q / %q / %q", lines[i], g, o)
		}
		got = append(got, [3]int{total, gn, on})
	}
	return got
}

// TestEveryGroupedCountBalancesOnEveryScreen is §5.2's "It never changes a
// count", read off the rendered text of the whole matrix: every surface
// screen splits its external-module and direct-root counts, every impact
// screen its two module
// counts, each split sums to the count above it, and the group line is
// printed at zero too (the owner's ruling for step 15). `who` carries none,
// by the owner's ruling (MILESTONE-0010).
func TestEveryGroupedCountBalancesOnEveryScreen(t *testing.T) {
	sawZero, sawGroup := false, false
	for _, s := range screens(t) {
		got := groupedCounts(t, s.out)
		want := 0
		switch {
		case strings.HasPrefix(s.name, "surface "):
			want = 2
		case strings.HasPrefix(s.name, "impact "):
			want = 2
		}
		if len(got) != want {
			t.Errorf("%s: %d grouped counts, want %d:\n%s", s.name, len(got), want, s.out)
			continue
		}
		for _, g := range got {
			if g[1]+g[2] != g[0] {
				t.Errorf("%s: %s %d + %s %d != %d", s.name, groupPattern, g[1], otherExternal, g[2], g[0])
			}
			sawZero = sawZero || g[1] == 0
			sawGroup = sawGroup || g[1] > 0
		}
	}
	if !sawZero || !sawGroup {
		t.Fatalf("matrix never shows both an empty and a non-empty group (empty %v, "+
			"non-empty %v); the property is checked on one side only", sawZero, sawGroup)
	}
}

// TestGoXIsCountedExternalAndGroupedSeparately is §11's row on
// internal/collect/testdata/xgroup, target ./... :
//
//	cmd/app -> app -> corp.example/c -> golang.org/x/text/unicode
//	                                 -> golang.org/xyz
//	               -> golang.org/x/text
//	app_test.go    -> golang.org/x/sync/errgroup   (test-only)
//
// golang.org/xyz is the boundary adversary: a bare string-prefix match would
// group it. golang.org/x/sync is reached only by a test, so under
// --tests=only the analysed and the projected module sets split differently,
// and only the projected split sums to the printed count.
func TestGoXIsCountedExternalAndGroupedSeparately(t *testing.T) {
	res := collectMode(t, "xgroup", []string{"./..."}, "exclude")
	for _, m := range res.Modules {
		if strings.HasPrefix(string(m.ID), "golang.org/") && m.Ownership != model.External {
			t.Errorf("%s classified %s; §5.2 counts golang.org/x/* as external", m.ID, m.Ownership)
		}
	}
	rep := res.Reported()
	if len(rep.ExternalModules) != 3 {
		t.Fatalf("fixture drifted: %d external modules %v, want c, x/text, xyz",
			len(rep.ExternalModules), rep.ExternalModules)
	}
	if got := groupedCounts(t, renderSurface(t, res)); len(got) != 2 ||
		got[0] != [3]int{3, 1, 2} || got[1] != [3]int{2, 1, 1} {
		t.Errorf("surface --tests=exclude: grouped %v, want external modules 3 = 1 + 2 "+
			"(golang.org/x/text; corp.example/c, golang.org/xyz) and direct roots "+
			"2 = 1 + 1 (golang.org/x/text; corp.example/c)", got)
	}

	// corp.example/c loses c, xyz and x/text/unicode; x/text keeps its root
	// package through the other root, so it is affected but not fully
	// removed, and the fully-removed group is empty and printed.
	var b bytes.Buffer
	if err := Impact(&b, renderProducer, res, "corp.example/c"); err != nil {
		t.Fatal(err)
	}
	if got := groupedCounts(t, b.String()); len(got) != 2 ||
		got[0] != [3]int{3, 1, 2} || got[1] != [3]int{2, 0, 2} {
		t.Errorf("impact corp.example/c: grouped %v, want affected 3 = 1 + 2 and "+
			"fully removed 2 = 0 + 2:\n%s", got, b.String())
	}

	only := collectMode(t, "xgroup", []string{"./..."}, "only")
	orep := only.Reported()
	if len(orep.AnalysedExternalModules) != 4 || len(orep.ExternalModules) != 1 {
		t.Fatalf("fixture drifted: analysed %v, projected %v; want four analysed and "+
			"golang.org/x/sync alone projected", orep.AnalysedExternalModules, orep.ExternalModules)
	}
	// Two denominators on one screen: external modules are projected
	// (golang.org/x/sync alone), direct roots are not (§10.2 lists every root
	// of F0(G_test): c, x/sync, x/text).
	if got := groupedCounts(t, renderSurface(t, only)); len(got) != 2 ||
		got[0] != [3]int{1, 1, 0} || got[1] != [3]int{3, 2, 1} {
		t.Errorf("surface --tests=only: grouped %v, want the projected 1 = 1 + 0 and "+
			"the unprojected direct roots 3 = 2 + 1", got)
	}
	// The split an implementation over the analysed set would compute, 2 + 2,
	// does not balance against the projected count, and the assertion says so.
	if _, err := splitModules("t", len(orep.ExternalModules), orep.AnalysedExternalModules); err == nil {
		t.Error("a split over the analysed modules balanced against the projected count")
	}
	b.Reset()
	if err := Impact(&b, renderProducer, only, "golang.org/x/sync"); err != nil {
		t.Fatal(err)
	}
	if got := groupedCounts(t, b.String()); len(got) != 2 ||
		got[0] != [3]int{1, 1, 0} || got[1] != [3]int{1, 1, 0} {
		t.Errorf("impact --tests=only golang.org/x/sync: grouped %v, want 1 = 1 + 0 twice", got)
	}
	// corp.example/c reaches no test-only package, so its projected module
	// counts are zero while its analysed ones are 3 and 2. A split taken with
	// its total from the analysed result balances and prints 0 = 1 + 2 or
	// 3 = 1 + 2; only the projected one prints zeroes throughout.
	b.Reset()
	if err := Impact(&b, renderProducer, only, "corp.example/c"); err != nil {
		t.Fatal(err)
	}
	if got := groupedCounts(t, b.String()); len(got) != 2 ||
		got[0] != [3]int{0, 0, 0} || got[1] != [3]int{0, 0, 0} {
		t.Errorf("impact --tests=only corp.example/c: grouped %v, want 0 = 0 + 0 twice:\n%s", got, b.String())
	}
}

// TestProjectionNoteSaysWhichSetEachSplitIsOver is the owner's step-15 ruling
// that, under --tests=only, the screen says which set each split is over. On
// xgroup the two surface splits differ (external modules 1 = 1 + 0 over the
// projected set, direct roots 3 = 2 + 1 over every root), so a note naming
// the wrong one as projected is false there.
func TestProjectionNoteSaysWhichSetEachSplitIsOver(t *testing.T) {
	only := collectMode(t, "xgroup", []string{"./..."}, "only")
	projected, unprojected, ok := strings.Cut(
		flatten(block(renderSurface(t, only), "Test-only projection")), "Not projected")
	if !ok {
		t.Fatalf("surface --tests=only prints no \"Not projected\" sentence")
	}
	if want := "the " + groupPattern + " split under external modules"; !strings.Contains(projected, want) {
		t.Errorf("surface: the projected sentence does not name %q: %s", want, projected)
	}
	// "root", not "direct root": the screen's own term is "direct-root count".
	// Lower-cased first, so no capitalisation of it passes.
	if strings.Contains(strings.ToLower(projected), "root") {
		t.Errorf("surface: the projected sentence names the direct roots: %s", projected)
	}
	if want := "the direct-root count and the " + groupPattern + " split under it"; !strings.Contains(unprojected, want) {
		t.Errorf("surface: the not-projected sentence does not name %q: %s", want, unprojected)
	}

	for _, root := range []string{"corp.example/c", "golang.org/x/sync"} {
		var b bytes.Buffer
		if err := Impact(&b, renderProducer, only, root); err != nil {
			t.Fatal(err)
		}
		projected, _, _ := strings.Cut(flatten(block(b.String(), "Test-only projection")), "Not projected")
		if want := "the " + groupPattern + " splits under them"; !strings.Contains(projected, want) {
			t.Errorf("impact %s: the projected sentence does not name %q: %s", root, want, projected)
		}
	}
}
