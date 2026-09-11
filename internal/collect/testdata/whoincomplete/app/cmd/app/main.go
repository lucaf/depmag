// Spec §4.8's "`who` under incomplete attribution" example, as a graph:
//
//	cmd/app -> corp.example/a -> corp.example/y/p1
//	cmd/app -> corp.example/b -> corp.example/y/p1, corp.example/y/p2
//	cmd/app -> example.com/wi/tools (local) -> corp.example/y/p1
//
// Subject corp.example/y is "shared by 2 direct roots", and one path to it
// passes through an unresolved local boundary, example.com/wi/tools.
//
// Three TARGET-level indicators are clear here - attribution complete, no
// boundary on an ownerless path, no retained-via-local package - which is what
// makes the fixture separate §8.2's per-subject completeness from §8's
// Attribution. (`surface` does still list example.com/wi/tools under
// Unclassified local modules, as §4.4 requires of every local module.) Every
// external package has a root owner, so ownership attribution is complete and
// Attribution.UnresolvedLocalBoundaries is empty. Cutting a leaves y/p1
// reachable through b, and cutting b leaves y/p1 through a, so no S_X^local is
// non-empty and the surface table is not split. Yet eliminating both roots'
// paths leaves cmd/app -> tools -> y/p1 standing, so `who corp.example/y`
// must report INCOMPLETE and name tools. An implementation reading
// Attribution's pair would report it complete.
//
// corp.example/y has no package at its own path, so the subject resolves as a
// module without --module. The per-owner counts overlap (a reaches 1 package
// of y, b reaches 2, y has 2), so the distinct total is not their sum.
package main

import (
	"corp.example/a"
	"corp.example/b"
	"example.com/wi/tools"
)

func main() { a.F(); b.F(); tools.G() }
