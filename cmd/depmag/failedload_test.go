package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// A dependency that fails to load must fail the run, not shrink the graph
// (DEFECTS.md D22). `-e` is not passed, so a non-zero `go list` exit is the
// guard: the records printed beside it describe a truncated graph.
//
// Two fixtures, because they fail differently. In `partialdep` a vendored
// external package `example.com/ext/q` has one well-formed file importing
// `ext2/r` and one malformed file importing `ext2/s`: its record keeps its
// module, its Imports are cut to `[ext2/r]`, and `ext2/s` is absent. Its
// repaired mirror `partialdepfixed` loads all three at exit 0, which is what
// shows the omission. In `missingdep` the dependency's module is missing
// altogether, so the broken record has no module and no Imports.
//
// The precondition is asserted, not assumed: `go list` must exit non-zero AND
// print the broken record, because a guard that discards nothing proves
// nothing. The subject is the observable result - exit 2, no analysis on
// stdout, and a diagnostic naming the `go list` failure. Passing `-e` makes
// `go list` exit 0 on both fixtures and fails this test on both.
//
// Both loads, because the rule covers every `go list` the tool runs and the
// runtime case alone left `-e` on the test-aware load failing nothing. Each
// case asserts the command string of ITS load: a common prefix such as `go
// list -deps` would still name the command actually run, and would stop
// telling the two loads apart.
//
// What the test-aware case does NOT establish: neither fixture has a
// `_test.go`, so `go list -deps -test` returns the same graph as `go list
// -deps` here - same records, same exit. It covers the load path, the flag
// plumbing and the diagnostic, not a graph that differs under `-test`. A
// fixture failing only under the test-aware load is unwritten (DEFECTS.md
// D22).
func TestABrokenDependencyFailsTheRunAndPrintsNoAnalysis(t *testing.T) {
	loads := []struct {
		name string
		args []string
		cmd  string // the go list the diagnostic must name
	}{
		{"runtime", []string{"surface", "."}, "go list -pgo=off -deps -json"},
		{"tests-include", []string{"surface", "--tests=include", "."}, "go list -pgo=off -deps -test -json"},
	}
	for _, tc := range []struct {
		fixture string
		mode    string // the -mod the default path selects for this fixture
		broken  string // the record carrying Error
		imports []string
		absent  string // a package the truncated graph omits
		mirror  string // the repaired fixture, where absent is present
	}{
		{"partialdep", "vendor", "example.com/ext/q", []string{"example.com/ext2/r"},
			"example.com/ext2/s", "partialdepfixed"},
		{"missingdep", "readonly", "example.com/absent/pkg", nil, "", ""},
	} {
		for _, ld := range loads {
			t.Run(tc.fixture+"/"+ld.name, func(t *testing.T) {
				dir := fixtureDir(t, tc.fixture)
				withTests := ld.name == "tests-include"

				// Precondition: a non-zero exit with the truncated graph on stdout.
				code, recs := goListDeps(t, dir, tc.mode, withTests)
				if code == 0 {
					t.Fatalf("go list must exit non-zero on a broken dependency")
				}
				b, ok := recs[tc.broken]
				if !ok || !b.hasError {
					t.Fatalf("go list must print %s carrying Error; got %v", tc.broken, ok)
				}
				if !slices.Equal(b.imports, tc.imports) {
					t.Fatalf("%s: Imports = %v, want %v", tc.broken, b.imports, tc.imports)
				}
				if tc.absent != "" {
					if _, ok := recs[tc.absent]; ok {
						t.Fatalf("%s is in the broken graph; the fixture no longer truncates it", tc.absent)
					}
					code, fixed := goListDeps(t, fixtureDir(t, tc.mirror), tc.mode, withTests)
					if code != 0 {
						t.Fatalf("the repaired mirror %s must load; go list exit %d", tc.mirror, code)
					}
					for _, p := range []string{tc.broken, tc.absent} {
						if r, ok := fixed[p]; !ok || r.hasError {
							t.Fatalf("the repaired mirror must load %s cleanly", p)
						}
					}
				}

				// Subject.
				wd, err := os.Getwd()
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Chdir(dir); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chdir(wd) })

				var out, errb bytes.Buffer
				if got := run(ld.args, &out, &errb); got != exitError {
					t.Errorf("exit %d, want %d: a graph that failed to load was analysed\nstdout: %s",
						got, exitError, out.String())
				}
				if out.Len() != 0 {
					t.Errorf("a failed load must print no analysis; got %q", out.String())
				}
				if !strings.Contains(errb.String(), ld.cmd) {
					t.Errorf("the diagnostic must name %q, the failed go list of this load; got %q",
						ld.cmd, errb.String())
				}
			})
		}
	}
}

type listRecord struct {
	imports  []string
	hasError bool
}

// goListDeps runs `go list -deps [-test] -json .` in dir under the default
// path's offline environment and the given -mod, and returns its exit code and
// the records it printed, keyed by import path. Keying by import path is sound
// under -test only because these fixtures have no _test.go, so no bracketed
// variant is generated.
func goListDeps(t *testing.T, dir, mode string, withTests bool) (int, map[string]listRecord) {
	t.Helper()
	r := gotool.NewRunner(dir, false)
	args := []string{"list", "-deps"}
	if withTests {
		args = append(args, "-test")
	}
	args = append(args, "-json", ".")
	cmd := exec.Command(r.Bin, args...)
	cmd.Dir, cmd.Env = dir, append(r.Environ, "GOFLAGS=-mod="+mode)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("running go list: %v", err)
		}
		code = exit.ExitCode()
	}
	recs := map[string]listRecord{}
	dec := json.NewDecoder(&stdout)
	for {
		var p struct {
			ImportPath string
			Imports    []string
			Error      *struct{ Err string }
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("decoding go list: %v", err)
		}
		recs[p.ImportPath] = listRecord{p.Imports, p.Error != nil}
	}
	return code, recs
}
