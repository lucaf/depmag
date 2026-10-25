package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// DEFECTS.md D47 through the command: a malformed GOFLAGS entry exits 2 with
// no document, and the diagnostic names the entry quoted and escaped, so a
// vertical tab reads as `\v`, a no-break space as `\u00a0` and an escape
// character as `\x1b` rather than printing raw; the quote refusal (D45)
// names its entry the same way. An admitted entry reaches the record: `-tags=enterprise<U+00A0>b`
// is one tag, which activates nothing on the tags fixture, where
// `-tags=enterprise` reaches net/http/httptest; `-mod=` is read as unset.
// Membership of the surface's packages is asserted, not a count.
func TestAMalformedGoflagsEntryIsRefusedOnTheCommandLine(t *testing.T) {
	t.Chdir(fixtureDir(t, "tags"))
	args := []string{"surface", "--json", "./cmd/t"}
	for _, tc := range []struct{ goflags, entry, reason string }{
		{"-trimpath\v-overlay=ov.json", "-trimpath\v-overlay=ov.json", "invisible character"},
		{"-trimpath\u00a0-overlay=ov.json", "-trimpath\u00a0-overlay=ov.json", "invisible character"},
		{"---overlay=ov.json", "---overlay=ov.json", "is not a flag"},
		{"---trimpath", "---trimpath", "is not a flag"},
		{"-overlay=ov.json stray", "stray", "is not a flag"},
		{"-trimpath -modfile", "-modfile", "needs a value"},
		{"-mod", "-mod", "needs a value"},
		{"'-x'\v", "'-x'\v", "contains a quote"},
		{"-tags=a'b\u00a0c", "-tags=a'b\u00a0c", "contains a quote"},
		{"-tags=a\"\x1b[2J", "-tags=a\"\x1b[2J", "contains a quote"},
	} {
		t.Setenv("GOFLAGS", tc.goflags)
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitError {
			t.Errorf("GOFLAGS=%q: exit %d, want %d\nstderr: %s", tc.goflags, got, exitError, errb.String())
		}
		if out.Len() != 0 {
			t.Errorf("GOFLAGS=%q: a refused run wrote a document:\n%s", tc.goflags, out.String())
		}
		msg := errb.String()
		if want := "depmag: GOFLAGS entry " + strconv.Quote(tc.entry); !strings.HasPrefix(msg, want) || !strings.Contains(msg, tc.reason) {
			t.Errorf("GOFLAGS=%q: stderr %q, want it to begin %q and say %q", tc.goflags, msg, want, tc.reason)
		}
		if i := strings.IndexFunc(msg, func(r rune) bool { return r != ' ' && r != '\n' && (unicode.IsSpace(r) || !unicode.IsPrint(r)) }); i >= 0 {
			t.Errorf("GOFLAGS=%q: stderr prints an invisible character raw at byte %d: %q", tc.goflags, i, msg)
		}
	}

	const tagged = "net/http/httptest"
	for _, tc := range []struct {
		goflags string
		tags    []string
		mode    string
		reaches bool
	}{
		{"-tags=enterprise", []string{"enterprise"}, "readonly", true},
		{"-tags=enterprise\u00a0b", []string{"enterprise\u00a0b"}, "readonly", false},
		{"-mod=", nil, "readonly", false},
	} {
		t.Setenv("GOFLAGS", tc.goflags)
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitOK {
			t.Fatalf("GOFLAGS=%q: exit %d, want %d\nstderr: %s", tc.goflags, got, exitOK, errb.String())
		}
		var doc struct {
			Context struct {
				Tags       []string `json:"tags"`
				ModuleMode string   `json:"module_mode"`
			} `json:"effective_context"`
			Surface struct {
				Packages []struct {
					Path string `json:"path"`
				} `json:"packages"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatalf("GOFLAGS=%q: stdout is not a JSON document: %v", tc.goflags, err)
		}
		if !slices.Equal(doc.Context.Tags, tc.tags) || doc.Context.ModuleMode != tc.mode {
			t.Errorf("GOFLAGS=%q: recorded tags %q, mode %q; want %q, %q", tc.goflags, doc.Context.Tags, doc.Context.ModuleMode, tc.tags, tc.mode)
		}
		var has bool
		for _, p := range doc.Surface.Packages {
			has = has || p.Path == tagged
		}
		if has != tc.reaches {
			t.Errorf("GOFLAGS=%q: %s in the surface: %v, want %v", tc.goflags, tagged, has, tc.reaches)
		}
	}
}

// DEFECTS.md D57 through the command: a --tags value holding a tab, newline
// or carriage return once added a GOFLAGS entry to the collection's `go
// list`: `enterprise<TAB>-overlay=ov.json` applied an overlay the document
// recorded as null, loading the replacement's container/ring, and
// `x<TAB>-mod=mod` wrote a `go` directive into a go.mod lacking one with
// module_mode recorded as readonly. Now each exits 0 with the one tag
// recorded, no overlay, readonly, neither package in the surface, and go.mod
// byte for byte as it was. A tag holding a single quote is refused, exit 2.
func TestACommandLineTagHoldingASeparatorIsOneTag(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	tagged := t.TempDir()
	src := fixtureDir(t, "tags")
	for _, f := range []string{"go.mod", "cmd/t/main.go", "cmd/t/enterprise.go"} {
		b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(tagged, filepath.FromSlash(f)), string(b))
	}
	writeFile(t, filepath.Join(tagged, "alt_main.go"), "package main\n\nimport _ \"container/ring\"\n\nfunc main() {}\n")
	writeFile(t, filepath.Join(tagged, "ov.json"), `{"Replace":{`+jsonString(filepath.Join(tagged, "cmd", "t", "main.go"))+`:`+
		jsonString(filepath.Join(tagged, "alt_main.go"))+`}}`)
	bare := t.TempDir()
	writeFile(t, filepath.Join(bare, "go.mod"), "module example.com/m\n")
	writeFile(t, filepath.Join(bare, "cmd", "app", "main.go"), "package main\n\nfunc main() {}\n")

	const httptest, ring = "net/http/httptest", "container/ring"
	for _, c := range []struct {
		dir, pattern, tags string
		reaches            []string
	}{
		{tagged, "./cmd/t", "enterprise", []string{httptest}},
		{tagged, "./cmd/t", "enterprise\t-overlay=ov.json", nil},
		{tagged, "./cmd/t", "enterprise\n-overlay=ov.json", nil},
		{tagged, "./cmd/t", "enterprise\r-overlay=ov.json", nil},
		{bare, "./cmd/app", "x\t-mod=mod", nil},
	} {
		t.Chdir(c.dir)
		before := snapshot(t, c.dir, "go.mod", "go.sum")
		var out, errb bytes.Buffer
		got := run([]string{"surface", "--json", "--tags=" + c.tags, c.pattern}, &out, &errb)
		if after := snapshot(t, c.dir, "go.mod", "go.sum"); after != before {
			t.Errorf("--tags=%q: module files changed:\n--- before\n%s\n--- after\n%s", c.tags, before, after)
		}
		if got != exitOK {
			t.Fatalf("--tags=%q: exit %d, want %d\nstderr: %s", c.tags, got, exitOK, errb.String())
		}
		var doc struct {
			Context struct {
				Tags       []string  `json:"tags"`
				ModuleMode string    `json:"module_mode"`
				Overlay    *struct{} `json:"overlay"`
			} `json:"effective_context"`
			Surface struct {
				Packages []struct {
					Path string `json:"path"`
				} `json:"packages"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatalf("--tags=%q: stdout is not a JSON document: %v", c.tags, err)
		}
		if !slices.Equal(doc.Context.Tags, []string{c.tags}) || doc.Context.ModuleMode != "readonly" || doc.Context.Overlay != nil {
			t.Errorf("--tags=%q: recorded tags %q, mode %q, overlay %v; want the one tag, readonly, null",
				c.tags, doc.Context.Tags, doc.Context.ModuleMode, doc.Context.Overlay)
		}
		for _, p := range []string{httptest, ring} {
			var has bool
			for _, pkg := range doc.Surface.Packages {
				has = has || pkg.Path == p
			}
			if has != slices.Contains(c.reaches, p) {
				t.Errorf("--tags=%q: %s in the surface: %v, want %v", c.tags, p, has, !has)
			}
		}
	}

	t.Chdir(tagged)
	var out, errb bytes.Buffer
	if got := run([]string{"surface", "--json", "--tags=enterprise'b", "./cmd/t"}, &out, &errb); got != exitError || out.Len() != 0 ||
		!strings.HasPrefix(errb.String(), `depmag: build tag "enterprise'b" holds a quote`) {
		t.Errorf("--tags=enterprise'b: exit %d, stdout %d bytes, stderr %q; want exit 2, no document, the quoted tag refused", got, out.Len(), errb.String())
	}
}

// writeFile writes one test-written file, creating its directory.
func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// snapshot is the existence and bytes of the named files under dir, read
// independently of any Go command, for comparison before and after a run.
func snapshot(t *testing.T, dir string, names ...string) string {
	t.Helper()
	var b strings.Builder
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		switch {
		case errors.Is(err, os.ErrNotExist):
			fmt.Fprintf(&b, "%s: absent\n", name)
		case err != nil:
			t.Fatal(err)
		default:
			fmt.Fprintf(&b, "%s: %q\n", name, data)
		}
	}
	return b.String()
}

func jsonString(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}
