package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The command's own exits on fixture stores: what a caller of the binary
// sees.

// runCommand writes the fixture's store as an archive and its records under
// a module root, and runs the command's first form on them. The archive's
// digest passed is its own unless sum is given.
func runCommand(t *testing.T, f *fixture, extra ...string) (code int, stderr string, out string) {
	t.Helper()
	root := t.TempDir()
	write := func(rel string, b []byte) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(collectionRecord, []byte(f.collection))
	write(registrationRecord, []byte(f.registration))
	write(committedManifest, f.options().CommittedManifest)
	tarball := f.tarball(t)
	write("store.tar.gz", tarball)
	sum := sha256.Sum256(tarball)
	out = filepath.Join(t.TempDir(), "out")
	var buf bytes.Buffer
	args := []string{"-archive", filepath.Join(root, "store.tar.gz"), "-sha256", hex.EncodeToString(sum[:]),
		"-tools-commit", fxCommit, "-admission-session", f.admitSession, "-comparison-session", f.compareSession,
		"-root", root, "-out", out}
	code = run(append(args, extra...), &buf)
	return code, buf.String(), out
}

// runRaw runs the command on raw archive bytes under the baseline's records.
func runRaw(t *testing.T, archive []byte) (int, string, string) {
	t.Helper()
	f := newFixture()
	root := t.TempDir()
	write := func(rel string, b []byte) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(collectionRecord, []byte(f.collection))
	write(registrationRecord, []byte(f.registration))
	write(committedManifest, f.options().CommittedManifest)
	write("store.tar.gz", archive)
	sum := sha256.Sum256(archive)
	out := filepath.Join(t.TempDir(), "out")
	var buf bytes.Buffer
	code := run([]string{"-archive", filepath.Join(root, "store.tar.gz"), "-sha256", hex.EncodeToString(sum[:]),
		"-tools-commit", fxCommit, "-admission-session", f.admitSession, "-comparison-session", f.compareSession,
		"-root", root, "-out", out}, &buf)
	return code, buf.String(), out
}

// TestMalformedInputIsRefusedCleanly (plan §5): malformed archive input is
// refused with exit 2, nothing written, a diagnostic naming the condition,
// and no panic text.
func TestMalformedInputIsRefusedCleanly(t *testing.T) {
	if code, stderr, _ := runCommand(t, newFixture()); code != 0 {
		t.Fatalf("the baseline exits %d:\n%s", code, stderr)
	}
	type tc struct {
		name  string
		edit  func(f *fixture)
		raw   func(t *testing.T) []byte
		names string // what the diagnostic must name
	}
	full := newFixture().tarball(t)
	cases := []tc{
		{name: "truncated gzip", raw: func(t *testing.T) []byte { return full[:len(full)/2] }, names: "archive/"},
		{name: "not a tar", raw: func(t *testing.T) []byte { return []byte("not an archive at all") }, names: "archive/gzip"},
		{name: "absolute member", raw: func(t *testing.T) []byte {
			f := newFixture()
			f.files["/etc/passwd"] = []byte("x")
			return tarballWithNames(t, f, map[string]string{"/etc/passwd": "/etc/passwd"})
		}, names: "archive/absolute"},
		{name: "duplicate member", raw: func(t *testing.T) []byte {
			return tarballDuplicate(t, newFixture(), "attempts/alpha-01/001/exit")
		}, names: "archive/duplicate"},
		{name: "member outside the top directory", raw: func(t *testing.T) []byte {
			f := newFixture()
			f.files["x"] = []byte("x")
			return tarballWithNames(t, f, map[string]string{"x": "other/x"})
		}, names: "archive/two-tops"},
		{name: "empty admission.json", edit: func(f *fixture) { f.files["sessions/"+sAdmit+"/admission.json"] = nil }, names: "admission-json/parse"},
		{name: "trailing JSON", edit: func(f *fixture) {
			f.files["sessions/"+sAdmit+"/admission.json"] = append(f.files["sessions/"+sAdmit+"/admission.json"], []byte("{}")...)
		}, names: "strict/trailing"},
		{name: "missing field", edit: func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { delete(m, "surface") })
		}, names: "document/surface"},
		{name: "mistyped field", edit: func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["exit"] = "zero" })
		}, names: "attempt-json/parse"},
		{name: "unknown key", edit: func(f *fixture) {
			f.obj(t, "sessions/"+sAdmit+"/session.json", func(m map[string]any) { m["surprise"] = 1 })
		}, names: "session-json/parse"},
		{name: "short admission.tsv row", edit: func(f *fixture) {
			f.files["sessions/"+sAdmit+"/admission.tsv"] = []byte("target\tattempt\tstatus\tconfigured\tgates\nalpha-01\talpha-01/001\n")
		}, names: "admission-tsv/cells"},
		{name: "empty exit file", edit: func(f *fixture) { f.files["comparisons/alpha-01/001/exit"] = nil }, names: "run-exit-file"},
		{name: "duplicate roots", edit: func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) {
				s := m["surface"].(map[string]any)
				roots := s["roots"].([]any)
				s["roots"] = append(roots, roots[0])
			})
		}, names: "document/root-duplicate"},
		{name: "non-UTF-8 bytes", edit: func(f *fixture) {
			f.files["sessions/"+sAdmit+"/comparisons.json"] = []byte{0xff, 0xfe, '{'}
			f.files["sessions/"+sCompare+"/comparisons.json"] = []byte{0xff, 0xfe, '{'}
		}, names: "comparison-json/parse"},
		{name: "missing session member", edit: func(f *fixture) { delete(f.files, "sessions/"+sAdmit+"/session-end.json") }, names: "archive/missing"},
		{name: "manifest target naming no repository", edit: func(f *fixture) {
			f.manifests(t, func(m map[string]any) { m["targets"].([]any)[1].(map[string]any)["repository"] = "zeta" })
		}, names: "fatal/target-repository"},
		{name: "wrong archive digest", raw: nil, names: "archive/digest"},
	}
	for _, c := range cases {
		var code int
		var stderr, out string
		switch {
		case c.name == "wrong archive digest":
			f := newFixture()
			code, stderr, out = runCommand(t, f, "-sha256", strings.Repeat("0", 64))
		case c.raw != nil:
			code, stderr, out = runRaw(t, c.raw(t))
		default:
			f := newFixture()
			c.edit(f)
			code, stderr, out = runCommand(t, f)
		}
		if code != 2 {
			t.Errorf("%s: exit %d, want 2:\n%s", c.name, code, stderr)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("%s: the refused run wrote %s", c.name, out)
		}
		if !strings.Contains(stderr, c.names) {
			t.Errorf("%s: the diagnostic does not name %s:\n%s", c.name, c.names, stderr)
		}
		if strings.Contains(stderr, "panic") || strings.Contains(stderr, "goroutine") {
			t.Errorf("%s: the diagnostic carries panic text:\n%s", c.name, stderr)
		}
	}
	// The entry guard: a panic below run is exit 2 with a diagnostic.
	var buf bytes.Buffer
	if code := run([]string{"-check", "-root", "\x00"}, &buf); code != 2 || strings.Contains(buf.String(), "goroutine") {
		t.Errorf("a refused root exits %d: %s", code, buf.String())
	}
}

// TestFindingsExitOne: a store with a discrepancy is written, with the
// finding in findings.tsv and on standard error, exit 1.
func TestFindingsExitOne(t *testing.T) {
	f := newFixture()
	f.obj(t, "attempts/beta-02/001/attempt.json", func(m map[string]any) { m["purpose"] = "oops" })
	code, stderr, out := runCommand(t, f)
	if code != 1 || !strings.Contains(stderr, "attempt-purpose") {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := os.ReadFile(filepath.Join(out, "findings.tsv"))
	if err != nil || !strings.Contains(string(b), "attempt-purpose\tunknown") {
		t.Fatalf("findings.tsv: %v\n%s", err, b)
	}
	// What was written reads back under the contract.
	if _, err := readBase(out); err != nil {
		t.Fatalf("the written tables are refused: %v", err)
	}
}
