package a

import "example.com/ts/g"

// F is external code that imports first-party code. Under ./cmd/t, g is
// outside F0 and A reaches b/q through it; under ./..., g is in F0 and the
// walk from a stops there.
func F() { g.F() }
