package collect

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

// Fixtures for ADR-0003, spec §11. Every rejection row asserts the ERROR CLASS
// and not the exit code: all four refusals exit 2, so an exit-code assertion
// passes against an implementation that refuses for the wrong reason. Each row
// therefore also asserts what the refusal must NOT be - "unresolved pattern"
// for a pattern that matched three packages is factually false, and that
// falseness is the defect the negative assertion catches.

// collectErr runs a collection expected to fail and returns the error.
func collectErr(t *testing.T, name string, patterns ...string) error {
	t.Helper()
	_, err := Collect(Options{Dir: fixture(t, name), Patterns: patterns})
	if err == nil {
		t.Fatalf("%s %v: collection succeeded; the target must be refused", name, patterns)
	}
	return err
}

// wantClass asserts the refusal class and every class it must not be.
func wantClass(t *testing.T, err error, want error, notWant ...error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("error = %v\n  want class: %v", err, want)
	}
	for _, nw := range notWant {
		if errors.Is(err, nw) {
			t.Errorf("error = %v\n  must NOT be: %v\n  (the exit code is 2 either way; the diagnostic is the assertion)", err, nw)
		}
	}
}

func matchedSet(res *Result) map[model.PackageID]bool {
	m := make(map[model.PackageID]bool, len(res.MatchedPackages))
	for _, id := range res.MatchedPackages {
		m[id] = true
	}
	return m
}

// --- Fixture 5, 5a, 5b, 5c, 5d, 8, 9: rule 1 ------------------------------
//
// The assertion that matters for fixture 5 is not the exit code but the
// counterfactual: with rule 1 removed, `all` on this fixture reports 2
// first-party and 0 external, where `./...` reports 1 and 1. The entire
// external surface becomes first-party with decided_by: target, no assertion
// and no diagnostic. Measured on the binary built from main.

func TestReservedNamesAreRefusedAsReservedNames(t *testing.T) {
	// 5 (`all`), 5a (Clean-equivalent), 5b (every reserved name), 5c
	// (backslash), 8 (`std`, `cmd`, `main` as written).
	//
	// 5b asserts the diagnostic rather than the exit code because most rows
	// otherwise pass for the wrong reason: under an implementation that
	// special-cases `all` alone, `std/` still exits 2 via the no-module rule
	// and `tool/` via zero-match. Both would pass an exit-code assertion
	// while the rule they exist to pin is unimplemented.
	//
	// 5c is the same argument for backslashes: without stage 2, `all\` exits
	// 2 as an unresolved pattern, because no record carries `all\` in Match -
	// and that diagnostic is false, the pattern having matched three
	// packages.
	for _, p := range []string{
		"all", "std", "cmd", "main", "tool", "work",
		"all/", "all/.", "all///", "x/../all", "std/", "cmd/", "tool/", "work/",
		`all\`, `x\..\all`, `std\`,
	} {
		t.Run(p, func(t *testing.T) {
			err := collectErr(t, "versioned", p)
			wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule)
			// A bare reserved name is its own canonical form, so the
			// diagnostic names the pattern as typed: "naming the pattern
			// as reserved rather than as matching nothing" (§11), by its
			// exact text rather than by the class alone.
			if reservedNames[p] {
				wantReservedNamed(t, err, p)
			}
		})
	}
}

// wantReservedNamed asserts the reserved-name diagnostic naming exactly one
// pattern. Exact, because a substring test cannot tell `cmd` from `./cmd/v`.
func wantReservedNamed(t *testing.T, err error, name string) {
	t.Helper()
	if want := ErrReservedTarget.Error() + ": " + name; err.Error() != want {
		t.Errorf("diagnostic = %q, want %q", err.Error(), want)
	}
}

func TestUnanchoredWildcardsAreRefusedOnTheAnchor(t *testing.T) {
	// 9 (`...`, `...auth`) and 5d (Clean-equivalent wildcards).
	//
	// 5d is what separates an implementation that compares reserved names on
	// the cleaned form but applies the ANCHOR test to the typed form: it
	// accepts `x/../...` and scans the entire load. Measured, `x/../...`
	// resolves as bare `...`, 580 packages.
	//
	// `corp.example...` is the load-bearing case for "containing no
	// wildcard": measured, it resolves to both auth packages. Its mirror
	// `corp.example/...` must keep working - a prefix identifies, a suffix
	// scan discovers.
	for _, p := range []string{
		"...", "...auth", "x/../...", ".../", ".../.", "...///", "corp.example...",
	} {
		t.Run(p, func(t *testing.T) {
			err := collectErr(t, "versioned", p)
			wantClass(t, err, ErrUnanchoredTarget, ErrNoMatch, ErrNoModule)
		})
	}
}

// TestASuffixScanMatchesTheStandardLibraryAndADependencyInOneStroke is the
// rest of §11's `...auth` row: the pattern "matches a GOROOT-internal package
// and the versioned dependency in one stroke". Stage 1 refuses `...auth`
// before the toolchain sees it, so what it matches is read where stage 2
// reads it, from the records `go list` produces on the same fixture, and
// stage 2 must refuse those records on the anchor.
//
// Measured with go1.27.1 on versioned: cmd/go/internal/auth and
// corp.example/auth v1.0.0 each carry Match=["...auth"]. The standard-library
// package is asserted by property, not by name, since which internal package
// ends in "auth" is the toolchain's.
func TestASuffixScanMatchesTheStandardLibraryAndADependencyInOneStroke(t *testing.T) {
	runner := gotool.NewRunner(fixture(t, "versioned"), false).With("GOFLAGS=-mod=vendor", "GOWORK=off")
	raw, err := runner.ListDeps("...auth")
	if err != nil {
		t.Fatalf("go list ...auth: %v", err)
	}
	var goroot, versioned []string
	for i := range raw {
		p := &raw[i]
		if !slices.Contains(p.Match, "...auth") {
			continue
		}
		if p.Standard && p.Module == nil && slices.Contains(strings.Split(p.ImportPath, "/"), "internal") {
			goroot = append(goroot, p.ImportPath)
		}
		if p.ImportPath == "corp.example/auth" && p.Module != nil &&
			p.Module.Path == "corp.example/auth" && p.Module.Version == "v1.0.0" {
			versioned = append(versioned, p.ImportPath)
		}
	}
	if len(goroot) == 0 {
		t.Errorf("...auth matched no GOROOT-internal package (Match arrays: %v)", matchArrays(raw))
	}
	if len(versioned) == 0 {
		t.Errorf("...auth did not match the versioned dependency corp.example/auth v1.0.0 (Match arrays: %v)", matchArrays(raw))
	}
	t.Logf("...auth matched %v and %v", goroot, versioned)
	err = rejectMatchValues(raw)
	if err == nil {
		t.Fatal("stage 2 accepted the records ...auth matched")
	}
	wantClass(t, err, ErrUnanchoredTarget, ErrReservedTarget, ErrNoMatch, ErrNoModule)
}

func TestRejectionIsAPropertyOfTheArgumentListNotOfTheSolePattern(t *testing.T) {
	// 8 and 8a. Measured on main, every one of these exits 0 today: rejecting
	// only the sole pattern passes every other required fixture.
	//
	// Both merge orders are required and neither alone pins "every entry".
	// Measured, merge order follows argument order:
	//
	//   ./vendor/... ./... 'all\'  ->  auth Match=["./vendor/...","all"]
	//   'all\' ./vendor/... ./...  ->  auth Match=["all","./vendor/..."]
	//
	// The first catches an implementation testing only Match[0]; the second
	// one testing only the last entry.
	cases := [][]string{
		{"std", "./cmd/v"}, {"cmd", "./cmd/v"}, {"all", "./cmd/v"},
		{"tool", "./cmd/v"}, {"work", "./cmd/v"}, {"all/", "./cmd/v"},
		{"./cmd/v", "std"}, {"./cmd/v", "cmd"}, {"./cmd/v", "main"}, {"./cmd/v", "tool"},
		{"./cmd/v", "all"}, {"./cmd/v", "work"}, {"./cmd/v", "all/"},
		{"./vendor/...", "./...", `all\`},
		{`all\`, "./vendor/...", "./..."},
	}
	for _, pats := range cases {
		t.Run(joinPatterns(pats), func(t *testing.T) {
			err := collectErr(t, "versioned", pats...)
			wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule)
			// `std` and `cmd` among several patterns, in either order: the
			// diagnostic names the reserved pattern and not its neighbour.
			for _, p := range pats {
				if p == "std" || p == "cmd" {
					wantReservedNamed(t, err, p)
				}
			}
		})
	}

	// The unanchored forms in mixed position refuse on the anchor instead.
	for _, pats := range [][]string{
		{"...", "./cmd/v"}, {"...auth", "./cmd/v"},
		{"./cmd/v", "..."}, {"./cmd/v", "...auth"},
	} {
		t.Run(joinPatterns(pats), func(t *testing.T) {
			err := collectErr(t, "versioned", pats...)
			wantClass(t, err, ErrUnanchoredTarget, ErrNoMatch, ErrNoModule)
		})
	}
}

func joinPatterns(p []string) string {
	out := ""
	for i, s := range p {
		if i > 0 {
			out += " "
		}
		out += s
	}
	return out
}

// TestStageTwoRefusesOnTheReportedMatchValues pins stage 2 DIRECTLY, over the
// raw records `go list` actually produced.
//
// End to end the backslash rows above pin "stage 1 OR stage 2": a stage 1 that
// happened to rewrite backslashes would pass them with stage 2 absent, and the
// spec puts the guarantee on stage 2. This is the only assertion that
// separates them, and it is still made against a graph the toolchain produced
// rather than a hand-built one.
func TestStageTwoRefusesOnTheReportedMatchValues(t *testing.T) {
	dir := fixture(t, "versioned")
	runner := gotool.NewRunner(dir, false).With("GOFLAGS=-mod=vendor", "GOWORK=off")

	// Single patterns first. These put the reserved value at Match[0]. Stage
	// 2 must refuse each as a reserved name, not merely refuse it (§11's
	// backslash row); `x\..\...` cleans to `...` and is refused on the
	// anchor instead.
	for _, tc := range []struct {
		p    string
		want error
	}{
		{`all\`, ErrReservedTarget},
		{`x\..\all`, ErrReservedTarget},
		{`std\`, ErrReservedTarget},
		{`x\..\...`, ErrUnanchoredTarget},
	} {
		p := tc.p
		t.Run(p, func(t *testing.T) {
			raw, err := runner.ListDeps(p)
			if err != nil {
				// Not a skip: a skip turns the only assertion that pins the
				// guarantee into silence on a toolchain hiccup.
				t.Fatalf("go list %s: %v", p, err)
			}
			if len(raw) == 0 {
				t.Fatalf("go list %s produced no records; the case this pins is one that RESOLVES", p)
			}
			err = rejectMatchValues(raw)
			if err == nil {
				t.Fatalf("stage 2 accepted %d records from %s; Match carries the canonical reserved form", len(raw), p)
			}
			wantClass(t, err, tc.want, ErrNoMatch, ErrNoModule)
		})
	}

	// EVERY entry, which the single-pattern rows above do NOT pin: with the
	// mirror rewriting backslashes, stage 1 refuses those spellings before
	// they ever reach stage 2 end to end, and here the reserved value sits at
	// index 0 anyway. An implementation scanning only Match[0] passed all of
	// them.
	//
	// These two argument lists are the shape the ADR measured, and both are
	// required because merge order follows argument order:
	//
	//   ./vendor/... ./... 'all'  ->  auth Match=["./vendor/...","all"]
	//   'all' ./vendor/... ./...  ->  auth Match=["all","./vendor/..."]
	//
	// The first catches an implementation testing only the first entry, the
	// second only the last.
	//
	// §11's "every rejected spelling in mixed position" states the positions
	// exactly: the first order puts the reserved value LAST on every record
	// the reserved pattern matched, the second puts it FIRST. Asserted per
	// record below, beside the merge that makes either position matter.
	for _, tc := range []struct {
		pats []string
		last bool // the reserved value is last on every record carrying it; else first
	}{
		{[]string{"./vendor/...", "./...", `all\`}, true},
		{[]string{`all\`, "./vendor/...", "./..."}, false},
	} {
		pats := tc.pats
		t.Run("merged "+joinPatterns(pats), func(t *testing.T) {
			raw, err := runner.ListDeps(pats...)
			if err != nil {
				t.Fatalf("go list %v: %v", pats, err)
			}
			// The shape only discriminates if some record really MERGES the
			// reserved value with a valid one; assert that rather than assume
			// it. Which end it lands on follows argument order, so the two
			// lists between them cover both a first-entry-only and a
			// last-entry-only scan.
			var notFirst, notLast bool
			carrying := 0
			for i := range raw {
				m := raw[i].Match
				for j, v := range m {
					if v != "all" {
						continue
					}
					carrying++
					if tc.last && j != len(m)-1 || !tc.last && j != 0 {
						t.Errorf("%s: Match = %v; the reserved value must be %s on every record it matched",
							raw[i].ImportPath, m, map[bool]string{true: "last", false: "first"}[tc.last])
					}
					if len(m) < 2 {
						continue
					}
					if j > 0 {
						notFirst = true
					}
					if j < len(m)-1 {
						notLast = true
					}
				}
			}
			if carrying == 0 {
				t.Fatalf("no record carries the reserved value; the reserved pattern matched nothing (Match arrays: %v)", matchArrays(raw))
			}
			if !notFirst && !notLast {
				t.Fatalf("no record merges the reserved value with a valid pattern; this shape no longer discriminates (Match arrays: %v)", matchArrays(raw))
			}
			err = rejectMatchValues(raw)
			if err == nil {
				t.Fatalf("stage 2 accepted records whose Match merges a reserved value in non-first position")
			}
			wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule)
		})
	}
}

// TestStageTwoRefusesEveryIllustratedSpellingInBothOrders is stage 2's half
// of §11's "every rejected spelling in mixed position" for each spelling the
// row illustrates, beside a valid pattern in both argument orders, on the records
// `go list` reports: "stage 2 must also refuse ... the records go list
// reports for each order, whether or not stage 1 refused it first". The
// backslash form is the merged pair above. Each subtest also asserts that
// the valid neighbour matched a record, so that a case which lost its
// neighbour fails instead of running as the spelling alone.
//
// Every spelling but `tool` runs beside ./cmd/v on versioned. `tool` runs on tooldir, the fixture with a tool directive, beside its own
// ./cmd/app: measured with go1.27.1, example.com/toolmod/cmd/toolbin carries
// Match ["tool" "tool"] in both orders. On versioned, which declares no tool,
// `tool` matches no package, so no record carries it and stage 2 there has
// nothing to refuse; the test asserts that too, since it is why tooldir is
// used.
func TestStageTwoRefusesEveryIllustratedSpellingInBothOrders(t *testing.T) {
	runner := gotool.NewRunner(fixture(t, "versioned"), false).With("GOFLAGS=-mod=vendor", "GOWORK=off")
	for _, tc := range []struct {
		spelling, match string
		want            error
	}{
		{"all", "all", ErrReservedTarget},
		{"work", "work", ErrReservedTarget},
		{"all/", "all", ErrReservedTarget},
		{"...", "...", ErrUnanchoredTarget},
		{"...auth", "...auth", ErrUnanchoredTarget},
	} {
		for _, pats := range [][]string{{"./cmd/v", tc.spelling}, {tc.spelling, "./cmd/v"}} {
			t.Run(joinPatterns(pats), func(t *testing.T) {
				raw, err := runner.ListDeps(pats...)
				if err != nil {
					t.Fatalf("go list %v: %v", pats, err)
				}
				carrying, neighbour := 0, false
				for i := range raw {
					if slices.Contains(raw[i].Match, tc.match) {
						carrying++
					}
					if slices.Contains(raw[i].Match, "./cmd/v") {
						neighbour = true
					}
				}
				if !neighbour {
					t.Fatalf("./cmd/v matched no record; the case is the spelling alone (Match arrays: %v)", matchArrays(raw))
				}
				if carrying == 0 {
					t.Fatalf("no record carries %q; stage 2 would have nothing to refuse (Match arrays: %v)", tc.match, matchArrays(raw))
				}
				err = rejectMatchValues(raw)
				if err == nil {
					t.Fatalf("stage 2 accepted %d records, %d of them carrying %q", len(raw), carrying, tc.match)
				}
				wantClass(t, err, tc.want, ErrNoMatch, ErrNoModule)
			})
		}
	}

	for _, pats := range [][]string{{"./cmd/v", "tool"}, {"tool", "./cmd/v"}} {
		raw, err := runner.ListDeps(pats...)
		if err != nil {
			t.Fatalf("go list %v: %v", pats, err)
		}
		for i := range raw {
			if slices.Contains(raw[i].Match, "tool") {
				t.Errorf("versioned %v: %s carries tool; the case could run here", pats, raw[i].ImportPath)
			}
		}
	}

	tooled := gotool.NewRunner(fixture(t, "tooldir"), false).With("GOWORK=off")
	for _, pats := range [][]string{{"./cmd/app", "tool"}, {"tool", "./cmd/app"}} {
		t.Run("tooldir "+joinPatterns(pats), func(t *testing.T) {
			raw, err := tooled.ListDeps(pats...)
			if err != nil {
				t.Fatalf("go list %v: %v", pats, err)
			}
			carrying, neighbour := 0, false
			for i := range raw {
				if slices.Contains(raw[i].Match, "tool") {
					carrying++
				}
				if slices.Contains(raw[i].Match, "./cmd/app") {
					neighbour = true
				}
			}
			if !neighbour {
				t.Fatalf("./cmd/app matched no record on tooldir (Match arrays: %v)", matchArrays(raw))
			}
			if carrying == 0 {
				t.Fatalf("no record carries tool on tooldir (Match arrays: %v)", matchArrays(raw))
			}
			err = rejectMatchValues(raw)
			if err == nil {
				t.Fatalf("stage 2 accepted %d records, %d of them carrying tool", len(raw), carrying)
			}
			wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule)
			wantReservedNamed(t, err, "tool")
		})
	}
}

// TestStageOneNeverRefusesAValidTarget is the direction stage 1 may not fail
// in. It is allowed to MISS a rejection; nothing licenses it to refuse a
// target the anchor property accepts.
//
// Measured: `.\...` reports Match=["./..."] and `corp.example\...` reports
// Match=["corp.example/..."], both anchored and both valid. An earlier
// revision of this file rejected both as unanchored wildcards, because it
// split the first path element on `/` alone and the whole backslash string
// became one element. On Windows those are the native spellings.
func TestStageOneNeverRefusesAValidTarget(t *testing.T) {
	for _, p := range []string{
		"./...", "./cmd/v", "corp.example/...", "./vendor/...", "vendor/...",
		`.\...`, `.\cmd\v`, `corp.example\...`,
		"./", ".//", "./.", ".", "",
		"/abs/cmd/...", `C:\proj\cmd\...`,
	} {
		t.Run(p, func(t *testing.T) {
			if err := rejectPatterns([]string{p}); err != nil {
				t.Errorf("stage 1 refused a valid target: %v", err)
			}
		})
	}
}

// --- Fixture 8b, 6: what must keep working --------------------------------

func TestAnchoredTargetsNamingModulesAreAccepted(t *testing.T) {
	// 8b and the accepted half of 6. Nothing pinned these, and an
	// implementation special-casing the vendor directory as "the external
	// surface by another name" and refusing it passed every other fixture
	// while contradicting a decided behaviour.
	//
	// vendorplain is `versioned` without its .depmag.json: decided_by is
	// `target` only on a graph where no assertion matched, and in `versioned`
	// the classifier correctly records `assertion` instead.
	for _, tc := range []struct {
		pattern string
		matched []model.PackageID
	}{
		{"./vendor/...", []model.PackageID{"corp.example/auth", "corp.example/auth/jwt"}},
		{"corp.example/...", []model.PackageID{"corp.example/auth", "corp.example/auth/jwt"}},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			res := collectFixture(t, "vendorplain", Options{Patterns: []string{tc.pattern}})

			got := matchedSet(res)
			for _, want := range tc.matched {
				if !got[want] {
					t.Errorf("matched_packages missing %q; got %v", want, res.MatchedPackages)
				}
			}
			if len(res.MatchedPackages) != len(tc.matched) {
				t.Errorf("matched_packages = %v, want exactly %v", res.MatchedPackages, tc.matched)
			}

			var auth *model.Module
			for i := range res.Modules {
				if res.Modules[i].Path == "corp.example/auth" {
					auth = &res.Modules[i]
				}
			}
			if auth == nil {
				t.Fatalf("corp.example/auth is not in modules: %v", res.Modules)
			}
			if auth.Ownership != model.FirstParty || auth.DecidedBy != model.ByTarget {
				t.Errorf("corp.example/auth = %s/%s, want first-party/target: the user named the module",
					auth.Ownership, auth.DecidedBy)
			}
			for _, m := range res.Modules {
				if m.Ownership == model.External {
					t.Errorf("external surface must be empty under this target; found %s", m.Path)
				}
			}
		})
	}
}

func TestTheBareVendorFormIsUnresolvedNotRejected(t *testing.T) {
	// The pair for 8b. `vendor/...` is ANCHORED - its first element is the
	// literal `vendor` - and matches nothing, because Go's wildcards skip
	// vendor trees. So it is rule 5's case, and must not be reported as a
	// rule 1 rejection.
	err := collectErr(t, "vendorplain", "vendor/...")
	wantClass(t, err, ErrNoMatch, ErrReservedTarget, ErrUnanchoredTarget)
}

func TestACleanedPathToAReservedNameIsUnresolvedNotReserved(t *testing.T) {
	// The boundary paired with 5a, and it shows the check is on the cleaned
	// string rather than a substring search: `x/../all` cleans to `all` and
	// is reserved, but `./x/../all` cleans to the path `./all`, resolves to
	// nothing, and must fail rule 5's way with that pattern named.
	err := collectErr(t, "versioned", "./x/../all")
	wantClass(t, err, ErrNoMatch, ErrReservedTarget, ErrUnanchoredTarget)
	// "that pattern named" (§11): the diagnostic names ./x/../all as typed,
	// and nothing else.
	if want := ErrNoMatch.Error() + ": ./x/../all"; err.Error() != want {
		t.Errorf("diagnostic = %q, want %q", err.Error(), want)
	}
}

// --- Fixture 10, 13: rule 8 -----------------------------------------------

func TestTargetsWhoseMatchedPackagesOwnNoModuleAreRefusedOnThatAnchor(t *testing.T) {
	// 13 (standard library) and 10 (the synthetic file-argument package).
	//
	// Both exit 2 on main today, but through the matched-MODULES check, whose
	// diagnostic says "matches no package" - factually false for
	// ./cmd/v/main.go, which matched exactly one.
	for _, tc := range []struct{ name, pattern string }{
		{"stdlib", "fmt"},
		{"file argument", "./cmd/v/main.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := collectErr(t, "versioned", tc.pattern)
			wantClass(t, err, ErrNoModule, ErrNoMatch, ErrReservedTarget)
		})
	}
}

func TestANoModulePackageAmongValidOnesIsKeptNotFiltered(t *testing.T) {
	// The mirror for 13. A no-module package among the matched packages of an
	// otherwise valid target is neither an error nor filtered: it owns no
	// module and is not itself third-party surface (§4.3.1), and that is the
	// user's own naming, recorded as such.
	res := collectFixture(t, "versioned", Options{Patterns: []string{"fmt", "./cmd/v"}})
	got := matchedSet(res)
	for _, want := range []model.PackageID{"fmt", "example.com/vend/cmd/v"} {
		if !got[want] {
			t.Errorf("matched_packages missing %q; got %v", want, res.MatchedPackages)
		}
	}
}

// --- Fixture 1, 3, 11, 12: the matched set and rule 5 ----------------------

func TestMatchedIsNotTheSameAsDepended(t *testing.T) {
	// Fixture 1. The seed is the packages the target MATCHED, never every
	// package of the target's module and never every reachable first-party
	// package: a widened F0 moves the frontier outward and falsifies §3.4.
	res := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})

	want := model.PackageID("example.com/twotargets/cmd/alpha")
	if len(res.MatchedPackages) != 1 || res.MatchedPackages[0] != want {
		t.Fatalf("matched_packages = %v, want exactly [%s]", res.MatchedPackages, want)
	}
	// The dependencies are in the graph and not in the seed.
	inGraph := false
	for _, p := range res.Packages {
		if p.Path == "example.com/twotargets/internal/shared" {
			inGraph = true
		}
	}
	if !inGraph {
		t.Error("internal/shared must still be a reachable package")
	}
	if matchedSet(res)["example.com/twotargets/internal/shared"] {
		t.Error("internal/shared is only a dependency; it must not seed F0")
	}
}

func TestOverlappingPatternsSeedAPackageOnce(t *testing.T) {
	// Fixture 3, and rule 6's duplicate-tolerance. Measured,
	// `./... ./cmd/alpha` reports Match=["./...","./cmd/alpha"] on the one
	// package both matched, and `./cmd/alpha ./cmd/alpha` reports the pattern
	// twice - the provenance must tolerate duplicates rather than assume one
	// entry per pattern.
	for _, pats := range [][]string{
		{"./...", "./cmd/alpha"},
		{"./cmd/alpha", "./cmd/alpha"},
	} {
		t.Run(joinPatterns(pats), func(t *testing.T) {
			res := collectFixture(t, "twotargets", Options{Patterns: pats})
			seen := map[model.PackageID]int{}
			for _, id := range res.MatchedPackages {
				seen[id]++
			}
			for id, n := range seen {
				if n != 1 {
					t.Errorf("%s appears %d times in matched_packages; want once", id, n)
				}
			}
			if seen["example.com/twotargets/cmd/alpha"] == 0 {
				t.Errorf("cmd/alpha missing from %v", res.MatchedPackages)
			}
		})
	}
}

func TestPatternNormalisationDoesNotProduceFalseUnresolvedErrors(t *testing.T) {
	// Fixture 11. Pins the Clean-equivalence rule 6 declares; a future
	// divergence surfaces here as a test failure rather than as a user-facing
	// false "unresolved pattern" on a working target.
	for _, p := range []string{
		"./cmd/alpha", "./cmd/alpha/", ".//cmd/alpha",
		"./cmd/beta/../alpha", "./cmd/alpha/.", "./cmd/alpha///",
	} {
		t.Run(p, func(t *testing.T) {
			res := collectFixture(t, "twotargets", Options{Patterns: []string{p}})
			if !matchedSet(res)["example.com/twotargets/cmd/alpha"] {
				t.Errorf("%s did not resolve to cmd/alpha: %v", p, res.MatchedPackages)
			}
		})
	}
}

func TestTheDotSpecialCaseResolves(t *testing.T) {
	// Fixture 11's `.` half, which an earlier revision claimed to pin and did
	// not. Measured, `./`, `.//` and `./.` each yield Match=["."], the
	// leading `./` dropped, while `./a/` yields ["./a"] and keeps it. `.` is
	// the only form exercising that exception, so an implementation omitting
	// it passes every other form above and emits a false unresolved-pattern
	// error on `depmag ./`.
	//
	// matchednotreachable/dep is used because it has a package at its own
	// module root; it is not the only fixture that does.
	for _, p := range []string{".", "./", ".//", "./."} {
		t.Run(p, func(t *testing.T) {
			res := collectFixture(t, "matchednotreachable/dep", Options{Patterns: []string{p}})
			if !matchedSet(res)["example.com/dep"] {
				t.Errorf("%s did not resolve to example.com/dep: %v", p, res.MatchedPackages)
			}
		})
	}
}

// TestTheDotPatternDropsItsPrefixWhereOthersKeepIt is §11's "`./` yields
// `Match=["."]` with the prefix dropped while `./a/` keeps it, so the `.`
// exception is exercised". Two observations of one fact on each pattern: the
// Match value the toolchain reports, read from `go list` in the fixture
// directory, and the target Collect records, which is that Match value
// re-based to the analysis root (renderTarget) and here, the pattern being
// typed at the root, the value itself.
//
// No fixture has a package both at a module root and below it in the same
// module, so `./` runs on matchednotreachable/dep, which has a package at its
// module root, and `./cmd/alpha/` on twotargets, as the rows above already do.
func TestTheDotPatternDropsItsPrefixWhereOthersKeepIt(t *testing.T) {
	for _, tc := range []struct {
		fixture, pattern, match string
		pkg                     string
	}{
		{"matchednotreachable/dep", "./", ".", "example.com/dep"},
		{"twotargets", "./cmd/alpha/", "./cmd/alpha", "example.com/twotargets/cmd/alpha"},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			runner := gotool.NewRunner(fixture(t, tc.fixture), false).With("GOWORK=off")
			raw, err := runner.ListDeps(tc.pattern)
			if err != nil {
				t.Fatalf("go list %s: %v", tc.pattern, err)
			}
			found := false
			for i := range raw {
				if raw[i].ImportPath != tc.pkg {
					continue
				}
				found = true
				if !slices.Equal(raw[i].Match, []string{tc.match}) {
					t.Errorf("%s: Match = %q, want [%q]", tc.pkg, raw[i].Match, tc.match)
				}
			}
			if !found {
				t.Fatalf("go list %s reported no record for %s", tc.pattern, tc.pkg)
			}

			res := collectFixture(t, tc.fixture, Options{Patterns: []string{tc.pattern}})
			if !slices.Equal(res.Target, []string{tc.match}) {
				t.Errorf("target = %q, want [%q]", res.Target, tc.match)
			}
			if !slices.Equal(res.MatchedPackages, []model.PackageID{model.PackageID(tc.pkg)}) {
				t.Errorf("matched_packages = %v, want exactly [%s]", res.MatchedPackages, tc.pkg)
			}
		})
	}
}

func TestEveryPatternMustResolve(t *testing.T) {
	// Fixture 12. Measured, `go list ./cmd/... ./docs/...` warns and exits 0,
	// returning only cmd/alpha - so the wildcard-over-an-existing-directory
	// case is the one rule 5 must make fatal, and an implementation testing
	// only literal patterns will conclude the toolchain already does it.
	//
	// The diagnostic must name the pattern that contributed nothing, not the
	// whole target: on main today both patterns are printed as the target and
	// the analysis proceeds.
	err := collectErr(t, "twotargets", "./cmd/alpha", "./docs/...")
	wantClass(t, err, ErrNoMatch, ErrReservedTarget, ErrNoModule)
	if got := err.Error(); !contains(got, "./docs/...") {
		t.Errorf("diagnostic %q does not name the unresolved pattern", got)
	}
	if contains(err.Error(), "./cmd/alpha") {
		t.Errorf("diagnostic %q names a pattern that DID resolve", err.Error())
	}

	// The mirror: two patterns that both resolve must still succeed.
	res := collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha", "./internal/..."}})
	if !matchedSet(res)["example.com/twotargets/internal/shared"] {
		t.Errorf("the valid multi-pattern target lost a package: %v", res.MatchedPackages)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// --- Fixture 2: multi-pattern across modules ------------------------------

func TestMultiPatternAcrossModulesUnionsTheSeed(t *testing.T) {
	// Fixture 2. Both owning modules become first-party, and the second one
	// must arrive through Match rather than through workspace membership -
	// which is the Main-equivalence §4.3.1 exists to forbid.
	for _, pats := range [][]string{
		{"./...", "../sibling/..."},
		{"../sibling/...", "./..."},
	} {
		t.Run(joinPatterns(pats), func(t *testing.T) {
			res := collectFixture(t, "workspace/app", Options{Patterns: pats})
			first := map[string]bool{}
			for _, m := range res.Modules {
				if m.Ownership == model.FirstParty {
					first[string(m.Path)] = true
					if m.DecidedBy != model.ByTarget {
						t.Errorf("%s decided_by = %s, want target", m.Path, m.DecidedBy)
					}
				}
			}
			for _, want := range []string{"example.com/ws/app", "example.com/ws/sibling"} {
				if !first[want] {
					t.Errorf("%s is not first-party; modules: %v", want, res.Modules)
				}
			}

			// §11's "two patterns into different modules": matched_packages
			// is the union of what each pattern matches alone, in canonical
			// package order (§8). Exact, so a lost, added or reordered
			// entry fails. The two resolutions are disjoint, which is why
			// "deduplicated" asks nothing here (owner's ruling of
			// 2026-09-27, gap batch 1: 4b).
			var union []model.PackageID
			for _, p := range pats {
				alone := collectFixture(t, "workspace/app", Options{Patterns: []string{p}})
				union = append(union, alone.MatchedPackages...)
			}
			slices.Sort(union)
			want := []model.PackageID{"example.com/ws/app/cmd/app", "example.com/ws/sibling"}
			if !slices.Equal(union, want) {
				t.Fatalf("the patterns alone match %v together, want %v; the fixture changed", union, want)
			}
			if !slices.Equal(res.MatchedPackages, want) {
				t.Errorf("matched_packages = %v, want exactly %v", res.MatchedPackages, want)
			}
		})
	}
}

// --- Rule 9: the invariant ------------------------------------------------

func TestMatchedPackagesIsNeverEmptyInASuccessfulResult(t *testing.T) {
	// Rule 9. An assertable runtime invariant alongside REACH = LOST + SHARED
	// (§3.4), not a formatting convention: an empty matched_packages is a
	// defect, not a value.
	for _, tc := range []struct{ fixture, pattern string }{
		{"versioned", "./..."},
		{"vendorplain", "./vendor/..."},
		{"twotargets", "./cmd/alpha"},
		{"matchednotreachable/dep", "."},
	} {
		t.Run(tc.fixture+" "+tc.pattern, func(t *testing.T) {
			res := collectFixture(t, tc.fixture, Options{Patterns: []string{tc.pattern}})
			if len(res.MatchedPackages) == 0 {
				t.Error("matched_packages is empty in a successful result")
			}
		})
	}
}

// matchArrays renders the Match arrays of every record that has one, so a
// fixture that stops discriminating says why rather than just failing.
func matchArrays(raw []gotool.RawPackage) [][]string {
	var out [][]string
	for i := range raw {
		if len(raw[i].Match) > 0 {
			out = append(out, raw[i].Match)
		}
	}
	return out
}

// §8 requires matched_packages "in canonical package order", and §11 row 2
// states it as part of the multi-pattern invariant. Reversing the comparator
// in matchedPackages left every other test in this package green, so the
// stated invariant was not executed anywhere.
//
// Order is asserted over a target whose matched set spans a base package and
// its test variant, because that is where the ordering is least obvious: the
// bracketed variant sorts after its base bytewise, which is the same
// comparator model.SortIDs uses.
func TestMatchedPackagesAreInCanonicalOrder(t *testing.T) {
	for _, tc := range []struct {
		fixture  string
		patterns []string
		flags    buildctx.Flags
	}{
		{"twotargets", []string{"./..."}, buildctx.Flags{}},
		{"versioned", []string{"./...", "./vendor/..."}, buildctx.Flags{}},
		{"testseeds/app", []string{"./..."}, buildctx.Flags{Tests: "include"}},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			res := collectFixture(t, tc.fixture, Options{Patterns: tc.patterns, Flags: tc.flags})
			if len(res.MatchedPackages) < 2 {
				t.Fatalf("need at least two entries to assert an order; got %v", res.MatchedPackages)
			}
			for i := 1; i < len(res.MatchedPackages); i++ {
				if !(res.MatchedPackages[i-1] < res.MatchedPackages[i]) {
					t.Errorf("matched_packages not in ascending canonical order at %d: %q then %q\nfull: %v",
						i, res.MatchedPackages[i-1], res.MatchedPackages[i], res.MatchedPackages)
				}
			}
		})
	}
}

// The zero-match diagnostic must name the pattern that contributed nothing,
// and must NOT name one that resolved (§4.3.1).
//
// TestEveryPatternMustResolve covers the wildcard-over-an-existing-directory
// case, which `go list` warns about while exiting 0 - so the records survive
// and rule 5 can identify the culprit from them. These rows are the other
// shape: a literal or missing directory makes `go list` fail for the WHOLE
// invocation, so no records exist and the culprit has to be established some
// other way. Before this, all three named every pattern including the ones
// that resolved.
func TestTheZeroMatchDiagnosticNamesOnlyTheFailingPattern(t *testing.T) {
	for _, tc := range []struct {
		patterns []string
		want     string
	}{
		{[]string{"./cmd/alpha", "./nosuch"}, "./nosuch"},
		{[]string{"./cmd/alpha", "./nosuch/..."}, "./nosuch/..."},
		{[]string{"./cmd/alpha", "./docs/..."}, "./docs/..."},
		{[]string{"./nosuch", "./cmd/alpha"}, "./nosuch"},
	} {
		t.Run(joinPatterns(tc.patterns), func(t *testing.T) {
			err := collectErr(t, "twotargets", tc.patterns...)
			wantClass(t, err, ErrNoMatch, ErrReservedTarget, ErrUnanchoredTarget, ErrNoModule)
			if !contains(err.Error(), tc.want) {
				t.Errorf("diagnostic %q does not name %q", err, tc.want)
			}
			if contains(err.Error(), "./cmd/alpha") {
				t.Errorf("diagnostic %q names ./cmd/alpha, which resolved", err)
			}
		})
	}
}

// TestTargetIsSortedAndDeduplicatedAndTheTypedPatternsAreKept is the owner's
// ruling of 2026-10-15 (PENDING-DECISIONS.md O13): after §9.4 renders each
// pattern, `target` is sorted in byte order with repeats removed, because it
// is part of result identity (§8.4) and the order or repetition of typed
// patterns does not change the analysis. What was typed is kept for the
// printed command (D30), which CommandTarget renders, in typed order with any
// repeat.
//
// Typed from workoutside/app. The analysis root is workoutside, which holds
// the go.work, so ./... and ../app/... both render as ./app/... and
// ../sib/... as ./sib/... (§9.4). The spellings are typed in the reverse of
// byte order, with a byte-identical repeat, and with two patterns that differ
// as typed but render alike, typed apart: only removing repeats after sorting
// the rendered entries gives the last one a single ./app/... entry. Each
// spelling records the same target and analyses the same graph.
//
// Collect is given a copy of what was typed, so that a Collect reordering
// its caller's slice in place cannot also reorder the expectation.
func TestTargetIsSortedAndDeduplicatedAndTheTypedPatternsAreKept(t *testing.T) {
	dir := filepath.Join(fixture(t, "workoutside"), "app")
	want := []string{"./app/...", "./sib/..."}
	var first *Result
	for _, typed := range [][]string{
		{"./...", "../sib/..."},
		{"../sib/...", "./..."},
		{"../sib/...", "./...", "../sib/...", "./..."},
		{"../app/...", "../sib/...", "./..."},
	} {
		res, err := Collect(Options{Dir: dir, Patterns: slices.Clone(typed)})
		if err != nil {
			t.Fatalf("%v: %v", typed, err)
		}
		if !slices.Equal(res.Target, want) {
			t.Errorf("%v: target %q, want %q", typed, res.Target, want)
		}
		if got, ok := res.CommandTarget(); !ok || !slices.Equal(got, typed) {
			t.Errorf("%v: CommandTarget = %q (ok %v), want what was typed", typed, got, ok)
		}
		if first == nil {
			first = res
			continue
		}
		if !slices.Equal(res.MatchedPackages, first.MatchedPackages) {
			t.Errorf("%v: matched_packages %q, want %q", typed, res.MatchedPackages, first.MatchedPackages)
		}
		if !reflect.DeepEqual(res.Packages, first.Packages) || !reflect.DeepEqual(res.Modules, first.Modules) {
			t.Errorf("%v: analysed a different graph from %v", typed, first.invoked.patterns)
		}
	}
}

// TestTargetSortsInByteOrderNotPathOrder is §11's "`go.work` workspace, target
// spanning two modules" where its byte-order clause discriminates: "one entry
// per distinct rendered string in byte order". byteorder is a pure workspace of
// three members: directory a/b holds module example.com/bo/first, a-b holds
// example.com/bo/second, and lib example.com/bo/lib, which first imports.
// go.work uses them in that order. Typed from the workspace root, ./a/b/...
// and ./a-b/... each match one package of a different member. In byte order
// ./a-b/... comes first, since '-' (0x2d) sorts before '/' (0x2f); in
// path-component order, `a` before `a-b`, in matched-package and
// owning-module order, first before second, and in go.work use order,
// ./a/b/... does. The first spelling is typed in path-component order, so a
// renderer that kept argument order, compared path elements, or ordered
// entries by the packages or modules they match would fail. Its reversal and
// a repeat are the same analysis: the same matched packages and graph. The
// other members stay as the row requires: both owning modules first-party
// decided_by target, lib in the graph and local decided_by workspace-member.
func TestTargetSortsInByteOrderNotPathOrder(t *testing.T) {
	dir := fixture(t, "byteorder")
	want := []string{"./a-b/...", "./a/b/..."}
	owning := []string{"example.com/bo/first", "example.com/bo/second"}
	var first *Result
	for _, typed := range [][]string{
		{"./a/b/...", "./a-b/..."},
		{"./a-b/...", "./a/b/..."},
		{"./a/b/...", "./a-b/...", "./a/b/...", "./a-b/..."},
	} {
		res, err := Collect(Options{Dir: dir, Patterns: slices.Clone(typed)})
		if err != nil {
			t.Fatalf("%v: %v", typed, err)
		}
		if !res.Context.InWorkspace() {
			t.Fatalf("%v: byteorder is not analysed in workspace mode; the case measures nothing", typed)
		}
		if !slices.Equal(res.Target, want) {
			t.Errorf("%v: target %q, want %q", typed, res.Target, want)
		}
		if got, ok := res.CommandTarget(); !ok || !slices.Equal(got, typed) {
			t.Errorf("%v: CommandTarget = %q (ok %v), want what was typed", typed, got, ok)
		}
		classes := map[string]model.Module{}
		for _, m := range res.Modules {
			classes[m.Path] = m
			if m.Ownership == model.FirstParty && !slices.Contains(owning, m.Path) {
				t.Errorf("%v: %s is first-party too; want exactly %v", typed, m.Path, owning)
			}
		}
		for _, m := range owning {
			if c := classes[m]; c.Ownership != model.FirstParty || c.DecidedBy != model.ByTarget {
				t.Errorf("%v: %s = %s decided_by %s, want first-party decided_by target", typed, m, c.Ownership, c.DecidedBy)
			}
		}
		if lib, ok := classes["example.com/bo/lib"]; !ok {
			t.Errorf("%v: the third member example.com/bo/lib is not in the graph", typed)
		} else if lib.Ownership != model.Local || lib.DecidedBy != model.ByWorkspaceMember {
			t.Errorf("%v: example.com/bo/lib = %s decided_by %s, want local decided_by workspace-member", typed, lib.Ownership, lib.DecidedBy)
		}
		if first == nil {
			first = res
			if want := []model.PackageID{"example.com/bo/first", "example.com/bo/second"}; !slices.Equal(res.MatchedPackages, want) {
				t.Errorf("matched_packages %q, want %q", res.MatchedPackages, want)
			}
			continue
		}
		if !slices.Equal(res.MatchedPackages, first.MatchedPackages) {
			t.Errorf("%v: matched_packages %q, want %q", typed, res.MatchedPackages, first.MatchedPackages)
		}
		if !reflect.DeepEqual(res.Packages, first.Packages) || !reflect.DeepEqual(res.Modules, first.Modules) {
			t.Errorf("%v: analysed a different graph from %v", typed, first.invoked.patterns)
		}
	}
}
