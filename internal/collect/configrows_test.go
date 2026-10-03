package collect

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
)

// The configuration and classification rows of §11 that were asserted only on
// constructed ownership.Input or discovery Options, each driven here from a
// real fixture through Collect.
//
// Where a row needs a configuration no fixture carries, it is written to a
// temporary file and passed as --config, as internal/report's documents() does:
// the repository, `go list` and every stage of Collect are real, and no
// fixture is changed. The temporary file lies outside the analysis root, so
// it is selected as an explicit candidate with no path. vendorplain is the
// repository for those rows: it has no configuration of its own, which an
// explicit one would conflict with (§4.6), and it vendors a version-resolved
// module, corp.example/auth v1.0.0, whose two packages ./... reaches.

// explicitConfig writes body to a file outside every fixture and returns its
// path, for Options.Config.
func explicitConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// collectVendorplain collects vendorplain ./... under an explicit
// configuration, returning what Collect returned.
func collectVendorplain(t *testing.T, body string) (*Result, error) {
	t.Helper()
	return Collect(Options{
		Dir: fixture(t, "vendorplain"), Patterns: []string{"./..."},
		Config: explicitConfig(t, body),
	})
}

func moduleNamed(t *testing.T, res *Result, path string) model.Module {
	t.Helper()
	for _, m := range res.Modules {
		if m.Path == path {
			return m
		}
	}
	t.Fatalf("fixture broken: %s is not a module of this graph", path)
	return model.Module{}
}

func rule(class, pattern string) model.OwnershipRule {
	return model.OwnershipRule{Class: class, Pattern: pattern}
}

// wantNoResult asserts §9.1.1's "no result": Collect returns nil beside its
// error. Asserting that no module in the result is classified would not do:
// a result returned beside the error carries the modules build left
// unclassified, so it would pass (the registry's reading for "an invalid
// configuration" records this; it was the row's gap reason when this was
// written).
func wantNoResult(t *testing.T, res *Result, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("collection succeeded; want it refused")
	}
	if res != nil {
		t.Errorf("a result with %d modules was returned beside the error %q; want none",
			len(res.Modules), err)
	}
}

// fatalOf returns the fatal findings err carries, failing if it carries none.
func fatalOf(t *testing.T, err error) []ownership.Finding {
	t.Helper()
	var fatal *ownership.FatalFindings
	if !errors.As(err, &fatal) {
		t.Fatalf("error = %v, want a *ownership.FatalFindings", err)
	}
	return fatal.Findings
}

// §11 "a module matched by patterns of both classes": exit 2. The rules are
// two distinct texts, so discovery admits the file and classification is what
// refuses it; corp.example/auth is not target-owning under ./..., so the
// both-classes finding is the only one.
func TestAModuleMatchedByBothClassesIsFatalThroughCollect(t *testing.T) {
	res, err := collectVendorplain(t,
		`{"ownership":{"first_party":["corp.example/*"],"external":["corp.example/auth"]}}`)
	wantNoResult(t, res, err)
	got := fatalOf(t, err)
	want := []ownership.Finding{{
		Module: "corp.example/auth", Kind: ownership.FindingBothClasses,
		Rules: []model.OwnershipRule{rule("first_party", "corp.example/*"), rule("external", "corp.example/auth")},
	}}
	if !findingsEqual(got, want) {
		t.Errorf("findings = %+v, want %+v", got, want)
	}
}

// §11 "several fatal findings at once": all reported in the §9.1.1 order, one
// exit, no result. Three findings over two modules: corp.example/auth matched
// by both classes, and the target-owning example.com/vend matched by both
// classes and, by the same external rule, asserted external. §9.1.1 orders
// them by module path, then both-classes before target-owning, then rules in
// canonical order.
func TestSeveralFatalFindingsAreAllReportedInOrderWithNoResult(t *testing.T) {
	res, err := collectVendorplain(t, `{"ownership":{`+
		`"first_party":["corp.example/*","example.com/vend"],`+
		`"external":["corp.example/auth","example.com/*"]}}`)
	wantNoResult(t, res, err)
	vend := []model.OwnershipRule{rule("first_party", "example.com/vend"), rule("external", "example.com/*")}
	want := []ownership.Finding{
		{Module: "corp.example/auth", Kind: ownership.FindingBothClasses,
			Rules: []model.OwnershipRule{rule("first_party", "corp.example/*"), rule("external", "corp.example/auth")}},
		{Module: "example.com/vend", Kind: ownership.FindingBothClasses, Rules: vend},
		{Module: "example.com/vend", Kind: ownership.FindingTargetOwningExternal, Rules: vend},
	}
	if got := fatalOf(t, err); !findingsEqual(got, want) {
		t.Errorf("findings = %+v\nwant %+v", got, want)
	}

	// One error carries all three, and its text - what the CLI prints before
	// exiting 2 - names them in the same order.
	msg := err.Error()
	at := func(s string) int {
		i := strings.Index(msg, s)
		if i < 0 {
			t.Fatalf("the diagnostic does not contain %q:\n%s", s, msg)
		}
		return i
	}
	auth := at("corp.example/auth: matched by")
	both := at("example.com/vend: matched by")
	owning := at("example.com/vend: owns packages this target matched")
	if auth >= both || both >= owning {
		t.Errorf("the diagnostic does not name the findings in §9.1.1 order:\n%s", msg)
	}
}

func findingsEqual(a, b []ownership.Finding) bool {
	return slices.EqualFunc(a, b, func(x, y ownership.Finding) bool {
		return x.Module == y.Module && x.Kind == y.Kind && slices.Equal(x.Rules, y.Rules)
	})
}

// §11 "an invalid configuration": no module classified in the result at all.
// "The result" is Collect's return value (owner's ruling of 2026-09-26, second
// set, Q2), so it is asserted there, on the real fatal case: assertedexternal
// analysed from its tools member, which the workspace configuration asserts
// external while the target owns it.
func TestAnInvalidConfigurationReturnsNoResult(t *testing.T) {
	res, err := Collect(Options{Patterns: []string{"./..."}, Dir: fixture(t, "assertedexternal/tools")})
	wantNoResult(t, res, err)
	if f := fatalOf(t, err); len(f) != 1 || f[0].Kind != ownership.FindingTargetOwningExternal {
		t.Errorf("findings = %+v, want the one target-owning finding", f)
	}
}

// §11 "the same pattern text twice within a class": rejected at discovery,
// not a classification finding. Driven through Collect, where a refusal
// swallowed would continue with no configuration and exit 0.
func TestTheSamePatternTwiceWithinAClassIsRejectedAtDiscovery(t *testing.T) {
	res, err := collectVendorplain(t, `{"ownership":{"first_party":["corp.example/*","corp.example/*"]}}`)
	wantNoResult(t, res, err)
	var fatal *ownership.FatalFindings
	if errors.As(err, &fatal) {
		t.Errorf("refused as a classification finding %+v; want a discovery refusal", fatal.Findings)
	}
	if !strings.Contains(err.Error(), `"corp.example/*" is declared twice under first_party`) {
		t.Errorf("error = %q, want the duplicate named with its class", err)
	}
}

// §11 "config pattern not aligned to a path boundary": rejected. The pattern
// is a trailing partial element, example.com/company*: its one `*` is the
// pattern's last character but not a path element of its own. §4.6 permits
// `*` only as the final path element, and a `/*` pattern "never matches
// mid-element", so this is a malformed pattern, fatal at discovery as a
// property of the file alone. exa*mple.com/x and example.com/*/x, asserted on
// constructed discovery input in internal/ownership, do not end in `*`, so a
// rule that wrongly accepted any trailing `*` would still refuse them and
// their tests would still pass; this pattern is the one that tells it apart.
//
// The refusal's class is asserted, not merely an error: a discovery refusal
// naming the pattern as malformed, with no result, and neither a
// classification finding nor a refusal of the target or of the candidate set.
func TestAPatternNotAlignedToAPathBoundaryIsRejectedAtDiscovery(t *testing.T) {
	res, err := collectVendorplain(t, `{"ownership":{"first_party":["example.com/company*"]}}`)
	wantNoResult(t, res, err)
	var fatal *ownership.FatalFindings
	if errors.As(err, &fatal) {
		t.Errorf("refused as a classification finding %+v; want a discovery refusal", fatal.Findings)
	}
	var conflict *ownership.ConflictError
	var containment *ownership.ContainmentError
	if errors.As(err, &conflict) || errors.As(err, &containment) || errors.Is(err, ErrNoModule) {
		t.Errorf("error = %q, want the malformed pattern refused, not the candidates or the target", err)
	}
	if !strings.Contains(err.Error(), `malformed ownership pattern "example.com/company*"`) {
		t.Errorf("error = %q, want the pattern named as malformed", err)
	}
}

// §11 "a version-resolved module asserted external": applied, class
// unchanged, decided_by becomes assertion. Both halves of "unchanged" are
// asserted on the same fixture: corp.example/auth is external, decided by its
// version, with no configuration, and external, decided by the assertion,
// with the rule.
func TestAVersionResolvedModuleAssertedExternalIsDecidedByTheAssertion(t *testing.T) {
	plain := collectFixture(t, "vendorplain", Options{Patterns: []string{"./..."}})
	if plain.Config != nil {
		t.Fatalf("vendorplain selected a configuration %+v; the no-configuration half needs none", plain.Config)
	}
	bare := moduleNamed(t, plain, "corp.example/auth")
	if bare.Version != "v1.0.0" || bare.Ownership != model.External || bare.DecidedBy != model.ByVersion || bare.Rules != nil {
		t.Fatalf("without a configuration corp.example/auth = {version %q, %s, %s, rules %v}, want v1.0.0, external, version, none",
			bare.Version, bare.Ownership, bare.DecidedBy, bare.Rules)
	}

	res, err := collectVendorplain(t, `{"ownership":{"external":["corp.example/auth"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	auth := moduleNamed(t, res, "corp.example/auth")
	if auth.Version != "v1.0.0" {
		t.Fatalf("version = %q, want v1.0.0: the module must really be version-resolved", auth.Version)
	}
	if auth.Ownership != model.External || auth.DecidedBy != model.ByAssertion {
		t.Errorf("class=%q decided_by=%q, want external/assertion", auth.Ownership, auth.DecidedBy)
	}
	r := rule("external", "corp.example/auth")
	if !slices.Equal(auth.Rules, []model.OwnershipRule{r}) {
		t.Errorf("rules = %v, want [%v]", auth.Rules, r)
	}
	if !slices.Equal(res.Classification.AppliedRules, []model.OwnershipRule{r}) {
		t.Errorf("applied_rules = %v, want [%v]", res.Classification.AppliedRules, r)
	}
	// The class did not change, so nothing left the external surface.
	if got := res.Classification.ExcludedTotal; got != (ownership.Exclusion{}) {
		t.Errorf("excluded total = %+v, want zero", got)
	}
}

// §11 "two overlapping `first_party` rules on one versioned module": both
// per-rule counts include it; the distinct total counts it once and is below
// their sum.
func TestTwoOverlappingFirstPartyRulesOnOneVersionedModule(t *testing.T) {
	res, err := collectVendorplain(t, `{"ownership":{"first_party":["corp.example/*","corp.example/auth"]}}`)
	if err != nil {
		t.Fatal(err)
	}
	assertReachable(t, res, "./...", "corp.example/auth", "corp.example/auth/jwt")
	auth := moduleNamed(t, res, "corp.example/auth")
	if auth.Version == "" || auth.DecidedBy != model.ByAssertion || auth.Ownership != model.FirstParty {
		t.Fatalf("corp.example/auth = {version %q, %s, %s}, want a versioned module asserted first-party",
			auth.Version, auth.DecidedBy, auth.Ownership)
	}

	c := res.Classification
	sum := ownership.Exclusion{}
	var rules []string
	for _, e := range c.ExcludedByRule {
		rules = append(rules, e.Rule.Pattern)
		if e.Exclusion != (ownership.Exclusion{Modules: 1, Packages: 2}) {
			t.Errorf("%s excluded %+v, want the module and both its packages", e.Rule.Pattern, e.Exclusion)
		}
		sum.Modules += e.Modules
		sum.Packages += e.Packages
	}
	assertSet(t, "excluded_by_rule", rules, []string{"corp.example/*", "corp.example/auth"})
	if c.ExcludedTotal != (ownership.Exclusion{Modules: 1, Packages: 2}) {
		t.Errorf("excluded total = %+v, want 1 module and 2 packages, counted once", c.ExcludedTotal)
	}
	if c.ExcludedTotal.Packages >= sum.Packages || c.ExcludedTotal.Modules >= sum.Modules {
		t.Errorf("distinct total %+v is not below the per-rule sum %+v", c.ExcludedTotal, sum)
	}
	assertSet(t, "excluded packages", pkgStrings(c.ExcludedPackages()),
		[]string{"corp.example/auth", "corp.example/auth/jwt"})
}

// §11 "a configuration declaring nothing": config present, declared_rules
// present as []. The §8.4 document's half is asserted in internal/report
// (TestAConfigurationDeclaringNothingIsEmitted); this is that Collect keeps it.
func TestAConfigurationDeclaringNothingIsKept(t *testing.T) {
	res, err := collectVendorplain(t, `{"ownership":{}}`)
	if err != nil {
		t.Fatal(err)
	}
	if res.Config == nil {
		t.Fatal("no configuration in the result; a configuration declaring nothing is still one (§8)")
	}
	if res.Config.DeclaredRules == nil || len(res.Config.DeclaredRules) != 0 {
		t.Errorf("declared_rules = %#v, want a non-nil empty list", res.Config.DeclaredRules)
	}
	blob, err := json.Marshal(res.Config)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(blob), `"declared_rules":[]`) {
		t.Errorf("config = %s, want declared_rules as []", blob)
	}
}

// §11 "`--config` missing / unreadable / malformed": each refused, each
// distinguished. Through Collect on vendorplain ./..., which has no
// configuration of its own, with --config naming a file in a directory the
// test owns: one that does not exist, one whose permissions forbid reading
// it, and one that is not JSON. Each refusal names --config and its own
// condition, "no such file", "permission denied" or "not a valid
// configuration", and neither of the other two; no result is returned, and
// none is refused as a candidate conflict, containment, a classification
// finding or the target; continuing with no configuration would exit 0.
// "Each distinguished" is asserted as three pairwise distinct diagnostics,
// each carrying only its own condition. Where a file of mode 000 is still
// readable (running as root), only the unreadable case is skipped.
func TestAnExplicitConfigMissingUnreadableOrMalformedIsRefusedEachDistinguished(t *testing.T) {
	dir := t.TempDir()
	unreadable := filepath.Join(dir, "unreadable.json")
	if err := os.WriteFile(unreadable, []byte(`{"ownership":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unreadable, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(unreadable, 0o644) })
	stillReadable := false
	if f, err := os.Open(unreadable); err == nil {
		f.Close()
		stillReadable = true
	}
	malformed := filepath.Join(dir, "malformed.json")
	if err := os.WriteFile(malformed, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct{ name, path, want string }{
		{"missing", filepath.Join(dir, "missing.json"), "no such file"},
		{"unreadable", unreadable, "permission denied"},
		{"malformed", malformed, "not a valid configuration"},
	}
	seen := map[string]string{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.path == unreadable && stillReadable {
				t.Skip("a file with mode 000 is still readable here (running as root?); the unreadable case cannot be made")
			}
			res, err := Collect(Options{
				Dir: fixture(t, "vendorplain"), Patterns: []string{"./..."}, Config: c.path,
			})
			wantNoResult(t, res, err)
			var fatal *ownership.FatalFindings
			var conflict *ownership.ConflictError
			var containment *ownership.ContainmentError
			if errors.As(err, &fatal) || errors.As(err, &conflict) || errors.As(err, &containment) ||
				errors.Is(err, ErrNoModule) || errors.Is(err, ErrNoMatch) {
				t.Errorf("error = %q, want the --config file refused, not the candidates, the classification or the target", err)
			}
			msg := err.Error()
			if !strings.Contains(msg, "--config") || !strings.Contains(msg, c.want) {
				t.Errorf("error = %q, want --config named with %q", msg, c.want)
			}
			for _, other := range cases {
				if other.name != c.name && strings.Contains(msg, other.want) {
					t.Errorf("error = %q also carries the %s condition %q", msg, other.name, other.want)
				}
			}
			if prev, dup := seen[msg]; dup {
				t.Errorf("%s and %s are refused with the same diagnostic %q", prev, c.name, msg)
			}
			seen[msg] = c.name
		})
	}
}

// §11 "`--config` outside the analysis root": no path and no owner; kind and
// digest alone. A committed configuration, versioned's, given to vendorplain,
// whose analysis root does not contain it; the two fixtures have the same
// module graph, so the file also applies.
func TestAConfigOutsideTheAnalysisRootHasNoPathAndNoOwner(t *testing.T) {
	file := filepath.Join(fixture(t, "versioned"), ownership.FileName)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	res := collectFixture(t, "vendorplain", Options{Patterns: []string{"./..."}, Config: file})
	if res.Config == nil {
		t.Fatal("an explicit configuration outside the analysis root was not selected")
	}
	if res.Config.Path != "" {
		t.Errorf("path = %q, want none: the file is outside the analysis root", res.Config.Path)
	}
	if want := []model.ConfigSource{{Kind: "explicit"}}; !slices.Equal(res.Config.Sources, want) {
		t.Errorf("sources = %+v, want %+v", res.Config.Sources, want)
	}
	sum := sha256.Sum256(data)
	if want := hex.EncodeToString(sum[:]); res.Config.Digest != want {
		t.Errorf("digest = %s, want %s", res.Config.Digest, want)
	}
	blob, err := json.Marshal(res.Config)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"path"`, `"owner"`} {
		if strings.Contains(string(blob), key) {
			t.Errorf("config = %s, carries %s", blob, key)
		}
	}
	// Selected and used: its rule decided the module.
	if auth := moduleNamed(t, res, "corp.example/auth"); auth.DecidedBy != model.ByAssertion {
		t.Errorf("corp.example/auth decided_by = %q, want assertion", auth.DecidedBy)
	}
}

// §11 "one configuration, a pattern matching in one target and not another":
// both analyses succeed; the second records it unmatched. classified's
// workspace configuration, under ./app/cmd/app, decides the sibling; under
// ./tools/..., whose graph holds no sibling, every declared rule goes
// unmatched and the analysis still succeeds.
func TestOneConfigurationMatchesInOneTargetAndNotAnother(t *testing.T) {
	app := collectFixture(t, "classified", Options{Patterns: []string{"./app/cmd/app"}})
	tools := collectFixture(t, "classified", Options{Patterns: []string{"./tools/..."}})
	if app.Config == nil || tools.Config == nil || app.Config.Digest != tools.Config.Digest {
		t.Fatalf("configurations = %+v and %+v, want one file selected for both targets", app.Config, tools.Config)
	}
	patterns := func(rs []model.OwnershipRule) []string {
		var out []string
		for _, r := range rs {
			out = append(out, r.Pattern)
		}
		return out
	}
	assertSet(t, "./app/cmd/app applied", patterns(app.Classification.AppliedRules),
		[]string{"example.com/cl/sibling/*", "example.com/cl/sibling"})
	assertSet(t, "./tools/... applied", patterns(tools.Classification.AppliedRules), nil)
	assertSet(t, "./tools/... unmatched", patterns(tools.Findings.UnmatchedRules),
		patterns(tools.Config.DeclaredRules))
	if len(tools.Config.DeclaredRules) != 3 {
		t.Errorf("declared rules = %v, want classified's three", tools.Config.DeclaredRules)
	}
}

// §11 "`applied_rules` against per-module provenance": equal to the declared
// rules present in provenance, in canonical rule order. Checked on every
// committed configuration that applies, first-party and external: classified,
// versioned, assertedexternal from its app member (an external assertion),
// and testmodes under assert-x.json. None of those applies rules of both
// classes, so canonical order across classes is checked on a written
// configuration that declares its external rule first in the file.
func TestAppliedRulesAreTheDeclaredRulesInModuleProvenance(t *testing.T) {
	for _, c := range []struct {
		name, fixture, target, config, written string
	}{
		{"classified", "classified", "./app/cmd/app", "", ""},
		{"versioned", "versioned", "./cmd/v", "", ""},
		{"assertedexternal/app", "assertedexternal/app", "./cmd/app", "", ""},
		{"testmodes", "testmodes", "./...", "assert-x.json", ""},
		{"both classes", "vendorplain", "./...", "",
			`{"ownership":{"external":["corp.example/auth"],"first_party":["example.com/vend"]}}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.written != "" {
				c.config = explicitConfig(t, c.written)
			}
			res := collectFixture(t, c.fixture, Options{Patterns: []string{c.target}, Config: c.config})
			inProvenance := map[model.OwnershipRule]bool{}
			for _, m := range res.Modules {
				if (m.DecidedBy == model.ByAssertion) != (len(m.Rules) > 0) {
					t.Errorf("%s: decided_by %q with rules %v", m.Path, m.DecidedBy, m.Rules)
				}
				for _, r := range m.Rules {
					inProvenance[r] = true
				}
			}
			var want []model.OwnershipRule
			for _, r := range res.Config.DeclaredRules {
				if inProvenance[r] {
					want = append(want, r)
				}
			}
			if len(want) == 0 {
				t.Fatalf("no declared rule is in any module's provenance while applied_rules = %v: either "+
					"provenance was dropped or the fixture no longer applies its configuration", res.Classification.AppliedRules)
			}
			if got := res.Classification.AppliedRules; !slices.Equal(got, want) {
				t.Errorf("applied_rules = %v, want the declared rules in provenance %v", got, want)
			}
			if c.written != "" && (len(want) != 2 || want[0].Class != "first_party" || want[1].Class != "external") {
				t.Errorf("declared rules in provenance = %v, want both classes, first_party first", want)
			}
		})
	}
}

// §11 "a module both version-resolved and locally replaced": replace-local.
// matchednotreachable requires example.com/dep v0.0.0 and replaces it with
// ./dep, inside the analysis root; no configuration is selected there, so the
// default decides it.
func TestAVersionedModuleReplacedLocallyIsDecidedReplaceLocal(t *testing.T) {
	res := collectFixture(t, "matchednotreachable", Options{Patterns: []string{"./cmd/app"}})
	if res.Config != nil {
		t.Fatalf("a configuration was selected; the default order is what this asserts")
	}
	dep := moduleNamed(t, res, "example.com/dep")
	if dep.Version == "" || !dep.Replace.IsLocal() {
		t.Fatalf("example.com/dep = {version %q, replace %+v}, want both a version and a local replacement",
			dep.Version, dep.Replace)
	}
	if dep.DecidedBy != model.ByReplaceLocal || dep.Ownership != model.Local {
		t.Errorf("decided_by=%q class=%q, want replace-local/local", dep.DecidedBy, dep.Ownership)
	}
}

// §11 "`--config` equal to the single candidate by real path": accepted, and
// sources records both origins. The --config argument is a symbolic link
// outside the analysis root naming versioned's own configuration, so it
// differs from the discovered candidate lexically and agrees with it only by
// real path; the identical string would not tell the two comparisons apart.
func TestAConfigEqualToTheCandidateByRealPathIsAccepted(t *testing.T) {
	file := filepath.Join(fixture(t, "versioned"), ownership.FileName)
	link := filepath.Join(t.TempDir(), "link.json")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	if real, err := filepath.EvalSymlinks(link); err != nil || real != file || link == file {
		t.Fatalf("fixture broken: %s must differ from %s lexically and resolve onto it (got %q, %v)",
			link, file, real, err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	res := collectFixture(t, "versioned", Options{Patterns: []string{"./..."}, Config: link})
	if res.Config == nil {
		t.Fatal("no configuration selected; want the one file reached by two origins")
	}
	want := []model.ConfigSource{{Kind: "module", Owner: "example.com/vend"}, {Kind: "explicit"}}
	if !slices.Equal(res.Config.Sources, want) {
		t.Errorf("sources = %+v, want %+v", res.Config.Sources, want)
	}
	if res.Config.Path != ownership.FileName {
		t.Errorf("path = %q, want %q: the file selected is the one inside the analysis root",
			res.Config.Path, ownership.FileName)
	}
	sum := sha256.Sum256(data)
	if got := res.Config.Digest; got != hex.EncodeToString(sum[:]) {
		t.Errorf("digest = %s, want the sha256 of the file's bytes", got)
	}
}

// §11 "config pattern matches under both `first_party` and `external`":
// rejected as conflicting. Read as one pattern text under both classes,
// rejected when the configuration is validated (owner's ruling of 2026-09-26:
// Q4a), and driven through Collect: corp.example/auth under both classes is
// refused at discovery, naming the pattern and both classes, with no result,
// and not as a classification finding - which is what two different patterns
// matching one module are ("a module matched by patterns of both classes").
func TestAPatternUnderBothClassesIsRejectedAtDiscoveryThroughCollect(t *testing.T) {
	res, err := collectVendorplain(t,
		`{"ownership":{"first_party":["corp.example/auth"],"external":["corp.example/auth"]}}`)
	wantNoResult(t, res, err)
	var fatal *ownership.FatalFindings
	if errors.As(err, &fatal) {
		t.Errorf("refused as a classification finding %+v; want a discovery refusal", fatal.Findings)
	}
	var conflict *ownership.ConflictError
	var containment *ownership.ContainmentError
	if errors.As(err, &conflict) || errors.As(err, &containment) || errors.Is(err, ErrNoModule) {
		t.Errorf("error = %q, want the contradictory pattern refused, not the candidates or the target", err)
	}
	if !strings.Contains(err.Error(), `pattern "corp.example/auth" appears under both first_party and external`) {
		t.Errorf("error = %q, want the pattern named under both classes", err)
	}
}

// §11 "config promotes local → first-party", read with the invariant "an
// assertion promoting a `local` module" states (owner's ruling of 2026-09-26:
// Q4c): applied, zero packages excluded, the external surface unchanged, and
// the assertion recorded. "Unchanged" is a comparison, so both sides run on
// one repository: ownerless/app ./cmd/app, which carries no configuration,
// without one and with a written --config asserting its local workspace
// member example.com/ol/tools first-party.
//
// ownerless is the discriminating case: tools is the only path to the
// external corp.example/e, so an implementation that took "leave external
// surface" literally, and dropped what the promoted module reaches, would
// shrink the surface here. classified, where the sibling is promoted by its
// own configuration, reaches no external package at all, and its
// configuration cannot be withheld, since a different --config conflicts
// with it (§4.6).
func TestPromotingALocalModuleLeavesTheExternalSurfaceUnchanged(t *testing.T) {
	dir := fixture(t, "ownerless/app")
	const tools = "example.com/ol/tools"
	without, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/app"}})
	if err != nil {
		t.Fatal(err)
	}
	if without.Config != nil {
		t.Fatalf("fixture drifted: ownerless/app selects a configuration %+v", without.Config)
	}
	if m := moduleNamed(t, without, tools); m.Ownership != model.Local {
		t.Fatalf("without the rule %s is %s/%s, want local", tools, m.Ownership, m.DecidedBy)
	}
	with, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/app"},
		Config: explicitConfig(t, `{"ownership":{"first_party":["`+tools+`"]}}`)})
	if err != nil {
		t.Fatal(err)
	}

	// Applied and recorded.
	r := rule("first_party", tools)
	m := moduleNamed(t, with, tools)
	if m.Ownership != model.FirstParty || m.DecidedBy != model.ByAssertion || !slices.Equal(m.Rules, []model.OwnershipRule{r}) {
		t.Errorf("with the rule %s is %s/%s by %v, want first-party by assertion of %v", tools, m.Ownership, m.DecidedBy, m.Rules, r)
	}
	if got := with.Classification.AppliedRules; !slices.Equal(got, []model.OwnershipRule{r}) {
		t.Errorf("applied_rules = %v, want [%v]", got, r)
	}

	// Zero packages excluded, by the rule and in total.
	c := with.Classification
	if len(c.ExcludedByRule) != 1 || c.ExcludedByRule[0].Rule != r ||
		c.ExcludedByRule[0].Modules != 0 || c.ExcludedByRule[0].Packages != 0 {
		t.Errorf("excluded_by_rule = %+v, want the one rule excluding nothing", c.ExcludedByRule)
	}
	if c.ExcludedTotal.Modules != 0 || c.ExcludedTotal.Packages != 0 {
		t.Errorf("excluded total = %+v, want zero", c.ExcludedTotal)
	}

	// The external surface, by membership, the same with and without.
	for _, s := range []struct {
		what      string
		got, want []string
	}{
		{"external packages", pkgStrings(with.Reported().ExternalPackages), pkgStrings(without.Reported().ExternalPackages)},
		{"external modules", moduleStrings(with.Reported().ExternalModules), moduleStrings(without.Reported().ExternalModules)},
	} {
		if len(s.want) == 0 {
			t.Fatalf("fixture drifted: no %s without the rule; the comparison would be vacuous", s.what)
		}
		assertSet(t, s.what+" with the rule", s.got, s.want)
	}
	assertSet(t, "external packages", pkgStrings(without.Reported().ExternalPackages),
		[]string{"corp.example/e", "corp.example/e/sub"})
}
