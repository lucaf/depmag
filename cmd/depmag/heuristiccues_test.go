package main

import (
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// heuristicCuesContext holds the analysis context by flags, the who
// baseline's controls (testdata/whobaseline/README.md), so the recorded bytes
// do not follow the host: the program runs on this host and analyses for
// linux/amd64 with cgo off.
var heuristicCuesContext = []string{"--goos=linux", "--goarch=amd64", "--cgo=0"}

// heuristicCuesInvocations are the planned invocations of the fixture
// internal/collect/testdata/heuristiccues, each run from its root and each
// expected to succeed. The recorded stdout of one is this package's
// testdata/heuristiccues/<name>.stdout. args holds the command and then its
// own arguments; argv puts the context flags between.
var heuristicCuesInvocations = []heuristicCuesInvocation{
	// A: no configuration. Discovery finds none, and none is passed.
	{"A1", []string{"surface", "./cmd/app"}},
	{"A2", []string{"surface", "--json", "./cmd/app"}},
	{"A3", []string{"who", "./cmd/app", "corp.example/libs/kit"}},
	{"A4", []string{"impact", "./cmd/app", "corp.example/platform"}},
	// B: first_party corp.example/libs/*, which matches kit and wire.
	{"B1", []string{"surface", "--config", "ownership-libs.json", "./cmd/app"}},
	{"B2", []string{"surface", "--json", "--config", "ownership-libs.json", "./cmd/app"}},
	{"B3", []string{"who", "--config", "ownership-libs.json", "./cmd/app", "github.com/upstream/lib"}},
	{"B4", []string{"who", "--config", "ownership-libs.json", "./cmd/app", "corp.example/libs/kit"}},
	// C: first_party corp.example/*, which matches kit, wire, platform and svc.
	{"C1", []string{"surface", "--config", "ownership-domain.json", "./cmd/app"}},
	{"C2", []string{"surface", "--json", "--config", "ownership-domain.json", "./cmd/app"}},
}

type heuristicCuesInvocation struct {
	name string
	args []string
}

func (inv heuristicCuesInvocation) argv() []string {
	return slices.Concat(inv.args[:1], heuristicCuesContext, inv.args[1:])
}

// versionPlaceholder stands, once in every recorded stdout, for the invoked
// toolchain's version: the text scope line's "analysed with" value, or the
// document's effective_context.toolchain.
const versionPlaceholder = "{{GOVERSION}}"

// TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput is a regression check
// on current output. It holds what the built program prints for the fixture
// internal/collect/testdata/heuristiccues to what a build of 7b933f7 printed
// there, byte for byte: seven screens and three documents. The fixture's own
// comment draws its graph; this package's testdata/heuristiccues/README.md
// gives the capture, the environment and the measurements behind the one
// substitution, and the producer insertion ADR-0010 added after them.
//
// §4.4 and §16 principle 11: an unclassified `local` bucket is on the screen
// beside the counts it is excluded from. A1 and A4 list kit, wire and lib,
// each with the replacement that makes it `local`; B1 and C1 list lib alone;
// and every bucket ends with §4.4's instruction to classify in .depmag.json.
//
// B1 and C1 show one per-rule row and the distinct total, without the overlap
// caveat, which §4.6 requires only for two or more rows under the owner's
// decision of 2026-12-19 on D14 (docs/implementation/DEFECTS.md). A1 and B1
// name AFF in the overlap statement, and A3 and B3 call their `local` subject
// not external, on the owner's decisions of 2026-12-19 on D23 and D19; the
// README says which lines those decisions changed.
//
// It runs the program, not run(). The program is built once, for this host,
// and every invocation is a child process of this test whose exit status,
// standard output and standard error are read from the process. run() is
// handed its two writers, so a test calling it sees what was written through
// them and nothing else: a line the program wrote to its own os.Stdout or
// os.Stderr would pass. TestDirectChildOutputReachesItsAssertion checks that
// such a line is rejected here.
//
// The context flags are heuristicCuesContext's. The test first sets the six
// variables the who baseline sets (inheritNoGoflags): GOENV to off, and GOWORK,
// GOFLAGS, GOOS, GOARCH and CGO_ENABLED to empty, and requires the effective
// GOFLAGS to be empty. The last four are then removed from the child's
// environment, which keeps the first two. The invoked toolchain's version,
// which no flag sets, is stored as a placeholder and put back from
// `go env GOVERSION` under GOTOOLCHAIN=local, the setting every collection
// runs the Go command under, so the version is compared in place. The
// recordings predate ADR-0010's producer, so it is inserted into each
// expectation, below the title or after `"schema_version": 1,`, as the test
// reads it from the built program's build information. They predate ADR-0011's
// target_locations too, which is inserted into each expected document after
// its target (insertTargetLocations), and ADR-0016's ownerless_origins
// and retained_origins, inserted as the empty lists this fixture
// gives (insertOrigins), and ADR-0018's tool tags and GOFIPS140, inserted into
// every expectation as the Go command gives them for the same context
// (insertToolTags). Nothing the program prints is rewritten,
// and stdout is compared as bytes, not decoded.
//
// For each invocation: the exit status is 0, stderr is empty, stdout is the
// recorded file, and the fixture's tree, every directory and every file's
// bytes, is the same after the run as before it.
//
// The expectations protect current output only. They were captured, not
// derived, and a deliberate change to one of these screens or documents
// changes its recorded file in the same commit, for its stated reason.
func TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput(t *testing.T) {
	inheritNoGoflags(t)
	fixture := fixtureDir(t, "heuristiccues")
	env := heuristicCuesEnviron()
	version := invokedGoVersion(t, env)
	build := captureBuild(t)
	bin := buildDepmag(t, env)

	// Read from the program just built and from this process, not assumed:
	// which toolchain built the child, what it runs on, and what it analyses
	// for are three different things. The child's producer is read here too.
	info, err := buildinfo.ReadFile(bin)
	if err != nil {
		t.Fatalf("reading the built program's build information: %v", err)
	}
	producer := restatedProducer(info)
	built := map[string]string{}
	for _, s := range info.Settings {
		built[s.Key] = s.Value
	}
	t.Logf("depmag built by %s for %s/%s, run as a child process on this %s/%s host; "+
		"invoked toolchain %s; analysis context %s",
		info.GoVersion, built["GOOS"], built["GOARCH"], runtime.GOOS, runtime.GOARCH,
		version, strings.Join(heuristicCuesContext, " "))

	for _, inv := range heuristicCuesInvocations {
		t.Run(inv.name, func(t *testing.T) {
			want := recordedStdout(t, inv, version, producer, build)
			before := wholeTree(t, fixture)
			got := runChild(t, bin, fixture, env, inv.argv()...)
			for _, assertion := range got.rejectedBy(want) {
				switch assertion {
				case assertExit:
					t.Errorf("depmag %s: exit status %d, want 0", strings.Join(inv.argv(), " "), got.exit)
				case assertStderr:
					t.Errorf("depmag %s: stderr is not empty:\n%s", strings.Join(inv.argv(), " "), got.stderr)
				case assertStdout:
					line, g, w := firstDifference(got.stdout, want)
					t.Errorf("depmag %s: stdout is not the recorded %s.stdout; first difference at line %d\n"+
						"printed:  %q\nrecorded: %q\nstdout in full:\n%s",
						strings.Join(inv.argv(), " "), inv.name, line, g, w, got.stdout)
				}
			}
			if after := wholeTree(t, fixture); after != before {
				t.Errorf("depmag %s changed the fixture's tree\nbefore:\n%safter:\n%s",
					strings.Join(inv.argv(), " "), before, after)
			}
		})
	}
}

// directOutputEnv makes this test binary stand in for depmag with one fault:
// before it calls run() with the process's standard streams, as main does, it
// writes directOutputLine straight to the stream the variable names, "stdout"
// or "stderr". That is the output a test calling run() with its own writers
// cannot see.
const (
	directOutputEnv  = "DEPMAG_TEST_DIRECT_OUTPUT"
	directOutputLine = "written straight to the process's own stream, outside run's writers"
)

// TestMain runs the package's tests, unless directOutputEnv says this process
// is the child TestDirectChildOutputReachesItsAssertion started.
func TestMain(m *testing.M) {
	if stream, ok := os.LookupEnv(directOutputEnv); ok {
		os.Exit(directOutputChild(stream))
	}
	os.Exit(m.Run())
}

func directOutputChild(stream string) int {
	switch stream {
	case "stdout":
		fmt.Fprintln(os.Stdout, directOutputLine)
	case "stderr":
		fmt.Fprintln(os.Stderr, directOutputLine)
	default:
		fmt.Fprintf(os.Stderr, "%s=%q names neither stdout nor stderr\n", directOutputEnv, stream)
		return exitError
	}
	return run(os.Args[1:], os.Stdout, os.Stderr)
}

// TestDirectChildOutputReachesItsAssertion checks the two things that
// separate reading a child process from handing run() two buffers, and no
// more: a line the program writes straight to its own standard output reaches
// the stdout comparison, and a line it writes straight to its own standard
// error reaches the empty-stderr check.
//
// The child is this test binary under directOutputEnv, run with A1's
// arguments in the fixture, through runChild and rejectedBy, the capture and
// the assertions TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput uses.
// Each case must be rejected by its own assertion and by no other, and the
// child's output must be exactly the recorded screen, with the producer read
// from this test binary and the tool tags and GOFIPS140 of its context
// inserted, and the one line, on the stream it was
// written to: so the line is what was rejected, and it was rejected where it
// should be.
func TestDirectChildOutputReachesItsAssertion(t *testing.T) {
	inheritNoGoflags(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	fixture := fixtureDir(t, "heuristiccues")
	env := heuristicCuesEnviron()
	inv := heuristicCuesInvocations[0]
	info, err := buildinfo.ReadFile(self)
	if err != nil {
		t.Fatalf("reading this test binary's build information: %v", err)
	}
	want := recordedStdout(t, inv, invokedGoVersion(t, env), restatedProducer(info), captureBuild(t))
	line := []byte(directOutputLine + "\n")

	for _, c := range []struct {
		stream         string
		rejectedBy     string
		stdout, stderr []byte
	}{
		{"stdout", assertStdout, slices.Concat(line, want), nil},
		{"stderr", assertStderr, want, line},
	} {
		t.Run(c.stream, func(t *testing.T) {
			got := runChild(t, self, fixture, append(slices.Clone(env), directOutputEnv+"="+c.stream), inv.argv()...)
			if rejected := got.rejectedBy(want); !slices.Equal(rejected, []string{c.rejectedBy}) {
				t.Errorf("a line written straight to the child's %s is rejected by %q; want by %q alone",
					c.stream, rejected, c.rejectedBy)
			}
			if got.exit != 0 || !bytes.Equal(got.stdout, c.stdout) || !bytes.Equal(got.stderr, c.stderr) {
				t.Errorf("the child's output is not the recorded screen and the one line on its %s: "+
					"exit %d\nstdout:\n%s\nstderr:\n%s", c.stream, got.exit, got.stdout, got.stderr)
			}
		})
	}
}

// heuristicCuesEnviron is this process's environment without GOFLAGS, GOOS,
// GOARCH and CGO_ENABLED. GOENV and GOWORK stay as the caller set them. A
// child given it takes its context from its flags and from the Go command's
// defaults.
func heuristicCuesEnviron() []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains([]string{"GOFLAGS", "GOOS", "GOARCH", "CGO_ENABLED"}, name) {
			env = append(env, kv)
		}
	}
	return env
}

// invokedGoVersion is the version of the Go command a collection run under
// env invokes: `go env GOVERSION` under GOTOOLCHAIN=local, as the who
// baseline's test reads it.
func invokedGoVersion(t *testing.T, env []string) string {
	t.Helper()
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(slices.Clone(env), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	version := strings.TrimSpace(string(out))
	if err != nil || version == "" {
		t.Fatalf("go env GOVERSION = %q, %v", version, err)
	}
	return version
}

// buildDepmag builds this package's program for the host the test is running
// on, offline and with the local toolchain, and returns the binary. The
// directory is the calling test's, so one build serves every invocation of
// that test.
func buildDepmag(t *testing.T, env []string) string {
	t.Helper()
	pkg, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "depmag")
	// No VCS stamp: the child's producer is then `(devel)` with no revision on
	// every commit, which the test reads from the child rather than assumes,
	// and the build cannot fail on reading the repository's VCS state.
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".")
	cmd.Dir = pkg
	cmd.Env = append(append(slices.Clone(env), gotool.Offline...),
		"GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "PWD="+pkg)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building depmag: %v\n%s", err, out)
	}
	return bin
}

// recordedStdout is testdata/heuristiccues/<name>.stdout with its one
// placeholder replaced by the invoked toolchain's version and ADR-0010's
// producer p inserted, below the title of a screen or after the
// `"schema_version": 1,` of a document, and in a document ADR-0011's empty
// target_locations after its target (insertTargetLocations) and ADR-0016's
// empty ownerless_origins and retained_origins (insertOrigins), and in either
// ADR-0018's tool tags and GOFIPS140 of the build b (insertToolTags).
// A file that does not hold the placeholder exactly once, or that an insertion
// refuses, is itself a failure. Nothing else is changed.
func recordedStdout(t *testing.T, inv heuristicCuesInvocation, version string, p producerValues, b recordedBuild) []byte {
	t.Helper()
	file := filepath.Join("testdata", "heuristiccues", inv.name+".stdout")
	blob, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(blob, []byte(versionPlaceholder)); n != 1 {
		t.Fatalf("%s holds the placeholder %d times; a recorded stdout holds it exactly once", file, n)
	}
	expected := string(bytes.Replace(blob, []byte(versionPlaceholder), []byte(version), 1))
	expected = mustInsertProducer(t, file, expected, isDocumentRun(inv.args), p)
	if isDocumentRun(inv.args) {
		expected = mustInsertOrigins(t, file, mustInsertTargetLocations(t, file, expected), recordedOrigins{})
	}
	return []byte(mustInsertToolTags(t, file, expected, isDocumentRun(inv.args), b))
}

// childResult is what one finished child process left: its exit status and
// everything it wrote to its own standard output and standard error.
type childResult struct {
	exit           int
	stdout, stderr []byte
}

// runChild runs bin to completion in dir as a child process, under env, and
// returns what the process itself did. Each of its two standard streams is a
// pipe of its own, read to the end before the result is returned.
func runChild(t *testing.T, bin, dir string, env []string, args ...string) childResult {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	// os/exec fills PWD in from Dir only when Env is nil; a shell that had
	// changed into dir would have set it.
	cmd.Env = append(slices.Clone(env), "PWD="+dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("running %s %q: %v", filepath.Base(bin), args, err)
		}
	}
	return childResult{cmd.ProcessState.ExitCode(), stdout.Bytes(), stderr.Bytes()}
}

// The assertions every planned invocation must pass, as rejectedBy names them.
const (
	assertExit   = "exit status"
	assertStderr = "stderr"
	assertStdout = "stdout"
)

// rejectedBy names each assertion that rejects r: the exit status is 0,
// standard error is empty, and standard output equals want byte for byte.
func (r childResult) rejectedBy(want []byte) []string {
	var rejected []string
	if r.exit != 0 {
		rejected = append(rejected, assertExit)
	}
	if len(r.stderr) != 0 {
		rejected = append(rejected, assertStderr)
	}
	if !bytes.Equal(r.stdout, want) {
		rejected = append(rejected, assertStdout)
	}
	return rejected
}

// firstDifference is the 1-based number of the first line at which got and
// want differ, with that line of each; a line one of them lacks is empty.
func firstDifference(got, want []byte) (line int, g, w string) {
	gl, wl := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	for i := 0; i < max(len(gl), len(wl)); i++ {
		g, w = "", ""
		if i < len(gl) {
			g = gl[i]
		}
		if i < len(wl) {
			w = wl[i]
		}
		if g != w || i >= len(gl) || i >= len(wl) {
			return i + 1, g, w
		}
	}
	return 0, "", ""
}

// wholeTree lists every entry under root in walk order: its type and
// permission bits, its path, and for a regular file the SHA-256 of its bytes.
// Taken before and after a run, it shows a file written, removed or changed
// and a directory or link added or removed.
func wholeTree(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s %s", info.Mode(), filepath.ToSlash(rel))
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " %x", sha256.Sum256(data))
		}
		b.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatalf("reading the fixture's tree: %v", err)
	}
	return b.String()
}
