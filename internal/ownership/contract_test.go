package ownership

import (
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// Corrections that came out of review. Each one is a case where the
// implementation agreed with a weaker test than the contract deserves.

// A module replacement is not a local replacement.
//
// `replace old v1 => new v2` also resolves to a directory - the module cache
// entry - so treating "has a directory" as the discriminator classified an
// ordinary versioned dependency as replace-local and took it straight out of
// the external surface. Version is the discriminator.
func TestModuleReplacementStaysVersioned(t *testing.T) {
	cases := []struct {
		name  string
		repl  *model.Replacement
		basis model.Basis
		class model.OwnershipClass
	}{
		{
			name:  "replaced by another module at a version",
			repl:  &model.Replacement{Path: "new.example/a", Version: "v2.0.0"},
			basis: ByVersion,
			class: model.External,
		},
		{
			name: "replaced by a module whose cache directory is inside the root",
			repl: &model.Replacement{
				Path: "new.example/a", Version: "v2.0.0", RelDir: "cache/new.example/a@v2.0.0",
			},
			basis: ByVersion,
			class: model.External,
		},
		{
			name: "replaced by a module whose directory is outside the root",
			repl: &model.Replacement{
				Path: "new.example/a", Version: "v2.0.0", External: true,
			},
			basis: ByVersion,
			class: model.External,
		},
		{
			name:  "replaced by a directory, no version",
			repl:  &model.Replacement{Path: "./third_party/a", RelDir: "third_party/a"},
			basis: ByReplaceLocal,
			class: model.Local,
		},
		{
			name:  "replaced by a directory outside the root",
			repl:  &model.Replacement{Path: "../elsewhere/a", External: true},
			basis: ByReplaceLocal,
			class: model.Local,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := versioned("old.example/a", "v1.0.0")
			m.Replace = tc.repl

			c := classify(t, Input{Modules: []model.Module{m}, Matched: matched()})
			got := module(t, c, "old.example/a")
			if got.DecidedBy != tc.basis {
				t.Errorf("decided_by = %q, want %q", got.DecidedBy, tc.basis)
			}
			if got.Ownership != tc.class {
				t.Errorf("class = %q, want %q", got.Ownership, tc.class)
			}
		})
	}
}

// A module that fits no row of §4.3 is refused, not defaulted. DecidedBy is
// meant to be complete, so choosing a value here would invent a basis the
// contract does not define.
func TestAModuleWithNoBasisIsRefused(t *testing.T) {
	orphan := model.Module{ID: "orphan.example/x", Path: "orphan.example/x"}

	got, err := Classify(Input{Modules: []model.Module{orphan}, Matched: matched()})
	if !errors.Is(err, ErrNoBasis) {
		t.Fatalf("err = %v, want ErrNoBasis", err)
	}
	if got != nil {
		t.Errorf("want no result, got %+v", got)
	}
	if !strings.Contains(err.Error(), "orphan.example/x") {
		t.Errorf("the diagnostic does not name the module: %v", err)
	}
}

// excluded_by_rule is a set. Asserting its size accepts any wrong set of the
// right size, and the overlap case is exactly where a wrong set hides: two
// rules claiming the same module can produce correct counts from swapped
// members.
func TestExclusionsAreAssertedOnMembership(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{
			versioned("corp.example/auth", "v1.7.0"),
			versioned("corp.example/log", "v0.4.0"),
			versioned("k8s.example/api", "v0.29.0"),
			versioned("plain.example/z", "v1.0.0"), // no rule claims it
		},
		Packages: []model.Package{
			pkg("corp.example/auth", "corp.example/auth"),
			pkg("corp.example/auth/jwt", "corp.example/auth"),
			pkg("corp.example/log", "corp.example/log"),
			pkg("k8s.example/api/core", "k8s.example/api"),
			pkg("plain.example/z", "plain.example/z"),
		},
		Matched: matched(),
		Rules: []model.OwnershipRule{
			rule("first_party", "corp.example/*"),
			rule("first_party", "corp.example/auth"),
			rule("first_party", "k8s.example/api"),
		},
	})

	want := map[string][]string{
		"corp.example/*": {
			"corp.example/auth", "corp.example/auth/jwt", "corp.example/log",
		},
		"corp.example/auth": {
			"corp.example/auth", "corp.example/auth/jwt",
		},
		"k8s.example/api": {
			"k8s.example/api/core",
		},
	}
	for _, r := range c.AppliedRules {
		got := sortedPackages(c.sets.packages[r])
		if !equal(got, want[r.Pattern]) {
			t.Errorf("excluded_by_rule(%s) = %v, want %v", r.Pattern, got, want[r.Pattern])
		}
	}

	// The union, by membership. plain.example/z is claimed by no rule and must
	// not appear even though it is external.
	wantUnion := []string{
		"corp.example/auth", "corp.example/auth/jwt",
		"corp.example/log", "k8s.example/api/core",
	}
	if got := sortedPackages(c.sets.allPkgs); !equal(got, wantUnion) {
		t.Errorf("distinct total = %v, want %v", got, wantUnion)
	}

	// And the figures the result carries agree with the sets they came from.
	for _, e := range c.ExcludedByRule {
		if e.Packages != len(c.sets.packages[e.Rule]) {
			t.Errorf("%s: figure %d does not match its set of %d",
				e.Rule.Pattern, e.Packages, len(c.sets.packages[e.Rule]))
		}
	}
	if c.ExcludedTotal.Packages != len(c.sets.allPkgs) {
		t.Errorf("total figure %d does not match the union of %d",
			c.ExcludedTotal.Packages, len(c.sets.allPkgs))
	}
}

// A fatal diagnostic names every rule involved, in canonical order.
//
// Naming one per class would send the reader to fix a rule and rediscover the
// finding on the next run - the same waste as reporting one finding at a time.
func TestTheFatalDiagnosticNamesEveryRule(t *testing.T) {
	_, err := Classify(Input{
		Modules: []model.Module{main_("example.com/app")},
		Matched: matched("example.com/app"),
		Rules: []model.OwnershipRule{
			rule("first_party", "example.com/*"),
			rule("first_party", "example.com/app"),
			rule("external", "example.com/app"),
			rule("external", "example.com/*"),
		},
	})
	if err == nil {
		t.Fatal("want an error")
	}
	got := err.Error()

	for _, want := range []string{
		`first_party "example.com/*", first_party "example.com/app"`,
		`external "example.com/app", external "example.com/*"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the diagnostic does not name every rule in canonical order.\nwant: %s\ngot:\n%s",
				want, got)
		}
	}

	// Both findings, and the reason no result is produced.
	if !strings.Contains(got, "no precedence rule to break the tie") {
		t.Errorf("the both-classes finding is missing:\n%s", got)
	}
	if !strings.Contains(got, "no assertion makes that untrue") {
		t.Errorf("the target-owning finding is missing:\n%s", got)
	}
	if !strings.Contains(got, "no module is classified") {
		t.Errorf("the diagnostic does not say the result was withheld:\n%s", got)
	}
}

func sortedPackages(set map[model.PackageID]bool) []string {
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, string(p))
	}
	sort.Strings(out)
	return out
}
