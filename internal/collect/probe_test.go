package collect

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
)

// DEFECTS.md D51 and D62. When a target's load fails and its stderr holds
// something a pattern matching nothing prints (gotool.Error.NoMatch), each
// pattern is loaded on its own (probeUnresolved). A pattern is named as
// matching nothing only when its own load establishes it; a load that failed
// otherwise establishes nothing, and where no pattern is established the
// target's own failure is reported as the Go command gave it.
//
// dotbroken is D62's tree: D60's dottest, with a directory holding no Go
// file, a package importing a module nothing provides, and D51's package
// importing a path missing from std. The stderr of each load, measured with
// the Go command alone on go1.26.3, go1.26.8 and go1.27.1, offline:
//
//	./app          app/main.go:4:2: package nosuchstd/pkg is not in std (<GOROOT>/src/nosuchstd/pkg)
//	./broken       broken/b.go:3:8: cannot find module providing package corp.example/missing: …
//	./empty/...    go: warning: "./empty/..." matched no packages, exit 0
//
// D51's package is ./app, not under cmd/, so that ./cmd/... loads as in D62's
// tree.
func init() {
	duplicateIDTrees["dotbroken"] = derivedTree("dottest", map[string]string{
		"empty/README": "not Go\n",
		"broken/b.go":  "package broken\n\nimport _ \"corp.example/missing\"\n",
		"app/main.go":  "package main\n\nimport (\n\t_ \"nosuchstd/pkg\"\n)\n\nfunc main() {}\n",
	})
}

var allTestModes = []string{"exclude", "include", "only"}

// wantTargetFailure fails the test unless err is the target's own failed
// load, as the Go command gave it for every pattern at once, and no pattern
// is named as matching nothing.
func wantTargetFailure(t *testing.T, label string, err error, mode string, patterns []string, says string) {
	t.Helper()
	args := []string{"list", "-pgo=off", "-deps", "-json"}
	if mode != "exclude" {
		args = []string{"list", "-pgo=off", "-deps", "-test", "-json"}
	}
	args = append(args, patterns...)
	var ge *gotool.Error
	switch {
	case err == nil:
		t.Errorf("%s: no error", label)
	case errors.Is(err, ErrNoMatch) || strings.Contains(err.Error(), "matches no package"):
		t.Errorf("%s: a pattern named as matching nothing: %v", label, err)
	case !errors.As(err, &ge) || !slices.Equal(ge.Args, args):
		t.Errorf("%s: err %v, want the failure of go %s", label, err, strings.Join(args, " "))
	case !strings.Contains(err.Error(), says):
		t.Errorf("%s: err %v, want it to say %q", label, err, says)
	}
}

// D51. ./app matched a package; its load failed on an import missing
// from std, and that is the failure, alone or beside a pattern that loads,
// in either order, in each test mode, and as a file argument. On 983a22e
// each was "target matches no package", naming every pattern given.
func TestAnImportMissingFromStdIsTheTargetsFailure(t *testing.T) {
	dir := duplicateIDTree(t, "dotbroken")
	for _, patterns := range [][]string{
		{"./app"},
		{"./app", "./cmd/m"},
		{"./cmd/m", "./app"},
		{"./app/main.go"},
	} {
		for _, mode := range allTestModes {
			label := fmt.Sprintf("%v %s", patterns, mode)
			res, err := Collect(Options{Dir: dir, Patterns: patterns, Flags: buildctx.Flags{Tests: mode}})
			if res != nil {
				t.Errorf("%s: a result", label)
			}
			wantTargetFailure(t, label, err, mode, patterns, "package nosuchstd/pkg is not in std")
		}
	}
}

// D62. Beside a pattern matching nothing, a pattern whose load failed
// otherwise is not named; the pattern matching nothing is, alone. Where the
// patterns' loads establish D60's conflict, it follows, as before: within
// ./cmd/...'s own load, or from the load of the patterns that matched
// (./cmd/m ./cmd/m.test), which leaves out ./broken. Under exclude no test
// main is generated, and there is no conflict. On 983a22e every row also
// named ./broken; the fourth, at main's re-load, kept the conflict.
func TestBesideAPatternMatchingNothingAFailedLoadIsNotNamed(t *testing.T) {
	dir := duplicateIDTree(t, "dotbroken")
	const id = "example.com/dt/cmd/m.test"
	for _, c := range []struct {
		patterns []string
		bad      string
		conflict bool // under include and only
	}{
		{[]string{"./empty/...", "./broken"}, "./empty/...", false},
		{[]string{"./broken", "./empty/..."}, "./empty/...", false},
		{[]string{"./nosuch", "./broken"}, "./nosuch", false},
		{[]string{"./empty/...", "./broken", "./cmd/..."}, "./empty/...", true},
		{[]string{"./nosuch", "./broken", "./cmd/m", "./cmd/m.test"}, "./nosuch", true},
		{[]string{"./app", "./nosuch", "./cmd/m", "./cmd/m.test"}, "./nosuch", true},
	} {
		for _, mode := range allTestModes {
			label := fmt.Sprintf("%v %s", c.patterns, mode)
			res, err := Collect(Options{Dir: dir, Patterns: c.patterns, Flags: buildctx.Flags{Tests: mode}})
			if res != nil || err == nil {
				t.Errorf("%s: a result, err %v", label, err)
				continue
			}
			lines := []string{ErrNoMatch.Error() + ": " + c.bad}
			var ce *gotool.ConflictError
			wantConflict := c.conflict && mode != "exclude"
			if got := errors.As(err, &ce); got != wantConflict || got && ce.ID != id {
				t.Errorf("%s: err %v, want a conflict %v", label, err, wantConflict)
			} else if got {
				lines = append(lines, ce.Error())
			}
			if got := strings.Split(err.Error(), "\n"); !slices.Equal(got, lines) {
				t.Errorf("%s: the diagnostic reads\n%q\nwant\n%q", label, got, lines)
			}
		}
	}
}

// Where no pattern's own load establishes that it matches nothing, the
// target's own failure is reported, then any conflict the loads that
// succeeded establish. ./app ./cmd/m ./cmd/m.test is D51's failure
// beside D60's conflict, which only the load of ./cmd/m and ./cmd/m.test
// together holds; on 983a22e it was ./app named as matching nothing, then
// the conflict. ./app ./broken fails twice over and is the whole load's
// failure, which names neither failure as a pattern matching nothing.
func TestWhereNoPatternIsEstablishedTheTargetsFailureIsReported(t *testing.T) {
	dir := duplicateIDTree(t, "dotbroken")
	for _, c := range []struct {
		patterns []string
		conflict bool // under include and only
	}{
		{[]string{"./app", "./cmd/m", "./cmd/m.test"}, true},
		{[]string{"./app", "./broken"}, false},
		{[]string{"./broken", "./app"}, false},
	} {
		for _, mode := range allTestModes {
			label := fmt.Sprintf("%v %s", c.patterns, mode)
			res, err := Collect(Options{Dir: dir, Patterns: c.patterns, Flags: buildctx.Flags{Tests: mode}})
			if res != nil {
				t.Errorf("%s: a result", label)
			}
			wantTargetFailure(t, label, err, mode, c.patterns, "package nosuchstd/pkg is not in std")
			var ce *gotool.ConflictError
			wantConflict := c.conflict && mode != "exclude"
			if got := errors.As(err, &ce); got != wantConflict {
				t.Errorf("%s: err %v, want a conflict %v", label, err, wantConflict)
			} else if got {
				lines := strings.Split(err.Error(), "\n")
				if lines[len(lines)-1] != ce.Error() {
					t.Errorf("%s: the conflict is not reported last:\n%q", label, lines)
				}
			}
		}
	}
}

// The forms of a pattern matching nothing that the Go command fails on, each
// beside a pattern that matches, in either order, and every pattern of a
// target matching nothing: each is named, and nothing else is. Every row
// here was named on 983a22e too; they hold that classifying each pattern by
// its own load, and returning every pattern so established, names them still.
// ./nosuch/foo... is a wildcard inside an element, whose walk starts at
// ./nosuch/ (`pattern ./nosuch/foo...: lstat ./nosuch/: no such file or
// directory`, measured). ./nosuch//..., .\nosuch\... and the absolute
// spelling are printed by the Go command as cleanPattern cleans them; the
// diagnostic names each as typed.
func TestEachPatternMatchingNothingIsNamed(t *testing.T) {
	dir := duplicateIDTree(t, "dotbroken")
	abs := filepath.Join(dir, "nosuch") + "/..."
	single := []string{"./nosuch", "./nosuch/...", "./nosuch/foo...", "./cmd/nosuch/...", "./empty",
		"./empty/...", "nosuchstd/pkg", "./nosuch//...", `.\nosuch\...`, abs}
	var cases [][]string
	for _, p := range single {
		cases = append(cases, []string{p}, []string{"./cmd/m", p}, []string{p, "./cmd/m"})
	}
	cases = append(cases,
		[]string{"./nosuch", "./empty"},
		[]string{"./empty", "./nosuch/...", "nosuchstd/pkg"},
		[]string{"./empty/...", "./nosuch"},
	)
	for _, patterns := range cases {
		for _, mode := range []string{"exclude", "include"} {
			label := fmt.Sprintf("%v %s", patterns, mode)
			res, err := Collect(Options{Dir: dir, Patterns: patterns, Flags: buildctx.Flags{Tests: mode}})
			var bad []string
			for _, p := range patterns {
				if p != "./cmd/m" {
					bad = append(bad, p)
				}
			}
			want := ErrNoMatch.Error() + ": " + strings.Join(bad, " ")
			if res != nil || err == nil || err.Error() != want {
				t.Errorf("%s: result %v, err %v, want %q", label, res != nil, err, want)
			}
		}
	}
	// The same spellings of a pattern that matches load and render as the
	// pattern does (the success path, whose cleaning this repair leaves as
	// it was).
	for _, p := range []string{"./cmd/m", "./cmd//m", `.\cmd\m`, filepath.Join(dir, "cmd", "m")} {
		res := collectIn(t, dir, []string{p}, "exclude")
		if !slices.Equal(res.Target, []string{"./cmd/m"}) {
			t.Errorf("%s: target %v, want [./cmd/m]", p, res.Target)
		}
	}
}

// A file argument is the synthetic command-line-arguments package, which
// owns no module (§4.3.1), and is refused on that anchor, not as matching
// nothing. The Go command refuses a file argument beside a package pattern,
// a pattern matching nothing among them; that failure is reported as it
// gave it, before and after this repair.
func TestFileArgumentsKeepTheirRefusals(t *testing.T) {
	dir := duplicateIDTree(t, "dotbroken")
	_, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/m/main.go"}})
	wantClass(t, err, ErrNoModule, ErrNoMatch)
	for _, patterns := range [][]string{
		{"./cmd/m/main.go", "./cmd/m"},
		{"./cmd/m/main.go", "./empty/..."},
		{"./cmd/m/main.go", "./nosuch"},
	} {
		_, err := Collect(Options{Dir: dir, Patterns: patterns})
		wantTargetFailure(t, fmt.Sprint(patterns), err, "exclude", patterns, "named files must be .go files")
	}
}

// A package that matched, whose load fails under a user's -overlay. In the
// first, an embed pattern's file is absent (`cmd/emb/main.go:5:12: pattern
// *.txt: stat <dir>/cmd/emb/gone.txt: no such file or directory`); in the
// second, a wildcard's packages load and the
// overlay names a file in a directory absent on disk (`pattern ./good/...:
// stat <dir>/good/ghost/x.go: no such file or directory`). Both measured on
// go1.26.3, go1.26.8 and go1.27.1. On 983a22e each was "target matches no
// package", alone and beside a pattern that loads. Beside ./empty/..., that
// pattern alone is named.
func TestAPatternFailingUnderAnOverlayIsNotAZeroMatch(t *testing.T) {
	dir := canonical(t, t.TempDir())
	writeFiles(t, dir, map[string]string{
		"go.mod":           "module example.com/ov\n\ngo 1.24\n",
		"cmd/ok/main.go":   "package main\n\nfunc main() {}\n",
		"cmd/emb/main.go":  "package main\n\nimport _ \"embed\"\n\n//go:embed *.txt\nvar s string\n\nfunc main() { _ = s }\n",
		"cmd/emb/a.txt":    "a\n",
		"good/a/a.go":      "package a\n",
		"good/b/main.go":   "package main\n\nimport _ \"example.com/ov/good/a\"\n\nfunc main() {}\n",
		"empty/README":     "not Go\n",
		"ov/embed.json":    fmt.Sprintf(`{"Replace":{%q:%q}}`, filepath.Join(dir, "cmd/emb/gone.txt"), filepath.Join(dir, "cmd/emb/gone.txt")),
		"ov/wildcard.json": fmt.Sprintf(`{"Replace":{%q:%q}}`, filepath.Join(dir, "good/ghost/x.go"), filepath.Join(dir, "good/ghost/x.go")),
	})
	for _, c := range []struct {
		overlay, pattern, says string
	}{
		{"embed.json", "./cmd/emb", "pattern *.txt: stat ./cmd/emb/gone.txt: no such file or directory"},
		{"wildcard.json", "./good/...", "pattern ./good/...: stat ./good/ghost/x.go: no such file or directory"},
	} {
		t.Run(c.overlay, func(t *testing.T) {
			t.Setenv("GOFLAGS", "-overlay="+filepath.Join(dir, "ov", c.overlay))
			for _, patterns := range [][]string{{c.pattern}, {"./cmd/ok", c.pattern}} {
				_, err := Collect(Options{Dir: dir, Patterns: patterns})
				wantTargetFailure(t, fmt.Sprint(patterns), err, "exclude", patterns, c.says)
			}
			_, err := Collect(Options{Dir: dir, Patterns: []string{"./empty/...", c.pattern}})
			if want := ErrNoMatch.Error() + ": ./empty/..."; err == nil || err.Error() != want {
				t.Errorf("./empty/... %s: err %v, want %q", c.pattern, err, want)
			}
			collectIn(t, dir, []string{"./cmd/ok"}, "exclude")
		})
	}
	if _, err := os.Stat(filepath.Join(dir, "good", "ghost")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("good/ghost: %v; the overlay's directory must be absent on disk", err)
	}
}

// DEFECTS.md D53's precedence beside a missing directory. In a workspace
// whose cmd/app needs a checksum the workspace's checksum file lacks, the
// load of ./nosuch ./cmd/app fails, in either order, with the refusal in its
// stderr, so NoMatch is false and no pattern is loaded on its own (checked
// on 2026-11-08 with a temporary print in probeUnresolved, since removed;
// nothing here asserts it). The refusal is reported
// alone and nothing is written, on 983a22e and after it. With the checksums
// complete ./nosuch alone is named
// (TestAMissingDirectoryUnderTheProtectionIsAZeroMatch).
func TestARefusalBesideAMissingDirectoryIsReportedAlone(t *testing.T) {
	proxy := fileProxy(t)
	_, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	for _, patterns := range [][]string{{"./nosuch", "./cmd/app"}, {"./cmd/app", "./nosuch"}} {
		t.Run(strings.Join(patterns, " "), func(t *testing.T) {
			root := canonical(t, t.TempDir())
			mixedWorkspace(t, root, gomod)
			files := workspaceFiles("go.work")
			before := moduleFiles(t, root, files...)
			res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: patterns})
			unchanged(t, "subject", before, moduleFiles(t, root, files...))
			if errors.Is(err, ErrNoMatch) {
				t.Errorf("error = %v; a refused update reported as a zero-match", err)
			}
			wantSumRefusal(t, res, err, "go.work.sum")
		})
	}
}
