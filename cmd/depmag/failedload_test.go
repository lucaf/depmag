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
func TestABrokenDependencyFailsTheRunAndPrintsNoAnalysis(t *testing.T) {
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
		t.Run(tc.fixture, func(t *testing.T) {
			dir := fixtureDir(t, tc.fixture)

			// Precondition: a non-zero exit with the truncated graph on stdout.
			code, recs := goListDeps(t, dir, tc.mode)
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
				code, fixed := goListDeps(t, fixtureDir(t, tc.mirror), tc.mode)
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
			if got := run([]string{"surface", "."}, &out, &errb); got != exitError {
				t.Errorf("exit %d, want %d: a graph that failed to load was analysed\nstdout: %s",
					got, exitError, out.String())
			}
			if out.Len() != 0 {
				t.Errorf("a failed load must print no analysis; got %q", out.String())
			}
			if !strings.Contains(errb.String(), "go list -deps -json") {
				t.Errorf("the diagnostic must name the failed go list; got %q", errb.String())
			}
		})
	}
}

type listRecord struct {
	imports  []string
	hasError bool
}

// goListDeps runs `go list -deps -json .` in dir under the default path's
// offline environment and the given -mod, and returns its exit code and the
// records it printed, keyed by import path.
func goListDeps(t *testing.T, dir, mode string) (int, map[string]listRecord) {
	t.Helper()
	r := gotool.NewRunner(dir, false)
	cmd := exec.Command(r.Bin, "list", "-deps", "-json", ".")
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
