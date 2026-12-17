package collect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/lucaf/depmag/internal/gotool"
)

// This file holds the stops of §9.4 that ADR-0013 adds or rewords, each exit
// 2 with no result, and the internal guard on naming:
//
//   - the cache stop (cacheStop), checked after each listing and before
//     configuration discovery (§9.1.1);
//   - a matched package of a pattern outside the analysis root whose import
//     path is not within its module's path (outsideModuleError through
//     labelError), checked at naming and before the pattern is named;
//   - any other listed package of which the same holds (outsideListed),
//     checked once, immediately before a result is returned.
//
// No diagnostic here attributes what it reports: none says a file was edited,
// and none says anything changed while DepMag ran.

// outsideModuleError is withinModule's failure: an import path the Go command
// reported that is not within the path of the module it places the package
// in, by whole path elements: neither that path nor that path and "/" and
// more, so corp.example/yz/p is not within corp.example/y. A layout the Go
// command builds reaches it, a vendor directory whose modules.txt lists a
// package under such a module (DEFECTS.md D68), so it is no internal
// invariant. DepMag stops, exit 2 with no result, and says what it saw (the
// owner's ruling of 2026-12-01; §9.4 as ADR-0013 amends it).
type outsideModuleError struct{ importPath, module string }

func (e *outsideModuleError) Error() string {
	return fmt.Sprintf("it matched package %s, which the Go command places in module %s, "+
		"and the package's import path is not within that module's path: it neither equals it "+
		"nor begins with it followed by a slash", e.importPath, e.module)
}

// unnamedError is the internal guard on naming (ADR-0013): the Go command
// accepted a `...` pattern outside the analysis root, and no step of §9.4's
// rule names it. start is the folder the pattern's `...` begins in, as DepMag
// spelled it. On the evidence of go1.27.1 no accepted layout reaches it: the
// Go command refuses a `...` directory pattern whose starting folder lies, as
// written, in no main module's folder, and such a folder names the pattern.
type unnamedError struct{ start string }

func (e *unnamedError) Error() string { return "no folder names it" }

// labelError is renderTarget's failure for the n-th typed pattern, which lies
// outside the analysis root. A matched package outside its module is said as
// what DepMag saw, in one message for a pattern naming one directory and for
// a `...` pattern; a pattern nothing names is the internal guard's; every
// other failure keeps its handling, an internal invariant. The pattern is not
// quoted in the first.
func labelError(n int, err error) error {
	var om *outsideModuleError
	if errors.As(err, &om) {
		return fmt.Errorf("target pattern %d lies outside the analysis root, and DepMag stops: %v", n, err)
	}
	var un *unnamedError
	if errors.As(err, &un) {
		return fmt.Errorf("internal invariant violated (not a user error): the Go command accepted "+
			"target pattern %d, which lies outside the analysis root, and DepMag cannot name it; "+
			"its `...` begins in folder %s", n, un.start)
	}
	return fmt.Errorf("internal invariant violated (not a user error): target "+
		"pattern %d lies outside the analysis root and cannot be labelled: %v", n, err)
}

// cacheStopError is the cache stop's diagnostic (§9.4): the pattern, by its
// position among the typed patterns and as typed; the module cache, by its
// cleaned path; the first qualifying package that is not exempt, with its
// module and version; and a last line with the two remedies.
type cacheStopError struct {
	n                                int
	pattern, cache, pkg, module, ver string
}

func (e *cacheStopError) Error() string {
	return fmt.Sprintf("target pattern %d, %s, starts in a folder that holds the Go module cache, %s, "+
		"and DepMag stops: the Go command directly matched package %s from module %s %s, which would "+
		"count that module as first-party in this analysis\n\nmove the module cache outside that "+
		"folder and set GOMODCACHE to its new location, or name the intended packages individually",
		e.n, strconv.Quote(e.pattern), e.cache, e.pkg, e.module, e.ver)
}

// cacheStop is §9.4's cache stop, whose rule the specification states there
// and in no other place (ADR-0013). It is checked after each listing a run
// takes, on what that listing reported: raw. dir is the directory the
// patterns were typed in and the Go command ran in, as spelled; gomodcache
// the value the Go command reports for GOMODCACHE; vendorDir the vendor
// directory the Go command reads in vendor mode, beside go.work in a
// workspace and at the main module's root otherwise.
//
// The module cache's path is gomodcache cleaned by text, before any symbolic
// link is followed. A relative value is first joined to dir and then cleaned
// (the owner's decision 22 of 2026-12-17). An empty value means there is no
// module cache to check, and nothing stops (decision 23). A value the Go
// command refuses never reaches this: the listing failed with its refusal.
//
// The steps, in S9's order. (a) The starting folder and the cache's cleaned
// path are each resolved by filepath.EvalSymlinks (decision 22). (b) The
// cache is confirmed absent, and the listing does not stop the run, where
// that resolution finds that the path does not exist or that an element of
// it is not a directory, or where what it resolves to is not a directory.
// (c) Otherwise the two are compared by whole path elements: the resolved
// paths where both resolved, and the cleaned paths as written where either
// could not be resolved for another reason, as permission denied, a loop, or
// more links than the resolver follows.
//
// A pattern starts above the module cache where its starting folder holds
// the cache at least one path element below it. Of such a pattern, a package
// qualifies where the pattern matched it itself and the Go command places it
// in a module that is not a main module, has a version and is not replaced
// by a directory. In vendor mode a qualifying package is exempt where the
// pattern's text after its starting folder is exactly `...`, the starting
// folder is vendorDir or below it, and the package's reported directory is
// the starting folder or below it, the last two compared as written only.
// Patterns are taken in typed order; the first with a qualifying package
// that is not exempt ends the run, naming the first such package in byte
// order of import path.
func cacheStop(dir, vendorDir string, vendorMode bool, gomodcache string, patterns []string, raw []gotool.RawPackage) error {
	if gomodcache == "" {
		return nil
	}
	cache := gomodcache
	if !filepath.IsAbs(cache) {
		cache = filepath.Join(dir, cache)
	}
	cache = filepath.Clean(cache)

	cacheResolved, err := filepath.EvalSymlinks(cache)
	if err == nil {
		var fi fs.FileInfo
		if fi, err = os.Stat(cacheResolved); err == nil && !fi.IsDir() {
			return nil
		}
	}
	if isAbsent(err) {
		return nil
	}
	cacheOK := err == nil

	for i, p := range patterns {
		m := cleanPattern(p)
		if !isFilesystemPattern(m) {
			continue
		}
		start := patternBase(dir, m)
		if start == "" {
			continue
		}
		start = filepath.Clean(start)
		a, b := start, cache
		if cacheOK {
			if resolved, err := filepath.EvalSymlinks(start); err == nil {
				a, b = resolved, cacheResolved
			}
		}
		if a == b || !within(a, b) {
			continue
		}
		elems := strings.Split(m, "/")
		k := slices.IndexFunc(elems, func(e string) bool { return strings.Contains(e, "...") })
		exemptible := vendorMode && k == len(elems)-1 && elems[k] == "..." &&
			vendorDir != "" && within(filepath.Clean(vendorDir), start)

		var first *gotool.RawPackage
		for j := range raw {
			r := &raw[j]
			if r.ForTest != "" || !slices.Contains(r.Match, m) || !qualifies(r.Module) {
				continue
			}
			if exemptible && r.Dir != "" && within(start, filepath.Clean(r.Dir)) {
				continue
			}
			if first == nil || r.ImportPath < first.ImportPath {
				first = r
			}
		}
		if first != nil {
			return &cacheStopError{n: i + 1, pattern: p, cache: cache, pkg: first.ImportPath,
				module: first.Module.Path, ver: first.Module.Version}
		}
	}
	return nil
}

// qualifies reports a module that is not a main module, has a version and is
// not replaced by a directory. A module that another module at a version
// replaces qualifies, under its own path and its selected version.
func qualifies(m *gotool.RawModule) bool {
	if m == nil || m.Main || m.Version == "" {
		return false
	}
	return m.Replace == nil || m.Replace.Version != ""
}

// isAbsent reports a failure that confirms a path names no folder: it does
// not exist, a symbolic link to a missing folder included, or an element of
// it is not a directory. Every other failure, as permission denied or too
// many links, confirms nothing.
func isAbsent(err error) bool {
	return err != nil && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR))
}

// listedPackage is one record of a listing as outsideListed compares it: the
// import path the package is compared by, and the path of the module the Go
// command places it in.
type listedPackage struct{ path, module string }

// listedPackages are the records of one listing that §9.4's third stop
// compares (ADR-0013's B′): every record the Go command gives a module, a
// package only imported included. A record of a copy built for a test is
// compared by the import path of the package it copies, read from its
// importers' ImportMap and never off the bracketed name (§10.3). Two kinds of
// record are no package of any module path and are left out, each recognised
// by the records' fields: the generated test program, which is no copy and
// imports copies built for its test; and a package of external tests, a copy
// for a test that is not the package under test and is reported in that
// package's directory.
func listedPackages(raw []gotool.RawPackage) []listedPackage {
	under, _ := underlyingPaths(raw)
	variant := map[string]bool{}
	dirOf := map[string]string{}
	for i := range raw {
		r := &raw[i]
		if r.ForTest != "" {
			variant[r.ImportPath] = true
		} else {
			dirOf[r.ImportPath] = r.Dir
		}
	}
	var out []listedPackage
	for i := range raw {
		r := &raw[i]
		if r.Module == nil {
			continue
		}
		path := r.ImportPath
		if r.ForTest == "" {
			if slices.ContainsFunc(r.Imports, func(imp string) bool { return variant[imp] }) {
				continue
			}
		} else {
			u, ok := under[r.ImportPath]
			if !ok {
				continue
			}
			if d, listed := dirOf[r.ForTest]; u != r.ForTest && listed && d != "" && d == r.Dir {
				continue
			}
			path = u
		}
		out = append(out, listedPackage{path: path, module: r.Module.Path})
	}
	return out
}

// outsideListed is §9.4's third stop: a listed package the Go command places
// in a module whose path its import path is not within, the first in byte
// order of import path over every listing the run took. It runs once, after
// every collection and every validation of the configuration succeeded,
// immediately before a result is returned.
func outsideListed(listed []listedPackage) error {
	var first *listedPackage
	for i := range listed {
		l := &listed[i]
		if _, err := withinModule(l.path, l.module); err == nil {
			continue
		}
		if first == nil || l.path < first.path || l.path == first.path && l.module < first.module {
			first = l
		}
	}
	if first == nil {
		return nil
	}
	return fmt.Errorf("DepMag stops: the Go command places package %s in module %s, and the "+
		"package's import path is not within that module's path: it neither equals it nor begins "+
		"with it followed by a slash", first.path, first.module)
}
