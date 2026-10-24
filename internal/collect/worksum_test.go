package collect

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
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
