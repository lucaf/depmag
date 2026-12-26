package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ADR-0015's required fixtures, R1 to R6: what a run does when standard
// output does not take its result in full, or standard error its warning or
// its error message (§6.1, §2.2.1). R7, on the built program, is in
// unwritten_unix_test.go. Every case asserts the effective GOFLAGS it runs
// under, so "no warning" never holds for want of anything to warn about.

// errNoRoom is the error a writer below gives for a write it refuses.
var errNoRoom = errors.New("zqv: no more room")

// unlimited is a limit no result reaches.
const unlimited = 1 << 30

// limited takes the first n bytes it is given and refuses what crosses them,
// and an empty write once it is full. One that recovers takes every write
// after the first it refused.
type limited struct {
	n        int
	recovers bool
	refused  bool
	got      bytes.Buffer
}

func (w *limited) Write(p []byte) (int, error) {
	if w.refused && w.recovers {
		return w.got.Write(p)
	}
	k := min(len(p), w.n-w.got.Len())
	w.got.Write(p[:k])
	if k < len(p) || len(p) == 0 && w.got.Len() == w.n {
		w.refused = true
		return k, errNoRoom
	}
	return k, nil
}

// fullButFailing takes every byte of each write and still reports an error.
type fullButFailing struct {
	got   bytes.Buffer
	first string // what the first write gave
}

func (w *fullButFailing) Write(p []byte) (int, error) {
	if w.got.Len() == 0 {
		w.first = string(p)
	}
	w.got.Write(p)
	return len(p), errNoRoom
}

// failsAt takes every write whole but the k-th, which it fails after taking
// nothing or half of it.
type failsAt struct {
	k, calls int
	half     bool
	failed   bool
	taken    int // the bytes taken up to the failure
	got      bytes.Buffer
}

func (w *failsAt) Write(p []byte) (int, error) {
	w.calls++
	if w.calls != w.k {
		return w.got.Write(p)
	}
	n := 0
	if w.half {
		n = len(p) / 2
	}
	w.got.Write(p[:n])
	w.failed, w.taken = true, w.got.Len()
	return n, errNoRoom
}

// tenRuns are ADR-0015's ten runs, in testmodes.
func tenRuns() [][]string {
	var runs [][]string
	for _, a := range [][]string{
		{"surface", "./app"},
		{"impact", "./app", "corp.example/aaa"},
		{"who", "--module", "./app", "corp.example/aaa"},
		{"who", "--packages", "--all-paths", "--module", "./app", "corp.example/aaa"},
		{"who", "--module", "./app", "example.com/tm"},
	} {
		runs = append(runs, a, slices.Insert(slices.Clone(a), 1, "--json"))
	}
	return runs
}

// furtherScreens are ADR-0015's 28 further screens: they print the parts the
// ten runs do not.
var furtherScreens = []struct {
	fixture string
	// goflags gives the entry a run needs in GOFLAGS beside -test, nil for none.
	// It is called in the fixture's directory.
	goflags func(*testing.T) string
	args    []string
}{
	{"cfgroot", nil, []string{"surface", "./..."}},
	{"impactlocal/app", nil, []string{"surface", "./..."}},
	{"impactlocal/app", nil, []string{"impact", "./...", "corp.example/x"}},
	{"impactlocal/app", nil, []string{"who", "--all-paths", "--module", "./...", "corp.example/x"}},
	{"classified/app", nil, []string{"surface", "--tests=only", "./..."}},
	{"classified/app", nil, []string{"who", "--all-paths", "--module", "./...", "example.com/cl/tools"}},
	{"pgowork/app", nil, []string{"surface", "--tests=only", "./..."}},
	{"wsvendor/app", nil, []string{"who", "--all-paths", "--module", "./...", "example.com/wsv/app"}},
	{"nested", nil, []string{"who", "--all-paths", "--module", "./...", "corp.example/r"}},
	{"ownedvariant/app", nil, []string{"surface", "./..."}},
	{"onlysurvive", nil, []string{"who", "--all-paths", "--module", "./app", "corp.example/m"}},
	{"localboundary/app", nil, []string{"impact", "./...", "corp.example/e"}},
	{"testmodes", nil, []string{"who", "--tests=only", "--module", "./app", "corp.example/aaa"}},
	{"testmodes", nil, []string{"who", "--tests=only", "--module", "./app", "corp.example/tdep"}},
	{"testmodes", nil, []string{"who", "--tests=only", "--packages", "--package", "./app", "corp.example/tdep"}},
	{"testmodes", nil, []string{"impact", "--tests=only", "./...", "corp.example/both"}},
	{"testmodes", nil, []string{"surface", "--tags=zq", "./app"}},
	{"deadf0", nil, []string{"impact", "--tests=only", "./...", "corp.example/s"}},
	{"replacemodule", nil, []string{"who", "--tests=only", "--module", "./...", "example.com/a"}},
	{"replacemodule", nil, []string{"who", "--tests=only", "--packages", "--package", "./...", "example.com/a"}},
	{"ownerless/app", nil, []string{"who", "--packages", "--module", "./cmd/app", "corp.example/e"}},
	{"workoutside/app", nil, []string{"surface", "../../outsider/..."}},
	{"overlayplain", func(*testing.T) string { return "-overlay=ov.json" }, []string{"surface", "./..."}},
	{"twotargets", olderToolchainModfile, []string{"surface", "./cmd/alpha"}},
	{"mixedlocal", nil, []string{"who", "./cmd/app", "example.com/ml/tools"}},
	{"onlylocal/app", nil, []string{"impact", "--tests=only", "./lib", "corp.example/t"}},
	{"testmodes", testingImportsAaa, []string{"who", "--tests=include", "--module", "./app", "corp.example/aaa"}},
	{manyImporters, nil, []string{"impact", "./many/...", "corp.example/aaa"}},
}

// olderToolchainModfile is -modfile naming a copy of the go.mod here, outside
// the tree, that declares a toolchain other than the running one and no newer.
func olderToolchainModfile(t *testing.T) string {
	t.Helper()
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	alt := filepath.Join(t.TempDir(), "alt.mod")
	writeFile(t, alt, string(gomod)+"\ntoolchain go1.26.0\n")
	return "-modfile=" + alt
}

// testingImportsAaa is -overlay naming a file, outside the tree, that adds to
// the standard library's testing package a file importing corp.example/aaa.
func testingImportsAaa(t *testing.T) string { return testingImports(t, "corp.example/aaa") }

// testingImports is testingImportsAaa for a package given by its import path.
func testingImports(t *testing.T, path string) string {
	t.Helper()
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}
	dir := t.TempDir()
	added, overlay := filepath.Join(dir, "zq.go"), filepath.Join(dir, "ov.json")
	writeFile(t, added, "package testing\n\nimport _ \""+path+"\"\n")
	replace, err := json.Marshal(map[string]map[string]string{"Replace": {
		filepath.Join(strings.TrimSpace(string(goroot)), "src", "testing", "zq.go"): added,
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, overlay, string(replace))
	return "-overlay=" + overlay
}

// manyImporters names the fixture the test makes: testmodes with eleven
// packages under many/ that import corp.example/aaa, one more than the import
// edges `impact` lists.
const manyImporters = "testmodes, many importers"

func screenDir(t *testing.T, fixture string) string {
	t.Helper()
	if fixture != manyImporters {
		return fixtureDir(t, fixture)
	}
	dir := filepath.Join(t.TempDir(), "testmodes")
	if err := os.CopyFS(dir, os.DirFS(fixtureDir(t, "testmodes"))); err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Split("abcdefghijk", "") {
		pkg := filepath.Join(dir, "many", name)
		if err := os.MkdirAll(pkg, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(pkg, "p.go"), "package p\n\nimport _ \"corp.example/aaa\"\n")
	}
	return dir
}

// theWarning is the whole standard error of a run that exits 0 under
// GOFLAGS=-test.
var theWarning = warned("-test", testClause)

// eachOfTheTen runs f on each of the ten runs under GOFLAGS=-test, with its
// full result: standard output where both streams work.
func eachOfTheTen(t *testing.T, f func(t *testing.T, args []string, full string)) {
	for _, args := range tenRuns() {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Chdir(fixtureDir(t, "testmodes"))
			setGoEnv(t, "-test", "off", "off", "-test")
			f(t, args, answers(t, args, theWarning))
		})
	}
}

// eachFurtherScreen is eachOfTheTen for the 28 further screens.
func eachFurtherScreen(t *testing.T, f func(t *testing.T, args []string, full string)) {
	if len(furtherScreens) != 28 {
		t.Fatalf("%d further screens, want ADR-0015's 28", len(furtherScreens))
	}
	for _, c := range furtherScreens {
		t.Run(c.fixture+" "+strings.Join(c.args, " "), func(t *testing.T) {
			t.Chdir(screenDir(t, c.fixture))
			goflags := "-test"
			if c.goflags != nil {
				// It can run the Go command, so the control comes first too.
				setGoEnv(t, "", "off", "", "")
				goflags = c.goflags(t) + " -test"
			}
			setGoEnv(t, goflags, "off", "", goflags)
			f(t, c.args, answers(t, c.args, theWarning))
		})
	}
}

// failureMessage reports whether stderr is what a run leaves there when its
// result could not be written: it begins `depmag: `, holds the error the
// write gave, and has no line that warns.
func failureMessage(stderr, cause string) bool {
	return strings.HasPrefix(stderr, "depmag: ") && strings.Contains(stderr, cause) &&
		!strings.Contains("\n"+stderr, "\ndepmag: warning:")
}

// unwritten runs args on stdout, which must exit 2 with the failure message.
func unwritten(t *testing.T, args []string, stdout io.Writer) {
	t.Helper()
	var stderr bytes.Buffer
	if got := run(args, stdout, &stderr); got != exitError {
		t.Errorf("exit %d, want %d", got, exitError)
	}
	if !failureMessage(stderr.String(), errNoRoom.Error()) {
		t.Errorf("stderr %q; want a message that begins \"depmag: \", holds %q and does not warn", stderr.String(), errNoRoom)
	}
}

// holds requires what a stream took to be exactly want.
func holds(t *testing.T, stream string, got *bytes.Buffer, want string) {
	t.Helper()
	if got.String() != want {
		t.Errorf("%s holds %d bytes\n%q\nwant %d\n%q", stream, got.Len(), got.String(), len(want), want)
	}
}

// R1: standard output refuses every byte.
func TestAResultThatIsRefusedExits2(t *testing.T) {
	for _, goflags := range []string{"", "-test"} {
		for _, args := range tenRuns() {
			t.Run("GOFLAGS="+goflags+" "+strings.Join(args, " "), func(t *testing.T) {
				t.Chdir(fixtureDir(t, "testmodes"))
				setGoEnv(t, goflags, "off", "off", goflags)
				var stdout limited
				unwritten(t, args, &stdout)
				holds(t, "stdout", &stdout.got, "")
			})
		}
	}
}

// writtenInPart is R2's cut: standard output takes one byte, half the result,
// and all of it but the last byte.
func writtenInPart(t *testing.T, args []string, full string) {
	for _, n := range []int{1, len(full) / 2, len(full) - 1} {
		stdout := &limited{n: n}
		unwritten(t, args, stdout)
		holds(t, "stdout", &stdout.got, full[:n])
	}
}

// R2, the ten: a result written in part. A document cut before its last byte,
// the newline, still parses, and the run exits 2 all the same.
func TestAResultWrittenInPartExits2(t *testing.T) {
	eachOfTheTen(t, func(t *testing.T, args []string, full string) {
		if slices.Contains(args, "--json") && !json.Valid([]byte(full[:len(full)-1])) {
			t.Fatal("precondition: the document without its last byte does not parse")
		}
		writtenInPart(t, args, full)
	})
}

// R2, the 28 further screens.
func TestAFurtherScreenWrittenInPartExits2(t *testing.T) { eachFurtherScreen(t, writtenInPart) }

// R2: standard output takes every byte of a write and still reports an error.
// The error decides, not the count, and nothing follows the write.
func TestAResultTakenWithAnErrorExits2(t *testing.T) {
	eachOfTheTen(t, func(t *testing.T, args []string, full string) {
		var stdout fullButFailing
		unwritten(t, args, &stdout)
		holds(t, "stdout", &stdout.got, stdout.first)
		if stdout.first == "" || !strings.HasPrefix(full, stdout.first) {
			t.Errorf("the first write is not a beginning of the full result: %q", stdout.first)
		}
	})
}

// R3, the nearest counterexample of R1 and R2: standard output has room for
// exactly the result, and refuses any further write, an empty one included.
func TestAResultThatJustFitsExits0(t *testing.T) {
	eachOfTheTen(t, func(t *testing.T, args []string, full string) {
		stdout := &limited{n: len(full)}
		var stderr bytes.Buffer
		if got := run(args, stdout, &stderr); got != exitOK {
			t.Errorf("exit %d, want %d", got, exitOK)
		}
		holds(t, "stdout", &stdout.got, full)
		holds(t, "stderr", &stderr, theWarning)
	})
}

// eachWriteFails is R4: the k-th write fails and every other one would
// succeed, for each k until a run makes fewer writes. It stops at the first k
// that gives a wrong answer.
func eachWriteFails(t *testing.T, args []string, full string) {
	for k := 1; ; k++ {
		for _, half := range []bool{false, true} {
			stdout := &failsAt{k: k, half: half}
			var stderr bytes.Buffer
			got := run(args, stdout, &stderr)
			if !stdout.failed {
				if got != exitOK || stdout.got.String() != full {
					t.Errorf("a run of %d writes, none failed: exit %d, want %d and the full result; stdout\n%q",
						stdout.calls, got, exitOK, stdout.got.String())
				}
				if k == 1 {
					t.Error("the run wrote nothing to standard output")
				}
				return
			}
			if got != exitError || stdout.got.Len() != stdout.taken || !strings.HasPrefix(full, stdout.got.String()) ||
				!failureMessage(stderr.String(), errNoRoom.Error()) {
				t.Errorf("write %d fails, half of it taken %v: exit %d, %d bytes on stdout and %d of them before the failure, "+
					"a beginning of the full result %v, stderr %q; want exit %d, none after it, true, the failure message",
					k, half, got, stdout.got.Len(), stdout.taken, strings.HasPrefix(full, stdout.got.String()), stderr.String(), exitError)
				return
			}
		}
	}
}

// R4, the ten and the 28 further screens: no write follows a failed one, so
// what is on standard output is a beginning of the result and has no hole.
func TestNothingIsWrittenAfterAFailedWrite(t *testing.T) { eachOfTheTen(t, eachWriteFails) }

func TestNothingOfAFurtherScreenIsWrittenAfterAFailedWrite(t *testing.T) {
	eachFurtherScreen(t, eachWriteFails)
}

// R5: the warning is lost, whole or in part. It is tried once, the result
// stands, and nothing reports the loss, also where standard error would take
// a later write.
func TestALostWarningLeavesTheResultAndExit0(t *testing.T) {
	eachOfTheTen(t, func(t *testing.T, args []string, full string) {
		for _, n := range []int{0, 20} {
			for _, recovers := range []bool{false, true} {
				var stdout bytes.Buffer
				stderr := &limited{n: n, recovers: recovers}
				if got := run(args, &stdout, stderr); got != exitOK {
					t.Errorf("stderr takes %d bytes, recovers %v: exit %d, want %d", n, recovers, got, exitOK)
				}
				holds(t, "stdout", &stdout, full)
				holds(t, "stderr", &stderr.got, theWarning[:n])
			}
		}
	})
}

// R6: an error message is lost, whole or in part, and the run still exits 2.
func TestALostErrorMessageStillExits2(t *testing.T) {
	lost := func(t *testing.T, args []string, stdout *limited, n int) {
		t.Helper()
		stderr := &limited{n: n}
		if got := run(args, stdout, stderr); got != exitError {
			t.Errorf("stderr takes %d bytes: exit %d, want %d", n, got, exitError)
		}
		holds(t, "stdout", &stdout.got, "")
		if !stderr.refused || stderr.got.Len() > n {
			t.Errorf("stderr took %q and refused a write: %v; want at most %d bytes, and a message refused", stderr.got.String(), stderr.refused, n)
		}
	}
	eachOfTheTen(t, func(t *testing.T, args []string, _ string) {
		for _, n := range []int{0, 5} {
			lost(t, args, &limited{}, n)
		}
	})
	t.Run("surface ./nosuch", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "testmodes"))
		setGoEnv(t, "-test", "off", "off", "-test")
		lost(t, []string{"surface", "./nosuch"}, &limited{n: unlimited}, 0)
	})
}
