// Package collect builds a canonical, target-scoped package graph.
//
// It is the only place that sees machine-local paths. `go list -json` reports
// Dir, Root, GoMod and Replace.Dir as absolute paths on this machine; they are
// dropped here and never travel further (spec §9.4), except as §9.4 lets a
// path show: in a target's label or relative path, and in an error message.
package collect

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/version"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
	"github.com/lucaf/depmag/internal/reach"
)

// Result is one collection: what was analysed, under what context, and what
// was found. Later analysis reads it; the --json document is built from it.
type Result struct {
	Target []string `json:"target"`
	// TargetLocations is §9.4's `target_locations`: beside each label in
	// Target, the relative path of the pattern it was rendered from. Empty,
	// never nil, where no entry is a label. Not part of identity (§8.4).
	TargetLocations []TargetLocation `json:"target_locations"`
	Context         buildctx.Context `json:"effective_context"`
	Packages        []model.Package  `json:"packages"`
	Modules         []model.Module   `json:"modules"`
	Counts          model.Counts     `json:"counts"`
	Config          *model.ConfigRef `json:"config,omitempty"`

	// Classification and Findings are siblings rather than one nested in the
	// other (§8): applied_rules is a derived view of the configuration, while a
	// finding is a problem with applying it here.
	Classification *ownership.Classification    `json:"classification"`
	Findings       model.ClassificationFindings `json:"findings"`

	// MatchedPackages is the target resolved to packages: the seed of F0
	// (§2.4), the source of the first-party modules (§4.3.1) and of the
	// configuration candidate roots (§4.6). Never empty in a successful
	// result (§8) - an assertable invariant, not a formatting convention.
	//
	// Emitted at VARIANT identity and exempt from §10.3's reporting-boundary
	// aggregation, and not projected under --tests=only (§10.2): it is part
	// of the result's identity, like the build context, not a reported
	// measurement.
	MatchedPackages []model.PackageID `json:"matched_packages"`

	Diagnostics []string    `json:"diagnostics,omitempty"`
	graph       model.Graph `json:"-"`

	// directRoots is step 7's output (§13.1, §2.5, §2.6): the target's direct
	// roots and, for each, its entry edges - computed once by
	// reach.DirectRoots and stored here rather than recomputed by whatever
	// consumes it (§2.6). Unexported like `graph`: nothing in §8 gives it an
	// emission rule yet, and steps 8+ (edge-removal impact, the CLI) are the
	// first consumers, none of which exist in this package.
	directRoots []model.DirectRoot

	// attribution is step 6's output (§13.1, §3.4, §4.8): the owner set R_X
	// of every direct root, §4.8's completeness condition, and the
	// retained-by-root / retained-via-local split. Unexported for the same
	// reason directRoots and graph are: §8 gives none of these quantities an
	// emission rule, and step 8 and the CLI - neither of which exists - are
	// its first consumers.
	attribution model.Attribution

	// impact is step 8's and step 9's output (§13.1, §3.2, §3.3, §3.4, §3.5,
	// §8.1): one edge-removal result per direct root, each carrying L_X
	// beside the R_X and the retained split step 6 produced, §3.3's two
	// root-survival facts, and §3.5's affected/fully-removed module
	// accounting (model.ImpactResult.Modules and its two derived views).
	//
	// Unexported for the same reason attribution is: §8 gives none of these
	// quantities an emission rule, and the CLI (step 10) is its first
	// consumer.
	impact []model.ImpactResult

	// identity is §3.4's target-level identity and ADR-0004 rule 3's guard on
	// it, computed alongside impact. It is a per-target fact rather than a
	// per-root one, so it is stored beside the slice rather than in it.
	identity model.TargetIdentity

	// reported is the reporting view of §10.2 and §10.3: every count and set
	// the screens show, aggregated by package path and, under --tests=only,
	// projected. Computed after analysis and read by nothing in it.
	reported Reported

	// runtime is P_runtime (§10.1) by underlying package path, taken from a
	// second, --tests=exclude load. Set under --tests=only and nil otherwise.
	runtime map[string]bool

	// listed are the records of every listing this collection took, as §9.4's
	// check of every listed package compares them (outsideListed).
	listed []listedPackage

	// matchedBy is per-pattern provenance, retained internally and NOT
	// emitted (§8). Unexported is already invisible to encoding/json, so no
	// tag is needed; `graph` above carries a redundant `json:"-"` and should
	// not be copied.
	matchedBy map[model.PackageID][]string

	// invoked is the target as the user typed it and where, which the commands
	// the tool prints are rendered from (CommandTarget). Target re-bases a
	// filesystem pattern to the analysis root and identifies the analysis
	// (§8.4, DEFECTS.md D1). Two facts, not one stored twice (§16 principle
	// 24): what the user invoked, and what identifies the analysis. Unexported
	// for matchedBy's reason: needed inside the process, not part of the
	// document.
	invoked invocation

	// unapplied are the inherited GOFLAGS entries this analysis did not apply
	// (§2.2.1, ADR-0014). Unexported for invoked's reason: the command warns
	// of them on standard error, and no document or screen carries them.
	unapplied buildctx.Unapplied
}

// UnappliedGoflags are the inherited GOFLAGS entries DepMag dropped or
// overrode in this analysis, for the warning §2.2.1 requires of a run that
// exits 0.
func (r *Result) UnappliedGoflags() buildctx.Unapplied { return r.unapplied }

// Graph exposes the adjacency of the collected packages, and F0 once
// classification has produced it (§2.4).
func (r *Result) Graph() model.Graph { return r.graph }

// FirstPartyClosure exposes F0 (§2.4): the packages reachable from the
// target's matched packages by following first-party -> first-party import
// edges only. Computed at collection step 5 (§13.1), so it is populated on
// every Result Collect returns successfully - and never empty: Collect
// checks that at runtime and returns an error if it is not (see the check
// beside the call to reach.FirstPartyClosure below) rather than only
// trusting the several separate invariants that make it true by
// construction.
func (r *Result) FirstPartyClosure() map[model.PackageID]bool { return r.graph.FirstPartyClosure }

// DirectRoots exposes step 7's result (§13.1, §2.5, §2.6): the target's
// direct roots, each carrying its entry edges explicitly (§2.6 forbids
// recomputing them). Populated on every Result Collect returns successfully,
// immediately after FirstPartyClosure - unlike F0, an empty result here is
// legal: a target with no external dependencies at all has zero direct
// roots, which the fixture matrix's "no external deps" row expects.
func (r *Result) DirectRoots() []model.DirectRoot { return r.directRoots }

// Attribution exposes step 6's result (§13.1, §3.4, §4.8): owner sets,
// attribution completeness, and the retained-by-root / retained-via-local
// split. Populated on every Result Collect returns successfully, immediately
// after DirectRoots.
//
// Like DirectRoots, an empty Roots slice here is legal, and it says nothing
// on its own about Complete. A target with no external dependencies has no
// roots and no external surface, so attribution is complete vacuously
// (testdata/localthrough). A target whose only route to external code leaves
// F0 through an unresolved `local` module ALSO has no roots, and attribution
// is then incomplete with every external package ownerless
// (testdata/ownerless). Zero roots is the same observation in both; Complete
// is what tells them apart.
func (r *Result) Attribution() model.Attribution { return r.attribution }

// Impact exposes step 8's and step 9's result (§13.1, §3.2, §3.3, §3.4, §3.5,
// §8.1): for every direct root, what cutting that root's entry edges - and
// only those edges - costs the target, at package level (step 8) and at
// module level (step 9, ImpactResult.Modules). In Root order, the same order
// Attribution().Roots is in.
//
// Populated on every Result Collect returns successfully, immediately after
// Attribution, and every element has passed §3.4's partition assertion and
// §8.1's count identity: Collect fails rather than returning a row that does
// not balance.
//
// Empty exactly when there are no direct roots, which §13.1 step 8 has nothing
// to say about on its own - see Attribution's comment for why zero roots is
// two different situations.
func (r *Result) Impact() []model.ImpactResult { return r.impact }

// TargetIdentity exposes §3.4's target-level identity and ADR-0004 rule 3's
// guard (§4.8's Rules), computed with Impact.
//
// Checked is false on a target where the guard refused, and that is a
// reportable state rather than an error: the two clauses are separate fields
// so a report can state which one refused. Where Checked is true the identity
// was asserted at runtime and holds.
func (r *Result) TargetIdentity() model.TargetIdentity { return r.identity }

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

// ErrVendorMember is §9.4's refusal for a layout (ADR-0012, D4), one of the
// grounds on which DepMag refuses a target (§2.1): a `...` pattern into a
// workspace member's vendor directory, in vendor mode, where that directory
// holds another workspace member's root. It names every refused pattern, as typed, and says why; it
// never says that a refused pattern matches no package, which would be false
// for a pattern that matched packages.
var ErrVendorMember = errors.New("target is refused: it lies in a workspace member's vendor directory " +
	"that holds another workspace member's root, where its path below the vendor directory need not " +
	"name its packages as the Go command does")

// Collect resolves the context and builds the graph.
func Collect(opt Options) (*Result, error) { return collect(opt, false) }

// collect is Collect. second is true for the collection without tests that
// --tests=only takes beside its own (runtimeSurface): that one leaves §9.4's
// check of every listed package to the collection that asked for it, which
// makes it once, over the records of both listings.
func collect(opt Options, second bool) (*Result, error) {
	if len(opt.Patterns) == 0 {
		return nil, fmt.Errorf("no target given")
	}

	// Stage 1 of the anchor property (§2.1), pre-invocation. An optimisation:
	// it refuses the spellings anyone actually types without paying for a
	// resolution, and is permitted to be incomplete. Stage 2 below is the
	// guarantee.
	if err := rejectPatterns(opt.Patterns); err != nil {
		return nil, err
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

	// The result records GOFIPS140 as the Go command reports it, and it always
	// reports a value where it knows the setting, `off` included. Recording
	// `off` for a Go command that does not would state a fact nobody read (§9).
	if env.GOFIPS140 == "" {
		return nil, fmt.Errorf("go env -json reports no GOFIPS140, a setting that selects files and that every " +
			"result records, so there is no result; analyse with a Go toolchain that reports it")
	}

	observed := buildctx.Observed{
		GOOS: env.GOOS, GOARCH: env.GOARCH, CGOEnabled: env.CGOEnabled,
		ExplicitGOOS:       os.Getenv("GOOS"),
		ExplicitGOARCH:     os.Getenv("GOARCH"),
		ExplicitCGOEnabled: os.Getenv("CGO_ENABLED"),
		GOWORK:             env.GOWORK, GOFLAGS: env.GOFLAGS,
		EffectiveToolchain: env.GOVERSION,
		GOFIPS140:          env.GOFIPS140,
		Root:               root,
		Dir:                opt.Dir,
		// The Go command's cgo selection for a target the flags change to,
		// asked of the same Runner with only GOOS and GOARCH added, so the
		// CGO_ENABLED, GOENV, CC and PATH it sees are the ones inherited
		// (PENDING-DECISIONS.md O14, DEFECTS.md D59).
		CGOFor: func(goos, goarch string) (string, error) {
			e, err := runner.With("GOOS="+goos, "GOARCH="+goarch).Env()
			if err != nil {
				return "", describe(err, opt.AllowDownload)
			}
			return e.CGOEnabled, nil
		},
	}
	workspace := env.GOWORK != "" && env.GOWORK != "off"
	observed.VendorPresent, err = vendorMode(root, workspace, func() (string, error) {
		d, err := declaredDirectives(runner, env, observed, opt.Dir)
		return d.Go, err
	})
	if err != nil {
		return nil, describe(err, opt.AllowDownload)
	}

	ctx, err := buildctx.Resolve(opt.Flags, observed)
	if err != nil {
		return nil, err
	}

	// The module and the workspace were found above without the overlay,
	// which `go env` ignores; an overlay that would change them is refused
	// before it can (DEFECTS.md D46).
	_, overlay := buildctx.Files(observed)
	if overlay != "" {
		if err := overlayMovesDiscovery(overlay, opt.Dir, env.GOMOD, env.GOWORK); err != nil {
			return nil, err
		}
	}

	// Impose the resolved context on the collection, so what was recorded and
	// what was measured cannot drift apart.
	goflags, err := ctx.GoFlags(observed)
	if err != nil {
		return nil, err
	}
	unapplied, err := buildctx.UnappliedEntries(observed)
	if err != nil {
		return nil, err
	}
	// After D46's guard and before D44's, by the owner's order of 2026-12-20:
	// vendor mode was detected above from vendor/ on disk.
	if err := overlayTouchesVendor(overlay, opt.Dir, root); err != nil {
		return nil, err
	}
	// After D46's guard, so an entry both refuse is reported as moving
	// discovery, and before any package is loaded (DEFECTS.md D44).
	if err := overlayReplacesModfile(overlay, opt.Dir, goflags); err != nil {
		return nil, err
	}
	listRunner := runner.With(ctx.Environ()...)
	listRunner = listRunner.With("GOFLAGS=" + strings.Join(goflags, " "))
	// The tags go on each `go list`'s command line, one argument, not into
	// GOFLAGS: a tag typed on DepMag's command line can hold a GOFLAGS
	// separator, and rendered into the string it ended the entry and began
	// another, an -overlay never recorded or a -mod=mod that wrote go.mod
	// (DEFECTS.md D57). The directive reads take neither (DEFECTS.md D16).
	listRunner.ListFlags = ctx.ListArgs()
	// In workspace mode the Go command adds a missing checksum to the
	// workspace's checksum file under -mod=readonly (DEFECTS.md D53). Every
	// `go list` below, the members' and both loads of --tests=only included,
	// runs with a regular file replaced by itself or an absent one deleted, and
	// the Go command refuses before writing it; other entries are refused.
	if env.GOWORK != "" && env.GOWORK != "off" {
		if ctx.Overlay != nil {
			// The command-line -overlay would replace this one unrecorded.
			return nil, fmt.Errorf("internal invariant violated (not a user error): " +
				"an -overlay in GOFLAGS reached a workspace analysis, which Resolve refuses")
		}
		sumOverlay, remove, err := protectWorkspaceSum(env)
		if err != nil {
			return nil, err
		}
		defer remove()
		listRunner.SumOverlay, listRunner.SumFile = sumOverlay, env.GOWORK+".sum"
	}
	directives, err := declaredDirectives(listRunner, env, observed, opt.Dir)
	if err != nil {
		return nil, describe(err, opt.AllowDownload)
	}
	ctx.DeclaredGo, ctx.DeclaredToolchain = directives.Go, directives.Toolchain
	// After Resolve, under the resolved context: read first, under the
	// inherited GOFLAGS, the Go command refused a §2.2.1 conflict before
	// Resolve could name both sources.
	var memberFolders []memberFolder
	if ctx.Workspace, memberFolders, err = workspaceMembers(listRunner, env.GOWORK, opt.AllowDownload); err != nil {
		return nil, err
	}
	var memberRoots []string
	for _, m := range memberFolders {
		memberRoots = append(memberRoots, m.dir)
	}

	// Every mode computes on a real graph (§10.2): `exclude` on G_runtime,
	// `include` and `only` on G_test. `only` differs from `include` only in
	// what is REPORTED, never in what is analysed.
	list := listRunner.ListDeps
	if ctx.Tests != "exclude" {
		list = listRunner.ListDepsTest
	}
	raw, err := list(opt.Patterns...)
	// A load listing two different records under one ID has no result
	// (DEFECTS.md D60). Its records still establish the target's own
	// findings, every one of which is reported first, in the order below,
	// and the conflict after it; with none, the conflict alone. Nothing is
	// built from them.
	var conflict *gotool.ConflictError
	if errors.As(err, &conflict) {
		raw, err = conflict.Packages, nil
	}
	if err != nil {
		var ge *gotool.Error
		if errors.As(err, &ge) && ge.NoMatch() {
			// Name the patterns that failed, not the whole target (§4.3.1).
			// A literal directory pattern makes `go list` exit non-zero for
			// the WHOLE invocation, so the records that would identify the
			// culprit do not exist - and naming a pattern that resolved is
			// exactly what the spec forbids. Ask the toolchain per pattern
			// instead of guessing: this runs only on an already-fatal path,
			// and the whole load's stderr cannot say which typed pattern
			// matched nothing.
			//
			// NoMatch only says that some pattern may match nothing. The
			// patterns their own loads establish are named (§4.3.1). The
			// whole load's failure is then reported as the Go command gave
			// it, through describe, once, when some other pattern's load
			// failed without establishing anything, and alone when none is
			// established; any conflict the patterns' loads established
			// comes last. Where every failed pattern is established, the
			// zero-match is reported alone. The owner's instructions of
			// 2026-11-08 for D62: the failure stays visible, as §9.2 needs
			// where it names missing source, whatever classification of
			// the failed pattern remains open.
			bad, conflict, failed := probeUnresolved(list, opt.Patterns)
			switch {
			case len(bad) > 0 && failed:
				return nil, withConflict(errors.Join(
					fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(bad, " ")),
					describe(err, opt.AllowDownload)), conflict)
			case len(bad) > 0:
				return nil, withConflict(fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(bad, " ")), conflict)
			}
			return nil, withConflict(describe(err, opt.AllowDownload), conflict)
		}
		return nil, describe(err, opt.AllowDownload)
	}
	// Order within acquisition (§9.1.1): stage 2, the per-pattern zero-match
	// check, §9.4's vendor refusal (ADR-0012, D4), the matched packages and
	// the modules owning them, §9.4's cache stop (ADR-0013), then discovery -
	// which needs Module.Dir, and canonicalization removes it. No second
	// collection is required.

	// Stage 2 (§2.1) runs FIRST, and the order is not cosmetic: for a
	// spelling like `all\` both it and the zero-match check fire, and
	// whichever runs first supplies the diagnostic. Stage 2 yields "reserved
	// name", which is true; the zero-match check yields "unresolved pattern",
	// which is false - the pattern matched packages. On rejection the records
	// are discarded here and nothing is handed to the matched set.
	if err := rejectMatchValues(raw); err != nil {
		return nil, withConflict(err, conflict)
	}

	if len(raw) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(opt.Patterns, " "))
	}
	// Every pattern must resolve (§4.3.1), per pattern and not per
	// invocation: a pattern that contributed nothing while still being
	// printed as part of the target is an error.
	provenance := matchedProvenance(raw)
	if missing := unresolvedPatterns(opt.Patterns, provenance); len(missing) > 0 {
		return nil, withConflict(fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(missing, " ")), conflict)
	}
	// §9.4's vendor refusal (ADR-0012, D4) runs here, once every pattern has
	// passed the zero-match check and before configuration discovery
	// (§9.1.1), so it adds no diagnostic to an invocation an earlier step
	// refuses, and a configuration's failure does not hide it.
	vs := newVendorScope(ctx.Mode == buildctx.ModeVendor && ctx.InWorkspace(), memberRoots)
	if bad := vendorRefusals(root, newInvocation(opt.Dir, nil).dir, opt.Patterns, vs); len(bad) > 0 {
		return nil, withConflict(fmt.Errorf("%w: %s", ErrVendorMember, strings.Join(bad, " ")), conflict)
	}

	matchedPkgs := matchedPackages(raw)
	if len(matchedPkgs) == 0 {
		return nil, withConflict(fmt.Errorf("%w: %s", ErrNoMatch, strings.Join(opt.Patterns, " ")), conflict)
	}
	// A target whose matched packages ALL own no module (§4.3.1). The
	// diagnostic states that anchor and names the packages, rather than
	// reporting that the pattern matched nothing - which would be factually
	// false for a pattern that matched one.
	if names, all := ownsNoModule(matchedPkgs, raw); all {
		return nil, withConflict(fmt.Errorf("%w: %s", ErrNoModule, strings.Join(names, " ")), conflict)
	}
	// §9.4's cache stop (ADR-0013) is checked here, after this listing and on
	// what it reported: once the target is known to have matched a package
	// that belongs to a module, and before configuration discovery, so that a
	// configuration file inside a cached dependency is never the reason given
	// for a run the stop ends. The module cache is the one `go env` reported
	// above; no Go command is added. It is one of the target's own findings:
	// its whole message comes first and a conflict after it.
	invokedIn := newInvocation(opt.Dir, nil).dir
	if err := cacheStop(invokedIn, filepath.Join(root, "vendor"), ctx.Mode == buildctx.ModeVendor,
		env.GOMODCACHE, opt.Patterns, raw); err != nil {
		return nil, withConflict(err, conflict)
	}
	if conflict != nil {
		return nil, conflict
	}

	matched := matchedModules(matchedPkgs, raw)

	cfg, err := ownership.Discover(ownership.Options{
		AnalysisRoot:    root,
		WorkspaceActive: ctx.InWorkspace(),
		MatchedModules:  matched,
		Explicit:        opt.Config,
		WorkingDir:      invokedIn,
	})
	if err != nil {
		return nil, err
	}

	// Each pattern outside the analysis root is labelled here, in typed order,
	// after discovery and before graph-dependent validation (§9.1.1); a
	// pattern that matched a package placed in a module its import path is
	// not within stops the run (§9.4).
	nm := naming{members: memberFolders}
	if env.GOROOT != "" {
		nm.gorootSrc = filepath.Join(env.GOROOT, "src")
	}
	if len(nm.members) == 0 {
		nm.members = mainModuleFolders(raw)
	}
	target, locations, err := renderTarget(root, invokedIn, opt.Patterns, raw, vs, nm)
	if err != nil {
		return nil, err
	}
	// The tool tags (§2.2.1), once the load has succeeded and the last check of
	// its target has passed (§9), asked of the load's own Runner, so in its
	// folder, environment and -tags and under its checksum overlay. The second
	// load of --tests=only asks again, and runtimeSurface compares the two.
	if ctx.ToolTags, err = listRunner.ToolTags(); err != nil {
		return nil, fmt.Errorf("the tool tags every result records could not be read, so there is no result: %w",
			describe(err, opt.AllowDownload))
	}
	res := &Result{
		Target: target, TargetLocations: locations, invoked: newInvocation(opt.Dir, opt.Patterns),
		Context: ctx, Config: cfg, MatchedPackages: matchedPkgs, matchedBy: provenance,
		unapplied: unapplied,
	}
	if err := build(res, raw, root); err != nil {
		return nil, err
	}
	res.listed = listedPackages(raw)

	// Graph-dependent validation runs here: after discovery, against the
	// target-scoped graph, and before any module is classified (§9.1.1). A
	// fatal finding returns no result at all, because a surface computed under
	// a configuration already judged unusable would be worse than none.
	var rules []model.OwnershipRule
	if cfg != nil {
		rules = cfg.DeclaredRules
	}
	owned := map[model.ModuleID]bool{}
	for _, m := range matched {
		owned[m.Path] = true
	}
	class, err := ownership.Classify(ownership.Input{
		Modules:   res.Modules,
		Packages:  res.Packages,
		Matched:   owned,
		Workspace: ctx.InWorkspace(),
		Rules:     rules,
	})
	if err != nil {
		return nil, err
	}
	res.Modules = class.Modules
	res.Classification = class
	res.Findings = class.Findings

	// Step 5 (§13.1): F0 is computed here - immediately after classification
	// (step 4a) decides every module's final Ownership, and before anything
	// (steps 6+) derives roots from it. It cannot run any earlier: an
	// assertion can move a module INTO first-party (promoting a local or a
	// versioned module - §4.3's private-proxy case), and F0 seeded from a
	// module's mere default would be wrong whenever a rule promoted it.
	// (Nothing moves a module OUT of first-party once it defaulted there: only
	// a target-owning module defaults to first-party, and asserting one
	// external is rejected outright, exit 2 - ownership.FindingTargetOwningExternal.)
	//
	// Computed once and reused below for step 7 (packageModules and
	// moduleOwnership are both pure functions of res.Packages/res.Modules,
	// which classification has already finalised by this point) rather than
	// rebuilt a second time three statements later.
	moduleOf := packageModules(res.Packages)
	ownershipOf := moduleOwnership(res.Modules) // named to avoid shadowing the ownership package
	res.graph.FirstPartyClosure = reach.FirstPartyClosure(reach.Input{
		Edges:     res.graph.Edges,
		ModuleOf:  moduleOf,
		Ownership: ownershipOf,
		Seeds:     res.MatchedPackages,
	})

	// GUARD, labelled per DEFECTS.md D6's convention: this branch cannot fail
	// against any fixture in this project today, because the three
	// invariants named below all hold. It exists to catch a FUTURE change
	// that relaxes one of them without revisiting this line - see the reach
	// package's own TestFirstPartyClosureUnclassifiedModuleIsNotAdmitted for
	// the analogous guard one layer down, on the admission rule itself.
	//
	// F0 is never empty in a successful result. §8 says nothing about F0's
	// emptiness directly - the derivation is §4.3.1's rule that a target
	// whose matched packages ALL own no module is rejected (ownsNoModule,
	// above), together with §4.3's target-first default order and
	// classify.go's FindingTargetOwningExternal, which between them
	// guarantee that at least one matched module both defaults to
	// first-party and cannot be asserted out of it. That is true BY
	// CONSTRUCTION here, but only because those three invariants hold, each
	// enforced far from this line. If any one of them is relaxed in the
	// future without this line being revisited, F0 would empty out SILENTLY
	// - a wrong answer to every one of steps 6-9 that looks like a
	// merely-small one. Checked loudly here rather than trusted quietly,
	// exactly as §3.4 requires for REACH = LOST + SHARED.
	//
	// Returned as an error, not a panic: Collect already returns (*Result,
	// error), and cmd/depmag prints any error it returns as a diagnostic and
	// exits 2 (§6.1) - the same idiom ErrNoMatch, ErrNoModule and
	// ErrReservedTarget already use. Nothing in cmd/depmag recovers a panic,
	// so one here would end the run in the Go runtime's goroutine trace, which
	// describes the program's stack and not the analysis that failed.
	//
	// No sentinel: unlike those three, this condition is not reachable from
	// any user input as far as the invariants above hold - it would mean that
	// one of them, enforced in this package or internal/ownership, had
	// stopped holding - so no caller has a reason to branch on it with
	// errors.Is, only to see a diagnostic that says plainly what kind of
	// failure this is.
	if len(res.graph.FirstPartyClosure) == 0 {
		return nil, fmt.Errorf(
			"internal invariant violated (not a user error): F0 is empty for target %s; "+
				"a module owning a matched package failed to default to first-party, "+
				"which ownsNoModule, the default-basis order and "+
				"FindingTargetOwningExternal are all supposed to make impossible "+
				"in a successful result",
			strings.Join(opt.Patterns, " "))
	}

	// Step 7 (§13.1): direct roots and their entry edges, derived from F0
	// alone (§2.5, §2.6). Placed here, right after F0's guard rather than
	// after steps 6/8 in the §13.1 order, because it does not need them:
	// entry edges are a closed formula over F0 and module(p). DEFECTS.md D7
	// records that step 7 "was never blocked" by the re-entry ambiguity that
	// blocked steps 6 and 8; ADR-0004 and MILESTONE-0004 follow-up 10 are the
	// sources for the ordering defect itself - §13.1 lists step 6 (owner
	// sets, defined ON entry edges) before step 7, which follow-up 10 already
	// flagged as a defect in the SPEC'S order, not a real dependency.
	res.directRoots = reach.DirectRoots(reach.RootsInput{
		F0:        res.graph.FirstPartyClosure,
		Edges:     res.graph.Edges,
		ModuleOf:  moduleOf,
		Ownership: ownershipOf,
	})

	// Step 6 (§13.1): owner sets, attribution completeness, and the
	// retained-by-root / retained-via-local split (§3.4, §4.8, ADR-0004).
	// Placed after step 7 in code although §13.1 numbers it before, because
	// R_X's walk starts at the heads of the entry edges step 7 derives -
	// MILESTONE-0004 follow-up 10 and ADR-0004's implementation notes record
	// that ordering defect in the spec's list, and note that "whoever takes
	// step 6 hits it first". Seeded with the target's matched packages, which
	// is T, §3.2's target roots (ADR-0004 rule 4) - the same value F0 was
	// seeded with, and not F0 itself, which is a proper subset of it whenever
	// a matched package owns no module.
	res.attribution = reach.OwnerSets(reach.OwnerSetsInput{
		F0:        res.graph.FirstPartyClosure,
		Edges:     res.graph.Edges,
		ModuleOf:  moduleOf,
		Ownership: ownershipOf,
		Roots:     res.directRoots,
		Seeds:     res.MatchedPackages,
	})

	// GUARD, labelled per DEFECTS.md D6's convention, and for the same reason
	// as the F0 guard above: this branch cannot fire against any fixture in
	// this project today, and it is checked loudly rather than trusted
	// quietly. A direct root exists only because at least one entry edge
	// enters it (§2.6), that edge's head is external by the same definition,
	// and R_X's walk starts at exactly those heads - so R_X contains at least
	// that head and is never empty. An empty one would mean the walk stopped
	// at its own starting point, which is the shape a mis-stated stop
	// condition takes (stopping at every external package, or at every
	// package outside F0 rather than expanding it): a REACH of zero for a
	// root the target demonstrably imports, silently, on every row.
	for _, ra := range res.attribution.Roots {
		if len(ra.ReachablePackages) == 0 {
			return nil, fmt.Errorf(
				"internal invariant violated (not a user error): owner set R_X is empty "+
					"for direct root %s under target %s; a root has at least one entry "+
					"edge and that edge's head is external by §2.6, so R_X contains it",
				ra.Module, strings.Join(opt.Patterns, " "))
		}
	}

	// Step 8 (§13.1): edge-removal impact, the R_X = L_X ∪ S_X partition with
	// its runtime assertion, and §3.4's target-level identity under ADR-0004
	// rule 3's guard. Built FROM step 6's attribution - §8.1's "One source of
	// truth per fact. Views are derived, never stored in parallel" - and from
	// step 7's stored entry edges, which are what the counterfactual cuts.
	//
	// Both checks run inside reach.Impact, not here: each root's result through
	// ImpactResult.Assert, and the target-level identity, through Holds, only
	// where that guard admits it. Step 14 makes both on the reported sets too.
	// Both surface as a returned error for the reason the two guards above do
	// - cmd/depmag prints a returned error as a diagnostic and exits 2, where
	// a panic would end the run in a goroutine trace.
	//
	// Unlike those two guards this is not a D6-style unreachable check. §3.4
	// states it as a live requirement on every row, and the fixture matrix's
	// §11.1 row exists precisely because an implementation that deleted module
	// nodes instead of cutting entry edges would trip it.
	//
	// Step 9 (§13.1: affected vs fully-removed module accounting, §3.5) is
	// immediately after step 8 in §13.1's order, and is folded into this same
	// call rather than being a separate step here: reach.Impact fills each
	// ImpactResult.Modules per root, since it is a pure function of the
	// before/after package sets and R_X this call already computes, and needs
	// nothing collect.go decides independently of step 8's own inputs.
	res.impact, res.identity, err = reach.Impact(reach.ImpactInput{
		Edges:       res.graph.Edges,
		ModuleOf:    moduleOf,
		Ownership:   ownershipOf,
		Roots:       res.directRoots,
		Seeds:       res.MatchedPackages,
		Attribution: res.attribution,
	})
	if err != nil {
		return nil, err
	}

	// Step 14 (§13.1): the reporting boundary. Analysis is finished above and
	// ran on distinct variant nodes (§10.2); from here on, reported counts and
	// sets merge them by package path (§10.3) and, under --tests=only, are
	// projected onto P_test_only (§10.2). MatchedPackages is left as it is:
	// §8 exempts it from both.
	if ctx.Tests == "only" {
		var listed []listedPackage
		if res.runtime, listed, err = runtimeSurface(opt, ctx); err != nil {
			return nil, err
		}
		res.listed = append(res.listed, listed...)
	}
	if res.reported, err = reportingView(res, res.runtime); err != nil {
		return nil, err
	}

	// §9.4's check of every listed package against the module the Go command
	// places it in (ADR-0013), once: after every collection the run takes and
	// every validation of the configuration succeeded, immediately before the
	// result is returned, and so before `impact` and `who` resolve their
	// subject.
	if !second {
		if err := outsideListed(res.listed); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// mainModuleFolders are the main modules among a listing's records, each with
// the folder the Go command reports for it: outside a workspace, where no
// member list is read, the one main module.
func mainModuleFolders(raw []gotool.RawPackage) []memberFolder {
	seen := map[string]bool{}
	var out []memberFolder
	for i := range raw {
		m := raw[i].Module
		if m == nil || !m.Main || m.Dir == "" || seen[m.Path] {
			continue
		}
		seen[m.Path] = true
		out = append(out, memberFolder{path: m.Path, dir: m.Dir})
	}
	return out
}

// packageModules maps every package that owns a module to it. A package
// absent from the RETURNED MAP (not from res.Packages - every package the
// result carries is a key of pkgs; it is the module lookup that is
// selectively populated) owns no module - stdlib, or the synthetic
// command-line-arguments package - and so cannot be first-party (ADR-0003
// rule 8).
func packageModules(pkgs []model.Package) map[model.PackageID]model.ModuleID {
	out := make(map[model.PackageID]model.ModuleID, len(pkgs))
	for _, p := range pkgs {
		if p.Module != "" {
			out[p.ID] = p.Module
		}
	}
	return out
}

// moduleOwnership maps every module to the class classification decided for
// it, read after classification completes.
func moduleOwnership(mods []model.Module) map[model.ModuleID]model.OwnershipClass {
	out := make(map[model.ModuleID]model.OwnershipClass, len(mods))
	for _, m := range mods {
		out[m.ID] = m.Ownership
	}
	return out
}

// matchedModules returns the modules owning packages MATCHED by the target.
//
// `go list -deps` returns the whole reachable closure and marks everything
// that is only a dependency `DepOnly`. Candidates for the ownership
// configuration derive from the matched set alone: taking them from the
// reachable set would make every dependency's configuration a candidate,
// including modules in a cache the user does not control (§4.6).
func matchedModules(matched []model.PackageID, raw []gotool.RawPackage) []ownership.MatchedModule {
	seed := make(map[model.PackageID]bool, len(matched))
	for _, id := range matched {
		seed[id] = true
	}
	seen := map[model.ModuleID]string{}
	for i := range raw {
		p := &raw[i]
		if !seed[model.PackageID(p.ImportPath)] || p.Module == nil {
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
func build(res *Result, raw []gotool.RawPackage, root string) error {
	under, err := underlyingPaths(raw)
	if err != nil {
		return err
	}

	pkgs := make(map[model.PackageID]*model.Package, len(raw))
	mods := map[model.ModuleID]*model.Module{}
	edges := make(map[model.PackageID][]model.PackageID, len(raw))

	for i := range raw {
		p := &raw[i]
		id := model.PackageID(p.ImportPath)
		// Path is the UNDERLYING package path (§10.3): the ID for an ordinary
		// package, and for a synthetic test variant the import path its
		// importers wrote, from their ImportMap. Never read off the bracketed
		// ID, which §10.3 forbids parsing.
		path := p.ImportPath
		if p.ForTest != "" {
			u, ok := under[p.ImportPath]
			if !ok {
				return fmt.Errorf("internal invariant violated (not a user error): test variant "+
					"%s is named by no importer's ImportMap, so its underlying package path is "+
					"unknown, and §10.3 forbids reading it off the bracketed ID", p.ImportPath)
			}
			path = u
		}
		pkg := &model.Package{
			ID: id, Path: path, Name: p.Name,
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
		// `go list -deps -test` sets a test variant's Imports to
		// p.TestImports++p.Imports with NO deduplication: measured,
		// 'pkg [pkg.test]'.Imports repeats an import already in p.Imports
		// whenever a production file and an in-package _test.go file both
		// import it. Left alone this duplicate reaches Package.Imports,
		// graph.Edges - the authoritative package graph (§3.1) - and from
		// there every entry edge DirectRoots derives from this tail,
		// turning §2.6's E_X into a multiset. A package imports another
		// package at most once; slices.Compact on the already-sorted slice
		// is the fix, applied once here so Package.Imports, graph.Edges and
		// every downstream consumer agree.
		out = slices.Compact(out)
		pkgs[id].Imports = out
		if len(out) > 0 {
			edges[id] = out
		}
	}

	ids := make([]model.PackageID, 0, len(pkgs))
	for id := range pkgs {
		ids = append(ids, id)
	}
	model.SortIDs(ids)
	// Result.Counts is not computed here: it is a reported count, and §10.2
	// merges variants "at the reporting boundary and nowhere earlier", so
	// reportingView fills it.
	for _, id := range ids {
		res.Packages = append(res.Packages, *pkgs[id])
	}

	mids := make([]model.ModuleID, 0, len(mods))
	for id := range mods {
		mids = append(mids, id)
	}
	model.SortIDs(mids)
	for _, id := range mids {
		res.Modules = append(res.Modules, *mods[id])
	}
	res.graph = model.Graph{Edges: edges}

	// Keyed by ID, not Path: a load error belongs to one node, and two
	// variants of a package can fail differently.
	for _, p := range res.Packages {
		for _, e := range p.Errors {
			res.Diagnostics = append(res.Diagnostics, string(p.ID)+": "+e)
		}
	}
	sort.Strings(res.Diagnostics)
	return nil
}

// underlyingPaths maps every synthetic test variant's ID to the import path of
// the package it is a rebuilt copy of (§10.3), read from the ImportMap of the
// packages that import it.
//
// Every variant has an importer in the load - the test main `p.test` at least,
// since a variant exists only because a test binary depends on it - and that
// importer's ImportMap names the source import path the variant resolved from.
// Measured on testdata/testseeds (./a) and testdata/testmodes (./...): every
// variant is named, and by exactly one path. Two importers naming one variant
// by different paths would leave the aggregation key ambiguous, so it is an
// error rather than a choice.
func underlyingPaths(raw []gotool.RawPackage) (map[string]string, error) {
	variant := map[string]bool{}
	for i := range raw {
		if raw[i].ForTest != "" {
			variant[raw[i].ImportPath] = true
		}
	}
	out := map[string]string{}
	for i := range raw {
		for src, id := range raw[i].ImportMap {
			if !variant[id] {
				continue
			}
			if prev, ok := out[id]; ok && prev != src {
				return nil, fmt.Errorf("internal invariant violated (not a user error): test "+
					"variant %s is imported as both %s and %s, so its underlying package path "+
					"is not unique", id, prev, src)
			}
			out[id] = src
		}
	}
	return out, nil
}

func canonicalModule(m *gotool.RawModule, root string) *model.Module {
	out := &model.Module{
		ID: model.ModuleID(m.Path), Path: m.Path,
		Version: m.Version, Main: m.Main, GoVersion: m.GoVersion,
	}
	if m.Replace != nil {
		r := &model.Replacement{Path: m.Replace.Path, Version: m.Replace.Version}
		// Only a replacement by directory has a directory worth recording. A
		// `replace old v1 => new v2` also reports a Dir - the module cache
		// entry it resolved to - and that path says nothing about the project:
		// it is machine-local, and reading it as a local replacement would
		// take an ordinary versioned dependency out of the external surface.
		if m.Replace.Version == "" && m.Replace.Dir != "" {
			if rel, err := filepath.Rel(root, m.Replace.Dir); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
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

// vendorMode reports whether the Go command, given no -mod, selects vendor
// mode for this build context, the detection §9.3 follows (DEFECTS.md D16).
//
// A workspace can be vendored too, since `go work vendor`. Reporting false for
// every workspace analysed a vendored workspace with -mod=readonly, and the Go
// command then tried to resolve modules that were already on disk: offline it
// failed with "module lookup disabled by GOPROXY=off", which DepMag turned
// into advice to re-run with --allow-download - for a repository that vendored
// its dependencies precisely so it would not need the network.
//
// No Go command reports that selection except through the failure of a
// command vendor mode refuses, so this mirrors the rule rather than asking:
// setDefaultBuildMod and modulesTextIsForWorkspace in cmd/go/internal/modload,
// the same in Go 1.26.3, 1.26.8 and 1.27.1. A change to that rule in a later
// Go makes this disagree with it again. Vendor mode is selected when the
// analysis root holds a vendor directory, the go version declared by go.work
// in a workspace and by the main module's go.mod otherwise is at least 1.14,
// and modules.txt is marked as a workspace's exactly when a workspace is in
// use. A missing modules.txt is not a workspace's, so a vendor directory
// without one selects vendor mode outside a workspace. goVersion reads the
// declared version, the same file and reading declaredDirectives records,
// and runs only when a vendor directory is there.
func vendorMode(root string, workspace bool, goVersion func() (string, error)) (bool, error) {
	dir := filepath.Join(root, "vendor")
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return false, nil
	}
	v, err := goVersion()
	if err != nil {
		return false, err
	}
	if v == "" || version.Compare("go"+v, "go1.14") < 0 {
		return false, nil
	}
	marked, err := vendorIsForWorkspace(dir)
	if err != nil {
		return false, err
	}
	return marked == workspace, nil
}

// vendorIsForWorkspace reports whether modules.txt in dir carries the
// `workspace` annotation `go work vendor` writes on its first line, read as
// the Go command reads it: a first line beginning "## " whose
// semicolon-separated entries include "workspace". A modules.txt that cannot
// be read for another reason than its absence is an error, as it is to the
// Go command.
func vendorIsForWorkspace(dir string) (bool, error) {
	f, err := os.Open(filepath.Join(dir, "modules.txt"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	var buf [512]byte
	n := 0
	if err == nil {
		defer f.Close()
		if n, err = f.Read(buf[:]); err == io.EOF {
			err = nil
		}
	}
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return false, fmt.Errorf("vendor/modules.txt could not be read to detect vendor mode: %v", err)
	}
	line, _, _ := strings.Cut(string(buf[:n]), "\n")
	if annotations, ok := strings.CutPrefix(line, "## "); ok {
		for entry := range strings.SplitSeq(annotations, ";") {
			if strings.TrimSpace(entry) == "workspace" {
				return true, nil
			}
		}
	}
	return false, nil
}

// withConflict reports a target's finding and, after it, the conflict its load
// also held (DEFECTS.md D60), each on its own line.
func withConflict(err error, conflict *gotool.ConflictError) error {
	if conflict == nil {
		return err
	}
	return errors.Join(err, conflict)
}

// describe turns a Go command failure into a diagnostic that says what is
// actually wrong, rather than echoing the toolchain and leaving the user to
// guess whether the network was the problem.
func describe(err error, allowDownload bool) error {
	var ge *gotool.Error
	if errors.As(err, &ge) && ge.SumUpdateRefused() {
		return fmt.Errorf("%w: the Go command needs to add checksums to %s, the workspace's "+
			"checksum file, and analysis never modifies the repository, so it was stopped "+
			"before writing and there is no result; add the missing checksums outside DepMag "+
			"and run again (--allow-download fetches modules, and does not permit this write)",
			ErrWorkspaceSumUpdate, filepath.Base(ge.SumFile))
	}
	if errors.As(err, &ge) && ge.OfflineHint() && !allowDownload {
		return fmt.Errorf("%w\n\nthe default path performs no network access: "+
			"the module cache or toolchain this project needs is not present locally.\n"+
			"re-run with --allow-download to fetch it", err)
	}
	return err
}

// workspaceMembers reads the members' module paths, part of workspace mode's
// identity (§2.2), from the Go command and never from go.work's directories
// (§4.3.1), in module-path order (§8.4). A go.work in effect that uses no
// module is refused: its empty list would read as no workspace
// (buildctx.Context.InWorkspace). Empty, not nil, outside a workspace:
// TestEmptyClassificationListsAreEmitted refuses a null.
//
// folders are the members with their module roots as the Go command spells
// them, for §9.4's vendor rule (ADR-0012), which reads a pattern against each
// member's root followed by `vendor`, and for naming a `...` pattern by a
// member's folder (ADR-0013); a root is never part of a result.
func workspaceMembers(runner *gotool.Runner, gowork string, allowDownload bool) (members []string, folders []memberFolder, err error) {
	if gowork == "" || gowork == "off" {
		return []string{}, nil, nil
	}
	mods, err := runner.MainModules()
	if err != nil {
		return nil, nil, describe(err, allowDownload)
	}
	if len(mods) == 0 {
		return nil, nil, fmt.Errorf("go.work is in effect but uses no module")
	}
	for _, m := range mods {
		members = append(members, m.Path)
		if m.Dir != "" {
			folders = append(folders, memberFolder{path: m.Path, dir: m.Dir})
		}
	}
	sort.Strings(members)
	return members, folders, nil
}

// ErrWorkspaceSumUpdate reports a workspace analysis the Go command could
// complete only by writing the workspace's checksum file (DEFECTS.md D53).
var ErrWorkspaceSumUpdate = errors.New("workspace checksum update refused")

// createTemp is os.CreateTemp; a test replaces it to make it fail.
var createTemp = os.CreateTemp

// protectWorkspaceSum writes the overlay that keeps the Go command from
// updating the checksum file of the go.work in effect, which is that file's
// path with ".sum" appended, whatever the go.work is named (modload's
// SetGoSumFile). The Go command refuses before writing a checksum file that is
// part of an overlay, and reads an overlaid one from its replacement. So an
// existing regular file is replaced by itself, and the Go command reads and
// checks the bytes on disk; a file that does not exist is deleted, and the Go
// command finds none. Replacing an absent file by itself would not do: the Go
// command lists such an entry in its directory, and a //go:embed pattern there
// then fails on it (DEFECTS.md D53). Only those two are supported. Any other
// entry - a symbolic link, live or dangling, a directory, a named pipe - is
// refused before anything is loaded: an overlay entry would change how the Go
// command sees it. Only an inspection reporting the file missing selects the
// deletion; any other failure to inspect it refuses the analysis. Neither
// entry changes a source file, go.mod or go.work, so neither the graph nor
// discovery moves (DEFECTS.md D46), and nothing about it is recorded. The
// entry is inspected once, before the Go command runs; one that changes after
// that is not seen here (DEFECTS.md D53).
//
// The file goes where the Go command puts its own work directory, GOTMPDIR or
// else the system's temporary directory, which the Go command cannot run
// without. remove deletes it.
func protectWorkspaceSum(env gotool.GoEnv) (overlay string, remove func(), err error) {
	sum := env.GOWORK + ".sum"
	replacement := sum
	// Lstat, so that a symbolic link is seen as one and nothing is opened.
	info, err := os.Lstat(sum)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		replacement = ""
	case err != nil:
		var pe *fs.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return "", nil, fmt.Errorf("workspace checksum file could not be inspected: %s: %v; DepMag "+
			"protects it from the Go command's writes only when it is a regular file or does not "+
			"exist, and does not analyse a workspace without knowing which", filepath.Base(sum), err)
	case !info.Mode().IsRegular():
		return "", nil, fmt.Errorf("%w: %s is %s; DepMag protects the workspace's checksum file from "+
			"the Go command's writes only when it is a regular file or does not exist, so there is "+
			"no result", ErrWorkspaceSumUnsupported, filepath.Base(sum), entryKind(info.Mode()))
	}
	data, err := json.Marshal(map[string]map[string]string{"Replace": {sum: replacement}})
	if err != nil {
		return "", nil, err
	}
	f, err := createTemp(env.GOTMPDIR, "depmag-sum-*.json")
	if err != nil {
		return "", nil, protectionUnavailable(sum, err)
	}
	remove = func() { _ = os.Remove(f.Name()) }
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		remove()
		return "", nil, protectionUnavailable(sum, err)
	}
	return f.Name(), remove, nil
}

// ErrWorkspaceSumUnsupported reports a workspace whose checksum file is
// neither a regular file nor absent (DEFECTS.md D53).
var ErrWorkspaceSumUnsupported = errors.New("workspace checksum file unsupported")

// entryKind names a file type that is not a regular file, for a diagnostic.
func entryKind(mode fs.FileMode) string {
	switch {
	case mode&fs.ModeSymlink != 0:
		return "a symbolic link"
	case mode.IsDir():
		return "a directory"
	case mode&fs.ModeNamedPipe != 0:
		return "a named pipe"
	case mode&fs.ModeSocket != 0:
		return "a socket"
	case mode&fs.ModeDevice != 0:
		return "a device"
	}
	return "not a regular file"
}

// protectionUnavailable names the failure without the temporary path, which
// identifies this machine and nothing else.
func protectionUnavailable(sum string, err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("workspace checksum protection could not be prepared: %v; DepMag writes "+
		"a file to the Go command's temporary directory so that the Go command cannot write %s, "+
		"and does not analyse a workspace without it", err, filepath.Base(sum))
}

// invocation is what the user typed and the working directory it was typed
// in, which the patterns were resolved against (Options.Dir).
type invocation struct {
	patterns []string
	dir      string
}

func newInvocation(dir string, patterns []string) invocation {
	// The Go command runs in the process's directory when Dir is empty, and
	// resolves a relative Dir against it; filepath.Abs does both, so an
	// absolute pattern can be related to it.
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return invocation{patterns: append([]string(nil), patterns...), dir: dir}
}

// CommandTarget is the target a printed command carries: each typed pattern
// rendered against the working directory it was typed in, so the command
// runs where the user stands (DEFECTS.md D30).
//
// A relative pattern is already relative to that directory and is returned
// unchanged. An absolute one is rendered relative to it, never kept: a result
// shows a suggested command's target only relative to the directory it was
// typed in (§9.4; ADR-0001's rule as ADR-0011 amends it). Its spelling is anchored
// (§2.1) - `./` before a path below the directory, `.` for the directory
// itself, and a leading `..` element kept as it is for a path outside it,
// which is a literal first element and so anchored too.
//
// ok is false when a pattern cannot be written relative to the directory (on
// Windows, another volume). Then no runnable command exists, and none is
// printed rather than an absolute one.
func (r *Result) CommandTarget() (target []string, ok bool) {
	return renderAgainst(r.invoked.dir, r.invoked.patterns)
}

func renderAgainst(dir string, patterns []string) ([]string, bool) {
	out := make([]string, len(patterns))
	for i, p := range patterns {
		out[i] = p
		if !filepath.IsAbs(p) {
			continue
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return nil, false
		}
		switch s := filepath.ToSlash(rel); {
		case s == ".", s == "..", strings.HasPrefix(s, "../"):
			out[i] = s
		default:
			out[i] = "./" + s
		}
	}
	return out, true
}

// declaredDirectives reads the `go` and `toolchain` directives from the file
// the analysis root is derived from (§2.2): the go.work in effect, or the
// main module's go.mod. Read from whichever go.mod encloses the working
// directory instead, a workspace analysis recorded a member's directive, or a
// module the analysis never loaded, depending on where the caller stood.
//
// The file is named on the command line: a -modfile in effect supplies its
// own directives, since it is the file the graph used (DEFECTS.md D32), and
// `go mod edit` and `go work edit` read a file's bytes from disk, so a file
// an -overlay replaces is read from its replacement. An -overlay that
// replaces the -modfile is refused before the query under the resolved
// context (overlayReplacesModfile, DEFECTS.md D44); vendor detection, which
// runs before Resolve, still reads its replacement, and the error that read
// gives comes first, by the owner's ruling of 2026-12-20. Detection follows
// an entry for the file itself with a non-empty replacement, except a
// -modfile's replacement the Go command takes for a directory; for that, a
// deletion or an entry above the file, it reads the original. The query runs with no
// GOFLAGS of the user's: the two commands define edit flags (-go, -json,
// -print, ...) that GOFLAGS would apply, changing what they print or making
// them fail, and no entry the collection preserves acts on a read
// (DEFECTS.md D16). GOFLAGS is set blank rather than empty, which the Go
// command reads as unset, falling back to a value persisted by `go env -w`.
func declaredDirectives(runner *gotool.Runner, env gotool.GoEnv, o buildctx.Observed, dir string) (gotool.ModDirectives, error) {
	modfile, overlay := buildctx.Files(o)
	workspace := env.GOWORK != "" && env.GOWORK != "off"
	file := env.GOMOD
	switch {
	case workspace:
		file = env.GOWORK
	case modfile != "":
		file = modfile
	}
	read := buildctx.CommandPath(file, dir)
	// A replacement of the -modfile that still ends in a separator once made
	// absolute and cleaned, which is "/" alone, is a directory to the Go
	// command, which then reads the original -modfile; so is it read here
	// (DEFECTS.md D44). Only for the -modfile: a go.mod or go.work so
	// replaced is read from the replacement, as before.
	if r, isDir := overlaid(overlay, dir, file); r != "" && !(isDir && !workspace && modfile != "") {
		read = r
	}
	runner = runner.With("GOFLAGS= ")
	if workspace {
		return runner.WorkDirectives(read)
	}
	return runner.Directives(read)
}

// overlayMovesDiscovery refuses an -overlay that adds or deletes a go.mod or
// go.work (DEFECTS.md D46). The analysis root and the workspace are found
// from `go env`, which does not read an overlay, while `go list` does, so
// such an overlay would leave the record naming another module or workspace
// than the one analysed. A static check of the overlay's entries, never a run
// of the Go command, so that nothing it does can write the repository (§9.3).
//
// The entries are read as the Go command reads them (cmd/go/internal/fsys):
// a path joined to its working directory and cleaned, a replacement likewise,
// and a go.mod or go.work is a path that stats as something other than a
// directory. An entry is refused when it:
//   - names a go.mod or go.work, or the go.work in use by whatever name,
//     and adds one where none is or deletes one that is: replacing one that
//     exists by another that exists replaces its contents, which stays
//     allowed, and declaredDirectives reads the replacement (with a go.work
//     in use, Resolve refuses any -overlay first, DEFECTS.md D53);
//   - lies below a path named go.mod or go.work, or below the go.work in use,
//     which makes it a directory to the Go command and so deletes it;
//   - deletes or replaces a directory that holds, as spelled, the go.mod or
//     go.work in use, or under which another entry lies whose directory, or
//     one between it and the deleted one, holds a go.mod or go.work by
//     stat. Below a deleted directory the Go command reaches only
//     what the overlay puts back, so a module there that no entry reaches
//     loads nothing and moves nothing; it is not looked for (DEFECTS.md D46
//     records why the directory walk that looked for it was dropped).
//
// The check reads the overlay's own entries and stats paths; it does not
// try to catch every spelling of a change, and D46 lists those it misses.
//
// An overlay that cannot be read or parsed is left to the Go command, which
// refuses it.
func overlayMovesDiscovery(overlay, dir, gomod, gowork string) error {
	data, err := os.ReadFile(overlay)
	if err != nil {
		return nil
	}
	var ov struct{ Replace map[string]string }
	if json.Unmarshal(data, &ov) != nil {
		return nil
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	abs := func(p string) string {
		if p == "" {
			return ""
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(base, p)
		}
		return filepath.Clean(p)
	}
	inUse, modInUse := "", ""
	if gowork != "" && gowork != "off" {
		inUse = filepath.Clean(gowork)
	}
	if gomod != "" && gomod != os.DevNull {
		modInUse = filepath.Clean(gomod)
	}
	froms := make([]string, 0, len(ov.Replace))
	for from := range ov.Replace {
		froms = append(froms, from)
	}
	sort.Strings(froms)
	keys := make([]string, len(froms))
	for i, from := range froms {
		keys[i] = abs(from)
	}
	for _, from := range froms {
		path, to := abs(from), abs(ov.Replace[from])
		name := filepath.Base(path)
		named := name == "go.mod" || name == "go.work" || path == inUse
		var why string
		switch {
		case named && isFile(path) && !isFile(to):
			why = "deletes " + name
		case named && !isFile(path) && isFile(to):
			why = "adds " + name
		case belowModFile(path) || (inUse != "" && holds(inUse, path)):
			why = "lies below a go.mod or go.work, which it makes a directory"
		case isDir(path) && (holdsSpelled(path, inUse) || holdsSpelled(path, modInUse) ||
			reachesModFile(path, keys)):
			why = "replaces a directory holding a go.mod or go.work"
		}
		if why != "" {
			return fmt.Errorf("the -overlay named in GOFLAGS %s, at %s; DepMag finds the module "+
				"and workspace without the overlay and does not follow it there; remove that entry",
				why, from)
		}
	}
	return nil
}

// overlayTouchesVendor refuses an -overlay with an entry at or below the
// analysis root's vendor directory, by the owner's ruling of 2026-12-20 on the
// semantic review of rel2's repairs. vendorMode detects vendor mode from
// vendor/ and vendor/modules.txt on disk, while the Go command reads both
// through the overlay, so an overlay replacing modules.txt, deleting vendor/
// or creating it could have the two select different modes, and DepMag
// record and load a graph the project does not build. The rule is broad on
// purpose: an overlay of a vendored source file is refused too, which the
// owner accepted for simplicity. The guard runs after D46's and before
// D44's, and a failed detection and the D43 refusal come before it.
//
// An entry is matched as the Go command spells overlay paths (fsys.abs): the
// key joined to the Go command's working directory, filepath.Abs(dir), and
// cleaned, then compared with root/vendor by whole path elements, as spelled.
// The analysis root here is the module root as `go env GOMOD` reports it, in
// the same spelling (a workspace's overlay was refused already, D53). A
// sibling such as vendor-tools is not below vendor. Keys are taken in sorted
// order, so the entry named is the same on every run. An overlay that cannot
// be read or parsed is left to the Go command, which refuses it.
func overlayTouchesVendor(overlay, dir, root string) error {
	if overlay == "" {
		return nil
	}
	data, err := os.ReadFile(overlay)
	if err != nil {
		return nil
	}
	var ov struct{ Replace map[string]string }
	if json.Unmarshal(data, &ov) != nil {
		return nil
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	vendor := filepath.Join(root, "vendor")
	froms := make([]string, 0, len(ov.Replace))
	for from := range ov.Replace {
		froms = append(froms, from)
	}
	sort.Strings(froms)
	for _, from := range froms {
		if from == "" {
			continue
		}
		key := from
		if !filepath.IsAbs(key) {
			key = filepath.Join(base, key)
		}
		key = filepath.Clean(key)
		if key == vendor || hasFilePathPrefix(key, vendor) {
			return fmt.Errorf("the -overlay named in GOFLAGS has an entry at or below the vendor "+
				"directory of the analysis root, at %s; DepMag detects vendor mode from that directory "+
				"on disk and does not follow the overlay there; remove that entry", from)
		}
	}
	return nil
}

// overlayReplacesModfile refuses an -overlay under which the Go command reads
// something other than the -modfile in effect: the owner's rulings of
// 2026-12-20 (DEFECTS.md D44). The context records the -modfile on disk, by
// its digest, so a replacement or a deletion would leave the record naming a
// file the graph was not built from.
//
// It mirrors the Go command's lookup (stat in cmd/go/internal/fsys, go1.27.1)
// rather than guessing at it, so an entry is refused exactly where the Go
// command replaces or deletes the file, and nothing is refused where it still
// reads the original. Every key and replacement is made absolute as fsys.abs
// makes it, joined to the Go command's working directory, which the runner
// spells as filepath.Abs(dir) through PWD, and cleaned; the -modfile is the
// spelling GoFlags passed, made absolute the same way; and the keys are sorted
// by fsys.cmp, in which a separator sorts below every other byte. Then:
//   - an entry for the -modfile itself deletes it when its replacement is
//     empty, leaves the original read when its replacement still ends in a
//     separator (a directory to the Go command, "/" only once cleaned), and
//     replaces it otherwise, by itself included;
//   - otherwise an entry below the -modfile at its place in that order makes
//     it a directory to the lookup, and the original is read;
//   - otherwise an entry for a directory above it, immediately before its
//     place in that order, replaces it when that entry's replacement ends in
//     a separator and deletes it otherwise. Another entry sorting between the
//     two leaves the original read, as it does to the Go command.
//
// Keys are compared as spelled: through a symbolic link or in another letter
// case, a key is another path, to the Go command and here. Windows
// volume-relative keys are not mirrored. An empty key, and an overlay that
// cannot be read or parsed, are left to the Go command, which refuses them;
// so is an overlay the Go command finds inconsistent, which this may refuse
// first. Without a -modfile nothing is checked: an -overlay replacing go.mod
// is D46's to judge.
func overlayReplacesModfile(overlay, dir string, goflags []string) error {
	modfile := ""
	for _, f := range goflags {
		if v, ok := strings.CutPrefix(f, "-modfile="); ok {
			modfile = v
		}
	}
	if overlay == "" || modfile == "" {
		return nil
	}
	data, err := os.ReadFile(overlay)
	if err != nil {
		return nil
	}
	var ov struct{ Replace map[string]string }
	if json.Unmarshal(data, &ov) != nil {
		return nil
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	abs := func(p string) string {
		if p == "" {
			return ""
		}
		if filepath.IsAbs(p) {
			return filepath.Clean(p)
		}
		return filepath.Join(base, p)
	}
	type entry struct{ from, key, to string }
	var list []entry
	for from, to := range ov.Replace {
		if from != "" {
			list = append(list, entry{from, abs(from), abs(to)})
		}
	}
	sort.Slice(list, func(i, j int) bool { return fsysCmp(list[i].key, list[j].key) < 0 })
	target := abs(modfile)
	i := sort.Search(len(list), func(i int) bool { return fsysCmp(list[i].key, target) >= 0 })
	endsInSep := func(p string) bool { return strings.HasSuffix(p, string(filepath.Separator)) }
	var hit entry
	var deleted bool
	switch {
	case i < len(list) && list[i].key == target:
		hit = list[i]
		if hit.to != "" && endsInSep(hit.to) {
			return nil
		}
		deleted = hit.to == ""
	case i < len(list) && hasFilePathPrefix(list[i].key, target):
		return nil
	case i > 0 && hasFilePathPrefix(target, list[i-1].key):
		// Replaced by a directory the Go command reads below; else deleted.
		hit = list[i-1]
		deleted = !endsInSep(hit.to)
	default:
		return nil
	}
	verb := "replaces"
	if deleted {
		verb = "deletes"
	}
	return fmt.Errorf("the -overlay named in GOFLAGS %s the -modfile named in GOFLAGS, %s, at %s; "+
		"DepMag records the -modfile on disk, not what the Go command would read in its place; "+
		"remove that entry", verb, modfile, hit.from)
}

// fsysCmp is the order of cmp in cmd/go/internal/fsys: byte order, with the
// separator below every other byte, so a directory's entries sort directly
// after it.
func fsysCmp(x, y string) int {
	for i := 0; i < len(x) && i < len(y); i++ {
		xi, yi := int(x[i]), int(y[i])
		if xi == filepath.Separator {
			xi = -1
		}
		if yi == filepath.Separator {
			yi = -1
		}
		if xi != yi {
			return xi - yi
		}
	}
	return len(x) - len(y)
}

// hasFilePathPrefix is HasFilePathPrefix in cmd/go/internal/str: s is prefix
// or lies below it by whole elements, the volume names compared without case.
func hasFilePathPrefix(s, prefix string) bool {
	sv, pv := filepath.VolumeName(s), filepath.VolumeName(prefix)
	s, prefix = s[len(sv):], prefix[len(pv):]
	if !strings.EqualFold(sv, pv) {
		return false
	}
	switch {
	case len(s) == len(prefix):
		return s == prefix
	case prefix == "":
		return true
	case len(s) > len(prefix):
		if prefix[len(prefix)-1] == filepath.Separator {
			return strings.HasPrefix(s, prefix)
		}
		return s[len(prefix)] == filepath.Separator && s[:len(prefix)] == prefix
	}
	return false
}

// reachesModFile reports whether a go.mod or go.work, found by stat, lies
// in a directory between dir and another overlay entry below it. Below a
// deleted directory the Go command reaches only what the overlay puts back,
// and it looks for a go.mod upward from there. Stat needs no listing, so a
// directory that cannot be listed hides nothing from it. Every key below dir
// counts, a deletion as much as a file put back, which can only over-refuse.
func reachesModFile(dir string, keys []string) bool {
	for _, k := range keys {
		if !holds(dir, k) {
			continue
		}
		for d := filepath.Dir(k); ; d = filepath.Dir(d) {
			if isFile(filepath.Join(d, "go.mod")) || isFile(filepath.Join(d, "go.work")) {
				return true
			}
			if d == dir || d == filepath.Dir(d) {
				break
			}
		}
	}
	return false
}

// holdsSpelled is holds, false for no file.
func holdsSpelled(dir, file string) bool { return file != "" && holds(dir, file) }

// belowModFile reports whether a path above path is a go.mod or go.work as
// the Go command takes one: named so, and a file.
func belowModFile(path string) bool {
	for d := filepath.Dir(path); d != filepath.Dir(d); d = filepath.Dir(d) {
		if b := filepath.Base(d); (b == "go.mod" || b == "go.work") && isFile(d) {
			return true
		}
	}
	return false
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// holds reports whether dir is a proper ancestor of file, read as spelled.
func holds(dir, file string) bool {
	rel, err := filepath.Rel(dir, file)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// isFile reports whether p is a file to the Go command: it exists and is not
// a directory.
func isFile(p string) bool {
	if p == "" {
		return false
	}
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

// overlaid is the file an -overlay puts in place of path, as a Go command run
// in dir is to be told of it, or "" when the overlay replaces nothing there.
// The Go command joins a relative replacement to its working directory as
// spelled and cleans any replacement (cmd/go/internal/fsys), so the same is
// done here and the result passed on
// by buildctx.CommandPath, never the overlay's own spelling, which `go mod
// edit` would open through the real directory, or read as a flag. An overlay
// that cannot be read or parsed is left to the Go command, which refuses it.
// isDir reports a replacement that still ends in a separator once cleaned,
// "/" alone, which the Go command's lookup takes for a directory (fsys.stat).
func overlaid(overlay, dir, path string) (read string, isDir bool) {
	if overlay == "" || path == "" {
		return "", false
	}
	data, err := os.ReadFile(overlay)
	if err != nil {
		return "", false
	}
	var ov struct{ Replace map[string]string }
	if json.Unmarshal(data, &ov) != nil {
		return "", false
	}
	base, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	for from, to := range ov.Replace {
		if !filepath.IsAbs(from) {
			from = filepath.Join(base, from)
		}
		if filepath.Clean(from) == filepath.Clean(path) {
			if to == "" {
				return "", false // a deletion: the Go command finds no file and refuses
			}
			// fsys.abs: joined to the working directory if relative,
			// and cleaned either way, so a `..` is taken as spelled.
			if !filepath.IsAbs(to) {
				to = filepath.Join(base, to)
			}
			to = filepath.Clean(to)
			return buildctx.CommandPath(to, dir), strings.HasSuffix(to, string(filepath.Separator))
		}
	}
	return "", false
}
