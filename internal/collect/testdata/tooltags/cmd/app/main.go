// ADR-0018's fixture: a target whose third-party packages follow three settings
// that depmag has no flag for, each through a build tag the Go command sets.
//
//	cmd/app ── base                                    always
//	        ├─ level3     behind amd64.v3                GOAMD64=v3 or above
//	        ├─ greentea   behind goexperiment.greenteagc GOEXPERIMENT; on by default
//	        └─ frozen     behind fips140v1.0             GOFIPS140=v1.0.0 and its other names
//	lib     ── base                                    always; no test, no standard library
//
// Each is a module of its own, so each is a direct root. greenteagc is a
// default experiment of go1.26.3, go1.26.8 and go1.27.1, and all three have the
// frozen version. cmd/app reaches `unsafe`, as every main package does through
// the runtime, and lib does not. Neither has a test.
package main

import "corp.example/base"

func main() { base.F() }
