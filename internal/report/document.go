package report

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// SchemaVersion is §8.4's `schema_version`: one integer for the whole
// document, whatever the command.
//
// It says what shape a document has and nothing about the result inside it.
// Two documents can carry the same schema_version and still be incomparable
// results under §2.2.2 — a different GOOS, a different overlay digest — and
// the version must not be read as saying otherwise. Comparability is read
// from `effective_context` and the rest of a result's identity (§8.4), never
// from this number.
const SchemaVersion = 1

// The document is built from the types below rather than by encoding
// collect.Result, model.Module, model.Replacement or model.Package. Result
// carries `packages` into every document and holds no payload, and those model
// types' tags omit where §8.4 says `null` (MILESTONE-0011, *`report.JSON` and a
// Result with no payload*). The small model types whose tags are §8's own
// names - OwnershipRule, ConfigSource, OverlappingMatch,
// ClassificationFindings - are encoded as they are.

// envelope is what every result carries (§8.4), in §8.4's order.
type envelope struct {
	SchemaVersion    int                          `json:"schema_version"`
	Target           []string                     `json:"target"`
	EffectiveContext contextDoc                   `json:"effective_context"`
	Config           *configDoc                   `json:"config,omitempty"`
	Classification   classificationDoc            `json:"classification"`
	Findings         model.ClassificationFindings `json:"findings"`
	MatchedPackages  []model.PackageID            `json:"matched_packages"`
	// FirstPartyModules is §4.3.1's set: the modules owning a matched package.
	FirstPartyModules []model.ModuleID `json:"first_party_modules"`
	Modules           []moduleDoc      `json:"modules"`

	// §4.8's fields. OwnershipComplete and UnresolvedLocalBoundaries are about
	// ownerless packages in the TARGET. They are not a `who` subject's
	// `all_paths_root_owned` and `unowned_path_boundaries` (§8.4), which are
	// about paths to that subject and can disagree with these on one target
	// (testdata/whoincomplete, DEFECTS.md D6).
	OwnershipComplete         bool             `json:"ownership_complete"`
	UnresolvedLocalBoundaries []model.ModuleID `json:"unresolved_local_boundaries"`
	OwnerlessExternalPackages int              `json:"ownerless_external_packages"`
}

// contextDoc is `effective_context` (§2.2.1, §7.6). The subkey names are
// buildctx.Context's; §8.4 does not name them, and MILESTONE-0011's plain list
// records that §14.4's observation spells two of them differently.
//
// DeclaredGo and DeclaredToolchain are not emitted. They are read from the
// go.mod enclosing the working directory, so one analysis records different
// values depending on where the caller stood - in a workspace, the directive
// of a module that is not analysed at all - and `effective_context` is part
// of a result's identity (§8.4). Which module's directive a multi-module
// analysis declares is not decided (MILESTONE-0012, open items).
type contextDoc struct {
	GOOS               string      `json:"goos"`
	GOARCH             string      `json:"goarch"`
	CGOEnabled         bool        `json:"cgo_enabled"`
	Tags               []string    `json:"tags"`
	ModuleMode         string      `json:"module_mode"`
	Workspace          []string    `json:"workspace"`
	Tests              string      `json:"tests"`
	ModFile            *fileRefDoc `json:"modfile"`
	Overlay            *fileRefDoc `json:"overlay"`
	EffectiveToolchain *string     `json:"effective_toolchain"`
}

// fileRefDoc is a -modfile or -overlay by identity (§2.2.1). RelPath is null
// for a file outside the analysis root: the digest identifies it, a path would
// identify this machine.
type fileRefDoc struct {
	RelPath *string `json:"rel_path"`
	Digest  string  `json:"digest"`
}

// configDoc is §8's ConfigRef. Path is omitted, not null, when the file lies
// outside the analysis root: §8 omits it, and §8.4 names it as an exception.
type configDoc struct {
	Sources       []model.ConfigSource  `json:"sources"`
	Path          string                `json:"path,omitempty"`
	Digest        string                `json:"digest"`
	DeclaredRules []model.OwnershipRule `json:"declared_rules"`
}

// classificationDoc is §8's `classification`.
type classificationDoc struct {
	AppliedRules   []model.OwnershipRule `json:"applied_rules"`
	ExcludedByRule []ruleExclusionDoc    `json:"excluded_by_rule"`
	ExcludedTotal  exclusionDoc          `json:"excluded_total"`
}

type ruleExclusionDoc struct {
	Rule     model.OwnershipRule `json:"rule"`
	Modules  int                 `json:"modules"`
	Packages int                 `json:"packages"`
}

type exclusionDoc struct {
	Modules  int `json:"modules"`
	Packages int `json:"packages"`
}

// moduleDoc is a module record (§8.4). Rules is present only when DecidedBy is
// "assertion" (§8); every other field is present, `null` when it has no value.
type moduleDoc struct {
	Module    model.ModuleID        `json:"module"`
	Class     model.OwnershipClass  `json:"class"`
	DecidedBy model.Basis           `json:"decided_by"`
	Rules     []model.OwnershipRule `json:"rules,omitempty"`
	Version   *string               `json:"version"`
	Replace   *replaceDoc           `json:"replace"`
}

// replaceDoc is a module's `replace` (§8.4). A module replacement sets Path
// and Version; a directory replacement sets PathWithheld, and RelDir exactly
// when PathWithheld is false. Every field a shape does not set is null.
type replaceDoc struct {
	Path         *string `json:"path"`
	Version      *string `json:"version"`
	RelDir       *string `json:"rel_dir"`
	PathWithheld *bool   `json:"path_withheld"`
}

// packageDoc is one record of `packages`: the graph, at variant identity and
// never projected (§8.4, §10.2).
type packageDoc struct {
	ID       model.PackageID   `json:"id"`
	Path     string            `json:"path"`
	Module   *model.ModuleID   `json:"module"`
	Standard bool              `json:"standard"`
	Imports  []model.PackageID `json:"imports"`
	ForTest  *string           `json:"for_test"`
}

// rootRow is one direct root's per-root quantities (§8.4, §14.4), over the
// reported sets (§10.2, §10.3). The `impact` payload is this row for one root
// with more beside it (§8.4).
//
// `shared` is a count and its set is not emitted: SharedPackages() is the
// union of the two retained lists (§8.4). The two module lists are §3.5's
// predicates over the module accounting, emitted so a consumer does not
// restate them.
type rootRow struct {
	Root                model.ModuleID    `json:"root"`
	ReachablePackages   []model.PackageID `json:"reachable_packages"`
	LostPackages        []model.PackageID `json:"lost_packages"`
	RetainedByRoot      []model.PackageID `json:"retained_by_root"`
	RetainedViaLocal    []model.PackageID `json:"retained_via_local"`
	Shared              int               `json:"shared"`
	AffectedModules     []model.ModuleID  `json:"affected_modules"`
	FullyRemovedModules []model.ModuleID  `json:"fully_removed_modules"`
}

// surfacePayload is the `surface` payload (§8.4).
type surfacePayload struct {
	Packages []packageDoc `json:"packages"`
	// ExternalModules is §6.2's count under §14.4's name, projected under
	// --tests=only (§8.4).
	ExternalModules int       `json:"external_modules"`
	Roots           []rootRow `json:"roots"`
}

type surfaceDocument struct {
	envelope
	Surface surfacePayload `json:"surface"`
}

// SurfaceJSON writes the `surface` document (§8.4): the envelope and the
// `surface` payload.
//
// The document is built and encoded in full before anything is written, so an
// error writes nothing and no document holds a partial result (§8.4).
func SurfaceJSON(w io.Writer, r *collect.Result) error {
	env, err := newEnvelope(r)
	if err != nil {
		return err
	}
	doc := surfaceDocument{envelope: env, Surface: newSurfacePayload(r)}
	blob, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(append(blob, '\n'))
	return err
}

func newEnvelope(r *collect.Result) (envelope, error) {
	rep := r.Reported()
	mods, err := moduleDocs(r.Modules)
	if err != nil {
		return envelope{}, err
	}
	env := envelope{
		SchemaVersion:    SchemaVersion,
		Target:           list(r.Target),
		EffectiveContext: newContextDoc(r.Context),
		Config:           newConfigDoc(r.Config),
		Findings: model.ClassificationFindings{
			UnmatchedRules: list(r.Findings.UnmatchedRules),
			Overlapping:    make([]model.OverlappingMatch, 0, len(r.Findings.Overlapping)),
		},
		MatchedPackages:           sortedCopy(r.MatchedPackages),
		FirstPartyModules:         firstPartyModules(r),
		Modules:                   mods,
		OwnershipComplete:         rep.Complete,
		UnresolvedLocalBoundaries: sortedCopy(rep.UnresolvedLocalBoundaries),
		OwnerlessExternalPackages: len(rep.OwnerlessPackages),
	}
	// Copied, not aliased: a reporter does not write into the Result (§8.3).
	for _, o := range r.Findings.Overlapping {
		env.Findings.Overlapping = append(env.Findings.Overlapping,
			model.OverlappingMatch{Module: o.Module, Rules: list(o.Rules)})
	}
	sort.SliceStable(env.Findings.Overlapping, func(i, j int) bool {
		return env.Findings.Overlapping[i].Module < env.Findings.Overlapping[j].Module
	})
	if c := r.Classification; c != nil {
		env.Classification.AppliedRules = list(c.AppliedRules)
		env.Classification.ExcludedByRule = make([]ruleExclusionDoc, 0, len(c.ExcludedByRule))
		for _, e := range c.ExcludedByRule {
			env.Classification.ExcludedByRule = append(env.Classification.ExcludedByRule,
				ruleExclusionDoc{Rule: e.Rule, Modules: e.Modules, Packages: e.Packages})
		}
		env.Classification.ExcludedTotal = exclusionDoc{c.ExcludedTotal.Modules, c.ExcludedTotal.Packages}
	} else {
		env.Classification.AppliedRules = []model.OwnershipRule{}
		env.Classification.ExcludedByRule = []ruleExclusionDoc{}
	}
	return env, nil
}

func newContextDoc(c buildctx.Context) contextDoc {
	return contextDoc{
		GOOS: c.GOOS, GOARCH: c.GOARCH, CGOEnabled: c.CGOEnabled,
		Tags:               list(c.Tags),
		ModuleMode:         string(c.Mode),
		Workspace:          list(c.Workspace),
		Tests:              c.Tests,
		ModFile:            newFileRefDoc(c.ModFile),
		Overlay:            newFileRefDoc(c.Overlay),
		EffectiveToolchain: orNull(c.EffectiveToolchain),
	}
}

func newFileRefDoc(f *buildctx.FileRef) *fileRefDoc {
	if f == nil {
		return nil
	}
	return &fileRefDoc{RelPath: orNull(f.RelPath), Digest: f.Digest}
}

func newConfigDoc(c *model.ConfigRef) *configDoc {
	if c == nil {
		return nil
	}
	return &configDoc{
		Sources: list(c.Sources), Path: c.Path, Digest: c.Digest,
		DeclaredRules: list(c.DeclaredRules),
	}
}

// firstPartyModules is §4.3.1's set, the modules owning a matched package, in
// module-path order. Read off the matched packages rather than off `class`:
// an assertion can make a module first-party without its owning one.
func firstPartyModules(r *collect.Result) []model.ModuleID {
	moduleOf := make(map[model.PackageID]model.ModuleID, len(r.Packages))
	for _, p := range r.Packages {
		moduleOf[p.ID] = p.Module
	}
	set := map[model.ModuleID]bool{}
	for _, id := range r.MatchedPackages {
		if m := moduleOf[id]; m != "" {
			set[m] = true
		}
	}
	out := make([]model.ModuleID, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	model.SortIDs(out)
	return out
}

// moduleDocs renders the module records in module-path order.
//
// The error is the replacement no §8.4 shape describes: a directory
// replacement (no version) for which collection recorded neither a relative
// directory nor that the path is withheld. Encoding it as either would state
// a §9.4 fact nobody measured.
func moduleDocs(mods []model.Module) ([]moduleDoc, error) {
	out := make([]moduleDoc, 0, len(mods))
	for _, m := range mods {
		d := moduleDoc{
			Module: model.ModuleID(m.Path), Class: m.Ownership, DecidedBy: m.DecidedBy,
			Version: orNull(m.Version),
		}
		if (m.DecidedBy == model.ByAssertion) != (len(m.Rules) > 0) {
			return nil, fmt.Errorf("internal invariant violated (not a user error): module %s "+
				"has decided_by %q with %d rules; rules are present exactly when decided_by is "+
				"assertion (§8)", m.Path, m.DecidedBy, len(m.Rules))
		}
		if m.DecidedBy == model.ByAssertion {
			d.Rules = m.Rules
		}
		if rp := m.Replace; rp != nil {
			switch {
			case rp.Version != "":
				d.Replace = &replaceDoc{Path: orNull(rp.Path), Version: &rp.Version}
			case rp.RelDir != "":
				withheld := false
				d.Replace = &replaceDoc{RelDir: &rp.RelDir, PathWithheld: &withheld}
			case rp.External:
				withheld := true
				d.Replace = &replaceDoc{PathWithheld: &withheld}
			default:
				return nil, fmt.Errorf("module %s is replaced by a directory the Go command "+
					"reported no location for, so whether canonical output displays a path for "+
					"it (§8.4, §9.4) is unknown; no document is written", m.Path)
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Module < out[j].Module })
	return out, nil
}

func newSurfacePayload(r *collect.Result) surfacePayload {
	rep := r.Reported()
	pkgs := make([]packageDoc, 0, len(r.Packages))
	for _, p := range r.Packages {
		d := packageDoc{
			ID: p.ID, Path: p.Path, Standard: p.Standard,
			Imports: sortedCopy(p.Imports),
			ForTest: orNull(p.ForTest),
		}
		if p.Module != "" {
			m := p.Module
			d.Module = &m
		}
		pkgs = append(pkgs, d)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].ID < pkgs[j].ID })

	rows := make([]rootRow, 0, len(rep.Impact))
	for _, im := range rep.Impact {
		rows = append(rows, newRootRow(im))
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Root < rows[j].Root })

	return surfacePayload{Packages: pkgs, ExternalModules: len(rep.ExternalModules), Roots: rows}
}

// newRootRow is one reported impact result as a row. Every list is emitted,
// `[]` when empty, in canonical package or module-path order (§8.4).
func newRootRow(im model.ImpactResult) rootRow {
	return rootRow{
		Root:                im.Root,
		ReachablePackages:   sortedCopy(im.ReachablePackages),
		LostPackages:        sortedCopy(im.LostPackages),
		RetainedByRoot:      sortedCopy(im.RetainedByRoot),
		RetainedViaLocal:    sortedCopy(im.RetainedViaLocal),
		Shared:              len(im.RetainedByRoot) + len(im.RetainedViaLocal),
		AffectedModules:     sortedCopy(im.AffectedModules()),
		FullyRemovedModules: sortedCopy(im.FullyRemovedModules()),
	}
}

// list returns s, or an empty list where s is nil: every list is emitted,
// `[]` when empty (§8.4), and a nil slice encodes as null.
func list[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// sortedCopy is a sorted copy, never nil. Canonical package order and
// module-path order are both ascending byte order on the identifier (§8).
func sortedCopy[T ~string](ids []T) []T {
	out := append([]T{}, ids...)
	model.SortIDs(out)
	return out
}

// orNull is a string field with no value as null (§8.4).
func orNull(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
