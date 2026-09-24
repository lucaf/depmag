package collect

import (
	"path/filepath"
	"slices"
	"testing"
)

// TestAnAbsoluteTargetIsRenderedAgainstTheAnalysisRoot is DEFECTS.md D1's
// settled half: an absolute pattern never reaches `target` (§9.4), and it is
// rendered in the anchored `./`-prefixed form. Bare, `<root>/...` would render
// as `...`, which §2.1 rejects as an unanchored wildcard, so every rendered
// value is also put through stage 1.
//
// The workspace case is typed from a member directory, where the working
// directory and the analysis root differ: rendering against the working
// directory would give `./...`.
func TestAnAbsoluteTargetIsRenderedAgainstTheAnalysisRoot(t *testing.T) {
	for _, tc := range []struct {
		fixture, dir, rel, want string
	}{
		{"twotargets", "", "cmd/alpha", "./cmd/alpha"},
		{"twotargets", "", "x/../cmd/alpha", "./cmd/alpha"},
		{"twotargets", "", "...", "./..."},
		{"workspace", "app", "app/...", "./app/..."},
		// The root itself: `./` cleans to `.`, the §11 fixture row "`./`
		// yields `Match=["."]` with the prefix dropped".
		{"matchednotreachable/dep", "", "", "."},
		{"matchednotreachable/dep", "", ".", "."},
	} {
		t.Run(tc.fixture+"/"+tc.rel, func(t *testing.T) {
			root := fixture(t, tc.fixture)
			// Concatenated, not joined: filepath.Join would clean `x/..`
			// and `/.` away before the pattern reached Collect.
			abs := root
			if tc.rel != "" {
				abs += string(filepath.Separator) + filepath.FromSlash(tc.rel)
			}
			res := collectFixture(t, filepath.Join(tc.fixture, tc.dir), Options{Patterns: []string{abs}})
			if !slices.Equal(res.Target, []string{tc.want}) {
				t.Errorf("Target = %q, want [%q]", res.Target, tc.want)
			}
			if err := rejectPatterns(res.Target); err != nil {
				t.Errorf("the rendered target is not itself a valid target: %v", err)
			}
		})
	}
}

// TestARelativeOrImportPathTargetPassesThrough: a pattern that is not a
// filesystem path passes through unchanged (§9.4), and whether a relative one
// is re-based is open (DEFECTS.md D1), so it is kept as typed. `../sib/...`
// typed from a member directory is the case re-basing would change.
func TestARelativeOrImportPathTargetPassesThrough(t *testing.T) {
	for _, tc := range []struct{ fixture, pattern string }{
		{"twotargets", "./cmd/alpha/"},
		{"twotargets", "example.com/twotargets/cmd/..."},
		{"workoutside/app", "../sib/..."},
	} {
		res := collectFixture(t, tc.fixture, Options{Patterns: []string{tc.pattern}})
		if !slices.Equal(res.Target, []string{tc.pattern}) {
			t.Errorf("%s: Target = %q, want [%q] as typed", tc.fixture, res.Target, tc.pattern)
		}
	}
}

// TestWorkspaceIdentityIsItsMembersModulePaths is §2.2's workspace mode, "go.work
// in effect, and its members' module paths", in module-path order (§8.4:
// "module lists in module-path order"). workoutside's go.work uses ./app,
// ./sib and ../outsider in that order, so use order and module-path order
// differ, and the member outside the analysis root is recorded by module path.
func TestWorkspaceIdentityIsItsMembersModulePaths(t *testing.T) {
	res := collectFixture(t, "workoutside/app", Options{Patterns: []string{"./..."}})
	want := []string{"example.com/wo/app", "example.com/wo/outsider", "example.com/wo/sib"}
	if !slices.Equal(res.Context.Workspace, want) {
		t.Errorf("Workspace = %q, want %q", res.Context.Workspace, want)
	}

	res = collectFixture(t, "twotargets", Options{Patterns: []string{"./cmd/alpha"}})
	if res.Context.InWorkspace() {
		t.Errorf("no go.work, but Workspace = %q", res.Context.Workspace)
	}
}
