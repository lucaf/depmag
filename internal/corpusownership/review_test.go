package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/report"
)

// TestEmittedSchemaHasTheDerivedViews checks the two rule lists against
// §8's Derived views and against a document depmag actually emits for a
// configured fixture, before the runner relies on them.
func TestEmittedSchemaHasTheDerivedViews(t *testing.T) {
	spec := readFile(t, specRecord)
	i, j := strings.Index(spec, "#### Derived views"), strings.Index(spec, "#### Empty is stated, not implied")
	if i < 0 || j < i {
		t.Fatal("§8 has no Derived views subsection")
	}
	for _, name := range []string{"config.declared_rules", "classification.applied_rules"} {
		if !strings.Contains(spec[i:j], name) {
			t.Fatalf("§8's Derived views no longer names %s", name)
		}
	}
	dir, _ := filepath.Abs("../collect/testdata/versioned")
	res, err := collect.Collect(collect.Options{Dir: dir, Patterns: []string{"./cmd/v"}})
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := report.SurfaceJSON(&b, report.Producer{}, res); err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Config struct {
			DeclaredRules json.RawMessage `json:"declared_rules"`
		} `json:"config"`
		Classification struct {
			AppliedRules json.RawMessage `json:"applied_rules"`
		} `json:"classification"`
	}
	if err := json.Unmarshal(b.Bytes(), &raw); err != nil || raw.Config.DeclaredRules == nil || raw.Classification.AppliedRules == nil {
		t.Fatalf("the emitted document lacks config.declared_rules or classification.applied_rules: %v\n%s", err, b.String())
	}
	d, err := parseDocument(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := os.ReadFile(filepath.Join(dir, ".depmag.json"))
	declared := []Rule{{"first_party", "corp.example/*"}, {"external", "absent.example/*"}}
	if d.Config == nil || d.Config.Digest != sha256Hex(cfg) || !reflect.DeepEqual(d.Config.DeclaredRules, declared) {
		t.Fatalf("config %+v", d.Config)
	}
	if rules, _ := parseConfigRules(cfg); !reflect.DeepEqual(rules, d.Config.DeclaredRules) {
		t.Fatalf("the runner reads the bytes as %v; depmag declared %v", rules, d.Config.DeclaredRules)
	}
	if !reflect.DeepEqual(d.AppliedRules, declared[:1]) {
		t.Fatalf("applied %v: declared and applied are told apart", d.AppliedRules)
	}
	if got := assertionStrings(d.Config.DeclaredRules); !reflect.DeepEqual(got, []string{"corp.example/* -> first_party", "absent.example/* -> external"}) {
		t.Fatalf("ownership_assertions %q", got)
	}
	for _, drop := range []func(map[string]any){
		func(m map[string]any) { delete(m["config"].(map[string]any), "declared_rules") },
		func(m map[string]any) { delete(m["classification"].(map[string]any), "applied_rules") },
		func(m map[string]any) { delete(m["effective_context"].(map[string]any), "tests") },
		func(m map[string]any) { m["effective_context"].(map[string]any)["new_input"] = "x" },
		func(m map[string]any) { delete(m, "ownership_complete") },
	} {
		if _, err := parseDocument(edit(t, b.Bytes(), drop)); err == nil {
			t.Fatal("a document missing a field the runner reads was accepted")
		}
	}
	// The same number of keys, one renamed: an unknown key in place of each
	// key the emitted document carries, in turn.
	var emitted map[string]map[string]any
	_ = json.Unmarshal(b.Bytes(), &emitted)
	for key := range emitted["effective_context"] {
		key := key
		renamed := edit(t, b.Bytes(), func(m map[string]any) {
			c := m["effective_context"].(map[string]any)
			c["new_input"] = c[key]
			delete(c, key)
		})
		if _, err := parseDocument(renamed); err == nil {
			t.Fatalf("a document with %s renamed to an unknown key was accepted", key)
		}
	}
	unconfigured, err := parseDocument(realDocs(t)["./cmd/t"])
	if err != nil || unconfigured.Config != nil {
		t.Fatalf("an unconfigured document: %v %+v", err, unconfigured)
	}
}

// extFiles is the ruled repository's tree at its pin: two modules in the
// ruling's groups, one module outside them sharing their path prefix, and
// one the ruling excludes.
func extFiles(h *harness) {
	h.writeCheckoutFile("ext", "go.mod", "module ex.com/ext\n\nreplace ex.com/ext/apis => ./apis\n\nreplace (\n\tex.com/ext/providers/p1 => ./providers/p1\n\tex.com/ext/apis-fork => ./forks/apis-fork\n)\n")
	h.writeCheckoutFile("ext", "apis/go.mod", "module ex.com/ext/apis\n")
	h.writeCheckoutFile("ext", "providers/p1/go.mod", "module ex.com/ext/providers/p1\n\ngo 1.26\n")
	h.writeCheckoutFile("ext", "forks/apis-fork/go.mod", "module ex.com/ext/apis-fork\n")
	h.writeCheckoutFile("ext", "e2e/go.mod", "module ex.com/ext-e2e\n")
}

func local(mod string) map[string]any {
	return map[string]any{"module": mod, "class": "local", "decided_by": "replace-local", "version": nil,
		"replace": map[string]any{"path": nil, "version": nil, "rel_dir": strings.TrimPrefix(mod, "ex.com/ext/"), "path_withheld": false}}
}

func TestReviewAppliesTheRulingWithinItsScope(t *testing.T) {
	h := newHarness(t)
	extFiles(h)
	h.answer(func(run dockerRun) Result {
		mods := []any{local("ex.com/ext/apis"), local("ex.com/ext/apis-fork"), local("ex.com/ext-e2e")}
		bounds := []string{"ex.com/ext-e2e", "ex.com/ext/apis", "ex.com/ext/apis-fork"}
		if strings.Join(run.patterns, " ") == "./..." {
			mods = append(mods, local("ex.com/ext/providers/p1"))
		}
		return ok(h.goodDoc(run, withField("modules", mods), withField("ownership_complete", false),
			withField("unresolved_local_boundaries", bounds)))
	})
	target := h.collect("ext-04", "none", "")
	aggs, err := h.s.aggregate([]string{"ext"}, "none", "", "")
	if err != nil {
		t.Fatal(err)
	}
	items, drafts, err := h.s.review()
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 1 || !reflect.DeepEqual(drafts[0].Modules, []string{"ex.com/ext/apis", "ex.com/ext/providers/p1"}) {
		t.Fatalf("drafts %+v: only the reached modules the ruling's groups declare, by exact path", drafts)
	}
	var item ReviewItem
	for _, it := range items {
		if it.Subject == "ext-04" {
			item = it
		}
	}
	needed := strings.Join(item.Needed, "\n")
	for _, want := range []string{"ex.com/ext/apis: covered by ruling ext-ruling", "ex.com/ext-e2e: no recorded ruling covers it",
		"ex.com/ext/apis-fork: no recorded ruling covers it"} {
		if !strings.Contains(needed, want) {
			t.Errorf("review lacks %q:\n%s", want, needed)
		}
	}
	cfg, _ := os.ReadFile(drafts[0].Config)
	rules, err := parseConfigRules(cfg)
	if err != nil || len(rules) != 2 || rules[0].Pattern != "ex.com/ext/apis" || strings.Contains(string(cfg), "*") {
		t.Fatalf("draft configuration %s: %v", cfg, err)
	}
	var ev Evidence
	b, _ := os.ReadFile(drafts[0].Evidence)
	_ = json.Unmarshal(b, &ev)
	if ev.Origin != "response" || !reflect.DeepEqual(ev.TriggeredBy, []string{target.ID, aggs[0].ID}) {
		t.Fatalf("draft evidence %+v", ev)
	}
	// The draft is not used until the owner archives it; archiving verifies
	// every cited line at the pin.
	rec, err := h.s.configure("ext", drafts[0].Config, drafts[0].Evidence)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.Verified) != 4 || rec.Origin != "response" {
		t.Fatalf("archived record %+v", rec)
	}
}

func TestReviewStopsWhenTheRulingsCountDiffers(t *testing.T) {
	h := newHarness(t)
	extFiles(h)
	delete(h.fake.files["ext"], "providers/p1/go.mod")
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withField("modules", []any{local("ex.com/ext/apis")}), withField("ownership_complete", false)))
	})
	h.collect("ext-04", "none", "")
	if _, _, err := h.s.review(); err == nil || !strings.Contains(err.Error(), "stop and report") {
		t.Fatalf("error %v", err)
	}
}

func TestReviewOfAFailedAttempt(t *testing.T) {
	h := newHarness(t)
	h.answer(func(dockerRun) Result { return Result{Exit: 2, Stderr: []byte("boom")} })
	h.collect("alpha-01", "none", "")
	items, drafts, err := h.s.review()
	if err != nil || len(drafts) != 0 {
		t.Fatal(err, drafts)
	}
	if items[0].Subject != "alpha-01" || !strings.Contains(items[0].Needed[0], "no document") {
		t.Fatalf("review %+v", items[0])
	}
}

// TestConfigureRefuses: each machine check of an evidence file, alone.
func TestConfigureRefuses(t *testing.T) {
	good := `{"ownership":{"first_party":["ex.com/ext/apis"]}}`
	line := PinnedRef{"go.mod", 3, "replace ex.com/ext/apis => ./apis"}
	base := func() Evidence {
		return Evidence{Repository: "ext", Origin: "planned", Authority: "owner decision",
			Assertions: []AssertionEvidence{{"first_party", "ex.com/ext/apis", []PinnedRef{line}}}}
	}
	for _, c := range []struct {
		name string
		cfg  string
		ev   func(e *Evidence)
		want string
	}{
		{"unknown key", `{"ownership":{"first_party":[]},"extra":1}`, func(*Evidence) {}, "not an ownership configuration"},
		{"duplicate pattern", `{"ownership":{"first_party":["a"],"external":["a"]}}`, func(*Evidence) {}, "declared twice"},
		{"rule without evidence", good, func(e *Evidence) { e.Assertions = nil }, "has no evidence"},
		{"empty evidence", good, func(e *Evidence) { e.Assertions[0].Evidence = nil }, "has no evidence"},
		{"evidence for an undeclared rule", good, func(e *Evidence) {
			e.Assertions = append(e.Assertions, AssertionEvidence{"external", "ex.com/x", []PinnedRef{line}})
		}, "does not declare"},
		{"line not at the pin", good, func(e *Evidence) { e.Assertions[0].Evidence[0].Text = "replace ex.com/ext/apis => ./elsewhere" }, "not"},
		{"file not at the pin", good, func(e *Evidence) { e.Assertions[0].Evidence[0].Path = "nope.mod" }, "git show"},
		{"line out of range", good, func(e *Evidence) { e.Assertions[0].Evidence[0].Line = 99 }, "has no line"},
		{"response without its trigger", good, func(e *Evidence) { e.Origin = "response" }, "names the attempts"},
		{"trigger not in the store", good, func(e *Evidence) { e.Origin, e.TriggeredBy = "response", []string{"ext-04/009"} }, "not in the store"},
		{"trigger of another repository", good, func(e *Evidence) { e.Origin, e.TriggeredBy = "response", []string{"alpha-01/001"} }, "not an attempt of ext"},
		{"traversal trigger", good, func(e *Evidence) { e.Origin, e.TriggeredBy = "response", []string{"ext/../alpha-01/001"} }, "not an attempt of ext"},
		{"double wildcard", `{"ownership":{"first_party":["a/*/*"]}}`, func(*Evidence) {}, "not an exact module path"},
		{"empty pattern", `{"ownership":{"first_party":[""]}}`, func(*Evidence) {}, "not an exact module path"},
		{"infix wildcard", `{"ownership":{"first_party":["a/*/b"]}}`, func(*Evidence) {}, "not an exact module path"},
		{"no authority", good, func(e *Evidence) { e.Authority = " " }, "authority"},
		{"other origin", good, func(e *Evidence) { e.Origin = "anticipated" }, "neither planned nor response"},
		{"other repository", good, func(e *Evidence) { e.Repository = "alpha" }, "is for"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.writeCheckoutFile("ext", "go.mod", "module ex.com/ext\n\nreplace ex.com/ext/apis => ./apis\n")
			// alpha-01/001 exists, so only the trigger's own checks refuse it.
			h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
			h.collect("alpha-01", "none", "")
			e := base()
			c.ev(&e)
			dir := t.TempDir()
			cf, ef := filepath.Join(dir, "c.json"), filepath.Join(dir, "e.json")
			eb, _ := json.Marshal(e)
			_ = os.WriteFile(cf, []byte(c.cfg), 0o644)
			_ = os.WriteFile(ef, eb, 0o644)
			_, err := h.s.configure("ext", cf, ef)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %v, want %q", err, c.want)
			}
			if entries, _ := os.ReadDir(h.s.Store.path("configs")); len(entries) != 0 {
				t.Fatal("a refused configuration was archived")
			}
		})
	}
}

func TestPackRefusesItsOwnStore(t *testing.T) {
	store := t.TempDir()
	for _, out := range []string{filepath.Join(store, "x.tar.gz"), filepath.Join(store, "..x.tar.gz"), store} {
		var o, e bytes.Buffer
		if code := pack(store, out, &o, &e); code != exitUsage {
			t.Fatalf("%s: exit %d", out, code)
		}
	}
}

func TestManifestValidation(t *testing.T) {
	if _, err := loadManifest(manifestJSON); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(m *Manifest){
		"image by tag":            func(m *Manifest) { m.Image = "golang:1.27.1" },
		"short pin":               func(m *Manifest) { m.Repositories[0].Pin = "abc" },
		"modfile set":             func(m *Manifest) { m.Repositories[0].Context.ModFile = []byte(`{"digest":"x"}`) },
		"aggregate and exception": func(m *Manifest) { m.Repositories[0].AggregateException = "x" },
		"no aggregate":            func(m *Manifest) { m.Repositories[0].Aggregate = nil },
		"duplicate row":           func(m *Manifest) { m.Targets = append(m.Targets, m.Targets[0]) },
		"outside the root":        func(m *Manifest) { m.Targets[5].Workdir = "." },
		"unknown repository":      func(m *Manifest) { m.Targets[0].Repository = "nope" },
	} {
		m := testManifest()
		mut(m)
		b, _ := json.Marshal(m)
		if _, err := loadManifest(b); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestReviewNeedsTheReplaceLine(t *testing.T) {
	h := newHarness(t)
	extFiles(h)
	h.writeCheckoutFile("ext", "go.mod", "module ex.com/ext\n\nreplace ex.com/ext/apis => ./apis\n")
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withField("modules", []any{local("ex.com/ext/apis")}), withField("ownership_complete", false)))
	})
	h.collect("ext-04", "none", "")
	if _, _, err := h.s.review(); err == nil || !strings.Contains(err.Error(), "has no replace") {
		t.Fatalf("error %v", err)
	}
}
