package collect

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
)

// DEFECTS.md D16: detection chose the module mode otherwise than the Go
// command's own default, in both directions. Each test here builds its layout
// in a temporary directory, establishes the Go command's default there from
// the Go command alone, and then checks what DepMag records and loads, with
// no inherited -mod, with one that agrees and with one that does not.
//
// The mode is never read off a successful `go list` that loads nothing from
// a module. Where something is required, the vendored copy of example.com/x/p
// imports container/list and the module cache's does not, so the packages
// loaded say which copy was used. Where nothing is required, the premise is
// `go list -m all`, which in vendor mode fails with "can't compute 'all'
// using the vendor directory" and otherwise lists the main module.

// vendoredP is example.com/x/p as the vendor trees here hold it.
const vendoredP = "package p\n\nimport _ \"container/list\"\n\nfunc F() {}\n"

// vendoredX is the modules.txt `go mod vendor` writes for example.com/x.
const vendoredX = "# example.com/x v1.0.0\n## explicit; go 1.24\nexample.com/x/p\n"

// forcedReadonlyRefusal is the conflict for an inherited -mod=readonly where
// detection selects vendor.
const forcedReadonlyRefusal = `conflicting module mode: vendor detection says "vendor", GOFLAGS says "readonly"`

// moduleRequiringX is a module requiring example.com/x, go.sum complete, whose
// cmd/app imports example.com/x/p. The module cache is set to one holding it.
func moduleRequiringX(t *testing.T, goVersion string) map[string]string {
	t.Helper()
	proxy := fileProxy(t)
	sums := downloadSums(t, proxy)
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	return map[string]string{
		"go.mod": "module example.com/m\n\ngo " + goVersion + "\n\nrequire example.com/x v1.0.0\n",
		"go.sum": "example.com/x v1.0.0 " + sums.Sum + "\n" +
			"example.com/x v1.0.0/go.mod " + sums.GoModSum + "\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
	}
}

// moduleRequiringNothing is a module whose cmd/app imports nothing; an empty
// goDirective leaves the go directive out.
func moduleRequiringNothing(goDirective string) map[string]string {
	gomod := "module example.com/m\n"
	if goDirective != "" {
		gomod += "\n" + goDirective + "\n"
	}
	return map[string]string{"go.mod": gomod, "cmd/app/main.go": "package main\n\nfunc main() {}\n"}
}

// inDir moves every path in tree under dir.
func inDir(dir string, tree map[string]string) map[string]string {
	out := map[string]string{}
	for p, body := range tree {
		out[dir+"/"+p] = body
	}
	return out
}

// goCommand runs the Go command in dir under the test's environment, with
// GOFLAGS set to goflags, and returns its combined output.
func goCommand(t *testing.T, dir, goflags string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS="+goflags)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// goDefaultIsVendor reports the Go command's default mode in dir, under
// goflags carrying no -mod, from `go list -m all`, failing the test if the
// output is neither mode's.
func goDefaultIsVendor(t *testing.T, dir, goflags string) bool {
	t.Helper()
	out, err := goCommand(t, dir, goflags, "list", "-m", "all")
	switch {
	case err != nil && strings.Contains(out, "can't compute 'all' using the vendor directory"):
		return true
	case err == nil && strings.HasPrefix(out, "example.com/m"):
		return false
	}
	t.Fatalf("fixture broken: go list -m all: %v\n%s", err, out)
	return false
}

// goSource reports which copy of example.com/x/p `go list -deps` loads in dir
// under goflags: "vendor", "module cache", or the failure.
func goSource(t *testing.T, dir, goflags string) string {
	t.Helper()
	out, err := goCommand(t, dir, goflags, "list", "-deps", "./cmd/app")
	pkgs := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		pkgs[line] = true
	}
	switch {
	case err != nil:
		return "failure: " + out
	case pkgs["example.com/x/p"] && pkgs["container/list"]:
		return "vendor"
	case pkgs["example.com/x/p"]:
		return "module cache"
	}
	t.Fatalf("fixture broken: go list -deps loaded no example.com/x/p\n%s", out)
	return ""
}

// source reports which copy of example.com/x/p a collection loaded.
func source(res *Result) string {
	switch l := loaded(res); {
	case l["example.com/x/p"] && l["container/list"]:
		return "vendor"
	case l["example.com/x/p"]:
		return "module cache"
	}
	return "none"
}

// vendorTreeFiles are the files whose bytes a run must leave as they were.
var vendorTreeFiles = []string{"go.mod", "go.sum", "go.work", "go.work.sum", "vendor/modules.txt",
	"app/go.mod", "app/go.sum"}

// collectUnder runs Collect on ./cmd/app in root/dir with GOFLAGS set to
// goflags, and fails the test if it changed a module or vendor file.
func collectUnder(t *testing.T, root, dir, goflags string) (*Result, error) {
	t.Helper()
	t.Setenv("GOFLAGS", goflags)
	before := moduleFiles(t, root, vendorTreeFiles...)
	res, err := Collect(Options{Dir: filepath.Join(root, dir), Patterns: []string{"./cmd/app"}})
	unchanged(t, "GOFLAGS="+goflags, before, moduleFiles(t, root, vendorTreeFiles...))
	return res, err
}

// wantMode fails the test unless the collection succeeded in mode, loading
// example.com/x/p from src ("none" where nothing is required).
func wantMode(t *testing.T, label string, res *Result, err error, mode buildctx.ModuleMode, src string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: want a %s analysis, got %v", label, mode, err)
	}
	if res.Context.Mode != mode {
		t.Errorf("%s: recorded mode %q, want %q", label, res.Context.Mode, mode)
	}
	if got := source(res); got != src {
		t.Errorf("%s: example.com/x/p loaded from %s, want %s", label, got, src)
	}
}

// wantConflict fails the test unless err is the module-mode conflict naming
// both sources, refused before any result.
func wantConflict(t *testing.T, label string, res *Result, err error, refusal string) {
	t.Helper()
	var conflict *buildctx.ConflictError
	if res != nil || !errors.As(err, &conflict) {
		t.Fatalf("%s: result %v, error = %v; want the module-mode conflict", label, res != nil, err)
	}
	if !strings.HasPrefix(err.Error(), refusal) {
		t.Errorf("%s: error = %q, want it to begin %q", label, err, refusal)
	}
}

// A vendor directory without modules.txt. The Go command's default there is
// vendor mode, which detection gave as readonly: with nothing required DepMag
// recorded readonly and refused an inherited -mod=vendor agreeing with the Go
// command; with example.com/x required it loaded x from the module cache where
// the Go command's default fails on the incomplete vendor tree.
func TestAVendorDirectoryWithoutModulesTxtIsVendorMode(t *testing.T) {
	t.Setenv("GOWORK", "")
	isolatedDownloads(t, "off")

	t.Run("nothing required", func(t *testing.T) {
		root := canonical(t, t.TempDir())
		writeFiles(t, root, with(moduleRequiringNothing("go 1.24"), "vendor/.keep", ""))
		if !goDefaultIsVendor(t, root, "") {
			t.Fatal("fixture broken: the Go command's default here must be vendor mode")
		}

		res, err := collectUnder(t, root, ".", "")
		wantMode(t, "no -mod", res, err, buildctx.ModeVendor, "none")
		res, err = collectUnder(t, root, ".", "-mod=vendor")
		wantMode(t, "-mod=vendor", res, err, buildctx.ModeVendor, "none")
		res, err = collectUnder(t, root, ".", "-mod=readonly")
		wantConflict(t, "-mod=readonly", res, err, forcedReadonlyRefusal)
	})

	t.Run("example.com/x required", func(t *testing.T) {
		root := canonical(t, t.TempDir())
		writeFiles(t, root, with(moduleRequiringX(t, "1.24"), "vendor/.keep", ""))
		if got := goSource(t, root, ""); !strings.Contains(got, "inconsistent vendoring") {
			t.Fatalf("fixture broken: with no -mod the Go command must refuse the vendor tree, got %s", got)
		}
		if got := goSource(t, root, "-mod=readonly"); got != "module cache" {
			t.Fatalf("fixture broken: under -mod=readonly example.com/x/p must load from the module cache, got %s", got)
		}

		// The Go command's failure, not a readonly analysis from the cache.
		for _, goflags := range []string{"", "-mod=vendor"} {
			res, err := collectUnder(t, root, ".", goflags)
			var conflict *buildctx.ConflictError
			if res != nil || err == nil || errors.As(err, &conflict) ||
				!strings.Contains(err.Error(), "inconsistent vendoring") {
				t.Errorf("GOFLAGS=%s: result %v, error = %v; want the Go command's inconsistent vendoring",
					goflags, res != nil, err)
			}
		}
		res, err := collectUnder(t, root, ".", "-mod=readonly")
		wantConflict(t, "-mod=readonly", res, err, forcedReadonlyRefusal)
	})
}

// A vendor tree marked as a workspace's, analysed with no workspace in use.
// The Go command's default there is not vendor mode, which detection gave as
// vendor: with only the marker it failed on the vendor tree where the Go
// command loads example.com/x/p from the module cache, and on a tree
// `go work vendor` wrote, under GOWORK=off, it loaded the vendored copy. The
// same tree with its workspace in use, and a workspace whose complete vendor
// tree lacks the marker, are controls on which detection already agreed.
func TestAWorkspaceVendorTreeIsVendorModeOnlyInItsWorkspace(t *testing.T) {
	isolatedDownloads(t, "off")

	t.Run("marker only and no go.work", func(t *testing.T) {
		t.Setenv("GOWORK", "")
		root := canonical(t, t.TempDir())
		writeFiles(t, root, with(moduleRequiringX(t, "1.24"), "vendor/modules.txt", "## workspace\n"))
		if got := goSource(t, root, ""); got != "module cache" {
			t.Fatalf("fixture broken: with no -mod example.com/x/p must load from the module cache, got %s", got)
		}

		res, err := collectUnder(t, root, ".", "")
		wantMode(t, "no -mod", res, err, buildctx.ModeReadonly, "module cache")
		res, err = collectUnder(t, root, ".", "-mod=readonly")
		wantMode(t, "-mod=readonly", res, err, buildctx.ModeReadonly, "module cache")
		res, err = collectUnder(t, root, ".", "-mod=vendor")
		wantConflict(t, "-mod=vendor", res, err, forcedVendorRefusal)
	})

	workTree := func(t *testing.T) string {
		t.Helper()
		root := canonical(t, t.TempDir())
		writeFiles(t, root, with(moduleRequiringX(t, "1.24"),
			"go.work", "go 1.24\n\nuse .\n",
			"vendor/modules.txt", "## workspace\n"+vendoredX,
			"vendor/example.com/x/p/p.go", vendoredP))
		return root
	}

	t.Run("go work vendor tree under GOWORK=off", func(t *testing.T) {
		t.Setenv("GOWORK", "off")
		root := workTree(t)
		if got := goSource(t, root, ""); got != "module cache" {
			t.Fatalf("fixture broken: with no -mod example.com/x/p must load from the module cache, got %s", got)
		}
		if got := goSource(t, root, "-mod=vendor"); got != "vendor" {
			t.Fatalf("fixture broken: under -mod=vendor example.com/x/p must load from vendor/, got %s", got)
		}

		res, err := collectUnder(t, root, ".", "")
		wantMode(t, "no -mod", res, err, buildctx.ModeReadonly, "module cache")
		res, err = collectUnder(t, root, ".", "-mod=readonly")
		wantMode(t, "-mod=readonly", res, err, buildctx.ModeReadonly, "module cache")
		res, err = collectUnder(t, root, ".", "-mod=vendor")
		wantConflict(t, "-mod=vendor", res, err, forcedVendorRefusal)
	})

	t.Run("control: go work vendor tree in its workspace", func(t *testing.T) {
		t.Setenv("GOWORK", "")
		root := workTree(t)
		if got := goSource(t, root, ""); got != "vendor" {
			t.Fatalf("fixture broken: with no -mod example.com/x/p must load from vendor/, got %s", got)
		}

		res, err := collectUnder(t, root, ".", "")
		wantMode(t, "no -mod", res, err, buildctx.ModeVendor, "vendor")
		res, err = collectUnder(t, root, ".", "-mod=vendor")
		wantMode(t, "-mod=vendor", res, err, buildctx.ModeVendor, "vendor")
		res, err = collectUnder(t, root, ".", "-mod=readonly")
		wantConflict(t, "-mod=readonly", res, err, forcedReadonlyRefusal)
	})

	t.Run("control: workspace in use with a complete vendor tree lacking the marker", func(t *testing.T) {
		t.Setenv("GOWORK", "")
		root := canonical(t, t.TempDir())
		writeFiles(t, root, with(inDir("app", moduleRequiringX(t, "1.24")),
			"go.work", "go 1.24\n\nuse ./app\n",
			"vendor/modules.txt", vendoredX,
			"vendor/example.com/x/p/p.go", vendoredP))
		app := filepath.Join(root, "app")
		if got := goSource(t, app, ""); got != "module cache" {
			t.Fatalf("fixture broken: with no -mod example.com/x/p must load from the module cache, got %s", got)
		}
		if got := goSource(t, app, "-mod=vendor"); got != "vendor" {
			t.Fatalf("fixture broken: under -mod=vendor example.com/x/p must load from vendor/, got %s", got)
		}

		res, err := collectUnder(t, root, "app", "")
		wantMode(t, "no -mod", res, err, buildctx.ModeReadonly, "module cache")
		res, err = collectUnder(t, root, "app", "-mod=vendor")
		wantConflict(t, "-mod=vendor", res, err, forcedVendorRefusal)
	})
}

// The declared go version takes part: below go 1.14, or with none declared,
// the Go command's default is not vendor mode, whatever the vendor directory
// holds, and in a workspace the version is go.work's. Detection gave vendor
// for each. go 1.14 itself is vendor mode, as before.
func TestTheDeclaredGoVersionDecidesVendorMode(t *testing.T) {
	isolatedDownloads(t, "off")

	for _, tc := range []struct {
		name, goDirective string
		vendor            bool
	}{
		{"go 1.13", "go 1.13", false},
		{"no go directive", "", false},
		{"go 1.14", "go 1.14", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOWORK", "")
			root := canonical(t, t.TempDir())
			writeFiles(t, root, with(moduleRequiringNothing(tc.goDirective), "vendor/modules.txt", ""))
			if goDefaultIsVendor(t, root, "") != tc.vendor {
				t.Fatalf("fixture broken: the Go command's default here must be vendor mode: %v", tc.vendor)
			}
			want, refusal, forced := buildctx.ModeReadonly, forcedVendorRefusal, "-mod=vendor"
			if tc.vendor {
				want, refusal, forced = buildctx.ModeVendor, forcedReadonlyRefusal, "-mod=readonly"
			}

			res, err := collectUnder(t, root, ".", "")
			wantMode(t, "no -mod", res, err, want, "none")
			res, err = collectUnder(t, root, ".", "-mod="+string(want))
			wantMode(t, "-mod="+string(want), res, err, want, "none")
			res, err = collectUnder(t, root, ".", forced)
			wantConflict(t, forced, res, err, refusal)
		})
	}

	t.Run("workspace whose go.work declares no go version", func(t *testing.T) {
		t.Setenv("GOWORK", "")
		root := canonical(t, t.TempDir())
		writeFiles(t, root, with(inDir("app", moduleRequiringX(t, "1.18")),
			"go.work", "use ./app\n",
			"vendor/modules.txt", "## workspace\n"+vendoredX,
			"vendor/example.com/x/p/p.go", vendoredP))
		app := filepath.Join(root, "app")
		if got := goSource(t, app, ""); got != "module cache" {
			t.Fatalf("fixture broken: with no -mod example.com/x/p must load from the module cache, got %s", got)
		}
		if got := goSource(t, app, "-mod=vendor"); got != "vendor" {
			t.Fatalf("fixture broken: under -mod=vendor example.com/x/p must load from vendor/, got %s", got)
		}

		res, err := collectUnder(t, root, "app", "")
		wantMode(t, "no -mod", res, err, buildctx.ModeReadonly, "module cache")
		res, err = collectUnder(t, root, "app", "-mod=vendor")
		wantConflict(t, "-mod=vendor", res, err, forcedVendorRefusal)
	})
}

// The go version detection reads is the effective file's, as the Go command's
// is: a -modfile in GOFLAGS, named relatively from where the Go command runs,
// or an -overlay's replacement of go.mod, and not go.mod on disk. Each layout
// declares go 1.13 in one file and go 1.24 in the other, so reading the wrong
// one selects the other mode; the recorded declared go version is checked too.
func TestDetectionReadsTheEffectiveDirectiveFile(t *testing.T) {
	t.Setenv("GOWORK", "off")
	isolatedDownloads(t, "off")
	gomod := func(v string) string { return "module example.com/m\n\ngo " + v + "\n" }

	for _, tc := range []struct {
		name, dir, pattern, goflags string
		files                       map[string]string
		mode                        buildctx.ModuleMode
		declared                    string
	}{
		{"-modfile declaring go 1.13", ".", "./cmd/app", "-modfile=alt.mod",
			map[string]string{"go.mod": gomod("1.24"), "alt.mod": gomod("1.13")}, buildctx.ModeReadonly, "1.13"},
		{"-modfile declaring go 1.24 beside go.mod declaring go 1.13", ".", "./cmd/app", "-modfile=alt.mod",
			map[string]string{"go.mod": gomod("1.13"), "alt.mod": gomod("1.24")}, buildctx.ModeVendor, "1.24"},
		{"-modfile named relatively from cmd/app", "cmd/app", ".", "-modfile=../../alt.mod",
			map[string]string{"go.mod": gomod("1.24"), "alt.mod": gomod("1.13")}, buildctx.ModeReadonly, "1.13"},
		{"-overlay replacing go.mod by one declaring go 1.13", ".", "./cmd/app", "-overlay=ov.json",
			map[string]string{"go.mod": gomod("1.24"), "ov.mod": gomod("1.13"),
				"ov.json": `{"Replace":{"go.mod":"ov.mod"}}`}, buildctx.ModeReadonly, "1.13"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			writeFiles(t, root, with(tc.files, "vendor/modules.txt", "",
				"cmd/app/main.go", "package main\n\nfunc main() {}\n"))
			dir := filepath.Join(root, tc.dir)
			if goDefaultIsVendor(t, dir, tc.goflags) != (tc.mode == buildctx.ModeVendor) {
				t.Fatalf("fixture broken: under %s the Go command's default must be %s", tc.goflags, tc.mode)
			}

			t.Setenv("GOFLAGS", tc.goflags)
			before := moduleFiles(t, root, "go.mod", "alt.mod", "ov.mod", "vendor/modules.txt")
			res, err := Collect(Options{Dir: dir, Patterns: []string{tc.pattern}})
			unchanged(t, tc.goflags, before, moduleFiles(t, root, "go.mod", "alt.mod", "ov.mod", "vendor/modules.txt"))
			if err != nil {
				t.Fatalf("want a %s analysis, got %v", tc.mode, err)
			}
			if res.Context.Mode != tc.mode || res.Context.DeclaredGo != tc.declared {
				t.Errorf("recorded mode %q, declared go %q; want %q, %q",
					res.Context.Mode, res.Context.DeclaredGo, tc.mode, tc.declared)
			}
		})
	}
}

// GOFLAGS can carry the edit flags `go mod edit` and `go work edit` define,
// which `go list` ignores. Applied to the query that reads the go version
// for detection, -go=1.13 made detection readonly where the Go command's
// default is vendor mode, and -print and -json made the query fail, at
// 41aefb2. A GOFLAGS persisted by `go env -w` reaches the Go command when the
// process's GOFLAGS is empty, so it is tested too.
func TestInheritedEditFlagsLeaveDetectionAlone(t *testing.T) {
	isolatedDownloads(t, "off")
	module := with(moduleRequiringNothing("go 1.24"), "vendor/modules.txt", "")
	workspace := with(module, "go.work", "go 1.24\n\nuse .\n", "vendor/modules.txt", "## workspace\n")

	for _, tc := range []struct {
		name, gowork, goflags, goenv string
		tree                         map[string]string
	}{
		{"module -go=1.13", "off", "-go=1.13", "", module},
		{"module -print", "off", "-print", "", module},
		{"module -go=1.13 persisted by go env -w", "off", "", "GOFLAGS=-go=1.13\n", module},
		{"workspace -go=1.13", "", "-go=1.13", "", workspace},
		{"workspace -json", "", "-json", "", workspace},
		{"workspace -go=1.13 persisted by go env -w", "", "", "GOFLAGS=-go=1.13\n", workspace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOWORK", tc.gowork)
			root := canonical(t, t.TempDir())
			writeFiles(t, root, tc.tree)
			if tc.goenv != "" {
				goenv := filepath.Join(t.TempDir(), "env")
				writeFiles(t, filepath.Dir(goenv), map[string]string{"env": tc.goenv})
				t.Setenv("GOENV", goenv)
			}
			if !goDefaultIsVendor(t, root, tc.goflags) {
				t.Fatal("fixture broken: the Go command's default here must be vendor mode")
			}

			res, err := collectUnder(t, root, ".", tc.goflags)
			wantMode(t, tc.name, res, err, buildctx.ModeVendor, "none")
			if err == nil && res.Context.DeclaredGo != "1.24" {
				t.Errorf("declared go %q, want the file's 1.24", res.Context.DeclaredGo)
			}
		})
	}
}

// On a vendor tree each refusal below is DepMag's own, as on a tree without
// a vendor directory. Vendor-mode detection runs first, its directive query
// under no GOFLAGS of the user's, and succeeds here; a failed detection would
// be reported before every one of these refusals, by the owner's ruling of
// 2026-12-20 (TestTheRefusalsOnAVendoredRepositoryFollowDetection). At
// 41aefb2 that query ran under the inherited GOFLAGS on a vendor tree, and
// the Go command's error took each refusal's place.
func TestRefusalsOnAVendorTreeAreDepMags(t *testing.T) {
	t.Setenv("GOWORK", "off")
	isolatedDownloads(t, "off")
	tree := with(moduleRequiringNothing("go 1.24"), "vendor/modules.txt", "",
		"alt.mod", "module example.com/m\n\ngo 1.24\n", "ov.json", `{"Replace":{"go.mod":""}}`)

	for _, tc := range []struct {
		name, goflags string
		want          func(error) bool
	}{
		{"an -overlay deleting go.mod", "-overlay=ov.json", func(err error) bool {
			return strings.Contains(err.Error(), "the -overlay named in GOFLAGS deletes go.mod")
		}},
		{"a quoted -modfile", `-modfile="alt.mod"`, func(err error) bool {
			return strings.Contains(err.Error(), "contains a quote")
		}},
		{"two -modfile entries", "-modfile=alt.mod -modfile=missing.mod", func(err error) bool {
			var conflict *buildctx.ConflictError
			return errors.As(err, &conflict) && conflict.Setting == "-modfile"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			writeFiles(t, root, tree)
			res, err := collectUnder(t, root, ".", tc.goflags)
			if res != nil || err == nil || !tc.want(err) {
				t.Errorf("result %v, error = %v; want DepMag's own refusal", res != nil, err)
			}
		})
	}
}
