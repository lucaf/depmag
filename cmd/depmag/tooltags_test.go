package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// ADR-0018: every result records the tool tags and GOFIPS140 of the build it
// describes. The tests here are the rows of its *Fixtures* table, run through
// the command on internal/collect/testdata's tooltags and tooltagsreq, whose
// own comments describe them. The expected packages are written out. The expected
// list of tool tags follows the toolchain, so it is the Go command's own, asked
// by the test with another command than DepMag's (goToolTags).

// inheritNoSelection is inheritNoGoflags and no architecture level, experiment
// or GOFIPS140 either, in the process environment or from a GOENV file.
func inheritNoSelection(t *testing.T) {
	t.Helper()
	inheritNoGoflags(t)
	for _, name := range []string{"GOAMD64", "GOARM", "GOARM64", "GOEXPERIMENT", "GOFIPS140"} {
		t.Setenv(name, "") // so that the value is put back after the test
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
}

// ownModuleCache gives the test a module cache of its own. Under a frozen
// GOFIPS140 version the Go command unpacks that version from the toolchain into
// the module cache, offline, and makes the folders read-only, so they are made
// writable again before the test's directory is removed.
func ownModuleCache(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Cleanup(func() {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				err = os.Chmod(p, 0o755)
			}
			return err
		})
		if err != nil {
			t.Errorf("making the module cache removable: %v", err)
		}
	})
	t.Setenv("GOMODCACHE", dir)
}

// goenvFile sets GOENV to a file of the test's own that holds body.
func goenvFile(t *testing.T, body string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "goenv")
	writeFile(t, file, body)
	t.Setenv("GOENV", file)
	return file
}

// goOutput is the standard output of a Go command the test itself runs, in the
// working directory, under the environment DepMag gives `go list` by default
// and the entries of env.
func goOutput(t *testing.T, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Env = slices.Concat(os.Environ(), gotool.Offline, env)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %q: %v\n%s", args, err, stderr.String())
	}
	return string(out)
}

// goToolTags is the tool tags of a load of patterns as the Go command gives
// them for that load, each package's build context being the load's: without
// duplicates, in ascending byte order.
func goToolTags(t *testing.T, env []string, patterns ...string) []string {
	t.Helper()
	out := goOutput(t, env, append([]string{"list", "-pgo=off", "-deps", "-f", "{{context.ToolTags}}"}, patterns...)...)
	lines := slices.Compact(strings.Split(strings.TrimSuffix(out, "\n"), "\n"))
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "[") || !strings.HasSuffix(lines[0], "]") {
		t.Fatalf("go list prints %q for the tool tags, want one list", lines)
	}
	tags := strings.Fields(strings.Trim(lines[0], "[]"))
	slices.Sort(tags)
	return slices.Compact(tags)
}

// selection is what a `surface` result says of the files selected: the context
// fields, and the third-party packages it counts, those some direct root
// reaches, which under --tests=only are the test-only ones. Every third-party
// package of the two fixtures is a direct root's own.
type selection struct {
	Tags     []string
	ToolTags []string
	FIPS     string
	Surface  []string
	document string
}

// surfaceSelection runs `surface` with args in both formats, which must both
// exit 0 with nothing on standard error, and reads the document. It holds the
// screen to the same values: each on a line of its own, whole, after the first
// line of the build context and its `tags:` line if it has one.
func surfaceSelection(t *testing.T, args ...string) selection {
	t.Helper()
	blob := runOK(t, append([]string{"surface", "--json"}, args...)...)
	var doc struct {
		Context map[string]json.RawMessage `json:"effective_context"`
		Surface struct {
			Roots []struct {
				Packages []string `json:"reachable_packages"`
			} `json:"roots"`
		} `json:"surface"`
	}
	if err := json.Unmarshal([]byte(blob), &doc); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, blob)
	}
	s := selection{document: blob}
	for key, into := range map[string]any{"tags": &s.Tags, "tool_tags": &s.ToolTags, "gofips140": &s.FIPS} {
		if v := doc.Context[key]; len(v) == 0 || string(v) == "null" {
			t.Fatalf("%v: effective_context.%s is %q, want a value", args, key, v)
		} else if err := json.Unmarshal(v, into); err != nil {
			t.Fatalf("%v: effective_context.%s: %v", args, key, err)
		}
	}
	for _, r := range doc.Surface.Roots {
		s.Surface = append(s.Surface, r.Packages...)
	}
	slices.Sort(s.Surface)
	s.Surface = slices.Compact(s.Surface)

	screen := runOK(t, append([]string{"surface"}, args...)...)
	_, block, ok := strings.Cut(screen, "\nBuild context\n")
	_, rest, more := strings.Cut(block, "\n")
	if !ok || !more {
		t.Fatalf("%v: the screen has no build context:\n%s", args, screen)
	}
	want := "  tool tags: " + strings.Join(s.ToolTags, ", ") + "\n  GOFIPS140: " + s.FIPS + "\n"
	if len(s.ToolTags) == 0 {
		want = "  tool tags: none\n  GOFIPS140: " + s.FIPS + "\n"
	}
	if len(s.Tags) > 0 {
		want = "  tags: [" + strings.Join(s.Tags, " ") + "]\n" + want
	}
	if !strings.HasPrefix(rest, want) {
		t.Errorf("%v: after its first line the screen's build context is\n%s\nwant it to begin\n%s", args, rest, want)
	}
	if strings.Count(screen, "tool tags:") != 1 || strings.Count(screen, "GOFIPS140:") != 1 {
		t.Errorf("%v: the screen does not have each of the two lines once:\n%s", args, screen)
	}
	return s
}

// is fails the test unless s has the surface, written without the modules'
// common prefix, the tags, and the value of GOFIPS140 given.
func (s selection) is(t *testing.T, name string, surface, tags []string, fips string) {
	t.Helper()
	want := make([]string, len(surface))
	for i, p := range surface {
		want[i] = "corp.example/" + p
	}
	slices.Sort(want)
	if !slices.Equal(s.Surface, want) {
		t.Errorf("%s: the surface is %q, want %q", name, s.Surface, want)
	}
	if !slices.Equal(s.Tags, tags) {
		t.Errorf("%s: tags are %q, want %q", name, s.Tags, tags)
	}
	if s.FIPS != fips {
		t.Errorf("%s: gofips140 is %q, want %q", name, s.FIPS, fips)
	}
}

// changedTags fails the test unless the tool tags of b are those of a with
// exactly the tags gone removed and the tags added added.
func changedTags(t *testing.T, name string, a, b selection, gone, added []string) {
	t.Helper()
	want := slices.DeleteFunc(slices.Clone(a.ToolTags), func(tag string) bool { return slices.Contains(gone, tag) })
	if len(want) != len(a.ToolTags)-len(gone) {
		t.Fatalf("%s: the tool tags %q lack one of %q; the case tests nothing", name, a.ToolTags, gone)
	}
	want = append(want, added...)
	slices.Sort(want)
	if !slices.Equal(b.ToolTags, want) {
		t.Errorf("%s: the tool tags are %q, want %q", name, b.ToolTags, want)
	}
}

// targetFor is the arguments of the rows that do not say otherwise: tooltags'
// cmd/app for linux on arch.
func targetFor(arch string, more ...string) []string {
	return append(append([]string{"--goos=linux", "--goarch=" + arch}, more...), "./cmd/app")
}

// An architecture level or an experiment changes the third-party packages and
// the recorded tool tags together, and the tool tags are the ones files were
// selected by: not the host's, not a value `go env` reports and does not apply,
// and not a tag the user gave.
func TestToolTagsAreRecordedWithTheFilesTheySelect(t *testing.T) {
	const experiment = "goexperiment.greenteagc"
	// one runs the target for arch under the settings, each NAME=VALUE, and
	// holds the recorded list to the Go command's own for that load.
	one := func(t *testing.T, arch string, settings []string, more ...string) selection {
		t.Helper()
		for _, kv := range settings {
			name, value, _ := strings.Cut(kv, "=")
			t.Setenv(name, value)
		}
		s := surfaceSelection(t, targetFor(arch, more...)...)
		if want := goToolTags(t, []string{"GOOS=linux", "GOARCH=" + arch}, "./cmd/app"); !slices.Equal(s.ToolTags, want) {
			t.Errorf("%s %q: the tool tags are %q, the Go command's are %q", arch, settings, s.ToolTags, want)
		}
		return s
	}
	start := func(t *testing.T) {
		t.Helper()
		inheritNoSelection(t)
		t.Chdir(fixtureDir(t, "tooltags"))
	}
	usual := []string{"base", "greentea"}
	levelled := []string{"base", "greentea", "level3"}

	t.Run("GOAMD64", func(t *testing.T) {
		start(t)
		v1 := one(t, "amd64", []string{"GOAMD64=v1"})
		v1.is(t, "v1", usual, nil, "off")
		v3 := one(t, "amd64", []string{"GOAMD64=v3"})
		v3.is(t, "v3", levelled, nil, "off")
		changedTags(t, "v1 to v3", v1, v3, nil, []string{"amd64.v2", "amd64.v3"})
	})
	t.Run("GOEXPERIMENT", func(t *testing.T) {
		start(t)
		unset := one(t, "amd64", nil)
		unset.is(t, "unset", usual, nil, "off")
		without := one(t, "amd64", []string{"GOEXPERIMENT=nogreenteagc"})
		without.is(t, "nogreenteagc", []string{"base"}, nil, "off")
		changedTags(t, "unset to nogreenteagc", unset, without, []string{experiment}, nil)
	})
	t.Run("a level go env reports and the Go command does not apply", func(t *testing.T) {
		start(t)
		v1 := one(t, "amd64", []string{"GOAMD64=v1"})
		if err := os.Unsetenv("GOAMD64"); err != nil {
			t.Fatal(err)
		}
		goenvFile(t, "GOAMD64=v3\n")
		persisted := one(t, "amd64", nil)
		if got := goOutput(t, []string{"GOARCH=amd64"}, "env", "GOAMD64"); got != "v3\n" {
			t.Fatalf("go env GOAMD64 is %q with v3 in the GOENV file; the case tests nothing", got)
		}
		t.Setenv("GOENV", "off")
		unknown := one(t, "amd64", []string{"GOAMD64=v9"})
		if got := goOutput(t, []string{"GOARCH=amd64"}, "env", "GOAMD64"); got != "v9\n" {
			t.Fatalf("go env GOAMD64 is %q under GOAMD64=v9; the case tests nothing", got)
		}
		if persisted.document != v1.document || unknown.document != v1.document {
			t.Errorf("a level that is not applied changes the document; v1's:\n%s\nv3 in a GOENV file:\n%s\nv9:\n%s",
				v1.document, persisted.document, unknown.document)
		}
	})
	t.Run("the level of another architecture", func(t *testing.T) {
		start(t)
		amd64, arm64 := one(t, "amd64", nil), one(t, "arm64", nil)
		t.Setenv("GOARM64", "v9.0")
		if got := one(t, "amd64", nil); got.document != amd64.document {
			t.Errorf("GOARM64 changes the document for amd64:\n%s\nwithout it:\n%s", got.document, amd64.document)
		}
		got := one(t, "arm64", nil)
		got.is(t, "arm64 v9.0", usual, nil, "off")
		if slices.Contains(arm64.ToolTags, "arm64.v9.0") || !slices.Contains(got.ToolTags, "arm64.v9.0") {
			t.Errorf("the tool tags for arm64 are %q, and under GOARM64=v9.0 %q; want arm64.v9.0 in the second alone",
				arm64.ToolTags, got.ToolTags)
		}
	})
	t.Run("GOARM", func(t *testing.T) {
		start(t)
		soft := one(t, "arm", []string{"GOARM=7,softfloat"})
		hard := one(t, "arm", []string{"GOARM=7,hardfloat"})
		if soft.document != hard.document {
			t.Errorf("two values with the same tags give two documents:\n%s\n%s", soft.document, hard.document)
		}
		six := one(t, "arm", []string{"GOARM=6"})
		changedTags(t, "7 to 6", hard, six, []string{"arm.7"}, nil)
	})
	t.Run("a tool tag given by --tags", func(t *testing.T) {
		start(t)
		v1 := one(t, "amd64", []string{"GOAMD64=v1"})
		given := one(t, "amd64", nil, "--tags=amd64.v3")
		given.is(t, "--tags=amd64.v3", levelled, []string{"amd64.v3"}, "off")
		changedTags(t, "--tags=amd64.v3", v1, given, nil, nil)
	})
}

// GOFIPS140 changes the third-party packages through its tag, and the recorded
// value is the one the Go command reports, from wherever it was set. The names
// of one frozen version stay apart, and the tag is in neither list of tags
// unless the user gave it.
func TestGOFIPS140IsRecordedWithTheFilesItSelects(t *testing.T) {
	const fromFile = "a GOENV file alone"
	usual := []string{"base", "greentea"}
	frozen := []string{"base", "frozen", "greentea"}
	start := func(t *testing.T) selection {
		t.Helper()
		inheritNoSelection(t)
		ownModuleCache(t)
		t.Chdir(fixtureDir(t, "tooltags"))
		return surfaceSelection(t, targetFor("amd64")...)
	}
	for _, tc := range []struct {
		name    string
		process string // GOFIPS140 in the environment, unset where empty
		goenv   string // and in a GOENV file, GOENV being off where empty
		tags    []string
		surface []string
		want    string
	}{
		{name: "unset", surface: usual, want: "off"},
		{name: "v1.0.0", process: "v1.0.0", surface: frozen, want: "v1.0.0"},
		{name: fromFile, goenv: "v1.0.0", surface: frozen, want: "v1.0.0"},
		{name: "off over a GOENV file", process: "off", goenv: "v1.0.0", surface: usual, want: "off"},
		{name: "latest", process: "latest", surface: usual, want: "latest"},
		{name: "inprocess", process: "inprocess", surface: usual, want: "inprocess"},
		{name: "v1.26.0", process: "v1.26.0", surface: usual, want: "v1.26.0"},
		{name: "certified", process: "certified", surface: frozen, want: "certified"},
		{name: "v1.0.0-c2097c7c", process: "v1.0.0-c2097c7c", surface: frozen, want: "v1.0.0-c2097c7c"},
		{name: "the tag by --tags", tags: []string{"fips140v1.0"}, surface: frozen, want: "off"},
		{name: "the tag by --tags and v1.0.0", process: "v1.0.0", tags: []string{"fips140v1.0"}, surface: frozen, want: "v1.0.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unset := start(t)
			unset.is(t, "the control", usual, nil, "off")
			if tc.process != "" {
				t.Setenv("GOFIPS140", tc.process)
			}
			if tc.goenv != "" {
				goenvFile(t, "GOFIPS140="+tc.goenv+"\n")
			}
			var more []string
			if tc.tags != nil {
				more = []string{"--tags=" + strings.Join(tc.tags, ",")}
			}
			got := surfaceSelection(t, targetFor("amd64", more...)...)
			got.is(t, tc.name, tc.surface, tc.tags, tc.want)
			changedTags(t, tc.name, unset, got, nil, nil)
		})
	}

	t.Run("a value the Go command refuses", func(t *testing.T) {
		start(t)
		t.Setenv("GOFIPS140", "v9")
		for _, format := range [][]string{nil, {"--json"}} {
			noResult(t, append(append([]string{"surface"}, format...), targetFor("amd64")...), "invalid GOFIPS140")
		}
	})
}

// noResult runs args, which must exit 2 with nothing on standard output and a
// standard error that holds each of want, and returns that standard error.
func noResult(t *testing.T, args []string, want ...string) string {
	t.Helper()
	var out, errb bytes.Buffer
	if got := run(args, &out, &errb); got != exitError || out.Len() != 0 {
		t.Errorf("%q: exit %d, want %d and nothing on standard output:\n%s\nstderr: %s", args, got, exitError, out.String(), errb.String())
	}
	for _, s := range want {
		if !strings.Contains(errb.String(), s) {
			t.Errorf("%q: stderr does not hold %q:\n%s", args, s, errb.String())
		}
	}
	return errb.String()
}

// The command that reads the tool tags loads no package and does not read the
// whole module graph. Under an overlay that hides the toolchain's
// unsafe/unsafe.go, a target that does not reach `unsafe` has the result it has
// without the overlay, in each test mode, and one that does is refused by its
// own load, as before. tooltagsreq requires a module that is in no cache and
// that its target does not reach.
func TestToolTagsAreReadWithoutLoadingAPackage(t *testing.T) {
	t.Run("an overlay that hides unsafe", func(t *testing.T) {
		inheritNoSelection(t)
		t.Chdir(fixtureDir(t, "tooltags"))
		lib := func(mode string) []string {
			return []string{"--goos=linux", "--goarch=amd64", "--tests=" + mode, "./lib"}
		}
		without := map[string]selection{}
		for _, mode := range []string{"exclude", "include", "only"} {
			without[mode] = surfaceSelection(t, lib(mode)...)
		}
		unsafe := filepath.Join(strings.TrimSpace(goOutput(t, nil, "env", "GOROOT")), "src", "unsafe", "unsafe.go")
		if _, err := os.Stat(unsafe); err != nil {
			t.Fatal(err)
		}
		overlay := filepath.Join(t.TempDir(), "ov.json")
		writeFile(t, overlay, `{"Replace":{`+jsonString(unsafe)+`:""}}`)
		t.Setenv("GOFLAGS", "-overlay="+overlay)
		for mode, surface := range map[string][]string{"exclude": {"base"}, "include": {"base"}, "only": nil} {
			got := surfaceSelection(t, lib(mode)...)
			got.is(t, "--tests="+mode, surface, nil, "off")
			changedTags(t, "--tests="+mode, without[mode], got, nil, nil)
		}
		// The load's own failure, not the later command's.
		if msg := noResult(t, append([]string{"surface"}, targetFor("amd64")...), "go list -pgo=off -deps"); strings.Contains(msg, "tool tags") {
			t.Errorf("the failed load is reported as the tool tags':\n%s", msg)
		}
	})
	t.Run("a requirement in no module cache", func(t *testing.T) {
		inheritNoSelection(t)
		ownModuleCache(t)
		t.Chdir(fixtureDir(t, "tooltagsreq"))
		got := surfaceSelection(t, "--goos=linux", "--goarch=amd64", "./cmd/solo")
		got.is(t, "tooltagsreq", nil, nil, "off")
		if want := goToolTags(t, []string{"GOOS=linux", "GOARCH=amd64"}, "./cmd/solo"); !slices.Equal(got.ToolTags, want) {
			t.Errorf("the tool tags are %q, the Go command's are %q", got.ToolTags, want)
		}
		cmd := exec.Command("go", "list", "-m", "all")
		cmd.Env = append(os.Environ(), gotool.Offline...)
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Errorf("go list -m all succeeds, so the case does not tell it from go list -m:\n%s", out)
		}
	})
}

// The command that reads the tool tags runs in the load's environment. With a
// go.mod that names a toolchain nobody has and an inherited GOTOOLCHAIN=auto,
// any Go command outside it fails, looking for that toolchain.
func TestToolTagsAreOfTheToolchainInUse(t *testing.T) {
	inheritNoSelection(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(fixtureDir(t, "tooltags"))); err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "go.mod"), strings.Replace(string(mod), "go 1.24\n", "go 1.24\n\ntoolchain go1.99.0\n", 1))
	t.Chdir(dir)
	t.Setenv("GOTOOLCHAIN", "auto")
	t.Setenv("GOPROXY", "off") // the control below must not reach the network
	if out, err := exec.Command("go", "list", "-m").CombinedOutput(); err == nil || !strings.Contains(string(out), "go1.99.0") {
		t.Fatalf("go list -m outside the load's environment: %v\n%s\nwant a failure naming go1.99.0", err, out)
	}
	got := surfaceSelection(t, targetFor("amd64")...)
	got.is(t, "toolchain go1.99.0", []string{"base", "greentea"}, nil, "off")
	if want := goToolTags(t, []string{"GOOS=linux", "GOARCH=amd64"}, "./cmd/app"); !slices.Equal(got.ToolTags, want) {
		t.Errorf("the tool tags are %q, those of the toolchain in use are %q", got.ToolTags, want)
	}
	if !strings.Contains(got.document, `"declared_toolchain": "go1.99.0"`) {
		t.Errorf("the document does not declare go1.99.0; the case tests nothing:\n%s", got.document)
	}
}

// Every vendor fixture and every workspace fixture, in each test mode, has the
// two lines and the two fields: the Go command's own list, sorted and once
// whatever the number of members, each of which has it printed, and its own
// GOFIPS140. The fixtures are read from the tree, so a new one is run too, each
// on its first target in printedTargets; `tags` is the module without a vendor
// directory beside them. One that printedExcluded names is left out, and must
// have no result: there is none to hold the two.
func TestEveryLayoutAndTestModeRecordsToolTagsAndGOFIPS140(t *testing.T) {
	entries, err := os.ReadDir(fixtureDir(t, "."))
	if err != nil {
		t.Fatal(err)
	}
	modes := []string{"exclude", "include", "only"}
	ran, several := map[string]int{}, map[string]int{} // by layout; several members
	for _, e := range entries {
		has := func(name string) bool {
			_, err := os.Stat(filepath.Join(fixtureDir(t, e.Name()), name))
			return err == nil
		}
		layout := "module"
		switch workspace, vendor := has("go.work"), has("vendor"); {
		case workspace && vendor:
			layout = "vendored workspace"
		case workspace:
			layout = "workspace"
		case vendor:
			layout = "vendored module"
		case e.Name() != "tags":
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			inheritNoSelection(t)
			i := slices.IndexFunc(printedTargets, func(tgt struct{ dir, pattern string }) bool {
				return tgt.dir == e.Name() || strings.HasPrefix(tgt.dir, e.Name()+"/")
			})
			if i < 0 {
				if printedExcluded[e.Name()] == "" {
					t.Fatal("the fixture has no target in printedTargets and no reason in printedExcluded")
				}
				t.Chdir(fixtureDir(t, e.Name()))
				for _, mode := range modes {
					noResult(t, []string{"surface", "--tests=" + mode, "./..."})
					noResult(t, []string{"surface", "--json", "--tests=" + mode, "./..."})
				}
				return
			}
			t.Chdir(fixtureDir(t, printedTargets[i].dir))
			patterns := strings.Fields(printedTargets[i].pattern)
			want := goToolTags(t, nil, patterns...)
			fips := strings.TrimSpace(goOutput(t, nil, "env", "GOFIPS140"))
			members := 0
			if strings.HasSuffix(layout, "workspace") {
				members = strings.Count(goOutput(t, nil, "list", "-m"), "\n")
			}
			for _, mode := range modes {
				// surfaceSelection holds the screen's two lines to the two fields.
				got := surfaceSelection(t, append([]string{"--tests=" + mode}, patterns...)...)
				if !slices.Equal(got.ToolTags, want) || got.FIPS != fips {
					t.Errorf("--tests=%s: tool tags %q and GOFIPS140 %q; the Go command's are %q and %q",
						mode, got.ToolTags, got.FIPS, want, fips)
				}
				var doc struct {
					Context struct{ Workspace []string } `json:"effective_context"`
				}
				if err := json.Unmarshal([]byte(got.document), &doc); err != nil {
					t.Fatal(err)
				}
				if n := len(doc.Context.Workspace); n != members {
					t.Errorf("--tests=%s: the result has %d workspace members, the Go command lists %d", mode, n, members)
				}
			}
			ran[layout]++
			if members > 1 {
				several[layout]++
			}
		})
	}
	// The tree still has each layout, and each kind of workspace with members
	// enough for a list repeated for each to show.
	for _, layout := range []string{"module", "vendored module", "workspace", "vendored workspace"} {
		if ran[layout] == 0 || strings.HasSuffix(layout, "workspace") && several[layout] == 0 {
			t.Errorf("%s: %d fixtures ran, %d with several members", layout, ran[layout], several[layout])
		}
	}
	t.Logf("fixtures run: %v; with several members: %v", ran, several)
}

// recordedBuild is what ADR-0018 adds to a capture that predates it: the tool
// tags, in the order a result records them, and GOFIPS140.
type recordedBuild struct {
	toolTags []string
	fips     string
}

// captureBuild is the recordedBuild of the protected captures' context,
// linux/amd64. It is the Go command's own, asked by the test and not by the
// program, and follows the toolchain the test runs under.
func captureBuild(t *testing.T) recordedBuild {
	t.Helper()
	env := []string{"GOOS=linux", "GOARCH=amd64"}
	return recordedBuild{goToolTags(t, env, "unsafe"), strings.TrimSpace(goOutput(t, env, "env", "GOFIPS140"))}
}

// insertToolTags puts ADR-0018's two values into a capture that predates them:
// in a document the two fields after `tags`, which every capture holds empty,
// and on a screen the two lines after the build context's first. Every other
// byte is the capture's. It refuses a capture that already has either, one with
// a `tags:` line, which the lines would follow, and one without the place.
func insertToolTags(capture string, document bool, b recordedBuild) (string, error) {
	for _, has := range []string{`"tool_tags"`, `"gofips140"`, "\n  tool tags: ", "\n  GOFIPS140: ", "\n  tags: "} {
		if strings.Contains(capture, has) {
			return "", fmt.Errorf("the capture already carries %q", strings.TrimSpace(has))
		}
	}
	after, added := "\nBuild context\n", ""
	if document {
		after = "\n    \"cgo\": false,\n    \"tags\": [],\n"
		added = "    \"tool_tags\": [],\n"
		if len(b.toolTags) > 0 {
			added = "    \"tool_tags\": [\n      \"" + strings.Join(b.toolTags, "\",\n      \"") + "\"\n    ],\n"
		}
		added += "    \"gofips140\": \"" + b.fips + "\",\n"
	} else {
		tags := "none"
		if len(b.toolTags) > 0 {
			tags = strings.Join(b.toolTags, ", ")
		}
		added = "  tool tags: " + tags + "\n  GOFIPS140: " + b.fips + "\n"
	}
	if n := strings.Count(capture, after); n != 1 {
		return "", fmt.Errorf("the capture has %d places for the tool tags, want 1", n)
	}
	at := strings.Index(capture, after) + len(after)
	if !document {
		first := strings.Index(capture[at:], "\n")
		if first < 0 || !strings.HasPrefix(capture[at:], "  ") {
			return "", errors.New("the capture's build context has no first line")
		}
		at += first + 1
	}
	return capture[:at] + added + capture[at:], nil
}

// mustInsertToolTags is insertToolTags for a test: a refusal fails it.
func mustInsertToolTags(t *testing.T, name, capture string, document bool, b recordedBuild) string {
	t.Helper()
	out, err := insertToolTags(capture, document, b)
	if err != nil {
		t.Fatalf("inserting the tool tags and GOFIPS140 into %s: %v", name, err)
	}
	return out
}

// TestInsertToolTags holds the insertion to its places and its refusals.
func TestInsertToolTags(t *testing.T) {
	const (
		document = "{\n  \"effective_context\": {\n    \"cgo\": false,\n    \"tags\": [],\n    \"module_mode\": \"mod\"\n  }\n}\n"
		screen   = "surface\n\nBuild context\n  linux/amd64\n  module mode: mod\n"
	)
	two, none := recordedBuild{[]string{"a", "b"}, "off"}, recordedBuild{nil, "v1.0.0"}
	for _, c := range []struct {
		capture  string
		document bool
		b        recordedBuild
		want     string // "" for a refusal
	}{
		{document, true, two, "{\n  \"effective_context\": {\n    \"cgo\": false,\n    \"tags\": [],\n    \"tool_tags\": [\n      \"a\",\n      \"b\"\n    ],\n" +
			"    \"gofips140\": \"off\",\n    \"module_mode\": \"mod\"\n  }\n}\n"},
		{document, true, none, "{\n  \"effective_context\": {\n    \"cgo\": false,\n    \"tags\": [],\n    \"tool_tags\": [],\n" +
			"    \"gofips140\": \"v1.0.0\",\n    \"module_mode\": \"mod\"\n  }\n}\n"},
		{screen, false, two, "surface\n\nBuild context\n  linux/amd64\n  tool tags: a, b\n  GOFIPS140: off\n  module mode: mod\n"},
		{screen, false, none, "surface\n\nBuild context\n  linux/amd64\n  tool tags: none\n  GOFIPS140: v1.0.0\n  module mode: mod\n"},
		{strings.Replace(document, `"tags": [],`, `"tags": [],`+"\n    \"tool_tags\": [],", 1), true, two, ""},
		{strings.Replace(document, `"tags": [],`, `"tags": [],`+"\n    \"gofips140\": \"off\",", 1), true, two, ""},
		{strings.Replace(document, `"tags": [],`, `"tags": null,`, 1), true, two, ""},
		{strings.Replace(screen, "  module", "  tool tags: none\n  module", 1), false, two, ""},
		{strings.Replace(screen, "  module", "  GOFIPS140: off\n  module", 1), false, two, ""},
		{strings.Replace(screen, "  module", "  tags: [x]\n  module", 1), false, two, ""},
		{"surface\n", false, two, ""},
		{"surface\n\nBuild context\n", false, two, ""},
	} {
		got, err := insertToolTags(c.capture, c.document, c.b)
		if got != c.want || (err == nil) != (c.want != "") {
			t.Errorf("into\n%s\n%+v gives\n%s\n%v\nwant\n%s", c.capture, c.b, got, err, c.want)
		}
	}
}

// standInGo puts first on PATH a `go` that runs body, shell text, and then the
// real Go command. body can use $real, the real one, $here, a folder of its
// own, and $tooltags, which is 1 for the command that reads the tool tags.
func standInGo(t *testing.T, body string) (here string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the go on PATH is a shell script")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	here = t.TempDir()
	writeFile(t, filepath.Join(here, "go"), "#!/bin/sh\nreal='"+real+"'\nhere='"+here+"'\ntooltags=0\n"+
		"case \"$*\" in list*' -m -f {{context.ToolTags}}') tooltags=1;; esac\n"+body+"\nexec \"$real\" \"$@\"\n")
	if err := os.Chmod(filepath.Join(here, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", here+string(os.PathListSeparator)+os.Getenv("PATH"))
	return here
}

// A run that cannot read one list of tool tags, or a value of GOFIPS140, has no
// result: exit 2 with nothing on standard output, in both formats.
func TestARunWithoutToolTagsOrGOFIPS140HasNoResult(t *testing.T) {
	const prints = `if [ $tooltags = 1 ]; then printf '%s'; exit 0; fi`
	for _, tc := range []struct {
		name, body, mode string
		want             []string // in the diagnostic
	}{
		{"the command fails", `if [ $tooltags = 1 ]; then echo 'go: the stand-in fails' >&2; exit 1; fi`, "exclude",
			[]string{"the tool tags every result records could not be read", "go: the stand-in fails"}},
		{"two lists", fmt.Sprintf(prints, `[a b]\n[a]\n`), "exclude", []string{"different lists of tool tags, [a b] and [a]"}},
		{"one list for each load", `if [ $tooltags = 1 ]; then
  if [ -e "$here/asked" ]; then echo '[b]'; else : > "$here/asked"; echo '[a]'; fi
  exit 0
fi`, "only", []string{`tool_tags is ["a"] with tests and ["b"] without`}},
		{"no GOFIPS140", `if [ "$1" = env ]; then "$real" "$@" | sed '/"GOFIPS140"/d'; exit 0; fi`, "exclude",
			[]string{"go env -json reports no GOFIPS140"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inheritNoSelection(t)
			t.Chdir(fixtureDir(t, "tooltags"))
			args := targetFor("amd64", "--tests="+tc.mode)
			surfaceSelection(t, args...) // the real Go command gives a result
			here := standInGo(t, tc.body)
			for _, format := range [][]string{{"surface"}, {"surface", "--json"}} {
				if err := os.Remove(filepath.Join(here, "asked")); err != nil && !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}
				noResult(t, append(format, args...), tc.want...)
			}
		})
	}
}

// The list is recorded in ascending byte order, each tag once, whatever the
// Go command prints, and an empty one as an empty list.
func TestToolTagsAreRecordedSortedAndOnce(t *testing.T) {
	for _, tc := range []struct {
		printed string
		want    []string
	}{
		{"[b a b]", []string{"a", "b"}},
		{"[]", []string{}},
	} {
		t.Run(tc.printed, func(t *testing.T) {
			inheritNoSelection(t)
			t.Chdir(fixtureDir(t, "tooltags"))
			standInGo(t, `if [ $tooltags = 1 ]; then echo '`+tc.printed+`'; exit 0; fi`)
			// surfaceSelection holds the screen to the same list.
			if got := surfaceSelection(t, targetFor("amd64")...); !slices.Equal(got.ToolTags, tc.want) {
				t.Errorf("the tool tags are %q, want %q", got.ToolTags, tc.want)
			}
		})
	}
}

// --tests=only takes two loads, and one result cannot describe two builds. A
// `go` that rewrites the case's GOENV file once the load with tests has
// returned changes GOFIPS140 between them. `off` drops the frozen version, and
// then the target, which has no test, seems to reach `frozen` only through its
// tests. v1.0.0 is another name of the version `certified` stands for and
// selects the same files; the two are two values all the same, so a comparison
// of the two loads' packages or tags is not enough. With the file left as it
// was there is a result, and it is empty.
func TestGOFIPS140ChangedBetweenTheTwoLoadsOfTestsOnly(t *testing.T) {
	for _, tc := range []struct{ then, refusal string }{
		{"off", `gofips140 is "certified" with tests and "off" without`},
		{"v1.0.0", `gofips140 is "certified" with tests and "v1.0.0" without`},
		{"certified", ""},
	} {
		t.Run("certified then "+tc.then, func(t *testing.T) {
			inheritNoSelection(t)
			ownModuleCache(t)
			t.Chdir(fixtureDir(t, "tooltags"))
			goenv := goenvFile(t, "")
			here := standInGo(t, `if [ "$1" = list ]; then
  for a in "$@"; do
    if [ "$a" = -test ]; then
      "$real" "$@"; s=$?
      cp "$here/then" '`+goenv+`' && : > "$here/changed"
      exit $s
    fi
  done
fi`)
			writeFile(t, filepath.Join(here, "then"), "GOFIPS140="+tc.then+"\n")
			args := targetFor("amd64", "--tests=only")
			for _, format := range [][]string{{"surface"}, {"surface", "--json"}} {
				writeFile(t, goenv, "GOFIPS140=certified\n")
				if err := os.Remove(filepath.Join(here, "changed")); err != nil && !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}
				if tc.refusal != "" {
					noResult(t, append(format, args...), tc.refusal)
				} else {
					surfaceSelection(t, args...).is(t, "certified, left as it was", nil, nil, "certified")
				}
				if _, err := os.Stat(filepath.Join(here, "changed")); err != nil {
					t.Errorf("the GOENV file was not written after the load with tests: %v", err)
				}
			}
		})
	}
}
