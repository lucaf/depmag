package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const testCommit = "0123456789abcdef0123456789abcdef01234567"

// fakeExec stands in for git, docker and scopecheck. It records every argv.
// A docker run is answered by respond, keyed by what the runner asked for.
type fakeExec struct {
	mu   sync.Mutex
	argv [][]string
	// heads and status answer git per checkout directory's base name.
	heads, status map[string]string
	// statusAfter, when set, is returned from status read number dirtyFrom
	// (default 2) on.
	statusAfter map[string]string
	dirtyFrom   map[string]int
	statusReads map[string]int
	// files answers `git show PIN:path` per repository.
	files   map[string]map[string]string
	respond func(run dockerRun) Result
	// real passes these executables through to the host; other answers any
	// other command.
	real  map[string]bool
	other func(argv []string) Result
	// image is the only image docker inspects successfully.
	image string
}

// dockerRun is a parsed `docker run`.
type dockerRun struct {
	argv     []string
	env      map[string]string
	mounts   []string
	workdir  string
	depmag   []string // depmag's argv after the image (or after the wrapper)
	patterns []string
	config   bool
	outDir   string // host side of /out, for the disposable copy
}

func newFake() *fakeExec {
	return &fakeExec{heads: map[string]string{}, status: map[string]string{}, statusReads: map[string]int{},
		files: map[string]map[string]string{}, real: map[string]bool{}}
}

func (f *fakeExec) Run(argv []string) Result {
	f.mu.Lock()
	f.argv = append(f.argv, append([]string(nil), argv...))
	f.mu.Unlock()
	now := time.Now().UTC()
	ok := func(out string) Result { return Result{Stdout: []byte(out), Started: now, Ended: now} }
	if f.real[argv[0]] {
		return execReal{}.Run(argv)
	}
	switch argv[0] {
	case "git":
		repo := filepath.Base(argv[3])
		if argv[1] != "--no-optional-locks" || argv[2] != "-C" {
			return Result{Exit: 129, Stderr: []byte("fake git: unexpected invocation")}
		}
		want := map[string][]string{"rev-parse": {"HEAD"}, "status": {"--porcelain", "--ignored"},
			"ls-tree": {"-r", "--name-only", f.heads[repo]}}
		if w, ok := want[argv[4]]; ok && strings.Join(argv[5:], " ") != strings.Join(w, " ") {
			return Result{Exit: 129, Stderr: []byte("fake git: unexpected arguments")}
		}
		switch argv[4] {
		case "rev-parse":
			return ok(f.heads[repo] + "\n")
		case "status":
			f.mu.Lock()
			f.statusReads[repo]++
			n := f.statusReads[repo]
			f.mu.Unlock()
			from := 2
			if v, set := f.dirtyFrom[repo]; set {
				from = v
			}
			if s, set := f.statusAfter[repo]; set && n >= from {
				return ok(s)
			}
			return ok(f.status[repo])
		case "show":
			spec := strings.SplitN(argv[5], ":", 2)
			if spec[0] != f.heads[repo] {
				return Result{Exit: 128, Stderr: []byte("bad revision")}
			}
			b, found := f.files[repo][spec[1]]
			if !found {
				return Result{Exit: 128, Stderr: []byte("no such path")}
			}
			return ok(b)
		case "ls-tree":
			var names []string
			for n := range f.files[repo] {
				names = append(names, n)
			}
			return ok(strings.Join(sortedKeys(func() map[string]bool {
				m := map[string]bool{}
				for _, n := range names {
					m[n] = true
				}
				return m
			}()), "\n") + "\n")
		}
	case "docker":
		if argv[1] == "image" {
			if argv[len(argv)-1] != f.image {
				return Result{Exit: 1, Stderr: []byte("No such image")}
			}
			return ok("[{}]")
		}
		run := parseDockerRun(argv)
		if f.respond == nil {
			return Result{Exit: 125, Stderr: []byte("no response planned")}
		}
		return f.respond(run)
	}
	if f.other != nil {
		return f.other(argv)
	}
	return Result{Exit: -1, StartError: "fakeExec: unknown command " + argv[0]}
}

func parseDockerRun(argv []string) dockerRun {
	d := dockerRun{argv: argv, env: map[string]string{}}
	i := 2
	for ; i < len(argv); i++ {
		switch a := argv[i]; a {
		case "-e":
			kv := strings.SplitN(argv[i+1], "=", 2)
			d.env[kv[0]] = kv[1]
			i++
		case "-v":
			d.mounts = append(d.mounts, argv[i+1])
			if strings.HasSuffix(argv[i+1], ":"+containerOut) {
				d.outDir = strings.TrimSuffix(argv[i+1], ":"+containerOut)
			}
			i++
		case "-w":
			d.workdir = argv[i+1]
			i++
		case "--platform", "--network":
			i++
		default:
			if !strings.HasPrefix(a, "-") {
				goto image
			}
		}
	}
image:
	rest := argv[i+1:]
	for j, a := range rest {
		if a == containerDepmag {
			d.depmag = rest[j:]
			break
		}
	}
	for j := 4; j < len(d.depmag); j++ {
		if d.depmag[j] == "--config" {
			d.config = true
			j++
			continue
		}
		d.patterns = append(d.patterns, d.depmag[j])
	}
	return d
}

// ctxJSON is a context in a document's representation.
func ctxJSON(c Context) map[string]any {
	return map[string]any{
		"goos": c.GOOS, "goarch": c.GOARCH, "cgo": c.CGO, "tags": c.Tags, "module_mode": c.ModuleMode,
		"modfile": nil, "overlay": nil, "workspace": c.Workspace, "tests": c.Tests, "toolchain": c.Toolchain,
		"declared_go": "1.26", "declared_toolchain": nil,
	}
}

// doc builds a surface document with the fields §8.4 requires. Each
// option edits the map before it is encoded.
func doc(target []string, ctx Context, fp []string, opts ...func(map[string]any)) []byte {
	d := map[string]any{
		"schema_version":              1,
		"target":                      target,
		"effective_context":           ctxJSON(ctx),
		"classification":              map[string]any{"applied_rules": []any{}, "excluded_by_rule": []any{}, "excluded_total": map[string]int{"modules": 0, "packages": 0}},
		"findings":                    map[string]any{"unmatched_rules": []any{}, "overlapping": []any{}},
		"matched_packages":            []string{fp[0] + "/cmd"},
		"first_party_modules":         fp,
		"modules":                     []any{},
		"ownership_complete":          true,
		"unresolved_local_boundaries": []string{},
		"ownerless_external_packages": 0,
		"surface": map[string]any{"packages": []any{}, "external_modules": 1, "roots": []any{
			map[string]any{"root": "ex.com/dep", "reachable_packages": []string{"ex.com/dep"}, "lost_packages": []string{"ex.com/dep"},
				"retained_by_root": []string{}, "retained_via_local": []string{}, "shared": 0,
				"affected_modules": []string{"ex.com/dep"}, "fully_removed_modules": []string{"ex.com/dep"}},
		}},
	}
	for _, o := range opts {
		o(d)
	}
	b, err := json.Marshal(d)
	if err != nil {
		panic(err)
	}
	return b
}

func withConfig(digest string, sources []ConfigSource, rules []Rule) func(map[string]any) {
	return func(d map[string]any) {
		d["config"] = map[string]any{"sources": sources, "digest": digest, "declared_rules": rules}
		d["classification"].(map[string]any)["applied_rules"] = rules
	}
}

func withContext(key string, v any) func(map[string]any) {
	return func(d map[string]any) { d["effective_context"].(map[string]any)[key] = v }
}

func withField(key string, v any) func(map[string]any) {
	return func(d map[string]any) { d[key] = v }
}

func baseContext() Context {
	return Context{GOOS: "linux", GOARCH: "amd64", CGO: true, Tags: []string{}, ModuleMode: "readonly",
		ModFile: nullBytes, Overlay: nullBytes, Workspace: []string{}, Tests: "exclude", Toolchain: "go1.27.1"}
}

const pinAlpha = "1111111111111111111111111111111111111111"
const pinRook = "2222222222222222222222222222222222222222"
const pinExt = "3333333333333333333333333333333333333333"

// testManifest has a two-target repository with an aggregate, a
// disposable-copy repository, a ruled repository, a class C library and
// an aggregate exception.
func testManifest() *Manifest {
	ctx := baseContext()
	rookCtx := baseContext()
	rookCtx.Workspace = []string{"ex.com/rook", "ex.com/rook/apis"}
	agg := func() *Aggregate {
		return &Aggregate{Workdir: ".", Patterns: []string{"./..."}, CoverageEvidence: CoverageEvidence{"c.tar.gz", strings.Repeat("a", 64)}}
	}
	return &Manifest{ManifestVersion: 1, Image: "golang@sha256:" + strings.Repeat("8", 64), Platform: "linux/amd64",
		ContainerEnv: []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1", "GOENV=off", "GOFLAGS=", "GOWORK=",
			"GOTOOLCHAIN=local", "GOPROXY=off", "GONOPROXY=none", "GOSUMDB=off"},
		Repositories: []Repository{
			{Name: "alpha", Pin: pinAlpha, Class: "B", RegistrationSection: "o/alpha", Context: ctx, Aggregate: agg()},
			{Name: "rook", Pin: pinRook, Class: "A", RegistrationSection: "o/rook", Context: rookCtx, Aggregate: agg(),
				DisposableCopy: &DisposableCopy{IntegrityFiles: map[string]string{"go.mod": strings.Repeat("b", 64), "go.work": strings.Repeat("c", 64)}}},
			{Name: "ext", Pin: pinExt, Class: "D", RegistrationSection: "o/ext", Context: ctx, Aggregate: agg(),
				OwnershipRuling: &OwnershipRuling{ID: "ext-ruling", Authority: "registration: ext ruling", Count: 2,
					GoModGroups: []string{"apis/go.mod", "providers/*/go.mod"}, Class: "first_party"}},
			{Name: "lib", Pin: strings.Repeat("4", 40), Class: "C", RegistrationSection: "o/lib", Context: ctx},
			{Name: "certm", Pin: strings.Repeat("5", 40), Class: "D", RegistrationSection: "o/certm", Context: ctx,
				AggregateException: "§14.5 exception"},
		},
		Targets: []Target{
			{Row: 1, Repository: "alpha", Workdir: ".", Pattern: "./cmd/a", FirstPartyModules: []string{"ex.com/alpha"}, GoMod: []string{"go.mod"}},
			{Row: 2, Repository: "alpha", Workdir: ".", Pattern: "./cmd/b", FirstPartyModules: []string{"ex.com/alpha"}, GoMod: []string{"go.mod"}},
			{Row: 3, Repository: "rook", Workdir: ".", Pattern: "./cmd/rook", FirstPartyModules: []string{"ex.com/rook"}, GoMod: []string{"go.mod"}},
			{Row: 4, Repository: "ext", Workdir: ".", Pattern: ".", FirstPartyModules: []string{"ex.com/ext"}, GoMod: []string{"go.mod"}},
			{Row: 5, Repository: "lib", Workdir: ".", Pattern: "./...", FirstPartyModules: []string{"ex.com/lib"}, GoMod: []string{"go.mod"}},
			{Row: 6, Repository: "certm", Workdir: "cmd/c", Pattern: ".", FirstPartyModules: []string{"ex.com/certm/c"}, GoMod: []string{"cmd/c/go.mod"}},
		},
	}
}

// harness is a session over a temporary store and checkouts directory.
type harness struct {
	t    *testing.T
	s    *Session
	fake *fakeExec
	m    *Manifest
}

func newHarness(t *testing.T) *harness { return newHarnessWith(t, testManifest()) }

func newHarnessWith(t *testing.T, m *Manifest) *harness {
	t.Helper()
	if err := m.validate(); err != nil {
		t.Fatal(err)
	}
	mb, _ := json.Marshal(m)
	root := t.TempDir()
	checkouts := filepath.Join(root, "checkouts")
	for _, r := range m.Repositories {
		if err := os.MkdirAll(filepath.Join(checkouts, r.Name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f := newFake()
	for _, r := range m.Repositories {
		f.heads[r.Name] = r.Pin
	}
	f.image = m.Image
	st := Store{Root: filepath.Join(root, "store")}
	dir := st.path("sessions", "test")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s := &Session{Store: st, Dir: dir, Name: "test", M: m, ManifestSHA256: sha256Hex(mb), Exec: f,
		Opt: Options{Store: st.Root, Checkouts: checkouts, Cache: filepath.Join(root, "cache"), Docker: "docker", ToolsCommit: testCommit}}
	s.Depmag = ToolIdentity{Path: filepath.Join(root, "depmag"), SHA256: strings.Repeat("d", 64),
		MainPath: "github.com/lucaf/depmag/cmd/depmag", GOOS: "linux", GOARCH: "amd64", Revision: testCommit, Modified: "false"}
	return &harness{t: t, s: s, fake: f, m: m}
}

// answer makes every docker run for a target answer with the document the
// function builds; rook's copy wrapper outputs are written as a correct run
// would write them.
func (h *harness) answer(fn func(run dockerRun) Result) {
	h.fake.respond = func(run dockerRun) Result {
		r := fn(run)
		if run.outDir != "" {
			sums := ""
			for _, f := range []string{"go.mod", "go.work"} {
				sums += h.m.repo("rook").DisposableCopy.IntegrityFiles[f] + "  " + f + "\n"
			}
			_ = os.WriteFile(filepath.Join(run.outDir, "integrity-before.sha256"), []byte(sums), 0o644)
			_ = os.WriteFile(filepath.Join(run.outDir, "integrity-after.sha256"), []byte(sums), 0o644)
			_ = os.WriteFile(filepath.Join(run.outDir, "depmag-exit"), []byte(fmt.Sprintf("%d\n", r.Exit)), 0o644)
			gosum := strings.Repeat("9", 64) + "  ./go.sum\n"
			_ = os.WriteFile(filepath.Join(run.outDir, "gosum-before.sha256"), []byte(gosum), 0o644)
			_ = os.WriteFile(filepath.Join(run.outDir, "gosum-after.sha256"), []byte(gosum), 0o644)
		}
		return r
	}
}

// goodDoc is a correct document for the target or aggregate run asked for.
func (h *harness) goodDoc(run dockerRun, opts ...func(map[string]any)) []byte {
	for _, t := range h.m.Targets {
		r := h.m.repo(t.Repository)
		if len(run.patterns) == 1 && run.patterns[0] == t.Pattern && strings.Contains(strings.Join(run.argv, " "), "/src/"+r.Name+":ro") &&
			(r.DisposableCopy != nil || run.workdir == "/src/"+r.Name+map[bool]string{true: "", false: "/" + t.Workdir}[t.Workdir == "."]) {
			if r.Aggregate != nil && len(r.Aggregate.Patterns) == 1 && r.Aggregate.Patterns[0] == t.Pattern {
				continue
			}
			want, _ := expectedTarget(t, *r)
			return doc(want, r.Context, t.FirstPartyModules, opts...)
		}
	}
	for _, r := range h.m.Repositories {
		if r.Aggregate != nil && strings.Join(run.patterns, " ") == strings.Join(r.Aggregate.Patterns, " ") &&
			strings.Contains(strings.Join(run.argv, " "), "/src/"+r.Name+":ro") {
			want, _ := expectedAggregateTarget(r)
			return doc(want, r.Context, h.m.aggregateModules(r.Name), opts...)
		}
	}
	h.t.Fatalf("no document for %v", run.argv)
	return nil
}

func (h *harness) target(id string) Target {
	t, ok := h.m.target(id)
	if !ok {
		h.t.Fatalf("no target %s", id)
	}
	return t
}

func (h *harness) collect(id, config, reason string) *Attempt {
	h.t.Helper()
	as, err := h.s.collect([]Target{h.target(id)}, config, reason)
	if err != nil {
		h.t.Fatal(err)
	}
	return as[0]
}

func (h *harness) admit(id string) Admission {
	return h.s.admitTarget(h.target(id))
}

// writeCheckoutFile puts a file in a checkout, as a tracked file at the pin.
func (h *harness) writeCheckoutFile(repo, rel, body string) {
	h.t.Helper()
	full := filepath.Join(h.s.Opt.Checkouts, repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		h.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		h.t.Fatal(err)
	}
	if h.fake.files[repo] == nil {
		h.fake.files[repo] = map[string]string{}
	}
	h.fake.files[repo][rel] = body
}

func ok(b []byte) Result { return Result{Stdout: b} }
