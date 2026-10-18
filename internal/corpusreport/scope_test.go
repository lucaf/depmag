package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestEveryCheckHasAScope: every check name the command emits has a
// propagation rule (scopeRule), so that no finding falls through to the
// archive-wide default unnoticed. The names are read from the package's
// own source: each literal first argument of bd.find, and the run-* names
// passed through authenticateRun's one indirect call site. A new indirect
// call site fails this test until it is listed here.
func TestEveryCheckHasAScope(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	literal := regexp.MustCompile(`bd\.find\("([a-z0-9-]+)"`)
	indirect := regexp.MustCompile(`bd\.find\([^"]`)
	runName := regexp.MustCompile(`"(run-[a-z-]+)"`)
	names := map[string]bool{}
	var indirectSites []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range literal.FindAllStringSubmatch(string(b), -1) {
			names[m[1]] = true
		}
		for _, line := range strings.Split(string(b), "\n") {
			if indirect.MatchString(line) && !strings.Contains(line, "func (bd *builder) find(") {
				indirectSites = append(indirectSites, f+":"+strings.TrimSpace(line))
			}
		}
		if f == "pipeline.go" {
			for _, m := range runName.FindAllStringSubmatch(string(b), -1) {
				names[m[1]] = true
			}
		}
	}
	if len(indirectSites) != 1 || !strings.HasPrefix(indirectSites[0], "pipeline.go:bd.find(check, cond, \"comparison\", id, format, a...)") {
		t.Errorf("indirect bd.find call sites %q; only authenticateRun's is known", indirectSites)
	}
	if len(names) < 80 {
		t.Fatalf("only %d check names found; the source scan is broken", len(names))
	}
	bd := &builder{opt: Options{AdmitSession: "A", CompareSession: "C"}}
	var missing []string
	for _, n := range sortedSet(names) {
		if _, ok := bd.scopeRule(n, "", ""); !ok {
			missing = append(missing, n)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("checks with no scope rule: %v", missing)
	}
	// The rules that read the condition or the subject.
	for _, c := range []struct {
		check, cond, subject string
		want                 scope
	}{
		{"session-named", "admit-count", "A", scopeAdmission}, {"session-named", "compare-count", "C", scopeCompare},
		{"admission-tsv", "coverage", "A", scopeAdmission}, {"admission-tsv", "configured", "alpha-01", scopeTarget},
		{"attempt-purpose", "sum", "alpha-01", scopeNone}, {"attempt-purpose", "unknown", "attempts/alpha-01/001", scopeAttempt},
		{"no-such-check", "", "", scopeGlobal},
	} {
		if got := bd.scopeOf(c.check, c.cond, c.subject); got != c.want {
			t.Errorf("%s/%s on %s: scope %d, want %d", c.check, c.cond, c.subject, got, c.want)
		}
	}
}
