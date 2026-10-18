package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"time"
)

// The runner's records are decoded with their field names written out here
// and unknown fields refused, so a record whose names changed fails to parse
// rather than parsing to zero values. TestRunnerFieldNamesMatchTheRunner holds
// these names to the json tags in internal/corpusownership, which wrote the
// archive; TestDocumentFieldNamesAreTheSpecifications holds the document's to
// §8. Reused from candidate/corpus-report at e6793a69 after inspection.

// Manifest is the runner's manifest.json, decoded strictly. The committed
// internal/corpusownership/manifest.json is the registration's machine form
// (CORPUS-REPORT-PLAN.md §9, Q1); every archived session's copy must hash to
// it (reconcile.go, check 1).
type Manifest struct {
	ManifestVersion int          `json:"manifest_version"`
	Image           string       `json:"image"`
	Platform        string       `json:"platform"`
	ContainerEnv    []string     `json:"container_env"`
	Repositories    []Repository `json:"repositories"`
	Targets         []Target     `json:"targets"`
}

// Repository is the manifest's Repository. The evidence fields are kept raw:
// the report reads only what it reconciles.
type Repository struct {
	Name                string          `json:"name"`
	Pin                 string          `json:"pin"`
	Class               string          `json:"class"`
	RegistrationSection string          `json:"registration_section"`
	Context             json.RawMessage `json:"context"`
	DisposableCopy      json.RawMessage `json:"disposable_copy,omitempty"`
	Aggregate           *struct {
		Workdir          string          `json:"workdir"`
		Patterns         []string        `json:"patterns"`
		CoverageEvidence json.RawMessage `json:"coverage_evidence"`
	} `json:"aggregate,omitempty"`
	AggregateException string          `json:"aggregate_exception,omitempty"`
	OwnershipRuling    json.RawMessage `json:"ownership_ruling,omitempty"`
}

// Target is the manifest's Target.
type Target struct {
	Row               int      `json:"row"`
	Repository        string   `json:"repository"`
	Workdir           string   `json:"workdir"`
	Pattern           string   `json:"pattern"`
	FirstPartyModules []string `json:"first_party_modules"`
	GoMod             []string `json:"gomod"`
}

func (t Target) ID() string { return fmt.Sprintf("%s-%02d", t.Repository, t.Row) }

// ToolIdentity is the runner's ToolIdentity.
type ToolIdentity struct {
	Path      string `json:"archived_path"`
	SHA256    string `json:"sha256"`
	MainPath  string `json:"main_path"`
	GoVersion string `json:"go_version"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	Revision  string `json:"vcs_revision"`
	Modified  string `json:"vcs_modified"`
}

// CheckoutState is the runner's CheckoutState.
type CheckoutState struct {
	Head        string `json:"head"`
	Status      string `json:"status_porcelain_ignored"`
	GitExitHead int    `json:"git_exit_head"`
	GitExitStat int    `json:"git_exit_status"`
	OK          bool   `json:"ok"`
}

// CopyIntegrity is the runner's CopyIntegrity.
type CopyIntegrity struct {
	Before map[string]string `json:"before"`
	After  map[string]string `json:"after"`
	OK     bool              `json:"ok"`
	Why    string            `json:"why,omitempty"`
}

// DiscoveredConfig is the runner's DiscoveredConfig.
type DiscoveredConfig struct {
	Locator  string `json:"locator"`
	RepoPath string `json:"repo_path"`
	SHA256   string `json:"sha256,omitempty"`
	Mode     string `json:"mode"`
}

// Attempt is attempt.json.
type Attempt struct {
	ID                  string             `json:"id"`
	Kind                string             `json:"kind"`
	Subject             string             `json:"subject"`
	Session             string             `json:"session"`
	ManifestSHA256      string             `json:"manifest_sha256"`
	Purpose             string             `json:"purpose"`
	Reason              string             `json:"reason,omitempty"`
	Previous            []string           `json:"previous_attempts"`
	AcquisitionEvidence string             `json:"acquisition_evidence,omitempty"`
	Config              string             `json:"config"`
	Discovered          []DiscoveredConfig `json:"discovered_configuration"`
	Tool                ToolIdentity       `json:"depmag"`
	Argv                []string           `json:"argv"`
	Started             time.Time          `json:"started_utc"`
	Ended               time.Time          `json:"ended_utc"`
	Exit                int                `json:"exit"`
	StartError          string             `json:"start_error,omitempty"`
	Before              CheckoutState      `json:"checkout_before"`
	After               CheckoutState      `json:"checkout_after"`
	Copy                *CopyIntegrity     `json:"copy_integrity,omitempty"`
	Outcome             string             `json:"outcome"`
	Acquisition         string             `json:"acquisition"`
	CacheGapModules     []string           `json:"cache_gap_modules,omitempty"`
	ConfigDigestCheck   string             `json:"config_digest_check"`
}

// SessionStart is session.json.
type SessionStart struct {
	Stage          string       `json:"stage"`
	Args           []string     `json:"args"`
	Started        time.Time    `json:"started_utc"`
	ManifestSHA256 string       `json:"manifest_sha256"`
	ManifestSource string       `json:"manifest_source"`
	RunnerSHA256   string       `json:"runner_sha256"`
	RunnerBuild    ToolIdentity `json:"runner_build"`
}

// SessionEnd is session-end.json. Its result's shape depends on the stage and
// is kept raw.
type SessionEnd struct {
	Ended   time.Time `json:"ended_utc"`
	Summary struct {
		Error  string          `json:"error"`
		Result json.RawMessage `json:"result"`
	} `json:"summary"`
}

// Rule is §8's `{ class, pattern }`.
type Rule struct {
	Class   string `json:"class"`
	Pattern string `json:"pattern"`
}

// ConfigSource is §8's ConfigSource.
type ConfigSource struct {
	Kind  string `json:"kind"`
	Owner string `json:"owner,omitempty"`
}

// DocModule is a module record as the runner keeps it in an observation:
// of `replace`, only `rel_dir` and `path_withheld`. A document's module
// record decodes into the same projection, so the two compare.
type DocModule struct {
	Module    string `json:"module"`
	Class     string `json:"class"`
	DecidedBy string `json:"decided_by"`
	Rules     []Rule `json:"rules,omitempty"`
	Replace   *struct {
		RelDir       *string `json:"rel_dir"`
		PathWithheld *bool   `json:"path_withheld"`
	} `json:"replace"`
}

// ConfigID is the runner's ConfigID.
type ConfigID struct {
	Sources      []ConfigSource `json:"sources"`
	Path         string         `json:"path,omitempty"`
	Digest       string         `json:"digest"`
	VerifiedFrom string         `json:"verified_from"`
}

// Observation is the runner's §14.4 Observation.
type Observation struct {
	Repository          string          `json:"repository"`
	RepositoryKind      string          `json:"repository_kind"`
	RegistrationSection string          `json:"registration_section"`
	Target              []string        `json:"target"`
	OwnershipAssertions []string        `json:"ownership_assertions"`
	OwnershipComplete   bool            `json:"ownership_complete"`
	EffectiveContext    json.RawMessage `json:"effective_context"`
	ExternalPackages    int             `json:"external_packages"`
	ExternalModules     int             `json:"external_modules"`
	DirectRoots         int             `json:"direct_roots"`
	Configured          bool            `json:"configured"`
	Configuration       *ConfigID       `json:"configuration"`
	DeclaredRules       []Rule          `json:"declared_rules"`
	AppliedRules        []Rule          `json:"applied_rules"`
	AssertedBy          []DocModule     `json:"modules_decided_by_assertion"`
	RetainingViaLocal   []string        `json:"roots_retaining_via_local"`
	IdentityChecked     bool            `json:"section_3_4_identity_checked"`
}

// Finding is the runner's admission Finding.
type Finding struct {
	Gate string `json:"gate"`
	Why  string `json:"why"`
}

// Exclusion is the runner's Exclusion.
type Exclusion struct {
	Target  string `json:"target"`
	Attempt string `json:"attempt"`
	Reason  string `json:"reason"`
	Owner   string `json:"decided_by"`
	Date    string `json:"date"`
}

// Admission is one entry of admission.json.
type Admission struct {
	Target      string       `json:"target"`
	Attempt     string       `json:"attempt"`
	Earlier     []string     `json:"earlier_attempts"`
	Status      string       `json:"status"`
	Findings    []Finding    `json:"findings"`
	Exclusion   *Exclusion   `json:"exclusion,omitempty"`
	Observation *Observation `json:"observation,omitempty"`
}

// AggregateStatus is the runner's AggregateStatus.
type AggregateStatus struct {
	Repository        string   `json:"repository"`
	Config            string   `json:"config"`
	Attempt           string   `json:"attempt,omitempty"`
	Status            string   `json:"status"`
	Acquisition       string   `json:"acquisition,omitempty"`
	CacheGap          []string `json:"cache_gap_modules,omitempty"`
	Why               string   `json:"why,omitempty"`
	OwnershipComplete *bool    `json:"ownership_complete,omitempty"`
	RetainingViaLocal []string `json:"roots_retaining_via_local,omitempty"`
	ExternalPackages  *int     `json:"external_packages,omitempty"`
}

// Comparison is one entry of comparisons.json.
type Comparison struct {
	Target    string          `json:"target"`
	Admission string          `json:"admission"`
	Aggregate AggregateStatus `json:"aggregate"`
	Outcome   string          `json:"outcome"`
	Record    string          `json:"record,omitempty"`
	Exit      *int            `json:"scopecheck_exit,omitempty"`
	Warnings  []string        `json:"scopecheck_warnings,omitempty"`
	Ratio     string          `json:"ratio"`
}

// CheckerRun is a comparison record's comparison.json, written by the
// runner's compareTarget as a map; its keys are listed there.
type CheckerRun struct {
	Argv             []string     `json:"argv"`
	Started          time.Time    `json:"started_utc"`
	Ended            time.Time    `json:"ended_utc"`
	TargetAttempt    string       `json:"target_attempt"`
	AggregateAttempt string       `json:"aggregate_attempt"`
	Scopecheck       ToolIdentity `json:"scopecheck"`
	Outcome          string       `json:"outcome"`
	Written          time.Time    `json:"written_utc"`
}

// ConfigRecord is configs/<sha256>/record.json.
type ConfigRecord struct {
	Repository    string    `json:"repository"`
	SHA256        string    `json:"sha256"`
	Archived      time.Time `json:"archived_utc"`
	Session       string    `json:"session"`
	Origin        string    `json:"origin"`
	DeclaredRules []Rule    `json:"declared_rules"`
	EvidenceLines []string  `json:"evidence_verified_at_pin"`
}

// ConfigEvidence is configs/<sha256>/evidence.json, the file the owner gave
// `configure`.
type ConfigEvidence struct {
	Repository  string   `json:"repository"`
	Origin      string   `json:"origin"`
	TriggeredBy []string `json:"triggered_by"`
	Authority   string   `json:"authority"`
	Assertions  []struct {
		Class    string `json:"class"`
		Pattern  string `json:"pattern"`
		Evidence []struct {
			Path string `json:"path"`
			Line int    `json:"line"`
			Text string `json:"text"`
		} `json:"evidence"`
	} `json:"assertions"`
}

// strict decodes exactly one JSON value into v, refusing unknown fields. It
// is the shared decoder of every runner record.
func strict(b []byte, v any) error {
	if err := duplicateKeys(b); err != nil {
		return refuse("strict", "duplicate-key", "%v", err)
	}
	if err := exactKeys(b, reflect.TypeOf(v)); err != nil {
		return refuse("strict", "key-spelling", "%v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return refuse("strict", "decode", "%v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return refuse("strict", "trailing", "more than one JSON value")
	}
	return nil
}

// exactKeys refuses a key that is not spelled exactly as its field's name:
// encoding/json matches a key to a field without regard to case, so that
// {"TARGET": …}, or "target" beside "Target", would fill one field
// silently. Map keys are data and are not checked.
func exactKeys(b []byte, t reflect.Type) error {
	var raw any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil // the decoder reports a syntax error
	}
	return exactKeysOf(raw, t, "$", false)
}

// docKeys is exactKeys for a surface document, which carries fields the
// report does not read: an unknown key is left alone, but a key that is
// another spelling of a field the report reads is refused, since
// encoding/json would fill that field from it.
func docKeys(b []byte, t reflect.Type) error {
	var raw any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil
	}
	return exactKeysOf(raw, t, "$", true)
}

var rawMessageType = reflect.TypeOf(json.RawMessage{})

func exactKeysOf(v any, t reflect.Type, at string, unknownAllowed bool) error {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == rawMessageType {
		return nil
	}
	switch t.Kind() {
	case reflect.Struct:
		obj, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		fields := jsonFields(t)
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			ft, ok := fields[k]
			if !ok {
				if !unknownAllowed {
					return fmt.Errorf("%s: key %q is not a field's exact name", at, k)
				}
				for name := range fields {
					if strings.EqualFold(name, k) {
						return fmt.Errorf("%s: key %q is another spelling of %q", at, k, name)
					}
				}
				continue
			}
			if err := exactKeysOf(obj[k], ft, at+"."+k, unknownAllowed); err != nil {
				return err
			}
		}
	case reflect.Map:
		obj, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		for k, x := range obj {
			if err := exactKeysOf(x, t.Elem(), at+"["+k+"]", unknownAllowed); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		arr, ok := v.([]any)
		if !ok {
			return nil
		}
		for i, x := range arr {
			if err := exactKeysOf(x, t.Elem(), fmt.Sprintf("%s[%d]", at, i), unknownAllowed); err != nil {
				return err
			}
		}
	}
	return nil
}

// jsonFields are a struct's fields by the names encoding/json gives them.
func jsonFields(t reflect.Type) map[string]reflect.Type {
	out := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if f.Anonymous && name == "" {
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				for k, v := range jsonFields(ft) {
					out[k] = v
				}
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		out[name] = f.Type
	}
	return out
}

// duplicateKeys refuses a JSON value with an object that names one key
// twice, which encoding/json would decode silently, keeping the last.
func duplicateKeys(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	type frame struct {
		obj    bool
		keys   map[string]bool
		expect bool // in an object, the next string token is a key
	}
	var stack []*frame
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return nil // a syntax error is the decoder's to report
		}
		var top *frame
		if len(stack) > 0 {
			top = stack[len(stack)-1]
		}
		if d, ok := tok.(json.Delim); ok {
			switch d {
			case '{', '[':
				if top != nil && top.obj {
					top.expect = true
				}
				stack = append(stack, &frame{obj: d == '{', keys: map[string]bool{}, expect: d == '{'})
			case '}', ']':
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if top != nil && top.obj {
			if top.expect {
				k, _ := tok.(string)
				if top.keys[k] {
					return fmt.Errorf("an object names key %q twice", k)
				}
				top.keys[k] = true
				top.expect = false
			} else {
				top.expect = true
			}
		}
	}
}

// Doc is a `depmag surface --json` document reduced to what the report reads.
// Every field read must be present: §8.4 emits every list, `[]` when empty.
type Doc struct {
	Target            []string
	Context           map[string]json.RawMessage
	Config            *DocConfig
	AppliedRules      []Rule
	UnmatchedRules    []Rule
	FirstPartyModules []string
	Modules           []DocModule
	OwnershipComplete bool
	UnresolvedLocal   []string
	Ownerless         int
	ExternalModules   int
	// Module is each surface.packages record's module by its path, "" for a
	// standard or module-less package.
	Module map[string]string
	Roots  []DocRoot
}

// DocConfig is a document's `config`.
type DocConfig struct {
	Sources       []ConfigSource
	Path          string
	Digest        string
	DeclaredRules []Rule
}

// DocRoot is one `surface.roots` row, reduced.
type DocRoot struct {
	Root             string
	Reachable        []string
	RetainedByRoot   []string
	RetainedViaLocal []string
}

type rawDoc struct {
	SchemaVersion    *int                        `json:"schema_version"`
	Target           *[]string                   `json:"target"`
	EffectiveContext *map[string]json.RawMessage `json:"effective_context"`
	Config           *struct {
		Sources       *[]ConfigSource `json:"sources"`
		Path          string          `json:"path"`
		Digest        *string         `json:"digest"`
		DeclaredRules *[]Rule         `json:"declared_rules"`
	} `json:"config"`
	Classification *struct {
		AppliedRules *[]Rule `json:"applied_rules"`
	} `json:"classification"`
	Findings *struct {
		UnmatchedRules *[]Rule `json:"unmatched_rules"`
	} `json:"findings"`
	FirstPartyModules         *[]string    `json:"first_party_modules"`
	Modules                   *[]DocModule `json:"modules"`
	OwnershipComplete         *bool        `json:"ownership_complete"`
	UnresolvedLocalBoundaries *[]string    `json:"unresolved_local_boundaries"`
	OwnerlessExternalPackages *int         `json:"ownerless_external_packages"`
	Surface                   *struct {
		ExternalModules *int `json:"external_modules"`
		Packages        *[]struct {
			Path   *string `json:"path"`
			Module *string `json:"module"`
		} `json:"packages"`
		Roots *[]struct {
			Root              *string   `json:"root"`
			ReachablePackages *[]string `json:"reachable_packages"`
			RetainedByRoot    *[]string `json:"retained_by_root"`
			RetainedViaLocal  *[]string `json:"retained_via_local"`
		} `json:"roots"`
	} `json:"surface"`
}

// parseDoc decodes one complete surface document. Each refusal is its own
// condition of check "document".
func parseDoc(b []byte) (*Doc, error) {
	if err := duplicateKeys(b); err != nil {
		return nil, refuse("document", "duplicate-key", "%v", err)
	}
	if err := docKeys(b, reflect.TypeOf(rawDoc{})); err != nil {
		return nil, refuse("document", "key-spelling", "%v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	var raw rawDoc
	if err := dec.Decode(&raw); err != nil {
		return nil, refuse("document", "json", "not a JSON document: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, refuse("document", "trailing", "more than one JSON value")
	}
	s := raw.Surface
	if raw.SchemaVersion == nil {
		return nil, refuse("document", "schema-missing", "no schema_version")
	}
	if *raw.SchemaVersion != 1 {
		return nil, refuse("document", "schema-version", "schema_version is %d, not 1", *raw.SchemaVersion)
	}
	if s == nil {
		return nil, refuse("document", "surface", "no surface payload")
	}
	if s.Roots == nil {
		return nil, refuse("document", "roots", "no surface.roots")
	}
	if s.ExternalModules == nil {
		return nil, refuse("document", "external-modules", "no surface.external_modules")
	}
	if s.Packages == nil {
		return nil, refuse("document", "packages", "no surface.packages")
	}
	if raw.Target == nil {
		return nil, refuse("document", "target-missing", "no target")
	}
	if len(*raw.Target) == 0 {
		return nil, refuse("document", "target-empty", "an empty target")
	}
	if raw.EffectiveContext == nil {
		return nil, refuse("document", "context", "no effective_context")
	}
	if raw.Classification == nil {
		return nil, refuse("document", "classification", "no classification")
	}
	if raw.Classification.AppliedRules == nil {
		return nil, refuse("document", "applied-rules", "no classification.applied_rules")
	}
	if raw.Findings == nil {
		return nil, refuse("document", "findings", "no findings")
	}
	if raw.Findings.UnmatchedRules == nil {
		return nil, refuse("document", "unmatched-rules", "no findings.unmatched_rules")
	}
	if raw.FirstPartyModules == nil {
		return nil, refuse("document", "first-party-modules", "no first_party_modules")
	}
	if raw.Modules == nil {
		return nil, refuse("document", "modules", "no modules")
	}
	if raw.OwnershipComplete == nil {
		return nil, refuse("document", "ownership-complete", "no ownership_complete")
	}
	if raw.UnresolvedLocalBoundaries == nil {
		return nil, refuse("document", "unresolved-local", "no unresolved_local_boundaries")
	}
	if raw.OwnerlessExternalPackages == nil {
		return nil, refuse("document", "ownerless", "no ownerless_external_packages")
	}
	if *raw.OwnerlessExternalPackages < 0 || *s.ExternalModules < 0 {
		return nil, refuse("document", "negative-count", "a negative count")
	}
	d := &Doc{
		Target: *raw.Target, Context: *raw.EffectiveContext,
		AppliedRules: *raw.Classification.AppliedRules, UnmatchedRules: *raw.Findings.UnmatchedRules,
		FirstPartyModules: *raw.FirstPartyModules, Modules: *raw.Modules,
		OwnershipComplete: *raw.OwnershipComplete, UnresolvedLocal: *raw.UnresolvedLocalBoundaries,
		Ownerless: *raw.OwnerlessExternalPackages, ExternalModules: *s.ExternalModules,
		Module: map[string]string{},
	}
	if c := raw.Config; c != nil {
		if c.Digest == nil {
			return nil, refuse("document", "config-digest", "config has no digest")
		}
		if c.Sources == nil {
			return nil, refuse("document", "config-sources", "config has no sources")
		}
		if c.DeclaredRules == nil {
			return nil, refuse("document", "config-declared", "config has no declared_rules")
		}
		d.Config = &DocConfig{Sources: *c.Sources, Path: c.Path, Digest: *c.Digest, DeclaredRules: *c.DeclaredRules}
	}
	for i, p := range *s.Packages {
		if p.Path == nil {
			return nil, refuse("document", "package-path", "surface.packages[%d] has no path", i)
		}
		m := ""
		if p.Module != nil {
			m = *p.Module
		}
		if prev, ok := d.Module[*p.Path]; ok && prev != m {
			return nil, refuse("document", "package-module", "package %s is in modules %s and %s", *p.Path, prev, m)
		}
		d.Module[*p.Path] = m
	}
	seen := map[string]bool{}
	for i, r := range *s.Roots {
		if r.Root == nil {
			return nil, refuse("document", "root-missing", "surface.roots[%d] has no root", i)
		}
		if *r.Root == "" {
			return nil, refuse("document", "root-empty", "surface.roots[%d] has an empty root", i)
		}
		if r.ReachablePackages == nil {
			return nil, refuse("document", "root-reachable", "surface.roots[%d] has no reachable_packages", i)
		}
		if r.RetainedByRoot == nil {
			return nil, refuse("document", "root-retained-by-root", "surface.roots[%d] has no retained_by_root", i)
		}
		if r.RetainedViaLocal == nil {
			return nil, refuse("document", "root-retained-via-local", "surface.roots[%d] has no retained_via_local", i)
		}
		if seen[*r.Root] {
			return nil, refuse("document", "root-duplicate", "root %s has more than one row", *r.Root)
		}
		for name, list := range map[string][]string{"reachable_packages": *r.ReachablePackages, "retained_by_root": *r.RetainedByRoot, "retained_via_local": *r.RetainedViaLocal} {
			if dup := firstDuplicate(list); dup != "" {
				return nil, refuse("document", "package-duplicate", "root %s lists %s twice in %s", *r.Root, dup, name)
			}
		}
		seen[*r.Root] = true
		d.Roots = append(d.Roots, DocRoot{*r.Root, *r.ReachablePackages, *r.RetainedByRoot, *r.RetainedViaLocal})
	}
	return d, nil
}

// firstDuplicate is the first element a list names twice, "" if none.
func firstDuplicate(xs []string) string {
	seen := map[string]bool{}
	for _, x := range xs {
		if seen[x] {
			return x
		}
		seen[x] = true
	}
	return ""
}

// ExternalPackages is §8.4's target external package count: "the distinct
// packages of the rows' `reachable_packages` plus
// `ownerless_external_packages`".
func (d *Doc) ExternalPackages() int {
	set := map[string]bool{}
	for _, r := range d.Roots {
		for _, p := range r.Reachable {
			set[p] = true
		}
	}
	return len(set) + d.Ownerless
}

// RetainingViaLocal is the roots with a non-empty S_X^local, sorted.
func (d *Doc) RetainingViaLocal() []string {
	out := []string{}
	for _, r := range d.Roots {
		if len(r.RetainedViaLocal) > 0 {
			out = append(out, r.Root)
		}
	}
	sort.Strings(out)
	return out
}

// Pairs is the per-root reachable_packages relation, as "root\tpackage".
func (d *Doc) Pairs() map[string]bool {
	out := map[string]bool{}
	for _, r := range d.Roots {
		for _, p := range r.Reachable {
			out[r.Root+"\t"+p] = true
		}
	}
	return out
}

// LocalModules counts the modules the document classifies `local`.
func (d *Doc) LocalModules() int {
	n := 0
	for _, m := range d.Modules {
		if m.Class == "local" {
			n++
		}
	}
	return n
}

// toolchain is the effective context's toolchain, unquoted.
func (d *Doc) toolchain() string {
	var s string
	_ = json.Unmarshal(d.Context["toolchain"], &s)
	return s
}

// assertionString is §14.4's `"<pattern> -> <class>"`.
func assertionString(r Rule) string { return r.Pattern + " -> " + r.Class }

// rulesString renders rules for a table cell, in their given order.
func rulesString(rs []Rule) string {
	parts := make([]string, 0, len(rs))
	for _, r := range rs {
		parts = append(parts, assertionString(r))
	}
	return strings.Join(parts, "; ")
}
