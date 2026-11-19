package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/report"
)

// tmpRoot is a directory for the whole package's tests: binaries built once.
var tmpRoot string

func TestMain(m *testing.M) {
	if os.Getenv(fakeDockerEnv) != "" {
		os.Exit(fakeDocker())
	}
	dir, err := os.MkdirTemp(os.Getenv("GOTMPDIR"), "corpusownership-test-")
	if err != nil {
		panic(err)
	}
	tmpRoot = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

var (
	scopecheckOnce sync.Once
	scopecheckPath string
	scopecheckErr  error
)

// builtScopecheck is the real internal/scopecheck, built and run as a
// binary, as ADR-0005's implementation notes document it.
func builtScopecheck(t *testing.T) string {
	t.Helper()
	scopecheckOnce.Do(func() {
		root, _ := filepath.Abs("../..")
		scopecheckPath = filepath.Join(tmpRoot, "scopecheck")
		r := gotool.NewRunner(root, false)
		cmd := exec.Command(r.Bin, "build", "-o", scopecheckPath, "./internal/scopecheck")
		cmd.Dir, cmd.Env = root, r.Environ
		if out, err := cmd.CombinedOutput(); err != nil {
			scopecheckErr = err
			scopecheckPath = string(out)
		}
	})
	if scopecheckErr != nil {
		t.Fatalf("building scopecheck: %v\n%s", scopecheckErr, scopecheckPath)
	}
	return scopecheckPath
}

var (
	docsOnce sync.Once
	docs     map[string][]byte
	docsErr  error
)

// realDocs are surface documents depmag writes for scopecheck's scoping
// fixture, produced as `depmag surface --json` produces them.
func realDocs(t *testing.T) map[string][]byte {
	t.Helper()
	docsOnce.Do(func() {
		docs = map[string][]byte{}
		dir, _ := filepath.Abs("../scopecheck/testdata/scoping")
		for _, p := range []string{"./cmd/t", "./cmd/u", "./..."} {
			res, err := collect.Collect(collect.Options{Dir: dir, Patterns: []string{p}})
			if err != nil {
				docsErr = err
				return
			}
			var b bytes.Buffer
			if err := report.SurfaceJSON(&b, report.Producer{}, res); err != nil {
				docsErr = err
				return
			}
			docs[p] = b.Bytes()
		}
	})
	if docsErr != nil {
		t.Fatal(docsErr)
	}
	return docs
}

func edit(t *testing.T, b []byte, fn func(map[string]any)) []byte {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	fn(d)
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// scopingHarness registers the scoping fixture as a two-target repository
// whose registered values are the ones its documents carry.
func scopingManifest(t *testing.T) *Manifest {
	t.Helper()
	ds := realDocs(t)
	var env struct {
		Context           Context  `json:"effective_context"`
		FirstPartyModules []string `json:"first_party_modules"`
	}
	if err := json.Unmarshal(ds["./..."], &env); err != nil {
		t.Fatal(err)
	}
	m := &Manifest{ManifestVersion: 1, Image: "golang@sha256:" + strings.Repeat("8", 64), Platform: "linux/amd64",
		ContainerEnv: testManifest().ContainerEnv,
		Repositories: []Repository{{Name: "scoping", Pin: pinAlpha, Class: "B", RegistrationSection: "o/scoping", Context: env.Context,
			Aggregate: &Aggregate{Workdir: ".", Patterns: []string{"./..."}, CoverageEvidence: CoverageEvidence{"c.tar.gz", strings.Repeat("a", 64)}}}},
		Targets: []Target{
			{Row: 1, Repository: "scoping", Workdir: ".", Pattern: "./cmd/t", FirstPartyModules: env.FirstPartyModules, GoMod: []string{"go.mod"}},
			{Row: 2, Repository: "scoping", Workdir: ".", Pattern: "./cmd/u", FirstPartyModules: env.FirstPartyModules, GoMod: []string{"go.mod"}},
		}}
	return m
}

func scopingHarness(t *testing.T, aggregate []byte) *harness {
	t.Helper()
	ds := realDocs(t)
	h := newHarnessWith(t, scopingManifest(t))
	if aggregate == nil {
		aggregate = ds["./..."]
	}
	h.answer(func(run dockerRun) Result {
		if strings.Join(run.patterns, " ") == "./..." {
			return ok(aggregate)
		}
		return ok(ds[run.patterns[0]])
	})
	bin := builtScopecheck(t)
	h.fake.real[bin] = true
	h.s.Scopecheck = ToolIdentity{Path: bin}
	for _, id := range []string{"scoping-01", "scoping-02"} {
		h.collect(id, "none", "")
		wantStatus(t, h.admit(id), statusEligible, "")
	}
	if _, err := h.s.aggregate([]string{"scoping"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	return h
}

func compareOne(t *testing.T, h *harness, id string) Comparison {
	t.Helper()
	c, err := h.s.compareTarget(h.admit(id))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// TestScopecheckStatusesPropagate runs the real binary on real documents:
// each of its four statuses reaches the record as itself, and a refusal is
// never read as unchanged.
func TestScopecheckStatusesPropagate(t *testing.T) {
	ds := realDocs(t)
	for _, c := range []struct {
		name, target string
		aggregate    []byte
		exit         int
		outcome      string
	}{
		{"unchanged", "scoping-02", nil, 0, "unchanged"},
		{"changed", "scoping-01", nil, 1, "changed"},
		{"unscored", "scoping-01", edit(t, ds["./..."], func(d map[string]any) { d["ownership_complete"] = false }), 3, "unscored"},
		{"refused", "scoping-01", edit(t, ds["./..."], func(d map[string]any) {
			row := d["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)
			pk := row["reachable_packages"].([]any)
			row["reachable_packages"] = append(pk, pk[0])
		}), 2, "refused: "},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := scopingHarness(t, c.aggregate)
			got := compareOne(t, h, c.target)
			if got.Exit == nil || *got.Exit != c.exit || !strings.HasPrefix(got.Outcome, c.outcome) {
				t.Fatalf("comparison %+v", got)
			}
			if c.exit == 2 && (got.Outcome == "unchanged" || !strings.Contains(got.Outcome, "twice")) {
				t.Fatalf("a refusal recorded as %q", got.Outcome)
			}
			for _, f := range []string{"stdout", "stderr", "exit", "comparison.json"} {
				if _, err := os.Stat(filepath.Join(got.Record, f)); err != nil {
					t.Fatal(err)
				}
			}
			b, _ := os.ReadFile(filepath.Join(got.Record, "exit"))
			if strings.TrimSpace(string(b)) != map[int]string{0: "0", 1: "1", 2: "2", 3: "3"}[c.exit] {
				t.Fatalf("archived exit %q", b)
			}
			if c.exit == 3 && got.Ratio != "N/A: aggregate ownership incomplete; excluded from the ratio denominator" {
				t.Fatalf("ratio %q beside an incomplete aggregate", got.Ratio)
			}
		})
	}
}

// TestScopecheckOutputIsPreserved: warnings are kept, and an exit status
// whose output does not say the same verdict is a checker failure, not a
// verdict.
func TestScopecheckOutputIsPreserved(t *testing.T) {
	for _, c := range []struct {
		name    string
		res     Result
		outcome string
	}{
		{"warning kept", Result{Stdout: []byte("verdict\tunchanged\n"),
			Stderr: []byte("scopecheck: warning: the documents' toolchains differ\n")}, "unchanged"},
		{"verdict disagrees with exit", Result{Exit: 0, Stdout: []byte("verdict\tchanged\n")}, "checker_failure"},
		{"exit 2 with output", Result{Exit: 2, Stdout: []byte("verdict\tunchanged\n"), Stderr: []byte("scopecheck: write error\n")}, "checker_failure"},
		{"unknown exit", Result{Exit: 4}, "checker_failure"},
		{"exit 2 without scopecheck's diagnostic", Result{Exit: 2, Stderr: []byte("fatal error: out of memory\n")}, "checker_failure"},
		{"exit 2 with a warning, then a write error", Result{Exit: 2, Stderr: []byte("scopecheck: warning: x\nscopecheck: write /dev/stdout: no space left on device\n")}, "checker_failure"},
		{"exit 2 with a diagnostic, then an abort", Result{Exit: 2, Stderr: []byte("scopecheck: target document: x\nfatal error: y\n")}, "checker_failure"},
		{"exit 2 with a foreign line, then a diagnostic", Result{Exit: 2, Stderr: []byte("fatal error: x\nscopecheck: target document: y\n")}, "checker_failure"},
		{"exit 2 with only a warning", Result{Exit: 2, Stderr: []byte("scopecheck: warning: the documents' toolchains differ\n")}, "checker_failure"},
		{"exit 3 with a diagnostic", Result{Exit: 3, Stderr: []byte("scopecheck: x\n")}, "checker_failure"},
		{"exit 2 after a warning, then an abort", Result{Exit: 2, Stderr: []byte("scopecheck: warning: x\nfatal error: runtime: out of memory\n")}, "checker_failure"},
		{"exit 2 from a panic", Result{Exit: 2, Stderr: []byte("panic: runtime error\n")}, "checker_failure"},
		{"not started", Result{Exit: -1, StartError: "no such file"}, "checker_failure"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
			h.fake.other = func([]string) Result { return c.res }
			h.s.Scopecheck = ToolIdentity{Path: "scopecheck-fake"}
			h.collect("alpha-01", "none", "")
			if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
				t.Fatal(err)
			}
			got := compareOne(t, h, "alpha-01")
			if !strings.HasPrefix(got.Outcome, c.outcome) {
				t.Fatalf("outcome %q, want %s", got.Outcome, c.outcome)
			}
			if c.name == "warning kept" && len(got.Warnings) != 1 {
				t.Fatalf("warnings %q", got.Warnings)
			}
			b, _ := os.ReadFile(filepath.Join(got.Record, "stderr"))
			if string(b) != string(c.res.Stderr) {
				t.Fatalf("stderr %q", b)
			}
		})
	}
}

func TestCacheGapClassification(t *testing.T) {
	for _, c := range []struct {
		name   string
		exit   int
		stderr string
		acq    string
		mods   []string
	}{
		{"diagnosed, module named", 2, "depmag: go: corp.example/a@v1.2.0: module lookup disabled by GOPROXY=off\n", "cache_gap", []string{"corp.example/a@v1.2.0"}},
		{"diagnosed, module unnamed", 2, "go: module lookup disabled by GOPROXY=off\n", "cache_gap", nil},
		{"two modules", 2, "x@v1.0.0: module lookup disabled by GOPROXY=off\ny/z@v0.1.0-pre: module lookup disabled by GOPROXY=off\nx@v1.0.0: module lookup disabled by GOPROXY=off\n", "cache_gap", []string{"x@v1.0.0", "y/z@v0.1.0-pre"}},
		{"nonzero exit alone", 2, "depmag: build constraints exclude all Go files\n", "execution_failure", nil},
		{"missing go.sum entry is not a cache gap", 2, "missing go.sum entry for module providing package x\n", "execution_failure", nil},
		{"depmag's own offline hint alone", 2, "the module cache or toolchain this project needs is not present locally.\n", "execution_failure", nil},
		{"container failure", 125, "x@v1.0.0: module lookup disabled by GOPROXY=off\n", "execution_failure", nil},
		{"success", 0, "", "ok", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			acq, mods := classifyFailure(c.exit, []byte(c.stderr))
			if acq != c.acq || !reflect.DeepEqual(mods, c.mods) {
				t.Fatalf("%s %q, want %s %q", acq, mods, c.acq, c.mods)
			}
		})
	}
}

// TestAggregateFailuresLeaveTargetsAlone: a diagnosed cache gap and a
// non-cache execution error in the aggregate change no target's admission,
// make no network access, and leave the comparison unavailable rather than
// scored.
func TestAggregateFailuresLeaveTargetsAlone(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result {
		if strings.Join(run.patterns, " ") == "./..." {
			return Result{Exit: 2, Stderr: []byte("depmag: go: corp.example/x@v1.0.0: module lookup disabled by GOPROXY=off\n")}
		}
		return ok(h.goodDoc(run))
	})
	h.collect("alpha-01", "none", "")
	h.collect("alpha-02", "none", "")
	before := []Admission{h.admit("alpha-01"), h.admit("alpha-02")}

	as, err := h.s.aggregate([]string{"alpha"}, "none", "", "")
	if err != nil {
		t.Fatal(err)
	}
	gap := as[0]
	if gap.Acquisition != "cache_gap" || !reflect.DeepEqual(gap.CacheGapModules, []string{"corp.example/x@v1.0.0"}) {
		t.Fatalf("aggregate attempt %+v", gap)
	}
	if b, _ := os.ReadFile(filepath.Join(h.s.Store.attemptDir(gap), "command.json")); !strings.Contains(string(b), "--network") {
		t.Fatal("the exact command is not archived")
	}
	after := []Admission{h.admit("alpha-01"), h.admit("alpha-02")}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("a cache gap changed admission:\n%+v\n%+v", before, after)
	}
	c := compareOne(t, h, "alpha-01")
	if c.Exit != nil || !strings.HasPrefix(c.Outcome, "unavailable: cache gap") || !strings.HasPrefix(c.Ratio, "unavailable") {
		t.Fatalf("comparison %+v", c)
	}

	// A rerun refers to the failed attempt and to the owner's acquisition
	// evidence; without that evidence it is refused.
	if _, err := h.s.aggregate([]string{"alpha"}, "none", "retry", ""); err == nil || !strings.Contains(err.Error(), "-acquisition-evidence") {
		t.Fatalf("a rerun after a cache gap without evidence: %v", err)
	}
	ev := filepath.Join(t.TempDir(), "acq.txt")
	_ = os.WriteFile(ev, []byte("owner primed corp.example/x@v1.0.0 on 2026-10-20"), 0o644)
	h.answer(func(run dockerRun) Result {
		if strings.Join(run.patterns, " ") == "./..." {
			return Result{Exit: 2, Stderr: []byte("depmag: internal error: unexpected package record\n")}
		}
		return ok(h.goodDoc(run))
	})
	as, err = h.s.aggregate([]string{"alpha"}, "none", "after owner priming", ev)
	if err != nil {
		t.Fatal(err)
	}
	failed := as[0]
	if failed.Acquisition != "execution_failure" || !reflect.DeepEqual(failed.Previous, []string{gap.ID}) || failed.AcquisitionEvidence == "" {
		t.Fatalf("aggregate rerun %+v", failed)
	}
	if again := []Admission{h.admit("alpha-01"), h.admit("alpha-02")}; !reflect.DeepEqual(before, again) {
		t.Fatal("an aggregate execution error changed admission")
	}
	c = compareOne(t, h, "alpha-01")
	if !strings.HasPrefix(c.Outcome, "unavailable: execution failure requiring inspection") {
		t.Fatalf("comparison %+v", c)
	}
	for _, argv := range h.fake.argv {
		a := strings.Join(argv, " ")
		switch {
		case argv[0] == "git":
			if strings.Contains(a, "fetch") || strings.Contains(a, "pull") {
				t.Fatalf("network git command %s", a)
			}
		case argv[0] == "docker" && argv[1] == "run":
			if !strings.Contains(a, "--network none") || !strings.Contains(a, "-e GOPROXY=off") || strings.Contains(a, "allow-download") {
				t.Fatalf("docker run with network or downloads: %s", a)
			}
		case argv[0] == "docker":
		default:
			t.Fatalf("unexpected command %s", a)
		}
	}
}

func TestAggregateDiagnosticStates(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result {
		if strings.Join(run.patterns, " ") == "./..." && strings.Contains(strings.Join(run.argv, " "), "/src/alpha:ro") {
			return ok(h.goodDoc(run, withField("first_party_modules", []string{"ex.com/other"})))
		}
		return ok(h.goodDoc(run))
	})
	for _, id := range []string{"alpha-01", "lib-05", "certm-06"} {
		h.collect(id, "none", "")
		wantStatus(t, h.admit(id), statusEligible, "")
	}
	if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	if c := compareOne(t, h, "alpha-01"); !strings.Contains(c.Outcome, "not this repository's registered aggregate") {
		t.Fatalf("an aggregate of other modules: %+v", c)
	}
	if c := compareOne(t, h, "lib-05"); c.Outcome != "not_applicable" {
		t.Fatalf("class C: %+v", c)
	}
	if c := compareOne(t, h, "certm-06"); !strings.HasPrefix(c.Outcome, "undefined: §14.5 exception") {
		t.Fatalf("exception: %+v", c)
	}
	if _, err := h.s.aggregate([]string{"certm"}, "none", "", ""); err == nil {
		t.Fatal("an aggregate was run for the exception")
	}
	if c := compareOne(t, h, "alpha-02"); !strings.HasPrefix(c.Outcome, "not_compared") {
		t.Fatalf("a target without an attempt: %+v", c)
	}
}

// TestAggregatePairsByConfiguration: an aggregate is reused only under the
// configuration its target ran with; otherwise the appropriate one is
// obtained, never borrowed.
func TestAggregatePairsByConfiguration(t *testing.T) {
	h := newHarness(t)
	sum := h.archive(`{"ownership":{}}`, nil, "planned", nil)
	h.answer(func(run dockerRun) Result {
		if run.config {
			return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "explicit"}}, []Rule{})))
		}
		return ok(h.goodDoc(run))
	})
	h.collect("ext-04", sum, "")
	if _, err := h.s.aggregate([]string{"ext"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	c := compareOne(t, h, "ext-04")
	if !strings.HasPrefix(c.Outcome, "unavailable: no aggregate attempt under this configuration") {
		t.Fatalf("comparison %+v", c)
	}
}

// TestAggregateEvidenceChecks: an aggregate document is used only when its
// own run's checkout and configuration evidence hold.
func TestAggregateEvidenceChecks(t *testing.T) {
	t.Run("configuration the run did not use", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result {
			if strings.Join(run.patterns, " ") == "./..." {
				return ok(h.goodDoc(run, withConfig(strings.Repeat("e", 64), []ConfigSource{{Kind: "module", Owner: "ex.com/alpha"}}, []Rule{})))
			}
			return ok(h.goodDoc(run))
		})
		h.collect("alpha-01", "none", "")
		if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
			t.Fatal(err)
		}
		if c := compareOne(t, h, "alpha-01"); !strings.HasPrefix(c.Outcome, "unavailable: fail") {
			t.Fatalf("comparison %+v", c)
		}
	})
	t.Run("checkout dirty after the aggregate", func(t *testing.T) {
		h := newHarness(t)
		h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
		h.collect("alpha-01", "none", "")
		h.fake.statusAfter = map[string]string{"alpha": "?? x\n"}
		h.fake.dirtyFrom = map[string]int{"alpha": 4}
		if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
			t.Fatal(err)
		}
		h.fake.statusAfter = nil
		if c := compareOne(t, h, "alpha-01"); !strings.HasPrefix(c.Outcome, "unavailable: the checkout") {
			t.Fatalf("comparison %+v", c)
		}
	})
}

// TestAggregateFromAnotherProducer: an aggregate made by another depmag, or
// planned from another manifest, is not paired with the target.
func TestAggregateFromAnotherProducer(t *testing.T) {
	for name, mut := range map[string]func(h *harness){
		"another depmag":   func(h *harness) { h.s.Depmag.Revision = strings.Repeat("f", 40) },
		"another manifest": func(h *harness) { h.s.ManifestSHA256 = strings.Repeat("0", 64) },
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
			h.collect("alpha-01", "none", "")
			saved := *h.s
			mut(h)
			if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
				t.Fatal(err)
			}
			*h.s = saved
			if c := compareOne(t, h, "alpha-01"); !strings.HasPrefix(c.Outcome, "unavailable: the aggregate was not produced") {
				t.Fatalf("comparison %+v", c)
			}
		})
	}
}
