package collect

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// §9.4 as ruled for step 16: a filesystem-path pattern's target is its
// canonical form from Match, re-based to the analysis root. Equivalent
// spellings of one analysis, typed from anywhere under the root, give one
// target; a pattern outside the root is labelled, and its rendering, with its
// leading `..`, is the relative path beside the label (ADR-0011).
func TestTargetIsTheMatchFormRebasedToTheAnalysisRoot(t *testing.T) {
	ws := fixture(t, "workspace")
	rw := fixture(t, "replacewithheld/app")
	wo := fixture(t, "workoutside")
	for _, c := range []struct {
		dir      string
		patterns []string
		want     []string
		loc      string // the one relative path beside a label, if any
	}{
		{rw, []string{"./dep/../cmd/app"}, []string{"./cmd/app"}, ""},
		{rw, []string{"./cmd//app/"}, []string{"./cmd/app"}, ""},
		{filepath.Join(rw, "cmd"), []string{"./app"}, []string{"./cmd/app"}, ""},
		{filepath.Join(rw, "cmd", "app"), []string{"."}, []string{"./cmd/app"}, ""},
		{rw, []string{rw + "/dep/../cmd/app"}, []string{"./cmd/app"}, ""},
		{ws, []string{"./app/..."}, []string{"./app/..."}, ""},
		{filepath.Join(ws, "app"), []string{"./..."}, []string{"./app/..."}, ""},
		{filepath.Join(ws, "sibling"), []string{"../app/..."}, []string{"./app/..."}, ""},
		{filepath.Join(wo, "app"), []string{"./...", "../sib/..."}, []string{"./app/...", "./sib/..."}, ""},
		{filepath.Join(wo, "app"), []string{"../../outsider/..."}, []string{"module:example.com/wo/outsider:..."}, "./../outsider/..."},
		{rw, []string{"example.com/rw/cmd/..."}, []string{"example.com/rw/cmd/..."}, ""},
	} {
		res, err := Collect(Options{Dir: c.dir, Patterns: c.patterns})
		if err != nil {
			t.Fatalf("%s %v: %v", c.dir, c.patterns, err)
		}
		if !slices.Equal(res.Target, c.want) {
			t.Errorf("from %s, %v: target %v, want %v", c.dir, c.patterns, res.Target, c.want)
		}
		var want []TargetLocation
		if c.loc != "" {
			want = []TargetLocation{{Target: c.want[0], RelativePath: &c.loc}}
		}
		if got := res.TargetLocations; !sameLocations(got, want) {
			t.Errorf("from %s, %v: target_locations %s, want %s", c.dir, c.patterns, showLocations(got), showLocations(want))
		}
	}
}

func sameLocations(a, b []TargetLocation) bool {
	return slices.EqualFunc(a, b, func(x, y TargetLocation) bool { return compareLocations(x, y) == 0 })
}

func showLocations(ls []TargetLocation) string {
	var b strings.Builder
	b.WriteString("[")
	for i, l := range ls {
		if i > 0 {
			b.WriteString(" ")
		}
		r := "null"
		if l.RelativePath != nil {
			r = *l.RelativePath
		}
		b.WriteString(l.Target + "@" + r)
	}
	return b.String() + "]"
}

// Where the caller stood is not part of the target (§2.2): the same analysis
// run from a directory reached through a symbolic link renders the same.
func TestTargetDoesNotDependOnASymlinkedWorkingDirectory(t *testing.T) {
	link := filepath.Join(t.TempDir(), "ws")
	if err := os.Symlink(fixture(t, "workspace"), link); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
	res, err := Collect(Options{Dir: filepath.Join(link, "app"), Patterns: []string{"./..."}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Target, []string{"./app/..."}) {
		t.Errorf("target %v through a symlinked working directory, want [./app/...]", res.Target)
	}
}

// §2.2's analysis root is the go.work's directory when one is in effect, and
// the declared directives are read from the same file: from every member and
// from the root, one analysis declares the go.work's `go` and `toolchain`, not
// a member's. A go.work declaring no go version records none.
func TestDeclaredDirectivesAreTheAnalysisRootFiles(t *testing.T) {
	if !strings.HasPrefix(runtime.Version(), "go1.") {
		t.Skip("a go.work toolchain line needs a release toolchain, not", runtime.Version())
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write := func(files map[string]string) {
		for p, body := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, p), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(map[string]string{
		"go.work":         "go 1.25\n\ntoolchain " + runtime.Version() + "\n\nuse (\n\t./a\n\t./b\n)\n",
		"a/go.mod":        "module example.com/a\n\ngo 1.24\n\nrequire example.com/b v0.0.0\n",
		"a/cmd/a/main.go": "package main\n\nimport _ \"example.com/b\"\n\nfunc main() {}\n",
		"b/go.mod":        "module example.com/b\n\ngo 1.23\n\ntoolchain go1.23.0\n",
		"b/b.go":          "package b\n",
	})
	for _, dir := range []string{root, filepath.Join(root, "a"), filepath.Join(root, "b")} {
		res, err := Collect(Options{Dir: dir, Patterns: []string{filepath.Join(root, "a", "cmd", "a")}})
		if err != nil {
			t.Fatalf("from %s: %v", dir, err)
		}
		if res.Context.DeclaredGo != "1.25" || res.Context.DeclaredToolchain != runtime.Version() {
			t.Errorf("from %s: declared go %q toolchain %q, want go.work's 1.25 and %s, not b's go1.23.0",
				dir, res.Context.DeclaredGo, res.Context.DeclaredToolchain, runtime.Version())
		}
	}

	write(map[string]string{
		"go.work":  "use (\n\t./a\n\t./b\n)\n",
		"a/go.mod": "module example.com/a\n\ngo 1.16\n\nrequire example.com/b v0.0.0\n",
		"b/go.mod": "module example.com/b\n\ngo 1.16\n",
	})
	res, err := Collect(Options{Dir: filepath.Join(root, "a"), Patterns: []string{"./cmd/a"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Context.DeclaredGo != "" {
		t.Errorf("a go.work declaring no go version records %q, want none", res.Context.DeclaredGo)
	}
}

// A working directory reached through a symbolic link, and a pattern spelled
// differently from the root, must never put a machine-local path in `target`
// (§9.4): each case records a result, none refused for where its pattern lies
// (ADR-0011), and every `target` entry is either inside the root or a label,
// so none climbs out of the root or names the temporary directories. The
// renderings themselves, under the lexical reading DEFECTS.md D33 rules, are
// pinned in TestTargetReadsSymlinksLexically. Shapes from the reviews of
// 6410079 and b3a9118: a workspace member that is a symlink to a directory
// outside the workspace; an absolute outside-root pattern typed through a
// symlink; and, where the platform has a top-level symlink above the
// temporary directory (macOS /var), a pattern spelled by its real path under
// a root spelled through that symlink.
func TestTargetUnderSymlinksIsNeverMachineLocal(t *testing.T) {
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
	for p, body := range map[string]string{
		"ws/go.work":                    "go 1.24\n\nuse (\n\t./app\n\t../outsider\n)\n",
		"elsewhere/app/go.mod":          "module example.com/app\n\ngo 1.24\n",
		"elsewhere/app/cmd/app/main.go": "package main\n\nfunc main() {}\n",
		"outsider/go.mod":               "module example.com/outsider\n\ngo 1.24\n",
		"outsider/o.go":                 "package outsider\n",
		"cross/go.work":                 "go 1.24\n\nuse " + filepath.Join(real, "cross", "app") + "\n",
		"cross/app/go.mod":              "module example.com/cross\n\ngo 1.24\n",
		"cross/app/c.go":                "package cross\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(real, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(real, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(real, "elsewhere", "app"), filepath.Join(real, "ws", "app")); err != nil {
		t.Fatal(err)
	}
	type run struct{ dir, pattern string }
	runs := []run{
		{filepath.Join(link, "ws", "app"), "./..."},
		{filepath.Join(link, "ws", "app"), filepath.Join(link, "outsider") + "/..."},
	}
	// The cross-spelled root: go.work names its member by real path, and the
	// analysis runs from the temporary directory as t.TempDir spells it. Only
	// where the two spellings differ from their first element does a lexical
	// rendering reach the filesystem root, which was refused until ADR-0011
	// and is labelled since; where they share a prefix it is a relative climb
	// naming the real directory (D33), which is not this test's property and
	// is not run here.
	lexical := filepath.Join(filepath.Dir(filepath.Dir(link)), filepath.Base(real))
	if first(lexical) != first(real) {
		cross := filepath.Join(lexical, "cross")
		if _, err := os.Stat(cross); err != nil {
			t.Fatalf("the lexical spelling %s of the temporary directory does not exist: %v", cross, err)
		}
		runs = append(runs, run{cross, filepath.Join(real, "cross", "app") + "/..."})
	} else {
		t.Log("no top-level symlink above the temporary directory; the cross-spelled case is not run")
	}
	for i, r := range runs {
		res, err := Collect(Options{Dir: r.dir, Patterns: []string{r.pattern}})
		if err != nil {
			t.Errorf("run %d, from %s, %s: %v", i+1, r.dir, r.pattern, err)
			continue
		}
		for _, tgt := range res.Target {
			if filepath.IsAbs(tgt) || outside(tgt) || strings.HasPrefix(tgt, "..") ||
				strings.Contains(tgt, filepath.Base(real)) || strings.Contains(tgt, "link") {
				t.Errorf("from %s, %s: target %q carries a machine-local path", r.dir, r.pattern, tgt)
			}
		}
	}
}

func first(p string) string {
	return strings.SplitN(strings.TrimPrefix(filepath.ToSlash(p), "/"), "/", 2)[0]
}

// No target is refused for lying outside the analysis root (§9.4, ADR-0011;
// ADR-0012's refusal is for a vendor directory holding another member's root,
// checked below; D68's stop is for a package outside its module), on paths no platform has to produce: a rendering that climbs every directory of the
// root, and so spells its directory from the filesystem root after its `..`,
// is written as the relative path beside the label, as is a shorter climb;
// a pattern inside the root keeps its rendering and has no location.
//
// The case from /tmp/ws is ADR-0011's fixture run 13, decided at unit level
// because end to end it needs a symbolic link crossing a top-level directory
// above the test's temporary directory: D33's cross-top-level case, the
// analysis root spelled through /tmp and the pattern through /private/tmp, is
// labelled by its module beside the real spelling's `./app/...`, a second
// identity, and is not refused. Run 13's end-to-end half, which asserts the
// label and the relative path, is the run13 subtest of cmd/depmag's
// TestOutsideTargetsAndTypedPathsFixture, which runs where such a link exists.
//
// The cases into an outside member's vendor directory are ADR-0012's
// fixed-path cases, in workspace vendor mode with the member root /w/olib: the
// Go command loads a vendored package from the workspace's vendor copy, so
// its Dir is not below the pattern's directory, and the label is read from
// the pattern's path below the member's vendor directory, lexically (V1, V8,
// V12, and the whole-element comparison of the start with the module path on
// a constructed input). VENDOR and vendored are folders of the member, read by
// §9.4's import-path rule (V23's and V30's comparisons), on every host whose
// path separator is `/`. The refusal of D4 is checked on fixed paths after
// them.
func TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("unix paths")
	}
	// A module with the folder the Go command reports for it, "" for a
	// vendored module, for which it reports none: a `...` pattern outside
	// the vendor rule is named by folders (ADR-0013).
	mod := func(p, dir string) *gotool.RawModule { return &gotool.RawModule{Path: p, Dir: dir} }
	olib := []string{"/w/ws/app", "/w/olib"}
	for _, c := range []struct {
		root, match string
		recs        []gotool.RawPackage
		want, loc   string
		vendor      bool
		members     []string
	}{
		{"/home/u/proj", "/opt/x/...", []gotool.RawPackage{
			{ImportPath: "example.com/x/a", Dir: "/opt/x/a", Module: mod("example.com/x", "/opt/x")},
		}, "module:example.com/x:...", "./../../../opt/x/...", false, nil},
		{"/a", "/b", []gotool.RawPackage{
			{ImportPath: "example.com/b", Dir: "/b", Module: mod("example.com/b", "/b")},
		}, "module:example.com/b:.", "./../b", false, nil},
		{"/home/u/proj", "/home/u/outsider/...", []gotool.RawPackage{
			{ImportPath: "example.com/outsider", Dir: "/home/u/outsider", Module: mod("example.com/outsider", "/home/u/outsider")},
		}, "module:example.com/outsider:...", "./../outsider/...", false, nil},
		{"/home/u/proj", "/opt/go/src/errors", []gotool.RawPackage{
			{ImportPath: "errors", Dir: "/opt/go/src/errors", Standard: true},
		}, "std:errors", "./../../../opt/go/src/errors", false, nil},
		{"/home/u/proj", "/home/u/proj/cmd/app", []gotool.RawPackage{
			{ImportPath: "example.com/proj/cmd/app", Dir: "/home/u/proj/cmd/app", Module: mod("example.com/proj", "/home/u/proj")},
		}, "./cmd/app", "", false, nil},
		{"/w/ws", "/w/olib/vendor/example.com/dep/...", []gotool.RawPackage{
			{ImportPath: "example.com/dep/p", Dir: "/w/ws/vendor/example.com/dep/p", Module: mod("example.com/dep", "")},
		}, "module:example.com/dep:...", "./../olib/vendor/example.com/dep/...", true, olib},
		// V1: a start above the module meant.
		{"/w/ws", "/w/olib/vendor/...", []gotool.RawPackage{
			{ImportPath: "example.com/dep/p", Dir: "/w/ws/vendor/example.com/dep/p", Module: mod("example.com/dep", "")},
		}, "vendor:...", "./../olib/vendor/...", true, olib},
		// V8: a nested vendor directory is a folder of its module.
		{"/w/ws", "/w/olib/vendor/example.com/dep/q/vendor/...", []gotool.RawPackage{
			{ImportPath: "example.com/dep/q/vendor/example.com/z", Dir: "/w/ws/vendor/example.com/dep/q/vendor/example.com/z", Module: mod("example.com/dep", "")},
		}, "module:example.com/dep:q/vendor/...", "./../olib/vendor/example.com/dep/q/vendor/...", true, olib},
		// V12: only the nested module's packages, whose root the start lies above.
		{"/w/ws", "/w/olib/vendor/example.com/dep/...", []gotool.RawPackage{
			{ImportPath: "example.com/dep/sub/s", Dir: "/w/ws/vendor/example.com/dep/sub/s", Module: mod("example.com/dep/sub", "")},
		}, "vendor:example.com/dep/...", "./../olib/vendor/example.com/dep/...", true, olib},
		// The whole-element comparison, on a constructed input: example.com/de
		// is a prefix of example.com/dep as text, not by elements. The
		// package's import path is within its module's path, so §9.4's stop
		// for a package outside its module does not end it (ADR-0013).
		{"/w/ws", "/w/olib/vendor/example.com/dep/...", []gotool.RawPackage{
			{ImportPath: "example.com/de/p", Dir: "/w/ws/vendor/example.com/de/p", Module: mod("example.com/de", "")},
		}, "vendor:example.com/dep/...", "./../olib/vendor/example.com/dep/...", true, olib},
		// V23's comparison: VENDOR is not the vendor directory, byte for byte.
		{"/w/ws", "/w/olib/VENDOR/example.com/dep/...", []gotool.RawPackage{
			{ImportPath: "example.com/olib/VENDOR/example.com/dep/p", Dir: "/w/olib/VENDOR/example.com/dep/p", Module: mod("example.com/olib", "/w/olib")},
		}, "module:example.com/olib:VENDOR/example.com/dep/...", "./../olib/VENDOR/example.com/dep/...", true, olib},
		// V30's comparison: vendored is not vendor, by whole elements.
		{"/w/ws", "/w/olib/vendored/...", []gotool.RawPackage{
			{ImportPath: "example.com/olib/vendored/y", Dir: "/w/olib/vendored/y", Module: mod("example.com/olib", "/w/olib")},
		}, "module:example.com/olib:vendored/...", "./../olib/vendored/...", true, olib},
		// Run 13's unit half.
		{"/tmp/ws", "/private/tmp/ws/app/...", []gotool.RawPackage{
			{ImportPath: "example.com/app", Dir: "/private/tmp/ws/app", Module: mod("example.com/app", "/private/tmp/ws/app")},
			{ImportPath: "example.com/app/cmd/app", Dir: "/private/tmp/ws/app/cmd/app", Module: mod("example.com/app", "/private/tmp/ws/app")},
		}, "module:example.com/app:...", "./../../private/tmp/ws/app/...", false, nil},
	} {
		for i := range c.recs {
			c.recs[i].Match = []string{c.match}
		}
		got, locs, err := renderTarget(c.root, c.root, []string{c.match}, c.recs, newVendorScope(c.vendor, c.members), naming{})
		if err != nil {
			t.Errorf("root %s, %s: %v; want no refusal", c.root, c.match, err)
			continue
		}
		if !slices.Equal(got, []string{c.want}) {
			t.Errorf("root %s, %s: target %v, want [%s]", c.root, c.match, got, c.want)
		}
		var want []TargetLocation
		if c.loc != "" {
			want = []TargetLocation{{Target: c.want, RelativePath: &c.loc}}
		}
		if !sameLocations(locs, want) && !(len(locs) == 0 && len(want) == 0) {
			t.Errorf("root %s, %s: target_locations %s, want %s", c.root, c.match, showLocations(locs), showLocations(want))
		}
	}
	// D4 on fixed paths: a vendor directory holding another member's root,
	// the vendor directory itself included, refuses every `...` pattern into
	// it; a root beside it under a name beginning with vendor, a root inside
	// the member but not in its vendor directory, a pattern naming one
	// directory, and a pattern outside vendor mode are not refused.
	for _, c := range []struct {
		match   string
		members []string
		vendor  bool
		refused bool
	}{
		{"/w/olib/vendor/example.com/dep/...", []string{"/w/olib", "/w/olib/vendor/example.com/dep"}, true, true},
		{"/w/olib/vendor/example.com/other/...", []string{"/w/olib", "/w/olib/vendor/example.com/dep"}, true, true},
		{"/w/olib/vendor/...", []string{"/w/olib", "/w/olib/vendor"}, true, true},
		{"/w/olib/vendor/...", []string{"/w/olib", "/w/olib/vendorx"}, true, false},
		{"/w/olib/vendor/...", []string{"/w/olib", "/w/olib/sub"}, true, false},
		{"/w/olib/vendor/example.com/dep", []string{"/w/olib", "/w/olib/vendor/example.com/dep"}, true, false},
		{"/w/olib/vendor/example.com/dep/...", []string{"/w/olib", "/w/olib/vendor/example.com/dep"}, false, false},
	} {
		got := vendorRefusals("/w/ws", "/w/ws", []string{c.match}, newVendorScope(c.vendor, c.members))
		if (len(got) > 0) != c.refused {
			t.Errorf("%s with members %v, vendor mode %v: refused %v, want %v", c.match, c.members, c.vendor, got, c.refused)
		}
	}
}

// DEFECTS.md D32: a -modfile is applied, so the declared directives are its
// own, the file the graph used, whether the -modfile is in the environment or
// saved with `go env -w`. The main module the graph loaded is the -modfile's
// too, which is what makes its directives the right ones.
func TestDeclaredDirectivesAreTheAppliedModfiles(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for p, body := range map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.24\n",
		"alt/alt.mod":     "module example.com/altm\n\ngo 1.23\n",
		"cmd/app/main.go": "package main\n\nfunc main() {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	goenv := filepath.Join(t.TempDir(), "env")
	for _, c := range []struct {
		name, flags, saved string
	}{
		{"environment", "-modfile=alt/alt.mod", ""},
		{"go env -w", "", "GOFLAGS=-modfile=alt/alt.mod\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(goenv, []byte(c.saved), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("GOENV", goenv)
			t.Setenv("GOFLAGS", c.flags)
			res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
			if err != nil {
				t.Fatal(err)
			}
			if res.Context.DeclaredGo != "1.23" {
				t.Errorf("declared go %q, want the applied alt.mod's 1.23, not go.mod's 1.24", res.Context.DeclaredGo)
			}
			if m := moduleNamed(t, res, "example.com/altm"); !m.Main {
				t.Errorf("the graph's main module is not alt.mod's: %+v", m)
			}
		})
	}
}

// DEFECTS.md D33 rules the lexical reading: paths are read as spelled, as the
// toolchain reads them. Pinned: a workspace reached through a symlinked
// ancestor renders `./app/...` from its root and from inside the member, and,
// as the standing cost D33 records, a go.work naming its
// member by absolute path in one spelling, analysed from a directory spelled
// through a link within the same branch, records a second identity rather
// than the `./app/...` the other spelling records: its rendering lies outside
// the root, so it is labelled, with the rendering beside the label (ADR-0011).
func TestTargetReadsSymlinksLexically(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real, link := filepath.Join(base, "real"), filepath.Join(base, "link")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
	for p, body := range map[string]string{
		"ws/go.work":              "go 1.24\n\nuse " + filepath.Join(real, "ws", "app") + "\n",
		"ws/app/go.mod":           "module example.com/app\n\ngo 1.24\n",
		"ws/app/cmd/app/main.go":  "package main\n\nfunc main() {}\n",
		"rel/go.work":             "go 1.24\n\nuse ./app\n",
		"rel/app/go.mod":          "module example.com/app\n\ngo 1.24\n",
		"rel/app/cmd/app/main.go": "package main\n\nfunc main() {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(real, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(real, p), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ dir, pattern, want, loc string }{
		{filepath.Join(link, "rel"), "./app/...", "./app/...", ""},
		{filepath.Join(link, "rel", "app"), "./...", "./app/...", ""},
		{filepath.Join(real, "ws"), "./app/...", "./app/...", ""},
		// The standing cost: the same analysis, a second identity.
		{filepath.Join(link, "ws"), filepath.Join(real, "ws", "app") + "/...", "module:example.com/app:...", "./../../real/ws/app/..."},
	} {
		res, err := Collect(Options{Dir: c.dir, Patterns: []string{c.pattern}})
		if err != nil {
			t.Fatalf("from %s, %s: %v", c.dir, c.pattern, err)
		}
		if !slices.Equal(res.Target, []string{c.want}) {
			t.Errorf("from %s, %s: target %v, want [%s]", c.dir, c.pattern, res.Target, c.want)
		}
		var want []TargetLocation
		if c.loc != "" {
			want = []TargetLocation{{Target: c.want, RelativePath: &c.loc}}
		}
		if !sameLocations(res.TargetLocations, want) {
			t.Errorf("from %s, %s: target_locations %s, want %s", c.dir, c.pattern, showLocations(res.TargetLocations), showLocations(want))
		}
	}
}

// §9.4's order of target_locations: by label, then by relative path, a
// missing relative path first. It is reachable end to end only on another
// volume (Windows), so it is pinned here.
func TestTargetLocationsSortByLabelThenPathWithNoPathFirst(t *testing.T) {
	a, z := "./../a", "./../z"
	got := []TargetLocation{
		{Target: "module:m:y", RelativePath: &a},
		{Target: "module:m:x", RelativePath: &z},
		{Target: "module:m:x", RelativePath: nil},
		{Target: "module:m:x", RelativePath: &a},
	}
	slices.SortFunc(got, compareLocations)
	want := []TargetLocation{
		{Target: "module:m:x", RelativePath: nil},
		{Target: "module:m:x", RelativePath: &a},
		{Target: "module:m:x", RelativePath: &z},
		{Target: "module:m:y", RelativePath: &a},
	}
	if !sameLocations(got, want) {
		t.Errorf("sorted %s, want %s", showLocations(got), showLocations(want))
	}
}
