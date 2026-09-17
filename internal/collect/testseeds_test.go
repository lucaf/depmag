package collect

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

// --- Fixture testseeds, rows 4, 14, 15 (§11) -------------------------------
//
// testseeds/app/a is the target. Its internal test file (package a) adds no
// new package. Its external test file (package a_test) imports both a
// sibling package of its own module (app/b) and a package of another
// workspace module (sib/s), so the fixture exercises both seed clauses and
// the Main-equivalence boundary in one graph.
//
// Measured with `go list -deps -test -json ./a` from testseeds/app:
//
//	example.com/app/a                               Match=["./a"] ForTest=""                    DepOnly=false
//	example.com/app/a [example.com/app/a.test]      Match=["./a"] ForTest="example.com/app/a"    DepOnly=false
//	example.com/app/b [example.com/app/a.test]      Match=nil     ForTest="example.com/app/a"    DepOnly=true
//	example.com/sib/s [example.com/app/a.test]      Match=nil     ForTest="example.com/app/a"    DepOnly=true
//	example.com/app/a_test [example.com/app/a.test] Match=nil     ForTest="example.com/app/a"    DepOnly=false
//	example.com/app/a.test                          Match=nil     ForTest=""                     DepOnly=false
//
// Clause 1 (Match non-empty) seeds the first two rows. Clause 2 (ForTest
// names a matched package AND not DepOnly) seeds the fifth row - the external
// test package, which carries no Match of its own. The two DepOnly rows stay
// out, and `a.test` carries neither Match nor ForTest: the toolchain
// generated it, the project did not author it.
//
// With `go list -deps -json ./a` (no -test), only example.com/app/a appears;
// b and sib are reached exclusively through the test files and vanish.
func TestTestAwareSeedsOverARealGoListGraph(t *testing.T) {
	// Row 4, include.
	t.Run("include", func(t *testing.T) {
		res := collectFixture(t, "testseeds/app", Options{
			Patterns: []string{"./a"},
			Flags:    buildctx.Flags{Tests: "include"},
		})
		got := matchedSet(res)

		for _, want := range []model.PackageID{
			"example.com/app/a",
			"example.com/app/a [example.com/app/a.test]",
			"example.com/app/a_test [example.com/app/a.test]",
		} {
			if !got[want] {
				t.Errorf("matched_packages missing %q; got %v", want, res.MatchedPackages)
			}
		}
		for _, notWant := range []model.PackageID{
			"example.com/app/b [example.com/app/a.test]",
			"example.com/sib/s [example.com/app/a.test]",
			"example.com/app/a.test",
		} {
			if got[notWant] {
				t.Errorf("matched_packages must NOT contain %q (DepOnly, or neither Match nor ForTest): %v",
					notWant, res.MatchedPackages)
			}
		}
		if len(res.MatchedPackages) != 3 {
			t.Errorf("matched_packages = %v, want exactly 3 entries", res.MatchedPackages)
		}

		// §4.3.1: example.com/sib is a workspace member reached only through a
		// test-only import, never matched by the target. It must stay local,
		// and its decided_by must not be target - the Main-equivalence failure
		// this row exists to catch.
		var sib *model.Module
		for i := range res.Modules {
			if res.Modules[i].Path == "example.com/sib" {
				sib = &res.Modules[i]
			}
		}
		if sib == nil {
			t.Fatalf("example.com/sib is not in modules: %v", res.Modules)
		}
		if sib.Ownership != model.Local {
			t.Errorf("example.com/sib ownership = %s, want local", sib.Ownership)
		}
		if sib.DecidedBy == model.ByTarget {
			t.Error("example.com/sib decided_by = target; it was never matched by the target " +
				"(the Main-equivalence failure this row exists to catch)")
		}
	})

	// The exclude pair: without -test, b and sib are unreachable and sib must
	// not appear in modules at all.
	t.Run("exclude", func(t *testing.T) {
		res := collectFixture(t, "testseeds/app", Options{
			Patterns: []string{"./a"},
			Flags:    buildctx.Flags{Tests: "exclude"},
		})
		got := matchedSet(res)
		if len(res.MatchedPackages) != 1 || !got["example.com/app/a"] {
			t.Fatalf("matched_packages = %v, want exactly [example.com/app/a]", res.MatchedPackages)
		}
		for _, m := range res.Modules {
			if m.Path == "example.com/sib" {
				t.Errorf("example.com/sib is in modules under --tests=exclude; "+
					"it is reached only through a test import: %+v", m)
			}
		}
	})
}

// Row 14 (§11): --tests=only must not project matched_packages.
//
// A discriminator since §13.1 step 14 added the §10.2 projection
// (internal/collect/reported.go), which runs on every --tests=only result.
// Measured at 997938a: routing matched_packages through that projection -
// `res.MatchedPackages = project(res.MatchedPackages)` in reportingView -
// fails this test with "only: matched_packages = [], want the same set as
// include", while row 15 below still passes. Before step 14 no projection code
// existed, and this was a regression guard that could not fail (DEFECTS.md
// D6). The mode changes what is REPORTED (§10.2), never what seeded F0: matched_packages is
// part of the result's identity and is explicitly exempt from the projection
// (collect.Result doc, spec §2.4).
//
// The assertion is membership, not a count: matched_packages under `only`
// must equal the `include` set exactly, and must still contain
// example.com/app/a - the runtime-matched, non-test-variant package that a
// hypothetical P_test_only projection would remove first.
func TestTestsOnlyDoesNotProjectMatchedPackages(t *testing.T) {
	include := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"}, Flags: buildctx.Flags{Tests: "include"},
	})
	only := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"}, Flags: buildctx.Flags{Tests: "only"},
	})

	wantSet := matchedSet(include)
	gotSet := matchedSet(only)
	if len(wantSet) != len(gotSet) {
		t.Fatalf("only: matched_packages = %v, want the same set as include: %v",
			only.MatchedPackages, include.MatchedPackages)
	}
	for id := range wantSet {
		if !gotSet[id] {
			t.Errorf("only: matched_packages missing %q, present under include", id)
		}
	}
	if !gotSet["example.com/app/a"] {
		t.Error("--tests=only projected away the runtime-matched package; " +
			"matched_packages must not be projected")
	}
}

// Row 15 (§11): variant identity must survive emission.
//
// A discriminator since §13.1 step 14 added the §10.3 reporting-boundary
// aggregation (internal/collect/reported.go). Measured at 997938a: routing
// matched_packages through that aggregation - `res.MatchedPackages =
// aggregate(res.MatchedPackages)` in reportingView - fails this test with
// "example.com/app/a [example.com/app/a.test]" appearing 0 times, while row
// 14 above still passes. Before step 14 no aggregation code existed, and this
// was a regression guard that could not fail (DEFECTS.md D6).
//
// It reads json.Marshal of collect.Result. A machine-readable emitter that
// aggregated at emission time rather than in the Result (§13.1 step 16)
// would not be seen by it. §10.3 merges test
// variants at the REPORTING boundary; matched_packages is explicitly exempt
// and must carry both the base package and its .test variant as distinct
// strings in the canonical JSON - not aggregated into one entry.
func TestVariantIdentitySurvivesEmission(t *testing.T) {
	res := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./a"}, Flags: buildctx.Flags{Tests: "include"},
	})

	blob, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		MatchedPackages []string `json:"matched_packages"`
	}
	if err := json.Unmarshal(blob, &decoded); err != nil {
		t.Fatal(err)
	}

	const (
		base    = "example.com/app/a"
		variant = "example.com/app/a [example.com/app/a.test]"
	)
	seen := map[string]int{}
	for _, id := range decoded.MatchedPackages {
		seen[id]++
	}
	if seen[base] != 1 {
		t.Errorf("%q appears %d times in canonical JSON matched_packages, want 1", base, seen[base])
	}
	if seen[variant] != 1 {
		t.Errorf("%q appears %d times in canonical JSON matched_packages, want 1", variant, seen[variant])
	}
}

// Clause 1 must NOT filter on DepOnly, and nothing else pins it.
//
// Under `./a` both Match carriers happen to have DepOnly=false, so an
// implementation whose clause 1 read `Match non-empty AND NOT DepOnly` passes
// row 4, rows 14 and 15, and every other test in this package. The
// discriminating input is on the same fixture under `./...`, measured:
//
//	example.com/app/b [example.com/app/a.test]   Match=["./..."]   DepOnly=true
//
// Rule 3 clause 1 seeds it - Match is non-empty, and §8 states that Match is
// inherited by the synthetic variant. matched_packages is result identity
// (§8, §10.2), so the difference is observable and normative: the correct
// implementation seeds five packages here, the DepOnly-filtering one four.
//
// The ADR's required fixture 4 cannot pin this - its table carries
// DepOnly=false on both Match rows - and the ADR's own "the two signals are
// not redundant" measurement sits in Context rather than in the required
// list. This row closes that gap.
func TestClauseOneIgnoresDepOnly(t *testing.T) {
	res := collectFixture(t, "testseeds/app", Options{
		Patterns: []string{"./..."}, Flags: buildctx.Flags{Tests: "include"},
	})
	got := matchedSet(res)

	const carrier = "example.com/app/b [example.com/app/a.test]"
	if !got[carrier] {
		t.Errorf("matched_packages missing %q.\n"+
			"It carries Match=[\"./...\"] with DepOnly=true, so clause 1 seeds it; "+
			"an implementation filtering clause 1 on DepOnly drops exactly this one.\n"+
			"got: %v", carrier, res.MatchedPackages)
	}
	// The mirror: the other-module variant stays out, because it carries no
	// Match at all and clause 2 is blocked by DepOnly.
	if got["example.com/sib/s [example.com/app/a.test]"] {
		t.Error("example.com/sib/s [a.test] is seeded; it carries no Match and is DepOnly")
	}
}

// The three signals rule 3 reads, asserted on the records themselves.
//
// Everything above tests what DepMag makes of `go list`. This tests what `go
// list` says, because the seed clauses are stated over Match, ForTest and
// DepOnly and the specification records them as measured (§9). Two of the
// three rows §9 names were measured; `app/a [a.test]`, whose DepOnly=false is
// what keeps the package under test seeding by clause 1 rather than by an
// accident of the other two signals, was not. A failure here is not a defect
// in this package: the toolchain moved, and §9's paragraph and the formula
// beside it have to be reread.
//
// Both targets appear, because the pair is what makes the two signals
// separable: under `./a` the sibling variant carries no Match at all, while
// under `./...` it carries one AND DepOnly.
func TestSeedSignalsAsGoListReportsThem(t *testing.T) {
	type record struct {
		match   bool
		forTest string
		depOnly bool
	}
	for _, tc := range []struct {
		pattern string
		want    map[string]record
	}{
		{"./a", map[string]record{
			"example.com/app/a":                               {true, "", false},
			"example.com/app/a [example.com/app/a.test]":      {true, "example.com/app/a", false},
			"example.com/app/b [example.com/app/a.test]":      {false, "example.com/app/a", true},
			"example.com/sib/s [example.com/app/a.test]":      {false, "example.com/app/a", true},
			"example.com/app/a_test [example.com/app/a.test]": {false, "example.com/app/a", false},
			"example.com/app/a.test":                          {false, "", false},
		}},
		{"./...", map[string]record{
			"example.com/app/a":                               {true, "", false},
			"example.com/app/b":                               {true, "", false},
			"example.com/app/a [example.com/app/a.test]":      {true, "example.com/app/a", false},
			"example.com/app/b [example.com/app/a.test]":      {true, "example.com/app/a", true},
			"example.com/sib/s [example.com/app/a.test]":      {false, "example.com/app/a", true},
			"example.com/app/a_test [example.com/app/a.test]": {false, "example.com/app/a", false},
			"example.com/app/a.test":                          {false, "", false},
		}},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			raw, err := gotool.NewRunner(fixture(t, "testseeds/app"), false).ListDepsTest(tc.pattern)
			if err != nil {
				t.Fatalf("go list -deps -test -json %s: %v", tc.pattern, err)
			}
			got := map[string]record{}
			for _, p := range raw {
				if strings.HasPrefix(p.ImportPath, "example.com/") {
					got[p.ImportPath] = record{len(p.Match) != 0, p.ForTest, p.DepOnly}
				}
			}
			if len(got) != len(tc.want) {
				t.Errorf("go list reported %d example.com records, want %d: %v", len(got), len(tc.want), got)
			}
			for path, want := range tc.want {
				if got[path] != want {
					t.Errorf("%s: Match-present/ForTest/DepOnly = %+v, want %+v", path, got[path], want)
				}
			}
		})
	}
}
