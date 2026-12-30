package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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
// saved to files the checker is then given by name. TestDocumentedInvocation
// builds and runs the program by the commands ADR-0005 documents, read from
// the record itself, so the exit status is the one a corpus report reads.
//
// Each fixture's expected relations were derived by hand from §2.4's F0 and
// ADR-0004's R_X before the analyzer was run on it. The tests named for a
// shape - equal root and package sets, equal counts, unequal root sets -
// assert that shape on the documents as well as the checker's verdict, so
// that a fixture which stopped exercising its case fails rather than passing
// on a weaker one.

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
	if err := report.SurfaceJSON(&b, documentProducer, res); err != nil {
		t.Fatalf("encoding %s %v: %v", dir, patterns, err)
	}
	return writeFile(t, b.String())
}

// surfaceFileConfig is surfaceFile with an ownership configuration given by
// path, as --config gives it.
func surfaceFileConfig(t *testing.T, dir string, patterns []string, config string) string {
	t.Helper()
	res, err := collect.Collect(collect.Options{Dir: mustAbs(t, dir), Patterns: patterns, Config: config})
	if err != nil {
		t.Fatalf("collecting %s %v --config: %v", dir, patterns, err)
	}
	var b bytes.Buffer
	if err := report.SurfaceJSON(&b, documentProducer, res); err != nil {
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
		toolchainLine(t, target, aggregate),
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
		toolchainLine(t, target, aggregate),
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
		toolchainLine(t, target, aggregate),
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
// false. A comparison with such a document is not scored.
//
// The rule is one-sided: either document incomplete is enough (ADR-0005,
// *Implementation notes*; for the aggregate, O11's ruling 1). So it is tested
// with exactly one side incomplete, each way, on two relations that are
// otherwise equal - where a two-sided rule would score "unchanged".
func TestIncompleteOwnershipIsUnscored(t *testing.T) {
	incomplete := surfaceFile(t, "../collect/testdata/ownerless/app", []string{"./cmd/app"}, buildctx.Flags{})
	code, out, _ := check(t, incomplete, incomplete)
	if code != exitUnscored || !strings.Contains(out, "ownership_complete\ttarget=false\taggregate=false\n") ||
		!strings.HasSuffix(out, "verdict\tunscored\n") {
		t.Fatalf("both incomplete: exit %d, stdout:\n%s", code, out)
	}

	target := surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})
	if code, _, _ := check(t, target, aggregate); code != exitUnchanged {
		t.Fatalf("the complete pair is no longer unchanged (exit %d); the one-sided cases test nothing", code)
	}
	for _, c := range []struct {
		name, target, aggregate, line string
	}{
		{"target only", setIncomplete(t, target), aggregate, "ownership_complete\ttarget=false\taggregate=true\n"},
		{"aggregate only", target, setIncomplete(t, aggregate), "ownership_complete\ttarget=true\taggregate=false\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, _ := check(t, c.target, c.aggregate)
			if code != exitUnscored || !strings.Contains(out, c.line) || !strings.HasSuffix(out, "verdict\tunscored\n") {
				t.Fatalf("exit %d, stdout:\n%s", code, out)
			}
		})
	}
}

// setIncomplete is a copy of the document at path with ownership_complete
// false and nothing else changed.
func setIncomplete(t *testing.T, path string) string {
	t.Helper()
	return mutate(t, readFile(t, path), func(doc map[string]any) {
		if doc["ownership_complete"] != true {
			t.Fatal("the document was not complete; the case tests nothing")
		}
		doc["ownership_complete"] = false
	})
}

// TestUnscoredKeepsItsPairs: an unscored comparison whose relations differ.
// It is not scored "changed", and its pairs are still printed - they are what
// a reader needs to see why (ADR-0005, *Implementation notes*). testdata/scoping
// ./cmd/t against ./... is TestEqualCountsOnePairEachWay's pair, with one
// side's ownership_complete set false, or with one aggregate row's
// retained_via_local made non-empty: each unscored condition on relations
// that differ, so that checking it after "changed", or dropping the pairs
// when it is the reason, fails.
func TestUnscoredKeepsItsPairs(t *testing.T) {
	target := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})
	complete := "ownership_complete\ttarget=true\taggregate=true"
	noLocal := "retaining_via_local\ttarget=0\taggregate=0"
	for _, c := range []struct {
		name, target, aggregate, line, local string
	}{
		{"aggregate incomplete", target, setIncomplete(t, aggregate), "ownership_complete\ttarget=true\taggregate=false", noLocal},
		{"target incomplete", setIncomplete(t, target), aggregate, "ownership_complete\ttarget=false\taggregate=true", noLocal},
		{"aggregate retaining via local", target, setRetainingViaLocal(t, aggregate), complete,
			"retaining_via_local\ttarget=0\taggregate=1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errs := check(t, c.target, c.aggregate)
			want := strings.Join([]string{
				"target\t[\"./cmd/t\"]",
				"aggregate\t[\"./...\"]",
				c.line,
				toolchainLine(t, target, aggregate),
				c.local,
				"pairs\ttarget=5\taggregate=5",
				"only_in_target\tcorp.example/a\tcorp.example/b/q",
				"only_in_aggregate\tcorp.example/a\tcorp.example/a/p",
				"verdict\tunscored",
			}, "\n") + "\n"
			if code != exitUnscored || out != want || errs != "" {
				t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitUnscored, want)
			}
		})
	}
}

// setRetainingViaLocal is a copy of the document at path with its first root
// row's retained_via_local made non-empty - one of that row's own reachable
// packages - and nothing else changed.
func setRetainingViaLocal(t *testing.T, path string) string {
	t.Helper()
	return mutate(t, readFile(t, path), func(doc map[string]any) {
		for _, r := range rows(t, doc) {
			if len(r["retained_via_local"].([]any)) != 0 {
				t.Fatal("the document already retains via local; the case tests nothing")
			}
		}
		r := rows(t, doc)[0]
		r["retained_via_local"] = []any{r["reachable_packages"].([]any)[0]}
	})
}

// TestDifferenceUnderOneSidedRoot: every difference lies under a root only
// the aggregate has, and the root both sides share has an equal row. A
// verdict that looked only at roots present on both sides would report no
// change.
//
// testdata/rootonly: cmd/t imports a (module A); the first-party g, matched
// by ./... and imported by nothing, imports b (module B). Under ./cmd/t, F0
// is {cmd/t}, the one root is A, R_A = {a}. Under ./..., F0 is {cmd/t, g},
// R_A = {a}, and g -> b makes B a root with R_B = {b}.
func TestDifferenceUnderOneSidedRoot(t *testing.T) {
	target := surfaceFile(t, "testdata/rootonly", []string{"./cmd/t"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/rootonly", []string{"./..."}, buildctx.Flags{})

	tr, ar := relations(t, target), relations(t, aggregate)
	if got, want := rootSet(tr), []string{modA}; !reflect.DeepEqual(got, want) {
		t.Fatalf("target roots %v, want %v", got, want)
	}
	if got, want := rootSet(ar), []string{modA, modB}; !reflect.DeepEqual(got, want) {
		t.Fatalf("aggregate roots %v, want %v", got, want)
	}
	if !reflect.DeepEqual(tr[modA], ar[modA]) {
		t.Fatalf("fixture no longer has an equal row for the shared root: %v and %v", tr[modA], ar[modA])
	}

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/t\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		toolchainLine(t, target, aggregate),
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=1\taggregate=2",
		"only_in_aggregate\tcorp.example/b\tcorp.example/b",
		"verdict\tchanged",
	}, "\n") + "\n"
	if code != exitChanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
	}
}

// TestUnequalRootSets is ../collect/testdata/reentry, which ADR-0005 names
// for this case: root sets that differ, and pairs in both directions.
//
// cmd/direct imports x and the first-party f; cmd/reentry imports x; x
// imports f, f imports y, y imports z. Under ./cmd/reentry, F0 is
// {cmd/reentry}: f is outside it, so the walk from x continues through f, and
// the one root X has R_X = {x, y, z}. Under ./..., f is matched, so F0 is
// {cmd/direct, cmd/reentry, f}: the walk from x stops at f, R_X = {x}, and
// f -> y makes Y a root with R_Y = {y, z}. ./cmd/direct has f in its F0
// already, and is the negative.
func TestUnequalRootSets(t *testing.T) {
	const dir = "../collect/testdata/reentry"
	target := surfaceFile(t, dir, []string{"./cmd/reentry"}, buildctx.Flags{})
	aggregate := surfaceFile(t, dir, []string{"./..."}, buildctx.Flags{})

	tr, ar := relations(t, target), relations(t, aggregate)
	if got, want := rootSet(tr), []string{"corp.example/x"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("target roots %v, want %v", got, want)
	}
	if got, want := rootSet(ar), []string{"corp.example/x", "corp.example/y"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("aggregate roots %v, want %v", got, want)
	}

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/reentry\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		toolchainLine(t, target, aggregate),
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=3\taggregate=3",
		"only_in_target\tcorp.example/x\tcorp.example/y",
		"only_in_target\tcorp.example/x\tcorp.example/z",
		"only_in_aggregate\tcorp.example/y\tcorp.example/y",
		"only_in_aggregate\tcorp.example/y\tcorp.example/z",
		"verdict\tchanged",
	}, "\n") + "\n"
	if code != exitChanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
	}

	direct := surfaceFile(t, dir, []string{"./cmd/direct"}, buildctx.Flags{})
	if code, out, _ := check(t, direct, aggregate); code != exitUnchanged || !strings.HasSuffix(out, "verdict\tunchanged\n") {
		t.Fatalf("./cmd/direct: exit %d, stdout:\n%s", code, out)
	}
}

// TestUnequalPackageSets: the same root on both sides, and a package one side
// reaches and the other does not. testdata/extrapkg: cmd/t imports a (module
// A); the first-party g, matched by ./... and imported by nothing, imports
// a/extra. Under ./cmd/t, R_A = {a}; under ./..., g -> a/extra is a second
// entry edge into A, and R_A = {a, a/extra}.
func TestUnequalPackageSets(t *testing.T) {
	target := surfaceFile(t, "testdata/extrapkg", []string{"./cmd/t"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/extrapkg", []string{"./..."}, buildctx.Flags{})

	tr, ar := relations(t, target), relations(t, aggregate)
	if !reflect.DeepEqual(rootSet(tr), rootSet(ar)) {
		t.Fatalf("fixture no longer has equal root sets: %v and %v", rootSet(tr), rootSet(ar))
	}
	if got, want := packageSet(tr), []string{modA}; !reflect.DeepEqual(got, want) {
		t.Fatalf("target packages %v, want %v", got, want)
	}
	if got, want := packageSet(ar), []string{modA, "corp.example/a/extra"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("aggregate packages %v, want %v", got, want)
	}

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/t\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		toolchainLine(t, target, aggregate),
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=1\taggregate=2",
		"only_in_aggregate\tcorp.example/a\tcorp.example/a/extra",
		"verdict\tchanged",
	}, "\n") + "\n"
	if code != exitChanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
	}
}

// TestOwnerSwapAtEqualCardinality: owner sets differ where every owner count
// is equal. Roots, packages and the pair total are equal on both sides, every
// package has exactly one owner on each side, and none is co-owned; b/r's one
// owner is A in the target and B in the aggregate. A test on owner counts, on
// the co-owned set, or on pair totals reports no change.
//
// testdata/ownerswap: cmd/t imports a (module A) and b (module B); a imports
// the first-party g, and g imports b/r (module B). Under ./cmd/t, g is
// outside F0, so the walk from a continues to b/r: R_A = {a, b/r}, R_B = {b}.
// Under ./..., g is in F0: the walk from a stops at it, R_A = {a}, and g -> b/r
// is an entry edge into B, R_B = {b, b/r}.
func TestOwnerSwapAtEqualCardinality(t *testing.T) {
	target := surfaceFile(t, "testdata/ownerswap", []string{"./cmd/t"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/ownerswap", []string{"./..."}, buildctx.Flags{})

	tr, ar := relations(t, target), relations(t, aggregate)
	assertSameSets(t, tr, ar)
	for _, p := range packageSet(tr) {
		if len(owners(tr, p)) != 1 || len(owners(ar, p)) != 1 {
			t.Fatalf("fixture no longer has one owner per package: owners(%s) %v and %v", p, owners(tr, p), owners(ar, p))
		}
	}
	const pkgR = "corp.example/b/r"
	if got, want := owners(tr, pkgR), []string{modA}; !reflect.DeepEqual(got, want) {
		t.Fatalf("target owners(b/r) %v, want %v", got, want)
	}
	if got, want := owners(ar, pkgR), []string{modB}; !reflect.DeepEqual(got, want) {
		t.Fatalf("aggregate owners(b/r) %v, want %v", got, want)
	}

	code, out, errs := check(t, target, aggregate)
	want := strings.Join([]string{
		"target\t[\"./cmd/t\"]",
		"aggregate\t[\"./...\"]",
		"ownership_complete\ttarget=true\taggregate=true",
		toolchainLine(t, target, aggregate),
		"retaining_via_local\ttarget=0\taggregate=0",
		"pairs\ttarget=3\taggregate=3",
		"only_in_target\tcorp.example/a\tcorp.example/b/r",
		"only_in_aggregate\tcorp.example/b\tcorp.example/b/r",
		"verdict\tchanged",
	}, "\n") + "\n"
	if code != exitChanged || out != want || errs != "" {
		t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
	}
}

// TestPairsAreSortedByRootThenPackage: "Pairs are sorted by root, then
// package, in byte order" (ADR-0005, *Implementation notes*). Every pair lies on
// one side, under two roots with two packages each, and in each direction.
//
// testdata/scoping: under ./g, F0 is {g} and g -> b/q is the one entry edge, so
// B is the one root and R_B = {b/q}. Under ./cmd/t, R_A = {a, b/q} and R_B =
// {a/p, b, b/q}, as TestEqualCountsOnePairEachWay derives. The package b/q is
// under A and a/p is under B, so sorting by package first gives another order.
func TestPairsAreSortedByRootThenPackage(t *testing.T) {
	one := surfaceFile(t, "testdata/scoping", []string{"./g"}, buildctx.Flags{})
	five := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	for _, c := range []struct {
		side, target, aggregate, targets, pairs string
	}{
		{"only_in_aggregate", one, five, "target\t[\"./g\"]\naggregate\t[\"./cmd/t\"]", "pairs\ttarget=1\taggregate=5"},
		{"only_in_target", five, one, "target\t[\"./cmd/t\"]\naggregate\t[\"./g\"]", "pairs\ttarget=5\taggregate=1"},
	} {
		t.Run(c.side, func(t *testing.T) {
			code, out, errs := check(t, c.target, c.aggregate)
			want := strings.Join([]string{
				c.targets,
				"ownership_complete\ttarget=true\taggregate=true",
				toolchainLine(t, c.target, c.aggregate),
				"retaining_via_local\ttarget=0\taggregate=0",
				c.pairs,
				c.side + "\tcorp.example/a\tcorp.example/a",
				c.side + "\tcorp.example/a\tcorp.example/b/q",
				c.side + "\tcorp.example/b\tcorp.example/a/p",
				c.side + "\tcorp.example/b\tcorp.example/b",
				"verdict\tchanged",
			}, "\n") + "\n"
			if code != exitChanged || out != want || errs != "" {
				t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit %d, stdout:\n%s", code, errs, out, exitChanged, want)
			}
		})
	}
}

// toolchainLine is the `toolchain` record for two documents, from their own
// effective_context: the toolchain is the one that ran the analysis, so a
// golden cannot name it.
func toolchainLine(t *testing.T, target, aggregate string) string {
	t.Helper()
	return fmt.Sprintf("toolchain\ttarget=%s\taggregate=%s", toolchainOf(t, target), toolchainOf(t, aggregate))
}

func toolchainOf(t *testing.T, path string) string {
	t.Helper()
	var doc struct {
		EffectiveContext struct {
			Toolchain *string `json:"toolchain"`
		} `json:"effective_context"`
	}
	if err := json.Unmarshal([]byte(readFile(t, path)), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.EffectiveContext.Toolchain == nil {
		t.Fatal("the document records no toolchain")
	}
	return *doc.EffectiveContext.Toolchain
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

	// The aggregate alone retaining is enough: the target's emptied, the
	// aggregate's kept. A rule that needed both sides would score this.
	code, out, _ = check(t, aggregate, local)
	if code != exitUnscored || !strings.Contains(out, "retaining_via_local\ttarget=0\taggregate=1\n") ||
		!strings.HasSuffix(out, "verdict\tunscored\n") {
		t.Fatalf("aggregate-only S_X^local: exit %d, stdout:\n%s", code, out)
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
// a different effective_context. No comparison is made and nothing is
// printed.
func TestDifferentContextsAreRefused(t *testing.T) {
	runtime := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	tests := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{Tests: "include"})
	code, out, errs := check(t, runtime, tests)
	if code != exitError || out != "" || !strings.Contains(errs, "effective_context differ in tests") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

// TestContextRuleFollowsComparability is §2.2.2's split: a toolchain
// difference is a warning and the comparison proceeds; a graph-affecting
// difference is refused - a workspace the repository does not have among
// them, O11's ruling 2 - and so is a key this checker does not know. The
// analysis root's declared directives are not §2.2 inputs and are not
// compared.
func TestContextRuleFollowsComparability(t *testing.T) {
	target := surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{})
	aggregate := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})
	setContext := func(key string, v any) string {
		return mutate(t, readFile(t, aggregate), func(doc map[string]any) {
			doc["effective_context"].(map[string]any)[key] = v
		})
	}

	code, out, errs := check(t, target, setContext("toolchain", "go0.0.1"))
	if code != exitUnchanged || !strings.Contains(errs, "warning: the documents' toolchains differ") ||
		!strings.Contains(out, "toolchain\ttarget="+toolchainOf(t, target)+"\taggregate=go0.0.1\n") {
		t.Fatalf("toolchain: exit %d, stderr %q, stdout:\n%s", code, errs, out)
	}

	// "A toolchain difference changes no exit status" (ADR-0005,
	// *Implementation notes*): a pair that differs is still changed, and its
	// pairs are still printed.
	differing := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	code, out, errs = check(t, differing, setContext("toolchain", "go0.0.1"))
	if code != exitChanged || !strings.Contains(errs, "warning: the documents' toolchains differ") ||
		!strings.HasSuffix(out, "only_in_target\tcorp.example/a\tcorp.example/b/q\n"+
			"only_in_aggregate\tcorp.example/a\tcorp.example/a/p\nverdict\tchanged\n") {
		t.Fatalf("toolchain, relations differing: exit %d, stderr %q, stdout:\n%s", code, errs, out)
	}

	for _, c := range []struct {
		key  string
		v    any
		want string
	}{
		{"workspace", []any{"example.com/ts", "example.com/synthetic"}, "differ in workspace"},
		{"goos", "plan9", "differ in goos"},
		{"unknown_input", true, "differ in unknown_input"},
	} {
		t.Run(c.key, func(t *testing.T) {
			code, out, errs := check(t, target, setContext(c.key, c.v))
			if code != exitError || out != "" || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
			}
		})
	}

	for _, key := range []string{"declared_go", "declared_toolchain"} {
		if code, _, errs := check(t, target, setContext(key, "9.9")); code != exitUnchanged || errs != "" {
			t.Fatalf("%s: exit %d, stderr %q", key, code, errs)
		}
	}
}

// TestConfigurationIdentityIsCompared: "Any result produced under an
// ownership assertion is not comparable to one produced without" (§4.7),
// and §8.4 puts the configuration's digest in a result's identity. A
// configuration on one side only, either way, and two configurations whose
// digests differ, are each refused with exit 2 and no comparison output.
// The two configurations differ in their bytes alone, so the refusal follows
// the digest and not what the configuration asserts. The same configuration
// on both sides is compared as usual.
func TestConfigurationIdentityIsCompared(t *testing.T) {
	dir := t.TempDir()
	one, two := filepath.Join(dir, "one.json"), filepath.Join(dir, "two.json")
	for path, body := range map[string]string{one: `{"ownership":{}}`, two: `{"ownership": {}}`} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const fixture = "testdata/scoping"
	target := surfaceFile(t, fixture, []string{"./cmd/u"}, buildctx.Flags{})
	aggregate := surfaceFile(t, fixture, []string{"./..."}, buildctx.Flags{})
	targetOne := surfaceFileConfig(t, fixture, []string{"./cmd/u"}, one)
	aggregateOne := surfaceFileConfig(t, fixture, []string{"./..."}, one)
	aggregateTwo := surfaceFileConfig(t, fixture, []string{"./..."}, two)

	if code, out, errs := check(t, targetOne, aggregateOne); code != exitUnchanged || errs != "" ||
		!strings.HasSuffix(out, "verdict\tunchanged\n") {
		t.Fatalf("same configuration: exit %d, stderr %q, stdout:\n%s", code, errs, out)
	}
	for _, c := range []struct {
		name, target, aggregate, want string
	}{
		{"aggregate only", target, aggregateOne, "only the aggregate document carries an ownership configuration"},
		{"target only", targetOne, aggregate, "only the target document carries an ownership configuration"},
		{"different digests", targetOne, aggregateTwo, "configuration digests differ"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errs := check(t, c.target, c.aggregate)
			if code != exitError || out != "" || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want exit 2, no stdout, stderr containing %q",
					code, out, errs, c.want)
			}
		})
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
	if err := report.ImpactJSON(&impact, documentProducer, res, modA); err != nil {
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

// TestTheProgramUsesNoOtherPackageOfTheModule: the checker "imports no analyzer
// package, decodes the documents itself, and is not a depmag subcommand"
// (ADR-0005, *Implementation notes*).
//
// This is broader than the ADR's wording, which forbids analyzer packages: any
// other package of the module fails it, reached directly or through another
// package. The corpus runner's end-to-end test, since removed, built the checker
// from its own sources alone and so held it to that. It also leaves no list of
// which packages are the analyzer's to keep up to date.
//
// Without -test, `go list` reads the program's own files. The tests in this
// directory import the analyzer to write their documents, and are not read.
func TestTheProgramUsesNoOtherPackageOfTheModule(t *testing.T) {
	const module, program = "github.com/lucaf/depmag", "github.com/lucaf/depmag/internal/scopecheck"
	root := mustAbs(t, "../..")
	r := gotool.NewRunner(root, false)
	// -deps lists every package the build uses, not only the direct imports.
	cmd := exec.Command(r.Bin, "list", "-mod=readonly", "-deps",
		"-f", `{{with .Module}}{{if eq .Path "`+module+`"}}{{$.ImportPath}}{{end}}{{end}}`, "./internal/scopecheck")
	cmd.Dir, cmd.Env = root, r.Environ
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps: %v\n%s", err, stderr.String())
	}
	listed := false
	for _, p := range strings.Fields(string(out)) {
		if p == program {
			listed = true
			continue
		}
		t.Errorf("the checker's build uses %s", p)
	}
	if !listed {
		t.Errorf("go list -deps does not list %s; the test reads nothing:\n%s", program, out)
	}
}

// The invocation ADR-0005 documents, exactly. TestDocumentedInvocation reads
// it from the record and fails if the record says anything else, so the
// commands it runs are the record's and not this file's.
var documentedInvocation = []string{
	"go build -o BIN ./internal/scopecheck",
	"BIN TARGET.json AGGREGATE.json",
}

// invocationIn returns the lines of the first ```text block after the
// *Invocation.* label in an ADR, with their list indentation removed.
func invocationIn(t *testing.T, record string) []string {
	t.Helper()
	i := strings.Index(record, "**Invocation.**")
	if i < 0 {
		t.Fatal("the record has no **Invocation.** label")
	}
	var lines []string
	in := false
	for _, l := range strings.Split(record[i:], "\n") {
		l = strings.TrimSpace(l)
		switch {
		case !in && l == "```text":
			in = true
		case in && l == "```":
			return lines
		case in:
			lines = append(lines, l)
		}
	}
	t.Fatal("the invocation block is not closed")
	return nil
}

// TestDocumentedInvocation runs the documented path - build the program, run
// the binary - from the module root, as a corpus report would, and reads each
// exit status from the process. `go run` is not that path: it reports every
// non-zero status of the program as 1 (code review of 2026-10-15, go1.27.1),
// so the records must not name it.
func TestDocumentedInvocation(t *testing.T) {
	root := mustAbs(t, "../..")
	adr := readFile(t, filepath.Join(root, "docs/decisions/ADR-0005-corpus-sample-unit.md"))
	if got := invocationIn(t, adr); !reflect.DeepEqual(got, documentedInvocation) {
		t.Fatalf("ADR-0005 documents %q; this test runs %q", got, documentedInvocation)
	}
	register := readFile(t, filepath.Join(root, "docs/decisions/PENDING-DECISIONS.md"))
	for _, l := range documentedInvocation {
		if !strings.Contains(register, "`"+l+"`") {
			t.Fatalf("O12 does not state %q", l)
		}
	}
	for name, text := range map[string]string{"ADR-0005": adr, "the register": register,
		"scopecheck.go": readFile(t, "scopecheck.go")} {
		if strings.Contains(text, "go run ./internal/scopecheck") {
			t.Fatalf("%s names `go run ./internal/scopecheck`, which loses exits 2 and 3", name)
		}
	}

	bin := filepath.Join(t.TempDir(), "scopecheck")
	build := strings.Fields(strings.ReplaceAll(documentedInvocation[0], "BIN", bin))
	r := gotool.NewRunner(root, false)
	cmd := exec.Command(r.Bin, build[1:]...)
	cmd.Dir, cmd.Env = root, r.Environ
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", documentedInvocation[0], err, out)
	}

	scopingT := surfaceFile(t, "testdata/scoping", []string{"./cmd/t"}, buildctx.Flags{})
	scopingU := surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{})
	scopingAll := surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{})
	incomplete := setIncomplete(t, scopingAll)

	for _, c := range []struct {
		name string
		args []string
		code int
	}{
		{"unchanged", []string{scopingU, scopingAll}, exitUnchanged},
		{"changed", []string{scopingT, scopingAll}, exitChanged},
		{"no comparison", []string{scopingT}, exitError},
		{"unscored", []string{scopingT, incomplete}, exitUnscored},
	} {
		t.Run(c.name, func(t *testing.T) {
			line := strings.Fields(documentedInvocation[1])
			if line[0] != "BIN" || len(line) != 3 {
				t.Fatalf("unexpected run line %q", documentedInvocation[1])
			}
			cmd := exec.Command(bin, c.args...)
			cmd.Dir = root
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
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
			// The process prints what run prints, each stream on its own:
			// "a diagnostic goes to standard error and nothing to standard
			// output" (ADR-0005, *Implementation notes*).
			_, want, wantErr := check(t, c.args...)
			if stdout.String() != want {
				t.Fatalf("stdout:\n%s\nwant:\n%s", stdout.String(), want)
			}
			if stderr.String() != wantErr || (c.code == exitError) != (wantErr != "") {
				t.Fatalf("stderr:\n%s\nwant:\n%s", stderr.String(), wantErr)
			}
		})
	}
}
