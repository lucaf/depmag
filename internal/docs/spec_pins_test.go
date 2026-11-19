package docs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A specification citation pinned to a commit is a claim about the
// specification at that commit. The pin was scanned and then ignored: every
// specification citation was held to the tip's lines and the tip's section
// index, so a pinned citation that was true failed once the specification
// moved, and one that was false passed if the tip happened to agree with it.
//
// The first two specifications below differ in the ways that separate the
// readings. Line 3 holds one sentence then and another now. Line 7 is in §5
// then and in §4 now, the boundary having moved from line 5 to line 9. And
// the old one ends at line 7, where the new one runs to line 11.
var (
	specThen = []string{
		"## 4. Ownership classification",        // 1
		"",                                      // 2
		"Uncertainty resolves toward external.", // 3
		"",                                      // 4
		"## 5. Category treatment",              // 5
		"",                                      // 6
		"The standard library is excluded.",     // 7
	}
	specNow = []string{
		"## 4. Ownership classification",        // 1
		"",                                      // 2
		"A paragraph added since.",              // 3
		"",                                      // 4
		"Uncertainty resolves toward external.", // 5
		"",                                      // 6
		"Classification stays with the owner.",  // 7
		"",                                      // 8
		"## 5. Category treatment",              // 9
		"",                                      // 10
		"The standard library is excluded.",     // 11
	}
	// An older revision still, for a record that cites two of them. Its line 7
	// is in §16, where specThen's is in §5 and specNow's in §4, and it is the
	// only one of the three whose line 7 opens a numbered principle.
	specOlder = []string{
		"## 4. Ownership classification",        // 1
		"",                                      // 2
		"Uncertainty resolves toward external.", // 3
		"",                                      // 4
		"## 16. Design principles",              // 5
		"",                                      // 6
		"24. One source of truth per fact.",     // 7
	}
)

// Each record goes through collectProblems on its own, against a tree whose
// reader answers for a commit as the case needs, so no case passes on
// another's problem.
func TestPinnedSpecificationCitationsAreCheckedAtTheirPin(t *testing.T) {
	const long = "abc1234abc1234abc1234abc1234abc1234abcde"
	tr := memTree(map[string][]string{
		specPath:              specNow,
		"abc1234:" + specPath: specThen,
		long + ":" + specPath: specThen,
		"ddd1111:" + specPath: specOlder,
	})
	// memTree answers `0000000` as a shallow clone would; this adds the
	// checkout with no repository at all.
	inner := tr.readAt
	tr.readAt = func(commit, rel string) ([]string, error) {
		if commit == "3333333" {
			return nil, absentCommit{unreadNoRepo}
		}
		return inner(commit, rel)
	}
	sections := sectionIndex(specNow)

	for _, tc := range []struct {
		name    string
		record  string
		want    []string // every one in the single problem; none means no problem
		not     string   // and this nowhere in it
		unread  string   // the reason it is counted unchecked, if it is
		unreadN int
	}{
		{name: "true at its pin, false today",
			record: "§4 says \"Uncertainty resolves toward external\" (`spec/depmag_spec.md:3` at `abc1234`)."},
		{name: "false at its pin, true today",
			record: "§4 says \"A paragraph added since\" (`spec/depmag_spec.md:3` at `abc1234`).",
			want:   []string{`quotes "A paragraph added since", which is not in lines 3-3 of spec/depmag_spec.md at abc1234: `}},
		{name: "in the section then, in another today",
			record: "§5 governs `spec/depmag_spec.md:7` at `abc1234`."},
		{name: "in the section today, in another then",
			record: "§4 governs `spec/depmag_spec.md:7` at `abc1234`.",
			want:   []string{"is cited as §4 but line 7 of spec/depmag_spec.md at abc1234 is in §5"}},
		{name: "a bare continuation shares the pin",
			record: "§5 says \"The standard library is excluded\" (`spec/depmag_spec.md:7` at `abc1234`), under its heading (`:5`)."},
		// A bare `:N` with a pin of its own is read there, and the next one
		// without takes the file citation's again: line 5 is the §5 heading
		// at abc1234, and in §16 at ddd1111.
		{name: "a continuation with its own pin, and one after it with none",
			record: "§5 governs `spec/depmag_spec.md:7` at `abc1234`, `:7` at `ddd1111` and `:5`.",
			want:   []string{"`:7`: is cited as §5 but line 7 of spec/depmag_spec.md at ddd1111 is in §16"}},
		{name: "a full-length pin",
			record: "§5 governs `spec/depmag_spec.md:7` at `" + long + "`."},
		{name: "a pin after a code span",
			record: "§5, `spec/depmag_spec.md:7` (`standard library`) at `abc1234`."},
		{name: "a principle that opens the line then, and not today",
			record: "It is principle 24 (`spec/depmag_spec.md:7` at `ddd1111`)."},
		// The tip agrees with the pin on the next two, so they hold only how
		// the failure is worded for a pinned citation.
		{name: "a principle that does not open the line then",
			record: "It is principle 24 (`spec/depmag_spec.md:7` at `abc1234`).",
			want:   []string{`is cited as principle 24 but line 7 of spec/depmag_spec.md at abc1234 does not begin "24."`}},
		{name: "a blank line at its pin",
			record: "§4 governs `spec/depmag_spec.md:4` at `ddd1111`.",
			want:   []string{"names lines 4-4 of spec/depmag_spec.md at ddd1111, which are blank or bare code fences"}},
		// A quote written after the citation is an anchor, and a pin written
		// directly between the two does not take it away: it is held to the
		// pin's lines, with or without a section beside it.
		{name: "a quote after the pin, true then and false today",
			record: "§4 governs `spec/depmag_spec.md:3` at `abc1234`, \"Uncertainty resolves toward external\"."},
		{name: "a quote after the pin, true then, and no section named",
			record: "`spec/depmag_spec.md:3` at `abc1234`, \"Uncertainty resolves toward external\"."},
		{name: "a quote after the pin, false then, though the section holds and today agrees",
			record: "§4 governs `spec/depmag_spec.md:3` at `abc1234`, \"A paragraph added since\".",
			want:   []string{`quotes "A paragraph added since", which is not in lines 3-3 of spec/depmag_spec.md at abc1234: Uncertainty resolves toward external.`}},
		{name: "a quote after an unpinned citation, true today",
			record: "§4 governs `spec/depmag_spec.md:3`, \"A paragraph added since\"."},
		{name: "a quote after an unpinned citation, false today",
			record: "§4 governs `spec/depmag_spec.md:3`, \"Uncertainty resolves toward external\".",
			want:   []string{`quotes "Uncertainty resolves toward external", which is not in spec/depmag_spec.md:3-3`}, not: " at "},
		{name: "past the end then, inside today",
			record: "§5 governs `spec/depmag_spec.md:11` at `abc1234`.",
			want:   []string{"names lines 11-11; spec/depmag_spec.md at abc1234 has 7 lines"}},
		{name: "unreadable in a shallow clone, false today",
			record: "§5 says \"a sentence in neither\" (`spec/depmag_spec.md:3` at `0000000`).",
			unread: unreadShallow, unreadN: 1},
		{name: "unreadable in a shallow clone, true today",
			record: "§4 says \"A paragraph added since\" (`spec/depmag_spec.md:3` at `0000000`), and `:5`.",
			unread: unreadShallow, unreadN: 2},
		{name: "unreadable with no repository, false today",
			record: "§5 says \"a sentence in neither\" (`spec/depmag_spec.md:3` at `3333333`).",
			unread: unreadNoRepo, unreadN: 1},
		{name: "unreadable with no repository, true today",
			record: "§4 says \"A paragraph added since\" (`spec/depmag_spec.md:3` at `3333333`), and `:5`.",
			unread: unreadNoRepo, unreadN: 2},
		{name: "unreadable for a reason that is not excused, true today",
			record: "§4 says \"A paragraph added since\" (`spec/depmag_spec.md:3` at `1111111`).",
			want:   []string{"is pinned to 1111111", "does not excuse"}},
		{name: "a commit that has no specification, true today",
			record: "§4 says \"A paragraph added since\" (`spec/depmag_spec.md:3` at `fffffff`).",
			want:   []string{"is pinned to fffffff, but spec/depmag_spec.md is not in fffffff"}},
		{name: "unpinned and true",
			record: "§5 says \"The standard library is excluded\" (`spec/depmag_spec.md:11`)."},
		{name: "unpinned and false",
			record: "§5 says \"Uncertainty resolves toward external\" (`spec/depmag_spec.md:11`).",
			want:   []string{`which is not in spec/depmag_spec.md:11-11`}, not: " at "},
		{name: "unpinned, in another section",
			record: "§5 governs `spec/depmag_spec.md:7`.",
			want:   []string{"is cited as §5 but spec/depmag_spec.md:7 is in §4"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := collectProblems("record.md", []string{tc.record}, specNow, sections, tr)
			p := got.all()
			switch {
			case len(tc.want) == 0 && len(p) != 0:
				t.Errorf("problems = %v, want none", p)
			case len(tc.want) != 0 && len(p) != 1:
				t.Errorf("problems = %v, want exactly one mentioning %q", p, tc.want)
			case len(tc.want) != 0:
				for _, w := range tc.want {
					if !strings.Contains(p[0], w) {
						t.Errorf("problem %q does not mention %q", p[0], w)
					}
				}
				if tc.not != "" && strings.Contains(p[0], tc.not) {
					t.Errorf("problem %q mentions %q", p[0], tc.not)
				}
			}

			want := map[string]int{}
			if tc.unread != "" {
				want[tc.unread] = tc.unreadN
			}
			unread := map[string]int{}
			for why, u := range got.unchecked {
				unread[why] = len(u)
				for _, m := range u {
					if !strings.Contains(m, "cannot be read here ("+why+"); not checked") {
						t.Errorf("an unread pin is reported as %q", m)
					}
				}
			}
			if !reflect.DeepEqual(unread, want) {
				t.Errorf("unread pins by reason = %v, want %v", unread, want)
			}

			s := summary(got)
			shallow, noRepo := want[unreadShallow], want[unreadNoRepo]
			if w := fmt.Sprintf("pins not checkable here: %d (shallow clone), %d (no repository)", shallow, noRepo); !strings.Contains(s, w) {
				t.Errorf("summary %q, want %q", s, w)
			}
		})
	}
}

// One record may cite the specification at more than one commit, and return to
// a commit it has already cited. Each citation is held to the section index of
// its own revision: line 7 is in §16 at one pin, in §5 at the other, and in §4
// today. An index carried over from the first pin cited changes the verdict on
// record lines 3, 7 and 11; today's index changes it on lines 1, 3, 5, 7 and
// 15.
func TestARecordCitingTwoRevisionsHoldsEachToItsOwnSections(t *testing.T) {
	tr := memTree(map[string][]string{
		specPath:              specNow,
		"abc1234:" + specPath: specThen,
		"ddd1111:" + specPath: specOlder,
	})
	got := collectProblems("record.md", []string{
		"§16 governs `spec/depmag_spec.md:7` at `ddd1111`.", // 1: true there
		"",
		"§5 governs `spec/depmag_spec.md:7` at `abc1234`.", // 3: true there
		"",
		"§16 governs `spec/depmag_spec.md:7` at `ddd1111`, again.", // 5: true there, after the other
		"",
		"§5 governs `spec/depmag_spec.md:7` at `abc1234`, again.", // 7: likewise
		"",
		"§5 governs `spec/depmag_spec.md:7` at `ddd1111`.", // 9: false there, true at the other
		"",
		"§16 governs `spec/depmag_spec.md:7` at `abc1234`.", // 11: false there, true at the other
		"",
		"§4 governs `spec/depmag_spec.md:7`.", // 13: unpinned, true today
		"",
		"§4 governs `spec/depmag_spec.md:7` at `ddd1111`.", // 15: true today, false there
	}, specNow, sectionIndex(specNow), tr)

	if len(got.spec) != 8 || len(got.files) != 0 || len(got.unchecked) != 0 {
		t.Fatalf("read %d specification citations, %d file citations, unread %v; want 8, 0 and none",
			len(got.spec), len(got.files), got.unchecked)
	}
	want := []string{
		"record.md:9: `spec/depmag_spec.md:7`: is cited as §5 but line 7 of spec/depmag_spec.md at ddd1111 is in §16",
		"record.md:11: `spec/depmag_spec.md:7`: is cited as §16 but line 7 of spec/depmag_spec.md at abc1234 is in §5",
		"record.md:15: `spec/depmag_spec.md:7`: is cited as §4 but line 7 of spec/depmag_spec.md at ddd1111 is in §16",
	}
	if p := got.all(); !reflect.DeepEqual(p, want) {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(p, "\n"), strings.Join(want, "\n"))
	}
}

// What follows a citation is read for its quote as if the pin bound there
// were not named. Each pair below is one record with the commit named, bound
// as a pin, and the same record without it: the quote must be recovered in
// both, and held to the revision each citation is read at. A commit the scan
// does not bind is not read past: TestACommitThatPinsNothingIsText.
//
// Two shapes are here because the commit hid the quote in them. A quote long
// enough that the commit's own characters pushed its end past what is read
// after a citation; and a commit written after the parenthesis closing around
// a second citation, whose quote it then stood in front of.
func TestNamingACommitTakesNoAnchorAway(t *testing.T) {
	// With a commit named before it, a quote this long ended beyond what is
	// read after the citation.
	long := func(word string) string {
		s := strings.Repeat(word+" ", 400/(len(word)+1)+1)
		return strings.TrimSpace(s[:390])
	}
	wasThere, isThere := long("formerly"), long("presently")
	then := []string{"## 4. Ownership classification", "", wasThere + ".", "", "Uncertainty resolves toward external."}
	now := []string{"## 4. Ownership classification", "", isThere + ".", "", "A paragraph added since."}
	tr := memTree(map[string][]string{
		specPath:              now,
		"abc1234:" + specPath: then,
		"p.go":                {"// " + isThere},
		"abc1234:p.go":        {"// " + wasThere},
		"q.go":                {"func sym() {}", "", "// A paragraph added since."},
		"abc1234:q.go":        {"func sym() {}", "", "// Uncertainty resolves toward external."},
	})
	sections := sectionIndex(now)
	const spec, pin = "`spec/depmag_spec.md", " at `abc1234`"

	for _, tc := range []struct {
		name   string
		record string // %s is the commit, or nothing
		pinned string // what the one problem mentions with the commit named; "" for none
		bare   string // and without it
	}{
		{"a long quote, true at the commit", "§4 governs " + spec + ":3`%s, \"" + wasThere + "\".",
			"", "which is not in spec/depmag_spec.md:3-3"},
		{"a long quote, true today", "§4 governs " + spec + ":3`%s, \"" + isThere + "\".",
			"which is not in lines 3-3 of spec/depmag_spec.md at abc1234", ""},
		{"a long quote and no section, true at the commit", spec + ":3`%s, \"" + wasThere + "\".",
			"", "which is not in spec/depmag_spec.md:3-3"},
		{"a long quote after a code citation, true at the commit", "`p.go:1`%s, \"" + wasThere + "\".",
			"", "which is not in lines 1-1 of p.go"},
		{"a long quote after a code citation, true today", "`p.go:1`%s, \"" + isThere + "\".",
			"which is not in lines 1-1 of p.go at abc1234", ""},
		// The commit follows the parenthesis. Named, it pins the first
		// citation and the bare `:5` with it; the quote is `:5`'s either way.
		{"a continuation in parentheses, its quote true at the commit",
			"§4 governs " + spec + ":1` (`:5`)%s, \"Uncertainty resolves toward external\".",
			"", "`:5`: quotes \"Uncertainty resolves toward external\", which is not in spec/depmag_spec.md:5-5"},
		{"a continuation in parentheses, its quote true today",
			"§4 governs " + spec + ":1` (`:5`)%s, \"A paragraph added since\".",
			"`:5`: quotes \"A paragraph added since\", which is not in lines 5-5 of spec/depmag_spec.md at abc1234", ""},
		// A second file citation in the parentheses is not pinned by the
		// commit after them, so it is read today with the commit named too.
		{"a citation in parentheses, its quote true at the commit",
			"§4 governs " + spec + ":1` (" + spec + ":5`)%s, \"Uncertainty resolves toward external\".",
			"which is not in spec/depmag_spec.md:5-5", "which is not in spec/depmag_spec.md:5-5"},
		// The same after a code citation, where the continuation in the
		// parentheses is pinned with the citation before it.
		{"a code continuation in parentheses, its quote true at the commit",
			"\"func sym\" (`q.go:1` (`:3`)%s, \"Uncertainty resolves toward external\").",
			"", "`:3`: is tied to \"Uncertainty resolves toward external\", which is not in lines 3-3 of q.go:"},
		{"a code continuation in parentheses, its quote true today",
			"\"func sym\" (`q.go:1` (`:3`)%s, \"A paragraph added since\").",
			"`:3`: is tied to \"A paragraph added since\", which is not in lines 3-3 of q.go at abc1234:", ""},
	} {
		for _, v := range []struct{ how, commit, want string }{
			{"with the commit named", pin, tc.pinned}, {"without it", "", tc.bare},
		} {
			t.Run(tc.name+", "+v.how, func(t *testing.T) {
				got := collectProblems("record.md", []string{fmt.Sprintf(tc.record, v.commit)}, now, sections, tr)
				p := got.all()
				switch {
				case len(got.unchecked) != 0:
					t.Errorf("unread: %v", got.unchecked)
				case v.want == "" && len(p) != 0:
					t.Errorf("problems = %v, want none", p)
				case v.want != "" && (len(p) != 1 || !strings.Contains(p[0], v.want)):
					t.Errorf("problems = %v, want exactly one mentioning %q", p, v.want)
				}
			})
		}
	}
}

// A phrase quoted beside a citation is held to the cited lines word for word,
// and where the phrase itself carries a pin those words are part of it: the
// cited line must carry them too. On either side of the citation, of a record
// and of the specification, whose quotes are recovered by patterns of their
// own.
func TestAQuotedPinIsPartOfTheQuote(t *testing.T) {
	const quoted = "cites `spec/depmag_spec.md:3` at `abc1234` for this"
	const notIn = "`spec/depmag_spec.md:3`: quotes \"" + quoted + "\", which is not in spec/depmag_spec.md:3-3"
	for _, tc := range []struct {
		name, record, line, want string
	}{
		{"before the citation, and on the cited line", "§4: it said \"" + quoted + "\" (`docs/r.md:1`).",
			"It " + quoted + ".", ""},
		{"before the citation, the cited line without the pin", "§4: it said \"" + quoted + "\" (`docs/r.md:1`).",
			"It cites `spec/depmag_spec.md:3` for this.", "`docs/r.md:1`: is tied to \"" + quoted + "\", which is not in lines 1-1 of docs/r.md"},
		{"after the citation, and on the cited line", "§4: `docs/r.md:1` (\"" + quoted + "\").",
			"It " + quoted + ".", ""},
		{"after the citation, the cited line without the pin", "§4: `docs/r.md:1` (\"" + quoted + "\").",
			"It cites `spec/depmag_spec.md:3` for this.", "`docs/r.md:1`: is tied to \"" + quoted + "\", which is not in lines 1-1 of docs/r.md"},
		{"before a specification citation, and on the cited line", "§4: it said \"" + quoted + "\" (`spec/depmag_spec.md:3`).",
			"It " + quoted + ".", ""},
		{"before a specification citation, the cited line without the pin", "§4: it said \"" + quoted + "\" (`spec/depmag_spec.md:3`).",
			"It cites `spec/depmag_spec.md:3` for this.", notIn},
		{"after a specification citation, and on the cited line", "§4: `spec/depmag_spec.md:3`, \"" + quoted + "\".",
			"It " + quoted + ".", ""},
		{"after a specification citation, the cited line without the pin", "§4: `spec/depmag_spec.md:3`, \"" + quoted + "\".",
			"It cites `spec/depmag_spec.md:3` for this.", notIn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := memTree(map[string][]string{
				specPath:              specNow,
				"abc1234:" + specPath: specThen,
				"docs/r.md":           {tc.line},
			})
			// Today's specification. In every case the pinned citation
			// inside the quotation is to its line 3, which is in §5 today
			// and in §4, the section the record names, at abc1234: it holds
			// only where it is read at its commit. Where the record cites
			// the specification, its own citation is to that line too.
			spec := []string{"## 5. Category treatment", "", tc.line}
			p := collectProblems("record.md", []string{tc.record}, spec, sectionIndex(spec), tr).all()
			switch {
			case tc.want == "" && len(p) != 0:
				t.Errorf("problems = %v, want none", p)
			case tc.want != "" && (len(p) != 1 || !strings.Contains(p[0], tc.want)):
				t.Errorf("problems = %v, want exactly one mentioning %q", p, tc.want)
			}
		})
	}
}

// Whether a commit pins a citation is read in the 400 bytes after the
// citation: what is read further for a quote is not read for a pin. With 388
// spaces before it the commit's last backtick is the 400th byte, and with 389
// it is the 401st.
func TestAPinIsReadInThe400BytesAfterItsCitation(t *testing.T) {
	for spaces, want := range map[int]string{388: "abc1234", 389: ""} {
		cites, problems := scanLines("record.md", []string{
			"`sym` (`p.go:1`" + strings.Repeat(" ", spaces) + "at `abc1234`, `:2`).",
		})
		if len(cites) != 2 || len(problems) != 0 {
			t.Fatalf("%d spaces: %d citations, problems %v; want 2 and none", spaces, len(cites), problems)
		}
		for _, c := range cites {
			if c.pin != want {
				t.Errorf("%d spaces: `%s` is pinned to %q, want %q", spaces, c.text, c.pin, want)
			}
		}
	}
}

// The same, through git: a repository whose history holds a commit with no
// specification, the old specification, and the new one at HEAD; then a full
// clone, a depth-1 clone and an export of it. One record is put through the
// path the real run takes in each.
//
//   - the full clone reads every pin, and the citations it fails are the ones
//     false at their pin, whatever the tip says of them;
//   - the shallow clone and the export read none, count every one by the
//     checkout's reason, and report no problem for any: not the ones false
//     today, which a fallback to the tip would fail, and not as verified the
//     ones true today, which it would pass;
//   - a pin to a commit that does not exist, or to one with no specification,
//     fails in the full clone though the tip agrees with the citation;
//   - the unpinned citations give the same result in all three.
func TestPinnedSpecificationCitationsInEachKindOfCheckout(t *testing.T) {
	base := t.TempDir()
	origin := filepath.Join(base, "origin")
	outer := filepath.Join(base, "outer")
	full, shallow, export := filepath.Join(base, "full"), filepath.Join(base, "shallow"), filepath.Join(outer, "export")

	git := func(args ...string) string {
		t.Helper()
		out, err := gitCommand(args...).Output()
		if err != nil {
			t.Fatalf("git %s: %v", gitSubcommand(args), err)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(dir, rel string, lines []string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(relErr(base, p, err))
		}
		if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(relErr(base, p, err))
		}
	}
	commit := func(dir, msg string) string {
		t.Helper()
		git("-C", dir, "add", "-A")
		git("-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false",
			"commit", "-q", "--allow-empty", "-m", msg)
		return git("-C", dir, "rev-parse", "HEAD")
	}

	git("init", "-q", origin)
	write(origin, "README.md", []string{"No specification yet."})
	before := commit(origin, "before the specification")
	write(origin, specPath, specThen)
	then := commit(origin, "the specification, then")
	write(origin, specPath, specNow)
	commit(origin, "the specification, now")

	git("clone", "-q", "file://"+origin, full)
	git("clone", "-q", "--depth", "1", "file://"+origin, shallow)
	// The export sits inside a repository of its own, with a commit, as
	// TestPinnedCitationsInEachKindOfCheckout's does and for its reasons.
	git("init", "-q", outer)
	commit(outer, "outer")
	if err := os.Mkdir(export, 0o755); err != nil {
		t.Fatal(relErr(base, export, err))
	}
	tarball := filepath.Join(base, "export.tar")
	git("-C", origin, "archive", "--format=tar", "-o", tarball, "HEAD")
	if err := exec.Command("tar", "-x", "-f", tarball, "-C", export).Run(); err != nil {
		t.Fatalf("tar: %v", err)
	}

	const none = "0000000000000000000000000000000000000000"
	record := []string{
		"§4 says \"Uncertainty resolves toward external\" (`spec/depmag_spec.md:3` at `" + then[:7] + "`).", // 1: true then
		"",
		"§4 says \"A paragraph added since\" (`spec/depmag_spec.md:3` at `" + then + "`).", // 3: false then
		"",
		"§5 governs `spec/depmag_spec.md:7` at `" + then[:7] + "`.", // 5: true then
		"",
		"§4 governs `spec/depmag_spec.md:7` at `" + then[:7] + "`.", // 7: false then
		"",
		"§5 says \"The standard library is excluded\" (`spec/depmag_spec.md:7` at `" + then[:7] + "`), under its heading (`:5`).", // 9: both true then
		"",
		"§5 governs `spec/depmag_spec.md:11` at `" + then[:7] + "`.", // 11: past the end then
		"",
		"§5 says \"The standard library is excluded\" (`spec/depmag_spec.md:11`).", // 13: unpinned, true
		"",
		"§5 says \"Uncertainty resolves toward external\" (`spec/depmag_spec.md:11`).", // 15: unpinned, false
		"",
		"§4 governs `spec/depmag_spec.md:3` at `" + before + "`.", // 17: no specification there
		"",
		"§4 governs `spec/depmag_spec.md:3` at `" + none + "`.", // 19: no such commit
	}

	type result struct {
		failed []string            // the record lines carrying a problem
		pins   []string            // every pinned citation, as `line: token`
		unread map[string][]string // and the ones not read, by reason
		got    checked
	}
	lineOf := regexp.MustCompile(`^record\.md:([0-9]+): `)
	run := func(dir string) result {
		spec := readLines(t, dir, specPath)
		tr := &tree{}
		repoTreeReaders(tr, dir)
		got := collectProblems("record.md", record, spec, sectionIndex(spec), tr)
		r := result{unread: map[string][]string{}, got: got}
		if len(got.files) != 0 || len(got.problems["scan"]) != 0 {
			t.Fatalf("the record was not read as specification citations alone: %d file citations, scan problems %v",
				len(got.files), got.problems["scan"])
		}
		for _, p := range got.all() {
			m := lineOf.FindStringSubmatch(p)
			if m == nil {
				t.Fatalf("a problem names no line of the record: %s", p)
			}
			r.failed = append(r.failed, m[1])
		}
		for _, c := range got.spec {
			if c.pin != "" {
				r.pins = append(r.pins, fmt.Sprintf("%d: `%s`", c.line, c.text))
			}
		}
		for why, u := range got.unchecked {
			for _, m := range u {
				r.unread[why] = append(r.unread[why],
					strings.TrimPrefix(strings.SplitN(m, " is pinned", 2)[0], "record.md:"))
			}
			sort.Strings(r.unread[why])
		}
		sort.Strings(r.pins)
		return r
	}
	f, sh, ex := run(full), run(shallow), run(export)

	if len(f.pins) != 9 {
		t.Fatalf("pinned citations scanned = %v, want the nine in the record", f.pins)
	}
	for name, c := range map[string]struct {
		r      result
		failed []string
		unread map[string][]string
	}{
		// 3, 7 and 11 are false at their pin; 17 and 19 cannot be read, and in
		// a full clone that is a false pin. 15 is the unpinned false one.
		"full clone": {f, []string{"3", "7", "11", "15", "17", "19"}, map[string][]string{}},
		"shallow":    {sh, []string{"15"}, map[string][]string{unreadShallow: f.pins}},
		"export":     {ex, []string{"15"}, map[string][]string{unreadNoRepo: f.pins}},
	} {
		if !reflect.DeepEqual(c.r.failed, c.failed) {
			t.Errorf("%s: problems on record lines %v, want %v:\n%s",
				name, c.r.failed, c.failed, strings.Join(c.r.got.all(), "\n"))
		}
		if !reflect.DeepEqual(c.r.unread, c.unread) {
			t.Errorf("%s: unread pins %v, want %v", name, c.r.unread, c.unread)
		}
		if !reflect.DeepEqual(c.r.pins, f.pins) {
			t.Errorf("%s scanned pins %v, the full clone %v", name, c.r.pins, f.pins)
		}
		s := summary(c.r.got)
		if w := fmt.Sprintf("pins not checkable here: %d (shallow clone), %d (no repository)",
			len(c.unread[unreadShallow]), len(c.unread[unreadNoRepo])); !strings.Contains(s, w) {
			t.Errorf("%s: summary %q, want %q", name, s, w)
		}
	}

	// What the full clone says of each, not only that it said something.
	said := map[string]string{}
	for _, p := range f.got.all() {
		said[lineOf.FindStringSubmatch(p)[1]] = p
	}
	for line, want := range map[string]string{
		"3":  `quotes "A paragraph added since", which is not in lines 3-3 of spec/depmag_spec.md at ` + then + ": ",
		"7":  "is cited as §4 but line 7 of spec/depmag_spec.md at " + then[:7] + " is in §5",
		"11": "names lines 11-11; spec/depmag_spec.md at " + then[:7] + " has 7 lines",
		"15": "which is not in spec/depmag_spec.md:11-11",
		"17": "is pinned to " + before + ", but spec/depmag_spec.md is not in " + before,
		"19": "is pinned to " + none + ", but " + none + " is not a commit in this repository",
	} {
		if !strings.Contains(said[line], want) {
			t.Errorf("full clone, record line %s: said %q, want it to mention %q", line, said[line], want)
		}
	}
}
