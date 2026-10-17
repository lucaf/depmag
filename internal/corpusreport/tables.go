package main

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The tables are tab-separated, one header line, one row per line, no
// quoting: a cell never holds a tab or a newline (cell refuses one). A list
// is joined with ";" or ",", as its column's name says. "-" is the absent
// value, admitted only where a table's schema says (check 12, readBase).

type table struct {
	name   string
	header []string
	rows   [][]string
}

func cell(v any) string {
	var s string
	switch x := v.(type) {
	case string:
		s = x
	case int:
		s = strconv.Itoa(x)
	case bool:
		s = strconv.FormatBool(x)
	case *big.Rat:
		if x == nil {
			return "-"
		}
		s = exact(x)
	case *Frac:
		if x == nil {
			return "-"
		}
		s = x.String()
	case []string:
		s = strings.Join(x, ";")
	case []Rule:
		s = rulesString(x)
	default:
		panic(fmt.Sprintf("cell: %T", v))
	}
	if strings.ContainsAny(s, "\t\n") {
		panic(fmt.Sprintf("cell holds a tab or newline: %q", s))
	}
	if s == "" {
		return "-"
	}
	return s
}

func row(vs ...any) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = cell(v)
	}
	return out
}

func (t table) bytes() []byte {
	var b strings.Builder
	b.WriteString(strings.Join(t.header, "\t") + "\n")
	for _, r := range t.rows {
		if len(r) != len(t.header) {
			panic(fmt.Sprintf("%s: row has %d cells, header %d", t.name, len(r), len(t.header)))
		}
		b.WriteString(strings.Join(r, "\t") + "\n")
	}
	return []byte(b.String())
}

func ratPct(r *big.Rat) string {
	if r == nil {
		return "-"
	}
	return pct(r)
}

func fracPct(f *Frac) string {
	if f == nil {
		return "N/A"
	}
	return pct(f.Rat())
}

func ratDec(r *big.Rat) string {
	if r == nil {
		return "-"
	}
	return dec(r)
}

// optCount prints a count that is absent where the row has none.
func optCount(n int, present bool) string {
	if !present {
		return "-"
	}
	return strconv.Itoa(n)
}

// baseTables are the tables read from the archive and the records. Their
// columns are the schemas' (baseSchemas); TestColumnContract holds the two
// together.
func baseTables(b *Base) []table {
	sum := table{"archive.tsv", []string{"field", "value"}, [][]string{
		row("archive_sha256", b.ArchiveSHA256), row("manifest_sha256", b.ManifestSHA256),
		row("findings", len(b.Findings)),
	}}
	tl := table{name: "tools.tsv", header: []string{"session", "stage", "tool", "digest", "recorded_digest", "main_path", "platform", "revision", "modified", "ok"}}
	for _, t := range b.Tools {
		tl.rows = append(tl.rows, row(t.Session, t.Stage, t.Tool, t.Digest, t.Recorded, t.MainPath, t.Platform, t.Revision, t.Modified, t.OK))
	}
	ses := table{name: "sessions.tsv", header: []string{"session", "stage", "started_utc", "ended_utc", "manifest_ok", "runner_ok", "tools_ok", "flags", "result", "error"}}
	for _, s := range b.Sessions {
		ses.rows = append(ses.rows, row(s.Name, s.Stage, s.Started, s.Ended, s.ManifestOK, s.RunnerOK, s.ToolsOK, s.Flags, s.Result, s.Error))
	}
	mem := table{name: "membership.tsv", header: []string{"row", "target", "repository", "record_disposition", "in_archived_manifest", "readable",
		"attempts", "initial_attempts", "rerun_attempts", "configured_attempts", "configured_first", "configured_reruns", "other_purpose_attempts", "unreadable_attempts",
		"latest_attempt", "admission", "configured", "checker_records", "comparison_outcome", "accounting"}}
	for _, m := range b.Membership {
		p := m.Readable
		mem.rows = append(mem.rows, row(m.Row, m.Target, m.Repository, m.Disposition, m.InManifest, m.Readable,
			optCount(m.Attempts, p), optCount(m.Initial, p), optCount(m.Reruns, p), optCount(m.ConfiguredAttempts, p),
			optCount(m.ConfiguredFirst, p), optCount(m.ConfiguredReruns, p), optCount(m.OtherPurpose, p), m.Unreadable,
			m.Latest, m.Admission, m.Configured, m.ComparisonRecords, m.ComparisonOutcome, m.Accounting))
	}
	at := table{name: "attempts.tsv", header: []string{"kind", "subject", "attempt", "readable", "identity", "session", "purpose", "config",
		"previous_attempts", "previous_ok", "tool_ok", "checkout_ok", "copy_ok", "exit", "outcome", "exit_file_ok",
		"ownership_complete", "unresolved_local_boundaries", "local_modules", "config_digest_check", "reason"}}
	for _, a := range b.Attempts {
		doc := a.OwnershipComplete != "-"
		exit, prev := "-", "-"
		if a.Readable {
			exit = strconv.Itoa(a.Exit)
			prev = strings.Join(a.Previous, ";")
			if prev == "" {
				prev = "none"
			}
		}
		at.rows = append(at.rows, row(a.Kind, a.Subject, a.Attempt, a.Readable, a.Identity, a.Session, a.Purpose, a.Config,
			prev, a.PreviousOK, a.ToolOK, a.CheckoutOK, a.CopyOK, exit, a.Outcome, a.ExitFileOK,
			a.OwnershipComplete, optCount(a.UnresolvedLocal, doc), optCount(a.LocalModules, doc), a.ConfigDigestCheck, a.Reason))
	}
	reg := table{name: "registration.tsv", header: []string{"repository", "section", "class", "composition_row", "origin_pool", "pin", "preflight_passing_targets", "aggregate"}}
	for _, r := range b.Registration {
		reg.rows = append(reg.rows, row(r.Repository, r.Section, r.Class, r.Composition, r.Origin, r.Pin, r.Preflight, r.Aggregate))
	}
	tg := table{name: "targets.tsv", header: []string{"target", "repository", "class", "attempt", "configured", "config",
		"ownership_complete", "external_packages", "external_modules", "direct_roots", "retained_through_another_root",
		"retained_only_via_local", "not_retained", "roots_with_s_local", "own_package_in_retained_by_root"}}
	for _, t := range b.Targets {
		tg.rows = append(tg.rows, row(t.Target, t.Repository, t.Class, t.Attempt, t.Configured, t.Config, t.OwnershipComplete,
			t.ExternalPackages, t.ExternalModules, t.Roots, t.ThroughAnotherRoot, t.LocalOnly, t.NotRetained, t.WithLocal, t.OwnInRetainedByRoot))
	}
	cu := table{name: "configurations.tsv", header: []string{"target", "repository", "configured", "config", "bytes_verified",
		"declared_rules", "ownership_assertions", "applied_rules", "modules_decided_by_assertion", "unmatched_rules"}}
	for _, c := range b.Configurations {
		cu.rows = append(cu.rows, row(c.Target, c.Repository, c.Configured, c.Config, c.BytesVerified, c.DeclaredRules,
			c.Assertions, c.AppliedRules, c.AssertedModules, c.UnmatchedRules))
	}
	cf := table{name: "configs.tsv", header: []string{"digest", "repository", "origin", "configure_session", "bytes_hash_to_digest",
		"bytes", "declared_rules", "canonical_policy", "authority", "triggered_by", "used_by", "review_draft_with_these_bytes"}}
	for _, c := range b.Configs {
		cf.rows = append(cf.rows, row(c.Digest, c.Repository, c.Origin, c.Session, c.BytesOK, c.Bytes, c.DeclaredRules,
			c.Canonical, c.AuthorityKind, c.TriggeredBy, c.UsedBy, c.Draft))
	}
	ag := table{name: "aggregates.tsv", header: []string{"repository", "status", "attempt", "config", "earlier_attempts",
		"ownership_complete", "roots_retaining_via_local", "external_packages", "direct_roots", "why"}}
	for _, a := range b.Aggregates {
		p := a.Status == "available"
		ag.rows = append(ag.rows, row(a.Repository, a.Status, a.Attempt, a.Config, a.Earlier, a.OwnershipComplete,
			optCount(a.RetainingViaLocal, p), optCount(a.ExternalPackages, p), optCount(a.DirectRoots, p), a.Why))
	}
	co := table{name: "comparisons.tsv", header: []string{"target", "repository", "outcome", "record", "exit", "target_attempt",
		"aggregate_attempt", "pairs_target", "pairs_aggregate", "only_in_target", "only_in_aggregate", "target_external",
		"aggregate_external", "ratio_status", "ratio", "ratio_decimal", "authenticated"}}
	for _, c := range b.Comparisons {
		ratio, rdec := "-", "-"
		if c.RatioStatus == "defined" {
			ratio = fmt.Sprintf("%d/%d", c.AggregateExternal, c.TargetExternal)
			rdec = dec(big.NewRat(int64(c.AggregateExternal), int64(c.TargetExternal)))
		}
		run, paired := c.Record != "-", c.AggregateAttempt != "-"
		co.rows = append(co.rows, row(c.Target, c.Repository, c.Outcome, c.Record, c.Exit, c.TargetAttempt, c.AggregateAttempt,
			optCount(c.PairsTarget, run), optCount(c.PairsAggregate, run), optCount(c.OnlyTarget, run), optCount(c.OnlyAggregate, run),
			c.TargetExternal, optCount(c.AggregateExternal, paired), c.RatioStatus, ratio, rdec, c.Authenticated))
	}
	fd := table{name: "findings.tsv", header: []string{"check", "condition", "kind", "subject", "detail"}}
	for _, f := range b.Findings {
		fd.rows = append(fd.rows, row(f.Check, f.Condition, f.Kind, f.Subject, f.Detail))
	}
	return []table{sum, tl, ses, mem, at, reg, tg, cu, cf, ag, co, fd}
}

// derivedTables are the tables computed from the base tables.
func derivedTables(d *Derived) []table {
	rp := table{name: "repositories.tsv", header: []string{"repository", "class", "stratum", "composition_row", "configuration",
		"configs", "admitted_targets", "preflight_passing_targets", "zero_root_targets", "direct_roots", "co_owned_roots",
		"retained_only_via_local", "rate", "rate_percent", "target_scoping", "targets_changed", "targets_scored", "targets_compared",
		"ratios_defined", "ratios_undefined", "ratios_undefined_why", "descriptive_ratio_summary", "descriptive_ratio_median",
		"descriptive_ratio_median_decimal", "descriptive_ratio_median_middle", "descriptive_ratio_min", "descriptive_ratio_max"}}
	for _, r := range d.Repos {
		rate := "N/A: no admitted target has a root"
		if r.Rate != nil {
			rate = r.Rate.String()
		}
		rp.rows = append(rp.rows, row(r.Repository, r.Class, r.Stratum, r.Composition, r.Configured, r.Configs, r.Admitted,
			r.Preflight, r.ZeroRoot, r.Roots, r.CoOwned, r.LocalOnly, rate, fracPct(r.Rate), r.Scoping, r.ScopingChanged,
			r.ScopingScored, r.ScopingTargets, r.RatioDefined, r.RatioUndefined, r.RatioUndefinedWhy, r.RatioSummary,
			r.RatioMedian, ratDec(r.RatioMedian), r.RatioMedianMiddle, r.RatioMin, r.RatioMax))
	}
	st := table{name: "strata.tsv", header: []string{"stratum", "kind", "configuration", "repositories", "rate_defined", "rate_undefined",
		"median", "median_percent", "median_band", "median_middle", "pooled", "pooled_percent", "pooled_band", "band_disagreement",
		"sensitivity", "loo_median_min", "loo_median_max", "loo_median_bands", "loo_pooled_min", "loo_pooled_max", "loo_pooled_bands"}}
	for _, s := range d.Strata {
		lpLo, lpHi := ratPct(s.LOOPooledLo), ratPct(s.LOOPooledHi)
		st.rows = append(st.rows, row(s.Name, s.Kind, s.Configuration, strings.Join(s.Members, ","), listOrNone(len(s.Defined), s.Defined),
			listOrNone(len(s.Undefined), s.Undefined), s.Median, ratPct(s.Median), s.MedianBand, s.MedianMiddle,
			s.Pooled, fracPct(s.Pooled), s.PooledBand, s.Disagreement, s.Sensitivity, ratPct(s.LOOMedianLo), ratPct(s.LOOMedianHi),
			s.LOOMedianBands, lpLo, lpHi, s.LOOPooledBands))
	}
	lo := table{name: "sensitivity.tsv", header: []string{"stratum", "left_out", "median", "median_percent", "median_band", "median_middle", "pooled", "pooled_percent", "pooled_band"}}
	for _, l := range d.Sensitivity {
		lo.rows = append(lo.rows, row(l.Stratum, l.LeftOut, l.Median, pct(l.Median), band(l.Median), l.MedianMiddle, l.Pooled, fracPct(l.Pooled), band(l.Pooled.Rat())))
	}
	cr := table{name: "criteria.tsv", header: []string{"stratum", "criterion", "denominator", "excluded", "measured"}}
	for _, c := range d.Criteria {
		cr.rows = append(cr.rows, row(c.Stratum, c.Criterion, c.Denominator, c.Excluded, c.Measured))
	}
	return []table{rp, st, lo, cr}
}

func writeTables(dir string, ts []table) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, t := range ts {
		if err := os.WriteFile(filepath.Join(dir, t.name), t.bytes(), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// The column contract (check 12). Every base table has a schema: each
// column typed, the absent value "-" admitted only where the schema says,
// and the derivation reads only rows that passed it. A table that breaks
// the contract is refused, exit 2, naming the column and row.

type colKind int

const (
	kCount    colKind = iota // a nonnegative decimal integer, always present
	kOptCount                // a count whose presence the row's other cells decide
	kInt                     // a signed decimal integer
	kBool                    // true or false
	kEnum                    // one of the listed values
	kRe                      // a value matching the pattern
	kList                    // elements matching the pattern, joined by sep
	kText                    // free text: no tab, no newline, not empty
)

type col struct {
	name   string
	kind   colKind
	enum   []string
	re     *regexp.Regexp
	sep    string
	absent bool                           // "-" admitted, meaning absent
	when   func(c map[string]string) bool // kOptCount: present exactly when true
}

type schema struct {
	name string
	cols []col
	// rowCheck is the table's cross-cell invariant, "" where it holds.
	rowCheck func(c map[string]string) string
}

var (
	reRepo     = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	reTarget   = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*-[0-9]{2,}$`)
	reSubject  = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*(-[0-9]{2,})?$`)
	reAttempt  = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*(-[0-9]{2,})?/[0-9]{3,}$`)
	reSession  = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z-[a-z]+-[0-9]+$`)
	reSHA256   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reConfig   = regexp.MustCompile(`^([0-9a-f]{64}|none)$`)
	reCommit   = regexp.MustCompile(`^[0-9a-f]{40}$`)
	reTime     = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	rePlatform = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+$`)
	reSection  = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	reMember   = regexp.MustCompile(`^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+$`)
	reRule     = regexp.MustCompile(`^[^\t;]+ -> (first_party|external)$`)
	reModRule  = regexp.MustCompile(`^[^\t;]+ <- .*$`)
	reRatio    = regexp.MustCompile(`^[0-9]+/[0-9]+$`)
	reDecimal  = regexp.MustCompile(`^[0-9]+\.[0-9]{4}$`)
	reWord     = regexp.MustCompile(`^[a-z_]+$`)
	reFirst    = regexp.MustCompile(`^[a-z_]+$`)
	reMainPath = regexp.MustCompile(`^github\.com/lucaf/depmag(/[a-z]+)+$`)
	reIdentity = regexp.MustCompile(`^(ok|(id|kind|subject|missing): .+)$`)
	reOutcome  = regexp.MustCompile(`^(document|no_document|interrupted.*|malformed: .+)$`)
	reDigestCk = regexp.MustCompile(`^(ok|ok: .+|fail: .+|not applicable: .+)$`)
	reFlags    = regexp.MustCompile(`^(-[a-z-]+=[^\t]*)( -[a-z-]+=[^\t]*)*$`)
	reAggCmd   = regexp.MustCompile(`^(none: class C, the target is already \./\.\.\.|exception \(§14\.5\)|[A-Za-z0-9_./-]+( \./[A-Za-z0-9_./-]*)+)$`)
	reAuthN    = regexp.MustCompile(`^(yes|no: .+)$`)
	reAccount  = regexp.MustCompile(`^(compared: one checker run|no checker run: (class C, outside §14\.6's application comparison|cert-manager's §14\.5 exception)|not collected: (MATCH|MATCH \(supplement\)|DROPPED \(unbuildable\)) in the collection record|not admitted: [a-z_]+|not counted: see findings|unreadable: attempt .+ \(see findings\)|unexplained)$`)
	reCondName = regexp.MustCompile(`^[a-z0-9-]+$`)
	reJSON     = regexp.MustCompile(`^\{.*\}$`)
	reWhyAgg   = regexp.MustCompile(`^(class C: .+|§14\.5's explicit exception: .+|no aggregate attempt under the targets' configuration|no admitted target names a configuration to pair under|unreadable attempt .+ \(see findings\)|the paired attempt .+)$`)

	// compositionRows are §14.3's composition rows as the registration's
	// summary table spells them.
	compositionRows = []string{"CLI tools", "cloud / infrastructure agents", "controller / operator", "libraries", "multi-binary or monorepo", "observability", "services / APIs"}
	ratioStatuses   = []string{"defined", "N/A: aggregate ownership incomplete; excluded from the ratio denominator", "N/A: aggregate has zero external package surface",
		"N/A: target has zero external package surface", "N/A: no aggregate available", "not_applicable: class C", "undefined: §14.5 exception"}
	authorities = []string{"relayed: owner approval in the session conversation of 2026-10-16, recorded in the archive's evidence.json",
		"committed: an owner ruling in CORPUS-REGISTRATION.md", "unclassified"}
)

func yesNoCol(name string, absent bool) col {
	return col{name: name, kind: kEnum, enum: []string{"yes", "no"}, absent: absent}
}

func baseSchemas() []schema {
	readable := func(c map[string]string) bool { return c["readable"] == "true" }
	withDoc := func(c map[string]string) bool { return c["ownership_complete"] != "-" }
	available := func(c map[string]string) bool { return c["status"] == "available" }
	run := func(c map[string]string) bool { return c["record"] != "-" }
	paired := func(c map[string]string) bool { return c["aggregate_attempt"] != "-" }
	return []schema{
		{"archive.tsv", []col{
			{name: "field", kind: kEnum, enum: []string{"archive_sha256", "manifest_sha256", "findings"}},
			{name: "value", kind: kRe, re: regexp.MustCompile(`^([0-9a-f]{64}|[0-9]+)$`)},
		}, nil},
		{"tools.tsv", []col{
			{name: "session", kind: kRe, re: reSession}, {name: "stage", kind: kRe, re: reWord},
			{name: "tool", kind: kEnum, enum: []string{"runner", "depmag", "scopecheck"}},
			{name: "digest", kind: kRe, re: reSHA256, absent: true}, {name: "recorded_digest", kind: kRe, re: reSHA256, absent: true},
			{name: "main_path", kind: kRe, re: reMainPath, absent: true}, {name: "platform", kind: kRe, re: rePlatform, absent: true},
			{name: "revision", kind: kRe, re: reCommit, absent: true}, {name: "modified", kind: kEnum, enum: []string{"true", "false"}, absent: true},
			yesNoCol("ok", false),
		}, nil},
		{"sessions.tsv", []col{
			{name: "session", kind: kRe, re: reSession}, {name: "stage", kind: kRe, re: reWord},
			{name: "started_utc", kind: kRe, re: reTime}, {name: "ended_utc", kind: kRe, re: reTime},
			yesNoCol("manifest_ok", false), yesNoCol("runner_ok", false), yesNoCol("tools_ok", true),
			{name: "flags", kind: kRe, re: reFlags, absent: true}, {name: "result", kind: kText, absent: true}, {name: "error", kind: kText, absent: true},
		}, nil},
		{"membership.tsv", []col{
			{name: "row", kind: kCount}, {name: "target", kind: kRe, re: reTarget}, {name: "repository", kind: kRe, re: reRepo},
			{name: "record_disposition", kind: kEnum, enum: []string{"MATCH", "MATCH (supplement)", "DROPPED (unbuildable)"}},
			{name: "in_archived_manifest", kind: kBool}, {name: "readable", kind: kBool},
			{name: "attempts", kind: kOptCount, when: readable}, {name: "initial_attempts", kind: kOptCount, when: readable},
			{name: "rerun_attempts", kind: kOptCount, when: readable}, {name: "configured_attempts", kind: kOptCount, when: readable},
			{name: "configured_first", kind: kOptCount, when: readable}, {name: "configured_reruns", kind: kOptCount, when: readable},
			{name: "other_purpose_attempts", kind: kOptCount, when: readable}, {name: "unreadable_attempts", kind: kCount},
			{name: "latest_attempt", kind: kRe, re: reAttempt, absent: true}, {name: "admission", kind: kRe, re: reWord, absent: true},
			{name: "configured", kind: kEnum, enum: []string{"true", "false"}, absent: true}, {name: "checker_records", kind: kCount},
			{name: "comparison_outcome", kind: kEnum, enum: comparisonOutcomes, absent: true}, {name: "accounting", kind: kRe, re: reAccount},
		}, func(c map[string]string) string {
			if c["readable"] == "true" && c["attempts"] != "-" {
				if atoiOrZero(c["initial_attempts"])+atoiOrZero(c["rerun_attempts"])+atoiOrZero(c["configured_attempts"])+atoiOrZero(c["other_purpose_attempts"]) != atoiOrZero(c["attempts"]) {
					return "the attempts by purpose do not sum to attempts"
				}
				if atoiOrZero(c["configured_first"])+atoiOrZero(c["configured_reruns"]) != atoiOrZero(c["configured_attempts"]) {
					return "configured first and configured reruns do not sum to configured attempts"
				}
			}
			if !strings.HasPrefix(c["target"], c["repository"]+"-") {
				return "target is not the repository's"
			}
			return ""
		}},
		{"attempts.tsv", []col{
			{name: "kind", kind: kEnum, enum: []string{"target", "aggregate"}}, {name: "subject", kind: kRe, re: reSubject},
			{name: "attempt", kind: kRe, re: reAttempt}, {name: "readable", kind: kBool}, {name: "identity", kind: kRe, re: reIdentity},
			{name: "session", kind: kRe, re: reSession, absent: true}, {name: "purpose", kind: kRe, re: reFirst, absent: true},
			{name: "config", kind: kRe, re: reConfig, absent: true},
			{name: "previous_attempts", kind: kList, re: regexp.MustCompile(`^(none|[a-z0-9][a-z0-9.-]*(-[0-9]{2,})?/[0-9]{3,})$`), sep: ";", absent: true},
			yesNoCol("previous_ok", true), yesNoCol("tool_ok", true), yesNoCol("checkout_ok", true), yesNoCol("copy_ok", true),
			{name: "exit", kind: kInt, absent: true}, {name: "outcome", kind: kRe, re: reOutcome, absent: true}, yesNoCol("exit_file_ok", true),
			{name: "ownership_complete", kind: kEnum, enum: []string{"true", "false"}, absent: true},
			{name: "unresolved_local_boundaries", kind: kOptCount, when: withDoc}, {name: "local_modules", kind: kOptCount, when: withDoc},
			{name: "config_digest_check", kind: kRe, re: reDigestCk, absent: true}, {name: "reason", kind: kText, absent: true},
		}, func(c map[string]string) string {
			if (c["kind"] == "target") != reTarget.MatchString(c["subject"]) {
				return "subject is not of the row's kind"
			}
			if !strings.HasPrefix(c["attempt"], c["subject"]+"/") {
				return "attempt is not the subject's"
			}
			if (c["readable"] == "true") != (c["identity"] == "ok") {
				return "readable disagrees with identity"
			}
			if c["readable"] == "true" && (c["session"] == "-" || c["purpose"] == "-" || c["config"] == "-" || c["exit"] == "-" || c["outcome"] == "-") {
				return "a readable attempt lacks a value"
			}
			return ""
		}},
		{"registration.tsv", []col{
			{name: "repository", kind: kRe, re: reRepo}, {name: "section", kind: kRe, re: reSection},
			{name: "class", kind: kEnum, enum: []string{"A", "B", "C", "D"}}, {name: "composition_row", kind: kEnum, enum: compositionRows, absent: true},
			{name: "origin_pool", kind: kEnum, enum: []string{"landscape", "awesome-go"}, absent: true}, {name: "pin", kind: kRe, re: reCommit},
			{name: "preflight_passing_targets", kind: kCount}, {name: "aggregate", kind: kRe, re: reAggCmd},
		}, func(c map[string]string) string {
			if (c["class"] == "C") != strings.HasPrefix(c["aggregate"], "none: class C") {
				return "class C and the class C aggregate cell disagree"
			}
			if (c["repository"] == "cert-manager") != (c["aggregate"] == "exception (§14.5)") {
				return "the §14.5 exception names cert-manager alone"
			}
			return ""
		}},
		{"targets.tsv", []col{
			{name: "target", kind: kRe, re: reTarget}, {name: "repository", kind: kRe, re: reRepo},
			{name: "class", kind: kEnum, enum: []string{"A", "B", "C", "D"}}, {name: "attempt", kind: kRe, re: reAttempt},
			{name: "configured", kind: kBool}, {name: "config", kind: kRe, re: reConfig}, {name: "ownership_complete", kind: kBool},
			{name: "external_packages", kind: kCount}, {name: "external_modules", kind: kCount}, {name: "direct_roots", kind: kCount},
			{name: "retained_through_another_root", kind: kCount}, {name: "retained_only_via_local", kind: kCount},
			{name: "not_retained", kind: kCount}, {name: "roots_with_s_local", kind: kCount}, {name: "own_package_in_retained_by_root", kind: kCount},
		}, func(c map[string]string) string {
			roots := atoiOrZero(c["direct_roots"])
			if atoiOrZero(c["retained_through_another_root"])+atoiOrZero(c["retained_only_via_local"])+atoiOrZero(c["not_retained"]) != roots {
				return "the three retention classes do not sum to direct_roots"
			}
			if atoiOrZero(c["roots_with_s_local"]) > roots || atoiOrZero(c["own_package_in_retained_by_root"]) > roots {
				return "a per-root count exceeds direct_roots"
			}
			if c["ownership_complete"] != "true" {
				return "an admitted target with incomplete ownership"
			}
			if (c["configured"] == "true") != (c["config"] != "none") {
				return "configured disagrees with config"
			}
			if !strings.HasPrefix(c["target"], c["repository"]+"-") || !strings.HasPrefix(c["attempt"], c["target"]+"/") {
				return "target, repository and attempt disagree"
			}
			return ""
		}},
		{"configurations.tsv", []col{
			{name: "target", kind: kRe, re: reTarget}, {name: "repository", kind: kRe, re: reRepo}, {name: "configured", kind: kBool},
			{name: "config", kind: kRe, re: reConfig}, yesNoCol("bytes_verified", true),
			{name: "declared_rules", kind: kList, re: reRule, sep: "; ", absent: true}, {name: "ownership_assertions", kind: kList, re: reRule, sep: ";", absent: true},
			{name: "applied_rules", kind: kList, re: reRule, sep: "; ", absent: true}, {name: "modules_decided_by_assertion", kind: kList, re: reModRule, sep: ";", absent: true},
			{name: "unmatched_rules", kind: kList, re: reRule, sep: "; ", absent: true},
		}, func(c map[string]string) string {
			if (c["configured"] == "true") != (c["config"] != "none") || (c["configured"] == "true") != (c["bytes_verified"] != "-") {
				return "configured, config and bytes_verified disagree"
			}
			return ""
		}},
		{"configs.tsv", []col{
			{name: "digest", kind: kRe, re: reSHA256}, {name: "repository", kind: kRe, re: reRepo}, {name: "origin", kind: kRe, re: reWord},
			{name: "configure_session", kind: kRe, re: reSession}, {name: "bytes_hash_to_digest", kind: kBool}, {name: "bytes", kind: kCount},
			{name: "declared_rules", kind: kList, re: reRule, sep: "; ", absent: true}, {name: "canonical_policy", kind: kRe, re: reJSON},
			{name: "authority", kind: kEnum, enum: authorities}, {name: "triggered_by", kind: kList, re: reAttempt, sep: ";", absent: true},
			{name: "used_by", kind: kList, re: reTarget, sep: ";", absent: true}, {name: "review_draft_with_these_bytes", kind: kRe, re: reSession, absent: true},
		}, nil},
		{"aggregates.tsv", []col{
			{name: "repository", kind: kRe, re: reRepo}, {name: "status", kind: kEnum, enum: []string{"available", "unavailable", "not_applicable", "undefined"}},
			{name: "attempt", kind: kRe, re: reAttempt, absent: true}, {name: "config", kind: kRe, re: reConfig, absent: true},
			{name: "earlier_attempts", kind: kList, re: reAttempt, sep: ",", absent: true},
			{name: "ownership_complete", kind: kEnum, enum: []string{"true", "false"}, absent: true},
			{name: "roots_retaining_via_local", kind: kOptCount, when: available}, {name: "external_packages", kind: kOptCount, when: available},
			{name: "direct_roots", kind: kOptCount, when: available}, {name: "why", kind: kRe, re: reWhyAgg, absent: true},
		}, func(c map[string]string) string {
			if (c["status"] == "available") != (c["ownership_complete"] != "-") || (c["status"] == "available") != (c["why"] == "-") {
				return "status, ownership_complete and why disagree"
			}
			if c["attempt"] != "-" && !strings.HasPrefix(c["attempt"], c["repository"]+"/") {
				return "attempt is not the repository's"
			}
			return ""
		}},
		{"comparisons.tsv", []col{
			{name: "target", kind: kRe, re: reTarget}, {name: "repository", kind: kRe, re: reRepo},
			{name: "outcome", kind: kEnum, enum: comparisonOutcomes},
			{name: "record", kind: kRe, re: reMember, absent: true}, {name: "exit", kind: kInt, absent: true},
			{name: "target_attempt", kind: kRe, re: reAttempt}, {name: "aggregate_attempt", kind: kRe, re: reAttempt, absent: true},
			{name: "pairs_target", kind: kOptCount, when: run}, {name: "pairs_aggregate", kind: kOptCount, when: run},
			{name: "only_in_target", kind: kOptCount, when: run}, {name: "only_in_aggregate", kind: kOptCount, when: run},
			{name: "target_external", kind: kCount}, {name: "aggregate_external", kind: kOptCount, when: paired},
			{name: "ratio_status", kind: kEnum, enum: ratioStatuses}, {name: "ratio", kind: kRe, re: reRatio, absent: true},
			{name: "ratio_decimal", kind: kRe, re: reDecimal, absent: true}, {name: "authenticated", kind: kRe, re: reAuthN, absent: true},
		}, func(c map[string]string) string {
			scored := c["outcome"] == "changed" || c["outcome"] == "unchanged" || c["outcome"] == "unscored"
			if scored != (c["record"] != "-") || scored != (c["authenticated"] == "yes") {
				return "a scored outcome needs an authenticated record, and only one"
			}
			if c["outcome"] == "unauthenticated" && !strings.HasPrefix(c["authenticated"], "no: ") {
				return "an unauthenticated outcome says why"
			}
			if (c["ratio_status"] == "defined") != (c["ratio"] != "-") || (c["ratio_status"] == "defined") != (c["ratio_decimal"] != "-") {
				return "ratio_status, ratio and ratio_decimal disagree"
			}
			if c["record"] != "-" && c["aggregate_attempt"] == "-" {
				return "a checker record with no paired aggregate"
			}
			if !strings.HasPrefix(c["target"], c["repository"]+"-") || !strings.HasPrefix(c["target_attempt"], c["target"]+"/") {
				return "target, repository and target_attempt disagree"
			}
			return ""
		}},
		{"findings.tsv", []col{
			{name: "check", kind: kRe, re: reCondName}, {name: "condition", kind: kRe, re: reCondName},
			{name: "kind", kind: kEnum, enum: []string{"session", "membership", "admission", "authentication", "identity", "configuration", "aggregate", "comparison"}},
			{name: "subject", kind: kText}, {name: "detail", kind: kText},
		}, nil},
	}
}

// comparisonOutcomes are the dispositions a comparison row may carry: the
// checker's three verdicts, the two no-run dispositions, no aggregate, and a
// run that did not authenticate.
var comparisonOutcomes = []string{"changed", "unchanged", "unscored", "not_applicable", "undefined", "unavailable", "unauthenticated"}

func (s schema) header() []string {
	out := make([]string, len(s.cols))
	for i, c := range s.cols {
		out[i] = c.name
	}
	return out
}

// readTable reads one table and checks its header.
func readTable(dir, name string, header []string) ([][]string, error) {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, refuse("base-tables", "missing", "%v", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if strings.Join(header, "\t") != lines[0] {
		return nil, refuse("base-tables", "header", "%s: header %q", name, lines[0])
	}
	var out [][]string
	for i, l := range lines[1:] {
		c := strings.Split(l, "\t")
		if len(c) != len(header) {
			return nil, refuse("base-tables", "cells", "%s:%d: %d cells, header %d", name, i+2, len(c), len(header))
		}
		out = append(out, c)
	}
	return out, nil
}

// validate holds one table's rows to its schema; each problem names the
// column and the row.
func (s schema) validate(rows [][]string) error {
	var problems []string
	bad := func(i int, c col, format string, a ...any) {
		problems = append(problems, fmt.Sprintf("%s:%d %s: %s", s.name, i+2, c.name, fmt.Sprintf(format, a...)))
	}
	for i, r := range rows {
		cells := map[string]string{}
		for j, c := range s.cols {
			cells[c.name] = r[j]
		}
		for j, c := range s.cols {
			v := r[j]
			if v == "" {
				bad(i, c, "an empty cell")
				continue
			}
			if v == "-" {
				switch {
				case c.kind == kOptCount:
					if c.when(cells) {
						bad(i, c, "no value where the row has one")
					}
				case !c.absent:
					bad(i, c, "no value in a column that always has one")
				}
				continue
			}
			switch c.kind {
			case kCount, kOptCount:
				if n, err := strconv.Atoi(v); err != nil || n < 0 || strconv.Itoa(n) != v {
					bad(i, c, "%q is not a nonnegative count as the tables write one", v)
				} else if c.kind == kOptCount && !c.when(cells) {
					bad(i, c, "%q where the row has no value", v)
				}
			case kInt:
				if n, err := strconv.Atoi(v); err != nil || strconv.Itoa(n) != v {
					bad(i, c, "%q is not an integer", v)
				}
			case kBool:
				if v != "true" && v != "false" {
					bad(i, c, "%q is not a boolean", v)
				}
			case kEnum:
				ok := false
				for _, e := range c.enum {
					ok = ok || e == v
				}
				if !ok {
					bad(i, c, "%q is not one of %q", v, c.enum)
				}
			case kRe:
				if !c.re.MatchString(v) {
					bad(i, c, "%q does not match %s", v, c.re)
				}
			case kList:
				for _, e := range strings.Split(v, c.sep) {
					if !c.re.MatchString(e) {
						bad(i, c, "element %q does not match %s", e, c.re)
					}
				}
			case kText:
			}
		}
		if s.rowCheck != nil {
			if why := s.rowCheck(cells); why != "" {
				problems = append(problems, fmt.Sprintf("%s:%d: %s", s.name, i+2, why))
			}
		}
	}
	if len(problems) > 0 {
		return refuse("base-tables", "contract", "%s", strings.Join(problems, "; "))
	}
	return nil
}

// rowMap gives a validated row's cells by column name.
type rowMap map[string]string

func (r rowMap) count(name string) int {
	if r[name] == "-" {
		return noValue
	}
	n, _ := strconv.Atoi(r[name])
	return n
}

func (r rowMap) boolean(name string) bool { return r[name] == "true" }

func (r rowMap) list(name, sep string) []string {
	if r[name] == "-" {
		return nil
	}
	return strings.Split(r[name], sep)
}

func (r rowMap) rules(name string) []Rule {
	var out []Rule
	for _, s := range r.list(name, "; ") {
		p, c, _ := strings.Cut(s, " -> ")
		out = append(out, Rule{c, p})
	}
	return out
}

// noValue is how a row holds a count the tables mark absent, "-". It is
// never a count, and the derivation reads nothing where it is absent: a
// ratio is computed only for a row whose ratio is defined, which readBase
// holds to both surfaces.
const noValue = -1

// readBase reads back every base table under the column contract and
// decodes it. A table that breaks the contract is refused, exit 2, naming
// the column and row.
func readBase(dir string) (*Base, error) {
	b := &Base{}
	rows := map[string][]rowMap{}
	for _, s := range baseSchemas() {
		raw, err := readTable(dir, s.name, s.header())
		if err != nil {
			return nil, err
		}
		if err := s.validate(raw); err != nil {
			return nil, err
		}
		for _, r := range raw {
			m := rowMap{}
			for j, c := range s.cols {
				m[c.name] = r[j]
			}
			rows[s.name] = append(rows[s.name], m)
		}
	}
	findings := -1
	for _, r := range rows["archive.tsv"] {
		switch r["field"] {
		case "archive_sha256":
			b.ArchiveSHA256 = r["value"]
		case "manifest_sha256":
			b.ManifestSHA256 = r["value"]
		case "findings":
			findings = r.count("value")
		}
	}
	for _, r := range rows["tools.tsv"] {
		b.Tools = append(b.Tools, ToolRow{r["session"], r["stage"], r["tool"], dash(r["digest"]), dash(r["recorded_digest"]), dash(r["main_path"]),
			dash(r["platform"]), dash(r["revision"]), dash(r["modified"]), r["ok"]})
	}
	for _, r := range rows["sessions.tsv"] {
		b.Sessions = append(b.Sessions, SessionRow{r["session"], r["stage"], r["started_utc"], r["ended_utc"], r["manifest_ok"], r["runner_ok"], r["tools_ok"],
			dash(r["flags"]), dash(r["result"]), dash(r["error"])})
	}
	for _, r := range rows["membership.tsv"] {
		b.Membership = append(b.Membership, MemberRow{Row: r.count("row"), Target: r["target"], Repository: r["repository"], Disposition: r["record_disposition"],
			InManifest: r.boolean("in_archived_manifest"), Readable: r.boolean("readable"), Attempts: r.count("attempts"), Initial: r.count("initial_attempts"),
			Reruns: r.count("rerun_attempts"), ConfiguredAttempts: r.count("configured_attempts"), ConfiguredFirst: r.count("configured_first"),
			ConfiguredReruns: r.count("configured_reruns"), OtherPurpose: r.count("other_purpose_attempts"), Unreadable: r.count("unreadable_attempts"), Latest: r["latest_attempt"], Admission: r["admission"],
			Configured: r["configured"], ComparisonRecords: r.count("checker_records"), ComparisonOutcome: r["comparison_outcome"], Accounting: r["accounting"]})
	}
	for _, r := range rows["attempts.tsv"] {
		prev := r.list("previous_attempts", ";")
		if len(prev) == 1 && prev[0] == "none" {
			prev = []string{}
		}
		b.Attempts = append(b.Attempts, AttemptRow{Kind: r["kind"], Subject: r["subject"], Attempt: r["attempt"], Readable: r.boolean("readable"),
			Identity: r["identity"], Session: dash(r["session"]), Purpose: dash(r["purpose"]), Config: dash(r["config"]), Previous: prev, PreviousOK: r["previous_ok"],
			ToolOK: r["tool_ok"], CheckoutOK: r["checkout_ok"], CopyOK: r["copy_ok"], Exit: atoiOrZero(r["exit"]), Outcome: dash(r["outcome"]), ExitFileOK: r["exit_file_ok"],
			OwnershipComplete: r["ownership_complete"], UnresolvedLocal: max(r.count("unresolved_local_boundaries"), 0), LocalModules: max(r.count("local_modules"), 0),
			ConfigDigestCheck: dash(r["config_digest_check"]), Reason: dash(r["reason"])})
	}
	for _, r := range rows["registration.tsv"] {
		b.Registration = append(b.Registration, RepoMeta{r["repository"], r["section"], r["class"], r["composition_row"], r["origin_pool"], r["pin"],
			r.count("preflight_passing_targets"), r["aggregate"]})
	}
	for _, r := range rows["targets.tsv"] {
		b.Targets = append(b.Targets, TargetRow{Target: r["target"], Repository: r["repository"], Class: r["class"], Attempt: r["attempt"],
			Configured: r.boolean("configured"), Config: r["config"], OwnershipComplete: r.boolean("ownership_complete"),
			ExternalPackages: r.count("external_packages"), ExternalModules: r.count("external_modules"),
			Retention: Retention{Roots: r.count("direct_roots"), ThroughAnotherRoot: r.count("retained_through_another_root"),
				LocalOnly: r.count("retained_only_via_local"), NotRetained: r.count("not_retained"), WithLocal: r.count("roots_with_s_local"),
				OwnInRetainedByRoot: r.count("own_package_in_retained_by_root")}})
	}
	for _, r := range rows["configurations.tsv"] {
		b.Configurations = append(b.Configurations, ConfigUseRow{Target: r["target"], Repository: r["repository"], Configured: r.boolean("configured"),
			Config: r["config"], BytesVerified: r["bytes_verified"], DeclaredRules: r.rules("declared_rules"), Assertions: r.list("ownership_assertions", ";"),
			AppliedRules: r.rules("applied_rules"), AssertedModules: r.list("modules_decided_by_assertion", ";"), UnmatchedRules: r.rules("unmatched_rules")})
	}
	for _, r := range rows["configs.tsv"] {
		b.Configs = append(b.Configs, ConfigRow{Digest: r["digest"], Repository: r["repository"], Origin: r["origin"], Session: r["configure_session"],
			BytesOK: r.boolean("bytes_hash_to_digest"), Bytes: r.count("bytes"), DeclaredRules: r.rules("declared_rules"), Canonical: r["canonical_policy"],
			AuthorityKind: r["authority"], TriggeredBy: r.list("triggered_by", ";"), UsedBy: r.list("used_by", ";"), Draft: r["review_draft_with_these_bytes"]})
	}
	for _, r := range rows["aggregates.tsv"] {
		b.Aggregates = append(b.Aggregates, AggregateRow{Repository: r["repository"], Status: r["status"], Attempt: r["attempt"], Config: r["config"],
			Earlier: r["earlier_attempts"], OwnershipComplete: r["ownership_complete"], RetainingViaLocal: max(r.count("roots_retaining_via_local"), 0),
			ExternalPackages: max(r.count("external_packages"), 0), DirectRoots: max(r.count("direct_roots"), 0), Why: dash(r["why"])})
	}
	for _, r := range rows["comparisons.tsv"] {
		c := ComparisonRow{Target: r["target"], Repository: r["repository"], Outcome: r["outcome"], Record: r["record"], Exit: r["exit"],
			TargetAttempt: r["target_attempt"], AggregateAttempt: r["aggregate_attempt"], PairsTarget: r.count("pairs_target"), PairsAggregate: r.count("pairs_aggregate"),
			OnlyTarget: r.count("only_in_target"), OnlyAggregate: r.count("only_in_aggregate"), TargetExternal: r.count("target_external"),
			AggregateExternal: r.count("aggregate_external"), RatioStatus: r["ratio_status"], Authenticated: r["authenticated"]}
		if (c.RatioStatus == "defined") != (r["ratio"] != "-") {
			return nil, refuse("base-tables", "ratio", "comparisons.tsv %s: ratio_status %q with ratio %q", c.Target, c.RatioStatus, r["ratio"])
		}
		if c.RatioStatus == "defined" {
			if c.TargetExternal < 1 || c.AggregateExternal < 1 {
				return nil, refuse("base-tables", "ratio", "comparisons.tsv %s: a defined ratio over surfaces %d and %d", c.Target, c.AggregateExternal, c.TargetExternal)
			}
			if r["ratio"] != fmt.Sprintf("%d/%d", c.AggregateExternal, c.TargetExternal) {
				return nil, refuse("base-tables", "ratio", "comparisons.tsv %s: ratio %q is not aggregate_external/target_external", c.Target, r["ratio"])
			}
		}
		b.Comparisons = append(b.Comparisons, c)
	}
	for _, r := range rows["findings.tsv"] {
		b.Findings = append(b.Findings, FindingRow{r["check"], r["condition"], r["kind"], r["subject"], r["detail"]})
	}
	if findings != len(b.Findings) {
		return nil, refuse("base-tables", "findings-count", "archive.tsv counts %d findings; findings.tsv holds %d", findings, len(b.Findings))
	}
	if err := crossReferences(b); err != nil {
		return nil, err
	}
	return b, nil
}

// crossReferences holds the base tables to one another: every row the
// derivation reads names a registered repository, with that repository's
// class, and every comparison and configuration row names a counted
// target of its own repository, once.
func crossReferences(b *Base) error {
	class := map[string]string{}
	for _, r := range b.Registration {
		if _, dup := class[r.Repository]; dup {
			return refuse("base-tables", "reference", "registration.tsv lists %s twice", r.Repository)
		}
		class[r.Repository] = r.Class
	}
	repoOf := map[string]string{}
	for _, t := range b.Targets {
		c, ok := class[t.Repository]
		if !ok || c != t.Class {
			return refuse("base-tables", "reference", "targets.tsv %s names repository %s of class %s, which registration.tsv does not", t.Target, t.Repository, t.Class)
		}
		if _, dup := repoOf[t.Target]; dup {
			return refuse("base-tables", "reference", "targets.tsv lists %s twice", t.Target)
		}
		repoOf[t.Target] = t.Repository
	}
	seen := map[string]bool{}
	for _, c := range b.Comparisons {
		if repoOf[c.Target] != c.Repository || seen[c.Target] {
			return refuse("base-tables", "reference", "comparisons.tsv %s is not one row of a counted target of %s", c.Target, c.Repository)
		}
		seen[c.Target] = true
	}
	seen = map[string]bool{}
	for _, c := range b.Configurations {
		if repoOf[c.Target] != c.Repository || seen[c.Target] {
			return refuse("base-tables", "reference", "configurations.tsv %s is not one row of a counted target of %s", c.Target, c.Repository)
		}
		seen[c.Target] = true
	}
	for _, m := range b.Membership {
		if _, ok := class[m.Repository]; !ok && m.InManifest {
			return refuse("base-tables", "reference", "membership.tsv row %d names repository %s, which registration.tsv does not", m.Row, m.Repository)
		}
	}
	return nil
}

func dash(s string) string {
	if s == "-" {
		return ""
	}
	return s
}

func atoiOrZero(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
