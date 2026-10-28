package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// DEFECTS.md D52 through the command. internal/collect's pgovariant_test.go
// describes the fixtures and checks the hand-worked answers; here the
// whole printed output is compared.

type pgoTarget struct {
	name     string
	fixture  string
	sub      string   // the directory the command runs in, within the fixture
	profiled []string // the main package directories given a default.pgo
	patterns []string
	gowork   string
}

var pgoTargets = []pgoTarget{
	{"pgovariant", "pgovariant", "", []string{"cmd/a"}, []string{"./..."}, "off"},
	{"pgoshared", "pgoshared", "", []string{"cmd/app"}, []string{"./..."}, "off"},
	{"pgostd", "pgostd", "", []string{"cmd/a", "cmd/b"}, []string{"./..."}, "off"},
	{"pgotests", "pgotests", "", []string{"cmd/a"}, []string{"./..."}, "off"},
	{"pgoreentry", "pgoreentry", "", []string{"cmd/direct"}, []string{"./cmd/direct", "./cmd/reentry"}, "off"},
	{"pgotestre", "pgotestre", "", []string{"cmd/direct"}, []string{"./cmd/..."}, "off"},
	{"pgotestre single main", "pgotestre", "", []string{"cmd/direct"}, []string{"./cmd/direct"}, "off"},
	{"pgodup", "pgodup", "", []string{"cmd/m"}, []string{"./cmd/m", "./cmd/other"}, "off"},
	{"pgodup single main", "pgodup", "", []string{"cmd/m"}, []string{"./cmd/m"}, "off"},
	{"pgowork", "pgowork", "app", []string{"app/cmd/direct"}, []string{"./cmd/..."}, ""},
}

// pgoCopies copies the target's fixture twice, writes an empty default.pgo
// beside each profiled main package of the first copy, and returns the
// directories the command runs in, present first.
func pgoCopies(t *testing.T, c pgoTarget) (present, absent string) {
	t.Helper()
	var dirs [2]string
	for i := range dirs {
		d, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(d, os.DirFS(fixtureDir(t, c.fixture))); err != nil {
			t.Fatal(err)
		}
		dirs[i] = d
	}
	for _, p := range c.profiled {
		if err := os.WriteFile(filepath.Join(dirs[0], filepath.FromSlash(p), "default.pgo"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(dirs[0], c.sub), filepath.Join(dirs[1], c.sub)
}

// runIn runs the command in dir and requires exit 0.
func runIn(t *testing.T, dir string, args []string) string {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitOK {
		t.Fatalf("depmag %q in %s: exit %d, want %d\nstderr: %s", args, dir, got, exitOK, errb.String())
	}
	return out.String()
}

// The whole document and the screen, with the profile and without it, are
// the same, for every target in every mode: packages, matched_packages, the
// rows and the envelope alike. At a8d84c2 every pair differed at least in
// packages (DEFECTS.md D52).
func TestAProfileChangesNoDocument(t *testing.T) {
	for _, c := range pgoTargets {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GOWORK", c.gowork)
			t.Setenv("GOFLAGS", "")
			t.Setenv("GOENV", "off")
			present, absent := pgoCopies(t, c)
			for _, mode := range []string{"exclude", "include", "only"} {
				for _, form := range [][]string{{"surface", "--json"}, {"surface"}} {
					args := append(append(append([]string{}, form...), "--tests="+mode), c.patterns...)
					p, a := runIn(t, present, args), runIn(t, absent, args)
					if p != a {
						t.Errorf("%s %q: the output with the profile differs from the output without it\nwith:\n%s\nwithout:\n%s", c.name, args, p, a)
					}
				}
			}
		})
	}
}

// DEFECTS.md D52's precedence: an inherited -pgo, in GOFLAGS or persisted in
// a go env file the test owns, changes no document. The reference is the
// fixture without a profile and nothing inherited. pgotestre is where the Go
// command shows an inherited -pgo=<file> taking effect: in the test load of
// a profiled main, single or beside another, with or without a default.pgo.
// Without the command-line -pgo=off, or with an inherited -pgo passed on
// after it, these documents differ.
func TestAnInheritedPgoChangesNoDocument(t *testing.T) {
	for _, c := range []pgoTarget{pgoTargets[4], pgoTargets[5], pgoTargets[6]} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GOWORK", c.gowork)
			present, absent := pgoCopies(t, c)
			profile := filepath.Join(t.TempDir(), "inherited.pgo")
			if err := os.WriteFile(profile, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			goenv := filepath.Join(t.TempDir(), "goenv")
			if err := os.WriteFile(goenv, []byte("GOFLAGS=-pgo="+profile+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"exclude", "include", "only"} {
				args := append([]string{"surface", "--json", "--tests=" + mode}, c.patterns...)
				t.Setenv("GOFLAGS", "")
				t.Setenv("GOENV", "off")
				want := runIn(t, absent, args)
				for _, in := range []struct{ name, goflags, goenv string }{
					{"GOFLAGS=-pgo=auto", "-pgo=auto", "off"},
					{"GOFLAGS=-pgo=<file>", "-pgo=" + profile, "off"},
					{"GOENV file GOFLAGS=-pgo=<file>", "", goenv},
				} {
					for arm, dir := range map[string]string{"with the profile": present, "without it": absent} {
						t.Setenv("GOENV", in.goenv)
						t.Setenv("GOFLAGS", in.goflags)
						if in.goflags == "" {
							os.Unsetenv("GOFLAGS")
						}
						if got := runIn(t, dir, args); got != want {
							t.Errorf("%s %s, %s, %q: the document differs from the one with no profile and nothing inherited\ngot:\n%s\nwant:\n%s",
								c.name, arm, in.name, args, got, want)
						}
					}
				}
			}
		})
	}
}

// An inherited -pgo entry containing a quote is refused before anything is
// loaded, as any GOFLAGS entry containing a quote is (DEFECTS.md D45): exit
// 2, no document, the quote refusal's diagnostic naming the entry. The Go
// command itself accepts each entry below. Dropping -pgo entries before
// the validation would let them through to an exit 0, so the order is
// tested here, where it happens, and not on the GOFLAGS DepMag builds.
func TestAnInheritedPgoContainingAQuoteIsRefused(t *testing.T) {
	present, _ := pgoCopies(t, pgoTargets[5])
	profile := filepath.Join(t.TempDir(), "inherited.pgo")
	if err := os.WriteFile(profile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOENV", "off")
	t.Chdir(present)
	for _, entry := range []string{
		`-pgo="` + profile + `"`,
		`'-pgo=` + profile + `'`,
		`"-pgo=` + profile + `"`,
		`-pgo='` + profile + `'`,
	} {
		for _, mode := range []string{"exclude", "include", "only"} {
			t.Setenv("GOFLAGS", entry)
			var out, errb bytes.Buffer
			got := run([]string{"surface", "--json", "--tests=" + mode, "./cmd/..."}, &out, &errb)
			msg := errb.String()
			if got != exitError || out.Len() != 0 ||
				!strings.HasPrefix(msg, "depmag: GOFLAGS entry "+strconv.Quote(entry)) || !strings.Contains(msg, "contains a quote") {
				t.Errorf("GOFLAGS=%s --tests=%s: exit %d, stdout %d bytes, stderr %q; want exit %d, no document, the quote refusal naming the entry",
					entry, mode, got, out.Len(), msg, exitError)
			}
		}
	}
}
