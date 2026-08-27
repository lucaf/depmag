// Package model holds the analysed graph.
//
// The package import graph is authoritative (spec §3.1): targets are package
// graphs, and module figures are aggregations computed over reachable packages
// afterwards. Nothing here carries a machine-local path; those are removed at
// the collection boundary (§9.4).
package model

import "sort"

// PackageID identifies a package node.
//
// The Go command's ImportPath is used directly, which keeps the synthetic
// variants a test-aware load produces - "p", "p [p.test]", "p_test [p.test]" -
// as distinct nodes. They carry different import edges, so merging them during
// analysis would either inject test imports into the runtime graph or erase
// test-only routes (§10.2). Merging belongs at the reporting boundary.
type PackageID string

// ModuleID identifies a module. Path alone, not path@version: within one
// analysis the Go command has already selected one version per path.
type ModuleID string

// Graph is the adjacency of the package import graph.
type Graph map[PackageID][]PackageID

// Package is one node.
type Package struct {
	ID       PackageID   `json:"id"`
	Path     string      `json:"path"`
	Name     string      `json:"name,omitempty"`
	Standard bool        `json:"standard"`
	Module   ModuleID    `json:"module,omitempty"`
	Imports  []PackageID `json:"imports,omitempty"`

	// ForTest names the package under test for a synthetic test variant. It is
	// the structured signal for classifying those nodes; the bracketed display
	// form is never parsed (§10.3).
	ForTest string `json:"for_test,omitempty"`

	// Errors the Go command reported for this package. Recorded rather than
	// discarded: a package that failed to load is a fact about the analysis.
	Errors []string `json:"errors,omitempty"`
}

// Module is a module contributing at least one reachable package.
type Module struct {
	ID        ModuleID     `json:"id"`
	Path      string       `json:"path"`
	Version   string       `json:"version,omitempty"`
	Main      bool         `json:"main,omitempty"`
	GoVersion string       `json:"go_version,omitempty"`
	Replace   *Replacement `json:"replace,omitempty"`
}

// Replacement records a replace directive without leaking a local path.
//
// A target inside the analysis root is shown relative to it, which is stable
// across machines. A target outside it carries no path at all in canonical
// output (§9.4).
type Replacement struct {
	Path     string `json:"path,omitempty"`
	Version  string `json:"version,omitempty"`
	RelDir   string `json:"rel_dir,omitempty"`
	External bool   `json:"external_local,omitempty"`
}

// Counts are derived, and deliberately avoid naming anything this milestone
// cannot yet determine. "Module-associated" is not "external": distinguishing
// third-party from first-party needs ownership classification, and "direct"
// needs the first-party closure and root derivation. Both are later work.
type Counts struct {
	Packages         int `json:"packages_reachable"`
	ModulePackages   int `json:"packages_with_module"`
	Modules          int `json:"modules_represented"`
	StandardPackages int `json:"packages_standard_library"`
}

// ConfigRef identifies the selected ownership configuration (spec §4.6, §8).
//
// A nil *ConfigRef means no configuration was selected. That is distinct from
// an empty one: an empty file asserts nothing, whereas no file was never
// consulted.
type ConfigRef struct {
	// Sources is non-empty and ordered: workspace, then module origins by
	// module path, then explicit. One file can be reached by several origins -
	// a go.work containing `use .` makes the analysis root and a module root
	// one directory - and deduplication collapses candidate paths, not
	// provenance.
	Sources []ConfigSource `json:"sources"`

	// Path is relative to the analysis root, and is omitted entirely when the
	// file lies outside it. Never absolute (§9.4).
	Path string `json:"path,omitempty"`

	// Digest is the full sha256 of the bytes read, lower-case hex.
	Digest string `json:"digest"`

	// DeclaredRules are the assertions the file states, in file order. What
	// actually classified a module is applied_rules, which classification
	// produces; discovery has not consulted the graph.
	DeclaredRules []OwnershipRule `json:"declared_rules,omitempty"`
}

// ConfigSource is one origin a configuration was reached by.
type ConfigSource struct {
	Kind  string   `json:"kind"`            // workspace | module | explicit
	Owner ModuleID `json:"owner,omitempty"` // set only when Kind is module
}

// OwnershipRule is one assertion as the file states it.
type OwnershipRule struct {
	Class   string `json:"class"` // first_party | external
	Pattern string `json:"pattern"`
}

// SortIDs orders identifiers so serialisation is deterministic.
func SortIDs[T ~string](ids []T) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}
