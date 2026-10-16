package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Tests of single clauses inside gates, each of which a whole-gate test
// would not notice if it alone were removed.

// TestRenderTarget states §9.4's rendering with expected values written out,
// not computed by the code under test.
func TestRenderTarget(t *testing.T) {
	for _, c := range []struct {
		workdir, root string
		patterns      []string
		want          []string
	}{
		{"cmd/controller", "cmd/controller", []string{"."}, []string{"."}},
		{".", ".", []string{"./server"}, []string{"./server"}},
		{".", ".", []string{"./server/...", "./etcdctl/...", "./etcdutl/...", "./server/..."},
			[]string{"./etcdctl/...", "./etcdutl/...", "./server/..."}},
		{".", ".", []string{"./cmd/rook"}, []string{"./cmd/rook"}},
		{"sub", ".", []string{"./cmd/a"}, []string{"./sub/cmd/a"}},
	} {
		got, err := renderTarget(c.workdir, c.root, c.patterns)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("renderTarget(%q, %q, %q) = %q, %v; want %q", c.workdir, c.root, c.patterns, got, err, c.want)
		}
	}
	if _, err := renderTarget(".", "cmd/c", []string{"."}); err == nil {
		t.Error("a pattern outside the analysis root was rendered")
	}
}

// TestExternalPackagesAreDistinct: §8.4's count is distinct packages over
// the rows, not their sum.
func TestExternalPackagesAreDistinct(t *testing.T) {
	d := &Document{Ownerless: 2, Roots: []DocRoot{
		{Root: "a", ReachablePackages: []string{"p", "q"}},
		{Root: "b", ReachablePackages: []string{"q", "r"}},
	}}
	if n := d.externalPackages(); n != 5 {
		t.Fatalf("external packages %d, want 3 distinct + 2 ownerless", n)
	}
}

func TestExclusionChecks(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run, withField("ownership_complete", false))) })
	first := h.collect("alpha-01", "none", "")
	h.collect("alpha-01", "none", "second")
	good := Exclusion{Target: "alpha-01", Attempt: "alpha-01/002", Reason: "r", Owner: "o", Date: "d"}
	for name, c := range map[string]struct {
		mut  func(e *Exclusion)
		want string
	}{
		"stale attempt":  {func(e *Exclusion) { e.Attempt = first.ID }, "the latest is"},
		"no reason":      {func(e *Exclusion) { e.Reason = "" }, "lacks"},
		"no owner":       {func(e *Exclusion) { e.Owner = "" }, "lacks"},
		"no date":        {func(e *Exclusion) { e.Date = "" }, "lacks"},
		"unknown target": {func(e *Exclusion) { e.Target = "nope-99" }, "unknown target"},
	} {
		e := good
		c.mut(&e)
		f := filepath.Join(t.TempDir(), "ex.json")
		b, _ := json.Marshal([]Exclusion{e})
		_ = os.WriteFile(f, b, 0o644)
		ads := []Admission{h.admit("alpha-01")}
		if err := applyExclusions(ads, f); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", name, err, c.want)
		}
	}
}

// TestEveryEarlierAttemptIsListed: a third attempt refers to both earlier
// ones, not only the last.
func TestEveryEarlierAttemptIsListed(t *testing.T) {
	h := newHarness(t)
	h.answer(func(dockerRun) Result { return Result{Exit: 2} })
	a := h.collect("alpha-01", "none", "")
	b := h.collect("alpha-01", "none", "again")
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	c := h.collect("alpha-01", "none", "third")
	if !reflect.DeepEqual(c.Previous, []string{a.ID, b.ID}) {
		t.Fatalf("previous %v", c.Previous)
	}
	if ad := h.admit("alpha-01"); !reflect.DeepEqual(ad.Earlier, []string{a.ID, b.ID}) {
		t.Fatalf("earlier %v", ad.Earlier)
	}
}

func TestContainerStartFailuresAreNotCacheGaps(t *testing.T) {
	for _, exit := range []int{-1, 125, 126, 127} {
		if acq, _ := classifyFailure(exit, []byte("x@v1.0.0: module lookup disabled by GOPROXY=off")); acq != "execution_failure" {
			t.Errorf("exit %d: %s", exit, acq)
		}
	}
}

func TestCopyExitStatusMustAgree(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	inner := h.fake.respond
	h.fake.respond = func(run dockerRun) Result {
		r := inner(run)
		_ = os.WriteFile(filepath.Join(run.outDir, "depmag-exit"), []byte("2\n"), 0o644)
		return r
	}
	at := h.collect("rook-03", "none", "")
	if at.Copy == nil || at.Copy.OK {
		t.Fatalf("copy %+v", at.Copy)
	}
}

func TestAggregateClauses(t *testing.T) {
	for _, c := range []struct {
		name, repo, target string
		opt                func(map[string]any)
		breakCopy          bool
		want               string
	}{
		{"another target", "alpha", "alpha-01", withField("target", []string{"./cmd"}), false, "not this repository's registered aggregate"},
		{"another context", "alpha", "alpha-01", withContext("tags", []string{"x"}), false, "not this repository's registered aggregate"},
		{"copy not verified", "rook", "rook-03", nil, true, "unavailable: the checkout or the disposable copy"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.answer(func(run dockerRun) Result {
				if strings.Join(run.patterns, " ") == "./..." && c.opt != nil {
					return ok(h.goodDoc(run, c.opt))
				}
				return ok(h.goodDoc(run))
			})
			h.collect(c.target, "none", "")
			if c.breakCopy {
				inner := h.fake.respond
				h.fake.respond = func(run dockerRun) Result {
					r := inner(run)
					_ = os.Remove(filepath.Join(run.outDir, "integrity-after.sha256"))
					return r
				}
			}
			if _, err := h.s.aggregate([]string{c.repo}, "none", "", ""); err != nil {
				t.Fatal(err)
			}
			if got := compareOne(t, h, c.target); !strings.Contains(got.Outcome, c.want) {
				t.Fatalf("comparison %+v", got)
			}
		})
	}
}

// TestAggregateWithDiscoveredConfiguration: an aggregate whose run found a
// committed configuration, reported correctly, is usable.
func TestAggregateWithDiscoveredConfiguration(t *testing.T) {
	h := newHarness(t)
	body := `{"ownership":{"first_party":["ex.com/alpha/lib"]}}`
	sum := sha256Hex([]byte(body))
	h.writeCheckoutFile("alpha", ".depmag.json", body)
	h.fake.other = func([]string) Result { return Result{Stdout: []byte("verdict\tunchanged\n")} }
	h.s.Scopecheck = ToolIdentity{Path: "scopecheck-fake"}
	h.answer(func(run dockerRun) Result {
		return ok(h.goodDoc(run, withConfig(sum, []ConfigSource{{Kind: "module", Owner: "ex.com/alpha"}}, []Rule{{"first_party", "ex.com/alpha/lib"}})))
	})
	h.collect("alpha-01", "none", "")
	if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	if c := compareOne(t, h, "alpha-01"); c.Outcome != "unchanged" {
		t.Fatalf("comparison %+v", c)
	}
}

func TestRatio(t *testing.T) {
	yes, no := true, false
	n := func(i int) *int { return &i }
	for _, c := range []struct {
		target int
		a      AggregateStatus
		want   string
	}{
		{4, AggregateStatus{OwnershipComplete: &yes, ExternalPackages: n(10)}, "10/4"},
		{4, AggregateStatus{OwnershipComplete: &no, ExternalPackages: n(10)}, "N/A: aggregate ownership incomplete"},
		{4, AggregateStatus{OwnershipComplete: &yes, ExternalPackages: n(0)}, "N/A: aggregate has zero"},
		{0, AggregateStatus{OwnershipComplete: &yes, ExternalPackages: n(10)}, "N/A: target has zero"},
	} {
		if got := ratio(c.target, c.a); !strings.HasPrefix(got, c.want) {
			t.Errorf("ratio(%d, ...) = %q, want %q", c.target, got, c.want)
		}
	}
	h := newHarness(t)
	h.fake.other = func([]string) Result { return Result{Stdout: []byte("verdict\tunchanged\n")} }
	h.s.Scopecheck = ToolIdentity{Path: "scopecheck-fake"}
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	h.collect("rook-03", "none", "")
	if _, err := h.s.aggregate([]string{"rook"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	if c := compareOne(t, h, "rook-03"); !strings.HasPrefix(c.Ratio, "not reported") {
		t.Fatalf("a single-target repository's ratio: %q", c.Ratio)
	}
}

func TestEmptyAssertionsAreAList(t *testing.T) {
	b, _ := json.Marshal(assertionStrings(nil))
	if string(b) != "[]" {
		t.Fatalf("ownership_assertions for no rules encodes as %s", b)
	}
}
