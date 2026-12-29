package report

import (
	"bytes"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
)

func whoOut(t *testing.T, dir, subject, kind string, patterns ...string) string {
	t.Helper()
	var b bytes.Buffer
	if err := Who(&b, renderProducer, collectTarget(t, dir, patterns), subject, kind); err != nil {
		t.Fatalf("who %s in %s: %v", subject, dir, err)
	}
	return b.String()
}

// The five removal-condition sentences the reporter can print without
// --all-paths, which adds severalPaths' own. Without it, exactly one appears
// on every `who` screen of an external subject, as §6.4 requires.
const (
	condQualified = "Eliminating the listed root paths is necessary but may not be sufficient."
	condNoOwner   = "No direct root owns this subject, so cutting the direct-root entry edges alone cannot remove it."
	condShared    = "No single root is sufficient."
	condSole      = "Under the current graph, every path from"
	// Where some origin is not a `local` module (§4.8, ADR-0016).
	condNotSufficient = "Eliminating the listed root paths is necessary but not sufficient: every path " +
		"through the origins above must be eliminated as well."
)

var conditions = []string{condQualified, condNotSufficient, condNoOwner, condShared, condSole}

// TestWhoScreensTakeTheSpecsShapes pins §6.4's shared and sole-owned shapes
// and §4.8's qualified one, in the specification's words, on the fixtures
// whose results internal/collect's who_test.go pins.
//
// The shared case is §11.4's fixture, and pins its "removal condition: no
// single path elimination removes Y" as the words a user reads, together with
// "Y reachable packages: 2 (A reaches 1, B reaches 1)" as the distinct total
// shown alongside the per-owner counts.
func TestWhoScreensTakeTheSpecsShapes(t *testing.T) {
	for _, c := range []struct {
		name, dir, subject, kind string
		want, absent             []string
	}{
		{"shared, §11.4", "sharedmodule", "corp.example/y", "",
			[]string{
				"Subject module corp.example/y",
				"Reachable packages in this module 2",
				"corp.example/a reaches 1 package in this module",
				"corp.example/b reaches 1 package in this module",
				"Per-owner counts overlap: the subject has 2 reachable packages in total.",
				"shared by 2 direct roots",
				"No single root is sufficient. Under the current graph, all paths from these " +
					"direct roots to corp.example/y must be eliminated before the module becomes " +
					"unreachable from ./cmd/app.",
			},
			[]string{"INCOMPLETE", condQualified, condSole}},
		{"sole-owned package", "sharedmodule", "corp.example/y/p1", "",
			[]string{
				"Subject package corp.example/y/p1",
				"sole owner: corp.example/a (ownership cardinality 1)",
				"Under the current graph, every path from corp.example/a to this package must be " +
					"eliminated before it becomes unreachable from the selected target.",
				"shortest path: corp.example/a -> corp.example/y/p1",
			},
			[]string{"INCOMPLETE", "Per-owner counts overlap", condShared}},
		{"shared and incomplete, §4.8", "whoincomplete/app", "corp.example/y", "",
			[]string{
				"shared by 2 direct roots",
				"INCOMPLETE — at least one path to this subject passes through an unresolved " +
					"local boundary (example.com/wi/tools)",
				condQualified,
				"Resolve ownership of example.com/wi/tools to determine the full condition.",
				// The distinct total is below the sum of the counts here: 1 + 2 vs 2.
				"corp.example/a reaches 1 package in this module",
				"corp.example/b reaches 2 packages in this module",
				"the subject has 2 reachable packages in total",
			},
			// §4.8: a condition must not read as complete when an unresolved
			// path exists - neither of the complete shapes may appear.
			[]string{condShared, condSole}},
		{"no owner", "ownerless/app", "corp.example/e/sub", "",
			[]string{"no direct-root owner", "INCOMPLETE", condNoOwner,
				"Resolve ownership of example.com/ol/tools to determine the removal condition."},
			[]string{condShared, condSole, condQualified}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out := flatten(whoOut(t, c.dir, c.subject, c.kind, "./cmd/app"))
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %q:\n%s", w, out)
				}
			}
			for _, a := range c.absent {
				if strings.Contains(out, a) {
					t.Errorf("must not contain %q:\n%s", a, out)
				}
			}
		})
	}
}

// TestWhoAnswersANonExternalSubjectWithoutANumber is the owner's decision on
// a reachable subject that is not external (PENDING-DECISIONS O4, reversing
// the exit-2 refusal): §6.4's rules 1 and 2 match a reachable subject of any
// class, so `who` answers. The answer says the subject IS reachable, names its
// class as classification decided it, and says that `who` answers which
// third-party dependencies keep something reachable, which is not a question
// about this subject. It prints no number about the subject - no owner count,
// no package count, no zero - and none of the ownership screen's blocks.
//
// localboundary supplies a `local` module and package and a first-party module
// and package. The standard-library wording is also rendered here from a
// constructed SubjectError, as a unit check of the renderer alone; the real
// path is cmd/depmag's TestWhoAnswersANonExternalSubjectEndToEnd, on dupimport
// under --tests=include, whose target reaches `testing`.
func TestWhoAnswersANonExternalSubjectWithoutANumber(t *testing.T) {
	res := collectTarget(t, "localboundary/app", []string{"./cmd/app"})
	for _, c := range []struct{ subject, kind, what string }{
		{"example.com/lb/tools", model.SubjectModule,
			"it is a module of this target's graph, classified `local`"},
		{"example.com/lb/tools", model.SubjectPackage,
			"it is a package of this target's graph, in a module classified `local`"},
		{"example.com/lb/app", model.SubjectModule,
			"it is a module of this target's graph, classified `first-party`"},
		{"example.com/lb/app/cmd/app", "",
			"it is a package of this target's graph, in a module classified `first-party`"},
	} {
		var b bytes.Buffer
		if err := Who(&b, renderProducer, res, c.subject, c.kind); err != nil {
			t.Fatalf("%s (kind %q): %v", c.subject, c.kind, err)
		}
		checkNotThirdParty(t, c.subject, b.String(),
			"Yes, "+c.subject+" is reachable from ./app/cmd/app: "+c.what+".")
	}

	var b bytes.Buffer
	notThirdParty(&b, renderProducer, res, &reach.SubjectError{
		Reason: reach.SubjectNotExternal, Subject: "fmt", Kind: model.SubjectPackage,
	})
	checkNotThirdParty(t, "fmt", b.String(),
		"Yes, fmt is reachable from ./app/cmd/app: it is a standard-library package, which belongs to no module.")
}

// checkNotThirdParty holds a non-external subject's answer to what O4 now
// requires. Every digit after the Subject heading is a failure, to the end of
// the screen, except in the two lines that identify the configuration in
// effect (its digest and its declared rule count): the build context above
// the heading and those lines carry the result's identity, and nothing else
// may read as a measurement.
//
// A subject whose expected first sentence names a `local` class has ownership
// that is not established (§2.3), and its answer neither calls it third-party
// code nor not third-party code: it is not external, and `who` reports owners
// only for the external surface (DEFECTS.md D19). Every other subject keeps
// the third-party sentence. The rider after that sentence, on a screen with no
// `local` reading, is §4.8's rule that owner sets are defined for reachable
// external packages and for no others; two of cmd/depmag's recorded outputs
// hold it, whobaseline/16.text.stdout and heuristiccues/B4.stdout.
func checkNotThirdParty(t *testing.T, subject, out, first string) {
	t.Helper()
	got := flatten(out)
	local := strings.Contains(first, "`local`")
	wants := []string{
		first,
		"`who` answers which third-party dependencies keep something reachable",
		"DepMag does not answer which of your packages import your own code, a `local` module or the standard library.",
	}
	wrongs := []string{"not found", "no match", "no direct-root owner", "sole owner",
		"shared by", "INCOMPLETE", "none", "The analysis itself completed"}
	heading, otherHeading := "Reachable, and not third-party code", "Reachable, and not external"
	if local {
		heading, otherHeading = otherHeading, heading
		wants = append(wants, "This subject is not external, so that question is not about it.",
			"`who` reports direct-root owners only for subjects in the target's external surface.")
		wrongs = append(wrongs, "not third-party code", "defined only for third-party code")
	} else {
		wants = append(wants, "This subject is not third-party code, so that question is not about it.")
		wrongs = append(wrongs, "This subject is not external",
			"`who` reports direct-root owners only for subjects in the target's external surface.")
	}
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("%s: answer missing %q:\n%s", subject, want, out)
		}
	}
	if !slices.Contains(screenHeadings(out), heading) || slices.Contains(screenHeadings(out), otherHeading) {
		t.Errorf("%s: the answer's heading is not %q:\n%s", subject, heading, out)
	}
	for _, wrong := range wrongs {
		if strings.Contains(got, wrong) {
			t.Errorf("%s: a non-external subject's answer says %q:\n%s", subject, wrong, out)
		}
	}
	// Heading membership rather than a list of forbidden names: an UNINDENTED
	// block outside the set fails here whatever it is called, which is how a
	// listing under a heading that avoids the word "owner" is caught. An
	// indented one is not a heading, so this check does not see it; what the
	// substring list above catches of it is exact-case and short of
	// cmd/depmag's owner-shape patterns. DEFECTS.md D6 records the difference
	// and what passes both. The set is measured, at `b997118`, on every
	// non-external screen this suite renders.
	for _, h := range screenHeadings(out) {
		if !slices.Contains(nonExternalHeadings, h) {
			t.Errorf("%s: heading %q is not one this answer may print, %q:\n%s",
				subject, h, nonExternalHeadings, out)
		}
	}
	if lines := numberedLines(out, subject); len(lines) > 0 {
		t.Errorf("%s: the answer prints a number on %q:\n%s", subject, lines, out)
	}
}

// nonExternalHeadings are the block headings a non-external answer prints:
// its unindented, non-empty lines after the title. The configuration and
// findings blocks are indented and are not headings.
//
// The fourth and fifth are alternatives: the fifth is a subject's with a
// `local` reading (DEFECTS.md D19), and checkNotThirdParty holds which one a
// screen prints.
var nonExternalHeadings = []string{"Target", "Build context", "Subject",
	"Reachable, and not third-party code", "Reachable, and not external",
	"Not a question about this subject"}

func screenHeadings(out string) []string {
	var hs []string
	for i, l := range strings.Split(out, "\n") {
		if i == 0 || l == "" || l[0] == ' ' {
			continue
		}
		hs = append(hs, strings.TrimSpace(l))
	}
	return hs
}

// numberedLines returns every line after the Subject heading that carries a
// digit, other than the subject's own name and the configuration's digest and
// declared rule count.
func numberedLines(out, subject string) []string {
	i := strings.Index(out, "\nSubject\n")
	if i < 0 {
		return []string{"(no Subject heading)"}
	}
	var bad []string
	for _, l := range strings.Split(out[i:], "\n") {
		f := strings.Fields(l)
		if len(f) > 0 && (f[0] == "digest:" || (f[0] == "declares:" && len(f) == 3 && f[2] == "rule(s)")) {
			continue
		}
		if strings.ContainsAny(strings.ReplaceAll(l, subject, ""), "0123456789") {
			bad = append(bad, l)
		}
	}
	return bad
}

// TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions extends the
// no-number rule to the two contexts that add blocks to other screens:
// --tests=only, where the ownership screen labels projected counts, and an
// ownership configuration whose assertion applied, where the other screens
// print what the assertion excluded. testmodes' assert-x.json asserts
// corp.example/x first-party, so the subject is first-party by assertion and
// the exclusion figure it caused ("1 module, 1 package excluded" on surface)
// must not appear here.
func TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions(t *testing.T) {
	for _, c := range []struct {
		dir, pattern, tests, config, subject, kind, what string
	}{
		{"testmodes", "./...", "only", "", "example.com/tm/app", model.SubjectPackage,
			"it is a package of this target's graph, in a module classified `first-party`"},
		{"dupimport", "./cmd/app", "only", "", "testing", model.SubjectPackage,
			"it is a standard-library package, which belongs to no module"},
		{"testmodes", "./...", "only", "assert-x.json", "corp.example/x", model.SubjectModule,
			"it is a module of this target's graph, classified `first-party`"},
		{"testmodes", "./...", "include", "assert-x.json", "corp.example/x", model.SubjectPackage,
			"it is a package of this target's graph, in a module classified `first-party`"},
	} {
		label := c.dir + " --tests=" + c.tests + " " + c.config + " " + c.subject
		abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata", c.dir))
		if err != nil {
			t.Fatal(err)
		}
		opt := collect.Options{Dir: abs, Patterns: []string{c.pattern}, Flags: buildctx.Flags{Tests: c.tests}}
		if c.config != "" {
			opt.Config = filepath.Join(abs, c.config)
		}
		res, err := collect.Collect(opt)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if c.config != "" && (res.Classification == nil || len(res.Classification.AppliedRules) == 0 ||
			res.Classification.ExcludedTotal.Packages == 0) {
			t.Fatalf("fixture drifted: %s applies no assertion that excludes a package", label)
		}
		var b bytes.Buffer
		if err := Who(&b, renderProducer, res, c.subject, c.kind); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		checkNotThirdParty(t, c.subject, b.String(),
			"Yes, "+c.subject+" is reachable from "+c.pattern+": "+c.what+".")
		if c.config != "" && !strings.Contains(b.String(), "ownership configuration selected: "+c.config) {
			t.Errorf("%s: the configuration in effect is not shown:\n%s", label, b.String())
		}
	}
}

// TestWhoNamesImpactForADirectRootSubject: when the subject is itself a direct
// root, or a package of one, the answer names `depmag impact T S` and its
// Direct import edges block as where to see which of the target's own
// packages import it. A subject that is not a root gets no such note.
func TestWhoNamesImpactForADirectRootSubject(t *testing.T) {
	for _, c := range []struct {
		dir, target, subject, kind string
		mod, first                 string // both "" when no note is expected
	}{
		{"sharedmodule", "./cmd/app", "corp.example/a", model.SubjectModule, "corp.example/a",
			"corp.example/a is itself a direct root of ./cmd/app."},
		{"sharedmodule", "./cmd/app", "corp.example/a", model.SubjectPackage, "corp.example/a",
			"This package's module, corp.example/a, is itself a direct root of ./cmd/app."},
		// The package's path differs from its module's, so only here does the
		// package-to-module lookup decide which module the note names; on the
		// two cases above the subject string would give the same answer.
		// vendorplain's cmd/v imports corp.example/auth/jwt, a package of the
		// direct root corp.example/auth.
		{"vendorplain", "./cmd/v", "corp.example/auth/jwt", "", "corp.example/auth",
			"This package's module, corp.example/auth, is itself a direct root of ./cmd/v."},
		{"sharedmodule", "./cmd/app", "corp.example/y", "", "", ""},
		{"sharedmodule", "./cmd/app", "corp.example/y/p1", "", "", ""},
	} {
		out := flatten(whoOut(t, c.dir, c.subject, c.kind, c.target))
		if c.mod == "" {
			if strings.Contains(out, "depmag impact") || strings.Contains(out, "Direct root ") {
				t.Errorf("who %s names impact for a subject that is not a direct root:\n%s", c.subject, out)
			}
			continue
		}
		for _, want := range []string{
			"Direct root " + c.first,
			"depmag impact --goos=",
			c.target + " " + c.mod + " " + CommandCaveat +
				" Its Direct import edges block lists up to ten of those imports and says how many more there are.",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("who --%s %s in %s: missing %q:\n%s", c.kind, c.subject, c.dir, want, out)
			}
		}
	}
}

// whoSubjects is every subject `who` can answer on a target: each reachable
// external module, named with --module, and each reachable external package
// path, named with --package. The reachable external packages are exactly
// owners(p) ∪ ownerless - the external projection of Reachable(T, G).
func whoSubjects(r *collect.Result) [][2]string {
	moduleOf, pathOf := map[model.PackageID]model.ModuleID{}, map[model.PackageID]string{}
	for _, p := range r.Packages {
		moduleOf[p.ID], pathOf[p.ID] = p.Module, p.Path
	}
	set := map[[2]string]bool{}
	add := func(p model.PackageID) {
		set[[2]string{model.SubjectModule, string(moduleOf[p])}] = true
		set[[2]string{model.SubjectPackage, pathOf[p]}] = true
	}
	a := r.Attribution()
	for p := range a.Owners {
		add(p)
	}
	for _, p := range a.OwnerlessPackages {
		add(p)
	}
	out := make([][2]string, 0, len(set))
	for q := range set {
		out = append(out, q)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

func whoScreens(t *testing.T) []screen {
	t.Helper()
	var out []screen
	for _, s := range screens(t) {
		if s.who != nil {
			out = append(out, s)
		}
	}
	if len(out) < 40 {
		t.Fatalf("only %d `who` screens across the matrix; the properties below are being "+
			"checked on almost nothing", len(out))
	}
	return out
}

// TestEveryWhoScreenStatesItsRemovalCondition is §6.4's "Removal condition is
// mandatory", over every subject of every target in the matrix, together with
// §4.8's rule for which condition: the qualified form exactly when some path
// to the subject is not root-owned.
func TestEveryWhoScreenStatesItsRemovalCondition(t *testing.T) {
	shapes := map[string]int{}
	for _, s := range whoScreens(t) {
		out := flatten(s.out)
		if !strings.Contains(out, "Removal condition") {
			t.Errorf("%s: no removal condition (§6.4):\n%s", s.name, s.out)
		}
		var found []string
		for _, c := range conditions {
			if strings.Contains(out, c) {
				found = append(found, c)
			}
		}
		if len(found) != 1 {
			t.Errorf("%s: %d removal-condition sentences %v, want exactly one:\n%s",
				s.name, len(found), found, s.out)
			continue
		}
		o := s.who
		want := condSole
		switch {
		case !o.Complete && len(o.Owners) == 0:
			want = condNoOwner
		case !o.Complete:
			want = condQualified
		case o.RequiresAllOwnershipPaths:
			want = condShared
		}
		if found[0] != want {
			t.Errorf("%s: condition %q, want %q (complete %v, %d owners):\n%s",
				s.name, found[0], want, o.Complete, len(o.Owners), s.out)
		}
		if strings.Contains(out, "INCOMPLETE") == o.Complete {
			t.Errorf("%s: INCOMPLETE shown = %v with Complete = %v (§4.8)", s.name, !o.Complete, o.Complete)
		}
		for _, b := range o.UnresolvedBoundaries {
			if !strings.Contains(out, string(b)) {
				t.Errorf("%s: boundary %s is not named (§4.8)", s.name, b)
			}
		}
		shapes[want]++
	}
	for _, c := range conditions {
		// No fixture gives an origin that is not a `local` module without an overlay:
		// cmd/depmag's origins_test.go holds the screens that say "necessary
		// but not sufficient", F3, F8 and F24 of ADR-0016.
		if c == condNotSufficient {
			continue
		}
		if shapes[c] == 0 {
			t.Errorf("no `who` screen in the matrix takes the shape %q; that branch is unmeasured", c)
		}
	}
}

// unownedReach is Reachable(T, G) with EVERY direct root's entry edges cut,
// computed here over Result.Packages rather than by internal/reach. A subject
// package in it is reachable along a path no root controls, so eliminating
// every root path would not remove it.
func unownedReach(r *collect.Result) map[model.PackageID]bool {
	cut := map[model.Edge]bool{}
	for _, d := range r.DirectRoots() {
		for _, e := range d.EntryEdges {
			cut[e] = true
		}
	}
	edges := map[model.PackageID][]model.PackageID{}
	for _, p := range r.Packages {
		edges[p.ID] = p.Imports
	}
	seen := map[model.PackageID]bool{}
	stack := append([]model.PackageID(nil), r.MatchedPackages...)
	for _, s := range stack {
		seen[s] = true
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, q := range edges[p] {
			if cut[model.Edge{From: p, To: q}] || seen[q] {
				continue
			}
			seen[q] = true
			stack = append(stack, q)
		}
	}
	return seen
}

// TestWhoCompletenessMatchesCuttingEveryEntryEdge checks §8.2's Complete
// against a second, independent definition over the whole matrix: a subject
// is complete iff none of its packages is reachable once every direct root's
// entry edges are cut. internal/reach computes it by frontier-stopping walks
// from where F0 is left without an entry edge; this recomputes it by plain
// reachability over the collection's own import lists.
//
// It also asserts the matrix contains the case §8.2's own fields exist for -
// a subject with a root owner, incomplete, on a target whose Attribution is
// complete - or the agreement above could hold on a matrix where §8.2's pair
// and Attribution's never differ.
func TestWhoCompletenessMatchesCuttingEveryEntryEdge(t *testing.T) {
	trap := 0
	for _, s := range whoScreens(t) {
		unowned := unownedReach(s.res)
		reachable := false
		for _, p := range s.who.DistinctPackages {
			if unowned[p] {
				reachable = true
			}
		}
		if s.who.Complete == reachable {
			t.Errorf("%s: Complete = %v, but a subject package %s reachable with every entry edge cut",
				s.name, s.who.Complete, map[bool]string{true: "is", false: "is not"}[reachable])
		}
		if !s.who.Complete && len(s.who.Owners) > 0 && s.res.Attribution().Complete &&
			len(s.res.Attribution().UnresolvedLocalBoundaries) == 0 {
			trap++
		}
	}
	if trap == 0 {
		t.Error("no subject in the matrix has a root owner and an unowned path on a target whose " +
			"Attribution is complete; whoincomplete, localboundary and mixedreading supply it")
	}
}

// TestWhoOwnersAreTheRootsWhoseReachMeetsTheSubject: each owner and its count
// against the per-root R_X that step 6 stores, and §6.4's overlap rule on the
// screen - the distinct total is printed, and the overlap sentence appears
// exactly where there is more than one count to add up.
func TestWhoOwnersAreTheRootsWhoseReachMeetsTheSubject(t *testing.T) {
	overlapping := 0
	for _, s := range whoScreens(t) {
		subject := map[model.PackageID]bool{}
		for _, p := range s.who.DistinctPackages {
			subject[p] = true
		}
		want := map[model.ModuleID]int{}
		for _, r := range s.res.Attribution().Roots {
			for _, p := range r.ReachablePackages {
				if subject[p] {
					want[r.Module]++
				}
			}
		}
		got := map[model.ModuleID]int{}
		sum := 0
		for _, o := range s.who.Owners {
			got[o.Root] = o.SubjectPackagesReached
			sum += o.SubjectPackagesReached
		}
		if len(got) != len(want) {
			t.Errorf("%s: owners %v, want %v", s.name, got, want)
		}
		for m, n := range want {
			if got[m] != n {
				t.Errorf("%s: %s reaches %d subject packages, R_X says %d", s.name, m, got[m], n)
			}
		}
		out := flatten(s.out)
		if !strings.Contains(out, "Reachable packages") {
			t.Errorf("%s: no distinct total on the screen (§6.4)", s.name)
		}
		if strings.Contains(out, "Per-owner counts overlap") != (len(s.who.Owners) >= 2) {
			t.Errorf("%s: overlap sentence shown with %d owners", s.name, len(s.who.Owners))
		}
		if sum > len(s.who.DistinctPackages) {
			overlapping++
		}
	}
	if overlapping == 0 {
		t.Error("no `who` subject in the matrix has per-owner counts summing past its distinct " +
			"total, so §6.4's overlap rule is unmeasured")
	}
}
