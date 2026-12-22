package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// producerChildEnv is the producer tests' child environment: ADR-0010 item
// 5's three groups of settings, the suite's offline contract, GOWORK=off,
// and no global or system git configuration file, appended last so that each
// wins over an inherited value of the same key (os/exec keeps the last of
// duplicate keys). Before they are appended, an inherited GIT_DIR,
// GIT_WORK_TREE and GIT_INDEX_FILE are removed from base, a test-isolation
// step item 5 does not state, as internal/docs's gitCommand removes the same
// three: an inherited GIT_DIR or GIT_WORK_TREE would otherwise send
// `git init`, `git status` and the probe to the repository they name. Other
// git location variables, such as GIT_COMMON_DIR, are not removed. Every git
// command, build and run of these tests gets this environment.
func producerChildEnv(base []string) []string {
	var env []string
	for _, kv := range base {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, gotool.Offline...)
	return append(env, "GOWORK=off", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
}

// producerRuns are items 5's and 7's six runs of the built child in
// edgeremoval: surface, impact of corp.example/a and who --module of
// corp.example/c, each with and without --json, flags before the target.
var producerRuns = [][]string{
	{"surface", "--goos=linux", "--goarch=amd64", "--cgo=0", "./cmd/app"},
	{"surface", "--json", "--goos=linux", "--goarch=amd64", "--cgo=0", "./cmd/app"},
	{"impact", "--goos=linux", "--goarch=amd64", "--cgo=0", "./cmd/app", "corp.example/a"},
	{"impact", "--json", "--goos=linux", "--goarch=amd64", "--cgo=0", "./cmd/app", "corp.example/a"},
	{"who", "--module", "--goos=linux", "--goarch=amd64", "--cgo=0", "./cmd/app", "corp.example/c"},
	{"who", "--json", "--module", "--goos=linux", "--goarch=amd64", "--cgo=0", "./cmd/app", "corp.example/c"},
}

// checkoutRoot is the root of the checkout this test runs in: the module
// root, two directories above this package.
func checkoutRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("%s is not the module root: %v", root, err)
	}
	return root
}

// gitIn runs git in dir under env and returns its standard output, failing
// the test, with what git said, where git fails.
func gitIn(t *testing.T, dir string, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(slices.Clone(env), "PWD="+dir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s in %s: %v\n%s", strings.Join(args, " "), dir, err, stderr.String())
	}
	return string(out)
}

// documentProducerOf decodes a document's producer member, failing where the
// document has none.
func documentProducerOf(t *testing.T, doc []byte) producerValues {
	t.Helper()
	var d struct {
		Producer *struct {
			Version  *string `json:"version"`
			Revision *string `json:"revision"`
			Modified *bool   `json:"modified"`
		} `json:"producer"`
	}
	if err := json.Unmarshal(doc, &d); err != nil {
		t.Fatalf("decoding a document: %v\n%s", err, doc)
	}
	if d.Producer == nil {
		t.Fatalf("the document has no producer:\n%s", doc)
	}
	return producerValues{d.Producer.Version, d.Producer.Revision, d.Producer.Modified}
}

// workTreeTop reports, as an error, why dir is not the top of a git work
// tree, or nil when it is. It asks `git rev-parse --show-toplevel` in dir,
// under env, and compares the directory git names with dir by filesystem
// identity (os.SameFile), not by spelling: on a case-insensitive filesystem
// a checkout reached by another case of its path is the same directory,
// and so is one reached through a symbolic link. The error states what was
// observed, git's own words included, and no cause beyond them.
func workTreeTop(dir string, env []string) error {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir, cmd.Env = dir, append(slices.Clone(env), "PWD="+dir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git rev-parse --show-toplevel in %s failed (%v): %s",
			dir, err, strings.TrimSpace(stderr.String()))
	}
	top := strings.TrimSuffix(string(out), "\n")
	topInfo, err := os.Stat(top)
	if err != nil {
		return fmt.Errorf("git names %q as the work tree's top, which cannot be read: %v", top, err)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("%s cannot be read: %v", dir, err)
	}
	if !os.SameFile(topInfo, dirInfo) {
		return fmt.Errorf("git names %q as the work tree's top, which is not the directory %s", top, dir)
	}
	return nil
}

func sameMember[T comparable](a, b *T) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// TestBuiltProgramReportsItsOwnBuild is ADR-0010's item 5: a program built
// from a clone of this checkout with VCS state recorded reports that build
// information, on its document and its screen.
//
// The clone holds the checkout's committed HEAD and gains one untracked
// file, so the child is built from that commit and records its tree as
// modified. -buildvcs=true on the command line overrides an inherited
// GOFLAGS=-buildvcs=false, so the child cannot be a `(devel)` build without
// VCS state. Without git on PATH, or where the checkout is not itself the
// top of a git work tree (outside any repository, or a directory nested in
// another repository's work tree), the test fails and names the missing
// prerequisite (ADR-0010 OC11); it is not skipped. If the untracked file is
// not listed by `git status --porcelain`, it fails at that precondition.
func TestBuiltProgramReportsItsOwnBuild(t *testing.T) {
	inheritNoGoflags(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatalf("missing prerequisite: git on PATH, which this test needs to clone the checkout: %v", err)
	}
	root := checkoutRoot(t)
	env := producerChildEnv(os.Environ())
	if err := workTreeTop(root, env); err != nil {
		t.Fatalf("missing prerequisite: the checkout %s as the top of a git work tree: %v", root, err)
	}

	clone := filepath.Join(t.TempDir(), "clone")
	gitIn(t, root, env, "clone", "--quiet", "--no-hardlinks", root, clone)
	const untracked = "untracked-by-test.txt"
	if err := os.WriteFile(filepath.Join(clone, untracked), []byte("untracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	status := gitIn(t, clone, env, "status", "--porcelain")
	if !slices.Contains(strings.Split(status, "\n"), "?? "+untracked) {
		t.Fatalf("precondition: %s is not visible as untracked in the clone; git status --porcelain:\n%s",
			untracked, status)
	}
	head := strings.TrimSpace(gitIn(t, clone, env, "rev-parse", "HEAD"))

	bin := filepath.Join(t.TempDir(), "depmag")
	build := exec.Command("go", "build", "-buildvcs=true", "-o", bin, "./cmd/depmag")
	build.Dir = clone
	// The host's GOOS and GOARCH, as buildDepmag sets them, so the child runs
	// here whatever the inherited environment targets.
	build.Env = append(slices.Clone(env), "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "PWD="+clone)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the clone's depmag: %v\n%s", err, out)
	}
	info, err := buildinfo.ReadFile(bin)
	if err != nil {
		t.Fatalf("reading the child's build information: %v", err)
	}
	settings := map[string]string{}
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	if settings["vcs.revision"] != head || settings["vcs.modified"] != "true" {
		t.Fatalf("the child recorded vcs.revision %q and vcs.modified %q; want the clone's HEAD %s and true",
			settings["vcs.revision"], settings["vcs.modified"], head)
	}
	want := restatedProducer(info)
	if want.version == nil || !strings.HasSuffix(*want.version, "+dirty") ||
		want.revision == nil || *want.revision != head || want.modified == nil || !*want.modified {
		t.Fatalf("the child's build information maps to %s; want a +dirty version, revision %s, modified",
			want.screenLine(), head)
	}
	line := "  produced by DepMag " + *want.version + ", revision " + head + ", modified"

	fixture := filepath.Join(clone, "internal", "collect", "testdata", "edgeremoval")
	runEnv := producerChildEnv(heuristicCuesEnviron())
	for _, args := range producerRuns {
		got := runChild(t, bin, fixture, runEnv, args...)
		if got.exit != 0 || len(got.stderr) != 0 {
			t.Errorf("depmag %s: exit %d, stderr:\n%s", strings.Join(args, " "), got.exit, got.stderr)
			continue
		}
		if isDocumentRun(args) {
			p := documentProducerOf(t, got.stdout)
			if !sameMember(p.version, want.version) || !sameMember(p.revision, want.revision) ||
				!sameMember(p.modified, want.modified) {
				t.Errorf("depmag %s: the document's producer is %s, not the child's build, %s",
					strings.Join(args, " "), p.documentBlock(), want.documentBlock())
			}
			continue
		}
		if lines := strings.SplitN(string(got.stdout), "\n", 3); len(lines) < 3 || lines[1] != line {
			t.Errorf("depmag %s: the line below the title is not %q:\n%s", strings.Join(args, " "), line, got.stdout)
		}
	}
}

// TestReplacedBuildReportsNoProducerVersion is ADR-0010's item 7: DepMag
// built as a replaced module of another module's build reports no version,
// not the version that build requires, on its documents and its screens.
//
// The other module requires github.com/lucaf/depmag v0.1.0 and replaces it
// with this checkout, its path written as a quoted go.mod string; its go line
// is the checkout's own. The build needs no git and no network.
func TestReplacedBuildReportsNoProducerVersion(t *testing.T) {
	inheritNoGoflags(t)
	root := checkoutRoot(t)
	modBytes, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	var goLine string
	for _, l := range strings.Split(string(modBytes), "\n") {
		if strings.HasPrefix(l, "go ") {
			goLine = strings.TrimSpace(l)
			break
		}
	}
	if goLine == "" {
		t.Fatalf("the checkout's go.mod has no go line:\n%s", modBytes)
	}
	user := t.TempDir()
	gomod := "module example.com/user\n\n" + goLine + "\n\nrequire github.com/lucaf/depmag v0.1.0\n\n" +
		"replace github.com/lucaf/depmag => " + strconv.Quote(root) + "\n"
	if err := os.WriteFile(filepath.Join(user, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}
	env := producerChildEnv(os.Environ())
	bin := filepath.Join(t.TempDir(), "depmag")
	build := exec.Command("go", "build", "-o", bin, "github.com/lucaf/depmag/cmd/depmag")
	build.Dir = user
	build.Env = append(slices.Clone(env), "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH, "PWD="+user)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building depmag as a replaced module:\n%s\n%v\n%s", gomod, err, out)
	}
	info, err := buildinfo.ReadFile(bin)
	if err != nil {
		t.Fatalf("reading the child's build information: %v", err)
	}
	if info.Main.Version != "v0.1.0" || info.Main.Replace == nil {
		t.Fatalf("the child records Main.Version %q and Main.Replace %v; want v0.1.0 and a replacement, "+
			"or this is not the replaced build the test names", info.Main.Version, info.Main.Replace)
	}

	const opening = "{\n  \"schema_version\": 1,\n  \"producer\": {\n    \"version\": null,\n" +
		"    \"revision\": null,\n    \"modified\": null\n  },\n"
	const line = "  produced by DepMag (version not reported)"
	fixture := fixtureDir(t, "edgeremoval")
	runEnv := producerChildEnv(heuristicCuesEnviron())
	for _, args := range producerRuns {
		got := runChild(t, bin, fixture, runEnv, args...)
		if got.exit != 0 || len(got.stderr) != 0 {
			t.Errorf("depmag %s: exit %d, stderr:\n%s", strings.Join(args, " "), got.exit, got.stderr)
			continue
		}
		if isDocumentRun(args) {
			if !bytes.HasPrefix(got.stdout, []byte(opening)) {
				t.Errorf("depmag %s: the document does not open with the null producer:\n%s",
					strings.Join(args, " "), got.stdout)
			}
			continue
		}
		if lines := strings.SplitN(string(got.stdout), "\n", 3); len(lines) < 3 || lines[1] != line {
			t.Errorf("depmag %s: the line below the title is not %q:\n%s", strings.Join(args, " "), line, got.stdout)
		}
	}
}

// TestWorkTreeTopComparesDirectoriesNotSpellings is the regression check for
// item 5's prerequisite probe, which once compared the two paths as strings
// and so refused a checkout reached by another case of its path on a
// case-insensitive filesystem. The probe accepts the top of a work tree
// however it is spelled or reached, and refuses a directory nested in a work
// tree without being its top, and one outside any work tree. On a
// case-sensitive filesystem the other case of the path names no directory,
// so that one case has nothing to check there and is skipped; every other
// case runs everywhere.
func TestWorkTreeTopComparesDirectoriesNotSpellings(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatalf("missing prerequisite: git on PATH: %v", err)
	}
	env := producerChildEnv(os.Environ())
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	top := filepath.Join(parent, "CaseTop")
	nested := filepath.Join(top, "nested")
	outside := filepath.Join(parent, "outside")
	for _, d := range []string{nested, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, top, env, "init", "--quiet")
	link := filepath.Join(parent, "link")
	if err := os.Symlink(top, link); err != nil {
		t.Fatal(err)
	}

	t.Run("the top itself", func(t *testing.T) {
		if err := workTreeTop(top, env); err != nil {
			t.Errorf("refused: %v", err)
		}
	})
	t.Run("the top through a symbolic link", func(t *testing.T) {
		if err := workTreeTop(link, env); err != nil {
			t.Errorf("refused: %v", err)
		}
	})
	t.Run("the top in another case", func(t *testing.T) {
		variant := filepath.Join(parent, "casetop")
		if _, err := os.Stat(variant); errors.Is(err, fs.ErrNotExist) {
			t.Skipf("case-sensitive filesystem: %s names no directory, so there is no other spelling to accept", variant)
		} else if err != nil {
			t.Fatal(err)
		}
		if err := workTreeTop(variant, env); err != nil {
			t.Errorf("refused the top reached as %s: %v", variant, err)
		}
	})
	t.Run("a directory nested in the work tree", func(t *testing.T) {
		if err := workTreeTop(nested, env); err == nil {
			t.Errorf("accepted %s, which is inside the work tree at %s, not its top", nested, top)
		}
	})
	t.Run("a directory outside the work tree", func(t *testing.T) {
		if err := workTreeTop(outside, env); err == nil {
			t.Errorf("accepted %s, which is not the top of any work tree here", outside)
		}
	})
}

// TestProducerGitSetupIgnoresInheritedRedirection checks the removal of
// GIT_DIR, GIT_WORK_TREE and GIT_INDEX_FILE from the producer tests' child
// environment. With the three inherited, all pointing at an owned decoy
// repository, the child environment carries none of them; the work-tree
// probe's regression check passes, its one `git init` making its own
// repository rather than reinitialising the decoy, with its top, symbolic
// link, other-case, nested and outside cases as that test runs them (the
// other case skipped where that spelling names no directory); and the decoy,
// every file and directory of it, is as it was. The decoy lacks its
// refs/tags directory, which reinitialising a repository restores, with or
// without git's templates, and its hooks directory, which the default
// templates restore.
func TestProducerGitSetupIgnoresInheritedRedirection(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatalf("missing prerequisite: git on PATH: %v", err)
	}
	decoy, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, decoy, producerChildEnv(os.Environ()), "init", "--quiet")
	for _, d := range []string{"hooks", filepath.Join("refs", "tags")} {
		if err := os.RemoveAll(filepath.Join(decoy, ".git", d)); err != nil {
			t.Fatal(err)
		}
	}
	before := wholeTree(t, decoy)

	t.Setenv("GIT_DIR", filepath.Join(decoy, ".git"))
	t.Setenv("GIT_WORK_TREE", decoy)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(decoy, ".git", "index"))
	for _, kv := range producerChildEnv(os.Environ()) {
		switch strings.SplitN(kv, "=", 2)[0] {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE":
			t.Errorf("the child environment carries the inherited %s", kv)
		}
	}
	TestWorkTreeTopComparesDirectoriesNotSpellings(t)

	if after := wholeTree(t, decoy); after != before {
		t.Errorf("the decoy repository changed\nbefore:\n%safter:\n%s", before, after)
	}
}
