package model

import (
	"strings"
	"testing"
)

// §4.8's origins against the sets they are about (ADR-0016): each assertion
// holds of a consistent answer, and fails on the nearest one that is not.
func TestAttributionAssertOrigins(t *testing.T) {
	good := func() Attribution {
		return Attribution{
			OwnerlessPackages:         []PackageID{"p"},
			UnresolvedLocalBoundaries: []ModuleID{"l"},
			OwnerlessOrigins:          []Origin{{OriginLocal, "l"}, {OriginMatched, "l"}, {OriginStandard, "testing"}},
			Roots: []RootAttribution{
				{Module: "a", RetainedViaLocal: []PackageID{"q"}, RetainedOrigins: []Origin{{OriginStandard, "testing"}}},
				{Module: "b"},
			},
		}
	}
	if err := good().AssertOrigins(); err != nil {
		t.Fatalf("a consistent attribution: %v", err)
	}
	for name, change := range map[string]func(*Attribution){
		"an ownerless package without an origin": func(a *Attribution) { a.OwnerlessOrigins, a.UnresolvedLocalBoundaries = nil, nil },
		"an origin without an ownerless package": func(a *Attribution) { a.OwnerlessPackages = nil },
		"a boundary that is no origin":           func(a *Attribution) { a.UnresolvedLocalBoundaries = []ModuleID{"l", "m"} },
		"a local origin that is no boundary":     func(a *Attribution) { a.UnresolvedLocalBoundaries = nil },
		"an origin of no known kind":             func(a *Attribution) { a.OwnerlessOrigins[2].Kind = "" },
		"a retained package without an origin":   func(a *Attribution) { a.Roots[0].RetainedOrigins = nil },
		"an origin of nothing retained":          func(a *Attribution) { a.Roots[1].RetainedOrigins = []Origin{{OriginLocal, "l"}} },
		"a row's origin of no known kind":        func(a *Attribution) { a.Roots[0].RetainedOrigins[0].Kind = "module" },
	} {
		a := good()
		change(&a)
		if err := a.AssertOrigins(); err == nil || !strings.Contains(err.Error(), "internal invariant violated") {
			t.Errorf("%s: AssertOrigins = %v, want an internal error", name, err)
		}
	}
}

func TestOwnershipResultAssertsItsOrigins(t *testing.T) {
	good := func() OwnershipResult {
		return OwnershipResult{Subject: "p", SubjectKind: SubjectPackage, DistinctPackages: []PackageID{"p"},
			UnresolvedBoundaries: []ModuleID{"l"}, UnownedPathOrigins: []Origin{{OriginLocal, "l"}, {OriginStandard, "testing"}}}
	}
	if err := good().Assert(); err != nil {
		t.Fatalf("a consistent answer: %v", err)
	}
	for name, change := range map[string]func(*OwnershipResult){
		"an unowned path without an origin": func(r *OwnershipResult) { r.UnownedPathOrigins, r.UnresolvedBoundaries = nil, nil },
		"a boundary that is no origin":      func(r *OwnershipResult) { r.UnownedPathOrigins = r.UnownedPathOrigins[1:] },
		"an origin of no known kind":        func(r *OwnershipResult) { r.UnownedPathOrigins[1].Kind = "" },
		"an origin of a root-owned subject": func(r *OwnershipResult) {
			r.Complete, r.UnresolvedBoundaries = true, nil
			r.Owners = []OwnerResult{{Root: "p", SubjectPackagesReached: 1, ShortestPath: []PackageID{"p"}}}
			r.UnownedPathOrigins = []Origin{{OriginStandard, "testing"}}
		},
	} {
		r := good()
		change(&r)
		if err := r.Assert(); err == nil || !strings.Contains(err.Error(), "internal invariant violated") {
			t.Errorf("%s: Assert = %v, want an internal error", name, err)
		}
	}
}
