package collect

import (
	"errors"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
)

// DEFECTS.md D60: `go list -deps -test` can list two different packages under
// one ID, and DepMag, which keys a package by its ID, kept the later one. The
// trees are written into a temporary directory by each test, since a
// directory ending in .test is ignored by the repository.
//
// dottest builds and tests cleanly. cmd/m.test is a real package whose ID is
// the one the Go command gives the test main it generates for cmd/m. With the
// two kept apart the answer is root corp.example/y, REACH = LOST = {y},
// reached by the real package's import, under every mode; at 4c63cc0 the
// test-aware modes kept the generated main and reported no root, attribution
// complete.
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

var duplicateIDCases = []struct {
	tree, pattern, id string
	excludeRoots      []string // the roots --tests=exclude reports, R = L = {root}
}{
	{"dottest", "./...", "example.com/dt/cmd/m.test", []string{"corp.example/y"}},
	{"cyd2", "./p", "example.com/col/p_test [example.com/col/p.test]", nil},
}

func duplicateIDTree(t *testing.T, name string) string {
	t.Helper()
	dir := canonical(t, t.TempDir())
	writeFiles(t, dir, duplicateIDTrees[name])
	return dir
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
		res := collectIn(t, dir, []string{c.pattern}, "exclude")
		var roots []string
		for _, ra := range res.Attribution().Roots {
			roots = append(roots, string(ra.Module))
			if got := ids(ra.ReachablePackages); len(got) != 1 || got[0] != string(ra.Module) {
				t.Errorf("%s exclude: root %s reaches %v, want itself alone", c.tree, ra.Module, got)
			}
		}
		if strings.Join(roots, " ") != strings.Join(c.excludeRoots, " ") {
			t.Errorf("%s exclude: roots %v, want %v", c.tree, roots, c.excludeRoots)
		}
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
			if !strings.Contains(err.Error(), `the first imports "corp.example/y" and the second does not`) {
				t.Errorf("%s %s: the diagnostic does not name the lost import: %v", c.tree, mode, err)
			}
		}
	}
}

// The per-pattern probe of a target that matched nothing runs the same load:
// the conflict it meets is the load's failure, not one more pattern matching
// nothing. Under exclude the probe meets no conflict and names ./nosuch.
func TestAConflictMetByTheProbeIsNotAZeroMatch(t *testing.T) {
	dir := duplicateIDTree(t, "dottest")
	patterns := []string{"./nosuch", "./..."}
	_, err := Collect(Options{Dir: dir, Patterns: patterns, Flags: buildctx.Flags{Tests: "include"}})
	var ce *gotool.ConflictError
	if !errors.As(err, &ce) || errors.Is(err, ErrNoMatch) {
		t.Errorf("include: err = %v, want the conflict and no zero-match", err)
	}
	_, err = Collect(Options{Dir: dir, Patterns: patterns, Flags: buildctx.Flags{Tests: "exclude"}})
	if !errors.Is(err, ErrNoMatch) || !strings.HasSuffix(err.Error(), ": ./nosuch") {
		t.Errorf("exclude: err = %v, want a zero-match naming ./nosuch", err)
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
