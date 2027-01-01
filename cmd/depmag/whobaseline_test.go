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

// whoBaselineOrigins are the origins (§4.8) of the recorded documents
// that have any, by case: ADR-0016's own list (*Protected outputs*),
// written here and not computed from a document under test.
var whoBaselineOrigins = map[string]recordedOrigins{
	"02": {ownerless: "example.com/or/tools", unownedPath: "example.com/or/tools"},
	"03": {ownerless: "example.com/or/tools", unownedPath: "example.com/or/tools"},
	"04": {ownerless: "example.com/or/tools"},
	"05": {unownedPath: "example.com/wi/tools"},
	"09": {ownerless: "example.com/ol/tools", unownedPath: "example.com/ol/tools"},
	"13": {unownedPath: "example.com/lv/l"},
	"15": {ownerless: "example.com/oo/tt", unownedPath: "example.com/oo/tt"},
}

// TestWhoDefaultOutputMatchesTheBaseline is ADR-0007's condition D: "an
// executable comparison that detects an unintended change to default output,
// from independently obtained baseline output". Each invocation in
// testdata/whobaseline/cases.json was run by a binary built from 46452cc,
// before --packages existed, and its exit status, stdout and stderr are
// compared here byte for byte, but for the lines of cases 10, 11 and 14 edited
// on D71 and D19, of cases 09 and 15 edited on ADR-0016, and of cases 01, 07,
// 11, 17 and 18 edited on ADR-0017, which testdata/whobaseline's README
// records, line by line.
//
// The context is held by flags (--goos=linux --goarch=amd64 --cgo=0), so the
// bytes do not follow the host. The invoked toolchain's version, which no
// flag sets, is stored as a placeholder and put back from `go env GOVERSION`
// under GOTOOLCHAIN=local. ADR-0010's producer, which the captures predate, is
// inserted after each title and each `"schema_version": 1,` of an expected
// stdout, read from this binary's build information, and ADR-0011's
// `target_locations`, which they predate too, is inserted after each
// document's `target` as the empty list its inside targets give
// (insertTargetLocations), and ADR-0016's `ownerless_origins`
// and `unowned_path_origins` after the members they follow, with the values
// whoBaselineOrigins states (insertOrigins), and ADR-0018's tool tags and
// GOFIPS140 into every expected stdout, as the Go command gives them for the
// same context (insertToolTags); no output is rewritten.
//
// The expectations protect default-output compatibility only. Memberships,
// projection and order are held by the hand-derived tests, not here. Cases
// 17 and 18 are ADR-0008 AC7's: the default screen and document of a
// complete sole owner with several paths, which --all-paths must leave as
// the build before it printed them, but for the removal condition, whose two
// lines are ADR-0017's.
func TestWhoDefaultOutputMatchesTheBaseline(t *testing.T) {
	inheritNoGoflags(t)
	var m struct {
		Placeholder string `json:"placeholder"`
		Invocations []struct {
			Case   int      `json:"case"`
			Dir    string   `json:"dir"`
			Args   []string `json:"args"`
			Exit   int      `json:"exit"`
			Stdout string   `json:"stdout"`
			Stderr string   `json:"stderr"`
		} `json:"invocations"`
	}
	base, err := filepath.Abs(filepath.Join("testdata", "whobaseline"))
	if err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(filepath.Join(base, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &m); err != nil {
		t.Fatal(err)
	}
	// 18 cases, text and JSON each: ADR-0007 condition D's 16, and the two
	// sole owners with several paths that ADR-0008 AC7 pins.
	if m.Placeholder == "" || len(m.Invocations) != 36 {
		t.Fatalf("cases.json: placeholder %q, %d invocations; want one and 36", m.Placeholder, len(m.Invocations))
	}

	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	version := strings.TrimSpace(string(out))
	if err != nil || version == "" {
		t.Fatalf("go env GOVERSION = %q, %v", version, err)
	}
	producer, build := testBinaryProducer(t), captureBuild(t)
	expected := func(t *testing.T, name string, stdout, document bool) string {
		t.Helper()
		if name == "" {
			return ""
		}
		b, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if n := strings.Count(s, m.Placeholder); stdout && n != 1 || !stdout && n != 0 {
			t.Fatalf("%s holds the placeholder %d times; a stdout holds it once, a stderr never", name, n)
		}
		s = strings.Replace(s, m.Placeholder, version, 1)
		if !stdout {
			return s
		}
		s = mustInsertToolTags(t, name, mustInsertProducer(t, name, s, document, producer), document, build)
		if document {
			s = mustInsertOrigins(t, name, mustInsertTargetLocations(t, name, s), whoBaselineOrigins[name[:2]])
		}
		return s
	}

	for _, inv := range m.Invocations {
		t.Run(inv.Dir+" "+strings.Join(inv.Args, " "), func(t *testing.T) {
			t.Chdir(fixtureDir(t, inv.Dir))
			var stdout, stderr bytes.Buffer
			got := run(inv.Args, &stdout, &stderr)
			if got != inv.Exit {
				t.Errorf("exit %d, baseline %d", got, inv.Exit)
			}
			if want := expected(t, inv.Stdout, true, isDocumentRun(inv.Args)); stdout.String() != want {
				t.Errorf("stdout differs from the baseline's\ngot:\n%s\nbaseline:\n%s", stdout.String(), want)
			}
			if want := expected(t, inv.Stderr, false, false); stderr.String() != want {
				t.Errorf("stderr differs from the baseline's\ngot:\n%s\nbaseline:\n%s", stderr.String(), want)
			}
		})
	}
}
