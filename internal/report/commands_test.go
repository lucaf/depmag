package report

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
)

func surfaceOf(t *testing.T, dir string, patterns ...string) string {
	t.Helper()
	var b bytes.Buffer
	mustSurface(t, &b, collectTarget(t, dir, patterns))
	return b.String()
}

func impactOf(t *testing.T, dir, root string, patterns ...string) (string, error) {
	t.Helper()
	var b bytes.Buffer
	err := Impact(&b, renderProducer, collectTarget(t, dir, patterns), root)
	return b.String(), err
}

// rootOrder reads the direct-root column out of a rendered table, so ordering
// is asserted on what the table shows rather than on the slice behind it.
func rootOrder(out string) []string {
	lines := strings.Split(out, "\n")
	var order []string
	for i, l := range lines {
		if !strings.Contains(l, "DIRECT ROOT") || !strings.Contains(l, "LOST") {
			continue
		}
		for _, row := range lines[i+1:] {
			if strings.TrimSpace(row) == "" {
				break
			}
			order = append(order, strings.Fields(row)[0])
		}
	}
	return order
}

// TestSurfaceOrdersByLostThenFullThenPath is §6.2's default ordering:
//
//  1. LOST descending
//  2. FULL descending
//  3. root path ascending
//
// Three fixtures, one per key, because a table sorted by the wrong key alone
// still comes out right on a fixture where the keys agree.
//
// Measured on the fixtures at the commit that added this test:
// edgeremoval has LOST 1 for corp.example/b and 0 for corp.example/a, so key 1
// alone decides and it inverts the alphabetical order - which is what makes it
// a test of key 1 rather than of key 3. partialmodule has FULL 2 for
// corp.example/a and 1 for corp.example/b with LOST 3 and 2, so keys 1 and 2
// agree there. sharedmodule ties on both LOST (2, 2) and FULL (1, 1), leaving
// key 3 as the only one that can decide.
func TestSurfaceOrdersByLostThenFullThenPath(t *testing.T) {
	for _, tc := range []struct {
		dir, pattern string
		want         []string
		why          string
	}{
		{"edgeremoval", "./cmd/app",
			[]string{"corp.example/b", "corp.example/a"},
			"LOST descending, against alphabetical order"},
		{"partialmodule", "./cmd/app",
			[]string{"corp.example/a", "corp.example/b"},
			"LOST descending"},
		{"sharedmodule", "./cmd/app",
			[]string{"corp.example/a", "corp.example/b"},
			"root path ascending, both other keys tied"},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			out := surfaceOf(t, tc.dir, tc.pattern)
			got := rootOrder(out)
			if len(got) != len(tc.want) {
				t.Fatalf("%d rows, want %d (%s):\n%s", len(got), len(tc.want), tc.why, out)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("row order %v, want %v (%s, §6.2):\n%s", got, tc.want, tc.why, out)
				}
			}
		})
	}
}

// TestRootSurvivingItsOwnRemovalIsReportedNotAnError is §3.3: "After edge
// removal, X may still be reachable through another root. This is a correct
// and informative result, not an error condition. It must be reported
// explicitly."
//
// testdata/edgeremoval's corp.example/a is the shape §7.1 exists for as well:
// LOST 0, which is the correct answer to "what happens if I cut the direct
// import today" and is easily misread as "this dependency is free". It is not
// free; it is currently paid for by corp.example/b.
func TestRootSurvivingItsOwnRemovalIsReportedNotAnError(t *testing.T) {
	out, err := impactOf(t, "edgeremoval", "corp.example/a", "./cmd/app")
	if err != nil {
		t.Fatalf("a root surviving its own removal must not be an error (§3.3): %v", err)
	}
	for _, want := range []string{
		"Root module still reachable",
		"yes",
		"Still reachable through",
		"corp.example/b",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("§3.3 requires this reported explicitly; %q missing:\n%s", want, out)
		}
	}
	// §7.1's partition, on the screen that shows the LOST 0.
	for _, want := range []string{"Packages lost", "Reachable packages", "Retained"} {
		if !strings.Contains(out, want) {
			t.Errorf("§7.1: LOST 0 shown without its partition; %q missing:\n%s", want, out)
		}
	}
}

// TestEmptySurfaceIsStatedNotImplied is principle 22's "checked, and there was
// nothing" for the case where the ranking has no rows at all.
//
// twotargets reaches no external package, so a reader seeing a blank where a
// table would be cannot tell an empty result from a renderer that failed.
func TestEmptySurfaceIsStatedNotImplied(t *testing.T) {
	out := surfaceOf(t, "twotargets", "./cmd/alpha")
	for _, want := range []string{
		"Direct roots",
		"none",
		"no external package at all",
		"Checked, and there was nothing",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("an empty ranking must be stated; %q missing:\n%s", want, out)
		}
	}
	if strings.Contains(out, "DIRECT ROOT") {
		t.Errorf("a table header with no rows under it:\n%s", out)
	}
}

// TestOwnerlessTargetStillRanksWhatItCanAndSaysWhatItCannot is §4.8's Rules:
// "when it is false, `surface` still runs, still ranks the roots it can
// attribute, and states on the same screen how much surface it could not".
//
// testdata/ownerless supplies the state: attribution incomplete, two ownerless
// packages behind example.com/ol/tools, and zero direct roots - so the "roots
// it can attribute" is the empty set, and the empty ranking must not read like
// the empty ranking of a target with no surface at all.
func TestOwnerlessTargetStillRanksWhatItCanAndSaysWhatItCannot(t *testing.T) {
	out := surfaceOf(t, "ownerless/app", "./cmd/app")
	for _, want := range []string{
		"INCOMPLETE",
		"Unresolved local boundaries",
		"example.com/ol/tools",
		"Ownerless external packages",
		"Resolve ownership in .depmag.json",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("§4.8 requires this on the same screen; %q missing:\n%s", want, out)
		}
	}
	// The two empty-ranking messages must be distinguishable: this target HAS
	// external surface, it simply has no root that owns any of it.
	if strings.Contains(out, "no external package at all") {
		t.Errorf("ownerless surface reported as no surface at all (§4.8):\n%s", out)
	}
	// §4.8's Rules again: the identity is not asserted, and the report says
	// which clause refused.
	if !strings.Contains(out, "attribution is incomplete") {
		t.Errorf("the §3.4 identity guard does not name the refusing clause (§4.8):\n%s", out)
	}
}

// TestImpactRedirectsAReachableNonRoot is §6.3: "`impact` accepts direct roots
// only", and for a reachable module that is not one it prints the redirect.
// "Overloading indirect subjects into `impact` would conflate two different
// questions."
//
// testdata/edgeremoval's corp.example/c is reachable through corp.example/b
// and is a direct root of nothing.
func TestImpactRedirectsAReachableNonRoot(t *testing.T) {
	out, err := impactOf(t, "edgeremoval", "corp.example/c", "./cmd/app")
	if err == nil {
		t.Fatalf("impact answered for a non-root subject:\n%s", out)
	}
	if out != "" {
		t.Errorf("a redirected subject must not also print a result:\n%s", out)
	}
	for _, want := range []string{
		"is reachable but is not a direct root",
		"No package of the first-party code your target reaches on its own imports it directly.",
		// corp.example/c is also a package path, so the bare name is ambiguous
		// to `who` and the hint must name the kind (cmd/depmag's
		// TestImpactHintRunsAsPrinted runs it).
		"Use: depmag who --goos=",
		"--module ./cmd/app corp.example/c",
	} {
		if !strings.Contains(flatten(err.Error()), want) {
			t.Errorf("§6.3's redirect is missing %q: %v", want, err)
		}
	}
}

// TestImpactNotARootSentenceIsAboutF0 is the redirect's reason on the graph
// where the wrong wording would be false. Under testdata/reentry ./cmd/reentry,
// example.com/re/f is first-party but OUTSIDE F0 and imports corp.example/y,
// whose module is not a direct root there. "No first-party package imports
// it directly" would be false; the sentence is about the first-party code the
// target reaches on its own, F0, and is true.
func TestImpactNotARootSentenceIsAboutF0(t *testing.T) {
	res := collectTarget(t, "reentry", []string{"./cmd/reentry"})
	importedByFirstParty := false
	for _, p := range res.Packages {
		if p.ID == "example.com/re/f" && slices.Contains(p.Imports, "corp.example/y") {
			importedByFirstParty = !res.FirstPartyClosure()["example.com/re/f"]
		}
	}
	if !importedByFirstParty {
		t.Fatal("fixture drifted: example.com/re/f no longer imports corp.example/y from outside F0")
	}
	var b bytes.Buffer
	err := Impact(&b, renderProducer, res, "corp.example/y")
	if err == nil {
		t.Fatalf("corp.example/y answered as a direct root:\n%s", b.String())
	}
	for _, want := range []string{
		"No package of the first-party code your target reaches on its own imports it directly.",
		"--module ./cmd/reentry corp.example/y",
	} {
		if !strings.Contains(flatten(err.Error()), want) {
			t.Errorf("missing %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "your own code") {
		t.Errorf("the reason is stated as \"your own code\", which re/f contradicts: %v", err)
	}
}

// TestImpactNamesTheImporterColumn: the Direct import edges block's left
// column is the importing package, and the header says so, because `who`
// sends a direct-root subject to this block to learn which packages import it.
func TestImpactNamesTheImporterColumn(t *testing.T) {
	out, err := impactOf(t, "edgeremoval", "corp.example/a", "./cmd/app")
	if err != nil {
		t.Fatal(err)
	}
	want := "IMPORTING PACKAGE -> PACKAGE OF corp.example/a\n    example.com/er/cmd/app -> corp.example/a\n"
	if !strings.Contains(out, want) {
		t.Errorf("the Direct import edges block does not name its importer column:\n%s", out)
	}
}

// TestImpactSaysWhatItCheckedForAnUnmatchedSubject keeps the redirect from
// becoming the answer to every unknown string, and keeps the alternative from
// asserting more than notADirectRoot measured.
//
// The message this replaced said "%s is not reachable from %s". It was built
// from Owners united with OwnerlessPackages, which is the EXTERNAL projection
// of Reachable(T, G) and nothing else, so it said that of every first-party
// module, every unclassified `local` module and every standard-library
// package. Measured at ac0a593 on internal/collect/testdata/localboundary/app,
// all three printing "is not reachable from ./cmd/app": example.com/lb/tools,
// which cmd/app/main.go imports directly; example.com/lb/app, the target's own
// module; and example.com/lb/app/cmd/app, the matched seed package itself.
func TestImpactSaysWhatItCheckedForAnUnmatchedSubject(t *testing.T) {
	_, err := impactOf(t, "edgeremoval", "example.com/absent", "./cmd/app")
	if err == nil {
		t.Fatal("impact answered for a subject the target does not match")
	}
	for _, want := range []string{
		"is not a direct root of",
		"not among the external packages or modules",
		"were not checked",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the diagnostic is missing %q: %v", want, err)
		}
	}
	if strings.Contains(err.Error(), "depmag who") {
		t.Errorf("an unmatched subject must not be redirected to `who`: %v", err)
	}
}

// TestImpactDoesNotCallALocalOrFirstPartySubjectUnreachable is the same rule
// on the fixture that exhibits it, and is the regression guard for the
// message above.
//
// localboundary/app's cmd/app/main.go imports example.com/lb/tools directly;
// example.com/lb/app is the target's own module; example.com/lb/app/cmd/app is
// the matched seed. None of the three is in the external projection, and none
// of them may be described as unreachable. The two modules are reachable
// modules that are not direct roots, so §6.3's redirect applies to them
// whatever their class (DEFECTS.md D18): each names its class and redirects
// to `who --module`. The package is not a module, so it keeps the final
// branch, which states what it checked and prints no command.
func TestImpactDoesNotCallALocalOrFirstPartySubjectUnreachable(t *testing.T) {
	for _, c := range []struct{ subject, class string }{
		{"example.com/lb/tools", "local"},
		{"example.com/lb/app", "first-party"},
		{"example.com/lb/app/cmd/app", ""},
	} {
		_, err := impactOf(t, "localboundary/app", c.subject, "./cmd/app")
		if err == nil {
			t.Fatalf("%s: impact answered for a subject that is not a direct root", c.subject)
		}
		msg := flatten(err.Error())
		if strings.Contains(msg, "not reachable") {
			t.Errorf("%s: the diagnostic asserts unreachability it did not check: %v", c.subject, err)
		}
		if c.class == "" {
			if !strings.Contains(msg, "is not a direct root of") {
				t.Errorf("%s: the diagnostic does not say what it did establish: %v", c.subject, err)
			}
			if strings.Contains(msg, "depmag who") {
				t.Errorf("%s: a package that is not a module is redirected to `who --module`: %v", c.subject, err)
			}
			continue
		}
		for _, want := range []string{
			c.subject + " is reachable but is not a direct root for ",
			"classified `" + c.class + "`",
			"--module ./cmd/app " + c.subject,
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("%s: the redirect is missing %q: %v", c.subject, want, err)
			}
		}
	}
}

// TestModuleAccountingKeepsBothQuantities is §3.5: "Two distinct module
// quantities must both be reported. Collapsing them loses information."
//
// testdata/partialmodule is §11.3's fixture and is built so the two differ:
// measured at the commit that added this test, impact(corp.example/a) has 3
// affected modules and 2 fully removed. A screen showing one number would
// satisfy a test written against a fixture where they agree.
func TestModuleAccountingKeepsBothQuantities(t *testing.T) {
	out, err := impactOf(t, "partialmodule", "corp.example/a", "./cmd/app")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Affected modules", "Modules fully removed"} {
		if !strings.Contains(out, want) {
			t.Errorf("§3.5 requires both quantities; %q missing:\n%s", want, out)
		}
	}
	if !hasFigure(out, "Affected modules", 3) {
		t.Errorf("want 3 affected modules:\n%s", out)
	}
	if !hasFigure(out, "Modules fully removed", 2) {
		t.Errorf("want 2 fully removed modules:\n%s", out)
	}
	// §3.5's terminology: "unique modules" is not a metric name here, and
	// "unique"/"sole-owned" is reserved for ownership cardinality 1.
	if strings.Contains(out, "unique module") {
		t.Errorf("§3.5 forbids 'unique modules' as a metric name:\n%s", out)
	}
	// Per-module BEFORE/AFTER, which is what makes "affected but not fully
	// removed" readable rather than merely counted.
	if !strings.Contains(out, "BEFORE") || !strings.Contains(out, "FULLY REMOVED") {
		t.Errorf("the per-module accounting is not shown:\n%s", out)
	}
}

// TestTheTableKeepsItsColumnsApart is the same rule in the surface table. Its
// two shapes are printed by a line each, and for each shape every two columns
// differ in some row here, so that neither can print the other's figure.
//
// On partialmodule, corp.example/y keeps one of its two packages under either
// root, so it is in AFF and not in FULL. On deadf0, corp.example/r loses all of
// its own 19 packages and keeps corp.example/y through corp.example/s, so it is
// itself the one module affected, and fully removed.
//
// impactlocal's table splits what is retained: corp.example/x loses x/xa and
// keeps x/xb through the local module and x/xc through corp.example/y, so x is
// affected and not fully removed. There LOST, RETAINED and AFF are 1 in both
// rows. In a copy whose corp.example/y imports nothing, x loses x/xc too, and
// nothing is retained by another root.
func TestTheTableKeepsItsColumnsApart(t *testing.T) {
	alone := t.TempDir()
	if err := os.CopyFS(alone, os.DirFS(filepath.Join("..", "collect", "testdata", "impactlocal"))); err != nil {
		t.Fatal(err)
	}
	y := filepath.Join(alone, "vendor", "corp.example", "y", "y.go")
	if err := os.Chmod(y, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(y, []byte("package y\n\nfunc F() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	yAlone, err := collect.Collect(collect.Options{Dir: filepath.Join(alone, "app"), Patterns: []string{"./cmd/app"}})
	if err != nil {
		t.Fatal(err)
	}
	whole := []string{"REACH", "LOST", "SHARED", "AFF", "FULL"}
	split := []string{"REACH", "LOST", "RETAINED", "VIA-LOCAL", "AFF", "FULL"}
	for _, tc := range []struct {
		name    string
		res     *collect.Result
		columns []string
		rows    map[string][]int
	}{
		{"partialmodule", collectTarget(t, "partialmodule", []string{"./cmd/app"}), whole, map[string][]int{
			"corp.example/a": {3, 3, 0, 3, 2},
			"corp.example/b": {2, 2, 0, 2, 1},
		}},
		{"deadf0", collectTarget(t, "deadf0", []string{"./cmd/app"}), whole, map[string][]int{
			"corp.example/r": {20, 19, 1, 1, 1},
			"corp.example/s": {2, 1, 1, 1, 1},
		}},
		{"impactlocal", collectTarget(t, "impactlocal/app", []string{"./cmd/app"}), split, map[string][]int{
			"corp.example/x": {3, 1, 1, 1, 1, 0},
			"corp.example/y": {2, 1, 1, 0, 1, 1},
		}},
		{"impactlocal, y alone", yAlone, split, map[string][]int{
			"corp.example/x": {3, 2, 0, 1, 1, 0},
			"corp.example/y": {1, 1, 0, 0, 1, 1},
		}},
	} {
		out := renderSurface(t, tc.res)
		header := "DIRECT ROOT " + strings.Join(tc.columns, " ")
		if !slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool {
			return strings.Join(strings.Fields(l), " ") == header
		}) {
			t.Errorf("%s: no table headed %q:\n%s", tc.name, header, out)
		}
		_, figs := tableRows(t, out, tc.res)
		for root, want := range tc.rows {
			if !equalInts(figs[root], want) {
				t.Errorf("%s, %s: %v = %v, want %v", tc.name, root, tc.columns, figs[root], want)
			}
		}
	}
}

func hasFigure(out, label string, want int) bool {
	for _, l := range strings.Split(out, "\n") {
		if !strings.Contains(l, label) {
			continue
		}
		f := strings.Fields(l)
		if len(f) > 0 && f[len(f)-1] == strconv.Itoa(want) {
			return true
		}
	}
	return false
}

// TestStdlibContributesToNoThirdPartyMetric is §5.1: standard-library packages
// "are excluded from all third-party metrics", and "An optional summary line
// may report the count".
//
// testdata/twotargets reaches 61 standard packages and no external package at
// all, so a surface count that admitted stdlib could not read zero.
func TestStdlibContributesToNoThirdPartyMetric(t *testing.T) {
	res := collectTarget(t, "twotargets", []string{"./cmd/alpha"})
	if res.Counts.StandardPackages == 0 {
		t.Fatal("fixture drifted: the target reaches no standard package, so this measures nothing")
	}
	var b bytes.Buffer
	mustSurface(t, &b, res)
	out := b.String()

	if res.TargetIdentity().DistinctExternalPackages != 0 {
		t.Fatalf("fixture drifted: %d external packages, want 0",
			res.TargetIdentity().DistinctExternalPackages)
	}
	if !hasFigure(out, "external packages:", 0) {
		t.Errorf("stdlib leaked into the external package count (§5.1):\n%s", out)
	}
	if !hasFigure(out, "external modules:", 0) {
		t.Errorf("stdlib leaked into the external module count (§5.1):\n%s", out)
	}
	// The permitted line, and the disclaimer that keeps it from being read as
	// a fourth surface figure.
	if !strings.Contains(out, "stdlib packages loaded") {
		t.Errorf("§5.1's optional count line is missing:\n%s", out)
	}
	if !strings.Contains(out, "not third-party surface") {
		t.Errorf("the stdlib line does not say it is excluded (§5.1):\n%s", out)
	}
	// The label names the set the number is counted over. §5.1's illustrative
	// line reads "stdlib packages reachable", and Counts.StandardPackages is
	// not that: internal/collect's build() increments it over every record the
	// load returned. Measured at this commit on
	// internal/collect/testdata/testseeds/app ./a under --tests=include, the
	// line prints 121 while the standard packages of Reachable(T, G_test)
	// number 70; on testdata/reentry ./cmd/direct under exclude it prints 28
	// against 0. Two differently-scoped answers to one question on one screen
	// is what §8.1 forbids, so the label was moved to the number rather than
	// the number to the label - the second needs a stdlib projection of
	// Reachable(T, G) that collect.Result does not store.
	if strings.Contains(out, "stdlib packages reachable") {
		t.Errorf("the stdlib line claims a reachability scope Counts.StandardPackages "+
			"is not counted over (§5.1, §8.1):\n%s", out)
	}
}

// TestExternalModuleCountIsPinnedAtANonZeroValue is the regression guard
// model.TargetIdentity.DistinctExternalModules did not have.
//
// Measured at ac0a593: `grep -rn "DistinctExternalModules" internal cmd`
// returned six hits and none in a _test.go, and the only assertion touching
// the rendered figure was TestStdlibContributesToNoThirdPartyMetric's
// hasFigure(out, "external modules:", 0) - the zero case. Replacing the
// measurement with a constant 0 left the whole suite green.
//
// ownerless/app is the fixture that separates the two header figures: two
// external packages in one external module, so a rendering that showed the
// package count under both labels, or a measurement hardcoded to zero, is
// visible here. internal/reach's
// TestImpactDistinctExternalModulesIsRestrictedToReachablePackages pins the
// scope of the count; this pins that the screen shows it.
func TestExternalModuleCountIsPinnedAtANonZeroValue(t *testing.T) {
	res := collectTarget(t, "ownerless/app", []string{"./cmd/app"})
	id := res.TargetIdentity()
	if id.DistinctExternalPackages != 2 || id.DistinctExternalModules != 1 {
		t.Fatalf("fixture drifted: %d external packages in %d external modules, want 2 in 1; "+
			"this test needs the two figures to differ and both to be non-zero",
			id.DistinctExternalPackages, id.DistinctExternalModules)
	}
	var b bytes.Buffer
	mustSurface(t, &b, res)
	out := b.String()
	if !hasFigure(out, "external packages:", 2) {
		t.Errorf("the external package count is not 2 on the screen:\n%s", out)
	}
	if !hasFigure(out, "external modules:", 1) {
		t.Errorf("the external module count is not 1 on the screen:\n%s", out)
	}
}
