package buildctx

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestFlagOverridesAmbientDefault(t *testing.T) {
	got, err := Resolve(
		Flags{GOOS: "linux", GOARCH: "arm64", CGO: "0"},
		Observed{GOOS: "darwin", GOARCH: "amd64", CGOEnabled: "1"},
	)
	if err != nil {
		t.Fatalf("a flag must override the ambient default, not conflict with it: %v", err)
	}
	if got.GOOS != "linux" || got.GOARCH != "arm64" || got.CGOEnabled {
		t.Errorf("flags did not win over the ambient environment: %+v", got)
	}
}

// The distinction that matters: `go env` always reports a value, so treating
// it as an assertion would make every flag a conflict.
func TestFlagConflictsOnlyWithAnExplicitEnvironmentValue(t *testing.T) {
	_, err := Resolve(
		Flags{CGO: "0"},
		Observed{CGOEnabled: "1", ExplicitCGOEnabled: "1"},
	)
	var conflict *ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("an explicitly set CGO_ENABLED against --cgo must conflict, got %v", err)
	}
	if conflict.A.Origin != "--cgo" || conflict.B.Origin != "environment" {
		t.Errorf("both sides must be named: %+v", conflict)
	}
}

func TestConflictingTagsAreRejected(t *testing.T) {
	_, err := Resolve(Flags{Tags: "enterprise"}, Observed{GOFLAGS: "-tags=oss"})
	var conflict *ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("expected a ConflictError, got %v", err)
	}
}

func TestSameTagsInADifferentOrderAreNotADisagreement(t *testing.T) {
	got, err := Resolve(Flags{Tags: "b,a"}, Observed{GOFLAGS: "-tags=a,b"})
	if err != nil {
		t.Fatalf("unexpected conflict: %v", err)
	}
	if !reflect.DeepEqual(got.Tags, []string{"a", "b"}) {
		t.Errorf("tags not normalised: %v", got.Tags)
	}
}

func TestVendorIsFollowedAndDisagreementRejected(t *testing.T) {
	got, err := Resolve(Flags{}, Observed{VendorPresent: true})
	if err != nil || got.Mode != ModeVendor {
		t.Fatalf("vendored repository must resolve to vendor: %q %v", got.Mode, err)
	}
	if _, err := Resolve(Flags{}, Observed{VendorPresent: true, GOFLAGS: "-mod=mod"}); err == nil {
		t.Error("-mod=mod against a vendored tree must be rejected")
	}
}

// DEFECTS.md D48: an inherited -mod=mod with a -modfile can make the Go command
// write the -modfile, so the pair is refused, naming both sources and the
// -modfile; -mod=mod alone is refused too (TestModModIsRejectedAlone).
func TestModModWithAModfileIsRejected(t *testing.T) {
	_, err := Resolve(Flags{}, Observed{GOFLAGS: "-mod=mod -modfile=alt.mod"})
	var conflict *ConflictError
	if !errors.As(err, &conflict) || !strings.Contains(err.Error(), "-modfile") ||
		!strings.Contains(err.Error(), `"mod"`) || !strings.Contains(err.Error(), `"readonly"`) {
		t.Fatalf("error = %v, want a conflict naming the detected readonly and GOFLAGS' mod beside -modfile", err)
	}
	if _, err := Resolve(Flags{}, Observed{GOFLAGS: "-mod=mod"}); !errors.As(err, &conflict) {
		t.Errorf("-mod=mod alone: %v, want it refused as a conflict", err)
	}
}

// DEFECTS.md D48 and D53: -mod=mod beside an -overlay, and a go.work in use
// beside an -overlay, are refused, naming both sources and the -overlay. An
// -overlay alone, or a go.work alone, is not; -mod=mod alone is refused too
// (TestModModIsRejectedAlone).
func TestAnOverlayBesideModModOrAWorkspaceIsRejected(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "o.json"), []byte(`{"Replace":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, o := range []Observed{
		{GOFLAGS: "-mod=mod -overlay=o.json", Root: root},
		{GOFLAGS: "-overlay=o.json", GOWORK: filepath.Join(root, "go.work"), Root: root},
	} {
		_, err := Resolve(Flags{}, o)
		var conflict *ConflictError
		if !errors.As(err, &conflict) || !strings.Contains(err.Error(), "-overlay") {
			t.Errorf("%+v: error = %v, want a conflict naming -overlay", o, err)
		}
	}
	for _, o := range []Observed{
		{GOFLAGS: "-overlay=o.json", Root: root},
		{GOFLAGS: "-overlay=o.json", GOWORK: "off", Root: root},
		{GOWORK: filepath.Join(root, "go.work"), Root: root},
	} {
		if _, err := Resolve(Flags{}, o); err != nil {
			t.Errorf("%+v: %v, want it let through", o, err)
		}
	}
}

func TestContradictoryGoflagsAreRejected(t *testing.T) {
	if _, err := Resolve(Flags{}, Observed{GOFLAGS: "-tags=a -tags=b"}); err == nil {
		t.Error("GOFLAGS disagreeing with itself must be rejected")
	}
}

func TestUnknownTestPolicyIsRejected(t *testing.T) {
	if _, err := Resolve(Flags{Tests: "sometimes"}, Observed{}); err == nil {
		t.Error("an unknown test policy must be rejected")
	}
}

// DEFECTS.md D58: --cgo is CGO_ENABLED, 0 or 1, and any other value given to
// it is refused, naming the flag, the value quoted and escaped, and the two
// it accepts; it was read as 0. It is refused whatever the environment
// says, so an explicit CGO_ENABLED does not turn it into a conflict. The
// rest are controls: an empty flag is the flag not given, a valid one
// overrides the ambient default and conflicts with a disagreeing process
// 0 or 1, in either direction. How an inherited CGO_ENABLED outside 0 and 1
// is read is TestTheCgoSettingFollowsTheGoCommandForTheResolvedTarget's
// (PENDING-DECISIONS.md O14, DEFECTS.md D59).
func TestACgoFlagOutsideZeroAndOneIsRefused(t *testing.T) {
	for _, v := range []string{"yes", "true", "2", "01", " 1", "1 ", "0\n", "1\t-mod=mod", "1\n-mod=mod"} {
		for _, explicit := range []string{"", "0", "1"} {
			_, err := Resolve(Flags{CGO: v}, Observed{CGOEnabled: "1", ExplicitCGOEnabled: explicit})
			if want := "invalid --cgo value " + strconv.Quote(v) + ": expected 0 or 1"; err == nil || err.Error() != want {
				t.Errorf("--cgo=%q, CGO_ENABLED=%q: %v, want %q", v, explicit, err, want)
			}
		}
	}

	for _, c := range []struct {
		flag, explicit, ambient string
		want, conflict          bool
	}{
		{"", "", "1", true, false},
		{"", "", "0", false, false},
		{"", "0", "0", false, false},
		{"0", "", "1", false, false},
		{"1", "", "0", true, false},
		{"0", "0", "0", false, false},
		{"1", "1", "1", true, false},
		{"0", "1", "1", false, true},
		{"1", "0", "0", false, true},
	} {
		got, err := Resolve(Flags{CGO: c.flag}, Observed{CGOEnabled: c.ambient, ExplicitCGOEnabled: c.explicit})
		var conflict *ConflictError
		switch {
		case c.conflict:
			if !errors.As(err, &conflict) || conflict.A != (Source{"--cgo", c.flag}) || conflict.B != (Source{"environment", c.explicit}) {
				t.Errorf("--cgo=%q, CGO_ENABLED=%q: %v, want a conflict naming both", c.flag, c.explicit, err)
			}
		case err != nil || got.CGOEnabled != c.want:
			t.Errorf("--cgo=%q, CGO_ENABLED=%q, ambient %q: cgo %v, %v; want %v", c.flag, c.explicit, c.ambient, got.CGOEnabled, err, c.want)
		}
	}
}

// A graph-affecting file is identified by content, never by a local path.
func TestOverlayAndModfileBecomePortableIdentities(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "o.json"), []byte(`{"Replace":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Resolve(Flags{}, Observed{GOFLAGS: "-overlay=o.json", Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if got.Overlay == nil {
		t.Fatal("overlay named in GOFLAGS did not reach the identity")
	}
	if got.Overlay.RelPath != "o.json" {
		t.Errorf("path not relative to the repository: %q", got.Overlay.RelPath)
	}
	if got.Overlay.Digest == "" {
		t.Error("no digest: the same path with different content would compare equal")
	}
	if filepath.IsAbs(got.Overlay.RelPath) {
		t.Error("an absolute path reached the identity")
	}
}

// A file under a directory whose name begins with `..` is inside the root and
// keeps its path; one beside the root keeps only its digest (DEFECTS.md D24).
func TestADotDotPrefixedDirectoryIsInsideTheRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	for _, p := range []string{filepath.Join(root, "..cache", "o.json"), filepath.Join(base, "o.json")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(`{"Replace":{}}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ overlay, want string }{
		{"..cache/o.json", "..cache/o.json"},
		{"../o.json", ""},
	} {
		got, err := Resolve(Flags{}, Observed{GOFLAGS: "-overlay=" + tc.overlay, Root: root})
		if err != nil {
			t.Fatal(err)
		}
		if got.Overlay == nil {
			t.Errorf("-overlay=%s: no overlay recorded", tc.overlay)
			continue
		}
		if got.Overlay.RelPath != tc.want {
			t.Errorf("-overlay=%s: RelPath = %q, want %q", tc.overlay, got.Overlay.RelPath, tc.want)
		}
		if got.Overlay.Digest == "" {
			t.Errorf("-overlay=%s: no digest", tc.overlay)
		}
	}
}

func TestContextRendersItselfBackOntoTheGoCommand(t *testing.T) {
	c := Context{GOOS: "linux", GOARCH: "amd64", CGOEnabled: true,
		Mode: ModeVendor, Tags: []string{"a", "b"}}
	flags, err := c.GoFlags(Observed{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(flags, []string{"-mod=vendor"}) || !reflect.DeepEqual(c.ListArgs(), []string{"-tags=a,b"}) {
		t.Errorf("resolved context not imposed on go list: GOFLAGS %v, arguments %v", flags, c.ListArgs())
	}
	env := c.Environ()
	want := []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("got %v, want %v", env, want)
	}
}

// §2.2.1 and §9.3: the entries in preserved are passed on as written and in
// order, the graph-affecting ones are replaced by the resolved context, -mod
// in GOFLAGS and -tags on the command line (DEFECTS.md D57), and the rest
// are dropped. -e is among those dropped: it changes how `go list -deps`
// fails, and it is not in the recorded context (DEFECTS.md D43). So is
// -work, which leaves its build directory wherever GOTMPDIR (or, unset,
// TMPDIR) is, a repository included; and -toolexec, which runs an arbitrary
// program and so is not knowably non-graph-affecting. -x, -v and -buildvcs,
// which can write an absolute path into a failure's diagnostic, are passed
// through (D49). -race and -ldflags were dropped here too until the owner
// ruled the ten refused on 2026-12-20 (D43): Resolve refuses them now
// (TestTheTenRefusedGoflagsEntriesAreRefused), and GoFlags, called on a
// context that holds them all the same, still drops them.
func TestGoFlagsKeepsOnlyThePreservedInheritedEntries(t *testing.T) {
	o := Observed{GOFLAGS: "-modcacherw --trimpath=true -tags=x -e -mod=readonly " +
		"-x -v -work -buildvcs=true -toolexec=wrap -p=2"}
	c, err := Resolve(Flags{}, o)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.GoFlags(o)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-modcacherw", "--trimpath=true", "-x", "-v", "-buildvcs=true", "-p=2", "-mod=readonly"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GoFlags = %q, want %q", got, want)
	}
	if args := c.ListArgs(); !reflect.DeepEqual(args, []string{"-tags=x"}) {
		t.Errorf("ListArgs = %q, want the resolved tags", args)
	}
	withTen := Observed{GOFLAGS: o.GOFLAGS + " -race -msan -asan -compiler=gc -cover -coverpkg=./... " +
		"-covermode=set -buildmode=exe -ldflags=-linkmode=external -linkshared"}
	if got, err := c.GoFlags(withTen); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("GoFlags with the ten = %q, %v; want them dropped, %q", got, err, want)
	}
}

// DEFECTS.md D31, D32, D26: the -modfile and -overlay passed on are the
// files Resolve digested. A relative path names a file in the directory the
// Go command runs in, as the Go command reads it, though the analysis root
// holds a file of the same name; it is recorded relative to the root and
// passed on as written. An absolute one is passed relative to that
// directory, so the Go command echoes no absolute path when it refuses it,
// and outside the root it is recorded without a path.
func TestGoFlagsPassesOnTheDigestedFiles(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	app := filepath.Join(root, "cmd", "app")
	for p, body := range map[string]string{
		filepath.Join(root, "alt.mod"): "root",
		filepath.Join(app, "alt.mod"):  "app",
		filepath.Join(base, "o.json"):  `{}`,
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		dir, rel, body, over string
	}{
		{root, "alt.mod", "root", "../o.json"},
		{app, "cmd/app/alt.mod", "app", "../../../o.json"},
	} {
		o := Observed{GOFLAGS: "-modfile=alt.mod -overlay=" + filepath.Join(base, "o.json"), Root: root, Dir: tc.dir}
		c, err := Resolve(Flags{}, o)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(tc.body))
		if c.ModFile.RelPath != tc.rel || c.ModFile.Digest != hex.EncodeToString(sum[:]) || c.Overlay.RelPath != "" {
			t.Errorf("from %s: recorded %+v and %+v, want %s holding %q, and no path", tc.dir, c.ModFile, c.Overlay, tc.rel, tc.body)
		}
		got, err := c.GoFlags(o)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"-mod=readonly", "-modfile=alt.mod", "-overlay=" + filepath.FromSlash(tc.over)}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("from %s: GoFlags = %q, want %q", tc.dir, got, want)
		}
		for _, f := range got {
			if strings.Contains(f, base) {
				t.Errorf("from %s: %q carries an absolute path", tc.dir, f)
			}
		}
	}
}

// DEFECTS.md D45: the Go command reads a quoted GOFLAGS entry, which a split
// on its separators does not, so a quoted -overlay would be applied and not
// recorded. Refused, naming the entry, whichever quote and whatever flag.
// Named quoted and escaped: an entry ends only at a separator, so one holding
// a quote can hold a vertical tab, a no-break space or an escape character
// too, which the diagnostic must show rather than print raw (DEFECTS.md D47).
func TestQuotedGoflagsAreRefused(t *testing.T) {
	for _, tc := range []struct{ goflags, named string }{
		{`'-overlay=ov.json'`, `'-overlay=ov.json'`},
		{`-trimpath "-tags=a b"`, `"-tags=a`},
		{`-ldflags='-s'`, `-ldflags='-s'`},
		{"'-x'\v", "'-x'\v"},
		{"-tags=a'b\u00a0c", "-tags=a'b\u00a0c"},
		{"-tags=a\"\x1b[2J", "-tags=a\"\x1b[2J"},
		{"'-overlay=ov.json'\v-trimpath", "'-overlay=ov.json'\v-trimpath"},
	} {
		_, err := Resolve(Flags{}, Observed{GOFLAGS: tc.goflags})
		if err == nil {
			t.Errorf("GOFLAGS=%q: accepted, want a refusal naming %q", tc.goflags, tc.named)
			continue
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "GOFLAGS entry "+strconv.Quote(tc.named)) || !strings.Contains(msg, "remove the quote") {
			t.Errorf("GOFLAGS=%q: error %q, want a refusal naming %s", tc.goflags, msg, strconv.Quote(tc.named))
		}
		if i := strings.IndexFunc(msg, func(r rune) bool { return r != ' ' && (unicode.IsSpace(r) || !unicode.IsPrint(r)) }); i >= 0 {
			t.Errorf("GOFLAGS=%q: the diagnostic prints an invisible character raw at byte %d: %q", tc.goflags, i, msg)
		}
	}
}

// DEFECTS.md D48: an inherited -mod=mod alone made the Go command write go.mod
// or go.sum. Detection selects vendor or readonly, never mod, so it always
// disagrees with the detected mode and is refused, naming the inherited
// GOFLAGS setting and the detected readonly (§2.2.1, §9.3). An inherited mode
// that agrees with detection is let through at that mode.
func TestModModIsRejectedAlone(t *testing.T) {
	_, err := Resolve(Flags{}, Observed{GOFLAGS: "-trimpath -mod=mod"})
	var conflict *ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("error = %v, want a *ConflictError", err)
	}
	want := `conflicting module mode: vendor detection says "readonly", GOFLAGS says "mod"`
	if !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error = %q, want it to begin %q", err, want)
	}
	for _, o := range []Observed{
		{GOFLAGS: "-mod=readonly"},
		{GOFLAGS: "-mod=vendor", VendorPresent: true},
	} {
		got, err := Resolve(Flags{}, o)
		if err != nil || string(got.Mode) != strings.TrimPrefix(o.GOFLAGS, "-mod=") {
			t.Errorf("%+v: mode %q, %v; want the agreeing mode let through", o, got.Mode, err)
		}
	}
}

// §9.3: "Where an inherited GOFLAGS setting disagrees with the detected mode,
// the invocation is rejected per §2.2.1 rather than resolved by precedence."
// Each inherited -mod against each mode detection selects: unset follows
// detection, an agreeing mode is let through, a disagreeing one is refused
// naming the detected mode and the inherited value, and a value the Go
// command does not know is refused as invalid, naming it, before any
// comparison (DEFECTS.md D48).
func TestInheritedModuleModeAgainstDetection(t *testing.T) {
	for _, tc := range []struct {
		vendor bool
		mod    string
		want   ModuleMode // "" where refused
	}{
		{false, "", ModeReadonly},
		{false, "readonly", ModeReadonly},
		{false, "vendor", ""},
		{false, "mod", ""},
		{true, "", ModeVendor},
		{true, "vendor", ModeVendor},
		{true, "readonly", ""},
		{true, "mod", ""},
	} {
		o := Observed{VendorPresent: tc.vendor}
		if tc.mod != "" {
			o.GOFLAGS = "-mod=" + tc.mod
		}
		got, err := Resolve(Flags{}, o)
		if tc.want != "" {
			if err != nil || got.Mode != tc.want {
				t.Errorf("%+v: mode %q, %v; want %q", o, got.Mode, err, tc.want)
			}
			continue
		}
		detected := ModeReadonly
		if tc.vendor {
			detected = ModeVendor
		}
		want := fmt.Sprintf("conflicting module mode: vendor detection says %q, GOFLAGS says %q", detected, tc.mod)
		var conflict *ConflictError
		if !errors.As(err, &conflict) || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%+v: error = %v, want a conflict beginning %q", o, err, want)
		}
	}
	for _, vendor := range []bool{false, true} {
		_, err := Resolve(Flags{}, Observed{VendorPresent: vendor, GOFLAGS: "-mod=bogus"})
		var conflict *ConflictError
		if err == nil || errors.As(err, &conflict) || err.Error() != `unknown module mode "bogus" in GOFLAGS` {
			t.Errorf("vendor context %v, -mod=bogus: error = %v, want the invalid value named, not a conflict", vendor, err)
		}
	}
}
