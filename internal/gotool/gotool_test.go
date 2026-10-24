package gotool

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// The offline contract must be proved directly, by asking the Go command what
// it sees, rather than inferred from a failure. A fixture that fails for some
// other reason - a missing go.sum entry, say - fails identically with and
// without the contract, so it proves nothing about the contract.
func TestOfflineContractReachesTheGoCommand(t *testing.T) {
	env, err := NewRunner(t.TempDir(), false).Env()
	if err != nil {
		t.Fatalf("go env: %v", err)
	}
	for _, c := range []struct{ name, got, want string }{
		{"GOPROXY", env.GOPROXY, "off"},
		{"GOTOOLCHAIN", env.GOTOOLCHAIN, "local"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q: the offline contract is not reaching the subprocess",
				c.name, c.got, c.want)
		}
	}
}

// --allow-download must restore the user's own environment, not a second
// hard-coded one.
func TestAllowDownloadDoesNotForceTheContract(t *testing.T) {
	env, err := NewRunner(t.TempDir(), true).Env()
	if err != nil {
		t.Fatalf("go env: %v", err)
	}
	if env.GOPROXY == "off" && env.GOTOOLCHAIN == "local" {
		t.Skip("the ambient environment is itself offline; nothing to distinguish")
	}
	if env.GOPROXY == "off" {
		t.Error("--allow-download still forced GOPROXY=off")
	}
}

// Later entries win, which is how the resolved context is imposed on go list
// after go env has been used to discover it.
func TestWithOverridesEarlierEntries(t *testing.T) {
	r := NewRunner(t.TempDir(), false).With("GOOS=linux", "GOARCH=amd64")
	env, err := r.Env()
	if err != nil {
		t.Fatalf("go env: %v", err)
	}
	if env.GOOS != "linux" || env.GOARCH != "amd64" {
		t.Errorf("GOOS/GOARCH = %s/%s: an imposed context did not reach the subprocess",
			env.GOOS, env.GOARCH)
	}
}

// §9.4 applies to failures. The Go command reports absolute paths; a
// diagnostic that carries the reporter's home directory cannot be pasted
// anywhere.
func TestErrorsAreSanitized(t *testing.T) {
	e := &Error{
		Args:   []string{"list"},
		Stderr: "stat /home/someone/repo/cmd/x: directory not found",
		Root:   "/home/someone/repo",
	}
	if strings.Contains(e.Error(), "/home/someone/repo") {
		t.Errorf("the analysed root leaked into the message: %s", e.Error())
	}
	if !strings.Contains(e.Error(), "./cmd/x") {
		t.Errorf("the useful part of the path was lost: %s", e.Error())
	}
}

func TestNoMatchIsDistinguishedFromABrokenAnalysis(t *testing.T) {
	if !(&Error{Stderr: "stat x: directory not found"}).NoMatch() {
		t.Error("a missing directory is a zero-match, not a broken analysis")
	}
	if (&Error{Stderr: "some other failure"}).NoMatch() {
		t.Error("an unrelated failure must not be reported as a zero-match")
	}
}

// go.work text as `go work edit -print` formats it (DEFECTS.md D39); text the
// Go command accepts in an order `-print` would not write ("inside another
// block"); and, defensively, shapes the Go command refuses before printing.
// A refused directive shape (block form, wrong argument count, repeat,
// malformed argument) reads as not declared, never guessed at; a refused
// raw-quoted `use` path leaves the directives beside it readable.
func TestParseWorkDirectives(t *testing.T) {
	for _, c := range []struct {
		name, text      string
		goV, toolchainV string
	}{
		{"plain", "go 1.25\n\ntoolchain go1.25.3\n\nuse ./a\n", "1.25", "go1.25.3"},
		{"trailing comments", "go 1.25 // g\n\ntoolchain go1.25.3 // pinned\n", "1.25", "go1.25.3"},
		{"default", "go 1.25\n\ntoolchain default\n", "1.25", "default"},
		{"undeclared", "use ./a\n", "", ""},
		{"commented out", "// go 1.25\n// toolchain go1.25.3\nuse ./a\n", "", ""},
		{"block form", "go (\n\t1.25\n)\n\ntoolchain (\n\tgo1.25.3\n)\n", "", ""},
		{"inside another block", "use (\n\ttoolchain\n\tgo\n)\n\ntoolchain go1.25.3\n", "", "go1.25.3"},
		{"extra argument", "go 1.25\n\ntoolchain go1.25.3 go1.26\n", "1.25", ""},
		{"missing argument", "go\n\ntoolchain\n", "", ""},
		{"repeated", "go 1.25\ngo 1.26\ntoolchain go1.25.3\ntoolchain go1.26.0\n", "", ""},
		{"unrecognised argument", "go v1.25\n\ntoolchain 1.25.3\n", "", ""},
		{"quoted argument", "go \"1.25\"\n\ntoolchain \"go1.25.3\"\n", "", ""},
		{"quoted path holding a parenthesis and a comment", "use \"./a ( //b\"\n\ngo 1.25\n\ntoolchain go1.27.1\n", "1.25", "go1.27.1"},
		{"use path ( printed unquoted", "use (\n\ngo 1.25\n\ntoolchain go1.27.1\n", "1.25", "go1.27.1"},
		{"use path ) and toolchain inside a block", "go 1.25\n\ntoolchain go1.27.1\n\nuse (\n\t)\n\ttoolchain\n)\n", "1.25", "go1.27.1"},
		{"refused: raw-quoted path", "use `./a ( //b`\n\ngo 1.25\n\ntoolchain go1.27.1\n", "1.25", "go1.27.1"},
		{"escaped quote in a path", "use \"./a\\\" (\"\ntoolchain go1.27.1\n", "", "go1.27.1"},
		{"prerelease", "go 1.27rc1\n\ntoolchain go1.27rc1\n", "1.27rc1", "go1.27rc1"},
	} {
		got := parseWorkDirectives([]byte(c.text))
		if got.Go != c.goV || got.Toolchain != c.toolchainV {
			t.Errorf("%s: go %q toolchain %q, want go %q toolchain %q",
				c.name, got.Go, got.Toolchain, c.goV, c.toolchainV)
		}
	}
}

// A SumOverlay reaches `go list` and nothing else, and no diagnostic names it
// (DEFECTS.md D53). Named here as a file that does not exist, in a directory
// with a space, so the Go command reading it fails and prints its path: the
// failure carries the overlay in neither its arguments nor its message, and is
// not taken for a refused checksum update. `go env`, which takes no -overlay,
// runs as before.
func TestASumOverlayReachesGoListAndNoDiagnostic(t *testing.T) {
	dir := t.TempDir()
	r := NewRunner(dir, false)
	r.SumOverlay = filepath.Join(dir, "with space", "missing.json")
	r.SumFile = filepath.Join(dir, "go.work.sum")
	if _, err := r.Env(); err != nil {
		t.Fatalf("go env with a SumOverlay: %v", err)
	}
	_, err := r.MainModules()
	var ge *Error
	if !errors.As(err, &ge) {
		t.Fatalf("go list -m with a missing overlay: error = %v, want the Go command's failure", err)
	}
	if !strings.Contains(ge.Stderr, "missing.json") {
		t.Fatalf("stderr %q does not name the overlay; the go list did not receive it", ge.Stderr)
	}
	if strings.Contains(strings.Join(ge.Args, " "), "overlay") {
		t.Errorf("Args = %q, want the caller's arguments only", ge.Args)
	}
	if msg := ge.Error(); strings.Contains(msg, "missing.json") || strings.Contains(msg, "with space") {
		t.Errorf("error = %q, want the overlay's path removed", msg)
	}
	if ge.SumUpdateRefused() {
		t.Errorf("an unreadable overlay is taken for a refused checksum update")
	}
}

// The classification of a failed `go list`, on the Go command's own stderr
// (DEFECTS.md D53). The refusal beside a pattern matching nothing, as go1.27.1
// prints it under the protection, is a refused update and not a zero-match.
// The same text without the protection metadata, the zero-match a missing
// directory gives under it, and an unreadable overlay are not refusals.
func TestARefusedChecksumUpdateIsNotAZeroMatch(t *testing.T) {
	const warning = "go: warning: \"./empty/...\" matched no packages\n"
	const refusal = "go: updates to go.sum needed, but go.sum is part of the overlay specified with -overlay\n"
	for _, tc := range []struct {
		name             string
		overlay, stderr  string
		refused, noMatch bool
	}{
		{"refusal beside a zero-match", "/t/ov.json", warning + refusal, true, false},
		{"refusal alone", "/t/ov.json", refusal, true, false},
		{"the same text without the protection", "", warning + refusal, false, true},
		{"a missing directory under the protection", "/t/ov.json",
			"go: pattern ./nosuch/...: lstat ./nosuch/: no such file or directory\n", false, true},
		{"an unreadable overlay", "/t/ov.json",
			"go: reading overlay: open /t/ov.json: no such file or directory\n", false, false},
	} {
		e := &Error{Args: []string{"list"}, Stderr: tc.stderr, Overlay: tc.overlay}
		if got := e.SumUpdateRefused(); got != tc.refused {
			t.Errorf("%s: SumUpdateRefused = %v, want %v", tc.name, got, tc.refused)
		}
		if got := e.NoMatch(); got != tc.noMatch {
			t.Errorf("%s: NoMatch = %v, want %v", tc.name, got, tc.noMatch)
		}
	}
}
