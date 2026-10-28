package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// DEFECTS.md D60 through the command, on internal/collect's dottest tree: a
// package in cmd/m.test, which builds, takes the ID of the test main the Go
// command generates for cmd/m. Every command refuses a test-aware load of it,
// exit 2, with nothing on standard output and a diagnostic naming the ID and
// the import the dropped record had; --tests=exclude loads no test main and
// answers. At 4c63cc0 every test-aware run exited 0 with no root.
func TestTwoPackagesUnderOneIDAreRefusedByEveryCommand(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for p, body := range map[string]string{
		"go.mod":                     "module example.com/dt\n\ngo 1.24\n\nrequire corp.example/y v1.0.0\n",
		"cmd/m/main.go":              "package main\n\nfunc main() {}\n",
		"cmd/m/m_test.go":            "package main\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) {}\n",
		"cmd/m.test/main.go":         "package main\n\nimport \"corp.example/y\"\n\nfunc main() { y.F() }\n",
		"vendor/corp.example/y/y.go": "package y\n\nfunc F() {}\n",
		"vendor/modules.txt":         "# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n",
	} {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), body)
	}
	t.Chdir(dir)
	t.Setenv("GOFLAGS", "")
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
				`the first imports "corp.example/y" and the second does not`, "renaming the directory"} {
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
