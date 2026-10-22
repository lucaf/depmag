package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Duplicate comparison dispositions (semantic review F2 at 4bb404e):
// comparisons.json giving a target several dispositions selects none of
// them, whatever their order and however many there are, and the finding is
// the comparison's alone. The admission grouping (admission.json entries,
// admission.tsv rows) already keeps every record of a target; these are the
// same raw repeated inputs, read the same way.

// setDispositions replaces a target's comparisons.json disposition with
// what build makes of it.
func setDispositions(t *testing.T, f *fixture, target string, build func(orig map[string]any) []map[string]any) {
	t.Helper()
	f.edit(t, "sessions/"+sCompare+"/comparisons.json", func(v any) any {
		l := v.([]any)
		for i, e := range l {
			if e.(map[string]any)["target"] != target {
				continue
			}
			out := append([]any(nil), l[:i]...)
			for _, d := range build(e.(map[string]any)) {
				out = append(out, d)
			}
			return append(out, l[i+1:]...)
		}
		t.Fatalf("comparisons.json has no disposition for %s", target)
		return v
	})
}

// copyOf is a deep copy of a disposition, changed by edit.
func copyOf(m map[string]any, edit func(map[string]any)) map[string]any {
	b, _ := json.Marshal(m)
	var c map[string]any
	_ = json.Unmarshal(b, &c)
	edit(c)
	return c
}

// withDisposition inserts a copy of a target's disposition, changed by edit,
// before or after the original.
func withDisposition(t *testing.T, f *fixture, target string, before bool, edit func(m map[string]any)) {
	t.Helper()
	setDispositions(t, f, target, func(o map[string]any) []map[string]any {
		if c := copyOf(o, edit); before {
			return []map[string]any{c, o}
		} else {
			return []map[string]any{o, c}
		}
	})
}

// TestDuplicateDispositionsSelectNone: delta-05, admitted and unchanged, is
// given two or three dispositions, identical or not, in either order. By
// hand: none is read, so no checker record is read and its comparison is
// unauthenticated, naming the duplicate; its admission, admitted attempt,
// surface and configuration use stand, as do delta-06's and alpha-01's
// comparisons; the comparison session's status is "-". delta's boolean
// follows ADR-0005: unscored naming delta-05 beside an unchanged delta-06,
// changed beside a changed one (semantic review N1's store). Every table
// but findings.tsv and archive.tsv, which counts the findings, is the same
// for every variant.
func TestDuplicateDispositionsSelectNone(t *testing.T) {
	same := func(map[string]any) {}
	changed := func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = "changed", 1 }
	excluded := func(m map[string]any) {
		m["admission"], m["outcome"], m["ratio"] = "unresolved_ownership", "not_compared: target not admitted (unresolved_ownership)", "N/A: target not admitted"
		delete(m, "record")
		delete(m, "scopecheck_exit")
	}
	variants := []struct {
		name  string
		n     int
		build func(o map[string]any) []map[string]any
	}{
		{"two identical", 2, func(o map[string]any) []map[string]any { return []map[string]any{o, copyOf(o, same)} }},
		{"two conflicting", 2, func(o map[string]any) []map[string]any { return []map[string]any{o, copyOf(o, changed)} }},
		{"two conflicting, reversed", 2, func(o map[string]any) []map[string]any { return []map[string]any{copyOf(o, changed), o} }},
		{"three, the third the first again", 3, func(o map[string]any) []map[string]any {
			return []map[string]any{o, copyOf(o, changed), copyOf(o, same)}
		}},
		{"three, reversed", 3, func(o map[string]any) []map[string]any {
			return []map[string]any{copyOf(o, same), copyOf(o, changed), o}
		}},
		{"three, one a non-admission", 3, func(o map[string]any) []map[string]any {
			return []map[string]any{copyOf(o, excluded), o, copyOf(o, changed)}
		}},
	}
	for _, s := range []struct {
		name    string
		spec    func() *fxSpec
		scoping string
	}{
		{"beside an unchanged delta-06", fxBaselineSpec, "unscored: delta-05 comparison not authenticated"},
		{"beside a changed delta-06", semanticN1Spec, "changed"},
	} {
		control := cuBuild(t, s.spec().render())
		cm, ct := memberRow(t, control, "delta-05"), targetRowOf(control, "delta-05")
		if cm.ComparisonAdmission != "eligible" || ct == nil || comparisonRowOf(control, "delta-05").Authenticated != "yes" {
			t.Fatalf("%s: the control's delta-05 %+v", s.name, cm)
		}
		var first []table
		for _, v := range variants {
			name := s.name + ", " + v.name
			f := s.spec().render()
			setDispositions(t, f, "delta-05", v.build)
			b := cuBuild(t, f)
			var on []string
			for _, fd := range b.Findings {
				if fd.Subject == "delta-05" {
					on = append(on, fd.Check+"/"+fd.Condition)
				}
			}
			if strings.Join(on, ",") != "comparison-dup/duplicate" || !hasFinding(b, "comparison-dup", "duplicate", "delta-05") ||
				!strings.Contains(findingsOf(b), fmt.Sprintf("comparisons.json has %d dispositions for the target", v.n)) {
				t.Errorf("%s: findings on delta-05 %v:\n%s", name, on, findingsOf(b))
			}
			m := memberRow(t, b, "delta-05")
			if m.ComparisonAdmission != "-" || m.AdmissionState != "admitted" || m.AdmittedAttempt != cm.AdmittedAttempt || m.Configured != cm.Configured ||
				m.ComparisonOutcome != "unauthenticated" || m.Accounting != "not compared: the comparison did not authenticate" {
				t.Errorf("%s: delta-05 %+v", name, m)
			}
			if c := comparisonRowOf(b, "delta-05"); c == nil || c.Outcome != "unauthenticated" || c.Authenticated != "no: comparison-dup/duplicate" || c.Record != "-" || c.Exit != "-" {
				t.Errorf("%s: delta-05's comparison %+v", name, c)
			}
			if tr := targetRowOf(b, "delta-05"); tr == nil || fmt.Sprint(*tr) != fmt.Sprint(*ct) {
				t.Errorf("%s: delta-05's surface %+v; the control's %+v", name, tr, ct)
			}
			for _, sib := range []string{"delta-06", "alpha-01"} {
				if got, want := comparisonRowOf(b, sib), comparisonRowOf(control, sib); got == nil || fmt.Sprint(*got) != fmt.Sprint(*want) {
					t.Errorf("%s: %s's comparison %+v; the control's %+v", name, sib, got, want)
				}
			}
			r, rc := repoNamed(t, derivedOf(t, b), "delta"), repoNamed(t, derivedOf(t, control), "delta")
			if r.Scoping != s.scoping || r.Rate == nil || r.Rate.String() != rc.Rate.String() || r.Configured != rc.Configured {
				t.Errorf("%s: delta %+v", name, r)
			}
			// Neither the order nor the count of the dispositions changes
			// anything but the finding's detail.
			var tables []table
			for _, tb := range append(baseTables(b), derivedTables(derivedOf(t, b))...) {
				if tb.name != "findings.tsv" && tb.name != "archive.tsv" {
					tables = append(tables, tb)
				}
			}
			if first == nil {
				first = tables
				continue
			}
			for i, tb := range tables {
				if !bytes.Equal(tb.bytes(), first[i].bytes()) {
					t.Errorf("%s: %s differs from %s's", name, tb.name, variants[0].name)
				}
			}
		}
	}
}

// TestStrayDuplicateDispositions: dispositions for a target the manifest
// lacks are stray whatever their number: one comparison-extra finding,
// disclosing each one's claims sorted, beside the duplicate's own, and no
// comparison status.
func TestStrayDuplicateDispositions(t *testing.T) {
	f := notAdmittedSpec().render()
	withDisposition(t, f, "delta-06", false, func(m map[string]any) {
		m["admission"], m["outcome"] = "evidence_failure", "not_compared: target not admitted (evidence_failure)"
	})
	withoutRow(t, f, 6)
	f.remove("attempts/delta-06/")
	b := cuBuild(t, f)
	const want = `a comparison disposition for a target the manifest does not list, giving admission evidence_failure, outcome "not_compared: target not admitted (evidence_failure)"; ` +
		`admission unresolved_ownership, outcome "not_compared: target not admitted (unresolved_ownership)"; disclosed here only, it establishes no admission and no comparison`
	if !strings.Contains(findingsOf(b), want) || !hasFinding(b, "comparison-dup", "duplicate", "delta-06") {
		t.Errorf("the stray dispositions are not disclosed as such:\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "delta-06"); m.ComparisonAdmission != "-" || m.AdmissionState != "undetermined" {
		t.Errorf("delta-06 %+v", m)
	}
}
