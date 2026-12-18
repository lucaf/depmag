package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ADR-0013 (Accepted): the cache stop.
//
// The rule is written once, in S9 of the record's proposed text (§9.4), by
// the owner's decision 5 of 2026-12-16, and this file states no condition
// of its own: a comment here says what a layout holds and what S9 gives
// for it. S9 rests on the owner's decision of 2026-12-13, the answers Q2
// and Q3 of 2026-12-15, the decisions 1, 2, 4, 8, 10, 12, 13, 15 and
// 18 to 21 of 2026-12-16 and the decisions 22 and 23 of 2026-12-17;
// decision 12 replaces decision 7.
//
// Order (the owner's answer Q3 of 2026-12-15: "Check for the cache overlap
// before configuration discovery. Keep the earlier Go and target eligibility
// checks first."): the Go command's refusals, the reserved and unanchored
// spellings, the per-pattern zero-match check, the vendor refusal and the
// check that the matched packages do not all belong to no module; then the
// cache stop, patterns in typed order; then configuration discovery; then
// stop B and naming; then graph-dependent validation; then stop B'. The
// cache stop's check follows each listing a run takes, the two of
// --tests=only included (decision 20 of 2026-12-16). Where
// the listing also holds two records under one ID, the whole cache message
// comes first and the conflict after it (decision 4 of 2026-12-16).
//
// The message carries one fix-it line (the owner's answer Q2 of 2026-12-15),
// after a blank line, as the zero-match diagnostic's second line does. The
// owner approved its wording (decision 11 of 2026-12-16). It is pinned
// whole through drCacheSaid, with nothing on standard output, so that a
// change of wording is made in one place.
//
// The code round's base, b533899, had no such stop: there each stop
// asserted here failed, and the code round's implementation, on main since
// 717dcff, makes each pass. What that base did in its place differed by
// the case: it exited 0 with a result, failed with an internal invariant,
// or reported another error alone, which is B in its words, a
// configuration's error, the subject's error of impact or who, or the
// conflict of two records under one ID (measured; ADR-0013, "The defect at
// main", counts each). In the comments below, "main" is that base,
// b533899.

// drCacheSaid is the cache stop's message for typed pattern n, as
// typed and quoted, the package named and its module and version, with the
// module cache's cleaned path, and the fix-it line.
func drCacheSaid(n, pattern, cache, pkg, dep string) string {
	return "depmag: target pattern " + n + ", " + strconv.Quote(pattern) + ", " + drCacheMark + ", " + cache +
		", and DepMag stops: the Go command directly matched package " + pkg + " from module " + dep +
		", which would count that module as first-party in this analysis\n" +
		"\nmove the module cache outside that folder and set GOMODCACHE to its new location, " +
		"or name the intended packages individually\n"
}

// drCacheMark is the part of the cache stop's message by which a test that
// expects another error tells that the cache stop was not reported. It is
// part of drCacheSaid, so the two change together.
const drCacheMark = "starts in a folder that holds the Go module cache"

// drFirstParty asserts that surface --json with args exits 0 with exactly
// these matched packages and these first-party modules.
func drFirstParty(t *testing.T, args []string, matched, first []string) {
	t.Helper()
	args = append([]string{"surface", "--json"}, args...)
	got, out, stderr := drRuns(args)
	if got != exitOK || stderr != "" {
		t.Errorf("depmag %q: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, stderr)
		return
	}
	var doc struct {
		Matched []string `json:"matched_packages"`
		First   []string `json:"first_party_modules"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(doc.Matched, matched) || !slices.Equal(doc.First, first) {
		t.Errorf("depmag %q: matched_packages %v, first_party_modules %v, want %v and %v", args, doc.Matched, doc.First, matched, first)
	}
}

// drVendoredCacheAt builds o as a vendored module of its own, as
// drVendoredAlone does, and then fills a module cache at rel below o, or
// leaves the cache outside o where rel is empty. It makes o the working
// directory and returns the layout's directory.
func drVendoredCacheAt(t *testing.T, l drLayout, rel string) string {
	t.Helper()
	l.cache = "gmc"
	dir := drOwnModule(t, l)
	o := filepath.Join(dir, "o")
	goIn(t, o, []string{"GOWORK=off"}, "mod", "vendor")
	if rel != "" {
		cache := filepath.Join(o, filepath.FromSlash(rel))
		goIn(t, o, append(drProxyEnv(dir, cache), "GOFLAGS=-modcacherw -mod=mod"), "mod", "download")
		t.Setenv("GOMODCACHE", cache)
	}
	drFromAlone(t, o)
	return dir
}

// drCacheStop asserts that depmag with args stops with exactly the cache
// stop's message, exit 2 with nothing on standard output. The cache named is
// GOMODCACHE as the test set it, which is a cleaned absolute path in every
// test that calls this.
func drCacheStop(t *testing.T, args []string, n, pattern, pkg, dep string) {
	t.Helper()
	drCacheStopNaming(t, args, n, pattern, os.Getenv("GOMODCACHE"), pkg, dep)
}

// drCacheStopNaming is drCacheStop with the module cache's path given: the
// path the message names is GOMODCACHE cleaned by text, a relative value
// first joined to the folder the Go command ran in, so that the path is
// absolute (the owner's decisions 18 and 21 of 2026-12-16 and 22 of
// 2026-12-17), which a test that sets an uncleaned or a relative
// GOMODCACHE states itself.
func drCacheStopNaming(t *testing.T, args []string, n, pattern, cache, pkg, dep string) {
	t.Helper()
	got, out, stderr := drRuns(args)
	if got != exitError || out != "" {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, len(out), exitError)
	}
	if want := drCacheSaid(n, pattern, cache, pkg, dep); stderr != want {
		t.Errorf("depmag %q: stderr\n%q\nwant\n%q", args, stderr, want)
	}
}

// drTestsOnlySaid is a failure of the load without tests that --tests=only
// takes, as main reports it (internal/collect/reported.go): said, a whole
// message of DepMag's, follows the load's own words.
func drTestsOnlySaid(said string) string {
	return "depmag: --tests=only reports the surface this target reaches only because tests are enabled, " +
		"which needs the same target loaded without its tests, and that load failed: " +
		strings.TrimPrefix(said, "depmag: ")
}

// drProxyEnv is the environment of a Go command that fills a module cache
// from the proxy drBuild wrote beside the layout dir.
func drProxyEnv(dir, cache string) []string {
	return []string{"GOPROXY=file://" + filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")),
		"GOFLAGS=-modcacherw", "GOSUMDB=off", "GONOPROXY=none", "GOPRIVATE=", "GOWORK=off", "GOMODCACHE=" + cache}
}

// drExternal asserts that surface --json with args exits 0 with nothing on
// standard error and reports module as external: not among
// first_party_modules, and listed with class external.
func drExternal(t *testing.T, args []string, module string) {
	t.Helper()
	args = append([]string{"surface", "--json"}, args...)
	got, out, stderr := drRuns(args)
	if got != exitOK || stderr != "" {
		t.Errorf("depmag %q: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, stderr)
		return
	}
	var doc struct {
		First   []string `json:"first_party_modules"`
		Modules []struct {
			Module string `json:"module"`
			Class  string `json:"class"`
		} `json:"modules"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	class := ""
	for _, m := range doc.Modules {
		if m.Module == module {
			class = m.Class
		}
	}
	if slices.Contains(doc.First, module) || class != "external" {
		t.Errorf("depmag %q: first_party_modules %v, class of %s %q, want it external", args, doc.First, module, class)
	}
}

// drOwnModule builds MC with member o requiring dep.example/q itself: o
// imports q and q/sub and holds the package app/sub. The module cache is
// o/modcache unless l names another. It returns the layout's directory and
// leaves the working directory in w.
func drOwnModule(t *testing.T, l drLayout) string {
	t.Helper()
	files := map[string]string{
		"o/go.mod":       "module example.com/o\n\ngo 1.25\n\nrequire dep.example/q v1.0.0\n",
		"o/o.go":         "package o\n\nimport (\n\t_ \"dep.example/q\"\n\t_ \"dep.example/q/sub\"\n)\n",
		"o/app/sub/s.go": "package sub\n",
	}
	for p, body := range l.files {
		files[p] = body
	}
	l.files = files
	dir := drBuild(t, l)
	// o's go.sum is m's: go mod tidy in o would refuse the cache's folders
	// below it ("should not have @version").
	writeFiles(t, dir, map[string]string{"o/go.sum": readFile(t, filepath.Join(dir, "w", "m", "go.sum"))})
	return dir
}

// drFromAlone makes the module at dir the working directory with the
// workspace off, so that no go.work in a folder above the test's own
// directory can change the analysis root.
func drFromAlone(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("GOWORK", "off")
	drFrom(t, dir)
}

// drVendoredAlone builds o as a module of its own, outside any workspace,
// in vendor mode: o requires dep.example/q and imports q and q/sub, and its
// vendor directory is made while the module cache lies outside o. With
// inside, the module cache o/modcache is then filled and becomes the cache
// in use. It makes o the working directory and returns it.
func drVendoredAlone(t *testing.T, inside bool) string {
	t.Helper()
	dir := drOwnModule(t, drLayout{cache: "gmc"})
	o := filepath.Join(dir, "o")
	goIn(t, o, []string{"GOWORK=off"}, "mod", "vendor")
	if inside {
		cache := filepath.Join(o, "modcache")
		goIn(t, o, append(drProxyEnv(dir, cache), "GOFLAGS=-modcacherw -mod=mod"), "mod", "download")
		t.Setenv("GOMODCACHE", cache)
	}
	t.Setenv("GOWORK", "off")
	drFrom(t, o)
	return o
}

// TestAPatternAboveTheModuleCacheThatMatchedADependencyStops: the cache
// stop on each spelling and route, in module mode and in vendor mode, inside
// the analysis root and outside it.
func TestAPatternAboveTheModuleCacheThatMatchedADependencyStops(t *testing.T) {
	const dep = "dep.example/q v1.0.0"
	const q, sub = "dep.example/q", "dep.example/q/sub"
	t.Run("inside-the-analysis-root", func(t *testing.T) {
		// From member o, which no go.work lies above: the analysis root is
		// o. At main both exit 0 with dep.example/q first-party (measured).
		dir := drOwnModule(t, drLayout{})
		drFromAlone(t, filepath.Join(dir, "o"))
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", q, dep)
		drCacheStop(t, []string{"surface", "./.../sub"}, "1", "./.../sub", sub, dep)
		// Another pattern that names the cache does not prevent the stop,
		// in either typed order; the position is the stopping pattern's.
		drCacheStop(t, []string{"surface", "./...", "./modcache/..."}, "1", "./...", q, dep)
		drCacheStop(t, []string{"surface", "./modcache/...", "./..."}, "2", "./...", q, dep)
		// Every command and test mode.
		for _, args := range [][]string{
			{"surface", "--json", "./..."}, {"surface", "--tests=include", "./..."},
			{"surface", "--tests=only", "./..."}, {"impact", "./...", q}, {"who", "./...", sub},
		} {
			drCacheStop(t, args, "1", "./...", q, dep)
		}
	})
	t.Run("outside-the-analysis-root", func(t *testing.T) {
		// From the workspace directory. At main each fails with an internal
		// invariant (measured).
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		for _, c := range [][2]string{
			{"../o/...", q},
			{"../o/.../sub", sub},
			{"../o/m.../sub", sub},
			// The start folder is o: the element holding `...` is modcache....
			{"../o/modcache...", q},
			{o + "/...", q},
			{"./../o/./modcache/../...", q},
		} {
			drCacheStop(t, []string{"surface", c[0]}, "1", c[0], c[1], dep)
		}
		for _, args := range [][]string{
			{"surface", "--json", "../o/..."}, {"surface", "--tests=include", "../o/..."},
			{"surface", "--tests=only", "../o/..."}, {"impact", "../o/...", q}, {"who", "../o/...", sub},
		} {
			drCacheStop(t, args, "1", "../o/...", q, dep)
		}
		// Several qualifying patterns: the first typed is named, with the
		// first of its own dependency packages in byte order of import path.
		drCacheStop(t, []string{"surface", "../o/.../sub", "../o/..."}, "1", "../o/.../sub", sub, dep)
		drCacheStop(t, []string{"surface", "../o/...", "../o/.../sub"}, "1", "../o/...", q, dep)
		drCacheStop(t, []string{"surface", "./m", "../o/modcache/...", "../o/..."}, "3", "../o/...", q, dep)
		// The position counts every typed pattern, an import path
		// included (the review of round 6).
		drCacheStop(t, []string{"surface", "example.com/m", "../o/..."}, "2", "../o/...", q, dep)
		// The typed pattern is quoted with Go's escapes: a pattern
		// spelled through a folder named x"y, which need not exist.
		drCacheStop(t, []string{"surface", `./../x"y/../o/...`}, "1", `./../x"y/../o/...`, q, dep)
	})
	t.Run("the-go-commands-default-cache", func(t *testing.T) {
		// GOMODCACHE is set to the empty string, which the Go command
		// reads as not set: the cache is the Go command's default,
		// GOPATH's pkg/mod, here a GOPATH inside the fixture. The stop
		// reads the cache the Go command reports, not the variable. At
		// main: exit 0 with dep.example/q first-party (measured).
		dir := drOwnModule(t, drLayout{cache: "o/gp/pkg/mod"})
		drFromAlone(t, filepath.Join(dir, "o"))
		t.Setenv("GOMODCACHE", "")
		t.Setenv("GOPATH", filepath.Join(dir, "o", "gp"))
		got, out, stderr := drRuns([]string{"surface", "./..."})
		if got != exitError || out != "" {
			t.Errorf("depmag surface ./...: exit %d, %d bytes on stdout, want exit %d and none", got, len(out), exitError)
		}
		if want := drCacheSaid("1", "./...", filepath.Join(dir, "o", "gp", "pkg", "mod"), q, dep); stderr != want {
			t.Errorf("depmag surface ./...: stderr\n%q\nwant\n%q", stderr, want)
		}
	})
	t.Run("vendor-mode-inside-the-analysis-root", func(t *testing.T) {
		// The Go command reports q's packages in o/vendor, with no folder
		// for the module (measured with go1.27.1). At main both exit 0 with
		// dep.example/q first-party.
		drVendoredAlone(t, true)
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", q, dep)
		drCacheStop(t, []string{"surface", "./.../sub"}, "1", "./.../sub", sub, dep)
	})
	t.Run("vendor-mode-outside-the-analysis-root", func(t *testing.T) {
		// Workspace vendor mode: vendor/ in the workspace directory, the
		// module cache inside o.
		drBuild(t, drLayout{vendor: true})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", q, dep)
		drCacheStop(t, []string{"surface", "../o/.../sub"}, "1", "../o/.../sub", sub, dep)
	})
	t.Run("a-linked-start-folder", func(t *testing.T) {
		// go.work uses ../olink, a link to o. As written olink does not
		// hold o/modcache; with links resolved in both paths it does.
		drBuild(t, drLayout{work: "use ./m\nuse ../olink\n", links: [][2]string{{"olink", "o"}}})
		drCacheStop(t, []string{"surface", "../olink/..."}, "1", "../olink/...", q, dep)
		drCacheStop(t, []string{"surface", "../olink/.../sub"}, "1", "../olink/.../sub", sub, dep)
		drLabel(t, "../olink/modcache/...", "module:example.com/o:modcache/...")
	})
	t.Run("several-dependencies", func(t *testing.T) {
		// Three cached modules without a go.mod. The first package in byte
		// order of import path is named, with its own module: dep.example,
		// then dep.example/q.
		drBuild(t, drLayout{mods: []drMod{drQ,
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
			{"dep.example", "v1.2.0", "", map[string]string{"dep.go": "package dep\n"}}},
			require: []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0", "dep.example v1.2.0"},
			imports: []string{"dep.example/q", "dep.example/q/sub", "dep.example/r", "dep.example"}})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example", "dep.example v1.2.0")
		drCacheStop(t, []string{"surface", "../o/.../dep.example/..."}, "1", "../o/.../dep.example/...", q, dep)
		drCacheStop(t, []string{"surface", "../o/.../r@v1.0.0"}, "1", "../o/.../r@v1.0.0", "dep.example/r", "dep.example/r v1.0.0")
	})
	t.Run("byte-order-and-not-the-shortest-path", func(t *testing.T) {
		// The pattern matched dep.example/a/long and dep.example/z, in
		// that listing order or the other: the first in byte order is
		// named, though the other's import path is shorter.
		drBuild(t, drLayout{mods: []drMod{drQ,
			{"dep.example/z", "v1.5.0", "", map[string]string{"z.go": "package z\n"}},
			{"dep.example/a/long", "v1.5.0", "", map[string]string{"long.go": "package long\n"}}},
			require: []string{"dep.example/q v1.0.0", "dep.example/z v1.5.0", "dep.example/a/long v1.5.0"},
			imports: []string{"dep.example/q", "dep.example/q/sub", "dep.example/z", "dep.example/a/long"}})
		const p = "../o/.../...@v1.5.0"
		drCacheStop(t, []string{"surface", p}, "1", p, "dep.example/a/long", "dep.example/a/long v1.5.0")
	})
	t.Run("a-pattern-the-vendor-rule-labels", func(t *testing.T) {
		// Workspace vendor mode with the module cache inside member o's
		// own vendor directory. The vendor rule labels ../o/vendor/...
		// (main: vendor:..., exit 0, dep.example/q first-party). It
		// starts above the cache and matched q, which the Go command
		// reports in the vendor directory beside go.work and not below
		// o/vendor: it stops (S9).
		// Beside it, the pattern that starts at the cache is labelled.
		drBuild(t, drLayout{vendor: true, cache: "o/vendor/mc"})
		drCacheStop(t, []string{"surface", "../o/vendor/..."}, "1", "../o/vendor/...", q, dep)
		drCacheStop(t, []string{"surface", "../o/vendor/m.../sub"}, "1", "../o/vendor/m.../sub", sub, dep)
		drLabel(t, "../o/vendor/mc/...", "vendor:mc/...")
	})
	t.Run("vendor-mode-a-package-outside-the-start-folder", func(t *testing.T) {
		// Two vendored modules, q and z, with the module cache below q's
		// vendored folder. ./vendor/dep.example/q/... matched q and q/sub
		// at its start folder and below it, and through the cache also
		// dep.example/z, which the Go command reports at
		// vendor/dep.example/z. S9's vendor exception is judged package by
		// package, with directories compared as written: z does not meet
		// it and the run stops. The package named is z, the first in byte
		// order that is not exempt, and not dep.example/q, which sorts
		// first and is exempt (the owner's decisions 1 and 4 of
		// 2026-12-16). At main: exit 0 (measured), with q and z first-party
		// (a checker's probe, relayed).
		const z = "dep.example/z"
		l := drLayout{mods: []drMod{drQ, {z, "v1.0.0", "", map[string]string{"z.go": "package z\n"}}},
			require: []string{"dep.example/q v1.0.0", z + " v1.0.0"},
			imports: []string{q, sub, z},
			files: map[string]string{
				"o/go.mod": "module example.com/o\n\ngo 1.25\n\nrequire (\n\tdep.example/q v1.0.0\n\t" + z + " v1.0.0\n)\n",
				"o/o.go":   "package o\n\nimport (\n\t_ \"" + q + "\"\n\t_ \"" + sub + "\"\n\t_ \"" + z + "\"\n)\n"}}
		const in = "./vendor/dep.example/q/..."
		drVendoredCacheAt(t, l, "vendor/dep.example/q/mc")
		drCacheStop(t, []string{"surface", in}, "1", in, z, z+" v1.0.0")
		// Beside it, in the same layout: ./vendor/..., whose start folder
		// holds all three packages' directories.
		drFirstParty(t, []string{"./vendor/..."}, []string{q, sub, z}, []string{q, z})
		// And the same pattern with the cache outside o: it matched q's
		// packages alone.
		drVendoredCacheAt(t, l, "")
		drFirstParty(t, []string{in}, []string{q, sub}, []string{q})
	})
	t.Run("vendor-mode-no-package-at-or-below-the-start-folder", func(t *testing.T) {
		// One vendored module, the module cache at vendor/x/mc.
		// ./vendor/x/... matched q and q/sub through the cache alone; the
		// Go command reports them in vendor/dep.example/q, which is not at
		// or below vendor/x: the run stops (decision 1 of 2026-12-16). At
		// main: exit 0 (measured), q first-party (a checker's probe,
		// relayed).
		drVendoredCacheAt(t, drLayout{}, "vendor/x/mc")
		drCacheStop(t, []string{"surface", "./vendor/x/..."}, "1", "./vendor/x/...", q, dep)
		// Beside it: the vendor directory itself, and the cache itself.
		drFirstParty(t, []string{"./vendor/..."}, []string{q, sub}, []string{q})
		drFirstParty(t, []string{"./vendor/x/mc/..."}, []string{q, sub}, []string{q})
	})
	t.Run("vendor-mode-a-package-of-the-same-module-outside-the-start-folder", func(t *testing.T) {
		// The module cache lies below q/sub's vendored folder.
		// ./vendor/dep.example/q/sub/... matched q/sub at its start
		// folder and, through the cache, q, reported at
		// vendor/dep.example/q, above the start folder. S9 judges each
		// package alone and not each module: q is not exempt and is
		// named, though q/sub of the same module is exempt (decision 1 of
		// 2026-12-16). At main: exit 0 (measured), q first-party (the
		// fixture review of round 8, relayed).
		drVendoredCacheAt(t, drLayout{}, "vendor/dep.example/q/sub/mc")
		const in = "./vendor/dep.example/q/sub/..."
		drCacheStop(t, []string{"surface", in}, "1", in, q, dep)
		// Beside it: q's own folder, which holds both packages.
		drFirstParty(t, []string{"./vendor/dep.example/q/..."}, []string{q, sub}, []string{q})
	})
	t.Run("vendor-mode-a-link-to-the-vendor-directory", func(t *testing.T) {
		// o/vlink links to o/vendor, which holds the module cache at
		// vendor/mc. With links resolved in both paths, vlink holds the cache;
		// as written, vlink is not the vendor directory and q's reported
		// directory, vendor/dep.example/q, is not below vlink. Those two
		// comparisons are made as written (the owner's decision 4 of
		// 2026-12-16), so ./vlink/... stops. At main: exit 0 (measured),
		// with dep.example/q first-party (a checker's probe, relayed).
		dir := drVendoredCacheAt(t, drLayout{}, "vendor/mc")
		if err := os.Symlink("vendor", filepath.Join(dir, "o", "vlink")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		drCacheStop(t, []string{"surface", "./vlink/..."}, "1", "./vlink/...", q, dep)
		// Beside it, in the same layout: the vendor directory as written.
		drFirstParty(t, []string{"./vendor/..."}, []string{q, sub}, []string{q})
	})
	t.Run("vendor-mode-a-members-own-vendor-folder-inside-the-root", func(t *testing.T) {
		// Workspace vendor mode: the Go command reads w/vendor, beside
		// go.work. Member o2, below the workspace directory, has a folder
		// vendor/ of its own that holds the module cache. ./vendor/...
		// typed in o2 matched q and q/sub through the cache, reported in
		// w/vendor: o2/vendor is not the vendor directory the Go command
		// reads, and the run stops (decision 1 of 2026-12-16). At main:
		// exit 0 (measured), target ./o2/vendor/... (a checker's probe,
		// relayed). The exempt form in a workspace is pinned in
		// TestTheCacheStopDoesNotReachItsNearestCases.
		dir := drBuild(t, drLayout{vendor: true, cache: "w/o2/vendor/mc", work: "use ./m\nuse ./o2\n",
			files: map[string]string{"w/o2/go.mod": "module example.com/o2\n\ngo 1.25\n", "w/o2/o2.go": "package o2\n"}})
		drCacheStop(t, []string{"surface", "./o2/vendor/..."}, "1", "./o2/vendor/...", q, dep)
		drFrom(t, filepath.Join(dir, "w", "o2"))
		drCacheStop(t, []string{"surface", "./vendor/..."}, "1", "./vendor/...", q, dep)
	})
	t.Run("a-module-replaced-by-a-version", func(t *testing.T) {
		// dep.example/q v1.0.0 is replaced by dep.example/q2 v1.3.0, a
		// version and no directory. The Go command reports the package's
		// module as dep.example/q v1.0.0 and the replacement beside it
		// (measured with go1.27.1), and the message names that module and
		// that version, not the replacement's (the owner's decision 13 of
		// 2026-12-16). At main: the internal invariant (measured).
		q2 := drMod{"dep.example/q2", "v1.3.0", "", drQ.files}
		drBuild(t, drLayout{mods: []drMod{q2}, modExtra: "\nreplace dep.example/q => dep.example/q2 v1.3.0\n"})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", q, dep)
	})
	t.Run("a-link-inside-the-cache-that-leads-above-it", func(t *testing.T) {
		// The module cache is o/x/modcache, and o/x/modcache/up links to
		// o/x. ./x/modcache/up/... starts, as written, inside the cache;
		// with links resolved its start folder is o/x, which holds the
		// cache, and the Go command lists for it the packages it lists
		// for ./x/... (measured with go1.27.1). The resolved paths decide
		// (the owner's decision 12 of 2026-12-16), so both spellings stop.
		// At main: exit 0 in both, with dep.example/q first-party
		// (measured).
		dir := drOwnModule(t, drLayout{cache: "o/x/modcache"})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		if err := os.Symlink("..", filepath.Join(o, "x", "modcache", "up")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		drCacheStop(t, []string{"surface", "./x/modcache/up/..."}, "1", "./x/modcache/up/...", q, dep)
		drCacheStop(t, []string{"surface", "./x/..."}, "1", "./x/...", q, dep)
		// Beside them: the cache itself.
		drFirstParty(t, []string{"./x/modcache/..."}, []string{q, sub}, []string{q})
	})
	t.Run("vendor-mode-the-cache-at-a-folder-that-holds-a-vendored-module", func(t *testing.T) {
		// The module cache is vendor/dep.example, the folder that also
		// holds the vendored q, so the Go command reports q and q/sub
		// inside the cache. Each pattern starts above the cache and is
		// not kept by S9's exception: the first two by their text after
		// the start folder; the third because vlink, a link to vendor,
		// is as written not the vendor directory, nor are the packages
		// reported at or below it. At main:
		// exit 0 in all three (measured). ./vendor/... in this layout
		// is kept: TestTheCacheStopDoesNotReachItsNearestCases, the
		// subtest of the same name.
		dir := drVendoredCacheAt(t, drLayout{}, "vendor/dep.example")
		drCacheStop(t, []string{"surface", "./vendor/.../sub"}, "1", "./vendor/.../sub", sub, dep)
		drCacheStop(t, []string{"surface", "./vendor/d.../..."}, "1", "./vendor/d.../...", q, dep)
		if err := os.Symlink("vendor", filepath.Join(dir, "o", "vlink")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		drCacheStop(t, []string{"surface", "./vlink/..."}, "1", "./vlink/...", q, dep)
	})
	t.Run("vendor-mode-a-narrower-wildcard-beside-the-cache", func(t *testing.T) {
		// The module cache is vendor/mc. ./vendor/dep... starts above it
		// and its text after the start folder is not exactly `...`, so
		// S9 stops it, though it matched the vendored q and q/sub that
		// it matches with the cache elsewhere (measured with go1.27.1). At
		// main: exit 0 (measured). The same pattern with the cache reached
		// through a link that leads out of vendor/ is kept:
		// TestTheCacheStopDoesNotReachItsNearestCases.
		drVendoredCacheAt(t, drLayout{}, "vendor/mc")
		drCacheStop(t, []string{"surface", "./vendor/dep..."}, "1", "./vendor/dep...", q, dep)
	})
	t.Run("a-first-download-into-an-empty-cache", func(t *testing.T) {
		// GOMODCACHE names o/newcache, which does not exist, and the run
		// may download from the fixture's own proxy. In the first run
		// the Go command creates the cache and fills it, and ./...
		// matched o's packages alone, q being listed as an import only:
		// no package qualifies and the run exits 0 with q external,
		// which is main's result (measured). In the second run the
		// cache is there, ./... matched q in it and S9 stops the run;
		// at main it exits 0 with dep.example/q first-party (measured).
		dir := drOwnModule(t, drLayout{cache: "gmc"})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		cache := filepath.Join(o, "newcache")
		if _, err := os.Lstat(cache); !os.IsNotExist(err) {
			t.Fatalf("the cache %s is to be absent before the first run: %v", cache, err)
		}
		t.Setenv("GOMODCACHE", cache)
		t.Setenv("GOPROXY", "file://"+filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")))
		args := []string{"surface", "--json", "--allow-download", "./..."}
		got, out, stderr := drRuns(args)
		if got != exitOK || stderr != "" {
			t.Fatalf("depmag %q, first run: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, stderr)
		}
		var doc struct {
			Matched []string `json:"matched_packages"`
			First   []string `json:"first_party_modules"`
			Modules []struct {
				Module string `json:"module"`
				Class  string `json:"class"`
			} `json:"modules"`
		}
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			t.Fatal(err)
		}
		class := ""
		for _, m := range doc.Modules {
			if m.Module == q {
				class = m.Class
			}
		}
		if !slices.Equal(doc.Matched, []string{"example.com/o", "example.com/o/app/sub"}) ||
			!slices.Equal(doc.First, []string{"example.com/o"}) || class != "external" {
			t.Errorf("depmag %q, first run: matched_packages %v, first_party_modules %v, class of %s %q, want o's two packages, example.com/o and external",
				args, doc.Matched, doc.First, q, class)
		}
		if _, err := os.Stat(filepath.Join(cache, "dep.example", "q@v1.0.0", "q.go")); err != nil {
			t.Fatalf("the first run is to leave q in the cache: %v", err)
		}
		drCacheStop(t, []string{"surface", "--allow-download", "./..."}, "1", "./...", q, dep)
	})
	t.Run("a-cache-path-the-go-command-cleans", func(t *testing.T) {
		// The module cache's path is GOMODCACHE cleaned by text, as the
		// Go command cleans it, before any link is followed (the
		// owner's decision 18 of 2026-12-16), and the message names
		// that path (decision 21). The Go command read the cache at
		// o/modcache in each leaf and ./... matched q in it; at main
		// each exits 0 with dep.example/q first-party (measured).
		build := func(t *testing.T) (string, string) {
			dir := drOwnModule(t, drLayout{})
			o := filepath.Join(dir, "o")
			drFromAlone(t, o)
			return dir, o
		}
		for _, beside := range []bool{false, true} {
			name := "dot-dot-after-a-link-with-nothing-beside-its-target"
			if beside {
				name = "dot-dot-after-a-link-with-a-folder-beside-its-target"
			}
			t.Run(name, func(t *testing.T) {
				// o/lnk leads to far/a/b, and GOMODCACHE is the string
				// <o>/lnk/../modcache, not cleaned. Followed through the
				// link it names far/a/modcache, which does not exist in
				// the first leaf and is an empty folder in the second.
				dir, o := build(t)
				if err := os.MkdirAll(filepath.Join(dir, "far", "a", "b"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(dir, "far", "a", "b"), filepath.Join(o, "lnk")); err != nil {
					t.Skip("cannot create a symlink here:", err)
				}
				if beside {
					if err := os.MkdirAll(filepath.Join(dir, "far", "a", "modcache"), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv("GOMODCACHE", o+"/lnk/../modcache")
				drCacheStopNaming(t, []string{"surface", "./..."}, "1", "./...", filepath.Join(o, "modcache"), q, dep)
			})
		}
		t.Run("a-trailing-slash", func(t *testing.T) {
			_, o := build(t)
			t.Setenv("GOMODCACHE", filepath.Join(o, "modcache")+"/")
			drCacheStopNaming(t, []string{"surface", "./..."}, "1", "./...", filepath.Join(o, "modcache"), q, dep)
		})
	})
	t.Run("vendor-mode-a-relative-cache-path", func(t *testing.T) {
		// GOMODCACHE is the relative path vendor/mc, which the Go
		// command accepts in vendor mode. A relative path counts from
		// the folder the Go command ran in (decision 18), so
		// the cache is o/vendor/mc, as in
		// vendor-mode-a-narrower-wildcard-beside-the-cache, and
		// ./vendor/dep... stops, the message naming the cleaned
		// absolute path. At main it exits 0 with dep.example/q
		// first-party. ./vendor/m.../sub the Go command refuses with
		// this spelling, and the refusal is passed on, at main too
		// (both measured with go1.27.1).
		dir := drVendoredCacheAt(t, drLayout{}, "vendor/mc")
		t.Setenv("GOMODCACHE", "vendor/mc")
		drCacheStopNaming(t, []string{"surface", "./vendor/dep..."}, "1", "./vendor/dep...",
			filepath.Join(dir, "o", "vendor", "mc"), q, dep)
		drRefused(t, []string{"./vendor/m.../sub"}, "outside main module or its selected dependencies")
	})
	t.Run("vendor-mode-a-cache-path-that-does-not-resolve-for-another-reason", func(t *testing.T) {
		// The module cache's path lies below vendor/ and cannot be
		// resolved, for a reason that does not confirm the cache
		// absent: the cleaned paths are then compared as written (the
		// owner's decisions 15 and 19 of 2026-12-16), o/vendor holds
		// the cache's path and ./vendor/dep..., which matched the
		// vendored q and q/sub and is not exempt, stops. At main each
		// exits 0 with dep.example/q first-party (measured).
		t.Run("a-loop-of-links", func(t *testing.T) {
			dir := drVendoredCacheAt(t, drLayout{}, "")
			vendor := filepath.Join(dir, "o", "vendor")
			if err := os.Symlink(filepath.Join(vendor, "_b"), filepath.Join(vendor, "_a")); err != nil {
				t.Skip("cannot create a symlink here:", err)
			}
			if err := os.Symlink(filepath.Join(vendor, "_a"), filepath.Join(vendor, "_b")); err != nil {
				t.Fatal(err)
			}
			t.Setenv("GOMODCACHE", filepath.Join(vendor, "_a", "cache"))
			drCacheStop(t, []string{"surface", "./vendor/dep..."}, "1", "./vendor/dep...", q, dep)
		})
		t.Run("a-folder-without-permission", func(t *testing.T) {
			dir := drVendoredCacheAt(t, drLayout{}, "")
			locked := filepath.Join(dir, "o", "vendor", "_locked")
			cache := filepath.Join(locked, "cache")
			if err := os.MkdirAll(cache, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(locked, 0o755) })
			if _, err := os.Lstat(cache); !os.IsPermission(err) {
				t.Skipf("a folder of mode 000 does not deny this user the path below it (%v), as when the tests run as root", err)
			}
			t.Setenv("GOMODCACHE", cache)
			drCacheStop(t, []string{"surface", "./vendor/dep..."}, "1", "./vendor/dep...", q, dep)
		})
	})
	t.Run("a-first-download-with-tests-only", func(t *testing.T) {
		// As a-first-download-into-an-empty-cache, with --tests=only,
		// which takes two listings. The first, with tests, creates
		// o/newcache and fills it, and ./... matched o's packages
		// alone in it; the second, without tests, finds q in the cache
		// and ./... matched it. The check follows each listing (the
		// owner's decision 20 of 2026-12-16), so the second stops the
		// run, through that load's own words. At main the run exits 0
		// with a report (measured).
		dir := drOwnModule(t, drLayout{cache: "gmc"})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		cache := filepath.Join(o, "newcache")
		if _, err := os.Lstat(cache); !os.IsNotExist(err) {
			t.Fatalf("the cache %s is to be absent before the run: %v", cache, err)
		}
		t.Setenv("GOMODCACHE", cache)
		t.Setenv("GOPROXY", "file://"+filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")))
		args := []string{"surface", "--allow-download", "--tests=only", "./..."}
		got, out, stderr := drRuns(args)
		if got != exitError || out != "" {
			t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, len(out), exitError)
		}
		if want := drTestsOnlySaid(drCacheSaid("1", "./...", cache, q, dep)); stderr != want {
			t.Errorf("depmag %q: stderr\n%q\nwant\n%q", args, stderr, want)
		}
	})
}

// TestTheCacheStopDoesNotReachItsNearestCases: beside each stop, the nearest
// pattern or layout that does not meet it and keeps today's handling.
func TestTheCacheStopDoesNotReachItsNearestCases(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	t.Run("the-cache-or-a-folder-inside-it", func(t *testing.T) {
		// The start folder is the module cache, or lies inside it: not
		// strictly above. From the workspace directory each is named.
		drOwnModule(t, drLayout{})
		for _, c := range [][2]string{
			{"../o/modcache/...", "module:example.com/o:modcache/..."},
			{"../o/modcache/.../sub", "module:example.com/o:modcache/.../sub"},
			{"../o/modcache/d.../...", "module:example.com/o:modcache/d.../..."},
			{"../o/modcache/dep.example/q...", "module:example.com/o:modcache/dep.example/q..."},
			{q + "/...", "module:dep.example/q:..."},
			// A pattern naming one directory into the cache.
			{q + "/sub", "module:dep.example/q:sub"},
			{q, "module:dep.example/q:."},
		} {
			drLabel(t, c[0], c[1])
		}
		// A pattern above the cache that matched none of its packages.
		drLabel(t, "../o/a...", "module:example.com/o:a...")
	})
	t.Run("inside-the-analysis-root", func(t *testing.T) {
		dir := drOwnModule(t, drLayout{})
		drFromAlone(t, filepath.Join(dir, "o"))
		// The cache named itself, and o's packages named one by one: the
		// dependency is then only imported.
		drLabel(t, "./modcache/...", "./modcache/...")
		drLabels(t, []string{".", "./app/sub"}, ".", "./app/sub")
		drLabel(t, "./a...", "./a...")
	})
	t.Run("vendor-mode-inside-the-analysis-root", func(t *testing.T) {
		// ./vendor/... starts beside the cache, not above it, and the
		// vendored packages it matches are the project's own by §2.1.
		drVendoredAlone(t, true)
		drLabel(t, "./vendor/...", "./vendor/...")
		drMatched(t, []string{"./vendor/..."}, "dep.example/q", "dep.example/q/sub")
		drLabels(t, []string{".", "./app/sub"}, ".", "./app/sub")
	})
	t.Run("vendor-mode-with-the-cache-outside", func(t *testing.T) {
		// The same vendored module with the module cache outside o: ./...
		// matches o's own packages alone, and nothing of q.
		drVendoredAlone(t, false)
		drLabel(t, "./...", "./...")
		drMatched(t, []string{"./..."}, "example.com/o", "example.com/o/app/sub")
		drLabel(t, "./.../sub", "./.../sub")
	})
	for _, c := range []struct {
		name string
		l    drLayout
	}{
		// The cache outside the start folder.
		{"the-cache-outside-the-start-folder", drLayout{cache: "gmc"}},
		// The cache in a folder the Go command's walk skips.
		{"a-hidden-cache", drLayout{cache: "o/.modcache"}},
		// The cached module has a go.mod, so the walk does not enter it.
		{"a-cached-module-with-its-own-go-mod", drLayout{
			mods: []drMod{{"dep.example/q", "v1.0.0", "module dep.example/q\n", drQ.files}}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := drOwnModule(t, c.l)
			drLabel(t, "../o/...", "module:example.com/o:...")
			drLabel(t, "../o/.../sub", "module:example.com/o:.../sub")
			drMatched(t, []string{"../o/..."}, "example.com/o", "example.com/o/app/sub")
			drFromAlone(t, filepath.Join(dir, "o"))
			drLabel(t, "./...", "./...")
			drLabel(t, "./.../sub", "./.../sub")
		})
	}
	t.Run("one-directory-that-holds-the-cache", func(t *testing.T) {
		// A vendored module of its own whose module cache lies below the
		// vendored package's folder, o/vendor/dep.example/q/mc. The
		// pattern naming that folder as one directory matched q, a
		// versioned dependency, and its folder holds the cache: it is not
		// a `...` pattern, and S9 covers `...` patterns alone. For
		// ./vendor/dep.example/q/... and ./vendor/... in this layout see
		// vendor-mode-at-or-below-the-vendor-directory.
		dir := drOwnModule(t, drLayout{cache: "gmc"})
		o := filepath.Join(dir, "o")
		goIn(t, o, []string{"GOWORK=off"}, "mod", "vendor")
		cache := filepath.Join(o, "vendor", "dep.example", "q", "mc")
		goIn(t, o, append(drProxyEnv(dir, cache), "GOFLAGS=-modcacherw -mod=mod"), "mod", "download")
		t.Setenv("GOMODCACHE", cache)
		drFromAlone(t, o)
		drLabel(t, "./vendor/dep.example/q", "./vendor/dep.example/q")
		drMatched(t, []string{"./vendor/dep.example/q"}, "dep.example/q")
	})
	t.Run("vendor-mode-at-or-below-the-vendor-directory", func(t *testing.T) {
		// S9's vendor exception (the owner's decision 1 of 2026-12-16),
		// in three layouts. The Go command reports q and q/sub in
		// vendor/dep.example/q in all three;
		// the matched packages and the first-party set are those of the
		// layout with the cache outside vendor/.
		both := []string{"dep.example/q", "dep.example/q/sub"}
		first := []string{"dep.example/q"}
		for _, rel := range []string{"", "vendor/mc", "vendor/dep.example/q/mc"} {
			drVendoredCacheAt(t, drLayout{}, rel)
			// It starts above the cache in the second and third layouts,
			// and there the exception keeps it.
			drFirstParty(t, []string{"./vendor/..."}, both, first)
			// This one starts above the cache in the third layout alone,
			// where q's own directory is the start folder and the
			// exception keeps it. In the first two it does not start
			// above the cache and S9 does not reach it.
			drFirstParty(t, []string{"./vendor/dep.example/q/..."}, both, first)
			if rel != "vendor/mc" {
				continue
			}
			// S9 reads the pattern in its canonical form: these
			// spellings of ./vendor/... are kept as it is.
			for _, p := range []string{"./vendor/.../", "./vendor/./...", "./vendor/dep.example/../..."} {
				drFirstParty(t, []string{p}, both, first)
			}
		}
		// The text after the start folder is not exactly `...`, so the
		// exception does not apply: with the cache at vendor/mc the
		// pattern matched q/sub through the cache and stops; with the
		// cache outside vendor/ it matches nothing.
		drVendoredCacheAt(t, drLayout{}, "vendor/mc")
		drCacheStop(t, []string{"surface", "./vendor/m.../sub"}, "1", "./vendor/m.../sub", "dep.example/q/sub", "dep.example/q v1.0.0")
		// Typed after ./vendor/..., whose packages are all exempt, it is
		// the first pattern that stops, at position 2.
		drCacheStop(t, []string{"surface", "./vendor/...", "./vendor/m.../sub"}, "2", "./vendor/m.../sub", "dep.example/q/sub", "dep.example/q v1.0.0")
		drVendoredCacheAt(t, drLayout{}, "")
		drNoMatch(t, "./vendor/m.../sub")
	})
	t.Run("vendor-mode-the-cache-at-a-folder-that-holds-a-vendored-module", func(t *testing.T) {
		// The module cache is vendor/dep.example, the folder that also
		// holds the vendored q. ./vendor/... starts above the cache, and
		// the Go command reports q and q/sub in vendor/dep.example/q,
		// below the start folder: both are exempt by S9, which does not
		// ask where a package's directory lies with respect to the cache
		// (the owner's decision 8 of 2026-12-16). The result is main's
		// (measured).
		both := []string{"dep.example/q", "dep.example/q/sub"}
		first := []string{"dep.example/q"}
		drVendoredCacheAt(t, drLayout{}, "vendor/dep.example")
		drFirstParty(t, []string{"./vendor/..."}, both, first)
		// Beside it: the patterns that start at the cache and inside it.
		drFirstParty(t, []string{"./vendor/dep.example/..."}, both, first)
		drFirstParty(t, []string{"./vendor/dep.example/q/..."}, both, first)
	})
	t.Run("vendor-mode-the-cache-holds-what-the-vendor-directory-does-not", func(t *testing.T) {
		// The module cache at vendor/dep.example again. In each layout
		// ./vendor/... reaches a cached folder that has no vendored
		// copy, the Go command refuses the run, and DepMag passes the
		// refusal through with no stop of its own (measured at main with
		// go1.27.1).
		refused := func(t *testing.T, want string) {
			t.Helper()
			got := drFail(t, []string{"./vendor/..."})
			if !strings.Contains(got, want) || strings.Contains(got, drCacheMark) {
				t.Errorf("depmag surface ./vendor/...: stderr\n%s\nwant the Go command's refusal, %q, and not the cache stop", got, want)
			}
		}
		t.Run("a-package-the-main-module-does-not-import", func(t *testing.T) {
			// q's cached copy holds q/extra, which o does not import and
			// the vendor directory does not hold.
			extra := drMod{"dep.example/q", "v1.0.0", "", map[string]string{"q.go": "package q\n",
				"sub/sub.go": "package sub\n", "extra/extra.go": "package extra\n"}}
			drVendoredCacheAt(t, drLayout{mods: []drMod{extra}}, "vendor/dep.example")
			refused(t, "cannot find module providing package dep.example/q/extra: import lookup disabled by -mod=vendor")
		})
		t.Run("an-older-version-of-a-vendored-module", func(t *testing.T) {
			// The cache also holds q at v0.9.0, which the build does not
			// select.
			old := drMod{"dep.example/q", "v0.9.0", "", map[string]string{"q.go": "package q\n", "sub/sub.go": "package sub\n"}}
			dir := drVendoredCacheAt(t, drLayout{mods: []drMod{old, drQ}}, "vendor/dep.example")
			goIn(t, filepath.Join(dir, "o"), append(drProxyEnv(dir, os.Getenv("GOMODCACHE")), "GOFLAGS=-modcacherw -mod=mod"),
				"mod", "download", "dep.example/q@v0.9.0")
			refused(t, "directory vendor/dep.example/dep.example/q@v0.9.0 outside main module or its selected dependencies")
		})
	})
	t.Run("a-package-in-the-cache-with-no-vendored-copy", func(t *testing.T) {
		// dep.example/r is required and not imported, so it has no
		// vendored copy; its files are in the cache, at vendor/mc or at
		// vendor/dep.example. ./vendor/... reaches r's cached folder and
		// the Go command refuses the run; DepMag passes the refusal
		// through, before any stop of its own. The refused record has no
		// module and no directory, so this pins that the refusal passes
		// through and not an order.
		r := drMod{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}}
		l := drLayout{mods: []drMod{drQ, r},
			require: []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0"},
			files: map[string]string{"o/go.mod": "module example.com/o\n\ngo 1.25\n\nrequire (\n\tdep.example/q v1.0.0\n\tdep.example/r v1.0.0\n)\n",
				"w/m/r.go": "package main\n\nimport _ \"dep.example/r\"\n"}}
		for _, rel := range []string{"vendor/mc", "vendor/dep.example"} {
			drVendoredCacheAt(t, l, rel)
			got := drFail(t, []string{"./vendor/..."})
			if !strings.Contains(got, "import lookup disabled by -mod=vendor") || strings.Contains(got, drCacheMark) {
				t.Errorf("the cache at %s: depmag surface ./vendor/...: stderr\n%s\nwant the Go command's refusal and not the cache stop", rel, got)
			}
		}
	})
	t.Run("the-cache-spelled-through-a-link-inside-it", func(t *testing.T) {
		// GOMODCACHE is spelled through a link that lies inside the
		// cache and leads back to it. As written the start folder of
		// each pattern into the cache holds the cache one element below
		// it; with links resolved in both paths it is the cache, or lies
		// inside it. The resolved paths decide (the owner's decision 12
		// of 2026-12-16): the run is not stopped. Typed in o, the result
		// is main's (measured). Typed in the workspace directory the
		// pattern is named, the first by member o and the second by the
		// package of its start folder, which the Go command reports
		// through the link; at main both fail with the internal
		// invariant (measured). Beside them, ./... typed in o starts
		// above the cache by both comparisons and stops; at main it
		// exits 0 with dep.example/q first-party (measured).
		both := []string{"dep.example/q", "dep.example/q/sub"}
		first := []string{"dep.example/q"}
		for _, c := range [][5]string{
			// The link is the cache's own folder: resolved, the start
			// folder is the cache.
			{"modcache/self", ".", "./modcache/...", "../o/modcache/...", "module:example.com/o:modcache/..."},
			// The link lies in q's cached folder and leads to the
			// cache's root: resolved, the start folder is inside it.
			{"modcache/dep.example/q@v1.0.0/up", "../..", "./modcache/dep.example/q@v1.0.0/...",
				"../o/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:..."},
		} {
			dir := drOwnModule(t, drLayout{})
			o := filepath.Join(dir, "o")
			link := filepath.Join(o, filepath.FromSlash(c[0]))
			if err := os.Symlink(filepath.FromSlash(c[1]), link); err != nil {
				t.Skip("cannot create a symlink here:", err)
			}
			t.Setenv("GOMODCACHE", link)
			drLabel(t, c[3], c[4])
			drFromAlone(t, o)
			drFirstParty(t, []string{c[2]}, both, first)
			drCacheStop(t, []string{"surface", "./..."}, "1", "./...", "dep.example/q", "dep.example/q v1.0.0")
		}
	})
	t.Run("a-link-inside-the-cache-to-the-module-root", func(t *testing.T) {
		// o/modcache/up links to o, the main module's root. The Go
		// command refuses a pattern typed through it, and DepMag passes
		// the refusal through (measured at main with go1.27.1). The link
		// that leads to a folder below the root is accepted and stops:
		// a-link-inside-the-cache-that-leads-above-it, in
		// TestAPatternAboveTheModuleCacheThatMatchedADependencyStops.
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		if err := os.Symlink("..", filepath.Join(o, "modcache", "up")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		got := drFail(t, []string{"./modcache/up/..."})
		if want := "directory prefix modcache/up does not contain main module or its selected dependencies"; !strings.Contains(got, want) || strings.Contains(got, drCacheMark) {
			t.Errorf("depmag surface ./modcache/up/...: stderr\n%s\nwant the Go command's refusal, %q, and not the cache stop", got, want)
		}
	})
	t.Run("a-cache-link-that-leads-outside-the-start-folder", func(t *testing.T) {
		// GOMODCACHE is spelled through a link below the start folder
		// that leads to a cache outside it. As written the start folder
		// holds the cache; with links resolved in both paths it does
		// not, and the resolved paths decide (decision 12 of
		// 2026-12-16): no stop. The walk does not follow the link, so
		// the pattern matched nothing of the cache. Both results are
		// main's (measured). The leaf vendor-mode pins the decision; in
		// module-mode no package qualifies under any comparison, so
		// that leaf is a control.
		t.Run("module-mode", func(t *testing.T) {
			dir := drOwnModule(t, drLayout{cache: "gmc"})
			o := filepath.Join(dir, "o")
			drFromAlone(t, o)
			link := filepath.Join(o, "cache-link")
			if err := os.Symlink(filepath.FromSlash("../gmc"), link); err != nil {
				t.Skip("cannot create a symlink here:", err)
			}
			t.Setenv("GOMODCACHE", link)
			drFirstParty(t, []string{"./..."}, []string{"example.com/o", "example.com/o/app/sub"}, []string{"example.com/o"})
			drExternal(t, []string{"./..."}, "dep.example/q")
		})
		t.Run("vendor-mode", func(t *testing.T) {
			// ./vendor/dep... is not exactly `...` after its start
			// folder, so the exception would not keep it: it is kept
			// because it does not start above the cache. With the cache
			// physically at vendor/mc it stops:
			// vendor-mode-a-narrower-wildcard-beside-the-cache.
			dir := drVendoredCacheAt(t, drLayout{}, "")
			link := filepath.Join(dir, "o", "vendor", "cache-link")
			if err := os.Symlink(filepath.FromSlash("../../gmc"), link); err != nil {
				t.Skip("cannot create a symlink here:", err)
			}
			t.Setenv("GOMODCACHE", link)
			drFirstParty(t, []string{"./vendor/dep..."}, []string{"dep.example/q", "dep.example/q/sub"}, []string{"dep.example/q"})
		})
	})
	t.Run("vendor-mode-a-module-cache-that-does-not-exist", func(t *testing.T) {
		// GOMODCACHE names a folder below vendor/ that does not exist,
		// or a link below vendor/ to a folder that does not exist, the
		// link's target being a path below vendor/ too, so that neither
		// the link nor its text puts the cache apart from the start
		// folder.
		// ./vendor/dep... matched the vendored q and q/sub, and its text
		// after the start folder is not exactly `...`; as written the
		// start folder holds the cache's path. A module cache that is
		// confirmed not to exist does not stop the run (the owner's
		// decision 15 of 2026-12-16). Both results are main's, and the
		// cache is still absent after the run (measured). With the
		// cache physically at vendor/mc the pattern stops:
		// vendor-mode-a-narrower-wildcard-beside-the-cache, in
		// TestAPatternAboveTheModuleCacheThatMatchedADependencyStops.
		both := []string{"dep.example/q", "dep.example/q/sub"}
		first := []string{"dep.example/q"}
		for _, linked := range []bool{false, true} {
			dir := drVendoredCacheAt(t, drLayout{}, "")
			cache := filepath.Join(dir, "o", "vendor", "nocache")
			if linked {
				cache = filepath.Join(dir, "o", "vendor", "cache-link")
				if err := os.Symlink(filepath.Join(dir, "o", "vendor", "nowhere"), cache); err != nil {
					t.Skip("cannot create a symlink here:", err)
				}
			}
			t.Setenv("GOMODCACHE", cache)
			drFirstParty(t, []string{"./vendor/dep..."}, both, first)
			if _, err := os.Stat(cache); !os.IsNotExist(err) {
				t.Errorf("the cache %s is to be absent after the run: %v", cache, err)
			}
		}
	})
	t.Run("vendor-mode-a-module-cache-path-that-is-no-folder", func(t *testing.T) {
		// GOMODCACHE names a regular file below vendor/, or a path
		// through one. The Go command accepts each in vendor mode and
		// lists the vendored q and q/sub for ./vendor/dep... There is
		// definitely no cache folder, so the cache is confirmed absent
		// and the run is not stopped (the owner's decision 19 of
		// 2026-12-16). Both results are main's (measured).
		both := []string{"dep.example/q", "dep.example/q/sub"}
		first := []string{"dep.example/q"}
		for _, through := range []bool{false, true} {
			dir := drVendoredCacheAt(t, drLayout{}, "")
			cache := filepath.Join(dir, "o", "vendor", "afile")
			if err := os.WriteFile(cache, []byte("not a folder\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if through {
				cache = filepath.Join(cache, "cache")
			}
			t.Setenv("GOMODCACHE", cache)
			drFirstParty(t, []string{"./vendor/dep..."}, both, first)
		}
	})
	t.Run("vendor-mode-a-chain-of-links-that-ends-outside-the-start-folder", func(t *testing.T) {
		// GOMODCACHE lies below vendor/ as written, through a chain of
		// sixty-four links that ends in a folder outside o. The operating
		// system refuses to open the path for its number of links; S9
		// resolves a path link by link, reaches the folder outside, and
		// compares the resolved paths: the start folder does not hold
		// the cache and the run is not stopped (the owner's decisions
		// 12 and 19 of 2026-12-16). A check by one lookup of the whole
		// path would take the cautious comparison and stop. The result
		// is main's (measured). Beside it, a loop of links stops:
		// vendor-mode-a-cache-path-that-does-not-resolve-for-another-reason.
		dir := drVendoredCacheAt(t, drLayout{}, "")
		vendor := filepath.Join(dir, "o", "vendor")
		outside := filepath.Join(dir, "outside")
		if err := os.MkdirAll(filepath.Join(outside, "cache"), 0o755); err != nil {
			t.Fatal(err)
		}
		previous := outside
		for i := 63; i >= 0; i-- {
			link := filepath.Join(vendor, "_c"+string(rune('a'+i/26))+string(rune('a'+i%26)))
			if err := os.Symlink(previous, link); err != nil {
				t.Skip("cannot create a symlink here:", err)
			}
			previous = link
		}
		cache := filepath.Join(previous, "cache")
		if _, err := os.Stat(cache); err == nil {
			t.Skip("the operating system opens a path through sixty-four links here, so the two ways of resolving it agree")
		}
		t.Setenv("GOMODCACHE", cache)
		drFirstParty(t, []string{"./vendor/dep..."}, []string{"dep.example/q", "dep.example/q/sub"}, []string{"dep.example/q"})
	})
	t.Run("a-cache-path-the-go-command-refuses", func(t *testing.T) {
		// Two spellings of GOMODCACHE the Go command refuses, whose
		// refusal is passed on as main passes it on (measured with go1.27.1;
		// the owner's decision 18 of 2026-12-16): a relative path in module
		// mode, and the cache's own folder in another letter case,
		// where the file system folds case.
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		t.Setenv("GOMODCACHE", "modcache")
		drRefused(t, []string{"./..."}, "GOMODCACHE entry is relative; must be absolute path")
		upper := filepath.Join(o, "MODCACHE")
		a, err := os.Stat(filepath.Join(o, "modcache"))
		if err != nil {
			t.Fatal(err)
		}
		if b, err := os.Stat(upper); err != nil || !os.SameFile(a, b) {
			t.Logf("o/MODCACHE and o/modcache are not one folder here (%v): the letter-case spelling is not run", err)
			return
		}
		t.Setenv("GOMODCACHE", upper)
		drRefused(t, []string{"./..."}, "outside main module or its selected dependencies")
	})
	t.Run("workspace-vendor-mode-the-vendor-directory-beside-go-work", func(t *testing.T) {
		// The workspace directory is itself a member, vendored, with the
		// module cache at w/vendor/mc. w/vendor is the vendor directory
		// the Go command reads in a workspace, the one beside go.work:
		// ./vendor/... typed in w starts above the cache and is kept by
		// S9's exception (decision 1 of 2026-12-16). Beside it, a
		// member's own vendor folder, which the Go command does not read,
		// stops: vendor-mode-a-members-own-vendor-folder-inside-the-root.
		drBuild(t, drLayout{vendor: true, cache: "w/vendor/mc", work: "use .\nuse ./m\n",
			files: map[string]string{"w/go.mod": "module example.com/w\n\ngo 1.25\n", "w/w.go": "package w\n"}})
		drFirstParty(t, []string{"./vendor/..."}, []string{"dep.example/q", "dep.example/q/sub"}, []string{"dep.example/q"})
	})
	t.Run("a-dependency-replaced-by-a-directory", func(t *testing.T) {
		// dep.example/z is replaced by the directory o/third/z@v1, which
		// holds the module cache. The pattern matched z's package alone,
		// which a directory replacement supplies: no stop. Beside it, the
		// pattern that also matched q in the cache stops.
		drBuild(t, drLayout{cache: "o/third/z@v1/mc",
			require:  []string{"dep.example/q v1.0.0", "dep.example/z v0.0.0"},
			imports:  []string{"dep.example/q", "dep.example/q/sub", "dep.example/z/zz"},
			modExtra: "\nreplace dep.example/z => ../../o/third/z@v1\n",
			files: map[string]string{"o/third/z@v1/go.mod": "module dep.example/z\n\ngo 1.25\n",
				"o/third/z@v1/zz/zz.go": "package zz\n"}})
		drLabel(t, "../o/third/z@v1/z.../...", "module:dep.example/z:z.../...")
		drMatched(t, []string{"../o/third/z@v1/z.../..."}, "dep.example/z/zz")
		drCacheStop(t, []string{"surface", "../o/third/z@v1/..."}, "1", "../o/third/z@v1/...", "dep.example/q", "dep.example/q v1.0.0")
	})
}

// TestTheCacheStopsPlaceAmongTheErrors: one case for each pair the order
// ranks (the owner's answer Q3 of 2026-12-15), each beside the run that
// shows the other error alone.
func TestTheCacheStopsPlaceAmongTheErrors(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	const r, rDep = "dep.example/r", "dep.example/r v1.0.0"
	const bPkg, bMod = "dep.example/q/sub", "dep.example/r"
	// The pattern matched dep.example/r in the cache and nothing else.
	const above = "../o/.../r@v1.0.0"
	clean := drVendored(t, "a.example/o")
	edit := drVendored(t, "a.example/o")
	moveToModule(t, filepath.Join(edit, "vendor"), bPkg, bMod, "sub")
	cacheOf := func(root string) string { return filepath.Join(filepath.Dir(root), "o", "modcache") }
	t.Run("the-earlier-checks-of-the-target-come-first", func(t *testing.T) {
		drFrom(t, clean)
		t.Setenv("GOMODCACHE", cacheOf(clean))
		writeFiles(t, filepath.Dir(clean), map[string]string{"elsewhere/e.go": "package e\n"})
		drCacheStop(t, []string{"surface", above}, "1", above, r, rDep)
		for _, c := range [][2]string{
			// A reserved name and an unanchored wildcard.
			{"all", "reserved name"},
			{"...", "unanchored wildcard"},
			// A pattern that matches no package (the per-pattern check).
			{"../o/modcache/cache/...", "matches no package"},
			// The same check for a folder that does not exist.
			{"../nowhere", "matches no package"},
			// The Go command's own refusal: a folder outside every member.
			// The refusal is the same whether or not the folder exists
			// (measured with go1.27.1 by a review); here it exists.
			{"../elsewhere/...", "directory prefix ../elsewhere does not contain modules listed in go.work"},
		} {
			got := drFail(t, []string{above, c[0]})
			if !strings.Contains(got, c[1]) || strings.Contains(got, drCacheMark) {
				t.Errorf("depmag surface %s %s: stderr\n%s\nwant the earlier check's error, holding %s, and not the cache stop", above, c[0], got, c[1])
			}
		}
	})
	t.Run("the-vendor-refusal-comes-first", func(t *testing.T) {
		// A third member's root lies inside member o's vendor directory,
		// which also holds the module cache: ../o/vendor/... is refused
		// for the layout (ADR-0012, D4) before the cache stop is reached.
		// Without that member the same pattern is the cache stop's
		// (a-pattern-the-vendor-rule-labels).
		drBuild(t, drLayout{vendor: true, cache: "o/vendor/mc", work: "use ./m\nuse ../o\nuse ../o/vendor/x\n",
			files: map[string]string{"o/vendor/x/go.mod": "module example.com/x\n\ngo 1.25\n", "o/vendor/x/x.go": "package x\n"}})
		got := drFail(t, []string{"../o/vendor/..."})
		if !strings.Contains(got, "target is refused: it lies in a workspace member's vendor directory") || strings.Contains(got, drCacheMark) {
			t.Errorf("depmag surface ../o/vendor/...: stderr\n%s\nwant the vendor refusal and not the cache stop", got)
		}
	})
	t.Run("before-an-unreadable-configuration", func(t *testing.T) {
		drFrom(t, clean)
		t.Setenv("GOMODCACHE", cacheOf(clean))
		// The configuration's error alone.
		got, out, stderr := drRuns([]string{"surface", "--config", "./nope.json", "./m"})
		if got != exitError || out != "" || stderr != "depmag: --config nope.json: no such file\n" {
			t.Errorf("exit %d, stderr\n%q\nwant the configuration's error", got, stderr)
		}
		drCacheStop(t, []string{"surface", "--config", "./nope.json", above}, "1", above, r, rDep)
		drCacheStop(t, []string{"surface", "--config", "./nope.json", "./m", above}, "2", above, r, rDep)
	})
	t.Run("before-a-configuration-in-the-matched-cached-module", func(t *testing.T) {
		// Inside the analysis root, from member o. A .depmag.json in the
		// cached module ./... matched is a configuration candidate (§4.6):
		// malformed, or in conflict with a second one at o's root, it would
		// be reported by discovery. The cache stop comes first. Beside it,
		// ./modcache/..., which names the cache, still reports the broken
		// configuration.
		const dep = "dep.example/q v1.0.0"
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		inCache := filepath.Join("modcache", "dep.example", "q@v1.0.0", ".depmag.json")
		writeFiles(t, o, map[string]string{inCache: "{not json\n"})
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", "dep.example/q", dep)
		if got := drFail(t, []string{"./modcache/..."}); !strings.Contains(got, "not a valid configuration") {
			t.Errorf("depmag surface ./modcache/...: stderr\n%s\nwant the configuration's error", got)
		}
		// A valid one there and a second at o's root: a conflict.
		const cfg = `{"ownership":{}}` + "\n"
		writeFiles(t, o, map[string]string{inCache: cfg, ".depmag.json": cfg})
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", "dep.example/q", dep)
		if got := drFail(t, []string{".", "./modcache/..."}); !strings.Contains(got, "more than one ownership configuration applies") {
			t.Errorf("depmag surface . ./modcache/...: stderr\n%s\nwant the conflict", got)
		}
	})
	t.Run("before-B", func(t *testing.T) {
		drFrom(t, edit)
		t.Setenv("GOMODCACHE", cacheOf(edit))
		// B alone, on a pattern naming one directory and on a `...`
		// pattern that starts inside the cache.
		drOutside(t, []string{"surface", q + "/sub"}, "1", bPkg, bMod)
		drOutside(t, []string{"surface", q + "/..."}, "1", bPkg, bMod)
		// B on pattern 1 and the cache stop on pattern 2: the cache stop.
		drCacheStop(t, []string{"surface", q + "/sub", above}, "2", above, r, rDep)
		drCacheStop(t, []string{"surface", q + "/...", above}, "2", above, r, rDep)
		// B and the cache stop on one pattern: ../o/... matched q/sub,
		// which the Go command places in dep.example/r, and starts above
		// the cache. The cache stop names the first package of a versioned
		// dependency in byte order, which is not the package B would name.
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example", "dep.example v1.0.0")
	})
	t.Run("before-a-finding-of-graph-dependent-validation", func(t *testing.T) {
		const cfg = `{"ownership":{"external":["example.com/m"]}}` + "\n"
		const finding = "the ownership configuration cannot be applied to this target"
		writeFiles(t, clean, map[string]string{"cfg.json": cfg})
		t.Cleanup(func() { os.Remove(filepath.Join(clean, "cfg.json")) })
		drFrom(t, clean)
		t.Setenv("GOMODCACHE", cacheOf(clean))
		got, out, stderr := drRuns([]string{"surface", "--config", "./cfg.json", "./m"})
		if got != exitError || out != "" || !strings.Contains(stderr, finding) {
			t.Errorf("exit %d, stderr\n%s\nwant the validation's finding", got, stderr)
		}
		drCacheStop(t, []string{"surface", "--config", "./cfg.json", "./m", above}, "2", above, r, rDep)
	})
	t.Run("before-B-prime", func(t *testing.T) {
		drFrom(t, edit)
		t.Setenv("GOMODCACHE", cacheOf(edit))
		// ./m only imports q/sub: B' alone.
		drListed(t, []string{"surface", "./m"}, bPkg, bMod)
		drCacheStop(t, []string{"surface", "./m", above}, "2", above, r, rDep)
	})
	t.Run("with-two-records-under-one-id", func(t *testing.T) {
		// The listing with tests holds two different records under one
		// ID (DEFECTS.md D60): the test program of cmd/m and the package
		// cmd/m.test. The cache stop is one of the target's own findings:
		// its whole message, the fix-it line included, comes first and the
		// conflict after it (the owner's decision 4 of 2026-12-16). Without
		// tests there is no conflict and the cache stop stands alone.
		dir := drOwnModule(t, drLayout{files: map[string]string{
			"o/cmd/m/main.go":      "package main\n\nfunc main() {}\n",
			"o/cmd/m/m_test.go":    "package main\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) {}\n",
			"o/cmd/m.test/main.go": "package main\n\nimport _ \"dep.example/q\"\n\nfunc main() {}\n",
		}})
		drFromAlone(t, filepath.Join(dir, "o"))
		const dep = "dep.example/q v1.0.0"
		drCacheStop(t, []string{"surface", "--tests=exclude", "./..."}, "1", "./...", "dep.example/q", dep)
		const conflict = `the Go command listed two different packages with the ID "example.com/o/cmd/m.test"`
		// The conflict alone, where no pattern meets the cache stop.
		if got := drFail(t, []string{"--tests=include", "./cmd/..."}); !strings.Contains(got, conflict) || strings.Contains(got, drCacheMark) {
			t.Errorf("depmag surface --tests=include ./cmd/...: stderr\n%s\nwant the conflict alone", got)
		}
		got := drFail(t, []string{"--tests=include", "./..."})
		said := drCacheSaid("1", "./...", os.Getenv("GOMODCACHE"), "dep.example/q", dep)
		if rest, ok := strings.CutPrefix(got, said); !ok || !strings.Contains(rest, conflict) {
			t.Errorf("depmag surface --tests=include ./...: stderr\n%s\nwant the cache stop's whole message first and the conflict after it", got)
		}
	})
	t.Run("a-target-whose-packages-belong-to-no-module", func(t *testing.T) {
		// A control, not an order case: such a target matched no versioned
		// module, so it cannot meet the cache stop. From member o, whose
		// folder holds the cache, §4.3.1's stop is unchanged.
		dir := drOwnModule(t, drLayout{})
		drFromAlone(t, filepath.Join(dir, "o"))
		if got := drFail(t, []string{"errors"}); !strings.Contains(got, "own no module") {
			t.Errorf("depmag surface errors: stderr\n%s\nwant §4.3.1's stop", got)
		}
	})
}

// TestTheCacheStopsTwoRemedies: the two remedies the fix-it line names, in
// module mode and in vendor mode, in a module of its own and in a
// workspace. Each exits 0 and reports dep.example/q as external. Beside
// them, GOMODCACHE changed alone, with the old cache left inside the
// scanned folder, is no remedy: the Go command refuses the run.
func TestTheCacheStopsTwoRemedies(t *testing.T) {
	const dep = "dep.example/q v1.0.0"
	const q = "dep.example/q"
	// moved moves the fixture's own module cache out of the scanned folder
	// and sets GOMODCACHE to its new location.
	moved := func(t *testing.T, dir string) {
		t.Helper()
		to := filepath.Join(dir, "moved")
		if err := os.Rename(filepath.Join(dir, "o", "modcache"), to); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOMODCACHE", to)
	}
	// alone sets GOMODCACHE to an empty folder outside the scanned one and
	// leaves the old cache where it is.
	alone := func(t *testing.T, dir string) {
		t.Helper()
		to := filepath.Join(dir, "elsewhere")
		if err := os.MkdirAll(to, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOMODCACHE", to)
	}
	t.Run("a-module-of-its-own", func(t *testing.T) {
		dir := drOwnModule(t, drLayout{})
		drFromAlone(t, filepath.Join(dir, "o"))
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", q, dep)
		drExternal(t, []string{".", "./app/sub"}, q)
		moved(t, dir)
		drExternal(t, []string{"./..."}, q)
	})
	t.Run("a-vendored-module-of-its-own", func(t *testing.T) {
		o := drVendoredAlone(t, true)
		dir := filepath.Dir(o)
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", q, dep)
		drExternal(t, []string{".", "./app/sub"}, q)
		old := os.Getenv("GOMODCACHE")
		alone(t, dir)
		drRefused(t, []string{"./..."}, "outside main module or its selected dependencies")
		t.Setenv("GOMODCACHE", old)
		moved(t, dir)
		drExternal(t, []string{"./..."}, q)
	})
	t.Run("workspace-vendor-mode", func(t *testing.T) {
		dir := drBuild(t, drLayout{vendor: true})
		drCacheStop(t, []string{"surface", "./m", "../o/..."}, "2", "../o/...", q, dep)
		drExternal(t, []string{"./m", "../o"}, q)
		old := os.Getenv("GOMODCACHE")
		alone(t, dir)
		drRefused(t, []string{"./m", "../o/..."}, "not one of the workspace modules")
		t.Setenv("GOMODCACHE", old)
		moved(t, dir)
		drExternal(t, []string{"./m", "../o/..."}, q)
	})
}
