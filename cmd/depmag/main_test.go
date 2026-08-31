package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Exit codes are a public contract (§6.1): 0 completed, 2 could not analyse.
func TestExitCodes(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", "internal", "collect", "testdata", "twotargets"))
	if err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	for _, tc := range []struct {
		name string
		args []string
		want int
	}{
		{"a real target completes", []string{"./cmd/alpha"}, exitOK},
		{"json completes", []string{"--json", "./cmd/alpha"}, exitOK},
		{"a target matching nothing fails", []string{"./cmd/nosuch"}, exitError},
		{"no target fails", nil, exitError},
		{"an unknown test policy fails", []string{"--tests=sometimes", "./cmd/alpha"}, exitError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(tc.args, &out, &errb); got != tc.want {
				t.Errorf("exit %d, want %d\nstderr: %s", got, tc.want, errb.String())
			}
		})
	}
}

// A pattern that matches nothing must say so, and must not look like a
// repository-wide result.
func TestZeroMatchExplainsTargetScoping(t *testing.T) {
	repo, _ := filepath.Abs(filepath.Join("..", "..", "internal", "collect", "testdata", "twotargets"))
	wd, _ := os.Getwd()
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	var out, errb bytes.Buffer
	run([]string{"./cmd/nosuch"}, &out, &errb)
	if !strings.Contains(errb.String(), "does not fall back to the repository") {
		t.Errorf("the diagnostic must state that scoping is not a filter: %s", errb.String())
	}
	if out.Len() != 0 {
		t.Errorf("a failed analysis must not print a result: %q", out.String())
	}
}

// §9.4 applies to the failure path too. The first version of this leaked the
// absolute path of the analysed directory into the diagnostic, and the
// success-path test could not see it.
func TestDiagnosticsCarryNoMachineLocalPath(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", "internal", "collect", "testdata", "twotargets"))
	if err != nil {
		t.Fatalf("building the fixture path: %v", err)
	}
	t.Chdir(repo)

	// Two spellings of the same directory, because which one `run` reports is
	// not this test's subject and must not decide whether it guards anything.
	// `filepath.Abs` keeps the spelling the process working directory has;
	// `os.Getwd` returns `PWD` when that is a valid alias for the working
	// directory and the kernel's resolved path otherwise. The previous version
	// changed directory with `os.Chdir`, which outside Windows updates neither
	// `PWD` nor the `os` package's cached directory, so `run` reported the
	// resolved path while the only needle held the unresolved one.
	//
	// Measured against a leak injected into `run`, from a checkout reached
	// through a symbolic link: the previous form did not detect it and this
	// form does. The blindness hides under macOS `/tmp` specifically, because
	// the resolved `/private/tmp/...` contains the unresolved `/tmp/...` as a
	// substring and `strings.Contains` matches by accident; under an alias
	// that is not a prefix of its target nothing matches.
	//
	// `t.Chdir` sets `PWD` too, which moves the live spelling rather than
	// removing the dependence on it, so both are needles. Each catches a
	// different leak shape, and both were measured to be necessary: one a leak
	// carrying the working-directory spelling, the other a leak from a source
	// that resolves the path itself. Where no symbolic link is involved the
	// two are equal and the second is merely redundant.
	//
	// Resolution failure is fatal. A fixture directory that cannot be resolved
	// is a broken fixture, and continuing with one needle would restore
	// exactly the weakness this removes.
	resolved, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatalf("resolving the fixture path: %v", err)
	}

	home, _ := os.UserHomeDir()
	for _, args := range [][]string{
		{"./cmd/nosuch"},
		{"--tests=sometimes", "./cmd/alpha"},
		{"./..."},
	} {
		var out, errb bytes.Buffer
		run(args, &out, &errb)
		for _, needle := range []string{repo, resolved, home} {
			if needle == "" || needle == "/" {
				continue
			}
			if strings.Contains(errb.String(), needle) || strings.Contains(out.String(), needle) {
				t.Errorf("%v leaked %q\nstdout: %s\nstderr: %s", args, needle, out.String(), errb.String())
			}
		}
	}
}
