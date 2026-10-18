package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestWrongTargetInputDoesNotAuthenticate (fixture review 2's
// counterexample at 095b9f8): a checker run made against the wrong target
// document, here the aggregate compared with itself, is internally
// consistent, unchanged with exit 0 and output that is the record of its
// own two inputs. It must not authenticate, and alpha, whose real relation
// is changed, must not be reported unchanged. Read from the command's
// generated tables.
func TestWrongTargetInputDoesNotAuthenticate(t *testing.T) {
	s := fxBaselineSpec()
	agg := s.aggregate("alpha", 3).doc
	f := s.render()
	f.files["comparisons/alpha-01/001/stdout"] = []byte(checkerOutput(agg, agg, "unchanged"))
	f.files["comparisons/alpha-01/001/exit"] = []byte("0\n")
	f.obj(t, "comparisons/alpha-01/001/comparison.json", func(m map[string]any) {
		m["argv"].([]any)[1] = fxStore + "/aggregates/alpha/003/stdout"
		m["outcome"] = "unchanged"
	})
	f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = "unchanged", 0 })
	code, stderr, out := runCommand(t, f)
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(b, "run-target-input", "path", "alpha-01") {
		t.Errorf("no run-target-input/path finding:\n%s", findingsOf(b))
	}
	c := comparisonRowOf(b, "alpha-01")
	if c == nil || c.Outcome != "unauthenticated" || !strings.Contains(c.Authenticated, "run-target-input/path") {
		t.Errorf("alpha-01's comparison %+v", c)
	}
	rp := tsvRowBy(t, tableNamed(t, derivedTables(derivedOf(t, b)), "repositories.tsv"), "repository", "alpha")
	if rp["target_scoping"] != "unscored: alpha-01 comparison not authenticated" || rp["rate"] != "1/2" {
		t.Errorf("repositories.tsv alpha: scoping %q, rate %q; want unscored and the target's own 1/2", rp["target_scoping"], rp["rate"])
	}
}

// warnedSpec is the baseline with alpha-01's document under another
// toolchain than the registered one, go1.26.3 for go1.27.1, its admission
// observation agreeing with the document. scopecheck compares the two
// documents with each other: their toolchains differ, which §14.6 says
// "produces a warning". The registration fixes the toolchain in the
// registered context (fxRegisteredContext, the manifest's "toolchain"), so
// this target is also a registration violation: no admissible pair can
// differ in toolchain under this protocol, and the warning is authenticated
// here on its own, beside the registration rejection.
func warnedSpec() (*fxSpec, *fixture, string) {
	s := fxBaselineSpec()
	t := s.target("alpha-01")
	t.doc["effective_context"].(map[string]any)["toolchain"] = "go1.26.3"
	agg := s.aggregate("alpha", 3).doc
	f := s.render()
	warning := `the documents' toolchains differ, "go1.26.3" and "go1.27.1"; §2.2.2 reports this as a warning, not an incompatibility`
	f.files["comparisons/alpha-01/001/stdout"] = []byte(checkerOutput(t.doc, agg, "changed"))
	return s, f, warning
}

func TestCheckerWarningAuthenticates(t *testing.T) {
	_, f, warning := warnedSpec()
	f.files["comparisons/alpha-01/001/stderr"] = []byte(warningPrefix + warning + "\n")
	f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["scopecheck_warnings"] = []string{warningPrefix + warning} })
	code, stderr, out := runCommand(t, f)
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	// The warning authenticates: no run-stderr or run-warnings finding, the
	// record authenticated, the warning disclosed.
	for _, f := range b.Findings {
		if f.Check == "run-stderr" || f.Check == "run-warnings" {
			t.Errorf("the expected warning fails the run: %+v", f)
		}
	}
	c := comparisonRowOf(b, "alpha-01")
	if c == nil || c.Authenticated != "yes" || c.Warnings != warningsCell([]string{warning}) {
		t.Errorf("alpha-01's comparison %+v; want authenticated with the warning disclosed", c)
	}
	// The registration violation stays rejected: the document's toolchain is
	// not the registered one, a finding, and the target is not counted.
	if !hasFinding(b, "identity-context", "", "alpha-01") || targetRowOf(b, "alpha-01") != nil || c.Outcome != "not_validated" {
		t.Errorf("the registration violation is not rejected: counted %t, outcome %s\n%s", targetRowOf(b, "alpha-01") != nil, c.Outcome, findingsOf(b))
	}
	if !strings.Contains(blocksOf(t, b)["authentication"], "| Checker runs carrying a verified warning | 1 | alpha-01: `"+warning+"` |") {
		t.Errorf("authentication block:\n%s", blocksOf(t, b)["authentication"])
	}
}

func TestUnexpectedStderrFailsAuthentication(t *testing.T) {
	for _, c := range []struct {
		name, stderr string
		recorded     []string
		check        string
		warned       bool
	}{
		{"the warning and a line scopecheck does not write", "%W\ngo: downloading example.com/x v1.0.0\n", []string{"%W"}, "run-stderr", true},
		{"no warning where the toolchains differ", "", nil, "run-stderr", true},
		{"a warning where the toolchains agree", "%W\n", []string{"%W"}, "run-stderr", false},
		{"the warning not recorded", "%W\n", nil, "run-warnings", true},
	} {
		var f *fixture
		var warning string
		if c.warned {
			_, f, warning = warnedSpec()
		} else {
			f = newFixture()
			warning = `the documents' toolchains differ, "go1.26.3" and "go1.27.1"; §2.2.2 reports this as a warning, not an incompatibility`
		}
		w := warningPrefix + warning
		f.files["comparisons/alpha-01/001/stderr"] = []byte(strings.ReplaceAll(c.stderr, "%W", w))
		var recorded []string
		for _, r := range c.recorded {
			recorded = append(recorded, strings.ReplaceAll(r, "%W", w))
		}
		f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["scopecheck_warnings"] = recorded })
		code, stderr, out := runCommand(t, f)
		if code != 1 {
			t.Fatalf("%s: exit %d:\n%s", c.name, code, stderr)
		}
		b, err := readBase(out)
		if err != nil {
			t.Fatal(err)
		}
		cr := comparisonRowOf(b, "alpha-01")
		if !hasFinding(b, c.check, "", "alpha-01") || cr == nil || !strings.Contains(cr.Authenticated, c.check+"/") {
			t.Errorf("%s: comparison %+v; want a %s finding and no authentication\n%s", c.name, cr, c.check, findingsOf(b))
		}
		// A failed run discloses no warning (code review 3 at 99feb48):
		// what the documents imply is not what the checker printed, and
		// the run's diagnostic is its finding, not checker_warnings.
		if cr != nil && cr.Warnings != "" {
			t.Errorf("%s: a run that did not authenticate discloses warnings %q", c.name, cr.Warnings)
		}
		if strings.Contains(blocksOf(t, b)["authentication"], "| Checker runs carrying a verified warning | 1 |") {
			t.Errorf("%s: the authentication block counts a warning from a run that did not authenticate", c.name)
		}
		if !c.warned && (cr.Outcome != "unauthenticated" || targetRowOf(b, "alpha-01") == nil) {
			t.Errorf("%s: the comparison is %s; the target's own surface counted %t", c.name, cr.Outcome, targetRowOf(b, "alpha-01") != nil)
		}
	}
}

// TestWarningTextIsScopechecks: the warning the report expects is the one
// the checker prints, built from internal/scopecheck and run on the two
// documents of the warned case.
func TestWarningTextIsScopechecks(t *testing.T) {
	_, f, warning := warnedSpec()
	dir := t.TempDir()
	bin := filepath.Join(dir, "scopecheck")
	build := exec.Command("go", "build", "-o", bin, "./internal/scopecheck")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building scopecheck: %v\n%s", err, out)
	}
	tdoc, adoc := filepath.Join(dir, "target.json"), filepath.Join(dir, "aggregate.json")
	if err := os.WriteFile(tdoc, f.files["attempts/alpha-01/001/stdout"], 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(adoc, f.files["aggregates/alpha/003/stdout"], 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	run := exec.Command(bin, tdoc, adoc)
	run.Stdout, run.Stderr = &stdout, &stderr
	_ = run.Run()
	if got := stderr.String(); got != warningPrefix+warning+"\n" {
		t.Errorf("scopecheck's stderr %q, want %q", got, warningPrefix+warning+"\n")
	}
	td, err := parseDoc(f.files["attempts/alpha-01/001/stdout"])
	if err != nil {
		t.Fatal(err)
	}
	ad, err := parseDoc(f.files["aggregates/alpha/003/stdout"])
	if err != nil {
		t.Fatal(err)
	}
	if got := expectedWarnings(td, ad); len(got) != 1 || got[0] != warning {
		t.Errorf("expectedWarnings %q, want %q", got, warning)
	}
	if want, _, _, _ := expectedOutput(td, ad); stdout.String() != want {
		t.Errorf("scopecheck's stdout differs from the report's recomputation:\n%s\nwant\n%s", stdout.String(), want)
	}
	if same := expectedWarnings(ad, ad); len(same) != 0 {
		t.Errorf("one document compared with itself warns %q", same)
	}
}

// TestWarningsCellIsUnambiguous (code review NIT 10 at 99feb48): the
// warning's own text holds "; " and quotation marks; the cell is a JSON
// array, which reads back to exactly the printed warnings.
func TestWarningsCellIsUnambiguous(t *testing.T) {
	ws := []string{`the documents' toolchains differ, "go1.26.3" and "go1.27.1"; §2.2.2 reports this as a warning, not an incompatibility`, "a second; with separators, and \"quotes\""}
	cell := warningsCell(ws)
	var back []string
	if err := json.Unmarshal([]byte(cell), &back); err != nil || len(back) != 2 || back[0] != ws[0] || back[1] != ws[1] {
		t.Errorf("%q reads back as %q (%v)", cell, back, err)
	}
	enc, ok := decodeCell(encodeCell(cell))
	if !ok || enc != cell {
		t.Errorf("the cell does not survive the table encoding: %q", enc)
	}
}
