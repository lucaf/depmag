package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The expectations in this file are ADR-0008's, hand-derived there from the
// fixtures' sources (AC2-AC6) or from the new fixtures' structures (AC1), and
// written here as full package paths. None was read off this build. The
// flag-off output each comparison starts from is this build's, and is the
// committed baseline's where the baseline holds the case
// (TestWhoDefaultOutputMatchesTheBaseline).

// allPathsCase is one `who --all-paths` case with owners: the directory it
// runs in, `who`'s arguments without --all-paths and --json, and each owner's
// listed paths, in order.
type allPathsCase struct {
	name string
	dir  string                  // under internal/collect/testdata
	copy func(*testing.T) string // or an owned directory built by the test
	args []string
	want map[string][][]string // root -> its paths, in §8.4's order

	// several is the removal sentence a complete result with one owner and
	// more than one listed path prints in place of the sole-owned one, as the
	// screen wraps it; "" where the condition is worded as without the flag.
	several string
	// sole is the sentence it takes the place of; "" for a module subject,
	// whose sentence is soleSentences'.
	sole string
}

func severalSentence(root string) string {
	return "  Under the current graph, every listed path from " + root + " to this\n" +
		"  module must be eliminated before it becomes unreachable from the selected\n" +
		"  target.\n"
}

var allPathsCases = []allPathsCase{
	// AC1, deadf0: two owners, each with one path; nothing through the diamond.
	{name: "deadf0", dir: "deadf0", args: []string{"--module", "./cmd/app", "corp.example/y"},
		want: map[string][][]string{
			"corp.example/r": {{"corp.example/r", "corp.example/y"}},
			"corp.example/s": {{"corp.example/s", "corp.example/y"}},
		}},
	// AC1, the amended diamond: one owner, three paths, the shortest first.
	{name: "diamond", dir: "diamond", args: []string{"--module", "./cmd/app", "corp.example/y"},
		want: map[string][][]string{
			"corp.example/a": {
				{"corp.example/a", "corp.example/a/d", "corp.example/y"},
				{"corp.example/a", "corp.example/a/b", "corp.example/a/d", "corp.example/y"},
				{"corp.example/a", "corp.example/a/c", "corp.example/a/d", "corp.example/y"},
			},
		}, several: severalSentence("corp.example/a")},
	// The same paths for a package subject, which both sentences name as one.
	{name: "diamond package", dir: "diamond", args: []string{"--package", "./cmd/app", "corp.example/y"},
		want: map[string][][]string{
			"corp.example/a": {
				{"corp.example/a", "corp.example/a/d", "corp.example/y"},
				{"corp.example/a", "corp.example/a/b", "corp.example/a/d", "corp.example/y"},
				{"corp.example/a", "corp.example/a/c", "corp.example/a/d", "corp.example/y"},
			},
		}, sole: solePackageSentence,
		several: "  Under the current graph, every listed path from corp.example/a to this\n" +
			"  package must be eliminated before it becomes unreachable from the selected\n" +
			"  target.\n"},
	// AC2.1: a path through another root's head.
	{name: "edgeremoval", dir: "edgeremoval", args: []string{"--module", "./cmd/app", "corp.example/c"},
		want: map[string][][]string{
			"corp.example/a": {{"corp.example/a", "corp.example/c"}},
			"corp.example/b": {{"corp.example/b", "corp.example/a", "corp.example/c"}},
		}},
	// AC2.2: --tests=only, unprojected; r's path ends at the runtime package m.
	{name: "onlyrows only", dir: "onlyrows/app",
		args: []string{"--tests=only", "--module", "./lib", "corp.example/m"}, want: onlyrowsPaths},
	// AC2.2's comparison: the same paths under --tests=include.
	{name: "onlyrows include", dir: "onlyrows/app",
		args: []string{"--tests=include", "--module", "./lib", "corp.example/m"}, want: onlyrowsPaths},
	// AC2.3 and AC2.4's one-path counterpart: a local node inside the walk.
	{name: "localdownstream", dir: "localdownstream/app",
		args: []string{"--module", "./cmd/app", "corp.example/e"},
		want: map[string][][]string{
			"corp.example/x": {{"corp.example/x", "example.com/ld/tools", "corp.example/e"}},
		}},
	// AC2.4: complete, one owner, several listed paths.
	{name: "vendorplain", dir: "vendorplain", args: []string{"--module", "./cmd/v", "corp.example/auth"},
		want: map[string][][]string{
			"corp.example/auth": {{"corp.example/auth"}, {"corp.example/auth/jwt"}},
		}, several: severalSentence("corp.example/auth")},
	{name: "partialdepfixed ext2", dir: "partialdepfixed", args: []string{"--module", ".", "example.com/ext2"},
		want: map[string][][]string{
			"example.com/ext": {
				{"example.com/ext/p", "example.com/ext/q", "example.com/ext2/r"},
				{"example.com/ext/p", "example.com/ext/q", "example.com/ext2/s"},
			},
		}, several: severalSentence("example.com/ext")},
	// AC2.4's other one-path counterpart: two heads, two routes, one listed path.
	{name: "testmodes", dir: "testmodes",
		args: []string{"--tests=include", "--module", "./...", "corp.example/x"},
		want: map[string][][]string{"corp.example/x": {{"corp.example/x"}}}},
	// The §11 row "test-only route passing through a runtime package" on its
	// own graph: x [app.test] reaches tdep only through the first-party
	// app [app.test], so x is no owner and no path of x is listed.
	{name: "testmodes tdep only", dir: "testmodes",
		args: []string{"--tests=only", "--module", "./...", "corp.example/tdep"},
		want: map[string][][]string{"corp.example/tdep": {{"corp.example/tdep"}}}},
	// AC2.4: incomplete, one owner, several listed paths: still qualified.
	{name: "whoincomplete b only", copy: whoincompleteBOnly,
		args: []string{"--module", "./cmd/app", "corp.example/y"},
		want: map[string][][]string{
			"corp.example/b": {{"corp.example/b", "corp.example/y/p1"}, {"corp.example/b", "corp.example/y/p2"}},
		}},
	// AC3: zero-count owners keep their paths.
	{name: "onlysurvive", dir: "onlysurvive",
		args: []string{"--tests=only", "--package", "./app", "corp.example/m"},
		want: map[string][][]string{
			"corp.example/m": {{"corp.example/m"}},
			"corp.example/r": {{"corp.example/r", "corp.example/m"}},
		}},
	// AC4's count case and AC6's stop at the first subject node.
	{name: "partialdepfixed ext", dir: "partialdepfixed", args: []string{"--module", ".", "example.com/ext"},
		want: map[string][][]string{"example.com/ext": {{"example.com/ext/p"}}}},
	// AC4's layout example, and AC6's one owner with several routes beside another.
	{name: "whoincomplete module", dir: "whoincomplete/app", args: []string{"--module", "./cmd/app", "corp.example/y"},
		want: map[string][][]string{
			"corp.example/a": {{"corp.example/a", "corp.example/y/p1"}},
			"corp.example/b": {{"corp.example/b", "corp.example/y/p1"}, {"corp.example/b", "corp.example/y/p2"}},
		}},
	// AC5: variant identity, the merge, and printed-path order.
	{name: "variantorder", dir: "variantorder",
		args: []string{"--tests=include", "--module", "./a/...", "corp.example/z"},
		want: map[string][][]string{
			"corp.example/x": {
				{"corp.example/x", "corp.example/w", "example.com/vo/m", "corp.example/z/a"},
				{"corp.example/x", "corp.example/w", "zz.example/k", "corp.example/z/b"},
			},
			"corp.example/z": {{"corp.example/z/a"}, {"corp.example/z/b"}},
		}},
	// AC6: another head of the same owner.
	{name: "nested", dir: "nested", args: []string{"--module", "./cmd/app", "corp.example/y"},
		want: map[string][][]string{
			"corp.example/r": {{"corp.example/r/a", "corp.example/y"}, {"corp.example/r", "corp.example/r/a", "corp.example/y"}},
		}, several: severalSentence("corp.example/r")},
	// AC6: a package subject, with its kind named and auto-detected.
	{name: "whoincomplete package", dir: "whoincomplete/app",
		args: []string{"--package", "./cmd/app", "corp.example/y/p1"}, want: whoincompleteP1},
	{name: "whoincomplete package auto", dir: "whoincomplete/app",
		args: []string{"./cmd/app", "corp.example/y/p1"}, want: whoincompleteP1},
}

var onlyrowsPaths = map[string][][]string{
	"corp.example/a": {{"corp.example/a", "corp.example/m/p3"}},
	"corp.example/c": {{"corp.example/c", "corp.example/m/p1"}, {"corp.example/c", "corp.example/m/p3"}},
	"corp.example/r": {{"corp.example/r", "corp.example/m"}},
}

var whoincompleteP1 = map[string][][]string{
	"corp.example/a": {{"corp.example/a", "corp.example/y/p1"}},
	"corp.example/b": {{"corp.example/b", "corp.example/y/p1"}},
}

// whoincompleteBOnly is AC2.4's owned copy of whoincomplete, in which
// app/cmd/app/main.go imports only corp.example/b and example.com/wi/tools;
// it returns the copy's app directory. The committed fixture is not touched.
func whoincompleteBOnly(t *testing.T) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "whoincomplete")
	if err := os.CopyFS(dst, os.DirFS(fixtureDir(t, "whoincomplete"))); err != nil {
		t.Fatal(err)
	}
	main := "package main\n\nimport (\n\t\"corp.example/b\"\n\t\"example.com/wi/tools\"\n)\n\n" +
		"func main() { b.F(); tools.G() }\n"
	if err := os.WriteFile(filepath.Join(dst, "app", "cmd", "app", "main.go"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dst, "app")
}

func (c allPathsCase) where(t *testing.T) string {
	if c.copy != nil {
		return c.copy(t)
	}
	return fixtureDir(t, c.dir)
}

// runOK runs one invocation, which must exit 0 with nothing on stderr.
func runOK(t *testing.T, args ...string) string {
	t.Helper()
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitOK {
		t.Fatalf("%v: exit %d, want %d\nstderr: %s", args, got, exitOK, errb.String())
	}
	if errb.Len() != 0 {
		t.Errorf("%v wrote to stderr:\n%s", args, errb.String())
	}
	return out.String()
}

func decodeValue(t *testing.T, blob string) map[string]any {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(blob))
	d.UseNumber()
	var v map[string]any
	if err := d.Decode(&v); err != nil {
		t.Fatalf("decoding a document: %v\n%s", err, blob)
	}
	return v
}

// ownerPathsOf reads one owner's `paths` and `shortest_path` from a decoded
// owners payload.
func ownerPathsOf(t *testing.T, owner map[string]any) (paths [][]string, shortest []string, present bool) {
	t.Helper()
	strs := func(v any) []string {
		var out []string
		for _, s := range v.([]any) {
			out = append(out, s.(string))
		}
		return out
	}
	shortest = strs(owner["shortest_path"])
	raw, present := owner["paths"]
	if !present {
		return nil, shortest, false
	}
	for _, p := range raw.([]any) {
		paths = append(paths, strs(p))
	}
	return paths, shortest, true
}

// withoutAllPaths is a flag-on document with the two fields --all-paths adds
// removed: what §8.4 requires to equal the flag-off document exactly.
func withoutAllPaths(doc map[string]any) map[string]any {
	who := doc["who"].(map[string]any)
	delete(who, "paths_reported")
	for _, o := range who["owners"].([]any) {
		delete(o.(map[string]any), "paths")
	}
	return doc
}

// everyPathBlock is one owner's block on the flag-on screen, in P2's form.
func everyPathBlock(paths [][]string) string {
	var b strings.Builder
	b.WriteString("    every path:\n")
	for _, p := range paths {
		for i, pkg := range p {
			if i == 0 {
				b.WriteString("      " + pkg + "\n")
				continue
			}
			b.WriteString("        -> " + pkg + "\n")
		}
	}
	return b.String()
}

var ownerHeader = regexp.MustCompile(`^  (\S+)$`)

// expectedScreen is the flag-off screen with each owner's shortest-path block
// replaced by its expected every-path block, and the sole-owned sentence by
// the several-path one where the case says so: §6.4's "On the screen the flag
// changes only how each owner's paths are rendered and, in the one case
// below, the removal sentence".
func expectedScreen(t *testing.T, off string, c allPathsCase) string {
	t.Helper()
	lines := strings.SplitAfter(off, "\n")
	var b strings.Builder
	owner, replaced := "", 0
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if m := ownerHeader.FindStringSubmatch(strings.TrimSuffix(l, "\n")); m != nil {
			owner = m[1]
		}
		if l != "    shortest path:\n" {
			b.WriteString(l)
			continue
		}
		want, ok := c.want[owner]
		if !ok {
			t.Fatalf("the flag-off screen prints a path for %q, which the case has no paths for:\n%s", owner, off)
		}
		b.WriteString(everyPathBlock(want))
		replaced++
		for i+1 < len(lines) && strings.HasPrefix(lines[i+1], "      ") {
			i++
		}
	}
	if replaced != len(c.want) {
		t.Fatalf("the flag-off screen has %d path blocks, the case %d owners:\n%s", replaced, len(c.want), off)
	}
	out := b.String()
	if c.several != "" {
		var root string
		for r := range c.want {
			root = r
		}
		sole := c.sole
		if sole == "" {
			sole = soleSentences[root]
		}
		if sole == "" || strings.Count(out, sole) != 1 {
			t.Fatalf("the flag-off screen does not print the sole-owned sentence once:\n%s", off)
		}
		out = strings.Replace(out, sole, c.several, 1)
	}
	return out
}

// TestWhoAllPathsCases is ADR-0008 AC2-AC6 through run(), on every case with
// owners. For each, with and without --all-paths, in both formats:
//
//   - each owner's `paths` is exactly its hand-derived paths, in order, the
//     owners exactly the case's, and the payload carries paths_reported "all";
//   - §6.4's cross-checks: `paths` is non-empty, `shortest_path` is one of
//     them and as long as the first; equality with the first is not asserted;
//   - removing paths_reported and every `paths` leaves the flag-off document,
//     as a JSON value (AC4's exact values, which include the resolution, the
//     owners and their order, the counts, completeness and its boundaries,
//     requires_all_ownership_paths and every shortest_path);
//   - the flag-on screen is the flag-off screen with each owner's path block
//     replaced by its every-path block, in the document's order, and, where
//     the case is complete with one owner and several listed paths, the
//     sole-owned sentence replaced by the several-path one, byte for byte.
func TestWhoAllPathsCases(t *testing.T) {
	inheritNoGoflags(t)
	for _, c := range allPathsCases {
		t.Run(c.name, func(t *testing.T) {
			t.Chdir(c.where(t))
			with := func(flags ...string) []string {
				return append(append([]string{"who"}, flags...), c.args...)
			}
			docOff := decodeValue(t, runOK(t, with("--json")...))
			docOn := decodeValue(t, runOK(t, with("--json", "--all-paths")...))

			who := docOn["who"].(map[string]any)
			if who["answer"] != "owners" || who["paths_reported"] != "all" {
				t.Fatalf("answer %v, paths_reported %v; want owners and all", who["answer"], who["paths_reported"])
			}
			var roots []string
			for _, o := range who["owners"].([]any) {
				owner := o.(map[string]any)
				root := owner["root"].(string)
				roots = append(roots, root)
				paths, shortest, present := ownerPathsOf(t, owner)
				if !present {
					t.Errorf("%s carries no paths", root)
					continue
				}
				if !reflect.DeepEqual(paths, c.want[root]) {
					t.Errorf("%s: paths\n  %v\nwant\n  %v", root, paths, c.want[root])
				}
				member := slices.ContainsFunc(paths, func(p []string) bool { return slices.Equal(p, shortest) })
				if len(paths) == 0 || !member || len(shortest) != len(paths[0]) {
					t.Errorf("%s: shortest_path %v is not one of its paths %v as long as the first", root, shortest, paths)
				}
			}
			var wantRoots []string
			for r := range c.want {
				wantRoots = append(wantRoots, r)
			}
			slices.Sort(wantRoots)
			if !slices.Equal(roots, wantRoots) {
				t.Errorf("owners %v, want %v", roots, wantRoots)
			}
			if !reflect.DeepEqual(withoutAllPaths(docOn), docOff) {
				t.Errorf("--all-paths changed a field it does not add\nwith, less its fields:\n%v\nwithout:\n%v",
					docOn, docOff)
			}

			off, on := runOK(t, with()...), runOK(t, with("--all-paths")...)
			if want := expectedScreen(t, off, c); on != want {
				t.Errorf("the --all-paths screen\n%s\nwant\n%s", on, want)
			}
		})
	}
}

// TestWhoAllPathsKeepsTheFlagOffValues pins the cases where a wrong
// implementation can agree with the paths and still change an existing
// value: AC4's "old field is not replaced" on variantorder, its count on
// partialdepfixed, AC3's empty projection on onlysurvive, and AC6's boolean,
// true for whoincomplete's corp.example/y and false for partialdepfixed's
// example.com/ext2, with and without the flag.
func TestWhoAllPathsKeepsTheFlagOffValues(t *testing.T) {
	inheritNoGoflags(t)
	owner := func(t *testing.T, doc map[string]any, root string) map[string]any {
		t.Helper()
		for _, o := range doc["who"].(map[string]any)["owners"].([]any) {
			if o.(map[string]any)["root"] == root {
				return o.(map[string]any)
			}
		}
		t.Fatalf("no owner %s", root)
		return nil
	}
	t.Run("variantorder", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "variantorder"))
		doc := decodeValue(t, runOK(t, "who", "--json", "--all-paths", "--tests=include", "--module", "./a/...", "corp.example/z"))
		paths, shortest, _ := ownerPathsOf(t, owner(t, doc, "corp.example/x"))
		if want := []string{"corp.example/x", "corp.example/w", "zz.example/k", "corp.example/z/b"}; !slices.Equal(shortest, want) {
			t.Errorf("x's shortest_path %v, want the breadth-first %v", shortest, want)
		}
		if want := []string{"corp.example/x", "corp.example/w", "example.com/vo/m", "corp.example/z/a"}; !slices.Equal(paths[0], want) {
			t.Errorf("x's paths[0] %v, want %v", paths[0], want)
		}
		if _, s, _ := ownerPathsOf(t, owner(t, doc, "corp.example/z")); !slices.Equal(s, []string{"corp.example/z/a"}) {
			t.Errorf("z's shortest_path %v, want [corp.example/z/a]", s)
		}
	})
	t.Run("partialdepfixed count", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "partialdepfixed"))
		doc := decodeValue(t, runOK(t, "who", "--json", "--all-paths", "--module", ".", "example.com/ext"))
		if n := owner(t, doc, "example.com/ext")["subject_packages_reached"]; n != json.Number("2") {
			t.Errorf("subject_packages_reached %v, want 2 while paths is [[ext/p]]", n)
		}
	})
	t.Run("onlysurvive", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "onlysurvive"))
		doc := decodeValue(t, runOK(t, "who", "--json", "--all-paths", "--tests=only", "--package", "./app", "corp.example/m"))
		if d := doc["who"].(map[string]any)["distinct_packages"].([]any); len(d) != 0 {
			t.Errorf("distinct_packages %v, want []", d)
		}
		for _, r := range []string{"corp.example/m", "corp.example/r"} {
			if n := owner(t, doc, r)["subject_packages_reached"]; n != json.Number("0") {
				t.Errorf("%s: subject_packages_reached %v, want 0", r, n)
			}
		}
	})
	for _, c := range []struct {
		dir  string
		args []string
		want bool
	}{
		{"whoincomplete/app", []string{"--module", "./cmd/app", "corp.example/y"}, true},
		{"partialdepfixed", []string{"--module", ".", "example.com/ext2"}, false},
	} {
		t.Run(c.dir+" boolean", func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			for _, flags := range [][]string{{"--json"}, {"--json", "--all-paths"}} {
				doc := decodeValue(t, runOK(t, append(append([]string{"who"}, flags...), c.args...)...))
				if got := doc["who"].(map[string]any)["requires_all_ownership_paths"]; got != c.want {
					t.Errorf("%v: requires_all_ownership_paths %v, want %v", flags, got, c.want)
				}
			}
		})
	}
}

// TestWhoAllPathsLayoutIsTheSpecsExample: AC4's layout example. P2's
// `Direct-root owners` example is printed byte for byte by
// `who --all-paths --module ./cmd/app corp.example/y` in whoincomplete/app.
func TestWhoAllPathsLayoutIsTheSpecsExample(t *testing.T) {
	inheritNoGoflags(t)
	t.Chdir(fixtureDir(t, "whoincomplete/app"))
	out := runOK(t, "who", "--all-paths", "--module", "./cmd/app", "corp.example/y")
	const example = `
Direct-root owners
  corp.example/a
    reaches 1 package in this module
    every path:
      corp.example/a
        -> corp.example/y/p1
  corp.example/b
    reaches 2 packages in this module
    every path:
      corp.example/b
        -> corp.example/y/p1
      corp.example/b
        -> corp.example/y/p2

`
	if !strings.Contains(out, example) {
		t.Errorf("the screen does not print §6.4's example:\n%s", out)
	}
	// Incomplete: the qualified condition, whatever the paths.
	if !strings.Contains(out, "  Eliminating the listed root paths is necessary but may not be sufficient.\n") ||
		strings.Contains(out, "every listed path") {
		t.Errorf("an incomplete result's condition is not the qualified one:\n%s", out)
	}
}

// TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline is AC3's last requirement:
// onlysurvive's flag-on document, less the two added fields, equals the
// committed flag-off capture whobaseline/12.json.stdout, with the file's
// controls, its toolchain substitution and ADR-0010's producer inserted, read
// from this binary's build information, and ADR-0011's empty target_locations
// after its target (insertTargetLocations), and ADR-0016's two empty lists
// of origins (insertOrigins), and ADR-0018's tool tags and GOFIPS140 after its
// tags (insertToolTags); its paths are exactly the hand-derived ones.
// The capture is the historical flag-off document, not this build's.
func TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline(t *testing.T) {
	inheritNoGoflags(t)
	blob, err := os.ReadFile(filepath.Join("testdata", "whobaseline", "12.json.stdout"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	v, err := cmd.Output()
	version := strings.TrimSpace(string(v))
	if err != nil || version == "" {
		t.Fatalf("go env GOVERSION = %q, %v", version, err)
	}
	baseline := decodeValue(t, mustInsertToolTags(t, "12.json.stdout", mustInsertOrigins(t, "12.json.stdout",
		mustInsertTargetLocations(t, "12.json.stdout", mustInsertProducer(t, "12.json.stdout",
			strings.Replace(string(blob), "{{GOVERSION}}", version, 1), true, testBinaryProducer(t))),
		whoBaselineOrigins["12"]), true, captureBuild(t)))

	t.Chdir(fixtureDir(t, "onlysurvive"))
	doc := decodeValue(t, runOK(t, "who", "--json", "--all-paths", "--tests=only",
		"--goos=linux", "--goarch=amd64", "--cgo=0", "--package", "./app", "corp.example/m"))
	want := map[string][][]string{
		"corp.example/m": {{"corp.example/m"}},
		"corp.example/r": {{"corp.example/r", "corp.example/m"}},
	}
	who := doc["who"].(map[string]any)
	if who["paths_reported"] != "all" {
		t.Errorf("paths_reported %v, want all", who["paths_reported"])
	}
	for _, o := range who["owners"].([]any) {
		owner := o.(map[string]any)
		if paths, _, _ := ownerPathsOf(t, owner); !reflect.DeepEqual(paths, want[owner["root"].(string)]) {
			t.Errorf("%s: paths %v, want %v", owner["root"], paths, want[owner["root"].(string)])
		}
	}
	if !reflect.DeepEqual(withoutAllPaths(doc), baseline) {
		t.Errorf("the flag-on document, less its two fields, is not the baseline's:\n%v\nbaseline:\n%v", doc, baseline)
	}
}

// TestWhoAllPathsWithPackages is AC6's --packages --all-paths on onlyrows,
// target ./lib, --tests=include, module corp.example/m: the per-package
// section is --packages' alone, the owners block --all-paths' alone, and
// `--json --packages --all-paths` writes `--json --all-paths`' bytes. The
// other screen sections are as without either flag, by the same comparison.
func TestWhoAllPathsWithPackages(t *testing.T) {
	inheritNoGoflags(t)
	t.Chdir(fixtureDir(t, "onlyrows/app"))
	args := []string{"--tests=include", "--module", "./lib", "corp.example/m"}
	who := func(flags ...string) string { return runOK(t, append(append([]string{"who"}, flags...), args...)...) }

	section := func(out, heading string) string {
		_, rest, ok := strings.Cut(out, "\n"+heading+"\n")
		if !ok {
			t.Fatalf("no %q section:\n%s", heading, out)
		}
		body, _, _ := strings.Cut(rest, "\n\n")
		return body
	}
	both, packages, allPaths := who("--packages", "--all-paths"), who("--packages"), who("--all-paths")
	if section(both, "Per-package owners") != section(packages, "Per-package owners") {
		t.Errorf("the per-package section differs from --packages':\n%s\n%s", both, packages)
	}
	if section(both, "Direct-root owners") != section(allPaths, "Direct-root owners") {
		t.Errorf("the owners block differs from --all-paths':\n%s\n%s", both, allPaths)
	}
	// Removing the per-package section leaves the --all-paths screen.
	_, rows, _ := strings.Cut(packages, "\nPer-package owners\n")
	rows, _, _ = strings.Cut(rows, "\n\n")
	if strings.Replace(both, "\nPer-package owners\n"+rows+"\n", "", 1) != allPaths {
		t.Errorf("--packages --all-paths is not --all-paths with the per-package section:\n%s\n%s", both, allPaths)
	}
	if j1, j2 := who("--json", "--packages", "--all-paths"), who("--json", "--all-paths"); j1 != j2 {
		t.Errorf("--packages changed the --all-paths document\nwith:\n%s\nwithout:\n%s", j1, j2)
	}
}

// TestWhoAllPathsOwnerlessAndNotExternal is AC6's two answers without owner
// paths. A subject no direct root owns has the same screen with and without
// the flag, and a document with owners [] beside paths_reported "all" that is
// otherwise the default one. A subject that is not external is answered
// exactly as without the flag, in both formats, with --packages too.
func TestWhoAllPathsOwnerlessAndNotExternal(t *testing.T) {
	inheritNoGoflags(t)
	t.Run("ownerless", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "ownerless/app"))
		args := []string{"--module", "./cmd/app", "corp.example/e"}
		who := func(flags ...string) string { return runOK(t, append(append([]string{"who"}, flags...), args...)...) }
		if on, off := who("--all-paths"), who(); on != off {
			t.Errorf("--all-paths changed an ownerless screen\nwith:\n%s\nwithout:\n%s", on, off)
		}
		on, off := decodeValue(t, who("--json", "--all-paths")), decodeValue(t, who("--json"))
		w := on["who"].(map[string]any)
		if w["paths_reported"] != "all" || len(w["owners"].([]any)) != 0 {
			t.Errorf("paths_reported %v, owners %v; want all and []", w["paths_reported"], w["owners"])
		}
		if !reflect.DeepEqual(withoutAllPaths(on), off) {
			t.Errorf("the ownerless document differs beyond paths_reported:\n%v\n%v", on, off)
		}
	})
	t.Run("not external", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "localboundary/app"))
		args := []string{"./cmd/app", "example.com/lb/tools"}
		who := func(flags ...string) string { return runOK(t, append(append([]string{"who"}, flags...), args...)...) }
		for _, f := range [][]string{nil, {"--json"}, {"--packages"}} {
			if on, off := who(append(f, "--all-paths")...), who(f...); on != off {
				t.Errorf("%v: --all-paths changed a not-third-party answer\nwith:\n%s\nwithout:\n%s", f, on, off)
			}
		}
		if out := who("--json", "--all-paths"); strings.Contains(out, "paths") {
			t.Errorf("a not_third_party document carries a paths field:\n%s", out)
		}
	})
}

// TestWhoAllPathsKeepsResolutionAndItsErrors is AC4's resolution and
// ambiguity: an ambiguous subject and an unreachable one exit 2, with nothing
// on stdout and the same stderr as without the flag, in both formats.
func TestWhoAllPathsKeepsResolutionAndItsErrors(t *testing.T) {
	t.Chdir(fixtureDir(t, "edgeremoval"))
	for _, args := range [][]string{
		{"./cmd/app", "corp.example/c"},
		{"--json", "./cmd/app", "corp.example/c"},
		{"./cmd/app", "corp.example/nosuch"},
		{"--json", "./cmd/app", "corp.example/nosuch"},
		{"--packages", "./cmd/app", "corp.example/c"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var wantOut, wantErr, out, errb bytes.Buffer
			want := run(append([]string{"who"}, args...), &wantOut, &wantErr)
			got := run(append([]string{"who", "--all-paths"}, args...), &out, &errb)
			if want != exitError || got != want {
				t.Fatalf("exit %d with --all-paths and %d without, want %d both", got, want, exitError)
			}
			if out.Len() != 0 || wantOut.Len() != 0 {
				t.Errorf("a refused invocation printed a result:\n%s%s", wantOut.String(), out.String())
			}
			if errb.String() != wantErr.String() || errb.Len() == 0 {
				t.Errorf("--all-paths changed the refusal\nwith:\n%s\nwithout:\n%s", errb.String(), wantErr.String())
			}
		})
	}
}
