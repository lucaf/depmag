package report

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// §11's "the same external package imported by the target and by a local
// module the target imports", on the screen. localboundary ./cmd/app is the
// row's shape: cmd/app imports corp.example/e and the local module tools,
// which imports e too. Attribution is complete and the one direct root's
// S_X^local is non-empty, so the guard refuses on its second clause alone,
// and the screen must say that and only that: "the report states that the
// `S_X^local` condition failed, not `ownership_complete`".
//
// Pinned here rather than read off renderTargets, whose entries nothing holds
// to the testdata tree. A renderer printing the incompleteness line whenever
// any root retains via local fails it.
func TestTheIdentityRefusalOnALocalBoundaryNamesOnlyItsOwnClause(t *testing.T) {
	res := collectTarget(t, "localboundary/app", []string{"./cmd/app"})
	rep := res.Reported()
	if !rep.Complete {
		t.Fatalf("fixture drifted: ownership_complete is false on localboundary ./cmd/app")
	}
	id := rep.Identity
	if id.Checked || id.AttributionIncomplete ||
		len(id.RootsRetainingViaLocal) != 1 || id.RootsRetainingViaLocal[0] != "corp.example/e" {
		t.Fatalf("reported identity = %+v, want refused on the second clause alone, by corp.example/e", id)
	}

	var b bytes.Buffer
	mustSurface(t, &b, res)
	out := b.String()
	const heading = "Totals cross-check not run, because:"
	i := strings.Index(out, heading)
	if i < 0 {
		t.Fatalf("the refusal is not stated:\n%s", out)
	}
	refusal := block(out[i:], heading)
	want := heading + "\n" +
		"  these roots have surface that survives only across an unresolved local boundary:\n" +
		"    corp.example/e"
	if refusal != want {
		t.Errorf("the refusal reads\n%s\nwant\n%s", refusal, want)
	}
	if strings.Contains(out, "ownership attribution is incomplete") {
		t.Errorf("the screen states the ownership_complete condition, which held:\n%s", out)
	}
	if got := firstLine(out, "Ownership attribution"); got != "complete" {
		t.Errorf("attribution reads %q, want complete:\n%s", got, out)
	}
}

// §11's "`impact` under incomplete attribution": "runs; `LOST` valid; retained
// split shown; condition stated". onlyownerless ./lib2 is a target with a
// direct root and incomplete attribution: corp.example/e is reached from lib2
// only through the local module tools, and lib2's test imports e/et directly.
// Under --tests=include the boundary is listed; under --tests=only the
// boundaries are projected away and completeness is not (§10.2), so the
// condition is still stated.
//
// The retained figure is zero here. §6.3 permits collapsing the split where
// this root's reported S_X^local is empty, so the split lines asserted below
// pin this renderer's own choice never to collapse (impact.go), not the row's
// "retained split shown". The row's case, a non-empty S_X^local under
// incomplete attribution, where §6.3 forbids the collapse, is impactlocal's,
// in the test below.
func TestImpactUnderIncompleteAttributionRunsAndStatesTheCondition(t *testing.T) {
	for _, c := range []struct {
		tests    string
		boundary string // the listed boundary, empty when none is reported
	}{
		{"include", "example.com/oo/tools"},
		{"only", ""},
	} {
		t.Run(c.tests, func(t *testing.T) {
			res := collectMode(t, "onlyownerless/app", []string{"./lib2"}, c.tests)
			rep := res.Reported()
			if rep.Complete {
				t.Fatalf("fixture drifted: attribution is complete")
			}
			var im *model.ImpactResult
			for i := range rep.Impact {
				if rep.Impact[i].Root == "corp.example/e" {
					im = &rep.Impact[i]
				}
			}
			if im == nil {
				t.Fatalf("corp.example/e is not a direct root")
			}

			var b bytes.Buffer
			if err := Impact(&b, renderProducer, res, "corp.example/e"); err != nil {
				t.Fatalf("impact under incomplete attribution did not run: %v", err)
			}
			out := b.String()

			// LOST valid: the lost set is the one the cut removes, and the
			// printed figure is its size, beside a balanced partition.
			lost := make([]string, len(im.LostPackages))
			for i, p := range im.LostPackages {
				lost[i] = string(p)
			}
			if strings.Join(lost, " ") != "corp.example/e/et" {
				t.Errorf("L_e = %v, want [corp.example/e/et]", lost)
			}
			shared := len(im.RetainedByRoot) + len(im.RetainedViaLocal)
			if len(im.ReachablePackages) != len(im.LostPackages)+shared {
				t.Errorf("REACH %d != LOST %d + RETAINED %d", len(im.ReachablePackages), len(im.LostPackages), shared)
			}
			for _, f := range []struct {
				label string
				n     int
			}{
				{"Reachable packages", len(im.ReachablePackages)},
				{"Packages lost", len(im.LostPackages)},
				{"Retained", shared},
				{"through other roots", len(im.RetainedByRoot)},
				{"via unresolved local", len(im.RetainedViaLocal)},
			} {
				line := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(f.label) + `\s+(\d+)$`)
				m := line.FindStringSubmatch(out)
				if m == nil || m[1] != fmt.Sprint(f.n) {
					t.Errorf("%q is not shown as %d (got %v):\n%s", f.label, f.n, m, out)
				}
			}

			// The condition, stated.
			if got := firstLine(out, "Ownership attribution"); got != "INCOMPLETE" {
				t.Errorf("attribution reads %q, want INCOMPLETE:\n%s", got, out)
			}
			if c.boundary != "" && !strings.Contains(out, "\nUnresolved local boundaries\n  "+c.boundary+" ") {
				t.Errorf("the boundary %s is not listed:\n%s", c.boundary, out)
			}
		})
	}
}

// §11's "`impact` under incomplete attribution", on the case where §6.3
// requires the split: "It may not do so when that set is not empty"
// (owner's ruling of 2026-10-03, gap batch 6: 1). impactlocal ./cmd/app is a
// workspace whose target imports corp.example/x/xa, corp.example/y and the
// local member tools. xa imports xb and xc; y imports xc; tools imports xb
// and corp.example/o. Cutting x's one entry edge loses xa and retains xc
// through y, and xb only across tools, so S_x^local = {xb} is non-empty. o
// is reached only across tools, so it is ownerless and attribution is
// incomplete. Both conditions hold on one root at once, which no other
// committed fixture has: onlyownerless ./lib2 is incomplete with a zero
// local portion, and localboundary ./cmd/app retains via local with
// attribution complete.
func TestImpactUnderIncompleteAttributionShowsANonZeroLocalPortionSplit(t *testing.T) {
	res := collectTarget(t, "impactlocal/app", []string{"./cmd/app"})
	rep := res.Reported()
	if rep.Complete {
		t.Fatalf("fixture drifted: attribution is complete on impactlocal ./cmd/app")
	}
	if got := pkgs(rep.OwnerlessPackages); got != "corp.example/o" {
		t.Fatalf("ownerless packages = %s, want corp.example/o", got)
	}
	var im *model.ImpactResult
	for i := range rep.Impact {
		if rep.Impact[i].Root == "corp.example/x" {
			im = &rep.Impact[i]
		}
	}
	if im == nil {
		t.Fatalf("corp.example/x is not a direct root")
	}
	for _, s := range []struct {
		name string
		got  []model.PackageID
		want string
	}{
		{"R_x", im.ReachablePackages, "corp.example/x/xa corp.example/x/xb corp.example/x/xc"},
		{"L_x", im.LostPackages, "corp.example/x/xa"},
		{"S_x^root", im.RetainedByRoot, "corp.example/x/xc"},
		{"S_x^local", im.RetainedViaLocal, "corp.example/x/xb"},
	} {
		if got := pkgs(s.got); got != s.want {
			t.Errorf("%s = %s, want %s", s.name, got, s.want)
		}
	}

	var b bytes.Buffer
	if err := Impact(&b, renderProducer, res, "corp.example/x"); err != nil {
		t.Fatalf("impact under incomplete attribution did not run: %v", err)
	}
	out := b.String()
	for _, f := range []struct {
		label string
		n     int
	}{
		{"Reachable packages", 3},
		{"Packages lost", 1},
		{"Retained", 2},
		{"through another direct root", 1},
		{"via an unresolved local boundary", 1},
	} {
		line := regexp.MustCompile(`(?m)^\s+` + regexp.QuoteMeta(f.label) + `\s+(\d+)$`)
		m := line.FindStringSubmatch(out)
		if m == nil || m[1] != fmt.Sprint(f.n) {
			t.Errorf("%q is not shown as %d (got %v):\n%s", f.label, f.n, m, out)
		}
	}
	// Not collapsed, and the "through other roots" wording nowhere: §4.8
	// never uses it over the packages of a reported S_X^local.
	for _, banned := range []string{"Shared packages", "through other roots"} {
		if strings.Contains(out, banned) {
			t.Errorf("the screen shows %q over a non-zero local portion:\n%s", banned, out)
		}
	}

	if got := firstLine(out, "Ownership attribution"); got != "INCOMPLETE" {
		t.Errorf("attribution reads %q, want INCOMPLETE:\n%s", got, out)
	}
	if !strings.Contains(out, "\nUnresolved local boundaries\n  example.com/il/tools ") {
		t.Errorf("the boundary example.com/il/tools is not listed:\n%s", out)
	}
}

func pkgs(ids []model.PackageID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = string(id)
	}
	sort.Strings(s)
	return strings.Join(s, " ")
}
