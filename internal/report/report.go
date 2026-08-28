// Package report renders collection results.
//
// Reporting depends on results; analysis never depends on reporting (spec
// §8.3). Terminal formatting stays here so the collected graph can be consumed
// by later analysis, and by tests, without going through a renderer.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// Summary reports only what collection establishes.
//
// It deliberately avoids "external packages" and "direct dependencies".
// Separating third-party from first-party requires ownership classification,
// and "direct" requires the first-party closure and root derivation. Using
// those words here would claim a distinction this build has not made.
func Summary(w io.Writer, r *collect.Result) {
	for _, t := range r.Target {
		fmt.Fprintln(w, t)
	}
	c := r.Counts
	fmt.Fprintf(w, "  %6d packages reachable\n", c.Packages)
	fmt.Fprintf(w, "  %6d packages associated with a module\n", c.ModulePackages)
	fmt.Fprintf(w, "  %6d modules represented\n", c.Modules)
	fmt.Fprintf(w, "  %6d standard library packages, not part of the surface\n", c.StandardPackages)

	ctx := r.Context
	fmt.Fprintf(w, "\n  %s/%s, cgo=%v, mode=%s, tests=%s\n",
		ctx.GOOS, ctx.GOARCH, ctx.CGOEnabled, ctx.Mode, ctx.Tests)
	if len(ctx.Tags) > 0 {
		fmt.Fprintf(w, "  tags: %v\n", ctx.Tags)
	}
	if ctx.Workspace {
		fmt.Fprintln(w, "  workspace mode")
	}
	if ctx.ModFile != nil {
		fmt.Fprintf(w, "  modfile: %s (%s)\n", ctx.ModFile.RelPath, ctx.ModFile.Digest)
	}
	if ctx.Overlay != nil {
		fmt.Fprintf(w, "  overlay: %s (%s)\n", ctx.Overlay.RelPath, ctx.Overlay.Digest)
	}
	fmt.Fprintf(w, "  go %s", ctx.DeclaredGo)
	if ctx.DeclaredToolchain != "" && ctx.DeclaredToolchain != ctx.EffectiveToolchain {
		fmt.Fprintf(w, " (declares toolchain %s)", ctx.DeclaredToolchain)
	}
	fmt.Fprintf(w, ", analysed with %s\n", ctx.EffectiveToolchain)

	if c := r.Config; c != nil {
		var origins []string
		for _, src := range c.Sources {
			if src.Owner != "" {
				origins = append(origins, string(src.Kind)+":"+string(src.Owner))
			} else {
				origins = append(origins, src.Kind)
			}
		}
		where := c.Path
		if where == "" {
			where = "outside the analysis root"
		}
		fmt.Fprintf(w, "\n  ownership configuration selected: %s\n", where)
		fmt.Fprintf(w, "    reached as: %s\n", strings.Join(origins, ", "))
		fmt.Fprintf(w, "    digest:     %s\n", c.Digest[:16])
		fmt.Fprintf(w, "    declares:   %d rule(s)\n", len(c.DeclaredRules))
	}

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

// ownership renders what the assertions did, and how much each removed.
//
// The per-rule figures may overlap and never sum, so the distinct total is
// printed beside them and the caveat says which number is comparable. A figure
// that cannot be compared with a surface count must not look like one that
// can.
func ownership(w io.Writer, r *collect.Result) {
	c := r.Classification
	if c == nil {
		return
	}

	by := map[model.OwnershipClass]int{}
	for _, m := range r.Modules {
		by[m.Ownership]++
	}
	fmt.Fprintf(w, "\n  ownership: %d first-party, %d external, %d local\n",
		by[model.FirstParty], by[model.External], by[model.Local])

	if len(c.AppliedRules) == 0 {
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
	// The caveat belongs beside figures that can actually overlap. With one
	// row there is nothing to add up, and printing it anyway would train the
	// reader to skip the line in the case where it matters. It says "may":
	// whether these particular rows overlap is not something the reader can
	// tell from the figures, which is precisely why the sum is never the
	// answer.
	if len(c.ExcludedByRule) > 1 {
		fmt.Fprintln(w, "                               rows may overlap; use the distinct total, never their sum")
	}
}

// findings renders what §4.6 records rather than rejects. A finding nobody
// sees would be the silence rejection was meant to prevent, with the rejection
// removed as well (§7.7).
func findings(w io.Writer, r *collect.Result) {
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

// JSON emits the full structured result. Deterministic and machine-neutral:
// the collector sorts every slice and strips every local path, so equivalent
// runs are byte-identical and a result is portable between machines.
func JSON(w io.Writer, r *collect.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
