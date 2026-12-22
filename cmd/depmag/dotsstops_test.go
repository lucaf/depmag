package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0013 (Accepted): the two stops about a package the Go command places
// in a module its import path is not within, each beside its nearest case
// that does not stop, on stable projects: no test here changes a layout
// while DepMag runs (the owner's ruling of 2026-12-11).
//
//	B   a package a filesystem-path pattern outside the analysis root
//	    matched itself (DEFECTS.md D68 for a pattern naming one directory;
//	    D5 for `...` patterns, the vendor rule's included). At naming, before
//	    the pattern is named and before graph-dependent validation.
//	B'  the same condition for any other package the Go command lists, one
//	    only imported included (D25), in every command, once, after every
//	    collection the run takes and graph-dependent validation succeed and
//	    immediately before the result is returned, so before impact and who
//	    handle their subjects.
//
// Both wordings are approved (B: D17 of the records ADR-0013 cites and the
// owner's answer of 2026-12-11; B': the owner's decision of 2026-12-12) and
// are pinned whole, with nothing on standard output (drOutside, drListed).
//
// Where the naming rules give no label for a pattern the Go command
// accepted, ADR-0013 keeps an internal consistency guard. No layout the Go
// command accepts reached it with go1.27.1
// (TestAPatternAboveEveryMemberIsTheGoCommandsRefusal), so its test is a
// unit test with controlled records, which needs product code and is the
// code round's. The same holds for an error met only in the second
// collection of --tests=only: on a stable project the listing with tests
// holds every package the other holds.
//
// The code round's base, b533899, had B only for a pattern naming one
// directory, with other words, and had no B': there the assertions it did
// not meet failed, and the code round's implementation, on main since
// 717dcff, makes each pass. ADR-0013 lists the failures measured. In the
// comments below, "main" is that base, b533899.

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
	requireGoflags(t, "")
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

// drRuns runs depmag with args and returns its exit status and outputs.
func drRuns(args []string) (int, string, string) {
	var out, errb bytes.Buffer
	got := run(args, &out, &errb)
	return got, out.String(), errb.String()
}

// drListedSaid is the message of stop B', for a package no outside pattern
// need have matched: B's words for the same relationship, with no pattern named, since
// the package need not have been matched by one (the owner's decision of
// 2026-12-12: "Approve with B's verb. Use the same wording for the same
// package-to-module relationship.").
func drListedSaid(pkg, module string) string {
	return "depmag: DepMag stops: the Go command places package " + pkg + " in module " + module +
		", and the package's import path is not within that module's path: it neither " +
		"equals it nor begins with it followed by a slash\n"
}

// drListed asserts that depmag with args stops with exactly the message
// of stop B', exit 2 with nothing on standard output.
func drListed(t *testing.T, args []string, pkg, module string) {
	t.Helper()
	got, out, stderr := drRuns(args)
	if got != exitError || out != "" {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, len(out), exitError)
	}
	if want := drListedSaid(pkg, module); stderr != want {
		t.Errorf("depmag %q: stderr\n%q\nwant\n%q", args, stderr, want)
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

// drListing is the Go command's answer to a listing the test asked of it:
// whether it refused, what it wrote, and the records it gave where it did
// not refuse.
type drListing struct {
	refused bool
	stdout  string
	stderr  string
	records []drRecord
}

// drRecord is the part of a `go list -json` record drListing reads.
type drRecord struct {
	ImportPath string
	Module     *struct{ Path string }
}

// places reports whether a record of l places package pkg in module module.
func (l drListing) places(pkg, module string) bool {
	return slices.ContainsFunc(l.records, func(r drRecord) bool {
		return r.ImportPath == pkg && r.Module != nil && r.Module.Path == module
	})
}

// drGoList asks the Go command for the listing DepMag takes without tests
// for patterns, as DepMag asks it (collect.Collect): `go list -pgo=off -deps
// -json` and the patterns, run by the go found on PATH, in the working
// directory, with the test's environment and the settings DepMag imposes
// on it: GOOS, GOARCH and CGO_ENABLED as the Go command reports them,
// GOFLAGS=-mod=mode, the module mode §9.3 gives the layout, and in a
// workspace an -overlay that replaces the workspace's checksum file by
// itself, or deletes it where it does not exist. It tells the test what the
// Go command does on this layout, so that the test never decides from a Go
// version.
func drGoList(t *testing.T, mode string, patterns []string) drListing {
	t.Helper()
	goenv := func(name string) string {
		out, err := exec.Command("go", "env", name).Output()
		if err != nil {
			t.Fatalf("go env %s: %v", name, err)
		}
		return strings.TrimSpace(string(out))
	}
	args := []string{"list"}
	if work := goenv("GOWORK"); work != "" && work != "off" {
		sum, replacement := work+".sum", work+".sum"
		if _, err := os.Lstat(sum); errors.Is(err, fs.ErrNotExist) {
			replacement = ""
		} else if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(map[string]map[string]string{"Replace": {sum: replacement}})
		if err != nil {
			t.Fatal(err)
		}
		overlay := filepath.Join(t.TempDir(), "sum.json")
		if err := os.WriteFile(overlay, data, 0o644); err != nil {
			t.Fatal(err)
		}
		args = append(args, "-overlay="+overlay)
	}
	args = append(append(args, "-pgo=off", "-deps", "-json"), patterns...)
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOOS="+goenv("GOOS"), "GOARCH="+goenv("GOARCH"),
		"CGO_ENABLED="+goenv("CGO_ENABLED"), "GOFLAGS=-mod="+mode)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("go %s: %v", strings.Join(args, " "), err)
	}
	l := drListing{refused: err != nil, stdout: stdout.String(), stderr: stderr.String()}
	if l.refused {
		return l
	}
	dec := json.NewDecoder(&stdout)
	for {
		var r drRecord
		if err := dec.Decode(&r); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("go %s: decoding its records: %v", strings.Join(args, " "), err)
		}
		l.records = append(l.records, r)
	}
	return l
}

// drModuleRefusal is the Go command's refusal of the EDIT layouts that list
// under r every package of a module the pattern reaches, measured with
// go1.26.8: "directory ../o/modcache/dep.example@v1.0.0 is contained in a
// module that is not one of the workspace modules listed in go.work". With
// go1.27.1 the Go command accepts the same listings (measured).
const drModuleRefusal = "is contained in a module that is not one of the workspace modules listed in go.work"

// drOutsideOrRefused is drOutside on a vendored layout whose listing the Go
// command may refuse. The test first asks the Go command for the listing
// (drGoList), and then:
//   - where the Go command refuses it with drModuleRefusal and writes no
//     record, DepMag reports that refusal: exit 2, nothing on standard
//     output, and the Go command's words after the command DepMag ran (§9:
//     "on a non-zero exit DepMag reads none of the records `go list` printed
//     on standard output, and exits 2 with no result");
//   - where the Go command accepts it and places pkg in module, DepMag stops
//     with B, exactly as drOutside asserts (§9.4, the second of the three
//     cases in which a run stops);
//   - anything else fails the test.
//
// The refusal is compared whole. DepMag may rewrite a path in a message it
// passes on (§9.4: "An error message may show any of these paths, whole or
// rewritten"); this refusal names relative paths only (measured with
// go1.26.8), so DepMag passes it on unchanged. Were it ever to name a path
// DepMag rewrites, the comparison would fail, not pass.
//
// args are a command and its patterns, with no flag.
func drOutsideOrRefused(t *testing.T, args []string, n, pkg, module string) {
	t.Helper()
	patterns := args[1:]
	l := drGoList(t, "vendor", patterns)
	switch {
	case l.refused && l.stdout == "" && strings.Contains(l.stderr, drModuleRefusal):
		got, out, stderr := drRuns(args)
		want := "depmag: go list -pgo=off -deps -json " + strings.Join(patterns, " ") + ": " +
			strings.TrimSpace(l.stderr) + "\n"
		if got != exitError || out != "" || stderr != want {
			t.Errorf("depmag %q, where the Go command refuses the listing: exit %d, %d bytes on stdout, stderr\n%q\nwant exit %d, none, and\n%q",
				args, got, len(out), stderr, exitError, want)
		}
	case !l.refused && l.places(pkg, module):
		drOutside(t, args, n, pkg, module)
	default:
		t.Errorf("go list %q: neither the refusal %q nor a record placing %s in module %s\nrefused: %v\nstderr: %s",
			patterns, drModuleRefusal, pkg, module, l.refused, l.stderr)
	}
}

// TestAPackageAPatternMatchedOutsideItsModuleStops: stop B on `...`
// patterns (D5) and on a pattern naming one directory (D68), on layout EDIT:
// a vendored MC whose vendor/modules.txt lists dep.example/q/sub under
// module dep.example/r. One message serves both kinds of pattern (D9.3);
// patterns are taken in typed order and the first that stops ends the run,
// and within a pattern the first failing package in byte order of import
// path is named (D14). go1.26.8 refuses the listings of five calls, where a
// module is left with no package of its own in vendor/modules.txt, and
// those calls assert the refusal there (drOutsideOrRefused).
// EDIT-two-packages-one-left, on a layout both go1.26.8 and go1.27.1
// accept, pins typed order, and within a pattern it catches naming the
// first failing package listed instead of the first in byte order; it does
// not tell byte order from the last listed or the shortest path first.
// In this test those two are caught only by subtests whose listings
// go1.26.8 refuses, so with go1.26.8 this test does not catch them.
func TestAPackageAPatternMatchedOutsideItsModuleStops(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	// EDIT is built once and shared by the cases that use it (D18).
	edit := drVendored(t, "a.example/o")
	moveToModule(t, filepath.Join(edit, "vendor"), "dep.example/q/sub", "dep.example/r", "sub")
	t.Run("EDIT", func(t *testing.T) {
		drFrom(t, edit)
		// The last is a pattern naming one directory, reached through the
		// module cache.
		for _, p := range []string{"../o/modcache/...", q + "/...", q + "/sub"} {
			drOutside(t, []string{"surface", p}, "1", "dep.example/q/sub", "dep.example/r")
		}
		// ../o/... starts above the module cache and matched versioned
		// dependencies: the cache stop comes before B (the owner's answer
		// Q3 of 2026-12-15), alone and typed second.
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example", "dep.example v1.0.0")
		drCacheStop(t, []string{"surface", "../o/modcache/dep.example/r@v1.0.0/...", "../o/..."}, "2", "../o/...", "dep.example", "dep.example v1.0.0")
		// The position counts every typed pattern.
		drOutside(t, []string{"surface", "../o/modcache/dep.example/r@v1.0.0/...", "../o/modcache/..."}, "2", "dep.example/q/sub", "dep.example/r")
		drOutside(t, []string{"surface", "./m", "dep.example/r", q + "/sub"}, "3", "dep.example/q/sub", "dep.example/r")
	})
	t.Run("EDIT-every-command-and-test-mode", func(t *testing.T) {
		// The stop is the same in every command and test mode. With
		// --tests=only DepMag lists the packages twice; the stop is said
		// once, in B's words, and is not reported as a failure of the
		// second load.
		drFrom(t, edit)
		for _, args := range [][]string{
			{"surface", "--json", q + "/..."}, {"surface", "--tests=include", q + "/..."},
			{"surface", "--tests=only", q + "/..."}, {"surface", "--tests=only", q + "/sub"},
			{"impact", q + "/...", "dep.example/r"}, {"who", q + "/...", "dep.example/r"},
		} {
			drOutside(t, args, "1", "dep.example/q/sub", "dep.example/r")
		}
	})
	t.Run("EDIT-two-stopping-patterns", func(t *testing.T) {
		// Both `...` patterns stop on the same package; the position named
		// is the first typed pattern's, in each order. EDIT-two-packages
		// below gives each pattern its own package.
		drFrom(t, edit)
		drOutside(t, []string{"surface", "../o/modcache/...", q + "/..."}, "1", "dep.example/q/sub", "dep.example/r")
		drOutside(t, []string{"surface", q + "/...", "../o/modcache/..."}, "1", "dep.example/q/sub", "dep.example/r")
		// With ../o/..., which starts above the module cache, the cache
		// stop comes before B in each order (the owner's answer Q3 of
		// 2026-12-15) and names its own pattern's position.
		drCacheStop(t, []string{"surface", "../o/modcache/...", "../o/..."}, "2", "../o/...", "dep.example", "dep.example v1.0.0")
		drCacheStop(t, []string{"surface", "../o/...", "../o/modcache/..."}, "1", "../o/...", "dep.example", "dep.example v1.0.0")
	})
	t.Run("EDIT-nearest-patterns-that-do-not-stop", func(t *testing.T) {
		// On the same layout, a pattern that matched none of the packages
		// placed in another module is not stopped by B. B' stops the run
		// where such a package is listed at all, so the patterns here are
		// ones whose listing does not reach q/sub.
		drFrom(t, edit)
		drLabel(t, "../o/modcache/dep.example/r@v1.0.0/...", "module:a.example/o:modcache/dep.example/r@v1.0.0/...")
		drLabel(t, "../o/modcache/dep.example/r@v1.0.0", "module:dep.example/r:.")
		// The nearest: q's own folder, the folder q/sub lies in. Its
		// listing holds q alone, which lies within its module.
		drLabel(t, "../o/modcache/dep.example/q@v1.0.0", "module:dep.example/q:.")
	})
	t.Run("EDIT-two-packages", func(t *testing.T) {
		root := drVendored(t, "a.example/o")
		vd := filepath.Join(root, "vendor")
		// Both dep.example and dep.example/q/sub are placed in r. The Go
		// command lists q/sub before dep.example for this pattern (measured
		// with go1.27.1, ADR-0013), so the first failing package listed is
		// q/sub; byte order of import path names dep.example (D14).
		// go1.26.8 refuses the listings of the next three assertions, each
		// of which reaches dep.example's folder, and DepMag reports the
		// refusal (drOutsideOrRefused).
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example", "dep.example/r", "dep")
		drOutsideOrRefused(t, []string{"surface", "../o/modcache/..."}, "1", "dep.example", "dep.example/r")
		// Two stopping patterns with different packages, in each typed
		// order: the first typed pattern's own package is named.
		const d = "../o/modcache/dep.example@v1.0.0"
		const q = "../o/modcache/dep.example/q@v1.0.0"
		drOutsideOrRefused(t, []string{"surface", q + "/sub", d}, "1", "dep.example/q/sub", "dep.example/r")
		drOutsideOrRefused(t, []string{"surface", d, q + "/sub"}, "1", "dep.example", "dep.example/r")
		// A stop at naming comes before B' (the owner's answer A): the
		// pattern's package, q/sub, is named with its pattern, although
		// dep.example, only imported here, comes first in byte order.
		drOutside(t, []string{"surface", "./m", q + "/sub"}, "2", "dep.example/q/sub", "dep.example/r")
	})
	t.Run("EDIT-two-packages-one-left", func(t *testing.T) {
		// EDIT-two-packages with one more package, dep.example/keep, left
		// listed under module dep.example, so that the module keeps a
		// package of its own in vendor/modules.txt. go1.26.8 and go1.27.1
		// both accept these listings (measured), so what this subtest pins
		// is asserted on every toolchain that does, and a Go command that
		// refused one fails the test. The Go command lists q/sub before
		// dep.example for the first pattern (measured with both): byte
		// order of import path names dep.example (§9.4: "within one pattern
		// the package named is the first in byte order of import path");
		// of two stopping patterns the first typed is named (§9.4:
		// "patterns are taken in typed order and the first that stops ends
		// the run"). There dep.example is also the last failing package
		// listed and the shorter path, so of the first listed, the last
		// listed and the shortest, only the first listed fails it.
		dir := drBuild(t, drLayout{vendor: true, oMod: "a.example/o", mods: []drMod{drQ,
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
			{"dep.example", "v1.0.0", "", map[string]string{"dep.go": "package dep\n", "keep/keep.go": "package keep\n"}}},
			require: []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0", "dep.example v1.0.0"},
			imports: []string{"dep.example/q", "dep.example/q/sub", "dep.example/r", "dep.example", "dep.example/keep"}})
		vd := filepath.Join(dir, "w", "vendor")
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example", "dep.example/r", "dep")
		const d = "../o/modcache/dep.example@v1.0.0"
		const q = "../o/modcache/dep.example/q@v1.0.0"
		drOutside(t, []string{"surface", "../o/modcache/..."}, "1", "dep.example", "dep.example/r")
		drOutside(t, []string{"surface", q + "/sub", d}, "1", "dep.example/q/sub", "dep.example/r")
		drOutside(t, []string{"surface", d, q + "/sub"}, "1", "dep.example", "dep.example/r")
	})
	t.Run("EDIT-the-first-listed-is-first-in-byte-order", func(t *testing.T) {
		// dep.example/q and dep.example/q/sub are placed in r, and the Go
		// command lists q first (measured with go1.27.1, ADR-0013): with
		// the case above, neither the first nor the last failing package
		// listed passes for the first in byte order. go1.26.8 refuses the
		// listing, and DepMag reports the refusal (drOutsideOrRefused).
		root := drVendored(t, "a.example/o")
		vd := filepath.Join(root, "vendor")
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example/q", "dep.example/r", "q")
		drOutsideOrRefused(t, []string{"surface", "../o/modcache/dep.example/q@v1.0.0/..."}, "1", "dep.example/q", "dep.example/r")
	})
	t.Run("EDIT-two-unrelated-packages", func(t *testing.T) {
		// dep.example/a/z and dep.example/b are placed in r. Neither path
		// begins the other, and the first in byte order, a/z, is the
		// longer: the shortest path first would name b. go1.26.8 refuses
		// the listing, and DepMag reports the refusal (drOutsideOrRefused).
		drUnrelated(t)
		drOutsideOrRefused(t, []string{"surface", "../o/modcache/dep.example/..."}, "1", "dep.example/a/z", "dep.example/r")
	})
	// The one-directory stop through a directory replacement: q is replaced
	// by the directory third/q@v1. As vendored, the directory is labelled;
	// with q/sub listed under r, it stops.
	t.Run("through-a-replacement", func(t *testing.T) {
		dir := drBuild(t, drLayout{vendor: true, cache: "gmc", mods: []drMod{
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}}},
			require:  []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0"},
			imports:  []string{"dep.example/q", "dep.example/q/sub", "dep.example/r"},
			modExtra: "\nreplace dep.example/q => ../../third/q@v1\n",
			files: map[string]string{"third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n",
				"third/q@v1/q.go": "package q\n", "third/q@v1/sub/sub.go": "package sub\n"}})
		drLabel(t, "../third/q@v1/sub", "module:dep.example/q:sub")
		moveToModule(t, filepath.Join(dir, "w", "vendor"), "dep.example/q/sub", "dep.example/r", "sub")
		drOutside(t, []string{"surface", "../third/q@v1/sub"}, "1", "dep.example/q/sub", "dep.example/r")
		drLabel(t, "../third/q@v1", "module:dep.example/q:.")
	})
	// B on a `...` pattern the vendor rule labels (ADR-0012), on D68's
	// layout: o/vendor/other.example/z is listed under corp.example/y. At
	// main the first pattern exits 0 with the label vendor:other.example/...
	// (measured, ADR-0013). Beside it, the pattern into y's own folder in
	// that vendor directory matches no such package and keeps its label.
	t.Run("a-vendor-rule-pattern", func(t *testing.T) {
		outsideModuleTree(t)
		drOutside(t, []string{"surface", "../o/vendor/other.example/..."}, "1", "other.example/z", "corp.example/y")
		drLabel(t, "../o/vendor/corp.example/y/...", "module:corp.example/y:...")
	})
}

// TestTheParentModuleAssignmentTheGoCommandReportsIsUsed: layout EDITP, the
// limit the owner's first ruling of 2026-12-11 states. vendor/modules.txt
// lists dep.example/q/sub under module dep.example, whose path the
// package's import path is within. Measured with go1.27.1 (ADR-0013): the
// Go command places the package in module dep.example. DepMag uses that
// assignment: no stop, and the result attributes the package to
// dep.example and not to dep.example/q, which owns it on the layout as
// vendored.
func TestTheParentModuleAssignmentTheGoCommandReportsIsUsed(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	owner := func(t *testing.T, want string) {
		t.Helper()
		got, out, stderr := drRuns([]string{"who", "./m", "dep.example/q/sub"})
		if got != exitOK || stderr != "" {
			t.Errorf("depmag who ./m dep.example/q/sub: exit %d, want 0 and nothing on stderr\nstderr: %s", got, stderr)
			return
		}
		owners := 0
		for _, l := range strings.Split(out, "\n") {
			if f := strings.Fields(l); len(f) >= 3 && f[0] == "sole" && f[1] == "owner:" {
				owners++
				if f[2] != want {
					t.Errorf("depmag who ./m dep.example/q/sub: sole owner %s, want %s", f[2], want)
				}
			}
		}
		if owners != 1 {
			t.Errorf("depmag who ./m dep.example/q/sub: %d sole-owner lines, want 1\n%s", owners, out)
		}
	}
	root := drVendored(t, "example.com/o")
	owner(t, "dep.example/q")
	moveToModule(t, filepath.Join(root, "vendor"), "dep.example/q/sub", "dep.example", "sub")
	owner(t, "dep.example")
	drLabel(t, "./m", "./m")
	// ../o/... starts above the module cache and matched the cached
	// modules' packages: the cache stop, which names the first in byte order.
	drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example", "dep.example v1.0.0")
	drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
	drLabel(t, q+"/sub", "module:dep.example:q/sub")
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
		// m imports dep.example/b, which imports q/sub, and dep.example/c,
		// which imports dep.example; both q/sub and dep.example are listed
		// under r. The Go command lists q/sub before dep.example (measured
		// with go1.27.1, ADR-0013), so listing order names q/sub and byte
		// order dep.example.
		dir := drBuild(t, drLayout{vendor: true, mods: []drMod{drQ,
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
			{"dep.example", "v1.0.0", "", map[string]string{"dep.go": "package dep\n"}},
			{"dep.example/b", "v1.0.0", "module dep.example/b\n\ngo 1.25\n\nrequire dep.example/q v1.0.0\n",
				map[string]string{"b.go": "package b\n\nimport _ \"dep.example/q/sub\"\n"}},
			{"dep.example/c", "v1.0.0", "module dep.example/c\n\ngo 1.25\n\nrequire dep.example v1.0.0\n",
				map[string]string{"c.go": "package c\n\nimport _ \"dep.example\"\n"}}},
			require: []string{"dep.example/b v1.0.0", "dep.example/c v1.0.0", "dep.example/r v1.0.0"},
			imports: []string{"dep.example/b", "dep.example/c", "dep.example/r"}})
		drExitsZero(t, "surface", "./m")
		vd := filepath.Join(dir, "w", "vendor")
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example", "dep.example/r", "dep")
		drListed(t, []string{"surface", "./m"}, "dep.example", "dep.example/r")
	})
	t.Run("the-first-listed-is-first-in-byte-order", func(t *testing.T) {
		// m imports dep.example/a, which imports dep.example, and
		// dep.example/z, which imports q/sub. The Go command lists
		// dep.example first of the two (measured with go1.27.1, ADR-0013):
		// with the case above, neither the first nor the last failing
		// package listed passes for the first in byte order.
		dir := drBuild(t, drLayout{vendor: true, mods: []drMod{drQ,
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
			{"dep.example", "v1.0.0", "", map[string]string{"dep.go": "package dep\n"}},
			{"dep.example/a", "v1.0.0", "module dep.example/a\n\ngo 1.25\n\nrequire dep.example v1.0.0\n",
				map[string]string{"a.go": "package a\n\nimport _ \"dep.example\"\n"}},
			{"dep.example/z", "v1.0.0", "module dep.example/z\n\ngo 1.25\n\nrequire dep.example/q v1.0.0\n",
				map[string]string{"z.go": "package z\n\nimport _ \"dep.example/q/sub\"\n"}}},
			require: []string{"dep.example/a v1.0.0", "dep.example/z v1.0.0", "dep.example/r v1.0.0"},
			imports: []string{"dep.example/a", "dep.example/z", "dep.example/r"}})
		vd := filepath.Join(dir, "w", "vendor")
		moveToModule(t, vd, "dep.example/q/sub", "dep.example/r", "sub")
		moveToModule(t, vd, "dep.example", "dep.example/r", "dep")
		drListed(t, []string{"surface", "./m"}, "dep.example", "dep.example/r")
	})
	t.Run("two-unrelated-packages", func(t *testing.T) {
		// As EDIT-two-unrelated-packages, for B': a/z, the longer path, is
		// first in byte order.
		drUnrelated(t)
		drListed(t, []string{"surface", "./m"}, "dep.example/a/z", "dep.example/r")
	})
	// B' comes before impact and who handle their subjects, which they do
	// after collection returns. On the layout as vendored each rejects the
	// subject; on EDIT each stops with B'.
	t.Run("before-a-subject-impact-or-who-rejects", func(t *testing.T) {
		for cmd, said := range map[string]string{
			"impact": "nosuch.example/zz is not a direct root of ./m.",
			"who":    "no package or module named nosuch.example/zz is reachable from ./m.",
		} {
			drFrom(t, clean)
			got, out, stderr := drRuns([]string{cmd, "./m", "nosuch.example/zz"})
			if got != exitError || out != "" || !strings.Contains(stderr, said) {
				t.Errorf("depmag %s on the layout as vendored: exit %d, stderr\n%s\nwant the subject's error", cmd, got, stderr)
			}
			drFrom(t, edit)
			drListed(t, []string{cmd, "./m", "nosuch.example/zz"}, "dep.example/q/sub", "dep.example/r")
		}
	})
	// Where B' runs (the owner's answer A of 2026-12-11): after collection
	// and configuration validation succeed. A configuration error is
	// reported, not B'; so is a finding of graph-dependent validation.
	t.Run("a-configuration-error-comes-first", func(t *testing.T) {
		drFrom(t, edit)
		got, out, stderr := drRuns([]string{"surface", "--config", "./nope.json", "./m"})
		if got != exitError || out != "" || stderr != "depmag: --config:nope.json: no such file\n" {
			t.Errorf("exit %d, stderr\n%q\nwant the configuration's error and not the stop", got, stderr)
		}
		// A configuration error comes before stop B too, on a pattern
		// naming one directory and on a `...` pattern.
		for _, p := range []string{"../o/modcache/dep.example/q@v1.0.0/sub", "../o/modcache/dep.example/q@v1.0.0/..."} {
			got, out, stderr := drRuns([]string{"surface", "--config", "./nope.json", "./m", p})
			if got != exitError || out != "" || stderr != "depmag: --config:nope.json: no such file\n" {
				t.Errorf("with %s: exit %d, stderr\n%q\nwant the configuration's error and not the stop", p, got, stderr)
			}
		}
	})
	t.Run("a-finding-of-graph-dependent-validation-comes-first", func(t *testing.T) {
		const cfg = `{"ownership":{"external":["example.com/m"]}}` + "\n"
		const finding = "the ownership configuration cannot be applied to this target"
		// The mirror is the layout as vendored: the same configuration gives
		// the finding there, so the configuration is what fails.
		for _, root := range []string{clean, edit} {
			writeFiles(t, root, map[string]string{"cfg.json": cfg})
			t.Cleanup(func() { os.Remove(filepath.Join(root, "cfg.json")) })
			drFrom(t, root)
			got, out, stderr := drRuns([]string{"surface", "--config", "./cfg.json", "./m"})
			if got != exitError || out != "" || !strings.Contains(stderr, finding) || strings.Contains(stderr, "DepMag stops") {
				t.Errorf("in %s: exit %d, stderr\n%s\nwant the validation's finding and not the stop", filepath.Base(filepath.Dir(root)), got, stderr)
			}
		}
		// Stop B, at naming, keeps its place before graph-dependent
		// validation: today's order stands.
		drFrom(t, edit)
		drOutside(t, []string{"surface", "--config", "./cfg.json", "./m", "../o/modcache/dep.example/q@v1.0.0/sub"},
			"2", "dep.example/q/sub", "dep.example/r")
		// So does stop B on a `...` pattern.
		drOutside(t, []string{"surface", "--config", "./cfg.json", "./m", "../o/modcache/dep.example/q@v1.0.0/..."},
			"2", "dep.example/q/sub", "dep.example/r")
	})
}

// drUnrelated builds a vendored MC whose m imports dep.example/a,
// dep.example/a/z, dep.example/b and dep.example/r, and whose
// vendor/modules.txt then lists a/z and b under r. It leaves the working
// directory in w.
func drUnrelated(t *testing.T) {
	t.Helper()
	dir := drBuild(t, drLayout{vendor: true, oMod: "a.example/o", mods: []drMod{
		{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
		{"dep.example/a", "v1.0.0", "", map[string]string{"a.go": "package a\n", "z/z.go": "package z\n"}},
		{"dep.example/b", "v1.0.0", "", map[string]string{"b.go": "package b\n"}}},
		require: []string{"dep.example/a v1.0.0", "dep.example/b v1.0.0", "dep.example/r v1.0.0"},
		imports: []string{"dep.example/a", "dep.example/a/z", "dep.example/b", "dep.example/r"}})
	drExitsZero(t, "surface", "./m")
	vd := filepath.Join(dir, "w", "vendor")
	moveToModule(t, vd, "dep.example/a/z", "dep.example/r", "z")
	moveToModule(t, vd, "dep.example/b", "dep.example/r", "b")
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

// TestBPrimeCoversTheListingWithTests: a package only the listing with
// tests holds. --tests=include and --tests=only stop; without tests the
// package is not listed and the run exits 0. With --tests=only DepMag takes
// two listings and B' is made once over both (the owner's answer A of
// 2026-12-11); the stop is said once and is not the wrapped failure of the
// second load.
func TestBPrimeCoversTheListingWithTests(t *testing.T) {
	drTestOnlyDep(t, false)
	for _, mode := range []string{"exclude", "include", "only"} {
		drExitsZero(t, "surface", "--tests="+mode, "./m")
	}
	drTestOnlyDep(t, true)
	drExitsZero(t, "surface", "--tests=exclude", "./m")
	for _, mode := range []string{"include", "only"} {
		drListed(t, []string{"surface", "--tests=" + mode, "./m"}, "dep.example/t", "dep.example/r")
	}
}

// drVariant builds D53's layout as a single vendored module and returns m:
// m's package p has a test file of its own, p_test.go, and an external test
// importing dep.example/q, and q imports p. The test file gives p a copy
// built for its test, and q, which imports p, is then listed only as a copy
// built for that test.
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
// path of the package it is a copy of. ADR-0013 takes that path from the
// records' structured fields (§10.3); no layout can tell that from reading
// the bracketed name, which gives the same path here.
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

// TestTestProgramsAndExternalTestPackagesAreNotCompared (D53): the
// generated test program of a package and its tests written as a separate
// package are no package of any module path, and B' leaves them out. Here
// both sit at a module's root, where their names, example.com/m.test and
// example.com/m_test, are not within the module's path example.com/m by
// whole elements (measured with go1.27.1, ADR-0013: the Go command places
// both in module example.com/m). A check that compared every record would
// stop these valid runs.
func TestTestProgramsAndExternalTestPackagesAreNotCompared(t *testing.T) {
	drBuild(t, drLayout{vendor: true, files: map[string]string{
		"w/m/x_test.go": "package main_test\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n"}})
	for _, mode := range []string{"exclude", "include", "only"} {
		drExitsZero(t, "surface", "--tests="+mode, "./m")
		drExitsZero(t, "who", "--tests="+mode, "./m", "dep.example/q/sub")
	}
}

// TestAPatternAboveEveryMemberIsTheGoCommandsRefusal: the boundary of the
// internal guard ADR-0013 keeps for a pattern the Go command accepted and
// the naming rules give no label. The
// workspace's members are m and x/o, the module cache is x/modcache, and
// the pattern starts in x, above o and beside no member. The Go command
// refuses such a pattern itself (measured with go1.27.1), in vendor mode
// too, so DepMag reports that refusal and the guard is not reached.
// Beside it, the pattern into the member is named by the member.
func TestAPatternAboveEveryMemberIsTheGoCommandsRefusal(t *testing.T) {
	x := map[string]string{"x/o/go.mod": "module example.com/o\n\ngo 1.25\n", "x/o/o.go": "package o\n"}
	for _, vendor := range []bool{false, true} {
		name := "module-cache"
		if vendor {
			name = "vendored"
		}
		t.Run(name, func(t *testing.T) {
			drBuild(t, drLayout{vendor: vendor, work: "use ./m\nuse ../x/o\n", cache: "x/modcache", files: x})
			drRefused(t, []string{"../x/..."}, "directory prefix ../x does not contain modules listed in go.work")
			drRefused(t, []string{"../x/modcache/..."}, "directory prefix ../x/modcache does not contain modules listed in go.work")
			drLabel(t, "../x/o/...", "module:example.com/o:...")
		})
	}
}

// TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget: in vendor
// mode the Go command reports the folder of a directory replacement that
// does not exist, and exits 0 (measured with go1.27.1, ADR-0013). That
// alone is no error: the naming rules still name the outside pattern, by
// the package of the folder it starts in, and DepMag returns the label.
// The folder that does not exist is that of a module the pattern did not
// match, so naming never reads it; no layout the Go command accepts was
// found where a matched package's module folder does not exist.
func TestAReportedFolderThatDoesNotExistDoesNotStopANamedTarget(t *testing.T) {
	dir := drBuild(t, drLayout{vendor: true, cache: "gmc", files: map[string]string{
		"third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n", "third/q@v1/q.go": "package q\n",
		"third/q@v1/sub/sub.go": "package sub\n"},
		modExtra: "\nreplace dep.example/q => ../../third/q@v1\n"})
	// Removed before DepMag runs: the project is stable during the run.
	if err := os.RemoveAll(filepath.Join(dir, "third")); err != nil {
		t.Fatal(err)
	}
	drLabels(t, []string{"./m", "../o/..."}, "./m", "module:example.com/o:...")
	drLabels(t, []string{"--tests=only", "./m", "../o/..."}, "./m", "module:example.com/o:...")
}
