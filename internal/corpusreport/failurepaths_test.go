package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// The failure paths the fresh reviews of 095b9f8 reported untested: the
// fixture review's propagation mutants (A01, A02, A03, A04, A05, A06, A07,
// A08, A09, A15, A16, A17, A18, A19, A20, A21, A28 and N03c) and the 63 check
// names that could each be deleted with the suite passing. Each case is an
// adversarial edit of the baseline store, run through the command; what it
// asserts is the generated output read back through the contract: which
// targets are counted and why not, which comparisons keep their verdict,
// which aggregates are available. The baseline itself is the valid control:
// it has no finding, every target counted and every comparison its verdict,
// and each case's effect is asserted absent there first.
//
// One case per path does not prove every branch within a check; this is the
// reviewers' checklist, not a coverage claim.

// fpEffect is a case's expected effect on the generated tables.
type fpEffect struct {
	// targetsOut are targets no longer counted, each with its accounting
	// cause after "not counted: " ("" for any cause).
	targetsOut map[string]string
	// comparisonsOut are counted targets whose comparison loses its
	// verdict, each with the outcome it has instead.
	comparisonsOut map[string]string
	// aggregatesOut are aggregates, "repository config", no longer
	// available, each with a prefix of their why.
	aggregatesOut map[string]string
	// aggregatesGone are aggregates, "repository config", that have no row
	// once no admitted target pairs under that configuration.
	aggregatesGone []string
	// refusal, where set, is the condition the command refuses with, exit 2.
	refusal string
	// also is a further assertion on the tables read back.
	also func(t *testing.T, b *Base)
	// isolated, where set, holds the store to the case's own finding:
	// every other finding is one of these named consequences, so that no
	// other failing check provides the asserted effect.
	isolated []string
}

type fpCase struct {
	id, check, cond string
	edit            func(t *testing.T, f *fixture)
	eff             fpEffect
}

func fpOut(cause string, ids ...string) map[string]string {
	m := map[string]string{}
	for _, id := range ids {
		m[id] = cause
	}
	return m
}

// fpBaseline is what the baseline store generates: the counted targets,
// each comparison's outcome and each aggregate's status.
type fpBaselineState struct {
	counted  map[string]bool
	outcome  map[string]string
	aggState map[string]string
}

func fpState(b *Base) fpBaselineState {
	s := fpBaselineState{counted: map[string]bool{}, outcome: map[string]string{}, aggState: map[string]string{}}
	for _, t := range b.Targets {
		s.counted[t.Target] = true
	}
	for _, c := range b.Comparisons {
		s.outcome[c.Target] = c.Outcome
	}
	for _, a := range b.Aggregates {
		s.aggState[a.Repository+" "+a.Config] = a.Status
	}
	return s
}

func TestReportedFailurePaths(t *testing.T) {
	cmp := "sessions/" + sCompare + "/comparisons.json"
	adm := "sessions/" + sAdmit + "/admission.json"
	tsv := "sessions/" + sAdmit + "/admission.tsv"
	rec := "comparisons/alpha-01/001/comparison.json"
	obs := func(field string, v any) func(t *testing.T, f *fixture) {
		return func(t *testing.T, f *fixture) {
			f.entry(t, adm, "delta-05", func(m map[string]any) { m["observation"].(map[string]any)[field] = v })
		}
	}
	// The valid control.
	code, stderr, out := runCommand(t, newFixture())
	if code != 0 {
		t.Fatalf("the baseline exits %d:\n%s", code, stderr)
	}
	base, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	want := fpState(base)
	for _, id := range []string{"alpha-01", "beta-02", "cert-manager-03", "delta-05", "delta-06"} {
		if !want.counted[id] {
			t.Fatalf("the baseline does not count %s", id)
		}
	}
	if want.outcome["alpha-01"] != "changed" || want.outcome["delta-05"] != "unchanged" || want.outcome["delta-06"] != "unchanged" ||
		want.aggState["alpha "+fxDigest] != "available" || want.aggState["delta none"] != "available" {
		t.Fatalf("the baseline state %+v", want)
	}
	attemptCause := func(id string) string { return "findings on its admitted attempt " + id }
	cfgCause := "findings on configuration " + fxDigest
	allOut := func(cause string) map[string]string {
		return fpOut(cause, "alpha-01", "beta-02", "cert-manager-03", "delta-05", "delta-06")
	}
	cases := []fpCase{
		// Membership and admission.
		{"F2", "accounting-dropped", "attempts", func(t *testing.T, f *fixture) { f.copyDir("attempts/alpha-01/001", "attempts/alpha-04/001") }, fpEffect{}},
		{"F2", "accounting-dropped", "records", func(t *testing.T, f *fixture) { f.copyDir("comparisons/alpha-01/001", "comparisons/alpha-04/001") }, fpEffect{}},
		{"F2", "admission-dup", "duplicate", func(t *testing.T, f *fixture) {
			f.edit(t, adm, func(v any) any {
				l := v.([]any)
				for _, e := range l {
					if e.(map[string]any)["target"] == "alpha-01" {
						return append(l, e)
					}
				}
				return l
			})
			// Two entries select no attempt (admission selection): alpha-01
			// has none, and no admitted target pairs under its
			// configuration.
		}, fpEffect{targetsOut: fpOut("the admitted attempt is not established", "alpha-01"), aggregatesGone: []string{"alpha " + fxDigest}}},
		{"F2", "admission-extra", "unknown", func(t *testing.T, f *fixture) {
			f.edit(t, adm, func(v any) any {
				l := v.([]any)
				var extra map[string]any
				for _, e := range l {
					if e.(map[string]any)["target"] == "delta-06" {
						b, _ := json.Marshal(e)
						_ = json.Unmarshal(b, &extra)
					}
				}
				extra["target"], extra["attempt"] = "zeta-99", "zeta-99/001"
				return append(l, extra)
			})
			f.files[tsv] = append(f.files[tsv], []byte("zeta-99\tzeta-99/001\teligible\tfalse\t\n")...)
		}, fpEffect{}},
		{"F2", "admission-missing", "absent", func(t *testing.T, f *fixture) {
			f.edit(t, adm, func(v any) any {
				var out []any
				for _, e := range v.([]any) {
					if e.(map[string]any)["target"] != "alpha-01" {
						out = append(out, e)
					}
				}
				return out
			})
			var lines []string
			for _, l := range strings.Split(string(f.files[tsv]), "\n") {
				if !strings.HasPrefix(l, "alpha-01\t") {
					lines = append(lines, l)
				}
			}
			f.files[tsv] = []byte(strings.Join(lines, "\n"))
		}, fpEffect{targetsOut: fpOut("-", "alpha-01"), aggregatesGone: []string{"alpha " + fxDigest}, also: func(t *testing.T, b *Base) {
			if a := aggregateUnderOf(b, "alpha", "-"); a == nil || a.Status != "unavailable" || a.Why != "no admitted target names a configuration to pair under" {
				t.Errorf("alpha's aggregate with no admitted target: %+v", a)
			}
			// With no admission record, whether the runner admitted alpha-01
			// is not established: undetermined, not a known rejection.
			if m := memberRow(t, b, "alpha-01"); m.Accounting != "admission undetermined: admission.json has no entry for it" || m.AdmissionState != "undetermined" ||
				comparisonRowOf(b, "alpha-01") != nil {
				t.Errorf("alpha-01 with no admission entry: %q (%s), comparison %v", m.Accounting, m.AdmissionState, comparisonRowOf(b, "alpha-01"))
			}
			// alpha keeps its registration and has no established admitted
			// target: no stratum counts it (semantic S1), and its rate is
			// unavailable with the undetermined target named.
			d := derivedOf(t, b)
			if r := repoNamed(t, d, "alpha"); r.Admitted != 0 || strings.Join(r.Undetermined, ",") != "alpha-01" || r.RateWhy != "unavailable: admission undetermined: alpha-01" {
				t.Errorf("alpha admitted %d, undetermined %v, rate %q", r.Admitted, r.Undetermined, r.RateWhy)
			}
			for _, s := range d.Strata {
				if containsString(s.Members, "alpha") {
					t.Errorf("%s counts alpha, which retains no admitted target", s.Name)
				}
			}
		}}},
		{"F2", "admission-observation", "absent", func(t *testing.T, f *fixture) {
			f.entry(t, adm, "alpha-01", func(m map[string]any) { delete(m, "observation") })
		}, fpEffect{targetsOut: fpOut("no observation", "alpha-01")}},
		{"F2", "attempts-none", "none", func(t *testing.T, f *fixture) { f.remove("attempts/delta-06/") },
			fpEffect{targetsOut: fpOut("the admitted attempt is not established", "delta-06")}},
		{"F2", "manifest-lacks-row", "absent", func(t *testing.T, f *fixture) {
			f.manifests(t, func(m map[string]any) {
				var out []any
				for _, x := range m["targets"].([]any) {
					if x.(map[string]any)["row"].(float64) != 6 {
						out = append(out, x)
					}
				}
				m["targets"] = out
			})
		}, fpEffect{targetsOut: fpOut("-", "delta-06"),
			// The aggregate's first-party set is the union of its targets'
			// registered sets; with delta-06 out of the manifest it no
			// longer matches the document's.
			aggregatesOut: map[string]string{"delta none": "the paired attempt delta/002 fails validation: findings on the aggregate"},
			// The baseline's admission records still name delta-06 eligible,
			// but the admission session runs over the manifest's targets, so
			// they are stray: they establish neither admission nor
			// rejection, and delta-06's admission is undetermined (the
			// reporting direction relayed through the owner's session brief
			// of 2026-10-22). Before that direction these expectations read
			// it as admitted by those records and then not validated.
			also: func(t *testing.T, b *Base) {
				if m := memberRow(t, b, "delta-06"); m.Accounting != "admission undetermined: the manifest lacks it" || comparisonRowOf(b, "delta-06") != nil {
					t.Errorf("delta-06 outside the manifest: %q, comparison %v", m.Accounting, comparisonRowOf(b, "delta-06"))
				}
				if r := repoNamed(t, derivedOf(t, b), "delta"); r.Rate != nil || r.RateWhy != "unavailable: admission undetermined: delta-06" {
					t.Errorf("delta: rate %v %q", r.Rate, r.RateWhy)
				}
			}}},
		{"F2", "manifest-repository", "mismatch", func(t *testing.T, f *fixture) {
			f.collection = strings.Replace(f.collection, "| 1 | alpha |", "| 1 | beta |", 1)
		}, fpEffect{refusal: "manifest-repository/mismatch"}},
		{"F2", "manifest-row-dup", "duplicate", func(t *testing.T, f *fixture) {
			f.manifests(t, func(m map[string]any) {
				ts := m["targets"].([]any)
				dup := map[string]any{}
				for k, v := range ts[len(ts)-1].(map[string]any) {
					dup[k] = v
				}
				dup["pattern"] = "./c"
				m["targets"] = append(ts, dup)
			})
		}, fpEffect{refusal: "manifest-row-dup/duplicate"}},
		{"F2", "manifest-row-unknown", "unknown", func(t *testing.T, f *fixture) {
			var lines []string
			for _, l := range strings.Split(f.collection, "\n") {
				if !strings.HasPrefix(l, "| 6 | delta |") {
					lines = append(lines, l)
				}
			}
			f.collection = strings.Join(lines, "\n")
		}, fpEffect{refusal: "manifest-row-unknown/unknown"}},
		{"F2", "registration-summary", "absent", func(t *testing.T, f *fixture) {
			var lines []string
			for _, l := range strings.Split(f.registration, "\n") {
				if !strings.Contains(l, "`o/delta`") {
					lines = append(lines, l)
				}
			}
			f.registration = strings.Join(lines, "\n")
		}, fpEffect{}},
		{"F2", "registration-summary", "unregistered", func(t *testing.T, f *fixture) {
			f.registration += "| 9 | `o/zeta` | CLI tools | — | landscape (only pool) | `" + fxPinA + "` | no | s |\n"
		}, fpEffect{}},
		{"F2", "repo-no-preflight", "none", func(t *testing.T, f *fixture) {
			f.manifests(t, func(m map[string]any) {
				m["repositories"] = append(m["repositories"].([]any), map[string]any{"name": "zeta", "pin": fxPinA, "class": "A",
					"registration_section": "o/zeta", "context": fxRegisteredContext(nil),
					"aggregate": map[string]any{"workdir": ".", "patterns": []string{"./..."}, "coverage_evidence": map[string]any{}}})
			})
		}, fpEffect{also: func(t *testing.T, b *Base) {
			// zeta is registered with no admitted target: listed, and in no
			// stratum (semantic S1, code review 3).
			d := derivedOf(t, b)
			if r := repoNamed(t, d, "zeta"); r.Admitted != 0 || r.RateWhy != "N/A: no admitted target" {
				t.Errorf("zeta: %+v", r)
			}
			for _, s := range d.Strata {
				if containsString(s.Members, "zeta") || strings.Contains(s.Name, ", -") {
					t.Errorf("stratum %s counts zeta or a part of it: %v", s.Name, s.Members)
				}
			}
		}}},
		// Attempts.
		{"F2", "attempt-doc", "absent", func(t *testing.T, f *fixture) { delete(f.files, "attempts/delta-06/001/stdout") },
			fpEffect{targetsOut: fpOut("the admitted attempt produced no document", "delta-06")}},
		{"A20", "attempt-exit", "exit", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["exit"] = 1 })
			f.files["attempts/delta-06/001/exit"] = []byte("1\n")
		}, fpEffect{targetsOut: fpOut(attemptCause("delta-06/001"), "delta-06")}},
		{"N03c", "attempt-exit", "outcome", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["outcome"] = "no_document" })
		}, fpEffect{targetsOut: fpOut(attemptCause("delta-06/001"), "delta-06")}},
		{"N03c", "attempt-exit", "outcome", func(t *testing.T, f *fixture) {
			f.obj(t, "aggregates/alpha/003/attempt.json", func(m map[string]any) { m["outcome"] = "no_document" })
		}, fpEffect{aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on the attempt"}}},
		{"A21", "attempt-manifest", "digest", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["manifest_sha256"] = strings.Repeat("0", 64) })
		}, fpEffect{targetsOut: fpOut(attemptCause("delta-06/001"), "delta-06")}},
		{"F2", "attempt-tool-bytes", "digest", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["depmag"].(map[string]any)["sha256"] = strings.Repeat("0", 64) })
		}, fpEffect{targetsOut: fpOut(attemptCause("delta-06/001"), "delta-06")}},
		{"F2", "attempt-tool-bytes", "session", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) {
				m["depmag"].(map[string]any)["archived_path"] = fxStore + "/sessions/" + sAgg + "/tools/depmag"
			})
		}, fpEffect{targetsOut: fpOut(attemptCause("delta-06/001"), "delta-06")}},
		{"F2", "attempt-tool-identity", "", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/attempt.json", func(m map[string]any) { m["depmag"].(map[string]any)["vcs_revision"] = strings.Repeat("9", 40) })
		}, fpEffect{targetsOut: fpOut(attemptCause("delta-06/001"), "delta-06")}},
		{"F2", "retention", "unknown-reachable", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-06/001/stdout", func(m map[string]any) {
				m["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)["reachable_packages"] = []string{"zz/9"}
			})
		}, fpEffect{targetsOut: fpOut("retention not classified", "delta-06")}},
		// Aggregates.
		{"F2", "aggregate-classc", "attempts", func(t *testing.T, f *fixture) { f.copyDir("aggregates/alpha/001", "aggregates/beta/001") }, fpEffect{}},
		// The earlier protection that makes an exception for another
		// repository unreachable as a finding (fixture review F7 at
		// 99feb48): the registration table's row check refuses it.
		{"F7-protection", "registration.tsv row check", "", func(t *testing.T, f *fixture) {
			f.manifests(t, func(m map[string]any) {
				for _, r := range m["repositories"].([]any) {
					if rm := r.(map[string]any); rm["name"] == "delta" {
						delete(rm, "aggregate")
						rm["aggregate_exception"] = "invented"
					}
				}
			})
		}, fpEffect{refusal: "the §14.5 exception names cert-manager alone"}},
		{"F7-protection", "registration.tsv row check", "", func(t *testing.T, f *fixture) {
			f.manifests(t, func(m map[string]any) {
				for _, r := range m["repositories"].([]any) {
					if rm := r.(map[string]any); rm["name"] == "delta" {
						delete(rm, "aggregate")
					}
				}
			})
		}, fpEffect{refusal: "class C and the class C aggregate cell disagree"}},
		{"A18", "aggregate-root", "mismatch", func(t *testing.T, f *fixture) {
			f.manifests(t, func(m map[string]any) {
				for _, x := range m["targets"].([]any) {
					if xm := x.(map[string]any); xm["row"].(float64) == 1 {
						xm["gomod"] = []string{"sub/go.mod"}
					}
				}
			})
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"),
			aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on the aggregate"}}},
		{"A19", "aggregate-target", "mismatch", func(t *testing.T, f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["target"] = []string{"./other/..."} })
		}, fpEffect{aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on the aggregate"}}},
		// Dispositions.
		{"F2", "comparison-classc", "outcome", func(t *testing.T, f *fixture) {
			f.entry(t, cmp, "beta-02", func(m map[string]any) { m["outcome"] = "changed" })
		}, fpEffect{}},
		{"F2", "comparison-exception", "outcome", func(t *testing.T, f *fixture) {
			f.entry(t, cmp, "cert-manager-03", func(m map[string]any) { m["outcome"] = "changed" })
		}, fpEffect{}},
		{"F2", "comparison-extra", "unknown", func(t *testing.T, f *fixture) {
			f.edit(t, cmp, func(v any) any {
				return append(v.([]any), map[string]any{"target": "zeta-99", "admission": "eligible",
					"aggregate": map[string]any{"repository": "zeta", "config": "none", "status": "not_applicable"}, "outcome": "not_applicable", "ratio": "not_applicable"})
			})
		}, fpEffect{}},
		{"F2", "comparison-missing", "absent", func(t *testing.T, f *fixture) {
			f.edit(t, cmp, func(v any) any {
				var out []any
				for _, e := range v.([]any) {
					if e.(map[string]any)["target"] != "delta-05" {
						out = append(out, e)
					}
				}
				return out
			})
		}, fpEffect{comparisonsOut: map[string]string{"delta-05": "unauthenticated"}}},
		// Configuration: findings on an archived configuration reach its
		// users, target and aggregate (A15, A17; A02 and A03 below).
		{"A15", "config-trigger", "absent", func(t *testing.T, f *fixture) {
			f.obj(t, "configs/"+fxDigest+"/evidence.json", func(m map[string]any) { m["triggered_by"] = []string{"alpha-01/009"} })
		}, fpEffect{targetsOut: fpOut(cfgCause, "alpha-01"), aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: " + cfgCause}}},
		{"A17", "config-session", "result", func(t *testing.T, f *fixture) {
			f.obj(t, "sessions/"+sConf+"/session-end.json", func(m map[string]any) { m["summary"].(map[string]any)["result"] = strings.Repeat("0", 64) })
		}, fpEffect{targetsOut: fpOut(cfgCause, "alpha-01"), aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: " + cfgCause}}},
		{"A02", "config-record", "evidence-repository", func(t *testing.T, f *fixture) {
			f.obj(t, "configs/"+fxDigest+"/evidence.json", func(m map[string]any) { m["repository"] = "delta" })
		}, fpEffect{targetsOut: fpOut(cfgCause, "alpha-01"), aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: " + cfgCause}}},
		{"A03", "session-runner", "digest", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sConf+"/runner.bin"] = []byte("not the runner")
		}, fpEffect{targetsOut: fpOut(cfgCause, "alpha-01"), aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: " + cfgCause}}},
		{"F2", "config-unconfigured-assertions", "present", obs("ownership_assertions", []string{"example.com/x -> first_party"}),
			fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		// Rule partitions, by membership (code review 1). alpha-01 declares
		// x and y, applies x and leaves y unmatched. Each case raises its
		// own condition alone, the observation mirroring the document where
		// it carries the rules, so that no other finding provides the
		// effect (fixture review F3's confounded cases at 99feb48). The
		// duplicate case keeps the total count of applied and unmatched
		// rules equal to the declared count, so a count check would pass
		// it; the missing case does not, and a count check would catch it.
		{"C1", "rule-applied-undeclared", "undeclared", func(t *testing.T, f *fixture) {
			z := []Rule{{"first_party", "example.com/alpha/x"}, {"first_party", "example.com/alpha/z"}}
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["classification"].(map[string]any)["applied_rules"] = z })
			f.entry(t, adm, "alpha-01", func(m map[string]any) { m["observation"].(map[string]any)["applied_rules"] = z })
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"C1", "rule-unmatched-undeclared", "undeclared", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) {
				m["findings"].(map[string]any)["unmatched_rules"] = []Rule{{"first_party", "example.com/alpha/y"}, {"first_party", "example.com/alpha/z"}}
			})
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"C1", "rule-unmatched-applied", "both", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) {
				m["findings"].(map[string]any)["unmatched_rules"] = []Rule{{"first_party", "example.com/alpha/y"}, {"first_party", "example.com/alpha/x"}}
			})
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"C1", "rule-partition", "duplicate", func(t *testing.T, f *fixture) {
			x := Rule{"first_party", "example.com/alpha/x"}
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) {
				m["classification"].(map[string]any)["applied_rules"] = []Rule{x, x}
				m["findings"].(map[string]any)["unmatched_rules"] = []Rule{}
			})
			f.entry(t, adm, "alpha-01", func(m map[string]any) { m["observation"].(map[string]any)["applied_rules"] = []Rule{x, x} })
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{"rule-partition"}}},
		{"C1", "rule-partition", "missing", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["findings"].(map[string]any)["unmatched_rules"] = []Rule{} })
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"C1", "aggregate-config", "partition-extra-applied", func(t *testing.T, f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) {
				m["classification"].(map[string]any)["applied_rules"] = []Rule{{"external", "example.com/never/declared"}}
			})
		}, fpEffect{aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on the aggregate"}}},
		{"C1", "aggregate-config", "partition-duplicate", func(t *testing.T, f *fixture) {
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) {
				x := Rule{"first_party", "example.com/alpha/x"}
				m["classification"].(map[string]any)["applied_rules"] = []Rule{x, x}
				m["findings"].(map[string]any)["unmatched_rules"] = []Rule{}
			})
		}, fpEffect{aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on the aggregate"}}},
		{"C1", "aggregate-config", "partition-extra-applied", func(t *testing.T, f *fixture) {
			f.obj(t, "aggregates/delta/002/stdout", func(m map[string]any) {
				m["classification"].(map[string]any)["applied_rules"] = []Rule{{"first_party", "example.com/delta/a"}}
			})
		}, fpEffect{aggregatesOut: map[string]string{"delta none": "the paired attempt delta/002 fails validation: findings on the aggregate"}}},
		// The runner's observation against the document, each field
		// (check 5); a finding takes out the target's surface, and its
		// validated configuration use stays (semantic S2).
		{"F2", "observation-target", "mismatch", obs("target", []string{"./b"}), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-ownership", "mismatch", obs("ownership_complete", false), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-external-modules", "mismatch", obs("external_modules", 7), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-direct-roots", "mismatch", obs("direct_roots", 9), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-configured", "mismatch", func(t *testing.T, f *fixture) {
			// The observation and admission.tsv agree with each other, so
			// only the observation against the document differs.
			obs("configured", true)(t, f)
			f.files[tsv] = []byte(strings.Replace(string(f.files[tsv]), "delta-05\tdelta-05/001\teligible\tfalse\t", "delta-05\tdelta-05/001\teligible\ttrue\t", 1))
		}, fpEffect{targetsOut: fpOut("findings on the target", "delta-05"), isolated: []string{},
			also: func(t *testing.T, b *Base) {
				if m := memberRow(t, b, "delta-05"); m.Configured != "false" {
					t.Errorf("delta-05's configured is %q; its validated use is unconfigured whatever the observation says", m.Configured)
				}
			}}},
		{"F2", "observation-declared", "mismatch", obs("declared_rules", []Rule{{"first_party", "example.com/x"}}), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-applied", "mismatch", obs("applied_rules", []Rule{{"first_party", "example.com/x"}}), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-asserted", "mismatch", obs("modules_decided_by_assertion", []any{map[string]any{"module": "example.com/x", "class": "first-party",
			"decided_by": "assertion", "rules": []Rule{{"first_party", "example.com/x"}}, "replace": map[string]any{"rel_dir": "x", "path_withheld": false}}}),
			fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-local", "mismatch", obs("roots_retaining_via_local", []string{"C"}), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-repository", "mismatch", obs("repository", "alpha"), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-section", "mismatch", obs("registration_section", "o/alpha"), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-configuration", "presence", obs("configuration", map[string]any{"sources": []any{map[string]any{"kind": "explicit"}},
			"digest": fxDigestE, "verified_from": "archived bytes configs/" + fxDigestE}), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-kind", "mismatch", obs("repository_kind", "A"), fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		{"F2", "observation-context", "mismatch", func(t *testing.T, f *fixture) {
			f.entry(t, adm, "delta-05", func(m map[string]any) {
				m["observation"].(map[string]any)["effective_context"].(map[string]any)["goos"] = "windows"
			})
		}, fpEffect{targetsOut: fpOut("findings on the target", "delta-05")}},
		// Checker runs: each a finding on alpha-01's comparison alone; its
		// surface stays counted (code review C6, fixture review 2).
		{"F2", "run-aggregate-input", "path", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["argv"].([]any)[2] = fxStore + "/aggregates/alpha/001/stdout" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-aggregate-input", "recorded", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["aggregate_attempt"] = "alpha/001" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-argv", "length", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["argv"] = m["argv"].([]any)[:2] })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-failure", "exit", func(t *testing.T, f *fixture) {
			out := "checker_failure: exit 5 scopecheck: internal error"
			f.files["comparisons/alpha-01/001/exit"] = []byte("4\n")
			f.obj(t, rec, func(m map[string]any) { m["outcome"] = out })
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = out, 4 })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-inputs-parse", "target", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["argv"].([]any)[1] = fxStore + "/attempts/alpha-01/001/attempt.json" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-json", "parse", func(t *testing.T, f *fixture) { f.files[rec] = []byte("{") },
			fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-last-line", "mismatch", func(t *testing.T, f *fixture) {
			out := strings.TrimSuffix(string(f.files["comparisons/alpha-01/001/stdout"]), "verdict\tchanged\n") + "verdict\tunchanged\n"
			f.files["comparisons/alpha-01/001/stdout"] = []byte(out)
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-outcome-record", "mismatch", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["outcome"] = "unchanged" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-refusal", "stdout", func(t *testing.T, f *fixture) {
			out := "refused: scopecheck: refused"
			f.files["comparisons/alpha-01/001/exit"] = []byte("2\n")
			f.files["comparisons/alpha-01/001/stderr"] = []byte("scopecheck: refused\n")
			f.obj(t, rec, func(m map[string]any) { m["outcome"] = out })
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = out, 2 })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-target-input", "recorded", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["target_attempt"] = "alpha-01/009" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-tool-bytes", "mismatch", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sCompare+"/tools/scopecheck"] = []byte("another checker")
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated", "delta-05": "unauthenticated", "delta-06": "unauthenticated"}}},
		{"F2", "run-tool-identity", "", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["scopecheck"].(map[string]any)["vcs_revision"] = strings.Repeat("9", 40) })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-tool-path", "mismatch", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["argv"].([]any)[0] = fxStore + "/sessions/" + sCollect + "/tools/depmag" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-tool-record", "mismatch", func(t *testing.T, f *fixture) {
			f.obj(t, rec, func(m map[string]any) { m["scopecheck"].(map[string]any)["goos"] = "linux" })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"F2", "run-warnings", "mismatch", func(t *testing.T, f *fixture) {
			f.entry(t, cmp, "alpha-01", func(m map[string]any) { m["scopecheck_warnings"] = []string{"scopecheck: warning: invented"} })
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated"}}},
		{"NIT7", "run-record", "missing", func(t *testing.T, f *fixture) { f.remove("comparisons/delta-05/") },
			fpEffect{comparisonsOut: map[string]string{"delta-05": "unauthenticated"}}},
		// Sessions and the scope paths of the fixture review's finding 1.
		{"F2", "session-stage", "name", func(t *testing.T, f *fixture) {
			f.obj(t, "sessions/"+sCollect2+"/session.json", func(m map[string]any) { m["stage"] = "aggregate" })
		}, fpEffect{targetsOut: fpOut("findings on session "+sCollect2, "cert-manager-03")}},
		{"A01", "session-runner", "digest", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sAgg+"/runner.bin"] = []byte("not the runner")
		}, fpEffect{aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on session " + sAgg,
			"delta none": "the paired attempt delta/002 fails validation: findings on session " + sAgg}}},
		{"A06", "admission-tsv", "coverage", func(t *testing.T, f *fixture) {
			var lines []string
			for _, l := range strings.Split(string(f.files[tsv]), "\n") {
				if !strings.HasPrefix(l, "beta-02\t") {
					lines = append(lines, l)
				}
			}
			f.files[tsv] = []byte(strings.Join(lines, "\n"))
			// The finding is on the admission, and beta-02, with no row,
			// has no selection: its class C aggregate row is then under no
			// configuration.
		}, fpEffect{targetsOut: func() map[string]string {
			m := allOut("findings on the admission")
			m["beta-02"] = "the admitted attempt is not established"
			return m
		}(), aggregatesGone: []string{"beta none"}}},
		{"A08", "session-runner", "digest", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sAdmit+"/runner.bin"] = []byte("not the runner")
		}, fpEffect{targetsOut: allOut("findings on the admission")}},
		{"A09", "session-named", "compare-count", func(t *testing.T, f *fixture) {
			f.copyDir("sessions/"+sCompare, "sessions/20260101T000310Z-compare-12")
		}, fpEffect{comparisonsOut: map[string]string{"alpha-01": "unauthenticated", "delta-05": "unauthenticated", "delta-06": "unauthenticated"},
			// The label names the session's finding (code review NIT 9).
			also: func(t *testing.T, b *Base) {
				if c := comparisonRowOf(b, "alpha-01"); c == nil || c.Authenticated != "no: session-named/compare-count" {
					t.Errorf("A09: alpha-01's label %+v", c)
				}
			}}},
		// The eleven scope rules fixture review F3 at 99feb48 found
		// untested, each an isolated store with that check's finding alone,
		// and the aggregate exit condition.
		{"F3", "attempt-previous", "mismatch", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/cert-manager-03/002/attempt.json", func(m map[string]any) { m["previous_attempts"] = []string{} })
		}, fpEffect{targetsOut: fpOut(attemptCause("cert-manager-03/002"), "cert-manager-03"), isolated: []string{}}},
		{"F3", "config-digest-check", "not-ok", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["config_digest_check"] = "fail: digest differs" })
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"F3", "config-presence", "discovered", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) {
				m["discovered_configuration"] = []any{map[string]any{"locator": "repo", "repo_path": "depmag.json", "sha256": strings.Repeat("a", 64), "mode": "auto"}}
			})
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"F3", "config-bytes", "document-digest", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["config"].(map[string]any)["digest"] = strings.Repeat("e", 64) })
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"F3", "config-assertions", "mismatch", func(t *testing.T, f *fixture) {
			f.entry(t, adm, "alpha-01", func(m map[string]any) {
				m["observation"].(map[string]any)["ownership_assertions"] = []string{"example.com/alpha/x -> first_party"}
			})
		}, fpEffect{targetsOut: fpOut("findings on the target", "alpha-01"), isolated: []string{}}},
		{"F3", "admission-latest", "earlier", func(t *testing.T, f *fixture) {
			f.entry(t, adm, "cert-manager-03", func(m map[string]any) { m["earlier_attempts"] = []string{} })
		}, fpEffect{targetsOut: fpOut("the admitted attempt is not established", "cert-manager-03"), aggregatesGone: []string{"cert-manager " + fxDigestC}, isolated: []string{}}},
		{"F3", "session-manifest", "", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sCollect2+"/manifest.json"] = append(append([]byte(nil), f.files["sessions/"+sCollect2+"/manifest.json"]...), ' ')
		}, fpEffect{targetsOut: fpOut("findings on session "+sCollect2, "cert-manager-03"), isolated: []string{}}},
		{"F3", "session-tools", "", func(t *testing.T, f *fixture) {
			f.obj(t, "sessions/"+sCollect2+"/tools/depmag.identity.json", func(m map[string]any) { m["vcs_modified"] = "true" })
		}, fpEffect{targetsOut: fpOut("findings on session "+sCollect2, "cert-manager-03"), isolated: []string{}}},
		{"F3", "attempt-exit", "exit", func(t *testing.T, f *fixture) {
			f.obj(t, "aggregates/alpha/003/attempt.json", func(m map[string]any) { m["exit"] = 1 })
			f.files["aggregates/alpha/003/exit"] = []byte("1\n")
		}, fpEffect{aggregatesOut: map[string]string{"alpha " + fxDigest: "the paired attempt alpha/003 fails validation: findings on the attempt"}, isolated: []string{}}},
	}
	for _, c := range cases {
		name := c.id + " " + c.check + "/" + c.cond
		f := newFixture()
		c.edit(t, f)
		code, stderr, out := runCommand(t, f)
		fpAssert(t, name, c, want, code, stderr, out)
	}
}

// fpAssert holds one case's generated output to its effect.
func fpAssert(t *testing.T, name string, c fpCase, want fpBaselineState, code int, stderr, out string) {
	t.Helper()
	if c.eff.refusal != "" {
		if code != 2 || !strings.Contains(stderr, c.eff.refusal) {
			t.Errorf("%s: exit %d, want a refusal naming %q:\n%s", name, code, c.eff.refusal, stderr)
		}
		return
	}
	if code != 1 {
		t.Errorf("%s: exit %d, want 1 with findings:\n%s", name, code, stderr)
		return
	}
	b, err := readBase(out)
	if err != nil {
		t.Errorf("%s: the written tables do not read back: %v", name, err)
		return
	}
	if !hasFinding(b, c.check, c.cond, "") {
		t.Errorf("%s: no %s/%s finding:\n%s", name, c.check, c.cond, findingsOf(b))
	}
	got := fpState(b)
	for id := range want.counted {
		cause, out := c.eff.targetsOut[id]
		switch {
		case out && got.counted[id]:
			t.Errorf("%s: %s is still counted", name, id)
		case out && cause != "" && cause != "-" && memberRow(t, b, id).Accounting != "not counted: "+cause:
			t.Errorf("%s: %s accounted %q, want %q", name, id, memberRow(t, b, id).Accounting, "not counted: "+cause)
		case !out && !got.counted[id]:
			t.Errorf("%s: %s, independent of the edit, is not counted: %q", name, id, memberRow(t, b, id).Accounting)
		}
		if out && cause != "-" && got.outcome[id] != "not_validated" {
			t.Errorf("%s: %s's comparison is %q, want not_validated", name, id, got.outcome[id])
		}
		if out {
			continue
		}
		wantOutcome := want.outcome[id]
		if o, ok := c.eff.comparisonsOut[id]; ok {
			wantOutcome = o
		}
		for key, why := range c.eff.aggregatesOut {
			if a := aggregateUnderOf(b, strings.SplitN(key, " ", 2)[0], strings.SplitN(key, " ", 2)[1]); a == nil || a.Status != "unavailable" || !strings.HasPrefix(a.Why, why) {
				t.Errorf("%s: aggregate %s is %+v, want unavailable, %q", name, key, a, why)
			}
			if tr := targetRowOf(b, id); tr != nil && tr.Repository+" "+tr.Config == key {
				wantOutcome = "unavailable"
			}
		}
		if got.outcome[id] != wantOutcome {
			t.Errorf("%s: %s's comparison is %q, want %q", name, id, got.outcome[id], wantOutcome)
		}
	}
	for key, status := range want.aggState {
		if containsString(c.eff.aggregatesGone, key) {
			if _, still := got.aggState[key]; still {
				t.Errorf("%s: aggregate %s still has a row", name, key)
			}
			continue
		}
		if _, out := c.eff.aggregatesOut[key]; !out && got.aggState[key] != status {
			t.Errorf("%s: aggregate %s is %s, independent of the edit; the baseline's %s", name, key, got.aggState[key], status)
		}
	}
	if c.eff.isolated != nil {
		allowed := map[string]bool{c.check: true, "comparison-no-aggregate": true}
		for _, x := range c.eff.isolated {
			allowed[x] = true
		}
		for _, fd := range b.Findings {
			if !allowed[fd.Check] {
				t.Errorf("%s: a finding beyond the case's own, which could provide its effect: %+v", name, fd)
			}
		}
	}
	if c.eff.also != nil {
		c.eff.also(t, b)
	}
}

// TestPartitionByMembership (code review 1 at 095b9f8): the applied and
// unmatched rules are compared with the declared ones by rule identity and
// multiplicity. Every adversarial case keeps the total count equal to the
// declared count, so a cardinality check alone passes each of them.
func TestPartitionByMembership(t *testing.T) {
	x, y, z := Rule{"first_party", "m/x"}, Rule{"first_party", "m/y"}, Rule{"external", "m/z"}
	conds := func(ps []partitionProblem) string {
		var out []string
		for _, p := range ps {
			out = append(out, p.cond+" "+p.rule.Pattern)
		}
		return strings.Join(out, ", ")
	}
	for _, c := range []struct {
		name                         string
		declared, applied, unmatched []Rule
		want                         string
	}{
		{"an exact partition", []Rule{x, y}, []Rule{x}, []Rule{y}, ""},
		{"all applied", []Rule{x, y}, []Rule{x, y}, nil, ""},
		{"nothing declared, nothing applied", nil, nil, nil, ""},
		{"a duplicate in place of a missing rule", []Rule{x, y}, []Rule{x, x}, nil, "duplicate m/x, missing m/y"},
		{"an undeclared rule in place of a declared one", []Rule{x, y}, []Rule{x}, []Rule{z}, "missing m/y, extra-unmatched m/z"},
		{"one rule in both parts", []Rule{x, y}, []Rule{x}, []Rule{x}, "overlap m/x, missing m/y"},
		{"an undeclared applied rule", []Rule{x}, []Rule{z}, nil, "missing m/x, extra-applied m/z"},
		{"a rule declared twice", []Rule{x, x}, []Rule{x}, []Rule{y}, "duplicate-declared m/x, extra-unmatched m/y"},
		{"the same pattern under another class", []Rule{x}, []Rule{{"external", "m/x"}}, nil, "extra-applied m/x, missing m/x"},
	} {
		if got := conds(partitionProblems(c.declared, c.applied, c.unmatched)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// A module decided by two rules is a module's own list, not a part of
	// the partition: both rules applied once each is a partition.
	if got := partitionProblems([]Rule{x, y}, []Rule{x, y}, nil); len(got) != 0 {
		t.Errorf("two applied rules deciding one module: %v", got)
	}
	// The evidence file's assertions against the declared rules, by
	// membership: the same count with another rule is a finding, and the
	// configuration's users are out (A02's path).
	f := newFixture()
	f.obj(t, "configs/"+fxDigest+"/evidence.json", func(m map[string]any) {
		as := m["assertions"].([]any)
		as[1].(map[string]any)["pattern"] = "example.com/alpha/other"
	})
	b := f.build(t)
	if !hasFinding(b, "config-record", "evidence-assertions", fxDigest) || targetRowOf(b, "alpha-01") != nil {
		t.Errorf("an evidence file supporting another rule, same count: counted %t\n%s", targetRowOf(b, "alpha-01") != nil, findingsOf(b))
	}
	if missing, extra := multisetDiff([]Rule{x, y, y}, []Rule{y, x, z}); len(missing) != 1 || missing[0] != y || len(extra) != 1 || extra[0] != z {
		t.Errorf("multisetDiff: missing %v, extra %v", missing, extra)
	}
}

// TestAdmissionCoverageNamesTargets: admission.tsv's coverage is checked by
// name, every admission.json entry with a row.
func TestAdmissionCoverageNamesTargets(t *testing.T) {
	f := newFixture()
	tsv := "sessions/" + sAdmit + "/admission.tsv"
	var lines []string
	for _, l := range strings.Split(string(f.files[tsv]), "\n") {
		if !strings.HasPrefix(l, "delta-06\t") {
			lines = append(lines, l)
		}
	}
	f.files[tsv] = []byte(strings.Join(lines, "\n"))
	b := f.build(t)
	for _, fd := range b.Findings {
		if fd.Check == "admission-tsv" && fd.Condition == "coverage" && !strings.Contains(fd.Detail, "delta-06") {
			t.Errorf("the coverage finding does not name delta-06: %q", fd.Detail)
		}
	}
	if !hasFinding(b, "admission-tsv", "coverage", sAdmit) {
		t.Errorf("no coverage finding:\n%s", findingsOf(b))
	}
}

// TestArchiveWideFindingTakesOutEverything (fixture review A04, A05, A28 at
// 095b9f8): the sessions name a store whose base is not the archive's top
// directory, an archive-wide finding. Every target's surface and every
// aggregate is out, each saying so; the control is the baseline.
func TestArchiveWideFindingTakesOutEverything(t *testing.T) {
	f := newFixture()
	rename := map[string]string{}
	for name := range f.files {
		rename[name] = "other/" + name
	}
	code, stderr, out := runRaw(t, tarballWithNames(t, f, rename))
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(b, "session-store-name", "name", "store") {
		t.Fatalf("no session-store-name finding:\n%s", findingsOf(b))
	}
	if len(b.Targets) != 0 {
		t.Errorf("%d targets counted under an archive-wide finding", len(b.Targets))
	}
	for _, id := range []string{"alpha-01", "beta-02", "cert-manager-03", "delta-05", "delta-06"} {
		if m := memberRow(t, b, id); m.Accounting != "not counted: archive-wide findings" {
			t.Errorf("%s accounted %q", id, m.Accounting)
		}
	}
	for _, key := range [][2]string{{"alpha", fxDigest}, {"delta", "none"}} {
		a := aggregateUnderOf(b, key[0], key[1])
		if a == nil || a.Status != "unavailable" || !strings.HasSuffix(a.Why, "fails validation: archive-wide findings") {
			t.Errorf("aggregate %v: %+v", key, a)
		}
	}
}

// TestConfigurationParseReachesItsAggregate (fixture review A16 at
// 095b9f8): a configuration whose bytes hash to their digest and do not
// parse as a configuration is a finding on that configuration, and every
// input that mounted it is out, here an aggregate whose own checks pass;
// the repository's other aggregate, under no configuration, is unaffected.
func TestConfigurationParseReachesItsAggregate(t *testing.T) {
	bad := `{"ownership":{"first_party":["example.com/delta/z"]},"extra":true}`
	badDigest := sha256Hex([]byte(bad))
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	s := fxBaselineSpec()
	d5 := s.target("delta-05")
	d5.config = badDigest
	d5.doc = fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, badDigest, fxRoot("C", "c/1"))
	d5.doc["config"].(map[string]any)["declared_rules"] = []Rule{}
	for _, a := range s.aggregates {
		if a.repo == "delta" && a.n == 3 {
			a.config = badDigest
			a.doc = fxDoc([]string{"./a/...", "./b/..."}, ws, ws, badDigest, fxRoot("C", "c/1"))
			a.doc["config"].(map[string]any)["declared_rules"] = []Rule{}
		}
	}
	s.configs = []fxArchivedConfig{{fxDigest, "alpha", sConf, "alpha-01/001"}, {badDigest, "delta", sConfE, "delta/003"},
		{fxDigestZ, "alpha", sConfZ, "alpha/002"}, {fxDigestC, "cert-manager", sConfC, "cert-manager-03/001"}}
	f := s.render()
	f.files["configs/"+badDigest+"/config.json"] = []byte(bad)
	f.obj(t, "sessions/"+sConfE+"/session-end.json", func(m map[string]any) { m["summary"].(map[string]any)["result"] = badDigest })
	code, stderr, out := runCommand(t, f)
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(b, "config-parse", "parse", badDigest) {
		t.Fatalf("no config-parse finding:\n%s", findingsOf(b))
	}
	for _, fd := range b.Findings {
		if fd.Kind == "aggregate" || strings.HasPrefix(fd.Subject, "aggregates/delta/003") {
			t.Errorf("the aggregate has a finding of its own, so the configuration's scope is not what takes it out: %+v", fd)
		}
	}
	if a := aggregateUnderOf(b, "delta", badDigest); a == nil || a.Status != "unavailable" || a.Why != "the paired attempt delta/003 fails validation: findings on configuration "+badDigest {
		t.Errorf("delta's aggregate under the unparsable configuration: %+v", a)
	}
	if a := aggregateUnderOf(b, "delta", "none"); a == nil || a.Status != "available" {
		t.Errorf("delta's aggregate under none: %+v", a)
	}
	if c := comparisonRowOf(b, "delta-06"); c == nil || c.Outcome != "unchanged" {
		t.Errorf("delta-06's comparison %+v", c)
	}
	if targetRowOf(b, "delta-05") != nil || targetRowOf(b, "delta-06") == nil {
		t.Errorf("delta-05 counted %t, delta-06 counted %t", targetRowOf(b, "delta-05") != nil, targetRowOf(b, "delta-06") != nil)
	}
}

// TestManifestIncludesDroppedRow (fixture review F3 at 99feb48): the
// manifest includes row 4, which the collection record disposes DROPPED,
// and the runner admitted its target. The target is runner-admitted and
// accounted, and not counted, because manifest-includes-dropped is the
// target's finding; everything else is as in the baseline. The control is
// the same store with the record saying MATCH.
func TestManifestIncludesDroppedRow(t *testing.T) {
	store := func(dropped bool) *fixture {
		s := fxBaselineSpec()
		a4 := s.target("alpha-04")
		a4.dropped, a4.firstParty, a4.gomod, a4.config, a4.verdict = false, []string{"example.com/alpha"}, []string{"go.mod"}, "none", "changed"
		a4.doc = fxDoc([]string{"./cmd/win"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
		f := s.render()
		if dropped {
			f.collection = strings.Replace(f.collection, "| MATCH | `4` |", "| DROPPED (unbuildable) | `4` |", 1)
		}
		return f
	}
	code, stderr, out := runCommand(t, store(false))
	b, err := readBase(out)
	if code != 0 || err != nil || targetRowOf(b, "alpha-04") == nil {
		t.Fatalf("the control exits %d (%v), alpha-04 counted %t:\n%s", code, err, b != nil && targetRowOf(b, "alpha-04") != nil, stderr)
	}
	code, stderr, out = runCommand(t, store(true))
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	if b, err = readBase(out); err != nil {
		t.Fatal(err)
	}
	if !hasFinding(b, "manifest-includes-dropped", "included", "alpha-04") {
		t.Fatalf("no manifest-includes-dropped finding:\n%s", findingsOf(b))
	}
	for _, fd := range b.Findings {
		// accounting-dropped reports the dropped row's attempts and records
		// and takes nothing out.
		if fd.Check != "manifest-includes-dropped" && fd.Check != "accounting-dropped" {
			t.Errorf("a finding beyond the case's own: %+v", fd)
		}
	}
	m := memberRow(t, b, "alpha-04")
	if targetRowOf(b, "alpha-04") != nil || m.Disposition != "DROPPED (unbuildable)" || m.Admission != "eligible" || m.Accounting != "not counted: findings on the target" {
		t.Errorf("alpha-04: counted %t, %+v", targetRowOf(b, "alpha-04") != nil, m)
	}
	if c := comparisonRowOf(b, "alpha-04"); c == nil || c.Outcome != "not_validated" {
		t.Errorf("alpha-04's comparison %+v", c)
	}
	if targetRowOf(b, "alpha-01") == nil {
		t.Error("alpha-01, independent of the row, is not counted")
	}
}
