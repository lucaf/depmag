package collect

import (
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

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

// --- Fixture toolvend: `tool` refused beside a working corp.example/... -----
//
// §11 "`tool` as the target": exit 2, paired with `corp.example/...`, which
// must keep working. The two halves must run on one fixture (owner's rulings
// of 2026-09-26, second set: Q3): only that excludes a refusal triggered by
// the presence of a tool module in the repository. toolvend has a real
// `tool` directive and a vendored corp.example/auth, and is analysed in
// vendor mode.
//
// Measured, from testdata/toolvend: `go list tool` reports
// example.com/toolmod/cmd/toolbin, so the refusal below is the reserved name
// and not a pattern that would have matched nothing; and `go list
// corp.example/...` reports corp.example/auth and corp.example/auth/jwt.
func TestToolIsRefusedWhereCorpExampleKeepsWorking(t *testing.T) {
	err := collectErr(t, "toolvend", "tool")
	wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule, ErrUnanchoredTarget)

	res := collectFixture(t, "toolvend", Options{Patterns: []string{"corp.example/..."}})
	if res.Context.Mode != "vendor" {
		t.Fatalf("toolvend analysed in %q mode, want vendor; the fixture no longer carries both halves", res.Context.Mode)
	}
	got := matchedSet(res)
	if len(res.MatchedPackages) != 2 || !got["corp.example/auth"] || !got["corp.example/auth/jwt"] {
		t.Errorf("matched_packages = %v, want exactly [corp.example/auth corp.example/auth/jwt]", res.MatchedPackages)
	}
	auth := moduleNamed(t, res, "corp.example/auth")
	if auth.Ownership != model.FirstParty || auth.DecidedBy != model.ByTarget {
		t.Errorf("corp.example/auth = %s/%s, want first-party/target: the user named the module",
			auth.Ownership, auth.DecidedBy)
	}
}
