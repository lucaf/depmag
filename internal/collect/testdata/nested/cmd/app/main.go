// ADR-0008 AC6's nested-head graph: two heads of one owner, one on the
// other's path, for `who --all-paths`.
//
//	cmd/app -> corp.example/r, corp.example/r/a
//	r -> r/a
//	r/a -> corp.example/y
//
// r's heads are r and r/a. Its paths are [r/a, y] and [r, r/a, y], in that
// order: fewer package paths first, although r sorts before r/a. Reaching the
// head r/a from r does not end the route there.
package main

import (
	_ "corp.example/r"
	_ "corp.example/r/a"
)

func main() {}
