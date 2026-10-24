package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// DEFECTS.md D53 through the command: a workspace analysis that the Go
// command could complete only by adding a checksum to go.work.sum exits 2,
// prints no analysis, says which file it did not write, and leaves the
// workspace's files as they were. The workspace uses ./app, whose go.sum holds
// only the go.mod checksum of example.com/x, a module in a cache of the
// test's own; without the protection `surface` exits 0 and writes the content
// checksum into go.work.sum.
func TestAWorkspaceChecksumUpdateExitsTwoWithNoAnalysis(t *testing.T) {
	gomodSum := cachedModule(t)
	files := map[string]string{
		"go.work":             "go 1.24\n\nuse ./app\n",
		"app/go.mod":          "module example.com/app\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"app/go.sum":          "example.com/x v1.0.0/go.mod " + gomodSum + "\n",
		"app/cmd/app/main.go": "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
		// A pattern matching nothing beside the refused one (the code review
		// of 57e8a9c): reported as the refusal, not as a zero-match.
		"app/empty/sub/note.txt": "not Go\n",
	}
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")

	// Each invocation on files of its own, so none runs on what another left.
	for _, args := range [][]string{
		{"surface", "./cmd/app"}, {"surface", "--json", "./cmd/app"},
		{"surface", "./empty/...", "./cmd/app"}, {"surface", "./cmd/app", "./empty/..."},
	} {
		root, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		writeTree(t, root, files)
		t.Chdir(filepath.Join(root, "app"))
		before := readTree(t, root, "go.work", "go.work.sum", "app/go.mod", "app/go.sum")
		var out, errb bytes.Buffer
		code := run(args, &out, &errb)
		after := readTree(t, root, "go.work", "go.work.sum", "app/go.mod", "app/go.sum")
		for name, was := range before {
			if after[name] != was {
				t.Errorf("%v: %s changed: %q, then %q", args, name, was, after[name])
			}
		}
		if code != exitError || out.Len() != 0 {
			t.Errorf("%v: exit %d with %d bytes of output, want exit %d and none", args, code, out.Len(), exitError)
		}
		msg := errb.String()
		if !strings.Contains(msg, "workspace checksum update refused: the Go command needs to add checksums to go.work.sum,") {
			t.Errorf("%v: stderr %q, want the refused update to go.work.sum named", args, msg)
		}
		for _, leak := range []string{"depmag-sum-", "overlay", root, "§", "matches no package"} {
			if strings.Contains(msg, leak) {
				t.Errorf("%v: stderr %q, want it free of %q", args, msg, leak)
			}
		}
	}
}

// A package beside go.work embedding every file there, with no go.work.sum
// (the semantic review of 57e8a9c): the protection deleting the absent file
// rather than replacing it by itself, the analysis runs as it does without the
// protection, and go.work.sum stays absent.
func TestAWorkspaceEmbeddingBesideItsWorkFileIsAnalysed(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeTree(t, root, map[string]string{
		"go.work":         "go 1.24\n\nuse .\n",
		"go.mod":          "module example.com/root\n\ngo 1.24\n",
		"root.go":         "package root\n\nimport \"embed\"\n\n//go:embed *\nvar FS embed.FS\n",
		"cmd/app/main.go": "package main\n\nimport \"example.com/root\"\n\nfunc main() { _ = root.FS }\n",
	})
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	t.Chdir(root)
	var out, errb bytes.Buffer
	if code := run([]string{"surface", "--json", "./cmd/app"}, &out, &errb); code != exitOK || out.Len() == 0 {
		t.Errorf("exit %d with %d bytes of output, want exit %d and the analysis:\n%s", code, out.Len(), exitOK, errb.String())
	}
	if after := readTree(t, root, "go.work.sum"); after["go.work.sum"] != "<absent>" {
		t.Errorf("go.work.sum %q afterwards, want it absent", after["go.work.sum"])
	}
}

// cachedModule fills a module cache of the test's own with example.com/x
// v1.0.0, one package p, from a file-system proxy the test writes, points
// GOMODCACHE at it, and returns the module's go.mod checksum.
func cachedModule(t *testing.T) string {
	t.Helper()
	proxy := t.TempDir()
	v := filepath.Join(proxy, "example.com", "x", "@v")
	if err := os.MkdirAll(v, 0o755); err != nil {
		t.Fatal(err)
	}
	gomod := "module example.com/x\n\ngo 1.24\n"
	var zbuf bytes.Buffer
	z := zip.NewWriter(&zbuf)
	for name, body := range map[string]string{"go.mod": gomod, "p/p.go": "package p\n\nfunc F() {}\n"} {
		w, err := z.Create("example.com/x@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	writeTree(t, v, map[string]string{
		"v1.0.0.zip":  zbuf.String(),
		"list":        "v1.0.0\n",
		"v1.0.0.mod":  gomod,
		"v1.0.0.info": `{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`,
	})
	cache := t.TempDir()
	cmd := exec.Command("go", "mod", "download", "-json", "example.com/x@v1.0.0")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(),
		"GOPROXY=file://"+filepath.ToSlash(proxy), "GOMODCACHE="+cache, "GOFLAGS=-modcacherw",
		"GOSUMDB=off", "GONOPROXY=none", "GOPRIVATE=", "GOWORK=off", "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	var sums struct{ GoModSum string }
	if err != nil || json.Unmarshal(out, &sums) != nil || sums.GoModSum == "" {
		t.Fatalf("go mod download from the file proxy: %v\n%s", err, out)
	}
	t.Setenv("GOMODCACHE", cache)
	return sums.GoModSum
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// readTree reads each named file from disk, an absent one as "<absent>".
func readTree(t *testing.T, root string, names ...string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		switch {
		case errors.Is(err, os.ErrNotExist):
			out[name] = "<absent>"
		case err != nil:
			t.Fatal(err)
		default:
			out[name] = string(b)
		}
	}
	return out
}

// A go.work.sum that is a symbolic link to a file outside the workspace, in
// the workspace of TestAWorkspaceChecksumUpdateExitsTwoWithNoAnalysis, whose
// load needs a checksum added (the code review of 963e5dc): e20cf81 exits 0
// and writes the checksum into the file the link points to. Exit 2, no
// analysis, the entry named as unsupported, and the link, its destination and
// the workspace's files as they were.
func TestAChecksumLinkExitsTwoAndChangesNeitherLinkNorDestination(t *testing.T) {
	gomodSum := cachedModule(t)
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	scratch, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, shared := filepath.Join(scratch, "ws"), filepath.Join(scratch, "shared", "go.work.sum")
	writeTree(t, root, map[string]string{
		"go.work":             "go 1.24\n\nuse ./app\n",
		"app/go.mod":          "module example.com/app\n\ngo 1.24\n\nrequire example.com/x v1.0.0\n",
		"app/go.sum":          "example.com/x v1.0.0/go.mod " + gomodSum + "\n",
		"app/cmd/app/main.go": "package main\n\nimport \"example.com/x/p\"\n\nfunc main() { p.F() }\n",
	})
	sharedSum := "example.com/other v1.2.3/go.mod h1:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=\n"
	writeTree(t, filepath.Dir(shared), map[string]string{"go.work.sum": sharedSum})
	link := filepath.Join(root, "go.work.sum")
	if err := os.Symlink(shared, link); err != nil {
		t.Skipf("no symbolic link here: %v", err)
	}
	t.Chdir(filepath.Join(root, "app"))
	before := readTree(t, root, "go.work", "app/go.mod", "app/go.sum")
	var out, errb bytes.Buffer
	code := run([]string{"surface", "./cmd/app"}, &out, &errb)
	for name, was := range before {
		if after := readTree(t, root, name)[name]; after != was {
			t.Errorf("%s changed: %q, then %q", name, was, after)
		}
	}
	if dest, err := os.Readlink(link); err != nil || dest != shared {
		t.Errorf("go.work.sum links to %q (%v) afterwards, want %q", dest, err, shared)
	}
	if got := readTree(t, filepath.Dir(shared), "go.work.sum")["go.work.sum"]; got != sharedSum {
		t.Errorf("the link's destination holds %q afterwards, want %q", got, sharedSum)
	}
	if code != exitError || out.Len() != 0 {
		t.Errorf("exit %d with %d bytes of output, want exit %d and none", code, out.Len(), exitError)
	}
	msg := errb.String()
	if !strings.Contains(msg, "workspace checksum file unsupported: go.work.sum is a symbolic link;") {
		t.Errorf("stderr %q, want go.work.sum named as an unsupported symbolic link", msg)
	}
	for _, leak := range []string{"depmag-sum-", "overlay", scratch, "checksum update refused"} {
		if strings.Contains(msg, leak) {
			t.Errorf("stderr %q, want it free of %q", msg, leak)
		}
	}
}
