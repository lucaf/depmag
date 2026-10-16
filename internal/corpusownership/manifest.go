package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
)

// manifestJSON is the collection manifest: the preflight-passing targets of
// docs/implementation/CORPUS-COLLECTION.md's accepted target table, with the
// registration's pins, expected module sets and effective contexts, and the
// aggregate commands whose package coverage that record reports. It is data,
// not code, so that the fidelity test in records_test.go can compare it with
// the records it was derived from, row for row.
//
//go:embed manifest.json
var manifestJSON []byte

// Manifest is manifest.json.
type Manifest struct {
	ManifestVersion int `json:"manifest_version"`
	// Image is the registered collection image, by digest.
	Image    string `json:"image"`
	Platform string `json:"platform"`
	// ContainerEnv is the Go environment the runner sets in every container:
	// the registered platform and cgo, no inherited GOFLAGS, GOENV or GOWORK,
	// and §9.2's offline contract. Rook's copy wrapper is also given INTEGRITY
	// and OUT, which are the wrapper's, not Go's.
	ContainerEnv []string     `json:"container_env"`
	Repositories []Repository `json:"repositories"`
	Targets      []Target     `json:"targets"`
}

// Repository is one registered repository and what the registration and the
// collection record fixed for it.
type Repository struct {
	Name string `json:"name"`
	Pin  string `json:"pin"`
	// Class is §14.3's class, A to D.
	Class               string  `json:"class"`
	RegistrationSection string  `json:"registration_section"`
	Context             Context `json:"context"`
	// DisposableCopy is set where the accepted collection analyses a
	// writable copy of the read-only checkout (Rook's supplement).
	DisposableCopy *DisposableCopy `json:"disposable_copy,omitempty"`
	// Aggregate is the repository aggregate command whose package coverage
	// passed; AggregateException is set instead where §14.5 rules none.
	Aggregate          *Aggregate       `json:"aggregate,omitempty"`
	AggregateException string           `json:"aggregate_exception,omitempty"`
	OwnershipRuling    *OwnershipRuling `json:"ownership_ruling,omitempty"`
}

// Context is a registered effective context in the representation a
// `surface` document's `effective_context` uses (§8.4): `cgo` is a boolean
// for CGO_ENABLED, `tags` a list, and `modfile`, `overlay` null when absent.
// `declared_go` and `declared_toolchain` are not registered and not here.
type Context struct {
	GOOS       string          `json:"goos"`
	GOARCH     string          `json:"goarch"`
	CGO        bool            `json:"cgo"`
	Tags       []string        `json:"tags"`
	ModuleMode string          `json:"module_mode"`
	ModFile    json.RawMessage `json:"modfile"`
	Overlay    json.RawMessage `json:"overlay"`
	Workspace  []string        `json:"workspace"`
	Tests      string          `json:"tests"`
	Toolchain  string          `json:"toolchain"`
}

// DisposableCopy names the module and workspace files whose bytes the
// collection record lists for the copy, so each run can show it analysed the
// pinned files.
type DisposableCopy struct {
	IntegrityFiles map[string]string `json:"integrity_files"`
}

// Aggregate is a repository aggregate command and its recorded coverage
// evidence.
type Aggregate struct {
	Workdir          string           `json:"workdir"`
	Patterns         []string         `json:"patterns"`
	CoverageEvidence CoverageEvidence `json:"coverage_evidence"`
}

// CoverageEvidence names the owner-run package coverage archive.
type CoverageEvidence struct {
	Archive string `json:"archive"`
	SHA256  string `json:"sha256"`
}

// OwnershipRuling is an owner ruling on authorship, applied only within its
// stated scope: the modules whose go.mod files the groups name at the pin.
type OwnershipRuling struct {
	ID          string   `json:"id"`
	Authority   string   `json:"authority"`
	GoModGroups []string `json:"go_mod_groups"`
	Count       int      `json:"count"`
	Class       string   `json:"class"`
}

// Target is one preflight-passing target.
type Target struct {
	// Row is the collection record's target-table row number, the source ID.
	Row               int      `json:"row"`
	Repository        string   `json:"repository"`
	Workdir           string   `json:"workdir"`
	Pattern           string   `json:"pattern"`
	FirstPartyModules []string `json:"first_party_modules"`
	GoMod             []string `json:"gomod"`
}

// ID names a target in the evidence store and on the command line.
func (t Target) ID() string { return fmt.Sprintf("%s-%02d", t.Repository, t.Row) }

func loadManifest(b []byte) (*Manifest, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("manifest: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("manifest: more than one JSON value")
	}
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("manifest: %v", err)
	}
	return &m, nil
}

var (
	shaRe     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	sha256Re  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	repoRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	nullBytes = []byte("null")
)

// validate checks the manifest's own shape. Whether its values are the
// records' is records_test.go's question, not this one's.
func (m *Manifest) validate() error {
	if m.ManifestVersion != 1 {
		return fmt.Errorf("manifest_version %d", m.ManifestVersion)
	}
	if !strings.Contains(m.Image, "@sha256:") {
		return fmt.Errorf("image %q is not pinned by digest", m.Image)
	}
	repos := map[string]*Repository{}
	for i := range m.Repositories {
		r := &m.Repositories[i]
		if !repoRe.MatchString(r.Name) || repos[r.Name] != nil {
			return fmt.Errorf("repository %q: bad or duplicate name", r.Name)
		}
		repos[r.Name] = r
		if !shaRe.MatchString(r.Pin) {
			return fmt.Errorf("repository %s: pin %q is not a full SHA", r.Name, r.Pin)
		}
		if !strings.Contains("ABCD", r.Class) || len(r.Class) != 1 {
			return fmt.Errorf("repository %s: class %q", r.Name, r.Class)
		}
		c := r.Context
		if c.Tags == nil || c.Workspace == nil {
			return fmt.Errorf("repository %s: context tags and workspace must be lists", r.Name)
		}
		// The registration verified no -modfile and no -overlay; a manifest
		// asserting one would need an identity this runner does not compare.
		if !bytes.Equal(c.ModFile, nullBytes) || !bytes.Equal(c.Overlay, nullBytes) {
			return fmt.Errorf("repository %s: modfile and overlay must be null", r.Name)
		}
		if (r.Aggregate == nil) == (r.AggregateException == "") && r.Class != "C" {
			return fmt.Errorf("repository %s: an application repository has exactly one of an aggregate and an aggregate exception", r.Name)
		}
		if r.Class == "C" && (r.Aggregate != nil || r.AggregateException != "") {
			return fmt.Errorf("repository %s: a class C repository's target is its own ./...; it has no repository aggregate", r.Name)
		}
		if a := r.Aggregate; a != nil {
			if len(a.Patterns) == 0 || !sha256Re.MatchString(a.CoverageEvidence.SHA256) {
				return fmt.Errorf("repository %s: aggregate needs patterns and coverage evidence", r.Name)
			}
		}
		if d := r.DisposableCopy; d != nil && len(d.IntegrityFiles) == 0 {
			return fmt.Errorf("repository %s: a disposable copy names its integrity files", r.Name)
		}
		if o := r.OwnershipRuling; o != nil && (o.Count <= 0 || len(o.GoModGroups) == 0 || o.Class != "first_party") {
			return fmt.Errorf("repository %s: malformed ownership ruling", r.Name)
		}
	}
	ids := map[string]bool{}
	rows := map[int]bool{}
	for _, t := range m.Targets {
		r := repos[t.Repository]
		if r == nil {
			return fmt.Errorf("target row %d: unknown repository %q", t.Row, t.Repository)
		}
		if rows[t.Row] || ids[t.ID()] {
			return fmt.Errorf("target row %d appears twice", t.Row)
		}
		rows[t.Row], ids[t.ID()] = true, true
		if len(t.FirstPartyModules) == 0 || len(t.GoMod) != len(t.FirstPartyModules) {
			return fmt.Errorf("target %s: one go.mod location per expected module", t.ID())
		}
		if _, err := expectedTarget(t, *r); err != nil {
			return fmt.Errorf("target %s: %v", t.ID(), err)
		}
	}
	for _, r := range m.Repositories {
		found := false
		for _, t := range m.Targets {
			found = found || t.Repository == r.Name
		}
		if !found {
			return fmt.Errorf("repository %s has no target", r.Name)
		}
	}
	return nil
}

func (m *Manifest) repo(name string) *Repository {
	for i := range m.Repositories {
		if m.Repositories[i].Name == name {
			return &m.Repositories[i]
		}
	}
	return nil
}

func (m *Manifest) target(id string) (Target, bool) {
	for _, t := range m.Targets {
		if t.ID() == id {
			return t, true
		}
	}
	return Target{}, false
}

// analysisRoot is §2.2's analysis root, repository-relative: the directory
// holding go.work when a workspace is in effect, otherwise the main module's
// root. The registered workspaces (etcd, rook) are root go.work files.
func analysisRoot(gomod []string, ctx Context) (string, error) {
	if len(ctx.Workspace) > 0 {
		return ".", nil
	}
	if len(gomod) != 1 {
		return "", errors.New("without a workspace a target has one main module")
	}
	return path.Dir(gomod[0]), nil
}

// renderTarget is §9.4's `target` for relative filesystem patterns typed in
// workdir: each re-based to the analysis root as `./` and the cleaned
// relative path, `.` for the root itself, then sorted and deduplicated.
func renderTarget(workdir, root string, patterns []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, p := range patterns {
		if p != "." && !strings.HasPrefix(p, "./") {
			return nil, fmt.Errorf("pattern %q is not a ./-relative filesystem pattern", p)
		}
		full := path.Clean(path.Join(workdir, p))
		var rel string
		switch {
		case root == ".":
			rel = full
		case full == root:
			rel = "."
		case strings.HasPrefix(full, root+"/"):
			rel = strings.TrimPrefix(full, root+"/")
		default:
			return nil, fmt.Errorf("pattern %q in %q lies outside the analysis root %q", p, workdir, root)
		}
		if strings.HasPrefix(rel, "../") || rel == ".." {
			return nil, fmt.Errorf("pattern %q climbs out of the repository", p)
		}
		r := "."
		if rel != "." {
			r = "./" + rel
		}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out, nil
}

// expectedTarget is the `target` a document for t must carry.
func expectedTarget(t Target, r Repository) ([]string, error) {
	root, err := analysisRoot(t.GoMod, r.Context)
	if err != nil {
		return nil, err
	}
	return renderTarget(t.Workdir, root, []string{t.Pattern})
}

// aggregateModules is the aggregate's expected first-party set: the
// repository's in-scope modules, which are its targets' expected modules.
func (m *Manifest) aggregateModules(repo string) []string {
	set := map[string]bool{}
	for _, t := range m.Targets {
		if t.Repository == repo {
			for _, mod := range t.FirstPartyModules {
				set[mod] = true
			}
		}
	}
	return sortedKeys(set)
}

// expectedAggregateTarget is the `target` the aggregate document must carry.
func expectedAggregateTarget(r Repository) ([]string, error) {
	root := "."
	if len(r.Context.Workspace) == 0 {
		root = r.Aggregate.Workdir
	}
	return renderTarget(r.Aggregate.Workdir, root, r.Aggregate.Patterns)
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
