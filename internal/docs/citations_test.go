// Package docs holds no code. It carries the check that keeps the
// specification citations in the companion records true.
//
// A record that cites `spec/depmag_spec.md:1802` is making a claim about a
// line of another file, and nothing kept the two in step: one insertion into
// the specification silently moved every citation below it. That happened —
// 36 citations across DEFECTS.md and PENDING-DECISIONS.md drifted when the
// E1-E10 batch landed, and a reviewer found them by reading. This asserts them
// instead.
//
// It lives in a test rather than in a script so that `make check` runs it
// through `go test ./...` with no new language dependency, and so that the
// check-nonexec/check-test split in the Makefile is left as it is.
package docs

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The specification is the only cited file this check validates. Citations to
// Go files, to ADRs and to the records themselves are parsed — they have to
// be, because they are what a bare `:N` continuation can attach to — but their
// targets are not read.
const specPath = "spec/depmag_spec.md"

// enforced fails the test; every other file under docs/ is reported. Each of
// these must exist: enforcement that disappears when a file is renamed is
// enforcement that fails open, which is the one thing a check like this may
// not do.
//
// The bound is deliberate. These two files are what the batch that broke the
// citations rewrote. Turning the check on for the rest of docs/ is a separate
// change with its own backlog, and it is recorded as one in DEFECTS.md D21.
var enforced = []string{
	"docs/implementation/DEFECTS.md",
	"docs/decisions/PENDING-DECISIONS.md",
}

// A citation is a backticked `path:N`, `path:N–M`, or a bare `:N` continuing
// whichever file citation precedes it. Bare line numbers in prose are NOT
// citations and are never touched: DEFECTS.md D6 states that a bare number
// there is a pre-application specification line, which is a different
// numbering system and would fail against the applied text.
//
// The token is matched whole, with its delimiting backticks, one line at a
// time. Pairing every backtick in the file instead would make the scan depend
// on global backtick parity: one stray tick in prose would shift every span
// boundary after it and drop the citations below it from the check, silently.
// Measured before this was changed: a single stray backtick inserted at
// DEFECTS.md line 1200 left 11 of 71 citations scanned and the suite green.
var (
	citation1Re = regexp.MustCompile("`(" +
		`[A-Za-z0-9_./-]+\.(?:md|go|sh|json|mod|work):[0-9]+(?:[\x{2013}\x{2014}-][0-9]+)?` +
		"|" +
		`:[0-9]+(?:[\x{2013}\x{2014}-][0-9]+)?` +
		")`")
	fileCite = regexp.MustCompile(`^([A-Za-z0-9_./-]+\.(?:md|go|sh|json|mod|work)):([0-9]+)(?:[\x{2013}\x{2014}-]([0-9]+))?$`)
	contCite = regexp.MustCompile(`^:([0-9]+)(?:[\x{2013}\x{2014}-]([0-9]+))?$`)

	// A specification citation, matched anywhere on a line. It is what the
	// fence stripper looks for in the lines it blanks: see stripFences.
	specCite = regexp.MustCompile("`" + `spec/depmag_spec\.md:[0-9]+`)

	sectionHeading = regexp.MustCompile(`^#{2,6}\s+([0-9]+(?:\.[0-9]+)*)\.?\s`)
	sectionRef     = regexp.MustCompile(`§([0-9]+(?:\.[0-9]+)*)`)

	// A quoted phrase immediately before the citation, allowing the
	// punctuation that separates them: `"…" (`spec/…:N`)`. Curly quotes count:
	// a record that uses them is making the same claim.
	quoteBefore = regexp.MustCompile(`["\x{201C}\x{201D}]([^"\x{201C}\x{201D}]{4,400})["\x{201C}\x{201D}][\s'*)\x{2014},;:.\x{2013}-]*\(?\s*$`)
	// Or immediately after: `` `spec/…:N`, "…" ``.
	quoteAfter = regexp.MustCompile(`^[\s)*,;:\x{2014}-]{0,6}["\x{201C}\x{201D}]([^"\x{201C}\x{201D}]{4,400})["\x{201C}\x{201D}]`)

	// `principle 24 (`:2938`)` — §16's numbered list, cited by number.
	principleBefore = regexp.MustCompile(`[Pp]rinciple ([0-9]+)[\s(]*$`)

	squash = regexp.MustCompile(`\s+`)
)

// citation is one resolved reference from a record into the specification,
// carried with the prose around it so that what it claims can be recovered
// without locating the token a second time.
type citation struct {
	file     string // record it appears in, repo-relative
	line     int    // line of the record it appears on
	text     string // the backticked token, verbatim
	from, to int    // the specification line range it names
	before   string // prose immediately before it, whitespace flattened
	after    string // prose immediately after it
	para     string // the whole paragraph it sits in
}

// anchor is a claim the record makes about the cited lines, recoverable by
// machine: a quoted phrase, the section the prose names, or a §16 principle
// number. A citation with no anchor states a line number and nothing that can
// be checked against it, so it fails too — an unanchored citation is exactly
// the one that rots without a signal.
type anchor struct {
	kind string
	want string
	ok   bool
}

func TestSpecificationCitationsAreTrue(t *testing.T) {
	root := repoRoot(t)

	spec := readLines(t, root, specPath)
	sections := sectionIndex(spec)

	files := markdownUnderDocs(t, root)
	enforce := map[string]bool{}
	for _, f := range enforced {
		enforce[f] = true
	}

	seen := map[string]bool{}
	enforcedSeen := 0
	var reportOnly []string
	for _, rel := range files {
		seen[rel] = true
		cites, problems := collectProblems(rel, readLines(t, root, rel), spec, sections)
		if enforce[rel] {
			enforcedSeen++
			if len(cites) == 0 {
				t.Errorf("%s: no specification citations found; the scanner has stopped seeing them", rel)
			}
			for _, p := range problems {
				t.Errorf("%s", p)
			}
			t.Logf("%s: %d specification citations, %d problems", rel, len(cites), len(problems))
			continue
		}
		reportOnly = append(reportOnly, fmt.Sprintf("%s: %d specification citations, %d would fail",
			rel, len(cites), len(problems)))
		for _, p := range problems {
			reportOnly = append(reportOnly, "    "+p)
		}
	}
	for _, rel := range enforced {
		if !seen[rel] {
			t.Errorf("%s is enforced but is not under docs/; the check has silently stopped "+
				"covering it. Move the path or drop it from `enforced`, deliberately", rel)
		}
	}
	if enforcedSeen != len(enforced) {
		t.Errorf("%d of %d enforced records took the enforced branch; the rest were reported "+
			"and not asserted", enforcedSeen, len(enforced))
	}
	if len(reportOnly) > 0 {
		t.Logf("not enforced (DEFECTS.md D21):\n%s", strings.Join(reportOnly, "\n"))
	}
}

// collectProblems is the whole check for one record: what scan finds, plus
// what verify makes of it. It exists as a function so that a test can put a
// record full of false citations through the same path the real files take.
// Without it, "the check has teeth" was a property of the current data rather
// than of anything asserted: measured, emptying `enforced` or deleting the
// verify call left every test in this file passing.
func collectProblems(rel string, lines, spec []string, sections []section) ([]citation, []string) {
	cites, problems := scanLines(rel, lines)
	for _, c := range cites {
		problems = append(problems, verify(c, spec, sections)...)
	}
	return cites, problems
}

// scan resolves every backticked citation in one record.
//
// Antecedent resolution is the part that has to be right. A bare `:N`
// continues the nearest preceding file citation IN THE SAME PARAGRAPH, and
// DEFECTS.md D6 carries both kinds: `:1988` continues a specification
// citation, while `:358` and `:163–165` continue
// internal/collect/who_test.go. Validating the second kind against the
// specification would report failures that are not there. A continuation with
// no file citation before it in its paragraph is unresolved, and is reported
// rather than guessed at. There is a third outcome, and it is silent by
// design: a `:N` that follows a non-specification citation is skipped without
// a word, even when the line it names is a specification line, because the
// rule that makes D6 checkable is what the record means by it.
func scan(t *testing.T, root, rel string) ([]citation, []string) {
	t.Helper()
	return scanLines(rel, readLines(t, root, rel))
}

func scanLines(rel string, lines []string) ([]citation, []string) {
	body, problems := stripFences(rel, lines)
	text, offsets := join(body)
	paraOf := paragraphs(body)

	var cites []citation
	antecedent := map[int]string{} // paragraph -> most recent file cited in it

	for i, line := range body {
		at := i + 1
		para := paraOf(at)
		for _, m := range citation1Re.FindAllStringSubmatchIndex(line, -1) {
			tok := line[m[2]:m[3]]
			pos := offsets[i] + m[0]
			end := offsets[i] + m[1]

			made := func(from, to int) citation {
				return citation{
					file: rel, line: at, text: tok, from: from, to: to,
					before: flatten(strings.ToValidUTF8(text[max(0, pos-400):pos], "")),
					after:  flatten(strings.ToValidUTF8(text[end:min(len(text), end+400)], "")),
					para:   paragraphText(body, at),
				}
			}

			if f := fileCite.FindStringSubmatch(tok); f != nil {
				// Cleaned before comparing: `./spec/depmag_spec.md:9` and
				// `spec//depmag_spec.md:9` name the specification, and a raw
				// string compare would skip them - and, worse, leave every
				// bare `:N` after them in the paragraph skipped too.
				antecedent[para] = path.Clean(f[1])
				if antecedent[para] != specPath {
					continue
				}
				cites = append(cites, made(atoi(f[2]), atoiOr(f[3], f[2])))
				continue
			}
			c := contCite.FindStringSubmatch(tok)
			if c == nil {
				continue
			}
			switch antecedent[para] {
			case "":
				problems = append(problems, fmt.Sprintf(
					"%s:%d: `%s` continues no file citation in its paragraph; name the file it belongs to",
					rel, at, tok))
			case specPath:
				cites = append(cites, made(atoi(c[1]), atoiOr(c[2], c[1])))
			}
		}
	}
	return cites, problems
}

// stripFences blanks fenced blocks, keeping the line numbering. They hold
// command transcripts and drafted specification text, where a backtick is
// literal content rather than a code span.
//
// It follows CommonMark rather than looking for a line that starts with three
// backticks, because the difference is a silent one. A fence line is indented
// at most three spaces, and a backtick fence's info string may not itself
// contain a backtick - which is what separates a real fence from a line of
// prose opening with an inline ```code``` span. Measured before this was
// written: one such line, or one four-space-indented ``` inside an
// equal-length fence, inverted the fence state for the rest of the file; where
// the remaining fences re-balanced it, 21 of 75 citations left the check with
// nothing reported.
//
// Two backstops, because getting the parse right is not the same as being sure
// of it. An unterminated fence is reported. And a specification citation found
// inside a fenced block is reported: the records put none there, so this fires
// on exactly the case where a misread fence has swallowed prose that was being
// checked. That is what makes a partial, silent loss of coverage loud - the
// `len(cites) == 0` guard only ever caught the total one.
func stripFences(rel string, lines []string) ([]string, []string) {
	body := append([]string(nil), lines...)
	var problems []string

	open, openAt := 0, 0
	var openCh byte
	for i, l := range body {
		trimmed := strings.TrimLeft(l, " ")
		indent := len(l) - len(trimmed)
		t := strings.TrimRight(trimmed, " \t")

		n := 0
		var ch byte
		if len(t) > 0 && (t[0] == '`' || t[0] == '~') {
			ch = t[0]
			for n < len(t) && t[n] == ch {
				n++
			}
		}
		if fence := n >= 3 && indent < 4; fence {
			info := t[n:]
			switch {
			case open == 0 && !(ch == '`' && strings.Contains(info, "`")):
				open, openAt, openCh = n, i+1, ch
				body[i] = ""
				continue
			case open > 0 && ch == openCh && n >= open && strings.TrimSpace(info) == "":
				open = 0
				body[i] = ""
				continue
			}
		}
		if open > 0 {
			if specCite.MatchString(l) {
				problems = append(problems, fmt.Sprintf(
					"%s:%d: a specification citation sits inside the code fence opened at line %d, "+
						"so nothing checks it. If that fence is not meant to be open here, every "+
						"citation under it has silently left the check", rel, i+1, openAt))
			}
			body[i] = ""
		}
	}
	if open > 0 {
		problems = append(problems, fmt.Sprintf(
			"%s:%d: code fence opened here is never closed; every citation below it is unscanned",
			rel, openAt))
	}
	return body, problems
}

// verify checks one citation against the specification, and reports every way
// it can be shown false.
func verify(c citation, spec []string, sections []section) []string {
	var problems []string
	bad := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d: `%s`: ", c.file, c.line, c.text)+
			fmt.Sprintf(format, args...))
	}

	if c.from < 1 || c.to > len(spec) || c.from > c.to {
		bad("names lines %d-%d; %s has %d lines", c.from, c.to, specPath, len(spec))
		return problems
	}

	// A citation that has drifted onto blank lines or lone fences names
	// nothing. This is how the last stale citation of the previous round was
	// finally recognised: `:2365` had become a bare ```text fence. The test is
	// over the whole span, not just a single line, because `:17-18` spells the
	// same defect as `:17` and must not pass by being written as a range.
	empty := true
	for _, l := range spec[c.from-1 : c.to] {
		t := strings.TrimSpace(l)
		if t != "" && !strings.HasPrefix(t, "```") && !strings.HasPrefix(t, "~~~") {
			empty = false
			break
		}
	}
	if empty {
		bad("names %s:%d-%d, which is blank or bare code fences", specPath, c.from, c.to)
		return problems
	}

	span := normalize(strings.Join(spec[c.from-1:c.to], " "))
	anchors := anchorsFor(c, sections, spec, span)
	if len(anchors) == 0 {
		bad("is unanchored: the paragraph quotes nothing from the cited lines, " +
			"names no § containing them, and names no principle. Quote the phrase it " +
			"stands for, or name its section")
		return problems
	}

	// A quoted phrase is the strongest anchor there is, and a false one is
	// reported even when the citation's section still contains it. The
	// section anchor is the weaker claim — the cited line is somewhere inside
	// a section that averages a hundred lines — and it must not be allowed to
	// suppress a quote the check has already shown is not there.
	for _, a := range anchors {
		if a.kind == "quote" && !a.ok {
			bad("quotes %q, which is not in %s:%d-%d: %s", a.want, specPath, c.from, c.to, excerpt(span))
			return problems
		}
	}
	for _, a := range anchors {
		if a.ok {
			return nil
		}
	}
	for _, a := range anchors {
		switch a.kind {
		case "section":
			bad("is cited as %s but %s:%d is in §%s", a.want, specPath, c.from, sectionOf(sections, c.from))
		case "principle":
			bad("is cited as principle %s but %s:%d does not begin %q",
				a.want, specPath, c.from, a.want+".")
		}
	}
	return problems
}

// anchorsFor recovers what the record claims about the cited lines.
func anchorsFor(c citation, sections []section, spec []string, span string) []anchor {
	var out []anchor
	if q := quoteBefore.FindStringSubmatch(c.before); q != nil {
		out = append(out, anchor{"quote", q[1], strings.Contains(span, normalize(q[1]))})
	} else if q := quoteAfter.FindStringSubmatch(c.after); q != nil {
		out = append(out, anchor{"quote", q[1], strings.Contains(span, normalize(q[1]))})
	}
	if p := principleBefore.FindStringSubmatch(c.before); p != nil {
		out = append(out, anchor{"principle", p[1],
			strings.HasPrefix(strings.TrimSpace(spec[c.from-1]), p[1]+".")})
	}

	// The section anchor reads the whole paragraph rather than the sentence:
	// a citation is routinely introduced by a § named a clause or two earlier.
	refs := map[string]bool{}
	for _, m := range sectionRef.FindAllStringSubmatch(c.para, -1) {
		refs[m[1]] = true
	}
	if len(refs) > 0 {
		in := sectionOf(sections, c.from)
		hit := false
		names := make([]string, 0, len(refs))
		for s := range refs {
			if in == s || strings.HasPrefix(in, s+".") {
				hit = true
			}
			names = append(names, s)
		}
		sortSections(names)
		for i, s := range names {
			names[i] = "§" + s
		}
		out = append(out, anchor{"section", strings.Join(names, ", "), hit})
	}
	return out
}

// --- specification sections -------------------------------------------------

type section struct {
	line int
	num  string
}

// sectionIndex reads the headings of the specification, over a fence-stripped
// copy of it: a numbered `##` line inside a fenced block there is drafted text,
// and registering it as a section would shift sectionOf for everything below
// with no sign. Measured: no such heading exists today.
func sectionIndex(spec []string) []section {
	body, _ := stripFences(specPath, spec)
	var out []section
	for i, l := range body {
		if m := sectionHeading.FindStringSubmatch(l); m != nil {
			out = append(out, section{i + 1, m[1]})
		}
	}
	return out
}

func sectionOf(sections []section, line int) string {
	i := sort.Search(len(sections), func(i int) bool { return sections[i].line > line })
	if i == 0 {
		return ""
	}
	return sections[i-1].num
}

// sortSections orders §4.3 before §10, which a string sort does not.
func sortSections(nums []string) {
	sort.Slice(nums, func(i, j int) bool {
		a, b := strings.Split(nums[i], "."), strings.Split(nums[j], ".")
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k] != b[k] {
				return atoi(a[k]) < atoi(b[k])
			}
		}
		return len(a) < len(b)
	})
}

// --- text helpers -----------------------------------------------------------

// normalize makes two renderings of the same sentence comparable: markdown
// emphasis and code ticks dropped, curly quotes folded, whitespace collapsed,
// so a quote that wraps in the record still matches a specification line that
// wraps elsewhere.
func normalize(s string) string {
	s = strings.NewReplacer(
		"`", "", "*", "", "_", "",
		"“", `"`, "”", `"`, "‘", "'", "’", "'",
	).Replace(s)
	return strings.TrimSpace(squash.ReplaceAllString(s, " "))
}

func flatten(s string) string { return squash.ReplaceAllString(s, " ") }

func join(lines []string) (string, []int) {
	var b strings.Builder
	offsets := make([]int, len(lines))
	for i, l := range lines {
		offsets[i] = b.Len()
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return b.String(), offsets
}

// paragraphs numbers the blank-line-separated blocks of a record.
func paragraphs(lines []string) func(int) int {
	idx := make([]int, len(lines)+2)
	n := 0
	for i, l := range lines {
		if strings.TrimSpace(l) == "" {
			n++
		}
		idx[i+1] = n
	}
	return func(line int) int {
		if line < 1 || line >= len(idx) {
			return -1
		}
		return idx[line]
	}
}

func paragraphText(lines []string, line int) string {
	lo := line - 1
	for lo > 0 && strings.TrimSpace(lines[lo-1]) != "" {
		lo--
	}
	hi := line - 1
	for hi+1 < len(lines) && strings.TrimSpace(lines[hi+1]) != "" {
		hi++
	}
	return strings.Join(lines[lo:hi+1], " ")
}

// excerpt cuts on a rune boundary: the specification is full of §, — and ∧,
// and a failure message that ends in a broken rune is a failure message
// someone has to decode.
func excerpt(s string) string {
	r := []rune(s)
	if len(r) > 120 {
		return string(r[:120]) + "…"
	}
	return s
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

func atoiOr(s, fallback string) int {
	if s == "" {
		return atoi(fallback)
	}
	return atoi(s)
}

// readLines reads a repo-relative path and names it that way on failure: an
// absolute path in test output identifies the machine and nothing else (§9.4).
func readLines(t *testing.T, root, rel string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("reading %s: %v", rel, err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

func markdownUnderDocs(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(filepath.Join(root, "docs"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walking docs/: %v", err)
	}
	sort.Strings(out)
	return out
}

// repoRoot walks up from the package directory to the module root, so the
// check runs the same from `go test ./...` and from this directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test's working directory")
		}
		dir = parent
	}
}

// --- the check's own teeth --------------------------------------------------

// Antecedent resolution is the part a naive implementation gets wrong, and
// DEFECTS.md D6 is where it shows: one bare continuation there belongs to the
// specification and another to internal/collect/who_test.go. Validating the
// second against the specification reports a failure that is not there.
func TestBareContinuationsResolveToTheirOwnFile(t *testing.T) {
	cites, problems := scanLines("record.md", []string{
		"A paragraph citing `internal/collect/who_test.go:358` and also `:163-165`.",
		"",
		"A paragraph citing §10.3 at `spec/depmag_spec.md:2372` and also `:2374`.",
		"",
		"A paragraph opening with a bare `:2372` and nothing before it.",
	})

	var got []int
	for _, c := range cites {
		got = append(got, c.from)
	}
	if len(got) != 2 || got[0] != 2372 || got[1] != 2374 {
		t.Errorf("resolved specification citations = %v, want [2372 2374]: the Go-file "+
			"continuations must not be read as specification lines", got)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "continues no file citation") {
		t.Errorf("problems = %v, want exactly one unresolved continuation", problems)
	}
}

// The scan must not depend on global backtick parity, and must not lose part
// of a file to a fence it misreads. Both were silent failures: the citations
// below simply stopped being checked.
func TestScanSurvivesStrayBackticksAndMisreadFences(t *testing.T) {
	cited := func(cs []citation) []int {
		var out []int
		for _, c := range cs {
			out = append(out, c.from)
		}
		return out
	}

	t.Run("stray backtick on its own line", func(t *testing.T) {
		cites, problems := scanLines("record.md", []string{
			"A stray ` in prose.",
			"",
			"§10.3 at `spec/depmag_spec.md:2372`.",
		})
		if len(cites) != 1 || len(problems) != 0 {
			t.Errorf("cites=%v problems=%v; a stray backtick must not hide what follows it",
				cited(cites), problems)
		}
	})

	// The case the whole-token regex is actually load-bearing for. Measured:
	// with the pre-repair `([^`]+)` pairing, this finds nothing.
	t.Run("stray backtick on the citation's own line", func(t *testing.T) {
		cites, _ := scanLines("record.md", []string{
			"§10.3: a stray ` tick and then `spec/depmag_spec.md:2372` on one line.",
		})
		if len(cites) != 1 {
			t.Errorf("cites=%v, want the citation found beside the stray tick", cited(cites))
		}
	})

	// A line of prose that opens with an inline ```code``` span is not a
	// fence: CommonMark forbids a backtick in a backtick fence's info string.
	// Reading it as one inverted the fence state for the rest of the file.
	t.Run("inline triple-backtick span is not a fence", func(t *testing.T) {
		cites, problems := scanLines("record.md", []string{
			"```depmag graph``` is the command.",
			"",
			"§10.3 at `spec/depmag_spec.md:2372`.",
		})
		if len(cites) != 1 || len(problems) != 0 {
			t.Errorf("cites=%v problems=%v; an inline span must not open a fence",
				cited(cites), problems)
		}
	})

	// A closing fence is indented at most three spaces. Read as a close, this
	// shape dropped the citation between the two fences and scanned the one
	// inside them, with nothing reported.
	t.Run("four-space-indented fence line is content", func(t *testing.T) {
		cites, problems := scanLines("record.md", []string{
			"```text",
			"    ```",
			"drafted, not checked: `spec/depmag_spec.md:1`",
			"```",
			"§10.3 at `spec/depmag_spec.md:2372`.",
		})
		if got := cited(cites); len(got) != 1 || got[0] != 2372 {
			t.Errorf("cites=%v, want only the citation outside the fence", got)
		}
		if len(problems) != 1 || !strings.Contains(problems[0], "sits inside the code fence") {
			t.Errorf("problems=%v, want the fenced citation reported", problems)
		}
	})

	t.Run("fence nested in a longer fence", func(t *testing.T) {
		cites, problems := scanLines("record.md", []string{
			"````text",
			"```",
			"drafted content",
			"```",
			"````",
			"",
			"§10.3 at `spec/depmag_spec.md:2372`.",
		})
		if got := cited(cites); len(got) != 1 || got[0] != 2372 {
			t.Errorf("cites=%v, want only the one outside the fence", got)
		}
		if len(problems) != 0 {
			t.Errorf("problems=%v, want none", problems)
		}
	})

	// A closing fence carries nothing after it; a line that does is content.
	t.Run("trailing text does not close a fence", func(t *testing.T) {
		_, problems := scanLines("record.md", []string{"```text", "``` and more", "x"})
		if len(problems) != 1 || !strings.Contains(problems[0], "never closed") {
			t.Errorf("problems=%v, want the fence reported unterminated", problems)
		}
	})

	t.Run("tilde fence is closed only by tildes", func(t *testing.T) {
		cites, problems := scanLines("record.md", []string{
			"~~~text", "```", "~~~", "§10.3 at `spec/depmag_spec.md:2372`.",
		})
		if len(cites) != 1 || len(problems) != 0 {
			t.Errorf("cites=%v problems=%v", cited(cites), problems)
		}
	})

	t.Run("unterminated fence is reported", func(t *testing.T) {
		_, problems := scanLines("record.md", []string{"```text", "content"})
		if len(problems) != 1 || !strings.Contains(problems[0], "never closed") {
			t.Errorf("problems = %v, want the unterminated fence reported", problems)
		}
	})

	// The backstop for the whole class: a fence that swallows prose carrying
	// specification citations says so, rather than quietly narrowing the check.
	t.Run("a citation inside a fence is reported", func(t *testing.T) {
		_, problems := scanLines("record.md", []string{
			"```", "§10.3 at `spec/depmag_spec.md:2372`.", "```",
		})
		if len(problems) != 1 || !strings.Contains(problems[0], "sits inside the code fence") {
			t.Errorf("problems=%v, want the fenced citation reported", problems)
		}
	})
}

// A cited path is compared after cleaning: three spellings of the
// specification that a raw string compare skipped, taking every bare
// continuation after them in the paragraph with it.
func TestNonCanonicalSpecPathsAreStillChecked(t *testing.T) {
	for _, spelling := range []string{
		"./spec/depmag_spec.md:2372",
		"spec//depmag_spec.md:2372",
		"spec/../spec/depmag_spec.md:2372",
	} {
		cites, _ := scanLines("record.md", []string{"§10.3 at `" + spelling + "` and `:2374`."})
		if len(cites) != 2 {
			t.Errorf("%s: cites=%d, want 2 (the citation and its continuation)", spelling, len(cites))
		}
	}
}

// A check that passes on a citation it cannot read is worse than none. Each
// case here is a citation the batch's drift actually produced.
func TestDriftedCitationsFail(t *testing.T) {
	spec := []string{
		"## 4. Ownership classification",        // 1
		"",                                      // 2
		"Uncertainty resolves toward external.", // 3
		"",                                      // 4
		"## 5. Category treatment",              // 5
		"",                                      // 6
		"The standard library is excluded.",     // 7
		"",                                      // 8
		"## 16. Design principles",              // 9
		"",                                      // 10
		"24. One source of truth per fact.",     // 11
		"",                                      // 12
		"### 4.3 Classification rules",          // 13
		"",                                      // 14
		"Defaults are ordered.",                 // 15
		"```text",                               // 16
		"```",                                   // 17
	}
	sections := sectionIndex(spec)

	cases := []struct {
		name string
		c    citation
		want string
	}{
		{"quote no longer at the cited line",
			citation{from: 7, to: 7, before: `§5 says "Uncertainty resolves toward external" `},
			"which is not in"},
		{"a true section anchor does not suppress a false quote",
			citation{from: 7, to: 7,
				before: `§5 says "Uncertainty resolves toward external" `,
				para:   `§5 says "Uncertainty resolves toward external" here.`},
			"which is not in"},
		{"a false quote after the citation is caught too",
			citation{from: 7, to: 7, after: `, "Uncertainty resolves toward external"`},
			"which is not in"},
		{"principle number no longer at the cited line",
			citation{from: 7, to: 7, before: `principle 24 (`},
			"does not begin"},
		{"citation drifted into the next section",
			citation{from: 7, to: 7, para: "§4 governs this."},
			"is in §5"},
		{"citation ran off the end",
			citation{from: 99, to: 99, para: "§4 governs this."},
			"has 17 lines"},
		{"citation landed on a blank line",
			citation{from: 6, to: 6, para: "§5 governs this."},
			"blank or bare code fences"},
		{"citation states a line and nothing checkable",
			citation{from: 3, to: 3},
			"unanchored"},
		{"citation landed on a bare code fence",
			citation{from: 16, to: 16, para: "§16 governs this."},
			"blank or bare code fences"},
		{"a blank span written as a range does not escape the rule",
			citation{from: 16, to: 17, para: "§16 governs this."},
			"blank or bare code fences"},
		{"range written backwards",
			citation{from: 7, to: 3, para: "§5 governs this."},
			"has 17 lines"},
		{"line zero",
			citation{from: 0, to: 0, para: "§4 governs this."},
			"has 17 lines"},
		{"capitalised principle number no longer at the cited line",
			citation{from: 7, to: 7, before: `Principle 24 (`},
			"does not begin"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := verify(tc.c, spec, sections)
			if len(problems) == 0 {
				t.Fatalf("verify accepted it; want a failure mentioning %q", tc.want)
			}
			if !strings.Contains(problems[0], tc.want) {
				t.Errorf("verify said %q, want it to mention %q", problems[0], tc.want)
			}
		})
	}

	// The mirror: a citation that is true passes on each kind of anchor.
	for _, c := range []citation{
		{from: 3, to: 3, before: `§4 says "Uncertainty resolves toward external" `},
		{from: 3, to: 3, after: `, "Uncertainty resolves toward external"`},
		{from: 11, to: 11, before: `principle 24 (`},
		{from: 11, to: 11, before: `Principle 24 (`},
		{from: 3, to: 3, para: "§4 governs this."},
		{from: 7, to: 7, para: "§5 governs this."},
		// A §4 reference covers a citation into §4.3: the subsection is part
		// of the section the prose names.
		{from: 15, to: 15, para: "§4 governs this."},
	} {
		if problems := verify(c, spec, sections); len(problems) != 0 {
			t.Errorf("verify rejected a true citation %+v: %v", c, problems)
		}
	}
}

// Enforcement that vanishes when a file is renamed is enforcement that fails
// open. Measured before this was added: renaming DEFECTS.md left the suite ok.
func TestEveryEnforcedFileIsPresent(t *testing.T) {
	root := repoRoot(t)
	for _, rel := range enforced {
		// The error is not printed: it carries the absolute path, and no
		// machine-local path belongs in output (GOVERNANCE.md, Verification).
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("%s is in `enforced` but cannot be read", rel)
		}
	}
	found := map[string]bool{}
	for _, rel := range markdownUnderDocs(t, root) {
		found[rel] = true
	}
	for _, rel := range enforced {
		if !found[rel] {
			t.Errorf("%s is in `enforced` but the docs/ walk does not reach it", rel)
		}
	}

	// Present and walked is not the same as covered. This is the property the
	// `len(cites) == 0` guard inside TestSpecificationCitationsAreTrue holds;
	// asserting it here as well means neither place is the only thing standing
	// between a scanner that has stopped seeing citations and a green suite.
	spec := readLines(t, root, specPath)
	sections := sectionIndex(spec)
	for _, rel := range enforced {
		cites, _ := collectProblems(rel, readLines(t, root, rel), spec, sections)
		if len(cites) == 0 {
			t.Errorf("%s yields no specification citations; the scan no longer reaches it", rel)
		}
	}
}

// The check's wiring, not just its predicates.
//
// TestDriftedCitationsFail pins verify as a pure function, and every mutation
// of its predicates is caught there. Nothing pinned the path a real file
// travels: measured on the tip before this was added, emptying `enforced`,
// deleting the verify call, or dropping the problem report left every test in
// this file passing, because the enforced records happen to be clean. "The
// check has teeth" was a property of today's data.
//
// This record carries one of each kind of false citation and goes through
// collectProblems, which is what the real files go through.
func TestARecordOfFalseCitationsIsReported(t *testing.T) {
	spec := []string{
		"## 4. Ownership classification",        // 1
		"",                                      // 2
		"Uncertainty resolves toward external.", // 3
		"",                                      // 4
		"## 5. Category treatment",              // 5
		"",                                      // 6
		"The standard library is excluded.",     // 7
	}
	sections := sectionIndex(spec)

	cites, problems := collectProblems("record.md", []string{
		"§5 says \"Uncertainty resolves toward external\" (`spec/depmag_spec.md:7`).",
		"",
		"§4 governs `spec/depmag_spec.md:7`.",
		"",
		"§4 at `spec/depmag_spec.md:99`.",
		"",
		"§4 at `spec/depmag_spec.md:4`.",
		"",
		"§4 at `spec/depmag_spec.md:3`, per `internal/collect/who_test.go:1`, and `:7`.",
		"",
		"A paragraph opening with a bare `:3`.",
		"",
		"```",
		"§4 at `spec/depmag_spec.md:3`",
		"```",
	}, spec, sections)

	if len(cites) == 0 {
		t.Fatal("no citations resolved; the scan is not reaching this record at all")
	}
	for _, want := range []string{
		"which is not in",            // quoted phrase absent from the cited lines
		"is in §5",                   // drifted across a section boundary
		"has 7 lines",                // ran off the end
		"blank or bare code fences",  // landed on nothing
		"continues no file citation", // orphan continuation
		"sits inside the code fence", // swallowed by a fence
	} {
		found := false
		for _, p := range problems {
			if strings.Contains(p, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no problem mentioning %q; got %d problems:\n%s",
				want, len(problems), strings.Join(problems, "\n"))
		}
	}
}

// An empty `enforced` disables the check and every other test here still
// passes, so the set itself is asserted.
func TestTheEnforcedSetIsWhatItClaims(t *testing.T) {
	want := map[string]bool{
		"docs/implementation/DEFECTS.md":      true,
		"docs/decisions/PENDING-DECISIONS.md": true,
	}
	got := map[string]bool{}
	for _, rel := range enforced {
		got[rel] = true
	}
	if len(got) != len(want) {
		t.Errorf("enforced = %v, want the %d records the check covers", enforced, len(want))
	}
	for rel := range want {
		if !got[rel] {
			t.Errorf("%s has left `enforced`; the check no longer covers it", rel)
		}
	}
}
