package collect

import "testing"

// --- Fixture tooldir, row 6 (§11) ------------------------------------------
//
// tooldir's go.mod declares a real `tool` directive for a replace-local
// module, so this fixture is a real build, not a synthetic one. Two things
// must both hold: `tool` as the target is refused as the reserved name before
// any resolution, whatever the fixture happens to build; and the module a
// tool directive names does not leak into the graph of a target that never
// imports it - `tool` is toolchain metadata (`go tool`), not an import, and
// `go list -deps` does not walk it.
//
// Measured: `go list -deps -json ./...` from tooldir reports exactly
// example.com/tooled/cmd/app (Match=["./..."]); example.com/toolmod appears
// in no record at all.
func TestToolAsTargetIsRefusedAsReservedNotAsZeroMatch(t *testing.T) {
	err := collectErr(t, "tooldir", "tool")
	wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule, ErrUnanchoredTarget)
}

func TestToolDirectiveModuleDoesNotLeakIntoAnOrdinaryTarget(t *testing.T) {
	res := collectFixture(t, "tooldir", Options{Patterns: []string{"./..."}})

	got := matchedSet(res)
	if len(res.MatchedPackages) != 1 || !got["example.com/tooled/cmd/app"] {
		t.Fatalf("matched_packages = %v, want exactly [example.com/tooled/cmd/app]", res.MatchedPackages)
	}
	for _, m := range res.Modules {
		if m.Path == "example.com/toolmod" {
			t.Errorf("the tool-directive module is in modules: %+v; "+
				"a tool directive is not an import", m)
		}
	}
}
