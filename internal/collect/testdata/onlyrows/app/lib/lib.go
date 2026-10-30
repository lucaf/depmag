// `who --packages` rows under each test policy (ADR-0007), from the fixture
// review of its proposal:
//
//	lib      -> r -> m
//	lib_test -> a -> m/p3
//	lib_test -> c -> m/p1, m/p3
//	lib_test -> tools (local) -> m/p2
//
// Module corp.example/m has four packages with different owner sets: m
// {r}, m/p1 {c}, m/p2 none, m/p3 {a, c}. Under --tests=only m is a runtime
// package and the rows are m/p1, m/p2, m/p3, with r listed at count 0 and in
// no row; m/p2, ownerless, sits between owned rows.
package lib

import "corp.example/r"

func F() { r.F() }
