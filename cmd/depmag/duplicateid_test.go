package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// dotTestTree is a copy of internal/collect's dottest tree (duplicateid_test.go
// there), which a test here cannot import: a package in cmd/m.test, which
// builds, takes the ID of the test main the Go command generates for cmd/m.
var dotTestTree = map[string]string{
	"go.mod":                     "module example.com/dt\n\ngo 1.24\n\nrequire corp.example/y v1.0.0\n",
	"cmd/m/main.go":              "package main\n\nfunc main() {}\n",
	"cmd/m/m_test.go":            "package main\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) {}\n",
	"cmd/m.test/main.go":         "package main\n\nimport \"corp.example/y\"\n\nfunc main() { y.F() }\n",
	"vendor/corp.example/y/y.go": "package y\n\nfunc F() {}\n",
	"vendor/modules.txt":         "# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n",
}

// writeDupTree writes a tree into a new temporary directory, with the given
// files left out and others added, and makes it the working directory.
func writeDupTree(t *testing.T, files map[string]string, add map[string]string, remove ...string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for p, body := range files {
		if !slices.Contains(remove, p) {
			writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), body)
		}
	}
	for p, body := range add {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), body)
	}
	t.Chdir(dir)
	t.Setenv("GOFLAGS", "")
	return dir
}

// DEFECTS.md D60 through the command, on dottest. Every command refuses a
// test-aware load of it, exit 2, with nothing on standard output and a
// diagnostic naming the ID and the import the dropped record had;
// --tests=exclude loads no test main and answers. At 4c63cc0, measured,
// surface exited 0 with no root and ownership_complete true under include and
// only, while impact and who already exited 2, the root having been lost:
// "corp.example/y is not a direct root of ./..." and "no package or module
// named corp.example/y is reachable from ./...". For those two only the
// diagnostic tells the repair from 4c63cc0.
func TestTwoPackagesUnderOneIDAreRefusedByEveryCommand(t *testing.T) {
	dir := writeDupTree(t, dotTestTree, nil)
	home, _ := os.UserHomeDir()
	for _, tests := range []string{"include", "only"} {
		for _, args := range [][]string{
			{"surface", "--json", "--tests=" + tests, "./..."},
			{"surface", "--tests=" + tests, "./..."},
			{"impact", "--json", "--tests=" + tests, "./...", "corp.example/y"},
			{"who", "--json", "--tests=" + tests, "./...", "corp.example/y"},
		} {
			var out, errb bytes.Buffer
			got := run(args, &out, &errb)
			msg := errb.String()
			if got != exitError || out.Len() != 0 {
				t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none\nstderr: %s",
					args, got, out.Len(), exitError, msg)
			}
			for _, want := range []string{`"example.com/dt/cmd/m.test"`, "two different packages",
				`imports "corp.example/y" and the`, "import path is p.test or p_test"} {
				if !strings.Contains(msg, want) {
					t.Errorf("depmag %q: the diagnostic does not say %s: %s", args, want, msg)
				}
			}
			if strings.Contains(msg, dir) || (home != "" && strings.Contains(msg, home)) ||
				strings.Contains(msg, "matches no package") {
				t.Errorf("depmag %q: the diagnostic carries a directory or a zero-match: %s", args, msg)
			}
		}
	}
	var out, errb bytes.Buffer
	if got := run([]string{"impact", "--json", "--tests=exclude", "./...", "corp.example/y"}, &out, &errb); got != exitOK {
		t.Errorf("--tests=exclude: exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
	}
}

// A test-aware load holding the conflict, of a target with a pattern that
// matches nothing, reports both: the pattern alone first, as §4.3.1 names it,
// then the conflict, exit 2 and no document. ./empty/... is met in the records
// of a load that exits 0, ./nosuch by the probe of one that fails, in either
// order. With every pattern matched only the conflict is reported; under
// exclude, which loads no test main, only the pattern.
func TestAConflictAndAPatternMatchingNothingAreBothReported(t *testing.T) {
	writeDupTree(t, dotTestTree, map[string]string{"empty/README": "not Go\n"})
	const noMatch = "depmag: target matches no package: "
	const conflict = `the Go command listed two different packages with the ID "example.com/dt/cmd/m.test": `
	for _, c := range []struct {
		patterns []string
		bad      string
	}{
		{[]string{"./nosuch", "./..."}, "./nosuch"},
		{[]string{"./...", "./nosuch"}, "./nosuch"},
		{[]string{"./empty/...", "./..."}, "./empty/..."},
		{[]string{"./...", "./empty/..."}, "./empty/..."},
		{[]string{"./...", "./cmd/m"}, ""},
		// ./cmd/m.test is matched by one record of the pair alone.
		{[]string{"./cmd/m.test", "./cmd/m"}, ""},
		{[]string{"./cmd/m", "./cmd/m.test"}, ""},
		{[]string{"./cmd/m.test", "./cmd/m", "./empty/..."}, "./empty/..."},
	} {
		for _, tests := range []string{"include", "only", "exclude"} {
			for _, asJSON := range []bool{true, false} {
				args := []string{"surface", "--tests=" + tests}
				if asJSON {
					args = append(args, "--json")
				}
				args = append(args, c.patterns...)
				var want []string
				if c.bad != "" {
					want = append(want, noMatch+c.bad)
				}
				if tests != "exclude" {
					if len(want) == 0 {
						want = append(want, "depmag: "+conflict)
					} else {
						want = append(want, conflict)
					}
				}
				var out, errb bytes.Buffer
				got := run(args, &out, &errb)
				if len(want) == 0 {
					if got != exitOK {
						t.Errorf("depmag %q: exit %d, want %d\nstderr: %s", args, got, exitOK, errb.String())
					}
					continue
				}
				if got != exitError || out.Len() != 0 {
					t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, out.Len(), exitError)
				}
				lines := strings.Split(errb.String(), "\n")
				if len(lines) < len(want) {
					t.Errorf("depmag %q: stderr %q, want it to begin %q", args, errb.String(), want)
					continue
				}
				for i, w := range want {
					// The pattern's line is exact: it names that pattern alone.
					exact := c.bad != "" && i == 0
					if exact && lines[i] != w || !exact && !strings.HasPrefix(lines[i], w) {
						t.Errorf("depmag %q: stderr line %d is %q, want %q", args, i+1, lines[i], w)
					}
				}
				if n := strings.Count(errb.String(), "matches no package"); n != min(len(c.bad), 1) {
					t.Errorf("depmag %q: %d zero-match diagnostics: %s", args, n, errb.String())
				}
				if n := strings.Count(errb.String(), "two different packages"); n != len(want)-min(len(c.bad), 1) {
					t.Errorf("depmag %q: %d conflict diagnostics: %s", args, n, errb.String())
				}
			}
		}
	}
}

// The nearest negative through the command: dottest without cmd/m's test
// file keeps the directory cmd/m.test and lists no ID twice, so it is
// answered. Under include the root's surface is lost with it; under only the
// root is listed with zeroes, since nothing reaches it only through a test,
// which is the reporting projection of a valid test-aware load.
func TestALayoutNamedLikeATestMainWithoutOneIsAnswered(t *testing.T) {
	writeDupTree(t, dotTestTree, nil, "cmd/m/m_test.go")
	for _, c := range []struct {
		tests string
		want  []string
	}{{"include", []string{"corp.example/y"}}, {"only", []string{}}} {
		var out, errb bytes.Buffer
		if got := run([]string{"surface", "--json", "--tests=" + c.tests, "./..."}, &out, &errb); got != exitOK {
			t.Fatalf("--tests=%s: exit %d, want %d\nstderr: %s", c.tests, got, exitOK, errb.String())
		}
		var doc struct {
			Matched  []string `json:"matched_packages"`
			Complete bool     `json:"ownership_complete"`
			Surface  struct {
				Roots []struct {
					Root      string   `json:"root"`
					Reachable []string `json:"reachable_packages"`
					Lost      []string `json:"lost_packages"`
				} `json:"roots"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		if want := []string{"example.com/dt/cmd/m", "example.com/dt/cmd/m.test"}; !slices.Equal(doc.Matched, want) || !doc.Complete {
			t.Errorf("--tests=%s: matched %v, complete %v, want %v and true", c.tests, doc.Matched, doc.Complete, want)
		}
		if len(doc.Surface.Roots) != 1 || doc.Surface.Roots[0].Root != "corp.example/y" ||
			!slices.Equal(doc.Surface.Roots[0].Reachable, c.want) || !slices.Equal(doc.Surface.Roots[0].Lost, c.want) {
			t.Errorf("--tests=%s: roots %+v, want corp.example/y with REACH = LOST = %v", c.tests, doc.Surface.Roots, c.want)
		}
	}
}
