package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// The `impact` and `who` documents (§8.4), in the form document_test.go
// established for `surface`: every document this build can produce over the
// render matrix and the test-aware modes, checked on the bytes for shape and
// against the collection behind it for values, by membership.

// impactDoc is one encoded `impact` document with the reported result it
// carries.
type impactDoc struct {
	name string
	blob []byte
	res  *collect.Result
	im   model.ImpactResult
}

// whoDoc is one encoded `who` document with what it was built from: the
// reported result for the owners shape, the subject error for the
// not_third_party one.
type whoDoc struct {
	name string
	blob []byte
	res  *collect.Result
	rep  *collect.WhoReport
	se   *reach.SubjectError
}

var (
	cachedImpactDocs []impactDoc
	cachedWhoDocs    []whoDoc
)

// modeTargets are the test-aware collections the matrix does not reach, for
// both payloads: the fixtures with test variants and with ownerless or
// surviving test-only surface. byteorder and toolsubject hold no test file,
// so they have no test-aware collection of their own to add.
var modeTargets = []struct{ dir, pattern, tests string }{
	{"testmodes", "./...", "include"},
	{"testmodes", "./...", "only"},
	{"testseeds/app", "./a", "include"},
	{"testseeds/app", "./a", "only"},
	{"onlyownerless/app", "./...", "only"},
	{"onlyownerless/app", "./lib2", "only"},
	{"onlysurvive", "./app", "include"},
	{"onlysurvive", "./app", "only"},
	{"onlyrows/app", "./lib", "include"},
	{"onlyrows/app", "./lib", "only"},
}

// impactDocuments encodes one `impact` document per direct root of every
// matrix target and every mode target. Memoized as documents() is.
func impactDocuments(t *testing.T) []impactDoc {
	t.Helper()
	if cachedImpactDocs != nil {
		return cachedImpactDocs
	}
	var out []impactDoc
	add := func(name string, res *collect.Result) {
		for _, im := range res.Reported().Impact {
			var b bytes.Buffer
			if err := ImpactJSON(&b, renderProducer, res, string(im.Root)); err != nil {
				t.Fatalf("impact %s %s: %v", name, im.Root, err)
			}
			out = append(out, impactDoc{"impact " + name + " " + string(im.Root), b.Bytes(), res, im})
		}
	}
	for _, s := range screens(t) {
		if strings.HasPrefix(s.name, "surface ") {
			add(strings.TrimPrefix(s.name, "surface "), s.res)
		}
	}
	for _, m := range modeTargets {
		add(m.dir+" "+m.pattern+" --tests="+m.tests, collectWith(t, m.dir, []string{m.pattern}, buildctx.Flags{Tests: m.tests}))
	}
	if len(out) < 40 {
		t.Fatalf("only %d `impact` documents; the properties below are being checked on almost nothing", len(out))
	}
	cachedImpactDocs = out
	return out
}

// whoDocuments encodes one `who` document per reachable external module and
// package of every matrix and mode target, each named by kind, and the
// not_third_party cases: a `local` module and its package, a first-party
// module and package, a name reading both ways with one class (versioned:
// corp.example/auth, first-party either way), a name reading both ways with
// two classes (mixedlocal), and a standard-library package, reachable only
// through a test variant, under --tests=include and --tests=only (§6.4: the
// answer carries no test-only statement).
func whoDocuments(t *testing.T) []whoDoc {
	t.Helper()
	if cachedWhoDocs != nil {
		return cachedWhoDocs
	}
	var out []whoDoc
	add := func(name string, res *collect.Result, subject, kind string) {
		var b bytes.Buffer
		if err := WhoJSON(&b, renderProducer, res, subject, kind); err != nil {
			t.Fatalf("who %s --%s %s: %v", name, kind, subject, err)
		}
		d := whoDoc{name: "who " + name + " --" + kind + " " + subject, blob: b.Bytes(), res: res}
		rep, err := res.WhoReport(subject, kind)
		var se *reach.SubjectError
		switch {
		case err == nil:
			d.rep = &rep
		case errors.As(err, &se) && se.Reason == reach.SubjectNotExternal:
			d.se = se
		default:
			t.Fatalf("who %s --%s %s: %v", name, kind, subject, err)
		}
		out = append(out, d)
	}
	for _, s := range screens(t) {
		if !strings.HasPrefix(s.name, "surface ") {
			continue
		}
		for _, q := range whoSubjects(s.res) {
			add(strings.TrimPrefix(s.name, "surface "), s.res, q[1], q[0])
		}
	}
	for _, m := range modeTargets {
		res := collectWith(t, m.dir, []string{m.pattern}, buildctx.Flags{Tests: m.tests})
		for _, q := range whoSubjects(res) {
			add(m.dir+" "+m.pattern+" --tests="+m.tests, res, q[1], q[0])
		}
	}
	for _, c := range []struct{ dir, pattern, subject, kind string }{
		{"localboundary/app", "./cmd/app", "example.com/lb/tools", model.SubjectModule},
		{"localboundary/app", "./cmd/app", "example.com/lb/tools", model.SubjectPackage},
		{"localboundary/app", "./cmd/app", "example.com/lb/tools", ""},
		{"localboundary/app", "./cmd/app", "example.com/lb/app", model.SubjectModule},
		{"localboundary/app", "./cmd/app", "example.com/lb/app/cmd/app", ""},
		{"versioned", "./cmd/v", "corp.example/auth", ""},
		{"mixedlocal", "./cmd/app", "example.com/ml/tools", ""},
	} {
		add(c.dir+" "+c.pattern, collectTarget(t, c.dir, []string{c.pattern}), c.subject, c.kind)
	}
	for _, tests := range []string{"include", "only"} {
		add("testseeds/app ./a --tests="+tests, collectWith(t, "testseeds/app", []string{"./a"}, buildctx.Flags{Tests: tests}), "testing", "")
	}
	if len(out) < 40 {
		t.Fatalf("only %d `who` documents; the properties below are being checked on almost nothing", len(out))
	}
	cachedWhoDocs = out
	return out
}

// top is a document's top-level keys and raw values.
func topLevel(t *testing.T, name string, blob []byte) map[string]json.RawMessage {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

// keysOf is a JSON object's keys, sorted.
func keysOf(t *testing.T, name string, raw json.RawMessage) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func wantKeys(t *testing.T, name, what string, raw json.RawMessage, want []string) {
	t.Helper()
	got := keysOf(t, name, raw)
	w := append([]string{}, want...)
	sort.Strings(w)
	if !slices.Equal(got, w) {
		t.Errorf("%s: %s has keys %v, want exactly %v", name, what, got, w)
	}
}

var (
	rowKeys = []string{"root", "reachable_packages", "lost_packages", "retained_by_root",
		"retained_via_local", "retained_origins", "shared", "affected_modules", "fully_removed_modules"}
	impactKeys = append(append([]string{}, rowKeys...),
		"entry_edges_removed", "module_impact", "root_still_reachable", "root_owners_after")
	ownersKeys = []string{"answer", "subject_kind", "subject", "distinct_packages", "owners",
		"requires_all_ownership_paths", "all_paths_root_owned", "unowned_path_boundaries", "unowned_path_origins"}
	notThirdPartyKeys = []string{"answer", "subject", "readings"}
)

// decodedImpact is the `impact` payload read back through §8.4's names.
type decodedImpact struct {
	Root                string   `json:"root"`
	ReachablePackages   []string `json:"reachable_packages"`
	LostPackages        []string `json:"lost_packages"`
	RetainedByRoot      []string `json:"retained_by_root"`
	RetainedViaLocal    []string `json:"retained_via_local"`
	Shared              int      `json:"shared"`
	AffectedModules     []string `json:"affected_modules"`
	FullyRemovedModules []string `json:"fully_removed_modules"`
	EntryEdgesRemoved   []struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"entry_edges_removed"`
	ModuleImpact []struct {
		Module         string `json:"module"`
		PackagesBefore int    `json:"packages_before"`
		PackagesAfter  int    `json:"packages_after"`
		PackagesLost   int    `json:"packages_lost"`
		FullyRemoved   bool   `json:"fully_removed"`
	} `json:"module_impact"`
	RootStillReachable bool     `json:"root_still_reachable"`
	RootOwnersAfter    []string `json:"root_owners_after"`
}

func decodeImpact(t *testing.T, d impactDoc) decodedImpact {
	t.Helper()
	var doc struct {
		Impact decodedImpact `json:"impact"`
	}
	if err := json.Unmarshal(d.blob, &doc); err != nil {
		t.Fatalf("%s: %v", d.name, err)
	}
	return doc.Impact
}

// decodedWho is the `who` payload read back through §8.4's names, both shapes
// at once; which fields are present is checked on the raw keys, not here.
type decodedWho struct {
	Answer           string   `json:"answer"`
	SubjectKind      string   `json:"subject_kind"`
	Subject          string   `json:"subject"`
	DistinctPackages []string `json:"distinct_packages"`
	Owners           []struct {
		Root                   string   `json:"root"`
		SubjectPackagesReached int      `json:"subject_packages_reached"`
		ShortestPath           []string `json:"shortest_path"`
	} `json:"owners"`
	RequiresAllOwnershipPaths bool     `json:"requires_all_ownership_paths"`
	AllPathsRootOwned         bool     `json:"all_paths_root_owned"`
	UnownedPathBoundaries     []string `json:"unowned_path_boundaries"`
	TestOnly                  *bool    `json:"test_only"`
	Readings                  []struct {
		Kind   string  `json:"kind"`
		Module *string `json:"module"`
	} `json:"readings"`
}

func decodeWho(t *testing.T, d whoDoc) decodedWho {
	t.Helper()
	var doc struct {
		Who decodedWho `json:"who"`
	}
	if err := json.Unmarshal(d.blob, &doc); err != nil {
		t.Fatalf("%s: %v", d.name, err)
	}
	return doc.Who
}

// An `impact` or `who` document is the envelope the `surface` document of the
// same collection carries, byte for byte, plus exactly one payload under the
// command's own key (§8.4): not `surface`, not the other command's key, and
// nothing of the payload at the top level.
func TestImpactAndWhoDocumentsCarryTheSurfaceEnvelopeAndOnePayload(t *testing.T) {
	check := func(name string, blob []byte, res *collect.Result, key string) {
		got := topLevel(t, name, blob)
		want := topLevel(t, name, encode(t, name, res).blob)
		delete(want, "surface")
		for _, other := range []string{"surface", "impact", "who", "packages", "roots", "readings", "owners"} {
			if _, ok := got[other]; ok && other != key {
				t.Errorf("%s: the document carries %q at the top level", name, other)
			}
		}
		if _, ok := got[key]; !ok {
			t.Errorf("%s: the document has no %q payload", name, key)
		}
		delete(got, key)
		if len(got) != len(want) {
			t.Errorf("%s: envelope keys differ from the surface document's", name)
		}
		for k, v := range want {
			if !bytes.Equal(got[k], v) {
				t.Errorf("%s: envelope field %q differs from the surface document's:\n%s\nagainst\n%s", name, k, got[k], v)
			}
		}
	}
	for _, d := range impactDocuments(t) {
		check(d.name, d.blob, d.res, "impact")
	}
	for _, d := range whoDocuments(t) {
		check(d.name, d.blob, d.res, "who")
	}
}

// The `impact` payload's keys are the `surface` row's followed by the four the
// table does not show; an edge is { from, to } and a module row carries §8.1's
// five fields (§8.4). Nothing else: not F0, not the shared set, not owner
// sets, not the module of a package.
func TestImpactPayloadKeys(t *testing.T) {
	for _, d := range impactDocuments(t) {
		payload := topLevel(t, d.name, d.blob)["impact"]
		wantKeys(t, d.name, "the impact payload", payload, impactKeys)
		var p struct {
			Edges []json.RawMessage `json:"entry_edges_removed"`
			Rows  []json.RawMessage `json:"module_impact"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			t.Fatal(err)
		}
		for _, e := range p.Edges {
			wantKeys(t, d.name, "an edge", e, []string{"from", "to"})
		}
		for _, r := range p.Rows {
			wantKeys(t, d.name, "a module row", r, []string{"module", "packages_before", "packages_after", "packages_lost", "fully_removed"})
		}
	}
}

// The row of an `impact` payload is the `surface` row for that root, field for
// field, and the four fields beside it are the reported result's: the
// path-merged entry edges by tail then head, §3.5's module rows by module, and
// §3.3's two facts (§8.4). Checked by membership.
func TestImpactPayloadIsTheSurfaceRowWithWhatTheTableDoesNotShow(t *testing.T) {
	for _, d := range impactDocuments(t) {
		p := decodeImpact(t, d)
		s := decode(t, encode(t, d.name, d.res))
		i := -1
		for k := range s.Surface.Roots {
			if s.Surface.Roots[k].Root == p.Root {
				i = k
			}
		}
		if i < 0 {
			t.Errorf("%s: root %s has no surface row", d.name, p.Root)
			continue
		}
		row := s.Surface.Roots[i]
		for what, pair := range map[string][2][]string{
			"reachable_packages":    {p.ReachablePackages, row.ReachablePackages},
			"lost_packages":         {p.LostPackages, row.LostPackages},
			"retained_by_root":      {p.RetainedByRoot, row.RetainedByRoot},
			"retained_via_local":    {p.RetainedViaLocal, row.RetainedViaLocal},
			"affected_modules":      {p.AffectedModules, row.AffectedModules},
			"fully_removed_modules": {p.FullyRemovedModules, row.FullyRemovedModules},
		} {
			if !slices.Equal(pair[0], pair[1]) {
				t.Errorf("%s: %s = %v, want the surface row's %v", d.name, what, pair[0], pair[1])
			}
		}
		if p.Shared != row.Shared {
			t.Errorf("%s: shared = %d, want the surface row's %d", d.name, p.Shared, row.Shared)
		}

		im := d.im
		var edges [][2]string
		for _, e := range p.EntryEdgesRemoved {
			edges = append(edges, [2]string{e.From, e.To})
		}
		var want [][2]string
		for _, e := range im.EntryEdgesRemoved {
			want = append(want, [2]string{string(e.From), string(e.To)})
		}
		sort.Slice(want, func(i, j int) bool {
			return want[i][0] < want[j][0] || want[i][0] == want[j][0] && want[i][1] < want[j][1]
		})
		if !reflect.DeepEqual(edges, want) {
			t.Errorf("%s: entry_edges_removed = %v, want %v", d.name, edges, want)
		}
		if len(p.ModuleImpact) != len(im.Modules) {
			t.Errorf("%s: %d module rows, want %d", d.name, len(p.ModuleImpact), len(im.Modules))
		} else {
			for i, m := range im.Modules {
				g := p.ModuleImpact[i]
				if g.Module != string(m.Module) || g.PackagesBefore != m.PackagesBefore || g.PackagesAfter != m.PackagesAfter ||
					g.PackagesLost != m.PackagesLost || g.FullyRemoved != m.FullyRemoved {
					t.Errorf("%s: module row %+v, want %+v", d.name, g, m)
				}
			}
		}
		if p.RootStillReachable != im.RootStillReachable {
			t.Errorf("%s: root_still_reachable = %v, want %v", d.name, p.RootStillReachable, im.RootStillReachable)
		}
		if !slices.Equal(p.RootOwnersAfter, strs(im.RootOwnersAfter)) {
			t.Errorf("%s: root_owners_after = %v, want %v", d.name, p.RootOwnersAfter, im.RootOwnersAfter)
		}
	}
}

// Every list in either payload is emitted, `[]` when empty (§8.4), and in its
// order: edges by tail then head, module rows by module, `owners` by root,
// package lists in canonical order, module lists in module-path order, and
// `shortest_path` non-empty; its path order is pinned by equality with the
// result's path in TestWhoOwnersPayloadCarriesTheReportedResult.
func TestImpactAndWhoListsAreEmittedAndOrdered(t *testing.T) {
	lists := map[string]bool{
		"reachable_packages": true, "lost_packages": true, "retained_by_root": true,
		"retained_via_local": true, "retained_origins": true, "affected_modules": true, "fully_removed_modules": true,
		"entry_edges_removed": true, "module_impact": true, "root_owners_after": true,
		"distinct_packages": true, "owners": true, "shortest_path": true,
		"unowned_path_boundaries": true, "unowned_path_origins": true, "readings": true,
	}
	var walk func(name, key string, v any)
	walk = func(name, key string, v any) {
		switch x := v.(type) {
		case nil:
			if lists[key] {
				t.Errorf("%s: list %q is null", name, key)
			}
		case []any:
			for _, e := range x {
				walk(name, key, e)
			}
		case map[string]any:
			for k, e := range x {
				walk(name, k, e)
			}
		}
	}
	sorted := func(name, what string, s []string) {
		if !slices.IsSorted(s) {
			t.Errorf("%s: %s not in canonical order: %v", name, what, s)
		}
	}
	for _, d := range impactDocuments(t) {
		var doc map[string]any
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatal(err)
		}
		walk(d.name, "", doc["impact"])
		p := decodeImpact(t, d)
		for what, s := range map[string][]string{
			"reachable_packages": p.ReachablePackages, "lost_packages": p.LostPackages,
			"retained_by_root": p.RetainedByRoot, "retained_via_local": p.RetainedViaLocal,
			"affected_modules": p.AffectedModules, "fully_removed_modules": p.FullyRemovedModules,
			"root_owners_after": p.RootOwnersAfter,
		} {
			sorted(d.name, what, s)
		}
		for i := 1; i < len(p.EntryEdgesRemoved); i++ {
			a, b := p.EntryEdgesRemoved[i-1], p.EntryEdgesRemoved[i]
			if a.From > b.From || a.From == b.From && a.To >= b.To {
				t.Errorf("%s: edges not by tail then head: %v before %v", d.name, a, b)
			}
		}
		var mods []string
		for _, m := range p.ModuleImpact {
			mods = append(mods, m.Module)
		}
		sorted(d.name, "module_impact", mods)
	}
	for _, d := range whoDocuments(t) {
		var doc map[string]any
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatal(err)
		}
		walk(d.name, "", doc["who"])
		p := decodeWho(t, d)
		sorted(d.name, "distinct_packages", p.DistinctPackages)
		sorted(d.name, "unowned_path_boundaries", p.UnownedPathBoundaries)
		var roots []string
		for _, o := range p.Owners {
			roots = append(roots, o.Root)
			if len(o.ShortestPath) == 0 {
				t.Errorf("%s: owner %s has an empty shortest_path", d.name, o.Root)
			}
		}
		sorted(d.name, "owners", roots)
	}
}

// Under --tests=only the row is projected and `entry_edges_removed` is not: it
// names the cut, made in G_test, so a root carries its edges beside an empty
// projected `reachable_packages` (§8.4). On testmodes ./... such a root exists,
// and its edges equal the --tests=include document's.
func TestEntryEdgesSurviveAnEmptyProjectedReach(t *testing.T) {
	only := collectWith(t, "testmodes", []string{"./..."}, buildctx.Flags{Tests: "only"})
	inc := collectWith(t, "testmodes", []string{"./..."}, buildctx.Flags{Tests: "include"})
	found := 0
	for _, im := range only.Reported().Impact {
		var ob, ib bytes.Buffer
		if err := ImpactJSON(&ob, renderProducer, only, string(im.Root)); err != nil {
			t.Fatal(err)
		}
		if err := ImpactJSON(&ib, renderProducer, inc, string(im.Root)); err != nil {
			t.Fatal(err)
		}
		o := decodeImpact(t, impactDoc{"only", ob.Bytes(), only, im})
		i := decodeImpact(t, impactDoc{"include", ib.Bytes(), inc, im})
		if !reflect.DeepEqual(o.EntryEdgesRemoved, i.EntryEdgesRemoved) {
			t.Errorf("%s: entry_edges_removed under only %v, under include %v; the cut is not projected",
				im.Root, o.EntryEdgesRemoved, i.EntryEdgesRemoved)
		}
		if len(o.ReachablePackages) == 0 {
			found++
			if len(o.EntryEdgesRemoved) == 0 {
				t.Errorf("%s: an empty projected reachable_packages beside no entry edge; a root exists "+
					"only because it has one (§2.6)", im.Root)
			}
			if len(o.ModuleImpact) != 0 || len(o.AffectedModules) != 0 || len(o.FullyRemovedModules) != 0 {
				t.Errorf("%s: module rows %v beside an empty projected reach", im.Root, o.ModuleImpact)
			}
		}
	}
	if found == 0 {
		t.Fatal("fixture drifted: no root of testmodes ./... has an empty projected reach under --tests=only, " +
			"so the rule was checked on nothing")
	}
}

// A module row's `packages_before` and `packages_after` count the TARGET's
// reported external packages of that module, not the root's own reach (§8.4,
// §3.5). Across every document `packages_before` is recomputed from the
// reported external packages by module; on partialmodule, §11.3's fixture,
// impact corp.example/a's row for corp.example/y counts 2 packages before the
// cut while the root's reach holds one of them, and the module is affected but
// not fully removed.
func TestModuleRowCountsTheTargetsPackagesNotTheRootsReach(t *testing.T) {
	for _, d := range impactDocuments(t) {
		rep := d.res.Reported()
		before := map[string]int{}
		for _, p := range rep.ExternalPackages {
			before[string(rep.ModuleOf[p])]++
		}
		p := decodeImpact(t, d)
		inReach := map[string]int{}
		for _, pkg := range p.ReachablePackages {
			inReach[string(rep.ModuleOf[model.PackageID(pkg)])]++
		}
		for _, m := range p.ModuleImpact {
			if m.PackagesBefore != before[m.Module] {
				t.Errorf("%s: %s packages_before = %d, want %d, the target's reported external packages of it",
					d.name, m.Module, m.PackagesBefore, before[m.Module])
			}
			if inReach[m.Module] == 0 {
				t.Errorf("%s: module row %s, no package of which is in the root's reach", d.name, m.Module)
			}
			if m.PackagesLost != m.PackagesBefore-m.PackagesAfter || m.FullyRemoved != (m.PackagesBefore > 0 && m.PackagesAfter == 0) {
				t.Errorf("%s: module row %+v does not balance", d.name, m)
			}
		}
	}

	res := collectTarget(t, "partialmodule", []string{"./cmd/app"})
	var b bytes.Buffer
	if err := ImpactJSON(&b, renderProducer, res, "corp.example/a"); err != nil {
		t.Fatal(err)
	}
	p := decodeImpact(t, impactDoc{"partialmodule", b.Bytes(), res, model.ImpactResult{}})
	inReach := 0
	for _, pkg := range p.ReachablePackages {
		if strings.HasPrefix(pkg, "corp.example/y/") {
			inReach++
		}
	}
	if inReach != 1 {
		t.Fatalf("fixture drifted: corp.example/a's reach holds %d package(s) of corp.example/y, want 1", inReach)
	}
	i := -1
	for k := range p.ModuleImpact {
		if p.ModuleImpact[k].Module == "corp.example/y" {
			i = k
		}
	}
	if i < 0 {
		t.Fatal("no module row for corp.example/y")
	}
	y := p.ModuleImpact[i]
	if y.PackagesBefore != 2 || y.PackagesAfter != 1 || y.PackagesLost != 1 || y.FullyRemoved {
		t.Errorf("corp.example/y's row is %+v; counted over the root's reach it would read 1/0/1/true", y)
	}
	if !slices.Contains(p.AffectedModules, "corp.example/y") || slices.Contains(p.FullyRemovedModules, "corp.example/y") {
		t.Errorf("corp.example/y is affected and not fully removed; affected %v, fully removed %v",
			p.AffectedModules, p.FullyRemovedModules)
	}
}

// `answer` discriminates the two `who` shapes, and each carries exactly its
// own fields (§8.4). The owners shape carries `subject_kind`; the
// not_third_party shape does not, and carries no owners, no package count and
// no removal condition - not even as an empty list or a zero. A reading is
// { kind: "package", module: M } or { kind: "module" } with no `module` key,
// and `test_only` is present exactly under --tests=only.
func TestWhoAnswerDiscriminatesTheTwoShapes(t *testing.T) {
	for _, d := range whoDocuments(t) {
		payload := topLevel(t, d.name, d.blob)["who"]
		p := decodeWho(t, d)
		switch {
		case d.rep != nil:
			if p.Answer != "owners" {
				t.Errorf("%s: answer = %q, want owners", d.name, p.Answer)
			}
			keys := ownersKeys
			if d.rep.Projected {
				keys = append(append([]string{}, ownersKeys...), "test_only")
			}
			wantKeys(t, d.name, "the owners payload", payload, keys)
			var raw struct {
				Owners []json.RawMessage `json:"owners"`
			}
			if err := json.Unmarshal(payload, &raw); err != nil {
				t.Fatal(err)
			}
			for _, o := range raw.Owners {
				wantKeys(t, d.name, "an owner", o, []string{"root", "subject_packages_reached", "shortest_path"})
			}
		case d.se != nil:
			if p.Answer != "not_third_party" {
				t.Errorf("%s: answer = %q, want not_third_party", d.name, p.Answer)
			}
			wantKeys(t, d.name, "the not_third_party payload", payload, notThirdPartyKeys)
			var raw struct {
				Readings []json.RawMessage `json:"readings"`
			}
			if err := json.Unmarshal(payload, &raw); err != nil {
				t.Fatal(err)
			}
			if len(raw.Readings) == 0 {
				t.Errorf("%s: no reading", d.name)
			}
			for i, r := range raw.Readings {
				switch p.Readings[i].Kind {
				case model.SubjectPackage:
					wantKeys(t, d.name, "a package reading", r, []string{"kind", "module"})
				case model.SubjectModule:
					wantKeys(t, d.name, "a module reading", r, []string{"kind"})
				default:
					t.Errorf("%s: reading kind %q", d.name, p.Readings[i].Kind)
				}
			}
		}
	}
}

// A not_third_party reading names its module, not its class: the module is a
// record in `modules`, whose `class` is not external, and null for a
// standard-library package (§8.4). A name whose two readings differ in class
// (mixedlocal: first-party package, `local` module) carries both, package
// first, under one `answer` and no `subject_kind`; a name reading both ways
// with one class (versioned: corp.example/auth) carries the one reading the
// answer names, the module; a standard-library package carries `module: null`.
func TestNotThirdPartyReadingsNameTheirModule(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range whoDocuments(t) {
		if d.se == nil {
			continue
		}
		p := decodeWho(t, d)
		var doc struct {
			Modules []struct {
				Module string `json:"module"`
				Class  string `json:"class"`
			} `json:"modules"`
		}
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatal(err)
		}
		class := map[string]string{}
		for _, m := range doc.Modules {
			class[m.Module] = m.Class
		}
		if p.Subject != d.se.Subject {
			t.Errorf("%s: subject = %q, want %q", d.name, p.Subject, d.se.Subject)
		}
		for i, r := range p.Readings {
			if r.Kind == model.SubjectPackage {
				if i != 0 {
					t.Errorf("%s: the package reading is not first: %v", d.name, p.Readings)
				}
				want := d.res.Reported().ModuleOf[model.PackageID(p.Subject)]
				switch {
				case want == "" && r.Module != nil:
					t.Errorf("%s: a standard-library package reading has module %q, want null", d.name, *r.Module)
				case want != "" && (r.Module == nil || *r.Module != string(want)):
					t.Errorf("%s: package reading module %v, want %s", d.name, r.Module, want)
				case r.Module != nil && class[*r.Module] == "":
					t.Errorf("%s: reading module %s is not in modules", d.name, *r.Module)
				case r.Module != nil && class[*r.Module] == string(model.External):
					t.Errorf("%s: reading module %s is external", d.name, *r.Module)
				}
			} else if c := class[p.Subject]; c == "" || c == string(model.External) {
				t.Errorf("%s: module reading %s has class %q in modules", d.name, p.Subject, c)
			}
		}
		switch {
		case strings.HasPrefix(d.name, "who mixedlocal "):
			seen["mixedlocal"] = true
			if len(p.Readings) != 2 || p.Readings[0].Kind != model.SubjectPackage || p.Readings[0].Module == nil ||
				*p.Readings[0].Module != "example.com/ml" || p.Readings[1].Kind != model.SubjectModule {
				t.Errorf("%s: readings %v, want the package reading in example.com/ml, then the module reading", d.name, p.Readings)
			}
		case strings.HasPrefix(d.name, "who versioned ") && p.Subject == "corp.example/auth":
			seen["versioned"] = true
			if len(p.Readings) != 1 || p.Readings[0].Kind != model.SubjectModule {
				t.Errorf("%s: readings %v, want the module reading alone, which is what the answer names", d.name, p.Readings)
			}
		case p.Subject == "testing":
			seen["testing"] = true
			if len(p.Readings) != 1 || p.Readings[0].Kind != model.SubjectPackage || p.Readings[0].Module != nil {
				t.Errorf("%s: readings %v, want one package reading with module null", d.name, p.Readings)
			}
		}
	}
	for _, want := range []string{"mixedlocal", "versioned", "testing"} {
		if !seen[want] {
			t.Errorf("no not_third_party document for the %s case; it measured nothing", want)
		}
	}
}

// The owners shape carries the reported result: §8.2's fields under §8.4's
// names, with `distinct_packages` and each owner's count the reported ones
// (projected under --tests=only), `all_paths_root_owned` and
// `unowned_path_boundaries` from Complete and UnresolvedBoundaries, and
// `test_only` exactly under --tests=only.
func TestWhoOwnersPayloadCarriesTheReportedResult(t *testing.T) {
	for _, d := range whoDocuments(t) {
		if d.rep == nil {
			continue
		}
		rep, o := *d.rep, d.rep.OwnershipResult
		p := decodeWho(t, d)
		if p.SubjectKind != o.SubjectKind || p.Subject != o.Subject {
			t.Errorf("%s: subject %s %s, want %s %s", d.name, p.SubjectKind, p.Subject, o.SubjectKind, o.Subject)
		}
		if !slices.Equal(p.DistinctPackages, strs(rep.Packages)) {
			t.Errorf("%s: distinct_packages = %v, want the reported %v", d.name, p.DistinctPackages, rep.Packages)
		}
		if len(p.Owners) != len(o.Owners) {
			t.Errorf("%s: %d owners, want %d", d.name, len(p.Owners), len(o.Owners))
		} else {
			for i, ow := range o.Owners {
				g := p.Owners[i]
				if g.Root != string(ow.Root) || g.SubjectPackagesReached != rep.Reached[ow.Root] ||
					!slices.Equal(g.ShortestPath, strs(ow.ShortestPath)) {
					t.Errorf("%s: owner %+v, want %s reaching %d by %v", d.name, g, ow.Root, rep.Reached[ow.Root], ow.ShortestPath)
				}
			}
		}
		if p.RequiresAllOwnershipPaths != o.RequiresAllOwnershipPaths || p.AllPathsRootOwned != o.Complete ||
			!slices.Equal(p.UnownedPathBoundaries, strs(list(o.UnresolvedBoundaries))) {
			t.Errorf("%s: condition fields %v %v %v, want %v %v %v", d.name, p.RequiresAllOwnershipPaths,
				p.AllPathsRootOwned, p.UnownedPathBoundaries, o.RequiresAllOwnershipPaths, o.Complete, o.UnresolvedBoundaries)
		}
		if (p.TestOnly != nil) != rep.Projected || (p.TestOnly != nil && *p.TestOnly != rep.TestOnly) {
			t.Errorf("%s: test_only = %v with projected %v and TestOnly %v", d.name, p.TestOnly, rep.Projected, rep.TestOnly)
		}
	}
}

// `all_paths_root_owned` and `unowned_path_boundaries` are about paths to the
// subject; the envelope's `ownership_complete` and
// `unresolved_local_boundaries` are about ownerless packages in the target,
// and neither pair is computed from the other (§8.4). On whoincomplete,
// §4.8's own example, `who corp.example/y` writes ownership_complete true with
// no local boundary beside all_paths_root_owned false naming one.
func TestAllPathsRootOwnedIsIndependentOfOwnershipComplete(t *testing.T) {
	res := collectTarget(t, "whoincomplete/app", []string{"./cmd/app"})
	var b bytes.Buffer
	if err := WhoJSON(&b, renderProducer, res, "corp.example/y", ""); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		OwnershipComplete         bool     `json:"ownership_complete"`
		UnresolvedLocalBoundaries []string `json:"unresolved_local_boundaries"`
		Who                       struct {
			Owners                []json.RawMessage `json:"owners"`
			AllPathsRootOwned     bool              `json:"all_paths_root_owned"`
			UnownedPathBoundaries []string          `json:"unowned_path_boundaries"`
		} `json:"who"`
	}
	if err := json.Unmarshal(b.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if !doc.OwnershipComplete || len(doc.UnresolvedLocalBoundaries) != 0 {
		t.Fatalf("fixture drifted: ownership_complete %v with boundaries %v; the target must be complete",
			doc.OwnershipComplete, doc.UnresolvedLocalBoundaries)
	}
	if len(doc.Who.Owners) != 2 {
		t.Fatalf("fixture drifted: %d owners, want 2", len(doc.Who.Owners))
	}
	if doc.Who.AllPathsRootOwned || !slices.Equal(doc.Who.UnownedPathBoundaries, []string{"example.com/wi/tools"}) {
		t.Errorf("all_paths_root_owned = %v with boundaries %v, want false and [example.com/wi/tools] beside "+
			"ownership_complete true", doc.Who.AllPathsRootOwned, doc.Who.UnownedPathBoundaries)
	}

	// The same independence across every owners document: a document where
	// the two disagree exists, and in every document the payload's pair is
	// the subject's own result, not a restatement of the envelope's.
	disagree := 0
	for _, d := range whoDocuments(t) {
		if d.rep == nil {
			continue
		}
		var e struct {
			OwnershipComplete bool `json:"ownership_complete"`
		}
		if err := json.Unmarshal(d.blob, &e); err != nil {
			t.Fatal(err)
		}
		if p := decodeWho(t, d); p.AllPathsRootOwned != e.OwnershipComplete {
			disagree++
		}
	}
	if disagree == 0 {
		t.Error("no owners document has all_paths_root_owned differ from ownership_complete")
	}
}

// Under --tests=only the owners shape projects `distinct_packages` and the
// per-owner counts alone, so an owner can reach 0 and stay listed, and
// `test_only` says whether no package of the subject is in P_runtime; the
// owners, paths and condition are the --tests=include document's (§8.4,
// §10.2). On onlysurvive, corp.example/r owns corp.example/m and reaches none
// of its test-only packages.
func TestWhoUnderTestsOnlyProjectsTheCountsAlone(t *testing.T) {
	var only, inc bytes.Buffer
	if err := WhoJSON(&only, renderProducer, collectWith(t, "onlysurvive", []string{"./app"}, buildctx.Flags{Tests: "only"}), "corp.example/m", model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	if err := WhoJSON(&inc, renderProducer, collectWith(t, "onlysurvive", []string{"./app"}, buildctx.Flags{Tests: "include"}), "corp.example/m", model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	o := decodeWho(t, whoDoc{name: "only", blob: only.Bytes()})
	i := decodeWho(t, whoDoc{name: "include", blob: inc.Bytes()})
	if o.TestOnly == nil || *o.TestOnly {
		t.Errorf("test_only = %v, want false: the target reaches a runtime package of corp.example/m", o.TestOnly)
	}
	if slices.Contains(keysOf(t, "include", topLevel(t, "include", inc.Bytes())["who"]), "test_only") {
		t.Error("test_only is present under --tests=include; it is omitted outside --tests=only")
	}
	zero := false
	for _, ow := range o.Owners {
		if ow.Root == "corp.example/r" && ow.SubjectPackagesReached == 0 {
			zero = true
		}
	}
	if !zero || len(o.DistinctPackages) != 1 {
		t.Errorf("under only: owners %+v, distinct %v; want corp.example/r reaching 0 and one test-only package",
			o.Owners, o.DistinctPackages)
	}
	if len(o.Owners) != len(i.Owners) {
		t.Fatalf("%d owners under only, %d under include; the owners are not projected", len(o.Owners), len(i.Owners))
	}
	for k := range o.Owners {
		if o.Owners[k].Root != i.Owners[k].Root || !slices.Equal(o.Owners[k].ShortestPath, i.Owners[k].ShortestPath) {
			t.Errorf("owner %d differs between only and include beyond its count: %+v against %+v", k, o.Owners[k], i.Owners[k])
		}
	}
	if o.AllPathsRootOwned != i.AllPathsRootOwned || !slices.Equal(o.UnownedPathBoundaries, i.UnownedPathBoundaries) ||
		o.RequiresAllOwnershipPaths != i.RequiresAllOwnershipPaths {
		t.Error("the condition differs between only and include; it is not projected")
	}
}

// Equivalent runs are byte-identical, for both payloads.
func TestImpactAndWhoDocumentsAreDeterministic(t *testing.T) {
	res := collectTarget(t, "whoincomplete/app", []string{"./cmd/app"})
	var firstImpact, firstWho []byte
	for i := 0; i < 3; i++ {
		var ib, wb bytes.Buffer
		if err := ImpactJSON(&ib, renderProducer, res, "corp.example/a"); err != nil {
			t.Fatal(err)
		}
		if err := WhoJSON(&wb, renderProducer, res, "corp.example/y", ""); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			firstImpact, firstWho = ib.Bytes(), wb.Bytes()
			continue
		}
		if !bytes.Equal(firstImpact, ib.Bytes()) || !bytes.Equal(firstWho, wb.Bytes()) {
			t.Fatal("a document differs between equivalent runs")
		}
	}
}

// A subject the command cannot answer for writes nothing: a non-root `impact`
// subject, and an ambiguous or unknown `who` subject, are the text screen's
// errors (§8.4: a run that exits 2 writes no document).
func TestUnanswerableSubjectsWriteNoDocument(t *testing.T) {
	res := collectTarget(t, "partialmodule", []string{"./cmd/app"})
	var b bytes.Buffer
	var se *SubjectError
	if err := ImpactJSON(&b, renderProducer, res, "corp.example/y"); !errors.As(err, &se) || b.Len() != 0 {
		t.Errorf("impact of a non-root: err %v, %d bytes written", err, b.Len())
	}
	if err := WhoJSON(&b, renderProducer, res, "corp.example/nosuch", ""); !errors.As(err, &se) || b.Len() != 0 {
		t.Errorf("who of an unknown subject: err %v, %d bytes written", err, b.Len())
	}
	res = collectTarget(t, "mixedclass", []string{"./cmd/app"})
	if err := WhoJSON(&b, renderProducer, res, "example.com/app/lib", ""); !errors.As(err, &se) || b.Len() != 0 {
		t.Errorf("who of an ambiguous subject: err %v, %d bytes written", err, b.Len())
	}
}
