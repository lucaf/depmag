package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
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
		{name: "not a gzip", raw: func(t *testing.T) []byte { return []byte("not an archive at all") }, names: "archive/gzip"},
		{name: "a gzip that is not a tar", raw: func(t *testing.T) []byte { return gzipped(t, []byte("plain text, compressed, not a tar archive\n")) }, names: "archive/tar"},
		{name: "a parent-directory element inside the store", raw: func(t *testing.T) []byte {
			return tarballWith(t, newFixture(), tarEntry{"store/attempts/../extra.txt", tar.TypeReg, []byte("x")})
		}, names: "archive/parent"},
		{name: "a name both a file and a directory", raw: func(t *testing.T) []byte {
			return tarballWith(t, newFixture(), tarEntry{"store/attempts/alpha-01/001/exit/", tar.TypeDir, nil})
		}, names: "archive/file-and-directory"},
		{name: "a directory listed twice", raw: func(t *testing.T) []byte {
			return tarballWith(t, newFixture(), tarEntry{"store/configs/", tar.TypeDir, nil}, tarEntry{"store/configs/", tar.TypeDir, nil})
		}, names: "archive/duplicate"},
		{name: "a member name with a newline", raw: func(t *testing.T) []byte {
			return tarballWith(t, newFixture(), tarEntry{"store/attempts/al\npha-01/001/exit", tar.TypeReg, []byte("0\n")})
		}, names: "archive/name-bytes"},
		{name: "a symbolic link", raw: func(t *testing.T) []byte {
			return tarballWith(t, newFixture(), tarEntry{"store/attempts/alpha-01/link", tar.TypeSymlink, nil})
		}, names: "archive/not-regular"},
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
		{name: "bytes that are not UTF-8 inside a JSON string", edit: func(f *fixture) {
			b := f.files["attempts/alpha-01/001/attempt.json"]
			f.files["attempts/alpha-01/001/attempt.json"] = bytes.Replace(b, []byte(`"outcome": "document"`), []byte("\"outcome\": \"docu\xffment\""), 1)
		}, names: "archive/utf8"},
		{name: "invalid JSON in comparisons.json", edit: func(f *fixture) {
			f.files["sessions/"+sCompare+"/comparisons.json"] = []byte("{")
		}, names: "comparison-json/parse"},
		{name: "a key named twice in attempt.json", edit: func(f *fixture) {
			b := f.files["attempts/alpha-01/001/attempt.json"]
			f.files["attempts/alpha-01/001/attempt.json"] = bytes.Replace(b, []byte(`"purpose": "configured"`), []byte(`"purpose": "oops", "purpose": "configured"`), 1)
		}, names: "strict/duplicate-key"},
		{name: "a package listed twice in one root row", edit: func(f *fixture) {
			f.obj(t, "attempts/beta-02/001/stdout", func(m map[string]any) {
				r := m["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)
				r["reachable_packages"] = []any{"b/1", "b/1"}
			})
		}, names: "document/package-duplicate"},
		{name: "a store named by a relative path", edit: func(f *fixture) {
			for k := range f.files {
				if strings.HasSuffix(k, "/session.json") {
					f.obj(t, k, func(m map[string]any) { m["args"].([]any)[1] = "store" })
				}
			}
		}, names: "fatal/store-path"},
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
}

// TestPanicGuard: a panic below run is exit 2 with a one-line diagnostic,
// no stack trace. The body is substituted so that the panic is real.
func TestPanicGuard(t *testing.T) {
	saved := runBody
	defer func() { runBody = saved }()
	runBody = func([]string, io.Writer) int { panic("a defect below the command") }
	var buf bytes.Buffer
	code := run(nil, &buf)
	if code != 2 || !strings.Contains(buf.String(), "corpusreport: internal error: a defect below the command") || strings.Contains(buf.String(), "goroutine") {
		t.Errorf("a panic below run exits %d with %q", code, buf.String())
	}
}

// TestGenerateRefusesTablesItsCheckWouldRefuse (code review C3): a store
// whose tables would break the column contract is refused before anything
// is written, so a generate run never leaves tables its own -check
// refuses. A session directory whose name is not a runner session name is
// such a store.
func TestGenerateRefusesTablesItsCheckWouldRefuse(t *testing.T) {
	f := newFixture()
	f.copyDir("sessions/"+sCollect, "sessions/oddname")
	code, stderr, out := runCommand(t, f)
	if code != 2 || !strings.Contains(stderr, "breaks the column contract") {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("the refused run wrote %s", out)
	}
}

// TestRecordWriteFailureIsNamed (code review C7): where the tables are
// written and the record cannot be, the exit is 2 and the diagnostic says
// which was written.
func TestRecordWriteFailureIsNamed(t *testing.T) {
	rec := filepath.Join(t.TempDir(), "R.md")
	doc, err := os.ReadFile(resultsDoc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, doc, 0o444); err != nil {
		t.Fatal(err)
	}
	code, stderr, _ := runCommand(t, newFixture(), "-record", rec)
	if code != 2 || !strings.Contains(stderr, "the tables were written; the record was not") {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
}

// TestCheckWritesNothing: -check refuses -out and -record.
func TestCheckWritesNothing(t *testing.T) {
	for _, extra := range [][]string{{"-out", t.TempDir()}, {"-record", filepath.Join(t.TempDir(), "R.md")}} {
		var buf bytes.Buffer
		if code := run(append([]string{"-check", "-root", moduleRoot}, extra...), &buf); code != 2 || !strings.Contains(buf.String(), "-check writes nothing") {
			t.Errorf("-check %v exits %d: %s", extra, code, buf.String())
		}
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
	// What was written reads back under the contract, and the target with
	// the finding is accounted and not counted.
	back, err := readBase(out)
	if err != nil {
		t.Fatalf("the written tables are refused: %v", err)
	}
	if m := memberRow(t, back, "beta-02"); m.OtherPurpose != 1 || m.Accounting != "not counted: see findings" {
		t.Errorf("beta-02's membership row %+v", m)
	}
	if targetRowOf(back, "beta-02") != nil {
		t.Error("beta-02 is counted though its admitted attempt's purpose is unknown")
	}
	// A finding is rendered once in the findings block, though both the
	// archive's checks and the derivation pass through it.
	d, err := derive(back.Registration, back.Targets, back.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	d.Findings = append(d.Findings, back.Findings...)
	if n := strings.Count(renderBlocks(back, d)["findings"], "| attempt-purpose | unknown |"); n != 1 {
		t.Errorf("the finding is rendered %d times", n)
	}
}
