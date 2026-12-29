package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// soleSentences is the removal condition of a complete result with one owner
// and a module subject, by owner, as the screen wraps it at 78 columns. The
// words are §6.4's, written here from ADR-0017 and not read off a build.
var soleSentences = map[string]string{
	"corp.example/a": "  Under the current graph, every path from corp.example/a to this module must\n" +
		"  be eliminated before it becomes unreachable from the selected target.\n",
	"corp.example/r": "  Under the current graph, every path from corp.example/r to this module must\n" +
		"  be eliminated before it becomes unreachable from the selected target.\n",
	"corp.example/auth": "  Under the current graph, every path from corp.example/auth to this module\n" +
		"  must be eliminated before it becomes unreachable from the selected target.\n",
	"example.com/ext": "  Under the current graph, every path from example.com/ext to this module must\n" +
		"  be eliminated before it becomes unreachable from the selected target.\n",
}

// solePackageSentence is the same condition for a package subject whose owner
// is corp.example/a.
const solePackageSentence = "  Under the current graph, every path from corp.example/a to this package must\n" +
	"  be eliminated before it becomes unreachable from the selected target.\n"

// vendorplainImporting is an owned copy of vendorplain whose cmd/v has the
// given source in place of its own. The committed fixture is not touched.
func vendorplainImporting(source string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		dst := filepath.Join(t.TempDir(), "vendorplain")
		if err := os.CopyFS(dst, os.DirFS(fixtureDir(t, "vendorplain"))); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, "cmd", "v", "main.go"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return dst
	}
}

// TestWhoSoleOwnedCondition is ADR-0017 through run(), without --all-paths: on
// a complete result with exactly one owner the condition says that every path
// from that owner must be eliminated, in the same words for one path or many,
// while the screen shows that owner's one shortest path. The last two cases
// are the nearest where it must not: two owners, and one owner beside a path
// that no direct root controls. TestOriginsOfUnownedPaths' "F3 who" is the
// latter for an origin that is not a `local` module, and TestWhoAllPathsCases
// holds the agreement with --all-paths. Each case holds the whole block.
func TestWhoSoleOwnedCondition(t *testing.T) {
	inheritNoGoflags(t)
	fixture := func(name string) func(*testing.T) string {
		return func(t *testing.T) string { return fixtureDir(t, name) }
	}
	for _, c := range []struct {
		name  string
		where func(*testing.T) string
		args  []string
		paths []string // each owner's block after "shortest path:", in order
		want  string   // the block under "Removal condition"
		sole  bool
	}{
		{"several paths, two heads", fixture("vendorplain"), []string{"--module", "./cmd/v", "corp.example/auth"},
			[]string{"      corp.example/auth\n"}, soleSentences["corp.example/auth"], true},
		{"several paths, one head", fixture("diamond"), []string{"--module", "./cmd/app", "corp.example/y"},
			[]string{"      corp.example/a\n        -> corp.example/a/d\n        -> corp.example/y\n"},
			soleSentences["corp.example/a"], true},
		{"one path", fixture("sharedmodule"), []string{"--module", "./cmd/app", "corp.example/a"},
			[]string{"      corp.example/a\n"}, soleSentences["corp.example/a"], true},
		{"a package", fixture("sharedmodule"), []string{"./cmd/app", "corp.example/y/p1"},
			[]string{"      corp.example/a\n        -> corp.example/y/p1\n"},
			solePackageSentence, true},
		// The path shown first is gone, and the module is still reachable: the
		// sentence that named "the current path" was false. The owner is not the
		// head of the path that is left.
		{"the shown path eliminated", vendorplainImporting("package main\n\nimport \"corp.example/auth/jwt\"\n\nfunc main() { jwt.Sign() }\n"),
			[]string{"--module", "./cmd/v", "corp.example/auth"},
			[]string{"      corp.example/auth/jwt\n"}, soleSentences["corp.example/auth"], true},
		{"two owners", fixture("sharedmodule"), []string{"./cmd/app", "corp.example/y"},
			[]string{"      corp.example/a\n        -> corp.example/y/p1\n", "      corp.example/b\n        -> corp.example/y/p2\n"},
			"  No single root is sufficient. Under the current graph, all paths from these\n" +
				"  direct roots to corp.example/y must be eliminated before the module becomes\n" +
				"  unreachable from ./cmd/app.\n", false},
		{"one owner, incomplete", whoincompleteBOnly, []string{"--module", "./cmd/app", "corp.example/y"},
			[]string{"      corp.example/b\n        -> corp.example/y/p1\n"},
			"  Eliminating the listed root paths is necessary but may not be sufficient.\n" +
				"  Resolve ownership of example.com/wi/tools to determine the full condition.\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(c.where(t))
			out := runOK(t, append([]string{"who"}, c.args...)...)
			_, block, found := strings.Cut(out, "\nRemoval condition\n")
			block, next, _ := strings.Cut(block, "\n\n")
			if strings.HasPrefix(next, " ") {
				t.Errorf("the removal condition goes on after a blank line:\n%s", out)
			}
			if block = strings.TrimSuffix(block, "\n") + "\n"; !found || block != c.want {
				t.Errorf("removal condition\n%s\nwant\n%s\nscreen:\n%s", block, c.want, out)
			}
			var paths []string
			for _, rest := range strings.Split(out, "    shortest path:\n")[1:] {
				var path strings.Builder
				for _, l := range strings.SplitAfter(rest, "\n") {
					if !strings.HasPrefix(l, "      ") {
						break
					}
					path.WriteString(l)
				}
				paths = append(paths, path.String())
			}
			if !slices.Equal(paths, c.paths) {
				t.Errorf("shortest paths %q, want %q", paths, c.paths)
			}
			// TestWhoAnswersANonExternalSubjectARootPathReaches lets an answer
			// hold none of these, which says nothing about a condition that none
			// of them matches.
			flat := strings.Join(strings.Fields(block), " ")
			if !slices.ContainsFunc(whoRemovalConditions, func(p string) bool { return strings.Contains(flat, p) }) {
				t.Errorf("no pattern of whoRemovalConditions matches %q", flat)
			}
			if got := strings.Contains(flat, "every path from"); got != c.sole {
				t.Errorf("names every path: %v, want %v: %q", got, c.sole, flat)
			}
		})
	}

	// Every path eliminated is also enough: with neither import the module is
	// not reachable at all.
	t.Run("every path eliminated", func(t *testing.T) {
		t.Chdir(vendorplainImporting("package main\n\nfunc main() {}\n")(t))
		var out, errb bytes.Buffer
		got := run([]string{"who", "--module", "./cmd/v", "corp.example/auth"}, &out, &errb)
		if got != exitError || out.Len() != 0 ||
			!strings.Contains(errb.String(), "no module named corp.example/auth is reachable from ./cmd/v.") {
			t.Errorf("exit %d, stdout %q, stderr %q; want %d, nothing, and that the module is not reachable",
				got, out.String(), errb.String(), exitError)
		}
	})
}
