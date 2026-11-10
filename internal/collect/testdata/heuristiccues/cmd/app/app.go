// heuristiccues puts in one graph the cues an ownership guess could be read
// from, each on a module whose class the specification decides another way:
//
//	module                   cue                                          default class, decided by
//	corp.example/libs/kit    the target module's domain; ./libs/kit       local, replace-local
//	corp.example/libs/wire   the target module's domain; ./libs/wire      local, replace-local
//	github.com/upstream/lib  an upstream path at v1.4.0; ./third_party    local, replace-local
//	corp.example/platform    the target module's domain; version v1.3.0   external, version
//	corp.example/svc         owns the matched package                     first-party, target
//
// The cues are §4.5's own examples, a shared path prefix and a directory
// inside the analysis root, and the shared domain §4.6 warns about: "Never
// assume `same domain == first-party`". The defaults are §4.3's, in its order
// target > replace-local > version, so each replaced module is `local`
// whatever its path or its version says, and the versioned one is external
// although it shares the target module's domain. corp.example/platform is
// vendored only; nothing replaces it.
//
// Two configurations sit beside go.mod under names discovery does not look
// for (§4.6 reads only `.depmag.json`), so no invocation selects one unless
// it passes --config:
//
//	ownership-libs.json    first_party corp.example/libs/*  kit and wire
//	ownership-domain.json  first_party corp.example/*       kit, wire, platform and svc
//
// Neither pattern matches github.com/upstream/lib, which stays `local` under
// both.
//
// Every dependency is a leaf, and no package here imports the standard
// library. This package is a library and not a command for the same reason:
// the Go command adds the runtime's closure to a `main` package's
// dependencies, and those standard-library records follow the invoked
// toolchain. cmd/depmag/testdata/heuristiccues/README.md gives the
// measurement. go 1.24 with a vendor/ directory: vendor module mode.
package app

import (
	"corp.example/libs/kit"
	"corp.example/libs/wire"
	"corp.example/platform"
	"github.com/upstream/lib"
)

func F() { kit.F(); wire.F(); platform.F(); lib.Do() }
