package collect

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// d43 reports whether err is the D43 refusal naming exactly names.
func d43(err error, names ...string) bool {
	return err != nil && strings.HasPrefix(err.Error(), "GOFLAGS sets "+strings.Join(names, ", ")+", which DepMag refuses at any value")
}

// d44 reports whether err is the D44 refusal with verb, at entry as the
// overlay spells it.
func d44(err error, verb, entry string) bool {
	return err != nil && strings.HasPrefix(err.Error(), "the -overlay named in GOFLAGS "+verb+" the -modfile named in GOFLAGS, ") &&
		strings.Contains(err.Error(), ", at "+entry+"; ")
}

// ranOnly reports the commands a loggingGo log holds, and whether they are
// exactly want.
func ranOnly(t *testing.T, log string, want ...string) ([]string, bool) {
	t.Helper()
	var saw []string
	if _, err := os.Stat(log); err == nil {
		for _, run := range goflagsLog(t, log) {
			saw = append(saw, run.cmd)
		}
	}
	return saw, slices.Equal(saw, want)
}

func resetLog(t *testing.T, log string) {
	t.Helper()
	if err := os.Remove(log); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

// DEFECTS.md D43, the owner's ruling of 2026-12-20: -race in GOFLAGS, from
// the process or from a GOENV file written by `go env -w`, ends the run
// before any package is loaded: environment discovery alone runs. At 6cd25c4
// it was dropped and the collection succeeded.
func TestARefusedGoflagsEntryLoadsNoPackage(t *testing.T) {
	log := loggingGo(t)
	dir := fixture(t, "twotargets")
	goenv := filepath.Join(t.TempDir(), "env")
	writeFiles(t, filepath.Dir(goenv), map[string]string{"env": "GOFLAGS=-race\n"})
	for _, tc := range []struct{ name, goflags, goenv string }{
		{"process GOFLAGS", "-race", "off"},
		{"go env -w", "", goenv},
	} {
		resetLog(t, log)
		t.Setenv("GOENV", tc.goenv)
		t.Setenv("GOFLAGS", tc.goflags)
		if tc.goflags == "" {
			os.Unsetenv("GOFLAGS")
		}
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/alpha"}})
		if res != nil || !d43(err, "-race") {
			t.Errorf("%s: result %v, error %v; want the D43 refusal naming -race", tc.name, res != nil, err)
		}
		if saw, ok := ranOnly(t, log, "env"); !ok {
			t.Errorf("%s: the Go command ran %q, want environment discovery alone", tc.name, saw)
		}
	}
}

// modfileOverlayModule is modfileModule at root/m, with rep.mod (go.mod's
// ./depA) and other/go.mod (a copy of go.mod) beside it, and link root/lnk
// -> m. Under -modfile=alt/alt.mod the graph reaches example.com/m/lib; under
// rep.mod it does not.
func modfileOverlayModule(t *testing.T) (base, m string) {
	t.Helper()
	base = canonical(t, t.TempDir())
	m = filepath.Join(base, "m")
	writeModfileModule(t, m)
	writeFiles(t, m, map[string]string{
		"rep.mod":      modReplacing("./depA"),
		"other/go.mod": modReplacing("./depA"),
		"alt_main.go":  "package main\n\nfunc main() {}\n",
		"sub/keep":     "",
	})
	symlink(t, "m", filepath.Join(base, "lnk"))
	return base, m
}

// overlayCase is one run: from m/dir, GOFLAGS -modfile=modfile (none when
// empty) and an -overlay whose Replace map is replace, written outside m.
// ROOT in a key, a replacement or the -modfile is m; LNK is base/lnk; BASE
// is base.
type overlayCase struct {
	name, dir, modfile string
	replace            map[string]string
}

func (c overlayCase) run(t *testing.T, base, m, extra string) (*Result, error) {
	t.Helper()
	sub := func(s string) string {
		return strings.NewReplacer("ROOT", m, "LNK", filepath.Join(base, "lnk"), "BASE", base).Replace(s)
	}
	body := `{"Replace":{`
	keys := make([]string, 0, len(c.replace))
	for k := range c.replace {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for i, k := range keys {
		if i > 0 {
			body += ","
		}
		body += jsonString(filepath.FromSlash(sub(k))) + ":" + jsonString(filepath.FromSlash(sub(c.replace[k])))
	}
	body += `}}`
	ov := filepath.Join(t.TempDir(), "ov.json")
	writeFiles(t, filepath.Dir(ov), map[string]string{"ov.json": body})
	goflags := extra + "-overlay=" + ov
	if c.modfile != "" {
		goflags += " -modfile=" + filepath.FromSlash(sub(c.modfile))
	}
	t.Setenv("GOFLAGS", goflags)
	dir := m
	if c.dir != "" {
		dir = filepath.Join(m, c.dir)
	}
	pattern := "./cmd/app"
	if c.dir == "sub" {
		pattern = "../cmd/app"
	}
	return Collect(Options{Dir: dir, Patterns: []string{pattern}})
}

// DEFECTS.md D44, the owner's rulings of 2026-12-20: an -overlay under which
// the Go command's lookup finds the active -modfile replaced or deleted, by
// an entry for it or for a directory above it, is refused with exit 2 before
// any package is loaded, with DepMag's own diagnostic naming the entry and
// whether it replaces or deletes. Each spelling here is one the Go command
// applies (measured on go1.27.1 darwin/arm64): relative, absolute, unclean,
// trailing-slash and linked keys, from a subdirectory, an absolute or
// unclean -modfile, a -modfile named go.mod, the file replaced by itself, a
// directory above it deleted, replaced by a file or by "/", and the
// ancestor-ordering cases in which the entry immediately before the
// -modfile in the Go command's order is a directory above it. At 6cd25c4
// every replacement was applied with the -modfile on disk recorded, and every
// deletion reached `go list`, whose own error was reported.
func TestAnOverlayReplacingOrDeletingTheModfileIsRefused(t *testing.T) {
	log := loggingGo(t)
	t.Setenv("GOWORK", "off")
	const mf = "alt/alt.mod"
	cases := []struct {
		overlayCase
		verb, entry string
	}{
		{overlayCase{"relative key", "", mf, map[string]string{"alt/alt.mod": "rep.mod"}}, "replaces", "alt/alt.mod"},
		{overlayCase{"absolute key", "", mf, map[string]string{"ROOT/alt/alt.mod": "ROOT/rep.mod"}}, "replaces", "ROOT/alt/alt.mod"},
		{overlayCase{"unclean absolute key", "", mf, map[string]string{"ROOT/./alt/../alt/alt.mod": "rep.mod"}}, "replaces", "ROOT/./alt/../alt/alt.mod"},
		{overlayCase{"unclean relative key", "", mf, map[string]string{"./alt//alt.mod": "rep.mod"}}, "replaces", "./alt//alt.mod"},
		{overlayCase{"trailing slash", "", mf, map[string]string{"alt/alt.mod/": "rep.mod"}}, "replaces", "alt/alt.mod/"},
		{overlayCase{"from a subdirectory", "sub", "../alt/alt.mod", map[string]string{"../alt/alt.mod": "../rep.mod"}}, "replaces", "../alt/alt.mod"},
		{overlayCase{"from a subdirectory, absolute key", "sub", "../alt/alt.mod", map[string]string{"ROOT/alt/alt.mod": "ROOT/rep.mod"}}, "replaces", "ROOT/alt/alt.mod"},
		{overlayCase{"absolute -modfile", "", "ROOT/alt/alt.mod", map[string]string{"alt/alt.mod": "rep.mod"}}, "replaces", "alt/alt.mod"},
		{overlayCase{"unclean -modfile", "", "./alt/../alt/alt.mod", map[string]string{"alt/alt.mod": "rep.mod"}}, "replaces", "alt/alt.mod"},
		{overlayCase{"linked -modfile and key", "", "LNK/alt/alt.mod", map[string]string{"LNK/alt/alt.mod": "rep.mod"}}, "replaces", "LNK/alt/alt.mod"},
		{overlayCase{"replaced by itself", "", mf, map[string]string{"alt/alt.mod": "alt/alt.mod"}}, "replaces", "alt/alt.mod"},
		{overlayCase{"-modfile named go.mod", "", "go.mod", map[string]string{"go.mod": "rep.mod"}}, "replaces", "go.mod"},
		{overlayCase{"-modfile other/go.mod", "", "other/go.mod", map[string]string{"other/go.mod": "rep.mod"}}, "replaces", "other/go.mod"},
		{overlayCase{"deleted", "", mf, map[string]string{"alt/alt.mod": ""}}, "deletes", "alt/alt.mod"},
		{overlayCase{"deleted, absolute key", "", mf, map[string]string{"ROOT/alt/alt.mod": ""}}, "deletes", "ROOT/alt/alt.mod"},
		{overlayCase{"directory above deleted", "", mf, map[string]string{"alt": ""}}, "deletes", "alt"},
		{overlayCase{"directory above replaced by a file", "", mf, map[string]string{"alt": "rep.mod"}}, "deletes", "alt"},
		{overlayCase{"directory above, unclean key", "", mf, map[string]string{"./alt/": ""}}, "deletes", "./alt/"},
		{overlayCase{"directory above, absolute key", "", mf, map[string]string{"ROOT/alt": ""}}, "deletes", "ROOT/alt"},
		{overlayCase{"directory above, from a subdirectory", "sub", "../alt/alt.mod", map[string]string{"../alt": ""}}, "deletes", "../alt"},
		{overlayCase{"directory above, an entry after the -modfile", "", mf, map[string]string{"alt": "", "alt/zzz.txt": "rep.mod"}}, "deletes", "alt"},
		{overlayCase{"directory above, a sibling sorting after it", "", mf, map[string]string{"alt": "", "alt.d/x": "rep.mod"}}, "deletes", "alt"},
		{overlayCase{"directory above, raw spellings in another order", "", mf, map[string]string{"alt": "", "./alt/zzz.txt": "rep.mod", "./b": "rep.mod"}}, "deletes", "alt"},
		{overlayCase{"directory above replaced by /", "", mf, map[string]string{"alt": "/"}}, "replaces", "alt"},
		{overlayCase{"the file's own entry beside its directory's", "", mf, map[string]string{"alt": "", "alt/alt.mod": "rep.mod"}}, "replaces", "alt/alt.mod"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			base, m := modfileOverlayModule(t)
			resetLog(t, log)
			res, err := c.run(t, base, m, "")
			entry := filepath.FromSlash(strings.NewReplacer("ROOT", m, "LNK", filepath.Join(base, "lnk")).Replace(c.entry))
			if res != nil || !d44(err, c.verb, entry) {
				t.Errorf("result %v, error %v; want the D44 refusal: %s, at %s", res != nil, err, c.verb, entry)
			}
			if saw, ok := ranOnly(t, log, "env"); !ok {
				t.Errorf("the Go command ran %q, want environment discovery alone", saw)
			}
		})
	}

	// D44's own record (DEFECTS.md D44): the -modfile and its replacement
	// outside the analysis root, both named absolutely.
	t.Run("outside the root", func(t *testing.T) {
		base, m := modfileOverlayModule(t)
		writeFiles(t, base, map[string]string{"out/disk.mod": modReplacing("./depA"), "out/repl.mod": modReplacing("./depB")})
		resetLog(t, log)
		res, err := overlayCase{"", "", "BASE/out/disk.mod", map[string]string{"BASE/out/disk.mod": "BASE/out/repl.mod"}}.run(t, base, m, "")
		if entry := filepath.Join(base, "out", "disk.mod"); res != nil || !d44(err, "replaces", entry) {
			t.Errorf("result %v, error %v; want the D44 refusal at %s", res != nil, err, entry)
		}
	})
}

// The nearest overlays the D44 guard leaves alone (the owner's rulings of
// 2026-12-20): where the Go command still reads the original -modfile,
// DepMag applies the overlay and records that -modfile. A key through a
// link or in another letter case, an entry below the -modfile, a key joined
// to another directory, a directory that is not above it by whole elements,
// a directory above it with another entry between the two in the Go
// command's order, or one whose entry below the -modfile comes first, and a
// replacement by "/", which is a directory to the Go command. Beside them,
// an overlay of source files only, which changes the graph, and one
// replacing go.mod while the -modfile is in effect, which does not. At
// 6cd25c4 the "/" replacement was read by `go mod edit` and refused ("is a
// directory"); the rest passed there as here.
func TestAnOverlayTheModfileGuardLeavesAlone(t *testing.T) {
	t.Setenv("GOWORK", "off")
	const mf = "alt/alt.mod"
	altDigest := fileDigest(modReplacing("./depB"))
	for _, c := range []overlayCase{
		{"key through a link", "", mf, map[string]string{"LNK/alt/alt.mod": "rep.mod"}},
		{"key in another letter case", "", mf, map[string]string{"ALT/alt.mod": "rep.mod"}},
		{"entry below the -modfile, deleted", "", mf, map[string]string{"alt/alt.mod/x": ""}},
		{"entry below the -modfile, replaced", "", mf, map[string]string{"alt/alt.mod/x": "rep.mod"}},
		{"key joined to another directory", "sub", "../alt/alt.mod", map[string]string{"alt/alt.mod": "../rep.mod"}},
		{"not above by whole elements: alt/alt", "", mf, map[string]string{"alt/alt": ""}},
		{"not above by whole elements: al", "", mf, map[string]string{"al": ""}},
		{"directory above, an entry between", "", mf, map[string]string{"alt": "", "alt/aaa.txt": "rep.mod"}},
		{"directory above, a deletion between", "", mf, map[string]string{"alt": "", "alt/aaa.txt": ""}},
		{"directory above replaced, a deletion between", "", mf, map[string]string{"alt": "rep.mod", "alt/aaa.txt": ""}},
		{"directory above, alt/alt/x between", "", mf, map[string]string{"alt": "", "alt/alt/x": "rep.mod"}},
		{"directory above, ./alt/aaa.txt between", "", mf, map[string]string{"alt": "", "./alt/aaa.txt": "rep.mod"}},
		{"directory above, an entry below the -modfile first", "", mf, map[string]string{"alt": "", "alt/alt.mod/x": ""}},
		{"directory above, a replacement below the -modfile first", "", mf, map[string]string{"alt": "", "alt/alt.mod/x": "rep.mod"}},
		{"replaced by /", "", mf, map[string]string{"alt/alt.mod": "/"}},
		{"go.mod replaced beside the -modfile", "", mf, map[string]string{"go.mod": "rep.mod"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			base, m := modfileOverlayModule(t)
			res, err := c.run(t, base, m, "")
			if err != nil {
				t.Fatalf("%v; want the overlay applied and the -modfile read", err)
			}
			if !loaded(res)["example.com/m/lib"] {
				t.Error("example.com/m/lib not loaded: the -modfile alt/alt.mod was not the file read")
			}
			if f := res.Context.ModFile; f == nil || f.Digest != altDigest {
				t.Errorf("recorded -modfile %+v, want alt/alt.mod's digest", f)
			}
		})
	}

	t.Run("source files only", func(t *testing.T) {
		base, m := modfileOverlayModule(t)
		res, err := overlayCase{"", "", mf, map[string]string{"cmd/app/main.go": "alt_main.go"}}.run(t, base, m, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := loaded(res); got["example.com/dep"] || got["example.com/m/lib"] {
			t.Errorf("the overlay of main.go was not applied: dep %v, lib %v", got["example.com/dep"], got["example.com/m/lib"])
		}
		if f := res.Context.ModFile; f == nil || f.Digest != altDigest || res.Context.Overlay == nil {
			t.Errorf("recorded -modfile %+v, overlay %+v; want alt/alt.mod's digest and the overlay", f, res.Context.Overlay)
		}
	})

	// D46's supported side, unchanged: with no -modfile, an -overlay
	// replacing go.mod by an existing file is applied.
	t.Run("go.mod replaced, no -modfile", func(t *testing.T) {
		base, m := modfileOverlayModule(t)
		res, err := overlayCase{"", "", "", map[string]string{"go.mod": "alt/alt.mod"}}.run(t, base, m, "")
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] || res.Context.ModFile != nil {
			t.Errorf("lib loaded %v, -modfile %+v; want the replacement applied and no -modfile", loaded(res)["example.com/m/lib"], res.Context.ModFile)
		}
	})
}

// The owner's order of 2026-12-20: where an overlay meets both D46's guard
// and the D44 guard, D46's diagnostic is reported, here with the D44 entry
// sorting first; and the D43 refusal comes before either. At 6cd25c4 the
// first two passed as here, and the -race rows reported D46 or applied the
// replacement.
func TestTheOverlayGuardsAndTheRefusalAreOrdered(t *testing.T) {
	t.Setenv("GOWORK", "off")
	const mf = "alt/alt.mod"
	for _, tc := range []struct {
		c     overlayCase
		extra string
		want  func(error) bool
	}{
		{overlayCase{"-modfile other/go.mod deleted", "", "other/go.mod", map[string]string{"other/go.mod": ""}}, "",
			func(err error) bool {
				return err != nil && strings.Contains(err.Error(), "the -overlay named in GOFLAGS deletes go.mod")
			}},
		{overlayCase{"D44 entry first, go.mod deleted", "", mf, map[string]string{"alt/alt.mod": "rep.mod", "go.mod": ""}}, "",
			func(err error) bool {
				return err != nil && strings.Contains(err.Error(), "the -overlay named in GOFLAGS deletes go.mod")
			}},
		{overlayCase{"-race beside D44", "", mf, map[string]string{"alt/alt.mod": "rep.mod"}}, "-race ",
			func(err error) bool { return d43(err, "-race") }},
		{overlayCase{"-race beside D46", "", mf, map[string]string{"go.mod": ""}}, "-race ",
			func(err error) bool { return d43(err, "-race") }},
	} {
		t.Run(tc.c.name, func(t *testing.T) {
			base, m := modfileOverlayModule(t)
			res, err := tc.c.run(t, base, m, tc.extra)
			if res != nil || !tc.want(err) {
				t.Errorf("result %v, error %v", res != nil, err)
			}
		})
	}
}

// The owner's decisions of 2026-12-20 on a repository with a vendor
// directory, on copies of the committed `vendored` fixture. Vendor-mode
// detection runs before Resolve. When it fails, its error comes first: an
// unreadable or unparsable -modfile, the overlay's replacement of the
// -modfile or of go.mod, and a vendor/modules.txt that cannot be read (here
// a directory, which no file mode or user can make readable). When GOFLAGS
// fails validation, detection ignores its -modfile and -overlay, so the
// validation error comes first unless detection fails on its usual inputs.
// Once detection succeeds, the agreed order applies: D43 before an
// unreadable -overlay, before D46 and before D44, and a missing modules.txt
// is no failure. At 6cd25c4 the earlier detection-first and validation-first
// rows passed as here; the two rows with a byte that is not UTF-8 in a flag
// name failed there, as did each D43 row and the D44 row, reporting another
// error or none.
func TestTheRefusalsOnAVendoredRepositoryFollowDetection(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOENV", "off")
	detection := func(s string) func(error) bool {
		return func(err error) bool { return err != nil && strings.Contains(err.Error(), s) }
	}
	isD43 := func(err error) bool { return d43(err, "-race") }
	for _, tc := range []struct {
		name, goflags string
		modules       string // "", "dir" or "missing"
		want          func(error) bool
	}{
		{"unreadable -modfile", "-race -modfile=missing.mod", "", detection("go mod edit -json missing.mod")},
		{"unparsable -modfile", "-race -modfile=bad.mod", "", detection("errors parsing bad.mod")},
		{"-modfile replaced by a missing file", "-race -modfile=alt.mod -overlay=ROOT/ovmissing.json", "", detection("go mod edit -json missing.mod")},
		{"go.mod replaced by a missing file", "-race -overlay=ROOT/ovgomissing.json", "", detection("go mod edit -json missing.mod")},
		{"go.mod replaced by an unparsable file", "-race -overlay=ROOT/ovgobad.json", "", detection("errors parsing bad.mod")},
		{"modules.txt unreadable", "-race", "dir", detection("vendor/modules.txt could not be read to detect vendor mode")},
		{"invalid GOFLAGS, modules.txt unreadable", "-race foo -modfile=missing.mod", "dir", detection("vendor/modules.txt could not be read to detect vendor mode")},
		{"invalid GOFLAGS ignores the -modfile", "-race foo -modfile=missing.mod", "", detection(`GOFLAGS entry "foo" is not a flag`)},
		{"invalid GOFLAGS ignores the -overlay", "-race foo -overlay=ROOT/ovgomissing.json", "", detection(`GOFLAGS entry "foo" is not a flag`)},
		{"a vertical tab in a flag name ignores the -modfile", "-race -a\vb -modfile=missing.mod", "", detection("its name holds an invisible character")},
		// Through go env -json, which prints the byte as U+FFFD (the owner's
		// ruling of 2026-12-21, DEFECTS.md D47).
		{"a byte that is not UTF-8 in a flag name, beside -race", "-race -a\xffb", "", detection("a byte that is not UTF-8 or U+FFFD")},
		{"a byte that is not UTF-8 in a flag name, alone", "-a\xffb", "", detection("a byte that is not UTF-8 or U+FFFD")},
		{"-race", "-race", "", isD43},
		{"-race, readable -modfile", "-race -modfile=alt.mod", "", isD43},
		{"-race, unreadable -overlay", "-race -overlay=ROOT/missing.json", "", isD43},
		{"-race beside D46", "-race -overlay=ROOT/ovgodelete.json", "", isD43},
		{"-race beside D44", "-race -modfile=alt.mod -overlay=ROOT/ovalt.json", "", isD43},
		{"-race, modules.txt missing", "-race", "missing", isD43},
		{"D44 after detection", "-modfile=alt.mod -overlay=ROOT/ovalt.json", "", func(err error) bool { return d44(err, "replaces", "alt.mod") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := copyFixture(t, "vendored")
			goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
			if err != nil {
				t.Fatal(err)
			}
			writeFiles(t, root, map[string]string{
				"alt.mod": string(goMod), "alt2.mod": string(goMod), "bad.mod": "garbage(\n",
				"ovmissing.json":   `{"Replace":{"alt.mod":"missing.mod"}}`,
				"ovgomissing.json": `{"Replace":{"go.mod":"missing.mod"}}`,
				"ovgobad.json":     `{"Replace":{"go.mod":"bad.mod"}}`,
				"ovgodelete.json":  `{"Replace":{"go.mod":""}}`,
				"ovalt.json":       `{"Replace":{"alt.mod":"alt2.mod"}}`,
			})
			modules := filepath.Join(root, "vendor", "modules.txt")
			switch tc.modules {
			case "dir":
				if err := os.Remove(modules); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(modules, 0o755); err != nil {
					t.Fatal(err)
				}
			case "missing":
				if err := os.Remove(modules); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("GOFLAGS", strings.ReplaceAll(tc.goflags, "ROOT", root))
			res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/v"}})
			if res != nil || !tc.want(err) {
				t.Errorf("GOFLAGS=%q: result %v, error %v", tc.goflags, res != nil, err)
			}
		})
	}
}

// vendorRefusal reports whether err is the refusal of an overlay entry at or
// below the analysis root's vendor directory, at entry as spelled.
func vendorRefusal(err error, entry string) bool {
	return err != nil && strings.HasPrefix(err.Error(), "the -overlay named in GOFLAGS has an entry at or below "+
		"the vendor directory of the analysis root, at "+entry+"; ")
}

// The owner's ruling of 2026-12-20 on the semantic review of rel2's repairs:
// an -overlay with any entry at or below the analysis root's vendor directory
// is refused with exit 2 before any package is loaded, vendor matched as a
// whole path element after the Go command's normalization of overlay keys.
// DepMag detects vendor mode from vendor/ on disk while the Go command reads
// it through the overlay; measured by that review, an overlay marking
// vendor/modules.txt as a workspace's had the Go command load in readonly
// mode while DepMag recorded vendor mode and a vendored graph, exit 0.
// Refused: the marker replaced, vendor/ deleted, and vendor/ created where
// there is none, also as an absolute and an unclean key. Applied: a source
// overlay under the sibling vendor-tools/. The order: a failed detection and
// the D43 refusal first, then D46, then this refusal, then D44; D46's
// check of go.mod and go.work entries comes first even where discovery stays
// unchanged (the owner's ruling of 2026-12-21). At 6cd25c4 each refused case
// was applied, and of the four original order rows two failed there ("D43
// first" and "it before D44", both with no error) while two passed ("a failed
// detection first" and "D46 before it" already gave the error they expect).
func TestAnOverlayAtOrBelowVendorIsRefused(t *testing.T) {
	log := loggingGo(t)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOENV", "off")
	vendored := func(t *testing.T) string {
		root := copyFixture(t, "vendored")
		goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		writeFiles(t, root, map[string]string{
			"alt.mod": string(goMod), "alt2.mod": string(goMod),
			"ws.txt": "## workspace\n", "tools.go": "package main\n",
		})
		return root
	}
	overlay := func(t *testing.T, root string, replace map[string]string) string {
		body := `{"Replace":{`
		keys := make([]string, 0, len(replace))
		for k := range replace {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for i, k := range keys {
			if i > 0 {
				body += ","
			}
			body += jsonString(filepath.FromSlash(strings.ReplaceAll(k, "ROOT", root))) + ":" +
				jsonString(filepath.FromSlash(strings.ReplaceAll(replace[k], "ROOT", root)))
		}
		ov := filepath.Join(t.TempDir(), "ov.json")
		writeFiles(t, filepath.Dir(ov), map[string]string{"ov.json": body + `}}`})
		return ov
	}

	for _, c := range []struct {
		name    string
		replace map[string]string
		entry   string
	}{
		{"the marker replaced", map[string]string{"vendor/modules.txt": "ws.txt"}, "vendor/modules.txt"},
		{"vendor deleted", map[string]string{"vendor": ""}, "vendor"},
		{"absolute key", map[string]string{"ROOT/vendor/modules.txt": "ws.txt"}, "ROOT/vendor/modules.txt"},
		{"unclean key", map[string]string{"./cmd/../vendor//modules.txt": "ws.txt"}, "./cmd/../vendor//modules.txt"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := vendored(t)
			resetLog(t, log)
			t.Setenv("GOFLAGS", "-overlay="+overlay(t, root, c.replace))
			res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/v"}})
			entry := filepath.FromSlash(strings.ReplaceAll(c.entry, "ROOT", root))
			if res != nil || !vendorRefusal(err, entry) {
				t.Errorf("result %v, error %v; want the refusal at %s", res != nil, err, entry)
			}
			if saw, ok := ranOnly(t, log, "env", "mod"); !ok {
				t.Errorf("the Go command ran %q, want environment discovery and detection's read alone", saw)
			}
		})
	}

	t.Run("vendor created", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{"x.go": "package x\n"})
		resetLog(t, log)
		t.Setenv("GOFLAGS", "-overlay="+overlay(t, root, map[string]string{"vendor/modules.txt": "x.go"}))
		res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
		if res != nil || !vendorRefusal(err, filepath.FromSlash("vendor/modules.txt")) {
			t.Errorf("result %v, error %v; want the refusal", res != nil, err)
		}
		if saw, ok := ranOnly(t, log, "env"); !ok {
			t.Errorf("the Go command ran %q, want environment discovery alone", saw)
		}
	})

	t.Run("a sibling vendor-tools is applied", func(t *testing.T) {
		root := vendored(t)
		t.Setenv("GOFLAGS", "-overlay="+overlay(t, root, map[string]string{"vendor-tools/t.go": "tools.go"}))
		res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/v"}})
		if err != nil || res.Context.Mode != "vendor" || res.Context.Overlay == nil {
			t.Fatalf("error %v; want the overlay applied in vendor mode", err)
		}
	})

	// The guard's path handling, run from cmd/ below the analysis root. A
	// relative key is joined to the Go command's directory, not to the
	// analysis root: ../vendor/modules.txt names the root's marker and is
	// refused, while vendor/modules.txt names cmd/vendor/modules.txt, which is
	// not below the root's vendor directory, and passes the guard. An
	// absolute key is cleaned before the comparison, so ROOT/cmd/../vendor/
	// is below vendor. A vendored source file in an existing vendor/ tree is
	// refused like the marker.
	for _, c := range []struct {
		name    string
		replace map[string]string
		entry   string
	}{
		{"from cmd, ../vendor", map[string]string{"../vendor/modules.txt": "ROOT/ws.txt"}, "../vendor/modules.txt"},
		{"from cmd, an absolute key through cmd/..", map[string]string{"ROOT/cmd/../vendor/modules.txt": "ROOT/ws.txt"}, "ROOT/cmd/../vendor/modules.txt"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := vendored(t)
			t.Setenv("GOFLAGS", "-overlay="+overlay(t, root, c.replace))
			res, err := Collect(Options{Dir: filepath.Join(root, "cmd"), Patterns: []string{"./v"}})
			entry := filepath.FromSlash(strings.ReplaceAll(c.entry, "ROOT", root))
			if res != nil || !vendorRefusal(err, entry) {
				t.Errorf("result %v, error %v; want the refusal at %s", res != nil, err, entry)
			}
		})
	}

	t.Run("from cmd, vendor/modules.txt names cmd/vendor", func(t *testing.T) {
		root := vendored(t)
		t.Setenv("GOFLAGS", "-overlay="+overlay(t, root, map[string]string{"vendor/modules.txt": "ROOT/ws.txt"}))
		res, err := Collect(Options{Dir: filepath.Join(root, "cmd"), Patterns: []string{"./v"}})
		if err != nil || res.Context.Mode != "vendor" || res.Context.Overlay == nil {
			t.Fatalf("error %v; want the overlay applied in vendor mode", err)
		}
	})

	t.Run("a source file in an existing vendor tree", func(t *testing.T) {
		root := vendored(t)
		writeFiles(t, root, map[string]string{"vendor/example.com/dep/dep.go": "package dep\n"})
		t.Setenv("GOFLAGS", "-overlay="+overlay(t, root, map[string]string{"vendor/example.com/dep/dep.go": "tools.go"}))
		res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/v"}})
		if res != nil || !vendorRefusal(err, filepath.FromSlash("vendor/example.com/dep/dep.go")) {
			t.Errorf("result %v, error %v; want the refusal", res != nil, err)
		}
	})

	for _, c := range []struct {
		name, extra string
		replace     map[string]string
		modulesDir  bool
		want        func(error) bool
	}{
		{"a failed detection first", "", map[string]string{"vendor/modules.txt": "ws.txt"}, true,
			func(err error) bool {
				return err != nil && strings.Contains(err.Error(), "vendor/modules.txt could not be read to detect vendor mode")
			}},
		{"D43 first", "-race ", map[string]string{"vendor/modules.txt": "ws.txt"}, false,
			func(err error) bool { return d43(err, "-race") }},
		{"D46 before it", "", map[string]string{"go.mod": "", "vendor/modules.txt": "ws.txt"}, false,
			func(err error) bool {
				return err != nil && strings.Contains(err.Error(), "the -overlay named in GOFLAGS deletes go.mod")
			}},
		{"D46 before it where nothing moves", "", map[string]string{"vendor/go.mod": "go.mod"}, false,
			func(err error) bool {
				return err != nil && strings.Contains(err.Error(), "the -overlay named in GOFLAGS adds go.mod, at vendor/go.mod")
			}},
		{"it before D44", "-modfile=alt.mod ", map[string]string{"alt.mod": "alt2.mod", "vendor/modules.txt": "ws.txt"}, false,
			func(err error) bool { return vendorRefusal(err, filepath.FromSlash("vendor/modules.txt")) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := vendored(t)
			if c.modulesDir {
				modules := filepath.Join(root, "vendor", "modules.txt")
				if err := os.Remove(modules); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(modules, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("GOFLAGS", c.extra+"-overlay="+overlay(t, root, c.replace))
			res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/v"}})
			if res != nil || !c.want(err) {
				t.Errorf("result %v, error %v", res != nil, err)
			}
		})
	}
}
