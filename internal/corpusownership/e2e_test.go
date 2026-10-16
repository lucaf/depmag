package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// The test binary acts as docker when this variable names a plan: a JSON
// map from a run's patterns to the document file to print. Every argv it
// receives is appended to the log beside the plan.
const fakeDockerEnv = "CORPUSOWNERSHIP_FAKE_DOCKER_PLAN"

func fakeDocker() int {
	plan := os.Getenv(fakeDockerEnv)
	args := os.Args[1:]
	log, err := os.OpenFile(plan+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 125
	}
	b, _ := json.Marshal(args)
	fmt.Fprintf(log, "%s\n", b)
	log.Close()
	if len(args) > 0 && args[0] == "image" {
		fmt.Println("[{}]")
		return 0
	}
	var files map[string]string
	pb, err := os.ReadFile(plan)
	if err != nil || json.Unmarshal(pb, &files) != nil {
		return 125
	}
	run := parseDockerRun(append([]string{"docker"}, args...))
	doc, err := os.ReadFile(files[strings.Join(run.patterns, " ")])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake docker: no document for", run.patterns)
		return 2
	}
	os.Stdout.Write(doc)
	return 0
}

func runCmd(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %q: %v\n%s", name, args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func gitCommitAll(t *testing.T, dir string) string {
	t.Helper()
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GIT_") {
			env = append(env, e)
		}
	}
	g := func(args ...string) string {
		return runCmd(t, dir, env, "git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.invalid",
			"-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "-c", "init.defaultBranch=main"}, args...)...)
	}
	g("init", "-q")
	g("add", "-A")
	g("commit", "-q", "-m", "fixture")
	return g("rev-parse", "HEAD")
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestBuiltRunnerEndToEnd builds the runner and drives every stage through
// the binary: collection, aggregate, admission, comparison by the real
// scopecheck, and the final archive identified by its SHA-256.
func TestBuiltRunnerEndToEnd(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	root, _ := filepath.Abs("../..")
	gr := gotool.NewRunner(root, false)
	work := t.TempDir()
	bin := filepath.Join(work, "bin")
	runner := filepath.Join(bin, "corpusownership")
	runCmd(t, root, gr.Environ, gr.Bin, "build", "-o", runner, "./internal/corpusownership")

	// The tools, built from a committed tree so their build identity names
	// a commit: depmag for the container platform, scopecheck from its real
	// source for this host.
	tools := filepath.Join(work, "tools")
	copyFile(t, filepath.Join(root, "internal/scopecheck/scopecheck.go"), filepath.Join(tools, "internal/scopecheck/scopecheck.go"))
	copyFile(t, filepath.Join(root, "internal/scopecheck/compare.go"), filepath.Join(tools, "internal/scopecheck/compare.go"))
	if err := os.MkdirAll(filepath.Join(tools, "cmd/depmag"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(tools, "go.mod"), []byte("module github.com/lucaf/depmag\n\ngo 1.26.3\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tools, "cmd/depmag/main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	commit := gitCommitAll(t, tools)
	depmag, scopecheck := filepath.Join(bin, "depmag"), filepath.Join(bin, "scopecheck")
	runCmd(t, tools, append(gr.Environ, "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0"), gr.Bin, "build", "-o", depmag, "./cmd/depmag")
	runCmd(t, tools, gr.Environ, gr.Bin, "build", "-o", scopecheck, "./internal/scopecheck")

	// A pinned, clean checkout and a manifest registering what the real
	// scoping documents carry.
	checkouts := filepath.Join(work, "checkouts")
	_ = os.MkdirAll(filepath.Join(checkouts, "scoping"), 0o755)
	_ = os.WriteFile(filepath.Join(checkouts, "scoping", "README"), []byte("fixture\n"), 0o644)
	pin := gitCommitAll(t, filepath.Join(checkouts, "scoping"))
	m := scopingManifest(t)
	m.Repositories[0].Pin = pin
	mb, _ := json.Marshal(m)
	manifest := filepath.Join(work, "manifest.json")
	_ = os.WriteFile(manifest, mb, 0o644)

	plan := map[string]string{}
	for p, b := range realDocs(t) {
		f := filepath.Join(work, "doc"+strings.NewReplacer("/", "_", ".", "_").Replace(p)+".json")
		_ = os.WriteFile(f, b, 0o644)
		plan[p] = f
	}
	planFile := filepath.Join(work, "plan.json")
	pb, _ := json.Marshal(plan)
	_ = os.WriteFile(planFile, pb, 0o644)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(work, "store")
	env := append(os.Environ(), fakeDockerEnv+"="+planFile)
	common := []string{"-store", store, "-manifest", manifest}
	docker := []string{"-checkouts", checkouts, "-cache", filepath.Join(work, "cache"), "-depmag", depmag,
		"-tools-commit", commit, "-docker", self}
	stage := func(want int, args ...string) string {
		cmd := exec.Command(runner, args...)
		cmd.Env = env
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		err := cmd.Run()
		code := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != want {
			t.Fatalf("%q exited %d, want %d\nstdout:\n%s\nstderr:\n%s", args, code, want, out.String(), errb.String())
		}
		return out.String()
	}

	out := stage(0, append(append([]string{"collect"}, common...), docker...)...)
	if strings.Count(out, "\tdocument\tok") != 2 {
		t.Fatalf("collect:\n%s", out)
	}
	stage(0, append(append([]string{"aggregate"}, common...), docker...)...)
	out = stage(0, append([]string{"admit", "-tools-commit", commit}, common...)...)
	if strings.Count(out, "\teligible") != 2 {
		t.Fatalf("admit:\n%s", out)
	}
	out = stage(0, append([]string{"compare", "-tools-commit", commit, "-scopecheck", scopecheck}, common...)...)
	if !strings.Contains(out, "scoping-01\tchanged\t") || !strings.Contains(out, "scoping-02\tunchanged\t") {
		t.Fatalf("compare:\n%s", out)
	}
	// A rerun without a reason is refused by the binary as well.
	stage(2, append(append([]string{"collect", "-targets", "scoping-01"}, common...), docker...)...)
	// A depmag of another commit is refused before anything runs.
	other := append([]string{"collect"}, common...)
	other = append(other, "-checkouts", checkouts, "-cache", filepath.Join(work, "cache"), "-depmag", depmag,
		"-tools-commit", strings.Repeat("f", 40), "-docker", self, "-reason", "probe the tool check")
	stage(2, other...)

	archive := filepath.Join(work, "evidence.tar.gz")
	out = stage(0, "pack", "-store", store, "-out", archive)
	sum, err := fileSHA256(archive)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, sum+"  ") {
		t.Fatalf("pack printed %q; the archive's SHA-256 is %s", out, sum)
	}
	stage(2, "pack", "-store", store, "-out", archive)

	// The runner's own bytes are archived with each session.
	rsum, _ := fileSHA256(runner)
	sessions, _ := filepath.Glob(filepath.Join(store, "sessions", "*", "runner.bin"))
	if len(sessions) == 0 {
		t.Fatal("no session archived the runner")
	}
	for _, s := range sessions {
		if got, _ := fileSHA256(s); got != rsum {
			t.Fatalf("%s is not the runner's bytes", s)
		}
	}
	// Every container run was offline, read-only on source, and asked for
	// --tests=exclude before its patterns.
	log, _ := os.ReadFile(planFile + ".log")
	runs := 0
	for _, l := range strings.Split(strings.TrimSpace(string(log)), "\n") {
		var args []string
		if err := json.Unmarshal([]byte(l), &args); err != nil {
			t.Fatal(err)
		}
		if args[0] != "run" {
			continue
		}
		runs++
		a := strings.Join(args, " ")
		for _, want := range []string{"--network none", "-e GOPROXY=off", "/src/scoping:ro", "/opt/depmag/depmag:ro",
			"/opt/depmag/depmag surface --json --tests=exclude ./"} {
			if !strings.Contains(a, want) {
				t.Fatalf("run lacks %q: %s", want, a)
			}
		}
	}
	if runs != 3 {
		t.Fatalf("%d container runs, want 3", runs)
	}
}
