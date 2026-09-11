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
	o, err := r.Who(subject, kind)
	if err != nil {
		var se *reach.SubjectError
		if errors.As(err, &se) {
			return whoSubjectError(r, se)
		}
		return err
	}

	fmt.Fprintf(w, "DepMag who — %s\n\n", o.Subject)
	scope(w, r)

	fmt.Fprintln(w, "\nSubject")
	fmt.Fprintf(w, "  %s %s\n", o.SubjectKind, o.Subject)

	where := "in this module"
	if o.SubjectKind == model.SubjectPackage {
		where = "at this import path"
	}
	fmt.Fprintf(w, "\nReachable packages %s\n", where)
	fmt.Fprintf(w, "  %d\n", len(o.DistinctPackages))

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
		fmt.Fprintln(&b, "so the subject is ambiguous. Name the one you mean:")
		fmt.Fprintf(&b, "\n  depmag who --package %s %s\n", target, e.Subject)
		fmt.Fprintf(&b, "  depmag who --module %s %s\n", target, e.Subject)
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
		fmt.Fprintf(&b, "%s is reachable from %s,\nbut it is %s, not external.\n",
			e.Subject, target, notExternalNoun(e))
		fmt.Fprintln(&b, "`who` traces third-party surface back to the direct roots that keep it")
		fmt.Fprintln(&b, "reachable, and only external packages are third-party surface.")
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

func notExternalNoun(e *reach.SubjectError) string {
	if e.Class == "" {
		return "a package that belongs to no module (the standard library)"
	}
	if e.Kind == model.SubjectModule {
		return fmt.Sprintf("a %s module", e.Class)
	}
	return fmt.Sprintf("a package of a %s module", e.Class)
}

func joinIDs(ids []model.ModuleID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = string(id)
	}
	return strings.Join(s, ", ")
}
