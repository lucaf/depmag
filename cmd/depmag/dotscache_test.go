package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ADR-0013 (Proposed): the cache stop, the owner's decision of 2026-12-13.
//
//	"Stop only when the same pattern starts strictly above the configured Go
//	module cache and directly matches a versioned dependency supplied
//	without a directory replacement. Name the pattern and dependency in the
//	error, and return no report."
//
// It covers every filesystem-path pattern containing `...`, inside and
// outside the analysis root. The folder the pattern starts in holds the
// module cache where the cache lies below it by whole path elements, as
// both are written or once symbolic links are resolved on both. A start
// folder that is the cache, or lies inside it, does not stop; neither does a
// pattern naming one directory, nor a dependency that is only imported.
//
// Order (ADR-0013, proposed for the owner's approval): today's early errors
// and configuration discovery; then stop B and naming, patterns in typed
// order; then the cache stop, patterns in typed order; then graph-dependent
// validation; then stop B'.
//
// The message is a draft for the owner's approval. It is pinned whole
// through drCacheSaid, with nothing on standard output, so that a change of
// wording is made in one place.
//
// The branch's base is main, whose code has no such stop: until the code
// round each stop asserted here fails. Inside the analysis root main exits 0
// and counts the dependency as the project's own code; outside it main
// fails with an internal invariant (measured, ADR-0013).

// drCacheSaid is the cache stop's draft message for typed pattern n, as
// typed, the package named and its module and version, with the module
// cache the Go command uses.
func drCacheSaid(n, pattern, cache, pkg, dep string) string {
	return "depmag: target pattern " + n + ", " + pattern + ", starts in a folder that holds the Go " +
		"module cache, " + cache + ", and it matched package " + pkg + " of the dependency " + dep +
		" itself: DepMag stops, because its result would count that dependency as the project's own code\n"
}

// drCacheStop asserts that depmag with args stops with exactly the cache
// stop's message, exit 2 with nothing on standard output. The cache named is
// GOMODCACHE as the test set it.
func drCacheStop(t *testing.T, args []string, n, pattern, pkg, dep string) {
	t.Helper()
	got, out, stderr := drRuns(args)
	if got != exitError || out != "" {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, len(out), exitError)
	}
	if want := drCacheSaid(n, pattern, os.Getenv("GOMODCACHE"), pkg, dep); stderr != want {
		t.Errorf("depmag %q: stderr\n%q\nwant\n%q", args, stderr, want)
	}
}

// drProxyEnv is the environment of a Go command that fills a module cache
// from the proxy drBuild wrote beside the layout dir.
func drProxyEnv(dir, cache string) []string {
	return []string{"GOPROXY=file://" + filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")),
		"GOFLAGS=-modcacherw", "GOSUMDB=off", "GONOPROXY=none", "GOPRIVATE=", "GOWORK=off", "GOMODCACHE=" + cache}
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
		drFrom(t, filepath.Join(dir, "o"))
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
	})
	t.Run("vendor-mode-inside-the-analysis-root", func(t *testing.T) {
		// The Go command reports q's packages in o/vendor, with no folder
		// for the module (measured). At main both exit 0 with dep.example/q
		// first-party.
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
		// hold o/modcache; with links resolved on both it does.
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
	t.Run("a-module-replaced-by-a-version", func(t *testing.T) {
		// dep.example/q is replaced by dep.example/q2 v1.0.0, a version and
		// no directory: the dependency is named by the module required.
		q2 := drMod{"dep.example/q2", "v1.0.0", "", drQ.files}
		drBuild(t, drLayout{mods: []drMod{q2}, modExtra: "\nreplace dep.example/q => dep.example/q2 v1.0.0\n"})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", q, dep)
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
		drFrom(t, filepath.Join(dir, "o"))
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
			drFrom(t, filepath.Join(dir, "o"))
			drLabel(t, "./...", "./...")
			drLabel(t, "./.../sub", "./.../sub")
		})
	}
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

// TestTheCacheStopsPlaceAmongTheErrors: one case for each pair the proposed
// order ranks, each beside the run that shows the other error alone.
func TestTheCacheStopsPlaceAmongTheErrors(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	const r, rDep = "dep.example/r", "dep.example/r v1.0.0"
	// The pattern matched dep.example/r in the cache and nothing else.
	const above = "../o/.../r@v1.0.0"
	clean := drVendored(t, "a.example/o")
	edit := drVendored(t, "a.example/o")
	moveToModule(t, filepath.Join(edit, "vendor"), "dep.example/q/sub", "dep.example/r", "sub")
	cacheOf := func(root string) string { return filepath.Join(filepath.Dir(root), "o", "modcache") }
	t.Run("an-early-error-comes-first", func(t *testing.T) {
		drFrom(t, clean)
		t.Setenv("GOMODCACHE", cacheOf(clean))
		drCacheStop(t, []string{"surface", above}, "1", above, r, rDep)
		// A configuration that cannot be read.
		got, out, stderr := drRuns([]string{"surface", "--config", "./nope.json", above})
		if got != exitError || out != "" || stderr != "depmag: --config nope.json: no such file\n" {
			t.Errorf("exit %d, stderr\n%q\nwant the configuration's error and not the cache stop", got, stderr)
		}
		// A pattern that matches no package, typed after the stopping one.
		if got := drFail(t, []string{above, "../o/modcache/cache/..."}); !strings.Contains(got, "matches no package") {
			t.Errorf("stderr\n%s\nwant the zero-match diagnostic and not the cache stop", got)
		}
	})
	t.Run("B-comes-first", func(t *testing.T) {
		drFrom(t, edit)
		t.Setenv("GOMODCACHE", cacheOf(edit))
		// On one pattern: ../o/... matched q/sub, which the Go command
		// places in dep.example/r, and starts above the cache.
		drOutside(t, []string{"surface", "../o/..."}, "1", "dep.example/q/sub", "dep.example/r")
		// B on a later-typed pattern, the cache stop on an earlier one: B
		// and naming take every pattern before the cache stop takes any.
		drCacheStop(t, []string{"surface", above}, "1", above, r, rDep)
		drOutside(t, []string{"surface", above, q + "/sub"}, "2", "dep.example/q/sub", "dep.example/r")
		drOutside(t, []string{"surface", above, q + "/..."}, "2", "dep.example/q/sub", "dep.example/r")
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
		drListed(t, []string{"surface", "./m"}, "dep.example/q/sub", "dep.example/r")
		drCacheStop(t, []string{"surface", "./m", above}, "2", above, r, rDep)
	})
}
