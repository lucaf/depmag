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
	"slices"
	"sort"
	"strings"
	"unicode"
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
// the same relative path with different contents is not the same input. It
// is the full sha256, as config.digest is (§8); a screen may shorten it.
type FileRef struct {
	RelPath string `json:"rel_path"`
	Digest  string `json:"digest"`
}

// Context is the effective build context.
//
// Every field is part of a result's identity except the toolchain group, which
// is metadata: a difference is reported rather than treated as incompatible,
// because most upgrades do not change reachability while some do (§2.2.2).
//
// ToolTags are the build tags the Go command sets itself, from the architecture
// level and the Go experiments, as it reports them for the build analysed:
// without duplicates, in ascending byte order. internal/collect sets them after
// Resolve, once the load has succeeded. GOFIPS140 is that setting as `go env`
// reports it, a name and not the frozen version it stands for (§2.2.1).
type Context struct {
	GOOS       string     `json:"goos" doc:"goos"`
	GOARCH     string     `json:"goarch" doc:"goarch"`
	CGOEnabled bool       `json:"cgo_enabled" doc:"cgo"`
	Tags       []string   `json:"tags,omitempty" doc:"tags"`
	ToolTags   []string   `json:"tool_tags" doc:"tool_tags"`
	GOFIPS140  string     `json:"gofips140" doc:"gofips140"`
	Mode       ModuleMode `json:"module_mode" doc:"module_mode"`
	Workspace  []string   `json:"workspace" doc:"workspace"` // §2.2's workspace mode; see InWorkspace
	Tests      string     `json:"tests" doc:"tests"`

	ModFile *FileRef `json:"modfile,omitempty" doc:"modfile"`
	Overlay *FileRef `json:"overlay,omitempty" doc:"overlay"`

	// DeclaredGo and DeclaredToolchain are the `go` and `toolchain` directives
	// of one file, each empty where it declares none: the go.work in effect;
	// or, outside a workspace, the -modfile in GOFLAGS; or, with neither, the
	// main module's go.mod, or the file an -overlay in GOFLAGS replaces it with.
	// EffectiveToolchain is what actually ran. They differ whenever a project
	// names a toolchain that is not the one performing the analysis, and
	// recording only one of them would hide that.
	DeclaredGo         string `json:"declared_go,omitempty" doc:"declared_go"`
	DeclaredToolchain  string `json:"declared_toolchain,omitempty" doc:"declared_toolchain"`
	EffectiveToolchain string `json:"effective_toolchain,omitempty" doc:"toolchain"`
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

// Observed is what the Go command reports about its own environment, plus what
// internal/collect finds out before Resolve: the settings made explicitly, the
// analysis root, and whether vendor mode is the default. The declared `go` and
// `toolchain` directives are not here: internal/collect sets them on the
// Context after Resolve.
//
// Two kinds of value live here and must not be confused. The effective values
// are what `go env` reports, which is the ambient default when nobody set
// anything: they are the fallback a flag overrides. The Explicit values are
// what the user actually set in the process environment, raw: those are the
// competing assertions, and only those can conflict with a flag. For
// CGO_ENABLED only `0` or `1` is an assertion, since the Go command honours
// no other value; a value persisted in a GOENV file or $GOROOT/go.env is a
// default, an exception to §16 principle 26 the owner ruled for O14.
//
// Treating the ambient default as an assertion would make every use of --cgo
// or --goos a conflict, which is the opposite of what the flags are for.
type Observed struct {
	GOOS, GOARCH string
	CGOEnabled   string // the Go command's selection for GOOS/GOARCH above

	ExplicitGOOS       string
	ExplicitGOARCH     string
	ExplicitCGOEnabled string

	// CGOFor asks the Go command for its cgo selection when the flags
	// resolve a target other than GOOS/GOARCH above, in the same environment
	// with that target set; CGOEnabled answers only for the target `go env`
	// observed (PENDING-DECISIONS.md O14). Resolve calls it only when that
	// selection decides the setting. Nil where no other target is expected.
	CGOFor func(goos, goarch string) (string, error)

	GOWORK             string
	GOFLAGS            string
	EffectiveToolchain string
	GOFIPS140          string

	Root string // analysis root, for relative paths and digests

	// Dir is the directory the Go command runs in. A relative -modfile or
	// -overlay in GOFLAGS names a file there, as the Go command reads it
	// (DEFECTS.md D26); empty means Root.
	Dir string

	VendorPresent bool // the Go command's default for this context is vendor mode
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
		Workspace:          []string{}, // internal/collect records the members
		EffectiveToolchain: o.EffectiveToolchain,
		GOFIPS140:          o.GOFIPS140,
	}

	if err := validateTests(c.Tests); err != nil {
		return Context{}, err
	}

	if c.Tags, err = resolveTags(f.Tags, gf["tags"]); err != nil {
		return Context{}, err
	}
	origin := "GOFLAGS"
	if gf["mod"] == string(ModeMod) {
		// -mod=mod beside a -modfile or an -overlay could make the Go command
		// write that -modfile, go.mod or go.sum (DEFECTS.md D48): the refusal
		// names them, so the reader sees the write it prevents.
		for _, beside := range []string{"modfile", "overlay"} {
			if gf[beside] != "" {
				origin += ", beside -" + beside
			}
		}
	}
	if c.Mode, err = resolveMode(gf["mod"], origin, o.VendorPresent); err != nil {
		return Context{}, err
	}
	// In workspace mode the Go command writes a missing checksum into
	// go.work.sum under -mod=readonly, so an -overlay main never applied can
	// make it write where main did not (DEFECTS.md D53): refused, naming both.
	if o.GOWORK != "" && o.GOWORK != "off" && gf["overlay"] != "" {
		return Context{}, &ConflictError{"workspace mode",
			Source{"go.work (detected)", "on"}, Source{"GOFLAGS", "-overlay"}}
	}
	if err := validateCGO(f.CGO); err != nil {
		return Context{}, err
	}
	if c.CGOEnabled, err = resolveCGO(f.CGO, goos, goarch, o); err != nil {
		return Context{}, err
	}
	// After every check above and before the files are read, by the owner's
	// order of 2026-12-20 (DEFECTS.md D43).
	if err := refuseEntries(o.GOFLAGS); err != nil {
		return Context{}, err
	}
	if c.ModFile, err = fileRef(o, gf["modfile"]); err != nil {
		return Context{}, err
	}
	if c.Overlay, err = fileRef(o, gf["overlay"]); err != nil {
		return Context{}, err
	}
	return c, nil
}

// GoFlags renders the context as the GOFLAGS of a later Go command run in
// o.Dir, so the collection runs under exactly the context that was recorded:
// the entries of o.GOFLAGS that §2.2.1 and §9.3 preserve, then -mod at its
// resolved value, then the -modfile and -overlay that Resolve digested
// (DEFECTS.md D31, D32). The resolved tags are not here but in ListArgs: a
// GOFLAGS entry ends at a space, tab, newline or carriage return, and a tag
// typed on the command line can hold one, so rendered into this string it
// would end the entry and begin another, an -overlay or a -mod=mod the
// record never saw (DEFECTS.md D57). Every value here is either fixed
// (-mod), or one admitted entry of o.GOFLAGS or a path derived from one,
// which holds no separator by construction.
//
// A relative path is passed on as written, and the Go command resolves it in
// o.Dir exactly as Resolve did. An absolute one is passed as CommandPath
// spells it: relative to o.Dir where that names the same file, so the Go
// command echoes no absolute path when it refuses it, and absolute otherwise.
// Either path goes to the subprocess only; the context records the file by
// identity (§9.4).
func (c Context) GoFlags(o Observed) ([]string, error) {
	entries, err := goflagsEntries(o.GOFLAGS)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, tok := range entries {
		if preserved[goflagName(tok)] {
			out = append(out, tok)
		}
	}
	out = append(out, "-mod="+string(c.Mode))
	gf, err := parseGoflags(o.GOFLAGS)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"modfile", "overlay"} {
		if gf[name] == "" {
			continue
		}
		p := gf[name]
		if filepath.IsAbs(p) {
			p = CommandPath(p, o.dir())
		}
		if strings.ContainsFunc(p, isGoflagsSeparator) {
			// Defensive: p is an admitted entry's value, or filepath.Rel of
			// one, and neither can hold a separator; nothing reaches this.
			return nil, fmt.Errorf("the -%s named in GOFLAGS cannot be passed to the Go command "+
				"from this directory: its path from here contains a space, tab or line break, which GOFLAGS cannot carry", name)
		}
		out = append(out, "-"+name+"="+p)
	}
	return out, nil
}

// ListArgs renders the resolved tags as arguments for the command line of
// every `go list` of the collection, one argument-vector element, so that
// the tag set is passed whole whatever it holds, and after GOFLAGS, which the
// Go command applies first. The Go command reads a -tags value holding no
// space and no single quote as a comma-separated list, as it reads the same
// value typed on its own command line (tagsFlag in cmd/go/internal/work);
// resolveTags admits no tag holding either. Empty where no tag is set.
func (c Context) ListArgs() []string {
	if len(c.Tags) == 0 {
		return nil
	}
	return []string{"-tags=" + strings.Join(c.Tags, ",")}
}

// refused are the GOFLAGS entries DepMag refuses at any value, the owner's
// ruling of 2026-12-20 (DEFECTS.md D43): each selects instrumentation, a
// compiler, a build mode or linker flags, which can change what `go list
// -deps` returns (-race, -cover, -coverpkg, -covermode, -compiler,
// -buildmode, -ldflags) or make it fail (-msan, -asan, -linkshared, on
// go1.27.1 darwin/arm64), and DepMag neither reproduces nor records that
// build. Refused at a value that changes nothing too, -race=false among
// them. Only these ten: an entry named nowhere here is still dropped, -e and
// -find among them, though they change how a load fails.
var refused = map[string]bool{
	"race": true, "msan": true, "asan": true, "compiler": true, "cover": true,
	"coverpkg": true, "covermode": true, "buildmode": true, "ldflags": true, "linkshared": true,
}

// refuseEntries refuses the entries of s in refused, naming each flag once,
// with one dash, in the order GOFLAGS first sets it, and never its value. s
// has passed goflagsEntries by then, in Resolve.
func refuseEntries(s string) error {
	entries, err := goflagsEntries(s)
	if err != nil {
		return err
	}
	var names []string
	for _, tok := range entries {
		if n := "-" + goflagName(tok); refused[goflagName(tok)] && !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return nil
	}
	return fmt.Errorf("GOFLAGS sets %s, which DepMag refuses at any value: each selects instrumentation, "+
		"a compiler, a build mode or linker flags, a build DepMag neither reproduces nor records; "+
		"remove each from GOFLAGS", strings.Join(names, ", "))
}

// preserved are the GOFLAGS entries passed through to the collection's Go
// commands: §9.3's "Non-graph-affecting `GOFLAGS` entries are preserved".
//
// An allowlist, because the alternative fails open. GOFLAGS applies to every
// command that knows the flag, `go list` included. Among the entries §2.2
// does not name, measured on go1.27.1 darwin/arm64, -race, -cover and
// -compiler change what `go list -deps` returns; -msan, -asan, -linkshared
// and -find make it fail; and -e makes a failing load succeed, which
// gotool.ListDeps refuses to do. Passed through, the first would change the
// graph without entering the recorded context. The ten in refused never
// reach here, Resolve having refused them; the rest are dropped, as every
// entry was before (DEFECTS.md D43). Each entry here was measured on the same
// toolchain to leave a successful `go list -deps -json` unchanged but for
// Stale and StaleReason, which nothing reads; -buildvcs can change whether
// the load succeeds, below.
//
// -toolexec is left out: it runs an arbitrary program in place of the
// compiler, assembler and linker, and an arbitrary program is not knowably
// non-graph-affecting, so the preservation rule of §2.2.1 and §9.3 does not
// cover it (DEFECTS.md D43). It is not left out for what its wrapper might
// write; that question does not arise once it is outside the rule.
//
// -pgo is left out on a decision of its own, not as an undecided entry: it
// changes the graph, and every package load sets -pgo=off on its command
// line instead (DEFECTS.md D52). An entry containing a quote is refused
// before that, as any is.
//
// -ldflags is refused, not left out (refused): it is a list of linker flags,
// and one of them changes the graph, -linkmode=external making `go list
// -deps` add runtime/cgo.
//
// -work is left out: with GOTMPDIR (or, unset, TMPDIR) inside the
// repository it leaves its build directory there, which §9.3's "Analysis
// never modifies the repository" forbids (DEFECTS.md D43). -x prints the
// same WORK= path and keeps nothing.
//
// -v, -x and -buildvcs can each make a failed load print an absolute path the
// diagnostic sanitizer cannot rewrite (DEFECTS.md D49). They are passed
// through all the same, at every value: §2.2.1 and §9.3 preserve them, and
// the owner reads GOVERNANCE.md's "no machine-local path" criterion as
// excepting a filed or ruled path (2026-10-07; D43 records the grounds).
// -buildvcs=true makes the Go command refuse a main package in another
// repository than the working directory, and -buildvcs=false lets it load
// one where git cannot run; passing it on keeps whichever the Go command
// does.
var preserved = map[string]bool{
	"a": true, "asmflags": true, "buildvcs": true, "gccgoflags": true,
	"gcflags": true, "installsuffix": true, "modcacherw": true, "n": true,
	"p": true, "pkgdir": true, "trimpath": true,
	"v": true, "x": true,
}

// goflagName is the flag a GOFLAGS entry sets, as the Go command reads it
// (InitGOFLAGS in cmd/go/internal/base/goflags.go): one leading dash, a
// second if present, and the name up to any `=`. On an entry goflagsEntries
// admits, that is one or two dashes; a third would have been refused.
func goflagName(tok string) string {
	name, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(tok, "-"), "-"), "=")
	return name
}

// CommandPath is how a Go command run in dir is told of the file abs.
//
// The Go command reads a path two ways. It matches overlay entries and
// derives names, the go.sum beside a -modfile among them, from the path as
// spelled, joined to its working directory as PWD spells it; and it opens the
// file through the operating system, which resolves `..` against the
// directory as it really is. A relative spelling is used only where both
// readings name abs, so the Go command echoes no absolute path when it
// refuses the file; otherwise, from a directory reached through a symbolic
// link or on another Windows volume, abs itself. Where neither reading finds
// a file at all, the relative spelling, which the Go command refuses as it
// would the absolute one. A spelling that would begin
// with `-` is prefixed `./`, so that no command reads it as a flag.
func CommandPath(abs, dir string) string {
	d, err := filepath.Abs(dir)
	if err != nil {
		return abs
	}
	rel, err := filepath.Rel(d, abs)
	if err != nil {
		return abs
	}
	if strings.HasPrefix(rel, "-") {
		rel = "." + string(filepath.Separator) + rel
	}
	opened := d + string(filepath.Separator) + rel
	if sameFile(opened, abs) || (absent(abs) && absent(opened)) {
		// Where neither reading finds a file, the Go command refuses the
		// relative spelling as it would the absolute one, and says less.
		return rel
	}
	return abs
}

// absent reports whether the operating system finds no file at p, for any
// reason: missing, or a path through something that is not a directory.
func absent(p string) bool {
	_, err := os.Stat(p)
	return err != nil
}

// sameFile reports whether a and b, each resolved by the operating system,
// are one existing file.
func sameFile(a, b string) bool {
	fa, errA := os.Stat(a)
	fb, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(fa, fb)
}

// Flags is the inverse of Resolve's flag half: the command-line flags that,
// resolved again against the same environment, reproduce this context
// (TestFlagsRoundTrip). It carries every graph-affecting input of §2.2 that
// depmag has a flag for - GOOS, GOARCH, CGO_ENABLED, the effective build tags
// and the test policy - at its EFFECTIVE value, so a setting that came from
// the environment (GOFLAGS -tags, say) is carried explicitly.
//
// The tool tags, GOFIPS140, module mode, -modfile, -overlay, workspace mode and
// the toolchain are graph-affecting too, but depmag has no flag for any of them
// (§6.1): they are read from the environment and from the files on disk, and a
// command reproduces them only by running in the same environment.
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

// validateCGO refuses a --cgo value other than 0 or 1, which Resolve read as
// 0 (DEFECTS.md D58); empty is the flag not given. It checks the flag only:
// an inherited CGO_ENABLED outside 0 and 1 is read as the Go command reads
// it (resolveCGO).
func validateCGO(v string) error {
	switch v {
	case "", "0", "1":
		return nil
	}
	return fmt.Errorf("invalid --cgo value %q: expected 0 or 1", v)
}

// resolveCGO is the cgo setting: the flag, else a process CGO_ENABLED of
// exactly 0 or 1, else the Go command's selection for the resolved target
// (PENDING-DECISIONS.md O14, DEFECTS.md D59). Only 0 and 1 are assertions,
// because the Go command honours nothing else (cmd/go/internal/cfg): under
// `yes` it falls back to its own default, ignoring a persisted value too, and
// a flag beside `yes` overrides no setting. A process value it does not
// honour is left in the environment of the query, never stripped or forced,
// since it decides which default the Go command takes.
//
// The selection `go env` reported is the Go command's for the target it
// observed, under the inherited environment, so it is reused when the flags
// leave that target as it was, and asked for again otherwise. What the Go
// command selects can depend on more than the target and the environment's
// values, local files among them, so DepMag takes its answer rather than
// predicting it (DEFECTS.md D59).
func resolveCGO(flag, goos, goarch string, o Observed) (bool, error) {
	assertion := o.ExplicitCGOEnabled
	if assertion != "0" && assertion != "1" {
		assertion = ""
	}
	if flag != "" && assertion != "" && flag != assertion {
		return false, &ConflictError{"CGO_ENABLED", Source{"--cgo", flag}, Source{"environment", assertion}}
	}
	if v := pick(flag, assertion); v != "" {
		return v == "1", nil
	}
	selected := o.CGOEnabled
	if goos != o.GOOS || goarch != o.GOARCH {
		if o.CGOFor == nil {
			return false, fmt.Errorf("internal invariant violated (not a user error): "+
				"no cgo selection for %s/%s, which the flags resolved from %s/%s", goos, goarch, o.GOOS, o.GOARCH)
		}
		var err error
		if selected, err = o.CGOFor(goos, goarch); err != nil {
			return false, err
		}
	}
	return selected == "1", nil
}

// resolveTags merges the two sources of tags, and refuses a tag the Go
// command would not read as one tag: given a -tags value holding a single
// quote, it reads the value with quoting (tagsFlag in cmd/go/internal/work),
// so `a'b` typed as --tags could reach the graph as some other tag set than
// the one recorded (DEFECTS.md D57). A space never reaches a tag, since
// splitTags splits on it; a GOFLAGS entry holding a quote was refused
// before this (D45), so the refusal here falls on the command line.
func resolveTags(flagTags, envTags string) ([]string, error) {
	if flagTags != "" && envTags != "" && normalizeTags(flagTags) != normalizeTags(envTags) {
		return nil, &ConflictError{"build tags", Source{"--tags", flagTags}, Source{"GOFLAGS", envTags}}
	}
	tags := splitTags(pick(flagTags, envTags))
	for _, tag := range tags {
		if strings.Contains(tag, "'") {
			return nil, fmt.Errorf("build tag %q holds a quote: the Go command reads a -tags value "+
				"holding one with quoting, so the tag cannot be passed as it is; remove the quote", tag)
		}
	}
	return tags, nil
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
//
// Detection and an inherited -mod are two inputs. Detection selects vendor
// where the Go command's own default is vendor mode and readonly otherwise,
// never mod (vendorMode in internal/collect); a vendor directory the Go
// command does not use by default, such as one without the workspace marker
// in a workspace, leaves it at readonly. An inherited
// mode that disagrees is rejected, naming both, rather than either chosen by
// precedence (§2.2.1, §9.3); under -mod=mod the Go command can write go.mod
// or go.sum (DEFECTS.md D48). origin names the GOFLAGS side. A value the Go
// command does not know is refused as invalid before it is compared.
func resolveMode(envMod, origin string, vendorPresent bool) (ModuleMode, error) {
	detected := ModeReadonly
	if vendorPresent {
		detected = ModeVendor
	}
	switch ModuleMode(envMod) {
	case "":
		return detected, nil
	case ModeReadonly, ModeVendor, ModeMod:
	default:
		return "", fmt.Errorf("unknown module mode %q in GOFLAGS", envMod)
	}
	if ModuleMode(envMod) != detected {
		return "", &ConflictError{"module mode",
			Source{"vendor detection", string(detected)}, Source{origin, envMod}}
	}
	return detected, nil
}

// fileRef turns a graph-affecting file into a portable identity: a path
// relative to the analysis root, and a digest of the content.
func fileRef(o Observed, p string) (*FileRef, error) {
	if p == "" {
		return nil, nil
	}
	data, err := os.ReadFile(resolveFile(o, p))
	if err != nil {
		return nil, fmt.Errorf("reading %s named in GOFLAGS: %w", p, err)
	}
	sum := sha256.Sum256(data)
	// The path is recorded as spelled, cleaned, which names the file read
	// unless a `..` crosses a symbolic link; then it would name another file
	// beside the digest of this one, and none is recorded.
	read, spelled := resolveFile(o, p), filepath.Clean(resolveFile(o, p))
	rel, err := filepath.Rel(o.Root, spelled)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || !sameFile(read, spelled) {
		// Outside the root, or a `..` crossing a link: the path is withheld,
		// and the digest still identifies the file (DEFECTS.md D67).
		rel = ""
	}
	return &FileRef{RelPath: filepath.ToSlash(rel), Digest: hex.EncodeToString(sum[:])}, nil
}

// Files are the -modfile and -overlay GOFLAGS names, as the files Resolve
// digests and GoFlags passes on; empty where GOFLAGS names none. Absolute and
// machine-local: for reading, never for output.
func Files(o Observed) (modfile, overlay string) {
	gf, _ := parseGoflags(o.GOFLAGS) // a malformed GOFLAGS names none, and Resolve refuses it
	if gf["modfile"] != "" {
		modfile = resolveFile(o, gf["modfile"])
	}
	if gf["overlay"] != "" {
		overlay = resolveFile(o, gf["overlay"])
	}
	return modfile, overlay
}

// resolveFile is the file a GOFLAGS -modfile or -overlay names: a relative
// path taken in the Go command's directory, as the Go command takes it
// (DEFECTS.md D26). The path is joined, not cleaned, so the operating system
// resolves its `..` against the directory as it really is, as it does for
// the Go command; cleaning it would climb out of a linked directory lexically.
func resolveFile(o Observed, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	dir, err := filepath.Abs(o.dir())
	if err != nil {
		dir = o.dir()
	}
	return dir + string(filepath.Separator) + p
}

func (o Observed) dir() string { return pick(o.Dir, o.Root) }

// isGoflagsSeparator reports whether r separates GOFLAGS entries. The Go
// command splits GOFLAGS on these four bytes and nothing else (isSpaceByte in
// cmd/internal/quoted/quoted.go, identical on go1.26.3, go1.26.8 and
// go1.27.1): a no-break space, a vertical tab or a form feed is part of an
// entry, not a gap between two.
func isGoflagsSeparator(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }

// splitGoflags is the lexical half of reading GOFLAGS: the entries, in
// order, split on isGoflagsSeparator. It is the Go command's quoted.Split for
// every input DepMag accepts: the Go command also reads an entry that begins
// with a quote up to its closing quote, separators included, and DepMag
// refuses any entry holding a quote (goflagsEntries, DEFECTS.md D45), so the
// two lists differ only on inputs refused before either is used. Splitting
// on runes and on bytes agree, the four separators being ASCII, and each
// entry is a substring of s, bytes untouched. Validation is goflagsEntries';
// a malformed entry has a well-defined place in this list (DEFECTS.md D47).
func splitGoflags(s string) []string { return strings.FieldsFunc(s, isGoflagsSeparator) }

// goflagsEntries is every entry of GOFLAGS, as the Go command would read
// each: splitGoflags, then the Go command's own shape check on every entry,
// whether DepMag interprets it, passes it on or drops it.
//
// A quoted entry is refused first, as it was before the split mirrored the
// Go command's: `'-overlay=ov.json'` is an overlay the Go command applies
// and a split on separators does not see, the hidden -overlay §2.2.1 exists
// to prevent (DEFECTS.md D45), so the entry is named for the user to remove
// the quote. Named quoted and escaped, as every refusal here names its
// entry: the entry now ends only at a separator, so it can hold a control
// character or a no-break space that a reader cannot see (DEFECTS.md D47). The shape check is InitGOFLAGS's (cmd/go/internal/base/
// goflags.go, identical on go1.26.3, go1.26.8 and go1.27.1): an entry is
// -name, --name, -name=value or --name=value, so a bare word, `-`, `--`, a
// third dash or an empty name is a non-flag the Go command refuses for every
// command but `go env` and `go bug`, which suppress the error, and the
// collection's `go list` never sees the user's GOFLAGS as written
// (DEFECTS.md D47). One rule is DepMag's own: a name holding white space, a
// character that does not print, a byte that is not valid UTF-8 or U+FFFD is
// refused too. The Go command refuses it
// as a flag it does not know, and DepMag knows no flag by it either; dropped
// as an unknown entry, `-trimpath<VT>-overlay=ov.json` would analyse where
// the Go command builds nothing, and it reads as two entries to anyone who
// cannot see the control character. U+FFFD prints, and is refused all the
// same: go env -json, which DepMag reads GOFLAGS from, prints a byte that is
// not valid UTF-8 as U+FFFD, so the two cannot be told apart (the owner's
// ruling of 2026-12-21). Any other name of visible characters the Go command
// does not know is not refused here: DepMag keeps no copy of the Go command's
// flag registry, and drops it as before.
func goflagsEntries(s string) ([]string, error) {
	entries := splitGoflags(s)
	for _, tok := range entries {
		if strings.ContainsAny(tok, `'"`) {
			return nil, fmt.Errorf("GOFLAGS entry %q contains a quote: the Go command splits GOFLAGS "+
				"with quoting and DepMag does not, so the effective context cannot be established; "+
				"remove the quote", tok)
		}
	}
	for _, tok := range entries {
		if !strings.HasPrefix(tok, "-") || tok == "-" || tok == "--" || strings.HasPrefix(tok, "---") ||
			strings.HasPrefix(tok, "-=") || strings.HasPrefix(tok, "--=") {
			return nil, fmt.Errorf("GOFLAGS entry %q is not a flag: the Go command reads each entry "+
				"as -name, --name, -name=value or --name=value, and refuses this one", tok)
		}
		if strings.ContainsFunc(goflagName(tok), func(r rune) bool { return unicode.IsSpace(r) || !unicode.IsPrint(r) || r == '\uFFFD' }) {
			return nil, fmt.Errorf("GOFLAGS entry %q is not a flag: its name holds an invisible "+
				"character, a byte that is not UTF-8 or U+FFFD, so the Go command knows no such flag; "+
				"entries are separated by a space, tab, newline or carriage return only", tok)
		}
	}
	return entries, nil
}

// parseGoflags extracts only the graph-affecting settings from the entries
// goflagsEntries admits. Anything else the user set is theirs, and GoFlags
// passes on the entries in preserved.
//
// Each of the four takes a value, so a bare -tags, -mod, -modfile or
// -overlay is refused as the Go command refuses it for `go list` ("flag needs
// an argument"), rather than skipped (DEFECTS.md D47); `-mod=` carries an
// empty value, which is read as unset, as the Go command reads it. Whether a
// passed-on entry needs a value is the Go command's to say, and a dropped
// one never reaches it.
func parseGoflags(s string) (map[string]string, error) {
	entries, err := goflagsEntries(s)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, tok := range entries {
		name := goflagName(tok)
		if !applied[name] {
			continue
		}
		_, value, ok := strings.Cut(tok, "=")
		if !ok {
			return nil, fmt.Errorf("GOFLAGS entry %q needs a value: the Go command reads -%s=value "+
				"and refuses a bare -%s", tok, name, name)
		}
		if prev, dup := out[name]; dup && prev != value {
			return nil, &ConflictError{"-" + name, Source{"GOFLAGS", prev}, Source{"GOFLAGS", value}}
		}
		out[name] = value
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
// no go.work is in effect. Resolve leaves it empty; internal/collect reads
// the members after Resolve and refuses a go.work that uses no module, so a
// go.work in effect always has a member here.
func (c Context) InWorkspace() bool { return len(c.Workspace) > 0 }
