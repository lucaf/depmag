package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The tables are tab-separated, one header line, one row per line. Every
// cell is encoded the same way: a backslash, a tab, a newline and a
// carriage return are written \\, \t, \n and \r, and decoded on reading,
// so that free text the archive carries (a reason, an error, an indented
// JSON value in a finding's detail) is kept whole and never breaks a row. A
// list is joined with ";" or ",", as its column's name says. "-" is the
// absent value, admitted only where a table's schema says (check 12,
// readBase).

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
	if s == "" {
		return "-"
	}
	return encodeCell(s)
}

// encodeCell writes a cell's value so that it holds no tab, newline or
// carriage return.
func encodeCell(s string) string {
	if !strings.ContainsAny(s, "\\\t\n\r") {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\t':
			b.WriteString(`\t`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// decodeCell is encodeCell's inverse; a backslash followed by anything else
// is not something encodeCell writes.
func decodeCell(s string) (string, bool) {
	if !strings.Contains(s, `\`) {
		return s, true
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 == len(s) {
			return "", false
		}
		i++
		switch s[i] {
		case '\\':
			b.WriteByte('\\')
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		default:
			return "", false
		}
	}
	return b.String(), true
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
		"latest_attempt", "admission", "admission_state", "admitted_attempt", "configured", "comparison_admission", "checker_records", "comparison_outcome", "accounting"}}
	for _, m := range b.Membership {
		p := m.Readable
		mem.rows = append(mem.rows, row(m.Row, m.Target, m.Repository, m.Disposition, m.InManifest, m.Readable,
			optCount(m.Attempts, p), optCount(m.Initial, p), optCount(m.Reruns, p), optCount(m.ConfiguredAttempts, p),
			optCount(m.ConfiguredFirst, p), optCount(m.ConfiguredReruns, p), optCount(m.OtherPurpose, p), m.Unreadable,
			m.Latest, m.Admission, m.AdmissionState, m.AdmittedAttempt, m.Configured, m.ComparisonAdmission, m.ComparisonRecords, m.ComparisonOutcome, m.Accounting))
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
		"bytes", "parses_as_configuration", "declared_rules", "canonical_policy", "authority_text", "triggered_by", "used_by", "review_draft_with_these_bytes"}}
	for _, c := range b.Configs {
		cf.rows = append(cf.rows, row(c.Digest, c.Repository, c.Origin, c.Session, c.BytesOK, c.Bytes, c.Parses, c.DeclaredRules,
			c.Canonical, c.AuthorityText, c.TriggeredBy, c.UsedBy, c.Draft))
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
		"aggregate_external", "ratio_status", "ratio", "ratio_decimal", "authenticated", "checker_warnings"}}
	for _, c := range b.Comparisons {
		ratio, rdec := "-", "-"
		if c.RatioStatus == "defined" {
			ratio = fmt.Sprintf("%d/%d", c.AggregateExternal, c.TargetExternal)
			rdec = dec(big.NewRat(int64(c.AggregateExternal), int64(c.TargetExternal)))
		}
		run, paired, validated := isVerdict(c.Outcome), pairedStatus(c.RatioStatus), c.RatioStatus != "N/A: target not validated"
		co.rows = append(co.rows, row(c.Target, c.Repository, c.Outcome, c.Record, c.Exit, c.TargetAttempt, c.AggregateAttempt,
			optCount(c.PairsTarget, run), optCount(c.PairsAggregate, run), optCount(c.OnlyTarget, run), optCount(c.OnlyAggregate, run),
			optCount(c.TargetExternal, validated), optCount(c.AggregateExternal, paired), c.RatioStatus, ratio, rdec, c.Authenticated, c.Warnings))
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
		"configuration_unknown_targets", "undetermined_admission_targets", "configs", "admitted_targets", "validated_targets", "preflight_passing_targets", "zero_root_targets", "direct_roots", "co_owned_roots",
		"retained_only_via_local", "rate", "rate_percent", "target_scoping", "targets_changed", "targets_scored", "targets_compared",
		"ratios_defined", "ratios_undefined", "ratios_undefined_why", "descriptive_ratio_summary", "descriptive_ratio_median",
		"descriptive_ratio_median_decimal", "descriptive_ratio_median_middle", "descriptive_ratio_min", "descriptive_ratio_max"}}
	for _, r := range d.Repos {
		rate := r.RateWhy
		if r.Rate != nil {
			rate = r.Rate.String()
		}
		rp.rows = append(rp.rows, row(r.Repository, r.Class, r.Stratum, r.Composition, r.Configured, strings.Join(r.ConfigUnknown, ","), strings.Join(r.Undetermined, ","), r.Configs, r.Admitted, r.Validated,
			r.Preflight, r.ZeroRoot, r.Roots, r.CoOwned, r.LocalOnly, rate, fracPct(r.Rate), r.Scoping, r.ScopingChanged,
			r.ScopingScored, r.ScopingTargets, r.RatioDefined, r.RatioUndefined, r.RatioUndefinedWhy, r.RatioSummary,
			r.RatioMedian, ratDec(r.RatioMedian), r.RatioMedianMiddle, r.RatioMin, r.RatioMax))
	}
	st := table{name: "strata.tsv", header: []string{"stratum", "kind", "configuration", "repositories", "rate_defined", "rate_undefined",
		"median", "median_percent", "median_band", "median_middle", "pooled", "pooled_percent", "pooled_band", "band_disagreement",
		"sensitivity", "loo_median_min", "loo_median_max", "loo_median_bands", "loo_pooled_min", "loo_pooled_max", "loo_pooled_bands",
		"descriptive", "admitted_repositories", "admitted_targets", "preflight_population", "preflight_repositories", "preflight_targets",
		"admission_undetermined"}}
	for _, s := range d.Strata {
		lpLo, lpHi := ratPct(s.LOOPooledLo), ratPct(s.LOOPooledHi)
		st.rows = append(st.rows, row(s.Name, s.Kind, s.Configuration, strings.Join(s.Members, ","), listOrNone(len(s.Defined), s.Defined),
			listOrNone(len(s.Undefined), s.Undefined), s.Median, ratPct(s.Median), s.MedianBand, s.MedianMiddle,
			s.Pooled, fracPct(s.Pooled), s.PooledBand, s.Disagreement, s.Sensitivity, ratPct(s.LOOMedianLo), ratPct(s.LOOMedianHi),
			s.LOOMedianBands, lpLo, lpHi, s.LOOPooledBands, yesNo(s.Descriptive), s.AdmittedRepos, s.AdmittedTargets, s.Reference,
			s.PreflightRepos, s.PreflightTargets, strings.Join(s.Undetermined, ",")))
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

// writeTables writes each table through a temporary file renamed into
// place, so that no table is ever left half written. A failure stops at
// that table and names the tables already written, which a caller reports.
func writeTables(dir string, ts []table) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("no table written: %w", err)
	}
	var written []string
	for _, t := range ts {
		tmp := filepath.Join(dir, "."+t.name+".tmp")
		err := os.WriteFile(tmp, t.bytes(), 0o644)
		if err == nil {
			err = os.Rename(tmp, filepath.Join(dir, t.name))
		}
		if err != nil {
			_ = os.Remove(tmp)
			if len(written) == 0 {
				return fmt.Errorf("no table written: %w", err)
			}
			return fmt.Errorf("%s written, then %s failed: %w", strings.Join(written, ", "), t.name, err)
		}
		written = append(written, t.name)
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
	kText                    // free text, carried verbatim and read by no calculation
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
	reTime     = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?Z$`)
	rePlatform = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+$`)
	reSection  = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	reMember   = regexp.MustCompile(`^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+$`)
	reRule     = regexp.MustCompile(`^[^\t;]+ -> (first_party|external)$`)
	reModRule  = regexp.MustCompile(`^[^\t;+ ]+ <- [^\t;+ ]+ -> (first_party|external)( \+ [^\t;+ ]+ -> (first_party|external))*$`)
	reRatio    = regexp.MustCompile(`^[0-9]+/[0-9]+$`)
	reDecimal  = regexp.MustCompile(`^[0-9]+\.[0-9]{4}$`)
	reWord     = regexp.MustCompile(`^[a-z_]+$`)
	reMainPath = regexp.MustCompile(`^github\.com/lucaf/depmag(/[a-z]+)+$`)
	reIdentity = regexp.MustCompile(`^(ok|(?s:(id|kind|subject|missing): .+))$`)
	reOutcome  = regexp.MustCompile(`^(document|no_document|(?s:interrupted.*)|(?s:malformed: .+))$`)
	reDigestCk = regexp.MustCompile(`^(ok|(?s:(ok|fail|not applicable): .+))$`)
	reAggCmd   = regexp.MustCompile(`^(none: class C, the target is already \./\.\.\.|exception \(§14\.5\)|[A-Za-z0-9_./-]+( \./[A-Za-z0-9_./-]*)+)$`)
	reAuthN    = regexp.MustCompile(`^(yes|no: [a-z0-9_/, -]+|no: no checker record was read)$`)
	reAccount  = regexp.MustCompile(`^(compared: one checker run|checker run: (refused|failed), no comparison made|` +
		`no checker run: (class C, outside §14\.6's application comparison|cert-manager's §14\.5 exception)|` +
		`not compared: (no validated aggregate|the comparison did not authenticate|no comparison row)|` +
		`not collected: DROPPED \(unbuildable\) in the collection record|` +
		`admission undetermined: (admission\.json has no entry for it|a status the runner does not write|its records disagree on whether it is eligible|the manifest lacks it)|` +
		`not admitted: (its records give different statuses, none eligible|execution_failure|evidence_failure|identity_mismatch|configuration_unverified|unresolved_ownership|final_exclusion)|` +
		`not counted: (unreadable attempt [a-z0-9.,/-]+|the admitted attempt is not established|` +
		`the admitted attempt produced no document|no observation|ownership incomplete|retention not classified|archive-wide findings|` +
		`findings on the admission|findings on the target|findings on its admitted attempt [a-z0-9./-]+|findings on session [A-Za-z0-9-]+|` +
		`findings on configuration [0-9a-f]{64})|` +
		`unreadable: attempt [a-z0-9.,/-]+ \(see findings\))$`)
	reCondName = regexp.MustCompile(`^[a-z0-9_-]+$`)
	reJSON     = regexp.MustCompile(`^\{.*\}$`)
	reWhyAgg   = regexp.MustCompile(`^(class C: .+|§14\.5's explicit exception: .+|no aggregate attempt under the targets' configuration|no admitted target names a configuration to pair under|unreadable attempt .+ \(see findings\)|the paired attempt .+)$`)

	// compositionRows are §14.3's composition rows as the registration's
	// summary table spells them.
	compositionRows = []string{"CLI tools", "cloud / infrastructure agents", "controller / operator", "libraries", "multi-binary or monorepo", "observability", "services / APIs"}
	ratioStatuses   = []string{"defined", "N/A: aggregate ownership incomplete; excluded from the ratio denominator", "N/A: aggregate has zero external package surface",
		"N/A: target has zero external package surface", "N/A: no aggregate available", "N/A: target not validated",
		"not_applicable: class C", "undefined: §14.5 exception"}
)

// pairedStatus says whether a ratio status is one an aggregate's surface
// was read for.
func pairedStatus(s string) bool {
	switch s {
	case "defined", "N/A: aggregate ownership incomplete; excluded from the ratio denominator",
		"N/A: aggregate has zero external package surface", "N/A: target has zero external package surface":
		return true
	}
	return false
}

// isVerdict says whether an outcome is one of the checker's three verdicts.
func isVerdict(o string) bool { return o == "changed" || o == "unchanged" || o == "unscored" }

// authenticatedOutcome says whether an outcome is an authenticated checker
// record: a verdict, or an authenticated record of no comparison.
func authenticatedOutcome(o string) bool {
	return isVerdict(o) || o == "refused" || o == "checker_failure"
}

func yesNoCol(name string, absent bool) col {
	return col{name: name, kind: kEnum, enum: []string{"yes", "no"}, absent: absent}
}

func baseSchemas() []schema {
	readable := func(c map[string]string) bool { return c["readable"] == "true" }
	withDoc := func(c map[string]string) bool { return c["ownership_complete"] != "-" }
	available := func(c map[string]string) bool { return c["status"] == "available" }
	run := func(c map[string]string) bool { return isVerdict(c["outcome"]) }
	paired := func(c map[string]string) bool { return pairedStatus(c["ratio_status"]) }
	validated := func(c map[string]string) bool { return c["ratio_status"] != "N/A: target not validated" }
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
			{name: "flags", kind: kText, absent: true}, {name: "result", kind: kText, absent: true}, {name: "error", kind: kText, absent: true},
		}, nil},
		{"membership.tsv", []col{
			{name: "row", kind: kCount}, {name: "target", kind: kRe, re: reTarget}, {name: "repository", kind: kRe, re: reRepo},
			{name: "record_disposition", kind: kEnum, enum: []string{"MATCH", "MATCH (supplement)", "DROPPED (unbuildable)"}},
			{name: "in_archived_manifest", kind: kBool}, {name: "readable", kind: kBool},
			{name: "attempts", kind: kOptCount, when: readable}, {name: "initial_attempts", kind: kOptCount, when: readable},
			{name: "rerun_attempts", kind: kOptCount, when: readable}, {name: "configured_attempts", kind: kOptCount, when: readable},
			{name: "configured_first", kind: kOptCount, when: readable}, {name: "configured_reruns", kind: kOptCount, when: readable},
			{name: "other_purpose_attempts", kind: kOptCount, when: readable}, {name: "unreadable_attempts", kind: kCount},
			{name: "latest_attempt", kind: kRe, re: reAttempt, absent: true}, {name: "admission", kind: kEnum, enum: sortedSet(admissionStatuses), absent: true},
			{name: "admission_state", kind: kEnum, enum: []string{"admitted", "not_admitted", "undetermined"}, absent: true},
			{name: "admitted_attempt", kind: kRe, re: reAttempt, absent: true},
			{name: "configured", kind: kEnum, enum: []string{"true", "false"}, absent: true},
			{name: "comparison_admission", kind: kEnum, enum: append(sortedSet(admissionStatuses), "unknown"), absent: true}, {name: "checker_records", kind: kCount},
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
			// Three facts, each read from its own cells, and the accounting
			// that renders them: the sample, from the record's disposition and
			// the manifest (outsideSample); the admission state, which decides
			// the status the row may carry; readability, from the count of
			// unreadable attempts. A row outside the sample is accounted not
			// collected and has no admission state; an unreadable row is
			// accounted unreadable whatever its state, which keeps its status.
			// Only a target of the manifest has attempts in the inventory
			// (check 3), so a row the manifest does not hold has no
			// unreadable attempt counted; its readable cell is false where
			// the store holds a stray attempt, which is never read. An
			// accepted row the manifest lacks is in the sample with its
			// admission undetermined, whatever records name it, and is
			// accounted so (check 2). The one outside accounting is the
			// vocabulary's, a dropped row's (outsideSample).
			st, adm, acc := c["admission_state"], c["admission"], c["accounting"]
			outside := outsideSample(c["record_disposition"], c["in_archived_manifest"] == "true")
			lacked := c["record_disposition"] != "DROPPED (unbuildable)" && c["in_archived_manifest"] != "true"
			unreadable := c["unreadable_attempts"] != "0"
			switch {
			case c["in_archived_manifest"] != "true" && unreadable:
				return "unreadable attempts counted for a row the manifest does not hold, whose attempts are not inventoried"
			case outside != strings.HasPrefix(acc, "not collected: "):
				return "a row is accounted not collected exactly where it is outside the sample"
			case outside && (st != "-" || c["admitted_attempt"] != "-"):
				return "a row outside the sample with an admission state"
			case outside && (c["configured"] != "-" || c["latest_attempt"] != "-"):
				return "a row outside the sample with a configuration use or a latest attempt"
			case outside && c["comparison_admission"] != "-":
				return "a comparison status for a row the manifest does not hold"
			case outside:
				return ""
			case st == "-":
				return "a row in the sample with no admission state"
			case (st == "admitted") != (adm == "eligible"):
				return "admission and admission_state disagree"
			case st == "undetermined" && adm != "-":
				return "an undetermined admission carries a status"
			case lacked && st != "undetermined":
				return "an accepted row the manifest lacks with an admission other than undetermined"
			case unreadable != strings.HasPrefix(acc, "unreadable: "):
				return "a row is accounted unreadable exactly where it has unreadable attempts"
			case unreadable:
			case lacked != (acc == "admission undetermined: the manifest lacks it"):
				return "a row is accounted as one the manifest lacks exactly where it is an accepted row the manifest lacks"
			case st == "admitted" && (strings.HasPrefix(acc, "not admitted: ") || strings.HasPrefix(acc, "admission undetermined: ")):
				return "an admitted target accounted as not admitted"
			case st == "not_admitted" && (adm != "-" && acc != "not admitted: "+adm || adm == "-" && acc != "not admitted: its records give different statuses, none eligible"):
				return "a target not admitted with another accounting"
			case st == "undetermined" && !strings.HasPrefix(acc, "admission undetermined: "):
				return "an undetermined admission with another accounting"
			}
			// The admitted attempt is the validated selection's: the
			// target's own, its latest, and the one any configuration use was
			// read from. A latest attempt is named only where the row's
			// attempts are all readable; which one it is, is the inventory's
			// (crossReferences).
			switch a := c["admitted_attempt"]; {
			case c["readable"] != "true" && c["latest_attempt"] != "-":
				return "a latest attempt for a row whose attempts are not all readable"
			case a != "-" && (st != "admitted" || !strings.HasPrefix(a, c["target"]+"/")):
				return "an admitted attempt for a target not admitted, or of another target"
			case a != "-" && a != c["latest_attempt"]:
				return "an admitted attempt that is not the target's latest"
			case a == "-" && c["configured"] != "-":
				return "a configuration use with no admitted attempt"
			}
			// A disposition for a target the manifest does not list is stray
			// (comparison-extra), no status of the comparison session's; a
			// comparison the command authenticated was made under the
			// eligible disposition its check requires (comparison-admission).
			if c["in_archived_manifest"] != "true" && c["comparison_admission"] != "-" {
				return "a comparison status for a row the manifest does not hold"
			}
			if authenticatedOutcome(c["comparison_outcome"]) && c["comparison_admission"] != "eligible" {
				return "an authenticated comparison under a disposition not made as eligible"
			}
			return ""
		}},
		{"attempts.tsv", []col{
			{name: "kind", kind: kEnum, enum: []string{"target", "aggregate"}}, {name: "subject", kind: kRe, re: reSubject},
			{name: "attempt", kind: kRe, re: reAttempt}, {name: "readable", kind: kBool}, {name: "identity", kind: kRe, re: reIdentity},
			{name: "session", kind: kRe, re: reSession, absent: true}, {name: "purpose", kind: kEnum, enum: []string{"initial", "rerun", "configured", "other"}, absent: true},
			{name: "config", kind: kRe, re: reConfig, absent: true},
			{name: "previous_attempts", kind: kList, re: regexp.MustCompile(`^(none|[a-z0-9][a-z0-9.-]*(-[0-9]{2,})?/[0-9]{3,})$`), sep: ";", absent: true},
			yesNoCol("previous_ok", true), yesNoCol("tool_ok", true), yesNoCol("checkout_ok", true), yesNoCol("copy_ok", true),
			{name: "exit", kind: kInt, absent: true}, {name: "outcome", kind: kRe, re: reOutcome, absent: true}, yesNoCol("exit_file_ok", true),
			{name: "ownership_complete", kind: kEnum, enum: []string{"true", "false"}, absent: true},
			{name: "unresolved_local_boundaries", kind: kOptCount, when: withDoc}, {name: "local_modules", kind: kOptCount, when: withDoc},
			{name: "config_digest_check", kind: kRe, re: reDigestCk, absent: true}, {name: "reason", kind: kText, absent: true},
		}, func(c map[string]string) string {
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
			{name: "digest", kind: kRe, re: reSHA256}, {name: "repository", kind: kRe, re: reRepo, absent: true},
			{name: "origin", kind: kEnum, enum: []string{"planned", "response", "unknown"}, absent: true},
			{name: "configure_session", kind: kRe, re: reSession, absent: true}, {name: "bytes_hash_to_digest", kind: kBool}, {name: "bytes", kind: kCount},
			{name: "parses_as_configuration", kind: kBool}, {name: "declared_rules", kind: kList, re: reRule, sep: "; ", absent: true}, {name: "canonical_policy", kind: kRe, re: reJSON, absent: true},
			{name: "authority_text", kind: kText, absent: true}, {name: "triggered_by", kind: kList, re: reAttempt, sep: ";", absent: true},
			{name: "used_by", kind: kList, re: reTarget, sep: ";", absent: true}, {name: "review_draft_with_these_bytes", kind: kRe, re: reSession, absent: true},
		}, func(c map[string]string) string {
			if (c["bytes_hash_to_digest"] == "true") && c["canonical_policy"] == "-" {
				return "verified bytes with no canonical policy"
			}
			if c["parses_as_configuration"] == "false" && c["declared_rules"] != "-" {
				return "declared rules from bytes that do not parse as a configuration"
			}
			return ""
		}},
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
			{name: "target_attempt", kind: kRe, re: reAttempt, absent: true}, {name: "aggregate_attempt", kind: kRe, re: reAttempt, absent: true},
			{name: "pairs_target", kind: kOptCount, when: run}, {name: "pairs_aggregate", kind: kOptCount, when: run},
			{name: "only_in_target", kind: kOptCount, when: run}, {name: "only_in_aggregate", kind: kOptCount, when: run},
			{name: "target_external", kind: kOptCount, when: validated}, {name: "aggregate_external", kind: kOptCount, when: paired},
			{name: "ratio_status", kind: kEnum, enum: ratioStatuses}, {name: "ratio", kind: kRe, re: reRatio, absent: true},
			{name: "ratio_decimal", kind: kRe, re: reDecimal, absent: true}, {name: "authenticated", kind: kRe, re: reAuthN, absent: true},
			{name: "checker_warnings", kind: kText, absent: true},
		}, func(c map[string]string) string {
			o := c["outcome"]
			recorded := isVerdict(o) || o == "refused" || o == "checker_failure"
			if recorded && (c["record"] == "-" || c["authenticated"] != "yes" || c["aggregate_attempt"] == "-") {
				return "a verdict, refusal or checker failure needs an authenticated record of a paired run"
			}
			if c["authenticated"] == "yes" && !recorded && o != "not_validated" && o != "unavailable" {
				return "an authenticated record with an outcome that is not its own"
			}
			if o == "unauthenticated" && !strings.HasPrefix(c["authenticated"], "no: ") {
				return "an unauthenticated outcome says why"
			}
			for outcome, status := range map[string]string{"not_validated": "N/A: target not validated", "unavailable": "N/A: no aggregate available",
				"not_applicable": "not_applicable: class C", "undefined": "undefined: §14.5 exception"} {
				if (o == outcome) != (c["ratio_status"] == status) {
					return "outcome and ratio_status disagree"
				}
			}
			if (c["ratio_status"] == "defined") != (c["ratio"] != "-") || (c["ratio_status"] == "defined") != (c["ratio_decimal"] != "-") {
				return "ratio_status, ratio and ratio_decimal disagree"
			}
			if c["target_attempt"] == "-" && o != "not_validated" {
				return "a validated target with no admitted attempt"
			}
			if !strings.HasPrefix(c["target"], c["repository"]+"-") || c["target_attempt"] != "-" && !strings.HasPrefix(c["target_attempt"], c["target"]+"/") {
				return "target, repository and target_attempt disagree"
			}
			if c["aggregate_attempt"] != "-" && !strings.HasPrefix(c["aggregate_attempt"], c["repository"]+"/") {
				return "aggregate_attempt is not the repository's"
			}
			if c["checker_warnings"] != "-" {
				var ws []string
				if c["record"] == "-" || c["authenticated"] != "yes" {
					return "checker warnings on a record that did not authenticate"
				}
				if json.Unmarshal([]byte(c["checker_warnings"]), &ws) != nil || len(ws) == 0 {
					return "checker warnings that are not a JSON array of warnings"
				}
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

// comparisonOutcomes are the outcomes a comparison row may carry: the
// checker's three verdicts; a refusal or a checker failure, each an
// authenticated record of no comparison; a record that did not
// authenticate; no validated aggregate; a target whose surface is not an
// input; class C; §14.5's exception.
var comparisonOutcomes = []string{"changed", "unchanged", "unscored", "refused", "checker_failure", "unauthenticated",
	"unavailable", "not_validated", "not_applicable", "undefined"}

func (s schema) header() []string {
	out := make([]string, len(s.cols))
	for i, c := range s.cols {
		out[i] = c.name
	}
	return out
}

// readTable reads one table and checks its header.
func readTable(get func(string) ([]byte, error), name string, header []string) ([][]string, error) {
	b, err := get(name)
	if err != nil {
		return nil, refuse("base-tables", "missing", "%v", err)
	}
	if len(b) == 0 || b[len(b)-1] != '\n' {
		return nil, refuse("base-tables", "cells", "%s: the table does not end with a newline", name)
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
		for j := range c {
			v, ok := decodeCell(c[j])
			if !ok {
				return nil, refuse("base-tables", "encoding", "%s:%d %s: %q is not an encoded cell", name, i+2, header[j], c[j])
			}
			c[j] = v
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
	return readBaseWith(func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) })
}

// baseFromTables reads generated tables back through the same contract,
// from their encoded bytes, so that what the command derives and renders
// is what a reader of the written tables reads.
func baseFromTables(ts []table) (*Base, error) {
	by := map[string][]byte{}
	for _, t := range ts {
		by[t.name] = t.bytes()
	}
	return readBaseWith(func(name string) ([]byte, error) {
		b, ok := by[name]
		if !ok {
			return nil, fmt.Errorf("%s was not generated", name)
		}
		return b, nil
	})
}

func readBaseWith(get func(string) ([]byte, error)) (*Base, error) {
	b := &Base{}
	rows := map[string][]rowMap{}
	for _, s := range baseSchemas() {
		raw, err := readTable(get, s.name, s.header())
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
			AdmissionState: r["admission_state"], AdmittedAttempt: r["admitted_attempt"],
			Configured: r["configured"], ComparisonAdmission: r["comparison_admission"], ComparisonRecords: r.count("checker_records"),
			ComparisonOutcome: r["comparison_outcome"], Accounting: r["accounting"]})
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
		b.Configs = append(b.Configs, ConfigRow{Digest: r["digest"], Repository: dash(r["repository"]), Origin: dash(r["origin"]), Session: dash(r["configure_session"]),
			BytesOK: r.boolean("bytes_hash_to_digest"), Bytes: r.count("bytes"), Parses: r.boolean("parses_as_configuration"), DeclaredRules: r.rules("declared_rules"), Canonical: dash(r["canonical_policy"]),
			AuthorityText: dash(r["authority_text"]), TriggeredBy: r.list("triggered_by", ";"), UsedBy: r.list("used_by", ";"), Draft: r["review_draft_with_these_bytes"]})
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
			AggregateExternal: r.count("aggregate_external"), RatioStatus: r["ratio_status"], Authenticated: r["authenticated"], Warnings: dash(r["checker_warnings"])}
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

// crossReferences holds the base tables to one another, so that a table a
// reader edits cannot move a target between populations or pair a ratio
// with surfaces it was not computed from:
//
//   - registration, membership, attempts and targets each list a
//     repository, a row, an attempt and a target once;
//   - every membership row in the manifest, and every counted target, names
//     a registered repository with that repository's class;
//   - every target attempt is of a target of the manifest, and a target of
//     the manifest's unreadable attempts and readability are its
//     attempts' in attempts.tsv; its latest attempt is the inventory's;
//     a readable row's attempts by purpose are its attempts' there, none
//     for a row the manifest does not hold, and a target accounted
//     unreadable names the attempts attempts.tsv lists unreadable of it;
//   - the counted targets are exactly the runner-admitted targets whose
//     accounting counts them, each with one configuration row and one
//     comparison row, its configuration status the admission's, its
//     attempt a readable one under its configuration;
//   - the comparison rows are exactly the runner-admitted targets in the
//     manifest, each outcome the membership row's, and validated exactly
//     where the target is counted;
//   - a comparison paired with an aggregate pairs the available aggregate
//     row of its repository under the target's configuration, and its two
//     surfaces are those rows' surfaces; an unavailable one has no such
//     row; class C and the §14.5 exception each have the aggregate row
//     that says so;
//   - every configuration a counted target used is listed, with verified
//     bytes for a configured one, and lists that target as a user; every
//     user a configuration lists is runner-admitted, and counted under it
//     where it is counted.
func crossReferences(b *Base) error {
	bad := func(format string, a ...any) error { return refuse("base-tables", "reference", format, a...) }
	reg := map[string]RepoMeta{}
	for _, r := range b.Registration {
		if _, dup := reg[r.Repository]; dup {
			return bad("registration.tsv lists %s twice", r.Repository)
		}
		reg[r.Repository] = r
	}
	member := map[string]MemberRow{}
	rowSeen := map[int]bool{}
	for _, m := range b.Membership {
		if _, dup := member[m.Target]; dup || rowSeen[m.Row] {
			return bad("membership.tsv lists row %d or target %s twice", m.Row, m.Target)
		}
		member[m.Target], rowSeen[m.Row] = m, true
		if _, ok := reg[m.Repository]; !ok && m.InManifest {
			return bad("membership.tsv row %d names repository %s, which registration.tsv does not", m.Row, m.Repository)
		}
	}
	// A subject's latest target attempt is its numerically greatest, 1000
	// after 999, as the store numbers them (attemptNumber). Its target
	// attempts, put in that order below, are what membership.tsv's attempt
	// cells of it are held to.
	attempt, latest, inventory := map[string]AttemptRow{}, map[string]AttemptRow{}, map[string][]AttemptRow{}
	for _, a := range b.Attempts {
		if _, dup := attempt[a.Attempt]; dup {
			return bad("attempts.tsv lists %s twice", a.Attempt)
		}
		attempt[a.Attempt] = a
		if l, ok := latest[a.Subject]; a.Kind == "target" && (!ok || attemptNumber(a.Attempt) > attemptNumber(l.Attempt)) {
			latest[a.Subject] = a
		}
		// The inventory is of the manifest's targets' attempts: a stray
		// attempt of another subject is a store-subject finding and never
		// read (check 3).
		if m, ok := member[a.Subject]; a.Kind == "target" && (!ok || !m.InManifest) {
			return bad("attempts.tsv %s is a target attempt of %s, which membership.tsv does not list as a target of the manifest", a.Attempt, a.Subject)
		}
		if a.Kind == "target" {
			inventory[a.Subject] = append(inventory[a.Subject], a)
		}
		if _, ok := reg[a.Subject]; a.Kind == "aggregate" && !ok {
			return bad("attempts.tsv %s is an aggregate attempt of %s, which registration.tsv does not list", a.Attempt, a.Subject)
		}
	}
	for _, as := range inventory {
		sort.Slice(as, func(i, j int) bool { return attemptNumber(as[i].Attempt) < attemptNumber(as[j].Attempt) })
	}
	target := map[string]TargetRow{}
	for _, t := range b.Targets {
		r, ok := reg[t.Repository]
		if !ok || r.Class != t.Class {
			return bad("targets.tsv %s names repository %s of class %s, which registration.tsv does not", t.Target, t.Repository, t.Class)
		}
		if _, dup := target[t.Target]; dup {
			return bad("targets.tsv lists %s twice", t.Target)
		}
		target[t.Target] = t
		m, ok := member[t.Target]
		if !ok || m.AdmissionState != "admitted" || !m.InManifest || m.Repository != t.Repository {
			return bad("targets.tsv %s is not a runner-admitted target of %s in membership.tsv", t.Target, t.Repository)
		}
		if m.Configured != strconv.FormatBool(t.Configured) {
			return bad("targets.tsv %s is configured %t; membership.tsv says %s", t.Target, t.Configured, m.Configured)
		}
		if m.AdmittedAttempt != t.Attempt {
			return bad("targets.tsv %s counts attempt %s; membership.tsv admits %s", t.Target, t.Attempt, m.AdmittedAttempt)
		}
		a, ok := attempt[t.Attempt]
		if !ok || a.Kind != "target" || !a.Readable || a.Config != t.Config {
			return bad("targets.tsv %s counts attempt %s, which attempts.tsv does not list readable under configuration %s", t.Target, t.Attempt, t.Config)
		}
	}
	seen := map[string]bool{}
	for _, c := range b.Configurations {
		t, ok := target[c.Target]
		if !ok || t.Repository != c.Repository || seen[c.Target] {
			return bad("configurations.tsv %s is not one row of a counted target of %s", c.Target, c.Repository)
		}
		if c.Configured != t.Configured || c.Config != t.Config {
			return bad("configurations.tsv %s disagrees with targets.tsv on its configuration", c.Target)
		}
		seen[c.Target] = true
	}
	for id := range target {
		if !seen[id] {
			return bad("the counted target %s has no configurations.tsv row", id)
		}
	}
	config := map[string]ConfigRow{}
	for _, c := range b.Configs {
		if _, dup := config[c.Digest]; dup {
			return bad("configs.tsv lists %s twice", c.Digest)
		}
		config[c.Digest] = c
		// Its users are the runner-admitted targets whose admitted attempt
		// mounted it, counted or not; a counted one is counted under it.
		for _, u := range c.UsedBy {
			m, admitted := member[u]
			t, counted := target[u]
			if !admitted || m.AdmissionState != "admitted" || counted && t.Config != c.Digest {
				return bad("configs.tsv %s lists %s as a user, which is not a runner-admitted target under it", short(c.Digest), u)
			}
		}
	}
	for _, t := range b.Targets {
		if t.Config == "none" {
			continue
		}
		c, ok := config[t.Config]
		if !ok || !c.BytesOK || !containsString(c.UsedBy, t.Target) {
			return bad("targets.tsv %s is configured with %s, which configs.tsv does not list verified with the target as a user", t.Target, short(t.Config))
		}
	}
	type aggKey struct{ repo, config string }
	aggRow := map[aggKey]AggregateRow{}
	for _, a := range b.Aggregates {
		r, ok := reg[a.Repository]
		k := aggKey{a.Repository, a.Config}
		if _, dup := aggRow[k]; !ok || dup {
			return bad("aggregates.tsv %s under %s is not one row of a registered repository", a.Repository, a.Config)
		}
		aggRow[k] = a
		switch {
		case (r.Class == "C") != (a.Status == "not_applicable"):
			return bad("aggregates.tsv %s is %s for a class %s repository", a.Repository, a.Status, r.Class)
		case (r.Aggregate == "exception (§14.5)") != (a.Status == "undefined"):
			return bad("aggregates.tsv %s is %s; registration.tsv gives its aggregate as %q", a.Repository, a.Status, r.Aggregate)
		}
		if a.Status == "available" {
			if at, ok := attempt[a.Attempt]; !ok || at.Kind != "aggregate" || !at.Readable || at.Config != a.Config {
				return bad("aggregates.tsv %s pairs attempt %s, which attempts.tsv does not list readable under configuration %s", a.Repository, a.Attempt, a.Config)
			}
		}
	}
	seen = map[string]bool{}
	for _, c := range b.Comparisons {
		m, ok := member[c.Target]
		if !ok || m.AdmissionState != "admitted" || !m.InManifest || m.Repository != c.Repository || seen[c.Target] {
			return bad("comparisons.tsv %s is not one row of a runner-admitted target of %s", c.Target, c.Repository)
		}
		seen[c.Target] = true
		if m.ComparisonOutcome != c.Outcome {
			return bad("comparisons.tsv %s is %s; membership.tsv says %s", c.Target, c.Outcome, m.ComparisonOutcome)
		}
		// Counted or not: the comparison pairs the admitted attempt, or none
		// where no selection is validated.
		if c.TargetAttempt != m.AdmittedAttempt {
			return bad("comparisons.tsv %s pairs target attempt %s; membership.tsv admits %s", c.Target, c.TargetAttempt, m.AdmittedAttempt)
		}
		t, counted := target[c.Target]
		if counted == (c.Outcome == "not_validated") {
			return bad("comparisons.tsv %s is %s, and the target is counted: %t", c.Target, c.Outcome, counted)
		}
		if !counted {
			continue
		}
		if c.TargetAttempt != t.Attempt || c.TargetExternal != t.ExternalPackages {
			return bad("comparisons.tsv %s does not pair targets.tsv's attempt and surface", c.Target)
		}
		r := reg[c.Repository]
		if (r.Class == "C") != (c.Outcome == "not_applicable") || (r.Aggregate == "exception (§14.5)") != (c.Outcome == "undefined") {
			return bad("comparisons.tsv %s is %s for its repository's class and aggregate", c.Target, c.Outcome)
		}
		a, available := aggRow[aggKey{c.Repository, t.Config}]
		available = available && a.Status == "available"
		switch {
		case c.Outcome == "unavailable" && available:
			return bad("comparisons.tsv %s is unavailable; aggregates.tsv has %s available under %s", c.Target, a.Attempt, short(t.Config))
		case pairedStatus(c.RatioStatus) && !available:
			return bad("comparisons.tsv %s is paired; aggregates.tsv has no available aggregate under %s", c.Target, short(t.Config))
		case pairedStatus(c.RatioStatus) && (c.AggregateAttempt != a.Attempt || c.AggregateExternal != a.ExternalPackages):
			return bad("comparisons.tsv %s does not pair aggregates.tsv's attempt and surface", c.Target)
		case pairedStatus(c.RatioStatus) && c.RatioStatus != ratioStatus(c.TargetExternal, a):
			return bad("comparisons.tsv %s has ratio status %q; the paired surfaces give %q", c.Target, c.RatioStatus, ratioStatus(c.TargetExternal, a))
		}
	}
	for _, m := range b.Membership {
		// A target of the manifest's readability is the inventory's: its
		// unreadable attempts are those attempts.tsv lists unreadable of
		// it, and it is readable exactly where there is none, a target with
		// no attempt included. A row the manifest does not hold has none in
		// the inventory, and the row check holds its count to 0; its
		// readable cell, false where the store holds a stray attempt, is not
		// read from the inventory, which lists no stray attempt.
		tally, unreadable := inventoryTally(inventory[m.Target])
		if n := len(unreadable); m.InManifest && m.Unreadable != n {
			return bad("membership.tsv %s gives %d unreadable attempts; attempts.tsv lists %d of its attempts unreadable", m.Target, m.Unreadable, n)
		}
		if n := len(unreadable); m.InManifest && m.Readable != (n == 0) {
			return bad("membership.tsv %s gives readable %t; attempts.tsv lists %d of its attempts unreadable", m.Target, m.Readable, n)
		}
		// Its attempt cells, present where it is readable, are its target
		// attempts' in attempts.tsv, by purpose, configured first where its
		// numerically first attempt is configured. A readable row the
		// manifest does not hold has none there and counts none: the
		// generator gives it readable only where the store holds no attempt
		// of it, which would be stray and unread. A target of the manifest
		// accounted unreadable names the attempts attempts.tsv lists
		// unreadable of it, in numeric order, as the generator renders them.
		if got := tallyOf(m); m.Readable && got != tally {
			return bad("membership.tsv %s counts %s; its target attempts in attempts.tsv give %s", m.Target, got, tally)
		}
		if want := unreadableAccounting(unreadable); m.InManifest && strings.HasPrefix(m.Accounting, "unreadable: ") && m.Accounting != want {
			return bad("membership.tsv %s is accounted %q; attempts.tsv's unreadable attempts of it give %q", m.Target, m.Accounting, want)
		}
		_, counted := target[m.Target]
		switch {
		case m.AdmissionState == "admitted" && m.InManifest && !seen[m.Target]:
			return bad("the runner-admitted target %s has no comparisons.tsv row", m.Target)
		case m.AdmissionState != "admitted" && m.ComparisonOutcome != "-":
			return bad("membership.tsv %s is not runner-admitted and has comparison outcome %s", m.Target, m.ComparisonOutcome)
		case counted && m.Accounting != accountingOf(m.ComparisonOutcome):
			return bad("membership.tsv %s is counted and accounted %q", m.Target, m.Accounting)
		case m.AdmissionState == "admitted" && !counted && !strings.HasPrefix(m.Accounting, "not counted: ") && !strings.HasPrefix(m.Accounting, "unreadable: "):
			return bad("membership.tsv %s is runner-admitted, not counted, and accounted %q", m.Target, m.Accounting)
		}
		if m.AdmittedAttempt != "-" {
			if a, ok := attempt[m.AdmittedAttempt]; !ok || a.Kind != "target" || !a.Readable {
				return bad("membership.tsv %s admits attempt %s, which attempts.tsv does not list readable", m.Target, m.AdmittedAttempt)
			}
		}
		// The latest attempt is the inventory's, never an earlier readable
		// one beside a later unreadable one. Read back without the archive
		// this establishes consistency with the committed inventory; the
		// archive check authenticates the inventory and regenerates it.
		// Where it is defined, a target of the manifest whose attempts the
		// inventory lists all readable, a target with an attempt in the
		// inventory names it; a row the manifest does not hold has none
		// there to name.
		if l, ok := latest[m.Target]; ok && m.Latest == "-" && m.InManifest && m.Readable && m.Unreadable == 0 {
			return bad("membership.tsv %s names no latest attempt; attempts.tsv's latest target attempt of %s is %s", m.Target, m.Target, l.Attempt)
		}
		if m.Latest != "-" {
			l, ok := latest[m.Target]
			switch {
			case !ok:
				return bad("membership.tsv %s names latest attempt %s; attempts.tsv lists no target attempt of %s", m.Target, m.Latest, m.Target)
			case l.Attempt != m.Latest:
				return bad("membership.tsv %s names latest attempt %s; attempts.tsv's latest target attempt of %s is %s", m.Target, m.Latest, m.Target, l.Attempt)
			case !l.Readable:
				return bad("membership.tsv %s names latest attempt %s, which attempts.tsv lists unreadable", m.Target, m.Latest)
			}
		}
	}
	return nil
}

// attemptNumber is an attempt's number, the digits after its subject; the
// column contract (reAttempt) admits no other form.
func attemptNumber(attempt string) int {
	n, _ := strconv.Atoi(attempt[strings.LastIndex(attempt, "/")+1:])
	return n
}

// attemptTally is a row's attempts by purpose, as membership.tsv counts
// them.
type attemptTally struct {
	attempts, initial, reruns, configured, configuredFirst, configuredReruns, other int
}

func (t attemptTally) String() string {
	return fmt.Sprintf("%d attempts (%d initial, %d rerun, %d configured: %d first, %d reruns; %d of another purpose)",
		t.attempts, t.initial, t.reruns, t.configured, t.configuredFirst, t.configuredReruns, t.other)
}

// tallyOf is a membership row's attempt cells.
func tallyOf(m MemberRow) attemptTally {
	return attemptTally{m.Attempts, m.Initial, m.Reruns, m.ConfiguredAttempts, m.ConfiguredFirst, m.ConfiguredReruns, m.OtherPurpose}
}

// inventoryTally counts a subject's target attempts, given in numeric
// order, by purpose, as the generator counts them (builder.accounting): a
// configured attempt is configured first where it is the subject's
// numerically first attempt, and a configured rerun otherwise. It gives the
// unreadable attempts too, in that order; an unreadable attempt has no
// purpose to count.
func inventoryTally(as []AttemptRow) (attemptTally, []string) {
	t := attemptTally{attempts: len(as)}
	var unreadable []string
	for i, a := range as {
		if !a.Readable {
			unreadable = append(unreadable, a.Attempt)
			continue
		}
		switch a.Purpose {
		case "initial":
			t.initial++
		case "rerun":
			t.reruns++
		case "configured":
			t.configured++
			if i == 0 {
				t.configuredFirst++
			} else {
				t.configuredReruns++
			}
		default:
			t.other++
		}
	}
	return t, unreadable
}

func containsString(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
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

// sampleAgainstRecords holds membership.tsv's sample cells to the committed
// records they are read from (check 2): each row's number, target,
// repository and disposition to the collection record's row, and its
// in_archived_manifest to the committed manifest, decoded by the same
// strict reader as the archive's; every manifest target is a membership
// row of the same target, and archive.tsv's manifest_sha256 is the
// committed manifest's. With the row check (an accepted row the manifest
// lacks is undetermined, a dropped one it lacks is outside the sample),
// this holds the sample and the missing-manifest rule to the records, and
// nothing else: tables edited consistently with one another and with the
// records do not authenticate themselves; the archive check does that by
// regenerating them.
func sampleAgainstRecords(b *Base, manifest []byte, collection string) error {
	bad := func(format string, a ...any) error { return refuse("base-tables", "sample", format, a...) }
	m := &Manifest{}
	if err := strict(manifest, m); err != nil {
		return fmt.Errorf("the committed manifest: %w", err)
	}
	if got := sha256Hex(manifest); got != b.ManifestSHA256 {
		return bad("archive.tsv gives manifest_sha256 %s; the committed manifest's is %s", b.ManifestSHA256, got)
	}
	rows, err := recordRows(collection)
	if err != nil {
		return fmt.Errorf("collection record: %w", err)
	}
	inManifest := map[int]Target{}
	for _, t := range m.Targets {
		if _, dup := inManifest[t.Row]; dup {
			return bad("the committed manifest lists row %d twice", t.Row)
		}
		inManifest[t.Row] = t
	}
	member := map[int]MemberRow{}
	for _, r := range b.Membership {
		member[r.Row] = r
	}
	if len(member) != len(rows) {
		return bad("membership.tsv has %d rows; the collection record %d", len(member), len(rows))
	}
	for _, r := range rows {
		mr, ok := member[r.Row]
		if !ok || mr.Target != r.ID() || mr.Repository != r.Repo || mr.Disposition != r.Disposition {
			return bad("membership.tsv row %d is not the collection record's %s of %s, %s", r.Row, r.ID(), r.Repo, r.Disposition)
		}
		t, in := inManifest[r.Row]
		if in && t.ID() != r.ID() {
			return bad("the committed manifest's row %d is %s; the collection record's is %s", r.Row, t.ID(), r.ID())
		}
		if mr.InManifest != in {
			return bad("membership.tsv row %d (%s) gives in_archived_manifest %t; the committed manifest %s it", r.Row, r.ID(), mr.InManifest,
				map[bool]string{true: "lists", false: "does not list"}[in])
		}
	}
	for row, t := range inManifest {
		if _, ok := member[row]; !ok {
			return bad("the committed manifest's target %s has row %d, which membership.tsv does not list", t.ID(), row)
		}
	}
	return nil
}
