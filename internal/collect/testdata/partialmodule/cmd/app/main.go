// Spec §11.3's partial-module fixture, extended with the one edge
// testdata/sharedmodule lacks (MILESTONE-0007 follow-up 1):
//
//	root A -> M/p1
//	root B -> M/p2
//	M/p1  -> H
//
// realised as:
//
//	cmd/app -> corp.example/a -> corp.example/y/p1 -> corp.example/h
//	cmd/app -> corp.example/b -> corp.example/y/p2
//
// so M = corp.example/y and H = corp.example/h. F0 = {cmd/app}; direct roots
// are {corp.example/a, corp.example/b} - y and h are NOT roots, since no
// entry edge has a tail in F0 that lands in either of them directly.
//
// impact(A) cuts only cmd/app -> a. y/p1 and h become unreachable but y/p2
// survives through B, so corp.example/y is AFFECTED but not FULLY REMOVED,
// while corp.example/a and corp.example/h ARE fully removed. Counting a
// module's packages over R_A instead of over the target's before/after
// (§3.2) - the trap §3.5 actually rules out - would misreport corp.example/y
// here: R_A = {a, y/p1, h} contains only ONE of y's two packages, so that
// reading gives y's PackagesBefore as 1 and FullyRemoved as true.
//
// testdata/sharedmodule shares this graph's A/B/Y shape without the H edge,
// and measured the SAME way - impact(A) there also leaves corp.example/y/p2
// reachable through B, so y's PackagesBefore/PackagesAfter are 2/1 there too,
// not 0/1 or 1/0 - so it already distinguishes the two readings on that one
// module; TestSharedModuleFixtureSplitsOneModuleAcrossTwoRoots simply asserts
// nothing about Modules, AffectedModules() or FullyRemovedModules(), since it
// predates step 9. What this fixture adds beyond sharedmodule is §11.3's own
// geometry, asserted by name, and corp.example/h: a module downstream of a
// direct root that impact(A) genuinely removes in full, which is the
// FullyRemoved positive control no module of sharedmodule provides -
// sharedmodule's own fully-removed modules under impact(A) and impact(B) are
// corp.example/a and corp.example/b, the roots themselves, not a module
// beyond them.
package main

import (
	"corp.example/a"
	"corp.example/b"
)

func main() { a.F(); b.F() }
