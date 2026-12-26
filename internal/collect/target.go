package collect

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/lucaf/depmag/internal/gotool"
	"github.com/lucaf/depmag/internal/model"
)

// A target names packages by an anchored path (spec §2.1). This file holds the
// two stages that enforce it, the per-pattern zero-match rule, and the matched
// set those produce.
//
// The failure this exists to prevent is measured, not hypothetical: on
// testdata/versioned, `depmag all` reported 2 first-party and 0 external where
// `depmag ./...` reported 1 and 1. The whole external surface became
// first-party, with decided_by: target, no assertion and no diagnostic.

// reservedNames name a ROLE in module or toolchain metadata and enrol whatever
// currently fills it. `go help packages` declares five; `work` resolves on
// this toolchain without appearing in that list, which is exactly how it
// reached review unnoticed.
//
// This list is NORMATIVE (spec §2.1). A future meta-name is a bare literal,
// indistinguishable before resolution from a legitimate single-element import
// path such as `module app`, so no check can detect one and a toolchain that
// introduces one requires an ADR revision. The anchor property below is the
// criterion for amending this list, not a substitute for it.
var reservedNames = map[string]bool{
	"all":  true,
	"std":  true,
	"cmd":  true,
	"main": true,
	"tool": true,
	"work": true,
}

// The three rejection kinds are distinct because the DIAGNOSTIC is what the
// fixtures assert, not the exit code. Every one of these exits 2, so an
// exit-code assertion passes against an implementation that refuses for the
// wrong reason - and "unresolved pattern" for a pattern that matched three
// packages is factually false.
var (
	// ErrReservedTarget is a pattern whose canonical form is a reserved name.
	ErrReservedTarget = errors.New("target names a reserved name rather than packages")

	// ErrUnanchoredTarget is a wildcard with no literal first element. It does
	// not name packages; it filters the entire load.
	ErrUnanchoredTarget = errors.New("target is an unanchored wildcard")

	// ErrNoModule is a target whose matched packages all own no module, so
	// none can be inside a first-party closure.
	ErrNoModule = errors.New("the target's matched packages own no module")
)

// cleanPattern mirrors the normalisation `go list` applies before it decides
// what a pattern names. Measured: Go normalises as path.Clean does, keeping
// the leading "./" of a relative pattern except when the cleaned result is "."
// itself.
//
//	./a/   -> ./a      .//a     -> ./a      ./  -> .
//	./a/.  -> ./a      ./b/../a -> ./a
//
// It also rewrites `\` to `/` in every NON-absolute pattern, on every
// platform, before cleaning - measured, `all\` and `x\..\all` both resolve
// as `all`, and `.\...` as `./...`. That rewrite is mirrored here, because
// without it the rule-5 comparison reports every Windows-native spelling as an
// unresolved pattern, which is false for a pattern that resolved. On Windows
// that is every path a user types, so the tool would never analyse anything.
//
// This is declared as mirroring MEASURED `go list` behaviour, not as derived
// from toolchain internals (spec §9's toolchain boundary), and it is still
// permitted to be incomplete. Its residual risk stays one-directional: a
// pattern this mirrors wrongly is reported UNRESOLVED, a loud failure, never
// silently accepted. The no-collapse property belongs to stage 2, which reads
// the toolchain's own output instead of predicting it.
//
// UNMEASURED: what `Match` reports for a Windows ABSOLUTE pattern
// (`C:\proj\cmd\...`). Go does not rewrite backslashes in an absolute
// pattern, and no Windows toolchain was available. Drive-letter paths are
// therefore treated as absolute and left alone rather than rewritten; if that
// is wrong the failure is again a false UNRESOLVED, not a collapse.
func cleanPattern(p string) string {
	// Go treats an empty pattern as ".", and path.Clean("") returns "." too.
	// Special-casing it here produced a false "unanchored wildcard: " for an
	// unquoted empty shell variable.
	if isAbsPattern(p) {
		return path.Clean(p)
	}
	q := strings.ReplaceAll(p, `\`, "/")
	c := path.Clean(q)
	if strings.HasPrefix(q, "./") && c != "." {
		c = "./" + c
	}
	return c
}

// renderTarget is §9.4's normalization of `target` at the collection boundary
// (DEFECTS.md D1): every filesystem-path pattern is re-based to the analysis
// root, and a pattern that is not a filesystem path passes through unchanged.
//
// The value re-based is the pattern's canonical form as the toolchain reports
// it in Match (§2.1), not the typed string: `go list` reports `./dep/../cmd/app`
// and `./cmd/app` alike as `./cmd/app`, so the two, one analysis, get one
// target. The typed pattern only selects its Match value, through the same
// cleanPattern correspondence the zero-match check has already verified; a
// pattern with no Match value is an invariant failure, not a fallback to the
// typed string. Match is relative to the working directory the load ran in, or
// absolute, and is re-based from there.
//
// The rendered spelling is the anchored `./`-prefixed form, cleaned as
// cleanPattern cleans. Bare, the root's own `<root>/...` would be `...`, an
// unanchored wildcard. The one place the prefix drops is the root itself:
// `./` cleans to `.`, the §11 fixture row "`./` yields `Match=["."]` with the
// prefix dropped".
//
// A rendering whose first element after `./` is `..` lies outside the
// analysis root, and its `target` entry is a label instead (§9.4, ADR-0011):
// it names the pattern by a module and a path within it, so that two
// checkouts at different locations stay comparable (§2.2). The rendering is
// kept beside the label as its relative path, in TargetLocations, and is not
// part of identity. However far it climbs it is written, to the filesystem
// root included. No pattern is refused merely for lying outside it:
// vendorRefusals' refusal is for the layout (ADR-0012, D4), cacheStop's for a
// `...` pattern that starts above the module cache, and labelError's for a
// matched package whose import path is not within its module's path
// (DEFECTS.md D68, D69; ADR-0013).
//
// A `...` pattern into the vendor directory directly below a workspace
// member's root, in vendor mode, is labelled by §9.4's vendor rule (ADR-0012,
// D1 and D2): vs holds the members' roots there and is nil elsewhere. Every
// other `...` pattern outside the root is named by its starting folder
// (ADR-0013), for which nm holds the folders the records do not carry.
//
// The rendered entries are then sorted in byte order and repeats removed, on
// the owner's ruling of 2026-10-15 (PENDING-DECISIONS.md O13): `target` is
// part of result identity (§8.4), and the order or repetition of the typed
// patterns does not change the analysis. What was typed stays in
// Result.invoked, which the printed command renders (D30).
//
// Inside and outside are read lexically, as the toolchain resolved the
// pattern: the working directory as spelled (the Go command is given it as PWD,
// gotool.withPWD), the analysis root as the Go command reports it from there,
// and the pattern. That is the reading DEFECTS.md D33 rules, on the toolchain
// boundary and on avoidability, and it decides inside and outside. Its cost,
// a second identity for one analysis typed through two spellings, stands: a
// cross-spelled pattern renders outside and is labelled, beside the `./`
// entry the other spelling records (ADR-0011, R3). Resolving only the bases
// did worse (MILESTONE-0012). Naming a `...` pattern outside the root is the
// one place symbolic links are followed here (§9.4, ADR-0013).
//
// A pattern filepath.Rel cannot render (on Windows, another volume) lies
// outside the analysis root and has no relative path: it is labelled, and
// its TargetLocation's RelativePath is nil. An entry that comes out absolute
// is an invariant failure, asserted at runtime as §3.4's identity is, and
// returned as an error, never emitted: an absolute pattern never reaches
// `target` (§9.4).
func renderTarget(root, dir string, patterns []string, raw []gotool.RawPackage, vs *vendorScope, nm naming) ([]string, []TargetLocation, error) {
	matched := map[string][]*gotool.RawPackage{}
	for i := range raw {
		for _, m := range raw[i].Match {
			matched[m] = append(matched[m], &raw[i])
		}
	}
	out := make([]string, len(patterns))
	locs := []TargetLocation{}
	for i, p := range patterns {
		m := cleanPattern(p)
		if len(matched[m]) == 0 {
			return nil, nil, fmt.Errorf("internal invariant violated (not a user error): target "+
				"pattern %d has no Match value, although every pattern resolved", i+1)
		}
		// A pattern that is not a filesystem path passes through unchanged
		// (§9.4): as typed, not as cleaned.
		out[i] = p
		if !isFilesystemPattern(m) {
			continue
		}
		abs := m
		if !isAbsPattern(m) {
			abs = filepath.Join(dir, filepath.FromSlash(m))
		}
		var relPath *string
		if rel, err := filepath.Rel(root, abs); err == nil {
			r := cleanPattern("./" + filepath.ToSlash(rel))
			if !outside(r) {
				out[i] = r
				continue
			}
			relPath = &r
		}
		label, err := targetLabel(m, abs, matched[m], vs.vendorDirOf(dir, m), nm)
		if err != nil {
			// The pattern is not quoted: it can be a machine-local absolute
			// path. A package outside its module is not an invariant (D68).
			return nil, nil, labelError(i+1, err)
		}
		out[i] = label
		locs = append(locs, TargetLocation{Target: label, RelativePath: relPath})
	}
	for i, t := range out {
		if filepath.IsAbs(t) || isAbsPattern(t) {
			// The pattern is not quoted: the entry is a machine-local path.
			return nil, nil, fmt.Errorf("internal invariant violated (not a user error): target "+
				"pattern %d would be recorded as an absolute path", i+1)
		}
	}
	slices.Sort(out)
	slices.SortFunc(locs, compareLocations)
	locs = slices.CompactFunc(locs, func(a, b TargetLocation) bool { return compareLocations(a, b) == 0 })
	return slices.Compact(out), locs, nil
}

// TargetLocation is one object of §9.4's `target_locations`: the label of a
// target outside the analysis root, and the relative path beside it, the
// rendering with its `./`. RelativePath is nil where no rendering exists (on
// Windows, a pattern on another volume). It is not part of result identity.
type TargetLocation struct {
	Target       string
	RelativePath *string
}

// compareLocations is §9.4's order: by label, then by relative path, a
// missing one first.
func compareLocations(a, b TargetLocation) int {
	if c := strings.Compare(a.Target, b.Target); c != 0 {
		return c
	}
	switch {
	case a.RelativePath == nil && b.RelativePath == nil:
		return 0
	case a.RelativePath == nil:
		return -1
	case b.RelativePath == nil:
		return 1
	}
	return strings.Compare(*a.RelativePath, *b.RelativePath)
}

// outside reports a rendering whose first element after `./` is `..`, read
// lexically (§9.4).
func outside(rendering string) bool {
	return rendering == "./.." || strings.HasPrefix(rendering, "./../")
}

// memberFolder is a main module's path and the folder the Go command reports
// for it: a workspace member, or outside a workspace the main module.
type memberFolder struct{ path, dir string }

// naming is what naming a `...` pattern outside the analysis root reads
// beside the pattern's own records (§9.4, ADR-0013): the main modules'
// folders, and the standard library's source folder, GOROOT's src. All come
// from commands DepMag runs anyway; naming adds no Go command.
type naming struct {
	members   []memberFolder
	gorootSrc string
}

// targetLabel is §9.4's label of a filesystem-path pattern outside the
// analysis root. m is the canonical pattern, abs the directory it names, and
// recs the records whose Match carries m. vdir is the member's vendor
// directory a `...` pattern lies in, under §9.4's vendor rule (ADR-0012), or
// "" outside it.
//
// Before any pattern is named, a package the pattern matched itself that the
// Go command places in a module whose path its import path is not within
// stops the run (§9.4's second stop, ADR-0013's B): the first such package in
// byte order of import path, for a pattern naming one directory, for a `...`
// pattern, and for one the vendor rule labels.
//
// A pattern naming one directory is labelled from import paths, as the Go
// command gives them, and not from directories: `module:`, the module path,
// `:`, and the package's import path within that module, or `std:` and the
// import path for the standard library. Spellings the Go command resolves to
// one package, through a symbolic link or not, give one label, and a link
// inside a module that gives the package a second import path gives it a
// second label, as matched_packages has a second entry.
//
// A `...` pattern into a member's vendor directory (vdir) is read from its
// path below that directory, lexically, and not from the import paths the Go
// command reports (ADR-0012, rulings 2 and 3): the start is that path up to
// the element before the first containing `...`, and where it is the module
// meant's path or below it the label is that module's `module:` label,
// otherwise `vendor:` and the pattern below the vendor directory. The module
// meant is the one whose path sorts first among the modules of the packages
// the pattern matched.
//
// Every other `...` pattern is named by its starting folder, the directory
// before its first element containing `...` (dotsLabel). Where no step of
// that rule names it, the internal guard reports it (unnamedError).
func targetLabel(m, abs string, recs []*gotool.RawPackage, vdir string, nm naming) (string, error) {
	// The packages the pattern matched, not a test variant's record, which
	// carries the same Match: ForTest names the package under test.
	var pkgs []*gotool.RawPackage
	modules := map[string]bool{}
	for _, r := range recs {
		if r.ForTest != "" {
			continue
		}
		pkgs = append(pkgs, r)
		if r.Module != nil {
			modules[r.Module.Path] = true
		}
	}
	if len(pkgs) == 0 {
		return "", errors.New("it matched no package of its own")
	}
	slices.SortFunc(pkgs, func(a, b *gotool.RawPackage) int { return strings.Compare(a.ImportPath, b.ImportPath) })
	for _, r := range pkgs {
		if r.Module == nil {
			continue
		}
		if _, err := withinModule(r.ImportPath, r.Module.Path); err != nil {
			return "", err
		}
	}

	elems := strings.Split(m, "/")
	k := slices.IndexFunc(elems, func(e string) bool { return strings.Contains(e, "...") })
	if k >= 0 && vdir == "" {
		start := filepath.Join(abs, strings.Repeat("../", len(elems)-k))
		if label, ok := dotsLabel(start, strings.Join(elems[k:], "/"), pkgs, nm); ok {
			return label, nil
		}
		return "", &unnamedError{start: start}
	}

	// A pattern naming one directory matches within one module. A `...`
	// pattern can match packages of more than one, in vendor mode and
	// outside it; for the vendor rule the module meant is the one whose path
	// sorts first among the modules of the packages the pattern matched
	// (§9.4, ADR-0012), and its packages alone are read below.
	prefix, module := "std:", ""
	if len(modules) > 0 {
		module = slices.Sorted(maps.Keys(modules))[0]
		prefix = "module:" + module + ":"
		pkgs = slices.DeleteFunc(pkgs, func(r *gotool.RawPackage) bool {
			return r.Module == nil || r.Module.Path != module
		})
	} else {
		for _, r := range pkgs {
			if !r.Standard {
				return "", errors.New("a matched package belongs to no module and is not in the standard library")
			}
		}
	}
	if k >= 0 {
		return vendorLabel(filepath.Join(abs, strings.Repeat("../", len(elems)-k)), vdir, strings.Join(elems[k:], "/"), module)
	}
	folder, err := withinModule(pkgs[0].ImportPath, module)
	if err != nil {
		return "", err
	}
	return prefix + folder, nil
}

// dotsLabel names a `...` pattern outside the analysis root, outside the
// vendor rule, by its starting folder (§9.4, ADR-0013). start is that folder
// as the pattern spells it from the directory it was typed in, rest the
// pattern from its first element containing `...` on, and pkgs the packages
// the pattern matched itself, no copy built for a test among them. ok is
// false where none of the three steps names the pattern.
//
//  1. Only where rest is exactly `...`: the starting folder's own package,
//     where exactly one matched package's folder is the starting folder, as
//     written or once symbolic links are resolved, and every other matched
//     package of that package's module has its import path or one below it,
//     the standard library's packages taken as one group. The label is that
//     package's module and import path.
//  2. Otherwise the nearest folder, among those the Go command reports for
//     the matched packages' modules and the standard library's source folder,
//     that holds the starting folder; on a tie the module path first in byte
//     order, `std` counted as a path. The label is the module and the path
//     below the folder.
//  3. Otherwise the innermost main module's folder that holds the starting
//     folder as written.
func dotsLabel(start, rest string, pkgs []*gotool.RawPackage, nm naming) (label string, ok bool) {
	start = filepath.Clean(start)
	startResolved, startErr := filepath.EvalSymlinks(start)

	if rest == "..." {
		var own []*gotool.RawPackage
		for _, r := range pkgs {
			f, ok := packageFolder(r)
			if !ok {
				continue
			}
			f = filepath.Clean(f)
			if f != start {
				fr, err := filepath.EvalSymlinks(f)
				if err != nil || startErr != nil || fr != startResolved {
					continue
				}
			}
			own = append(own, r)
		}
		if len(own) == 1 && ownPackageIsReliable(own[0], pkgs) {
			c := own[0]
			if c.Module == nil {
				return "std:" + c.ImportPath + "/" + rest, true
			}
			// B has passed, so the import path is within the module's path.
			if folder, err := withinModule(c.ImportPath, c.Module.Path); err == nil {
				return joinLabel("module:"+c.Module.Path+":", folder, rest), true
			}
		}
	}

	type holder struct {
		prefix, sortKey, below string
		depth                  int
	}
	var best *holder
	seen := map[string]bool{}
	consider := func(prefix, sortKey, folder string, asWrittenOnly bool) {
		if folder == "" || seen[prefix] {
			return
		}
		seen[prefix] = true
		below, ok := pathBelow(filepath.Clean(folder), start, startResolved, startErr == nil, asWrittenOnly)
		if !ok {
			return
		}
		h := &holder{prefix: prefix, sortKey: sortKey, below: below, depth: depthOf(below)}
		if best == nil || h.depth < best.depth || h.depth == best.depth && h.sortKey < best.sortKey {
			best = h
		}
	}
	for _, r := range pkgs {
		switch {
		case r.Module != nil:
			consider("module:"+r.Module.Path+":", r.Module.Path, moduleFolder(r.Module), r.Module.Main)
		case r.Standard:
			consider("std:", "std", nm.gorootSrc, false)
		}
	}
	if best != nil {
		return joinLabel(best.prefix, best.below, rest), true
	}

	var member *memberFolder
	for i := range nm.members {
		mf := &nm.members[i]
		if mf.dir == "" || !within(filepath.Clean(mf.dir), start) {
			continue
		}
		if member == nil || depthBetween(mf.dir, start) < depthBetween(member.dir, start) {
			member = mf
		}
	}
	if member != nil {
		below, err := filepath.Rel(filepath.Clean(member.dir), start)
		if err == nil {
			return joinLabel("module:"+member.path+":", filepath.ToSlash(below), rest), true
		}
	}
	return "", false
}

// joinLabel writes a label's prefix, a path below a module's or a member's
// folder, `.` for the folder itself, and the rest of the pattern.
func joinLabel(prefix, below, rest string) string {
	if below == "." || below == "" {
		return prefix + rest
	}
	return prefix + below + "/" + rest
}

// depthOf is the number of path elements of a slash-separated path below a
// folder, 0 for `.`.
func depthOf(below string) int {
	if below == "." || below == "" {
		return 0
	}
	return len(strings.Split(below, "/"))
}

// depthBetween is the number of path elements between a folder and a path at
// or below it, as written.
func depthBetween(folder, p string) int {
	rel, err := filepath.Rel(filepath.Clean(folder), p)
	if err != nil {
		return 0
	}
	return depthOf(filepath.ToSlash(rel))
}

// moduleFolder is the folder the Go command reports for a module: its Dir,
// or, where it reports none for the module itself, as in vendor mode, the
// directory that replaces it. "" where it reports neither.
func moduleFolder(m *gotool.RawModule) string {
	if m.Dir != "" {
		return m.Dir
	}
	if m.Replace != nil && m.Replace.Version == "" {
		return m.Replace.Dir
	}
	return ""
}

// packageFolder is the one folder a matched package gives for the comparison
// with a starting folder (§9.4). For a package the Go command loads from a
// vendor directory, which is one of a module that is not a main module and
// for which the Go command reports no directory of the module itself, it is
// the folder reported for the module joined with the package's path within
// the module, and never the vendor copy's directory; ok is false where the
// module has no reported folder. For every other package it is the directory
// the Go command reports for it.
func packageFolder(r *gotool.RawPackage) (folder string, ok bool) {
	if r.Module != nil && !r.Module.Main && r.Module.Dir == "" {
		mf := moduleFolder(r.Module)
		if mf == "" {
			return "", false
		}
		below, err := withinModule(r.ImportPath, r.Module.Path)
		if err != nil {
			return "", false
		}
		return filepath.Join(mf, filepath.FromSlash(below)), true
	}
	return r.Dir, r.Dir != ""
}

// ownPackageIsReliable is the safeguard on a starting folder's own package
// (§9.4): every other package the pattern matched itself that the Go command
// places in the candidate's module has the candidate's import path or one
// below it, by whole path elements. For this comparison alone the standard
// library's packages are one group, as if of one module. A package of no
// module outside the standard library names nothing.
func ownPackageIsReliable(c *gotool.RawPackage, pkgs []*gotool.RawPackage) bool {
	if c.Module == nil && !c.Standard {
		return false
	}
	for _, r := range pkgs {
		if r == c {
			continue
		}
		if c.Module == nil {
			if r.Module != nil || !r.Standard {
				continue
			}
		} else if r.Module == nil || r.Module.Path != c.Module.Path {
			continue
		}
		if r.ImportPath != c.ImportPath && !strings.HasPrefix(r.ImportPath, c.ImportPath+"/") {
			return false
		}
	}
	return true
}

// pathBelow reports whether folder holds a starting folder, and the path
// below it, under the first that succeeds of the Go command's four
// comparisons in the Go command's order (§9.4): both as written; the starting
// folder resolved through symbolic links; the folder resolved; both resolved.
// A main module's folder is compared as written only. The path is the one the
// comparison that succeeded gives: the starting folder's as the pattern
// spells it where it took that folder as written, the resolved folder's
// where it resolved it.
func pathBelow(folder, start, startResolved string, startOK, asWrittenOnly bool) (string, bool) {
	rel := func(parent, p string) (string, bool) {
		if !within(parent, p) {
			return "", false
		}
		r, err := filepath.Rel(parent, p)
		return filepath.ToSlash(r), err == nil
	}
	if r, ok := rel(folder, start); ok {
		return r, true
	}
	if asWrittenOnly {
		return "", false
	}
	if startOK {
		if r, ok := rel(folder, startResolved); ok {
			return r, true
		}
	}
	folderResolved, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", false
	}
	if r, ok := rel(folderResolved, start); ok {
		return r, true
	}
	if startOK {
		if r, ok := rel(folderResolved, startResolved); ok {
			return r, true
		}
	}
	return "", false
}

// vendorLabel is §9.4's label of a `...` pattern into a member's vendor
// directory (ADR-0012, D1 and D2). base is the directory before the
// pattern's first element containing `...`, vdir the vendor directory it lies
// in, rest the pattern from that element on, and module the module meant.
// The start is base's path below vdir, read lexically; at or below the
// module's path, compared by whole elements, it gives the module's `module:`
// label with its folder part read from the same path, and otherwise
// `vendor:` and the pattern below vdir.
func vendorLabel(base, vdir, rest, module string) (string, error) {
	if module == "" {
		return "", errors.New("a matched package in a vendor directory belongs to no module")
	}
	rel, err := filepath.Rel(vdir, base)
	if err != nil {
		return "", err
	}
	start := ""
	if rel != "." {
		start = filepath.ToSlash(rel)
	}
	if start == module || strings.HasPrefix(start, module+"/") {
		if folder := strings.TrimPrefix(strings.TrimPrefix(start, module), "/"); folder != "" {
			return "module:" + module + ":" + folder + "/" + rest, nil
		}
		return "module:" + module + ":" + rest, nil
	}
	if start == "" {
		return "vendor:" + rest, nil
	}
	return "vendor:" + start + "/" + rest, nil
}

// vendorScope is what §9.4's vendor rule reads (ADR-0012): the module roots
// of the workspace members, as the Go command spells them, in vendor mode.
// It is nil outside a workspace or outside vendor mode, where the vendor rule
// does not apply; naming by a member's folder (ADR-0013) reads the members
// from naming, in every mode.
type vendorScope struct{ roots []string }

// newVendorScope is the vendor rule's scope, or nil where it does not apply.
func newVendorScope(vendorMode bool, roots []string) *vendorScope {
	if !vendorMode || len(roots) == 0 {
		return nil
	}
	return &vendorScope{roots: roots}
}

// within reports p at or below parent, by whole elements, as spelled.
func within(parent, p string) bool {
	rel, err := filepath.Rel(parent, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// patternBase is the directory a `...` pattern names before its first element
// containing `...`, as spelled from dir, or "" for a pattern that has no such
// element.
func patternBase(dir, m string) string {
	elems := strings.Split(m, "/")
	k := slices.IndexFunc(elems, func(e string) bool { return strings.Contains(e, "...") })
	if k < 0 {
		return ""
	}
	prefix := strings.Join(elems[:k], "/")
	if isAbsPattern(m) {
		if prefix == "" {
			return string(filepath.Separator)
		}
		return filepath.FromSlash(prefix)
	}
	return filepath.Join(dir, filepath.FromSlash(prefix))
}

// vendorDirs are the vendor directories directly below a member's root, the
// element `vendor` byte for byte, that a `...` pattern's directory lies in,
// each with the root it lies below. A pattern lies in two only where one
// member's root is inside another's vendor directory, which vendorRefusals
// refuses.
func (vs *vendorScope) vendorDirs(dir, m string) (dirs, owners []string) {
	if vs == nil {
		return nil, nil
	}
	base := patternBase(dir, m)
	if base == "" {
		return nil, nil
	}
	for _, r := range vs.roots {
		if v := filepath.Join(r, "vendor"); within(v, base) {
			dirs, owners = append(dirs, v), append(owners, r)
		}
	}
	return dirs, owners
}

// vendorDirOf is the member's vendor directory a `...` pattern lies in, or "".
func (vs *vendorScope) vendorDirOf(dir, m string) string {
	dirs, _ := vs.vendorDirs(dir, m)
	if len(dirs) == 0 {
		return ""
	}
	return dirs[0]
}

// vendorRefusals is §9.4's refusal (ADR-0012, D4): the typed patterns, of a
// filesystem-path `...` pattern rendering outside the analysis root, that
// lie in a member's vendor directory holding, at or below it, the vendor
// directory itself included, another member's root, whether or not the
// pattern reaches that member's directory. There a pattern's path below the
// vendor directory, which the vendor rule reads, need not name its packages
// as the Go command does: which member's directory a directory there is read
// in depends on go.work's order. A pattern naming one directory is labelled
// by its package's import path, reading no path below the vendor directory.
// Where a matched package's import path is not within its module's path,
// labelError stops, for either kind of pattern (D68, ADR-0013).
// A go.mod that is no member's root does not count.
//
// The caller runs it once every pattern has passed the zero-match check and
// before configuration discovery (§9.1.1), so the refusal adds no diagnostic
// to an invocation an earlier step refuses.
func vendorRefusals(root, dir string, patterns []string, vs *vendorScope) []string {
	if vs == nil {
		return nil
	}
	var bad []string
	for _, p := range patterns {
		m := cleanPattern(p)
		if !isFilesystemPattern(m) {
			continue
		}
		abs := m
		if !isAbsPattern(m) {
			abs = filepath.Join(dir, filepath.FromSlash(m))
		}
		if rel, err := filepath.Rel(root, abs); err == nil && !outside(cleanPattern("./"+filepath.ToSlash(rel))) {
			continue
		}
		dirs, owners := vs.vendorDirs(dir, m)
		if refusedIn(vs.roots, dirs, owners) {
			bad = append(bad, p)
		}
	}
	return bad
}

// refusedIn reports a vendor directory, of dirs, holding at or below it the
// root of a member other than the one it belongs to.
func refusedIn(roots, dirs, owners []string) bool {
	for i, v := range dirs {
		for _, r := range roots {
			if r != owners[i] && within(v, r) {
				return true
			}
		}
	}
	return false
}

// withinModule is an import path with the module path and the `/` after it
// removed, `.` for the module's own; for the standard library, whose module
// is "", the import path itself.
func withinModule(importPath, module string) (string, error) {
	switch {
	case module == "":
		return importPath, nil
	case importPath == module:
		return ".", nil
	case strings.HasPrefix(importPath, module+"/"):
		return strings.TrimPrefix(importPath, module+"/"), nil
	}
	return "", &outsideModuleError{importPath: importPath, module: module}
}

// isFilesystemPattern reports a canonical pattern that names a directory
// rather than an import path: absolute, or `.`/`..` or below either.
func isFilesystemPattern(c string) bool {
	return isAbsPattern(c) || c == "." || c == ".." ||
		strings.HasPrefix(c, "./") || strings.HasPrefix(c, "../")
}

// isAbsPattern reports whether a pattern names a location absolutely, on
// either platform's spelling. A leading slash covers unix; a drive letter
// covers Windows, where Go leaves the backslashes of an absolute pattern
// alone, so rewriting them here would diverge from what `Match` reports.
func isAbsPattern(p string) bool {
	if strings.HasPrefix(p, "/") {
		return true
	}
	if len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		c := p[0]
		return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
	}
	return false
}

// anchored reports whether a canonical pattern names a location.
//
// An absolute path names one by construction; its first slash-separated
// element is empty, so a first-element reading alone would reject the whole
// class. Otherwise the first element must be a literal containing no wildcard:
// `corp.example/...` is a prefix and identifies, `corp.example...` and
// `...auth` are scans and discover.
func anchored(c string) bool {
	if c == "" {
		return false
	}
	if isAbsPattern(c) {
		return true
	}
	// Separators are `/` AND `\`. Go rewrites `\` to `/` in every
	// non-absolute pattern, on every platform, before it cleans - so the
	// canonical form of `.\...` is `./...` and of `corp.example\...` is
	// `corp.example/...`, both of which are anchored and both of which are
	// valid targets. Splitting on `/` alone made the whole backslash string
	// one element, and the `...` inside it then read as an unanchored
	// wildcard: measured, this rejected both of those valid targets with a
	// diagnostic that was factually false.
	//
	// Stage 1 is permitted to be INCOMPLETE - to miss a rejection - but
	// nothing licenses it to refuse a target the anchor property accepts.
	// Treating `\` as a separator keeps it sound in that direction: `all\`
	// and `x\..\...` now pass stage 1 and are caught by stage 2, which is
	// where the ADR puts the guarantee anyway.
	first := c
	if i := strings.IndexAny(c, `/\`); i >= 0 {
		first = c[:i]
	}
	return !strings.Contains(first, "...")
}

// classify applies the anchor property to one CANONICAL pattern. Order is
// load-bearing: compare against the reserved names first, then anchor.
// Comparing before cleaning admits `all/` and `x/../all`; anchoring before
// cleaning admits `x/../...`, whose typed first element is the literal `x` but
// whose cleaned form is the unanchored `...` - measured, 580 packages.
func classify(canonical string) error {
	if reservedNames[canonical] {
		return fmt.Errorf("%w: %s", ErrReservedTarget, canonical)
	}
	if !anchored(canonical) {
		return fmt.Errorf("%w: %s", ErrUnanchoredTarget, canonical)
	}
	return nil
}

// rejectPatterns is STAGE 1, pre-invocation, and is an OPTIMISATION rather
// than the guarantee. It refuses the spellings anyone actually types without
// paying for a resolution - `depmag all` on a large repository should fail
// fast, not after a full load. It is permitted to be incomplete.
//
// It applies to every pattern in the argument list, not only to a sole
// pattern: measured, `depmag std ./internal/model` exits 0 today.
func rejectPatterns(patterns []string) error {
	for _, p := range patterns {
		if err := classify(cleanPattern(p)); err != nil {
			return err
		}
	}
	return nil
}

// rejectMatchValues is STAGE 2, post-resolution, and is THE GUARANTEE.
//
// The argument is unconditional and mentions no mirror. A collapse means the
// matched set was seeded from records that a reserved or unanchored pattern
// matched. Those records exist, and each carries that pattern's canonical form
// in Match, because Match is what the toolchain matched them by. This scans
// every entry of every record. So a collapse implies this fires, which implies
// no collapse - which is why it survives a normalisation this project cannot
// see, and why stage 1 passing is never grounds to skip it.
//
// EVERY entry, not the first: merged arrays put the reserved value in
// non-first position. Measured, `./vendor/... ./... 'all\'` yields
// Match=["./vendor/...","all"] on the vendored records, and reversing the
// argument order puts it first instead.
//
// On rejection the caller discards the records and exits without building the
// matched set, so resolving in order to reject hands nothing to the analysis.
func rejectMatchValues(raw []gotool.RawPackage) error {
	for i := range raw {
		for _, m := range raw[i].Match {
			if err := classify(m); err != nil {
				return err
			}
		}
	}
	return nil
}

// unresolvedPatterns returns the typed patterns that matched nothing.
//
// Every pattern must resolve (spec §4.3.1): a pattern contributing nothing
// while still being printed as part of the target is an error. The toolchain
// does not already do this, and an implementation testing only literal
// patterns will wrongly conclude that it does - measured, only the wildcard
// form over an existing directory holding no package warns and exits 0.
//
// The comparison is against the mirrored form, and its residual risk is
// ONE-DIRECTIONAL: a pattern whose mirrored form appears in no record is
// reported unresolved, so an imperfect mirror produces a false rejection of a
// working target rather than silent acceptance of a rejected one.
func unresolvedPatterns(patterns []string, provenance map[model.PackageID][]string) []string {
	present := map[string]bool{}
	for _, ms := range provenance {
		for _, m := range ms {
			present[m] = true
		}
	}
	var out []string
	for _, p := range patterns {
		if !present[cleanPattern(p)] {
			out = append(out, p)
		}
	}
	return out
}

// matchedPackages computes the seed of F0 (spec §2.4, §8) and the per-pattern
// provenance that the zero-match rule needs.
//
//	MatchedPackages = { p : p.Match is non-empty }
//	                ∪ { p : p.ForTest names a matched package ∧ ¬p.DepOnly }
//
// Clause 2 is required, not decorative: an external test package such as
// `p_test [p.test]` carries no Match, so without it everything that package
// imports falls outside F0 and is reported ownerless while being attributable.
//
// Both signals are needed. Match is inherited by a synthetic variant and
// DepOnly is not - measured, `example.com/app/b` and `example.com/app/b
// [a.test]` carry the same Match and differ only in DepOnly. Clause 2 without
// DepOnly seeds packages of OTHER modules, silently promoting them to
// first-party.
//
// The generated `<pkg>.test` binary carries neither Match nor ForTest and is a
// graph node, not a seed: the toolchain generated it, the project did not
// author it.
//
// Bracketed display names are never parsed (spec §10.3). The base paths come
// from the clause-1 records that carry no ForTest, which are the real packages
// by construction.
func matchedPackages(raw []gotool.RawPackage) []model.PackageID {
	seed := map[model.PackageID]bool{}
	base := map[string]bool{}

	for i := range raw {
		p := &raw[i]
		if len(p.Match) == 0 {
			continue
		}
		id := model.PackageID(p.ImportPath)
		seed[id] = true
		if p.ForTest == "" {
			base[p.ImportPath] = true
		}
	}

	for i := range raw {
		p := &raw[i]
		if len(p.Match) != 0 || p.DepOnly || p.ForTest == "" {
			continue
		}
		if base[p.ForTest] {
			seed[model.PackageID(p.ImportPath)] = true
		}
	}

	out := make([]model.PackageID, 0, len(seed))
	for id := range seed {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ownsNoModule reports the matched packages that own no module, and whether
// EVERY one of them does (spec §4.3.1).
//
// Two species reach it: standard-library packages, which `go list` attaches no
// module to even inside $GOROOT/src where go.mod reads `module std`; and the
// synthetic `command-line-arguments` package a file argument produces, which
// carries Match and a null Module.
//
// A no-module package AMONG the matched packages of an otherwise valid target
// is neither an error nor filtered: it owns no module, is not itself
// third-party surface and is no direct root. It is a target root (§3.2),
// so an external package reached from it is in the target's surface,
// and is ownerless where no direct root owns it (§4.3.1, §4.8).
// The block can be large - `cmd/...` resolves to hundreds of standard
// packages - and that is the user's own naming.
func ownsNoModule(matched []model.PackageID, raw []gotool.RawPackage) (names []string, all bool) {
	// A package owns a module when any record listed under its ID does: of a
	// conflicting pair (DEFECTS.md D60) neither is the package, and the
	// finding is reported only when no record contradicts it.
	mod := make(map[model.PackageID]bool, len(raw))
	for i := range raw {
		id := model.PackageID(raw[i].ImportPath)
		mod[id] = mod[id] || raw[i].Module != nil
	}
	for _, id := range matched {
		if !mod[id] {
			names = append(names, string(id))
		}
	}
	return names, len(matched) > 0 && len(names) == len(matched)
}

// probeUnresolved asks the toolchain which patterns matched nothing, one at a
// time. It runs ONLY when the whole load already failed, which a literal
// directory pattern causes for the entire invocation - so the records that
// would name the culprit never exist.
//
// The whole load's stderr names a directory, not the typed pattern
// (`stat /Users/…/nosuch: directory not found`), and with several patterns
// it cannot say which pattern that directory came from without resolving
// patterns here. Testing the pattern against the filesystem here is
// reimplementing module resolution - the thing §9 exists to refuse.
//
// So the toolchain answers, once per pattern, on a path that is already
// fatal. Each pattern's own load establishes one of three things:
//
//   - it succeeded and listed no record, or it failed in one of the forms in
//     which the Go command says that this pattern matches nothing
//     (gotool.Error.PatternUnmatched): the pattern matched nothing, and is
//     returned;
//   - it succeeded and listed records, a load listing two different records
//     under one ID (DEFECTS.md D60) included: the pattern matched packages;
//   - it failed otherwise: nothing is established. A failed load is not
//     analysed (§9), and its failure is no evidence that the pattern matched
//     nothing (DEFECTS.md D51, D62): an import missing from std, a missing
//     module or a failing //go:embed is a failure of a pattern that matched.
//     Such a pattern is not returned.
//
// Every pattern established as matching nothing is returned, all of them
// included; none is returned that was not established. The caller reports
// the target's original failure when none is.
//
// A conflict is returned beside them. Where no single pattern's load holds
// both records, the patterns that matched are loaded together once more,
// which is the load the target asked for less every pattern whose own load
// did not list records; only a conflict is taken from it. A pattern whose own
// load failed is left out of it, so its failure cannot hide a conflict the
// others' records establish.
//
// failed reports that some pattern's own load failed without establishing
// that it matched nothing; only that it happened is kept, not the failure.
//
// A refused checksum update never establishes that a pattern matched nothing
// (PatternUnmatched, D53). Every record read here comes from a load that
// succeeded.
func probeUnresolved(list func(...string) ([]gotool.RawPackage, error), patterns []string) (unmatched []string, conflict *gotool.ConflictError, failed bool) {
	var good []string
	for _, p := range patterns {
		raw, err := list(p)
		var ce *gotool.ConflictError
		var ge *gotool.Error
		switch {
		case errors.As(err, &ce):
			if conflict == nil {
				conflict = ce
			}
			good = append(good, p)
		case err == nil && len(raw) == 0:
			unmatched = append(unmatched, p)
		case err == nil:
			good = append(good, p)
		case errors.As(err, &ge) && ge.PatternUnmatched(cleanPattern(p)):
			unmatched = append(unmatched, p)
		default:
			failed = true
		}
	}
	if conflict == nil && len(good) > 1 && len(good) < len(patterns) {
		if _, err := list(good...); !errors.As(err, &conflict) {
			conflict = nil
		}
	}
	return unmatched, conflict, failed
}

// matchedProvenance is the per-pattern provenance of §8: which canonical
// pattern matched which package. It is retained internally and never emitted.
//
// Rule 5 consumes it rather than rescanning the raw records, because §8 states
// that this provenance is what makes the per-pattern zero-match rule
// implementable - and an implementation that keeps it while computing the same
// answer some other way makes that statement false.
func matchedProvenance(raw []gotool.RawPackage) map[model.PackageID][]string {
	by := make(map[model.PackageID][]string)
	for i := range raw {
		if len(raw[i].Match) == 0 {
			continue
		}
		id := model.PackageID(raw[i].ImportPath)
		by[id] = append(by[id], raw[i].Match...)
	}
	return by
}

// SpelledAsFilesystemPath reports an argument spelled as a filesystem path
// under the rule renderTarget re-bases target patterns by: `.` or `..`, below
// either, or absolute. It reads the spelling as given and cleans nothing, and
// a `...` anywhere else in it does not count: `example.com/dots/a...b` is an
// import path. internal/report asks it of a subject, which is never a pattern
// (§6.1), only to say so when a subject is spelled as one.
func SpelledAsFilesystemPath(arg string) bool { return isFilesystemPattern(arg) }
