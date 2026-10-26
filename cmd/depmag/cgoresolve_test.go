package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// PENDING-DECISIONS.md O14 and DEFECTS.md D59 through the command: `--cgo=`
// is the flag not given, and becomes "" only here, at the flag parser, so
// beside a CGO_ENABLED the Go command does not honour it takes the Go
// command's selection, as an omitted flag does, rather than reading `yes`
// as 0. Run with the native default on (CC an absolute path that does not
// exist) and off (CC unset, nothing on PATH but the go under test); the
// expectation is `go env CGO_ENABLED` under the same environment, and the
// graph is asserted by membership.
func TestAnEmptyCgoFlagBesideAnUnhonouredCgoEnabledTakesTheGoCommandsSelection(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	if real, err = filepath.Abs(real); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/c\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "cmd", "c", "main.go"), "package main\n\nfunc main() {}\n")
	writeFile(t, filepath.Join(dir, "cmd", "c", "cgo.go"), "//go:build cgo\n\npackage main\n\nimport _ \"container/ring\"\n")
	writeFile(t, filepath.Join(dir, "cmd", "c", "nocgo.go"), "//go:build !cgo\n\npackage main\n\nimport _ \"container/list\"\n")
	t.Chdir(dir)
	goenv := filepath.Join(t.TempDir(), "env")
	writeFile(t, goenv, "")
	t.Setenv("GOENV", goenv)
	t.Setenv("CGO_ENABLED", "yes")
	only := t.TempDir()
	if err := os.Symlink(real, filepath.Join(only, "go")); err != nil {
		t.Skipf("cannot link the go under test: %v", err)
	}

	for _, mode := range []string{"on", "off"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("PATH", only)
			if mode == "on" {
				t.Setenv("CC", "/nonexistent/cc")
			} else {
				t.Setenv("CC", "")
				os.Unsetenv("CC")
			}
			cmd := exec.Command(real, "env", "CGO_ENABLED")
			cmd.Env = append(os.Environ(), gotool.Offline...)
			sel, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			want := string(bytes.TrimSpace(sel)) == "1"
			for _, args := range [][]string{{"--cgo="}, nil} {
				var out, errb bytes.Buffer
				if got := run(append(append([]string{"surface", "--json"}, args...), "./cmd/c"), &out, &errb); got != exitOK {
					t.Fatalf("%q: exit %d\nstderr: %s", args, got, errb.String())
				}
				var doc struct {
					Context struct {
						CGO bool `json:"cgo"`
					} `json:"effective_context"`
					Surface struct {
						Packages []struct {
							Path string `json:"path"`
						} `json:"packages"`
					} `json:"surface"`
				}
				if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
					t.Fatal(err)
				}
				has := map[string]bool{}
				for _, p := range doc.Surface.Packages {
					has[p.Path] = true
				}
				if doc.Context.CGO != want || has["container/ring"] != want || has["container/list"] == want {
					t.Errorf("%q beside CGO_ENABLED=yes: recorded cgo %v, container/ring %v, container/list %v; the Go command selects cgo %v",
						args, doc.Context.CGO, has["container/ring"], has["container/list"], want)
				}
			}
		})
	}
}
