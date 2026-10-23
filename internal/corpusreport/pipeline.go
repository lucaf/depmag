package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The pipeline. Every check runs first and records its findings; only then
// are the inputs of each calculation selected, by following what that
// calculation actually depends on (CORPUS-REPORT-PLAN.md §4.2 and §4.3,
// "From validated inputs only"). A finding invalidates the evidence its
// check is about, and through it exactly the calculations that read that
// evidence:
//
//   - a session's own evidence (its manifest, runner and tools): the
//     attempts run in it, the configurations archived by it, and, for the
//     admission and comparison sessions, every admission or every
//     comparison;
//   - a configuration's archived identity: the attempts that mounted it;
//   - an attempt's own record: what was read from that attempt;
//   - a target's admission, identity, observation and configuration use:
//     that target's surface;
//   - an aggregate's checks: that aggregate, under that one configuration;
//   - a comparison's checks: that comparison alone.
//
// A target's surface, and with it its co-ownership figures, depends on its
// admission, its admitted attempt, the session that ran it and the
// configuration it mounted. Its comparison depends on its surface, the
// aggregate paired under its configuration, the comparison session and its
// own checker record. Findings about what was never read (names the runner
// does not write, members it does not write, rows outside the manifest)
// and statistical findings invalidate nothing; they are reported.

type scope int

const (
	scopeNone scope = iota
	scopeGlobal
	scopeAdmission
	scopeCompare
	scopeSession
	scopeConfig
	scopeAttempt
	scopeTarget
	scopeAggregate
	scopeComparison
)

// scopeOf is the evidence a finding is about. An unknown check is treated
// as archive-wide, so that a check added without a rule fails closed;
// TestEveryCheckHasAScope holds every check the code emits to a rule.
func (bd *builder) scopeOf(check, cond, subject string) scope {
	s, _ := bd.scopeRule(check, cond, subject)
	return s
}

// scopeRule is scopeOf, saying also whether a rule named the check.
func (bd *builder) scopeRule(check, cond, subject string) (scope, bool) {
	switch {
	case strings.HasPrefix(check, "observation-"), strings.HasPrefix(check, "identity-"), strings.HasPrefix(check, "rule-"):
		return scopeTarget, true
	case strings.HasPrefix(check, "run-"):
		return scopeComparison, true
	}
	switch check {
	case "session-stage", "session-manifest", "session-runner", "session-tools":
		return scopeSession, true
	case "session-store-name":
		return scopeGlobal, true
	case "session-named":
		if strings.HasPrefix(cond, "admit") {
			return scopeAdmission, true
		}
		return scopeCompare, true
	case "manifest-includes-dropped":
		return scopeTarget, true
	case "attempt-identity", "attempt-previous", "attempt-manifest", "attempt-session", "attempt-tool-bytes",
		"attempt-tool-identity", "attempt-checkout", "attempt-copy", "attempt-exit-file", "attempt-exit":
		return scopeAttempt, true
	case "attempt-purpose":
		if cond == "sum" {
			return scopeNone, true // the consequence of an attempt-scoped finding
		}
		return scopeAttempt, true
	case "admission-dup", "admission-status", "admission-attempt", "admission-latest", "admission-observation",
		"attempts-none", "attempt-doc", "ownership-complete", "retention", "config-presence", "config-repo",
		"config-assertions", "config-digest-check", "config-unconfigured-assertions", "class-d", "config-bytes":
		return scopeTarget, true
	case "admission-tsv":
		if subject == bd.opt.AdmitSession {
			return scopeAdmission, true
		}
		return scopeTarget, true
	case "config-parse", "config-record", "config-session", "config-trigger":
		return scopeConfig, true
	case "aggregate-root", "aggregate-target", "aggregate-context", "aggregate-first-party", "aggregate-config":
		return scopeAggregate, true
	case "comparison-dup", "comparison-missing", "comparison-admission", "comparison-aggregate-repository",
		"comparison-classc", "comparison-exception", "comparison-ratio", "comparison-pairing", "comparison-records":
		return scopeComparison, true
	case "manifest-lacks-row", "registration-summary", "repo-no-preflight", "store-layout", "store-subject",
		"store-numbering", "admission-missing", "admission-extra", "aggregate-classc",
		"aggregate-exception-attempts", "comparison-extra", "comparison-no-aggregate", "accounting-dropped",
		"accounting-not-admitted":
		return scopeNone, true
	}
	return scopeGlobal, false
}

// invalid records, per scope and subject, the findings against it.
type invalid struct {
	by map[scope]map[string][]string
}

func (v *invalid) add(s scope, key, what string) {
	if v.by == nil {
		v.by = map[scope]map[string][]string{}
	}
	if v.by[s] == nil {
		v.by[s] = map[string][]string{}
	}
	switch s {
	case scopeGlobal, scopeAdmission, scopeCompare:
		key = ""
	}
	v.by[s][key] = append(v.by[s][key], what)
}

func (v *invalid) has(s scope, key string) bool { return len(v.by[s][key]) > 0 }

func (v *invalid) any(s scope) bool { return len(v.by[s][""]) > 0 }

func (v *invalid) list(s scope, key string) []string { return v.by[s][key] }

// targetCand is an admitted target's evidence as the checks read it,
// before selection.
type targetCand struct {
	t     Target
	r     *Repository
	adm   Admission
	sel   string // the validated admission selection's attempt, "" for none (admission)
	at    *Attempt
	doc   *Doc
	row   TargetRow
	cu    ConfigUseRow
	built bool   // the checks ran to the end and a row was computed
	why   string // why not, where not
	valid bool   // selected: every check its surface depends on passed
	cause string // why not selected
	// configUse is the target's configuration use, "true" or "false",
	// where validated evidence establishes it, and "" where not.
	configUse string
	// mountChecked records that check 8's mount checks ran to the end on
	// this target's admitted attempt and document: the positive evidence
	// configUse requires, so that a target leaving the surface checks early
	// never has its use established by the mere absence of findings.
	mountChecked bool
	mount        ConfigUseRow
}

// aggCand is one repository's aggregate under one configuration.
type aggCand struct {
	row AggregateRow
	at  *Attempt
	doc *Doc
}

// compCand is one admitted target's comparison evidence.
type compCand struct {
	row        ComparisonRow
	disp       Comparison
	hasDisp    bool
	runChecked bool     // a checker record was read and authenticated
	problems   []string // what did not authenticate
	verdict    string   // what an authenticated record gives
	// warnings are the warning lines the checker printed, its prefix
	// removed, kept only where they were verified: the standard error is
	// exactly the warnings the two input documents give, and the runner
	// recorded exactly those lines. Disclosed only on an authenticated
	// record (comparisonRow).
	warnings []string
}

func aggKey(repo, config string) string { return repo + " " + config }

// targetChecks is checks 5 (the observation against its document), 6
// (registered identity), 7 (ownership completeness), 8 (configuration
// identity and use) and 9 (class D by membership), for every target the
// runner admitted. It decides nothing about counting.
func (bd *builder) targetChecks() {
	for _, t := range bd.m.Targets {
		// The targets the admission assessment establishes as admitted;
		// one with several entries is among them, with no selection.
		as := bd.assess[t.ID()]
		if as.state != "admitted" {
			continue
		}
		a := bd.adm[t.ID()]
		c := &targetCand{t: t, r: bd.repo(t.Repository), adm: a}
		bd.cand[t.ID()] = c
		bd.candOrder = append(bd.candOrder, t.ID())
		if bad := bd.unreadable[t.ID()]; len(bad) > 0 {
			c.why = "unreadable attempt " + strings.Join(bad, ",")
			continue
		}
		// The admitted attempt is the validated selection's (admission),
		// never an admission.json entry read on its own.
		c.sel = as.attempt
		if c.sel == "" {
			c.why = "the admitted attempt is not established"
			continue
		}
		at := bd.atts["attempts/"+c.sel]
		c.at = at
		bd.checkAttemptProduced("attempts/"+at.ID, at)
		d := bd.ev.Docs["attempts/"+at.ID+"/stdout"]
		if d == nil {
			bd.find("attempt-doc", "absent", "authentication", t.ID(), "the admitted attempt %s produced no document", at.ID)
			c.why = "the admitted attempt produced no document"
			continue
		}
		c.doc = d
		r := c.r
		bd.identity(t, r, d)
		// Check 8's mount checks run here, on the attempt and its document
		// alone, before any surface check can leave this target early: the
		// configuration use is verified independently of the surface.
		c.mount = ConfigUseRow{Target: t.ID(), Repository: t.Repository, Configured: d.Config != nil, Config: at.Config, BytesVerified: "-"}
		c.mountChecked = bd.configMount(t, at, d, &c.mount)
		// Check 9: class D by membership, beside the mount checks and
		// before any surface check can leave the target early. §14.3
		// analyses class D "with ownership configuration active"; each
		// admitted target of a class D repository ran under a configuration
		// whose bytes are archived and verified, or it is a finding. A
		// configuration declaring no rule is a configuration
		// (CORPUS-OWNERSHIP.md, "A configuration that declares no rules is
		// still a configuration"). A target with no validated admitted
		// attempt or no document has no result here: its use is not
		// established (configUse), and the class-d block says so.
		if r.Class == "D" && !(d.Config != nil && at.Config != "none" && c.mount.BytesVerified == "yes") {
			bd.find("class-d", "unconfigured", "configuration", t.ID(), "a class D target's admitted attempt ran without a verified active configuration (configured %t, bytes verified %s)", d.Config != nil, c.mount.BytesVerified)
		}
		o := a.Observation
		if o == nil {
			bd.find("admission-observation", "absent", "admission", t.ID(), "an eligible entry carries no observation")
			c.why = "no observation"
			continue
		}
		// Check 7: §14.1 and §14.4 admit no incomplete ownership.
		if !d.OwnershipComplete {
			bd.find("ownership-complete", "false", "authentication", t.ID(), "an admitted document has ownership_complete false")
			c.why = "ownership incomplete"
			continue
		}
		ret, err := retention(d)
		if err != nil {
			bd.find("retention", condOf(err), "authentication", t.ID(), "%v", err)
			c.why = "retention not classified"
			continue
		}
		c.row = TargetRow{Target: t.ID(), Repository: t.Repository, Class: r.Class, Attempt: at.ID,
			Configured: d.Config != nil, Config: at.Config, OwnershipComplete: d.OwnershipComplete,
			ExternalPackages: d.ExternalPackages(), ExternalModules: d.ExternalModules, Retention: ret}

		// Check 5: the observation the runner admitted is the one the
		// document gives.
		var declared []Rule
		if d.Config != nil {
			declared = d.Config.DeclaredRules
		}
		var asserted []string
		var assertedMods []DocModule
		for _, m := range d.Modules {
			if m.DecidedBy == "assertion" {
				asserted = append(asserted, moduleProvenance(m))
				assertedMods = append(assertedMods, m)
			}
		}
		differs := func(got, want any) bool { return jsonOf(got) != jsonOf(want) }
		if differs(o.Target, d.Target) {
			bd.find("observation-target", "mismatch", "authentication", t.ID(), "observation target %v; the document %v", o.Target, d.Target)
		}
		if o.OwnershipComplete != d.OwnershipComplete {
			bd.find("observation-ownership", "mismatch", "authentication", t.ID(), "observation ownership_complete %t; the document %t", o.OwnershipComplete, d.OwnershipComplete)
		}
		if o.ExternalPackages != d.ExternalPackages() {
			bd.find("observation-external-packages", "mismatch", "authentication", t.ID(), "observation external_packages %d; the document gives %d", o.ExternalPackages, d.ExternalPackages())
		}
		if o.ExternalModules != d.ExternalModules {
			bd.find("observation-external-modules", "mismatch", "authentication", t.ID(), "observation external_modules %d; the document %d", o.ExternalModules, d.ExternalModules)
		}
		if o.DirectRoots != len(d.Roots) {
			bd.find("observation-direct-roots", "mismatch", "authentication", t.ID(), "observation direct_roots %d; the document has %d", o.DirectRoots, len(d.Roots))
		}
		if o.Configured != (d.Config != nil) {
			bd.find("observation-configured", "mismatch", "authentication", t.ID(), "observation configured %t; the document's config present %t", o.Configured, d.Config != nil)
		}
		if differs(nonNil(o.DeclaredRules), nonNil(declared)) {
			bd.find("observation-declared", "mismatch", "authentication", t.ID(), "observation declared_rules %v; the document %v", o.DeclaredRules, declared)
		}
		if differs(nonNil(o.AppliedRules), nonNil(d.AppliedRules)) {
			bd.find("observation-applied", "mismatch", "authentication", t.ID(), "observation applied_rules %v; the document %v", o.AppliedRules, d.AppliedRules)
		}
		if differs(o.AssertedBy, nonNilMods(assertedMods)) {
			bd.find("observation-asserted", "mismatch", "authentication", t.ID(), "observation modules_decided_by_assertion differ from the document's")
		}
		if differs(o.RetainingViaLocal, d.RetainingViaLocal()) {
			bd.find("observation-local", "mismatch", "authentication", t.ID(), "observation roots_retaining_via_local %v; the document %v", o.RetainingViaLocal, d.RetainingViaLocal())
		}
		if o.Repository != t.Repository {
			bd.find("observation-repository", "mismatch", "authentication", t.ID(), "observation repository %s; the manifest's %s", o.Repository, t.Repository)
		}
		if o.RegistrationSection != r.RegistrationSection {
			bd.find("observation-section", "mismatch", "authentication", t.ID(), "observation registration_section %s; the manifest's %s", o.RegistrationSection, r.RegistrationSection)
		}
		if (o.Configuration != nil) != (at.Config != "none") {
			bd.find("observation-configuration", "presence", "authentication", t.ID(), "observation configuration present %t; the run mounted %s", o.Configuration != nil, at.Config)
		}
		if o.Configuration != nil && at.Config != "none" && o.Configuration.Digest != at.Config {
			bd.find("observation-configuration", "digest", "authentication", t.ID(), "observation configuration %s; the run mounted %s", o.Configuration.Digest, at.Config)
		}
		if o.RepositoryKind != r.Class {
			bd.find("observation-kind", "mismatch", "authentication", t.ID(), "observation repository_kind %s; the manifest's class %s", o.RepositoryKind, r.Class)
		}
		if differs(jsonRaw(compactJSON(o.EffectiveContext)), contextOf(d)) {
			bd.find("observation-context", "mismatch", "authentication", t.ID(), "observation effective_context differs from the document's")
		}
		// Check 8: configuration identity and use. The mount checks ran
		// above (configMount); what remains reads the observation and the
		// document's classification.
		cu := c.mount
		cu.DeclaredRules, cu.Assertions, cu.AppliedRules = declared, o.OwnershipAssertions, d.AppliedRules
		cu.AssertedModules, cu.UnmatchedRules = asserted, d.UnmatchedRules
		if d.Config != nil && at.Config != "none" {
			wantA := []string{}
			if rules, err := configRules(bd.ev.Files["configs/"+at.Config+"/config.json"]); err == nil {
				for _, r := range rules {
					wantA = append(wantA, assertionString(r))
				}
			}
			if !equalStrings(o.OwnershipAssertions, wantA) {
				bd.find("config-assertions", "mismatch", "configuration", t.ID(), "ownership_assertions %v; the bytes declare %v", o.OwnershipAssertions, wantA)
			}
		}
		if d.Config == nil && len(o.OwnershipAssertions) != 0 {
			bd.find("config-unconfigured-assertions", "present", "configuration", t.ID(), "an unconfigured observation carries ownership_assertions %v", o.OwnershipAssertions)
		}
		// The applied and the unmatched rules are exactly a partition of
		// the declared ones, rule identity by rule identity: §8, "the
		// complement". Checked by membership, never by count alone.
		for _, p := range partitionProblems(declared, d.AppliedRules, d.UnmatchedRules) {
			switch p.cond {
			case "extra-applied":
				bd.find("rule-applied-undeclared", "undeclared", "configuration", t.ID(), "applied rule %v is not declared", p.rule)
			case "extra-unmatched":
				bd.find("rule-unmatched-undeclared", "undeclared", "configuration", t.ID(), "unmatched rule %v is not declared", p.rule)
			case "overlap":
				bd.find("rule-unmatched-applied", "both", "configuration", t.ID(), "rule %v is both applied and unmatched", p.rule)
			default:
				bd.find("rule-partition", p.cond, "configuration", t.ID(), "rule %v: %s", p.rule, p.detail)
			}
		}
		c.cu = cu
		c.built = true
	}
}

// multisetDiff is what want holds that got lacks, and what got holds that
// want lacks, counting each rule identity with its multiplicity.
func multisetDiff(want, got []Rule) (missing, extra []Rule) {
	n := map[Rule]int{}
	for _, r := range want {
		n[r]++
	}
	for _, r := range got {
		n[r]--
	}
	for _, r := range want {
		if n[r] > 0 {
			missing = append(missing, r)
			n[r]--
		}
	}
	for _, r := range got {
		if n[r] < 0 {
			extra = append(extra, r)
			n[r]++
		}
	}
	return missing, extra
}

// partitionProblem is one way the applied and unmatched rules fail to be
// a partition of the declared rules.
type partitionProblem struct {
	cond, detail string
	rule         Rule
}

// partitionProblems compares the declared rules with the applied and the
// unmatched ones as multisets of complete rule identities, class and
// pattern: each declared rule exactly once in exactly one part, and nothing
// else. Its conditions: "duplicate-declared", a rule declared twice;
// "duplicate", a rule twice in one part; "overlap", a rule in both parts;
// "extra-applied" and "extra-unmatched", a rule not declared; "missing", a
// declared rule in neither part. A count comparison would accept a missing
// rule beside a duplicate, or an undeclared rule in place of a declared
// one. A module decided by several rules is a different list (a module's
// own rules) and is not read here.
func partitionProblems(declared, applied, unmatched []Rule) []partitionProblem {
	count := func(rs []Rule) map[Rule]int {
		m := map[Rule]int{}
		for _, r := range rs {
			m[r]++
		}
		return m
	}
	nd, na, nu := count(declared), count(applied), count(unmatched)
	all := map[Rule]bool{}
	for _, m := range []map[Rule]int{nd, na, nu} {
		for r := range m {
			all[r] = true
		}
	}
	rules := make([]Rule, 0, len(all))
	for r := range all {
		rules = append(rules, r)
	}
	sort.Slice(rules, func(i, j int) bool {
		if rules[i].Pattern != rules[j].Pattern {
			return rules[i].Pattern < rules[j].Pattern
		}
		return rules[i].Class < rules[j].Class
	})
	var out []partitionProblem
	add := func(cond, detail string, r Rule) { out = append(out, partitionProblem{cond, detail, r}) }
	for _, r := range rules {
		d, a, u := nd[r], na[r], nu[r]
		if d > 1 {
			add("duplicate-declared", fmt.Sprintf("declared %d times", d), r)
		}
		if a > 1 || u > 1 {
			add("duplicate", fmt.Sprintf("applied %d and unmatched %d times", a, u), r)
		}
		if a > 0 && u > 0 {
			add("overlap", "both applied and unmatched", r)
		}
		if d == 0 && a > 0 {
			add("extra-applied", "applied and not declared", r)
		}
		if d == 0 && u > 0 {
			add("extra-unmatched", "unmatched and not declared", r)
		}
		if d > 0 && a == 0 && u == 0 {
			add("missing", "declared and neither applied nor unmatched", r)
		}
	}
	return out
}

// configMount is check 8's mount checks on one admitted attempt and its
// document: the attempt and the document agree on whether a configuration
// was mounted; nothing undeclared was discovered; a mounted configuration's
// bytes are archived under the digest the attempt and the document name,
// parse as a configuration declaring the document's rules, are the
// repository's own, and passed the runner's digest check. It returns true
// once every one of these has run; a finding from any of them leaves the use
// not established (configUse).
func (bd *builder) configMount(t Target, at *Attempt, d *Doc, cu *ConfigUseRow) bool {
	if d.Config != nil && at.Config == "none" {
		bd.find("config-presence", "document-only", "configuration", t.ID(), "the document reports a configuration the run did not mount")
	}
	if d.Config == nil && at.Config != "none" {
		bd.find("config-presence", "attempt-only", "configuration", t.ID(), "the run mounted configuration %s and the document reports none", at.Config)
	}
	if len(at.Discovered) > 0 {
		bd.find("config-presence", "discovered", "configuration", t.ID(), "the run discovered %d configuration file(s), which this report does not verify", len(at.Discovered))
	}
	if d.Config != nil && at.Config != "none" {
		bd.configBytes(t.ID(), at, d, cu)
		// The configuration is the target's own repository's.
		var rec ConfigRecord
		if rb, ok := bd.ev.Files["configs/"+at.Config+"/record.json"]; ok && strict(rb, &rec) == nil && rec.Repository != t.Repository {
			bd.find("config-repo", "mismatch", "configuration", t.ID(), "the run mounted a configuration of %s", rec.Repository)
		}
		if at.ConfigDigestCheck != "ok" {
			bd.find("config-digest-check", "not-ok", "configuration", t.ID(), "the attempt's config_digest_check is %q", at.ConfigDigestCheck)
		}
	}
	return true
}

// moduleProvenance is one module decided by assertion, as configurations.tsv
// carries it: the module, then every rule that decided it, joined by " + ".
// §4.6: "`rules` is plural because two patterns of one class can both match
// a module".
func moduleProvenance(m DocModule) string {
	parts := make([]string, 0, len(m.Rules))
	for _, r := range m.Rules {
		parts = append(parts, assertionString(r))
	}
	return m.Module + " <- " + strings.Join(parts, " + ")
}

// aggregateChecks is check 10: per repository and per configuration its
// admitted targets' attempts mounted, the aggregate those targets pair
// with. No check assumes one configuration per repository.
func (bd *builder) aggregateChecks() {
	for i := range bd.m.Repositories {
		r := bd.m.Repositories[i]
		configs := map[string]bool{}
		for _, id := range bd.candOrder {
			if c := bd.cand[id]; c.t.Repository == r.Name && c.at != nil {
				configs[c.at.Config] = true
			}
		}
		if len(configs) == 0 {
			configs["-"] = true
		}
		for _, config := range sortedSet(configs) {
			key := aggKey(r.Name, config)
			bd.agg[key] = bd.aggregateUnder(r, config)
			bd.aggOrder = append(bd.aggOrder, key)
		}
	}
}

// aggregateUnder reads the aggregate of one repository under one
// configuration; its status is provisional until selection.
func (bd *builder) aggregateUnder(r Repository, config string) *aggCand {
	out := &aggCand{}
	row := AggregateRow{Repository: r.Name, OwnershipComplete: "-", Attempt: "-", Config: config, Earlier: "-"}
	defer func() { out.row = row }()
	if r.Class == "C" {
		row.Status, row.Why = "not_applicable", "class C: its target is already ./..., and §14.6's comparison applies to application repositories"
		if len(bd.ev.numbered("aggregates", r.Name)) > 0 {
			bd.find("aggregate-classc", "attempts", "aggregate", r.Name, "a class C repository has aggregate attempts")
		}
		return out
	}
	if r.Aggregate == nil {
		row.Status, row.Why = "undefined", "§14.5's explicit exception: no conforming repository aggregate under its registered contexts"
		// An exception for a repository other than cert-manager is not
		// checked here: the registration table's row check refuses it
		// before anything is written ("the §14.5 exception names
		// cert-manager alone", baseSchemas), so a finding here could never
		// reach the output (fixture review F7 at 99feb48).
		if len(bd.ev.numbered("aggregates", r.Name)) > 0 {
			bd.find("aggregate-exception-attempts", "attempts", "aggregate", r.Name, "a repository under §14.5's exception has aggregate attempts")
		}
		return out
	}
	subject := aggKey(r.Name, config)
	ctx, _ := registeredContext(r)
	// The aggregate's root is the main module root of each of its targets
	// where no workspace is in effect.
	if !hasWorkspace(ctx) {
		for _, t := range bd.m.Targets {
			if t.Repository != r.Name {
				continue
			}
			root, _, err := analysisRoot(t.GoMod, false)
			if err != nil || root != r.Aggregate.Workdir {
				bd.find("aggregate-root", "mismatch", "aggregate", subject, "the registered aggregate command's directory %q is not the main module root %q of %s", r.Aggregate.Workdir, root, t.ID())
			}
		}
	}
	if config == "-" {
		row.Status, row.Why, row.Cond = "unavailable", "no admitted target names a configuration to pair under", "no-target"
		return out
	}
	a, earlier, why := bd.latestAggregate(r.Name, config)
	row.Earlier = strings.Join(earlier, ",")
	if row.Earlier == "" {
		row.Earlier = "-"
	}
	if why != "" {
		row.Status, row.Why, row.Cond = "unavailable", why, "unreadable-attempt"
		return out
	}
	if a == nil {
		row.Status, row.Why, row.Cond = "unavailable", "no aggregate attempt under the targets' configuration", "no-attempt"
		return out
	}
	out.at = a
	row.Attempt = a.ID
	bd.checkAttemptProduced("aggregates/"+a.ID, a)
	d := bd.ev.Docs["aggregates/"+a.ID+"/stdout"]
	if d == nil {
		row.Status, row.Why, row.Cond = "unavailable", "the paired attempt produced no document", "document"
		return out
	}
	out.doc = d
	want, cond, err := renderTarget(r.Aggregate.Workdir, aggregateRoot(r.Aggregate.Workdir, hasWorkspace(ctx)), r.Aggregate.Patterns)
	if err != nil {
		bd.find("aggregate-target", cond, "aggregate", subject, "the registered aggregate command does not render: %v", err)
	}
	if err == nil && !equalStrings(d.Target, want) {
		bd.find("aggregate-target", "mismatch", "aggregate", subject, "aggregate target %v, the registered command's %v", d.Target, want)
	}
	for _, issue := range contextMismatch(ctx, d.Context) {
		bd.find("aggregate-context", issue.Cond, "aggregate", subject, "%s", issue.Detail)
	}
	if want := bd.aggregateModules(r.Name); !equalStrings(d.FirstPartyModules, want) {
		bd.find("aggregate-first-party", "mismatch", "aggregate", subject, "first_party_modules %q; the union of its targets' expected modules is %q", d.FirstPartyModules, want)
	}
	if d.Config == nil && a.Config != "none" {
		bd.find("aggregate-config", "document-missing", "aggregate", subject, "the run mounted %s and the document reports no configuration", a.Config)
	}
	if d.Config != nil && a.Config == "none" {
		bd.find("aggregate-config", "document-unexpected", "aggregate", subject, "the document reports a configuration the run did not mount")
	}
	if d.Config != nil && a.Config != "none" && d.Config.Digest != a.Config {
		bd.find("aggregate-config", "digest", "aggregate", subject, "the document reports %s; the run mounted %s", d.Config.Digest, a.Config)
	}
	if len(a.Discovered) > 0 {
		bd.find("aggregate-config", "discovered", "aggregate", subject, "the run discovered %d configuration file(s), which this report does not verify", len(a.Discovered))
	}
	// The applied and unmatched rules partition the declared ones, by
	// membership, configured or not: an unconfigured document declares
	// nothing, so any rule it applies or leaves unmatched is extra.
	var declaredAgg []Rule
	if d.Config != nil {
		declaredAgg = d.Config.DeclaredRules
	}
	for _, p := range partitionProblems(declaredAgg, d.AppliedRules, d.UnmatchedRules) {
		bd.find("aggregate-config", "partition-"+p.cond, "aggregate", subject, "rule %v: %s", p.rule, p.detail)
	}
	if a.Config != "none" {
		b, ok := bd.ev.Files["configs/"+a.Config+"/config.json"]
		if !ok || sha256Hex(b) != a.Config {
			bd.find("aggregate-config", "bytes", "aggregate", subject, "the mounted configuration %s is not archived under its digest", a.Config)
		}
		// Check 8 for a configured aggregate attempt: the document declares
		// the bytes' rules, the applied and unmatched rules partition them,
		// and the runner's digest check passed.
		if ok && d.Config != nil {
			if rules, err := configRules(b); err == nil && jsonOf(rules) != jsonOf(d.Config.DeclaredRules) {
				bd.find("aggregate-config", "rules", "aggregate", subject, "the bytes declare %v; the document %v", rules, d.Config.DeclaredRules)
			}
		}
		if a.ConfigDigestCheck != "ok" {
			bd.find("aggregate-config", "digest-check", "aggregate", subject, "the attempt's config_digest_check is %q", a.ConfigDigestCheck)
		}
	}
	row.Status, row.OwnershipComplete = "available", strconv.FormatBool(d.OwnershipComplete)
	row.RetainingViaLocal, row.ExternalPackages, row.DirectRoots = len(d.RetainingViaLocal()), d.ExternalPackages(), len(d.Roots)
	return out
}

var verdictForExit = map[int]string{0: "unchanged", 1: "changed", 3: "unscored"}

// comparisonChecks is check 11: comparisons.json and every checker record,
// each run authenticated against its archived inputs.
func (bd *builder) comparisonChecks() error {
	dir := "sessions/" + bd.opt.CompareSession
	b, err := bd.file(dir + "/comparisons.json")
	if err != nil {
		return err
	}
	var cs []Comparison
	if err := strict(b, &cs); err != nil {
		return refuse("comparison-json", "parse", "comparisons.json: %v", err)
	}
	// A target's dispositions, all of them. A target with more than one has
	// no disposition to read: neither the first nor the last is taken, a
	// third does not restore one, and nothing about it depends on their
	// order. The finding is the comparison's alone; the target's admission,
	// surface and configuration use do not depend on its disposition.
	all := map[string][]Comparison{}
	for _, c := range cs {
		all[c.Target] = append(all[c.Target], c)
	}
	byTarget := map[string]Comparison{}
	for _, id := range sortedKeysDispositions(all) {
		if ds := all[id]; len(ds) > 1 {
			bd.find("comparison-dup", "duplicate", "comparison", id, "comparisons.json has %d dispositions for the target, %s; none is read as its disposition", len(ds), dispositionList(ds))
			continue
		}
		byTarget[id] = all[id][0]
	}
	bd.disp, bd.dispositions = byTarget, all
	for _, t := range bd.m.Targets {
		if bd.assess[t.ID()].state == "admitted" {
			if len(all[t.ID()]) == 0 {
				bd.find("comparison-missing", "absent", "comparison", t.ID(), "an admitted target has no comparison disposition")
			}
		}
	}
	// A disposition is for a target of the manifest that admission lists;
	// stray admission records for a target the manifest lacks do not make
	// one expected.
	inManifest := map[string]bool{}
	for _, t := range bd.m.Targets {
		inManifest[t.ID()] = true
	}
	// A stray disposition's claims are disclosed, and establish no
	// admission and no comparison. For a target the manifest does not list
	// the finding is all that discloses them; for one of its targets
	// admission does not list, whose admission is undetermined, the one
	// disposition's status is also disclosed in membership.tsv's
	// comparison_admission (accounting).
	for _, id := range sortedKeysDispositions(all) {
		switch {
		case !inManifest[id]:
			bd.find("comparison-extra", "unknown", "comparison", id, "a comparison disposition for a target the manifest does not list, giving %s; disclosed here only, it establishes no admission and no comparison", dispositionList(all[id]))
		case bd.assess[id].entries == 0:
			bd.find("comparison-extra", "unknown", "comparison", id, "a comparison disposition for a target admission does not list, giving %s; disclosed, it establishes no admission and no comparison", dispositionList(all[id]))
		}
	}
	// The store's comparison records are exactly the runs comparisons.json
	// names, one per target.
	for _, s := range bd.ev.subjects("comparisons") {
		ns := bd.ev.numbered("comparisons", s)
		c, ok := byTarget[s]
		rec, _ := bd.rel(c.Record)
		if len(ns) != 1 {
			bd.find("comparison-records", "count", "comparison", s, "the store holds %d checker records %v", len(ns), ns)
		}
		if len(all[s]) == 0 {
			bd.find("comparison-records", "unnamed", "comparison", s, "comparisons.json names no disposition for a stored checker record")
		}
		if ok && len(ns) == 1 && rec != "comparisons/"+ns[0] {
			bd.find("comparison-records", "path", "comparison", s, "comparisons.json names another record; the store's is %s", ns[0])
		}
	}
	scopeID := ToolIdentity{}
	ib, err := bd.file(dir + "/tools/scopecheck.identity.json")
	if err != nil {
		return err
	}
	if err := strict(ib, &scopeID); err != nil {
		return refuse("comparison-tool-json", "parse", "tools/scopecheck.identity.json: %v", err)
	}
	for _, id := range bd.candOrder {
		tc := bd.cand[id]
		t, r := tc.t, tc.r
		c, ok := byTarget[id]
		cc := &compCand{disp: c, hasDisp: ok}
		bd.comp[id] = cc
		// The admitted attempt is the validated admission selection's
		// (admission); without one there is none to compare the run's
		// target input with, and the selection's findings say why.
		admittedAt := "-"
		if tc.sel != "" {
			admittedAt = tc.sel
		}
		cc.row = ComparisonRow{Target: id, Repository: t.Repository, Record: "-", Exit: "-", TargetAttempt: admittedAt,
			AggregateAttempt: "-", PairsTarget: noValue, PairsAggregate: noValue, OnlyTarget: noValue, OnlyAggregate: noValue,
			TargetExternal: noValue, AggregateExternal: noValue, Authenticated: "-"}
		if ok && c.Admission != "eligible" {
			bd.find("comparison-admission", "mismatch", "comparison", id, "the disposition was made under admission %q; the target's records give eligible", c.Admission)
		}
		if ok && c.Aggregate.Repository != t.Repository {
			bd.find("comparison-aggregate-repository", "mismatch", "comparison", id, "the disposition's aggregate is %s's", c.Aggregate.Repository)
		}
		switch {
		case r.Class == "C":
			if ok && c.Outcome != "not_applicable" {
				bd.find("comparison-classc", "outcome", "comparison", id, "class C disposition is %q", c.Outcome)
			}
			if ok && c.Ratio != "not_applicable" {
				bd.find("comparison-classc", "ratio", "comparison", id, "class C ratio is %q", c.Ratio)
			}
			if ok && c.Record != "" {
				bd.find("comparison-classc", "record", "comparison", id, "a class C disposition names a checker record")
			}
			continue
		case r.Aggregate == nil:
			if ok && !strings.HasPrefix(c.Outcome, "undefined: ") {
				bd.find("comparison-exception", "outcome", "comparison", id, "exception disposition is %q", c.Outcome)
			}
			if ok && !strings.HasPrefix(c.Ratio, "undefined: ") {
				bd.find("comparison-exception", "ratio", "comparison", id, "exception ratio is %q", c.Ratio)
			}
			if ok && c.Record != "" {
				bd.find("comparison-exception", "record", "comparison", id, "an exception disposition names a checker record")
			}
			continue
		}
		config := "-"
		if tc.at != nil {
			config = tc.at.Config
		}
		if ag := bd.agg[aggKey(t.Repository, config)]; ag != nil && ag.at != nil {
			cc.row.AggregateAttempt = ag.at.ID
		}
		if ok && tc.at != nil && c.Aggregate.Config != config {
			bd.find("comparison-pairing", "config", "comparison", id, "comparisons.json pairs under configuration %s; the target ran under %s", c.Aggregate.Config, config)
		}
		// A run is authenticated against the validated admitted attempt;
		// a target without one has none to hold the run's target input to,
		// its surface is not an input, and its comparison is not_validated
		// without its run being read.
		if ok && c.Record != "" && tc.sel != "" {
			if err := bd.authenticateRun(id, c, cc, scopeID); err != nil {
				return err
			}
		}
	}
	return nil
}

func sortedKeysDispositions(m map[string][]Comparison) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// dispositionList is a target's dispositions as comparisons.json gives
// them, sorted, so that a finding naming them does not depend on their
// order.
func dispositionList(ds []Comparison) string {
	var listed []string
	for _, d := range ds {
		listed = append(listed, fmt.Sprintf("admission %s, outcome %q", d.Admission, d.Outcome))
	}
	sort.Strings(listed)
	return strings.Join(listed, "; ")
}

// authenticateRun checks one checker record: the tool that ran, the two
// inputs it was given, its exit, its outcome and its output. A verdict
// (exit 0, 1 or 3) must be the record set ADR-0005 fixes, recomputed from
// the two archived documents, with a standard error that is exactly the
// warnings those documents give and the recorded warnings those lines, so
// usually empty. A refusal
// (exit 2) must be the runner's: no output, and every standard error line
// a non-warning `scopecheck: ` diagnostic. Any other run is a checker
// failure, and must be recorded by both records exactly as the runner
// records one. Which of the three a run is follows from its exit status,
// output and standard error, as the runner decides it; a recorded outcome
// that disagrees does not authenticate.
func (bd *builder) authenticateRun(id string, c Comparison, cc *compCand, scopeID ToolIdentity) error {
	row := &cc.row
	fail := func(check, cond, format string, a ...any) {
		cc.problems = append(cc.problems, check+"/"+cond)
		bd.find(check, cond, "comparison", id, format, a...)
	}
	rec, ok := bd.rel(c.Record)
	if !ok {
		fail("run-record", "absent", "the named checker record is not under the store")
		return nil
	}
	// A record the store does not hold is this comparison's finding, not a
	// refusal of the run: nothing was read, and the comparison alone is
	// out (comparison-records also reports the store's count).
	if _, held := bd.ev.Files[rec+"/exit"]; !held {
		fail("run-record", "missing", "comparisons.json names checker record %s, which the store does not hold", bd.member(rec))
		return nil
	}
	cc.runChecked = true
	row.Record = bd.member(rec)
	var run CheckerRun
	if err := strict(bd.ev.Files[rec+"/comparison.json"], &run); err != nil {
		fail("run-json", "parse", "comparison.json: %v", err)
	}
	exit, err := strconv.Atoi(strings.TrimSpace(string(bd.ev.Files[rec+"/exit"])))
	if err != nil {
		return refuse("run-exit-file", "parse", "%s/exit: %v", rec, err)
	}
	row.Exit = strconv.Itoa(exit)
	if c.Exit == nil {
		fail("run-exit-recorded", "absent", "comparisons.json records no exit, exit file %d", exit)
	}
	if c.Exit != nil && *c.Exit != exit {
		fail("run-exit-recorded", "differs", "comparisons.json exit %d, exit file %d", *c.Exit, exit)
	}
	sc := "sessions/" + bd.opt.CompareSession + "/tools/scopecheck"
	if len(run.Argv) != 3 {
		fail("run-argv", "length", "argv has %d elements", len(run.Argv))
		run.Argv = append(run.Argv, "", "", "")
	}
	if p, _ := bd.rel(run.Argv[0]); p != sc {
		fail("run-tool-path", "mismatch", "the checker that ran is not the session's archived scopecheck")
	}
	if run.Scopecheck != scopeID {
		fail("run-tool-record", "mismatch", "the run's recorded checker identity is not the session's archived scopecheck identity")
	}
	_, archived := bd.ev.Digest[sc]
	if !archived {
		fail("run-tool-bytes", "absent", "the session's scopecheck is not archived")
	}
	if archived && bd.ev.Digest[sc] != scopeID.SHA256 {
		fail("run-tool-bytes", "mismatch", "the session's scopecheck bytes hash to %s, its identity says %s", bd.ev.Digest[sc], scopeID.SHA256)
	}
	if cond, err := checkTool(run.Scopecheck, "scopecheck", bd.opt.ToolsCommit); err != nil {
		fail("run-tool-identity", cond, "scopecheck: %v", err)
	}
	tgt, _ := bd.rel(run.Argv[1])
	agg, _ := bd.rel(run.Argv[2])
	if tgt != "attempts/"+row.TargetAttempt+"/stdout" {
		fail("run-target-input", "path", "the target input is not the admitted attempt %s", row.TargetAttempt)
	}
	if run.TargetAttempt != row.TargetAttempt {
		fail("run-target-input", "recorded", "the run records target attempt %s, not the admitted %s", run.TargetAttempt, row.TargetAttempt)
	}
	if agg != "aggregates/"+row.AggregateAttempt+"/stdout" {
		fail("run-aggregate-input", "path", "the aggregate input is not the paired aggregate %s", row.AggregateAttempt)
	}
	if run.AggregateAttempt != row.AggregateAttempt {
		fail("run-aggregate-input", "recorded", "the run records aggregate attempt %s, not the paired %s", run.AggregateAttempt, row.AggregateAttempt)
	}
	out := string(bd.ev.Files[rec+"/stdout"])
	stderr := string(bd.ev.Files[rec+"/stderr"])
	if run.Outcome != c.Outcome {
		fail("run-outcome-record", "mismatch", "comparison.json outcome %q; comparisons.json %q", run.Outcome, c.Outcome)
	}
	// The runner records as warnings exactly the stderr lines scopecheck
	// printed as warnings (internal/corpusownership/compare.go); the
	// record is held to the stderr, line for line.
	var printed []string
	for _, l := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(l, warningPrefix) {
			printed = append(printed, l)
		}
	}
	recordedOK := equalStrings(nonNilStrings(c.Warnings), nonNilStrings(printed))
	if !recordedOK {
		fail("run-warnings", "mismatch", "comparisons.json records warnings %q; the stderr's are %q", c.Warnings, printed)
	}
	// The accepted runner's classification of the run, from its exit
	// status, output and standard error (internal/corpusownership/compare.go,
	// compareTarget): a verdict where the exit is a verdict's and the last
	// line is that verdict's; a refusal at exit 2 with no output and only
	// scopecheck's own non-warning diagnostics; anything else a checker
	// failure. Each recorded outcome is held to it: a verdict exit alone
	// establishes no verdict, and a recorded checker failure is never read
	// as one.
	v, scored := verdictForExit[exit]
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	last := lines[len(lines)-1]
	switch {
	case scored && last == "verdict\t"+v:
		if c.Outcome != v {
			fail("run-outcome", "mismatch", "comparisons.json outcome %q; the exit and the last line give %q", c.Outcome, v)
		}
		td, ad := bd.ev.Docs[tgt], bd.ev.Docs[agg]
		if td == nil {
			fail("run-inputs-parse", "target", "the target input does not parse")
		}
		if ad == nil {
			fail("run-inputs-parse", "aggregate", "the aggregate input does not parse")
		}
		// §14.6: the checker "refuses differing graph-affecting context
		// inputs (§2.2.2), while a toolchain difference produces a
		// warning". A verdict's standard error is exactly the warnings its
		// two input documents give, each line as scopecheck prints it, and
		// nothing else; any other byte fails the run. A warning alone does
		// not; it is disclosed with the comparison. Whether the documents
		// may differ in toolchain at all is the registration's question,
		// checked on each document against its registered context (checks 6
		// and 10), not here.
		wantStderr := ""
		var warned []string
		if td != nil && ad != nil {
			for _, w := range expectedWarnings(td, ad) {
				wantStderr += warningPrefix + w + "\n"
				warned = append(warned, w)
			}
		}
		stderrOK := td != nil && ad != nil && stderr == wantStderr
		if td != nil && ad != nil && !stderrOK {
			// A failed run's diagnostic, not a disclosure: what was expected
			// against what the standard error holds.
			fail("run-stderr", "unexpected", "stderr is not exactly the warnings its two inputs give: %d expected; %d warning lines and %d other non-empty lines printed",
				len(warned), len(printed), nonEmptyLines(stderr)-len(printed))
		}
		if stderrOK && recordedOK {
			for _, l := range printed {
				cc.warnings = append(cc.warnings, strings.TrimPrefix(l, warningPrefix))
			}
		}
		if td != nil && ad != nil {
			want, onlyT, onlyA, verdict := expectedOutput(td, ad)
			row.PairsTarget, row.PairsAggregate, row.OnlyTarget, row.OnlyAggregate = len(td.Pairs()), len(ad.Pairs()), onlyT, onlyA
			if out != want {
				fail("run-output", "mismatch", "stdout is not the relation difference of its two inputs")
			}
			if verdict != v {
				fail("run-verdict", "mismatch", "the inputs give verdict %s; the run %s", verdict, v)
			}
		}
		if (td == nil || ad == nil) && stderr != "" {
			fail("run-stderr", "nonempty", "stderr is not empty and its inputs give no warnings to hold it to")
		}
		cc.verdict = v
	case exit == 2 && out == "" && onlyRefusal(stderr):
		// The runner's refusal: no comparison was made.
		if c.Outcome != "refused: "+strings.TrimSpace(stderr) {
			fail("run-refusal", "outcome", "the refusal's recorded outcome is not its stderr")
		}
		cc.verdict = "refused"
	default:
		// A checker failure, as the runner records one, "checker_failure:
		// exit N " and the start error (internal/corpusownership/store.go,
		// execReal). A process that exited with a status N >= 0 has no start
		// error, so the outcome is exactly that. Exit -1 is Go's ExitCode for
		// a process terminated by a signal, with no start error, and also
		// execReal's value for one that could not be started, with one; the
		// record does not keep the start error, so after "exit -1 " it may be
		// empty or not, and which of the two happened is not read from it.
		failure := fmt.Sprintf("checker_failure: exit %d ", exit)
		switch {
		case exit >= 0 && c.Outcome == failure, exit == -1 && strings.HasPrefix(c.Outcome, failure):
			cc.verdict = "checker_failure"
		case scored && c.Outcome == v:
			fail("run-last-line", "mismatch", "exit %d with last line %q is no verdict: the runner records a checker failure, and the record says %s", exit, last, v)
		case exit == 2 && strings.HasPrefix(c.Outcome, "refused: ") && out != "":
			fail("run-refusal", "stdout", "a refusal has output")
		case exit == 2 && strings.HasPrefix(c.Outcome, "refused: "):
			fail("run-refusal", "stderr", "a refusal's stderr is not only scopecheck's own non-warning diagnostics")
		case strings.HasPrefix(c.Outcome, "checker_failure: "):
			fail("run-failure", "exit", "the recorded checker failure %q is not the runner's record of exit %d", c.Outcome, exit)
		default:
			fail("run-exit-verdict", "unknown", "exit %d with outcome %q is neither a verdict, a refusal nor the runner's record of a checker failure", exit, c.Outcome)
		}
	}
	return nil
}

// warningPrefix begins every warning line scopecheck prints
// (internal/scopecheck/scopecheck.go, fmt.Fprintln(stderr, "scopecheck:
// warning:", w)).
const warningPrefix = "scopecheck: warning: "

// expectedWarnings are the warnings scopecheck prints for two documents: one
// where their effective_context toolchains differ, either absent, worded
// as internal/scopecheck/compare.go words it, each value its canonical JSON
// or "absent". TestWarningTextIsScopechecks holds this to the checker's own
// output.
func expectedWarnings(t, a *Doc) []string {
	value := func(d *Doc) (string, bool) {
		raw, ok := d.Context["toolchain"]
		if !ok {
			return "", false
		}
		c, err := canonicalJSON(raw)
		if err != nil {
			return string(raw), true
		}
		return c, true
	}
	tv, tok := value(t)
	av, aok := value(a)
	if tok && aok && tv == av {
		return nil
	}
	orAbsent := func(v string, ok bool) string {
		if !ok {
			return "absent"
		}
		return v
	}
	return []string{fmt.Sprintf("the documents' toolchains differ, %s and %s; §2.2.2 reports this as a warning, not an incompatibility",
		orAbsent(tv, tok), orAbsent(av, aok))}
}

func nonEmptyLines(s string) int {
	n := 0
	for _, l := range strings.Split(s, "\n") {
		if l != "" {
			n++
		}
	}
	return n
}

// warningsCell is the verified warnings of an authenticated record as
// comparisons.tsv carries them: a JSON array of strings, one per warning, so
// that no separator can collide with a warning's own text.
func warningsCell(ws []string) string {
	if len(ws) == 0 {
		return ""
	}
	b, _ := json.Marshal(ws)
	return string(b)
}

func nonNilStrings(xs []string) []string {
	if xs == nil {
		return []string{}
	}
	return xs
}

// onlyRefusal is the runner's test of a refusal's standard error: at least
// one line, every line written by scopecheck, none a warning
// (internal/corpusownership/compare.go, onlyRefusal).
func onlyRefusal(stderr string) bool {
	if stderr == "" {
		return false
	}
	for _, l := range strings.Split(strings.TrimRight(stderr, "\n"), "\n") {
		if !strings.HasPrefix(l, "scopecheck: ") || strings.HasPrefix(l, "scopecheck: warning:") {
			return false
		}
	}
	return true
}

// selectInputs runs once every check has: it selects each calculation's
// inputs by what they depend on and writes the target, configuration,
// aggregate and comparison rows.
func (bd *builder) selectInputs() {
	for _, id := range bd.candOrder {
		c := bd.cand[id]
		c.valid, c.cause = bd.surfaceValid(c)
		c.configUse = bd.configUse(c)
		if c.valid {
			bd.b.Targets = append(bd.b.Targets, c.row)
			bd.b.Configurations = append(bd.b.Configurations, c.cu)
		}
	}
	for _, key := range bd.aggOrder {
		a := bd.agg[key]
		if a.row.Status == "available" {
			if why := bd.aggregateInvalid(key, a); why != "" {
				a.row.Status, a.row.Why, a.row.Cond, a.row.OwnershipComplete = "unavailable", "the paired attempt "+a.at.ID+" fails validation: "+why, "validation", "-"
			}
		}
		bd.b.Aggregates = append(bd.b.Aggregates, a.row)
	}
	for _, id := range bd.candOrder {
		bd.b.Comparisons = append(bd.b.Comparisons, bd.comparisonRow(id))
	}
}

// surfaceValid says whether a target's surface is an input: every check of
// its own evidence and of what it depends on passed.
func (bd *builder) surfaceValid(c *targetCand) (bool, string) {
	id := c.t.ID()
	inv := bd.inv
	switch {
	case !c.built:
		return false, c.why
	case inv.any(scopeGlobal):
		return false, "archive-wide findings"
	case inv.any(scopeAdmission) || inv.has(scopeSession, bd.opt.AdmitSession):
		return false, "findings on the admission"
	case inv.has(scopeTarget, id):
		return false, "findings on the target"
	case inv.has(scopeAttempt, "attempts/"+c.at.ID):
		return false, "findings on its admitted attempt " + c.at.ID
	case inv.has(scopeSession, c.at.Session):
		return false, "findings on session " + c.at.Session
	case c.at.Config != "none" && (inv.has(scopeConfig, c.at.Config) || inv.has(scopeSession, bd.configSession[c.at.Config])):
		return false, "findings on configuration " + c.at.Config
	}
	return true, ""
}

// configUseChecks are the target checks of check 8 that bear on whether
// the admitted attempt mounted the configuration it records: the attempt
// and its document agree on a mount, the bytes are the digest's, the
// configuration is the repository's, and the runner's digest check passed.
// The observation checks and the assertion-list checks are about the
// runner's admission, not about the mount.
var configUseChecks = map[string]bool{"config-presence": true, "config-bytes": true, "config-repo": true, "config-digest-check": true}

// configUse is a runner-admitted target's configuration use, "true" or
// "false", where validated evidence establishes it: the validated admission
// selection (admission), the admitted attempt it selects, that attempt's
// record and its document, the mounted configuration's archived identity
// and the sessions that ran and archived them, with no finding against any
// of them; and "" where it is not established. The runner's admission
// observation is not that evidence, so a finding against the observation
// alone leaves the use established, and a target whose surface is not
// counted for another reason keeps its established use. For a counted
// target it is its targets.tsv configured.
func (bd *builder) configUse(c *targetCand) string {
	// Positive evidence first: the admission selection is validated, and
	// the mount checks ran on the attempt it selects. A target whose
	// admitted attempt is not established, or that left the checks before
	// its document was read, has none.
	if c.sel == "" || c.at == nil || c.at.ID != c.sel || !c.mountChecked {
		return ""
	}
	inv := bd.inv
	switch {
	case inv.any(scopeGlobal), inv.any(scopeAdmission), inv.has(scopeSession, bd.opt.AdmitSession),
		inv.has(scopeAttempt, "attempts/"+c.at.ID), inv.has(scopeSession, c.at.Session):
		return ""
	case c.at.Config != "none" && (inv.has(scopeConfig, c.at.Config) || inv.has(scopeSession, bd.configSession[c.at.Config])):
		return ""
	}
	for _, f := range inv.list(scopeTarget, c.t.ID()) {
		if check, _, _ := strings.Cut(f, "/"); configUseChecks[check] {
			return ""
		}
	}
	return strconv.FormatBool(c.at.Config != "none")
}

// aggregateInvalid says why an aggregate with a document is not an input,
// or "".
func (bd *builder) aggregateInvalid(key string, a *aggCand) string {
	inv := bd.inv
	switch {
	case inv.any(scopeGlobal):
		return "archive-wide findings"
	case inv.has(scopeAggregate, key):
		return "findings on the aggregate"
	case inv.has(scopeAttempt, "aggregates/"+a.at.ID):
		return "findings on the attempt"
	case inv.has(scopeSession, a.at.Session):
		return "findings on session " + a.at.Session
	case a.at.Config != "none" && (inv.has(scopeConfig, a.at.Config) || inv.has(scopeSession, bd.configSession[a.at.Config])):
		return "findings on configuration " + a.at.Config
	}
	return ""
}

// comparisonRow is one admitted target's comparison, once its inputs are
// selected. Every outcome is explicit: changed, unchanged or unscored (an
// authenticated verdict); refused or checker_failure (an authenticated
// record of no comparison); unauthenticated; unavailable (no validated
// aggregate); not_validated (the target's surface is not an input);
// not_applicable (class C); undefined (§14.5's exception).
func (bd *builder) comparisonRow(id string) ComparisonRow {
	row := bd.comparisonOutcome(id)
	// Warnings are disclosed only where the record authenticated: the
	// checker's own output, verified, not what the documents imply.
	if cc := bd.comp[id]; row.Authenticated == "yes" {
		row.Warnings = warningsCell(cc.warnings)
	}
	return row
}

func (bd *builder) comparisonOutcome(id string) ComparisonRow {
	tc, cc := bd.cand[id], bd.comp[id]
	row := cc.row
	clearRun := func() {
		row.PairsTarget, row.PairsAggregate, row.OnlyTarget, row.OnlyAggregate = noValue, noValue, noValue, noValue
	}
	if !tc.valid {
		row.Outcome, row.RatioStatus = "not_validated", "N/A: target not validated"
		row.TargetExternal, row.AggregateExternal = noValue, noValue
		if row.Authenticated == "-" && cc.runChecked {
			row.Authenticated = authLabel(cc, bd.runFindings(id))
		}
		clearRun()
		return row
	}
	row.TargetExternal = tc.row.ExternalPackages
	switch {
	case tc.r.Class == "C":
		row.Outcome, row.RatioStatus = "not_applicable", "not_applicable: class C"
		clearRun()
		return row
	case tc.r.Aggregate == nil:
		row.Outcome, row.RatioStatus = "undefined", "undefined: §14.5 exception"
		clearRun()
		return row
	}
	ag := bd.agg[aggKey(tc.t.Repository, tc.at.Config)]
	if ag == nil || ag.row.Status != "available" {
		why, cond := "no aggregate row under the target's configuration", "no-row"
		if ag != nil {
			why, cond = ag.row.Why, ag.row.Cond
		}
		bd.find("comparison-no-aggregate", cond, "comparison", id, "no aggregate is available: %s", why)
		row.Outcome, row.RatioStatus, row.AggregateExternal = "unavailable", "N/A: no aggregate available", noValue
		if cc.runChecked {
			row.Authenticated = authLabel(cc, bd.runFindings(id))
		}
		clearRun()
		return row
	}
	row.AggregateAttempt = ag.at.ID
	row.AggregateExternal = ag.row.ExternalPackages
	row.RatioStatus = ratioStatus(tc.row.ExternalPackages, ag.row)
	if cc.hasDisp {
		if want := ratioString(tc.row.ExternalPackages, ag.row); want != cc.disp.Ratio {
			bd.find("comparison-ratio", "mismatch", "comparison", id, "comparisons.json ratio %q; the documents give %q", cc.disp.Ratio, want)
		}
		if cc.disp.Aggregate.Attempt != ag.at.ID {
			bd.find("comparison-pairing", "attempt", "comparison", id, "comparisons.json pairs aggregate %q; the store's latest under %s is %s", cc.disp.Aggregate.Attempt, tc.at.Config, ag.at.ID)
		}
		if cc.disp.Aggregate.Status != "available" {
			bd.find("comparison-pairing", "status", "comparison", id, "comparisons.json records aggregate status %q; the store's is available", cc.disp.Aggregate.Status)
		}
	}
	// An archive-wide finding never reaches here: it makes every target's
	// surface not an input (surfaceValid), and the comparison is
	// not_validated above. What remains is the comparison session and the
	// comparison's own checks.
	inv := bd.inv
	compBad := inv.any(scopeCompare) || inv.has(scopeSession, bd.opt.CompareSession) || inv.has(scopeComparison, id)
	switch {
	case !cc.runChecked:
		// No checker record was read: no disposition was selected, or the
		// one selected names none the store holds. The label names the
		// findings that say why, where there are any.
		row.Outcome, row.Authenticated = "unauthenticated", authLabel(cc, bd.runFindings(id))
		if row.Authenticated == "yes" {
			row.Authenticated = "no: no checker record was read"
		}
		clearRun()
	case compBad || len(cc.problems) > 0 || cc.verdict == "":
		// The label names every finding that took the comparison out: its
		// own, and the comparison session's.
		row.Outcome, row.Authenticated = "unauthenticated", authLabel(cc, bd.runFindings(id))
		if row.Authenticated == "yes" {
			row.Authenticated = "no: no verdict was read"
		}
		clearRun()
	default:
		row.Outcome, row.Authenticated = cc.verdict, "yes"
		if _, isVerdict := map[string]bool{"changed": true, "unchanged": true, "unscored": true}[cc.verdict]; !isVerdict {
			clearRun()
		}
	}
	return row
}

// runFindings are the findings against a comparison's checker run: its own,
// and the comparison session's, which every run depends on.
func (bd *builder) runFindings(id string) []string {
	inv := bd.inv
	return append(append(append([]string(nil), inv.list(scopeComparison, id)...), inv.list(scopeCompare, "")...),
		inv.list(scopeSession, bd.opt.CompareSession)...)
}

// authLabel names what did not authenticate, by check and condition.
func authLabel(cc *compCand, comparisonFindings []string) string {
	seen := map[string]bool{}
	var parts []string
	for _, p := range append(append([]string(nil), cc.problems...), comparisonFindings...) {
		if !seen[p] {
			seen[p] = true
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return "yes"
	}
	return "no: " + strings.Join(parts, ", ")
}

// accounting is the membership table: every registered row, what became of
// it, and why each admitted target is or is not counted and compared.
func (bd *builder) accounting() {
	inManifest := map[int]bool{}
	for _, t := range bd.m.Targets {
		inManifest[t.Row] = true
	}
	comp := map[string]ComparisonRow{}
	for _, c := range bd.b.Comparisons {
		comp[c.Target] = c
	}
	for _, r := range bd.rows {
		row := MemberRow{Row: r.Row, Target: r.ID(), Repository: r.Repo, Disposition: r.Disposition,
			InManifest: inManifest[r.Row], Latest: "-", Admission: "-", Configured: "-", ComparisonAdmission: "-", ComparisonOutcome: "-", Readable: true}
		ns := bd.ev.numbered("attempts", r.ID())
		row.Attempts = len(ns)
		row.Unreadable = len(bd.unreadable[r.ID()])
		row.ComparisonRecords = len(bd.ev.numbered("comparisons", r.ID()))
		// Three facts, each from its own evidence, which the accounting
		// below renders and decides none of: whether the row is in the
		// reporting sample (outsideSample: its collection disposition and
		// the manifest); its admission assessment (admission), which every
		// row in the sample has; and whether its attempts are readable. A
		// dropped row outside the manifest is outside the sample whatever
		// admission records name it: they are findings (admission-extra),
		// its status is kept in the admission column as they give it, and
		// it has no admission state.
		outside := outsideSample(r.Disposition, inManifest[r.Row])
		as, assessed := bd.assess[r.ID()]
		row.AdmissionState, row.AdmittedAttempt = "-", "-"
		if as.status != "" {
			row.Admission = as.status
		}
		if assessed && !outside {
			row.AdmissionState = as.state
			if as.attempt != "" {
				row.AdmittedAttempt = as.attempt
			}
		}
		// The configured column is the validated configuration use of a
		// runner-admitted target, "-" where it is not established; never
		// the admission observation's own claim.
		if c := bd.cand[r.ID()]; c != nil && c.configUse != "" {
			row.Configured = c.configUse
		}
		if c, ok := comp[r.ID()]; ok {
			row.ComparisonOutcome = c.Outcome
		}
		// The comparison session's status for a target of the manifest, its
		// one disposition's, disclosed whatever the target's admission
		// state; "-" where it has none, several, or is no target of the
		// manifest, whose disposition is stray and disclosed only in its
		// finding (comparison-extra).
		if d, ok := bd.disp[r.ID()]; ok && inManifest[r.Row] {
			row.ComparisonAdmission = "unknown"
			if admissionStatuses[d.Admission] {
				row.ComparisonAdmission = d.Admission
			}
		}
		// The checks whose evidence does not depend on readability or on
		// how the row is accounted run first, for every row they concern.
		if !r.Accepted {
			if row.Attempts > 0 {
				bd.find("accounting-dropped", "attempts", "membership", r.ID(), "a row the record disposes %s has attempts", r.Disposition)
			}
			if row.ComparisonRecords > 0 {
				bd.find("accounting-dropped", "records", "membership", r.ID(), "a row the record disposes %s has checker records", r.Disposition)
			}
		}
		if !outside && as.state == "not_admitted" {
			bd.notAdmittedChecks(r.ID(), as, row.ComparisonRecords)
		}
		if row.Unreadable > 0 && !outside {
			row.Readable = false
			row.Accounting = unreadableAccounting(bd.unreadable[r.ID()])
			bd.b.Membership = append(bd.b.Membership, row)
			continue
		}
		// Attempts of a subject the manifest does not list are never read
		// (store-subject reports them), so their purposes are not known
		// and the row's per-purpose cells are absent.
		read := true
		for _, id := range ns {
			read = read && bd.atts["attempts/"+id] != nil
		}
		row.Readable = read
		if len(ns) > 0 && read {
			row.Latest = ns[len(ns)-1]
		}
		for i, id := range ns {
			at := bd.atts["attempts/"+id]
			if at == nil {
				break
			}
			switch at.Purpose {
			case "initial":
				row.Initial++
			case "rerun":
				row.Reruns++
			case "configured":
				row.ConfiguredAttempts++
				if i == 0 {
					row.ConfiguredFirst++
				} else {
					row.ConfiguredReruns++
				}
			default:
				row.OtherPurpose++
			}
		}
		if row.OtherPurpose > 0 {
			bd.find("attempt-purpose", "sum", "membership", r.ID(), "%d initial, %d rerun and %d configured attempts do not sum to %d; %d have another purpose", row.Initial, row.Reruns, row.ConfiguredAttempts, row.Attempts, row.OtherPurpose)
		}
		switch {
		case outside:
			row.Accounting = "not collected: " + r.Disposition + " in the collection record"
		case as.state == "undetermined":
			row.Accounting = "admission undetermined: " + as.why
		case as.state == "not_admitted" && as.status == "":
			row.Accounting = "not admitted: " + as.why
		case as.state == "not_admitted":
			row.Accounting = "not admitted: " + as.status
		// What remains is admitted, and an admitted target is one of the
		// manifest's (an accepted row the manifest lacks is undetermined
		// above), which targetChecks gives a candidate.
		case !bd.cand[r.ID()].valid:
			row.Accounting = "not counted: " + bd.cand[r.ID()].cause
		default:
			row.Accounting = accountingOf(row.ComparisonOutcome)
		}
		bd.b.Membership = append(bd.b.Membership, row)
	}
}

// outsideSample says whether a collection row is outside the reporting
// sample: a row the record dropped that the manifest does not include. A
// dropped row the manifest includes is in the sample, a contradiction the
// manifest-includes-dropped finding reports; an accepted row the manifest
// lacks is an expected target missing from it, in the intended population,
// which manifest-lacks-row reports.
func outsideSample(disposition string, inManifest bool) bool {
	return disposition == "DROPPED (unbuildable)" && !inManifest
}

// notAdmittedChecks are an established non-admission's own checks, run
// whatever its readability and however it is accounted: no checker record,
// and a disposition that is the comparison session's record of no
// comparison (internal/corpusownership/compare.go, compareTarget, which for
// a status other than eligible writes its outcome and ratio and neither a
// record nor a scopecheck exit), under a status its fresh assessment can
// give. The comparison session reassesses each target (compare, which calls
// admitTarget without the owner's exclusions, so never final_exclusion,
// which only applyExclusions sets), so its status may be another
// recognised reason than the admission session's: that is disclosed
// (membership.tsv's comparison_admission), no vote on the admission
// assessment and no finding, a reporting direction relayed through the
// owner's session brief of 2026-10-22. What contradicts is reported against
// the comparison. A missing disposition is one finding; several are the
// comparison-dup finding and none is read. Of the one disposition, the
// admission status, the checker record, the scopecheck exit and warnings,
// the outcome and the ratio are held to the runner's record of no
// comparison; its target is the one it was read for, and its aggregate,
// which nothing reads for a target not admitted, is not checked.
func (bd *builder) notAdmittedChecks(id string, as admissionAssessment, records int) {
	reason := as.status
	if reason == "" {
		reason = as.why
	}
	if records > 0 {
		bd.find("accounting-not-admitted", "records", "membership", id, "a target not admitted (%s) has checker records", reason)
	}
	if len(bd.dispositions[id]) > 1 {
		return
	}
	d, ok := bd.disp[id]
	if !ok {
		bd.find("accounting-not-admitted", "no-disposition", "membership", id, "a target not admitted (%s) has no comparison disposition", reason)
		return
	}
	if d.Admission == "eligible" || d.Admission == "final_exclusion" || !admissionStatuses[d.Admission] {
		bd.find("comparison-admission", "not-admitted", "comparison", id, "the comparison session gives admission %q, which its fresh assessment of a target the admission session did not admit (%s) cannot give", d.Admission, reason)
	}
	if d.Record != "" || d.Exit != nil || len(d.Warnings) > 0 {
		exit := "none"
		if d.Exit != nil {
			exit = strconv.Itoa(*d.Exit)
		}
		bd.find("accounting-not-admitted", "disposition-run", "membership", id, "a target not admitted (%s) has a disposition recording a checker run: record %q, scopecheck exit %s, %d scopecheck warnings", reason, d.Record, exit, len(d.Warnings))
	}
	if want := "not_compared: target not admitted (" + d.Admission + ")"; d.Outcome != want {
		bd.find("accounting-not-admitted", "outcome", "membership", id, "a target not admitted (%s) has disposition %q under admission %q", reason, d.Outcome, d.Admission)
	}
	if d.Ratio != "N/A: target not admitted" {
		bd.find("accounting-not-admitted", "ratio", "membership", id, "a target not admitted (%s) has ratio %q", reason, d.Ratio)
	}
}

// accountingOf is what became of a counted target's comparison.
func accountingOf(outcome string) string {
	switch outcome {
	case "changed", "unchanged", "unscored":
		return "compared: one checker run"
	case "refused":
		return "checker run: refused, no comparison made"
	case "checker_failure":
		return "checker run: failed, no comparison made"
	case "not_applicable":
		return "no checker run: class C, outside §14.6's application comparison"
	case "undefined":
		return "no checker run: cert-manager's §14.5 exception"
	case "unavailable":
		return "not compared: no validated aggregate"
	case "unauthenticated":
		return "not compared: the comparison did not authenticate"
	}
	return "not compared: no comparison row"
}

// unreadableAccounting is the accounting of a target with unreadable
// attempts, which names them in the store's numeric order.
func unreadableAccounting(attempts []string) string {
	return "unreadable: attempt " + strings.Join(attempts, ",") + " (see findings)"
}
