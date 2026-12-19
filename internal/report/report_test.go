package report

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
)

// classified is the collector's workspace fixture: an app importing a sibling,
// with a configuration that promotes the sibling and declares one rule that
// matches nothing here. Reporting is asserted against a real collection rather
// than a hand-built result, so what is checked is the thing a user sees.
func classified(t *testing.T) *collect.Result {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "collect", "testdata", "classified"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: dir, Patterns: []string{"./app/cmd/app"}})
	if err != nil {
		t.Fatalf("collecting the fixture: %v", err)
	}
	return res
}

func summary(t *testing.T, r *collect.Result) string {
	t.Helper()
	var b bytes.Buffer
	Summary(&b, r)
	return b.String()
}

// §7.7: a recorded finding appears in the human summary too.
//
// The findings stopped being errors on the argument that a recorded finding is
// also a signal. A finding nobody sees would be the silence rejection was
// meant to prevent, with the rejection removed as well.
func TestFindingsAppearInTheHumanSummary(t *testing.T) {
	out := summary(t, classified(t))

	if !strings.Contains(out, "Findings") {
		t.Fatalf("no findings section:\n%s", out)
	}
	if !strings.Contains(out, "absent.example/*") {
		t.Errorf("the unmatched rule is not named:\n%s", out)
	}
	if !strings.Contains(out, "matched no module in this target") {
		t.Errorf("the summary does not say what is wrong with it:\n%s", out)
	}
	// The reason it is not an error belongs on the same screen: without it the
	// reader has no way to tell a stale rule from a rule meant for another
	// target of the same module.
	if !strings.Contains(out, "another target") {
		t.Errorf("the summary does not explain why an inert rule is not fatal:\n%s", out)
	}

	// The overlap is reported on the module and names every rule that claimed
	// it. Naming one would require calling the other redundant, which is the
	// precedence the contract declines to invent.
	if !strings.Contains(out, "claimed by example.com/cl/sibling/*, example.com/cl/sibling") {
		t.Errorf("the overlap does not name both rules:\n%s", out)
	}
}

// An applied assertion is quantified where it is shown, and the classes are
// spelled one way. A screen showing both first_party and first-party would
// make the configuration's spelling look like a third class.
func TestAppliedAssertionsAreQuantified(t *testing.T) {
	out := summary(t, classified(t))

	if !strings.Contains(out, "Ownership assertions") {
		t.Fatalf("no assertions section:\n%s", out)
	}
	if !strings.Contains(out, "example.com/cl/sibling") {
		t.Errorf("the applied rule is not named:\n%s", out)
	}
	if !strings.Contains(out, "packages excluded") {
		t.Errorf("the assertion is shown without saying how much it removed:\n%s", out)
	}
	if !strings.Contains(out, "rows may overlap; use the distinct total, never their sum") {
		t.Errorf("per-rule figures are shown without saying they do not sum:\n%s", out)
	}
	if strings.Contains(out, "first_party") {
		t.Errorf("the configuration spelling leaked into a class column:\n%s", out)
	}
}

// The counts by class are the first thing a reader needs, and they must add up
// to the modules actually classified.
func TestOwnershipCountsCoverEveryModule(t *testing.T) {
	res := classified(t)
	out := summary(t, res)

	if !strings.Contains(out, "ownership:") {
		t.Fatalf("no ownership line:\n%s", out)
	}
	// Three modules: the target's own, the sibling the assertion promotes, and
	// a workspace member no rule claims. The last is what keeps the local
	// bucket visible on the same screen as the counts it is excluded from.
	if !strings.Contains(out, "2 first-party, 0 external, 1 local") {
		t.Errorf("want 2 first-party and 1 local on the ownership line:\n%s", out)
	}
	if n := len(res.Modules); n != 3 {
		t.Errorf("fixture drifted: %d modules, want 3", n)
	}
}

// A collection with no configuration says nothing about assertions or
// findings: there is nothing to reassure about, and an empty section would
// suggest a configuration was consulted.
func TestNoConfigurationPrintsNoAssertionSections(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join("..", "collect", "testdata", "twotargets"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: dir, Patterns: []string{"./cmd/alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	out := summary(t, res)

	if strings.Contains(out, "Ownership assertions") {
		t.Errorf("assertions section shown without a configuration:\n%s", out)
	}
	if strings.Contains(out, "Findings") {
		t.Errorf("findings section shown with nothing to report:\n%s", out)
	}
	if !strings.Contains(out, "ownership:") {
		t.Errorf("every module is still classified, so the counts belong here:\n%s", out)
	}
}

// The overlap caveat is printed when two or more per-rule rows are shown, a
// rule that excluded nothing counted, and the distinct total always is (§4.6
// as the owner's decision of 2026-12-19 on DEFECTS.md D14 amends it). Here
// both rules are applied and neither excludes anything: one names the
// target's own module, first-party already, and the other promotes the
// sibling, a local workspace member, which removes nothing from the external
// surface. Nothing overlaps, and the caveat is printed all the same: whether
// rows overlap is not something the reader can tell from the figures.
func TestTheCaveatCountsARowThatExcludedNothing(t *testing.T) {
	root, _ := copyFixture(t, "classified")
	cfg := `{"ownership":{"first_party":["example.com/cl/app","example.com/cl/sibling"]}}`
	if err := os.WriteFile(filepath.Join(root, ".depmag.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: root, Patterns: []string{"./app/cmd/app"}})
	if err != nil {
		t.Fatalf("collecting the fixture: %v", err)
	}
	rows := res.Classification.ExcludedByRule
	if len(rows) != 2 || rows[0].Rule.Pattern != "example.com/cl/app" ||
		rows[1].Rule.Pattern != "example.com/cl/sibling" ||
		rows[0].Modules+rows[0].Packages+rows[1].Modules+rows[1].Packages != 0 {
		t.Fatalf("fixture broken: want two applied rules, each excluding nothing, got %+v", rows)
	}
	out := summary(t, res)
	for _, want := range []string{
		"(0 modules, 0 packages excluded)",
		"excluded in total",
		"rows may overlap; use the distinct total, never their sum",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("summary lacks %q:\n%s", want, out)
		}
	}
}
