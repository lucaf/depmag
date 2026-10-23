package main

import (
	"encoding/json"
	"fmt"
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
	// (the row check). One also claiming to be readable contradicts the
	// inventory, which lists cert-manager-03/002 unreadable: since the
	// review of e33b4b5 (code C1) a target of the manifest's readability is
	// the inventory's, and that reference refuses the claim before any
	// latest attempt is compared. With readability so bound, a target of
	// the manifest names a latest attempt only where the inventory lists
	// every attempt of it readable, so the latest reference's own refusal of
	// an unreadable latest attempt is implied by the two, and these edits no
	// longer reach it; the reference's other refusals stay reached (P17
	// above, 999 before 1000 below).
	readableToo := func(latest string) map[string]string {
		return map[string]string{"latest_attempt": latest, "readable": "true", "attempts": "2", "initial_attempts": "1", "rerun_attempts": "0",
			"configured_attempts": "1", "configured_first": "0", "configured_reruns": "1", "other_purpose_attempts": "0"}
	}
	refused("an earlier readable attempt named beside a later unreadable one", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/001"})), `membership.tsv:\d+: a latest attempt for a row whose attempts are not all readable`)
	refused("an earlier readable attempt named beside a later unreadable one, the row claimed readable", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		readableToo("cert-manager-03/001"))), `membership.tsv cert-manager-03 gives readable true; attempts.tsv lists 1 of its attempts unreadable`)
	// Nor is the later one named while it is unreadable.
	refused("the later unreadable attempt named", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"latest_attempt": "cert-manager-03/002"})), `membership.tsv:\d+: a latest attempt for a row whose attempts are not all readable`)
	refused("the later unreadable attempt named, the row claimed readable", editTables(t, baseTables(b), one("membership.tsv", "target", "cert-manager-03",
		readableToo("cert-manager-03/002"))), `membership.tsv cert-manager-03 gives readable true; attempts.tsv lists 1 of its attempts unreadable`)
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
	// though 999 sorts after 1000 lexically. Since the review of 71523a6
	// (fixture F2) a readable row's attempt cells are its attempts' in the
	// inventory, so the two are added as reruns and counted so, which keeps
	// the edit consistent everywhere but in the latest attempt it tests.
	b = cuBuild(t, newFixture())
	numbered := func(latest string) []table {
		tables := baseTables(b)
		for i := range tables {
			if tables[i].name != "attempts.tsv" {
				continue
			}
			k, p := colIndex(t, tables[i], "attempt"), colIndex(t, tables[i], "purpose")
			for _, r := range tables[i].rows {
				if r[k] == "delta-05/001" {
					for _, n := range []string{"delta-05/999", "delta-05/1000"} {
						c := append([]string(nil), r...)
						c[k], c[p] = n, "rerun"
						tables[i].rows = append(tables[i].rows, c)
					}
					break
				}
			}
		}
		return editTables(t, tables, []tableEdit{
			{"membership.tsv", "target", "delta-05", map[string]string{"admitted_attempt": latest, "latest_attempt": latest, "attempts": "3", "rerun_attempts": "2"}},
			{"targets.tsv", "target", "delta-05", map[string]string{"attempt": latest}},
			{"comparisons.tsv", "target", "delta-05", map[string]string{"target_attempt": latest}},
		})
	}
	refused("1000 after 999", numbered("delta-05/1000"), "")
	refused("999 before 1000", numbered("delta-05/999"), `membership.tsv delta-05 names latest attempt delta-05/999; attempts.tsv's latest target attempt of delta-05 is delta-05/1000`)
}

// TestOutsideRowsAreStructural (fixture N4, code CR7, semantic S8): a row
// outside the sample is accounted not collected under its own disposition,
// with no configuration use and no latest attempt read. A row outside the
// sample is a dropped row, so its one accounting is the dropped one's; since
// the review of e33b4b5 the vocabulary admits no other "not collected"
// value, and refuses another disposition's text before the row check, whose
// rule for it was removed as unreachable.
func TestOutsideRowsAreStructural(t *testing.T) {
	b := cuBuild(t, newFixture())
	for _, c := range []struct {
		name  string
		cells map[string]string
		want  string
	}{
		{"another disposition's text", map[string]string{"accounting": "not collected: MATCH in the collection record"}, `membership.tsv:\d+ accounting: "not collected: MATCH in the collection record" does not match`},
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
// moved outside the sample, an unreadable attempt counted for it, a
// dropped row renamed, and the manifest's side. The mirror cases (fixture F1
// at e33b4b5) follow on a target the manifest lists: its flag false (PA)
// and its accounting the lacking one's (PB).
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
		// A row the manifest lacks has no attempt in the inventory, so no
		// unreadable attempt is counted for it whatever its state (code C1's
		// P1 at e33b4b5). This replaces an expectation that read such a row
		// back accounted "unreadable: attempt delta-06/001": the generator
		// counts unreadable attempts for the manifest's subjects alone
		// (builder.attempts), so no archive gives that state, and admitting
		// it let a one-table edit change the published accounting.
		{"an unreadable attempt invented for it", func(m *MemberRow) {
			m.Readable, m.Unreadable, m.Accounting = false, 1, "unreadable: attempt delta-06/001 (see findings)"
		}, true, `unreadable attempts counted for a row the manifest does not hold, whose attempts are not inventoried`},
		{"an unreadable attempt invented for it, not admitted", func(m *MemberRow) {
			m.Readable, m.Unreadable, m.Accounting = false, 1, "unreadable: attempt delta-06/001 (see findings)"
			m.AdmissionState, m.Admission = "not_admitted", "unresolved_ownership"
		}, true, `unreadable attempts counted for a row the manifest does not hold, whose attempts are not inventoried`},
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
	// The membership target is the collection record's, a dropped row's
	// too (fixture F4's PD at e33b4b5): alpha-04 renamed alpha-09 is of its
	// repository, outside the sample and has no attempt, so only the record
	// refuses it.
	renamed := withMember(b, "alpha-04", func(m *MemberRow) { m.Target = "alpha-09" })
	readBackRefuses(t, "a dropped row renamed", baseTables(renamed), "")
	if code, out := checkRoot(t, f.collection, man, renamed); code != 2 ||
		!strings.Contains(out, "membership.tsv row 4 is not the collection record's alpha-04 of alpha, DROPPED (unbuildable)") {
		t.Errorf("a dropped row renamed: -check exits %d:\n%s", code, out)
	}
	// The membership repository is the collection record's too, where the
	// row check's prefix rule does not hold it (fixture F4's G2 at e33b4b5,
	// called implied there; a mutant dropping it survived the suite):
	// cert-manager-03, an accepted row the manifest lacks, given repository
	// "cert", which its target also begins with and which registration.tsv
	// need not list for a row the manifest does not hold.
	h := newFixture()
	withoutRow(t, h, 3)
	h.remove("attempts/cert-manager-03/")
	hb := cuBuild(t, h)
	hman := h.options().CommittedManifest
	if code, out := checkRoot(t, h.collection, hman, hb); code != 0 {
		t.Fatalf("the cert-manager-03 control: -check exits %d:\n%s", code, out)
	}
	cert := withMember(hb, "cert-manager-03", func(m *MemberRow) { m.Repository = "cert" })
	readBackRefuses(t, "a row the manifest lacks given another repository", baseTables(cert), "")
	if code, out := checkRoot(t, h.collection, hman, cert); code != 2 ||
		!strings.Contains(out, "membership.tsv row 3 is not the collection record's cert-manager-03 of cert-manager, MATCH") {
		t.Errorf("a row the manifest lacks given another repository: -check exits %d:\n%s", code, out)
	}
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
	// A repeated manifest row, which keeps every target listed once by
	// target and one row of the record each (fixture F4's G4 at e33b4b5).
	repeated := manifestEdit(func(m map[string]any) {
		ts := m["targets"].([]any)
		for _, x := range ts {
			if x.(map[string]any)["row"].(float64) == 5 {
				m["targets"] = append(ts, x)
				break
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
		{"a manifest row repeated, archive.tsv naming that manifest", repeated, rehash(repeated), `the committed manifest lists row 5 twice`},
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
	// The mirror cases (fixture F1 at e33b4b5), on a target the manifest
	// lists: delta-06 without admission records, undetermined because
	// admission.json has no entry for it. PA: its flag false, its accounting
	// the lacking one's and its comparison status cleared, as the reviewer's
	// probe has them, the edit carried through the inventory, which lists
	// the manifest's targets' attempts alone, and through the row's attempt
	// cells, which for a readable row the manifest does not hold count none
	// (fixture F2 at 71523a6), so that only the committed manifest refuses
	// it. Holding the flag to the manifest in one direction only would
	// publish a manifest of four targets here. PB: the flag kept and the
	// accounting alone the lacking one's, which the row check refuses in
	// this direction. Both hold at e33b4b5's code; they pin the two
	// directions its tests left open.
	g := newFixture()
	withoutAdmission(t, g, "delta-06")
	gb := cuBuild(t, g)
	gman := g.options().CommittedManifest
	if m := memberRow(t, gb, "delta-06"); !m.InManifest || m.AdmissionState != "undetermined" ||
		m.Accounting != "admission undetermined: admission.json has no entry for it" || m.Latest != "delta-06/001" {
		t.Fatalf("the mirror cases' control: delta-06 %+v", m)
	}
	if code, out := checkRoot(t, g.collection, gman, gb); code != 0 {
		t.Fatalf("the mirror cases' unchanged control: -check exits %d:\n%s", code, out)
	}
	const lacking = "admission undetermined: the manifest lacks it"
	paBase := withMember(gb, "delta-06", func(m *MemberRow) {
		m.InManifest, m.Accounting, m.ComparisonAdmission, m.Latest = false, lacking, "-", "-"
		m.Attempts, m.Initial = 0, 0
	})
	paBase.Attempts = nil
	for _, a := range gb.Attempts {
		if a.Kind != "target" || a.Subject != "delta-06" {
			paBase.Attempts = append(paBase.Attempts, a)
		}
	}
	readBackRefuses(t, "PA", baseTables(paBase), "")
	if code, out := checkRoot(t, g.collection, gman, paBase); code != 2 ||
		!strings.Contains(out, "membership.tsv row 6 (delta-06) gives in_archived_manifest false; the committed manifest lists it") {
		t.Errorf("PA: -check exits %d, want 2 naming the committed manifest:\n%s", code, out)
	}
	// The probe as given, the inventory still listing delta-06's attempt,
	// is refused by the table contract first.
	readBackRefuses(t, "PA, the inventory unchanged", baseTables(withMember(gb, "delta-06", func(m *MemberRow) {
		m.InManifest, m.Accounting, m.ComparisonAdmission = false, lacking, "-"
	})), `attempts.tsv delta-06/001 is a target attempt of delta-06, which membership.tsv does not list as a target of the manifest`)
	const pbWant = `a row is accounted as one the manifest lacks exactly where it is an accepted row the manifest lacks`
	pbBase := withMember(gb, "delta-06", func(m *MemberRow) { m.Accounting = lacking })
	readBackRefuses(t, "PB", baseTables(pbBase), pbWant)
	if code, out := checkRoot(t, g.collection, gman, pbBase); code != 2 || !strings.Contains(out, pbWant) {
		t.Errorf("PB: -check exits %d, want 2 naming %s:\n%s", code, pbWant, out)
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
	// A recorded checker failure is an authenticated record of no
	// comparison, made under eligible as a verdict is (fixture F4's PE at
	// e33b4b5): the runner's "checker_failure: exit N " with an empty start
	// error.
	f := newFixture()
	out := "checker_failure: exit 4 "
	f.files["comparisons/alpha-01/001/exit"] = []byte("4\n")
	f.files["comparisons/alpha-01/001/stdout"] = nil
	f.files["comparisons/alpha-01/001/stderr"] = []byte("scopecheck: internal error\n")
	f.obj(t, "comparisons/alpha-01/001/comparison.json", func(m map[string]any) { m["outcome"] = out })
	f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = out, 4 })
	fb := cuBuild(t, f)
	if c := comparisonRowOf(fb, "alpha-01"); c == nil || c.Outcome != "checker_failure" || c.Authenticated != "yes" || memberRow(t, fb, "alpha-01").ComparisonAdmission != "eligible" {
		t.Fatalf("the checker failure's control: %+v", c)
	}
	readBackRefuses(t, "the checker failure's control", baseTables(fb), "")
	readBackRefuses(t, "a checker failure under final_exclusion", editTables(t, baseTables(fb), one("membership.tsv", "target", "alpha-01",
		map[string]string{"comparison_admission": "final_exclusion"})), `membership.tsv:\d+: an authenticated comparison under a disposition not made as eligible`)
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

// TestReadabilityIsTheInventorys (code C1 at e33b4b5): a target of the
// manifest's unreadable attempts and readability are its attempts' in
// attempts.tsv, and a target with no attempt is readable, as the generator
// gives them; a row the manifest does not hold has no attempt in the
// inventory and no unreadable attempt counted, its readable cell false
// where the store holds a stray attempt, which is never read. The zero then
// says that the inventory records no unreadable attempt of it, not that no
// stray attempt exists or that one was readable. Each generated control
// reads back and passes -check without the archive; each edit is made to
// the base tables with the derived tables and blocks regenerated, so that
// -check refuses it for the inconsistency it names. Read back without the
// archive this is consistency with the committed inventory; only the
// archive check authenticates the inventory. The review of 71523a6 added
// two cases (fixture F1 and N1, code C-1 and N-1): the count held in the
// direction its other cases left open, an unreadable attempt the row no
// longer counts (Q1); and the zero rule held for a dropped row too, beside
// a generated dropped row whose store holds a stray attempt (QR2).
func TestReadabilityIsTheInventorys(t *testing.T) {
	type store struct {
		name string
		f    func(t *testing.T) *fixture
	}
	inventoried := func(b *Base, subject string) (n, unreadable int) {
		for _, a := range b.Attempts {
			if a.Kind == "target" && a.Subject == subject {
				n++
				if !a.Readable {
					unreadable++
				}
			}
		}
		return n, unreadable
	}
	sameOthers := func(name string, b, control *Base, target string) {
		t.Helper()
		for _, m := range control.Membership {
			if m.Target != target && memberRow(t, b, m.Target) != m {
				t.Errorf("%s: %s %+v; the control's %+v", name, m.Target, memberRow(t, b, m.Target), m)
			}
		}
	}
	// A row claimed readable carries its per-purpose counts, as the
	// column contract requires: n initial attempts.
	readableWith := func(m *MemberRow, n int) {
		m.Readable, m.Attempts, m.Initial = true, n, n
		m.Reruns, m.ConfiguredAttempts, m.ConfiguredFirst, m.ConfiguredReruns, m.OtherPurpose = 0, 0, 0, 0, 0
	}
	check := func(name string, f *fixture, b *Base, want string) {
		t.Helper()
		code, out := checkRoot(t, f.collection, f.options().CommittedManifest, b)
		switch {
		case want == "" && code != 0:
			t.Errorf("%s: -check exits %d, want 0:\n%s", name, code, out)
		case want != "" && (code != 2 || !strings.Contains(out, want)):
			t.Errorf("%s: -check exits %d, want 2 naming %s:\n%s", name, code, want, out)
		}
	}
	baseF := newFixture()
	base := cuBuild(t, baseF)
	// A target of the manifest with an unreadable attempt, and one with no
	// attempt at all, each generated.
	unreadableF := newFixture()
	contradict(t, unreadableF, "delta-06")
	ub := cuBuild(t, unreadableF)
	um := memberRow(t, ub, "delta-06")
	if n, u := inventoried(ub, "delta-06"); !um.InManifest || um.Readable || um.Unreadable != 1 || n != 1 || u != 1 || um.Latest != "-" ||
		um.Accounting != "unreadable: attempt delta-06/001 (see findings)" {
		t.Fatalf("the unreadable control: delta-06 %+v, %d inventoried, %d unreadable", um, n, u)
	}
	sameOthers("the unreadable control", ub, base, "delta-06")
	check("the unreadable control", unreadableF, ub, "")
	check("an unreadable attempt more than the inventory's", unreadableF, withMember(ub, "delta-06", func(m *MemberRow) { m.Unreadable = 2 }),
		"membership.tsv delta-06 gives 2 unreadable attempts; attempts.tsv lists 1 of its attempts unreadable")
	check("the unreadable target claimed readable", unreadableF, withMember(ub, "delta-06", func(m *MemberRow) { readableWith(m, 1) }),
		"membership.tsv delta-06 gives readable true; attempts.tsv lists 1 of its attempts unreadable")
	// Q1: the row still not readable, counting none of its unreadable
	// attempts and accounted as an admitted target not counted, which
	// changes its published accounting and its repository's exclusion
	// reason; only the count's equality refuses it.
	check("Q1: an unreadable attempt the inventory lists, not counted", unreadableF, withMember(ub, "delta-06", func(m *MemberRow) {
		m.Unreadable, m.Accounting = 0, "not counted: the admitted attempt is not established"
	}), "membership.tsv delta-06 gives 0 unreadable attempts; attempts.tsv lists 1 of its attempts unreadable")
	noneF := newFixture()
	noneF.remove("attempts/delta-06/")
	nb := cuBuild(t, noneF)
	if m, n := memberRow(t, nb, "delta-06"), len(nb.Attempts); !m.InManifest || !m.Readable || m.Unreadable != 0 || m.Attempts != 0 || m.Latest != "-" ||
		!hasFinding(nb, "attempts-none", "none", "delta-06") || n != len(base.Attempts)-1 {
		t.Fatalf("the no-attempt control: delta-06 %+v, %d attempts inventoried", m, n)
	}
	sameOthers("the no-attempt control", nb, base, "delta-06")
	check("the no-attempt control", noneF, nb, "")
	check("the target with no attempt claimed unreadable", noneF, withMember(nb, "delta-06", func(m *MemberRow) {
		m.Readable, m.Unreadable, m.Accounting = false, 1, "unreadable: attempt delta-06/001 (see findings)"
	}), "membership.tsv delta-06 gives 1 unreadable attempts; attempts.tsv lists 0 of its attempts unreadable")
	check("the target with no attempt claimed not readable", noneF, withMember(nb, "delta-06", func(m *MemberRow) { m.Readable = false }),
		"membership.tsv delta-06 gives readable false; attempts.tsv lists 0 of its attempts unreadable")
	// P2: a target not admitted whose one attempt the inventory lists
	// readable, its membership cells claiming it unreadable and naming no
	// latest attempt, which would evade the latest attempt's reference.
	naF := notAdmittedSpec().render()
	nab := cuBuild(t, naF)
	nam := memberRow(t, nab, "delta-06")
	if _, u := inventoried(nab, "delta-06"); nam.AdmissionState != "not_admitted" || !nam.Readable || nam.Latest != "delta-06/001" || u != 0 {
		t.Fatalf("P2's control: delta-06 %+v", nam)
	}
	check("P2's control", naF, nab, "")
	check("P2: a readable inventory claimed unreadable, no latest attempt named", naF, withMember(nab, "delta-06", func(m *MemberRow) {
		m.Readable, m.Unreadable, m.Latest, m.Accounting = false, 1, "-", "unreadable: attempt delta-06/001 (see findings)"
	}), "membership.tsv delta-06 gives 1 unreadable attempts; attempts.tsv lists 0 of its attempts unreadable")
	// An accepted row the manifest lacks whose store holds a stray attempt,
	// generated beside the same store without it: the stray attempt is a
	// store-subject finding, never read or inventoried, and changes the
	// row's readable cell and nothing else of the table.
	lacking := func(stray bool) *fixture {
		s := fxBaselineSpec()
		for _, a := range s.aggregates {
			if a.repo == "delta" {
				a.doc["first_party_modules"] = []string{"example.com/delta/a"}
			}
		}
		f := s.render()
		withoutRow(t, f, 6)
		f.remove("comparisons/delta-06/")
		if !stray {
			f.remove("attempts/delta-06/")
		}
		return f
	}
	plainF, strayF := lacking(false), lacking(true)
	plain, sb := cuBuild(t, plainF), cuBuild(t, strayF)
	m := memberRow(t, sb, "delta-06")
	if n, _ := inventoried(sb, "delta-06"); m.InManifest || m.Readable || m.Unreadable != 0 || m.Latest != "-" || n != 0 ||
		m.Accounting != "admission undetermined: the manifest lacks it" || !hasFinding(sb, "store-subject", "unknown", "attempts/delta-06") {
		t.Fatalf("the stray-attempt control: delta-06 %+v, %d inventoried\n%s", m, n, findingsOf(sb))
	}
	p, other := memberRow(t, plain, "delta-06"), m
	readableWith(&other, 0)
	if !p.Readable || p.Attempts != 0 || other != p {
		t.Errorf("the stray attempt changes more of delta-06 than its readable cell: %+v; without it %+v", m, p)
	}
	sameOthers("the stray-attempt control", sb, plain, "delta-06")
	if len(sb.Attempts) != len(plain.Attempts) {
		t.Errorf("the stray attempt is inventoried: %d attempts, %d without it", len(sb.Attempts), len(plain.Attempts))
	}
	check("the stray-attempt control", strayF, sb, "")
	check("the store without it", plainF, plain, "")
	// Readable, the row the manifest lacks has no stray attempt either, and
	// counts none (fixture F2 at 71523a6, its Q4 on an accepted row).
	check("a readable row the manifest lacks counting an attempt", plainF, withMember(plain, "delta-06", func(m *MemberRow) { readableWith(m, 1) }),
		"membership.tsv delta-06 counts 1 attempts (1 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose); "+
			"its target attempts in attempts.tsv give 0 attempts (0 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose)")
	// P1: an unreadable attempt invented for it; and code N-1's P3, its
	// stray attempt inventoried and named its latest.
	check("P1: an unreadable attempt counted for the row the manifest lacks", strayF, withMember(sb, "delta-06", func(m *MemberRow) {
		m.Unreadable, m.Accounting = 1, "unreadable: attempt delta-06/001 (see findings)"
	}), "unreadable attempts counted for a row the manifest does not hold, whose attempts are not inventoried")
	p3 := withMember(sb, "delta-06", func(m *MemberRow) { readableWith(m, 1); m.Latest = "delta-06/001" })
	for _, a := range sb.Attempts {
		if a.Kind == "target" && a.Subject == "delta-05" {
			a.Subject, a.Attempt = "delta-06", "delta-06/001"
			p3.Attempts = append(append([]AttemptRow(nil), sb.Attempts...), a)
			break
		}
	}
	check("P3: the stray attempt inventoried and named its latest", strayF, p3,
		"attempts.tsv delta-06/001 is a target attempt of delta-06, which membership.tsv does not list as a target of the manifest")
	// The dropped row outside the sample, alpha-04, whose store holds a
	// stray attempt: generated not readable, counting no unreadable
	// attempt, with nothing inventoried; and QR2, the dropped row with no
	// attempt given an unreadable count.
	droppedF := newFixture()
	droppedF.copyDir("attempts/alpha-01/001", "attempts/alpha-04/001")
	db := cuBuild(t, droppedF)
	if m, n := memberRow(t, db, "alpha-04"), len(db.Attempts); m.InManifest || m.Readable || m.Unreadable != 0 || m.Latest != "-" ||
		m.Accounting != "not collected: DROPPED (unbuildable) in the collection record" || n != len(base.Attempts) ||
		!hasFinding(db, "store-subject", "unknown", "attempts/alpha-04") {
		t.Fatalf("the dropped row's stray-attempt control: alpha-04 %+v, %d attempts inventoried\n%s", m, n, findingsOf(db))
	}
	check("the dropped row's stray-attempt control", droppedF, db, "")
	check("QR2: an unreadable attempt counted for the dropped row", baseF, withMember(base, "alpha-04", func(m *MemberRow) { m.Unreadable = 1 }),
		"unreadable attempts counted for a row the manifest does not hold, whose attempts are not inventoried")
}

// TestAttemptCellsAreTheInventorys (fixture F2 at 71523a6, its Q3, Q4 and
// Q7, under a scope direction relayed through the owner's session brief of
// 2026-10-23; fixture F1 and F2 at 7265a43, their S1 and Z1): a readable
// row's attempt cells are its target attempts' in attempts.tsv, by
// purpose, configured first where its numerically first attempt is
// configured and a configured rerun otherwise, and none for a row the
// manifest does not hold; a target accounted "unreadable: …" names exactly
// the attempts attempts.tsv lists unreadable of it, in numeric order, and
// that is the one accounting naming unreadable attempts. By hand, in the
// fixture: alpha-01 has one attempt, configured; cert-manager-03 an
// initial one and a configured rerun; alpha-04, dropped, none. The real
// archive has no rerun, no attempt of another purpose, no configured first
// attempt and no unreadable attempt, so stores generated here give them.
// Each generated control passes -check without the archive; each edit is
// made to the base tables with the derived tables and blocks regenerated,
// so that -check refuses it for the inconsistency it names, both counts in
// full. Read back without the archive this is consistency with the
// committed inventory; only the archive check authenticates it.
func TestAttemptCellsAreTheInventorys(t *testing.T) {
	check := func(name string, f *fixture, b *Base, want string) {
		t.Helper()
		code, out := checkRoot(t, f.collection, f.options().CommittedManifest, b)
		switch {
		case want == "" && code != 0:
			t.Errorf("%s: -check exits %d, want 0:\n%s", name, code, out)
		case want != "" && (code != 2 || !strings.Contains(out, want)):
			t.Errorf("%s: -check exits %d, want 2 naming %s:\n%s", name, code, want, out)
		}
	}
	counts := func(target string, got, want string) string {
		return "membership.tsv " + target + " counts " + got + "; its target attempts in attempts.tsv give " + want
	}
	tallyOfRow := func(m MemberRow) [7]int {
		return [7]int{m.Attempts, m.Initial, m.Reruns, m.ConfiguredAttempts, m.ConfiguredFirst, m.ConfiguredReruns, m.OtherPurpose}
	}
	bF := newFixture()
	bb := cuBuild(t, bF)
	for target, want := range map[string][7]int{"alpha-01": {1, 0, 0, 1, 1, 0, 0}, "cert-manager-03": {2, 1, 0, 1, 0, 1, 0}, "alpha-04": {0, 0, 0, 0, 0, 0, 0}} {
		if m := memberRow(t, bb, target); !m.Readable || tallyOfRow(m) != want {
			t.Fatalf("the baseline's %s %+v", target, m)
		}
	}
	check("the baseline", bF, bb, "")
	if m := memberRow(t, bb, "alpha-01"); m.Latest != "alpha-01/001" || m.AdmittedAttempt != "alpha-01/001" {
		t.Fatalf("the baseline's alpha-01 %+v", m)
	}
	const (
		alpha1   = "1 attempts (0 initial, 0 rerun, 1 configured: 1 first, 0 reruns; 0 of another purpose)"
		cm3      = "2 attempts (1 initial, 0 rerun, 1 configured: 0 first, 1 reruns; 0 of another purpose)"
		noneOfIt = "0 attempts (0 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose)"
	)
	for _, c := range []struct {
		name, target string
		edit         func(m *MemberRow)
		got, want    string
	}{
		{"Q3: two reruns added", "alpha-01", func(m *MemberRow) { m.Attempts, m.Reruns = 3, 2 },
			"3 attempts (0 initial, 2 rerun, 1 configured: 1 first, 0 reruns; 0 of another purpose)", alpha1},
		{"an attempt fewer", "cert-manager-03", func(m *MemberRow) { m.Attempts, m.Initial = 1, 0 },
			"1 attempts (0 initial, 0 rerun, 1 configured: 0 first, 1 reruns; 0 of another purpose)", cm3},
		{"the initial attempt counted a rerun, the total kept", "cert-manager-03", func(m *MemberRow) { m.Initial, m.Reruns = 0, 1 },
			"2 attempts (0 initial, 1 rerun, 1 configured: 0 first, 1 reruns; 0 of another purpose)", cm3},
		{"the initial attempt counted of another purpose, the total kept", "cert-manager-03", func(m *MemberRow) { m.Initial, m.OtherPurpose = 0, 1 },
			"2 attempts (0 initial, 0 rerun, 1 configured: 0 first, 1 reruns; 1 of another purpose)", cm3},
		{"a configured first attempt counted a configured rerun", "alpha-01", func(m *MemberRow) { m.ConfiguredFirst, m.ConfiguredReruns = 0, 1 },
			"1 attempts (0 initial, 0 rerun, 1 configured: 0 first, 1 reruns; 0 of another purpose)", alpha1},
		// The first configured attempt, which is the target's second: not
		// its first attempt, so a configured rerun.
		{"a configured rerun counted configured first", "cert-manager-03", func(m *MemberRow) { m.ConfiguredFirst, m.ConfiguredReruns = 1, 0 },
			"2 attempts (1 initial, 0 rerun, 1 configured: 1 first, 0 reruns; 0 of another purpose)", cm3},
		{"Q4: the dropped row counting attempts", "alpha-04", func(m *MemberRow) { m.Attempts, m.Initial = 3, 3 },
			"3 attempts (3 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose)", noneOfIt},
		// Z1, Q4's mirror: a readable target counting no attempt where the
		// inventory lists one, its latest and admitted attempt kept. A count
		// of none is compared like any other.
		{"Z1: a readable target counting no attempt", "alpha-01", func(m *MemberRow) { m.Attempts, m.ConfiguredAttempts, m.ConfiguredFirst = 0, 0, 0 },
			noneOfIt, alpha1},
	} {
		check(c.name, bF, withMember(bb, c.target, c.edit), counts(c.target, c.got, c.want))
	}
	// Which attempt is first is numeric, not the inventory's row order:
	// cert-manager-03's two attempts listed in the other order read back
	// as they are.
	swapped := *bb
	swapped.Attempts = append([]AttemptRow(nil), bb.Attempts...)
	var at []int
	for i, a := range swapped.Attempts {
		if a.Kind == "target" && a.Subject == "cert-manager-03" {
			at = append(at, i)
		}
	}
	if len(at) != 2 {
		t.Fatalf("cert-manager-03 has %d attempts inventoried", len(at))
	}
	swapped.Attempts[at[0]], swapped.Attempts[at[1]] = swapped.Attempts[at[1]], swapped.Attempts[at[0]]
	check("cert-manager-03's attempts listed in the other order", bF, &swapped, "")
	// A rerun, generated: delta-05 given an earlier unconfigured attempt.
	rs := fxBaselineSpec()
	rs.target("delta-05").earlier = []fxAttempt{{"none", rs.target("delta-05").doc}}
	rF := rs.render()
	rb := cuBuild(t, rF)
	if m := memberRow(t, rb, "delta-05"); !m.Readable || tallyOfRow(m) != [7]int{2, 1, 1, 0, 0, 0, 0} || m.Latest != "delta-05/002" {
		t.Fatalf("the rerun control: delta-05 %+v", m)
	}
	check("the rerun control", rF, rb, "")
	check("the rerun counted initial", rF, withMember(rb, "delta-05", func(m *MemberRow) { m.Initial, m.Reruns = 2, 0 }),
		counts("delta-05", "2 attempts (2 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose)",
			"2 attempts (1 initial, 1 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose)"))
	// An attempt of another purpose, generated: delta-06's one attempt
	// records a purpose not of the runner's three.
	oF := newFixture()
	oF.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["purpose"] = "retry" })
	ob := cuBuild(t, oF)
	if m := memberRow(t, ob, "delta-06"); !m.Readable || tallyOfRow(m) != [7]int{1, 0, 0, 0, 0, 0, 1} {
		t.Fatalf("the other-purpose control: delta-06 %+v", m)
	}
	check("the other-purpose control", oF, ob, "")
	check("the attempt of another purpose counted initial", oF, withMember(ob, "delta-06", func(m *MemberRow) { m.Initial, m.OtherPurpose = 1, 0 }),
		counts("delta-06", "1 attempts (1 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 0 of another purpose)",
			"1 attempts (0 initial, 0 rerun, 0 configured: 0 first, 0 reruns; 1 of another purpose)"))
	// The unreadable accounting's attempts. Q7: delta-06's one unreadable
	// attempt, the accounting naming another. Two unreadable attempts of
	// cert-manager-03, generated: the accounting naming one of them, and
	// both out of numeric order.
	accounted := func(target, got, want string) string {
		return fmt.Sprintf("membership.tsv %s is accounted %q; attempts.tsv's unreadable attempts of it give %q", target, got, want)
	}
	uF := newFixture()
	contradict(t, uF, "delta-06")
	ub := cuBuild(t, uF)
	const u6 = "unreadable: attempt delta-06/001 (see findings)"
	if m := memberRow(t, ub, "delta-06"); m.Readable || m.Accounting != u6 {
		t.Fatalf("the unreadable control: delta-06 %+v", m)
	}
	check("the unreadable control", uF, ub, "")
	const q7 = "unreadable: attempt delta-06/007 (see findings)"
	check("Q7: an attempt the inventory does not list named", uF, withMember(ub, "delta-06", func(m *MemberRow) { m.Accounting = q7 }),
		accounted("delta-06", q7, u6))
	// S1: the attempt the inventory lists unreadable named with one more,
	// which a prefix or a containment comparison would accept.
	const s1 = "unreadable: attempt delta-06/001,delta-06/007 (see findings)"
	check("S1: an attempt the inventory does not list named beside its own", uF, withMember(ub, "delta-06", func(m *MemberRow) { m.Accounting = s1 }),
		accounted("delta-06", s1, u6))
	tF := newFixture()
	for _, n := range []string{"001", "002"} {
		tF.obj(t, "attempts/cert-manager-03/"+n+"/attempt.json", func(m map[string]any) { m["id"] = "cert-manager-03/009" })
	}
	tb := cuBuild(t, tF)
	const both = "unreadable: attempt cert-manager-03/001,cert-manager-03/002 (see findings)"
	if m := memberRow(t, tb, "cert-manager-03"); m.Readable || m.Unreadable != 2 || m.Accounting != both {
		t.Fatalf("the two-unreadable control: cert-manager-03 %+v", m)
	}
	check("the two-unreadable control", tF, tb, "")
	for _, got := range []string{"unreadable: attempt cert-manager-03/002 (see findings)", "unreadable: attempt cert-manager-03/002,cert-manager-03/001 (see findings)"} {
		check("the two unreadable attempts named as "+got, tF, withMember(tb, "cert-manager-03", func(m *MemberRow) { m.Accounting = got }),
			accounted("cert-manager-03", got, both))
	}
	// The order is numeric, not lexical: the two renumbered 999 and 1000 in
	// the inventory, the accounting naming 999 first and then, lexically,
	// 1000 first.
	renumbered := *tb
	renumbered.Attempts = append([]AttemptRow(nil), tb.Attempts...)
	for i, a := range renumbered.Attempts {
		switch a.Attempt {
		case "cert-manager-03/001":
			renumbered.Attempts[i].Attempt = "cert-manager-03/999"
		case "cert-manager-03/002":
			renumbered.Attempts[i].Attempt = "cert-manager-03/1000"
		}
	}
	const numeric, lexical = "unreadable: attempt cert-manager-03/999,cert-manager-03/1000 (see findings)",
		"unreadable: attempt cert-manager-03/1000,cert-manager-03/999 (see findings)"
	check("the two renumbered, named in numeric order", tF, withMember(&renumbered, "cert-manager-03", func(m *MemberRow) { m.Accounting = numeric }), "")
	check("the two renumbered, named in lexical order", tF, withMember(&renumbered, "cert-manager-03", func(m *MemberRow) { m.Accounting = lexical }),
		accounted("cert-manager-03", lexical, numeric))
	// "unreadable: …" is the vocabulary's one accounting naming unreadable
	// attempts. Since the review of 7265a43, under a direction relayed
	// through the owner's session brief of 2026-10-23, it admits no "not
	// counted: unreadable attempt …", which the generator never wrote: it
	// accounts a target with an unreadable attempt "unreadable: …" before
	// it renders any cause (targetChecks, accounting). The fixture review's
	// P17 store: cert-manager-03 admitted and readable, not counted because
	// its admission observation disagrees with its document. Its generated
	// accounting passes; the removed form in its place is refused by the
	// accounting column's contract, which names the column and the value.
	// The unreadable accounting's reference is keyed on "unreadable: " and
	// does not reach it.
	pF := newFixture()
	pF.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
	pb := cuBuild(t, pF)
	if m := memberRow(t, pb, "cert-manager-03"); m.AdmissionState != "admitted" || !m.Readable || m.Unreadable != 0 || m.Accounting != "not counted: findings on the target" {
		t.Fatalf("P17's control: cert-manager-03 %+v", m)
	}
	check("P17's control", pF, pb, "")
	const removed = "not counted: unreadable attempt cert-manager-03/007"
	code, out := checkRoot(t, pF.collection, pF.options().CommittedManifest, withMember(pb, "cert-manager-03", func(m *MemberRow) { m.Accounting = removed }))
	if want := regexp.MustCompile(`membership\.tsv:\d+ accounting: "` + regexp.QuoteMeta(removed) + `" does not match `); code != 2 || !want.MatchString(out) {
		t.Errorf("the removed form in P17's accounting: -check exits %d, want 2 naming %s:\n%s", code, want, out)
	}
}
