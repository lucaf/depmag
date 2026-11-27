package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/report"
)

// TestOutsideTargetsAndTypedPathsFixture is ADR-0011's fixture: which paths a
// result may show, and how a target outside the analysis root is recorded
// (§9.4). It is built at run time in t.TempDir() because its inputs must be
// absolute, so nothing machine-local is committed. T is the temporary
// directory; HOME is T, GOCACHE and GOENV keep their values, and GOMODCACHE is
// T/gomodcache, built here, so that the sanitizer's home rewrite would reach
// every absolute string if it were applied to a result.
//
// T/out/side is the adversarial string: it is a `replace` target, which the
// user wrote in go.mod and DepMag resolves, and it is also a configuration
// pattern, a build tag and a toolchain suffix, which DepMag does not resolve.
// Each subtest is one run of the ADR, named by its number; run23 is the same
// outside folder typed twice in one invocation, by its absolute and its
// relative path, which must give one label and one location; run24 and run25
// were added by the reviews of 2e92658 (below).
//
// Nothing is asserted about a path in standard error: the ruling permits one.
func TestOutsideTargetsAndTypedPathsFixture(t *testing.T) {
	goenv := func(key string) string {
		out, err := exec.Command("go", "env", key).Output()
		if err != nil {
			t.Fatalf("go env %s: %v", key, err)
		}
		return strings.TrimSpace(string(out))
	}
	gocache, goenvFile, goroot := goenv("GOCACHE"), goenv("GOENV"), goenv("GOROOT")
	T := t.TempDir()
	side := T + "/out/side"

	fx := outsideFixture{t: t, T: T}
	fx.build()

	t.Setenv("HOME", T)
	t.Setenv("GOCACHE", gocache)
	t.Setenv("GOENV", goenvFile)
	t.Setenv("GOMODCACHE", filepath.Join(T, "gomodcache"))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")

	root, rootCmd := filepath.Join(T, "root"), filepath.Join(T, "root", "cmd")
	c1, c2 := filepath.Join(T, "c1", "proj"), filepath.Join(T, "c2", "x", "y", "proj")
	app := T + "/root/cmd/app"

	t.Run("run01", func(t *testing.T) {
		code, out, errb := fx.run(t, rootCmd, "surface", "--json", "--tags="+side, app)
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"./cmd/app"})
		eq(t, "target_locations", doc["target_locations"], []any{})
		eq(t, "tags", path(doc, "effective_context", "tags"), []any{side})
		if !rulePattern(path(doc, "config", "declared_rules"), side) {
			t.Errorf("declared_rules lacks the pattern %s: %v", side, path(doc, "config", "declared_rules"))
		}
		if !rulePattern(path(doc, "findings", "unmatched_rules"), side) {
			t.Errorf("unmatched_rules lacks the pattern %s: %v", side, path(doc, "findings", "unmatched_rules"))
		}
		for _, m := range []string{"example.com/dep", "example.com/side"} {
			if w := path(moduleRecord(t, doc, m), "replace", "path_withheld"); w != true {
				t.Errorf("%s: path_withheld %v, want true", m, w)
			}
		}
		if n := strings.Count(out, T); n != 3 {
			t.Errorf("T occurs %d times in the document, want 3 (the tag, and the pattern twice):\n%s", n, out)
		}
		if strings.Contains(out, "~/") {
			t.Errorf("the document carries ~/:\n%s", out)
		}
	})

	t.Run("run02", func(t *testing.T) {
		code, out, errb := fx.run(t, rootCmd, "surface", "--tags="+side, app)
		mustExit(t, code, exitOK, errb)
		for _, want := range []string{
			"tags: [" + side + "]",
			"example.com/side  [replace -> a directory outside the analysis root]",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("the screen lacks %q:\n%s", want, out)
			}
		}
		_, findings, _ := strings.Cut(out, "\n  Findings\n")
		if !strings.Contains(findings, side) {
			t.Errorf("the pattern %s is not under Findings:\n%s", side, out)
		}
		if n := strings.Count(out, T); n != 2 {
			t.Errorf("T occurs %d times on the screen, want 2 (the tag's line and the pattern's):\n%s", n, out)
		}
		if strings.Contains(out, "~/") {
			t.Errorf("the screen carries ~/:\n%s", out)
		}
	})

	// The command run 3 prints, which run 4 must print byte for byte.
	var printed []string
	t.Run("run03", func(t *testing.T) {
		var code int
		var out, errb string
		cmds := recording(func() { code, out, errb = fx.run(t, rootCmd, "who", "--tags="+side, app, "example.com/dep") })
		mustExit(t, code, exitOK, errb)
		if len(cmds) != 1 {
			t.Fatalf("who printed %d commands, want 1: %v\n%s", len(cmds), cmds, out)
		}
		printed = cmds[0]
		if len(printed) != 8 || printed[0] != "impact" ||
			printed[1] != "--goos="+runtime.GOOS || printed[2] != "--goarch="+runtime.GOARCH ||
			!strings.HasPrefix(printed[3], "--cgo=") || printed[4] != "--tags="+side ||
			printed[5] != "--tests=exclude" || printed[6] != "./app" || printed[7] != "example.com/dep" {
			t.Errorf("the suggested command is %q; want impact, the context, the tag absolute and "+
				"verbatim, --tests=exclude, ./app and example.com/dep", printed)
		}
		if !strings.Contains(out, report.CommandLine(printed)) {
			t.Errorf("the screen does not print %s:\n%s", report.CommandLine(printed), out)
		}
		if code, _, errb := fx.run(t, rootCmd, printed...); code != exitOK {
			t.Errorf("the printed command exits %d from %s: %s", code, rootCmd, errb)
		}
	})

	t.Run("run04", func(t *testing.T) {
		if printed == nil {
			// Run on its own: take run 3's command from its own run.
			cmds := recording(func() { fx.run(t, rootCmd, "who", "--tags="+side, app, "example.com/dep") })
			if len(cmds) != 1 {
				t.Fatalf("who printed %d commands, want 1", len(cmds))
			}
			printed = cmds[0]
		}
		code, out, errb := fx.run(t, rootCmd, "impact", "--tags="+side, app, "example.com/dep/x")
		mustExit(t, code, exitError, errb)
		if out != "" {
			t.Errorf("a refusal printed a result: %q", out)
		}
		if !strings.Contains(errb, report.CommandLine(printed)+"\n") {
			t.Errorf("standard error does not carry run 3's command %s byte for byte:\n%s",
				report.CommandLine(printed), errb)
		}
	})

	t.Run("run05", func(t *testing.T) {
		for _, args := range [][]string{
			{"surface", "--json", app},
			{"surface", app},
			{"who", app, "example.com/dep"},
			{"impact", app, "example.com/dep/x"},
		} {
			withTag := append([]string{args[0], "--tags=" + side}, args[1:]...)
			x1, o1, e1 := fx.run(t, rootCmd, withTag...)
			t.Setenv("GOFLAGS", "-tags="+side)
			x2, o2, e2 := fx.run(t, rootCmd, args...)
			t.Setenv("GOFLAGS", "")
			if x1 != x2 || o1 != o2 || e1 != e2 {
				t.Errorf("%v: GOFLAGS=-tags gives exit %d and\n%s%s\nwhere --tags gives exit %d and\n%s%s",
					args, x2, o2, e2, x1, o1, e1)
			}
		}
	})

	t.Run("run06", func(t *testing.T) {
		ov := T + "/out/ov.json"
		t.Setenv("GOFLAGS", "-overlay="+ov)
		code, out, errb := fx.run(t, rootCmd, "surface", "--json", app)
		mustExit(t, code, exitOK, errb)
		body, err := os.ReadFile(ov)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		eq(t, "overlay", path(decode(t, out), "effective_context", "overlay"),
			map[string]any{"rel_path": nil, "digest": hex.EncodeToString(sum[:])})
		code, scr, errs := fx.run(t, rootCmd, "surface", app)
		mustExit(t, code, exitOK, errs)
		for _, s := range []string{out, errb, scr, errs} {
			if strings.Contains(s, ov) {
				t.Errorf("%s reached output:\n%s", ov, s)
			}
		}
	})

	t.Run("run07", func(t *testing.T) {
		if !strings.HasPrefix(runtime.Version(), "go1.") {
			t.Skip("a go.work toolchain line needs a release toolchain, not", runtime.Version())
		}
		dir := filepath.Join(T, "rootw", "cmd")
		code, out, errb := fx.run(t, dir, "surface", "--json", T+"/rootw/cmd/app")
		mustExit(t, code, exitOK, errb)
		eq(t, "declared_toolchain", path(decode(t, out), "effective_context", "declared_toolchain"),
			runtime.Version()+"-"+side)
		var whoOut string
		cmds := recording(func() { code, whoOut, errb = fx.run(t, dir, "who", T+"/rootw/cmd/app", "example.com/dep") })
		mustExit(t, code, exitOK, errb)
		if len(cmds) == 0 {
			t.Fatalf("who printed no command:\n%s", whoOut)
		}
		for _, c := range cmds {
			line := report.CommandLine(c)
			if strings.Contains(line, "toolchain") || strings.Contains(line, T) {
				t.Errorf("the suggested command carries the toolchain or T: %s", line)
			}
		}
	})

	t.Run("run08", func(t *testing.T) {
		for _, c := range []struct{ typed, label, below string }{
			{T + "/gomodcache/corp.example/dep@v1.0.0/p", "module:corp.example/dep:p", "gomodcache/corp.example/dep@v1.0.0/p"},
			{T + "/fixed/fixdep", "module:example.com/fixdep:.", "fixed/fixdep"},
			{T + "/fixed/fixlib", "module:example.com/fixlib:.", "fixed/fixlib"},
		} {
			var docs, screens [2]string
			for i, copy := range []struct{ dir, up string }{{c1, "./../../"}, {c2, "./../../../../"}} {
				code, out, errb := fx.run(t, copy.dir, "surface", "--json", c.typed)
				mustExit(t, code, exitOK, errb)
				doc := decode(t, out)
				eq(t, c.typed+" target", doc["target"], []any{c.label})
				eq(t, c.typed+" target_locations", doc["target_locations"],
					[]any{map[string]any{"target": c.label, "relative_path": copy.up + c.below}})
				delete(doc, "target_locations")
				docs[i] = mustMarshal(t, doc)

				code, scr, errb := fx.run(t, copy.dir, "surface", c.typed)
				mustExit(t, code, exitOK, errb)
				want := "Target\n  " + c.label + "\n    at " + copy.up + c.below + "\n"
				if !strings.Contains(scr, want) {
					t.Errorf("from %s, %s: the Target block is not %q:\n%s", copy.dir, c.typed, want, scr)
				}
				screens[i] = strings.Replace(scr, "\n    at "+copy.up+c.below+"\n", "\n    at <relative path>\n", 1)
			}
			if docs[0] != docs[1] {
				t.Errorf("%s: with target_locations removed the two copies' documents differ:\n%s\n%s", c.typed, docs[0], docs[1])
			}
			if screens[0] != screens[1] {
				t.Errorf("%s: apart from the at line the two copies' screens differ:\n%s\n%s", c.typed, screens[0], screens[1])
			}
		}
	})

	t.Run("run09", func(t *testing.T) {
		if first(goroot) == first(T) {
			t.Skip("GOROOT and the temporary directory share their first directory, so the climb does not reach the filesystem root")
		}
		code, out, errb := fx.run(t, rootCmd, "surface", "--json", "./app", goroot+"/src/errors")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"./cmd/app", "std:errors"})
		want := "./" + strings.Repeat("../", depth(root)) + strings.TrimPrefix(filepath.ToSlash(goroot), "/") + "/src/errors"
		eq(t, "target_locations", doc["target_locations"],
			[]any{map[string]any{"target": "std:errors", "relative_path": want}})
	})

	t.Run("run10", func(t *testing.T) {
		code, out, errb := fx.run(t, rootCmd, "surface", "--json", "./app", T+"/groot/src/errors")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"./cmd/app", "std:errors"})
		eq(t, "target_locations", doc["target_locations"],
			[]any{map[string]any{"target": "std:errors", "relative_path": "./../groot/src/errors"}})
	})

	t.Run("run11", func(t *testing.T) {
		code, out, errb := fx.run(t, c1, "surface", "--json", T+"/gomodcache/corp.example/!dep@v1.0.0/p")
		mustExit(t, code, exitOK, errb)
		eq(t, "target", decode(t, out)["target"], []any{"module:corp.example/Dep:p"})
	})

	t.Run("run12", func(t *testing.T) {
		code, out, errb := fx.run(t, c1, "surface", "--json", T+"/lnk")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/fixdep:."})
		eq(t, "target_locations", doc["target_locations"],
			[]any{map[string]any{"target": "module:example.com/fixdep:.", "relative_path": "./../../lnk"}})
	})

	// Run 13's unit half is internal/collect's
	// TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs. End to end it
	// needs a symbolic link crossing a top-level directory above T, and is
	// skipped where there is none, as under a governed session's GOTMPDIR.
	t.Run("run13", func(t *testing.T) {
		real, err := filepath.EvalSymlinks(T)
		if err != nil {
			t.Fatal(err)
		}
		if first(real) == first(T) {
			t.Skip("no symbolic link crosses a top-level directory above the temporary directory")
		}
		ws := filepath.Join(T, "ws")
		writeFiles(t, ws, map[string]string{
			"go.work":    "go 1.24\n\nuse " + filepath.Join(real, "ws", "app") + "\n",
			"app/go.mod": "module example.com/app\n\ngo 1.24\n",
			"app/a.go":   "package app\n",
		})
		code, out, errb := fx.run(t, ws, "surface", "--json", real+"/ws/app/...")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/app:..."})
		want := "./" + strings.Repeat("../", depth(ws)) + strings.TrimPrefix(filepath.ToSlash(real), "/") + "/ws/app/..."
		eq(t, "target_locations", doc["target_locations"],
			[]any{map[string]any{"target": "module:example.com/app:...", "relative_path": want}})
		code, out, errb = fx.run(t, filepath.Join(real, "ws"), "surface", "--json", "./app/...")
		mustExit(t, code, exitOK, errb)
		eq(t, "target from the real spelling", decode(t, out)["target"], []any{"./app/..."})
	})

	t.Run("run14", func(t *testing.T) {
		code, out, errb := fx.run(t, root, "surface", "--json", T+"/out/dep/x")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/dep:x"})
		eq(t, "target_locations", doc["target_locations"],
			[]any{map[string]any{"target": "module:example.com/dep:x", "relative_path": "./../out/dep/x"}})
		rec := moduleRecord(t, doc, "example.com/dep")
		eq(t, "path_withheld", path(rec, "replace", "path_withheld"), true)
		eq(t, "rel_dir", path(rec, "replace", "rel_dir"), nil)
	})

	t.Run("run15", func(t *testing.T) {
		for _, typed := range []string{"module:example.com/dep:x", "./module:example.com/dep:p"} {
			code, out, errb := fx.run(t, root, "surface", typed)
			if code != exitError || out != "" {
				t.Errorf("%s: exit %d, stdout %q; want exit 2 and no result", typed, code, out)
			}
			if !strings.Contains(errb, "invalid char ':'") {
				t.Errorf("%s: the Go command's refusal is missing:\n%s", typed, errb)
			}
		}
	})

	t.Run("run16", func(t *testing.T) {
		alt := T + "/out/alt.mod"
		body, err := os.ReadFile(alt)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		t.Setenv("GOFLAGS", "-modfile="+alt)
		code, out, errb := fx.run(t, root, "surface", "--json", "./cmd/app")
		mustExit(t, code, exitOK, errb)
		mod := path(decode(t, out), "effective_context", "modfile")
		eq(t, "modfile", mod, map[string]any{"rel_path": nil, "digest": hex.EncodeToString(sum[:])})
		code, scr, errs := fx.run(t, root, "surface", "./cmd/app")
		mustExit(t, code, exitOK, errs)
		for _, s := range []string{out, errb, scr, errs} {
			if strings.Contains(s, alt) {
				t.Errorf("%s reached output:\n%s", alt, s)
			}
		}
	})

	t.Run("run17", func(t *testing.T) {
		code, out, errb := fx.run(t, c1, "surface", "--json", T+"/lnk", T+"/fixed/fixdep")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/fixdep:."})
		eq(t, "target_locations", doc["target_locations"], []any{
			map[string]any{"target": "module:example.com/fixdep:.", "relative_path": "./../../fixed/fixdep"},
			map[string]any{"target": "module:example.com/fixdep:.", "relative_path": "./../../lnk"},
		})
		code, scr, errb := fx.run(t, c1, "surface", T+"/lnk", T+"/fixed/fixdep")
		mustExit(t, code, exitOK, errb)
		want := "Target\n  module:example.com/fixdep:.\n    at ./../../fixed/fixdep\n    at ./../../lnk\n\n"
		if !strings.Contains(scr, want) {
			t.Errorf("the Target block is not %q:\n%s", want, scr)
		}
	})

	t.Run("run18", func(t *testing.T) {
		code, out, errb := fx.run(t, c1, "surface", "--json", T+"/gomodcache/corp.example/dep@v1.1.0/p")
		mustExit(t, code, exitOK, errb)
		eq(t, "target", decode(t, out)["target"], []any{"module:example.com/alias:p"})
	})

	t.Run("run19", func(t *testing.T) {
		for typed, label := range map[string]string{
			T + "/fixed/fixlib/...":     "module:example.com/fixlib:...",
			T + "/fixed/fixlib/sub/...": "module:example.com/fixlib:sub/...",
			T + "/fixed/fixlib/s...":    "module:example.com/fixlib:s...",
		} {
			code, out, errb := fx.run(t, c1, "surface", "--json", typed)
			mustExit(t, code, exitOK, errb)
			eq(t, typed+" target", decode(t, out)["target"], []any{label})
		}
	})

	t.Run("run20", func(t *testing.T) {
		code, out, errb := fx.run(t, filepath.Join(T, "wsi", "app"), "surface", "--json", "../sdep/x")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"./sdep/x"})
		eq(t, "target_locations", doc["target_locations"], []any{})
	})

	t.Run("run21", func(t *testing.T) {
		code, out, errb := fx.run(t, c1, "surface", "--json", "example.com/fixdep")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"example.com/fixdep"})
		eq(t, "target_locations", doc["target_locations"], []any{})
	})

	t.Run("run22", func(t *testing.T) {
		code, out, errb := fx.run(t, root, "surface", "--json", T+"/out/dep/lnk2", T+"/out/dep/x")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/dep:lnk2", "module:example.com/dep:x"})
		eq(t, "matched_packages", doc["matched_packages"], []any{"example.com/dep/lnk2", "example.com/dep/x"})
	})

	// One outside folder typed twice in one invocation, by its absolute path
	// and by its relative path, both spelled through the analysis root's own
	// resolution: §9.4's one object per distinct pair of label and relative
	// path gives one object, where one per typed spelling would give two.
	t.Run("run23", func(t *testing.T) {
		code, out, errb := fx.run(t, root, "surface", "--json", T+"/out/dep/x", "../out/dep/x")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/dep:x"})
		eq(t, "target_locations", doc["target_locations"],
			[]any{map[string]any{"target": "module:example.com/dep:x", "relative_path": "./../out/dep/x"}})
		code, scr, errb := fx.run(t, root, "surface", T+"/out/dep/x", "../out/dep/x")
		mustExit(t, code, exitOK, errb)
		want := "Target\n  module:example.com/dep:x\n    at ./../out/dep/x\n\n"
		if !strings.Contains(scr, want) || strings.Count(scr, "    at ") != 1 {
			t.Errorf("the Target block is not %q with one at line:\n%s", want, scr)
		}
	})

	// Two labels in one invocation: target_locations sorts by label first,
	// and each at line is printed under its own label only (§9.4). Added by
	// the fixture review of 2e92658, whose two mutants, sorting by relative
	// path alone and printing every location under every label, survived the
	// runs above.
	t.Run("run24", func(t *testing.T) {
		typed := []string{T + "/fixed/fixlib", T + "/gomodcache/corp.example/dep@v1.0.0/p"}
		code, out, errb := fx.run(t, c1, append([]string{"surface", "--json"}, typed...)...)
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:corp.example/dep:p", "module:example.com/fixlib:."})
		eq(t, "target_locations", doc["target_locations"], []any{
			map[string]any{"target": "module:corp.example/dep:p", "relative_path": "./../../gomodcache/corp.example/dep@v1.0.0/p"},
			map[string]any{"target": "module:example.com/fixlib:.", "relative_path": "./../../fixed/fixlib"},
		})
		code, scr, errb := fx.run(t, c1, append([]string{"surface"}, typed...)...)
		mustExit(t, code, exitOK, errb)
		want := "Target\n  module:corp.example/dep:p\n    at ./../../gomodcache/corp.example/dep@v1.0.0/p\n" +
			"  module:example.com/fixlib:.\n    at ./../../fixed/fixlib\n\n"
		if !strings.Contains(scr, want) {
			t.Errorf("the Target block is not %q:\n%s", want, scr)
		}
	})

	// A `...` pattern into the vendor directory of a workspace member outside
	// the analysis root, in workspace vendor mode: the Go command loads the
	// package from the workspace's own vendor copy, whose directory is not
	// below the pattern's, and the label is read from the import path below
	// `vendor` (§9.4: a package loaded from vendor/ is labelled as its import
	// path names it). The semantic review of 2e92658 found it refused as an
	// internal invariant failure, where the base recorded the rendering.
	t.Run("run25", func(t *testing.T) {
		ws := filepath.Join(T, "wsv", "ws")
		vendor := exec.Command("go", "work", "vendor")
		vendor.Dir = ws
		vendor.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=")
		if out, err := vendor.CombinedOutput(); err != nil {
			t.Fatalf("go work vendor: %v\n%s", err, out)
		}
		code, out, errb := fx.run(t, ws, "surface", "--json", "../olib/vendor/example.com/dep/...")
		mustExit(t, code, exitOK, errb)
		doc := decode(t, out)
		eq(t, "target", doc["target"], []any{"module:example.com/dep:..."})
		eq(t, "target_locations", doc["target_locations"], []any{
			map[string]any{"target": "module:example.com/dep:...", "relative_path": "./../olib/vendor/example.com/dep/..."},
		})
		eq(t, "matched_packages", doc["matched_packages"], []any{"example.com/dep/p"})
	})
}

// outsideFixture is ADR-0011's layout under T.
type outsideFixture struct {
	t *testing.T
	T string
}

func (f outsideFixture) build() {
	t, T := f.t, f.T
	side := T + "/out/side"
	rootMod := "module example.com/o8b\n\ngo 1.24\n\nrequire (\n\texample.com/dep v0.0.0\n\texample.com/side v0.0.0\n)\n\n" +
		"replace example.com/dep => " + T + "/out/dep\n\nreplace example.com/side => " + T + "/out/side\n"
	rootFiles := map[string]string{
		"go.mod":          rootMod,
		".depmag.json":    `{"ownership": {"external": ["example.com/dep"], "first_party": ["` + side + `"]}}` + "\n",
		"cmd/app/main.go": "package main\n\nimport (\n\t_ \"example.com/dep/x\"\n\t_ \"example.com/side/s\"\n)\n\nfunc main() {}\n",
	}
	writeFiles(t, filepath.Join(T, "root"), rootFiles)
	writeFiles(t, filepath.Join(T, "root", "module:example.com", "dep:p"), map[string]string{"p.go": "package p\n"})
	rootFiles["go.work"] = "go 1.24\n\ntoolchain " + runtime.Version() + "-" + side + "\n\nuse .\n"
	writeFiles(t, filepath.Join(T, "rootw"), rootFiles)
	writeFiles(t, filepath.Join(T, "out"), map[string]string{
		"dep/go.mod":  "module example.com/dep\n\ngo 1.24\n",
		"dep/x/x.go":  "package x\n",
		"side/go.mod": "module example.com/side\n\ngo 1.24\n",
		"side/s/s.go": "package s\n",
		"ov.json":     `{"Replace":{}}` + "\n",
		"alt.mod":     rootMod,
	})
	link(t, "x", filepath.Join(T, "out", "dep", "lnk2"))
	writeFiles(t, filepath.Join(T, "fixed"), map[string]string{
		"fixdep/go.mod":    "module example.com/fixdep\n\ngo 1.24\n",
		"fixdep/fixdep.go": "package fixdep\n",
		"fixlib/go.mod":    "module example.com/fixlib\n\ngo 1.24\n",
		"fixlib/fixlib.go": "package fixlib\n",
		"fixlib/sub/s.go":  "package sub\n",
	})
	link(t, filepath.Join(T, "fixed", "fixdep"), filepath.Join(T, "lnk"))
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	link(t, strings.TrimSpace(string(goroot)), filepath.Join(T, "groot"))

	sums := f.moduleCache()
	proj := map[string]string{
		"go.work": "go 1.24\n\nuse .\n\nuse " + T + "/fixed/fixlib\n",
		"go.mod": "module example.com/proj\n\ngo 1.24\n\nrequire (\n\tcorp.example/dep v1.0.0\n\tcorp.example/Dep v1.0.0\n" +
			"\texample.com/fixdep v0.0.0\n\texample.com/alias v1.1.0\n)\n\n" +
			"replace example.com/fixdep => " + T + "/fixed/fixdep\n\nreplace example.com/alias => corp.example/dep v1.1.0\n",
		"go.sum":          sums,
		"cmd/app/main.go": "package main\n\nimport (\n\t_ \"corp.example/dep/p\"\n\t_ \"example.com/alias/p\"\n\t_ \"example.com/fixdep\"\n)\n\nfunc main() {}\n",
		"cmd/up/main.go":  "package main\n\nimport _ \"corp.example/Dep/p\"\n\nfunc main() {}\n",
	}
	writeFiles(t, filepath.Join(T, "c1", "proj"), proj)
	writeFiles(t, filepath.Join(T, "c2", "x", "y", "proj"), proj)

	writeFiles(t, filepath.Join(T, "wsv"), map[string]string{
		"ws/go.work":                         "go 1.24\n\nuse ./app\n\nuse ../olib\n\nreplace example.com/dep v0.0.0 => ../depsrc\n",
		"ws/app/go.mod":                      "module example.com/wsv/app\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n",
		"ws/app/main.go":                     "package main\n\nimport _ \"example.com/dep/p\"\n\nfunc main() {}\n",
		"olib/go.mod":                        "module example.com/olib\n\ngo 1.24\n",
		"olib/o.go":                          "package olib\n",
		"olib/vendor/example.com/dep/p/p.go": "package p\n",
		"depsrc/go.mod":                      "module example.com/dep\n\ngo 1.24\n",
		"depsrc/p/p.go":                      "package p\n",
	})
	writeFiles(t, filepath.Join(T, "wsi"), map[string]string{
		"go.work":     "go 1.24\n\nuse ./app\n",
		"app/go.mod":  "module example.com/wsi/app\n\ngo 1.24\n\nrequire example.com/sdep v0.0.0\n\nreplace example.com/sdep => ../sdep\n",
		"sdep/go.mod": "module example.com/sdep\n\ngo 1.24\n",
		"sdep/x/x.go": "package x\n",
	})
}

// moduleCache writes a file-system proxy holding corp.example/dep v1.0.0 and
// v1.1.0 and corp.example/Dep v1.0.0, each with package p, downloads them
// into T/gomodcache, and returns the go.sum lines the Go command reports for
// them.
func (f outsideFixture) moduleCache() string {
	t, T := f.t, f.T
	for _, m := range []struct{ path, escaped, version string }{
		{"corp.example/dep", "corp.example/dep", "v1.0.0"},
		{"corp.example/dep", "corp.example/dep", "v1.1.0"},
		{"corp.example/Dep", "corp.example/!dep", "v1.0.0"},
	} {
		v := filepath.Join(T, "proxy", filepath.FromSlash(m.escaped), "@v")
		gomod := "module " + m.path + "\n\ngo 1.24\n"
		var zb bytes.Buffer
		z := zip.NewWriter(&zb)
		for name, body := range map[string]string{"go.mod": gomod, "p/p.go": "package p\n"} {
			w, err := z.Create(m.path + "@" + m.version + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(w, body); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		list, _ := os.ReadFile(filepath.Join(v, "list"))
		writeFiles(t, v, map[string]string{
			"list":              string(list) + m.version + "\n",
			m.version + ".mod":  gomod,
			m.version + ".info": `{"Version":"` + m.version + `","Time":"2026-01-01T00:00:00Z"}`,
			m.version + ".zip":  zb.String(),
		})
	}
	cmd := exec.Command("go", "mod", "download", "-json",
		"corp.example/dep@v1.0.0", "corp.example/dep@v1.1.0", "corp.example/Dep@v1.0.0")
	cmd.Dir = T
	cmd.Env = append(os.Environ(),
		"GOPROXY=file://"+filepath.ToSlash(filepath.Join(T, "proxy")),
		"GOMODCACHE="+filepath.Join(T, "gomodcache"), "GOFLAGS=-modcacherw", "GOSUMDB=off",
		"GONOPROXY=none", "GOPRIVATE=", "GOWORK=off", "GO111MODULE=on", "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("populating the module cache: %v\n%s", err, out)
	}
	var sums strings.Builder
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var m struct{ Path, Version, Sum, GoModSum, Error string }
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if m.Error != "" || m.Sum == "" {
			t.Fatalf("downloading %s@%s: %q", m.Path, m.Version, m.Error)
		}
		sums.WriteString(m.Path + " " + m.Version + " " + m.Sum + "\n")
		sums.WriteString(m.Path + " " + m.Version + "/go.mod " + m.GoModSum + "\n")
	}
	return sums.String()
}

// run runs the CLI from dir and returns its exit status and both streams.
func (f outsideFixture) run(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Skip("cannot create a symlink here:", err)
	}
}

func mustExit(t *testing.T, got, want int, stderr string) {
	t.Helper()
	if got != want {
		t.Fatalf("exit %d, want %d: %s", got, want, stderr)
	}
}

func decode(t *testing.T, doc string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(doc), &m); err != nil {
		t.Fatalf("the document does not decode: %v\n%s", err, doc)
	}
	return m
}

func mustMarshal(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func eq(t *testing.T, what string, got, want any) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if !bytes.Equal(g, w) {
		t.Errorf("%s: %s, want %s", what, g, w)
	}
}

// path reads a nested field of a decoded document, nil where it is absent.
func path(v any, keys ...string) any {
	for _, k := range keys {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	return v
}

func moduleRecord(t *testing.T, doc map[string]any, module string) any {
	t.Helper()
	mods, _ := doc["modules"].([]any)
	for _, m := range mods {
		if path(m, "module") == module {
			return m
		}
	}
	t.Fatalf("no module record for %s", module)
	return nil
}

func rulePattern(rules any, pattern string) bool {
	list, _ := rules.([]any)
	return slices.ContainsFunc(list, func(r any) bool { return path(r, "pattern") == pattern })
}

func first(p string) string {
	return strings.SplitN(strings.TrimPrefix(filepath.ToSlash(p), "/"), "/", 2)[0]
}

func depth(p string) int {
	n := 0
	for _, e := range strings.Split(filepath.ToSlash(p), "/") {
		if e != "" {
			n++
		}
	}
	return n
}

// insertTargetLocations is ADR-0011's declared insertion into a document
// capture that predates `target_locations` (§8.4, §9.4): `"target_locations":
// [],` directly after the `target` member, which every committed capture
// holds inside the analysis root, so its field is the empty list. Every other
// byte is the capture's. A capture that already names the field, or whose
// `target` member is not followed by `effective_context`, as §8.4's envelope
// order puts it, is refused, and the caller fails.
func insertTargetLocations(capture string) (string, error) {
	if strings.Contains(capture, `"target_locations"`) {
		return "", errors.New("the capture already carries target_locations")
	}
	const open, close = "\n  \"target\": [\n", "\n  ],\n  \"effective_context\": {"
	i := strings.Index(capture, open)
	if i < 0 {
		return "", errors.New("the capture has no target member")
	}
	j := strings.Index(capture[i:], close)
	if j < 0 {
		return "", errors.New("the capture's target member is not followed by effective_context")
	}
	at := i + j + len("\n  ],")
	return capture[:at] + "\n  \"target_locations\": []," + capture[at:], nil
}

// mustInsertTargetLocations is insertTargetLocations for a test: a refusal
// fails it.
func mustInsertTargetLocations(t *testing.T, name, capture string) string {
	t.Helper()
	out, err := insertTargetLocations(capture)
	if err != nil {
		t.Fatalf("inserting target_locations into %s: %v", name, err)
	}
	return out
}
