package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// DEFECTS.md D51 and D62 through the commands, on D62's tree: dottest with a
// directory holding no Go file, a package importing a module nothing
// provides, and D51's package importing a path missing from std. Each exits 2
// with nothing on standard output. D51's target is reported as the Go
// command's failure, with no zero-match and no note about falling back to
// the repository. D62's target names the pattern matching nothing alone on
// the zero-match line, then the target's failed load, once, which names what
// ./broken lacks (the owner's instruction of 2026-11-08). On 983a22e the
// first said "target matches no package: ./app" and the second named
// ./broken too; at 40592e8 the second was the zero-match line alone.
func TestAFailedLoadIsNotReportedAsAPatternMatchingNothing(t *testing.T) {
	dir := writeDupTree(t, dotTestTree, map[string]string{
		"empty/README": "not Go\n",
		"broken/b.go":  "package broken\n\nimport _ \"corp.example/missing\"\n",
		"app/main.go":  "package main\n\nimport (\n\t_ \"nosuchstd/pkg\"\n)\n\nfunc main() {}\n",
	})
	const d51 = "depmag: go list -pgo=off -deps -json ./app: app/main.go:4:2: package nosuchstd/pkg is not in std ("
	const d62 = "depmag: target matches no package: ./empty/..."
	for _, c := range []struct {
		target []string
		first  string
		mixed  bool   // a zero-match line, then the target's failure
		says   string // in the target's failure
	}{
		{[]string{"./app"}, d51, false, "app/main.go:4:2: package nosuchstd/pkg is not in std"},
		{[]string{"./empty/...", "./broken"}, d62, true, "broken/b.go:3:8: cannot find module providing package corp.example/missing"},
	} {
		for _, cmd := range []string{"surface", "impact", "who"} {
			for _, asJSON := range []bool{false, true} {
				args := []string{cmd}
				if asJSON {
					args = append(args, "--json")
				}
				args = append(args, c.target...)
				if cmd != "surface" {
					args = append(args, "corp.example/y")
				}
				wantFailedRun(t, args, dir, c.first, c.mixed, c.says)
			}
		}
	}
}

// wantFailedRun runs depmag and fails the test unless it exits 2 with nothing
// on standard output, standard error beginning with first (that whole line
// when mixed), the target's failure saying says once, the note about the
// repository exactly when a pattern is named, and the analysis root in no
// spelling the existing sanitizer could leave.
func wantFailedRun(t *testing.T, args []string, root, first string, mixed bool, says string) {
	t.Helper()
	var out, errb bytes.Buffer
	got := run(args, &out, &errb)
	msg := errb.String()
	line, _, _ := strings.Cut(msg, "\n")
	if got != exitError || out.Len() != 0 {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, out.Len(), exitError)
	}
	if mixed && line != first || !mixed && !strings.HasPrefix(line, first) {
		t.Errorf("depmag %q: stderr begins %q, want %q", args, line, first)
	}
	if n := strings.Count(msg, "matches no package"); n != btoi(mixed) {
		t.Errorf("depmag %q: %d zero-match diagnostics: %s", args, n, msg)
	}
	if n := strings.Count(msg, says); n != 1 {
		t.Errorf("depmag %q: %q appears %d times, want once: %s", args, says, n, msg)
	}
	if n := strings.Count(msg, "go list -pgo=off"); n != 1 {
		t.Errorf("depmag %q: the target's failure appears %d times, want once: %s", args, n, msg)
	}
	if strings.Contains(msg, "does not fall back") != mixed {
		t.Errorf("depmag %q: the note about the repository, want it %v: %s", args, mixed, msg)
	}
	spellings := []string{root}
	if r, err := filepath.EvalSymlinks(root); err == nil && r != root {
		spellings = append(spellings, r)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" {
		for _, s := range spellings {
			if rest, ok := strings.CutPrefix(s, home); ok {
				spellings = append(spellings, "~"+rest)
			}
		}
	}
	for _, s := range spellings {
		if strings.Contains(msg, s) {
			t.Errorf("depmag %q: the diagnostic carries the analysis root as %q: %s", args, s, msg)
		}
	}
}

// The owner's brief of 2026-11-08, cases A and B, through surface, text and
// --json, in either order. A: from a pure go.work root ./... matches no
// module (§2.1), its classification is open, and it is not named on the
// zero-match line; the Go command's line for it stays visible. B: ./broken
// imports example.com/x/p, required with complete checksums, absent from the
// module cache, offline (§9.2): the target's failure names the module and the
// offline note follows. At 40592e8 each printed the zero-match line alone.
func TestAFailureBesideAPatternMatchingNothingIsReportedByTheCommand(t *testing.T) {
	ws := writeDupTree(t, map[string]string{
		"go.work":        "go 1.24\n\nuse ./a\n",
		"a/go.mod":       "module example.com/a\n\ngo 1.24\n",
		"a/p/p.go":       "package p\n",
		"a/empty/README": "not Go\n",
	}, nil)
	t.Setenv("GOWORK", "")
	for _, target := range [][]string{{"./a/empty/...", "./..."}, {"./...", "./a/empty/..."}} {
		for _, asJSON := range []bool{false, true} {
			args := []string{"surface"}
			if asJSON {
				args = append(args, "--json")
			}
			wantFailedRun(t, append(args, target...), ws, "depmag: target matches no package: ./a/empty/...", true,
				"pattern ./...: directory prefix . does not contain modules listed in go.work")
		}
	}

	cachedModule(t)
	mod := writeDupTree(t, map[string]string{
		"go.mod":       "module example.com/b\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"broken/b.go":  "package broken\n\nimport \"example.com/x/p\"\n\nvar _ = p.F\n",
		"empty/README": "not Go\n",
	}, nil)
	// The checksums, both lines, from the filled cache, offline; then a cache
	// without the module, so that its source is unavailable.
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = mod
	tidy.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOSUMDB=off", "GOTOOLCHAIN=local", "GOWORK=off")
	if out, err := tidy.CombinedOutput(); err != nil {
		t.Fatalf("go mod tidy from the filled cache: %v\n%s", err, out)
	}
	if b, err := os.ReadFile(filepath.Join(mod, "go.sum")); err != nil || strings.Count(string(b), "example.com/x v1.0.0") != 2 {
		t.Fatalf("go.sum %q, %v: want both checksums of example.com/x", b, err)
	}
	t.Setenv("GOMODCACHE", t.TempDir())
	for _, target := range [][]string{{"./empty/...", "./broken"}, {"./broken", "./empty/..."}} {
		for _, asJSON := range []bool{false, true} {
			args := []string{"surface"}
			if asJSON {
				args = append(args, "--json")
			}
			args = append(args, target...)
			wantFailedRun(t, args, mod, "depmag: target matches no package: ./empty/...", true,
				"broken/b.go:3:8: module lookup disabled by GOPROXY=off")
			var out, errb bytes.Buffer
			run(args, &out, &errb)
			for _, says := range []string{"example.com/x v1.0.0", "re-run with --allow-download"} {
				if !strings.Contains(errb.String(), says) {
					t.Errorf("depmag %q: the diagnostic does not say %q: %s", args, says, errb.String())
				}
			}
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
