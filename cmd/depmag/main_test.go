package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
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
		{"surface with two target patterns completes", []string{"surface", "./cmd/alpha", "./cmd/beta"}, exitOK},
		{"impact with one argument fails", []string{"impact", "./cmd/alpha"}, exitError},
		{"who with an unreachable subject fails", []string{"who", "./cmd/alpha", "x"}, exitError},
		{"surface --json completes", []string{"surface", "--json", "./cmd/alpha"}, exitOK},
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

// §9.4 bars the paths checked here from a result and permits them in an error
// message; that the failing runs below show none is no rule. The first version
// of this leaked the analysed directory's absolute path into the diagnostic.
func TestDiagnosticsCarryNoMachineLocalPath(t *testing.T) {
	// Two fixtures. `surface --json`'s document is checked for machine-local
	// paths in internal/report (TestNoMachineLocalPathInADocument); these are
	// the human screens and the diagnostics beside them. twotargets reaches no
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
			{"who", "--module", "./cmd/app", "corp.example/a"},
			{"who", "--package", "./cmd/app", "corp.example/c"},
		}},
		// classified is here for the one code path that prints a path other
		// than the target: internal/report/scope.go's configuration(), which
		// renders the selected ownership file's locator. Neither fixture above
		// discovers a .depmag.json, so before this entry the test's stated
		// purpose - the human screens are the only place a machine-local path
		// can reach a user - was checked on every such place but one. No leak
		// exists there today: internal/ownership/config.go sets ConfigRef.Path
		// only when filepath.Rel succeeds without escaping the analysis root,
		// and this fixture renders `ownership configuration selected:
		// .depmag.json`. The point is that nothing was measuring it.
		// It has no direct root, so `surface` is the screen that renders the
		// block and `impact` there can only take the not-a-direct-root path,
		// which is exercised too.
		{"classified", [][]string{
			{"surface", "./app/cmd/app"},
			{"impact", "./app/cmd/app", "example.com/cl/sibling"},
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

// TestWhoAnswersThroughRun: `who` is built. A reachable external subject
// completes with exit 0 and prints its result, removal condition included
// (§6.4). Every way of asking it something it cannot answer exits 2 with
// nothing on stdout, and the words say which way it was - §6.1 has only 0 and
// 2, so the words are the whole difference between the cases.
func TestWhoAnswersThroughRun(t *testing.T) {
	inheritNoGoflags(t)
	t.Chdir(fixtureDir(t, "sharedmodule"))

	var out, errb bytes.Buffer
	if got := run([]string{"who", "./cmd/app", "corp.example/y"}, &out, &errb); got != exitOK {
		t.Fatalf("exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
	}
	for _, want := range []string{
		"./cmd/app", "module corp.example/y", "shared by 2 direct roots",
		"Removal condition", "No single root is sufficient",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("who output missing %q:\n%s", want, out.String())
		}
	}
	if errb.Len() != 0 {
		t.Errorf("a completed `who` wrote to stderr:\n%s", errb.String())
	}

	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"wrong arity", []string{"who", "./cmd/app"}, "takes one or more target patterns and then MODULE_OR_PACKAGE"},
		{"ambiguous subject", []string{"who", "./cmd/app", "corp.example/a"},
			"--module ./cmd/app corp.example/a"},
		{"both kinds named", []string{"who", "--module", "--package", "./cmd/app", "corp.example/a"},
			"give at most one"},
		{"--all-paths, ambiguous", []string{"who", "--all-paths", "./cmd/app", "corp.example/a"},
			"--module ./cmd/app corp.example/a"},
		{"--packages --all-paths, unreachable", []string{"who", "--packages", "--all-paths", "./cmd/app",
			"example.com/absent"}, "no package or module named example.com/absent"},
		{"unreachable subject", []string{"who", "./cmd/app", "example.com/absent"},
			"no package or module named example.com/absent"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(c.args, &out, &errb); got != exitError {
				t.Fatalf("exit %d, want %d\nstdout: %s", got, exitError, out.String())
			}
			if !strings.Contains(errb.String(), c.want) {
				t.Errorf("stderr missing %q:\n%s", c.want, errb.String())
			}
			for _, wrong := range []string{"flag provided but not defined", "unknown command"} {
				if strings.Contains(errb.String(), wrong) {
					t.Errorf("a grammatical `who` invocation reported as %q:\n%s", wrong, errb.String())
				}
			}
			if out.Len() != 0 {
				t.Errorf("a refused invocation must print no result:\n%s", out.String())
			}
		})
	}
}

// TestWhoEchoesTheCollectedTargetNotTheArgumentVector is the constraint
// ac0a593's commit message claimed to satisfy and did not: "The target is
// rendered from Result.Target and from nothing else."
//
// It was rendered from fs.Arg(0). Measured at ac0a593 on
// internal/collect/testdata/twotargets,
// `who "$PWD/x/../cmd/alpha" example.com/subject` echoed
// `target: <ABS>/x/../cmd/alpha`. internal/collect's Collect then copied
// Options.Patterns into Result.Target verbatim, so the two strings coincided
// and the defect was invisible in the output.
//
// Why the constraint matters: §9.4 requires the target normalized at the
// collection boundary, where DEFECTS.md D1's repair renders an absolute one.
// Result.Target is the one field that boundary populates, so a sink reading it
// is closed by the repair there and a sink reading the arguments back is not.
//
// The sink is now who(), and every line it prints, result or diagnostic, is
// rendered by internal/report from the Result. The test is written on a Result
// whose Target has TWO elements, which is where the two forms separate
// observably: fs.Arg(0) is one string and can echo only one of them. It drives
// who() itself, so it measures the renderer, not the parser, which
// TestImpactAndWhoTakeAMultiPatternTarget drives. workoutside reaches no
// external package, so the subject is not found and the diagnostic is what
// must carry both.
func TestWhoEchoesTheCollectedTargetNotTheArgumentVector(t *testing.T) {
	dir := fixtureDir(t, filepath.Join("workoutside", "app"))
	patterns := []string{"./...", "../sib/..."}
	res, err := collect.Collect(collect.Options{Dir: dir, Patterns: patterns})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Target) != 2 {
		t.Fatalf("fixture drifted: Result.Target has %d element(s), want 2; this test "+
			"needs a target the argument vector cannot carry", len(res.Target))
	}

	var out, errb bytes.Buffer
	if got := who(&out, &errb, programProducer(), res, "example.com/subject", false, false, false, false, false); got != exitError {
		t.Fatalf("exit %d, want %d: workoutside reaches no external package", got, exitError)
	}
	for _, tgt := range res.Target {
		if !strings.Contains(errb.String(), tgt) {
			t.Errorf("the `who` diagnostic omits Result.Target[%q]; it is rendering something "+
				"narrower than the collected target:\n%s", tgt, errb.String())
		}
	}
}

// TestWhoEchoesExactlyWhatCollectRecorded is the same rule through run(),
// where the grammar allows one target. Its pattern is typed at the analysis
// root, where re-basing leaves it as it is, so the two candidate sources agree;
// an absolute pattern separates them, and TestAnAbsoluteTargetReachesNoScreen is where an
// implementation that went back to the argument vector fails.
func TestWhoEchoesExactlyWhatCollectRecorded(t *testing.T) {
	dir := fixtureDir(t, "twotargets")
	t.Chdir(dir)

	res, err := collect.Collect(collect.Options{Dir: dir, Patterns: []string{"./cmd/alpha"}})
	if err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	run([]string{"who", "./cmd/alpha", "example.com/x"}, &out, &errb)
	for _, tgt := range res.Target {
		if !strings.Contains(errb.String(), tgt) {
			t.Errorf("the `who` echo does not carry Result.Target %q:\n%s", tgt, errb.String())
		}
	}
}

// TestEveryDeclaredCommandDispatchesAnImplementation: `who` used to be
// answered from the switch's default branch, so a fourth entry added to the
// §6.1 grammar would have printed the `who` diagnostic for it instead of being
// noticed. Each declared command now has a case, and the default says so.
//
// The name states what the assertion below can actually see, which is less
// than "has its own case". Measured by two mutations of cmd/depmag/main.go,
// each applied to the repaired tree and reverted: adding a fourth `commands`
// entry with no `case` FAILS this test, because the default branch prints
// "dispatches no implementation" - that is the failure mode this test exists
// for. Restoring the pre-repair shape - `who` deleted from the switch and the
// default branch calling whoNotBuilt again - leaves `go test ./cmd/depmag/`
// ok, because that shape produces byte-identical output. It is not
// observable from outside `run`, so no black-box test can pin it; what pins it
// is the default branch's own text, which now refuses to answer for anything.
func TestEveryDeclaredCommandDispatchesAnImplementation(t *testing.T) {
	t.Chdir(fixtureDir(t, "twotargets"))
	for name := range commands {
		args := []string{name, "./cmd/alpha"}
		if len(commands[name].args) == 2 {
			args = append(args, "example.com/x")
		}
		var out, errb bytes.Buffer
		run(args, &out, &errb)
		if strings.Contains(errb.String(), "dispatches no implementation") {
			t.Errorf("%s is declared in the §6.1 grammar and reaches the default branch:\n%s",
				name, errb.String())
		}
	}
}

// §6.1 declares --json on every command, and §8.4 gives each its document.
// json_test.go checks the documents; this pins that no command reports the
// flag as unknown, which would make the grammar a lie.
func TestJSONIsDeclaredOnEveryCommand(t *testing.T) {
	t.Chdir(fixtureDir(t, "twotargets"))

	for _, args := range [][]string{
		{"surface", "--json", "./cmd/alpha"},
		{"impact", "--json", "./cmd/alpha", "example.com/x"},
		{"who", "--json", "./cmd/alpha", "example.com/x"},
	} {
		var out, errb bytes.Buffer
		run(args, &out, &errb)
		if strings.Contains(errb.String(), "flag provided but not defined") {
			t.Errorf("%v: --json is declared by §6.1 and must not be an unknown flag:\n%s",
				args, errb.String())
		}
	}
}

// TestNoCitationInCLIOutput is internal/report's TestNoCitationOnScreen for
// the text written in this file - usage, flag help, refusals and the `who`
// diagnostic - which the render matrix never reaches, and which is how
// citations reached users from here. Code comments and test failure messages
// keep their citations; what run() prints is read by users.
//
// Not covered: the dispatcher's default branch, unreachable while `commands`
// and the switch agree.
func TestNoCitationInCLIOutput(t *testing.T) {
	for _, fx := range []struct {
		dir  string
		runs [][]string
	}{
		{"twotargets", [][]string{
			nil,
			{"graph", "./cmd/alpha"},
			{"--json", "surface", "./cmd/alpha"},
			{"surface", "-h"},
			{"impact", "-h"},
			{"who", "-h"},
			{"surface"},
			{"surface", "./cmd/alpha", "--json"},
			{"surface", "--tests=sometimes", "./cmd/alpha"},
			{"surface", "./cmd/nosuch"},
			{"surface", "./cmd/alpha"},
			{"surface", "--json", "./cmd/alpha"},
			{"impact", "--json", "./cmd/alpha", "example.com/x"},
			{"who", "--json", "./cmd/alpha", "example.com/x"},
			{"impact", "./cmd/alpha", "example.com/absent"},
			{"who", "./cmd/alpha", "example.com/x"},
			{"who", "./cmd/alpha"},
			{"who", "--packages", "./cmd/alpha", "example.com/x"},
			{"who", "--all-paths", "./cmd/alpha", "example.com/x"},
			{"who", "--module", "--package", "./cmd/alpha", "example.com/x"},
		}},
		{"edgeremoval", [][]string{
			{"surface", "./cmd/app"},
			{"impact", "./cmd/app", "corp.example/a"},
			{"impact", "./cmd/app", "corp.example/c"},
			{"who", "./cmd/app", "corp.example/c"},
			{"who", "--module", "./cmd/app", "corp.example/c"},
			{"who", "--package", "./cmd/app", "corp.example"},
			{"who", "./cmd/app", "example.com/er/cmd/app"},
		}},
		// Every removal-condition shape that is not complete, and the local
		// refusal: the text internal/report's matrix does not render.
		{"localboundary/app", [][]string{
			{"who", "--module", "./cmd/app", "corp.example/e"},
			{"who", "--module", "./cmd/app", "example.com/lb/tools"},
		}},
		{"ownerless/app", [][]string{
			{"who", "./cmd/app", "corp.example/e/sub"},
		}},
		{"classified", [][]string{
			{"impact", "./app/cmd/app", "example.com/cl/sibling"},
		}},
	} {
		t.Run(fx.dir, func(t *testing.T) {
			t.Chdir(fixtureDir(t, fx.dir))
			for _, args := range fx.runs {
				var out, errb bytes.Buffer
				run(args, &out, &errb)
				for _, mark := range []string{"§", "ADR-"} {
					if strings.Contains(out.String()+errb.String(), mark) {
						t.Errorf("%v prints a citation %q\nstdout: %s\nstderr: %s",
							args, mark, out.String(), errb.String())
					}
				}
			}
		})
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
	if !strings.Contains(errb.String(), "--module ./cmd/app corp.example/c") {
		t.Errorf("§6.3's redirect is missing:\n%s", errb.String())
	}
	if out.Len() != 0 {
		t.Errorf("a redirected subject must not print a result:\n%s", out.String())
	}
}

// TestImpactPackageOfARootRedirectsToImpact: a package whose module IS a direct
// root is answered by `impact` on that module, so the redirect names that
// command and not `who` - whose direct-root note would send the user straight
// back. vendorplain's corp.example/auth/jwt is such a package: its path is not
// its module's, and corp.example/auth is a direct root of ./cmd/v. The printed
// command is run and must answer.
func TestImpactPackageOfARootRedirectsToImpact(t *testing.T) {
	t.Chdir(fixtureDir(t, "vendorplain"))
	var out, errb bytes.Buffer
	var got int
	cmds := recording(func() { got = run([]string{"impact", "./cmd/v", "corp.example/auth/jwt"}, &out, &errb) })
	if got != exitError {
		t.Fatalf("impact exit %d, want %d: a package is not a direct root", got, exitError)
	}
	flat := strings.Join(strings.Fields(errb.String()), " ")
	for _, want := range []string{
		"A direct root is a module. This package belongs to corp.example/auth, which is a direct root of ./cmd/v.",
		"Use: depmag impact --goos=",
		"./cmd/v corp.example/auth",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("redirect missing %q:\n%s", want, errb.String())
		}
	}
	if strings.Contains(errb.String(), "depmag who") {
		t.Errorf("a package of a direct root is sent to `who`, which sends it back:\n%s", errb.String())
	}
	var hint []string
	for _, c := range cmds {
		if c[0] == "impact" {
			hint = c
		}
	}
	if hint == nil {
		t.Fatalf("no `depmag impact` command printed:\n%s", errb.String())
	}
	out.Reset()
	errb.Reset()
	if got := run(hint, &out, &errb); got != exitOK {
		t.Errorf("the printed `depmag %s` exits %d:\n%s", strings.Join(hint, " "), got, errb.String())
	}
}

// TestWhoAnswersANonExternalSubjectEndToEnd is the owner's decision (O4,
// reversing the exit-2 refusal) through run(), for every class a reachable
// subject can have besides external, as a package and, where the class has
// modules, as a module: `local` and first-party on localboundary, and the
// standard library, which has no module, on dupimport, whose cmd/app has a
// test file importing `testing`, so under --tests=include the target reaches
// it. Each exits 0, prints its answer on stdout and nothing on stderr, and
// prints no number about the subject.
func TestWhoAnswersANonExternalSubjectEndToEnd(t *testing.T) {
	inheritNoGoflags(t)
	for _, c := range []struct {
		dir  string
		args []string
		what string
	}{
		{"localboundary/app", []string{"--module", "./cmd/app", "example.com/lb/tools"},
			"it is a module of this target's graph, classified `local`."},
		{"localboundary/app", []string{"--package", "./cmd/app", "example.com/lb/tools"},
			"it is a package of this target's graph, in a module classified `local`."},
		{"localboundary/app", []string{"--module", "./cmd/app", "example.com/lb/app"},
			"it is a module of this target's graph, classified `first-party`."},
		{"localboundary/app", []string{"--package", "./cmd/app", "example.com/lb/app/cmd/app"},
			"it is a package of this target's graph, in a module classified `first-party`."},
		{"dupimport", []string{"--tests", "include", "./cmd/app", "testing"},
			"it is a standard-library package, which belongs to no module."},
	} {
		subject := c.args[len(c.args)-1]
		t.Run(c.dir+" "+strings.Join(c.args, " "), func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			var out, errb bytes.Buffer
			if got := run(append([]string{"who"}, c.args...), &out, &errb); got != exitOK {
				t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", got, exitOK, out.String(), errb.String())
			}
			if errb.Len() != 0 {
				t.Errorf("an answered subject writes to stderr:\n%s", errb.String())
			}
			flat := strings.Join(strings.Fields(out.String()), " ")
			raw := out.String()
			for _, want := range []string{
				"Yes, " + subject + " is reachable from " + rebased(c.dir) + ": " + c.what,
				"`who` answers which third-party dependencies keep something reachable",
			} {
				if !strings.Contains(flat, want) {
					t.Errorf("answer missing %q:\n%s", want, out.String())
				}
			}
			checkWhoNonExternalWording(t, out.String(), strings.Contains(c.what, "`local`"))
			for _, wrong := range []string{"no package or module named", "internal invariant",
				"Direct-root owners\n", "Removal condition\n", "no direct-root owner", "none"} {
				if strings.Contains(raw, wrong) {
					t.Errorf("a non-external subject's answer says %q:\n%s", wrong, out.String())
				}
			}
			if lines := numberedLines(out.String(), subject); len(lines) > 0 {
				t.Errorf("the answer prints a number on %q:\n%s", lines, out.String())
			}
		})
	}
}

// TestWhoAnswersANonExternalSubjectARootPathReaches: a non-external subject
// can lie on a direct root's path. On localdownstream the root corp.example/x
// imports the `local` module example.com/ld/tools, which imports
// corp.example/e, so §3.4's walk from x's entry edge passes through tools. The
// subject is still in no R_X, which holds external packages only, so `who`
// answers it as not third-party code, exit 0, with no owner, count or removal
// condition. The precondition is read off `who`'s own path for
// corp.example/e, so the test fails if the fixture stops putting tools on a
// root's path.
func TestWhoAnswersANonExternalSubjectARootPathReaches(t *testing.T) {
	inheritNoGoflags(t)
	t.Chdir(fixtureDir(t, "localdownstream/app"))
	var out, errb bytes.Buffer
	if got := run([]string{"who", "--package", "./cmd/app", "corp.example/e"}, &out, &errb); got != exitOK {
		t.Fatalf("precondition: who corp.example/e exits %d:\n%s", got, errb.String())
	}
	if !strings.Contains(strings.Join(strings.Fields(out.String()), " "),
		"corp.example/x -> example.com/ld/tools -> corp.example/e") {
		t.Fatalf("fixture drifted: no root path through example.com/ld/tools:\n%s", out.String())
	}

	for _, c := range []struct {
		args              []string
		subjectLine       string
		form, notThisForm string
	}{
		{[]string{"--module", "./cmd/app", "example.com/ld/tools"},
			"\nSubject\n  module example.com/ld/tools\n", "is a module", "is a package"},
		{[]string{"--package", "./cmd/app", "example.com/ld/tools"},
			"\nSubject\n  package example.com/ld/tools\n", "is a package", "is a module"},
	} {
		args := c.args
		out.Reset()
		errb.Reset()
		if got := run(append([]string{"who"}, args...), &out, &errb); got != exitOK {
			t.Fatalf("who %v: exit %d, want %d\nstdout: %s\nstderr: %s", args, got, exitOK, out.String(), errb.String())
		}
		if errb.Len() != 0 {
			t.Errorf("who %v writes to stderr:\n%s", args, errb.String())
		}
		flat := strings.Join(strings.Fields(out.String()), " ")
		raw := out.String()

		// E6 asks the answer to say the subject is reachable, to name its
		// class and its kind, and to say the question is not about it. The
		// sentence that carries them is the reporter's; these are its parts.
		// "classified `local`" rather than a bare `local`, since the screen
		// also says "a `local` module".
		for _, want := range []string{
			"example.com/ld/tools is reachable from ./app/cmd/app",
			"classified `local`",
			c.form,
		} {
			if !strings.Contains(flat, want) {
				t.Errorf("who %v: answer missing %q:\n%s", args, want, raw)
			}
		}
		checkWhoNonExternalWording(t, raw, true)
		if !strings.Contains(raw, c.subjectLine) {
			t.Errorf("who %v: the Subject block does not read %q:\n%s", args, c.subjectLine, raw)
		}
		if strings.Contains(flat, c.notThisForm) {
			t.Errorf("who %v: the answer uses the other kind's form %q:\n%s", args, c.notThisForm, raw)
		}

		// E6, bounded: the answer lists no owner, shows no package count and
		// states no removal condition, and puts no zero or empty list where
		// they would be. The root corp.example/x may be named, for example on
		// an explanatory path: what is checked is the form a listing takes.
		for _, h := range screenHeadings(raw) {
			if !slices.Contains(whoNonExternalHeadings, h) {
				t.Errorf("who %v: heading %q is not one this answer may print, %q "+
					"(E6: no owners, no package count, no removal condition, no test-only "+
					"statement):\n%s", args, h, whoNonExternalHeadings, raw)
			}
		}
		if m := whoListingInPlace.FindString(flat); m != "" {
			t.Errorf("who %v: %q lists owners, a count or a condition (E6: none, and no empty list in their place):\n%s", args, m, raw)
		}
		if m := whoOwnerNamed.FindString(flat); m != "" {
			t.Errorf("who %v: %q names an owner (E6: no owners):\n%s", args, m, raw)
		}
		if m := whoZeroOwners.FindString(flat); m != "" {
			t.Errorf("who %v: %q is a zero in the owners' place (E6):\n%s", args, m, raw)
		}
		for _, cond := range whoRemovalConditions {
			if strings.Contains(flat, cond) {
				t.Errorf("who %v: states a removal condition, %q (E6: no removal condition):\n%s", args, cond, raw)
			}
		}
		if lines := numberedLines(raw, "example.com/ld/tools"); len(lines) > 0 {
			t.Errorf("who %v: the answer prints a number on %q:\n%s", args, lines, raw)
		}
	}
}

// TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions is the same
// rule through run() in the two contexts that add figures to the other
// screens: --tests=only, and a configuration whose assertion applied.
// testmodes' assert-x.json makes corp.example/x first-party by assertion.
func TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions(t *testing.T) {
	for _, c := range []struct {
		dir  string
		args []string
		what string
	}{
		{"testmodes", []string{"--tests", "only", "./...", "example.com/tm/app"},
			"Yes, example.com/tm/app is reachable from ./...: it is a package of this target's graph, in a module classified `first-party`."},
		{"dupimport", []string{"--tests", "only", "./cmd/app", "testing"},
			"Yes, testing is reachable from ./cmd/app: it is a standard-library package, which belongs to no module."},
		{"testmodes", []string{"--tests", "only", "--config", "assert-x.json", "--module", "./...", "corp.example/x"},
			"Yes, corp.example/x is reachable from ./...: it is a module of this target's graph, classified `first-party`."},
		{"testmodes", []string{"--config", "assert-x.json", "--module", "./...", "corp.example/x"},
			"Yes, corp.example/x is reachable from ./...: it is a module of this target's graph, classified `first-party`."},
	} {
		subject := c.args[len(c.args)-1]
		t.Run(c.dir+" "+strings.Join(c.args, " "), func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			var out, errb bytes.Buffer
			if got := run(append([]string{"who"}, c.args...), &out, &errb); got != exitOK {
				t.Fatalf("exit %d, want %d\nstdout: %s\nstderr: %s", got, exitOK, out.String(), errb.String())
			}
			if !strings.Contains(strings.Join(strings.Fields(out.String()), " "), c.what) {
				t.Errorf("answer missing %q:\n%s", c.what, out.String())
			}
			if slices.Contains(c.args, "--config") && !strings.Contains(out.String(), "ownership configuration selected: assert-x.json") {
				t.Errorf("the configuration in effect is not shown:\n%s", out.String())
			}
			for _, heading := range []string{"\nTest-only\n", "\nReachable packages", "Ownership assertions\n",
				"\nDirect-root owners\n"} {
				if strings.Contains(out.String(), heading) {
					t.Errorf("a non-external subject's answer prints %q:\n%s", heading, out.String())
				}
			}
			if lines := numberedLines(out.String(), subject); len(lines) > 0 {
				t.Errorf("the answer prints a number on %q:\n%s", lines, out.String())
			}
		})
	}
}

// screenHeadings returns a screen's block headings: its unindented, non-empty
// lines after the title.
func screenHeadings(out string) []string {
	var hs []string
	for i, l := range strings.Split(out, "\n") {
		if i == 0 || l == "" || l[0] == ' ' {
			continue
		}
		hs = append(hs, strings.TrimSpace(l))
	}
	return hs
}

// The shapes E6 forbids on a non-external answer: an owner listing, a package
// count, a removal condition, and a zero or empty list standing in for any of
// them. Patterns rather than exact strings, because the wording is the
// reporter's to choose and what E6 fixes is that none of these is reported.
var (
	// The headings the non-external answer prints, measured at `b997118` on
	// thirteen screens - every class, both kinds, under --tests=only and with
	// an applied configuration. An UNINDENTED block outside this set fails
	// here whatever it is called, which is how a listing under a heading that
	// avoids the word "owner" is caught. An indented one is not a heading, so
	// this check does not see it; the patterns below still read it, since they
	// run on the flattened text. DEFECTS.md D6 records what passes both.
	//
	// The second heading is a subject's with a `local` reading (DEFECTS.md
	// D19); checkWhoNonExternalWording holds which of the two a screen prints.
	whoNonExternalHeadings = []string{"Target", "Build context", "Subject",
		"Reachable, and not third-party code", "Reachable, and not external",
		"Not a question about this subject"}
	whoListingInPlace = regexp.MustCompile(`(?i)\b((sole\s+)?owners?|removal\s+condition|reachable\s+packages)\s*[:=]|` +
		`\(\s*(sole\s+)?owner\s*\)|\bowned\s+by\b|\bownership\s+cardinality\b|\bshared\s+by\s+\S+\s+direct\s+roots?\b`)
	whoOwnerNamed = regexp.MustCompile(`(?i)\bowners?\s+[\w.-]+\.[\w.-]+/|[\w.-]+\.[\w.-]+/\S*\s+owns\b|` +
		`[\w.-]+\.[\w.-]+/\S*\s+is\s+(its|the|this\s+subject's)\s+((sole|only|an?|shared)\s+)?owner\b|` +
		`\b(its|the|this\s+subject's)\s+((sole|only|shared)\s+)?owner\s+is\s+[\w.-]+\.[\w.-]+/`)
	whoZeroOwners = regexp.MustCompile(`(?i)\b(0|zero|no|none)\s+(direct[- ]root\s+)?owners\b|\bno\s+direct[- ]root\s+owner\b`)
	// internal/report's condQualified, condNotSufficient, condNoOwner,
	// condShared, and the words condSole's sentence shares with the one
	// --all-paths adds. TestWhoSoleOwnedCondition holds the last to a screen.
	whoRemovalConditions = []string{"may not be sufficient", "necessary but not sufficient", "cannot remove it",
		"No single root is sufficient", "before it becomes unreachable from"}
)

// checkWhoNonExternalWording holds the non-external `who` answer to the
// wording its subject's class allows. A subject with a `local` reading has
// ownership that is not established (§2.3), so its screen does not call it
// third-party code or not third-party code: it is not external, and `who`
// reports owners only for the external surface (DEFECTS.md D19).
// Every other non-external subject keeps the third-party wording verbatim.
func checkWhoNonExternalWording(t *testing.T, out string, local bool) {
	t.Helper()
	flat := strings.Join(strings.Fields(out), " ")
	//
	// The rider on a screen without a `local` reading, "Direct-root
	// ownership is defined only for third-party code, ...",
	// is §4.8's rule that owner sets are defined for reachable external packages
	// and for no others. It is not pinned here; two recorded outputs hold it,
	// whobaseline/16.text.stdout and heuristiccues/B4.stdout.
	// On a `local` screen it must be gone.
	thirdParty := []string{"\nReachable, and not third-party code\n",
		"This subject is not third-party code, so that question is not about it."}
	external := []string{"\nReachable, and not external\n",
		"This subject is not external, so that question is not about it.",
		"`who` reports direct-root owners only for subjects in the target's external surface."}
	want, wrong := thirdParty, external
	if local {
		want, wrong = external, []string{"not third-party code", "defined only for third-party code"}
	}
	for _, w := range want {
		if !strings.Contains(out, w) && !strings.Contains(flat, w) {
			t.Errorf("answer missing %q:\n%s", w, out)
		}
	}
	for _, w := range wrong {
		if strings.Contains(out, w) || strings.Contains(flat, w) {
			t.Errorf("answer says %q:\n%s", w, out)
		}
	}
}

// numberedLines returns every line of a `who` answer after its Subject heading
// that carries a digit, other than the subject's own name and the two lines
// identifying the configuration in effect (its digest and its declared rule
// count). The build context above the heading is the result's identity too.
func numberedLines(out, subject string) []string {
	i := strings.Index(out, "\nSubject\n")
	if i < 0 {
		return []string{"(no Subject heading)"}
	}
	var bad []string
	for _, l := range strings.Split(out[i:], "\n") {
		f := strings.Fields(l)
		if len(f) > 0 && (f[0] == "digest:" || (f[0] == "declares:" && len(f) == 3 && f[2] == "rule(s)")) {
			continue
		}
		if strings.ContainsAny(strings.ReplaceAll(l, subject, ""), "0123456789") {
			bad = append(bad, l)
		}
	}
	return bad
}

// TestImpactHintRunsAsPrinted: the `who` command impact's redirect prints must
// answer when run. The flagless hint exited 2 on edgeremoval's corp.example/c,
// because that name is both a module and a package and `who` refuses it as
// ambiguous. The three cases are a module that is also a package (twice, one
// on the fixture where a first-party package outside F0 imports it) and a
// package that is not a module, where no flag is needed and none is printed.
func TestImpactHintRunsAsPrinted(t *testing.T) {
	for _, c := range []struct {
		dir, target, subject, flag string
	}{
		{"edgeremoval", "./cmd/app", "corp.example/c", "--module"},
		{"reentry", "./cmd/reentry", "corp.example/y", "--module"},
		{"sharedmodule", "./cmd/app", "corp.example/y/p1", ""},
	} {
		t.Run(c.dir+" "+c.subject, func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			var out, errb bytes.Buffer
			var got int
			cmds := recording(func() { got = run([]string{"impact", c.target, c.subject}, &out, &errb) })
			if got != exitError {
				t.Fatalf("impact exit %d, want %d: the subject is not a direct root", got, exitError)
			}
			var hint []string
			for _, cmd := range cmds {
				if cmd[0] == "who" {
					hint = cmd
				}
			}
			if hint == nil {
				t.Fatalf("no `depmag who` hint printed:\n%s", errb.String())
			}
			if hasFlag := slices.Contains(hint, c.flag); c.flag != "" && !hasFlag {
				t.Errorf("hint %v omits %s", hint, c.flag)
			}
			if c.flag == "" && (slices.Contains(hint, "--module") || slices.Contains(hint, "--package")) {
				t.Errorf("hint %v names a kind the subject does not need", hint)
			}
			out.Reset()
			errb.Reset()
			if got := run(hint, &out, &errb); got != exitOK {
				t.Errorf("the printed hint `depmag %s` exits %d:\n%s",
					strings.Join(hint, " "), got, errb.String())
			}
		})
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

// TestAnAbsoluteTargetReachesNoScreen is DEFECTS.md D1's reproduction through
// the binary's own sinks: `depmag surface <abs>/cmd/alpha` printed the
// absolute pattern under Target. Both the surface screen and the `who` echo
// must now carry the rendered `./cmd/alpha` and no absolute path. Neither
// prints a command here; a printed command carries its own rendering
// (TestAPrintedCommandRunsWhereItWasTyped).
func TestAnAbsoluteTargetReachesNoScreen(t *testing.T) {
	dir := fixtureDir(t, "twotargets")
	t.Chdir(dir)
	abs := filepath.Join(dir, "cmd", "alpha")
	for _, tc := range []struct {
		args []string
		exit int
	}{
		{[]string{"surface", abs}, exitOK},
		// twotargets reaches no external package: the diagnostic echoes it.
		{[]string{"who", abs, "example.com/x"}, exitError},
	} {
		args := tc.args
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != tc.exit {
			t.Errorf("%s: exit %d, want %d", args[0], got, tc.exit)
		}
		text := out.String() + errb.String()
		if strings.Contains(text, dir) {
			t.Errorf("%s: an absolute path reached output:\n%s", args[0], text)
		}
		if !strings.Contains(text, " ./cmd/alpha") {
			t.Errorf("%s: the rendered target ./cmd/alpha is missing:\n%s", args[0], text)
		}
	}
}

// TestTheBuildContextNamesTheWorkspaceMembers is §7.6's human half for §2.2's
// workspace mode: the members' module paths, in module-path order, which on
// workoutside differs from go.work's use order.
func TestTheBuildContextNamesTheWorkspaceMembers(t *testing.T) {
	t.Chdir(fixtureDir(t, filepath.Join("workoutside", "app")))
	var out, errb bytes.Buffer
	if got := run([]string{"surface", "./..."}, &out, &errb); got != exitOK {
		t.Fatalf("exit %d: %s", got, errb.String())
	}
	want := "workspace: example.com/wo/app, example.com/wo/outsider, example.com/wo/sib\n"
	if !strings.Contains(out.String(), want) {
		t.Errorf("the build context does not carry %q:\n%s", want, out.String())
	}
}

// rebased is the target `./cmd/app` typed in fixture dir renders as: re-based
// to the analysis root (§9.4), which for a workspace member is the directory
// holding go.work, one level up.
func rebased(dir string) string {
	if strings.HasSuffix(dir, "/app") {
		return "./app/cmd/app"
	}
	return "./cmd/app"
}

// TestAStdlibOnlyTargetIsRefusedOnItsAnchor is §11's "stdlib-only target",
// as the row spells its invocation: `depmag surface fmt` exits 2 naming `fmt`
// and the missing module, not "matches no package", which is false for a
// pattern that matched one. Run on versioned, where internal/collect's
// TestTargetsWhoseMatchedPackagesOwnNoModuleAreRefusedOnThatAnchor asserts
// the class through Collect; this is the binary's own diagnostic.
func TestAStdlibOnlyTargetIsRefusedOnItsAnchor(t *testing.T) {
	t.Chdir(fixtureDir(t, "versioned"))
	var out, errb bytes.Buffer
	if got := run([]string{"surface", "fmt"}, &out, &errb); got != exitError {
		t.Errorf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
	}
	if want := "depmag: " + collect.ErrNoModule.Error() + ": fmt\n"; errb.String() != want {
		t.Errorf("stderr = %q, want %q", errb.String(), want)
	}
	if strings.Contains(errb.String(), collect.ErrNoMatch.Error()) {
		t.Errorf("stderr %q reports the pattern as matching nothing; it matched fmt", errb.String())
	}
	if out.Len() != 0 {
		t.Errorf("a refused target must print no result: %q", out.String())
	}
}

// §11 "a file argument": exits 2 naming `command-line-arguments` and the
// missing module, not *matches no package*. A fixture's file argument is the
// row's own case, §4.3.1 defining it as the synthetic package's species, not
// as a path (owner's ruling of 2026-10-03, gap batch 6: 2); versioned's
// ./cmd/v/main.go is one. The sentence is read as the stdlib-only row's is.
func TestAFileArgumentIsRefusedOnItsAnchor(t *testing.T) {
	t.Chdir(fixtureDir(t, "versioned"))
	var out, errb bytes.Buffer
	if got := run([]string{"surface", "./cmd/v/main.go"}, &out, &errb); got != exitError {
		t.Errorf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
	}
	if want := "depmag: " + collect.ErrNoModule.Error() + ": command-line-arguments\n"; errb.String() != want {
		t.Errorf("stderr = %q, want %q", errb.String(), want)
	}
	if strings.Contains(errb.String(), collect.ErrNoMatch.Error()) {
		t.Errorf("stderr %q reports the pattern as matching nothing; it matched one package", errb.String())
	}
	if out.Len() != 0 {
		t.Errorf("a refused target must print no result: %q", out.String())
	}
}
