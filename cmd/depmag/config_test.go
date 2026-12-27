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

// A relative --config that names no file from the analysis root gets a second
// line where the same argument, given as the absolute path it has from the
// working directory, would select a file. The first line is §4.6's, unchanged.
//
// Each case is run again as the hint says, with that absolute path, and the
// hint is right only if this selects a file. The cases without a hint are the
// nearest ones: nothing is there, or what is there would be refused.
func TestAMissingRelativeConfigIsHintedAtFromTheWorkingDirectory(t *testing.T) {
	const (
		declaring = `{"ownership":{"first_party":["corp.example/*"]}}`
		hint      = "hint: the argument does name a file, c.json, from the directory you ran in, " +
			"but a relative --config starts at the analysis root; to select that file, " +
			"give --config its absolute path\n"
		noSuch = "depmag: --config:c.json: no such file\n"
	)
	for _, tc := range []struct {
		name   string
		files  map[string]string // below the folder that holds the analysis root, root
		links  map[string]string // a link there, to a file or a folder there
		dir    string            // a folder made there
		in     string            // the working directory, below root; cmd/v when empty
		config string            // c.json when empty
		first  string            // the error line; noSuch when empty
		hinted bool
	}{
		{name: "in the working directory", files: map[string]string{"root/cmd/v/c.json": declaring}, hinted: true},
		{name: "below the working directory", files: map[string]string{"root/cmd/v/conf/c.json": declaring},
			config: "conf/c.json", first: "depmag: --config:conf/c.json: no such file\n", hinted: true},
		{name: "outside the analysis root as §4.6 reads it", files: map[string]string{"root/cmd/c.json": declaring},
			config: "../c.json", first: "depmag: --config c.json: no such file\n", hinted: true},

		// A link to a file is the file, by the name typed.
		{name: "a linked file", files: map[string]string{"far/other.json": declaring},
			links: map[string]string{"root/cmd/v/c.json": "far/other.json"}, hinted: true},
		// The discovered file, given by its absolute path, is no conflict.
		{name: "a link to the discovered configuration", files: map[string]string{"root/.depmag.json": declaring},
			links: map[string]string{"root/cmd/v/c.json": "root/.depmag.json"}, hinted: true},

		{name: "no such file there either"},
		{name: "a folder of that name there", dir: "root/cmd/v/c.json"},
		{name: "a file there that is not a configuration", files: map[string]string{"root/cmd/v/c.json": "null"}},
		{name: "a file there with a malformed pattern",
			files: map[string]string{"root/cmd/v/c.json": `{"ownership":{"external":["*"]}}`}},
		{name: "a file there beside a discovered configuration",
			files: map[string]string{"root/cmd/v/c.json": declaring, "root/.depmag.json": declaring}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := configured(t)
			base := filepath.Dir(root)
			writeFiles(t, base, tc.files)
			for at, to := range tc.links {
				link(t, filepath.Join(base, to), filepath.Join(base, at))
			}
			if tc.dir != "" {
				if err := os.MkdirAll(filepath.Join(base, tc.dir), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if tc.config == "" {
				tc.config = "c.json"
			}
			if tc.first == "" {
				tc.first = noSuch
			}
			if tc.in == "" {
				tc.in = "cmd/v"
			}
			wd := filepath.Join(root, tc.in)
			t.Chdir(wd)
			run := func(config string) (int, string, string) {
				return drRuns([]string{"surface", "--config", config, "example.com/vend/cmd/v"})
			}

			want := tc.first
			if tc.hinted {
				want += hint
			}
			if got, out, stderr := run(tc.config); got != exitError || out != "" || stderr != want {
				t.Errorf("exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and\n%s", got, out, stderr, exitError, want)
			}
			got, out, stderr := run(wd + "/" + tc.config)
			if selected := got == exitOK && strings.Contains(out, "\n  ownership configuration selected: "); selected != tc.hinted {
				t.Errorf("the absolute path: exit %d, stderr\n%s\nselected %v, want %v, as hinted", got, stderr, selected, tc.hinted)
			}
		})
	}

	// Runs with nothing to hint at: from the analysis root, where the argument
	// starts where the user is, also when that folder is reached through a link;
	// and where the analysis root has something of that name, so that no file is
	// missing, although the absolute path would select one.
	for _, tc := range []struct{ name, in, config, want string }{
		{"run from the analysis root", "root", "c.json", noSuch},
		{"run from the analysis root through a link", "to-root", "c.json", noSuch},
		{"a folder at the analysis root", "root/cmd/v", "folder.json",
			"depmag: --config:folder.json is a directory, not a configuration\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := configured(t)
			base := filepath.Dir(root)
			writeFiles(t, base, map[string]string{"root/folder.json/keep": "", "root/cmd/v/folder.json": declaring})
			link(t, root, filepath.Join(base, "to-root"))
			t.Chdir(filepath.Join(base, tc.in))
			if got, out, stderr := drRuns([]string{"surface", "--config", tc.config, "example.com/vend/cmd/v"}); got != exitError || out != "" || stderr != tc.want {
				t.Errorf("exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and\n%s", got, out, stderr, exitError, tc.want)
			}
		})
	}
	// Which file a path selects that goes through a link and then up is not
	// asserted here, whether --config is given it relative or absolute. This is:
	// no hint names a file that the absolute path does not select, and none is
	// given from the analysis root.
	for _, tc := range []struct{ name, file, link, to, in, config string }{
		{"up from a link, a file where the link leads", "far/c.json", "root/cmd/v/link", "far/in", "root/cmd/v", "link/../c.json"},
		{"up from a link, a file beside the link", "root/cmd/v/c.json", "root/cmd/v/link", "far/in", "root/cmd/v", "link/../c.json"},
		{"up from a linked folder, a file where the link leads", "root/cmd/c.json", "root/x/link", "root/cmd/v", "root/x/link", "../c.json"},
		{"up from a linked folder, a file beside the link", "root/x/c.json", "root/x/link", "root/cmd/v", "root/x/link", "../c.json"},
		{"up from a link at the analysis root", "far/c.json", "root/link", "far/in", "root", "link/../c.json"},
		{"up from a link at the analysis root, reached through a link", "far/c.json", "root/link", "far/in", "to-root", "link/../c.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := configured(t)
			base := filepath.Dir(root)
			writeFiles(t, base, map[string]string{tc.file: declaring, "far/in/keep": "", "root/x/keep": ""})
			link(t, filepath.Join(base, tc.to), filepath.Join(base, tc.link))
			link(t, root, filepath.Join(base, "to-root"))
			wd := filepath.Join(base, tc.in)
			t.Chdir(wd)
			run := func(config string) (int, string, string) {
				return drRuns([]string{"surface", "--config", config, "example.com/vend/cmd/v"})
			}
			_, _, stderr := run(tc.config)
			if !strings.Contains(stderr, "hint") {
				return
			}
			if tc.in == "root" || tc.in == "to-root" {
				t.Errorf("a hint from the analysis root:\n%s", stderr)
			}
			if got, out, abs := run(wd + "/" + tc.config); got != exitOK || !strings.Contains(out, "\n  ownership configuration selected: ") {
				t.Errorf("the hint\n%s\nnames a file that the absolute path does not select: exit %d, stderr\n%s", stderr, got, abs)
			}
		})
	}
	// A member of a workspace is the usual folder that is a module's root and
	// not the analysis root. Here the file is also the one discovered.
	t.Run("in a member of a workspace", func(t *testing.T) {
		root := t.TempDir()
		writeFiles(t, root, map[string]string{"go.work": "go 1.24\n\nuse ./a\n", "a/go.mod": "module example.com/a\n\ngo 1.24\n",
			"a/a.go": "package a\n", "a/.depmag.json": declaring})
		t.Chdir(filepath.Join(root, "a"))
		want := "depmag: --config:.depmag.json: no such file\n" + strings.Replace(hint, "c.json", ".depmag.json", 1)
		if got, out, stderr := drRuns([]string{"surface", "--config", ".depmag.json", "."}); got != exitError || out != "" || stderr != want {
			t.Errorf("exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and\n%s", got, out, stderr, exitError, want)
		}
		got, out, stderr := drRuns([]string{"surface", "--config", filepath.Join(root, "a", ".depmag.json"), "."})
		if got != exitOK || !strings.Contains(out, "\n  ownership configuration selected: a/.depmag.json\n") {
			t.Errorf("the absolute path: exit %d, stderr\n%s\nstdout\n%s\nwant a/.depmag.json selected", got, stderr, out)
		}
	})
	t.Run("in every command", func(t *testing.T) {
		root := configured(t)
		writeFiles(t, root, map[string]string{"cmd/v/c.json": declaring})
		t.Chdir(filepath.Join(root, "cmd", "v"))
		for _, args := range [][]string{
			{"surface", "--json", "--config", "c.json", "."},
			{"impact", "--config", "c.json", ".", "corp.example/auth"},
			{"who", "--config", "c.json", ".", "corp.example/auth"},
		} {
			if got, out, stderr := drRuns(args); got != exitError || out != "" || stderr != noSuch+hint {
				t.Errorf("%v: exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and\n%s", args, got, out, stderr, exitError, noSuch+hint)
			}
		}
	})
	// Where both files exist the analysis root's is selected, and nothing is
	// said of the other.
	t.Run("both files exist", func(t *testing.T) {
		root := configured(t)
		writeFiles(t, root, map[string]string{"c.json": `{}`, "cmd/v/c.json": declaring})
		t.Chdir(filepath.Join(root, "cmd", "v"))
		got, out, stderr := drRuns([]string{"surface", "--config", "c.json", "."})
		if got != exitOK || stderr != "" || !strings.Contains(out, "\n  ownership configuration selected: c.json\n") {
			t.Errorf("exit %d, stderr\n%s\nstdout\n%s\nwant c.json selected and nothing on standard error", got, stderr, out)
		}
	})
	// An absolute argument starts nowhere else. A file is there under the working
	// directory followed by the whole argument, and it is not named.
	t.Run("an absolute argument", func(t *testing.T) {
		root := configured(t)
		missing := filepath.Join(root, "c.json")
		wd := filepath.Join(root, "cmd", "v")
		writeFiles(t, wd, map[string]string{"c.json": declaring, missing: declaring})
		t.Chdir(wd)
		if got, out, stderr := drRuns([]string{"surface", "--config", missing, "."}); got != exitError || out != "" || stderr != noSuch {
			t.Errorf("exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and\n%s", got, out, stderr, exitError, noSuch)
		}
	})
}
