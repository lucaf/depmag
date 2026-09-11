package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// outputMarker precedes every fenced block in README.md that quotes depmag's
// output. It names the directory to run in, relative to the repository root,
// and the arguments after `depmag`:
//
//	<!-- depmag-output: internal/collect/testdata/edgeremoval | surface ./cmd/app -->
//
// An HTML comment, so it is invisible where the README is rendered.
var outputMarker = regexp.MustCompile(`^<!-- depmag-output: (\S+) \| (.+?) -->$`)

// TestReadmeQuotesRealOutput runs every command README.md marks and asserts
// the quoted block really is in what that command prints.
//
// The README used to quote the `who` refusal verbatim and mark `who` NOT
// BUILT, and nothing tied either copy to the binary. Once `who` shipped, both
// would have been false with every test green. What this checks is the
// tool's OUTPUT against the README's quotation: each marked block must appear
// in the real stdout of the real command, in the directory named, with
// whitespace runs collapsed so a block may be an excerpt re-wrapped at the
// same words. Nothing here compares README prose with README prose.
//
// What it does not check: an output quotation with no marker in front of it.
// The measured cli/cli table cannot carry one - it needs a clone of another
// repository - and its provenance is stated beside it instead. A new quoted
// block has to be marked to be covered, which is why the floor below insists
// that the two blocks the README has now are.
func TestReadmeQuotesRealOutput(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")

	commands := map[string]bool{}
	for i := 0; i < len(lines); i++ {
		m := outputMarker.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		open := i + 1
		if open >= len(lines) || !strings.HasPrefix(lines[open], "```") {
			t.Fatalf("README.md:%d: an output marker must be followed directly by a fenced block", i+1)
		}
		end := open + 1
		for end < len(lines) && !strings.HasPrefix(lines[end], "```") {
			end++
		}
		if end >= len(lines) {
			t.Fatalf("README.md:%d: unterminated fenced block", open+1)
		}
		quoted := collapse(strings.Join(lines[open+1:end], "\n"))
		dir, args := m[1], strings.Fields(m[2])
		line := i + 1
		i = end

		t.Run(dir+" "+m[2], func(t *testing.T) {
			if quoted == "" {
				t.Fatalf("README.md:%d: the marked block is empty, so it asserts nothing", line)
			}
			t.Chdir(filepath.Join(root, dir))
			var out, errb bytes.Buffer
			if code := run(args, &out, &errb); code != exitOK {
				t.Fatalf("README.md:%d quotes `depmag %s`, which exits %d:\n%s",
					line, m[2], code, errb.String())
			}
			if !strings.Contains(collapse(out.String()), quoted) {
				t.Errorf("README.md:%d quotes output that `depmag %s` in %s does not print.\n"+
					"quoted:\n%s\n\nprinted:\n%s", line, m[2], dir, quoted, out.String())
			}
		})
		commands[args[0]] = true
	}
	for _, c := range []string{"surface", "who"} {
		if !commands[c] {
			t.Errorf("README.md has no marked `%s` output; the blocks it quotes are no longer tied "+
				"to the tool", c)
		}
	}
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }
