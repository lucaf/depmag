package x

import "example.com/ptr/f"

// F is external code that imports first-party code: measured motivation for
// spec §2.5's frontier restriction. Reaching it does not put f/f.go inside
// F0, because the edge into this package already left the first-party
// closure.
func F() { f.F() }
