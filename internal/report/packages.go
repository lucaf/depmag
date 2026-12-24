package report

import (
	"bytes"
	"fmt"
	"io"

	"github.com/lucaf/depmag/internal/collect"
)

// Who renders §6.4 for one subject, as whoScreen describes.
func Who(w io.Writer, p Producer, r *collect.Result, subject, kind string) error {
	return whoScreen(w, p, r, subject, kind, WhoOptions{})
}

// WhoPackages is Who with `--packages` (§6.4, ADR-0007): the same screen plus
// one section, packageRows, for an external subject. Every other answer - a
// subject that is not external, and each error - is Who's, unchanged.
func WhoPackages(w io.Writer, p Producer, r *collect.Result, subject, kind string) error {
	return whoScreen(w, p, r, subject, kind, WhoOptions{Packages: true})
}

// whoReportOf is (*collect.Result).WhoReport; a test replaces it to hand the
// screen inconsistent rows.
var whoReportOf = (*collect.Result).WhoReport

// whoReport is the result whoScreen prints, every path included with
// --all-paths, before anything is written. With --packages, with or without
// --all-paths, it is also held to A3 (collect.WhoReport.CheckRows), so an
// inconsistent detail is an error and never a partial screen. Otherwise it is
// WhoReport's, unchecked by A3, as are `--json`'s and Who's.
func whoReport(r *collect.Result, subject, kind string, opt WhoOptions) (collect.WhoReport, error) {
	rep, err := reportOf(opt)(r, subject, kind)
	if err != nil || !opt.Packages {
		return rep, err
	}
	return rep, rep.CheckRows()
}

// packageRows is `--packages`' section (§6.4, ADR-0007 C4), printed only when
// the flag asked for it: one row per reported package path, in path order,
// each naming its owners in root order, an ownerless package in its place
// rather than omitted or gathered apart. whoScreen prints it after the owners
// block and its overlap note, before Ownership.
//
// It adds no count of its own. The line under the heading restates the
// distinct total printed above, so the rows are not read as a sum of the
// per-owner counts. A row names roots only: it is not a per-package removal
// condition, which is stated once, for the subject, below.
//
// Under --tests=only the rows are the projected packages and their owner sets
// are G_test's (collect.WhoReport), so an owner listed above with a count of
// zero is named in no row. A package subject that is not test-only, and a
// module subject with no test-only package, have no row; in any other mode
// a subject, being reachable, has at least one.
func packageRows(w *bytes.Buffer, rep collect.WhoReport, where string, perPackage bool) {
	if !perPackage {
		return
	}
	heading := "Per-package owners"
	if rep.Projected {
		heading += " on the test-only surface"
	}
	fmt.Fprintf(w, "\n%s\n", heading)
	if len(rep.Rows) == 0 {
		fmt.Fprintln(w, "  none: no package of this subject is on the test-only surface")
		return
	}
	fmt.Fprintf(w, "  %s %s, each listed once\n", plural(len(rep.Rows), "reachable package"), where)
	for _, row := range rep.Rows {
		fmt.Fprintf(w, "  %s\n", row.Package)
		if len(row.Owners) == 0 {
			fmt.Fprintln(w, "    ownerless: no direct root reaches it")
		}
		for _, m := range row.Owners {
			fmt.Fprintf(w, "    %s\n", m)
		}
	}
}
