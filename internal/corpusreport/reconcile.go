package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The checks of CORPUS-REPORT-PLAN.md §4.2, in order. Each failed check is
// a finding, reported with its subject and never repaired around; a record
// that cannot be read at all is a refusal (conditions.go) and stops the
// command. The verified surface is exactly the plan's list; nothing here
// claims more.

// Options are the identities the report is asked to verify, each from the
// owner's brief and each checked against the archive rather than trusted.
type Options struct {
	ToolsCommit       string
	AdmitSession      string
	CompareSession    string
	CommittedManifest []byte
	Collection        string // the collection record's text
	Registration      string // the registration's text
}

// FindingRow is one discrepancy between the archive and the records, or
// within the archive. Check is the stable name of the check that failed and
// Condition the one predicate within it.
type FindingRow struct{ Check, Condition, Kind, Subject, Detail string }

// Base is everything read from the archive and the records, before any
// statistic: the base tables.
type Base struct {
	ArchiveSHA256  string
	ManifestSHA256 string
	Findings       []FindingRow
	Tools          []ToolRow
	Sessions       []SessionRow
	Membership     []MemberRow
	Attempts       []AttemptRow
	Registration   []RepoMeta
	Targets        []TargetRow
	Configurations []ConfigUseRow
	Configs        []ConfigRow
	Aggregates     []AggregateRow
	Comparisons    []ComparisonRow
}

// ToolRow is one archived executable: the runner of a session, or a depmag
// or scopecheck under its tools/. Digest is computed from the archived
// bytes; Recorded is what the identity file (or session.json, for the
// runner) says.
type ToolRow struct {
	Session, Stage, Tool, Digest, Recorded, MainPath, Platform, Revision, Modified, OK string
}

type SessionRow struct {
	Name, Stage, Started, Ended   string
	ManifestOK, RunnerOK, ToolsOK string
	Flags, Result, Error          string
}

// MemberRow is one row of the collection record's target table and what
// became of it. The attempt-derived cells are meaningful only where
// Readable: every attempt of the target parses and names its own
// directory. Where one does not, those cells are absent and nothing is
// computed from the target (plan §5, F4).
type MemberRow struct {
	Row                             int
	Target, Repository, Disposition string
	InManifest                      bool
	Readable                        bool
	Attempts                        int
	// The purposes, each counted from the attempt records themselves when
	// the tables are generated, and held to attempts.tsv, itself a
	// committed table, when they are read back without the archive
	// (crossReferences): Initial, Reruns and ConfiguredAttempts are the
	// runner's three; ConfiguredFirst is the configured attempts that are
	// their target's numerically first, ConfiguredReruns those that are
	// not.
	Initial, Reruns, ConfiguredAttempts int
	ConfiguredFirst, ConfiguredReruns   int
	OtherPurpose                        int
	Unreadable                          int
	Latest, Admission, Configured       string
	// AdmissionState and AdmittedAttempt are the admission assessment's two
	// facts (admissionAssessment): whether the runner admitted the target,
	// and the validated admitted attempt; Admission is the one status every
	// record gives, where they agree on one the runner writes.
	AdmissionState, AdmittedAttempt string
	// ComparisonAdmission is the admission status the comparison session's
	// own reassessment recorded in the target's disposition: one the runner
	// writes, "unknown" for one it does not, "-" where there is no
	// disposition. It is that session's record, no vote on the assessment.
	ComparisonAdmission           string
	ComparisonRecords             int
	ComparisonOutcome, Accounting string
}

// AttemptRow is every attempt in the store, target or aggregate, admitted
// or not, with its purpose read verbatim.
type AttemptRow struct {
	Kind, Subject, Attempt, Session string
	Readable                        bool
	Identity                        string // "ok", or what contradicts the directory
	Purpose, Config                 string
	Previous                        []string
	PreviousOK                      string
	ToolOK, CheckoutOK, CopyOK      string
	Exit                            int
	Outcome                         string
	ExitFileOK                      string
	OwnershipComplete               string // true, false, or - without a document
	UnresolvedLocal, LocalModules   int    // valid only with a document
	ConfigDigestCheck               string
	Reason                          string
}

type RepoMeta struct {
	Repository, Section, Class, Composition, Origin, Pin string
	Preflight                                            int
	Aggregate                                            string
}

// hasAggregate says whether the registration names an aggregate command for
// the repository, as the aggregate cell of registration.tsv writes it.
func (m RepoMeta) hasAggregate() bool {
	return !strings.HasPrefix(m.Aggregate, "none:") && !strings.HasPrefix(m.Aggregate, "exception")
}

type TargetRow struct {
	Target, Repository, Class, Attempt string
	Configured                         bool
	Config                             string
	OwnershipComplete                  bool
	ExternalPackages, ExternalModules  int
	Retention
}

type ConfigUseRow struct {
	Target, Repository string
	Configured         bool
	Config             string
	BytesVerified      string
	DeclaredRules      []Rule
	Assertions         []string
	AppliedRules       []Rule
	AssertedModules    []string
	UnmatchedRules     []Rule
}

type ConfigRow struct {
	Digest, Repository, Origin, Session string
	BytesOK                             bool
	Bytes                               int
	// Parses says whether the bytes parse as a configuration; where they
	// do not, DeclaredRules is empty and is no evidence of an empty policy.
	Parses        bool
	DeclaredRules []Rule
	Canonical     string
	// AuthorityText is the evidence file's authority field, verbatim: the
	// archive supplies no structured category, and nothing here classifies
	// the text.
	AuthorityText string
	TriggeredBy   []string
	UsedBy        []string
	Draft         string
}

type AggregateRow struct {
	Repository, Status, Attempt, Config, Earlier string
	OwnershipComplete                            string
	RetainingViaLocal                            int
	ExternalPackages, DirectRoots                int
	Why                                          string
	// Cond names why an aggregate is unavailable.
	Cond string
}

type ComparisonRow struct {
	Target, Repository, Outcome, Record, Exit string
	TargetAttempt, AggregateAttempt           string
	PairsTarget, PairsAggregate               int
	OnlyTarget, OnlyAggregate                 int
	TargetExternal, AggregateExternal         int
	RatioStatus                               string
	Authenticated                             string
	// Warnings are the checker's warnings an authenticated run carried, as
	// it printed them less its "scopecheck: warning: " prefix, verified
	// against the run's two documents and the runner's record, as a JSON
	// array of strings (warningsCell); "" where none, and for every run that
	// did not authenticate.
	Warnings string
}

// builder carries the archive and the records through the checks.
type builder struct {
	ev    *Evidence
	opt   Options
	b     *Base
	m     *Manifest
	rows  []RecordRow
	store string // the host store root the sessions name, used only to strip it
	adm   map[string]Admission
	// assess is each target's admission assessment (admission): whether the
	// runner admitted it, and the validated admitted attempt. adm holds a
	// target's admission.json entry only where it has exactly one.
	assess map[string]admissionAssessment
	docs   map[string]*Doc     // admitted target documents by target
	atts   map[string]*Attempt // every readable attempt by kind/id
	// unreadable lists, per subject, the attempts that contradict their
	// directory; a subject with any has nothing computed from it.
	unreadable map[string][]string
	// disp is a target's comparison disposition where comparisons.json
	// gives it exactly one; dispositions holds every one it gives, so that a
	// target with several has none selected (comparisonChecks).
	disp         map[string]Comparison
	dispositions map[string][]Comparison
	// The pipeline's state (pipeline.go): what each finding invalidates,
	// and the candidates selection reads.
	inv           invalid
	cand          map[string]*targetCand
	candOrder     []string
	agg           map[string]*aggCand
	aggOrder      []string
	comp          map[string]*compCand
	configSession map[string]string // a configuration's configure session
}

// find records that one condition of one check failed.
func (bd *builder) find(check, cond, kind, subject, format string, a ...any) {
	bd.b.Findings = append(bd.b.Findings, FindingRow{check, cond, kind, subject, fmt.Sprintf(format, a...)})
	bd.inv.add(bd.scopeOf(check, cond, subject), subject, check+"/"+cond)
}

// build reads the base tables. It returns an error only when the archive or
// a record cannot be read as what it must be; every other discrepancy is a
// finding.
func build(ev *Evidence, opt Options) (*Base, error) {
	bd := &builder{ev: ev, opt: opt, b: &Base{ArchiveSHA256: ev.SHA256},
		adm: map[string]Admission{}, assess: map[string]admissionAssessment{}, docs: map[string]*Doc{}, atts: map[string]*Attempt{}, unreadable: map[string][]string{},
		cand: map[string]*targetCand{}, agg: map[string]*aggCand{}, comp: map[string]*compCand{}, configSession: map[string]string{}}
	if err := bd.sessions(); err != nil {
		return nil, err
	}
	if err := bd.membership(); err != nil {
		return nil, err
	}
	bd.storeLayout()
	if err := bd.attempts(); err != nil {
		return nil, err
	}
	if err := bd.admission(); err != nil {
		return nil, err
	}
	// Every check runs before any input is selected (pipeline.go).
	bd.targetChecks()
	if err := bd.configs(); err != nil {
		return nil, err
	}
	bd.aggregateChecks()
	if err := bd.comparisonChecks(); err != nil {
		return nil, err
	}
	bd.selectInputs()
	bd.accounting()
	sortFindings(bd.b.Findings)
	return bd.b, nil
}

func sortFindings(fs []FindingRow) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Subject < b.Subject
	})
}

// rel turns a host path the runner recorded into its store-relative path.
func (bd *builder) rel(p string) (string, bool) {
	r, ok := strings.CutPrefix(p, bd.store+"/")
	return r, ok
}

// member is a store-relative path as the archive names it: relative to the
// archive's root, under the store's one top-level directory.
func (bd *builder) member(rel string) string { return bd.ev.Top + "/" + rel }

func flagValue(args []string, name string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == name {
			return args[i+1]
		}
	}
	return ""
}

// stageTool is the tool each stage runs and archives under tools/: a
// collect or aggregate session runs depmag, a compare session scopecheck;
// the other stages run neither.
var stageTool = map[string]string{"collect": "depmag", "aggregate": "depmag", "compare": "scopecheck"}

// file reads an archived file that must exist; a missing one is a refusal.
func (bd *builder) file(rel string) ([]byte, error) {
	b, ok := bd.ev.Files[rel]
	if !ok {
		return nil, refuse("archive", "missing", "the archive has no member %s", bd.member(rel))
	}
	return b, nil
}

// sessions is check 1, evidence identity: every session's manifest, runner
// and tools, by bytes and by identity, and the named admission and
// comparison sessions. It also reads the committed manifest, the
// registration's machine form, and holds every archived manifest to it.
func (bd *builder) sessions() error {
	m := &Manifest{}
	if err := strict(bd.opt.CommittedManifest, m); err != nil {
		return refuse("fatal", "committed-manifest", "the committed manifest: %v", err)
	}
	for _, r := range m.Repositories {
		if _, err := registeredContext(r); err != nil {
			return fmt.Errorf("the committed manifest: %s: %w", r.Name, err)
		}
	}
	names := map[string]bool{}
	for _, r := range m.Repositories {
		if names[r.Name] {
			return refuse("fatal", "repository-duplicate", "the committed manifest lists repository %q twice", r.Name)
		}
		names[r.Name] = true
	}
	for _, t := range m.Targets {
		if !names[t.Repository] {
			return refuse("fatal", "target-repository", "the committed manifest: row %d names repository %q, which it does not hold", t.Row, t.Repository)
		}
	}
	bd.m = m
	bd.b.ManifestSHA256 = sha256Hex(bd.opt.CommittedManifest)

	stores := map[string]bool{}
	var admit, compare []string
	if len(bd.ev.sessions()) == 0 {
		return refuse("fatal", "no-sessions", "the archive holds no session")
	}
	for _, name := range bd.ev.sessions() {
		dir := "sessions/" + name
		var st SessionStart
		var en SessionEnd
		row := SessionRow{Name: name, ManifestOK: "yes", RunnerOK: "yes", ToolsOK: "-"}
		b, err := bd.file(dir + "/session.json")
		if err != nil {
			return err
		}
		if err := strict(b, &st); err != nil {
			return refuse("session-json", "parse", "%s/session.json: %v", dir, err)
		}
		b, err = bd.file(dir + "/session-end.json")
		if err != nil {
			return err
		}
		if err := strict(b, &en); err != nil {
			return refuse("session-end-json", "parse", "%s/session-end.json: %v", dir, err)
		}
		// The exact times, so that the order of sessions started within one
		// second is the archive's.
		row.Stage, row.Started, row.Ended = st.Stage, st.Started.UTC().Format(time.RFC3339Nano), en.Ended.UTC().Format(time.RFC3339Nano)
		if !strings.Contains(name, "-"+st.Stage+"-") {
			bd.find("session-stage", "name", "session", name, "session.json names stage %s", st.Stage)
		}
		stores[flagValue(st.Args, "-store")] = true
		if bd.ev.Digest[dir+"/manifest.json"] != st.ManifestSHA256 {
			row.ManifestOK = "no"
			bd.find("session-manifest", "digest", "session", name, "the archived manifest does not hash to session.json's manifest_sha256")
		}
		if st.ManifestSource != "embedded" {
			row.ManifestOK = "no"
			bd.find("session-manifest", "source", "session", name, "the session's manifest was %q, not the embedded one", st.ManifestSource)
		}
		if bd.ev.Digest[dir+"/manifest.json"] != bd.b.ManifestSHA256 {
			row.ManifestOK = "no"
			bd.find("session-manifest", "committed", "session", name, "the archived manifest hashes to %s; the committed manifest to %s", bd.ev.Digest[dir+"/manifest.json"], bd.b.ManifestSHA256)
		}
		// The runner: an absent member hashes to nothing, which an empty
		// recorded digest would match; its absence is a finding of its own.
		runnerDigest, runner := bd.ev.Digest[dir+"/runner.bin"]
		tr := ToolRow{Session: name, Stage: st.Stage, Tool: "runner", Digest: runnerDigest, Recorded: st.RunnerSHA256,
			MainPath: st.RunnerBuild.MainPath, Platform: st.RunnerBuild.GOOS + "/" + st.RunnerBuild.GOARCH,
			Revision: st.RunnerBuild.Revision, Modified: st.RunnerBuild.Modified, OK: "yes"}
		if !runner {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "absent", "session", name, "runner.bin is not archived")
		}
		if runner && runnerDigest != st.RunnerSHA256 {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "digest", "session", name, "runner.bin does not hash to runner_sha256")
		}
		if st.RunnerBuild.Revision != bd.opt.ToolsCommit {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "revision", "session", name, "the runner was built from %s, not the tools commit", st.RunnerBuild.Revision)
		}
		if st.RunnerBuild.Modified != "false" {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "modified", "session", name, "the runner was built from a modified tree")
		}
		if st.RunnerBuild.MainPath != "github.com/lucaf/depmag/internal/corpusownership" {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "main-path", "session", name, "the runner is %s, not the corpusownership runner", st.RunnerBuild.MainPath)
		}
		bd.b.Tools = append(bd.b.Tools, tr)
		for _, tool := range []string{"depmag", "scopecheck"} {
			p := dir + "/tools/" + tool
			digest, ok := bd.ev.Digest[p]
			if !ok && stageTool[st.Stage] == tool {
				row.ToolsOK = "no"
				bd.find("session-tools", "absent", "session", name, "a %s session's tools/%s is not archived", st.Stage, tool)
			}
			if !ok {
				continue
			}
			if row.ToolsOK == "-" {
				row.ToolsOK = "yes"
			}
			tr := ToolRow{Session: name, Stage: st.Stage, Tool: tool, Digest: digest, OK: "yes"}
			var id ToolIdentity
			ib, err := bd.file(p + ".identity.json")
			if err != nil {
				return err
			}
			if err := strict(ib, &id); err != nil {
				return refuse("session-tools", "identity-json", "%s.identity.json: %v", p, err)
			}
			tr.Recorded, tr.MainPath, tr.Platform, tr.Revision, tr.Modified = id.SHA256, id.MainPath, id.GOOS+"/"+id.GOARCH, id.Revision, id.Modified
			if cond, err := checkTool(id, tool, bd.opt.ToolsCommit); err != nil {
				row.ToolsOK, tr.OK = "no", "no"
				bd.find("session-tools", cond, "session", name, "tools/%s: %v", tool, err)
			}
			if id.SHA256 != digest {
				row.ToolsOK, tr.OK = "no", "no"
				bd.find("session-tools", "bytes", "session", name, "tools/%s's bytes hash to %s, its identity says %s", tool, digest, id.SHA256)
			}
			bd.b.Tools = append(bd.b.Tools, tr)
		}
		var flags []string
		for _, f := range []string{"-targets", "-repos", "-config", "-reason", "-repo"} {
			if v := flagValue(st.Args, f); v != "" {
				flags = append(flags, f+"="+v)
			}
		}
		// A file named on the command line is a host path; only its base
		// name is recorded.
		for _, f := range []string{"-file", "-evidence", "-exclusions", "-acquisition-evidence"} {
			if v := flagValue(st.Args, f); v != "" {
				flags = append(flags, f+"=…/"+path.Base(v))
			}
		}
		row.Flags = strings.Join(flags, " ")
		row.Error = textForOutput(en.Summary.Error)
		row.Result = compactResult(en.Summary.Result)
		if st.Stage == "admit" {
			admit = append(admit, name)
		}
		if st.Stage == "compare" {
			compare = append(compare, name)
		}
		bd.b.Sessions = append(bd.b.Sessions, row)
	}
	if len(stores) != 1 {
		return refuse("fatal", "stores", "the sessions name %d different stores", len(stores))
	}
	for s := range stores {
		bd.store = s
	}
	if !path.IsAbs(bd.store) || path.Clean(bd.store) != bd.store {
		return refuse("fatal", "store-path", "the sessions name the store %q, not an absolute clean path", pathForOutput(bd.store))
	}
	// The tool identities' archived paths are compared once the store is
	// known.
	for i := range bd.b.Tools {
		tr := &bd.b.Tools[i]
		if tr.Tool == "runner" {
			continue
		}
		var id ToolIdentity
		_ = strict(bd.ev.Files["sessions/"+tr.Session+"/tools/"+tr.Tool+".identity.json"], &id)
		if rp, ok := bd.rel(id.Path); !ok || rp != "sessions/"+tr.Session+"/tools/"+tr.Tool {
			tr.OK = "no"
			bd.find("session-tools", "archived-path", "session", tr.Session, "tools/%s's identity names %s, not its own archived path", tr.Tool, pathForOutput(id.Path))
		}
	}
	if path.Base(bd.store) != bd.ev.Top {
		bd.find("session-store-name", "name", "session", "store", "the sessions' store is named %s, the archive's top directory %s", path.Base(bd.store), bd.ev.Top)
	}
	if len(admit) != 1 {
		bd.find("session-named", "admit-count", "session", bd.opt.AdmitSession, "the archive holds %d admit sessions", len(admit))
	}
	if len(admit) == 1 && admit[0] != bd.opt.AdmitSession {
		bd.find("session-named", "admit-name", "session", bd.opt.AdmitSession, "the archive's admit session is %s", admit[0])
	}
	if len(compare) != 1 {
		bd.find("session-named", "compare-count", "session", bd.opt.CompareSession, "the archive holds %d compare sessions", len(compare))
	}
	if len(compare) == 1 && compare[0] != bd.opt.CompareSession {
		bd.find("session-named", "compare-name", "session", bd.opt.CompareSession, "the archive's compare session is %s", compare[0])
	}
	if _, ok := bd.ev.Files["sessions/"+bd.opt.AdmitSession+"/session.json"]; !ok {
		return refuse("fatal", "admit-session", "the named admission session %s is not archived", bd.opt.AdmitSession)
	}
	if _, ok := bd.ev.Files["sessions/"+bd.opt.CompareSession+"/session.json"]; !ok {
		return refuse("fatal", "compare-session", "the named comparison session %s is not archived", bd.opt.CompareSession)
	}
	return nil
}

// pathForOutput is a host path reduced to its base name, so that no
// machine-local path reaches a table.
func pathForOutput(p string) string { return "…/" + path.Base(p) }

// hostPath is an absolute path inside free text: a word that begins with a
// slash.
var hostPath = regexp.MustCompile(`(^|[\s("'])(/[^\s"')]+)`)

// textForOutput is archived free text with every host path in it reduced
// to its base name, as pathForOutput does; nothing else is changed.
func textForOutput(s string) string {
	return hostPath.ReplaceAllStringFunc(s, func(m string) string {
		sub := hostPath.FindStringSubmatch(m)
		return sub[1] + pathForOutput(sub[2])
	})
}

func compactResult(raw json.RawMessage) string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return strings.Join(list, ",")
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var buf bytes.Buffer
	if json.Compact(&buf, raw) == nil {
		return buf.String()
	}
	return string(raw)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// checkTool is the runner's own check of a tool's build identity. It names
// the condition that failed.
func checkTool(id ToolIdentity, tool, commit string) (string, error) {
	main := map[string]string{"depmag": "github.com/lucaf/depmag/cmd/depmag", "scopecheck": "github.com/lucaf/depmag/internal/scopecheck"}[tool]
	if id.MainPath != main {
		return "main-path", fmt.Errorf("built from %q, not %s", id.MainPath, main)
	}
	if tool == "depmag" && id.GOOS+"/"+id.GOARCH != "linux/amd64" {
		return "platform", fmt.Errorf("built for %s/%s, not linux/amd64", id.GOOS, id.GOARCH)
	}
	if id.Revision != commit {
		return "revision", fmt.Errorf("built from %s, not the tools commit %s", id.Revision, commit)
	}
	if id.Modified != "false" {
		return "modified", fmt.Errorf("built from a modified tree (vcs.modified=%s)", id.Modified)
	}
	return "", nil
}

// membership is check 2, registered target membership: the manifest's
// targets are exactly the collection record's accepted rows, by row number
// and repository; the dropped rows are absent from it. The registration
// rows carry each repository's class, section and pin from the manifest and
// its composition row and origin pool from the registration's summary.
func (bd *builder) membership() error {
	rows, err := recordRows(bd.opt.Collection)
	if err != nil {
		return fmt.Errorf("collection record: %w", err)
	}
	bd.rows = rows
	summary, err := summaryRows(bd.opt.Registration)
	if err != nil {
		return fmt.Errorf("registration: %w", err)
	}
	// The membership table is the collection record's rows, and every
	// manifest target is accounted by the row of its number. A manifest
	// whose targets do not correspond one to one with record rows of the
	// same repository leaves a target with no row, or two targets in one,
	// and no table can account it: that is a refusal, exit 2, naming the
	// row, not a finding.
	byRow := map[int]Target{}
	for _, t := range bd.m.Targets {
		if prev, dup := byRow[t.Row]; dup {
			return refuse("manifest-row-dup", "duplicate", "the manifest lists row %d twice, as %s and %s", t.Row, prev.ID(), t.ID())
		}
		byRow[t.Row] = t
	}
	recRows := map[int]bool{}
	for _, r := range rows {
		recRows[r.Row] = true
		if t, in := byRow[r.Row]; in && t.Repository != r.Repo {
			return refuse("manifest-repository", "mismatch", "row %d: the manifest's target %s is of %s, the collection record's row of %s", r.Row, t.ID(), t.Repository, r.Repo)
		}
	}
	for _, row := range sortedKeysTarget(byRow) {
		if !recRows[row] {
			return refuse("manifest-row-unknown", "unknown", "the manifest's target %s has row %d, which the collection record does not hold", byRow[row].ID(), row)
		}
	}
	preflight := map[string]int{}
	for _, r := range rows {
		t, in := byRow[r.Row]
		if !r.Accepted {
			if in {
				bd.find("manifest-includes-dropped", "included", "membership", t.ID(), "the manifest includes row %d, which the record disposes %s", r.Row, r.Disposition)
			}
			continue
		}
		preflight[r.Repo]++
		if !in {
			bd.find("manifest-lacks-row", "absent", "membership", r.ID(), "the manifest lacks accepted row %d", r.Row)
		}
	}
	for _, r := range bd.m.Repositories {
		s, ok := summary[r.Name]
		if !ok {
			bd.find("registration-summary", "absent", "membership", r.Name, "the registration's summary table has no row for the repository")
			s = SummaryRow{Composition: "-", Origin: "-"}
		}
		if preflight[r.Name] == 0 {
			bd.find("repo-no-preflight", "none", "membership", r.Name, "the manifest's repository has no preflight-passing target in the record")
		}
		agg := "none: class C, the target is already ./..."
		if r.AggregateException != "" {
			agg = "exception (§14.5)"
		}
		if r.Aggregate != nil {
			agg = r.Aggregate.Workdir + " " + strings.Join(r.Aggregate.Patterns, " ")
		}
		bd.b.Registration = append(bd.b.Registration, RepoMeta{Repository: r.Name, Section: r.RegistrationSection, Class: r.Class,
			Composition: s.Composition, Origin: s.Origin, Pin: r.Pin, Preflight: preflight[r.Name], Aggregate: agg})
	}
	for name := range summary {
		if bd.repo(name) == nil {
			bd.find("registration-summary", "unregistered", "membership", name, "the registration's summary names a repository the manifest does not hold")
		}
	}
	sort.Slice(bd.b.Registration, func(i, j int) bool { return bd.b.Registration[i].Repository < bd.b.Registration[j].Repository })
	return nil
}

// storeLayout is check 3: every subject under attempts/, aggregates/ and
// comparisons/ is a manifest target or repository, and every entry under a
// subject is a numbered record directory as the runner names it. A name the
// runner does not emit is reported and never read as the number it might
// mean.
func (bd *builder) storeLayout() {
	targets := map[string]bool{}
	for _, t := range bd.m.Targets {
		targets[t.ID()] = true
	}
	repos := map[string]bool{}
	for _, r := range bd.m.Repositories {
		repos[r.Name] = true
	}
	// Every member is a file the runner writes, where it writes it: a
	// session's files, a numbered record's files, Rook's disposable-copy
	// files under container/ of a record of a repository the manifest gives
	// a disposable copy, or a configuration's three files. Anything else is
	// reported; it is never read.
	copied := map[string]bool{}
	for _, t := range bd.m.Targets {
		if r := bd.repo(t.Repository); r != nil && len(r.DisposableCopy) > 0 {
			copied[t.ID()] = true
		}
	}
	for _, r := range bd.m.Repositories {
		if len(r.DisposableCopy) > 0 {
			copied[r.Name] = true
		}
	}
	for _, rel := range sortedSet(fileSet(bd.ev)) {
		parts := strings.Split(rel, "/")
		ok := false
		switch parts[0] {
		case "sessions":
			ok = len(parts) >= 3
		case "attempts", "aggregates":
			ok = len(parts) == 4 && recordFiles[parts[3]] ||
				len(parts) == 5 && parts[3] == "container" && containerFiles[parts[4]] && copied[parts[1]]
		case "comparisons":
			ok = len(parts) == 4 && comparisonFiles[parts[3]]
		case "configs":
			ok = len(parts) == 3 && configFiles[parts[2]]
		}
		if !ok {
			bd.find("store-layout", "unexpected", "membership", rel, "a member where the runner writes none")
		}
	}
	// A directory is where the runner makes one: the kinds, their
	// subjects, the numbered records, Rook's container/, and anything
	// within a session.
	for _, rel := range sortedSet(bd.ev.Dirs) {
		parts := strings.Split(rel, "/")
		ok := rel == ""
		switch parts[0] {
		case "sessions":
			ok = true
		case "attempts", "aggregates":
			ok = len(parts) <= 3 || len(parts) == 4 && parts[3] == "container" && copied[parts[1]]
		case "comparisons":
			ok = len(parts) <= 3
		case "configs":
			ok = len(parts) <= 2
		}
		if !ok {
			bd.find("store-layout", "unexpected-directory", "membership", rel, "a directory where the runner makes none")
		}
	}
	known := map[string]map[string]bool{"attempts": targets, "aggregates": repos, "comparisons": targets}
	for _, kind := range []string{"attempts", "aggregates", "comparisons"} {
		for _, s := range bd.ev.subjects(kind) {
			if !known[kind][s] {
				bd.find("store-subject", "unknown", "membership", kind+"/"+s, "the store holds %s for a subject not in the manifest", kind)
			}
			for _, bad := range bd.ev.badNumbers(kind, s) {
				detail := map[string]string{
					"malformed":     "not a numbered record directory",
					"aliased":       "another spelling of a record directory the store also holds",
					"non-canonical": "not the runner's spelling of a record number",
					"file":          "a file where a record directory is expected",
				}[bad[1]]
				bd.find("store-numbering", bad[1], "membership", kind+"/"+s+"/"+bad[0], "%s", detail)
			}
		}
	}
}

// The files the runner writes in each kind of record directory
// (internal/corpusownership/run.go and compare.go).
var (
	recordFiles     = map[string]bool{"attempt.json": true, "command.json": true, "exit": true, "stdout": true, "stderr": true}
	containerFiles  = map[string]bool{"depmag-exit": true, "generated-go.work.sum": true, "gosum-after.sha256": true, "gosum-before.sha256": true, "integrity-after.sha256": true, "integrity-before.sha256": true}
	comparisonFiles = map[string]bool{"comparison.json": true, "exit": true, "stdout": true, "stderr": true}
	configFiles     = map[string]bool{"config.json": true, "evidence.json": true, "record.json": true}
)

func fileSet(ev *Evidence) map[string]bool {
	out := map[string]bool{}
	for f := range ev.Digest {
		out[f] = true
	}
	return out
}

func (bd *builder) repo(name string) *Repository {
	for i := range bd.m.Repositories {
		if bd.m.Repositories[i].Name == name {
			return &bd.m.Repositories[i]
		}
	}
	return nil
}

// attemptIdentity is the condition by which an attempt's own metadata
// contradicts the directory it is archived in, kind/<subject>/<n>: its id,
// its kind and its subject.
func attemptIdentity(kind, id string, a *Attempt) (string, error) {
	if a.ID != id {
		return "id", fmt.Errorf("%s/%s/attempt.json names itself %s", kind, id, a.ID)
	}
	if want := map[string]string{"attempts": "target", "aggregates": "aggregate"}[kind]; a.Kind != want {
		return "kind", fmt.Errorf("%s/%s/attempt.json is of kind %q, not %q", kind, id, a.Kind, want)
	}
	if subject, _, _ := strings.Cut(id, "/"); a.Subject != subject {
		return "subject", fmt.Errorf("%s/%s/attempt.json names subject %s", kind, id, a.Subject)
	}
	return "", nil
}

var purposes = map[string]bool{"initial": true, "rerun": true, "configured": true}

// admissionStatuses are the runner's admission statuses
// (internal/corpusownership/admit.go).
var admissionStatuses = map[string]bool{"execution_failure": true, "evidence_failure": true, "identity_mismatch": true,
	"configuration_unverified": true, "unresolved_ownership": true, "eligible": true, "final_exclusion": true}

// attempts is check 4, attempt accounting: every attempt in the store,
// target and aggregate, admitted or not, is listed with its purpose read
// verbatim and its own evidence checked. An attempt whose record
// contradicts its directory is rejected: it is listed as unreadable, and
// nothing is computed from its subject (plan §5, F4).
func (bd *builder) attempts() error {
	subjects := []struct {
		kind, subject string
		repo          *Repository
	}{}
	for _, t := range bd.m.Targets {
		subjects = append(subjects, struct {
			kind, subject string
			repo          *Repository
		}{"attempts", t.ID(), bd.repo(t.Repository)})
	}
	for i := range bd.m.Repositories {
		subjects = append(subjects, struct {
			kind, subject string
			repo          *Repository
		}{"aggregates", bd.m.Repositories[i].Name, &bd.m.Repositories[i]})
	}
	for _, s := range subjects {
		ns := bd.ev.numbered(s.kind, s.subject)
		for i, id := range ns {
			row := AttemptRow{Kind: strings.TrimSuffix(s.kind, "s"), Subject: s.subject, Attempt: id, Identity: "ok", OwnershipComplete: "-",
				PreviousOK: "-", ToolOK: "-", CheckoutOK: "-", CopyOK: "-", ExitFileOK: "-"}
			if s.kind == "attempts" {
				row.Kind = "target"
			}
			b, ok := bd.ev.Files[s.kind+"/"+id+"/attempt.json"]
			if !ok {
				// The runner writes attempt.json last; a record directory
				// without it is an interrupted attempt and remains as
				// evidence. It is unreadable, and its subject has nothing
				// computed from it.
				row.Identity = "missing: no attempt.json"
				bd.find("attempt-identity", "missing", "membership", s.kind+"/"+id, "the record directory has no attempt.json: an interrupted attempt")
				bd.unreadable[s.subject] = append(bd.unreadable[s.subject], id)
				bd.b.Attempts = append(bd.b.Attempts, row)
				continue
			}
			at := &Attempt{}
			if err := strict(b, at); err != nil {
				return refuse("attempt-json", "parse", "%s/%s/attempt.json: %v", s.kind, id, err)
			}
			if cond, err := attemptIdentity(s.kind, id, at); err != nil {
				row.Identity = cond + ": " + err.Error()
				bd.find("attempt-identity", cond, "membership", s.kind+"/"+id, "%v", err)
				bd.unreadable[s.subject] = append(bd.unreadable[s.subject], id)
				bd.b.Attempts = append(bd.b.Attempts, row)
				continue
			}
			row.Readable = true
			bd.atts[s.kind+"/"+id] = at
			// The purpose cell is closed: one of the runner's three, or
			// "other", whose verbatim value the attempt-purpose finding
			// carries.
			purpose := at.Purpose
			if !purposes[purpose] {
				purpose = "other"
			}
			row.Session, row.Purpose, row.Config, row.Reason = at.Session, purpose, at.Config, textForOutput(at.Reason)
			row.Previous, row.Exit, row.Outcome, row.ConfigDigestCheck = at.Previous, at.Exit, at.Outcome, at.ConfigDigestCheck
			if row.Previous == nil {
				row.Previous = []string{}
			}
			// The purpose is one of the runner's three, and agrees with the
			// configuration and the store: configured iff a configuration
			// was mounted; rerun only after an earlier attempt.
			switch {
			case !purposes[at.Purpose]:
				bd.find("attempt-purpose", "unknown", "membership", s.kind+"/"+id, "purpose %q is not one of the runner's three", at.Purpose)
			case at.Purpose == "configured" && at.Config == "none":
				bd.find("attempt-purpose", "configured-unconfigured", "membership", s.kind+"/"+id, "purpose configured with no configuration mounted")
			case at.Purpose != "configured" && at.Config != "none":
				bd.find("attempt-purpose", "unconfigured-configured", "membership", s.kind+"/"+id, "purpose %s with configuration %s mounted", at.Purpose, at.Config)
			case at.Purpose == "rerun" && i == 0:
				bd.find("attempt-purpose", "rerun-first", "membership", s.kind+"/"+id, "purpose rerun on the subject's first attempt")
			case at.Purpose == "initial" && i > 0:
				bd.find("attempt-purpose", "initial-later", "membership", s.kind+"/"+id, "purpose initial on an attempt after the first")
			}
			row.PreviousOK = "yes"
			if !equalStrings(at.Previous, ns[:i]) {
				row.PreviousOK = "no"
				bd.find("attempt-previous", "mismatch", "membership", s.kind+"/"+id, "previous_attempts %v; the store's earlier records are %v", at.Previous, ns[:i])
			}
			if err := bd.checkAttemptEvidence(&row, s.kind, at, s.repo); err != nil {
				return err
			}
			if at.Outcome == "document" {
				d := bd.ev.Docs[s.kind+"/"+id+"/stdout"]
				switch {
				case d == nil && bd.ev.DocErr[s.kind+"/"+id+"/stdout"] != nil:
					// A document the runner archived that does not read as
					// one is a refusal: it cannot be read as what it must be.
					return refuse("attempt-doc", "parse", "%s/%s/stdout: %v", s.kind, id, bd.ev.DocErr[s.kind+"/"+id+"/stdout"])
				case d == nil:
					// No stdout at all is this attempt's finding: it records a
					// document it did not archive.
					bd.find("attempt-exit", "no-document", "authentication", s.kind+"/"+id, "the outcome is document and no stdout is archived")
				default:
					row.OwnershipComplete = strconv.FormatBool(d.OwnershipComplete)
					row.UnresolvedLocal, row.LocalModules = len(d.UnresolvedLocal), d.LocalModules()
				}
			}
			bd.b.Attempts = append(bd.b.Attempts, row)
		}
	}
	return nil
}

// checkAttemptEvidence checks what every attempt records about itself,
// whatever became of it: its manifest, its session and the depmag that ran,
// the checkout, Rook's copy and the exit file.
func (bd *builder) checkAttemptEvidence(row *AttemptRow, kind string, at *Attempt, r *Repository) error {
	subject := kind + "/" + at.ID
	if _, err := strconv.Atoi(strings.TrimSpace(string(bd.ev.Files[kind+"/"+at.ID+"/exit"]))); err != nil {
		return refuse("attempt-exit-file", "parse", "%s/%s/exit: %v", kind, at.ID, err)
	}
	if at.ManifestSHA256 != bd.b.ManifestSHA256 {
		bd.find("attempt-manifest", "digest", "membership", subject, "planned from manifest %s, not the committed one", at.ManifestSHA256)
	}
	if _, ok := bd.ev.Files["sessions/"+at.Session+"/session.json"]; !ok {
		bd.find("attempt-session", "unarchived", "membership", subject, "names session %s, which is not archived", at.Session)
	}
	row.ToolOK = "yes"
	toolPath, ok := bd.rel(at.Tool.Path)
	if !ok {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "outside-store", "membership", subject, "the depmag that ran is not in the store")
	}
	if ok && toolPath != "sessions/"+at.Session+"/tools/depmag" {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "session", "membership", subject, "the depmag that ran is %s, not its own session's tools/depmag", toolPath)
	}
	digest, archived := bd.ev.Digest[toolPath]
	if ok && !archived {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "absent", "membership", subject, "the depmag that ran, %s, is not archived", toolPath)
	}
	if ok && archived && digest != at.Tool.SHA256 {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "digest", "membership", subject, "the archived depmag's bytes do not hash to the attempt's recorded identity")
	}
	if cond, err := checkTool(at.Tool, "depmag", bd.opt.ToolsCommit); err != nil {
		row.ToolOK = "no"
		bd.find("attempt-tool-identity", cond, "membership", subject, "depmag: %v", err)
	}
	row.CheckoutOK = "yes"
	for _, c := range []struct {
		bad  bool
		cond string
	}{
		{!at.Before.OK, "before-ok"}, {!at.After.OK, "after-ok"},
		{at.Before.Head != r.Pin, "before-head"}, {at.After.Head != r.Pin, "after-head"},
		{at.Before.Status != "", "before-status"}, {at.After.Status != "", "after-status"},
	} {
		if c.bad {
			row.CheckoutOK = "no"
			bd.find("attempt-checkout", c.cond, "membership", subject, "the checkout was not clean at the pin: %s", c.cond)
		}
	}
	if len(r.DisposableCopy) > 0 {
		row.CopyOK = "yes"
		var dc struct {
			IntegrityFiles map[string]string `json:"integrity_files"`
		}
		_ = json.Unmarshal(r.DisposableCopy, &dc)
		switch {
		case at.Copy == nil:
			row.CopyOK = "no"
			bd.find("attempt-copy", "absent", "membership", subject, "records no disposable-copy integrity")
		case !at.Copy.OK:
			row.CopyOK = "no"
			bd.find("attempt-copy", "not-ok", "membership", subject, "the disposable copy is not verified")
		case jsonOf(at.Copy.Before) != jsonOf(dc.IntegrityFiles) || jsonOf(at.Copy.After) != jsonOf(dc.IntegrityFiles):
			// The runner's ok flag is not taken on trust: the hashes it
			// recorded before and after are the manifest's, file for file.
			row.CopyOK = "no"
			bd.find("attempt-copy", "hashes", "membership", subject, "the copy's recorded hashes before or after are not the manifest's integrity files")
		}
	}
	row.ExitFileOK = "yes"
	if strings.TrimSpace(string(bd.ev.Files[kind+"/"+at.ID+"/exit"])) != strconv.Itoa(at.Exit) {
		row.ExitFileOK = "no"
		bd.find("attempt-exit-file", "mismatch", "membership", subject, "the exit file disagrees with attempt.json")
	}
	return nil
}

// checkAttemptProduced checks what an attempt the report reads must have
// done: exited 0 with a document.
func (bd *builder) checkAttemptProduced(subject string, at *Attempt) {
	if at.Exit != 0 {
		bd.find("attempt-exit", "exit", "authentication", subject, "%s exited %d", at.ID, at.Exit)
	}
	if at.Outcome != "document" {
		bd.find("attempt-exit", "outcome", "authentication", subject, "%s's outcome is %s", at.ID, at.Outcome)
	}
}

// admission is check 5's first half: admission.json and admission.tsv
// against the manifest and the store, and from them each target's admission
// assessment (assessAdmission), its two facts kept apart: whether the runner
// admitted the target, and which attempt it admitted. The raw statuses are
// the archive's and are reported as findings; only the assessment is read
// further.
func (bd *builder) admission() error {
	dir := "sessions/" + bd.opt.AdmitSession
	b, err := bd.file(dir + "/admission.json")
	if err != nil {
		return err
	}
	var ads []Admission
	if err := strict(b, &ads); err != nil {
		return refuse("admission-json", "parse", "admission.json: %v", err)
	}
	// A target's entries. A target with more than one has no entry to read:
	// neither the first nor the last is taken, and nothing about it depends
	// on their order.
	entries := map[string][]Admission{}
	for _, a := range ads {
		entries[a.Target] = append(entries[a.Target], a)
	}
	// withdrawn marks a target whose attempt selection a condition below
	// found against; latestHolds is the positive evidence that the
	// latest-attempt relationship was checked and holds.
	withdrawn, latestHolds := map[string]bool{}, map[string]bool{}
	for _, id := range sortedKeysAdmissions(entries) {
		es := entries[id]
		for _, s := range distinctStatuses(es) {
			if !admissionStatuses[s] {
				bd.find("admission-status", "unknown", "admission", id, "admission.json status %q is not one of the runner's", s)
			}
		}
		if len(es) > 1 {
			bd.find("admission-dup", "duplicate", "admission", id, "admission.json has %d entries for the target, %s; none is read as its admission", len(es), entryList(es))
			withdrawn[id] = true
			continue
		}
		a := es[0]
		if a.Status == "eligible" && !strings.HasPrefix(a.Attempt, a.Target+"/") {
			bd.find("admission-attempt", "other-subject", "admission", a.Target, "admission read attempt %s, which is not the target's", a.Attempt)
			withdrawn[id] = true
		}
		bd.adm[id] = a
	}
	want := map[string]bool{}
	for _, t := range bd.m.Targets {
		want[t.ID()] = true
		if len(entries[t.ID()]) == 0 {
			bd.find("admission-missing", "absent", "admission", t.ID(), "admission.json has no entry for a manifest target")
		}
	}
	// admission.tsv is the same verdicts in another form, one row per
	// target. Its rows are read whole first, so that a repeated row is a
	// finding however its cells read and no later row restores what an
	// earlier one withdrew.
	tb, err := bd.file(dir + "/admission.tsv")
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSuffix(string(tb), "\n"), "\n")
	if lines[0] != "target\tattempt\tstatus\tconfigured\tgates" {
		return refuse("admission-tsv", "header", "admission.tsv has no expected header")
	}
	rows := map[string][][]string{}
	for i, l := range lines[1:] {
		c := strings.Split(l, "\t")
		if len(c) != 5 {
			return refuse("admission-tsv", "cells", "admission.tsv row %d has %d cells", i+2, len(c))
		}
		if len(entries[c[0]]) == 0 {
			bd.find("admission-tsv", "unknown", "admission", c[0], "admission.tsv names a target admission.json does not, giving %s (%s)", c[1], c[2])
			continue
		}
		rows[c[0]] = append(rows[c[0]], c)
	}
	// Records for a target the manifest does not list are stray: what each
	// claims is disclosed, from both files, and none is read as the
	// target's admission (the assessment below).
	for _, id := range sortedKeysAdmissions(entries) {
		if !want[id] {
			bd.find("admission-extra", "unknown", "admission", id, "admission records for a target not in the manifest, none read as its admission: admission.json gives %s; admission.tsv gives %s",
				entryList(entries[id]), rowList(rows[id]))
		}
	}
	for _, id := range sortedKeysRows(rows) {
		rs, es := rows[id], entries[id]
		if len(rs) > 1 {
			bd.find("admission-tsv", "repeated", "admission", id, "admission.tsv lists the target %d times", len(rs))
			withdrawn[id] = true
		}
		jsonStatuses := distinctStatuses(es)
		// Each distinct finding once: repeated rows giving one status give
		// one status finding, as one status the runner does not write gives
		// one admission-status finding. Each check keeps its own record of
		// what it reported, for this target alone, so that neither a value
		// nor another target's finding suppresses another's.
		unknownReported, statusReported := map[string]bool{}, map[string]bool{}
		for _, c := range rs {
			// A status the runner does not write is one finding per value,
			// however many rows repeat it, and none where admission.json's
			// finding already names it.
			if !admissionStatuses[c[2]] && !containsString(jsonStatuses, c[2]) && !unknownReported[c[2]] {
				unknownReported[c[2]] = true
				bd.find("admission-status", "unknown", "admission", id, "admission.tsv status %q is not one of the runner's", c[2])
			}
			if len(es) > 1 {
				// No one entry to compare the row's attempt and cells with;
				// its status is held to every entry's.
				if (len(jsonStatuses) != 1 || c[2] != jsonStatuses[0]) && !statusReported[c[2]] {
					statusReported[c[2]] = true
					bd.find("admission-tsv", "status", "admission", id, "admission.tsv status %s, admission.json's entries %s", c[2], strings.Join(jsonStatuses, ", "))
				}
				continue
			}
			a := es[0]
			if c[1] != a.Attempt {
				bd.find("admission-tsv", "attempt", "admission", id, "admission.tsv attempt %s, admission.json %s", c[1], a.Attempt)
				withdrawn[id] = true
			}
			if c[2] != a.Status && !statusReported[c[2]] {
				statusReported[c[2]] = true
				bd.find("admission-tsv", "status", "admission", id, "admission.tsv status %s, admission.json %s", c[2], a.Status)
			}
			// The row's configured and gates cells restate the observation
			// and its findings, not whether or which attempt was admitted.
			cfg := "-"
			if a.Observation != nil {
				cfg = strconv.FormatBool(a.Observation.Configured)
			}
			if c[3] != cfg {
				bd.find("admission-tsv", "configured", "admission", id, "admission.tsv configured %s, admission.json %s", c[3], cfg)
			}
			var gates []string
			for _, f := range a.Findings {
				gates = append(gates, f.Gate)
			}
			if c[4] != strings.Join(gates, ",") {
				bd.find("admission-tsv", "gates", "admission", id, "admission.tsv gates %q, admission.json's findings %q", c[4], strings.Join(gates, ","))
			}
		}
	}
	// Every row names an admission.json entry (above), so coverage is the
	// entries no row names, by name.
	var uncovered []string
	for _, id := range sortedKeysAdmissions(entries) {
		if len(rows[id]) == 0 {
			uncovered = append(uncovered, id)
			withdrawn[id] = true
		}
	}
	if len(uncovered) > 0 {
		bd.find("admission-tsv", "coverage", "admission", bd.opt.AdmitSession, "admission.tsv has no row for %s, which admission.json lists", strings.Join(uncovered, ", "))
	}
	for _, t := range bd.m.Targets {
		if len(bd.unreadable[t.ID()]) > 0 {
			continue
		}
		ns := bd.ev.numbered("attempts", t.ID())
		a, ok := bd.adm[t.ID()]
		if len(ns) == 0 {
			bd.find("attempts-none", "none", "membership", t.ID(), "no attempt is archived")
			continue
		}
		if !ok {
			continue
		}
		holds := true
		if a.Attempt != ns[len(ns)-1] {
			bd.find("admission-latest", "latest", "admission", t.ID(), "admission read attempt %s; the store's latest is %s", a.Attempt, ns[len(ns)-1])
			holds = false
		}
		if !equalStrings(a.Earlier, ns[:len(ns)-1]) {
			bd.find("admission-latest", "earlier", "admission", t.ID(), "admission lists earlier attempts %v; the store holds %v", a.Earlier, ns[:len(ns)-1])
			holds = false
		}
		latestHolds[t.ID()] = holds
	}
	// The assessment of every target the records or the manifest name, and
	// of every accepted collection row. An accepted row the manifest lacks
	// has an undetermined admission whatever admission records name it, a
	// reporting direction relayed through the owner's session brief of
	// 2026-10-22, not a specification amendment (CORPUS-RESULTS.md,
	// Membership and admission). The implementation's reason: the admission
	// session runs over the manifest's targets, so such records are stray,
	// reported (admission-extra, admission-tsv) and kept, and establish
	// neither admission nor rejection.
	ids := map[string]bool{}
	for id := range entries {
		ids[id] = true
	}
	for id := range want {
		ids[id] = true
	}
	lacked := map[string]bool{}
	for _, r := range bd.rows {
		if r.Accepted && !want[r.ID()] {
			lacked[r.ID()], ids[r.ID()] = true, true
		}
	}
	for id := range ids {
		as := assessAdmission(entries[id], rows[id])
		if lacked[id] {
			as = admissionAssessment{state: "undetermined", why: "the manifest lacks it"}
		}
		as.entries = len(entries[id])
		// The selection, on positive evidence only: an admitted target, one
		// entry and one row, no condition above withdrawing it, the latest
		// relationship checked and holding (which an unreadable attempt or
		// an empty store leaves unchecked), and the attempt archived. A
		// target without one has no admitted attempt anything reads.
		if as.state == "admitted" && len(entries[id]) == 1 && len(rows[id]) == 1 && !withdrawn[id] && latestHolds[id] {
			if a := entries[id][0]; bd.atts["attempts/"+a.Attempt] == nil {
				bd.find("admission-attempt", "absent", "admission", id, "admission names attempt %s, which the store does not hold", a.Attempt)
			} else {
				as.attempt = a.Attempt
			}
		}
		bd.assess[id] = as
	}
	return nil
}

// admissionAssessment is one target's admission as check 5 establishes it,
// two facts kept apart.
//
// state is whether the runner admitted the target: "admitted" where every
// admission.json entry and admission.tsv row gives eligible; "not_admitted"
// where each gives a status the runner writes and none is eligible;
// "undetermined" where there is no admission.json entry, a record gives a
// status the runner does not write, or the records disagree on whether the
// target is eligible. No record is preferred to another: neither file, nor
// the first or the last entry.
//
// attempt is the admitted attempt where the selection is validated
// (admission); "" otherwise, so that an admitted target can be without one.
type admissionAssessment struct {
	state   string
	entries int // its admission.json entries
	// status is the one status every record gives, where they agree on one
	// the runner writes; "" otherwise.
	status string
	// why is the reason in the closed accounting vocabulary for a target
	// not_admitted under differing statuses, or undetermined.
	why     string
	attempt string
}

// assessAdmission is a target's admission state from its admission.json
// entries and admission.tsv rows.
func assessAdmission(es []Admission, rs [][]string) admissionAssessment {
	if len(es) == 0 {
		return admissionAssessment{state: "undetermined", why: "admission.json has no entry for it"}
	}
	seen := map[string]bool{}
	for _, e := range es {
		seen[e.Status] = true
	}
	for _, r := range rs {
		seen[r[2]] = true
	}
	statuses := sortedSet(seen)
	for _, s := range statuses {
		if !admissionStatuses[s] {
			return admissionAssessment{state: "undetermined", why: "a status the runner does not write"}
		}
	}
	switch {
	case seen["eligible"] && len(statuses) > 1:
		return admissionAssessment{state: "undetermined", why: "its records disagree on whether it is eligible"}
	case seen["eligible"]:
		return admissionAssessment{state: "admitted", status: "eligible"}
	case len(statuses) == 1:
		return admissionAssessment{state: "not_admitted", status: statuses[0]}
	}
	return admissionAssessment{state: "not_admitted", why: "its records give different statuses, none eligible"}
}

// distinctStatuses is the sorted distinct statuses of a target's entries.
func distinctStatuses(es []Admission) []string {
	seen := map[string]bool{}
	for _, e := range es {
		seen[e.Status] = true
	}
	return sortedSet(seen)
}

// rowList is a target's admission.tsv rows, each its attempt and status,
// sorted, or "no row".
func rowList(rs [][]string) string {
	var listed []string
	for _, c := range rs {
		listed = append(listed, fmt.Sprintf("%s (%s)", c[1], c[2]))
	}
	if len(listed) == 0 {
		return "no row"
	}
	sort.Strings(listed)
	return strings.Join(listed, ", ")
}

// entryList lists a target's admission.json entries sorted, so that their
// order in the file changes nothing.
func entryList(es []Admission) string {
	var listed []string
	for _, e := range es {
		listed = append(listed, fmt.Sprintf("%s (%s)", e.Attempt, e.Status))
	}
	sort.Strings(listed)
	return strings.Join(listed, ", ")
}

func sortedKeysRows(m map[string][][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysAdmissions(m map[string][]Admission) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// registeredContext is a manifest repository's context, every registered key.
func registeredContext(r Repository) (map[string]json.RawMessage, error) {
	var ctx map[string]json.RawMessage
	if err := json.Unmarshal(r.Context, &ctx); err != nil {
		return nil, refuse("fatal", "registered-context-json", "context: %v", err)
	}
	for _, k := range registeredContextKeys {
		if _, ok := ctx[k]; !ok {
			return nil, refuse("fatal", "registered-context", "context has no %s", k)
		}
	}
	if len(ctx) != len(registeredContextKeys) {
		return nil, refuse("fatal", "registered-context-extra", "context has %d keys, the registration %d", len(ctx), len(registeredContextKeys))
	}
	return ctx, nil
}

// registeredContextKeys are the effective-context keys the registration
// fixes; a document carries these and the two directives, declared_go and
// declared_toolchain, which are properties of a file and are not registered.
var registeredContextKeys = []string{"goos", "goarch", "cgo", "tags", "module_mode", "modfile", "overlay", "workspace", "tests", "toolchain"}

// documentContextKeys is schema version 1's effective_context.
var documentContextKeys = append(append([]string(nil), registeredContextKeys...), "declared_go", "declared_toolchain")

// contextIssue is one failed condition of an effective_context comparison.
type contextIssue struct{ Cond, Detail string }

// contextMismatch compares a document's effective_context with a registered
// one: no key beyond schema version 1's, every one of its keys present, and
// each registered value equal.
func contextMismatch(want, got map[string]json.RawMessage) []contextIssue {
	var out []contextIssue
	known := map[string]bool{}
	for _, k := range documentContextKeys {
		known[k] = true
	}
	for _, k := range sortedKeysOf(got) {
		if !known[k] {
			out = append(out, contextIssue{"extra-key", "effective_context carries " + k + ", which schema version 1 does not"})
		}
	}
	for _, k := range documentContextKeys {
		if _, ok := got[k]; !ok {
			out = append(out, contextIssue{"missing-key", "effective_context has no " + k})
		}
	}
	for _, k := range registeredContextKeys {
		if g, ok := got[k]; ok && !jsonEqual(want[k], g) {
			out = append(out, contextIssue{"value-" + k, fmt.Sprintf("effective_context.%s is %s, registered %s", k, g, want[k])})
		}
	}
	return out
}

func sortedKeysOf(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	ca, _ := json.Marshal(x)
	cb, _ := json.Marshal(y)
	return bytes.Equal(ca, cb)
}

// analysisRoot is the accepted runner's analysisRoot
// (internal/corpusownership/manifest.go), restated because that package is
// package main of another command: the registered workspace root where a
// workspace is in effect, and otherwise the main module's root, the
// directory of the target's one registered go.mod, which is not necessarily
// the working directory.
func analysisRoot(gomod []string, workspace bool) (string, string, error) {
	if workspace {
		return ".", "", nil
	}
	if len(gomod) != 1 {
		return "", "render-main-module", fmt.Errorf("without a workspace a target has one main module")
	}
	return path.Dir(gomod[0]), "", nil
}

// renderTarget is §9.4's `target` for ./-relative patterns typed in workdir:
// each re-based to the analysis root, cleaned, sorted, deduplicated, as the
// runner's renderTarget does it. It names the condition that refused a
// pattern.
func renderTarget(workdir, root string, patterns []string) ([]string, string, error) {
	seen := map[string]bool{}
	var out []string
	for _, p := range patterns {
		if p != "." && !strings.HasPrefix(p, "./") {
			return nil, "render-not-relative", fmt.Errorf("pattern %q is not a ./-relative filesystem pattern", p)
		}
		full := path.Clean(path.Join(workdir, p))
		var rel string
		switch {
		case root == ".":
			rel = full
		case full == root:
			rel = "."
		case strings.HasPrefix(full, root+"/"):
			rel = strings.TrimPrefix(full, root+"/")
		default:
			return nil, "render-outside-root", fmt.Errorf("pattern %q in %q lies outside the analysis root %q", p, workdir, root)
		}
		if strings.HasPrefix(rel, "../") || rel == ".." {
			return nil, "render-climbs", fmt.Errorf("pattern %q climbs out of the repository", p)
		}
		r := "."
		if rel != "." {
			r = "./" + rel
		}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out, "", nil
}

func hasWorkspace(ctx map[string]json.RawMessage) bool {
	var ws []string
	_ = json.Unmarshal(ctx["workspace"], &ws)
	return len(ws) > 0
}

// expectedTarget is the `target` a document of t must carry, or the
// condition that refused to render it.
func expectedTarget(t Target, ctx map[string]json.RawMessage) ([]string, string, error) {
	root, cond, err := analysisRoot(t.GoMod, hasWorkspace(ctx))
	if err != nil {
		return nil, cond, err
	}
	return renderTarget(t.Workdir, root, []string{t.Pattern})
}

// configBytes checks a configured run's archived bytes against what the run
// mounted and the document reports, one condition at a time.
func (bd *builder) configBytes(id string, at *Attempt, d *Doc, cu *ConfigUseRow) {
	b, ok := bd.ev.Files["configs/"+at.Config+"/config.json"]
	cu.BytesVerified = "yes"
	if !ok {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "absent", "configuration", id, "configuration %s is not archived", at.Config)
		return
	}
	if sha256Hex(b) != at.Config {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "digest", "configuration", id, "configs/%s/config.json hashes to %s", at.Config, sha256Hex(b))
	}
	if d.Config.Digest != at.Config {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "document-digest", "configuration", id, "the document reports digest %s; the run mounted %s", d.Config.Digest, at.Config)
	}
	rules, err := configRules(b)
	if err != nil {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "parse", "configuration", id, "configs/%s/config.json: %v", at.Config, err)
		return
	}
	if jsonOf(rules) != jsonOf(d.Config.DeclaredRules) {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "rules", "configuration", id, "the bytes declare %v; the document %v", rules, d.Config.DeclaredRules)
	}
}

// identity is check 6, §14.4's admissibility condition, checked here rather
// than taken from the runner's admission: "An observation is admissible only
// where its `target`, its `effective_context` and its `first_party_modules`
// each equal what the registration fixed".
func (bd *builder) identity(t Target, r *Repository, d *Doc) {
	ctx, _ := registeredContext(*r)
	want, cond, err := expectedTarget(t, ctx)
	if err != nil {
		bd.find("identity-target", cond, "identity", t.ID(), "the registered target does not render: %v", err)
	}
	if err == nil && !equalStrings(d.Target, want) {
		bd.find("identity-target", "mismatch", "identity", t.ID(), "target %q, registered %q", d.Target, want)
	}
	for _, issue := range contextMismatch(ctx, d.Context) {
		bd.find("identity-context", issue.Cond, "identity", t.ID(), "%s", issue.Detail)
	}
	if !equalStrings(d.FirstPartyModules, t.FirstPartyModules) {
		bd.find("identity-first-party", "mismatch", "identity", t.ID(), "first_party_modules %q, registered %q", d.FirstPartyModules, t.FirstPartyModules)
	}
}

func compactJSON(b []byte) []byte {
	var buf bytes.Buffer
	if json.Compact(&buf, b) != nil {
		return b
	}
	return buf.Bytes()
}

func jsonRaw(b []byte) json.RawMessage { return json.RawMessage(b) }

func contextOf(d *Doc) json.RawMessage {
	b, _ := json.Marshal(d.Context)
	return b
}

func nonNil(rs []Rule) []Rule {
	if rs == nil {
		return []Rule{}
	}
	return rs
}

func nonNilMods(ms []DocModule) []DocModule {
	if ms == nil {
		return []DocModule{}
	}
	return ms
}

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	if raw, ok := v.(json.RawMessage); ok {
		var x any
		if json.Unmarshal(raw, &x) == nil {
			b, _ = json.Marshal(x)
		}
	}
	return string(b)
}

// escapes matches each escape of a JSON text in turn: a surrogate pair whole,
// half of one, which alone is six bytes long, and of any other the first two.
var escapes = regexp.MustCompile(`\\(?:u[dD][89abAB][0-9a-fA-F]{2}\\u[dD][c-fC-F][0-9a-fA-F]{2}|u[dD][89a-fA-F][0-9a-fA-F]{2}|.)`)

// hasNull reports whether a decoded JSON value is or holds a null.
func hasNull(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case map[string]any:
		for _, x := range v {
			if hasNull(x) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, hasNull)
	}
	return false
}

// configRules is the declared rules of configuration bytes, in §8's
// canonical order: every first_party rule, then every external rule, each in
// array order. What depmag refuses for its shape (§4.6) is refused: by strict,
// an unknown, repeated or respelled key and anything after the value; here,
// what strict lets by in a runner record. A pattern's own form is not checked:
// the document's declared rules, which depmag did check, must equal these.
func configRules(b []byte) ([]Rule, error) {
	if !utf8.Valid(b) {
		return nil, refuse("configuration", "encoding", "not UTF-8")
	}
	for _, e := range escapes.FindAll(b, -1) {
		if len(e) == len(`\ud800`) {
			return nil, refuse("configuration", "encoding", "the escape %s is half of a character", e)
		}
	}
	var c struct {
		Ownership struct {
			FirstParty []string `json:"first_party"`
			External   []string `json:"external"`
		} `json:"ownership"`
	}
	if err := strict(b, &c); err != nil {
		return nil, err
	}
	var raw any
	if err := json.Unmarshal(b, &raw); err != nil || hasNull(raw) {
		return nil, refuse("configuration", "null", "a null stands where a value is expected")
	}
	out := []Rule{}
	for _, p := range c.Ownership.FirstParty {
		out = append(out, Rule{"first_party", p})
	}
	for _, p := range c.Ownership.External {
		out = append(out, Rule{"external", p})
	}
	return out, nil
}

// canonicalJSON is the bytes' JSON value re-encoded with sorted keys and no
// insignificant whitespace, so two files that differ only in formatting
// encode alike.
func canonicalJSON(b []byte) (string, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return "", err
	}
	out, err := json.Marshal(v)
	return string(out), err
}

// configs reads every archived configuration: its bytes, record and
// evidence file. A configuration present under configs/ is evidence of
// nothing until an attempt names it; the used_by column says which do.
func (bd *builder) configs() error {
	// A configuration is used by the admitted targets whose admitted attempt
	// mounted it; one present under configs/ is evidence of nothing until an
	// attempt names it.
	used := map[string][]string{}
	for _, id := range bd.candOrder {
		if c := bd.cand[id]; c.at != nil && c.at.Config != "none" {
			used[c.at.Config] = append(used[c.at.Config], id)
		}
	}
	sessions := map[string]SessionRow{}
	for _, s := range bd.b.Sessions {
		sessions[s.Name] = s
	}
	for _, d := range bd.ev.subjects("configs") {
		dir := "configs/" + d
		b, ok := bd.ev.Files[dir+"/config.json"]
		row := ConfigRow{Digest: d, BytesOK: ok && sha256Hex(b) == d, Bytes: len(b), UsedBy: used[d]}
		var rec ConfigRecord
		var evd ConfigEvidence
		rb, err := bd.file(dir + "/record.json")
		if err != nil {
			return err
		}
		if err := strict(rb, &rec); err != nil {
			return refuse("config-record-json", "parse", "%s/record.json: %v", dir, err)
		}
		eb, err := bd.file(dir + "/evidence.json")
		if err != nil {
			return err
		}
		if err := strict(eb, &evd); err != nil {
			return refuse("config-evidence-json", "parse", "%s/evidence.json: %v", dir, err)
		}
		rules, err := configRules(b)
		if err != nil {
			bd.find("config-parse", "parse", "configuration", d, "config.json: %v", err)
		}
		row.Repository, row.Origin, row.Session, row.DeclaredRules, row.Parses = rec.Repository, rec.Origin, rec.Session, rules, err == nil
		row.Canonical, _ = canonicalJSON(b)
		row.Draft = "-"
		for _, s := range bd.b.Sessions {
			if s.Stage == "review" && bd.ev.Digest["sessions/"+s.Name+"/drafts/"+rec.Repository+".config.json"] == d {
				row.Draft = s.Name
			}
		}
		row.AuthorityText, row.TriggeredBy = textForOutput(evd.Authority), evd.TriggeredBy
		bd.configSession[d] = rec.Session
		if !ok {
			bd.find("config-record", "bytes-absent", "configuration", d, "configs/%s has no config.json", d)
		}
		if ok && sha256Hex(b) != d {
			bd.find("config-record", "bytes-digest", "configuration", d, "configs/%s/config.json hashes to %s", d, sha256Hex(b))
		}
		if rec.SHA256 != d {
			bd.find("config-record", "record-digest", "configuration", d, "record.json names digest %s", rec.SHA256)
		}
		if err == nil && jsonOf(nonNil(rec.DeclaredRules)) != jsonOf(rules) {
			bd.find("config-record", "record-rules", "configuration", d, "record.json declares %v; the bytes %v", rec.DeclaredRules, rules)
		}
		if evd.Repository != rec.Repository {
			bd.find("config-record", "evidence-repository", "configuration", d, "evidence.json names %s; record.json %s", evd.Repository, rec.Repository)
		}
		if evd.Origin != rec.Origin {
			bd.find("config-record", "evidence-origin", "configuration", d, "evidence.json origin %s; record.json %s", evd.Origin, rec.Origin)
		}
		// The evidence supports exactly the declared rules, rule identity by
		// rule identity, each once.
		if err == nil {
			var supported []Rule
			for _, a := range evd.Assertions {
				supported = append(supported, Rule{Class: a.Class, Pattern: a.Pattern})
			}
			if missing, extra := multisetDiff(rules, supported); len(missing)+len(extra) > 0 {
				bd.find("config-record", "evidence-assertions", "configuration", d, "evidence.json does not support the declared rules %v and supports undeclared %v", missing, extra)
			}
		}
		if bd.repo(rec.Repository) == nil {
			bd.find("config-record", "repository", "configuration", d, "record.json names repository %q, not in the manifest", rec.Repository)
		}
		s, ok := sessions[rec.Session]
		if !ok {
			bd.find("config-session", "absent", "configuration", d, "archived by session %s, which the store does not hold", rec.Session)
		}
		if ok && s.Stage != "configure" {
			bd.find("config-session", "stage", "configuration", d, "archived by %s, a %s session", rec.Session, s.Stage)
		}
		if ok && s.Stage == "configure" && s.Result != d {
			bd.find("config-session", "result", "configuration", d, "session %s reports digest %s", rec.Session, s.Result)
		}
		for _, id := range evd.TriggeredBy {
			// A repository's name is an aggregate subject; a target's is
			// <repository>-<row>.
			kind := "attempts"
			if bd.repo(strings.SplitN(id, "/", 2)[0]) != nil {
				kind = "aggregates"
			}
			if _, ok := bd.ev.Files[kind+"/"+id+"/attempt.json"]; !ok {
				bd.find("config-trigger", "absent", "configuration", d, "triggering attempt %s is not archived under %s", id, kind)
			}
		}
		bd.b.Configs = append(bd.b.Configs, row)
	}
	return nil
}

// latestAggregate is the latest aggregate attempt of a repository under a
// configuration, as the runner pairs them, and the others under any. A
// repository with an attempt that contradicts its directory has no pairing
// at all: nothing falls back to an earlier attempt (plan §5, F4).
func (bd *builder) latestAggregate(repo, config string) (*Attempt, []string, string) {
	if bad := bd.unreadable[repo]; len(bad) > 0 {
		return nil, nil, "unreadable attempt " + strings.Join(bad, ",") + " (see findings)"
	}
	var latest *Attempt
	var all []string
	for _, id := range bd.ev.numbered("aggregates", repo) {
		all = append(all, id)
		a := bd.atts["aggregates/"+id]
		if a != nil && a.Config == config {
			latest = a
		}
	}
	var earlier []string
	for _, id := range all {
		if latest != nil && id < latest.ID {
			earlier = append(earlier, id)
		}
	}
	return latest, earlier, ""
}

// aggregateModules is the aggregate's expected first-party set: the union
// of the expected modules of the repository's registered targets, as the
// runner's aggregateModules has it.
func (bd *builder) aggregateModules(repo string) []string {
	set := map[string]bool{}
	for _, t := range bd.m.Targets {
		if t.Repository == repo {
			for _, mod := range t.FirstPartyModules {
				set[mod] = true
			}
		}
	}
	return sortedSet(set)
}

// aggregateRoot is the directory an aggregate's patterns are rendered from,
// as the runner's expectedAggregateTarget renders them: the workspace root
// when a workspace is in effect, else the registered command's working
// directory. Check 10 holds that directory to the main module root of
// each of the repository's targets, so that the rule coincides with
// analysisRoot where it applies.
func aggregateRoot(workdir string, workspace bool) string {
	if workspace {
		return "."
	}
	return workdir
}

// ratioStatus is §14.5's ratio with its N/A cases taken in the plan's
// precedence (CORPUS-REPORT-PLAN.md §4.3): an incomplete aggregate first,
// then a zero aggregate, whose ratios are all N/A, then a zero target.
// §14.5 states the last two in the other order; the precedence decides
// only which reason is printed.
func ratioStatus(target int, a AggregateRow) string {
	if a.OwnershipComplete != "true" {
		return "N/A: aggregate ownership incomplete; excluded from the ratio denominator"
	}
	if a.ExternalPackages == 0 {
		return "N/A: aggregate has zero external package surface"
	}
	if target == 0 {
		return "N/A: target has zero external package surface"
	}
	return "defined"
}

// ratioString is the runner's spelling of the same ratio, for comparison.
func ratioString(target int, a AggregateRow) string {
	if s := ratioStatus(target, a); s != "defined" {
		return s
	}
	return fmt.Sprintf("%d/%d", a.ExternalPackages, target)
}

// expectedOutput is the record set ADR-0005 fixes for the checker's standard
// output, computed from two documents: header lines, the pairs on each side
// only, sorted by root then package in byte order, and the verdict. The
// verdict's conditions are §14.6's: unscored where either document's
// ownership is incomplete or the aggregate has a root with non-empty
// S_X^local; otherwise changed where a pair is on one side only.
func expectedOutput(t, a *Doc) (string, int, int, string) {
	tj, _ := json.Marshal(t.Target)
	aj, _ := json.Marshal(a.Target)
	var b strings.Builder
	fmt.Fprintf(&b, "target\t%s\n", tj)
	fmt.Fprintf(&b, "aggregate\t%s\n", aj)
	fmt.Fprintf(&b, "ownership_complete\ttarget=%t\taggregate=%t\n", t.OwnershipComplete, a.OwnershipComplete)
	fmt.Fprintf(&b, "toolchain\ttarget=%s\taggregate=%s\n", t.toolchain(), a.toolchain())
	fmt.Fprintf(&b, "retaining_via_local\ttarget=%d\taggregate=%d\n", len(t.RetainingViaLocal()), len(a.RetainingViaLocal()))
	tp, ap := t.Pairs(), a.Pairs()
	fmt.Fprintf(&b, "pairs\ttarget=%d\taggregate=%d\n", len(tp), len(ap))
	only := func(x, y map[string]bool) []string {
		var out []string
		for p := range x {
			if !y[p] {
				out = append(out, p)
			}
		}
		sort.Strings(out)
		return out
	}
	ot, oa := only(tp, ap), only(ap, tp)
	for _, p := range ot {
		fmt.Fprintf(&b, "only_in_target\t%s\n", p)
	}
	for _, p := range oa {
		fmt.Fprintf(&b, "only_in_aggregate\t%s\n", p)
	}
	verdict := "unchanged"
	if len(ot) > 0 || len(oa) > 0 {
		verdict = "changed"
	}
	if !t.OwnershipComplete || !a.OwnershipComplete || len(a.RetainingViaLocal()) > 0 {
		verdict = "unscored"
	}
	fmt.Fprintf(&b, "verdict\t%s\n", verdict)
	return b.String(), len(ot), len(oa), verdict
}

func sortedKeysTarget(m map[int]Target) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}
