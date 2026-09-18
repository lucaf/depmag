package ownership

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/lucaf/depmag/internal/model"
)

// Classification is the contract of ADR-0002 applied to one target's graph.
//
// Discovery established which file speaks. This is where the file is made to
// mean something, and it is the first point at which the graph is consulted:
// whether a rule matched anything is a property of the analysis, not of the
// file.

// The bases of a classification (spec §4.3, §8), named here so this package
// reads without the model prefix. Complete by construction: every module
// carries exactly one, so none is classified without a stated reason.
const (
	ByTarget          = model.ByTarget
	ByVersion         = model.ByVersion
	ByAssertion       = model.ByAssertion
	ByWorkspaceMember = model.ByWorkspaceMember
	ByReplaceLocal    = model.ByReplaceLocal
)

// The fatal findings of §4.6. Both are irreconcilable, and not for the same
// reason: the first is ambiguous, the second is false.
const (
	FindingBothClasses          = "matched-by-both-classes"
	FindingTargetOwningExternal = "target-owning-asserted-external"
)

// Input is what classification needs, and nothing more. It takes plain values
// rather than a collection result so that the contract can be exercised on a
// constructed graph: the semantics are about sets of modules and rules, not
// about how the Go command reported them.
type Input struct {
	// Modules are every module in this target's graph.
	Modules []model.Module

	// Packages are this target's packages. Exclusions are sets of packages, so
	// a module's packages that this analysis never reached are never counted.
	Packages []model.Package

	// Matched are the modules owning at least one package MATCHED by the
	// target, as opposed to merely reachable from it.
	Matched map[model.ModuleID]bool

	// Workspace reports whether a go.work is active. A main module in a
	// workspace that owns no matched package is a workspace member; §4.3.1
	// notes that in a workspace every member is Main, which is why membership
	// is read from Main and the workspace flag together rather than from Main
	// alone.
	Workspace bool

	// Rules are the declared assertions in canonical rule order: every
	// first_party pattern, then every external one.
	Rules []model.OwnershipRule
}

// Exclusion is how much an assertion removed from the external surface.
type Exclusion struct {
	Modules  int `json:"modules"`
	Packages int `json:"packages"`
}

// RuleExclusion is one rule's contribution.
//
// The per-rule sets are inclusive and may overlap: every rule that claims a
// module is credited with it, because choosing between them would be the
// precedence the contract declines to invent. They therefore do not sum, and
// only the distinct total may be compared with a surface count.
type RuleExclusion struct {
	Rule model.OwnershipRule `json:"rule"`
	Exclusion
}

// Classification is the result: the decided modules, the derived views, the
// findings, and what the assertions excluded.
type Classification struct {
	// Modules carry their own provenance, because the question is asked
	// module-first: why is this module classified this way. The other
	// direction is derived from the same data, never stored beside it.
	Modules []model.Module `json:"-"`

	// AppliedRules is a derived view: the declared rules that decided at least
	// one module, filtered from the declared list and so still in canonical
	// order.
	AppliedRules []model.OwnershipRule `json:"applied_rules"`

	// ExcludedByRule takes the name of the set §4.6 defines. The sets
	// themselves stay internal: what a reader can act on is the figure, and a
	// per-rule package list would invite exactly the summing the contract
	// forbids.
	ExcludedByRule []RuleExclusion `json:"excluded_by_rule"`
	ExcludedTotal  Exclusion       `json:"excluded_total"`

	// Findings is carried here for the caller, and emitted beside the
	// classification rather than inside it (§8).
	Findings model.ClassificationFindings `json:"-"`

	// sets is excluded_by_rule before it was reduced to figures. It is kept so
	// the contract can be asserted on membership: two wrong sets of the right
	// size satisfy every count, and the overlap case is where that hides.
	sets exclusionSets
}

// ExcludedPackages is the set behind ExcludedTotal.Packages: every package, by
// underlying path, that an assertion moved out of the external surface. Sorted.
//
// It is not emitted (§8: "The sets themselves are not emitted"). It exists so
// the distinct total can be checked by membership against a real graph, which
// a figure alone cannot be.
func (c *Classification) ExcludedPackages() []model.PackageID {
	out := make([]model.PackageID, 0, len(c.sets.allPkgs))
	for p := range c.sets.allPkgs {
		out = append(out, p)
	}
	model.SortIDs(out)
	return out
}

// decision is a module's default, before any assertion is applied.
type decision struct {
	basis model.Basis
	class model.OwnershipClass
}

// Finding is one fatal configuration problem.
type Finding struct {
	Module model.ModuleID
	Kind   string
	Rules  []model.OwnershipRule
}

// FatalFindings reports every fatal finding at once.
//
// Every one, rather than the first: a module matched by both classes and
// asserted external while target-owning produces two, and suppressing the
// second would mean fixing one to discover the other - two rounds where the
// information for one already existed.
type FatalFindings struct{ Findings []Finding }

func (e *FatalFindings) Error() string {
	var b strings.Builder
	b.WriteString("the ownership configuration cannot be applied to this target:")
	for _, f := range e.Findings {
		b.WriteString("\n  " + string(f.Module) + ": " + explain(f))
	}
	b.WriteString("\n\nno module is classified: a surface computed under a configuration " +
		"already judged unusable would be worse than none")
	return b.String()
}

// explain names every rule involved, in canonical order.
//
// Naming one per class would send the reader to fix a rule and rediscover the
// finding on the next run, which is the same waste as reporting one finding at
// a time.
func explain(f Finding) string {
	switch f.Kind {
	case FindingBothClasses:
		return fmt.Sprintf("matched by %s and by %s; there is no precedence rule to break the tie",
			describeRules(f.Rules, "first_party"), describeRules(f.Rules, "external"))
	case FindingTargetOwningExternal:
		return fmt.Sprintf("owns packages this target matched, and %s asserts it external; "+
			"no assertion makes that untrue", describeRules(f.Rules, "external"))
	}
	return f.Kind
}

func describeRules(rules []model.OwnershipRule, class string) string {
	var out []string
	for _, r := range rules {
		if r.Class == class {
			out = append(out, fmt.Sprintf("%s %q", r.Class, r.Pattern))
		}
	}
	if len(out) == 0 {
		return class
	}
	return strings.Join(out, ", ")
}

// ErrNoBasis reports a module that fits no row of §4.3.
//
// It is an error rather than a default, because DecidedBy is meant to be
// complete: choosing a value here would be inventing a classification basis
// the contract does not define.
var ErrNoBasis = errors.New("module fits no classification basis")

// Classify decides every module, then lets the assertions move what they may.
func Classify(in Input) (*Classification, error) {
	mods := append([]model.Module(nil), in.Modules...)
	sort.Slice(mods, func(i, j int) bool { return mods[i].Path < mods[j].Path })

	// The default first. An assertion may then move a module, but it may not
	// contradict a fact about this analysis, and deciding the default first is
	// what makes that check possible.
	defaults := make([]decision, len(mods))
	for i, m := range mods {
		basis, class, err := defaultBasis(m, in)
		if err != nil {
			return nil, err
		}
		defaults[i].basis, defaults[i].class = basis, class
	}

	// Which rules claim which module, in canonical order.
	claims := make([][]model.OwnershipRule, len(mods))
	for i, m := range mods {
		for _, r := range in.Rules {
			if MatchesPattern(r.Pattern, m.Path) {
				claims[i] = append(claims[i], r)
			}
		}
	}

	if fatal := fatalFindings(mods, defaults, claims); len(fatal) > 0 {
		return nil, &FatalFindings{Findings: fatal}
	}

	out := &Classification{
		Findings: model.ClassificationFindings{
			UnmatchedRules: []model.OwnershipRule{},
			Overlapping:    []model.OverlappingMatch{},
		},
		AppliedRules:   []model.OwnershipRule{},
		ExcludedByRule: []RuleExclusion{},
	}

	for i := range mods {
		m := mods[i]
		// Provenance is decided here and nowhere else. Classifying an already
		// classified module - which happens whenever a caller reclassifies the
		// same graph under different rules - must not inherit the previous
		// answer: Rules is non-empty exactly when DecidedBy is assertion, and
		// leaving stale rules beside a DecidedBy of version breaks that
		// invariant silently, in the direction of claiming an assertion that
		// no longer exists.
		m.Ownership, m.DecidedBy, m.Rules = defaults[i].class, defaults[i].basis, nil
		if rules := claims[i]; len(rules) > 0 {
			// An admitted assertion sets the basis even when the resulting
			// class equals the default: once a person has written a rule that
			// matches a module, that rule is why it is classified as it is.
			m.Ownership = classOf(rules[0].Class)
			m.DecidedBy = ByAssertion
			m.Rules = append([]model.OwnershipRule(nil), rules...)
			if len(rules) > 1 {
				out.Findings.Overlapping = append(out.Findings.Overlapping,
					model.OverlappingMatch{Module: m.ID, Rules: m.Rules})
			}
		}
		out.Modules = append(out.Modules, m)
	}

	// applied and unmatched partition the declared rules. Two states, not
	// three: a rule that matches a module applies to it whether or not another
	// rule matches it too.
	claimed := map[model.OwnershipRule]bool{}
	for i := range mods {
		for _, r := range claims[i] {
			claimed[r] = true
		}
	}
	for _, r := range in.Rules {
		if claimed[r] {
			out.AppliedRules = append(out.AppliedRules, r)
		} else {
			out.Findings.UnmatchedRules = append(out.Findings.UnmatchedRules, r)
		}
	}

	quantify(out, mods, defaults, claims, in.Packages)
	return out, nil
}

// defaultBasis applies §4.3 in the order the defaults are ranked:
//
//	target > replace-local > version > workspace-member
//
// target first, because owning a matched package is a fact about the analysis
// rather than an inference. replace-local before version, because the
// replacement is what supplies the code, so classifying by the version would
// describe a module the build does not use. workspace-member last, because a
// member owning matched packages is target.
func defaultBasis(m model.Module, in Input) (model.Basis, model.OwnershipClass, error) {
	switch {
	case in.Matched[m.ID]:
		return ByTarget, model.FirstParty, nil
	case m.Replace.IsLocal():
		return ByReplaceLocal, model.Local, nil
	case m.Version != "":
		return ByVersion, model.External, nil
	case in.Workspace && m.Main:
		return ByWorkspaceMember, model.Local, nil
	}
	return "", "", fmt.Errorf("%w: %s owns no matched package, has no version, "+
		"no local replacement and no workspace membership; the contract defines "+
		"no basis for it and this build will not invent one", ErrNoBasis, m.Path)
}

// fatalFindings collects every irreconcilable case before anything is
// classified. Irreconcilable, not undecidable: being matched by both classes
// is ambiguous, while a target-owning module asserted external is not
// ambiguous but false - one instruction, denying a fact of this analysis.
//
// Order: by module path ascending, then both-classes before target-owning,
// then rules in canonical order (§9.1.1). One module can produce both.
func fatalFindings(mods []model.Module, defaults []decision, claims [][]model.OwnershipRule) []Finding {
	var out []Finding
	for i, m := range mods {
		rules := claims[i]
		if len(rules) == 0 {
			continue
		}
		var hasFirst, hasExternal bool
		for _, r := range rules {
			switch r.Class {
			case "first_party":
				hasFirst = true
			case "external":
				hasExternal = true
			}
		}
		if hasFirst && hasExternal {
			out = append(out, Finding{Module: m.ID, Kind: FindingBothClasses, Rules: rules})
		}
		if defaults[i].basis == ByTarget && hasExternal {
			out = append(out, Finding{Module: m.ID, Kind: FindingTargetOwningExternal, Rules: rules})
		}
	}
	return out
}

// quantify computes what each assertion excluded, as sets.
//
// excluded_by_rule(r) is every package in this target's graph that belongs to
// a module matched by r, whose default class was external, and whose final
// class is first-party. Counting per rule and summing would produce the number
// the specification says is wrong, and the two agree whenever no rules
// overlap - the common case, and therefore the one where the bug survives.
// exclusionSets is excluded_by_rule as §4.6 defines it: sets, per rule, plus
// their union.
//
// It is separate from the counting so that a test can assert membership. Two
// wrong sets of the right size satisfy every count, and the overlap case is
// exactly where that mistake hides.
type exclusionSets struct {
	packages map[model.OwnershipRule]map[model.PackageID]bool
	modules  map[model.OwnershipRule]map[model.ModuleID]bool
	allPkgs  map[model.PackageID]bool
	allMods  map[model.ModuleID]bool
}

func excludedSets(mods []model.Module, decided []model.Module, defaults []decision,
	claims [][]model.OwnershipRule, packages []model.Package) exclusionSets {
	// Keyed by node ID. These sets are reported as counts, and a reported
	// count merges test variants by package path (§10.3) - but only "at the
	// reporting boundary and nowhere earlier" (§10.2), so the merge is
	// ReportByPath's, called by internal/collect's reporting view.
	//
	// Not projected under --tests=only. Projection would zero them on every
	// target: P_test_only holds external packages only (§10.1), and a package
	// here ends first-party (§4.6, the third clause of excluded_by_rule), so
	// the intersection is empty by definition, and six runs agree
	// (DEFECTS.md D6). Not projecting them is the owner's stated exception,
	// below the specification: if always-zero holds, not projecting them is
	// an exception with a stated reason.
	byModule := map[model.ModuleID][]model.PackageID{}
	for _, p := range packages {
		if p.Module != "" {
			byModule[p.Module] = append(byModule[p.Module], p.ID)
		}
	}

	sets := exclusionSets{
		packages: map[model.OwnershipRule]map[model.PackageID]bool{},
		modules:  map[model.OwnershipRule]map[model.ModuleID]bool{},
		allPkgs:  map[model.PackageID]bool{},
		allMods:  map[model.ModuleID]bool{},
	}

	for i, m := range mods {
		// Only a module that was in the external surface can leave it.
		// Promoting a local module removes nothing: local is already outside
		// the counts (§4.4).
		if defaults[i].class != model.External || decided[i].Ownership != model.FirstParty {
			continue
		}
		for _, r := range claims[i] {
			if sets.packages[r] == nil {
				sets.packages[r] = map[model.PackageID]bool{}
				sets.modules[r] = map[model.ModuleID]bool{}
			}
			sets.modules[r][m.ID] = true
			sets.allMods[m.ID] = true
			for _, p := range byModule[m.ID] {
				sets.packages[r][p] = true
				sets.allPkgs[p] = true
			}
		}
	}
	return sets
}

// quantify turns the sets into the figures the result carries. The sets stay
// internal: a per-rule package list in the output would invite the summing the
// contract forbids.
func quantify(out *Classification, mods []model.Module, defaults []decision,
	claims [][]model.OwnershipRule, packages []model.Package) {
	out.sets = excludedSets(mods, out.Modules, defaults, claims, packages)
	out.figures()
}

// figures reduces the exclusion sets to the figures the result carries, one
// row per applied rule in applied-rule order, and the distinct total.
func (c *Classification) figures() {
	c.ExcludedByRule = []RuleExclusion{}
	for _, r := range c.AppliedRules {
		c.ExcludedByRule = append(c.ExcludedByRule, RuleExclusion{
			Rule:      r,
			Exclusion: Exclusion{Modules: len(c.sets.modules[r]), Packages: len(c.sets.packages[r])},
		})
	}
	c.ExcludedTotal = Exclusion{Modules: len(c.sets.allMods), Packages: len(c.sets.allPkgs)}
}

// ReportByPath merges the exclusion sets by underlying package path (§10.3)
// and recomputes the figures from them. It is called at the reporting
// boundary, after classification: §10.2, "Merging happens at the reporting
// boundary and nowhere earlier". pathOf maps a package ID to its underlying
// path. Classifying and then reporting a graph with no test variant leaves
// every figure as Classify computed it.
func (c *Classification) ReportByPath(pathOf func(model.PackageID) model.PackageID) {
	merge := func(set map[model.PackageID]bool) map[model.PackageID]bool {
		out := make(map[model.PackageID]bool, len(set))
		for p := range set {
			out[pathOf(p)] = true
		}
		return out
	}
	for r, set := range c.sets.packages {
		c.sets.packages[r] = merge(set)
	}
	c.sets.allPkgs = merge(c.sets.allPkgs)
	c.figures()
}

func classOf(configClass string) model.OwnershipClass {
	if configClass == "first_party" {
		return model.FirstParty
	}
	return model.External
}

// MatchesPattern applies the language of §4.6: an exact module path, or a
// terminal prefix with one trailing /* which matches the prefix itself or the
// prefix followed by a path separator. It never matches mid-element.
//
// Exported for internal/report, whose §5.2 grouping matches `golang.org/x/*`
// by this same rule.
func MatchesPattern(pattern, modulePath string) bool {
	prefix, ok := strings.CutSuffix(pattern, "/*")
	if !ok {
		return pattern == modulePath
	}
	return modulePath == prefix || strings.HasPrefix(modulePath, prefix+"/")
}

// asFatal is the errors.As shape the tests use, kept here so the assertion
// reads the same way in every fixture.
func asFatal(err error, target **FatalFindings) bool { return errors.As(err, target) }
