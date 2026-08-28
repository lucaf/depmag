package ownership

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// §11: a configuration declaring nothing -> config present, declared_rules
// present as [].
//
// Asserted on the bytes, not on the length. A nil slice has length zero and
// still serialises as null, which is exactly the confusion the emission rule
// exists to remove, and a `omitempty` tag makes the field vanish altogether.
func TestDeclaredRulesEmitsAnEmptyListNotNull(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	write(t, mod, `{"ownership":{"first_party":[],"external":[]}}`)

	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("a configuration that declares nothing is still a configuration")
	}
	if got.DeclaredRules == nil {
		t.Error("DeclaredRules is nil; it must be an empty slice so it cannot serialise as null")
	}

	blob, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(blob), `"declared_rules":[]`) {
		t.Errorf("want declared_rules as an empty list, got %s", blob)
	}
	if strings.Contains(string(blob), `"declared_rules":null`) {
		t.Errorf("declared_rules serialised as null: %s", blob)
	}
}

// An absent configuration is still absent: emitting [] is about a file that
// declares nothing, not about there being no file.
func TestNoConfigurationIsStillNoConfiguration(t *testing.T) {
	root := t.TempDir()
	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: root}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("want nil for no configuration, got %+v", got)
	}
}

// §11: the same pattern text twice within a class -> rejected at discovery,
// not a classification finding.
//
// The diagnostic is asserted because the one that shipped read "appears under
// both first_party and first_party", which describes a contradiction the file
// does not contain: within one class a repeated pattern is a duplicate.
func TestDuplicatePatternDiagnosticsNameWhatIsWrong(t *testing.T) {
	cases := []struct {
		name string
		file string
		want []string
	}{
		{
			name: "within one class",
			file: `{"ownership":{"first_party":["a.com/*","a.com/*"]}}`,
			want: []string{`"a.com/*"`, "twice", "first_party"},
		},
		{
			name: "across the two classes",
			file: `{"ownership":{"first_party":["a.com/*"],"external":["a.com/*"]}}`,
			want: []string{`"a.com/*"`, "first_party", "external", "contradicts"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mod := filepath.Join(root, "app")
			write(t, mod, tc.file)

			_, err := Discover(Options{
				AnalysisRoot:   root,
				MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			})
			if err == nil {
				t.Fatal("a duplicated pattern must be rejected at discovery")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("diagnostic %q does not mention %s", err.Error(), w)
				}
			}
		})
	}
}

// Duplicate rejection belongs to discovery, so it never reaches classification
// and can never appear as an overlap finding.
func TestDuplicateIsNotAnOverlapFinding(t *testing.T) {
	c, err := Classify(Input{
		Modules: []model.Module{versioned("a.com/x", "v1.0.0")},
		Matched: matched(),
		Rules: []model.OwnershipRule{
			rule("first_party", "a.com/*"),
			rule("first_party", "a.com/x"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range c.Findings.Overlapping {
		for i, r := range o.Rules {
			for j, s := range o.Rules {
				if i != j && r == s {
					t.Errorf("an overlap names the same rule twice: %+v", o)
				}
			}
		}
	}
}
