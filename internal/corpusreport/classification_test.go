package main

import (
	"strconv"
	"strings"
	"testing"
)

// TestCheckerFailureClassification (code review C-3 and N-4 at 2b52978):
// the report classifies each run as the accepted runner does, from its exit
// status, output and standard error, and holds both recorded outcomes to
// that classification. A verdict exit whose last line is not its verdict is
// a checker failure: recorded as the runner records one, it authenticates
// as a record of no comparison and is never scored; recorded as the verdict,
// it does not authenticate. A recorded failure whose output establishes a
// verdict does not authenticate either, and an outcome naming exit 23 is no
// record of exit 2.
func TestCheckerFailureClassification(t *testing.T) {
	rec, cmp := "comparisons/alpha-01/001/comparison.json", "sessions/"+sCompare+"/comparisons.json"
	set := func(exit int, stdout, outcome string) func(t *testing.T, f *fixture) {
		return func(t *testing.T, f *fixture) {
			if stdout != "-" {
				f.files["comparisons/alpha-01/001/stdout"] = []byte(stdout)
			}
			f.files["comparisons/alpha-01/001/exit"] = []byte(strconv.Itoa(exit) + "\n")
			f.obj(t, rec, func(m map[string]any) { m["outcome"] = outcome })
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = outcome, exit })
		}
	}
	for _, c := range []struct {
		name    string
		edit    func(t *testing.T, f *fixture)
		outcome string // comparisons.tsv
		label   string // its authenticated cell, or a finding it names
	}{
		{"truncated output at exit 1, recorded as the runner's failure", set(1, "truncated\n", "checker_failure: exit 1 "), "checker_failure", "yes"},
		{"truncated output at exit 0, recorded as the runner's failure", set(0, "truncated\n", "checker_failure: exit 0 "), "checker_failure", "yes"},
		{"truncated output at exit 3, recorded as the runner's failure", set(3, "truncated\n", "checker_failure: exit 3 "), "checker_failure", "yes"},
		{"truncated output at exit 1, recorded as the verdict", set(1, "truncated\n", "changed"), "unauthenticated", "run-last-line/mismatch"},
		{"a recorded failure whose output establishes the verdict", set(1, "-", "checker_failure: exit 1 "), "unauthenticated", "run-outcome/mismatch"},
		{"output at exit 2, recorded as the runner's failure", set(2, "truncated\n", "checker_failure: exit 2 "), "checker_failure", "yes"},
		{"output at exit 2, recorded as a failure of exit 23", set(2, "truncated\n", "checker_failure: exit 23 "), "unauthenticated", "run-failure/exit"},
		{"output at exit 2, recorded with a start error a started process has none of", set(2, "truncated\n", "checker_failure: exit 2 scopecheck: internal error"), "unauthenticated", "run-failure/exit"},
		// Exit -1 is the runner's for a process that could not be started,
		// with its start error after "exit -1 ", and for one a signal
		// terminated, with none (semantic S3, code and fixture F1 at
		// 81ccf7c); the record keeps no start error to tell them apart.
		{"a process not started, with its start error", set(-1, "", "checker_failure: exit -1 fork/exec scopecheck: no such file"), "checker_failure", "yes"},
		{"a process a signal terminated, with no start error", set(-1, "partial\n", "checker_failure: exit -1 "), "checker_failure", "yes"},
		{"exit -1 recorded under another exit", set(-1, "", "checker_failure: exit 1 "), "unauthenticated", "run-failure/exit"},
		{"exit -1 recorded as a verdict", set(-1, "", "changed"), "unauthenticated", "run-exit-verdict/unknown"},
	} {
		f := newFixture()
		c.edit(t, f)
		code, stderr, out := runCommand(t, f)
		if code != 0 && code != 1 {
			t.Fatalf("%s: exit %d:\n%s", c.name, code, stderr)
		}
		b, err := readBase(out)
		if err != nil {
			t.Fatal(err)
		}
		cr := comparisonRowOf(b, "alpha-01")
		switch {
		case cr == nil || cr.Outcome != c.outcome:
			t.Errorf("%s: alpha-01's comparison %+v; want %s", c.name, cr, c.outcome)
		case c.label == "yes" && (cr.Authenticated != "yes" || code != 0 || cr.PairsTarget != noValue):
			t.Errorf("%s: alpha-01's comparison %+v, exit %d; want an authenticated record of no comparison\n%s", c.name, cr, code, findingsOf(b))
		case c.label != "yes" && (!strings.Contains(cr.Authenticated, c.label) || code != 1):
			t.Errorf("%s: alpha-01's label %q, exit %d; want %s\n%s", c.name, cr.Authenticated, code, c.label, findingsOf(b))
		}
		// Never scored: alpha's boolean names the failure or the missing
		// authentication, never changed or unchanged.
		if r := repoNamed(t, derivedOf(t, b), "alpha"); !strings.HasPrefix(r.Scoping, "unscored: alpha-01 ") {
			t.Errorf("%s: alpha's boolean %q", c.name, r.Scoping)
		}
	}
}
