package collect

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
)

// DEFECTS.md D48: an inherited GOFLAGS=-mod=mod made the Go command write the
// analysed module's go.mod or go.sum. Detection selects vendor or readonly,
// never mod, so Resolve refuses it as a conflict naming both sources (§2.2.1,
// §9.3), before any Go command runs on the graph. Each test here runs on a
// module it writes into its own temporary directory, takes the module files'
// bytes before the run and reads them again from disk after it, and fails
// without the refusal on both counts: the run succeeds (or fails otherwise),
// and the file is rewritten.

// modModRefusal is the start of the diagnostic: the detected mode and the
// inherited GOFLAGS setting, each named with its value.
const modModRefusal = `conflicting module mode: vendor detection says "readonly", GOFLAGS says "mod"`

// forcedVendorRefusal is the same diagnostic for an inherited -mod=vendor.
const forcedVendorRefusal = `conflicting module mode: vendor detection says "readonly", GOFLAGS says "vendor"`

// moduleFiles reads the named files under dir from disk, each into its own
// buffer, an absent one as absentFile, so that two calls compare what was on
// disk at each moment.
func moduleFiles(t *testing.T, dir string, names ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		switch {
		case errors.Is(err, os.ErrNotExist):
			out[name] = absentFile
		case err != nil:
			t.Fatal(err)
		default:
			out[name] = string(b)
		}
	}
	return out
}

const absentFile = "<absent>"

// unchanged fails the test for each named file whose bytes differ from before.
func unchanged(t *testing.T, label string, before, after map[string]string) {
	t.Helper()
	for name, was := range before {
		if after[name] != was {
			t.Errorf("%s: %s changed:\n--- before\n%s\n--- after\n%s", label, name, was, after[name])
		}
	}
}

// wantModModRefusal fails the test unless err is the conflict D48's repair
// returns, and not a later failure of the load.
func wantModModRefusal(t *testing.T, res *Result, err error) {
	t.Helper()
	var conflict *buildctx.ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("result %v, error = %v; want the -mod=mod conflict", res != nil, err)
	}
	if !strings.HasPrefix(err.Error(), modModRefusal) {
		t.Errorf("error = %q, want it to begin %q", err, modModRefusal)
	}
	if strings.Contains(err.Error(), "internal invariant") {
		t.Errorf("error = %q, want the refusal and not an internal invariant failure", err)
	}
}

// noGoDirective writes a module whose go.mod has no go directive, from which
// the Go command under -mod=mod adds one, and returns its directory. With
// tests, cmd/app carries a test too.
func noGoDirective(t *testing.T, tests bool) string {
	t.Helper()
	root := canonical(t, t.TempDir())
	files := map[string]string{
		"go.mod":          "module example.com/m\n",
		"cmd/app/main.go": "package main\n\nfunc main() {}\n",
	}
	if tests {
		files["cmd/app/main_test.go"] = "package main\n\nimport \"testing\"\n\nfunc TestApp(t *testing.T) {}\n"
	}
	writeFiles(t, root, files)
	return root
}

// The go.mod write. The control, with no GOFLAGS, analyses the same module
// and leaves go.mod as it was; the subject, under -mod=mod, is refused.
func TestModModIsRefusedBeforeGoModIsWritten(t *testing.T) {
	root := noGoDirective(t, false)
	t.Setenv("GOWORK", "")

	t.Setenv("GOFLAGS", "")
	before := moduleFiles(t, root, "go.mod", "go.sum")
	if _, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}}); err != nil {
		t.Fatalf("control: with no GOFLAGS the module must be analysed: %v", err)
	}
	unchanged(t, "control", before, moduleFiles(t, root, "go.mod", "go.sum"))

	t.Setenv("GOFLAGS", "-mod=mod")
	before = moduleFiles(t, root, "go.mod", "go.sum")
	res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	unchanged(t, "-mod=mod", before, moduleFiles(t, root, "go.mod", "go.sum"))
	wantModModRefusal(t, res, err)
}

// The --tests=only write. The test-aware load added the go directive and the
// runtime load then read it, so the two recorded contexts differed and the run
// ended in an internal invariant failure, go.mod rewritten. The control, with
// no GOFLAGS, analyses the same module under --tests=only and writes nothing.
func TestModModIsRefusedBeforeATestsOnlyLoadWritesGoMod(t *testing.T) {
	root := noGoDirective(t, true)
	t.Setenv("GOWORK", "")
	opt := Options{Dir: root, Patterns: []string{"./cmd/app"}, Flags: buildctx.Flags{Tests: "only"}}

	t.Setenv("GOFLAGS", "")
	before := moduleFiles(t, root, "go.mod", "go.sum")
	if _, err := Collect(opt); err != nil {
		t.Fatalf("control: with no GOFLAGS the module must be analysed under --tests=only: %v", err)
	}
	unchanged(t, "control", before, moduleFiles(t, root, "go.mod", "go.sum"))

	t.Setenv("GOFLAGS", "-mod=mod")
	before = moduleFiles(t, root, "go.mod", "go.sum")
	res, err := Collect(opt)
	unchanged(t, "-mod=mod", before, moduleFiles(t, root, "go.mod", "go.sum"))
	wantModModRefusal(t, res, err)
}

// Forced vendor mode. Vendor detection selects readonly where it recognises
// no vendor context, and an inherited -mod=vendor disagrees with it: refused,
// naming both, where 1f23738 ran in vendor mode and recorded it (DEFECTS.md
// D48). Each route is refused alike before any Go command runs on the graph:
// a module, --tests=only, --allow-download (with no proxy to reach), a
// workspace, and a workspace whose vendor/modules.txt lacks the marker that
// makes the Go command use it, which detection therefore does not recognise.
// Each control, with no GOFLAGS, is analysed in readonly mode.
func TestForcedVendorModeIsRefusedWithoutAVendorContext(t *testing.T) {
	module := map[string]string{
		"go.mod":               "module example.com/m\n\ngo 1.24\n",
		"cmd/app/main.go":      "package main\n\nfunc main() {}\n",
		"cmd/app/main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestApp(t *testing.T) {}\n",
	}
	workspace := map[string]string{
		"go.work":                  "go 1.24\n\nuse ./app\n",
		"app/go.mod":               "module example.com/m\n\ngo 1.24\n",
		"app/cmd/app/main.go":      "package main\n\nfunc main() {}\n",
		"app/cmd/app/main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestApp(t *testing.T) {}\n",
	}
	unmarked := with(workspace, "vendor/modules.txt", "# example.com/x v1.0.0\n")
	files := []string{"go.mod", "go.sum", "go.work", "go.work.sum", "vendor/modules.txt",
		"app/go.mod", "app/go.sum", "app/vendor/modules.txt"}
	for _, tc := range []struct {
		name  string
		tree  map[string]string
		dir   string
		tests string
		dl    bool
	}{
		{"module", module, ".", "", false},
		{"tests=only", module, ".", "only", false},
		{"allow-download", module, ".", "", true},
		{"workspace", workspace, "app", "", false},
		{"workspace, unmarked vendor", unmarked, "app", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			writeFiles(t, root, tc.tree)
			t.Setenv("GOWORK", "")
			if tc.dl {
				isolatedDownloads(t, "off")
			}
			opt := Options{Dir: filepath.Join(root, tc.dir), Patterns: []string{"./cmd/app"},
				Flags: buildctx.Flags{Tests: tc.tests}, AllowDownload: tc.dl}

			t.Setenv("GOFLAGS", "")
			before := moduleFiles(t, root, files...)
			res, err := Collect(opt)
			if err != nil || res.Context.Mode != buildctx.ModeReadonly {
				t.Fatalf("control: with no GOFLAGS want a readonly analysis, got %v", err)
			}
			unchanged(t, "control", before, moduleFiles(t, root, files...))

			t.Setenv("GOFLAGS", "-mod=vendor")
			before = moduleFiles(t, root, files...)
			res, err = Collect(opt)
			unchanged(t, "-mod=vendor", before, moduleFiles(t, root, files...))
			var conflict *buildctx.ConflictError
			if res != nil || !errors.As(err, &conflict) {
				t.Fatalf("result %v, error = %v; want the forced vendor conflict", res != nil, err)
			}
			if !strings.HasPrefix(err.Error(), forcedVendorRefusal) {
				t.Errorf("error = %q, want it to begin %q", err, forcedVendorRefusal)
			}
		})
	}
}

// The forced-vendor refusal comes before the load (the fixture review of
// b3125bf). On the modules above a vendor-mode load succeeds and writes
// nothing, so a conflict returned after `go list` reads the same as one
// returned before it. This module requires example.com/x, with go.sum
// complete, the module in a cache of the test's own, and no vendor
// directory: in readonly mode it loads, and the Go command itself refuses
// it under -mod=vendor as inconsistent vendoring. A refusal deferred past a
// vendor-mode `go list` that returns the load's error therefore fails here.
// One that loads and then discards that error is not told apart.
func TestForcedVendorModeIsRefusedBeforeTheLoad(t *testing.T) {
	proxy := fileProxy(t)
	sums := downloadSums(t, proxy)
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	root := canonical(t, t.TempDir())
	writeFiles(t, root, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"go.sum": "example.com/x v1.0.0 " + sums.Sum + "\n" +
			"example.com/x v1.0.0/go.mod " + sums.GoModSum + "\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
	})
	t.Setenv("GOWORK", "")
	isolatedDownloads(t, "off")
	files := []string{"go.mod", "go.sum", "vendor/modules.txt"}
	opt := Options{Dir: root, Patterns: []string{"./cmd/app"}}

	// The premise, from the Go command alone.
	before := moduleFiles(t, root, files...)
	cmd := exec.Command("go", "list", "-deps", "./cmd/app")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=vendor")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "inconsistent vendoring") {
		t.Fatalf("fixture broken: go list under -mod=vendor: %v, want inconsistent vendoring\n%s", err, out)
	}
	unchanged(t, "go list -mod=vendor", before, moduleFiles(t, root, files...))

	t.Setenv("GOFLAGS", "")
	before = moduleFiles(t, root, files...)
	res, err := Collect(opt)
	if err != nil || res.Context.Mode != buildctx.ModeReadonly || !loaded(res)["example.com/x/p"] {
		t.Fatalf("control: with no GOFLAGS want a readonly analysis loading example.com/x/p, got %v", err)
	}
	unchanged(t, "control", before, moduleFiles(t, root, files...))

	t.Setenv("GOFLAGS", "-mod=vendor")
	before = moduleFiles(t, root, files...)
	res, err = Collect(opt)
	unchanged(t, "-mod=vendor", before, moduleFiles(t, root, files...))
	var conflict *buildctx.ConflictError
	if res != nil || !errors.As(err, &conflict) {
		t.Fatalf("result %v, error = %v; want the forced vendor conflict before any load", res != nil, err)
	}
	if !strings.HasPrefix(err.Error(), forcedVendorRefusal) {
		t.Errorf("error = %q, want it to begin %q", err, forcedVendorRefusal)
	}
}

// The go.sum write. example.com/x is in a module cache of the test's own,
// and go.sum holds only its go.mod checksum. The control, with no GOFLAGS,
// is refused by the Go command for the missing checksum, offline, and writes
// nothing; the subject, under -mod=mod, where the Go command added the
// checksum, is refused by DepMag. So is the same subject with downloads
// permitted, from the file-system proxy alone: --allow-download permits a
// fetch, not the write, so -mod=mod is not dropped for it either.
func TestModModIsRefusedBeforeGoSumIsWritten(t *testing.T) {
	proxy := fileProxy(t)
	sums := downloadSums(t, proxy)
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	root := canonical(t, t.TempDir())
	writeFiles(t, root, map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"go.sum":          "example.com/x v1.0.0/go.mod " + sums.GoModSum + "\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
	})
	t.Setenv("GOWORK", "")

	t.Setenv("GOFLAGS", "")
	before := moduleFiles(t, root, "go.mod", "go.sum")
	_, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	if err == nil || !strings.Contains(err.Error(), "missing go.sum entry") {
		t.Fatalf("control: error = %v, want the Go command's missing go.sum entry", err)
	}
	unchanged(t, "control", before, moduleFiles(t, root, "go.mod", "go.sum"))

	t.Setenv("GOFLAGS", "-mod=mod")
	before = moduleFiles(t, root, "go.mod", "go.sum")
	res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	unchanged(t, "-mod=mod", before, moduleFiles(t, root, "go.mod", "go.sum"))
	wantModModRefusal(t, res, err)

	isolatedDownloads(t, proxy)
	before = moduleFiles(t, root, "go.mod", "go.sum")
	res, err = Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}, AllowDownload: true})
	unchanged(t, "-mod=mod --allow-download", before, moduleFiles(t, root, "go.mod", "go.sum"))
	wantModModRefusal(t, res, err)
}

// isolatedDownloads confines a download-permitted run to proxy, a proxy the
// test owns: no public or direct fallback, no checksum database, nothing
// routed around the proxy, and no toolchain download.
func isolatedDownloads(t *testing.T, proxy string) {
	t.Helper()
	t.Setenv("GOPROXY", proxy)
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOPRIVATE", "")
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOTOOLCHAIN", "local")
}

// --allow-download permits fetching missing source and nothing more (§9.2,
// §9.3). With go.sum complete and a module cache that starts empty, the
// default readonly mode fetches example.com/x from a file-system proxy the
// test writes, analyses it, and leaves go.mod and go.sum as they were.
// TestOfflineContractPreventsRequests measures requests; this measures a
// fetch that succeeds.
func TestAnAllowedDownloadFetchesSourceAndWritesNoModuleFile(t *testing.T) {
	proxy := fileProxy(t)
	sums := downloadSums(t, proxy)
	cache := t.TempDir()
	zipPath := filepath.Join(cache, "cache", "download", "example.com", "x", "@v", "v1.0.0.zip")
	root := canonical(t, t.TempDir())
	writeFiles(t, root, map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"go.sum": "example.com/x v1.0.0 " + sums.Sum + "\n" +
			"example.com/x v1.0.0/go.mod " + sums.GoModSum + "\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
	})
	t.Setenv("GOWORK", "")
	t.Setenv("GOMODCACHE", cache)
	isolatedDownloads(t, proxy)
	// -modcacherw, a preserved entry, so the test can remove what it fetched.
	t.Setenv("GOFLAGS", "-modcacherw")

	if _, err := os.Stat(zipPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fixture broken: the module cache must start without example.com/x (%v)", err)
	}
	before := moduleFiles(t, root, "go.mod", "go.sum")
	res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}, AllowDownload: true})
	unchanged(t, "--allow-download", before, moduleFiles(t, root, "go.mod", "go.sum"))
	if err != nil {
		t.Fatalf("with downloads permitted and go.sum complete, want a result: %v", err)
	}
	if _, err := os.Stat(zipPath); err != nil {
		t.Errorf("example.com/x was not fetched into the module cache: %v", err)
	}
	if res.Context.Mode != buildctx.ModeReadonly {
		t.Errorf("module mode %q, want readonly", res.Context.Mode)
	}
	if !loaded(res)["example.com/x/p"] {
		t.Errorf("example.com/x/p not loaded: %v", loaded(res))
	}
}

// fileProxy writes a file-system module proxy serving example.com/x v1.0.0,
// a module with one package, p, and returns its GOPROXY URL.
func fileProxy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	v := filepath.Join(dir, "example.com", "x", "@v")
	if err := os.MkdirAll(v, 0o755); err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/x\n\ngo 1.24\n"
	f, err := os.Create(filepath.Join(v, "v1.0.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, body := range map[string]string{"go.mod": gomod, "p/p.go": "package p\n\nfunc F() {}\n"} {
		w, err := z.Create("example.com/x@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"list":        "v1.0.0\n",
		"v1.0.0.mod":  gomod,
		"v1.0.0.info": `{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`,
	} {
		if err := os.WriteFile(filepath.Join(v, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return "file://" + filepath.ToSlash(dir)
}

// proxySums are the checksums the Go command computes for example.com/x.
type proxySums struct{ Sum, GoModSum string }

// downloadSums downloads example.com/x from proxy into a module cache of its
// own, outside any module, and returns the checksums the Go command reports.
func downloadSums(t *testing.T, proxy string) proxySums {
	t.Helper()
	out := goModDownload(t, proxy, t.TempDir())
	var s proxySums
	if err := json.Unmarshal(out, &s); err != nil || s.Sum == "" || s.GoModSum == "" {
		t.Fatalf("reading the checksums of example.com/x: %v\n%s", err, out)
	}
	return s
}

// populatedCache returns a new module cache holding example.com/x from proxy.
func populatedCache(t *testing.T, proxy string) string {
	t.Helper()
	cache := t.TempDir()
	goModDownload(t, proxy, cache)
	return cache
}

func goModDownload(t *testing.T, proxy, cache string) []byte {
	t.Helper()
	cmd := exec.Command("go", "mod", "download", "-json", "example.com/x@v1.0.0")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(),
		"GOPROXY="+proxy, "GOMODCACHE="+cache, "GOFLAGS=-modcacherw", "GOSUMDB=off",
		"GONOPROXY=none", "GOPRIVATE=", "GOWORK=off", "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go mod download from the file proxy: %v\n%s", err, out)
	}
	return out
}
