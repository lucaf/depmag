package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0014's required fixtures, W1 to W8: §2.2.1's warning about the
// inherited GOFLAGS entries DepMag dropped or overrode. Each case compares
// the whole of standard error, so a second line, a second warning, a value,
// a missing or misplaced clause and a wrong order all fail it. The names
// expected are written out in each case and never read off the program. A
// value or a withheld name that must not be printed holds `zqv`.

// setGoEnv is ADR-0014's environment control: the six variables that decide
// what the Go command inherits, then the precondition that the effective
// GOFLAGS is the one the test intends. Clearing GOFLAGS is not enough: a
// GOENV file sets it whether the process value is unset or empty, and
// GOENV=off still leaves $GOROOT/go.env, which only the precondition covers.
func setGoEnv(t *testing.T, goflags, goenv, gowork, effective string) {
	t.Helper()
	for k, v := range map[string]string{"GOFLAGS": goflags, "GOENV": goenv, "GOWORK": gowork,
		"GOOS": "", "GOARCH": "", "CGO_ENABLED": ""} {
		t.Setenv(k, v)
	}
	requireGoflags(t, effective)
}

// requireGoflags fails the test, as a broken precondition, unless the Go
// command's effective GOFLAGS is exactly want.
func requireGoflags(t *testing.T, want string) {
	t.Helper()
	// -changed=false, so that an inherited -changed does not make it print the
	// variable's name too.
	cmd := exec.Command("go", "env", "-changed=false", "GOFLAGS")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("precondition: go env GOFLAGS: %v", err)
	}
	if got := strings.TrimSuffix(string(out), "\n"); got != want {
		t.Fatalf("precondition: the effective GOFLAGS is %q, want %q", got, want)
	}
}

// inheritNoGoflags is the control for a test that requires an empty standard
// error of a run that exits 0: with no GOFLAGS entry in effect there is
// nothing to warn about. A go.work above the working directory is still found.
func inheritNoGoflags(t *testing.T) {
	t.Helper()
	setGoEnv(t, "", "off", "", "")
}

// The clauses of the warning, in ADR-0014's wording.
const (
	testClause = "; -test was ignored, and --tests chooses whether tests are included"
	pgoClause  = "; for -pgo, DepMag always loads packages with its own -pgo=off"
)

// warned is the whole standard error of a run that warns of names, a list as
// printed, or of none where every name is withheld, followed by tail.
func warned(names string, tail ...string) string {
	sets := "flags"
	if names != "" {
		sets = names + ","
	}
	return "depmag: warning: GOFLAGS sets " + sets +
		" which DepMag did not pass to the Go commands that load packages" + strings.Join(tail, "") + "\n"
}

// answers runs args, which must exit 0 with exactly wantErr on standard
// error, and returns standard output.
func answers(t *testing.T, args []string, wantErr string) string {
	t.Helper()
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitOK {
		t.Fatalf("GOFLAGS=%q, depmag %q: exit %d, want %d\nstderr: %s", os.Getenv("GOFLAGS"), args, got, exitOK, errb.String())
	}
	if errb.String() != wantErr {
		t.Errorf("GOFLAGS=%q, depmag %q: stderr\n%q\nwant\n%q", os.Getenv("GOFLAGS"), args, errb.String(), wantErr)
	}
	return out.String()
}

// oneDocument requires out to be exactly one JSON value, and returns the
// paths of its surface packages, if it has any.
func oneDocument(t *testing.T, args []string, out string) []string {
	t.Helper()
	var doc struct {
		Surface struct {
			Packages []struct {
				Path string `json:"path"`
			} `json:"packages"`
		} `json:"surface"`
	}
	dec := json.NewDecoder(strings.NewReader(out))
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("depmag %q: stdout is not a JSON document: %v\n%s", args, err, out)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		t.Errorf("depmag %q: stdout holds more than one JSON value:\n%s", args, out)
	}
	var paths []string
	for _, p := range doc.Surface.Packages {
		paths = append(paths, p.Path)
	}
	return paths
}

// W1: an inherited -test is reported, once, by every command in both formats
// and every test mode, --tests=only's two loads included, and changes no
// byte of standard output. corp.example/tdep, which only a test file
// imports, follows --tests alone.
func TestAnInheritedTestFlagIsWarnedOf(t *testing.T) {
	const tdep = "corp.example/tdep"
	t.Chdir(fixtureDir(t, "testmodes"))
	var runs [][]string
	for _, form := range [][]string{{"--json"}, nil} {
		for _, mode := range [][]string{nil, {"--tests=exclude"}, {"--tests=include"}, {"--tests=only"}} {
			flags := slices.Concat(form, mode)
			runs = append(runs,
				slices.Concat([]string{"surface"}, flags, []string{"./app"}),
				slices.Concat([]string{"impact"}, flags, []string{"./app", "corp.example/aaa"}),
				slices.Concat([]string{"who", "--module"}, flags, []string{"./app", "corp.example/aaa"}))
		}
	}
	setGoEnv(t, "", "off", "off", "")
	want := map[string]string{}
	for _, args := range runs {
		want[strings.Join(args, " ")] = answers(t, args, "")
	}
	check := func(args []string) {
		t.Helper()
		out := answers(t, args, warned("-test", testClause))
		if out != want[strings.Join(args, " ")] {
			t.Errorf("GOFLAGS=%q, depmag %q: stdout differs from the run with an empty GOFLAGS\ngot:\n%s\nwant:\n%s",
				os.Getenv("GOFLAGS"), args, out, want[strings.Join(args, " ")])
		}
		if !slices.Contains(args, "--json") {
			return
		}
		paths := oneDocument(t, args, out)
		if args[0] != "surface" {
			return
		}
		reaches := slices.Contains(args, "--tests=include") || slices.Contains(args, "--tests=only")
		if slices.Contains(paths, tdep) != reaches {
			t.Errorf("GOFLAGS=%q, depmag %q: %s in the surface: %v, want %v", os.Getenv("GOFLAGS"), args, tdep, !reaches, reaches)
		}
	}
	setGoEnv(t, "-test", "off", "off", "-test")
	for _, args := range runs {
		check(args)
	}
	for _, goflags := range []string{"--test", "-test=false"} {
		setGoEnv(t, goflags, "off", "off", goflags)
		check([]string{"surface", "--json", "./app"})
		check([]string{"surface", "./app"})
	}
}

// W2, W1's nearest negative: an entry DepMag applies or passes on is not
// reported, in whatever form it is written, set to nothing included.
func TestAnAppliedGoflagsEntryIsNotWarnedOf(t *testing.T) {
	src := fixtureDir(t, "twotargets")
	tmp := t.TempDir()
	gomod, err := os.ReadFile(filepath.Join(src, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	alt, overlay := filepath.Join(tmp, "alt.mod"), filepath.Join(tmp, "ov.json")
	writeFile(t, alt, string(gomod))
	writeFile(t, overlay, `{"Replace":{}}`)
	t.Chdir(src)
	entries := []string{""}
	for _, e := range []string{"-tags=x", "-tags=", "-mod=readonly", "-mod=", "-modfile=", "-overlay=",
		"-modfile=" + alt, "-overlay=" + overlay, "-trimpath"} {
		entries = append(entries, e, "-"+e)
	}
	entries = append(entries, "-a", "-asmflags=-I=x", "-buildvcs=false", "-gccgoflags=-O2", "-gcflags=-N",
		"-installsuffix=zz", "-modcacherw", "-n", "-p=2", "-pkgdir="+filepath.Join(tmp, "pkg"), "-v", "-x")
	for _, e := range entries {
		setGoEnv(t, e, "off", "off", e)
		answers(t, []string{"surface", "./cmd/alpha"}, "")
	}
}

// W3: an inherited -pgo is reported at any value, -pgo=off included, with
// ADR-0006's policy and no value; the document is the one of the fixture
// without a profile and with nothing inherited. The arguments of each load
// are TestEveryPackageLoadRunsWithPgoOff's (internal/collect).
func TestAnInheritedPgoIsWarnedOf(t *testing.T) {
	present, absent := pgoCopies(t, pgoTargets[5])
	profile := filepath.Join(t.TempDir(), "zqv.pgo")
	writeFile(t, profile, "")
	args := []string{"surface", "--json", "--tests=include", "./cmd/..."}
	setGoEnv(t, "", "off", "off", "")
	t.Chdir(absent)
	want := answers(t, args, "")
	t.Chdir(present)
	for _, e := range []string{"-pgo=auto", "-pgo=off", "-pgo", "--pgo=" + profile} {
		setGoEnv(t, e, "off", "off", e)
		if out := answers(t, args, warned("-pgo", pgoClause)); out != want {
			t.Errorf("GOFLAGS=%q: the document differs from the one with no profile and nothing inherited\ngot:\n%s\nwant:\n%s", e, out, want)
		}
	}
}

// W4: several entries at once. Each flag is named once, in the order GOFLAGS
// first sets it, with both clauses and no value; entries are split where the
// Go command splits them, at a tab and not at a no-break space.
func TestSeveralUnappliedEntriesAreNamedOnceInOrder(t *testing.T) {
	t.Chdir(fixtureDir(t, "testmodes"))
	goflags := "-toolexec=zqva\u00a0-zqvsecret\t--work\t-trimpath -e=true -pgo=off -test -tags=zqvb " +
		"-debug-trace=zqvc -find -nosuch=zqvd --e -test=false -coverprofile=zqve"
	setGoEnv(t, goflags, "off", "off", goflags)
	args := []string{"surface", "--json", "--tests=only", "./app"}
	oneDocument(t, args, answers(t, args,
		warned("-toolexec, -work, -e, -pgo, -test, -debug-trace, -find, -nosuch, -coverprofile", testClause, pgoClause)))
}

// refusingWriter is a standard output that takes nothing.
type refusingWriter struct{}

func (refusingWriter) Write([]byte) (int, error) { return 0, errors.New("the write is refused") }

// W5: a run that exits 2 is unchanged by a dropped entry and gets no warning,
// whether it is refused before the load, fails in it, fails on its subject
// after it, or fails writing its result. corp.example/tdep is reachable only
// with tests, so honouring -test would answer it. The write arm is both
// formats': a screen that standard output does not take exits 2 as a document
// does (§6.1, ADR-0015, whose own fixtures are in unwritten_test.go).
func TestARunThatExits2GetsNoWarning(t *testing.T) {
	t.Chdir(fixtureDir(t, "testmodes"))
	for _, c := range []struct {
		with, without string
		refuseWrite   bool
		args          []string
	}{
		{"-test -race", "-race", false, []string{"surface", "./app"}},
		{"-test '-x'", "'-x'", false, []string{"surface", "./app"}},
		{"-test", "", false, []string{"surface", "./nosuch"}},
		{"-test", "", false, []string{"impact", "./app", "corp.example/tdep"}},
		{"-test", "", false, []string{"who", "./app", "corp.example/tdep"}},
		{"-test", "", true, []string{"surface", "./app"}},
		{"-test", "", true, []string{"impact", "./app", "corp.example/aaa"}},
		{"-test", "", true, []string{"who", "--module", "./app", "corp.example/aaa"}},
		{"-test", "", true, []string{"surface", "--json", "./app"}},
		{"-test", "", true, []string{"impact", "--json", "./app", "corp.example/aaa"}},
		{"-test", "", true, []string{"who", "--json", "--module", "./app", "corp.example/aaa"}},
	} {
		fails := func(goflags string) string {
			setGoEnv(t, goflags, "off", "off", goflags)
			var out, errb bytes.Buffer
			var stdout io.Writer = &out
			if c.refuseWrite {
				stdout = refusingWriter{}
			}
			if got := run(c.args, stdout, &errb); got != exitError || out.Len() != 0 || errb.Len() == 0 {
				t.Errorf("GOFLAGS=%q, depmag %q, write refused %v: exit %d, %d bytes on stdout, stderr %q; want exit %d, none, a diagnostic",
					goflags, c.args, c.refuseWrite, got, out.Len(), errb.String(), exitError)
			}
			return errb.String()
		}
		if with, without := fails(c.with), fails(c.without); with != without {
			t.Errorf("depmag %q, write refused %v: stderr under GOFLAGS=%q\n%q\nand under GOFLAGS=%q\n%q",
				c.args, c.refuseWrite, c.with, with, c.without, without)
		}
	}
}

// W6: the entries reported are the effective ones. A persisted -test is
// reported with its clause though the process GOFLAGS is empty, a persisted
// entry DepMag passes on is not, and one a process GOFLAGS hides is not.
func TestTheWarningReadsTheEffectiveGoflags(t *testing.T) {
	t.Chdir(fixtureDir(t, "testmodes"))
	for _, c := range []struct{ process, persisted, effective, want string }{
		{"", "-test -trimpath", "-test -trimpath", warned("-test", testClause)},
		{"", "-trimpath", "-trimpath", ""},
		{"-trimpath", "-test", "-trimpath", ""},
	} {
		goenv := filepath.Join(t.TempDir(), "goenv")
		writeFile(t, goenv, "GOFLAGS="+c.persisted+"\n")
		setGoEnv(t, c.process, goenv, "off", c.effective)
		answers(t, []string{"surface", "--json", "./app"}, c.want)
	}
}

// warnsOnTestmodes runs `surface --json ./app` on testmodes under each
// GOFLAGS of want, which must exit 0 with that standard error and the
// document of an empty GOFLAGS.
func warnsOnTestmodes(t *testing.T, want []goflagsWarned) {
	t.Helper()
	t.Chdir(fixtureDir(t, "testmodes"))
	args := []string{"surface", "--json", "./app"}
	setGoEnv(t, "", "off", "off", "")
	doc := answers(t, args, "")
	for _, c := range want {
		setGoEnv(t, c.goflags, "off", "off", c.goflags)
		if out := answers(t, args, c.stderr); out != doc {
			t.Errorf("GOFLAGS=%q: the document differs from the one with an empty GOFLAGS\ngot:\n%s\nwant:\n%s", c.goflags, out, doc)
		}
	}
}

type goflagsWarned struct{ goflags, stderr string }

// W7: any other dropped entry is reported alone, with neither clause, one
// whose value or name only resembles -test or -pgo included.
func TestADroppedEntryIsWarnedOfWithoutAClause(t *testing.T) {
	warnsOnTestmodes(t, []goflagsWarned{
		{"-e", warned("-e")},
		{"-find", warned("-find")},
		{"-work", warned("-work")},
		{"-toolexec=zqv", warned("-toolexec")},
		{"-debug-trace=zqv", warned("-debug-trace")},
		{"-nosuch=zqv-test-pgo", warned("-nosuch")},
		{"-testx", warned("-testx")},
		{"-pgox", warned("-pgox")},
	})
}

// W8: a flag name outside ADR-0014's pattern is counted and not printed. The
// first four are (a), one withheld name alone, for a slash, a first character
// that is not a letter or digit, a letter and a digit that are not ASCII;
// then (b) to (e). A name is counted once however often it is set, and the
// count is given only where it is not zero.
func TestAFlagNameOutsideThePatternIsWithheld(t *testing.T) {
	const one = "; 1 flag name withheld"
	warnsOnTestmodes(t, []goflagsWarned{
		{"-/zqv/dir=1", warned("", one)},
		{"-_zqv", warned("", one)},
		{"-zqv\u00e9", warned("", one)},
		{"-zqv\u0663", warned("", one)},
		{"-e -/zqv/a=1 --/zqv/a=2 -zqv.b -trimpath -zqv:c -test", warned("-e, -test", testClause, "; 3 flag names withheld")},
		{"-Ab-c_9- --9x", warned("-Ab-c_9-, -9x")},
		{"-e -/zqv/dir=1", warned("-e", one)},
		{"-/zqv/a -/zqv/b", warned("", "; 2 flag names withheld")},
	})
}

// The cases below are beside W1 to W8, which pass on a build with any one of
// these faults: who saying nothing of a subject that is not external, entries
// split at a space and a tab only, a name matched without regard to case, and
// $GOROOT/go.env not read.

// A who subject that is not external is answered on an exit 0 like any other,
// so its answer carries the warning too: the target's own module and package,
// and a `local` module.
func TestAWhoAnswerForANonExternalSubjectIsWarnedOf(t *testing.T) {
	for _, c := range []struct {
		dir, gowork string
		args        []string
	}{
		{"testmodes", "off", []string{"--module", "./app", "example.com/tm"}},
		{"testmodes", "off", []string{"--package", "./app", "example.com/tm/app"}},
		{"localboundary/app", "", []string{"./cmd/app", "example.com/lb/tools"}},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			for _, form := range [][]string{nil, {"--json"}} {
				args := slices.Concat([]string{"who"}, form, c.args)
				setGoEnv(t, "", "off", c.gowork, "")
				want := answers(t, args, "")
				if form == nil && !strings.Contains(want, "\nReachable, and not ") {
					t.Fatalf("depmag %q: not the answer for a subject that is not external:\n%s", args, want)
				}
				setGoEnv(t, "-test", "off", c.gowork, "-test")
				if out := answers(t, args, warned("-test", testClause)); out != want {
					t.Errorf("depmag %q: stdout under GOFLAGS=-test\n%s\nand under an empty GOFLAGS\n%s", args, out, want)
				}
			}
		})
	}
}

// The Go command also ends an entry at a newline and at a carriage return.
func TestEntriesAreSplitAtANewlineAndACarriageReturn(t *testing.T) {
	warnsOnTestmodes(t, []goflagsWarned{
		{"-toolexec=zqv\n-work", warned("-toolexec, -work")},
		{"-toolexec=zqv\r-work", warned("-toolexec, -work")},
	})
}

// U+017F and U+212A are the two letters outside ASCII that fold to an ASCII
// letter, s and k, so a pattern of ASCII letters matched without regard to
// case admits them. Each is withheld.
func TestALetterThatFoldsToAnASCIIOneIsWithheld(t *testing.T) {
	const one = "; 1 flag name withheld"
	warnsOnTestmodes(t, []goflagsWarned{
		{"-zqv\u017f", warned("", one)},
		{"-zqv\u212a", warned("", one)},
	})
}

// §2.2.1 counts $GOROOT/go.env among the places GOFLAGS is inherited from.
// The toolchain's own file is not touched: GOROOT names a temporary directory
// of links to its entries, with a go.env of its own. An entry set only there
// is reported, one DepMag passes on is not, and one that a process GOFLAGS
// hides is not.
func TestTheWarningReadsTheToolchainsGoEnv(t *testing.T) {
	inheritNoGoflags(t)
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}
	real := strings.TrimSpace(string(out))
	entries, err := os.ReadDir(real)
	if err != nil {
		t.Fatal(err)
	}
	goroot := t.TempDir()
	for _, e := range entries {
		if e.Name() == "go.env" {
			continue
		}
		if err := os.Symlink(filepath.Join(real, e.Name()), filepath.Join(goroot, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
	defaults, err := os.ReadFile(filepath.Join(real, "go.env"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	t.Chdir(fixtureDir(t, "testmodes"))
	t.Setenv("GOROOT", goroot)
	for _, c := range []struct{ process, goenv, effective, want string }{
		{"", "-test -trimpath", "-test -trimpath", warned("-test", testClause)},
		{"", "-trimpath", "-trimpath", ""},
		{"-trimpath", "-test", "-trimpath", ""},
	} {
		writeFile(t, filepath.Join(goroot, "go.env"), string(defaults)+"\nGOFLAGS="+c.goenv+"\n")
		setGoEnv(t, c.process, "off", "off", c.effective)
		answers(t, []string{"surface", "--json", "./app"}, c.want)
	}
}
