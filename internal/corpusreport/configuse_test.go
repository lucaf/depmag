package main

import (
	"strings"
	"testing"
)

// Configuration use at 99feb48's reviews: semantic S-A, code review 1 and
// fixture review F1 (an early exit before check 8 left the use
// "established" by the mere absence of findings), and code review 2 and
// fixture review F2 (the use's dependencies untested).

// cuState is what the generated tables say of one target's configuration
// use and its repository.
type cuState struct {
	configured string // membership.tsv configured
	repo       string // repositories.tsv configuration
	inGroup    bool   // the repository is in the configured application stratum
	excluded   string // the configured criterion's exclusion of the repository, "" for none
}

func cuOf(t *testing.T, b *Base, target, repo string) cuState {
	t.Helper()
	d := derivedOf(t, b)
	s := cuState{configured: memberRow(t, b, target).Configured, repo: repoNamed(t, d, repo).Configured}
	for _, st := range d.Strata {
		if st.Name == "configured application" {
			s.inGroup = containsString(st.Members, repo)
		}
	}
	for _, c := range d.Criteria {
		if c.Stratum == "configured application" && c.Criterion == "a direct root is also reachable transitively" {
			s.excluded = c.Excluded
		}
	}
	return s
}

// cuMatch holds a state to the wanted one; the exclusion is the wanted
// repository's named exclusion within the criterion's list, or none of it.
func cuMatch(got, want cuState, repo string) bool {
	if got.configured != want.configured || got.repo != want.repo || got.inGroup != want.inGroup {
		return false
	}
	if want.excluded == "" {
		return !strings.Contains(got.excluded, repo+" (")
	}
	return strings.Contains(got.excluded, want.excluded)
}

func cuBuild(t *testing.T, f *fixture) *Base {
	t.Helper()
	code, stderr, out := runCommand(t, f)
	if code != 0 && code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err := readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func unknownOf(repo, target string) cuState {
	return cuState{configured: "-", repo: "unknown",
		excluded: repo + " (unknown: the configuration use of " + target + " is not established, so it is in neither homogeneous part)"}
}

func incomplete(doc map[string]any) {
	doc["ownership_complete"] = false
	doc["unresolved_local_boundaries"] = []string{"example.com/q"}
}

// TestConfigurationUseNeedsItsChecks: the reviewers' counterexamples. A
// target whose surface checks stop early still has check 8's mount checks
// run on its attempt and document; an unarchived or unreported
// configuration never establishes "configured", and a verified one is not
// lost to an unrelated surface failure.
func TestConfigurationUseNeedsItsChecks(t *testing.T) {
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	e64, f64 := strings.Repeat("e", 64), strings.Repeat("f", 64)
	// In the configured group by its verified use, and out of the rate's
	// denominator only because its own surface is not validated.
	inGroupUnavailable := cuState{configured: "true", repo: "configured", inGroup: true,
		excluded: "alpha (unavailable: admitted targets not validated: alpha-01)"}
	for _, c := range []struct {
		name, target, repo string
		spec               func(s *fxSpec)
		edit               func(t *testing.T, f *fixture)
		want               cuState
		finding            string // the intended fault's check/cond on the target, where the case names one
	}{
		{"S-A: a mount the document does not report, ownership incomplete", "alpha-07", "alpha", func(s *fxSpec) {
			doc := fxDoc([]string{"./cmd/g"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))
			incomplete(doc)
			s.targets = append(s.targets, &fxTarget{id: "alpha-07", repo: "alpha", workdir: ".", pattern: "./cmd/g", row: 7,
				firstParty: []string{"example.com/alpha"}, gomod: []string{"go.mod"}, config: fxDigest, verdict: "changed", doc: doc})
		}, nil, cuState{configured: "-", repo: "unknown",
			excluded: "alpha (unknown: the configuration use of alpha-07 is not established, so it is in neither homogeneous part)"}, ""},
		{"S-A control: the same with ownership complete", "alpha-07", "alpha", func(s *fxSpec) {
			s.targets = append(s.targets, &fxTarget{id: "alpha-07", repo: "alpha", workdir: ".", pattern: "./cmd/g", row: 7,
				firstParty: []string{"example.com/alpha"}, gomod: []string{"go.mod"}, config: fxDigest, verdict: "changed",
				doc: fxDoc([]string{"./cmd/g"}, []string{"example.com/alpha"}, nil, "none", fxRoot("A", "a/1"))})
		}, nil, cuState{configured: "-", repo: "unknown",
			excluded: "alpha (unknown: the configuration use of alpha-07 is not established, so it is in neither homogeneous part)"}, ""},
		{"code 1: an unarchived mount the document does not report, ownership incomplete", "delta-05", "delta", func(s *fxSpec) {
			incomplete(s.target("delta-05").doc)
		}, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["config"], m["purpose"], m["reason"] = fxDigestW, "configured", fxReason })
		}, unknownOf("delta", "delta-05"), ""},
		{"code 1 variant: a document reporting a configuration the run did not mount, ownership incomplete", "delta-05", "delta", func(s *fxSpec) {
			d := fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
			incomplete(d)
			s.target("delta-05").doc = d
		}, nil, unknownOf("delta", "delta-05"), ""},
		{"F1: an unarchived digest on attempt and document, ownership incomplete", "alpha-01", "alpha", func(s *fxSpec) {
			incomplete(s.target("alpha-01").doc)
		}, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["config"] = e64 })
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["config"].(map[string]any)["digest"] = e64 })
		}, unknownOf("alpha", "alpha-01"), ""},
		{"F1 second form: an unarchived mount, no observation", "delta-05", "delta", nil, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["config"], m["purpose"], m["reason"] = f64, "configured", fxReason })
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "delta-05", func(m map[string]any) { delete(m, "observation") })
		}, unknownOf("delta", "delta-05"), ""},
		{"an unarchived mount, retention refused", "delta-05", "delta", nil, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["config"], m["purpose"], m["reason"] = f64, "configured", fxReason })
			f.obj(t, "attempts/delta-05/001/stdout", func(m map[string]any) {
				m["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)["reachable_packages"] = []string{"zz/9"}
			})
		}, unknownOf("delta", "delta-05"), ""},
		// Independence: a verified configuration is established whatever
		// unrelated surface check fails.
		{"a verified configuration, ownership incomplete", "alpha-01", "alpha", func(s *fxSpec) {
			incomplete(s.target("alpha-01").doc)
		}, nil, inGroupUnavailable, ""},
		{"a verified configuration, no observation", "alpha-01", "alpha", nil, func(t *testing.T, f *fixture) {
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "alpha-01", func(m map[string]any) { delete(m, "observation") })
		}, inGroupUnavailable, ""},
		{"a verified configuration, retention refused", "alpha-01", "alpha", nil, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) {
				m["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)["reachable_packages"] = []string{"zz/9"}
			})
		}, inGroupUnavailable, ""},
		// Fixture review 3 at 2b52978: each of the three mount checks its
		// mutants moved below the retention exit, pinned ahead of the early
		// exits, ownership incomplete and one fault at a time; "a verified
		// configuration, ownership incomplete" above is their valid control.
		{"fixture 3, P1: a discovered configuration, ownership incomplete", "alpha-01", "alpha", func(s *fxSpec) {
			incomplete(s.target("alpha-01").doc)
		}, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) {
				m["discovered_configuration"] = []any{map[string]any{"locator": "repo", "repo_path": "depmag.json", "sha256": strings.Repeat("a", 64), "mode": "auto"}}
			})
		}, unknownOf("alpha", "alpha-01"), "config-presence/discovered"},
		{"fixture 3, P2: a failed digest check, ownership incomplete", "alpha-01", "alpha", func(s *fxSpec) {
			incomplete(s.target("alpha-01").doc)
		}, func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["config_digest_check"] = "fail: digest differs" })
		}, unknownOf("alpha", "alpha-01"), "config-digest-check/not-ok"},
		{"fixture 3, P3: a configuration of another repository, ownership incomplete", "alpha-01", "alpha", func(s *fxSpec) {
			incomplete(s.target("alpha-01").doc)
		}, func(t *testing.T, f *fixture) {
			f.obj(t, "configs/"+fxDigest+"/record.json", func(m map[string]any) { m["repository"] = "delta" })
			f.obj(t, "configs/"+fxDigest+"/evidence.json", func(m map[string]any) { m["repository"] = "delta" })
		}, unknownOf("alpha", "alpha-01"), "config-repo/mismatch"},
	} {
		s := fxBaselineSpec()
		if c.spec != nil {
			c.spec(s)
		}
		f := s.render()
		if c.edit != nil {
			c.edit(t, f)
		}
		b := cuBuild(t, f)
		if targetRowOf(b, c.target) != nil {
			t.Errorf("%s: %s is counted", c.name, c.target)
		}
		if got := cuOf(t, b, c.target, c.repo); !cuMatch(got, c.want, c.repo) {
			t.Errorf("%s: %+v\nwant %+v\n%s", c.name, got, c.want, findingsOf(b))
		}
		if check, cond, _ := strings.Cut(c.finding, "/"); c.finding != "" && (!hasFinding(b, check, cond, c.target) || !hasFinding(b, "ownership-complete", "false", c.target)) {
			t.Errorf("%s: no %s finding beside the early exit's:\n%s", c.name, c.finding, findingsOf(b))
		}
	}
}

// TestClassDBesideTheMountChecks (fixture review 2 at 2b52978): check 9 runs
// beside the mount checks, before the missing-observation and
// retention-refusal exits, and every admitted class D target has a result
// for it: met, not met (a class-d finding), or not established, never
// configuration absent from missing evidence. cert-manager-03 is the class
// D target throughout.
func TestClassDBesideTheMountChecks(t *testing.T) {
	unconfigured := func() *fixture {
		s := fxBaselineSpec()
		cm := s.target("cert-manager-03")
		cm.config = "none"
		cm.doc = fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, "none", fxRoot("C", "c/1"))
		return s.render()
	}
	const met, notMet, notEstablished = "met: a verified configuration was active", "not met: no verified active configuration (finding class-d)",
		"not established: the target's configuration use is not established"
	const undeterminedAdmission = "not established: the target's admission is undetermined"
	for _, c := range []struct {
		name             string
		store            func() *fixture
		classD           bool
		requirement      string
		configured, repo string
	}{
		{"the configured control", newFixture, false, met, "true", "configured"},
		{"unconfigured, no early exit", unconfigured, true, notMet, "false", "unconfigured"},
		{"unconfigured, no observation", func() *fixture {
			f := unconfigured()
			f.entry(t, "sessions/"+sAdmit+"/admission.json", "cert-manager-03", func(m map[string]any) { delete(m, "observation") })
			return f
		}, true, notMet, "false", "unconfigured"},
		{"unconfigured, retention refused", func() *fixture {
			f := unconfigured()
			f.obj(t, "attempts/cert-manager-03/002/stdout", func(m map[string]any) {
				m["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)["reachable_packages"] = []string{"zz/9"}
			})
			return f
		}, true, notMet, "false", "unconfigured"},
		{"configured, retention refused", func() *fixture {
			f := newFixture()
			f.obj(t, "attempts/cert-manager-03/002/stdout", func(m map[string]any) {
				m["surface"].(map[string]any)["roots"].([]any)[0].(map[string]any)["reachable_packages"] = []string{"zz/9"}
			})
			return f
		}, false, met, "true", "configured"},
		{"no admitted attempt established: two admission entries", func() *fixture {
			f := newFixture()
			withDuplicate(t, f, "cert-manager-03", false, func(m map[string]any) { m["attempt"], m["earlier_attempts"] = "cert-manager-03/001", []string{} })
			return f
		}, false, notEstablished, "-", "unknown"},
		// Admission undetermined (code P1, fixture F4 at 81ccf7c): listed,
		// with what cannot be established, never omitted or compliant.
		{"admission undetermined: admission.json final_exclusion, admission.tsv eligible", func() *fixture {
			f := newFixture()
			statusEdit("cert-manager-03", "final_exclusion", "eligible")(t, f, false)
			return f
		}, false, undeterminedAdmission, "-", "unknown"},
		{"admission undetermined: a second entry, final_exclusion", func() *fixture {
			f := newFixture()
			withDuplicate(t, f, "cert-manager-03", false, func(m map[string]any) { m["status"] = "final_exclusion" })
			return f
		}, false, undeterminedAdmission, "-", "unknown"},
	} {
		b := cuBuild(t, c.store())
		if hasFinding(b, "class-d", "unconfigured", "cert-manager-03") != c.classD {
			t.Errorf("%s: class-d finding %t, want %t:\n%s", c.name, !c.classD, c.classD, findingsOf(b))
		}
		row := ""
		for _, l := range strings.Split(blocksOf(t, b)["class-d"], "\n") {
			if strings.HasPrefix(l, "| cert-manager | cert-manager-03 |") {
				row = l
			}
		}
		if !strings.Contains(row, "| "+c.requirement+" |") {
			t.Errorf("%s: the class-d block's row %q; want %q", c.name, row, c.requirement)
		}
		if m := memberRow(t, b, "cert-manager-03"); m.Configured != c.configured || repoNamed(t, derivedOf(t, b), "cert-manager").Configured != c.repo {
			t.Errorf("%s: cert-manager-03 configured %q, cert-manager %q; want %q, %q", c.name, m.Configured,
				repoNamed(t, derivedOf(t, b), "cert-manager").Configured, c.configured, c.repo)
		}
	}
}

// TestConfigurationUseDependencies: each clause configuration use depends
// on, one at a time, with the baseline as the valid control (alpha-01's use
// established, alpha configured and in the configured group) and a fault
// that raises only the clause's own finding, so that no other failing check
// provides the exclusion.
func TestConfigurationUseDependencies(t *testing.T) {
	control := cuBuild(t, newFixture())
	if got := cuOf(t, control, "alpha-01", "alpha"); !cuMatch(got, cuState{configured: "true", repo: "configured", inGroup: true}, "alpha") {
		t.Fatalf("the control: %+v", got)
	}
	// A consequence a fault may also raise: an aggregate under the same
	// configuration pairs with nothing.
	allowed := map[string]bool{"comparison-no-aggregate": true}
	for _, c := range []struct {
		clause, check string
		edit          func(t *testing.T, f *fixture)
		raw           bool // the store is the edited one with its top directory renamed
	}{
		{"the archive-wide clause", "session-store-name", nil, true},
		{"the admission clause", "admission-tsv", func(t *testing.T, f *fixture) {
			tsv := "sessions/" + sAdmit + "/admission.tsv"
			var lines []string
			for _, l := range strings.Split(string(f.files[tsv]), "\n") {
				if !strings.HasPrefix(l, "beta-02\t") {
					lines = append(lines, l)
				}
			}
			f.files[tsv] = []byte(strings.Join(lines, "\n"))
		}, false},
		{"the admission session clause", "session-runner", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sAdmit+"/runner.bin"] = []byte("not the runner")
		}, false},
		{"the attempt clause", "attempt-checkout", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinB })
		}, false},
		{"the attempt's session clause", "session-runner", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sCollect+"/runner.bin"] = []byte("not the runner")
		}, false},
		{"the configuration clause", "config-trigger", func(t *testing.T, f *fixture) {
			f.obj(t, "configs/"+fxDigest+"/evidence.json", func(m map[string]any) { m["triggered_by"] = []string{"alpha-01/009"} })
		}, false},
		{"the configuration's session clause", "session-runner", func(t *testing.T, f *fixture) {
			f.files["sessions/"+sConf+"/runner.bin"] = []byte("not the runner")
		}, false},
		{"config-presence", "config-presence", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) {
				m["discovered_configuration"] = []any{map[string]any{"locator": "repo", "repo_path": "depmag.json", "sha256": strings.Repeat("a", 64), "mode": "auto"}}
			})
		}, false},
		{"config-bytes", "config-bytes", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/stdout", func(m map[string]any) { m["config"].(map[string]any)["digest"] = strings.Repeat("e", 64) })
		}, false},
		{"config-repo", "config-repo", func(t *testing.T, f *fixture) {
			f.obj(t, "configs/"+fxDigest+"/record.json", func(m map[string]any) { m["repository"] = "delta" })
			f.obj(t, "configs/"+fxDigest+"/evidence.json", func(m map[string]any) { m["repository"] = "delta" })
		}, false},
		{"config-digest-check", "config-digest-check", func(t *testing.T, f *fixture) {
			f.obj(t, "attempts/alpha-01/001/attempt.json", func(m map[string]any) { m["config_digest_check"] = "fail: digest differs" })
		}, false},
	} {
		f := newFixture()
		var b *Base
		if c.raw {
			rename := map[string]string{}
			for name := range f.files {
				rename[name] = "other/" + name
			}
			code, stderr, out := runRaw(t, tarballWithNames(t, f, rename))
			var err error
			if b, err = readBase(out); code != 1 || err != nil {
				t.Fatalf("%s: exit %d (%v):\n%s", c.clause, code, err, stderr)
			}
		} else {
			c.edit(t, f)
			b = cuBuild(t, f)
		}
		for _, fd := range b.Findings {
			if fd.Check != c.check && !allowed[fd.Check] {
				t.Errorf("%s: a finding beyond the clause's own, which could provide the exclusion: %+v", c.clause, fd)
			}
		}
		if !hasFinding(b, c.check, "", "") {
			t.Errorf("%s: no %s finding", c.clause, c.check)
		}
		if got := cuOf(t, b, "alpha-01", "alpha"); !cuMatch(got, unknownOf("alpha", "alpha-01"), "alpha") {
			t.Errorf("%s: %+v; want alpha-01's use not established and alpha unknown, excluded by name", c.clause, got)
		}
	}
	// A clause that takes out other targets' use leaves an independent
	// session's alone: cert-manager-03 ran in the configured collect
	// session, which the collect session's finding does not touch.
	f := newFixture()
	f.files["sessions/"+sCollect+"/runner.bin"] = []byte("not the runner")
	b := cuBuild(t, f)
	if m := memberRow(t, b, "cert-manager-03"); m.Configured != "true" {
		t.Errorf("cert-manager-03, run in %s, is %q", sCollect2, m.Configured)
	}
}
