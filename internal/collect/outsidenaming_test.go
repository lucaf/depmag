package collect

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
)

// ADR-0013's unit tests, most of them on controlled records: the cases no
// layout the Go command accepts was found to reach, and the ones that need
// two listings. Where a test's paths are fixed they exist on no host, so no
// symbolic link is followed and every comparison is the one made as written.
// Three tests are not of that kind. Two pin, on the function itself, what a
// layout also reaches through the CLI: a pattern the vendor rule labels that
// stops for a package outside its module, on fixed paths, and the empty
// module cache value, on real temporary folders, whose paths are resolved.
// One runs a real collection on a fixture, to pin that the check of every
// listed package reads the records of the collection without tests.

const outsideSaid = "target pattern 1 lies outside the analysis root, and DepMag stops: it matched package " +
	"example.com/dep/p, which the Go command places in module example.com/de, and the package's import " +
	"path is not within that module's path: it neither equals it nor begins with it followed by a slash"

// The internal guard: the Go command accepted a `...` pattern outside the
// analysis root and no package, no module folder and no member's folder
// names it. Its message says so and gives the folder the `...` begins in; it
// attributes nothing and claims no change (the owner's answer Q1 of
// 2026-12-15). On one pattern, a matched package outside its module comes
// before it.
func TestTheGuardSaysThatDepMagCannotNameAPatternTheGoCommandAccepted(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("unix paths")
	}
	rec := func(ip, module string) []gotool.RawPackage {
		return []gotool.RawPackage{{ImportPath: ip, Dir: "/q/p", Match: []string{"/b/x/..."},
			Module: &gotool.RawModule{Path: module, Dir: "/q"}}}
	}
	_, _, err := renderTarget("/a", "/a", []string{"/b/x/..."}, rec("example.com/z/p", "example.com/z"), nil,
		naming{members: []memberFolder{{path: "example.com/a", dir: "/a"}}, gorootSrc: "/g/src"})
	const want = "internal invariant violated (not a user error): the Go command accepted target pattern 1, " +
		"which lies outside the analysis root, and DepMag cannot name it; its `...` begins in folder /b/x"
	if err == nil || err.Error() != want {
		t.Fatalf("a pattern nothing names: %v\nwant %s", err, want)
	}
	for _, claim := range []string{"chang", "edit", "by hand", "while DepMag"} {
		if strings.Contains(err.Error(), claim) {
			t.Errorf("the guard's message holds %q: it is to attribute nothing and claim no change", claim)
		}
	}
	_, _, err = renderTarget("/a", "/a", []string{"/b/x/..."}, rec("example.com/dep/p", "example.com/de"), nil, naming{})
	if err == nil || err.Error() != outsideSaid {
		t.Errorf("a matched package outside its module, on a pattern nothing names: %v\nwant %s", err, outsideSaid)
	}
}

// A `...` pattern the vendor rule labels stops too where it matched a
// package the Go command places in a module its import path is not within
// (§9.4 as ADR-0013 amends it). example.com/de is a prefix of the import
// path as text and not by whole elements.
func TestAPatternTheVendorRuleLabelsStopsForAPackageOutsideItsModule(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("unix paths")
	}
	const match = "/w/olib/vendor/example.com/dep/..."
	recs := []gotool.RawPackage{{ImportPath: "example.com/dep/p", Dir: "/w/ws/vendor/example.com/dep/p",
		Match: []string{match}, Module: &gotool.RawModule{Path: "example.com/de"}}}
	_, _, err := renderTarget("/w/ws", "/w/ws", []string{match}, recs,
		newVendorScope(true, []string{"/w/ws/app", "/w/olib"}), naming{})
	if err == nil || err.Error() != outsideSaid {
		t.Errorf("%s: %v\nwant %s", match, err, outsideSaid)
	}
}

// Among the folders that hold a start folder at the same distance, the
// module whose path sorts first in byte order names the pattern, `std`
// counted as a path (§9.4). A module's reported folder and the standard
// library's source folder are one folder here, which no layout the Go
// command accepts was found to give.
func TestStdCountsAsAPathWhereTwoFoldersHoldAStartFolderAtOneDistance(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("unix paths")
	}
	for _, c := range []struct{ module, want string }{
		{"zzz.example/m", "std:x/p..."},
		{"a.example/m", "module:a.example/m:x/p..."},
	} {
		pkgs := []*gotool.RawPackage{
			{ImportPath: "x/p1", Dir: "/g/src/x/p1", Standard: true},
			{ImportPath: c.module + "/x/p2", Dir: "/g/src/x/p2", Module: &gotool.RawModule{Path: c.module, Dir: "/g/src"}},
		}
		got, ok := dotsLabel("/g/src/x", "p...", pkgs, naming{gorootSrc: "/g/src"})
		if !ok || got != c.want {
			t.Errorf("beside module %s: label %q, %v; want %s", c.module, got, ok, c.want)
		}
	}
}

// The safeguard on a start folder's own package takes the standard library's
// packages as one group (the owner's answer Q4 of 2026-12-15). A
// standard-library candidate with another standard-library package beside it
// and not below it names nothing, and the folder rule names the pattern; with
// every other one below it, it names the pattern. The candidate is reported
// at a folder whose path below GOROOT's src is not its import path, as
// through a link, so that the two steps give two labels.
func TestTheSafeguardRejectsAStandardLibraryCandidateWithAPackageBesideIt(t *testing.T) {
	if filepath.Separator != '/' {
		t.Skip("unix paths")
	}
	for _, c := range []struct{ other, want string }{
		{"fmt", "std:lnk/..."},
		{"errors/internal", "std:errors/..."},
	} {
		pkgs := []*gotool.RawPackage{
			{ImportPath: "errors", Dir: "/g/src/lnk", Standard: true},
			{ImportPath: c.other, Dir: "/g/src/lnk/sub", Standard: true},
			// A package of a module is no part of the group.
			{ImportPath: "example.com/m/p", Dir: "/g/src/lnk/p", Module: &gotool.RawModule{Path: "example.com/m", Dir: "/elsewhere"}},
		}
		got, ok := dotsLabel("/g/src/lnk", "...", pkgs, naming{gorootSrc: "/g/src"})
		if !ok || got != c.want {
			t.Errorf("beside %s: label %q, %v; want %s", c.other, got, ok, c.want)
		}
	}
}

// §9.4's check of every listed package is made once, over the records of
// every listing the run took: with --tests=only, the listing with tests and
// the one without. Two successful listings that differ: a package outside its
// module that only the second holds is reported, and the first in byte order
// of import path over both is the one named. A copy built for a test is
// compared by the package it copies; the generated test program and a package
// of external tests are not compared.
func TestEveryListedPackageIsCheckedOnceOverTheRecordsOfBothListings(t *testing.T) {
	mod := func(p string) *gotool.RawModule { return &gotool.RawModule{Path: p} }
	const m = "example.com/m"
	withTests := []gotool.RawPackage{
		{ImportPath: m, Dir: "/m", Module: mod(m)},
		{ImportPath: m + " [" + m + ".test]", Dir: "/m", ForTest: m, Module: mod(m)},
		{ImportPath: m + "_test [" + m + ".test]", Dir: "/m", ForTest: m, Module: mod(m),
			ImportMap: map[string]string{m: m + " [" + m + ".test]"}},
		{ImportPath: m + ".test", Dir: "/m", Module: mod(m),
			Imports:   []string{m + " [" + m + ".test]", m + "_test [" + m + ".test]"},
			ImportMap: map[string]string{m: m + " [" + m + ".test]", m + "_test": m + "_test [" + m + ".test]"}},
		{ImportPath: "dep.example/z", Dir: "/c/z", Module: mod("dep.example/z")},
	}
	if err := outsideListed(listedPackages(withTests)); err != nil {
		t.Fatalf("a listing whose packages are each within their module: %v", err)
	}
	withoutTests := []gotool.RawPackage{
		{ImportPath: m, Dir: "/m", Module: mod(m)},
		{ImportPath: "dep.example/q/sub", Dir: "/c/q/sub", Module: mod("dep.example/r")},
	}
	said := func(pkg string) string {
		return "DepMag stops: the Go command places package " + pkg + " in module dep.example/r, and the " +
			"package's import path is not within that module's path: it neither equals it nor begins with it " +
			"followed by a slash"
	}
	both := append(listedPackages(withTests), listedPackages(withoutTests)...)
	if err := outsideListed(both); err == nil || err.Error() != said("dep.example/q/sub") {
		t.Errorf("a package outside its module in the second listing alone: %v\nwant %s", err, said("dep.example/q/sub"))
	}
	// A copy built for a test, listed in the first listing alone and first
	// in byte order: named by the import path of the package it copies.
	copyOf := gotool.RawPackage{ImportPath: "dep.example/a [" + m + ".test]", Dir: "/c/a", ForTest: m, Module: mod("dep.example/r")}
	importer := gotool.RawPackage{ImportPath: m + "/h [" + m + ".test]", Dir: "/m/h", ForTest: m, Module: mod(m),
		ImportMap: map[string]string{"dep.example/a": copyOf.ImportPath}}
	importerNamed := gotool.RawPackage{ImportPath: m + "/k", Dir: "/m/k", Module: mod(m),
		ImportMap: map[string]string{m + "/h": importer.ImportPath}}
	both = append(listedPackages(append(withTests, copyOf, importer, importerNamed)), listedPackages(withoutTests)...)
	if err := outsideListed(both); err == nil || err.Error() != said("dep.example/a") {
		t.Errorf("a copy built for a test outside its module: %v\nwant %s", err, said("dep.example/a"))
	}
}

// With --tests=only the collection without tests hands its listing's records
// back, and the one check of every listed package reads them: a package
// outside its module that only that listing holds stops the run, with §9.4's
// message and not through the second load's diagnostic, since the check is
// the run's and not that load's. The collection without tests is the real
// one, on the fixture diamond, with one record added to what it hands back;
// without the added record the same run succeeds.
func TestTheCheckOfEveryListedPackageReadsTheCollectionWithoutTests(t *testing.T) {
	saved := collectWithoutTests
	t.Cleanup(func() { collectWithoutTests = saved })
	opt := Options{Dir: fixture(t, "diamond"), Patterns: []string{"./..."}, Flags: buildctx.Flags{Tests: "only"}}
	if _, err := Collect(opt); err != nil {
		t.Fatalf("the fixture as it is: %v", err)
	}
	collectWithoutTests = func(opt Options) (*Result, error) {
		r, err := collect(opt, true)
		if err != nil {
			return nil, err
		}
		r.listed = append(r.listed, listedPackage{path: "dep.example/q/sub", module: "dep.example/r"})
		return r, nil
	}
	const want = "DepMag stops: the Go command places package dep.example/q/sub in module dep.example/r, and the " +
		"package's import path is not within that module's path: it neither equals it nor begins with it " +
		"followed by a slash"
	if _, err := Collect(opt); err == nil || err.Error() != want {
		t.Errorf("a package outside its module in the collection without tests alone: %v\nwant %s", err, want)
	}
}

// With --tests=only an error met only in the collection without tests, a
// naming error here, is reported through that load's own diagnostic (§9.4).
func TestAnErrorMetOnlyInTheCollectionWithoutTestsIsReportedThroughThatLoad(t *testing.T) {
	saved := collectWithoutTests
	t.Cleanup(func() { collectWithoutTests = saved })
	var tests string
	collectWithoutTests = func(opt Options) (*Result, error) {
		tests = opt.Flags.Tests
		return nil, labelError(1, &outsideModuleError{importPath: "example.com/dep/p", module: "example.com/de"})
	}
	_, _, err := runtimeSurface(Options{Flags: buildctx.Flags{Tests: "only"}}, buildctx.Context{})
	const want = "--tests=only reports the surface this target reaches only because tests are enabled, " +
		"which needs the same target loaded without its tests, and that load failed: " + outsideSaid
	if err == nil || err.Error() != want {
		t.Errorf("a naming error in the collection without tests: %v\nwant %s", err, want)
	}
	if tests != "exclude" {
		t.Errorf("the second collection ran with tests %q, want exclude", tests)
	}
}

// An empty value of GOMODCACHE, as the Go command reports it, means there is
// no module cache to check: nothing stops (the owner's decision 23 of
// 2026-12-17). Joined to the working directory as a relative value is, it
// would be that directory, which the pattern's start folder holds. Beside it
// the relative value `.`, which is that directory, stops.
func TestAnEmptyModuleCacheValueStopsNothing(t *testing.T) {
	o, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	vendor := filepath.Join(o, "vendor")
	dir := filepath.Join(vendor, "x")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw := []gotool.RawPackage{{ImportPath: "dep.example/q", Dir: filepath.Join(vendor, "dep.example", "q"),
		Match: []string{"../dep..."}, Module: &gotool.RawModule{Path: "dep.example/q", Version: "v1.0.0"}}}
	if err := cacheStop(dir, vendor, true, "", []string{"../dep..."}, raw); err != nil {
		t.Errorf("an empty GOMODCACHE: %v, want no stop", err)
	}
	err = cacheStop(dir, vendor, true, ".", []string{"../dep..."}, raw)
	var stop *cacheStopError
	if !errors.As(err, &stop) || stop.cache != dir || stop.pkg != "dep.example/q" {
		t.Errorf("GOMODCACHE `.`: %v, want the cache stop naming %s", err, dir)
	}
}
