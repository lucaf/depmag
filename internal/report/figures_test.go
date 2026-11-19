package report

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// §11 "versioned module asserted first-party" and "config asserts a versioned
// module first-party", one row under two keys (owner's ruling of 2026-09-26:
// Q5): the module leaves the external surface and its exclusion is counted
// and displayed. versioned ./cmd/v, through Collect: corp.example/auth
// v1.0.0 is first-party by its own configuration's corp.example/* rule, and
// the surface screen shows that rule excluding a nonzero figure, the distinct
// total, and no external package. The figures on the screen are read from the
// result, and the result's are asserted nonzero first.
func TestAVersionedModuleAssertedFirstPartyShowsItsExclusionOnTheScreen(t *testing.T) {
	res := collectTarget(t, "versioned", []string{"./cmd/v"})
	var auth *model.Module
	for i := range res.Modules {
		if res.Modules[i].Path == "corp.example/auth" {
			auth = &res.Modules[i]
		}
	}
	if auth == nil || auth.Version != "v1.0.0" || auth.Ownership != model.FirstParty || auth.DecidedBy != model.ByAssertion {
		t.Fatalf("corp.example/auth = %+v, want v1.0.0, first-party by assertion", auth)
	}
	c := res.Classification
	if len(c.ExcludedByRule) != 1 || c.ExcludedByRule[0].Rule.Pattern != "corp.example/*" ||
		c.ExcludedByRule[0].Packages == 0 || c.ExcludedTotal.Packages == 0 {
		t.Fatalf("exclusion = %+v, total %+v; want corp.example/* excluding a nonzero figure", c.ExcludedByRule, c.ExcludedTotal)
	}
	if n := len(res.Reported().ExternalPackages); n != 0 {
		t.Fatalf("%d external packages remain; the module must leave the surface", n)
	}

	var b bytes.Buffer
	mustSurface(t, &b, res)
	out := b.String()
	if !hasFigure(out, "external packages:", 0) || !hasFigure(out, "external modules:", 0) {
		t.Errorf("the screen does not show an empty external surface:\n%s", out)
	}
	i := strings.Index(out, "\n  Ownership assertions\n")
	if i < 0 {
		t.Fatalf("no assertions section:\n%s", out)
	}
	shown := flatten(out[i:])
	e := c.ExcludedByRule[0]
	for _, want := range []string{
		"corp.example/* first-party (" + plural(e.Modules, "module") + ", " + plural(e.Packages, "package") + " excluded)",
		"excluded in total " + plural(c.ExcludedTotal.Modules, "module") + ", " + plural(c.ExcludedTotal.Packages, "package"),
	} {
		if !strings.Contains(shown, want) {
			t.Errorf("the screen does not display %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "corp.example/auth") {
		t.Errorf("the excluded module is still on the screen:\n%s", out)
	}
}

// §11 "local replace outside the analysis root": classified `local`, absolute
// path never emitted. replacewithheld ./cmd/app through Collect, where
// example.com/rwout is replaced => ../outside, a directory beside the analysis
// root. Its class and basis are asserted on the result, and the two human
// screens that name it, surface and `who`, are checked for every spelling of
// that directory and of the analysis root - the JSON document is held to the
// same by TestNoMachineLocalPathInADocument and TestDirectoryReplacementShapes.
func TestALocalReplaceOutsideTheRootIsLocalAndItsPathIsNeverRendered(t *testing.T) {
	res := collectTarget(t, "replacewithheld/app", []string{"./cmd/app"})
	var out *model.Module
	for i := range res.Modules {
		if res.Modules[i].Path == "example.com/rwout" {
			out = &res.Modules[i]
		}
	}
	if out == nil {
		t.Fatal("example.com/rwout is not a module of this graph")
	}
	if out.Ownership != model.Local || out.DecidedBy != model.ByReplaceLocal {
		t.Errorf("example.com/rwout = %s/%s, want local/replace-local", out.Ownership, out.DecidedBy)
	}
	// The result keeps the go.mod spelling, relative, for its own use; it is
	// marked outside the root, which is what output withholds it by.
	if out.Replace == nil || !out.Replace.External || out.Replace.RelDir != "" || filepath.IsAbs(out.Replace.Path) {
		t.Errorf("example.com/rwout replace = %+v, want a directory outside the root, no rel_dir, no absolute path", out.Replace)
	}

	root, err := filepath.Abs(filepath.Join("..", "collect", "testdata", "replacewithheld", "app"))
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(filepath.Dir(root), "outside")
	needles := []string{root, outside, "../outside", "replacewithheld"}
	for _, p := range []string{root, outside} {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			needles = append(needles, real)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" {
		needles = append(needles, home)
	}

	var surface, who bytes.Buffer
	mustSurface(t, &surface, res)
	if err := Who(&who, renderProducer, res, "example.com/rwout", model.SubjectModule); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]string{"surface": surface.String(), "who": who.String()} {
		if !strings.Contains(s, "example.com/rwout") {
			t.Fatalf("%s does not name example.com/rwout; it checks nothing:\n%s", name, s)
		}
		for _, n := range needles {
			if strings.Contains(s, n) {
				t.Errorf("%s carries %q:\n%s", name, n, s)
			}
		}
	}
	if !strings.Contains(surface.String(), "[replace -> a directory outside the analysis root]") {
		t.Errorf("surface does not say the replacement directory is withheld:\n%s", surface.String())
	}
	if !strings.Contains(flatten(who.String()), "classified `local`") {
		t.Errorf("who does not state the class:\n%s", who.String())
	}
}

// §11 "high-package / low-module root": the package ranking differs from the
// module ranking. rankflip ./cmd/app has two direct roots and no sharing.
// corp.example/many reaches four packages, all in its own module;
// corp.example/fanout reaches three, one in each of three modules. By
// packages lost many ranks above fanout (4 > 3); by modules fully removed
// fanout ranks above many (3 > 1), and by affected modules too, so the
// rankings differ under either of §3.5's module quantities. Each root's sets
// are asserted by membership, and nothing is retained, so REACH = LOST for
// both. Both orderings are read off one surface result. The screen, ordered
// by LOST first (§6.2), lists many first, against fanout's larger module
// figures and against path order, under which fanout sorts first.
func TestThePackageRankingDiffersFromTheModuleRanking(t *testing.T) {
	res := collectTarget(t, "rankflip", []string{"./cmd/app"})
	rep := res.Reported()
	if !rep.Complete {
		t.Fatalf("fixture drifted: attribution is incomplete on rankflip ./cmd/app")
	}
	byRoot := map[string]model.ImpactResult{}
	for _, im := range rep.Impact {
		byRoot[string(im.Root)] = im
	}
	const many, fanout = "corp.example/many", "corp.example/fanout"
	if len(byRoot) != 2 {
		t.Fatalf("direct roots = %v, want %s and %s", byRoot, many, fanout)
	}
	for _, w := range []struct {
		root          string
		lost, modules string // L_X, and its modules: both affected and fully removed
	}{
		{many, "corp.example/many corp.example/many/m2 corp.example/many/m3 corp.example/many/m4", "corp.example/many"},
		{fanout, "corp.example/fanout corp.example/s1 corp.example/s2", "corp.example/fanout corp.example/s1 corp.example/s2"},
	} {
		im, ok := byRoot[w.root]
		if !ok {
			t.Fatalf("%s is not a direct root", w.root)
		}
		for _, c := range []struct{ name, got, want string }{
			{"R_X", pkgs(im.ReachablePackages), w.lost},
			{"L_X", pkgs(im.LostPackages), w.lost},
			{"S_X^root", pkgs(im.RetainedByRoot), ""},
			{"S_X^local", pkgs(im.RetainedViaLocal), ""},
			{"affected modules", mods(im.AffectedModules()), w.modules},
			{"modules fully removed", mods(im.FullyRemovedModules()), w.modules},
		} {
			if c.got != c.want {
				t.Errorf("%s: %s = [%s], want [%s]", w.root, c.name, c.got, c.want)
			}
		}
	}

	rank := func(key func(model.ImpactResult) int) []string {
		roots := []string{many, fanout}
		sort.SliceStable(roots, func(i, j int) bool { return key(byRoot[roots[i]]) > key(byRoot[roots[j]]) })
		return roots
	}
	byPackages := rank(func(im model.ImpactResult) int { return len(im.LostPackages) })
	byFull := rank(func(im model.ImpactResult) int { return len(im.FullyRemovedModules()) })
	byAffected := rank(func(im model.ImpactResult) int { return len(im.AffectedModules()) })
	if strings.Join(byPackages, " ") != many+" "+fanout {
		t.Errorf("ranking by packages lost = %v, want many first", byPackages)
	}
	if strings.Join(byFull, " ") != fanout+" "+many || strings.Join(byAffected, " ") != fanout+" "+many {
		t.Errorf("rankings by modules fully removed %v and affected %v, want fanout first in both", byFull, byAffected)
	}

	var b bytes.Buffer
	mustSurface(t, &b, res)
	out := b.String()
	k := strings.Index(out, "DIRECT ROOT")
	if k < 0 {
		t.Fatalf("the surface screen has no root table:\n%s", out)
	}
	table := out[k:]
	if i, j := strings.Index(table, "\n"+many+" "), strings.Index(table, "\n"+fanout+" "); i < 0 || j < 0 || i > j {
		t.Errorf("the surface table does not list %s above %s:\n%s", many, fanout, out)
	}
}

func mods(ids []model.ModuleID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = string(id)
	}
	sort.Strings(s)
	return strings.Join(s, " ")
}
