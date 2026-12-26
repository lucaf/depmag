package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/report"
)

// Reused from candidate/corpus-report at e6793a69 after inspection.

// handDoc builds a complete surface document from per-root rows; modules
// maps each package path to its module.
func handDoc(t *testing.T, complete bool, modules map[string]string, rows ...map[string]any) *Doc {
	t.Helper()
	pkgs := []map[string]any{}
	if rows == nil {
		rows = []map[string]any{}
	}
	for p, m := range modules {
		pkgs = append(pkgs, map[string]any{"id": p, "path": p, "module": m})
	}
	for _, r := range rows {
		for _, k := range []string{"reachable_packages", "retained_by_root", "retained_via_local"} {
			if r[k] == nil {
				r[k] = []string{}
			}
		}
	}
	doc := map[string]any{
		"schema_version": 1, "target": []string{"./cmd/t"}, "effective_context": map[string]any{"toolchain": "go1.27.1"},
		"classification": map[string]any{"applied_rules": []any{}}, "findings": map[string]any{"unmatched_rules": []any{}},
		"first_party_modules": []string{"example.com/t"}, "modules": []any{}, "ownership_complete": complete,
		"unresolved_local_boundaries": []string{}, "ownerless_external_packages": 0,
		"surface": map[string]any{"external_modules": 0, "packages": pkgs, "roots": rows},
	}
	b, _ := json.Marshal(doc)
	d, err := parseDoc(b)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// TestRetentionCauses pins §14.1's classification on hand-built rows whose
// expected values were written from §3.3 and §4.8 before the code ran.
func TestRetentionCauses(t *testing.T) {
	mods := map[string]string{"a/1": "A", "a/2": "A", "b/1": "B", "c/1": "C", "c/2": "C"}
	cases := []struct {
		name  string
		rows  []map[string]any
		want  Retention
		roots map[string]string
	}{{
		name: "through another root outside S_X",
		rows: []map[string]any{
			{"root": "A", "reachable_packages": []string{"a/1"}},
			{"root": "B", "reachable_packages": []string{"b/1", "a/2"}},
		},
		want:  Retention{Roots: 2, ThroughAnotherRoot: 1, NotRetained: 1},
		roots: map[string]string{"A": throughAnotherRoot, "B": notRetained},
	}, {
		name: "through another root inside S_X",
		rows: []map[string]any{
			{"root": "A", "reachable_packages": []string{"a/1"}, "retained_by_root": []string{"a/1"}},
			{"root": "B", "reachable_packages": []string{"b/1", "a/1"}},
		},
		want:  Retention{Roots: 2, ThroughAnotherRoot: 1, NotRetained: 1, OwnInRetainedByRoot: 1},
		roots: map[string]string{"A": throughAnotherRoot, "B": notRetained},
	}, {
		name: "only via a local boundary",
		rows: []map[string]any{
			{"root": "B", "reachable_packages": []string{"b/1"}},
			{"root": "C", "reachable_packages": []string{"c/1", "c/2"}, "retained_via_local": []string{"c/2"}},
		},
		want:  Retention{Roots: 2, LocalOnly: 1, NotRetained: 1, WithLocal: 1},
		roots: map[string]string{"B": notRetained, "C": localOnly},
	}, {
		name: "both causes",
		rows: []map[string]any{
			{"root": "B", "reachable_packages": []string{"b/1", "c/1"}},
			{"root": "C", "reachable_packages": []string{"c/1", "c/2"}, "retained_by_root": []string{"c/1"}, "retained_via_local": []string{"c/2"}},
		},
		want:  Retention{Roots: 2, ThroughAnotherRoot: 1, NotRetained: 1, WithLocal: 1, OwnInRetainedByRoot: 1},
		roots: map[string]string{"B": notRetained, "C": throughAnotherRoot},
	}, {
		name: "local retention of another module",
		rows: []map[string]any{
			{"root": "A", "reachable_packages": []string{"a/1", "c/1"}, "retained_via_local": []string{"c/1"}},
		},
		want:  Retention{Roots: 1, NotRetained: 1, WithLocal: 1},
		roots: map[string]string{"A": notRetained},
	}, {
		name:  "no roots",
		want:  Retention{},
		roots: map[string]string{},
	}}
	for _, c := range cases {
		d := handDoc(t, true, mods, c.rows...)
		got, err := retention(d)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
		classes, _ := classify(d)
		byRoot := map[string]string{}
		for r, cl := range classes {
			byRoot[r] = cl.Class
		}
		if jsonOf(byRoot) != jsonOf(c.roots) {
			t.Errorf("%s: roots %v, want %v", c.name, byRoot, c.roots)
		}
	}
	if _, err := retention(handDoc(t, false, mods, map[string]any{"root": "A", "reachable_packages": []string{"a/1"}})); condOf(err) != "incomplete" {
		t.Errorf("incomplete ownership was classified: %v", err)
	}
	if _, err := retention(handDoc(t, true, mods, map[string]any{"root": "A", "reachable_packages": []string{"z/1"}})); err == nil {
		t.Error("a package with no surface.packages record was classified")
	}
}

// fixtureTargets is every fixture target internal/collect's impact tests
// analyse, by its directory under internal/collect/testdata.
var fixtureTargets = []struct {
	dir      string
	patterns []string
}{
	{"assertedexternal/app", []string{"./cmd/app"}}, {"assertedtail/app", []string{"./cmd/app"}}, {"byteorder", []string{"./a/b/...", "./a-b/..."}}, {"cgo", []string{"./cmd/c"}},
	{"classified", []string{"./app/cmd/app"}}, {"cfgescape", []string{"example.com/esc/..."}}, {"cfgmember", []string{"./a/..."}},
	{"cfgmember", []string{"./c/..."}}, {"cfgoutside", []string{"."}}, {"cfgroot", []string{"./cmd/app"}},
	{"contextroots", []string{"./cmd/app"}}, {"deadf0", []string{"./cmd/app"}}, {"diamond", []string{"./cmd/app"}}, {"dupimport", []string{"./cmd/app"}}, {"edgeremoval", []string{"./cmd/app"}},
	{"heuristiccues", []string{"./cmd/app"}}, {"impactlocal/app", []string{"./cmd/app"}}, {"localboundary/app", []string{"./cmd/app"}},
	{"localdownstream/app", []string{"./cmd/app"}}, {"localthrough/app", []string{"./cmd/app"}},
	{"matchednotreachable", []string{"./cmd/app"}}, {"mixedclass", []string{"./cmd/app"}},
	{"mixedexternal/app", []string{"./cmd/app"}}, {"mixedlocal", []string{"./cmd/app"}}, {"mixed", []string{"./..."}}, {"mixed", []string{"./both"}}, {"mixed", []string{"./reloc"}}, {"mixchain", []string{"./..."}},
	{"mixchainboth", []string{"./..."}}, {"mixdirect", []string{"./..."}}, {"mixedreading/app", []string{"./cmd/app"}},
	{"localvariant/app", []string{"./..."}}, {"mixshared", []string{"./..."}}, {"nested", []string{"./cmd/app"}}, {"outsider", []string{"."}},
	{"onlyownerless/app", []string{"./..."}}, {"onlyownerless/app", []string{"./lib2"}}, {"onlyownerless/app", []string{"./lib3"}},
	{"onlylocal/app", []string{"./lib"}}, {"onlyrows/app", []string{"./lib"}}, {"onlysurvive", []string{"./app"}}, {"overlayplain", []string{"./cmd/v"}},
	{"ownerless/app", []string{"./cmd/app"}}, {"ownedvariant/app", []string{"./..."}}, {"partialdepfixed", []string{"."}},
	{"partialmodule", []string{"./cmd/app"}}, {"rankflip", []string{"./cmd/app"}},
	{"pgodup", []string{"./cmd/m", "./cmd/other"}}, {"pgoreentry", []string{"./cmd/direct", "./cmd/reentry"}},
	{"pgoshared", []string{"./..."}}, {"pgostd", []string{"./..."}}, {"pgotestre", []string{"./cmd/..."}},
	{"pgotests", []string{"./..."}}, {"pgovariant", []string{"./..."}}, {"pgowork/app", []string{"./cmd/..."}},
	{"reentry", []string{"./cmd/direct"}},
	{"reentry", []string{"./cmd/reentry"}}, {"replacemodule", []string{"./cmd/app"}},
	{"replacewithheld/app", []string{"./cmd/app"}}, {"sharedmodule", []string{"./cmd/app"}},
	{"sharedowner", []string{"./cmd/app"}}, {"stagingmono", []string{"./cmd/app"}}, {"stagingwork", []string{"./cmd/app"}},
	{"tags", []string{"./cmd/t"}}, {"testmodes", []string{"./..."}}, {"testseeds/app", []string{"./a"}},
	{"tooldir", []string{"./..."}}, {"toolvend", []string{"./..."}}, {"toolsubject", []string{"./cmd/app", "./cmd/b"}}, {"twotargets", []string{"./cmd/alpha"}},
	{"twotargets", []string{"./cmd/beta"}}, {"variantorder", []string{"./a/..."}}, {"vendored", []string{"./cmd/v"}}, {"vendoredfork", []string{"./cmd/app"}},
	{"vendorplain", []string{"./cmd/v"}}, {"versioned", []string{"./cmd/v"}}, {"whoincomplete/app", []string{"./cmd/app"}},
	{"workoutside/app", []string{"./...", "../sib/..."}}, {"workspace", []string{"./app/..."}},
	{"wsvendor", []string{"./app/cmd/app"}}, {"xgroup", []string{"./..."}},
}

// TestRetentionAgreesWithImpact holds the derivation from a surface document
// to the analyzer's own §3.3 values on every fixture with complete
// ownership, root by root: each root is retained through another root
// exactly when its RootOwnersAfter is non-empty, retained only via a local
// boundary exactly when RootStillReachable holds with RootOwnersAfter empty,
// and not retained exactly when RootStillReachable is false. The comparison
// is of membership, each root's class against that root's impact row, not of
// how many roots each class holds.
func TestRetentionAgreesWithImpact(t *testing.T) {
	seen := map[string]int{}
	for _, ft := range fixtureTargets {
		dir, err := filepath.Abs(filepath.Join("..", "collect", "testdata", ft.dir))
		if err != nil {
			t.Fatal(err)
		}
		res, err := collect.Collect(collect.Options{Dir: dir, Patterns: ft.patterns})
		if err != nil {
			t.Fatalf("%s %v: %v", ft.dir, ft.patterns, err)
		}
		var b bytes.Buffer
		if err := report.SurfaceJSON(&b, report.Producer{}, res); err != nil {
			t.Fatal(err)
		}
		d, err := parseDoc(b.Bytes())
		if err != nil {
			t.Fatalf("%s: the emitted document does not parse: %v", ft.dir, err)
		}
		if !d.OwnershipComplete {
			if _, err := classify(d); condOf(err) != "incomplete" {
				t.Errorf("%s: incomplete ownership was classified", ft.dir)
			}
			seen["incomplete"]++
			continue
		}
		want := map[string]string{}
		for _, im := range res.Impact() {
			switch {
			case len(im.RootOwnersAfter) > 0:
				want[string(im.Root)] = throughAnotherRoot
			case im.RootStillReachable:
				want[string(im.Root)] = localOnly
			default:
				want[string(im.Root)] = notRetained
			}
		}
		got, err := classify(d)
		if err != nil {
			t.Fatalf("%s: %v", ft.dir, err)
		}
		if len(got) != len(want) {
			t.Errorf("%s %v: %d roots classified, impact has %d", ft.dir, ft.patterns, len(got), len(want))
		}
		for root, w := range want {
			g, ok := got[root]
			if !ok || g.Class != w {
				t.Errorf("%s %v: root %s derived %q; impact gives %q", ft.dir, ft.patterns, root, g.Class, w)
			}
			seen[w]++
			if ok && g.OwnInRetainedByRoot != (w == throughAnotherRoot) {
				seen["s_x differs"]++
			}
		}
	}
	for _, k := range []string{throughAnotherRoot, localOnly, notRetained, "incomplete", "s_x differs"} {
		if seen[k] == 0 {
			t.Errorf("no fixture exercises %q; the agreement above is not tested there", k)
		}
	}
	t.Logf("roots by class across the fixture matrix: %v", seen)
}

// TestFixtureTargetsAreTheImpactMatrix holds fixtureTargets to the list
// internal/collect's impact tests analyse, read from its source.
func TestFixtureTargetsAreTheImpactMatrix(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "collect", "impact_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(src), "var impactTargets = []impactTarget{")
	if !ok {
		t.Fatal("internal/collect/impact_test.go declares no impactTargets")
	}
	body, _, _ = strings.Cut(body, "\n}\n")
	entry := regexp.MustCompile(`\{"([^"]+)", \[\]string\{([^}]*)\}\}`)
	var theirs []string
	for _, m := range entry.FindAllStringSubmatch(body, -1) {
		theirs = append(theirs, m[1]+" "+strings.ReplaceAll(m[2], `"`, ""))
	}
	var ours []string
	for _, ft := range fixtureTargets {
		ours = append(ours, ft.dir+" "+strings.Join(ft.patterns, ", "))
	}
	if strings.Join(ours, "\n") != strings.Join(theirs, "\n") || len(ours) < 60 {
		t.Errorf("fixtureTargets (%d) is not internal/collect's impactTargets (%d)", len(ours), len(theirs))
	}
}

// vLocalOnly: alpha-01's root A is retained only via a local boundary (its
// own package sits in its retained_via_local and no other root reaches its
// module); B is not retained. §14.1: "Only the first counts as
// co-ownership", so alpha's rate is 0/2: the root is in the denominator and
// not in the numerator.
var vLocalOnly = spec(func(s *fxSpec) {
	a := fxRoot("A", "a/1")
	a["retained_via_local"] = []string{"a/1"}
	s.target("alpha-01").doc["surface"].(map[string]any)["roots"] = []map[string]any{a, fxRoot("B", "b/1")}
})

// TestLocalOnlyRetentionEndToEnd follows a root retained only via local
// from the archived document through the classification, the target row,
// the repository rate, the stratum's pooled rate and the generated tables.
func TestLocalOnlyRetentionEndToEnd(t *testing.T) {
	b := vLocalOnly().render().build(t)
	if len(b.Findings) != 0 {
		t.Fatalf("the local-only store reconciles with findings:\n%s", findingsOf(b))
	}
	row := targetRowOf(b, "alpha-01")
	if want := (Retention{Roots: 2, LocalOnly: 1, NotRetained: 1, WithLocal: 1}); row == nil || row.Retention != want {
		t.Fatalf("alpha-01's retention is %+v, want %+v", row, want)
	}
	d, err := deriveBase(b)
	if err != nil {
		t.Fatal(err)
	}
	alpha := repoNamed(t, d, "alpha")
	if alpha.Roots != 2 || alpha.CoOwned != 0 || alpha.LocalOnly != 1 || alpha.Rate == nil || *alpha.Rate != (Frac{0, 2}) {
		t.Fatalf("alpha: %d roots, %d co-owned, %d local-only, rate %v; want 2, 0, 1, 0/2", alpha.Roots, alpha.CoOwned, alpha.LocalOnly, alpha.Rate)
	}
	tg := tsvRow(t, tableNamed(t, baseTables(b), "targets.tsv"), "alpha-01")
	if tg["direct_roots"] != "2" || tg["retained_through_another_root"] != "0" || tg["retained_only_via_local"] != "1" {
		t.Fatalf("targets.tsv alpha-01: %v", tg)
	}
	rp := tsvRow(t, derivedTables(d)[0], "alpha")
	if rp["direct_roots"] != "2" || rp["co_owned_roots"] != "0" || rp["retained_only_via_local"] != "1" || rp["rate"] != "0/2" || rp["rate_percent"] != "0.00%" {
		t.Fatalf("repositories.tsv alpha: %v", rp)
	}
	// The application stratum's pooled rate, worked by hand (semantic
	// review NIT 9: an expectation summed from the result checks nothing):
	// alpha-01's 2 roots, none co-owned; cert-manager-03, delta-05 and
	// delta-06 one root each, alone in its target and so not retained
	// through another; beta is class C and apart. 0 co-owned of 5.
	if s := stratumNamed(t, d, "application"); s.Pooled == nil || *s.Pooled != (Frac{0, 5}) {
		t.Fatalf("application pooled rate %v, want 0/5", s.Pooled)
	}
	// And through the generated block: the retention counts name the
	// local-only sum.
	block := renderBlocks(b, d)["retention-counts"]
	if !strings.Contains(block, "| Roots retained only via a local boundary (Σ) | 1 |") || !strings.Contains(block, "non-empty | 1 | alpha-01 |") {
		t.Fatalf("retention-counts block:\n%s", block)
	}
}
