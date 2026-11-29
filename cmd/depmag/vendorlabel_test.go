package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// d4 marks DepMag's refusal of ADR-0012's D4 (collect.ErrVendorMember): a
// `...` pattern into a workspace member's vendor directory that holds another
// member's root. The diagnostic names every refused pattern and says why; it
// never says that a refused pattern matches no package.
const d4 = "lies in a workspace member's vendor directory that holds another workspace member's root"

// vlayout is one layout of ADR-0012's Measurements, under T/v/<name>: the
// workspace root ws is the analysis root, and go.work uses each of uses, in
// that order, and replaces each module of replace with a directory beside ws.
type vlayout struct {
	files    map[string]string // relative to the layout's directory
	uses     []string          // go.work's use paths, relative to ws, in order
	replace  [][2]string       // module path, directory relative to ws
	mirrors  []string          // directories that get a copy of ws/vendor's Go files
	after    map[string]string // files written after vendoring and mirroring
	links    [][2]string       // symbolic link target and name, made after mirroring
	noVendor bool              // no `go work vendor`: the build is not in vendor mode
}

// vmod is a go.mod for path requiring each of requires at v0.0.0.
func vmod(path string, requires ...string) string {
	s := "module " + path + "\n\ngo 1.24\n"
	if len(requires) > 0 {
		s += "\nrequire (\n"
		for _, r := range requires {
			s += "\t" + r + " v0.0.0\n"
		}
		s += ")\n"
	}
	return s
}

// vpkgs adds one package per directory to files, each a file named after the
// directory's last element, with that name as the package's.
func vpkgs(files map[string]string, dirs ...string) map[string]string {
	for _, d := range dirs {
		name := strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' {
				return r
			}
			return -1
		}, filepath.Base(d))
		files[d+"/"+name+".go"] = "package " + name + "\n"
	}
	return files
}

// vapp is ws/app, module example.com/app, requiring requires and importing
// imports.
func vapp(files map[string]string, imports []string, requires ...string) map[string]string {
	files["ws/app/go.mod"] = vmod("example.com/app", requires...)
	main := "package main\n\nimport (\n"
	for _, i := range imports {
		main += "\t_ \"" + i + "\"\n"
	}
	files["ws/app/main.go"] = main + ")\n\nfunc main() {}\n"
	return files
}

// build writes the layout, vendors it and mirrors the vendor tree, and
// returns its directory.
func (l vlayout) build(t *testing.T, T, name string) string {
	t.Helper()
	B := filepath.Join(T, "v", name)
	writeFiles(t, B, l.files)
	work := "go 1.24\n\n"
	for _, u := range l.uses {
		work += "use " + u + "\n"
	}
	work += "\n"
	for _, r := range l.replace {
		work += "replace " + r[0] + " v0.0.0 => " + r[1] + "\n"
	}
	writeFiles(t, B, map[string]string{"ws/go.work": work})
	if !l.noVendor {
		cmd := exec.Command("go", "work", "vendor")
		cmd.Dir = filepath.Join(B, "ws")
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: go work vendor: %v\n%s", name, err, out)
		}
		src := filepath.Join(B, "ws", "vendor")
		for _, m := range l.mirrors {
			err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
					return err
				}
				rel, _ := filepath.Rel(src, p)
				body, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				writeFiles(t, filepath.Join(B, m), map[string]string{filepath.ToSlash(rel): string(body)})
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	writeFiles(t, B, l.after)
	for _, k := range l.links {
		link(t, k[0], filepath.Join(B, filepath.FromSlash(k[1])))
	}
	return B
}

// vrun is one invocation of a case: from cwd (relative to the layout's
// directory, ws when empty), with GOWORK naming ws/go.work where gowork is
// set, `surface --json` and args. A run that exits 0 asserts target,
// target_locations (label and relative path) and matched_packages exactly;
// one that exits 2 asserts that standard output is empty, that standard error
// holds each of has, and that it holds none of not.
type vrun struct {
	lay     string
	cwd     string
	gowork  bool
	args    []string
	code    int
	target  []string
	locs    [][2]string
	matched []string
	has     []string
	not     []string
	order   []string // each of these on standard error, in this order
	once    []string // each of these on standard error exactly once
}

// vcase is one case of ADR-0012's fixture table: its runs, whether their
// documents must be byte-identical, and, for V1, V11 and V12, the surface
// screen's Target section.
type vcase struct {
	name   string
	runs   []vrun
	same   bool
	screen string
	skipIf func(B map[string]string) string
}

// vendorCases are ADR-0012's cases V1 to V56, subtests vendor01 to vendor56
// of TestOutsideTargetsAndTypedPathsFixture. The layouts are its
// Measurements'; a layout with an inner member is built once per go.work
// order, o1 with the inner member last and o2 with it first.
func vendorCases(t *testing.T, fx outsideFixture) {
	T := fx.t.TempDir()
	dep := func(dirs ...string) map[string]string {
		return vpkgs(map[string]string{
			"depsrc/go.mod": vmod("example.com/dep"),
			"olib/go.mod":   vmod("example.com/olib"), "olib/o.go": "package olib\n",
		}, prefixed("depsrc", dirs)...)
	}
	depRep := [][2]string{{"example.com/dep", "../depsrc"}}
	basic := func() map[string]string { return vapp(dep("p"), []string{"example.com/dep/p"}, "example.com/dep") }
	inner := func(o, at string, extra ...string) []string {
		if o == "o1" {
			return append(append([]string{"./app", "../olib"}, extra...), at)
		}
		return append([]string{at, "./app", "../olib"}, extra...)
	}
	with := func(files map[string]string, more map[string]string) map[string]string {
		for k, v := range more {
			files[k] = v
		}
		return files
	}
	member := func(dir, path string) map[string]string {
		return map[string]string{dir + "/go.mod": vmod(path), dir + "/m.go": "package m\n"}
	}

	layouts := map[string]vlayout{
		"one": {files: vpkgs(vapp(dep("p", "q/vendor/example.com/z"),
			[]string{"example.com/dep/p", "example.com/dep/q/vendor/example.com/z"}, "example.com/dep"), "olib/x/vendor/y"),
			uses: []string{"./app", "../olib"}, replace: depRep, mirrors: []string{"olib/vendor"}},
		"two": {files: with(vapp(dep("t"), []string{"example.com/dep/t", "example.com/dep/sub/s"}, "example.com/dep", "example.com/dep/sub"),
			vpkgs(map[string]string{"depsrc/sub/go.mod": vmod("example.com/dep/sub")}, "depsrc/sub/s")),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/dep/sub", "../depsrc/sub"}},
			mirrors: []string{"olib/vendor"}},
		"subonly": {files: with(vapp(dep("t"), []string{"example.com/dep/sub/s"}, "example.com/dep", "example.com/dep/sub"),
			vpkgs(map[string]string{"depsrc/sub/go.mod": vmod("example.com/dep/sub")}, "depsrc/sub/s")),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/dep/sub", "../depsrc/sub"}},
			mirrors: []string{"olib/vendor"}},
		"split": {files: with(vapp(dep("p", "sub/t"), []string{"example.com/dep/p", "example.com/dep/sub/t", "example.com/dep/sub/s", "example.com/dep/sub/u"},
			"example.com/dep", "example.com/dep/sub"),
			vpkgs(map[string]string{"subsrc/go.mod": vmod("example.com/dep/sub")}, "subsrc/s", "subsrc/u")),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/dep/sub", "../subsrc"}},
			mirrors: []string{"olib/vendor"}},
		"splitonly": {files: with(vapp(dep("p", "sub/t"), []string{"example.com/dep/sub/s"}, "example.com/dep", "example.com/dep/sub"),
			vpkgs(map[string]string{"subsrc/go.mod": vmod("example.com/dep/sub")}, "subsrc/s")),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/dep/sub", "../subsrc"}},
			mirrors: []string{"olib/vendor"}},
		"vend": {files: vpkgs(vapp(map[string]string{"depsrc/go.mod": vmod("example.com/dep"),
			"vendor/olib/go.mod": vmod("example.com/olib"), "vendor/olib/o.go": "package olib\n"},
			[]string{"example.com/dep/p"}, "example.com/dep"), "depsrc/p"),
			uses: []string{"./app", "../vendor/olib"}, replace: depRep, mirrors: []string{"vendor/olib/vendor"}},
		"onek": {files: basic(), uses: []string{"./app", "../lnk"}, replace: depRep, mirrors: []string{"olib/vendor"}},
		"one2": {files: with(basic(), map[string]string{"olib2/go.mod": vmod("example.com/olib2"), "olib2/o.go": "package olib\n"}),
			uses: []string{"./app", "../olib", "../olib2"}, replace: depRep, mirrors: []string{"olib/vendor", "olib2/vendor"}},
		"vlink": {files: basic(), uses: []string{"./app", "../olib"}, replace: depRep, mirrors: []string{"vstore"},
			links: [][2]string{{"../vstore", "olib/vendor"}}},
		"inside":   {files: basic(), uses: []string{"./app", "../olib"}, replace: depRep, mirrors: []string{"olib/vendor", "ws/app/vendor"}},
		"vendored": {files: vpkgs(basic(), "olib/vendored/y"), uses: []string{"./app", "../olib"}, replace: depRep, mirrors: []string{"olib/vendor"}},
		"deps": {files: with(vapp(map[string]string{"depsrc/go.mod": vmod("example.com/dep", "example.com/aaa"),
			"depsrc/p/p.go": "package p\n\nimport _ \"example.com/aaa/a\"\n",
			"olib/go.mod":   vmod("example.com/olib"), "olib/o.go": "package olib\n"},
			[]string{"example.com/dep/p"}, "example.com/dep", "example.com/aaa"),
			vpkgs(map[string]string{"aaasrc/go.mod": vmod("example.com/aaa")}, "aaasrc/a")),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/aaa", "../aaasrc"}, {"example.com/dep", "../depsrc"}},
			mirrors: []string{"olib/vendor"}},
		"folder": {files: basic(), uses: []string{"./app", "../olib"}, replace: depRep, mirrors: []string{"olib/vendor"},
			after: map[string]string{"ws/app/vendor:example.com/x.go": "package x\n"}},
		"empty": {files: basic(), uses: []string{"./app", "../olib"}, replace: depRep, mirrors: []string{"olib/vendor"},
			after: map[string]string{"ws/app/vendor:example.com/.keep": ""}},
		"imp": {files: with(vapp(dep("t"), []string{"example.com/dep/sub/s"}, "example.com/dep", "example.com/dep/sub"),
			map[string]string{"depsrc/sub/go.mod": vmod("example.com/dep/sub", "example.com/dep"),
				"depsrc/sub/s/s.go": "package s\n\nimport _ \"example.com/dep/t\"\n"}),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/dep/sub", "../depsrc/sub"}},
			mirrors: []string{"olib/vendor"}},
		"nest": {files: with(basic(), map[string]string{"olib/sub/go.mod": vmod("example.com/olibsub"), "olib/sub/s.go": "package olibsub\n"}),
			uses: []string{"./app", "../olib", "../olib/sub"}, replace: depRep, mirrors: []string{"olib/sub/vendor"}},
		"gomodx": {files: with(vapp(dep("p"), []string{"example.com/dep/p", "example.com/other/q"}, "example.com/dep", "example.com/other"),
			vpkgs(map[string]string{"othersrc/go.mod": vmod("example.com/other")}, "othersrc/q")),
			uses: []string{"./app", "../olib"}, replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/other", "../othersrc"}},
			mirrors: []string{"olib/vendor"}, after: map[string]string{"olib/vendor/example.com/dep/go.mod": vmod("example.com/aaa")}},
	}
	deepFiles := func() map[string]string {
		return with(vapp(map[string]string{"olib/go.mod": vmod("example.com/olib"), "olib/o.go": "package olib\n",
			"asrc/go.mod": vmod("example.com/a"), "absrc/go.mod": vmod("example.com/a/b"), "abcsrc/go.mod": vmod("example.com/a/b/c")},
			[]string{"example.com/a/b/x", "example.com/a/b/y", "example.com/a/b/c/z"}, "example.com/a", "example.com/a/b", "example.com/a/b/c"),
			vpkgs(map[string]string{}, "asrc/b/x", "absrc/y", "abcsrc/z"))
	}
	deepRep := [][2]string{{"example.com/a", "../asrc"}, {"example.com/a/b", "../absrc"}, {"example.com/a/b/c", "../abcsrc"}}
	layouts["deep"] = vlayout{files: deepFiles(), uses: []string{"./app", "../olib"}, replace: deepRep, mirrors: []string{"olib/vendor"}}
	layouts["deep2"] = vlayout{files: with(deepFiles(), map[string]string{"olib2/go.mod": vmod("example.com/olib2"), "olib2/o.go": "package olib\n"}),
		uses: []string{"./app", "../olib", "../olib2"}, replace: deepRep, mirrors: []string{"olib/vendor"}}
	const in = "../olib/vendor/example.com/dep"
	for _, o := range []string{"o1", "o2"} {
		aaa := func(path string) map[string]string { return with(basic(), member("olib/vendor/example.com/dep", path)) }
		layouts["aaa-"+o] = vlayout{files: aaa("example.com/aaa"), uses: inner(o, in), replace: depRep, mirrors: []string{"olib/vendor"}}
		layouts["zzz-"+o] = vlayout{files: aaa("example.com/zzz"), uses: inner(o, in), replace: depRep, mirrors: []string{"olib/vendor"}}
		layouts["pfx-"+o] = vlayout{files: aaa("example.com"), uses: inner(o, in), replace: depRep, mirrors: []string{"olib/vendor"}}
		layouts["de-"+o] = vlayout{files: aaa("example.com/de"), uses: inner(o, in), replace: depRep, mirrors: []string{"olib/vendor"}}
		layouts["vroot-"+o] = vlayout{files: with(basic(), member("olib/vendor", "example.com/vroot")), uses: inner(o, "../olib/vendor"),
			replace: depRep, mirrors: []string{"olib/vendor"}}
		layouts["beside-"+o] = vlayout{files: with(with(vapp(dep("p"), []string{"example.com/dep/p", "example.com/other/q"}, "example.com/dep", "example.com/other"),
			vpkgs(map[string]string{"othersrc/go.mod": vmod("example.com/other")}, "othersrc/q")), member("olib/vendor/example.com/dep", "example.com/aaa")),
			uses: inner(o, in), replace: [][2]string{{"example.com/dep", "../depsrc"}, {"example.com/other", "../othersrc"}}, mirrors: []string{"olib/vendor"}}
		layouts["avd-"+o] = vlayout{files: aaa("example.com/aaa"), uses: inner(o, in), replace: depRep,
			mirrors: []string{"olib/vendor", "olib/vendor/example.com/dep/vendor"}}
		layouts["sib-"+o] = vlayout{files: with(aaa("example.com/aaa"), map[string]string{"olib2/go.mod": vmod("example.com/olib2"), "olib2/o.go": "package olib\n"}),
			uses: inner(o, in, "../olib2"), replace: depRep, mirrors: []string{"olib/vendor", "olib2/vendor"}}
		nestvUses := []string{"./app", "../olib", "../olib/sub"}
		if o == "o2" {
			nestvUses = []string{"../olib/sub", "./app", "../olib"}
		}
		layouts["nestv-"+o] = vlayout{files: with(basic(), map[string]string{"olib/sub/go.mod": vmod("example.com/olibsub"), "olib/sub/s.go": "package olibsub\n"}),
			uses: nestvUses, replace: depRep, mirrors: []string{"olib/vendor"}}
		layouts["novend-"+o] = vlayout{files: with(aaa("example.com/aaa"), map[string]string{"olib/vendor/example.com/dep/p/p.go": "package p\n"}),
			uses: inner(o, in), replace: depRep, noVendor: true}
		layouts["insd4-"+o] = vlayout{files: with(basic(), member("ws/app/vendor/example.com/dep", "example.com/aaa")),
			uses: inner(o, "./app/vendor/example.com/dep"), replace: depRep, mirrors: []string{"ws/app/vendor"}}
		layouts["vx-"+o] = vlayout{files: with(basic(), map[string]string{"olib/vendorx/go.mod": vmod("example.com/vx"), "olib/vendorx/v.go": "package vx\n"}),
			uses: inner(o, "../olib/vendorx"), replace: depRep, mirrors: []string{"olib/vendor"}}
	}
	// onek's link is made before vendoring: go.work uses ../lnk.
	onek := layouts["onek"]
	writeFiles(t, filepath.Join(T, "v", "onek"), onek.files)
	link(t, "olib", filepath.Join(T, "v", "onek", "lnk"))
	// deep2's olib2 holds only example.com/a/b/c/z.
	built := map[string]string{}
	for name, l := range layouts {
		built[name] = l.build(t, T, name)
	}
	z := "example.com/a/b/c/z/z.go"
	body, err := os.ReadFile(filepath.Join(built["deep2"], "ws", "vendor", filepath.FromSlash(z)))
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, filepath.Join(built["deep2"], "olib2", "vendor"), map[string]string{z: string(body)})

	ok := func(lay string, args string, target string, rel string, matched ...string) vrun {
		r := vrun{lay: lay, args: strings.Fields(args), code: exitOK, target: []string{target}, matched: matched}
		if rel != "" {
			r.locs = [][2]string{{target, rel}}
		}
		return r
	}
	refused := func(lay, args string, named ...string) vrun {
		return vrun{lay: lay, args: strings.Fields(args), code: exitError, has: append([]string{d4}, named...), not: []string{"matches no package"}}
	}
	fails := func(lay, args string, has ...string) vrun {
		return vrun{lay: lay, args: strings.Fields(args), code: exitError, has: has}
	}
	from := func(r vrun, cwd string) vrun { r.cwd, r.gowork = cwd, true; return r }
	not := func(r vrun, s ...string) vrun { r.not = append(r.not, s...); return r }
	ordered := func(r vrun, order []string, once ...string) vrun { r.order, r.once = order, once; return r }
	orders := func(f func(o string) []vrun) []vrun { return append(f("o1"), f("o2")...) }

	const (
		pv  = "../olib/vendor"
		dp  = "example.com/dep/p"
		v1  = "./../olib/vendor/..."
		v6  = "./../olib/vendor/example.com/dep/..."
		v8  = "./../olib/vendor/example.com/dep/q/vendor/..."
		v12 = "./../olib/vendor/example.com/dep/..."
	)
	goRefusesLink := "does not contain modules listed in go.work"
	notListed := "is not a package listed in vendor/modules.txt"
	cases := []vcase{
		{name: "vendor01", runs: []vrun{ok("one", pv+"/...", "vendor:...", v1, dp)},
			screen: "Target\n  vendor:...\n    at " + v1 + "\n\n"},
		{name: "vendor02", runs: []vrun{ok("one", pv+"/example.com/...", "vendor:example.com/...", "./../olib/vendor/example.com/...", dp)}},
		{name: "vendor03", runs: []vrun{ok("one", pv+"/example.com/d...", "vendor:example.com/d...", "./../olib/vendor/example.com/d...", dp)}},
		{name: "vendor04", runs: []vrun{ok("one", pv+"/example.com/dep...", "vendor:example.com/dep...", "./../olib/vendor/example.com/dep...", dp)}},
		{name: "vendor05", runs: []vrun{ok("one", pv+"/.../p", "vendor:.../p", "./../olib/vendor/.../p", dp)}},
		{name: "vendor06", runs: []vrun{ok("one", pv+"/example.com/dep/...", "module:example.com/dep:...", v6, dp)}},
		{name: "vendor07", runs: []vrun{ok("one", pv+"/example.com/dep/p/...", "module:example.com/dep:p/...", "./../olib/vendor/example.com/dep/p/...", dp)}},
		{name: "vendor08", runs: []vrun{ok("one", pv+"/example.com/dep/q/vendor/...", "module:example.com/dep:q/vendor/...", v8, "example.com/dep/q/vendor/example.com/z")}},
		{name: "vendor09", runs: []vrun{ok("one", "../olib/x/vendor/...", "module:example.com/olib:x/vendor/...", "./../olib/x/vendor/...", "example.com/olib/x/vendor/y")}},
		{name: "vendor10", runs: []vrun{ok("two", pv+"/example.com/dep/...", "module:example.com/dep:...", v6, "example.com/dep/sub/s", "example.com/dep/t")}},
		{name: "vendor11", runs: []vrun{ok("two", pv+"/...", "vendor:...", v1, "example.com/dep/sub/s", "example.com/dep/t")},
			screen: "Target\n  vendor:...\n    at " + v1 + "\n\n"},
		{name: "vendor12", runs: []vrun{ok("subonly", pv+"/example.com/dep/...", "vendor:example.com/dep/...", v12, "example.com/dep/sub/s")},
			screen: "Target\n  vendor:example.com/dep/...\n    at " + v12 + "\n\n"},
		{name: "vendor13", runs: []vrun{ok("subonly", pv+"/...", "vendor:...", v1, "example.com/dep/sub/s")}},
		{name: "vendor14", runs: []vrun{ok("split", pv+"/example.com/dep/sub/...", "module:example.com/dep:sub/...", "./../olib/vendor/example.com/dep/sub/...",
			"example.com/dep/sub/s", "example.com/dep/sub/t", "example.com/dep/sub/u")}},
		{name: "vendor15", runs: []vrun{ok("splitonly", pv+"/example.com/dep/sub/...", "module:example.com/dep/sub:...", "./../olib/vendor/example.com/dep/sub/...", "example.com/dep/sub/s")}},
		{name: "vendor16", same: true, runs: []vrun{
			ok("one", pv+"/example.com/dep/...", "module:example.com/dep:...", v6, dp),
			from(ok("one", "./dep/...", "module:example.com/dep:...", v6, dp), "olib/vendor/example.com"),
			from(ok("one", "./example.com/dep/...", "module:example.com/dep:...", v6, dp), "olib/vendor"),
			from(ok("one", "./vendor/example.com/dep/...", "module:example.com/dep:...", v6, dp), "olib"),
		}},
		{name: "vendor17", same: true, runs: []vrun{
			ok("one", pv+"/...", "vendor:...", v1, dp),
			from(ok("one", "./...", "vendor:...", v1, dp), "olib/vendor"),
		}},
		{name: "vendor18", same: true, runs: []vrun{
			ok("subonly", pv+"/example.com/dep/...", "vendor:example.com/dep/...", v12, "example.com/dep/sub/s"),
			from(ok("subonly", "./dep/...", "vendor:example.com/dep/...", v12, "example.com/dep/sub/s"), "olib/vendor/example.com"),
		}},
		{name: "vendor19", same: true, runs: []vrun{
			ok("one", pv+"/example.com/dep/q/vendor/...", "module:example.com/dep:q/vendor/...", v8, "example.com/dep/q/vendor/example.com/z"),
			from(ok("one", "./vendor/...", "module:example.com/dep:q/vendor/...", v8, "example.com/dep/q/vendor/example.com/z"), "olib/vendor/example.com/dep/q"),
			from(ok("one", "./q/vendor/...", "module:example.com/dep:q/vendor/...", v8, "example.com/dep/q/vendor/example.com/z"), "olib/vendor/example.com/dep"),
		}},
		{name: "vendor20", runs: []vrun{
			ok("vend", "../vendor/olib/vendor/...", "vendor:...", "./../vendor/olib/vendor/...", dp),
			ok("vend", "../vendor/olib/vendor/example.com/dep/...", "module:example.com/dep:...", "./../vendor/olib/vendor/example.com/dep/...", dp),
		}},
		{name: "vendor21", runs: []vrun{
			ok("onek", "../lnk/vendor/...", "vendor:...", "./../lnk/vendor/...", dp),
			fails("onek", pv+"/...", goRefusesLink),
		}},
		{name: "vendor22", runs: []vrun{
			{lay: "deep2", args: []string{pv + "/example.com/a/b/...", "../olib2/vendor/example.com/a/b/..."}, code: exitOK,
				target:  []string{"module:example.com/a:b/...", "vendor:example.com/a/b/..."},
				locs:    [][2]string{{"module:example.com/a:b/...", "./../olib/vendor/example.com/a/b/..."}, {"vendor:example.com/a/b/...", "./../olib2/vendor/example.com/a/b/..."}},
				matched: []string{"example.com/a/b/c/z", "example.com/a/b/x", "example.com/a/b/y"}},
			{lay: "one2", args: []string{pv + "/example.com/dep/...", "../olib2/vendor/example.com/dep/..."}, code: exitOK,
				target: []string{"module:example.com/dep:..."},
				locs:   [][2]string{{"module:example.com/dep:...", v6}, {"module:example.com/dep:...", "./../olib2/vendor/example.com/dep/..."}}, matched: []string{dp}},
			{lay: "one2", args: []string{pv + "/...", "../olib2/vendor/..."}, code: exitOK, target: []string{"vendor:..."},
				locs: [][2]string{{"vendor:...", v1}, {"vendor:...", "./../olib2/vendor/..."}}, matched: []string{dp}},
		}},
		{name: "vendor23", skipIf: func(B map[string]string) string {
			if _, err := os.Stat(filepath.Join(B["one"], "olib", "VENDOR")); err != nil {
				return "olib/VENDOR cannot be opened: a case-sensitive file system; the fixed-path case pins the comparison"
			}
			return ""
		}, runs: []vrun{ok("one", "../olib/VENDOR/example.com/dep/...", "module:example.com/olib:VENDOR/example.com/dep/...",
			"./../olib/VENDOR/example.com/dep/...", "example.com/olib/VENDOR/example.com/dep/p")}},
		{name: "vendor24", runs: []vrun{
			fails("one", "vendor:example.com/...", "matches no package"),
			fails("one", "vendor:...", "unanchored wildcard"),
			fails("one", "module:example.com/dep:...", "matches no package"),
			fails("one", "module:example.com/dep:p/...", "matches no package"),
			fails("one", "vendor:example.com/dep/p", "invalid char ':'"),
		}},
		{name: "vendor25", runs: []vrun{
			fails("folder", "./app/vendor:example.com", "invalid char ':'"),
			fails("folder", "./app/vendor:example.com/...", "invalid char ':'"),
			{lay: "folder", cwd: "ws/app", args: []string{"./vendor:example.com"}, code: exitError, has: []string{"invalid char ':'"}},
			{lay: "folder", cwd: "ws/app", args: []string{"./vendor:example.com/..."}, code: exitError, has: []string{"invalid char ':'"}},
		}},
		{name: "vendor26", runs: []vrun{ok("deep", pv+"/example.com/a/b/...", "module:example.com/a:b/...", "./../olib/vendor/example.com/a/b/...",
			"example.com/a/b/c/z", "example.com/a/b/x", "example.com/a/b/y")}},
		{name: "vendor27", runs: []vrun{ok("vlink", pv+"/...", "vendor:...", v1, dp)}},
		{name: "vendor28", runs: []vrun{
			{lay: "inside", args: []string{"./app/vendor/..."}, code: exitOK, target: []string{"./app/vendor/..."}, matched: []string{dp}},
			{lay: "inside", cwd: "ws/app", args: []string{"./vendor/..."}, code: exitOK, target: []string{"./app/vendor/..."}, matched: []string{dp}},
		}},
		{name: "vendor29", runs: []vrun{
			ok("deps", pv+"/example.com/dep/...", "module:example.com/dep:...", v6, dp),
			ok("deps", pv+"/example.com/dep/p", "module:example.com/dep:p", "./../olib/vendor/example.com/dep/p", dp),
		}},
		{name: "vendor30", runs: []vrun{ok("vendored", "../olib/vendored/...", "module:example.com/olib:vendored/...", "./../olib/vendored/...", "example.com/olib/vendored/y")}},
		{name: "vendor31", runs: []vrun{ok("imp", pv+"/example.com/dep/sub/...", "module:example.com/dep/sub:...", "./../olib/vendor/example.com/dep/sub/...", "example.com/dep/sub/s")}},
		{name: "vendor32", runs: orders(func(o string) []vrun {
			return []vrun{
				refused("aaa-"+o, pv+"/example.com/dep/...", pv+"/example.com/dep/..."),
				refused("aaa-"+o, pv+"/example.com/dep/p/...", pv+"/example.com/dep/p/..."),
				not(fails("aaa-"+o, pv+"/...", "target matches no package: "+pv+"/..."), d4),
				not(fails("aaa-"+o, pv+"/example.com/...", "target matches no package: "+pv+"/example.com/..."), d4),
			}
		})},
		{name: "vendor33", runs: orders(func(o string) []vrun {
			return []vrun{refused("zzz-"+o, pv+"/example.com/dep/...", pv+"/example.com/dep/..."),
				refused("zzz-"+o, pv+"/example.com/dep/p/...", pv+"/example.com/dep/p/...")}
		})},
		{name: "vendor34", runs: []vrun{
			ok("nest", "../olib/sub/vendor/...", "vendor:...", "./../olib/sub/vendor/...", dp),
			ok("nest", "../olib/sub/vendor/example.com/dep/...", "module:example.com/dep:...", "./../olib/sub/vendor/example.com/dep/...", dp),
		}},
		{name: "vendor35", runs: []vrun{
			fails("empty", "./app/vendor:example.com/...", "target matches no package"),
			{lay: "empty", cwd: "ws/app", args: []string{"./vendor:example.com/..."}, code: exitError, has: []string{"target matches no package"}},
		}},
		{name: "vendor36", runs: []vrun{
			refused("avd-o2", pv+"/example.com/dep/vendor/...", pv+"/example.com/dep/vendor/..."),
			refused("avd-o2", pv+"/example.com/dep/vendor/example.com/dep/...", pv+"/example.com/dep/vendor/example.com/dep/..."),
			not(fails("avd-o1", pv+"/example.com/dep/vendor/...", notListed), d4),
			not(fails("avd-o1", pv+"/example.com/dep/vendor/example.com/dep/...", notListed), d4),
		}},
		{name: "vendor37", runs: orders(func(o string) []vrun {
			return []vrun{refused("pfx-"+o, pv+"/example.com/dep/...", pv+"/example.com/dep/...")}
		})},
		{name: "vendor38", runs: orders(func(o string) []vrun {
			return []vrun{refused("vroot-"+o, pv+"/...", pv+"/..."), refused("vroot-"+o, pv+"/example.com/dep/...", pv+"/example.com/dep/...")}
		})},
		{name: "vendor39", runs: orders(func(o string) []vrun {
			return []vrun{refused("beside-"+o, pv+"/example.com/other/...", pv+"/example.com/other/..."),
				refused("beside-"+o, pv+"/example.com/...", pv+"/example.com/...")}
		})},
		{name: "vendor40", runs: orders(func(o string) []vrun {
			return []vrun{refused("de-"+o, pv+"/example.com/dep/...", pv+"/example.com/dep/...")}
		})},
		{name: "vendor41", runs: []vrun{
			ok("gomodx", pv+"/example.com/other/...", "module:example.com/other:...", "./../olib/vendor/example.com/other/...", "example.com/other/q"),
			not(fails("gomodx", pv+"/example.com/dep/p/...", "does not contain modules listed in go.work"), d4),
		}},
		{name: "vendor42", runs: []vrun{
			ok("aaa-o1", in, "module:example.com/aaa:.", "./../olib/vendor/example.com/dep", "example.com/aaa"),
			ok("aaa-o2", in, "module:example.com/aaa:.", "./../olib/vendor/example.com/dep", "example.com/aaa"),
			ok("aaa-o1", in+"/p", "module:example.com/dep:p", "./../olib/vendor/example.com/dep/p", dp),
			ok("aaa-o2", in+"/p", "module:example.com/aaa:p", "./../olib/vendor/example.com/dep/p", "example.com/aaa/p"),
		}},
		{name: "vendor43", runs: []vrun{
			ok("avd-o2", in+"/vendor/example.com/dep/p", "module:example.com/dep:p", "./../olib/vendor/example.com/dep/vendor/example.com/dep/p", dp),
			not(fails("avd-o1", in+"/vendor/example.com/dep/p", notListed), d4),
		}},
		{name: "vendor44", runs: orders(func(o string) []vrun {
			return []vrun{ok("sib-"+o, "../olib2/vendor/...", "vendor:...", "./../olib2/vendor/...", dp),
				ok("sib-"+o, "../olib2/vendor/example.com/dep/...", "module:example.com/dep:...", "./../olib2/vendor/example.com/dep/...", dp)}
		})},
		{name: "vendor45", runs: orders(func(o string) []vrun {
			return []vrun{ok("nestv-"+o, pv+"/...", "vendor:...", v1, dp), ok("nestv-"+o, pv+"/example.com/dep/...", "module:example.com/dep:...", v6, dp)}
		})},
		{name: "vendor46", runs: orders(func(o string) []vrun {
			return []vrun{ok("aaa-"+o, "../olib/...", "module:example.com/olib:...", "./../olib/...", "example.com/olib")}
		})},
		{name: "vendor47", runs: []vrun{
			{lay: "insd4-o1", args: []string{"./app/vendor/example.com/dep/..."}, code: exitOK, target: []string{"./app/vendor/example.com/dep/..."},
				matched: []string{"example.com/aaa", dp}},
			{lay: "insd4-o2", args: []string{"./app/vendor/example.com/dep/..."}, code: exitOK, target: []string{"./app/vendor/example.com/dep/..."},
				matched: []string{"example.com/aaa", "example.com/aaa/p"}},
		}},
		{name: "vendor48", runs: []vrun{
			ok("gomodx", pv+"/...", "vendor:...", v1, "example.com/other/q"),
			ok("gomodx", pv+"/example.com/...", "vendor:example.com/...", "./../olib/vendor/example.com/...", "example.com/other/q"),
		}},
		{name: "vendor49", runs: []vrun{
			ok("novend-o2", in+"/...", "module:example.com/aaa:...", "./../olib/vendor/example.com/dep/...", "example.com/aaa", "example.com/aaa/p"),
			ok("novend-o2", in+"/p/...", "module:example.com/aaa:p/...", "./../olib/vendor/example.com/dep/p/...", "example.com/aaa/p"),
			not(fails("novend-o1", in+"/...", "without -mod=vendor"), d4),
			not(fails("novend-o1", in+"/p/...", "without -mod=vendor"), d4),
		}},
		{name: "vendor50", runs: []vrun{
			ok("pfx-o1", in, "module:example.com:.", "./../olib/vendor/example.com/dep", "example.com"),
			ok("pfx-o2", in, "module:example.com:.", "./../olib/vendor/example.com/dep", "example.com"),
			ok("pfx-o1", in+"/p", "module:example.com/dep:p", "./../olib/vendor/example.com/dep/p", dp),
			ok("pfx-o2", in+"/p", "module:example.com:p", "./../olib/vendor/example.com/dep/p", "example.com/p"),
		}},
		{name: "vendor51", runs: orders(func(o string) []vrun {
			return []vrun{ok("vx-"+o, pv+"/...", "vendor:...", v1, dp), ok("vx-"+o, pv+"/example.com/dep/...", "module:example.com/dep:...", v6, dp)}
		})},
		{name: "vendor52", runs: orders(func(o string) []vrun {
			return []vrun{
				not(fails("aaa-"+o, in+"/... "+pv+"/...", "target matches no package: "+pv+"/..."), d4),
				not(fails("aaa-"+o, pv+"/... "+in+"/...", "target matches no package: "+pv+"/..."), d4),
			}
		})},
		{name: "vendor53", runs: orders(func(o string) []vrun {
			return []vrun{
				not(refused("aaa-"+o, "--config nosuch.json "+in+"/...", in+"/..."), "no such file"),
				not(fails("aaa-"+o, "--config nosuch.json "+pv+"/...", "target matches no package: "+pv+"/..."), d4),
			}
		})},
		{name: "vendor54", runs: orders(func(o string) []vrun {
			return []vrun{not(refused("aaa-"+o, in+"/... ../olib/...", in+"/..."), "../olib/..."),
				not(refused("aaa-"+o, "../olib/... "+in+"/...", in+"/..."), "../olib/...")}
		})},
		{name: "vendor55", runs: []vrun{
			ordered(not(fails("avd-o1", in+"/... "+pv+"/... "+in+"/vendor/...", "target matches no package: "+pv+"/...", notListed), d4),
				[]string{"target matches no package: " + pv + "/...", notListed}, "go list -pgo=off"),
			ordered(not(fails("avd-o1", in+"/vendor/... "+pv+"/... "+in+"/...", "target matches no package: "+pv+"/...", notListed), d4),
				[]string{"target matches no package: " + pv + "/...", notListed}, "go list -pgo=off"),
		}},
		{name: "vendor56", runs: orders(func(o string) []vrun {
			return []vrun{ordered(refused("aaa-"+o, in+"/... "+in+"/p/...", in+"/...", in+"/p/..."), nil, d4)}
		})},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.skipIf != nil {
				if why := c.skipIf(built); why != "" {
					t.Skip(why)
				}
			}
			var docs []string
			for _, r := range c.runs {
				B := built[r.lay]
				cwd := filepath.Join(B, "ws")
				if r.cwd != "" {
					cwd = filepath.Join(B, filepath.FromSlash(r.cwd))
				}
				gowork := ""
				if r.gowork {
					gowork = filepath.Join(B, "ws", "go.work")
				}
				t.Setenv("GOWORK", gowork)
				code, out, errb := fx.run(t, cwd, append([]string{"surface", "--json"}, r.args...)...)
				what := r.lay + " " + strings.Join(r.args, " ")
				if code != r.code {
					t.Errorf("%s: exit %d, want %d\nstderr: %s", what, code, r.code, errb)
					continue
				}
				if code != exitOK {
					if out != "" {
						t.Errorf("%s: standard output %q, want none", what, out)
					}
					for _, h := range r.has {
						if !strings.Contains(errb, h) {
							t.Errorf("%s: standard error lacks %q:\n%s", what, h, errb)
						}
					}
					for _, n := range r.not {
						if strings.Contains(errb, n) {
							t.Errorf("%s: standard error holds %q:\n%s", what, n, errb)
						}
					}
					for i := 1; i < len(r.order); i++ {
						if a, b := strings.Index(errb, r.order[i-1]), strings.Index(errb, r.order[i]); a < 0 || b < 0 || a > b {
							t.Errorf("%s: standard error does not hold %q before %q:\n%s", what, r.order[i-1], r.order[i], errb)
						}
					}
					for _, o := range r.once {
						if n := strings.Count(errb, o); n != 1 {
							t.Errorf("%s: standard error holds %q %d times, want once:\n%s", what, o, n, errb)
						}
					}
					continue
				}
				doc := decode(t, out)
				eq(t, what+": target", doc["target"], r.target)
				locs := []any{}
				for _, l := range r.locs {
					locs = append(locs, map[string]any{"target": l[0], "relative_path": l[1]})
				}
				eq(t, what+": target_locations", doc["target_locations"], locs)
				eq(t, what+": matched_packages", doc["matched_packages"], r.matched)
				docs = append(docs, out)
			}
			if c.same {
				for i := 1; i < len(docs); i++ {
					if !bytes.Equal([]byte(docs[i]), []byte(docs[0])) {
						t.Errorf("document %d differs from the first", i+1)
					}
				}
			}
			if c.screen != "" {
				r := c.runs[0]
				t.Setenv("GOWORK", "")
				code, out, errb := fx.run(t, filepath.Join(built[r.lay], "ws"), append([]string{"surface"}, r.args...)...)
				mustExit(t, code, exitOK, errb)
				if !strings.Contains(out, c.screen) {
					t.Errorf("the screen lacks\n%s\nin\n%s", c.screen, out)
				}
			}
		})
	}
}

// prefixed is each of dirs below dir.
func prefixed(dir string, dirs []string) []string {
	out := make([]string, len(dirs))
	for i, d := range dirs {
		out[i] = dir + "/" + d
	}
	return out
}
