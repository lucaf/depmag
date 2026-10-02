package collect

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
)

// A module resolved at a version, through `go list`, with no network and no
// module cache: the `versioned` fixture vendors corp.example/auth v1.0.0.
//
// This is the case unit tests cannot establish. Whether a module is
// version-resolved is something the Go command reports, and an assertion that
// moves such a module out of the external surface is the only transition that
// excludes anything at all.
func TestAVersionResolvedModuleIsExcludedByAnAssertion(t *testing.T) {
	res := collectFixture(t, "versioned", Options{Patterns: []string{"./cmd/v"}})

	if res.Context.Mode != "vendor" {
		t.Fatalf("mode = %q, want vendor: the fixture must resolve without a cache", res.Context.Mode)
	}

	var auth *model.Module
	for i := range res.Modules {
		if res.Modules[i].Path == "corp.example/auth" {
			auth = &res.Modules[i]
		}
	}
	if auth == nil {
		t.Fatal("the vendored module is not in the graph")
	}
	if auth.Version != "v1.0.0" {
		t.Fatalf("version = %q, want v1.0.0: the module must really be version-resolved", auth.Version)
	}
	if auth.DecidedBy != model.ByAssertion || auth.Ownership != model.FirstParty {
		t.Errorf("decided_by=%q class=%q, want assertion/first-party",
			auth.DecidedBy, auth.Ownership)
	}
	if len(auth.Rules) != 1 || auth.Rules[0].Pattern != "corp.example/*" {
		t.Errorf("rules = %v, want the one rule that claimed it", auth.Rules)
	}

	// Both of the module's packages are in this target's graph, and both leave
	// the external surface. Asserted as a figure and as the set behind it.
	if got := res.Classification.ExcludedTotal; got.Modules != 1 || got.Packages != 2 {
		t.Errorf("excluded total = %+v, want 1 module and 2 packages", got)
	}
	if n := len(res.Classification.ExcludedByRule); n != 1 {
		t.Fatalf("excluded_by_rule has %d rows, want 1", n)
	}
	if e := res.Classification.ExcludedByRule[0]; e.Packages != 2 {
		t.Errorf("the rule excluded %d packages, want 2", e.Packages)
	}
	assertSet(t, "excluded packages", pkgStrings(res.Classification.ExcludedPackages()),
		[]string{"corp.example/auth", "corp.example/auth/jwt"})
}

// Without the assertion the same module is external, decided by its version.
//
// Classifying the collected graph a second time with no rules is what proves
// the assertion did the work: a fixture that was first-party anyway would
// satisfy every assertion above while excluding nothing.
func TestTheSameModuleIsExternalWithoutTheAssertion(t *testing.T) {
	res := collectFixture(t, "versioned", Options{Patterns: []string{"./cmd/v"}})

	bare, err := ownership.Classify(ownership.Input{
		Modules:  res.Modules,
		Packages: res.Packages,
		Matched:  map[model.ModuleID]bool{"example.com/vend": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	var auth *model.Module
	for i := range bare.Modules {
		if bare.Modules[i].Path == "corp.example/auth" {
			auth = &bare.Modules[i]
		}
	}
	if auth == nil {
		t.Fatal("the module is absent: a loop that never runs proves nothing")
	}
	if auth.DecidedBy != model.ByVersion || auth.Ownership != model.External {
		t.Errorf("without rules: decided_by=%q class=%q, want version/external",
			auth.DecidedBy, auth.Ownership)
	}

	// Rules is non-empty exactly when DecidedBy is assertion. Reclassifying an
	// already classified module must clear the previous answer, or the record
	// claims an assertion that no longer applies.
	if auth.Rules != nil {
		t.Errorf("rules = %v, want none: this classification was not made by an assertion",
			auth.Rules)
	}
	blob, err := json.Marshal(auth)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(blob, []byte(`"rules"`)) {
		t.Errorf("the field survived into the record: %s", blob)
	}

	if got := bare.ExcludedTotal.Packages; got != 0 {
		t.Errorf("no rules can exclude nothing, got %d packages", got)
	}
}

// The figures reach both formats. A quantified assertion nobody sees is the
// same defect as a finding nobody sees (§4.6, §7.7).
func TestExclusionFiguresReachTheMachineReadableResult(t *testing.T) {
	res := collectFixture(t, "versioned", Options{Patterns: []string{"./cmd/v"}})

	blob, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"excluded_by_rule":[{"rule":{"class":"first_party","pattern":"corp.example/*"},"modules":1,"packages":2}]`,
		`"excluded_total":{"modules":1,"packages":2}`,
		`"decided_by":"assertion"`,
	} {
		if !bytes.Contains(blob, []byte(want)) {
			t.Errorf("missing %s in the result", want)
		}
	}
}

// Every value of the enum is produced by a real Go graph, and the union is
// taken over every graph needed to reach all five (§11 "real graphs together
// exercising every `DecidedBy` value").
//
// Every graph is one Collect produced from a fixture: no basis is observed by
// classifying a collected graph again over a hand-built Input, which the row
// excludes. version is the basis an applied configuration hides - versioned's
// rule moves its module to assertion - so it is taken from vendorplain, the
// same vendored module with no configuration.
func TestEveryBasisAppearsInARealGraph(t *testing.T) {
	seen := map[model.Basis]string{}
	for _, fx := range []struct{ name, target string }{
		{"versioned", "./cmd/v"},             // target, and assertion over a version
		{"vendorplain", "./..."},             // version, the same module unasserted
		{"classified", "./app/cmd/app"},      // target, assertion, workspace-member
		{"matchednotreachable", "./cmd/app"}, // replace-local, a real local replace
	} {
		res := collectFixture(t, fx.name, Options{Patterns: []string{fx.target}})
		for _, m := range res.Modules {
			if m.DecidedBy == "" {
				t.Errorf("%s: %s carries no basis", fx.name, m.Path)
				continue
			}
			if _, ok := seen[m.DecidedBy]; !ok {
				seen[m.DecidedBy] = fx.name + ":" + m.Path
			}
		}
	}

	for _, want := range []model.Basis{
		model.ByTarget, model.ByVersion, model.ByAssertion,
		model.ByWorkspaceMember, model.ByReplaceLocal,
	} {
		if _, ok := seen[want]; !ok {
			t.Errorf("basis %q never appears in a real graph; seen: %v", want, seen)
		}
	}
	if len(seen) != 5 {
		t.Errorf("the enum has five values, %d were produced: %v", len(seen), seen)
	}
}
