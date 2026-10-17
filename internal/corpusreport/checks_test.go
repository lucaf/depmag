package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// The regression tests of CORPUS-REPORT-PLAN.md §5: each carried finding's
// faulty mechanism is gone and the required behaviour is tested on a
// synthetic store whose expected values are written here by hand.

// TestSyntheticStoreReconciles: the baseline store is admissible and
// consistent, so it yields no finding at all, and what it is read into is
// what its documents give, written here by hand.
func TestSyntheticStoreReconciles(t *testing.T) {
	for name, spec := range map[string]*fxSpec{"baseline": fxBaselineSpec(), "configured with no rule": noRuleSpec()} {
		b := spec.render().build(t)
		if len(b.Findings) != 0 {
			t.Fatalf("%s: the admissible store has findings:\n%s", name, findingsOf(b))
		}
		for id, want := range map[string]string{
			"alpha-01":        "compared: one checker run",
			"beta-02":         "no checker run: class C, outside §14.6's application comparison",
			"cert-manager-03": "no checker run: cert-manager's §14.5 exception",
			"alpha-04":        "not collected: DROPPED (unbuildable) in the collection record",
			"delta-05":        "compared: one checker run",
			"delta-06":        "compared: one checker run",
		} {
			if got := memberRow(t, b, id).Accounting; got != want {
				t.Errorf("%s: %s accounted %q, want %q", name, id, got, want)
			}
		}
		rows := map[string]TargetRow{}
		for _, r := range b.Targets {
			rows[r.Target] = r
		}
		if !rows["alpha-01"].Configured || rows["beta-02"].Configured || rows["delta-05"].Configured || !rows["cert-manager-03"].Configured {
			t.Errorf("%s: configured flags alpha %t beta %t delta %t cert-manager %t", name, rows["alpha-01"].Configured, rows["beta-02"].Configured, rows["delta-05"].Configured, rows["cert-manager-03"].Configured)
		}
		// B's walk reaches a/2 of A, so A is retained through another root;
		// nothing reaches B's packages from another root.
		if got := rows["alpha-01"].Retention; got != (Retention{Roots: 2, ThroughAnotherRoot: 1, NotRetained: 1}) {
			t.Errorf("%s: alpha-01 retention %+v", name, got)
		}
		if got := rows["beta-02"].Retention; got != (Retention{Roots: 1, NotRetained: 1}) {
			t.Errorf("%s: beta-02 retention %+v", name, got)
		}
		// cert-manager-03: an initial unconfigured attempt and a configured
		// rerun, the rerun admitted.
		m := memberRow(t, b, "cert-manager-03")
		if !m.Readable || m.Attempts != 2 || m.Initial != 1 || m.Reruns != 0 || m.ConfiguredAttempts != 1 || m.ConfiguredFirst != 0 || m.ConfiguredReruns != 1 || m.Latest != "cert-manager-03/002" {
			t.Errorf("%s: cert-manager-03 membership %+v", name, m)
		}
	}
	b := newFixture().build(t)
	// Pairing by configuration and recency: alpha's configured target pairs
	// its latest configured aggregate, not the earlier one nor the later
	// unconfigured one; delta's unconfigured targets pair the latest
	// unconfigured aggregate, not the later configured one.
	if a := aggregateRowOf(b, "alpha"); a.Attempt != "alpha/003" || a.Earlier != "alpha/001,alpha/002,alpha/004" {
		t.Errorf("alpha's aggregate row %+v, want alpha/003 with the three others earlier", a)
	}
	if a := aggregateRowOf(b, "delta"); a.Attempt != "delta/002" || a.Config != "none" {
		t.Errorf("delta's aggregate row %+v, want delta/002 under none", a)
	}
	if r := comparisonRowOf(b, "alpha-01"); r.Authenticated != "yes" || r.Outcome != "changed" || r.OnlyAggregate != 5 || r.OnlyTarget != 0 ||
		r.TargetExternal != 3 || r.AggregateExternal != 8 || r.RatioStatus != "defined" || r.Record != "store/comparisons/alpha-01/001" {
		t.Errorf("alpha-01's comparison row: %+v", r)
	}
	if r := comparisonRowOf(b, "delta-05"); r.Authenticated != "yes" || r.Outcome != "unchanged" || r.RatioStatus != "defined" {
		t.Errorf("delta-05's comparison row: %+v", r)
	}
	cu := b.Configurations[0]
	if cu.Target != "alpha-01" || len(cu.DeclaredRules) != 2 || len(cu.Assertions) != 2 || rulesString(cu.AppliedRules) != "example.com/alpha/x -> first_party" ||
		rulesString(cu.UnmatchedRules) != "example.com/alpha/y -> first_party" || len(cu.AssertedModules) != 1 || cu.BytesVerified != "yes" {
		t.Errorf("alpha-01's configuration row: %+v", cu)
	}
	// Every attempt is listed with its purpose verbatim: 7 target attempts
	// (alpha-01, beta-02, two of cert-manager-03, delta-05, delta-06) and 7
	// aggregate attempts.
	purposes := map[string]int{}
	for _, a := range b.Attempts {
		purposes[a.Kind+" "+a.Purpose]++
	}
	if fmt.Sprint(purposes) != "map[aggregate configured:3 aggregate initial:1 aggregate rerun:3 target configured:2 target initial:4]" {
		t.Errorf("attempt purposes %v", purposes)
	}
	for _, tb := range baseTables(b) {
		if strings.Contains(string(tb.bytes()), "/host/") {
			t.Errorf("%s carries a host path", tb.name)
		}
	}
}

// noRuleSpec configures alpha with a configuration that declares no rule.
func noRuleSpec() *fxSpec {
	s := fxBaselineSpec()
	t := s.target("alpha-01")
	t.config = fxDigestZ
	t.doc = fxDoc([]string{"./cmd/a"}, []string{"example.com/alpha"}, nil, fxDigestZ, fxRoot("A", "a/1"), fxRoot("B", "a/2", "b/1"))
	for _, n := range []int{1, 3} {
		a := s.aggregate("alpha", n)
		a.config = fxDigestZ
		a.doc["config"] = map[string]any{"sources": []any{map[string]any{"kind": "explicit"}}, "digest": fxDigestZ, "declared_rules": []Rule{}}
		a.doc["classification"] = map[string]any{"applied_rules": []Rule{}}
		a.doc["findings"] = map[string]any{"unmatched_rules": []Rule{}, "overlapping": []any{}}
		a.doc["modules"] = []any{}
	}
	return s
}

// TestStoreLayoutFindings (plan §5, C6): a directory name the runner does
// not write, an alias of a canonical name, a malformed name, a file where a
// record directory is expected, and an unknown subject are each a finding,
// and none is read as the number it might mean.
func TestStoreLayoutFindings(t *testing.T) {
	f := newFixture()
	for _, name := range []string{"01", "1", "0001", "001x", "0003"} {
		f.copyDir("attempts/alpha-01/001", "attempts/alpha-01/"+name)
	}
	f.files["attempts/alpha-01/002"] = []byte("a file, not a record directory\n")
	f.copyDir("aggregates/alpha/001", "aggregates/unknown/001")
	f.copyDir("attempts/alpha-01/001", "attempts/nobody-99/001")
	f.copyDir("comparisons/alpha-01/001", "comparisons/nobody-99/001")
	b := f.build(t)
	for subject, cond := range map[string]string{
		"attempts/alpha-01/0003": "non-canonical",
		"attempts/alpha-01/01":   "aliased",
		"attempts/alpha-01/1":    "aliased",
		"attempts/alpha-01/0001": "aliased",
		"attempts/alpha-01/001x": "malformed",
		"attempts/alpha-01/002":  "file",
	} {
		if !hasFinding(b, "store-numbering", cond, subject) {
			t.Errorf("no store-numbering/%s finding for %s:\n%s", cond, subject, findingsOf(b))
		}
	}
	for _, subject := range []string{"aggregates/unknown", "attempts/nobody-99", "comparisons/nobody-99"} {
		if !hasFinding(b, "store-subject", "unknown", subject) {
			t.Errorf("no store-subject/unknown finding for %s", subject)
		}
	}
	// The bad entries are not read: alpha-01 still has one attempt, 001, and
	// its figures are unchanged.
	m := memberRow(t, b, "alpha-01")
	if !m.Readable || m.Attempts != 1 || m.Latest != "alpha-01/001" {
		t.Errorf("alpha-01 membership after the bad entries: %+v", m)
	}
	ev := &Evidence{Dirs: map[string]bool{}, Digest: map[string]string{}}
	for k := range f.files {
		ev.Digest[k] = "x"
	}
	if got := strings.Join(ev.numbered("attempts", "alpha-01"), ","); got != "alpha-01/001" {
		t.Errorf("numbered reads %s", got)
	}
}

// TestEveryAttemptPurposeIsAccounted (plan §5, S2/F3/code-3): the runner's
// three purposes are each counted, a configured first attempt is not a
// rerun, an unknown purpose is a finding, and per subject the counts sum to
// the attempt count.
func TestEveryAttemptPurposeIsAccounted(t *testing.T) {
	s := fxBaselineSpec()
	// delta-05: an initial unconfigured attempt, then an unconfigured rerun.
	d5 := s.target("delta-05")
	d5.earlier = []fxAttempt{{"none", fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, []string{"example.com/delta/a", "example.com/delta/b"}, "none", fxRoot("C", "c/1"))}}
	f := s.render()
	b := f.build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("findings:\n%s", findingsOf(b))
	}
	// Expected by hand: delta-05 has 2 attempts, 1 initial, 1 rerun, 0
	// configured; alpha-01 has 1 attempt of purpose configured, which is its
	// first: configured 1, configured_first 1, configured_reruns 0;
	// cert-manager-03 has 1 initial and 1 configured rerun.
	for id, want := range map[string][6]int{
		"delta-05":        {2, 1, 1, 0, 0, 0},
		"alpha-01":        {1, 0, 0, 1, 1, 0},
		"cert-manager-03": {2, 1, 0, 1, 0, 1},
		"beta-02":         {1, 1, 0, 0, 0, 0},
	} {
		m := memberRow(t, b, id)
		got := [6]int{m.Attempts, m.Initial, m.Reruns, m.ConfiguredAttempts, m.ConfiguredFirst, m.ConfiguredReruns}
		if got != want {
			t.Errorf("%s: attempts, initial, rerun, configured, configured first, configured reruns = %v, want %v", id, got, want)
		}
	}
	// attempts.tsv lists every attempt with its purpose verbatim.
	at := tableNamed(t, baseTables(b), "attempts.tsv")
	if r := tsvRow(t, at, "target"); r["kind"] != "target" {
		t.Fatal("attempts.tsv has no target rows")
	}
	purposes := map[string]string{}
	for _, a := range b.Attempts {
		purposes[a.Attempt] = a.Purpose
	}
	if purposes["delta-05/001"] != "initial" || purposes["delta-05/002"] != "rerun" || purposes["alpha-01/001"] != "configured" || purposes["cert-manager-03/002"] != "configured" {
		t.Errorf("purposes %v", purposes)
	}

	// An unknown purpose, a configured purpose without a configuration, a
	// rerun on a first attempt and an initial on a later one are each a
	// finding naming the attempt, and the unknown one breaks the sum.
	f = s.render()
	f.obj(t, "attempts/beta-02/001/attempt.json", func(m map[string]any) { m["purpose"] = "oops" })
	f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["purpose"] = "configured" })
	f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["purpose"] = "rerun" })
	f.obj(t, "attempts/delta-05/002/attempt.json", func(m map[string]any) { m["purpose"] = "initial" })
	f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["purpose"] = "initial" })
	b = f.build(t)
	for subject, cond := range map[string]string{
		"attempts/beta-02/001":  "unknown",
		"attempts/delta-06/001": "configured-unconfigured",
		"attempts/delta-05/001": "rerun-first",
		"attempts/delta-05/002": "initial-later",
		"attempts/alpha-01/001": "unconfigured-configured",
		"beta-02":               "sum",
	} {
		if !hasFinding(b, "attempt-purpose", cond, subject) {
			t.Errorf("no attempt-purpose/%s finding for %s:\n%s", cond, subject, findingsOf(b))
		}
	}
	m := memberRow(t, b, "beta-02")
	if m.Initial != 0 || m.Reruns != 0 || m.ConfiguredAttempts != 0 || m.Attempts != 1 {
		t.Errorf("beta-02 with an unknown purpose: %+v", m)
	}
	purposes = map[string]string{}
	for _, a := range b.Attempts {
		purposes[a.Attempt] = a.Purpose
	}
	if purposes["beta-02/001"] != "oops" {
		t.Errorf("the unknown purpose is not listed verbatim: %q", purposes["beta-02/001"])
	}
}

// TestContradictingAttemptIsRejectedNotRepaired (plan §5, F4/code-4): an
// attempt whose attempt.json contradicts its directory, in its id, kind or
// subject in turn, is a finding; its target's membership row is unreadable
// in every cell derived from attempts, the target yields no target row, no
// configuration row and no comparison row; a contradicting aggregate
// attempt leaves its repository's aggregate unavailable with no fallback
// pairing.
func TestContradictingAttemptIsRejectedNotRepaired(t *testing.T) {
	for cond, edit := range map[string]func(m map[string]any){
		"id":      func(m map[string]any) { m["id"] = "alpha-01/009" },
		"kind":    func(m map[string]any) { m["kind"] = "aggregate" },
		"subject": func(m map[string]any) { m["subject"] = "beta-02" },
	} {
		f := newFixture()
		f.obj(t, "attempts/alpha-01/001/attempt.json", edit)
		b := f.build(t)
		if !hasFinding(b, "attempt-identity", cond, "attempts/alpha-01/001") {
			t.Errorf("%s: no attempt-identity/%s finding:\n%s", cond, cond, findingsOf(b))
		}
		m := memberRow(t, b, "alpha-01")
		if m.Readable || m.Unreadable != 1 || m.Accounting != "unreadable: attempt alpha-01/001 contradicts its directory" {
			t.Errorf("%s: alpha-01's membership row %+v", cond, m)
		}
		row := tsvRow(t, tableNamed(t, baseTables(b), "membership.tsv"), "1")
		for _, col := range []string{"attempts", "initial_attempts", "rerun_attempts", "configured_attempts", "configured_first", "configured_reruns", "latest_attempt", "admission", "configured"} {
			if row[col] != "-" {
				t.Errorf("%s: membership.tsv alpha-01 %s is %q, want -", cond, col, row[col])
			}
		}
		if row["unreadable_attempts"] != "1" || row["readable"] != "false" {
			t.Errorf("%s: membership.tsv alpha-01 unreadable %q readable %q", cond, row["unreadable_attempts"], row["readable"])
		}
		if targetRowOf(b, "alpha-01") != nil || comparisonRowOf(b, "alpha-01") != nil {
			t.Errorf("%s: a target with a contradicting attempt has a target or comparison row", cond)
		}
		for _, c := range b.Configurations {
			if c.Target == "alpha-01" {
				t.Errorf("%s: a target with a contradicting attempt has a configuration row", cond)
			}
		}
		for _, a := range b.Attempts {
			if a.Attempt == "alpha-01/001" && (a.Readable || !strings.HasPrefix(a.Identity, cond+":")) {
				t.Errorf("%s: attempts.tsv lists the attempt as %+v", cond, a)
			}
		}
	}
	// A contradicting aggregate attempt: alpha's latest configured aggregate
	// is alpha/003; made to contradict its directory, alpha has no aggregate
	// at all, not alpha/001 instead, and alpha-01's comparison is unavailable.
	for cond, edit := range map[string]func(m map[string]any){
		"id":      func(m map[string]any) { m["id"] = "alpha/007" },
		"kind":    func(m map[string]any) { m["kind"] = "target" },
		"subject": func(m map[string]any) { m["subject"] = "delta" },
	} {
		f := newFixture()
		f.obj(t, "aggregates/alpha/003/attempt.json", edit)
		b := f.build(t)
		if !hasFinding(b, "attempt-identity", cond, "aggregates/alpha/003") {
			t.Errorf("aggregate %s: no attempt-identity finding:\n%s", cond, findingsOf(b))
		}
		a := aggregateRowOf(b, "alpha")
		if a.Status != "unavailable" || a.Attempt != "-" || a.Why != "contradicting attempt alpha/003" || a.Cond != "contradicting-attempt" {
			t.Errorf("aggregate %s: alpha's aggregate row %+v; want unavailable with no fallback pairing", cond, a)
		}
		c := comparisonRowOf(b, "alpha-01")
		if c == nil || c.Outcome != "unavailable" || c.AggregateAttempt != "-" || c.AggregateExternal != noValue {
			t.Errorf("aggregate %s: alpha-01's comparison row %+v", cond, c)
		}
		if !hasFinding(b, "comparison-no-aggregate", "contradicting-attempt", "alpha-01") {
			t.Errorf("aggregate %s: no comparison-no-aggregate finding", cond)
		}
		if targetRowOf(b, "alpha-01") == nil {
			t.Errorf("aggregate %s: the target itself was dropped; only its aggregate is unreadable", cond)
		}
	}
}

// TestClassDConfigurationByMembership (plan §5, class D): a class D target
// admitted unconfigured; a configuration archived but named by no attempt;
// two targets of one class D repository under different digests; a document
// digest differing from the attempt's.
func TestClassDConfigurationByMembership(t *testing.T) {
	// The baseline's generated block, written by hand.
	b := newFixture().build(t)
	d, err := derive(b.Registration, b.Targets, b.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	want := "Class D repositories, by membership from the manifest's class letters: 1: cert-manager.\n\n" +
		"| Repository | Target | Admitted attempt | Configured | Configuration digest | Bytes verified |\n" +
		"|---|---|---|---|---|---|\n" +
		"| cert-manager | cert-manager-03 | cert-manager-03/002 | yes | " + fxDigestC[:12] + " | yes |\n" +
		"\nClass D repositories whose admitted targets used more than one configuration digest: none.\n"
	if got := renderBlocks(b, d)["class-d"]; got != want {
		t.Errorf("class-d block:\n%s\nwant:\n%s", got, want)
	}

	// cert-manager-03's admitted attempt unconfigured: a rerun under no
	// configuration. The archived configuration C is then named by no
	// admitted attempt.
	s := fxBaselineSpec()
	cm := s.target("cert-manager-03")
	cm.config = "none"
	cm.doc = fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, "none", fxRoot("C", "c/1"))
	b = s.render().build(t)
	if !hasFinding(b, "class-d", "unconfigured", "cert-manager-03") {
		t.Errorf("an unconfigured class D target is not a finding:\n%s", findingsOf(b))
	}
	for _, c := range b.Configs {
		if c.Digest == fxDigestC && len(c.UsedBy) != 0 {
			t.Errorf("configuration C is used by %v; no admitted attempt names it", c.UsedBy)
		}
	}
	if tr := targetRowOf(b, "cert-manager-03"); tr == nil || tr.Configured {
		t.Errorf("cert-manager-03's target row %+v", tr)
	}

	// Two targets of one class D repository under different digests: delta
	// made class D, delta-05 under E and delta-06 under Z (alpha's, which
	// is also a finding of its own), each paired under its own digest.
	s = fxBaselineSpec()
	s.repo("delta").class = "D"
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	d5, d6 := s.target("delta-05"), s.target("delta-06")
	d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
	d6.config, d6.doc = fxDigestZ, fxDoc([]string{"./b"}, []string{"example.com/delta/b"}, ws, fxDigestZ, fxRoot("C", "c/1"))
	deltaAgg := func(config string) map[string]any {
		return fxDoc([]string{"./a/...", "./b/..."}, ws, ws, config, fxRoot("C", "c/1"))
	}
	s.aggregates = append(s.aggregates, &fxAggregate{"delta", 4, fxDigestZ, deltaAgg(fxDigestZ)})
	b = s.render().build(t)
	d, err = derive(b.Registration, b.Targets, b.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	if hasFinding(b, "class-d", "unconfigured", "") {
		t.Errorf("two configured class D targets under different digests are reported unconfigured:\n%s", findingsOf(b))
	}
	if !hasFinding(b, "config-repo", "mismatch", fxDigestZ) {
		t.Errorf("alpha's configuration used by delta-06 is not a finding:\n%s", findingsOf(b))
	}
	deltaRows := map[string]string{}
	for _, a := range b.Aggregates {
		if a.Repository == "delta" {
			deltaRows[a.Config] = a.Attempt
		}
	}
	if len(deltaRows) != 2 || deltaRows[fxDigestE] != "delta/003" || deltaRows[fxDigestZ] != "delta/004" {
		t.Errorf("delta's aggregate rows %v; want one per digest, E paired with delta/003 and Z with delta/004", deltaRows)
	}
	if c := comparisonRowOf(b, "delta-05"); c.AggregateAttempt != "delta/003" {
		t.Errorf("delta-05 paired %s, want delta/003", c.AggregateAttempt)
	}
	if c := comparisonRowOf(b, "delta-06"); c.AggregateAttempt != "delta/004" {
		t.Errorf("delta-06 paired %s, want delta/004", c.AggregateAttempt)
	}
	block := renderBlocks(b, d)["class-d"]
	if !strings.Contains(block, "by membership from the manifest's class letters: 2: cert-manager, delta.") ||
		!strings.HasSuffix(block, "used more than one configuration digest: delta.\n") {
		t.Errorf("class-d block with two digests:\n%s", block)
	}

	// The admitted document's digest differs from the attempt's: the bytes
	// are not verified, and the class D target is a finding.
	f := newFixture()
	f.obj(t, "attempts/cert-manager-03/002/stdout", func(m map[string]any) { m["config"].(map[string]any)["digest"] = fxDigestE })
	b = f.build(t)
	if !hasFinding(b, "config-bytes", "document-digest", "cert-manager-03") || !hasFinding(b, "class-d", "unconfigured", "cert-manager-03") {
		t.Errorf("a document digest differing from the attempt's:\n%s", findingsOf(b))
	}
	// A configuration present in the archive under a digest no attempt
	// names is evidence of nothing: used_by is empty and nothing else
	// changes.
	b = newFixture().build(t)
	for _, c := range b.Configs {
		if c.Digest == fxDigestZ && len(c.UsedBy) != 0 {
			t.Errorf("the unused configuration Z is used by %v", c.UsedBy)
		}
	}
}

// TestAvailableAggregatesAreListedByMembership (plan §5, C3): the
// repositories with an aggregate are listed by name from the manifest and
// from the store and compared as lists, so that a swapped aggregate or a
// missing one is seen though the count is unchanged.
func TestAvailableAggregatesAreListedByMembership(t *testing.T) {
	b := newFixture().build(t)
	d, err := derive(b.Registration, b.Targets, b.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	want := "- Repositories whose registration names an aggregate command: 2: alpha, delta.\n" +
		"- Repositories whose paired aggregate is available in the store: 2: alpha, delta.\n" +
		"- Comparison by membership: the two lists are equal.\n" +
		"- Available aggregates with incomplete ownership: none; with a root retaining via a local boundary: none.\n"
	if got := renderBlocks(b, d)["available-aggregates"]; got != want {
		t.Errorf("available-aggregates block:\n%s\nwant:\n%s", got, want)
	}
	// alpha's and delta's paired aggregate documents swapped: both still
	// "available", both findings naming the target that is not the
	// registered command's.
	f := newFixture()
	alpha, delta := f.files["aggregates/alpha/003/stdout"], f.files["aggregates/delta/002/stdout"]
	f.files["aggregates/alpha/003/stdout"], f.files["aggregates/delta/002/stdout"] = delta, alpha
	b = f.build(t)
	if !hasFinding(b, "aggregate-target", "mismatch", "alpha "+fxDigest) || !hasFinding(b, "aggregate-target", "mismatch", "delta none") {
		t.Errorf("swapped aggregates are not found:\n%s", findingsOf(b))
	}
	// delta's aggregates removed and one archived for cert-manager, which
	// §14.5 excepts: the count of aggregate subjects is unchanged, the lists
	// differ.
	f = newFixture()
	f.remove("aggregates/delta/")
	f.copyDir("aggregates/alpha/001", "aggregates/cert-manager/001")
	f.obj(t, "aggregates/cert-manager/001/attempt.json", func(m map[string]any) { m["id"], m["subject"] = "cert-manager/001", "cert-manager" })
	b = f.build(t)
	d, err = derive(b.Registration, b.Targets, b.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	got := renderBlocks(b, d)["available-aggregates"]
	if !strings.Contains(got, "names an aggregate command: 2: alpha, delta.") || !strings.Contains(got, "available in the store: 1: alpha.") ||
		!strings.Contains(got, "the two lists differ: registered but unavailable delta; available but unregistered none") {
		t.Errorf("available-aggregates block after removal and substitution:\n%s", got)
	}
	if !hasFinding(b, "aggregate-exception-attempts", "attempts", "cert-manager") || !hasFinding(b, "comparison-no-aggregate", "no-attempt", "delta-05") {
		t.Errorf("findings:\n%s", findingsOf(b))
	}
}

// TestNotAdmittedTargetIsAccounted: a target the runner held at G9 is
// accounted as not admitted, has no comparison row and contributes nothing
// to its repository's figures; the run reconciles with no finding.
func TestNotAdmittedTargetIsAccounted(t *testing.T) {
	b := vNotAdmitted().render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("findings:\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "delta-06"); m.Accounting != "not admitted: unresolved_ownership" {
		t.Fatalf("delta-06 is accounted %q", m.Accounting)
	}
	if comparisonRowOf(b, "delta-06") != nil || targetRowOf(b, "delta-06") != nil {
		t.Fatal("a target not admitted has a comparison or target row")
	}
	d, err := derive(b.Registration, b.Targets, b.Comparisons)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range d.Repos {
		if r.Repository == "delta" && r.Admitted != 1 {
			t.Fatalf("delta counts %d admitted targets, want 1", r.Admitted)
		}
	}
}

// TestIncompleteOwnershipIsNotCounted (check 7): an admitted document with
// ownership_complete false is a finding and yields no target row.
func TestIncompleteOwnershipIsNotCounted(t *testing.T) {
	f := newFixture()
	f.obj(t, "attempts/beta-02/001/stdout", func(m map[string]any) { m["ownership_complete"] = false })
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "beta-02", func(m map[string]any) { m["observation"].(map[string]any)["ownership_complete"] = false })
	b := f.build(t)
	if !hasFinding(b, "ownership-complete", "false", "beta-02") || targetRowOf(b, "beta-02") != nil {
		t.Errorf("an incomplete admitted document was counted:\n%s", findingsOf(b))
	}
	if m := memberRow(t, b, "beta-02"); m.Accounting != "not counted: see findings" {
		t.Errorf("beta-02 accounted %q", m.Accounting)
	}
}

// TestAdversarialStoreCases (plan §6): a configuration archived twice under
// two digests with one policy; an admission.tsv row whose configured column
// disagrees with admission.json; a checker output byte-identical except for
// pair order.
func TestAdversarialStoreCases(t *testing.T) {
	// Two empty policies whose bytes differ only in indentation: two
	// digests, one canonical value, no finding.
	s := noRuleSpec()
	f := s.render()
	other := "{\n    \"ownership\": {}\n}\n"
	od := sha256Hex([]byte(other))
	f.files["configs/"+od+"/config.json"] = []byte(other)
	f.files["configs/"+od+"/record.json"] = js(map[string]any{"repository": "alpha", "sha256": od, "archived_utc": "2026-01-01T00:00:00Z",
		"session": sConfZ, "origin": "response", "declared_rules": []Rule{}, "evidence_verified_at_pin": []string{}})
	f.files["configs/"+od+"/evidence.json"] = js(map[string]any{"repository": "alpha", "origin": "response", "triggered_by": []string{"alpha/002"},
		"authority": "an owner ruling in CORPUS-REGISTRATION.md", "assertions": []any{}})
	b := f.build(t)
	var canon []string
	for _, c := range b.Configs {
		if c.Digest == od || c.Digest == fxDigestZ {
			canon = append(canon, c.Canonical)
		}
	}
	if len(canon) != 2 || canon[0] != `{"ownership":{}}` || canon[1] != `{"ownership":{}}` {
		t.Errorf("the two formatting-only configurations: %v", canon)
	}
	// The second one's configure session reports Z's digest, which is the
	// one finding expected of this shape.
	for _, fd := range b.Findings {
		if !(fd.Check == "config-session" && fd.Condition == "result" && fd.Subject == od) {
			t.Errorf("unexpected finding %+v", fd)
		}
	}

	// admission.tsv's configured column disagreeing with admission.json.
	f = newFixture()
	tsv := string(f.files["sessions/"+sAdmit+"/admission.tsv"])
	tsv = strings.Replace(tsv, "alpha-01\talpha-01/001\teligible\ttrue\t", "alpha-01\talpha-01/001\teligible\tfalse\t", 1)
	f.files["sessions/"+sAdmit+"/admission.tsv"] = []byte(tsv)
	b = f.build(t)
	if !hasFinding(b, "admission-tsv", "configured", "alpha-01") {
		t.Errorf("admission.tsv disagreeing on configured is not a finding:\n%s", findingsOf(b))
	}

	// Checker output with two only_in_aggregate lines swapped: byte-identical
	// otherwise, and not the record ADR-0005 fixes.
	f = newFixture()
	out := strings.Split(string(f.files["comparisons/alpha-01/001/stdout"]), "\n")
	var oa []int
	for i, l := range out {
		if strings.HasPrefix(l, "only_in_aggregate\t") {
			oa = append(oa, i)
		}
	}
	if len(oa) < 2 {
		t.Fatal("the fixture's alpha-01 run has fewer than two only_in_aggregate lines")
	}
	out[oa[0]], out[oa[1]] = out[oa[1]], out[oa[0]]
	f.files["comparisons/alpha-01/001/stdout"] = []byte(strings.Join(out, "\n"))
	b = f.build(t)
	if !hasFinding(b, "run-output", "mismatch", "alpha-01") {
		t.Errorf("a reordered checker output is not a finding:\n%s", findingsOf(b))
	}
	if c := comparisonRowOf(b, "alpha-01"); c.Authenticated == "yes" {
		t.Error("a reordered checker output authenticated")
	}
}

// TestColumnContract (plan §5, F7/code-5): every base table has a typed
// schema; for every column one invalid cell, including "-" in each
// non-absent column and an unlisted enumeration value, is refused with the
// column and row named; a valid table round-trips.
func TestColumnContract(t *testing.T) {
	b := newFixture().build(t)
	tables := baseTables(b)
	schemas := baseSchemas()
	if len(tables) != len(schemas) {
		t.Fatalf("%d base tables, %d schemas", len(tables), len(schemas))
	}
	for i, s := range schemas {
		if tables[i].name != s.name || strings.Join(tables[i].header, "\t") != strings.Join(s.header(), "\t") {
			t.Errorf("%s: header %v, schema %v", tables[i].name, tables[i].header, s.header())
		}
	}
	// Round trip: the rendered tables read back and re-rendered are the
	// same bytes.
	dir := t.TempDir()
	if err := writeTables(dir, tables); err != nil {
		t.Fatal(err)
	}
	back, err := readBase(dir)
	if err != nil {
		t.Fatalf("the valid tables are refused: %v", err)
	}
	for i, tb := range baseTables(back) {
		if !bytes.Equal(tb.bytes(), tables[i].bytes()) {
			t.Errorf("%s does not round-trip:\n%s\nwant\n%s", tb.name, tb.bytes(), tables[i].bytes())
		}
	}
	// One invalid cell per column, in a table with at least one row.
	for i, s := range schemas {
		tb := tables[i]
		if len(tb.rows) == 0 {
			continue
		}
		for j, c := range s.cols {
			var invalid string
			switch {
			case c.kind == kOptCount:
				// Present where absent, or absent where present.
				cells := map[string]string{}
				for k, cc := range s.cols {
					cells[cc.name] = tb.rows[0][k]
				}
				if c.when(cells) {
					invalid = "-"
				} else {
					invalid = "7"
				}
			case c.absent:
				invalid = "\x7f not a value"
				if c.kind == kText {
					continue
				}
			default:
				invalid = "-"
			}
			rows := [][]string{append([]string(nil), tb.rows[0]...)}
			rows[0][j] = invalid
			err := s.validate(rows)
			if err == nil {
				t.Errorf("%s column %s accepts %q", s.name, c.name, invalid)
				continue
			}
			if !strings.Contains(err.Error(), s.name+":2 "+c.name) {
				t.Errorf("%s column %s: the refusal does not name the column and row: %v", s.name, c.name, err)
			}
		}
		for j, c := range s.cols {
			if c.kind != kEnum {
				continue
			}
			rows := [][]string{append([]string(nil), tb.rows[0]...)}
			rows[0][j] = "unlisted"
			if err := s.validate(rows); err == nil || !strings.Contains(err.Error(), c.name) {
				t.Errorf("%s column %s accepts an unlisted value: %v", s.name, c.name, err)
			}
		}
	}
	// The absent value in a count column reaches no derivation: the
	// outcome column of comparisons.tsv refuses "-", and a defined ratio
	// over a zero surface is refused.
	co := tableNamed(t, tables, "comparisons.tsv")
	rows := [][]string{append([]string(nil), co.rows[0]...)}
	rows[0][2] = "-"
	if err := schemas[10].validate(rows); err == nil || !strings.Contains(err.Error(), "outcome") {
		t.Errorf("'-' in outcome is accepted: %v", err)
	}
}

// TestRecordNumbers: a record directory's name is read as the runner writes
// it, fmt.Sprintf("%03d", n) from 1.
func TestRecordNumbers(t *testing.T) {
	for name, want := range map[string]int{"001": 1, "042": 42, "999": 999, "1000": 1000, "12345": 12345} {
		if n, cond := recordNumber(name); n != want || cond != "" {
			t.Errorf("%q: %d %q, want %d", name, n, cond, want)
		}
	}
	for name, want := range map[string]string{"0001": "non-canonical", "01": "non-canonical", "1": "non-canonical",
		"000": "non-canonical", "01000": "non-canonical", "": "malformed", "x01": "malformed", "+001": "malformed",
		"-01": "malformed", "001 ": "malformed", "１２３": "malformed"} {
		if _, cond := recordNumber(name); cond != want {
			t.Errorf("%q: %q, want %q", name, cond, want)
		}
	}
	ev := &Evidence{Dirs: map[string]bool{"attempts/t/001": true, "attempts/t/0001": true, "attempts/t/00001": true,
		"attempts/t/1000": true, "attempts/t/0002": true, "attempts/t/x": true}, Digest: map[string]string{"attempts/t/003": "f"}}
	if got := strings.Join(ev.numbered("attempts", "t"), ","); got != "t/001,t/1000" {
		t.Errorf("numbered %s", got)
	}
	if got := fmt.Sprint(ev.badNumbers("attempts", "t")); got != "[[00001 aliased] [0001 aliased] [0002 non-canonical] [003 file] [x malformed]]" {
		t.Errorf("badNumbers %s", got)
	}
}

// TestFormattingOnlyConfigurationsAreOnePolicy: two empty policies whose
// bytes differ only in whitespace have different digests, the same
// canonical value and no declared rule.
func TestFormattingOnlyConfigurationsAreOnePolicy(t *testing.T) {
	a := []byte("{\n  \"ownership\": {}\n}\n")
	b := []byte("{\n    \"ownership\": {}\n}\n")
	if sha256Hex(a) == sha256Hex(b) {
		t.Fatal("the two files hash alike")
	}
	ca, _ := canonicalJSON(a)
	cb, _ := canonicalJSON(b)
	ra, _ := configRules(a)
	rb, _ := configRules(b)
	if ca != `{"ownership":{}}` || ca != cb || len(ra) != 0 || len(rb) != 0 {
		t.Errorf("canonical %q and %q, rules %v and %v", ca, cb, ra, rb)
	}
}

// TestIdentityIsRecheckedByTheCommand (check 6): a document whose target,
// context or first-party set differs from the registration is a finding,
// whatever the runner admitted.
func TestIdentityIsRecheckedByTheCommand(t *testing.T) {
	for cond, edit := range map[string]func(m map[string]any){
		"target":      func(m map[string]any) { m["target"] = []string{"./cmd/b"} },
		"first-party": func(m map[string]any) { m["first_party_modules"] = []string{"example.com/other"} },
		"context":     func(m map[string]any) { m["effective_context"].(map[string]any)["goos"] = "windows" },
	} {
		f := newFixture()
		f.obj(t, "attempts/alpha-01/001/stdout", edit)
		b := f.build(t)
		check := map[string]string{"target": "identity-target", "first-party": "identity-first-party", "context": "identity-context"}[cond]
		if !hasFinding(b, check, "", "alpha-01") {
			t.Errorf("%s: no %s finding:\n%s", cond, check, findingsOf(b))
		}
	}
	// The analysis root is the main module's root: cert-manager-03 is
	// typed in cmd/c with pattern ".", its go.mod in cmd/c, so its target
	// renders as "."; a document saying "./cmd/c" is a finding.
	f := newFixture()
	f.obj(t, "attempts/cert-manager-03/002/stdout", func(m map[string]any) { m["target"] = []string{"./cmd/c"} })
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) { m["observation"].(map[string]any)["target"] = []string{"./cmd/c"} })
	if b := f.build(t); !hasFinding(b, "identity-target", "mismatch", "cert-manager-03") {
		t.Errorf("a target rendered from the working directory instead of the main module root is not a finding:\n%s", findingsOf(b))
	}
	// And a workspace target renders from the workspace root: delta-05 is
	// "./a".
	want, _, err := expectedTarget(Target{Repository: "delta", Workdir: ".", Pattern: "./a", GoMod: []string{"a/go.mod"}}, map[string]json.RawMessage{"workspace": json.RawMessage(`["x"]`)})
	if err != nil || strings.Join(want, ",") != "./a" {
		t.Errorf("workspace target renders %v, %v", want, err)
	}
	want, _, err = expectedTarget(Target{Repository: "cm", Workdir: "cmd/c", Pattern: ".", GoMod: []string{"cmd/c/go.mod"}}, map[string]json.RawMessage{"workspace": json.RawMessage(`[]`)})
	if err != nil || strings.Join(want, ",") != "." {
		t.Errorf("main-module target renders %v, %v", want, err)
	}
}
