package gotool

import "encoding/json"

// envJSON is `go env -json`, every setting in it.
//
// -changed is a flag of `go env` itself. Inherited in GOFLAGS it leaves the
// command exiting 0 with an object of the settings that differ from their
// defaults, never GOMOD or GOWORK among them, and a missing GOMOD read as no
// module (DEFECTS.md D72). An object without GOMOD, which a full one always
// holds even where it is empty, is therefore asked for again with
// -changed=false, which the Go command applies after GOFLAGS; the GOFLAGS it
// then reports is still the inherited one.
//
// It is not passed every time: a Go command without that flag would refuse
// it, and §9 establishes no minimum version of the invoked toolchain.
func (r *Runner) envJSON() ([]byte, error) {
	out, err := r.run("env", "-json")
	if err != nil {
		return nil, err
	}
	var has struct{ GOMOD *string }
	if json.Unmarshal(out, &has) == nil && has.GOMOD == nil {
		return r.run("env", "-changed=false", "-json")
	}
	return out, nil
}
