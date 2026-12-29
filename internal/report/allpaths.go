package report

import (
	"bytes"
	"fmt"
	"io"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// WhoOptions are `who`'s reporting flags (§6.1). Neither selects a subject
// kind, and neither changes the graph.
type WhoOptions struct {
	// Packages is `--packages`: the per-package owner section on the screen
	// (ADR-0007). It changes no document.
	Packages bool
	// AllPaths is `--all-paths`: every path per owner, not only one shortest,
	// on the screen and in the document (§6.4, ADR-0008).
	AllPaths bool
}

// WhoWith renders §6.4 for one subject under opt: Who's screen, with
// --packages' section and --all-paths' path blocks where they are asked for.
//
// With --all-paths the screen differs from Who's only in each owner's path
// block, which lists every path where Who's shows the shortest one, and, in
// the one case severalPaths names, the removal sentence (§6.4). Every owner's
// paths are enumerated before the first line is written (whoReport).
func WhoWith(w io.Writer, p Producer, r *collect.Result, subject, kind string, opt WhoOptions) error {
	return whoScreen(w, p, r, subject, kind, opt)
}

// whoReportAllPathsOf is whoReportOf's --all-paths form.
var whoReportAllPathsOf = (*collect.Result).WhoReportAllPaths

// reportOf is the report whoScreen prints under opt.
func reportOf(opt WhoOptions) func(*collect.Result, string, string) (collect.WhoReport, error) {
	if opt.AllPaths {
		return whoReportAllPathsOf
	}
	return whoReportOf
}

// pathLines prints paths one after another, each in the screen's path form:
// its head, then one line per further package (§6.4).
func pathLines(w *bytes.Buffer, paths [][]model.PackageID) {
	for _, path := range paths {
		for i, p := range path {
			if i == 0 {
				fmt.Fprintf(w, "      %s\n", p)
				continue
			}
			fmt.Fprintf(w, "        -> %s\n", p)
		}
	}
}

// severalPaths is the one removal sentence --all-paths changes (§6.4): a
// complete result with exactly one owner that has more than one listed path,
// counted after paths that print alike are merged, says that every listed
// path must be eliminated. removalCondition reaches it only after the
// incomplete and shared cases, so an incomplete result keeps its qualified
// condition however many paths its owner has, and with one listed path the
// sole-owned sentence is printed. Without the flag no owner has listed paths,
// so it is never reached.
func severalPaths(w *bytes.Buffer, o model.OwnershipResult) {
	solePaths(w, o, "every listed path")
}

// solePaths is §6.4's removal sentence for a complete result with exactly one
// owner, which names the paths that must be eliminated.
func solePaths(w *bytes.Buffer, o model.OwnershipResult, which string) {
	para(w, "  ", fmt.Sprintf("Under the current graph, %s from %s to this %s "+
		"must be eliminated before it becomes unreachable from the selected target.",
		which, o.Owners[0].Root, o.SubjectKind))
}
