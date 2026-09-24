package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// document is one encoded `surface` document with the collection behind it.
type document struct {
	name string
	blob []byte
	res  *collect.Result
}

// documents encodes a `surface` document for every target of the render
// matrix, reusing its collections, and for the test-aware modes on the two
// fixtures that carry test variants, and for the fixture carrying both
// directory-replacement shapes. Memoized as screens is.
var cachedDocuments []document

func documents(t *testing.T) []document {
	t.Helper()
	if cachedDocuments != nil {
		return cachedDocuments
	}
	var out []document
	for _, s := range screens(t) {
		if !strings.HasPrefix(s.name, "surface ") {
			continue
		}
		out = append(out, encode(t, s.name, s.res))
	}
	for _, m := range []struct {
		dir, pattern, tests string
	}{
		{"testmodes", "./...", "include"},
		{"testmodes", "./...", "only"},
		{"testseeds/app", "./a", "include"},
		{"testseeds/app", "./a", "only"},
		{"replacewithheld/app", "./cmd/app", "exclude"},
	} {
		res := collectWith(t, m.dir, []string{m.pattern}, buildctx.Flags{Tests: m.tests})
		out = append(out, encode(t, "surface "+m.dir+" "+m.pattern+" --tests="+m.tests, res))
	}
	cachedDocuments = out
	return out
}

func collectWith(t *testing.T, dir string, patterns []string, f buildctx.Flags) *collect.Result {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata", dir))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: abs, Patterns: patterns, Flags: f})
	if err != nil {
		t.Fatalf("collecting %s %v: %v", dir, patterns, err)
	}
	return res
}

func encode(t *testing.T, name string, res *collect.Result) document {
	t.Helper()
	var b bytes.Buffer
	if err := SurfaceJSON(&b, res); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return document{name, b.Bytes(), res}
}

// decoded is the document read back through the field names §8.4 fixes.
type decoded struct {
	SchemaVersion             json.RawMessage   `json:"schema_version"`
	Target                    []string          `json:"target"`
	MatchedPackages           []string          `json:"matched_packages"`
	FirstPartyModules         []string          `json:"first_party_modules"`
	Modules                   []json.RawMessage `json:"modules"`
	OwnershipComplete         bool              `json:"ownership_complete"`
	UnresolvedLocalBoundaries []string          `json:"unresolved_local_boundaries"`
	OwnerlessExternalPackages int               `json:"ownerless_external_packages"`
	Surface                   struct {
		Packages []struct {
			ID      string   `json:"id"`
			Path    string   `json:"path"`
			Module  *string  `json:"module"`
			Imports []string `json:"imports"`
			ForTest *string  `json:"for_test"`
		} `json:"packages"`
		ExternalModules int `json:"external_modules"`
		Roots           []struct {
			Root                string   `json:"root"`
			ReachablePackages   []string `json:"reachable_packages"`
			LostPackages        []string `json:"lost_packages"`
			RetainedByRoot      []string `json:"retained_by_root"`
			RetainedViaLocal    []string `json:"retained_via_local"`
			Shared              int      `json:"shared"`
			AffectedModules     []string `json:"affected_modules"`
			FullyRemovedModules []string `json:"fully_removed_modules"`
		} `json:"roots"`
	} `json:"surface"`
}

func decode(t *testing.T, d document) decoded {
	t.Helper()
	var out decoded
	if err := json.Unmarshal(d.blob, &out); err != nil {
		t.Fatalf("%s: %v", d.name, err)
	}
	return out
}

func strs[T ~string](ids []T) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}

// The envelope's keys are §8.4's list, the payload's key is `surface`, and
// nothing else is at the top level: not `packages`, which is in the payload
// only, and not Result's `counts` or `diagnostics`. `config` is absent exactly
// when no configuration was selected (§8).
func TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload(t *testing.T) {
	envelopeKeys := []string{
		"schema_version", "target", "effective_context", "classification", "findings",
		"matched_packages", "first_party_modules", "modules", "ownership_complete",
		"unresolved_local_boundaries", "ownerless_external_packages",
	}
	for _, d := range documents(t) {
		var top map[string]json.RawMessage
		if err := json.Unmarshal(d.blob, &top); err != nil {
			t.Fatalf("%s: %v", d.name, err)
		}
		want := append(append([]string{}, envelopeKeys...), "surface")
		if d.res.Config != nil {
			want = append(want, "config")
		}
		var got []string
		for k := range top {
			got = append(got, k)
		}
		sort.Strings(got)
		sort.Strings(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: top-level keys %v, want %v", d.name, got, want)
		}
		if string(top["schema_version"]) != "1" {
			t.Errorf("%s: schema_version = %s, want the integer 1", d.name, top["schema_version"])
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(top["surface"], &payload); err != nil {
			t.Fatalf("%s: %v", d.name, err)
		}
		if len(payload) != 3 || payload["packages"] == nil || payload["external_modules"] == nil || payload["roots"] == nil {
			t.Errorf("%s: the surface payload's keys are not packages, external_modules and roots", d.name)
		}
	}
}

// §8.4: "Every list is emitted, `[]` when empty ... A field with no value is
// `null`, not omitted". Walked on the bytes: a list-valued key that decodes to
// null, or a record missing a key another record of its kind carries, is the
// defect. module.rules is the one list omitted (§8), and only when decided_by
// is not assertion.
func TestEveryListIsEmittedAndEveryFieldIsPresent(t *testing.T) {
	lists := map[string]bool{
		"target": true, "tags": true, "workspace": true, "sources": true,
		"declared_rules": true, "applied_rules": true, "excluded_by_rule": true,
		"unmatched_rules": true, "overlapping": true, "rules": true,
		"matched_packages": true, "first_party_modules": true, "modules": true,
		"unresolved_local_boundaries": true, "packages": true, "imports": true,
		"roots": true, "reachable_packages": true, "lost_packages": true,
		"retained_by_root": true, "retained_via_local": true,
		"affected_modules": true, "fully_removed_modules": true,
	}
	moduleKeys := []string{"module", "class", "decided_by", "version", "replace"}
	packageKeys := []string{"id", "path", "module", "standard", "imports", "for_test"}
	contextKeys := []string{"goos", "goarch", "cgo_enabled", "tags", "module_mode", "workspace",
		"tests", "modfile", "overlay", "declared_go", "declared_toolchain", "effective_toolchain"}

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
	has := func(name, what string, m map[string]any, keys []string) {
		for _, k := range keys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: a %s record has no %q: %v", name, what, k, m)
			}
		}
	}
	for _, d := range documents(t) {
		var doc map[string]any
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatal(err)
		}
		walk(d.name, "", doc)
		has(d.name, "effective_context", doc["effective_context"].(map[string]any), contextKeys)
		for _, m := range doc["modules"].([]any) {
			m := m.(map[string]any)
			has(d.name, "module", m, moduleKeys)
			_, hasRules := m["rules"]
			if hasRules != (m["decided_by"] == "assertion") {
				t.Errorf("%s: module %v carries rules=%v with decided_by %v; rules are present "+
					"exactly when decided_by is assertion (§8)", d.name, m["module"], hasRules, m["decided_by"])
			}
			if r, ok := m["replace"].(map[string]any); ok {
				has(d.name, "replace", r, []string{"path", "version", "rel_dir", "path_withheld"})
			}
		}
		for _, p := range doc["surface"].(map[string]any)["packages"].([]any) {
			has(d.name, "package", p.(map[string]any), packageKeys)
		}
	}
}

// Package lists in canonical package order, module lists in module-path order,
// `roots` and module records by module, imports as package lists (§8.4).
func TestDocumentListsAreInCanonicalOrder(t *testing.T) {
	sorted := func(name, what string, s []string) {
		if !slices.IsSorted(s) {
			t.Errorf("%s: %s not in canonical order: %v", name, what, s)
		}
	}
	for _, d := range documents(t) {
		doc := decode(t, d)
		sorted(d.name, "matched_packages", doc.MatchedPackages)
		sorted(d.name, "first_party_modules", doc.FirstPartyModules)
		sorted(d.name, "unresolved_local_boundaries", doc.UnresolvedLocalBoundaries)
		var mods []string
		for _, raw := range doc.Modules {
			var m struct {
				Module string `json:"module"`
			}
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			mods = append(mods, m.Module)
		}
		sorted(d.name, "modules", mods)
		var ids []string
		for _, p := range doc.Surface.Packages {
			ids = append(ids, p.ID)
			sorted(d.name, "imports of "+p.ID, p.Imports)
		}
		sorted(d.name, "packages", ids)
		var roots []string
		for _, r := range doc.Surface.Roots {
			roots = append(roots, r.Root)
			for what, s := range map[string][]string{
				"reachable_packages": r.ReachablePackages, "lost_packages": r.LostPackages,
				"retained_by_root": r.RetainedByRoot, "retained_via_local": r.RetainedViaLocal,
				"affected_modules": r.AffectedModules, "fully_removed_modules": r.FullyRemovedModules,
			} {
				sorted(d.name, r.Root+" "+what, s)
			}
		}
		sorted(d.name, "roots", roots)
	}
}

// The rows, `external_modules` and §4.8's three fields are the reported view
// (§10.2, §10.3): the sets the screen reads, projected under --tests=only.
// ownership_complete is not projected, and `packages` is the graph, every
// record the load returned and never projected (§8.4). Checked by membership,
// not by count.
func TestSurfaceDocumentCarriesTheReportedView(t *testing.T) {
	for _, d := range documents(t) {
		doc := decode(t, d)
		rep := d.res.Reported()

		if doc.OwnershipComplete != rep.Complete {
			t.Errorf("%s: ownership_complete = %v, want the reported %v", d.name, doc.OwnershipComplete, rep.Complete)
		}
		if doc.OwnerlessExternalPackages != len(rep.OwnerlessPackages) {
			t.Errorf("%s: ownerless_external_packages = %d, want %d", d.name,
				doc.OwnerlessExternalPackages, len(rep.OwnerlessPackages))
		}
		if !slices.Equal(doc.UnresolvedLocalBoundaries, strs(rep.UnresolvedLocalBoundaries)) {
			t.Errorf("%s: unresolved_local_boundaries = %v, want %v", d.name,
				doc.UnresolvedLocalBoundaries, rep.UnresolvedLocalBoundaries)
		}
		if doc.Surface.ExternalModules != len(rep.ExternalModules) {
			t.Errorf("%s: external_modules = %d, want %d", d.name, doc.Surface.ExternalModules, len(rep.ExternalModules))
		}
		if !slices.Equal(doc.MatchedPackages, strs(d.res.MatchedPackages)) {
			t.Errorf("%s: matched_packages = %v, want %v", d.name, doc.MatchedPackages, d.res.MatchedPackages)
		}

		var ids []string
		for _, p := range doc.Surface.Packages {
			ids = append(ids, p.ID)
		}
		var want []string
		for _, p := range d.res.Packages {
			want = append(want, string(p.ID))
		}
		if !slices.Equal(ids, want) {
			t.Errorf("%s: packages holds %d records, want every one of the %d the load returned",
				d.name, len(ids), len(want))
		}

		if len(doc.Surface.Roots) != len(rep.Impact) {
			t.Fatalf("%s: %d rows, want one per direct root, %d", d.name, len(doc.Surface.Roots), len(rep.Impact))
		}
		byRoot := map[string]model.ImpactResult{}
		for _, im := range rep.Impact {
			byRoot[string(im.Root)] = im
		}
		for _, r := range doc.Surface.Roots {
			im, ok := byRoot[r.Root]
			if !ok {
				t.Errorf("%s: row %s is not a direct root", d.name, r.Root)
				continue
			}
			for what, pair := range map[string][2][]string{
				"reachable_packages":    {r.ReachablePackages, strs(im.ReachablePackages)},
				"lost_packages":         {r.LostPackages, strs(im.LostPackages)},
				"retained_by_root":      {r.RetainedByRoot, strs(im.RetainedByRoot)},
				"retained_via_local":    {r.RetainedViaLocal, strs(im.RetainedViaLocal)},
				"affected_modules":      {r.AffectedModules, strs(im.AffectedModules())},
				"fully_removed_modules": {r.FullyRemovedModules, strs(im.FullyRemovedModules())},
			} {
				if !slices.Equal(pair[0], pair[1]) {
					t.Errorf("%s: %s %s = %v, want %v", d.name, r.Root, what, pair[0], pair[1])
				}
			}
			if r.Shared != len(im.SharedPackages()) {
				t.Errorf("%s: %s shared = %d, want |SharedPackages()| = %d", d.name, r.Root, r.Shared, len(im.SharedPackages()))
			}
		}
	}
}

// §8.4: `first_party_modules` is §4.3.1's set, the modules owning a matched
// package - not the modules whose class is first-party. On `versioned`, an
// assertion makes corp.example/auth first-party without its owning a matched
// package, so the two differ, which is why the set is emitted at all.
func TestFirstPartyModulesAreTheModulesOwningAMatchedPackage(t *testing.T) {
	res := collectTarget(t, "versioned", []string{"./cmd/v"})
	doc := decode(t, encode(t, "versioned", res))

	var asserted []string
	for _, m := range res.Modules {
		if m.Ownership == model.FirstParty && m.DecidedBy == model.ByAssertion {
			asserted = append(asserted, string(m.ID))
		}
	}
	if len(asserted) == 0 {
		t.Fatal("the fixture no longer has a module made first-party by assertion; the test measures nothing")
	}
	for _, m := range asserted {
		if slices.Contains(doc.FirstPartyModules, m) {
			t.Errorf("first_party_modules carries %s, first-party by assertion and owning no matched package", m)
		}
	}
	owning := map[string]bool{}
	for _, p := range res.Packages {
		if slices.Contains(res.MatchedPackages, p.ID) && p.Module != "" {
			owning[string(p.Module)] = true
		}
	}
	var want []string
	for m := range owning {
		want = append(want, m)
	}
	sort.Strings(want)
	if !slices.Equal(doc.FirstPartyModules, want) {
		t.Errorf("first_party_modules = %v, want %v", doc.FirstPartyModules, want)
	}
}

// §8.4's two directory-replacement shapes, on a fixture carrying both: inside
// the analysis root `path_withheld` is false and `rel_dir` is the path,
// relative and without a leading `./`; outside it `path_withheld` is true and
// `rel_dir` null. A directory replacement never sets `path` or `version`.
func TestDirectoryReplacementShapes(t *testing.T) {
	res := collectWith(t, "replacewithheld/app", []string{"./cmd/app"}, buildctx.Flags{})
	d := encode(t, "replacewithheld", res)
	var doc struct {
		Modules []struct {
			Module  string          `json:"module"`
			Replace json.RawMessage `json:"replace"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(d.blob, &doc); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"example.com/rw":     `null`,
		"example.com/rw/dep": `{"path":null,"version":null,"rel_dir":"dep","path_withheld":false}`,
		"example.com/rwout":  `{"path":null,"version":null,"rel_dir":null,"path_withheld":true}`,
	}
	if len(doc.Modules) != len(want) {
		t.Fatalf("%d modules, want %d", len(doc.Modules), len(want))
	}
	for _, m := range doc.Modules {
		var got bytes.Buffer
		if err := json.Compact(&got, m.Replace); err != nil {
			t.Fatal(err)
		}
		if got.String() != want[m.Module] {
			t.Errorf("%s: replace = %s, want %s", m.Module, got.String(), want[m.Module])
		}
	}
}

// A module replacement sets `path` and `version`, and leaves the directory
// fields null (§8.4). No fixture resolves one offline, so the record is built
// from the model value collection would produce.
func TestModuleReplacementShape(t *testing.T) {
	docs, err := moduleDocs([]model.Module{{
		ID: "example.com/old", Path: "example.com/old", Version: "v1.0.0",
		Ownership: model.External, DecidedBy: model.ByVersion,
		Replace: &model.Replacement{Path: "example.com/new", Version: "v2.0.0"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	blob, err := json.Marshal(docs[0])
	if err != nil {
		t.Fatal(err)
	}
	want := `{"module":"example.com/old","class":"external","decided_by":"version","version":"v1.0.0",` +
		`"replace":{"path":"example.com/new","version":"v2.0.0","rel_dir":null,"path_withheld":null}}`
	if string(blob) != want {
		t.Errorf("got  %s\nwant %s", blob, want)
	}
}

// A directory replacement collection recorded no location for fits no §8.4
// shape, and writes no document rather than guess one.
func TestUnlocatedDirectoryReplacementWritesNoDocument(t *testing.T) {
	_, err := moduleDocs([]model.Module{{
		ID: "example.com/x", Path: "example.com/x", Ownership: model.Local,
		DecidedBy: model.ByVersion, Replace: &model.Replacement{Path: "../x"},
	}})
	if err == nil {
		t.Fatal("a directory replacement with neither rel_dir nor path_withheld was encoded")
	}
}

// matched_packages and packages are at variant identity (§8, §8.4, §10.3):
// under --tests=include the base package and its test variant are distinct
// entries, and a variant record carries `for_test`, null on every other.
func TestVariantIdentitySurvivesIntoTheDocument(t *testing.T) {
	res := collectWith(t, "testseeds/app", []string{"./a"}, buildctx.Flags{Tests: "include"})
	doc := decode(t, encode(t, "testseeds include", res))

	const (
		base    = "example.com/app/a"
		variant = "example.com/app/a [example.com/app/a.test]"
	)
	for _, id := range []string{base, variant} {
		if n := count(doc.MatchedPackages, id); n != 1 {
			t.Errorf("matched_packages carries %q %d times, want 1", id, n)
		}
	}
	found := false
	for _, p := range doc.Surface.Packages {
		if (p.ForTest != nil) != strings.Contains(p.ID, " [") {
			t.Errorf("package %s: for_test = %v", p.ID, p.ForTest)
		}
		if p.ID == variant {
			found = true
			if p.Path != base || p.ForTest == nil || *p.ForTest != base {
				t.Errorf("variant record %+v: want path and for_test %s", p, base)
			}
		}
	}
	if !found {
		t.Errorf("packages has no record %q", variant)
	}
}

func count(s []string, v string) int {
	n := 0
	for _, x := range s {
		if x == v {
			n++
		}
	}
	return n
}

// §8.4: `modules`, `first_party_modules` and every list above are the same
// under every test mode except the reported ones; `packages` is never
// projected. Under --tests=only the rows are projected while the graph is not:
// the `only` document's `packages` equals the `include` document's.
func TestPackagesAreNotProjected(t *testing.T) {
	inc := decode(t, encode(t, "include", collectWith(t, "testmodes", []string{"./..."}, buildctx.Flags{Tests: "include"})))
	only := decode(t, encode(t, "only", collectWith(t, "testmodes", []string{"./..."}, buildctx.Flags{Tests: "only"})))
	if !reflect.DeepEqual(inc.Surface.Packages, only.Surface.Packages) {
		t.Error("packages differ between --tests=include and --tests=only; the graph is never projected")
	}
	if !slices.Equal(inc.MatchedPackages, only.MatchedPackages) {
		t.Error("matched_packages differ between include and only; it is identity, not projected")
	}
}

// Canonical output carries no machine-local path (§9.4): not the fixture's
// directory, GOROOT, the home directory or the working directory - checked on
// every document, the out-of-root replacement included.
func TestNoMachineLocalPathInADocument(t *testing.T) {
	needles := []string{runtime.GOROOT(), os.Getenv("HOME")}
	if wd, err := os.Getwd(); err == nil {
		needles = append(needles, wd)
	}
	if abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata")); err == nil {
		needles = append(needles, abs)
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			needles = append(needles, real)
		}
	}
	for _, d := range documents(t) {
		for _, n := range needles {
			if n != "" && n != "/" && bytes.Contains(d.blob, []byte(n)) {
				t.Errorf("%s: the document contains a machine-local path: %s", d.name, n)
			}
		}
	}
}

// Equivalent runs are byte-identical.
func TestDocumentIsDeterministic(t *testing.T) {
	var first []byte
	for i := 0; i < 3; i++ {
		d := encode(t, "sharedowner", collectTarget(t, "sharedowner", []string{"./cmd/app"}))
		if i == 0 {
			first = d.blob
			continue
		}
		if !bytes.Equal(first, d.blob) {
			t.Fatal("the document differs between equivalent runs")
		}
	}
}
