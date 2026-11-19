package docs

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// A pin says which revision a citation is held to. It is not part of what the
// citation is held to: the quote, code span, section or principle beside it is
// the same claim with the commit named and without. So the anchors recovered
// for a citation must be the anchors recovered for it in the same record with
// its pins taken out.
//
// This is that invariant, stated over what is extracted and not over what is
// then found true or false: the pin still chooses the text the anchors are
// checked against, and a record with its pins removed is checked against the
// tip, so the two verdicts differ by design.
//
// It is held on shapes in which a pin did take an anchor away, or added one,
// and on every citation of every record under docs/. The pins are found and
// removed here by this file's own loop and pattern, written from the
// scanner's rule and not calling the checker's bookkeeping.
//
// Some records are outside what it can say, and none of them is under docs/.
// A record that quotes words which themselves carry a pin: the pin is part
// of the quotation, taking it out changes the words quoted, and the sweep
// would report that record (TestAQuotedPinIsPartOfTheQuote holds what the
// checker does with it). A record with a second commit near a pin, which the
// scan does not bind until the pin is taken out: `a.go:1` at `abc1234` at
// `def5678`, or `a.go:1` at `abc1234` (`:3`) at `def5678`. A pin after a
// token that is not a citation, an orphan `:N` or a malformed `#`: this file
// takes it out, and the scanner never bound it. A pin with a byte that is not
// valid UTF-8 among its words, which stops the test. A citation token that
// opens on the closing backtick of a pin, which taking the pin out deletes:
// the test reports that the scans differ in length. And a record with a
// pinned `:#`, whose `:#` citations are not compared: see pinsChangeNoAnchor.

// pinAsWritten is the commit a pin names and the words naming it, as they
// stand in the record's text: what pinAfter matches once whitespace is
// flattened, less the code span in parentheses that may come first.
var pinAsWritten = regexp.MustCompile("^(?:\\s*\\(`[^`]+`\\))?(\\s*at\\s+`[0-9a-f]{7,40}`)")

// withoutPins is the record with every pin taken out. A pin is found by the
// scanner's rule: pinAfter, on the flattened 400 bytes of prose after a
// citation token, inside its paragraph. Fenced blocks are blanked as scanLines
// blanks them; nothing is cited there.
func withoutPins(t *testing.T, rel string, lines []string) (out []string, pins int) {
	t.Helper()
	body, _ := stripFences(rel, lines)
	text, offsets := join(body)
	var b strings.Builder
	done := 0
	for i, line := range body {
		for _, m := range citation1Re.FindAllStringSubmatchIndex(line, -1) {
			end := offsets[i] + m[1]
			_, last := paragraphLines(body, i+1)
			hi := offsets[last] + len(body[last])
			if pinAfter.FindStringSubmatch(flatten(strings.ToValidUTF8(text[end:min(hi, end+400)], ""))) == nil {
				continue
			}
			r := pinAsWritten.FindStringSubmatchIndex(text[end:hi])
			if r == nil {
				t.Fatalf("%s:%d: a pin the scanner recognises after `%s` is not found in the text",
					rel, i+1, line[m[2]:m[3]])
			}
			from, to := end+r[2], end+r[3]
			if from < done {
				t.Fatalf("%s:%d: two pins overlap", rel, i+1)
			}
			b.WriteString(text[done:from])
			done = to
			pins++
		}
	}
	b.WriteString(text[done:])
	return strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n"), pins
}

// anchorsOf is what the checker recovers as the claim a citation makes, by
// the function that recovers it for that kind of citation, with nothing to
// check it against: the kind of each anchor and its words.
func anchorsOf(c citation) []string {
	var as []anchor
	if c.target == specPath {
		// anchorsFor reads the cited line for a principle. There is none
		// here, so it is given one empty line to read, whatever line the
		// citation names: the words of the anchor do not depend on it.
		c.from = 1
		as = anchorsFor(c, nil, []string{""}, "")
	} else {
		as = fileAnchorsFor(c, "")
	}
	var out []string
	for _, a := range as {
		out = append(out, a.kind+": "+a.want)
	}
	return out
}

// pinsChangeNoAnchor scans the record as written and with its pins taken out,
// and reports every citation whose anchors differ. It returns how many pins
// the record carries.
//
// The two lists are compared in step. A pinned `:#` naming a record is refused
// for its pin, so it is in the second scan and not in the first. Where the
// scans differ in length, the `:#` citations are left out of both and the rest
// compared; if those still differ, that is reported.
func pinsChangeNoAnchor(t *testing.T, rel string, lines []string) int {
	t.Helper()
	bare, pins := withoutPins(t, rel, lines)
	with, _ := scanLines(rel, lines)
	without, _ := scanLines(rel, bare)
	if len(with) != len(without) {
		lined := func(cs []citation) []citation {
			var out []citation
			for _, c := range cs {
				if !c.hash {
					out = append(out, c)
				}
			}
			return out
		}
		with, without = lined(with), lined(without)
	}
	if len(with) != len(without) {
		t.Errorf("%s: %d citations as written, %d with the pins taken out", rel, len(with), len(without))
		return pins
	}
	for i, c := range with {
		if c.text != without[i].text {
			t.Errorf("%s:%d: citation %d is `%s` as written and `%s` with the pins taken out",
				rel, c.line, i, c.text, without[i].text)
			return pins
		}
		if a, b := anchorsOf(c), anchorsOf(without[i]); !reflect.DeepEqual(a, b) {
			t.Errorf("%s:%d: `%s` (pin %q): anchors as written %q, with the pins taken out %q",
				rel, c.line, c.text, c.pin, a, b)
		}
	}
	return pins
}

// A commit the scan binds to no citation is not a pin. It is text, and the
// anchors of the citation beside it are read with it in place: the commit
// does not open a window of its own, and nothing is read past it. That holds
// where another commit in the paragraph is a pin, too, and where that pin
// names the same commit: whether a commit is bound is decided for the words
// written where it stands, not for its paragraph or for what it names. The last case is a commit the scan does
// bind, for contrast: the quote after it is the continuation's.
func TestACommitThatPinsNothingIsText(t *testing.T) {
	pad := strings.Repeat(" ", 389)
	for _, tc := range []struct {
		name, record, token, pin string
		anchors                  []string
	}{
		{"after the parenthesis closing around a code citation",
			"\"quote A words\" (`a.go:1`) at `abc1234`, \"quote B words\".",
			"a.go:1", "", []string{"quote: quote A words"}},
		{"after the parenthesis closing around a specification citation",
			"§4 (`spec/depmag_spec.md:3`) at `abc1234`, \"Uncertainty resolves toward external\".",
			"spec/depmag_spec.md:3", "", []string{"section: §4"}},
		{"beyond the 400 bytes after a specification citation",
			"§4 governs `spec/depmag_spec.md:3`" + pad + "at `abc1234`, \"Uncertainty resolves toward external\".",
			"spec/depmag_spec.md:3", "", []string{"section: §4"}},
		{"beyond the 400 bytes after a code citation",
			"`p.go:1`" + pad + "at `abc1234`, \"quote B words\".",
			"p.go:1", "", nil},
		{"after the parenthesis closing around a code citation, beside a pin",
			"`a.go:1` at `abc1234`, \"quote A words\" (`b.go:2`) at `def5678`, \"quote B words\".",
			"b.go:2", "", []string{"quote: quote A words"}},
		{"after the parenthesis closing around a specification citation, beside a pin",
			"§4 at `spec/depmag_spec.md:1` at `abc1234`, and (`spec/depmag_spec.md:3`) at `def5678`, \"Uncertainty resolves toward external\".",
			"spec/depmag_spec.md:3", "", []string{"section: §4"}},
		{"after the parenthesis closing around a code citation, beside a pin to the same commit",
			"`a.go:1` at `abc1234`, \"quote A words\" (`b.go:2`) at `abc1234`, \"quote B words\".",
			"b.go:2", "", []string{"quote: quote A words"}},
		{"after the parenthesis closing around a continuation, which takes the same commit from its file",
			"`a.go:1` at `abc1234`, \"quote A words\" (`:2`) at `abc1234`, \"quote B words\".",
			":2", "abc1234", []string{"quote: quote A words"}},
		{"after the parenthesis closing around a specification citation, beside a pin to the same commit",
			"§4 at `spec/depmag_spec.md:1` at `abc1234`, and (`spec/depmag_spec.md:3`) at `abc1234`, \"Uncertainty resolves toward external\".",
			"spec/depmag_spec.md:3", "", []string{"section: §4"}},
		{"bound, after the parenthesis closing around a continuation",
			"\"quote A words\" (`a.go:1` (`:2`) at `abc1234`, \"quote B words\").",
			":2", "abc1234", []string{"quote: quote B words"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cites, problems := scanLines("record.md", []string{tc.record})
			if len(problems) != 0 {
				t.Fatalf("scan problems: %v", problems)
			}
			found := false
			for _, c := range cites {
				if c.text != tc.token {
					continue
				}
				found = true
				if c.pin != tc.pin {
					t.Errorf("`%s` is pinned to %q, want %q", c.text, c.pin, tc.pin)
				}
				if got := anchorsOf(c); !reflect.DeepEqual(got, tc.anchors) {
					t.Errorf("`%s`: anchors %q, want %q", c.text, got, tc.anchors)
				}
			}
			if !found {
				t.Fatalf("no citation `%s` scanned", tc.token)
			}
		})
	}
}

func TestPinsChangeNoAnchor(t *testing.T) {
	const short, full = " at `abc1234`", " at `abc1234abc1234abc1234abc1234abc1234abcde`"
	run := func(n int, member func(i int) string, pin string) string {
		var b strings.Builder
		b.WriteString("`sym` (")
		for i := 1; i <= n; i++ {
			if i > 1 {
				b.WriteString(", ")
			}
			b.WriteString("`" + member(i) + "`" + pin)
		}
		b.WriteString(").")
		return b.String()
	}
	path := func(i int) string { return fmt.Sprintf("internal/collect/collect.go:%d", i) }
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("quoted ", n/7+1)[:n]) }

	for name, record := range map[string][]string{
		// One code span standing for a run of citations: each pin in the run
		// is so many characters between the span and the members after it.
		"a run of six under one span, full-length pins":  {run(6, path, full)},
		"a run of twelve under one span":                 {run(12, path, short)},
		"a run of thirty continuations under one span":   {"`sym` (`internal/collect/collect.go:1`" + short + ", " + strings.TrimPrefix(run(30, func(i int) string { return fmt.Sprintf(":%d", i+1) }, short), "`sym` (")},
		"a run of six, the last with a quote of its own": {strings.TrimSuffix(run(6, path, full), ").") + ", \"the q words only\")."},
		"a run across wrapped lines":                     strings.Split(strings.ReplaceAll(run(12, path, short), ", ", ",\n  "), "\n"),
		// A quote after the citation, the pin between them.
		"a quote after the pin":                       {"§4 governs `spec/depmag_spec.md:3`" + short + ", \"Uncertainty resolves toward external\"."},
		"a quote after the pin and no section":        {"`spec/depmag_spec.md:3`" + short + ", \"Uncertainty resolves toward external\"."},
		"a quote after a code citation's pin":         {"`p.go:1`" + short + ", \"Uncertainty resolves toward external\"."},
		"a long quote after the pin":                  {"`spec/depmag_spec.md:3`" + full + ", \"" + words(390) + "\"."},
		"a quote too long to be read, after the pin":  {"§4 governs `spec/depmag_spec.md:3`" + short + ", \"" + words(398) + "\"."},
		"a quote at the last byte read after the pin": {"§4 governs `spec/depmag_spec.md:3`" + short + ", \"" + words(396) + "\"."},
		"a quote one byte past it, after the pin":     {"§4 governs `spec/depmag_spec.md:3`" + short + ", \"" + words(397) + "\"."},
		"a quote too long to be read, code citation":  {"`sym` (`p.go:1`" + short + ", \"" + words(398) + "\")."},
		"a pin on the next line, then a long quote":   {"`spec/depmag_spec.md:3`", "  at `abc1234`, \"" + words(390) + "\"."},
		// The commit after the parenthesis closing around a second citation.
		"a continuation in parentheses":                        {"§4 governs `spec/depmag_spec.md:1` (`:5`)" + short + ", \"Uncertainty resolves toward external\"."},
		"a citation in parentheses":                            {"§4 governs `spec/depmag_spec.md:1` (`spec/depmag_spec.md:5`)" + short + ", \"Uncertainty resolves toward external\"."},
		"a code continuation in parentheses":                   {"`sym` (`p.go:1` (`:3`)" + short + ", \"Uncertainty resolves toward external\")."},
		"a code citation in parentheses":                       {"`sym` (`p.go:1` (`q.go:3`)" + short + ", \"Uncertainty resolves toward external\")."},
		"a quote at the last byte read, after the parenthesis": {"§4 governs `spec/depmag_spec.md:1` (`:5`)" + short + ", \"" + words(395) + "\"."},
		"a quote one byte past it, after the parenthesis":      {"§4 governs `spec/depmag_spec.md:1` (`:5`)" + short + ", \"" + words(396) + "\"."},
		"a parenthesis kept before a following code span":      {"`sym` (`p.go:1` (`:3`)" + short + " (`other`))."},
		// A pin after a parenthesis: it follows the citation inside the
		// parentheses, so it is not among the pins before that citation; and
		// written into a run, it is no part of the run.
		"a pin that follows the citation, the span at the edge":           {"`sym` (" + strings.Repeat("`p.go:9`, ", 39) + "`p.go:1` (`:2`)" + short + ")."},
		"a pin that follows the citation, full-length":                    {strings.TrimSuffix(strings.ReplaceAll(run(12, path, ""), "`).", "`"), ".") + " (`:3`)" + full + ")."},
		"a pin that follows a citation it does not pin":                   {"`sym` (" + strings.Repeat("`p.go:9`, ", 39) + "`p.go:1` (`q.go:2`)" + short + ")."},
		"a pin that follows a record citation":                            {"`sym` (" + strings.Repeat("`p.go:9`, ", 39) + "`p.go:1` (`docs/b.md:#`)" + short + ")."},
		"a run after a symbol in parentheses and its pin":                 {"`a.go:1` (`foo`)" + short + ", `b.go:2`, `:3`."},
		"a run under one span, a symbol in parentheses and its pin":       {"`sym` (`a.go:1` (`helper`)" + short + ", `:4`, `:5`)."},
		"a run under one span, a continuation in parentheses and its pin": {"`sym` (`a.go:1` (`:3`)" + short + ", `:4`, `:5`)."},
		"a record citation after a symbol in parentheses and its pin":     {"`a.go:1` (`foo`)" + short + ", `b.go:2`, `docs/r.md:#`."},
		// What stands before the citation, a pinned one before that.
		"a quote before, after a pinned citation":  {"`sym` (`p.go:1`" + short + "), and \"Uncertainty resolves toward external\" (`:3`" + short + ")."},
		"a principle before, after a pinned one":   {"§16 at `spec/depmag_spec.md:3`" + short + ", and principle 24 (`:7`" + short + ")."},
		"a continuation with its own pin in a run": {"`sym` (`p.go:1`" + short + ", `:2` at `ddd1111`, `:3`)."},
	} {
		t.Run(name, func(t *testing.T) {
			if pins := pinsChangeNoAnchor(t, "record.md", record); pins == 0 {
				t.Error("the record carries no pin the scanner recognises, so nothing is compared")
			}
		})
	}

	// And every record under docs/, enforced or not: the property is the
	// scanner's, not a record's.
	t.Run("every record under docs", func(t *testing.T) {
		root := repoRoot(t)
		records, pins := 0, 0
		for _, rel := range markdownUnderDocs(t, root) {
			n := pinsChangeNoAnchor(t, rel, readLines(t, root, rel))
			if n > 0 {
				records++
			}
			pins += n
		}
		if pins == 0 {
			t.Error("no record under docs/ carries a pin, so nothing is compared")
		}
		t.Logf("%d pins in %d records", pins, records)
	})
}
