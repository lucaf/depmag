package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0013 (Proposed): the stops of the owner's ruling of 2026-12-11, each
// beside its nearest case that does not stop.
//
//	B   a package a filesystem-path pattern outside the analysis root
//	    matched itself, which the Go command places in a module its import
//	    path is not within (DEFECTS.md D68, kept; D5 keeps it for `...`
//	    patterns). At naming.
//	B'  the same condition for any other package the Go command lists, one
//	    only imported included (D25), in every command, after collection and
//	    configuration validation succeed and before a result is returned;
//	    with --tests=only, once over both listings.
//	C   a folder the label depends on is gone when DepMag looks.
//	F   such a folder leads somewhere else when DepMag looks again.
//	E1  no workspace member DepMag listed holds the pattern's start folder.
//	E2  the Go command reports, for a package the pattern matched, a
//	    workspace member DepMag did not list.
//
// The stops' wording is a draft for the owner, so the tests assert what a
// stop names and what it must not say (drStops), not whole messages. A case
// whose expected result differs from the earlier candidates' says which
// ruling changes it. Where ADR-0013 puts a question to the owner, the case
// asserts only what every option gives (drLabelOrStops).
//
// The branch's base is main, whose code has neither the label rule nor any
// stop but B on a pattern naming one directory: until the code round, the
// assertions main does not meet fail. ADR-0013 lists the failures measured.

// routeEnv clears what would change the Go command's mode and does not read
// the user's Go env file, the one GOENV names, since an empty variable does
// not override one saved with go env -w. It sets GOWORK to off outside a
// workspace, the toolchain to the local one and the proxy to off, and makes
// GOMODCACHE an empty folder of the test's own, which a builder that needs
// downloaded modules replaces, so that no test reads the user's module
// cache.
func routeEnv(t *testing.T, workspace bool) {
	t.Helper()
	for _, k := range []string{"GOFLAGS", "GOWORK", "GOOS", "GOARCH", "CGO_ENABLED",
		"GO111MODULE", "GOEXPERIMENT"} {
		t.Setenv(k, "")
	}
	t.Setenv("GOENV", "off")
	if !workspace {
		t.Setenv("GOWORK", "off")
	}
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOMODCACHE", t.TempDir())
}

// goIn runs the Go command in dir with the test's environment and extra.
func goIn(t *testing.T, dir string, extra []string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extra...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %s in %s: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
}

// movedList is the modules.txt text b with pkg listed as a package of the
// module whose package line is after.
func movedList(t *testing.T, b, pkg, after string) string {
	t.Helper()
	lines := strings.Split(b, "\n")
	lines = slices.DeleteFunc(lines, func(l string) bool { return l == pkg })
	i := slices.Index(lines, after)
	if i < 0 {
		t.Fatalf("modules.txt lists no package %s:\n%s", after, b)
	}
	return strings.Join(slices.Insert(lines, i+1, pkg), "\n")
}

// moveToModule changes the modules.txt in vendorDir: it lists pkg as a
// package of the module whose package line is after, and writes package
// name into vendorDir/pkg.
func moveToModule(t *testing.T, vendorDir, pkg, after, name string) {
	t.Helper()
	writeFiles(t, vendorDir, map[string]string{
		"modules.txt":            movedList(t, readFile(t, filepath.Join(vendorDir, "modules.txt")), pkg, after),
		pkg + "/" + name + ".go": "package " + name + "\n",
	})
}

// drCopyTree copies the folder src to dst.
func drCopyTree(t *testing.T, src, dst string) {
	t.Helper()
	if out, err := exec.Command("cp", "-R", src, dst).CombinedOutput(); err != nil {
		t.Fatalf("cp -R %s %s: %v\n%s", src, dst, err, out)
	}
}

// drRelink makes name a link to target, replacing the link there.
func drRelink(t *testing.T, name, target string) {
	t.Helper()
	if err := os.Remove(name); err != nil {
		t.Errorf("removing %s: %v", name, err)
	}
	if err := os.Symlink(target, name); err != nil {
		t.Errorf("linking %s to %s: %v", name, target, err)
	}
}

// drRuns runs depmag with args and returns its exit status and outputs.
func drRuns(args []string) (int, string, string) {
	var out, errb bytes.Buffer
	got := run(args, &out, &errb)
	return got, out.String(), errb.String()
}

// drListed asserts stop B' for a run of depmag with args: exit 2, nothing on
// standard output, the stop said once, naming pkg and the module the Go
// command lists it under, and naming no typed pattern, since the package
// need not have been matched by one.
func drListed(t *testing.T, args []string, pkg, module string) {
	t.Helper()
	got, out, stderr := drRuns(args)
	if got != exitError || out != "" {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none\nstderr: %s",
			args, got, len(out), exitError, stderr)
		return
	}
	for _, h := range []string{"DepMag stops", " " + pkg + " ", " " + module + ","} {
		if !strings.Contains(stderr, h) {
			t.Errorf("depmag %q: stderr\n%s\nwant it to contain %q", args, stderr, h)
		}
	}
	for _, n := range []string{"target pattern", "internal invariant", "cannot label", "by hand",
		"that load failed", "while DepMag ran", "[", ".test"} {
		if strings.Contains(stderr, n) {
			t.Errorf("depmag %q: stderr\n%s\nwant it not to contain %q", args, stderr, n)
		}
	}
	if strings.Count(stderr, "DepMag stops") > 1 {
		t.Errorf("depmag %q: stderr\n%s\nwant the stop said once", args, stderr)
	}
}

// drExitsZero asserts that depmag with args exits 0 with nothing on
// standard error.
func drExitsZero(t *testing.T, args ...string) {
	t.Helper()
	if got, _, stderr := drRuns(args); got != exitOK || stderr != "" {
		t.Errorf("depmag %q: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, stderr)
	}
}

// drLabelOrStops is the assertion for a case ADR-0013 puts to the owner
// (open question Q1): the run either exits 0 with target exactly label, or
// stops naming folder without claiming that anything changed while DepMag
// ran. It is never an internal invariant.
func drLabelOrStops(t *testing.T, pattern, label, folder string) {
	t.Helper()
	got, out, stderr := drRuns([]string{"surface", "--json", pattern})
	if got == exitOK {
		if stderr != "" || !strings.Contains(out, `"`+label+`"`) {
			t.Errorf("depmag surface %q: exit 0 with stderr %q, want target %q and nothing on stderr", pattern, stderr, label)
		}
		return
	}
	if got != exitError || out != "" || !strings.Contains(stderr, "DepMag stops") ||
		!strings.Contains(stderr, folder) || strings.Contains(stderr, "internal invariant") ||
		strings.Contains(stderr, "cannot label") {
		t.Errorf("depmag surface %q: exit %d, stderr\n%s\nwant target %q, or a stop naming %s", pattern, got, stderr, label, folder)
	}
	drNoChangeClaim(t, stderr)
}

// TestAPackageAPatternMatchedOutsideItsModuleStops: stop B on `...`
// patterns (D5) and on a pattern naming one directory (D68), on layout EDIT:
// a vendored MC whose vendor/modules.txt lists dep.example/q/sub under
// module dep.example/r. One message serves both kinds of pattern (D9.3);
// the first stopping pattern in typed order is named, and within a pattern
// the first failing package in byte order of import path (D14).
func TestAPackageAPatternMatchedOutsideItsModuleStops(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	// EDIT is built once and shared by the cases that use it (D18).
	edit := drVendored(t, "a.example/o")
	moveToModule(t, filepath.Join(edit, "vendor"), "dep.example/q/sub", "dep.example/r", "sub")
	t.Run("EDIT", func(t *testing.T) {
		drFrom(t, edit)
		for _, p := range []string{"../o/...", "../o/modcache/...", q + "/...", q + "/sub"} {
			drOutside(t, []string{p}, "1", "dep.example/q/sub", "dep.example/r")
		}
		// The position counts every typed pattern.
		drOutside(t, []string{"../o/modcache/dep.example/r@v1.0.0/...", "../o/..."}, "2", "dep.example/q/sub", "dep.example/r")
		drOutside(t, []string{"./m", "dep.example/r", q + "/sub"}, "3", "dep.example/q/sub", "dep.example/r")
	})
	t.Run("EDIT-two-stopping-patterns", func(t *testing.T) {
		// Both `...` patterns stop; the first typed is named, typed against
		// byte order so that byte order cannot pass for typed order.
		drFrom(t, edit)
		drOutside(t, []string{"../o/modcache/...", "../o/..."}, "1", "dep.example/q/sub", "dep.example/r")
	})
	t.Run("EDIT-nearest-patterns-that-do-not-stop", func(t *testing.T) {
		// On the same layout, a pattern that matched none of the packages
		// listed under another module is not stopped by B. B' stops the run
		// where such a package is listed at all, so the patterns here are
		// ones whose listing does not reach q/sub.
		drFrom(t, edit)
		drLabel(t, "../o/modcache/dep.example/r@v1.0.0/...", "module:a.example/o:modcache/dep.example/r@v1.0.0/...")
		drLabel(t, "../o/modcache/dep.example/r@v1.0.0", "module:dep.example/r:.")
	})
	t.Run("EDIT-two-packages", func(t *testing.T) {
		root := drVendored(t, "a.example/o")
		vd := filepath.Join(root, "vendor")
		// Both dep.example and dep.example/q/sub are listed under r. The Go
		// command lists q/sub before dep.example; byte order names
		// dep.example (D14).
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example", "dep.example/r", "dep")
		got := drStops(t, []string{"../o/modcache/..."}, "target pattern 1 ", " dep.example,", " dep.example/r,")
		if strings.Contains(got, "dep.example/q/sub") {
			t.Errorf("stderr\n%s\nwant only the first failing package in byte order named", got)
		}
	})
	t.Run("EDIT-B-before-C", func(t *testing.T) {
		// q is replaced by the directory third/q@v1, which the pattern
		// reaches through the link o/ql@1; the directory is removed after
		// the Go command ran, so the start folder is gone. Stop B comes
		// first (D14's order within a pattern).
		if filepath.Separator != '/' {
			t.Skip("the go wrapper is a shell script")
		}
		dir := drBuild(t, drLayout{vendor: true, cache: "gmc", mods: []drMod{
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}}},
			require:  []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0"},
			imports:  []string{"dep.example/q", "dep.example/q/sub", "dep.example/r"},
			modExtra: "\nreplace dep.example/q => ../../third/q@v1\n",
			links:    [][2]string{{"o/ql@1", "../third/q@v1"}},
			files: map[string]string{"third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n",
				"third/q@v1/q.go": "package q\n", "third/q@v1/sub/sub.go": "package sub\n"}})
		moveToModule(t, filepath.Join(dir, "w", "vendor"), "dep.example/q/sub", "dep.example/r", "sub")
		third := filepath.Join(dir, "third")
		mark := drSetGo(t, "rm -rf '"+third+"'", "list", "-deps")
		drOutside(t, []string{"../o/ql@1/..."}, "1", "dep.example/q/sub", "dep.example/r")
		drRan(t, mark, third)
	})
}

// TestTheParentModuleAssignmentTheGoCommandReportsIsUsed: layout EDITP, the
// limit the owner's ruling of 2026-12-11 states. vendor/modules.txt lists
// dep.example/q/sub under module dep.example, whose path the package's
// import path is within. Measured with go1.27.1 (ADR-0013): the Go command
// reports the package under module dep.example. DepMag uses that
// assignment: no stop, and the result attributes the package to
// dep.example. DepMag does not compare the vendor directory with the module
// sources (deferred).
func TestTheParentModuleAssignmentTheGoCommandReportsIsUsed(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	root := drVendored(t, "example.com/o")
	moveToModule(t, filepath.Join(root, "vendor"), "dep.example/q/sub", "dep.example", "sub")
	drLabel(t, "./m", "./m")
	drLabel(t, "../o/...", "module:example.com/o:...")
	drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
	drLabel(t, q+"/sub", "module:dep.example:q/sub")
	got, out, stderr := drRuns([]string{"who", "./m", "dep.example/q/sub"})
	if got != exitOK || stderr != "" || !strings.Contains(out, "dep.example") {
		t.Errorf("depmag who ./m dep.example/q/sub: exit %d, want 0 and nothing on stderr\nstdout: %s\nstderr: %s", got, out, stderr)
	}
}

// TestAnyListedPackageOutsideItsModuleStopsEveryCommand: stop B' (D25) on
// layout EDIT, whose target ./m lies inside the analysis root and only
// imports the package: surface in each test mode, impact and who stop and
// name the package and its module. Beside it, the same commands on the
// layout as vendored exit 0.
func TestAnyListedPackageOutsideItsModuleStopsEveryCommand(t *testing.T) {
	commands := [][]string{
		{"surface", "./m"}, {"surface", "--json", "./m"},
		{"surface", "--tests=include", "./m"}, {"surface", "--tests=only", "./m"},
		{"impact", "./m", "dep.example/q"}, {"who", "./m", "dep.example/q/sub"},
		// Named by its import path, inside the root: not stop B's form.
		{"surface", "./m", "dep.example/q/sub"},
	}
	clean := drVendored(t, "a.example/o")
	for _, args := range commands {
		drExitsZero(t, args...)
	}
	edit := drVendored(t, "a.example/o")
	moveToModule(t, filepath.Join(edit, "vendor"), "dep.example/q/sub", "dep.example/r", "sub")
	for _, args := range commands {
		drListed(t, args, "dep.example/q/sub", "dep.example/r")
	}
	t.Run("the-first-in-byte-order-is-named", func(t *testing.T) {
		root := drVendored(t, "a.example/o")
		vd := filepath.Join(root, "vendor")
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example", "dep.example/r", "dep")
		got, _, stderr := drRuns([]string{"surface", "./m"})
		if got != exitError || !strings.Contains(stderr, " dep.example ") || strings.Contains(stderr, "dep.example/q/sub") {
			t.Errorf("depmag surface ./m: exit %d, stderr\n%s\nwant a stop naming dep.example alone", got, stderr)
		}
	})
	// Where B' runs (the owner's answer A of 2026-12-11): after collection
	// and configuration validation succeed. A configuration error is
	// reported, not B'; so is a finding of graph-dependent validation.
	t.Run("a-configuration-error-comes-first", func(t *testing.T) {
		drFrom(t, edit)
		got, out, stderr := drRuns([]string{"surface", "--config", "./nope.json", "./m"})
		if got != exitError || out != "" || !strings.Contains(stderr, "nope.json") || strings.Contains(stderr, "DepMag stops") {
			t.Errorf("exit %d, stderr\n%s\nwant the configuration's error and not the stop", got, stderr)
		}
	})
	t.Run("a-finding-of-graph-dependent-validation-comes-first", func(t *testing.T) {
		drFrom(t, edit)
		writeFiles(t, edit, map[string]string{"cfg.json": `{"ownership":{"external":["example.com/m"]}}` + "\n"})
		t.Cleanup(func() { os.Remove(filepath.Join(edit, "cfg.json")) })
		const finding = "the ownership configuration cannot be applied to this target"
		// The mirror: on the layout as vendored the same configuration gives
		// the finding, so the configuration is what fails.
		drFrom(t, clean)
		writeFiles(t, clean, map[string]string{"cfg.json": `{"ownership":{"external":["example.com/m"]}}` + "\n"})
		t.Cleanup(func() { os.Remove(filepath.Join(clean, "cfg.json")) })
		for _, root := range []string{clean, edit} {
			drFrom(t, root)
			got, out, stderr := drRuns([]string{"surface", "--config", "./cfg.json", "./m"})
			if got != exitError || out != "" || !strings.Contains(stderr, finding) || strings.Contains(stderr, "DepMag stops") {
				t.Errorf("in %s: exit %d, stderr\n%s\nwant the validation's finding and not the stop", filepath.Base(filepath.Dir(root)), got, stderr)
			}
		}
		// Stop B, at naming, keeps its place before graph-dependent
		// validation (D54: today's order stands).
		drFrom(t, edit)
		drOutside(t, []string{"--config", "./cfg.json", "./m", "../o/modcache/dep.example/q@v1.0.0/sub"},
			"2", "dep.example/q/sub", "dep.example/r")
	})
}

// drTestOnlyDep builds a vendored MC whose m imports dep.example/t from a
// test file only, and returns w. With moved, vendor/modules.txt lists
// dep.example/t under module dep.example/r.
func drTestOnlyDep(t *testing.T, moved bool) string {
	t.Helper()
	dir := drBuild(t, drLayout{vendor: true, mods: []drMod{drQ,
		{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
		{"dep.example/t", "v1.0.0", "", map[string]string{"t.go": "package t\n"}}},
		require: []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0", "dep.example/t v1.0.0"},
		imports: []string{"dep.example/q", "dep.example/q/sub", "dep.example/r"},
		files: map[string]string{"w/m/main_test.go": "package main\n\nimport (\n\t\"testing\"\n\n" +
			"\t_ \"dep.example/t\"\n)\n\nfunc TestM(t *testing.T) {}\n"}})
	w := filepath.Join(dir, "w")
	if moved {
		moveToModule(t, filepath.Join(w, "vendor"), "dep.example/t", "dep.example/r", "t")
	}
	return w
}

// TestBPrimeCoversBothListingsOnce: with --tests=only DepMag takes two
// listings, one with the tests and one without, and B' is made once over
// both (the owner's answer A of 2026-12-11).
func TestBPrimeCoversBothListingsOnce(t *testing.T) {
	// A package only the listing with tests holds: --tests=include and
	// --tests=only stop; without tests the package is not listed and the
	// run exits 0.
	t.Run("a-package-only-the-test-listing-holds", func(t *testing.T) {
		drTestOnlyDep(t, false)
		for _, mode := range []string{"exclude", "include", "only"} {
			drExitsZero(t, "surface", "--tests="+mode, "./m")
		}
		drTestOnlyDep(t, true)
		drExitsZero(t, "surface", "--tests=exclude", "./m")
		for _, mode := range []string{"include", "only"} {
			drListed(t, []string{"surface", "--tests=" + mode, "./m"}, "dep.example/t", "dep.example/r")
		}
	})
	// A package only the listing without tests places outside its module.
	// The listing with tests holds every package the other holds, so no
	// layout at rest separates the two: the go wrapper changes
	// vendor/modules.txt after the listing with tests ran and before the
	// one without. The stop is B', said once, and not the wrapped failure
	// of the second load. The test controls the Go command's records this
	// way because a unit test of the check would need product code, which
	// this phase does not write.
	t.Run("a-package-only-the-listing-without-tests-places-outside", func(t *testing.T) {
		if filepath.Separator != '/' {
			t.Skip("the go wrapper is a shell script")
		}
		root := drVendored(t, "a.example/o")
		list := filepath.Join(root, "vendor", "modules.txt")
		writeFiles(t, filepath.Join(root, "vendor"), map[string]string{
			"modules.txt.moved": movedList(t, readFile(t, list), "dep.example/q/sub", "dep.example/r")})
		mark := drSetGo(t, "cp '"+list+".moved' '"+list+"'", "list", "-deps", "-test")
		drListed(t, []string{"surface", "--tests=only", "./m"}, "dep.example/q/sub", "dep.example/r")
		drRan(t, mark, "")
	})
}

// drVariant builds D53's layout as a single vendored module and returns m:
// m's package p has an external test importing dep.example/q, and q imports
// p, so the listing with tests holds q only as a copy built for p's test.
func drVariant(t *testing.T) string {
	t.Helper()
	const qMod = "module dep.example/q\n\ngo 1.25\n\nrequire example.com/m v0.0.0\n"
	const qGo = "package q\n\nimport _ \"example.com/m/p\"\n"
	q := drMod{"dep.example/q", "v1.0.0", qMod, map[string]string{"q.go": qGo}}
	r := drMod{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}}
	self := drMod{"example.com/m", "v0.0.0", "module example.com/m\n\ngo 1.25\n", map[string]string{"p/p.go": "package p\n"}}
	dir := drBuild(t, drLayout{cache: "gmc", mods: []drMod{q, r, self},
		require: []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0"},
		imports: []string{"example.com/m/p", "dep.example/r"},
		files: map[string]string{
			"w/m/p/p.go":       "package p\n",
			"w/m/p/p_test.go":  "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) {}\n",
			"w/m/p/px_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\t_ \"dep.example/q\"\n)\n\nfunc TestX(t *testing.T) {}\n",
		}})
	m := filepath.Join(dir, "w", "m")
	t.Setenv("GOWORK", "off")
	goIn(t, m, nil, "mod", "vendor")
	drFrom(t, m)
	return m
}

// TestAPackageListedOnlyAsATestCopyIsRecognised (D53): a package the Go
// command lists only as a copy built for a test is checked by the import
// path of the package it is a copy of, taken from the records' structured
// fields and never from the bracketed name (§10.3). The generated test
// program and a package's tests written as a separate package are not
// packages of any module path and are left out: the layout as vendored
// exits 0 in every mode.
func TestAPackageListedOnlyAsATestCopyIsRecognised(t *testing.T) {
	drVariant(t)
	for _, mode := range []string{"exclude", "include", "only"} {
		drExitsZero(t, "surface", "--tests="+mode, "./p")
	}
	m := drVariant(t)
	moveToModule(t, filepath.Join(m, "vendor"), "dep.example/q", "dep.example/r", "q")
	// The copy's source is q's own: restore the import that makes it a copy.
	writeFiles(t, filepath.Join(m, "vendor"), map[string]string{
		"dep.example/q/q.go": "package q\n\nimport _ \"example.com/m/p\"\n"})
	// Without tests nothing imports q, so it is not listed.
	drExitsZero(t, "surface", "--tests=exclude", "./p")
	for _, mode := range []string{"include", "only"} {
		drListed(t, []string{"surface", "--tests=" + mode, "./p"}, "dep.example/q", "dep.example/r")
	}
}

// TestAFolderTheLabelDependsOnThatIsGoneStops: stop C under the owner's
// ruling of 2026-12-11, which keeps the check for the folders the label
// depends on. A folder is moved aside after the Go command listed the
// packages and restored when the case ends. The layouts and case names are
// the earlier candidates'; an expectation that differs from theirs says
// which ruling changes it.
func TestAFolderTheLabelDependsOnThatIsGoneStops(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("the go wrapper is a shell script")
	}
	// Two layouts, each built once (D18): MC with olink linking to o, and
	// MCLK with glink linking to gmc.
	mc := drBuild(t, drLayout{links: [][2]string{{"olink", "o"}}})
	mclk := drBuild(t, drLayout{cache: "gmc", links: [][2]string{{"o/mc", "../gmc"}, {"glink", "gmc"}}})
	use := func(t *testing.T, dir, cache, gone string) string {
		t.Helper()
		t.Setenv("GOMODCACHE", cache)
		drFrom(t, filepath.Join(dir, "w"))
		t.Cleanup(func() {
			if err := os.Rename(gone+".gone", gone); err != nil {
				t.Errorf("restoring %s after the case: %v", gone, err)
			}
		})
		return drSetGo(t, "mv '"+gone+"' '"+gone+".gone'", "list", "-deps")
	}
	mcCache := filepath.Join(mc, "o", "modcache")
	olCache := filepath.Join(mc, "olink", "modcache")
	mcQ := filepath.Join(mcCache, "dep.example", "q@v1.0.0")
	gmc := filepath.Join(mclk, "gmc")
	// The start folder is gone: every label depends on it.
	t.Run("MC-q-removed-held-as-written", func(t *testing.T) {
		mark := use(t, mc, mcCache, mcQ)
		drStops(t, []string{"../o/modcache/dep.example/q@v1.0.0/..."}, "target pattern 1 ", mcQ)
		drRan(t, mark, mcQ)
	})
	t.Run("MCLK-gmc-removed", func(t *testing.T) {
		mark := use(t, mclk, gmc, gmc)
		drStops(t, []string{"../o/mc/dep.example/q@v1.0.0/..."}, "target pattern 1 ",
			filepath.Join(mclk, "o", "mc", "dep.example", "q@v1.0.0"))
		drRan(t, mark, gmc)
	})
	// Changed by the ruling of 2026-12-11 ("Keep D24 for folder and
	// workspace facts the outside-target label depends on"): q's folder,
	// as written, lies below the start folder, with no link between, so it
	// cannot hold the start folder and the label does not depend on it.
	// The earlier candidates stopped here (D24 as first ruled).
	t.Run("MC-q-removed-below-the-start", func(t *testing.T) {
		for _, c := range [][2]string{
			{"../o/modcache/...", "module:example.com/o:modcache/..."},
			{"../o/modcache/dep.example/...", "module:example.com/o:modcache/dep.example/..."},
			{"../o/.../sub", "module:example.com/o:.../sub"},
			{"../o/...", "module:example.com/o:..."},
		} {
			t.Run(c[0], func(t *testing.T) {
				mark := use(t, mc, mcCache, mcQ)
				drLabel(t, c[0], c[1])
				drRan(t, mark, mcQ)
			})
		}
	})
	// Open question Q1 of ADR-0013: the Go command reported q's folder
	// through olink, and olink is gone, so DepMag cannot tell whether q's
	// folder held the start folder. With olink in place the first pattern
	// is named by q's module and the other two by the member. The cases
	// assert what every option gives.
	t.Run("MCOL-olink-removed", func(t *testing.T) {
		olink := filepath.Join(mc, "olink")
		q := filepath.Join(olCache, "dep.example", "q@v1.0.0")
		for _, c := range [][3]string{
			{"C", "../o/modcache/dep.example/q@v1.0.0/...", "module:example.com/o:modcache/dep.example/q@v1.0.0/..."},
			{"member-form-pattern", "../o/modcache/...", "module:example.com/o:modcache/..."},
			{"held-by-o", "../o/...", "module:example.com/o:..."},
		} {
			t.Run(c[0], func(t *testing.T) {
				mark := use(t, mc, olCache, olink)
				drLabelOrStops(t, c[1], c[2], q)
				drRan(t, mark, olink)
			})
		}
	})
	// The mirrors: the same spellings with nothing moved keep their labels.
	t.Run("intact", func(t *testing.T) {
		t.Setenv("GOMODCACHE", olCache)
		drFrom(t, filepath.Join(mc, "w"))
		drLabel(t, "../o/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
		for _, cache := range []string{filepath.Join(mclk, "glink"), filepath.Join(mclk, "o", "mc")} {
			t.Setenv("GOMODCACHE", cache)
			drFrom(t, filepath.Join(mclk, "w"))
			drLabel(t, "../o/mc/...", "module:example.com/o:mc/...")
		}
	})
}

// TestAFolderTheLabelDependsOnThatLeadsElsewhereStops: stop F (D27), kept
// for the folders the label depends on. The start folder, looked up before
// the Go command lists the packages, is looked up again at naming; where it
// then leads somewhere else the run stops, and may say that it changed
// while DepMag ran, since the two lookups establish it.
func TestAFolderTheLabelDependsOnThatLeadsElsewhereStops(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("the go wrapper is a shell script")
	}
	t.Run("MCLK-relinked-to-a-copy", func(t *testing.T) {
		dir := drBuild(t, drLayout{cache: "gmc", links: [][2]string{{"o/mc", "../gmc"}}})
		drCopyTree(t, filepath.Join(dir, "gmc"), filepath.Join(dir, "gmc2"))
		mc := filepath.Join(dir, "o", "mc")
		// The mirror: with the link as built the pattern is labelled.
		drLabel(t, "../o/mc/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		t.Cleanup(func() { drRelink(t, mc, "../gmc") })
		mark := drSetGo(t, "rm '"+mc+"' && ln -s ../gmc2 '"+mc+"'", "list", "-deps")
		drStops(t, []string{"../o/mc/dep.example/q@v1.0.0/..."}, "target pattern 1 ",
			filepath.Join(mc, "dep.example", "q@v1.0.0"))
		drRan(t, mark, "")
	})
	// Vendor mode with no module cache at all: a folder that never existed
	// is not a change, and no label depends on it.
	t.Run("vendored-without-a-module-cache", func(t *testing.T) {
		dir := drBuild(t, drLayout{vendor: true, cache: "gmc"})
		t.Setenv("GOMODCACHE", filepath.Join(dir, "nocache"))
		drLabel(t, "../o/...", "module:example.com/o:...")
	})
	// The stated limit (D20, D27's "Still not caught"): q's replacement
	// folder, which DepMag learns of only from the Go command's output, is
	// reached through olink, re-pointed to a copy while the folder keeps
	// existing. Nothing DepMag looked up before the listing changed, so the
	// run is not stopped; the label follows the folders as DepMag finds
	// them, by the member's form.
	t.Run("replacement-link-re-pointed-is-not-caught", func(t *testing.T) {
		dir := drBuild(t, drLayout{cache: "gmc", files: map[string]string{
			"o/third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n", "o/third/q@v1/q.go": "package q\n",
			"o/third/q@v1/sub/sub.go": "package sub\n"},
			modExtra: "\nreplace dep.example/q => ../../olink/third/q@v1\n",
			links:    [][2]string{{"olink", "o"}}})
		drCopyTree(t, filepath.Join(dir, "o"), filepath.Join(dir, "ocopy"))
		olink := filepath.Join(dir, "olink")
		t.Cleanup(func() { drRelink(t, olink, "o") })
		mark := drSetGo(t, "rm '"+olink+"' && ln -s ocopy '"+olink+"'", "list", "-deps")
		drLabel(t, "../o/third/q@v1/...", "module:example.com/o:third/q@v1/...")
		drRan(t, mark, "")
	})
}

// TestWorkspaceRecordsTheLabelDependsOnThatDisagreeStop: stops E1 and E2,
// at naming, for the workspace facts the label depends on (the owner's
// answer of 2026-12-11: "E2 belongs at naming, limited to workspace facts
// the label depends on"). go.work gains use ../o after DepMag listed the
// members and before the Go command lists the packages. The stops report
// what DepMag observed, not an internal invariant.
func TestWorkspaceRecordsTheLabelDependsOnThatDisagreeStop(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("the go wrapper is a shell script")
	}
	gains := func(t *testing.T, work, before string) {
		t.Helper()
		t.Cleanup(func() {
			if err := os.WriteFile(work, []byte(before), 0o644); err != nil {
				t.Errorf("restoring go.work after the case: %v", err)
			}
		})
		mark := drSetGo(t, "printf 'use ../o\\n' >> '"+work+"'", "list", "-m", "-json")
		t.Cleanup(func() {
			drRan(t, mark, "")
			if !strings.Contains(readFile(t, work), "\nuse ../o\n") {
				t.Errorf("go.work does not use ../o after the run:\n%s", readFile(t, work))
			}
		})
	}
	// One layout, shared by the two stopping cases (D18).
	dir := drBuild(t, drLayout{work: "use ./m\n"})
	work := filepath.Join(dir, "w", "go.work")
	before := readFile(t, work)
	// E1: the pattern's packages are q's, whose folder does not hold the
	// start folder, and no member DepMag listed holds it.
	t.Run("E1-no-listed-member-holds-the-start-folder", func(t *testing.T) {
		gains(t, work, before)
		drStops(t, []string{"../o/modcache/..."}, "target pattern 1 ", filepath.Join(dir, "o", "modcache"))
	})
	// E2: the pattern matched o's package, which the Go command reports
	// as a workspace member's; DepMag did not list that member.
	t.Run("E2-a-matched-package-of-a-member-not-listed", func(t *testing.T) {
		gains(t, work, before)
		drStops(t, []string{"../o/..."}, "target pattern 1 ", "example.com/o")
	})
	// Changed by the owner's answer of 2026-12-11: E2 is limited to the
	// workspace facts a label depends on. Here no pattern lies outside the
	// analysis root and the new member's package is only imported, so no
	// label depends on the member list and the run is not stopped. The
	// earlier candidates stopped here (D37 as first ruled).
	t.Run("imported-only-member-with-no-pattern-outside-the-root", func(t *testing.T) {
		dir := drBuild(t, drLayout{work: "use ./m\n",
			modExtra: "\nrequire example.com/o v0.0.0\n\nreplace example.com/o => ../../o\n",
			imports:  []string{"dep.example/q", "dep.example/q/sub", "example.com/o"}})
		work := filepath.Join(dir, "w", "go.work")
		before := readFile(t, work)
		drLabels(t, []string{"./m"}, "./m")
		gains(t, work, before)
		drLabels(t, []string{"./m"}, "./m")
	})
}
