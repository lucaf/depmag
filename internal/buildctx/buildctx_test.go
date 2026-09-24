package buildctx

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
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
	flags := c.GoFlags()
	if flags[0] != "-mod=vendor" || flags[1] != "-tags=a,b" {
		t.Errorf("resolved context not imposed on go list: %v", flags)
	}
	env := c.Environ()
	want := []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1"}
	if !reflect.DeepEqual(env, want) {
		t.Errorf("got %v, want %v", env, want)
	}
}
