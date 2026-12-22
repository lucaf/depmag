package collect

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/model"
)

// DEFECTS.md D52: profile-guided optimization. A main package can carry a
// default.pgo, and under the Go command's default -pgo=auto the loads then
// list records that stand for no source package of their own:
//
//   - a load naming two or more packages lists a copy of every package a
//     profiled main reaches, its ID suffixed with that main, ForTest empty;
//   - a test load also copies the dependencies of a profiled main's test
//     binary, suffixed with that binary, ForTest naming the main, and does so
//     when the profiled main alone is the target.
//
// DepMag counted the first kind as packages and the second as test variants,
// and lost records where a copy's ID met a genuine one. Every package load
// now passes -pgo=off on its command line, and an inherited -pgo is not
// passed on. The fixtures are committed without a profile; each case copies
// its fixture twice and writes an empty default.pgo beside the profiled main
// packages of one copy. Every expected set below is worked by hand from the
// fixture's sources:
//
//	pgovariant  cmd/a -> ext, cmd/b -> ext; cmd/a profiled
//	pgoshared   cmd/app -> a, b; cmd/other -> a; a, b -> s; cmd/app profiled
//	pgostd      cmd/a -> lib, net/http; cmd/b -> lib; lib -> strings; both profiled
//	pgotests    cmd/a -> ext (profiled); cmd/b -> lib; lib's tests -> ext, tonly
//	pgoreentry  cmd/direct -> x, f (profiled); cmd/reentry -> x; x -> f -> y -> z
//	pgotestre   cmd/direct -> f (profiled); its test -> x; x -> f -> y -> z;
//	            cmd/other imports nothing
//	pgodup      cmd/m (profiled) imports nothing; its internal test -> the
//	            package in cmd/m_test -> y -> z; an external test in cmd/m;
//	            cmd/other imports nothing
//	pgowork     a workspace of app and l; app/cmd/direct -> x, f (profiled);
//	            app/cmd/reentry -> x; x -> f -> l -> e; l is a local module
//
// pgodup and pgowork are the D52 reviews' dupb and n1a.

// pgoRow is one reported row: reachable, lost, retained by root and retained
// via local.
type pgoRow struct{ reach, lost, byRoot, viaLocal []string }

// pgoCase is one target of a profiled fixture. rows, external and tests are
// keyed by test mode; a mode a map does not name expects nothing (no row, an
// empty set).
type pgoCase struct {
	name     string
	fixture  string
	sub      string   // the directory analysed, within the fixture
	profiled []string // the main package directories given a default.pgo
	patterns []string
	gowork   string // the GOWORK the case runs under

	// single is a target holding one main package: the Go command copies
	// nothing in its runtime load and copies its test binary's dependencies
	// in its test load.
	single bool

	matched  map[string][]string
	rows     map[string]map[string]pgoRow
	external map[string][]string
	tests    []string // the genuine test variants, under include and only

	// envelope is ownership_complete, the unresolved local boundaries and
	// the ownerless packages by mode, where it is not (true, none, none).
	envelope map[string]pgoEnvelope
}

type pgoEnvelope struct {
	complete   bool
	boundaries []string
	ownerless  []string
}

var pgoModes = []string{"exclude", "include", "only"}

func all3[T any](v T) map[string]T {
	return map[string]T{"exclude": v, "include": v, "only": v}
}

// notOnly is v under exclude and include and w under only.
func notOnly[T any](v, w T) map[string]T {
	return map[string]T{"exclude": v, "include": v, "only": w}
}

func zero(roots ...string) map[string]pgoRow {
	out := map[string]pgoRow{}
	for _, r := range roots {
		out[r] = pgoRow{}
	}
	return out
}

func set(s ...string) []string { return s }

const (
	pvExt   = "example.org/ext"
	ptTonly = "example.org/tonly"
	cA      = "corp.example/a"
	cB      = "corp.example/b"
	cE      = "corp.example/e"
	cS      = "corp.example/s"
	cX      = "corp.example/x"
	cY      = "corp.example/y"
	cZ      = "corp.example/z"
)

var pgoCases = []pgoCase{
	{
		name: "pgovariant", fixture: "pgovariant", profiled: set("cmd/a"), patterns: set("./..."), gowork: "off",
		matched:  all3(set("example.com/pv/cmd/a", "example.com/pv/cmd/b")),
		rows:     notOnly(map[string]pgoRow{pvExt: {set(pvExt), set(pvExt), nil, nil}}, zero(pvExt)),
		external: map[string][]string{"exclude": set(pvExt), "include": set(pvExt)},
	},
	{
		name: "pgoshared", fixture: "pgoshared", profiled: set("cmd/app"), patterns: set("./..."), gowork: "off",
		matched: all3(set("example.com/ps/cmd/app", "example.com/ps/cmd/other")),
		rows: notOnly(map[string]pgoRow{
			cA: {set(cA, cS), set(cA), set(cS), nil},
			cB: {set(cB, cS), set(cB), set(cS), nil},
		}, zero(cA, cB)),
		external: map[string][]string{"exclude": set(cA, cB, cS), "include": set(cA, cB, cS)},
	},
	{
		name: "pgostd", fixture: "pgostd", profiled: set("cmd/a", "cmd/b"), patterns: set("./..."), gowork: "off",
		matched: all3(set("example.com/pstd/cmd/a", "example.com/pstd/cmd/b", "example.com/pstd/lib")),
		rows:    all3(map[string]pgoRow{}),
	},
	{
		name: "pgotests", fixture: "pgotests", profiled: set("cmd/a"), patterns: set("./..."), gowork: "off",
		matched: map[string][]string{
			"exclude": set("example.com/pt/cmd/a", "example.com/pt/cmd/b", "example.com/pt/lib"),
			"include": set("example.com/pt/cmd/a", "example.com/pt/cmd/b", "example.com/pt/lib",
				"example.com/pt/lib [example.com/pt/lib.test]", "example.com/pt/lib_test [example.com/pt/lib.test]"),
			"only": set("example.com/pt/cmd/a", "example.com/pt/cmd/b", "example.com/pt/lib",
				"example.com/pt/lib [example.com/pt/lib.test]", "example.com/pt/lib_test [example.com/pt/lib.test]"),
		},
		rows: map[string]map[string]pgoRow{
			"exclude": {pvExt: {set(pvExt), set(pvExt), nil, nil}},
			"include": {pvExt: {set(pvExt), set(pvExt), nil, nil}, ptTonly: {set(ptTonly), set(ptTonly), nil, nil}},
			"only":    {pvExt: {}, ptTonly: {set(ptTonly), set(ptTonly), nil, nil}},
		},
		external: map[string][]string{"exclude": set(pvExt), "include": set(pvExt, ptTonly), "only": set(ptTonly)},
		tests:    set("example.com/pt/lib [example.com/pt/lib.test]", "example.com/pt/lib_test [example.com/pt/lib.test]"),
	},
	{
		name: "pgoreentry", fixture: "pgoreentry", profiled: set("cmd/direct"),
		patterns: set("./cmd/direct", "./cmd/reentry"), gowork: "off",
		matched: all3(set("example.com/pre/cmd/direct", "example.com/pre/cmd/reentry")),
		rows: notOnly(map[string]pgoRow{
			cX: {set(cX), set(cX), nil, nil},
			cY: {set(cY, cZ), set(cY, cZ), nil, nil},
		}, zero(cX, cY)),
		external: map[string][]string{"exclude": set(cX, cY, cZ), "include": set(cX, cY, cZ)},
	},
	{
		name: "pgotestre", fixture: "pgotestre", profiled: set("cmd/direct"), patterns: set("./cmd/..."), gowork: "off",
		matched: map[string][]string{
			"exclude": set("example.com/ptr/cmd/direct", "example.com/ptr/cmd/other"),
			"include": set("example.com/ptr/cmd/direct", "example.com/ptr/cmd/direct [example.com/ptr/cmd/direct.test]",
				"example.com/ptr/cmd/other"),
			"only": set("example.com/ptr/cmd/direct", "example.com/ptr/cmd/direct [example.com/ptr/cmd/direct.test]",
				"example.com/ptr/cmd/other"),
		},
		rows: map[string]map[string]pgoRow{
			"exclude": {cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
			"include": {cX: {set(cX), set(cX), nil, nil}, cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
			"only":    {cX: {set(cX), set(cX), nil, nil}, cY: {}},
		},
		external: map[string][]string{"exclude": set(cY, cZ), "include": set(cX, cY, cZ), "only": set(cX)},
		tests:    set("example.com/ptr/cmd/direct [example.com/ptr/cmd/direct.test]"),
	},
	{
		name: "pgotestre single main", fixture: "pgotestre", profiled: set("cmd/direct"), patterns: set("./cmd/direct"),
		gowork: "off", single: true,
		matched: map[string][]string{
			"exclude": set("example.com/ptr/cmd/direct"),
			"include": set("example.com/ptr/cmd/direct", "example.com/ptr/cmd/direct [example.com/ptr/cmd/direct.test]"),
			"only":    set("example.com/ptr/cmd/direct", "example.com/ptr/cmd/direct [example.com/ptr/cmd/direct.test]"),
		},
		rows: map[string]map[string]pgoRow{
			"exclude": {cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
			"include": {cX: {set(cX), set(cX), nil, nil}, cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
			"only":    {cX: {set(cX), set(cX), nil, nil}, cY: {}},
		},
		external: map[string][]string{"exclude": set(cY, cZ), "include": set(cX, cY, cZ), "only": set(cX)},
		tests:    set("example.com/ptr/cmd/direct [example.com/ptr/cmd/direct.test]"),
	},
	{
		name: "pgodup", fixture: "pgodup", profiled: set("cmd/m"), patterns: set("./cmd/m", "./cmd/other"), gowork: "off",
		matched: map[string][]string{
			"exclude": set("example.com/a/cmd/m", "example.com/a/cmd/other"),
			"include": set("example.com/a/cmd/m", "example.com/a/cmd/m [example.com/a/cmd/m.test]",
				"example.com/a/cmd/m_test [example.com/a/cmd/m.test]", "example.com/a/cmd/other"),
			"only": set("example.com/a/cmd/m", "example.com/a/cmd/m [example.com/a/cmd/m.test]",
				"example.com/a/cmd/m_test [example.com/a/cmd/m.test]", "example.com/a/cmd/other"),
		},
		rows: map[string]map[string]pgoRow{
			"exclude": {},
			"include": {cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
			"only":    {cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
		},
		external: map[string][]string{"include": set(cY, cZ), "only": set(cY, cZ)},
		tests:    set("example.com/a/cmd/m [example.com/a/cmd/m.test]", "example.com/a/cmd/m_test [example.com/a/cmd/m.test]"),
	},
	{
		name: "pgodup single main", fixture: "pgodup", profiled: set("cmd/m"), patterns: set("./cmd/m"),
		gowork: "off", single: true,
		matched: map[string][]string{
			"exclude": set("example.com/a/cmd/m"),
			"include": set("example.com/a/cmd/m", "example.com/a/cmd/m [example.com/a/cmd/m.test]",
				"example.com/a/cmd/m_test [example.com/a/cmd/m.test]"),
			"only": set("example.com/a/cmd/m", "example.com/a/cmd/m [example.com/a/cmd/m.test]",
				"example.com/a/cmd/m_test [example.com/a/cmd/m.test]"),
		},
		rows: map[string]map[string]pgoRow{
			"exclude": {},
			"include": {cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
			"only":    {cY: {set(cY, cZ), set(cY, cZ), nil, nil}},
		},
		external: map[string][]string{"include": set(cY, cZ), "only": set(cY, cZ)},
		tests:    set("example.com/a/cmd/m [example.com/a/cmd/m.test]", "example.com/a/cmd/m_test [example.com/a/cmd/m.test]"),
	},
	{
		name: "pgowork", fixture: "pgowork", sub: "app", profiled: set("app/cmd/direct"), patterns: set("./cmd/..."), gowork: "",
		matched:  all3(set("example.com/po/app/cmd/direct", "example.com/po/app/cmd/reentry")),
		rows:     notOnly(map[string]pgoRow{cX: {set(cX), set(cX), nil, nil}}, zero(cX)),
		external: map[string][]string{"exclude": set(cE, cX), "include": set(cE, cX)},
		envelope: notOnly(pgoEnvelope{false, set("example.com/po/l"), set(cE)}, pgoEnvelope{false, nil, nil}),
	},
}

// pgoPair copies c's fixture twice, writes an empty default.pgo beside each
// profiled main package of the first copy, and returns the directories the
// case analyses in each, present first.
func pgoPair(t *testing.T, c pgoCase) (present, absent string) {
	t.Helper()
	p, a := copyFixture(t, c.fixture), copyFixture(t, c.fixture)
	for _, d := range c.profiled {
		if err := os.WriteFile(filepath.Join(p, filepath.FromSlash(d), "default.pgo"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(p, c.sub), filepath.Join(a, c.sub)
}

func collectIn(t *testing.T, dir string, patterns []string, tests string) *Result {
	t.Helper()
	res, err := Collect(Options{Dir: dir, Patterns: patterns, Flags: buildctx.Flags{Tests: tests}})
	if err != nil {
		t.Fatalf("collecting %v in %s under --tests=%s: %v", patterns, dir, tests, err)
	}
	return res
}

// graphOf is a collection's package records, each as ID, path, ForTest and
// imports.
func graphOf(res *Result) []string {
	var out []string
	for _, p := range res.Packages {
		out = append(out, fmt.Sprintf("%s|%s|%s|%v", p.ID, p.Path, p.ForTest, p.Imports))
	}
	slices.Sort(out)
	return out
}

func sorted(s []string) []string {
	out := append([]string{}, s...)
	slices.Sort(out)
	if out == nil {
		out = []string{}
	}
	return out
}

func ids(ps []model.PackageID) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, string(p))
	}
	slices.Sort(out)
	return out
}

func modIDs(ms []model.ModuleID) []string {
	out := []string{}
	for _, m := range ms {
		out = append(out, string(m))
	}
	slices.Sort(out)
	return out
}

// assertPartitions checks §3.4 on every reported row: REACH = LOST + SHARED,
// LOST and the two retained sets pairwise disjoint, their union REACH; and
// LOST sets pairwise disjoint across roots.
func assertPartitions(t *testing.T, res *Result, label string) {
	t.Helper()
	lostBy := map[model.PackageID]model.ModuleID{}
	for _, r := range res.Reported().Impact {
		reach, lost := len(r.ReachablePackages), len(r.LostPackages)
		shared := len(r.RetainedByRoot) + len(r.RetainedViaLocal)
		if reach != lost+shared {
			t.Errorf("%s %s: REACH %d != LOST %d + SHARED %d", label, r.Root, reach, lost, shared)
		}
		union := map[model.PackageID]bool{}
		for _, set := range [][]model.PackageID{r.LostPackages, r.RetainedByRoot, r.RetainedViaLocal} {
			for _, p := range set {
				if union[p] {
					t.Errorf("%s %s: %s is in two of LOST and the retained sets", label, r.Root, p)
				}
				union[p] = true
			}
		}
		if len(union) != reach {
			t.Errorf("%s %s: LOST ∪ retained has %d packages, REACH %d", label, r.Root, len(union), reach)
		}
		for _, p := range r.ReachablePackages {
			if !union[p] {
				t.Errorf("%s %s: %s is reachable and neither lost nor retained", label, r.Root, p)
			}
		}
		for _, p := range r.LostPackages {
			if other, dup := lostBy[p]; dup {
				t.Errorf("%s: %s is lost under both %s and %s", label, p, other, r.Root)
			}
			lostBy[p] = r.Root
		}
	}
}

// assertPgoCase checks one collection against c's hand-worked sets under
// one mode.
func assertPgoCase(t *testing.T, c pgoCase, res *Result, mode, label string) {
	t.Helper()
	rep := res.Reported()
	assertSet(t, label+" matched", ids(res.MatchedPackages), sorted(c.matched[mode]))
	assertSet(t, label+" external packages", ids(rep.ExternalPackages), sorted(c.external[mode]))

	want := c.rows[mode]
	var roots []string
	for _, r := range rep.Impact {
		roots = append(roots, string(r.Root))
	}
	assertSet(t, label+" roots", sorted(roots), sorted(slices.Collect(mapKeys(want))))
	for root, w := range want {
		r := reportedRow(t, res, root)
		assertSet(t, label+" "+root+" REACH", ids(r.ReachablePackages), sorted(w.reach))
		assertSet(t, label+" "+root+" LOST", ids(r.LostPackages), sorted(w.lost))
		assertSet(t, label+" "+root+" retained by root", ids(r.RetainedByRoot), sorted(w.byRoot))
		assertSet(t, label+" "+root+" retained via local", ids(r.RetainedViaLocal), sorted(w.viaLocal))
	}
	assertPartitions(t, res, label)

	env, ok := c.envelope[mode]
	if !ok {
		env = pgoEnvelope{complete: true}
	}
	if rep.Complete != env.complete {
		t.Errorf("%s: ownership_complete %v, want %v", label, rep.Complete, env.complete)
	}
	assertSet(t, label+" unresolved local boundaries", modIDs(rep.UnresolvedLocalBoundaries), sorted(env.boundaries))
	assertSet(t, label+" ownerless", ids(rep.OwnerlessPackages), sorted(env.ownerless))

	var variants []string
	for _, p := range res.Packages {
		if p.ForTest != "" {
			variants = append(variants, string(p.ID))
		}
	}
	wantTests := c.tests
	if mode == "exclude" {
		wantTests = nil
	}
	assertSet(t, label+" genuine test variants", sorted(variants), sorted(wantTests))
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// Each case in each mode: the collection with the profile carries the same
// package records as the one without it and reports the hand-worked sets,
// rows, envelope and genuine test variants; §3.4 holds on every row. The
// whole --json documents are compared in cmd/depmag
// (TestAProfileChangesNoDocument), and that the Go command's own records
// differ with the profile is TestTheProfileChangesTheGoCommandsRecords.
func TestAProfileChangesNoAnswer(t *testing.T) {
	for _, c := range pgoCases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GOWORK", c.gowork)
			present, absent := pgoPair(t, c)
			for _, mode := range pgoModes {
				p := collectIn(t, present, c.patterns, mode)
				a := collectIn(t, absent, c.patterns, mode)
				assertSet(t, c.name+" --tests="+mode+" package records with the profile", graphOf(p), graphOf(a))
				assertPgoCase(t, c, p, mode, c.name+" with the profile --tests="+mode)
				assertPgoCase(t, c, a, mode, c.name+" without it --tests="+mode)
			}
		})
	}
}

// pgoshared's shared owner, by `who` and by the module rows: cutting a
// leaves s reachable through b, so s is retained, and both roots own it.
func TestTheSharedOwnerIsAnsweredWithAProfile(t *testing.T) {
	t.Setenv("GOWORK", "off")
	present, _ := pgoPair(t, pgoCases[1])
	for _, mode := range []string{"exclude", "include"} {
		label := "pgoshared --tests=" + mode
		res := collectIn(t, present, set("./..."), mode)
		r := reportedRow(t, res, cA)
		if r.RootStillReachable || len(r.RootOwnersAfter) != 0 {
			t.Errorf("%s: a survives its own cut: still reachable %v through %v", label, r.RootStillReachable, r.RootOwnersAfter)
		}
		rows := map[model.ModuleID]model.ModuleImpact{}
		for _, m := range r.Modules {
			rows[m.Module] = m
		}
		if m := rows[cA]; m.PackagesLost != 1 || !m.FullyRemoved {
			t.Errorf("%s: module a row %+v, want 1 lost and fully removed", label, m)
		}
		if m := rows[cS]; m.PackagesBefore != 1 || m.PackagesAfter != 1 || m.PackagesLost != 0 || m.FullyRemoved {
			t.Errorf("%s: module s row %+v, want 1 before, 1 after, none lost", label, m)
		}
		id := res.Reported().Identity
		if !id.Checked || id.DistinctExternalPackages != 3 || id.TotalLostPackages != 2 || id.CoOwnedPackages != 1 {
			t.Errorf("%s: identity %+v, want checked, 3 distinct, 2 lost, 1 co-owned", label, id)
		}
		w, err := res.WhoReport(cS, model.SubjectPackage)
		if err != nil {
			t.Fatalf("%s: who s: %v", label, err)
		}
		assertSet(t, label+" who s packages", ids(w.DistinctPackages), set(cS))
		var owners []string
		for _, o := range w.Owners {
			owners = append(owners, string(o.Root))
			if o.SubjectPackagesReached != 1 {
				t.Errorf("%s: who s: %s reaches %d subject packages, want 1", label, o.Root, o.SubjectPackagesReached)
			}
		}
		assertSet(t, label+" who s owners", sorted(owners), set(cA, cB))
	}
}

// pgodup with the profiled main alone: at a8d84c2 the profile's copy of the
// package in cmd/m_test took the ID of cmd/m's external test package, and
// `who corp.example/y` exited 2. With the profile it is now answered as
// without it.
func TestWhoIsAnsweredOnASingleProfiledMain(t *testing.T) {
	t.Setenv("GOWORK", "off")
	present, _ := pgoPair(t, pgoCases[8])
	for _, mode := range []string{"include", "only"} {
		res := collectIn(t, present, set("./cmd/m"), mode)
		w, err := res.WhoReport(cY, model.SubjectPackage)
		if err != nil {
			t.Fatalf("pgodup ./cmd/m --tests=%s: who y: %v", mode, err)
		}
		var owners []string
		for _, o := range w.Owners {
			owners = append(owners, string(o.Root))
		}
		assertSet(t, "pgodup ./cmd/m --tests="+mode+" who y owners", sorted(owners), set(cY))
		assertSet(t, "pgodup ./cmd/m --tests="+mode+" who y packages", ids(w.DistinctPackages), set(cY))
	}
}

// realGo is the go on PATH by absolute path, resolved before any logging go
// is installed, so the raw loads below never reach a log.
func realGo(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	if p, err = filepath.Abs(p); err != nil {
		t.Fatal(err)
	}
	return p
}

// rawRecords runs the Go command's own load, with the -pgo given and the
// environment pinned (no GOFLAGS, no go env file, offline), and returns its
// records as ImportPath|ForTest|Imports with their multiplicity.
func rawRecords(t *testing.T, gobin, dir, gowork, pgo string, test bool, patterns []string) map[string]int {
	t.Helper()
	args := []string{"list", pgo, "-deps"}
	if test {
		args = append(args, "-test")
	}
	args = append(append(args, "-f", `{{.ImportPath}}|{{.ForTest}}|{{join .Imports ","}}`), patterns...)
	cmd := exec.Command(gobin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOENV=off", "GOWORK="+gowork,
		"GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GONOPROXY=none")
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			t.Fatalf("go %v in %s: %v\n%s", args, dir, err, ee.Stderr)
		}
		t.Fatalf("go %v in %s: %v", args, dir, err)
	}
	recs := map[string]int{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		recs[l]++
	}
	if len(recs) == 0 {
		t.Fatalf("go %v in %s listed nothing", args, dir)
	}
	return recs
}

func equalCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, n := range a {
		if b[k] != n {
			return false
		}
	}
	return true
}

func idCount(recs map[string]int, id string) int {
	n := 0
	for r, k := range recs {
		if p, _, _ := strings.Cut(r, "|"); p == id {
			n += k
		}
	}
	return n
}

// What makes each case a case: the Go command's own records, compared as
// records (ImportPath, ForTest, Imports) and not by counting bracketed IDs.
// With the profile and an explicit -pgo=auto (so that a go env file cannot
// turn it off), each load of a target with two or more main packages
// differs from the same load under -pgo=off; for one main package the
// runtime load is the same and the test load differs. Under -pgo=off the
// profile changes nothing, and without it -pgo=auto changes nothing.
//
// pgodup's test load holds D60's profile instance: with the profile the Go
// command lists example.com/a/cmd/m_test [example.com/a/cmd/m.test] twice,
// once for cmd/m's external test package and once for its copy of the
// package in cmd/m_test, and under -pgo=off once. DEFECTS.md D60, the same
// collision without a profile, is refused when the records are decoded
// (duplicateid_test.go).
func TestTheProfileChangesTheGoCommandsRecords(t *testing.T) {
	gobin := realGo(t)
	for _, c := range pgoCases {
		t.Run(c.name, func(t *testing.T) {
			present, absent := pgoPair(t, c)
			for _, test := range []bool{false, true} {
				label := fmt.Sprintf("%s test=%v", c.name, test)
				auto := rawRecords(t, gobin, present, c.gowork, "-pgo=auto", test, c.patterns)
				off := rawRecords(t, gobin, present, c.gowork, "-pgo=off", test, c.patterns)
				noneAuto := rawRecords(t, gobin, absent, c.gowork, "-pgo=auto", test, c.patterns)
				noneOff := rawRecords(t, gobin, absent, c.gowork, "-pgo=off", test, c.patterns)
				differs := test || !c.single
				if got := !equalCounts(auto, off); got != differs {
					t.Errorf("%s: the profile changes the Go command's records: %v, want %v", label, got, differs)
				}
				if !equalCounts(off, noneOff) || !equalCounts(noneAuto, noneOff) {
					t.Errorf("%s: under -pgo=off, or without a profile, the records still differ", label)
				}
				if c.fixture == "pgodup" && test {
					const dup = "example.com/a/cmd/m_test [example.com/a/cmd/m.test]"
					if a, o := idCount(auto, dup), idCount(off, dup); a != 2 || o != 1 {
						t.Errorf("%s: %s listed %d times under -pgo=auto and %d under -pgo=off, want 2 and 1", label, dup, a, o)
					}
				}
			}
		})
	}
}

// The logging go. Run with goLogEnv naming a log, the test binary is a `go`
// that appends its argument vector and the GOFLAGS, GOENV and GOWORK it
// received to that log as one JSON object per line, an unset variable as
// null, and then becomes the real go (goRealEnv). The log must exist: a run
// that cannot write its record fails, so the Go command it stood for fails
// and the collection with it.
const (
	goLogEnv  = "DEPMAG_TEST_GO_LOG"
	goRealEnv = "DEPMAG_TEST_GO_REAL"
)

func TestMain(m *testing.M) {
	if log := os.Getenv(goLogEnv); log != "" {
		os.Exit(logAndRunGo(log))
	}
	os.Exit(m.Run())
}

type loggedGoRun struct {
	Argv    []string `json:"argv"`
	GOFLAGS *string  `json:"GOFLAGS"`
	GOENV   *string  `json:"GOENV"`
	GOWORK  *string  `json:"GOWORK"`
}

func logAndRunGo(log string) int {
	real := os.Getenv(goRealEnv)
	rec := loggedGoRun{Argv: os.Args[1:]}
	for _, v := range []struct {
		name string
		into **string
	}{{"GOFLAGS", &rec.GOFLAGS}, {"GOENV", &rec.GOENV}, {"GOWORK", &rec.GOWORK}} {
		if s, ok := os.LookupEnv(v.name); ok {
			*v.into = &s
		}
	}
	line, err := json.Marshal(rec)
	if err == nil {
		var f *os.File
		if f, err = os.OpenFile(log, os.O_WRONLY|os.O_APPEND, 0); err == nil {
			_, err = f.Write(append(line, '\n'))
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "logging go:", err)
		return 97
	}
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, goLogEnv+"=") && !strings.HasPrefix(kv, goRealEnv+"=") {
			env = append(env, kv)
		}
	}
	err = syscall.Exec(real, append([]string{real}, os.Args[1:]...), env)
	fmt.Fprintln(os.Stderr, "logging go:", err)
	return 97
}

// jsonLoggingGo puts the logging go first on PATH for the rest of the test,
// with a new empty log, and returns the log's absolute path.
func jsonLoggingGo(t *testing.T, gobin string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the logging go is a shell script")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	shim := t.TempDir()
	log := filepath.Join(shim, "log.jsonl")
	if err := os.WriteFile(log, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{self, gobin, log} {
		if strings.ContainsAny(p, "'\n") {
			t.Skipf("path %q cannot be written into the shell script", p)
		}
	}
	writeFiles(t, shim, map[string]string{"go": "#!/bin/sh\n" + goLogEnv + "='" + log + "' " + goRealEnv + "='" + gobin +
		"' exec '" + self + "' \"$@\"\n"})
	if err := os.Chmod(filepath.Join(shim, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// readGoLog reads a jsonLoggingGo log. Every line must be one complete
// object with exactly the logged fields and an argument vector.
func readGoLog(t *testing.T, log string) []loggedGoRun {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatalf("the go log is empty or ends mid-record: %q", data)
	}
	var runs []loggedGoRun
	for i, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		dec := json.NewDecoder(strings.NewReader(l))
		dec.DisallowUnknownFields()
		var r loggedGoRun
		if err := dec.Decode(&r); err != nil || dec.More() || len(r.Argv) == 0 {
			t.Fatalf("go log line %d is not one record: %q (%v)", i+1, l, err)
		}
		runs = append(runs, r)
	}
	return runs
}

// pgoFlag reports whether an argument or GOFLAGS entry sets the pgo flag,
// read by name as the Go command reads it: one or two dashes, the name up to
// any `=`.
func pgoFlag(a string) bool {
	if !strings.HasPrefix(a, "-") {
		return false
	}
	n, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(a, "-"), "-"), "=")
	return n == "pgo"
}

// goRunKind names what a logged run is: a package load ("runtime" or
// "test"), "list -m", "env", "mod edit" or "work edit".
func goRunKind(argv []string) string {
	switch {
	case argv[0] == "list" && slices.Contains(argv, "-deps"):
		if slices.Contains(argv, "-test") {
			return "test"
		}
		return "runtime"
	case argv[0] == "list" && slices.Contains(argv, "-m"):
		return "list -m"
	case argv[0] == "env":
		return "env"
	case len(argv) > 1 && (argv[0] == "mod" || argv[0] == "work") && argv[1] == "edit":
		return argv[0] + " edit"
	}
	return "unknown"
}

// assertPgoTransport checks every logged run of one collection. A package
// load carries exactly one pgo-family argument, -pgo=off, before its first
// pattern; nothing else carries one. Every run but `go env`, which observes
// the inherited context and so receives it, has a GOFLAGS of DepMag's own
// that holds no pgo entry. loads is the number of package loads of each kind
// the collection must have run, and each other kind must have run at least
// once where named.
func assertPgoTransport(t *testing.T, label string, runs []loggedGoRun, loads map[string]int, others ...string) {
	t.Helper()
	got := map[string]int{}
	for i, r := range runs {
		kind := goRunKind(r.Argv)
		got[kind]++
		where := fmt.Sprintf("%s: run %d (%s) %q", label, i+1, kind, r.Argv)
		if kind == "unknown" {
			t.Errorf("%s: a run of no known kind", where)
			continue
		}
		var pgo []int
		for j, a := range r.Argv {
			if pgoFlag(a) {
				pgo = append(pgo, j)
			}
		}
		if kind == "runtime" || kind == "test" {
			first := slices.IndexFunc(r.Argv[1:], func(a string) bool { return !strings.HasPrefix(a, "-") }) + 1
			if len(pgo) != 1 || r.Argv[pgo[0]] != "-pgo=off" || first == 0 || pgo[0] > first {
				t.Errorf("%s: want exactly one pgo argument, -pgo=off, before the patterns", where)
			}
		} else if len(pgo) != 0 {
			t.Errorf("%s: a run that loads no package carries a pgo argument", where)
		}
		if kind == "env" {
			continue
		}
		if r.GOFLAGS == nil {
			t.Errorf("%s: GOFLAGS unset; DepMag sets its own", where)
			continue
		}
		for _, e := range strings.Fields(*r.GOFLAGS) {
			if pgoFlag(e) {
				t.Errorf("%s: GOFLAGS %q passes on a pgo entry", where, *r.GOFLAGS)
			}
		}
	}
	for _, kind := range []string{"runtime", "test"} {
		if got[kind] != loads[kind] {
			t.Errorf("%s: %d %s loads, want %d (all runs: %v)", label, got[kind], kind, loads[kind], got)
		}
	}
	for _, kind := range append([]string{"env"}, others...) {
		if got[kind] == 0 {
			t.Errorf("%s: no %s run logged (all runs: %v)", label, kind, got)
		}
	}
}

// pgoInherited is an inherited -pgo, applied to the test's environment.
type pgoInherited struct {
	name  string
	apply func(t *testing.T, profile, dir string)
}

func goflagsSetting(name, value string) pgoInherited {
	return pgoInherited{name, func(t *testing.T, profile, _ string) {
		t.Setenv("GOFLAGS", strings.ReplaceAll(value, "<file>", profile))
		t.Setenv("GOENV", "off")
	}}
}

// goenvSetting persists GOFLAGS=-pgo=<file> in a go env file the test owns,
// with GOFLAGS unset, so only `go env` can see it.
var goenvSetting = pgoInherited{"GOENV file GOFLAGS=-pgo=<file>", func(t *testing.T, profile, dir string) {
	file := filepath.Join(dir, "goenv")
	if err := os.WriteFile(file, []byte("GOFLAGS=-pgo="+profile+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", file)
	t.Setenv("GOFLAGS", "")
	os.Unsetenv("GOFLAGS")
}}

var pgoInheritedSettings = []pgoInherited{
	goflagsSetting("GOFLAGS=-pgo=auto", "-pgo=auto"),
	goflagsSetting("GOFLAGS=-pgo=off", "-pgo=off"),
	goflagsSetting("GOFLAGS=-pgo=<file>", "-pgo=<file>"),
	goflagsSetting("GOFLAGS=--pgo=<file>", "--pgo=<file>"),
	goflagsSetting("GOFLAGS=-pgo", "-pgo"),
	goflagsSetting("GOFLAGS=-pgo=<missing file>", "-pgo=<file>.missing"),
	goflagsSetting("GOFLAGS=-trimpath -pgo=auto -x", "-trimpath -pgo=auto -x"),
	goenvSetting,
}

// DEFECTS.md D52's transport, witnessed from the Go command's side: every
// package load of every route (each mode, both loads of --tests=only, the
// per-pattern probe of an unresolved target, a workspace) runs with exactly
// one pgo argument, -pgo=off, whatever -pgo is inherited, and with no pgo
// entry in GOFLAGS; module discovery, the directive reads and `go env` carry
// no pgo argument. Each collection succeeds and loads the graph the fixture
// has without a profile; the probe fails as it must, naming only the
// pattern that matches nothing.
func TestEveryPackageLoadRunsWithPgoOff(t *testing.T) {
	gobin := realGo(t)
	reentry, workspace := pgoCases[4], pgoCases[9]
	routes := []struct {
		name     string
		c        pgoCase
		mode     string
		patterns []string
		loads    map[string]int
		others   []string
		probe    bool
	}{
		{"exclude", reentry, "exclude", reentry.patterns, map[string]int{"runtime": 1}, set("mod edit"), false},
		{"include", reentry, "include", reentry.patterns, map[string]int{"test": 1}, set("mod edit"), false},
		{"only", reentry, "only", reentry.patterns, map[string]int{"runtime": 1, "test": 1}, set("mod edit"), false},
		{"probe", reentry, "exclude", set("./cmd/direct", "./nosuch"), map[string]int{"runtime": 3}, set("mod edit"), true},
		{"workspace exclude", workspace, "exclude", workspace.patterns, map[string]int{"runtime": 1},
			set("work edit", "list -m"), false},
		{"workspace only", workspace, "only", workspace.patterns, map[string]int{"runtime": 1, "test": 1},
			set("work edit", "list -m"), false},
	}
	for _, rt := range routes {
		t.Run(rt.name, func(t *testing.T) {
			t.Setenv("GOWORK", rt.c.gowork)
			present, absent := pgoPair(t, rt.c)
			var want []string
			if !rt.probe {
				t.Setenv("GOFLAGS", "")
				t.Setenv("GOENV", "off")
				want = graphOf(collectIn(t, absent, rt.patterns, rt.mode))
			}
			for _, in := range pgoInheritedSettings {
				t.Run(in.name, func(t *testing.T) {
					own := t.TempDir()
					profile := filepath.Join(own, "inherited.pgo")
					if err := os.WriteFile(profile, nil, 0o644); err != nil {
						t.Fatal(err)
					}
					in.apply(t, profile, own)
					log := jsonLoggingGo(t, gobin)
					res, err := Collect(Options{Dir: present, Patterns: rt.patterns, Flags: buildctx.Flags{Tests: rt.mode}})
					label := rt.name + " " + in.name
					if rt.probe {
						if !errors.Is(err, ErrNoMatch) || !strings.HasSuffix(err.Error(), ": ./nosuch") {
							t.Errorf("%s: %v, want the zero-match error naming ./nosuch alone", label, err)
						}
					} else if err != nil {
						t.Fatalf("%s: %v", label, err)
					} else {
						assertSet(t, label+" package records", graphOf(res), want)
					}
					assertPgoTransport(t, label, readGoLog(t, log), rt.loads, rt.others...)
				})
			}
		})
	}
}
