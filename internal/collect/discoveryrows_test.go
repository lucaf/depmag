package collect

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
)

// The discovery rows of §11 whose subject is where a configuration comes
// from, driven through Collect on fixtures that place a .depmag.json where
// each row needs one. §4.6's candidate set is the analysis root when a
// workspace is active, plus the root of every module owning a matched
// package; whether the analysis root holds a file decides every target of a
// workspace, so the rows need two workspaces:
//
//	cfgmember   no file at the analysis root. Members a (a file) and c (none,
//	            importing a); ../cfgoutside (a file) is a member outside the
//	            analysis root.
//	cfgroot     `use .` and a file at the analysis root, which is also the
//	            root module's directory; member b carries its own file.
//
// cfgmodcache is the third: a module whose one dependency is resolved from a
// module cache and carries a file there.

// digestOf is the sha256 of a fixture file's bytes, as a configuration's
// digest records it (§4.6).
func digestOf(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture broken: %v", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// wantDiscoveryConflict asserts that Collect refused with a discovery
// conflict naming exactly the given locators, in any order, and returned no
// result. A --config locator is written as its prefix, "--config:", since
// its remainder is D29's.
func wantDiscoveryConflict(t *testing.T, res *Result, err error, want ...string) {
	t.Helper()
	wantNoResult(t, res, err)
	var conflict *ownership.ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("error = %v, want an ownership conflict", err)
	}
	got := make([]string, 0, len(conflict.Locators))
	for _, l := range conflict.Locators {
		if strings.HasPrefix(l, "--config:") {
			l = "--config:"
		}
		got = append(got, l)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("conflict names %v, want exactly %v", conflict.Locators, want)
	}
}

// §11 "config in the target's owning module only": selected. The owning
// module is a workspace member whose directory is not the analysis root, and
// the analysis root holds no file, so the member's file is the only
// candidate.
func TestAConfigInTheOwningModuleOnlyIsSelected(t *testing.T) {
	root := fixture(t, "cfgmember")
	if _, err := os.Stat(filepath.Join(root, ownership.FileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fixture broken: the analysis root must hold no configuration (%v)", err)
	}
	res := collectFixture(t, "cfgmember", Options{Patterns: []string{"./a/..."}})
	if res.Config == nil {
		t.Fatal("no configuration selected; want the owning module's")
	}
	if want := []model.ConfigSource{{Kind: "module", Owner: "example.com/cfm/a"}}; !slices.Equal(res.Config.Sources, want) {
		t.Errorf("sources = %+v, want %+v", res.Config.Sources, want)
	}
	if res.Config.Path != "a/"+ownership.FileName {
		t.Errorf("path = %q, want %q", res.Config.Path, "a/"+ownership.FileName)
	}
	if want := digestOf(t, filepath.Join(root, "a", ownership.FileName)); res.Config.Digest != want {
		t.Errorf("digest = %s, want the member's file, %s", res.Config.Digest, want)
	}
}

// §11 "config only in a workspace member owning no matched package": not a
// candidate, no conflict. ./c/... matches only c, which imports a, so a is a
// reachable workspace member with a file of its own; the result has no
// configuration.
func TestAConfigOnlyInAMemberOwningNoMatchedPackageIsNotACandidate(t *testing.T) {
	res := collectFixture(t, "cfgmember", Options{Patterns: []string{"./c/..."}})
	a := moduleNamed(t, res, "example.com/cfm/a")
	if a.Ownership == model.FirstParty {
		t.Fatalf("fixture broken: example.com/cfm/a must be reachable and not matched, got %+v", a)
	}
	if res.Config != nil {
		t.Errorf("configuration %+v selected; a member owning no matched package is not a candidate",
			res.Config)
	}
}

// §11 "`--config` different from the single candidate": conflict, exit 2.
// The single candidate is the owning member's file; --config is another file,
// outside the analysis root. Neither wins.
func TestAConfigDifferentFromTheSingleCandidateConflicts(t *testing.T) {
	res, err := Collect(Options{
		Dir: fixture(t, "cfgmember"), Patterns: []string{"./a/..."},
		Config: explicitConfig(t, `{"ownership": {"external": ["absent.example/*"]}}`),
	})
	wantDiscoveryConflict(t, res, err, "module:example.com/cfm/a:"+ownership.FileName, "--config:")
}

// §11 "workspace `use` naming a module outside the analysis root": a
// candidate with no path, identified by sources and digest. cfgmember's
// go.work uses ../cfgoutside, which carries a file; the target matches only
// that member.
func TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath(t *testing.T) {
	root := fixture(t, "cfgmember")
	outside := fixture(t, "cfgoutside")
	if rel, err := filepath.Rel(root, outside); err != nil || !strings.HasPrefix(rel, "..") {
		t.Fatalf("fixture broken: %s must lie outside the analysis root %s", outside, root)
	}
	res := collectFixture(t, "cfgmember", Options{Patterns: []string{"../cfgoutside/..."}})
	if res.Config == nil {
		t.Fatal("no configuration selected; want the outside member's")
	}
	if want := []model.ConfigSource{{Kind: "module", Owner: "example.com/cfgout"}}; !slices.Equal(res.Config.Sources, want) {
		t.Errorf("sources = %+v, want %+v", res.Config.Sources, want)
	}
	if res.Config.Path != "" {
		t.Errorf("path = %q, want none: the file is outside the analysis root", res.Config.Path)
	}
	if want := digestOf(t, filepath.Join(outside, ownership.FileName)); res.Config.Digest != want {
		t.Errorf("digest = %s, want %s", res.Config.Digest, want)
	}
	blob, err := json.Marshal(res.Config)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(blob), `"path"`) {
		t.Errorf("config = %s, carries a path", blob)
	}
}

// §11 "config at the analysis root and in the owning module": conflict,
// exit 2, both named by locator. ./b/... matches only member b, whose file
// and the analysis root's are two distinct candidates.
func TestAConfigAtTheRootAndInTheOwningModuleConflicts(t *testing.T) {
	res, err := Collect(Options{Dir: fixture(t, "cfgroot"), Patterns: []string{"./b/..."}})
	wantDiscoveryConflict(t, res, err,
		"workspace:"+ownership.FileName, "module:example.com/cfr/b:"+ownership.FileName)
}

// §11 "two candidates plus a matching `--config`": conflict anyway. --config
// names member b's own file, which does not break the tie between the two
// discovered candidates. The row says only "conflict anyway", so the
// assertion is that both discovered candidates are named, not that nothing
// else is.
func TestTwoCandidatesAndAMatchingConfigStillConflict(t *testing.T) {
	root := fixture(t, "cfgroot")
	res, err := Collect(Options{
		Dir: root, Patterns: []string{"./b/..."},
		Config: filepath.Join(root, "b", ownership.FileName),
	})
	wantNoResult(t, res, err)
	var conflict *ownership.ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("error = %v, want an ownership conflict", err)
	}
	for _, want := range []string{"workspace:" + ownership.FileName, "module:example.com/cfr/b:" + ownership.FileName} {
		if !slices.Contains(conflict.Locators, want) {
			t.Errorf("conflict names %v, want it to name the discovered candidate %s", conflict.Locators, want)
		}
	}
}

// §11 "`go.work` containing `use .`, analysis root and module root one
// directory": one candidate, sources records both origins. ./cmd/app is in
// the root module, whose directory is the analysis root.
func TestUseDotIsOneCandidateWithBothOrigins(t *testing.T) {
	root := fixture(t, "cfgroot")
	res := collectFixture(t, "cfgroot", Options{Patterns: []string{"./cmd/app"}})
	if res.Config == nil {
		t.Fatal("no configuration selected; want the analysis root's")
	}
	want := []model.ConfigSource{{Kind: "workspace"}, {Kind: "module", Owner: "example.com/cfr"}}
	if !slices.Equal(res.Config.Sources, want) {
		t.Errorf("sources = %+v, want %+v", res.Config.Sources, want)
	}
	if res.Config.Path != ownership.FileName {
		t.Errorf("path = %q, want %q", res.Config.Path, ownership.FileName)
	}
	if d := digestOf(t, filepath.Join(root, ownership.FileName)); res.Config.Digest != d {
		t.Errorf("digest = %s, want %s", res.Config.Digest, d)
	}
}

// cachedModule is corp.example/cached v1.0.0, which cfgmodcache requires.
// Its hashes are in cfgmodcache's go.sum, so these bytes are fixed: a change
// here fails the download below on a checksum mismatch.
var cachedModule = map[string]string{
	"go.mod":           "module corp.example/cached\n\ngo 1.24\n",
	"cached.go":        "package cached\n\nfunc C() {}\n",
	ownership.FileName: "{\n  \"ownership\": {\n    \"first_party\": [\"corp.example/*\"]\n  }\n}\n",
}

// populateModuleCache puts corp.example/cached into a new module cache and
// returns its directory. The Go command fills it from a file-system proxy
// written here, as `go mod download` fills a developer's cache. GONOPROXY
// is pinned to none, as §9.2's offline settings pin it, so no GOPRIVATE or
// GONOPROXY in the environment sends the download past that proxy to a
// network. Collect then runs under the offline contract
// (§9.2), GOPROXY=off, and reads the module from that cache.
func populateModuleCache(t *testing.T, fixtureDir string) string {
	t.Helper()
	tmp := t.TempDir()
	v := filepath.Join(tmp, "proxy", "corp.example", "cached", "@v")
	if err := os.MkdirAll(v, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(v, "v1.0.0.zip"))
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"go.mod", "cached.go", ownership.FileName} {
		w, err := z.Create("corp.example/cached@v1.0.0/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(cachedModule[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"list":        "v1.0.0\n",
		"v1.0.0.mod":  cachedModule["go.mod"],
		"v1.0.0.info": `{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`,
	} {
		if err := os.WriteFile(filepath.Join(v, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cache := filepath.Join(tmp, "modcache")
	cmd := exec.Command("go", "mod", "download", "corp.example/cached")
	cmd.Dir = fixtureDir
	cmd.Env = append(os.Environ(),
		"GOPROXY=file://"+filepath.ToSlash(filepath.Join(tmp, "proxy")),
		"GOMODCACHE="+cache, "GOFLAGS=-modcacherw", "GOSUMDB=off",
		"GONOPROXY=none", "GOPRIVATE=", "GOWORK=off", "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("populating the module cache: %v\n%s", err, out)
	}
	return cache
}

// §11 "dependency carrying `.depmag.json` in the module cache": never a
// candidate. corp.example/cached is reachable and resolved from the module
// cache, not vendored and not replaced, and its file there asserts
// corp.example/* first-party. It is not a candidate, so no configuration is
// selected and the module stays external, decided by version.
func TestADependencyConfigInTheModuleCacheIsNeverACandidate(t *testing.T) {
	dir := fixture(t, "cfgmodcache")
	cache := populateModuleCache(t, dir)
	t.Setenv("GOMODCACHE", cache)

	if _, err := os.Stat(filepath.Join(cache, "corp.example", "cached@v1.0.0", ownership.FileName)); err != nil {
		t.Fatalf("fixture broken: the cached module must carry a configuration: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "vendor")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("fixture broken: cfgmodcache must not vendor its dependency (%v)", err)
	}

	res := collectFixture(t, "cfgmodcache", Options{Patterns: []string{"./cmd/app"}})
	if res.Context.Mode == "vendor" {
		t.Fatalf("fixture broken: module mode %q, want the module cache", res.Context.Mode)
	}
	cached := moduleNamed(t, res, "corp.example/cached")
	if cached.Version != "v1.0.0" || cached.Replace != nil {
		t.Fatalf("fixture broken: corp.example/cached = %+v, want v1.0.0 unreplaced", cached)
	}
	if res.Config != nil {
		t.Errorf("configuration %+v selected; a dependency's file is never a candidate", res.Config)
	}
	if cached.Ownership != model.External || cached.DecidedBy != model.ByVersion {
		t.Errorf("corp.example/cached = %s decided by %s, want external decided by version",
			cached.Ownership, cached.DecidedBy)
	}
}

// copyFixture copies a committed fixture into a directory the test owns and
// returns the copy's resolved path. A copy with the discovered configuration
// written into it is still the committed fixture's case; one reshaped to fit
// a row is not (owner's ruling of 2026-10-03, gap batch 5: 1).
func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dst, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dst, os.DirFS(fixture(t, name))); err != nil {
		t.Fatal(err)
	}
	return dst
}

// §11 "discovered config unreadable / a directory / invalid JSON / malformed
// pattern": exit 2, never "no configuration". vendorplain carries no
// configuration, and ./... there succeeds with none selected; each case is a
// copy of it with a .depmag.json added at its module root, which is the
// analysis root and the root of the module owning every matched package, so
// discovery finds the file as module example.com/vend's candidate. Each is
// refused by Collect with no result, naming that candidate and its own
// condition, and not as a candidate conflict, containment, a classification
// finding or the target. The unreadable file is the copy's own, so its mode
// never touches the committed fixture.
func TestADiscoveredConfigThatCannotBeUsedIsRefusedThroughCollect(t *testing.T) {
	const locator = "module:example.com/vend:" + ownership.FileName

	t.Run("none", func(t *testing.T) {
		res, err := Collect(Options{Dir: copyFixture(t, "vendorplain"), Patterns: []string{"./..."}})
		if err != nil {
			t.Fatalf("the copy with no configuration added: %v", err)
		}
		if res.Config != nil {
			t.Fatalf("the copy already selects a configuration %+v; the cases below measure nothing", res.Config)
		}
	})

	for _, c := range []struct {
		name string
		add  func(t *testing.T, file string)
		want string
	}{
		{"unreadable", func(t *testing.T, file string) {
			if err := os.WriteFile(file, []byte(`{"ownership":{}}`), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(file, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(file, 0o644) })
			if f, err := os.Open(file); err == nil {
				f.Close()
				t.Skip("a file with mode 000 is still readable here (running as root?); the unreadable case cannot be made")
			}
		}, "permission denied"},
		{"a directory", func(t *testing.T, file string) {
			if err := os.Mkdir(file, 0o755); err != nil {
				t.Fatal(err)
			}
		}, "is a directory, not a configuration"},
		{"invalid JSON", func(t *testing.T, file string) {
			if err := os.WriteFile(file, []byte("{not json"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "not a valid configuration"},
		{"malformed pattern", func(t *testing.T, file string) {
			if err := os.WriteFile(file, []byte(`{"ownership":{"first_party":["exa*mple.com/x"]}}`), 0o644); err != nil {
				t.Fatal(err)
			}
		}, `malformed ownership pattern "exa*mple.com/x"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := copyFixture(t, "vendorplain")
			c.add(t, filepath.Join(dir, ownership.FileName))
			res, err := Collect(Options{Dir: dir, Patterns: []string{"./..."}})
			wantNoResult(t, res, err)
			var fatal *ownership.FatalFindings
			var conflict *ownership.ConflictError
			var containment *ownership.ContainmentError
			if errors.As(err, &fatal) || errors.As(err, &conflict) || errors.As(err, &containment) ||
				errors.Is(err, ErrNoModule) || errors.Is(err, ErrNoMatch) {
				t.Errorf("error = %q, want the discovered file refused, not the candidates, the classification or the target", err)
			}
			if msg := err.Error(); !strings.Contains(msg, locator) || !strings.Contains(msg, c.want) {
				t.Errorf("error = %q, want %s named with %q", msg, locator, c.want)
			}
		})
	}
}

// §11 "discovered candidate resolving outside its own candidate root": exit
// 2, rejected before deduplication. cfgescape is a workspace whose members a,
// b and c each own a package matched by example.com/esc/..., so each module
// root is a candidate, in that order; b carries a configuration and a and c
// none, and as committed the analysis selects b's file alone. Each case is a
// copy with one escaping candidate written into it, a symbolic link onto b's
// file (owner's ruling of 2026-10-03, gap batch 5: 1): from a, which comes
// before b, and from c, which comes after it. Each resolves outside its own
// candidate root and onto the one legitimate candidate.
//
// That is what makes the order observable. ADR-0001 runs containment over
// each candidate first and deduplicates the survivors by real path. Run the
// other way round, the link would merge into b's candidate as a second origin
// of one file, and whether a containment check run afterwards on one origin
// per file caught it would depend on which origin it kept: the first misses
// c's link, the last misses a's. With a link on each side of b, a
// deduplication run first fails one case or the other whichever origin it
// keeps, and the analysis would succeed as the committed fixture does. The
// refusals are asserted here; the success of the committed fixture is the
// contrast, asserted first.
func TestACandidateEscapingItsRootIsRejectedBeforeDeduplication(t *testing.T) {
	patterns := []string{"example.com/esc/..."}

	t.Run("committed", func(t *testing.T) {
		res, err := Collect(Options{Dir: copyFixture(t, "cfgescape"), Patterns: patterns})
		if err != nil {
			t.Fatalf("the copy with no link added: %v", err)
		}
		want := []model.ConfigSource{{Kind: "module", Owner: "example.com/esc/b"}}
		if res.Config == nil || !slices.Equal(res.Config.Sources, want) {
			t.Fatalf("config = %+v, want b's file reached as %+v alone", res.Config, want)
		}
	})

	for _, from := range []string{"a", "c"} {
		t.Run("escaping link from "+from, func(t *testing.T) {
			dir := copyFixture(t, "cfgescape")
			target := filepath.Join(dir, "b", ownership.FileName)
			link := filepath.Join(dir, from, ownership.FileName)
			if err := os.Symlink(filepath.Join("..", "b", ownership.FileName), link); err != nil {
				t.Skipf("symlinks unavailable here: %v", err)
			}
			if real, err := filepath.EvalSymlinks(link); err != nil || real != target {
				t.Fatalf("fixture broken: %s's candidate must resolve onto b's file (got %q, %v)", from, real, err)
			}

			res, err := Collect(Options{Dir: dir, Patterns: patterns})
			wantNoResult(t, res, err)
			var containment *ownership.ContainmentError
			if !errors.As(err, &containment) {
				t.Fatalf("error = %v, want %s's candidate refused by containment", err, from)
			}
			if want := "module:example.com/esc/" + from + ":" + ownership.FileName; containment.Locator != want {
				t.Errorf("refused candidate = %q, want %q", containment.Locator, want)
			}
			var conflict *ownership.ConflictError
			if errors.As(err, &conflict) {
				t.Errorf("error = %q, want containment alone, not a candidate conflict", err)
			}
		})
	}
}
