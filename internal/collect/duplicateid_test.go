package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

// DEFECTS.md D60: `go list -deps -test` can list two different packages under
// one ID, and DepMag, which keys a package by its ID, kept the later one. The
// trees are written into a temporary directory by each test, since a
// directory ending in .test is ignored by the repository.
//
// dottest builds and tests cleanly. cmd/m.test is a real package whose ID is
// the one the Go command gives the test main it generates for cmd/m. With the
// two kept apart (dotrename, below) the answer is root corp.example/y,
// REACH = LOST = {y}, reached by the real package's import; under only the
// root is listed with zeroes, since it is reached without a test. At 4c63cc0
// the test-aware modes kept the generated main, and surface reported no root
// with ownership_complete true.
//
// cyd2 does not build its test: p_test is a real package, and its test
// variant takes the ID of p's external test package. The variant imports y;
// the external test package, the one kept at 4c63cc0, does not. Without its
// tests ./p loads p alone and has no root.
var duplicateIDTrees = map[string]map[string]string{
	"dottest": {
		"go.mod":                     "module example.com/dt\n\ngo 1.24\n\nrequire corp.example/y v1.0.0\n",
		"cmd/m/main.go":              "package main\n\nfunc main() {}\n",
		"cmd/m/m_test.go":            "package main\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) {}\n",
		"cmd/m.test/main.go":         "package main\n\nimport \"corp.example/y\"\n\nfunc main() { y.F() }\n",
		"vendor/corp.example/y/y.go": "package y\n\nfunc F() {}\n",
		"vendor/modules.txt":         "# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n",
	},
	// dotmod, the semantic review of e499870's module-path layout: cmd/m imports
	// a vendored module whose path is the ID of the test main generated for
	// cmd/m. The two records differ in Name first, and in their modules.
	"dotmod": {
		"go.mod": "module example.com/a\n\ngo 1.24\n\nrequire (\n\tcorp.example/y v1.0.0\n" +
			"\texample.com/a/cmd/m.test v1.0.0\n)\n",
		"cmd/m/main.go":   "package main\n\nimport mt \"example.com/a/cmd/m.test\"\n\nfunc main() { mt.G() }\n",
		"cmd/m/m_test.go": "package main\n\nimport \"testing\"\n\nfunc TestM(t *testing.T) {}\n",
		"vendor/example.com/a/cmd/m.test/mt.go": "package mtest\n\nimport \"corp.example/y\"\n\n" +
			"func G() { y.F() }\n",
		"vendor/corp.example/y/y.go": "package y\n\nfunc F() {}\n",
		"vendor/modules.txt": "# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n" +
			"# example.com/a/cmd/m.test v1.0.0\n## explicit; go 1.24\nexample.com/a/cmd/m.test\n",
	},
	"cyd2": {
		"go.mod":      "module example.com/col\n\ngo 1.24\n\nrequire (\n\tcorp.example/x v1.0.0\n\tcorp.example/y v1.0.0\n)\n",
		"p/p.go":      "package p\n\nfunc F() {}\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { F() }\n",
		"p/x_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\tpt \"example.com/col/p_test\"\n)\n\n" +
			"func TestX(t *testing.T) { pt.G() }\n",
		"p_test/p.go": "package p_test\n\nimport (\n\t\"corp.example/y\"\n\t\"example.com/col/p\"\n)\n\n" +
			"func G() { p.F(); y.F() }\n",
		"q/q.go":                     "package q\n\nimport \"corp.example/x\"\n\nfunc F() { x.F() }\n",
		"vendor/corp.example/x/x.go": "package x\n\nimport \"example.com/col/p_test\"\n\nfunc F() { p_test.G() }\n",
		"vendor/corp.example/y/y.go": "package y\n\nfunc F() {}\n",
		"vendor/modules.txt": "# corp.example/x v1.0.0\n## explicit; go 1.24\ncorp.example/x\n" +
			"# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n",
	},
}

// The nearest negatives, each its twin above with the collision taken away
// and the directory names kept as close as the layout allows. Measured on
// go1.27.1, the test-aware load lists every ID once (31, 133 and 134
// records), and go test and go vet pass on all three:
//
//   - dotnotest is dottest without cmd/m/m_test.go: no test main is
//     generated, and the package in cmd/m.test is listed once, under its own
//     ID, in every mode. A refusal keyed on a directory named like a test
//     main refuses it.
//   - dotrename is dottest with cmd/m.test renamed cmd/mtest: the test main
//     example.com/dt/cmd/m.test is generated and listed once.
//   - cydrename is cyd2 without q and corp.example/x, which ./p never reaches,
//     and with p_test renamed ptest: p's external test package and ptest's
//     test variant have two IDs.
//
// Each answers root corp.example/y, REACH = LOST = {y}, under include and
// only alike: only's zeroes for dotnotest and dotrename are the reporting
// projection (the root is reached without a test), not the load.
var nearestNegativeTrees = map[string]map[string]string{
	"dotnotest": derivedTree("dottest", nil, "cmd/m/m_test.go"),
	"dotrename": derivedTree("dottest", map[string]string{
		"cmd/mtest/main.go": duplicateIDTrees["dottest"]["cmd/m.test/main.go"],
	}, "cmd/m.test/main.go"),
	"cydrename": {
		"go.mod":      "module example.com/col\n\ngo 1.24\n\nrequire corp.example/y v1.0.0\n",
		"p/p.go":      "package p\n\nfunc F() {}\n",
		"p/p_test.go": "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { F() }\n",
		"p/x_test.go": "package p_test\n\nimport (\n\t\"testing\"\n\n\tpt \"example.com/col/ptest\"\n)\n\n" +
			"func TestX(t *testing.T) { pt.G() }\n",
		"ptest/p.go": "package ptest\n\nimport (\n\t\"corp.example/y\"\n\t\"example.com/col/p\"\n)\n\n" +
			"func G() { p.F(); y.F() }\n",
		"vendor/corp.example/y/y.go": "package y\n\nfunc F() {}\n",
		"vendor/modules.txt":         "# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n",
	},
}

// dotempty is dottest with a directory holding no Go file, the semantic
// review's reproduction: ./empty/... matches nothing, and `go list` warns and
// exits 0, so the conflict is met while the records are decoded.
func init() {
	duplicateIDTrees["dotempty"] = derivedTree("dottest", map[string]string{"empty/README": "not Go\n"})
}

// derivedTree is a tree of duplicateIDTrees with files added and removed.
func derivedTree(base string, add map[string]string, remove ...string) map[string]string {
	out := map[string]string{}
	for p, body := range duplicateIDTrees[base] {
		out[p] = body
	}
	for _, p := range remove {
		delete(out, p)
	}
	for p, body := range add {
		out[p] = body
	}
	return out
}

var duplicateIDCases = []struct {
	tree, pattern, id string
	excludeRoots      []string // the roots --tests=exclude reports, each with R = L = {root}
}{
	{"dottest", "./...", "example.com/dt/cmd/m.test", []string{"corp.example/y"}},
	{"cyd2", "./p", "example.com/col/p_test [example.com/col/p.test]", nil},
}

func duplicateIDTree(t *testing.T, name string) string {
	t.Helper()
	files, ok := duplicateIDTrees[name]
	if !ok {
		files = nearestNegativeTrees[name]
	}
	dir := canonical(t, t.TempDir())
	writeFiles(t, dir, files)
	return dir
}

// rootsReachingThemselves checks that a result's roots are exactly want, each
// with REACH = LOST = {itself}.
func rootsReachingThemselves(t *testing.T, label string, res *Result, want []string) {
	t.Helper()
	var roots []string
	for _, ra := range res.Attribution().Roots {
		roots = append(roots, string(ra.Module))
		if got := ids(ra.ReachablePackages); len(got) != 1 || got[0] != string(ra.Module) {
			t.Errorf("%s: root %s reaches %v, want itself alone", label, ra.Module, got)
		}
	}
	if strings.Join(roots, " ") != strings.Join(want, " ") {
		t.Errorf("%s: roots %v, want %v", label, roots, want)
	}
	var lost []string
	for _, im := range res.Impact() {
		if got := ids(im.LostPackages); len(got) != 1 || got[0] != string(im.Root) {
			t.Errorf("%s: dropping %s loses %v, want itself alone", label, im.Root, got)
		}
		lost = append(lost, string(im.Root))
	}
	if strings.Join(lost, " ") != strings.Join(want, " ") {
		t.Errorf("%s: impact of roots %v, want %v", label, lost, want)
	}
}

// The precondition, measured: the Go command's own test-aware load lists the
// ID twice, as two different records, and its runtime load at most once.
func TestTheGoCommandListsTwoPackagesUnderOneID(t *testing.T) {
	gobin := realGo(t)
	for _, c := range duplicateIDCases {
		dir := duplicateIDTree(t, c.tree)
		test := rawRecords(t, gobin, dir, "off", "-pgo=off", true, []string{c.pattern})
		distinct := 0
		for r := range test {
			if p, _, _ := strings.Cut(r, "|"); p == c.id {
				distinct++
			}
		}
		if n := idCount(test, c.id); n != 2 || distinct != 2 {
			t.Errorf("%s: the test-aware load lists %s %d times as %d distinct records, want 2 and 2",
				c.tree, c.id, n, distinct)
		}
		if n := idCount(rawRecords(t, gobin, dir, "off", "-pgo=off", false, []string{c.pattern}), c.id); n > 1 {
			t.Errorf("%s: the runtime load lists %s %d times, want at most once", c.tree, c.id, n)
		}
	}
}

// Where the load holds the collision, under --tests=include and only, there
// is no result and the error names the ID; where it does not, under exclude,
// the answer is unchanged.
func TestALoadListingTwoPackagesUnderOneIDIsRefused(t *testing.T) {
	for _, c := range duplicateIDCases {
		dir := duplicateIDTree(t, c.tree)
		rootsReachingThemselves(t, c.tree+" exclude", collectIn(t, dir, []string{c.pattern}, "exclude"), c.excludeRoots)
		for _, mode := range []string{"include", "only"} {
			res, err := Collect(Options{Dir: dir, Patterns: []string{c.pattern}, Flags: buildctx.Flags{Tests: mode}})
			var ce *gotool.ConflictError
			if !errors.As(err, &ce) || ce.ID != c.id {
				t.Errorf("%s %s: result %v, err %v, want a conflict on %s", c.tree, mode, res != nil, err, c.id)
				continue
			}
			if res != nil || errors.Is(err, ErrNoMatch) {
				t.Errorf("%s %s: a result, or a zero-match, beside the conflict: %v", c.tree, mode, err)
			}
			if !strings.Contains(err.Error(), `imports "corp.example/y" and the`) {
				t.Errorf("%s %s: the diagnostic does not name the lost import: %v", c.tree, mode, err)
			}
		}
	}
}

// The refusal is of conflicting records, not of names: a layout keeping the
// directory names with no collision in its records, or renamed apart, is
// answered under every mode. The raw loads show why each is a negative.
func TestTheNearestLayoutsWithoutACollisionAreAnswered(t *testing.T) {
	gobin := realGo(t)
	for _, c := range []struct {
		tree, pattern string
		once          []string // IDs the test-aware load lists, each once
	}{
		{"dotnotest", "./...", []string{"example.com/dt/cmd/m.test"}},
		{"dotrename", "./...", []string{"example.com/dt/cmd/m.test", "example.com/dt/cmd/mtest"}},
		{"cydrename", "./p", []string{"example.com/col/p_test [example.com/col/p.test]",
			"example.com/col/ptest [example.com/col/p.test]"}},
	} {
		dir := duplicateIDTree(t, c.tree)
		listed := map[string]int{}
		for r, n := range rawRecords(t, gobin, dir, "off", "-pgo=off", true, []string{c.pattern}) {
			p, _, _ := strings.Cut(r, "|")
			listed[p] += n
		}
		for p, n := range listed {
			if n != 1 {
				t.Errorf("%s: the test-aware load lists %s %d times", c.tree, p, n)
			}
		}
		for _, id := range c.once {
			if listed[id] != 1 {
				t.Errorf("%s: the test-aware load lists %s %d times, want once", c.tree, id, listed[id])
			}
		}
		for _, mode := range []string{"include", "only"} {
			rootsReachingThemselves(t, c.tree+" "+mode, collectIn(t, dir, []string{c.pattern}, mode),
				[]string{"corp.example/y"})
		}
	}
}

// A conflict and a pattern matching nothing are both reported, the pattern
// first, named alone as §4.3.1 requires, and the conflict after it. dotempty's
// ./empty/... is met in the records of a load that exits 0, ./nosuch by the
// per-pattern probe of one that fails; for ./nosuch ./cmd/m ./cmd/m.test no
// single pattern's load holds both records, and the patterns that matched
// are loaded together. Under exclude there is no conflict and the pattern is
// reported alone; where every pattern matches, the conflict is.
func TestAConflictIsReportedAfterAPatternMatchingNothing(t *testing.T) {
	for _, c := range []struct {
		tree     string
		patterns []string
		bad, id  string // the unmatched pattern and the conflicting ID, "" for none
	}{
		{"dotempty", []string{"./nosuch", "./..."}, "./nosuch", "example.com/dt/cmd/m.test"},
		{"dotempty", []string{"./...", "./nosuch"}, "./nosuch", "example.com/dt/cmd/m.test"},
		{"dotempty", []string{"./empty/...", "./..."}, "./empty/...", "example.com/dt/cmd/m.test"},
		{"dotempty", []string{"./...", "./empty/..."}, "./empty/...", "example.com/dt/cmd/m.test"},
		{"dotempty", []string{"./...", "./cmd/m"}, "", "example.com/dt/cmd/m.test"},
		{"dotempty", []string{"./nosuch", "./cmd/m", "./cmd/m.test"}, "./nosuch", "example.com/dt/cmd/m.test"},
		{"cyd2", []string{"./nosuch", "./p"}, "./nosuch", "example.com/col/p_test [example.com/col/p.test]"},
	} {
		dir := duplicateIDTree(t, c.tree)
		for _, mode := range []string{"include", "only", "exclude"} {
			label := fmt.Sprintf("%s %v %s", c.tree, c.patterns, mode)
			id := c.id
			if mode == "exclude" {
				id = ""
			}
			if c.bad == "" && id == "" {
				collectIn(t, dir, c.patterns, mode)
				continue
			}
			res, err := Collect(Options{Dir: dir, Patterns: c.patterns, Flags: buildctx.Flags{Tests: mode}})
			if res != nil || err == nil {
				t.Errorf("%s: a result, err %v", label, err)
				continue
			}
			var lines []string
			if c.bad != "" {
				lines = append(lines, ErrNoMatch.Error()+": "+c.bad)
			}
			var ce *gotool.ConflictError
			if got := errors.As(err, &ce); got != (id != "") || got && ce.ID != id {
				t.Errorf("%s: err %v, want a conflict on %q", label, err, id)
			} else if got {
				lines = append(lines, ce.Error())
			}
			if errors.Is(err, ErrNoMatch) != (c.bad != "") {
				t.Errorf("%s: err %v, want a zero-match only for %q", label, err, c.bad)
			}
			if got := strings.Split(err.Error(), "\n"); !slices.Equal(got, lines) {
				t.Errorf("%s: the diagnostic reads\n%q\nwant\n%q", label, got, lines)
			}
		}
	}
}

// Where the two records belong to modules of different paths, both paths are
// named whatever field differs first. In dotmod the package name does: the
// vendored dependency is package mtest of module example.com/a/cmd/m.test,
// the generated test main package main of example.com/a. Under exclude no
// test main is generated, and the dependency is the root.
func TestAConflictNamesBothModulesWhateverDiffersFirst(t *testing.T) {
	dir := duplicateIDTree(t, "dotmod")
	const id = "example.com/a/cmd/m.test"
	if n := idCount(rawRecords(t, realGo(t), dir, "off", "-pgo=off", true, []string{"./..."}), id); n != 2 {
		t.Fatalf("the test-aware load lists %s %d times, want 2", id, n)
	}
	for _, mode := range []string{"include", "only"} {
		_, err := Collect(Options{Dir: dir, Patterns: []string{"./..."}, Flags: buildctx.Flags{Tests: mode}})
		var ce *gotool.ConflictError
		if !errors.As(err, &ce) || ce.ID != id {
			t.Fatalf("%s: err %v, want a conflict on %s", mode, err, id)
		}
		want := `the first is package "mtest" and the second package "main", and the first belongs to ` +
			`module "example.com/a/cmd/m.test" and the second to module "example.com/a"`
		if ce.Difference != want {
			t.Errorf("%s: the difference reads %q, want %q", mode, ce.Difference, want)
		}
	}
	res := collectIn(t, dir, []string{"./..."}, "exclude")
	if roots := res.Attribution().Roots; len(roots) != 1 || roots[0].Module != id {
		t.Fatalf("exclude: roots %+v, want %s alone", roots, id)
	}
}

// A pattern matched by one record of a conflicting pair alone still matched.
// In dotempty's test-aware load of ./cmd/m.test with ./cmd/m, the real package
// in cmd/m.test carries Match ./cmd/m.test and the test main generated for
// cmd/m, under the same ID, carries none; ./cmd/m is matched by cmd/m and its
// test variant. So no pattern is unmatched, and the conflict is reported
// alone, or after ./empty/..., which does match nothing. Checks reading the
// later record of the pair alone would call ./cmd/m.test unmatched.
func TestAPatternMatchedByOneRecordOfAPairIsMatched(t *testing.T) {
	dir := duplicateIDTree(t, "dotempty")
	const id = "example.com/dt/cmd/m.test"
	cmd := exec.Command(realGo(t), "list", "-pgo=off", "-deps", "-test", "-json", "./cmd/m.test", "./cmd/m")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOENV=off", "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var matches []string
	for dec := json.NewDecoder(bytes.NewReader(out)); ; {
		var r struct {
			ImportPath string
			Match      []string
		}
		if err := dec.Decode(&r); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if r.ImportPath == id {
			matches = append(matches, strings.Join(r.Match, " "))
		}
	}
	if want := []string{"./cmd/m.test", ""}; !slices.Equal(matches, want) {
		t.Fatalf("the records of %s carry Match %q, want %q", id, matches, want)
	}
	for _, c := range []struct {
		patterns []string
		bad      string
	}{
		{[]string{"./cmd/m.test", "./cmd/m"}, ""},
		{[]string{"./cmd/m", "./cmd/m.test"}, ""},
		{[]string{"./cmd/m.test", "./cmd/m", "./empty/..."}, "./empty/..."},
	} {
		for _, mode := range []string{"include", "only"} {
			res, err := Collect(Options{Dir: dir, Patterns: c.patterns, Flags: buildctx.Flags{Tests: mode}})
			var ce *gotool.ConflictError
			if res != nil || !errors.As(err, &ce) || ce.ID != id {
				t.Errorf("%v %s: result %v, err %v, want a conflict on %s", c.patterns, mode, res != nil, err, id)
				continue
			}
			var want []string
			if c.bad != "" {
				want = append(want, ErrNoMatch.Error()+": "+c.bad)
			}
			want = append(want, ce.Error())
			if got := strings.Split(err.Error(), "\n"); !slices.Equal(got, want) {
				t.Errorf("%v %s: the diagnostic reads\n%q\nwant\n%q", c.patterns, mode, got, want)
			}
		}
	}
}

// Constructed records: the target's own findings are read from both records
// of a conflicting pair, and its matched packages are said to own no module
// (§4.3.1) only when no record listed under the ID belongs to one.
func TestOwningNoModuleIsDecidedOverEveryRecordOfAnID(t *testing.T) {
	const id = "example.com/a/cmd/m.test"
	mod := &gotool.RawModule{Path: "example.com/a"}
	for _, c := range []struct {
		name          string
		first, second *gotool.RawModule
		all           bool
	}{{"neither has a module", nil, nil, true}, {"the first has", mod, nil, false}, {"the second has", nil, mod, false}} {
		raw := []gotool.RawPackage{{ImportPath: id, Module: c.first}, {ImportPath: id, Module: c.second}}
		if _, all := ownsNoModule([]model.PackageID{id}, raw); all != c.all {
			t.Errorf("%s: owns no module = %v, want %v", c.name, all, c.all)
		}
	}
}

// Controls. Repeated and overlapping patterns are accepted, test variants
// included. The Go command merges them itself: measured here, it lists every
// ID once, so this exercises no repetition of a record, only the patterns.
// gotool's conflict_test.go holds the constructed repetitions.
func TestRepeatedPatternsAreAcceptedAndListedOnce(t *testing.T) {
	gobin := realGo(t)
	dir := fixture(t, "testseeds")
	patterns := []string{"./app/a", "./app/a", "./app/...", "./app/a/..."}
	listed := map[string]int{}
	for r, n := range rawRecords(t, gobin, dir, "", "-pgo=off", true, patterns) {
		p, _, _ := strings.Cut(r, "|")
		listed[p] += n
	}
	for p, n := range listed {
		if n != 1 {
			t.Errorf("the Go command lists %s %d times", p, n)
		}
	}
	for _, mode := range []string{"exclude", "include", "only"} {
		res := collectIn(t, dir, patterns, mode)
		if mode == "exclude" {
			continue
		}
		if !paths(res)["example.com/app/b [example.com/app/a.test]"] {
			t.Errorf("%s: the test variant of b is missing", mode)
		}
	}
	dir = duplicateIDTree(t, "dottest")
	collectIn(t, dir, []string{"./...", "./cmd/m", "./cmd/m"}, "exclude")
}
