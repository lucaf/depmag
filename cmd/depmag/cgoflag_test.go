package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// DEFECTS.md D58 through the command: `--cgo=yes` exited 0 with cgo recorded
// off and nothing on stderr, as did every value but 1, where no explicit
// CGO_ENABLED conflicted with it. A value other than 0 or 1 now exits 2 with
// no document, the diagnostic naming --cgo, the value quoted and escaped,
// and the values accepted, whatever CGO_ENABLED says. The controls keep
// their meaning: omitted and `--cgo=` alike take the ambient default,
// persisted here in an owned GOENV file; 0 and 1 override it; an explicit
// CGO_ENABLED that agrees is accepted and one that disagrees is a conflict.
// On the fixture container/ring is reached only with cgo, container/list
// only without, asserted by membership in the surface.
func TestACgoFlagOutsideZeroAndOneIsRefusedOnTheCommandLine(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "cmd", "c", "main.go"), "package main\n\nfunc main() {}\n")
	writeFile(t, filepath.Join(dir, "cmd", "c", "cgo.go"), "//go:build cgo\n\npackage main\n\nimport _ \"container/ring\"\n")
	writeFile(t, filepath.Join(dir, "cmd", "c", "nocgo.go"), "//go:build !cgo\n\npackage main\n\nimport _ \"container/list\"\n")
	t.Chdir(dir)
	goenv := filepath.Join(t.TempDir(), "env")
	writeFile(t, goenv, "CGO_ENABLED=1\n")
	t.Setenv("GOENV", goenv)
	setCgo := func(v string) {
		t.Setenv("CGO_ENABLED", v)
		if v == "" {
			os.Unsetenv("CGO_ENABLED")
		}
	}

	for _, v := range []string{"yes", "true", "2", "01", " 1", "1 ", "1\t-mod=mod", "1\n-mod=mod", "1\x1b[2J"} {
		for _, explicit := range []string{"", "1"} {
			setCgo(explicit)
			var out, errb bytes.Buffer
			got := run([]string{"surface", "--json", "--cgo=" + v, "./cmd/c"}, &out, &errb)
			msg := errb.String()
			if want := "depmag: invalid --cgo value " + strconv.Quote(v) + ": expected 0 or 1\n"; got != exitError || out.Len() != 0 || msg != want {
				t.Errorf("--cgo=%q, CGO_ENABLED=%q: exit %d, stdout %d bytes, stderr %q; want exit 2, no document, %q",
					v, explicit, got, out.Len(), msg, want)
			}
			if i := strings.IndexFunc(msg, func(r rune) bool { return r != ' ' && r != '\n' && (unicode.IsSpace(r) || !unicode.IsPrint(r)) }); i >= 0 ||
				strings.Count(msg, "\n") > 1 {
				t.Errorf("--cgo=%q: stderr prints an invisible character or a line break raw: %q", v, msg)
			}
		}
	}

	for _, c := range []struct {
		args     []string
		explicit string
		want     bool
	}{
		{nil, "", true},
		{[]string{"--cgo="}, "", true},
		{[]string{"--cgo=0"}, "", false},
		{[]string{"--cgo=1"}, "", true},
		{[]string{"--cgo=0"}, "0", false},
		{[]string{"--cgo=1"}, "1", true},
	} {
		setCgo(c.explicit)
		var out, errb bytes.Buffer
		args := append(append([]string{"surface", "--json"}, c.args...), "./cmd/c")
		if got := run(args, &out, &errb); got != exitOK {
			t.Fatalf("%q, CGO_ENABLED=%q: exit %d\nstderr: %s", c.args, c.explicit, got, errb.String())
		}
		var doc struct {
			Context struct {
				CGO bool `json:"cgo"`
			} `json:"effective_context"`
			Surface struct {
				Packages []struct {
					Path string `json:"path"`
				} `json:"packages"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatalf("%q: stdout is not a JSON document: %v", c.args, err)
		}
		has := map[string]bool{}
		for _, p := range doc.Surface.Packages {
			has[p.Path] = true
		}
		if doc.Context.CGO != c.want || has["container/ring"] != c.want || has["container/list"] == c.want {
			t.Errorf("%q, CGO_ENABLED=%q: recorded cgo %v, container/ring %v, container/list %v; want cgo %v and its graph",
				c.args, c.explicit, doc.Context.CGO, has["container/ring"], has["container/list"], c.want)
		}
	}

	for _, c := range [][2]string{{"0", "1"}, {"1", "0"}} {
		setCgo(c[1])
		var out, errb bytes.Buffer
		got := run([]string{"surface", "--json", "--cgo=" + c[0], "./cmd/c"}, &out, &errb)
		if want := `depmag: conflicting CGO_ENABLED: --cgo says "` + c[0] + `", environment says "` + c[1] + `"`; got != exitError ||
			out.Len() != 0 || !strings.HasPrefix(errb.String(), want) {
			t.Errorf("--cgo=%s, CGO_ENABLED=%s: exit %d, stdout %d bytes, stderr %q; want exit 2 and %q", c[0], c[1], got, out.Len(), errb.String(), want)
		}
	}
}
