package report

import (
	"bytes"
	"fmt"
	"io"
	"sort"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// Surface renders §6.2: the direct roots of a target ranked by marginal
// package surface.
//
// It computes nothing but §5.2's grouping (splitModules), a presentation of a
// count already computed. Every other figure on the screen is read off values
// collection already produced - Reported() (§10.2, §10.3), DirectRoots(),
// Counts, Context, Modules, Target - which is §8.3's
// reporting boundary: analysis never depends on reporting, and the result
// types are the interface between them.
//
// The rules this screen has to satisfy, and where each is honoured:
//
//   - §7.6 - target and effective build context, scope() below;
//   - §6.2 - header counts, attribution state, table, legend, ordering;
//   - §4.4 - the unclassified `local` bucket on the same screen as the counts
//     it is excluded from, saying so;
//   - §4.8 - the SHARED/RETAINED relabelling when any reported S_X^local is
//     non-empty, the incomplete-attribution block, the origins of the paths no
//     direct root controls (origins.go), and the §3.4 identity guard;
//   - §7.1 - LOST never without REACH and the retained side on the same row;
//   - §7.2 - the overlap statement, UNCONDITIONALLY (see table below);
//   - §7.3 - no score, grade, risk rating or efficiency percentage;
//   - §5.1 - stdlib in no third-party metric, optional count line only;
//   - §7.7 - recorded configuration findings;
//   - §5.2 - `golang.org/x/*` grouped under the external-module and
//     direct-root counts, see below.
//
// The error is §5.2's balance assertion (splitModules) or the write's (§6.1,
// writeResult); every other figure was asserted inside Collect.
func Surface(out io.Writer, p Producer, r *collect.Result) error {
	rep := r.Reported()
	// Computed before anything is written, so a split that does not balance
	// prints no half screen.
	split, err := splitModules("surface external modules", len(rep.ExternalModules), rep.ExternalModules)
	if err != nil {
		return err
	}
	roots := make([]model.ModuleID, 0, len(r.DirectRoots()))
	for _, d := range r.DirectRoots() {
		roots = append(roots, d.Module)
	}
	rootSplit, err := splitModules("surface direct roots", len(r.DirectRoots()), roots)
	if err != nil {
		return err
	}

	w := new(bytes.Buffer)
	fmt.Fprintf(w, "DepMag surface\n%s\n", p.line())
	fmt.Fprintln(w)
	scope(w, r)

	if rep.Projected {
		projectionNote(w, "AFF and FULL, and the "+groupPattern+" split under external modules, "+
			"are read off those packages alone.", surfaceUnprojected(r))
	}
	// Reported figures, from Reported(): aggregated by package path (§10.3)
	// and, under --tests=only, projected onto the test-only surface (§10.2).
	// TargetIdentity's own counts are over distinct analysis nodes; they are
	// the identity's inputs, not what this screen reports. The direct-root
	// count is not projected: §10.2 lists every root of F0(G_test).
	fmt.Fprintln(w, "\nDistinct third-party surface")
	fmt.Fprintf(w, "  external packages: %5d\n", len(rep.ExternalPackages))
	fmt.Fprintf(w, "  external modules:  %5d\n", len(rep.ExternalModules))
	// §5.2: grouped for interpretation, not filtered. The count above is
	// unchanged, the two lines under it sum to it (asserted in splitModules),
	// and each split is over the set that produced the count it sits under:
	// here the projected external modules, below the unprojected direct roots.
	// Under --tests=only the two therefore have different denominators on one
	// screen (on testdata/xgroup, 1 = 1 + 0 and 3 = 2 + 1), and the projection
	// note says which set each split is over (surface.go's projectionNote
	// call, surfaceUnprojected).
	//
	// The group is printed at zero too, by the owner's ruling for step 15, on
	// the ground §8 gives for `[]` - principle 22's "checked, and there was
	// nothing", where an absent line is indistinguishable from a grouping this
	// version does not do. By analogy only: §8's rule governs six JSON lists
	// and not this line (see localBucket). Reversible if the §14 corpus shows
	// the zero line is noise.
	//
	// These two counts are split, and no other on this screen; the full sweep
	// of printed counts and each verdict is in MILESTONE-0010. The table's AFF
	// and FULL are per-root cells,
	// not standalone counts, and splitting them would double two columns; the
	// same two figures are split on each root's `impact` screen, where they
	// stand alone. (§7.2's no-summing rule names REACH, SHARED and AFF, not
	// FULL, and it is not the ground here.) The package count is not a module
	// count, and §5.2 groups modules.
	fmt.Fprintf(w, "    %s:  %5d\n", groupPattern, split.group)
	fmt.Fprintf(w, "    %s:  %5d\n", otherExternal, split.other)
	fmt.Fprintf(w, "  direct roots:      %5d\n", len(r.DirectRoots()))
	fmt.Fprintf(w, "    %s:  %5d\n", groupPattern, rootSplit.group)
	fmt.Fprintf(w, "    %s:  %5d\n", otherExternal, rootSplit.other)
	// §5.1 permits exactly this and nothing more: "An optional summary line
	// may report the count". It is placed under the surface block with the
	// disclaimer attached, so it cannot be mistaken for one of the three
	// figures above it.
	//
	// The label says "loaded", not "reachable", because that is what the
	// number counts: Counts.StandardPackages is the number of distinct
	// package paths (§10.3) among EVERY record the load returned, not among
	// Reachable(T, G).
	//
	// Not projected under --tests=only, and the projection statement says so:
	// it is a collection-level count, not one of §10.2's reported sets. No
	// specification text classifies it; leaving it unprojected rests on the
	// owner's ruling, below the specification (DEFECTS.md D6).
	//
	// §5.1's own illustrative line reads "stdlib packages
	// reachable", and following it verbatim would put a reachability claim on
	// a collection-wide count. Measured at this commit on
	// internal/collect/testdata/testseeds/app, target ./a, --tests=include:
	// this line prints 121 while the standard packages of Reachable(T, G_test)
	// number 70, the other 51 being reachable only from `a.test`, a graph node
	// that is not a seed (ADR-0004 rule 4). On testdata/reentry ./cmd/direct
	// and testdata/matchednotreachable ./cmd/app under exclude it prints 28
	// against 0: the implicit runtime closure `go list -deps` attaches to any
	// `main`, which no import edge from the seeds reaches.
	//
	// Counting the other quantity instead would need the stdlib projection of
	// Reachable(T, G), which collect.Result does not store - only its EXTERNAL
	// projection is kept - so it is an analysis-side change, not a reporting
	// one. §8.3 puts that outside this file, and §5.1 asks for a count, not
	// for this particular count.
	fmt.Fprintf(w, "\n  stdlib packages loaded: %d   (not third-party surface)\n", r.Counts.StandardPackages)

	attribution(w, rep, localBasisOf(r))
	localBucket(w, r)
	identityStatement(w, rep)
	table(w, rep)
	configuration(w, r)
	assertions(w, r)
	findings(w, r)
	return writeResult(out, w.Bytes())
}

// attribution is §4.8's ownership-attribution state.
//
// When it is incomplete the report says so, names the origins of the paths
// to the ownerless packages, says how much surface has no root-level owner,
// and still ranks the roots it could attribute.
// §4.8's Rules: "when it is false, `surface` still runs,
// still ranks the roots it can attribute,
// and states on the same screen how much surface it could not".
// Incomplete attribution is a reportable state, not an error.
//
// Its words are chosen by the origins of the paths to EVERY ownerless package
// of the target, before the projection of --tests=only, and it names those of
// the reported ones (§4.8). So under --tests=only a heading can stand over
// "none on the test-only surface". `impact` prints the same block, by the same
// rule, and not by what the root it is asked about retains.
func attribution(w *bytes.Buffer, rep collect.Reported, basis func(model.ModuleID) string) {
	// Completeness is the reporting view's: ownership_complete evaluated per
	// package path (§4.8 on owners(p), with owners by path, R1), which is the
	// quantity the ownerless count and origins below are read from.
	fmt.Fprintln(w, "\nOwnership attribution")
	if rep.Complete {
		fmt.Fprintln(w, "  complete")
		return
	}
	fmt.Fprintln(w, "  INCOMPLETE")
	concerned := rep.AnalysedOwnerlessOrigins
	onlyLocal := blameLocal(concerned)
	// Under --tests=only the ownerless packages and the origins of the paths
	// to them are a reported set and are projected (§10.2), while completeness
	// is §4.8's yes/no over reachable external packages and is not, so the
	// block names the two bases.
	if rep.Projected {
		what := "origins"
		if onlyLocal {
			what = "boundaries"
		}
		para(w, "  ", "Completeness is stated for everything this target reaches with its "+
			"tests. The "+what+" and the count below are for the test-only surface.")
	}

	list := func(heading string, origins []model.Origin, name func(model.Origin) string) {
		fmt.Fprintf(w, "\n%s\n", heading)
		originLines(w, "  ", origins, name)
		if rep.Projected && len(origins) == 0 {
			fmt.Fprintln(w, "  none on the test-only surface")
		}
	}
	var local, other []model.Origin
	for _, o := range rep.OwnerlessOrigins {
		if o.Kind == model.OriginLocal {
			local = append(local, o)
		} else {
			other = append(other, o)
		}
	}
	if onlyLocal || hasLocalOrigin(concerned) {
		list("Unresolved local boundaries", local, func(o model.Origin) string {
			return o.Path + basis(model.ModuleID(o.Path))
		})
	}
	if !onlyLocal {
		list("Non-local origins of paths no direct root controls", other, originName)
	}

	fmt.Fprintln(w, "\nOwnerless external packages")
	if onlyLocal {
		fmt.Fprintf(w, "  %d  (every path to them leaves first-party code your target reaches\n",
			len(rep.OwnerlessPackages))
		fmt.Fprintln(w, "      on its own, through a local module, so no direct root owns them)")
	} else {
		fmt.Fprintf(w, "  %d  (no direct root controls any path to them)\n", len(rep.OwnerlessPackages))
		if !hasLocalOrigin(concerned) {
			return // no classification can settle any of these paths (§4.8)
		}
	}
	fmt.Fprintln(w, "\nResolve ownership in .depmag.json before relying on root-level rankings.")
	if !onlyLocal {
		fmt.Fprintln(w, "Paths from the other origins may still have no direct root.")
	}
}

// localBucket is §4.4: `local` exists to be seen, and is rendered on the same
// screen as the counts it is excluded from, saying so.
//
// "A count that excludes an unclassified bucket must say so beside the count."
// The bucket is printed directly under the counts for that reason, and the
// "(not counted above)" clause is what discharges the rule - not the mere
// presence of the list.
//
// Called from BOTH screens. §4.4's sentence carries no command condition, and
// `impact` shows four counts that exclude the bucket - Reachable packages,
// Packages lost, Affected modules, Modules fully removed. Measured on
// internal/collect/testdata/localboundary/app, `impact ./cmd/app
// corp.example/e`: before this call the screen said "via an unresolved local
// boundary 1" and never named example.com/lb/tools, so a reader on that screen
// could not learn what to classify; `surface` on the same target named it.
// Same on testdata/mixedreading/app. §6.3's own incomplete-attribution example
// names a module too, in its attribution block and for the ownerless packages,
// which are not the ones a root retains.
//
// This is NOT a claim about WHICH boundary retains a given package. Where every
// origin is a `local` module the summaries do not say it (§4.8): the document's
// retained_origins and `who` do. The bucket is the unclassified-local list,
// which is read straight off r.Modules.
//
// Nothing is printed when the bucket is empty. §8's "empty is stated, not
// implied" governs six named JSON lists and no others, and §4.4's own
// requirement is conditional on a bucket existing to exclude: with no
// unclassified module there is no count excluding one.
func localBucket(w *bytes.Buffer, r *collect.Result) {
	var locals []model.Module
	for _, m := range r.Modules {
		if m.Ownership == model.Local {
			locals = append(locals, m)
		}
	}
	if len(locals) == 0 {
		return
	}
	// Not split (§5.2), by the owner's step-15 ruling: §5.2's modules "are
	// external modules", and a `local` module is not external (§2.3) - which
	// is why this line stands outside the counts. A golang.org/x module can
	// land here through a `replace` to a directory, so this is a decision.
	fmt.Fprintf(w, "\nUnclassified local modules: %d     (not counted above)\n", len(locals))
	width := 0
	for _, m := range locals {
		width = max(width, len(m.ID))
	}
	for _, m := range locals {
		fmt.Fprintf(w, "  %-*s  %s\n", width, m.ID, basisOf(&m))
	}
	fmt.Fprintln(w, "\n  Classify these in .depmag.json to include or exclude them.")
}

// localBasisOf is localBasis over r's modules.
func localBasisOf(r *collect.Result) func(model.ModuleID) string {
	return func(id model.ModuleID) string { return localBasis(r, id) }
}

// localBasis annotates one unresolved boundary with why it is `local`, looking
// the module up among the classified modules. An empty annotation rather than
// a guess when the module is not found: this list and r.Modules come from the
// same collection, so a miss would be a fact about the code, not about the
// graph, and inventing a basis would hide it.
func localBasis(r *collect.Result, id model.ModuleID) string {
	for i := range r.Modules {
		if r.Modules[i].ID == id {
			return "  " + basisOf(&r.Modules[i])
		}
	}
	return ""
}

// basisOf renders §4.4's bracketed provenance for an unclassified module.
//
// A replacement outside the analysis root carries no path at all (§9.4): the
// fact is recorded, the directory is not, because it would identify this
// machine and nothing else.
func basisOf(m *model.Module) string {
	switch m.DecidedBy {
	case model.ByWorkspaceMember:
		return "[go.work]"
	case model.ByReplaceLocal:
		if m.Replace != nil && m.Replace.RelDir != "" {
			return "[replace -> ./" + m.Replace.RelDir + "]"
		}
		return "[replace -> a directory outside the analysis root]"
	default:
		return "[unclassified]"
	}
}

// identityStatement reports §3.4's target-level identity and ADR-0004 rule 3's
// guard on it.
//
// §4.8's Rules require the report to state WHICH clause refused when the
// identity is not asserted, so the two clauses are reported separately and by
// name. When the guard admits it, the identity was asserted at runtime and
// holds - collect fails rather than returning a result where it does not - and
// nothing is printed: the screen mentions the check only when it did not run.
//
// This is an identity, not a score (§7.3): it is not ranked on, no root is
// ordered by it, and it carries no judgement about whether any number is good.
//
// The second clause blames a local boundary only where every origin of every
// root's reported S_X^local is one (§4.8), as the table below it does.
func identityStatement(w *bytes.Buffer, rep collect.Reported) {
	id := rep.Identity
	if id.Checked {
		return
	}
	fmt.Fprintln(w, "\nTotals cross-check not run, because:")
	if id.AttributionIncomplete {
		fmt.Fprintln(w, "  ownership attribution is incomplete")
	}
	if len(id.RootsRetainingViaLocal) > 0 {
		if blameLocal(retentionOrigins(rep)) {
			fmt.Fprintln(w, "  these roots have surface that survives only across an unresolved local boundary:")
		} else {
			fmt.Fprintln(w, "  these roots have surface that survives only on paths no direct root controls:")
		}
		for _, m := range id.RootsRetainingViaLocal {
			fmt.Fprintf(w, "    %s\n", m)
		}
	}
}

// reachGloss is what ADR-0004 rule 1 makes REACH mean.
//
// `R_X` is frontier-stopping: the walk begins at the heads of X's entry edges
// and stops on re-entry to `F0`, the *target's own* first-party closure
// (§2.4). Surface reached by going back out through that closure is attributed
// to the root that actually crosses the frontier there and not to X.
//
// It stops at `F0` and nowhere else. spec/depmag_spec.md:466-470: packages
// outside `F0` "are expanded normally whatever their class, first-party ones
// included; a first-party package outside `F0` is not part of the region the
// target controls (§2.4) and stopping at it would leave genuinely attributable
// surface with no owner." So a first-party package outside `F0` is walked
// through, and the external packages beyond it are in `R_X`.
//
// ADR-0004 (Accepted) reserved the wording for §13.1 step 10 - "the `REACH`
// column's gloss, wherever it is written, must say what rule 1 makes it mean …
// writing its wording before step 10 would be guessing" - and requires it
// "wherever the column is documented".
//
// The wording is deliberately NOT ADR-0004's Negative-consequences phrasing,
// "external packages this root reaches without going back through your own
// code". Read strictly that sentence describes the ADR's REJECTED Alternative
// C - "`R_X`'s walk halts at every first-party package, not only at those in
// `F0` … the walk never enters your own code" - and is false of the numbers
// this build prints. Measured at 28b14e5 by running `depmag surface` inside
// internal/collect/testdata/reentry, whose only first-party non-main package
// is example.com/re/f:
//
//	./cmd/direct    corp.example/x  REACH 1
//	    F0 = {cmd/direct, re/f}: cmd/direct imports f, so x -> f re-enters
//	    F0 and the walk stops. Plain reachability would say 3.
//	./cmd/reentry   corp.example/x  REACH 3
//	    F0 = {cmd/reentry}: f is first-party but OUTSIDE F0, so the walk
//	    goes x -> f -> y -> z. Alternative C would say 1.
//
// One sentence has to be true of both rows, and of a third shape: an
// unresolved `local` module the target reaches is not first-party, so it is
// not in F0 and the walk goes through it. Measured on a scratch copy of
// testdata/mixedreading in which corp.example/a imports only the local module
// example.com/mr/tools: REACH(a) = 2, a and the corp.example/p beyond tools.
//
// So the gloss says "first-party code your target reaches on its own", the
// plain-words reading of F0. "Your own code" is Alternative C and false on the
// second row; "the code your target reaches on its own" would take in `tools`
// and is false on the third shape. TestReachGlossSaysWhatRuleOneMakesItMean
// asserts the two reentry rows.
//
// §6.2's illustrative legend in spec/depmag_spec.md has read "external
// packages this root reaches without re-entering the first-party closure
// (§3.4)" since 0a961a4, which is rule 1 in the specification's own term. The
// screen says the same thing in plain words: "closure" is precise for an
// implementer and jargon for a user.
//
// Held as rendered lines rather than as one string because it has to fit two
// different indents - a legend column on `surface` and a block on `impact` -
// and a sentence reflowed by hand in two places is two sentences to keep in
// step (§16 principle 24). Tests read it back over whitespace-normalized
// output, so the line breaks are presentation and not part of the claim.
var reachGloss = []string{
	"external packages this root reaches, on routes that never pass",
	"back into first-party code your target reaches on its own",
}

// reachLegend prints reachGloss with a first-line prefix and a continuation
// indent.
func reachLegend(w *bytes.Buffer, first, cont string) {
	for i, l := range reachGloss {
		if i == 0 {
			fmt.Fprintln(w, first+l)
			continue
		}
		fmt.Fprintln(w, cont+l)
	}
}

// row is one rendered table line. It exists so the ordering (§6.2) is written
// on the quantities the table shows, not on the model type.
type row struct {
	root                          model.ModuleID
	reach, lost, byRoot, viaLocal int
	affected, fullyRemoved        int
	origins                       []model.Origin
}

// table renders §6.2's ranking, its legend, and §7.2's overlap statement.
//
// Two column shapes, and §4.8's display rules decide which, on the reported
// sets:
//
//   - every S_X^local empty - the common case, and possible while attribution
//     is incomplete - one SHARED column, and the "through other roots" label is
//     accurate;
//   - any S_X^local non-empty - SHARED is relabelled and the packages of
//     S_X^local are reported separately, in their own column. The "through
//     other roots" wording is then never used anywhere on the screen, because
//     over them it would be false.
//
// That column is VIA-LOCAL where every origin of the paths to those packages is
// a `local` module, for every root, and otherwise NO-ROOT. With NO-ROOT, each
// root that has such packages is listed after the table with its own origins.
//
// §7.1 is satisfied in both shapes: LOST never appears without REACH and
// without the whole retained side of the partition on the same row. In the
// split shape the retained side is two columns rather than one, which is what
// §4.8 asks for, and the legend states the identity in the form the columns
// actually take.
//
// §7.2's statement is UNCONDITIONAL. Its sentence is "Every table that shows
// them states this", with no row-count condition, and the reason survives a
// one-row table: the reader cannot tell from a single row whether a second
// analysis of the same target would add one. The per-rule caveat in
// assertions() is gated on more than one row, and that gate is NOT copied
// here: it belongs to §4.6, a different section over different quantities
// (per-rule EXCLUDED counts), whose rule it is by the owner's decision of
// 2026-12-19 on DEFECTS.md D14.
//
// §6.3's normative example carries no such statement, which is why impact.go
// does not print one: §7.2 is quantified over tables that show REACH or
// SHARED, and `impact` shows one root's figures as a list rather than a table
// of rows that could be summed down a column. §6.2's example output carries
// the statement and §6.3's omits it, and this reporter follows both.
func table(w *bytes.Buffer, rep collect.Reported) {
	// The reported rows (§10.3, §10.2), not the analysed ones: aggregated by
	// package path and, under --tests=only, projected. One row per direct
	// root either way - §10.2 lists a root whose projected surface is empty.
	impacts := rep.Impact
	projected := rep.Projected
	if len(impacts) == 0 {
		emptyTable(w, rep)
		return
	}
	outside := "VIA-LOCAL" // the column of S_X^local
	onlyLocal := blameLocal(retentionOrigins(rep))
	if !onlyLocal {
		outside = "NO-ROOT"
	}

	split := false
	rows := make([]row, 0, len(impacts))
	for _, im := range impacts {
		if len(im.RetainedViaLocal) > 0 {
			split = true
		}
		rows = append(rows, row{
			root:         im.Root,
			reach:        len(im.ReachablePackages),
			lost:         len(im.LostPackages),
			byRoot:       len(im.RetainedByRoot),
			viaLocal:     len(im.RetainedViaLocal),
			origins:      im.RetainedOrigins,
			affected:     len(im.AffectedModules()),
			fullyRemoved: len(im.FullyRemovedModules()),
		})
	}

	// §6.2's default ordering: LOST descending, FULL descending, root path
	// ascending. sort.SliceStable so the third key is not relied on to break
	// a tie the first two already left ordered.
	//
	// Under --tests=only one key comes first. §10.2: "A root whose projected
	// surface is empty is still listed, sorted last, with zeroes". The three
	// keys alone would not put it last: an empty row ties with a non-empty
	// row whose LOST and FULL are both zero, and the root path then decides.
	// Outside --tests=only no row is empty - R_X always holds the head of an
	// entry edge - so the key is applied there to nothing.
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if projected && (a.reach == 0) != (b.reach == 0) {
			return b.reach == 0
		}
		if a.lost != b.lost {
			return a.lost > b.lost
		}
		if a.fullyRemoved != b.fullyRemoved {
			return a.fullyRemoved > b.fullyRemoved
		}
		return a.root < b.root
	})

	width := len("DIRECT ROOT")
	for _, x := range rows {
		width = max(width, len(x.root))
	}

	fmt.Fprintln(w)
	if split {
		fmt.Fprintf(w, "%-*s   REACH   LOST  RETAINED  %9s   AFF  FULL\n", width, "DIRECT ROOT", outside)
		for _, x := range rows {
			fmt.Fprintf(w, "%-*s  %6d %6d  %8d  %9d  %4d  %4d\n",
				width, x.root, x.reach, x.lost, x.byRoot, x.viaLocal, x.affected, x.fullyRemoved)
		}
	} else {
		fmt.Fprintf(w, "%-*s   REACH   LOST  SHARED   AFF  FULL\n", width, "DIRECT ROOT")
		for _, x := range rows {
			fmt.Fprintf(w, "%-*s  %6d %6d  %6d  %4d  %4d\n",
				width, x.root, x.reach, x.lost, x.byRoot+x.viaLocal, x.affected, x.fullyRemoved)
		}
	}

	fmt.Fprintln(w)
	reachLegend(w, "  REACH      ", "             ")
	fmt.Fprintln(w, "  LOST       packages lost if this target's direct-import edges to the root are cut")
	if split {
		fmt.Fprintln(w, "  RETAINED   packages that remain reachable through another direct root")
		if onlyLocal {
			fmt.Fprintln(w, "  VIA-LOCAL  packages that remain reachable only across an unresolved local")
			fmt.Fprintln(w, "             boundary, which no direct root controls")
		} else {
			fmt.Fprintln(w, "  NO-ROOT    packages that remain reachable through no direct root")
		}
	} else {
		fmt.Fprintln(w, "  SHARED     packages that remain reachable through other roots")
	}
	fmt.Fprintln(w, "  AFF        modules losing at least one package")
	fmt.Fprintln(w, "  FULL       modules losing every reachable package")
	if projected {
		// §10.2: "this dependency adds no test-only surface is a result, not
		// an absence of one".
		fmt.Fprintln(w, "\n  A row of zeroes is a direct root that adds no test-only surface.")
	}
	fmt.Fprintln(w)
	if split {
		fmt.Fprintf(w, "  Every row satisfies REACH = LOST + RETAINED + %s.\n", outside)
	} else {
		fmt.Fprintln(w, "  Every row satisfies REACH = LOST + SHARED.")
	}
	// §7.2, unconditional. Named columns rather than "the columns" so the
	// sentence is checkable against the header actually printed. AFF is
	// named too: it counts modules, and one module can lose packages under
	// several roots, so it counts toward each of their AFF (DEFECTS.md D23).
	// FULL is not named.
	//
	// The disjointness half is stated per table shape, because §7.2's own
	// sentence - "Only LOST sets are pairwise disjoint" - is written for the
	// REACH/LOST/SHARED table and is FALSE on the split one. In the split
	// shape S_X^local is pairwise disjoint too, by construction:
	// internal/reach/owners.go builds owners(p) from the R_X sets alone, so
	// p ∈ R_X implies X ∈ owners(p); it puts p in viaLocal exactly when no
	// module other than X owns p, so p ∈ S_X^local implies owners(p) = {X},
	// hence p ∉ R_Y and p ∉ S_Y^local for every Y ≠ X. Printing "only LOST"
	// beside a VIA-LOCAL column asserts the negation of that.
	//
	// The VIA-LOCAL half of the sentence rests on that proof. It is not
	// confirmed by measurement, and the earlier claim here that it was is
	// withdrawn. TestDisjointnessClaimMatchesTheSets walks both families over
	// the fixture matrix. Scoped to the 6 multi-root `surface` screens that
	// loop walks, they carry 17 LOST packages between them and ONE VIA-LOCAL
	// package (mixedreading/app ./cmd/app, corp.example/p under root
	// corp.example/a), measured at 28b14e5 and unchanged at c98835d.
	//
	// Correction: this comment previously gave that ONE as a whole-matrix
	// total. It is not one. Re-measured at c98835d over all 29 `surface`
	// screens and their 20 direct roots, the matrix holds TWO VIA-LOCAL
	// packages, in two fixtures: corp.example/e on single-root
	// localboundary/app ./cmd/app, and corp.example/p above. Single-root
	// localboundary is excluded by the multi-root scoping and included by a
	// whole-matrix count, and that is the whole of the difference.
	//
	// Neither count touches the conclusion: no target has two roots EACH with
	// a non-empty S_X^local, so that loop never compares two non-empty sets
	// and cannot fail on the shipped fixtures. It is a live guard against a
	// future fixture that would violate the claim, and it is thin today.
	//
	// The LOST half is measured: 17 packages across 6 multi-root screens.
	if split {
		fmt.Fprintln(w, "  Rows overlap across roots; do not sum REACH, RETAINED or AFF down the columns.")
		fmt.Fprintf(w, "  LOST and %s sets are each pairwise disjoint.\n", outside)
	} else {
		fmt.Fprintln(w, "  Rows overlap across roots; do not sum REACH, SHARED or AFF down the columns.")
		fmt.Fprintln(w, "  Only LOST sets are pairwise disjoint.")
	}
	if onlyLocal {
		return
	}
	fmt.Fprintln(w, "\n  Origins of the paths that keep each root's NO-ROOT packages reachable")
	for _, x := range rows {
		if len(x.origins) == 0 {
			continue
		}
		fmt.Fprintf(w, "    %s\n", x.root)
		originLines(w, "      ", x.origins, originName)
	}
}

// emptyTable states an empty ranking rather than leaving a blank where a table
// would be - principle 22's "checked, and there was nothing".
//
// Two different situations produce no rows, and they are not the same finding:
// a target with no external surface at all has nothing to rank, while a target
// none of whose paths to external code a direct root controls has surface that
// no root owns (§4.8). Printing one message for both would report the second as
// the first. The second's words follow the attribution block's, which stands
// above it on the same screen.
func emptyTable(w *bytes.Buffer, rep collect.Reported) {
	// The reported figures (§10.2), as on the rest of the screen: under
	// --tests=only a target with external surface can have no test-only
	// surface at all, and the wording follows the projected figure.
	fmt.Fprintln(w, "\nDirect roots")
	if len(rep.ExternalPackages) == 0 {
		if rep.Projected {
			fmt.Fprintln(w, "  none. This target reaches no test-only external package, so there is no")
			fmt.Fprintln(w, "  test-only surface to rank. Checked, and there was nothing.")
			return
		}
		fmt.Fprintln(w, "  none. This target reaches no external package at all, so there is")
		fmt.Fprintln(w, "  no third-party surface to rank. Checked, and there was nothing.")
		return
	}
	what := "External surface"
	if rep.Projected {
		what = "Test-only external surface"
	}
	fmt.Fprintf(w, "  none. %s is reachable, but no direct root owns any of it:\n", what)
	if !blameLocal(rep.AnalysedOwnerlessOrigins) {
		fmt.Fprintln(w, "  no direct root controls any path to it. The origins of those paths are")
		fmt.Fprintln(w, "  named above.")
		return
	}
	fmt.Fprintln(w, "  every path to it leaves first-party code your target reaches on its own,")
	fmt.Fprintln(w, "  through a local module. The boundaries are named above.")
}
