package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/report"
)

// The fixtures run the entry point, run, on surface documents the analyzer
// writes from fixture modules: the documents are produced as `depmag surface
// --json` produces them, through collect.Collect and report.SurfaceJSON, and
// saved to files the checker is then given by name. TestBuiltCommand runs the
// built program on the same files, so the exit status is the one a corpus
// report reads.
//
// Each fixture's expected relations were derived by hand from §2.4's F0 and
// ADR-0004's R_X before the analyzer was run on it, and each test asserts the
// documents' own shape - equal root sets, equal package sets - as well as the
// checker's verdict, so that a fixture which stopped exercising the case it
// is named for fails rather than passing on a weaker one.

// surfaceFile analyses patterns in a fixture directory, relative to this
// package, and writes the `surface` document to a file, returning its path.
func surfaceFile(t *testing.T, dir string, patterns []string, f buildctx.Flags) string {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: abs, Patterns: patterns, Flags: f})
	if err != nil {
		t.Fatalf("collecting %s %v: %v", dir, patterns, err)
	}
	var b bytes.Buffer
	if err := report.SurfaceJSON(&b, res); err != nil {
		t.Fatalf("encoding %s %v: %v", dir, patterns, err)
	}
	return writeFile(t, b.String())
}

func writeFile(t *testing.T, body string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(body); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

func check(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// relations decodes a document's per-root relation, independently of the
// checker's own decoder, for asserting the fixture's shape.
func relations(t *testing.T, path string) map[string][]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Surface struct {
			Roots []struct {
				Root              string   `json:"root"`
				ReachablePackages []string `json:"reachable_packages"`
			} `json:"roots"`
		} `json:"surface"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, r := range doc.Surface.Roots {
		out[r.Root] = r.ReachablePackages
	}
	return out
}

func rootSet(rel map[string][]string) []string {
	var out []string
	for r := range rel {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

func packageSet(rel map[string][]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, ps := range rel {
		for _, p := range ps {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}

func owners(rel map[string][]string, pkg string) []string {
	var out []string
	for r, ps := range rel {
		for _, p := range ps {
			if p == pkg {
				out = append(out, r)
			}
		}
	}
	sort.Strings(out)
	return out
}

func assertSameSets(t *testing.T, a, b map[string][]string) {
	t.Helper()
	if !reflect.DeepEqual(rootSet(a), rootSet(b)) {
		t.Fatalf("fixture no longer has equal root sets: %v and %v", rootSet(a), rootSet(b))
	}
	if !reflect.DeepEqual(packageSet(a), packageSet(b)) {
		t.Fatalf("fixture no longer has equal package sets: %v and %v", packageSet(a), packageSet(b))
	}
}

const (
	modA = "corp.example/a"
	modB = "corp.example/b"
	pkgP = "corp.example/a/p"
	pkgQ = "corp.example/b/q"
)

// TestOwnersOfQDiffersBehindEqualSets is the case that defeats the weaker
// tests. Roots {A, B} and reachable packages {p, q} on both sides; q is
// reachable only through B in the aggregate, and through both in the target.
//
// testdata/ownersq: cmd/t imports p (module A) and q (module B); p imports the
// first-party g, and g imports q. Under ./cmd/t, F0 is {cmd/t}: g is not in
// it, so the walk from p continues through g to q, and R_A = {p, q}. Under
// ./..., g is matched, hence in F0, and the walk from p stops at it: R_A =
// {p}. R_B = {q} on both sides, through cmd/t -> q and, in the aggregate,
// g -> q as well.
func TestOwnersOfQDiffersBehindEqualSets(t *testing.T) {
	target := surfaceFile(t, "testdata/ownersq", []string{"./cmd/t"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/ownersq", []string{"./..."}, buildctx.Flags{})

	tr, ar := relations(t, target), relations(t, aggregate)
	assertSameSets(t, tr, ar)
	if got, want := rootSet(tr), []string{modA, modB}; !reflect.DeepEqual(got, want) {
		t.Fatalf("roots %v, want %v", got, want)
	}
	if got, want := packageSet(tr), []string{pkgP, pkgQ}; !reflect.DeepEqual(got, want) {
		t.Fatalf("packages %v, want %v", got, want)
	}
	if got, want := owners(tr, pkgQ), []string{modA, modB}; !reflect.DeepEqual(got, want) {
		t.Fatalf("target owners(q) %v, want %v", got, want)
	}
	if got, want := owners(ar, pkgQ), []string{modB}; !reflect.DeepEqual(got, want) {
		t.Fatalf("aggregate owners(q) %v, want %v", got, want)
	}

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/t\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=3\taggregate=2",
		"only_in_target\tcorp.example/a\tcorp.example/b/q",
		"verdict\tchanged",
	}, "\n") + "\n"
	if code != exitChanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
	}

	// The other direction: the aggregate as the first argument. The pair
	// moves to the other side and the verdict holds.
	code, out, _ = check(t, aggregate, target)
	if code != exitChanged || !strings.Contains(out, "only_in_aggregate\tcorp.example/a\tcorp.example/b/q\n") ||
		strings.Contains(out, "only_in_target") {
		t.Fatalf("reversed: exit %d, stdout:\n%s", code, out)
	}
}

// TestEqualCountsOnePairEachWay is the fixture review's shape (ADR-0005,
// *Required fixtures*): per-root counts equal on both sides, so a comparison
// of counts passes it, and one pair found on each side only.
//
// testdata/scoping: under ./cmd/t, R_A = {a, b/q} through a -> g -> b/q, g
// being outside F0; under ./..., g is in F0, the walk from a stops there, and
// cmd/u's entry edge into a/p gives R_A = {a, a/p}. R_B = {a/p, b, b/q} on
// both sides.
func TestEqualCountsOnePairEachWay(t *testing.T) {
	target := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})

	tr, ar := relations(t, target), relations(t, aggregate)
	assertSameSets(t, tr, ar)
	for root := range tr {
		if len(tr[root]) != len(ar[root]) {
			t.Fatalf("fixture no longer has equal per-root counts: %s has %d and %d",
				root, len(tr[root]), len(ar[root]))
		}
	}

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/t\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=5\taggregate=5",
		"only_in_target\tcorp.example/a\tcorp.example/b/q",
		"only_in_aggregate\tcorp.example/a\tcorp.example/a/p",
		"verdict\tchanged",
	}, "\n") + "\n"
	if code != exitChanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
	}
}

// TestUnchangedIsExitZero is the negative: ./cmd/u already has g in its F0,
// so its relation is the aggregate's.
func TestUnchangedIsExitZero(t *testing.T) {
	target := surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/u\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=5\taggregate=5",
		"verdict\tunchanged",
	}, "\n") + "\n"
	if code != exitUnchanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitUnchanged, want)
	}
}

// TestIncompleteOwnershipIsUnscored: in ../collect/testdata/ownerless, every
// path from cmd/app to corp.example/e leaves F0 through the unresolved local
// module example.com/ol/tools, so e has no owner and ownership_complete is
// false. A comparison with such a document is not scored either way, on
// whichever side it stands.
func TestIncompleteOwnershipIsUnscored(t *testing.T) {
	incomplete := surfaceFile(t, "../collect/testdata/ownerless/app", []string{"./cmd/app"}, buildctx.Flags{})
	code, out, _ := check(t, incomplete, incomplete)
	if code != exitUnscored || !strings.Contains(out, "ownership_complete\ttarget=false\taggregate=false\n") ||
		!strings.HasSuffix(out, "verdict\tunscored\n") {
		t.Fatalf("exit %d, stdout:\n%s", code, out)
	}
}

// TestAggregateRetainingViaLocalIsUnscored: in
// ../collect/testdata/localboundary, ownership is complete but the root
// corp.example/e retains surface through the local module example.com/lb/tools
// (DEFECTS.md D8's geometry), so S_X^local is non-empty. As the aggregate,
// that leaves the comparison unscored; as the target alone, it does not.
func TestAggregateRetainingViaLocalIsUnscored(t *testing.T) {
	local := surfaceFile(t, "../collect/testdata/localboundary/app", []string{"./cmd/app"}, buildctx.Flags{})
	code, out, _ := check(t, local, local)
	if code != exitUnscored || !strings.Contains(out, "ownership_complete\ttarget=true\taggregate=true\n") ||
		!strings.Contains(out, "retaining_via_local\ttarget=1\taggregate=1\n") ||
		!strings.HasSuffix(out, "verdict\tunscored\n") {
		t.Fatalf("exit %d, stdout:\n%s", code, out)
	}

	// The same relation, with the aggregate's retained_via_local emptied:
	// scored, and unchanged.
	aggregate := mutate(t, readFile(t, local), func(doc map[string]any) {
		for _, r := range rows(t, doc) {
			r["retained_via_local"] = []any{}
		}
	})
	code, out, _ = check(t, local, aggregate)
	if code != exitUnchanged || !strings.Contains(out, "retaining_via_local\ttarget=1\taggregate=0\n") {
		t.Fatalf("target-only S_X^local: exit %d, stdout:\n%s", code, out)
	}
}

// mutate decodes a document, applies f, and writes the result to a file.
func mutate(t *testing.T, body string, f func(doc map[string]any)) string {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatal(err)
	}
	f(doc)
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return writeFile(t, string(b))
}

// rows is a decoded document's surface.roots, failing the test where the
// document has none: a case that edits or duplicates a row needs one.
func rows(t *testing.T, doc map[string]any) []map[string]any {
	t.Helper()
	surface, _ := doc["surface"].(map[string]any)
	list, _ := surface["roots"].([]any)
	var out []map[string]any
	for _, r := range list {
		out = append(out, r.(map[string]any))
	}
	if len(out) == 0 {
		t.Fatal("the document has no root rows; the case tests nothing")
	}
	return out
}

// TestDifferentContextsAreRefused: the same target under --tests=include has
// a different effective_context, as a go.work the repository does not have
// would (O11's ruling 2). No comparison is made and nothing is printed.
func TestDifferentContextsAreRefused(t *testing.T) {
	runtime := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	tests := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{Tests: "include"})
	code, out, errs := check(t, runtime, tests)
	if code != exitError || out != "" || !strings.Contains(errs, "effective_context differ") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestRefusals: each input the checker cannot compare is exit 2, with a
// diagnostic and nothing on standard output.
func TestRefusals(t *testing.T) {
	good := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	body := readFile(t, good)

	res, err := collect.Collect(collect.Options{Dir: mustAbs(t, "testdata/scoping"), Patterns: []string{"./cmd/t"}})
	if err != nil {
		t.Fatal(err)
	}
	var impact bytes.Buffer
	if err := report.ImpactJSON(&impact, res, modA); err != nil {
		t.Fatal(err)
	}

	edit := func(f func(doc map[string]any)) string { return mutate(t, body, f) }
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"no arguments", nil, "exactly 2 arguments"},
		{"one argument", []string{good}, "exactly 2 arguments"},
		{"three arguments", []string{good, good, good}, "exactly 2 arguments"},
		{"missing file", []string{filepath.Join(t.TempDir(), "absent.json"), good}, "target document"},
		{"not JSON", []string{good, writeFile(t, "surface\n")}, "not a JSON document"},
		{"two documents in one file", []string{good, writeFile(t, body+body)}, "more than one JSON value"},
		{"an impact document", []string{good, writeFile(t, impact.String())}, "not a `surface` document"},
		{"another schema version", []string{edit(func(d map[string]any) { d["schema_version"] = 2 }), good}, "schema_version 2"},
		{"no surface payload", []string{good, edit(func(d map[string]any) { delete(d, "surface") })}, "not a `surface` document"},
		{"roots null", []string{good, edit(func(d map[string]any) { d["surface"].(map[string]any)["roots"] = nil })},
			"not a `surface` document"},
		{"no target", []string{good, edit(func(d map[string]any) { delete(d, "target") })}, "no target"},
		{"no ownership_complete", []string{good, edit(func(d map[string]any) { delete(d, "ownership_complete") })},
			"no ownership_complete"},
		{"no effective_context", []string{edit(func(d map[string]any) { delete(d, "effective_context") }), good},
			"effective_context: absent"},
		{"a root listed twice", []string{good, edit(func(d map[string]any) {
			r := rows(t, d)
			d["surface"].(map[string]any)["roots"] = []any{r[0], r[0]}
		})}, "more than one row"},
		{"a row with no reachable_packages", []string{good, edit(func(d map[string]any) {
			delete(rows(t, d)[0], "reachable_packages")
		})}, "no reachable_packages list"},
		{"a package listed twice", []string{good, edit(func(d map[string]any) {
			r := rows(t, d)[0]
			ps := r["reachable_packages"].([]any)
			r["reachable_packages"] = append(ps, ps[0])
		})}, "twice"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errs := check(t, c.args...)
			if code != exitError || out != "" || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want exit 2, no stdout, stderr containing %q",
					code, out, errs, c.want)
			}
		})
	}
}

func mustAbs(t *testing.T, dir string) string {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// TestBuiltCommand builds the program and runs it as a corpus report would,
// so that each exit status is the process's, through os.Exit, and not only
// run's return value.
func TestBuiltCommand(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "scopecheck")
	r := gotool.NewRunner(".", false)
	build := exec.Command(r.Bin, "build", "-o", bin, ".")
	build.Env = r.Environ
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	scopingT := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	scopingU := surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{})
	scopingAll := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})
	incomplete := surfaceFile(t, "../collect/testdata/ownerless/app", []string{"./cmd/app"}, buildctx.Flags{})

	for _, c := range []struct {
		name string
		args []string
		code int
	}{
		{"unchanged", []string{scopingU, scopingAll}, exitUnchanged},
		{"changed", []string{scopingT, scopingAll}, exitChanged},
		{"no comparison", []string{scopingT}, exitError},
		{"unscored", []string{incomplete, incomplete}, exitUnscored},
	} {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(bin, c.args...)
			var stdout bytes.Buffer
			cmd.Stdout = &stdout
			err := cmd.Run()
			code := 0
			var exit *exec.ExitError
			switch {
			case errors.As(err, &exit):
				code = exit.ExitCode()
			case err != nil:
				t.Fatal(err)
			}
			if code != c.code {
				t.Fatalf("exit %d, want %d; stdout:\n%s", code, c.code, stdout.String())
			}
			// The process prints what run prints.
			_, want, _ := check(t, c.args...)
			if stdout.String() != want {
				t.Fatalf("stdout:\n%s\nwant:\n%s", stdout.String(), want)
			}
		})
	}
}
