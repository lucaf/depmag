// toolvend carries both halves of §11's "`tool` as the target" row on one
// fixture (owner's rulings of 2026-09-26, second set: Q3): a `tool` directive
// naming a replace-local module, as tooldir does, and a vendor tree holding
// corp.example/auth, as vendorplain does, so `tool` is refused and
// `corp.example/...` is analysed in the same repository. `tool` is refused
// as a name before any build context is consulted. go 1.24
// with a vendor/ directory puts it in vendor module mode; tooldir keeps its
// own build context, which a vendor tree there would change.
package main

import (
	"corp.example/auth"
	"corp.example/auth/jwt"
)

func main() { auth.Check(); jwt.Sign() }
