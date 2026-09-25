package collect

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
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

// TestAnImportPathTargetPassesThrough: a pattern that is not a filesystem
// path passes through unchanged (§9.4).
//
// Relative patterns are re-based to the analysis root, and are asserted in
// rebase_test.go. A pattern that is not a filesystem path is kept as typed,
// not cleaned: the spelling below is not the one the toolchain reports.
func TestAnImportPathTargetPassesThrough(t *testing.T) {
	for _, tc := range []struct{ fixture, pattern string }{
		{"twotargets", "example.com/twotargets/cmd/..."},
		{"twotargets", "example.com/twotargets/cmd//alpha/"},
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

	// GOWORK=off turns the workspace off although go.work is on disk.
	t.Setenv("GOWORK", "off")
	res = collectFixture(t, "workoutside/app", Options{Patterns: []string{"./..."}})
	if res.Context.InWorkspace() {
		t.Errorf("GOWORK=off, but Workspace = %q", res.Context.Workspace)
	}
}

// TestAWorkspaceConflictIsNamedByBothSources is §2.2.1 in workspace mode: a
// conflict is rejected naming both sources. The members were first read under
// the inherited GOFLAGS, before Resolve, and the Go command's own refusal of
// -mod=mod in workspace mode replaced this diagnostic.
func TestAWorkspaceConflictIsNamedByBothSources(t *testing.T) {
	t.Setenv("GOFLAGS", "-mod=mod")
	_, err := Collect(Options{Dir: fixture(t, "wsvendor"), Patterns: []string{"./app/cmd/app"}})
	var ce *buildctx.ConflictError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v, want a *buildctx.ConflictError", err)
	}
}

// TestAWorkspaceUsingNoModuleIsRefused: an empty member list would read as no
// workspace. Measured, `go list -m -json` there reports only the synthetic
// command-line-arguments, which carries no go.mod.
func TestAWorkspaceUsingNoModuleIsRefused(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.work":  "go 1.22\n",
		"m/go.mod": "module example.com/m\n\ngo 1.22\n",
		"m/m.go":   "package m\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Collect(Options{Dir: filepath.Join(dir, "m"), Patterns: []string{"."}})
	if err == nil || !strings.Contains(err.Error(), "uses no module") {
		t.Errorf("error = %v, want the refusal of a go.work that uses no module", err)
	}
}

// TestACommandTargetIsRenderedAgainstTheWorkingDirectory is the printed
// command's rendering (DEFECTS.md D30): an absolute pattern relative to the
// directory it was typed in, a relative one unchanged. The `..` form for a
// target outside that directory's subtree is put through §2.1's stage 1,
// because a rendered spelling collapsing into a rejected one is how D1 needed
// its spelling ruling at all. A directory filepath.Rel cannot relate an
// absolute pattern to - a relative one here, another volume on Windows -
// yields no command rather than an absolute one.
func TestACommandTargetIsRenderedAgainstTheWorkingDirectory(t *testing.T) {
	sep := string(filepath.Separator)
	base := t.TempDir() // absolute on every platform, volume included
	dir := filepath.Join(base, "mod", "app")
	for _, tc := range []struct{ typed, want string }{
		{filepath.Join(dir, "cmd", "app"), "./cmd/app"},
		{dir + sep + "...", "./..."},
		{dir, "."},
		{filepath.Join(base, "mod"), ".."},
		{filepath.Join(base, "mod", "sib") + sep + "...", "../sib/..."},
		{filepath.Join(base, "mod") + sep + "...", "../..."},
		{"../sib/...", "../sib/..."},
		{"./cmd/app/", "./cmd/app/"},
		{"example.com/x/...", "example.com/x/..."},
	} {
		got, ok := renderAgainst(dir, []string{tc.typed})
		if !ok || !slices.Equal(got, []string{tc.want}) {
			t.Errorf("%s: rendered %q (ok %v), want %q", tc.typed, got, ok, tc.want)
			continue
		}
		if err := rejectPatterns(got); err != nil {
			t.Errorf("%s: the rendering %q is not a valid target: %v", tc.typed, got, err)
		}
	}
	if got, ok := renderAgainst("relative", []string{filepath.Join(dir, "cmd")}); ok {
		t.Errorf("an absolute pattern against a directory Rel cannot relate it to rendered %q", got)
	}
}

// TestARelativeDirStillRendersACommandTarget: Options.Dir may be relative, and
// the Go command resolves it against the process's directory. The command
// target is rendered against that same directory, so an absolute pattern
// still has a runnable relative form rather than none.
func TestARelativeDirStillRendersACommandTarget(t *testing.T) {
	dir := fixture(t, "twotargets")
	t.Chdir(dir)
	res, err := Collect(Options{Dir: ".", Patterns: []string{filepath.Join(dir, "cmd", "alpha")}})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := res.CommandTarget(); !ok || !slices.Equal(got, []string{"./cmd/alpha"}) {
		t.Errorf("CommandTarget = %q (ok %v), want [./cmd/alpha]", got, ok)
	}
}
