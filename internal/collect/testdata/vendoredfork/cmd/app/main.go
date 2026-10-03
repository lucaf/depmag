// vendoredfork is §11's "local replace to a vendored fork": a replace
// directive pointing at a directory inside the repository that holds a copy
// of a third-party module (owner's ruling of 2026-09-26: Q4f). The copy keeps
// its upstream path, github.com/upstream/lib, and the requirement keeps a
// real upstream version, v1.4.0, so a classifier deciding by path or version
// would call it external; it is local, and listed as unclassified. go 1.24
// with no vendor/ directory: module mode, the replacement read from the tree.
package main

import "github.com/upstream/lib"

func main() { lib.Do() }
