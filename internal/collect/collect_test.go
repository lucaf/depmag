package collect

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return canonical(t, abs)
}

// canonical resolves a path with symbolic links followed.
//
// Every comparison in this file between a path the test built and a path the
// go command returned needs it, because the two are derived differently.
// `filepath.Abs` keeps whatever spelling the process working directory has.
// The go command reports what its own `os.Getwd` returns, which is `PWD` when
// that is a valid alias for the working directory and the kernel's resolved
// path otherwise. Measured from a symlinked directory: `go env GOMOD` reports
// the link spelling when `PWD` is inherited, and the resolved one when `PWD`
// is unset or stale.
//
// Here it is stale, and by accident rather than by design. `gotool.run` sets
// `cmd.Env` to a non-nil slice, and `os/exec` fills `PWD` in from `Cmd.Dir`
// only when `Env` is nil, so the go command inherits this test process's
// `PWD` - not its own directory - and falls back to the resolved form. That is
// a property of `gotool`, not of the toolchain. Neither side is reliably the
// resolved one, and canonicalizing both is what makes the comparison
// independent of which is.
//
// What happens when they diverge was measured: `make check` passed in an
// ordinary checkout and failed in a clone under macOS `/tmp`, a symbolic link
// to `/private/tmp`.
//
// Resolution failure is reported, not tolerated. A fixture path that cannot be
// resolved is a broken fixture, and falling back to the unresolved spelling
// would reinstate the defect this removes.
func canonical(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		// The error already names the path, so it is not repeated here.
		t.Fatalf("resolving a fixture path: %v", err)
	}
	return resolved
}

func collectFixture(t *testing.T, name string, opt Options) *Result {
	t.Helper()
	opt.Dir = fixture(t, name)
	if len(opt.Patterns) == 0 {
		opt.Patterns = []string{"./..."}
	}
	res, err := Collect(opt)
	if err != nil {
		t.Fatalf("collecting %s %v: %v", name, opt.Patterns, err)
	}
	return res
}

// paths is the set of package NODES the collection carries, by ID. Keyed by ID
// rather than Path since Path became the underlying package path (§10.3): a
// test variant "p [p.test]" has Path "p", and the callers here ask whether
// the variant node itself is present.
func paths(r *Result) map[string]bool {
	out := make(map[string]bool, len(r.Packages))
	for _, p := range r.Packages {
		out[string(p.ID)] = true
	}
	return out
}

// (1) and (2): two targets in one repository must reach different packages,
// asserted by membership. Equal counts would pass a count-only test while the
// collector silently analysed the repository instead of the target.
func TestTargetScopingIsByMembershipNotCount(t *testing.T) {
	alpha := paths(collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}}))
	beta := paths(collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/beta"}}))

	const (
		shared    = "example.com/twotargets/internal/shared"
		onlyAlpha = "example.com/twotargets/internal/onlyalpha"
		onlyBeta  = "example.com/twotargets/internal/onlybeta"
	)
	for _, c := range []struct {
		set   map[string]bool
		path  string
		want  bool
		which string
	}{
		{alpha, shared, true, "alpha"}, {beta, shared, true, "beta"},
		{alpha, onlyAlpha, true, "alpha"}, {alpha, onlyBeta, false, "alpha"},
		{beta, onlyBeta, true, "beta"}, {beta, onlyAlpha, false, "beta"},
		{alpha, "encoding/hex", true, "alpha"}, {alpha, "compress/gzip", false, "alpha"},
		{beta, "compress/gzip", true, "beta"}, {beta, "encoding/hex", false, "beta"},
	} {
		if got := c.set[c.path]; got != c.want {
			t.Errorf("%s: %s present=%v, want %v", c.which, c.path, got, c.want)
		}
	}
}

// (3) a pattern matching nothing is an error, never a fallback to the repository.
func TestZeroMatchTargetIsAnError(t *testing.T) {
	_, err := Collect(Options{Dir: fixture(t, "twotargets"), Patterns: []string{"./cmd/nosuch"}})
	if err == nil {
		t.Fatal("expected an error, got a result")
	}
	if strings.Contains(err.Error(), "twotargets/internal") {
		t.Error("the error mentions repository packages: it fell back to the repository")
	}
}

// (4) a dependency absent from the cache must fail without reaching the network.
func TestMissingDependencyFailsOfflineWithoutDownloading(t *testing.T) {
	dir := fixture(t, "missingdep")
	before := moduleState(t, dir)

	_, err := Collect(Options{Dir: dir, Patterns: []string{"."}})
	if err == nil {
		t.Fatal("expected failure: the dependency is not in the module cache")
	}
	if !strings.Contains(err.Error(), "no network access") {
		t.Errorf("the diagnostic must say the default path is offline, got: %v", err)
	}
	if got := moduleState(t, dir); !equalState(before, got) {
		t.Error("a failed offline collection wrote to module files")
	}
	if _, err := os.Stat(filepath.Join(dir, "go.sum")); err == nil {
		t.Error("go.sum was created: something resolved the module")
	}
}

// (5) module and workspace state must be byte-identical across a collection.
func TestCollectionDoesNotMutateModuleState(t *testing.T) {
	for _, name := range []string{"twotargets", "vendored", "workspace"} {
		t.Run(name, func(t *testing.T) {
			dir := fixture(t, name)
			before := moduleState(t, dir)
			patterns := []string{"./..."}
			if name == "workspace" {
				patterns = []string{"./app/..."}
			}
			if _, err := Collect(Options{Dir: dir, Patterns: patterns}); err != nil {
				t.Fatalf("collect: %v", err)
			}
			if got := moduleState(t, dir); !equalState(before, got) {
				t.Error("module state changed; analysis must not mutate the repository")
			}
		})
	}
}

// (6) no path belonging to this machine may appear in either output.
func TestNoMachineLocalPathsInOutput(t *testing.T) {
	res := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})

	blob, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	summary := renderSummary(res)

	needles := []string{fixture(t, "twotargets"), runtime.GOROOT(), os.Getenv("HOME")}
	if wd, err := os.Getwd(); err == nil {
		needles = append(needles, wd)
	}
	for _, n := range needles {
		if n == "" || n == "/" {
			continue
		}
		if bytes.Contains(blob, []byte(n)) {
			t.Errorf("JSON output contains a machine-local path: %s", n)
		}
		if strings.Contains(summary, n) {
			t.Errorf("summary output contains a machine-local path: %s", n)
		}
	}
}

// (7) context detection: cgo, workspace, vendor mode, effective toolchain.
func TestContextDetection(t *testing.T) {
	t.Run("cgo on and off change the graph", func(t *testing.T) {
		on := collectFixture(t, "cgo", Options{Patterns: []string{"./cmd/c"}, Flags: buildctx.Flags{CGO: "1"}})
		off := collectFixture(t, "cgo", Options{Patterns: []string{"./cmd/c"}, Flags: buildctx.Flags{CGO: "0"}})
		if !on.Context.CGOEnabled || off.Context.CGOEnabled {
			t.Fatalf("cgo not recorded: on=%v off=%v", on.Context.CGOEnabled, off.Context.CGOEnabled)
		}
		if paths(on)["runtime/cgo"] == paths(off)["runtime/cgo"] {
			t.Error("reachability did not follow CGO_ENABLED")
		}
	})

	t.Run("build tags change the graph", func(t *testing.T) {
		plain := collectFixture(t, "tags", Options{Patterns: []string{"./cmd/t"}})
		tagged := collectFixture(t, "tags", Options{
			Patterns: []string{"./cmd/t"}, Flags: buildctx.Flags{Tags: "enterprise"}})
		if paths(plain)["net/http/httptest"] {
			t.Error("tagged file reached without the tag")
		}
		if !paths(tagged)["net/http/httptest"] {
			t.Error("tagged file not reached with the tag")
		}
	})

	t.Run("vendor mode is followed not forced", func(t *testing.T) {
		res := collectFixture(t, "vendored", Options{Patterns: []string{"./cmd/v"}})
		if res.Context.Mode != buildctx.ModeVendor {
			t.Errorf("a vendored repository must be analysed as vendored, got %q", res.Context.Mode)
		}
	})

	t.Run("workspace is detected", func(t *testing.T) {
		res := collectFixture(t, "workspace", Options{Patterns: []string{"./app/..."}})
		if !res.Context.InWorkspace() {
			t.Error("go.work present but workspace not recorded")
		}
	})

	t.Run("declared and effective toolchain are separate", func(t *testing.T) {
		res := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})
		if res.Context.DeclaredGo == "" {
			t.Error("declared go directive not recorded")
		}
		if res.Context.EffectiveToolchain == "" {
			t.Error("effective toolchain not recorded")
		}
		if !strings.HasPrefix(res.Context.EffectiveToolchain, "go") {
			t.Errorf("effective toolchain looks wrong: %q", res.Context.EffectiveToolchain)
		}
	})
}

// §11 "cgo / GOOS-specific dependency": reachability follows the build
// context, in both of its arms. contextroots ./cmd/app imports
// corp.example/l/sub only from app_linux.go and corp.example/n/sub only from
// nocgo.go (`//go:build !cgo`), so each is a third-party package that one
// context reaches and the other does not. Both values of each flag are given
// explicitly, so neither arm depends on the host's own GOOS or CGO_ENABLED,
// and each comparison holds the other flag fixed.
func TestReachabilityFollowsGOOSAndCgo(t *testing.T) {
	const (
		linuxOnly = "corp.example/l/sub"
		noCgoOnly = "corp.example/n/sub"
	)
	run := func(f buildctx.Flags) *Result {
		return collectFixture(t, "contextroots", Options{Patterns: []string{"./cmd/app"}, Flags: f})
	}

	t.Run("GOOS", func(t *testing.T) {
		linux := run(buildctx.Flags{GOOS: "linux", GOARCH: "amd64", CGO: "1"})
		darwin := run(buildctx.Flags{GOOS: "darwin", GOARCH: "amd64", CGO: "1"})
		if linux.Context.GOOS != "linux" || darwin.Context.GOOS != "darwin" {
			t.Fatalf("GOOS not recorded: %q and %q", linux.Context.GOOS, darwin.Context.GOOS)
		}
		if !paths(linux)[linuxOnly] {
			t.Errorf("%s not reached under --goos=linux", linuxOnly)
		}
		if paths(darwin)[linuxOnly] {
			t.Errorf("%s reached under --goos=darwin", linuxOnly)
		}
		if paths(linux)[noCgoOnly] || paths(darwin)[noCgoOnly] {
			t.Errorf("%s reached with cgo on", noCgoOnly)
		}
	})

	t.Run("cgo", func(t *testing.T) {
		off := run(buildctx.Flags{GOOS: "darwin", GOARCH: "amd64", CGO: "0"})
		on := run(buildctx.Flags{GOOS: "darwin", GOARCH: "amd64", CGO: "1"})
		if off.Context.CGOEnabled || !on.Context.CGOEnabled {
			t.Fatalf("cgo not recorded: off=%v on=%v", off.Context.CGOEnabled, on.Context.CGOEnabled)
		}
		if !paths(off)[noCgoOnly] {
			t.Errorf("%s not reached under --cgo=0", noCgoOnly)
		}
		if paths(on)[noCgoOnly] {
			t.Errorf("%s reached under --cgo=1", noCgoOnly)
		}
		if paths(off)[linuxOnly] || paths(on)[linuxOnly] {
			t.Errorf("%s reached under --goos=darwin", linuxOnly)
		}
	})
}

// (8) a flag and an inherited GOFLAGS setting that disagree are rejected,
// naming both sources. There is no precedence rule to fall back on.
func TestConflictNamesBothSources(t *testing.T) {
	t.Setenv("GOFLAGS", "-tags=oss")
	_, err := Collect(Options{
		Dir: fixture(t, "tags"), Patterns: []string{"./cmd/t"},
		Flags: buildctx.Flags{Tags: "enterprise"},
	})
	var conflict *buildctx.ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("expected a ConflictError, got %v", err)
	}
	msg := err.Error()
	for _, want := range []string{"enterprise", "oss", "--tags", "GOFLAGS"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the diagnostic must name %q: %s", want, msg)
		}
	}
}

// (9) equivalent runs must produce byte-identical JSON.
func TestJSONIsDeterministic(t *testing.T) {
	var first []byte
	for i := 0; i < 3; i++ {
		res := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})
		blob, err := json.Marshal(res)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = blob
			continue
		}
		if !bytes.Equal(first, blob) {
			t.Fatal("JSON differs between equivalent runs")
		}
	}
}

// Test variants must remain distinct nodes: they carry different import edges,
// so merging them during analysis would corrupt the graph (§10.2).
func TestPackageIDPreservesVariantIdentity(t *testing.T) {
	base := model.PackageID("example.com/p")
	variant := model.PackageID("example.com/p [example.com/p.test]")
	if base == variant {
		t.Fatal("a test variant must not collapse onto its base package")
	}
}

// TestTestVariantImportsAreDeduplicated: `go list -deps -test` sets a test
// variant's Imports to p.TestImports++p.Imports with NO deduplication of
// its own - measured, `example.com/dp/cmd/app [example.com/dp/cmd/app.test]`'s
// raw Imports repeats `corp.example/e` when BOTH main.go and the in-package
// main_test.go import it. §3.1 makes the package graph authoritative and a
// package does not import another package once for each source file that
// happens to import it; left undeduplicated the repeat reaches
// Package.Imports (emitted in canonical output, §8) and graph.Edges alike,
// and from graph.Edges every entry edge internal/reach.DirectRoots derives
// from this tail - turning §2.6's E_X into a multiset (see
// TestDirectRootsUnderTestsIncludeHasExactlyTwoEntryEdges in
// directroots_test.go for that half). An EXTERNAL test package
// (`package p_test`) or a test-only import does not trigger this: the
// shared import must appear in both Imports and TestImports on the SAME
// package record, which only an in-package _test.go importing something
// the production file already imports produces.
func TestTestVariantImportsAreDeduplicated(t *testing.T) {
	res := collectFixture(t, "dupimport", Options{
		Patterns: []string{"./cmd/app"},
		Flags:    buildctx.Flags{Tests: "include"},
	})
	variant := model.PackageID("example.com/dp/cmd/app [example.com/dp/cmd/app.test]")

	var pkg *model.Package
	for i := range res.Packages {
		if res.Packages[i].ID == variant {
			pkg = &res.Packages[i]
		}
	}
	if pkg == nil {
		t.Fatalf("fixture broken: %q must be a package in this result "+
			"for this test's assertion to mean anything", variant)
	}

	count := 0
	for _, imp := range pkg.Imports {
		if imp == "corp.example/e" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("Package.Imports for %s contains corp.example/e %d times, want exactly 1: %v",
			variant, count, pkg.Imports)
	}

	edges := res.Graph().Edges[variant]
	count = 0
	for _, e := range edges {
		if e == "corp.example/e" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("graph.Edges for %s contains corp.example/e %d times, want exactly 1: %v",
			variant, count, edges)
	}
}

func moduleState(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		switch filepath.Base(p) {
		case "go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt":
			b, rerr := os.ReadFile(p)
			if rerr != nil {
				return nil
			}
			rel, _ := filepath.Rel(dir, p)
			sum := sha256.Sum256(b)
			out[rel] = string(sum[:])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func equalState(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// renderSummary reproduces the human summary from the result alone.
// internal/report imports this package, so the test cannot import it back;
// what matters here is that no local path reaches any rendered field.
func renderSummary(r *Result) string {
	var b strings.Builder
	for _, t := range r.Target {
		b.WriteString(t + "\n")
	}
	c := r.Context
	b.WriteString(c.GOOS + " " + c.GOARCH + " " + string(c.Mode) + " " + c.Tests + "\n")
	b.WriteString(c.DeclaredGo + " " + c.DeclaredToolchain + " " + c.EffectiveToolchain + "\n")
	if c.ModFile != nil {
		b.WriteString(c.ModFile.RelPath + " " + c.ModFile.Digest + "\n")
	}
	if c.Overlay != nil {
		b.WriteString(c.Overlay.RelPath + " " + c.Overlay.Digest + "\n")
	}
	for _, m := range r.Modules {
		b.WriteString(m.Path + " " + m.Version + "\n")
		if m.Replace != nil {
			b.WriteString(m.Replace.Path + " " + m.Replace.RelDir + "\n")
		}
	}
	for _, p := range r.Packages {
		b.WriteString(p.Path + "\n")
	}
	for _, d := range r.Diagnostics {
		b.WriteString(d + "\n")
	}
	return b.String()
}

// The analysis root is what every recorded path is relative to, so deriving it
// from the wrong directory corrupts canonicalization without failing anything.
//
// `go env GOMOD` reports the module enclosing the working directory. Inside a
// workspace whose members are subdirectories, that is whatever module is found
// by walking up - here, the module of the repository holding the fixtures.
func TestAnalysisRootIsTheWorkspaceRootNotTheEnclosingModule(t *testing.T) {
	assertAnalysisRootIsTheWorkspaceRoot(t)
}

// The same assertion, reached through a symbolic link.
//
// `make check` passed in an ordinary checkout and failed in a clone under
// macOS `/tmp`, which is a link to `/private/tmp`. The analysis root was
// correct in both. What differed was the spelling: the test built its path
// from the process working directory and compared it against one the go
// command had already resolved.
//
// That platform detail is not the test. This one makes its own link and works
// through it, so it covers the defect wherever symbolic links exist instead of
// only where a system directory happens to be one.
func TestAnalysisRootIsFoundThroughASymlinkedWorkingDirectory(t *testing.T) {
	pkg, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "pkg")
	if err := os.Symlink(pkg, link); err != nil {
		t.Skipf("symbolic links are unavailable here: %v", err)
	}
	t.Chdir(link)

	assertAnalysisRootIsTheWorkspaceRoot(t)
}

// assertAnalysisRootIsTheWorkspaceRoot is shared so that both callers assert
// exactly the same property, differing only in how the working directory is
// spelled.
func assertAnalysisRootIsTheWorkspaceRoot(t *testing.T) {
	t.Helper()

	ws := fixture(t, "workspace")
	runner := gotool.NewRunner(ws, false)
	env, err := runner.Env()
	if err != nil {
		t.Fatal(err)
	}

	if env.GOWORK == "" {
		t.Fatal("the fixture is not in workspace mode")
	}
	// Both sides are canonicalized. The claim is about which DIRECTORY the
	// analysis root is; comparing spellings would turn it into a test of where
	// the checkout happens to live.
	enclosing := canonical(t, filepath.Dir(env.GOMOD))
	if enclosing == ws {
		t.Skip("GOMOD already points at the workspace root; nothing to distinguish")
	}

	got, err := analysisRoot(env)
	if err != nil {
		t.Fatal(err)
	}
	if root := canonical(t, got); root != ws {
		t.Errorf("analysis root = %q, want the workspace root; "+
			"deriving it from GOMOD would have given %q", short(root, ws), short(enclosing, ws))
	}
}

// short keeps the failure message free of machine-local paths.
func short(p, base string) string {
	if rel, err := filepath.Rel(base, p); err == nil {
		return rel
	}
	return filepath.Base(p)
}

// Criterion 1 of MILESTONE-0002, and the one that carries the design.
//
// The dependency is reachable, carries a configuration, and is not matched by
// the target. Drawing candidates from the reachable set would make it one -
// and would do the same for every module in the module cache, which the user
// does not control.
//
// A test asserting only "a configuration was found" would pass while
// candidates came from the whole closure.
func TestCandidatesComeFromMatchedNotReachablePackages(t *testing.T) {
	res := collectFixture(t, "matchednotreachable", Options{Patterns: []string{"./cmd/app"}})

	if !paths(res)["example.com/dep"] {
		t.Fatal("the fixture is wrong: the dependency must be reachable")
	}
	if res.Config != nil {
		t.Errorf("a reachable but unmatched module's configuration was selected: %+v", res.Config)
	}
}

// The same fixture analysed at the dependency itself: now it IS matched, so
// its configuration is a candidate. Without this the test above would pass
// against a collector that never discovers anything at all.
func TestTheSameConfigurationIsFoundWhenItsModuleIsMatched(t *testing.T) {
	res := collectFixture(t, "matchednotreachable/dep", Options{Patterns: []string{"."}})
	if res.Config == nil {
		t.Fatal("the dependency's own configuration must be found when it is matched")
	}
	if got := res.Config.Path; got != ".depmag.json" {
		t.Errorf("path = %q, want .depmag.json", got)
	}
	if len(res.Config.DeclaredRules) != 1 {
		t.Errorf("declared rules not recorded: %+v", res.Config.DeclaredRules)
	}
}
