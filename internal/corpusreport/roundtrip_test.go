package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCommandRoundTrip: the command generates the tables and the record
// from a store, -check reads them back through the complete contract and
// regenerates the derived tables and every block from them alone, and
// -check with the archive regenerates the base tables too; all three
// agree byte for byte. A clean baseline, the hand-worked store, and stores
// whose findings leave targets, aggregates and comparisons out each make
// the trip. Schema validity alone does not establish the arithmetic or the
// populations; the hand-worked and propagation tests do, independently.
func TestCommandRoundTrip(t *testing.T) {
	template, err := os.ReadFile(resultsDoc)
	if err != nil {
		t.Fatal(err)
	}
	stores := []struct {
		name string
		f    func() *fixture
		exit int
	}{
		{"the clean baseline", newFixture, 0},
		{"the hand-worked store", func() *fixture { return hwSpec().render() }, 0},
		{"an unreadable admitted attempt", func() *fixture {
			f := newFixture()
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["id"] = "alpha-01/009" })
			return f
		}, 1},
		{"an aggregate failing under one configuration", func() *fixture {
			f := newFixture()
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) { m["effective_context"].(map[string]any)["goos"] = "windows" })
			return f
		}, 1},
		{"a configuration finding", func() *fixture {
			f := newFixture()
			f.obj(t, "configs/"+fxDigestC+"/evidence.json", func(m map[string]any) { m["repository"] = "alpha" })
			return f
		}, 1},
		{"a second checker record", func() *fixture {
			f := newFixture()
			f.copyDir("comparisons/delta-05/001", "comparisons/delta-05/002")
			return f
		}, 1},
		// The repaired cases of 095b9f8's reviews.
		{"a registered repository with no admitted target beside unavailable and N/A rates", func() *fixture {
			f := msSpec().render()
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "foxy-08", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
			return f
		}, 1},
		{"an invalid observation beside an established configuration use", func() *fixture {
			ws := []string{"example.com/delta/a", "example.com/delta/b"}
			s := fxBaselineSpec()
			d5 := s.target("delta-05")
			d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
			f := s.render()
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "delta-05", func(m map[string]any) {
				o := m["observation"].(map[string]any)
				o["configured"], o["configuration"], o["ownership_assertions"] = false, nil, []string{}
			})
			return f
		}, 1},
		{"a rule partition broken at an unchanged count", func() *fixture {
			f := newFixture()
			f.obj(t, "aggregates/alpha/003/stdout", func(m map[string]any) {
				x := Rule{"first_party", "example.com/alpha/x"}
				m["classification"].(map[string]any)["applied_rules"] = []Rule{x, x}
				m["findings"].(map[string]any)["unmatched_rules"] = []Rule{}
			})
			return f
		}, 1},
		{"an authenticated warning beside a registration violation", func() *fixture {
			_, f, warning := warnedSpec()
			f.files["comparisons/alpha-01/001/stderr"] = []byte(warningPrefix + warning + "\n")
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["scopecheck_warnings"] = []string{warningPrefix + warning} })
			return f
		}, 1},
		// The repaired cases of 99feb48's reviews.
		{"an early exit beside a mount the document does not report", func() *fixture {
			s := fxBaselineSpec()
			doc := fxDoc([]string{"./cmd/g"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
			incomplete(doc)
			s.targets = append(s.targets, &fxTarget{id: "alpha-07", repo: "alpha", workdir: ".", pattern: "./cmd/g", row: 7,
				firstParty: []string{"example.com/alpha"}, gomod: []string{"go.mod"}, config: fxDigest, verdict: "changed", doc: doc})
			return s.render()
		}, 1},
		{"a mixed repository alone in its class", func() *fixture {
			ws := []string{"example.com/delta/a", "example.com/delta/b"}
			s := fxBaselineSpec()
			d5 := s.target("delta-05")
			d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
			return s.render()
		}, 0},
		{"the hand-worked store's band disagreements", func() *fixture { return hwSpec().render() }, 0},
		// The repaired cases of 2b52978's reviews.
		{"duplicate admission entries", func() *fixture {
			f := semanticN1Spec().render()
			withDuplicate(t, f, "delta-05", true, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "delta-05/001", []string{} })
			return f
		}, 1},
		{"duplicate admission entries of different statuses, one eligible", func() *fixture {
			f := semanticN1Spec().render()
			withDuplicate(t, f, "delta-05", false, func(m map[string]any) { m["status"] = "final_exclusion" })
			return f
		}, 1},
		{"an unconfigured class D target with no observation", func() *fixture {
			s := fxBaselineSpec()
			cm := s.target("cert-manager-03")
			cm.config = "none"
			cm.doc = fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, "none", fxRoot("C", "c/1"))
			f := s.render()
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) { delete(m, "observation") })
			return f
		}, 1},
		{"an authenticated checker failure at a verdict exit", func() *fixture {
			f := newFixture()
			out := "checker_failure: exit 1 "
			f.files["comparisons/alpha-01/001/stdout"] = []byte("truncated\n")
			f.obj(t, "comparisons/alpha-01/001/comparison.json", func(m map[string]any) { m["outcome"] = out })
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"] = out })
			return f
		}, 0},
		{"a verified warning on a run failing another check", func() *fixture {
			_, f, warning := warnedSpec()
			f.files["comparisons/alpha-01/001/stderr"] = []byte(warningPrefix + warning + "\n")
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) {
				m["scopecheck_warnings"], m["scopecheck_exit"] = []string{warningPrefix + warning}, 0
			})
			return f
		}, 1},
		{"a mixed repository with a target of unknown use", func() *fixture {
			ws := []string{"example.com/delta/a", "example.com/delta/b"}
			s := fxBaselineSpec()
			d5 := s.target("delta-05")
			d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
			s.targets = append(s.targets, &fxTarget{id: "delta-07", repo: "delta", workdir: ".", pattern: "./a/x", row: 7,
				firstParty: []string{"example.com/delta/a"}, gomod: []string{"a/go.mod"}, config: "none", verdict: "unchanged",
				doc: fxDoc([]string{"./a/x"}, []string{"example.com/delta/a"}, ws, "none", fxRoot("C", "c/1"))})
			f := s.render()
			f.obj(t, "attempts/delta-07/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
			return f
		}, 1},
		// The repaired cases of 81ccf7c's reviews.
		{"the literal status ambiguous on one entry", func() *fixture {
			f := newFixture()
			statusEdit("delta-05", "ambiguous", "ambiguous")(t, f, false)
			return f
		}, 1},
		{"admission.json and admission.tsv disagreeing on eligibility", func() *fixture {
			f := newFixture()
			statusEdit("delta-05", "eligible", "final_exclusion")(t, f, false)
			return f
		}, 1},
		{"an identical repeated admission.tsv row", func() *fixture {
			f := newFixture()
			tsvRows("alpha-01", func(r []string) [][]string { return [][]string{r, r} })(t, f, false)
			return f
		}, 1},
		{"a repository whose only target's admission is undetermined", func() *fixture {
			f := msSpec().render()
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "echo-07", func(m map[string]any) { m["status"] = "eligible" })
			return f
		}, 1},
		{"a checker terminated by a signal", func() *fixture {
			f := newFixture()
			out := "checker_failure: exit -1 "
			f.files["comparisons/alpha-01/001/exit"] = []byte("-1\n")
			f.files["comparisons/alpha-01/001/stdout"] = []byte("partial\n")
			f.obj(t, "comparisons/alpha-01/001/comparison.json", func(m map[string]any) { m["outcome"] = out })
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "alpha-01", func(m map[string]any) { m["outcome"], m["scopecheck_exit"] = out, -1 })
			return f
		}, 0},
		// The repaired cases of 0fd6e59's reviews: every admission state with
		// unreadable evidence, the two dropped-row cases, and a non-admission
		// whose records give different reasons, with a checker record.
		{"a target not admitted with an unreadable attempt", func() *fixture {
			f := notAdmittedSpec().render()
			contradict(t, f, "delta-06")
			return f
		}, 1},
		{"an undetermined admission with an unreadable attempt", func() *fixture {
			f := newFixture()
			statusEdit("delta-06", "bogus", "bogus")(t, f, false)
			contradict(t, f, "delta-06")
			return f
		}, 1},
		{"a stray eligible admission for a dropped row outside the manifest", func() *fixture {
			f := newFixture()
			strayDropped(t, f, "eligible")
			return f
		}, 1},
		{"an undetermined admission for a dropped row in the manifest", func() *fixture {
			s := fxBaselineSpec()
			a4 := s.target("alpha-04")
			a4.dropped, a4.firstParty, a4.gomod, a4.config, a4.verdict = false, []string{"example.com/alpha"}, []string{"go.mod"}, "none", "changed"
			a4.doc = fxDoc([]string{"./cmd/win"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
			f := s.render()
			f.collection = strings.Replace(f.collection, "| MATCH | `4` |", "| DROPPED (unbuildable) | `4` |", 1)
			statusEdit("alpha-04", "bogus", "bogus")(t, f, false)
			return f
		}, 1},
		{"a non-admission of different reasons with a checker record", func() *fixture {
			f := notAdmittedSpec().render()
			tsvRows("delta-06", func(r []string) [][]string { r[2] = "final_exclusion"; return [][]string{r} })(t, f, false)
			withRecord(t, f, "delta-06")
			return f
		}, 1},
		// The repaired cases of 7fa3205's reviews: an accepted row the
		// manifest lacks, its stray records eligible; the comparison
		// session's informational reassessment; non-admissions whose
		// disposition records a run or is missing; more runner-admitted
		// targets than preflight-passing rows.
		{"an accepted row the manifest lacks, stray records giving eligible", func() *fixture {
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
			return f
		}, 1},
		{"the comparison session giving another recognised reason", func() *fixture {
			s := fxBaselineSpec()
			s.target("delta-06").status = "final_exclusion"
			f := s.render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) {
				m["admission"], m["outcome"] = "unresolved_ownership", "not_compared: target not admitted (unresolved_ownership)"
			})
			return f
		}, 0},
		{"a non-admission whose disposition records a scopecheck exit", func() *fixture {
			f := notAdmittedSpec().render()
			f.entry(t, "sessions/"+sCompare+"/comparisons.json", "delta-06", func(m map[string]any) { m["scopecheck_exit"] = 0 })
			return f
		}, 1},
		{"a non-admission with no disposition", func() *fixture {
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
		}, 1},
		{"more runner-admitted targets than preflight-passing rows", func() *fixture {
			s := fxBaselineSpec()
			a4 := s.target("alpha-04")
			a4.dropped, a4.firstParty, a4.gomod, a4.config, a4.verdict = false, []string{"example.com/alpha"}, []string{"go.mod"}, "none", "changed"
			a4.doc = fxDoc([]string{"./cmd/win"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
			f := s.render()
			f.collection = strings.Replace(f.collection, "| MATCH | `4` |", "| DROPPED (unbuildable) | `4` |", 1)
			return f
		}, 1},
		{"free text with tabs and newlines", func() *fixture {
			f := newFixture()
			f.obj(t, "attempts/cert-manager-03/002/attempt.json", func(m map[string]any) { m["reason"] = "line one\n\tline two \\ end" })
			f.obj(t, "attempts/beta-02/001/attempt.json", func(m map[string]any) { m["purpose"] = "line\tone" })
			return f
		}, 1},
	}
	for _, s := range stores {
		f := s.f()
		root := t.TempDir()
		write := func(rel string, b []byte) {
			p := filepath.Join(root, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write(collectionRecord, []byte(f.collection))
		write(registrationRecord, []byte(f.registration))
		write(committedManifest, f.options().CommittedManifest)
		write(resultsRecord, template)
		tarball := f.tarball(t)
		archive := filepath.Join(t.TempDir(), "store.tar.gz")
		if err := os.WriteFile(archive, tarball, 0o444); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(tarball)
		withArchive := []string{"-archive", archive, "-sha256", hex.EncodeToString(sum[:]), "-tools-commit", fxCommit,
			"-admission-session", f.admitSession, "-comparison-session", f.compareSession, "-root", root}
		var buf bytes.Buffer
		code := run(append(append([]string(nil), withArchive...), "-out", filepath.Join(root, dataDirRel), "-record", filepath.Join(root, resultsRecord)), &buf)
		if code != s.exit {
			t.Errorf("%s: generate exits %d, want %d:\n%s", s.name, code, s.exit, buf.String())
			continue
		}
		buf.Reset()
		if code := run([]string{"-check", "-root", root}, &buf); code != 0 {
			t.Errorf("%s: -check from the written tables exits %d:\n%s", s.name, code, buf.String())
		}
		buf.Reset()
		if code := run(append([]string{"-check"}, withArchive...), &buf); code != 0 {
			t.Errorf("%s: -check with the archive exits %d:\n%s", s.name, code, buf.String())
		}
		// The written tables read back to what was generated: every
		// population and every figure the record shows.
		back, err := readBase(filepath.Join(root, dataDirRel))
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		gen := f.build(t)
		for i, tb := range baseTables(back) {
			if want := baseTables(gen)[i]; !bytes.Equal(tb.bytes(), want.bytes()) {
				t.Errorf("%s: %s read back differs from the generated table", s.name, tb.name)
			}
		}
		rec, _ := os.ReadFile(filepath.Join(root, resultsRecord))
		if s.exit == 1 && !strings.Contains(string(rec), "| Check | Condition | Kind | Subject | Detail |") {
			t.Errorf("%s: the record's findings block lists no finding", s.name)
		}
		// A table edited after writing fails -check: the regeneration is
		// held to the written bytes, not only to the contract.
		p := filepath.Join(root, dataDirRel, "repositories.tsv")
		b, _ := os.ReadFile(p)
		if err := os.WriteFile(p, bytes.Replace(b, []byte("\tapplication\t"), []byte("\tapplication \t"), 1), 0o644); err != nil {
			t.Fatal(err)
		}
		buf.Reset()
		if code := run([]string{"-check", "-root", root}, &buf); code != 1 || !strings.Contains(buf.String(), "differs: repositories.tsv") {
			t.Errorf("%s: an edited derived table: -check exits %d:\n%s", s.name, code, buf.String())
		}
	}
}
