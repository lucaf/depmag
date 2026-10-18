package main

import (
	"strings"
	"testing"
)

// Propagation: a finding makes the evidence its check is about not an
// input, and through it exactly the calculations that read that evidence
// (pipeline.go). These cases are the code review's C6 and the fixture
// review's F1 counterexamples at 254b408: findings discovered after a
// target's own checks, during the session, configuration and comparison
// checks, must leave no dependent figure counted, and must not touch
// independent ones.

func aggregateUnderOf(b *Base, repo, config string) *AggregateRow {
	for i := range b.Aggregates {
		if b.Aggregates[i].Repository == repo && b.Aggregates[i].Config == config {
			return &b.Aggregates[i]
		}
	}
	return nil
}

// TestLateComparisonFindingsAffectOnlyTheComparison: a comparison finding,
// discovered after the target's surface was checked, takes the comparison
// out of the boolean and leaves the target's surface, its co-ownership
// figures and every other comparison as they were.
func TestLateComparisonFindingsAffectOnlyTheComparison(t *testing.T) {
	cmp := "sessions/" + sCompare + "/comparisons.json"
	for _, c := range []struct {
		name, target, check string
		edit                func(f *fixture)
	}{
		// The fixture review's F1 probe, each of its six cases.
		{"a ratio the documents do not give", "delta-05", "comparison-ratio", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["ratio"] = "9/9" })
		}},
		{"a second checker record", "delta-05", "comparison-records", func(f *fixture) {
			f.copyDir("comparisons/delta-05/001", "comparisons/delta-05/002")
		}},
		{"a disposition made under another admission", "delta-05", "comparison-admission", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["admission"] = "final_exclusion" })
		}},
		{"an aggregate status recorded unavailable", "delta-05", "comparison-pairing", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["aggregate"].(map[string]any)["status"] = "unavailable" })
		}},
		{"an aggregate of another repository", "alpha-01", "comparison-aggregate-repository", func(f *fixture) {
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["aggregate"].(map[string]any)["repository"] = "delta" })
		}},
		{"two dispositions for one target", "alpha-01", "comparison-dup", func(f *fixture) {
			f.edit(t, cmp, func(v any) any {
				l := v.([]any)
				for _, e := range l {
					if e.(map[string]any)["target"] == "alpha-01" {
						cp := map[string]any{}
						for k, x := range e.(map[string]any) {
							cp[k] = x
						}
						cp["outcome"] = "unchanged"
						return append([]any{cp}, l...)
					}
				}
				return l
			})
		}},
		{"a disposition pairing another aggregate", "delta-05", "comparison-pairing", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["aggregate"].(map[string]any)["attempt"] = "delta/001" })
		}},
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, "", c.target) {
			t.Fatalf("%s: no %s finding:\n%s", c.name, c.check, findingsOf(b))
		}
		if targetRowOf(b, c.target) == nil {
			t.Errorf("%s: a comparison finding took %s's surface out of the count", c.name, c.target)
		}
		cr := comparisonRowOf(b, c.target)
		if cr == nil || cr.Outcome != "unauthenticated" || !strings.Contains(cr.Authenticated, c.check+"/") {
			t.Errorf("%s: %s's comparison %+v; want unauthenticated, naming %s", c.name, c.target, cr, c.check)
		}
		if other := comparisonRowOf(b, "delta-06"); other == nil || other.Outcome != "unchanged" || other.Authenticated != "yes" {
			t.Errorf("%s: delta-06's independent comparison %+v", c.name, other)
		}
		repo := c.target[:strings.LastIndex(c.target, "-")]
		r := repoNamed(t, derivedOf(t, b), repo)
		if r.Rate == nil || r.Scoping != "unscored: "+c.target+" comparison not authenticated" {
			t.Errorf("%s: %s's rate %v, boolean %q", c.name, repo, r.Rate, r.Scoping)
		}
	}
}

// TestConfigurationFindingsAffectItsUsersOnly: a finding on an archived
// configuration, or on the session that archived it, takes out exactly the
// targets whose admitted attempt mounted it; a finding on a configuration
// or session nothing admitted used takes out nothing.
func TestConfigurationFindingsAffectItsUsersOnly(t *testing.T) {
	for _, c := range []struct {
		name  string
		edit  func(f *fixture)
		check string
	}{
		{"its evidence naming another repository", func(f *fixture) {
			f.obj(t, "configs/"+fxDigestC+"/evidence.json", func(m map[string]any) { m["repository"] = "alpha" })
		}, "config-record"},
		{"its configure session's runner bytes", func(f *fixture) {
			f.files["sessions/"+sConfC+"/runner.bin"] = []byte("not the runner")
		}, "session-runner"},
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, "", "") {
			t.Fatalf("%s: no %s finding:\n%s", c.name, c.check, findingsOf(b))
		}
		if m := memberRow(t, b, "cert-manager-03"); targetRowOf(b, "cert-manager-03") != nil || m.Accounting != "not counted: findings on configuration "+fxDigestC {
			t.Errorf("%s: cert-manager-03 counted %t, accounted %q", c.name, targetRowOf(b, "cert-manager-03") != nil, m.Accounting)
		}
		for _, id := range []string{"alpha-01", "beta-02", "delta-05", "delta-06"} {
			if targetRowOf(b, id) == nil {
				t.Errorf("%s: %s, which did not mount the configuration, is not counted: %q", c.name, id, memberRow(t, b, id).Accounting)
			}
		}
	}
	// A configure session no admitted attempt's configuration came from.
	f := newFixture()
	f.files["sessions/"+sConfZ+"/runner.bin"] = []byte("not the runner")
	b := f.build(t)
	if !hasFinding(b, "session-runner", "", sConfZ) {
		t.Fatalf("no session-runner finding on %s:\n%s", sConfZ, findingsOf(b))
	}
	for _, id := range []string{"alpha-01", "beta-02", "cert-manager-03", "delta-05", "delta-06"} {
		if targetRowOf(b, id) == nil {
			t.Errorf("an unrelated configure session's finding took %s out of the count: %q", id, memberRow(t, b, id).Accounting)
		}
	}
	if c := comparisonRowOf(b, "alpha-01"); c.Outcome != "changed" {
		t.Errorf("alpha-01's comparison %+v", c)
	}
}

// TestSessionFindingsAffectWhatRanInIt: a finding on the session an
// attempt ran in takes out the targets admitted from it; a finding on the
// comparison session takes out every comparison and no surface.
func TestSessionFindingsAffectWhatRanInIt(t *testing.T) {
	f := newFixture()
	f.files["sessions/"+sCollect+"/runner.bin"] = []byte("not the runner")
	b := f.build(t)
	for _, id := range []string{"alpha-01", "beta-02", "delta-05", "delta-06"} {
		if targetRowOf(b, id) != nil || memberRow(t, b, id).Accounting != "not counted: findings on session "+sCollect {
			t.Errorf("%s, run in %s, counted %t, accounted %q", id, sCollect, targetRowOf(b, id) != nil, memberRow(t, b, id).Accounting)
		}
	}
	f = newFixture()
	f.files["sessions/"+sCompare+"/runner.bin"] = []byte("not the runner")
	b = f.build(t)
	for _, id := range []string{"alpha-01", "delta-05", "delta-06"} {
		if targetRowOf(b, id) == nil {
			t.Errorf("a comparison session finding took %s's surface out of the count", id)
		}
		if c := comparisonRowOf(b, id); c == nil || c.Outcome != "unauthenticated" {
			t.Errorf("%s's comparison under a comparison session finding: %+v", id, c)
		}
	}
	d := derivedOf(t, b)
	if r := repoNamed(t, d, "alpha"); r.Rate == nil || !strings.HasPrefix(r.Scoping, "unscored: alpha-01 comparison not authenticated") {
		t.Errorf("alpha: rate %v, boolean %q", r.Rate, r.Scoping)
	}
}

// TestTwoAggregateConfigurationsOneFails: delta's targets pair under two
// configurations, delta-05 under E with delta/003 and delta-06 under none
// with delta/002. delta/003 failing its context check leaves delta-05's
// comparison unavailable and its surface counted, and delta-06's aggregate
// and comparison untouched.
func TestTwoAggregateConfigurationsOneFails(t *testing.T) {
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	s := fxBaselineSpec()
	d5 := s.target("delta-05")
	d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
	f := s.render()
	if b := f.build(t); len(b.Findings) != 0 {
		t.Fatalf("the two-configuration baseline has findings:\n%s", findingsOf(b))
	}
	f.obj(t, "aggregates/delta/003/stdout", func(m map[string]any) { m["effective_context"].(map[string]any)["goos"] = "windows" })
	b := f.build(t)
	if a := aggregateUnderOf(b, "delta", fxDigestE); a == nil || a.Status != "unavailable" || !strings.HasPrefix(a.Why, "the paired attempt delta/003 fails validation") {
		t.Errorf("delta's aggregate under E: %+v", a)
	}
	if a := aggregateUnderOf(b, "delta", "none"); a == nil || a.Status != "available" || a.Attempt != "delta/002" {
		t.Errorf("delta's aggregate under none: %+v", a)
	}
	if c := comparisonRowOf(b, "delta-05"); c == nil || c.Outcome != "unavailable" || targetRowOf(b, "delta-05") == nil {
		t.Errorf("delta-05: comparison %+v, counted %t", c, targetRowOf(b, "delta-05") != nil)
	}
	if c := comparisonRowOf(b, "delta-06"); c == nil || c.Outcome != "unchanged" || c.AggregateAttempt != "delta/002" {
		t.Errorf("delta-06's comparison %+v", c)
	}
	r := repoNamed(t, derivedOf(t, b), "delta")
	if r.Rate == nil || r.Scoping != "unscored: delta-05 no validated aggregate" {
		t.Errorf("delta: rate %v, boolean %q", r.Rate, r.Scoping)
	}
}

// TestRefusalAndCheckerFailureAreOutcomes (code review C2): an
// authenticated refusal and an authenticated checker failure are each an
// outcome of their own, with their record, never a verdict, and the
// repository is unscored naming them.
func TestRefusalAndCheckerFailureAreOutcomes(t *testing.T) {
	stderr := "scopecheck: refused: the aggregate is not a superset\nscopecheck:   {\nscopecheck:     \"why\":\t\"indented\"\nscopecheck:   }\n"
	for _, c := range []struct {
		name, outcome, accounting, cause string
		edit                             func(f *fixture)
	}{
		{"a refusal", "refused", "checker run: refused, no comparison made", "refused by the checker", func(f *fixture) {
			out := "refused: " + strings.TrimSpace(stderr)
			f.files["comparisons/alpha-01/001/exit"] = []byte("2\n")
			f.files["comparisons/alpha-01/001/stdout"] = nil
			f.files["comparisons/alpha-01/001/stderr"] = []byte(stderr)
			f.obj(t, "comparisons/alpha-01/001/comparison.json", func(m map[string]any) { m["outcome"] = out })
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = out, 2 })
		}},
		// The runner records a started process's failure as
		// "checker_failure: exit N " and an empty start error
		// (internal/corpusownership/store.go, execReal), whatever the
		// process printed.
		{"a checker failure", "checker_failure", "checker run: failed, no comparison made", "checker failure", func(f *fixture) {
			out := "checker_failure: exit 4 "
			f.files["comparisons/alpha-01/001/exit"] = []byte("4\n")
			f.files["comparisons/alpha-01/001/stdout"] = nil
			f.files["comparisons/alpha-01/001/stderr"] = []byte("scopecheck: internal error\n")
			f.obj(t, "comparisons/alpha-01/001/comparison.json", func(m map[string]any) { m["outcome"] = out })
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = out, 4 })
		}},
	} {
		f := newFixture()
		c.edit(f)
		code, errs, out := runCommand(t, f)
		if code != 0 {
			t.Fatalf("%s: exit %d:\n%s", c.name, code, errs)
		}
		back, err := readBase(out)
		if err != nil {
			t.Fatalf("%s: the written tables do not read back: %v", c.name, err)
		}
		cr := comparisonRowOf(back, "alpha-01")
		if cr == nil || cr.Outcome != c.outcome || cr.Authenticated != "yes" || cr.Record == "-" || cr.PairsTarget != noValue {
			t.Errorf("%s: alpha-01's comparison %+v", c.name, cr)
		}
		if m := memberRow(t, back, "alpha-01"); m.Accounting != c.accounting || targetRowOf(back, "alpha-01") == nil {
			t.Errorf("%s: alpha-01 accounted %q", c.name, m.Accounting)
		}
		if r := repoNamed(t, derivedOf(t, back), "alpha"); r.Scoping != "unscored: alpha-01 "+c.cause || r.Rate == nil {
			t.Errorf("%s: alpha boolean %q rate %v", c.name, r.Scoping, r.Rate)
		}
	}
}

// TestFreeTextIsEncodedNotStripped (code review C5): archived free text
// holding tabs, newlines and indented JSON reaches its cell encoded, reads
// back whole, and never reaches the panic guard; the finding lines on
// standard error stay one line each.
func TestFreeTextIsEncodedNotStripped(t *testing.T) {
	reason := "configured rerun:\n\t{\n\t  \"why\": \"a local module\\\\path\"\n\t}"
	f := newFixture()
	f.obj(t, "attempts/cert-manager-03/002/attempt.json", func(m map[string]any) { m["reason"] = reason })
	f.obj(t, "attempts/beta-02/001/attempt.json", func(m map[string]any) { m["purpose"] = "line one\nline\ttwo" })
	code, errs, out := runCommand(t, f)
	if code != 1 || strings.Contains(errs, "internal error") {
		t.Fatalf("exit %d:\n%s", code, errs)
	}
	for _, l := range strings.Split(strings.TrimSuffix(errs, "\n"), "\n") {
		if !strings.HasPrefix(l, "corpusreport: finding: ") {
			t.Errorf("a finding broke across lines: %q", l)
		}
	}
	back, err := readBase(out)
	if err != nil {
		t.Fatalf("the written tables do not read back: %v", err)
	}
	for _, a := range back.Attempts {
		if a.Attempt == "cert-manager-03/002" && a.Reason != reason {
			t.Errorf("the reason read back as %q, want %q", a.Reason, reason)
		}
	}
	if !hasFinding(back, "attempt-purpose", "unknown", "attempts/beta-02/001") {
		t.Errorf("the purpose finding is lost:\n%s", findingsOf(back))
	}
	// A restricted column holds no free text: the purpose cell is "other",
	// and the finding carries the purpose verbatim.
	for _, a := range back.Attempts {
		if a.Attempt == "beta-02/001" && a.Purpose != "other" {
			t.Errorf("beta-02/001's purpose cell is %q", a.Purpose)
		}
	}
	for _, f := range back.Findings {
		if f.Check == "attempt-purpose" && f.Condition == "unknown" && f.Detail != `purpose "line one\nline\ttwo" is not one of the runner's three` {
			t.Errorf("the purpose's detail lost its text: %q", f.Detail)
		}
	}
}

// TestModuleDecidedByTwoRules (code review C1): a module two assertions
// decide is one entry, its rules joined by " + ", read back whole.
func TestModuleDecidedByTwoRules(t *testing.T) {
	m := DocModule{Module: "example.com/m", Rules: []Rule{{Class: "first_party", Pattern: "example.com/m"}, {Class: "first_party", Pattern: "example.com/m/..."}}}
	got := moduleProvenance(m)
	if got != "example.com/m <- example.com/m -> first_party + example.com/m/... -> first_party" {
		t.Fatalf("provenance %q", got)
	}
	tables := baseTables(hwSpec().render().build(t))
	back, err := baseFromTables(editTables(t, tables, one("configurations.tsv", "target", "delta-05",
		map[string]string{"modules_decided_by_assertion": got + ";example.com/n <- example.com/n -> external"})))
	if err != nil {
		t.Fatalf("a two-rule module is refused: %v", err)
	}
	for _, c := range back.Configurations {
		if c.Target == "delta-05" && (len(c.AssertedModules) != 2 || c.AssertedModules[0] != got) {
			t.Errorf("read back as %q", c.AssertedModules)
		}
	}
}

// TestCopyIntegrityWithPopulatedHashes (fixture review F9): the
// disposable copy's recorded hashes, before and after, are the manifest's
// integrity files file for file, with populated maps as Rook's archive
// records them (go.work, go.mod, pkg/apis/go.mod). Each branch that
// differs is a finding on that attempt alone: a changed value after, a
// file missing before, a file the manifest does not list, the runner's ok
// flag false. A target attempt's finding takes out that target; an
// aggregate attempt's, that aggregate, and the target's surface stays.
func TestCopyIntegrityWithPopulatedHashes(t *testing.T) {
	files := map[string]string{"go.work": strings.Repeat("a", 64), "go.mod": strings.Repeat("b", 64), "pkg/apis/go.mod": strings.Repeat("c", 64)}
	populated := func() *fixture {
		s := fxBaselineSpec()
		s.repo("alpha").integrity = files
		return s.render()
	}
	if b := populated().build(t); len(b.Findings) != 0 || targetRowOf(b, "alpha-01") == nil {
		t.Fatalf("populated, matching hashes: findings\n%s", findingsOf(b))
	}
	copyOf := func(m map[string]any) map[string]any { return m["copy_integrity"].(map[string]any) }
	for _, c := range []struct {
		name, cond, attempt string
		edit                func(m map[string]any)
	}{
		{"a value changed after", "hashes", "attempts/alpha-01/001", func(m map[string]any) {
			copyOf(m)["after"].(map[string]any)["go.mod"] = strings.Repeat("d", 64)
		}},
		{"a file missing before", "hashes", "attempts/alpha-01/001", func(m map[string]any) {
			delete(copyOf(m)["before"].(map[string]any), "pkg/apis/go.mod")
		}},
		{"a file the manifest does not list", "hashes", "attempts/alpha-01/001", func(m map[string]any) {
			copyOf(m)["before"].(map[string]any)["extra/go.mod"] = strings.Repeat("e", 64)
		}},
		{"the runner's flag false", "not-ok", "attempts/alpha-01/001", func(m map[string]any) { copyOf(m)["ok"] = false }},
		{"no record of the copy", "absent", "attempts/alpha-01/001", func(m map[string]any) { delete(m, "copy_integrity") }},
		{"an aggregate's value changed after", "hashes", "aggregates/alpha/003", func(m map[string]any) {
			copyOf(m)["after"].(map[string]any)["go.work"] = strings.Repeat("f", 64)
		}},
	} {
		f := populated()
		f.obj(t, c.attempt+"/attempt.json", c.edit)
		b := f.build(t)
		if !hasFinding(b, "attempt-copy", c.cond, c.attempt) {
			t.Errorf("%s: no attempt-copy/%s on %s:\n%s", c.name, c.cond, c.attempt, findingsOf(b))
			continue
		}
		// Beside the attempt's own finding, only its stated consequence:
		// an aggregate that pairs with nothing.
		for _, fd := range b.Findings {
			if fd.Check != "attempt-copy" && fd.Check != "comparison-no-aggregate" {
				t.Errorf("%s: a finding beyond the attempt's own: %+v", c.name, fd)
			}
		}
		if strings.HasPrefix(c.attempt, "attempts/") {
			if targetRowOf(b, "alpha-01") != nil || memberRow(t, b, "alpha-01").Accounting != "not counted: findings on its admitted attempt alpha-01/001" {
				t.Errorf("%s: alpha-01 accounted %q", c.name, memberRow(t, b, "alpha-01").Accounting)
			}
		} else {
			if targetRowOf(b, "alpha-01") == nil {
				t.Errorf("%s: an aggregate attempt's finding took alpha-01's surface out", c.name)
			}
			if cr := comparisonRowOf(b, "alpha-01"); cr == nil || cr.Outcome != "unavailable" {
				t.Errorf("%s: alpha-01's comparison %+v", c.name, cr)
			}
		}
		for _, id := range []string{"beta-02", "cert-manager-03", "delta-05", "delta-06"} {
			if targetRowOf(b, id) == nil {
				t.Errorf("%s: %s, never copied, is not counted", c.name, id)
			}
		}
	}
}

// TestRatioStatusPrecedence (fixture review M15, semantic review 3): with
// more than one §14.5 N/A condition, the plan's precedence (§4.3) names
// one: incomplete aggregate ownership, then a zero aggregate surface, then
// a zero target surface. §14.5 states them in another order; the order
// decides only which reason is printed, never whether the ratio is
// defined.
func TestRatioStatusPrecedence(t *testing.T) {
	for _, c := range []struct {
		target int
		agg    AggregateRow
		want   string
	}{
		{0, AggregateRow{OwnershipComplete: "false", ExternalPackages: 0}, "N/A: aggregate ownership incomplete; excluded from the ratio denominator"},
		{0, AggregateRow{OwnershipComplete: "false", ExternalPackages: 5}, "N/A: aggregate ownership incomplete; excluded from the ratio denominator"},
		{0, AggregateRow{OwnershipComplete: "true", ExternalPackages: 0}, "N/A: aggregate has zero external package surface"},
		{0, AggregateRow{OwnershipComplete: "true", ExternalPackages: 5}, "N/A: target has zero external package surface"},
		{3, AggregateRow{OwnershipComplete: "true", ExternalPackages: 5}, "defined"},
	} {
		if got := ratioStatus(c.target, c.agg); got != c.want {
			t.Errorf("target %d, aggregate %+v: %q, want %q", c.target, c.agg, got, c.want)
		}
	}
}

// TestAvailableAggregatesCompareMembers (fixture review M25): the
// registered and the available aggregate lists are compared by member,
// not by count: two lists of two that differ are reported as differing.
func TestAvailableAggregatesCompareMembers(t *testing.T) {
	b := &Base{
		Registration: []RepoMeta{{Repository: "a", Class: "A", Aggregate: ". ./..."}, {Repository: "b", Class: "A", Aggregate: ". ./..."},
			{Repository: "c", Class: "C", Aggregate: "none: class C, the target is already ./..."}},
		Aggregates: []AggregateRow{{Repository: "a", Status: "available", OwnershipComplete: "true"}, {Repository: "b", Status: "unavailable"},
			{Repository: "c", Status: "available", OwnershipComplete: "true"}},
	}
	got := renderBlocks(b, &Derived{})["available-aggregates"]
	if !strings.Contains(got, "the two lists differ: registered but unavailable b; available but unregistered c") {
		t.Errorf("available-aggregates block:\n%s", got)
	}
}

// TestClassDBlockBytesAndUnreadable (fixture review N15c; code review's
// class D presentation finding): the class D block says whether the
// configuration's bytes are archived under its digest, per target, and
// lists an admitted class D target whose attempt is unreadable, with what
// is unknown of it, rather than leaving it out.
func TestClassDBlockBytesAndUnreadable(t *testing.T) {
	f := newFixture()
	f.files["configs/"+fxDigestC+"/config.json"] = append(f.files["configs/"+fxDigestC+"/config.json"], ' ')
	got := blocksOf(t, f.build(t))["class-d"]
	if !strings.Contains(got, "| cert-manager | cert-manager-03 | cert-manager-03/002 | yes | "+fxDigestC[:12]+" | no | not met: no verified active configuration (finding class-d) | no: ") {
		t.Errorf("class-d block with the bytes not archived under the digest:\n%s", got)
	}
	f = newFixture()
	f.obj(t, "attempts/cert-manager-03/002/attempt.json", func(m map[string]any) { m["id"] = "cert-manager-03/009" })
	got = blocksOf(t, f.build(t))["class-d"]
	if !strings.Contains(got, "| cert-manager | cert-manager-03 | - | unknown: no admitted attempt is established | - | - | not established: the target's configuration use is not established | no: unreadable: attempt cert-manager-03/002 (see findings) |") {
		t.Errorf("class-d block with the admitted attempt unreadable:\n%s", got)
	}
}
