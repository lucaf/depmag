// Package report renders collection results.
//
// Reporting depends on results; analysis never depends on reporting (spec
// §8.3). Terminal formatting stays here so the collected graph can be consumed
// by later analysis, and by tests, without going through a renderer. The --json
// document is built in document.go.
package report

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// writeResult writes a whole result, a screen or a document, in one write, and
// returns the error of a write that did not take all of it (§6.1). Nothing is
// written after it, whatever it returns.
//
// The functions that write a screen take a *bytes.Buffer, not an io.Writer: a
// write to one cannot fail, so none of them has an error to read, and this is
// the only write of a result that can (ADR-0015).
func writeResult(w io.Writer, result []byte) error {
	n, err := w.Write(result)
	if err == nil && n < len(result) {
		err = io.ErrShortWrite
	}
	return err
}

// Summary reports only what collection establishes.
//
// It deliberately avoids "external packages" and "direct dependencies".
// Separating third-party from first-party requires ownership classification,
// and "direct" requires the first-party closure and root derivation. Using
// those words here would claim a distinction this build has not made.
func Summary(w *bytes.Buffer, r *collect.Result) {
	for _, t := range r.Target {
		fmt.Fprintln(w, t)
	}
	c := r.Counts
	fmt.Fprintf(w, "  %6d packages reachable\n", c.Packages)
	fmt.Fprintf(w, "  %6d packages associated with a module\n", c.ModulePackages)
	fmt.Fprintf(w, "  %6d modules represented\n", c.Modules)
	fmt.Fprintf(w, "  %6d standard library packages, not part of the surface\n", c.StandardPackages)

	fmt.Fprintln(w)
	buildContext(w, "  ", r.Context)
	configuration(w, r)

	ownership(w, r)
	findings(w, r)

	if n := len(r.Diagnostics); n > 0 {
		fmt.Fprintf(w, "\n  %d diagnostics from the Go command:\n", n)
		for i, d := range r.Diagnostics {
			if i == 5 {
				fmt.Fprintf(w, "    ... and %d more\n", n-5)
				break
			}
			fmt.Fprintf(w, "    %s\n", d)
		}
	}
}

// ownership renders the class counts, then what the assertions did.
func ownership(w *bytes.Buffer, r *collect.Result) {
	if r.Classification == nil {
		return
	}
	classCounts(w, r)
	assertions(w, r)
}

// classCounts is how many modules fell into each class (§4.3). The `local`
// bucket is on this line for §4.4's reason: it exists to be seen, on the same
// screen as the counts it is excluded from.
func classCounts(w *bytes.Buffer, r *collect.Result) {
	by := map[model.OwnershipClass]int{}
	for _, m := range r.Modules {
		by[m.Ownership]++
	}
	fmt.Fprintf(w, "\n  ownership: %d first-party, %d external, %d local\n",
		by[model.FirstParty], by[model.External], by[model.Local])
}

// assertions renders what the assertions did, and how much each removed.
//
// The per-rule figures may overlap and never sum, so the distinct total is
// printed beside them and the caveat says which number is comparable. A figure
// that cannot be compared with a surface count must not look like one that
// can.
//
// The caveat's row-count gate below is governed by §4.6 ("What an assertion
// excluded"), NOT by §7.2: these are per-rule EXCLUDED counts, not REACH and
// not SHARED. The distinct total is always printed; the caveat is required
// only where two or more per-rule rows are shown, a rule that excluded
// nothing counted. That is §4.6 as the owner's decision of 2026-12-19 on
// DEFECTS.md D14 amends it. §6.2's table does NOT inherit this gate - see
// surface.go, where §7.2's statement is unconditional.
func assertions(w *bytes.Buffer, r *collect.Result) {
	c := r.Classification
	if c == nil || len(c.AppliedRules) == 0 {
		return
	}
	fmt.Fprintln(w, "\n  Ownership assertions")
	for _, e := range c.ExcludedByRule {
		fmt.Fprintf(w, "    %-28s %-12s (%s, %s excluded)\n",
			e.Rule.Pattern, class(e.Rule.Class),
			plural(e.Modules, "module"), plural(e.Packages, "package"))
	}
	t := c.ExcludedTotal
	fmt.Fprintf(w, "\n    excluded in total          %s, %s\n",
		plural(t.Modules, "module"), plural(t.Packages, "package"))
	// The caveat is printed when two or more rows are shown, a rule that
	// excluded nothing counted. With one row there is nothing to add up, and
	// printing it anyway would train the reader to skip the line in the case
	// where it matters. It says "may": whether these particular rows overlap
	// is not something the reader can tell from the figures, which is
	// precisely why the sum is never the answer.
	if len(c.ExcludedByRule) > 1 {
		fmt.Fprintln(w, "                               rows may overlap; use the distinct total, never their sum")
	}
}

// findings renders what §4.6 records rather than rejects. A finding nobody
// sees would be the silence rejection was meant to prevent, with the rejection
// removed as well (§7.7).
func findings(w *bytes.Buffer, r *collect.Result) {
	f := r.Findings
	if len(f.UnmatchedRules) == 0 && len(f.Overlapping) == 0 {
		return
	}
	fmt.Fprintln(w, "\n  Findings")
	for _, rule := range f.UnmatchedRules {
		fmt.Fprintf(w, "    %-28s %-12s matched no module in this target\n",
			rule.Pattern, class(rule.Class))
	}
	for _, o := range f.Overlapping {
		var ps []string
		for _, rule := range o.Rules {
			ps = append(ps, rule.Pattern)
		}
		fmt.Fprintf(w, "    %-28s claimed by %s\n", o.Module, strings.Join(ps, ", "))
	}
	if len(f.UnmatchedRules) > 0 {
		fmt.Fprintln(w, "\n    A rule inert here may decide in another target of the same module.")
	}
}

// plural keeps the figures readable. "1 modules" reads as a bug in the tool,
// and a reader who distrusts the rendering distrusts the number.
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// class renders a configuration class in the spelling the classes themselves
// use, so one screen does not show both first_party and first-party.
func class(configClass string) model.OwnershipClass {
	if configClass == "first_party" {
		return model.FirstParty
	}
	return model.External
}
