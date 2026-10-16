package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

// Rule is one assertion as §8 states it, `{ class, pattern }`.
type Rule struct {
	Class   string `json:"class"`
	Pattern string `json:"pattern"`
}

// ConfigSource is §8's ConfigSource.
type ConfigSource struct {
	Kind  string `json:"kind"`
	Owner string `json:"owner,omitempty"`
}

// DocConfig is a document's `config` (§8's ConfigRef).
type DocConfig struct {
	Sources       []ConfigSource `json:"sources"`
	Path          string         `json:"path,omitempty"`
	Digest        string         `json:"digest"`
	DeclaredRules []Rule         `json:"declared_rules"`
}

// DocModule is a module record (§8.4).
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

// DocRoot is one `surface.roots` row, reduced to what the runner reads.
type DocRoot struct {
	Root              string   `json:"root"`
	ReachablePackages []string `json:"reachable_packages"`
	RetainedViaLocal  []string `json:"retained_via_local"`
}

// Document is a `depmag surface --json` document, decoded here rather than
// with the analyzer's types so that the runner checks what was written, not
// what the code that wrote it meant. Only the fields the runner reads are
// kept; the raw bytes stay in the evidence store.
type Document struct {
	Target            []string
	Context           map[string]json.RawMessage
	Config            *DocConfig
	AppliedRules      []Rule
	Findings          json.RawMessage
	FirstPartyModules []string
	MatchedPackages   []string
	Modules           []DocModule
	OwnershipComplete bool
	UnresolvedLocal   []string
	Ownerless         int
	ExternalModules   int
	Roots             []DocRoot
}

// contextKeys is every key §8.4's `effective_context` carries in this
// schema version. A document with another key set is refused: an unknown
// key may be a graph-affecting input the registration does not fix.
var contextKeys = []string{
	"goos", "goarch", "cgo", "tags", "module_mode", "modfile", "overlay",
	"workspace", "tests", "toolchain", "declared_go", "declared_toolchain",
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
	Findings                  json.RawMessage `json:"findings"`
	MatchedPackages           *[]string       `json:"matched_packages"`
	FirstPartyModules         *[]string       `json:"first_party_modules"`
	Modules                   *[]DocModule    `json:"modules"`
	OwnershipComplete         *bool           `json:"ownership_complete"`
	UnresolvedLocalBoundaries *[]string       `json:"unresolved_local_boundaries"`
	OwnerlessExternalPackages *int            `json:"ownerless_external_packages"`
	Surface                   *struct {
		ExternalModules *int `json:"external_modules"`
		Roots           *[]struct {
			Root              *string   `json:"root"`
			ReachablePackages *[]string `json:"reachable_packages"`
			RetainedViaLocal  *[]string `json:"retained_via_local"`
		} `json:"roots"`
	} `json:"surface"`
}

// parseDocument decodes one complete surface document. Every field it reads
// must be present: §8.4 emits every list, `[]` when empty, so an absent one
// means the bytes are not what they claim to be.
func parseDocument(b []byte) (*Document, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	var raw rawDoc
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("not a JSON document: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("more than one JSON value")
	}
	switch {
	case raw.SchemaVersion == nil || *raw.SchemaVersion != 1:
		return nil, errors.New("schema_version is not 1")
	case raw.Surface == nil || raw.Surface.Roots == nil || raw.Surface.ExternalModules == nil:
		return nil, errors.New("no surface payload with roots and external_modules")
	case raw.Target == nil || len(*raw.Target) == 0:
		return nil, errors.New("no target")
	case raw.EffectiveContext == nil:
		return nil, errors.New("no effective_context")
	case raw.Classification == nil || raw.Classification.AppliedRules == nil:
		return nil, errors.New("no classification.applied_rules")
	case raw.FirstPartyModules == nil || raw.MatchedPackages == nil || raw.Modules == nil:
		return nil, errors.New("no first_party_modules, matched_packages or modules")
	case raw.OwnershipComplete == nil || raw.UnresolvedLocalBoundaries == nil || raw.OwnerlessExternalPackages == nil:
		return nil, errors.New("no ownership_complete, unresolved_local_boundaries or ownerless_external_packages")
	case len(raw.Findings) == 0 || string(raw.Findings) == "null":
		return nil, errors.New("no findings")
	}
	ctx := *raw.EffectiveContext
	// gate:R14 effective_context has exactly schema version 1's keys.
	if len(ctx) != len(contextKeys) {
		return nil, fmt.Errorf("effective_context has %d keys; schema version 1 has %d", len(ctx), len(contextKeys))
	}
	for _, k := range contextKeys {
		if _, ok := ctx[k]; !ok {
			return nil, fmt.Errorf("effective_context has no %s", k)
		}
	}
	d := &Document{
		Target:            *raw.Target,
		Context:           ctx,
		AppliedRules:      *raw.Classification.AppliedRules,
		Findings:          raw.Findings,
		FirstPartyModules: *raw.FirstPartyModules,
		MatchedPackages:   *raw.MatchedPackages,
		Modules:           *raw.Modules,
		OwnershipComplete: *raw.OwnershipComplete,
		UnresolvedLocal:   *raw.UnresolvedLocalBoundaries,
		Ownerless:         *raw.OwnerlessExternalPackages,
		ExternalModules:   *raw.Surface.ExternalModules,
	}
	if c := raw.Config; c != nil {
		if c.Digest == nil || !sha256Re.MatchString(*c.Digest) || c.Sources == nil || len(*c.Sources) == 0 || c.DeclaredRules == nil {
			return nil, errors.New("config lacks sources, a sha256 digest or declared_rules")
		}
		d.Config = &DocConfig{Sources: *c.Sources, Path: c.Path, Digest: *c.Digest, DeclaredRules: *c.DeclaredRules}
	}
	seen := map[string]bool{}
	for i, row := range *raw.Surface.Roots {
		if row.Root == nil || *row.Root == "" || row.ReachablePackages == nil || row.RetainedViaLocal == nil {
			return nil, fmt.Errorf("surface.roots[%d] lacks root, reachable_packages or retained_via_local", i)
		}
		if seen[*row.Root] {
			return nil, fmt.Errorf("root %s has more than one row", *row.Root)
		}
		seen[*row.Root] = true
		d.Roots = append(d.Roots, DocRoot{*row.Root, *row.ReachablePackages, *row.RetainedViaLocal})
	}
	return d, nil
}

// externalPackages is the target's external package count as §8.4 defines
// it: "the distinct packages of the rows' `reachable_packages` plus
// `ownerless_external_packages`".
func (d *Document) externalPackages() int {
	set := map[string]bool{}
	for _, r := range d.Roots {
		for _, p := range r.ReachablePackages {
			set[p] = true
		}
	}
	return len(set) + d.Ownerless
}

// retainingLocal is the roots with a non-empty S_X^local, in root order.
func (d *Document) retainingLocal() []string {
	var out []string
	for _, r := range d.Roots {
		if len(r.RetainedViaLocal) > 0 {
			out = append(out, r.Root)
		}
	}
	sort.Strings(out)
	return out
}

// localModules is the modules classified `local`, in module order.
func (d *Document) localModules() []DocModule {
	var out []DocModule
	for _, m := range d.Modules {
		if m.Class == "local" {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Module < out[j].Module })
	return out
}
