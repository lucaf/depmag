// Command corpusownership is the owner's runner for corpus collection under
// §14.4: initial `depmag surface --json` collection of the preflight-passing
// targets, ownership review and configured reruns, admission validation
// against the registration, repository aggregates as diagnostics, and the
// §14.6 target-scoping comparison through the built internal/scopecheck.
//
// The procedure, the owner's commands and the map from each automated gate
// to its authority are in docs/implementation/CORPUS-OWNERSHIP.md.
//
// Like internal/scopecheck it is a program outside the analyzer: it imports
// no analyzer package and reads depmag's documents itself. Build it and run
// the binary; `go run` reports every non-zero status as 1.
//
// The files are not named main.go and main_test.go, for the reason
// internal/scopecheck gives: the records cite cmd/depmag's by bare name.
package main

import (
	"archive/tar"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	exitOK    = 0
	exitFail  = 1 // the stage ran and found failures; see its report
	exitUsage = 2 // the stage could not run
)

func main() { os.Exit(run(os.Args[1:], execReal{}, os.Stdout, os.Stderr)) }

const usageText = `usage: corpusownership <stage> [flags]

stages, in order:
  collect     run depmag surface --json for targets (initial, rerun, or -config)
  review      report ownership state and draft assertions a recorded ruling covers
  configure   archive configuration bytes, their SHA-256 and their evidence
  aggregate   run the repository aggregates (diagnostics, never admitted)
  admit       apply the admission gates to every target's latest attempt
  compare     run the built scopecheck on admitted targets and their aggregates
  pack        archive the evidence store and print its SHA-256

Every stage takes -store. See docs/implementation/CORPUS-OWNERSHIP.md.
`

func run(args []string, ex Executor, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return exitUsage
	}
	stage := args[0]
	var opt Options
	var targets, repos, config, reason, acq, cfgFile, evFile, exclusions, out, repo string
	fs := flag.NewFlagSet("corpusownership "+stage, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opt.Store, "store", "", "evidence store directory (append-only)")
	fs.StringVar(&opt.Manifest, "manifest", "", "manifest file instead of the embedded one (tests only)")
	needs := map[string][]string{
		"collect":   {"docker", "depmag"},
		"aggregate": {"docker", "depmag"},
		"review":    {"checkouts"},
		"configure": {"checkouts"},
		"admit":     {"commit"},
		"compare":   {"commit", "scopecheck"},
		"pack":      {},
	}
	need, known := needs[stage]
	if !known {
		fmt.Fprintf(stderr, "corpusownership: unknown stage %q\n", stage)
		fmt.Fprint(stderr, usageText)
		return exitUsage
	}
	has := map[string]bool{}
	for _, n := range need {
		has[n] = true
	}
	if has["docker"] {
		has["checkouts"], has["commit"] = true, true
		fs.StringVar(&opt.Cache, "cache", "", "module cache directory, mounted writable as in the preflight")
		fs.StringVar(&opt.Docker, "docker", "docker", "docker client")
		fs.StringVar(&opt.DockerContext, "docker-context", "", "docker context, e.g. colima")
		fs.StringVar(&reason, "reason", "", "why a later attempt is made; required when earlier attempts exist")
		fs.StringVar(&config, "config", "none", "SHA-256 of an archived configuration to mount, or none")
	}
	if has["depmag"] {
		fs.StringVar(&opt.Depmag, "depmag", "", "depmag built for the container platform")
	}
	if has["scopecheck"] {
		fs.StringVar(&opt.Scopecheck, "scopecheck", "", "scopecheck built for this host")
	}
	if has["checkouts"] {
		fs.StringVar(&opt.Checkouts, "checkouts", "", "directory of the pinned source checkouts")
	}
	if has["commit"] {
		fs.StringVar(&opt.ToolsCommit, "tools-commit", "", "the DepMag commit the tools were built from")
	}
	switch stage {
	case "collect", "compare":
		fs.StringVar(&targets, "targets", "all", "all, or comma-separated target IDs")
	case "aggregate":
		fs.StringVar(&repos, "repos", "all", "all, or comma-separated repositories")
		fs.StringVar(&acq, "acquisition-evidence", "", "the owner's acquisition evidence for a rerun after a cache gap")
	case "configure":
		fs.StringVar(&repo, "repo", "", "repository the configuration is for")
		fs.StringVar(&cfgFile, "file", "", "configuration file")
		fs.StringVar(&evFile, "evidence", "", "evidence file")
	case "admit":
		fs.StringVar(&exclusions, "exclusions", "", "the owner's final exclusions file")
	case "pack":
		fs.StringVar(&out, "out", "", "archive file to create")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return exitUsage
	}
	// Paths are made absolute once: docker -v needs them so, and the pack
	// containment check compares them.
	for _, p := range []*string{&opt.Store, &opt.Checkouts, &opt.Cache, &out} {
		if *p != "" {
			abs, err := filepath.Abs(*p)
			if err != nil {
				fmt.Fprintln(stderr, "corpusownership:", err)
				return exitUsage
			}
			*p = abs
		}
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "corpusownership: unexpected arguments %q\n", fs.Args())
		return exitUsage
	}
	if stage == "pack" {
		return pack(opt.Store, out, stdout, stderr)
	}
	var tools []string
	if has["depmag"] {
		tools = append(tools, "depmag")
	}
	if has["scopecheck"] {
		tools = append(tools, "scopecheck")
	}
	if has["docker"] && (opt.Checkouts == "" || opt.Cache == "") {
		fmt.Fprintln(stderr, "corpusownership: -checkouts and -cache are required")
		return exitUsage
	}
	if has["commit"] && opt.ToolsCommit == "" {
		fmt.Fprintln(stderr, "corpusownership: -tools-commit is required")
		return exitUsage
	}
	s, err := newSession(opt, ex, stage, args[1:], tools, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "corpusownership:", err)
		return exitUsage
	}
	fmt.Fprintln(stdout, "session\t"+s.Name)
	summary, code, err := s.stage(stage, targets, repos, config, reason, acq, repo, cfgFile, evFile, exclusions, stdout)
	if ferr := s.finish(map[string]any{"result": summary, "error": errString(err)}); ferr != nil && err == nil {
		err = ferr
	}
	if err != nil {
		fmt.Fprintln(stderr, "corpusownership:", err)
		return exitUsage
	}
	return code
}

func (s *Session) stage(stage, targets, repos, config, reason, acq, repo, cfgFile, evFile, exclusions string, out io.Writer) (any, int, error) {
	switch stage {
	case "collect":
		ts, err := s.selectTargets(targets)
		if err != nil {
			return nil, 0, err
		}
		as, err := s.collect(ts, config, reason)
		code := exitOK
		for _, a := range as {
			fmt.Fprintf(out, "%s\t%s\texit=%d\t%s\t%s\n", a.ID, a.Purpose, a.Exit, a.Outcome, a.ConfigDigestCheck)
			if a.Outcome != "document" || !strings.HasPrefix(a.ConfigDigestCheck, "ok") {
				code = exitFail
			}
		}
		return ids(as), code, err
	case "aggregate":
		as, err := s.aggregate(s.aggregateRepos(repos), config, reason, acq)
		code := exitOK
		for _, a := range as {
			fmt.Fprintf(out, "%s\texit=%d\t%s\t%s\t%s\n", a.ID, a.Exit, a.Outcome, a.Acquisition, strings.Join(a.CacheGapModules, ","))
			if a.Outcome != "document" {
				code = exitFail
			}
		}
		return ids(as), code, err
	case "review":
		items, drafts, err := s.review()
		for _, it := range items {
			fmt.Fprintf(out, "%s\t%s\tboundaries=%s\n", it.Subject, it.Attempt, strings.Join(it.Boundaries, ","))
		}
		for _, d := range drafts {
			fmt.Fprintf(out, "draft\t%s\t%s\t%s\n", d.Repository, d.Config, d.Evidence)
		}
		return len(items), exitOK, err
	case "configure":
		rec, err := s.configure(repo, cfgFile, evFile)
		if err != nil {
			return nil, 0, err
		}
		fmt.Fprintf(out, "archived\t%s\t%s\t%s\n", rec.Repository, rec.SHA256, rec.Origin)
		return rec.SHA256, exitOK, nil
	case "admit":
		ads, err := s.admit(exclusions)
		if err != nil {
			return nil, 0, err
		}
		counts := map[string]int{}
		for _, a := range ads {
			counts[a.Status]++
			fmt.Fprintf(out, "%s\t%s\t%s\n", a.Target, a.Attempt, a.Status)
		}
		return counts, exitOK, nil
	case "compare":
		ts, err := s.selectTargets(targets)
		if err != nil {
			return nil, 0, err
		}
		cs, err := s.compare(ts)
		for _, c := range cs {
			fmt.Fprintf(out, "%s\t%s\t%s\n", c.Target, c.Outcome, c.Ratio)
		}
		return len(cs), exitOK, err
	}
	return nil, 0, fmt.Errorf("unknown stage %q", stage)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func mkdirAll(dir string) error { return os.MkdirAll(dir, 0o755) }

// pack writes the evidence store as one gzip-compressed tar, refusing to
// overwrite, and prints the archive's SHA-256, which identifies it.
func pack(store, out string, stdout, stderr io.Writer) int {
	if store == "" || out == "" {
		fmt.Fprintln(stderr, "corpusownership: pack needs -store and -out")
		return exitUsage
	}
	// Cleaned here, not only by the caller: withinByIdentity walks the
	// path's parents, and an uncleaned `link/..` names a different directory
	// textually than it does to the kernel.
	store, out = filepath.Clean(store), filepath.Clean(out)
	// The store is a directory: WalkDir would archive a regular file given
	// as -store, and print its digest as the evidence's.
	if fi, err := os.Stat(store); err != nil || !fi.IsDir() {
		fmt.Fprintln(stderr, "corpusownership: -store is not a directory:", store)
		return exitUsage
	}
	// gate:R15 the archive is new and outside the store it archives.
	if withinByIdentity(store, out) {
		fmt.Fprintln(stderr, "corpusownership: the archive may not be written inside the store it archives")
		return exitUsage
	}
	if _, err := os.Lstat(out + ".sha256"); err == nil {
		fmt.Fprintln(stderr, "corpusownership:", out+".sha256", "already exists")
		return exitUsage
	}
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o444)
	if err != nil {
		fmt.Fprintln(stderr, "corpusownership:", err)
		return exitUsage
	}
	err = writeTar(f, store)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		// The partial archive is this invocation's own; it is not evidence.
		os.Remove(out)
		fmt.Fprintln(stderr, "corpusownership:", err)
		return exitUsage
	}
	sum, err := fileSHA256(out)
	if err != nil {
		fmt.Fprintln(stderr, "corpusownership:", err)
		return exitUsage
	}
	if err := writeNew(out+".sha256", []byte(sum+"  "+filepath.Base(out)+"\n")); err != nil {
		fmt.Fprintln(stderr, "corpusownership:", err)
		return exitUsage
	}
	fmt.Fprintf(stdout, "%s  %s\n", sum, out)
	return exitOK
}

// withinByIdentity reports whether out, or a directory above it, is the store
// itself, compared by file identity so that a symbolic link or a case-folded
// spelling of the store's path is caught as well as its literal path. The
// path is walked after resolving the links of its deepest existing ancestor,
// so a link into a directory below the store is caught too.
func withinByIdentity(store, out string) bool {
	si, err := os.Stat(store)
	if err != nil {
		return false
	}
	existing, rest := out, ""
	for {
		if _, err := os.Lstat(existing); err == nil || filepath.Dir(existing) == existing {
			break
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = filepath.Dir(existing)
	}
	if r, err := filepath.EvalSymlinks(existing); err == nil {
		out = filepath.Join(r, rest)
	}
	for d := out; ; d = filepath.Dir(d) {
		if di, err := os.Stat(d); err == nil && os.SameFile(si, di) {
			return true
		}
		if filepath.Dir(d) == d {
			return false
		}
	}
}

func writeTar(w io.Writer, store string) error {
	zw := gzip.NewWriter(w)
	tw := tar.NewWriter(zw)
	base := filepath.Base(filepath.Clean(store))
	err := filepath.WalkDir(store, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return fmt.Errorf("%s is neither a file nor a directory", p)
		}
		rel, err := filepath.Rel(store, p)
		if err != nil {
			return err
		}
		h, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(filepath.Join(base, rel))
		h.ModTime = info.ModTime().UTC().Truncate(time.Second)
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return zw.Close()
}
