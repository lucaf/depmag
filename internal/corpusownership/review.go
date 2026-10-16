package main

import (
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// ReviewItem is one target's or aggregate's ownership state, for the owner.
type ReviewItem struct {
	Subject   string `json:"subject"`
	Attempt   string `json:"attempt"`
	Config    string `json:"config"`
	Outcome   string `json:"outcome"`
	Complete  *bool  `json:"ownership_complete,omitempty"`
	Ownerless int    `json:"ownerless_external_packages"`
	// Boundaries are §4.8's unresolved local boundaries.
	Boundaries []string `json:"unresolved_local_boundaries"`
	// Local is every `local` module, with what kept it local and where.
	Local []LocalModule `json:"local_modules"`
	// Needed says, for each boundary, what an assertion would require.
	Needed []string `json:"evidence_required"`
}

// LocalModule is a `local` module as the document records it.
type LocalModule struct {
	Module       string  `json:"module"`
	DecidedBy    string  `json:"decided_by"`
	ReplaceDir   *string `json:"replace_rel_dir"`
	PathWithheld *bool   `json:"replace_path_withheld"`
	// Ruling names the owner ruling whose stated scope covers the module.
	Ruling string `json:"ruling,omitempty"`
}

// Draft is an ownership configuration a recorded ruling supports, prepared
// for the owner. It is not archived and not used until the owner archives
// it with `configure`.
type Draft struct {
	Repository string   `json:"repository"`
	Config     string   `json:"config_file"`
	Evidence   string   `json:"evidence_file"`
	Modules    []string `json:"modules"`
}

// review reports, per target and aggregate, the latest attempt's ownership
// state and what an assertion would need. It invents no assertion: where a
// recorded owner ruling covers a reached module, it drafts that assertion
// with evidence read at the pin; everything else is the owner's decision.
func (s *Session) review() ([]ReviewItem, []Draft, error) {
	var items []ReviewItem
	ruled := map[string]map[string]rulingModule{}
	reached := map[string]map[string]bool{}
	triggers := map[string][]string{}
	add := func(kind, subject string, r *Repository) error {
		as := s.Store.loadAttempts(kind, subject)
		if len(as) == 0 {
			return nil
		}
		at := as[len(as)-1]
		it := ReviewItem{Subject: subject, Attempt: at.ID, Config: at.Config, Outcome: at.Outcome,
			Boundaries: []string{}, Local: []LocalModule{}, Needed: []string{}}
		doc, _, err := s.Store.attemptDocument(at)
		if err != nil {
			it.Needed = append(it.Needed, "no document: inspect the attempt's stderr and exit status before any ownership review")
			items = append(items, it)
			return nil
		}
		c := doc.OwnershipComplete
		it.Complete, it.Ownerless, it.Boundaries = &c, doc.Ownerless, doc.UnresolvedLocal
		var rm map[string]rulingModule
		if r.OwnershipRuling != nil {
			if ruled[r.Name] == nil {
				m, err := s.rulingModules(r)
				if err != nil {
					return err
				}
				ruled[r.Name] = m
			}
			rm = ruled[r.Name]
		}
		for _, m := range doc.localModules() {
			lm := LocalModule{Module: m.Module, DecidedBy: m.DecidedBy}
			if m.Replace != nil {
				lm.ReplaceDir, lm.PathWithheld = m.Replace.RelDir, m.Replace.PathWithheld
			}
			if _, ok := rm[m.Module]; ok && at.Config == "none" {
				lm.Ruling = r.OwnershipRuling.ID
				if reached[r.Name] == nil {
					reached[r.Name] = map[string]bool{}
				}
				reached[r.Name][m.Module] = true
				triggers[r.Name] = append(triggers[r.Name], at.ID)
			}
			it.Local = append(it.Local, lm)
		}
		for _, b := range doc.UnresolvedLocal {
			if _, ok := rm[b]; ok {
				it.Needed = append(it.Needed, fmt.Sprintf("%s: covered by ruling %s; drafted for the owner to archive", b, r.OwnershipRuling.ID))
				continue
			}
			it.Needed = append(it.Needed, fmt.Sprintf("%s: no recorded ruling covers it. An assertion needs the owner's decision, "+
				"reproducible from the repository's structure and supported by named lines at pin %s; see the registration's %s section "+
				"for any anticipated assertion, which is not an approved one", b, r.Pin, r.RegistrationSection))
		}
		items = append(items, it)
		return nil
	}
	for _, t := range s.M.Targets {
		if err := add("target", t.ID(), s.M.repo(t.Repository)); err != nil {
			return nil, nil, err
		}
	}
	for _, r := range s.M.Repositories {
		if r.Aggregate != nil {
			r := r
			if err := add("aggregate", r.Name, &r); err != nil {
				return nil, nil, err
			}
		}
	}
	var drafts []Draft
	for _, name := range sortedKeys(func() map[string]bool {
		m := map[string]bool{}
		for k := range reached {
			m[k] = true
		}
		return m
	}()) {
		d, err := s.draft(s.M.repo(name), ruled[name], sortedKeys(reached[name]), triggers[name])
		if err != nil {
			return nil, nil, err
		}
		drafts = append(drafts, d)
	}
	if err := writeJSON(filepath.Join(s.Dir, "review.json"), items); err != nil {
		return nil, nil, err
	}
	return items, drafts, writeJSON(filepath.Join(s.Dir, "drafts.json"), drafts)
}

// rulingModule is a module the ruling's groups name, with the lines at the
// pin that establish it: its own module directive and the root's replace.
type rulingModule struct {
	modLine, replaceLine PinnedRef
}

// rulingModules resolves a ruling's groups against the pinned tree. The
// groups' size must equal the ruling's count; a module is in scope by the
// go.mod file that declares it, never by a shared path prefix.
func (s *Session) rulingModules(r *Repository) (map[string]rulingModule, error) {
	o := r.OwnershipRuling
	ls := s.Exec.Run([]string{"git", "--no-optional-locks", "-C", s.checkout(r.Name), "ls-tree", "-r", "--name-only", r.Pin})
	if ls.Exit != 0 {
		return nil, fmt.Errorf("git ls-tree at %s exited %d: %s", r.Pin, ls.Exit, ls.Stderr)
	}
	root, err := s.showAtPin(r, "go.mod")
	if err != nil {
		return nil, err
	}
	rootLines := strings.Split(string(root), "\n")
	out := map[string]rulingModule{}
	for _, f := range strings.Split(strings.TrimSpace(string(ls.Stdout)), "\n") {
		in := false
		for _, g := range o.GoModGroups {
			if ok, _ := path.Match(g, f); ok {
				in = true
			}
		}
		// gate:R11b a module is in scope by its go.mod's group, never by prefix.
		if !in {
			continue
		}
		b, err := s.showAtPin(r, f)
		if err != nil {
			return nil, err
		}
		var rm rulingModule
		for i, l := range strings.Split(string(b), "\n") {
			if fs := strings.Fields(l); len(fs) == 2 && fs[0] == "module" {
				rm.modLine = PinnedRef{f, i + 1, l}
				break
			}
		}
		if rm.modLine.Path == "" {
			return nil, fmt.Errorf("%s at %s declares no module", f, r.Pin)
		}
		mod := strings.Fields(rm.modLine.Text)[1]
		dir := "./" + path.Dir(f)
		for i, l := range rootLines {
			fs := strings.Fields(l)
			if len(fs) > 0 && fs[0] == "replace" {
				fs = fs[1:]
			}
			if len(fs) == 3 && fs[0] == mod && fs[1] == "=>" && fs[2] == dir {
				rm.replaceLine = PinnedRef{"go.mod", i + 1, l}
			}
		}
		// gate:R11c each drafted module has its replace line at the pin.
		if rm.replaceLine.Path == "" {
			return nil, fmt.Errorf("the root go.mod at %s has no replace of %s by %s", r.Pin, mod, dir)
		}
		out[mod] = rm
	}
	// gate:R11a the ruling's groups at the pin hold exactly its count.
	if len(out) != o.Count {
		return nil, fmt.Errorf("ruling %s names %d modules; its groups find %d at %s; stop and report to the owner", o.ID, o.Count, len(out), r.Pin)
	}
	return out, nil
}

// draft writes a configuration asserting exactly the reached modules the
// ruling covers, each by its exact module path, with its evidence.
func (s *Session) draft(r *Repository, ruled map[string]rulingModule, mods, trig []string) (Draft, error) {
	cfg, err := json.MarshalIndent(map[string]any{"ownership": map[string]any{"first_party": mods}}, "", "  ")
	if err != nil {
		return Draft{}, err
	}
	sort.Strings(trig)
	ev := Evidence{Repository: r.Name, Origin: "response", TriggeredBy: dedupe(trig), Authority: r.OwnershipRuling.Authority}
	for _, m := range mods {
		ev.Assertions = append(ev.Assertions, AssertionEvidence{Class: "first_party", Pattern: m,
			Evidence: []PinnedRef{ruled[m].modLine, ruled[m].replaceLine}})
	}
	evb, err := json.MarshalIndent(ev, "", "  ")
	if err != nil {
		return Draft{}, err
	}
	d := Draft{Repository: r.Name, Modules: mods,
		Config:   filepath.Join(s.Dir, "drafts", r.Name+".config.json"),
		Evidence: filepath.Join(s.Dir, "drafts", r.Name+".evidence.json")}
	if err := mkdirAll(filepath.Dir(d.Config)); err != nil {
		return d, err
	}
	if err := writeNew(d.Config, append(cfg, '\n')); err != nil {
		return d, err
	}
	return d, writeNew(d.Evidence, append(evb, '\n'))
}

func dedupe(xs []string) []string {
	var out []string
	for i, x := range xs {
		if i == 0 || x != xs[i-1] {
			out = append(out, x)
		}
	}
	return out
}
