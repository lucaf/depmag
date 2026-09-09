package report

import (
	"fmt"
	"io"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// SubjectError reports a subject `impact` cannot answer for, carrying the text
// §6.3 prescribes for it.
//
// It is an error rather than a rendered result because the command could not
// answer what was asked: §6.1 has exit 0 for "analysis completed" and 2 for
// "analysis or configuration error", and DepMag issues no verdicts, so there
// is no third code to put a redirect under. The analysis itself succeeded, and
// the message says so rather than implying the graph could not be built.
type SubjectError struct{ msg string }

func (e *SubjectError) Error() string { return e.msg }

// Impact renders §6.3: the marginal effect of ceasing direct imports of ONE
// direct root.
//
// Like Surface it computes nothing. Every figure is read off the
// model.ImpactResult collection already built and asserted (§3.4's partition
// and §8.1's count identity fire inside Collect, not here).
//
// §6.3's own obligations, and where each is honoured:
//
//   - the entry-edge count - the change the counterfactual makes, named and
//     not only its effect (§2.6);
//   - the retained figure "always shown as its split" (§4.8), with the
//     "through other roots" wording used only where it is true;
//   - §3.5's two module quantities, never collapsed into one;
//   - §3.3's root-survival facts, reported explicitly and not as an error;
//   - the redirect for a reachable subject that is not a direct root.
//
// §7.2's overlap statement is NOT printed here, and its absence is a reading
// of §7.2 rather than an oversight. §7.2's rationale is that summing a column
// across roots "produces a number larger than the distinct target surface";
// this screen shows one root and has no column to sum. The spec's own worked
// examples separate the two cases: §6.2's example output carries the statement
// and §6.3's normative example omits it.
func Impact(w io.Writer, r *collect.Result, subject string) error {
	var im *model.ImpactResult
	for i := range r.Impact() {
		if string(r.Impact()[i].Root) == subject {
			im = &r.Impact()[i]
			break
		}
	}
	if im == nil {
		return notADirectRoot(r, subject)
	}

	fmt.Fprintf(w, "DepMag impact — %s\n\n", im.Root)
	scope(w, r)
	attribution(w, r)

	fmt.Fprintf(w, "\nDirect import edges\n")
	fmt.Fprintf(w, "  %s cut (§2.6)\n", plural(len(im.EntryEdgesRemoved), "first-party -> "+string(im.Root)+" package edge"))
	for i, e := range im.EntryEdgesRemoved {
		if i == 10 {
			fmt.Fprintf(w, "    ... and %d more\n", len(im.EntryEdgesRemoved)-10)
			break
		}
		fmt.Fprintf(w, "    %s -> %s\n", e.From, e.To)
	}

	fmt.Fprintln(w, "\nAfter removing those direct-import edges")
	fmt.Fprintln(w)
	// One label column for the whole block, so the partition reads as a
	// partition rather than as three unrelated figures.
	line := func(label string, n int) { fmt.Fprintf(w, "  %-34s%5d\n", label, n) }
	line("Reachable packages", len(im.ReachablePackages))
	line("Packages lost", len(im.LostPackages))
	line("Retained", len(im.RetainedByRoot)+len(im.RetainedViaLocal))
	// §4.8's display rule, on this screen too, and quantified over the whole
	// TARGET rather than over this one root.
	//
	// §6.3 alone would permit "through other roots" here whenever THIS root's
	// local portion is zero, even on a target where another root retains
	// across an unresolved boundary. That permission is not taken: §4.8's
	// table rule is quantified over every root ("when ANY S_X^local is
	// non-empty"), and letting `surface` and `impact` describe one target in
	// two vocabularies would make the reader's next question - which screen
	// is telling me the truth - a real one. The stricter reading is safe in
	// the direction that matters: §6.3 permits the collapse, it does not
	// require it, so declining it violates nothing.
	//
	// The two lines are always kept split for the same reason, so one screen
	// shape covers both states and the partition is always visible.
	if anyRetainedViaLocal(r) {
		line("  through another direct root", len(im.RetainedByRoot))
		line("  via an unresolved local boundary", len(im.RetainedViaLocal))
	} else {
		line("  through other roots", len(im.RetainedByRoot))
		line("  via unresolved local", len(im.RetainedViaLocal))
	}
	fmt.Fprintln(w)
	// §3.5: both module quantities, never collapsed. "Affected" and "fully
	// removed" are §3.5's own terms; "unique modules" is deliberately not used
	// anywhere, since §3.5 reserves "unique" for ownership cardinality 1.
	line("Affected modules", len(im.AffectedModules()))
	line("Modules fully removed", len(im.FullyRemovedModules()))

	rootSurvival(w, im)
	moduleTable(w, im)
	retainedModules(w, r, im)

	configuration(w, r)
	assertions(w, r)
	findings(w, r)
	return nil
}

// anyRetainedViaLocal reports whether any direct root of this target retains
// surface only across an unresolved local boundary - §4.8's "when any
// S_X^local is non-empty", the same quantifier the surface table's column
// split uses. Read off the stored per-root split, never recomputed.
func anyRetainedViaLocal(r *collect.Result) bool {
	for _, im := range r.Impact() {
		if len(im.RetainedViaLocal) > 0 {
			return true
		}
	}
	return false
}

// rootSurvival is §3.3: after the cut, X may still be reachable through
// another root. "This is a correct and informative result, not an error
// condition. It must be reported explicitly."
//
// The two facts are separate because they can disagree. RootStillReachable is
// a question about `after`; RootOwnersAfter is read off the owner sets, and is
// empty when X survives only across a path no root controls. Collapsing them
// into one line would describe that case as retention "through other roots",
// which §4.8 forbids.
func rootSurvival(w io.Writer, im *model.ImpactResult) {
	fmt.Fprintln(w, "\n  Root module still reachable")
	if !im.RootStillReachable {
		fmt.Fprintln(w, "    no")
		return
	}
	fmt.Fprintln(w, "    yes — cutting these edges does not remove the module from the target")
	fmt.Fprintln(w, "\n  Still reachable through")
	if len(im.RootOwnersAfter) == 0 {
		fmt.Fprintln(w, "    no direct root: it survives only across a path no direct root")
		fmt.Fprintln(w, "    controls (§4.8)")
		return
	}
	for _, m := range im.RootOwnersAfter {
		fmt.Fprintf(w, "    %s\n", m)
	}
}

// moduleTable is §3.5's per-module accounting, §13.1 step 9's output shown as
// it is stored: both quantities side by side, since collapsing them loses
// information.
//
// A module can lose packages and survive, which is exactly what BEFORE, AFTER
// and LOST show on one line; FULLY REMOVED is the separate question §3.5
// insists is not the same one.
func moduleTable(w io.Writer, im *model.ImpactResult) {
	if len(im.Modules) == 0 {
		fmt.Fprintln(w, "\nModules")
		fmt.Fprintln(w, "  none: this root reaches no external module. Checked, and there was nothing.")
		return
	}
	width := len("MODULE")
	for _, m := range im.Modules {
		width = max(width, len(m.Module))
	}
	fmt.Fprintln(w, "\nModules reachable from this root")
	fmt.Fprintf(w, "  %-*s  BEFORE  AFTER  LOST  FULLY REMOVED\n", width, "MODULE")
	for _, m := range im.Modules {
		removed := "no"
		if m.FullyRemoved {
			removed = "yes"
		}
		fmt.Fprintf(w, "  %-*s  %6d  %5d  %4d  %s\n",
			width, m.Module, m.PackagesBefore, m.PackagesAfter, m.PackagesLost, removed)
	}
	fmt.Fprintln(w, "\n  BEFORE and AFTER count this TARGET's reachable external packages of the")
	fmt.Fprintln(w, "  module, not this root's own reach: a module can keep packages that are")
	fmt.Fprintln(w, "  reachable through another root (§3.5).")
}

// retainedModules is §6.3's closing block: for each module this root retains,
// what retains it.
//
// Written on the owner sets rather than on a second reachability computation
// (ADR-0004 rule 2, §4.8): a package retained only across an unresolved local
// boundary must never be labelled "reachable through" a root, and reading plain
// reachability from the other roots' entry edges is exactly the computation
// that produces that false label.
func retainedModules(w io.Writer, r *collect.Result, im *model.ImpactResult) {
	if len(im.RetainedByRoot)+len(im.RetainedViaLocal) == 0 {
		return
	}
	moduleOf := packageModules(r)
	owners := r.Attribution().Owners

	byRoot := map[model.ModuleID]map[model.ModuleID]bool{}
	for _, p := range im.RetainedByRoot {
		m := moduleOf[p]
		if byRoot[m] == nil {
			byRoot[m] = map[model.ModuleID]bool{}
		}
		for _, o := range owners[p] {
			if o != im.Root {
				byRoot[m][o] = true
			}
		}
	}
	viaLocal := map[model.ModuleID]bool{}
	for _, p := range im.RetainedViaLocal {
		viaLocal[moduleOf[p]] = true
	}

	all := map[model.ModuleID]bool{}
	for m := range byRoot {
		all[m] = true
	}
	for m := range viaLocal {
		all[m] = true
	}
	names := make([]model.ModuleID, 0, len(all))
	for m := range all {
		names = append(names, m)
	}
	model.SortIDs(names)

	fmt.Fprintln(w, "\nRetained modules")
	for _, m := range names {
		fmt.Fprintf(w, "  %s\n", m)
		if os := sortedIDs(byRoot[m]); len(os) > 0 {
			fmt.Fprintln(w, "    also reachable through:")
			for _, o := range os {
				fmt.Fprintf(w, "      %s\n", o)
			}
		}
		if viaLocal[m] {
			fmt.Fprintln(w, "    also reachable across an unresolved local boundary, which no")
			fmt.Fprintln(w, "    direct root controls (§4.8)")
		}
	}
}

func sortedIDs(set map[model.ModuleID]bool) []model.ModuleID {
	out := make([]model.ModuleID, 0, len(set))
	for m := range set {
		out = append(out, m)
	}
	model.SortIDs(out)
	return out
}

// packageModules maps every collected package to its module. A view over
// Result.Packages, built on demand and stored nowhere (§8.1).
func packageModules(r *collect.Result) map[model.PackageID]model.ModuleID {
	out := make(map[model.PackageID]model.ModuleID, len(r.Packages))
	for _, p := range r.Packages {
		if p.Module != "" {
			out[p.ID] = p.Module
		}
	}
	return out
}

// notADirectRoot produces §6.3's redirect, or says the subject is not
// reachable at all.
//
// "Overloading indirect subjects into `impact` would conflate two different
// questions", so a reachable non-root subject is redirected to `who` rather
// than answered here. The two cases are distinguished by measurement, not by
// path shape: reachability is read off the owner sets and the ownerless list,
// which together are exactly the external packages of Reachable(T, G) - the
// same set TargetIdentity.DistinctExternalPackages counts.
func notADirectRoot(r *collect.Result, subject string) error {
	moduleOf := packageModules(r)
	a := r.Attribution()

	reachablePkg := map[model.PackageID]bool{}
	for p := range a.Owners {
		reachablePkg[p] = true
	}
	for _, p := range a.OwnerlessPackages {
		reachablePkg[p] = true
	}
	reachableMod := map[model.ModuleID]bool{}
	for p := range reachablePkg {
		reachableMod[moduleOf[p]] = true
	}

	target := ""
	if len(r.Target) > 0 {
		target = r.Target[0]
	}
	switch {
	case reachableMod[model.ModuleID(subject)]:
		return &SubjectError{fmt.Sprintf(
			"%s is reachable but is not a direct root for %s.\n\nUse:\n  depmag who %s %s",
			subject, target, target, subject)}
	case reachablePkg[model.PackageID(subject)]:
		return &SubjectError{fmt.Sprintf(
			"%s is a reachable package, not a direct root, and impact accepts direct roots only.\n\n"+
				"Use:\n  depmag who %s %s",
			subject, target, subject)}
	default:
		return &SubjectError{fmt.Sprintf(
			"%s is not reachable from %s, so it is neither a direct root nor a subject "+
				"this target has any surface for.\nThe analysis itself completed; the target "+
				"reaches %d external package(s) in %d module(s).",
			subject, target,
			r.TargetIdentity().DistinctExternalPackages, r.TargetIdentity().DistinctExternalModules)}
	}
}
