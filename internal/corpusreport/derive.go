package main

import (
	"fmt"
	"math/big"
	"sort"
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
//     stratum, N/A with the stratum's size below four;
//   - class C is reported apart from the applications.
//
// Configured and unconfigured repositories are each reported as their own
// stratum beside the application set. Whether one figure may combine them is
// open; CORPUS-RESULTS.md reports every combined figure under both readings
// and resolves neither.

// Derived is everything computed from the base tables.
type Derived struct {
	// Findings are discrepancies between the base tables themselves: an
	// admitted target with no comparison row.
	Findings    []FindingRow
	Repos       []RepoResult
	Strata      []StratumResult
	Sensitivity []LOORow
	Criteria    []CriterionRow
}

type RepoResult struct {
	Repository, Class, Stratum, Composition, Origin string
	Configured, Configs                             string
	Admitted, Preflight, ZeroRoot                   int
	Roots, CoOwned, LocalOnly, NotRetained          int
	Rate                                            *Frac // nil: N/A
	Scoping                                         string
	ScopingChanged, ScopingScored, ScopingTargets   int
	RatioDefined, RatioUndefined                    int
	RatioUndefinedWhy                               string
	RatioMedian                                     *big.Rat
	// RatioMedianMiddle is the target ratio or ratios the median is read
	// from.
	RatioMedianMiddle  string
	RatioMin, RatioMax *Frac
	RatioSummary       string
}

type StratumResult struct {
	Name, Kind         string
	Configuration      string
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

// derive computes the repository results, the strata, sensitivity and the
// measured criteria from the base tables.
func derive(meta []RepoMeta, targets []TargetRow, comps []ComparisonRow) (*Derived, error) {
	byRepo := map[string][]TargetRow{}
	for _, t := range targets {
		if !t.OwnershipComplete {
			// §14.1: "Targets with `ownership_complete == false` are
			// excluded from the statistic"; none is admitted (§14.4).
			return nil, refuse("derive-ownership", "incomplete", "%s is admitted with incomplete ownership", t.Target)
		}
		byRepo[t.Repository] = append(byRepo[t.Repository], t)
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
		configured := map[bool]bool{}
		for _, t := range byRepo[m.Repository] {
			r.Admitted++
			r.Roots += t.Roots
			r.CoOwned += t.ThroughAnotherRoot
			r.LocalOnly += t.LocalOnly
			r.NotRetained += t.NotRetained
			if t.Roots == 0 {
				r.ZeroRoot++
			}
			cfg[t.Config] = true
			configured[t.Configured] = true
		}
		r.Configs = strings.Join(sortedSet(cfg), ",")
		switch {
		case len(configured) == 2:
			r.Configured = "mixed"
		case configured[true]:
			r.Configured = "configured"
		case configured[false]:
			r.Configured = "unconfigured"
		default:
			r.Configured = "-"
		}
		if r.Admitted > 0 && r.Roots > 0 {
			r.Rate = &Frac{int64(r.CoOwned), int64(r.Roots)}
		}
		d.Findings = append(d.Findings, scoping(&r, m, byRepo[m.Repository], compBy[m.Repository])...)
		ratioSummary(&r, m, compBy[m.Repository])
		d.Repos = append(d.Repos, r)
	}
	for _, s := range strata(d.Repos) {
		st, loo := stratum(s.name, s.kind, s.members, d.Repos)
		st.Configuration = s.configuration
		d.Strata = append(d.Strata, st)
		d.Sensitivity = append(d.Sensitivity, loo...)
	}
	d.Criteria = criteria(d)
	return d, nil
}

// scoping is ADR-0005's per-repository boolean, over every admitted target
// of the repository: changed where at least one admitted target's comparison
// is scored changed; unchanged only where every admitted target has a row and
// is scored unchanged; otherwise excluded from the denominator, never counted
// as unchanged. An admitted target with no comparison row is a finding.
func scoping(r *RepoResult, m RepoMeta, targets []TargetRow, comps []ComparisonRow) []FindingRow {
	switch {
	case m.Class == "C":
		r.Scoping = "not_applicable: class C"
		return nil
	case m.Aggregate == "exception (§14.5)":
		r.Scoping = "undefined: §14.5 exception"
		return nil
	}
	outcome := map[string]string{}
	for _, c := range comps {
		outcome[c.Target] = c.Outcome
	}
	var findings []FindingRow
	var missing []string
	for _, t := range targets {
		r.ScopingTargets++
		o, ok := outcome[t.Target]
		switch {
		case !ok:
			missing = append(missing, t.Target)
			findings = append(findings, FindingRow{"derive-missing-comparison", "missing", "comparison", t.Target,
				"an admitted target has no comparison row; its repository's boolean is not scored"})
		case o == "changed":
			r.ScopingChanged++
			r.ScopingScored++
		case o == "unchanged":
			r.ScopingScored++
		}
	}
	switch {
	case r.ScopingTargets == 0:
		r.Scoping = "unavailable: no admitted target"
	case r.ScopingChanged > 0:
		r.Scoping = "changed"
	case len(missing) > 0:
		r.Scoping = "unscored: no comparison row for " + strings.Join(missing, ",")
	case r.ScopingScored == r.ScopingTargets:
		r.Scoping = "unchanged"
	default:
		r.Scoping = "unscored"
	}
	return findings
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
	// configuration status (§4.7: configured and unconfigured results are
	// not comparable), and, for a mixed one, where its parts are reported.
	configuration string
}

// strata are the reporting groups, each a set of repositories: the
// application set, its classes and composition rows, configured and
// unconfigured application repositories apart, and class C apart from all of
// them. The origin pool is bookkeeping, not an outcome stratum (§14.4), and
// is not one.
func strata(repos []RepoResult) []stratumDef {
	var app, lib []string
	class := map[string][]string{}
	row := map[string][]string{}
	conf := map[string][]string{}
	for _, r := range repos {
		if r.Stratum == "library_aggregate" {
			lib = append(lib, r.Repository)
			continue
		}
		app = append(app, r.Repository)
		class[r.Class] = append(class[r.Class], r.Repository)
		row[r.Composition] = append(row[r.Composition], r.Repository)
		conf[r.Configured] = append(conf[r.Configured], r.Repository)
	}
	status := map[string]string{}
	for _, r := range repos {
		status[r.Repository] = r.Configured
	}
	var out []stratumDef
	with := func(name, kind string, members []string) {
		parts := map[string][]string{}
		for _, m := range members {
			parts[status[m]] = append(parts[status[m]], m)
		}
		keys := sortedKeysList(parts)
		if len(keys) == 0 {
			out = append(out, stratumDef{name, kind, members, "no repositories"})
			return
		}
		if len(keys) == 1 {
			out = append(out, stratumDef{name, kind, members, "homogeneous: " + keys[0]})
			return
		}
		var names []string
		for _, k := range keys {
			names = append(names, name+", "+k)
		}
		out = append(out, stratumDef{name, kind, members, "mixed: " + strings.Join(names, "; ")})
		for _, k := range keys {
			out = append(out, stratumDef{name + ", " + k, kind, parts[k], k + " part of " + name})
		}
	}
	out = append(out, stratumDef{"application", "application", app, applicationLabel(app, status)})
	for _, c := range sortedKeysList(class) {
		with("class "+c, "application", class[c])
	}
	for _, c := range sortedKeysList(row) {
		with("row: "+c, "application", row[c])
	}
	for _, c := range sortedKeysList(conf) {
		label := "homogeneous: " + c
		switch c {
		case "mixed":
			label = "mixed targets: admitted targets of both kinds; in neither the configured nor the unconfigured part"
		case "-":
			continue
		}
		out = append(out, stratumDef{c + " application", "application", conf[c], label})
	}
	with("class C", "library_aggregate", lib)
	return out
}

// applicationLabel is the application stratum's configuration label, read
// from its members as every other stratum's is.
func applicationLabel(app []string, status map[string]string) string {
	parts := map[string][]string{}
	for _, m := range app {
		parts[status[m]] = append(parts[status[m]], m)
	}
	keys := sortedKeysList(parts)
	if len(keys) == 0 {
		return "no repositories"
	}
	if len(keys) == 1 {
		return "homogeneous: " + keys[0]
	}
	var names []string
	for _, k := range keys {
		names = append(names, k+" application")
	}
	return "mixed: " + strings.Join(names, "; ")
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
	pooled := func(skip string) *Frac {
		var co, roots int64
		for _, m := range members {
			if m != skip {
				co += int64(by[m].CoOwned)
				roots += int64(by[m].Roots)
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
	if len(s.Defined) < minSensitivity {
		s.Sensitivity = fmt.Sprintf("N/A: %d repositories with a defined rate in a stratum of %d", len(s.Defined), len(members))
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
		var s StratumResult
		for _, x := range d.Strata {
			if x.Name == st.stratum {
				s = x
			}
		}
		var changed, scored, excluded, mixed []string
		for _, r := range d.Repos {
			if r.Stratum != "application" {
				continue
			}
			if st.configured != "" && r.Configured != st.configured {
				// A repository in neither part is named in both of its
				// criteria, so that no denominator of the separated reading
				// drops it silently.
				if r.Configured == "mixed" {
					mixed = append(mixed, r.Repository+" (mixed: targets of both kinds)")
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
		coExcluded := append(append([]string(nil), s.Undefined...), mixed...)
		excluded = append(excluded, mixed...)
		out = append(out,
			CriterionRow{st.stratum, "a direct root is also reachable transitively",
				fmt.Sprintf("%d admitted repositories with a defined rate", len(s.Defined)),
				listOrNone(len(coExcluded), coExcluded), co},
			CriterionRow{st.stratum, "target scoping changes attribution",
				fmt.Sprintf("%d admitted repositories with a scored boolean", len(scored)),
				listOrNone(len(excluded), excluded), fmt.Sprintf("%d of %d changed", len(changed), len(scored))})
	}
	return out
}

// listOrNone is a count and its members, "0" alone for none.
func listOrNone(n int, xs []string) string {
	if n == 0 {
		return "0"
	}
	return fmt.Sprintf("%d: %s", n, strings.Join(xs, ","))
}
