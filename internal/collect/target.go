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
// it names the package by module and import path, which are the same in every
// checkout, so that two checkouts at different locations stay comparable
// (§2.2). The rendering is kept beside the label as its relative path, in
// TargetLocations, and is not part of identity. However far it climbs it is
// written, to the filesystem root included. No pattern is refused for lying
// outside the analysis root; the one refusal, §9.4's for a `...` pattern into
// a vendor directory that holds another workspace member's root (ADR-0012,
// D4), is vendorRefusals', made before configuration discovery.
//
// A `...` pattern into the vendor directory directly below a workspace
// member's root, in vendor mode, is labelled by §9.4's vendor rule (ADR-0012,
// D1 and D2): vs holds the members' roots there and is nil elsewhere.
//
// The rendered entries are then sorted in byte order and repeats removed, on
// the owner's ruling of 2026-10-15 (PENDING-DECISIONS.md O13): `target` is
// part of result identity (§8.4), and the order or repetition of the typed
// patterns does not change the analysis. What was typed stays in
// Result.invoked, which the printed command renders (D30).
//
// Everything is read lexically, as the toolchain resolved the pattern: the
// working directory as spelled (the Go command is given it as PWD,
// gotool.withPWD), the analysis root as the Go command reports it from there,
// and the pattern. That is the reading DEFECTS.md D33 rules, on the toolchain
// boundary and on avoidability, and it decides inside and outside. Its cost,
// a second identity for one analysis typed through two spellings, stands: a
// cross-spelled pattern renders outside and is labelled, beside the `./`
// entry the other spelling records (ADR-0011, R3). Resolving only the bases
// did worse (MILESTONE-0012).
//
// A pattern filepath.Rel cannot render (on Windows, another volume) lies
// outside the analysis root and has no relative path: it is labelled, and
// its TargetLocation's RelativePath is nil. An entry that comes out absolute
// is an invariant failure, asserted at runtime as §3.4's identity is, and
// returned as an error, never emitted: an absolute pattern never reaches
// `target` (§9.4).
func renderTarget(root, dir string, patterns []string, raw []gotool.RawPackage, vs *vendorScope) ([]string, []TargetLocation, error) {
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
		label, err := targetLabel(m, abs, matched[m], vs.vendorDirOf(dir, m))
		if err != nil {
			// The pattern is not quoted: it can be a machine-local absolute path.
			return nil, nil, fmt.Errorf("internal invariant violated (not a user error): target "+
				"pattern %d lies outside the analysis root and cannot be labelled: %v", i+1, err)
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

// targetLabel is §9.4's label of a filesystem-path pattern outside the
// analysis root: `module:`, the module path, `:`, and the pattern written as
// an import path within that module, or `std:` and the import path for the
// standard library. m is the canonical pattern, abs the directory it names,
// and recs the records whose Match carries m. vdir is the member's vendor
// directory a `...` pattern lies in, under §9.4's vendor rule (ADR-0012), or
// "" outside it.
//
// The label is read from import paths, as the Go command gives them, and not
// from directories: spellings the Go command resolves to one package, through
// a symbolic link or not, give one label, and a link inside a module that
// gives the package a second import path gives it a second label, as
// matched_packages has a second entry. A directory is read only to find the
// import path of the directory before a `...` pattern's first element
// containing `...`. Measured on go1.27.1, the Go command matches such a
// pattern outside the main module only lexically below a workspace member's
// directory as go.work spells it (`../lnk/...` through a link to a member is
// refused), and for a package it loads from that member's directory it
// reports Dir in the same spelling, so the count of elements below the
// pattern's directory is read from Dir.
//
// A `...` pattern into a member's vendor directory (vdir) is read instead from
// its path below that directory, lexically, and not from the import paths
// the Go command reports (ADR-0012, rulings 2 and 3): the start is that path
// up to the element before the first containing `...`, and where it is the
// module meant's path or below it the label is that module's `module:` label,
// otherwise `vendor:` and the pattern below the vendor directory.
func targetLabel(m, abs string, recs []*gotool.RawPackage, vdir string) (string, error) {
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
	// Outside vendor mode the Go command matches a directory pattern within
	// one module. In vendor mode a pattern into a vendor directory can match
	// packages of more than one; the module meant is the one whose path sorts
	// first among the modules of the packages the pattern matched (§9.4,
	// ADR-0012), and its packages alone are read below.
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
	slices.SortFunc(pkgs, func(a, b *gotool.RawPackage) int { return strings.Compare(a.ImportPath, b.ImportPath) })
	pkg := pkgs[0]

	elems := strings.Split(m, "/")
	k := slices.IndexFunc(elems, func(e string) bool { return strings.Contains(e, "...") })
	if k < 0 {
		folder, err := withinModule(pkg.ImportPath, module)
		if err != nil {
			return "", err
		}
		return prefix + folder, nil
	}
	rest := strings.Join(elems[k:], "/")
	if vdir != "" {
		return vendorLabel(filepath.Join(abs, strings.Repeat("../", len(elems)-k)), vdir, rest, module)
	}
	// A `...` pattern: the import path of the directory before its first
	// element containing `...`, then the rest of the pattern.
	dirPath, err := prefixImportPath(filepath.Join(abs, strings.Repeat("../", len(elems)-k)), pkg)
	if err != nil {
		return "", err
	}
	folder := "."
	if dirPath != "" {
		if folder, err = withinModule(dirPath, module); err != nil {
			return "", err
		}
	}
	if folder == "." {
		return prefix + rest, nil
	}
	return prefix + folder + "/" + rest, nil
}

// prefixImportPath is the import path of base, the directory a `...`
// pattern names before its first element containing `...`; pkg is a package
// the pattern matched, whose Dir lies below base. The import path is pkg's
// with as many trailing elements removed as Dir has below base. "" is the
// import path of GOROOT's src. A pattern into a member's vendor directory is
// not read here but by vendorLabel, from its path below that directory.
func prefixImportPath(base string, pkg *gotool.RawPackage) (string, error) {
	ip := strings.Split(pkg.ImportPath, "/")
	if below, err := filepath.Rel(base, pkg.Dir); err == nil && below != ".." &&
		!strings.HasPrefix(below, ".."+string(filepath.Separator)) {
		n := 0
		if below != "." {
			n = len(strings.Split(filepath.ToSlash(below), "/"))
		}
		if n > len(ip) {
			return "", errors.New("a matched package's import path is shorter than its directory")
		}
		return strings.Join(ip[:len(ip)-n], "/"), nil
	}
	return "", errors.New("a matched package's directory is not below the pattern's")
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
// It is nil outside a workspace or outside vendor mode, where the rule does
// not apply.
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
// by the import path the Go command gives its package, which reads no path
// below the vendor directory, and is not refused; a go.mod that is no
// member's root does not count.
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
	return "", errors.New("a matched package's import path is not within its module")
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
// is neither an error nor filtered: it owns no module and contributes no
// external surface. The block can be large - `cmd/...` resolves to hundreds of
// standard packages - and that is the user's own naming.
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
