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
)

// Result is one collection: what was analysed, under what context, and what
// was found. It is the unit that later analysis reads and that --json emits.
type Result struct {
	Target      []string         `json:"target"`
	Context     buildctx.Context `json:"context"`
	Packages    []model.Package  `json:"packages"`
	Modules     []model.Module   `json:"modules"`
	Counts      model.Counts     `json:"counts"`
	Diagnostics []string         `json:"diagnostics,omitempty"`
	graph       model.Graph      `json:"-"`
}

// Graph exposes the adjacency of the collected packages.
func (r *Result) Graph() model.Graph { return r.graph }

// Options configure a collection.
type Options struct {
	Dir           string // repository root to analyse in
	Patterns      []string
	Flags         buildctx.Flags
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
	if env.GOMOD == "" || env.GOMOD == os.DevNull {
		return nil, fmt.Errorf("%s is not inside a Go module", opt.Dir)
	}
	root := filepath.Dir(env.GOMOD)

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
	if len(raw) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(opt.Patterns, " "))
	}

	res := &Result{Target: append([]string(nil), opt.Patterns...), Context: ctx}
	build(res, raw, root)

	if res.Counts.Packages == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(opt.Patterns, " "))
	}
	return res, nil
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
				// Outside the repository. The fact is recorded, the path is not:
				// it would identify this machine and nothing else.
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
