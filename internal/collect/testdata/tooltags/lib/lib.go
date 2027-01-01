// Package lib reaches no standard-library package, `unsafe` among them, so it
// loads under an overlay that hides unsafe/unsafe.go (cmd/app's comment).
package lib

import "corp.example/base"

func F() { base.F() }
