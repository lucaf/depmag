// A name whose two readings differ in class, on a build the Go command accepts:
//
//	example.com/app/lib        package, directory lib/ of the main module
//	                           example.com/app - first-party
//	example.com/app/lib        module v1.0.0, vendored, providing only
//	                           example.com/app/lib/sub - external
//
// The Go command places a package in the module whose directory holds it, so
// package example.com/app/lib is the main module's while module
// example.com/app/lib is a separate, versioned one. cmd/app imports
// corp.example/a, which imports example.com/app/lib/sub, so the module reading
// has a root owner and the package reading is first-party. `who` must report
// the name as ambiguous and offer a command for the module reading only
// (O4 in docs/decisions/PENDING-DECISIONS.md).
package main

import (
	"corp.example/a"
	"example.com/app/lib"
)

func main() { a.F(); lib.F() }
