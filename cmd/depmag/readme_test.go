package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// outputMarker precedes a fenced block that quotes depmag's output, in the
// documents quotingDocs lists. It names the directory to run in, relative to
// the repository root, and the arguments after `depmag`:
//
//	<!-- depmag-output: internal/collect/testdata/edgeremoval | surface ./cmd/app -->
//
// An HTML comment, so it is invisible where the document is rendered.
var outputMarker = regexp.MustCompile(`^<!-- depmag-output: (\S+) \| (.+?) -->$`)

// quotingDocs lists the documents whose marked blocks are checked, and for
// each the commands it must have a marked block of. The README's two marked
// blocks moved to docs/EXAMPLES.md when the README was restructured for
// v0.3.0, and the floor moved with them. The README stays listed, with no
// floor, so that a marker put there later is checked too.
var quotingDocs = []struct {
	path     string
	commands []string
}{
	{"README.md", nil},
	{"docs/EXAMPLES.md", []string{"surface", "who"}},
}

// TestReadmeQuotesRealOutput runs every command that README.md and
// docs/EXAMPLES.md mark and asserts the quoted block really is in what that
// command prints.
//
// The README used to quote the `who` refusal verbatim and mark `who` NOT
// BUILT, and nothing tied either copy to the binary. Once `who` shipped, both
// would have been false with every test green. What this checks is the
// tool's OUTPUT against the document's quotation: each marked block must appear
// in the real stdout of the real command, in the directory named, with
// whitespace runs collapsed so a block may be an excerpt re-wrapped at the
// same words. Nothing here compares prose with prose.
//
// What it does not check: an output quotation with no marker in front of it.
// The measured fzf and cli/cli figures cannot carry one - each needs a clone
// of another repository - and their provenance is stated beside them instead.
// Nor can the README's first-use example, which runs in a module the reader
// makes. A new quoted block has to be marked to be covered, which is why the
// floor insists that the two blocks docs/EXAMPLES.md has now are.
func TestReadmeQuotesRealOutput(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range quotingDocs {
		commands := checkQuotedOutput(t, root, doc.path)
		for _, c := range doc.commands {
			if !commands[c] {
				t.Errorf("%s has no marked `%s` output; the blocks it quotes are no longer tied "+
					"to the tool", doc.path, c)
			}
		}
	}
}

// checkQuotedOutput checks every marked block of one document, named by its
// path from the repository root, and returns the commands they run.
func checkQuotedOutput(t *testing.T, root, doc string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(doc)))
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
			t.Fatalf("%s:%d: an output marker must be followed directly by a fenced block", doc, i+1)
		}
		end := open + 1
		for end < len(lines) && !strings.HasPrefix(lines[end], "```") {
			end++
		}
		if end >= len(lines) {
			t.Fatalf("%s:%d: unterminated fenced block", doc, open+1)
		}
		quoted := collapse(strings.Join(lines[open+1:end], "\n"))
		dir, args := m[1], strings.Fields(m[2])
		line := i + 1
		i = end

		t.Run(doc+" "+dir+" "+m[2], func(t *testing.T) {
			if quoted == "" {
				t.Fatalf("%s:%d: the marked block is empty, so it asserts nothing", doc, line)
			}
			t.Chdir(filepath.Join(root, dir))
			var out, errb bytes.Buffer
			if code := run(args, &out, &errb); code != exitOK {
				t.Fatalf("%s:%d quotes `depmag %s`, which exits %d:\n%s",
					doc, line, m[2], code, errb.String())
			}
			if !strings.Contains(collapse(out.String()), quoted) {
				t.Errorf("%s:%d quotes output that `depmag %s` in %s does not print.\n"+
					"quoted:\n%s\n\nprinted:\n%s", doc, line, m[2], dir, quoted, out.String())
			}
		})
		commands[args[0]] = true
	}
	return commands
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }
