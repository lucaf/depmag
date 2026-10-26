package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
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

// PENDING-DECISIONS.md O14 and DEFECTS.md D59: the cgo setting is the Go
// command's own selection for the resolved target. A process CGO_ENABLED
// outside 0 and 1 was read as 0, and with no assertion the selection `go env`
// made for the target it observed was kept when the flags changed the target,
// so --goos=linux kept a native cgo-on default and a persisted cross target
// overridden back to the host kept cgo off. --cgo conflicts only with a
// process 0 or 1, and a GOENV value stays a default the flag overrides.
//
// Each row runs on cgoFixture in two compiler modes, "on" (CC an absolute
// path that does not exist, which turns the native default on with no
// compiler installed) and "off" (CC unset, PATH holding only the logging go).
// The expectation is the Go command's, asked of the real binary under the
// row's own environment with the typed target set, and with a typed --cgo of
// 0 or 1 as CGO_ENABLED, since the flag then decides by rule; never
// DepMag's. Where the expectation equals what DepMag did before the repair
// (today, below), the run is logged as non-discriminating after its
// assertions: it is a control there, not evidence of the repair.
//
// The logging go records every invocation's subcommand with the CGO_ENABLED,
// GOOS and GOARCH it received. Each collection must run one `go env`, or two
// where no flag or assertion decides and the flags change the observed
// target; each `go env` receives the inherited CGO_ENABLED unmodified, the
// second the resolved target, and every other command the recorded setting.
// That count is its own subtest, so a control whose count rose is reported
// apart from its behaviour. The fixture has no vendor directory: a vendored
// one runs `go mod edit` before Resolve, under the inherited value.
func TestTheCgoSettingIsTheGoCommandsSelectionForTheResolvedTarget(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := cgoFixture(t)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	if real, err = filepath.Abs(real); err != nil {
		t.Fatal(err)
	}
	host := cgoHost(t, real)
	shim, log := cgoTargetLoggingGo(t, real)
	path := os.Getenv("PATH")

	const unset = "\x00unset"
	type row struct {
		id      string
		cgo     string // process CGO_ENABLED; unset where unset
		goos    string // process GOOS; unset where unset
		goenv   []string
		flags   buildctx.Flags
		refusal string
	}
	X := func(s string) string {
		return strings.NewReplacer("XO", host.xo, "XA", host.xa, "HOS", host.os, "HARCH", host.arch).Replace(s)
	}
	rows := []row{
		// Regressions.
		{id: "X1 cross GOOS", cgo: unset, goos: unset, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "X2 cross GOARCH", cgo: unset, goos: unset, flags: buildctx.Flags{GOARCH: "XA"}},
		{id: "X3 persisted cross GOOS back to the host", cgo: unset, goos: unset, goenv: []string{"GOOS=XO"}, flags: buildctx.Flags{GOOS: "HOS"}},
		{id: "A2 persisted cross pair back to the host", cgo: unset, goos: unset, goenv: []string{"GOOS=XO", "GOARCH=XA"}, flags: buildctx.Flags{GOOS: "HOS", GOARCH: "HARCH"}},
		{id: "X4 yes over persisted 1", cgo: "yes", goos: unset, goenv: []string{"CGO_ENABLED=1"}},
		{id: "X5 yes over persisted 0", cgo: "yes", goos: unset, goenv: []string{"CGO_ENABLED=0"}},
		{id: "A3 yes, persisted cross GOOS and 0, back to the host", cgo: "yes", goos: unset, goenv: []string{"GOOS=XO", "CGO_ENABLED=0"}, flags: buildctx.Flags{GOOS: "HOS"}},
		{id: "A5 trailing space", cgo: "0 ", goos: unset},
		{id: "A5 trailing newline", cgo: "0\n", goos: unset},
		{id: "A7 empty, cross GOOS", cgo: "", goos: unset, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "X6 yes beside --cgo=1", cgo: "yes", goos: unset, flags: buildctx.Flags{CGO: "1"}},
		{id: "X7 yes beside --cgo=0", cgo: "yes", goos: unset, flags: buildctx.Flags{CGO: "0"}},
		{id: "A5b leading space beside --cgo=0", cgo: " 1", goos: unset, flags: buildctx.Flags{CGO: "0"}},
		{id: "A5c true beside --cgo=0", cgo: "true", goos: unset, flags: buildctx.Flags{CGO: "0"}},
		{id: "A5d 01 beside --cgo=0", cgo: "01", goos: unset, flags: buildctx.Flags{CGO: "0"}},
		{id: "A5e false", cgo: "false", goos: unset},
		{id: "A5e 00", cgo: "00", goos: unset},
		{id: "T1 cross GOOS, tests=only", cgo: unset, goos: unset, flags: buildctx.Flags{GOOS: "XO", Tests: "only"}},
		// Guards and controls.
		{id: "X8 yes, cross GOOS", cgo: "yes", goos: unset, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "A4 yes over persisted 1, cross GOOS", cgo: "yes", goos: unset, goenv: []string{"CGO_ENABLED=1"}, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "C5 persisted 1, cross GOOS", cgo: unset, goos: unset, goenv: []string{"CGO_ENABLED=1"}, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "A6 empty over persisted 1", cgo: "", goos: unset, goenv: []string{"CGO_ENABLED=1"}},
		{id: "C unset", cgo: unset, goos: unset},
		{id: "C process 0", cgo: "0", goos: unset},
		{id: "C process 1", cgo: "1", goos: unset},
		{id: "C process GOOS", cgo: unset, goos: "XO"},
		{id: "C persisted GOOS", cgo: unset, goos: unset, goenv: []string{"GOOS=XO"}},
		{id: "C --goos equal to the host", cgo: unset, goos: unset, flags: buildctx.Flags{GOOS: "HOS"}},
		{id: "A11 --goos equal to a persisted GOOS", cgo: unset, goos: unset, goenv: []string{"GOOS=XO"}, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "A12 --goarch equal to the host", cgo: unset, goos: unset, flags: buildctx.Flags{GOARCH: "HARCH"}},
		{id: "A8 process 1, cross GOOS", cgo: "1", goos: unset, flags: buildctx.Flags{GOOS: "XO"}},
		{id: "A8b process 0, persisted cross GOOS back to the host", cgo: "0", goos: unset, goenv: []string{"GOOS=XO"}, flags: buildctx.Flags{GOOS: "HOS"}},
		{id: "A9 --cgo=1, cross GOOS", cgo: unset, goos: unset, flags: buildctx.Flags{CGO: "1", GOOS: "XO"}},
		{id: "T2 process GOOS, tests=only", cgo: unset, goos: "XO", flags: buildctx.Flags{Tests: "only"}},
		{id: "C persisted yes", cgo: unset, goos: unset, goenv: []string{"CGO_ENABLED=yes"}},
		{id: "C --cgo=0 over persisted 1", cgo: unset, goos: unset, goenv: []string{"CGO_ENABLED=1"}, flags: buildctx.Flags{CGO: "0"}},
		{id: "C --cgo=1 over persisted 0", cgo: unset, goos: unset, goenv: []string{"CGO_ENABLED=0"}, flags: buildctx.Flags{CGO: "1"}},
		{id: "A10 --cgo=yes beside yes", cgo: "yes", goos: unset, flags: buildctx.Flags{CGO: "yes"},
			refusal: `invalid --cgo value "yes": expected 0 or 1`},
	}

	for _, mode := range []string{"on", "off"} {
		for _, r := range rows {
			// What the count subtest needs from the run, set once it has run.
			var ran bool
			var records []cgoRecord
			var flags buildctx.Flags
			var want, observed cgoSelection
			var inherited string
			t.Run(mode+"/"+r.id, func(t *testing.T) {
				if strings.Contains(r.id, "cross pair") && !host.pair {
					t.Skipf("%s/%s is not a port", host.xo, host.xa)
				}
				flags = r.flags
				flags.GOOS, flags.GOARCH = X(flags.GOOS), X(flags.GOARCH)
				setOrUnset(t, "CGO_ENABLED", r.cgo, unset)
				setOrUnset(t, "GOOS", X(r.goos), unset)
				setOrUnset(t, "GOARCH", unset, unset)
				if mode == "on" {
					t.Setenv("CC", "/nonexistent/cc")
					t.Setenv("PATH", shim+string(os.PathListSeparator)+path)
				} else {
					t.Setenv("CC", "")
					os.Unsetenv("CC")
					t.Setenv("PATH", shim)
				}
				goenv := filepath.Join(t.TempDir(), "env")
				var lines strings.Builder
				for _, l := range r.goenv {
					lines.WriteString(X(l) + "\n")
				}
				if err := os.WriteFile(goenv, []byte(lines.String()), 0o644); err != nil {
					t.Fatal(err)
				}
				t.Setenv("GOENV", goenv)

				// The Go command's answer, under the row's environment.
				observed = goSelects(t, real, dir, nil)
				var typed []string
				if flags.GOOS != "" {
					typed = append(typed, "GOOS="+flags.GOOS)
				}
				if flags.GOARCH != "" {
					typed = append(typed, "GOARCH="+flags.GOARCH)
				}
				if flags.CGO == "0" || flags.CGO == "1" {
					typed = append(typed, "CGO_ENABLED="+flags.CGO)
				}
				want = goSelects(t, real, dir, typed)
				if !want.loads {
					t.Logf("the Go command cannot load %s/%s with cgo %s here; nothing to compare", want.goos, want.goarch, want.cgo)
					return
				}
				inherited = "(unset)"
				if r.cgo != unset {
					inherited = r.cgo
				}

				// What DepMag did before the repair, from the inputs alone.
				today := "cgo " + observed.cgo
				switch v := flags.CGO; {
				case v != "" && v != "0" && v != "1":
					today = "refused"
				case v != "" && r.cgo != unset && r.cgo != "" && r.cgo != v:
					today = "conflict"
				case v != "":
					today = "cgo " + v
				case r.cgo != unset && r.cgo != "":
					today = "cgo " + map[bool]string{true: "1", false: "0"}[r.cgo == "1"]
				}

				if _, err := os.Stat(log); err == nil {
					os.Remove(log)
				}
				res, err := Collect(Options{Dir: dir, Patterns: []string{"./cmd/c"}, Flags: flags})
				records = cgoTargetRecords(t, log)
				ran = true

				expected := "cgo " + want.cgo
				if r.refusal != "" {
					expected = "refused"
					if err == nil || err.Error() != r.refusal {
						t.Errorf("got %v, want %q", err, r.refusal)
					}
					if slices.ContainsFunc(records, func(rec cgoRecord) bool { return rec.cmd == "list" }) {
						t.Errorf("go list ran before the refusal: %v", records)
					}
				} else {
					if err != nil {
						t.Fatalf("%v; the Go command selects cgo %s for %s/%s", err, want.cgo, want.goos, want.goarch)
					}
					on := want.cgo == "1"
					if res.Context.CGOEnabled != on || res.Context.GOOS != want.goos || res.Context.GOARCH != want.goarch {
						t.Errorf("recorded %s/%s cgo %v; the Go command selects %s/%s cgo %s",
							res.Context.GOOS, res.Context.GOARCH, res.Context.CGOEnabled, want.goos, want.goarch, want.cgo)
					}
					if got := loaded(res); got["container/ring"] != on || got["container/list"] == on || want.ring != on {
						t.Errorf("container/ring loaded %v, container/list %v; the Go command loads container/ring %v under cgo %s",
							got["container/ring"], got["container/list"], want.ring, want.cgo)
					}
					for _, rec := range records {
						if rec.cmd != "env" && rec.cgo != want.cgo {
							t.Errorf("go %s received CGO_ENABLED=%q, recorded %s", rec.cmd, rec.cgo, want.cgo)
						}
					}
				}
				if expected == today {
					t.Logf("non-discriminating: before the repair this was %s as well", today)
				}
			})

			// A sibling of the run, not a child, so a count that rose in a
			// control is reported apart from the control's behaviour.
			t.Run(mode+"/"+r.id+"/go env per collection", func(t *testing.T) {
				if !ran {
					t.Skip("the run did not reach the Go command")
				}
				decided := flags.CGO != "" || r.cgo == "0" || r.cgo == "1"
				k := 1
				if !decided && r.refusal == "" && (want.goos != observed.goos || want.goarch != observed.goarch) {
					k = 2
				}
				collections := 1
				if flags.Tests == "only" && r.refusal == "" {
					collections = 2
				}
				segs := cgoCollections(records)
				if len(segs) != collections {
					t.Fatalf("%d collections in %v, want %d", len(segs), records, collections)
				}
				for _, seg := range segs {
					var envs []cgoRecord
					for _, rec := range seg {
						if rec.cmd == "env" {
							envs = append(envs, rec)
						}
					}
					if len(envs) != k {
						t.Errorf("%d go env in %v, want %d", len(envs), seg, k)
						continue
					}
					for _, e := range envs {
						if e.cgo != inherited {
							t.Errorf("go env received CGO_ENABLED=%q, inherited %q", e.cgo, inherited)
						}
					}
					if k == 2 && (envs[1].goos != want.goos || envs[1].goarch != want.goarch) {
						t.Errorf("the second go env asked for %s/%s, resolved %s/%s", envs[1].goos, envs[1].goarch, want.goos, want.goarch)
					}
				}
			})
		}
	}
}

// The ruling follows the Go command only as long as the Go command honours
// nothing but 0 and 1. These canaries, on the native target, check that each
// other spelling the rows use still selects what an unset CGO_ENABLED does.
// Each mode is checked only where its baseline holds: the selection unset is
// 1 "on" and 0 "off", and `go env -changed` does not list CGO_ENABLED, so it
// is the computed default rather than a $GOROOT/go.env line. Elsewhere that
// direction is logged as unchecked, never counted as verified. An empty
// CGO_ENABLED is not among them: no row detects a toolchain that would treat
// empty as an assertion (PENDING-DECISIONS.md O14).
func TestTheGoCommandStillHonoursOnlyZeroAndOne(t *testing.T) {
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	if real, err = filepath.Abs(real); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	goenv := filepath.Join(dir, "env")
	if err := os.WriteFile(goenv, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	base := []string{"HOME=" + os.Getenv("HOME"), "GOENV=" + goenv, "GOCACHE=" + filepath.Join(dir, "cache"),
		"GOPATH=" + filepath.Join(dir, "gopath"), "GOFLAGS=", "GOWORK=off", "GOTMPDIR=" + os.Getenv("GOTMPDIR")}
	base = append(base, gotool.Offline...)
	for _, m := range []struct {
		mode, want string
		env        []string
	}{
		{"on", "1", []string{"CC=/nonexistent/cc", "PATH=" + filepath.Dir(real)}},
		{"off", "0", []string{"PATH=" + filepath.Join(dir, "nothing")}},
	} {
		t.Run(m.mode, func(t *testing.T) {
			env := append(append([]string(nil), base...), m.env...)
			baseline, changed := goEnvCgo(t, real, env)
			if baseline != m.want || changed {
				t.Logf("unchecked: CGO_ENABLED unset selects %s, listed by go env -changed %v; this toolchain's %s direction cannot be checked here",
					baseline, changed, m.mode)
				return
			}
			for _, v := range []string{"yes", "0 ", "0\n", " 1", "true", "01", "false", "00"} {
				if got, _ := goEnvCgo(t, real, append(append([]string(nil), env...), "CGO_ENABLED="+v)); got != baseline {
					t.Errorf("CGO_ENABLED=%q selects %s where unset selects %s: the Go command honours it, "+
						"and --cgo would override a setting without a conflict", v, got, baseline)
				}
			}
		})
	}
}

type cgoTarget struct {
	os, arch, xo, xa string
	pair             bool // xo/xa is a port
}

// cgoHost is the host and a cross GOOS and GOARCH that are ports beside it,
// chosen so that a literal target is never the host itself.
func cgoHost(t *testing.T, real string) cgoTarget {
	t.Helper()
	out, err := exec.Command(real, "env", "GOHOSTOS", "GOHOSTARCH").Output()
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(string(out))
	h := cgoTarget{os: f[0], arch: f[1]}
	if out, err = exec.Command(real, "tool", "dist", "list").Output(); err != nil {
		t.Fatal(err)
	}
	ports := strings.Fields(string(out))
	for _, o := range []string{"linux", "windows", "darwin", "freebsd"} {
		if o != h.os && slices.Contains(ports, o+"/"+h.arch) {
			h.xo = o
			break
		}
	}
	for _, a := range []string{"amd64", "arm64"} {
		if a != h.arch && slices.Contains(ports, h.os+"/"+a) {
			h.xa = a
			break
		}
	}
	if h.xo == "" || h.xa == "" {
		t.Skipf("no cross GOOS or GOARCH beside %s/%s", h.os, h.arch)
	}
	h.pair = slices.Contains(ports, h.xo+"/"+h.xa)
	return h
}

type cgoSelection struct {
	goos, goarch, cgo string
	loads, ring       bool
}

// goSelects is the Go command's own selection and graph for ./cmd/c, in the
// process environment plus extra, run by absolute path so that the logging
// go does not see it.
func goSelects(t *testing.T, real, dir string, extra []string) cgoSelection {
	t.Helper()
	env := append(append(append(os.Environ(), gotool.Offline...), "GOFLAGS=", "GOWORK=off"), extra...)
	cmd := exec.Command(real, "env", "-json", "GOOS", "GOARCH", "CGO_ENABLED")
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go env under %q: %v", extra, err)
	}
	var e struct{ GOOS, GOARCH, CGO_ENABLED string }
	if err := json.Unmarshal(out, &e); err != nil {
		t.Fatal(err)
	}
	s := cgoSelection{goos: e.GOOS, goarch: e.GOARCH, cgo: e.CGO_ENABLED}
	cmd = exec.Command(real, "list", "-deps", "-json", "./cmd/c")
	cmd.Dir, cmd.Env = dir, env
	if out, err = cmd.Output(); err != nil {
		return s
	}
	s.loads = true
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p struct{ ImportPath string }
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		s.ring = s.ring || p.ImportPath == "container/ring"
	}
	return s
}

// goEnvCgo is `go env CGO_ENABLED` under env, and whether `go env -changed`
// lists it.
func goEnvCgo(t *testing.T, real string, env []string) (string, bool) {
	t.Helper()
	var sel, changed map[string]string
	for _, c := range []struct {
		args []string
		into *map[string]string
	}{{[]string{"env", "-json", "CGO_ENABLED"}, &sel}, {[]string{"env", "-changed", "-json"}, &changed}} {
		cmd := exec.Command(real, c.args...)
		cmd.Env = env
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go %v: %v", c.args, err)
		}
		if err := json.Unmarshal(out, c.into); err != nil {
			t.Fatal(err)
		}
	}
	_, listed := changed["CGO_ENABLED"]
	return sel["CGO_ENABLED"], listed
}

func setOrUnset(t *testing.T, key, value, unset string) {
	t.Helper()
	if value == unset {
		t.Setenv(key, "")
		os.Unsetenv(key)
		return
	}
	t.Setenv(key, value)
}

type cgoRecord struct{ cmd, cgo, goos, goarch string }

// cgoTargetLoggingGo is a directory holding only a `go` that appends each
// invocation's subcommand with the CGO_ENABLED, GOOS and GOARCH it received,
// `(unset)` where none, to the returned log, and then runs real. It uses no
// command but its shell's builtins, so it runs with nothing else on PATH.
func cgoTargetLoggingGo(t *testing.T, real string) (dir, log string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the logging go is a shell script")
	}
	dir = t.TempDir()
	log = filepath.Join(t.TempDir(), "log")
	writeFiles(t, dir, map[string]string{"go": "#!/bin/sh\nprintf '%s\\037%s\\037%s\\037%s\\036' \"$1\" \"${CGO_ENABLED-(unset)}\" " +
		"\"${GOOS-(unset)}\" \"${GOARCH-(unset)}\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"})
	if err := os.Chmod(filepath.Join(dir, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, log
}

func cgoTargetRecords(t *testing.T, log string) []cgoRecord {
	t.Helper()
	out, err := os.ReadFile(log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		t.Fatal(err)
	}
	var recs []cgoRecord
	for _, rec := range strings.Split(strings.TrimSuffix(string(out), "\x1e"), "\x1e") {
		if f := strings.Split(rec, "\x1f"); len(f) == 4 {
			recs = append(recs, cgoRecord{f[0], f[1], f[2], f[3]})
		} else {
			t.Fatalf("malformed log record %s", strconv.Quote(rec))
		}
	}
	return recs
}

// cgoCollections splits the log into collections: each begins with its
// `go env` records, and a `go env` after any other command begins the next.
func cgoCollections(recs []cgoRecord) [][]cgoRecord {
	var out [][]cgoRecord
	for i, r := range recs {
		if r.cmd == "env" && (i == 0 || recs[i-1].cmd != "env") {
			out = append(out, nil)
		}
		if len(out) == 0 {
			out = append(out, nil)
		}
		out[len(out)-1] = append(out[len(out)-1], r)
	}
	return out
}
