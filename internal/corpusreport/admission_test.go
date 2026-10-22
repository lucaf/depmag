package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Admission selection (semantic review N1, code review C-1, fixture review
// 1 at 2b52978): which attempt a target's admission selects is validated
// once, and configuration use reads only that validated selection. The
// reviewers' counterexamples: duplicate admission.json entries, whose order
// moved a configuration classification and a separated-reading figure;
// admission.json and admission.tsv naming different attempts; an admission
// that is not the store's latest.

// withDuplicate inserts a copy of a target's admission.json entry, changed
// by edit, before or after the original.
func withDuplicate(t *testing.T, f *fixture, target string, before bool, edit func(m map[string]any)) {
	t.Helper()
	f.edit(t, "sessions/"+sAdmit+"/admission.json", func(v any) any {
		l := v.([]any)
		for i, e := range l {
			if e.(map[string]any)["target"] != target {
				continue
			}
			b, _ := json.Marshal(e)
			var c map[string]any
			_ = json.Unmarshal(b, &c)
			edit(c)
			out := append([]any(nil), l[:i]...)
			if before {
				out = append(out, c, e)
			} else {
				out = append(out, e, c)
			}
			return append(out, l[i+1:]...)
		}
		t.Fatalf("admission.json has no entry for %s", target)
		return v
	})
}

// statusEdit sets a target's status in admission.json and in its
// admission.tsv row.
func statusEdit(target, inJSON, inTSV string) func(t *testing.T, f *fixture, _ bool) {
	return func(t *testing.T, f *fixture, _ bool) {
		f.entry(t, "sessions/"+sAdmit+"/admission.json", target, func(m map[string]any) { m["status"] = inJSON })
		tsvRows(target, func(r []string) [][]string { r[2] = inTSV; return [][]string{r} })(t, f, false)
	}
}

// tsvRows replaces a target's admission.tsv row with the rows edit makes of
// it, in place.
func tsvRows(target string, edit func(row []string) [][]string) func(t *testing.T, f *fixture, _ bool) {
	return func(t *testing.T, f *fixture, _ bool) {
		name := "sessions/" + sAdmit + "/admission.tsv"
		var out []string
		found := false
		for _, l := range strings.Split(strings.TrimSuffix(string(f.files[name]), "\n"), "\n") {
			if c := strings.Split(l, "\t"); c[0] == target {
				found = true
				for _, r := range edit(c) {
					out = append(out, strings.Join(r, "\t"))
				}
				continue
			}
			out = append(out, l)
		}
		if !found {
			t.Fatalf("admission.tsv has no row for %s", target)
		}
		f.files[name] = []byte(strings.Join(out, "\n") + "\n")
	}
}

// semanticN1Spec is semantic review N1's store A: delta-05 admitted on its
// configured rerun 002 under E, its initial 001 unconfigured; delta-06
// under E too, changed.
func semanticN1Spec() *fxSpec {
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	s := fxBaselineSpec()
	d5, d6 := s.target("delta-05"), s.target("delta-06")
	d5.earlier = []fxAttempt{{"none", fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, "none", fxRoot("C", "c/1"))}}
	d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
	d6.config, d6.verdict = fxDigestE, "changed"
	d6.doc = fxDoc([]string{"./b"}, []string{"example.com/delta/b"}, ws, fxDigestE, fxRoot("C", "c/1"), fxRoot("D", "c/1"))
	return s
}

// outputs reads every table a run wrote, by name.
func outputs(t *testing.T, out string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := filepath.Walk(out, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		rel, _ := filepath.Rel(out, p)
		got[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// selectionPreserved holds every target but the affected ones to its
// control: its configuration use and whether it is counted.
func selectionPreserved(t *testing.T, name string, b, control *Base, affected ...string) {
	t.Helper()
	skip := map[string]bool{}
	for _, a := range affected {
		skip[a] = true
	}
	for _, m := range control.Membership {
		if skip[m.Target] {
			continue
		}
		got := memberRow(t, b, m.Target)
		if got.Configured != m.Configured || (targetRowOf(b, m.Target) != nil) != (targetRowOf(control, m.Target) != nil) {
			t.Errorf("%s: %s is configured %q, counted %t; its control %q, %t", name, m.Target, got.Configured,
				targetRowOf(b, m.Target) != nil, m.Configured, targetRowOf(control, m.Target) != nil)
		}
	}
}

func TestAdmissionSelection(t *testing.T) {
	type state struct{ configured, repo string }
	for _, c := range []struct {
		name, target, repo string
		spec               func() *fxSpec
		edit               func(t *testing.T, f *fixture, before bool)
		orders             bool     // run with the change before and after the original entry
		findings           []string // check/cond on the target, every one the command reports
		detail             string   // a finding's detail, where the case names one
		want               state
		accounting         string
		admState           string // membership.tsv admission_state
	}{
		{"semantic N1 A: duplicate entries for delta-05, 002 and 001", "delta-05", "delta", semanticN1Spec,
			func(t *testing.T, f *fixture, before bool) {
				withDuplicate(t, f, "delta-05", before, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "delta-05/001", []string{} })
			}, true, []string{"admission-dup/duplicate"},
			"admission.json has 2 entries for the target, delta-05/001 (eligible), delta-05/002 (eligible); none is read as its admission",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		{"fixture 1 (iii), code C-1 (a): a second entry admitting cert-manager-03/001", "cert-manager-03", "cert-manager", fxBaselineSpec,
			func(t *testing.T, f *fixture, before bool) {
				withDuplicate(t, f, "cert-manager-03", before, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "cert-manager-03/001", []string{} })
			}, true, []string{"admission-dup/duplicate"},
			"admission.json has 2 entries for the target, cert-manager-03/001 (eligible), cert-manager-03/002 (eligible); none is read as its admission",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		{"entries of different statuses, one eligible", "delta-05", "delta", semanticN1Spec,
			func(t *testing.T, f *fixture, before bool) {
				withDuplicate(t, f, "delta-05", before, func(m map[string]any) { m["status"] = "final_exclusion" })
			}, true, []string{"admission-dup/duplicate", "admission-tsv/status"},
			"admission.json has 2 entries for the target, delta-05/002 (eligible), delta-05/002 (final_exclusion); none is read as its admission",
			state{"-", "unknown"}, "admission undetermined: its records disagree on whether it is eligible", "undetermined"},
		{"fixture 1 (i), code C-1 (c): admission.tsv names cert-manager-03/001, admission.json 002", "cert-manager-03", "cert-manager", fxBaselineSpec,
			func(t *testing.T, f *fixture, _ bool) {
				tsv := "sessions/" + sAdmit + "/admission.tsv"
				f.files[tsv] = []byte(strings.Replace(string(f.files[tsv]), "cert-manager-03\tcert-manager-03/002\t", "cert-manager-03\tcert-manager-03/001\t", 1))
			}, false, []string{"admission-tsv/attempt"}, "admission.tsv attempt cert-manager-03/001, admission.json cert-manager-03/002",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		{"code C-1 (b): the admission names 001, the store's latest is 002", "cert-manager-03", "cert-manager", fxBaselineSpec,
			func(t *testing.T, f *fixture, _ bool) {
				// The earlier list names 001 too, so that the latest condition
				// alone fails, and admission.tsv agrees with admission.json.
				f.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) {
					m["attempt"], m["earlier_attempts"] = "cert-manager-03/001", []string{"cert-manager-03/001"}
				})
				tsv := "sessions/" + sAdmit + "/admission.tsv"
				f.files[tsv] = []byte(strings.Replace(string(f.files[tsv]), "cert-manager-03\tcert-manager-03/002\t", "cert-manager-03\tcert-manager-03/001\t", 1))
			}, false, []string{"admission-latest/latest"}, "admission read attempt cert-manager-03/001; the store's latest is cert-manager-03/002",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		// Admission and selection kept apart (the reviews of 81ccf7c:
		// semantic S2, fixture F2 and F3, code F2): a status the runner does
		// not write, the literal "ambiguous" among them, and admission.json
		// and admission.tsv disagreeing on eligibility, each way, leave the
		// admission undetermined; a repeated admission.tsv row withdraws the
		// selection of an admission that stays established.
		{"a single unrecognised status on both records", "delta-05", "delta", fxBaselineSpec, statusEdit("delta-05", "bogus", "bogus"), false,
			[]string{"admission-status/unknown"}, `admission.json status "bogus" is not one of the runner's`,
			state{"-", "unknown"}, "admission undetermined: a status the runner does not write", "undetermined"},
		{"the literal status ambiguous on both records", "delta-05", "delta", fxBaselineSpec, statusEdit("delta-05", "ambiguous", "ambiguous"), false,
			[]string{"admission-status/unknown"}, `admission.json status "ambiguous" is not one of the runner's`,
			state{"-", "unknown"}, "admission undetermined: a status the runner does not write", "undetermined"},
		{"the literal status ambiguous in admission.json alone", "delta-05", "delta", fxBaselineSpec, statusEdit("delta-05", "ambiguous", "eligible"), false,
			[]string{"admission-status/unknown", "admission-tsv/status"}, `admission.json status "ambiguous" is not one of the runner's`,
			state{"-", "unknown"}, "admission undetermined: a status the runner does not write", "undetermined"},
		{"admission.json final_exclusion, admission.tsv eligible", "delta-05", "delta", fxBaselineSpec, statusEdit("delta-05", "final_exclusion", "eligible"), false,
			[]string{"admission-tsv/status"}, "admission.tsv status eligible, admission.json final_exclusion",
			state{"-", "unknown"}, "admission undetermined: its records disagree on whether it is eligible", "undetermined"},
		{"admission.json eligible, admission.tsv final_exclusion", "delta-05", "delta", fxBaselineSpec, statusEdit("delta-05", "eligible", "final_exclusion"), false,
			[]string{"admission-tsv/status"}, "admission.tsv status final_exclusion, admission.json eligible",
			state{"-", "unknown"}, "admission undetermined: its records disagree on whether it is eligible", "undetermined"},
		{"an identical repeated admission.tsv row", "alpha-01", "alpha", fxBaselineSpec, tsvRows("alpha-01", func(r []string) [][]string { return [][]string{r, r} }), false,
			[]string{"admission-tsv/repeated"}, "admission.tsv lists the target 2 times",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		{"a repeated row naming another attempt, then the agreeing one", "alpha-01", "alpha", fxBaselineSpec, tsvRows("alpha-01", func(r []string) [][]string {
			other := append([]string(nil), r...)
			other[1] = "alpha-01/009"
			return [][]string{other, r}
		}), false, []string{"admission-tsv/attempt", "admission-tsv/repeated"}, "admission.tsv lists the target 2 times",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		{"the agreeing row, then a repeated row naming another attempt", "alpha-01", "alpha", fxBaselineSpec, tsvRows("alpha-01", func(r []string) [][]string {
			other := append([]string(nil), r...)
			other[1] = "alpha-01/009"
			return [][]string{r, other}
		}), false, []string{"admission-tsv/attempt", "admission-tsv/repeated"}, "admission.tsv lists the target 2 times",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established", "admitted"},
		{"a repeated row giving another status", "alpha-01", "alpha", fxBaselineSpec, tsvRows("alpha-01", func(r []string) [][]string {
			other := append([]string(nil), r...)
			other[2] = "final_exclusion"
			return [][]string{r, other}
		}), false, []string{"admission-tsv/repeated", "admission-tsv/status"}, "admission.tsv status final_exclusion, admission.json eligible",
			state{"-", "unknown"}, "admission undetermined: its records disagree on whether it is eligible", "undetermined"},
	} {
		control := cuBuild(t, c.spec().render())
		var outs []map[string]string
		orders := []bool{false}
		if c.orders {
			orders = []bool{true, false}
		}
		for _, before := range orders {
			name := c.name
			if c.orders {
				name += map[bool]string{true: ", the copy first", false: ", the copy last"}[before]
			}
			f := c.spec().render()
			c.edit(t, f, before)
			code, stderr, out := runCommand(t, f)
			if code != 1 {
				t.Fatalf("%s: exit %d:\n%s", name, code, stderr)
			}
			b, err := readBase(out)
			if err != nil {
				t.Fatal(err)
			}
			outs = append(outs, outputs(t, out))
			// The command's diagnostics: the selection's own findings on
			// the target and no other there, the detail named.
			var on []string
			found := false
			for _, fd := range b.Findings {
				if fd.Subject == c.target {
					on = append(on, fd.Check+"/"+fd.Condition)
					found = found || fd.Detail == c.detail
				}
			}
			sort.Strings(on)
			if strings.Join(on, ",") != strings.Join(c.findings, ",") || !found {
				t.Errorf("%s: findings on %s %v, want %v with %q\n%s", name, c.target, on, c.findings, c.detail, findingsOf(b))
			}
			// No configuration classification from the invalid selection.
			m := memberRow(t, b, c.target)
			if got := (state{m.Configured, repoNamed(t, derivedOf(t, b), c.repo).Configured}); got != c.want || m.Accounting != c.accounting {
				t.Errorf("%s: %s configured %q, %s %q, accounted %q; want %+v, %q", name, c.target, got.configured, c.repo, got.repo, m.Accounting, c.want, c.accounting)
			}
			// The two facts: whether the target is admitted, and that no
			// admitted attempt is established.
			if wantAdm := map[string]string{"admitted": "eligible", "undetermined": "-"}[c.admState]; m.AdmissionState != c.admState || m.Admission != wantAdm || m.AdmittedAttempt != "-" {
				t.Errorf("%s: %s admission %q, state %q, attempt %q; want %q, %q, -", name, c.target, m.Admission, m.AdmissionState, m.AdmittedAttempt, wantAdm, c.admState)
			}
			for _, cu := range b.Configurations {
				if cu.Target == c.target {
					t.Errorf("%s: %s has a configuration row", name, c.target)
				}
			}
			if cr := comparisonRowOf(b, c.target); cr != nil && (cr.TargetAttempt != "-" || cr.Outcome != "not_validated") {
				t.Errorf("%s: %s's comparison pairs %s, %s", name, c.target, cr.TargetAttempt, cr.Outcome)
			}
			// Every other target's selection stands.
			selectionPreserved(t, name, b, control, c.target)
		}
		// Reversing the entries changes no table but the archive's own
		// digest listing, which names admission.json's bytes.
		if len(outs) == 2 {
			for k, v := range outs[0] {
				if k != "archive.tsv" && outs[1][k] != v {
					t.Errorf("%s: %s differs with the entries reversed", c.name, k)
				}
			}
		}
	}
}

// TestAdmissionSelectionCarriesTheRepository: the semantic review's
// separated-reading figure under each order, by hand. With delta-05's
// selection not established, delta is unknown, in neither presence group,
// and excluded from the configured group's target-scoping criterion by
// name: alpha changed, cert-manager undefined, so 1 of 1 changed. With the
// statuses different, delta-05 is not counted admitted, and delta's rate
// and boolean are unavailable and unscored, naming it.
func TestAdmissionSelectionCarriesTheRepository(t *testing.T) {
	for _, before := range []bool{true, false} {
		f := semanticN1Spec().render()
		withDuplicate(t, f, "delta-05", before, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "delta-05/001", []string{} })
		d := derivedOf(t, cuBuild(t, f))
		for _, cr := range d.Criteria {
			if cr.Stratum == "configured application" && cr.Criterion == "target scoping changes attribution" &&
				(cr.Measured != "1 of 1 changed" || !strings.Contains(cr.Excluded, "delta (unknown: the configuration use of delta-05 is not established, so it is in neither homogeneous part)")) {
				t.Errorf("before %t: %+v", before, cr)
			}
		}
		f = semanticN1Spec().render()
		withDuplicate(t, f, "delta-05", before, func(m map[string]any) { m["status"] = "final_exclusion" })
		b := cuBuild(t, f)
		r := repoNamed(t, derivedOf(t, b), "delta")
		m := memberRow(t, b, "delta-05")
		if r.Admitted != 1 || strings.Join(r.Undetermined, ",") != "delta-05" || r.RateWhy != "unavailable: admission undetermined: delta-05" ||
			r.Scoping != "changed" || r.Configured != "unknown" || m.Admission != "-" || m.AdmissionState != "undetermined" || comparisonRowOf(b, "delta-05") != nil {
			t.Errorf("before %t: delta %+v; delta-05 %+v", before, r, memberRow(t, b, "delta-05"))
		}
	}
}

// TestUndeterminedAdmissionCarriesTheRepository: a target whose admission
// is undetermined is counted in no admitted figure, and its repository's
// results, read back from the generated tables, say so rather than being
// computed without it. delta has delta-05 and delta-06; delta-05's
// admission is made undetermined four ways. In the baseline delta-06 is
// unchanged: delta's boolean is unscored, naming delta-05, never unchanged,
// though code review F2's store records delta-05's run as changed. In
// semantic review N1's store delta-06 is changed, a valid witness: delta is
// changed. Either way delta's rate is unavailable and its configuration
// unknown, naming delta-05, and delta-05 is not among the targets the
// boolean is read over (targets_compared 1, delta-06 alone).
func TestUndeterminedAdmissionCarriesTheRepository(t *testing.T) {
	for _, store := range []struct {
		name, scoping string
		spec          func() *fxSpec
	}{
		{"delta-06 unchanged", "unscored: delta-05 admission undetermined", fxBaselineSpec},
		{"delta-06 changed", "changed", semanticN1Spec},
	} {
		for _, c := range []struct {
			name, accounting string
			edit             func(t *testing.T, f *fixture, before bool)
		}{
			{"an unrecognised status", "admission undetermined: a status the runner does not write", statusEdit("delta-05", "bogus", "bogus")},
			{"the literal status ambiguous", "admission undetermined: a status the runner does not write", statusEdit("delta-05", "ambiguous", "ambiguous")},
			{"admission.json final_exclusion, admission.tsv eligible, the run recorded changed", "admission undetermined: its records disagree on whether it is eligible",
				func(t *testing.T, f *fixture, before bool) {
					statusEdit("delta-05", "final_exclusion", "eligible")(t, f, before)
					f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-05", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = "changed", 1 })
				}},
			{"admission.json eligible, admission.tsv final_exclusion", "admission undetermined: its records disagree on whether it is eligible", statusEdit("delta-05", "eligible", "final_exclusion")},
		} {
			name := store.name + ", " + c.name
			f := store.spec().render()
			c.edit(t, f, false)
			b := cuBuild(t, f)
			m := memberRow(t, b, "delta-05")
			if m.AdmissionState != "undetermined" || m.Admission != "-" || m.Accounting != c.accounting || m.Configured != "-" || comparisonRowOf(b, "delta-05") != nil {
				t.Errorf("%s: delta-05 %+v", name, m)
			}
			d := derivedOf(t, b)
			r := repoNamed(t, d, "delta")
			if r.Admitted != 1 || strings.Join(r.Undetermined, ",") != "delta-05" || r.RateWhy != "unavailable: admission undetermined: delta-05" ||
				r.Scoping != store.scoping || r.Configured != "unknown" || strings.Join(r.ConfigUnknown, ",") != "delta-05" || r.ScopingTargets != 1 {
				t.Errorf("%s: delta admitted %d, undetermined %v, rate %q, boolean %q, configuration %q %v", name, r.Admitted, r.Undetermined, r.RateWhy, r.Scoping, r.Configured, r.ConfigUnknown)
			}
			// delta stays an observed member of its groups, its rate named as
			// undefined; it is in neither presence group, named in both.
			for _, st := range d.Strata {
				if st.Name == "application" && (!containsString(st.Members, "delta") || !containsString(st.Undefined, "delta")) {
					t.Errorf("%s: application %+v", name, st)
				}
			}
			for _, cr := range d.Criteria {
				if cr.Stratum != "application" && !strings.Contains(cr.Excluded, "delta (unknown: the configuration use of delta-05 is not established, so it is in neither homogeneous part)") {
					t.Errorf("%s: %s / %s excludes %q", name, cr.Stratum, cr.Criterion, cr.Excluded)
				}
				if cr.Stratum == "application" && cr.Criterion == "target scoping changes attribution" && store.scoping != "changed" &&
					!strings.Contains(cr.Excluded, "delta (unscored: delta-05 admission undetermined)") {
					t.Errorf("%s: the combined boolean's exclusions %q", name, cr.Excluded)
				}
			}
		}
	}
}

// TestUndeterminedRepositoryIsNoMember (semantic S1, code F3 at 81ccf7c):
// three class A repositories with established admitted targets, alpha,
// foxy and hotel, and echo, whose one target's admission is undetermined
// (admission.json eligible, admission.tsv unresolved_ownership). Class A
// and row "CLI tools" are alpha, foxy and hotel: three members, descriptive;
// echo is named beside them, and beside the application set and its
// presence groups, and in every criterion's exclusions, as a member of
// none. hotel, admitted with no root, stays a member with its rate N/A.
func TestUndeterminedRepositoryIsNoMember(t *testing.T) {
	f := msSpec().render()
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "echo-07", func(m map[string]any) { m["status"] = "eligible" })
	record := filepath.Join(t.TempDir(), "R.md")
	if err := os.WriteFile(record, readFile(t, resultsDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stderr, out := runCommand(t, f, "-record", record)
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	if m := memberRow(t, b, "echo-07"); m.AdmissionState != "undetermined" || m.Accounting != "admission undetermined: its records disagree on whether it is eligible" {
		t.Fatalf("echo-07 %+v", m)
	}
	d := derivedOf(t, b)
	// echo has no admitted target over which a boolean is read
	// (targets_compared 0), and is unscored naming its undetermined one.
	if r := repoNamed(t, d, "echo"); r.Admitted != 0 || strings.Join(r.Undetermined, ",") != "echo-07" || r.RateWhy != "unavailable: admission undetermined: echo-07" ||
		r.ScopingTargets != 0 || r.Scoping != "unscored: echo-07 admission undetermined" {
		t.Errorf("echo %+v", r)
	}
	for name, want := range map[string]string{"class A": "alpha,foxy,hotel", "row: CLI tools": "alpha,foxy,hotel", "application": "alpha,cert-manager,delta,foxy,hotel"} {
		s := stratumNamed(t, d, name)
		if strings.Join(s.Members, ",") != want || strings.Join(s.Undetermined, ",") != "echo" || s.Descriptive != (len(s.Members) < 4) {
			t.Errorf("%s: members %v, undetermined %v, descriptive %t", name, s.Members, s.Undetermined, s.Descriptive)
		}
	}
	if s := stratumNamed(t, d, "class A"); !s.Descriptive || s.Sensitivity != "N/A: 2 repositories with a defined rate in a stratum of 3" {
		t.Errorf("class A: descriptive %t, sensitivity %q", s.Descriptive, s.Sensitivity)
	}
	if s := stratumNamed(t, d, "configured application"); strings.Join(s.Undetermined, ",") != "echo" || containsString(s.Members, "echo") {
		t.Errorf("configured application %+v", s)
	}
	const excl = "echo (admission undetermined: echo-07; no established admitted target, so it is in no group)"
	for _, cr := range d.Criteria {
		if !strings.Contains(cr.Excluded, excl) {
			t.Errorf("%s / %s does not name echo: %q", cr.Stratum, cr.Criterion, cr.Excluded)
		}
	}
	doc := string(readFile(t, record))
	for _, want := range []string{
		"| class A | split: class A, configured; class A, unconfigured | 3 | 3 repositories and 3 targets admitted, and 4 repositories and 4 targets preflight-passing | echo | 2 / 1 |",
		"Of them, with a target whose admission is undetermined, so that whether they are observations is not established: echo.",
		"Application repositories with no established admitted target and a target whose admission is undetermined, observations of neither reading and named beside both: " + excl + ".",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the generated record lacks %q", want)
		}
	}
}
