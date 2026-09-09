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
		{"surface on a real target completes", []string{"surface", "./cmd/alpha"}, exitOK},
		{"a target matching nothing fails", []string{"surface", "./cmd/nosuch"}, exitError},
		{"no command fails", nil, exitError},
		{"an unknown command fails", []string{"graph", "./cmd/alpha"}, exitError},
		{"a bare positional form is no longer a command", []string{"./cmd/alpha"}, exitError},
		{"an unknown test policy fails", []string{"surface", "--tests=sometimes", "./cmd/alpha"}, exitError},
		{"surface with no target fails", []string{"surface"}, exitError},
		{"surface with two targets fails", []string{"surface", "./cmd/alpha", "./cmd/beta"}, exitError},
		{"impact with one argument fails", []string{"impact", "./cmd/alpha"}, exitError},
		{"who with two arguments still fails, unbuilt", []string{"who", "./cmd/alpha", "x"}, exitError},
		{"json is refused", []string{"surface", "--json", "./cmd/alpha"}, exitError},
		{"a flag after the arguments is refused", []string{"surface", "./cmd/alpha", "--json"}, exitError},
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
	run([]string{"surface", "./cmd/nosuch"}, &out, &errb)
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
	// Two fixtures, because with --json gone the human screens are the ONLY
	// output this build produces and they are therefore the only place a
	// machine-local path can still reach a user. twotargets reaches no
	// external package, so `impact` there can only fail; edgeremoval has two
	// direct roots and is what exercises the success path of `impact` and the
	// fully populated success path of `surface` - the module table, the
	// entry-edge list, the retained-modules block.
	//
	// Home stays a needle in both.
	home, _ := os.UserHomeDir()

	for _, fx := range []struct {
		dir  string
		runs [][]string
	}{
		{"twotargets", [][]string{
			{"surface", "./cmd/nosuch"},
			{"surface", "--tests=sometimes", "./cmd/alpha"},
			{"surface", "./..."},
			{"surface", "./cmd/alpha"},
			{"impact", "./cmd/alpha", "example.com/absent"},
			{"who", "./cmd/alpha", "example.com/absent"},
			{"graph", "./cmd/alpha"},
		}},
		{"edgeremoval", [][]string{
			{"surface", "./cmd/app"},
			{"impact", "./cmd/app", "corp.example/a"},
			{"impact", "./cmd/app", "corp.example/c"},
			{"who", "./cmd/app", "corp.example/a"},
		}},
	} {
		t.Run(fx.dir, func(t *testing.T) {
			repo := fixtureDir(t, fx.dir)
			t.Chdir(repo)

			// Two spellings of the same directory, because which one `run`
			// reports is not this test's subject and must not decide whether
			// it guards anything. `filepath.Abs` keeps the spelling the
			// process working directory has; `os.Getwd` returns `PWD` when
			// that is a valid alias for the working directory and the
			// kernel's resolved path otherwise. An earlier version changed
			// directory with `os.Chdir`, which outside Windows updates neither
			// `PWD` nor the `os` package's cached directory, so `run` reported
			// the resolved path while the only needle held the unresolved one.
			//
			// Measured against a leak injected into `run`, from a checkout
			// reached through a symbolic link: the previous form did not
			// detect it and this form does. The blindness hides under macOS
			// `/tmp` specifically, because the resolved `/private/tmp/...`
			// contains the unresolved `/tmp/...` as a substring and
			// `strings.Contains` matches by accident; under an alias that is
			// not a prefix of its target nothing matches.
			//
			// `t.Chdir` sets `PWD` too, which moves the live spelling rather
			// than removing the dependence on it, so both are needles. Each
			// catches a different leak shape, and both were measured to be
			// necessary: one a leak carrying the working-directory spelling,
			// the other a leak from a source that resolves the path itself.
			// Where no symbolic link is involved the two are equal and the
			// second is merely redundant.
			//
			// Resolution failure is fatal. A fixture directory that cannot be
			// resolved is a broken fixture, and continuing with one needle
			// would restore exactly the weakness this removes.
			resolved, err := filepath.EvalSymlinks(repo)
			if err != nil {
				t.Fatalf("resolving the fixture path: %v", err)
			}

			for _, args := range fx.runs {
				var out, errb bytes.Buffer
				run(args, &out, &errb)
				for _, needle := range []string{repo, resolved, home} {
					if needle == "" || needle == "/" {
						continue
					}
					if strings.Contains(errb.String(), needle) || strings.Contains(out.String(), needle) {
						t.Errorf("%v leaked %q\nstdout: %s\nstderr: %s",
							args, needle, out.String(), errb.String())
					}
				}
			}
		})
	}
}

// §6.1 declares three subcommands. `who` is one of them, so an invocation of
// it is not an unknown-command error: making it one would make the grammar the
// specification publishes a lie about the binary that implements it.
//
// This build produces no `who` result, because §6.4 requires every `who`
// result to state its removal condition explicitly and removal-condition
// reporting is §13.1 step 12. Both outcomes exit 2 - §6.1 has only 0 and 2,
// and inventing a third code would be a verdict - so the whole difference
// between "not built" and "rejected" is carried by the words, and this test is
// what holds them apart.
func TestWhoIsRegisteredAndReadsAsUnbuiltNotRejected(t *testing.T) {
	t.Chdir(fixtureDir(t, "twotargets"))

	var out, errb bytes.Buffer
	if got := run([]string{"who", "./cmd/alpha", "example.com/x"}, &out, &errb); got != exitError {
		t.Fatalf("exit %d, want %d", got, exitError)
	}
	got := errb.String()

	// Not an unknown command.
	if strings.Contains(got, "unknown command") {
		t.Errorf("`who` is declared by §6.1 and must not be an unknown command:\n%s", got)
	}
	// Says plainly that the capability is missing, not that the invocation was
	// wrong, and says what would have to exist for it to answer.
	for _, want := range []string{
		"not built in this build",
		"not a rejected invocation",
		"§6.4",
		"step 12",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the `who` diagnostic must contain %q:\n%s", want, got)
		}
	}
	// The invocation really was accepted: the target and the subject came
	// back, which is what "your command line was accepted" claims.
	if !strings.Contains(got, "./cmd/alpha") || !strings.Contains(got, "example.com/x") {
		t.Errorf("the diagnostic does not echo the accepted invocation:\n%s", got)
	}
	if out.Len() != 0 {
		t.Errorf("a command that produces no result must print none:\n%s", out.String())
	}

	// And the contrast it has to survive: a genuinely rejected invocation of
	// the same command reads differently.
	var rout, rerr bytes.Buffer
	if got := run([]string{"who", "./cmd/alpha"}, &rout, &rerr); got != exitError {
		t.Fatalf("wrong arity exit %d, want %d", got, exitError)
	}
	if strings.Contains(rerr.String(), "not built in this build") {
		t.Errorf("a rejected invocation reports itself as an unbuilt capability:\n%s", rerr.String())
	}
	if !strings.Contains(rerr.String(), "takes exactly 2 argument") {
		t.Errorf("a wrong-arity invocation must say so:\n%s", rerr.String())
	}
}

// §6.1 declares --json on every command, and §13.1 makes JSON output step 16.
// The flag is therefore accepted by the parser and refused by name, which is
// what distinguishes "declared but not built" from "no such flag".
func TestJSONIsRefusedByNameNamingTheStepThatBuildsIt(t *testing.T) {
	t.Chdir(fixtureDir(t, "twotargets"))

	for _, args := range [][]string{
		{"surface", "--json", "./cmd/alpha"},
		{"impact", "--json", "./cmd/alpha", "example.com/x"},
		{"who", "--json", "./cmd/alpha", "example.com/x"},
	} {
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitError {
			t.Errorf("%v: exit %d, want %d", args, got, exitError)
		}
		if strings.Contains(errb.String(), "flag provided but not defined") {
			t.Errorf("%v: --json is declared by §6.1 and must not be an unknown flag:\n%s",
				args, errb.String())
		}
		for _, want := range []string{"--json is not available", "step 16"} {
			if !strings.Contains(errb.String(), want) {
				t.Errorf("%v: the diagnostic must contain %q:\n%s", args, want, errb.String())
			}
		}
		if out.Len() != 0 {
			t.Errorf("%v: a refused invocation must print no result:\n%s", args, out.String())
		}
	}
}

// The three subcommand screens are what a user actually sees, so the two rules
// that are easiest to lose between the renderer and the CLI are checked here
// as well: §7.6's scope on a real invocation, and §6.3's redirect reaching
// stderr with nothing on stdout.
func TestSubcommandsRenderThroughRun(t *testing.T) {
	t.Chdir(fixtureDir(t, "edgeremoval"))

	var out, errb bytes.Buffer
	if got := run([]string{"surface", "./cmd/app"}, &out, &errb); got != exitOK {
		t.Fatalf("surface exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
	}
	for _, want := range []string{"./cmd/app", "DIRECT ROOT", "Rows overlap across roots", "mode="} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("surface output missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	errb.Reset()
	if got := run([]string{"impact", "./cmd/app", "corp.example/a"}, &out, &errb); got != exitOK {
		t.Fatalf("impact exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
	}
	for _, want := range []string{"./cmd/app", "Reachable packages", "Root module still reachable"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("impact output missing %q:\n%s", want, out.String())
		}
	}

	// §6.3's redirect: a reachable subject that is not a direct root.
	out.Reset()
	errb.Reset()
	if got := run([]string{"impact", "./cmd/app", "corp.example/c"}, &out, &errb); got != exitError {
		t.Fatalf("a non-root subject exit %d, want %d", got, exitError)
	}
	if !strings.Contains(errb.String(), "depmag who ./cmd/app corp.example/c") {
		t.Errorf("§6.3's redirect is missing:\n%s", errb.String())
	}
	if out.Len() != 0 {
		t.Errorf("a redirected subject must not print a result:\n%s", out.String())
	}
}

// fixtureDir resolves a collector fixture directory. Resolution failure is
// fatal for the reason canonical() gives in internal/collect's tests: a
// fixture path that cannot be resolved is a broken fixture.
func fixtureDir(t *testing.T, name string) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "..", "internal", "collect", "testdata", name))
	if err != nil {
		t.Fatalf("building the fixture path: %v", err)
	}
	return abs
}
