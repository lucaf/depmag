// Spec §11.4's shared-owner fixture:
//
//	A -> Y/p1
//	B -> Y/p2
//
// Two direct roots reach two DIFFERENT packages of one module Y, so the
// module is co-owned while every one of its packages has ownership
// cardinality exactly 1. testdata/sharedowner is a different graph - there
// both roots reach the SAME package - and §11.4's expected
// "Y reachable packages: 2 (A reaches 1, B reaches 1)" is not reproducible on
// it.
package main

import (
	"corp.example/a"
	"corp.example/b"
)

func main() { a.F(); b.F() }
