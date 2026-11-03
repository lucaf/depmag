// ADR-0008 AC1's amended diamond: backward reconvergence at different depths
// for `who --all-paths`.
//
//	cmd/app -> corp.example/a
//	a -> a/b, a/c, a/d
//	a/b, a/c -> a/d
//	a/d -> corp.example/y
//
// Walking back from y, a is reached at depth 2 through the direct edge
// a -> a/d and at depth 3 through a/b and through a/c: three backward routes
// at two depths, so a walk without processed-node tracking would process a's
// reverse adjacency three times, and one that removes duplicates within a
// depth only, twice. The one owner, a, has three paths, the shortest
// [a, a/d, y].
package main

import _ "corp.example/a"

func main() {}
