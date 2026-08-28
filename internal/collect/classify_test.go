package collect

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// End to end: discovery selects the configuration, classification applies it
// against this target's graph, and the findings survive into the result.
//
// The `classified` fixture is a workspace whose app imports its sibling. The
// sibling is therefore reachable but not matched, which is what makes it a
// workspace member rather than a target-owning module - the distinction the
// contract rests on, and one no unit test can establish because it comes from
// `go list` marking the package DepOnly.
func TestClassificationAppliesTheDiscoveredConfiguration(t *testing.T) {
	res := collectFixture(t, "classified", Options{Patterns: []string{"./app/cmd/app"}})

	if res.Config == nil {
		t.Fatal("the workspace configuration was not discovered")
	}
	if res.Classification == nil {
		t.Fatal("no classification in the result")
	}

	by := map[string]model.Module{}
	for _, m := range res.Modules {
		by[m.Path] = m
	}

	app, ok := by["example.com/cl/app"]
	if !ok {
		t.Fatal("the target's own module is missing")
	}
	if app.DecidedBy != "target" || app.Ownership != model.FirstParty {
		t.Errorf("app: decided_by=%q class=%q, want target/first-party", app.DecidedBy, app.Ownership)
	}

	// The sibling owns no MATCHED package, so its default is workspace-member,
	// and the assertion then moves it. Both facts are asserted: the default
	// alone would not prove the assertion did anything, and the final class
	// alone would not prove the default was right.
	sib, ok := by["example.com/cl/sibling"]
	if !ok {
		t.Fatal("the sibling module is missing from the graph")
	}
	if sib.DecidedBy != "assertion" {
		t.Errorf("sibling: decided_by=%q, want assertion", sib.DecidedBy)
	}
	if sib.Ownership != model.FirstParty {
		t.Errorf("sibling: class=%q, want first-party", sib.Ownership)
	}
	// Both same-class rules claimed it, and both are recorded: choosing
	// between them would be the precedence the contract declines to invent.
	var claimed []string
	for _, r := range sib.Rules {
		claimed = append(claimed, r.Pattern)
	}
	want := []string{"example.com/cl/sibling/*", "example.com/cl/sibling"}
	if len(claimed) != 2 || claimed[0] != want[0] || claimed[1] != want[1] {
		t.Errorf("sibling: rules=%v, want %v in canonical order", claimed, want)
	}

	// The overlap is a finding about the module, not about either rule.
	if n := len(res.Findings.Overlapping); n != 1 {
		t.Fatalf("overlapping findings = %d, want 1", n)
	}
	o := res.Findings.Overlapping[0]
	if string(o.Module) != "example.com/cl/sibling" || len(o.Rules) != 2 {
		t.Errorf("overlap = %+v, want the sibling and both rules", o)
	}
}

// A rule matching nothing in this target is recorded, not fatal. This is the
// case the whole decision turns on: one configuration serves every target of
// its module, and a stale or inert rule must not make the analysis fail.
func TestAnUnmatchedRuleIsRecordedAndNotFatal(t *testing.T) {
	res := collectFixture(t, "classified", Options{Patterns: []string{"./app/cmd/app"}})

	want := "absent.example/*"
	var got []string
	for _, r := range res.Findings.UnmatchedRules {
		got = append(got, r.Pattern)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("unmatched rules = %v, want [%s]", got, want)
	}
	if n := len(res.Classification.AppliedRules); n != 2 {
		t.Errorf("applied rules = %d, want 2", n)
	}
}

// Promoting a module that was never in the external surface excludes nothing.
// `applied` means it decided a module, not that it made the surface smaller.
func TestPromotingALocalModuleExcludesNothing(t *testing.T) {
	res := collectFixture(t, "classified", Options{Patterns: []string{"./app/cmd/app"}})

	if got := res.Classification.ExcludedTotal.Packages; got != 0 {
		t.Errorf("excluded %d packages, want 0: the sibling was local, not external", got)
	}
	for _, e := range res.Classification.ExcludedByRule {
		if e.Packages != 0 {
			t.Errorf("%s excluded %d packages, want 0", e.Rule.Pattern, e.Packages)
		}
	}
}

// §7.7, the machine-readable half: a recorded finding survives into the
// result. The human half is asserted in internal/report, which is where the
// human format is actually produced; renderSummary here is a stand-in for the
// path-leak check and proves nothing about what a user sees.
func TestFindingsSurviveIntoTheMachineReadableResult(t *testing.T) {
	res := collectFixture(t, "classified", Options{Patterns: []string{"./app/cmd/app"}})

	blob, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(blob, []byte(`"unmatched_rules":[{"class":"external","pattern":"absent.example/*"}]`)) {
		t.Errorf("the unmatched rule is not in the machine-readable result: %s", blob)
	}
}

// Empty is stated rather than implied, on the bytes: a nil slice serialises as
// null, and an omitted field cannot be told apart from one this version does
// not produce.
func TestEmptyClassificationListsAreEmitted(t *testing.T) {
	res := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})

	blob, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"applied_rules":[]`,
		`"unmatched_rules":[]`,
		`"overlapping":[]`,
	} {
		if !bytes.Contains(blob, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	if bytes.Contains(blob, []byte(`null`)) {
		t.Errorf("a list serialised as null: %s", blob)
	}
}
