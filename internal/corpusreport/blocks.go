package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// The generated blocks of CORPUS-RESULTS.md. Each is delimited in the record
// by `<!-- generated: NAME -->` and `<!-- end: NAME -->`; the command fills
// them (spliceBlocks) and the check mode holds the committed rendering to a
// regeneration (checkBlocks). Every count, rate, median, band, range and
// proportion the record's prose relies on is in a block; the authored text
// around them carries no calculated figure of its own.

func mdTableOf(header []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString("| " + strings.Join(header, " | ") + " |\n")
	seps := make([]string, len(header))
	for i := range seps {
		seps[i] = "---"
	}
	b.WriteString("|" + strings.Join(seps, "|") + "|\n")
	for _, r := range rows {
		for i := range r {
			r[i] = strings.ReplaceAll(encodeCell(r[i]), "|", "\\|")
		}
		b.WriteString("| " + strings.Join(r, " | ") + " |\n")
	}
	return b.String()
}

func short(digest string) string {
	if len(digest) > 12 {
		return digest[:12]
	}
	return digest
}

func names(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, ", ")
}

func countAnd(xs []string) string { return fmt.Sprintf("%d: %s", len(xs), names(xs)) }

// groupNames joins stratum names with "; ", since a name may itself hold
// ", " (class A, configured), so that the list reads back into its members.
func groupNames(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, "; ")
}

func groupList(xs []string) string { return fmt.Sprintf("%d: %s", len(xs), groupNames(xs)) }

// longCell is the longest canonical policy the record shows inline.
const longCell = 200

// bandOf is a group's band, labelled descriptive where §14.4 makes it so.
func bandOf(s StratumResult, band string) string {
	if s.Descriptive && band != "N/A" {
		return band + ", descriptive"
	}
	return band
}

// byStart orders session names by their recorded start time, read as times:
// the names carry the start to the second only, and the string of a time
// with a fractional second does not sort as the time does.
func byStart(names []string, started map[string]string) []string {
	out := append([]string(nil), names...)
	at := func(n string) time.Time {
		t, _ := time.Parse(time.RFC3339Nano, started[n])
		return t
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !at(out[i]).Equal(at(out[j])) {
			return at(out[i]).Before(at(out[j]))
		}
		return out[i] < out[j]
	})
	return out
}

func ratioCell(c ComparisonRow) string {
	if c.RatioStatus != "defined" {
		return c.RatioStatus
	}
	f := Frac{int64(c.AggregateExternal), int64(c.TargetExternal)}
	return fmt.Sprintf("%s = %s", f, dec(f.Rat()))
}

// renderBlocks renders every generated block from the base tables and the
// derivation.
func renderBlocks(b *Base, d *Derived) map[string]string {
	out := map[string]string{}
	reg := map[string]RepoMeta{}
	for _, r := range b.Registration {
		reg[r.Repository] = r
	}
	comp := map[string]ComparisonRow{}
	for _, c := range b.Comparisons {
		comp[c.Target] = c
	}

	// evidence
	toolDigests := map[string]map[string]bool{}
	toolSessions := map[string]int{}
	stages := map[string][]string{}
	for _, t := range b.Tools {
		if toolDigests[t.Tool] == nil {
			toolDigests[t.Tool] = map[string]bool{}
		}
		toolDigests[t.Tool][t.Digest] = true
		toolSessions[t.Tool]++
	}
	for _, s := range b.Sessions {
		stages[s.Stage] = append(stages[s.Stage], s.Name)
	}
	var admit, compare []string
	for _, s := range b.Sessions {
		if s.Stage == "admit" {
			admit = append(admit, s.Name)
		}
		if s.Stage == "compare" {
			compare = append(compare, s.Name)
		}
	}
	var stageCounts []string
	for _, st := range []string{"collect", "aggregate", "review", "configure", "admit", "compare"} {
		stageCounts = append(stageCounts, fmt.Sprintf("%d %s", len(stages[st]), st))
	}
	out["evidence"] = mdTableOf([]string{"Item", "Value", "How it was measured"}, [][]string{
		{"Archive SHA-256", "`" + b.ArchiveSHA256 + "`", "the command's digest of the bytes it read; `archive.tsv`"},
		{"Manifest SHA-256", "`" + b.ManifestSHA256 + "`", "the committed `internal/corpusownership/manifest.json`; every archived session's copy hashes to it (`sessions.tsv`, `manifest_ok`)"},
		{"Runner digests", digestsCell(toolDigests["runner"]), "computed from `runner.bin` in every session, " + plural(toolSessions["runner"], "session") + "; `tools.tsv`"},
		{"depmag digests", digestsCell(toolDigests["depmag"]), "computed from `tools/depmag` in every session that archives one, " + plural(toolSessions["depmag"], "session") + "; `tools.tsv`"},
		{"scopecheck digests", digestsCell(toolDigests["scopecheck"]), "computed from `tools/scopecheck` in every session that archives one, " + plural(toolSessions["scopecheck"], "session") + "; `tools.tsv`"},
		{"Admission session", names(admit), "the archive's `admit` sessions, `sessions.tsv`"},
		{"Comparison session", names(compare), "the archive's `compare` sessions, `sessions.tsv`"},
		{"Sessions", fmt.Sprintf("%d: %s", len(b.Sessions), strings.Join(stageCounts, ", ")), "`sessions.tsv`"},
		{"Findings", fmt.Sprintf("%d", len(b.Findings)), "`findings.tsv`"},
	})

	// tools: one row per distinct tool and digest
	type toolKey struct{ tool, digest string }
	toolRows := map[toolKey]*struct {
		row      ToolRow
		sessions []string
		ok       bool
	}{}
	var toolKeys []toolKey
	for _, t := range b.Tools {
		k := toolKey{t.Tool, t.Digest}
		if toolRows[k] == nil {
			toolRows[k] = &struct {
				row      ToolRow
				sessions []string
				ok       bool
			}{row: t, ok: true}
			toolKeys = append(toolKeys, k)
		}
		toolRows[k].sessions = append(toolRows[k].sessions, t.Session)
		toolRows[k].ok = toolRows[k].ok && t.OK == "yes"
	}
	sort.Slice(toolKeys, func(i, j int) bool {
		if toolKeys[i].tool != toolKeys[j].tool {
			return toolKeys[i].tool < toolKeys[j].tool
		}
		return toolKeys[i].digest < toolKeys[j].digest
	})
	var tr [][]string
	for _, k := range toolKeys {
		t := toolRows[k]
		tr = append(tr, []string{k.tool, "`" + k.digest + "`", t.row.MainPath, t.row.Platform, "`" + t.row.Revision + "`", t.row.Modified,
			fmt.Sprint(len(t.sessions)), yesNo(t.ok)})
	}
	out["tools"] = mdTableOf([]string{"Tool", "SHA-256 of the archived bytes", "Main path", "Platform", "VCS revision", "Modified", "Sessions", "Bytes and identity verified"}, tr)

	// sessions by stage
	started := map[string]string{}
	for _, s := range b.Sessions {
		started[s.Name] = s.Started
	}
	var sr [][]string
	for _, st := range []string{"collect", "aggregate", "review", "configure", "admit", "compare"} {
		sr = append(sr, []string{st, fmt.Sprint(len(stages[st])), names(byStart(stages[st], started))})
	}
	out["sessions"] = mdTableOf([]string{"Stage", "Sessions", "Names, in order of their recorded start time"}, sr)

	// membership counts
	disp := map[string][]string{}
	var accepted, inManifest, appTargets, libTargets, eligible, uncounted, undetermined, unselected, differing, reassessed, strays []string
	admission := map[string][]string{}
	appRepos, libRepos := map[string]bool{}, map[string]bool{}
	countedT := map[string]bool{}
	for _, t := range b.Targets {
		countedT[t.Target] = true
	}
	// A row outside the sample that admission records name: the findings
	// say so, and it is kept apart from the admitted observations.
	recorded := map[string]bool{}
	for _, f := range b.Findings {
		if f.Check == "admission-extra" || f.Check == "admission-tsv" && f.Condition == "unknown" {
			recorded[f.Subject] = true
		}
	}
	for _, m := range b.Membership {
		disp[m.Disposition] = append(disp[m.Disposition], m.Target)
		if m.Disposition != "DROPPED (unbuildable)" {
			accepted = append(accepted, m.Target)
		}
		if m.InManifest {
			inManifest = append(inManifest, m.Target)
		}
		if outsideSample(m.Disposition, m.InManifest) {
			if recorded[m.Target] {
				strays = append(strays, m.Target)
			}
			continue
		}
		if m.Admission != "-" {
			admission[m.Admission] = append(admission[m.Admission], m.Target)
		}
		switch m.AdmissionState {
		case "admitted":
			eligible = append(eligible, m.Target)
			if !countedT[m.Target] {
				uncounted = append(uncounted, m.Target+" ("+m.Accounting+")")
			}
			if m.AdmittedAttempt == "-" {
				unselected = append(unselected, m.Target)
			}
		case "not_admitted":
			if m.Admission == "-" {
				differing = append(differing, m.Target)
			}
			// The comparison session's own reassessment giving another
			// reason it can give: disclosed, no finding (notAdmittedChecks).
			// Where the admission records differ in reason there is no
			// agreed one to set beside it.
			if c := m.ComparisonAdmission; m.Admission != "-" && admissionStatuses[c] && c != m.Admission && c != "eligible" && c != "final_exclusion" {
				reassessed = append(reassessed, m.Target+" (admission "+m.Admission+", comparison "+c+")")
			}
		case "undetermined":
			undetermined = append(undetermined, m.Target+" ("+m.Accounting+")")
		}
	}
	for _, t := range b.Targets {
		if t.Class == "C" {
			libTargets = append(libTargets, t.Target)
			libRepos[t.Repository] = true
		} else {
			appTargets = append(appTargets, t.Target)
			appRepos[t.Repository] = true
		}
	}
	var mc [][]string
	mc = append(mc, []string{"Registered: rows of the collection record's target table", fmt.Sprint(len(b.Membership)), "all rows"})
	for _, k := range sortedKeysList(disp) {
		mc = append(mc, []string{"Rows disposed `" + k + "`", fmt.Sprint(len(disp[k])), names(disp[k])})
	}
	mc = append(mc, []string{"Preflight-passing: the rows not dropped", fmt.Sprint(len(accepted)), "the record's accepted rows"})
	mc = append(mc, []string{"Targets in the manifest", fmt.Sprint(len(inManifest)), "the rows `in_archived_manifest`"})
	for _, k := range sortedKeysList(admission) {
		mc = append(mc, []string{"Admission `" + k + "`", fmt.Sprint(len(admission[k])), names(admission[k])})
	}
	mc = append(mc, []string{"Not admitted, the records giving different statuses, none eligible", fmt.Sprint(len(differing)), names(differing)})
	mc = append(mc, []string{"Not admitted, the comparison session giving another recognised reason (informational, no finding)", fmt.Sprint(len(reassessed)), names(reassessed)})
	mc = append(mc, []string{"Runner-admitted: admission `eligible` on every record", fmt.Sprint(len(eligible)), "every one accounted below, validated or not"})
	mc = append(mc, []string{"Runner-admitted with no established admitted attempt", fmt.Sprint(len(unselected)), names(unselected)})
	mc = append(mc, []string{"Admission undetermined: counted neither admitted nor not admitted", fmt.Sprint(len(undetermined)), names(undetermined)})
	mc = append(mc, []string{"Outside the sample, with admission records", fmt.Sprint(len(strays)), names(strays)})
	mc = append(mc, []string{"Validated and counted (target rows)", fmt.Sprint(len(b.Targets)), "`targets.tsv`"})
	mc = append(mc, []string{"Runner-admitted, not validated", fmt.Sprint(len(uncounted)), names(uncounted)})
	mc = append(mc, []string{"Validated application targets, repositories", fmt.Sprintf("%d, %d", len(appTargets), len(appRepos)), names(sortedSet(appRepos))})
	mc = append(mc, []string{"Validated class C targets, repositories", fmt.Sprintf("%d, %d", len(libTargets), len(libRepos)), names(sortedSet(libRepos))})
	out["membership-counts"] = mdTableOf([]string{"Quantity", "Count", "Members"}, mc)

	// preflight-passing beside admitted and validated, per repository
	var pr [][]string
	admittedBy, validatedBy, undeterminedBy := map[string]int{}, map[string]int{}, map[string]int{}
	for _, t := range b.Targets {
		validatedBy[t.Repository]++
	}
	for _, m := range b.Membership {
		switch {
		case m.AdmissionState == "admitted":
			admittedBy[m.Repository]++
		case m.AdmissionState == "undetermined":
			undeterminedBy[m.Repository]++
		}
	}
	// Each count is of its own population, from its own source; a
	// repository with more runner-admitted targets than preflight-passing
	// rows is a contradiction (a dropped row the manifest includes), which
	// the findings report and the counts disclose, not repair.
	var noAdmitted, onlyUndetermined, exceeding []string
	for _, r := range b.Registration {
		pr = append(pr, []string{r.Repository, r.Class, fmt.Sprint(r.Preflight), fmt.Sprint(admittedBy[r.Repository]), fmt.Sprint(undeterminedBy[r.Repository]),
			fmt.Sprint(validatedBy[r.Repository])})
		if admittedBy[r.Repository] > r.Preflight {
			exceeding = append(exceeding, fmt.Sprintf("%s (%d runner-admitted, %d preflight-passing)", r.Repository, admittedBy[r.Repository], r.Preflight))
		}
		if admittedBy[r.Repository] == 0 {
			noAdmitted = append(noAdmitted, r.Repository)
			if undeterminedBy[r.Repository] > 0 {
				onlyUndetermined = append(onlyUndetermined, r.Repository)
			}
		}
	}
	out["preflight-and-admitted"] = mdTableOf([]string{"Repository", "Class",
		"Preflight-passing targets: the collection record's accepted rows (`registration.tsv`)",
		"Runner-admitted targets: in the sample, admission `eligible` on every record (`membership.tsv`)",
		"Targets in the sample whose admission is undetermined (`membership.tsv`)", "Validated targets: counted (`targets.tsv`)"}, pr) +
		"\nRegistered repositories with no established admitted target: " + names(noAdmitted) +
		". Of them, with a target whose admission is undetermined, so that whether they are observations is not established: " + names(onlyUndetermined) + ".\n" +
		"\nRepositories with more runner-admitted targets than preflight-passing rows, an integrity contradiction the findings report: " + names(exceeding) + ".\n"

	// membership table
	var mr [][]string
	for _, m := range b.Membership {
		att := "-"
		if m.Readable {
			att = fmt.Sprintf("%d: %d initial, %d rerun, %d configured (%d first, %d reruns)", m.Attempts, m.Initial, m.Reruns, m.ConfiguredAttempts, m.ConfiguredFirst, m.ConfiguredReruns)
		}
		mr = append(mr, []string{fmt.Sprint(m.Row), m.Target, m.Disposition, yesNo(m.InManifest), att, m.Latest,
			m.Admission, m.AdmittedAttempt, fmt.Sprint(m.ComparisonRecords), m.Accounting})
	}
	out["membership"] = mdTableOf([]string{"Row", "Target", "Record disposition", "In manifest", "Attempts, by purpose", "Latest attempt",
		"Admission", "Admitted attempt", "Checker records", "Accounting"}, mr)

	// attempt purposes
	type purposeCount struct{ attempts, initial, rerun, configured, first, reruns, unreadable, unknown int }
	pc := map[string]*purposeCount{"target": {}, "aggregate": {}}
	for _, a := range b.Attempts {
		c := pc[a.Kind]
		c.attempts++
		if !a.Readable {
			c.unreadable++
			continue
		}
		// First of its subject: the attempt whose previous_attempts is
		// empty, which check 4 holds to the store's numbering.
		isFirst := len(a.Previous) == 0
		switch a.Purpose {
		case "initial":
			c.initial++
		case "rerun":
			c.rerun++
		case "configured":
			c.configured++
			if isFirst {
				c.first++
			} else {
				c.reruns++
			}
		default:
			c.unknown++
		}
	}
	var ar [][]string
	for _, k := range []string{"target", "aggregate"} {
		c := pc[k]
		ar = append(ar, []string{k, fmt.Sprint(c.attempts), fmt.Sprint(c.initial), fmt.Sprint(c.rerun), fmt.Sprint(c.configured),
			fmt.Sprint(c.first), fmt.Sprint(c.reruns), fmt.Sprint(c.unknown), fmt.Sprint(c.unreadable)})
	}
	out["attempt-purposes"] = mdTableOf([]string{"Kind", "Attempts", "`initial`", "`rerun`", "`configured`", "configured, first of its subject",
		"configured reruns", "other purpose", "contradicting their directory"}, ar)

	// configured reruns against their initial attempts
	initial := map[string]AttemptRow{}
	for _, a := range b.Attempts {
		if _, ok := initial[a.Kind+"/"+a.Subject]; !ok && a.Readable {
			initial[a.Kind+"/"+a.Subject] = a
		}
	}
	reasons := map[string][]string{}
	var cr [][]string
	for _, a := range b.Attempts {
		if !a.Readable || a.Purpose != "configured" {
			continue
		}
		reasons[a.Reason] = append(reasons[a.Reason], a.Attempt)
		init, ok := initial[a.Kind+"/"+a.Subject]
		if !ok || init.Attempt == a.Attempt {
			continue
		}
		repo := a.Subject
		if a.Kind == "target" {
			repo = a.Subject[:strings.LastIndex(a.Subject, "-")]
		}
		signal := "none"
		switch {
		case init.OwnershipComplete == "-":
			signal = "no document"
		case init.OwnershipComplete == "false":
			signal = "ownership incomplete"
		case init.UnresolvedLocal > 0:
			signal = "unresolved local boundaries"
		case init.LocalModules > 0:
			signal = "local module reached"
		}
		cr = append(cr, []string{a.Kind, a.Subject, reg[repo].Class, a.Attempt, short(a.Config), init.Attempt, init.OwnershipComplete,
			fmt.Sprint(init.UnresolvedLocal), fmt.Sprint(init.LocalModules), signal, yesNo(reg[repo].Class == "D")})
	}
	out["configured-reruns"] = mdTableOf([]string{"Kind", "Subject", "Class", "Configured rerun", "Configuration", "Initial attempt",
		"Initial `ownership_complete`", "Initial `unresolved_local_boundaries`", "Initial `local` modules", "Measurement signal", "Class D"}, cr)
	var rr [][]string
	for _, k := range sortedKeysList(reasons) {
		rr = append(rr, []string{fmt.Sprint(len(reasons[k])), "`" + k + "`"})
	}
	if len(rr) == 0 {
		rr = append(rr, []string{"0", "none"})
	}
	out["rerun-reasons"] = mdTableOf([]string{"Configured attempts", "`reason`, verbatim"}, rr)

	// configs
	var cf [][]string
	for _, c := range b.Configs {
		canon := "`" + c.Canonical + "`"
		if len(c.Canonical) > longCell {
			canon = fmt.Sprintf("%d rules; in full in configs.tsv", len(c.DeclaredRules))
		}
		if c.Canonical == "" {
			canon = "none: the bytes are not verified"
		}
		authority := "none archived"
		if c.AuthorityText != "" {
			authority = "in `configs.tsv`, `authority_text`"
		}
		declared := fmt.Sprint(len(c.DeclaredRules))
		if !c.Parses {
			declared = "none read: the bytes do not parse as a configuration"
		}
		cf = append(cf, []string{short(c.Digest), c.Repository, c.Origin, declared, fmt.Sprint(c.Bytes),
			canon, authority, countAnd(c.UsedBy)})
	}
	out["configs"] = mdTableOf([]string{"Digest", "Repository", "Origin", "Declared rules", "Bytes", "Canonical policy",
		"Authority text, relayed in the archive and not authenticated", "Admitted targets using it"}, cf)

	// configured targets
	var ur [][]string
	for _, c := range b.Configurations {
		if !c.Configured {
			continue
		}
		unmatched := "none"
		switch n := len(c.UnmatchedRules); {
		case n > 3:
			unmatched = fmt.Sprintf("%d declarations; listed in configurations.tsv", n)
		case n > 0:
			unmatched = rulesString(c.UnmatchedRules)
		}
		ur = append(ur, []string{c.Target, short(c.Config), c.BytesVerified, fmt.Sprint(len(c.DeclaredRules)), fmt.Sprint(len(c.Assertions)),
			fmt.Sprint(len(c.AppliedRules)), fmt.Sprint(len(c.AssertedModules)), unmatched})
	}
	out["configured"] = mdTableOf([]string{"Target", "Configuration", "Bytes verified", "Declared rules", "`ownership_assertions`",
		"Applied rules", "Modules decided by assertion", "Unmatched declarations"}, ur)

	// class D by membership
	var classD []string
	for _, r := range b.Registration {
		if r.Class == "D" {
			classD = append(classD, r.Repository)
		}
	}
	// Every target the runner admitted in a class D repository, and every
	// one whose admission is undetermined, is listed, counted or not: the
	// configuration its admitted attempt mounted, where one is established, read
	// from that attempt's record, whether those bytes are archived under
	// their digest, and whether the target is counted.
	isD := map[string]bool{}
	for _, r := range classD {
		isD[r] = true
	}
	attemptBy := map[string]AttemptRow{}
	for _, a := range b.Attempts {
		attemptBy[a.Attempt] = a
	}
	verified := map[string]bool{}
	for _, c := range b.Configs {
		if c.BytesOK {
			verified[c.Digest] = true
		}
	}
	counted := map[string]bool{}
	for _, t := range b.Targets {
		counted[t.Target] = true
	}
	var dr [][]string
	digestsOf := map[string]map[string]bool{}
	classDFound := map[string]bool{}
	for _, f := range b.Findings {
		if f.Check == "class-d" {
			classDFound[f.Subject] = true
		}
	}
	for _, m := range b.Membership {
		// The class D targets admitted, and those whose admission is
		// undetermined, which may be: each listed with what is established.
		if !isD[m.Repository] || (m.AdmissionState != "admitted" && m.AdmissionState != "undetermined") {
			continue
		}
		// The admitted attempt is the validated selection's; a target
		// without one, an unreadable attempt among them, is listed with what
		// is unknown of it, never left out.
		admittedAt := m.AdmittedAttempt
		at, readable := attemptBy[admittedAt]
		readable = readable && at.Readable
		cfg, configured, bytesOK := "-", "unknown: no admitted attempt is established", "-"
		if m.AdmissionState == "undetermined" {
			configured = "unknown: the admission is undetermined"
		}
		if readable {
			cfg = at.Config
			configured = yesNo(cfg != "none")
		}
		if readable && cfg != "none" {
			bytesOK = yesNo(verified[cfg])
			if digestsOf[m.Repository] == nil {
				digestsOf[m.Repository] = map[string]bool{}
			}
			digestsOf[m.Repository][cfg] = true
		}
		isCounted := "yes"
		if !counted[m.Target] {
			isCounted = "no: " + strings.TrimPrefix(m.Accounting, "not counted: ")
		}
		// Check 9's own result: not established where the admission is
		// undetermined; not met where it is a finding or the validated use
		// is unconfigured; met where the validated use is configured; and
		// otherwise not established, whatever left the use so (no validated
		// attempt or document, or a finding on what the use depends on),
		// never read as configuration absent.
		requirement := "not established: the target's configuration use is not established"
		switch {
		case m.AdmissionState == "undetermined":
			requirement = "not established: the target's admission is undetermined"
		case classDFound[m.Target] || m.Configured == "false":
			requirement = "not met: no verified active configuration (finding class-d)"
		case m.Configured == "true":
			requirement = "met: a verified configuration was active"
		}
		dr = append(dr, []string{m.Repository, m.Target, admittedAt, configured, short(cfg), bytesOK, requirement, isCounted})
	}
	var multi []string
	for _, r := range classD {
		if len(digestsOf[r]) > 1 {
			multi = append(multi, r)
		}
	}
	out["class-d"] = "Class D repositories, by membership from the manifest's class letters: " + countAnd(classD) + ".\n\n" +
		mdTableOf([]string{"Repository", "Target", "Admitted attempt", "Configured", "Configuration digest", "Bytes archived under the digest",
			"Check 9, a verified configuration active", "Counted"}, dr) +
		"\nClass D repositories whose admitted targets used more than one configuration digest: " + names(multi) + ".\n"

	// targets
	var tr2 [][]string
	for _, t := range b.Targets {
		c := comp[t.Target]
		cfg := "no"
		if t.Configured {
			cfg = "yes, " + short(t.Config)
		}
		tr2 = append(tr2, []string{t.Target, t.Class, cfg, fmt.Sprint(t.ExternalPackages), fmt.Sprint(t.ExternalModules),
			fmt.Sprint(t.Roots), fmt.Sprint(t.ThroughAnotherRoot), fmt.Sprint(t.LocalOnly), fmt.Sprint(t.NotRetained),
			c.Outcome, ratioCell(c)})
	}
	out["targets"] = mdTableOf([]string{"Target", "Class", "Configured", "External packages", "External modules",
		"Direct roots", "Retained through another root", "Retained only via local", "Not retained",
		"§14.6 verdict", "§14.5 ratio (aggregate/target)"}, tr2)

	// retention counts
	var withLocal, zeroRoot, weaker []string
	localOnlySum, complete := 0, 0
	for _, t := range b.Targets {
		if t.OwnershipComplete {
			complete++
		}
		if t.WithLocal > 0 {
			withLocal = append(withLocal, t.Target)
		}
		localOnlySum += t.LocalOnly
		if t.Roots == 0 {
			zeroRoot = append(zeroRoot, t.Target)
		}
		if t.OwnInRetainedByRoot < t.ThroughAnotherRoot {
			weaker = append(weaker, t.Target)
		}
	}
	out["retention-counts"] = mdTableOf([]string{"Quantity", "Value", "Members"}, [][]string{
		{"Validated targets", fmt.Sprint(len(b.Targets)), "`targets.tsv`"},
		{"With `ownership_complete` true", fmt.Sprint(complete), "every validated target, by check 7"},
		{"With a root whose `S_X^local` is non-empty", fmt.Sprint(len(withLocal)), names(withLocal)},
		{"Roots retained only via a local boundary (Σ)", fmt.Sprint(localOnlySum), "`retained_only_via_local`"},
		{"Zero-root targets", fmt.Sprint(len(zeroRoot)), names(zeroRoot)},
		{"Targets where the weaker `retained_by_root` reading counts fewer co-owned roots", fmt.Sprint(len(weaker)), names(weaker)},
	})

	// aggregates
	var ag [][]string
	var registered []string
	availableSet, partial := map[string]bool{}, map[string]bool{}
	for _, r := range b.Registration {
		if r.hasAggregate() {
			registered = append(registered, r.Repository)
		}
	}
	for _, a := range b.Aggregates {
		ext, roots, local := "-", "-", "-"
		if a.Status == "available" {
			ext, roots, local = fmt.Sprint(a.ExternalPackages), fmt.Sprint(a.DirectRoots), fmt.Sprint(a.RetainingViaLocal)
			availableSet[a.Repository] = true
		} else if a.Status == "unavailable" {
			partial[a.Repository] = true
		}
		ag = append(ag, []string{a.Repository, a.Status, a.Attempt, short(a.Config), a.OwnershipComplete, local, ext, roots})
	}
	// A repository is listed once, and only where the aggregate under
	// every configuration its targets ran under is available.
	var available []string
	for r := range availableSet {
		if !partial[r] {
			available = append(available, r)
		}
	}
	sort.Strings(registered)
	sort.Strings(available)
	out["aggregates"] = mdTableOf([]string{"Repository", "Aggregate status", "Attempt", "Configuration", "Ownership complete",
		"Roots retaining via local", "External packages", "Direct roots"}, ag)
	same := "the two lists are equal"
	if strings.Join(registered, ",") != strings.Join(available, ",") {
		same = "the two lists differ: registered but unavailable " + names(minusList(registered, available)) + "; available but unregistered " + names(minusList(available, registered))
	}
	var incompleteAgg, localAgg []string
	for _, a := range b.Aggregates {
		if a.Status == "available" && a.OwnershipComplete != "true" {
			incompleteAgg = append(incompleteAgg, a.Repository)
		}
		if a.Status == "available" && a.RetainingViaLocal > 0 {
			localAgg = append(localAgg, a.Repository)
		}
	}
	out["available-aggregates"] = "- Repositories whose registration names an aggregate command: " + countAnd(registered) + ".\n" +
		"- Repositories whose paired aggregate is available in the store: " + countAnd(available) + ".\n" +
		"- Comparison by membership: " + same + ".\n" +
		"- Available aggregates with incomplete ownership: " + names(incompleteAgg) + "; with a root retaining via a local boundary: " + names(localAgg) + ".\n"

	// authentication counts
	var runs, authOK, authNo, noRun []string
	for _, c := range b.Comparisons {
		switch {
		case c.Record == "-":
			if c.Outcome == "unauthenticated" {
				noRun = append(noRun, c.Target)
			}
		case c.Authenticated == "yes":
			runs = append(runs, c.Target)
			authOK = append(authOK, c.Target+" ("+c.Outcome+")")
		default:
			runs = append(runs, c.Target)
			authNo = append(authNo, c.Target+" ("+c.Outcome+")")
		}
	}
	// The warnings an authenticated record carried, as the checker printed
	// them and the runner recorded them; each quoted whole. Runs and
	// warnings are counted apart: a run may carry more than one.
	var warnedRuns, warned []string
	for _, c := range b.Comparisons {
		var ws []string
		if c.Warnings != "" && json.Unmarshal([]byte(c.Warnings), &ws) == nil {
			warnedRuns = append(warnedRuns, c.Target)
			for _, w := range ws {
				warned = append(warned, c.Target+": `"+w+"`")
			}
		}
	}
	var attOK, attNo []string
	for _, a := range b.Attempts {
		ok := a.Readable && a.ToolOK == "yes" && a.CheckoutOK == "yes" && a.CopyOK != "no" && a.ExitFileOK == "yes" && a.PreviousOK == "yes"
		if ok {
			attOK = append(attOK, a.Attempt)
		} else {
			attNo = append(attNo, a.Attempt)
		}
	}
	out["authentication"] = mdTableOf([]string{"Quantity", "Count", "Members"}, [][]string{
		{"Checker runs recorded", fmt.Sprint(len(runs)), "targets with a checker record"},
		{"Checker runs authenticated", fmt.Sprint(len(authOK)), "`comparisons.tsv`, `authenticated` yes: a verdict, a refusal or a checker failure"},
		{"Checker runs not authenticated", fmt.Sprint(len(authNo)), names(authNo)},
		{"Comparisons needing a checker run with none recorded", fmt.Sprint(len(noRun)), names(noRun)},
		{"Checker runs carrying a verified warning", fmt.Sprint(len(warnedRuns)), names(warnedRuns)},
		{"Verified warnings those runs carry", fmt.Sprint(len(warned)), names(warned)},
		{"Attempts in the store", fmt.Sprint(len(b.Attempts)), "`attempts.tsv`"},
		{"Attempts whose own evidence verifies", fmt.Sprint(len(attOK)), "readable; tool, checkout, copy, exit file and `previous_attempts` ok"},
		{"Attempts whose own evidence does not verify", fmt.Sprint(len(attNo)), names(attNo)},
	})

	// comparison dispositions
	byOutcome := map[string][]string{}
	for _, c := range b.Comparisons {
		byOutcome[c.Outcome] = append(byOutcome[c.Outcome], c.Target)
	}
	var cd [][]string
	for _, k := range comparisonOutcomes {
		cd = append(cd, []string{"`" + k + "`", fmt.Sprint(len(byOutcome[k])), names(byOutcome[k])})
	}
	out["comparison-dispositions"] = mdTableOf([]string{"Outcome", "Targets", "Members"}, cd)

	// ratio one and change direction
	var r1 [][]string
	var onlyTargetToo, aggregateOnly []string
	for _, c := range b.Comparisons {
		if c.RatioStatus == "defined" && c.AggregateExternal == c.TargetExternal {
			r1 = append(r1, []string{c.Target, fmt.Sprintf("%d/%d", c.AggregateExternal, c.TargetExternal), c.Outcome, optCount(c.OnlyTarget, isVerdict(c.Outcome)), optCount(c.OnlyAggregate, isVerdict(c.Outcome))})
		}
		if c.Outcome == "changed" {
			if c.OnlyTarget > 0 {
				onlyTargetToo = append(onlyTargetToo, c.Target)
			} else {
				aggregateOnly = append(aggregateOnly, c.Target)
			}
		}
	}
	if len(r1) == 0 {
		r1 = append(r1, []string{"none", "-", "-", "-", "-"})
	}
	out["ratio-one"] = mdTableOf([]string{"Target", "Ratio", "Verdict", "Pairs only in the target", "Pairs only in the aggregate"}, r1) +
		"\nChanged targets whose differing pairs are all in the aggregate only: " + countAnd(aggregateOnly) + ". Changed targets with a pair present only in the target: " + countAnd(onlyTargetToo) + ".\n"

	// N/A ratios
	byStatus := map[string][]string{}
	for _, c := range b.Comparisons {
		if c.RatioStatus != "defined" {
			byStatus[c.RatioStatus] = append(byStatus[c.RatioStatus], c.Target)
		}
	}
	var na [][]string
	for _, k := range sortedKeysList(byStatus) {
		na = append(na, []string{k, fmt.Sprint(len(byStatus[k])), names(byStatus[k])})
	}
	if len(na) == 0 {
		na = append(na, []string{"none", "0", "none"})
	}
	out["na-ratios"] = mdTableOf([]string{"Ratio status", "Targets", "Members"}, na)

	// repositories
	var rp [][]string
	var withSummary, withoutSummary []string
	for _, r := range d.Repos {
		rate := r.RateWhy
		if r.Rate != nil {
			rate = fmt.Sprintf("%s = %s", r.Rate, pct(r.Rate.Rat()))
		}
		summary := r.RatioSummary
		if r.RatioSummary == "defined" {
			summary = fmt.Sprintf("median %s, from %s; range %s to %s", dec(r.RatioMedian), r.RatioMedianMiddle, r.RatioMin, r.RatioMax)
			withSummary = append(withSummary, r.Repository)
		} else {
			withoutSummary = append(withoutSummary, r.Repository)
		}
		configuration := r.Configured
		if r.Configured == "unknown" {
			configuration = "unknown: " + strings.Join(r.ConfigUnknown, ", ")
		}
		// The count beside the boolean is of the targets it is read over;
		// where it is read over none (not read, or no admitted target), a
		// "0 of 0" would read as a measured zero, and none is given.
		scoping := r.Scoping
		if r.ScopingTargets > 0 {
			scoping = fmt.Sprintf("%s (%d of %d admitted targets changed)", r.Scoping, r.ScopingChanged, r.ScopingTargets)
		}
		rp = append(rp, []string{r.Repository, r.Class, r.Composition, configuration,
			fmt.Sprintf("%d / %d / %d", r.Admitted, r.Validated, r.Preflight), fmt.Sprint(r.ZeroRoot), fmt.Sprint(r.Roots),
			fmt.Sprint(r.CoOwned), fmt.Sprint(r.LocalOnly), rate, scoping,
			summary, fmt.Sprintf("%d / %d", r.RatioDefined, r.RatioUndefined)})
	}
	out["repositories"] = mdTableOf([]string{"Repository", "Class", "Composition row", "Configuration",
		"Admitted / validated / preflight-passing targets", "Zero-root targets", "Direct roots (Σ), validated targets", "Co-owned (Σ)",
		"Retained only via local (Σ)", "Repository rate", "Target scoping", "Descriptive presentation: median and range of §14.5 ratios", "Ratios defined / undefined"}, rp) +
		"\nRepositories with the descriptive median-and-range presentation: " + countAnd(withSummary) + "; without: " + countAnd(withoutSummary) + ".\n"

	// strata
	var sr2 [][]string
	var split, homogeneous, notHomogeneous, diagnostic, disagree, descriptive []string
	for _, s := range d.Strata {
		med, pool := "N/A", "N/A"
		if s.Median != nil {
			med = fmt.Sprintf("%s (%s), from %s", pct(s.Median), bandOf(s, s.MedianBand), s.MedianMiddle)
		}
		if s.Pooled != nil {
			pool = fmt.Sprintf("%s = %s (%s)", s.Pooled, pct(s.Pooled.Rat()), bandOf(s, s.PooledBand))
		}
		if s.Descriptive {
			descriptive = append(descriptive, s.Name)
		}
		sens := s.Sensitivity
		if s.LOOMedianLo != nil {
			sens = fmt.Sprintf("median %s to %s (%s); pooled %s to %s (%s)", pct(s.LOOMedianLo), pct(s.LOOMedianHi),
				s.LOOMedianBands, pct(s.LOOPooledLo), pct(s.LOOPooledHi), s.LOOPooledBands)
		}
		sr2 = append(sr2, []string{s.Name, s.Configuration, fmt.Sprint(len(s.Members)), admittedCounts(s), names(s.Undetermined),
			fmt.Sprintf("%d / %d", len(s.Defined), len(s.Undefined)), med, pool, s.Disagreement, sens})
		switch s.Layout {
		case "split":
			split = append(split, s.Name)
		case "homogeneous":
			homogeneous = append(homogeneous, s.Name)
		case "not homogeneous":
			notHomogeneous = append(notHomogeneous, s.Name+" ("+names(inNeitherPart(s, d.Repos))+")")
		case "diagnostic":
			diagnostic = append(diagnostic, s.Name+" ("+names(inNeitherPart(s, d.Repos))+")")
		}
		if strings.HasPrefix(s.Disagreement, "yes") {
			disagree = append(disagree, s.Name)
		}
	}
	out["strata"] = mdTableOf([]string{"Stratum", "Configuration", "Repositories", "Admitted beside preflight-passing (ADR-0005, point 4)",
		"Admission undetermined, in no group", "Rate defined / undefined", "Median per-repository rate (band), from its middle rate(s)",
		"Pooled root-level rate: co-owned over the direct roots of the repositories with a defined rate (band)", "Band disagreement", "Leave-one-repository-out"}, sr2) +
		"\nConfiguration presence, the separated reading's operational split: a configured repository's admitted targets all have a verified configuration present, an unconfigured one's all have none. " +
		"Split strata, each also reported in its configured and unconfigured parts: " + groupList(split) + ". Homogeneous strata: " + groupList(homogeneous) +
		". Strata not homogeneous, each with its repositories in neither part and why: " + groupList(notHomogeneous) +
		". Combined-reading diagnostics, the application repositories in neither part grouped by why, conditional on the combined reading and not separated groups: " + groupList(diagnostic) +
		". Strata whose median and pooled bands disagree: " + groupNames(disagree) + ".\n" +
		"\nDescriptive groups, smaller than four repositories, whose bands are descriptive under §14.4: " + groupList(descriptive) +
		". Leave-one-repository-out is N/A, under §14.2, in each group where fewer than four repositories have a defined rate; the column gives that number.\n"

	// two readings
	st := map[string]StratumResult{}
	for _, s := range d.Strata {
		st[s.Name] = s
	}
	crit := map[string]CriterionRow{}
	for _, c := range d.Criteria {
		crit[c.Stratum+"|"+c.Criterion] = c
	}
	app, cfg, unc := st["application"], st["configured application"], st["unconfigured application"]
	medianCell := func(s StratumResult) string {
		if s.Name == "" {
			return "N/A: no repositories in this part"
		}
		if s.Median == nil {
			return "N/A"
		}
		return fmt.Sprintf("%s over %d with a defined rate (%s), *%s*, from %s", pct(s.Median), len(s.Defined), admittedBeside(s), bandOf(s, s.MedianBand), s.MedianMiddle)
	}
	// The pooled rate's denominator is the direct roots of the
	// repositories with a defined rate: one whose rate is unavailable adds
	// none, and one with no root has none to add (stratum).
	pooledCell := func(s StratumResult) string {
		if s.Name == "" {
			return "N/A: no repositories in this part"
		}
		if s.Pooled == nil {
			return "N/A"
		}
		return fmt.Sprintf("%s = %s of %d direct roots over %d with a defined rate (%s), *%s*", s.Pooled, pct(s.Pooled.Rat()), s.Pooled.Den, len(s.Defined),
			admittedBeside(s), bandOf(s, s.PooledBand))
	}
	looM := func(s StratumResult) string {
		if s.Name == "" {
			return "N/A: no repositories in this part"
		}
		if s.LOOMedianLo == nil {
			return s.Sensitivity
		}
		return fmt.Sprintf("%s to %s, bands %s", pct(s.LOOMedianLo), pct(s.LOOMedianHi), s.LOOMedianBands)
	}
	looP := func(s StratumResult) string {
		if s.Name == "" {
			return "N/A: no repositories in this part"
		}
		if s.LOOPooledLo == nil {
			return s.Sensitivity
		}
		return fmt.Sprintf("%s to %s, bands %s", pct(s.LOOPooledLo), pct(s.LOOPooledHi), s.LOOPooledBands)
	}
	scopingCell := func(name string) string {
		c := crit[name+"|target scoping changes attribution"]
		return fmt.Sprintf("%s; denominator %s; excluded %s", c.Measured, c.Denominator, c.Excluded)
	}
	out["two-readings"] = mdTableOf([]string{"Figure", "If one figure may span both kinds (§14.2 as written)",
		"If configuration present and configuration absent stay apart (conditional; the ruling of 2026-09-25 read as configuration presence)"}, [][]string{
		{"Median per-repository co-ownership rate, band", medianCell(app), "configured: " + medianCell(cfg) + "; unconfigured: " + medianCell(unc)},
		{"Pooled root-level rate, band", pooledCell(app), "configured: " + pooledCell(cfg) + "; unconfigured: " + pooledCell(unc)},
		{"Median, leave-one-repository-out", looM(app), "configured: " + looM(cfg) + "; unconfigured: " + looM(unc)},
		{"Pooled, leave-one-repository-out", looP(app), "configured: " + looP(cfg) + "; unconfigured: " + looP(unc)},
		{"Target scoping changes attribution", scopingCell("application"), "configured: " + scopingCell("configured application") + "; unconfigured: " + scopingCell("unconfigured application")},
	})
	var neither, notObserved []string
	for _, r := range d.Repos {
		switch {
		case r.Stratum != "application":
		case r.onlyUndetermined():
			notObserved = append(notObserved, undeterminedReason(r))
		case r.Admitted > 0 && r.Configured != "configured" && r.Configured != "unconfigured":
			neither = append(neither, neitherReason(r))
		}
	}
	out["two-readings"] += "\nApplication repositories in neither the configured nor the unconfigured part: " + names(neither) +
		". A repository in neither part is one repository observation of the combined reading and in neither group of the separated one; the *strata* block's mixed and unknown application rows, where there are any, are combined-reading diagnostics of such repositories, conditional on that reading, not separated groups.\n" +
		"\nApplication repositories with no established admitted target and a target whose admission is undetermined, observations of neither reading and named beside both: " + names(notObserved) + ".\n"
	// Disclosure, not a third group: the repositories whose admitted
	// targets ran under a verified configuration declaring no rule. They are
	// in the configured group by configuration presence; how a zero-rule
	// configuration belongs in the separated reading is the owner's open
	// question (CORPUS-RESULTS.md, Findings).
	zero := map[string]bool{}
	for _, c := range b.Configs {
		// A configuration that does not parse declares nothing that was
		// read: it is not an empty policy, and is not disclosed as one.
		if c.BytesOK && c.Parses && len(c.DeclaredRules) == 0 && len(c.UsedBy) > 0 {
			zero[c.Repository] = true
		}
	}
	var zeroRule []string
	for _, r := range d.Repos {
		if zero[r.Repository] && r.Admitted > 0 {
			zeroRule = append(zeroRule, r.Repository+" ("+r.Configured+")")
		}
	}
	out["two-readings"] += "\nRepositories whose admitted targets ran under a verified configuration declaring no rule, disclosed and not grouped apart: " + names(zeroRule) + ".\n"

	// The three named denominators of the target-scoping criterion, by
	// membership, under each reading: the application repositories, those
	// outside the §14.5 exception, and those with a scored boolean.
	var dr2 [][]string
	for _, part := range []struct{ name, configured string }{{"all", ""}, {"configured", "configured"}, {"unconfigured", "unconfigured"}} {
		var appRepos, outside, scored, changed, neitherPart, notObserved []string
		for _, r := range d.Repos {
			if r.Stratum == "application" && r.onlyUndetermined() {
				notObserved = append(notObserved, r.Repository)
				continue
			}
			if r.Stratum != "application" || r.Admitted == 0 {
				continue
			}
			if part.configured != "" && r.Configured != part.configured {
				if r.Configured != "configured" && r.Configured != "unconfigured" {
					neitherPart = append(neitherPart, neitherReason(r))
				}
				continue
			}
			appRepos = append(appRepos, r.Repository)
			if r.Scoping != "undefined: §14.5 exception" {
				outside = append(outside, r.Repository)
			}
			if r.Scoping == "changed" || r.Scoping == "unchanged" {
				scored = append(scored, r.Repository)
			}
			if r.Scoping == "changed" {
				changed = append(changed, r.Repository)
			}
		}
		excludedHere := countAnd(neitherPart)
		if part.configured == "" {
			excludedHere = "none: the combined reading has every application repository"
		}
		group := map[string]string{"all": "application", "configured": "configured application", "unconfigured": "unconfigured application"}[part.name]
		dr2 = append(dr2, []string{part.name, countAnd(appRepos), admittedCounts(st[group]), countAnd(outside), countAnd(scored), countAnd(changed), excludedHere,
			countAnd(notObserved)})
	}
	out["scoping-denominators"] = mdTableOf([]string{"Reading", "Application repositories", "Admitted beside preflight-passing (ADR-0005, point 4)",
		"Outside the §14.5 exception", "With a scored boolean", "Changed", "In neither homogeneous part", "Admission undetermined, in no group"}, dr2)

	// §14.6 criteria
	coRow := func(name string) string {
		s := st[name]
		if s.Median == nil || s.Pooled == nil {
			return "N/A"
		}
		return fmt.Sprintf("median %s, *%s*; pooled %s = %s of %d direct roots, *%s*", pct(s.Median), bandOf(s, s.MedianBand), s.Pooled, pct(s.Pooled.Rat()), s.Pooled.Den,
			bandOf(s, s.PooledBand))
	}
	coDen := func(name string) string {
		c := crit[name+"|a direct root is also reachable transitively"]
		return c.Denominator + "; excluded " + c.Excluded
	}
	out["criteria"] = mdTableOf([]string{"Criterion", "Status", "Measured, one figure spanning both kinds", "Measured, configured and unconfigured apart", "Denominator; excluded"}, [][]string{
		{"package ranking differs materially from module ranking", "not evaluated", "—", "—", "no ranking comparison was computed, and \"materially\" has no operational definition"},
		{"edge-removal impact differs from subtree size", "not evaluated", "—", "—", "no subtree size was measured; the surface documents carry no subtree figure"},
		{"a direct root is also reachable transitively", "measured", coRow("application"),
			"configured: " + coRow("configured application") + "; unconfigured: " + coRow("unconfigured application"),
			"all: " + coDen("application") + "; configured: " + coDen("configured application") + "; unconfigured: " + coDen("unconfigured application")},
		{"target scoping changes attribution", "measured; \"common\" not evaluated", crit["application|target scoping changes attribution"].Measured,
			"configured: " + crit["configured application|target scoping changes attribution"].Measured + "; unconfigured: " + crit["unconfigured application|target scoping changes attribution"].Measured,
			"all: " + crit["application|target scoping changes attribution"].Denominator + "; excluded " + crit["application|target scoping changes attribution"].Excluded +
				"; configured: " + crit["configured application|target scoping changes attribution"].Denominator + "; excluded " + crit["configured application|target scoping changes attribution"].Excluded +
				"; unconfigured: " + crit["unconfigured application|target scoping changes attribution"].Denominator + "; excluded " + crit["unconfigured application|target scoping changes attribution"].Excluded},
		{"absolute package surface is surprising", "not evaluated", "—", "—", "no operational definition of \"surprising\", and no decision-value measurement"},
		{"shared ownership changes removal conclusions", "not evaluated", "—", "—", "no removal-conclusion comparison was computed"},
		{"reverse ownership accelerates dependency tracing", "not evaluated", "—", "—", "no timing or task measurement exists"},
	})

	// findings: every finding is a check's on the archive and the records;
	// the derivation reports none of its own.
	// Input-validation findings are the checks' (findings.tsv), and each
	// takes out what depends on its evidence. Statistical findings are the
	// figures' own, §14.2's "Pooled and median disagreeing is itself a
	// finding", already computed per stratum; they invalidate nothing.
	if len(b.Findings) == 0 {
		out["findings"] = "Input validation: no finding; `findings.tsv` is empty.\n"
	} else {
		var fr [][]string
		for _, f := range b.Findings {
			fr = append(fr, []string{f.Check, f.Condition, f.Kind, f.Subject, f.Detail})
		}
		out["findings"] = "Input validation: " + plural(len(b.Findings), "finding") + ", in `findings.tsv`:\n\n" +
			mdTableOf([]string{"Check", "Condition", "Kind", "Subject", "Detail"}, fr)
	}
	var disagreements []string
	for _, s := range d.Strata {
		if strings.HasPrefix(s.Disagreement, "yes") {
			disagreements = append(disagreements, s.Name+" ("+strings.TrimPrefix(s.Disagreement, "yes: ")+")")
		}
	}
	if len(disagreements) == 0 {
		out["findings"] += "\nStatistical findings, which invalidate no observation: no stratum's median and pooled bands disagree.\n"
	} else {
		out["findings"] += "\nStatistical findings, which invalidate no observation: median and pooled bands disagree in " + plural(len(disagreements), "stratum") +
			": " + groupNames(disagreements) + ".\n"
	}
	return out
}

// inNeitherPart is a stratum's members in neither presence part, each with
// its reason.
func inNeitherPart(s StratumResult, repos []RepoResult) []string {
	in := map[string]bool{}
	for _, m := range s.Members {
		in[m] = true
	}
	var out []string
	for _, r := range repos {
		if in[r.Repository] && r.Configured != "configured" && r.Configured != "unconfigured" {
			out = append(out, neitherReason(r))
		}
	}
	return out
}

// plural prints a count with its noun.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	if noun == "stratum" {
		return fmt.Sprintf("%d strata", n)
	}
	if strings.HasSuffix(noun, "y") {
		return fmt.Sprintf("%d %sies", n, strings.TrimSuffix(noun, "y"))
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func digestsCell(set map[string]bool) string {
	if len(set) == 0 {
		return "none archived"
	}
	var parts []string
	for _, d := range sortedSet(set) {
		parts = append(parts, "`"+d+"`")
	}
	return strings.Join(parts, "; ")
}

func minusList(a, b []string) []string {
	in := map[string]bool{}
	for _, x := range b {
		in[x] = true
	}
	var out []string
	for _, x := range a {
		if !in[x] {
			out = append(out, x)
		}
	}
	return out
}

const (
	blockOpen  = "<!-- generated: "
	blockClose = "<!-- end: "
)

// blockSpans locates every generated block in a record: the text between
// its open marker line and its close marker line. A marker is recognised
// only at the start of a line, so prose that mentions the marker syntax is
// not a block.
func blockSpans(doc string) (map[string][2]int, []string, error) {
	spans := map[string][2]int{}
	var order []string
	pos := 0
	for {
		start := lineStartIndex(doc, blockOpen, pos)
		if start < 0 {
			break
		}
		nameEnd := strings.Index(doc[start:], " -->\n")
		if nameEnd < 0 {
			return nil, nil, fmt.Errorf("unterminated block marker at offset %d", start)
		}
		name := doc[start+len(blockOpen) : start+nameEnd]
		if strings.ContainsAny(name, " \n<>") {
			return nil, nil, fmt.Errorf("malformed block name %q", name)
		}
		contentStart := start + nameEnd + len(" -->\n")
		closeMarker := blockClose + name + " -->"
		j := lineStartIndex(doc, closeMarker, contentStart)
		if j < 0 {
			return nil, nil, fmt.Errorf("block %q has no end marker", name)
		}
		if _, dup := spans[name]; dup {
			return nil, nil, fmt.Errorf("block %q appears twice", name)
		}
		spans[name] = [2]int{contentStart, j}
		order = append(order, name)
		pos = j + len(closeMarker)
	}
	return spans, order, nil
}

// lineStartIndex is the index of the first occurrence of marker at the
// start of a line at or after from, or -1.
func lineStartIndex(doc, marker string, from int) int {
	for i := from; i <= len(doc)-len(marker); {
		j := strings.Index(doc[i:], marker)
		if j < 0 {
			return -1
		}
		at := i + j
		if at == 0 || doc[at-1] == '\n' {
			return at
		}
		i = at + 1
	}
	return -1
}

// spliceBlocks replaces every generated block's content in the record with
// its rendering. Every rendered block must have a place in the record and
// every marker in the record a rendering.
func spliceBlocks(doc string, blocks map[string]string) (string, error) {
	spans, order, err := blockSpans(doc)
	if err != nil {
		return "", err
	}
	for name := range blocks {
		if _, ok := spans[name]; !ok {
			return "", fmt.Errorf("the record has no block %q", name)
		}
	}
	var b strings.Builder
	pos := 0
	for _, name := range order {
		content, ok := blocks[name]
		if !ok {
			return "", fmt.Errorf("the record's block %q is not generated", name)
		}
		s := spans[name]
		b.WriteString(doc[pos:s[0]])
		b.WriteString(content)
		pos = s[1]
	}
	b.WriteString(doc[pos:])
	return b.String(), nil
}

// checkBlocks compares the record's generated blocks with their renderings,
// returning the names that differ, are missing or are not generated.
func checkBlocks(doc string, blocks map[string]string) ([]string, error) {
	spans, _, err := blockSpans(doc)
	if err != nil {
		return nil, err
	}
	var differ []string
	for _, name := range sortedKeysString(blocks) {
		s, ok := spans[name]
		switch {
		case !ok:
			differ = append(differ, name+" (not in the record)")
		case doc[s[0]:s[1]] != blocks[name]:
			differ = append(differ, name)
		}
	}
	for name := range spans {
		if _, ok := blocks[name]; !ok {
			differ = append(differ, name+" (in the record, not generated)")
		}
	}
	sort.Strings(differ)
	return differ, nil
}

func sortedKeysString(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
