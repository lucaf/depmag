package report

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// `who --packages` (§6.4, ADR-0007): one row per reported package path, in
// path order, each naming owners(p) in root order, an ownerless package in
// its place. The expected rows below were derived by hand from each
// fixture's sources, before the section existed; none was copied from this
// build's output. Where ADR-0007 measured a case at afffdd3 (its Worked
// membership table and its package-subject measurements, 18 of these) it
// agrees; the testmodes, localvariant y, sharedmodule, onlyrows package and
// ownerless package cases it did not measure. Rows are written relative to corp.example/, as
// "path: owner owner" or "path: -" for an ownerless path.
type packagesCase struct {
	dir, pattern, tests, subject, kind string
	rows                               []string
	// counts, when set, is every owner's reported count, by root relative to
	// corp.example/; complete, when set, is all_paths_root_owned.
	counts   map[string]int
	complete *bool
}

var isComplete, isIncomplete = true, false

var packagesCases = []packagesCase{
	// --tests=only: the rows are the projected packages, with G_test's owner
	// sets (§10.2, ADR-0007 D1-D3).
	//
	// onlyrows: an ownerless row between owned rows, which ownerless-first
	// and ownerless-last both fail; the zero-count owner r, in no row; the
	// counts a 1 + c 2 beside a distinct total of 3.
	{"onlyrows/app", "./lib", "only", "corp.example/m", model.SubjectModule,
		[]string{"m/p1: c", "m/p2: -", "m/p3: a c"}, map[string]int{"a": 1, "c": 2, "r": 0}, &isIncomplete},
	{"onlysurvive", "./app", "only", "corp.example/m", model.SubjectModule,
		[]string{"m/m2: m"}, map[string]int{"m": 1, "r": 0}, &isComplete},
	{"onlyownerless/app", "./...", "only", "corp.example/t", model.SubjectModule,
		[]string{"t: -"}, map[string]int{}, &isIncomplete},
	{"localvariant/app", "./...", "only", "corp.example/e", model.SubjectModule,
		nil, map[string]int{"x": 0, "y": 0}, &isIncomplete},
	{"ownedvariant/app", "./...", "only", "corp.example/e", model.SubjectModule,
		nil, map[string]int{"y": 0}, &isIncomplete},
	// Condition A: overlapping counts. One row naming both owners, so the
	// distinct total 1 is less than the sum of the counts, 1 + 1.
	{"testmodes", "./...", "only", "corp.example/both", model.SubjectModule,
		[]string{"both/testkit: both only"}, map[string]int{"both": 1, "only": 1}, &isComplete},

	// §11's test-only route passing through a runtime package: G_test holds
	// a route to tdep through the runtime package x, which a walk that does
	// not stop at F0 would make a false owner. The one row names tdep alone.
	{"testmodes", "./...", "only", "corp.example/tdep", model.SubjectModule,
		[]string{"tdep: tdep"}, map[string]int{"tdep": 1}, nil},
	{"testmodes", "./...", "only", "corp.example/tdep", model.SubjectPackage,
		[]string{"tdep: tdep"}, map[string]int{"tdep": 1}, nil},

	// --tests=include: every subject path, runtime and test-only alike.
	{"onlyrows/app", "./lib", "include", "corp.example/m", model.SubjectModule,
		[]string{"m: r", "m/p1: c", "m/p2: -", "m/p3: a c"}, map[string]int{"a": 1, "c": 2, "r": 1}, &isIncomplete},
	{"onlysurvive", "./app", "include", "corp.example/m", model.SubjectModule,
		[]string{"m: m r", "m/m2: m"}, map[string]int{"m": 2, "r": 1}, &isComplete},
	// Variant aggregation: e's owners are the union over two variant nodes,
	// and ownedvariant's e is owned although its base variant is reached
	// only through a local module.
	{"localvariant/app", "./...", "include", "corp.example/e", model.SubjectModule,
		[]string{"e: x y"}, nil, &isIncomplete},
	{"ownedvariant/app", "./...", "include", "corp.example/e", model.SubjectModule,
		[]string{"e: y"}, map[string]int{"y": 1}, &isIncomplete},
	// y is reached only as a test variant, so a lookup of its owners by
	// path string would read it ownerless; the subject is complete, so
	// the --packages screen's A3 (CheckRows) would also refuse that.
	{"localvariant/app", "./...", "include", "corp.example/y", model.SubjectModule,
		[]string{"y: y"}, map[string]int{"y": 1}, &isComplete},
	{"onlyownerless/app", "./...", "include", "corp.example/e", model.SubjectModule,
		[]string{"e: -", "e/et: e"}, map[string]int{"e": 1}, &isIncomplete},

	// --tests=exclude.
	//
	// whoincomplete: root order (a, b) is not count order (b 2, a 1), and a
	// swap of the two rows' owner sets keeps every count. Not one row is
	// ownerless, yet the subject is incomplete: A3's converse fails.
	{"whoincomplete/app", "./cmd/app", "", "corp.example/y", model.SubjectModule,
		[]string{"y/p1: a b", "y/p2: b"}, map[string]int{"a": 1, "b": 2}, &isIncomplete},
	// §11's local module on the only path to external code: both packages
	// ownerless, and each keeps its row.
	{"ownerless/app", "./cmd/app", "", "corp.example/e", model.SubjectModule,
		[]string{"e: -", "e/sub: -"}, map[string]int{}, &isIncomplete},
	{"ownedvariant/app", "./...", "", "corp.example/e", model.SubjectModule,
		[]string{"e: -"}, map[string]int{}, &isIncomplete},
	// §11's reverse shared module: two owners, one per package.
	{"sharedmodule", "./cmd/app", "", "corp.example/y", model.SubjectModule,
		[]string{"y/p1: a", "y/p2: b"}, map[string]int{"a": 1, "b": 1}, &isComplete},
	{"onlyrows/app", "./lib", "", "corp.example/m", model.SubjectModule,
		[]string{"m: r"}, map[string]int{"r": 1}, &isComplete},

	// Condition B, package subjects: the package's own row, never its
	// module's other packages. The onlyrows module has four rows under
	// include, so m/p3 alone, and m/p2 kept although ownerless, separate a
	// package query from a module one.
	{"onlyrows/app", "./lib", "include", "corp.example/m/p3", model.SubjectPackage,
		[]string{"m/p3: a c"}, map[string]int{"a": 1, "c": 1}, &isComplete},
	{"onlyrows/app", "./lib", "include", "corp.example/m/p3", "",
		[]string{"m/p3: a c"}, map[string]int{"a": 1, "c": 1}, &isComplete},
	{"onlyrows/app", "./lib", "include", "corp.example/m/p2", model.SubjectPackage,
		[]string{"m/p2: -"}, map[string]int{}, &isIncomplete},
	{"onlyrows/app", "./lib", "only", "corp.example/m/p2", model.SubjectPackage,
		[]string{"m/p2: -"}, map[string]int{}, &isIncomplete},
	{"ownerless/app", "./cmd/app", "", "corp.example/e", model.SubjectPackage,
		[]string{"e: -"}, map[string]int{}, &isIncomplete},
	// The empty projection: a runtime package under --tests=only has no
	// row, while its G_test owners stay listed at zero.
	{"onlysurvive", "./app", "only", "corp.example/m", model.SubjectPackage,
		nil, map[string]int{"m": 0, "r": 0}, &isComplete},
	{"onlysurvive", "./app", "only", "corp.example/m/m2", model.SubjectPackage,
		[]string{"m/m2: m"}, map[string]int{"m": 1}, &isComplete},
	{"localvariant/app", "./...", "include", "corp.example/e", model.SubjectPackage,
		[]string{"e: x y"}, map[string]int{"x": 1, "y": 1}, &isIncomplete},
	{"ownedvariant/app", "./...", "include", "corp.example/e", model.SubjectPackage,
		[]string{"e: y"}, map[string]int{"y": 1}, &isIncomplete},
}

// expectedSection is the section packageRows prints for c's rows, on a
// subject that resolved to kind.
func expectedSection(c packagesCase, kind string) string {
	where := "in this module"
	if kind == model.SubjectPackage {
		where = "at this import path"
	}
	heading := "Per-package owners"
	if c.tests == "only" {
		heading += " on the test-only surface"
		where += " on the test-only surface"
	}
	lines := []string{heading}
	if len(c.rows) == 0 {
		return heading + "\n  none: no package of this subject is on the test-only surface"
	}
	lines = append(lines, "  "+plural(len(c.rows), "reachable package")+" "+where+", each listed once")
	for _, r := range c.rows {
		path, owners, _ := strings.Cut(r, ": ")
		lines = append(lines, "  corp.example/"+path)
		if owners == "-" {
			lines = append(lines, "    ownerless: no direct root reaches it")
			continue
		}
		for _, o := range strings.Fields(owners) {
			lines = append(lines, "    corp.example/"+o)
		}
	}
	return strings.Join(lines, "\n")
}

// TestWhoPackagesRows holds each case's section to its hand-derived rows,
// exactly: which paths, their order, each row's owners and their order, and
// the ownerless wording. The counts and completeness are checked beside them,
// never instead: a cardinality-preserving reassignment of owners passes both.
func TestWhoPackagesRows(t *testing.T) {
	for _, c := range packagesCases {
		name := c.dir + " " + c.pattern + " --tests=" + c.tests + " --" + c.kind + " " + c.subject
		t.Run(name, func(t *testing.T) {
			res := collectMode(t, c.dir, []string{c.pattern}, c.tests)
			var b bytes.Buffer
			if err := WhoPackages(&b, renderProducer, res, c.subject, c.kind); err != nil {
				t.Fatal(err)
			}
			out := b.String()
			rep, err := res.WhoReport(c.subject, c.kind)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := block(out, "Per-package owners"), expectedSection(c, rep.SubjectKind); got != want {
				t.Errorf("section:\n%s\nwant:\n%s\nscreen:\n%s", got, want, out)
			}
			// Placement (ADR-0007 C4): after the owners block, before Ownership.
			if i, j, k := strings.Index(out, "\nDirect-root owners\n"), strings.Index(out, "\nPer-package owners"),
				strings.Index(out, "\nOwnership\n"); !(i >= 0 && i < j && j < k) {
				t.Errorf("the section is not between the owners and Ownership:\n%s", out)
			}
			// ... and after the overlap note, where there is one.
			if n := strings.Index(out, "Do not add up the counts above."); n >= 0 && n > strings.Index(out, "\nPer-package owners") {
				t.Errorf("the section precedes the overlap note:\n%s", out)
			}

			if c.counts != nil {
				got := map[string]int{}
				for _, ow := range rep.Owners {
					got[strings.TrimPrefix(string(ow.Root), "corp.example/")] = rep.Reached[ow.Root]
				}
				if !mapsEqual(got, c.counts) {
					t.Errorf("owner counts %v, want %v", got, c.counts)
				}
			}
			if c.complete != nil && rep.Complete != *c.complete {
				t.Errorf("all_paths_root_owned %v, want %v", rep.Complete, *c.complete)
			}
			// Condition A: a distinct total below the sum of the counts is
			// what the overlap note is for.
			if c.subject == "corp.example/both" {
				sum := 0
				for _, n := range rep.Reached {
					sum += n
				}
				if len(rep.Packages) != 1 || sum != 2 {
					t.Errorf("distinct %d, sum of counts %d; want 1 < 2", len(rep.Packages), sum)
				}
			}
		})
	}
}

func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// TestWhoPackagesAgreesWithTheDocuments holds the rows of every `who`
// document this package builds - every reachable external module and package
// of the render matrix and the mode targets - to what the documents say, and
// the screens to Who's:
//
//   - A1: one row per path of distinct_packages, in that order;
//   - A2: the rows naming an owner number its subject_packages_reached;
//   - the join (§8.4, ADR-0007 D4): a row's owners are the roots whose
//     reachable_packages, in the surface document of the same identity,
//     contain its path - so `--json`, which carries no rows (J1), loses
//     nothing;
//   - a row's owners are those `who --package` names for its path;
//   - with --packages, an external subject's screen is Who's plus the
//     section, and any other answer is Who's byte for byte.
//
// The join and the package subject are separate computations from the rows:
// the first is the surface aggregation, the second another reach.Who.
func TestWhoPackagesAgreesWithTheDocuments(t *testing.T) {
	surfaces := map[*collect.Result]map[model.PackageID][]model.ModuleID{}
	join := func(res *collect.Result) map[model.PackageID][]model.ModuleID {
		if j, ok := surfaces[res]; ok {
			return j
		}
		var b bytes.Buffer
		if err := SurfaceJSON(&b, renderProducer, res); err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Surface struct {
				Roots []struct {
					Root              model.ModuleID    `json:"root"`
					ReachablePackages []model.PackageID `json:"reachable_packages"`
				} `json:"roots"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(b.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		j := map[model.PackageID][]model.ModuleID{}
		for _, r := range doc.Surface.Roots {
			for _, p := range r.ReachablePackages {
				j[p] = append(j[p], r.Root)
			}
		}
		for p := range j {
			model.SortIDs(j[p])
		}
		surfaces[res] = j
		return j
	}

	rows, ownerless, projectedOut := 0, 0, 0
	for _, d := range whoDocuments(t) {
		var plain, detail bytes.Buffer
		subject, kind := whoDocSubject(t, d)
		if err := Who(&plain, renderProducer, d.res, subject, kind); err != nil {
			t.Fatal(err)
		}
		if err := WhoPackages(&detail, renderProducer, d.res, subject, kind); err != nil {
			t.Fatal(err)
		}
		if d.rep == nil {
			if detail.String() != plain.String() {
				t.Errorf("%s: --packages changed a not-third-party answer:\n%s\n---\n%s", d.name, detail.String(), plain.String())
			}
			continue
		}
		section := block(detail.String(), "Per-package owners")
		if section == "" || strings.Replace(detail.String(), "\n"+section+"\n", "", 1) != plain.String() {
			t.Errorf("%s: the --packages screen is not Who's plus one section:\n%s\n---\n%s", d.name, detail.String(), plain.String())
		}

		var doc struct {
			Who struct {
				DistinctPackages []model.PackageID `json:"distinct_packages"`
				Owners           []struct {
					Root    model.ModuleID `json:"root"`
					Reached int            `json:"subject_packages_reached"`
				} `json:"owners"`
			} `json:"who"`
		}
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatal(err)
		}
		got := make([]model.PackageID, len(d.rep.Rows))
		named := map[model.ModuleID]int{}
		for i, r := range d.rep.Rows {
			got[i] = r.Package
			for _, m := range r.Owners {
				named[m]++
			}
		}
		if !slices.Equal(got, doc.Who.DistinctPackages) {
			t.Errorf("%s: A1: rows %v, distinct_packages %v", d.name, got, doc.Who.DistinctPackages)
		}
		for _, ow := range doc.Who.Owners {
			if named[ow.Root] != ow.Reached {
				t.Errorf("%s: A2: %s is named in %d rows and reaches %d", d.name, ow.Root, named[ow.Root], ow.Reached)
			}
			delete(named, ow.Root)
		}
		if len(named) != 0 {
			t.Errorf("%s: rows name roots the owners block does not: %v", d.name, named)
		}

		j := join(d.res)
		for _, r := range d.rep.Rows {
			rows++
			if len(r.Owners) == 0 {
				ownerless++
			}
			if !slices.Equal(r.Owners, j[r.Package]) && !(len(r.Owners) == 0 && len(j[r.Package]) == 0) {
				t.Errorf("%s: row %s names %v, the surface join %v", d.name, r.Package, r.Owners, j[r.Package])
			}
			if kind == model.SubjectPackage {
				continue
			}
			pkg, err := d.res.WhoReport(string(r.Package), model.SubjectPackage)
			if err != nil {
				t.Fatalf("%s: who --package %s: %v", d.name, r.Package, err)
			}
			if len(pkg.Rows) != 1 || pkg.Rows[0].Package != r.Package ||
				!slices.Equal(pkg.Rows[0].Owners, r.Owners) {
				t.Errorf("%s: row %s names %v, who --package %s has rows %v", d.name, r.Package, r.Owners, r.Package, pkg.Rows)
			}
		}
		if d.rep.Projected && len(d.rep.Rows) < len(d.rep.OwnershipResult.DistinctPackages) {
			projectedOut++
		}
	}
	// Not vacuous: rows were compared, ownerless ones among them, and some
	// subject had a package projected out of its rows.
	if rows < 40 || ownerless == 0 || projectedOut == 0 {
		t.Fatalf("compared %d rows, %d ownerless, %d subjects with projected-out packages; "+
			"the properties are being checked on almost nothing", rows, ownerless, projectedOut)
	}
}

// whoDocSubject is the subject and kind a whoDoc was built for, read back
// from its name: "who <target> --<kind> <subject>".
func whoDocSubject(t *testing.T, d whoDoc) (string, string) {
	t.Helper()
	i := strings.LastIndex(d.name, " --")
	if i < 0 {
		t.Fatalf("%q is not a who document name", d.name)
	}
	kind, subject, ok := strings.Cut(d.name[i+3:], " ")
	if !ok {
		t.Fatalf("%q is not a who document name", d.name)
	}
	return subject, kind
}

// TestWhoPackagesRefusesInconsistentRowsBeforePrinting holds A3's call to
// the terminal `--packages` screen: given rows WhoReport would never build,
// one ownerless on a complete subject, WhoPackages refuses and writes
// nothing, while Who prints its screen from the same report. The rows come
// from a real result (onlysurvive under --tests=include, corp.example/m,
// complete), with one row's owners erased on the way to the screen.
// `--json` and Result.Who read collect.WhoReport, which evaluates no A3
// (internal/collect's TestWhoReportLeavesA3ToTheDetailScreen).
func TestWhoPackagesRefusesInconsistentRowsBeforePrinting(t *testing.T) {
	res := collectMode(t, "onlysurvive", []string{"./app"}, "include")
	t.Cleanup(func() { whoReportOf = (*collect.Result).WhoReport })
	whoReportOf = func(r *collect.Result, subject, kind string) (collect.WhoReport, error) {
		rep, err := r.WhoReport(subject, kind)
		if err != nil || !rep.Complete {
			t.Fatalf("fixture drifted: corp.example/m is not answered as complete: %v", err)
		}
		erased := false
		for i := range rep.Rows {
			if rep.Rows[i].Package == "corp.example/m/m2" {
				rep.Rows[i].Owners, erased = nil, true
			}
		}
		if !erased {
			t.Fatal("fixture drifted: corp.example/m/m2 has no row")
		}
		return rep, nil
	}

	var b bytes.Buffer
	err := WhoPackages(&b, renderProducer, res, "corp.example/m", model.SubjectModule)
	if err == nil || !strings.Contains(err.Error(), "lists corp.example/m/m2 as ownerless") {
		t.Errorf("WhoPackages did not refuse an ownerless row on a complete subject: %v", err)
	}
	if b.Len() != 0 {
		t.Errorf("WhoPackages wrote a partial screen before refusing:\n%s", b.String())
	}
	b.Reset()
	if err := Who(&b, renderProducer, res, "corp.example/m", model.SubjectModule); err != nil || b.Len() == 0 {
		t.Errorf("plain Who evaluated A3, or printed nothing: %v", err)
	}
}
