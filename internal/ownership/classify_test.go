package ownership

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// The fixtures of spec §11 for the classification contract (ADR-0002).
//
// They are written against sets, not counts: "which modules" and "which rules"
// is what the contract states, and a count that happens to agree proves
// nothing about membership.

// ---------------------------------------------------------------------------
// builders
// ---------------------------------------------------------------------------

func versioned(path, version string) model.Module {
	return model.Module{ID: model.ModuleID(path), Path: path, Version: version}
}

func main_(path string) model.Module {
	return model.Module{ID: model.ModuleID(path), Path: path, Main: true}
}

func replaced(path, relDir string) model.Module {
	m := model.Module{ID: model.ModuleID(path), Path: path}
	m.Replace = &model.Replacement{RelDir: relDir}
	return m
}

func rule(class, pattern string) model.OwnershipRule {
	return model.OwnershipRule{Class: class, Pattern: pattern}
}

// pkg places one package in a module, so exclusion sets have something to
// count. Exclusions are sets of packages, never of modules alone.
func pkg(id, module string) model.Package {
	return model.Package{ID: model.PackageID(id), Path: id, Module: model.ModuleID(module)}
}

func matched(paths ...string) map[model.ModuleID]bool {
	m := map[model.ModuleID]bool{}
	for _, p := range paths {
		m[model.ModuleID(p)] = true
	}
	return m
}

func classify(t *testing.T, in Input) *Classification {
	t.Helper()
	got, err := Classify(in)
	if err != nil {
		t.Fatalf("classification failed: %v", err)
	}
	return got
}

func module(t *testing.T, c *Classification, path string) model.Module {
	t.Helper()
	for _, m := range c.Modules {
		if m.Path == path {
			return m
		}
	}
	t.Fatalf("module %s not classified; got %v", path, c.Modules)
	return model.Module{}
}

func patterns(rules []model.OwnershipRule) []string {
	out := make([]string, 0, len(rules))
	for _, r := range rules {
		out = append(out, r.Class+":"+r.Pattern)
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// defaults and the DecidedBy enum
// ---------------------------------------------------------------------------

// §11: a graph exercising every DecidedBy value - all five appear, none empty.
func TestEveryDecidedByValueIsReachable(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{
			main_("example.com/app"),     // owns a matched package -> target
			main_("example.com/sibling"), // workspace member, owns none
			versioned("ext.example/a", "v1.0.0"),
			replaced("local.example/b", "third_party/b"),
			versioned("corp.example/auth", "v1.7.0"), // moved by an assertion
		},
		Matched:   matched("example.com/app"),
		Workspace: true,
		Rules:     []model.OwnershipRule{rule("first_party", "corp.example/auth")},
	})

	want := map[string]struct {
		by    model.Basis
		class model.OwnershipClass
	}{
		"example.com/app":     {ByTarget, model.FirstParty},
		"example.com/sibling": {ByWorkspaceMember, model.Local},
		"ext.example/a":       {ByVersion, model.External},
		"local.example/b":     {ByReplaceLocal, model.Local},
		"corp.example/auth":   {ByAssertion, model.FirstParty},
	}
	seen := map[model.Basis]bool{}
	for path, w := range want {
		m := module(t, c, path)
		if m.DecidedBy != w.by {
			t.Errorf("%s decided_by = %q, want %q", path, m.DecidedBy, w.by)
		}
		if m.Ownership != w.class {
			t.Errorf("%s class = %q, want %q", path, m.Ownership, w.class)
		}
		seen[m.DecidedBy] = true
	}
	for _, by := range []model.Basis{ByTarget, ByVersion, ByAssertion, ByWorkspaceMember, ByReplaceLocal} {
		if !seen[by] {
			t.Errorf("decided_by %q never appears; the enum is not exercised", by)
		}
	}
	for _, m := range c.Modules {
		if m.DecidedBy == "" {
			t.Errorf("%s carries no decided_by; the enum is meant to be complete", m.Path)
		}
	}
}

// §11: a module both version-resolved and locally replaced -> replace-local.
//
// The ordering matters because the replacement is what supplies the code:
// classifying by the version would describe a module the build does not use.
func TestDefaultsAreOrdered(t *testing.T) {
	m := versioned("ext.example/a", "v1.0.0")
	m.Replace = &model.Replacement{RelDir: "third_party/a"}

	c := classify(t, Input{Modules: []model.Module{m}, Matched: matched()})
	got := module(t, c, "ext.example/a")
	if got.DecidedBy != ByReplaceLocal {
		t.Errorf("decided_by = %q, want %q", got.DecidedBy, ByReplaceLocal)
	}
	if got.Ownership != model.Local {
		t.Errorf("class = %q, want local", got.Ownership)
	}
}

// A target-owning module stays first-party even when it also carries a
// version: owning a matched package is a fact about this analysis.
func TestTargetOwningWinsOverVersion(t *testing.T) {
	m := versioned("example.com/app", "v1.0.0")
	c := classify(t, Input{Modules: []model.Module{m}, Matched: matched("example.com/app")})
	if got := module(t, c, "example.com/app"); got.DecidedBy != ByTarget {
		t.Errorf("decided_by = %q, want %q", got.DecidedBy, ByTarget)
	}
}

// §11: a module classified by default -> rules omitted entirely.
func TestDefaultCarriesNoRules(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{versioned("ext.example/a", "v1.0.0")},
		Matched: matched(),
	})
	m := module(t, c, "ext.example/a")
	if m.Rules != nil {
		t.Errorf("rules = %v, want nil for a default classification", m.Rules)
	}
	blob, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(blob), "\"rules\"") {
		t.Errorf("a default classification must omit rules entirely: %s", blob)
	}
}

// ---------------------------------------------------------------------------
// transitions
// ---------------------------------------------------------------------------

// §11: a version-resolved module asserted first-party -> applied.
func TestVersionedAssertedFirstParty(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{versioned("corp.example/auth", "v1.7.0")},
		Matched: matched(),
		Rules:   []model.OwnershipRule{rule("first_party", "corp.example/*")},
	})
	m := module(t, c, "corp.example/auth")
	if m.Ownership != model.FirstParty {
		t.Errorf("class = %q, want first-party", m.Ownership)
	}
	if m.DecidedBy != ByAssertion {
		t.Errorf("decided_by = %q, want assertion", m.DecidedBy)
	}
	if want := []string{"first_party:corp.example/*"}; !equal(patterns(m.Rules), want) {
		t.Errorf("rules = %v, want %v", patterns(m.Rules), want)
	}
}

// §11: a version-resolved module asserted external -> applied, class
// unchanged, decided_by becomes assertion.
//
// The assertion changes nothing and is still recorded: a rule inert here may
// decide in another target of the same module.
func TestVersionedAssertedExternalStillSetsProvenance(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{versioned("ext.example/a", "v1.0.0")},
		Matched: matched(),
		Rules:   []model.OwnershipRule{rule("external", "ext.example/a")},
	})
	m := module(t, c, "ext.example/a")
	if m.Ownership != model.External {
		t.Errorf("class = %q, want external", m.Ownership)
	}
	if m.DecidedBy != ByAssertion {
		t.Errorf("decided_by = %q, want assertion even though nothing changed", m.DecidedBy)
	}
}

func TestLocalMayBeAssertedEitherWay(t *testing.T) {
	for _, tc := range []struct {
		class string
		want  model.OwnershipClass
	}{
		{"first_party", model.FirstParty},
		{"external", model.External},
	} {
		t.Run(tc.class, func(t *testing.T) {
			c := classify(t, Input{
				Modules: []model.Module{replaced("local.example/b", "third_party/b")},
				Matched: matched(),
				Rules:   []model.OwnershipRule{rule(tc.class, "local.example/b")},
			})
			m := module(t, c, "local.example/b")
			if m.Ownership != tc.want {
				t.Errorf("class = %q, want %q", m.Ownership, tc.want)
			}
			if m.DecidedBy != ByAssertion {
				t.Errorf("decided_by = %q, want assertion", m.DecidedBy)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// fatal findings
// ---------------------------------------------------------------------------

// §11: a module matched by patterns of both classes -> exit 2.
func TestBothClassesIsFatal(t *testing.T) {
	_, err := Classify(Input{
		Modules: []model.Module{versioned("corp.example/auth", "v1.7.0")},
		Matched: matched(),
		Rules: []model.OwnershipRule{
			rule("first_party", "corp.example/*"),
			rule("external", "corp.example/auth"),
		},
	})
	var f *FatalFindings
	if !asFatal(err, &f) {
		t.Fatalf("err = %v, want fatal findings", err)
	}
	if len(f.Findings) != 1 || f.Findings[0].Kind != FindingBothClasses {
		t.Fatalf("findings = %v, want one both-classes finding", f.Findings)
	}
	if f.Findings[0].Module != "corp.example/auth" {
		t.Errorf("module = %q", f.Findings[0].Module)
	}
}

// §11: a target-owning module asserted external -> exit 2.
func TestTargetOwningAssertedExternalIsFatal(t *testing.T) {
	_, err := Classify(Input{
		Modules: []model.Module{main_("example.com/app")},
		Matched: matched("example.com/app"),
		Rules:   []model.OwnershipRule{rule("external", "example.com/app")},
	})
	var f *FatalFindings
	if !asFatal(err, &f) {
		t.Fatalf("err = %v, want fatal findings", err)
	}
	if len(f.Findings) != 1 || f.Findings[0].Kind != FindingTargetOwningExternal {
		t.Fatalf("findings = %v, want one target-owning finding", f.Findings)
	}
}

// §11: several fatal findings at once -> all reported in the §9.1.1 order, one
// exit, no result.
//
// One module can produce both kinds. Suppressing the second would mean fixing
// one to discover the other.
func TestEveryFatalFindingIsReportedInOrder(t *testing.T) {
	_, err := Classify(Input{
		Modules: []model.Module{
			main_("example.com/app"),
			versioned("zz.example/last", "v1.0.0"),
		},
		Matched: matched("example.com/app"),
		Rules: []model.OwnershipRule{
			rule("first_party", "example.com/app"),
			rule("first_party", "zz.example/last"),
			rule("external", "example.com/app"),
			rule("external", "zz.example/last"),
		},
	})
	var f *FatalFindings
	if !asFatal(err, &f) {
		t.Fatalf("err = %v, want fatal findings", err)
	}

	// by module path ascending, then both-classes before target-owning.
	want := []string{
		"example.com/app:" + FindingBothClasses,
		"example.com/app:" + FindingTargetOwningExternal,
		"zz.example/last:" + FindingBothClasses,
	}
	var got []string
	for _, x := range f.Findings {
		got = append(got, string(x.Module)+":"+x.Kind)
	}
	if !equal(got, want) {
		t.Errorf("findings order = %v, want %v", got, want)
	}
}

// §11: an invalid configuration -> no module classified in the result at all.
func TestFatalProducesNoResult(t *testing.T) {
	got, err := Classify(Input{
		Modules: []model.Module{
			main_("example.com/app"),
			versioned("ext.example/a", "v1.0.0"),
		},
		Matched: matched("example.com/app"),
		Rules:   []model.OwnershipRule{rule("external", "example.com/app")},
	})
	if err == nil {
		t.Fatal("want an error")
	}
	if got != nil {
		t.Errorf("a fatal finding must produce no classification, got %+v", got)
	}
}

// ---------------------------------------------------------------------------
// recorded findings
// ---------------------------------------------------------------------------

// §11: one configuration, a pattern matching in one target and not another -
// both analyses succeed; the second records it unmatched.
//
// This is the case the whole decision turns on: one configuration serves every
// target of its module.
func TestTheSameConfigurationServesEveryTarget(t *testing.T) {
	rules := []model.OwnershipRule{rule("first_party", "corp.example/tools/*")}

	reaching := classify(t, Input{
		Modules: []model.Module{
			main_("example.com/app"),
			versioned("corp.example/tools/gen", "v1.0.0"),
		},
		Matched: matched("example.com/app"),
		Rules:   rules,
	})
	if m := module(t, reaching, "corp.example/tools/gen"); m.Ownership != model.FirstParty {
		t.Errorf("class = %q, want first-party where the rule matches", m.Ownership)
	}
	if n := len(reaching.Findings.UnmatchedRules); n != 0 {
		t.Errorf("unmatched = %v, want none", reaching.Findings.UnmatchedRules)
	}

	notReaching := classify(t, Input{
		Modules: []model.Module{
			main_("example.com/app"),
			versioned("grpc.example/core", "v1.0.0"),
		},
		Matched: matched("example.com/app"),
		Rules:   rules,
	})
	if want := []string{"first_party:corp.example/tools/*"}; !equal(patterns(notReaching.Findings.UnmatchedRules), want) {
		t.Errorf("unmatched = %v, want %v", patterns(notReaching.Findings.UnmatchedRules), want)
	}
}

// §11: two distinct same-class rules matching one module -> both applied and
// both in the module's rules; one overlapping finding naming the module and
// both rules.
func TestOverlappingSameClassRulesAreRecordedNotRejected(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{versioned("corp.example/auth", "v1.7.0")},
		Matched: matched(),
		Rules: []model.OwnershipRule{
			rule("first_party", "corp.example/*"),
			rule("first_party", "corp.example/auth"),
		},
	})

	m := module(t, c, "corp.example/auth")
	want := []string{"first_party:corp.example/*", "first_party:corp.example/auth"}
	if !equal(patterns(m.Rules), want) {
		t.Errorf("module rules = %v, want both, in canonical order", patterns(m.Rules))
	}
	if len(c.Findings.Overlapping) != 1 {
		t.Fatalf("overlapping = %v, want exactly one", c.Findings.Overlapping)
	}
	o := c.Findings.Overlapping[0]
	if o.Module != "corp.example/auth" || !equal(patterns(o.Rules), want) {
		t.Errorf("overlapping = %+v, want the module and both rules", o)
	}
	if !equal(patterns(c.AppliedRules), want) {
		t.Errorf("applied = %v, want both", patterns(c.AppliedRules))
	}
}

// ---------------------------------------------------------------------------
// derived views
// ---------------------------------------------------------------------------

// §11: applied_rules against per-module provenance -> equal to the declared
// rules present in provenance, in canonical rule order.
func TestAppliedRulesIsDerivedFromProvenance(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{
			versioned("corp.example/auth", "v1.7.0"),
			versioned("ext.example/a", "v1.0.0"),
		},
		Matched: matched(),
		Rules: []model.OwnershipRule{
			rule("first_party", "corp.example/*"),
			rule("first_party", "absent.example/*"),
			rule("external", "ext.example/a"),
		},
	})

	inProvenance := map[string]bool{}
	for _, m := range c.Modules {
		for _, r := range m.Rules {
			inProvenance[r.Class+":"+r.Pattern] = true
		}
	}
	for _, p := range patterns(c.AppliedRules) {
		if !inProvenance[p] {
			t.Errorf("applied rule %s decided no module", p)
		}
	}
	for p := range inProvenance {
		if !contains(patterns(c.AppliedRules), p) {
			t.Errorf("rule %s decided a module but is not applied", p)
		}
	}
	if want := []string{"first_party:corp.example/*", "external:ext.example/a"}; !equal(patterns(c.AppliedRules), want) {
		t.Errorf("applied = %v, want %v in canonical order", patterns(c.AppliedRules), want)
	}
	if want := []string{"first_party:absent.example/*"}; !equal(patterns(c.Findings.UnmatchedRules), want) {
		t.Errorf("unmatched = %v, want %v", patterns(c.Findings.UnmatchedRules), want)
	}
}

// applied and unmatched partition the declared rules: two states, not three.
func TestAppliedAndUnmatchedPartitionTheDeclaredRules(t *testing.T) {
	declared := []model.OwnershipRule{
		rule("first_party", "corp.example/*"),
		rule("first_party", "corp.example/auth"),
		rule("first_party", "absent.example/*"),
	}
	c := classify(t, Input{
		Modules: []model.Module{versioned("corp.example/auth", "v1.7.0")},
		Matched: matched(),
		Rules:   declared,
	})
	union := append(patterns(c.AppliedRules), patterns(c.Findings.UnmatchedRules)...)
	if len(union) != len(declared) {
		t.Errorf("applied+unmatched = %v, want a partition of %v", union, patterns(declared))
	}
	for _, p := range patterns(declared) {
		if !contains(union, p) {
			t.Errorf("%s is in neither state", p)
		}
	}
}

// ---------------------------------------------------------------------------
// quantification
// ---------------------------------------------------------------------------

// §11: two overlapping first_party rules on one versioned module -> both
// per-rule counts include it; the distinct total counts it once and is below
// their sum.
func TestExclusionsOverlapAndDoNotSum(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{
			versioned("corp.example/auth", "v1.7.0"),
			versioned("k8s.example/api", "v0.29.0"),
		},
		Packages: []model.Package{
			pkg("corp.example/auth", "corp.example/auth"),
			pkg("corp.example/auth/jwt", "corp.example/auth"),
			pkg("k8s.example/api/core", "k8s.example/api"),
		},
		Matched: matched(),
		Rules: []model.OwnershipRule{
			rule("first_party", "corp.example/*"),
			rule("first_party", "corp.example/auth"),
			rule("first_party", "k8s.example/api"),
		},
	})

	by := map[string]Exclusion{}
	for _, e := range c.ExcludedByRule {
		by[e.Rule.Class+":"+e.Rule.Pattern] = e.Exclusion
	}
	broad := by["first_party:corp.example/*"]
	narrow := by["first_party:corp.example/auth"]
	other := by["first_party:k8s.example/api"]

	if broad.Packages != 2 || narrow.Packages != 2 {
		t.Errorf("overlapping rules must both claim the module: broad=%d narrow=%d",
			broad.Packages, narrow.Packages)
	}
	if other.Packages != 1 {
		t.Errorf("k8s.example/api excluded %d packages, want 1", other.Packages)
	}

	sum := broad.Packages + narrow.Packages + other.Packages
	if c.ExcludedTotal.Packages != 3 {
		t.Errorf("distinct total = %d packages, want 3", c.ExcludedTotal.Packages)
	}
	if c.ExcludedTotal.Modules != 2 {
		t.Errorf("distinct total = %d modules, want 2", c.ExcludedTotal.Modules)
	}
	if c.ExcludedTotal.Packages >= sum {
		t.Errorf("distinct total %d is not below the row sum %d; the rows do not overlap",
			c.ExcludedTotal.Packages, sum)
	}
}

// §11: an assertion on an already-first-party module -> applied, zero
// exclusions. And one promoting a local module -> applied, zero exclusions,
// the external surface unchanged.
//
// `applied` means it decided a module, not that it made the surface smaller.
func TestAppliedRulesMayExcludeNothing(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{
			main_("example.com/app"),
			replaced("local.example/b", "third_party/b"),
		},
		Packages: []model.Package{
			pkg("example.com/app/cmd", "example.com/app"),
			pkg("local.example/b/x", "local.example/b"),
		},
		Matched: matched("example.com/app"),
		Rules: []model.OwnershipRule{
			rule("first_party", "example.com/app"),
			rule("first_party", "local.example/b"),
		},
	})

	if len(c.AppliedRules) != 2 {
		t.Fatalf("applied = %v, want both rules", patterns(c.AppliedRules))
	}
	for _, e := range c.ExcludedByRule {
		if e.Packages != 0 {
			t.Errorf("%s excluded %d packages; neither module was in the external surface",
				e.Rule.Pattern, e.Packages)
		}
	}
	if c.ExcludedTotal.Packages != 0 {
		t.Errorf("distinct total = %d, want 0", c.ExcludedTotal.Packages)
	}
}

// Only packages in this target's graph count. A module's other packages exist,
// but this analysis never reached them and never counted them in a surface.
func TestExclusionsAreTargetScoped(t *testing.T) {
	c := classify(t, Input{
		Modules:  []model.Module{versioned("corp.example/auth", "v1.7.0")},
		Packages: []model.Package{pkg("corp.example/auth/jwt", "corp.example/auth")},
		Matched:  matched(),
		Rules:    []model.OwnershipRule{rule("first_party", "corp.example/*")},
	})
	if c.ExcludedTotal.Packages != 1 {
		t.Errorf("excluded %d packages, want only the one in this graph",
			c.ExcludedTotal.Packages)
	}
}

// ---------------------------------------------------------------------------
// emission
// ---------------------------------------------------------------------------

// §11: an analysis with no findings and no applied rule -> applied_rules,
// unmatched_rules and overlapping all present as [].
//
// An absent field is indistinguishable from a field this version does not
// produce, which is why emptiness is stated rather than implied.
func TestEmptyListsAreEmittedNotOmitted(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{main_("example.com/app")},
		Matched: matched("example.com/app"),
	})
	// The shape the result emits: classification and findings are siblings,
	// not one nested in the other (§8).
	blob, err := json.Marshal(struct {
		Classification *Classification              `json:"classification"`
		Findings       model.ClassificationFindings `json:"findings"`
	}{c, c.Findings})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"applied_rules":[]`,
		`"unmatched_rules":[]`,
		`"overlapping":[]`,
		`"excluded_by_rule":[]`,
		// An object, not a list, and always present: an applied rule that
		// excluded nothing is the ordinary case for a promotion out of local,
		// and a missing total would read as an analysis that computed none.
		`"excluded_total":{"modules":0,"packages":0}`,
	} {
		if !strings.Contains(string(blob), want) {
			t.Errorf("missing %s in %s", want, blob)
		}
	}
	if strings.Contains(string(blob), "null") {
		t.Errorf("no list may serialise as null: %s", blob)
	}
}

// ---------------------------------------------------------------------------
// pattern language (§4.6), as classification applies it
// ---------------------------------------------------------------------------

func TestTerminalPrefixNeverMatchesMidElement(t *testing.T) {
	c := classify(t, Input{
		Modules: []model.Module{
			versioned("example.com/company", "v1.0.0"),
			versioned("example.com/company/auth", "v1.0.0"),
			versioned("example.com/company-internal/auth", "v1.0.0"),
		},
		Matched: matched(),
		Rules:   []model.OwnershipRule{rule("first_party", "example.com/company/*")},
	})
	for _, tc := range []struct {
		path string
		want model.OwnershipClass
	}{
		{"example.com/company", model.FirstParty},
		{"example.com/company/auth", model.FirstParty},
		{"example.com/company-internal/auth", model.External},
	} {
		if got := module(t, c, tc.path); got.Ownership != tc.want {
			t.Errorf("%s = %q, want %q", tc.path, got.Ownership, tc.want)
		}
	}
}

func contains(hay []string, needle string) bool {
	for _, h := range hay {
		if h == needle {
			return true
		}
	}
	return false
}
