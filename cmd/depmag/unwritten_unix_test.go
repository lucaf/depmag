//go:build unix

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// ADR-0015's R7: the built program on Unix descriptors, which R1 to R6 cannot
// see because main is what gives run its streams.

// fileLimitProgram, in the environment of this test binary, names a depmag
// binary: the process lowers its own file size limit to fileLimit and becomes
// that program, with its own arguments.
const fileLimitProgram = "DEPMAG_TEST_FILE_LIMIT_PROGRAM"

// fileLimit is far above what the Go commands DepMag starts write, which are
// under the same limit.
const fileLimit = 64 << 20

func init() {
	program, ok := os.LookupEnv(fileLimitProgram)
	if !ok {
		return
	}
	os.Unsetenv(fileLimitProgram)
	limit := syscall.Rlimit{Cur: fileLimit, Max: fileLimit}
	err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit)
	if err == nil {
		err = syscall.Exec(program, append([]string{program}, os.Args[1:]...), os.Environ())
	}
	fmt.Fprintln(os.Stderr, "becoming the program under a file size limit:", err)
	os.Exit(1)
}

// readOnly is a descriptor open for reading only, which refuses every write.
func readOnly(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// brokenPipe is the writing end of a pipe whose reader has gone.
func brokenPipe(t *testing.T) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	t.Cleanup(func() { w.Close() })
	return w
}

// brokenSocket is a Unix stream socket whose peer has gone: EPIPE like the
// pipe's, from a descriptor that is not a pipe.
func brokenSocket(t *testing.T) *os.File {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatal(err)
	}
	syscall.Close(fds[0])
	f := os.NewFile(uintptr(fds[1]), "socket")
	t.Cleanup(func() { f.Close() })
	return f
}

// readerGone are the two descriptors that answer a write with EPIPE.
var readerGone = []struct {
	name string
	open func(*testing.T) *os.File
}{{"pipe", brokenPipe}, {"socket", brokenSocket}}

// builtRun is one run of a program: how it ended, and what it wrote to each
// stream that the caller did not replace.
type builtRun struct {
	state          *os.ProcessState
	stdout, stderr string
}

// exited requires an ordinary exit with code.
func (r builtRun) exited(t *testing.T, code int) {
	t.Helper()
	if r.state.ExitCode() != code {
		t.Errorf("%v, want exit %d; stderr %q", r.state, code, r.stderr)
	}
}

// brokenOff requires the run to have been ended by SIGPIPE.
func (r builtRun) brokenOff(t *testing.T) {
	t.Helper()
	ws, ok := r.state.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() || ws.Signal() != syscall.SIGPIPE {
		t.Errorf("%v, want ended by SIGPIPE; stderr %q", r.state, r.stderr)
	}
}

// start runs cmd in testmodes with this process's environment and extra; a nil
// stdout or stderr is captured.
func start(t *testing.T, cmd *exec.Cmd, stdout, stderr *os.File, extra ...string) builtRun {
	t.Helper()
	cmd.Dir = fixtureDir(t, "testmodes")
	cmd.Env = append(os.Environ(), extra...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	if stdout != nil {
		cmd.Stdout = stdout
	}
	if stderr != nil {
		cmd.Stderr = stderr
	}
	_ = cmd.Run() // how it ended is in ProcessState
	if cmd.ProcessState == nil {
		t.Fatalf("%q did not start", cmd.Args)
	}
	return builtRun{cmd.ProcessState, o.String(), e.String()}
}

// builtUnderTest builds depmag and leaves the process under GOFLAGS=-test.
func builtUnderTest(t *testing.T) string {
	t.Helper()
	setGoEnv(t, "", "off", "off", "")
	bin := buildDepmag(t, os.Environ())
	setGoEnv(t, "-test", "off", "off", "-test")
	return bin
}

// R7(a) to (h) on the ten runs.
func TestTheBuiltProgramWhoseOutputCannotBeWritten(t *testing.T) {
	bin := builtUnderTest(t)
	for _, args := range tenRuns() {
		on := func(t *testing.T, stdout, stderr *os.File) builtRun {
			t.Helper()
			return start(t, exec.Command(bin, args...), stdout, stderr)
		}
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			whole := on(t, nil, nil)
			full := whole.stdout
			if whole.exited(t, exitOK); full == "" || whole.stderr != theWarning {
				t.Fatalf("precondition: with both streams working, stdout %q, stderr %q", full, whole.stderr)
			}
			isFull := func(t *testing.T, r builtRun) {
				t.Helper()
				if r.stdout != full {
					t.Errorf("stdout\n%q\nwant the full result\n%q", r.stdout, full)
				}
			}
			t.Run("a, stdout refuses", func(t *testing.T) {
				r := on(t, readOnly(t), nil)
				r.exited(t, exitError)
				if !failureMessage(r.stderr, syscall.EBADF.Error()) {
					t.Errorf("stderr %q; want the failure message with %q", r.stderr, syscall.EBADF)
				}
			})
			t.Run("b, stderr refuses", func(t *testing.T) {
				r := on(t, nil, readOnly(t))
				r.exited(t, exitOK)
				isFull(t, r)
			})
			for _, gone := range readerGone {
				t.Run("c, stderr is a broken "+gone.name, func(t *testing.T) {
					r := on(t, nil, gone.open(t))
					r.exited(t, exitOK)
					isFull(t, r)
				})
				t.Run("d, stdout is a broken "+gone.name, func(t *testing.T) {
					r := on(t, gone.open(t), nil)
					r.brokenOff(t)
					if r.stderr != "" {
						t.Errorf("stderr %q, want none", r.stderr)
					}
				})
				t.Run("e, stdout refuses and stderr is a broken "+gone.name, func(t *testing.T) {
					on(t, readOnly(t), gone.open(t)).exited(t, exitError)
				})
			}
			for _, room := range []int{1, len(full) / 2, len(full) - 1, len(full)} {
				t.Run(fmt.Sprintf("f, a file with room for %d of %d", room, len(full)), func(t *testing.T) {
					fileWithRoom(t, bin, args, full, room)
				})
			}
			t.Run("g, stdout is the null device", func(t *testing.T) {
				null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer null.Close()
				r := on(t, null, nil)
				r.exited(t, exitOK)
				if r.stderr != theWarning {
					t.Errorf("stderr %q, want exactly the warning", r.stderr)
				}
			})
			t.Run("h, stdout is closed", func(t *testing.T) {
				closed := append([]string{"-c", `exec "$0" "$@" >&-`, bin}, args...)
				r := start(t, exec.Command("sh", closed...), nil, nil)
				r.exited(t, exitOK)
				if r.stdout != "" || r.stderr != theWarning {
					t.Errorf("stdout %q, stderr %q; want none, and exactly the warning", r.stdout, r.stderr)
				}
			})
		})
	}
}

// fileWithRoom is R7(f): standard output is a sparse file that ends room
// bytes below the program's file size limit.
func fileWithRoom(t *testing.T, bin string, args []string, full string, room int) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	begin := int64(fileLimit - room)
	if err := f.Truncate(begin); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(begin, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	r := start(t, exec.Command(self, args...), f, nil, fileLimitProgram+"="+bin)
	if room == len(full) {
		r.exited(t, exitOK)
		if r.stderr != theWarning {
			t.Errorf("stderr %q, want exactly the warning", r.stderr)
		}
	} else {
		r.exited(t, exitError)
		if !failureMessage(r.stderr, syscall.EFBIG.Error()) {
			t.Errorf("stderr %q; want the failure message with %q", r.stderr, syscall.EFBIG)
		}
	}
	got, err := io.ReadAll(io.NewSectionReader(f, begin, int64(room)+1))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != full[:room] {
		t.Errorf("the file took %d bytes\n%q\nwant the first %d of the result\n%q", len(got), got, room, full[:room])
	}
}

// R7(e), the twelve other runs that exit 2: an error message that standard
// error answers with EPIPE is lost, and the run still exits 2.
func TestTheBuiltProgramExits2WithNoReaderForItsMessage(t *testing.T) {
	bin := builtUnderTest(t)
	for _, args := range [][]string{
		{},
		{"nosuch"},
		{"-json"},
		{"who", "--module", "--package", "./app", "corp.example/aaa"},
		{"surface"},
		{"surface", "-h"},
		{"surface", "-nosuch", "./app"},
		{"surface", "./app", "-x"},
		{"impact", "./app"},
		{"surface", "./nosuch"},
		{"impact", "./app", "corp.example/tdep"},
		{"who", "./app", "corp.example/tdep"},
	} {
		for _, gone := range readerGone {
			t.Run(gone.name+" "+strings.Join(args, " "), func(t *testing.T) {
				r := start(t, exec.Command(bin, args...), nil, gone.open(t))
				r.exited(t, exitError)
				if r.stdout != "" {
					t.Errorf("stdout %q, want none", r.stdout)
				}
			})
		}
	}
}

// The program ignores SIGPIPE once it writes to standard error, and a process
// inherits an ignored signal, so no Go command may start after that. The `go`
// first in PATH here is a script that records whether SIGPIPE ends a process
// it starts, and then becomes the real one. The last run is the control: the
// same script, started with SIGPIPE ignored, records that.
func TestNoGoCommandInheritsAnIgnoredSIGPIPE(t *testing.T) {
	bin := builtUnderTest(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := filepath.Join(dir, "go")
	writeFile(t, script, `#!/bin/sh
if sh -c 'kill -PIPE $$' 2>/dev/null; then echo ignored; else echo ends; fi >>"$DEPMAG_TEST_LOG"
exec "$DEPMAG_TEST_GO" "$@"
`)
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"DEPMAG_TEST_LOG=" + log, "DEPMAG_TEST_GO=" + real}
	recorded := func(t *testing.T, cmd *exec.Cmd, stderr *os.File, code, atLeast int, want string) {
		t.Helper()
		writeFile(t, log, "")
		start(t, cmd, nil, stderr, env...).exited(t, code)
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Fields(string(b))
		if len(got) < atLeast || slices.ContainsFunc(got, func(s string) bool { return s != want }) {
			t.Errorf("the Go commands recorded %q; want at least %d, each %q", got, atLeast, want)
		}
	}
	for _, c := range []struct {
		args           []string
		code, commands int
	}{
		{[]string{"surface", "./app"}, exitOK, 2},
		{[]string{"surface", "--json", "--tests=only", "./app"}, exitOK, 3},
		{[]string{"impact", "./app", "corp.example/aaa"}, exitOK, 2},
		{[]string{"who", "--all-paths", "--module", "./app", "corp.example/aaa"}, exitOK, 2},
		{[]string{"surface", "./nosuch"}, exitError, 2},
		{[]string{"who", "./app", "corp.example/tdep"}, exitError, 2},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			recorded(t, exec.Command(bin, c.args...), nil, c.code, c.commands, "ends")
			recorded(t, exec.Command(bin, c.args...), brokenPipe(t), c.code, c.commands, "ends")
		})
	}
	t.Run("control", func(t *testing.T) {
		recorded(t, exec.Command("sh", "-c", `trap "" PIPE; exec "$0" env GOROOT`, script), nil, 0, 1, "ignored")
	})
}
