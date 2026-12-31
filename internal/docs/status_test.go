package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// docs/STATUS.md says what is open and links to the evidence. The two ledgers
// it replaced held more than 15,000 lines, because an entry could also hold its
// history. These limits, in bytes, stop that.
//
// maxStatusEntry is the longest entry when the records migration ended, 522
// bytes. An entry that needs more says too much: the rest belongs behind its
// link.
//
// maxStatusFile is the file's size with its entries in plain words and their
// links to the rendered records, 64,266 bytes, plus 2,200, which is about five
// entries of average size: room to record what one review finds. A change that
// needs more deletes closed entries, or raises the limit and says why.
const (
	maxStatusEntry = 522
	maxStatusFile  = 64266 + 2200
)

// statusIntro is all the text before the first section, blank line included. It
// is longer than an entry may be, so the entry limit cannot hold it: any other
// text there, in whatever Markdown form, is refused instead. A change to the
// introduction is made here too.
const statusIntro = `# Status

What is open in DepMag now. *Product questions* are about the tool, its
specification, tests and documents. *Process questions* are about how changes to
it are made and checked. In each section, what waits on the owner comes first,
then the work for a candidate, a change prepared for ` + "`" + `main` + "`" + `.

An entry opens with the problem. What is seen follows, then the next step and
whose it is, and last, in brackets, the entry's old ID or title and one link to
its record. "§" is a section of the
[specification](../spec/depmag_spec.md), an "ADR" one of the
[decision records](decisions/README.md), and a "fixture" a small Go project that
the tests run on, in ` + "`" + `internal/collect/testdata` + "`" + `.

An entry is deleted when it closes; its history stays in Git. For a verified
defect it records the reproduction. An inference, or a coverage gap, which is
something that no test or check covers, is labelled as one. "Measured" marks
what the writer ran, "by reading" what the writer only read in the code, and
"relayed" what the writer credits only to another session or review: the
record's writer for a claim carried from a record, and the entry's writer for a
claim that no record holds.

Entry IDs such as D27 and O9, here and in code, tests, ADRs and the frozen
records, refer to
[DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md)
and
[PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md),
read at ` + "`" + `99c929fa51b328d686a76be721a3ce42c9dfe4c5` + "`" + `;
closed entries and rulings are read there.
Use that commit to look up an entry by its ID. For a citation of one of their
lines that names no commit, verify the cited passage in Git history before
relying on the line number.

`

// statusSections are the section headings of docs/STATUS.md, all of them and in
// order. Any other heading is refused, one of these at another level included:
// a section that the check did not recognise would hold entries it never saw.
var statusSections = []string{"## Product questions", "## Process questions"}

func TestStatusStaysShort(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "STATUS.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range statusProblems(string(b)) {
		t.Errorf("docs/STATUS.md: %s", p)
	}
}

// statusProblems reports what breaks the limits, and whatever keeps text from
// being held to them: an introduction other than statusIntro, a heading other
// than statusSections, and a line under a section that is in no entry. Two
// sections with no entry are a valid file.
func statusProblems(s string) (problems []string) {
	if len(s) > maxStatusFile {
		problems = append(problems, fmt.Sprintf("the file is %d bytes, over the limit of %d: "+
			"delete closed entries, or shorten open ones", len(s), maxStatusFile))
	}
	intro, sections := s, ""
	if i := strings.Index(s, "\n## "); i >= 0 {
		intro, sections = s[:i+1], s[i+1:]
	}
	if intro != statusIntro {
		problems = append(problems, fmt.Sprintf("the text before the first section, %d bytes, is not the "+
			"introduction, statusIntro, %d bytes: an entry belongs under a section", len(intro), len(statusIntro)))
	}
	headings, entries, stray, inEntry := statusEntries(sections)
	if !slices.Equal(headings, statusSections) {
		problems = append(problems, fmt.Sprintf("the sections are %q, want %q", headings, statusSections))
	}
	for _, l := range inEntry {
		problems = append(problems, fmt.Sprintf("a line under an entry opens with \"#\", so it is a heading, "+
			"which is not allowed there: %q; the only headings are %q", l, statusSections))
	}
	for _, l := range stray {
		problems = append(problems, fmt.Sprintf("a line belongs to no entry of its section: %q", l))
	}
	for _, e := range entries {
		if len(e) > maxStatusEntry {
			first, _, _ := strings.Cut(e, "\n")
			problems = append(problems, fmt.Sprintf("an entry is %d bytes, over the limit of %d: %s",
				len(e), maxStatusEntry, first))
		}
	}
	return problems
}

// statusEntries splits the sections of a status file into their headings and
// their entries. An entry runs from a line opening with "- " to the next such
// line or section heading, so text in any other form after it, a list item with
// another marker included, counts towards its size. stray holds the lines under
// a heading before its first entry. inEntry holds the lines of an entry that
// open with "#", such as a heading, or a wrapped "#12".
func statusEntries(sections string) (headings, entries, stray, inEntry []string) {
	open := false
	for _, l := range strings.Split(sections, "\n") {
		heading := strings.HasPrefix(l, "#")
		switch {
		case heading && (!open || slices.Contains(statusSections, l)):
			headings, open = append(headings, l), false
		case strings.HasPrefix(l, "- "):
			entries, open = append(entries, l), true
		case open:
			if heading {
				inEntry = append(inEntry, l)
			}
			entries[len(entries)-1] += "\n" + l
		case strings.TrimSpace(l) != "":
			stray = append(stray, l)
		}
	}
	for i := range entries {
		entries[i] = strings.TrimRight(entries[i], "\n")
	}
	return headings, entries, stray, inEntry
}

// TestStatusCheckSeesEveryEntry: the check fails on each file whose text it
// could otherwise miss, and passes on one that holds no entry.
func TestStatusCheckSeesEveryEntry(t *testing.T) {
	const product, process = "## Product questions\n", "\n## Process questions\n"
	entry := func(n int) string { return "\n- " + strings.Repeat("x", n-2) + "\n" }
	long := entry(maxStatusEntry + 1)
	body := strings.Repeat("  "+strings.Repeat("x", 70)+"\n", 8) // over maxStatusEntry
	const intro, over = "before the first section", "over the limit"
	const inEntry = "a heading, which is not allowed there"
	for _, c := range []struct {
		name, file string
		want       []string // what each problem says, in order
	}{
		{"both sections present and empty", statusIntro + product + process, nil},
		{"entries at the limit", statusIntro + product + entry(maxStatusEntry) + process + entry(maxStatusEntry), nil},

		{"an entry over the limit, first section", statusIntro + product + long + process, []string{over}},
		{"an entry over the limit, last section", statusIntro + product + process + long, []string{over}},
		{"an entry over the limit in two paragraphs", statusIntro + product + entry(300) + "\n  " + strings.Repeat("y", 300) + "\n" + process, []string{over}},
		{"a bare marker after an entry", statusIntro + product + entry(9) + "-\n" + body + process, []string{over}},
		{"a bare marker before a section's first entry", statusIntro + product + "\n-\n  x\n" + entry(9) + process, []string{"no entry", "no entry"}},
		{"a line before a section's first entry", statusIntro + product + "\nx\n" + entry(9) + process, []string{"no entry"}},
		{"the file over the limit", statusIntro + product + strings.Repeat(entry(maxStatusEntry), maxStatusFile/maxStatusEntry+1) + process, []string{"the file is"}},

		{"before the first section, an entry", statusIntro + long + product + process, []string{intro}},
		{"before the first section, a bare -", statusIntro + "\n-\n" + body + product + process, []string{intro}},
		{"before the first section, a bare *", statusIntro + "\n*\n" + body + product + process, []string{intro}},
		{"before the first section, a bare +", statusIntro + "\n+\n" + body + product + process, []string{intro}},
		{"before the first section, a bare 1.", statusIntro + "\n1.\n" + body + product + process, []string{intro}},
		{"before the first section, a paragraph", statusIntro + "\nOne more thing is open.\n" + product + process, []string{intro}},
		{"before the first section, a quoted block", statusIntro + "\n> One more thing is open.\n" + product + process, []string{intro}},
		{"before the first section, a heading", statusIntro + "\n### Notes\n" + product + process, []string{intro}},
		{"no introduction", product + process, []string{intro, "the sections are"}},

		{"headings one level down", statusIntro + "### Product questions\n" + long + "\n### Process questions\n", []string{intro, "the sections are"}},
		{"the first section missing", statusIntro + long + process, []string{intro, "the sections are"}},
		{"the last section missing", statusIntro + product, []string{"the sections are"}},
		{"both sections missing", statusIntro, []string{"the sections are"}},
		{"a section twice", statusIntro + product + process + process, []string{"the sections are"}},
		{"another section", statusIntro + product + process + "\n## Notes\n", []string{"the sections are"}},

		{"a line opening with # in an entry", statusIntro + product + entry(9) + "#12 is open.\n  x\n" + process, []string{inEntry}},
		{"a line opening with # in an entry, then text over the limit", statusIntro + product + entry(9) + "#12 is open.\n" + body + process, []string{inEntry, over}},
		{"another section after an entry", statusIntro + product + process + entry(9) + "\n## Notes\n" + entry(9), []string{inEntry}},
		{"a section twice, after an entry", statusIntro + product + process + entry(9) + process, []string{"the sections are"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := statusProblems(c.file)
			if !slices.EqualFunc(got, c.want, strings.Contains) {
				t.Errorf("problems %q, want one for each of %q", got, c.want)
			}
		})
	}
}
