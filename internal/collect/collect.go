// Package collect builds a canonical, target-scoped package graph.
//
// It is the only place that sees machine-local paths. `go list -json` reports
// Dir, Root, GoMod and Replace.Dir as absolute paths on this machine; they are
// dropped here and never travel further (spec §9.4).
package collect

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
)

// Result is one collection: what was analysed, under what context, and what
// was found. It is the unit that later analysis reads and that --json emits.
type Result struct {
	Target      []string         `json:"target"`
	Context     buildctx.Context `json:"context"`
	Packages    []model.Package  `json:"packages"`
	Modules     []model.Module   `json:"modules"`
	Counts      model.Counts     `json:"counts"`
	Config      *model.ConfigRef `json:"config,omitempty"`
	Diagnostics []string         `json:"diagnostics,omitempty"`
	graph       model.Graph      `json:"-"`
}

// Graph exposes the adjacency of the collected packages.
func (r *Result) Graph() model.Graph { return r.graph }

// Options configure a collection.
type Options struct {
	Dir           string // directory to analyse in; the analysis root is derived from it
	Patterns      []string
	Flags         buildctx.Flags
	Config        string // --config, empty when not given
	AllowDownload bool
}

// ErrNoMatch reports a target pattern that matches no package.
//
// It is an error rather than a fallback: analysing the whole repository
// instead of the requested target would answer a different question, and
// answering a different question quietly is the failure this project exists
// to prevent (§2.1).
var ErrNoMatch = errors.New("target matches no package")

// Collect resolves the context and builds the graph.
func Collect(opt Options) (*Result, error) {
	if len(opt.Patterns) == 0 {
		return nil, fmt.Errorf("no target given")
	}

	// One Runner, so `go env`, the directives and `go list` all observe the
	// same environment under the same offline constraints (§2.2.1).
	runner := gotool.NewRunner(opt.Dir, opt.AllowDownload)

	env, err := runner.Env()
	if err != nil {
		return nil, describe(err, opt.AllowDownload)
	}
	root, err := analysisRoot(env)
	if err != nil {
		return nil, err
	}

	directives, err := runner.Directives()
	if err != nil {
		return nil, describe(err, opt.AllowDownload)
	}

	observed := buildctx.Observed{
		GOOS: env.GOOS, GOARCH: env.GOARCH, CGOEnabled: env.CGOEnabled,
		ExplicitGOOS:       os.Getenv("GOOS"),
		ExplicitGOARCH:     os.Getenv("GOARCH"),
		ExplicitCGOEnabled: os.Getenv("CGO_ENABLED"),
		GOWORK:             env.GOWORK, GOFLAGS: env.GOFLAGS,
		EffectiveToolchain: env.GOVERSION,
		DeclaredGo:         directives.Go,
		DeclaredToolchain:  directives.Toolchain,
		Root:               root,
		VendorPresent:      vendorPresent(root, env.GOWORK),
	}

	ctx, err := buildctx.Resolve(opt.Flags, observed)
	if err != nil {
		return nil, err
	}

	// Impose the resolved context on the collection, so what was recorded and
	// what was measured cannot drift apart.
	listRunner := runner.With(ctx.Environ()...)
	listRunner = listRunner.With("GOFLAGS=" + strings.Join(ctx.GoFlags(), " "))

	raw, err := listRunner.ListDeps(opt.Patterns...)
	if err != nil {
		var ge *gotool.Error
		if errors.As(err, &ge) && ge.NoMatch() {
			return nil, fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(opt.Patterns, " "))
		}
		return nil, describe(err, opt.AllowDownload)
	}
	// Order within acquisition (§9.1.1): the zero-match check, then the modules
	// owning matched packages, then discovery - which needs Module.Dir, and
	// canonicalization removes it. No second collection is required.
	matched := matchedModules(raw)
	if len(raw) == 0 || len(matched) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(opt.Patterns, " "))
	}

	cfg, err := ownership.Discover(ownership.Options{
		AnalysisRoot:    root,
		WorkspaceActive: ctx.Workspace,
		MatchedModules:  matched,
		Explicit:        opt.Config,
	})
	if err != nil {
		return nil, err
	}

	res := &Result{Target: append([]string(nil), opt.Patterns...), Context: ctx, Config: cfg}
	build(res, raw, root)
	return res, nil
}

// matchedModules returns the modules owning packages MATCHED by the target.
//
// `go list -deps` returns the whole reachable closure and marks everything
// that is only a dependency `DepOnly`. Candidates for the ownership
// configuration derive from the matched set alone: taking them from the
// reachable set would make every dependency's configuration a candidate,
// including modules in a cache the user does not control (§4.6).
func matchedModules(raw []gotool.RawPackage) []ownership.MatchedModule {
	seen := map[model.ModuleID]string{}
	for i := range raw {
		p := &raw[i]
		if p.DepOnly || p.Standard || p.Module == nil {
			continue
		}
		id := model.ModuleID(p.Module.Path)
		if _, ok := seen[id]; !ok {
			seen[id] = p.Module.Dir
		}
	}
	out := make([]ownership.MatchedModule, 0, len(seen))
	for id, dir := range seen {
		out = append(out, ownership.MatchedModule{Path: id, Dir: dir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// build turns the raw records into the canonical graph. Every machine-local
// field is read here and dropped.
func build(res *Result, raw []gotool.RawPackage, root string) {
	pkgs := make(map[model.PackageID]*model.Package, len(raw))
	mods := map[model.ModuleID]*model.Module{}
	graph := make(model.Graph, len(raw))

	for i := range raw {
		p := &raw[i]
		id := model.PackageID(p.ImportPath)
		pkg := &model.Package{
			ID: id, Path: p.ImportPath, Name: p.Name,
			Standard: p.Standard, ForTest: p.ForTest,
			Errors: collectErrors(p),
		}
		if p.Module != nil {
			mid := model.ModuleID(p.Module.Path)
			pkg.Module = mid
			if _, seen := mods[mid]; !seen {
				mods[mid] = canonicalModule(p.Module, root)
			}
		}
		pkgs[id] = pkg
	}

	// Edges are kept only between packages present in this target's closure.
	// An import that leads outside it would not be reachable from the target,
	// and recording it would describe a graph the target does not have.
	for i := range raw {
		id := model.PackageID(raw[i].ImportPath)
		var out []model.PackageID
		for _, imp := range raw[i].Imports {
			iid := model.PackageID(imp)
			if _, ok := pkgs[iid]; ok {
				out = append(out, iid)
			}
		}
		model.SortIDs(out)
		pkgs[id].Imports = out
		if len(out) > 0 {
			graph[id] = out
		}
	}

	ids := make([]model.PackageID, 0, len(pkgs))
	for id := range pkgs {
		ids = append(ids, id)
	}
	model.SortIDs(ids)
	for _, id := range ids {
		p := pkgs[id]
		res.Packages = append(res.Packages, *p)
		res.Counts.Packages++
		switch {
		case p.Standard:
			res.Counts.StandardPackages++
		case p.Module != "":
			res.Counts.ModulePackages++
		}
	}

	mids := make([]model.ModuleID, 0, len(mods))
	for id := range mods {
		mids = append(mids, id)
	}
	model.SortIDs(mids)
	for _, id := range mids {
		res.Modules = append(res.Modules, *mods[id])
	}
	res.Counts.Modules = len(mids)
	res.graph = graph

	for _, p := range res.Packages {
		for _, e := range p.Errors {
			res.Diagnostics = append(res.Diagnostics, p.Path+": "+e)
		}
	}
	sort.Strings(res.Diagnostics)
}

func canonicalModule(m *gotool.RawModule, root string) *model.Module {
	out := &model.Module{
		ID: model.ModuleID(m.Path), Path: m.Path,
		Version: m.Version, Main: m.Main, GoVersion: m.GoVersion,
	}
	if m.Replace != nil {
		r := &model.Replacement{Path: m.Replace.Path, Version: m.Replace.Version}
		if m.Replace.Dir != "" {
			if rel, err := filepath.Rel(root, m.Replace.Dir); err == nil && !strings.HasPrefix(rel, "..") {
				r.RelDir = filepath.ToSlash(rel)
			} else {
				// Outside the analysis root. The fact is recorded, the path is
				// not: it would identify this machine and nothing else.
				r.External = true
			}
		}
		out.Replace = r
	}
	return out
}

func collectErrors(p *gotool.RawPackage) []string {
	var out []string
	if p.Error != nil && p.Error.Err != "" {
		out = append(out, p.Error.Err)
	}
	for _, e := range p.DepsErrors {
		if e != nil && e.Err != "" {
			out = append(out, e.Err)
		}
	}
	return out
}

// analysisRoot is the directory every recorded path is relative to.
//
// The workspace root wins when a workspace is active. `go env GOMOD` reports
// the module enclosing the working directory, which in a workspace is whatever
// module happens to be found by walking up - possibly one that has nothing to
// do with the analysis. Deriving the root from it would compute every relative
// path against the wrong directory, silently.
func analysisRoot(env gotool.GoEnv) (string, error) {
	if env.GOWORK != "" && env.GOWORK != "off" {
		return filepath.Dir(env.GOWORK), nil
	}
	if env.GOMOD == "" || env.GOMOD == os.DevNull {
		return "", fmt.Errorf("not inside a Go module or workspace")
	}
	return filepath.Dir(env.GOMOD), nil
}

// vendorPresent reports whether the analysis should run in vendor mode.
// A workspace disables vendoring of the main module, so it is not enough for
// vendor/modules.txt to exist.
func vendorPresent(root, gowork string) bool {
	if gowork != "" && gowork != "off" {
		return false
	}
	_, err := os.Stat(filepath.Join(root, "vendor", "modules.txt"))
	return err == nil
}

// describe turns a Go command failure into a diagnostic that says what is
// actually wrong, rather than echoing the toolchain and leaving the user to
// guess whether the network was the problem.
func describe(err error, allowDownload bool) error {
	var ge *gotool.Error
	if errors.As(err, &ge) && ge.OfflineHint() && !allowDownload {
		return fmt.Errorf("%w\n\nthe default path performs no network access: "+
			"the module cache or toolchain this project needs is not present locally.\n"+
			"re-run with --allow-download to fetch it", err)
	}
	return err
}
