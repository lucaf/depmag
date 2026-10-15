package g

import "corp.example/b/q"

// F is matched by ./... and by no ./cmd/t, so g is in the aggregate's F0
// alone. No other target is needed to move the frontier.
func F() { q.F() }
