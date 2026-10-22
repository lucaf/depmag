package main

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

// The derived figures are computed from the base tables alone, so that a
// reader with the committed tables and no archive can recompute them, and
// `make check` does (TestCommittedRecordFollowsFromCommittedTables).
// Reused from candidate/corpus-report at e6793a69 after inspection.
//
// The method is §14.2 and §14.4 as ADR-0005 fixed them, nothing added:
//
//   - the repository is the unit: one rate per repository, "the pooled ratio
//     over its admitted targets", never a mean or median of target rates;
//   - a repository with no roots has rate N/A, stays listed, and is left
//     out of the median's denominator only;
//   - the band is read off the median over the admitted application
//     repositories with a defined rate; the pooled root-level rate is
//     reported beside it, and a disagreement across a band boundary is a
//     finding;
//   - sensitivity is leave-one-repository-out within each figure's own
//     stratum, N/A below four repositories for which the quantity is
//     defined (§14.2), with that number;
//   - a group smaller than four repositories is descriptive (§14.4), and
//     its bands are labelled so;
//   - class C is reported apart from the applications.
//
// The repository is accounted over every target the runner admitted, not
// over the targets the command could validate: a rate is computed only
// where every admitted target of the repository is validated, and is
// otherwise unavailable with the targets that are not; the boolean is
// changed where a validated comparison is changed, unchanged only where
// every admitted target has a validated unchanged comparison, and
// otherwise unscored, naming each target and what it lacks. A target whose
// admission is undetermined is in neither population, and prevents what
// would need it: the rate, a homogeneous configuration presence and an
// unchanged boolean, never a changed one another target establishes.
//
// Configured and unconfigured repositories are each reported as their own
// stratum beside the application set. Whether one figure may combine them is
// open; CORPUS-RESULTS.md reports every combined figure under both readings
// and resolves neither.

// Derived is everything computed from the base tables.
type Derived struct {
	Repos       []RepoResult
	Strata      []StratumResult
	Sensitivity []LOORow
	Criteria    []CriterionRow
}

type RepoResult struct {
	Repository, Class, Stratum, Composition, Origin string
	Configured, Configs                             string
	// Admitted counts the targets the runner admitted; Validated, those
	// whose surface the command validated, which alone are summed.
	Admitted, Validated, Preflight, ZeroRoot int
	Roots, CoOwned, LocalOnly, NotRetained   int
	Rate                                     *Frac // nil: RateWhy says why
	RateWhy                                  string
	// ConfigUnknown names the admitted targets whose configuration use is
	// not established by validated evidence, and the targets whose
	// admission is undetermined; any makes the repository unknown, or,
	// where its established targets are already of both kinds, mixed with
	// these named beside it (neitherReason).
	ConfigUnknown []string
	// Undetermined names the targets whose admission is undetermined
	// (AdmittedTarget.Undetermined), counted in no admitted figure. A
	// repository with these and no admitted target is a member of no
	// stratum and is named beside each one of its registered population.
	Undetermined []string
	Scoping      string
	// ScopingTargets counts the repository's runner-admitted targets the
	// boolean is read over, validated or not and with a comparison row or
	// without one (repositories.tsv targets_compared, a name that does not
	// mean each was compared); an unscored boolean's reason names each that
	// lacks a scored comparison, and a changed one, which one validated
	// changed comparison establishes, names none. ScopingScored counts those
	// with a validated scored comparison, ScopingChanged those changed: the
	// boolean is changed exactly where ScopingChanged is at least one. A target whose admission is
	// undetermined is in none of them. All three are 0 where the boolean is
	// not read (a §14.5 exception, class C), which is no measured zero.
	ScopingChanged, ScopingScored, ScopingTargets int
	RatioDefined, RatioUndefined                  int
	RatioUndefinedWhy                             string
	RatioMedian                                   *big.Rat
	// RatioMedianMiddle is the target ratio or ratios the median is read
	// from.
	RatioMedianMiddle  string
	RatioMin, RatioMax *Frac
	RatioSummary       string
}

type StratumResult struct {
	Name, Kind    string
	Configuration string
	// Layout is the configuration label's kind (stratumDef.layout).
	Layout string
	// AdmittedRepos and AdmittedTargets are the stratum's repositories with
	// an admitted target and those targets; PreflightRepos and
	// PreflightTargets are the preflight-passing repositories and patterns
	// of Reference, the registration-defined population it is drawn from
	// (stratumDef.reference). ADR-0005, point 4: "Every denominator states
	// the admitted count beside the preflight-passing count."
	AdmittedRepos, AdmittedTargets   int
	Reference                        string
	PreflightRepos, PreflightTargets int
	// Undetermined names the repositories of Reference whose only targets'
	// admission is undetermined: members of no stratum, named beside it.
	Undetermined       []string
	Members            []string
	Defined, Undefined []string
	Median             *big.Rat
	// MedianMiddle is the repository rate or rates the median is read from.
	MedianMiddle             string
	Pooled                   *Frac
	MedianBand, PooledBand   string
	Disagreement             string
	Sensitivity              string
	LOOMedianLo, LOOMedianHi *big.Rat
	LOOPooledLo, LOOPooledHi *big.Rat
	LOOMedianBands           string
	LOOPooledBands           string
	// Descriptive is §14.4's "Groups smaller than four repositories are
	// descriptive": the group's bands describe it and support no reading
	// beyond it.
	Descriptive bool
}

type LOORow struct {
	Stratum, LeftOut string
	Median           *big.Rat
	MedianMiddle     string
	Pooled           *Frac
}

type CriterionRow struct {
	Stratum, Criterion, Denominator, Excluded, Measured string
}

// AdmittedTarget is one target the runner admitted, validated or not, or
// one whose admission is undetermined (Undetermined).
type AdmittedTarget struct {
	Target, Repository string
	// Configured is "true" or "false" where validated evidence establishes
	// the target's configuration use (membership.tsv, configured), and "-"
	// where it does not; never the runner's admission observation alone.
	Configured string
	// Why is why the target's surface is not an input, "" where it is.
	Why string
	// Undetermined marks a target whose admission is undetermined
	// (membership.tsv admission_state): whether the runner admitted it is
	// not established, so it is not counted admitted, and nothing that
	// would need it is computed for its repository.
	Undetermined bool
}

// deriveBase derives from the base tables as written and read back: the
// admitted population is membership.tsv's, the validated one targets.tsv's.
func deriveBase(b *Base) (*Derived, error) {
	counted := map[string]bool{}
	for _, t := range b.Targets {
		counted[t.Target] = true
	}
	var admitted []AdmittedTarget
	for _, m := range b.Membership {
		// A row outside the reporting sample, by its collection disposition
		// and the manifest (outsideSample), is in no population, whatever
		// admission records name it.
		if outsideSample(m.Disposition, m.InManifest) {
			continue
		}
		if m.AdmissionState == "undetermined" {
			admitted = append(admitted, AdmittedTarget{Target: m.Target, Repository: m.Repository, Configured: "-", Why: "admission undetermined", Undetermined: true})
			continue
		}
		if m.AdmissionState != "admitted" {
			continue
		}
		a := AdmittedTarget{Target: m.Target, Repository: m.Repository, Configured: m.Configured}
		if !counted[m.Target] {
			a.Why = strings.TrimPrefix(m.Accounting, "not counted: ")
		}
		admitted = append(admitted, a)
	}
	return deriveWith(b.Registration, admitted, b.Targets, b.Comparisons)
}

// derive derives from targets every one of which is admitted and
// validated.
func derive(meta []RepoMeta, targets []TargetRow, comps []ComparisonRow) (*Derived, error) {
	var admitted []AdmittedTarget
	for _, t := range targets {
		admitted = append(admitted, AdmittedTarget{Target: t.Target, Repository: t.Repository, Configured: strconv.FormatBool(t.Configured)})
	}
	return deriveWith(meta, admitted, targets, comps)
}

// deriveWith computes the repository results, the strata, sensitivity and
// the measured criteria.
func deriveWith(meta []RepoMeta, admitted []AdmittedTarget, targets []TargetRow, comps []ComparisonRow) (*Derived, error) {
	byRepo := map[string][]TargetRow{}
	for _, t := range targets {
		if !t.OwnershipComplete {
			// §14.1: "Targets with `ownership_complete == false` are
			// excluded from the statistic"; none is admitted (§14.4).
			return nil, refuse("derive-ownership", "incomplete", "%s is admitted with incomplete ownership", t.Target)
		}
		byRepo[t.Repository] = append(byRepo[t.Repository], t)
	}
	admittedBy := map[string][]AdmittedTarget{}
	for _, a := range admitted {
		admittedBy[a.Repository] = append(admittedBy[a.Repository], a)
	}
	compBy := map[string][]ComparisonRow{}
	for _, c := range comps {
		compBy[c.Repository] = append(compBy[c.Repository], c)
	}
	d := &Derived{}
	for _, m := range meta {
		r := RepoResult{Repository: m.Repository, Class: m.Class, Composition: m.Composition, Origin: m.Origin,
			Preflight: m.Preflight, Stratum: "application"}
		if m.Class == "C" {
			r.Stratum = "library_aggregate"
		}
		cfg := map[string]bool{}
		for _, t := range byRepo[m.Repository] {
			r.Validated++
			r.Roots += t.Roots
			r.CoOwned += t.ThroughAnotherRoot
			r.LocalOnly += t.LocalOnly
			r.NotRetained += t.NotRetained
			if t.Roots == 0 {
				r.ZeroRoot++
			}
			cfg[t.Config] = true
		}
		r.Configs = strings.Join(sortedSet(cfg), ",")
		configured := map[string]bool{}
		var unvalidated []string
		for _, a := range admittedBy[m.Repository] {
			if a.Undetermined {
				r.Undetermined = append(r.Undetermined, a.Target)
				r.ConfigUnknown = append(r.ConfigUnknown, a.Target)
				continue
			}
			r.Admitted++
			configured[a.Configured] = true
			if a.Configured != "true" && a.Configured != "false" {
				r.ConfigUnknown = append(r.ConfigUnknown, a.Target)
			}
			if a.Why != "" {
				unvalidated = append(unvalidated, a.Target)
			}
		}
		// A repository is configured or unconfigured by every target the
		// runner admitted in it; one with both is mixed, and one with an
		// admitted target whose configuration no readable evidence gives is
		// unknown. Each of the last two is in neither homogeneous part.
		switch {
		case configured["true"] && configured["false"]:
			r.Configured = "mixed"
		case len(r.ConfigUnknown) > 0:
			r.Configured = "unknown"
		case configured["true"]:
			r.Configured = "configured"
		case configured["false"]:
			r.Configured = "unconfigured"
		default:
			r.Configured = "-"
		}
		switch {
		case r.Admitted == 0 && len(r.Undetermined) == 0:
			r.RateWhy = "N/A: no admitted target"
		case len(unvalidated) > 0 || len(r.Undetermined) > 0:
			var why []string
			if len(unvalidated) > 0 {
				why = append(why, "admitted targets not validated: "+strings.Join(unvalidated, ","))
			}
			if len(r.Undetermined) > 0 {
				why = append(why, "admission undetermined: "+strings.Join(r.Undetermined, ","))
			}
			r.RateWhy = "unavailable: " + strings.Join(why, "; ")
		case r.Roots == 0:
			r.RateWhy = "N/A: no admitted target has a root"
		default:
			r.Rate = &Frac{int64(r.CoOwned), int64(r.Roots)}
		}
		scoping(&r, m, admittedBy[m.Repository], compBy[m.Repository])
		ratioSummary(&r, m, compBy[m.Repository])
		d.Repos = append(d.Repos, r)
	}
	resultOf := map[string]RepoResult{}
	for _, r := range d.Repos {
		resultOf[r.Repository] = r
	}
	for _, s := range strata(d.Repos) {
		st, loo := stratum(s.name, s.kind, s.members, d.Repos)
		st.Configuration, st.Layout, st.Reference = s.configuration, s.layout, s.reference
		for _, m := range s.members {
			if r := resultOf[m]; r.Admitted > 0 {
				st.AdmittedRepos++
				st.AdmittedTargets += r.Admitted
			}
		}
		for _, m := range s.registered {
			r := resultOf[m]
			if r.Preflight > 0 {
				st.PreflightRepos++
				st.PreflightTargets += r.Preflight
			}
			if r.onlyUndetermined() {
				st.Undetermined = append(st.Undetermined, m)
			}
		}
		d.Strata = append(d.Strata, st)
		d.Sensitivity = append(d.Sensitivity, loo...)
	}
	d.Criteria = criteria(d)
	return d, nil
}

// scoping is ADR-0005's per-repository boolean, over every target the
// runner admitted in the repository: changed where at least one validated
// comparison is changed; unchanged only where every admitted target has a
// validated comparison scored unchanged; otherwise unscored, naming each
// admitted target that lacks one and what it lacks. An unscored repository
// is out of the denominator and never counted as unchanged.
func scoping(r *RepoResult, m RepoMeta, admitted []AdmittedTarget, comps []ComparisonRow) {
	switch {
	case m.Class == "C":
		r.Scoping = "not_applicable: class C"
		return
	case m.Aggregate == "exception (§14.5)":
		r.Scoping = "undefined: §14.5 exception"
		return
	}
	outcome := map[string]string{}
	for _, c := range comps {
		outcome[c.Target] = c.Outcome
	}
	var lacking []string
	for _, a := range admitted {
		o, ok := outcome[a.Target]
		if a.Undetermined {
			// Not an admitted target: it is in no count, and prevents an
			// unchanged boolean, never a changed one.
			lacking = append(lacking, a.Target+" admission undetermined")
			continue
		}
		r.ScopingTargets++
		switch {
		case a.Why != "":
			lacking = append(lacking, a.Target+" target not validated: "+a.Why)
		case !ok:
			lacking = append(lacking, a.Target+" no comparison row")
		case o == "changed":
			r.ScopingChanged++
			r.ScopingScored++
		case o == "unchanged":
			r.ScopingScored++
		default:
			lacking = append(lacking, a.Target+" "+unscoredCause(o))
		}
	}
	switch {
	case r.ScopingTargets == 0 && len(lacking) == 0:
		r.Scoping = "unavailable: no admitted target"
	case r.ScopingChanged > 0:
		r.Scoping = "changed"
	case len(lacking) == 0:
		r.Scoping = "unchanged"
	default:
		r.Scoping = "unscored: " + strings.Join(lacking, "; ")
	}
}

// unscoredCause says why a validated target's comparison scores nothing.
func unscoredCause(outcome string) string {
	switch outcome {
	case "unscored":
		return "unscored by the checker"
	case "refused":
		return "refused by the checker"
	case "checker_failure":
		return "checker failure"
	case "unauthenticated":
		return "comparison not authenticated"
	case "unavailable":
		return "no validated aggregate"
	case "not_validated":
		return "target not validated"
	}
	return "outcome " + outcome
}

// ratioSummary is a descriptive presentation of a repository's §14.5 ratios:
// the median of its defined target ratios and their range, with the defined
// and undefined counts. It is not a specification requirement: §14.5 and
// ADR-0005 name a "ratio summary" without defining one.
func ratioSummary(r *RepoResult, m RepoMeta, comps []ComparisonRow) {
	switch {
	case m.Class == "C":
		r.RatioSummary = "not_applicable: class C"
		return
	case m.Aggregate == "exception (§14.5)":
		r.RatioSummary = "undefined: §14.5 exception; no aggregate ratio"
		r.RatioUndefined = len(comps)
		r.RatioUndefinedWhy = "§14.5 exception"
		return
	}
	var ratioObs []Obs
	var fs []Frac
	why := map[string]int{}
	aggZero := false
	for _, c := range comps {
		if c.RatioStatus == "defined" {
			f := Frac{int64(c.AggregateExternal), int64(c.TargetExternal)}
			ratioObs, fs = append(ratioObs, Obs{c.Target, f.Rat(), f.String()}), append(fs, f)
			continue
		}
		r.RatioUndefined++
		why[c.RatioStatus]++
		aggZero = aggZero || strings.Contains(c.RatioStatus, "aggregate has zero")
	}
	var parts []string
	for _, k := range sortedKeysInt(why) {
		parts = append(parts, fmt.Sprintf("%d × %s", why[k], k))
	}
	r.RatioUndefinedWhy = strings.Join(parts, "; ")
	r.RatioDefined = len(ratioObs)
	switch {
	case aggZero:
		// §14.5: "all its ratios are `N/A` and the repository has no §14.5
		// ratio summary".
		r.RatioSummary = "none: aggregate has zero external package surface"
	case len(ratioObs) == 0:
		r.RatioSummary = "none: no defined ratio"
	default:
		var mids []Obs
		r.RatioMedian, mids = medianObs(ratioObs)
		r.RatioMedianMiddle = middles(mids)
		lo, hi := fs[0], fs[0]
		for _, f := range fs[1:] {
			if f.Rat().Cmp(lo.Rat()) < 0 {
				lo = f
			}
			if f.Rat().Cmp(hi.Rat()) > 0 {
				hi = f
			}
		}
		r.RatioMin, r.RatioMax = &lo, &hi
		r.RatioSummary = "defined"
	}
}

func sortedKeysInt(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type stratumDef struct {
	name, kind string
	members    []string
	// configuration says whether the stratum's repositories share one
	// configuration-presence status, and, where they do not, where its
	// parts are reported and which repositories are in neither part.
	configuration string
	// layout is the configuration label's kind: "homogeneous", every
	// member's configuration present or every member's absent; "split",
	// members of both and no other, reported in two parts; "not
	// homogeneous", some member mixed or unknown, in neither part; "part",
	// the configured or unconfigured part of a group; "diagnostic", the
	// mixed or unknown application repositories, a combined-reading
	// diagnostic and not a separated group; "none".
	layout string
	// reference is the registration-defined population the stratum is
	// drawn from, whose preflight-passing count stands beside its admitted
	// one: the stratum itself where registration defines it, and its
	// parent where configuration presence does, since presence is read from
	// admitted attempts; labelled parent-population counts retained by an
	// owner direction relayed through the session of 2026-10-22. registered is that population's repositories,
	// admitted or not.
	reference  string
	registered []string
}

// presence names a configuration-presence status as the labels state it:
// the operational definition of the separated reading.
var presence = map[string]string{"configured": "configuration present", "unconfigured": "configuration absent"}

// onlyUndetermined says whether a repository has no admitted target and one
// or more whose admission is undetermined: a member of no stratum, named
// beside each stratum of its registered population and in each criterion's
// exclusions, so that no figure drops it unseen.
func (r RepoResult) onlyUndetermined() bool { return r.Admitted == 0 && len(r.Undetermined) > 0 }

// undeterminedReason is such a repository's exclusion, in words.
func undeterminedReason(r RepoResult) string {
	return r.Repository + " (admission undetermined: " + strings.Join(r.Undetermined, ",") + "; no established admitted target, so it is in no group)"
}

// neitherReason is why a repository is in neither presence part. A mixed
// repository with targets whose use is not established names them too: the
// mixture is demonstrated, and what remains unknown is not dropped.
func neitherReason(r RepoResult) string {
	return r.Repository + " (" + configurationReason(r) + ")"
}

// configurationReason is a repository's configuration status in words, for
// one in neither presence part.
func configurationReason(r RepoResult) string {
	unknown := ""
	if len(r.ConfigUnknown) > 0 {
		unknown = "the configuration use of " + strings.Join(r.ConfigUnknown, ",") + " is not established"
	}
	switch {
	case r.Configured == "mixed" && unknown != "":
		return "mixed: admitted targets with a configuration present and with none, and " + unknown
	case r.Configured == "mixed":
		return "mixed: admitted targets with a configuration present and with none"
	case r.Configured == "unknown":
		return "unknown: " + unknown
	}
	return r.Configured
}

// layoutOf labels a group of repositories by configuration presence. The
// configured and unconfigured members form the parts; a mixed or unknown
// member is in neither part, named with its reason, and makes the group not
// homogeneous whatever the others are. partName names a part.
func layoutOf(members []string, by map[string]RepoResult, partName func(string) string) (label, layout string, parts map[string][]string) {
	parts = map[string][]string{}
	var neither []string
	for _, m := range members {
		switch r := by[m]; r.Configured {
		case "configured", "unconfigured":
			parts[r.Configured] = append(parts[r.Configured], m)
		default:
			neither = append(neither, neitherReason(r))
		}
	}
	keys := sortedKeysList(parts)
	var names []string
	for _, k := range keys {
		names = append(names, partName(k))
	}
	switch {
	case len(members) == 0:
		return "no repositories", "none", parts
	case len(neither) > 0:
		label = "not homogeneous: "
		if len(names) > 0 {
			label += "parts " + strings.Join(names, "; ") + "; "
		}
		return label + "in neither part " + strings.Join(neither, "; "), "not homogeneous", parts
	case len(keys) == 1:
		return "homogeneous: " + presence[keys[0]], "homogeneous", parts
	}
	return "split: " + strings.Join(names, "; "), "split", parts
}

// strata are the reporting groups, each a set of repositories: the
// application set, its classes and composition rows, configured and
// unconfigured application repositories apart, and class C apart from all of
// them. The origin pool is bookkeeping, not an outcome stratum (§14.4), and
// is not one.
func strata(repos []RepoResult) []stratumDef {
	var app, lib, regApp, regLib []string
	class := map[string][]string{}
	row := map[string][]string{}
	conf := map[string][]string{}
	regClass, regRow := map[string][]string{}, map[string][]string{}
	for _, r := range repos {
		if r.Stratum == "library_aggregate" {
			regLib = append(regLib, r.Repository)
		} else {
			regApp = append(regApp, r.Repository)
			regClass[r.Class] = append(regClass[r.Class], r.Repository)
			regRow[r.Composition] = append(regRow[r.Composition], r.Repository)
		}
	}
	for _, r := range repos {
		// §14.4: the repository is a data point "only where it retains an
		// admitted target". A registered repository with none stays listed
		// in the registration, the accounting and repositories.tsv, and is
		// a member of no observed stratum: it neither adds to a group's
		// size nor makes a configuration part. So is one whose only targets'
		// admission is undetermined, which is named beside the strata instead
		// (StratumResult.Undetermined). A repository with admitted targets
		// whose quantity is unavailable or N/A stays a member.
		if r.Admitted == 0 {
			continue
		}
		if r.Stratum == "library_aggregate" {
			lib = append(lib, r.Repository)
			continue
		}
		app = append(app, r.Repository)
		class[r.Class] = append(class[r.Class], r.Repository)
		row[r.Composition] = append(row[r.Composition], r.Repository)
		conf[r.Configured] = append(conf[r.Configured], r.Repository)
	}
	by := map[string]RepoResult{}
	for _, r := range repos {
		by[r.Repository] = r
	}
	var out []stratumDef
	// with adds a group and, where its members are not all of one
	// presence status, its configured and unconfigured parts; a member in
	// neither part is named in the group's label and is in no part.
	with := func(name, kind string, members, registered []string) {
		label, layout, parts := layoutOf(members, by, func(k string) string { return name + ", " + k })
		out = append(out, stratumDef{name, kind, members, label, layout, name, registered})
		if layout == "homogeneous" || layout == "none" {
			return
		}
		for _, k := range sortedKeysList(parts) {
			out = append(out, stratumDef{name + ", " + k, kind, parts[k], k + " part of " + name, "part", name, registered})
		}
	}
	appLabel, appLayout, _ := layoutOf(app, by, func(k string) string { return k + " application" })
	out = append(out, stratumDef{"application", "application", app, appLabel, appLayout, "application", regApp})
	for _, c := range sortedKeysList(class) {
		with("class "+c, "application", class[c], regClass[c])
	}
	for _, c := range sortedKeysList(row) {
		with("row: "+c, "application", row[c], regRow[c])
	}
	for _, c := range sortedKeysList(conf) {
		switch c {
		case "-":
			continue
		case "mixed", "unknown":
			// Not a separated group: each of its repositories is in neither
			// presence part, and is one observation of the combined reading
			// only. Its figures are a diagnostic of that reading, conditional
			// on it, and its label names each repository with its reason.
			label, _, _ := layoutOf(conf[c], by, func(k string) string { return k + " application" })
			out = append(out, stratumDef{c + " application", "application", conf[c], "combined-reading diagnostic, not a separated group; " + label, "diagnostic", "application", regApp})
		default:
			out = append(out, stratumDef{c + " application", "application", conf[c], "homogeneous: " + presence[c], "homogeneous", "application", regApp})
		}
	}
	with("class C", "library_aggregate", lib, regLib)
	return out
}

func sortedKeysList(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// stratum computes one stratum's median, pooled rate, bands and
// leave-one-repository-out sensitivity.
func stratum(name, kind string, members []string, repos []RepoResult) (StratumResult, []LOORow) {
	by := map[string]RepoResult{}
	for _, r := range repos {
		by[r.Repository] = r
	}
	s := StratumResult{Name: name, Kind: kind, Members: members}
	var rateObs []Obs
	for _, m := range members {
		if r := by[m]; r.Rate != nil {
			s.Defined = append(s.Defined, m)
			rateObs = append(rateObs, Obs{m, r.Rate.Rat(), r.Rate.String()})
		} else {
			s.Undefined = append(s.Undefined, m)
		}
	}
	// The pooled rate sums only the repositories whose every admitted
	// target is validated: a repository whose rate is unavailable adds
	// nothing, as it adds nothing to the median, and is listed undefined.
	pooled := func(skip string) *Frac {
		var co, roots int64
		for _, m := range members {
			if r := by[m]; m != skip && !strings.HasPrefix(r.RateWhy, "unavailable: ") {
				co += int64(r.CoOwned)
				roots += int64(r.Roots)
			}
		}
		if roots == 0 {
			return nil
		}
		return &Frac{co, roots}
	}
	var mids []Obs
	s.Median, mids = medianObs(rateObs)
	s.MedianMiddle = middles(mids)
	s.Pooled = pooled("")
	s.MedianBand, s.PooledBand = "N/A", "N/A"
	if s.Median != nil {
		s.MedianBand = band(s.Median)
	}
	if s.Pooled != nil {
		s.PooledBand = band(s.Pooled.Rat())
	}
	switch {
	case s.Median == nil || s.Pooled == nil:
		s.Disagreement = "N/A"
	case s.MedianBand != s.PooledBand:
		s.Disagreement = "yes: median " + s.MedianBand + ", pooled " + s.PooledBand
	default:
		s.Disagreement = "no"
	}
	s.Descriptive = len(members) < minSensitivity
	if len(s.Defined) < minSensitivity {
		// §14.2: "Where fewer than four repositories have the quantity
		// defined, the check reports `N/A` with the stratum's size".
		s.Sensitivity = fmt.Sprintf("N/A: %s with a defined rate in a stratum of %d", plural(len(s.Defined), "repository"), len(members))
		return s, nil
	}
	s.Sensitivity = fmt.Sprintf("defined: %d left out in turn", len(s.Defined))
	var loo []LOORow
	var meds, pools []*big.Rat
	mb, pb := map[string]bool{}, map[string]bool{}
	for i, m := range s.Defined {
		rest := append(append([]Obs(nil), rateObs[:i]...), rateObs[i+1:]...)
		med, mids := medianObs(rest)
		p := pooled(m)
		loo = append(loo, LOORow{Stratum: name, LeftOut: m, Median: med, MedianMiddle: middles(mids), Pooled: p})
		meds, pools = append(meds, med), append(pools, p.Rat())
		mb[band(med)], pb[band(p.Rat())] = true, true
	}
	s.LOOMedianLo, s.LOOMedianHi = extremes(meds)
	s.LOOPooledLo, s.LOOPooledHi = extremes(pools)
	s.LOOMedianBands = strings.Join(sortedSet(mb), ",")
	s.LOOPooledBands = strings.Join(sortedSet(pb), ",")
	return s, loo
}

// criteria are the §14.6 criteria this collection measures, each with its own
// denominator and its exclusions, on the application set and on its
// configured and unconfigured strata, since whether one figure may combine
// the two is open. The others are not evaluated.
func criteria(d *Derived) []CriterionRow {
	var out []CriterionRow
	for _, st := range []struct{ stratum, configured string }{
		{"application", ""}, {"configured application", "configured"}, {"unconfigured application", "unconfigured"},
	} {
		var s, app StratumResult
		for _, x := range d.Strata {
			if x.Name == st.stratum {
				s = x
			}
			if x.Name == "application" {
				app = x
			}
		}
		if s.Name == "" {
			// A group with no repository: none admitted, beside the
			// application set's preflight-passing counts it would be drawn
			// from.
			s = StratumResult{Name: st.stratum, Reference: "application", PreflightRepos: app.PreflightRepos, PreflightTargets: app.PreflightTargets}
		}
		var changed, scored, excluded, mixed []string
		for _, r := range d.Repos {
			// A repository with no admitted target is no observation of
			// either criterion (§14.4); one whose only targets' admission is
			// undetermined is named as excluded from every one, since whether
			// it is an observation is not established.
			if r.Stratum != "application" {
				continue
			}
			if r.onlyUndetermined() {
				// In no group under either reading, and named in each.
				mixed = append(mixed, undeterminedReason(r))
				continue
			}
			if r.Admitted == 0 {
				continue
			}
			if st.configured != "" && r.Configured != st.configured {
				// A repository in neither part is named in both of its
				// criteria, so that no denominator of the separated reading
				// drops it silently. It is not split into two observations:
				// the repository is the unit (§14.2).
				switch r.Configured {
				case "mixed", "unknown":
					mixed = append(mixed, r.Repository+" ("+configurationReason(r)+", so it is in neither homogeneous part)")
				}
				continue
			}
			switch r.Scoping {
			case "changed":
				changed = append(changed, r.Repository)
				scored = append(scored, r.Repository)
			case "unchanged":
				scored = append(scored, r.Repository)
			default:
				excluded = append(excluded, r.Repository+" ("+r.Scoping+")")
			}
		}
		co := "N/A"
		if s.Median != nil && s.Pooled != nil {
			co = fmt.Sprintf("median per-repository co-ownership rate %s = %s, band %s; pooled root-level %s = %s, band %s",
				exact(s.Median), pct(s.Median), s.MedianBand, s.Pooled, pct(s.Pooled.Rat()), s.PooledBand)
		}
		var coExcluded []string
		for _, u := range s.Undefined {
			for _, r := range d.Repos {
				if r.Repository == u {
					coExcluded = append(coExcluded, u+" ("+r.RateWhy+")")
				}
			}
		}
		coExcluded = append(coExcluded, mixed...)
		excluded = append(excluded, mixed...)
		out = append(out,
			CriterionRow{st.stratum, "a direct root is also reachable transitively",
				plural(len(s.Defined), "admitted repository") + " with a defined rate, " + admittedBeside(s),
				listOrNone(len(coExcluded), coExcluded), co},
			CriterionRow{st.stratum, "target scoping changes attribution",
				plural(len(scored), "admitted repository") + " with a scored boolean, " + admittedBeside(s),
				listOrNone(len(excluded), excluded), fmt.Sprintf("%d of %d changed", len(changed), len(scored))})
	}
	return out
}

// admittedBeside is a stratum's admitted count beside its preflight-passing
// one, in repositories and targets, naming the population the
// preflight-passing count is of where it is not the stratum itself
// (ADR-0005, point 4). It accompanies a denominator; it is none.
func admittedBeside(s StratumResult) string { return "beside " + admittedCounts(s) }

// admittedCounts is the two counts admittedBeside states.
func admittedCounts(s StratumResult) string {
	of := ""
	if s.Reference != s.Name {
		of = " of " + s.Reference + ", the population it is drawn from"
	}
	return fmt.Sprintf("%s and %s admitted, and %s and %s preflight-passing%s",
		plural(s.AdmittedRepos, "repository"), plural(s.AdmittedTargets, "target"),
		plural(s.PreflightRepos, "repository"), plural(s.PreflightTargets, "target"), of)
}

// listOrNone is a count and its members, "0" alone for none.
func listOrNone(n int, xs []string) string {
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%d: %s", n, strings.Join(xs, ","))
}
