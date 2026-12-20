package collect

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

// writeFiles writes a tree of test-written files under root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// loaded is the set of package paths a collection loaded.
func loaded(res *Result) map[string]bool {
	out := map[string]bool{}
	for _, p := range res.Packages {
		out[p.Path] = true
	}
	return out
}

// DEFECTS.md D31: an -overlay in GOFLAGS is applied, not only recorded. On
// twotargets, ./cmd/alpha imports internal/onlyalpha; the overlay replaces its
// main.go by one importing internal/onlybeta, which imports compress/gzip.
// Asserted by membership, against a control without the overlay, so the test
// fails if the overlay is dropped and cannot pass on a fixture that already
// reaches onlybeta. The overlay lies outside the analysis root, recorded by
// digest alone, and is passed on all the same.
func TestAnOverlayInGoflagsChangesTheGraph(t *testing.T) {
	dir := fixture(t, "twotargets")
	tmp := canonical(t, t.TempDir())
	writeFiles(t, tmp, map[string]string{"alpha.go": "package main\n\n" +
		"import \"example.com/twotargets/internal/onlybeta\"\n\nfunc main() { _ = onlybeta.F() }\n"})
	overlay := filepath.Join(tmp, "ov.json")
	body := `{"Replace":{` + jsonString(filepath.Join(dir, "cmd", "alpha", "main.go")) + `:` +
		jsonString(filepath.Join(tmp, "alpha.go")) + `}}`
	writeFiles(t, tmp, map[string]string{"ov.json": body})

	for _, c := range []struct {
		goflags string
		in, out []string
	}{
		{"", []string{"example.com/twotargets/internal/onlyalpha"},
			[]string{"example.com/twotargets/internal/onlybeta", "compress/gzip"}},
		{"-overlay=" + overlay, []string{"example.com/twotargets/internal/onlybeta", "compress/gzip"},
			[]string{"example.com/twotargets/internal/onlyalpha"}},
	} {
		t.Setenv("GOFLAGS", c.goflags)
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/alpha"}})
		if err != nil {
			t.Fatalf("GOFLAGS=%q: %v", c.goflags, err)
		}
		got := loaded(res)
		for _, p := range c.in {
			if !got[p] {
				t.Errorf("GOFLAGS=%q: %s not loaded", c.goflags, p)
			}
		}
		for _, p := range c.out {
			if got[p] {
				t.Errorf("GOFLAGS=%q: %s loaded", c.goflags, p)
			}
		}
		if c.goflags == "" {
			continue
		}
		sum := sha256.Sum256([]byte(body))
		if res.Context.Overlay == nil || res.Context.Overlay.Digest != hex.EncodeToString(sum[:]) {
			t.Errorf("the recorded overlay %+v is not the file applied", res.Context.Overlay)
		}
	}
}

func jsonString(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

// modfileModule is D32's reproduction: go.mod replaces example.com/dep by
// ./depA, alt/alt.mod by ./depB, and only depB imports example.com/m/lib.
func modfileModule(t *testing.T) string {
	t.Helper()
	root := canonical(t, t.TempDir())
	writeModfileModule(t, root)
	return root
}

// modReplacing is a go.mod for example.com/m replacing example.com/dep by dir.
func modReplacing(dir string) string {
	return "module example.com/m\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => " + dir + "\n"
}

func writeModfileModule(t *testing.T, root string) {
	t.Helper()
	writeFiles(t, root, map[string]string{
		"go.mod":          modReplacing("./depA"),
		"alt/alt.mod":     modReplacing("./depB"),
		"depA/go.mod":     "module example.com/dep\n\ngo 1.24\n",
		"depA/dep.go":     "package dep\n\nfunc F() {}\n",
		"depB/go.mod":     "module example.com/dep\n\ngo 1.24\n",
		"depB/dep.go":     "package dep\n\nimport \"example.com/m/lib\"\n\nfunc F() { lib.G() }\n",
		"lib/lib.go":      "package lib\n\nfunc G() {}\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.F() }\n",
	})
}

// DEFECTS.md D32: a -modfile in GOFLAGS is applied, not only recorded. Under
// alt/alt.mod the replacement is ./depB and example.com/m/lib is reached; under
// go.mod, the control, it is ./depA and lib is not.
func TestAModfileInGoflagsChangesTheGraph(t *testing.T) {
	root := modfileModule(t)
	for _, c := range []struct {
		goflags, relDir string
		lib             bool
	}{
		{"", "depA", false},
		{"-modfile=alt/alt.mod", "depB", true},
	} {
		t.Setenv("GOFLAGS", c.goflags)
		res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
		if err != nil {
			t.Fatalf("GOFLAGS=%q: %v", c.goflags, err)
		}
		if got := loaded(res)["example.com/m/lib"]; got != c.lib {
			t.Errorf("GOFLAGS=%q: example.com/m/lib loaded %v, want %v", c.goflags, got, c.lib)
		}
		if dep := moduleNamed(t, res, "example.com/dep"); dep.Replace == nil || dep.Replace.RelDir != c.relDir {
			t.Errorf("GOFLAGS=%q: example.com/dep replaced by %+v, want ./%s", c.goflags, dep.Replace, c.relDir)
		}
		if (res.Context.ModFile != nil) != (c.goflags != "") {
			t.Errorf("GOFLAGS=%q: recorded modfile %+v", c.goflags, res.Context.ModFile)
		}
	}
}

// The code review of 6748a36: a working directory reached through a symbolic
// link. The module is base/deep/a/b/m, analysed as base/lnk/m with lnk ->
// deep/a/b, and the -modfile is base/alt.mod. Read lexically from the link,
// ../../alt.mod names it; the operating system resolves `..` from the real
// directory, where ../../alt.mod is base/deep/a/alt.mod, a decoy replacing
// example.com/dep by ./depA. The recorded -modfile must be the one applied.
func TestAModfileIsAppliedFromALinkedDirectory(t *testing.T) {
	base := canonical(t, t.TempDir())
	writeModfileModule(t, filepath.Join(base, "deep", "a", "b", "m"))
	writeFiles(t, base, map[string]string{
		"alt.mod":        modReplacing("./depB"),
		"deep/a/alt.mod": modReplacing("./depA"),
	})
	if err := os.Symlink(filepath.Join("deep", "a", "b"), filepath.Join(base, "lnk")); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
	t.Setenv("GOFLAGS", "-modfile="+filepath.Join(base, "alt.mod"))
	res, err := Collect(Options{Dir: filepath.Join(base, "lnk", "m"), Patterns: []string{"./cmd/app"}})
	if err != nil {
		t.Fatal(err)
	}
	if !loaded(res)["example.com/m/lib"] {
		t.Error("example.com/m/lib not loaded: the decoy -modfile was applied")
	}
	sum := sha256.Sum256([]byte(modReplacing("./depB")))
	if res.Context.ModFile == nil || res.Context.ModFile.Digest != hex.EncodeToString(sum[:]) {
		t.Errorf("recorded modfile %+v, want base/alt.mod's digest", res.Context.ModFile)
	}
}

// A -modfile the Go command refuses is refused with no absolute path, though
// the analysis runs below the root where the Go runner's own sanitizer cannot
// rewrite it: GOFLAGS names the file by absolute path, and it is passed on
// relative to the directory the Go command runs in.
func TestARefusedModfileNamesNoAbsolutePath(t *testing.T) {
	root := modfileModule(t)
	writeFiles(t, root, map[string]string{"alt/bad.mod": "garbage(\n"})
	t.Setenv("GOFLAGS", "-modfile="+filepath.Join(root, "alt", "bad.mod"))
	_, err := Collect(Options{Dir: filepath.Join(root, "cmd", "app"), Patterns: []string{"."}})
	if err == nil {
		t.Fatal("a malformed -modfile was accepted")
	}
	if !strings.Contains(err.Error(), "bad.mod") {
		t.Fatalf("the refusal is not the Go command's refusal of the -modfile: %v", err)
	}
	if strings.Contains(err.Error(), root) {
		t.Errorf("the refusal carries the absolute path %s: %v", root, err)
	}
}

// D31's relayed observation, re-measured: in workspace mode the Go command
// refuses -modfile. Passed on, that refusal stands, rather than the -modfile
// being recorded as in effect on an analysis that did not apply it.
func TestAModfileInWorkspaceModeIsRefused(t *testing.T) {
	root := canonical(t, t.TempDir())
	writeFiles(t, root, map[string]string{
		"go.work":             "go 1.24\n\nuse ./app\n",
		"alt.mod":             "module example.com/app\n\ngo 1.24\n",
		"app/go.mod":          "module example.com/app\n\ngo 1.24\n",
		"app/cmd/app/main.go": "package main\n\nfunc main() {}\n",
	})
	t.Setenv("GOWORK", "")
	t.Setenv("GOFLAGS", "-modfile=alt.mod")
	_, err := Collect(Options{Dir: root, Patterns: []string{"./app/cmd/app"}})
	if err == nil || !strings.Contains(err.Error(), "-modfile cannot be used in workspace mode") {
		t.Fatalf("error = %v, want the Go command's workspace-mode refusal of -modfile", err)
	}
	if strings.Contains(err.Error(), root) {
		t.Errorf("the refusal carries the absolute path %s: %v", root, err)
	}
}

// §2.2.1, §9.3: "Non-graph-affecting `GOFLAGS` entries are preserved". Seen
// from the Go command's side, by a `go` on PATH that logs the GOFLAGS each
// invocation receives and runs the real one: every `go list` carries the
// preserved entries, and none carries -e, which changes how a load fails
// without being in the recorded context and is dropped (DEFECTS.md D43).
// This was -race until the owner ruled the ten refused on 2026-12-20 (D43):
// -race now ends the run (TestARefusedGoflagsEntryLoadsNoPackage). The
// `go env` that discovers the context runs under the inherited GOFLAGS,
// unchanged. The directive
// queries, `go mod edit` and `go work edit`, read a file and load nothing:
// they carry no entry at all, since GOFLAGS would apply their edit flags and
// no preserved entry acts on a read (DEFECTS.md D16). On the vendored module
// one of them runs before Resolve, for detection; at 41aefb2 it carried the
// inherited GOFLAGS, -race included.
func TestNonGraphGoflagsReachTheGoCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the logging go is a shell script")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	log := filepath.Join(shim, "log")
	writeFiles(t, shim, map[string]string{"go": "#!/bin/sh\nprintf '%s\\t%s\\n' \"$1\" \"$GOFLAGS\" >> '" +
		log + "'\nexec '" + real + "' \"$@\"\n"})
	if err := os.Chmod(filepath.Join(shim, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOFLAGS", "-modcacherw -e -trimpath")

	for _, tc := range []struct{ fixture, pattern string }{
		{"twotargets", "./cmd/alpha"},
		{"vendored", "./cmd/v"},
	} {
		if err := os.Remove(log); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		if _, err := Collect(Options{Dir: fixture(t, tc.fixture), Patterns: []string{tc.pattern}}); err != nil {
			t.Fatal(err)
		}
		out, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		var sawList, sawDirectives bool
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			cmd, goflags, _ := strings.Cut(line, "\t")
			switch cmd {
			case "env":
				continue
			case "mod", "work":
				sawDirectives = true
				if strings.TrimSpace(goflags) != "" || goflags == "" {
					t.Errorf("%s: go %s ran with GOFLAGS %q: want it blank, so that neither an inherited "+
						"nor a persisted entry applies", tc.fixture, cmd, goflags)
				}
				continue
			}
			sawList = sawList || cmd == "list"
			got := map[string]bool{}
			for _, f := range strings.Fields(goflags) {
				got[f] = true
			}
			if !got["-modcacherw"] || !got["-trimpath"] || got["-e"] {
				t.Errorf("%s: go %s ran with GOFLAGS %q: want -modcacherw and -trimpath, and no -e",
					tc.fixture, cmd, goflags)
			}
		}
		if !sawList || !sawDirectives {
			t.Fatalf("%s: the logging go saw go list %v, a directive query %v:\n%s",
				tc.fixture, sawList, sawDirectives, out)
		}
	}
}

// The code review of 6748a36: an -overlay that replaces the file the
// directives come from. `go mod edit` and `go work edit` read the file on
// disk, so the declared go version is read from the replacement, which is the
// file the graph used: in the module, the overlaid go.mod's replacement
// ./depB is what reaches example.com/m/lib.
func TestDeclaredDirectivesFollowAnOverlaidFile(t *testing.T) {
	t.Run("go.mod", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"overlaid.mod": strings.Replace(modReplacing("./depB"), "go 1.24", "go 1.25", 1),
			"ov.json":      `{"Replace":{"go.mod":"overlaid.mod"}}`,
		})
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] {
			t.Fatal("the overlaid go.mod was not applied to the graph")
		}
		if res.Context.DeclaredGo != "1.25" {
			t.Errorf("declared go %q, want the overlaid go.mod's 1.25", res.Context.DeclaredGo)
		}
	})
	t.Run("go.work", func(t *testing.T) {
		root := canonical(t, t.TempDir())
		writeFiles(t, root, map[string]string{
			"go.work":             "go 1.24\n\nuse ./app\n",
			"overlaid.work":       "go 1.23\n\nuse ./app\n",
			"app/go.mod":          "module example.com/app\n\ngo 1.23\n",
			"app/cmd/app/main.go": "package main\n\nfunc main() {}\n",
		})
		tmp := canonical(t, t.TempDir())
		writeFiles(t, tmp, map[string]string{"ov.json": `{"Replace":{` +
			jsonString(filepath.Join(root, "go.work")) + `:` + jsonString(filepath.Join(root, "overlaid.work")) + `}}`})
		t.Setenv("GOWORK", "")
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(tmp, "ov.json"))
		// A go.work in use with an -overlay is refused (DEFECTS.md D53), so
		// the overlaid go.work's directives are never read.
		_, err := Collect(Options{Dir: root, Patterns: []string{"./app/cmd/app"}})
		var conflict *buildctx.ConflictError
		if !errors.As(err, &conflict) || conflict.Setting != "workspace mode" {
			t.Errorf("error = %v, want the workspace mode and -overlay conflict", err)
		}
	})
}

// DEFECTS.md D26's resolution half: a relative -overlay or -modfile names a
// file in the directory the Go command runs in, not in the analysis root.
// Each case runs in cmd/app. The overlay exists only there, which DepMag
// refused before; the -modfile exists there and at the root, and the one
// there, replacing example.com/dep by ./depB, is the one applied and
// recorded; and a -modfile that exists only at the root is refused, as the Go
// command refuses it, rather than applied from the root.
func TestRelativeGoflagsFilesResolveInTheWorkingDirectory(t *testing.T) {
	t.Run("overlay", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"cmd/app/alt.go":  "package main\n\nimport \"example.com/m/lib\"\n\nfunc main() { lib.G() }\n",
			"cmd/app/ov.json": `{"Replace":{"main.go":"alt.go"}}`,
		})
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		res, err := Collect(Options{Dir: filepath.Join(root, "cmd", "app"), Patterns: []string{"."}})
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] || res.Context.Overlay.RelPath != "cmd/app/ov.json" {
			t.Errorf("lib loaded %v, overlay recorded %+v; want lib, and cmd/app/ov.json",
				loaded(res)["example.com/m/lib"], res.Context.Overlay)
		}
	})
	t.Run("modfile in both", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"alt.mod":         modReplacing("./depA"),
			"cmd/app/alt.mod": modReplacing("./depB"),
		})
		t.Setenv("GOFLAGS", "-modfile=alt.mod")
		res, err := Collect(Options{Dir: filepath.Join(root, "cmd", "app"), Patterns: []string{"."}})
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] || res.Context.ModFile.RelPath != "cmd/app/alt.mod" {
			t.Errorf("lib loaded %v, modfile recorded %+v; want lib, and cmd/app/alt.mod",
				loaded(res)["example.com/m/lib"], res.Context.ModFile)
		}
	})
	t.Run("modfile at the root only", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{"alt.mod": modReplacing("./depB")})
		t.Setenv("GOFLAGS", "-modfile=alt.mod")
		if _, err := Collect(Options{Dir: filepath.Join(root, "cmd", "app"), Patterns: []string{"."}}); err == nil {
			t.Error("a -modfile absent from the working directory was applied from the analysis root")
		}
	})
}

// symlink makes link point at target, or skips the test where links cannot
// be made.
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
}

// fileDigest is the digest buildctx records for body.
func fileDigest(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// The reviews of 76c61fe: the Go command matches overlay entries and derives
// names from a path as spelled, joined to its working directory as PWD
// spells it, and opens the file through the real directory. Each case is one
// way the two readings part, and the graph, the record and the declared
// directives must all follow the Go command.
func TestGoflagsFilesFollowTheGoCommandAcrossLinks(t *testing.T) {
	// A -modfile that is itself a link to a file not named .mod: the Go
	// command is given the link's name, which it requires to end in .mod.
	t.Run("modfile is a link", func(t *testing.T) {
		base := canonical(t, t.TempDir())
		m := filepath.Join(base, "m")
		writeModfileModule(t, m)
		writeFiles(t, base, map[string]string{"store/blob": modReplacing("./depB")})
		symlink(t, filepath.Join("..", "store", "blob"), filepath.Join(m, "alt.mod"))
		t.Setenv("GOFLAGS", "-modfile="+filepath.Join(m, "alt.mod"))
		res, err := Collect(Options{Dir: m, Patterns: []string{"./cmd/app"}})
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] {
			t.Error("the linked -modfile was not applied")
		}
	})

	// A relative -modfile whose `..` crosses a link: from m/lnk, with lnk ->
	// x/y, ../alt.mod is m/x/alt.mod to the operating system and m/alt.mod as
	// spelled. The file applied and digested is m/x/alt.mod, so the record
	// names no path rather than m/alt.mod's beside m/x/alt.mod's digest.
	t.Run("relative path crosses a link", func(t *testing.T) {
		m := canonical(t, t.TempDir())
		writeModfileModule(t, m)
		writeFiles(t, m, map[string]string{
			"alt.mod":         modReplacing("./depA"),
			"x/alt.mod":       modReplacing("./depB"),
			"x/y/app/main.go": "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.F() }\n",
		})
		symlink(t, filepath.Join("x", "y"), filepath.Join(m, "lnk"))
		t.Setenv("GOFLAGS", "-modfile=../alt.mod")
		res, err := Collect(Options{Dir: filepath.Join(m, "lnk"), Patterns: []string{"./app"}})
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] {
			t.Error("not m/x/alt.mod: the -modfile the operating system opens was not applied")
		}
		if f := res.Context.ModFile; f == nil || f.Digest != fileDigest(modReplacing("./depB")) || f.RelPath != "" {
			t.Errorf("recorded %+v, want m/x/alt.mod's digest and no path", f)
		}
	})

	// From base/lnk/m, with lnk -> deep/a/b: an overlay keyed on an absolute
	// -modfile, and an overlay whose relative replacement of go.mod is
	// ../../over.mod, which is base/over.mod as spelled and
	// base/deep/a/over.mod to the operating system. The Go command uses the
	// first, so the graph reaches lib and the directives are go 1.25. The
	// first was applied too until the owner's ruling of 2026-12-20 (DEFECTS.md
	// D44): an overlay replacing the -modfile is refused now, and its
	// diagnostic may name the absolute -modfile CommandPath passes from here,
	// which ADR-0011 permits in an error message.
	linked := func(t *testing.T) (base, dir string) {
		base = canonical(t, t.TempDir())
		writeModfileModule(t, filepath.Join(base, "deep", "a", "b", "m"))
		symlink(t, filepath.Join("deep", "a", "b"), filepath.Join(base, "lnk"))
		return base, filepath.Join(base, "lnk", "m")
	}
	go125 := strings.Replace(modReplacing("./depB"), "go 1.24", "go 1.25", 1)
	check := func(t *testing.T, dir string) {
		t.Helper()
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/app"}})
		if err != nil {
			t.Fatal(err)
		}
		if !loaded(res)["example.com/m/lib"] || res.Context.DeclaredGo != "1.25" {
			t.Errorf("lib loaded %v, declared go %q; want lib and the replacement's 1.25",
				loaded(res)["example.com/m/lib"], res.Context.DeclaredGo)
		}
	}
	t.Run("overlay keyed on an absolute modfile", func(t *testing.T) {
		base, dir := linked(t)
		writeFiles(t, base, map[string]string{
			"alt.mod":  modReplacing("./depA"),
			"repl.mod": go125,
			"ov.json": `{"Replace":{` + jsonString(filepath.Join(base, "alt.mod")) + `:` +
				jsonString(filepath.Join(base, "repl.mod")) + `}}`,
		})
		t.Setenv("GOFLAGS", "-modfile="+filepath.Join(base, "alt.mod")+" -overlay="+filepath.Join(base, "ov.json"))
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/app"}})
		if res != nil || err == nil || !strings.HasPrefix(err.Error(), "the -overlay named in GOFLAGS replaces the -modfile named in GOFLAGS") ||
			!strings.Contains(err.Error(), ", at "+filepath.Join(base, "alt.mod")+"; ") {
			t.Errorf("result %v, error %v; want the D44 refusal naming the entry", res != nil, err)
		}
	})
	t.Run("relative replacement across a link", func(t *testing.T) {
		base, dir := linked(t)
		writeFiles(t, base, map[string]string{
			"over.mod":        go125,
			"deep/a/over.mod": modReplacing("./depA"),
			"ov.json":         `{"Replace":{"go.mod":"../../over.mod"}}`,
		})
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(base, "ov.json"))
		check(t, dir)
	})

	// The code review of 39ce258: an absolute replacement whose `..` follows
	// the link. The Go command cleans it, so <base>/lnk/../over.mod is
	// <base>/over.mod to it, and base/deep/a/over.mod to `go mod edit`
	// opening it as written.
	t.Run("absolute replacement across a link", func(t *testing.T) {
		base, dir := linked(t)
		writeFiles(t, base, map[string]string{
			"over.mod":        go125,
			"deep/a/over.mod": modReplacing("./depA"),
			"ov.json": `{"Replace":{"go.mod":` +
				jsonString(filepath.Join(base, "lnk")+string(filepath.Separator)+".."+string(filepath.Separator)+"over.mod") + `}}`,
		})
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(base, "ov.json"))
		check(t, dir)
	})

	// The reviews of 9357840: the same replacement with nothing at the path
	// the link leads to. It replaces go.mod's contents, which stays
	// supported, and is applied, not taken for a deletion.
	t.Run("absolute replacement across a link, nothing behind it", func(t *testing.T) {
		base, dir := linked(t)
		writeFiles(t, base, map[string]string{
			"over.mod": go125,
			"ov.json": `{"Replace":{"go.mod":` +
				jsonString(filepath.Join(base, "lnk")+string(filepath.Separator)+".."+string(filepath.Separator)+"over.mod") + `}}`,
		})
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(base, "ov.json"))
		check(t, dir)
	})

	// A replacement that no reading finds: the refusal names it as the
	// overlay does, relatively, not by the absolute path.
	t.Run("missing replacement", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{"cmd/ov.json": `{"Replace":{"go.mod":"../missing.mod"}}`})
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(root, "cmd", "ov.json"))
		_, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
		if err == nil || strings.Contains(err.Error(), filepath.Dir(root)) {
			t.Errorf("error = %v, want a refusal naming no absolute path", err)
		}
	})

	// The semantic review of eb6cd8a: a replacement no reading finds because
	// its path runs through a regular file is refused by the relative
	// spelling too.
	t.Run("replacement through a file", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"f.txt":       "not a directory\n",
			"cmd/ov.json": `{"Replace":{"go.mod":"f.txt/missing.mod"}}`,
		})
		t.Setenv("GOFLAGS", "-overlay="+filepath.Join(root, "cmd", "ov.json"))
		_, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
		if err == nil || strings.Contains(err.Error(), filepath.Dir(root)) {
			t.Errorf("error = %v, want a refusal naming no absolute path", err)
		}
	})

	// The reviews of 9357840: the -modfile's own replacement, which D46 does
	// not refuse since it is not named go.mod, through a regular file. No
	// reading finds it, and its refusal names it relatively. Since the
	// owner's ruling of 2026-12-20 (DEFECTS.md D44) the refusal is the D44
	// guard's, which names the entry and the -modfile as spelled, both
	// relative here.
	t.Run("modfile replacement through a file", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"f.txt":       "not a directory\n",
			"cmd/ov.json": `{"Replace":{"../alt/alt.mod":"../f.txt/missing.mod"}}`,
		})
		t.Setenv("GOFLAGS", "-modfile="+filepath.Join(root, "alt", "alt.mod")+" -overlay="+filepath.Join(root, "cmd", "ov.json"))
		_, err := Collect(Options{Dir: filepath.Join(root, "cmd"), Patterns: []string{"./app"}})
		if err == nil || strings.Contains(err.Error(), filepath.Dir(root)) {
			t.Errorf("error = %v, want a refusal naming no absolute path", err)
		}
	})

	// A replacement named like a flag is a file to the Go command, and must
	// not reach `go mod edit` as one.
	t.Run("replacement named like a flag", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"-go=1.99": go125,
			"ov.json":  `{"Replace":{"go.mod":"-go=1.99"}}`,
		})
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		check(t, root)
	})
}

// DEFECTS.md D45, through Collect: a quoted -overlay, which the Go command
// applies, is refused with the entry named, where it was neither recorded
// nor applied.
func TestAQuotedGoflagsEntryIsRefused(t *testing.T) {
	t.Setenv("GOFLAGS", "'-overlay=ov.json'")
	_, err := Collect(Options{Dir: fixture(t, "twotargets"), Patterns: []string{"./cmd/alpha"}})
	if err == nil || !strings.Contains(err.Error(), "'-overlay=ov.json'") {
		t.Fatalf("error = %v, want a refusal naming '-overlay=ov.json'", err)
	}
}

// DEFECTS.md D46: the analysis root and the workspace are found from `go
// env`, which does not read an overlay, while `go list` does. An overlay that
// adds or deletes a go.mod or go.work is refused by DepMag's own check of its
// entries, with the reason named; replacing an existing go.mod's contents is
// applied, and the record follows it. With a go.work in use any -overlay is
// refused first (DEFECTS.md D53), so those cases assert that refusal. Each
// refused case is a way the reviews found of adding or deleting one, the
// eleven of the first block among them;
// measured, the Go command uses a go.work only the overlay adds while `go env
// GOWORK` stays empty, and a one-member workspace that loses its go.work
// keeps its main module while its graph changes.
func TestAnOverlayThatMovesDiscoveryIsRefused(t *testing.T) {
	type tc struct {
		name    string
		files   map[string]string // relative to the root; ROOT is replaced by it
		link    [2]string         // a symlink: target, link, relative to the root
		module  bool              // write modfileModule's module at the root
		dir     string            // relative to the root
		goflags string            // beyond -overlay=ov.json
		gowork  string            // GOWORK, ROOT replaced; empty for the default search
		pattern string
		want    string
		// inUse: a go.work is in use, so the overlay is refused beside it
		// before the predicate is reached (DEFECTS.md D53).
		inUse bool
	}
	nested := map[string]string{
		"sub/go.mod":    "module example.com/n\n\ngo 1.24\n",
		"sub/alt.mod":   "module example.com/n\n\ngo 1.24\n",
		"sub/x/main.go": "package main\n\nfunc main() {}\n",
	}
	work := map[string]string{
		"go.work":     "go 1.24\n\nuse ./a\n\nreplace example.com/dep => ./depB\n",
		"a/go.mod":    "module example.com/a\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../depA\n",
		"a/main.go":   "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.F() }\n",
		"depA/go.mod": "module example.com/dep\n\ngo 1.24\n", "depA/dep.go": "package dep\n\nfunc F() {}\n",
		"depB/go.mod": "module example.com/dep\n\ngo 1.24\n", "depB/dep.go": "package dep\n\nfunc F() {}\n",
	}
	named := map[string]string{
		"ws/w.work": "go 1.24\n\nuse ../a\n",
		"a/go.mod":  "module example.com/a\n\ngo 1.24\n", "a/main.go": "package main\n\nfunc main() {}\n",
	}
	cases := []tc{
		// The eleven D46 records.
		{name: "adds go.work", module: true, dir: ".", pattern: "./cmd/app", want: "adds go.work",
			files: map[string]string{"repl.txt": "go 1.24\n\nuse .\n", "ov.json": `{"Replace":{"go.work":"repl.txt"}}`}},
		{name: "adds go.mod", module: true, dir: ".", pattern: "./cmd/app", want: "adds go.mod",
			files: map[string]string{"repl.txt": "module example.com/app\n\ngo 1.24\n", "ov.json": `{"Replace":{"cmd/app/go.mod":"repl.txt"}}`}},
		{name: "deletes go.mod", module: true, dir: ".", pattern: "./cmd/app", want: "deletes go.mod",
			files: map[string]string{"ov.json": `{"Replace":{"go.mod":""}}`}},
		{name: "deletes the directory holding go.mod", module: true, dir: "tools", pattern: "../cmd/app",
			want: "replaces a directory holding",
			files: map[string]string{"tools/go.mod": "module example.com/tools\n\ngo 1.24\n", "tools/t/t.go": "package t\n",
				"tools/ov.json": `{"Replace":{"../tools":""}}`}},
		{name: "deletes the parent through ..", module: true, dir: "sub/x", pattern: ".", goflags: "-modfile=../alt.mod",
			want:  "replaces a directory holding",
			files: with(nested, "sub/x/ov.json", `{"Replace":{"..":"","main.go":"main.go"}}`)},
		{name: "go.mod replaced by a missing file", module: true, dir: "sub/x", pattern: ".", goflags: "-modfile=../alt.mod",
			want: "deletes go.mod", files: with(nested, "sub/x/ov.json", `{"Replace":{"../go.mod":"nothere.mod"}}`)},
		{name: "go.mod replaced by a directory", module: true, dir: "sub/x", pattern: ".", goflags: "-modfile=../alt.mod",
			want: "deletes go.mod", files: with(nested, "sub/x/ov.json", `{"Replace":{"../go.mod":"../../depB"}}`)},
		{name: "an entry below go.mod", module: true, dir: "sub/x", pattern: ".", want: "lies below",
			files: with(nested, "sub/x/ov.json", `{"Replace":{"../go.mod/x":""}}`)},
		{name: "a directory named go.mod made a file", module: true, dir: "sub/x", pattern: ".", goflags: "-modfile=../alt.mod",
			want: "adds go.mod",
			files: map[string]string{"sub/go.mod/keep": "", "sub/alt.mod": "module example.com/n\n\ngo 1.24\n",
				"sub/x/main.go": "package main\n\nfunc main() {}\n", "sub/x/ov.json": `{"Replace":{"../go.mod":"../alt.mod"}}`}},
		{name: "an unclean absolute replacement deletes go.mod", module: true, dir: "sub/x", pattern: ".",
			goflags: "-modfile=../alt.mod", link: [2]string{"../deep/a", "sub/lnk"}, want: "deletes go.mod",
			files: with(nested, "deep/a/keep", "", "deep/nothere.mod", "module example.com/z\n\ngo 1.24\n",
				"sub/x/ov.json", `{"Replace":{"../go.mod":"ROOT/sub/lnk/../nothere.mod"}}`)},
		{inUse: true, name: "an entry below go.work", dir: "a", pattern: ".", want: "lies below",
			files: with(work, "a/ov.json", `{"Replace":{"../go.work/x":""}}`)},

		// The go.work branches the code review of 9c40921 found unprotected.
		// Deleting a one-member workspace's go.work keeps its main module while
		// its graph switches from depB to depA.
		{inUse: true, name: "deletes the go.work in use", dir: "a", pattern: ".", want: "deletes go.work",
			files: with(work, "a/ov.json", `{"Replace":{"../go.work":""}}`)},
		{inUse: true, name: "deletes the directory above the go.work in use", dir: "a", pattern: ".", want: "replaces a directory holding",
			files: with(work, "a/ov.json", `{"Replace":{"..":"","main.go":"main.go"}}`)},
		// The code review of 219a913: deleting a module through a symbolic
		// link, which the Go command, matching paths as spelled, follows; the
		// key a link, and a link inside the deleted directory.
		{name: "deletes a module through a link", dir: "lnk/x", pattern: ".", link: [2]string{"real", "lnk"},
			want: "replaces a directory holding",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n",
				"real/go.mod": "module example.com/n\n\ngo 1.24\n", "real/x/main.go": "package main\n\nfunc main() {}\n",
				"lnk/x/ov.json": `{"Replace":{"ROOT/lnk":"","ROOT/lnk/x/main.go":"ROOT/real/x/main.go"}}`}},
		{name: "deletes a directory with a module linked inside", dir: "mid/lnk/x", pattern: ".",
			link: [2]string{"../realn", "mid/lnk"}, want: "replaces a directory holding",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "mid/keep": "",
				"realn/go.mod": "module example.com/n\n\ngo 1.24\n", "realn/x/main.go": "package main\n\nfunc main() {}\n",
				"mid/lnk/x/ov.json": `{"Replace":{"../..":"","main.go":"ROOT/realn/x/main.go"}}`}},

		// The semantic review of 219a913: a nested module, not the main one,
		// reached through a link inside the deleted directory.
		{name: "deletes a nested module through a link", dir: ".", pattern: "./vend/lnk",
			link: [2]string{"../nested", "vend/lnk"}, want: "replaces a directory holding",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "vend/keep": "",
				"nested/go.mod": "module example.com/nested\n\ngo 1.24\n", "nested/x.go": "package x\n",
				"ov.json": `{"Replace":{"vend":"","vend/lnk/x.go":"vend/lnk/x.go"}}`}},

		// The go.work in use under another name, set in GOWORK: deleted, an
		// entry below it, and the directory above it, which holds no file
		// named go.mod or go.work, so that only the name in use finds it.
		{inUse: true, name: "deletes a go.work in use named otherwise", dir: "a", pattern: ".", gowork: "ROOT/ws/w.work",
			want: "deletes w.work", files: with(named, "a/ov.json", `{"Replace":{"../ws/w.work":""}}`)},
		{inUse: true, name: "an entry below a go.work in use named otherwise", dir: "a", pattern: ".", gowork: "ROOT/ws/w.work",
			want: "lies below", files: with(named, "a/ov.json", `{"Replace":{"../ws/w.work/x":""}}`)},
		{inUse: true, name: "deletes the directory of a go.work in use named otherwise", dir: "a", pattern: ".",
			gowork: "ROOT/ws/w.work", want: "replaces a directory holding",
			files: with(named, "a/ov.json", `{"Replace":{"../ws":""}}`)},

		{inUse: true, name: "an unclean absolute replacement deletes go.work", dir: "a", pattern: ".", want: "deletes go.work",
			link: [2]string{"deep/x", "lnk"},
			files: with(work, "deep/x/keep", "", "deep/nothere.work", "go 1.24\n\nuse ./a\n",
				"a/ov.json", `{"Replace":{"../go.work":"ROOT/lnk/../nothere.work"}}`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			if c.module {
				writeModfileModule(t, root)
			}
			files := map[string]string{}
			for k, v := range c.files {
				files[k] = strings.ReplaceAll(v, "ROOT", filepath.ToSlash(root))
			}
			if c.link[1] != "" { // before the files, some of which are written through it
				link := filepath.Join(root, filepath.FromSlash(c.link[1]))
				if err := os.MkdirAll(filepath.Join(filepath.Dir(link), filepath.FromSlash(c.link[0])), 0o755); err != nil {
					t.Fatal(err)
				}
				symlink(t, filepath.FromSlash(c.link[0]), link)
			}
			writeFiles(t, root, files)
			t.Setenv("GOWORK", strings.ReplaceAll(c.gowork, "ROOT", root))
			t.Setenv("GOFLAGS", strings.TrimSpace(c.goflags+" -overlay=ov.json"))
			res, err := Collect(Options{Dir: filepath.Join(root, filepath.FromSlash(c.dir)), Patterns: []string{c.pattern}})
			if err == nil {
				t.Fatalf("collected %v, want a refusal", res.MatchedPackages)
			}
			if c.inUse {
				if !strings.Contains(err.Error(), "conflicting workspace mode") {
					t.Errorf("error = %v, want the workspace mode and -overlay conflict", err)
				}
				return
			}
			if !strings.Contains(err.Error(), "the -overlay named in GOFLAGS "+c.want) {
				t.Errorf("error = %v, want DepMag's refusal saying it %s", err, c.want)
			}
		})
	}

	// The control: an overlay of a source file moves nothing and is applied.
	// Overlays of a file in a vendor directory that does not exist and of
	// vendor/modules.txt moved nothing here either and were applied too,
	// until the owner's ruling of 2026-12-20 refused every overlay entry at or
	// below the analysis root's vendor directory (DEFECTS.md D44,
	// TestAnOverlayAtOrBelowVendorIsRefused); each is refused now.
	root := modfileModule(t)
	writeFiles(t, root, map[string]string{
		"cmd/app/alt.go": "package main\n\nimport \"example.com/m/lib\"\n\nfunc main() { lib.G() }\n",
		"ov.json":        `{"Replace":{"cmd/app/main.go":"cmd/app/alt.go"}}`,
		"ovx.json":       `{"Replace":{"cmd/app/main.go":"cmd/app/alt.go","vendor/x.txt":"ov.json"}}`,
		"ovm.json":       `{"Replace":{"cmd/app/main.go":"cmd/app/alt.go","vendor/modules.txt":"ov.json"}}`,
	})
	t.Setenv("GOFLAGS", "-overlay=ov.json")
	res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	if err != nil || !loaded(res)["example.com/m/lib"] || res.Context.Mode != "readonly" {
		t.Errorf("an overlay of a source file: error %v", err)
	}
	for _, c := range []struct{ ov, entry string }{{"ovx.json", "vendor/x.txt"}, {"ovm.json", "vendor/modules.txt"}} {
		t.Setenv("GOFLAGS", "-overlay="+c.ov)
		res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
		if res != nil || !vendorRefusal(err, c.entry) {
			t.Errorf("%s: result %v, error %v; want the refusal of an entry below vendor/", c.ov, res != nil, err)
		}
	}
}

// The semantic review of d6599b5, on go.mod files a listing of a deleted
// directory would not show. On a case-insensitive filesystem a nested
// module's Go.mod is a go.mod to the Go command, which stats the name; and a
// directory that can be entered but not listed hides a go.mod from a
// listing: a nested module's, which the stat along the overlay's own entries
// sees, and the one in use, which the comparison with the go.mod `go env`
// found sees too. Each is refused.
func TestAnOverlayThatMovesDiscoveryUnlistedIsRefused(t *testing.T) {
	t.Run("Go.mod", func(t *testing.T) {
		root := canonical(t, t.TempDir())
		writeFiles(t, root, map[string]string{"probe": ""})
		if _, err := os.Stat(filepath.Join(root, "PROBE")); err != nil {
			t.Skip("the filesystem is case-sensitive; Go.mod is no go.mod here")
		}
		writeFiles(t, root, map[string]string{
			"go.mod":        "module example.com/m\n\ngo 1.24\n",
			"vend/n/Go.mod": "module example.com/nested\n\ngo 1.24\n",
			"vend/n/x.go":   "package x\n",
			"ov.json":       `{"Replace":{"vend":"","vend/n/x.go":"vend/n/x.go"}}`,
		})
		t.Setenv("GOWORK", "off")
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		_, err := Collect(Options{Dir: root, Patterns: []string{"./vend/n"}})
		if err == nil || !strings.Contains(err.Error(), "replaces a directory holding") {
			t.Errorf("error = %v, want DepMag's refusal", err)
		}
	})
	t.Run("a nested module below an unlistable directory", func(t *testing.T) {
		root := canonical(t, t.TempDir())
		writeFiles(t, root, map[string]string{
			"go.mod":        "module example.com/m\n\ngo 1.24\n",
			"vend/n/go.mod": "module example.com/nested\n\ngo 1.24\n",
			"vend/n/x.go":   "package x\n",
			"ov.json":       `{"Replace":{"vend":"","vend/n/x.go":"vend/n/x.go"}}`,
		})
		vend := filepath.Join(root, "vend")
		if err := os.Chmod(vend, 0o311); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(vend, 0o755) })
		if _, err := os.ReadDir(vend); err == nil {
			t.Skip("permissions do not stop listing here (running as root?)")
		}
		t.Setenv("GOWORK", "off")
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		_, err := Collect(Options{Dir: root, Patterns: []string{"./vend/n"}})
		if err == nil || !strings.Contains(err.Error(), "replaces a directory holding") {
			t.Errorf("error = %v, want DepMag's refusal", err)
		}
	})
	t.Run("the go.mod in use below an unlistable directory", func(t *testing.T) {
		root := canonical(t, t.TempDir())
		writeFiles(t, root, map[string]string{
			"go.mod":        "module example.com/m\n\ngo 1.24\n",
			"sub/x/go.mod":  "module example.com/n\n\ngo 1.24\n",
			"sub/x/main.go": "package main\n\nfunc main() {}\n",
			"sub/x/ov.json": `{"Replace":{"..":"","main.go":"main.go"}}`,
		})
		sub := filepath.Join(root, "sub")
		if err := os.Chmod(sub, 0o311); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(sub, 0o755) })
		if _, err := os.ReadDir(sub); err == nil {
			t.Skip("permissions do not stop listing here (running as root?)")
		}
		t.Setenv("GOWORK", "off")
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		_, err := Collect(Options{Dir: filepath.Join(sub, "x"), Patterns: []string{"."}})
		if err == nil || !strings.Contains(err.Error(), "replaces a directory holding") {
			t.Errorf("error = %v, want DepMag's refusal", err)
		}
	})
}

// D46's supported side, from the reviews of 9c40921: replacing the contents
// of a go.mod that exists, or of a go.work not in use, is applied, and the
// record follows the replacement (an -overlay beside a go.work in use is
// refused, DEFECTS.md D53), whatever the contents say, and whether or not the file on disk
// would load.
func TestAnOverlayReplacingAGoModOrGoWorkIsApplied(t *testing.T) {
	work := map[string]string{
		"go.work":   "go 1.24\n\nuse ./a\n",
		"more.work": "go 1.24\n\nuse (\n\t./a\n\t./b\n)\n",
		"a/go.mod":  "module example.com/a\n\ngo 1.24\n", "a/main.go": "package main\n\nfunc main() {}\n",
		"b/go.mod": "module example.com/b\n\ngo 1.24\n", "b/b.go": "package b\n",
	}
	for _, c := range []struct {
		name, dir, pattern string
		files              map[string]string
		module             bool
		gowork             string
		check              func(*Result) string
	}{
		{name: "renamed module", dir: ".", pattern: "./cmd/app",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n",
				"other.mod":       "module example.com/renamed\n\ngo 1.24\n",
				"cmd/app/main.go": "package main\n\nfunc main() {}\n",
				"ov.json":         `{"Replace":{"go.mod":"other.mod"}}`},
			check: func(r *Result) string {
				if len(r.MatchedPackages) != 1 || r.MatchedPackages[0] != "example.com/renamed/cmd/app" {
					return fmt.Sprintf("matched %v, want example.com/renamed/cmd/app", r.MatchedPackages)
				}
				return ""
			}},
		{name: "broken go.mod on disk", dir: ".", pattern: "./cmd/app",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n\nrequire (\n",
				"good.mod": "module example.com/m\n\ngo 1.24\n", "cmd/app/main.go": "package main\n\nfunc main() {}\n",
				"ov.json": `{"Replace":{"go.mod":"good.mod"}}`},
			check: func(r *Result) string {
				if !slices.Equal(r.MatchedPackages, []model.PackageID{"example.com/m/cmd/app"}) || r.Context.DeclaredGo != "1.24" {
					return fmt.Sprintf("matched %v, declared go %q; want example.com/m/cmd/app and the replacement's 1.24",
						r.MatchedPackages, r.Context.DeclaredGo)
				}
				return ""
			}},
		{name: "lowered go directive", dir: ".", pattern: "./cmd/app",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.99\n",
				"good.mod": "module example.com/m\n\ngo 1.24\n", "cmd/app/main.go": "package main\n\nfunc main() {}\n",
				"ov.json": `{"Replace":{"go.mod":"good.mod"}}`},
			check: func(r *Result) string {
				if r.Context.DeclaredGo != "1.24" {
					return fmt.Sprintf("declared go %q, want the replacement's 1.24", r.Context.DeclaredGo)
				}
				return ""
			}},
		// The semantic review of d6599b5: an entry that names a go.mod where
		// none is and puts none there adds nothing, and is applied.
		{name: "adds nothing", dir: ".", pattern: "./cmd/app",
			files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n",
				"cmd/app/main.go": "package main\n\nfunc main() {}\n",
				"ov.json":         `{"Replace":{"cmd/app/go.mod":"nothere.mod"}}`},
			check: func(r *Result) string {
				if !slices.Equal(r.MatchedPackages, []model.PackageID{"example.com/m/cmd/app"}) {
					return fmt.Sprintf("matched %v, want example.com/m/cmd/app", r.MatchedPackages)
				}
				return ""
			}},
		{name: "a go.work not in use", dir: "a", pattern: ".", gowork: "off",
			files: with(work, "a/ov.json", `{"Replace":{"../go.work":"../more.work"}}`),
			check: func(r *Result) string {
				if len(r.Context.Workspace) != 0 {
					return fmt.Sprintf("workspace %v, want none under GOWORK=off", r.Context.Workspace)
				}
				return ""
			}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			if c.module {
				writeModfileModule(t, root)
			}
			writeFiles(t, root, c.files)
			t.Setenv("GOWORK", c.gowork)
			t.Setenv("GOTOOLCHAIN", "local")
			t.Setenv("GOFLAGS", "-overlay=ov.json")
			res, err := Collect(Options{Dir: filepath.Join(root, c.dir), Patterns: []string{c.pattern}})
			if err != nil {
				t.Fatalf("refused a replacement of contents: %v", err)
			}
			if msg := c.check(res); msg != "" {
				t.Error(msg)
			}
		})
	}
}

// with is a copy of base with the pairs kv added.
func with(base map[string]string, kv ...string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

// DEFECTS.md D48: an inherited -mod=mod beside a -modfile declaring no go
// directive made the Go command write that file, a tracked file main never
// writes. The pair is refused before any Go command runs on the graph, and
// the -modfile is left as it was.
func TestModModWithAModfileWritesNothing(t *testing.T) {
	root := modfileModule(t)
	alt := filepath.Join(root, "alt", "alt.mod")
	body := "module example.com/m\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./depB\n"
	writeFiles(t, root, map[string]string{"alt/alt.mod": body})
	t.Setenv("GOWORK", "")
	t.Setenv("GOFLAGS", "-mod=mod -modfile=alt/alt.mod")
	_, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	var conflict *buildctx.ConflictError
	if !errors.As(err, &conflict) {
		t.Errorf("error = %v, want the -mod=mod and -modfile conflict", err)
	}
	if got, err := os.ReadFile(alt); err != nil || string(got) != body {
		t.Errorf("alt/alt.mod changed:\n%s", got)
	}
}

// DEFECTS.md D48: an inherited -mod=mod beside an -overlay whose replacement
// imports a module replaced locally and not required made the Go command
// add the requirement to go.mod, offline, where main, which never applied the
// overlay, wrote nothing. The pair is refused and go.mod is left as it was.
func TestModModWithAnOverlayWritesNothing(t *testing.T) {
	root := canonical(t, t.TempDir())
	gomod := "module example.com/m\n\ngo 1.24\n\nreplace example.com/dep => ./depA\n"
	writeFiles(t, root, map[string]string{
		"go.mod":          gomod,
		"depA/go.mod":     "module example.com/dep\n\ngo 1.24\n",
		"depA/dep.go":     "package dep\n\nfunc F() {}\n",
		"cmd/app/main.go": "package main\n\nfunc main() {}\n",
		"ovl/main.go.txt": "package main\n\nimport \"example.com/dep\"\n\nfunc main() { dep.F() }\n",
		"ov.json":         `{"Replace":{"cmd/app/main.go":"ovl/main.go.txt"}}`,
	})
	t.Setenv("GOWORK", "")
	t.Setenv("GOFLAGS", "-mod=mod -overlay=ov.json")
	_, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	var conflict *buildctx.ConflictError
	if !errors.As(err, &conflict) || !strings.Contains(err.Error(), "-overlay") {
		t.Errorf("error = %v, want the -mod=mod and -overlay conflict", err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "go.mod")); err != nil || string(got) != gomod {
		t.Errorf("go.mod changed:\n%s", got)
	}
}

// DEFECTS.md D53: in workspace mode the Go command writes a missing checksum
// into go.work.sum under -mod=readonly, so an -overlay main never applied
// could make it write where main did not. A go.work in use beside an -overlay
// is refused, and no go.work.sum appears.
func TestAWorkspaceWithAnOverlayIsRefused(t *testing.T) {
	root := canonical(t, t.TempDir())
	writeFiles(t, root, map[string]string{
		"go.work":   "go 1.24\n\nuse ./a\n",
		"a/go.mod":  "module example.com/a\n\ngo 1.24\n",
		"a/main.go": "package main\n\nfunc main() {}\n",
		"a/ov.json": `{"Replace":{"main.go":"main.go"}}`,
	})
	t.Setenv("GOWORK", "")
	t.Setenv("GOFLAGS", "-overlay=ov.json")
	_, err := Collect(Options{Dir: filepath.Join(root, "a"), Patterns: []string{"."}})
	var conflict *buildctx.ConflictError
	if !errors.As(err, &conflict) || conflict.Setting != "workspace mode" {
		t.Errorf("error = %v, want the workspace mode and -overlay conflict", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.work.sum")); !os.IsNotExist(err) {
		t.Errorf("go.work.sum: %v, want none written", err)
	}
	// Without the go.work, the same overlay is applied.
	t.Setenv("GOWORK", "off")
	if _, err := Collect(Options{Dir: filepath.Join(root, "a"), Patterns: []string{"."}}); err != nil {
		t.Errorf("under GOWORK=off: %v, want the overlay applied", err)
	}
}

// loggingGo puts a `go` on the path that appends each invocation's argument
// vector, one element per unit-separator byte, then a group-separator byte
// and the GOFLAGS it received, ending at a record-separator byte, to the
// returned log, and then runs the real one. The log tells
// environment discovery, the directive reads and the loads apart by the
// first argument, and shows where each argument ends (DEFECTS.md D57).
func loggingGo(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the logging go is a shell script")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	log := filepath.Join(shim, "log")
	writeFiles(t, shim, map[string]string{"go": "#!/bin/sh\n{ printf '%s\\037' \"$@\"; printf '\\035%s\\036' \"$GOFLAGS\"; } >> '" +
		log + "'\nexec '" + real + "' \"$@\"\n"})
	if err := os.Chmod(filepath.Join(shim, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// goRun is one invocation a loggingGo log recorded: its argument vector,
// and the GOFLAGS entries it received, split as the Go command splits them.
type goRun struct {
	cmd     string
	argv    []string
	entries []string
}

// goflagsLog reads a loggingGo log. Records end at a record-separator byte,
// arguments at a unit-separator byte and the vector at a group-separator
// byte, so an argument holding a tab, newline or carriage return is read
// back whole.
func goflagsLog(t *testing.T, log string) []goRun {
	t.Helper()
	out, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var got []goRun
	for _, rec := range strings.Split(strings.TrimSuffix(string(out), "\x1e"), "\x1e") {
		args, goflags, _ := strings.Cut(rec, "\x1d")
		argv := strings.Split(strings.TrimSuffix(args, "\x1f"), "\x1f")
		got = append(got, goRun{argv[0], argv,
			strings.FieldsFunc(goflags, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' })})
	}
	return got
}

// tagsArgs are the -tags arguments of a logged `go list`, and tagsEntries
// the -tags entries of the GOFLAGS it received.
func tagsArgs(run goRun) (args, entries []string) {
	for _, a := range run.argv[1:] {
		if strings.HasPrefix(a, "-tags=") {
			args = append(args, a)
		}
	}
	for _, e := range run.entries {
		if strings.HasPrefix(e, "-tags=") {
			entries = append(entries, e)
		}
	}
	return args, entries
}

// DEFECTS.md D47's first row: `-tags=enterprise<U+00A0>b` is one entry
// carrying one tag, to the Go command and to DepMag alike. On the tags
// fixture `//go:build enterprise` gates a file importing net/http/httptest,
// so the tag's activation is a package in the graph, asserted by
// membership. The Go command's own reading is established first, through
// `go list` with the raw GOFLAGS: `-tags=enterprise` reaches httptest and
// the no-break-space entry does not, since its one tag is not `enterprise`.
// Then DepMag: the one tag recorded, passed intact to every `go list` after
// reconstruction, as one argument of its command line and as no GOFLAGS
// entry (DEFECTS.md D57), and httptest excluded; split on any white space,
// the entry became `-tags=enterprise` and a bare `b`, httptest was reached,
// and the record named a context the Go command never had. `go env`
// receives the raw string, which it does not validate; the directive read
// none, and no tags on its command line.
func TestANoBreakSpaceStaysInsideATagsEntry(t *testing.T) {
	log := loggingGo(t)
	dir := fixture(t, "tags")
	const tagged = "net/http/httptest"
	cases := []struct {
		goflags string
		tags    []string
		reaches bool
	}{
		{"-tags=enterprise", []string{"enterprise"}, true},
		{"-tags=enterprise\u00a0b", []string{"enterprise\u00a0b"}, false},
	}
	for _, c := range cases {
		cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./cmd/t")
		cmd.Dir = dir
		cmd.Env = append(append(cmd.Environ(), gotool.Offline...), "GOFLAGS="+c.goflags)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("fixture broken: GOFLAGS=%q go list: %v", c.goflags, err)
		}
		if has := slices.Contains(strings.Split(strings.TrimSpace(string(out)), "\n"), tagged); has != c.reaches {
			t.Fatalf("fixture broken: under GOFLAGS=%q the Go command reaches %s: %v, want %v", c.goflags, tagged, has, c.reaches)
		}
	}
	for _, c := range cases {
		if err := os.Remove(log); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		t.Setenv("GOFLAGS", c.goflags)
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/t"}})
		if err != nil {
			t.Fatalf("GOFLAGS=%q: %v", c.goflags, err)
		}
		if !slices.Equal(res.Context.Tags, c.tags) {
			t.Errorf("GOFLAGS=%q: recorded tags %q, want %q", c.goflags, res.Context.Tags, c.tags)
		}
		if has := loaded(res)[tagged]; has != c.reaches {
			t.Errorf("GOFLAGS=%q: %s loaded: %v, want %v", c.goflags, tagged, has, c.reaches)
		}
		want := "-tags=" + strings.Join(c.tags, ",")
		var lists int
		for _, run := range goflagsLog(t, log) {
			switch run.cmd {
			case "env":
				if !slices.Equal(run.entries, []string{c.goflags}) {
					t.Errorf("GOFLAGS=%q: go env received %q, want the inherited value", c.goflags, run.entries)
				}
			case "mod", "work":
				if args, _ := tagsArgs(run); len(run.entries) != 0 || len(args) != 0 {
					t.Errorf("GOFLAGS=%q: go %s received %q and %q, want no entry and no tags", c.goflags, run.cmd, run.entries, run.argv)
				}
			case "list":
				lists++
				if args, entries := tagsArgs(run); !slices.Equal(args, []string{want}) || len(entries) != 0 {
					t.Errorf("GOFLAGS=%q: go list received arguments %q and GOFLAGS %q, want the one argument %q and no -tags entry",
						c.goflags, run.argv, run.entries, want)
				}
			}
		}
		if lists == 0 {
			t.Fatalf("GOFLAGS=%q: the logging go saw no go list", c.goflags)
		}
	}
}

// DEFECTS.md D47's other rows, and a bare -mod: a malformed entry is refused
// by DepMag before any load, naming the entry in its escaped form, whether
// the entry is one DepMag interprets (-overlay, -modfile, -mod), passes on
// (-trimpath) or neither (stray). Environment discovery runs first, under
// the raw GOFLAGS, which `go env` does not validate; no `go list` follows,
// so nothing is analysed where the Go command builds nothing, and no overlay
// is applied. `-mod=`, an empty value, is admitted as unset.
func TestMalformedGoflagsEntriesAreRefusedBeforeAnyLoad(t *testing.T) {
	log := loggingGo(t)
	dir := fixture(t, "tags")
	for _, tc := range []struct{ goflags, entry, reason string }{
		{"-trimpath\v-overlay=ov.json", "-trimpath\v-overlay=ov.json", "invisible character"},
		{"---overlay=ov.json", "---overlay=ov.json", "is not a flag"},
		{"---trimpath", "---trimpath", "is not a flag"},
		{"-overlay=ov.json stray", "stray", "is not a flag"},
		{"-trimpath -modfile", "-modfile", "needs a value"},
		{"-mod", "-mod", "needs a value"},
	} {
		if err := os.Remove(log); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		t.Setenv("GOFLAGS", tc.goflags)
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/t"}})
		if res != nil || err == nil {
			t.Errorf("GOFLAGS=%q: result %v, error %v; want a refusal and no result", tc.goflags, res != nil, err)
			continue
		}
		if msg := err.Error(); !strings.HasPrefix(msg, "GOFLAGS entry "+strconv.Quote(tc.entry)) || !strings.Contains(msg, tc.reason) {
			t.Errorf("GOFLAGS=%q: error %q, want it to name %s and say %q", tc.goflags, msg, strconv.Quote(tc.entry), tc.reason)
		}
		var saw []string
		for _, run := range goflagsLog(t, log) {
			saw = append(saw, run.cmd)
		}
		if !slices.Equal(saw, []string{"env"}) {
			t.Errorf("GOFLAGS=%q: the Go command ran %q, want environment discovery alone", tc.goflags, saw)
		}
	}
	t.Setenv("GOFLAGS", "-mod=")
	res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/t"}})
	if err != nil {
		t.Fatalf("GOFLAGS=-mod=: %v, want the empty value read as unset", err)
	}
	if res.Context.Mode != buildctx.ModeReadonly {
		t.Errorf("GOFLAGS=-mod=: mode %q, want readonly", res.Context.Mode)
	}
}

// DEFECTS.md D57: a tag typed on the command line that holds a tab, newline
// or carriage return. Rendered into the collection's GOFLAGS, it ended the
// -tags entry and began another: `enterprise<TAB>-overlay=ov.json` applied
// an overlay the record left null, so the replacement's import, container/ring,
// was loaded with the overlay recorded as none; `x<TAB>-mod=mod` put the Go
// command in mod mode after DepMag's -mod=readonly, and it wrote a `go`
// directive into a go.mod lacking one, with the record saying readonly
// (§9.3, §2.2.1). The tags now reach every `go list` as one argument, which
// the Go command reads as the one tag typed: measured first with the Go
// command itself, where that argument reaches neither httptest nor ring. So
// each payload records its one tag, applies no overlay, loads neither
// package, leaves go.mod and go.sum byte for byte as they were, and reaches
// `go list` as one argument with no -tags, -overlay or -mod=mod entry in
// GOFLAGS; the plain tag is the control.
func TestACommandLineTagHoldingASeparatorAddsNoEntry(t *testing.T) {
	log := loggingGo(t)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")

	// The tags fixture, copied beside an overlay replacing its main.go by a
	// file importing container/ring, and a module without a go directive.
	tagged := canonical(t, t.TempDir())
	src := fixture(t, "tags")
	for _, f := range []string{"go.mod", "cmd/t/main.go", "cmd/t/enterprise.go"} {
		b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		writeFiles(t, tagged, map[string]string{f: string(b)})
	}
	writeFiles(t, tagged, map[string]string{
		"alt_main.go": "package main\n\nimport _ \"container/ring\"\n\nfunc main() {}\n",
		"ov.json": `{"Replace":{` + jsonString(filepath.Join(tagged, "cmd", "t", "main.go")) + `:` +
			jsonString(filepath.Join(tagged, "alt_main.go")) + `}}`,
	})
	bare := canonical(t, t.TempDir())
	writeFiles(t, bare, map[string]string{"go.mod": "module example.com/m\n", "cmd/app/main.go": "package main\n\nfunc main() {}\n"})

	const httptest, ring = "net/http/httptest", "container/ring"
	for _, c := range []struct {
		dir, pattern, tags string
		reaches            []string // of httptest and ring
	}{
		{tagged, "./cmd/t", "enterprise", []string{httptest}},
		{tagged, "./cmd/t", "enterprise\t-overlay=ov.json", nil},
		{tagged, "./cmd/t", "enterprise\n-overlay=ov.json", nil},
		{tagged, "./cmd/t", "enterprise\r-overlay=ov.json", nil},
		{bare, "./cmd/app", "x\t-mod=mod", nil},
	} {
		// The Go command's own reading of the argument, on a load that
		// writes nothing: a control, so that the tag's meaning is measured.
		cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "-tags="+c.tags, c.pattern)
		cmd.Dir = c.dir
		cmd.Env = append(append(cmd.Environ(), gotool.Offline...), "GOFLAGS=-mod=readonly")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("fixture broken: go list -tags=%q: %v", c.tags, err)
		}
		listed := strings.Split(strings.TrimSpace(string(out)), "\n")
		for _, p := range []string{httptest, ring} {
			if has := slices.Contains(listed, p); has != slices.Contains(c.reaches, p) {
				t.Fatalf("fixture broken: go list -tags=%q reaches %s: %v", c.tags, p, has)
			}
		}

		if err := os.Remove(log); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		before := moduleFiles(t, c.dir, "go.mod", "go.sum")
		res, err := Collect(Options{Dir: c.dir, Patterns: []string{c.pattern}, Flags: buildctx.Flags{Tags: c.tags}})
		unchanged(t, "--tags="+strconv.Quote(c.tags), before, moduleFiles(t, c.dir, "go.mod", "go.sum"))
		if err != nil {
			t.Fatalf("--tags=%q: %v", c.tags, err)
		}
		if !slices.Equal(res.Context.Tags, []string{c.tags}) || res.Context.Overlay != nil || res.Context.Mode != buildctx.ModeReadonly {
			t.Errorf("--tags=%q: recorded tags %q, overlay %v, mode %q; want the one tag, no overlay, readonly",
				c.tags, res.Context.Tags, res.Context.Overlay, res.Context.Mode)
		}
		for _, p := range []string{httptest, ring} {
			if has := loaded(res)[p]; has != slices.Contains(c.reaches, p) {
				t.Errorf("--tags=%q: %s loaded: %v, want %v", c.tags, p, has, !has)
			}
		}
		var lists int
		for _, run := range goflagsLog(t, log) {
			if run.cmd != "list" {
				continue
			}
			lists++
			args, entries := tagsArgs(run)
			if !slices.Equal(args, []string{"-tags=" + c.tags}) || len(entries) != 0 {
				t.Errorf("--tags=%q: go list received arguments %q and GOFLAGS %q, want the tag as one argument and no -tags entry",
					c.tags, run.argv, run.entries)
			}
			for _, e := range run.entries {
				if name, _, _ := strings.Cut(strings.TrimLeft(e, "-"), "="); name == "overlay" || e == "-mod=mod" {
					t.Errorf("--tags=%q: the tag added the GOFLAGS entry %q to go list", c.tags, e)
				}
			}
		}
		if lists == 0 {
			t.Fatalf("--tags=%q: the logging go saw no go list", c.tags)
		}
	}
}
