package report

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// The two §11 rows on context identity and comparability, as the owner
// reworded them at 3a00f9a: each asserts what one result owes, not a
// comparison. Comparing two results needs a prior result, which is §15's
// deferred "snapshots and snapshot diffing"; §2.2.2's rule stays where it
// is, for whoever holds two results.

// identityDoc is effective_context read back through the field names §8.4
// fixes, for the two fields these rows assert.
type identityDoc struct {
	Overlay   *fileDoc `json:"overlay"`
	Toolchain *string  `json:"toolchain"`
}

func readIdentity(t *testing.T, name string, blob []byte) identityDoc {
	t.Helper()
	var doc struct {
		Context identityDoc `json:"effective_context"`
	}
	if err := json.Unmarshal(blob, &doc); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return doc.Context
}

// everyFormat renders every output format this build has for one result:
// the surface, impact and who screens, and the surface, impact and who
// documents, impact for the result's first direct root and who for that
// root as a module subject. It fails on a result with no direct root, so
// the impact and who halves are never satisfied vacuously.
func everyFormat(t *testing.T, r *collect.Result) (human map[string]string, machine map[string][]byte) {
	t.Helper()
	impacts := r.Impact()
	if len(impacts) == 0 {
		t.Fatal("the result has no direct root, so it has no impact or who output to render")
	}
	root := string(impacts[0].Root)
	human, machine = map[string]string{}, map[string][]byte{}
	var b bytes.Buffer
	mustSurface(t, &b, r)
	human["surface"] = b.String()
	b.Reset()
	if err := Impact(&b, r, root); err != nil {
		t.Fatal(err)
	}
	human["impact"] = b.String()
	b.Reset()
	if err := Who(&b, r, root, model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	human["who"] = b.String()
	b.Reset()
	if err := SurfaceJSON(&b, r); err != nil {
		t.Fatal(err)
	}
	machine["surface"] = append([]byte(nil), b.Bytes()...)
	b.Reset()
	if err := ImpactJSON(&b, r, root); err != nil {
		t.Fatal(err)
	}
	machine["impact"] = append([]byte(nil), b.Bytes()...)
	b.Reset()
	if err := WhoJSON(&b, r, root, model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	machine["who"] = append([]byte(nil), b.Bytes()...)
	return human, machine
}

// copyFixture copies a committed fixture of internal/collect into a
// temporary directory, resolved through symbolic links as collect's own
// tests resolve fixture paths, and returns the copy's root beside the
// directory as t.TempDir spelled it. The copy joins tempRoots, so
// TestNoMachineLocalPathInADocument counts it among the paths no document
// may carry.
func copyFixture(t *testing.T, name string) (dst, spelled string) {
	t.Helper()
	src, err := filepath.Abs(filepath.Join("..", "collect", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	spelled = t.TempDir()
	dst, err = filepath.EvalSymlinks(spelled)
	if err != nil {
		t.Fatal(err)
	}
	tempRoots = append(tempRoots, dst, spelled)
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	return dst, spelled
}

// loads reports whether a collection loaded the package at path.
func loads(r *collect.Result, path string) bool {
	for _, p := range r.Packages {
		if p.Path == path {
			return true
		}
	}
	return false
}

// §11 "`GOFLAGS=-overlay=...` present": "the overlay recorded by relative
// path and content digest, never absolutely, in both output formats". §2.2.1
// is the authority on the form: "-modfile and -overlay are recorded by
// identity (canonical relative path and content digest), never by absolute
// path".
//
// Driven from a real repository fixture through Collect to the renderers.
// vendorplain is copied and the overlay written into the copy, at its root:
// an overlay inside the analysis root is what a relative path needs, since
// one outside it is recorded by digest alone with no path
// (TestModfileAndOverlayIdentityIsEmitted), and no committed fixture carries
// one. The test-written overlay is test input, as the registry's
// writtenConfig reading has a configuration, and the copy is the fixture
// under the owner's ruling of 2026-10-03, gap batch 5: 1. vendorplain and
// not twotargets because the row names both output formats and twotargets
// reaches no external package, so it has no impact or who output; and
// because vendorplain is a plain module in vendor mode, with no go.work in
// use and no -mod=mod inherited, the two pairs buildctx.Resolve refuses
// beside an -overlay (DEFECTS.md D48, D53). The overlay replaces
// cmd/v/main.go by a file that drops the corp.example/auth/jwt import; that
// jwt is loaded without it and not with it is the guard that the identity
// recorded is of an overlay in effect (D31), not merely named.
//
// GOFLAGS names the overlay relatively, as the Go command reads it in the
// directory it runs in (D26), which here is the analysis root. The recorded
// path is asserted equal to ov.json, which is relative and not absolute;
// the digest equal to the sha256 of the bytes written; and no output
// carries the copy's directory, as t.TempDir spelled it or resolved.
func TestAnOverlayIsRecordedByRelativePathAndDigestInBothFormats(t *testing.T) {
	dst, spelled := copyFixture(t, "vendorplain")
	overlay := []byte(`{"Replace":{"cmd/v/main.go":"overlay/main.go"}}`)
	for path, body := range map[string][]byte{
		"overlay/main.go": []byte("package main\n\nimport \"corp.example/auth\"\n\nfunc main() { auth.Check() }\n"),
		"ov.json":         overlay,
	} {
		full := filepath.Join(dst, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func() *collect.Result {
		t.Helper()
		r, err := collect.Collect(collect.Options{Dir: dst, Patterns: []string{"./cmd/v"}})
		if err != nil {
			t.Fatalf("GOFLAGS=%q: %v", os.Getenv("GOFLAGS"), err)
		}
		return r
	}

	t.Setenv("GOFLAGS", "")
	if !loads(run(), "corp.example/auth/jwt") {
		t.Fatal("control: the committed fixture does not load corp.example/auth/jwt")
	}
	t.Setenv("GOFLAGS", "-overlay=ov.json")
	r := run()
	if loads(r, "corp.example/auth/jwt") {
		t.Fatal("the overlay was not applied: corp.example/auth/jwt is still loaded")
	}

	sum := sha256.Sum256(overlay)
	digest := hex.EncodeToString(sum[:])
	got := r.Context.Overlay
	if got == nil || got.RelPath != "ov.json" || filepath.IsAbs(got.RelPath) || got.Digest != digest {
		t.Fatalf("recorded overlay = %+v, want rel path ov.json and digest %s", got, digest)
	}

	human, machine := everyFormat(t, r)
	for name, out := range human {
		if !strings.Contains(out, "overlay: ov.json ("+digest[:16]+")") {
			t.Errorf("the %s screen does not show the overlay by relative path and digest:\n%s", name, out)
		}
	}
	for name, blob := range machine {
		ov := readIdentity(t, name, blob).Overlay
		if ov == nil || ov.RelPath == nil || *ov.RelPath != "ov.json" || ov.Digest != digest {
			t.Errorf("the %s document's effective_context.overlay = %+v, want rel_path ov.json and digest %s",
				name, ov, digest)
		}
	}
	for _, abs := range []string{dst, spelled} {
		for name, out := range human {
			if strings.Contains(out, abs) {
				t.Errorf("the %s screen carries the absolute path %s", name, abs)
			}
		}
		for name, blob := range machine {
			if bytes.Contains(blob, []byte(abs)) {
				t.Errorf("the %s document carries the absolute path %s", name, abs)
			}
		}
	}
}

// §11 "results from two toolchain versions": "the toolchain version recorded
// in every result, in both output formats". The row no longer asks that two
// results be compared; it asks that each record the version, so that holding
// two is enough. No test runs two toolchains, and none is needed for that.
//
// "Every result" is read over the render matrix: every surface, impact and
// who screen screens() renders and every surface document documents()
// encodes, plus the impact and who documents of one result, which
// documents() does not encode. The version each must carry is the one that
// performed the analysis: `go env GOVERSION`, run by the test itself through
// os/exec rather than gotool, under GOTOOLCHAIN=local, the setting the
// collection runs every Go command under (gotool.Offline), so that a
// GOTOOLCHAIN in the environment that would switch the test's own go command
// cannot make the two disagree about which toolchain ran.
func TestTheToolchainVersionIsRecordedInEveryResultInBothFormats(t *testing.T) {
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	want := strings.TrimSpace(string(out))
	if err != nil || want == "" {
		t.Fatalf("go env GOVERSION = %q, %v", want, err)
	}

	results := 0
	for _, s := range screens(t) {
		results++
		if s.res.Context.EffectiveToolchain != want {
			t.Errorf("%s: the result records toolchain %q, want %q", s.name, s.res.Context.EffectiveToolchain, want)
		}
		if !strings.Contains(s.out, ", analysed with "+want+"\n") {
			t.Errorf("%s: the screen does not say it was analysed with %s:\n%s", s.name, want, s.out)
		}
	}
	for _, d := range documents(t) {
		results++
		if tc := readIdentity(t, d.name, d.blob).Toolchain; tc == nil || *tc != want {
			t.Errorf("%s: effective_context.toolchain = %v, want %q", d.name, tc, want)
		}
	}
	_, machine := everyFormat(t, collectTarget(t, "vendorplain", []string{"./cmd/v"}))
	for name, blob := range machine {
		results++
		if tc := readIdentity(t, name, blob).Toolchain; tc == nil || *tc != want {
			t.Errorf("the %s document's effective_context.toolchain = %v, want %q", name, tc, want)
		}
	}
	if results == 0 {
		t.Fatal("nothing was rendered")
	}
}
