package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
// matrix, reusing its collections, and for the cases no matrix target
// reaches: a non-empty build-tag set; the test-aware modes on the fixtures
// with test variants and with ownerless test-only surface; both replacement
// fixtures; and two configurations (below). Memoized as screens is.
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
		{"tags", "./cmd/t", "exclude"},
		{"testmodes", "./...", "include"},
		{"testmodes", "./...", "only"},
		{"testseeds/app", "./a", "include"},
		{"testseeds/app", "./a", "only"},
		{"onlyownerless/app", "./...", "include"},
		{"onlyownerless/app", "./...", "only"},
		{"onlyownerless/app", "./lib2", "only"},
		{"ownedvariant/app", "./...", "include"},
		{"replacewithheld/app", "./cmd/app", "exclude"},
		{"replacemodule", "./cmd/app", "exclude"},
	} {
		f := buildctx.Flags{Tests: m.tests}
		if m.dir == "tags" {
			// A non-empty effective_context.tags, which no other document has.
			f.Tags = "gated"
		}
		res := collectWith(t, m.dir, []string{m.pattern}, f)
		out = append(out, encode(t, "surface "+m.dir+" "+m.pattern+" --tests="+m.tests+" --tags="+f.Tags, res))
	}
	// A configuration outside the analysis root that declares nothing (§8,
	// §11): `path` omitted, the explicit source without `owner`, and every
	// classification list `[]`. And one asserting a target-owning module
	// first-party, which leaves it in first_party_modules with decided_by
	// assertion (§4.3: "applied, changes nothing").
	empty := writeConfig(t, `{"ownership":{}}`)
	out = append(out, encode(t, "surface twotargets ./cmd/alpha --config <empty, outside>",
		collectConfig(t, "twotargets", "./cmd/alpha", empty)))
	out = append(out, encode(t, "surface versioned ./cmd/v <target module asserted>", assertedVend(t)))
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

// configDir holds the configurations documents() writes, outside every
// fixture's analysis root; TestNoMachineLocalPathInADocument checks it.
var configDir string

// tempRoots are the temporary analysis roots documents() collected in, which
// TestNoMachineLocalPathInADocument checks for as well.
var tempRoots []string

// TestMain removes configDir, which outlives any one test because documents()
// is memoized across them.
func TestMain(m *testing.M) {
	code := m.Run()
	if configDir != "" {
		os.RemoveAll(configDir)
	}
	os.Exit(code)
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	if configDir == "" {
		dir, err := os.MkdirTemp("", "depmag-config")
		if err != nil {
			t.Fatal(err)
		}
		configDir = dir
	}
	f, err := os.CreateTemp(configDir, "*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(body); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

func collectConfig(t *testing.T, dir, pattern, config string) *collect.Result {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata", dir))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: abs, Patterns: []string{pattern}, Config: config})
	if err != nil {
		t.Fatalf("collecting %s %s --config: %v", dir, pattern, err)
	}
	return res
}

// assertedVend is `versioned` with its configuration replaced by one asserting
// the target-owning module example.com/vend first-party. A copy, because an
// explicit --config beside the fixture's own .depmag.json is refused (§4.6).
func assertedVend(t *testing.T) *collect.Result {
	t.Helper()
	src, err := filepath.Abs(filepath.Join("..", "collect", "testdata", "versioned"))
	if err != nil {
		t.Fatal(err)
	}
	dst, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tempRoots = append(tempRoots, dst)
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dst, ".depmag.json")
	if err := os.Chmod(cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"ownership":{"first_party":["example.com/vend"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: dst, Patterns: []string{"./cmd/v"}})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func encode(t *testing.T, name string, res *collect.Result) document {
	t.Helper()
	var b bytes.Buffer
	if err := SurfaceJSON(&b, renderProducer, res); err != nil {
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
		"schema_version", "producer", "target", "target_locations", "effective_context", "classification", "findings",
		"matched_packages", "first_party_modules", "modules", "ownership_complete",
		"unresolved_local_boundaries", "ownerless_external_packages", "ownerless_origins",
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
		"target": true, "tags": true, "tool_tags": true, "workspace": true, "sources": true,
		"declared_rules": true, "applied_rules": true, "excluded_by_rule": true,
		"unmatched_rules": true, "overlapping": true, "rules": true,
		"matched_packages": true, "first_party_modules": true, "modules": true,
		"unresolved_local_boundaries": true, "packages": true, "imports": true,
		"roots": true, "reachable_packages": true, "lost_packages": true,
		"retained_by_root": true, "retained_via_local": true, "retained_origins": true, "ownerless_origins": true,
		"affected_modules": true, "fully_removed_modules": true,
	}
	moduleKeys := []string{"module", "class", "decided_by", "version", "replace"}
	packageKeys := []string{"id", "path", "module", "standard", "imports", "for_test"}
	contextKeys := []string{"goos", "goarch", "cgo", "tags", "tool_tags", "gofips140", "module_mode", "modfile", "overlay",
		"workspace", "tests", "toolchain", "declared_go", "declared_toolchain"}
	rowKeys := []string{"root", "reachable_packages", "lost_packages", "retained_by_root",
		"retained_via_local", "retained_origins", "shared", "affected_modules", "fully_removed_modules"}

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
		var got []string
		for k := range m {
			got = append(got, k)
		}
		want := append([]string{}, keys...)
		sort.Strings(got)
		sort.Strings(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: a %s record has keys %v, want exactly %v", name, what, got, want)
		}
	}
	for _, d := range documents(t) {
		var doc map[string]any
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatal(err)
		}
		walk(d.name, "", doc)
		has(d.name, "effective_context", doc["effective_context"].(map[string]any), contextKeys)
		has(d.name, "classification", doc["classification"].(map[string]any),
			[]string{"applied_rules", "excluded_by_rule", "excluded_total"})
		has(d.name, "excluded_total", doc["classification"].(map[string]any)["excluded_total"].(map[string]any),
			[]string{"modules", "packages"})
		has(d.name, "findings", doc["findings"].(map[string]any), []string{"unmatched_rules", "overlapping"})
		// Every rule object is { class, pattern }, every exclusion row
		// { rule, modules, packages } and every overlap { module, rules } (§8):
		// a figure missing would decode as 0 and read as one never computed.
		var ruleObjects func(v any)
		ruleObjects = func(v any) {
			switch x := v.(type) {
			case []any:
				for _, e := range x {
					ruleObjects(e)
				}
			case map[string]any:
				for k, e := range x {
					switch k {
					case "declared_rules", "applied_rules", "unmatched_rules", "rules":
						for _, r := range e.([]any) {
							has(d.name, k+" entry", r.(map[string]any), []string{"class", "pattern"})
						}
					case "rule":
						has(d.name, "rule", e.(map[string]any), []string{"class", "pattern"})
					case "excluded_by_rule":
						for _, r := range e.([]any) {
							has(d.name, "excluded_by_rule entry", r.(map[string]any), []string{"rule", "modules", "packages"})
						}
					case "overlapping":
						for _, o := range e.([]any) {
							has(d.name, "overlapping entry", o.(map[string]any), []string{"module", "rules"})
						}
					}
					ruleObjects(e)
				}
			}
		}
		ruleObjects(doc)
		if c, ok := doc["config"].(map[string]any); ok {
			// §8: `path` is omitted when the file lies outside the analysis
			// root, and a source's `owner` is set only on a module source.
			keys := []string{"sources", "digest", "declared_rules"}
			if d.res.Config.Path != "" {
				keys = append(keys, "path")
			}
			has(d.name, "config", c, keys)
			for _, src := range c["sources"].([]any) {
				src := src.(map[string]any)
				_, owner := src["owner"]
				if owner != (src["kind"] == "module") {
					t.Errorf("%s: config source %v: owner is set exactly on a module source (§8)", d.name, src)
				}
			}
		}
		for _, r := range doc["surface"].(map[string]any)["roots"].([]any) {
			has(d.name, "row", r.(map[string]any), rowKeys)
		}
		version := map[string]string{}
		for _, m := range d.res.Modules {
			version[m.Path] = m.Version
		}
		for _, m := range doc["modules"].([]any) {
			m := m.(map[string]any)
			keys := moduleKeys
			if m["decided_by"] == "assertion" {
				keys = append(append([]string{}, moduleKeys...), "rules")
			}
			has(d.name, "module", m, keys)
			// An unversioned module's version is null, not "" (§8.4).
			if v := version[m["module"].(string)]; (v == "") != (m["version"] == nil) || (v != "" && m["version"] != v) {
				t.Errorf("%s: module %v has version %#v, want %q or null when unversioned", d.name, m["module"], m["version"], v)
			}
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
			p := p.(map[string]any)
			has(d.name, "package", p, packageKeys)
			// A standard-library package's module is null, not "" (§8.4).
			if p["standard"] == true && p["module"] != nil {
				t.Errorf("%s: standard package %v has module %#v, want null", d.name, p["id"], p["module"])
			}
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

	// The other direction: a target-owning module asserted first-party has
	// decided_by assertion (§4.3: "applied, changes nothing") and is still in
	// the set, so the set is not the modules decided by target either.
	res = assertedVend(t)
	doc = decode(t, encode(t, "versioned asserted", res))
	for _, m := range res.Modules {
		if m.Path == "example.com/vend" && m.DecidedBy != model.ByAssertion {
			t.Fatalf("example.com/vend decided_by %q, want assertion; the case measures nothing", m.DecidedBy)
		}
	}
	if !slices.Equal(doc.FirstPartyModules, []string{"example.com/vend"}) {
		t.Errorf("first_party_modules = %v, want [example.com/vend]", doc.FirstPartyModules)
	}
}

// §11 "`go.work` workspace, target spanning two modules": both owning modules
// first-party, every other member local, and the set recorded in the result.
// onlyownerless is a workspace of three members, app, tools and tt; from app,
// `./... ../tools/...` matches packages of app and tools. Under
// --tests=include lib_test reaches tt, so the third member is in the graph
// and "other members local" is asserted of a module that is there, not of an
// absent one. The set is read from the §8.4 document's first_party_modules,
// beside the modules' own classes.
func TestAWorkspaceTargetSpanningTwoModulesRecordsBoth(t *testing.T) {
	res := collectMode(t, "onlyownerless/app", []string{"./...", "../tools/..."}, "include")
	if !res.Context.InWorkspace() {
		t.Fatal("onlyownerless is no longer analysed in workspace mode; the case measures nothing")
	}

	owning := map[string]bool{}
	for _, p := range res.Packages {
		if slices.Contains(res.MatchedPackages, p.ID) && p.Module != "" {
			owning[string(p.Module)] = true
		}
	}
	want := []string{"example.com/oo/app", "example.com/oo/tools"}
	if len(owning) != len(want) || !owning[want[0]] || !owning[want[1]] {
		t.Fatalf("modules owning a matched package = %v, want %v; the target no longer spans two members", owning, want)
	}

	classes := map[string]model.Module{}
	for _, m := range res.Modules {
		classes[m.Path] = m
	}
	for _, m := range want {
		if c := classes[m]; c.Ownership != model.FirstParty || c.DecidedBy != model.ByTarget {
			t.Errorf("%s = %s decided_by %s, want first-party decided_by target", m, c.Ownership, c.DecidedBy)
		}
	}
	tt, ok := classes["example.com/oo/tt"]
	if !ok {
		t.Fatal("the third member example.com/oo/tt is not in the graph; other members local would hold of nothing")
	}
	if tt.Ownership != model.Local || tt.DecidedBy != model.ByWorkspaceMember {
		t.Errorf("example.com/oo/tt = %s decided_by %s, want local decided_by workspace-member", tt.Ownership, tt.DecidedBy)
	}
	for _, m := range res.Modules {
		if m.Ownership == model.FirstParty && !slices.Contains(want, m.Path) {
			t.Errorf("%s is first-party too; want exactly %v", m.Path, want)
		}
	}

	doc := decode(t, encode(t, "onlyownerless/app ./... ../tools/...", res))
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
		"example.com/rw":      `null`,
		"example.com/rw/dep":  `{"path":null,"version":null,"rel_dir":"dep","path_withheld":false}`,
		"example.com/rw/dep2": `{"path":null,"version":null,"rel_dir":"dep2","path_withheld":false}`,
		"example.com/rw/dep3": `{"path":null,"version":null,"rel_dir":"dep3","path_withheld":false}`,
		"example.com/rwout":   `{"path":null,"version":null,"rel_dir":null,"path_withheld":true}`,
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
// fields null (§8.4), on a vendored fixture the Go command resolves offline.
func TestModuleReplacementShape(t *testing.T) {
	res := collectWith(t, "replacemodule", []string{"./cmd/app"}, buildctx.Flags{})
	var doc struct {
		Modules []struct {
			Module  string          `json:"module"`
			Replace json.RawMessage `json:"replace"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(encode(t, "replacemodule", res).blob, &doc); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"example.com/a":  `{"path":"example.com/b","version":"v1.2.0","rel_dir":null,"path_withheld":null}`,
		"example.com/rm": `null`,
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

// A directory replacement written in go.mod as an absolute path inside the
// analysis root: `rel_dir` is the path relative to the root, and the absolute
// path as written reaches no document (§8.4, §9.4). Built in a temporary
// directory because the fixture would have to commit a machine-local path.
// The setup resolves that directory, so no path here runs through a symbolic
// link, and a replacement directory that is a link leading outside the root is
// not covered. The rule for one is DEFECTS.md D33's: it is read as spelled.
func TestAbsoluteReplacementInsideTheRootIsRelative(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dep := filepath.Join(root, "dep")
	for path, body := range map[string]string{
		"go.mod": "module example.com/abs\n\ngo 1.24\n\nrequire example.com/abs/dep v0.0.0\n\n" +
			"replace example.com/abs/dep => " + dep + "\n",
		"main.go":    "package main\n\nimport \"example.com/abs/dep\"\n\nfunc main() { dep.D() }\n",
		"dep/go.mod": "module example.com/abs/dep\n\ngo 1.24\n",
		"dep/d.go":   "package dep\n\nfunc D() {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := collect.Collect(collect.Options{Dir: root, Patterns: []string{"."}})
	if err != nil {
		t.Fatal(err)
	}
	blob := encode(t, "absolute replace", res).blob
	if bytes.Contains(blob, []byte(root)) {
		t.Errorf("the document carries the absolute replacement path %s", root)
	}
	want := `"replace": {
        "path": null,
        "version": null,
        "rel_dir": "dep",
        "path_withheld": false
      }`
	if !bytes.Contains(blob, []byte(want)) {
		t.Errorf("example.com/abs/dep's replace is not rel_dir \"dep\":\n%s", blob)
	}
}

// A directory replacement collection recorded no location for fits no §8.4
// shape, and writes nothing rather than guess one.
func TestUnlocatedDirectoryReplacementWritesNoDocument(t *testing.T) {
	r := &collect.Result{Modules: []model.Module{{
		ID: "example.com/x", Path: "example.com/x", Ownership: model.Local,
		DecidedBy: model.ByVersion, Replace: &model.Replacement{Path: "../x"},
	}}}
	var b bytes.Buffer
	if err := SurfaceJSON(&b, renderProducer, r); err == nil {
		t.Fatal("a directory replacement with neither rel_dir nor path_withheld was encoded")
	}
	if b.Len() != 0 {
		t.Errorf("a failed encoding wrote %d bytes", b.Len())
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

// §8.4: the graph and the identity are not projected. On testmodes the
// `only` document's `packages`, `matched_packages`, `first_party_modules` and
// `modules` equal the `include` document's, while its rows are projected.
func TestGraphAndIdentityAreNotProjected(t *testing.T) {
	inc := decode(t, encode(t, "include", collectWith(t, "testmodes", []string{"./..."}, buildctx.Flags{Tests: "include"})))
	only := decode(t, encode(t, "only", collectWith(t, "testmodes", []string{"./..."}, buildctx.Flags{Tests: "only"})))
	if !reflect.DeepEqual(inc.Surface.Packages, only.Surface.Packages) {
		t.Error("packages differ between --tests=include and --tests=only; the graph is never projected")
	}
	if !slices.Equal(inc.MatchedPackages, only.MatchedPackages) {
		t.Error("matched_packages differ between include and only; it is identity, not projected")
	}
	if !slices.Equal(inc.FirstPartyModules, only.FirstPartyModules) {
		t.Error("first_party_modules differ between include and only; it is identity, not projected")
	}
	if !reflect.DeepEqual(inc.Modules, only.Modules) {
		t.Error("modules differ between include and only; module records are not projected")
	}
}

// Canonical output carries no machine-local path (§9.4): not the fixture's
// directory, GOROOT, the home directory or the working directory - checked on
// every document of all three commands, the out-of-root replacement included.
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
	docs := documents(t)
	needles = append(append(needles, configDir), tempRoots...)
	if real, err := filepath.EvalSymlinks(configDir); err == nil {
		needles = append(needles, real)
	}
	var blobs []struct {
		name string
		blob []byte
	}
	for _, d := range docs {
		blobs = append(blobs, struct {
			name string
			blob []byte
		}{d.name, d.blob})
	}
	for _, d := range impactDocuments(t) {
		blobs = append(blobs, struct {
			name string
			blob []byte
		}{d.name, d.blob})
	}
	for _, d := range whoDocuments(t) {
		blobs = append(blobs, struct {
			name string
			blob []byte
		}{d.name, d.blob})
	}
	for _, d := range blobs {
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

// The envelope and the package records carry the Result's values, not only
// its shape: target and effective context (§7.6), configuration,
// classification and findings (§7.7), each module's class and provenance, and
// each package record. Compared field by field against the collection behind
// every document.
func TestEnvelopeCarriesTheResult(t *testing.T) {
	type rules = []model.OwnershipRule
	for _, d := range documents(t) {
		var doc struct {
			Target           []string `json:"target"`
			EffectiveContext struct {
				GOOS               string   `json:"goos"`
				GOARCH             string   `json:"goarch"`
				CGOEnabled         bool     `json:"cgo"`
				Tags               []string `json:"tags"`
				ToolTags           []string `json:"tool_tags"`
				GOFIPS140          string   `json:"gofips140"`
				ModuleMode         string   `json:"module_mode"`
				Workspace          []string `json:"workspace"`
				Tests              string   `json:"tests"`
				EffectiveToolchain *string  `json:"toolchain"`
				DeclaredGo         *string  `json:"declared_go"`
				DeclaredToolchain  *string  `json:"declared_toolchain"`
				ModFile            *fileDoc `json:"modfile"`
				Overlay            *fileDoc `json:"overlay"`
			} `json:"effective_context"`
			Config *struct {
				Sources       []model.ConfigSource `json:"sources"`
				Path          string               `json:"path"`
				Digest        string               `json:"digest"`
				DeclaredRules rules                `json:"declared_rules"`
			} `json:"config"`
			Classification struct {
				AppliedRules   rules `json:"applied_rules"`
				ExcludedByRule []struct {
					Rule     model.OwnershipRule `json:"rule"`
					Modules  int                 `json:"modules"`
					Packages int                 `json:"packages"`
				} `json:"excluded_by_rule"`
				ExcludedTotal struct {
					Modules  int `json:"modules"`
					Packages int `json:"packages"`
				} `json:"excluded_total"`
			} `json:"classification"`
			Findings model.ClassificationFindings `json:"findings"`
			Modules  []struct {
				Module    string `json:"module"`
				Class     string `json:"class"`
				DecidedBy string `json:"decided_by"`
				Rules     rules  `json:"rules"`
			} `json:"modules"`
			Surface struct {
				Packages []struct {
					ID       string   `json:"id"`
					Path     string   `json:"path"`
					Module   *string  `json:"module"`
					Standard bool     `json:"standard"`
					Imports  []string `json:"imports"`
					ForTest  *string  `json:"for_test"`
				} `json:"packages"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(d.blob, &doc); err != nil {
			t.Fatalf("%s: %v", d.name, err)
		}
		r := d.res
		c := r.Context
		errorf := func(what string, got, want any) {
			t.Errorf("%s: %s = %v, want %v", d.name, what, got, want)
		}

		if !slices.Equal(doc.Target, r.Target) {
			errorf("target", doc.Target, r.Target)
		}
		ec := doc.EffectiveContext
		if ec.GOOS != c.GOOS || ec.GOARCH != c.GOARCH || ec.CGOEnabled != c.CGOEnabled ||
			ec.ModuleMode != string(c.Mode) || ec.Tests != c.Tests {
			errorf("effective_context", ec, c)
		}
		if !slices.Equal(ec.Tags, list(c.Tags)) || !slices.Equal(ec.Workspace, list(c.Workspace)) {
			errorf("effective_context tags/workspace", [][]string{ec.Tags, ec.Workspace}, [][]string{c.Tags, c.Workspace})
		}
		if len(c.ToolTags) == 0 || c.GOFIPS140 == "" {
			t.Errorf("%s: the Result has tool tags %q and GOFIPS140 %q; every build here has both", d.name, c.ToolTags, c.GOFIPS140)
		}
		if !slices.Equal(ec.ToolTags, c.ToolTags) || ec.GOFIPS140 != c.GOFIPS140 {
			errorf("effective_context tool_tags/gofips140", []any{ec.ToolTags, ec.GOFIPS140}, []any{c.ToolTags, c.GOFIPS140})
		}
		if (ec.EffectiveToolchain == nil) != (c.EffectiveToolchain == "") ||
			(ec.EffectiveToolchain != nil && *ec.EffectiveToolchain != c.EffectiveToolchain) {
			errorf("toolchain", ec.EffectiveToolchain, c.EffectiveToolchain)
		}
		for _, f := range []struct {
			name string
			got  *string
			want string
		}{{"declared_go", ec.DeclaredGo, c.DeclaredGo}, {"declared_toolchain", ec.DeclaredToolchain, c.DeclaredToolchain}} {
			if (f.got == nil) != (f.want == "") || (f.got != nil && *f.got != f.want) {
				errorf(f.name, f.got, f.want)
			}
		}
		for _, f := range []struct {
			name string
			got  *fileDoc
			want *buildctx.FileRef
		}{{"modfile", ec.ModFile, c.ModFile}, {"overlay", ec.Overlay, c.Overlay}} {
			if (f.got == nil) != (f.want == nil) || (f.got != nil && ((f.got.RelPath == nil) != (f.want.RelPath == "") ||
				(f.got.RelPath != nil && *f.got.RelPath != f.want.RelPath) || f.got.Digest != f.want.Digest)) {
				errorf(f.name, f.got, f.want)
			}
		}

		switch {
		case (doc.Config == nil) != (r.Config == nil):
			errorf("config present", doc.Config != nil, r.Config != nil)
		case r.Config != nil:
			if doc.Config.Path != r.Config.Path || doc.Config.Digest != r.Config.Digest ||
				!reflect.DeepEqual(doc.Config.Sources, r.Config.Sources) ||
				!reflect.DeepEqual(doc.Config.DeclaredRules, list(r.Config.DeclaredRules)) {
				errorf("config", *doc.Config, *r.Config)
			}
		}

		cl := r.Classification
		if !reflect.DeepEqual(doc.Classification.AppliedRules, list(cl.AppliedRules)) {
			errorf("applied_rules", doc.Classification.AppliedRules, cl.AppliedRules)
		}
		if len(doc.Classification.ExcludedByRule) != len(cl.ExcludedByRule) {
			errorf("excluded_by_rule", doc.Classification.ExcludedByRule, cl.ExcludedByRule)
		} else {
			for i, e := range cl.ExcludedByRule {
				g := doc.Classification.ExcludedByRule[i]
				if g.Rule != e.Rule || g.Modules != e.Modules || g.Packages != e.Packages {
					errorf("excluded_by_rule", g, e)
				}
			}
		}
		if tot := doc.Classification.ExcludedTotal; tot.Modules != cl.ExcludedTotal.Modules || tot.Packages != cl.ExcludedTotal.Packages {
			errorf("excluded_total", tot, cl.ExcludedTotal)
		}

		wantFindings := model.ClassificationFindings{UnmatchedRules: list(r.Findings.UnmatchedRules),
			Overlapping: list(r.Findings.Overlapping)}
		if !reflect.DeepEqual(doc.Findings, wantFindings) {
			errorf("findings", doc.Findings, wantFindings)
		}

		if len(doc.Modules) != len(r.Modules) {
			errorf("modules", len(doc.Modules), len(r.Modules))
		}
		byPath := map[string]model.Module{}
		for _, m := range r.Modules {
			byPath[m.Path] = m
		}
		for _, m := range doc.Modules {
			w, ok := byPath[m.Module]
			if !ok || m.Class != string(w.Ownership) || m.DecidedBy != string(w.DecidedBy) ||
				!reflect.DeepEqual(m.Rules, w.Rules) {
				errorf("module "+m.Module, m, w)
			}
		}

		if len(doc.Surface.Packages) != len(r.Packages) {
			errorf("packages", len(doc.Surface.Packages), len(r.Packages))
			continue
		}
		for i, p := range r.Packages {
			g := doc.Surface.Packages[i]
			mod := ""
			if g.Module != nil {
				mod = *g.Module
			}
			ft := ""
			if g.ForTest != nil {
				ft = *g.ForTest
			}
			if g.ID != string(p.ID) || g.Path != p.Path || mod != string(p.Module) ||
				g.Standard != p.Standard || ft != p.ForTest || !slices.Equal(g.Imports, strs(list(p.Imports))) {
				errorf("package "+string(p.ID), g, p)
			}
		}
	}
}

// §7.7, the machine-readable half, on the document: a recorded finding and
// the exclusion figures reach what --json writes.
func TestFindingsAndExclusionFiguresReachTheDocument(t *testing.T) {
	for _, c := range []struct {
		dir, pattern string
		want         []string
	}{
		{"classified", "./app/cmd/app", []string{
			`"unmatched_rules": [
      {
        "class": "external",
        "pattern": "absent.example/*"
      }
    ]`}},
		{"versioned", "./cmd/v", []string{
			`"excluded_total": {
      "modules": 1,
      "packages": 2
    }`,
			`"decided_by": "assertion"`}},
	} {
		blob := encode(t, c.dir, collectTarget(t, c.dir, []string{c.pattern})).blob
		for _, w := range c.want {
			if !bytes.Contains(blob, []byte(w)) {
				t.Errorf("%s: the document does not carry %s", c.dir, w)
			}
		}
	}
}

// §7.6: the identity of a -modfile or -overlay in effect is in the machine
// format too. Driven, not injected: two documents of ./cmd/alpha on
// twotargets, without and with an overlay replacing its main.go by one
// importing internal/onlybeta, differ in effective_context and in what was
// loaded, so a reader joining them on identity cannot take one for the
// other (the semantic review of 6748a36). The overlay lies outside the
// analysis root, so its path is null, not omitted (§8.4), and its digest
// carried; a -modfile inside it is injected, since no fixture has one, and
// carries both.
func TestModfileAndOverlayIdentityIsEmitted(t *testing.T) {
	tmp := t.TempDir()
	alpha := filepath.Join(tmp, "alpha.go")
	if err := os.WriteFile(alpha, []byte("package main\n\nimport \"example.com/twotargets/internal/onlybeta\"\n\n"+
		"func main() { _ = onlybeta.F() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ov, err := json.Marshal(map[string]map[string]string{"Replace": {"cmd/alpha/main.go": alpha}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "ov.json"), ov, 0o644); err != nil {
		t.Fatal(err)
	}
	type ctxDoc struct {
		ModFile *fileDoc `json:"modfile"`
		Overlay *fileDoc `json:"overlay"`
	}
	read := func(blob []byte) ctxDoc {
		var doc struct {
			Context ctxDoc `json:"effective_context"`
		}
		if err := json.Unmarshal(blob, &doc); err != nil {
			t.Fatal(err)
		}
		return doc.Context
	}

	t.Setenv("GOFLAGS", "")
	plain := encode(t, "plain", collectTarget(t, "twotargets", []string{"./cmd/alpha"})).blob
	t.Setenv("GOFLAGS", "-overlay="+filepath.Join(tmp, "ov.json"))
	r := collectTarget(t, "twotargets", []string{"./cmd/alpha"})
	overlaid := encode(t, "overlaid", r).blob

	sum := sha256.Sum256(ov)
	if got := read(plain); got.ModFile != nil || got.Overlay != nil {
		t.Errorf("without GOFLAGS: modfile %+v, overlay %+v, want both null", got.ModFile, got.Overlay)
	}
	if !bytes.Contains(plain, []byte(`"overlay": null`)) {
		t.Error(`without GOFLAGS the document does not carry "overlay": null`)
	}
	if got := read(overlaid).Overlay; got == nil || got.RelPath != nil || got.Digest != hex.EncodeToString(sum[:]) {
		t.Errorf("overlay = %+v, want no path and the digest of the overlay applied", got)
	}
	if !bytes.Contains(overlaid, []byte(`"rel_path": null`)) || !bytes.Contains(overlaid, []byte("onlybeta")) ||
		bytes.Contains(plain, []byte("onlybeta")) {
		t.Error(`the overlaid document does not carry "rel_path": null, or the overlay did not apply`)
	}

	// §8.3: the document carries the whole sha256, the screen its first 16
	// characters, as it shows the configuration's.
	var screen bytes.Buffer
	mustSurface(t, &screen, r)
	full := hex.EncodeToString(sum[:])
	if !strings.Contains(screen.String(), "("+full[:16]+")") || strings.Contains(screen.String(), full) ||
		!bytes.Contains(overlaid, []byte(`"digest": "`+full+`"`)) {
		t.Errorf("want the screen to show %s and the document %s:\n%s", full[:16], full, screen.String())
	}

	r.Context.ModFile = &buildctx.FileRef{RelPath: "alt/alt.mod", Digest: "feedfacefeedface"}
	if got := read(encode(t, "modfile", r).blob).ModFile; got == nil || got.RelPath == nil ||
		*got.RelPath != "alt/alt.mod" || got.Digest != "feedfacefeedface" {
		t.Errorf("modfile = %+v, want alt/alt.mod and its digest", got)
	}
}

// A go.work may declare no go version (§2.2's analysis-root file): the
// document writes the two declared directives as null, not "" and not absent
// (§8.4), and the screen says there is none rather than printing an empty
// version.
func TestUndeclaredDirectivesAreNullAndSaidSo(t *testing.T) {
	r := *collectTarget(t, "twotargets", []string{"./cmd/alpha"})
	r.Context.DeclaredGo, r.Context.DeclaredToolchain = "", ""
	blob := encode(t, "undeclared", &r).blob
	for _, want := range []string{`"declared_go": null`, `"declared_toolchain": null`} {
		if !bytes.Contains(blob, []byte(want)) {
			t.Errorf("the document does not carry %s", want)
		}
	}
	var b bytes.Buffer
	if err := Surface(&b, renderProducer, &r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "declares no go version, analysed with") {
		t.Errorf("the screen does not say no go version is declared:\n%s", b.String())
	}
}

// §11 "a configuration declaring nothing": config present, declared_rules
// present as []. Asserted on the document documents() writes for an empty
// configuration outside the analysis root, whatever Result.Config holds: the
// checks above read config's shape only where the result has one, so a
// collection that dropped the configuration would pass them. Its locators are
// §11's "`--config` outside the analysis root": no path, no owner.
func TestAConfigurationDeclaringNothingIsEmitted(t *testing.T) {
	const name = "surface twotargets ./cmd/alpha --config <empty, outside>"
	var d *document
	for _, doc := range documents(t) {
		if doc.name == name {
			d = &doc
		}
	}
	if d == nil {
		t.Fatalf("documents() no longer writes %q", name)
	}
	var doc struct {
		Config map[string]json.RawMessage `json:"config"`
	}
	if err := json.Unmarshal(d.blob, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Config == nil {
		t.Fatalf("%s: no config in the document", name)
	}
	// Compared as bytes after compaction: an empty list is `[]`, never null,
	// and never absent.
	compact := func(key string) string {
		var b bytes.Buffer
		if err := json.Compact(&b, doc.Config[key]); err != nil {
			t.Fatalf("config.%s: %v", key, err)
		}
		return b.String()
	}
	if got := compact("declared_rules"); got != "[]" {
		t.Errorf("declared_rules = %s, want []", got)
	}
	if _, ok := doc.Config["path"]; ok {
		t.Errorf("config carries a path for a file outside the analysis root: %s", doc.Config["path"])
	}
	if got := compact("sources"); got != `[{"kind":"explicit"}]` {
		t.Errorf("sources = %s, want the explicit source alone, with no owner", got)
	}
	if len(doc.Config["digest"]) == 0 {
		t.Error("config carries no digest")
	}
}

// §11 "staging-module monorepo": a large `local` bucket without
// configuration, a correct surface with it. Two fixtures, one per way a
// staging module reaches the build, each a target importing four staging
// modules under its own prefix, two of which import corp.example/auth,
// vendored: stagingmono through the root's replace directives, and
// stagingwork through go.work, whose members the root's replace directives
// also name without taking effect, as in the corpus pilot's large
// repository. "Large" is every staging module (owner's ruling of 2026-10-03,
// gap batch 5: 3).
//
// Without configuration every staging module is local, and all four are in
// the unclassified bucket on the surface screen; on stagingmono each is
// decided by its replacement. On stagingwork only the class is asserted:
// each module is a workspace member and is also named by a root replace
// directive, which Go reports as a main module with no replacement. DepMag
// records workspace-member there, which the owner has ruled right, and
// §4.3's order read literally would give replace-local, which the owner has
// ruled a specification defect (DEFECTS.md D42); the basis is left unpinned
// until the specification is edited. Attribution is incomplete and no
// direct root owns the external surface. With a configuration asserting the
// prefix first-party, written by the test outside the analysis root and
// passed as --config, every staging module is first-party by assertion,
// nothing is local, attribution is complete with no ownerless package, and
// the surface is the one direct root corp.example/auth reaching exactly its
// two packages. The external packages are the same two in both arms: what
// changes is who owns them, which is what a staging repository needs
// configuration for.
func TestAStagingMonorepoNeedsItsConfiguration(t *testing.T) {
	external := []string{"corp.example/auth", "corp.example/auth/jwt"}
	for _, fx := range []struct {
		dir, prefix string
		basis       model.Basis // "" where only the class is asserted
		workspace   bool
	}{
		{"stagingmono", "example.com/stg", model.ByReplaceLocal, false},
		{"stagingwork", "example.com/stw", "", true},
	} {
		t.Run(fx.dir, func(t *testing.T) {
			var staging []string
			for _, m := range []string{"api", "client", "machinery", "util"} {
				staging = append(staging, fx.prefix+"/"+m)
			}
			dir, err := filepath.Abs(filepath.Join("..", "collect", "testdata", fx.dir))
			if err != nil {
				t.Fatal(err)
			}
			cfg := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(cfg, []byte(`{"ownership":{"first_party":["`+fx.prefix+`/*"]}}`), 0o644); err != nil {
				t.Fatal(err)
			}
			// Every package in the document's surface that belongs to a module
			// outside the repository's own prefix; the standard library carries
			// no module.
			surfaceOf := func(doc decoded) []string {
				var out []string
				for _, p := range doc.Surface.Packages {
					if p.Module != nil && *p.Module != fx.prefix && !strings.HasPrefix(*p.Module, fx.prefix+"/") {
						out = append(out, p.ID)
					}
				}
				sort.Strings(out)
				return out
			}
			run := func(t *testing.T, config string) *collect.Result {
				t.Helper()
				res, err := collect.Collect(collect.Options{Dir: dir, Patterns: []string{"./cmd/app"}, Config: config})
				if err != nil {
					t.Fatal(err)
				}
				if res.Context.InWorkspace() != fx.workspace {
					t.Fatalf("workspace mode = %v, want %v; the fixture no longer has its shape", res.Context.InWorkspace(), fx.workspace)
				}
				return res
			}

			t.Run("without configuration", func(t *testing.T) {
				res := run(t, "")
				var local []string
				for _, m := range res.Modules {
					if m.Ownership == model.Local {
						local = append(local, m.Path)
						if fx.basis != "" && m.DecidedBy != fx.basis {
							t.Errorf("%s decided_by %s, want %s", m.Path, m.DecidedBy, fx.basis)
						}
					}
				}
				sort.Strings(local)
				if !slices.Equal(local, staging) {
					t.Errorf("local modules = %v, want every staging module %v", local, staging)
				}
				doc := decode(t, encode(t, fx.dir+" ./cmd/app", res))
				if doc.OwnershipComplete || len(doc.Surface.Roots) != 0 {
					t.Errorf("ownership_complete = %v with %d roots, want incomplete with none", doc.OwnershipComplete, len(doc.Surface.Roots))
				}
				if got := surfaceOf(doc); !slices.Equal(got, external) {
					t.Errorf("external packages = %v, want %v", got, external)
				}
				out := renderSurface(t, res)
				if !strings.Contains(out, "Unclassified local modules: 4     (not counted above)") {
					t.Errorf("surface screen lacks the four-module bucket:\n%s", out)
				}
				for _, m := range staging {
					if !strings.Contains(out, "  "+m+" ") {
						t.Errorf("surface screen does not list %s in the bucket:\n%s", m, out)
					}
				}
			})

			t.Run("with configuration", func(t *testing.T) {
				res := run(t, cfg)
				for _, m := range res.Modules {
					if m.Ownership == model.Local {
						t.Errorf("%s is still local", m.Path)
					}
					if slices.Contains(staging, m.Path) && (m.Ownership != model.FirstParty || m.DecidedBy != model.ByAssertion) {
						t.Errorf("%s = %s decided_by %s, want first-party decided_by assertion", m.Path, m.Ownership, m.DecidedBy)
					}
				}
				doc := decode(t, encode(t, fx.dir+" ./cmd/app --config", res))
				if !doc.OwnershipComplete || len(doc.UnresolvedLocalBoundaries) != 0 || doc.OwnerlessExternalPackages != 0 {
					t.Errorf("ownership_complete = %v, unresolved = %v, ownerless = %d; want complete, none, 0",
						doc.OwnershipComplete, doc.UnresolvedLocalBoundaries, doc.OwnerlessExternalPackages)
				}
				if got := surfaceOf(doc); !slices.Equal(got, external) {
					t.Errorf("external packages = %v, want %v", got, external)
				}
				if len(doc.Surface.Roots) != 1 || doc.Surface.Roots[0].Root != "corp.example/auth" ||
					!slices.Equal(doc.Surface.Roots[0].ReachablePackages, external) {
					t.Errorf("roots = %+v, want exactly corp.example/auth reaching %v", doc.Surface.Roots, external)
				}
				if out := renderSurface(t, res); strings.Contains(out, "Unclassified local modules") {
					t.Errorf("surface screen still shows an unclassified bucket:\n%s", out)
				}
			})
		})
	}
}
