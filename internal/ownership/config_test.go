package ownership

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

const valid = `{"ownership":{"first_party":["example.com/app/*"]}}`

func write(t *testing.T, dir, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, FileName)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// The conflict table of §4.6, case by case. It is the part that must be
// exhaustive: the code is small, the table is the decision.
func TestConflictTable(t *testing.T) {
	t.Run("zero candidates, no --config: no configuration", func(t *testing.T) {
		root := t.TempDir()
		got, err := Discover(Options{AnalysisRoot: root})
		if err != nil || got != nil {
			t.Fatalf("got %v, %v; want nil, nil", got, err)
		}
	})

	t.Run("one candidate, no --config: select it", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || got.Path != "app/.depmag.json" {
			t.Fatalf("got %+v", got)
		}
		if len(got.Sources) != 1 || got.Sources[0].Kind != "module" ||
			got.Sources[0].Owner != "example.com/app" {
			t.Errorf("provenance not recorded: %+v", got.Sources)
		}
	})

	t.Run("two candidates: conflict", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, root, valid)
		write(t, mod, valid)
		_, err := Discover(Options{
			AnalysisRoot: root, WorkspaceActive: true,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
		})
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("want ConflictError, got %v", err)
		}
		joined := strings.Join(c.Locators, " ")
		for _, want := range []string{"workspace:", "module:example.com/app:"} {
			if !strings.Contains(joined, want) {
				t.Errorf("both must be named by locator, got %v", c.Locators)
			}
		}
		if strings.Contains(joined, root) {
			t.Errorf("a directory leaked into the diagnostic: %v", c.Locators)
		}
	})

	t.Run("a member owning no matched package is not a candidate", func(t *testing.T) {
		root := t.TempDir()
		app := filepath.Join(root, "app")
		other := filepath.Join(root, "other")
		write(t, app, valid)
		write(t, other, valid) // not among MatchedModules
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: app}},
		})
		if err != nil {
			t.Fatalf("an unrelated member must not conflict: %v", err)
		}
		if got == nil || got.Path != "app/.depmag.json" {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("zero candidates plus --config: select --config", func(t *testing.T) {
		root := t.TempDir()
		ext := filepath.Join(t.TempDir(), "cfg")
		write(t, ext, valid)
		got, err := Discover(Options{
			AnalysisRoot: root, Explicit: filepath.Join(ext, FileName),
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Path != "" {
			t.Errorf("a configuration outside the analysis root must record no path, got %q", got.Path)
		}
		if len(got.Sources) != 1 || got.Sources[0].Kind != "explicit" || got.Sources[0].Owner != "" {
			t.Errorf("an explicit source has no owner: %+v", got.Sources)
		}
		if len(got.Digest) != 64 {
			t.Errorf("digest must be a full sha256, got %d chars", len(got.Digest))
		}
	})

	t.Run("--config equal to the candidate: accepted, both origins", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		p := write(t, mod, valid)
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       p,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Sources) != 2 {
			t.Fatalf("one file reached two ways must record both: %+v", got.Sources)
		}
		if got.Sources[0].Kind != "module" || got.Sources[1].Kind != "explicit" {
			t.Errorf("sources must be ordered workspace, module, explicit: %+v", got.Sources)
		}
	})

	t.Run("--config elsewhere: conflict", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		ext := filepath.Join(t.TempDir(), "cfg")
		write(t, ext, valid)
		_, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       filepath.Join(ext, FileName),
		})
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("want ConflictError, got %v", err)
		}
	})

	t.Run("two candidates plus a matching --config: conflict anyway", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, root, valid)
		p := write(t, mod, valid)
		_, err := Discover(Options{
			AnalysisRoot: root, WorkspaceActive: true,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       p,
		})
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("--config cannot break a tie it was not asked to break: %v", err)
		}
	})
}

// One file, several origins. Deduplication collapses candidate paths, not
// provenance: a go.work containing `use .` makes the analysis root and a module
// root one directory.
func TestUseDotRecordsBothOrigins(t *testing.T) {
	root := t.TempDir()
	write(t, root, valid)
	got, err := Discover(Options{
		AnalysisRoot: root, WorkspaceActive: true,
		MatchedModules: []MatchedModule{{Path: "example.com/dual", Dir: root}},
	})
	if err != nil {
		t.Fatalf("one directory reached twice is not a conflict: %v", err)
	}
	if len(got.Sources) != 2 {
		t.Fatalf("both origins must be recorded: %+v", got.Sources)
	}
	want := []model.ConfigSource{{Kind: "workspace"}, {Kind: "module", Owner: "example.com/dual"}}
	for i := range want {
		if got.Sources[i] != want[i] {
			t.Errorf("sources[%d] = %+v, want %+v", i, got.Sources[i], want[i])
		}
	}
}

// A discovered configuration that cannot be read is an error, never "no
// configuration": continuing would report a surface computed without an
// assertion the project made.
func TestDiscoveredFailuresAreErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  string
	}{
		{"a directory", func(t *testing.T, dir string) {
			if err := os.MkdirAll(filepath.Join(dir, FileName), 0o755); err != nil {
				t.Fatal(err)
			}
		}, "directory"},
		{"invalid JSON", func(t *testing.T, dir string) { write(t, dir, "{not json") }, "valid configuration"},
		{"unknown field", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":[]},"extra":1}`)
		}, "valid configuration"},
		{"malformed pattern", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":["exa*mple.com/x"]}}`)
		}, "malformed ownership pattern"},
		{"star not final", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":["example.com/*/x"]}}`)
		}, "malformed ownership pattern"},
		{"contradictory classes", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":["a.com/x"],"external":["a.com/x"]}}`)
		}, "contradicts itself"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mod := filepath.Join(root, "app")
			if err := os.MkdirAll(mod, 0o755); err != nil {
				t.Fatal(err)
			}
			tc.setup(t, mod)
			got, err := Discover(Options{
				AnalysisRoot:   root,
				MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			})
			if err == nil {
				t.Fatalf("want an error, got %+v", got)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("diagnostic must say what is wrong: %v", err)
			}
			if strings.Contains(err.Error(), root) {
				t.Errorf("a directory leaked into the diagnostic: %v", err)
			}
		})
	}
}

// §4.6's schema is matched exactly, and the file is that JSON value and nothing
// else. The JSON library is looser than that, and these documents are where it
// shows: it takes a key in any case, null for any value, U+FFFD for a byte that
// is not UTF-8 or a surrogate's escape that is in no pair, and the last of a
// repeated list, and a decoder does not look past the first value.
//
// Through every route, since their locators differ: a .depmag.json discovered in
// a module and at the root of a workspace, and --config inside the analysis root
// and outside it. The message is whole where it is ours, and "" where it is the
// library's.
func TestAConfigurationMustMatchTheSchemaExactly(t *testing.T) {
	const (
		document  = `the document holds the key %q; it may hold only ownership, spelled exactly so`
		ownership = `ownership holds the key %q; it may hold only external and first_party, spelled exactly so`
		list      = `["a.example/x"]`
	)
	half := func(escape string) string {
		return "the escape " + escape + " is not part of a surrogate pair, which is a high-surrogate " +
			"escape immediately followed by a low-surrogate escape in the same string"
	}
	type refused struct{ name, body, want string }
	cases := []refused{
		// One value, and only JSON's whitespace around it.
		{"text after the object", valid + " trailing", ""},
		{"a brace after the object", valid + "}", ""},
		{"a second object", valid + "\n" + valid, ""},
		{"a second value, null", valid + " null", ""},
		{"a no-break space after the object", valid + "\u00a0", ""},
		{"a no-break space before the object", "\u00a0" + valid, ""},
		{"a form feed after the object", valid + "\f", ""},
		{"a vertical tab before the object", "\v" + valid, ""},
		{"a NUL after the object", valid + "\x00", ""},
		{"an empty file", "", ""},
		{"a byte order mark", "\ufeff" + valid, ""},

		// UTF-8, in a pattern, in a key and after the object.
		{"a byte that is not UTF-8 in a pattern", `{"ownership":{"external":["a.example/` + "\xff" + `"]}}`,
			"the file is not valid UTF-8"},
		{"a byte that is not UTF-8 in a key", `{"ownership":{"external` + "\xff" + `":[]}}`, "the file is not valid UTF-8"},
		{"a byte that is not UTF-8 after the object", valid + "\xff", "the file is not valid UTF-8"},
		{"UTF-16", "\xff\xfe{\x00}\x00", "the file is not valid UTF-8"},

		// A surrogate's escape that is in no pair: a high one, U+D800 to U+DBFF,
		// that no low one, U+DC00 to U+DFFF, follows at once in the same string,
		// or a low one that follows no high one.
		{"a high half alone", `{"ownership":{"external":["a.example/\ud800"]}}`, half(`\ud800`)},
		{"a high half, in capitals, before a letter", `{"ownership":{"external":["a.example/\uDBFFx"]}}`, half(`\uDBFF`)},
		{"a low half alone", `{"ownership":{"external":["a.example/\udc00"]}}`, half(`\udc00`)},
		{"a high half before another escape", `{"ownership":{"external":["a.example/\ud83d\u0061"]}}`, half(`\ud83d`)},
		{"the halves in the wrong order", `{"ownership":{"external":["a.example/\ude00\ud83d"]}}`, half(`\ude00`)},
		{"a pair and a half", `{"ownership":{"external":["a.example/\ud83d\ude00\ude00"]}}`, half(`\ude00`)},
		{"a half after an escaped backslash", `{"ownership":{"external":["a.example/\\\ud800"]}}`, half(`\ud800`)},
		{"a half in a key", `{"ownership":{"external\ud800":[]}}`, half(`\ud800`)},
		{"a high half inside its range", `{"ownership":{"external":["a.example/\ud9ff"]}}`, half(`\ud9ff`)},
		{"a low half inside its range", `{"ownership":{"external":["a.example/\uddff"]}}`, half(`\uddff`)},
		{"the last low half", `{"ownership":{"external":["a.example/\udfff"]}}`, half(`\udfff`)},
		{"two high halves", `{"ownership":{"external":["a.example/\ud800\udbff"]}}`, half(`\ud800`)},
		{"two low halves", `{"ownership":{"external":["a.example/\udc00\udfff"]}}`, half(`\udc00`)},
		{"a high half and the escape after the low ones", `{"ownership":{"external":["a.example/\udbff\ue000"]}}`, half(`\udbff`)},
		{"the escape before the high ones and a low half", `{"ownership":{"external":["a.example/\ud7ff\udc00"]}}`, half(`\udc00`)},
		{"halves a letter apart", `{"ownership":{"external":["a.example/\ud83dx\ude00"]}}`, half(`\ud83d`)},
		{"a high half and the text of a low one", `{"ownership":{"external":["a.example/\ud83d\\ude00"]}}`, half(`\ud83d`)},
		{"halves in two strings", `{"ownership":{"external":["a.example/\ud83d","\ude00"]}}`, half(`\ud83d`)},

		// Each key only as it is spelled, alone or beside the key itself.
		{"an escaped ownerſhip", `{"owner\u017fhip":{}}`, fmt.Sprintf(document, "ownerſhip")},
		{"a key of the wrong object", `{"external":` + list + `}`, fmt.Sprintf(document, "external")},
		{"ownership inside itself", `{"ownership":{"ownership":{}}}`, fmt.Sprintf(ownership, "ownership")},
		{"an empty key", `{"":{}}`, fmt.Sprintf(document, "")},
		{"another key", `{"ownership":{},"comment":"x"}`, fmt.Sprintf(document, "comment")},

		// The document's own type.
		{"null", " \n null \n", "the document is null, not an object"},
		{"a list", `[]`, "the document is a list, not an object"},
		{"a string", `"ownership"`, "the document is a string, not an object"},
		{"a number", `0`, "the document is a number, not an object"},
		{"false", `false`, "the document is a boolean, not an object"},
	}
	add := func(name, body, want string) { cases = append(cases, refused{name, body, want}) }
	for _, key := range []string{"Ownership", "OWNERSHIP", "ownerſhip", " ownership"} {
		add(key+" alone", `{"`+key+`":{"external":`+list+`}}`, fmt.Sprintf(document, key))
		add("ownership and "+key, `{"ownership":{"external":`+list+`},"`+key+`":{}}`, fmt.Sprintf(document, key))
	}
	for _, l := range []struct {
		key, other string
		near       []string // spellings that are not the key
	}{
		{"first_party", "external", []string{"FIRST_PARTY", "firſt_party", "first-party", "first_party "}},
		{"external", "first_party", []string{"External", "EXTERNAL", " external"}},
	} {
		key := l.key
		for _, near := range l.near {
			add(near+" alone", `{"ownership":{"`+near+`":`+list+`}}`, fmt.Sprintf(ownership, near))
			add(key+" and "+near, `{"ownership":{"`+key+`":`+list+`,"`+near+`":[]}}`, fmt.Sprintf(ownership, near))
		}
		// Each key once, after its escapes are decoded, whether or not the
		// second says the same.
		for name, second := range map[string]string{
			"twice":                   `"` + key + `":[]`,
			"twice and the same":      `"` + key + `":` + list,
			"twice, once escaped":     fmt.Sprintf(`"\u%04x%s":[]`, key[0], key[1:]),
			"twice, not side by side": `"` + l.other + `":[],"` + key + `":[]`,
		} {
			add(key+" "+name, `{"ownership":{"`+key+`":`+list+`,`+second+`}}`, `ownership holds the key "`+key+`" twice`)
		}
		// The schema's type at every level, null among the others.
		for value, kind := range map[string]string{
			`null`: "null", `"a.example/x"`: "a string", `""`: "a string", `0`: "a number", `false`: "a boolean", `{}`: "an object",
		} {
			add(key+" "+value, `{"ownership":{"`+key+`":`+value+`}}`, key+" is "+kind+", not a list")
		}
		for value, kind := range map[string]string{
			`null`: "null", `1e999`: "a number", `true`: "a boolean", list: "a list", `{}`: "an object",
		} {
			add(key+" holding "+value, `{"ownership":{"`+key+`":["b.example/y",`+value+`]}}`,
				key+" holds "+kind+" where a string is expected")
		}
	}
	for name, second := range map[string]string{
		"twice": `"ownership":{}`, "twice and the same": `"ownership":{"external":` + list + `}`,
		"twice, once escaped": `"\u006fwnership":{}`,
	} {
		add("ownership "+name, `{"ownership":{"external":`+list+`},`+second+`}`, `the document holds the key "ownership" twice`)
	}
	for value, kind := range map[string]string{
		`null`: "null", list: "a list", `""`: "a string", `0`: "a number", `false`: "a boolean",
	} {
		add("ownership "+value, `{"ownership":`+value+`}`, "ownership is "+kind+", not an object")
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sum := sha256.Sum256([]byte(tc.body))
			base := t.TempDir()
			root := filepath.Join(base, "root")
			app := filepath.Join(root, "app")
			write(t, root, tc.body)
			for _, route := range []struct {
				locator string
				opt     Options
			}{
				{"workspace:" + FileName, Options{WorkspaceActive: true}},
				{"module:example.com/app:" + FileName, Options{
					MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: app}}}},
				{"--config:app/" + FileName, Options{Explicit: write(t, app, tc.body)}},
				{"--config:" + hex.EncodeToString(sum[:]), Options{Explicit: write(t, base, tc.body)}},
			} {
				route.opt.AnalysisRoot = root
				got, err := Discover(route.opt)
				if err == nil {
					t.Errorf("%s: accepted as %+v", route.locator, got)
					continue
				}
				want := route.locator + ": not a valid configuration: " + tc.want
				if err.Error() != want && (tc.want != "" || !strings.HasPrefix(err.Error(), want)) {
					t.Errorf("got  %q\nwant %q", err, want)
				}
			}
		})
	}
}

// The nearest documents that are configurations: whitespace around the object,
// objects and lists that declare no rules, a key spelled with an escape, the
// keys in either order, and patterns that hold a key's text or a character
// beyond ASCII. Each is the selected configuration, with the rules it states.
func TestTheNearestDocumentsAreConfigurations(t *testing.T) {
	none := []model.OwnershipRule{}
	external := []model.OwnershipRule{{Class: "external", Pattern: "a.example/x"}}
	for _, tc := range []struct {
		name, body string
		want       []model.OwnershipRule
	}{
		{"whitespace around the object", " \t\r\n" + `{"ownership":{"external":["a.example/x"]}}` + " \t\r\n\n", external},
		{"an empty object", `{}`, none},
		{"an empty ownership", `{"ownership":{}}`, none},
		{"an empty first_party", `{"ownership":{"first_party":[]}}`, none},
		{"two empty lists", `{"ownership":{"first_party":[],"external":[]}}`, none},
		{"a key spelled with an escape", `{"ownership":{"extern\u0061l":["a.example/x"]}}`, external},
		{"external before first_party", `{"ownership":{"external":["a.example/x"],"first_party":["b.example/y"]}}`,
			[]model.OwnershipRule{{Class: "first_party", Pattern: "b.example/y"}, {Class: "external", Pattern: "a.example/x"}}},
		{"patterns spelled as keys", `{"ownership":{"external":["external","ownership"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "external"}, {Class: "external", Pattern: "ownership"}}},
		{"an escaped pair", `{"ownership":{"external":["a.example/\ud83d\uDE00"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\U0001f600"}}},
		// The four corners of the range of pairs, and the escapes on each side of
		// the surrogates.
		{"the first high half and the first low one", `{"ownership":{"external":["a.example/\ud800\udc00"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\U00010000"}}},
		{"the first high half and the last low one", `{"ownership":{"external":["a.example/\ud800\udfff"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\U000103ff"}}},
		{"the last high half and the first low one", `{"ownership":{"external":["a.example/\udbff\udc00"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\U0010fc00"}}},
		{"the last high half and the last low one", `{"ownership":{"external":["a.example/\udbff\udfff"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\U0010ffff"}}},
		{"the escape before the surrogates", `{"ownership":{"external":["a.example/\ud7ff"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\ud7ff"}}},
		{"the escape after the surrogates", `{"ownership":{"external":["a.example/\ue000"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\ue000"}}},
		{"an escaped backslash and the text of an escape", `{"ownership":{"external":["a.example/\\ud800"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: `a.example/\ud800`}}},
		{"an escaped U+FFFD", `{"ownership":{"external":["a.example/\ufffd"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\ufffd"}}},
		{"U+FFFD, written in UTF-8", `{"ownership":{"external":["a.example/` + "\ufffd" + `"]}}`,
			[]model.OwnershipRule{{Class: "external", Pattern: "a.example/\ufffd"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			got, err := Discover(Options{AnalysisRoot: root, Explicit: write(t, root, tc.body)})
			if err != nil {
				t.Fatal(err)
			}
			if got == nil || got.Path != FileName {
				t.Fatalf("the configuration is not the one selected: %+v", got)
			}
			// Never nil: the record states an empty list, not null (§8).
			if got.DeclaredRules == nil || !slices.Equal(got.DeclaredRules, tc.want) {
				t.Errorf("declared rules = %#v, want %#v", got.DeclaredRules, tc.want)
			}
		})
	}
}

// Containment runs before deduplication, so a file escaping its own root is
// rejected on its own terms and can never be merged into a legitimate
// candidate it happens to resolve onto.
func TestContainmentPrecedesDeduplication(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "elsewhere")
	target := write(t, outside, valid)

	mod := filepath.Join(root, "app")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(mod, FileName)); err != nil {
		t.Skipf("symlinks unavailable here: %v", err)
	}

	_, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	var c *ContainmentError
	if !errors.As(err, &c) {
		t.Fatalf("a candidate escaping its root must be rejected, got %v", err)
	}
}

// The digest and the parse must come from the same bytes WITHIN one discovery.
//
// An earlier version of this test changed the file between two independent
// calls and compared the results. That passes against an implementation that
// reads twice inside a single call, so it demonstrated nothing about the
// property it was named for.
//
// The boundary is the read itself. A reader that returns different bytes on a
// second call separates the two implementations: reading once yields a digest
// and a parse that agree with the first content, reading twice cannot.
func TestReadOnceWithinASingleDiscovery(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	write(t, mod, valid)

	const first = `{"ownership":{"first_party":["first.example/*"]}}`
	const second = `{"ownership":{"first_party":["second.example/*"]}}`

	var reads int
	original := readFile
	readFile = func(string) ([]byte, error) {
		reads++
		if reads == 1 {
			return []byte(first), nil
		}
		return []byte(second), nil
	}
	t.Cleanup(func() { readFile = original })

	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if reads != 1 {
		t.Errorf("the file was read %d times in one discovery; digest and parse "+
			"can then disagree", reads)
	}
	wantDigest := sha256.Sum256([]byte(first))
	if got.Digest != hex.EncodeToString(wantDigest[:]) {
		t.Error("the digest does not match the bytes the first read returned")
	}
	if len(got.DeclaredRules) != 1 || got.DeclaredRules[0].Pattern != "first.example/*" {
		t.Errorf("the parse did not follow the bytes that were hashed: %+v", got.DeclaredRules)
	}
}

// The analysis root must be canonicalised before any path is compared against
// it, or every relative path looks as though it escaped and no path is ever
// recorded.
//
// This case is constructed explicitly rather than relying on the platform.
// macOS gives it away for free, because t.TempDir() sits under /var which is a
// symlink to /private/var; on Linux it does not, so without this test the
// regression would pass CI unnoticed.
func TestAnalysisRootIsCanonicalisedBeforeComparison(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable here: %v", err)
	}

	write(t, filepath.Join(real, "app"), valid)

	got, err := Discover(Options{
		AnalysisRoot:   link, // reached through the symlink
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: filepath.Join(link, "app")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("no configuration selected through a symlinked analysis root")
	}
	if got.Path != "app/.depmag.json" {
		t.Errorf("path = %q, want app/.depmag.json; the root was compared "+
			"unresolved, so the file looked as though it escaped", got.Path)
	}
}

func TestDeclaredRulesKeepCanonicalOrder(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	// The keys are inverted deliberately. With first_party written first, an
	// implementation that preserved key order would pass too, and the test
	// would not distinguish canonical order from file order (spec §4.6).
	write(t, mod, `{"ownership":{"external":["c.com/*"],"first_party":["a.com/*","b.com/*"]}}`)
	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []model.OwnershipRule{
		{Class: "first_party", Pattern: "a.com/*"},
		{Class: "first_party", Pattern: "b.com/*"},
		{Class: "external", Pattern: "c.com/*"},
	}
	for i := range want {
		if got.DeclaredRules[i] != want[i] {
			t.Errorf("rule %d = %+v, want %+v", i, got.DeclaredRules[i], want[i])
		}
	}
}

// A directory whose name begins with `..` is inside the analysis root, so a
// configuration under it keeps its path, in the record and in the locator
// (DEFECTS.md D24).
func TestADotDotPrefixedDirectoryIsInsideTheRoot(t *testing.T) {
	t.Run("recorded path", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "..cache", "app")
		write(t, mod, valid)
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Path != "..cache/app/.depmag.json" {
			t.Errorf("path = %q, want ..cache/app/.depmag.json", got.Path)
		}
	})

	// Outside the root, an invalid file is named by the full sha256 of the
	// bytes read, the digest §4.6 defines, and not by anything derived from
	// where it sits (DEFECTS.md D29).
	t.Run("--config locator", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		inside := write(t, filepath.Join(root, "..cache"), "{")
		outside := write(t, base, "{")
		sum := sha256.Sum256([]byte("{"))
		// A wrong locator could hold the test's own directory, in either
		// spelling, so a failure prints the error with it replaced.
		linkless, err := filepath.EvalSymlinks(base)
		if err != nil {
			t.Fatal(err)
		}
		local := strings.NewReplacer(linkless, "<base>", base, "<base>")
		for _, tc := range []struct{ name, path, want, not string }{
			{"inside the root", inside, "--config:..cache/.depmag.json:", ""},
			{"outside the root", outside, "--config:" + hex.EncodeToString(sum[:]) + ": ", "--config:../"},
		} {
			_, err := Discover(Options{AnalysisRoot: root, Explicit: tc.path})
			got := local.Replace(fmt.Sprint(err))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s: got %s, want %q", tc.name, got, tc.want)
			}
			if tc.not != "" && err != nil && strings.Contains(err.Error(), tc.not) {
				t.Errorf("%s: the configuration was named by path: %s", tc.name, got)
			}
		}
	})
}

// An explicit configuration outside the analysis root that DepMag has not
// read, or could not read, has no digest to be named by. It is named by the
// file name typed after --config, with a space, so that it does not read as a
// file at the analysis root; inside the root the relative path names it, read
// or not (DEFECTS.md D29).
func TestAnUnreadExplicitConfigurationIsNamedByItsFileName(t *testing.T) {
	// failRead makes every read fail as os.ReadFile does, with a *PathError
	// carrying the real path, and counts the reads.
	failRead := func(t *testing.T) *int {
		t.Helper()
		reads := 0
		original := readFile
		readFile = func(name string) ([]byte, error) {
			reads++
			return nil, &os.PathError{Op: "open", Path: name, Err: os.ErrPermission}
		}
		t.Cleanup(func() { readFile = original })
		return &reads
	}

	t.Run("unreadable, outside the root", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, "c.json"), []byte(valid), 0o644); err != nil {
			t.Fatal(err)
		}
		failRead(t)
		// Typed relative to the analysis root: the name is the file name of
		// the argument, not the argument.
		_, err := Discover(Options{AnalysisRoot: root, Explicit: filepath.Join("..", "c.json")})
		if err == nil || err.Error() != "--config c.json: permission denied" {
			t.Fatalf("got %v, want %q", err, "--config c.json: permission denied")
		}
		if !errors.Is(err, os.ErrPermission) {
			t.Errorf("the read error is no longer wrapped: %v", err)
		}
	})

	t.Run("unreadable, inside the root: the relative path, unchanged", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "sub"), valid)
		failRead(t)
		_, err := Discover(Options{AnalysisRoot: root, Explicit: filepath.Join("sub", FileName)})
		if err == nil || !strings.HasPrefix(err.Error(), "--config:sub/.depmag.json: ") {
			t.Fatalf("got %v, want the relative locator", err)
		}
	})

	// A conflict is reported before either file is read. A named pipe passes
	// explicitCandidate's existence check, so a read on this path could block;
	// the zero-read assertion guards that, without a real pipe.
	t.Run("conflict, --config outside the root", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		ext := filepath.Join(base, "c.json")
		if err := os.WriteFile(ext, []byte(valid), 0o644); err != nil {
			t.Fatal(err)
		}
		reads := failRead(t)
		_, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       ext,
		})
		var conflict *ConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("got %v, want a conflict", err)
		}
		want := []string{"--config c.json", "module:example.com/app:" + FileName}
		if strings.Join(conflict.Locators, "|") != strings.Join(want, "|") {
			t.Errorf("locators = %q, want %q", conflict.Locators, want)
		}
		if *reads != 0 {
			t.Errorf("a configuration was read %d times before the conflict was reported", *reads)
		}
	})

	t.Run("conflict, --config inside the root: the relative path, unchanged", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		other := write(t, filepath.Join(root, "other"), valid)
		reads := failRead(t)
		_, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       other,
		})
		var conflict *ConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("got %v, want a conflict", err)
		}
		want := []string{"--config:other/" + FileName, "module:example.com/app:" + FileName}
		if strings.Join(conflict.Locators, "|") != strings.Join(want, "|") {
			t.Errorf("locators = %q, want %q", conflict.Locators, want)
		}
		if *reads != 0 {
			t.Errorf("a configuration was read %d times before the conflict was reported", *reads)
		}
	})
}

// An explicit configuration explicitCandidate cannot accept is named as §4.6
// names a configuration: inside the analysis root by its locator,
// --config:<relative path>; outside it by the file name typed, after a space,
// as before. Where the full path resolves, the side of the root is judged by
// where it resolves to; where it does not, by the cleaned path, the argument
// joined to the analysis root (DEFECTS.md N5).
func TestAnExplicitConfigurationThatCannotBeAcceptedIsNamedByItsLocator(t *testing.T) {
	// layout makes base/root, the analysis root, with root/c.json a file,
	// root/d a directory, base/c.json and base/out/ outside it, and
	// root/link a link to base/out.
	layout := func(t *testing.T) (base, root string) {
		t.Helper()
		base = t.TempDir()
		root = filepath.Join(base, "root")
		for _, d := range []string{filepath.Join(root, "d"), filepath.Join(base, "out")} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		for _, f := range []string{filepath.Join(root, "c.json"), filepath.Join(base, "c.json")} {
			if err := os.WriteFile(f, []byte(valid), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(filepath.Join(base, "out"), filepath.Join(root, "link")); err != nil {
			t.Skipf("cannot make a symbolic link here: %v", err)
		}
		return base, root
	}
	discover := func(t *testing.T, root, explicit string) error {
		t.Helper()
		got, err := Discover(Options{AnalysisRoot: root, Explicit: explicit})
		if err == nil {
			t.Fatalf("--config %s: want an error, got %+v", explicit, got)
		}
		return err
	}

	// The four messages, each inside the root and outside it. Typed
	// relative to the analysis root, as the CLI passes the argument.
	for _, tc := range []struct {
		name, typed, want string
	}{
		{"missing, inside", "nope.json", "--config:nope.json: no such file"},
		{"missing, inside, in a directory", filepath.Join("d", "nope.json"), "--config:d/nope.json: no such file"},
		{"missing, outside", filepath.Join("..", "nope.json"), "--config nope.json: no such file"},
		{"a directory, inside", "d", "--config:d is a directory, not a configuration"},
		{"a directory, outside", filepath.Join("..", "out"), "--config out is a directory, not a configuration"},
		// A typed path that leaves the root and comes back is judged where
		// it lands; one that leaves it is outside, whatever its spelling.
		{"missing, a ../ path that returns", filepath.Join("d", "..", "nope.json"), "--config:nope.json: no such file"},
		{"missing, a ../ path that leaves", filepath.Join("d", "..", "..", "nope.json"), "--config nope.json: no such file"},
		// Resolves: judged by where it resolves to, outside, so the file
		// name typed, though the link sits inside the root.
		{"a link inside to a directory outside", "link", "--config link is a directory, not a configuration"},
		// Does not fully resolve: judged by the cleaned path, inside, though
		// its parent resolves outside the root.
		{"missing, under that link", filepath.Join("link", "missing.json"), "--config:link/missing.json: no such file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, root := layout(t)
			if err := discover(t, root, tc.typed); err.Error() != tc.want {
				t.Errorf("--config %s: got %q, want %q", tc.typed, err, tc.want)
			}
		})
	}

	// Typed absolutely: an absolute argument is cleaned, not joined.
	t.Run("missing, absolute, inside", func(t *testing.T) {
		_, root := layout(t)
		real, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatal(err)
		}
		err = discover(t, root, filepath.Join(real, "d", ".", "nope.json"))
		if want := "--config:d/nope.json: no such file"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
	})
	t.Run("a directory, absolute, outside", func(t *testing.T) {
		base, root := layout(t)
		err := discover(t, root, filepath.Join(base, "out"))
		if want := "--config out is a directory, not a configuration"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
	})

	// The analysis root given through a link to it, as a run from a
	// symlinked checkout gives it (DEFECTS.md D70, finding F1 of its review).
	// A path that does not resolve is inside when it lies under either
	// spelling of the root, the one given or the canonical one, and outside
	// under any third spelling, by rule.
	spellings := func(t *testing.T) (alias, other string) {
		t.Helper()
		base, root := layout(t)
		alias, other = filepath.Join(base, "alias"), filepath.Join(base, "other")
		for _, l := range []string{alias, other} {
			if err := os.Symlink(root, l); err != nil {
				t.Skipf("cannot make a symbolic link here: %v", err)
			}
		}
		return alias, other
	}
	t.Run("missing, absolute, through the root as given", func(t *testing.T) {
		alias, _ := spellings(t)
		err := discover(t, alias, filepath.Join(alias, "d", "nope.json"))
		if want := "--config:d/nope.json: no such file"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
	})
	t.Run("missing, absolute, through a third spelling of the root", func(t *testing.T) {
		alias, other := spellings(t)
		err := discover(t, alias, filepath.Join(other, "nope.json"))
		if want := "--config nope.json: no such file"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
	})
	t.Run("missing, relative, leaving the root given through a link", func(t *testing.T) {
		// A relative argument is joined to the directory the analysis root
		// resolves to, not to the root as given. With the root given as
		// base/elsewhere/alias -> base/root, "../alias/nope.json" lands at
		// base/alias/nope.json, under neither spelling, so it is named by
		// its file name, though joined to the root as given it would be
		// inside; "../root/nope.json" lands inside the resolved root.
		base, root := layout(t)
		alias := filepath.Join(base, "elsewhere", "alias")
		if err := os.MkdirAll(filepath.Dir(alias), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(root, alias); err != nil {
			t.Skipf("cannot make a symbolic link here: %v", err)
		}
		err := discover(t, alias, filepath.Join("..", "alias", "nope.json"))
		if want := "--config nope.json: no such file"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
		err = discover(t, alias, filepath.Join("..", "root", "nope.json"))
		if want := "--config:nope.json: no such file"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
	})
	t.Run("resolution fails, through the root as given", func(t *testing.T) {
		alias, _ := spellings(t)
		refused := errors.New("resolution refused")
		original := evalSymlinks
		evalSymlinks = func(string) (string, error) { return "", refused }
		t.Cleanup(func() { evalSymlinks = original })
		err := discover(t, alias, filepath.Join(alias, "c.json"))
		if want := "--config:c.json: resolution refused"; err.Error() != want {
			t.Errorf("got %q, want %q", err, want)
		}
	})

	// The stat fails for a reason other than absence: a path through a
	// regular file. The operating system's error follows whole, as §4.6
	// permits.
	for _, tc := range []struct{ name, typed, want string }{
		{"stat fails, inside", filepath.Join("c.json", "x"), "--config:c.json/x: "},
		{"stat fails, outside", filepath.Join("..", "c.json", "x"), "--config x: "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, root := layout(t)
			err := discover(t, root, tc.typed)
			if !strings.HasPrefix(err.Error(), tc.want) || !strings.HasSuffix(err.Error(), "not a directory") {
				t.Errorf("got %q, want %q, then the stat error", err, tc.want)
			}
			if errors.Is(err, os.ErrNotExist) {
				t.Errorf("the stat error is reported as absence: %v", err)
			}
		})
	}

	// The resolution fails after the stat succeeded. The filesystem cannot
	// be made to do that without a race, since a dangling link fails at the
	// stat, so the resolution is replaced.
	for _, tc := range []struct{ name, typed, want string }{
		{"resolution fails, inside", "c.json", "--config:c.json: resolution refused"},
		{"resolution fails, outside", filepath.Join("..", "c.json"), "--config c.json: resolution refused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, root := layout(t)
			refused := errors.New("resolution refused")
			original := evalSymlinks
			evalSymlinks = func(string) (string, error) { return "", refused }
			t.Cleanup(func() { evalSymlinks = original })
			err := discover(t, root, tc.typed)
			if err.Error() != tc.want || !errors.Is(err, refused) {
				t.Errorf("got %q, want %q wrapping the resolution's error", err, tc.want)
			}
		})
	}
}

func TestExplicitFailures(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ name, path, want string }{
		{"missing", filepath.Join(root, "nope.json"), "no such file"},
		{"a directory", root, "is a directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Discover(Options{AnalysisRoot: root, Explicit: tc.path})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// A discovered configuration whose permissions forbid reading it is an error
// too, naming its locator and the cause. Apart from TestDiscoveredFailuresAreErrors
// because the wrapped read error prints the file's absolute path, which that
// test refuses: DEFECTS.md D27, open on O8. The file is in a directory the
// test owns, and its mode is restored on cleanup, so a failed test leaves
// nothing unreadable behind.
func TestADiscoveredConfigThatCannotBeReadIsAnError(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	file := write(t, mod, valid)
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(file, 0o644) })
	if f, err := os.Open(file); err == nil {
		f.Close()
		t.Skip("a file with mode 000 is still readable here (running as root?); the unreadable case cannot be made")
	}
	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err == nil {
		t.Fatalf("want an error, got %+v", got)
	}
	if !strings.Contains(err.Error(), "module:example.com/app:"+FileName) || !errors.Is(err, os.ErrPermission) {
		t.Errorf("diagnostic must name the candidate and the permission failure: %v", err)
	}
}
