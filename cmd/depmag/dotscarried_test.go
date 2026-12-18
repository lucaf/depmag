package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ADR-0013: the tests its record carried forward to the code round, each of
// a case S9 of the proposed text (§9.4) already answers, and the tests of the
// owner's decisions 22 and 23 of 2026-12-17. A comment here says what a
// layout holds and what S9, with the record's order of the checks, gives for
// it; it states no condition of its own.

// drLinkedWorkingDirectory makes a link far/olink to o beside the layout dir
// and makes o, spelled through that link, the working directory. It returns
// the spelling.
func drLinkedWorkingDirectory(t *testing.T, dir string) string {
	t.Helper()
	far := filepath.Join(dir, "far")
	if err := os.MkdirAll(far, 0o755); err != nil {
		t.Fatal(err)
	}
	olink := filepath.Join(far, "olink")
	if err := os.Symlink(filepath.Join(dir, "o"), olink); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
	drFrom(t, olink)
	return olink
}

// drChain makes n links below vendor, each leading to the next and the last
// to end, and returns the first.
func drChain(t *testing.T, vendor, end string, n int) string {
	t.Helper()
	previous := end
	for i := n - 1; i >= 0; i-- {
		link := filepath.Join(vendor, fmt.Sprintf("_c%03d", i))
		if err := os.Symlink(previous, link); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		previous = link
	}
	return previous
}

// TestTheCacheStopOnTheCasesCarriedToTheCodeRound: the cache stop, and its
// absence, on the layouts the record listed as owed.
func TestTheCacheStopOnTheCasesCarriedToTheCodeRound(t *testing.T) {
	const dep = "dep.example/q v1.0.0"
	const q, sub = "dep.example/q", "dep.example/q/sub"
	both, first := []string{q, sub}, []string{q}

	t.Run("the-selected-version-and-not-the-one-a-go-mod-requires", func(t *testing.T) {
		// dep.example/q is replaced by dep.example/q2 v1.3.0, a version.
		// Member m requires q v1.0.0 and member o requires q v1.1.0, so
		// the workspace selects v1.1.0, which m's go.mod does not name.
		// The message names the module required at its selected version
		// (the owner's decisions 10 and 13 of 2026-12-16): reading the
		// version from m's require line would say v1.0.0.
		q2 := drMod{"dep.example/q2", "v1.3.0", "", drQ.files}
		const replace = "\nreplace dep.example/q => dep.example/q2 v1.3.0\n"
		dir := drBuild(t, drLayout{mods: []drMod{q2}, modExtra: replace})
		writeFiles(t, dir, map[string]string{
			"o/go.mod": "module example.com/o\n\ngo 1.25\n\nrequire dep.example/q v1.1.0\n" + replace,
			"o/go.sum": readFile(t, filepath.Join(dir, "w", "m", "go.sum")),
		})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", q, "dep.example/q v1.1.0")
	})
	t.Run("the-check-follows-the-listing-and-does-not-precede-it", func(t *testing.T) {
		// GOMODCACHE names o/newcache, which does not exist, and the run
		// may download from the fixture's own proxy. dep.example/q/...,
		// typed first, has the Go command download q before it lists, so
		// that in the run's one listing ./... matched q in the new cache.
		// The check is made after the listing, on what it reported (the
		// owner's decision 20 of 2026-12-16), and stops the run for the
		// second pattern. A check made before the listing would find the
		// cache absent and let the run through.
		dir := drOwnModule(t, drLayout{cache: "gmc"})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		cache := filepath.Join(o, "newcache")
		if _, err := os.Lstat(cache); !os.IsNotExist(err) {
			t.Fatalf("the cache %s is to be absent before the run: %v", cache, err)
		}
		t.Setenv("GOMODCACHE", cache)
		t.Setenv("GOPROXY", "file://"+filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")))
		drCacheStop(t, []string{"surface", "--allow-download", "dep.example/q/...", "./..."}, "2", "./...", q, dep)
	})
	t.Run("vendor-mode-a-relative-cache-path-counts-from-the-working-directory", func(t *testing.T) {
		// The module cache is physically o/vendor/mc and DepMag runs in
		// o/app, below the module's root. A relative GOMODCACHE counts
		// from the folder the Go command ran in (the owner's decision 18
		// of 2026-12-16), not from the module's root: vendor/mc is then
		// o/app/vendor/mc, which does not exist, the cache is confirmed
		// absent and the run is not stopped; ../vendor/mc is o/vendor/mc,
		// and ../vendor/dep..., which starts above it, stops.
		dir := drVendoredCacheAt(t, drLayout{}, "vendor/mc")
		drFrom(t, filepath.Join(dir, "o", "app"))
		t.Setenv("GOMODCACHE", "vendor/mc")
		drFirstParty(t, []string{"../vendor/dep..."}, both, first)
		t.Setenv("GOMODCACHE", "../vendor/mc")
		drCacheStopNaming(t, []string{"surface", "../vendor/dep..."}, "1", "../vendor/dep...",
			filepath.Join(dir, "o", "vendor", "mc"), q, dep)
	})
	t.Run("vendor-mode-a-cache-folder-whose-name-begins-with-the-start-folders", func(t *testing.T) {
		// The module cache is o/vendor/dep.example/q-cache. The start
		// folder of ./vendor/dep.example/q/s... is o/vendor/dep.example/q,
		// whose path begins the cache's path as text and which does not
		// hold it: S9 compares by whole path elements, and the run is not
		// stopped. Beside it ./vendor/dep.example/q..., whose start folder
		// o/vendor/dep.example holds the cache one element below it,
		// stops.
		dir := drVendoredCacheAt(t, drLayout{}, "vendor/dep.example/q-cache")
		drFirstParty(t, []string{"./vendor/dep.example/q/s..."}, []string{sub}, first)
		drCacheStopNaming(t, []string{"surface", "./vendor/dep.example/q..."}, "1", "./vendor/dep.example/q...",
			filepath.Join(dir, "o", "vendor", "dep.example", "q-cache"), q, dep)
	})
	t.Run("vendor-mode-a-relative-cache-path-is-joined-to-the-working-directory-as-spelled", func(t *testing.T) {
		// The module cache is physically o/vendor/mc, and GOMODCACHE is
		// ../o/vendor/mc. A relative value is joined to the working
		// directory as the Go command spells it and then cleaned (the
		// owner's decision 22 of 2026-12-17). Typed in o the path is
		// o/vendor/mc and ./vendor/dep... stops. Typed in far/olink, a
		// link to o, it is far/o/vendor/mc, which does not exist: the
		// cache is confirmed absent and the run is not stopped. Counted
		// from the folder the link leads to, the second run would stop.
		dir := drVendoredCacheAt(t, drLayout{}, "vendor/mc")
		t.Setenv("GOMODCACHE", "../o/vendor/mc")
		drCacheStopNaming(t, []string{"surface", "./vendor/dep..."}, "1", "./vendor/dep...",
			filepath.Join(dir, "o", "vendor", "mc"), q, dep)
		drLinkedWorkingDirectory(t, dir)
		drFirstParty(t, []string{"./vendor/dep..."}, both, first)
	})
	t.Run("vendor-mode-a-cache-path-that-does-not-resolve-with-a-linked-working-directory", func(t *testing.T) {
		// The cache's path lies below o/vendor through a loop of links,
		// so it cannot be resolved, and the working directory is o
		// spelled through the link far/olink. Where either path could
		// not be resolved the cleaned paths are compared as written (S9,
		// step c): far/olink/vendor does not hold o/vendor/_a/cache, and
		// the run is not stopped. Resolving the start folder alone would
		// give o/vendor, which holds the cache's path as written, and
		// stop. Typed in o itself the run stops: a-loop-of-links, in
		// TestAPatternAboveTheModuleCacheThatMatchedADependencyStops.
		dir := drVendoredCacheAt(t, drLayout{}, "")
		vendor := filepath.Join(dir, "o", "vendor")
		if err := os.Symlink(filepath.Join(vendor, "_b"), filepath.Join(vendor, "_a")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		if err := os.Symlink(filepath.Join(vendor, "_a"), filepath.Join(vendor, "_b")); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOMODCACHE", filepath.Join(vendor, "_a", "cache"))
		drLinkedWorkingDirectory(t, dir)
		drFirstParty(t, []string{"./vendor/dep..."}, both, first)
	})
	t.Run("vendor-mode-a-cache-path-that-is-a-link-to-a-file", func(t *testing.T) {
		// GOMODCACHE names a link below vendor/ to a regular file below
		// vendor/. What the path resolves to is not a directory, so the
		// cache is confirmed absent and the run is not stopped (the
		// owner's decision 19 of 2026-12-16).
		dir := drVendoredCacheAt(t, drLayout{}, "")
		vendor := filepath.Join(dir, "o", "vendor")
		if err := os.WriteFile(filepath.Join(vendor, "afile"), []byte("not a folder\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(vendor, "file-link")
		if err := os.Symlink(filepath.Join(vendor, "afile"), link); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		t.Setenv("GOMODCACHE", link)
		drFirstParty(t, []string{"./vendor/dep..."}, both, first)
	})
	t.Run("vendor-mode-a-chain-of-links-at-the-resolvers-limit", func(t *testing.T) {
		// GOMODCACHE lies below vendor/ as written, through a chain of
		// links that ends in a folder outside o. Links are resolved by
		// Go's standard resolver (the owner's decision 22 of
		// 2026-12-17), which follows 255 links in one path and gives up
		// at the next. With 255 the path resolves outside o and the run
		// is not stopped; with 256 the resolution has not resolved the
		// path, the cleaned paths are compared as written, o/vendor
		// holds the cache's path and ./vendor/dep... stops. The layout's
		// own path holds no link, so the chain's links are all that the
		// resolver counts.
		for _, c := range []struct {
			links int
			stops bool
		}{{255, false}, {256, true}} {
			t.Run(fmt.Sprint(c.links), func(t *testing.T) {
				dir := drVendoredCacheAt(t, drLayout{}, "")
				vendor := filepath.Join(dir, "o", "vendor")
				outside := filepath.Join(dir, "outside")
				if err := os.MkdirAll(filepath.Join(outside, "cache"), 0o755); err != nil {
					t.Fatal(err)
				}
				cache := filepath.Join(drChain(t, vendor, outside, c.links), "cache")
				_, err := filepath.EvalSymlinks(cache)
				if (err != nil) != c.stops {
					t.Skipf("Go's resolver does not have its limit between 255 and 256 links here: %d links, %v", c.links, err)
				}
				t.Setenv("GOMODCACHE", cache)
				if c.stops {
					drCacheStop(t, []string{"surface", "./vendor/dep..."}, "1", "./vendor/dep...", q, dep)
					return
				}
				drFirstParty(t, []string{"./vendor/dep..."}, both, first)
			})
		}
	})
	t.Run("vendor-mode-no-value-for-the-module-cache", func(t *testing.T) {
		// With HOME, GOPATH and GOMODCACHE unset the Go command reports
		// an empty GOMODCACHE, and in vendor mode it still lists the
		// vendored packages. An empty value means there is no module
		// cache to check (the owner's decision 23 of 2026-12-17), so no
		// run stops. Joined to the working directory as a relative value
		// is, the empty value would be the working directory, and
		// ../dep..., typed in o/vendor/x, would start above it and stop.
		// Beside it, a relative value that names a folder that exists
		// still stops: vendor-mode-a-relative-cache-path, in
		// TestAPatternAboveTheModuleCacheThatMatchedADependencyStops.
		dir := drVendoredCacheAt(t, drLayout{}, "")
		o := filepath.Join(dir, "o")
		if err := os.MkdirAll(filepath.Join(o, "vendor", "x"), 0o755); err != nil {
			t.Fatal(err)
		}
		// The build cache keeps its place: without HOME the Go command
		// has no default for it.
		gocache, err := exec.Command("go", "env", "GOCACHE").Output()
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOCACHE", strings.TrimSpace(string(gocache)))
		for _, k := range []string{"HOME", "GOPATH", "GOMODCACHE"} {
			t.Setenv(k, "")
			if err := os.Unsetenv(k); err != nil {
				t.Fatal(err)
			}
		}
		// The fixture's own check, not a command of DepMag's: without it
		// the runs below could pass on a default cache outside o.
		cmd := exec.Command("go", "env", "GOMODCACHE")
		cmd.Dir = o
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go env GOMODCACHE: %v", err)
		}
		if got := strings.TrimSpace(string(out)); got != "" {
			t.Fatalf("go env GOMODCACHE prints %q with HOME, GOPATH and GOMODCACHE unset, want an empty value", got)
		}
		drFirstParty(t, []string{"./vendor/dep..."}, both, first)
		drFrom(t, filepath.Join(o, "vendor", "x"))
		drFirstParty(t, []string{"../dep..."}, both, first)
	})
	t.Run("a-cache-folder-below-a-parent-in-another-letter-case", func(t *testing.T) {
		// GOMODCACHE spells the cache's parent, o, in another letter
		// case. Where the file system folds case the two spellings are
		// one folder, the Go command refuses the run, and the refusal is
		// passed on (the owner's decision 18 of 2026-12-16). On a file
		// system that keeps case apart the spelling names another path;
		// that side is not run here.
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		upper := filepath.Join(dir, "O")
		a, err := os.Stat(o)
		if err != nil {
			t.Fatal(err)
		}
		if b, err := os.Stat(upper); err != nil || !os.SameFile(a, b) {
			t.Skipf("O and o are not one folder here (%v): the file system keeps letter case apart", err)
		}
		t.Setenv("GOMODCACHE", filepath.Join(upper, "modcache"))
		drRefused(t, []string{"./..."}, "outside main module or its selected dependencies")
	})
	t.Run("a-start-folder-inside-the-cache-as-written-that-is-the-cache-once-resolved", func(t *testing.T) {
		// o/modcache/self links to o/modcache. ./modcache/self/... starts,
		// as written, inside the cache, and with links resolved its start
		// folder is the cache: it does not start above the cache and is
		// not stopped, as ./modcache/... is not.
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		if err := os.Symlink(".", filepath.Join(o, "modcache", "self")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		drFirstParty(t, []string{"./modcache/self/..."}, both, first)
	})
	t.Run("a-start-folder-inside-the-cache-as-written-that-is-apart-from-it-once-resolved", func(t *testing.T) {
		// o/modcache/out links to o/app, a folder of o beside the cache.
		// ./modcache/out/... starts, as written, inside the cache, and
		// with links resolved in o/app, apart from it: it does not start
		// above the cache and is not stopped.
		dir := drOwnModule(t, drLayout{})
		o := filepath.Join(dir, "o")
		drFromAlone(t, o)
		if err := os.Symlink(filepath.Join("..", "app"), filepath.Join(o, "modcache", "out")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		got, out, stderr := drRuns([]string{"surface", "--json", "./modcache/out/..."})
		if got != exitOK || stderr != "" || out == "" {
			t.Errorf("depmag surface ./modcache/out/...: exit %d, want %d and nothing on stderr\nstderr: %s", got, exitOK, stderr)
		}
	})
	t.Run("a-link-inside-the-cache-to-the-root-of-a-directory-replacement", func(t *testing.T) {
		// o/x is the root of r.example/x, which o replaces by that
		// directory, and holds no package of its own; the module cache is
		// o/x/modcache, and o/x/modcache/up links to o/x. The Go command
		// accepts ./x/modcache/up/..., whose start folder, with links
		// resolved, is o/x, which holds the cache: the resolved paths
		// decide and the run stops.
		dir := drOwnModule(t, drLayout{cache: "o/x/modcache"})
		o := filepath.Join(dir, "o")
		writeFiles(t, dir, map[string]string{
			"o/x/go.mod": "module r.example/x\n\ngo 1.25\n",
			"o/go.mod": "module example.com/o\n\ngo 1.25\n\nrequire (\n\tdep.example/q v1.0.0\n\tr.example/x v0.0.0\n)\n\n" +
				"replace r.example/x => ./x\n",
		})
		drFromAlone(t, o)
		if err := os.Symlink("..", filepath.Join(o, "x", "modcache", "up")); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
		drCacheStop(t, []string{"surface", "./x/modcache/up/..."}, "1", "./x/modcache/up/...", q, dep)
	})
}

// TestTheStandardLibrarysSourceFolderThroughALinkNamesAPattern: S10's
// comparison through symbolic links of a start folder with the standard
// library's source folder decides a label. o/tool@1/goroot links to GOROOT,
// which the Go command reports by its own spelling. e... is not exactly
// `...`, so no package names the pattern; as written the start folder is not
// below GOROOT's src, and with the start folder resolved it is that folder.
func TestTheStandardLibrarysSourceFolderThroughALinkNamesAPattern(t *testing.T) {
	goroot := drGoroot(t)
	drBuild(t, drLayout{links: [][2]string{{"o/tool@1/goroot", goroot}}})
	t.Setenv("GOROOT", "")
	const g = "../o/tool@1/goroot/src"
	drLabels(t, []string{"./m", g + "/e..."}, "./m", "std:e...")
	drLabels(t, []string{"./m", g + "/cmd/go/internal/str..."}, "./m", "std:cmd/go/internal/str...")
}
