package ownership

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

const valid = `{"ownership":{"first_party":["example.com/app/*"]}}`

func write(t *testing.T, dir, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, FileName)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// The conflict table of §4.6, case by case. It is the part that must be
// exhaustive: the code is small, the table is the decision.
func TestConflictTable(t *testing.T) {
	t.Run("zero candidates, no --config: no configuration", func(t *testing.T) {
		root := t.TempDir()
		got, err := Discover(Options{AnalysisRoot: root})
		if err != nil || got != nil {
			t.Fatalf("got %v, %v; want nil, nil", got, err)
		}
	})

	t.Run("one candidate, no --config: select it", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || got.Path != "app/.depmag.json" {
			t.Fatalf("got %+v", got)
		}
		if len(got.Sources) != 1 || got.Sources[0].Kind != "module" ||
			got.Sources[0].Owner != "example.com/app" {
			t.Errorf("provenance not recorded: %+v", got.Sources)
		}
	})

	t.Run("two candidates: conflict", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, root, valid)
		write(t, mod, valid)
		_, err := Discover(Options{
			AnalysisRoot: root, WorkspaceActive: true,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
		})
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("want ConflictError, got %v", err)
		}
		joined := strings.Join(c.Locators, " ")
		for _, want := range []string{"workspace:", "module:example.com/app:"} {
			if !strings.Contains(joined, want) {
				t.Errorf("both must be named by locator, got %v", c.Locators)
			}
		}
		if strings.Contains(joined, root) {
			t.Errorf("a directory leaked into the diagnostic: %v", c.Locators)
		}
	})

	t.Run("a member owning no matched package is not a candidate", func(t *testing.T) {
		root := t.TempDir()
		app := filepath.Join(root, "app")
		other := filepath.Join(root, "other")
		write(t, app, valid)
		write(t, other, valid) // not among MatchedModules
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: app}},
		})
		if err != nil {
			t.Fatalf("an unrelated member must not conflict: %v", err)
		}
		if got == nil || got.Path != "app/.depmag.json" {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("zero candidates plus --config: select --config", func(t *testing.T) {
		root := t.TempDir()
		ext := filepath.Join(t.TempDir(), "cfg")
		write(t, ext, valid)
		got, err := Discover(Options{
			AnalysisRoot: root, Explicit: filepath.Join(ext, FileName),
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Path != "" {
			t.Errorf("a configuration outside the analysis root must record no path, got %q", got.Path)
		}
		if len(got.Sources) != 1 || got.Sources[0].Kind != "explicit" || got.Sources[0].Owner != "" {
			t.Errorf("an explicit source has no owner: %+v", got.Sources)
		}
		if len(got.Digest) != 64 {
			t.Errorf("digest must be a full sha256, got %d chars", len(got.Digest))
		}
	})

	t.Run("--config equal to the candidate: accepted, both origins", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		p := write(t, mod, valid)
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       p,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Sources) != 2 {
			t.Fatalf("one file reached two ways must record both: %+v", got.Sources)
		}
		if got.Sources[0].Kind != "module" || got.Sources[1].Kind != "explicit" {
			t.Errorf("sources must be ordered workspace, module, explicit: %+v", got.Sources)
		}
	})

	t.Run("--config elsewhere: conflict", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		ext := filepath.Join(t.TempDir(), "cfg")
		write(t, ext, valid)
		_, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       filepath.Join(ext, FileName),
		})
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("want ConflictError, got %v", err)
		}
	})

	t.Run("two candidates plus a matching --config: conflict anyway", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, root, valid)
		p := write(t, mod, valid)
		_, err := Discover(Options{
			AnalysisRoot: root, WorkspaceActive: true,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       p,
		})
		var c *ConflictError
		if !errors.As(err, &c) {
			t.Fatalf("--config cannot break a tie it was not asked to break: %v", err)
		}
	})
}

// One file, several origins. Deduplication collapses candidate paths, not
// provenance: a go.work containing `use .` makes the analysis root and a module
// root one directory.
func TestUseDotRecordsBothOrigins(t *testing.T) {
	root := t.TempDir()
	write(t, root, valid)
	got, err := Discover(Options{
		AnalysisRoot: root, WorkspaceActive: true,
		MatchedModules: []MatchedModule{{Path: "example.com/dual", Dir: root}},
	})
	if err != nil {
		t.Fatalf("one directory reached twice is not a conflict: %v", err)
	}
	if len(got.Sources) != 2 {
		t.Fatalf("both origins must be recorded: %+v", got.Sources)
	}
	want := []model.ConfigSource{{Kind: "workspace"}, {Kind: "module", Owner: "example.com/dual"}}
	for i := range want {
		if got.Sources[i] != want[i] {
			t.Errorf("sources[%d] = %+v, want %+v", i, got.Sources[i], want[i])
		}
	}
}

// A discovered configuration that cannot be read is an error, never "no
// configuration": continuing would report a surface computed without an
// assertion the project made.
func TestDiscoveredFailuresAreErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  string
	}{
		{"a directory", func(t *testing.T, dir string) {
			if err := os.MkdirAll(filepath.Join(dir, FileName), 0o755); err != nil {
				t.Fatal(err)
			}
		}, "directory"},
		{"invalid JSON", func(t *testing.T, dir string) { write(t, dir, "{not json") }, "valid configuration"},
		{"unknown field", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":[]},"extra":1}`)
		}, "valid configuration"},
		{"malformed pattern", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":["exa*mple.com/x"]}}`)
		}, "malformed ownership pattern"},
		{"star not final", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":["example.com/*/x"]}}`)
		}, "malformed ownership pattern"},
		{"contradictory classes", func(t *testing.T, dir string) {
			write(t, dir, `{"ownership":{"first_party":["a.com/x"],"external":["a.com/x"]}}`)
		}, "contradicts itself"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mod := filepath.Join(root, "app")
			if err := os.MkdirAll(mod, 0o755); err != nil {
				t.Fatal(err)
			}
			tc.setup(t, mod)
			got, err := Discover(Options{
				AnalysisRoot:   root,
				MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			})
			if err == nil {
				t.Fatalf("want an error, got %+v", got)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("diagnostic must say what is wrong: %v", err)
			}
			if strings.Contains(err.Error(), root) {
				t.Errorf("a directory leaked into the diagnostic: %v", err)
			}
		})
	}
}

// Containment runs before deduplication, so a file escaping its own root is
// rejected on its own terms and can never be merged into a legitimate
// candidate it happens to resolve onto.
func TestContainmentPrecedesDeduplication(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "elsewhere")
	target := write(t, outside, valid)

	mod := filepath.Join(root, "app")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(mod, FileName)); err != nil {
		t.Skipf("symlinks unavailable here: %v", err)
	}

	_, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	var c *ContainmentError
	if !errors.As(err, &c) {
		t.Fatalf("a candidate escaping its root must be rejected, got %v", err)
	}
}

// The digest and the parse must come from the same bytes WITHIN one discovery.
//
// An earlier version of this test changed the file between two independent
// calls and compared the results. That passes against an implementation that
// reads twice inside a single call, so it demonstrated nothing about the
// property it was named for.
//
// The boundary is the read itself. A reader that returns different bytes on a
// second call separates the two implementations: reading once yields a digest
// and a parse that agree with the first content, reading twice cannot.
func TestReadOnceWithinASingleDiscovery(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	write(t, mod, valid)

	const first = `{"ownership":{"first_party":["first.example/*"]}}`
	const second = `{"ownership":{"first_party":["second.example/*"]}}`

	var reads int
	original := readFile
	readFile = func(string) ([]byte, error) {
		reads++
		if reads == 1 {
			return []byte(first), nil
		}
		return []byte(second), nil
	}
	t.Cleanup(func() { readFile = original })

	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if reads != 1 {
		t.Errorf("the file was read %d times in one discovery; digest and parse "+
			"can then disagree", reads)
	}
	wantDigest := sha256.Sum256([]byte(first))
	if got.Digest != hex.EncodeToString(wantDigest[:]) {
		t.Error("the digest does not match the bytes the first read returned")
	}
	if len(got.DeclaredRules) != 1 || got.DeclaredRules[0].Pattern != "first.example/*" {
		t.Errorf("the parse did not follow the bytes that were hashed: %+v", got.DeclaredRules)
	}
}

// The analysis root must be canonicalised before any path is compared against
// it, or every relative path looks as though it escaped and no path is ever
// recorded.
//
// This case is constructed explicitly rather than relying on the platform.
// macOS gives it away for free, because t.TempDir() sits under /var which is a
// symlink to /private/var; on Linux it does not, so without this test the
// regression would pass CI unnoticed.
func TestAnalysisRootIsCanonicalisedBeforeComparison(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlinks unavailable here: %v", err)
	}

	write(t, filepath.Join(real, "app"), valid)

	got, err := Discover(Options{
		AnalysisRoot:   link, // reached through the symlink
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: filepath.Join(link, "app")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("no configuration selected through a symlinked analysis root")
	}
	if got.Path != "app/.depmag.json" {
		t.Errorf("path = %q, want app/.depmag.json; the root was compared "+
			"unresolved, so the file looked as though it escaped", got.Path)
	}
}

func TestDeclaredRulesKeepCanonicalOrder(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	// The keys are inverted deliberately. With first_party written first, an
	// implementation that preserved key order would pass too, and the test
	// would not distinguish canonical order from file order (spec §4.6).
	write(t, mod, `{"ownership":{"external":["c.com/*"],"first_party":["a.com/*","b.com/*"]}}`)
	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []model.OwnershipRule{
		{Class: "first_party", Pattern: "a.com/*"},
		{Class: "first_party", Pattern: "b.com/*"},
		{Class: "external", Pattern: "c.com/*"},
	}
	for i := range want {
		if got.DeclaredRules[i] != want[i] {
			t.Errorf("rule %d = %+v, want %+v", i, got.DeclaredRules[i], want[i])
		}
	}
}

// A directory whose name begins with `..` is inside the analysis root, so a
// configuration under it keeps its path, in the record and in the locator
// (DEFECTS.md D24).
func TestADotDotPrefixedDirectoryIsInsideTheRoot(t *testing.T) {
	t.Run("recorded path", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "..cache", "app")
		write(t, mod, valid)
		got, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got.Path != "..cache/app/.depmag.json" {
			t.Errorf("path = %q, want ..cache/app/.depmag.json", got.Path)
		}
	})

	// Outside the root, an invalid file is named by the full sha256 of the
	// bytes read, the digest §4.6 defines, and not by anything derived from
	// where it sits (DEFECTS.md D29).
	t.Run("--config locator", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		inside := write(t, filepath.Join(root, "..cache"), "{")
		outside := write(t, base, "{")
		sum := sha256.Sum256([]byte("{"))
		for _, tc := range []struct{ path, want, not string }{
			{inside, "--config:..cache/.depmag.json:", ""},
			{outside, "--config:" + hex.EncodeToString(sum[:]) + ": ", "--config:../"},
		} {
			_, err := Discover(Options{AnalysisRoot: root, Explicit: tc.path})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("%s: got %v, want %q", tc.path, err, tc.want)
			}
			if tc.not != "" && err != nil && strings.Contains(err.Error(), tc.not) {
				t.Errorf("a configuration outside the root was named by path: %v", err)
			}
		}
	})
}

// An explicit configuration outside the analysis root that DepMag has not
// read, or could not read, has no digest to be named by. It is named by the
// file name typed after --config, with a space, so that it does not read as a
// file at the analysis root; inside the root the relative path names it, read
// or not (DEFECTS.md D29).
func TestAnUnreadExplicitConfigurationIsNamedByItsFileName(t *testing.T) {
	// failRead makes every read fail as os.ReadFile does, with a *PathError
	// carrying the real path, and counts the reads.
	failRead := func(t *testing.T) *int {
		t.Helper()
		reads := 0
		original := readFile
		readFile = func(name string) ([]byte, error) {
			reads++
			return nil, &os.PathError{Op: "open", Path: name, Err: os.ErrPermission}
		}
		t.Cleanup(func() { readFile = original })
		return &reads
	}

	t.Run("unreadable, outside the root", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(base, "c.json"), []byte(valid), 0o644); err != nil {
			t.Fatal(err)
		}
		failRead(t)
		// Typed relative to the analysis root: the name is the file name of
		// the argument, not the argument.
		_, err := Discover(Options{AnalysisRoot: root, Explicit: filepath.Join("..", "c.json")})
		if err == nil || err.Error() != "--config c.json: permission denied" {
			t.Fatalf("got %v, want %q", err, "--config c.json: permission denied")
		}
		if !errors.Is(err, os.ErrPermission) {
			t.Errorf("the read error is no longer wrapped: %v", err)
		}
	})

	t.Run("unreadable, inside the root: the relative path, unchanged", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "sub"), valid)
		failRead(t)
		_, err := Discover(Options{AnalysisRoot: root, Explicit: filepath.Join("sub", FileName)})
		if err == nil || !strings.HasPrefix(err.Error(), "--config:sub/.depmag.json: ") {
			t.Fatalf("got %v, want the relative locator", err)
		}
	})

	// A conflict is reported before either file is read. A named pipe passes
	// explicitCandidate's existence check, so a read on this path could block;
	// the zero-read assertion guards that, without a real pipe.
	t.Run("conflict, --config outside the root", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "root")
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		ext := filepath.Join(base, "c.json")
		if err := os.WriteFile(ext, []byte(valid), 0o644); err != nil {
			t.Fatal(err)
		}
		reads := failRead(t)
		_, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       ext,
		})
		var conflict *ConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("got %v, want a conflict", err)
		}
		want := []string{"--config c.json", "module:example.com/app:" + FileName}
		if strings.Join(conflict.Locators, "|") != strings.Join(want, "|") {
			t.Errorf("locators = %q, want %q", conflict.Locators, want)
		}
		if *reads != 0 {
			t.Errorf("a configuration was read %d times before the conflict was reported", *reads)
		}
	})

	t.Run("conflict, --config inside the root: the relative path, unchanged", func(t *testing.T) {
		root := t.TempDir()
		mod := filepath.Join(root, "app")
		write(t, mod, valid)
		other := write(t, filepath.Join(root, "other"), valid)
		reads := failRead(t)
		_, err := Discover(Options{
			AnalysisRoot:   root,
			MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
			Explicit:       other,
		})
		var conflict *ConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("got %v, want a conflict", err)
		}
		want := []string{"--config:other/" + FileName, "module:example.com/app:" + FileName}
		if strings.Join(conflict.Locators, "|") != strings.Join(want, "|") {
			t.Errorf("locators = %q, want %q", conflict.Locators, want)
		}
		if *reads != 0 {
			t.Errorf("a configuration was read %d times before the conflict was reported", *reads)
		}
	})
}

func TestExplicitFailures(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct{ name, path, want string }{
		{"missing", filepath.Join(root, "nope.json"), "no such file"},
		{"a directory", root, "is a directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Discover(Options{AnalysisRoot: root, Explicit: tc.path})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// A discovered configuration whose permissions forbid reading it is an error
// too, naming its locator and the cause. Apart from TestDiscoveredFailuresAreErrors
// because the wrapped read error prints the file's absolute path, which that
// test refuses: DEFECTS.md D27, open on O8. The file is in a directory the
// test owns, and its mode is restored on cleanup, so a failed test leaves
// nothing unreadable behind.
func TestADiscoveredConfigThatCannotBeReadIsAnError(t *testing.T) {
	root := t.TempDir()
	mod := filepath.Join(root, "app")
	file := write(t, mod, valid)
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(file, 0o644) })
	if f, err := os.Open(file); err == nil {
		f.Close()
		t.Skip("a file with mode 000 is still readable here (running as root?); the unreadable case cannot be made")
	}
	got, err := Discover(Options{
		AnalysisRoot:   root,
		MatchedModules: []MatchedModule{{Path: "example.com/app", Dir: mod}},
	})
	if err == nil {
		t.Fatalf("want an error, got %+v", got)
	}
	if !strings.Contains(err.Error(), "module:example.com/app:"+FileName) || !errors.Is(err, os.ErrPermission) {
		t.Errorf("diagnostic must name the candidate and the permission failure: %v", err)
	}
}
