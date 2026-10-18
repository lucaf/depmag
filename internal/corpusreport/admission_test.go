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
	}{
		{"semantic N1 A: duplicate entries for delta-05, 002 and 001", "delta-05", "delta", semanticN1Spec,
			func(t *testing.T, f *fixture, before bool) {
				withDuplicate(t, f, "delta-05", before, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "delta-05/001", []string{} })
			}, true, []string{"admission-dup/duplicate"},
			"admission.json has 2 entries for the target, delta-05/001 (eligible), delta-05/002 (eligible); none is read as its admission",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established"},
		{"fixture 1 (iii), code C-1 (a): a second entry admitting cert-manager-03/001", "cert-manager-03", "cert-manager", fxBaselineSpec,
			func(t *testing.T, f *fixture, before bool) {
				withDuplicate(t, f, "cert-manager-03", before, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "cert-manager-03/001", []string{} })
			}, true, []string{"admission-dup/duplicate"},
			"admission.json has 2 entries for the target, cert-manager-03/001 (eligible), cert-manager-03/002 (eligible); none is read as its admission",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established"},
		{"entries of different statuses, one eligible", "delta-05", "delta", semanticN1Spec,
			func(t *testing.T, f *fixture, before bool) {
				withDuplicate(t, f, "delta-05", before, func(m map[string]any) { m["status"] = "final_exclusion" })
			}, true, []string{"admission-dup/duplicate"},
			"admission.json has 2 entries for the target, delta-05/002 (eligible), delta-05/002 (final_exclusion); none is read as its admission",
			state{"-", "unknown"}, "admission ambiguous: admission.json entries of different statuses, one eligible"},
		{"fixture 1 (i), code C-1 (c): admission.tsv names cert-manager-03/001, admission.json 002", "cert-manager-03", "cert-manager", fxBaselineSpec,
			func(t *testing.T, f *fixture, _ bool) {
				tsv := "sessions/" + sAdmit + "/admission.tsv"
				f.files[tsv] = []byte(strings.Replace(string(f.files[tsv]), "cert-manager-03\tcert-manager-03/002\t", "cert-manager-03\tcert-manager-03/001\t", 1))
			}, false, []string{"admission-tsv/attempt"}, "admission.tsv attempt cert-manager-03/001, admission.json cert-manager-03/002",
			state{"-", "unknown"}, "not counted: the admitted attempt is not established"},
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
			state{"-", "unknown"}, "not counted: the admitted attempt is not established"},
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
		if r.Admitted != 1 || strings.Join(r.Ambiguous, ",") != "delta-05" || r.RateWhy != "unavailable: admission ambiguous: delta-05" ||
			r.Scoping != "changed" || r.Configured != "unknown" || memberRow(t, b, "delta-05").Admission != "ambiguous" || comparisonRowOf(b, "delta-05") != nil {
			t.Errorf("before %t: delta %+v; delta-05 %+v", before, r, memberRow(t, b, "delta-05"))
		}
	}
}
