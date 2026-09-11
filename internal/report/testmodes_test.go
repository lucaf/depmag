package report

import (
	"bytes"
	"path/filepath"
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

func renderSurface(res *collect.Result) string {
	var b bytes.Buffer
	Surface(&b, res)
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
	out := renderSurface(res)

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
	out := renderSurface(res)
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

	inc, onl := renderSurface(include), renderSurface(only)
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
		if err := Impact(&ib, include, root); err != nil {
			t.Fatal(err)
		}
		if err := Impact(&ob, only, root); err != nil {
			t.Fatal(err)
		}
		note := flatten(block(ob.String(), "Test-only projection"))
		for _, c := range []struct{ named, heading string }{
			{"whether ownership attribution is complete", "Ownership attribution"},
			{"the direct import edges", "Direct import edges"},
			{"whether the root module is still reachable", "Root module still reachable"},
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
		if err := Who(&b, only, c.subject, c.kind); err != nil {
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
		if err := Who(&ib, include, c.subject, c.kind); err != nil {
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
// By the owner's ruling R1 the package is retained, so the module row agrees
// with the survival facts on the same screen. 21d85a0 printed "Modules fully
// removed 1" and "FULLY REMOVED yes" beside "still reachable through".
func TestImpactRetainsAPathWhoseVariantSurvives(t *testing.T) {
	res := collectMode(t, "mixshared", []string{"./..."}, "include")
	var b bytes.Buffer
	if err := Impact(&b, res, "corp.example/e"); err != nil {
		t.Fatal(err)
	}
	out := flatten(b.String())
	for _, want := range []string{"Packages lost 0", "Modules fully removed 0",
		"corp.example/e 1 1 0 no", "Still reachable through corp.example/y corp.example/z"} {
		if !strings.Contains(out, want) {
			t.Errorf("impact e under --tests=include does not show %q:\n%s", want, b.String())
		}
	}
	_, figs := tableRows(t, renderSurface(res), res)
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
		_, figs := tableRows(t, renderSurface(res), res)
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
	if err := Who(&b, res, "corp.example/x", model.SubjectPackage); err != nil {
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

// The owner's ruling R3 on the screen: `who` under --tests=only reports the
// subject's test-only packages. The sentence for a subject with none says
// --tests=include reports its owners and removal condition; that is checked
// by rendering it.
func TestWhoScreenUnderTestsOnlyIsProjected(t *testing.T) {
	only := collectMode(t, "testmodes", []string{"./..."}, "only")
	include := collectMode(t, "testmodes", []string{"./..."}, "include")

	var b bytes.Buffer
	if err := Who(&b, only, "corp.example/both", model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	out, flat := b.String(), flatten(b.String())
	if got := firstLine(out, "Reachable packages in this module"); got != "1" {
		t.Errorf("who --module corp.example/both under only: %q packages, want 1:\n%s", got, out)
	}
	for _, want := range []string{
		"The count, owners and paths below cover the subject's test-only packages alone.",
		"corp.example/both reaches 1 package in this module",
		"corp.example/only reaches 1 package in this module",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("who --module corp.example/both under only does not say %q:\n%s", want, out)
		}
	}

	b.Reset()
	if err := Who(&b, only, "corp.example/x", model.SubjectPackage); err != nil {
		t.Fatal(err)
	}
	out = b.String()
	if got := firstLine(out, "Reachable packages at this import path"); got != "0" {
		t.Errorf("who corp.example/x under only: %q packages, want 0:\n%s", got, out)
	}
	if !strings.Contains(flatten(out), "None under --tests=only: this subject adds no test-only "+
		"surface, so it has no direct-root owners there and nothing of it to remove.") {
		t.Errorf("who corp.example/x under only does not state the empty projection:\n%s", out)
	}
	var ib bytes.Buffer
	if err := Who(&ib, include, "corp.example/x", model.SubjectPackage); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ib.String(), "Direct-root owners\n  corp.example/x") ||
		!strings.Contains(ib.String(), "\nRemoval condition\n  Eliminating corp.example/x's current path") {
		t.Errorf("--tests=include does not report x's owners and removal condition:\n%s", ib.String())
	}
}

// The owner's ruling R4 on the attribution block: under --tests=only the
// boundaries and the ownerless count are for the test-only surface, and
// completeness, a yes/no, is not projected. 21d85a0 listed example.com/oo/tools,
// which is on the path to runtime surface only, and counted 2.
func TestAttributionUnderTestsOnlyIsProjected(t *testing.T) {
	only := renderSurface(collectMode(t, "onlyownerless/app", []string{"./..."}, "only"))
	include := renderSurface(collectMode(t, "onlyownerless/app", []string{"./..."}, "include"))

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
	if err := Impact(&b, res, "corp.example/x"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "none: no package in this root's REACH is test-only surface.") {
		t.Errorf("impact x under only:\n%s", b.String())
	}
	if strings.Contains(b.String(), "contains no external module") {
		t.Errorf("impact x under only claims the root reaches no external module:\n%s", b.String())
	}
}
