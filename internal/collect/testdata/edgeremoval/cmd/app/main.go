// Spec §11.1's edge-removal fixture, which the specification marks normative
// and says "must fail loudly":
//
//	first-party app
//	├── imports A/pkg
//	└── imports B/pkg
//	B/pkg imports A/pkg
//	A/pkg imports C/pkg
//
// impact(A) cuts only app -> A/pkg. A/pkg stays reachable through
// app -> B/pkg -> A/pkg, so lost_packages is exactly zero and
// root_still_reachable is true. A nonzero LOST here means the implementation
// deleted module nodes instead of cutting entry edges (§3.2).
package main

import (
	"corp.example/a"
	"corp.example/b"
)

func main() { a.F(); b.F() }
