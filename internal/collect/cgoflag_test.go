package collect

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
)

// cgoFixture is a module whose package membership is the cgo setting:
// ./cmd/c imports container/ring from a `//go:build cgo` file and
// container/list from a `//go:build !cgo` one, in pure Go. The Go command's
// own reading is established first, under CGO_ENABLED=1 and 0, so that a
// membership asserted later is the setting's.
func cgoFixture(t *testing.T) string {
	t.Helper()
	dir := canonical(t, t.TempDir())
	writeFiles(t, dir, map[string]string{
		"go.mod":         "module example.com/c\n\ngo 1.24\n",
		"cmd/c/main.go":  "package main\n\nfunc main() {}\n",
		"cmd/c/cgo.go":   "//go:build cgo\n\npackage main\n\nimport _ \"container/ring\"\n",
		"cmd/c/nocgo.go": "//go:build !cgo\n\npackage main\n\nimport _ \"container/list\"\n",
	})
	for _, v := range []string{"1", "0"} {
		cmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./cmd/c")
		cmd.Dir = dir
		cmd.Env = append(append(cmd.Environ(), gotool.Offline...), "GOFLAGS=-mod=readonly", "GOWORK=off", "CGO_ENABLED="+v)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("fixture broken: go list under CGO_ENABLED=%s: %v", v, err)
		}
		listed := strings.Split(strings.TrimSpace(string(out)), "\n")
		if slices.Contains(listed, "container/ring") != (v == "1") || slices.Contains(listed, "container/list") != (v == "0") {
			t.Fatalf("fixture broken: under CGO_ENABLED=%s go list reaches %q", v, listed)
		}
	}
	return dir
}

// cgoLoggingGo puts a `go` on the path that appends each invocation's
// subcommand and the CGO_ENABLED it received, `(unset)` where none, to the
// returned log, and then runs the real one.
func cgoLoggingGo(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the logging go is a shell script")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	log := filepath.Join(shim, "log")
	writeFiles(t, shim, map[string]string{"go": "#!/bin/sh\nprintf '%s\\037%s\\036' \"$1\" \"${CGO_ENABLED-(unset)}\" >> '" +
		log + "'\nexec '" + real + "' \"$@\"\n"})
	if err := os.Chmod(filepath.Join(shim, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// listCgo is the CGO_ENABLED each logged `go list` received, and the log is
// emptied for the next run.
func listCgo(t *testing.T, log string) []string {
	t.Helper()
	out, err := os.ReadFile(log)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var got []string
	for _, rec := range strings.Split(strings.TrimSuffix(string(out), "\x1e"), "\x1e") {
		if cmd, v, _ := strings.Cut(rec, "\x1f"); cmd == "list" {
			got = append(got, v)
		}
	}
	if err := os.Remove(log); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return got
}

// setCgoEnv sets CGO_ENABLED in the process environment, or unsets it for
// "", and persists ambient as the Go command's default through an owned
// GOENV file, so that the default a flag overrides is the test's own.
func setCgoEnv(t *testing.T, explicit, ambient string) {
	t.Helper()
	t.Setenv("CGO_ENABLED", explicit)
	if explicit == "" {
		os.Unsetenv("CGO_ENABLED")
	}
	goenv := filepath.Join(t.TempDir(), "env")
	writeFiles(t, filepath.Dir(goenv), map[string]string{"env": "CGO_ENABLED=" + ambient + "\n"})
	t.Setenv("GOENV", goenv)
}

// DEFECTS.md D58: a --cgo value other than 0 or 1 was read as CGO_ENABLED=0,
// recorded as cgo off and imposed on `go list`, with exit 0 and no
// diagnostic, wherever the environment set no CGO_ENABLED to conflict with
// it. It is now refused at Resolve, naming the value quoted and escaped,
// before any `go list` runs: not as a conflict, and whatever the
// environment says.
func TestACgoFlagOutsideZeroAndOneIsRefusedBeforeTheLoad(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := cgoFixture(t)
	log := cgoLoggingGo(t)
	for _, v := range []string{"yes", "true", "2", "01", " 1", "1 ", "1\t-mod=mod", "1\n-mod=mod"} {
		for _, explicit := range []string{"", "0", "1"} {
			setCgoEnv(t, explicit, "1")
			_, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/c"}, Flags: buildctx.Flags{CGO: v}})
			var conflict *buildctx.ConflictError
			if want := "invalid --cgo value " + strconv.Quote(v) + ": expected 0 or 1"; err == nil || err.Error() != want || errors.As(err, &conflict) {
				t.Errorf("--cgo=%q, CGO_ENABLED=%q: %v, want %q", v, explicit, err, want)
			}
			if lists := listCgo(t, log); len(lists) != 0 {
				t.Errorf("--cgo=%q, CGO_ENABLED=%q: go list ran %d time(s) before the refusal", v, explicit, len(lists))
			}
		}
	}
}

// The controls for D58, each valid input as it was: the setting recorded is
// the one every `go list` receives, and the graph is the Go command's under
// it, asserted by membership. The ambient default is persisted in an owned
// GOENV file, so a flag overriding it is seen to override it; an explicit
// CGO_ENABLED that agrees with the flag is accepted, and one that disagrees
// is a conflict, in both directions, before any `go list`.
func TestACgoFlagSelectsTheGraphItRecords(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := cgoFixture(t)
	log := cgoLoggingGo(t)
	for _, c := range []struct {
		flag, explicit, ambient string
		want                    bool
	}{
		{"", "", "1", true},
		{"", "", "0", false},
		{"0", "", "1", false},
		{"1", "", "0", true},
		{"0", "0", "1", false},
		{"1", "1", "0", true},
	} {
		setCgoEnv(t, c.explicit, c.ambient)
		res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/c"}, Flags: buildctx.Flags{CGO: c.flag}})
		if err != nil {
			t.Fatalf("--cgo=%q, CGO_ENABLED=%q, ambient %s: %v", c.flag, c.explicit, c.ambient, err)
		}
		name := "--cgo=" + strconv.Quote(c.flag) + ", CGO_ENABLED=" + strconv.Quote(c.explicit) + ", ambient " + c.ambient
		wantEnv := map[bool]string{true: "1", false: "0"}[c.want]
		if res.Context.CGOEnabled != c.want {
			t.Errorf("%s: recorded cgo %v, want %v", name, res.Context.CGOEnabled, c.want)
		}
		lists := listCgo(t, log)
		if len(lists) == 0 {
			t.Fatalf("%s: the logging go saw no go list", name)
		}
		for _, got := range lists {
			if got != wantEnv {
				t.Errorf("%s: go list received CGO_ENABLED=%s, want %s", name, got, wantEnv)
			}
		}
		if loaded(res)["container/ring"] != c.want || loaded(res)["container/list"] == c.want {
			t.Errorf("%s: container/ring loaded %v, container/list %v; want the graph under CGO_ENABLED=%s",
				name, loaded(res)["container/ring"], loaded(res)["container/list"], wantEnv)
		}
	}

	for _, c := range [][2]string{{"0", "1"}, {"1", "0"}} {
		setCgoEnv(t, c[1], c[1])
		_, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/c"}, Flags: buildctx.Flags{CGO: c[0]}})
		var conflict *buildctx.ConflictError
		if !errors.As(err, &conflict) || conflict.A != (buildctx.Source{Origin: "--cgo", Value: c[0]}) ||
			conflict.B != (buildctx.Source{Origin: "environment", Value: c[1]}) {
			t.Errorf("--cgo=%s, CGO_ENABLED=%s: %v, want a conflict naming both", c[0], c[1], err)
		}
		if lists := listCgo(t, log); len(lists) != 0 {
			t.Errorf("--cgo=%s, CGO_ENABLED=%s: go list ran before the conflict", c[0], c[1])
		}
	}
}
