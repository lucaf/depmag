package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// SchemaVersion is §8.4's `schema_version`: one integer for the whole
// document, whatever the command.
//
// It says what shape a document has and nothing about the result inside it.
// Two documents can carry the same schema_version and still be incomparable
// results under §2.2.2 — a different GOOS, a different overlay digest — and
// the version must not be read as saying otherwise. Comparability is ruled by
// §2.2.2 and the sections §8.4 names, never by this number.
const SchemaVersion = 1

// The document is built from the types below rather than by encoding
// collect.Result, model.Module, model.Replacement or model.Package. Result
// carries `packages` into every document and holds no payload, and those model
// types' tags omit where §8.4 says `null` (MILESTONE-0011, *`report.JSON` and a
// Result with no payload*). The small model types whose tags are §8's own
// names - OwnershipRule, ConfigSource, OverlappingMatch,
// ClassificationFindings - are encoded as they are. The six result types the
// `impact` and `who` payloads are built from - model.ImpactResult,
// model.ModuleImpact, model.Edge, model.OwnershipResult, model.OwnerResult and
// reach.SubjectError - carry no tags and are not encoded either: each payload
// has its own emission type below, for the same reason.

// envelope is what every result carries (§8.4), in §8.4's order.
type envelope struct {
	SchemaVersion    int                          `json:"schema_version"`
	Producer         Producer                     `json:"producer"`
	Target           []string                     `json:"target"`
	TargetLocations  []targetLocationDoc          `json:"target_locations"`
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
	// OwnerlessOrigins are the origins of the paths to the packages the count
	// above counts. Its local_module entries repeat UnresolvedLocalBoundaries,
	// which stays for the readers of version 1, a stated exception to §8.4's
	// rule on views (§4.8).
	OwnerlessOrigins []originDoc `json:"ownerless_origins"`
}

// originDoc is one origin (§4.8, §8.4): where a path that no direct
// root controls comes from. Kind is local_module, matched_package
// or standard_package, and Path a module path for the first and a package
// path for the others.
type originDoc struct {
	Kind model.OriginKind `json:"kind"`
	Path string           `json:"path"`
}

// originDocs is a list of origins in §8.4's order, each once,
// every one of them: a screen's limit of ten is the screen's alone.
func originDocs(origins []model.Origin) []originDoc {
	out := make([]originDoc, 0, len(origins))
	for _, o := range model.SortedOrigins(origins) {
		out = append(out, originDoc{Kind: o.Kind, Path: o.Path})
	}
	return out
}

// targetLocationDoc is one object of `target_locations` (§9.4): a label in
// `target` and the relative path beside it, the rendering with its leading
// `./`, null where none exists. It is not part of identity (§8.4).
type targetLocationDoc struct {
	Target       string  `json:"target"`
	RelativePath *string `json:"relative_path"`
}

func targetLocationDocs(locs []collect.TargetLocation) []targetLocationDoc {
	out := make([]targetLocationDoc, 0, len(locs))
	for _, l := range locs {
		d := targetLocationDoc{Target: l.Target}
		if l.RelativePath != nil {
			p := *l.RelativePath
			d.RelativePath = &p
		}
		out = append(out, d)
	}
	return out
}

// contextDoc is `effective_context` (§2.2.1, §7.6). The subkeys are §14.4's
// names where §14.4's observation has one (`cgo`, `toolchain`), since that
// observation is derived from these documents, and buildctx.Context's
// otherwise. `toolchain` is the toolchain that ran the analysis.
//
// DeclaredGo and DeclaredToolchain are the directives of the file the
// analysis root is derived from (§2.2): the go.work in effect, or the main
// module's go.mod, or the -modfile or overlay replacement the graph used in
// its place. Either is null when that file declares none.
//
// ModFile and Overlay are the identity of a -modfile or -overlay in effect
// (§7.6, §2.2.1), null when there is none. They were stopped until
// DEFECTS.md D31 and D32 were fixed, because the graph did not apply them,
// and are emitted since by the owner's ruling of 2026-10-04.
//
// ToolTags and GOFIPS140 are ADR-0018's. A document written before it has
// neither key, which means not reported; `tool_tags: []` means that there are
// none (§8.4).
type contextDoc struct {
	GOOS              string   `json:"goos"`
	GOARCH            string   `json:"goarch"`
	CGO               bool     `json:"cgo"`
	Tags              []string `json:"tags"`
	ToolTags          []string `json:"tool_tags"`
	GOFIPS140         string   `json:"gofips140"`
	ModuleMode        string   `json:"module_mode"`
	ModFile           *fileDoc `json:"modfile"`
	Overlay           *fileDoc `json:"overlay"`
	Workspace         []string `json:"workspace"`
	Tests             string   `json:"tests"`
	Toolchain         *string  `json:"toolchain"`
	DeclaredGo        *string  `json:"declared_go"`
	DeclaredToolchain *string  `json:"declared_toolchain"`
}

// fileDoc is a -modfile or -overlay by identity (§2.2.1): its path relative
// to the analysis root, and its full digest, which the screen shortens. The
// path is null where none is recorded, outside the root among others: §8.4's
// exceptions to null-not-omitted are a closed list, and this is not on it.
// Outside the root it is withheld, as §9.4 requires (ADR-0011); how the
// screen says so is DEFECTS.md D27's.
type fileDoc struct {
	RelPath *string `json:"rel_path"`
	Digest  string  `json:"digest"`
}

func newFileDoc(f *buildctx.FileRef) *fileDoc {
	if f == nil {
		return nil
	}
	return &fileDoc{RelPath: orNull(f.RelPath), Digest: f.Digest}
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
//
// RetainedOrigins are the origins (§4.8) of the unowned paths
// to RetainedViaLocal: per row, and not per package. RetainedViaLocal is what
// the root retains through no other direct root, whatever retains it.
type rootRow struct {
	Root                model.ModuleID    `json:"root"`
	ReachablePackages   []model.PackageID `json:"reachable_packages"`
	LostPackages        []model.PackageID `json:"lost_packages"`
	RetainedByRoot      []model.PackageID `json:"retained_by_root"`
	RetainedViaLocal    []model.PackageID `json:"retained_via_local"`
	RetainedOrigins     []originDoc       `json:"retained_origins"`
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

// impactPayload is the `impact` payload (§8.4): the `surface` row for the
// named root, with what the table does not show beside it.
//
// The row's fields are promoted, so the payload's keys are the row's keys
// followed by the four below. The payload carries no owner sets and does not
// say which module a package belongs to: a consumer joins the `surface`
// document of the same identity for both (§8.4).
type impactPayload struct {
	rootRow
	// EntryEdgesRemoved is E_X (§2.6), the cut itself, at underlying path
	// identity and by tail then head. Not projected under --tests=only: it
	// names the cut, made in G_test, so a root can carry edges beside an empty
	// projected `reachable_packages` (§8.4).
	EntryEdgesRemoved []edgeDoc `json:"entry_edges_removed"`
	// ModuleImpact is §3.5's per-module accounting, §8.1's `Modules`, under
	// §8.4's name. It is emitted beside the row's two derived module lists on
	// purpose (§8.4).
	ModuleImpact []moduleImpactDoc `json:"module_impact"`
	// RootStillReachable and RootOwnersAfter are §3.3's two facts, projected
	// under --tests=only. RootOwnersAfter can be empty while
	// RootStillReachable is true (model.ImpactResult).
	RootStillReachable bool             `json:"root_still_reachable"`
	RootOwnersAfter    []model.ModuleID `json:"root_owners_after"`
}

// edgeDoc is one entry edge: `from` is the tail, in F0, and `to` the head, the
// external package it crosses into (model.Edge).
type edgeDoc struct {
	From model.PackageID `json:"from"`
	To   model.PackageID `json:"to"`
}

// moduleImpactDoc is one module row (§3.5, §8.1). `packages_before` and
// `packages_after` count the TARGET's reported external packages of the
// module - its test-only ones under --tests=only - before and after the cut,
// not the root's own reach (§8.4). All five of §8.1's fields are emitted,
// redundancy included, because §8.1 declares them as fields.
type moduleImpactDoc struct {
	Module         model.ModuleID `json:"module"`
	PackagesBefore int            `json:"packages_before"`
	PackagesAfter  int            `json:"packages_after"`
	PackagesLost   int            `json:"packages_lost"`
	FullyRemoved   bool           `json:"fully_removed"`
}

type impactDocument struct {
	envelope
	Impact impactPayload `json:"impact"`
}

// whoOwnersPayload is the `who` payload for an external subject: §8.2's
// result as reported, under `answer: "owners"` (§8.4).
//
// AllPathsRootOwned, UnownedPathBoundaries and UnownedPathOrigins are §8.2's
// Complete, UnresolvedBoundaries and UnownedPathOrigins. They are about paths
// to THIS SUBJECT. The envelope's `ownership_complete`,
// `unresolved_local_boundaries` and `ownerless_origins` are about ownerless
// packages in the target, and the two can disagree: all_paths_root_owned can
// be false where ownership_complete is true (testdata/whoincomplete). Neither
// is computed from the other.
//
// Under --tests=only DistinctPackages and each owner's SubjectPackagesReached
// are the projected counts collect.WhoReport carries beside the result, so an
// owner can reach 0, and TestOnly is §10.2's statement. In every other mode
// TestOnly is omitted, §8.4's own exception to null-not-omitted, since
// `effective_context` determines whether it applies.
//
// PathsReported is "all" exactly with --all-paths, whatever the number of
// owners, and omitted without it: §8.4's other exception beside test_only.
// It is on the payload and not in effective_context, because the flag
// selects what is reported and does not change the graph. Every owner then
// carries Paths, and without the flag none does, so a default document keeps
// its bytes.
type whoOwnersPayload struct {
	Answer                    string            `json:"answer"`
	SubjectKind               string            `json:"subject_kind"`
	Subject                   string            `json:"subject"`
	DistinctPackages          []model.PackageID `json:"distinct_packages"`
	PathsReported             string            `json:"paths_reported,omitempty"`
	Owners                    []ownerDoc        `json:"owners"`
	RequiresAllOwnershipPaths bool              `json:"requires_all_ownership_paths"`
	AllPathsRootOwned         bool              `json:"all_paths_root_owned"`
	UnownedPathBoundaries     []model.ModuleID  `json:"unowned_path_boundaries"`
	UnownedPathOrigins        []originDoc       `json:"unowned_path_origins"`
	TestOnly                  *bool             `json:"test_only,omitempty"`
}

// ownerDoc is one direct-root owner (§8.2). ShortestPath is in path order, at
// underlying path identity, and is not projected (§8.4). Paths, only with
// --all-paths, is every path of the owner in §8.4's order, each in path
// order, and is not projected either; it is never empty when present, so
// omitempty omits it exactly when the flag was not given.
type ownerDoc struct {
	Root                   model.ModuleID      `json:"root"`
	SubjectPackagesReached int                 `json:"subject_packages_reached"`
	ShortestPath           []model.PackageID   `json:"shortest_path"`
	Paths                  [][]model.PackageID `json:"paths,omitempty"`
}

// whoNotThirdPartyPayload is the `who` payload for a reachable subject that is
// not external (§6.4), under `answer: "not_third_party"`. It carries only its
// own fields: no owners, no package count and no removal condition, and no
// zero or empty list in their place (§8.4).
//
// `answer` is the discriminator, not `subject_kind`, which this shape does not
// carry: a name whose two readings differ in class has no single kind (§8.4).
type whoNotThirdPartyPayload struct {
	Answer   string       `json:"answer"`
	Subject  string       `json:"subject"`
	Readings []readingDoc `json:"readings"`
}

// readingDoc is one reading of a not-third-party subject (§8.4): a package
// reading is { "kind": "package", "module": M }, M null for a standard-library
// package, and a module reading is { "kind": "module" }, with no `module` key.
// A reading's class is its module's `class` in `modules` and is not repeated.
type readingDoc struct {
	Kind   string
	Module *model.ModuleID // package reading only; nil for the standard library
}

func (r readingDoc) MarshalJSON() ([]byte, error) {
	if r.Kind == model.SubjectModule {
		return json.Marshal(struct {
			Kind string `json:"kind"`
		}{r.Kind})
	}
	return json.Marshal(struct {
		Kind   string          `json:"kind"`
		Module *model.ModuleID `json:"module"`
	}{r.Kind, r.Module})
}

type whoDocument struct {
	envelope
	Who any `json:"who"`
}

// ImpactJSON writes the `impact` document (§8.4) for one direct root. A
// subject that is not a direct root is the error the text screen returns
// (§6.3's redirect), so the run exits 2 and writes no document.
//
// Built and encoded in full before anything is written, as SurfaceJSON is.
func ImpactJSON(w io.Writer, p Producer, r *collect.Result, subject string) error {
	rep := r.Reported()
	var im *model.ImpactResult
	for i := range rep.Impact {
		if string(rep.Impact[i].Root) == subject {
			im = &rep.Impact[i]
			break
		}
	}
	if im == nil {
		return notADirectRoot(r, subject)
	}
	env, err := newEnvelope(p, r)
	if err != nil {
		return err
	}
	doc := impactDocument{envelope: env, Impact: newImpactPayload(*im)}
	return writeDocument(w, doc)
}

// newImpactPayload is one reported impact result as the `impact` payload:
// newRootRow's row, then the edges, the module rows and §3.3's two facts.
// Every list is copied and sorted, never aliased (§8.3).
func newImpactPayload(im model.ImpactResult) impactPayload {
	edges := make([]edgeDoc, 0, len(im.EntryEdgesRemoved))
	for _, e := range im.EntryEdgesRemoved {
		edges = append(edges, edgeDoc{From: e.From, To: e.To})
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})
	rows := make([]moduleImpactDoc, 0, len(im.Modules))
	for _, m := range im.Modules {
		rows = append(rows, moduleImpactDoc{
			Module: m.Module, PackagesBefore: m.PackagesBefore, PackagesAfter: m.PackagesAfter,
			PackagesLost: m.PackagesLost, FullyRemoved: m.FullyRemoved,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Module < rows[j].Module })
	return impactPayload{
		rootRow:            newRootRow(im),
		EntryEdgesRemoved:  edges,
		ModuleImpact:       rows,
		RootStillReachable: im.RootStillReachable,
		RootOwnersAfter:    sortedCopy(im.RootOwnersAfter),
	}
}

// WhoJSON writes the `who` document (§8.4) for one subject: the owners shape
// for an external subject, the not_third_party shape for a reachable subject
// that is not external. A subject `who` cannot answer for - ambiguous, or not
// found - is the error the text screen returns, so the run exits 2 and writes
// no document.
func WhoJSON(w io.Writer, p Producer, r *collect.Result, subject, kind string) error {
	return WhoJSONWith(w, p, r, subject, kind, WhoOptions{})
}

// WhoJSONWith is WhoJSON under opt. --packages changes nothing in the document
// (ADR-0007); --all-paths adds paths_reported and each owner's paths to the
// owners shape (§8.4), and changes no other field and no not_third_party
// answer. The result, every owner's paths included, is computed and encoded in
// full before the one write (§8.4).
func WhoJSONWith(w io.Writer, p Producer, r *collect.Result, subject, kind string, opt WhoOptions) error {
	report := r.WhoReport
	if opt.AllPaths {
		report = r.WhoReportAllPaths
	}
	rep, err := report(subject, kind)
	var payload any
	if err != nil {
		var se *reach.SubjectError
		switch {
		case errors.As(err, &se) && se.Reason == reach.SubjectNotExternal:
			payload = newNotThirdPartyPayload(r, se)
		case errors.As(err, &se):
			return whoSubjectError(r, se)
		default:
			return err
		}
	} else {
		payload = newOwnersPayload(rep, opt.AllPaths)
	}
	env, err := newEnvelope(p, r)
	if err != nil {
		return err
	}
	return writeDocument(w, whoDocument{envelope: env, Who: payload})
}

// newOwnersPayload is a reported `who` result as the owners shape. The two
// package counts are the reported ones, WhoReport.Packages and
// WhoReport.Reached, which are the result's own outside --tests=only and the
// projected counts under it (collect.WhoReport).
func newOwnersPayload(rep collect.WhoReport, allPaths bool) whoOwnersPayload {
	o := rep.OwnershipResult
	owners := make([]ownerDoc, 0, len(o.Owners))
	for _, ow := range o.Owners {
		d := ownerDoc{
			Root:                   ow.Root,
			SubjectPackagesReached: rep.Reached[ow.Root],
			ShortestPath:           list(append([]model.PackageID{}, ow.ShortestPath...)),
		}
		if allPaths {
			for _, p := range rep.Paths[ow.Root] {
				d.Paths = append(d.Paths, append([]model.PackageID{}, p...))
			}
		}
		owners = append(owners, d)
	}
	sort.Slice(owners, func(i, j int) bool { return owners[i].Root < owners[j].Root })
	p := whoOwnersPayload{
		Answer:                    "owners",
		SubjectKind:               o.SubjectKind,
		Subject:                   o.Subject,
		DistinctPackages:          sortedCopy(rep.Packages),
		Owners:                    owners,
		RequiresAllOwnershipPaths: o.RequiresAllOwnershipPaths,
		AllPathsRootOwned:         o.Complete,
		UnownedPathBoundaries:     sortedCopy(o.UnresolvedBoundaries),
		UnownedPathOrigins:        originDocs(o.UnownedPathOrigins),
	}
	if rep.Projected {
		testOnly := rep.TestOnly
		p.TestOnly = &testOnly
	}
	if allPaths {
		p.PathsReported = "all"
	}
	return p
}

// newNotThirdPartyPayload is the not_third_party shape for the readings the
// answer names (§6.4, §8.4): both readings, package first, when the name reads
// both ways with two classes, and otherwise the one reading the subject
// resolved to - the module, when a name reads both ways with one class, since
// that is the reading §6.4's answer names (internal/reach.resolveSubject).
//
// A package reading's module is read off the reported view by path, and is
// null for a standard-library package, which belongs to no module.
func newNotThirdPartyPayload(r *collect.Result, e *reach.SubjectError) whoNotThirdPartyPayload {
	packageReading := func() readingDoc {
		d := readingDoc{Kind: model.SubjectPackage}
		if m := r.Reported().ModuleOf[model.PackageID(e.Subject)]; m != "" {
			d.Module = &m
		}
		return d
	}
	var readings []readingDoc
	switch {
	case e.BothReadings:
		readings = []readingDoc{packageReading(), {Kind: model.SubjectModule}}
	case e.Kind == model.SubjectPackage:
		readings = []readingDoc{packageReading()}
	default:
		readings = []readingDoc{{Kind: model.SubjectModule}}
	}
	return whoNotThirdPartyPayload{Answer: "not_third_party", Subject: e.Subject, Readings: readings}
}

// writeDocument encodes a document in full and writes it, so an encoding error
// writes nothing and no document holds a partial result (§8.4).
func writeDocument(w io.Writer, doc any) error {
	blob, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return writeResult(w, append(blob, '\n'))
}

// SurfaceJSON writes the `surface` document (§8.4): the envelope and the
// `surface` payload.
//
// The document is built and encoded in full before the first write, so an error
// in either writes nothing (§8.4). A write that fails can leave part of the
// document written (§6.1).
func SurfaceJSON(w io.Writer, p Producer, r *collect.Result) error {
	env, err := newEnvelope(p, r)
	if err != nil {
		return err
	}
	return writeDocument(w, surfaceDocument{envelope: env, Surface: newSurfacePayload(r)})
}

func newEnvelope(p Producer, r *collect.Result) (envelope, error) {
	rep := r.Reported()
	mods, err := moduleDocs(r.Modules)
	if err != nil {
		return envelope{}, err
	}
	env := envelope{
		SchemaVersion:    SchemaVersion,
		Producer:         p,
		Target:           list(r.Target),
		TargetLocations:  targetLocationDocs(r.TargetLocations),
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
		OwnerlessOrigins:          originDocs(rep.OwnerlessOrigins),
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
		GOOS: c.GOOS, GOARCH: c.GOARCH, CGO: c.CGOEnabled,
		Tags:              list(c.Tags),
		ToolTags:          list(c.ToolTags),
		GOFIPS140:         c.GOFIPS140,
		ModuleMode:        string(c.Mode),
		ModFile:           newFileDoc(c.ModFile),
		Overlay:           newFileDoc(c.Overlay),
		Workspace:         list(c.Workspace),
		Tests:             c.Tests,
		Toolchain:         orNull(c.EffectiveToolchain),
		DeclaredGo:        orNull(c.DeclaredGo),
		DeclaredToolchain: orNull(c.DeclaredToolchain),
	}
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
		RetainedOrigins:     originDocs(im.RetainedOrigins),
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
