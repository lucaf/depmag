package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// A dependency that fails to load must fail the run, not shrink the graph
// (DEFECTS.md D22). `go list` prints a record for the broken package with its
// Imports cut short and its subtree absent, and reports the failure only in
// its exit code; `-e` is not passed, so that exit code is the whole guard.
//
// The precondition is asserted, not assumed: `go list` must exit non-zero
// AND print a graph carrying an incomplete record, because a guard that
// discards nothing proves nothing. The subject is the observable result -
// exit 2 and no analysis on stdout. Passing `-e` makes `go list` exit 0 on
// this fixture, and this test is what fails when that happens.
func TestABrokenDependencyFailsTheRunAndPrintsNoAnalysis(t *testing.T) {
	dir := fixtureDir(t, "missingdep")

	// Precondition: the toolchain exits non-zero with a truncated graph on
	// stdout, under the environment the default path runs it in.
	r := gotool.NewRunner(dir, false)
	cmd := exec.Command(r.Bin, "list", "-deps", "-json", ".")
	cmd.Dir, cmd.Env = dir, r.Environ
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("go list must exit non-zero on a broken dependency; got %v", err)
	}
	records, incomplete := 0, 0
	dec := json.NewDecoder(&stdout)
	for {
		var p struct {
			ImportPath string
			Incomplete bool
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("decoding go list: %v", err)
		}
		records++
		if p.Incomplete {
			incomplete++
		}
	}
	if records == 0 || incomplete == 0 {
		t.Fatalf("go list printed %d records, %d incomplete: without a truncated "+
			"graph on stdout there is nothing for the guard to discard", records, incomplete)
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
}
