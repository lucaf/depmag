package report

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

// Who renders §6.4 for one subject: the direct roots that keep it reachable,
// how much of it each reaches, and the removal condition.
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
//   - one shortest explanatory path per owner;
//   - §7.6's scope, and §4.4's local bucket and §7.7's findings as on the
//     other two screens.
//
// Owners are listed in root-path order. §6.4 gives them no order, and ordering
// by count would read as a ranking of who is most to blame, which §7.3 and
// §7.4 keep out of the tool's voice.
func Who(w io.Writer, r *collect.Result, subject, kind string) error {
	rep, err := r.WhoReport(subject, kind)
	if err != nil {
		var se *reach.SubjectError
		if errors.As(err, &se) {
			return whoSubjectError(r, se)
		}
		return err
	}
	o := rep.OwnershipResult

	fmt.Fprintf(w, "DepMag who — %s\n\n", o.Subject)
	scope(w, r)

	fmt.Fprintln(w, "\nSubject")
	fmt.Fprintf(w, "  %s %s\n", o.SubjectKind, o.Subject)

	where := "in this module"
	if o.SubjectKind == model.SubjectPackage {
		where = "at this import path"
	}
	testOnly(w, rep)
	fmt.Fprintf(w, "\nReachable packages %s\n", where)
	fmt.Fprintf(w, "  %d\n", len(o.DistinctPackages))
	if rep.Projected && len(o.DistinctPackages) == 0 {
		// A subject with no test-only package has, under --tests=only, no
		// owners and nothing to remove. §6.4 makes the removal condition
		// mandatory, so it is stated rather than omitted.
		fmt.Fprintln(w, "\nRemoval condition")
		para(w, "  ", "None under --tests=only: this subject adds no test-only surface, so it has "+
			"no direct-root owners there and nothing of it to remove. --tests=include reports "+
			"its owners and its removal condition.")
		directRootNote(w, r, o)
		localBucket(w, r)
		configuration(w, r)
		assertions(w, r)
		findings(w, r)
		return nil
	}

	fmt.Fprintln(w, "\nDirect-root owners")
	if len(o.Owners) == 0 {
		fmt.Fprintln(w, "  none: no direct root reaches this subject. Every path to it leaves")
		fmt.Fprintln(w, "  first-party code your target reaches on its own through a local module.")
	}
	for _, ow := range o.Owners {
		fmt.Fprintf(w, "  %s\n", ow.Root)
		fmt.Fprintf(w, "    reaches %s %s\n", plural(ow.SubjectPackagesReached, "package"), where)
		fmt.Fprintln(w, "    shortest path:")
		for i, p := range ow.ShortestPath {
			if i == 0 {
				fmt.Fprintf(w, "      %s\n", p)
				continue
			}
			fmt.Fprintf(w, "        -> %s\n", p)
		}
	}
	// §6.4: "Per-owner package counts overlap. The distinct total must be shown
	// alongside them". The total is printed above the list; this line says
	// which of the two figures is the subject's size, where there is more than
	// one count to add up.
	if len(o.Owners) >= 2 {
		fmt.Fprintf(w, "\n  Per-owner counts overlap: the subject has %s in total.\n",
			plural(len(o.DistinctPackages), "reachable package"))
		fmt.Fprintln(w, "  Do not add up the counts above.")
	}

	fmt.Fprintln(w, "\nOwnership")
	switch len(o.Owners) {
	case 0:
		fmt.Fprintln(w, "  no direct-root owner")
	case 1:
		fmt.Fprintf(w, "  sole owner: %s   (ownership cardinality 1)\n", o.Owners[0].Root)
	default:
		fmt.Fprintf(w, "  shared by %d direct roots\n", len(o.Owners))
	}
	if !o.Complete {
		if len(o.UnresolvedBoundaries) > 0 {
			fmt.Fprintln(w, "  INCOMPLETE — at least one path to this subject passes through an unresolved")
			fmt.Fprintf(w, "  local boundary (%s)\n", joinIDs(o.UnresolvedBoundaries))
		} else {
			fmt.Fprintln(w, "  INCOMPLETE — at least one path to this subject is controlled by no direct root")
		}
	}

	fmt.Fprintln(w, "\nRemoval condition")
	removalCondition(w, o, strings.Join(r.Target, " "))
	directRootNote(w, r, o)

	localBucket(w, r)
	configuration(w, r)
	assertions(w, r)
	findings(w, r)
	return nil
}

// removalCondition is §6.4's mandatory statement: what must stop happening for
// the subject to become unreachable from the target.
//
// Four shapes, and the order of the cases is the rule. Whenever a path to the
// subject is not root-owned the condition is qualified FIRST, whatever the
// owner count: §4.8 - "Reporting a removal condition as complete when an
// unresolved path exists would be the same class of error as under-reporting
// surface." Only a complete result gets §6.4's shared or sole-owned sentence.
//
// The wording of the qualified, shared and sole-owned shapes is the
// specification's (§4.8, §6.4). The zero-owner shape has none there - §4.8's
// example has two owners - so it says only what the result establishes: no
// root path reaches the subject, so no root path's elimination can remove it.
func removalCondition(w io.Writer, o model.OwnershipResult, target string) {
	resolve := "the local modules on those paths"
	if len(o.UnresolvedBoundaries) > 0 {
		resolve = joinIDs(o.UnresolvedBoundaries)
	}
	switch {
	case !o.Complete && len(o.Owners) == 0:
		fmt.Fprintln(w, "  No direct root's path reaches this subject, so eliminating root paths cannot")
		fmt.Fprintln(w, "  remove it.")
		fmt.Fprintf(w, "  Resolve ownership of %s to determine the removal condition.\n", resolve)
	case !o.Complete:
		fmt.Fprintln(w, "  Eliminating the listed root paths is necessary but may not be sufficient.")
		fmt.Fprintf(w, "  Resolve ownership of %s to determine the full condition.\n", resolve)
	case o.RequiresAllOwnershipPaths:
		fmt.Fprintln(w, "  No single root is sufficient. Under the current graph, all paths from these")
		fmt.Fprintf(w, "  direct roots to %s must be eliminated before the %s becomes\n", o.Subject, o.SubjectKind)
		fmt.Fprintf(w, "  unreachable from %s.\n", target)
	default:
		fmt.Fprintf(w, "  Eliminating %s's current path to this %s makes it unreachable\n",
			o.Owners[0].Root, o.SubjectKind)
		fmt.Fprintln(w, "  from the selected target.")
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
		fmt.Fprintln(&b, "so the subject is ambiguous, and only one reading is third-party code.")
		fmt.Fprintf(&b, "\n  As a package, %s.\n", readingOf(model.SubjectPackage, e.Subject, e.PackageClass))
		fmt.Fprintf(&b, "  As a module, %s.\n", readingOf(model.SubjectModule, e.Subject, e.ModuleClass))
		fmt.Fprintf(&b, "\n  `who` refuses the %s reading, %s: direct-root ownership is defined\n",
			other, otherClass)
		fmt.Fprintf(&b, "  only for third-party code. To ask about the %s, run\n", ext)
		fmt.Fprintf(&b, "\n%s\n", suggest(r, "  ", cmdSpec{"who", []string{"--" + ext}, []string{e.Subject}}))
	case reach.SubjectNotFound:
		what := "no package or module"
		switch e.Kind {
		case model.SubjectPackage:
			what = "no package"
		case model.SubjectModule:
			what = "no module"
		}
		fmt.Fprintf(&b, "%s named %s is reachable from %s.\n", what, e.Subject, target)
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
	case reach.SubjectNotExternal:
		// Refused by owner ruling (PENDING-DECISIONS O4): owners(p) is defined
		// over R_X, which holds external packages only, so this subject has no
		// owner set at all. Exit 0 with "no owners" would read as "no direct
		// root owns it". The wording mirrors impact's non-root message: it
		// names the subject's class as classification decided it, and says
		// which question `who` answers rather than calling the subject absent.
		fmt.Fprintf(&b, "%s is reachable from %s: %s.\n", e.Subject, target, notExternalWhat(e))
		fmt.Fprintln(&b, "\n`who` answers which direct roots keep third-party code reachable: the")
		fmt.Fprintln(&b, "external packages and modules the target reaches. This subject is not among")
		fmt.Fprintln(&b, "them, so that question is not about it. That is not the same as having no")
		fmt.Fprintln(&b, "owner: direct-root ownership is defined only for third-party code.")
		fmt.Fprintln(&b, "\nDepMag does not answer which of your packages import your own code, a `local`")
		fmt.Fprintln(&b, "module or the standard library.")
		if e.Class == model.Local {
			fmt.Fprintln(&b, "\nIts ownership is not established. Classify it in .depmag.json to include or")
			fmt.Fprintln(&b, "exclude it.")
		}
	default:
		return e
	}
	fmt.Fprint(&b, "\nThe analysis itself completed.")
	return &SubjectError{b.String()}
}

// notExternalWhat names what a refused subject is, in impact's vocabulary:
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
func directRootNote(w io.Writer, r *collect.Result, o model.OwnershipResult) {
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
	target := strings.Join(r.Target, " ")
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
// The rest of the screen is projected (the owner's ruling R3, recorded in
// DEFECTS.md D6): the count, the owners, their counts and their paths are
// those of the subject's test-only packages, with ownership computed in G_test
// as §10.2 requires. Completeness is not projected (R4: a yes/no is not), so
// when a path to the subject is unowned the block says the INCOMPLETE line is
// about the whole subject. internal/collect's WhoReport has the detail.
//
// A module subject is test-only when the runtime load reaches none of its
// packages; one reached package makes it "also present".
func testOnly(w io.Writer, rep collect.WhoReport) {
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
	para(w, "  ", "The count, owners and paths below cover the subject's test-only packages "+
		"alone. Ownership is computed with tests enabled.")
	if !o.Complete {
		para(w, "  ", "The INCOMPLETE line and the qualified removal condition are about every "+
			"package of the subject, test-only or not.")
	}
}

func joinIDs(ids []model.ModuleID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = string(id)
	}
	return strings.Join(s, ", ")
}
