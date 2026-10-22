package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
)

// The synthetic evidence store the regression tests run on, written as the
// runner writes one, with the two record tables the reader needs beside it
// and the manifest it ran from as the committed manifest. It is described
// by a spec and rendered into files. Everything the store derives from its
// documents — each observation's counts, each disposition's ratio, each
// checker run's output — is computed here, independently of the code under
// test. The verdict of each checker run is the spec's, written by hand.
//
// The renderer is reused from candidate/corpus-report at e6793a69 after
// inspection; its data is new (CORPUS-REPORT-PLAN.md §6). The baseline spec
// is admissible: every target document carries its registered target,
// effective context and first-party set (§14.4), every class D target runs
// under a verified configuration, and the rendered store reconciles with no
// finding (TestSyntheticStoreReconciles). It holds a workspace repository
// with two targets in two modules (delta), aggregates under different
// configurations before and after the paired one, a configuration
// triggered by an aggregate attempt, a configured rerun after an
// unconfigured initial attempt (cert-manager-03), and an unsorted
// multi-pair difference.

const (
	fxStore  = "/host/collect/store"
	fxCommit = "0123456789abcdef0123456789abcdef01234567"
	fxPinA   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	fxPinB   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	fxPinC   = "cccccccccccccccccccccccccccccccccccccccc"
	fxPinD   = "dddddddddddddddddddddddddddddddddddddddd"
	fxConfig = `{"ownership":{"first_party":["example.com/alpha/x","example.com/alpha/y"]}}`
	fxConfE  = `{"ownership":{"first_party":["example.com/delta/z"]}}`
	fxConfC  = `{"ownership":{"first_party":["example.com/cm/x"]}}`
	fxConfW  = `{"ownership":{"first_party":["example.com/delta/w"]}}`
	fxConfZ  = "{\n  \"ownership\": {}\n}\n"
	// fxConfX does not parse as a configuration: a key §4.6's parse
	// refuses.
	fxConfX   = "{\"ownership\":{\"first_party\":[]},\"extra\":1}\n"
	sCollect  = "20260101T000000Z-collect-1"
	sConf     = "20260101T000050Z-configure-5"
	sConfE    = "20260101T000060Z-configure-6"
	sConfZ    = "20260101T000070Z-configure-7"
	sConfC    = "20260101T000080Z-configure-8"
	sConfW    = "20260101T000085Z-configure-10"
	sCollect2 = "20260101T000090Z-collect-9"
	sAgg      = "20260101T000100Z-aggregate-2"
	sAdmit    = "20260101T000200Z-admit-3"
	sCompare  = "20260101T000300Z-compare-4"
	fxReason  = "Owner-approved configuration; preserve all initial attempts."
)

var (
	fxDigest  = sha256Hex([]byte(fxConfig))
	fxDigestE = sha256Hex([]byte(fxConfE))
	fxDigestC = sha256Hex([]byte(fxConfC))
	fxDigestW = sha256Hex([]byte(fxConfW))
	fxDigestZ = sha256Hex([]byte(fxConfZ))
	fxDigestX = sha256Hex([]byte(fxConfX))
	fxDepmag  = []byte("depmag bytes")
	fxScope   = []byte("scopecheck bytes")
	fxRunner  = []byte("runner bytes")
)

var fxModules = map[string]string{"a/1": "A", "a/2": "A", "a/3": "A", "a/5": "A", "b/1": "B", "b/2": "B", "b/3": "B", "b/4": "B", "c/1": "C",
	// The hand-worked store's modules (handworked_test.go).
	"x/1": "X", "y/1": "Y", "z/1": "Z", "w/1": "W", "v/1": "V", "l/1": "L", "m/1": "M", "p/1": "P", "p/2": "P", "q/1": "Q", "r/1": "R", "s/1": "S", "k/1": "K",
	"j1/1": "J1", "j2/1": "J2", "j3/1": "J3", "j4/1": "J4", "j5/1": "J5", "j6/1": "J6", "j7/1": "J7", "j8/1": "J8", "j9/1": "J9"}

// fxRepo is one repository of the spec.
type fxRepo struct {
	name, class, pin string
	workspace        []string
	copied           bool
	integrity        map[string]string // the disposable copy's integrity files; empty when nil
	aggWorkdir       string            // "" for none
	aggPatterns      []string          // the registered aggregate command's patterns
	exception        bool
	composition      string
}

func (r *fxRepo) integrityFiles() map[string]string {
	out := map[string]string{}
	for k, v := range r.integrity {
		out[k] = v
	}
	return out
}

// fxAttempt is one earlier attempt of a target, before its admitted one.
type fxAttempt struct {
	config string
	doc    map[string]any
}

// fxTarget is one target, with its admitted attempt last and any earlier
// attempts before it.
type fxTarget struct {
	id, repo, workdir, pattern string
	row                        int
	firstParty, gomod          []string
	config                     string // the admitted attempt's digest or "none"
	doc                        map[string]any
	earlier                    []fxAttempt
	verdict                    string // the checker's, by hand; "" for no run
	status                     string // the admission's, "" for eligible
	// reassessed is the comparison session's status for a target not
	// admitted, its own fresh assessment (internal/corpusownership/compare.go,
	// compare, which calls admitTarget without the owner's exclusions); ""
	// for status, which that assessment gives on the same evidence. It never
	// gives final_exclusion, which only the owner's exclusions set
	// (admit.go, applyExclusions, which refuses to exclude an eligible
	// target), so a target given that status names the reason explicitly:
	// render refuses one that does not, and an invalid disposition is a
	// deliberate edit, never the default.
	reassessed string
	dropped    bool // a record row the manifest lacks
	supplement bool // disposed MATCH (supplement)
}

// fxAggregate is one aggregate attempt.
type fxAggregate struct {
	repo   string
	n      int
	config string
	doc    map[string]any
}

// fxConfig is one archived configuration: its digest, repository, configure
// session and the attempt its evidence file says triggered it.
type fxArchivedConfig struct{ digest, repo, session, trigger string }

type fxSpec struct {
	repos      []*fxRepo
	targets    []*fxTarget
	aggregates []*fxAggregate
	configs    []fxArchivedConfig // nil: the baseline's four
}

// fxRoot is one surface.roots row.
func fxRoot(root string, reach ...string) map[string]any {
	return map[string]any{"root": root, "reachable_packages": reach, "lost_packages": []string{}, "retained_by_root": []string{},
		"retained_via_local": []string{}, "shared": 0}
}

func fxContext(workspace []string) map[string]any {
	if workspace == nil {
		workspace = []string{}
	}
	return map[string]any{"goos": "linux", "goarch": "amd64", "cgo": true, "tags": []string{}, "module_mode": "readonly",
		"modfile": nil, "overlay": nil, "workspace": workspace, "tests": "exclude", "toolchain": "go1.27.1",
		"declared_go": "1.27", "declared_toolchain": nil}
}

func fxRegisteredContext(workspace []string) map[string]any {
	c := fxContext(workspace)
	delete(c, "declared_go")
	delete(c, "declared_toolchain")
	return c
}

// fxRulesOf are a configuration's declared rules, read here independently.
func fxRulesOf(config string) []Rule {
	switch config {
	case fxDigest:
		return []Rule{{"first_party", "example.com/alpha/x"}, {"first_party", "example.com/alpha/y"}}
	case fxDigestE:
		return []Rule{{"first_party", "example.com/delta/z"}}
	case fxDigestC:
		return []Rule{{"first_party", "example.com/cm/x"}}
	case fxDigestW:
		return []Rule{{"first_party", "example.com/delta/w"}}
	case fxDigestZ, fxDigestX:
		return []Rule{}
	}
	return nil
}

func fxBytesOf(config string) string {
	return map[string]string{fxDigest: fxConfig, fxDigestE: fxConfE, fxDigestC: fxConfC, fxDigestW: fxConfW, fxDigestZ: fxConfZ, fxDigestX: fxConfX}[config]
}

// fxDoc is a document of the given target, first-party set and roots, under
// a configuration: its first declared rule decides a module, every other one
// matches nothing.
func fxDoc(target, firstParty []string, workspace []string, config string, roots ...map[string]any) map[string]any {
	if roots == nil {
		roots = []map[string]any{}
	}
	d := map[string]any{"schema_version": 1, "target": target, "effective_context": fxContext(workspace),
		"classification": map[string]any{"applied_rules": []Rule{}}, "findings": map[string]any{"unmatched_rules": []Rule{}, "overlapping": []any{}},
		"matched_packages": []string{}, "first_party_modules": firstParty, "modules": []any{}, "ownership_complete": true,
		"unresolved_local_boundaries": []string{}, "ownerless_external_packages": 0,
		"surface": map[string]any{"external_modules": 2, "packages": fxPackages(), "roots": roots}}
	if rules := fxRulesOf(config); config != "none" {
		d["config"] = map[string]any{"sources": []any{map[string]any{"kind": "explicit"}}, "digest": config, "declared_rules": rules}
		if len(rules) > 0 {
			d["classification"] = map[string]any{"applied_rules": rules[:1]}
			d["findings"] = map[string]any{"unmatched_rules": rules[1:], "overlapping": []any{}}
			d["modules"] = []any{map[string]any{"module": rules[0].Pattern, "class": "first-party", "decided_by": "assertion",
				"rules": rules[:1], "replace": map[string]any{"path": nil, "version": nil, "rel_dir": "x", "path_withheld": false}}}
		}
	}
	return d
}

func fxPackages() []map[string]any {
	var paths []string
	for p := range fxModules {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	out := []map[string]any{}
	for _, p := range paths {
		out = append(out, map[string]any{"id": p, "path": p, "module": fxModules[p], "standard": false, "imports": []string{}, "for_test": nil})
	}
	return out
}

func fxBaselineSpec() *fxSpec {
	alpha := &fxRepo{name: "alpha", class: "A", pin: fxPinA, copied: true, aggWorkdir: ".", aggPatterns: []string{"./..."}, composition: "CLI tools"}
	beta := &fxRepo{name: "beta", class: "C", pin: fxPinB, composition: "libraries"}
	cm := &fxRepo{name: "cert-manager", class: "D", pin: fxPinC, exception: true, composition: "controller / operator"}
	ws := []string{"example.com/delta/a", "example.com/delta/b"}
	delta := &fxRepo{name: "delta", class: "B", pin: fxPinD, workspace: ws, aggWorkdir: ".", aggPatterns: []string{"./b/...", "./a/..."}, composition: "services / APIs"}
	aggDoc := func(config string) map[string]any {
		return fxDoc([]string{"./..."}, []string{"example.com/alpha"}, nil, config,
			fxRoot("A", "a/1", "a/5", "a/3"), fxRoot("B", "a/2", "b/4", "b/1", "b/3", "b/2"))
	}
	deltaAgg := func(config string) map[string]any {
		return fxDoc([]string{"./a/...", "./b/..."}, ws, ws, config, fxRoot("C", "c/1"))
	}
	// cert-manager-03's initial unconfigured attempt had incomplete
	// ownership; its configured rerun is the admitted one.
	cmInitial := fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, "none")
	cmInitial["ownership_complete"] = false
	cmInitial["unresolved_local_boundaries"] = []string{"example.com/cm/x"}
	return &fxSpec{
		repos: []*fxRepo{alpha, beta, cm, delta},
		targets: []*fxTarget{
			{id: "alpha-01", repo: "alpha", workdir: ".", pattern: "./cmd/a", row: 1, firstParty: []string{"example.com/alpha"}, gomod: []string{"go.mod"},
				config: fxDigest, verdict: "changed",
				doc: fxDoc([]string{"./cmd/a"}, []string{"example.com/alpha"}, nil, fxDigest, fxRoot("A", "a/1"), fxRoot("B", "a/2", "b/1"))},
			{id: "beta-02", repo: "beta", workdir: ".", pattern: "./...", row: 2, firstParty: []string{"example.com/beta"}, gomod: []string{"go.mod"},
				config: "none", doc: fxDoc([]string{"./..."}, []string{"example.com/beta"}, nil, "none", fxRoot("B", "b/1"))},
			{id: "cert-manager-03", repo: "cert-manager", workdir: "cmd/c", pattern: ".", row: 3, firstParty: []string{"example.com/cm/c"}, gomod: []string{"cmd/c/go.mod"},
				config: fxDigestC, earlier: []fxAttempt{{"none", cmInitial}}, supplement: true,
				doc: fxDoc([]string{"."}, []string{"example.com/cm/c"}, nil, fxDigestC, fxRoot("C", "c/1"))},
			{id: "alpha-04", repo: "alpha", workdir: ".", pattern: "./cmd/win", row: 4, dropped: true},
			{id: "delta-05", repo: "delta", workdir: ".", pattern: "./a", row: 5, firstParty: []string{"example.com/delta/a"}, gomod: []string{"a/go.mod"},
				config: "none", verdict: "unchanged", doc: fxDoc([]string{"./a"}, []string{"example.com/delta/a"}, ws, "none", fxRoot("C", "c/1"))},
			{id: "delta-06", repo: "delta", workdir: ".", pattern: "./b", row: 6, firstParty: []string{"example.com/delta/b"}, gomod: []string{"b/go.mod"},
				config: "none", verdict: "unchanged", doc: fxDoc([]string{"./b"}, []string{"example.com/delta/b"}, ws, "none", fxRoot("C", "c/1"))},
		},
		// alpha: an earlier matching aggregate (001), the latest matching one
		// (003), and nonmatching ones before and after it. delta: an earlier
		// matching one, the latest matching one (002), and a later one under
		// another configuration.
		aggregates: []*fxAggregate{
			{"alpha", 1, fxDigest, aggDoc(fxDigest)}, {"alpha", 2, "none", aggDoc("none")},
			{"alpha", 3, fxDigest, aggDoc(fxDigest)}, {"alpha", 4, "none", aggDoc("none")},
			{"delta", 1, "none", deltaAgg("none")}, {"delta", 2, "none", deltaAgg("none")}, {"delta", 3, fxDigestE, deltaAgg(fxDigestE)},
		},
	}
}

func (s *fxSpec) repo(name string) *fxRepo {
	for _, r := range s.repos {
		if r.name == name {
			return r
		}
	}
	return nil
}

func (s *fxSpec) target(id string) *fxTarget {
	for _, t := range s.targets {
		if t.id == id {
			return t
		}
	}
	return nil
}

func (s *fxSpec) aggregate(repo string, n int) *fxAggregate {
	for _, a := range s.aggregates {
		if a.repo == repo && a.n == n {
			return a
		}
	}
	return nil
}

// paired is the latest aggregate attempt under a target's configuration,
// read here from the spec.
func (s *fxSpec) paired(t *fxTarget) *fxAggregate {
	var p *fxAggregate
	for _, a := range s.aggregates {
		if a.repo == t.repo && a.config == t.config && (p == nil || a.n > p.n) {
			p = a
		}
	}
	return p
}

// docRoots reads a document's rows: root → reachable packages, and the roots
// retaining via a local boundary.
func docRoots(d map[string]any) (map[string][]string, []string) {
	out := map[string][]string{}
	var local []string
	for _, r := range d["surface"].(map[string]any)["roots"].([]map[string]any) {
		out[r["root"].(string)] = r["reachable_packages"].([]string)
		if len(r["retained_via_local"].([]string)) > 0 {
			local = append(local, r["root"].(string))
		}
	}
	sort.Strings(local)
	return out, local
}

// external is §8.4's external package count of a document, counted here.
func external(d map[string]any) int {
	set := map[string]bool{}
	rows, _ := docRoots(d)
	for _, ps := range rows {
		for _, p := range ps {
			set[p] = true
		}
	}
	return len(set) + d["ownerless_external_packages"].(int)
}

func pairsOf(d map[string]any) []string {
	rows, _ := docRoots(d)
	var out []string
	for r, ps := range rows {
		for _, p := range ps {
			out = append(out, r+"\t"+p)
		}
	}
	sort.Strings(out)
	return out
}

func minus(a, b []string) []string {
	in := map[string]bool{}
	for _, x := range b {
		in[x] = true
	}
	var out []string
	for _, x := range a {
		if !in[x] {
			out = append(out, x)
		}
	}
	return out
}

// checkerOutput is ADR-0005's standard output of the checker for two
// documents and a verdict, written out here from the ADR's line list.
func checkerOutput(t, a map[string]any, verdict string) string {
	tj, _ := json.Marshal(t["target"])
	aj, _ := json.Marshal(a["target"])
	_, tl := docRoots(t)
	_, al := docRoots(a)
	tp, ap := pairsOf(t), pairsOf(a)
	var b strings.Builder
	fmt.Fprintf(&b, "target\t%s\naggregate\t%s\n", tj, aj)
	fmt.Fprintf(&b, "ownership_complete\ttarget=%t\taggregate=%t\n", t["ownership_complete"], a["ownership_complete"])
	fmt.Fprintf(&b, "toolchain\ttarget=%s\taggregate=%s\n", t["effective_context"].(map[string]any)["toolchain"], a["effective_context"].(map[string]any)["toolchain"])
	fmt.Fprintf(&b, "retaining_via_local\ttarget=%d\taggregate=%d\n", len(tl), len(al))
	fmt.Fprintf(&b, "pairs\ttarget=%d\taggregate=%d\n", len(tp), len(ap))
	for _, p := range minus(tp, ap) {
		fmt.Fprintf(&b, "only_in_target\t%s\n", p)
	}
	for _, p := range minus(ap, tp) {
		fmt.Fprintf(&b, "only_in_aggregate\t%s\n", p)
	}
	fmt.Fprintf(&b, "verdict\t%s\n", verdict)
	return b.String()
}

// ratioFor is the runner's ratio spelling for a pair, written out here from
// §14.5's N/A cases in the plan's precedence: incomplete aggregate, zero
// aggregate, zero target.
func ratioFor(t, a map[string]any) string {
	switch {
	case a["ownership_complete"] != true:
		return "N/A: aggregate ownership incomplete; excluded from the ratio denominator"
	case external(a) == 0:
		return "N/A: aggregate has zero external package surface"
	case external(t) == 0:
		return "N/A: target has zero external package surface"
	}
	return fmt.Sprintf("%d/%d", external(a), external(t))
}

var fxExit = map[string]int{"unchanged": 0, "changed": 1, "unscored": 3}

type fixture struct {
	files                    map[string][]byte
	collection, registration string
	committed                []byte // the committed manifest; nil is the sessions' own
	admitSession             string
	compareSession           string
}

func js(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

func fxIdentity(main, goos, goarch, archived string, b []byte) map[string]any {
	return map[string]any{"archived_path": archived, "sha256": sha256Hex(b), "main_path": main, "go_version": "go1.27.1",
		"goos": goos, "goarch": goarch, "vcs_revision": fxCommit, "vcs_modified": "false"}
}

func newFixture() *fixture { return fxBaselineSpec().render() }

// records renders the two record tables the reader needs: the collection
// record's target table and the registration's summary table.
func (s *fxSpec) records() (collection, registration string) {
	var c strings.Builder
	c.WriteString("# Record\n\n## Target preflight — closed\n\n")
	c.WriteString("| No. | Repository | Workdir / pattern | Matched package import path(s) | Module | `go.mod` | Disposition | Command |\n")
	c.WriteString("|---:|---|---|---|---|---|---|---|\n")
	for _, t := range s.targets {
		disp := "MATCH"
		if t.dropped {
			disp = "DROPPED (unbuildable)"
		}
		if t.supplement {
			disp = "MATCH (supplement)"
		}
		fmt.Fprintf(&c, "| %d | %s | `%s` / `%s` | `x` | `x` | `go.mod` | %s | `%d` |\n", t.row, t.repo, t.workdir, t.pattern, disp, t.row)
	}
	var r strings.Builder
	r.WriteString("# Registration\n\n## Summary\n\n")
	r.WriteString("| # | Repository | Composition row (owner's) | Alternative row (owner's) | Origin pool (owner's) | Pinned SHA (fixed for this registration) | Vendors at the pin; cache priming | Section |\n")
	r.WriteString("|---|---|---|---|---|---|---|---|\n")
	for i, rp := range s.repos {
		fmt.Fprintf(&r, "| %d | `o/%s` | %s | — | landscape (only pool) | `%s` | no | s |\n", i+1, rp.name, rp.composition, rp.pin)
	}
	return c.String(), r.String()
}

// render writes the spec as a store, with the records beside it.
func (s *fxSpec) render() *fixture {
	collection, registration := s.records()
	f := &fixture{files: map[string][]byte{}, collection: collection, registration: registration,
		admitSession: sAdmit, compareSession: sCompare}
	put := func(p string, b []byte) { f.files[p] = b }
	var repos, targets []any
	for _, r := range s.repos {
		m := map[string]any{"name": r.name, "pin": r.pin, "class": r.class, "registration_section": "o/" + r.name, "context": fxRegisteredContext(r.workspace)}
		if r.copied {
			m["disposable_copy"] = map[string]any{"integrity_files": r.integrityFiles()}
		}
		if r.aggWorkdir != "" {
			m["aggregate"] = map[string]any{"workdir": r.aggWorkdir, "patterns": r.aggPatterns, "coverage_evidence": map[string]any{}}
		}
		if r.exception {
			m["aggregate_exception"] = "§14.5: \"Cert-manager is the explicit exception\""
		}
		repos = append(repos, m)
	}
	for _, t := range s.targets {
		if t.dropped {
			continue
		}
		targets = append(targets, map[string]any{"row": t.row, "repository": t.repo, "workdir": t.workdir, "pattern": t.pattern,
			"first_party_modules": t.firstParty, "gomod": t.gomod})
	}
	man := js(map[string]any{"manifest_version": 1, "image": "golang@sha256:x", "platform": "linux/amd64", "container_env": []string{},
		"repositories": repos, "targets": targets})
	session := func(name, stage string, args []string, result any) {
		dir := "sessions/" + name
		put(dir+"/manifest.json", man)
		put(dir+"/runner.bin", fxRunner)
		put(dir+"/session.json", js(map[string]any{"stage": stage, "args": append([]string{"-store", fxStore}, args...),
			"started_utc": "2026-01-01T00:00:00Z", "manifest_sha256": sha256Hex(man), "manifest_source": "embedded",
			"runner_sha256": sha256Hex(fxRunner), "runner_build": map[string]any{"archived_path": "runner.bin", "sha256": "",
				"main_path": "github.com/lucaf/depmag/internal/corpusownership", "go_version": "go1.27.1", "goos": "darwin",
				"goarch": "arm64", "vcs_revision": fxCommit, "vcs_modified": "false"}}))
		put(dir+"/session-end.json", js(map[string]any{"ended_utc": "2026-01-01T00:00:01Z", "summary": map[string]any{"error": "", "result": result}}))
	}
	tool := func(sess, name string, b []byte, main, goos, goarch string) {
		put("sessions/"+sess+"/tools/"+name, b)
		put("sessions/"+sess+"/tools/"+name+".identity.json", js(fxIdentity(main, goos, goarch, fxStore+"/sessions/"+sess+"/tools/"+name, b)))
	}
	session(sCollect, "collect", nil, []string{})
	tool(sCollect, "depmag", fxDepmag, "github.com/lucaf/depmag/cmd/depmag", "linux", "amd64")
	session(sCollect2, "collect", []string{"-reason", fxReason}, []string{})
	tool(sCollect2, "depmag", fxDepmag, "github.com/lucaf/depmag/cmd/depmag", "linux", "amd64")
	session(sAgg, "aggregate", nil, []string{})
	tool(sAgg, "depmag", fxDepmag, "github.com/lucaf/depmag/cmd/depmag", "linux", "amd64")
	session(sConf, "configure", []string{"-repo", "alpha", "-file", "/host/x/alpha.config.json"}, fxDigest)
	session(sConfE, "configure", []string{"-repo", "delta", "-file", "/host/x/delta.config.json"}, fxDigestE)
	session(sConfZ, "configure", []string{"-repo", "alpha", "-file", "/host/x/alpha-empty.config.json"}, fxDigestZ)
	session(sConfC, "configure", []string{"-repo", "cert-manager", "-file", "/host/x/cm.config.json"}, fxDigestC)
	session(sConfW, "configure", []string{"-repo", "delta", "-file", "/host/x/delta-w.config.json"}, fxDigestW)
	session(sAdmit, "admit", nil, map[string]any{"eligible": len(s.targets)})
	session(sCompare, "compare", nil, len(s.targets))
	tool(sCompare, "scopecheck", fxScope, "github.com/lucaf/depmag/internal/scopecheck", "darwin", "arm64")

	configs := s.configs
	if configs == nil {
		configs = []fxArchivedConfig{
			{fxDigest, "alpha", sConf, "alpha-01/001"}, {fxDigestE, "delta", sConfE, "delta/001"},
			{fxDigestZ, "alpha", sConfZ, "alpha/002"}, {fxDigestC, "cert-manager", sConfC, "cert-manager-03/001"},
		}
	}
	for _, c := range configs {
		rules := fxRulesOf(c.digest)
		evidence := []any{}
		for _, r := range rules {
			evidence = append(evidence, map[string]any{"class": r.Class, "pattern": r.Pattern, "evidence": []any{}})
		}
		put("configs/"+c.digest+"/config.json", []byte(fxBytesOf(c.digest)))
		put("configs/"+c.digest+"/record.json", js(map[string]any{"repository": c.repo, "sha256": c.digest, "archived_utc": "2026-01-01T00:00:00Z",
			"session": c.session, "origin": "response", "declared_rules": rules, "evidence_verified_at_pin": []string{}}))
		put("configs/"+c.digest+"/evidence.json", js(map[string]any{"repository": c.repo, "origin": "response", "triggered_by": []string{c.trigger},
			"authority": "an owner ruling in CORPUS-REGISTRATION.md", "assertions": evidence}))
	}

	attempt := func(kind, id, subject, sess, config, purpose string, previous []string, r *fxRepo, doc map[string]any) {
		a := map[string]any{"id": id, "kind": map[string]string{"attempts": "target", "aggregates": "aggregate"}[kind],
			"subject": subject, "session": sess, "manifest_sha256": sha256Hex(man), "purpose": purpose, "previous_attempts": previous,
			"config": config, "discovered_configuration": nil,
			"depmag": fxIdentity("github.com/lucaf/depmag/cmd/depmag", "linux", "amd64", fxStore+"/sessions/"+sess+"/tools/depmag", fxDepmag),
			"argv":   []string{"docker"}, "started_utc": "2026-01-01T00:00:00Z", "ended_utc": "2026-01-01T00:00:01Z", "exit": 0,
			"checkout_before": map[string]any{"head": r.pin, "status_porcelain_ignored": "", "git_exit_head": 0, "git_exit_status": 0, "ok": true},
			"checkout_after":  map[string]any{"head": r.pin, "status_porcelain_ignored": "", "git_exit_head": 0, "git_exit_status": 0, "ok": true},
			"outcome":         "document", "acquisition": "ok", "config_digest_check": "ok"}
		if purpose == "configured" {
			a["reason"] = fxReason
		}
		if r.copied {
			a["copy_integrity"] = map[string]any{"before": r.integrityFiles(), "after": r.integrityFiles(), "ok": true}
		}
		put(kind+"/"+id+"/attempt.json", js(a))
		put(kind+"/"+id+"/exit", []byte("0\n"))
		put(kind+"/"+id+"/stderr", nil)
		put(kind+"/"+id+"/stdout", js(doc))
	}
	purposeOf := func(config string, n int) string {
		switch {
		case config != "none":
			return "configured"
		case n > 1:
			return "rerun"
		}
		return "initial"
	}
	admitted := map[string]string{}
	for _, t := range s.targets {
		if t.dropped {
			continue
		}
		var previous []string
		for i, e := range t.earlier {
			id := fmt.Sprintf("%s/%03d", t.id, i+1)
			attempt("attempts", id, t.id, sCollect, e.config, purposeOf(e.config, i+1), append([]string{}, previous...), s.repo(t.repo), e.doc)
			previous = append(previous, id)
		}
		n := len(t.earlier) + 1
		id := fmt.Sprintf("%s/%03d", t.id, n)
		sess := sCollect
		if n > 1 {
			sess = sCollect2
		}
		attempt("attempts", id, t.id, sess, t.config, purposeOf(t.config, n), append([]string{}, previous...), s.repo(t.repo), t.doc)
		admitted[t.id] = id
	}
	for _, a := range s.aggregates {
		var previous []string
		for i := 1; i < a.n; i++ {
			previous = append(previous, fmt.Sprintf("%s/%03d", a.repo, i))
		}
		attempt("aggregates", fmt.Sprintf("%s/%03d", a.repo, a.n), a.repo, sAgg, a.config, purposeOf(a.config, a.n), previous, s.repo(a.repo), a.doc)
	}

	// Admission: one eligible entry per target, its observation counted from
	// its document here.
	var ads []any
	var tsv strings.Builder
	tsv.WriteString("target\tattempt\tstatus\tconfigured\tgates\n")
	for _, t := range s.targets {
		if t.dropped {
			continue
		}
		rows, local := docRoots(t.doc)
		if local == nil {
			local = []string{}
		}
		rules := fxRulesOf(t.config)
		assertions, applied, by := []string{}, []Rule{}, []any{}
		for i, r := range rules {
			assertions = append(assertions, r.Pattern+" -> "+r.Class)
			if i == 0 {
				applied = append(applied, r)
				by = append(by, map[string]any{"module": r.Pattern, "class": "first-party", "decided_by": "assertion", "rules": []Rule{r},
					"replace": map[string]any{"rel_dir": "x", "path_withheld": false}})
			}
		}
		if rules == nil {
			rules = []Rule{}
		}
		o := map[string]any{"repository": t.repo, "repository_kind": s.repo(t.repo).class, "registration_section": "o/" + t.repo,
			"target": t.doc["target"], "ownership_assertions": assertions, "ownership_complete": t.doc["ownership_complete"],
			"effective_context": t.doc["effective_context"], "external_packages": external(t.doc), "external_modules": 2,
			"direct_roots": len(rows), "configured": t.config != "none", "configuration": nil, "declared_rules": rules,
			"applied_rules": applied, "modules_decided_by_assertion": by, "roots_retaining_via_local": local,
			"section_3_4_identity_checked": len(local) == 0}
		if t.config != "none" {
			o["configuration"] = map[string]any{"sources": []any{map[string]any{"kind": "explicit"}}, "digest": t.config, "verified_from": "archived bytes configs/" + t.config}
		}
		status, findings, gates := "eligible", []any{}, ""
		if t.status != "" {
			status, findings, gates = t.status, []any{map[string]any{"gate": "G9", "why": "ownership_complete is false"}}, "G9"
		}
		var earlier []string
		for i := range t.earlier {
			earlier = append(earlier, fmt.Sprintf("%s/%03d", t.id, i+1))
		}
		if earlier == nil {
			earlier = []string{}
		}
		ads = append(ads, map[string]any{"target": t.id, "attempt": admitted[t.id], "earlier_attempts": earlier, "status": status,
			"findings": findings, "observation": o})
		fmt.Fprintf(&tsv, "%s\t%s\t%s\t%t\t%s\n", t.id, admitted[t.id], status, t.config != "none", gates)
	}
	put("sessions/"+sAdmit+"/admission.json", js(ads))
	put("sessions/"+sAdmit+"/admission.tsv", []byte(tsv.String()))

	// Comparisons: a disposition per target; a checker run per target the
	// spec gives a verdict.
	var cs []any
	scID := fxIdentity("github.com/lucaf/depmag/internal/scopecheck", "darwin", "arm64", fxStore+"/sessions/"+sCompare+"/tools/scopecheck", fxScope)
	for _, t := range s.targets {
		if t.dropped {
			continue
		}
		r := s.repo(t.repo)
		switch {
		case t.status != "":
			reassessed := t.status
			if t.reassessed != "" {
				reassessed = t.reassessed
			}
			if reassessed == "final_exclusion" {
				panic("fixture: " + t.id + " is excluded by the owner; name the comparison session's own status (fxTarget.reassessed)")
			}
			cs = append(cs, map[string]any{"target": t.id, "admission": reassessed, "aggregate": map[string]any{"repository": t.repo, "config": "", "status": ""},
				"outcome": "not_compared: target not admitted (" + reassessed + ")", "ratio": "N/A: target not admitted"})
			continue
		case r.class == "C":
			cs = append(cs, map[string]any{"target": t.id, "admission": "eligible", "aggregate": map[string]any{"repository": t.repo,
				"config": t.config, "status": "not_applicable", "why": "class C"}, "outcome": "not_applicable", "ratio": "not_applicable"})
			continue
		case r.exception:
			cs = append(cs, map[string]any{"target": t.id, "admission": "eligible", "aggregate": map[string]any{"repository": t.repo,
				"config": t.config, "status": "undefined", "why": "x"}, "outcome": "undefined: x", "ratio": "undefined: x"})
			continue
		}
		a := s.paired(t)
		aid := fmt.Sprintf("%s/%03d", a.repo, a.n)
		rec := "comparisons/" + t.id + "/001"
		cs = append(cs, map[string]any{"target": t.id, "admission": "eligible", "aggregate": map[string]any{"repository": t.repo,
			"config": t.config, "attempt": aid, "status": "available", "acquisition": "ok",
			"ownership_complete": a.doc["ownership_complete"], "external_packages": external(a.doc)},
			"outcome": t.verdict, "record": fxStore + "/" + rec, "scopecheck_exit": fxExit[t.verdict], "ratio": ratioFor(t.doc, a.doc)})
		put(rec+"/comparison.json", js(map[string]any{"argv": []string{scID["archived_path"].(string),
			fxStore + "/attempts/" + admitted[t.id] + "/stdout", fxStore + "/aggregates/" + aid + "/stdout"},
			"started_utc": "2026-01-01T00:00:00Z", "ended_utc": "2026-01-01T00:00:00Z", "target_attempt": admitted[t.id],
			"aggregate_attempt": aid, "scopecheck": scID, "outcome": t.verdict, "written_utc": "2026-01-01T00:00:00Z"}))
		put(rec+"/stdout", []byte(checkerOutput(t.doc, a.doc, t.verdict)))
		put(rec+"/stderr", nil)
		put(rec+"/exit", []byte(fmt.Sprintf("%d\n", fxExit[t.verdict])))
	}
	put("sessions/"+sCompare+"/comparisons.json", js(cs))
	return f
}

func (f *fixture) tarball(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	var names []string
	for n := range f.files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b := f.files[n]
		if err := tw.WriteHeader(&tar.Header{Name: "store/" + n, Mode: 0o444, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// edit rewrites one JSON file of the store through fn.
func (f *fixture) edit(t *testing.T, name string, fn func(v any) any) {
	t.Helper()
	var v any
	if err := json.Unmarshal(f.files[name], &v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	f.files[name] = js(fn(v))
}

// obj edits one JSON object file through fn.
func (f *fixture) obj(t *testing.T, name string, fn func(m map[string]any)) {
	t.Helper()
	f.edit(t, name, func(v any) any { fn(v.(map[string]any)); return v })
}

// entry edits the object of a JSON list file whose "target" is the given one.
func (f *fixture) entry(t *testing.T, name, target string, fn func(m map[string]any)) {
	t.Helper()
	f.edit(t, name, func(v any) any {
		for _, e := range v.([]any) {
			if m := e.(map[string]any); m["target"] == target {
				fn(m)
				return v
			}
		}
		t.Fatalf("%s has no entry for %s", name, target)
		return v
	})
}

// copyDir copies every file under one store directory to another.
func (f *fixture) copyDir(from, to string) {
	for k, v := range f.files {
		if rest, ok := strings.CutPrefix(k, from+"/"); ok {
			f.files[to+"/"+rest] = v
		}
	}
}

func (f *fixture) remove(prefix string) {
	for k := range f.files {
		if strings.HasPrefix(k, prefix) {
			delete(f.files, k)
		}
	}
}

// manifests edits every session's manifest and the committed one alike.
func (f *fixture) manifests(t *testing.T, fn func(m map[string]any)) {
	t.Helper()
	var out []byte
	for k := range f.files {
		if strings.HasPrefix(k, "sessions/") && strings.HasSuffix(k, "/manifest.json") {
			f.obj(t, k, fn)
			out = f.files[k]
		}
	}
	for k := range f.files {
		if strings.HasPrefix(k, "sessions/") && strings.HasSuffix(k, "/session.json") {
			f.obj(t, k, func(m map[string]any) { m["manifest_sha256"] = sha256Hex(out) })
		}
	}
	for k := range f.files {
		if strings.HasSuffix(k, "/attempt.json") {
			f.obj(t, k, func(m map[string]any) { m["manifest_sha256"] = sha256Hex(out) })
		}
	}
	f.committed = out
}

func (f *fixture) options() Options {
	committed := f.committed
	if committed == nil {
		committed = f.files["sessions/"+sAdmit+"/manifest.json"]
	}
	return Options{ToolsCommit: fxCommit, AdmitSession: f.admitSession, CompareSession: f.compareSession,
		CommittedManifest: committed, Collection: f.collection, Registration: f.registration}
}

// buildErr reads the store and reconciles it, returning build's error.
func (f *fixture) buildErr(t *testing.T) (*Base, error) {
	t.Helper()
	tarball := f.tarball(t)
	ev, err := readStore(bytes.NewReader(tarball))
	if err != nil {
		t.Fatal(err)
	}
	ev.SHA256 = sha256Hex(tarball)
	return build(ev, f.options())
}

func (f *fixture) build(t *testing.T) *Base {
	t.Helper()
	b, err := f.buildErr(t)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func findingsOf(b *Base) string {
	var s []string
	for _, f := range b.Findings {
		s = append(s, f.Check+"/"+f.Condition+" "+f.Kind+" "+f.Subject+": "+f.Detail)
	}
	return strings.Join(s, "\n")
}

// hasFinding says whether the base reports check/cond on subject.
func hasFinding(b *Base, check, cond, subject string) bool {
	for _, f := range b.Findings {
		if f.Check == check && (cond == "" || f.Condition == cond) && (subject == "" || f.Subject == subject) {
			return true
		}
	}
	return false
}

// spec applies an edit to a fresh baseline spec.
func spec(edit func(s *fxSpec)) func() *fxSpec {
	return func() *fxSpec {
		s := fxBaselineSpec()
		edit(s)
		return s
	}
}

// vNotAdmitted holds delta-06 at G9 with incomplete ownership.
var vNotAdmitted = spec(func(s *fxSpec) {
	t := s.target("delta-06")
	t.status = "unresolved_ownership"
	t.verdict = ""
	t.doc["ownership_complete"] = false
	t.doc["unresolved_local_boundaries"] = []string{"example.com/z"}
})

// tsvRow is the row of a generated table whose first cell is key, by column.
func tsvRow(t *testing.T, tb table, key string) map[string]string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(string(tb.bytes()), "\n"), "\n")
	header := strings.Split(lines[0], "\t")
	for _, l := range lines[1:] {
		c := strings.Split(l, "\t")
		if c[0] == key {
			out := map[string]string{}
			for i, h := range header {
				out[h] = c[i]
			}
			return out
		}
	}
	t.Fatalf("%s has no row %s", tb.name, key)
	return nil
}

// tsvRowBy is the row of a generated table whose cell in column col is
// key, by column.
func tsvRowBy(t *testing.T, tb table, col, key string) map[string]string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(string(tb.bytes()), "\n"), "\n")
	header := strings.Split(lines[0], "\t")
	at := -1
	for i, h := range header {
		if h == col {
			at = i
		}
	}
	if at < 0 {
		t.Fatalf("%s has no column %s", tb.name, col)
	}
	for _, l := range lines[1:] {
		c := strings.Split(l, "\t")
		if c[at] == key {
			out := map[string]string{}
			for i, h := range header {
				out[h] = c[i]
			}
			return out
		}
	}
	t.Fatalf("%s has no row with %s %s", tb.name, col, key)
	return nil
}

// tableNamed is the table of the given name.
func tableNamed(t *testing.T, ts []table, name string) table {
	t.Helper()
	for _, x := range ts {
		if x.name == name {
			return x
		}
	}
	t.Fatalf("no table %s", name)
	return table{}
}

// memberRow is the membership row of a target.
func memberRow(t *testing.T, b *Base, id string) MemberRow {
	t.Helper()
	for _, m := range b.Membership {
		if m.Target == id {
			return m
		}
	}
	t.Fatalf("no membership row for %s", id)
	return MemberRow{}
}

func aggregateRowOf(b *Base, repo string) AggregateRow {
	for _, a := range b.Aggregates {
		if a.Repository == repo {
			return a
		}
	}
	return AggregateRow{}
}

func targetRowOf(b *Base, id string) *TargetRow {
	for i := range b.Targets {
		if b.Targets[i].Target == id {
			return &b.Targets[i]
		}
	}
	return nil
}

func comparisonRowOf(b *Base, id string) *ComparisonRow {
	for i := range b.Comparisons {
		if b.Comparisons[i].Target == id {
			return &b.Comparisons[i]
		}
	}
	return nil
}
