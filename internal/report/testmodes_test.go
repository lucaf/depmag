package report

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// Rendered checks of §13.1 step 14 on internal/collect/testdata/testmodes,
// target ./..., whose test-aware graph adds external surface its runtime graph
// does not have (the fixture's own test file, internal/collect's
// testmodes_test.go, carries the measured go list records). These tests read
// the screens, so they fail on a build that computes the right sets and
// prints the wrong ones - and on one that computes neither, which is the state
// DEFECTS.md D6 recorded.

func collectMode(t *testing.T, dir string, patterns []string, tests string) *collect.Result {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata", dir))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{
		Dir: abs, Patterns: patterns, Flags: buildctx.Flags{Tests: tests},
	})
	if err != nil {
		t.Fatalf("collecting %s %v under --tests=%s: %v", dir, patterns, tests, err)
	}
	return res
}

func renderSurface(t *testing.T, res *collect.Result) string {
	t.Helper()
	var b bytes.Buffer
	mustSurface(t, &b, res)
	return b.String()
}

// tableRows returns the surface table's data rows in printed order, as root
// and figures. A row is a line whose first field is a direct root of res and
// whose remaining fields are all integers.
func tableRows(t *testing.T, out string, res *collect.Result) ([]string, map[string][]int) {
	t.Helper()
	roots := map[string]bool{}
	for _, d := range res.DirectRoots() {
		roots[string(d.Module)] = true
	}
	var order []string
	figs := map[string][]int{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || !roots[f[0]] {
			continue
		}
		var ns []int
		for _, s := range f[1:] {
			n, err := strconv.Atoi(s)
			if err != nil {
				ns = nil
				break
			}
			ns = append(ns, n)
		}
		if ns == nil {
			continue
		}
		order = append(order, f[0])
		figs[f[0]] = ns
	}
	return order, figs
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// §10.2 surface under --tests=only, and §11's "root used by both runtime and
// tests" row: every root of F0(G_test) is listed; REACH, LOST and the retained
// set are projected; a root with no test-only surface is listed last, with
// zeroes.
//
// corp.example/aaa is the discriminating row for "sorted last". Its projected
// surface is empty, and corp.example/both's is not, but both rows have LOST 0
// and FULL 0, so §6.2's three keys alone put aaa first by path.
func TestSurfaceUnderTestsOnlyReportsTheTestOnlySurface(t *testing.T) {
	res := collectMode(t, "testmodes", []string{"./..."}, "only")
	out := renderSurface(t, res)

	for _, want := range []struct {
		label string
		n     int
	}{{"external packages:", 3}, {"external modules:", 3}, {"direct roots:", 5}} {
		if !hasFigure(out, want.label, want.n) {
			t.Errorf("header %q is not %d under --tests=only:\n%s", want.label, want.n, out)
		}
	}

	order, figs := tableRows(t, out, res)
	wantOrder := []string{"corp.example/only", "corp.example/tdep", "corp.example/both",
		"corp.example/aaa", "corp.example/x"}
	if strings.Join(order, " ") != strings.Join(wantOrder, " ") {
		t.Errorf("row order = %v, want %v (empty projected surface sorted last)", order, wantOrder)
	}
	for root, want := range map[string][]int{
		"corp.example/only": {2, 1, 1, 1, 1},
		"corp.example/tdep": {1, 1, 0, 1, 1},
		"corp.example/both": {1, 0, 1, 0, 0},
		"corp.example/aaa":  {0, 0, 0, 0, 0},
		"corp.example/x":    {0, 0, 0, 0, 0},
	} {
		if !equalInts(figs[root], want) {
			t.Errorf("%s: REACH LOST SHARED AFF FULL = %v, want %v", root, figs[root], want)
		}
	}
	if !strings.Contains(out, "A row of zeroes is a direct root that adds no test-only surface.") {
		t.Errorf("the zero rows are not explained:\n%s", out)
	}
}

// §10.3 on the rendered surface: corp.example/x and its test variant
// "corp.example/x [example.com/tm/app.test]" are two nodes in G_test and one
// package on the screen. D6 recorded the two counted twice; the base build
// printed REACH 2 and LOST 2 for this row and 7 external packages.
func TestSurfaceUnderTestsIncludeCountsAPackageNotItsVariants(t *testing.T) {
	res := collectMode(t, "testmodes", []string{"./..."}, "include")
	out := renderSurface(t, res)
	_, figs := tableRows(t, out, res)
	if want := []int{1, 1, 0, 1, 1}; !equalInts(figs["corp.example/x"], want) {
		t.Errorf("corp.example/x: REACH LOST SHARED AFF FULL = %v, want %v", figs["corp.example/x"], want)
	}
	if !hasFigure(out, "external packages:", 6) {
		t.Errorf("header external packages is not 6 under --tests=include:\n%s", out)
	}
	if strings.Contains(out, "Test-only projection") {
		t.Errorf("--tests=include printed the projection statement:\n%s", out)
	}
}

// block returns the lines from the first line containing heading up to the
// next blank line.
func block(out, heading string) string {
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		if !strings.Contains(l, heading) {
			continue
		}
		var b []string
		for _, m := range lines[i:] {
			if strings.TrimSpace(m) == "" {
				break
			}
			b = append(b, m)
		}
		return strings.Join(b, "\n")
	}
	return ""
}

// The projection statement says which blocks are "Not projected, and the same
// as under --tests=include". This holds it to that: each block it names on a
// testmodes screen is present and byte-identical between the two modes.
func TestBlocksTheProjectionStatementExemptsReadAsUnderInclude(t *testing.T) {
	include := collectMode(t, "testmodes", []string{"./..."}, "include")
	only := collectMode(t, "testmodes", []string{"./..."}, "only")

	inc, onl := renderSurface(t, include), renderSurface(t, only)
	note := flatten(block(onl, "Test-only projection"))
	for _, c := range []struct{ named, heading string }{
		{"the direct-root count", "direct roots:"},
		{"whether ownership attribution is complete", "Ownership attribution"},
		{"the stdlib count", "stdlib packages loaded:"},
	} {
		if !strings.Contains(note, c.named) {
			t.Errorf("surface: the statement does not name %q: %s", c.named, note)
		}
		a, b := block(inc, c.heading), block(onl, c.heading)
		if a == "" || a != b {
			t.Errorf("surface: %q differs between include and only:\n%s\n---\n%s", c.heading, a, b)
		}
	}

	for _, root := range []string{"corp.example/both", "corp.example/only", "corp.example/x"} {
		var ib, ob bytes.Buffer
		if err := Impact(&ib, renderProducer, include, root); err != nil {
			t.Fatal(err)
		}
		if err := Impact(&ob, renderProducer, only, root); err != nil {
			t.Fatal(err)
		}
		note := flatten(block(ob.String(), "Test-only projection"))
		if strings.Contains(note, "still reachable") {
			t.Errorf("impact %s: root survival is projected and the statement lists it as not: %s", root, note)
		}
		for _, c := range []struct{ named, heading string }{
			{"whether ownership attribution is complete", "Ownership attribution"},
			{"the direct import edges", "Direct import edges"},
		} {
			if !strings.Contains(note, c.named) {
				t.Errorf("impact %s: the statement does not name %q: %s", root, c.named, note)
			}
			a, b := block(ib.String(), c.heading), block(ob.String(), c.heading)
			if a == "" || a != b {
				t.Errorf("impact %s: %q differs between include and only:\n%s\n---\n%s",
					root, c.heading, a, b)
			}
		}
	}
}

// §10.2 `who` under --tests=only: "The result states whether the subject is
// test-only or also present in P_runtime." The sentence names a check a
// reader can run, --tests=exclude on the same target, so the test runs it:
// the runtime collection must fail to resolve a subject the screen calls
// test-only and resolve one it says is also reached.
func TestWhoUnderTestsOnlySaysWhetherTheSubjectIsTestOnly(t *testing.T) {
	only := collectMode(t, "testmodes", []string{"./..."}, "only")
	include := collectMode(t, "testmodes", []string{"./..."}, "include")
	runtime := collectMode(t, "testmodes", []string{"./..."}, "exclude")

	for _, c := range []struct {
		subject, kind, want string
		testOnly            bool
	}{
		{"corp.example/tdep", model.SubjectPackage,
			"yes: the same target under --tests=exclude does not reach this package.", true},
		{"corp.example/both/testkit", model.SubjectPackage,
			"yes: the same target under --tests=exclude does not reach this package.", true},
		{"corp.example/x", model.SubjectPackage,
			"no: the same target under --tests=exclude also reaches this package.", false},
		{"corp.example/both", model.SubjectModule,
			"no: the same target under --tests=exclude also reaches a package of this module.", false},
	} {
		var b bytes.Buffer
		if err := Who(&b, renderProducer, only, c.subject, c.kind); err != nil {
			t.Fatalf("who --%s %s: %v", c.kind, c.subject, err)
		}
		if !strings.Contains(flatten(b.String()), c.want) {
			t.Errorf("who --%s %s under --tests=only does not say %q:\n%s", c.kind, c.subject, c.want, b.String())
		}
		_, err := runtime.Who(c.subject, c.kind)
		if c.testOnly && err == nil {
			t.Errorf("the screen calls %s test-only, and --tests=exclude resolves it", c.subject)
		}
		if !c.testOnly && err != nil {
			t.Errorf("the screen says --tests=exclude reaches %s, and it does not: %v", c.subject, err)
		}

		var ib bytes.Buffer
		if err := Who(&ib, renderProducer, include, c.subject, c.kind); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(ib.String(), "Test-only") {
			t.Errorf("who %s under --tests=include printed the test-only block:\n%s", c.subject, ib.String())
		}
	}
}

// firstLine returns the line after the first line containing heading, trimmed.
func firstLine(out, heading string) string {
	lines := strings.Split(block(out, heading), "\n")
	if len(lines) < 2 {
		return ""
	}
	return strings.TrimSpace(lines[1])
}

// Review F1 (fixture mixshared, review CE2): the plain package corp.example/e
// is lost with e's entry edge, and its test variant survives through y and z.
// By §10.3 read with the owner's ruling R1 the package is retained, so the module row agrees
// with the survival facts on the same screen. 21d85a0 printed "Modules fully
// removed 1" and "FULLY REMOVED yes" beside "still reachable through".
func TestImpactRetainsAPathWhoseVariantSurvives(t *testing.T) {
	res := collectMode(t, "mixshared", []string{"./..."}, "include")
	var b bytes.Buffer
	if err := Impact(&b, renderProducer, res, "corp.example/e"); err != nil {
		t.Fatal(err)
	}
	out := flatten(b.String())
	for _, want := range []string{"Packages lost 0", "Modules fully removed 0",
		"corp.example/e 1 1 0 no", "Still reachable through corp.example/y corp.example/z"} {
		if !strings.Contains(out, want) {
			t.Errorf("impact e under --tests=include does not show %q:\n%s", want, b.String())
		}
	}
	// §5.2 under --tests=include (step 15): each split balances against the
	// reported count. A split read from the analysed result prints
	// Affected modules 0 = 0 + 1 here.
	if got := groupedCounts(t, b.String()); len(got) != 2 ||
		got[0] != [3]int{0, 0, 0} || got[1] != [3]int{0, 0, 0} {
		t.Errorf("impact e under --tests=include: grouped %v, want 0 = 0 + 0 twice", got)
	}
	_, figs := tableRows(t, renderSurface(t, res), res)
	if want := []int{1, 0, 1, 0, 0}; !equalInts(figs["corp.example/e"], want) {
		t.Errorf("surface row e = %v, want %v", figs["corp.example/e"], want)
	}
}

// Review F2: graphs whose variants differ in status are reported, not refused.
// At 21d85a0 each of these exited 2.
func TestMixedVariantTargetsAreReportedNotRefused(t *testing.T) {
	for _, c := range []struct {
		dir  string
		rows map[string][]int
	}{
		{"mixdirect", map[string][]int{"corp.example/e": {1, 0, 1, 0, 0}, "corp.example/y": {2, 1, 1, 1, 1}}},
		{"mixchain", map[string][]int{"corp.example/x": {1, 0, 1, 0, 0}, "corp.example/y": {2, 1, 1, 1, 1}}},
		{"mixchainboth", map[string][]int{"corp.example/x": {1, 0, 1, 0, 0}, "corp.example/y": {2, 1, 1, 1, 1}}},
	} {
		res := collectMode(t, c.dir, []string{"./..."}, "include")
		_, figs := tableRows(t, renderSurface(t, res), res)
		for root, want := range c.rows {
			if !equalInts(figs[root], want) {
				t.Errorf("%s %s: REACH LOST SHARED AFF FULL = %v, want %v", c.dir, root, figs[root], want)
			}
		}
	}
}

// Review F3 on the screen: corp.example/x is two nodes under --tests=include
// on testmodes and one reachable package.
func TestWhoScreenCountsAPackageNotItsVariants(t *testing.T) {
	res := collectMode(t, "testmodes", []string{"./..."}, "include")
	var b bytes.Buffer
	if err := Who(&b, renderProducer, res, "corp.example/x", model.SubjectPackage); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if got := firstLine(out, "Reachable packages at this import path"); got != "1" {
		t.Errorf("reachable packages = %q, want 1:\n%s", got, out)
	}
	if !strings.Contains(flatten(out), "corp.example/x reaches 1 package at this import path") {
		t.Errorf("the owner's count is not 1:\n%s", out)
	}
}

// `who` under --tests=only prints its package counts on the test-only surface
// and everything else as under --tests=include: the owner's decision on
// §10.2's `who` bullet (DEFECTS.md D6, fourth round). Each screen is the
// --tests=include screen plus the test-only block, with the counts projected
// and labelled, and the mode spelled "only" in the context line and in printed
// commands. Review findings 1 (onlysurvive) and 3 (onlyownerless) stay fixed:
// the ownership and removal condition lines are G_test's.
func TestWhoScreenUnderTestsOnlyProjectsTheCountsAlone(t *testing.T) {
	for _, c := range []struct {
		dir, pattern, subject, kind, want, statement string
		counts                                       []string
	}{
		{"onlysurvive", "./app", "corp.example/m", model.SubjectModule, "shared by 2 direct roots",
			"no: the same target under --tests=exclude also reaches a package of this module.",
			[]string{"Reachable packages in this module on the test-only surface 1 ",
				"corp.example/m reaches 1 package in this module on the test-only surface",
				"corp.example/r reaches 0 packages in this module on the test-only surface",
				"the subject has 1 reachable package on the test-only surface in total."}},
		{"onlyownerless/app", "./...", "corp.example/e", model.SubjectPackage,
			"INCOMPLETE — at least one path to this subject passes through an unresolved",
			"no: the same target under --tests=exclude also reaches this package.",
			[]string{"Reachable packages at this import path on the test-only surface 0 "}},
		{"onlyownerless/app", "./lib2", "corp.example/e", model.SubjectModule,
			"Eliminating the listed root paths is necessary but may not be sufficient.",
			"no: the same target under --tests=exclude also reaches a package of this module.",
			[]string{"Reachable packages in this module on the test-only surface 1 ",
				"corp.example/e reaches 1 package in this module on the test-only surface"}},
		{"testmodes", "./...", "corp.example/x", model.SubjectPackage, "sole owner: corp.example/x",
			"no: the same target under --tests=exclude also reaches this package.",
			[]string{"Reachable packages at this import path on the test-only surface 0 ",
				"corp.example/x reaches 0 packages at this import path on the test-only surface"}},
	} {
		var inc, only bytes.Buffer
		if err := Who(&inc, renderProducer, collectMode(t, c.dir, []string{c.pattern}, "include"), c.subject, c.kind); err != nil {
			t.Fatal(err)
		}
		if err := Who(&only, renderProducer, collectMode(t, c.dir, []string{c.pattern}, "only"), c.subject, c.kind); err != nil {
			t.Fatal(err)
		}
		o := only.String()
		for _, s := range append([]string{c.want, c.statement,
			"The package counts on this screen count test-only packages alone",
			"The owners, paths, ownership and removal condition are not projected and read the same as under --tests=include"},
			c.counts...) {
			if !strings.Contains(flatten(o), flatten(s)) && !strings.Contains(flatten(o)+" ", s) {
				t.Errorf("%s who %s under only does not say %q:\n%s", c.dir, c.subject, s, o)
			}
		}
		// Every figure aside, the screens agree: the counts are the only
		// projected lines.
		b := block(o, "Test-only")
		normalised := strings.ReplaceAll(strings.Replace(o, b+"\n\n", "", 1), "tests=only", "tests=include")
		normalised = countFree(strings.ReplaceAll(flatten(normalised), " on the test-only surface", ""))
		if normalised != countFree(inc.String()) {
			t.Errorf("%s who %s: the --tests=only screen differs from the include screen beyond its counts:\n%s\n---\n%s",
				c.dir, c.subject, normalised, countFree(inc.String()))
		}
	}
}

// countFree is a `who` screen flattened, with every package count replaced by
// N: the heading's figure, each owner's "reaches", and the overlap total.
func countFree(screen string) string {
	s := flatten(screen)
	for _, re := range []*regexp.Regexp{
		regexp.MustCompile(`(Reachable packages (?:in this module|at this import path)) \d+`),
		regexp.MustCompile(`(reaches) \d+ packages?`),
		regexp.MustCompile(`(the subject has) \d+ reachable packages?`),
	} {
		s = re.ReplaceAllString(s, "$1 N")
	}
	return s
}

// Surface under --tests=only states completeness over everything the target
// reaches with its tests (§4.8's yes/no), while the ownerless packages and
// their boundaries are projected (§10.2). On onlyownerless ./lib2 the
// projected ownerless set is empty and attribution is still incomplete.
func TestSurfaceStatesIncompletenessWithNoTestOnlyOwnerlessPackage(t *testing.T) {
	out := renderSurface(t, collectMode(t, "onlyownerless/app", []string{"./lib2"}, "only"))
	if got := firstLine(out, "Ownership attribution"); got != "INCOMPLETE" {
		t.Errorf("attribution under --tests=only reads %q, want INCOMPLETE:\n%s", got, out)
	}
	if got := firstLine(out, "Unresolved local boundaries"); got != "none on the test-only surface" {
		t.Errorf("boundaries line = %q:\n%s", got, out)
	}
	if got := firstLine(out, "Ownerless external packages"); !strings.HasPrefix(got, "0 ") {
		t.Errorf("ownerless count line = %q:\n%s", got, out)
	}
}

// Review finding 2 on the screen: the cross-check and the table beside it are
// read off the same reported sets.
func TestCrossCheckAgreesWithTheTable(t *testing.T) {
	res := collectMode(t, "localvariant/app", []string{"./..."}, "include")
	out := renderSurface(t, res)
	if strings.Contains(out, "Totals cross-check not run") {
		t.Errorf("the cross-check is refused while no reported root retains via a local boundary:\n%s", out)
	}
	var b bytes.Buffer
	if err := Impact(&b, renderProducer, res, "corp.example/x"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(flatten(b.String()), "through other roots 1 via unresolved local 0") {
		t.Errorf("impact x:\n%s", b.String())
	}
}

// The attribution block under --tests=only: the boundaries and the ownerless
// count are a reported set and project (§10.2); completeness, a yes/no over
// reachable external packages (§4.8), does not. 21d85a0 listed example.com/oo/tools,
// which is on the path to runtime surface only, and counted 2.
func TestAttributionUnderTestsOnlyIsProjected(t *testing.T) {
	only := renderSurface(t, collectMode(t, "onlyownerless/app", []string{"./..."}, "only"))
	include := renderSurface(t, collectMode(t, "onlyownerless/app", []string{"./..."}, "include"))

	b := block(only, "Unresolved local boundaries")
	if !strings.Contains(b, "example.com/oo/tt") || strings.Contains(b, "example.com/oo/tools") {
		t.Errorf("--tests=only boundaries:\n%s", b)
	}
	if got := firstLine(only, "Ownerless external packages"); !strings.HasPrefix(got, "1 ") {
		t.Errorf("--tests=only ownerless count line = %q", got)
	}
	if !strings.Contains(flatten(only), "INCOMPLETE Completeness is stated for everything this "+
		"target reaches with its tests. The boundaries and the count below are for the test-only surface.") {
		t.Errorf("--tests=only does not name the two bases:\n%s", only)
	}
	b = block(include, "Unresolved local boundaries")
	if !strings.Contains(b, "example.com/oo/tt") || !strings.Contains(b, "example.com/oo/tools") {
		t.Errorf("--tests=include boundaries:\n%s", b)
	}
	if got := firstLine(include, "Ownerless external packages"); !strings.HasPrefix(got, "2 ") {
		t.Errorf("--tests=include ownerless count line = %q", got)
	}
}

// Under --tests=only an impact result with an empty projected reach says so,
// rather than that the root reaches no external module (review, non-blocking,
// impact.go). corp.example/x reaches corp.example/x in G_test.
func TestImpactUnderTestsOnlyStatesAnEmptyProjectedReach(t *testing.T) {
	res := collectMode(t, "testmodes", []string{"./..."}, "only")
	var b bytes.Buffer
	if err := Impact(&b, renderProducer, res, "corp.example/x"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "none: no package in this root's REACH is test-only surface.") {
		t.Errorf("impact x under only:\n%s", b.String())
	}
	if strings.Contains(b.String(), "contains no external module") {
		t.Errorf("impact x under only claims the root reaches no external module:\n%s", b.String())
	}
}

// Review finding 1 on the screen: ownedvariant's path corp.example/e has an
// owner through its test variant, so attribution is complete and there is no
// ownerless count, and the table carries e as y's VIA-LOCAL package.
func TestAttributionIsCompleteWhenEveryPathHasAnOwner(t *testing.T) {
	res := collectMode(t, "ownedvariant/app", []string{"./..."}, "include")
	out := renderSurface(t, res)
	if got := firstLine(out, "Ownership attribution"); got != "complete" {
		t.Errorf("attribution reads %q, want complete:\n%s", got, out)
	}
	if strings.Contains(out, "Ownerless external packages") {
		t.Errorf("an ownerless count is printed although every path has an owner:\n%s", out)
	}
	_, figs := tableRows(t, out, res)
	if got := figs["corp.example/y"]; len(got) != 6 || got[1] != 1 || got[3] != 1 {
		t.Errorf("row y = %v, want LOST 1 and VIA-LOCAL 1", got)
	}
	var b bytes.Buffer
	if err := Who(&b, renderProducer, res, "corp.example/e", model.SubjectPackage); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "sole owner: corp.example/y") {
		t.Errorf("who e:\n%s", b.String())
	}
}

// Review finding 2: under --tests=only the empty-table message follows the
// projected figures. onlyownerless ./lib3 reaches corp.example/e through the
// local module tools and has no test-only external package.
func TestEmptyTableUnderTestsOnlyReadsTheProjectedSurface(t *testing.T) {
	out := renderSurface(t, collectMode(t, "onlyownerless/app", []string{"./lib3"}, "only"))
	want := "none. This target reaches no test-only external package, so there is no " +
		"test-only surface to rank. Checked, and there was nothing."
	if !strings.Contains(flatten(out), want) {
		t.Errorf("empty table under --tests=only does not say %q:\n%s", want, out)
	}
	if strings.Contains(out, "External surface is reachable") {
		t.Errorf("the message describes the unprojected surface:\n%s", out)
	}
	if !hasFigure(out, "external packages:", 0) {
		t.Errorf("fixture drifted: projected external packages is not 0:\n%s", out)
	}
}

// The owner's reversal of decision B on the screen: root survival is projected
// under --tests=only, and its heading and sentences say so.
func TestRootSurvivalScreensStateTheirBasis(t *testing.T) {
	for _, c := range []struct {
		dir, pattern, root, tests string
		want                      []string
	}{
		{"onlysurvive", "./app", "corp.example/m", "only",
			[]string{"Root module still reachable on the test-only surface\n    no\n"}},
		{"onlysurvive", "./app", "corp.example/m", "include",
			[]string{"Root module still reachable\n    yes — cutting these edges does not remove the module from the target",
				"Still reachable through\n    corp.example/r\n"}},
		{"testmodes", "./...", "corp.example/x", "only",
			[]string{"Root module still reachable on the test-only surface\n    no\n"}},
		{"testmodes", "./...", "corp.example/x", "include",
			[]string{"Root module still reachable\n    no\n"}},
		{"onlylocal/app", "./lib", "corp.example/t", "only",
			[]string{"Root module still reachable on the test-only surface\n    yes — a test-only package of it survives the cut",
				"no direct root: its test-only packages survive only across a path no\n    direct root controls"}},
		{"onlylocal/app", "./lib", "corp.example/t", "include",
			[]string{"Root module still reachable\n    yes — cutting these edges does not remove the module from the target",
				"no direct root: it survives only across a path no direct root\n    controls"}},
	} {
		var b bytes.Buffer
		if err := Impact(&b, renderProducer, collectMode(t, c.dir, []string{c.pattern}, c.tests), c.root); err != nil {
			t.Fatal(err)
		}
		for _, w := range c.want {
			if !strings.Contains(b.String(), w) {
				t.Errorf("%s impact --tests=%s %s does not show %q:\n%s", c.dir, c.tests, c.root, w, b.String())
			}
		}
	}
}
