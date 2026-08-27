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
		fmt.Fprintf(w, "    declares:   %d rule(s), not yet applied\n", len(c.DeclaredRules))
	}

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

// JSON emits the full structured result. Deterministic and machine-neutral:
// the collector sorts every slice and strips every local path, so equivalent
// runs are byte-identical and a result is portable between machines.
func JSON(w io.Writer, r *collect.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
