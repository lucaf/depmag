package main

import (
	"encoding/json"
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
	claims := map[string]string{
		"P9a2: records giving unresolved_ownership":         "admission.json gives delta-06/001 (unresolved_ownership); admission.tsv gives delta-06/001 (unresolved_ownership)",
		"P9b: records giving eligible":                      "admission.json gives delta-06/001 (eligible); admission.tsv gives delta-06/001 (eligible)",
		"records giving a status the runner does not write": "admission.json gives delta-06/001 (bogus); admission.tsv gives delta-06/001 (bogus)",
		"records eligible then final_exclusion":             "admission.json gives delta-06/001 (eligible), delta-06/001 (final_exclusion); admission.tsv gives delta-06/001 (eligible)",
		"records final_exclusion then eligible":             "admission.json gives delta-06/001 (eligible), delta-06/001 (final_exclusion); admission.tsv gives delta-06/001 (eligible)",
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
		// What the stray records claim is disclosed with its source, apart
		// from the assessment (semantic F3 at 4bb404e).
		if want := claims[c.name]; want != "" && !strings.Contains(findingsOf(b), "admission records for a target not in the manifest, none read as its admission: "+want) {
			t.Errorf("%s: the stray records' claims are not disclosed as %q:\n%s", c.name, want, findingsOf(b))
		}
		m := memberRow(t, b, "delta-06")
		if m.InManifest || m.AdmissionState != "undetermined" || m.Admission != "-" || m.AdmittedAttempt != "-" || m.Configured != "-" || m.ComparisonAdmission != "-" ||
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

// reassessedRow is the membership-counts row that discloses the comparison
// session's reassessment.
const reassessedRow = "| Not admitted, the comparison session giving another recognised reason (informational, no finding) |"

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
		s.target("delta-06").status, s.target("delta-06").reassessed = "final_exclusion", "unresolved_ownership"
		return s.render()
	}
	const row = reassessedRow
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
	// A row whose attempts are not all readable names no latest attempt
	// (the row check); one also claiming to be readable is held to the
	// inventory (the references), which names neither.
	readableToo := func(latest string) map[string]string {
		return map[string]string{"latest_attempt": latest, "readable": "true", "attempts": "2", "initial_attempts": "1", "rerun_attempts": "0",
			"configured_attempts": "1", "configured_first": "0", "configured_reruns": "1", "other_purpose_attempts": "0"}
	}
	refused("an earlier readable attempt named beside a later unreadable one", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/001"})), `membership.tsv:\d+: a latest attempt for a row whose attempts are not all readable`)
	refused("an earlier readable attempt named beside a later unreadable one, the row claimed readable", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		readableToo("cert-manager-03/001"))), `membership.tsv cert-manager-03 names latest attempt cert-manager-03/001; attempts.tsv's latest target attempt of cert-manager-03 is cert-manager-03/002`)
	// Nor is the later one named while it is unreadable.
	refused("the later unreadable attempt named", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/002"})), `membership.tsv:\d+: a latest attempt for a row whose attempts are not all readable`)
	refused("the later unreadable attempt named, the row claimed readable", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		readableToo("cert-manager-03/002"))), `membership.tsv cert-manager-03 names latest attempt cert-manager-03/002, which attempts.tsv lists unreadable`)
	// An earlier unreadable attempt beside a readable latest one: the row is
	// unreadable and names none; naming the inventory's readable latest is
	// refused by the row check alone, the reference holding.
	f = newFixture()
	f.obj(t, "attempts/cert-manager-03/001/attempt.json", func(m map[string]any) { m["id"] = "cert-manager-03/009" })
	b = cuBuild(t, f)
	if m := memberRow(t, b, "cert-manager-03"); m.Latest != "-" || m.Unreadable != 1 {
		t.Fatalf("the earlier-unreadable control: %+v", m)
	}
	refused("the readable latest named beside an earlier unreadable one", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/002"})), `membership.tsv:\d+: a latest attempt for a row whose attempts are not all readable`)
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

// readBackRefuses writes tables and reads them back under the contract:
// want "" requires the read to succeed, otherwise a refusal matching want.
func readBackRefuses(t *testing.T, name string, tables []table, want string) {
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

// checkRoot writes a module root holding the collection record, the
// committed manifest given, and the tables and generated blocks of b, the
// derived ones regenerated from b, so that they agree with one another as an
// editor regenerating them from edited base tables would leave them; and
// runs -check on it without the archive.
func checkRoot(t *testing.T, collection string, manifest []byte, b *Base) (int, string) {
	t.Helper()
	root := t.TempDir()
	write := func(rel string, data []byte) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(collectionRecord, []byte(collection))
	write(committedManifest, manifest)
	d, err := deriveBase(b)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := spliceBlocks(string(readFile(t, resultsDoc)), renderBlocks(b, d))
	if err != nil {
		t.Fatal(err)
	}
	write(resultsRecord, []byte(doc))
	if err := writeTables(filepath.Join(root, dataDirRel), append(baseTables(b), derivedTables(d)...)); err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	code := run([]string{"-check", "-root", root}, &buf)
	return code, buf.String()
}

// withMember is b with one membership row edited, the rest shared.
func withMember(b *Base, target string, edit func(m *MemberRow)) *Base {
	c := *b
	c.Membership = append([]MemberRow(nil), b.Membership...)
	for i := range c.Membership {
		if c.Membership[i].Target == target {
			edit(&c.Membership[i])
		}
	}
	return &c
}

// TestMissingManifestReadBack (semantic F1, fixture FR2 at 4bb404e): the
// missing-manifest rule holds where the committed tables are read back
// without the archive. delta-06, an accepted row, is absent from the
// manifest and its stray admission records give eligible (the P9b store of
// TestAcceptedRowTheManifestLacks). Each edit below is made to the base
// tables with the derived tables and blocks regenerated from them, so that
// only the contract and the committed records stand between it and a
// passing -check: the admission-state edits the reviews reported, the
// obsolete accounting value, a reason other than the manifest's, the row
// moved outside the sample, and the manifest flag disagreeing with the
// committed manifest in either direction.
func TestMissingManifestReadBack(t *testing.T) {
	s := fxBaselineSpec()
	for _, a := range s.aggregates {
		if a.repo == "delta" {
			a.doc["first_party_modules"] = []string{"example.com/delta/a"}
		}
	}
	f := s.render()
	withoutRow(t, f, 6)
	f.remove("attempts/delta-06/")
	f.remove("comparisons/delta-06/")
	b := cuBuild(t, f)
	man := f.options().CommittedManifest
	if m := memberRow(t, b, "delta-06"); m.InManifest || m.AdmissionState != "undetermined" || m.Accounting != "admission undetermined: the manifest lacks it" {
		t.Fatalf("the control's delta-06 %+v", m)
	}
	if m := memberRow(t, b, "delta-06"); m.ComparisonAdmission != "-" {
		t.Errorf("the control's delta-06 gives its stray disposition's status %q", m.ComparisonAdmission)
	}
	if code, out := checkRoot(t, f.collection, man, b); code != 0 {
		t.Fatalf("the unchanged control: -check exits %d:\n%s", code, out)
	}
	const lacks = `an accepted row the manifest lacks with an admission other than undetermined`
	for _, c := range []struct {
		name     string
		edit     func(m *MemberRow)
		contract bool // refused by the table contract alone
		want     string
	}{
		{"R1: not admitted under the stray records' status", func(m *MemberRow) {
			m.AdmissionState, m.Admission, m.Accounting = "not_admitted", "unresolved_ownership", "not admitted: unresolved_ownership"
		}, true, lacks},
		{"R1b: not admitted under differing statuses", func(m *MemberRow) {
			m.AdmissionState, m.Accounting = "not_admitted", "not admitted: its records give different statuses, none eligible"
		}, true, lacks},
		{"R2: admitted, as the stray records claim", func(m *MemberRow) {
			m.AdmissionState, m.Admission, m.Accounting = "admitted", "eligible", "not counted: the admitted attempt is not established"
		}, true, lacks},
		{"R3: the obsolete accounting value", func(m *MemberRow) {
			m.AdmissionState, m.Admission, m.Accounting = "admitted", "eligible", "not counted: the target is not in the archived manifest"
		}, true, `membership.tsv:\d+ accounting`},
		{"undetermined under another reason", func(m *MemberRow) { m.Accounting = "admission undetermined: admission.json has no entry for it" }, true,
			`a row is accounted as one the manifest lacks exactly where it is an accepted row the manifest lacks`},
		{"a comparison status for it", func(m *MemberRow) { m.ComparisonAdmission = "eligible" }, true, `a comparison status for a row the manifest does not hold`},
		{"moved outside the sample", func(m *MemberRow) {
			m.Disposition, m.AdmissionState, m.Accounting = "DROPPED (unbuildable)", "-", "not collected: DROPPED (unbuildable) in the collection record"
		}, false, `membership.tsv row 6 is not the collection record's delta-06 of delta, MATCH`},
		{"the flag claiming the manifest lists it", func(m *MemberRow) {
			m.InManifest, m.Accounting = true, "admission undetermined: admission.json has no entry for it"
		}, false, `membership.tsv row 6 \(delta-06\) gives in_archived_manifest true; the committed manifest does not list it`},
	} {
		e := withMember(b, "delta-06", c.edit)
		want := ""
		if c.contract {
			want = c.want
		}
		readBackRefuses(t, c.name, baseTables(e), want)
		code, out := checkRoot(t, f.collection, man, e)
		if code != 2 || !regexp.MustCompile(c.want).MatchString(out) {
			t.Errorf("%s: -check exits %d, want 2 naming %s:\n%s", c.name, code, c.want, out)
		}
	}
	// An unreadable row keeps its unreadable accounting whatever its state
	// (check 4); the manifest lacking it still leaves it undetermined, which
	// the state guard alone holds where the accounting says unreadable.
	unreadable := func(st, adm string) func(m *MemberRow) {
		return func(m *MemberRow) {
			m.Readable, m.Unreadable, m.Accounting = false, 1, "unreadable: attempt delta-06/001 (see findings)"
			m.AdmissionState, m.Admission = st, adm
		}
	}
	readBackRefuses(t, "an unreadable row the manifest lacks, undetermined", baseTables(withMember(b, "delta-06", unreadable("undetermined", "-"))), "")
	readBackRefuses(t, "an unreadable row the manifest lacks, not admitted", baseTables(withMember(b, "delta-06", unreadable("not_admitted", "unresolved_ownership"))), lacks)
	// The obsolete wording on a runner-admitted target of the manifest that
	// is not counted: refused by the accounting vocabulary alone (R3b).
	p17 := newFixture()
	p17.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
	pb := cuBuild(t, p17)
	if m := memberRow(t, pb, "cert-manager-03"); m.AdmissionState != "admitted" || targetRowOf(pb, "cert-manager-03") != nil {
		t.Fatalf("R3b's control: %+v", m)
	}
	readBackRefuses(t, "R3b: the obsolete accounting value on a target of the manifest", baseTables(withMember(pb, "cert-manager-03", func(m *MemberRow) {
		m.Accounting = "not counted: the target is not in the archived manifest"
	})), `membership.tsv:\d+ accounting`)
	// The committed manifest's side: the manifest edited, archive.tsv's
	// digest of it edited alike or not.
	manifestEdit := func(edit func(m map[string]any)) []byte {
		var m map[string]any
		if err := json.Unmarshal(man, &m); err != nil {
			t.Fatal(err)
		}
		edit(m)
		out, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	drop1 := manifestEdit(func(m map[string]any) {
		var out []any
		for _, x := range m["targets"].([]any) {
			if x.(map[string]any)["row"].(float64) != 1 {
				out = append(out, x)
			}
		}
		m["targets"] = out
	})
	extra := manifestEdit(func(m map[string]any) {
		ts := m["targets"].([]any)
		x := map[string]any{}
		for k, v := range ts[0].(map[string]any) {
			x[k] = v
		}
		x["row"] = 99
		m["targets"] = append(ts, x)
	})
	other := manifestEdit(func(m map[string]any) {
		for _, x := range m["targets"].([]any) {
			if x.(map[string]any)["row"].(float64) == 5 {
				x.(map[string]any)["repository"] = "alpha"
			}
		}
	})
	pattern := manifestEdit(func(m map[string]any) {
		for _, x := range m["targets"].([]any) {
			if x.(map[string]any)["row"].(float64) == 5 {
				x.(map[string]any)["pattern"] = "./elsewhere"
			}
		}
	})
	rehash := func(m []byte) *Base { c := *b; c.ManifestSHA256 = sha256Hex(m); return &c }
	for _, c := range []struct {
		name     string
		manifest []byte
		b        *Base
		want     string
	}{
		{"a manifest archive.tsv does not name", pattern, b, `archive.tsv gives manifest_sha256 [0-9a-f]{64}; the committed manifest's is [0-9a-f]{64}`},
		{"the flag claiming a row the manifest lacks", drop1, rehash(drop1), `membership.tsv row 1 \(alpha-01\) gives in_archived_manifest true; the committed manifest does not list it`},
		{"a manifest target membership does not list", extra, rehash(extra), `the committed manifest's target alpha-99 has row 99, which membership.tsv does not list`},
		{"a manifest row of another repository", other, rehash(other), `the committed manifest's row 5 is alpha-05; the collection record's is delta-05`},
		{"a manifest the strict reader refuses", append([]byte(`{"unknown": 1, `), man[1:]...), b, `the committed manifest: strict/`},
		{"a membership row missing", man, func() *Base {
			c := *b
			c.Membership = nil
			for _, m := range b.Membership {
				if m.Target != "alpha-04" {
					c.Membership = append(c.Membership, m)
				}
			}
			return &c
		}(), `membership.tsv has 5 rows; the collection record 6`},
		{"a membership row too many", man, func() *Base {
			c := *b
			c.Membership = append([]MemberRow(nil), b.Membership...)
			for _, m := range b.Membership {
				if m.Target == "alpha-04" {
					m.Row, m.Target = 7, "alpha-07"
					c.Membership = append(c.Membership, m)
				}
			}
			return &c
		}(), `membership.tsv has 7 rows; the collection record 6`},
	} {
		code, out := checkRoot(t, f.collection, c.manifest, c.b)
		if code != 2 || !regexp.MustCompile(c.want).MatchString(out) {
			t.Errorf("%s: -check exits %d, want 2 naming %s:\n%s", c.name, code, c.want, out)
		}
	}
}

// TestOwnerExclusionAndTheComparisonsStatus (fixture FR1 at 4bb404e, its
// MU9): one owner-excluded admission, both admission records final_exclusion,
// generated by the command. The comparison session's fresh assessment never
// gives final_exclusion, which only the owner's exclusions set, and those
// exclude only a target that was not eligible (admit.go, applyExclusions),
// so its status is that other reason. Given as unresolved_ownership: exit 0,
// no finding, disclosed in the counts. Given as final_exclusion: exit 1, the
// comparison-admission finding on delta-06, nothing disclosed.
func TestOwnerExclusionAndTheComparisonsStatus(t *testing.T) {
	excluded := func() *fixture {
		s := fxBaselineSpec()
		s.target("delta-06").status, s.target("delta-06").reassessed = "final_exclusion", "unresolved_ownership"
		return s.render()
	}
	impossible := excluded()
	impossible.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) {
		m["admission"], m["outcome"] = "final_exclusion", "not_compared: target not admitted (final_exclusion)"
	})
	for _, c := range []struct {
		name      string
		f         *fixture
		exit      int
		findings  string
		status    string
		disclosed string
	}{
		{"the comparison session's own reason", excluded(), 0, "", "unresolved_ownership", "1 | delta-06 (admission final_exclusion, comparison unresolved_ownership)"},
		{"final_exclusion, which it cannot give", impossible, 1, "comparison-admission/not-admitted", "final_exclusion", "0 | none"},
	} {
		code, stderr, out := runCommand(t, c.f)
		if code != c.exit {
			t.Errorf("%s: exit %d, want %d:\n%s", c.name, code, c.exit, stderr)
			continue
		}
		b, err := readBase(out)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var all []string
		for _, fd := range b.Findings {
			all = append(all, fd.Check+"/"+fd.Condition+" "+fd.Subject)
		}
		want := ""
		if c.findings != "" {
			want = c.findings + " delta-06"
		}
		if strings.Join(all, ",") != want {
			t.Errorf("%s: findings %v, want %q", c.name, all, want)
		}
		m := memberRow(t, b, "delta-06")
		if m.AdmissionState != "not_admitted" || m.Admission != "final_exclusion" || m.ComparisonAdmission != c.status {
			t.Errorf("%s: delta-06 %+v", c.name, m)
		}
		if counts := blocksOf(t, b)["membership-counts"]; !strings.Contains(counts, reassessedRow+" "+c.disclosed+" |") {
			t.Errorf("%s: the counts:\n%s", c.name, counts)
		}
	}
}

// TestLatestAttemptBothWays (fixture N3, semantic F5 at 4bb404e): where a
// latest attempt is defined, a target of the manifest whose attempts are
// all readable, membership.tsv names one; "-" beside a readable inventory
// attempt is refused, for a target not admitted (R7) and for one whose
// admission is undetermined in the manifest (R8). Where it is not defined it
// stays "-": a row outside the sample, a row the manifest lacks, and an
// unreadable one (TestLatestAttemptIsTheInventorys).
func TestLatestAttemptBothWays(t *testing.T) {
	notAdmitted := cuBuild(t, notAdmittedSpec().render())
	undeterminedStore := newFixture()
	withoutAdmission(t, undeterminedStore, "delta-06")
	undetermined := cuBuild(t, undeterminedStore)
	for _, c := range []struct {
		name  string
		b     *Base
		state string
	}{
		{"R7: a target not admitted", notAdmitted, "not_admitted"},
		{"R8: an admission undetermined", undetermined, "undetermined"},
	} {
		if m := memberRow(t, c.b, "delta-06"); m.AdmissionState != c.state || m.Latest != "delta-06/001" {
			t.Fatalf("%s: the control's delta-06 %+v", c.name, m)
		}
		readBackRefuses(t, c.name+", the control", baseTables(c.b), "")
		readBackRefuses(t, c.name, editTables(t, baseTables(c.b), one("membership.tsv", "target", "delta-06", map[string]string{"latest_attempt": "-"})),
			`membership.tsv delta-06 names no latest attempt; attempts.tsv's latest target attempt of delta-06 is delta-06/001`)
	}
	if m := memberRow(t, notAdmitted, "alpha-04"); m.Latest != "-" || m.InManifest {
		t.Errorf("the row outside the sample: %+v", m)
	}
}

// TestComparisonStatusAgainstItsOutcome (fixture N2 at 4bb404e): the
// comparison session's status, where the contract relates it to the
// outcome. A comparison the command authenticated was made under eligible
// (comparison-admission otherwise takes it out); a row the manifest does not
// hold has no status of that session's, its disposition being stray. An
// unauthenticated comparison may carry any status, and a target not
// admitted any its reassessment can give.
func TestComparisonStatusAgainstItsOutcome(t *testing.T) {
	b := cuBuild(t, newFixture())
	tables := baseTables(b)
	for _, c := range []struct {
		name, target string
		cells        map[string]string
		want         string
	}{
		{"an authenticated comparison under final_exclusion", "alpha-01", map[string]string{"comparison_admission": "final_exclusion"},
			`membership.tsv:\d+: an authenticated comparison under a disposition not made as eligible`},
		{"an authenticated comparison with no disposition", "alpha-01", map[string]string{"comparison_admission": "-"},
			`membership.tsv:\d+: an authenticated comparison under a disposition not made as eligible`},
		{"a status for the row outside the sample", "alpha-04", map[string]string{"comparison_admission": "eligible"},
			`membership.tsv:\d+: a comparison status for a row the manifest does not hold`},
		{"the class C target under another status, its outcome not the checker's", "beta-02", map[string]string{"comparison_admission": "final_exclusion"}, ""},
	} {
		readBackRefuses(t, c.name, editTables(t, tables, one("membership.tsv", "target", c.target, c.cells)), c.want)
	}
}

// TestDiagnosticDeduplicationIsPerCheckAndTarget (code review nit 4 and
// fixture N1 at 4bb404e): what one check reported for one target suppresses
// nothing of another check's, nor another target's. delta-05's admission.tsv
// rows give final_exclusion, an admission-tsv status finding, and
// "tsv-status final_exclusion", a status the runner does not write; delta-05
// and delta-06 each give "bogus".
func TestDiagnosticDeduplicationIsPerCheckAndTarget(t *testing.T) {
	f := newFixture()
	tsvRows("delta-05", func(r []string) [][]string {
		a, c := append([]string(nil), r...), append([]string(nil), r...)
		a[2], c[2] = "final_exclusion", "tsv-status final_exclusion"
		return [][]string{a, c}
	})(t, f, false)
	b := cuBuild(t, f)
	if !strings.Contains(findingsOf(b), `admission-status/unknown admission delta-05: admission.tsv status "tsv-status final_exclusion" is not one of the runner's`) ||
		!strings.Contains(findingsOf(b), "admission-tsv/status admission delta-05: admission.tsv status final_exclusion, admission.json eligible") {
		t.Errorf("one check's report suppressed another's:\n%s", findingsOf(b))
	}
	f = newFixture()
	for _, id := range []string{"delta-05", "delta-06"} {
		tsvRows(id, func(r []string) [][]string { r[2] = "bogus"; return [][]string{r} })(t, f, false)
	}
	b = cuBuild(t, f)
	for _, id := range []string{"delta-05", "delta-06"} {
		if !hasFinding(b, "admission-status", "unknown", id) || !hasFinding(b, "admission-tsv", "status", id) {
			t.Errorf("%s's findings suppressed by another target's:\n%s", id, findingsOf(b))
		}
	}
}

// TestStrayTSVRowClaims: an admission.tsv row for a target admission.json
// does not list is disclosed with what it claims, and read as nothing:
// delta-06 lacked by the manifest and listed by admission.tsv alone.
func TestStrayTSVRowClaims(t *testing.T) {
	f := fxBaselineSpec().render()
	f.edit(t, "sessions/"+sAdmit+"/admission.json", func(v any) any {
		var out []any
		for _, e := range v.([]any) {
			if e.(map[string]any)["target"] != "delta-06" {
				out = append(out, e)
			}
		}
		return out
	})
	withoutRow(t, f, 6)
	f.remove("attempts/delta-06/")
	f.remove("comparisons/delta-06/")
	b := cuBuild(t, f)
	if !strings.Contains(findingsOf(b), "admission-tsv/unknown admission delta-06: admission.tsv names a target admission.json does not, giving delta-06/001 (eligible)") {
		t.Errorf("the row's claim is not disclosed:\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "delta-06"); m.AdmissionState != "undetermined" || m.Admission != "-" || m.Accounting != "admission undetermined: the manifest lacks it" {
		t.Errorf("delta-06 %+v", m)
	}
}
