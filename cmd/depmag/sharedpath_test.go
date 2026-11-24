package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The trees under testdata/d61 are DEFECTS.md D61's, as its entry describes
// them. On xtpath, p's external test package `example.com/col/p_test
// [example.com/col/p.test]` (module example.com/col) has the path of the
// vendored module example.com/col/p_test. On xtbuild, which go test builds and
// passes, the vendored package is imported by q instead, so only a load
// that includes q holds both. On xtmainq the shared path is p's generated test main,
// example.com/col/p.test, beside a vendored module of that name imported by
// q's external test. xtsame is xtpath with the second package first-party, in
// module example.com/col.

// sharedPathAdded holds the files a D61 tree needs that are not committed
// under testdata: the repository's .gitignore ignores every path component
// ending in .test, so git add leaves them out unless forced. xtmainq's
// vendored module example.com/col/p.test is written here instead, as D60's
// tests write theirs.
var sharedPathAdded = map[string]map[string]string{
	"xtmainq": {
		"vendor/example.com/col/p.test/m.go": "package m\n\nimport \"example.com/col/q\"\n\nfunc M() { q.Q() }\n",
	},
}

// sharedPathTree copies a D61 tree into a new temporary directory, adds the
// files sharedPathAdded holds for it, and makes it the working directory, with
// no inherited GOFLAGS or build context.
func sharedPathTree(t *testing.T, name string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "d61", name))); err != nil {
		t.Fatal(err)
	}
	for p, body := range sharedPathAdded[name] {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), body)
	}
	for _, k := range []string{"GOFLAGS", "GOOS", "GOARCH", "CGO_ENABLED"} {
		t.Setenv(k, "")
	}
	t.Chdir(dir)
}

// sharedPathRefusal is the diagnostic the owner's D61 ruling of 2026-11-24
// asks for, naming path and both modules in either order, which this test
// does not pin.
func sharedPathRefusal(path, a, b string) []string {
	const rest = ". DepMag reports packages by path and cannot represent one path in two " +
		"modules, so this is a layout DepMag's reporting cannot represent, and there is no " +
		"result. For the tests of a package p the Go command generates packages with the " +
		`paths "p_test" and "p.test", and another package whose import path is p_test or ` +
		"p.test, from a directory or a module of that name, can have the same path\n"
	head := "depmag: package path " + path + " belongs to both "
	return []string{head + a + " and " + b + rest, head + b + " and " + a + rest}
}

// expectSharedPathRefusal runs depmag and requires exit 2, nothing on
// standard output and exactly the ruling's diagnostic. At d04c0c0 each case
// exits 2 with "internal invariant violated (not a user error): package path
// ... belongs to both ...", which this rejects.
func expectSharedPathRefusal(t *testing.T, args []string, want []string) {
	t.Helper()
	var out, errb bytes.Buffer
	got := run(args, &out, &errb)
	msg := errb.String()
	if got != exitError || out.Len() != 0 {
		t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none\nstderr: %s",
			args, got, out.Len(), exitError, msg)
	}
	if !slices.Contains(want, msg) {
		t.Errorf("depmag %q: stderr\n%q\nwant\n%q", args, msg, want[0])
	}
	for _, wrong := range []string{"internal invariant", "user error", "go test"} {
		if strings.Contains(msg, wrong) {
			t.Errorf("depmag %q: the diagnostic says %q: %s", args, wrong, msg)
		}
	}
}

// D61 on xtpath: surface refuses a test-aware load, on ./p and on ./..., with
// the ruling's diagnostic; --tests=exclude lists no external test package and
// answers, matching p alone.
func TestAPathInTwoModulesIsRefusedAsUnrepresentable(t *testing.T) {
	sharedPathTree(t, "xtpath")
	want := sharedPathRefusal("example.com/col/p_test", "example.com/col/p_test", "example.com/col")
	for _, target := range []string{"./p", "./..."} {
		for _, tests := range []string{"include", "only"} {
			expectSharedPathRefusal(t, []string{"surface", "--json", "--tests=" + tests, target}, want)
		}
		var out, errb bytes.Buffer
		if got := run([]string{"surface", "--json", "--tests=exclude", target}, &out, &errb); got != exitOK {
			t.Fatalf("--tests=exclude %s: exit %d, want %d\nstderr: %s", target, got, exitOK, errb.String())
		}
		var doc struct {
			Matched []string `json:"matched_packages"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		if want := []string{"example.com/col/p"}; !slices.Equal(doc.Matched, want) {
			t.Errorf("--tests=exclude %s: matched %v, want %v", target, doc.Matched, want)
		}
	}
}

// D61 on xtpath through impact, under include: the same refusal.
func TestImpactRefusesAPathInTwoModulesAsUnrepresentable(t *testing.T) {
	sharedPathTree(t, "xtpath")
	expectSharedPathRefusal(t, []string{"impact", "--json", "--tests=include", "./...", "corp.example/y"},
		sharedPathRefusal("example.com/col/p_test", "example.com/col/p_test", "example.com/col"))
}

// D61 on xtbuild through who: go test passes on this tree, and the load from
// ./... holds both packages of the path example.com/col/p_test.
func TestWhoRefusesAPathInTwoModulesAsUnrepresentable(t *testing.T) {
	sharedPathTree(t, "xtbuild")
	expectSharedPathRefusal(t, []string{"who", "--json", "--tests=include", "./...", "example.com/col/p_test"},
		sharedPathRefusal("example.com/col/p_test", "example.com/col/p_test", "example.com/col"))
}

// D61 on xtmainq: the shared path is the generated test main's, p.test.
func TestATestMainsPathInTwoModulesIsRefusedAsUnrepresentable(t *testing.T) {
	sharedPathTree(t, "xtmainq")
	expectSharedPathRefusal(t, []string{"surface", "--json", "--tests=include", "./..."},
		sharedPathRefusal("example.com/col/p.test", "example.com/col", "example.com/col/p.test"))
}

// D61's control, xtsame: both packages of the path example.com/col/p_test are
// in module example.com/col, so the load is analysed as go list gives it.
// On ./p p's external test package is matched and reaches corp.example/y,
// which is lost: REACH = LOST = {corp.example/y}. The refusals above carry no
// producer: their standard error is compared whole.
func TestAPathTwicePresentInOneModuleIsAnswered(t *testing.T) {
	sharedPathTree(t, "xtsame")
	var out, errb bytes.Buffer
	if got := run([]string{"surface", "--json", "--tests=include", "./p"}, &out, &errb); got != exitOK {
		t.Fatalf("exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
	}
	var doc struct {
		Matched  []string `json:"matched_packages"`
		Complete bool     `json:"ownership_complete"`
		Surface  struct {
			Roots []struct {
				Root      string   `json:"root"`
				Reachable []string `json:"reachable_packages"`
				Lost      []string `json:"lost_packages"`
			} `json:"roots"`
		} `json:"surface"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	// ADR-0010: an answered document carries the producer after its schema
	// version.
	if want := "  \"schema_version\": 1,\n" + testBinaryProducer(t).documentBlock(); !strings.Contains(out.String(), want) {
		t.Errorf("the document does not carry the producer block\n%s\nwant it to contain\n%s", out.String(), want)
	}
	if !slices.Contains(doc.Matched, "example.com/col/p_test [example.com/col/p.test]") || !doc.Complete {
		t.Errorf("matched %v, complete %v, want p's external test package matched and true", doc.Matched, doc.Complete)
	}
	y := []string{"corp.example/y"}
	if len(doc.Surface.Roots) != 1 || doc.Surface.Roots[0].Root != "corp.example/y" ||
		!slices.Equal(doc.Surface.Roots[0].Reachable, y) || !slices.Equal(doc.Surface.Roots[0].Lost, y) {
		t.Errorf("roots %+v, want corp.example/y with REACH = LOST = %v", doc.Surface.Roots, y)
	}
}
