package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// msSpec is the stratum-membership store (semantic review S1, code review
// 3 at 095b9f8): the baseline's four repositories and three more of class
// A, row "CLI tools", each a different case of an absent quantity.
//
//   - echo registers one target the runner held at a gate, unresolved
//     ownership: a registered repository with no admitted target;
//   - foxy's one target is admitted and fails validation, its observation
//     differing from its document: an admitted repository whose rate is
//     unavailable;
//   - hotel's one target is admitted and valid with no root: an admitted
//     repository whose rate is N/A.
func msSpec() *fxSpec {
	s := fxBaselineSpec()
	app := func(name string) *fxRepo {
		return &fxRepo{name: name, class: "A", pin: fxPinA, aggWorkdir: ".", aggPatterns: []string{"./..."}, composition: "CLI tools"}
	}
	s.repos = append(s.repos, app("echo"), app("foxy"), app("hotel"))
	echo := fxDoc([]string{"./cmd/e"}, []string{"example.com/echo"}, nil, "none", fxRoot("X", "x/1"))
	echo["ownership_complete"] = false
	echo["unresolved_local_boundaries"] = []string{"example.com/e/x"}
	s.targets = append(s.targets,
		&fxTarget{id: "echo-07", repo: "echo", workdir: ".", pattern: "./cmd/e", row: 7, firstParty: []string{"example.com/echo"}, gomod: []string{"go.mod"},
			config: "none", status: "unresolved_ownership", doc: echo},
		&fxTarget{id: "foxy-08", repo: "foxy", workdir: ".", pattern: "./cmd/f", row: 8, firstParty: []string{"example.com/foxy"}, gomod: []string{"go.mod"},
			config: "none", verdict: "unchanged", doc: fxDoc([]string{"./cmd/f"}, []string{"example.com/foxy"}, nil, "none", fxRoot("X", "x/1"))},
		&fxTarget{id: "hotel-09", repo: "hotel", workdir: ".", pattern: "./cmd/h", row: 9, firstParty: []string{"example.com/hotel"}, gomod: []string{"go.mod"},
			config: "none", verdict: "unchanged", doc: fxDoc([]string{"./cmd/h"}, []string{"example.com/hotel"}, nil, "none")})
	s.aggregates = append(s.aggregates,
		&fxAggregate{"foxy", 1, "none", fxDoc([]string{"./..."}, []string{"example.com/foxy"}, nil, "none", fxRoot("X", "x/1"))},
		&fxAggregate{"hotel", 1, "none", fxDoc([]string{"./..."}, []string{"example.com/hotel"}, nil, "none")})
	return s
}

// TestStratumMembershipByAdmittedTargets: membership, group sizes,
// descriptive labels and exclusions, worked by hand and read from the
// generated tables and record.
//
// By hand. Admitted: alpha 1, beta 1, cert-manager 1, delta 2, echo 0,
// foxy 1, hotel 1; validated: foxy 0, the others all. Rates: alpha 1/2 (A is
// retained through B, which reaches a/2), cert-manager 0/1, delta 0/2,
// beta 0/1, foxy unavailable, hotel N/A, echo N/A with no admitted target.
// The application stratum is alpha, cert-manager, delta, foxy, hotel: five,
// not descriptive; echo, with no admitted target, is no member. Class A
// and row "CLI tools" are alpha, foxy and hotel: three, descriptive, mixed,
// with parts configured {alpha} and unconfigured {foxy, hotel} and no "-"
// part; counting echo would have made them four, not descriptive. The
// median over the defined rates 0 (cert-manager), 0 (delta), 1/2 (alpha) is
// delta's 0/2; the pooled rate sums the members whose rate is not
// unavailable, 1 co-owned of 2+1+2+0 roots, 1/5. Target scoping: alpha
// changed, delta and hotel unchanged, cert-manager undefined, foxy unscored.
// Admitted beside preflight-passing (ADR-0005, point 4), where they differ:
// the application set's admitted repositories are its five members, with
// 1 + 1 + 2 + 1 + 1 = 6 admitted targets, beside 6 preflight-passing
// repositories (echo too) and 7 patterns (alpha-01, cert-manager-03,
// delta-05, delta-06, echo-07, foxy-08, hotel-09; alpha-04 is dropped);
// class A, 3 and 3 beside 4 and 4; the configured application group, alpha
// and cert-manager, 2 and 2, beside the application set's 6 and 7.
func TestStratumMembershipByAdmittedTargets(t *testing.T) {
	f := msSpec().render()
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "foxy-08", func(m map[string]any) { m["observation"].(map[string]any)["external_packages"] = 99 })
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
	// The generated derived tables, by row.
	rows := func(name string) map[string]map[string]string {
		lines := strings.Split(strings.TrimSuffix(string(readFile(t, filepath.Join(out, name))), "\n"), "\n")
		header := strings.Split(lines[0], "\t")
		got := map[string]map[string]string{}
		for _, l := range lines[1:] {
			c := strings.Split(l, "\t")
			m := map[string]string{}
			for i, h := range header {
				m[h] = c[i]
			}
			got[c[0]] = m
		}
		return got
	}
	rp := rows("repositories.tsv")
	for repo, want := range map[string][2]string{"alpha": {"1", "1/2"}, "beta": {"1", "0/1"}, "cert-manager": {"1", "0/1"}, "delta": {"2", "0/2"},
		"echo": {"0", "N/A: no admitted target"}, "foxy": {"1", "unavailable: admitted targets not validated: foxy-08"}, "hotel": {"1", "N/A: no admitted target has a root"}} {
		if r := rp[repo]; r["admitted_targets"] != want[0] || r["rate"] != want[1] {
			t.Errorf("repositories.tsv %s: admitted %q, rate %q; want %v", repo, r["admitted_targets"], r["rate"], want)
		}
	}
	if rp["foxy"]["configuration"] != "unconfigured" || rp["echo"]["configuration"] != "-" {
		t.Errorf("configuration: foxy %q (its validated use), echo %q", rp["foxy"]["configuration"], rp["echo"]["configuration"])
	}
	st := rows("strata.tsv")
	for name, want := range map[string][3]string{
		"application":              {"alpha,cert-manager,delta,foxy,hotel", "no", "2: foxy,hotel"},
		"class A":                  {"alpha,foxy,hotel", "yes", "2: foxy,hotel"},
		"class A, configured":      {"alpha", "yes", "0"},
		"class A, unconfigured":    {"foxy,hotel", "yes", "2: foxy,hotel"},
		"row: CLI tools":           {"alpha,foxy,hotel", "yes", "2: foxy,hotel"},
		"configured application":   {"alpha,cert-manager", "yes", "0"},
		"unconfigured application": {"delta,foxy,hotel", "yes", "2: foxy,hotel"},
		"class C":                  {"beta", "yes", "0"},
	} {
		r, ok := st[name]
		if !ok || r["repositories"] != want[0] || r["descriptive"] != want[1] || r["rate_undefined"] != want[2] {
			t.Errorf("strata.tsv %s: %v; want members %s, descriptive %s, undefined %s", name, r, want[0], want[1], want[2])
		}
	}
	for name, want := range map[string][5]string{
		"application":            {"5", "6", "application", "6", "7"},
		"class A":                {"3", "3", "class A", "4", "4"},
		"configured application": {"2", "2", "application", "6", "7"},
	} {
		r := st[name]
		if got := [5]string{r["admitted_repositories"], r["admitted_targets"], r["preflight_population"], r["preflight_repositories"], r["preflight_targets"]}; got != want {
			t.Errorf("strata.tsv %s: admitted and preflight-passing %v; want %v", name, got, want)
		}
	}
	for name := range st {
		if strings.HasSuffix(name, ", -") || strings.Contains(st[name]["repositories"], "echo") {
			t.Errorf("strata.tsv %s counts echo or a part without a configuration: %v", name, st[name])
		}
	}
	if a := st["application"]; a["median"] != "0" || a["median_middle"] != "delta 0/2" || a["pooled"] != "1/5" ||
		a["sensitivity"] != "N/A: 3 repositories with a defined rate in a stratum of 5" {
		t.Errorf("application figures %v", a)
	}
	cr := map[string]CriterionRow{}
	d := derivedOf(t, b)
	for _, c := range d.Criteria {
		cr[c.Stratum+"|"+c.Criterion] = c
	}
	if c := cr["application|a direct root is also reachable transitively"]; c.Denominator != "3 admitted repositories with a defined rate, beside 5 repositories and 6 targets admitted, and 6 repositories and 7 targets preflight-passing" ||
		c.Excluded != "2: foxy (unavailable: admitted targets not validated: foxy-08),hotel (N/A: no admitted target has a root)" {
		t.Errorf("co-ownership criterion %+v", c)
	}
	if c := cr["application|target scoping changes attribution"]; c.Measured != "1 of 3 changed" ||
		c.Excluded != "2: cert-manager (undefined: §14.5 exception),foxy (unscored: foxy-08 target not validated: findings on the target)" {
		t.Errorf("target scoping criterion %+v", c)
	}
	// The generated record says the same, and names echo only as a
	// registered repository with no admitted target.
	doc := string(readFile(t, record))
	for _, want := range []string{
		"Registered repositories with no established admitted target: echo. Of them, with a target whose admission is undetermined, so that whether they are observations is not established: none.",
		"| class A | split: class A, configured; class A, unconfigured | 3 | 3 repositories and 3 targets admitted, and 4 repositories and 4 targets preflight-passing | none | 1 / 2 |",
		// Every group but the application set has fewer than four:
		// class A and its two parts, class B, class D, row "CLI tools"
		// and its two parts, the two other rows, the configured and the
		// unconfigured application sets, and class C, thirteen.
		"Descriptive groups, smaller than four repositories, whose bands are descriptive under §14.4: 13: class A; class A, configured; class A, unconfigured; " +
			"class B; class D; row: CLI tools; row: CLI tools, configured; row: CLI tools, unconfigured; row: controller / operator; row: services / APIs; " +
			"configured application; unconfigured application; class C.",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the generated record lacks %q", want)
		}
	}
	if strings.Contains(doc, "class A, -") || strings.Contains(doc, "echo (") {
		t.Error("the generated record gives echo a stratum part or an exclusion")
	}
}

// TestConfigurationFromValidatedUse (semantic review S2 at 095b9f8): a
// repository's configured status comes from each admitted target's
// validated configuration use, never from an admission observation that
// failed validation.
func TestConfigurationFromValidatedUse(t *testing.T) {
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	twoKinds := func() *fixture {
		s := fxBaselineSpec()
		d5 := s.target("delta-05")
		d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
		s.target("delta-06").verdict = "changed"
		s.target("delta-06").doc = fxDoc([]string{"./b"}, []string{"example.com/delta/b"}, ws, "none", fxRoot("C", "c/1"), fxRoot("D", "c/1"))
		return s.render()
	}
	criteria := func(t *testing.T, b *Base) map[string]CriterionRow {
		out := map[string]CriterionRow{}
		for _, c := range derivedOf(t, b).Criteria {
			out[c.Stratum+"|"+c.Criterion] = c
		}
		return out
	}
	// The control: delta-05 configured, delta-06 unconfigured, both
	// validated; delta is mixed, in neither homogeneous part.
	code, stderr, out := runCommand(t, twoKinds())
	b, err := readBase(out)
	if code != 0 || err != nil {
		t.Fatalf("the two-kind control exits %d (%v):\n%s", code, err, stderr)
	}
	if r := repoNamed(t, derivedOf(t, b), "delta"); r.Configured != "mixed" {
		t.Fatalf("the control's delta is %q", r.Configured)
	}
	// The reported counterexample: delta-05's observation edited to say
	// unconfigured. The observation fails validation; delta-05 is not
	// counted; its configuration use, from its attempt, its document and
	// the archived bytes, is still established as configured, so delta
	// stays mixed and out of the unconfigured criterion, rather than
	// unconfigured and "1 of 1 changed" there.
	f := twoKinds()
	f.entry(t, "sessions/"+sAdmit+"/admission.json", "delta-05", func(m map[string]any) {
		o := m["observation"].(map[string]any)
		o["configured"], o["configuration"], o["ownership_assertions"] = false, nil, []string{}
	})
	code, stderr, out = runCommand(t, f)
	if code != 1 {
		t.Fatalf("exit %d:\n%s", code, stderr)
	}
	b, err = readBase(out)
	if err != nil {
		t.Fatal(err)
	}
	if targetRowOf(b, "delta-05") != nil || memberRow(t, b, "delta-05").Configured != "true" || memberRow(t, b, "delta-06").Configured != "false" {
		t.Errorf("delta-05 counted %t, configured %q; delta-06 configured %q", targetRowOf(b, "delta-05") != nil,
			memberRow(t, b, "delta-05").Configured, memberRow(t, b, "delta-06").Configured)
	}
	if r := repoNamed(t, derivedOf(t, b), "delta"); r.Configured != "mixed" {
		t.Errorf("delta is %q, want mixed", r.Configured)
	}
	c := criteria(t, b)
	for _, k := range []string{"configured application|target scoping changes attribution", "unconfigured application|target scoping changes attribution"} {
		if !strings.Contains(c[k].Excluded, "delta (mixed: admitted targets with a configuration present and with none, so it is in neither homogeneous part)") {
			t.Errorf("%s does not exclude delta as mixed: %+v", k, c[k])
		}
	}
	if m := c["unconfigured application|target scoping changes attribution"].Measured; m != "0 of 0 changed" {
		t.Errorf("the unconfigured criterion measures %q; delta is not in it", m)
	}
	// Where the use cannot be established, it is unknown, the target
	// named: delta-05's admitted attempt itself is found against (its
	// checkout), so nothing establishes what it mounted.
	f = twoKinds()
	f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
	code, stderr, out = runCommand(t, f)
	b, err = readBase(out)
	if code != 1 || err != nil {
		t.Fatalf("exit %d (%v):\n%s", code, err, stderr)
	}
	r := repoNamed(t, derivedOf(t, b), "delta")
	if r.Configured != "unknown" || strings.Join(r.ConfigUnknown, ",") != "delta-05" || memberRow(t, b, "delta-05").Configured != "-" {
		t.Errorf("delta is %q with unknown %v; delta-05 configured %q", r.Configured, r.ConfigUnknown, memberRow(t, b, "delta-05").Configured)
	}
	c = criteria(t, b)
	for _, k := range []string{"configured application|target scoping changes attribution", "unconfigured application|target scoping changes attribution",
		"configured application|a direct root is also reachable transitively", "unconfigured application|a direct root is also reachable transitively"} {
		if !strings.Contains(c[k].Excluded, "delta (unknown: the configuration use of delta-05 is not established, so it is in neither homogeneous part)") {
			t.Errorf("%s does not exclude delta as unknown, naming delta-05: %+v", k, c[k])
		}
	}
	rp := tableNamed(t, derivedTables(derivedOf(t, b)), "repositories.tsv")
	if row := tsvRowBy(t, rp, "repository", "delta"); row["configuration"] != "unknown" || row["configuration_unknown_targets"] != "delta-05" {
		t.Errorf("repositories.tsv delta: %v", row)
	}
	// An empty configuration in active use is a configuration: the class D
	// case under an empty policy stays configured (TestClassDUnderAnEmptyPolicy).
}

// TestStratumLabelsWithMixedAndUnknown (semantic review S-B at 99feb48):
// a group containing a repository in neither presence part is never
// labelled homogeneous and never has a "mixed" or "unknown" part; the
// summary sentence classes each group by its layout and names, for each
// group not homogeneous, its repositories in neither part and why. Worked
// by hand for three crafted stores: delta mixed (delta-05 under E, delta-06
// under none); delta unknown (delta-05's admitted attempt found against);
// and delta both mixed and unknown (the mixed store with a third target,
// delta-07, whose admitted attempt is found against), which keeps its
// unknown target named beside the mixture (fixture review 7 at 2b52978).
//
// Strata of every store: application {alpha, cert-manager, delta}; class A
// {alpha}; class B {delta}; class D {cert-manager}; rows "CLI tools"
// {alpha}, "controller / operator" {cert-manager}, "services / APIs"
// {delta}; configured application {alpha, cert-manager}; the mixed or the
// unknown application {delta}, a combined-reading diagnostic and not a
// separated group; class C {beta}. No unconfigured application repository
// is left, so that group is absent. Admitted beside preflight-passing: the
// configured group's 2 repositories and 2 targets, beside the application
// set's 3 repositories and 4 patterns (alpha-01, cert-manager-03, delta-05,
// delta-06; alpha-04 is dropped), 5 with delta-07.
func TestStratumLabelsWithMixedAndUnknown(t *testing.T) {
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	twoKinds := func() *fixture {
		s := fxBaselineSpec()
		d5 := s.target("delta-05")
		d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
		return s.render()
	}
	threeTargets := func() *fixture {
		s := fxBaselineSpec()
		d5 := s.target("delta-05")
		d5.config, d5.doc = fxDigestE, fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, fxDigestE, fxRoot("C", "c/1"))
		s.targets = append(s.targets, &fxTarget{id: "delta-07", repo: "delta", workdir: ".", pattern: "./a/x", row: 7,
			firstParty: []string{"example.com/delta/a"}, gomod: []string{"a/go.mod"}, config: "none", verdict: "unchanged",
			doc: fxDoc([]string{"./a/x"}, []string{"example.com/delta/a"}, ws, "none", fxRoot("C", "c/1"))})
		f := s.render()
		f.obj(t, "attempts/delta-07/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
		return f
	}
	for _, c := range []struct {
		name, kind, neither, group, unknown string
		admitted, preflight                 int
		store                               func() *fixture
	}{
		{"mixed", "mixed", "delta (mixed: admitted targets with a configuration present and with none)", "mixed application", "", 2, 4, twoKinds},
		{"unknown", "unknown", "delta (unknown: the configuration use of delta-05 is not established)", "unknown application", "delta-05", 2, 4, func() *fixture {
			f := twoKinds()
			f.obj(t, "attempts/delta-05/001/attempt.json", func(m map[string]any) { m["checkout_before"].(map[string]any)["head"] = fxPinA })
			return f
		}},
		{"mixed and unknown", "mixed", "delta (mixed: admitted targets with a configuration present and with none, and the configuration use of delta-07 is not established)",
			"mixed application", "delta-07", 3, 5, threeTargets},
	} {
		f := c.store()
		record := filepath.Join(t.TempDir(), "R.md")
		if err := os.WriteFile(record, readFile(t, resultsDoc), 0o644); err != nil {
			t.Fatal(err)
		}
		code, stderr, out := runCommand(t, f, "-record", record)
		if code != 0 && code != 1 {
			t.Fatalf("%s: exit %d:\n%s", c.name, code, stderr)
		}
		b, err := readBase(out)
		if err != nil {
			t.Fatal(err)
		}
		d := derivedOf(t, b)
		got := map[string]StratumResult{}
		var names []string
		for _, s := range d.Strata {
			got[s.Name] = s
			names = append(names, s.Name)
		}
		wantNames := "application|class A|class B|class D|row: CLI tools|row: controller / operator|row: services / APIs|configured application|" + c.group + "|class C"
		if strings.Join(names, "|") != wantNames {
			t.Errorf("%s: strata %v", c.name, names)
		}
		for name, want := range map[string]string{
			"application":            "not homogeneous: parts configured application; in neither part " + c.neither,
			"class A":                "homogeneous: configuration present",
			"class B":                "not homogeneous: in neither part " + c.neither,
			"class D":                "homogeneous: configuration present",
			"row: services / APIs":   "not homogeneous: in neither part " + c.neither,
			"configured application": "homogeneous: configuration present",
			c.group:                  "combined-reading diagnostic, not a separated group; not homogeneous: in neither part " + c.neither,
			"class C":                "homogeneous: configuration absent",
		} {
			if got[name].Configuration != want {
				t.Errorf("%s: %s is labelled %q, want %q", c.name, name, got[name].Configuration, want)
			}
		}
		doc := string(readFile(t, record))
		summary := "Split strata, each also reported in its configured and unconfigured parts: 0: none. " +
			"Homogeneous strata: 6: class A; class D; row: CLI tools; row: controller / operator; configured application; class C. " +
			"Strata not homogeneous, each with its repositories in neither part and why: 3: application (" + c.neither + "); class B (" + c.neither + "); row: services / APIs (" + c.neither + "). " +
			"Combined-reading diagnostics, the application repositories in neither part grouped by why, conditional on the combined reading and not separated groups: 1: " + c.group + " (" + c.neither + ")."
		if !strings.Contains(doc, summary) {
			t.Errorf("%s: the strata summary is not\n%s", c.name, summary)
		}
		// The separated reading's groups: configured {alpha, cert-manager},
		// alpha 1/2 and cert-manager 0/1 defined, two of two, descriptive,
		// leave-one-out N/A; the unconfigured group absent; delta named as
		// excluded from both.
		cg := got["configured application"]
		if strings.Join(cg.Members, ",") != "alpha,cert-manager" || len(cg.Defined) != 2 || !cg.Descriptive ||
			cg.Sensitivity != "N/A: 2 repositories with a defined rate in a stratum of 2" {
			t.Errorf("%s: configured application %+v", c.name, cg)
		}
		if _, ok := got["unconfigured application"]; ok {
			t.Errorf("%s: an unconfigured application group with no unconfigured repository", c.name)
		}
		excl := "delta (" + c.kind
		for _, cr := range d.Criteria {
			if cr.Stratum == "application" {
				continue
			}
			if !strings.Contains(cr.Excluded, excl) || !strings.Contains(cr.Excluded, "so it is in neither homogeneous part") {
				t.Errorf("%s: %s / %s does not exclude delta with its reason: %q", c.name, cr.Stratum, cr.Criterion, cr.Excluded)
			}
		}
		for _, cr := range d.Criteria {
			of := fmt.Sprintf("3 repositories and %d targets preflight-passing of application, the population it is drawn from", c.preflight)
			if cr.Stratum == "configured application" && cr.Criterion == "a direct root is also reachable transitively" &&
				cr.Denominator != "2 admitted repositories with a defined rate, beside 2 repositories and 2 targets admitted, and "+of {
				t.Errorf("%s: configured co-ownership denominator %q", c.name, cr.Denominator)
			}
			if cr.Stratum == "unconfigured application" && cr.Criterion == "a direct root is also reachable transitively" &&
				(cr.Denominator != "0 admitted repositories with a defined rate, beside 0 repositories and 0 targets admitted, and "+of || cr.Measured != "N/A") {
				t.Errorf("%s: unconfigured co-ownership %+v", c.name, cr)
			}
		}
		if !strings.Contains(doc, "configured: N/A: 2 repositories with a defined rate in a stratum of 2; unconfigured: N/A: no repositories in this part") {
			t.Errorf("%s: the two-readings block does not give the separated groups' sensitivity as measured", c.name)
		}
		// delta stays in the admitted accounting, its demonstrated status
		// and its remaining uncertainty both kept.
		if r := repoNamed(t, d, "delta"); r.Admitted != c.admitted || r.Configured != c.kind || strings.Join(r.ConfigUnknown, ",") != c.unknown {
			t.Errorf("%s: delta admitted %d, %s, unknown %v", c.name, r.Admitted, r.Configured, r.ConfigUnknown)
		}
		rp := tsvRowBy(t, tableNamed(t, derivedTables(d), "repositories.tsv"), "repository", "delta")
		wantUnknown := c.unknown
		if wantUnknown == "" {
			wantUnknown = "-"
		}
		if rp["configuration"] != c.kind || rp["configuration_unknown_targets"] != wantUnknown {
			t.Errorf("%s: repositories.tsv delta %v", c.name, rp)
		}
		if !strings.Contains(doc, "Application repositories in neither the configured nor the unconfigured part: "+c.neither+".") {
			t.Errorf("%s: the two-readings block does not name delta with its reason", c.name)
		}
	}
}
