package report

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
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
// Like Surface it computes nothing but §5.2's grouping. Every figure is read off the
// model.ImpactResult collection already built and asserted (§3.4's partition
// and §8.1's count identity fire inside Collect, not here).
//
// §6.3's own obligations, and where each is honoured:
//
//   - the entry-edge count - the change the counterfactual makes, named and
//     not only its effect (§2.6);
//   - the retained figure "always shown as its split" (§4.8), with the
//     "through other roots" wording used only where it is true, and this
//     root's origins where some origin is not a `local` module;
//   - §3.5's two module quantities, never collapsed into one;
//   - §3.3's root-survival facts, reported explicitly and not as an error;
//   - the redirect for a reachable subject that is not a direct root;
//   - §4.4's unclassified `local` bucket, beside the four counts on this
//     screen that exclude it - the sentence is unconditional and names no
//     command;
//   - ADR-0004 rule 1's gloss on REACH, which the ADR requires wherever the
//     quantity is documented;
//   - §5.2's `golang.org/x/*` grouping under both module counts, whose
//     balance assertion can fail for a direct-root subject, as the write can
//     (§6.1).
//
// §7.2's overlap statement is NOT printed here, and its absence is a reading
// of §7.2 rather than an oversight. §7.2's rationale is that summing a column
// across roots "produces a number larger than the distinct target surface";
// this screen shows one root and has no column to sum. The spec's own worked
// examples separate the two cases: §6.2's example output carries the statement
// and §6.3's normative example omits it.
func Impact(out io.Writer, p Producer, r *collect.Result, subject string) error {
	// The reported result (§10.3, §10.2): aggregated by package path and,
	// under --tests=only, projected. See internal/collect's Reported for
	// which of its fields are projected and which are carried as analysed.
	rep := r.Reported()
	var im *model.ImpactResult
	for i := range rep.Impact {
		if string(rep.Impact[i].Root) == subject {
			im = &rep.Impact[i]
			break
		}
	}
	if im == nil {
		return notADirectRoot(r, subject)
	}
	// §5.2's grouping of the two module counts, asserted to balance before
	// anything is written (splitModules). Read off im, the reported and under
	// --tests=only projected result, which is what the two counts print.
	affected, fully := im.AffectedModules(), im.FullyRemovedModules()
	affectedSplit, err := splitModules("impact affected modules", len(affected), affected)
	if err != nil {
		return err
	}
	fullySplit, err := splitModules("impact modules fully removed", len(fully), fully)
	if err != nil {
		return err
	}

	w := new(bytes.Buffer)
	fmt.Fprintf(w, "DepMag impact — %s\n%s\n\n", im.Root, p.line())
	scope(w, r)
	if rep.Projected {
		projectionNote(w, "Affected and fully removed modules, and the "+groupPattern+
			" splits under them, are read off those packages alone.",
			impactUnprojected(r))
	}
	attribution(w, rep, localBasisOf(r))

	fmt.Fprintf(w, "\nDirect import edges\n")
	fmt.Fprintf(w, "  %s cut\n", plural(len(im.EntryEdgesRemoved), "first-party -> "+string(im.Root)+" package edge"))
	// The left column is the importing package, a member of the first-party
	// code the target reaches on its own: the answer to "which of my packages
	// import this root", which `who` sends a direct-root subject here for.
	fmt.Fprintf(w, "    IMPORTING PACKAGE -> PACKAGE OF %s\n", im.Root)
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
	retainedSplit(w, rep, im, line)
	fmt.Fprintln(w)
	// §3.5: both module quantities, never collapsed. "Affected" and "fully
	// removed" are §3.5's own terms; "unique modules" is deliberately not used
	// anywhere, since §3.5 reserves "unique" for ownership cardinality 1.
	//
	// §5.2: each is grouped for interpretation under it, never filtered, the
	// group printed at zero too; see Surface for both rulings. The per-module
	// table below is not split: its rows are single modules, already named.
	line("Affected modules", len(affected))
	line("  "+groupPattern, affectedSplit.group)
	line("  "+otherExternal, affectedSplit.other)
	line("Modules fully removed", len(fully))
	line("  "+groupPattern, fullySplit.group)
	line("  "+otherExternal, fullySplit.other)

	// ADR-0004 rule 1's gloss, which the ADR requires "wherever the column is
	// documented". "Reachable packages" is R_X - §6.3's own spelling for the
	// figure - and R_X stops on re-entry to F0, so the bare label makes a
	// plain-reachability claim the number does not answer. See reachGloss in
	// surface.go for the measurement on testdata/reentry.
	fmt.Fprintln(w, "\n  Reachable packages is this root's REACH:")
	reachLegend(w, "    ", "    ")

	// §4.4, on this screen too: the four counts above exclude the unclassified
	// `local` bucket, and §4.4's sentence has no command condition on it. See
	// localBucket's own comment for the measurement.
	localBucket(w, r)

	rootSurvival(w, im, rep.Projected)
	moduleTable(w, im, rep.Projected)
	retainedModules(w, r, im)

	configuration(w, r)
	assertions(w, r)
	findings(w, r)
	return writeResult(out, w.Bytes())
}

// retainedSplit is the two lines under the retained figure. Their labels depend
// on every root of the TARGET and not on this one alone (§6.3): on whether any
// reported S_X^local is non-empty, and on the origins of all of them. So
// `surface` and `impact` describe one target in one vocabulary, and a root
// whose own second line is 0 has the labels of a root whose is not.
//
// §6.3 permits collapsing the two lines where this root's S_X^local is empty.
// It does not require it, and the two are always kept split, so one screen
// shape covers every state and the partition is always visible.
//
// Where the words are not the ones that blame a local boundary, THIS root's
// origins are named below the split, and none beside a 0.
func retainedSplit(w *bytes.Buffer, rep collect.Reported, im *model.ImpactResult, line func(string, int)) {
	first, second := "  through another direct root", "  via an unresolved local boundary"
	onlyLocal := blameLocal(retentionOrigins(rep))
	switch {
	case !anyRetainedOutsideRoots(rep):
		first, second = "  through other roots", "  via unresolved local"
	case !onlyLocal:
		second = "  through no direct root"
	}
	line(first, len(im.RetainedByRoot))
	line(second, len(im.RetainedViaLocal))
	if onlyLocal || len(im.RetainedOrigins) == 0 {
		return
	}
	fmt.Fprintln(w, "\n  Origins of the paths no direct root controls")
	originLines(w, "    ", im.RetainedOrigins, originName)
}

// anyRetainedOutsideRoots reports whether any direct root of this target has a
// non-empty reported S_X^local (§4.8), the quantifier the surface table's
// column split uses. Read off the stored per-root split, never recomputed.
func anyRetainedOutsideRoots(rep collect.Reported) bool {
	for _, im := range rep.Impact {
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
//
// Under --tests=only both are computed over the projected `after`, the
// owner's choice recorded in DEFECTS.md D6, so the heading and each sentence
// say that the facts are about the test-only surface: on
// testdata/onlysurvive the module stays in the target through runtime
// packages while no test-only package of it survives the cut.
func rootSurvival(w *bytes.Buffer, im *model.ImpactResult, projected bool) {
	if projected {
		fmt.Fprintln(w, "\n  Root module still reachable on the test-only surface")
	} else {
		fmt.Fprintln(w, "\n  Root module still reachable")
	}
	if !im.RootStillReachable {
		fmt.Fprintln(w, "    no")
		return
	}
	if projected {
		fmt.Fprintln(w, "    yes — a test-only package of it survives the cut")
	} else {
		fmt.Fprintln(w, "    yes — cutting these edges does not remove the module from the target")
	}
	fmt.Fprintln(w, "\n  Still reachable through")
	if len(im.RootOwnersAfter) == 0 {
		if projected {
			fmt.Fprintln(w, "    no direct root: its test-only packages survive only across a path no")
			fmt.Fprintln(w, "    direct root controls")
			return
		}
		fmt.Fprintln(w, "    no direct root: it survives only across a path no direct root")
		fmt.Fprintln(w, "    controls")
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
func moduleTable(w *bytes.Buffer, im *model.ImpactResult, projected bool) {
	if len(im.Modules) == 0 {
		fmt.Fprintln(w, "\nModules")
		if projected {
			// Under --tests=only an empty REACH is an empty PROJECTED reach;
			// the root reaches external modules, none of them test-only.
			fmt.Fprintln(w, "  none: no package in this root's REACH is test-only surface.")
			return
		}
		fmt.Fprintln(w, "  none: this root's REACH contains no external module. Checked, and")
		fmt.Fprintln(w, "  there was nothing.")
		return
	}
	width := len("MODULE")
	for _, m := range im.Modules {
		width = max(width, len(m.Module))
	}
	// "Modules in this root's REACH", not "reachable from this root": the rows
	// are scoped by R_X, which stops on re-entry to F0 (ADR-0004 rule 1), so
	// the plain-reachability spelling would state the quantity the gloss
	// printed above this block exists to correct.
	fmt.Fprintln(w, "\nModules in this root's REACH")
	fmt.Fprintf(w, "  %-*s  BEFORE  AFTER  LOST  FULLY REMOVED\n", width, "MODULE")
	for _, m := range im.Modules {
		removed := "no"
		if m.FullyRemoved {
			removed = "yes"
		}
		fmt.Fprintf(w, "  %-*s  %6d  %5d  %4d  %s\n",
			width, m.Module, m.PackagesBefore, m.PackagesAfter, m.PackagesLost, removed)
	}
	// Under --tests=only the rows are recomputed from the projected sets
	// (internal/collect's Reported), so the counted set is named as the
	// test-only one: the unqualified sentence would be false of a module with
	// runtime packages, which BEFORE then does not count.
	what := "external"
	if projected {
		what = "test-only"
	}
	fmt.Fprintf(w, "\n  BEFORE and AFTER count this TARGET's reachable %s packages of the\n", what)
	fmt.Fprintln(w, "  module, not this root's own reach: a module can keep packages that are")
	fmt.Fprintln(w, "  reachable through another root.")
}

// retainedModules is §6.3's closing block: for each module this root retains,
// what retains it.
//
// Written on the owner sets rather than on a second reachability computation
// (ADR-0004 rule 2, §4.8): a package retained only along unowned paths must
// never be labelled "reachable through" a root, and reading plain
// reachability from the other roots' entry edges is exactly the computation
// that produces that false label.
func retainedModules(w *bytes.Buffer, r *collect.Result, im *model.ImpactResult) {
	if len(im.RetainedByRoot)+len(im.RetainedViaLocal) == 0 {
		return
	}
	// By underlying package path, as im's sets are (§10.3).
	moduleOf := r.Reported().ModuleOf
	owners := r.Reported().Owners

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

	onlyLocal := blameLocal(retentionOrigins(r.Reported()))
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
			if onlyLocal {
				fmt.Fprintln(w, "    also reachable across an unresolved local boundary, which no")
				fmt.Fprintln(w, "    direct root controls")
			} else {
				fmt.Fprintln(w, "    also reachable on a path no direct root controls")
			}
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

// notADirectRoot produces §6.3's redirect, or - for a subject outside the sets
// this function can see - says exactly that and no more.
//
// "Overloading indirect subjects into `impact` would conflate two different
// questions", so a reachable non-root subject is redirected to `who` rather
// than answered here. The cases are distinguished by measurement, not by path
// shape. External reachability is read off the reported external packages and
// their modules, the external projection of Reachable(T, G). A module of any
// other class - first-party or an unclassified `local` module - is asked of
// `who`'s own resolver (notExternalModule), which matches the subject against
// Reachable(T, G) over every class, from the graph Collect stored.
//
// That is why the final branch does not say "is not reachable from T". A
// first-party or `local` PACKAGE, or a standard-library package, is in none
// of the sets the final branch names while being plainly reachable, and §6.3's
// redirect is for modules (TestImpactSaysWhatItCheckedForAnUnmatchedSubject
// records the message this replaced).
func notADirectRoot(r *collect.Result, subject string) error {
	// By underlying package path (§10.3), and never projected: these are the
	// sets the message says were checked, which under --tests=only is still
	// everything the test-aware analysis reached.
	rep := r.Reported()
	moduleOf := rep.ModuleOf

	reachablePkg := map[model.PackageID]bool{}
	for _, p := range rep.AnalysedExternalPackages {
		reachablePkg[p] = true
	}
	reachableMod := map[model.ModuleID]bool{}
	for _, m := range rep.AnalysedExternalModules {
		reachableMod[m] = true
	}

	// The whole canonical target, as who's diagnostics name it: a TARGET of
	// several patterns is one target (§4.3.1), and naming its first pattern
	// alone would say the subject is not a root of something narrower than
	// what was analysed. The suggested command is a different rendering, the
	// typed arguments (Result.CommandTarget), and suggest builds it.
	target := targetBeforeStop(strings.Join(r.Target, " "))
	switch {
	// Why it is not a root is said in the REACH gloss's words for F0, "the
	// first-party code your target reaches on its own". Not "your own code": a
	// first-party package OUTSIDE F0 can import an external non-root, and on
	// testdata/reentry under ./cmd/reentry example.com/re/f does exactly that
	// with corp.example/y.
	case reachableMod[model.ModuleID(subject)]:
		return &SubjectError{fmt.Sprintf(
			"%s is reachable but is not a direct root for %s.\n"+
				"No package of the first-party code your target reaches on its own imports it\n"+
				"directly.\n\nUse:\n%s",
			subject, target, suggest(r, "  ", whoHint(r, subject, model.SubjectModule)))}
	case reachablePkg[model.PackageID(subject)]:
		// A package can be imported directly by F0 and still not be a direct
		// root, because roots are modules; so the sentence here is about the
		// package's module, which is true whether or not F0 imports it.
		//
		// When that module IS a direct root, impact is the command that
		// answers, so the redirect names impact on the module rather than
		// sending the user to `who`, whose answer would send them back here.
		mod := moduleOf[model.PackageID(subject)]
		for _, d := range r.DirectRoots() {
			if d.Module == mod {
				return &SubjectError{fmt.Sprintf(
					"%s is a reachable package, not a direct root, and impact accepts direct roots only.\n"+
						"A direct root is a module. This package belongs to %s, which is a direct\n"+
						"root of %s.\n\nUse:\n%s",
					subject, mod, target, suggest(r, "  ", cmdSpec{"impact", nil, []string{string(mod)}}))}
			}
		}
		return &SubjectError{fmt.Sprintf(
			"%s is a reachable package, not a direct root, and impact accepts direct roots only.\n"+
				"A direct root is a module. This package belongs to %s, which is not a direct\n"+
				"root of %s.\n\nUse:\n%s",
			subject, mod, target, suggest(r, "  ", whoHint(r, subject, model.SubjectPackage)))}
	default:
		// §6.3's redirect is "for a reachable module that is not a direct
		// root", and does not restrict the module's class. A first-party or
		// `local` module is never a direct root, which is external. This
		// branch follows the external-package one, so any package reading of
		// the same path is not external either, and under §6.4's rule 3 a bare
		// `who` names both readings when both match and their classes differ. The
		// command names --module to answer the module question impact was
		// asked.
		if class, ok := notExternalModule(r, subject); ok {
			return &SubjectError{fmt.Sprintf(
				"%s is reachable but is not a direct root for %s.\n"+
					"It is a module of this target's graph, classified `%s`, and `impact`\n"+
					"accepts direct roots only.\n\nUse:\n%s",
				subject, target, class,
				suggest(r, "  ", cmdSpec{"who", []string{"--" + model.SubjectModule}, []string{subject}}))}
		}
		nPkgs, nMods := len(rep.AnalysedExternalPackages), len(rep.AnalysedExternalModules)
		// nMods is not split (§5.2), by the owner's step-15 ruling: it states
		// where the search looked, not how much surface the target carries;
		// it is paired with a package count that is not split; and it is an
		// inline number in a sentence, not §5.2's count-with-breakdown shape.
		msg := fmt.Sprintf(
			"%s is not a direct root of %s.\nIt is not among the external packages or "+
				"modules that target reaches, and\n`impact` accepts direct roots only.\n\n"+
				"Checked: this target's direct roots, the modules of every class it reaches,\n"+
				"and the %d external package(s) in %d external module(s) of its reachable\n"+
				"set. First-party packages, packages of unclassified `local` modules and\n"+
				"standard-library packages are in none of those sets and were not checked,\n"+
				"so this does not say the subject is absent from the graph.\n\n"+
				"The analysis itself completed.",
			subject, target, nPkgs, nMods)
		// Whether the collection carries a module by this name at all, and how
		// §4.3 classified it, read straight off r.Modules, the same slice
		// localBucket reads. Reached here, such a module is not one the target
		// reaches, or it would have been redirected above.
		if m := moduleNamed(r, model.ModuleID(subject)); m != nil {
			msg += fmt.Sprintf(
				"\n\nThe collection does carry a module %s, classified `%s`.",
				subject, m.Ownership)
		}
		return &SubjectError{msg + subjectSpelledAsPath(subject, "a direct root's module path")}
	}
}

// notExternalModule reports whether subject is a module of Reachable(T, G)
// that is not external, and its class. It asks `who`'s own resolver for the
// module reading (--module), so impact and who cannot disagree about whether
// the module is reachable: membership is decided by the modules of the
// packages the target reaches, never by a module merely being in the build
// list, by workspace membership, or by the shape of the string. It runs no Go
// command; Who reads the graph Collect stored.
func notExternalModule(r *collect.Result, subject string) (model.OwnershipClass, bool) {
	var se *reach.SubjectError
	if _, err := r.Who(subject, model.SubjectModule); errors.As(err, &se) &&
		se.Reason == reach.SubjectNotExternal && se.Kind == model.SubjectModule {
		return se.Class, true
	}
	return "", false
}

// whoHint is the `who` command impact redirects to. It carries --module or
// --package, the kind impact is redirecting, exactly when `who` itself would
// refuse the bare name as ambiguous - asked of `who`'s own resolver, so the two
// commands cannot disagree about whether a name resolves both ways.
func whoHint(r *collect.Result, subject, kind string) cmdSpec {
	var flags []string
	var se *reach.SubjectError
	if _, err := r.Who(subject, ""); errors.As(err, &se) && se.Reason == reach.SubjectAmbiguous {
		flags = []string{"--" + kind}
	}
	return cmdSpec{"who", flags, []string{subject}}
}

// moduleNamed returns the collected module with this ID, or nil. A lookup over
// r.Modules and nothing more: it answers "does the collection carry this
// module", never "does the target reach it".
func moduleNamed(r *collect.Result, id model.ModuleID) *model.Module {
	for i := range r.Modules {
		if r.Modules[i].ID == id {
			return &r.Modules[i]
		}
	}
	return nil
}

// subjectSpelledAsPath is the note a subject diagnostic carries when the
// subject is spelled as a filesystem path, the spelling of a target pattern
// and never of an import path (collect.SpelledAsFilesystemPath). It is reached
// only once collection has succeeded, so every target and collection error has
// already been reported in its place. It states where the argument stands and
// what that position takes, and no more: the grammar assigns roles by position
// (§6.1), so it does not guess what was meant, and it prints no command.
func subjectSpelledAsPath(subject, takes string) string {
	if !collect.SpelledAsFilesystemPath(subject) {
		return ""
	}
	return fmt.Sprintf("\n\n%s is the last argument, the subject, where %s\n"+
		"is required. It is spelled as a filesystem path, the way a target pattern\n"+
		"is spelled.", subject, takes)
}
