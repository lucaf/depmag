package collect

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

// DEFECTS.md D53: in workspace mode the Go command adds a missing checksum to
// the workspace's checksum file under -mod=readonly, so an ordinary analysis,
// with no inherited -mod, created or rewrote go.work.sum. Each test here
// writes its workspace into its own temporary directory, reads the module and
// workspace files' bytes, or their absence, before the first Collect, and reads
// them again from disk after it. example.com/x comes from a module cache of
// the test's own, filled from a file-system proxy the test writes.

// sumWorkspace writes under root a workspace whose work file, named work,
// uses ./app, whose module requires example.com/x and whose cmd/app imports
// example.com/x/p and has a test. appSum and workSum are app/go.sum and the
// workspace's checksum file, work with ".sum" appended; absentFile writes
// neither.
func sumWorkspace(t *testing.T, root, work, appSum, workSum string) {
	t.Helper()
	files := map[string]string{
		work:                       "go 1.24\n\nuse ./app\n",
		"app/go.mod":               "module example.com/app\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"app/cmd/app/main.go":      "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
		"app/cmd/app/main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestApp(t *testing.T) {}\n",
	}
	if appSum != absentFile {
		files["app/go.sum"] = appSum
	}
	if workSum != absentFile {
		files[work+".sum"] = workSum
	}
	writeFiles(t, root, files)
}

// sumLines are the go.sum lines of example.com/x: the module's content
// checksum and its go.mod checksum.
func sumLines(s proxySums) (content, gomod string) {
	return "example.com/x v1.0.0 " + s.Sum + "\n", "example.com/x v1.0.0/go.mod " + s.GoModSum + "\n"
}

// unrelatedSum is a checksum line for a module nothing here requires.
const unrelatedSum = "example.com/other v1.2.3/go.mod h1:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=\n"

// workspaceFiles are the files a workspace analysis here could write.
func workspaceFiles(work string) []string {
	return []string{work, work + ".sum", "go.work", "go.work.sum", "app/go.mod", "app/go.sum"}
}

// protectionFiles records every file createTemp makes while the test runs.
func protectionFiles(t *testing.T) *[]string {
	t.Helper()
	var made []string
	t.Cleanup(func() { createTemp = os.CreateTemp })
	createTemp = func(dir, pattern string) (*os.File, error) {
		f, err := os.CreateTemp(dir, pattern)
		if err == nil {
			made = append(made, f.Name())
		}
		return f, err
	}
	return &made
}

// removed fails the test for each protection file still on disk, and for
// none made at all.
func removed(t *testing.T, made []string, want int) {
	t.Helper()
	if len(made) != want {
		t.Errorf("%d protection files made, want %d, one per Collect: %v", len(made), want, made)
	}
	for _, f := range made {
		if _, err := os.Stat(f); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("protection file left behind (%v)", err)
		}
	}
}

// wantSumRefusal fails the test unless err is the refusal of a checksum
// update to sum, with no result, and names nothing of the protection itself.
func wantSumRefusal(t *testing.T, res *Result, err error, sum string) {
	t.Helper()
	if res != nil || !errors.Is(err, ErrWorkspaceSumUpdate) {
		t.Fatalf("result %v, error = %v; want the workspace checksum update refused", res != nil, err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "checksums to "+sum+",") {
		t.Errorf("error = %q, want it to name %s", msg, sum)
	}
	for _, leak := range []string{"depmag-sum-", "overlay", os.TempDir()} {
		if strings.Contains(msg, leak) {
			t.Errorf("error = %q, want it free of %q", msg, leak)
		}
	}
	if !strings.Contains(msg, "--allow-download fetches modules, and does not permit this write") {
		t.Errorf("error = %q, want it to say --allow-download does not permit the write", msg)
	}
}

// The writes. Without the protection, each subject exits with a result and
// the workspace's checksum file created (where it was absent) or rewritten
// (where it lacked the line), from every route the collection loads by: each
// test policy, --tests=only's two loads, the workspace root, a work file named
// by GOWORK, whose checksum file is named after it, and a path with a space.
func TestAWorkspaceChecksumUpdateIsRefusedBeforeItIsWritten(t *testing.T) {
	proxy := fileProxy(t)
	_, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	for _, tc := range []struct {
		name, work, workSum, tests, dir, pattern string
		gowork, sub                              bool
	}{
		{name: "absent", workSum: absentFile},
		{name: "absent, tests=include", workSum: absentFile, tests: "include"},
		{name: "absent, tests=only", workSum: absentFile, tests: "only"},
		{name: "incomplete", workSum: unrelatedSum},
		{name: "incomplete, tests=only", workSum: unrelatedSum, tests: "only"},
		{name: "from the workspace root", workSum: absentFile, dir: ".", pattern: "./app/cmd/app"},
		{name: "named by GOWORK", work: "w.work", workSum: absentFile, gowork: true},
		{name: "named by GOWORK, incomplete", work: "w.work", workSum: unrelatedSum, gowork: true},
		{name: "a path with a space", workSum: absentFile, sub: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work, dir, pattern := or(tc.work, "go.work"), or(tc.dir, "app"), or(tc.pattern, "./cmd/app")
			root := canonical(t, t.TempDir())
			if tc.sub {
				root = filepath.Join(root, "with space")
			}
			sumWorkspace(t, root, work, gomod, tc.workSum)
			t.Setenv("GOWORK", "")
			if tc.gowork {
				t.Setenv("GOWORK", filepath.Join(root, work))
			}
			made := protectionFiles(t)
			files := workspaceFiles(work)

			before := moduleFiles(t, root, files...)
			res, err := Collect(Options{Dir: filepath.Join(root, dir), Patterns: []string{pattern},
				Flags: buildctx.Flags{Tests: tc.tests}})
			unchanged(t, "subject", before, moduleFiles(t, root, files...))
			wantSumRefusal(t, res, err, work+".sum")
			removed(t, *made, 1)
		})
	}
}

// The workspaces needing no update are analysed as before, and the checksum
// file is read: with the content checksum only in go.work.sum the load
// succeeds, where a protection that hid the file would need the update and be
// refused, and a go.work.sum that is absent and needed by nothing stays absent.
// Each asserts the members and the packages loaded, by membership.
func TestAWorkspaceNeedingNoChecksumUpdateIsAnalysed(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	external := []string{"example.com/app/cmd/app", "example.com/x/p"}
	for _, tc := range []struct {
		name, appSum, workSum, tests string
		files                        map[string]string // replaces sumWorkspace's tree
		members, packages            []string
	}{
		{name: "checksums in go.sum, no go.work.sum", appSum: content + gomod, workSum: absentFile},
		{name: "the same, tests=include", appSum: content + gomod, workSum: absentFile, tests: "include"},
		{name: "the same, tests=only", appSum: content + gomod, workSum: absentFile, tests: "only"},
		{name: "content checksum in go.work.sum", appSum: gomod, workSum: content},
		{name: "content checksum in go.work.sum, tests=only", appSum: gomod, workSum: content, tests: "only"},
		{name: "no external module, no go.work.sum", files: map[string]string{
			"go.work":             "go 1.24\n\nuse ./app\n",
			"app/go.mod":          "module example.com/app\n\ngo 1.24\n",
			"app/cmd/app/main.go": "package main\n\nfunc main() {}\n",
		}, packages: []string{"example.com/app/cmd/app"}},
		{name: "two members and a replacement", files: map[string]string{
			"go.work":             "go 1.24\n\nuse (\n\t./app\n\t./sib\n)\n\nreplace example.com/dep => ./dep\n",
			"app/go.mod":          "module example.com/app\n\ngo 1.24\n\nrequire (\n\texample.com/x v1.0.0\n\texample.com/dep v0.0.0\n)\n",
			"app/go.sum":          content + gomod,
			"app/cmd/app/main.go": "package main\n\nimport (\n\t\"example.com/sib/s\"\n\t\"example.com/x/p\"\n)\n\nfunc main() { p.F(); s.S() }\n",
			"sib/go.mod":          "module example.com/sib\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n",
			"sib/s/s.go":          "package s\n\nimport \"example.com/dep/d\"\n\nfunc S() { d.D() }\n",
			"dep/go.mod":          "module example.com/dep\n\ngo 1.24\n",
			"dep/d/d.go":          "package d\n\nfunc D() {}\n",
		}, members: []string{"example.com/app", "example.com/sib"},
			packages: []string{"example.com/app/cmd/app", "example.com/dep/d", "example.com/sib/s", "example.com/x/p"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			if tc.files != nil {
				writeFiles(t, root, tc.files)
			} else {
				sumWorkspace(t, root, "go.work", tc.appSum, tc.workSum)
			}
			files := workspaceFiles("go.work")

			before := moduleFiles(t, root, files...)
			res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"},
				Flags: buildctx.Flags{Tests: tc.tests}})
			unchanged(t, "control", before, moduleFiles(t, root, files...))
			if err != nil {
				t.Fatalf("want a result: %v", err)
			}
			if want := pickList(tc.members, []string{"example.com/app"}); !slices.Equal(res.Context.Workspace, want) {
				t.Errorf("workspace members %v, want %v", res.Context.Workspace, want)
			}
			if res.Context.Overlay != nil || res.Context.Mode != buildctx.ModeReadonly {
				t.Errorf("context overlay %v mode %q, want no overlay and readonly", res.Context.Overlay, res.Context.Mode)
			}
			var got []string
			for _, p := range res.Packages {
				if p.Module != "" && !slices.Contains(got, p.Path) {
					got = append(got, p.Path)
				}
			}
			slices.Sort(got)
			want := pickList(tc.packages, external)
			if tc.tests != "" {
				want = append([]string{"example.com/app/cmd/app", "example.com/app/cmd/app.test"}, want[1:]...)
			}
			if !slices.Equal(got, want) {
				t.Errorf("non-standard packages %v, want %v", got, want)
			}
			if tc.files != nil && tc.members != nil {
				var dep *model.Module
				for i := range res.Modules {
					if res.Modules[i].Path == "example.com/dep" {
						dep = &res.Modules[i]
					}
				}
				if dep == nil || dep.Replace == nil || dep.Replace.RelDir != "dep" {
					t.Errorf("example.com/dep %+v, want replaced by ./dep", dep)
				}
			}
		})
	}
}

func pickList(preferred, fallback []string) []string {
	if preferred != nil {
		return preferred
	}
	return fallback
}

func or(preferred, fallback string) string {
	if preferred != "" {
		return preferred
	}
	return fallback
}

// The checksum file is still checked, and a failure that is not a checksum
// update is not reported as one: a go.work.sum holding a wrong checksum fails
// as a mismatch, and a missing package as a load error, each leaving the files
// as they were.
func TestAWorkspaceLoadFailureIsNotAChecksumRefusal(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	wrong := "example.com/x v1.0.0 h1:AAAAv0GbO0wzB6lzWD6VC9TWNe+iFXy3mVcXawxJRvg=\n"
	for _, tc := range []struct {
		name, appSum, workSum, main, want string
	}{
		{"a wrong checksum in go.work.sum", gomod, wrong, "", "checksum mismatch"},
		{"a missing package", content + gomod, absentFile,
			"package main\n\nimport \"example.com/app/nosuch\"\n\nfunc main() {}\n", "nosuch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			sumWorkspace(t, root, "go.work", tc.appSum, tc.workSum)
			if tc.main != "" {
				writeFiles(t, root, map[string]string{"app/cmd/app/main.go": tc.main})
			}
			files := workspaceFiles("go.work")
			before := moduleFiles(t, root, files...)
			res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"}})
			unchanged(t, "subject", before, moduleFiles(t, root, files...))
			if res != nil || err == nil || errors.Is(err, ErrWorkspaceSumUpdate) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("result %v, error = %v; want the Go command's failure naming %q", res != nil, err, tc.want)
			}
		})
	}
}

// --allow-download permits fetching source, not the write. Each subject
// starts from a module cache of its own that holds nothing, so neither the
// checksums taken above nor the other subject can have fetched for it. With
// the checksums in go.sum, example.com/x is fetched from the file-system proxy
// and analysed, and no file changes; with the content checksum missing, the
// update is refused as offline.
func TestAWorkspaceDownloadFetchesSourceAndWritesNoChecksumFile(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOFLAGS", "-modcacherw") // so the test can remove what it fetched
	t.Setenv("GOWORK", "")
	isolatedDownloads(t, proxy)
	for _, tc := range []struct {
		name, appSum string
		refused      bool
	}{
		{"checksums present", content + gomod, false},
		{"content checksum missing", gomod, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := t.TempDir()
			t.Setenv("GOMODCACHE", cache)
			zipPath := filepath.Join(cache, "cache", "download", "example.com", "x", "@v", "v1.0.0.zip")
			if _, err := os.Stat(zipPath); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("fixture broken: the module cache must start without example.com/x (%v)", err)
			}
			root := canonical(t, t.TempDir())
			sumWorkspace(t, root, "go.work", tc.appSum, absentFile)
			files := workspaceFiles("go.work")

			before := moduleFiles(t, root, files...)
			res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"},
				AllowDownload: true})
			unchanged(t, "--allow-download", before, moduleFiles(t, root, files...))
			if tc.refused {
				wantSumRefusal(t, res, err, "go.work.sum")
				return
			}
			if err != nil {
				t.Fatalf("with downloads permitted and go.sum complete, want a result: %v", err)
			}
			if _, err := os.Stat(zipPath); err != nil {
				t.Errorf("example.com/x was not fetched into the module cache: %v", err)
			}
			if !loaded(res)["example.com/x/p"] {
				t.Errorf("example.com/x/p not loaded: %v", loaded(res))
			}
		})
	}
}

// Where the protection file cannot be made, there is no analysis, and none
// without the protection: a workspace needing no update, analysed first as
// the control, is refused naming the protection, and so is one needing an
// update, which is left as it was. The failure is the real one of creating a
// file in a directory that does not exist, which the test owns; it is
// introduced after the workspaces and the control are prepared.
func TestAWorkspaceIsNotAnalysedWithoutItsChecksumProtection(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	complete, needing := canonical(t, t.TempDir()), canonical(t, t.TempDir())
	sumWorkspace(t, complete, "go.work", content+gomod, absentFile)
	sumWorkspace(t, needing, "go.work", gomod, absentFile)
	opt := func(root string) Options {
		return Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"}}
	}
	if _, err := Collect(opt(complete)); err != nil {
		t.Fatalf("control: with protection available want a result: %v", err)
	}

	missing := filepath.Join(t.TempDir(), "missing")
	t.Cleanup(func() { createTemp = os.CreateTemp })
	createTemp = func(_, pattern string) (*os.File, error) { return os.CreateTemp(missing, pattern) }
	files := workspaceFiles("go.work")
	for _, root := range []string{complete, needing} {
		before := moduleFiles(t, root, files...)
		res, err := Collect(opt(root))
		unchanged(t, "subject", before, moduleFiles(t, root, files...))
		if res != nil || err == nil {
			t.Errorf("result %v, error = %v; want no analysis without the protection", res != nil, err)
			continue
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "workspace checksum protection could not be prepared: no such file or directory;") ||
			!strings.Contains(msg, "cannot write go.work.sum") {
			t.Errorf("error = %q, want the protection named as what could not be prepared", msg)
		}
		if strings.Contains(msg, missing) || strings.Contains(msg, "depmag-sum-") {
			t.Errorf("error = %q, want it free of the temporary path", msg)
		}
	}
}

// The protection file goes where the Go command puts its own work directory,
// so the analysis needs no temporary directory the Go command does not. With
// TMPDIR naming a directory that does not exist, a workspace analysis
// succeeds exactly when the Go command's own `go env` does: under a GOTMPDIR
// it can use, both do; with none, the Go command fails first, which is its
// failure and not the protection's.
func TestAWorkspaceNeedsNoTemporaryDirectoryTheGoCommandLacks(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	root := canonical(t, t.TempDir())
	sumWorkspace(t, root, "go.work", content+gomod, absentFile)
	made := protectionFiles(t)
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))

	goEnv := exec.Command("go", "env", "-json")
	goEnv.Dir = filepath.Join(root, "app")
	out, goErr := goEnv.CombinedOutput()
	files := workspaceFiles("go.work")
	before := moduleFiles(t, root, files...)
	res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"}})
	unchanged(t, "subject", before, moduleFiles(t, root, files...))
	if goErr != nil {
		if res != nil || err == nil || !strings.HasPrefix(err.Error(), "go env -json:") {
			t.Errorf("go env fails here (%v: %s), result %v, error = %v; want the same failure first",
				goErr, out, res != nil, err)
		}
		if len(*made) != 0 {
			t.Errorf("protection files made before the Go command's failure: %v", *made)
		}
		return
	}
	if err != nil {
		t.Errorf("go env succeeds here, so the analysis must: %v", err)
	}
}

// The protection is made for every Collect, the two of --tests=only each
// making their own, in the directory the Go command puts its work directory
// in, GOTMPDIR or else the system's, and removed when the analysis succeeds;
// the refusals above check its removal when one fails.
func TestTheChecksumProtectionIsMadeWhereTheGoCommandWorksAndRemoved(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	root := canonical(t, t.TempDir())
	sumWorkspace(t, root, "go.work", content+gomod, absentFile)
	goEnv := exec.Command("go", "env", "GOTMPDIR")
	out, err := goEnv.Output()
	if err != nil {
		t.Fatalf("go env GOTMPDIR: %v", err)
	}
	dir := or(strings.TrimSpace(string(out)), os.TempDir())
	made := protectionFiles(t)
	if _, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"},
		Flags: buildctx.Flags{Tests: "only"}}); err != nil {
		t.Fatalf("want a result: %v", err)
	}
	removed(t, *made, 2)
	for _, f := range *made {
		if filepath.Dir(f) != filepath.Clean(dir) {
			t.Errorf("protection file made outside the Go command's temporary directory")
		}
	}
}

// embedWorkspace writes under root a workspace using ".", whose root package
// embeds pattern and is imported by cmd/app, with no module to download. A
// workSum other than absentFile is written as go.work.sum.
func embedWorkspace(t *testing.T, root, pattern, workSum string) {
	t.Helper()
	files := map[string]string{
		"go.work":         "go 1.24\n\nuse .\n",
		"go.mod":          "module example.com/root\n\ngo 1.24\n",
		"root.go":         "package root\n\nimport \"embed\"\n\n//go:embed " + pattern + "\nvar FS embed.FS\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/root\"\n\nfunc main() { _ = root.FS }\n",
	}
	if workSum != absentFile {
		files["go.work.sum"] = workSum
	}
	writeFiles(t, root, files)
}

// A package beside the work file whose //go:embed pattern matches the name
// of the checksum file (the semantic review of 57e8a9c). There, replacing an
// absent go.work.sum by itself made the Go command list it and the pattern
// fail on it, and the analysis was refused as matching no package; e20cf81
// analyses each of these, and so must the protection. The present file is
// analysed too, but it is no control for hiding the file always: hidden, the
// pattern still matches the other files and the analysis still succeeds.
// TestTheChecksumProtectionLeavesTheGoCommandsViewAsItIs's present case is
// the test that detects that.
func TestAWorkspaceWithAnEmbedBesideItsWorkFileIsAnalysed(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	for _, tc := range []struct{ name, pattern, workSum string }{
		{"embed *, no go.work.sum", "*", absentFile},
		{"embed go.*, no go.work.sum", "go.*", absentFile},
		{"embed *, go.work.sum present", "*", unrelatedSum},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			embedWorkspace(t, root, tc.pattern, tc.workSum)
			files := workspaceFiles("go.work")
			before := moduleFiles(t, root, files...)
			res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
			unchanged(t, "subject", before, moduleFiles(t, root, files...))
			if err != nil {
				t.Fatalf("want a result: %v", err)
			}
			var got []string
			for _, p := range res.Packages {
				if p.Module != "" {
					got = append(got, p.Path)
				}
			}
			slices.Sort(got)
			if want := []string{"example.com/root", "example.com/root/cmd/app"}; !slices.Equal(got, want) {
				t.Errorf("module packages %v, want %v", got, want)
			}
		})
	}
}

// What the Go command sees through the protection, read directly: the files
// the root package embeds, `go list` with and without the overlay
// protectWorkspaceSum writes. With go.work.sum absent the protection deletes
// it, and the list is the same; with it present the protection replaces it by
// itself, and the list, which then holds go.work.sum, is the same too.
func TestTheChecksumProtectionLeavesTheGoCommandsViewAsItIs(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	for _, tc := range []struct {
		name, workSum string
		listed        bool // whether go.work.sum is among the embedded files
	}{
		{"absent", absentFile, false},
		{"present", unrelatedSum, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := canonical(t, t.TempDir())
			embedWorkspace(t, root, "*", tc.workSum)
			embedded := func(extra ...string) string {
				cmd := exec.Command("go", append(append([]string{"list"}, extra...), "-f", "{{join .EmbedFiles \" \"}}", ".")...)
				cmd.Dir = root
				cmd.Env = append(os.Environ(), "GOPROXY=off", "GOSUMDB=off")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("go list %v: %v\n%s", extra, err, out)
				}
				return strings.TrimSpace(string(out))
			}
			without := embedded()
			if got := slices.Contains(strings.Fields(without), "go.work.sum"); got != tc.listed {
				t.Fatalf("fixture broken: go.work.sum embedded %v without the overlay, want %v (%s)", got, tc.listed, without)
			}
			overlay, remove, err := protectWorkspaceSum(gotool.GoEnv{GOWORK: filepath.Join(root, "go.work")})
			if err != nil {
				t.Fatal(err)
			}
			defer remove()
			if with := embedded("-overlay=" + overlay); with != without {
				t.Errorf("embedded files %q with the protection, want %q as without it", with, without)
			}
		})
	}
}

// mixedWorkspace is sumWorkspace with a second main package, cmd/other, and
// a directory, empty, holding no Go file, so that ./empty/... matches nothing.
func mixedWorkspace(t *testing.T, root, appSum string) {
	t.Helper()
	sumWorkspace(t, root, "go.work", appSum, absentFile)
	writeFiles(t, root, map[string]string{
		"app/cmd/other/main.go":  "package main\n\nfunc main() {}\n",
		"app/empty/sub/note.txt": "not Go\n",
	})
}

// A refused checksum update beside a pattern matching nothing (the code
// review of 57e8a9c). The Go command then prints that pattern's "matched no
// packages" warning before its refusal, and the refusal was taken for a
// zero-match: the per-pattern probe then named ./cmd/app, which resolves,
// among the patterns matching nothing. The refusal is what is reported, in
// either order of the patterns; with the checksums complete, the same
// patterns are the zero-match they are, naming ./empty/... alone.
func TestAChecksumRefusalBesideAPatternMatchingNothingIsReportedAsTheRefusal(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	for _, patterns := range [][]string{
		{"./empty/...", "./cmd/app", "./cmd/other"},
		{"./cmd/other", "./cmd/app", "./empty/..."},
	} {
		for _, complete := range []bool{false, true} {
			t.Run(fmt.Sprintf("%v complete=%v", patterns, complete), func(t *testing.T) {
				root := canonical(t, t.TempDir())
				appSum := gomod
				if complete {
					appSum = content + gomod
				}
				mixedWorkspace(t, root, appSum)
				files := workspaceFiles("go.work")
				before := moduleFiles(t, root, files...)
				res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: patterns})
				unchanged(t, "subject", before, moduleFiles(t, root, files...))
				if !complete {
					if errors.Is(err, ErrNoMatch) {
						t.Errorf("error = %v; a refused update reported as a zero-match", err)
					}
					wantSumRefusal(t, res, err, "go.work.sum")
					return
				}
				if res != nil || !errors.Is(err, ErrNoMatch) || !strings.HasSuffix(err.Error(), ": ./empty/...") {
					t.Errorf("result %v, error = %v; want the zero-match of ./empty/... alone", res != nil, err)
				}
			})
		}
	}
}

// A load that fails and still needs a checksum (the fixture review of
// 57e8a9c): cmd/app imports a package nothing provides beside example.com/x,
// whose content checksum is missing. e20cf81 exits 2 and writes go.work.sum
// all the same. Refused here, and nothing written; the Go command reports the
// refusal alone, so the missing package shows once the checksum is added.
func TestAFailedLoadNeedingAChecksumWritesNothing(t *testing.T) {
	proxy := fileProxy(t)
	_, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	root := canonical(t, t.TempDir())
	sumWorkspace(t, root, "go.work", gomod, absentFile)
	writeFiles(t, root, map[string]string{"app/cmd/app/main.go": "package main\n\nimport (\n\t\"example.com/x/p\"\n\t\"nosuchstd\"\n)\n\nfunc main() { p.F() }\n"})
	files := workspaceFiles("go.work")
	before := moduleFiles(t, root, files...)
	res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"}})
	unchanged(t, "subject", before, moduleFiles(t, root, files...))
	wantSumRefusal(t, res, err, "go.work.sum")
}

// entryState describes the entry at path without following it: absent, a
// regular file and its bytes, a symbolic link, its destination and what is
// there, or the kind of anything else.
func entryState(t *testing.T, path string) string {
	t.Helper()
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return absentFile
	case err != nil:
		t.Fatal(err)
	case info.Mode().IsRegular():
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return "file " + string(b)
	case info.Mode()&os.ModeSymlink != 0:
		dest, err := os.Readlink(path)
		if err != nil {
			t.Fatal(err)
		}
		if !filepath.IsAbs(dest) {
			dest = filepath.Join(filepath.Dir(path), dest)
		}
		return "link to " + dest + ", which is " + entryState(t, dest)
	}
	return "kind " + info.Mode().Type().String()
}

// The checksum entry protection supports: a regular file or nothing. Every
// other kind of entry at the work file's path with ".sum" appended is refused
// before anything is loaded, naming the kind, with no result, and is left as
// it was, as is what a link points to. These workspaces need no checksum
// update. Without //go:embed *, e20cf81 analyses the links and the directory,
// so refusing them is a restriction of what is supported and not the Go
// command's own refusal. With //go:embed *, the Go command and e20cf81 reject
// a link there as an irregular file, and it was 963e5dc's protection that
// made those analyses succeed (the semantic review of 963e5dc).
// A named pipe is made where mkfifo exists; nothing opens it.
func TestOnlyARegularChecksumFileOrNoneIsSupported(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	for _, tc := range []struct {
		name, pattern, kind string
		make                func(t *testing.T, sum, outside string)
	}{
		{name: "regular file", pattern: "root.go", make: func(t *testing.T, sum, _ string) {
			writeFiles(t, filepath.Dir(sum), map[string]string{"go.work.sum": unrelatedSum})
		}},
		{name: "absent", pattern: "root.go", make: func(*testing.T, string, string) {}},
		{name: "live link", pattern: "root.go", kind: "a symbolic link", make: func(t *testing.T, sum, outside string) {
			linkTo(t, sum, filepath.Join(outside, "shared.sum"), unrelatedSum)
		}},
		{name: "live link, embed *", pattern: "*", kind: "a symbolic link", make: func(t *testing.T, sum, outside string) {
			linkTo(t, sum, filepath.Join(outside, "shared.sum"), unrelatedSum)
		}},
		{name: "dangling link", pattern: "root.go", kind: "a symbolic link", make: func(t *testing.T, sum, outside string) {
			linkTo(t, sum, filepath.Join(outside, "missing.sum"), absentFile)
		}},
		{name: "dangling link, embed *", pattern: "*", kind: "a symbolic link", make: func(t *testing.T, sum, outside string) {
			linkTo(t, sum, filepath.Join(outside, "missing.sum"), absentFile)
		}},
		{name: "directory", pattern: "root.go", kind: "a directory", make: func(t *testing.T, sum, _ string) {
			if err := os.Mkdir(sum, 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "named pipe", pattern: "root.go", kind: "a named pipe", make: func(t *testing.T, sum, _ string) {
			if _, err := exec.LookPath("mkfifo"); err != nil {
				t.Skip("no mkfifo here")
			}
			if out, err := exec.Command("mkfifo", sum).CombinedOutput(); err != nil {
				t.Skipf("mkfifo: %v %s", err, out)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scratch := canonical(t, t.TempDir())
			root, outside := filepath.Join(scratch, "ws"), filepath.Join(scratch, "outside")
			embedWorkspace(t, root, tc.pattern, absentFile)
			if err := os.Mkdir(outside, 0o755); err != nil {
				t.Fatal(err)
			}
			sum := filepath.Join(root, "go.work.sum")
			tc.make(t, sum, outside)
			before := entryState(t, sum)
			made := protectionFiles(t)
			res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
			if after := entryState(t, sum); after != before {
				t.Errorf("go.work.sum was %s, then %s", before, after)
			}
			if tc.kind == "" {
				if err != nil {
					t.Fatalf("want a result: %v", err)
				}
				removed(t, *made, 1)
				return
			}
			if res != nil || !errors.Is(err, ErrWorkspaceSumUnsupported) {
				t.Fatalf("result %v, error = %v; want the checksum file refused as unsupported", res != nil, err)
			}
			if want := "go.work.sum is " + tc.kind + ";"; !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want it to say %q", err, want)
			}
			if strings.Contains(err.Error(), scratch) {
				t.Errorf("error = %q, want it free of the workspace path", err)
			}
			removed(t, *made, 0)
		})
	}
}

// linkTo makes link a symbolic link to dest, holding body unless body is
// absentFile.
func linkTo(t *testing.T, link, dest, body string) {
	t.Helper()
	if body != absentFile {
		writeFiles(t, filepath.Dir(dest), map[string]string{filepath.Base(dest): body})
	}
	if err := os.Symlink(dest, link); err != nil {
		t.Skipf("no symbolic link here: %v", err)
	}
}

// A checksum link to a file outside the workspace, in a workspace whose load
// needs a checksum added (the code review of 963e5dc): e20cf81 exits with a
// result and writes the checksum into the file the link points to. Refused
// here as an unsupported entry before anything is loaded; neither the link
// nor its destination changes, nor the workspace's own files.
func TestAChecksumLinkOutsideTheWorkspaceIsRefusedAndLeftAsItWas(t *testing.T) {
	proxy := fileProxy(t)
	_, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	scratch := canonical(t, t.TempDir())
	root, shared := filepath.Join(scratch, "ws"), filepath.Join(scratch, "shared", "go.work.sum")
	sumWorkspace(t, root, "go.work", gomod, absentFile)
	linkTo(t, filepath.Join(root, "go.work.sum"), shared, unrelatedSum)
	files := []string{"go.work", "app/go.mod", "app/go.sum"}
	before, link := moduleFiles(t, root, files...), entryState(t, filepath.Join(root, "go.work.sum"))
	res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: []string{"./cmd/app"}})
	unchanged(t, "subject", before, moduleFiles(t, root, files...))
	if after := entryState(t, filepath.Join(root, "go.work.sum")); after != link {
		t.Errorf("go.work.sum was %s, then %s", link, after)
	}
	if res != nil || !errors.Is(err, ErrWorkspaceSumUnsupported) || errors.Is(err, ErrWorkspaceSumUpdate) {
		t.Errorf("result %v, error = %v; want the link refused as unsupported", res != nil, err)
	}
}

// Only a checksum file reported missing is deleted in the protection; one
// that cannot be inspected for another reason is not taken for absent. A work
// file whose name is so long that its name with ".sum" appended is too long
// for the file system: the Go command reads the work file, the inspection of
// the checksum file fails, and the analysis is refused, naming the inspection.
func TestAChecksumFileThatCannotBeInspectedRefusesTheAnalysis(t *testing.T) {
	root := canonical(t, t.TempDir())
	work := strings.Repeat("w", 250) + ".work"
	embedWorkspace(t, root, "root.go", absentFile)
	if err := os.Rename(filepath.Join(root, "go.work"), filepath.Join(root, work)); err != nil {
		t.Skipf("no such file name here: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, work+".sum")); errors.Is(err, os.ErrNotExist) || err == nil {
		t.Skipf("the file system takes a longer name: %v", err)
	}
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", filepath.Join(root, work))
	res, err := Collect(Options{Dir: root, Patterns: []string{"./cmd/app"}})
	if res != nil || err == nil ||
		!strings.HasPrefix(err.Error(), "workspace checksum file could not be inspected: "+work+".sum: ") {
		t.Errorf("result %v, error = %v; want the analysis refused on the inspection", res != nil, err)
	}
	if errors.Is(err, ErrWorkspaceSumUnsupported) || errors.Is(err, ErrWorkspaceSumUpdate) {
		t.Errorf("error = %v; an inspection failure reported as another refusal", err)
	}
	if err != nil && strings.Contains(err.Error(), root) {
		t.Errorf("error = %q, want it free of the workspace path", err)
	}
}

// A literal pattern naming a directory that does not exist, beside one that
// resolves, in a workspace needing no checksum update (the fixture review of
// 963e5dc). The Go command then fails the whole invocation under the
// protection, and that failure is the zero-match it is: ./nosuch alone is
// named, in either order, and the files are as they were. With
// TestAChecksumRefusalBesideAPatternMatchingNothingIsReportedAsTheRefusal it
// tells a refused update from an ordinary failed pattern under the protection.
func TestAMissingDirectoryUnderTheProtectionIsAZeroMatch(t *testing.T) {
	proxy := fileProxy(t)
	content, gomod := sumLines(downloadSums(t, proxy))
	t.Setenv("GOMODCACHE", populatedCache(t, proxy))
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	for _, patterns := range [][]string{{"./nosuch", "./cmd/app"}, {"./cmd/app", "./nosuch"}} {
		t.Run(strings.Join(patterns, " "), func(t *testing.T) {
			root := canonical(t, t.TempDir())
			mixedWorkspace(t, root, content+gomod)
			files := workspaceFiles("go.work")
			before := moduleFiles(t, root, files...)
			made := protectionFiles(t)
			res, err := Collect(Options{Dir: filepath.Join(root, "app"), Patterns: patterns})
			unchanged(t, "subject", before, moduleFiles(t, root, files...))
			if res != nil || !errors.Is(err, ErrNoMatch) || !strings.HasSuffix(err.Error(), ": ./nosuch") ||
				errors.Is(err, ErrWorkspaceSumUpdate) {
				t.Errorf("result %v, error = %v; want the zero-match of ./nosuch alone", res != nil, err)
			}
			removed(t, *made, 1)
		})
	}
}
