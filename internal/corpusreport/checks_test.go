package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/ownership"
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
	// earlier_attempts lists the attempts before the paired one, not the
	// later alpha/004.
	if a := aggregateRowOf(b, "alpha"); a.Attempt != "alpha/003" || a.Earlier != "alpha/001,alpha/002" {
		t.Errorf("alpha's aggregate row %+v, want alpha/003 with alpha/001 and alpha/002 earlier", a)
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
	if r := tsvRowBy(t, at, "attempt", "delta-05/002"); r["kind"] != "target" || r["purpose"] != "rerun" || r["previous_attempts"] != "delta-05/001" {
		t.Errorf("attempts.tsv delta-05/002: %v", r)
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
	// The purpose column is closed; the verbatim purpose is the finding's.
	if purposes["beta-02/001"] != "other" {
		t.Errorf("the unknown purpose's cell is %q, want other", purposes["beta-02/001"])
	}
	for _, f := range b.Findings {
		if f.Check == "attempt-purpose" && f.Subject == "attempts/beta-02/001" && f.Detail != `purpose "oops" is not one of the runner's three` {
			t.Errorf("the finding does not carry the purpose verbatim: %q", f.Detail)
		}
	}
}

// TestContradictingAttemptIsRejectedNotRepaired (plan §5, F4/code-4): an
// attempt whose attempt.json contradicts its directory, in its id, kind or
// subject in turn, is a finding; its target's membership row is unreadable
// in every cell derived from attempts, and keeps what the admission record
// says; the target yields no target row and no configuration row, and its
// comparison row stays, not_validated, so that the runner-admitted target
// remains in the accounting; a contradicting aggregate attempt leaves its
// repository's aggregate unavailable with no fallback pairing.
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
		if m.Readable || m.Unreadable != 1 || m.Accounting != "unreadable: attempt alpha-01/001 (see findings)" {
			t.Errorf("%s: alpha-01's membership row %+v", cond, m)
		}
		row := tsvRow(t, tableNamed(t, baseTables(b), "membership.tsv"), "1")
		for _, col := range []string{"attempts", "initial_attempts", "rerun_attempts", "configured_attempts", "configured_first", "configured_reruns", "latest_attempt"} {
			if row[col] != "-" {
				t.Errorf("%s: membership.tsv alpha-01 %s is %q, want -", cond, col, row[col])
			}
		}
		if row["unreadable_attempts"] != "1" || row["readable"] != "false" || row["admission"] != "eligible" || row["comparison_outcome"] != "not_validated" {
			t.Errorf("%s: membership.tsv alpha-01 unreadable %q readable %q admission %q outcome %q", cond, row["unreadable_attempts"], row["readable"], row["admission"], row["comparison_outcome"])
		}
		if targetRowOf(b, "alpha-01") != nil {
			t.Errorf("%s: a target with a contradicting attempt has a target row", cond)
		}
		if c := comparisonRowOf(b, "alpha-01"); c == nil || c.Outcome != "not_validated" || c.RatioStatus != "N/A: target not validated" || c.TargetExternal != noValue {
			t.Errorf("%s: alpha-01's comparison row %+v; want not_validated", cond, c)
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
		if a.Status != "unavailable" || a.Attempt != "-" || a.Why != "unreadable attempt alpha/003 (see findings)" || a.Cond != "unreadable-attempt" {
			t.Errorf("aggregate %s: alpha's aggregate row %+v; want unavailable with no fallback pairing", cond, a)
		}
		c := comparisonRowOf(b, "alpha-01")
		if c == nil || c.Outcome != "unavailable" || c.AggregateAttempt != "-" || c.AggregateExternal != noValue {
			t.Errorf("aggregate %s: alpha-01's comparison row %+v", cond, c)
		}
		if !hasFinding(b, "comparison-no-aggregate", "unreadable-attempt", "alpha-01") {
			t.Errorf("aggregate %s: no comparison-no-aggregate finding", cond)
		}
		if targetRowOf(b, "alpha-01") == nil {
			t.Errorf("aggregate %s: the target itself was dropped; only its aggregate is unreadable", cond)
		}
	}
}

// TestClassDConfigurationByMembership (plan §5, class D): every admitted
// target of a class D repository is checked, by its own admitted attempt,
// against the configuration that attempt mounted: a class D target
// admitted unconfigured; one configured and one unconfigured target in one
// class D repository; a configuration archived but named by no attempt;
// two targets of one class D repository under different digests; a
// document digest differing from the attempt's.
func TestClassDConfigurationByMembership(t *testing.T) {
	block := func(b *Base) string {
		d, err := deriveBase(b)
		if err != nil {
			t.Fatal(err)
		}
		return renderBlocks(b, d)["class-d"]
	}
	head := "| Repository | Target | Admitted attempt | Configured | Configuration digest | Bytes archived under the digest | Check 9, a verified configuration active | Counted |\n" +
		"|---|---|---|---|---|---|---|---|\n"
	// The baseline's generated block, written by hand.
	b := newFixture().build(t)
	want := "Class D repositories, by membership from the manifest's class letters: 1: cert-manager.\n\n" + head +
		"| cert-manager | cert-manager-03 | cert-manager-03/002 | yes | " + fxDigestC[:12] + " | yes | met: a verified configuration was active | yes |\n" +
		"\nClass D repositories whose admitted targets used more than one configuration digest: none.\n"
	if got := block(b); got != want {
		t.Errorf("class-d block:\n%s\nwant:\n%s", got, want)
	}

	// cert-manager-03's admitted attempt unconfigured: a rerun under no
	// configuration. It is a finding, it is not counted, and the block
	// still lists it. The archived configuration C is then named by no
	// admitted attempt.
	s := fxBaselineSpec()
	cm := s.target("cert-manager-03")
	cm.config = "none"
	cm.doc = fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, "none", fxRoot("C", "c/1"))
	b = s.render().build(t)
	if !hasFinding(b, "class-d", "unconfigured", "cert-manager-03") {
		t.Errorf("an unconfigured class D target is not a finding:\n%s", findingsOf(b))
	}
	if targetRowOf(b, "cert-manager-03") != nil || memberRow(t, b, "cert-manager-03").Accounting != "not counted: findings on the target" {
		t.Errorf("an unconfigured class D target is counted: %+v", memberRow(t, b, "cert-manager-03"))
	}
	for _, c := range b.Configs {
		if c.Digest == fxDigestC && len(c.UsedBy) != 0 {
			t.Errorf("configuration C is used by %v; no admitted attempt names it", c.UsedBy)
		}
	}
	want = "Class D repositories, by membership from the manifest's class letters: 1: cert-manager.\n\n" + head +
		"| cert-manager | cert-manager-03 | cert-manager-03/002 | no | none | - | not met: no verified active configuration (finding class-d) | no: findings on the target |\n" +
		"\nClass D repositories whose admitted targets used more than one configuration digest: none.\n"
	if got := block(b); got != want {
		t.Errorf("class-d block with an unconfigured class D target:\n%s\nwant:\n%s", got, want)
	}

	// One configured and one unconfigured target of one class D
	// repository: delta made class D, delta-05 under E (paired with
	// delta/003), delta-06 unconfigured (paired with delta/002). Only
	// delta-06 is a finding, and "none" is not a second digest.
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	s = fxBaselineSpec()
	s.repo("delta").class = "D"
	d5 := s.target("delta-05")
	d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
	b = s.render().build(t)
	var classD []string
	for _, f := range b.Findings {
		if f.Check == "class-d" {
			classD = append(classD, f.Subject)
		}
	}
	if strings.Join(classD, ",") != "delta-06" {
		t.Errorf("class-d findings for %v, want delta-06 alone:\n%s", classD, findingsOf(b))
	}
	if targetRowOf(b, "delta-05") == nil || targetRowOf(b, "delta-06") != nil {
		t.Errorf("delta-05 counted %t, delta-06 counted %t; want true and false", targetRowOf(b, "delta-05") != nil, targetRowOf(b, "delta-06") != nil)
	}
	want = "Class D repositories, by membership from the manifest's class letters: 2: cert-manager, delta.\n\n" + head +
		"| cert-manager | cert-manager-03 | cert-manager-03/002 | yes | " + fxDigestC[:12] + " | yes | met: a verified configuration was active | yes |\n" +
		"| delta | delta-05 | delta-05/001 | yes | " + fxDigestE[:12] + " | yes | met: a verified configuration was active | yes |\n" +
		"| delta | delta-06 | delta-06/001 | no | none | - | not met: no verified active configuration (finding class-d) | no: findings on the target |\n" +
		"\nClass D repositories whose admitted targets used more than one configuration digest: none.\n"
	if got := block(b); got != want {
		t.Errorf("class-d block with one configured and one unconfigured target:\n%s\nwant:\n%s", got, want)
	}

	// Two targets of one class D repository under two of its own digests,
	// delta-05 under E and delta-06 under W, each paired under its own: no
	// finding, and the repository is named as using more than one digest.
	s = fxBaselineSpec()
	s.repo("delta").class = "D"
	d5, d6 := s.target("delta-05"), s.target("delta-06")
	d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
	d6.config, d6.doc = fxDigestW, fxDoc([]string{"./b"}, []string{"example.com/delta/b"}, ws, fxDigestW, fxRoot("C", "c/1"))
	deltaAgg := func(config string) map[string]any {
		return fxDoc([]string{"./a/...", "./b/..."}, ws, ws, config, fxRoot("C", "c/1"))
	}
	s.aggregates = append(s.aggregates, &fxAggregate{"delta", 4, fxDigestW, deltaAgg(fxDigestW)})
	s.configs = []fxArchivedConfig{
		{fxDigest, "alpha", sConf, "alpha-01/001"}, {fxDigestE, "delta", sConfE, "delta/001"},
		{fxDigestZ, "alpha", sConfZ, "alpha/002"}, {fxDigestC, "cert-manager", sConfC, "cert-manager-03/001"},
		{fxDigestW, "delta", sConfW, "delta-06/001"},
	}
	b = s.render().build(t)
	if len(b.Findings) != 0 {
		t.Errorf("two configured class D targets under two of their repository's digests have findings:\n%s", findingsOf(b))
	}
	deltaRows := map[string]string{}
	for _, a := range b.Aggregates {
		if a.Repository == "delta" {
			deltaRows[a.Config] = a.Attempt
		}
	}
	if len(deltaRows) != 2 || deltaRows[fxDigestE] != "delta/003" || deltaRows[fxDigestW] != "delta/004" {
		t.Errorf("delta's aggregate rows %v; want one per digest, E paired with delta/003 and W with delta/004", deltaRows)
	}
	if c := comparisonRowOf(b, "delta-05"); c.AggregateAttempt != "delta/003" {
		t.Errorf("delta-05 paired %s, want delta/003", c.AggregateAttempt)
	}
	if c := comparisonRowOf(b, "delta-06"); c.AggregateAttempt != "delta/004" {
		t.Errorf("delta-06 paired %s, want delta/004", c.AggregateAttempt)
	}
	if got := block(b); !strings.Contains(got, "by membership from the manifest's class letters: 2: cert-manager, delta.") ||
		!strings.HasSuffix(got, "used more than one configuration digest: delta.\n") {
		t.Errorf("class-d block with two digests:\n%s", got)
	}

	// A configuration of another repository mounted for a target: alpha's
	// configuration under delta-06 is a finding naming the target, which is
	// not counted.
	s = fxBaselineSpec()
	d6 = s.target("delta-06")
	d6.config, d6.doc = fxDigestZ, fxDoc([]string{"./b"}, []string{"example.com/delta/b"}, ws, fxDigestZ, fxRoot("C", "c/1"))
	s.aggregates = append(s.aggregates, &fxAggregate{"delta", 4, fxDigestZ, deltaAgg(fxDigestZ)})
	b = s.render().build(t)
	if !hasFinding(b, "config-repo", "mismatch", "delta-06") || targetRowOf(b, "delta-06") != nil {
		t.Errorf("a configuration of another repository is counted:\n%s", findingsOf(b))
	}

	// The admitted document's digest differs from the attempt's: the bytes
	// are not verified, the class D target is a finding and not counted.
	f := newFixture()
	f.obj(t, "attempts/cert-manager-03/002/stdout", func(m map[string]any) { m["config"].(map[string]any)["digest"] = fxDigestE })
	b = f.build(t)
	if !hasFinding(b, "config-bytes", "document-digest", "cert-manager-03") || !hasFinding(b, "class-d", "unconfigured", "cert-manager-03") ||
		targetRowOf(b, "cert-manager-03") != nil {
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
// from the store, once each, and compared as lists, so that a swapped
// aggregate, a missing one, or a repository with one of its two pairings
// missing is seen though the count is unchanged.
func TestAvailableAggregatesAreListedByMembership(t *testing.T) {
	blockOf := func(b *Base) string {
		d, err := deriveBase(b)
		if err != nil {
			t.Fatal(err)
		}
		return renderBlocks(b, d)["available-aggregates"]
	}
	b := newFixture().build(t)
	want := "- Repositories whose registration names an aggregate command: 2: alpha, delta.\n" +
		"- Repositories whose paired aggregate is available in the store: 2: alpha, delta.\n" +
		"- Comparison by membership: the two lists are equal.\n" +
		"- Available aggregates with incomplete ownership: none; with a root retaining via a local boundary: none.\n"
	if got := blockOf(b); got != want {
		t.Errorf("available-aggregates block:\n%s\nwant:\n%s", got, want)
	}
	// The hand-worked store, where delta is paired under E and W: each
	// repository once, written by hand. golf's aggregate is available
	// with incomplete ownership.
	b = hwSpec().render().build(t)
	want = "- Repositories whose registration names an aggregate command: 9: alpha, bravo, delta, foxtrot, golf, hotel, india, juliet, kilo.\n" +
		"- Repositories whose paired aggregate is available in the store: 9: alpha, bravo, delta, foxtrot, golf, hotel, india, juliet, kilo.\n" +
		"- Comparison by membership: the two lists are equal.\n" +
		"- Available aggregates with incomplete ownership: golf; with a root retaining via a local boundary: none.\n"
	if got := blockOf(b); got != want {
		t.Errorf("hand-worked available-aggregates block:\n%s\nwant:\n%s", got, want)
	}
	// The hand-worked store with delta/002, its W pairing, removed: delta
	// is not available, though one of its pairings is.
	f := hwSpec().render()
	f.remove("aggregates/delta/002/")
	b = f.build(t)
	if got := blockOf(b); !strings.Contains(got, "available in the store: 8: alpha, bravo, foxtrot, golf, hotel, india, juliet, kilo.") ||
		!strings.Contains(got, "the two lists differ: registered but unavailable delta; available but unregistered none") {
		t.Errorf("available-aggregates block with one of delta's pairings missing:\n%s", got)
	}
	// alpha's and delta's paired aggregate documents swapped: each is a
	// finding naming the target that is not the registered command's, and
	// neither pairs with anything.
	f = newFixture()
	alpha, delta := f.files["aggregates/alpha/003/stdout"], f.files["aggregates/delta/002/stdout"]
	f.files["aggregates/alpha/003/stdout"], f.files["aggregates/delta/002/stdout"] = delta, alpha
	b = f.build(t)
	if !hasFinding(b, "aggregate-target", "mismatch", "alpha "+fxDigest) || !hasFinding(b, "aggregate-target", "mismatch", "delta none") {
		t.Errorf("swapped aggregates are not found:\n%s", findingsOf(b))
	}
	if got := blockOf(b); !strings.Contains(got, "available in the store: 0: none.") || !strings.Contains(got, "registered but unavailable alpha, delta") {
		t.Errorf("available-aggregates block with swapped aggregates:\n%s", got)
	}
	// alpha's aggregates removed, alpha being the first name, and one
	// archived for cert-manager, which §14.5 excepts: the count of
	// aggregate subjects is unchanged, the lists differ, and alpha is the
	// one named.
	f = newFixture()
	f.remove("aggregates/alpha/")
	f.copyDir("aggregates/delta/001", "aggregates/cert-manager/001")
	f.obj(t, "aggregates/cert-manager/001/attempt.json", func(m map[string]any) { m["id"], m["subject"] = "cert-manager/001", "cert-manager" })
	b = f.build(t)
	if got := blockOf(b); !strings.Contains(got, "names an aggregate command: 2: alpha, delta.") || !strings.Contains(got, "available in the store: 1: delta.") ||
		!strings.Contains(got, "the two lists differ: registered but unavailable alpha; available but unregistered none") {
		t.Errorf("available-aggregates block after removal and substitution:\n%s", got)
	}
	if !hasFinding(b, "aggregate-exception-attempts", "attempts", "cert-manager") || !hasFinding(b, "comparison-no-aggregate", "no-attempt", "alpha-01") {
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
	d, err := deriveBase(b)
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
	if m := memberRow(t, b, "beta-02"); m.Accounting != "not counted: ownership incomplete" {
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
	if c := comparisonRowOf(b, "alpha-01"); c.Authenticated == "yes" || c.Outcome != "unauthenticated" {
		t.Errorf("a reordered checker output: authenticated %q, outcome %q; want not authenticated and no verdict", c.Authenticated, c.Outcome)
	}
	d, err := deriveBase(b)
	if err != nil {
		t.Fatal(err)
	}
	if r := repoNamed(t, d, "alpha"); r.Scoping != "unscored: alpha-01 comparison not authenticated" {
		t.Errorf("alpha is scored %q from an unauthenticated run, want unscored, naming alpha-01", r.Scoping)
	}
}

// TestColumnContract (plan §5, F7/code-5): every base table has a typed
// schema; free text is admitted only where a runner string is carried
// verbatim and nothing derives from it; for every column one invalid cell,
// including "-" in each column that always has a value and an unlisted
// enumeration value, is refused with the column and row named; the cells
// the derivation branches on are closed, and each table's cross-cell
// invariants hold; a valid table round-trips.
func TestColumnContract(t *testing.T) {
	b := hwSpec().render().build(t)
	tables := baseTables(b)
	schemas := baseSchemas()
	if len(tables) != len(schemas) {
		t.Fatalf("%d base tables, %d schemas", len(tables), len(schemas))
	}
	schemaOf := map[string]schema{}
	for i, s := range schemas {
		schemaOf[s.name] = s
		if tables[i].name != s.name || strings.Join(tables[i].header, "\t") != strings.Join(s.header(), "\t") {
			t.Errorf("%s: header %v, schema %v", tables[i].name, tables[i].header, s.header())
		}
	}
	// Free text only in the verbatim runner strings and the findings'
	// subject and detail; none of them is read by any derivation.
	verbatim := map[string]bool{"sessions.tsv flags": true, "sessions.tsv result": true, "sessions.tsv error": true, "attempts.tsv reason": true,
		"configs.tsv authority_text": true, "comparisons.tsv checker_warnings": true, "findings.tsv subject": true, "findings.tsv detail": true}
	for _, s := range schemas {
		for _, c := range s.cols {
			if (c.kind == kText) != verbatim[s.name+" "+c.name] {
				t.Errorf("%s column %s: free text %t, want %t", s.name, c.name, c.kind == kText, verbatim[s.name+" "+c.name])
			}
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
	// One invalid cell per column, in each table's first row (findings.tsv,
	// empty here, is given one).
	for i, s := range schemas {
		base := tables[i].rows
		if len(base) == 0 {
			base = [][]string{{"some-check", "some-condition", "membership", "a subject", "a detail"}}
		}
		for j, c := range s.cols {
			var invalid string
			switch {
			case c.kind == kOptCount:
				// Present where absent, or absent where present.
				cells := map[string]string{}
				for k, cc := range s.cols {
					cells[cc.name] = base[0][k]
				}
				if c.when(cells) {
					invalid = "-"
				} else {
					invalid = "7"
				}
			case c.kind == kText:
				invalid = ""
			case c.absent:
				invalid = "\x7f not a value"
			default:
				invalid = "-"
			}
			rows := [][]string{append([]string(nil), base[0]...)}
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
			rows := [][]string{append([]string(nil), base[0]...)}
			rows[0][j] = "unlisted"
			if err := s.validate(rows); err == nil || !strings.Contains(err.Error(), s.name+":2 "+c.name) {
				t.Errorf("%s column %s accepts an unlisted value: %v", s.name, c.name, err)
			}
		}
	}
	// The cells the derivation branches on, the cross-cell invariants and
	// the cross-table references, on the hand-worked tables: each edit is
	// refused by readBase, naming the table, the row and the column, the
	// invariant or the reference. Each case is one branch of the checks; a
	// check with several branches has a case for each.
	for _, c := range contractCases() {
		d := t.TempDir()
		if err := writeTables(d, editTables(t, tables, c.edits)); err != nil {
			t.Fatal(err)
		}
		_, err := readBase(d)
		if err == nil || !regexp.MustCompile(c.want).MatchString(err.Error()) {
			t.Errorf("%s: readBase gives %v, want a refusal matching %s", c.name, err, c.want)
		}
		// The generate path reads its own tables through the same
		// contract: the same edit made before writing is refused there too.
		if _, err := baseFromTables(editTables(t, tables, c.edits)); err == nil {
			t.Errorf("%s: baseFromTables accepts the edit", c.name)
		}
	}
}

// tableEdit changes one row of one table, keyed by a column; nil cells
// delete the row.
type tableEdit struct {
	table, keyCol, key string
	cells              map[string]string
}

type contractCase struct {
	name  string
	edits []tableEdit
	want  string
}

func one(table, keyCol, key string, cells map[string]string) []tableEdit {
	return []tableEdit{{table, keyCol, key, cells}}
}

const (
	cfgDelta1 = "9e996c9b78a3a9cd33e54afda889656e37656fbacb0c18884b8f772d7bc24007"
	cfgDelta2 = "b6d5d36f5a80afbde236559f9719708b578e62cff52fe244b63d44cc0f20fadd"
)

func contractCases() []contractCase {
	unscoredCells := map[string]string{"outcome": "unavailable", "ratio_status": "N/A: no aggregate available", "aggregate_external": "-",
		"pairs_target": "-", "pairs_aggregate": "-", "only_in_target": "-", "only_in_aggregate": "-", "ratio": "-", "ratio_decimal": "-"}
	return []contractCase{
		// Cells.
		{"invented ratio status", one("comparisons.tsv", "target", "hotel-11", map[string]string{"ratio_status": "N/A: invented", "ratio": "-", "ratio_decimal": "-"}), `comparisons.tsv:\d+ ratio_status`},
		{"misspelt §14.5 exception", one("registration.tsv", "repository", "cert-manager", map[string]string{"aggregate": "exception(§14.5)"}), `registration.tsv:\d+ aggregate`},
		{"invented composition row", one("registration.tsv", "repository", "kilo", map[string]string{"composition_row": "invented row"}), `registration.tsv:\d+ composition_row`},
		{"the absent value in outcome", one("comparisons.tsv", "target", "alpha-01", map[string]string{"outcome": "-"}), `comparisons.tsv:\d+ outcome`},
		{"a numerical placeholder for an absent count", one("comparisons.tsv", "target", "charlie-04", map[string]string{"pairs_target": "-1"}), `comparisons.tsv:\d+ pairs_target`},
		{"a cell that is not encoded", one("attempts.tsv", "attempt", "alpha-01/001", map[string]string{"reason": `a \q escape`}), `attempts.tsv:\d+ reason: .* is not an encoded cell`},
		{"an unknown admission status", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "admitted"}), `membership.tsv:\d+ admission`},
		{"an unknown configuration origin", one("configs.tsv", "digest", cfgDelta1, map[string]string{"origin": "pasted"}), `configs.tsv:\d+ origin`},
		{"a module decided by two rules split at the joint", one("configurations.tsv", "target", "delta-05", map[string]string{"modules_decided_by_assertion": "m <- a -> first_party +"}), `configurations.tsv:\d+ modules_decided_by_assertion`},
		{"an accounting outside the closed set", one("membership.tsv", "target", "alpha-01", map[string]string{"accounting": "not counted: because"}), `membership.tsv:\d+ accounting`},
		// Cross-cell invariants.
		{"retention classes not summing to the roots", one("targets.tsv", "target", "india-12", map[string]string{"retained_through_another_root": "2"}), `targets.tsv:\d+: the three retention classes do not sum`},
		{"a per-root count above the roots", one("targets.tsv", "target", "india-12", map[string]string{"roots_with_s_local": "9"}), `targets.tsv:\d+: a per-root count exceeds direct_roots`},
		{"configured disagreeing with config", one("targets.tsv", "target", "alpha-01", map[string]string{"configured": "true"}), `targets.tsv:\d+: configured disagrees with config`},
		{"a verdict from an unauthenticated run", one("comparisons.tsv", "target", "alpha-01", map[string]string{"authenticated": "no: reordered"}), `comparisons.tsv:\d+: a verdict, refusal or checker failure needs an authenticated record of a paired run`},
		{"a verdict with no record", one("comparisons.tsv", "target", "alpha-01", map[string]string{"record": "-"}), `comparisons.tsv:\d+: a verdict, refusal or checker failure needs an authenticated record of a paired run`},
		{"a verdict with no paired aggregate", one("comparisons.tsv", "target", "alpha-01", map[string]string{"aggregate_attempt": "-"}), `comparisons.tsv:\d+: a verdict, refusal or checker failure needs an authenticated record of a paired run`},
		{"an authenticated record under another outcome", one("comparisons.tsv", "target", "charlie-04", map[string]string{"authenticated": "yes"}), `comparisons.tsv:\d+: an authenticated record with an outcome that is not its own`},
		{"an unauthenticated outcome that does not say why", one("comparisons.tsv", "target", "alpha-01", map[string]string{"outcome": "unauthenticated", "authenticated": "-",
			"pairs_target": "-", "pairs_aggregate": "-", "only_in_target": "-", "only_in_aggregate": "-"}), `comparisons.tsv:\d+: an unauthenticated outcome says why`},
		{"class C outcome under another ratio status", one("comparisons.tsv", "target", "charlie-04", map[string]string{"ratio_status": "undefined: §14.5 exception"}), `comparisons.tsv:\d+: outcome and ratio_status disagree`},
		{"not validated with a target surface", one("comparisons.tsv", "target", "charlie-04", map[string]string{"outcome": "not_validated", "ratio_status": "N/A: target not validated"}), `comparisons.tsv:\d+ target_external`},
		{"a validated target with no admitted attempt", one("comparisons.tsv", "target", "charlie-04", map[string]string{"target_attempt": "-"}), `comparisons.tsv:\d+: a validated target with no admitted attempt`},
		{"an aggregate attempt of another repository", one("comparisons.tsv", "target", "alpha-01", map[string]string{"aggregate_attempt": "bravo/001"}), `comparisons.tsv:\d+: aggregate_attempt is not the repository's`},
		// The two branches of the warnings cell's check (code review C-2 at
		// 2b52978): a disclosure on a record that did not authenticate, and
		// a cell that is not a JSON array of warnings.
		{"checker warnings on an unauthenticated record", one("comparisons.tsv", "target", "alpha-01", map[string]string{"outcome": "unauthenticated",
			"authenticated": "no: run-exit-recorded/differs", "pairs_target": "-", "pairs_aggregate": "-", "only_in_target": "-", "only_in_aggregate": "-",
			"checker_warnings": `["w"]`}), `comparisons.tsv:\d+: checker warnings on a record that did not authenticate`},
		{"checker warnings with no record", one("comparisons.tsv", "target", "charlie-04", map[string]string{"checker_warnings": `["w"]`}),
			`comparisons.tsv:\d+: checker warnings on a record that did not authenticate`},
		{"checker warnings that are no JSON array", one("comparisons.tsv", "target", "alpha-01", map[string]string{"checker_warnings": "w; v"}),
			`comparisons.tsv:\d+: checker warnings that are not a JSON array of warnings`},
		{"checker warnings that are an empty array", one("comparisons.tsv", "target", "alpha-01", map[string]string{"checker_warnings": "[]"}),
			`comparisons.tsv:\d+: checker warnings that are not a JSON array of warnings`},
		{"a defined ratio over a zero surface", one("comparisons.tsv", "target", "alpha-01", map[string]string{"target_external": "0", "ratio": "8/0"}), `base-tables/ratio`},
		{"a class C cell on an application repository", one("registration.tsv", "repository", "alpha", map[string]string{"aggregate": "none: class C, the target is already ./..."}), `registration.tsv:\d+: class C and the class C aggregate cell disagree`},
		{"attempts by purpose not summing", one("membership.tsv", "target", "alpha-01", map[string]string{"initial_attempts": "2"}), `membership.tsv:\d+: the attempts by purpose do not sum`},
		{"an available aggregate with no ownership", one("aggregates.tsv", "attempt", "alpha/001", map[string]string{"ownership_complete": "-"}), `aggregates.tsv:\d+: status, ownership_complete and why disagree`},
		{"verified bytes with no canonical policy", one("configs.tsv", "digest", cfgDelta1, map[string]string{"canonical_policy": "-"}), `configs.tsv:\d+: verified bytes with no canonical policy`},
		// The fixture review's surviving row-check and cross-reference
		// mutations at 254b408, by identifier.
		{"N07a: configured first and reruns not summing", one("membership.tsv", "target", "delta-05", map[string]string{"configured_first": "0"}), `membership.tsv:\d+: configured first and configured reruns do not sum`},
		{"N07b: a membership target of another repository", one("membership.tsv", "target", "alpha-01", map[string]string{"repository": "bravo"}), `membership.tsv:\d+: target is not the repository's`},
		{"N07c: an attempt of another subject", one("attempts.tsv", "attempt", "alpha-01/001", map[string]string{"subject": "bravo-02"}), `attempts.tsv:\d+: attempt is not the subject's`},
		{"N07d: a readable attempt whose identity contradicts it", one("attempts.tsv", "attempt", "alpha-01/001", map[string]string{"identity": "id: elsewhere"}), `attempts.tsv:\d+: readable disagrees with identity`},
		{"N07e: a readable attempt with no session", one("attempts.tsv", "attempt", "alpha-01/001", map[string]string{"session": "-"}), `attempts.tsv:\d+: a readable attempt lacks a value`},
		{"N07f: the §14.5 exception on another repository", one("registration.tsv", "repository", "alpha", map[string]string{"aggregate": "exception (§14.5)"}), `registration.tsv:\d+: the §14.5 exception names cert-manager alone`},
		{"N07j: a target counting another target's attempt", one("targets.tsv", "target", "alpha-01", map[string]string{"attempt": "bravo-02/001"}), `targets.tsv:\d+: target, repository and attempt disagree`},
		{"N07k: a configuration row configured with no bytes verdict", one("configurations.tsv", "target", "delta-05", map[string]string{"bytes_verified": "-"}), `configurations.tsv:\d+: configured, config and bytes_verified disagree`},
		{"N07m: an aggregate attempt of another repository", one("aggregates.tsv", "attempt", "alpha/001", map[string]string{"attempt": "bravo/001"}), `aggregates.tsv:\d+: attempt is not the repository's`},
		{"N07o: a defined ratio with no decimal", one("comparisons.tsv", "target", "alpha-01", map[string]string{"ratio_decimal": "-"}), `comparisons.tsv:\d+: ratio_status, ratio and ratio_decimal disagree`},
		{"N07q: a comparison of another target's attempt", one("comparisons.tsv", "target", "alpha-01", map[string]string{"target_attempt": "bravo-02/001"}), `comparisons.tsv:\d+: target, repository and target_attempt disagree`},
		{"N08a: a repository registered twice", one("registration.tsv", "repository", "bravo", map[string]string{"repository": "alpha"}), `registration.tsv lists alpha twice`},
		{"N08c: a target counted twice", one("targets.tsv", "target", "bravo-03", map[string]string{"target": "alpha-01", "repository": "alpha", "class": "A", "attempt": "alpha-01/001"}), `targets.tsv lists alpha-01 twice`},
		{"N08d: a comparison listed twice", one("comparisons.tsv", "target", "bravo-03", map[string]string{"target": "alpha-01", "repository": "alpha", "target_attempt": "alpha-01/001", "aggregate_attempt": "alpha/001"}),
			`comparisons.tsv alpha-01 is not one row of a runner-admitted target of alpha`},
		// The fixture review's surviving disjuncts at 095b9f8 (NIT 7).
		{"S-N08e2: a configuration row listed twice", one("configurations.tsv", "target", "bravo-02", map[string]string{"target": "alpha-01", "repository": "alpha"}),
			`configurations.tsv alpha-01 is not one row of a counted target of alpha`},
		{"D6: a configuration row of another repository", one("configurations.tsv", "target", "alpha-01", map[string]string{"repository": "bravo"}),
			`configurations.tsv alpha-01 is not one row of a counted target of bravo`},
		// An accepted row the manifest lacks is undetermined (check 2), so
		// the row check now refuses D3's edit before any reference is read;
		// the references' own in-manifest conjunct is implied by it, and a
		// mutation dropping that conjunct is equivalent (repair of 4bb404e).
		{"D3: a counted target outside the manifest", one("membership.tsv", "target", "alpha-01", map[string]string{"in_archived_manifest": "false"}),
			`membership.tsv:\d+: an accepted row the manifest lacks with an admission other than undetermined`},
		{"D4: a configuration row configured otherwise than its target", []tableEdit{
			{"configurations.tsv", "target", "delta-05", map[string]string{"configured": "false", "config": "none", "bytes_verified": "-",
				"declared_rules": "-", "ownership_assertions": "-", "applied_rules": "-", "modules_decided_by_assertion": "-", "unmatched_rules": "-"}}},
			`configurations.tsv delta-05 disagrees with targets.tsv on its configuration`},
		{"N08f: a membership row of an unregistered repository", one("membership.tsv", "target", "alpha-01", map[string]string{"target": "zulu-01", "repository": "zulu", "admitted_attempt": "zulu-01/001", "latest_attempt": "zulu-01/001"}), `membership.tsv row 1 names repository zulu`},
		// Cross-table references.
		{"a target attempt of a subject membership does not list", one("attempts.tsv", "attempt", "alpha-01/001", map[string]string{"subject": "alpha", "attempt": "alpha/001"}), `base-tables/reference: attempts.tsv alpha/001 is a target attempt of alpha`},
		{"an aggregate attempt of an unregistered repository", one("attempts.tsv", "attempt", "alpha/001", map[string]string{"subject": "zulu", "attempt": "zulu/001"}), `aggregate attempt of zulu, which registration.tsv does not list`},
		{"a membership row listed twice", one("membership.tsv", "target", "bravo-02", map[string]string{"row": "1"}), `membership.tsv lists row 1 or target bravo-02 twice`},
		{"a comparison of a target not admitted", one("comparisons.tsv", "target", "alpha-01", map[string]string{"target": "alpha-99", "target_attempt": "alpha-99/001"}), `comparisons.tsv alpha-99 is not one row of a runner-admitted target`},
		{"a target of an unregistered class", one("targets.tsv", "target", "alpha-01", map[string]string{"class": "B"}), `targets.tsv alpha-01 names repository alpha of class B`},
		{"a counted target the runner did not admit", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "evidence_failure", "admission_state": "not_admitted",
			"admitted_attempt": "-", "configured": "-", "accounting": "not admitted: evidence_failure"}), `targets.tsv alpha-01 is not a runner-admitted target`},
		// The admission columns and the accounting agree, row by row: the
		// state against the status, the accounting and the admitted attempt.
		{"an admitted state with another status", one("membership.tsv", "target", "alpha-01", map[string]string{"admission_state": "undetermined"}),
			`membership.tsv:\d+: admission and admission_state disagree`},
		{"an undetermined admission carrying a status", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "final_exclusion", "admission_state": "undetermined",
			"admitted_attempt": "-"}), `membership.tsv:\d+: an undetermined admission carries a status`},
		{"an admitted target accounted not admitted", one("membership.tsv", "target", "alpha-01", map[string]string{"accounting": "not admitted: final_exclusion"}),
			`membership.tsv:\d+: an admitted target accounted as not admitted`},
		{"an admitted target accounted undetermined", one("membership.tsv", "target", "alpha-01", map[string]string{"accounting": "admission undetermined: a status the runner does not write"}),
			`membership.tsv:\d+: an admitted target accounted as not admitted`},
		{"a non-admission accounted under another status", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "final_exclusion", "admission_state": "not_admitted",
			"admitted_attempt": "-", "accounting": "not admitted: execution_failure"}), `membership.tsv:\d+: a target not admitted with another accounting`},
		{"a non-admission accounted as counted", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "final_exclusion", "admission_state": "not_admitted",
			"admitted_attempt": "-"}), `membership.tsv:\d+: a target not admitted with another accounting`},
		{"an undetermined admission accounted as counted", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "-", "admission_state": "undetermined",
			"admitted_attempt": "-"}), `membership.tsv:\d+: an undetermined admission with another accounting`},
		{"a collected row with no admission state", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "-", "admission_state": "-",
			"admitted_attempt": "-", "configured": "-"}), `membership.tsv:\d+: a row in the sample with no admission state`},
		{"an admitted attempt for a target not admitted", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "final_exclusion", "admission_state": "not_admitted",
			"accounting": "not admitted: final_exclusion"}), `membership.tsv:\d+: an admitted attempt for a target not admitted, or of another target`},
		// The sample and readability are the row's structured cells, which
		// the accounting renders (the reviews of 0fd6e59): an accounting is
		// no bypass for a row the cells contradict.
		{"an accounting of unreadable attempts with none", one("membership.tsv", "target", "alpha-01", map[string]string{"accounting": "unreadable: attempt alpha-01/001 (see findings)"}),
			`membership.tsv:\d+: a row is accounted unreadable exactly where it has unreadable attempts`},
		// The one outside accounting the vocabulary admits, on a row in the
		// sample: the row check refuses it (the review of e33b4b5 removed
		// the unreachable MATCH alternatives, which the vocabulary now
		// refuses first).
		{"a row in the sample accounted not collected", one("membership.tsv", "target", "alpha-01", map[string]string{"accounting": "not collected: DROPPED (unbuildable) in the collection record"}),
			`membership.tsv:\d+: a row is accounted not collected exactly where it is outside the sample`},
		{"a row outside the sample accounted otherwise", one("membership.tsv", "target", "alpha-01", map[string]string{"record_disposition": "DROPPED (unbuildable)",
			"in_archived_manifest": "false"}), `membership.tsv:\d+: a row is accounted not collected exactly where it is outside the sample`},
		{"a row outside the sample with an admission state", one("membership.tsv", "target", "alpha-01", map[string]string{"record_disposition": "DROPPED (unbuildable)",
			"in_archived_manifest": "false", "accounting": "not collected: DROPPED (unbuildable) in the collection record"}), `membership.tsv:\d+: a row outside the sample with an admission state`},
		// Differing recognised reasons are accounted as such and no other way
		// (fixture M9).
		{"a non-admission without an agreed status accounted under one", one("membership.tsv", "target", "alpha-01", map[string]string{"admission": "-",
			"admission_state": "not_admitted", "admitted_attempt": "-", "configured": "-", "accounting": "not admitted: final_exclusion"}),
			`membership.tsv:\d+: a target not admitted with another accounting`},
		{"an admitted attempt that is not the latest", one("membership.tsv", "target", "alpha-01", map[string]string{"admitted_attempt": "alpha-01/009"}),
			`membership.tsv:\d+: an admitted attempt that is not the target's latest`},
		{"a configuration use with no admitted attempt", one("membership.tsv", "target", "alpha-01", map[string]string{"admitted_attempt": "-"}),
			`membership.tsv:\d+: a configuration use with no admitted attempt`},
		{"an admitted attempt of another target", one("membership.tsv", "target", "alpha-01", map[string]string{"admitted_attempt": "bravo-02/001"}),
			`membership.tsv:\d+: an admitted attempt for a target not admitted, or of another target`},
		{"a counted target configured otherwise than its admission", one("membership.tsv", "target", "alpha-01", map[string]string{"configured": "true"}), `targets.tsv alpha-01 is configured false; membership.tsv says true`},
		{"a counted attempt the store does not list", one("targets.tsv", "target", "alpha-01", map[string]string{"attempt": "alpha-01/009"}), `targets.tsv alpha-01 counts attempt alpha-01/009`},
		{"a counted target with no configuration row", one("configurations.tsv", "target", "alpha-01", nil), `the counted target alpha-01 has no configurations.tsv row`},
		{"a configuration row of a target not counted", one("configurations.tsv", "target", "alpha-01", map[string]string{"target": "alpha-99"}), `configurations.tsv alpha-99 is not one row of a counted target`},
		{"a configuration row disagreeing with its target", one("configurations.tsv", "target", "delta-07", map[string]string{"config": cfgDelta1}), `configurations.tsv delta-07 disagrees with targets.tsv`},
		{"a configuration naming a user it does not configure", one("configs.tsv", "digest", cfgDelta1, map[string]string{"used_by": "delta-05;delta-06;delta-07"}), `configs.tsv 9e996c9b78a3 lists delta-07 as a user, which is not a runner-admitted target under it`},
		{"a configured target its configuration does not list", one("configs.tsv", "digest", cfgDelta2, map[string]string{"used_by": "-"}), `targets.tsv delta-07 is configured with b6d5d36f5a80`},
		{"an aggregate row of a class A repository marked class C", one("aggregates.tsv", "attempt", "alpha/001", map[string]string{"status": "not_applicable", "attempt": "-", "ownership_complete": "-",
			"roots_retaining_via_local": "-", "external_packages": "-", "direct_roots": "-", "why": "class C: invented"}), `aggregates.tsv alpha is not_applicable for a class A repository`},
		{"an available aggregate attempt the store does not list", one("aggregates.tsv", "attempt", "alpha/001", map[string]string{"attempt": "alpha/009"}), `aggregates.tsv alpha pairs attempt alpha/009`},
		{"an aggregate row listed twice", one("aggregates.tsv", "attempt", "bravo/001", map[string]string{"repository": "alpha", "attempt": "alpha/001"}), `aggregates.tsv alpha under none is not one row`},
		{"a comparison outcome membership does not give", one("comparisons.tsv", "target", "kilo-14", map[string]string{"outcome": "unscored"}), `comparisons.tsv kilo-14 is unscored; membership.tsv says unchanged`},
		{"a membership outcome the comparison does not give", one("membership.tsv", "target", "kilo-14", map[string]string{"comparison_outcome": "changed"}), `comparisons.tsv kilo-14 is unchanged; membership.tsv says changed`},
		{"a counted target not validated", []tableEdit{
			{"comparisons.tsv", "target", "charlie-04", map[string]string{"outcome": "not_validated", "ratio_status": "N/A: target not validated", "target_external": "-"}},
			{"membership.tsv", "target", "charlie-04", map[string]string{"comparison_outcome": "not_validated"}}}, `comparisons.tsv charlie-04 is not_validated, and the target is counted: true`},
		{"a comparison pairing another surface than the target's", one("comparisons.tsv", "target", "alpha-01", map[string]string{"target_external": "4", "ratio": "8/4", "ratio_decimal": "2.0000"}), `comparisons.tsv alpha-01 does not pair targets.tsv's attempt and surface`},
		{"a comparison pairing another surface than the aggregate's", one("comparisons.tsv", "target", "alpha-01", map[string]string{"aggregate_external": "9", "ratio": "9/3", "ratio_decimal": "3.0000"}), `comparisons.tsv alpha-01 does not pair aggregates.tsv's attempt and surface`},
		{"a comparison pairing the aggregate under another configuration", one("comparisons.tsv", "target", "delta-07", map[string]string{"aggregate_attempt": "delta/001"}), `comparisons.tsv delta-07 does not pair aggregates.tsv's attempt and surface`},
		{"a ratio status the paired surfaces do not give", one("comparisons.tsv", "target", "golf-10", map[string]string{"ratio_status": "N/A: aggregate has zero external package surface"}), `comparisons.tsv golf-10 has ratio status`},
		{"a comparison unavailable beside an available aggregate", []tableEdit{
			{"comparisons.tsv", "target", "hotel-11", unscoredCells},
			{"membership.tsv", "target", "hotel-11", map[string]string{"comparison_outcome": "unavailable", "accounting": "not compared: no validated aggregate"}}}, `comparisons.tsv hotel-11 is unavailable; aggregates.tsv has hotel/001 available`},
		{"a paired comparison with no available aggregate", one("aggregates.tsv", "attempt", "hotel/001", map[string]string{"status": "unavailable", "ownership_complete": "-",
			"roots_retaining_via_local": "-", "external_packages": "-", "direct_roots": "-", "why": "the paired attempt hotel/001 fails validation: invented"}), `comparisons.tsv hotel-11 is paired; aggregates.tsv has no available aggregate`},
		{"a class C target under a repository registered class A", one("registration.tsv", "repository", "charlie", map[string]string{"class": "A", "aggregate": ". ./..."}), `targets.tsv charlie-04 names repository charlie of class C`},
		{"a runner-admitted target with no comparison row", one("comparisons.tsv", "target", "kilo-14", nil), `the runner-admitted target kilo-14 has no comparisons.tsv row`},
		{"an outcome on a target not admitted", []tableEdit{
			{"membership.tsv", "target", "kilo-14", map[string]string{"admission": "evidence_failure", "admission_state": "not_admitted", "admitted_attempt": "-", "configured": "-", "accounting": "not admitted: evidence_failure"}},
			{"targets.tsv", "target", "kilo-14", nil}, {"configurations.tsv", "target", "kilo-14", nil}, {"comparisons.tsv", "target", "kilo-14", nil}}, `membership.tsv kilo-14 is not runner-admitted and has comparison outcome unchanged`},
		{"a counted target accounted otherwise", one("membership.tsv", "target", "kilo-14", map[string]string{"accounting": "not compared: no comparison row"}), `membership.tsv kilo-14 is counted and accounted`},
		{"an admitted target neither counted nor accounted so", []tableEdit{
			{"targets.tsv", "target", "kilo-14", nil}, {"configurations.tsv", "target", "kilo-14", nil},
			{"comparisons.tsv", "target", "kilo-14", map[string]string{"outcome": "not_validated", "ratio_status": "N/A: target not validated", "target_external": "-", "aggregate_external": "-",
				"pairs_target": "-", "pairs_aggregate": "-", "only_in_target": "-", "only_in_aggregate": "-", "ratio": "-", "ratio_decimal": "-"}},
			{"membership.tsv", "target", "kilo-14", map[string]string{"comparison_outcome": "not_validated"}}}, `membership.tsv kilo-14 is runner-admitted, not counted, and accounted "compared: one checker run"`},
	}
}

// editTables applies edits to a copy of the tables.
func editTables(t *testing.T, tables []table, edits []tableEdit) []table {
	t.Helper()
	out := make([]table, len(tables))
	for i, tb := range tables {
		out[i] = table{name: tb.name, header: tb.header}
		for _, r := range tb.rows {
			out[i].rows = append(out[i].rows, append([]string(nil), r...))
		}
	}
	for _, e := range edits {
		var tb *table
		for i := range out {
			if out[i].name == e.table {
				tb = &out[i]
			}
		}
		if tb == nil {
			t.Fatalf("no table %s", e.table)
		}
		k := colIndex(t, *tb, e.keyCol)
		var rows [][]string
		found := false
		for _, r := range tb.rows {
			if r[k] != e.key {
				rows = append(rows, r)
				continue
			}
			found = true
			if e.cells == nil {
				continue
			}
			for col, v := range e.cells {
				r[colIndex(t, *tb, col)] = v
			}
			rows = append(rows, r)
		}
		if !found {
			t.Fatalf("%s has no row %s %s", e.table, e.keyCol, e.key)
		}
		tb.rows = rows
	}
	return out
}

func colIndex(t *testing.T, tb table, col string) int {
	t.Helper()
	for i, h := range tb.header {
		if h == col {
			return i
		}
	}
	t.Fatalf("%s has no column %s", tb.name, col)
	return -1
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

// TestConfigurationRulesMatchDepmag asks depmag's own discovery about each of
// these documents: the report accepts the same ones, with the same rules. None
// has a malformed or a repeated pattern, which depmag refuses and configRules
// does not check.
func TestConfigurationRulesMatchDepmag(t *testing.T) {
	const list = `["a.example/x"]`
	for _, c := range []struct {
		body string
		ok   bool
	}{
		{`{}`, true},
		{`{"ownership":{}}`, true},
		{`{"ownership":{"first_party":[],"external":[]}}`, true},
		{" \t\r\n" + `{"ownership":{"external":["a.example/x"],"first_party":["b.example/*","c.example/y"]}}` + "\n", true},
		{`{"ownership":{"extern\u0061l":["a.example/\ud83d\ude00","a.example/\\ud800","a.example/\ufffd"]}}`, true},

		{``, false},
		{`{"ownership":{"first_party":` + list + `}} trailing`, false},
		{`{"ownership":{"first_party":` + list + `}} {}`, false},
		{`{"ownership":{"first_party":` + list + `}}` + "\u00a0", false},
		{"\ufeff{}", false},
		{`{"ownership":{"external":["a.example/` + "\xff" + `"]}}`, false},
		{`{"ownership":{"external":["a.example/\ud800"]}}`, false},
		{`{"ownership":{"external":["a.example/\ude00\ud83d"]}}`, false},
		{`{"ownership":{"External":` + list + `}}`, false},
		{`{"ownerſhip":{"external":` + list + `}}`, false},
		{`{"ownership":{"external":` + list + `,"External":[]}}`, false},
		{`{"ownership":{"external":` + list + `,"extern\u0061l":[]}}`, false},
		{`{"ownership":{"first_party":` + list + `},"ownership":{}}`, false},
		{`{"external":` + list + `}`, false},
		{`{"ownership":{},"comment":"x"}`, false},
		{`null`, false},
		{`[]`, false},
		{`{"ownership":null}`, false},
		{`{"ownership":` + list + `}`, false},
		{`{"ownership":{"first_party":null}}`, false},
		{`{"ownership":{"external":"a.example/x"}}`, false},
		{`{"ownership":{"external":{}}}`, false},
		{`{"ownership":{"external":["a.example/x",null]}}`, false},
		{`{"ownership":{"external":[1]}}`, false},
	} {
		file := filepath.Join(t.TempDir(), "c.json")
		if err := os.WriteFile(file, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		ref, refused := ownership.Discover(ownership.Options{AnalysisRoot: t.TempDir(), Explicit: file})
		if (refused == nil) != c.ok {
			t.Errorf("%q: depmag says %v; want it accepted: %v", c.body, refused, c.ok)
			continue
		}
		rules, err := configRules([]byte(c.body))
		if (err == nil) != c.ok {
			t.Errorf("%q: the report says %v; depmag %v", c.body, err, refused)
			continue
		}
		if !c.ok {
			continue
		}
		want := []Rule{}
		for _, r := range ref.DeclaredRules {
			want = append(want, Rule{r.Class, r.Pattern})
		}
		if jsonOf(rules) != jsonOf(want) {
			t.Errorf("%q: the report reads %v; depmag %v", c.body, rules, want)
		}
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
