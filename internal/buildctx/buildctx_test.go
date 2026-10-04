package buildctx

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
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
	flags, err := c.GoFlags(Observed{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if flags[0] != "-mod=vendor" || flags[1] != "-tags=a,b" {
		t.Errorf("resolved context not imposed on go list: %v", flags)
	}
	env := c.Environ()
	want := []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("got %v, want %v", env, want)
	}
}

// §2.2.1 and §9.3: the entries GOFLAGS carries that do not affect the graph
// are passed on as written and in order, and the graph-affecting ones are
// replaced by the resolved context. -race and -e are among those dropped:
// either would change what `go list -deps` reports or how it fails, and
// neither is in the recorded context (DEFECTS.md D43). So is -ldflags, whose
// -linkmode=external adds runtime/cgo, and -x, which writes absolute paths
// into a failure's diagnostic.
func TestGoFlagsPreservesWhatDoesNotAffectTheGraph(t *testing.T) {
	o := Observed{GOFLAGS: "-modcacherw -race --trimpath=true -tags=x -e -mod=readonly " +
		"-ldflags=-linkmode=external -x -p=2"}
	c, err := Resolve(Flags{}, o)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.GoFlags(o, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-modcacherw", "--trimpath=true", "-p=2", "-mod=readonly", "-tags=x"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GoFlags = %q, want %q", got, want)
	}
}

// DEFECTS.md D31, D32: the -modfile and -overlay passed on are the files
// Resolve digested, named relative to the directory the Go command runs in,
// so the Go command echoes no absolute path when it refuses one. A file
// outside the analysis root, recorded without a path, is passed on all the
// same.
func TestGoFlagsPassesOnTheDigestedFiles(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	if err := os.MkdirAll(filepath.Join(root, "cmd", "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(root, "alt", "alt.mod"), filepath.Join(base, "o.json")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(`{}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	o := Observed{GOFLAGS: "-modfile=alt/alt.mod -overlay=" + filepath.Join(base, "o.json"), Root: root}
	c, err := Resolve(Flags{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if c.ModFile.RelPath != "alt/alt.mod" || c.Overlay.RelPath != "" {
		t.Fatalf("recorded %+v and %+v, want alt/alt.mod and no path", c.ModFile, c.Overlay)
	}
	for _, tc := range []struct {
		dir           string
		modfile, over string
	}{
		{root, "alt/alt.mod", "../o.json"},
		{filepath.Join(root, "cmd", "app"), "../../alt/alt.mod", "../../../o.json"},
	} {
		got, err := c.GoFlags(o, tc.dir)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"-mod=readonly",
			"-modfile=" + filepath.FromSlash(tc.modfile), "-overlay=" + filepath.FromSlash(tc.over)}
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
