package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// configured is a copy of testdata/vendorplain, whose ./cmd/v has one direct
// root, corp.example/auth, and no configuration, for a test to write one in.
func configured(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "root")
	if err := os.CopyFS(root, os.DirFS(fixtureDir(t, "vendorplain"))); err != nil {
		t.Fatal(err)
	}
	return root
}

// A configuration that is not one exits 2 with nothing on standard output, and
// is named by the locator §4.6 gives it on each route: a discovered
// .depmag.json by its module, and --config by its path inside the analysis
// root and by its digest outside. Every refused document is in
// internal/ownership's table; here are some of them, through the command.
func TestAMalformedConfigurationExitsTwoWithNoOutput(t *testing.T) {
	const rule = `"ownership":{"first_party":["corp.example/*"]}`
	for name, body := range map[string]string{
		"text after the object":    `{` + rule + `} trailing`,
		"a second value":           `{` + rule + `} {}`,
		"null":                     "null\n",
		"null for a list":          `{"ownership":{"external":null}}`,
		"a key twice":              `{"ownership":{},` + rule + `}`,
		"a key in another case":    `{` + strings.Replace(rule, "first_party", "First_Party", 1) + `}`,
		"a byte that is not UTF-8": `{` + strings.Replace(rule, "example", "\xff", 1) + `}`,
	} {
		t.Run(name, func(t *testing.T) {
			root := configured(t)
			t.Chdir(root)
			outside := filepath.Join(filepath.Dir(root), "c.json")
			for _, f := range []string{"c.json", outside} {
				if err := os.WriteFile(f, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			refused := func(locator string, args ...string) {
				t.Helper()
				got, out, stderr := drRuns(append(append([]string{"surface"}, args...), "./cmd/v"))
				if got != exitError || out != "" ||
					!strings.HasPrefix(stderr, "depmag: "+locator+": not a valid configuration: ") {
					t.Errorf("%v: exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and %s named",
						args, got, out, stderr, exitError, locator)
				}
			}
			sum := sha256.Sum256([]byte(body))
			refused("--config:c.json", "--config", "c.json")
			refused("--config:"+hex.EncodeToString(sum[:]), "--config", outside)
			if err := os.Rename("c.json", ".depmag.json"); err != nil {
				t.Fatal(err)
			}
			refused("module:example.com/vend:.depmag.json")
			refused("module:example.com/vend:.depmag.json", "--json")
		})
	}
}

// The nearest documents still select the file and apply what it states.
func TestAConfigurationNearARefusedOneIsStillApplied(t *testing.T) {
	for _, tc := range []struct{ name, body, declared string }{
		{"whitespace after the object", `{"ownership":{"first_party":["corp.example/*"]}}` + " \t\r\n\n",
			`[{"class":"first_party","pattern":"corp.example/*"}]`},
		{"no ownership", `{}`, `[]`},
		{"no lists", `{"ownership":{}}`, `[]`},
		{"empty lists", `{"ownership":{"first_party":[],"external":[]}}`, `[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(configured(t))
			if err := os.WriteFile(".depmag.json", []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			got, out, stderr := drRuns([]string{"surface", "--json", "./cmd/v"})
			if got != exitOK || stderr != "" {
				t.Fatalf("exit %d, stderr\n%s", got, stderr)
			}
			var doc struct {
				Config *struct {
					Path          string          `json:"path"`
					DeclaredRules json.RawMessage `json:"declared_rules"`
				} `json:"config"`
			}
			if err := json.Unmarshal([]byte(out), &doc); err != nil {
				t.Fatal(err)
			}
			if doc.Config == nil || doc.Config.Path != ".depmag.json" {
				t.Fatalf("config = %+v, want .depmag.json reported as selected", doc.Config)
			}
			if rules := strings.Join(strings.Fields(string(doc.Config.DeclaredRules)), ""); rules != tc.declared {
				t.Errorf("declared_rules = %s, want %s", rules, tc.declared)
			}
		})
	}
}

// Every command's usage says where a relative --config starts, and the flag's
// own line stays the one §6.1 lists.
func TestTheUsageSaysWhereARelativeConfigStarts(t *testing.T) {
	for name := range commands {
		got, out, stderr := drRuns([]string{name, "-h"})
		if got != exitError || out != "" {
			t.Errorf("%s -h: exit %d, stdout %q", name, got, out)
		}
		if !strings.Contains(stderr, "  -config string\n    \townership configuration file\n  -") {
			t.Errorf("%s -h: the flag's line is not §6.1's alone:\n%s", name, stderr)
		}
		if said := strings.Join(strings.Fields(stderr), " "); !strings.Contains(said,
			"A relative --config path starts at the analysis root, not at the directory you run in. "+
				"The analysis root is the directory that holds the go.work in use or, "+
				"where none is in use, the main module's go.mod.") {
			t.Errorf("%s -h does not say where a relative --config starts:\n%s", name, stderr)
		}
	}
}
