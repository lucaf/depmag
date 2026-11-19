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
	if err := Impact(&b, renderProducer, r, root); err != nil {
		t.Fatal(err)
	}
	human["impact"] = b.String()
	b.Reset()
	if err := Who(&b, renderProducer, r, root, model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	human["who"] = b.String()
	b.Reset()
	if err := SurfaceJSON(&b, renderProducer, r); err != nil {
		t.Fatal(err)
	}
	machine["surface"] = append([]byte(nil), b.Bytes()...)
	b.Reset()
	if err := ImpactJSON(&b, renderProducer, r, root); err != nil {
		t.Fatal(err)
	}
	machine["impact"] = append([]byte(nil), b.Bytes()...)
	b.Reset()
	if err := WhoJSON(&b, renderProducer, r, root, model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	machine["who"] = append([]byte(nil), b.Bytes()...)
	return human, machine
}

// copyFixture copies a committed fixture of internal/collect into a
// temporary directory, resolved through symbolic links as collect's own
// tests resolve fixture paths, and returns the copy's root beside the
// directory as t.TempDir spelled it. The copy joins tempRoots as
// assertedVend's does; the outputs rendered from it are checked for its
// path by the test that made it, below, since none of them is among the
// documents TestNoMachineLocalPathInADocument scans.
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
// path". Relative to the analysis root (§2.2, §9.4), which here is the
// copy's root.
//
// Driven from a real repository fixture through Collect to the renderers.
// overlayplain is copied and nothing is written: the overlays and the source
// they put in place of cmd/v/main.go are committed fixture bytes, so the
// identity under test is one a checkout can inspect, by the owner's ruling
// of 2026-10-09 refusing an overlay assembled from t.TempDir paths. The
// replacement, _overlay/main.go, drops the corp.example/auth/jwt import; that
// jwt is loaded without an overlay and not with it is the guard that the
// identity recorded is of an overlay in effect (D31), not merely named. It
// lies under a directory `./...` does not match. An overlay inside the
// analysis root is what a relative path needs: one outside it is recorded by
// digest alone with no path (TestModfileAndOverlayIdentityIsEmitted,
// DEFECTS.md D27).
//
// overlayplain is vendorplain with those three files added, and not
// vendorplain itself, which other tests collect on ./...; and not twotargets,
// because the row names both output formats and twotargets reaches no
// external package, so it has no impact or who output. It is a plain module
// in vendor mode, with no go.work in use and no -mod=mod inherited, the two
// pairs buildctx.Resolve refuses beside an -overlay (D48, D53).
//
// Three spellings, each asserted alike: relative, as the Go command reads it
// in the directory it runs in (D26), which is the root; absolute, so that a
// path recorded as spelled rather than relative to the root is caught, which
// the relative spelling alone cannot do (the code review of d233a77); and
// relative through `..` from cmd/v, so that a path relative to the Go
// command's directory rather than the analysis root is caught. The Go
// command takes an overlay's relative entries in its own directory too, so
// the first two name ov.json, whose entries are relative to the root, and the
// third names ovcmdv.json, whose entries are relative to cmd/v; each is
// recorded by its own path from the root. The digests are of the committed
// files, checked against the source tree rather than the copy; and no output
// carries the copy's directory, as t.TempDir spelled it or resolved.
func TestAnOverlayIsRecordedByRelativePathAndDigestInBothFormats(t *testing.T) {
	const (
		rootOverlay = "625e55673646f1f7f4984a3289508550f7954c50a26cb24811079b3213be7ede" // sha256 of ov.json
		cmdvOverlay = "09dfef908f0f43b3f25c0ab6f015c1bcf920703da33cb4be8be0e3568bd8ea37" // sha256 of ovcmdv.json
	)
	for name, want := range map[string]string{"ov.json": rootOverlay, "ovcmdv.json": cmdvOverlay} {
		b, err := os.ReadFile(filepath.Join("..", "collect", "testdata", "overlayplain", name))
		if err != nil {
			t.Fatal(err)
		}
		if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != want {
			t.Fatalf("the committed overlayplain/%s has sha256 %x, want %s", name, sum, want)
		}
	}
	dst, spelled := copyFixture(t, "overlayplain")

	run := func(dir string, patterns ...string) *collect.Result {
		t.Helper()
		r, err := collect.Collect(collect.Options{Dir: dir, Patterns: patterns})
		if err != nil {
			t.Fatalf("in %s under GOFLAGS=%q: %v", dir, os.Getenv("GOFLAGS"), err)
		}
		return r
	}
	t.Setenv("GOFLAGS", "")
	if !loads(run(dst, "./cmd/v"), "corp.example/auth/jwt") {
		t.Fatal("control: the committed fixture does not load corp.example/auth/jwt")
	}

	for _, c := range []struct {
		name, dir, overlay string
		patterns           []string
		relPath, digest    string
	}{
		{"relative", dst, "ov.json", []string{"./cmd/v"}, "ov.json", rootOverlay},
		{"absolute", dst, filepath.Join(dst, "ov.json"), []string{"./cmd/v"}, "ov.json", rootOverlay},
		{"relative through ..", filepath.Join(dst, "cmd", "v"), filepath.Join("..", "..", "ovcmdv.json"), []string{"."},
			"ovcmdv.json", cmdvOverlay},
	} {
		t.Setenv("GOFLAGS", "-overlay="+c.overlay)
		r := run(c.dir, c.patterns...)
		if loads(r, "corp.example/auth/jwt") {
			t.Fatalf("%s: the overlay was not applied: corp.example/auth/jwt is still loaded", c.name)
		}
		if got := r.Context.Overlay; got == nil || got.RelPath != c.relPath || got.Digest != c.digest {
			t.Fatalf("%s: recorded overlay = %+v, want rel path %s and digest %s", c.name, got, c.relPath, c.digest)
		}
		human, machine := everyFormat(t, r)
		for name, out := range human {
			if !strings.Contains(out, "overlay: "+c.relPath+" ("+c.digest[:16]+")") {
				t.Errorf("%s: the %s screen does not show the overlay by relative path and digest:\n%s", c.name, name, out)
			}
		}
		for name, blob := range machine {
			ov := readIdentity(t, name, blob).Overlay
			if ov == nil || ov.RelPath == nil || *ov.RelPath != c.relPath || ov.Digest != c.digest {
				t.Errorf("%s: the %s document's effective_context.overlay = %+v, want rel_path %s and digest %s",
					c.name, name, ov, c.relPath, c.digest)
			}
		}
		for _, abs := range []string{dst, spelled} {
			for name, out := range human {
				if strings.Contains(out, abs) {
					t.Errorf("%s: the %s screen carries the absolute path %s", c.name, name, abs)
				}
			}
			for name, blob := range machine {
				if bytes.Contains(blob, []byte(abs)) {
					t.Errorf("%s: the %s document carries the absolute path %s", c.name, name, abs)
				}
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
// who screen screens() renders, and every surface, impact and who document
// documents(), impactDocuments() and whoDocuments() encode. The version each
// must carry is the one that performed the analysis: `go env GOVERSION`,
// run by the test itself through os/exec rather than gotool, under
// GOTOOLCHAIN=local, the setting the collection runs every Go command under
// without --allow-download (gotool.Offline), as every collection here runs,
// so that a GOTOOLCHAIN in the environment that would
// switch the test's own go command cannot make the two disagree about which
// toolchain ran. Under `go test` that toolchain also built this binary, so a
// collection recording runtime.Version() instead passes here; the code
// review of d233a77 measured it failing only when the binary is run under
// another toolchain, which make check and CI never do. Known and left.
func TestTheToolchainVersionIsRecordedInEveryResultInBothFormats(t *testing.T) {
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	want := strings.TrimSpace(string(out))
	if err != nil || want == "" {
		t.Fatalf("go env GOVERSION = %q, %v", want, err)
	}

	for _, s := range screens(t) {
		if s.res.Context.EffectiveToolchain != want {
			t.Errorf("%s: the result records toolchain %q, want %q", s.name, s.res.Context.EffectiveToolchain, want)
		}
		if !strings.Contains(s.out, ", analysed with "+want+"\n") {
			t.Errorf("%s: the screen does not say it was analysed with %s:\n%s", s.name, want, s.out)
		}
	}
	check := func(name string, blob []byte) {
		t.Helper()
		if tc := readIdentity(t, name, blob).Toolchain; tc == nil || *tc != want {
			t.Errorf("%s: effective_context.toolchain = %v, want %q", name, tc, want)
		}
	}
	for _, d := range documents(t) {
		check(d.name, d.blob)
	}
	for _, d := range impactDocuments(t) {
		check(d.name, d.blob)
	}
	for _, d := range whoDocuments(t) {
		check(d.name, d.blob)
	}
}
