package g

import "corp.example/a/extra"

// F is matched by ./... and imported by nothing, so a/extra is reachable in
// the aggregate alone.
func F() { extra.F() }
