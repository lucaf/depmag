package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Admission statuses. They are distinct on purpose: a failed run, a document
// of another target or context, unverifiable configuration, ownership still
// under review, an eligible observation, and the owner's final exclusion.
const (
	statusExecution  = "execution_failure"
	statusEvidence   = "evidence_failure"
	statusIdentity   = "identity_mismatch"
	statusConfig     = "configuration_unverified"
	statusUnresolved = "unresolved_ownership"
	statusEligible   = "eligible"
	statusExcluded   = "final_exclusion"
)

// Finding is one failed gate.
type Finding struct {
	Gate string `json:"gate"`
	Why  string `json:"why"`
}

// Admission is the verdict on one target's latest attempt.
type Admission struct {
	Target   string    `json:"target"`
	Attempt  string    `json:"attempt"`
	Earlier  []string  `json:"earlier_attempts"`
	Status   string    `json:"status"`
	Findings []Finding `json:"findings"`
	// Exclusion is the owner's recorded final exclusion, if any.
	Exclusion   *Exclusion   `json:"exclusion,omitempty"`
	Observation *Observation `json:"observation,omitempty"`
}

// Observation is §14.4's dataset unit for a target with a document, with the
// configuration identity and both rule lists kept apart.
type Observation struct {
	Repository     string `json:"repository"`
	RepositoryKind string `json:"repository_kind"`
	// RegistrationSection is where the class, selection basis and target
	// selection rationale are recorded.
	RegistrationSection string          `json:"registration_section"`
	Target              []string        `json:"target"`
	OwnershipAssertions []string        `json:"ownership_assertions"`
	OwnershipComplete   bool            `json:"ownership_complete"`
	EffectiveContext    json.RawMessage `json:"effective_context"`
	ExternalPackages    int             `json:"external_packages"`
	ExternalModules     int             `json:"external_modules"`
	DirectRoots         int             `json:"direct_roots"`
	// Configured separates configured from unconfigured results, which are
	// never pooled. A configuration declaring no rules is configured.
	Configured    bool        `json:"configured"`
	Configuration *ConfigID   `json:"configuration"`
	DeclaredRules []Rule      `json:"declared_rules"`
	AppliedRules  []Rule      `json:"applied_rules"`
	AssertedBy    []DocModule `json:"modules_decided_by_assertion"`
	// RetainingViaLocal is the direct roots with non-empty S_X^local. It does
	// not bar admission (§14.4); it restricts §14.1, §3.4 and §14.6.
	RetainingViaLocal []string `json:"roots_retaining_via_local"`
	IdentityChecked   bool     `json:"section_3_4_identity_checked"`
}

// ConfigID is the configuration identity a document reports, with what the
// runner verified it against.
type ConfigID struct {
	Sources      []ConfigSource `json:"sources"`
	Path         string         `json:"path,omitempty"`
	Digest       string         `json:"digest"`
	VerifiedFrom string         `json:"verified_from"`
}

// Exclusion is an owner's final exclusion of a target, made by the owner and
// recorded with the attempt it rests on.
type Exclusion struct {
	Target  string `json:"target"`
	Attempt string `json:"attempt"`
	Reason  string `json:"reason"`
	Owner   string `json:"decided_by"`
	Date    string `json:"date"`
}

// admitTarget applies every automated admission gate to a target's latest
// attempt. The gates are listed, with their authority, in
// docs/implementation/CORPUS-OWNERSHIP.md.
func (s *Session) admitTarget(t Target) Admission {
	ad := Admission{Target: t.ID(), Findings: []Finding{}, Earlier: []string{}}
	attempts := s.Store.loadAttempts("target", t.ID())
	if len(attempts) == 0 {
		ad.Status = statusExecution
		ad.Findings = append(ad.Findings, Finding{"G1", "no attempt"})
		return ad
	}
	at := attempts[len(attempts)-1]
	ad.Attempt, ad.Earlier = at.ID, ids(attempts[:len(attempts)-1])
	repo := s.M.repo(t.Repository)
	fail := func(status, gate, why string) Admission {
		ad.Status = status
		ad.Findings = append(ad.Findings, Finding{gate, why})
		return ad
	}

	// gate:G1 the attempt is complete evidence, planned from this manifest.
	if strings.HasPrefix(at.Outcome, "interrupted") || at.ManifestSHA256 != s.ManifestSHA256 {
		return fail(statusEvidence, "G1", "the attempt is interrupted or was planned from another manifest")
	}
	// gate:G2 the depmag that ran is the verified build.
	if at.Tool.SHA256 == "" || checkTool(at.Tool, "github.com/lucaf/depmag/cmd/depmag", s.M.Platform, s.Opt.ToolsCommit) != nil {
		return fail(statusEvidence, "G2", "the attempt's depmag is not the verified build of -tools-commit")
	}
	// gate:G3 the checkout was at its pin and clean before and after.
	if !at.Before.OK || !at.After.OK || at.Before.Head != repo.Pin || at.After.Head != repo.Pin {
		return fail(statusEvidence, "G3", "the checkout was not clean at its registered pin before and after")
	}
	// gate:G4 a disposable copy analysed the recorded files, unchanged.
	if repo.DisposableCopy != nil && (at.Copy == nil || !at.Copy.OK) {
		return fail(statusEvidence, "G4", "the disposable copy's integrity is not established")
	}
	doc, raw, err := s.Store.attemptDocument(at)
	// gate:G5 depmag exited 0 and wrote one well-formed surface document.
	if at.Exit != 0 || err != nil {
		return fail(statusExecution, "G5", fmt.Sprintf("exit %d, %s: %v", at.Exit, at.Outcome, err))
	}
	ad.Observation = s.observation(t, repo, at, doc, raw, nil)

	// gate:G6 target, effective_context and first_party_modules equal the
	// registration's.
	if why := identityMismatch(t, repo, doc); why != "" {
		return fail(statusIdentity, "G6", why)
	}
	var archived []byte
	// gate:G8 configuration bytes are reproducible: archived in configs/ and
	// still hashing to their name, or discovered in the pinned checkout and
	// archived beside the attempt with the digest recorded.
	if (at.Config != "none" || len(at.Discovered) > 0) && !s.configReproducible(at, &archived) {
		return fail(statusConfig, "G8", "the configuration bytes this run used are not archived and verifiable")
	}
	// gate:G7 the document's configuration is the bytes this run used.
	if c := configDigestCheck(at, doc, archived); !strings.HasPrefix(c, "ok") {
		return fail(statusConfig, "G7", c)
	}
	ad.Observation = s.observation(t, repo, at, doc, raw, archived)
	// gate:G9 ownership is complete. Incomplete ownership is a state under
	// review, not yet an exclusion: the owner resolves it by configuration
	// or excludes the target.
	if !doc.OwnershipComplete {
		return fail(statusUnresolved, "G9", fmt.Sprintf("ownership_complete is false; unresolved local boundaries %v, %d ownerless external packages",
			doc.UnresolvedLocal, doc.Ownerless))
	}
	ad.Status = statusEligible
	return ad
}

// configReproducible: a configured run's bytes are in configs/ and hash to
// their name; a discovered configuration's bytes were archived from the
// pinned checkout beside the attempt and hash to the recorded digest.
func (s *Session) configReproducible(at *Attempt, archived *[]byte) bool {
	if at.Config != "none" {
		_, b, err := s.Store.loadConfig(at.Config)
		*archived = b
		return err == nil
	}
	dir := s.Store.attemptDir(at)
	for i, d := range at.Discovered {
		b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("discovered-%d.depmag.json", i)))
		if err != nil || sha256Hex(b) != d.SHA256 {
			return false
		}
	}
	*archived = discoveredBytes(dir, at.Discovered)
	return true
}

// identityMismatch compares a document with the registration, each field in
// its specified representation. It checks only what the registration fixed:
// `matched_packages` and the configuration digest were not registered and
// are not compared here.
func identityMismatch(t Target, r *Repository, d *Document) string {
	want, err := expectedTarget(t, *r)
	if err != nil {
		return err.Error()
	}
	if !equalStrings(d.Target, want) {
		return fmt.Sprintf("target %q, registered %q", d.Target, want)
	}
	if why := contextMismatch(r.Context, d.Context); why != "" {
		return why
	}
	if !equalStrings(d.FirstPartyModules, t.FirstPartyModules) {
		return fmt.Sprintf("first_party_modules %q, registered %q", d.FirstPartyModules, t.FirstPartyModules)
	}
	return ""
}

// contextMismatch compares every registered key; `declared_go` and
// `declared_toolchain` are directives of a file, not registered values.
func contextMismatch(want Context, got map[string]json.RawMessage) string {
	exp := map[string]any{
		"goos": want.GOOS, "goarch": want.GOARCH, "cgo": want.CGO, "tags": want.Tags,
		"module_mode": want.ModuleMode, "modfile": want.ModFile, "overlay": want.Overlay,
		"workspace": want.Workspace, "tests": want.Tests, "toolchain": want.Toolchain,
	}
	keys := sortedKeys(func() map[string]bool {
		m := map[string]bool{}
		for k := range exp {
			m[k] = true
		}
		return m
	}())
	for _, k := range keys {
		w, _ := json.Marshal(exp[k])
		g, ok := got[k]
		if !ok {
			return "effective_context has no " + k
		}
		if !jsonEqual(w, g) {
			return fmt.Sprintf("effective_context.%s is %s, registered %s", k, g, w)
		}
	}
	return ""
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

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// observation builds §14.4's record. Its ownership_assertions come from the
// configuration bytes the run used, once G7 has shown that the document's
// declared_rules are those bytes' rules; before that, from the document.
func (s *Session) observation(t Target, r *Repository, at *Attempt, d *Document, raw, cfg []byte) *Observation {
	var envelope struct {
		EffectiveContext json.RawMessage `json:"effective_context"`
	}
	_ = json.Unmarshal(raw, &envelope)
	o := &Observation{
		Repository: r.Name, RepositoryKind: r.Class, RegistrationSection: r.RegistrationSection,
		Target: d.Target, OwnershipComplete: d.OwnershipComplete, EffectiveContext: envelope.EffectiveContext,
		ExternalPackages: d.externalPackages(), ExternalModules: d.ExternalModules, DirectRoots: len(d.Roots),
		OwnershipAssertions: []string{}, DeclaredRules: []Rule{}, AppliedRules: d.AppliedRules,
		AssertedBy: []DocModule{}, RetainingViaLocal: d.retainingLocal(),
	}
	if o.RetainingViaLocal == nil {
		o.RetainingViaLocal = []string{}
	}
	o.IdentityChecked = d.OwnershipComplete && len(o.RetainingViaLocal) == 0
	for _, m := range d.Modules {
		if m.DecidedBy == "assertion" {
			o.AssertedBy = append(o.AssertedBy, m)
		}
	}
	if d.Config != nil {
		o.Configured = true
		o.Configuration = &ConfigID{Sources: d.Config.Sources, Path: d.Config.Path, Digest: d.Config.Digest,
			VerifiedFrom: map[bool]string{true: "archived bytes configs/" + at.Config, false: "bytes discovered in the pinned checkout"}[at.Config != "none"]}
		o.DeclaredRules = d.Config.DeclaredRules
		o.OwnershipAssertions = assertionStrings(d.Config.DeclaredRules)
		if rules, err := parseConfigRules(cfg); cfg != nil && err == nil {
			o.OwnershipAssertions = assertionStrings(rules)
		}
	}
	return o
}

// applyExclusions records the owner's final exclusions. An exclusion names
// the attempt it was decided on and cannot exclude an eligible target.
func applyExclusions(ads []Admission, file string) error {
	if file == "" {
		return nil
	}
	var ex []Exclusion
	if err := readJSON(file, &ex); err != nil {
		return fmt.Errorf("exclusions: %v", err)
	}
	for _, e := range ex {
		found := false
		for i := range ads {
			if ads[i].Target != e.Target {
				continue
			}
			found = true
			switch {
			case e.Attempt != ads[i].Attempt:
				return fmt.Errorf("exclusion of %s names attempt %s; the latest is %s", e.Target, e.Attempt, ads[i].Attempt)
			case ads[i].Status == statusEligible:
				return fmt.Errorf("exclusion of %s: the attempt is eligible", e.Target)
			case e.Reason == "" || e.Owner == "" || e.Date == "":
				return fmt.Errorf("exclusion of %s lacks a reason, the owner or a date", e.Target)
			}
			e := e
			ads[i].Exclusion = &e
			ads[i].Status = statusExcluded
		}
		if !found {
			return fmt.Errorf("exclusion names unknown target %s", e.Target)
		}
	}
	return nil
}

func (s *Session) admit(exclusions string) ([]Admission, error) {
	var ads []Admission
	for _, t := range s.M.Targets {
		ads = append(ads, s.admitTarget(t))
	}
	if err := applyExclusions(ads, exclusions); err != nil {
		return nil, err
	}
	sort.SliceStable(ads, func(i, j int) bool { return ads[i].Target < ads[j].Target })
	if err := writeJSON(filepath.Join(s.Dir, "admission.json"), ads); err != nil {
		return nil, err
	}
	var tsv strings.Builder
	tsv.WriteString("target\tattempt\tstatus\tconfigured\tgates\n")
	for _, a := range ads {
		var gates []string
		for _, f := range a.Findings {
			gates = append(gates, f.Gate)
		}
		cfg := "-"
		if a.Observation != nil {
			cfg = fmt.Sprint(a.Observation.Configured)
		}
		fmt.Fprintf(&tsv, "%s\t%s\t%s\t%s\t%s\n", a.Target, a.Attempt, a.Status, cfg, strings.Join(gates, ","))
	}
	return ads, writeNew(filepath.Join(s.Dir, "admission.tsv"), []byte(tsv.String()))
}
