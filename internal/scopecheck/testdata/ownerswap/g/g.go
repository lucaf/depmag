package g

import "corp.example/b/r"

// F is matched by ./... and not by ./cmd/t. In the aggregate g is in F0, so
// g -> b/r is an entry edge into B; under ./cmd/t it is not, and A reaches
// b/r through a -> g.
func F() { r.F() }
