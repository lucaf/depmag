package collect

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
)

// DEFECTS.md D67. Under --tests=only, Collect resolves the build context for
// the load with tests and again for the load without them, and refuses when
// the two differ. A file the context is resolved from, changed between the
// two loads, reaches that refusal; at 4b07e5e it said "internal invariant
// violated (not a user error)" and printed an -overlay or a -modfile as a
// pointer's address. The change is made deterministically, by a `go` on PATH
// that runs the real one and, once the first `go list -test` has returned,
// copies the file's next content over it. The refusal itself stands.

// contextChangeTree writes module example.com/m (go 1.24, a main package and
// one test) under w/m of a new directory, with the files each case below
// names, and returns w.
func contextChangeTree(t *testing.T) string {
	t.Helper()
	w := canonical(t, t.TempDir())
	writeFiles(t, w, map[string]string{
		"m/go.mod":       "module example.com/m\n\ngo 1.24\n",
		"m/main.go":      "package main\n\nfunc main() {}\n",
		"m/main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n",
		"m/ov.json":      `{"Replace":{}}`,
		"m/alt.mod":      "module example.com/m\n\ngo 1.24\n",
	})
	return w
}

// changeAfterTestLoad puts on PATH a `go` that runs the real one and, after
// the first `go list` carrying -test returns, copies next over target. It
// reports whether that copy happened.
func changeAfterTestLoad(t *testing.T, target, next string) (changed func() bool) {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	src, stamp := filepath.Join(shim, "next"), filepath.Join(shim, "stamp")
	writeFiles(t, shim, map[string]string{
		"next": next,
		"go": "#!/bin/sh\n'" + real + "' \"$@\"; s=$?\n" +
			"if [ \"$1\" = list ] && [ ! -e '" + stamp + "' ]; then\n" +
			"  for a in \"$@\"; do if [ \"$a\" = -test ]; then cp '" + src + "' '" + target +
			"' && : > '" + stamp + "'; fi; done\n" +
			"fi\nexit $s\n",
	})
	if err := os.Chmod(filepath.Join(shim, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() bool { _, err := os.Stat(stamp); return err == nil }
}

func TestAContextChangedBetweenTheTwoLoadsIsNotAnInternalInvariant(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the go on PATH is a shell script")
	}
	for _, tc := range []struct {
		name    string
		setup   map[string]string // files written over the tree before the run, relative to w
		links   map[string]string // symbolic links made before the run, relative to w, to their targets
		goflags string            // relative to w/m, joined to it as spelled, not cleaned
		target  string            // the file changed, relative to w
		next    string
		want    []string // in the diagnostic
	}{
		{name: "go.mod go", target: "m/go.mod", next: "module example.com/m\n\ngo 1.23\n",
			want: []string{`declared_go is "1.24" with tests and "1.23" without`}},
		{name: "go.mod toolchain",
			setup:  map[string]string{"m/go.mod": "module example.com/m\n\ngo 1.24\n\ntoolchain go1.24.2\n"},
			target: "m/go.mod", next: "module example.com/m\n\ngo 1.24\n\ntoolchain go1.24.1\n",
			want: []string{`declared_toolchain is "go1.24.2" with tests and "go1.24.1" without`}},
		{name: "overlay", goflags: "-overlay=ov.json", target: "m/ov.json", next: `{"Replace":{}} `,
			want: []string{`overlay is {path "ov.json", digest `, `} with tests and {path "ov.json", digest `}},
		{name: "modfile", goflags: "-modfile=alt.mod", target: "m/alt.mod", next: "module example.com/m\n\ngo 1.24\n \n",
			want: []string{`modfile is {path "alt.mod", digest `, `} with tests and {path "alt.mod", digest `}},
		// A `..` crossing a link withholds the path of a file inside the root
		// (buildctx's fileRef): ln/../ov.json is read as sub/ov.json.
		{name: "overlay in the root through a link", goflags: "-overlay=ln/../ov.json",
			setup:  map[string]string{"m/sub/ov.json": `{"Replace":{}}`, "m/sub/inner/keep": ""},
			links:  map[string]string{"m/ln": "sub/inner"},
			target: "m/sub/ov.json", next: `{"Replace":{}} `,
			want: []string{`overlay is {path no path recorded, digest `,
				`} with tests and {path no path recorded, digest `}},
		{name: "overlay outside the root", goflags: "-overlay=../ov.json",
			setup:  map[string]string{"ov.json": `{"Replace":{}}`},
			target: "ov.json", next: `{"Replace":{}} `,
			want: []string{`overlay is {path no path recorded, digest `,
				`} with tests and {path no path recorded, digest `}},
		{name: "go.work go", setup: map[string]string{"go.work": "go 1.24\n\nuse ./m\n"},
			target: "go.work", next: "go 1.25\n\nuse ./m\n",
			want: []string{`declared_go is "1.24" with tests and "1.25" without`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := contextChangeTree(t)
			writeFiles(t, w, tc.setup)
			for l, target := range tc.links {
				if err := os.Symlink(target, filepath.Join(w, filepath.FromSlash(l))); err != nil {
					t.Fatal(err)
				}
			}
			m := filepath.Join(w, "m")
			t.Setenv("GOWORK", "")
			t.Setenv("GOTOOLCHAIN", "local")
			goflags := ""
			if tc.goflags != "" {
				name, file, _ := strings.Cut(tc.goflags, "=")
				goflags = name + "=" + m + string(filepath.Separator) + filepath.FromSlash(file)
			}
			t.Setenv("GOFLAGS", goflags)
			changed := changeAfterTestLoad(t, filepath.Join(w, filepath.FromSlash(tc.target)), tc.next)

			_, err := Collect(Options{Dir: m, Patterns: []string{"."}, Flags: buildctx.Flags{Tests: "only"}})
			if !changed() {
				t.Fatalf("the file was not changed after the load with tests; Collect returned %v", err)
			}
			if err == nil {
				t.Fatal("Collect answered under --tests=only with the context changed between its two loads; " +
					"want the refusal, which one result carrying two contexts requires")
			}
			msg := err.Error()
			for _, bad := range []string{"internal invariant", "not a user error", "0x", "outside", w} {
				if strings.Contains(msg, bad) {
					t.Errorf("the refusal contains %q:\n%s", bad, msg)
				}
			}
			for _, s := range tc.want {
				if !strings.Contains(msg, s) {
					t.Errorf("the refusal does not contain %q:\n%s", s, msg)
				}
			}
		})
	}
}

// The nearest counterexamples, unchanged: the same change under
// --tests=include, which takes one load, and a --tests=only run in which no
// file changes, are answered.
func TestAContextChangeUnderIncludeAndNoChangeUnderOnlyAreAnswered(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the go on PATH is a shell script")
	}
	t.Setenv("GOWORK", "")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOFLAGS", "")

	w := contextChangeTree(t)
	m := filepath.Join(w, "m")
	changed := changeAfterTestLoad(t, filepath.Join(m, "go.mod"), "module example.com/m\n\ngo 1.23\n")
	if _, err := Collect(Options{Dir: m, Patterns: []string{"."}, Flags: buildctx.Flags{Tests: "include"}}); err != nil {
		t.Errorf("--tests=include with go.mod changed after its load: %v", err)
	}
	if !changed() {
		t.Error("go.mod was not changed after the load with tests under --tests=include")
	}

	w = contextChangeTree(t)
	m = filepath.Join(w, "m")
	if _, err := Collect(Options{Dir: m, Patterns: []string{"."}, Flags: buildctx.Flags{Tests: "only"}}); err != nil {
		t.Errorf("--tests=only with no file changed: %v", err)
	}
}

// The refusal's field list uses the equality the refusal does. A context whose
// tags are an empty list, as -tags=, resolves to, and one with no tags, are
// not reflect.DeepEqual and are refused; the list named no field there, and
// named cgo_enabled and effective_toolchain by names the document does not
// use (the reviews of 201e371, 2026-12-01). Every field of buildctx.Context,
// changed alone, is named alone, as the document names it in
// effective_context (the owner's ruling of 2026-12-01). A withheld path is
// written as no path recorded, not as outside the root: a `..` crossing a
// link withholds the path of a file inside it (the review of b7dc4a9).
func TestContextDifferencesNamesWhatTheRefusalComparedUnequal(t *testing.T) {
	base := buildctx.Context{GOOS: "darwin", GOARCH: "arm64", CGOEnabled: true, Mode: buildctx.ModeReadonly,
		Workspace: []string{}, DeclaredGo: "1.24", EffectiveToolchain: "go1.27.1"}
	for _, tc := range []struct {
		name string
		edit func(*buildctx.Context)
		want string
	}{
		{"tags nil and empty", func(c *buildctx.Context) { c.Tags = []string{} },
			`tags is unset with tests and [] without`},
		{"cgo", func(c *buildctx.Context) { c.CGOEnabled = false },
			`cgo is true with tests and false without`},
		{"effective toolchain", func(c *buildctx.Context) { c.EffectiveToolchain = "go1.26.3" },
			`toolchain is "go1.27.1" with tests and "go1.26.3" without`},
		{"overlay with no path recorded", func(c *buildctx.Context) { c.Overlay = &buildctx.FileRef{Digest: "d"} },
			`overlay is none with tests and {path no path recorded, digest d} without`},
	} {
		without := base
		tc.edit(&without)
		if reflect.DeepEqual(base, without) {
			t.Fatalf("%s: the edit left the contexts equal", tc.name)
		}
		if got := contextDifferences(base, without); got != tc.want {
			t.Errorf("%s: contextDifferences = %q, want %q", tc.name, got, tc.want)
		}
	}

	v := reflect.ValueOf(&base).Elem()
	for i := range v.NumField() {
		without := base
		f := reflect.ValueOf(&without).Elem().Field(i)
		switch x := f.Addr().Interface().(type) {
		case *string:
			*x += "x"
		case *buildctx.ModuleMode:
			*x += "x"
		case *bool:
			*x = !*x
		case *[]string:
			*x = append(*x, "x")
		case **buildctx.FileRef:
			*x = &buildctx.FileRef{RelPath: "f", Digest: "d"}
		default:
			t.Fatalf("field %s has type %s, which this test does not change", v.Type().Field(i).Name, f.Type())
		}
		name := v.Type().Field(i).Tag.Get("doc")
		got := contextDifferences(base, without)
		if !strings.HasPrefix(got, name+" is ") || strings.Count(got, " with tests and ") != 1 {
			t.Errorf("%s changed alone: contextDifferences = %q, want that field named, alone", name, got)
		}
		if strings.Contains(got, "0x") {
			t.Errorf("%s: %q prints an address", name, got)
		}
	}
}
