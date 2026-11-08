package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// DEFECTS.md D51 and D62 through the commands, on D62's tree: dottest with a
// directory holding no Go file, a package importing a module nothing
// provides, and D51's package importing a path missing from std. Each exits 2
// with nothing on standard output. D51's target is reported as the Go
// command's failure, with no zero-match and no note about falling back to
// the repository; D62's target names the pattern matching nothing alone. On
// 983a22e the first said "target matches no package: ./app" and the second
// named ./broken too.
func TestAFailedLoadIsNotReportedAsAPatternMatchingNothing(t *testing.T) {
	dir := writeDupTree(t, dotTestTree, map[string]string{
		"empty/README": "not Go\n",
		"broken/b.go":  "package broken\n\nimport _ \"corp.example/missing\"\n",
		"app/main.go":  "package main\n\nimport (\n\t_ \"nosuchstd/pkg\"\n)\n\nfunc main() {}\n",
	})
	home, _ := os.UserHomeDir()
	const d51 = "depmag: go list -pgo=off -deps -json ./app: app/main.go:4:2: package nosuchstd/pkg is not in std ("
	const d62 = "depmag: target matches no package: ./empty/..."
	for _, c := range []struct {
		target []string
		first  string
		exact  bool
	}{
		{[]string{"./app"}, d51, false},
		{[]string{"./empty/...", "./broken"}, d62, true},
	} {
		for _, cmd := range [][]string{{"surface"}, {"impact"}, {"who"}} {
			for _, asJSON := range []bool{false, true} {
				args := append([]string{}, cmd...)
				if asJSON {
					args = append(args, "--json")
				}
				args = append(args, c.target...)
				if cmd[0] != "surface" {
					args = append(args, "corp.example/y")
				}
				var out, errb bytes.Buffer
				got := run(args, &out, &errb)
				msg := errb.String()
				first, _, _ := strings.Cut(msg, "\n")
				if got != exitError || out.Len() != 0 {
					t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none", args, got, out.Len(), exitError)
				}
				if c.exact && first != c.first || !c.exact && !strings.HasPrefix(first, c.first) {
					t.Errorf("depmag %q: stderr begins %q, want %q", args, first, c.first)
				}
				if n := strings.Count(msg, "matches no package"); n != btoi(c.exact) {
					t.Errorf("depmag %q: %d zero-match diagnostics: %s", args, n, msg)
				}
				if strings.Contains(msg, "does not fall back") != c.exact {
					t.Errorf("depmag %q: the note about the repository, want it %v: %s", args, c.exact, msg)
				}
				if strings.Contains(msg, dir) || strings.Contains(msg, "./broken") ||
					home != "" && strings.Contains(msg, home) {
					t.Errorf("depmag %q: the diagnostic carries a directory or names ./broken: %s", args, msg)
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
