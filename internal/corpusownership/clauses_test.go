package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/ownership"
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
}

func TestEmptyAssertionsAreAList(t *testing.T) {
	b, _ := json.Marshal(assertionStrings(nil))
	if string(b) != "[]" {
		t.Fatalf("ownership_assertions for no rules encodes as %s", b)
	}
}

// TestAnalysisRootOfAWorkspace: with a workspace in effect the analysis
// root is the go.work directory, the repository root, whatever module owns
// the target; etcd's rows render as written here.
func TestAnalysisRootOfAWorkspace(t *testing.T) {
	ws := baseContext()
	ws.Workspace = []string{"go.etcd.io/etcd/server/v3", "go.etcd.io/etcd/v3"}
	got, err := expectedTarget(Target{Workdir: ".", Pattern: "./server", GoMod: []string{"server/go.mod"}}, Repository{Context: ws})
	if err != nil || !reflect.DeepEqual(got, []string{"./server"}) {
		t.Fatalf("etcd ./server renders %q, %v", got, err)
	}
	// Without a workspace the analysis root is server/'s module root.
	got, err = expectedTarget(Target{Workdir: ".", Pattern: "./server", GoMod: []string{"server/go.mod"}}, Repository{Context: baseContext()})
	if err != nil || !reflect.DeepEqual(got, []string{"."}) {
		t.Fatalf("without a workspace ./server renders %q, %v", got, err)
	}
}

func TestEmptyToolIdentityIsRefused(t *testing.T) {
	h := newHarness(t)
	h.s.Depmag.SHA256 = ""
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	h.collect("alpha-01", "none", "")
	if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, h.admit("alpha-01"), statusEvidence, "G2")
	h.s.Depmag.SHA256 = strings.Repeat("d", 64)
	h.collect("alpha-01", "none", "rerun with an identified depmag")
	if c := compareOne(t, h, "alpha-01"); !strings.HasPrefix(c.Outcome, "unavailable: the aggregate was not produced") {
		t.Fatalf("comparison %+v", c)
	}
}

// TestCopyInvocation pins Rook's wrapper invocation as TestContainerInvocation
// pins the plain one.
func TestCopyInvocation(t *testing.T) {
	h := newHarness(t)
	var got dockerRun
	h.answer(func(run dockerRun) Result { got = run; return ok(h.goodDoc(run)) })
	h.collect("rook-03", "none", "")
	if got.env["OUT"] != "/out" {
		t.Errorf("OUT=%q, want /out", got.env["OUT"])
	}
	a := strings.Join(got.argv, " ")
	for _, want := range []string{"--network none", "/checkouts/rook:/src/rook:ro", "-e INTEGRITY=go.mod go.work",
		"-w / " + h.m.Image + " /bin/bash -c", "corpusownership-copy /src/rook /work/rook . " + containerDepmag + " surface --json --tests=exclude ./cmd/rook"} {
		if !strings.Contains(a, want) {
			t.Errorf("argv lacks %q:\n%s", want, a)
		}
	}
}

func TestUnconfiguredAssertionsAreAnEmptyList(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	h.collect("alpha-01", "none", "")
	b, _ := json.Marshal(h.admit("alpha-01").Observation)
	if !strings.Contains(string(b), `"ownership_assertions":[]`) {
		t.Fatalf("observation %s", b)
	}
}

func TestNoAttemptIsAnExecutionFailure(t *testing.T) {
	h := newHarness(t)
	wantStatus(t, h.admit("alpha-01"), statusExecution, "G1")
}

func TestMissingAcquisitionEvidenceLeavesNoAttempt(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	if _, err := h.s.aggregate([]string{"alpha"}, "none", "", filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("a missing evidence file was accepted")
	}
	if n := len(h.s.Store.loadAttempts("aggregate", "alpha")); n != 0 {
		t.Fatalf("%d attempts left behind", n)
	}
}

// TestConfigurationParseMatchesDepmag asks depmag's own discovery about each
// document: the runner accepts the same ones, with the same rules.
func TestConfigurationParseMatchesDepmag(t *testing.T) {
	const list = `["a.example/x"]`
	for _, c := range []struct {
		body string
		ok   bool
	}{
		{`{}`, true},
		{`{"ownership":{}}`, true},
		{`{"ownership":{"first_party":[],"external":[]}}`, true},
		{" \t\r\n" + `{"ownership":{"external":["a.example/x"],"first_party":["b.example/*","c.example/y"]}}` + "\n", true},
		{`{"ownership":{"extern\u0061l":["a.example/\ud83d\ude00","a.example/\\ud800","a.example/\ufffd"]}}`, true},

		{``, false},
		{`{"ownership":{"first_party":` + list + `}} trailing`, false},
		{`{"ownership":{"first_party":` + list + `}} {}`, false},
		{`{"ownership":{"first_party":` + list + `}}` + "\u00a0", false},
		{"\ufeff{}", false},
		{`{"ownership":{"external":["a.example/` + "\xff" + `"]}}`, false},
		{`{"ownership":{"external":["a.example/\ud800"]}}`, false},
		{`{"ownership":{"external":["a.example/\ude00\ud83d"]}}`, false},
		{`{"ownership":{"External":` + list + `}}`, false},
		{`{"ownerſhip":{"external":` + list + `}}`, false},
		{`{"ownership":{"external":` + list + `,"External":[]}}`, false},
		{`{"ownership":{"external":` + list + `,"extern\u0061l":[]}}`, false},
		{`{"ownership":{"first_party":` + list + `},"ownership":{}}`, false},
		{`{"external":` + list + `}`, false},
		{`{"ownership":{},"comment":"x"}`, false},
		{`null`, false},
		{`[]`, false},
		{`{"ownership":null}`, false},
		{`{"ownership":` + list + `}`, false},
		{`{"ownership":{"first_party":null}}`, false},
		{`{"ownership":{"external":"a.example/x"}}`, false},
		{`{"ownership":{"external":{}}}`, false},
		{`{"ownership":{"external":["a.example/x",null]}}`, false},
		{`{"ownership":{"external":[1]}}`, false},
	} {
		file := filepath.Join(t.TempDir(), "c.json")
		if err := os.WriteFile(file, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		ref, refused := ownership.Discover(ownership.Options{AnalysisRoot: t.TempDir(), Explicit: file})
		if (refused == nil) != c.ok {
			t.Errorf("%q: depmag says %v; want it accepted: %v", c.body, refused, c.ok)
			continue
		}
		rules, err := parseConfigRules([]byte(c.body))
		if (err == nil) != c.ok {
			t.Errorf("%q: the runner says %v; depmag %v", c.body, err, refused)
			continue
		}
		if !c.ok {
			continue
		}
		var want []Rule
		for _, r := range ref.DeclaredRules {
			want = append(want, Rule{r.Class, r.Pattern})
		}
		if !slices.Equal(rules, want) {
			t.Errorf("%q: the runner reads %v; depmag %v", c.body, rules, want)
		}
	}
}

func TestScopecheckPanicAfterAWarning(t *testing.T) {
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	h.fake.other = func([]string) Result {
		return Result{Exit: 2, Stderr: []byte("scopecheck: warning: x\npanic: boom\n")}
	}
	h.s.Scopecheck = ToolIdentity{Path: "scopecheck-fake"}
	h.collect("alpha-01", "none", "")
	if _, err := h.s.aggregate([]string{"alpha"}, "none", "", ""); err != nil {
		t.Fatal(err)
	}
	if c := compareOne(t, h, "alpha-01"); !strings.HasPrefix(c.Outcome, "checker_failure") {
		t.Fatalf("outcome %q", c.Outcome)
	}
}

// TestPackNeverOverwrites: an existing archive, even a writable one, is left
// exactly as it was.
func TestPackNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	_ = os.MkdirAll(store, 0o755)
	_ = os.WriteFile(filepath.Join(store, "f"), []byte("x"), 0o644)
	out := filepath.Join(dir, "evidence.tar.gz")
	_ = os.WriteFile(out, []byte("earlier archive"), 0o644)
	var o, e strings.Builder
	if code := pack(store, out, &o, &e); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	if b, _ := os.ReadFile(out); string(b) != "earlier archive" {
		t.Fatalf("the existing archive was rewritten: %q", b)
	}
}

// TestPackRefusesAnAliasOfItsStore: a symbolic link to the store is the store.
func TestPackRefusesAnAliasOfItsStore(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	_ = os.MkdirAll(store, 0o755)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(store, link); err != nil {
		t.Skip("cannot make a symbolic link here:", err)
	}
	var o, e strings.Builder
	if code := pack(store, filepath.Join(link, "y.tar.gz"), &o, &e); code != exitUsage {
		t.Fatalf("exit %d: an archive was written inside its store through a link", code)
	}
	if _, err := os.Stat(filepath.Join(store, "y.tar.gz")); err == nil {
		t.Fatal("the archive exists inside the store")
	}
}

// TestPackRefusesALinkBelowItsStore: a link into a directory of the store
// reaches the store as surely as one to the store itself.
func TestPackRefusesALinkBelowItsStore(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	_ = os.MkdirAll(filepath.Join(store, "sessions"), 0o755)
	link := filepath.Join(dir, "runs")
	if err := os.Symlink(filepath.Join(store, "sessions"), link); err != nil {
		t.Skip("cannot make a symbolic link here:", err)
	}
	var o, e strings.Builder
	if code := pack(store, filepath.Join(link, "y.tar.gz"), &o, &e); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
}

// TestPackLeavesNothingWhenItFails: a refused pack leaves no archive and no
// archive beside a stale digest.
func TestPackLeavesNothingWhenItFails(t *testing.T) {
	dir := t.TempDir()
	var o, e strings.Builder
	out := filepath.Join(dir, "a.tar.gz")
	if code := pack(filepath.Join(dir, "missing"), out, &o, &e); code != exitUsage {
		t.Fatalf("missing store: exit %d", code)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("an archive was left for a missing store")
	}
	store := filepath.Join(dir, "store")
	_ = os.MkdirAll(store, 0o755)
	_ = os.WriteFile(out+".sha256", []byte("stale"), 0o644)
	if code := pack(store, out, &o, &e); code != exitUsage {
		t.Fatalf("existing digest: exit %d", code)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("an archive was written beside a stale digest")
	}
}

// TestCopyScriptRuns runs the wrapper's own bytes with bash on a controlled
// tree, with a stand-in for depmag: the copy excludes .git, the recorded
// files are hashed before and after, depmag's own status is recorded and
// passed through, and its stdout is the only stdout.
func TestCopyScriptRuns(t *testing.T) {
	for _, tool := range []string{"bash", "tar", "sha256sum", "find", "xargs"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool, "is not available")
		}
	}
	dir := t.TempDir()
	src, work, out := filepath.Join(dir, "src"), filepath.Join(dir, "work"), filepath.Join(dir, "out")
	for _, d := range []string{filepath.Join(src, ".git"), filepath.Join(src, "pkg/apis"), out} {
		_ = os.MkdirAll(d, 0o755)
	}
	files := map[string]string{"go.mod": "module ex.com/rook\n", "go.work": "go 1.26\n", "pkg/apis/go.mod": "module ex.com/rook/apis\n",
		"go.sum": "x v1 h1:y\n", ".git/HEAD": "ref\n"}
	for name, body := range files {
		_ = os.WriteFile(filepath.Join(src, name), []byte(body), 0o644)
	}
	cmd := exec.Command("bash", "-c", copyScript, "corpusownership-copy", src, work, ".",
		"sh", "-c", `test ! -e .git && printf document; exit 3`)
	cmd.Env = append(os.Environ(), "OUT="+out, "INTEGRITY=go.mod go.work pkg/apis/go.mod")
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 3 {
		t.Fatalf("exit %v, want depmag's 3", err)
	}
	if stdout.String() != "document" {
		t.Fatalf("stdout %q: the copy kept .git, or the wrapper wrote to stdout", stdout.String())
	}
	want := map[string]string{}
	for _, f := range []string{"go.mod", "go.work", "pkg/apis/go.mod"} {
		want[f] = sha256Hex([]byte(files[f]))
	}
	c := copyIntegrity(out, &DisposableCopy{IntegrityFiles: want}, 3)
	if !c.OK {
		t.Fatalf("integrity of a faithful copy: %+v", c)
	}
}

// TestPackRemovesAPartialArchive: a store holding something tar refuses fails
// after the archive is open; the partial archive is removed.
func TestPackRemovesAPartialArchive(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	_ = os.MkdirAll(store, 0o755)
	if err := os.Symlink("a", filepath.Join(store, "z")); err != nil {
		t.Skip("cannot make a symbolic link here:", err)
	}
	out := filepath.Join(dir, "a.tar.gz")
	var o, e strings.Builder
	if code := pack(store, out, &o, &e); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("a partial archive was left")
	}
}

// TestCopyScriptSeesChangesInTheCopy: a stand-in that changes the copy's
// go.mod or go.sum during the analysis is caught by the after-hashes, which
// must therefore be taken of the copy, after the analysis.
func TestCopyScriptSeesChangesInTheCopy(t *testing.T) {
	for _, tool := range []string{"bash", "tar", "sha256sum", "find", "xargs"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool, "is not available")
		}
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		t.Run(file, func(t *testing.T) {
			dir := t.TempDir()
			src, work, out := filepath.Join(dir, "src"), filepath.Join(dir, "work"), filepath.Join(dir, "out")
			_ = os.MkdirAll(filepath.Join(src, "pkg/apis"), 0o755)
			_ = os.MkdirAll(out, 0o755)
			files := map[string]string{"go.mod": "module ex.com/rook\n", "go.work": "go 1.26\n", "pkg/apis/go.mod": "module ex.com/rook/apis\n", "go.sum": "x v1 h1:y\n"}
			for name, body := range files {
				_ = os.WriteFile(filepath.Join(src, name), []byte(body), 0o644)
			}
			cmd := exec.Command("bash", "-c", copyScript, "corpusownership-copy", src, work, ".",
				"sh", "-c", "printf x >> "+file+"; printf document; exit 0")
			cmd.Env = append(os.Environ(), "OUT="+out, "INTEGRITY=go.mod go.work pkg/apis/go.mod")
			if err := cmd.Run(); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{}
			for _, f := range []string{"go.mod", "go.work", "pkg/apis/go.mod"} {
				want[f] = sha256Hex([]byte(files[f]))
			}
			if c := copyIntegrity(out, &DisposableCopy{IntegrityFiles: want}, 0); c.OK {
				t.Fatalf("a change to the copy's %s during the analysis was not seen", file)
			}
			if b, _ := os.ReadFile(filepath.Join(src, file)); string(b) != files[file] {
				t.Fatal("the source was written")
			}
		})
	}
}

// TestPackCleansItsPath: an uncleaned `link/..` output is judged where it
// lands.
func TestPackCleansItsPath(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	_ = os.MkdirAll(filepath.Join(store, "sessions"), 0o755)
	link := filepath.Join(dir, "runs")
	if err := os.Symlink(filepath.Join(store, "sessions"), link); err != nil {
		t.Skip("cannot make a symbolic link here:", err)
	}
	var o, e strings.Builder
	pack(store, link+"/../y.tar.gz", &o, &e)
	if _, err := os.Stat(filepath.Join(store, "y.tar.gz")); err == nil {
		t.Fatal("an archive was written inside the store")
	}
}

// TestPackArchivesOnlyAStoreDirectory: a regular file given as the store is
// refused, and nothing is written.
func TestPackArchivesOnlyAStoreDirectory(t *testing.T) {
	dir := t.TempDir()
	store := filepath.Join(dir, "storefile")
	_ = os.WriteFile(store, []byte("not a store\n"), 0o644)
	out := filepath.Join(dir, "a.tar.gz")
	var o, e strings.Builder
	if code := pack(store, out, &o, &e); code != exitUsage {
		t.Fatalf("exit %d", code)
	}
	for _, f := range []string{out, out + ".sha256"} {
		if _, err := os.Stat(f); err == nil {
			t.Fatalf("%s was written", f)
		}
	}
}

// withSurface gives a document's one root n distinct reachable external
// packages, all lost, so its external package count is n.
func withSurface(n int) func(map[string]any) {
	return func(d map[string]any) {
		var pkgs []string
		for i := 0; i < n; i++ {
			pkgs = append(pkgs, fmt.Sprintf("ex.com/dep/p%02d", i))
		}
		roots := []any{}
		if n > 0 {
			roots = append(roots, map[string]any{"root": "ex.com/dep", "reachable_packages": pkgs, "lost_packages": pkgs,
				"retained_by_root": []string{}, "retained_via_local": []string{}, "shared": 0,
				"affected_modules": []string{"ex.com/dep"}, "fully_removed_modules": []string{"ex.com/dep"}})
		} else {
			d["surface"].(map[string]any)["external_modules"] = 0
		}
		d["surface"].(map[string]any)["roots"] = roots
	}
}

// TestRatioBesideEveryApplicationComparison: §14.6, "The §14.5 ratio is
// reported beside a scored comparison but is not its test", for
// single-target application repositories as for multi-target ones. The
// expected values are written out here, not computed by ratio().
func TestRatioBesideEveryApplicationComparison(t *testing.T) {
	for _, c := range []struct {
		name, target, repo string
		targetN, aggN      int
		aggIncomplete      bool
		want               string
	}{
		{"single target, 12 over 3", "rook-03", "rook", 3, 12, false, "12/3"},
		{"single target, 15 over 5", "ext-04", "ext", 5, 15, false, "15/5"},
		{"multi-target, 10 over 4", "alpha-01", "alpha", 4, 10, false, "10/4"},
		{"single target, zero target surface", "ext-04", "ext", 0, 15, false, "N/A: target has zero external package surface"},
		{"single target, zero aggregate surface", "ext-04", "ext", 5, 0, false, "N/A: aggregate has zero external package surface"},
		{"single target, aggregate ownership incomplete", "ext-04", "ext", 5, 15, true,
			"N/A: aggregate ownership incomplete; excluded from the ratio denominator"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.fake.other = func([]string) Result { return Result{Stdout: []byte("verdict\tunchanged\n")} }
			h.s.Scopecheck = ToolIdentity{Path: "scopecheck-fake"}
			h.answer(func(run dockerRun) Result {
				if strings.Join(run.patterns, " ") == "./..." {
					opts := []func(map[string]any){withSurface(c.aggN)}
					if c.aggIncomplete {
						opts = append(opts, withField("ownership_complete", false))
					}
					return ok(h.goodDoc(run, opts...))
				}
				return ok(h.goodDoc(run, withSurface(c.targetN)))
			})
			h.collect(c.target, "none", "")
			if _, err := h.s.aggregate([]string{c.repo}, "none", "", ""); err != nil {
				t.Fatal(err)
			}
			ad := h.admit(c.target)
			wantStatus(t, ad, statusEligible, "")
			got, err := h.s.compareTarget(ad)
			if err != nil {
				t.Fatal(err)
			}
			if got.Ratio != c.want {
				t.Fatalf("ratio %q, want %q", got.Ratio, c.want)
			}
			// The ratio changes neither admission nor the verdict.
			if got.Outcome != "unchanged" || got.Admission != statusEligible {
				t.Fatalf("outcome %q, admission %q", got.Outcome, got.Admission)
			}
		})
	}
	// The cases without a comparison keep their own statements.
	h := newHarness(t)
	h.answer(func(run dockerRun) Result { return ok(h.goodDoc(run)) })
	for id, want := range map[string]string{"certm-06": "undefined: §14.5 exception", "lib-05": "not_applicable"} {
		h.collect(id, "none", "")
		if c := compareOne(t, h, id); c.Ratio != want {
			t.Errorf("%s ratio %q, want %q", id, c.Ratio, want)
		}
	}
}
