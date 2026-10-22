package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The reviews of 7fa3205 (code CR1, semantic S1, fixture FX7, S2, FX8, S4,
// CR4 and fixture N5), and the reporting directions relayed through the
// owner's session brief of 2026-10-22.

// withoutRow removes a record row's target from every manifest (fixture
// review probes P9).
func withoutRow(t *testing.T, f *fixture, row float64) {
	t.Helper()
	f.manifests(t, func(m map[string]any) {
		var out []any
		for _, x := range m["targets"].([]any) {
			if x.(map[string]any)["row"].(float64) != row {
				out = append(out, x)
			}
		}
		m["targets"] = out
	})
}

// withoutAdmission removes a target from both admission files.
func withoutAdmission(t *testing.T, f *fixture, target string) {
	t.Helper()
	f.edit(t, "sessions/"+sAdmit+"/admission.json", func(v any) any {
		var out []any
		for _, e := range v.([]any) {
			if e.(map[string]any)["target"] != target {
				out = append(out, e)
			}
		}
		return out
	})
	tsvRows(target, func([]string) [][]string { return nil })(t, f, false)
}

// TestAcceptedRowTheManifestLacks: an accepted collection row the manifest
// lacks has an undetermined admission, whatever stray admission records
// claim; the records are reported, establish neither admission nor
// rejection, and neither their presence nor their order changes anything.
// By hand, for delta-06 so missing: delta has delta-05 alone admitted, its
// rate unavailable and its configuration unknown naming delta-06, and its
// boolean unscored naming it, delta-05 being unchanged; delta stays a member
// of the application set, undefined there, which has 3 admitted targets
// (alpha-01, cert-manager-03, delta-05).
func TestAcceptedRowTheManifestLacks(t *testing.T) {
	lacking := func(s *fxSpec, edit func(t *testing.T, f *fixture)) *fixture {
		f := s.render()
		if edit != nil {
			edit(t, f)
		}
		withoutRow(t, f, 6)
		f.remove("attempts/delta-06/")
		f.remove("comparisons/delta-06/")
		return f
	}
	// The delta aggregates' first-party set made the remaining target's, so
	// that no aggregate finding stands beside it (the fixture review's P9a2).
	only05 := func(s *fxSpec) *fxSpec {
		for _, a := range s.aggregates {
			if a.repo == "delta" {
				a.doc["first_party_modules"] = []string{"example.com/delta/a"}
			}
		}
		return s
	}
	for _, c := range []struct {
		name    string
		store   func() *fixture
		records bool
	}{
		{"P9a2: records giving unresolved_ownership", func() *fixture { return lacking(only05(notAdmittedSpec()), nil) }, true},
		{"P9b: records giving eligible", func() *fixture { return lacking(only05(fxBaselineSpec()), nil) }, true},
		{"records giving a status the runner does not write", func() *fixture {
			return lacking(only05(fxBaselineSpec()), func(t *testing.T, f *fixture) { statusEdit("delta-06", "bogus", "bogus")(t, f, false) })
		}, true},
		{"records eligible then final_exclusion", func() *fixture {
			return lacking(only05(fxBaselineSpec()), func(t *testing.T, f *fixture) {
				withDuplicate(t, f, "delta-06", false, func(m map[string]any) { m["status"] = "final_exclusion" })
			})
		}, true},
		{"records final_exclusion then eligible", func() *fixture {
			return lacking(only05(fxBaselineSpec()), func(t *testing.T, f *fixture) {
				withDuplicate(t, f, "delta-06", true, func(m map[string]any) { m["status"] = "final_exclusion" })
			})
		}, true},
		{"no admission record", func() *fixture {
			return lacking(only05(fxBaselineSpec()), func(t *testing.T, f *fixture) { withoutAdmission(t, f, "delta-06") })
		}, false},
	} {
		code, stderr, out := runCommand(t, c.store())
		if code != 1 {
			t.Errorf("%s: exit %d:\n%s", c.name, code, stderr)
			continue
		}
		b, err := readBase(out)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		// The comparison session's disposition for delta-06 is for a target
		// the manifest lacks, stray records or none (semantic S6, fixture N1).
		if !hasFinding(b, "manifest-lacks-row", "absent", "delta-06") || c.records && !hasFinding(b, "admission-extra", "unknown", "delta-06") ||
			!hasFinding(b, "comparison-extra", "unknown", "delta-06") {
			t.Errorf("%s: the evidence is not reported:\n%s", c.name, findingsOf(b))
		}
		m := memberRow(t, b, "delta-06")
		if m.InManifest || m.AdmissionState != "undetermined" || m.Admission != "-" || m.AdmittedAttempt != "-" || m.Configured != "-" ||
			m.Accounting != "admission undetermined: the manifest lacks it" || comparisonRowOf(b, "delta-06") != nil {
			t.Errorf("%s: delta-06 %+v", c.name, m)
		}
		d := derivedOf(t, b)
		r := repoNamed(t, d, "delta")
		if r.Admitted != 1 || strings.Join(r.Undetermined, ",") != "delta-06" || r.RateWhy != "unavailable: admission undetermined: delta-06" ||
			r.Configured != "unknown" || r.ScopingTargets != 1 || r.Scoping != "unscored: delta-06 admission undetermined" {
			t.Errorf("%s: delta %+v", c.name, r)
		}
		app := stratumNamed(t, d, "application")
		if !containsString(app.Members, "delta") || !containsString(app.Undefined, "delta") || app.AdmittedTargets != 3 || len(app.Undetermined) != 0 {
			t.Errorf("%s: application %+v", c.name, app)
		}
		if targetRowOf(b, "delta-05") == nil {
			t.Errorf("%s: delta-05, unaffected, is not counted", c.name)
		}
	}
	// A valid changed sibling still establishes changed: delta-05 missing
	// from the manifest, delta-06 changed under E (semantic review N1's
	// store, the aggregates' first-party set made delta-06's).
	s := semanticN1Spec()
	for _, a := range s.aggregates {
		if a.repo == "delta" {
			a.doc["first_party_modules"] = []string{"example.com/delta/b"}
		}
	}
	f := s.render()
	withoutRow(t, f, 5)
	f.remove("attempts/delta-05/")
	f.remove("comparisons/delta-05/")
	b := cuBuild(t, f)
	if r := repoNamed(t, derivedOf(t, b), "delta"); r.Scoping != "changed" || r.RateWhy != "unavailable: admission undetermined: delta-05" {
		t.Errorf("a changed sibling: delta %+v\n%s", r, findingsOf(b))
	}
	// The fixture review's P9d: alpha's one accepted row missing from the
	// manifest, its records unresolved_ownership: alpha has no established
	// admitted target, is a member of no stratum and is named beside its
	// population's, not dropped from view.
	s = fxBaselineSpec()
	s.target("alpha-01").status = "unresolved_ownership"
	f = s.render()
	withoutRow(t, f, 1)
	f.remove("attempts/alpha-01/")
	f.remove("comparisons/alpha-01/")
	d := derivedOf(t, cuBuild(t, f))
	if r := repoNamed(t, d, "alpha"); r.Admitted != 0 || strings.Join(r.Undetermined, ",") != "alpha-01" || r.RateWhy != "unavailable: admission undetermined: alpha-01" {
		t.Errorf("P9d: alpha %+v", r)
	}
	if app := stratumNamed(t, d, "application"); containsString(app.Members, "alpha") || !containsString(app.Undetermined, "alpha") {
		t.Errorf("P9d: application %+v", app)
	}
}

// TestComparisonReassessmentIsInformational: the comparison session
// reassesses admission, so a different recognised reason for a target the
// admission session established as not admitted is disclosed, not a
// finding: exit 0, the populations the control's. The owner's exclusion is
// the realistic case: the comparison session's fresh assessment never gives
// final_exclusion (a disposition giving it is a finding, TestNotAdmittedChecks),
// so the control is a non-admission both sessions give the same reason.
// Where the admission records themselves differ in reason, there is no
// agreed reason to set beside the comparison's, and nothing is disclosed.
func TestComparisonReassessmentIsInformational(t *testing.T) {
	excluded := func(reassess bool) *fixture {
		if !reassess {
			return notAdmittedSpec().render()
		}
		s := fxBaselineSpec()
		s.target("delta-06").status = "final_exclusion"
		f := s.render()
		f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) {
			m["admission"], m["outcome"] = "unresolved_ownership", "not_compared: target not admitted (unresolved_ownership)"
		})
		return f
	}
	const row = "| Not admitted, the comparison session giving another recognised reason (informational, no finding) |"
	var control *Derived
	for _, reassess := range []bool{false, true} {
		code, stderr, out := runCommand(t, excluded(reassess))
		if code != 0 {
			t.Fatalf("reassess %t: exit %d:\n%s", reassess, code, stderr)
		}
		b, err := readBase(out)
		if err != nil {
			t.Fatal(err)
		}
		if len(b.Findings) != 0 {
			t.Errorf("reassess %t: findings\n%s", reassess, findingsOf(b))
		}
		m := memberRow(t, b, "delta-06")
		wantAdmission := map[bool]string{false: "unresolved_ownership", true: "final_exclusion"}[reassess]
		if m.AdmissionState != "not_admitted" || m.Admission != wantAdmission || m.Accounting != "not admitted: "+wantAdmission || m.ComparisonAdmission != "unresolved_ownership" {
			t.Errorf("reassess %t: delta-06 %+v", reassess, m)
		}
		d := derivedOf(t, b)
		counts := blocksOf(t, b)["membership-counts"]
		if !reassess {
			control = d
			if !strings.Contains(counts, row+" 0 | none |") {
				t.Errorf("the control's counts:\n%s", counts)
			}
			continue
		}
		if !strings.Contains(counts, row+" 1 | delta-06 (admission final_exclusion, comparison unresolved_ownership) |") {
			t.Errorf("the reassessment's counts:\n%s", counts)
		}
		r, rc := repoNamed(t, d, "delta"), repoNamed(t, control, "delta")
		if r.Admitted != rc.Admitted || r.RateWhy != rc.RateWhy || r.Rate.String() != rc.Rate.String() || r.Scoping != rc.Scoping || r.Configured != rc.Configured {
			t.Errorf("the reassessment moves delta: %+v; control %+v", r, rc)
		}
	}
	// Differing reasons in the admission records: no agreed reason to set
	// beside the comparison's, so no disclosure; the records' own
	// disagreement stays the finding it is.
	f := notAdmittedSpec().render()
	tsvRows("delta-06", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r} })(t, f, false)
	b := cuBuild(t, f)
	if !strings.Contains(blocksOf(t, b)["membership-counts"], row+" 0 | none |") || len(b.Findings) != 1 || !hasFinding(b, "admission-tsv", "status", "delta-06") {
		t.Errorf("differing records: findings\n%s", findingsOf(b))
	}
}

// TestLatestAttemptIsTheInventorys (fixture FX8, semantic S4): the latest
// attempt membership.tsv names is attempts.tsv's numerically greatest target
// attempt of the subject, and readable; read back without the archive this
// is consistency with the committed inventory, which the archive check
// authenticates and regenerates.
func TestLatestAttemptIsTheInventorys(t *testing.T) {
	refused := func(name string, tables []table, want string) {
		t.Helper()
		d := filepath.Join(t.TempDir(), "tables")
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := writeTables(d, tables); err != nil {
			t.Fatal(err)
		}
		_, err := readBase(d)
		switch {
		case want == "" && err != nil:
			t.Errorf("%s: readBase refuses a valid edit: %v", name, err)
		case want != "" && (err == nil || !regexp.MustCompile(want).MatchString(err.Error())):
			t.Errorf("%s: readBase gives %v, want a refusal matching %s", name, err, want)
		}
	}
	// The fixture review's P17: cert-manager-03 uncounted (its observation
	// differs), its admitted, latest and compared attempt moved alike to the
	// archived earlier 001 while attempts.tsv holds 002.
	f := newFixture()
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
	b := cuBuild(t, f)
	if m := memberRow(t, b, "cert-manager-03"); targetRowOf(b, "cert-manager-03") != nil || m.AdmittedAttempt != "cert-manager-03/002" {
		t.Fatalf("P17's control: %+v", m)
	}
	refused("P17", editTables(t, baseTables(b), []tableEdit{
		{"membership.tsv", "target", "cert-manager-03", map[string]string{"admitted_attempt": "cert-manager-03/001", "latest_attempt": "cert-manager-03/001"}},
		{"comparisons.tsv", "target", "cert-manager-03", map[string]string{"target_attempt": "cert-manager-03/001"}},
	}), `membership.tsv cert-manager-03 names latest attempt cert-manager-03/001; attempts.tsv's latest target attempt of cert-manager-03 is cert-manager-03/002`)
	// A later unreadable attempt is no license to name an earlier one.
	f = newFixture()
	f.obj(t, "attempts/cert-manager-03/002/attempt.json", func(m map[string]any) { m["id"] = "cert-manager-03/009" })
	b = cuBuild(t, f)
	if m := memberRow(t, b, "cert-manager-03"); m.Latest != "-" || m.AdmittedAttempt != "-" {
		t.Fatalf("the unreadable control: %+v", m)
	}
	refused("an earlier readable attempt named beside a later unreadable one", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/001"})), `membership.tsv cert-manager-03 names latest attempt cert-manager-03/001; attempts.tsv's latest target attempt of cert-manager-03 is cert-manager-03/002`)
	// Nor is the later one named while it is unreadable.
	refused("the later unreadable attempt named", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/002"})), `membership.tsv cert-manager-03 names latest attempt cert-manager-03/002, which attempts.tsv lists unreadable`)
	// Numeric order: 1000 follows 999. delta-05's attempts 999 and 1000
	// added to the inventory; naming 1000 reads back, naming 999 does not,
	// though 999 sorts after 1000 lexically.
	b = cuBuild(t, newFixture())
	numbered := func(latest string) []table {
		tables := baseTables(b)
		for i := range tables {
			if tables[i].name != "attempts.tsv" {
				continue
			}
			k := colIndex(t, tables[i], "attempt")
			for _, r := range tables[i].rows {
				if r[k] == "delta-05/001" {
					for _, n := range []string{"delta-05/999", "delta-05/1000"} {
						c := append([]string(nil), r...)
						c[k] = n
						tables[i].rows = append(tables[i].rows, c)
					}
					break
				}
			}
		}
		return editTables(t, tables, []tableEdit{
			{"membership.tsv", "target", "delta-05", map[string]string{"admitted_attempt": latest, "latest_attempt": latest}},
			{"targets.tsv", "target", "delta-05", map[string]string{"attempt": latest}},
			{"comparisons.tsv", "target", "delta-05", map[string]string{"target_attempt": latest}},
		})
	}
	refused("1000 after 999", numbered("delta-05/1000"), "")
	refused("999 before 1000", numbered("delta-05/999"), `membership.tsv delta-05 names latest attempt delta-05/999; attempts.tsv's latest target attempt of delta-05 is delta-05/1000`)
}

// TestOutsideRowsAreStructural (fixture N4, code CR7, semantic S8): a row
// outside the sample is accounted not collected under its own disposition,
// with no configuration use and no latest attempt read.
func TestOutsideRowsAreStructural(t *testing.T) {
	b := cuBuild(t, newFixture())
	for _, c := range []struct {
		name  string
		cells map[string]string
		want  string
	}{
		{"another disposition's text", map[string]string{"accounting": "not collected: MATCH in the collection record"}, `membership.tsv:\d+: a row outside the sample is accounted not collected under its own disposition`},
		{"a configuration use", map[string]string{"configured": "true"}, `membership.tsv:\d+: a row outside the sample with a configuration use or a latest attempt`},
		{"a latest attempt", map[string]string{"latest_attempt": "alpha-04/001"}, `membership.tsv:\d+: a row outside the sample with a configuration use or a latest attempt`},
	} {
		d := filepath.Join(t.TempDir(), "tables")
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := writeTables(d, editTables(t, baseTables(b), one("membership.tsv", "target", "alpha-04", c.cells))); err != nil {
			t.Fatal(err)
		}
		if _, err := readBase(d); err == nil || !regexp.MustCompile(c.want).MatchString(err.Error()) {
			t.Errorf("%s: readBase gives %v", c.name, err)
		}
	}
}

// TestUnpinnedRepairs: the repairs of 0fd6e59's reviews that no test pinned
// (code CR4, fixture N5), each with its diagnostic and its consequence.
func TestUnpinnedRepairs(t *testing.T) {
	// The outside-row skip in the counts (code PR6): a stray eligible
	// admission for the dropped alpha-04 adds nothing to the admission rows.
	f := newFixture()
	strayDropped(t, f, "eligible")
	b := cuBuild(t, f)
	if counts := blocksOf(t, b)["membership-counts"]; !strings.Contains(counts, "| Admission `eligible` | 5 | alpha-01, beta-02, cert-manager-03, delta-05, delta-06 |") {
		t.Errorf("PR6: counts:\n%s", counts)
	}
	// A stray named only in admission.tsv (code PR5, fixture M19).
	f = newFixture()
	tsv := "sessions/" + sAdmit + "/admission.tsv"
	f.files[tsv] = append(f.files[tsv], []byte("alpha-04\talpha-04/001\teligible\ttrue\t\n")...)
	b = cuBuild(t, f)
	if !hasFinding(b, "admission-tsv", "unknown", "alpha-04") || !strings.Contains(blocksOf(t, b)["membership-counts"], "| Outside the sample, with admission records | 1 | alpha-04 |") {
		t.Errorf("PR5: findings\n%s", findingsOf(b))
	}
	// Duplicate status diagnostics (code PR4, fixture M5, code CR6): two
	// admission.tsv rows giving bogus where admission.json gives eligible are
	// one finding of each kind.
	f = newFixture()
	tsvRows("delta-05", func(r []string) [][]string { r[2] = "bogus"; return [][]string{r, r} })(t, f, false)
	b = cuBuild(t, f)
	n := map[string]int{}
	for _, fd := range b.Findings {
		if fd.Subject == "delta-05" {
			n[fd.Check+"/"+fd.Condition]++
		}
	}
	if n["admission-status/unknown"] != 1 || n["admission-tsv/status"] != 1 || n["admission-tsv/repeated"] != 1 || len(n) != 3 {
		t.Errorf("PR4: findings on delta-05 %v", n)
	}
	// So with two admission.json entries, the rows held to every entry's
	// status.
	f = newFixture()
	withDuplicate(t, f, "delta-05", false, func(map[string]any) {})
	tsvRows("delta-05", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r, r} })(t, f, false)
	n = map[string]int{}
	for _, fd := range cuBuild(t, f).Findings {
		if fd.Subject == "delta-05" {
			n[fd.Check+"/"+fd.Condition]++
		}
	}
	if n["admission-tsv/status"] != 1 || n["admission-tsv/repeated"] != 1 {
		t.Errorf("PR4, two entries: findings on delta-05 %v", n)
	}
	// Dropped-row checks despite unreadable evidence (fixture M13): the
	// dropped alpha-04 in the manifest, its attempt contradicting its
	// directory.
	s := fxBaselineSpec()
	a4 := s.target("alpha-04")
	a4.dropped, a4.firstParty, a4.gomod, a4.config, a4.verdict = false, []string{"example.com/alpha"}, []string{"go.mod"}, "none", "changed"
	a4.doc = fxDoc([]string{"./cmd/win"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
	f = s.render()
	f.collection = strings.Replace(f.collection, "| MATCH | `4` |", "| DROPPED (unbuildable) | `4` |", 1)
	contradict(t, f, "alpha-04")
	b = cuBuild(t, f)
	if !hasFinding(b, "accounting-dropped", "attempts", "alpha-04") || memberRow(t, b, "alpha-04").Accounting != "unreadable: attempt alpha-04/001 (see findings)" {
		t.Errorf("M13: alpha-04 %+v\n%s", memberRow(t, b, "alpha-04"), findingsOf(b))
	}
	// PR1: a dropped row the manifest includes and the runner admitted gives
	// alpha more runner-admitted targets than preflight-passing rows, an
	// integrity contradiction disclosed, the counts unchanged.
	s = fxBaselineSpec()
	a4 = s.target("alpha-04")
	a4.dropped, a4.firstParty, a4.gomod, a4.config, a4.verdict = false, []string{"example.com/alpha"}, []string{"go.mod"}, "none", "changed"
	a4.doc = fxDoc([]string{"./cmd/win"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
	f = s.render()
	f.collection = strings.Replace(f.collection, "| MATCH | `4` |", "| DROPPED (unbuildable) | `4` |", 1)
	b = cuBuild(t, f)
	if pre := blocksOf(t, b)["preflight-and-admitted"]; !strings.Contains(pre, "| alpha | A | 1 | 2 | 0 | 1 |") ||
		!strings.Contains(pre, "Repositories with more runner-admitted targets than preflight-passing rows, an integrity contradiction the findings report: alpha (2 runner-admitted, 1 preflight-passing).") {
		t.Errorf("PR1: block:\n%s", pre)
	}
}

// TestNoBooleanIsNoZeroCount (code CR2, semantic S3): a repository whose
// boolean is undefined or not applicable shows no "0 of 0" count beside it,
// which would read as a measured zero.
func TestNoBooleanIsNoZeroCount(t *testing.T) {
	b := cuBuild(t, newFixture())
	block := blocksOf(t, b)["repositories"]
	if strings.Contains(block, "0 of 0") {
		t.Errorf("repositories block:\n%s", block)
	}
	for _, want := range []string{"| undefined: §14.5 exception |", "| not_applicable: class C |"} {
		if !strings.Contains(block, want) {
			t.Errorf("repositories block lacks %q:\n%s", want, block)
		}
	}
}
