package collect

import (
	"errors"
	"fmt"
)

// outsideModuleError is withinModule's failure: an import path the Go command
// reported that is not within the path of the module it places the package
// in, by whole path elements: neither that path nor that path and "/" and
// more, so corp.example/yz/p is not within corp.example/y. A layout the Go
// command builds reaches it, a vendor directory whose modules.txt lists a
// package under such a module (DEFECTS.md D68), so it is no internal
// invariant. §9.4 writes
// such a pattern's label as an import path within its module, which has no
// form here; by the owner's ruling of 2026-12-01 DepMag stops, exit 2 with
// no result, and says what it saw (DEFECTS.md D69 records the rules that
// say otherwise).
type outsideModuleError struct {
	importPath, module string
	// from is the package the import path was read from, where importPath is
	// a directory's and not the package's own; "" where it is the package's.
	from string
}

func (e *outsideModuleError) Error() string {
	if e.from == "" {
		return fmt.Sprintf("it matched package %s, which the Go command places in module %s, "+
			"and the package's import path is not within that module's path: it neither equals it "+
			"nor begins with it followed by a slash", e.importPath, e.module)
	}
	return fmt.Sprintf("it matched package %s, which the Go command places in module %s, and %s, "+
		"the import path that package gives the directory where the pattern's `...` begins, is "+
		"not within that module's path: it neither equals it nor begins with it followed by a slash",
		e.from, e.module, e.importPath)
}

// readFrom records, on withinModule's failure for a directory's import path,
// the package that import path was read from.
func readFrom(err error, pkg string) error {
	var om *outsideModuleError
	if errors.As(err, &om) {
		c := *om
		c.from = pkg
		return &c
	}
	return err
}

// labelError is renderTarget's refusal of the n-th pattern, which lies outside
// the analysis root, when targetLabel fails. A package outside its module is
// said as what DepMag saw; every other failure keeps its handling, an
// internal invariant.
func labelError(n int, err error) error {
	var om *outsideModuleError
	if errors.As(err, &om) {
		return fmt.Errorf("target pattern %d lies outside the analysis root, and DepMag cannot "+
			"label it and stops: %v", n, err)
	}
	return fmt.Errorf("internal invariant violated (not a user error): target "+
		"pattern %d lies outside the analysis root and cannot be labelled: %v", n, err)
}
