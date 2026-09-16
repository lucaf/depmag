// A name whose package reading is external and whose module reading is not,
// on a build the Go command accepts:
//
//	corp.example/e/tools   package, in the vendored module corp.example/e
//	                       v1.0.0 - external
//	corp.example/e/tools   module, the workspace member ./tools, providing
//	                       only corp.example/e/tools/sub - `local`
//
// The Go command places a package in the module whose directory holds its
// files. ./tools has no package at its own root, so package
// corp.example/e/tools is corp.example/e's, while module corp.example/e/tools
// is a separate workspace member. It is mixedclass with the classes swapped:
// `who` must report the name as ambiguous and offer a command for the package
// reading only (O4 in docs/decisions/PENDING-DECISIONS.md).
package main

import (
	"corp.example/e/tools"
	"corp.example/e/tools/sub"
)

func main() { tools.F(); sub.F() }
