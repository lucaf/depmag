// Package buildctx resolves the effective build context of an analysis.
//
// Reachability depends on build configuration, so a result is defined by its
// target and its context (spec §2.2). The context is *effective*: what remains
// after merging command-line flags with the environment the Go command actually
// observes - including settings persisted with `go env -w`, which the process
// environment alone does not show.
//
// Inputs that disagree are rejected rather than resolved. There is no
// precedence rule: silently choosing one would report on a different program
// than the one requested (§2.2.1).
package buildctx

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ModuleMode is how the Go command resolves modules for this analysis.
type ModuleMode string

const (
	ModeReadonly ModuleMode = "readonly"
	ModeVendor   ModuleMode = "vendor"
	ModeMod      ModuleMode = "mod"
)

// FileRef identifies a file that changes the graph, without naming its
// location on this machine. A digest is what makes two analyses comparable:
// the same relative path with different contents is not the same input.
type FileRef struct {
	RelPath string `json:"rel_path"`
	Digest  string `json:"digest"`
}

// Context is the effective build context.
//
// Every field is part of a result's identity except the toolchain group, which
// is metadata: a difference is reported rather than treated as incompatible,
// because most upgrades do not change reachability while some do (§2.2.2).
type Context struct {
	GOOS       string     `json:"goos"`
	GOARCH     string     `json:"goarch"`
	CGOEnabled bool       `json:"cgo_enabled"`
	Tags       []string   `json:"tags,omitempty"`
	Mode       ModuleMode `json:"module_mode"`
	Workspace  []string   `json:"workspace"` // §2.2's workspace mode; see InWorkspace
	Tests      string     `json:"tests"`

	ModFile *FileRef `json:"modfile,omitempty"`
	Overlay *FileRef `json:"overlay,omitempty"`

	// DeclaredGo and DeclaredToolchain are what go.mod asks for.
	// EffectiveToolchain is what actually ran. They differ whenever a project
	// names a toolchain that is not the one performing the analysis, and
	// recording only one of them would hide that.
	DeclaredGo         string `json:"declared_go,omitempty"`
	DeclaredToolchain  string `json:"declared_toolchain,omitempty"`
	EffectiveToolchain string `json:"effective_toolchain,omitempty"`
}

// Source names where a setting came from, so a conflict can name both sides.
type Source struct {
	Origin string `json:"origin"`
	Value  string `json:"value"`
}

// ConflictError reports two graph-affecting inputs that disagree.
type ConflictError struct {
	Setting string
	A, B    Source
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf(
		"conflicting %s: %s says %q, %s says %q; both change the analysed graph, so neither is chosen",
		e.Setting, e.A.Origin, e.A.Value, e.B.Origin, e.B.Value)
}

// Flags are the graph-affecting settings given on the command line. An empty
// value means the flag was not supplied.
type Flags struct {
	GOOS, GOARCH string
	Tags         string
	CGO          string
	Tests        string
}

// Observed is what the Go command reports about its own environment, plus the
// directives declared by the analysed module.
//
// Two kinds of value live here and must not be confused. The effective values
// are what `go env` reports, which is the ambient default when nobody set
// anything: they are the fallback a flag overrides. The Explicit values are
// what the user actually set in the process environment: only those are
// competing assertions, and only those can conflict with a flag.
//
// Treating the ambient default as an assertion would make every use of --cgo
// or --goos a conflict, which is the opposite of what the flags are for.
type Observed struct {
	GOOS, GOARCH string
	CGOEnabled   string

	ExplicitGOOS       string
	ExplicitGOARCH     string
	ExplicitCGOEnabled string

	GOWORK             string
	GOFLAGS            string
	EffectiveToolchain string
	DeclaredGo         string
	DeclaredToolchain  string

	Root             string   // analysis root, for relative paths and digests
	VendorPresent    bool     // vendor/modules.txt exists beside go.mod
	WorkspaceModules []string // the main modules' paths, when GOWORK names a go.work
}

// Resolve merges flags with the observed environment.
func Resolve(f Flags, o Observed) (Context, error) {
	gf, err := parseGoflags(o.GOFLAGS)
	if err != nil {
		return Context{}, err
	}

	goos, err := resolveScalar("GOOS", "--goos", f.GOOS, o.ExplicitGOOS, o.GOOS)
	if err != nil {
		return Context{}, err
	}
	goarch, err := resolveScalar("GOARCH", "--goarch", f.GOARCH, o.ExplicitGOARCH, o.GOARCH)
	if err != nil {
		return Context{}, err
	}

	c := Context{
		GOOS:               goos,
		GOARCH:             goarch,
		Tests:              pick(f.Tests, "exclude"),
		Workspace:          workspaceModules(o.GOWORK, o.WorkspaceModules),
		DeclaredGo:         o.DeclaredGo,
		DeclaredToolchain:  o.DeclaredToolchain,
		EffectiveToolchain: o.EffectiveToolchain,
	}

	if err := validateTests(c.Tests); err != nil {
		return Context{}, err
	}

	if c.Tags, err = resolveTags(f.Tags, gf["tags"]); err != nil {
		return Context{}, err
	}
	if c.Mode, err = resolveMode(gf["mod"], o.VendorPresent); err != nil {
		return Context{}, err
	}
	cgo, err := resolveScalar("CGO_ENABLED", "--cgo", f.CGO, o.ExplicitCGOEnabled, o.CGOEnabled)
	if err != nil {
		return Context{}, err
	}
	c.CGOEnabled = cgo == "1"
	if c.ModFile, err = fileRef(o.Root, gf["modfile"]); err != nil {
		return Context{}, err
	}
	if c.Overlay, err = fileRef(o.Root, gf["overlay"]); err != nil {
		return Context{}, err
	}
	return c, nil
}

// GoFlags renders the context as flags to impose on a later `go list`, so the
// collection runs under exactly the context that was recorded.
func (c Context) GoFlags() []string {
	out := []string{"-mod=" + string(c.Mode)}
	if len(c.Tags) > 0 {
		out = append(out, "-tags="+strings.Join(c.Tags, ","))
	}
	return out
}

// Flags is the inverse of Resolve's flag half: the command-line flags that,
// resolved again against the same environment, reproduce this context
// (TestFlagsRoundTrip). It carries every graph-affecting input of §2.2 that
// depmag has a flag for - GOOS, GOARCH, CGO_ENABLED, the effective build tags
// and the test policy - at its EFFECTIVE value, so a setting that came from
// the environment (GOFLAGS -tags, say) is carried explicitly.
//
// Module mode, -modfile, -overlay, workspace mode and the toolchain are
// graph-affecting too, but depmag has no flag for any of them (§6.1): they
// are read from the environment and from the files on disk, and a command
// reproduces them only by running in the same environment.
func (c Context) Flags() Flags {
	cgo := "0"
	if c.CGOEnabled {
		cgo = "1"
	}
	return Flags{
		GOOS: c.GOOS, GOARCH: c.GOARCH, CGO: cgo,
		Tags: strings.Join(c.Tags, ","), Tests: c.Tests,
	}
}

// Args renders flags in the spelling cmd/depmag registers them, omitting any
// that is not set. The spelling is held to the parser by the tests that run
// every command the tool prints (cmd/depmag).
func (f Flags) Args() []string {
	var out []string
	for _, kv := range [][2]string{
		{"goos", f.GOOS}, {"goarch", f.GOARCH}, {"cgo", f.CGO}, {"tags", f.Tags}, {"tests", f.Tests},
	} {
		if kv[1] != "" {
			out = append(out, "--"+kv[0]+"="+kv[1])
		}
	}
	return out
}

// Environ renders the context as environment entries for the same reason.
func (c Context) Environ() []string {
	cgo := "0"
	if c.CGOEnabled {
		cgo = "1"
	}
	return []string{"GOOS=" + c.GOOS, "GOARCH=" + c.GOARCH, "CGO_ENABLED=" + cgo}
}

func validateTests(v string) error {
	switch v {
	case "exclude", "include", "only":
		return nil
	}
	return fmt.Errorf("unknown test policy %q: expected exclude, include or only", v)
}

func resolveTags(flagTags, envTags string) ([]string, error) {
	if flagTags != "" && envTags != "" && normalizeTags(flagTags) != normalizeTags(envTags) {
		return nil, &ConflictError{"build tags", Source{"--tags", flagTags}, Source{"GOFLAGS", envTags}}
	}
	return splitTags(pick(flagTags, envTags)), nil
}

// resolveScalar picks a value and rejects a genuine disagreement.
//
// A flag overrides the ambient default freely - that is what it is for. It
// conflicts only with a value the user set explicitly in the environment,
// because two people asserting different things is the case with no safe
// answer.
func resolveScalar(name, flagName, flagValue, explicit, effective string) (string, error) {
	if flagValue != "" && explicit != "" && flagValue != explicit {
		return "", &ConflictError{name, Source{flagName, flagValue}, Source{"environment", explicit}}
	}
	return pick(flagValue, pick(explicit, effective)), nil
}

// resolveMode follows the build context rather than forcing a mode. Analysing
// a vendored repository as readonly would report a graph the project does not
// build (§9.3).
func resolveMode(envMod string, vendorPresent bool) (ModuleMode, error) {
	if envMod == "" {
		if vendorPresent {
			return ModeVendor, nil
		}
		return ModeReadonly, nil
	}
	if vendorPresent && envMod != string(ModeVendor) {
		return "", &ConflictError{"module mode",
			Source{"vendor/ present", string(ModeVendor)}, Source{"GOFLAGS", envMod}}
	}
	switch ModuleMode(envMod) {
	case ModeReadonly, ModeVendor, ModeMod:
		return ModuleMode(envMod), nil
	}
	return "", fmt.Errorf("unknown module mode %q in GOFLAGS", envMod)
}

// fileRef turns a graph-affecting file into a portable identity: a path
// relative to the analysis root, and a digest of the content.
func fileRef(root, p string) (*FileRef, error) {
	if p == "" {
		return nil, nil
	}
	abs := p
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, p)
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("reading %s named in GOFLAGS: %w", p, err)
	}
	sum := sha256.Sum256(data)
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		// Outside the analysis root: the digest still identifies it, the
		// path would only identify this machine.
		rel = ""
	}
	return &FileRef{RelPath: filepath.ToSlash(rel), Digest: hex.EncodeToString(sum[:8])}, nil
}

// parseGoflags extracts only the graph-affecting settings. Anything else the
// user set is theirs and is left alone.
func parseGoflags(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, tok := range strings.Fields(s) {
		if !strings.HasPrefix(tok, "-") {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimLeft(tok, "-"), "=")
		if !ok {
			continue
		}
		switch name {
		case "tags", "mod", "modfile", "overlay":
			if prev, dup := out[name]; dup && prev != value {
				return nil, &ConflictError{"-" + name, Source{"GOFLAGS", prev}, Source{"GOFLAGS", value}}
			}
			out[name] = value
		}
	}
	return out, nil
}

func splitTags(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
	sort.Strings(parts)
	return parts
}

func normalizeTags(s string) string { return strings.Join(splitTags(s), ",") }

func pick(preferred, fallback string) string {
	if preferred != "" {
		return preferred
	}
	return fallback
}

// InWorkspace reports whether a go.work is in effect.
//
// Workspace is §2.2's workspace mode, "go.work in effect, and its members'
// module paths": module paths, not member directories, which are §9.4's. It
// is in module-path order, the order §8.4 gives module lists, and empty when
// no go.work is in effect. A go.work in effect always has a member here:
// internal/collect refuses one that uses no module.
func (c Context) InWorkspace() bool { return len(c.Workspace) > 0 }

// workspaceModules is Workspace's value: the members' module paths, sorted,
// when a go.work is in effect, and otherwise empty. Empty, not nil:
// internal/collect's TestEmptyClassificationListsAreEmitted refuses a null.
func workspaceModules(gowork string, modules []string) []string {
	if gowork == "" || gowork == "off" {
		return []string{}
	}
	out := append([]string{}, modules...)
	sort.Strings(out)
	return out
}
