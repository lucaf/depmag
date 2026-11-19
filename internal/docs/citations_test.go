// Package docs holds no code. It carries the check that keeps the line
// citations in the companion records true: citations of the specification,
// and citations of the repository's own code and records.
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
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The specification is cited by section, so its citations are checked against
// its section index as well as its text: the tip's for an unpinned citation,
// and for a pinned one the text and the index of the specification at that
// commit (collectProblems). Every other cited file — Go code, scripts, ADRs,
// the records themselves — is resolved in the repository and checked against
// its own lines: see verifyFile.
const specPath = "spec/depmag_spec.md"

// enforced fails the test; every other file under docs/ is reported. Each of
// these must exist: enforcement that disappears when a file is renamed is
// enforcement that fails open, which is the one thing a check like this may
// not do.
//
// The bound is deliberate. The first two are what the batch that broke the
// citations rewrote; MATRIX-READINGS.md was added once it reported no problem.
// CORPUS-REGISTRATION.md is enforced from its first draft, because
// PILOT-REGISTRATION.md, which it is modelled on, is reported rather than
// asserted and accumulated wrong specification citations, one off by 292
// lines. The check validates citations into this project only: evidence
// quoted from the twenty external corpus repositories is not checked by it,
// and is verified against the pinned trees in review. Turning the check on
// for the rest of docs/ is a separate change with its own backlog, and it is
// recorded as one in DEFECTS.md D21.
var enforced = []string{
	"docs/implementation/DEFECTS.md",
	"docs/decisions/PENDING-DECISIONS.md",
	"docs/implementation/MATRIX-READINGS.md",
	"docs/implementation/CORPUS-REGISTRATION.md", "docs/implementation/CORPUS-RESULTS.md",
}

// A citation is a backticked `path:N`, `path:N–M`, or a bare `:N` continuing
// whichever file citation precedes it. Or, for a record (a .md file other than
// the specification), `path:#` or a bare `:#`: no line number, only the place
// in that file carrying the anchor beside it, which must occur there exactly
// once (verifyAnchored). An insertion into a record moves every `path:N` into
// it below that point (DEFECTS.md D35); it moves no `path:#`. A `#` is the
// whole of what follows the colon: beside a range, `path:#–5` or `path:4–#`,
// it is malformed and reported, never read as a line number.
//
// Bare line numbers in prose are NOT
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
	// Scanned wide: `#` is admitted as a whole segment on either side of a
	// range, so `path:#–5`, `path:4–#` and `:#-4` are found and reported as
	// malformed. A `#` that is not a whole segment is not: `path:#5`,
	// `path:##` and `:#5` match nothing here and stay prose, as a misspelled
	// `path:N` always has.
	citation1Re = regexp.MustCompile("`(" +
		`[A-Za-z0-9_./-]+\.(?:md|go|sh|json|mod|work):(?:[0-9]+|#)(?:[\x{2013}\x{2014}-](?:[0-9]+|#))?` +
		"|" +
		`:(?:[0-9]+|#)(?:[\x{2013}\x{2014}-](?:[0-9]+|#))?` +
		")`")
	fileCite = regexp.MustCompile(`^([A-Za-z0-9_./-]+\.(?:md|go|sh|json|mod|work)):([0-9]+)(?:[\x{2013}\x{2014}-]([0-9]+))?$`)
	contCite = regexp.MustCompile(`^:([0-9]+)(?:[\x{2013}\x{2014}-]([0-9]+))?$`)
	// `path:#` and `:#`, exactly. Whatever else citation1Re found is malformed;
	// its path, if it has one, is taken from citePath.
	hashCite = regexp.MustCompile(`^([A-Za-z0-9_./-]+\.(?:md|go|sh|json|mod|work))?:#$`)
	citePath = regexp.MustCompile(`^([A-Za-z0-9_./-]+\.(?:md|go|sh|json|mod|work)):`)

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

// citation is one resolved reference from a record into another file,
// carried with the prose around it so that what it claims can be recovered
// without locating the token a second time.
type citation struct {
	file     string // record it appears in, repo-relative
	line     int    // line of the record it appears on
	text     string // the backticked token, verbatim
	target   string // the cited file as written, cleaned; see resolve
	pin      string // the commit it is a claim about, or "" for the tip; see pinAfter
	from, to int    // the line range it names; 0 for a `:#`
	hash     bool   // written `path:#` or `:#`: placed by its anchor alone; see verifyAnchored
	paraFrom int    // the 1-based line range of the paragraph it sits in, as scan
	paraTo   int    // read it, fences blanked
	before   string // prose immediately before it, whitespace flattened
	run      string // the same with the pins bound before it left out; see beforeRun
	after    string // prose immediately after it
	next     string // the same past a commit opening it that the scan bound; see afterText
	para     string // the whole paragraph it sits in
}

// anchor is a claim the record makes about the cited lines, recoverable by
// machine: a quoted phrase, the section the prose names, or a §16 principle
// number for the specification; a quoted phrase or a code span for any other
// file (see fileAnchorsFor). A `path:N` with no anchor states a line number
// and nothing that can be checked against it, and a `:#` with none states
// nothing at all, so both fail — an unanchored citation is exactly the one
// that rots without a signal.
type anchor struct {
	kind string
	want string
	ok   bool
}

func TestSpecificationCitationsAreTrue(t *testing.T) {
	root := repoRoot(t)

	spec := readLines(t, root, specPath)
	sections := sectionIndex(spec)
	tr := repoTree(t, root)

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
		got := collectProblems(rel, readLines(t, root, rel), spec, sections, tr)
		if enforce[rel] {
			enforcedSeen++
			if len(got.spec) == 0 {
				t.Errorf("%s: no specification citations found; the scanner has stopped seeing them", rel)
			}
			if len(got.files) == 0 {
				t.Errorf("%s: no file citations found; the scanner has stopped seeing them", rel)
			}
			for _, p := range got.all() {
				t.Errorf("%s", p)
			}
			t.Logf("%s: %s", rel, summary(got))
			for _, why := range []string{unreadShallow, unreadNoRepo} {
				for _, u := range got.unchecked[why] {
					t.Logf("    %s", u)
				}
			}
			continue
		}
		reportOnly = append(reportOnly, fmt.Sprintf("%s: %s", rel, summary(got)))
		for _, p := range got.all() {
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
func collectProblems(rel string, lines, spec []string, sections []section, tr *tree) checked {
	cites, problems := scanLines(rel, lines)
	out := checked{problems: map[string][]string{"scan": problems}, unchecked: map[string][]string{}}
	notRead := func(c citation, unread string) {
		out.unchecked[unread] = append(out.unchecked[unread], fmt.Sprintf(
			"%s:%d: `%s` is pinned to %s, which cannot be read here (%s); not checked",
			c.file, c.line, c.text, c.pin, unread))
	}
	sectionsAt := map[string][]section{} // pin -> the section index of the specification there
	for _, c := range cites {
		if c.target == specPath {
			out.spec = append(out.spec, c)
			if c.pin == "" {
				out.problems["spec"] = append(out.problems["spec"], verify(c, spec, sections)...)
				continue
			}
			// A pinned citation is a claim about the specification at that
			// commit: its lines, and the sections as they were bounded there.
			// It is read as a pinned file citation is read, by resolve, and on
			// the same terms: unreadable in a shallow clone or outside a
			// repository it is counted and said; any other failure to read it
			// is a problem. Nothing here reaches for the tip's text instead.
			_, then, problem, unread := tr.resolve(c)
			if unread != "" {
				notRead(c, unread)
				continue
			}
			if problem != "" {
				out.problems["spec"] = append(out.problems["spec"], problem)
				continue
			}
			in, ok := sectionsAt[c.pin]
			if !ok {
				in = sectionIndex(then)
				sectionsAt[c.pin] = in
			}
			out.problems["spec"] = append(out.problems["spec"], verify(c, then, in)...)
			continue
		}
		cl := classOf(c.target)
		out.files = append(out.files, c)
		target, lines, problem, unread := tr.resolve(c)
		if unread != "" {
			notRead(c, unread)
			continue
		}
		if problem != "" {
			out.problems[cl] = append(out.problems[cl], problem)
			continue
		}
		c.target = target
		if c.hash {
			// A bare basename is resolved only here, so the specification
			// can first be recognised here too.
			if p := hashRefused(c); p != "" {
				out.problems["scan"] = append(out.problems["scan"],
					fmt.Sprintf("%s:%d: `%s` %s", c.file, c.line, c.text, p))
				continue
			}
			out.problems[cl] = append(out.problems[cl], verifyAnchored(c, lines)...)
			continue
		}
		out.problems[cl] = append(out.problems[cl], verifyFile(c, lines)...)
	}
	return out
}

// checked is one record's result. Problems are kept by class so that the
// report says which kind of citation a record's backlog is made of: "spec",
// "code" (Go files and scripts), "record" (every other cited file), and
// "scan" (orphan continuations, fences, and malformed or refused `:#` forms).
type checked struct {
	spec, files []citation
	problems    map[string][]string
	unchecked   map[string][]string // pinned citations not readable here, by why; see readAt
}

// The two reasons a pinned citation can go unread, and the only two resolve
// accepts: any other reason a reader gives fails the citation. Each is
// a place where the check cannot assert, not a place where it found the
// citation true or false, so each is counted and said, never folded into
// either outcome.
const (
	unreadShallow = "shallow clone"
	unreadNoRepo  = "no repository"
)

var classes = []string{"spec", "code", "record", "scan"}

func (c checked) all() []string {
	var out []string
	for _, cl := range classes {
		out = append(out, c.problems[cl]...)
	}
	return out
}

func classOf(target string) string {
	switch path.Ext(target) {
	case ".go", ".sh":
		return "code"
	}
	return "record"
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
// rather than guessed at. A `:N` that follows a Go-file citation is a Go-file
// citation, even when the line it names is also a specification line, because
// the rule that makes D6 checkable is what the record means by it.
func scan(t *testing.T, root, rel string) ([]citation, []string) {
	t.Helper()
	return scanLines(rel, readLines(t, root, rel))
}

func scanLines(rel string, lines []string) ([]citation, []string) {
	body, problems := stripFences(rel, lines)
	text, offsets := join(body)
	paraOf := paragraphs(body)

	var cites []citation
	var pins [][2]int              // where the words of each pin bound so far stand in text
	antecedent := map[int]string{} // paragraph -> most recent file cited in it
	named := map[int][]string{}    // paragraph -> every path cited in it, in order
	pinned := map[int]string{}     // paragraph -> the commit its antecedent is pinned to

	for i, line := range body {
		at := i + 1
		para := paraOf(at)
		for _, m := range citation1Re.FindAllStringSubmatchIndex(line, -1) {
			tok := line[m[2]:m[3]]
			pos := offsets[i] + m[0]
			end := offsets[i] + m[1]
			// The prose either side stops at the paragraph: a heading or the
			// last sentence of the paragraph above is not a claim about this
			// citation, and read as one it anchored D15's first citation to
			// the entry's title.
			first, last := paragraphLines(body, at)
			lo, hi := offsets[first], offsets[last]+len(body[last])

			made := func(from, to int) citation {
				c := citation{
					file: rel, line: at, text: tok, target: antecedent[para], from: from, to: to,
					before:   flatten(strings.ToValidUTF8(text[max(lo, pos-400):pos], "")),
					run:      flatten(strings.ToValidUTF8(beforeRun(text, lo, pos, pins), "")),
					para:     paragraphText(body, at),
					pin:      pinned[para],
					paraFrom: first + 1,
					paraTo:   last + 1,
				}
				// Whether a commit is this citation's own pin is read in the
				// 400 bytes after it and no further.
				own := pinAfter.FindStringSubmatch(flatten(strings.ToValidUTF8(text[end:min(hi, end+400)], "")))
				if own != nil {
					c.pin = own[1]
					if w := pinWords.FindStringSubmatchIndex(text[end:hi]); w != nil {
						pins = append(pins, [2]int{end + w[2], end + w[3]})
					}
				}
				// What is read after it for an anchor goes past a commit
				// opening that prose, as far as it would be read with the
				// commit taken out, only where the scan bound the commit
				// written there: this citation's own pin, or the pin of the
				// citation before it, written after the parenthesis closing
				// around this one. A commit the scan did not bind is text,
				// read as it is, whatever it names: see pastPin. (An own pin
				// written after a code span in parentheses does not open the
				// prose, and neither pinGap nor pastPin finds it there.)
				lead := own != nil
				reach := 400
				if p := pinGap.FindStringSubmatchIndex(text[end:hi]); p != nil {
					if p[2] != p[3] {
						lead = boundPin(pins, lo, [2]int{end + p[3], end + p[1]})
					}
					if lead {
						reach += p[1] - (p[3] - p[2])
					}
				}
				c.after = flatten(strings.ToValidUTF8(text[end:min(hi, end+reach)], ""))
				c.next = c.after
				if lead {
					c.next = pastPin(c.after)
				}
				return c
			}

			if f := fileCite.FindStringSubmatch(tok); f != nil {
				// Cleaned before comparing: `./spec/depmag_spec.md:9` and
				// `spec//depmag_spec.md:9` name the specification, and a raw
				// string compare would skip them - and, worse, leave every
				// bare `:N` after them in the paragraph skipped too.
				antecedent[para] = sameParagraph(path.Clean(f[1]), named[para])
				named[para] = append(named[para], antecedent[para])
				pinned[para] = ""
				c := made(atoi(f[2]), atoiOr(f[3], f[2]))
				pinned[para] = c.pin
				cites = append(cites, c)
				continue
			}
			if c := contCite.FindStringSubmatch(tok); c != nil {
				if antecedent[para] == "" {
					problems = append(problems, fmt.Sprintf(
						"%s:%d: `%s` continues no file citation in its paragraph; name the file it belongs to",
						rel, at, tok))
					continue
				}
				cites = append(cites, made(atoi(c[1]), atoiOr(c[2], c[1])))
				continue
			}

			// What is left carries a `#`. A malformed one still names its
			// file, so the continuations after it keep their antecedent and
			// the one problem reported is the real one.
			h := hashCite.FindStringSubmatch(tok)
			if h == nil {
				if p := citePath.FindStringSubmatch(tok); p != nil {
					antecedent[para] = sameParagraph(path.Clean(p[1]), named[para])
					named[para] = append(named[para], antecedent[para])
					pinned[para] = ""
				}
				problems = append(problems, fmt.Sprintf(
					"%s:%d: `%s` is malformed: `#` stands alone after the colon and takes no range. "+
						"Write `path:#`, or line numbers", rel, at, tok))
				continue
			}
			if h[1] != "" {
				antecedent[para] = sameParagraph(path.Clean(h[1]), named[para])
				named[para] = append(named[para], antecedent[para])
				pinned[para] = ""
			} else if antecedent[para] == "" {
				problems = append(problems, fmt.Sprintf(
					"%s:%d: `%s` continues no file citation in its paragraph; name the file it belongs to",
					rel, at, tok))
				continue
			}
			c := made(0, 0)
			c.hash = true
			if h[1] != "" {
				pinned[para] = c.pin
			}
			if p := hashRefused(c); p != "" {
				problems = append(problems, fmt.Sprintf("%s:%d: `%s` %s", rel, at, tok, p))
				continue
			}
			cites = append(cites, c)
		}
	}
	return cites, problems
}

// beforeRun is the 400 bytes of prose before a citation with the words of
// the pins bound before it in the paragraph left out. It is read for one
// anchor only, the code span that stands for a run of citations: `name`
// (`a.go:1` at `abc1234`, `:2` at `abc1234`, …) anchors each member, and a pin
// is no part of the run it is written into. Read with the pins in, every pin
// was so many more bytes between the span and the members after it, until
// the span was out of reach; and a pin written after a parenthesis, as in
// `a.go:1` (`:3`) at `abc1234`, ended the run where it stood.
//
// Nothing else is read from it. A phrase quoted before the citation, and a
// principle named there, are read in the text as written (citation.before),
// so a quotation is held to the cited lines with every word it has, a pin's
// among them. A pin that stands after the citation is not before it, whatever
// it is bound to, and is left alone: in `a.go:1` (`:3`) at `abc1234` the pin
// is the first citation's and follows the second. A pin whose words pinWords
// did not find in the text as written, as across a byte that is not valid
// UTF-8, is not left out.
func beforeRun(text string, lo, pos int, pins [][2]int) string {
	var parts []string
	n, end := 0, pos
	for i := len(pins) - 1; i >= 0 && n < 400; i-- {
		from, to := pins[i][0], pins[i][1]
		if from < lo {
			break
		}
		if to > end {
			continue
		}
		parts = append(parts, text[to:end])
		n += end - to
		end = from
	}
	if n < 400 {
		parts = append(parts, text[lo:end])
	}
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	out := strings.Join(parts, "")
	return out[max(0, len(out)-400):]
}

// boundPin says whether the scan bound the commit whose words stand at span in
// the text: whether it is among the pins recorded so far in the paragraph that
// begins at lo.
func boundPin(pins [][2]int, lo int, span [2]int) bool {
	for i := len(pins) - 1; i >= 0 && pins[i][0] >= lo; i-- {
		if pins[i] == span {
			return true
		}
	}
	return false
}

// hashRefused says why a `:#` citation is malformed, or "" if it is not. The
// form is for a record, whose lines move under it. The specification keeps its
// section and principle anchors, and code keeps its line numbers and symbols.
// A pinned citation is a claim about a commit, where nothing moves.
//
// The specification is recognised by comparing the path exactly. On a
// case-insensitive filesystem `spec/DEPMAG_SPEC.md:#` reads the specification
// and is not refused here; that is the gap `path:N` citations already have,
// where such a spelling is checked as an ordinary file. Not repaired.
func hashRefused(c citation) string {
	switch {
	case c.target == specPath:
		return "names the specification, which is cited by line and section; `:#` is only for a record"
	case path.Ext(c.target) != ".md":
		return fmt.Sprintf("names %s; `:#` is only for a record, a .md file other than the specification", c.target)
	case c.pin != "":
		return fmt.Sprintf("is pinned to %s, where lines cannot move; a pinned citation names its lines", c.pin)
	}
	return ""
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
// of it. An unterminated fence is reported. And a backticked citation of any
// file found inside a fenced block is reported: the records put none there,
// so this fires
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
			if citation1Re.MatchString(l) {
				problems = append(problems, fmt.Sprintf(
					"%s:%d: a citation sits inside the code fence opened at line %d, "+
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
// it can be shown false. spec and sections are the revision the citation is a
// claim about: for a pinned citation, the specification at its pin.
func verify(c citation, spec []string, sections []section) []string {
	var problems []string
	bad := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d: `%s`: ", c.file, c.line, c.text)+
			fmt.Sprintf(format, args...))
	}

	// The specification the citation is held to: the tip's, or the one at its
	// pin. The caller read it; this only names it, and names the cited lines
	// of a pinned one as verifyFile names a pinned file's.
	name := specPath
	span := func(from, to int) string { return fmt.Sprintf("%s:%d-%d", specPath, from, to) }
	line := func(n int) string { return fmt.Sprintf("%s:%d", specPath, n) }
	is := "is"
	if c.pin != "" {
		name += " at " + c.pin
		is = "are"
		span = func(from, to int) string { return fmt.Sprintf("lines %d-%d of %s", from, to, name) }
		line = func(n int) string { return fmt.Sprintf("line %d of %s", n, name) }
	}

	if c.from < 1 || c.to > len(spec) || c.from > c.to {
		bad("names lines %d-%d; %s has %d lines", c.from, c.to, name, len(spec))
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
		bad("names %s, which %s blank or bare code fences", span(c.from, c.to), is)
		return problems
	}

	text := normalize(strings.Join(spec[c.from-1:c.to], " "))
	anchors := anchorsFor(c, sections, spec, text)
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
			bad("quotes %q, which is not in %s: %s", a.want, span(c.from, c.to), excerpt(text))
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
			bad("is cited as %s but %s is in §%s", a.want, line(c.from), sectionOf(sections, c.from))
		case "principle":
			bad("is cited as principle %s but %s does not begin %q",
				a.want, line(c.from), a.want+".")
		}
	}
	return problems
}

// anchorsFor recovers what the record claims about the cited lines.
func anchorsFor(c citation, sections []section, spec []string, span string) []anchor {
	var out []anchor
	if q := quoteBefore.FindStringSubmatch(c.before); q != nil {
		out = append(out, anchor{"quote", q[1], strings.Contains(span, normalize(q[1]))})
	} else if q := quoteAfter.FindStringSubmatch(c.afterText()); q != nil {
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

// summary is one record's line in the report: citations per class, and how
// many problems each class has.
func summary(c checked) string {
	code := 0
	for _, f := range c.files {
		if classOf(f.target) == "code" {
			code++
		}
	}
	return fmt.Sprintf("%d spec citations, %d code, %d record; problems: %d spec, %d code, %d record, %d scan; "+
		"pins not checkable here: %d (shallow clone), %d (no repository)",
		len(c.spec), code, len(c.files)-code,
		len(c.problems["spec"]), len(c.problems["code"]), len(c.problems["record"]), len(c.problems["scan"]),
		len(c.unchecked[unreadShallow]), len(c.unchecked[unreadNoRepo]))
}

// --- file citations ---------------------------------------------------------

// sameParagraph resolves a bare basename against the paths already cited in
// its paragraph. The records write `internal/report/who_test.go:226` and then,
// a clause later, `who_test.go:216`; three packages have a who_test.go, and the
// paragraph is what says which one. The nearest earlier match wins.
func sameParagraph(written string, earlier []string) string {
	if strings.Contains(written, "/") {
		return written
	}
	for i := len(earlier) - 1; i >= 0; i-- {
		if path.Base(earlier[i]) == written {
			return earlier[i]
		}
	}
	return written
}

// tree is what a file citation is resolved against: a reader for
// repo-relative paths at the tip and at a commit, and every basename in the
// repository outside testdata/ and vendor/, which hold fixtures and copies
// whose names repeat by design.
type tree struct {
	read   func(rel string) ([]string, bool)
	readAt func(commit, rel string) ([]string, error)
	byBase map[string][]string
}

// absentCommit is what readAt returns when a pinned commit cannot be read and
// the reason is one the check cannot do anything about: a shallow clone that
// does not hold the commit; or no repository at all, such as a `git archive`
// export, where an apply is verified.
// Both are counted and reported, not failed: failing them would make the
// check red for reasons unrelated to what is being verified, and a check
// nobody can keep green is switched off. In a full clone, a commit that cannot
// be read fails, and so does any other checkout's unreadable pin, a blobless
// partial clone's among them. The full-history runs — the author's
// `make check`, the acceptance gate and CI, whose checkout fetches all of it
// — are where a pinned citation is asserted.
type absentCommit struct{ why string }

func (a absentCommit) Error() string { return a.why }

func repoTree(t *testing.T, root string) *tree {
	t.Helper()
	tr := &tree{byBase: map[string][]string{}}
	repoTreeReaders(tr, root)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return relErr(root, p, err)
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "testdata", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		tr.byBase[path.Base(rel)] = append(tr.byBase[path.Base(rel)], rel)
		return nil
	})
	if err != nil {
		t.Fatalf("walking the repository: %v", err)
	}
	return tr
}

// relErr names a walk failure by its repo-relative path. The error the walk
// hands over carries the absolute one, and no machine-local path belongs in
// output (GOVERNANCE.md, Verification).
func relErr(root, p string, err error) error {
	rel, rerr := filepath.Rel(root, p)
	if rerr != nil {
		rel = "?"
	}
	if pe, ok := err.(*fs.PathError); ok {
		err = pe.Err
	}
	return fmt.Errorf("%s: %v", filepath.ToSlash(rel), err)
}

// gitCommand is git as this project's scripts run it: launch.sh, accept.sh
// and test.sh each wrap every git call in the file, not only the ones that
// write, and so does this one. Hooks are off. The ambient GIT_DIR,
// GIT_WORK_TREE and GIT_INDEX_FILE are removed, so that `-C` or the working
// directory alone says which repository is meant. That is defence in depth,
// not a live risk: this project's tests never run in a hook context
// (GOVERNANCE.md, Verification), and no client hooks are installed. A test
// still should not inherit ambient pointers to someone else's repository,
// least of all one that writes git state, as the three-checkout test does.
func gitCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	for _, kv := range os.Environ() {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE":
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	return cmd
}

// gitSubcommand names a git invocation in a failure message. Only the
// subcommand: git's own output is not printed, and neither are the
// arguments, since both carry temporary and checkout absolute paths.
func gitSubcommand(args []string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == "-C" || args[i] == "-c" {
			i++
			continue
		}
		return args[i]
	}
	return "?"
}

// repoTreeReaders gives tr the two readers over the checkout at root: the
// working tree, and git's object store for a pinned commit.
func repoTreeReaders(tr *tree, root string) {
	cache := map[string][]string{}
	tr.read = func(rel string) ([]string, bool) {
		if l, ok := cache[rel]; ok {
			return l, true
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, false
		}
		l := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
		cache[rel] = l
		return l, true
	}
	tr.readAt = func(commit, rel string) ([]string, error) {
		// Decided by the checkout, not by asking git: git searches upward,
		// and an export unpacked inside some other repository would be
		// answered by that one.
		if _, err := os.Lstat(filepath.Join(root, ".git")); errors.Is(err, fs.ErrNotExist) {
			return nil, absentCommit{unreadNoRepo}
		}
		if gitCommand("-C", root, "cat-file", "-e", commit+"^{commit}").Run() != nil {
			// Absent is excused only where history is known to be cut
			// short. In a full clone a missing commit is a mistyped or
			// rebased-away pin, and git failing to run at all is a check
			// that cannot run: both fail rather than pass unread.
			shallow, err := gitCommand("-C", root, "rev-parse", "--is-shallow-repository").Output()
			if err == nil && strings.TrimSpace(string(shallow)) == "true" {
				return nil, absentCommit{unreadShallow}
			}
			return nil, fmt.Errorf("%s is not a commit in this repository", commit)
		}
		b, err := gitCommand("-C", root, "show", commit+":"+rel).Output()
		if err != nil {
			return nil, fmt.Errorf("%s is not in %s", rel, commit)
		}
		return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n"), nil
	}
}

// resolve finds the file a citation names. A path is read as written. A bare
// basename the paragraph did not settle (sameParagraph) is read at the root,
// and otherwise must name exactly one file in the repository: an ambiguous one
// is reported rather than guessed at, for the same reason an orphan `:N` is.
//
// A pinned citation is read at its commit. Its basename, if it is one, is
// resolved against today's tree: a file that has since moved is cited by its
// path.
func (tr *tree) resolve(c citation) (target string, lines []string, problem, unread string) {
	fail := func(format string, args ...any) (string, []string, string, string) {
		return "", nil, fmt.Sprintf("%s:%d: `%s`: ", c.file, c.line, c.text) + fmt.Sprintf(format, args...), ""
	}
	target = c.target
	if _, ok := tr.read(target); !ok {
		if strings.Contains(target, "/") && c.pin == "" {
			return fail("names %s, which is not in the repository", target)
		}
		if !strings.Contains(target, "/") {
			switch hits := tr.byBase[target]; len(hits) {
			case 0:
				return fail("names %s, which is not in the repository", target)
			case 1:
				target = hits[0]
			default:
				return fail("names %s, which is ambiguous (%s); give its path, or cite it by path "+
					"earlier in the paragraph", target, strings.Join(hits, ", "))
			}
		}
	}
	if c.pin == "" {
		l, _ := tr.read(target)
		return target, l, "", ""
	}
	l, err := tr.readAt(c.pin, target)
	if a, absent := err.(absentCommit); absent {
		if a.why != unreadShallow && a.why != unreadNoRepo {
			return fail("is pinned to %s, which cannot be read for a reason this check does not "+
				"excuse: %s", c.pin, a.why)
		}
		return "", nil, "", a.why
	}
	if err != nil {
		return fail("is pinned to %s, but %v", c.pin, err)
	}
	return target, l, "", ""
}

var (
	// A code span immediately before the citation: `vendorPresent`
	// (`internal/collect/collect.go:716`), or (`name`, `path:N`). It also
	// anchors every citation in an unbroken run after it, so a list of sites
	// is written once: `name` (`a.go:1` and `:2`, `b.go:3`).
	spanBefore = regexp.MustCompile("`([^`]{2,200})`" +
		"(?:(?:[\\s,()]*(?:and\\s+)?`[A-Za-z0-9_./-]*:(?:[0-9]+(?:[\\x{2013}\\x{2014}-][0-9]+)?|#)`(?:\\s+at\\s+`[0-9a-f]{7,40}`)?)+" +
		"[\\s,]*(?:and\\s+)?|[\\s,]*)\\(?\\s*$")
	// Or immediately after it, first in parentheses: `collect.go:215`
	// (`VendorPresent: vendorPresent(root, env.GOWORK)`).
	spanAfter = regexp.MustCompile("^\\s*\\(`([^`]{2,200})`[,)]")
	// A quote after it may open a parenthesis: `who.go:22` ("…").
	codeQuoteAfter = regexp.MustCompile(`^[\s()*,;:\x{2014}-]{0,6}["\x{201C}\x{201D}]([^"\x{201C}\x{201D}]{4,400})["\x{201C}\x{201D}]`)
	// A quote before it, but not one that closes another citation's
	// parenthesis: in `a.go:1` ("…"), `b.go:2`, the quote is a.go's.
	codeQuoteBefore = regexp.MustCompile(`["\x{201C}\x{201D}]([^"\x{201C}\x{201D}]{4,400})["\x{201C}\x{201D}][\s'*\x{2014},;:.\x{2013}-]*\(?\s*$`)
	// The words of a pin in the text as written, where a line break may stand
	// for the space pinAfter sees, after the code span in parentheses that may
	// come first: see beforeRun.
	pinWords = regexp.MustCompile("^(?:\\s*\\(`[^`]+`\\))?(\\s*at\\s+`[0-9a-f]{7,40}`)")
	// An "at `abc1234`" opening the prose after a citation, or following the
	// parenthesis that closes around it: see pastPin.
	pinGap = regexp.MustCompile("^(\\)?)\\s*at\\s+`[0-9a-f]{7,40}`")
	// `path:N` at `abc1234`, or `path:N` (`symbol`) at `abc1234`: a claim
	// about the file as it stood at that
	// commit, which a record makes when it describes code that has since
	// changed. A bare `:N` with no pin of its own takes the pin of the file
	// citation it continues.
	pinAfter = regexp.MustCompile("^(?:\\s*\\(`[^`]{2,200}`\\))?\\s*at `([0-9a-f]{7,40})`")
	goConcat = regexp.MustCompile(`"\s*\+\s*"`)
	// A span that is itself a citation or a commit is not a claim about the
	// cited line.
	notAnAnchor = regexp.MustCompile(`^(?:[0-9a-f]{7,40}|[A-Za-z0-9_./-]*:(?:[0-9]+(?:[\x{2013}\x{2014}-][0-9]+)?|#))$`)
)

// verifyFile checks one citation of a repository file other than the
// specification. There is no section to name in a Go file, so the anchors are
// what the record quotes: a phrase in double quotes, or the code span it
// attaches the citation to, which for a Go file is nearly always the symbol.
// A citation with neither fails, exactly as an unanchored specification
// citation does.
func verifyFile(c citation, lines []string) []string {
	var problems []string
	bad := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d: `%s`: ", c.file, c.line, c.text)+
			fmt.Sprintf(format, args...))
	}
	name := c.target
	if c.pin != "" {
		name += " at " + c.pin
	}
	if c.from < 1 || c.to > len(lines) || c.from > c.to {
		bad("names lines %d-%d; %s has %d lines", c.from, c.to, name, len(lines))
		return problems
	}
	empty := true
	for _, l := range lines[c.from-1 : c.to] {
		t := strings.TrimSpace(l)
		if t != "" && t != "}" && t != ")" && t != "//" &&
			!strings.HasPrefix(t, "```") && !strings.HasPrefix(t, "~~~") {
			empty = false
			break
		}
	}
	if empty {
		bad("names lines %d-%d of %s, which are blank, a lone brace or bare code fences", c.from, c.to, name)
		return problems
	}

	// A Go comment wraps with `//` at the start of each line, and a phrase
	// quoted from it runs across that marker.
	var text []string
	for _, l := range lines[c.from-1 : c.to] {
		text = append(text, strings.TrimPrefix(strings.TrimSpace(l), "//"))
	}
	// And a string the source breaks across lines, "…is not about "+ "it.",
	// is quoted in a record as the one sentence it prints.
	span := normalize(goConcat.ReplaceAllString(strings.Join(text, " "), ""))
	anchors := fileAnchorsFor(c, span)
	if len(anchors) == 0 {
		bad("is unanchored: nothing beside it quotes the cited lines or names a symbol on them. " +
			"Quote the phrase it stands for, or put the symbol in a code span before it")
		return problems
	}
	for _, a := range anchors {
		if !a.ok {
			bad("is tied to %q, which is not in lines %d-%d of %s: %s", a.want, c.from, c.to, name, excerpt(span))
		}
	}
	return problems
}

// verifyAnchored checks a `:#` citation. It names no line, so the anchors
// beside it are the whole claim, and each must occur in the cited file exactly
// once: that is what stands in for the line number. None is a false citation.
// More than one is an anchor too short to say which place is meant, and every
// line it occurs on is listed, so the author can lengthen it.
//
// When the cited file is the citing one, an anchor's occurrences inside the
// citing paragraph are not counted: what is written beside a citation is its
// quotation of the target, not an instance of it. The paragraph is the one
// scan read, fences blanked, not one recomputed here from the file's lines.
// The text either side of it is searched as two segments, so the cut cannot
// join the two into a match.
//
// That exclusion has a consequence the owner's ruling accepts: two paragraphs
// of one record that quote the same phrase with `:#`, the phrase appearing
// nowhere else, each count the other's quotation as the one occurrence, and
// both pass. Not repaired.
//
// A `:#` takes exactly one anchor. Two anchors each found once could be two
// places, where `path:N` holds every anchor inside its one span; a claim that
// needs two is written `path:N`.
func verifyAnchored(c citation, lines []string) []string {
	var problems []string
	bad := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d: `%s`: ", c.file, c.line, c.text)+
			fmt.Sprintf(format, args...))
	}
	segments := [][2]int{{0, len(lines)}} // 0-based, half-open
	where := ""
	if c.target == c.file {
		segments = [][2]int{{0, c.paraFrom - 1}, {c.paraTo, len(lines)}}
		where = " outside the paragraph citing it"
	}
	// The anchors are recovered as verifyFile recovers them. What they are
	// sought in is the whole file, so the span-relative ok is not used.
	anchors := fileAnchorsFor(c, "")
	if len(anchors) == 0 {
		bad("is unanchored: nothing beside it quotes %s or puts a phrase from it in a code span. "+
			"Quote the phrase it stands for, or put it in a code span before it", c.target)
		return problems
	}
	if len(anchors) > 1 {
		var found []string
		for _, a := range anchors {
			found = append(found, fmt.Sprintf("%q", a.want))
		}
		bad("carries %d anchors, %s, and a `:#` names one place by one anchor. Leave one, "+
			"or write `path:N` so that every anchor is held to the same lines", len(anchors),
			strings.Join(found, " and "))
		return problems
	}
	for _, a := range anchors {
		var at []string
		for _, s := range segments {
			for _, n := range occurrences(lines, s[0], s[1], a.want) {
				at = append(at, strconv.Itoa(n))
			}
		}
		switch len(at) {
		case 0:
			bad("is tied to %q, which is not in %s%s", a.want, c.target, where)
		case 1:
		default:
			bad("is tied to %q, which occurs %d times in %s%s, at lines %s; lengthen it until "+
				"it names one place", a.want, len(at), c.target, where, strings.Join(at, ", "))
		}
	}
	return problems
}

// occurrences gives the 1-based line on which each occurrence of want begins
// in lines[lo:hi], normalized as a whole so that a phrase wrapping across
// lines is found. Overlapping occurrences count: each is a place the anchor
// could mean.
func occurrences(lines []string, lo, hi int, want string) []int {
	w := normalize(want)
	if w == "" || lo >= hi {
		return nil
	}
	var b strings.Builder
	var starts, lineOf []int
	for i := lo; i < hi; i++ {
		// Normalizing each line and joining them with one space is the same
		// as normalizing the joined lines: across a line break, normalize
		// only collapses whitespace.
		n := normalize(lines[i])
		if n == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		starts, lineOf = append(starts, b.Len()), append(lineOf, i+1)
		b.WriteString(n)
	}
	text := b.String()
	var out []int
	for i := 0; i <= len(text); {
		j := strings.Index(text[i:], w)
		if j < 0 {
			break
		}
		k := sort.Search(len(starts), func(k int) bool { return starts[k] > i+j }) - 1
		out = append(out, lineOf[k])
		i += j + 1
	}
	return out
}

// The quote after the citation is read first, and a quote before it only
// when no parenthesis closes between them. Code citations are listed as
// `a.go:1` ("…"); `b.go:2` ("…"), and there the quote before the second
// citation belongs to the first.
func fileAnchorsFor(c citation, span string) []anchor {
	var out []anchor
	after := c.afterText()
	if q := codeQuoteAfter.FindStringSubmatch(after); q != nil {
		out = append(out, anchor{"quote", q[1], strings.Contains(span, normalize(q[1]))})
	} else if q := codeQuoteBefore.FindStringSubmatch(c.before); q != nil {
		out = append(out, anchor{"quote", q[1], strings.Contains(span, normalize(q[1]))})
	}
	for _, m := range []*regexp.Regexp{spanBefore, spanAfter} {
		// The span before it is sought with the pins before it left out. A
		// citation built without a scan has no such text and none to leave
		// out.
		src := c.run
		if src == "" {
			src = c.before
		}
		if m == spanAfter {
			src = after
		}
		s := m.FindStringSubmatch(src)
		if s == nil || notAnAnchor.MatchString(s[1]) {
			continue
		}
		out = append(out, anchor{"symbol", s[1], containsSymbol(span, s[1])})
	}
	return out
}

// pastPin is the prose after a citation with the commit opening it taken out:
// an "at `abc1234`" directly after the citation, or after the parenthesis
// closing around it. scanLines applies it only where the scan bound that
// commit, so that naming a commit as a pin changes which revision a citation
// is held to and nothing about what it is held to: `spec/…:N` at `abc1234`,
// "…" keeps its quote, as `spec/…:N`, "…" has it, and in `a.go:1` (`:3`) at
// `abc1234`, "…" the quote is the second citation's with the commit named and
// without. A commit the scan did not bind is not a pin, and the prose after a
// citation is read with it in place.
func pastPin(after string) string { return pinGap.ReplaceAllString(after, "$1") }

// afterText is the prose after a citation as its anchors read it: past a
// commit opening it that the scan bound (citation.next). A citation made
// without a scan has no such text and is read as written; so is one whose
// prose after it was the bound commit alone, which leaves no anchor either way.
func (c citation) afterText() string {
	if c.next != "" {
		return c.next
	}
	return c.after
}

// containsSymbol is plain containment. An earlier form accepted `reach.Who`
// by its last element, and measured on review that let `§4.8` pass on any line
// holding an 8; `README.md` has the same shape as `reach.Who`, so no rule
// on the span's spelling separates them. A record names the symbol as the
// line spells it.
func containsSymbol(span, sym string) bool {
	return strings.Contains(span, normalize(sym))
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
	lo, hi := paragraphLines(lines, line)
	return strings.Join(lines[lo:hi+1], " ")
}

// paragraphLines gives the 0-based first and last line of the paragraph
// holding the 1-based line.
func paragraphLines(lines []string, line int) (int, int) {
	lo := line - 1
	for lo > 0 && strings.TrimSpace(lines[lo-1]) != "" {
		lo--
	}
	hi := line - 1
	for hi+1 < len(lines) && strings.TrimSpace(lines[hi+1]) != "" {
		hi++
	}
	return lo, hi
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
			return relErr(root, path, err)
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
		if c.target == specPath {
			got = append(got, c.from)
		}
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

	// Code citations are enforced too, so a fence that swallows one is the
	// same silent loss. Measured on review: before this, only specification
	// citations were looked for here.
	t.Run("a code citation inside a fence is reported", func(t *testing.T) {
		_, problems := scanLines("record.md", []string{
			"```", "`vendorPresent` (`p.go:2`).", "```",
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
	tr := repoTree(t, root)
	for _, rel := range enforced {
		got := collectProblems(rel, readLines(t, root, rel), spec, sections, tr)
		if len(got.spec) == 0 {
			t.Errorf("%s yields no specification citations; the scan no longer reaches it", rel)
		}
		if len(got.files) == 0 {
			t.Errorf("%s yields no file citations; the scan no longer reaches them", rel)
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

	got := collectProblems("record.md", []string{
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
		"`vendorPresent` (`p.go:1`), `vendorPresent` (`p.go:2`), `p.go:1`, `p.go:9`.",
		"",
		"`vendorPresent` (`who_test.go:1`), `vendorPresent` (`absent/p.go:1`).",
		"",
		"```",
		"§4 at `spec/depmag_spec.md:3`",
		"```",
	}, spec, sections, memTree(map[string][]string{
		"p.go":          {"func vendorPresent() bool {", "}"},
		"a/who_test.go": {"x"},
		"b/who_test.go": {"x"},
	}))
	problems := got.all()

	if len(got.spec) == 0 {
		t.Fatal("no citations resolved; the scan is not reaching this record at all")
	}
	for _, want := range []string{
		"which is not in",            // quoted phrase absent from the cited lines
		"is in §5",                   // drifted across a section boundary
		"has 7 lines",                // ran off the end
		"blank or bare code fences",  // landed on nothing
		"continues no file citation", // orphan continuation
		"sits inside the code fence", // swallowed by a fence
		"lone brace",                 // code citation landed on nothing
		"is unanchored: nothing",     // code citation with nothing checkable
		"has 2 lines",                // code citation ran off the end
		"is ambiguous",               // basename naming several files
		"not in the repository",      // file that is not there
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

	// `:#` names no line, so its anchor is the whole claim and must occur in
	// the cited record exactly once. Each record here goes through
	// collectProblems on its own, so a case cannot pass on another's problem.
	selfOnce := []string{"Here the record states a unique sentence.", "",
		`It said "a unique sentence" (` + "`record.md:#`)."}
	selfOnly := []string{"Nothing here.", "", `It said "never said elsewhere" (` + "`record.md:#`)."}
	// Joined across the cut, the text either side would read "alpha beta".
	selfCut := []string{"It ends with alpha", "", `"alpha beta" (` + "`record.md:#`).", "", "beta starts here."}
	for _, tc := range []struct {
		name   string
		record []string
		files  int      // file citations scanned
		want   []string // every one must appear in a single problem; none means no problem
	}{
		{"anchor absent", []string{"`missing words` (`docs/r.md:#`)."}, 1,
			[]string{`"missing words", which is not in docs/r.md`}},
		{"anchor twice, both lines listed", []string{`"twice phrase" (` + "`docs/r.md:#`)."}, 1,
			[]string{"occurs 2 times", "at lines 3, 5"}},
		{"anchor once", []string{`"The anchor sits here once" (` + "`docs/r.md:#`)."}, 1, nil},
		{"continuation resolves to its antecedent",
			[]string{"`intro line` (`docs/r.md:#`), and `filler` (`:#`)."}, 2, nil},
		{"range after #", []string{"`filler` (`docs/r.md:#–5`)."}, 0, []string{"malformed"}},
		{"# where a line number is expected", []string{"`filler` (`docs/r.md:4–#`)."}, 0, []string{"malformed"}},
		{"bare # with a range", []string{"`intro line` (`docs/r.md:1`) and `filler` (`:#-4`)."}, 1,
			[]string{"malformed"}},
		{"pinned", []string{"`intro line` (`docs/r.md:#` at `abc1234`)."}, 0, []string{"is pinned to abc1234"}},
		{"pinned antecedent", []string{"`intro line` (`docs/r.md:1` at `abc1234`), `filler` (`:#`)."}, 1,
			[]string{"is pinned to abc1234"}},
		{"specification", []string{"§4 at `spec/depmag_spec.md:#`."}, 0, []string{"names the specification"}},
		{"specification by basename", []string{"`Uncertainty` (`depmag_spec.md:#`)."}, 1,
			[]string{"names the specification"}},
		{"code", []string{"`vendorPresent` (`p.go:#`)."}, 0, []string{"only for a record"}},
		{"self-citation, once outside its paragraph", selfOnce, 1, nil},
		{"self-citation, only inside its paragraph", selfOnly, 1,
			[]string{`"never said elsewhere", which is not in record.md outside the paragraph citing it`}},
		{"self-citation, no match across the cut", selfCut, 1, []string{"which is not in record.md"}},
		{"unanchored", []string{"See `docs/r.md:#` for it."}, 1, []string{"is unanchored"}},
		{"two anchors, each found once", []string{"`intro line` (`docs/r.md:#`, \"The anchor sits here once\")."}, 1,
			[]string{"carries 2 anchors", `"intro line"`, `"The anchor sits here once"`}},
		{"anchor wrapping across two lines", []string{`"wraps across two lines" (` + "`docs/r.md:#`)."}, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := collectProblems("record.md", tc.record, spec, sections, memTree(map[string][]string{
				"docs/r.md": {"intro line", "The anchor sits here once.", "twice phrase", "filler", "twice phrase",
					"a phrase that wraps", "across two lines here"},
				"abc1234:docs/r.md":   {"intro line"},
				"p.go":                {"func vendorPresent() bool {"},
				"spec/depmag_spec.md": spec,
				"record.md":           tc.record,
			}))
			p := got.all()
			if len(got.files) != tc.files {
				t.Errorf("file citations = %d, want %d", len(got.files), tc.files)
			}
			if len(tc.want) == 0 {
				if len(p) != 0 {
					t.Errorf("a true `:#` citation failed: %v", p)
				}
				return
			}
			if len(p) != 1 {
				t.Fatalf("problems = %v, want exactly one", p)
			}
			for _, w := range tc.want {
				if !strings.Contains(p[0], w) {
					t.Errorf("problem %q does not mention %q", p[0], w)
				}
			}
		})
	}
}

// An empty `enforced` disables the check and every other test here still
// passes, so the set itself is asserted. What it guards is that a record
// never LEAVES the set silently. It also fails when a record is added, and
// that is a checkpoint, not an obstacle: adding one means adding it here too,
// in a change a reviewer sees. It does not, and is not meant to, stop a
// record being added.
func TestTheEnforcedSetIsWhatItClaims(t *testing.T) {
	want := map[string]bool{
		"docs/implementation/DEFECTS.md":             true,
		"docs/decisions/PENDING-DECISIONS.md":        true,
		"docs/implementation/MATRIX-READINGS.md":     true,
		"docs/implementation/CORPUS-REGISTRATION.md": true,
		"docs/implementation/CORPUS-RESULTS.md":      true,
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

// A bare basename names the file the paragraph already cited by path; failing
// that, the one file in the repository with that name. Three packages have a
// who_test.go, so without the paragraph there is nothing to choose by, and
// that is reported rather than guessed at.
func TestBareBasenamesResolveByParagraphThenByRepository(t *testing.T) {
	src := []string{"func TestA(t *testing.T) {", "}"}
	tr := memTree(map[string][]string{
		"internal/report/who_test.go":  src,
		"internal/collect/who_test.go": src,
		"cmd/depmag/main.go":           src,
	})
	cites, problems := scanLines("record.md", []string{
		"`TestA` (`internal/report/who_test.go:1`) and `TestA` (`who_test.go:1`).",
		"",
		"`TestA` (`main.go:1`).",
		"",
		"`TestA` (`who_test.go:1`).",
		"",
		"`TestA` (`gone.go:1`).",
	})
	if len(problems) != 0 {
		t.Fatalf("scan problems: %v", problems)
	}
	var got []string
	for _, c := range cites {
		target, _, problem, _ := tr.resolve(c)
		got = append(got, target+"|"+problem)
	}
	for i, want := range []string{
		"internal/report/who_test.go|",
		"internal/report/who_test.go|",
		"cmd/depmag/main.go|",
		"|ambiguous",
		"|not in the repository",
	} {
		if i >= len(got) {
			t.Fatalf("resolved %d citations, want 5", len(got))
		}
		w := strings.Split(want, "|")
		g := strings.SplitN(got[i], "|", 2)
		if g[0] != w[0] || !strings.Contains(g[1], w[1]) || (w[1] == "" && g[1] != "") {
			t.Errorf("citation %d resolved to %q, want %q", i, got[i], want)
		}
	}
}

// A code citation is held to what it quotes or the symbol it names, and fails
// with neither, as a specification citation fails with no anchor.
func TestDriftedCodeCitationsFail(t *testing.T) {
	src := []string{
		"package p",                      // 1
		"",                               // 2
		"// vendorPresent mirrors it.",   // 3
		"func vendorPresent() bool {",    // 4
		"\treturn true",                  // 5
		"}",                              // 6
		"func (r *Reach) Who() error {",  // 7
		`	fmt.Println("Not a question")`, // 8
		"	x := 8 // md",                  // 9
	}
	cases := []struct {
		name string
		c    citation
		want string
	}{
		{"symbol drifted off its line", citation{from: 6, to: 6, before: "`vendorPresent` ("}, "lone brace"},
		{"symbol no longer on the cited line", citation{from: 5, to: 5, before: "`vendorPresent` ("}, "is tied to"},
		{"code span after it no longer on the line", citation{from: 5, to: 5, after: " (`vendorPresent()`)"}, "is tied to"},
		{"quote no longer on the line", citation{from: 5, to: 5, before: `"Not a question" (`}, "is tied to"},
		{"ran off the end", citation{from: 99, to: 99, before: "`vendorPresent` ("}, "has 9 lines"},
		{"a line and nothing checkable", citation{from: 4, to: 4}, "unanchored"},
		{"a citation or a commit in the span is not an anchor", citation{from: 4, to: 4, before: "`a3ef2d5` ("}, "unanchored"},
		{"a section number is not a qualified name", citation{from: 9, to: 9, before: "`§4.8` ("}, "is tied to"},
		{"a file name is not a qualified name", citation{from: 9, to: 9, before: "`README.md` ("}, "is tied to"},
		{"a qualified name is not read by its last element", citation{from: 7, to: 7, before: "`reach.Who` ("}, "is tied to"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.c.target = "p.go"
			problems := verifyFile(tc.c, src)
			if len(problems) == 0 || !strings.Contains(problems[0], tc.want) {
				t.Errorf("verifyFile said %v, want a failure mentioning %q", problems, tc.want)
			}
		})
	}
	for _, c := range []citation{
		{from: 4, to: 4, before: "`vendorPresent` ("},
		{from: 4, to: 4, before: "(`vendorPresent`, "},
		{from: 3, to: 4, after: " (`func vendorPresent() bool`)"},
		{from: 8, to: 8, before: `"Not a question" (`},
	} {
		c.target = "p.go"
		if problems := verifyFile(c, src); len(problems) != 0 {
			t.Errorf("verifyFile rejected a true citation %+v: %v", c, problems)
		}
	}
}

// The anchor shapes the records use, each of which a narrower reading got
// wrong while the backlog was repaired: an anchor read across a paragraph
// break, a quote read from the previous citation's parenthesis, a sentence
// the source splits into concatenated strings, a comment phrase that wraps
// across `//`, and one anchor standing for a run of citations.
func TestCodeAnchorShapes(t *testing.T) {
	tr := memTree(map[string][]string{
		"a.go": {
			`	fmt.Println("This subject is not about "+`, // 1
			`		"it.")`,                          // 2
			"	// The condition mirrors the Go",  // 3
			"	// command rather than guessing.", // 4
			"	x := errb.Len() != 0",             // 5
			"	y := errb.Len() != 0",             // 6
			"	other()",                          // 7
		},
	})
	check := func(record ...string) []string {
		return collectProblems("record.md", record, nil, nil, tr).all()
	}
	for name, record := range map[string][]string{
		"concatenated string":    {`It prints "This subject is not about it." (` + "`a.go:1–2`)."},
		"wrapped comment":        {`It "mirrors the Go command rather than guessing" (` + "`a.go:3–4`)."},
		"run of citations":       {"`errb.Len() != 0` (`a.go:5` and `:6`)."},
		"quote after, in parens": {"`a.go:1–2` (\"This subject is not about it\"), then more."},
	} {
		if p := check(record...); len(p) != 0 {
			t.Errorf("%s: a true citation failed: %v", name, p)
		}
	}
	for name, c := range map[string]struct {
		record []string
		want   string
	}{
		"run with one false member":      {[]string{"`errb.Len() != 0` (`a.go:5` and `:7`)."}, "is tied to"},
		"anchor above a paragraph break": {[]string{"`errb.Len() != 0`", "", "`a.go:7`."}, "unanchored"},
		"quote closing another citation": {[]string{
			"`a.go:1–2` (\"This subject is not about it\"); `a.go:7`."}, "unanchored"},
		"and without a run": {[]string{"`errb.Len() != 0`, and `a.go:7`."}, "unanchored"},
	} {
		p := check(c.record...)
		if len(p) != 1 || !strings.Contains(p[0], c.want) {
			t.Errorf("%s: problems = %v, want one mentioning %q", name, p, c.want)
		}
	}
}

// A citation pinned to a commit is read at that commit, and so is a bare `:N`
// continuing it that has no pin of its own. A commit the reader reports
// unreadable for one of the two excused reasons is counted, not failed; any
// other reason fails. Which commits those are is
// TestPinnedCitationsInEachKindOfCheckout's.
func TestPinnedCitationsAreReadAtTheirCommit(t *testing.T) {
	then := []string{"func old() {", "}", "func older() {"}
	tr := memTree(map[string][]string{
		"p.go":                 {"func now() {"},
		"abc1234:p.go":         then,
		"abc1234:old/moved.go": then,
	})
	got := collectProblems("record.md", []string{
		"`old` (`p.go:1` at `abc1234`), and `older` (`:3`).",
		"",
		"`old` (`old/moved.go:1` at `abc1234`).",
		"",
		"`now` (`p.go:1`).",
		"",
		"`old` (`p.go:1` at `0000000`).",
		"",
		"`now` (`p.go:1` at `abc1234`).",
		"",
		"`old` (`p.go:1` at `1111111`).",
		"",
		"`old` (`p.go:1` at `2222222`).",
	}, nil, nil, tr)
	if n := len(got.files); n != 8 {
		t.Fatalf("file citations = %d, want 8", n)
	}
	if u := got.unchecked[unreadShallow]; len(got.unchecked) != 1 || len(u) != 1 || !strings.Contains(u[0], "0000000") {
		t.Errorf("unchecked = %v, want the one pinned to an absent commit", got.unchecked)
	}
	// A reason resolve does not know is a failure, not a third excuse.
	p := got.all()
	if len(p) != 3 || !strings.Contains(p[0], "record.md:9") || !strings.Contains(p[0], "at abc1234") ||
		!strings.Contains(p[1], "record.md:11") || !strings.Contains(p[1], "does not excuse") ||
		!strings.Contains(p[2], "record.md:13") || !strings.Contains(p[2], "does not excuse") {
		t.Errorf("problems = %v, want the false claim about abc1234 on line 9 and the two "+
			"unexcused unreadable pins on lines 11 and 13", p)
	}
}

// The git plumbing behind pins, on the one commit every clone has. A readAt
// that fails for any reason other than an absent commit fails every pinned
// citation; one that reports every commit absent passes them all unread.
func TestReadAtReadsTheRepository(t *testing.T) {
	root := repoRoot(t)
	tr := repoTree(t, root)
	// Decided as readAt decides it, by the checkout: asking git would find
	// an enclosing repository around an export and run this test there.
	if _, err := os.Lstat(filepath.Join(root, ".git")); errors.Is(err, fs.ErrNotExist) {
		t.Skip("this checkout is not a repository")
	}
	head, err := gitCommand("-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("a checkout with .git where git cannot name HEAD: %v", err)
	}
	l, err := tr.readAt(strings.TrimSpace(string(head)), "go.mod")
	if err != nil || len(l) == 0 || !strings.HasPrefix(l[0], "module ") {
		t.Errorf("readAt(HEAD, go.mod) = %.1q, %v", l, err)
	}
	// A path the commit does not have is a false pin, never an absent one.
	if _, err := tr.readAt(strings.TrimSpace(string(head)), "no/such/file.go"); err == nil {
		t.Error("readAt accepted a path that is not in the commit")
	} else if _, absent := err.(absentCommit); absent {
		t.Errorf("readAt of a missing path said absentCommit; it must fail")
	}
	// In a repository, a missing commit is excused only in a shallow clone.
	// The no-repository case is TestPinnedCitationsInEachKindOfCheckout's.
	// Measured on
	// review: before this, any failure of the lookup was excused, so a
	// mistyped pin on a false line passed a full-history `make check`.
	out, _ := gitCommand("-C", root, "rev-parse", "--is-shallow-repository").Output()
	shallow := strings.TrimSpace(string(out)) == "true"
	_, err = tr.readAt("0000000000000000000000000000000000000000", "go.mod")
	_, absent := err.(absentCommit)
	switch {
	case err == nil:
		t.Error("readAt accepted a commit that does not exist")
	case absent != shallow:
		t.Errorf("readAt of a missing commit said %v in a clone with shallow=%v", err, shallow)
	}

	// And the shallow side, on a depth-1 clone of this repository: a commit
	// the clone lacks is excused there, rather than failed.
	dir := t.TempDir()
	if gitCommand("clone", "-q", "--depth", "1", "file://"+root, dir).Run() != nil {
		t.Skip("cannot make a shallow clone here")
	}
	thin := &tree{}
	repoTreeReaders(thin, dir)
	if _, err := thin.readAt("0000000000000000000000000000000000000000", "go.mod"); err == nil {
		t.Error("shallow readAt accepted a commit that does not exist")
	} else if _, absent := err.(absentCommit); !absent {
		t.Errorf("shallow readAt of a missing commit said %v, want absentCommit", err)
	}
}

// A pinned citation is asserted in a full clone, and counted as unchecked,
// by reason, in the two checkouts that cannot read it: a shallow clone that
// lacks the commit and a checkout with no .git, such as a `git archive`
// export (where an apply is verified).
// Measured before the export case was split out: an export reported every
// pin in the enforced records as a false citation, while a shallow clone
// counted the same pins as unchecked and passed.
//
// All three are built from HEAD and put through the path the real run takes.
// The assertions are identities, not counts: a count of today's pins breaks
// the first time a record gains one.
//   - every checkout reports the same problems as the full clone;
//   - the full clone leaves nothing unread;
//   - the shallow clone leaves every pin unread, as a shallow clone. The
//     one built here is a default clone at depth 1, of one branch, and holds
//     the commit at HEAD alone, which no record can pin: it is the commit
//     that contains the record;
//   - the export leaves every pin unread, as no repository;
//   - a pin to a commit that does not exist fails in the full clone, and is
//     counted, with the checkout's reason, in the other two.
func TestPinnedCitationsInEachKindOfCheckout(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Lstat(filepath.Join(root, ".git")); errors.Is(err, fs.ErrNotExist) {
		t.Skip("this checkout is not a repository, so it cannot make the other two")
	}
	if out, _ := gitCommand("-C", root, "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(out)) == "true" {
		t.Skip("this checkout is shallow, so it cannot make a full clone")
	}
	base := t.TempDir()
	// The export is unpacked inside a repository of its own, as it would be
	// under any checkout: a probe that asked git whether it is in one would be
	// answered by the enclosing repository, and must not be.
	outer := filepath.Join(base, "outer")
	full, shallow, export := filepath.Join(base, "full"), filepath.Join(base, "shallow"), filepath.Join(outer, "export")
	for _, args := range [][]string{
		{"clone", "-q", "file://" + root, full},
		{"clone", "-q", "--depth", "1", "file://" + root, shallow},
		{"init", "-q", outer},
		// With a commit, so that a probe asking for HEAD is answered by it
		// too. Measured on review: with an unborn HEAD, `git rev-parse HEAD`
		// — this file's probe before — failed there and passed every test.
		{"-C", outer, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false",
			"commit", "-q", "--allow-empty", "-m", "outer"},
	} {
		if err := gitCommand(args...).Run(); err != nil {
			t.Fatalf("git %s: %v", gitSubcommand(args), err)
		}
	}
	if err := os.Mkdir(export, 0o755); err != nil {
		t.Fatal(relErr(base, export, err))
	}
	archive := gitCommand("-C", root, "archive", "--format=tar", "HEAD")
	untar := exec.Command("tar", "-x", "-C", export)
	pipe, err := archive.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	untar.Stdin = pipe
	if err := untar.Start(); err != nil {
		t.Fatal(err)
	}
	if err := archive.Run(); err != nil {
		t.Fatalf("git archive: %v", err)
	}
	if err := untar.Wait(); err != nil {
		t.Fatalf("tar: %v", err)
	}

	// Pins and unread pins are compared as sets of `file:line: token`, not
	// counted: the identity is that the unread ones ARE the pinned ones.
	type result struct {
		problems []string
		pins     []string
		unread   map[string][]string
		noCommit checked // a record whose one pin names no commit
	}
	run := func(dir string) result {
		spec := readLines(t, dir, specPath)
		sections := sectionIndex(spec)
		tr := repoTree(t, dir)
		r := result{unread: map[string][]string{}}
		for _, rel := range enforced {
			got := collectProblems(rel, readLines(t, dir, rel), spec, sections, tr)
			r.problems = append(r.problems, got.all()...)
			// The specification's pins with the rest: they are read, and go
			// unread, on the same terms.
			for _, cs := range [][]citation{got.spec, got.files} {
				for _, c := range cs {
					if c.pin != "" {
						r.pins = append(r.pins, fmt.Sprintf("%s:%d: `%s`", c.file, c.line, c.text))
					}
				}
			}
			for why, u := range got.unchecked {
				for _, m := range u {
					r.unread[why] = append(r.unread[why], strings.SplitN(m, " is pinned", 2)[0])
				}
			}
		}
		sort.Strings(r.problems)
		sort.Strings(r.pins)
		for why := range r.unread {
			sort.Strings(r.unread[why])
		}
		r.noCommit = collectProblems("record.md", []string{
			"`module` (`go.mod:1` at `0000000000000000000000000000000000000000`).",
		}, spec, sections, tr)
		return r
	}
	f, sh, ex := run(full), run(shallow), run(export)

	if len(f.pins) == 0 {
		t.Fatal("the enforced records carry no pinned citation, so nothing here is exercised")
	}
	for name, r := range map[string]result{"shallow": sh, "export": ex} {
		if strings.Join(r.problems, "\n") != strings.Join(f.problems, "\n") {
			t.Errorf("%s reports problems the full clone does not, or misses some:\n%s\nfull clone:\n%s",
				name, strings.Join(r.problems, "\n"), strings.Join(f.problems, "\n"))
		}
		if strings.Join(r.pins, "\n") != strings.Join(f.pins, "\n") {
			t.Errorf("%s scanned pins %v, the full clone %v", name, r.pins, f.pins)
		}
	}
	// The whole map, not the two known keys: an unread pin under any other
	// reason is one no summary line would show.
	for name, c := range map[string]struct {
		r    result
		want map[string][]string
	}{
		"full clone": {f, map[string][]string{}},
		"shallow":    {sh, map[string][]string{unreadShallow: f.pins}},
		"export":     {ex, map[string][]string{unreadNoRepo: f.pins}},
	} {
		if !reflect.DeepEqual(c.r.unread, c.want) {
			t.Errorf("%s: unread pins %v, want %v", name, c.r.unread, c.want)
		}
	}

	if p := f.noCommit.all(); len(p) != 1 || len(f.noCommit.unchecked) != 0 ||
		!strings.Contains(p[0], "is not a commit in this repository") {
		t.Errorf("full clone: a pin to no commit gave problems %v, want it failed", p)
	}
	for name, c := range map[string]struct {
		r   result
		why string
	}{"shallow": {sh, unreadShallow}, "export": {ex, unreadNoRepo}} {
		if p := c.r.noCommit.all(); len(p) != 0 || len(c.r.noCommit.unchecked) != 1 ||
			len(c.r.noCommit.unchecked[c.why]) != 1 {
			t.Errorf("%s: a pin to no commit gave problems %v, unchecked %v; want it counted as %q",
				name, p, c.r.noCommit.unchecked, c.why)
		}
	}
}

// memTree is a repository of the given files, for tests that must not depend
// on the real one.
func memTree(files map[string][]string) *tree {
	tr := &tree{byBase: map[string][]string{}}
	tr.read = func(rel string) ([]string, bool) { l, ok := files[rel]; return l, ok }
	tr.readAt = func(commit, rel string) ([]string, error) {
		switch commit {
		case "0000000":
			return nil, absentCommit{unreadShallow}
		case "1111111":
			return nil, absentCommit{"partial clone"}
		case "2222222":
			return nil, absentCommit{"offline"}
		}
		if l, ok := files[commit+":"+rel]; ok {
			return l, nil
		}
		return nil, fmt.Errorf("%s is not in %s", rel, commit)
	}
	for rel := range files {
		if strings.Contains(rel, ":") {
			continue
		}
		tr.byBase[path.Base(rel)] = append(tr.byBase[path.Base(rel)], rel)
	}
	for _, v := range tr.byBase {
		sort.Strings(v)
	}
	return tr
}
