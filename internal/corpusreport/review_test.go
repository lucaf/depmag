package main

import (
	"strings"
	"testing"
)

// The regression tests added after the reviews of 49069dc. Each names the
// review finding it holds closed; every expected value is written here by
// hand.

func blocksOf(t *testing.T, b *Base) map[string]string {
	t.Helper()
	d, err := deriveBase(b)
	if err != nil {
		t.Fatal(err)
	}
	return renderBlocks(b, d)
}

func derivedOf(t *testing.T, b *Base) *Derived {
	t.Helper()
	d, err := deriveBase(b)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestVerdictIsTheExitStatus (code review C1, fixture review C5): the
// verdict counted is the exit status's, read only from a run that
// authenticates. A run that does not is `unauthenticated`: no verdict, its
// repository never scored from it and never counted unchanged.
func TestVerdictIsTheExitStatus(t *testing.T) {
	b := newFixture().build(t)
	if c := comparisonRowOf(b, "alpha-01"); c.Outcome != "changed" || c.Exit != "1" || c.Authenticated != "yes" {
		t.Fatalf("the baseline's alpha-01 comparison %+v", c)
	}
	setLastLine := func(f *fixture, verdict string) {
		lines := strings.Split(strings.TrimSuffix(string(f.files["comparisons/alpha-01/001/stdout"]), "\n"), "\n")
		lines[len(lines)-1] = "verdict\t" + verdict
		f.files["comparisons/alpha-01/001/stdout"] = []byte(strings.Join(lines, "\n") + "\n")
	}
	for _, c := range []struct {
		name, check string
		edit        func(f *fixture)
	}{
		{"comparisons.json's outcome disagreeing with the exit", "run-outcome", func(f *fixture) {
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"] = "unchanged" })
		}},
		{"an exit and last line saying unchanged where the documents differ", "run-output", func(f *fixture) {
			f.files["comparisons/alpha-01/001/exit"] = []byte("0\n")
			setLastLine(f, "unchanged")
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["scopecheck_exit"] = 0 })
		}},
		{"an exit status that is no verdict", "run-exit-verdict", func(f *fixture) {
			f.files["comparisons/alpha-01/001/exit"] = []byte("2\n")
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["scopecheck_exit"] = 2 })
		}},
		{"a record outside the store", "run-record", func(f *fixture) {
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["record"] = "/elsewhere/comparisons/alpha-01/001" })
		}},
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, "", "alpha-01") {
			t.Errorf("%s: no %s finding:\n%s", c.name, c.check, findingsOf(b))
		}
		row := comparisonRowOf(b, "alpha-01")
		if row == nil || row.Outcome != "unauthenticated" || !strings.HasPrefix(row.Authenticated, "no: ") {
			t.Errorf("%s: alpha-01's comparison %+v; want unauthenticated", c.name, row)
			continue
		}
		d := derivedOf(t, b)
		if r := repoNamed(t, d, "alpha"); r.Scoping != "unscored: alpha-01 comparison not authenticated" || r.ScopingScored != 0 || r.ScopingChanged != 0 {
			t.Errorf("%s: alpha scored %q (%d scored, %d changed) from an unauthenticated run", c.name, r.Scoping, r.ScopingScored, r.ScopingChanged)
		}
		for _, cr := range d.Criteria {
			if cr.Stratum == "application" && cr.Criterion == "target scoping changes attribution" && !strings.Contains(cr.Excluded, "alpha (unscored: alpha-01 comparison not authenticated)") {
				t.Errorf("%s: the criterion does not exclude alpha by name: %+v", c.name, cr)
			}
		}
	}
}

// TestFailedChecksAreNotCounted (code review C1, fixture review C5): a
// target that any check finds against, or whose admitted attempt any check
// finds against, is reported and not counted, with the cause named; it
// stays in the accounting as runner-admitted, its comparison not_validated;
// an aggregate any check finds against pairs with nothing, and nothing
// falls back to an earlier one.
func TestFailedChecksAreNotCounted(t *testing.T) {
	for _, c := range []struct {
		name, target, check, cause string
		edit                       func(f *fixture)
	}{
		{"an inadmissible first-party set", "alpha-01", "identity-first-party", "findings on the target", func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["first_party_modules"] = []string{"example.com/other"} })
		}},
		{"admission reading another target's attempt", "beta-02", "admission-attempt", "the admitted attempt is not established", func(f *fixture) {
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "beta-02", func(m map[string]any) { m["attempt"] = "alpha-01/001" })
		}},
		{"an admitted attempt's checkout not at the pin", "delta-05", "attempt-checkout", "findings on its admitted attempt delta-05/001", func(f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
		}},
		{"an observation differing from its document", "delta-05", "observation-external-packages", "findings on the target", func(f *fixture) {
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "delta-05", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
		}},
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, "", "") {
			t.Errorf("%s: no %s finding:\n%s", c.name, c.check, findingsOf(b))
		}
		if targetRowOf(b, c.target) != nil {
			t.Errorf("%s: %s is counted", c.name, c.target)
		}
		if cr := comparisonRowOf(b, c.target); cr == nil || cr.Outcome != "not_validated" {
			t.Errorf("%s: %s's comparison row %+v; want not_validated", c.name, c.target, cr)
		}
		for _, cu := range b.Configurations {
			if cu.Target == c.target {
				t.Errorf("%s: %s has a configuration row", c.name, c.target)
			}
		}
		if m := memberRow(t, b, c.target); m.Accounting != "not counted: "+c.cause || m.Admission != "eligible" {
			t.Errorf("%s: %s accounted %q, admission %q", c.name, c.target, m.Accounting, m.Admission)
		}
	}
	// alpha's only target not counted: alpha keeps its runner-admitted
	// target, its rate unavailable with the target named, never 0% and
	// never computed from no target; its boolean unscored, naming it.
	f := newFixture()
	f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["first_party_modules"] = []string{"example.com/other"} })
	if r := repoNamed(t, derivedOf(t, f.build(t)), "alpha"); r.Admitted != 1 || r.Validated != 0 || r.Rate != nil ||
		r.RateWhy != "unavailable: admitted targets not validated: alpha-01" || r.Scoping != "unscored: alpha-01 target not validated: findings on the target" {
		t.Errorf("alpha with its target not counted: %+v", r)
	}
	// alpha's paired aggregate fails its context check: it pairs with
	// nothing, and alpha-01's comparison is unavailable, not paired with
	// the earlier matching alpha/001. The checker record stays listed; its
	// verdict is not an outcome.
	f = newFixture()
	f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["effective_context"].(map[string]any)["goos"] = "windows" })
	b := f.build(t)
	if a := aggregateRowOf(b, "alpha"); a.Status != "unavailable" || a.Attempt != "alpha/003" || a.Why != "the paired attempt alpha/003 fails validation: findings on the aggregate" {
		t.Errorf("alpha's aggregate %+v", a)
	}
	if c := comparisonRowOf(b, "alpha-01"); c == nil || c.Outcome != "unavailable" || c.AggregateAttempt != "alpha/003" || c.RatioStatus != "N/A: no aggregate available" ||
		c.AggregateExternal != noValue || c.PairsTarget != noValue {
		t.Errorf("alpha-01's comparison %+v", c)
	}
	if targetRowOf(b, "alpha-01") == nil {
		t.Error("an aggregate's failure took alpha-01's own surface out of the count")
	}
}

// TestAggregateLocalRetentionIsUnscored (fixture review C2): §14.6, "A
// comparison is unscored if … the aggregate has a root with non-empty
// `S_X^local`", with ownership complete on both sides.
func TestAggregateLocalRetentionIsUnscored(t *testing.T) {
	spec := func(verdict string) *fxSpec {
		s := fxBaselineSpec()
		roots := s.aggregate("alpha", 3).doc["surface"].(map[string]any)["roots"].([]map[string]any)
		roots[1]["retained_via_local"] = []string{"b/4"}
		s.target("alpha-01").verdict = verdict
		return s
	}
	b := spec("unscored").render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("findings:\n%s", findingsOf(b))
	}
	if c := comparisonRowOf(b, "alpha-01"); c.Outcome != "unscored" || c.Exit != "3" || c.Authenticated != "yes" {
		t.Errorf("alpha-01's comparison %+v; want unscored, exit 3, authenticated", c)
	}
	if r := repoNamed(t, derivedOf(t, b), "alpha"); r.Scoping != "unscored: alpha-01 unscored by the checker" {
		t.Errorf("alpha scored %q, want unscored, naming alpha-01", r.Scoping)
	}
	if a := aggregateRowOf(b, "alpha"); a.RetainingViaLocal != 1 {
		t.Errorf("alpha's aggregate retains via local at %d roots, want 1", a.RetainingViaLocal)
	}
	if got := blocksOf(t, b)["available-aggregates"]; !strings.Contains(got, "with a root retaining via a local boundary: alpha.") {
		t.Errorf("available-aggregates block:\n%s", got)
	}
	// The mirror: the same documents with a checker that said changed.
	b = spec("changed").render().build(t)
	if !hasFinding(b, "run-verdict", "mismatch", "alpha-01") {
		t.Errorf("a changed verdict where the aggregate retains via local is not a finding:\n%s", findingsOf(b))
	}
}

// TestUnreadableEarlierAttempts (fixture review C3, semantic review 7): an
// earlier contradicting target attempt, a later unpaired contradicting
// aggregate attempt and an interrupted attempt each leave their subject
// unreadable; the subject a contradicting record names is untouched; and
// the attempt-purposes block finds a subject's first attempt by its record,
// not by the first readable one.
func TestUnreadableEarlierAttempts(t *testing.T) {
	f := newFixture()
	f.obj(t, "attempts/cert-manager-03/001/attempt.json", func(m map[string]any) { m["id"] = "cert-manager-03/009" })
	b := f.build(t)
	if !hasFinding(b, "attempt-identity", "id", "attempts/cert-manager-03/001") {
		t.Errorf("no attempt-identity finding:\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "cert-manager-03"); m.Readable || m.Accounting != "unreadable: attempt cert-manager-03/001 (see findings)" {
		t.Errorf("cert-manager-03's membership %+v", m)
	}
	if targetRowOf(b, "cert-manager-03") != nil {
		t.Error("a target with an unreadable earlier attempt is counted")
	}
	if c := comparisonRowOf(b, "cert-manager-03"); c == nil || c.Outcome != "not_validated" {
		t.Errorf("cert-manager-03, runner-admitted, has comparison row %+v; want not_validated", c)
	}
	row := tsvRowBy(t, tableNamed(t, baseTables(b), "membership.tsv"), "target", "cert-manager-03")
	for _, col := range []string{"attempts", "initial_attempts", "rerun_attempts", "configured_attempts", "configured_first", "configured_reruns", "other_purpose_attempts", "latest_attempt"} {
		if row[col] != "-" {
			t.Errorf("membership.tsv cert-manager-03 %s is %q, want -", col, row[col])
		}
	}
	// Attempts by purpose, by hand: six target attempts, one contradicting
	// (cert-manager-03/001); of the five readable, beta-02, delta-05 and
	// delta-06 initial; alpha-01/001 configured and first of its subject;
	// cert-manager-03/002 configured and a rerun.
	if got := blocksOf(t, b)["attempt-purposes"]; !strings.Contains(got, "| target | 6 | 3 | 0 | 2 | 1 | 1 | 0 | 1 |") {
		t.Errorf("attempt-purposes block:\n%s", got)
	}

	f = newFixture()
	f.obj(t, "aggregates/alpha/004/attempt.json", func(m map[string]any) { m["id"] = "alpha/009" })
	b = f.build(t)
	if a := aggregateRowOf(b, "alpha"); a.Status != "unavailable" || a.Why != "unreadable attempt alpha/004 (see findings)" {
		t.Errorf("alpha's aggregate with a later unpaired attempt unreadable: %+v", a)
	}
	if c := comparisonRowOf(b, "alpha-01"); c == nil || c.Outcome != "unavailable" {
		t.Errorf("alpha-01's comparison %+v", c)
	}

	// A record naming another subject leaves that subject untouched.
	f = newFixture()
	f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["subject"] = "beta-02" })
	b = f.build(t)
	if m := memberRow(t, b, "beta-02"); !m.Readable || m.Attempts != 1 || targetRowOf(b, "beta-02") == nil {
		t.Errorf("beta-02 is touched by a record naming it: %+v", m)
	}

	// An interrupted attempt: a numbered record directory without
	// attempt.json, which the runner writes last.
	f = newFixture()
	delete(f.files, "attempts/cert-manager-03/001/attempt.json")
	b = f.build(t)
	if !hasFinding(b, "attempt-identity", "missing", "attempts/cert-manager-03/001") {
		t.Errorf("an interrupted attempt is not a finding:\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "cert-manager-03"); m.Readable || targetRowOf(b, "cert-manager-03") != nil {
		t.Errorf("a target with an interrupted attempt: %+v", m)
	}
}

// TestCoincidingQuantitiesDiffer (plan §5; fixture review C8; semantic
// review 6): quantities that coincide in the archive are generated apart
// and differ here. delta-05 is configured on both its attempts: a
// configured first attempt and a configured rerun. Configured targets,
// configured attempts, configured first attempts and configured reruns are
// then 3, 4, 2 and 2, read from the generated tables and blocks.
func TestCoincidingQuantitiesDiffer(t *testing.T) {
	s := fxBaselineSpec()
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	d5 := s.target("delta-05")
	d5.config = fxDigestE
	d5.earlier = []fxAttempt{{fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))}}
	d5.doc = fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
	b := s.render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("findings:\n%s", findingsOf(b))
	}
	mem := tableNamed(t, baseTables(b), "membership.tsv")
	if r := tsvRowBy(t, mem, "target", "delta-05"); r["attempts"] != "2" || r["initial_attempts"] != "0" || r["configured_attempts"] != "2" ||
		r["configured_first"] != "1" || r["configured_reruns"] != "1" || r["configured"] != "true" {
		t.Errorf("membership.tsv delta-05: %v", r)
	}
	blocks := blocksOf(t, b)
	// Seven target attempts: alpha-01/001 (configured, first), beta-02/001
	// (initial), cert-manager-03/001 (initial), cert-manager-03/002
	// (configured rerun), delta-05/001 (configured, first), delta-05/002
	// (configured rerun), delta-06/001 (initial).
	if !strings.Contains(blocks["attempt-purposes"], "| target | 7 | 3 | 0 | 4 | 2 | 2 | 0 | 0 |") {
		t.Errorf("attempt-purposes block:\n%s", blocks["attempt-purposes"])
	}
	var configured []string
	for _, l := range strings.Split(blocks["configured"], "\n")[2:] {
		if f := strings.Split(l, " | "); len(f) > 1 {
			configured = append(configured, strings.TrimPrefix(f[0], "| "))
		}
	}
	if strings.Join(configured, ",") != "alpha-01,cert-manager-03,delta-05" {
		t.Errorf("configured targets %v", configured)
	}
	// delta now has targets of both kinds: it is in neither part of the
	// separated reading, and named there.
	if !strings.Contains(blocks["two-readings"], "Application repositories in neither the configured nor the unconfigured part: delta (mixed: admitted targets with a configuration present and with none).") {
		t.Errorf("two-readings block:\n%s", blocks["two-readings"])
	}

	// Four application repositories of which one is scored, one undefined,
	// one unscored and one mixed: the three denominators, by membership,
	// and the mixed one named in each separated reading as in neither part
	// (semantic review N14b). Beside them, the admitted and preflight-passing
	// counts (ADR-0005, point 4), by hand: the application set s, u,
	// cert-manager and x, 4 repositories with 1 + 1 + 1 + 2 = 5 admitted
	// targets, beside 4 preflight-passing repositories of one pattern each;
	// the configured group cert-manager, 1 and 1, and the unconfigured s and
	// u, 2 and 2, each beside the application set's 4 and 4.
	m := []RepoMeta{meta("s", "A"), meta("u", "B"), meta("cert-manager", "D"), meta("x", "B")}
	ts := []TargetRow{tgt("s", "s-1", 1, 0, false), tgt("u", "u-1", 1, 0, false), tgt("cert-manager", "cm-1", 1, 0, true),
		tgt("x", "x-1", 1, 0, true), tgt("x", "x-2", 1, 0, false)}
	cs := []ComparisonRow{comp("s", "s-1", "unchanged", 5, 5, "defined"), comp("u", "u-1", "unscored", 5, 5, "defined"),
		{Target: "cm-1", Repository: "cert-manager", Outcome: "undefined", RatioStatus: "undefined: §14.5 exception"},
		comp("x", "x-1", "changed", 5, 5, "defined"), comp("x", "x-2", "unchanged", 5, 5, "defined")}
	got := renderBlocks(&Base{}, mustDerive(t, m, ts, cs))["scoping-denominators"]
	of := "4 repositories and 4 targets preflight-passing of application, the population it is drawn from"
	want := "| Reading | Application repositories | Admitted beside preflight-passing (ADR-0005, point 4) | Outside the §14.5 exception | With a scored boolean | Changed | In neither homogeneous part | Admission undetermined, in no group |\n" +
		"|---|---|---|---|---|---|---|---|\n" +
		"| all | 4: s, u, cert-manager, x | 4 repositories and 5 targets admitted, and 4 repositories and 4 targets preflight-passing | 3: s, u, x | 2: s, x | 1: x | none: the combined reading has every application repository | 0: none |\n" +
		"| configured | 1: cert-manager | 1 repository and 1 target admitted, and " + of + " | 0: none | 0: none | 0: none | 1: x (mixed: admitted targets with a configuration present and with none) | 0: none |\n" +
		"| unconfigured | 2: s, u | 2 repositories and 2 targets admitted, and " + of + " | 2: s, u | 1: s | 0: none | 1: x (mixed: admitted targets with a configuration present and with none) | 0: none |\n"
	if got != want {
		t.Errorf("scoping-denominators block:\n%s\nwant:\n%s", got, want)
	}
}

// TestMixedRepositoryIsNamed (fixture review A1, code review C6, semantic
// review 4): a repository with configured and unconfigured admitted
// targets is in neither part of the separated reading, and each part's
// criterion names it as excluded. Where it belongs is the owner's
// question; this holds only that it is never dropped silently.
func TestMixedRepositoryIsNamed(t *testing.T) {
	m := []RepoMeta{meta("cfg", "D"), meta("plain", "A"), meta("mix", "B")}
	ts := []TargetRow{tgt("cfg", "cfg-1", 10, 5, true), tgt("plain", "plain-1", 10, 1, false), tgt("mix", "mix-1", 10, 2, true), tgt("mix", "mix-2", 10, 2, false)}
	cs := []ComparisonRow{comp("cfg", "cfg-1", "changed", 5, 5, "defined"), comp("plain", "plain-1", "changed", 5, 5, "defined"),
		comp("mix", "mix-1", "changed", 5, 5, "defined"), comp("mix", "mix-2", "unchanged", 5, 5, "defined")}
	d := mustDerive(t, m, ts, cs)
	for _, cr := range d.Criteria {
		if cr.Stratum == "application" {
			continue
		}
		if !strings.Contains(cr.Excluded, "mix (mixed: admitted targets with a configuration present and with none, so it is in neither homogeneous part)") {
			t.Errorf("%s / %s does not name mix: %+v", cr.Stratum, cr.Criterion, cr)
		}
	}
	if s := stratumNamed(t, d, "mixed application"); s.Configuration != "combined-reading diagnostic, not a separated group; not homogeneous: in neither part mix (mixed: admitted targets with a configuration present and with none)" || s.Layout != "diagnostic" {
		t.Errorf("the mixed application stratum is labelled %q", s.Configuration)
	}
	if got := renderBlocks(&Base{}, d)["two-readings"]; !strings.Contains(got, "Application repositories in neither the configured nor the unconfigured part: mix (mixed: admitted targets with a configuration present and with none).") {
		t.Errorf("two-readings block:\n%s", got)
	}
}

// TestClassDUnderAnEmptyPolicy (fixture review A2): a class D target under
// a configuration that declares no rule is configured, its bytes verified,
// and counted. This pins the reading the archive's relayed reason states,
// "Empty Gatekeeper/Jaeger configurations satisfy class D
// active-configuration policy", which an owner direction relayed through
// the session of 2026-10-22 approves; the grouping of such a repository in
// the separated reading stays unresolved.
func TestClassDUnderAnEmptyPolicy(t *testing.T) {
	s := noRuleSpec()
	s.repo("alpha").class = "D"
	b := s.render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("findings:\n%s", findingsOf(b))
	}
	if got := blocksOf(t, b)["class-d"]; !strings.Contains(got, "| alpha | alpha-01 | alpha-01/001 | yes | "+fxDigestZ[:12]+" | yes | met: a verified configuration was active | yes |") {
		t.Errorf("class-d block:\n%s", got)
	}
}

// TestZeroRuleDisclosureNeedsAParse (code review P-1 at 2b52978): the
// two-readings block discloses a verified configuration declaring no rule,
// and never one whose bytes do not parse as a configuration, whose empty
// rule list is no evidence of an empty policy. "(configured)" is the
// repository's configuration presence, the separated reading's conditional
// operational split, not the owner's choice of a grouping, which stays
// unresolved. alpha-01 under the empty
// policy Z is disclosed; under X, whose verified bytes carry a key §4.6's
// parse refuses, it is not, and configs.tsv and the configs block say the
// bytes do not parse.
func TestZeroRuleDisclosureNeedsAParse(t *testing.T) {
	const line = "Repositories whose admitted targets ran under a verified configuration declaring no rule, disclosed and not grouped apart: "
	b := noRuleSpec().render().build(t)
	if got := blocksOf(t, b)["two-readings"]; !strings.Contains(got, line+"alpha (configured).") {
		t.Errorf("the empty policy is not disclosed:\n%s", got)
	}
	s := noRuleSpec()
	a := s.target("alpha-01")
	a.config = fxDigestX
	a.doc = fxDoc([]string{"./cmd/a"}, []string{"example.com/alpha"}, nil, fxDigestX, fxRoot("A", "a/1"), fxRoot("B", "a/2", "b/1"))
	s.configs = []fxArchivedConfig{
		{fxDigest, "alpha", sConf, "alpha-01/001"}, {fxDigestE, "delta", sConfE, "delta/001"},
		{fxDigestZ, "alpha", sConfZ, "alpha/002"}, {fxDigestC, "cert-manager", sConfC, "cert-manager-03/001"},
		{fxDigestX, "alpha", sConfZ, "alpha-01/001"},
	}
	s.aggregates = append(s.aggregates, &fxAggregate{"alpha", 5, fxDigestX, fxDoc([]string{"./..."}, []string{"example.com/alpha"}, nil, fxDigestX,
		fxRoot("A", "a/1", "a/5", "a/3"), fxRoot("B", "a/2", "b/4", "b/1", "b/3", "b/2"))})
	b = cuBuild(t, s.render())
	if !hasFinding(b, "config-parse", "parse", fxDigestX) {
		t.Fatalf("no parse finding:\n%s", findingsOf(b))
	}
	var x *ConfigRow
	for i := range b.Configs {
		if b.Configs[i].Digest == fxDigestX {
			x = &b.Configs[i]
		}
	}
	if x == nil || !x.BytesOK || x.Parses || len(x.DeclaredRules) != 0 || !containsString(x.UsedBy, "alpha-01") {
		t.Fatalf("configs.tsv %s: %+v", short(fxDigestX), x)
	}
	blocks := blocksOf(t, b)
	if !strings.Contains(blocks["two-readings"], line+"none.") {
		t.Errorf("bytes that do not parse are disclosed as an empty policy:\n%s", blocks["two-readings"])
	}
	if !strings.Contains(blocks["configs"], "| "+short(fxDigestX)+" | alpha | response | none read: the bytes do not parse as a configuration |") {
		t.Errorf("configs block:\n%s", blocks["configs"])
	}
}

// TestRatioNAOrder (fixture review mutation M15): §14.5's N/A cases in the
// plan's precedence, end to end through a store; TestRatioStatusPrecedence
// holds the same precedence on ratioStatus directly. §14.5 states the zero
// target before the zero aggregate; the precedence is the plan's (§4.3).
func TestRatioNAOrder(t *testing.T) {
	for _, c := range []struct {
		target int
		agg    AggregateRow
		want   string
	}{
		{0, AggregateRow{OwnershipComplete: "false", ExternalPackages: 0}, "N/A: aggregate ownership incomplete; excluded from the ratio denominator"},
		{0, AggregateRow{OwnershipComplete: "true", ExternalPackages: 0}, "N/A: aggregate has zero external package surface"},
		{0, AggregateRow{OwnershipComplete: "true", ExternalPackages: 5}, "N/A: target has zero external package surface"},
		{3, AggregateRow{OwnershipComplete: "true", ExternalPackages: 5}, "defined"},
	} {
		if got := ratioStatus(c.target, c.agg); got != c.want {
			t.Errorf("ratioStatus(%d, %+v) = %q, want %q", c.target, c.agg, got, c.want)
		}
	}
}

// TestRatioOneBlockOnAnUnreadRecord (code review C4): a comparison whose
// record was not read prints no pair counts, rendered from the archive and
// from the written tables alike, and is in neither direction list.
func TestRatioOneBlockOnAnUnreadRecord(t *testing.T) {
	f := hwSpec().render()
	f.entry(t, "sessions/"+sCompare+"/comparisons.json", "bravo-03", func(m map[string]any) { delete(m, "record") })
	b := f.build(t)
	fromArchive := blocksOf(t, b)["ratio-one"]
	_, directions, _ := strings.Cut(fromArchive, "\nChanged targets whose")
	if !strings.Contains(fromArchive, "| bravo-03 | 5/5 | unauthenticated | - | - |") || strings.Contains(directions, "bravo-03") {
		t.Errorf("ratio-one block:\n%s", fromArchive)
	}
	dir := t.TempDir()
	if err := writeTables(dir, baseTables(b)); err != nil {
		t.Fatal(err)
	}
	back, err := readBase(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fromTables := blocksOf(t, back)["ratio-one"]; fromTables != fromArchive {
		t.Errorf("the ratio-one block differs between the archive and the tables:\n%s\n%s", fromArchive, fromTables)
	}
}

// TestEveryNamedCheckHasANegativeCase (fixture review C6): a hand-picked
// list of edits of the baseline, each expected to produce its condition's
// finding on its subject; the baseline produces none. It is not one case per
// check or per condition: TestReportedFailurePaths holds the checks the
// fresh reviews of 095b9f8 found untested, each with its effect on the
// generated tables, and neither proves every branch of a check.
func TestEveryNamedCheckHasANegativeCase(t *testing.T) {
	if b := newFixture().build(t); len(b.Findings) != 0 {
		t.Fatalf("the baseline has findings:\n%s", findingsOf(b))
	}
	cmp := "sessions/" + sCompare + "/comparisons.json"
	adm := "sessions/" + sAdmit + "/admission.json"
	for _, c := range []struct {
		check, cond, subject string
		edit                 func(f *fixture)
	}{
		{"attempt-previous", "mismatch", "aggregates/alpha/002", func(f *fixture) {
			f.obj(t, "aggregates/alpha/002/attempt.json", func(m map[string]any) { m["previous_attempts"] = []string{"alpha/001", "alpha/003"} })
		}},
		{"attempt-purpose", "unknown", "aggregates/alpha/002", func(f *fixture) {
			f.obj(t, "aggregates/alpha/002/attempt.json", func(m map[string]any) { m["purpose"] = "oops" })
		}},
		{"session-manifest", "committed", sCollect, func(f *fixture) {
			f.committed = append(append([]byte(nil), f.files["sessions/"+sAdmit+"/manifest.json"]...), '\n')
		}},
		{"session-tools", "revision", sCollect, func(f *fixture) {
			f.obj(t, "sessions/"+sCollect+"/tools/depmag.identity.json", func(m map[string]any) { m["vcs_revision"] = strings.Repeat("9", 40) })
		}},
		{"session-named", "admit-count", sAdmit, func(f *fixture) {
			f.copyDir("sessions/"+sAdmit, "sessions/20260101T000210Z-admit-11")
		}},
		{"observation-external-packages", "mismatch", "delta-05", func(f *fixture) {
			f.entry(t, adm, "delta-05", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
		}},
		{"admission-status", "unknown", "delta-05", func(f *fixture) {
			f.entry(t, adm, "delta-05", func(m map[string]any) { m["status"] = "maybe" })
		}},
		{"config-assertions", "mismatch", "alpha-01", func(f *fixture) {
			f.entry(t, adm, "alpha-01", func(m map[string]any) {
				m["observation"].(map[string]any)["ownership_assertions"] = []string{"x -> first_party"}
			})
		}},
		{"config-presence", "attempt-only", "alpha-01", func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { delete(m, "config") })
		}},
		{"config-bytes", "digest", "alpha-01", func(f *fixture) {
			f.files["configs/"+fxDigest+"/config.json"] = []byte(fxConfig + " ")
		}},
		{"config-digest-check", "not-ok", "alpha-01", func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["config_digest_check"] = "fail: x" })
		}},
		{"attempt-checkout", "before-head", "attempts/delta-05/001", func(f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
		}},
		{"attempt-copy", "hashes", "attempts/alpha-01/001", func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) {
				m["copy_integrity"].(map[string]any)["before"] = map[string]string{"go.mod": "x"}
			})
		}},
		{"attempt-session", "unarchived", "attempts/delta-05/001", func(f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["session"] = "20260101T000999Z-collect-99" })
		}},
		{"attempt-exit-file", "mismatch", "attempts/delta-05/001", func(f *fixture) {
			f.files["attempts/delta-05/001/exit"] = []byte("1\n")
		}},
		{"aggregate-context", "value-goos", "alpha " + fxDigest, func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["effective_context"].(map[string]any)["goos"] = "windows" })
		}},
		{"aggregate-first-party", "mismatch", "alpha " + fxDigest, func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["first_party_modules"] = []string{"example.com/other"} })
		}},
		{"aggregate-config", "rules", "alpha " + fxDigest, func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["config"].(map[string]any)["declared_rules"] = []any{} })
		}},
		{"aggregate-config", "digest-check", "alpha " + fxDigest, func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/attempt.json", func(m map[string]any) { m["config_digest_check"] = "fail: x" })
		}},
		{"comparison-ratio", "mismatch", "delta-05", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["ratio"] = "9/9" })
		}},
		{"run-outcome", "mismatch", "alpha-01", func(f *fixture) {
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["outcome"] = "unchanged" })
		}},
		{"run-exit-recorded", "differs", "alpha-01", func(f *fixture) {
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["scopecheck_exit"] = 0 })
		}},
		{"run-stderr", "unexpected", "alpha-01", func(f *fixture) {
			f.files["comparisons/alpha-01/001/stderr"] = []byte("warn\n")
		}},
		{"comparison-records", "unnamed", "alpha-01", func(f *fixture) {
			f.edit(t, cmp, func(v any) any {
				var out []any
				for _, e := range v.([]any) {
					if e.(map[string]any)["target"] != "alpha-01" {
						out = append(out, e)
					}
				}
				return out
			})
		}},
		{"comparison-records", "count", "delta-05", func(f *fixture) {
			f.copyDir("comparisons/delta-05/001", "comparisons/delta-05/002")
		}},
		{"store-numbering", "aliased", "aggregates/alpha/0003", func(f *fixture) {
			f.copyDir("aggregates/alpha/003", "aggregates/alpha/0003")
		}},
		{"store-numbering", "aliased", "comparisons/alpha-01/01", func(f *fixture) {
			f.copyDir("comparisons/alpha-01/001", "comparisons/alpha-01/01")
		}},
		{"store-layout", "unexpected", "attempts/alpha-01/001/extra", func(f *fixture) {
			f.files["attempts/alpha-01/001/extra"] = []byte("x\n")
		}},
		{"store-layout", "unexpected", "README", func(f *fixture) {
			f.files["README"] = []byte("x\n")
		}},
		{"store-layout", "unexpected", "attempts/nobody-99", func(f *fixture) {
			f.files["attempts/nobody-99"] = []byte("x\n")
		}},
		// The surviving mutations of the fixture review at 254b408, each
		// by the identifier of its log (M17, N24, N26, N27, N28, N03b,
		// N03c; F5's aggregate checkout and exit).
		{"admission-latest", "latest", "cert-manager-03", func(f *fixture) {
			f.entry(t, adm, "cert-manager-03", func(m map[string]any) { m["attempt"] = "cert-manager-03/001" })
		}},
		{"admission-latest", "earlier", "cert-manager-03", func(f *fixture) {
			f.entry(t, adm, "cert-manager-03", func(m map[string]any) { m["earlier_attempts"] = []string{} })
		}},
		{"aggregate-config", "partition-missing", "alpha " + fxDigest, func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["classification"].(map[string]any)["applied_rules"] = []any{} })
		}},
		{"comparison-pairing", "attempt", "delta-05", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["aggregate"].(map[string]any)["attempt"] = "delta/001" })
		}},
		{"comparison-pairing", "status", "delta-05", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["aggregate"].(map[string]any)["status"] = "unavailable" })
		}},
		{"comparison-pairing", "config", "delta-05", func(f *fixture) {
			f.entry(t, cmp, "delta-05", func(m map[string]any) { m["aggregate"].(map[string]any)["config"] = fxDigestE })
		}},
		{"attempt-checkout", "before-head", "aggregates/alpha/003", func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinB })
		}},
		{"attempt-exit-file", "mismatch", "aggregates/alpha/003", func(f *fixture) {
			f.files["aggregates/alpha/003/exit"] = []byte("1\n")
		}},
		// The store-layout branches at the repair of 254b408 (fixture
		// review F8).
		{"store-layout", "unexpected", "sessions/stray", func(f *fixture) {
			f.files["sessions/stray"] = []byte("x\n")
		}},
		{"store-layout", "unexpected", "attempts/beta-02/001/container/depmag-exit", func(f *fixture) {
			f.files["attempts/beta-02/001/container/depmag-exit"] = []byte("0\n")
		}},
		{"store-layout", "unexpected", "attempts/alpha-01/001/container/other", func(f *fixture) {
			f.files["attempts/alpha-01/001/container/other"] = []byte("x\n")
		}},
		{"store-layout", "unexpected", "comparisons/alpha-01/001/extra", func(f *fixture) {
			f.files["comparisons/alpha-01/001/extra"] = []byte("x\n")
		}},
		{"store-layout", "unexpected", "configs/" + fxDigest + "/extra.json", func(f *fixture) {
			f.files["configs/"+fxDigest+"/extra.json"] = []byte("{}\n")
		}},
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, c.cond, c.subject) {
			t.Errorf("%s/%s on %s: not found:\n%s", c.check, c.cond, c.subject, findingsOf(b))
		}
	}
	// accounting-not-admitted/outcome and /ratio (N25): a target held at a
	// gate whose disposition is not the runner's not_compared.
	f := vNotAdmitted().render()
	f.entry(t, cmp, "delta-06", func(m map[string]any) { m["outcome"] = "changed" })
	if b := f.build(t); !hasFinding(b, "accounting-not-admitted", "outcome", "delta-06") {
		t.Errorf("accounting-not-admitted/outcome: not found:\n%s", findingsOf(b))
	}
	f = vNotAdmitted().render()
	f.entry(t, cmp, "delta-06", func(m map[string]any) { m["ratio"] = "1/1" })
	if b := f.build(t); !hasFinding(b, "accounting-not-admitted", "ratio", "delta-06") {
		t.Errorf("accounting-not-admitted/ratio: not found:\n%s", findingsOf(b))
	}
	// An aggregate attempt's own finding (N03b, N03c, F5) leaves that
	// aggregate unavailable, its targets' surfaces counted.
	for _, edit := range []func(f *fixture){
		func(f *fixture) {
			f.obj(t, "aggregates/alpha/003/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinB })
		},
		func(f *fixture) { f.files["aggregates/alpha/003/exit"] = []byte("1\n") },
	} {
		f := newFixture()
		edit(f)
		b := f.build(t)
		if a := aggregateRowOf(b, "alpha"); a.Status != "unavailable" || !strings.HasPrefix(a.Why, "the paired attempt alpha/003 fails validation: findings on the attempt") {
			t.Errorf("an aggregate attempt's finding: alpha's aggregate %+v", a)
		}
		if targetRowOf(b, "alpha-01") == nil {
			t.Error("an aggregate attempt's finding took alpha-01's surface out")
		}
	}
}

// TestNotHomogeneousGroupReportsItsParts (fixture review 7 at 2b52978,
// L4): a group with a repository in neither part and others of one kind
// names that part in its label, and the part is reported as its own
// stratum. Class B here is r, mixed, and s, configured; the row of both is
// the same.
func TestNotHomogeneousGroupReportsItsParts(t *testing.T) {
	m := []RepoMeta{meta("r", "B"), meta("s", "B")}
	ts := []TargetRow{tgt("r", "r-1", 2, 1, true), tgt("r", "r-2", 2, 1, false), tgt("s", "s-1", 2, 1, true)}
	cs := []ComparisonRow{comp("r", "r-1", "changed", 5, 5, "defined"), comp("r", "r-2", "unchanged", 5, 5, "defined"), comp("s", "s-1", "unchanged", 5, 5, "defined")}
	d := mustDerive(t, m, ts, cs)
	const neither = "r (mixed: admitted targets with a configuration present and with none)"
	if s := stratumNamed(t, d, "class B"); s.Configuration != "not homogeneous: parts class B, configured; in neither part "+neither || s.Layout != "not homogeneous" {
		t.Errorf("class B is labelled %q (%s)", s.Configuration, s.Layout)
	}
	if s := stratumNamed(t, d, "class B, configured"); strings.Join(s.Members, ",") != "s" || s.Configuration != "configured part of class B" {
		t.Errorf("class B's configured part %+v", s)
	}
	for _, s := range d.Strata {
		if s.Name == "class B, mixed" || s.Name == "class B, unconfigured" {
			t.Errorf("a part with no repository of its own kind: %s", s.Name)
		}
	}
}
