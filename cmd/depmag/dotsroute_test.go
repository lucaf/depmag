package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0013 (Accepted) and its rule for a `...` pattern outside the analysis
// root that the vendor rule does not label. The folder where the pattern
// starts is the directory before its first element containing `...`.
//
//  1. Only where the pattern's text after that folder is exactly `...`
//     (the owner's answer Q4 of 2026-12-15: "Use the starting-package step
//     only for exact folder/..."): where exactly one package the pattern
//     matched itself has that folder as its directory, that package names
//     the pattern, by its import path as the Go command reports it (the
//     owner's decisions of 2026-12-12). It does so only where every other
//     package the pattern matched itself, copies built for a test apart,
//     that the Go command places in that package's module has that import
//     path or one below it, the standard library's packages counting as
//     one group; otherwise there is no reliable starting package. Every
//     other `...` pattern goes to step 2.
//  2. Otherwise, among the reported module folders of the matched packages'
//     modules, and the standard library's source folder, that hold the
//     start folder under the Go command's four comparisons in the Go
//     command's order (a main module's folder as written only), the one
//     with the fewest path elements below it names the pattern, then the
//     module path first in byte order, by that module and the path below
//     its folder.
//  3. Otherwise the workspace member whose folder holds it as written, the
//     innermost where members nest.
//
// A `...` pattern that meets the cache stop is not named: the run stops.
// The stop's rule is S9 of ADR-0013's proposed text (§9.4), stated there
// once. dotscache_test.go pins it; the layouts here whose pattern meets it
// assert it with drCacheStop.
//
// This file pins the labels on stable projects and the Go command's own
// refusals; dotsstops_test.go pins the stops about a package's module. Every layout is built here,
// offline, from a file-system proxy under the test's own directory, and no
// test changes a layout while DepMag runs (the owner's ruling of
// 2026-12-11: "Assume the project and its paths stay stable during a DepMag
// run"). The layouts and their names are those of the two earlier
// candidates for DEFECTS.md D69, whose records ADR-0013 cites.
//
// The code round's base, b533899, had none of the rule: there each
// assertion of a label that it did not give failed, and the code round's
// implementation, on main since 717dcff, makes each pass. ADR-0013 lists
// the failures measured.

// drMod is a module the test's file-system proxy serves: its path, version,
// go.mod (none in the zip when empty), and files.
type drMod struct {
	path, version, gomod string
	files                map[string]string
}

var (
	drTestFile = "package q\n\nimport \"testing\"\n\nfunc TestQ(t *testing.T) {}\n"
	drQ        = drMod{"dep.example/q", "v1.0.0", "", map[string]string{"q.go": "package q\n",
		"q_test.go": drTestFile, "sub/sub.go": "package sub\n"}}
	drCapsQ = drMod{"dep.example/Q", "v1.0.0", "", map[string]string{"q.go": "package q\n",
		"sub/sub.go": "package sub\n"}}
)

// drLayout is one layout. By default it is the layout called MC: a workspace w using
// ./m and ../o, m (example.com/m) requiring dep.example/q v1.0.0, a module zip
// without go.mod holding q.go, q_test.go and sub/sub.go, and importing q and
// q/sub, o (example.com/o) holding o.go and o_test.go, and the module cache at
// o/modcache.
type drLayout struct {
	under    string            // the folder holding the layout, below the test's directory
	mods     []drMod           // the proxy's modules
	require  []string          // m's requirements, "path version"
	imports  []string          // the packages m imports
	modExtra string            // more lines for m's go.mod
	work     string            // go.work's lines after its go line
	oMod     string            // o's module path
	files    map[string]string // more files, relative to the layout
	cache    string            // the module cache, relative to the layout
	vendor   bool              // go work vendor in w, from a cache outside the layout
	links    [][2]string       // links to make before go mod tidy: name, target
	noTidy   bool              // write go.mod as given, without go mod tidy
}

// drEscape is the Go command's case encoding of a module path or version.
func drEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if 'A' <= r && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + 'a' - 'A')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// drProxy writes mods into a file-system proxy at dir.
func drProxy(t *testing.T, dir string, mods []drMod) {
	t.Helper()
	lists := map[string]string{}
	for _, m := range mods {
		var zb bytes.Buffer
		z := zip.NewWriter(&zb)
		files := map[string]string{}
		for name, body := range m.files {
			files[name] = body
		}
		gomod := m.gomod
		if gomod != "" {
			files["go.mod"] = gomod
		} else {
			gomod = "module " + m.path + "\n"
		}
		for name, body := range files {
			w, err := z.Create(m.path + "@" + m.version + "/" + name)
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
		at := filepath.Join(filepath.FromSlash(drEscape(m.path)), "@v")
		v := drEscape(m.version)
		lists[at] += m.version + "\n"
		writeFiles(t, dir, map[string]string{
			filepath.ToSlash(filepath.Join(at, "list")):    lists[at],
			filepath.ToSlash(filepath.Join(at, v+".mod")):  gomod,
			filepath.ToSlash(filepath.Join(at, v+".info")): `{"Version":"` + m.version + `","Time":"2026-01-01T00:00:00Z"}`,
			filepath.ToSlash(filepath.Join(at, v+".zip")):  zb.String(),
		})
	}
}

// drBuild builds l under the test's directory, sets GOMODCACHE to its cache
// and makes w the working directory, and returns the layout's directory.
func drBuild(t *testing.T, l drLayout) string {
	t.Helper()
	routeEnv(t, true)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				os.Chmod(p, 0o755)
			}
			return nil
		})
	})
	if l.under == "" {
		l.under = "lay"
	}
	dir := filepath.Join(base, l.under)
	if l.mods == nil {
		l.mods = []drMod{drQ}
	}
	if l.require == nil {
		l.require = []string{"dep.example/q v1.0.0"}
	}
	if l.imports == nil {
		l.imports = []string{"dep.example/q", "dep.example/q/sub"}
	}
	if l.work == "" {
		l.work = "use ./m\nuse ../o\n"
	}
	if l.oMod == "" {
		l.oMod = "example.com/o"
	}
	if l.cache == "" {
		l.cache = "o/modcache"
	}
	drProxy(t, filepath.Join(base, "proxy"), l.mods)
	gomod := "module example.com/m\n\ngo 1.25\n\nrequire (\n"
	for _, r := range l.require {
		gomod += "\t" + r + "\n"
	}
	gomod += ")\n" + l.modExtra
	main := "package main\n\nimport (\n"
	for _, p := range l.imports {
		main += "\t_ \"" + p + "\"\n"
	}
	main += ")\n\nfunc main() {}\n"
	files := map[string]string{
		"w/go.work":   "go 1.25\n\n" + l.work,
		"w/m/go.mod":  gomod,
		"w/m/main.go": main,
		"o/go.mod":    "module " + l.oMod + "\n\ngo 1.25\n",
		"o/o.go":      "package o\n",
		"o/o_test.go": "package o\n\nimport \"testing\"\n\nfunc TestO(t *testing.T) {}\n",
	}
	for p, body := range l.files {
		files[p] = body
	}
	writeFiles(t, dir, files)
	for _, ln := range l.links {
		name := filepath.Join(dir, filepath.FromSlash(ln[0]))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.FromSlash(ln[1]), name); err != nil {
			t.Skip("cannot create a symlink here:", err)
		}
	}
	cache := filepath.Join(dir, filepath.FromSlash(l.cache))
	fill := cache
	if l.vendor {
		fill = filepath.Join(base, "fill")
	}
	proxyEnv := []string{"GOPROXY=file://" + filepath.ToSlash(filepath.Join(base, "proxy")),
		"GOFLAGS=-modcacherw", "GOSUMDB=off", "GONOPROXY=none", "GOPRIVATE=", "GOWORK=off"}
	if !l.noTidy {
		goIn(t, filepath.Join(dir, "w", "m"), append(proxyEnv, "GOMODCACHE="+fill), "mod", "tidy")
	}
	if l.vendor {
		goIn(t, filepath.Join(dir, "w"), []string{"GOMODCACHE=" + fill}, "work", "vendor")
		goIn(t, filepath.Join(dir, "w", "m"), append(proxyEnv, "GOMODCACHE="+cache), "mod", "download")
	}
	t.Setenv("GOMODCACHE", cache)
	drFrom(t, filepath.Join(dir, "w"))
	return dir
}

// drFrom makes dir, as spelled, the working directory.
func drFrom(t *testing.T, dir string) {
	t.Helper()
	t.Chdir(dir)
	t.Setenv("PWD", dir)
}

// drLabels asserts that surface --json with args exits 0, with nothing on
// standard error and target exactly want. A failure does not end the test, so
// that every case of a layout is reported.
func drLabels(t *testing.T, args []string, want ...string) {
	t.Helper()
	args = append([]string{"surface", "--json"}, args...)
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitOK || errb.Len() != 0 {
		t.Errorf("depmag %q: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, errb.String())
		return
	}
	var doc struct {
		Target []string `json:"target"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(doc.Target, want) {
		t.Errorf("depmag %q: target %v, want %v", args, doc.Target, want)
	}
}

// drMatched asserts that surface with args exits 0 and that
// matched_packages is exactly want.
func drMatched(t *testing.T, args []string, want ...string) {
	t.Helper()
	args = append([]string{"surface", "--json"}, args...)
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitOK || errb.Len() != 0 {
		t.Errorf("depmag %q: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, errb.String())
		return
	}
	var doc struct {
		Matched []string `json:"matched_packages"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(doc.Matched, want) {
		t.Errorf("depmag %q: matched_packages %v, want %v", args, doc.Matched, want)
	}
}

// drLabel is drLabels for one pattern typed alone.
func drLabel(t *testing.T, pattern, want string) {
	t.Helper()
	drLabels(t, []string{pattern}, want)
}

// drFail runs surface with args and asserts exit 2 with nothing on standard
// output, returning standard error.
func drFail(t *testing.T, args []string) string {
	t.Helper()
	args = append([]string{"surface"}, args...)
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitError || out.Len() != 0 {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none\nstderr: %s",
			args, got, out.Len(), exitError, errb.String())
	}
	return errb.String()
}

// drRefused asserts that surface with args stops before naming the target,
// with a failure containing fragment: the Go command's refusal, or, for
// -mod=mod in a workspace, DepMag's own "conflicting module mode" stop, which
// comes before the Go command lists packages. Each fragment is text only
// that failure carries, and the failure is none of B, B' and the cache
// stop, each of which says "DepMag stops", nor an internal invariant.
func drRefused(t *testing.T, args []string, fragment string) {
	t.Helper()
	got := drFail(t, args)
	if !strings.Contains(got, fragment) {
		t.Errorf("depmag surface %q: stderr\n%s\nwant a stop before naming, containing %q", args, got, fragment)
	}
	for _, n := range []string{"internal invariant", "DepMag stops", "lies outside the analysis root", "DepMag cannot"} {
		if strings.Contains(got, n) {
			t.Errorf("depmag surface %q: stderr\n%s\nwant the Go command's refusal, not %q", args, got, n)
		}
	}
}

// drNoMatch asserts DepMag's zero-match diagnostic for pattern.
func drNoMatch(t *testing.T, pattern string) {
	t.Helper()
	if got := drFail(t, []string{pattern}); !strings.Contains(got, "matches no package") {
		t.Errorf("depmag surface %q: stderr\n%s\nwant the zero-match diagnostic", pattern, got)
	}
}

// drOutsideSaid is stop B's message for typed pattern n: one message for a
// pattern naming one directory and for a `...` pattern (the owner's decision
// of 2026-12-06, D9.3). Its wording is approved (D17, confirmed by the
// owner's answer of 2026-12-11: "Keep B's previously approved wording"), so
// the tests pin it whole.
func drOutsideSaid(n, pkg, module string) string {
	return "depmag: target pattern " + n + " lies outside the analysis root, and DepMag stops: " +
		"it matched package " + pkg + ", which the Go command places in module " + module +
		", and the package's import path is not within that module's path: it neither " +
		"equals it nor begins with it followed by a slash\n"
}

// drOutside asserts that depmag with args stops with exactly stop B's
// message for typed pattern n, exit 2 with nothing on standard output.
func drOutside(t *testing.T, args []string, n, pkg, module string) {
	t.Helper()
	got, out, stderr := drRuns(args)
	if got != exitError || out != "" {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, len(out), exitError)
	}
	if want := drOutsideSaid(n, pkg, module); stderr != want {
		t.Errorf("depmag %q: stderr\n%q\nwant\n%q", args, stderr, want)
	}
}

// drGoroot is the Go command's GOROOT.
func drGoroot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// TestTheDotsRouteOnAModuleCacheInsideAMember: layout MC and the layouts that
// change only its module paths, versions or folder names. A start folder
// that is a package the pattern matched is named by that package (step 1).
// Otherwise, inside a matched module's folder, that module names it (step 2,
// comparison a), and above every matched module's folder the member's form
// does (step 3).
func TestTheDotsRouteOnAModuleCacheInsideAMember(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	t.Run("MC", func(t *testing.T) {
		dir := drBuild(t, drLayout{files: map[string]string{"w/m/sub/s.go": "package sub\n"}})
		for _, c := range [][2]string{
			{"../o/modcache/...", "module:example.com/o:modcache/..."},
			{"../o/modcache/dep.example/...", "module:example.com/o:modcache/dep.example/..."},
			{"../o/modcache/.../sub", "module:example.com/o:modcache/.../sub"},
			{"../o/modcache/d.../...", "module:example.com/o:modcache/d.../..."},
			{"../o/modcache/dep.example/q...", "module:example.com/o:modcache/dep.example/q..."},
			{q + "/...", "module:dep.example/q:..."},
			{q + "/s...", "module:dep.example/q:s..."},
			{q + "/sub/...", "module:dep.example/q:sub/..."},
			{q + "/sub/../...", "module:dep.example/q:..."},
			{filepath.Join(dir, "o", "modcache") + "/...", "module:example.com/o:modcache/..."},
			{"../w/../o/modcache/...", "module:example.com/o:modcache/..."},
		} {
			drLabel(t, c[0], c[1])
		}
		// These start in o, above the module cache, and matched a package
		// of dep.example/q itself: the cache stop. MCG below names the
		// same patterns where the stop is not met.
		for _, c := range [][2]string{
			{"../o/...", "dep.example/q"},
			{"../o/.../sub", "dep.example/q/sub"},
			{"../o/m.../sub", "dep.example/q/sub"},
			{filepath.Join(dir, "o") + "/...", "dep.example/q"},
			{"./../o/./modcache/../...", "dep.example/q"},
		} {
			drCacheStop(t, []string{"surface", c[0]}, "1", c[0], c[1], "dep.example/q v1.0.0")
		}
		drNoMatch(t, "../o/modcache/cache/...")
		drLabels(t, []string{"../o/modcache/...", filepath.Join(dir, "o", "modcache") + "/...", "../w/../o/modcache/..."},
			"module:example.com/o:modcache/...")
		drLabels(t, []string{"../o/modcache/...", q + "/...", "./m"},
			"./m", "module:dep.example/q:...", "module:example.com/o:modcache/...")
		for _, mode := range []string{"--tests=include", "--tests=only"} {
			drCacheStop(t, []string{"surface", mode, "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
			drLabels(t, []string{mode, "../o/modcache/..."}, "module:example.com/o:modcache/...")
			drLabels(t, []string{mode, q + "/..."}, "module:dep.example/q:...")
		}
		drFrom(t, filepath.Join(dir, "w", "m"))
		drCacheStop(t, []string{"surface", "../../o/..."}, "1", "../../o/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../../o/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, "../"+q+"/...", "module:dep.example/q:...")
		drFrom(t, filepath.Join(dir, "w", "m", "sub"))
		drLabel(t, "../../../o/modcache/...", "module:example.com/o:modcache/...")
		// IGN: o ignores its module cache, so ../o/... matches no package
		// of the cache and is named.
		drFrom(t, filepath.Join(dir, "w"))
		writeFiles(t, dir, map[string]string{"o/go.mod": "module example.com/o\n\ngo 1.25\n\nignore ./modcache\n"})
		drLabel(t, "../o/...", "module:example.com/o:...")
		drNoMatch(t, "../o/modcache/...")
	})
	// MCG: MC with a go.mod in q's cached copy, which the Go command's walk
	// from o does not enter (measured with go1.27.1), and packages o/sub and
	// o/mine/sub.
	// The patterns MC stops are named here: the start folder's own package,
	// or o's folder where the pattern leaves that package out.
	t.Run("MCG", func(t *testing.T) {
		dir := drBuild(t, drLayout{
			mods: []drMod{{"dep.example/q", "v1.0.0", "module dep.example/q\n", drQ.files}},
			files: map[string]string{"w/m/sub/s.go": "package sub\n", "o/sub/s.go": "package sub\n",
				"o/mine/sub/s.go": "package sub\n"}})
		for _, c := range [][2]string{
			{"../o/...", "module:example.com/o:..."},
			{"../o/.../sub", "module:example.com/o:.../sub"},
			{"../o/m.../sub", "module:example.com/o:m.../sub"},
			{filepath.Join(dir, "o") + "/...", "module:example.com/o:..."},
			{"./../o/./modcache/../...", "module:example.com/o:..."},
		} {
			drLabel(t, c[0], c[1])
		}
		drMatched(t, []string{"../o/..."}, "example.com/o", "example.com/o/mine/sub", "example.com/o/sub")
		drLabels(t, []string{"../o/...", filepath.Join(dir, "o") + "/...", "../o/.../sub"},
			"module:example.com/o:...", "module:example.com/o:.../sub")
		for _, mode := range []string{"--tests=include", "--tests=only"} {
			drLabels(t, []string{mode, "../o/..."}, "module:example.com/o:...")
		}
		drFrom(t, filepath.Join(dir, "w", "m"))
		drLabel(t, "../../o/...", "module:example.com/o:...")
	})
	t.Run("MCA", func(t *testing.T) {
		// The member's path sorts before m's, so pairing the members'
		// paths with their folders by sorting the paths alone names o's
		// folder by m's path.
		drBuild(t, drLayout{oMod: "a.example/o"})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../o/modcache/...", "module:a.example/o:modcache/...")
		drCacheStop(t, []string{"surface", "../o/.../sub"}, "1", "../o/.../sub", "dep.example/q/sub", "dep.example/q v1.0.0")
		drLabel(t, q+"/...", "module:dep.example/q:...")
	})
	t.Run("MC3-VERS", func(t *testing.T) {
		mods := []drMod{drQ,
			{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
			{"dep.example/g", "v1.0.0", "module dep.example/g\n", map[string]string{"g.go": "package g\n"}},
			{"dep.example/rc", "v1.0.0-RC1", "", map[string]string{"rc.go": "package rc\n"}},
			{"dep.example/inc", "v2.0.0+incompatible", "", map[string]string{"inc.go": "package inc\n"}},
			{"dep.example/ps", "v0.0.0-20260101000000-abcdefabcdef", "", map[string]string{"ps.go": "package ps\n"}},
			{"dep.example/vv/v2", "v2.0.0", "module dep.example/vv/v2\n", map[string]string{"vv.go": "package vv\n"}},
		}
		var req, imp []string
		for _, m := range mods {
			req = append(req, m.path+" "+m.version)
			imp = append(imp, m.path)
		}
		drBuild(t, drLayout{mods: mods, require: req, imports: imp})
		const c = "../o/modcache/dep.example/"
		drLabel(t, c+"...", "module:example.com/o:modcache/dep.example/...")
		drLabel(t, c+"r@v1.0.0/...", "module:dep.example/r:...")
		drLabel(t, c+"g@v1.0.0/...", "module:dep.example/g:...")
		drLabel(t, c+"rc@v1.0.0-!r!c1/...", "module:dep.example/rc:...")
		drLabel(t, c+"inc@v2.0.0+incompatible/...", "module:dep.example/inc:...")
		drLabel(t, c+"ps@v0.0.0-20260101000000-abcdefabcdef/...", "module:dep.example/ps:...")
		drLabel(t, c+"vv/v2@v2.0.0/...", "module:dep.example/vv/v2:...")
	})
	t.Run("CAPS", func(t *testing.T) {
		drBuild(t, drLayout{mods: []drMod{drCapsQ}, require: []string{"dep.example/Q v1.0.0"},
			imports: []string{"dep.example/Q", "dep.example/Q/sub"}})
		drLabel(t, "../o/modcache/dep.example/!q@v1.0.0/...", "module:dep.example/Q:...")
		drLabel(t, "../o/modcache/dep.example/!q@v1.0.0/sub/...", "module:dep.example/Q:sub/...")
		drLabel(t, "../o/modcache/dep.example/...", "module:example.com/o:modcache/dep.example/...")
	})
	t.Run("RMOD", func(t *testing.T) {
		q2 := drMod{"dep.example/q2", "v1.0.0", "module dep.example/q\n", drQ.files}
		drBuild(t, drLayout{mods: []drMod{q2}, modExtra: "\nreplace dep.example/q => dep.example/q2 v1.0.0\n"})
		drLabel(t, "../o/modcache/dep.example/q2@v1.0.0/...", "module:dep.example/q:...")
		drLabel(t, "../o/modcache/dep.example/q2@v1.0.0/sub/...", "module:dep.example/q:sub/...")
	})
	t.Run("RMOD-without-gomod", func(t *testing.T) {
		// q2's zip holds no go.mod, so the walk from the cache reaches it.
		q2 := drMod{"dep.example/q2", "v1.0.0", "", drQ.files}
		drBuild(t, drLayout{mods: []drMod{q2}, modExtra: "\nreplace dep.example/q => dep.example/q2 v1.0.0\n"})
		drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, "../o/modcache/dep.example/q2@v1.0.0/...", "module:dep.example/q:...")
	})
	t.Run("CHARS", func(t *testing.T) {
		dir := drBuild(t, drLayout{})
		from := filepath.Join(dir, "o", "modcache")
		for _, name := range []string{"mod:cache", "modé", "mod cache", "mod+x", "mod~x"} {
			to := filepath.Join(dir, "o", name)
			if err := os.Rename(from, to); err != nil {
				t.Fatal(err)
			}
			from = to
			t.Setenv("GOMODCACHE", to)
			drLabel(t, "../o/"+name+"/...", "module:example.com/o:"+name+"/...")
			drLabel(t, "../o/"+name+"/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		}
	})
	t.Run("ATMEM", func(t *testing.T) {
		drBuild(t, drLayout{under: "a@b"})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, q+"/...", "module:dep.example/q:...")
	})
	t.Run("ONEWSI", func(t *testing.T) {
		dir := drBuild(t, drLayout{work: "use ../om\n", cache: "om/modcache", noTidy: true, files: map[string]string{
			"om/go.mod":  "module example.com/om\n\ngo 1.25\n\nrequire dep.example/q v1.0.0\n",
			"om/main.go": "package main\n\nimport _ \"dep.example/q\"\n\nfunc main() {}\n",
		}})
		goIn(t, filepath.Join(dir, "om"), []string{"GOPROXY=file://" + filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")),
			"GOFLAGS=-modcacherw", "GOSUMDB=off", "GONOPROXY=none", "GOPRIVATE=", "GOWORK=off"}, "mod", "tidy")
		drCacheStop(t, []string{"surface", "../om/..."}, "1", "../om/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../om/modcache/...", "module:example.com/om:modcache/...")
		drLabel(t, "../om/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
	})
	t.Run("TDIR-VEND", func(t *testing.T) {
		drBuild(t, drLayout{files: map[string]string{
			"o/testdata/x/x.go": "package x\n", "o/_x/y/y.go": "package y\n", "o/.x/y/y.go": "package y\n",
			"o/vendor/v.go": "package vendor\n", "o/sub/vendor/v.go": "package vendor\n",
			"o/x/vendor/v.go": "package vendor\n",
		}})
		drLabel(t, "../o/testdata/x/...", "module:example.com/o:testdata/x/...")
		drLabel(t, "../o/_x/y/...", "module:example.com/o:_x/y/...")
		drLabel(t, "../o/.x/y/...", "module:example.com/o:.x/y/...")
		for _, p := range []string{"../o/testdata/...", "../o/_x/...", "../o/.x/..."} {
			drNoMatch(t, p)
		}
		drLabel(t, "../o/vendor/...", "module:example.com/o:vendor/...")
		drLabel(t, "../o/.../vendor/...", "module:example.com/o:.../vendor/...")
		drLabel(t, "../o/sub/vendor/...", "module:example.com/o:sub/vendor/...")
		drLabel(t, "../o/v.../...", "module:example.com/o:v.../...")
	})
}

// TestTheDotsRouteThroughLinks: links on the module cache, on a member, on
// the working directory, on go.work's path, inside members and inside
// replacements, and on GOROOT. A start folder that is a package the pattern
// matched is named by that package, whose directory the Go command may
// report through a link (step 1). The patterns ending in s... or x... match
// no package in their start folder, so the folder rule names them (step 2):
// a main module's folder is compared as written only; every other module's
// folder, and the standard library's, through the Go command's four
// comparisons, each of b, c and d reached here; a label carries the name
// reached through a link (D3).
func TestTheDotsRouteThroughLinks(t *testing.T) {
	t.Run("MCOL-MCOLD", func(t *testing.T) {
		dir := drBuild(t, drLayout{links: [][2]string{{"olink", "o"}, {"o/mcl", "modcache"}}})
		t.Setenv("GOMODCACHE", filepath.Join(dir, "olink", "modcache"))
		// The cache is spelled through olink, so o holds it only once
		// links are resolved: the cache stop.
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, "../o/modcache/dep.example/...", "module:example.com/o:modcache/dep.example/...")
		// The start folder is q's own package, or sub's (step 1).
		drLabel(t, "../o/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		drLabel(t, "../o/modcache/dep.example/q@v1.0.0/sub/...", "module:dep.example/q:sub/...")
		drLabel(t, "../o/mcl/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		// s... matches sub alone, so no package is the start folder's own
		// and the folder rule decides. Comparison c: the folder resolved,
		// the start folder as written.
		drLabel(t, "../o/modcache/dep.example/q@v1.0.0/s...", "module:dep.example/q:s...")
		// Comparison d: both resolved.
		drLabel(t, "../o/mcl/dep.example/q@v1.0.0/s...", "module:dep.example/q:s...")
		drLabel(t, "../o/mcl/...", "module:example.com/o:mcl/...")
	})
	t.Run("MCLK-ATLNK", func(t *testing.T) {
		dir := drBuild(t, drLayout{cache: "gmc", links: [][2]string{{"o/mc", "../gmc"}, {"o/mc2", "../gmc"}}})
		sub := filepath.Join(dir, "gmc", "dep.example", "q@v1.0.0", "sub")
		for _, n := range []string{"o/a@b", "o/zz/a@b", "o/plain"} {
			name := filepath.Join(dir, filepath.FromSlash(n))
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(sub, name); err != nil {
				t.Fatal(err)
			}
		}
		// The walk from o does not follow o/mc, and the cache lies outside
		// o: no cache stop.
		drLabel(t, "../o/...", "module:example.com/o:...")
		drLabel(t, "../o/mc/...", "module:example.com/o:mc/...")
		drLabel(t, "../o/mc/dep.example/...", "module:example.com/o:mc/dep.example/...")
		// The start folder is q's own package, or sub's (step 1).
		drLabel(t, "../o/mc/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		// s... matches sub alone: the folder rule, by comparison b, the
		// start folder resolved and the folder as written.
		drLabel(t, "../o/mc/dep.example/q@v1.0.0/s...", "module:dep.example/q:s...")
		drLabel(t, "../o/mc/dep.example/q@v1.0.0/sub/...", "module:dep.example/q:sub/...")
		drLabel(t, "../o/mc2/...", "module:example.com/o:mc2/...")
		drLabel(t, "../o/mc2/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		drLabels(t, []string{"../o/mc/...", "../o/mc2/..."}, "module:example.com/o:mc/...", "module:example.com/o:mc2/...")
		// ATLNK: "@" below the member keeps o from naming it; a link with
		// no "@" is o's.
		drLabel(t, "../o/a@b/...", "module:dep.example/q:sub/...")
		drLabel(t, "../o/zz/a@b/...", "module:dep.example/q:sub/...")
		drLabel(t, "../o/plain/...", "module:example.com/o:plain/...")
	})
	t.Run("MCWL", func(t *testing.T) {
		drBuild(t, drLayout{work: "use ./m\nuse ../olink\n", links: [][2]string{{"olink", "o"}}})
		// The member is typed through its link, which holds the cache only
		// once links are resolved: the cache stop.
		drCacheStop(t, []string{"surface", "../olink/..."}, "1", "../olink/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../olink/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, "../olink/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
	})
	t.Run("MCCW-GWL", func(t *testing.T) {
		dir := drBuild(t, drLayout{under: "cw"})
		base := filepath.Dir(dir)
		if err := os.Symlink("cw", filepath.Join(base, "cwlink")); err != nil {
			t.Fatal(err)
		}
		// MCCW: the working directory spelled through cwlink, the cache
		// spelled first as built, then through cwlink.
		drFrom(t, filepath.Join(base, "cwlink", "w"))
		for _, cache := range []string{filepath.Join(dir, "o", "modcache"), filepath.Join(base, "cwlink", "o", "modcache")} {
			t.Setenv("GOMODCACHE", cache)
			drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
			drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
			drLabel(t, "../o/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
			drLabel(t, "../o/modcache/dep.example/q@v1.0.0/sub/...", "module:dep.example/q:sub/...")
		}
		// GWL: the working directory real, GOWORK through cwlink.
		t.Setenv("GOMODCACHE", filepath.Join(dir, "o", "modcache"))
		drFrom(t, filepath.Join(dir, "w"))
		t.Setenv("GOWORK", filepath.Join(base, "cwlink", "w", "go.work"))
		o := filepath.Join(base, "cwlink", "o")
		drCacheStop(t, []string{"surface", o + "/..."}, "1", o+"/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, o+"/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, o+"/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
	})
	t.Run("LMEM-LDEEP-LMC", func(t *testing.T) {
		drBuild(t, drLayout{work: "use ./m\nuse ../o\nuse ../o2\n", cache: "o2/modcache",
			files: map[string]string{
				"o2/go.mod": "module a.example/o2\n\ngo 1.25\n", "o2/sub/sub.go": "package sub\n",
				"o2/sub/deeper/d.go": "package deeper\n",
			},
			links: [][2]string{{"o/x", "../o2/sub"}, {"o/deep/er/x", "../../../o2/sub"},
				{"o/deep/er/y", "../../../o2/sub/deeper"}, {"o/c", "../o2/modcache"}}})
		drLabel(t, "../o/x/...", "module:example.com/o:x/...")
		drLabel(t, "../o2/sub/...", "module:a.example/o2:sub/...")
		drLabel(t, "../o/deep/er/x/...", "module:example.com/o:deep/er/x/...")
		drLabel(t, "../o/deep/er/y/...", "module:example.com/o:deep/er/y/...")
		// LMC: a link in o to the cache inside member o2. No module folder
		// the Go command reports holds the start folder, so a member names
		// it, compared as written: o holds ../o/c. o2's module path sorts
		// first, so that comparing members' folders through links, which
		// finds o2 holding it too at the same depth, would name o2 (D39).
		drLabel(t, "../o/c/...", "module:example.com/o:c/...")
		drLabel(t, "../o2/modcache/...", "module:a.example/o2:modcache/...")
	})
	repFiles := func(at string) map[string]string {
		return map[string]string{
			at + "/go.mod": "module dep.example/q\n\ngo 1.25\n", at + "/q.go": "package q\n",
			at + "/sub/sub.go": "package sub\n", at + "/sub/x/x.go": "package x\n",
		}
	}
	t.Run("LREPR", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", files: repFiles("third/q@v1"),
			modExtra: "\nreplace dep.example/q => ../../third/q@v1\n",
			links:    [][2]string{{"o/r", "../third"}, {"third/q@v1/lnk", "sub"}}})
		drLabel(t, "../o/r/q@v1/lnk/x/...", "module:dep.example/q:sub/x/...")
		drLabel(t, "../o/r/q@v1/lnk/...", "module:dep.example/q:sub/...")
		drLabel(t, "../o/r/q@v1/...", "module:dep.example/q:...")
		// x... matches sub/x alone: the folder rule, by comparison b, which
		// supplies the path below the folder, sub, where the pattern
		// spells lnk.
		drLabel(t, "../o/r/q@v1/lnk/x...", "module:dep.example/q:sub/x...")
		drNoMatch(t, "../o/r/...")
	})
	t.Run("LREPX", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", files: repFiles("o/third/q@v1"),
			modExtra: "\nreplace dep.example/q => ../../olink/third/q@v1\n",
			links:    [][2]string{{"olink", "o"}, {"o/third/q@v1/lnk", "sub"}}})
		drLabel(t, "../o/third/q@v1/lnk/x/...", "module:dep.example/q:lnk/x/...")
		drLabel(t, "../o/third/q@v1/lnk/...", "module:dep.example/q:lnk/...")
		drLabel(t, "../o/third/q@v1/sub/x/...", "module:dep.example/q:sub/x/...")
		drLabel(t, "../o/third/q@v1/...", "module:dep.example/q:...")
		// x... matches lnk/x alone: the folder rule, by comparison c, which
		// comes before d; d first would give sub/x....
		drLabel(t, "../o/third/q@v1/lnk/x...", "module:dep.example/q:lnk/x...")
	})
	t.Run("REPLNK", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", files: repFiles("o/third/q@v1"),
			modExtra: "\nreplace dep.example/q => ../../o/third/q@v1\n",
			links:    [][2]string{{"o/third/q@v1/lnk", "sub"}}})
		drLabel(t, "../o/third/q@v1/lnk/x/...", "module:dep.example/q:lnk/x/...")
		drLabel(t, "../o/third/q@v1/lnk/...", "module:dep.example/q:lnk/...")
	})
	for _, s := range []struct{ name, mod, want string }{
		{"TWOPLZ", "z.example/s", "module:dep.example/q:"},
		{"TWOPLA", "a.example/s", "module:a.example/s:"},
	} {
		t.Run(s.name, func(t *testing.T) {
			dir := drBuild(t, drLayout{links: [][2]string{{"o/ql@1", "modcache/dep.example/q@v1.0.0"}}})
			writeFiles(t, dir, map[string]string{
				"o/modcache/dep.example/q@v1.0.0/go.mod": "module " + s.mod + "\n",
				"w/m/go.mod": "module example.com/m\n\ngo 1.25\n\nrequire (\n\tdep.example/q v1.0.0\n\t" + s.mod +
					" v0.0.0\n)\n\nreplace " + s.mod + " => ../../o/ql@1\n",
				"w/m/main.go": "package main\n\nimport (\n\t_ \"dep.example/q\"\n\t_ \"dep.example/q/sub\"\n\t_ \"" +
					s.mod + "\"\n)\n\nfunc main() {}\n",
			})
			goIn(t, filepath.Join(dir, "w", "m"), []string{"GOFLAGS=-modcacherw", "GOWORK=off"}, "mod", "tidy")
			drLabel(t, "../o/ql@1/...", s.want+"...")
			drLabel(t, "../o/ql@1/sub/...", s.want+"sub/...")
			drLabel(t, "../o/modcache/dep.example/q@v1.0.0/...", s.want+"...")
		})
	}
	t.Run("GRT", func(t *testing.T) {
		goroot := drGoroot(t)
		dir := drBuild(t, drLayout{links: [][2]string{{"o/tool@1/goroot", goroot}}})
		const g = "../o/tool@1/goroot/src"
		t.Setenv("GOROOT", filepath.Join(dir, "o", "tool@1", "goroot"))
		drLabels(t, []string{"./m", g + "/errors/..."}, "./m", "std:errors/...")
		drLabels(t, []string{"./m", g + "/e..."}, "./m", "std:e...")
		drLabels(t, []string{"./m", g + "/cmd/go/internal/str/..."}, "./m", "std:cmd/go/internal/str/...")
		drLabels(t, []string{"./m", g + "/..."}, "./m", "std:...")
		// Typed alone, §4.3.1's stop comes first.
		if got := drFail(t, []string{g + "/errors/..."}); !strings.Contains(got, "own no module") {
			t.Errorf("depmag surface %s: stderr\n%s\nwant §4.3.1's stop", g+"/errors/...", got)
		}
		// GRTR: GOROOT as the Go command sets it; errors is the start
		// folder's own package, whose directory the Go command reports
		// through the link.
		t.Setenv("GOROOT", "")
		drLabels(t, []string{"./m", g + "/errors/..."}, "./m", "std:errors/...")
	})
}

// TestTheDotsRouteInVendorMode: in vendor mode the Go command reports no
// folder for a downloaded module, so a pattern into the module cache gets the
// member's form, version included (D4, D7); a directory replacement keeps its
// module's form through Module.Replace.Dir.
func TestTheDotsRouteInVendorMode(t *testing.T) {
	const q = "../o/modcache/dep.example/q@v1.0.0"
	t.Run("MCV", func(t *testing.T) {
		drBuild(t, drLayout{vendor: true})
		// The Go command reports q's packages in w/vendor, and the pattern
		// starts above the module cache: the cache stop.
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../o/modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, q+"/...", "module:example.com/o:modcache/dep.example/q@v1.0.0/...")
		drLabel(t, q+"/s...", "module:example.com/o:modcache/dep.example/q@v1.0.0/s...")
		drLabel(t, q+"/sub/...", "module:example.com/o:modcache/dep.example/q@v1.0.0/sub/...")
		// A pattern naming one directory keeps the import path the Go
		// command gives its package (R0).
		drLabel(t, q+"/sub", "module:dep.example/q:sub")
	})
	// A vendor tree made by hand: w/vendor/dep.example/q/sub is replaced by
	// a link to q's folder in the module cache. The Go command accepts it
	// and reports sub in the vendor directory, with no folder for its
	// module (measured with go1.27.1, ADR-0013). Following that reported
	// directory through the link would make dep.example/q/sub look like the
	// start folder's own package and give module:dep.example/q:sub/.... A
	// vendored record is compared by its module's folder only, there is
	// none, and the pattern keeps the member's form, as in MCV.
	t.Run("MCV-a-vendor-copy-linked-by-hand", func(t *testing.T) {
		dir := drBuild(t, drLayout{vendor: true})
		v := filepath.Join(dir, "w", "vendor", "dep.example", "q", "sub")
		if err := os.RemoveAll(v); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(dir, "o", "modcache", "dep.example", "q@v1.0.0"), v); err != nil {
			t.Fatal(err)
		}
		drLabel(t, "./m", "./m")
		drLabel(t, q+"/...", "module:example.com/o:modcache/dep.example/q@v1.0.0/...")
	})
	t.Run("MCAV", func(t *testing.T) {
		drBuild(t, drLayout{vendor: true, oMod: "a.example/o"})
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../o/modcache/...", "module:a.example/o:modcache/...")
		drLabel(t, q+"/...", "module:a.example/o:modcache/dep.example/q@v1.0.0/...")
	})
	t.Run("MCLKV", func(t *testing.T) {
		drBuild(t, drLayout{vendor: true, cache: "gmc", links: [][2]string{{"o/mc", "../gmc"}, {"o/mc2", "../gmc"}}})
		drLabel(t, "../o/mc/...", "module:example.com/o:mc/...")
		drLabel(t, "../o/mc/dep.example/q@v1.0.0/...", "module:example.com/o:mc/dep.example/q@v1.0.0/...")
		drLabel(t, "../o/mc2/dep.example/q@v1.0.0/...", "module:example.com/o:mc2/dep.example/q@v1.0.0/...")
	})
	t.Run("CAPSV-VERSV", func(t *testing.T) {
		mods := []drMod{drCapsQ,
			{"dep.example/rc", "v1.0.0-RC1", "", map[string]string{"rc.go": "package rc\n"}},
		}
		drBuild(t, drLayout{vendor: true, mods: mods,
			require: []string{"dep.example/Q v1.0.0", "dep.example/rc v1.0.0-RC1"},
			imports: []string{"dep.example/Q", "dep.example/Q/sub", "dep.example/rc"}})
		const c = "../o/modcache/dep.example/"
		drLabel(t, c+"!q@v1.0.0/...", "module:example.com/o:modcache/dep.example/!q@v1.0.0/...")
		drLabel(t, c+"rc@v1.0.0-!r!c1/...", "module:example.com/o:modcache/dep.example/rc@v1.0.0-!r!c1/...")
		drLabel(t, c+"...", "module:example.com/o:modcache/dep.example/...")
	})
	t.Run("RMODV", func(t *testing.T) {
		q2 := drMod{"dep.example/q2", "v1.0.0", "module dep.example/q\n", drQ.files}
		drBuild(t, drLayout{vendor: true, mods: []drMod{q2},
			modExtra: "\nreplace dep.example/q => dep.example/q2 v1.0.0\n"})
		drLabel(t, "../o/modcache/dep.example/q2@v1.0.0/...",
			"module:example.com/o:modcache/dep.example/q2@v1.0.0/...")
	})
	rep := map[string]string{
		"o/third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n", "o/third/q@v1/q.go": "package q\n",
		"o/third/q@v1/sub/sub.go": "package sub\n",
	}
	t.Run("REPV", func(t *testing.T) {
		drBuild(t, drLayout{vendor: true, cache: "gmc", files: rep,
			modExtra: "\nreplace dep.example/q => ../../o/third/q@v1\n"})
		drLabel(t, "../o/third/q@v1/...", "module:dep.example/q:...")
		drLabel(t, "../o/third/q@v1/s...", "module:dep.example/q:s...")
	})
	t.Run("RWORKV", func(t *testing.T) {
		drBuild(t, drLayout{vendor: true, cache: "gmc", files: rep,
			work: "use ./m\nuse ../o\n\nreplace dep.example/q => ../o/third/q@v1\n"})
		drLabel(t, "../o/third/q@v1/...", "module:dep.example/q:...")
		drLabel(t, "../o/third/q@v1/s...", "module:dep.example/q:s...")
	})
	t.Run("VENDV", func(t *testing.T) {
		drBuild(t, drLayout{vendor: true, cache: "gmc", files: map[string]string{
			"o/vendor/v.go": "package vendor\n", "o/sub/vendor/v.go": "package vendor\n"}})
		drLabel(t, "../o/vendor/...", "vendor:...")
		drLabel(t, "../o/sub/vendor/...", "module:example.com/o:sub/vendor/...")
	})
}

// drVendored builds a vendored MC, with o declared as oMod, whose m also
// requires dep.example/r and the module dep.example, and returns w, the
// workspace root.
func drVendored(t *testing.T, oMod string) string {
	t.Helper()
	dir := drBuild(t, drLayout{vendor: true, oMod: oMod, mods: []drMod{drQ,
		{"dep.example/r", "v1.0.0", "", map[string]string{"r.go": "package r\n"}},
		{"dep.example", "v1.0.0", "", map[string]string{"dep.go": "package dep\n"}}},
		require: []string{"dep.example/q v1.0.0", "dep.example/r v1.0.0", "dep.example v1.0.0"},
		imports: []string{"dep.example/q", "dep.example/q/sub", "dep.example/r", "dep.example"}})
	return filepath.Join(dir, "w")
}

// TestTheDotsRouteThroughReplacementsAndNestedMembers: directory
// replacements written in go.mod or go.work, members that nest, a module
// cache inside a replacement, nested replacements, and members whose module
// paths nest without sharing a package. Where members nest, the innermost
// one's form wins; where a folder the Go command assigns to another module,
// or to none, lies below a member, it gets the member's form (D9.1).
func TestTheDotsRouteThroughReplacementsAndNestedMembers(t *testing.T) {
	rep := map[string]string{
		"o/third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n", "o/third/q@v1/q.go": "package q\n",
		"o/third/q@v1/sub/sub.go": "package sub\n",
	}
	for _, c := range []struct{ name, work, mod string }{
		{"REP", "", "\nreplace dep.example/q => ../../o/third/q@v1\n"},
		{"RWORK", "use ./m\nuse ../o\n\nreplace dep.example/q => ../o/third/q@v1\n", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			drBuild(t, drLayout{cache: "gmc", files: rep, work: c.work, modExtra: c.mod})
			drLabel(t, "../o/third/q@v1/...", "module:dep.example/q:...")
			drLabel(t, "../o/third/q@v1/s...", "module:dep.example/q:s...")
			drLabel(t, "../o/third/q@v1/sub/...", "module:dep.example/q:sub/...")
			drNoMatch(t, "../o/third/...")
			drLabel(t, "../o/...", "module:example.com/o:...")
		})
	}
	for _, order := range []string{"use ./m\nuse ../o\nuse ../o/p\n", "use ../o/p\nuse ./m\nuse ../o\n"} {
		name := "NEST-o-then-p"
		if strings.HasPrefix(order, "use ../o/p") {
			name = "NEST-p-then-o"
		}
		t.Run(name, func(t *testing.T) {
			dir := drBuild(t, drLayout{work: order, cache: "o/p/modcache", files: map[string]string{
				"o/p/go.mod": "module example.com/p\n\ngo 1.25\n", "o/p/p.go": "package p\n",
				"o/p/x/x.go": "package x\n",
			}})
			// p holds the module cache: the cache stop. The walk from o
			// does not enter p, a member of its own, so ../o/... is named.
			drCacheStop(t, []string{"surface", "../o/p/..."}, "1", "../o/p/...", "dep.example/q", "dep.example/q v1.0.0")
			drLabel(t, "../o/p/x/...", "module:example.com/p:x/...")
			drLabel(t, "../o/...", "module:example.com/o:...")
			// NESTC: the cache inside the nested member p.
			drLabel(t, "../o/p/modcache/...", "module:example.com/p:modcache/...")
			drLabel(t, "../o/p/modcache/dep.example/...", "module:example.com/p:modcache/dep.example/...")
			drCacheStop(t, []string{"surface", "../o/p/m.../..."}, "1", "../o/p/m.../...", "dep.example/q", "dep.example/q v1.0.0")
			// IGNN: o ignores ./p/x. The Go command takes the ignore list of
			// the last member in go.work's order that holds the folder.
			writeFiles(t, dir, map[string]string{"o/go.mod": "module example.com/o\n\ngo 1.25\n\nignore ./p/x\n"})
			if name == "NEST-o-then-p" {
				drLabel(t, "../o/p/x/...", "module:example.com/p:x/...")
			} else {
				drNoMatch(t, "../o/p/x/...")
			}
		})
	}
	for _, c := range []struct{ name, z string }{{"NCZ", "o/third/z"}, {"NCZA", "o/third/z@v1"}} {
		t.Run(c.name, func(t *testing.T) {
			dir := drBuild(t, drLayout{cache: c.z + "/mc", files: map[string]string{
				c.z + "/go.mod": "module dep.example/z\n\ngo 1.25\n"}})
			writeFiles(t, dir, map[string]string{"w/m/go.mod": readFile(t, filepath.Join(dir, "w", "m", "go.mod")) +
				"\nrequire dep.example/z v0.0.0\n\nreplace dep.example/z => ../../" + c.z + "\n"})
			z := "../" + c.z
			form := "module:example.com/o:" + strings.TrimPrefix(c.z, "o/")
			// z's folder holds the module cache: the cache stop.
			drCacheStop(t, []string{"surface", z + "/..."}, "1", z+"/...", "dep.example/q", "dep.example/q v1.0.0")
			drLabel(t, z+"/mc/...", form+"/mc/...")
			drLabel(t, z+"/mc/dep.example/...", form+"/mc/dep.example/...")
			drCacheStop(t, []string{"surface", z + "/m.../sub"}, "1", z+"/m.../sub", "dep.example/q/sub", "dep.example/q v1.0.0")
			drLabel(t, z+"/mc/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		})
	}
	t.Run("NCZAZZ", func(t *testing.T) {
		drBuild(t, drLayout{cache: "o/third/z@v1/mc",
			require:  []string{"dep.example/q v1.0.0", "dep.example/z v0.0.0"},
			imports:  []string{"dep.example/q", "dep.example/q/sub", "dep.example/z/zz"},
			modExtra: "\nreplace dep.example/z => ../../o/third/z@v1\n",
			files: map[string]string{"o/third/z@v1/go.mod": "module dep.example/z\n\ngo 1.25\n",
				"o/third/z@v1/zz/zz.go": "package zz\n"}})
		// The first matched z's own packages, which a directory replacement
		// supplies, and q's in the cache below: the cache stop names q.
		drCacheStop(t, []string{"surface", "../o/third/z@v1/..."}, "1", "../o/third/z@v1/...", "dep.example/q", "dep.example/q v1.0.0")
		drCacheStop(t, []string{"surface", "../o/third/z@v1/m.../..."}, "1", "../o/third/z@v1/m.../...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "../o/third/z@v1/z.../...", "module:dep.example/z:z.../...")
	})
	t.Run("NREPZ", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", noTidy: true,
			require:  []string{"z.example/x v0.0.0", "b.example/y v0.0.0"},
			imports:  []string{"z.example/x", "b.example/y"},
			modExtra: "\nreplace z.example/x => ../../o/third/x@v1\n\nreplace b.example/y => ../../o/third/x@v1/y\n",
			files: map[string]string{
				"o/third/x@v1/go.mod": "module z.example/x\n\ngo 1.25\n", "o/third/x@v1/x.go": "package x\n",
				"o/third/x@v1/y/go.mod": "module b.example/y\n\ngo 1.25\n", "o/third/x@v1/y/y.go": "package y\n",
			}})
		drLabel(t, "../o/third/x@v1/y/...", "module:b.example/y:...")
		drLabel(t, "../o/third/x@v1/...", "module:z.example/x:...")
	})
	for _, c := range []struct{ name, mod, want string }{
		{"RINCA", "a.example/s", "module:a.example/s:..."},
		{"RINCZ", "z.example/s", "module:dep.example/q:sub/..."},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := drBuild(t, drLayout{})
			writeFiles(t, dir, map[string]string{
				"o/modcache/dep.example/q@v1.0.0/sub/go.mod": "module " + c.mod + "\n",
				"w/m/go.mod": "module example.com/m\n\ngo 1.25\n\nrequire (\n\tdep.example/q v1.0.0\n\t" + c.mod +
					" v0.0.0\n)\n\nreplace " + c.mod + " => ../../o/modcache/dep.example/q@v1.0.0/sub\n",
				"w/m/main.go": "package main\n\nimport (\n\t_ \"dep.example/q\"\n\t_ \"" + c.mod +
					"\"\n)\n\nfunc main() {}\n",
			})
			goIn(t, filepath.Join(dir, "w", "m"), []string{"GOFLAGS=-modcacherw", "GOWORK=off"}, "mod", "tidy")
			drLabel(t, "../o/modcache/dep.example/q@v1.0.0/sub/...", c.want)
			drLabel(t, "../o/modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
		})
	}
	t.Run("NPATH2-WIM", func(t *testing.T) {
		dir := drBuild(t, drLayout{work: "use ./m\nuse ../o\nuse ../p2\n", files: map[string]string{
			"p2/go.mod": "module example.com/o/p\n\ngo 1.25\n", "p2/p2.go": "package p\n",
			"o/go.work": "go 1.25\n\nuse .\nuse ../w/m\n",
		}})
		drLabel(t, "../p2/...", "module:example.com/o/p:...")
		drCacheStop(t, []string{"surface", "../o/..."}, "1", "../o/...", "dep.example/q", "dep.example/q v1.0.0")
		// WIM: from o, o's go.work is in effect.
		drFrom(t, filepath.Join(dir, "o"))
		drLabel(t, "../w/m/...", "module:example.com/m:...")
		// From o with GOWORK naming w's go.work, the analysis root is w.
		t.Setenv("GOWORK", filepath.Join(dir, "w", "go.work"))
		drCacheStop(t, []string{"surface", "./..."}, "1", "./...", "dep.example/q", "dep.example/q v1.0.0")
		drLabel(t, "./modcache/...", "module:example.com/o:modcache/...")
		drLabel(t, "./modcache/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
	})
}

// readFile returns the file at p.
func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestTheDotsRouteKeepsTheTypedLetterCase: on a file system that folds case,
// ../o/MC/... reaches o/mc; the label keeps the spelling typed, so the two
// get two labels (the owner's decision of 2026-12-06, D8).
func TestTheDotsRouteKeepsTheTypedLetterCase(t *testing.T) {
	dir := drBuild(t, drLayout{cache: "gmc", links: [][2]string{{"o/mc", "../gmc"}}})
	// The case applies only where the two spellings reach one folder, which
	// the fixture observes on disk (the owner's answer of 2026-12-11).
	lower, err := os.Stat(filepath.Join(dir, "o", "mc"))
	if err != nil {
		t.Fatal(err)
	}
	upper, err := os.Stat(filepath.Join(dir, "o", "MC"))
	if err != nil || !os.SameFile(lower, upper) {
		t.Skipf("o/MC and o/mc are not one folder here (%v): the file system does not fold letter case", err)
	}
	drLabel(t, "../o/MC/...", "module:example.com/o:MC/...")
	drLabel(t, "../o/MC/dep.example/q@v1.0.0/...", "module:dep.example/q:...")
	drLabels(t, []string{"../o/mc/...", "../o/MC/..."}, "module:example.com/o:MC/...", "module:example.com/o:mc/...")
}

// TestTheDotsRouteReportsTheGoCommandsRefusal: where the Go command does not
// manage a layout or a spelling, DepMag reports its failure (stop A). One
// case, -mod=mod in a workspace, is DepMag's own "conflicting module mode"
// stop, which comes before the Go command lists packages. One layout, TWOP,
// go1.26.8 accepts: there the subtest asserts the result the specification
// gives for what the Go command listed.
func TestTheDotsRouteReportsTheGoCommandsRefusal(t *testing.T) {
	t.Run("outside-every-member", func(t *testing.T) {
		dir := drBuild(t, drLayout{cache: "gmc", links: [][2]string{{"o/mc", "../gmc"}}})
		drRefused(t, []string{"../gmc/..."}, "does not contain modules listed in go.work")
		drRefused(t, []string{filepath.Join(dir, "gmc", "dep.example", "q@v1.0.0") + "/..."}, "is outside module root")
		drRefused(t, []string{filepath.Join(drGoroot(t), "src", "errors") + "/..."}, "is outside module root")
	})
	t.Run("MCOL-spelled-through-olink", func(t *testing.T) {
		dir := drBuild(t, drLayout{links: [][2]string{{"olink", "o"}}})
		t.Setenv("GOMODCACHE", filepath.Join(dir, "olink", "modcache"))
		drRefused(t, []string{"../olink/modcache/dep.example/q@v1.0.0/..."}, "is outside module root")
	})
	t.Run("MCWL-spelled-through-o", func(t *testing.T) {
		drBuild(t, drLayout{work: "use ./m\nuse ../olink\n", links: [][2]string{{"olink", "o"}}})
		drRefused(t, []string{"../o/..."}, "does not contain modules listed in go.work")
	})
	t.Run("GWL-relative", func(t *testing.T) {
		dir := drBuild(t, drLayout{under: "cw"})
		base := filepath.Dir(dir)
		if err := os.Symlink("cw", filepath.Join(base, "cwlink")); err != nil {
			t.Fatal(err)
		}
		t.Setenv("GOWORK", filepath.Join(base, "cwlink", "w", "go.work"))
		drRefused(t, []string{"../o/..."}, "does not contain modules listed in go.work")
	})
	t.Run("RNOAT", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", modExtra: "\nreplace dep.example/q => ../../o/third/q\n",
			files: map[string]string{"o/third/q/go.mod": "module dep.example/q\n\ngo 1.25\n",
				"o/third/q/q.go": "package q\n", "o/third/q/sub/sub.go": "package sub\n"}})
		drRefused(t, []string{"../o/third/q/..."}, "does not contain package")
	})
	// TWOP: dep.example/q and dep.example/q9 are both replaced by the
	// folder o/third/q@v1. go1.27.1 refuses the listing ("used for two
	// different module paths", measured). go1.26.8 accepts it (measured):
	// the pattern matched one package, dep.example/q, placed in module
	// dep.example/q, and from ./m it lists dep.example/q9 in module
	// dep.example/q9, each import path within its module's path, so
	// neither stop about a package's module applies (§9.4). The test asks
	// the Go command, not its version (drGoList). Where it refuses, DepMag
	// reports the refusal; where it accepts with that one record, the
	// package names the pattern (§9.4: "A package names the pattern only
	// where the pattern's text after its starting folder is exactly `...`,
	// where exactly one package is the starting folder's own, and where
	// every other package the pattern matched itself, a copy built for a
	// test not counting, that the Go command places in that one package's
	// module has that one package's import path or one below it by whole
	// path elements"; here there is no other), and its module is the one
	// first-party module (§4.3.1: "FirstPartyModules = { module(p) : p ∈
	// MatchedPackages }"); anything else fails. It is a limit of the same
	// kind as EDITP's in ADR-0013: which of the two modules the Go command
	// gives the folder is its choice, which DepMag uses (§9.4). What
	// happens to the other module is not asserted here: in the run of
	// candidate/d69g with go1.26.8 that also selected ./m, the other
	// module, dep.example/q9, stayed local (measured there, relayed).
	t.Run("TWOP", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", noTidy: true,
			require:  []string{"dep.example/q v1.0.0", "dep.example/q9 v1.0.0"},
			imports:  []string{"dep.example/q", "dep.example/q9"},
			modExtra: "\nreplace dep.example/q => ../../o/third/q@v1\n\nreplace dep.example/q9 => ../../o/third/q@v1\n",
			files: map[string]string{"o/third/q@v1/go.mod": "module dep.example/q\n\ngo 1.25\n",
				"o/third/q@v1/q.go": "package q\n"}})
		const p = "../o/third/q@v1/..."
		const twoPaths = "two different module paths"
		l := drGoList(t, "readonly", []string{p})
		switch {
		case l.refused && strings.Contains(l.stderr, twoPaths):
			drRefused(t, []string{p}, twoPaths)
		case !l.refused && len(l.records) == 1 && l.places("dep.example/q", "dep.example/q"):
			drLabel(t, p, "module:dep.example/q:...")
			drFirstParty(t, []string{p}, []string{"dep.example/q"}, []string{"dep.example/q"})
		default:
			t.Errorf("go list %s: neither the refusal %q nor the one record placing dep.example/q in module dep.example/q\nrefused: %v, %d records\nstderr: %s",
				p, twoPaths, l.refused, len(l.records), l.stderr)
		}
	})
	t.Run("STALE", func(t *testing.T) {
		old := drQ
		old.version = "v0.9.0"
		dir := drBuild(t, drLayout{mods: []drMod{old, drQ}})
		goIn(t, filepath.Join(dir, "w", "m"), []string{"GOPROXY=file://" + filepath.ToSlash(filepath.Join(filepath.Dir(dir), "proxy")),
			"GOFLAGS=-modcacherw", "GOSUMDB=off", "GOWORK=off"}, "mod", "download", "dep.example/q@v0.9.0")
		drRefused(t, []string{"../o/..."}, "not one of the workspace modules")
		drRefused(t, []string{"../o/modcache/..."}, "not one of the workspace modules")
	})
	t.Run("ATDIR", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", files: map[string]string{"o/at@x/a.go": "package a\n"}})
		drRefused(t, []string{"../o/..."}, "not one of the workspace modules")
	})
	t.Run("PART", func(t *testing.T) {
		dir := drBuild(t, drLayout{})
		dl := filepath.Join(dir, "o", "modcache", "cache", "download", "dep.example", "q", "@v")
		writeFiles(t, dl, map[string]string{"v1.0.0.partial": ""})
		drRefused(t, []string{"../o/modcache/dep.example/q@v1.0.0/..."}, "is contained in a module that is not one of the workspace modules")
		if err := os.Remove(filepath.Join(dl, "v1.0.0.partial")); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dl, "v1.0.0.ziphash")); err != nil {
			t.Fatal(err)
		}
		drRefused(t, []string{"../o/modcache/dep.example/q@v1.0.0/..."}, "is contained in a module that is not one of the workspace modules")
	})
	t.Run("NPATH", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", work: "use ./m\nuse ../o\nuse ../p2\n", files: map[string]string{
			"o/p/p.go": "package p\n", "p2/go.mod": "module example.com/o/p\n\ngo 1.25\n", "p2/p2.go": "package p\n"}})
		drRefused(t, []string{"../o/p/..."}, "ambiguous import")
	})
	t.Run("DUPP", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", work: "use ./m\nuse ../o\nuse ../o2\n", files: map[string]string{
			"o2/go.mod": "module example.com/o\n\ngo 1.25\n", "o2/o.go": "package o\n"}})
		drRefused(t, []string{"../o/..."}, "multiple times")
	})
	t.Run("malformed", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", files: map[string]string{"o/bad:x/b.go": "package b\n"}})
		drRefused(t, []string{"../o/bad:x/..."}, "malformed import path")
	})
	t.Run("NREPA", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", noTidy: true,
			require:  []string{"a.example/x v0.0.0", "b.example/y v0.0.0"},
			imports:  []string{"a.example/x", "b.example/y"},
			modExtra: "\nreplace a.example/x => ../../o/third/x@v1\n\nreplace b.example/y => ../../o/third/x@v1/y\n",
			files: map[string]string{
				"o/third/x@v1/go.mod": "module a.example/x\n\ngo 1.25\n", "o/third/x@v1/x.go": "package x\n",
				"o/third/x@v1/y/go.mod": "module b.example/y\n\ngo 1.25\n", "o/third/x@v1/y/y.go": "package y\n",
			}})
		drRefused(t, []string{"../o/third/x@v1/y/..."}, "cannot find module providing package a.example/x/y")
	})
	t.Run("ENV", func(t *testing.T) {
		drBuild(t, drLayout{})
		t.Setenv("GO111MODULE", "off")
		drRefused(t, []string{"../o/..."}, "cannot be used with GO111MODULE=off")
		t.Setenv("GO111MODULE", "")
		t.Setenv("GOFLAGS", "-mod=mod")
		drRefused(t, []string{"../o/..."}, "conflicting module mode")
	})
	for _, vendor := range []bool{false, true} {
		name := "SOLO"
		if vendor {
			name = "SOLOV"
		}
		t.Run(name, func(t *testing.T) {
			dir := drBuild(t, drLayout{cache: "gmc"})
			root := filepath.Join(dir, "w", "m")
			t.Setenv("GOWORK", "off")
			if vendor {
				goIn(t, root, nil, "mod", "vendor")
			}
			drFrom(t, root)
			drRefused(t, []string{filepath.Join(dir, "gmc", "dep.example", "q@v1.0.0") + "/..."}, "is outside module root")
			drRefused(t, []string{filepath.Join(drGoroot(t), "src", "errors") + "/..."}, "is outside module root")
			drRefused(t, []string{"../../o/..."}, "does not contain main module")
		})
	}
	t.Run("ONEWS", func(t *testing.T) {
		drBuild(t, drLayout{cache: "gmc", work: "use ./m\n"})
		drRefused(t, []string{"../gmc/..."}, "does not contain modules listed in go.work")
		drRefused(t, []string{"../o/..."}, "does not contain modules listed in go.work")
	})
}

// drTwo is one layout of ADR-0013's section "Two module folders that hold
// one start folder".
type drTwo struct {
	name   string
	real   bool      // x holds a real directory named vendor
	link   [2]string // the link joining the two modules' directories
	start  string    // the folder the pattern starts in, as typed
	path   string    // the start folder's own package, below a.example/x
	sub    string    // the other package the `...` pattern matches
	vendor bool      // go work vendor in w
	tests  bool      // a test file in each package a start folder can be
}

var drTwos = []drTwo{
	{name: "V1", link: [2]string{"o/third/x@v1/vendor", "../../other/y@v1/c"}, start: "../o/third/x@v1/vendor", path: "vendor", sub: "b.example/y/c/p"},
	{name: "V3", link: [2]string{"o/third/x@v1/a/vendor", "../../../other/y@v1/c"}, start: "../o/third/x@v1/a/vendor", path: "a/vendor", sub: "b.example/y/c/p"},
	{name: "V4", link: [2]string{"o/other/y@v1/k", "../../third/x@v1/real/vendor"}, start: "../o/other/y@v1/k", path: "real/vendor", sub: "b.example/y/k/p"},
	{name: "V5", real: true, link: [2]string{"o/other/y@v1/k", "../../third/x@v1/vendor"}, start: "../o/other/y@v1/k", path: "vendor", sub: "b.example/y/k/p"},
}

// drTwoFolders builds one of those layouts: m requires a.example/x and
// b.example/y, each replaced by a directory below o, and the link joins the
// two directories, so that one `...` pattern matches a package of each module
// and both modules' reported folders hold the folder the pattern starts in.
// m imports the two packages the pattern matches: in vendor mode the Go
// command refuses a pattern matching a package the vendor directory lacks.
func drTwoFolders(t *testing.T, c drTwo) {
	t.Helper()
	const test = "\n\nimport \"testing\"\n\nfunc TestIt(t *testing.T) {}\n"
	files := map[string]string{
		"o/third/x@v1/go.mod": "module a.example/x\n\ngo 1.25\n", "o/third/x@v1/x.go": "package x\n",
		"o/other/y@v1/go.mod": "module b.example/y\n\ngo 1.25\n", "o/other/y@v1/y.go": "package y\n",
		"o/other/y@v1/c/c.go": "package c\n", "o/other/y@v1/c/p/p.go": "package p\n",
		"o/third/x@v1/real/vendor/v.go": "package vendor\n", "o/third/x@v1/real/vendor/p/p.go": "package p\n",
	}
	if c.real {
		files["o/third/x@v1/vendor/v.go"] = "package vendor\n"
		files["o/third/x@v1/vendor/p/p.go"] = "package p\n"
	}
	if c.tests {
		files["o/other/y@v1/c/c_test.go"] = "package c" + test
		files["o/third/x@v1/real/vendor/v_test.go"] = "package vendor" + test
	}
	drBuild(t, drLayout{mods: []drMod{}, noTidy: true, vendor: c.vendor, cache: "gmc", files: files, links: [][2]string{c.link},
		require:  []string{"a.example/x v0.0.0", "b.example/y v0.0.0"},
		imports:  []string{"a.example/x", "b.example/y", "a.example/x/" + c.path, c.sub},
		modExtra: "\nreplace a.example/x => ../../o/third/x@v1\n\nreplace b.example/y => ../../o/other/y@v1\n"})
}

// TestTheStartFoldersOwnPackageNamesThePattern: the owner's decisions of
// 2026-12-12. In each layout the pattern matched one package of a.example/x
// and one of b.example/y, which the test asserts, and both modules' reported
// folders hold the start folder, one as written and one through the link
// (measured with go1.27.1, ADR-0013). The start folder's own package,
// which the Go command places in a.example/x in all four, names the
// pattern, and the pattern naming that one directory gets the same module
// and path.
//
// In module mode the Go command reports the package's directory: as typed in
// V1 and V3, as the link's target in V4 and V5. In vendor mode it reports the
// package in w/vendor and no folder for the module itself, and the folder
// compared is the replacement's directory joined with the package's path
// within the module. In V3 and V4 the folder rule alone would name
// b.example/y, whose folder is nearer.
//
// These layouts do not test the folder rule's choice among several folders,
// and a.example/x also sorts first in byte order: NEST2, NEST2T and STEP1Z
// below pin that choice and step 1 deciding before it.
func TestTheStartFoldersOwnPackageNamesThePattern(t *testing.T) {
	for _, vendor := range []bool{false, true} {
		for _, c := range drTwos {
			c.vendor = vendor
			name := c.name
			if vendor {
				name += "-vendor-mode"
			}
			t.Run(name, func(t *testing.T) {
				drTwoFolders(t, c)
				own := "a.example/x/" + c.path
				drLabel(t, c.start+"/...", "module:a.example/x:"+c.path+"/...")
				drMatched(t, []string{c.start + "/..."}, own, c.sub)
				drLabel(t, c.start, "module:a.example/x:"+c.path)
				drMatched(t, []string{c.start}, own)
			})
		}
	}
}

// TestWhichRecordsCountForTheStartFoldersOwnPackage: a record counts only
// where that specific pattern matched the package itself and the record is
// no copy built for a test (the owner's decision of 2026-12-12: "Use only
// packages matched by that specific pattern").
func TestWhichRecordsCountForTheStartFoldersOwnPackage(t *testing.T) {
	for _, c := range []drTwo{drTwos[1], drTwos[2]} {
		c.tests = true
		t.Run(c.name, func(t *testing.T) {
			drTwoFolders(t, c)
			// With tests the Go command lists the start folder's package
			// twice, the second a copy built for its test, with the same
			// directory and the same pattern in Match (measured with go1.27.1,
			// ADR-0013).
			// Counting the copy would leave no unique answer, and the
			// folder rule would name b.example/y.
			for _, mode := range []string{"--tests=include", "--tests=only"} {
				drLabels(t, []string{mode, c.start + "/..."}, "module:a.example/x:"+c.path+"/...")
			}
			// Typed together, the start folder's package is matched by the
			// one-directory pattern only, and p... by the package below it
			// only. p... is named from the package it matched itself, in
			// b.example/y; counting a package another pattern matched would
			// name a.example/x. So one start folder is named by a.example/x
			// with /... and by b.example/y with p....
			below := strings.TrimSuffix(strings.TrimPrefix(c.sub, "b.example/y/"), "/p")
			drLabels(t, []string{c.start, c.start + "/p..."},
				"module:a.example/x:"+c.path, "module:b.example/y:"+below+"/p...")
			drLabel(t, c.start+"/p...", "module:b.example/y:"+below+"/p...")
		})
	}
}

// drV4C builds the layout V4C: V4 with a.example/x supplied by the module
// cache, outside o, instead of a directory replacement. m requires x at
// v1.0.0 and b.example/y, replaced by the directory o/other/y@v1, whose k is
// a link to x's real/vendor in the cache. The pattern ../o/other/y@v1/k/...
// then matches a.example/x/real/vendor and b.example/y/k/p.
func drV4C(t *testing.T, vendor bool) {
	t.Helper()
	x := drMod{"a.example/x", "v1.0.0", "", map[string]string{"x.go": "package x\n",
		"real/vendor/v.go": "package vendor\n", "real/vendor/p/p.go": "package p\n"}}
	dir := drBuild(t, drLayout{mods: []drMod{x}, cache: "gmc",
		require:  []string{"a.example/x v1.0.0", "b.example/y v0.0.0"},
		imports:  []string{"a.example/x", "b.example/y"},
		modExtra: "\nreplace b.example/y => ../../o/other/y@v1\n",
		files: map[string]string{"o/other/y@v1/go.mod": "module b.example/y\n\ngo 1.25\n",
			"o/other/y@v1/y.go": "package y\n"}})
	cache := filepath.Join(dir, "gmc")
	if err := os.Symlink(filepath.Join(cache, "a.example", "x@v1.0.0", "real", "vendor"),
		filepath.Join(dir, "o", "other", "y@v1", "k")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"w/m/main.go": "package main\n\nimport (\n\t_ \"a.example/x\"\n" +
		"\t_ \"a.example/x/real/vendor\"\n\t_ \"b.example/y\"\n\t_ \"b.example/y/k/p\"\n)\n\nfunc main() {}\n"})
	if vendor {
		goIn(t, filepath.Join(dir, "w"), []string{"GOFLAGS=-modcacherw"}, "work", "vendor")
	}
}

// drNested builds a layout of directory replacements below o, with no
// module in the module cache, which lies outside o: m requires each module
// of replace at v0.0.0, replaced by its directory, and imports imports.
func drNested(t *testing.T, vendor bool, replace [][2]string, imports []string, links [][2]string, files map[string]string) {
	t.Helper()
	var require []string
	extra := ""
	for _, r := range replace {
		require = append(require, r[0]+" v0.0.0")
		extra += "\nreplace " + r[0] + " => ../../" + r[1] + "\n"
	}
	drBuild(t, drLayout{mods: []drMod{}, noTidy: true, cache: "gmc", vendor: vendor, require: require,
		imports: imports, modExtra: extra, links: links, files: files})
}

// TestWhereNoStartingPackageIsReliableAFolderOrTheMemberNames: layouts the
// reviews of ADR-0013's drafts built, all accepted by the Go command, in
// which the listing gives no reliable unique starting package (the owner's
// naming choice of 2026-12-12: "Use the starting folder's package when Go's
// records identify it reliably. Otherwise use the nearest module folder,
// then the workspace member. In unusual layouts, folder/... can have a
// different label from folder alone.").
func TestWhereNoStartingPackageIsReliableAFolderOrTheMemberNames(t *testing.T) {
	// V4C. In module mode the Go command reports x's package in the module
	// cache, which is the start folder once links are resolved: x names the
	// pattern. In vendor mode x has no reported folder, so no record is the
	// start folder's own; y's replacement directory holds the start folder
	// as written, and the folder rule names y (D14).
	for _, vendor := range []bool{false, true} {
		name, want := "V4C", "module:a.example/x:real/vendor/..."
		if vendor {
			name, want = "V4C-vendor-mode", "module:b.example/y:k/..."
		}
		t.Run(name, func(t *testing.T) {
			drV4C(t, vendor)
			drLabel(t, "../o/other/y@v1/k/...", want)
			drMatched(t, []string{"../o/other/y@v1/k/..."}, "a.example/x/real/vendor", "b.example/y/k/p")
			drLabel(t, "../o/other/y@v1/k", "module:a.example/x:real/vendor")
			drLabel(t, "../o/other/y@v1/k/p...", "module:b.example/y:k/p...")
		})
	}
	// NEST3. ex.example/q is replaced by o/t/q@1, whose folder k holds a
	// go.mod, and ex.example/q/k by o/n@2. The pattern ../o/t/q@1/k/c/...
	// matches q/k/c, q/k/c/x and q/k/c/y, which the Go command reports
	// below o/n@2 (measured with go1.27.1). With one link, o/n@2/c/x leads
	// back to the start folder, so q/k/c/x alone looks like the start
	// folder's own package; q/k/c and q/k/c/y, of the same module, do not
	// lie below it, so it is no reliable starting package. With two links, x
	// and y both lead there: two candidates. No reported module folder holds
	// the start folder, and the member names the pattern in both.
	for _, two := range []bool{false, true} {
		name := "NEST3-one-link"
		if two {
			name = "NEST3-two-links"
		}
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"o/t/q@1/go.mod": "module ex.example/q\n\ngo 1.25\n", "o/t/q@1/q.go": "package q\n",
				"o/t/q@1/k/go.mod": "module ex.example/q/k\n\ngo 1.25\n",
				"o/t/q@1/k/c/c.go": "package c\n", "o/t/q@1/k/c/x/x.go": "package x\n", "o/t/q@1/k/c/y/y.go": "package y\n",
				"o/n@2/go.mod": "module ex.example/q/k\n\ngo 1.25\n", "o/n@2/c/c.go": "package c\n",
			}
			links := [][2]string{{"o/n@2/c/x", "../../t/q@1/k/c"}}
			if two {
				links = append(links, [2]string{"o/n@2/c/y", "../../t/q@1/k/c"})
			} else {
				files["o/n@2/c/y/y.go"] = "package y\n"
			}
			drNested(t, false, [][2]string{{"ex.example/q", "o/t/q@1"}, {"ex.example/q/k", "o/n@2"}},
				[]string{"ex.example/q"}, links, files)
			drLabel(t, "../o/t/q@1/k/c/...", "module:example.com/o:t/q@1/k/c/...")
			drMatched(t, []string{"../o/t/q@1/k/c/..."}, "ex.example/q/k/c", "ex.example/q/k/c/x", "ex.example/q/k/c/y")
			// The pattern naming the start folder as one directory keeps
			// the import path the Go command gives its package.
			drLabel(t, "../o/t/q@1/k/c", "module:ex.example/q/k:c")
			// Step 1 is for exact folder/... only (the owner's answer Q4
			// of 2026-12-15: "Other wildcards go to D14, then the
			// workspace member"). Each pattern below matched q/k/c/x, the
			// record that leads back to the start folder, and is not named
			// by it; no reported module folder holds the start folder, so
			// the member names each.
			for _, rest := range []string{"x...", ".../...", "x.../..."} {
				drLabel(t, "../o/t/q@1/k/c/"+rest, "module:example.com/o:t/q@1/k/c/"+rest)
			}
			drMatched(t, []string{"../o/t/q@1/k/c/x..."}, "ex.example/q/k/c/x")
			drMatched(t, []string{"../o/t/q@1/k/c/.../..."}, "ex.example/q/k/c/x", "ex.example/q/k/c/y")
		})
	}
	// NEST3-below: the safeguard's "or one below it". ex.example/q/k/c is a
	// third replacement, at o/d, so the package at the start folder is in
	// another module than q/k/c/x, whose reported folder is the link back
	// to the start folder. The one other match in x's module, q/k/c/x/z,
	// lies below x: x is a reliable starting package and names the pattern.
	// A safeguard that rejected every other match in the module would give
	// the member's form.
	t.Run("NEST3-below", func(t *testing.T) {
		drNested(t, false, [][2]string{{"ex.example/q", "o/t/q@1"}, {"ex.example/q/k", "o/n@2"}, {"ex.example/q/k/c", "o/d"}},
			[]string{"ex.example/q"},
			[][2]string{{"o/n@2/c/x", "../../t/q@1/k/c"}, {"o/t/q@1/k/c/z", "../../../../zreal"}},
			map[string]string{
				"o/t/q@1/go.mod": "module ex.example/q\n\ngo 1.25\n", "o/t/q@1/q.go": "package q\n",
				"o/t/q@1/k/go.mod": "module ex.example/q/k\n\ngo 1.25\n",
				"o/t/q@1/k/c/c.go": "package c\n", "o/t/q@1/k/c/x/x.go": "package x\n",
				"o/t/q@1/k/c/x/z/z.go": "package z\n", "o/zreal/z.go": "package z\n",
				"o/n@2/go.mod": "module ex.example/q/k\n\ngo 1.25\n",
				"o/d/go.mod":   "module ex.example/q/k/c\n\ngo 1.25\n", "o/d/c.go": "package c\n",
			})
		drLabel(t, "../o/t/q@1/k/c/...", "module:ex.example/q/k:c/x/...")
		drMatched(t, []string{"../o/t/q@1/k/c/..."}, "ex.example/q/k/c", "ex.example/q/k/c/x", "ex.example/q/k/c/x/z")
	})
	// FORK. ex.example/q is replaced by o/third/q@1, whose folder k holds a
	// go.mod, and ex.example/q/k by another directory, o/other/k@2. The
	// pattern into the first k matches the packages of the second, whose
	// folder does not hold the start folder: the member names it. The
	// pattern into the second is named by its own package.
	t.Run("FORK", func(t *testing.T) {
		drNested(t, false, [][2]string{{"ex.example/q", "o/third/q@1"}, {"ex.example/q/k", "o/other/k@2"}},
			[]string{"ex.example/q"}, nil, map[string]string{
				"o/third/q@1/go.mod": "module ex.example/q\n\ngo 1.25\n", "o/third/q@1/q.go": "package q\n",
				"o/third/q@1/k/go.mod": "module ex.example/q/k\n\ngo 1.25\n", "o/third/q@1/k/k.go": "package k\n",
				"o/third/q@1/k/p/p.go": "package p\n",
				"o/other/k@2/go.mod":   "module ex.example/q/k\n\ngo 1.25\n", "o/other/k@2/k.go": "package k\n",
				"o/other/k@2/p/p.go": "package p\n",
			})
		drLabel(t, "../o/third/q@1/k/...", "module:example.com/o:third/q@1/k/...")
		drMatched(t, []string{"../o/third/q@1/k/..."}, "ex.example/q/k", "ex.example/q/k/p")
		drLabel(t, "../o/third/q@1/k", "module:ex.example/q/k:.")
		drLabel(t, "../o/other/k@2/...", "module:ex.example/q/k:...")
	})
	// NEST2. Three replacements nest: ex.example/q/k is o/t, ex.example/q/k/c
	// is o/t/u, and ex.example/q is o/t/u/q@1, whose folder k holds a go.mod.
	// The pattern ../o/t/u/q@1/k/c/... matches q/k/c/x, which the Go command
	// reports at o/t/u/x, and q/k/c/y, at o/t/c/y. Neither is in the start
	// folder, and both modules' folders hold it: o/t/u, three path elements
	// above it, and o/t, four. The nearer names it (D14), in vendor mode by
	// the replacements' directories.
	nest2 := map[string]string{
		"o/t/go.mod": "module ex.example/q/k\n\ngo 1.25\n", "o/t/c/y/y.go": "package y\n",
		"o/t/u/go.mod": "module ex.example/q/k/c\n\ngo 1.25\n", "o/t/u/x/x.go": "package x\n",
		"o/t/u/q@1/go.mod": "module ex.example/q\n\ngo 1.25\n", "o/t/u/q@1/q.go": "package q\n",
		"o/t/u/q@1/k/go.mod":   "module ex.example/q/k\n\ngo 1.25\n",
		"o/t/u/q@1/k/c/x/x.go": "package x\n", "o/t/u/q@1/k/c/y/y.go": "package y\n",
	}
	for _, vendor := range []bool{false, true} {
		name := "NEST2"
		if vendor {
			name = "NEST2-vendor-mode"
		}
		t.Run(name, func(t *testing.T) {
			drNested(t, vendor, [][2]string{{"ex.example/q", "o/t/u/q@1"}, {"ex.example/q/k", "o/t"},
				{"ex.example/q/k/c", "o/t/u"}},
				[]string{"ex.example/q", "ex.example/q/k/c/x", "ex.example/q/k/c/y"}, nil, nest2)
			drLabel(t, "../o/t/u/q@1/k/c/...", "module:ex.example/q/k/c:q@1/k/c/...")
			drMatched(t, []string{"../o/t/u/q@1/k/c/..."}, "ex.example/q/k/c/x", "ex.example/q/k/c/y")
			// One folder alone and the same with /... differ, the limit
			// the owner's choice states.
			drLabel(t, "../o/t/u/q@1/k/c/x", "module:ex.example/q/k/c:x")
			drLabel(t, "../o/t/u/q@1/k/c/x/...", "module:ex.example/q/k/c:q@1/k/c/x/...")
		})
	}
	// NEST2T: NEST2 with ex.example/q/k replaced through the link o/t/ul,
	// which leads to o/t/u. Both folders are then three path elements above
	// the start folder, o/t/u as written and o/t/ul once it is resolved: a
	// tie, which the module path first in byte order takes, ex.example/q/k.
	t.Run("NEST2T", func(t *testing.T) {
		drNested(t, false, [][2]string{{"ex.example/q", "o/t/u/q@1"}, {"ex.example/q/k", "o/t/ul"},
			{"ex.example/q/k/c", "o/t/u"}},
			[]string{"ex.example/q"}, [][2]string{{"o/t/ul", "u"}}, map[string]string{
				"o/t/u/go.mod": "module ex.example/q/k/c\n\ngo 1.25\n", "o/t/u/x/x.go": "package x\n",
				"o/t/u/c/y/y.go":   "package y\n",
				"o/t/u/q@1/go.mod": "module ex.example/q\n\ngo 1.25\n", "o/t/u/q@1/q.go": "package q\n",
				"o/t/u/q@1/k/go.mod":   "module ex.example/q/k\n\ngo 1.25\n",
				"o/t/u/q@1/k/c/x/x.go": "package x\n", "o/t/u/q@1/k/c/y/y.go": "package y\n",
			})
		drLabel(t, "../o/t/u/q@1/k/c/...", "module:ex.example/q/k:q@1/k/c/...")
		drMatched(t, []string{"../o/t/u/q@1/k/c/..."}, "ex.example/q/k/c/x", "ex.example/q/k/c/y")
	})
	// STEP1Z. Three replacements, b.example at o/t, b.example/x at o/t/x@1
	// and b.example/y at o/t/b@2, whose folder v holds a go.mod and a link w
	// to x's a/real/vendor. The pattern matches x's package, which is the
	// start folder once links are resolved, and b.example/y/v/w/p, which the
	// Go command places in module b.example. x's package is the one
	// candidate, and no other match is in its module: it names the pattern,
	// although under the folder rule b.example's folder and x's both hold
	// the start folder three elements above it, and b.example sorts first.
	t.Run("STEP1Z", func(t *testing.T) {
		drNested(t, false, [][2]string{{"b.example", "o/t"}, {"b.example/x", "o/t/x@1"}, {"b.example/y", "o/t/b@2"}},
			[]string{"b.example/x"}, [][2]string{{"o/t/b@2/v/w", "../../x@1/a/real/vendor"}}, map[string]string{
				"o/t/go.mod": "module b.example\n\ngo 1.25\n", "o/t/y/v/w/p/p.go": "package p\n",
				"o/t/b@2/go.mod": "module b.example/y\n\ngo 1.25\n", "o/t/b@2/y.go": "package y\n",
				"o/t/b@2/v/go.mod": "module b.example/y/v\n\ngo 1.25\n",
				"o/t/x@1/go.mod":   "module b.example/x\n\ngo 1.25\n", "o/t/x@1/x.go": "package x\n",
				"o/t/x@1/a/real/vendor/v.go": "package vendor\n", "o/t/x@1/a/real/vendor/p/p.go": "package p\n",
			})
		drLabel(t, "../o/t/b@2/v/w/...", "module:b.example/x:a/real/vendor/...")
		drMatched(t, []string{"../o/t/b@2/v/w/..."}, "b.example/x/a/real/vendor", "b.example/y/v/w/p")
		drLabel(t, "../o/t/b@2/v/w", "module:b.example/x:a/real/vendor")
		// p... matches b.example's package alone, and b.example's folder,
		// o/t, holds the start folder: the folder rule, by the path below
		// that folder as the pattern spells it.
		drLabel(t, "../o/t/b@2/v/w/p...", "module:b.example:b@2/v/w/p...")
	})
}
