package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Container paths. The checkout and the depmag binary are mounted read-only,
// the module cache writable for Go's locks and metadata, as the preflight
// mounted them.
const (
	containerSrc    = "/src"
	containerWork   = "/work"
	containerDepmag = "/opt/depmag/depmag"
	containerConfig = "/opt/depmag/config/depmag-config.json"
	containerOut    = "/out"
	containerCache  = "/go/pkg/mod"
)

// copyScript is the accepted disposable-copy handling for Rook, as the
// collection record's diagnostic and coverage round 2 performed it: copy the
// read-only checkout without .git, hash the recorded module and workspace
// files and the copy's go.sum files before and after, and run the analysis
// in the copy. depmag's stdout
// and stderr pass through unchanged; the hashes and depmag's own exit
// status go to /out, so a wrapper failure is not mistaken for depmag's.
const copyScript = `set -euo pipefail
out=${OUT:-/out}
src=$1 work=$2 wd=$3
shift 3
mkdir -p "$work"
tar -C "$src" --exclude=.git -cf - . | tar -C "$work" -xf -
cd "$work"
sha256sum -- $INTEGRITY > "$out"/integrity-before.sha256
find . -name go.sum -not -path './vendor/*' | LC_ALL=C sort | xargs -r sha256sum -- > "$out"/gosum-before.sha256
cd "$work/$wd"
set +e
"$@"
rc=$?
set -e
printf '%s\n' "$rc" > "$out"/depmag-exit
cd "$work"
sha256sum -- $INTEGRITY > "$out"/integrity-after.sha256
find . -name go.sum -not -path './vendor/*' | LC_ALL=C sort | xargs -r sha256sum -- > "$out"/gosum-after.sha256
if [ -e go.work.sum ]; then cp go.work.sum "$out"/generated-go.work.sum; fi
exit "$rc"
`

// analysis is one planned depmag run.
type analysis struct {
	kind     string // target | aggregate
	subject  string // target ID or repository name
	repo     *Repository
	workdir  string
	patterns []string
	// gomod is the go.mod locations of the modules expected to own matched
	// packages: §4.6's module candidate roots.
	gomod   []string
	modules []string
	config  string // "none" or archived configuration SHA-256
	purpose string
	reason  string
	acqEvid string
}

func (s *Session) checkout(repo string) string { return filepath.Join(s.Opt.Checkouts, repo) }

// checkoutState reads HEAD and `status --porcelain --ignored` without taking
// the index lock, as the setup and preflight did.
func (s *Session) checkoutState(r *Repository) CheckoutState {
	dir := s.checkout(r.Name)
	h := s.Exec.Run([]string{"git", "--no-optional-locks", "-C", dir, "rev-parse", "HEAD"})
	st := s.Exec.Run([]string{"git", "--no-optional-locks", "-C", dir, "status", "--porcelain", "--ignored"})
	c := CheckoutState{Head: strings.TrimSpace(string(h.Stdout)), Status: string(st.Stdout),
		GitExitHead: h.Exit, GitExitStat: st.Exit}
	c.OK = h.Exit == 0 && st.Exit == 0 && c.Head == r.Pin && c.Status == ""
	return c
}

// discover finds the configuration §4.6 would consider, by its candidate
// roots: the analysis root when a workspace is active, and the root of each
// module expected to own a matched package. Absence of --config does not
// mean absence of configuration, so the files are looked for, not assumed.
func (s *Session) discover(a analysis, dir string) ([]DiscoveredConfig, error) {
	type cand struct{ locator, root string }
	var cands []cand
	if len(a.repo.Context.Workspace) > 0 {
		cands = append(cands, cand{"workspace:.depmag.json", "."})
	}
	for i, gm := range a.gomod {
		cands = append(cands, cand{"module:" + a.modules[i] + ":.depmag.json", path.Dir(gm)})
	}
	var out []DiscoveredConfig
	for _, c := range cands {
		rel := path.Join(c.root, ".depmag.json")
		full := filepath.Join(s.checkout(a.repo.Name), filepath.FromSlash(rel))
		fi, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		d := DiscoveredConfig{Locator: c.locator, RepoPath: rel, Mode: fi.Mode().String()}
		if fi.Mode().IsRegular() {
			b, err := os.ReadFile(full)
			if err != nil {
				return nil, err
			}
			d.SHA256 = sha256Hex(b)
			// Numbered by its place in the attempt's discovered list, which is
			// how admission reads it back.
			if err := writeNew(filepath.Join(dir, fmt.Sprintf("discovered-%d.depmag.json", len(out))), b); err != nil {
				return nil, err
			}
		}
		out = append(out, d)
	}
	return out, nil
}

// runAnalysis performs one attempt and archives it, partial evidence first.
// It returns the attempt even when the analysis failed: a failure is
// evidence, not an error of the runner.
func (s *Session) runAnalysis(a analysis) (*Attempt, error) {
	prior := s.Store.loadAttempts(a.kind, a.subject)
	// gate:R2 a later attempt states its reason and refers to every earlier one.
	if len(prior) > 0 && a.reason == "" {
		return nil, fmt.Errorf("%s has earlier attempts %v; a later attempt states its -reason", a.subject, ids(prior))
	}
	if a.kind == "aggregate" {
		for i := len(prior) - 1; i >= 0; i-- {
			if prior[i].Config == a.config {
				// gate:R3 a rerun after a cache gap names the owner's acquisition evidence.
				if prior[i].Acquisition == "cache_gap" && a.acqEvid == "" {
					return nil, fmt.Errorf("aggregate %s's latest attempt under this configuration, %s, is a cache gap; "+
						"a rerun names the owner's acquisition evidence with -acquisition-evidence", a.subject, prior[i].ID)
				}
				break
			}
		}
	}
	var cfgBytes []byte
	if a.config != "none" {
		rec, b, err := s.Store.loadConfig(a.config)
		if err != nil {
			return nil, err
		}
		if rec.Repository != a.repo.Name {
			return nil, fmt.Errorf("configuration %s is archived for %s, not %s", a.config, rec.Repository, a.repo.Name)
		}
		cfgBytes = b
	}
	var acq []byte
	if a.acqEvid != "" {
		b, err := os.ReadFile(a.acqEvid)
		if err != nil {
			return nil, err
		}
		acq = b
	}
	dir, n, err := newNumbered(s.Store.path(kindDir(a.kind), a.subject))
	if err != nil {
		return nil, err
	}
	at := &Attempt{ID: fmt.Sprintf("%s/%03d", a.subject, n), Kind: a.kind, Subject: a.subject, Session: s.Name,
		ManifestSHA256: s.ManifestSHA256, Purpose: a.purpose, Reason: a.reason, Previous: ids(prior),
		Config: a.config, Tool: s.Depmag, Discovered: []DiscoveredConfig{}}
	if acq != nil {
		if err := writeNew(filepath.Join(dir, "acquisition-evidence"), acq); err != nil {
			return nil, err
		}
		at.AcquisitionEvidence = sha256Hex(acq)
	}
	if at.Discovered, err = s.discover(a, dir); err != nil {
		return nil, err
	}

	argv := s.containerArgv(a, dir)
	at.Argv = argv
	if err := writeJSON(filepath.Join(dir, "command.json"), argv); err != nil {
		return nil, err
	}
	at.Before = s.checkoutState(a.repo)
	// gate:R1 nothing runs against a checkout not clean at its pin.
	if !at.Before.OK {
		at.Exit, at.StartError = -1, "not run: the checkout is not clean at its registered pin"
	} else {
		r := s.Exec.Run(argv)
		at.Started, at.Ended, at.Exit, at.StartError = r.Started, r.Ended, r.Exit, r.StartError
		if err := writeNew(filepath.Join(dir, "stdout"), r.Stdout); err != nil {
			return nil, err
		}
		if err := writeNew(filepath.Join(dir, "stderr"), r.Stderr); err != nil {
			return nil, err
		}
		at.Acquisition, at.CacheGapModules = classifyFailure(r.Exit, r.Stderr)
	}
	if err := writeNew(filepath.Join(dir, "exit"), []byte(strconv.Itoa(at.Exit)+"\n")); err != nil {
		return nil, err
	}
	at.After = s.checkoutState(a.repo)
	if a.repo.DisposableCopy != nil {
		at.Copy = copyIntegrity(filepath.Join(dir, "container"), a.repo.DisposableCopy, at.Exit)
	}

	var doc *Document
	switch {
	case at.Exit != 0 || at.StartError != "":
		at.Outcome = "no_document"
	default:
		b, _ := os.ReadFile(filepath.Join(dir, "stdout"))
		d, err := parseDocument(b)
		if err != nil {
			at.Outcome = "malformed: " + err.Error()
			at.Acquisition = "execution_failure"
		} else {
			at.Outcome, doc = "document", d
		}
	}
	if at.Acquisition == "" {
		at.Acquisition = "execution_failure"
	}
	if a.config == "none" {
		cfgBytes = discoveredBytes(dir, at.Discovered)
	}
	at.ConfigDigestCheck = configDigestCheck(at, doc, cfgBytes)
	if err := writeJSON(filepath.Join(dir, "attempt.json"), at); err != nil {
		return nil, err
	}
	return at, nil
}

// containerArgv is the exact docker invocation: the registered image and
// platform, no network, the manifest's environment, the checkout read-only,
// and depmag with --tests=exclude stated before the patterns.
func (s *Session) containerArgv(a analysis, dir string) []string {
	argv := append(s.dockerBase(), "run", "--rm", "--pull=never", "--platform", s.M.Platform, "--network", "none")
	for _, e := range s.M.ContainerEnv {
		argv = append(argv, "-e", e)
	}
	src := containerSrc + "/" + a.repo.Name
	argv = append(argv,
		"-v", s.checkout(a.repo.Name)+":"+src+":ro",
		"-v", s.Opt.Cache+":"+containerCache,
		"-v", s.Depmag.Path+":"+containerDepmag+":ro")
	depmag := []string{containerDepmag, "surface", "--json", "--tests=exclude"}
	if a.config != "none" {
		argv = append(argv, "-v", s.Store.path("configs", a.config, "config.json")+":"+containerConfig+":ro")
		depmag = append(depmag, "--config", containerConfig)
	}
	depmag = append(depmag, a.patterns...)
	if a.repo.DisposableCopy == nil {
		return append(append(argv, "-w", path.Join(src, a.workdir), s.M.Image), depmag...)
	}
	files := sortedKeys(func() map[string]bool {
		m := map[string]bool{}
		for f := range a.repo.DisposableCopy.IntegrityFiles {
			m[f] = true
		}
		return m
	}())
	argv = append(argv, "-v", filepath.Join(dir, "container")+":"+containerOut,
		"-e", "INTEGRITY="+strings.Join(files, " "), "-e", "OUT="+containerOut, "-w", "/", s.M.Image,
		"/bin/bash", "-c", copyScript, "corpusownership-copy", src, containerWork+"/"+a.repo.Name, a.workdir)
	_ = os.MkdirAll(filepath.Join(dir, "container"), 0o755)
	return append(argv, depmag...)
}

// copyIntegrity compares the copy's recorded module and workspace file
// hashes, before and after the analysis, with the collection record's.
func copyIntegrity(out string, d *DisposableCopy, exit int) *CopyIntegrity {
	c := &CopyIntegrity{}
	var err error
	if c.Before, err = readSums(filepath.Join(out, "integrity-before.sha256")); err != nil {
		c.Why = "no hashes before the analysis: " + err.Error()
		return c
	}
	if c.After, err = readSums(filepath.Join(out, "integrity-after.sha256")); err != nil {
		c.Why = "no hashes after the analysis: " + err.Error()
		return c
	}
	b, err := os.ReadFile(filepath.Join(out, "depmag-exit"))
	// gate:R12 the wrapper ran depmag, and its status is the container's.
	if err != nil || strings.TrimSpace(string(b)) != strconv.Itoa(exit) {
		c.Why = "depmag's own exit status is missing or differs from the container's"
		return c
	}
	// gate:R13 the copy's recorded files hash as recorded, before and after.
	for f, want := range d.IntegrityFiles {
		if c.Before[f] != want || c.After[f] != want {
			c.Why = fmt.Sprintf("%s: before %s, after %s, recorded %s", f, c.Before[f], c.After[f], want)
			return c
		}
	}
	if len(c.Before) != len(d.IntegrityFiles) || len(c.After) != len(d.IntegrityFiles) {
		c.Why = "the hashed file set differs from the recorded one"
		return c
	}
	// gate:R13b the copy's go.sum files are the same before and after.
	gb, err1 := os.ReadFile(filepath.Join(out, "gosum-before.sha256"))
	ga, err2 := os.ReadFile(filepath.Join(out, "gosum-after.sha256"))
	if err1 != nil || err2 != nil || string(gb) != string(ga) {
		c.Why = "the copy's go.sum files are missing or changed during the analysis"
		return c
	}
	c.OK = true
	return c
}

func readSums(name string) (map[string]string, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 || !sha256Re.MatchString(f[0]) {
			return nil, fmt.Errorf("malformed line %q", l)
		}
		out[f[1]] = f[0]
	}
	return out, nil
}

// lookupDisabled is the Go command's diagnostic for module source or
// metadata absent from the cache under GOPROXY=off, with the module and
// version where the diagnostic names them.
var (
	lookupDisabled = []byte("module lookup disabled by GOPROXY=off")
	lookupModule   = regexp.MustCompile(`([A-Za-z0-9._~/-]+@v[0-9A-Za-z.+_-]+): module lookup disabled by GOPROXY=off`)
)

// classifyFailure separates a diagnosed cache gap from every other failure.
// A non-zero exit alone proves nothing: only the Go command's own statement
// that a lookup was disabled offline is a cache gap, and a container that
// did not start (125–127) never is.
func classifyFailure(exit int, stderr []byte) (string, []string) {
	switch {
	case exit == 0:
		return "ok", nil
	// gate:R8a a container that did not start is never a cache gap.
	case exit < 0 || exit >= 125 && exit <= 127:
		return "execution_failure", nil
	// gate:R8b only the Go command's offline-lookup diagnostic is a cache gap.
	case bytes.Contains(stderr, lookupDisabled):
		set := map[string]bool{}
		for _, m := range lookupModule.FindAllSubmatch(stderr, -1) {
			set[string(m[1])] = true
		}
		if len(set) == 0 {
			return "cache_gap", nil
		}
		return "cache_gap", sortedKeys(set)
	}
	return "execution_failure", nil
}

// configDigestCheck compares the configuration a document reports with the
// bytes this run used: the archived bytes mounted with --config, or the file
// discovery found. It never consults a registration: none registered a
// digest. A mismatch fails the run; the archived bytes are not replaced.
func configDigestCheck(at *Attempt, doc *Document, archived []byte) string {
	if doc == nil {
		return "not applicable: no document"
	}
	if at.Config != "none" {
		if archived == nil || sha256Hex(archived) != at.Config {
			return "fail: the archived configuration bytes do not hash to " + at.Config
		}
		if len(at.Discovered) > 0 {
			return "fail: configuration was discovered beside the mounted one"
		}
		switch {
		case doc.Config == nil:
			return "fail: a configuration was mounted but the document carries none"
		case doc.Config.Digest != at.Config:
			return fmt.Sprintf("fail: the document's config.digest is %s; the archived bytes hash to %s", doc.Config.Digest, at.Config)
		case len(doc.Config.Sources) != 1 || doc.Config.Sources[0].Kind != "explicit":
			return "fail: the mounted configuration is not the document's only, explicit, source"
		}
		rules, err := parseConfigRules(archived)
		if err != nil {
			return "fail: the archived bytes are not a configuration: " + err.Error()
		}
		if !equalRules(rules, doc.Config.DeclaredRules) {
			return "fail: the document's config.declared_rules are not the archived bytes' rules"
		}
		return "ok"
	}
	digests := map[string]bool{}
	for _, d := range at.Discovered {
		if d.SHA256 == "" {
			return fmt.Sprintf("fail: discovered %s is not a regular file (%s); inspect it", d.RepoPath, d.Mode)
		}
		digests[d.SHA256] = true
	}
	switch {
	case len(digests) == 0 && doc.Config == nil:
		return "ok: no configuration discovered and none in the document"
	case len(digests) == 0:
		return "fail: the document carries a configuration the runner did not find"
	case doc.Config == nil:
		return "fail: a configuration was discovered but the document carries none"
	case len(digests) > 1 || !digests[doc.Config.Digest]:
		return fmt.Sprintf("fail: the document's config.digest %s is not the discovered bytes' digest", doc.Config.Digest)
	}
	for _, src := range doc.Config.Sources {
		if src.Kind == "explicit" {
			return "fail: an unconfigured run's document names an explicit configuration"
		}
	}
	rules, err := parseConfigRules(archived)
	if archived == nil || err != nil || !equalRules(rules, doc.Config.DeclaredRules) {
		return "fail: the document's config.declared_rules are not the discovered bytes' rules"
	}
	return "ok: discovered configuration matches the document"
}

// discoveredBytes is the archived copy of the configuration discovery found,
// when every discovered file has the same bytes; nil otherwise.
func discoveredBytes(dir string, ds []DiscoveredConfig) []byte {
	var out []byte
	for i, d := range ds {
		b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("discovered-%d.depmag.json", i)))
		if err != nil || d.SHA256 == "" || sha256Hex(b) != d.SHA256 || out != nil && sha256Hex(out) != d.SHA256 {
			return nil
		}
		out = b
	}
	return out
}

func equalRules(a, b []Rule) bool {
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

// planTarget and planAggregate build the analysis for a manifest entry.
func (s *Session) planTarget(t Target, config, reason string) (analysis, error) {
	r := s.M.repo(t.Repository)
	purpose := "initial"
	if config != "none" {
		purpose = "configured"
	} else if len(s.Store.loadAttempts("target", t.ID())) > 0 {
		purpose = "rerun"
	}
	return analysis{kind: "target", subject: t.ID(), repo: r, workdir: t.Workdir, patterns: []string{t.Pattern},
		gomod: t.GoMod, modules: t.FirstPartyModules, config: config, purpose: purpose, reason: reason}, nil
}

func (s *Session) planAggregate(name, config, reason, acq string) (analysis, error) {
	r := s.M.repo(name)
	if r == nil {
		return analysis{}, fmt.Errorf("unknown repository %q", name)
	}
	if r.Aggregate == nil {
		return analysis{}, fmt.Errorf("%s has no registered aggregate: %s", name,
			map[bool]string{true: r.AggregateException, false: "class C: its target is its library aggregate"}[r.AggregateException != ""])
	}
	mods := s.M.aggregateModules(name)
	byMod := map[string]string{}
	for _, t := range s.M.Targets {
		if t.Repository == name {
			for i, m := range t.FirstPartyModules {
				byMod[m] = t.GoMod[i]
			}
		}
	}
	var gomod []string
	for _, m := range mods {
		gomod = append(gomod, byMod[m])
	}
	purpose := "initial"
	if config != "none" {
		purpose = "configured"
	} else if len(s.Store.loadAttempts("aggregate", name)) > 0 {
		purpose = "rerun"
	}
	return analysis{kind: "aggregate", subject: name, repo: r, workdir: r.Aggregate.Workdir, patterns: r.Aggregate.Patterns,
		gomod: gomod, modules: mods, config: config, purpose: purpose, reason: reason, acqEvid: acq}, nil
}

// selectTargets resolves a -targets list: "all", or target IDs.
func (s *Session) selectTargets(list string) ([]Target, error) {
	if list == "all" {
		return s.M.Targets, nil
	}
	var out []Target
	for _, id := range splitList(list) {
		t, ok := s.M.target(id)
		if !ok {
			return nil, fmt.Errorf("unknown target %q", id)
		}
		out = append(out, t)
	}
	if len(out) == 0 {
		return nil, errors.New("-targets names no target")
	}
	return out, nil
}

func (s *Session) collect(targets []Target, config, reason string) ([]*Attempt, error) {
	if err := s.recordImage(); err != nil {
		return nil, err
	}
	var out []*Attempt
	for _, t := range targets {
		if config != "none" {
			rec, _, err := s.Store.loadConfig(config)
			if err != nil {
				return out, err
			}
			if rec.Repository != t.Repository {
				return out, fmt.Errorf("configuration %s is for %s, not target %s", config, rec.Repository, t.ID())
			}
		}
		a, err := s.planTarget(t, config, reason)
		if err != nil {
			return out, err
		}
		at, err := s.runAnalysis(a)
		if err != nil {
			return out, err
		}
		s.logf("%s\texit=%d\t%s\t%s", at.ID, at.Exit, at.Outcome, at.ConfigDigestCheck)
		out = append(out, at)
	}
	return out, nil
}

func (s *Session) aggregate(repos []string, config, reason, acq string) ([]*Attempt, error) {
	if err := s.recordImage(); err != nil {
		return nil, err
	}
	var out []*Attempt
	for _, name := range repos {
		a, err := s.planAggregate(name, config, reason, acq)
		if err != nil {
			return out, err
		}
		at, err := s.runAnalysis(a)
		if err != nil {
			return out, err
		}
		s.logf("%s\texit=%d\t%s\t%s\t%v", at.ID, at.Exit, at.Outcome, at.Acquisition, at.CacheGapModules)
		out = append(out, at)
	}
	return out, nil
}

func (s *Session) aggregateRepos(list string) []string {
	if list != "all" {
		return splitList(list)
	}
	var out []string
	for _, r := range s.M.Repositories {
		if r.Aggregate != nil {
			out = append(out, r.Name)
		}
	}
	sort.Strings(out)
	return out
}
