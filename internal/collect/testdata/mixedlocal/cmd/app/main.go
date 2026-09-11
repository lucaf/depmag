// A name whose two readings are both non-external and differ in class:
//
//	example.com/ml/tools   package, directory tools/ of the main module
//	                       example.com/ml - first-party
//	example.com/ml/tools   module, replaced by the directory ./ext/tools,
//	                       providing only example.com/ml/tools/sub - `local`
//
// ext/tools holds its own go.mod, so its directory is excluded from the main
// module, and package example.com/ml/tools is the main module's. Neither
// reading is third-party code, so `who` refuses the name, and the refusal
// names both readings and both classes (O4 in
// docs/decisions/PENDING-DECISIONS.md).
package main

import (
	"example.com/ml/tools"
	"example.com/ml/tools/sub"
)

func main() { tools.F(); sub.F() }
