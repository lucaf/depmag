package g

import "corp.example/b"

// F is matched by ./... and imported by nothing, so B is a root of the
// aggregate alone, and every pair under it is the aggregate's.
func F() { b.F() }
