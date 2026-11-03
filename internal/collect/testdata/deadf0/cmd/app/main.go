// ADR-0008 AC1's deadf0 graph, with K = 6: F0-respecting pruning for
// `who --all-paths`.
//
//	cmd/app -> corp.example/r, example.com/df/f
//	f -> corp.example/s -> corp.example/y
//	r -> y, r/a1, r/b1
//	r/ai, r/bi -> r/ji              (i = 1..6)
//	r/ji -> r/a(i+1), r/b(i+1)      (i < 6)
//	r/j6 -> example.com/df/f        (first-party, in F0)
//
// F0 is {cmd/app, f}. Every route from the 18 diamond nodes to y crosses f,
// so none of them can reach y without entering F0: the subject's co-reachable
// set is {r, s, y}, and enumeration reads the imports of r and s only. A
// search pruned by plain reachability would expand the diamond, whose routes
// to r/j6 number 2^6.
package main

import (
	_ "corp.example/r"
	_ "example.com/df/f"
)

func main() {}
