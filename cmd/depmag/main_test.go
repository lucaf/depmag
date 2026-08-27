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
	repo, _ := filepath.Abs(filepath.Join("..", "..", "internal", "collect", "testdata", "twotargets"))
	wd, _ := os.Getwd()
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	home, _ := os.UserHomeDir()
	for _, args := range [][]string{
		{"./cmd/nosuch"},
		{"--tests=sometimes", "./cmd/alpha"},
		{"./..."},
	} {
		var out, errb bytes.Buffer
		run(args, &out, &errb)
		for _, needle := range []string{repo, home} {
			if needle == "" || needle == "/" {
				continue
			}
			if strings.Contains(errb.String(), needle) || strings.Contains(out.String(), needle) {
				t.Errorf("%v leaked %q\nstdout: %s\nstderr: %s", args, needle, out.String(), errb.String())
			}
		}
	}
}
