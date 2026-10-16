package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func wantStatus(t *testing.T, ad Admission, status, gate string) {
	t.Helper()
	if ad.Status != status {
		t.Fatalf("status %s %v, want %s", ad.Status, ad.Findings, status)
	}
	if gate == "" {
		if len(ad.Findings) != 0 {
			t.Fatalf("findings %v, want none", ad.Findings)
		}
		return
	}
	if len(ad.Findings) != 1 || ad.Findings[0].Gate != gate {
		t.Fatalf("findings %v, want gate %s", ad.Findings, gate)
	}
}

func TestEligibleUnconfiguredTarget(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	at := h.collect("alpha-01", "none", "")
	if at.Outcome != "document" || at.Purpose != "initial" || at.Config != "none" {
		t.Fatalf("attempt %+v", at)
	}
	ad := h.admit("alpha-01")
	wantStatus(t, ad, statusEligible, "")
	o := ad.Observation
	if o.Configured || o.Configuration != nil || len(o.OwnershipAssertions) != 0 || !o.IdentityChecked {
		t.Fatalf("observation %+v", o)
	}
	if o.ExternalPackages != 1 || o.DirectRoots != 1 || o.RepositoryKind != "B" {
		t.Fatalf("observation figures %+v", o)
	}
}

// TestIdentityMismatches: each registered field, changed alone, fails G6.
// matched_packages is not registered and changes nothing.
func TestIdentityMismatches(t *testing.T) {
	for _, c := range []struct {
		name string
		opt  func(map[string]any)
		fail bool
	}{
		{"target", withField("target", []string{"./cmd/other"}), true},
		{"target spelled differently", withField("target", []string{"cmd/a"}), true},
		{"goos", withContext("goos", "darwin"), true},
		{"goarch", withContext("goarch", "arm64"), true},
		{"cgo", withContext("cgo", false), true},
		{"tags", withContext("tags", []string{"x"}), true},
		{"module mode", withContext("module_mode", "vendor"), true},
		{"modfile", withContext("modfile", map[string]any{"rel_path": "alt.mod", "digest": strings.Repeat("e", 64)}), true},
		{"overlay", withContext("overlay", map[string]any{"rel_path": nil, "digest": strings.Repeat("e", 64)}), true},
		{"workspace", withContext("workspace", []string{"ex.com/alpha"}), true},
		{"tests", withContext("tests", "include"), true},
		{"toolchain", withContext("toolchain", "go1.27.2"), true},
		{"first party modules", withField("first_party_modules", []string{"ex.com/alpha", "ex.com/x"}), true},
		{"matched packages are not registered", withField("matched_packages", []string{"ex.com/alpha/other"}), false},
		{"declared directives are not registered", withContext("declared_go", "1.99"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run, c.opt)) })
			h.collect("alpha-01", "none", "")
			ad := h.admit("alpha-01")
			if c.fail {
				wantStatus(t, ad, statusIdentity, "G6")
			} else {
				wantStatus(t, ad, statusEligible, "")
			}
		})
	}
}

// TestIncompleteOwnershipIsUnderReview: G9's status is unresolved ownership,
// not an exclusion, until the owner records one.
func TestIncompleteOwnershipIsUnderReview(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withField("ownership_complete", false),
			withField("unresolved_local_boundaries", []string{"ex.com/alpha/lib"}), withField("ownerless_external_packages", 3)))
	})
	at := h.collect("alpha-01", "none", "")
	ad := h.admit("alpha-01")
	wantStatus(t, ad, statusUnresolved, "G9")
	if ad.Exclusion != nil || ad.Observation == nil || ad.Observation.OwnershipComplete {
		t.Fatalf("admission %+v", ad)
	}
	ads := []Admission{ad}
	ex := filepath.Join(t.TempDir(), "ex.json")
	b, _ := json.Marshal([]Exclusion{{Target: "alpha-01", Attempt: at.ID, Reason: "owner: not resolvable", Owner: "owner", Date: "2026-10-20"}})
	_ = os.WriteFile(ex, b, 0o644)
	if err := applyExclusions(ads, ex); err != nil {
		t.Fatal(err)
	}
	if ads[0].Status != statusExcluded || ads[0].Exclusion == nil {
		t.Fatalf("after the owner's exclusion: %+v", ads[0])
	}
}

func TestExclusionCannotExcludeAnEligibleTarget(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	at := h.collect("alpha-01", "none", "")
	ads := []Admission{h.admit("alpha-01")}
	ex := filepath.Join(t.TempDir(), "ex.json")
	b, _ := json.Marshal([]Exclusion{{Target: "alpha-01", Attempt: at.ID, Reason: "r", Owner: "o", Date: "d"}})
	_ = os.WriteFile(ex, b, 0o644)
	if err := applyExclusions(ads, ex); err == nil || !strings.Contains(err.Error(), "eligible") {
		t.Fatalf("error %v", err)
	}
}

// TestTargetSideLocalRetentionIsAdmissible: §14.4, "A non-empty S_X^local
// does not by itself bar an otherwise admissible target with complete
// ownership". The §3.4 identity is then not checked, and the roots are
// recorded for §14.1 and §14.6.
func TestTargetSideLocalRetentionIsAdmissible(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, func(d map[string]any) {
			row := d["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)
			row["retained_via_local"] = []string{"ex.com/dep"}
			row["lost_packages"] = []string{}
		}))
	})
	h.collect("alpha-01", "none", "")
	ad := h.admit("alpha-01")
	wantStatus(t, ad, statusEligible, "")
	if ad.Observation.IdentityChecked || !reflect.DeepEqual(ad.Observation.RetainingViaLocal, []string{"ex.com/dep"}) {
		t.Fatalf("observation %+v", ad.Observation)
	}
}

func TestExecutionFailures(t *testing.T) {
	for _, c := range []struct {
		name string
		res  Result
	}{
		{"depmag exit 2", Result{Exit: 2, Stderr: []byte("depmag: pattern matched nothing")}},
		{"container did not start", Result{Exit: 125, Stderr: []byte("docker: error")}},
		{"exit 0 and malformed", Result{Stdout: []byte(`{"schema_version": 1}`)}},
		{"exit 0 and two documents", Result{Stdout: []byte(`{} {}`)}},
		{"exit 0 and no output", Result{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.answer(func(dockerRun) Result { return c.res })
			at := h.collect("alpha-01", "none", "")
			if at.Outcome == "document" {
				t.Fatalf("outcome %s", at.Outcome)
			}
			b, _ := os.ReadFile(filepath.Join(h.s.Store.attemptDir(at), "stderr"))
			if string(b) != string(c.res.Stderr) {
				t.Fatalf("stderr not preserved: %q", b)
			}
			wantStatus(t, h.admit("alpha-01"), statusExecution, "G5")
		})
	}
}

func TestCheckoutNotCleanAtPin(t *testing.T) {
	t.Run("wrong head: not run", func(t *testing.T) {
		h := newHarness(t)
		h.fake.heads["alpha"] = strings.Repeat("9", 40)
		h.answer(func(run dockerRun) Result { t.Fatal("ran against an unpinned checkout"); return Result{} })
		at := h.collect("alpha-01", "none", "")
		if at.Before.OK || at.Exit != -1 {
			t.Fatalf("attempt %+v", at)
		}
		wantStatus(t, h.admit("alpha-01"), statusEvidence, "G3")
	})
	t.Run("dirty afterwards", func(t *testing.T) {
		h := newHarness(t)
		h.fake.statusAfter = map[string]string{"alpha": "?? stray\n"}
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		h.collect("alpha-01", "none", "")
		wantStatus(t, h.admit("alpha-01"), statusEvidence, "G3")
	})
}

func TestEvidenceGates(t *testing.T) {
	t.Run("another manifest", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		h.collect("alpha-01", "none", "")
		h.s.ManifestSHA256 = strings.Repeat("0", 64)
		wantStatus(t, h.admit("alpha-01"), statusEvidence, "G1")
	})
	t.Run("interrupted attempt", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		h.collect("alpha-01", "none", "")
		if _, _, err := newNumbered(h.s.Store.path("attempts", "alpha-01")); err != nil {
			t.Fatal(err)
		}
		wantStatus(t, h.admit("alpha-01"), statusEvidence, "G1")
	})
	t.Run("depmag of another commit", func(t *testing.T) {
		h := newHarness(t)
		h.s.Depmag.Revision = strings.Repeat("f", 40)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		h.collect("alpha-01", "none", "")
		wantStatus(t, h.admit("alpha-01"), statusEvidence, "G2")
	})
	t.Run("disposable copy changed a file", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		inner := h.fake.respond
		h.fake.respond = func(run dockerRun) Result {
			r := inner(run)
			_ = os.WriteFile(filepath.Join(run.outDir, "integrity-after.sha256"),
				[]byte(strings.Repeat("0", 64)+"  go.mod\n"+strings.Repeat("c", 64)+"  go.work\n"), 0o644)
			return r
		}
		at := h.collect("rook-03", "none", "")
		if at.Copy == nil || at.Copy.OK {
			t.Fatalf("copy integrity %+v", at.Copy)
		}
		wantStatus(t, h.admit("rook-03"), statusEvidence, "G4")
	})
	t.Run("disposable copy changed go.sum", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		inner := h.fake.respond
		h.fake.respond = func(run dockerRun) Result {
			r := inner(run)
			_ = os.WriteFile(filepath.Join(run.outDir, "gosum-after.sha256"), []byte(strings.Repeat("0", 64)+"  ./go.sum\n"), 0o644)
			return r
		}
		at := h.collect("rook-03", "none", "")
		if at.Copy == nil || at.Copy.OK || !strings.Contains(at.Copy.Why, "go.sum") {
			t.Fatalf("copy integrity %+v", at.Copy)
		}
		wantStatus(t, h.admit("rook-03"), statusEvidence, "G4")
	})
	t.Run("disposable copy verified", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		at := h.collect("rook-03", "none", "")
		if at.Copy == nil || !at.Copy.OK {
			t.Fatalf("copy integrity %+v", at.Copy)
		}
		wantStatus(t, h.admit("rook-03"), statusEligible, "")
	})
}

// TestConfigurationDiscovery: absence of --config is not absence of
// configuration. A committed .depmag.json at a candidate root is found,
// archived, and compared with the document.
func TestConfigurationDiscovery(t *testing.T) {
	body := `{"ownership":{"first_party":["ex.com/alpha/lib"]}}`
	sum := sha256Hex([]byte(body))
	mod := []ConfigSource{{Kind: "module", Owner: "ex.com/alpha"}}
	rules := []Rule{{"first_party", "ex.com/alpha/lib"}}
	for _, c := range []struct {
		name   string
		opt    func(map[string]any)
		status string
		gate   string
	}{
		{"document reports the discovered bytes", withConfig(sum, mod, rules), statusEligible, ""},
		{"document reports no configuration", func(map[string]any) {}, statusConfig, "G7"},
		{"document reports other bytes", withConfig(strings.Repeat("e", 64), mod, rules), statusConfig, "G7"},
		{"document reports an explicit source", withConfig(sum, []ConfigSource{{Kind: "explicit"}}, rules), statusConfig, "G7"},
		{"document reports other rules for the bytes", withConfig(sum, mod, []Rule{{"first_party", "ex.com/alpha/x"}}), statusConfig, "G7"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.writeCheckoutFile("alpha", ".depmag.json", body)
			h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run, c.opt)) })
			at := h.collect("alpha-01", "none", "")
			if len(at.Discovered) != 1 || at.Discovered[0].SHA256 != sum || at.Discovered[0].Locator != "module:ex.com/alpha:.depmag.json" {
				t.Fatalf("discovered %+v", at.Discovered)
			}
			ad := h.admit("alpha-01")
			wantStatus(t, ad, c.status, c.gate)
			if c.status == statusEligible {
				o := ad.Observation
				if !o.Configured || o.Configuration.Digest != sum || !reflect.DeepEqual(o.OwnershipAssertions, []string{"ex.com/alpha/lib -> first_party"}) {
					t.Fatalf("observation %+v", o)
				}
			}
		})
	}
	t.Run("document carries a configuration nobody found", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run, withConfig(sum, mod, rules))) })
		h.collect("alpha-01", "none", "")
		wantStatus(t, h.admit("alpha-01"), statusConfig, "G7")
	})
	t.Run("discovered bytes lost from the archive", func(t *testing.T) {
		h := newHarness(t)
		h.writeCheckoutFile("alpha", ".depmag.json", body)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run, withConfig(sum, mod, rules))) })
		at := h.collect("alpha-01", "none", "")
		p := filepath.Join(h.s.Store.attemptDir(at), "discovered-0.depmag.json")
		_ = os.Chmod(p, 0o644)
		_ = os.WriteFile(p, []byte(`{"ownership":{}}`), 0o644)
		wantStatus(t, h.admit("alpha-01"), statusConfig, "G8")
	})
}

// archive archives a configuration for ext with evidence at the pin.
func (h *harness) archive(body string, rules []Rule, origin string, trig []string) string {
	h.t.Helper()
	h.writeCheckoutFile("ext", "go.mod", "module ex.com/ext\n\nreplace ex.com/ext/apis => ./apis\n")
	ev := Evidence{Repository: "ext", Origin: origin, TriggeredBy: trig, Authority: "owner decision"}
	for _, r := range rules {
		ev.Assertions = append(ev.Assertions, AssertionEvidence{r.Class, r.Pattern,
			[]PinnedRef{{"go.mod", 3, "replace ex.com/ext/apis => ./apis"}}})
	}
	dir := h.t.TempDir()
	cf, ef := filepath.Join(dir, "c.json"), filepath.Join(dir, "e.json")
	eb, _ := json.Marshal(ev)
	_ = os.WriteFile(cf, []byte(body), 0o644)
	_ = os.WriteFile(ef, eb, 0o644)
	rec, err := h.s.configure("ext", cf, ef)
	if err != nil {
		h.t.Fatal(err)
	}
	return rec.SHA256
}

func TestConfiguredRerun(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withField("ownership_complete", false), withField("unresolved_local_boundaries", []string{"ex.com/ext/apis"})))
	})
	first := h.collect("ext-04", "none", "")
	wantStatus(t, h.admit("ext-04"), statusUnresolved, "G9")

	body := `{"ownership":{"first_party":["ex.com/ext/apis"],"external":["ex.com/ext/unused"]}}`
	rules := []Rule{{"first_party", "ex.com/ext/apis"}, {"external", "ex.com/ext/unused"}}
	sum := h.archive(body, rules, "response", []string{first.ID})
	applied := rules[:1]
	h.answer(func(run dockerRun) Result {
		if !run.config {
			t.Fatal("configured rerun without --config")
		}
		return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, rules), func(d map[string]any) {
			d["classification"].(map[string]any)["applied_rules"] = applied
		}))
	})
	second := h.collect("ext-04", sum, "configured after the review of "+first.ID)
	if second.Purpose != "configured" || !reflect.DeepEqual(second.Previous, []string{first.ID}) {
		t.Fatalf("rerun %+v", second)
	}
	ad := h.admit("ext-04")
	wantStatus(t, ad, statusEligible, "")
	o := ad.Observation
	if !o.Configured || o.Configuration.Digest != sum || !strings.Contains(o.Configuration.VerifiedFrom, "archived bytes") {
		t.Fatalf("configuration %+v", o.Configuration)
	}
	if !reflect.DeepEqual(o.OwnershipAssertions, []string{"ex.com/ext/apis -> first_party", "ex.com/ext/unused -> external"}) ||
		!reflect.DeepEqual(o.DeclaredRules, rules) || !reflect.DeepEqual(o.AppliedRules, applied) {
		t.Fatalf("rules: assertions %q declared %v applied %v", o.OwnershipAssertions, o.DeclaredRules, o.AppliedRules)
	}
	if ad.Earlier[0] != first.ID {
		t.Fatalf("earlier attempts %v", ad.Earlier)
	}
	// The first attempt is still there, unchanged.
	if _, err := os.Stat(filepath.Join(h.s.Store.attemptDir(first), "attempt.json")); err != nil {
		t.Fatal(err)
	}
}

// TestAbsentAndEmptyConfigurationDiffer: a configuration declaring no rules
// is a configured result with an identity, not the same as none.
func TestAbsentAndEmptyConfigurationDiffer(t *testing.T) {
	h := newHarness(t)
	sum := h.archive(`{"ownership":{}}`, nil, "planned", nil)
	h.answer(func(run dockerRun) Result {
		if run.config {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, []Rule{})))
		}
		return ok(h.goodDoc(run))
	})
	h.collect("ext-04", "none", "")
	none := h.admit("ext-04")
	h.collect("ext-04", sum, "planned empty configuration")
	empty := h.admit("ext-04")
	wantStatus(t, none, statusEligible, "")
	wantStatus(t, empty, statusEligible, "")
	if none.Observation.Configured || none.Observation.Configuration != nil {
		t.Fatalf("no configuration reported as %+v", none.Observation)
	}
	if !empty.Observation.Configured || empty.Observation.Configuration.Digest != sum || len(empty.Observation.OwnershipAssertions) != 0 {
		t.Fatalf("empty configuration reported as %+v", empty.Observation)
	}
}

// TestConfigurationTampering: the archived bytes are the evidence. A
// document reporting other bytes fails its run; archived bytes changed
// afterwards fail admission; neither is re-archived to match.
func TestConfigurationTampering(t *testing.T) {
	body := `{"ownership":{"first_party":["ex.com/ext/apis"]}}`
	rules := []Rule{{"first_party", "ex.com/ext/apis"}}
	t.Run("document digest differs", func(t *testing.T) {
		h := newHarness(t)
		sum := h.archive(body, rules, "planned", nil)
		h.answer(func(run dockerRun) Result {
			return ok(h.goodDoc(run, withConfig(strings.Repeat("e", 64), []ConfigSource{{Kind: "explicit"}}, rules)))
		})
		at := h.collect("ext-04", sum, "")
		if !strings.HasPrefix(at.ConfigDigestCheck, "fail") {
			t.Fatalf("digest check %q", at.ConfigDigestCheck)
		}
		wantStatus(t, h.admit("ext-04"), statusConfig, "G7")
		if b, _ := os.ReadFile(h.s.Store.path("configs", sum, "config.json")); string(b) != body {
			t.Fatal("the archived bytes changed")
		}
	})
	t.Run("declared rules differ from the bytes", func(t *testing.T) {
		h := newHarness(t)
		sum := h.archive(body, rules, "planned", nil)
		h.answer(func(run dockerRun) Result {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, []Rule{{"first_party", "ex.com/ext/other"}})))
		})
		h.collect("ext-04", sum, "")
		wantStatus(t, h.admit("ext-04"), statusConfig, "G7")
	})
	t.Run("archived bytes changed afterwards", func(t *testing.T) {
		h := newHarness(t)
		sum := h.archive(body, rules, "planned", nil)
		h.answer(func(run dockerRun) Result {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, rules)))
		})
		h.collect("ext-04", sum, "")
		wantStatus(t, h.admit("ext-04"), statusEligible, "")
		p := h.s.Store.path("configs", sum, "config.json")
		_ = os.Chmod(p, 0o644)
		_ = os.WriteFile(p, []byte(`{"ownership":{"first_party":["ex.com/ext"]}}`), 0o644)
		wantStatus(t, h.admit("ext-04"), statusConfig, "G8")
	})
	t.Run("archiving the same bytes again is refused", func(t *testing.T) {
		h := newHarness(t)
		h.archive(body, rules, "planned", nil)
		dir := t.TempDir()
		cf, ef := filepath.Join(dir, "c.json"), filepath.Join(dir, "e.json")
		eb, _ := json.Marshal(Evidence{Repository: "ext", Origin: "planned", Authority: "a",
			Assertions: []AssertionEvidence{{"first_party", "ex.com/ext/apis", []PinnedRef{{"go.mod", 3, "replace ex.com/ext/apis => ./apis"}}}}})
		_ = os.WriteFile(cf, []byte(body), 0o644)
		_ = os.WriteFile(ef, eb, 0o644)
		if _, err := h.s.configure("ext", cf, ef); err == nil || !strings.Contains(err.Error(), "already archived") {
			t.Fatalf("error %v", err)
		}
	})
}

// TestRegistrationIsNotRunIdentity pins the distinction: the registration
// fixed target, effective_context and first_party_modules, and nothing
// about configuration digests or matched packages. Two runs under two
// different configurations pass the registration check alike; each
// configuration digest is checked against its own run's archived bytes.
func TestRegistrationIsNotRunIdentity(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(Target{}), reflect.TypeOf(Repository{}), reflect.TypeOf(Context{})} {
		for i := 0; i < typ.NumField(); i++ {
			n := strings.ToLower(typ.Field(i).Name)
			if strings.Contains(n, "digest") || strings.Contains(n, "matched") {
				t.Fatalf("%s.%s: the registration fixed no such value", typ.Name(), typ.Field(i).Name)
			}
		}
	}
	h := newHarness(t)
	a := h.archive(`{"ownership":{"first_party":["ex.com/ext/apis"]}}`, []Rule{{"first_party", "ex.com/ext/apis"}}, "planned", nil)
	b := h.archive(`{"ownership":{}}`, nil, "planned", nil)
	for i, sum := range []string{a, b} {
		sum := sum
		rules := map[string][]Rule{a: {{"first_party", "ex.com/ext/apis"}}, b: {}}[sum]
		h.answer(func(run dockerRun) Result {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, rules)))
		})
		h.collect("ext-04", sum, map[int]string{0: "", 1: "second configuration"}[i])
		wantStatus(t, h.admit("ext-04"), statusEligible, "")
	}
	// The document of configuration a, attributed to a run of b, fails on
	// the run's own archived bytes.
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withConfig(a, []ConfigSource{{Kind: "explicit"}}, []Rule{{"first_party", "ex.com/ext/apis"}})))
	})
	h.collect("ext-04", b, "mismatch")
	wantStatus(t, h.admit("ext-04"), statusConfig, "G7")
}

// TestReruns: attempts are numbered and never replaced; a later attempt
// states its reason and refers to every earlier one; admission reads the
// latest.
func TestReruns(t *testing.T) {
	h := newHarness(t)
	h.answer(func(dockerRun) Result { return Result{Exit: 2, Stderr: []byte("first failure")} })
	first := h.collect("alpha-01", "none", "")
	if _, err := h.s.collect([]Target{h.target("alpha-01")}, "none", ""); err == nil || !strings.Contains(err.Error(), "-reason") {
		t.Fatalf("a rerun without a reason: %v", err)
	}
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	second := h.collect("alpha-01", "none", "transient docker failure")
	if second.Purpose != "rerun" || !reflect.DeepEqual(second.Previous, []string{first.ID}) || second.ID == first.ID {
		t.Fatalf("rerun %+v", second)
	}
	if b, _ := os.ReadFile(filepath.Join(h.s.Store.attemptDir(first), "stderr")); string(b) != "first failure" {
		t.Fatalf("the first attempt's stderr is %q", b)
	}
	ad := h.admit("alpha-01")
	wantStatus(t, ad, statusEligible, "")
	if ad.Attempt != second.ID || !reflect.DeepEqual(ad.Earlier, []string{first.ID}) {
		t.Fatalf("admission %+v", ad)
	}
	if err := writeNew(filepath.Join(h.s.Store.attemptDir(first), "stderr"), []byte("x")); err == nil {
		t.Fatal("an archived file was rewritten")
	}
}

// TestToolsCheckedBeforeUse: a depmag that is not the unmodified build of
// the stated commit, for the container platform, is refused.
func TestToolsCheckedBeforeUse(t *testing.T) {
	good := ToolIdentity{Path: "x", MainPath: "github.com/lucaf/depmag/cmd/depmag", GOOS: "linux", GOARCH: "amd64",
		Revision: testCommit, Modified: "false"}
	if err := checkTool(good, good.MainPath, "linux/amd64", testCommit); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*ToolIdentity){
		"other package":  func(i *ToolIdentity) { i.MainPath = "github.com/lucaf/depmag/internal/scopecheck" },
		"other platform": func(i *ToolIdentity) { i.GOOS = "darwin" },
		"no revision":    func(i *ToolIdentity) { i.Revision = "" },
		"other commit":   func(i *ToolIdentity) { i.Revision = strings.Repeat("f", 40) },
		"modified tree":  func(i *ToolIdentity) { i.Modified = "true" },
	} {
		id := good
		mut(&id)
		if checkTool(id, good.MainPath, "linux/amd64", testCommit) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestContainerInvocation: the registered image and platform, no network,
// the offline environment, read-only source and binary, and --tests=exclude
// requested before the patterns.
func TestContainerInvocation(t *testing.T) {
	h := newHarness(t)
	var got dockerRun
	h.answer(func(run dockerRun) Result { got = run; return ok(h.goodDoc(run)) })
	h.collect("alpha-01", "none", "")
	a := strings.Join(got.argv, " ")
	for _, want := range []string{"run --rm --pull=never --platform linux/amd64 --network none",
		"/checkouts/alpha:/src/alpha:ro", ":" + containerDepmag + ":ro", "-w /src/alpha " + h.m.Image,
		containerDepmag + " surface --json --tests=exclude ./cmd/a"} {
		if !strings.Contains(a, want) {
			t.Errorf("argv lacks %q:\n%s", want, a)
		}
	}
	for _, e := range h.m.ContainerEnv {
		kv := strings.SplitN(e, "=", 2)
		if got.env[kv[0]] != kv[1] {
			t.Errorf("env %s=%q, want %q", kv[0], got.env[kv[0]], kv[1])
		}
	}
	if strings.Contains(a, "allow-download") || strings.Contains(a, "GOFLAGS=-mod=mod") {
		t.Errorf("argv permits downloads: %s", a)
	}
}

func TestImageMustBeInspectable(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { t.Fatal("ran without the registered image"); return Result{} })
	h.s.Opt.Docker = "docker-missing"
	h.fake.other = func(argv []string) Result { return Result{Exit: 1, Stderr: []byte("No such image")} }
	if _, err := h.s.collect([]Target{h.target("alpha-01")}, "none", ""); err == nil || !strings.Contains(err.Error(), "image inspect") {
		t.Fatalf("error %v", err)
	}
}

func TestConfiguredRunSourcesAndDiscovery(t *testing.T) {
	body := `{"ownership":{"first_party":["ex.com/ext/apis"]}}`
	rules := []Rule{{"first_party", "ex.com/ext/apis"}}
	t.Run("configured run's source is not explicit", func(t *testing.T) {
		h := newHarness(t)
		sum := h.archive(body, rules, "planned", nil)
		h.answer(func(run dockerRun) Result {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "module", Owner: "ex.com/ext"}}, rules)))
		})
		h.collect("ext-04", sum, "")
		wantStatus(t, h.admit("ext-04"), statusConfig, "G7")
	})
	t.Run("configuration discovered beside the mounted one", func(t *testing.T) {
		h := newHarness(t)
		sum := h.archive(body, rules, "planned", nil)
		h.writeCheckoutFile("ext", ".depmag.json", body)
		h.answer(func(run dockerRun) Result {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, rules)))
		})
		h.collect("ext-04", sum, "")
		wantStatus(t, h.admit("ext-04"), statusConfig, "G7")
	})
	t.Run("discovered configuration is not a regular file", func(t *testing.T) {
		h := newHarness(t)
		if err := os.MkdirAll(filepath.Join(h.s.Opt.Checkouts, "alpha", ".depmag.json"), 0o755); err != nil {
			t.Fatal(err)
		}
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		at := h.collect("alpha-01", "none", "")
		if len(at.Discovered) != 1 || at.Discovered[0].SHA256 != "" {
			t.Fatalf("discovered %+v", at.Discovered)
		}
		wantStatus(t, h.admit("alpha-01"), statusConfig, "G8")
	})
}

func TestCopyWrapperThatDidNotRunDepmag(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	inner := h.fake.respond
	h.fake.respond = func(run dockerRun) Result {
		r := inner(run)
		_ = os.Remove(filepath.Join(run.outDir, "depmag-exit"))
		return r
	}
	at := h.collect("rook-03", "none", "")
	if at.Copy == nil || at.Copy.OK || !strings.Contains(at.Copy.Why, "exit status") {
		t.Fatalf("copy %+v", at.Copy)
	}
	wantStatus(t, h.admit("rook-03"), statusEvidence, "G4")
}

// TestWriteNewRefusesAnExistingFile: evidence is written once, even where
// the existing file is writable.
func TestWriteNewRefusesAnExistingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(p, []byte("second")); err == nil {
		t.Fatal("an existing file was overwritten")
	}
	if b, _ := os.ReadFile(p); string(b) != "first" {
		t.Fatalf("contents %q", b)
	}
}

// TestDiscoveryInAWorkspaceMember: a configuration committed at a module root
// that is not the workspace root is archived and read back as the same file.
func TestDiscoveryInAWorkspaceMember(t *testing.T) {
	m := testManifest()
	ws := baseContext()
	ws.Workspace = []string{"ex.com/ws", "ex.com/ws/sub"}
	m.Repositories = append(m.Repositories, Repository{Name: "ws", Pin: pinAlpha, Class: "A", RegistrationSection: "o/ws", Context: ws,
		Aggregate: &Aggregate{Workdir: ".", Patterns: []string{"./..."}, CoverageEvidence: CoverageEvidence{"c.tar.gz", strings.Repeat("a", 64)}}})
	m.Targets = append(m.Targets, Target{Row: 7, Repository: "ws", Workdir: ".", Pattern: "./sub/cmd/x",
		FirstPartyModules: []string{"ex.com/ws/sub"}, GoMod: []string{"sub/go.mod"}})
	h := newHarnessWith(t, m)
	body := `{"ownership":{"first_party":["ex.com/ws/lib"]}}`
	sum := sha256Hex([]byte(body))
	h.writeCheckoutFile("ws", "sub/.depmag.json", body)
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "module", Owner: "ex.com/ws/sub"}}, []Rule{{"first_party", "ex.com/ws/lib"}})))
	})
	at := h.collect("ws-07", "none", "")
	if !strings.HasPrefix(at.ConfigDigestCheck, "ok") {
		t.Fatalf("digest check %q", at.ConfigDigestCheck)
	}
	wantStatus(t, h.admit("ws-07"), statusEligible, "")
}
