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

// whoScreen renders §6.4 for one subject: the direct roots that keep it
// reachable, how much of it each reaches, and the removal condition.
//
// It computes nothing beyond calling the analysis once. Every figure is read
// off model.OwnershipResult, which reach.Who has already asserted (§8.3).
//
// §6.4's obligations, and where each is honoured:
//
//   - the removal condition, on EVERY result - "Listing owners is not
//     sufficient", removalCondition below;
//   - qualified whenever any path to the subject is not root-owned (§4.8,
//     "`who` under incomplete attribution"), in §4.8's own words;
//   - the distinct total alongside the per-owner counts, "so 8 + 11 + 4 is not
//     read as 23";
//   - one shortest explanatory path per owner, or with --all-paths every path;
//   - §7.6's scope, and §4.4's local bucket and §7.7's findings as on the
//     other two screens.
//
// Owners are listed in root-path order. §6.4 gives them no order, and ordering
// by count would read as a ranking of who is most to blame, which §7.3 and
// §7.4 keep out of the tool's voice.
func whoScreen(out io.Writer, p Producer, r *collect.Result, subject, kind string, opt WhoOptions) error {
	w := new(bytes.Buffer)
	rep, err := whoReport(r, subject, kind, opt)
	if err != nil {
		var se *reach.SubjectError
		if errors.As(err, &se) && se.Reason == reach.SubjectNotExternal {
			notThirdParty(w, p, r, se)
			return writeResult(out, w.Bytes())
		}
		if errors.As(err, &se) {
			return whoSubjectError(r, se)
		}
		return err
	}
	o := rep.OwnershipResult

	fmt.Fprintf(w, "DepMag who — %s\n%s\n\n", o.Subject, p.line())
	scope(w, r)

	fmt.Fprintln(w, "\nSubject")
	fmt.Fprintf(w, "  %s %s\n", o.SubjectKind, o.Subject)

	where := "in this module"
	if o.SubjectKind == model.SubjectPackage {
		where = "at this import path"
	}
	// Under --tests=only the two counts are projected (§10.2) and say so
	// where they are printed; nothing else on the screen is.
	if rep.Projected {
		where += " on the test-only surface"
	}
	testOnly(w, rep)
	fmt.Fprintf(w, "\nReachable packages %s\n", where)
	fmt.Fprintf(w, "  %d\n", len(rep.Packages))

	fmt.Fprintln(w, "\nDirect-root owners")
	if len(o.Owners) == 0 {
		// "owns", whatever the origins: a direct root can reach the subject
		// by re-entering F0, and does not own it (§3.4, ADR-0016).
		if blameLocal(o.UnownedPathOrigins) {
			fmt.Fprintln(w, "  none: no direct root owns this subject. Every path to it leaves")
			fmt.Fprintln(w, "  first-party code your target reaches on its own through a local module.")
		} else {
			fmt.Fprintln(w, "  none: no direct root owns this subject.")
		}
	}
	for _, ow := range o.Owners {
		fmt.Fprintf(w, "  %s\n", ow.Root)
		fmt.Fprintf(w, "    reaches %s %s\n", plural(rep.Reached[ow.Root], "package"), where)
		heading, paths := "shortest path:", [][]model.PackageID{ow.ShortestPath}
		if opt.AllPaths { // every listed path, in §8.4's order, each in the same form (§6.4)
			heading, paths = "every path:", rep.Paths[ow.Root]
		}
		fmt.Fprintf(w, "    %s\n", heading)
		pathLines(w, paths)
	}
	// §6.4: "Per-owner package counts overlap. The distinct total must be shown
	// alongside them". The total is printed above the list; this line says
	// which of the two figures is the subject's size, where there is more than
	// one count to add up.
	if len(o.Owners) >= 2 {
		total := plural(len(rep.Packages), "reachable package")
		if rep.Projected {
			total += " on the test-only surface"
		}
		fmt.Fprintln(w)
		para(w, "  ", "Per-owner counts overlap: the subject has "+total+" in total.")
		fmt.Fprintln(w, "  Do not add up the counts above.")
	}
	packageRows(w, rep, where, opt.Packages)
	fmt.Fprintln(w, "\nOwnership")
	switch len(o.Owners) {
	case 0:
		fmt.Fprintln(w, "  no direct-root owner")
	case 1:
		fmt.Fprintf(w, "  sole owner: %s   (ownership cardinality 1)\n", o.Owners[0].Root)
	default:
		// Not split (§5.2), by the owner's step-15 ruling: every owner is
		// already named, with its package count, under the direct-root owners
		// above, so a split has nothing left to interpret.
		fmt.Fprintf(w, "  shared by %d direct roots\n", len(o.Owners))
	}
	incompleteness(w, o)

	fmt.Fprintln(w, "\nRemoval condition")
	removalCondition(w, o, targetBeforeStop(strings.Join(r.Target, " ")), rep.Paths)
	directRootNote(w, r, o)

	localBucket(w, r)
	configuration(w, r)
	assertions(w, r)
	findings(w, r)
	return writeResult(out, w.Bytes())
}

// incompleteness states that some path to the subject is not root-owned,
// and where such paths come from (§4.8): in one sentence where every origin
// is a `local` module, and as a list of the origins otherwise. The origins,
// like the removal condition, are not projected under --tests=only (§10.2).
func incompleteness(w *bytes.Buffer, o model.OwnershipResult) {
	switch {
	case o.Complete:
	case blameLocal(o.UnownedPathOrigins):
		fmt.Fprintln(w, "  INCOMPLETE — at least one path to this subject passes through an unresolved")
		fmt.Fprintf(w, "  local boundary (%s)\n", joinIDs(o.UnresolvedBoundaries))
	default:
		fmt.Fprintln(w, "  INCOMPLETE — at least one path to this subject is controlled by no direct root:")
		originLines(w, "    ", o.UnownedPathOrigins, originRoute)
	}
}

// removalCondition is §6.4's mandatory statement: what must stop happening for
// the subject to become unreachable from the target.
//
// Five shapes, six with --all-paths; their order is the rule. Whenever a path
// to the subject is not root-owned the condition is qualified FIRST,
// whatever the owner count: §4.8 - "Reporting a removal condition
// as complete when an unowned path exists would be the same class of error
// as under-reporting surface." Only a complete result gets §6.4's sentences.
//
// The qualified condition has two shapes. "May not be sufficient" is §4.8's
// example's, where every origin is a `local` module. Where one is not,
// the condition is "necessary but not sufficient", and the paths
// through the origins `who` has just named must be eliminated too;
// a classification is then advised only where a `local` module is among them.
//
// The wording of the shared and sole-owned shapes is the specification's
// (§6.4). The sole-owned one says "every path" although the screen shows one
// shortest path: in a complete result every path to the subject is that
// owner's, so all of them must go, and nothing has to be counted to say so
// (ADR-0017). The zero-owner shape is ADR-0016's, and says "owns": a direct root
// can reach the subject by re-entering F0, and cutting the direct-root entry
// edges alone still leaves the subject reachable.
func removalCondition(w *bytes.Buffer, o model.OwnershipResult, target string, paths map[model.ModuleID][][]model.PackageID) {
	resolve, onlyLocal := joinIDs(o.UnresolvedBoundaries), blameLocal(o.UnownedPathOrigins)
	switch {
	case !o.Complete && len(o.Owners) == 0:
		fmt.Fprintln(w, "  No direct root owns this subject, so cutting the direct-root entry edges alone")
		if onlyLocal {
			fmt.Fprintln(w, "  cannot remove it.")
			fmt.Fprintf(w, "  Resolve ownership of %s to determine the removal condition.\n", resolve)
			return
		}
		fmt.Fprintln(w, "  cannot remove it. Every path through the origins above must be eliminated.")
		resolveFirst(w, o.UnownedPathOrigins)
	case !o.Complete && onlyLocal:
		fmt.Fprintln(w, "  Eliminating the listed root paths is necessary but may not be sufficient.")
		fmt.Fprintf(w, "  Resolve ownership of %s to determine the full condition.\n", resolve)
	case !o.Complete:
		fmt.Fprintln(w, "  Eliminating the listed root paths is necessary but not sufficient: every path")
		fmt.Fprintln(w, "  through the origins above must be eliminated as well.")
		resolveFirst(w, o.UnownedPathOrigins)
	case o.RequiresAllOwnershipPaths:
		fmt.Fprintln(w, "  No single root is sufficient. Under the current graph, all paths from these")
		fmt.Fprintf(w, "  direct roots to %s must be eliminated before the %s becomes\n", o.Subject, o.SubjectKind)
		fmt.Fprintf(w, "  unreachable from %s.\n", target)
	case len(paths[o.Owners[0].Root]) > 1: // --all-paths only: severalPaths says when and why
		severalPaths(w, o)
	default:
		solePaths(w, o, "every path")
	}
}

// whoSubjectError turns reach's facts about an unanswerable subject into the
// text a user reads. Like impact's SubjectError, it is an error rather than a
// result: the command could not answer what was asked, and §6.1 has no third
// exit code. Each message says that the analysis itself completed.
func whoSubjectError(r *collect.Result, e *reach.SubjectError) error {
	target := strings.Join(r.Target, " ")
	var b strings.Builder
	switch e.Reason {
	case reach.SubjectAmbiguous:
		fmt.Fprintf(&b, "%s is both a reachable package and a reachable module of %s,\n", e.Subject, target)
		if e.PackageClass == model.External && e.ModuleClass == model.External {
			fmt.Fprintln(&b, "so the subject is ambiguous. Name the one you mean:")
			fmt.Fprintf(&b, "\n%s\n", suggest(r, "  ",
				cmdSpec{"who", []string{"--package"}, []string{e.Subject}},
				cmdSpec{"who", []string{"--module"}, []string{e.Subject}}))
			break
		}
		// One reading is external and one is not (O4): each is named with its
		// class, and a command is offered only for the reading that answers.
		ext, other, otherClass := model.SubjectModule, model.SubjectPackage, e.PackageClass
		if e.PackageClass == model.External {
			ext, other, otherClass = model.SubjectPackage, model.SubjectModule, e.ModuleClass
		}
		// A `local` reading's ownership is not established (§2.3), so it is
		// not called "not third-party code": it is named as not external,
		// which is what places it outside the question (DEFECTS.md D19).
		if otherClass == model.Local {
			fmt.Fprintln(&b, "so the subject is ambiguous, and only one reading is external.")
		} else {
			fmt.Fprintln(&b, "so the subject is ambiguous, and only one reading is third-party code.")
		}
		fmt.Fprintf(&b, "\n  As a package, %s.\n", readingOf(model.SubjectPackage, e.Subject, e.PackageClass))
		fmt.Fprintf(&b, "  As a module, %s.\n", readingOf(model.SubjectModule, e.Subject, e.ModuleClass))
		if otherClass == model.Local {
			fmt.Fprintf(&b, "\n  The %s reading is %s, so the question `who` answers is not about\n",
				other, className(otherClass))
			fmt.Fprintf(&b, "  it, and its ownership is not established. To ask about the %s, run\n", ext)
		} else {
			fmt.Fprintf(&b, "\n  The %s reading is %s, not third-party code, so the question `who`\n",
				other, className(otherClass))
			fmt.Fprintf(&b, "  answers is not about it. To ask about the %s, run\n", ext)
		}
		fmt.Fprintf(&b, "\n%s\n", suggest(r, "  ", cmdSpec{"who", []string{"--" + ext}, []string{e.Subject}}))
	case reach.SubjectNotFound:
		what := "no package or module"
		switch e.Kind {
		case model.SubjectPackage:
			what = "no package"
		case model.SubjectModule:
			what = "no module"
		}
		fmt.Fprintf(&b, "%s named %s is reachable from %s.\n", what, e.Subject, targetBeforeStop(target))
		if e.OtherKindMatches {
			other := model.SubjectModule
			if e.Kind == model.SubjectModule {
				other = model.SubjectPackage
			}
			fmt.Fprintf(&b, "A reachable %s has that path: use --%s.\n", other, other)
		}
		if len(e.Near) > 0 {
			fmt.Fprintln(&b, "\nReachable paths near it:")
			for _, n := range e.Near {
				fmt.Fprintf(&b, "  %s\n", n)
			}
		}
	default:
		return e
	}
	fmt.Fprint(&b, "\nThe analysis itself completed.")
	if e.Reason == reach.SubjectNotFound {
		b.WriteString(subjectSpelledAsPath(e.Subject, "a module or package import path"))
	}
	return &SubjectError{b.String()}
}

// notThirdParty is §6.4's answer for a reachable subject that is not external:
// a first-party or `local` package or module, or a standard-library package.
// Rules 1 and 2 match a reachable subject of any class, so it is a well-formed
// question and is answered, exit 0 - the owner's decision reversing the exit-2
// refusal (PENDING-DECISIONS O4).
//
// It prints no number about the subject: no owner count, no package count, no
// zero. owners(p) is defined over R_X, which holds external packages only
// (§3.4), so the subject has no owner set at all, and a printed "0 owners" or
// "no direct-root owner" would read as "no direct root keeps it reachable".
// The screen says the subject is reachable, names its class as §4.3
// classified it, and says which question `who` answers. The scope is printed
// (§7.6), and so are the configuration in effect, since an assertion can be
// what decided the class, and the findings (§7.7). The local bucket and the
// assertion figures are not: §4.4 renders the bucket beside the counts it is
// excluded from, and this screen has none.
func notThirdParty(w *bytes.Buffer, p Producer, r *collect.Result, e *reach.SubjectError) {
	fmt.Fprintf(w, "DepMag who — %s\n%s\n\n", e.Subject, p.line())
	scope(w, r)

	fmt.Fprintln(w, "\nSubject")
	if e.BothReadings {
		fmt.Fprintf(w, "  %s, as a package and as a module\n", e.Subject)
	} else {
		fmt.Fprintf(w, "  %s %s\n", e.Kind, e.Subject)
	}

	// A subject with a `local` reading is not called third-party code or not
	// third-party code: its ownership is not established (§2.3, DEFECTS.md
	// D19). It is named as not external, and the last sentence states where
	// `who` reports owners. Every other subject's screen says that it has no owner
	// set, which is not having an empty one: owner sets are defined for reachable
	// external packages and for no others (§4.8).
	local := hasLocalReading(e)
	if local {
		fmt.Fprintln(w, "\nReachable, and not external")
	} else {
		fmt.Fprintln(w, "\nReachable, and not third-party code")
	}
	para(w, "  ", fmt.Sprintf("Yes, %s is reachable from %s: %s.",
		e.Subject, strings.Join(r.Target, " "), notExternalWhat(e)))

	fmt.Fprintln(w, "\nNot a question about this subject")
	question := "`who` answers which third-party dependencies keep something reachable: " +
		"the direct roots that keep the external packages and modules of this target " +
		"reachable. "
	if local {
		para(w, "  ", question+"This subject is not external, so that question is not about "+
			"it. `who` reports direct-root owners only for subjects in the target's external "+
			"surface.")
	} else {
		para(w, "  ", question+"This subject is not third-party code, so that question is not about "+
			"it. Direct-root ownership is defined only for third-party code, so this subject "+
			"has no owner set, which is not the same as having no owner.")
	}
	fmt.Fprintln(w)
	para(w, "  ", "DepMag does not answer which of your packages import your own code, a "+
		"`local` module or the standard library.")
	switch {
	case e.BothReadings && (e.PackageClass == model.Local || e.ModuleClass == model.Local):
		fmt.Fprintln(w)
		para(w, "  ", "The ownership of its `local` reading is not established. Classify it in "+
			".depmag.json to include or exclude it.")
	case e.Class == model.Local:
		fmt.Fprintln(w)
		para(w, "  ", "Its ownership is not established. Classify it in .depmag.json to "+
			"include or exclude it.")
	}

	configuration(w, r)
	findings(w, r)
}

// hasLocalReading reports whether the subject, or one of its two readings, is
// classified `local`.
func hasLocalReading(e *reach.SubjectError) bool {
	if e.BothReadings {
		return e.PackageClass == model.Local || e.ModuleClass == model.Local
	}
	return e.Class == model.Local
}

// className is a class as the screens spell it, with the standard library,
// which has no class, named.
func className(c model.OwnershipClass) string {
	if c == "" {
		return "the standard library"
	}
	return fmt.Sprintf("`%s`", c)
}

// notExternalWhat names what a non-external subject is, in impact's vocabulary:
// "classified `%s`" is the phrase impact's non-root message uses for a
// module's §4.3 class.
func notExternalWhat(e *reach.SubjectError) string {
	if e.BothReadings {
		return "it is both a package of this target's graph, " +
			readingOf(model.SubjectPackage, e.Subject, e.PackageClass) + ", and a module of this " +
			"target's graph, " + readingOf(model.SubjectModule, e.Subject, e.ModuleClass)
	}
	if e.Class == "" {
		return "it is a standard-library package, which belongs to no module"
	}
	if e.Kind == model.SubjectModule {
		return fmt.Sprintf("it is a module of this target's graph, classified `%s`", e.Class)
	}
	return fmt.Sprintf("it is a package of this target's graph, in a module classified `%s`", e.Class)
}

// readingOf describes one reading of a name that is both a package and a
// module, by its class, in the vocabulary notExternalWhat uses.
func readingOf(kind, subject string, class model.OwnershipClass) string {
	if kind == model.SubjectModule {
		return fmt.Sprintf("classified `%s`", class)
	}
	if class == "" {
		return "which belongs to no module (the standard library)"
	}
	return fmt.Sprintf("in a module classified `%s`", class)
}

// directRootNote answers the question a direct-root subject raises and `who`
// does not: which of the target's own packages import it. Those are the tails
// of its entry edges, which `impact` lists, up to ten, in its Direct import
// edges block, so this names that command rather than printing them again.
func directRootNote(w *bytes.Buffer, r *collect.Result, o model.OwnershipResult) {
	m := model.ModuleID(o.Subject)
	if o.SubjectKind == model.SubjectPackage {
		// A package subject names its underlying path (§10.3), and under
		// --tests=only DistinctPackages may be empty, so the subject string
		// is looked up rather than the first package.
		m = r.Reported().ModuleOf[model.PackageID(o.Subject)]
	}
	root := false
	for _, d := range r.DirectRoots() {
		if d.Module == m {
			root = true
		}
	}
	if !root {
		return
	}
	target := targetBeforeStop(strings.Join(r.Target, " "))
	fmt.Fprintln(w, "\nDirect root")
	if o.SubjectKind == model.SubjectModule {
		fmt.Fprintf(w, "  %s is itself a direct root of %s.\n", m, target)
	} else {
		fmt.Fprintf(w, "  This package's module, %s, is itself a direct root of %s.\n", m, target)
	}
	fmt.Fprintln(w, "  To see which packages of the first-party code your target reaches on its own")
	fmt.Fprintln(w, "  import it directly, run")
	fmt.Fprintf(w, "\n%s\n\n", suggest(r, "    ", cmdSpec{"impact", nil, []string{string(m)}}))
	// "Up to ten": impact's block prints ten edges and counts the rest, so a
	// real repository's screen stays readable (MILESTONE-0009). The sentence
	// says so rather than the cap being lifted to make a longer promise true.
	fmt.Fprintln(w, "  Its Direct import edges block lists up to ten of those imports and says how")
	fmt.Fprintln(w, "  many more there are.")
}

// testOnly is §10.2's statement for `who` under --tests=only: "The result
// states whether the subject is test-only or also present in P_runtime."
// Printed in that mode alone, the only one with a runtime load to compare
// against.
//
// It also says what is projected, since the answer mixes two bases: the two
// package counts count test-only packages alone, while the owners, paths,
// ownership and removal condition are computed with tests and not projected
// (internal/collect's WhoReport gives the grounds).
func testOnly(w *bytes.Buffer, rep collect.WhoReport) {
	if !rep.Projected {
		return
	}
	o, also := rep.OwnershipResult, !rep.TestOnly
	fmt.Fprintln(w, "\nTest-only")
	switch {
	case also && o.SubjectKind == model.SubjectModule:
		para(w, "  ", "no: the same target under --tests=exclude also reaches a package of this module.")
	case also:
		para(w, "  ", "no: the same target under --tests=exclude also reaches this package.")
	case o.SubjectKind == model.SubjectModule:
		para(w, "  ", "yes: the same target under --tests=exclude reaches no package of this "+
			"module. It is reachable only because tests are enabled.")
	default:
		para(w, "  ", "yes: the same target under --tests=exclude does not reach this package. "+
			"It is reachable only because tests are enabled.")
	}
	para(w, "  ", "The package counts on this screen count test-only packages alone: those "+
		"the same target does not reach under --tests=exclude. The owners, paths, ownership "+
		"and removal condition are not projected and read the same as under --tests=include, "+
		"because a test-only route can pass through packages the runtime build also reaches. "+
		"An owner stays listed when it reaches none of the test-only packages.")
}
