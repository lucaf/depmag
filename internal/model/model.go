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
// An in-repository target is shown relative to the repository root, which is
// stable across machines. An out-of-repository target carries no path at all in
// canonical output (§9.4).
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

// SortIDs orders identifiers so serialisation is deterministic.
func SortIDs[T ~string](ids []T) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}
