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
// while corp.example/a and corp.example/h ARE fully removed. This is the
// fixture that separates counting a module's packages over R_A (the trap:
// R_A = {a, y/p1, h} contains only ONE of y's two packages, so that reading
// reports y's PackagesBefore as 1 and FullyRemoved as true) from counting
// them over the target's before/after (§3.2), which is what §3.5 actually
// defines. testdata/sharedmodule shares this graph's A/B/Y shape without the
// H edge and without the resulting partial retention, so it cannot
// distinguish the two readings: on it every module either root reaches is
// either entirely lost or entirely retained.
package main

import (
	"corp.example/a"
	"corp.example/b"
)

func main() { a.F(); b.F() }
