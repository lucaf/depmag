// Package gotool runs the Go command and decodes its structured output.
//
// The Go command is the compatibility boundary (spec §9): module resolution,
// build-tag evaluation, vendor selection and workspace semantics are its job,
// not ours. This package never parses display text, and its one text parser
// reads two go.work directives only (workfile.go, DEFECTS.md D39).
//
// One Runner owns the environment for an analysis, so `go env` and `go list`
// observe exactly the same one. Discovering the context under different
// constraints than the collection runs under would describe a different
// program than the one measured (§2.2.1).
package gotool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Runner executes the Go command in one directory under one environment.
type Runner struct {
	Dir     string   // working directory; every invocation runs here
	Bin     string   // the go binary; "go" unless overridden
	Environ []string // the complete environment, offline unless AllowDownload

	// SumOverlay is an -overlay file the collection writes for itself, never
	// the user's: it replaces SumFile, a workspace's checksum file, by the same
	// file where it exists and deletes it where it does not, so the Go command
	// reads it as it is and refuses to update it (DEFECTS.md D53). Passed on
	// the command line of every `go list` and nowhere else, in its own
	// argument so that no path needs quoting, and kept out of every
	// diagnostic; empty outside a workspace.
	SumOverlay string
	SumFile    string

	// ListFlags are passed on the command line of every `go list`, after the
	// subcommand and the checksum overlay, each as its own argument: the
	// resolved -tags, which a GOFLAGS entry cannot carry whole, since a tag
	// typed on the command line can hold a GOFLAGS separator (DEFECTS.md
	// D57). The Go command applies GOFLAGS before its command line, so a
	// flag here is the effective one. Kept out of every diagnostic, as the
	// checksum overlay is; the diagnostic names the arguments the caller gave.
	ListFlags []string
}

// Offline is the default execution contract (§9.2). `-mod=readonly` prevents
// go.mod from being written but does not prevent downloads: the Go command
// will still fetch modules missing from the cache, and with GOTOOLCHAIN=auto
// it will fetch a newer toolchain named by go.mod. These four settings are
// what actually make the default path offline.
var Offline = []string{
	"GOPROXY=off",
	"GONOPROXY=none",
	"GOSUMDB=off",
	"GOTOOLCHAIN=local",
}

// NewRunner builds a Runner rooted at dir. When allowDownload is false the
// offline contract is applied on top of the inherited environment.
func NewRunner(dir string, allowDownload bool) *Runner {
	env := os.Environ()
	if !allowDownload {
		env = append(env, Offline...)
	}
	return &Runner{Dir: dir, Bin: "go", Environ: env}
}

// With returns a copy of the Runner with extra environment entries appended.
// Later entries win, which is how the resolved context is imposed on `go list`
// after `go env` has been used to discover it.
func (r *Runner) With(extra ...string) *Runner {
	c := *r
	c.Environ = append(append([]string(nil), r.Environ...), extra...)
	return &c
}

// Error carries a failed Go command with enough context to act on.
//
// Root is the Runner's Dir, the working directory assigned to the Go command.
// §9.4 permits an error message to show such a path, "whole or rewritten", so
// removing it from the message is DepMag's choice and not a rule.
//
// Args are the arguments as the caller gave them, without the Runner's
// SumOverlay, and the overlay's path is removed from the message too: it is a
// file of DepMag's own in the temporary directory, which says nothing to the
// reader and identifies this machine.
type Error struct {
	Args    []string
	Stderr  string
	Root    string
	Err     error
	Overlay string // the SumOverlay passed, if any
	SumFile string // the file it protected, if any
}

func (e *Error) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" {
		msg = e.Err.Error()
	}
	return fmt.Sprintf("go %s: %s", strings.Join(e.Args, " "), e.sanitize(msg))
}

// sanitize replaces Overlay with "<checksum overlay>", Root with "." and the
// home directory with "~", wherever msg spells them so, so that a diagnostic
// pasted into an issue carries less of the reporter's machine.
func (e *Error) sanitize(msg string) string {
	if e.Overlay != "" {
		msg = strings.ReplaceAll(msg, e.Overlay, "<checksum overlay>")
	}
	if e.Root != "" {
		msg = strings.ReplaceAll(msg, e.Root, ".")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" {
		msg = strings.ReplaceAll(msg, home, "~")
	}
	return msg
}

// NoMatch reports whether a failed load's stderr holds anything that could
// come from a pattern naming nothing, rather than only from a broken analysis.
// It reads the whole invocation, so with several patterns it cannot say
// which: it decides only whether each pattern is loaded again on its own, and
// it establishes no pattern's classification. "is not in std" is also printed
// for an import missing from std, a load failure of a target that matched
// (DEFECTS.md D51); "matched no packages" beside another pattern's load
// failure (D62); and a `pattern ` line for a //go:embed pattern, or under an
// -overlay naming an absent file. Which pattern matched nothing is
// PatternUnmatched's, on that pattern's own load.
func (e *Error) NoMatch() bool {
	// A refused checksum update is not a zero-match, whatever else stderr
	// holds: beside a pattern matching nothing the Go command prints that
	// pattern's warning, "matched no packages", before the refusal, and the
	// failure is the refusal (DEFECTS.md D53).
	if e.SumUpdateRefused() {
		return false
	}
	for _, needle := range []string{
		"directory not found",
		"matched no packages",
		"no Go files",
		"is not in std",
	} {
		if strings.Contains(e.Stderr, needle) {
			return true
		}
	}
	// A wildcard over a missing directory reports `pattern ./nosuch/...:
	// lstat ./nosuch/: no such file or directory`, which none of the needles
	// above catches - so it escaped as a raw toolchain error instead of the
	// per-pattern zero-match of spec §4.3.1.
	//
	// Both halves are required. "no such file or directory" alone is far too
	// broad: a missing toolchain or an unreadable module reports it too, and
	// classing those as a zero-match would give a confidently wrong
	// diagnostic. The `pattern ` prefix is what the Go command emits only
	// when it is a PATTERN that failed to resolve.
	return strings.Contains(e.Stderr, "pattern ") &&
		strings.Contains(e.Stderr, "no such file or directory")
}

// PatternUnmatched reports whether the failed load of one pattern, given in
// the canonical form the Go command prints it in (collect's cleanPattern),
// failed because that pattern itself matches nothing. It holds the standard
// NoMatch's last clause states, that the message must concern the pattern
// and not anything the pattern's packages do, to every form, and reads each
// line whole:
//
//	package <pattern> is not in std (<dir>)                  an import path naming nothing
//	pattern <pattern>: lstat <dir>: no such file or directory a wildcard over a missing directory
//	stat <dir>: directory not found                           a missing literal directory
//	no Go files in <dir>                                      a literal directory holding none
//
// Measured on go1.26.3, go1.26.8 and go1.27.1, offline, for nosuchstd/pkg,
// ./nosuch/..., ./nosuch/foo..., ./nosuch, and ./empty, with and without
// -test. In every failure measured of a package the pattern matched, the
// message came after a position or a prefix, not at the start of a line: an
// import missing from std as `cmd/app/main.go:4:2: package nosuchstd/pkg is
// not in std`, the same from a test file after `go: can't load test package:
// `, and a failing //go:embed pattern after the embedding file's position. A
// line beginning `pattern <pattern>: stat ` is not the wildcard's form
// either: cmd/go lstats only the directory its walk starts from (read in
// go1.27.1's cmd/go/internal/fsys.WalkDir), and an -overlay naming an absent
// file in a directory absent on disk gives `stat` of that file while the
// wildcard matches packages.
//
// The two directory forms name an absolute directory rather than the
// pattern. They are taken from the load of that one pattern alone, which is
// how they concern it, and they are what a literal directory pattern gives.
//
// A form spelled otherwise, a pattern printed otherwise than canonical says
// (an absolute Windows spelling, unmeasured), and every other failure
// establish nothing: the caller then reports the target's own failure, not a
// pattern matching nothing. A refused checksum update is never a pattern
// matching nothing (D53).
func (e *Error) PatternUnmatched(canonical string) bool {
	if e.SumUpdateRefused() {
		return false
	}
	for line := range strings.SplitSeq(e.Stderr, "\n") {
		switch {
		case strings.HasPrefix(line, "package "+canonical+" is not in std ("):
			return true
		case strings.HasPrefix(line, "pattern "+canonical+": lstat ") &&
			strings.HasSuffix(line, ": no such file or directory"):
			return true
		case strings.HasPrefix(line, "stat ") && strings.HasSuffix(line, ": directory not found"):
			return true
		case strings.HasPrefix(line, "no Go files in "):
			return true
		}
	}
	return false
}

func (e *Error) Unwrap() error { return e.Err }

// SumUpdateRefused reports whether the Go command stopped because it needed
// to update the checksum file the Runner's SumOverlay protects. Two inputs:
// Overlay, set only when this invocation was given the SumOverlay, says the
// protection was in force; the message, which the Go command prints when the
// checksum file it would update is part of an overlay (modfetch's WriteGoSum,
// read in go1.26.3, go1.26.8 and go1.27.1), says that is why it stopped. The
// message says go.sum whatever the file is named. Nothing structured tells
// this failure apart, its exit status is the Go command's ordinary 1, so a
// reworded message is not recognised: the failure is then reported as the Go
// command's own, or, beside a pattern matching nothing, as that zero-match
// (NoMatch). Nothing is written either way.
func (e *Error) SumUpdateRefused() bool {
	return e.Overlay != "" &&
		strings.Contains(e.Stderr, "updates to go.sum needed, but go.sum is part of the overlay")
}

// OfflineHint reports whether a failure looks like missing local data rather
// than a broken invocation, so the diagnostic can say what is actually wrong.
func (e *Error) OfflineHint() bool {
	s := e.Stderr
	for _, needle := range []string{
		"module lookup disabled",
		"cannot query module",
		"GOPROXY=off",
		"missing go.sum entry",
		"no required module provides",
		"toolchain not available",
		"go.mod requires go >=",
	} {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

func (r *Runner) run(args ...string) ([]byte, error) {
	argv := args
	if len(args) > 0 && args[0] == "list" && (r.SumOverlay != "" || len(r.ListFlags) > 0) {
		argv = []string{"list"}
		if r.SumOverlay != "" {
			argv = append(argv, "-overlay="+r.SumOverlay)
		}
		argv = append(append(argv, r.ListFlags...), args[1:]...)
	}
	cmd := exec.Command(r.Bin, argv...)
	cmd.Dir = r.Dir
	cmd.Env = withPWD(r.Environ, r.Dir)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		e := &Error{Args: args, Stderr: stderr.String(), Root: r.Dir, Err: err}
		if r.SumOverlay != "" && len(argv) != len(args) {
			e.Overlay, e.SumFile = r.SumOverlay, r.SumFile
		}
		return stdout.Bytes(), e
	}
	return stdout.Bytes(), nil
}

// GoEnv is the subset of `go env -json` that affects the analysed graph or
// identifies the toolchain performing the analysis.
type GoEnv struct {
	GOOS        string `json:"GOOS"`
	GOARCH      string `json:"GOARCH"`
	CGOEnabled  string `json:"CGO_ENABLED"`
	GOWORK      string `json:"GOWORK"`
	GOMOD       string `json:"GOMOD"`
	GOFLAGS     string `json:"GOFLAGS"`
	GOVERSION   string `json:"GOVERSION"`
	GOTOOLCHAIN string `json:"GOTOOLCHAIN"`
	GOROOT      string `json:"GOROOT"`
	GOMODCACHE  string `json:"GOMODCACHE"`
	GOPROXY     string `json:"GOPROXY"`
	GOTMPDIR    string `json:"GOTMPDIR"`

	// GOFIPS140 is the setting as `go env` reports it, a value also where
	// nothing sets it; empty where the Go command does not know the setting.
	GOFIPS140 string `json:"GOFIPS140"`
}

// Env reports the effective Go environment for this analysis.
//
// GOFLAGS here is the effective value, which includes settings persisted with
// `go env -w`. Reading it from the process environment alone would miss those,
// and they affect `go list` just the same.
func (r *Runner) Env() (GoEnv, error) {
	out, err := r.envJSON()
	if err != nil {
		return GoEnv{}, err
	}
	var e GoEnv
	if err := json.Unmarshal(out, &e); err != nil {
		return GoEnv{}, fmt.Errorf("decoding go env: %w", err)
	}
	return e, nil
}

// ModDirectives are the declared directives of a go.mod or go.work.
type ModDirectives struct {
	Go        string `json:"Go"`
	Toolchain string `json:"Toolchain"`
}

// Directives reports the `go` and `toolchain` directives.
//
// `go list -m -json` exposes the go directive but not the toolchain one, so
// this uses `go mod edit -json`. Despite the subcommand name it only prints:
// with -json and no edit flags it does not write go.mod.
//
// file, when given, is read instead of the main module's go.mod, and takes
// precedence over a -modfile in GOFLAGS: it is how a go.mod an overlay
// replaces is read, since `go mod edit` reads the file on disk.
func (r *Runner) Directives(file ...string) (ModDirectives, error) {
	out, err := r.run(append([]string{"mod", "edit", "-json"}, file...)...)
	if err != nil {
		return ModDirectives{}, err
	}
	var d ModDirectives
	if err := json.Unmarshal(out, &d); err != nil {
		return ModDirectives{}, fmt.Errorf("decoding go mod edit: %w", err)
	}
	return d, nil
}

// RawPackage mirrors the fields of `go list -json` this project consumes.
// Machine-local paths are present here and are removed at the collection
// boundary; they must not travel further (§9.4).
type RawPackage struct {
	ImportPath string `json:"ImportPath"`
	Name       string `json:"Name"`
	Standard   bool   `json:"Standard"`
	DepOnly    bool   `json:"DepOnly"`
	ForTest    string `json:"ForTest"`

	// Match carries the patterns that matched this package, in the CANONICAL
	// form the toolchain reports - not the string the user typed. Every
	// spelling that reaches a reserved name reports that reserved name,
	// whatever route it took, which is why target validation is anchored on
	// this field rather than on a mirror of the toolchain's normalisation
	// (spec 2.1 stage 2, 9). Arrays merge across patterns in argument order
	// and may repeat a pattern.
	Match   []string `json:"Match"`
	Imports []string `json:"Imports"`

	// ImportMap maps an import path as written in this package's source to
	// the package ID the Go command resolved it to, where the two differ.
	// Under a test-aware load that is how a synthetic variant is named by
	// its importers: measured on internal/collect/testdata/testseeds, the
	// importer of "example.com/app/b [example.com/app/a.test]" records
	// ImportMap {"example.com/app/b": "example.com/app/b [example.com/app/a.test]"}.
	// It is the structured record of a variant's underlying package path,
	// which §10.3 aggregates by and forbids reading off the bracketed ID.
	ImportMap map[string]string `json:"ImportMap"`

	Dir        string `json:"Dir"`
	Root       string `json:"Root"`
	Module     *RawModule
	Error      *RawError
	DepsErrors []*RawError `json:"DepsErrors"`
}

// RawModule mirrors the module block of a `go list -json` record.
type RawModule struct {
	Path      string     `json:"Path"`
	Version   string     `json:"Version"`
	Main      bool       `json:"Main"`
	GoVersion string     `json:"GoVersion"`
	Dir       string     `json:"Dir"`
	GoMod     string     `json:"GoMod"`
	Replace   *RawModule `json:"Replace"`
}

// RawError is a load error reported by the Go command.
type RawError struct {
	Pos string   `json:"Pos"`
	Err string   `json:"Err"`
	Ime []string `json:"ImportStack"`
}

// ListDeps returns every package reachable from the target patterns.
//
// -deps gives the transitive closure, which is the graph this project analyses.
// -e is deliberately not used: a package the Go command cannot load is a fact
// about the analysis, and swallowing it would produce a graph that silently
// omits part of the program.
func (r *Runner) ListDeps(patterns ...string) ([]RawPackage, error) {
	return r.listDeps(false, patterns)
}

// ListDepsTest is the test-aware load: `go list -pgo=off -deps -test -json`. It is the
// graph G_test of spec §10.1, and it is what the `include` and `only` modes
// analyse. The synthetic variants it adds are distinct nodes during analysis
// and merge only at the reporting boundary (§10.3).
func (r *Runner) ListDepsTest(patterns ...string) ([]RawPackage, error) {
	return r.listDeps(true, patterns)
}

func (r *Runner) listDeps(withTests bool, patterns []string) ([]RawPackage, error) {
	// -pgo=off, its own argument on the command line, which the Go command
	// applies after GOFLAGS: under its default -pgo=auto a main package's
	// default.pgo makes the load list a copy of every package that main
	// reaches, and an inherited -pgo does the same, so the graph analysed is
	// the one with profile-guided optimization off (DEFECTS.md D52). An
	// inherited -pgo is not passed on (buildctx's preserved).
	args := []string{"list", "-pgo=off", "-deps"}
	if withTests {
		args = append(args, "-test")
	}
	args = append(args, "-json")
	args = append(args, patterns...)
	out, err := r.run(args...)
	if err != nil {
		return nil, err
	}
	return decodePackages(out)
}

// decodePackages decodes a `go list -json` stream and refuses it when two of
// its records share an ID but differ (DEFECTS.md D60). Everything downstream
// keys a package by its ID, so of two such records one would replace the
// other, and the surface only the lost one leads to would be missing from a
// result that still reads as complete. Measured on go1.26.3, go1.26.8 and
// go1.27.1: `go list -deps -test` gives a package in a directory named
// cmd/m.test the ID of the test main it generates for cmd/m, and a package in
// p_test the ID of p's external test package, both exiting 0.
//
// A repetition is kept once when it is equivalent, every decoded field equal
// (sameRecord). Records are compared as decoded, so the JSON's spacing and
// key order cannot make two of them differ. Every load passes through here,
// both loads of --tests=only and the per-pattern probe included, before any
// record is read by its ID.
//
// A conflict does not stop the decoding: the error carries every record
// listed, so that the target's own findings, which the records establish
// whatever their IDs, are still reported beside it (collect.Collect).
func decodePackages(out []byte) ([]RawPackage, error) {
	dec := json.NewDecoder(bytes.NewReader(out))
	var pkgs []RawPackage
	var conflict *ConflictError
	at := map[string]int{}
	for {
		var p RawPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decoding go list: %w", err)
		}
		if i, seen := at[p.ImportPath]; seen {
			diff := sameRecord(&pkgs[i], &p)
			if diff == "" {
				continue
			}
			if conflict == nil {
				conflict = &ConflictError{ID: p.ImportPath, Difference: withModulePaths(diff, pkgs[i].Module, p.Module)}
			}
		} else {
			at[p.ImportPath] = len(pkgs)
		}
		pkgs = append(pkgs, p)
	}
	if conflict != nil {
		conflict.Packages = pkgs
		return nil, conflict
	}
	return pkgs, nil
}

// ConflictError reports two different records the Go command listed under one
// package ID (DEFECTS.md D60), the first such ID in the stream.
type ConflictError struct {
	ID         string
	Difference string // what tells the two apart, as sameRecord states it
	// Packages is every record listed, both of each conflicting pair. A
	// repetition equivalent to the first record under its ID is dropped; one
	// equivalent only to a later record of a pair is kept. It is for the
	// checks the target's patterns need, which read Match and Module record
	// by record; nothing is analysed from it.
	Packages []RawPackage
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("the Go command listed two different packages with the ID %q: %s. "+
		"DepMag identifies a package by its ID and cannot analyse both, and keeping either "+
		"would silently drop the other, so there is no result. For the tests of a package p "+
		"the Go command generates packages with the IDs %q and %q, and another package whose "+
		"import path is p.test or p_test, from a directory or a module of that name, can have "+
		"the same ID; the two IDs differ once either package's import path does",
		e.ID, e.Difference, "p.test", "p_test [p.test]")
}

// sameRecord returns "" when two records are equivalent, and otherwise the
// first decoded field in which they differ, the first record being the one
// listed earlier, phrased for a diagnostic without a directory or other
// machine-local value. Every field RawPackage decodes is
// compared: each is either read by the analysis or tells apart two packages
// in different directories. An absent list or map equals an empty one.
func sameRecord(a, b *RawPackage) string {
	switch {
	case a.Name != b.Name:
		return fmt.Sprintf("the first is package %q and the second package %q", a.Name, b.Name)
	case a.ForTest != b.ForTest && b.ForTest == "":
		return fmt.Sprintf("the first is built for the test of %q and the second is not", a.ForTest)
	case a.ForTest != b.ForTest && a.ForTest == "":
		return fmt.Sprintf("the second is built for the test of %q and the first is not", b.ForTest)
	case a.ForTest != b.ForTest:
		return fmt.Sprintf("the first is built for the test of %q and the second for %q", a.ForTest, b.ForTest)
	case a.Standard != b.Standard:
		return "only one of them is in the standard library"
	case !sameModule(a.Module, b.Module):
		return moduleDifference(a.Module, b.Module)
	case !slices.Equal(a.Imports, b.Imports):
		return importDifference(a.Imports, b.Imports)
	case !maps.Equal(a.ImportMap, b.ImportMap):
		return "they resolve their imports differently"
	case a.Dir != b.Dir || a.Root != b.Root:
		return "their source directories differ"
	case a.DepOnly != b.DepOnly || !slices.Equal(a.Match, b.Match):
		return "the target matches them differently"
	case !sameError(a.Error, b.Error) || !slices.EqualFunc(a.DepsErrors, b.DepsErrors, sameError):
		return "they report different load errors"
	}
	return ""
}

// importDifference names an import one record has and the other lacks, or
// says that the two list the same imports otherwise.
func importDifference(a, b []string) string {
	for _, imp := range a {
		if !slices.Contains(b, imp) {
			return fmt.Sprintf("the first imports %q and the second does not", imp)
		}
	}
	for _, imp := range b {
		if !slices.Contains(a, imp) {
			return fmt.Sprintf("the second imports %q and the first does not", imp)
		}
	}
	return "they list their imports differently"
}

// moduleDifference names the modules of two records whose modules differ, by
// path only: a module's directory, go.mod and replacement directory are
// machine-local.
func moduleDifference(a, b *RawModule) string {
	switch {
	case a == nil:
		return fmt.Sprintf("the first belongs to no module and the second to module %q", b.Path)
	case b == nil:
		return fmt.Sprintf("the first belongs to module %q and the second to no module", a.Path)
	case a.Path != b.Path:
		return fmt.Sprintf("the first belongs to module %q and the second to module %q", a.Path, b.Path)
	}
	return fmt.Sprintf("both belong to module %q, recorded differently", a.Path)
}

// withModulePaths adds the two records' module paths to a difference found
// in another field first, when those paths differ: which modules the two
// belong to tells them apart whatever was compared before. Two modules of
// one path add nothing, however else they are recorded.
func withModulePaths(diff string, a, b *RawModule) string {
	if (a == nil) == (b == nil) && (a == nil || a.Path == b.Path) {
		return diff
	}
	if m := moduleDifference(a, b); m != diff {
		return diff + ", and " + m
	}
	return diff
}

func sameModule(a, b *RawModule) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Path == b.Path && a.Version == b.Version && a.Main == b.Main &&
		a.GoVersion == b.GoVersion && a.Dir == b.Dir && a.GoMod == b.GoMod &&
		sameModule(a.Replace, b.Replace)
}

func sameError(a, b *RawError) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Pos == b.Pos && a.Err == b.Err && slices.Equal(a.Ime, b.Ime)
}

// MainModules reports the main modules, in the order the Go command lists
// them: in workspace mode, every `use`d module (§4.3.1). Each record's Dir is
// the module's root as the Go command spells it, which for a workspace member
// is go.work's spelling of its `use` path (ADR-0012).
//
// Only records with a go.mod are kept. Measured on a go.work with no `use`
// directive, `go list -m -json` reports one main module, the synthetic
// `command-line-arguments`, which carries no GoMod and is no member.
func (r *Runner) MainModules() ([]RawModule, error) {
	out, err := r.run("list", "-m", "-json")
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	var mods []RawModule
	for {
		var m RawModule
		if err := dec.Decode(&m); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decoding go list -m: %w", err)
		}
		if m.Main && m.GoMod != "" {
			mods = append(mods, m)
		}
	}
	return mods, nil
}

// WorkDirectives reports the `go` and `toolchain` directives of the go.work in
// effect, read with `go work edit -print`, which prints without writing when
// given no edit flags. Either is empty when go.work does not declare it.
//
// Not `-json`: through Go 1.26 it omits the documented Toolchain field
// (golang/go#75941, fixed for 1.27, not backported; reproduced by the owner on
// go1.26.3 and go1.26.8, DEFECTS.md D39). `-print` reports the declared
// directive there, so one path runs on every version.
//
// file, when given, is read instead of the go.work in effect, as for
// Directives.
func (r *Runner) WorkDirectives(file ...string) (ModDirectives, error) {
	out, err := r.run(append([]string{"work", "edit", "-print"}, file...)...)
	if err != nil {
		return ModDirectives{}, err
	}
	return parseWorkDirectives(out), nil
}
