package report

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// buildContext renders the EFFECTIVE build context (§2.2, §2.2.1) that §7.6
// requires every result to carry - "including module mode, the tool tags,
// GOFIPS140, and the identity of any `-modfile` or `-overlay` in effect".
//
// Extracted from Summary rather than written a second time for the §6.2/§6.3
// screens. §7.6 is one rule over every output, and two renderings of one fact
// are two things to keep in step; §16 principle 24 ("one source of truth per
// fact; derive the views") applies to the rendering of a fact as much as to its
// computation. The spelling is Summary's, unchanged, so the tool has exactly
// one spelling of `cgo` and of `tests` across its screens - §6.2's illustrative
// example writes `cgo=off, tests=excluded` and omits module mode entirely,
// which §7.6 does not permit, so that example is followed for its SHAPE and
// this function for its CONTENT.
//
// Every graph-affecting input of §2.2 that this build resolves is printed.
// GOOS, GOARCH, CGO_ENABLED, tags, tool tags, GOFIPS140, module mode, workspace
// mode, test policy, modfile and overlay identity, and the toolchain group. The
// tool tags are printed whole, on one unwrapped line, and as `none` where there
// are none (ADR-0018). Nothing here is machine-local: FileRef carries a
// relative path and a digest by construction (§9.4).
func buildContext(w *bytes.Buffer, indent string, ctx buildctx.Context) {
	fmt.Fprintf(w, "%s%s/%s, cgo=%v, mode=%s, tests=%s\n",
		indent, ctx.GOOS, ctx.GOARCH, ctx.CGOEnabled, ctx.Mode, ctx.Tests)
	if len(ctx.Tags) > 0 {
		fmt.Fprintf(w, "%stags: %v\n", indent, ctx.Tags)
	}
	toolTags := "none"
	if len(ctx.ToolTags) > 0 {
		toolTags = strings.Join(ctx.ToolTags, ", ")
	}
	fmt.Fprintf(w, "%stool tags: %s\n", indent, toolTags)
	fmt.Fprintf(w, "%sGOFIPS140: %s\n", indent, ctx.GOFIPS140)
	if ctx.InWorkspace() {
		fmt.Fprintf(w, "%sworkspace: %s\n", indent, strings.Join(ctx.Workspace, ", "))
	}
	// The digest is shortened here, as the configuration's is: shortening
	// is terminal formatting, and the document carries it whole (§8.3).
	if ctx.ModFile != nil {
		fmt.Fprintf(w, "%smodfile: %s (%s)\n", indent, ctx.ModFile.RelPath, short(ctx.ModFile.Digest))
	}
	if ctx.Overlay != nil {
		fmt.Fprintf(w, "%soverlay: %s (%s)\n", indent, ctx.Overlay.RelPath, short(ctx.Overlay.Digest))
	}
	fmt.Fprintf(w, "%s%s", indent, declaredGo(ctx.DeclaredGo))
	if ctx.DeclaredToolchain != "" && ctx.DeclaredToolchain != ctx.EffectiveToolchain {
		fmt.Fprintf(w, " (declares toolchain %s)", ctx.DeclaredToolchain)
	}
	fmt.Fprintf(w, ", analysed with %s\n", ctx.EffectiveToolchain)
}

// scope is §7.6's whole obligation on one screen: the target, then the
// effective build context.
//
// The target is rendered from Result.Target and, beside each label in it, the
// relative paths in Result.TargetLocations, and from nothing else. Both are
// populated once, at the collection boundary, from the patterns the user
// gave; §9.4 requires normalization there, and labels a pattern outside the
// analysis root (ADR-0011). DEFECTS.md D1's repair does it for
// an absolute pattern. Re-deriving a path here - from the working directory,
// from a matched package, from anything - would create a SECOND place the
// unnormalized target reaches output, which D1's collection-boundary repair
// would not close. One field, two sinks (this one and, from step 16, the JSON
// `target`), one repair.
//
// Correction, and it is a correction of this comment as ac0a593 committed it:
// at that commit the sentence above was true of THIS function and false of the
// binary. cmd/depmag's `who` diagnostic rendered fs.Arg(0), the raw argument,
// so the tool had a third sink reading a different value. Measured at ac0a593
// on internal/collect/testdata/twotargets,
// `who "$PWD/x/../cmd/alpha" example.com/subject` echoed
// `target: <ABS>/x/../cmd/alpha`. The strings coincided at that commit because
// internal/collect's Collect copied Options.Patterns into Target verbatim, so
// nothing in the output was wrong - what was wrong was the claim that one
// value was read in one place. whoNotBuilt now takes the *collect.Result, and
// cmd/depmag's TestWhoEchoesTheCollectedTargetNotTheArgumentVector holds it
// there.
func scope(w *bytes.Buffer, r *collect.Result) {
	fmt.Fprintln(w, "Target")
	for _, t := range r.Target {
		fmt.Fprintf(w, "  %s\n", t)
		// A label's relative paths, in target_locations' order (§9.4).
		for _, l := range r.TargetLocations {
			switch {
			case l.Target != t:
			case l.RelativePath == nil:
				fmt.Fprintln(w, "    at no path relative to the analysis root")
			default:
				fmt.Fprintf(w, "    at %s\n", *l.RelativePath)
			}
		}
	}
	fmt.Fprintln(w, "\nBuild context")
	buildContext(w, "  ", r.Context)
}

// projectionNote is what a screen states under --tests=only (§10.2): which of
// its figures are projected onto the test-only surface and which are not.
// modules is the screen's own sentence about its module figures; unprojected
// names the blocks this screen prints that are not projected.
//
// Every block named in unprojected reads the same as under --tests=include,
// because each is read off the test-aware analysis or the load itself and
// none goes through the projection (internal/collect's Reported doc comment
// lists them). That is the sentence's claim, and it is checkable by running
// the two modes and comparing the blocks.
func projectionNote(w *bytes.Buffer, modules string, unprojected []string) {
	fmt.Fprintln(w, "\nTest-only projection")
	para(w, "  ", "Under --tests=only the package and module figures on this screen count "+
		"test-only surface alone: the external packages this target reaches with its "+
		"tests and does not reach under --tests=exclude. "+modules)
	para(w, "  ", "Not projected, and the same as under --tests=include: "+
		strings.Join(unprojected, ", ")+".")
}

// surfaceUnprojected names the blocks of the surface screen that --tests=only
// does not project, and only those this screen will print.
func surfaceUnprojected(r *collect.Result) []string {
	out := []string{"the direct-root count and the " + groupPattern + " split under it (every " +
		"direct root is listed)",
		"whether ownership attribution is complete"}
	out = append(out, "the stdlib count")
	return append(out, bucketsShown(r)...)
}

// impactUnprojected is surfaceUnprojected for the impact screen.
func impactUnprojected(r *collect.Result) []string {
	out := []string{"whether ownership attribution is complete", "the direct import edges"}
	return append(out, bucketsShown(r)...)
}

// bucketsShown names the two blocks every screen shares that are read off the
// load and its classification: the unclassified local modules when there are
// any (localBucket), and the ownership assertions when a rule applied
// (assertions).
func bucketsShown(r *collect.Result) []string {
	var out []string
	for _, m := range r.Modules {
		if m.Ownership == model.Local {
			out = append(out, "the unclassified local modules")
			break
		}
	}
	if r.Classification != nil && len(r.Classification.AppliedRules) > 0 {
		out = append(out, "the ownership assertions")
	}
	return out
}

// para writes text word-wrapped to 78 columns, every line under indent.
func para(w *bytes.Buffer, indent, text string) {
	line := indent
	for _, word := range strings.Fields(text) {
		if len(line) > len(indent) && len(line)+1+len(word) > 78 {
			fmt.Fprintln(w, line)
			line = indent
		}
		if len(line) > len(indent) {
			line += " "
		}
		line += word
	}
	if len(line) > len(indent) {
		fmt.Fprintln(w, line)
	}
}

// configuration renders which ownership assertions were in effect (§4.6,
// §4.7): "records must carry which assertions were in effect", and a result
// produced under an assertion is not comparable to one produced without.
//
// Extracted from Summary verbatim rather than re-worded for the new screens,
// for the reason buildContext is: one fact, one spelling.
func configuration(w *bytes.Buffer, r *collect.Result) {
	c := r.Config
	if c == nil {
		return
	}
	var origins []string
	for _, src := range c.Sources {
		if src.Owner != "" {
			origins = append(origins, src.Kind+":"+string(src.Owner))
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

// declaredGo renders the go directive of the file the analysis root is derived
// from (§2.2). A go.work may declare none; the line then says so rather than
// printing an empty version.
func declaredGo(v string) string {
	if v == "" {
		return "declares no go version"
	}
	return "go " + v
}

// short is a digest as a screen shows it: its first 16 characters.
func short(digest string) string { return digest[:min(16, len(digest))] }

// targetBeforeStop is the displayed target, Result.Target's entries joined by
// spaces, as a sentence that ends with it writes it: in double quotes, whole,
// where it ends in ".", so that its dots do not run into the sentence's full
// stop (DEFECTS.md D71). Only a sentence whose full stop follows the target
// directly uses it; a suggested command never does.
func targetBeforeStop(target string) string {
	if strings.HasSuffix(target, ".") {
		return `"` + target + `"`
	}
	return target
}
