// Package ownership locates and reads the ownership configuration.
//
// It establishes which file speaks. It does not make the file mean anything:
// classification is a separate decision, and this package never consults the
// graph. It records `declared_rules`; `applied_rules` and the provenance of a
// classification belong to classification (spec §4.6).
//
// A configuration is selected or loaded here, never used.
package ownership

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/lucaf/depmag/internal/model"
)

// FileName is the fixed name of an ownership configuration.
const FileName = ".depmag.json"

// readFile is the single point at which a configuration's bytes are obtained.
//
// It is a variable so a test can prove the read-once property at the boundary
// where it lives. Observing two independent discoveries of two different files
// cannot distinguish reading once from reading twice; only handing back
// different bytes on a second read can.
var readFile = os.ReadFile

// evalSymlinks resolves an explicit configuration's path in explicitCandidate.
// It is a variable so a test can make the resolution fail after the stat has
// succeeded, which the filesystem does not do deterministically: a dangling
// link fails at the stat.
var evalSymlinks = filepath.EvalSymlinks

// Candidate is a place a configuration may live.
//
// Root is the directory the file must be contained in. A file that escapes its
// own root is rejected on its own terms, before deduplication could merge it
// into a legitimate candidate it happens to resolve onto.
type Candidate struct {
	Root  string
	Kind  string // workspace | module | explicit
	Owner model.ModuleID
}

// Options are the inputs discovery needs.
type Options struct {
	// AnalysisRoot is what recorded paths are relative to: the go.work
	// directory when a workspace is active, otherwise the main module root.
	AnalysisRoot string

	// WorkspaceActive adds the analysis root as a candidate.
	WorkspaceActive bool

	// MatchedModules are the modules owning packages MATCHED by the target -
	// the `go list -deps` records not marked DepOnly. Reachable dependencies
	// are never candidates, or every dependency's configuration would be one.
	MatchedModules []MatchedModule

	// Explicit is --config, empty when not given.
	Explicit string

	// WorkingDir is the directory DepMag was run in, absolute. Nothing is
	// selected from it: it only lets a MissingError say that a relative
	// Explicit names a file there. Empty says nothing.
	WorkingDir string
}

// MatchedModule is a module owning at least one matched package.
type MatchedModule struct {
	Path model.ModuleID
	Dir  string
}

// ConflictError reports more than one configuration speaking for one analysis.
type ConflictError struct{ Locators []string }

func (e *ConflictError) Error() string {
	return fmt.Sprintf(
		"more than one ownership configuration applies to this analysis: %s; "+
			"there is no precedence rule, so none is chosen",
		strings.Join(e.Locators, ", "))
}

// ContainmentError reports a candidate resolving outside its own root.
type ContainmentError struct{ Locator string }

func (e *ContainmentError) Error() string {
	return fmt.Sprintf("%s resolves outside the directory it was discovered in", e.Locator)
}

// MissingError reports that no file is at the path --config names (§4.6).
type MissingError struct {
	Locator string

	// Typed is the file name in the argument, as typed.
	Typed string

	// InWorkingDir says that the argument is relative, that DepMag was not
	// run at the analysis root, and that the absolute path the argument has
	// from the working directory names a file that --config would select.
	InWorkingDir bool
}

func (e *MissingError) Error() string { return e.Locator + ": no such file" }

// Discover selects the configuration for an analysis, or returns nil when
// there is none.
func Discover(opt Options) (*model.ConfigRef, error) {
	// The analysis root is canonicalised once, because candidate files are.
	// Comparing a resolved file against an unresolved root makes every path
	// look as if it escaped: on macOS /var is a symlink to /private/var, and a
	// symlinked checkout does the same thing anywhere. The root as given is
	// kept for one purpose: judging an explicit path that does not resolve,
	// which may be spelled through either (explicitCandidate).
	given := filepath.Clean(opt.AnalysisRoot)
	if real, err := filepath.EvalSymlinks(opt.AnalysisRoot); err == nil {
		opt.AnalysisRoot = real
	}

	found, err := discovered(opt)
	if err != nil {
		return nil, err
	}

	explicit, err := explicitCandidate(opt, given)
	if err != nil {
		var missing *MissingError
		if errors.As(err, &missing) {
			missing.InWorkingDir = selectedFromWorkingDir(opt)
		}
		return nil, err
	}

	// More than one discovered candidate is a conflict whether or not an
	// explicit one matches it: --config cannot break a tie it was not asked to
	// break.
	if len(found) > 1 {
		return nil, &ConflictError{Locators: locators(found, opt.AnalysisRoot)}
	}

	switch {
	case len(found) == 0 && explicit == nil:
		return nil, nil
	case len(found) == 0:
		return load(*explicit, opt.AnalysisRoot)
	case explicit == nil:
		return load(found[0], opt.AnalysisRoot)
	case sameFile(found[0].real, explicit.real):
		// One file, two origins. Provenance is a list for exactly this case.
		merged := found[0]
		merged.sources = append(merged.sources, explicit.sources...)
		return load(merged, opt.AnalysisRoot)
	default:
		return nil, &ConflictError{Locators: locators(
			[]resolved{found[0], *explicit}, opt.AnalysisRoot)}
	}
}

// selectedFromWorkingDir reports whether a relative --config that names no file
// at the analysis root would select one, given as the absolute path it has
// from the working directory.
//
// It asks Discover, so that it cannot say yes to a file that --config would not
// select: one that conflicts with a discovered file, or that is not a
// configuration. The path is not cleaned, because Discover does not
// clean an absolute one: in link/../c.json the .. climbs from where the link
// leads, and the cleaned c.json is another file.
//
// Run from the analysis root, the argument already starts where the user is,
// and there is nothing to say. Nor is there of anything but a regular file:
// the user did not ask for this one to be read, and a pipe would wait for a
// writer.
func selectedFromWorkingDir(opt Options) bool {
	if !filepath.IsAbs(opt.WorkingDir) || filepath.IsAbs(opt.Explicit) {
		return false
	}
	here, err := os.Stat(opt.WorkingDir)
	if err != nil {
		return false
	}
	if root, err := os.Stat(opt.AnalysisRoot); err != nil || os.SameFile(here, root) {
		return false
	}
	opt.Explicit = opt.WorkingDir + string(filepath.Separator) + opt.Explicit
	if file, err := os.Stat(opt.Explicit); err != nil || !file.Mode().IsRegular() {
		return false
	}
	_, err = Discover(opt)
	return err == nil
}

// resolved is a candidate whose file exists and passed containment.
type resolved struct {
	real    string
	sources []model.ConfigSource
	// typed is the file name of --config as the user typed it, set only for
	// the explicit candidate. It names a file outside the analysis root that
	// DepMag has not read, or could not read (§4.6).
	typed string
}

func discovered(opt Options) ([]resolved, error) {
	var cands []Candidate
	if opt.WorkspaceActive {
		cands = append(cands, Candidate{Root: opt.AnalysisRoot, Kind: "workspace"})
	}
	mods := append([]MatchedModule(nil), opt.MatchedModules...)
	sort.Slice(mods, func(i, j int) bool { return mods[i].Path < mods[j].Path })
	for _, m := range mods {
		if m.Dir == "" {
			continue
		}
		cands = append(cands, Candidate{Root: m.Dir, Kind: "module", Owner: m.Path})
	}

	var out []resolved
	for _, c := range cands {
		r, err := resolveCandidate(c, opt.AnalysisRoot)
		if err != nil {
			return nil, err
		}
		if r == nil {
			continue
		}
		// Containment has already run. Deduplication applies only to survivors,
		// so an escaping file can never be merged into a legitimate one.
		if i := indexOfFile(out, r.real); i >= 0 {
			out[i].sources = append(out[i].sources, r.sources...)
			continue
		}
		out = append(out, *r)
	}
	return out, nil
}

func resolveCandidate(c Candidate, analysisRoot string) (*resolved, error) {
	path := filepath.Join(c.Root, FileName)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", locator(c, analysisRoot), err)
	}

	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", locator(c, analysisRoot), err)
	}
	root, err := filepath.EvalSymlinks(c.Root)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", locator(c, analysisRoot), err)
	}
	if !within(real, root) {
		return nil, &ContainmentError{Locator: locator(c, analysisRoot)}
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not a configuration", locator(c, analysisRoot))
	}
	return &resolved{real: real, sources: []model.ConfigSource{{Kind: c.Kind, Owner: c.Owner}}}, nil
}

// given is the analysis root as Discover received it, before it was
// canonicalised; opt.AnalysisRoot is the canonical root.
func explicitCandidate(opt Options, given string) (*resolved, error) {
	if opt.Explicit == "" {
		return nil, nil
	}
	p := opt.Explicit
	if !filepath.IsAbs(p) {
		p = filepath.Join(opt.AnalysisRoot, p)
	}
	typed := filepath.Base(opt.Explicit)
	info, err := os.Stat(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, &MissingError{Locator: unreadExplicit(p, typed, opt.AnalysisRoot, given), Typed: typed}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", unreadExplicit(p, typed, opt.AnalysisRoot, given), err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not a configuration",
			unreadExplicit(p, typed, opt.AnalysisRoot, given))
	}
	real, err := evalSymlinks(p)
	if err != nil {
		// The resolution has just failed, so the name is judged by the
		// cleaned path, not by a second attempt that could disagree.
		return nil, fmt.Errorf("%s: %w", unresolvedLocator(filepath.Clean(p), typed, opt.AnalysisRoot, given), err)
	}
	return &resolved{
		real:    real,
		sources: []model.ConfigSource{{Kind: "explicit"}},
		typed:   typed,
	}, nil
}

// unreadExplicit names an explicit configuration that explicitCandidate could
// not accept, before anything was read (§4.6). Where its full path resolves,
// which side of the analysis root it is on is judged by where it resolves to,
// as describe judges a resolved file. Where it does not fully resolve, it is
// judged by the cleaned path: a relative argument is joined to the directory
// the analysis root resolves to, as explicitCandidate joins it
// (unresolvedLocator). A link
// inside the root to an existing directory outside it therefore names that
// directory by the file name typed, and a missing file under such a link by
// its relative path.
func unreadExplicit(p, typed, analysisRoot, given string) string {
	if real, err := evalSymlinks(p); err == nil {
		return explicitLocator(real, typed, analysisRoot)
	}
	return unresolvedLocator(filepath.Clean(p), typed, analysisRoot, given)
}

// unresolvedLocator names an explicit configuration whose path does not fully
// resolve. A relative argument has already been joined to the directory the
// analysis root resolves to. The cleaned path is inside the analysis root when
// it lies under either spelling of it: that directory, or the root as given,
// which an absolute argument typed through a symlinked spelling of the root
// lies under (/tmp for /private/tmp on macOS, a linked checkout). It is named
// relative to the spelling that contains it, and a path under both spellings
// is named relative to the directory the analysis root resolves to. Under
// neither spelling it is outside, whatever third spelling would reach the
// root, and is named by the file name typed.
func unresolvedLocator(at, typed, analysisRoot, given string) string {
	if _, ok := relInside(at, analysisRoot); !ok {
		if rel, ok := relInside(at, given); ok {
			return "--config:" + rel
		}
	}
	return explicitLocator(at, typed, analysisRoot)
}

// explicitLocator is describe's name for an explicit configuration with no
// digest: inside the analysis root its relative path, outside it the file
// name typed after --config and a space.
func explicitLocator(at, typed, analysisRoot string) string {
	if rel, ok := relInside(at, analysisRoot); ok {
		return "--config:" + rel
	}
	return "--config " + typed
}

// load reads the file once, so the digest and the parse share bytes and it
// cannot change between being hashed and being parsed.
func load(r resolved, analysisRoot string) (*model.ConfigRef, error) {
	data, err := readFile(r.real)
	if err != nil {
		// When the read fails, an explicit file outside the analysis root is
		// named by the file name typed, then the read error without its path.
		// A failed stat or resolution in explicitCandidate keeps it whole.
		var pe *os.PathError
		if outsideExplicit(r, analysisRoot) && errors.As(err, &pe) {
			err = pe.Err
		}
		return nil, fmt.Errorf("%s: %w", describe(r, analysisRoot, ""), err)
	}
	sum := sha256.Sum256(data)
	digest := hex.EncodeToString(sum[:])

	rules, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", describe(r, analysisRoot, digest), err)
	}

	ref := &model.ConfigRef{
		Sources:       orderSources(r.sources),
		Digest:        digest,
		DeclaredRules: rules,
	}
	if rel, ok := insideRoot(r, analysisRoot); ok {
		ref.Path = rel
	}
	return ref, nil
}

// orderSources fixes the order so the record is deterministic.
func orderSources(in []model.ConfigSource) []model.ConfigSource {
	rank := map[string]int{"workspace": 0, "module": 1, "explicit": 2}
	out := append([]model.ConfigSource(nil), in...)
	sort.SliceStable(out, func(i, j int) bool {
		if rank[out[i].Kind] != rank[out[j].Kind] {
			return rank[out[i].Kind] < rank[out[j].Kind]
		}
		return out[i].Owner < out[j].Owner
	})
	return out
}

func indexOfFile(rs []resolved, real string) int {
	for i, r := range rs {
		if sameFile(r.real, real) {
			return i
		}
	}
	return -1
}

func sameFile(a, b string) bool { return a == b }

func within(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func locator(c Candidate, analysisRoot string) string {
	switch c.Kind {
	case "workspace":
		return "workspace:" + FileName
	case "module":
		return "module:" + string(c.Owner) + ":" + FileName
	default:
		return "--config"
	}
}

func locators(rs []resolved, analysisRoot string) []string {
	var out []string
	for _, r := range rs {
		// Nothing has been read on this path, and nothing is: a conflict is
		// reported before either file is opened.
		out = append(out, describe(r, analysisRoot, ""))
	}
	sort.Strings(out)
	return out
}

// describe names a configuration by locator, never by directory (§4.6).
//
// digest is the full sha256 of the bytes read, the digest §4.6 defines, or
// empty when the file has not been read. An explicit file outside the analysis
// root is named by that digest once it has been read; before, or when it
// cannot be read, there is no digest to name it by, and it is named by the
// file name typed after --config, with a space, so that it does not read as
// a path relative to the analysis root. Inside the root, and for discovered
// files, the locator does not depend on whether the file was read.
func describe(r resolved, analysisRoot, digest string) string {
	s := orderSources(r.sources)
	if len(s) == 0 {
		return "configuration"
	}
	switch s[0].Kind {
	case "workspace":
		return "workspace:" + FileName
	case "module":
		return "module:" + string(s[0].Owner) + ":" + FileName
	default:
		if rel, ok := insideRoot(r, analysisRoot); ok {
			return "--config:" + rel
		}
		if digest != "" {
			return "--config:" + digest
		}
		return "--config " + r.typed
	}
}

// insideRoot gives the slash-separated path of r relative to the analysis
// root, when r is inside it. The recorded path and the locator both read it,
// so the two cannot disagree about which side of the root a file is on.
func insideRoot(r resolved, analysisRoot string) (string, bool) {
	return relInside(r.real, analysisRoot)
}

// relInside gives the slash-separated path of path relative to the analysis
// root, when path is inside it. insideRoot and explicitLocator both read it.
func relInside(path, analysisRoot string) (string, bool) {
	rel, err := filepath.Rel(analysisRoot, path)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel), true
	}
	return "", false
}

// outsideExplicit reports whether r is named as an explicit configuration
// outside the analysis root: its first source is --config and it is not
// inside the root.
func outsideExplicit(r resolved, analysisRoot string) bool {
	s := orderSources(r.sources)
	if len(s) == 0 || s[0].Kind != "explicit" {
		return false
	}
	_, inside := insideRoot(r, analysisRoot)
	return !inside
}

// parse validates what is a property of the file: that it is JSON in the shape
// of §4.6 and nothing else, and that every pattern is well formed.
//
// It does not report that a pattern matched nothing or that two patterns
// overlap. Those are properties of the graph, which discovery has not looked
// at; they belong to classification.
func parse(data []byte) ([]model.OwnershipRule, error) {
	firstParty, external, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("not a valid configuration: %w", err)
	}

	// Never nil: a configuration that declares nothing is still a
	// configuration, and the record must say so rather than serialise null.
	rules := []model.OwnershipRule{}
	seen := map[string]string{}
	for _, group := range []struct {
		class    string
		patterns []string
	}{{"first_party", firstParty}, {"external", external}} {
		for _, p := range group.patterns {
			if err := validPattern(p); err != nil {
				return nil, err
			}
			// Two shapes, and they are not the same defect. Within one class a
			// repeated pattern is a duplicate and says nothing new. Across the
			// classes it is a contradiction: the file asserts two answers for
			// one module. Reporting both as "appears under both first_party and
			// first_party" described a contradiction the file did not contain.
			if prev, dup := seen[p]; dup {
				if prev == group.class {
					return nil, fmt.Errorf(
						"pattern %q is declared twice under %s; a repeated pattern asserts nothing new",
						p, group.class)
				}
				return nil, fmt.Errorf(
					"pattern %q appears under both %s and %s; the file contradicts itself",
					p, prev, group.class)
			}
			seen[p] = group.class
			rules = append(rules, model.OwnershipRule{Class: group.class, Pattern: p})
		}
	}
	return rules, nil
}

// escapes matches each escape of a JSON text in turn: a surrogate pair whole, a
// high surrogate's escape immediately followed by a low one's; a surrogate's
// escape that is in no such pair, which alone is six bytes long; and of any other
// escape the first two bytes. A pair is in one string, since a quote parts two.
var escapes = regexp.MustCompile(`\\(?:u[dD][89abAB][0-9a-fA-F]{2}\\u[dD][c-fC-F][0-9a-fA-F]{2}|u[dD][89a-fA-F][0-9a-fA-F]{2}|.)`)

// decode reads the two lists of a configuration, whose shape is §4.6's exactly:
// one object with the key ownership, that key's object with the keys
// first_party and external, and a list of strings for each. Any key may be
// absent. None may be spelled another way, or appear twice in its object, and
// null is no object, list or string.
//
// The library decides only what is JSON: that the file is one value with
// nothing but whitespace around it, where each token ends, and what an escape
// stands for. Decoding into a struct would leave it the schema too, and it is
// looser there: it matches a key whatever its case, reads null as an absent
// value, lets a repeated list replace the first, and puts U+FFFD in place of a
// byte that is not UTF-8 or an escape that is not a character. How it matches
// keys may also change between Go releases.
func decode(data []byte) (firstParty, external []string, err error) {
	if !utf8.Valid(data) {
		return nil, nil, errors.New("the file is not valid UTF-8")
	}
	var value json.RawMessage
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, nil, err
	}
	for _, e := range escapes.FindAll(data, -1) {
		if len(e) == len(`\ud800`) {
			return nil, nil, fmt.Errorf("the escape %s is not part of a surrogate pair, which is a high-surrogate "+
				"escape immediately followed by a low-surrogate escape in the same string", e)
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber() // so that a number of any size is only a number
	err = readObject(dec, "the document", map[string]func() error{
		"ownership": func() error {
			return readObject(dec, "ownership", map[string]func() error{
				"first_party": func() error { return readStrings(dec, "first_party", &firstParty) },
				"external":    func() error { return readStrings(dec, "external", &external) },
			})
		},
	})
	return firstParty, external, err
}

// readObject reads the object that comes next, called what in an error. Each
// of its keys must be one of keys, compared exactly after its escapes are
// decoded, and appear once; the function there reads the key's value.
func readObject(dec *json.Decoder, what string, keys map[string]func() error) error {
	if err := readOpen(dec, what, '{'); err != nil {
		return err
	}
	seen := map[string]bool{}
	for dec.More() {
		next, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := next.(string)
		read, known := keys[key]
		if !known {
			names := make([]string, 0, len(keys))
			for name := range keys {
				names = append(names, name)
			}
			sort.Strings(names)
			return fmt.Errorf("%s holds the key %q; it may hold only %s, spelled exactly so",
				what, key, strings.Join(names, " and "))
		}
		if seen[key] {
			return fmt.Errorf("%s holds the key %q twice", what, key)
		}
		seen[key] = true
		if err := read(); err != nil {
			return err
		}
	}
	_, err := dec.Token() // the closing brace
	return err
}

// readStrings reads the list of strings that comes next, called what in an
// error, into out.
func readStrings(dec *json.Decoder, what string, out *[]string) error {
	if err := readOpen(dec, what, '['); err != nil {
		return err
	}
	for dec.More() {
		next, err := dec.Token()
		if err != nil {
			return err
		}
		s, ok := next.(string)
		if !ok {
			return fmt.Errorf("%s holds %s where a string is expected", what, kindOf(next))
		}
		*out = append(*out, s)
	}
	_, err := dec.Token() // the closing bracket
	return err
}

// readOpen reads the opening of the object or the list that what must be.
func readOpen(dec *json.Decoder, what string, open json.Delim) error {
	next, err := dec.Token()
	if err != nil {
		return err
	}
	if next != open {
		return fmt.Errorf("%s is %s, not %s", what, kindOf(next), kindOf(open))
	}
	return nil
}

// kindOf is what an error calls the value that a token is or begins.
func kindOf(t json.Token) string {
	switch t {
	case nil:
		return "null"
	case json.Delim('{'):
		return "an object"
	case json.Delim('['):
		return "a list"
	}
	switch t.(type) {
	case string:
		return "a string"
	case bool:
		return "a boolean"
	}
	return "a number"
}

// validPattern enforces the language of §4.6: an exact module path, or a
// terminal prefix with one trailing /*. Deliberately minimal, because a broad
// or accidental match removes third-party surface.
func validPattern(p string) error {
	if p == "" {
		return errors.New("empty ownership pattern")
	}
	star := strings.Count(p, "*")
	if star == 0 {
		return nil
	}
	if star > 1 || !strings.HasSuffix(p, "/*") {
		return fmt.Errorf(
			"malformed ownership pattern %q: `*` is permitted only as a final "+
				"path element, as in example.com/org/*", p)
	}
	return nil
}
