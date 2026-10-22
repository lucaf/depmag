package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Three facts kept apart (the reviews of 0fd6e59: semantic V1–V3, fixture
// FX1–FX6, code C1–C3): whether a row is in the reporting sample, from its
// collection disposition and manifest membership; the admission
// assessment; and whether the target's attempts are readable. The
// accounting renders them and decides none of them.

// notAdmittedSpec is the baseline with delta-06 held at a gate by the
// runner (unresolved_ownership on both admission records, its disposition
// the runner's not_compared one).
func notAdmittedSpec() *fxSpec {
	s := fxBaselineSpec()
	s.target("delta-06").status = "unresolved_ownership"
	return s
}

// contradict makes a target's only attempt record contradict its directory:
// the attempt is unreadable.
func contradict(t *testing.T, f *fixture, target string) {
	t.Helper()
	f.obj(t, "attempts/"+target+"/001/attempt.json", func(m map[string]any) { m["id"] = target + "/009" })
}

// withRecord gives a target a checker record, copied from delta-05's, and
// names it in the target's disposition.
func withRecord(t *testing.T, f *fixture, target string) {
	t.Helper()
	f.copyDir("comparisons/delta-05/001", "comparisons/"+target+"/001")
	f.entry(t, "sessions/"+sCompare+"/comparisons.json", target, func(m map[string]any) { m["record"] = fxStore + "/comparisons/" + target + "/001" })
}

// TestAdmissionStatesWithReadability: each of the three admission states,
// with readable and with unreadable attempt evidence, is written, read back
// through the table contract and accounted (semantic V1, fixture FX1, code
// C1). By hand: an unreadable attempt is accounted unreadable whatever the
// state, which keeps its status; the repository of an undetermined target
// is unavailable with it named, of a target not admitted computed from
// delta-05 alone, of an admitted target not validated unavailable naming it.
func TestAdmissionStatesWithReadability(t *testing.T) {
	const unread = "unreadable: attempt delta-06/001 (see findings)"
	for _, c := range []struct {
		name                         string
		store                        func(t *testing.T) *fixture
		exit                         int
		state, admission, accounting string
		attempt                      string
		rate                         string // delta's repositories.tsv rate
	}{
		{"admitted, readable", func(t *testing.T) *fixture { return newFixture() }, 0, "admitted", "eligible", "compared: one checker run", "delta-06/001", "0/2"},
		{"admitted, unreadable", func(t *testing.T) *fixture { f := newFixture(); contradict(t, f, "delta-06"); return f },
			1, "admitted", "eligible", unread, "-", "unavailable: admitted targets not validated: delta-06"},
		{"not admitted, readable", func(t *testing.T) *fixture { return notAdmittedSpec().render() },
			0, "not_admitted", "unresolved_ownership", "not admitted: unresolved_ownership", "-", "0/1"},
		{"not admitted, unreadable", func(t *testing.T) *fixture { f := notAdmittedSpec().render(); contradict(t, f, "delta-06"); return f },
			1, "not_admitted", "unresolved_ownership", unread, "-", "0/1"},
		{"undetermined, readable", func(t *testing.T) *fixture {
			f := newFixture()
			statusEdit("delta-06", "bogus", "bogus")(t, f, false)
			return f
		}, 1, "undetermined", "-", "admission undetermined: a status the runner does not write", "-", "unavailable: admission undetermined: delta-06"},
		{"undetermined, unreadable", func(t *testing.T) *fixture {
			f := newFixture()
			statusEdit("delta-06", "bogus", "bogus")(t, f, false)
			contradict(t, f, "delta-06")
			return f
		}, 1, "undetermined", "-", unread, "-", "unavailable: admission undetermined: delta-06"},
	} {
		code, stderr, out := runCommand(t, c.store(t))
		if code != c.exit {
			t.Errorf("%s: exit %d, want %d:\n%s", c.name, code, c.exit, stderr)
			continue
		}
		b, err := readBase(out)
		if err != nil {
			t.Errorf("%s: the tables do not read back: %v", c.name, err)
			continue
		}
		m := memberRow(t, b, "delta-06")
		if m.AdmissionState != c.state || m.Admission != c.admission || m.Accounting != c.accounting || m.AdmittedAttempt != c.attempt {
			t.Errorf("%s: delta-06 state %q, admission %q, attempt %q, accounted %q", c.name, m.AdmissionState, m.Admission, m.AdmittedAttempt, m.Accounting)
		}
		rp := tsvRowBy(t, tableNamed(t, derivedTables(derivedOf(t, b)), "repositories.tsv"), "repository", "delta")
		if rp["rate"] != c.rate {
			t.Errorf("%s: delta's rate %q, want %q", c.name, rp["rate"], c.rate)
		}
		// delta-05 is independent of all of it.
		if targetRowOf(b, "delta-05") == nil {
			t.Errorf("%s: delta-05 is not counted", c.name)
		}
	}
}

// strayDropped gives the dropped row alpha-04, outside the manifest, an
// admission.json entry and an admission.tsv row with the given status
// (fixture review probes P6 and P6b, code C3).
func strayDropped(t *testing.T, f *fixture, status string) {
	t.Helper()
	f.edit(t, "sessions/"+sAdmit+"/admission.json", func(v any) any {
		l := v.([]any)
		for _, e := range l {
			if e.(map[string]any)["target"] == "alpha-01" {
				c := map[string]any{}
				for k, x := range e.(map[string]any) {
					c[k] = x
				}
				c["target"], c["attempt"], c["status"] = "alpha-04", "alpha-04/001", status
				return append(l, c)
			}
		}
		return l
	})
	tsv := "sessions/" + sAdmit + "/admission.tsv"
	f.files[tsv] = append(f.files[tsv], []byte("alpha-04\talpha-04/001\t"+status+"\ttrue\t\n")...)
}

// TestDroppedRowsAndTheSample: membership of the reporting sample is the
// collection disposition and the manifest's, never the admission records'.
// alpha-04 is the record's dropped row. Outside the manifest, stray
// admission records for it of any status are findings and add nothing:
// alpha keeps its control results (alpha-01 alone, 1/2, configured). In the
// manifest, alpha-04 is a membership contradiction, in the sample: with its
// admission undetermined, alpha's rate is unavailable and its
// configuration unknown, both naming alpha-04, never computed without it.
func TestDroppedRowsAndTheSample(t *testing.T) {
	control := cuBuild(t, newFixture())
	rc := repoNamed(t, derivedOf(t, control), "alpha")
	if rc.Admitted != 1 || rc.Rate == nil || rc.Rate.String() != "1/2" || rc.Configured != "configured" {
		t.Fatalf("the control: alpha %+v", rc)
	}
	for _, status := range []string{"eligible", "bogus", "final_exclusion"} {
		name := "P6/P6b, a stray " + status + " admission for the dropped row outside the manifest"
		f := newFixture()
		strayDropped(t, f, status)
		code, stderr, out := runCommand(t, f)
		if code != 1 {
			t.Errorf("%s: exit %d:\n%s", name, code, stderr)
			continue
		}
		b, err := readBase(out)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !hasFinding(b, "admission-extra", "unknown", "alpha-04") {
			t.Errorf("%s: no admission-extra finding:\n%s", name, findingsOf(b))
		}
		m := memberRow(t, b, "alpha-04")
		if m.InManifest || m.Accounting != "not collected: DROPPED (unbuildable) in the collection record" || m.AdmissionState != "-" || m.AdmittedAttempt != "-" ||
			comparisonRowOf(b, "alpha-04") != nil {
			t.Errorf("%s: alpha-04 %+v", name, m)
		}
		r := repoNamed(t, derivedOf(t, b), "alpha")
		if r.Admitted != rc.Admitted || r.Rate == nil || r.Rate.String() != "1/2" || r.Configured != "configured" || len(r.Undetermined) != 0 || len(r.ConfigUnknown) != 0 {
			t.Errorf("%s: alpha %+v; want its control", name, r)
		}
		if counts := blocksOf(t, b)["membership-counts"]; !strings.Contains(counts, "| Outside the sample, with admission records | 1 | alpha-04 |") {
			t.Errorf("%s: membership-counts block:\n%s", name, counts)
		}
	}
	// In the manifest, its admission undetermined.
	s := fxBaselineSpec()
	a4 := s.target("alpha-04")
	a4.dropped, a4.firstParty, a4.gomod, a4.config, a4.verdict = false, []string{"example.com/alpha"}, []string{"go.mod"}, "none", "changed"
	a4.doc = fxDoc([]string{"./cmd/win"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
	f := s.render()
	f.collection = strings.Replace(f.collection, "| MATCH | `4` |", "| DROPPED (unbuildable) | `4` |", 1)
	statusEdit("alpha-04", "bogus", "bogus")(t, f, false)
	b := cuBuild(t, f)
	if !hasFinding(b, "manifest-includes-dropped", "included", "alpha-04") || !hasFinding(b, "admission-status", "unknown", "alpha-04") {
		t.Errorf("the dropped row in the manifest: findings\n%s", findingsOf(b))
	}
	m := memberRow(t, b, "alpha-04")
	if !m.InManifest || m.AdmissionState != "undetermined" || m.Accounting != "admission undetermined: a status the runner does not write" {
		t.Errorf("the dropped row in the manifest: %+v", m)
	}
	d := derivedOf(t, b)
	r := repoNamed(t, d, "alpha")
	if r.Admitted != 1 || strings.Join(r.Undetermined, ",") != "alpha-04" || r.RateWhy != "unavailable: admission undetermined: alpha-04" ||
		r.Configured != "unknown" || strings.Join(r.ConfigUnknown, ",") != "alpha-04" {
		t.Errorf("the dropped row in the manifest: alpha %+v", r)
	}
	for _, cr := range d.Criteria {
		if cr.Stratum != "application" && !strings.Contains(cr.Excluded, "alpha (unknown: the configuration use of alpha-04 is not established, so it is in neither homogeneous part)") {
			t.Errorf("the dropped row in the manifest: %s / %s excludes %q", cr.Stratum, cr.Criterion, cr.Excluded)
		}
	}
}

// TestNotAdmittedChecks: the checks of an established non-admission run
// whatever its accounting and its readability (fixture FX2, semantic V3):
// no checker record, and a disposition that is the comparison session's own
// record of no comparison. The comparison session reassesses admission, so
// its status is not a vote on the admission session's and may give another
// recognised reason; it must be a status the runner writes, not eligible,
// with the outcome that status gives.
func TestNotAdmittedChecks(t *testing.T) {
	for _, c := range []struct {
		name     string
		store    func(t *testing.T) *fixture
		findings []string // check/cond on delta-06
		state    string
	}{
		{"the control", func(t *testing.T) *fixture { return notAdmittedSpec().render() }, nil, "not_admitted"},
		{"a checker record", func(t *testing.T) *fixture { f := notAdmittedSpec().render(); withRecord(t, f, "delta-06"); return f },
			[]string{"accounting-not-admitted/disposition-run", "accounting-not-admitted/records"}, "not_admitted"},
		{"a checker record, the attempt unreadable", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			withRecord(t, f, "delta-06")
			contradict(t, f, "delta-06")
			return f
		}, []string{"accounting-not-admitted/disposition-run", "accounting-not-admitted/records"}, "not_admitted"},
		{"different recognised reasons", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			tsvRows("delta-06", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r} })(t, f, false)
			return f
		}, []string{"admission-tsv/status"}, "not_admitted"},
		{"different recognised reasons and a checker record", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			tsvRows("delta-06", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r} })(t, f, false)
			withRecord(t, f, "delta-06")
			return f
		}, []string{"accounting-not-admitted/disposition-run", "accounting-not-admitted/records", "admission-tsv/status"}, "not_admitted"},
		{"different recognised reasons, the attempt unreadable and a checker record", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			tsvRows("delta-06", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r} })(t, f, false)
			withRecord(t, f, "delta-06")
			contradict(t, f, "delta-06")
			return f
		}, []string{"accounting-not-admitted/disposition-run", "accounting-not-admitted/records", "admission-tsv/status"}, "not_admitted"},
		{"the disposition gives eligible", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["admission"] = "eligible" })
			return f
		}, []string{"accounting-not-admitted/outcome", "comparison-admission/not-admitted"}, "not_admitted"},
		{"the disposition gives a status the runner does not write", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) {
				m["admission"], m["outcome"] = "bogus", "not_compared: target not admitted (bogus)"
			})
			return f
		}, []string{"comparison-admission/not-admitted"}, "not_admitted"},
		{"the disposition's outcome is not its own status's", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["outcome"] = "not_compared: target not admitted (final_exclusion)" })
			return f
		}, []string{"accounting-not-admitted/outcome"}, "not_admitted"},
		{"the comparison session reassessing to another recognised reason", func(t *testing.T) *fixture {
			s := fxBaselineSpec()
			s.target("delta-06").status, s.target("delta-06").reassessed = "final_exclusion", "unresolved_ownership"
			return s.render()
		}, nil, "not_admitted"},
		// The comparison session's fresh admitTarget never gives
		// final_exclusion, which only the owner's exclusions set, and never
		// runs the checker for a target it does not admit (semantic S2,
		// fixture N3): a disposition saying so is no record of it.
		{"the disposition gives final_exclusion", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) {
				m["admission"], m["outcome"] = "final_exclusion", "not_compared: target not admitted (final_exclusion)"
			})
			return f
		}, []string{"comparison-admission/not-admitted"}, "not_admitted"},
		{"the disposition names a checker record the store lacks (fixture P18)", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["record"] = fxStore + "/comparisons/delta-06/001" })
			return f
		}, []string{"accounting-not-admitted/disposition-run"}, "not_admitted"},
		{"the disposition records scopecheck exit 0", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["scopecheck_exit"] = 0 })
			return f
		}, []string{"accounting-not-admitted/disposition-run"}, "not_admitted"},
		{"the disposition records scopecheck exit 1", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["scopecheck_exit"] = 1 })
			return f
		}, []string{"accounting-not-admitted/disposition-run"}, "not_admitted"},
		// A missing disposition is one finding; a present empty one is
		// held field by field (code CR8, fixture M10).
		{"no disposition", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.edit(t, "sessions/"+sCompare+"/comparisons.json", func(v any) any {
				var out []any
				for _, e := range v.([]any) {
					if e.(map[string]any)["target"] != "delta-06" {
						out = append(out, e)
					}
				}
				return out
			})
			return f
		}, []string{"accounting-not-admitted/no-disposition"}, "not_admitted"},
		{"an empty disposition", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["admission"], m["outcome"], m["ratio"] = "", "", "" })
			return f
		}, []string{"accounting-not-admitted/outcome", "accounting-not-admitted/ratio", "comparison-admission/not-admitted"}, "not_admitted"},
		{"the disposition's ratio is not the runner's", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["ratio"] = "3/3" })
			return f
		}, []string{"accounting-not-admitted/ratio"}, "not_admitted"},
		// Warnings are scopecheck's output, which a record of no comparison
		// has none of (code review at 4bb404e, nit 3).
		{"the disposition records scopecheck warnings", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["scopecheck_warnings"] = []string{"scopecheck: warning: x"} })
			return f
		}, []string{"accounting-not-admitted/disposition-run"}, "not_admitted"},
		// Two dispositions select neither (semantic F2 at 4bb404e): the
		// duplicate is the one finding, none is held to the runner's record
		// and no reassessment is read from either, whichever comes first.
		{"two dispositions, the second another recognised reason", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			withDisposition(t, f, "delta-06", false, func(m map[string]any) {
				m["admission"], m["outcome"] = "evidence_failure", "not_compared: target not admitted (evidence_failure)"
			})
			return f
		}, []string{"comparison-dup/duplicate"}, "not_admitted"},
		{"two dispositions, the first another recognised reason", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			withDisposition(t, f, "delta-06", true, func(m map[string]any) {
				m["admission"], m["outcome"] = "evidence_failure", "not_compared: target not admitted (evidence_failure)"
			})
			return f
		}, []string{"comparison-dup/duplicate"}, "not_admitted"},
		{"two dispositions, one recording a checker run", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			withDisposition(t, f, "delta-06", false, func(m map[string]any) { m["scopecheck_exit"] = 0 })
			return f
		}, []string{"comparison-dup/duplicate"}, "not_admitted"},
		// The store's checker record is the non-admission's own finding,
		// which no number of dispositions suppresses (fixture F4's PF at
		// e33b4b5).
		{"two dispositions and a checker record", func(t *testing.T) *fixture {
			f := notAdmittedSpec().render()
			withRecord(t, f, "delta-06")
			withDisposition(t, f, "delta-06", false, func(map[string]any) {})
			return f
		}, []string{"accounting-not-admitted/records", "comparison-dup/duplicate"}, "not_admitted"},
	} {
		b := cuBuild(t, c.store(t))
		// The comparison session's status as membership.tsv gives it, and the
		// counts' disclosure of a reassessment: only a recognised reason the
		// fresh assessment can give, other than the agreed one, is disclosed;
		// eligible, final_exclusion and a status the runner does not write
		// are findings and are not (fixture FR1 at 4bb404e, its MU1 and MU2).
		wantStatus, disclosed := map[string]string{
			"the disposition gives eligible": "eligible", "the disposition gives a status the runner does not write": "unknown",
			"the disposition gives final_exclusion": "final_exclusion", "the comparison session reassessing to another recognised reason": "unresolved_ownership",
			"an empty disposition": "unknown", "no disposition": "-", "two dispositions, the second another recognised reason": "-",
			"two dispositions, the first another recognised reason": "-", "two dispositions, one recording a checker run": "-",
			"two dispositions and a checker record": "-",
		}[c.name], "0 | none"
		if wantStatus == "" {
			wantStatus = "unresolved_ownership"
		}
		if c.name == "the comparison session reassessing to another recognised reason" {
			disclosed = "1 | delta-06 (admission final_exclusion, comparison unresolved_ownership)"
		}
		if m := memberRow(t, b, "delta-06"); m.ComparisonAdmission != wantStatus {
			t.Errorf("%s: delta-06's comparison_admission %q, want %q", c.name, m.ComparisonAdmission, wantStatus)
		}
		if counts := blocksOf(t, b)["membership-counts"]; !strings.Contains(counts, reassessedRow+" "+disclosed+" |") {
			t.Errorf("%s: the counts disclose\n%s\nwant %s", c.name, counts, disclosed)
		}
		var on []string
		for _, fd := range b.Findings {
			if fd.Subject == "delta-06" && fd.Check != "attempt-identity" && !strings.HasPrefix(fd.Check, "config-") {
				on = append(on, fd.Check+"/"+fd.Condition)
			}
		}
		if got, want := strings.Join(sortedStrings(on), ","), strings.Join(c.findings, ","); got != want {
			t.Errorf("%s: findings on delta-06 %s, want %s\n%s", c.name, got, want, findingsOf(b))
		}
		if m := memberRow(t, b, "delta-06"); m.AdmissionState != c.state {
			t.Errorf("%s: delta-06 %+v", c.name, m)
		}
	}
	// Different recognised reasons are an established non-admission, and the
	// accounting and the counts say why.
	f := notAdmittedSpec().render()
	tsvRows("delta-06", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r} })(t, f, false)
	b := cuBuild(t, f)
	if m := memberRow(t, b, "delta-06"); m.Admission != "-" || m.Accounting != "not admitted: its records give different statuses, none eligible" {
		t.Errorf("different reasons: delta-06 %+v", m)
	}
	if r := repoNamed(t, derivedOf(t, b), "delta"); r.Admitted != 1 || len(r.Undetermined) != 0 || r.Rate == nil {
		t.Errorf("different reasons: delta %+v; want delta-05 alone, its rate defined", r)
	}
	if counts := blocksOf(t, b)["membership-counts"]; !strings.Contains(counts, "| Not admitted, the records giving different statuses, none eligible | 1 | delta-06 |") {
		t.Errorf("different reasons: membership-counts block:\n%s", counts)
	}
}

func sortedStrings(xs []string) []string {
	out := append([]string(nil), xs...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// TestAdmittedAttemptIsBound (fixture FX3, code N1): membership.tsv's
// admitted_attempt is the attempt targets.tsv counts and comparisons.tsv
// pairs, counted or not, and the target's latest; an edit substituting
// another attempt of the same target, the archived earlier one included, or
// removing it, is refused on read-back. An admitted target without a
// validated selection keeps "-" on both sides.
func TestAdmittedAttemptIsBound(t *testing.T) {
	refused := func(name string, tables []table, edits []tableEdit, want string) {
		t.Helper()
		d := filepath.Join(t.TempDir(), "tables")
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := writeTables(d, editTables(t, tables, edits)); err != nil {
			t.Fatal(err)
		}
		if _, err := readBase(d); err == nil || !regexp.MustCompile(want).MatchString(err.Error()) {
			t.Errorf("%s: readBase gives %v, want a refusal matching %s", name, err, want)
		}
	}
	base := baseTables(cuBuild(t, newFixture()))
	refused("an earlier attempt of the counted cert-manager-03", base, one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"admitted_attempt": "cert-manager-03/001"}), `membership.tsv:\d+: an admitted attempt that is not the target's latest`)
	refused("an earlier attempt, latest edited alike", base, one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"admitted_attempt": "cert-manager-03/001", "latest_attempt": "cert-manager-03/001"}), `targets.tsv cert-manager-03 counts attempt cert-manager-03/002; membership.tsv admits cert-manager-03/001`)
	refused("no admitted attempt for the counted cert-manager-03", base, one("membership.tsv", "target", "cert-manager-03",
		map[string]string{"admitted_attempt": "-"}), `membership.tsv:\d+: a configuration use with no admitted attempt`)
	// An uncounted comparison: foxy-08's observation differs from its
	// document, so its surface is not validated while its selection is.
	f := msSpec().render()
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "foxy-08", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
	b := cuBuild(t, f)
	if m, c := memberRow(t, b, "foxy-08"), comparisonRowOf(b, "foxy-08"); m.AdmittedAttempt != "foxy-08/001" || c == nil || c.TargetAttempt != "foxy-08/001" || c.Outcome != "not_validated" {
		t.Fatalf("foxy-08: %+v, %+v", m, c)
	}
	ms := baseTables(b)
	refused("an uncounted comparison pairing another attempt", ms, one("comparisons.tsv", "target", "foxy-08",
		map[string]string{"target_attempt": "foxy-08/002"}), `comparisons.tsv foxy-08 pairs target attempt foxy-08/002; membership.tsv admits foxy-08/001`)
	refused("an uncounted target's admitted attempt not archived", ms, []tableEdit{
		{"membership.tsv", "target", "foxy-08", map[string]string{"admitted_attempt": "foxy-08/002", "latest_attempt": "foxy-08/002"}},
		{"comparisons.tsv", "target", "foxy-08", map[string]string{"target_attempt": "foxy-08/002"}},
	}, `membership.tsv foxy-08 admits attempt foxy-08/002, which attempts.tsv does not list readable`)
	refused("an uncounted comparison with no attempt beside an admitted one", ms, one("comparisons.tsv", "target", "foxy-08",
		map[string]string{"target_attempt": "-"}), `comparisons.tsv foxy-08 pairs target attempt -; membership.tsv admits foxy-08/001`)
	// Legitimate absence: an admitted target with two admission entries has
	// no selection and a not_validated comparison with none; read back.
	f = newFixture()
	withDuplicate(t, f, "alpha-01", false, func(map[string]any) {})
	b = cuBuild(t, f)
	if m, c := memberRow(t, b, "alpha-01"), comparisonRowOf(b, "alpha-01"); m.AdmissionState != "admitted" || m.AdmittedAttempt != "-" || c == nil || c.TargetAttempt != "-" {
		t.Errorf("alpha-01 with no selection: %+v, %+v", m, c)
	}
	refused("an admitted attempt the comparison does not pair", baseTables(b), one("membership.tsv", "target", "alpha-01",
		map[string]string{"admitted_attempt": "alpha-01/001"}), `comparisons.tsv alpha-01 pairs target attempt -; membership.tsv admits alpha-01/001`)
}

// TestFixtureReviewProbes: the fixture review's counterexamples at 0fd6e59,
// under their identifiers. P6 and P6b are in TestDroppedRowsAndTheSample.
func TestFixtureReviewProbes(t *testing.T) {
	// P5: an unrecognised status in admission.tsv alone.
	f := newFixture()
	statusEdit("delta-05", "eligible", "bogus")(t, f, false)
	b := cuBuild(t, f)
	m := memberRow(t, b, "delta-05")
	if m.AdmissionState != "undetermined" || m.Accounting != "admission undetermined: a status the runner does not write" || targetRowOf(b, "delta-05") != nil {
		t.Errorf("P5: delta-05 %+v", m)
	}
	found := false
	for _, fd := range b.Findings {
		found = found || fd.Check == "admission-status" && fd.Subject == "delta-05" && fd.Detail == `admission.tsv status "bogus" is not one of the runner's`
	}
	if !found || !hasFinding(b, "admission-tsv", "status", "delta-05") {
		t.Errorf("P5: findings\n%s", findingsOf(b))
	}
	// P7: delta-05 removed from both admission files keeps its comparison
	// disposition, which comparison-extra names; delta-05 is undetermined.
	f = newFixture()
	f.edit(t, "sessions/"+sAdmit+"/admission.json", func(v any) any {
		var out []any
		for _, e := range v.([]any) {
			if e.(map[string]any)["target"] != "delta-05" {
				out = append(out, e)
			}
		}
		return out
	})
	tsvRows("delta-05", func([]string) [][]string { return nil })(t, f, false)
	b = cuBuild(t, f)
	if !hasFinding(b, "comparison-extra", "unknown", "delta-05") || !hasFinding(b, "admission-missing", "absent", "delta-05") {
		t.Errorf("P7: findings\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "delta-05"); m.AdmissionState != "undetermined" || m.Accounting != "admission undetermined: admission.json has no entry for it" || comparisonRowOf(b, "delta-05") != nil {
		t.Errorf("P7: delta-05 %+v", m)
	}
	// P8: the manifest lacks the accepted row 6, and neither admission file
	// has delta-06: an expected target missing from the manifest, in the
	// intended population, its admission undetermined; delta's rate is not
	// computed without it.
	f = newFixture()
	f.manifests(t, func(m map[string]any) {
		var out []any
		for _, x := range m["targets"].([]any) {
			if x.(map[string]any)["row"].(float64) != 6 {
				out = append(out, x)
			}
		}
		m["targets"] = out
	})
	f.edit(t, "sessions/"+sAdmit+"/admission.json", func(v any) any {
		var out []any
		for _, e := range v.([]any) {
			if e.(map[string]any)["target"] != "delta-06" {
				out = append(out, e)
			}
		}
		return out
	})
	tsvRows("delta-06", func([]string) [][]string { return nil })(t, f, false)
	code, stderr, out := runCommand(t, f)
	if code != 1 {
		t.Fatalf("P8: exit %d:\n%s", code, stderr)
	}
	if b, err := readBase(out); err != nil {
		t.Errorf("P8: %v", err)
	} else {
		m := memberRow(t, b, "delta-06")
		r := repoNamed(t, derivedOf(t, b), "delta")
		if m.InManifest || m.AdmissionState != "undetermined" || m.Accounting != "admission undetermined: the manifest lacks it" ||
			!hasFinding(b, "manifest-lacks-row", "absent", "delta-06") || r.RateWhy != "unavailable: admission undetermined: delta-06" {
			t.Errorf("P8: delta-06 %+v; delta rate %q\n%s", m, r.RateWhy, findingsOf(b))
		}
	}
}
