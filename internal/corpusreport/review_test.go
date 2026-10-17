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
	d, err := derive(b.Registration, b.Targets, b.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	return renderBlocks(b, d)
}

func derivedOf(t *testing.T, b *Base) *Derived {
	t.Helper()
	d, err := derive(b.Registration, b.Targets, b.Comparisons)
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
		if r := repoNamed(t, d, "alpha"); r.Scoping != "unscored" || r.ScopingScored != 0 || r.ScopingChanged != 0 {
			t.Errorf("%s: alpha scored %q (%d scored, %d changed) from an unauthenticated run", c.name, r.Scoping, r.ScopingScored, r.ScopingChanged)
		}
		for _, cr := range d.Criteria {
			if cr.Stratum == "application" && cr.Criterion == "target scoping changes attribution" && !strings.Contains(cr.Excluded, "alpha (unscored)") {
				t.Errorf("%s: the criterion does not exclude alpha by name: %+v", c.name, cr)
			}
		}
	}
}

// TestFailedChecksAreNotCounted (code review C1, fixture review C5): a
// target that any check finds against, or whose admitted attempt any check
// finds against, is reported and not counted; an aggregate any check finds
// against pairs with nothing, and nothing falls back to an earlier one.
func TestFailedChecksAreNotCounted(t *testing.T) {
	for _, c := range []struct {
		name, target, check string
		edit                func(f *fixture)
	}{
		{"an inadmissible first-party set", "alpha-01", "identity-first-party", func(f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["first_party_modules"] = []string{"example.com/other"} })
		}},
		{"admission reading another target's attempt", "beta-02", "admission-attempt", func(f *fixture) {
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "beta-02", func(m map[string]any) { m["attempt"] = "alpha-01/001" })
		}},
		{"an admitted attempt's checkout not at the pin", "delta-05", "attempt-checkout", func(f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
		}},
		{"an observation differing from its document", "delta-05", "observation-external-packages", func(f *fixture) {
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "delta-05", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
		}},
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, "", "") {
			t.Errorf("%s: no %s finding:\n%s", c.name, c.check, findingsOf(b))
		}
		if targetRowOf(b, c.target) != nil || comparisonRowOf(b, c.target) != nil {
			t.Errorf("%s: %s is counted", c.name, c.target)
		}
		for _, cu := range b.Configurations {
			if cu.Target == c.target {
				t.Errorf("%s: %s has a configuration row", c.name, c.target)
			}
		}
		if m := memberRow(t, b, c.target); m.Accounting != "not counted: see findings" {
			t.Errorf("%s: %s accounted %q", c.name, c.target, m.Accounting)
		}
	}
	// alpha's only target not counted: alpha is listed with no admitted
	// target and no rate, never 0%.
	f := newFixture()
	f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["first_party_modules"] = []string{"example.com/other"} })
	if r := repoNamed(t, derivedOf(t, f.build(t)), "alpha"); r.Admitted != 0 || r.Rate != nil || r.Scoping != "unavailable: no admitted target" {
		t.Errorf("alpha with its target not counted: %+v", r)
	}
	// alpha's paired aggregate fails its context check: it pairs with
	// nothing, and alpha-01's comparison is unavailable, not paired with
	// the earlier matching alpha/001.
	f = newFixture()
	f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["effective_context"].(map[string]any)["goos"] = "windows" })
	b := f.build(t)
	if a := aggregateRowOf(b, "alpha"); a.Status != "unavailable" || a.Attempt != "alpha/003" || a.Why != "the paired attempt alpha/003 fails validation: see findings" {
		t.Errorf("alpha's aggregate %+v", a)
	}
	if c := comparisonRowOf(b, "alpha-01"); c == nil || c.Outcome != "unavailable" || c.AggregateAttempt != "alpha/003" || c.Record != "-" {
		t.Errorf("alpha-01's comparison %+v", c)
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
	if r := repoNamed(t, derivedOf(t, b), "alpha"); r.Scoping != "unscored" {
		t.Errorf("alpha scored %q, want unscored", r.Scoping)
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
	if targetRowOf(b, "cert-manager-03") != nil || comparisonRowOf(b, "cert-manager-03") != nil {
		t.Error("a target with an unreadable earlier attempt is counted")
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
	if !strings.Contains(blocks["two-readings"], "in neither the configured nor the unconfigured part: delta (mixed).") {
		t.Errorf("two-readings block:\n%s", blocks["two-readings"])
	}

	// Three application repositories of which one is scored, one undefined
	// and one unscored: the three denominators, by membership.
	m := []RepoMeta{meta("s", "A"), meta("u", "B"), meta("cert-manager", "D")}
	ts := []TargetRow{tgt("s", "s-1", 1, 0, false), tgt("u", "u-1", 1, 0, false), tgt("cert-manager", "cm-1", 1, 0, true)}
	cs := []ComparisonRow{comp("s", "s-1", "unchanged", 5, 5, "defined"), comp("u", "u-1", "unscored", 5, 5, "defined"),
		{Target: "cm-1", Repository: "cert-manager", Outcome: "undefined", RatioStatus: "undefined: §14.5 exception"}}
	got := renderBlocks(&Base{}, mustDerive(t, m, ts, cs))["scoping-denominators"]
	want := "| Reading | Application repositories | Outside the §14.5 exception | With a scored boolean | Changed |\n" +
		"|---|---|---|---|---|\n" +
		"| all | 3: s, u, cert-manager | 2: s, u | 1: s | 0: none |\n" +
		"| configured | 1: cert-manager | 0: none | 0: none | 0: none |\n" +
		"| unconfigured | 2: s, u | 2: s, u | 1: s | 0: none |\n"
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
		if !strings.Contains(cr.Excluded, "mix (mixed: targets of both kinds)") {
			t.Errorf("%s / %s does not name mix: %+v", cr.Stratum, cr.Criterion, cr)
		}
	}
	if s := stratumNamed(t, d, "mixed application"); !strings.HasPrefix(s.Configuration, "mixed targets") {
		t.Errorf("the mixed application stratum is labelled %q", s.Configuration)
	}
	if got := renderBlocks(&Base{}, d)["two-readings"]; !strings.Contains(got, "in neither the configured nor the unconfigured part: mix (mixed).") {
		t.Errorf("two-readings block:\n%s", got)
	}
}

// TestClassDUnderAnEmptyPolicy (fixture review A2): a class D target under
// a configuration that declares no rule is configured, its bytes verified,
// and counted. This pins the reading the archive's relayed reason states,
// "Empty Gatekeeper/Jaeger configurations satisfy class D
// active-configuration policy"; whether that reading holds is the owner's.
func TestClassDUnderAnEmptyPolicy(t *testing.T) {
	s := noRuleSpec()
	s.repo("alpha").class = "D"
	b := s.render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("findings:\n%s", findingsOf(b))
	}
	if got := blocksOf(t, b)["class-d"]; !strings.Contains(got, "| alpha | alpha-01 | alpha-01/001 | yes | "+fxDigestZ[:12]+" | yes | yes |") {
		t.Errorf("class-d block:\n%s", got)
	}
}

// TestRatioNAOrder (fixture review mutation M15): §14.5's N/A cases in the
// order §14.5 states them.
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

// TestEveryNamedCheckHasANegativeCase (fixture review C6): one edit of the
// baseline per named condition, each expected to produce that condition's
// finding on its subject. The baseline produces none.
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
		{"run-stderr", "nonempty", "alpha-01", func(f *fixture) {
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
		{"accounting-unexplained", "unexplained", "delta-05", func(f *fixture) {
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
	} {
		f := newFixture()
		c.edit(f)
		b := f.build(t)
		if !hasFinding(b, c.check, c.cond, c.subject) {
			t.Errorf("%s/%s on %s: not found:\n%s", c.check, c.cond, c.subject, findingsOf(b))
		}
	}
	// accounting-not-admitted/outcome: a target held at a gate whose
	// disposition is not the runner's not_compared.
	f := vNotAdmitted().render()
	f.entry(t, cmp, "delta-06", func(m map[string]any) { m["outcome"] = "changed" })
	if b := f.build(t); !hasFinding(b, "accounting-not-admitted", "outcome", "delta-06") {
		t.Errorf("accounting-not-admitted/outcome: not found:\n%s", findingsOf(b))
	}
}
