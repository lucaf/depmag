package collect

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
// invocation receives and runs the real one: every invocation after `go env`
// carries the preserved entries, and none carries -race, which changes the
// graph without being in the recorded context (DEFECTS.md D43). The `go env`
// that discovers the context runs under the inherited GOFLAGS, unchanged.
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
	t.Setenv("GOFLAGS", "-modcacherw -race -trimpath")

	if _, err := Collect(Options{Dir: fixture(t, "twotargets"), Patterns: []string{"./cmd/alpha"}}); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var sawList bool
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		cmd, goflags, _ := strings.Cut(line, "\t")
		if cmd == "env" {
			continue
		}
		sawList = sawList || cmd == "list"
		got := map[string]bool{}
		for _, f := range strings.Fields(goflags) {
			got[f] = true
		}
		if !got["-modcacherw"] || !got["-trimpath"] || got["-race"] {
			t.Errorf("go %s ran with GOFLAGS %q: want -modcacherw and -trimpath, and no -race", cmd, goflags)
		}
	}
	if !sawList {
		t.Fatalf("the logging go saw no go list:\n%s", out)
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
		res, err := Collect(Options{Dir: root, Patterns: []string{"./app/cmd/app"}})
		if err != nil {
			t.Fatal(err)
		}
		if res.Context.DeclaredGo != "1.23" {
			t.Errorf("declared go %q, want the overlaid go.work's 1.23", res.Context.DeclaredGo)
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
	// first, so the graph reaches lib and the directives are go 1.25.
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
		check(t, dir)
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

// DEFECTS.md D46: the module and workspace are found from `go env`, which
// does not read an overlay, and `go list` reads it. An overlay that adds or
// deletes a go.mod or go.work, or replaces the directory holding the one in
// use, is refused with the entry named, as is one naming vendor/modules.txt,
// as ruled; measured, the Go command uses a go.work only the overlay adds
// while `go env GOWORK` stays empty. The controls, a source file and a file
// in a vendor directory that does not exist, are applied: under the -mod the
// collection always passes, the Go command does not look for vendor/.
func TestAnOverlayThatMovesDiscoveryIsRefused(t *testing.T) {
	for _, c := range []struct{ name, entry, want string }{
		{"adds go.work", `"go.work":"repl.txt"`, "adds go.work"},
		{"adds go.mod", `"cmd/app/go.mod":"repl.txt"`, "adds go.mod"},
		{"deletes go.mod", `"go.mod":""`, "deletes go.mod"},
		{"names vendor/modules.txt", `"vendor/modules.txt":"repl.txt"`, "names vendor/modules.txt"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := modfileModule(t)
			writeFiles(t, root, map[string]string{
				"repl.txt": "go 1.24\n\nuse .\n",
				"ov.json":  `{"Replace":{` + c.entry + `}}`,
			})
			t.Setenv("GOWORK", "")
			t.Setenv("GOFLAGS", "-overlay=ov.json")
			_, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want a refusal saying it %s", err, c.want)
			}
		})
	}
	// The code review of eb6cd8a: deleting the directory that holds the
	// go.mod `go env` found, from inside it. The Go command then takes the
	// parent's module as the main one, which `go env GOMOD` does not show.
	t.Run("deletes the directory holding go.mod", func(t *testing.T) {
		root := modfileModule(t)
		writeFiles(t, root, map[string]string{
			"tools/go.mod":  "module example.com/tools\n\ngo 1.24\n",
			"tools/t/t.go":  "package t\n",
			"tools/ov.json": `{"Replace":{` + jsonString(filepath.Join(root, "tools")) + `:""}}`,
		})
		t.Setenv("GOWORK", "")
		t.Setenv("GOFLAGS", "-overlay=ov.json")
		_, err := Collect(Options{Dir: filepath.Join(root, "tools"), Patterns: []string{"../cmd/app"}})
		if err == nil || !strings.Contains(err.Error(), "replaces the directory holding") {
			t.Errorf("error = %v, want a refusal saying it replaces the directory holding the go.mod", err)
		}
	})

	// The semantic review of eb6cd8a, on a module nested in another: from
	// sub/x, the directory holding sub/go.mod deleted through a relative `..`
	// key, with a child put back as the format allows; and sub/go.mod
	// replaced by a file that is missing, or by a directory, which the Go
	// command takes as a deletion, under a -modfile so that nothing else
	// refuses it. Each makes the parent module the main one.
	for _, c := range []struct{ name, entries, want string }{
		{"deletes the parent through ..", `"..":"","main.go":"main.go"`, "replaces the directory holding"},
		{"go.mod replaced by a missing file", `"../go.mod":"nothere.mod"`, "deletes go.mod"},
		{"go.mod replaced by a directory", `"../go.mod":"../../depB"`, "deletes go.mod"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := modfileModule(t)
			writeFiles(t, root, map[string]string{
				"sub/go.mod":    "module example.com/n\n\ngo 1.24\n",
				"sub/alt.mod":   "module example.com/n\n\ngo 1.24\n",
				"sub/x/main.go": "package main\n\nfunc main() {}\n",
				"sub/x/ov.json": `{"Replace":{` + c.entries + `}}`,
			})
			t.Setenv("GOWORK", "")
			t.Setenv("GOFLAGS", "-modfile=../alt.mod -overlay=ov.json")
			_, err := Collect(Options{Dir: filepath.Join(root, "sub", "x"), Patterns: []string{"."}})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %v, want a refusal saying it %s", err, c.want)
			}
		})
	}

	// The controls: an overlay of a source file, and of a file in a vendor
	// directory that does not exist, move nothing and are applied.
	root := modfileModule(t)
	writeFiles(t, root, map[string]string{
		"cmd/app/alt.go": "package main\n\nimport \"example.com/m/lib\"\n\nfunc main() { lib.G() }\n",
		"ov.json":        `{"Replace":{"cmd/app/main.go":"cmd/app/alt.go","vendor/x.txt":"ov.json"}}`,
	})
	t.Setenv("GOFLAGS", "-overlay=ov.json")
	res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	if err != nil || !loaded(res)["example.com/m/lib"] || res.Context.Mode != "readonly" {
		t.Errorf("an overlay of a source file and a vendor file: error %v, mode %v", err, res)
	}
}
