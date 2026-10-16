package main

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// Options are the owner's paths and expectations for one invocation.
type Options struct {
	Store         string
	Checkouts     string
	Cache         string
	Depmag        string
	Scopecheck    string
	ToolsCommit   string
	Docker        string
	DockerContext string
	Manifest      string
}

// Session is one runner invocation. Everything it does is recorded under
// sessions/<name>.
type Session struct {
	Store          Store
	Dir, Name      string
	M              *Manifest
	ManifestSHA256 string
	Exec           Executor
	Opt            Options
	// Depmag and Scopecheck are the verified identities of the archived
	// copies the session runs, never the owner's originals.
	Depmag, Scopecheck ToolIdentity
	Log                io.Writer
}

// ToolIdentity is an executable's bytes and build identity.
type ToolIdentity struct {
	Path      string `json:"archived_path"`
	SHA256    string `json:"sha256"`
	MainPath  string `json:"main_path"`
	GoVersion string `json:"go_version"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	Revision  string `json:"vcs_revision"`
	Modified  string `json:"vcs_modified"`
}

// identify reads an executable's bytes and build information.
func identify(name string) (ToolIdentity, error) {
	sum, err := fileSHA256(name)
	if err != nil {
		return ToolIdentity{}, err
	}
	bi, err := buildinfo.ReadFile(name)
	if err != nil {
		return ToolIdentity{}, fmt.Errorf("%s: no Go build information: %v", name, err)
	}
	return identityOf(name, sum, bi), nil
}

func identityOf(name, sum string, bi *debug.BuildInfo) ToolIdentity {
	id := ToolIdentity{Path: name, SHA256: sum, MainPath: bi.Path, GoVersion: bi.GoVersion}
	for _, s := range bi.Settings {
		switch s.Key {
		case "GOOS":
			id.GOOS = s.Value
		case "GOARCH":
			id.GOARCH = s.Value
		case "vcs.revision":
			id.Revision = s.Value
		case "vcs.modified":
			id.Modified = s.Value
		}
	}
	return id
}

// checkTool refuses an executable not built, unmodified, from the stated
// commit of the stated main package for the stated platform ("" for any).
func checkTool(id ToolIdentity, mainPath, platform, commit string) error {
	switch {
	case id.MainPath != mainPath:
		return fmt.Errorf("%s is built from %q, not %s", id.Path, id.MainPath, mainPath)
	case platform != "" && id.GOOS+"/"+id.GOARCH != platform:
		return fmt.Errorf("%s is built for %s/%s, not %s", id.Path, id.GOOS, id.GOARCH, platform)
	case id.Revision == "":
		return fmt.Errorf("%s carries no vcs.revision; build it from a git checkout", id.Path)
	case id.Revision != commit:
		return fmt.Errorf("%s is built from %s, not the stated commit %s", id.Path, id.Revision, commit)
	case id.Modified != "false":
		return fmt.Errorf("%s was built from a modified tree (vcs.modified=%q)", id.Path, id.Modified)
	}
	return nil
}

// newSession creates the session directory and archives what the session
// runs: the runner's own bytes, the manifest, and each tool it needs, which
// it then runs from the archive.
func newSession(opt Options, ex Executor, stage string, args []string, tools []string, log io.Writer) (*Session, error) {
	if opt.Store == "" {
		return nil, errors.New("-store is required")
	}
	mb := manifestJSON
	if opt.Manifest != "" {
		b, err := os.ReadFile(opt.Manifest)
		if err != nil {
			return nil, err
		}
		mb = b
	}
	m, err := loadManifest(mb)
	if err != nil {
		return nil, err
	}
	st := Store{Root: opt.Store}
	name := fmt.Sprintf("%s-%s-%d", time.Now().UTC().Format("20060102T150405Z"), stage, os.Getpid())
	dir := st.path("sessions", name)
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return nil, err
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Session{Store: st, Dir: dir, Name: name, M: m, ManifestSHA256: sha256Hex(mb), Exec: ex, Opt: opt, Log: log}
	if err := writeNew(filepath.Join(dir, "manifest.json"), mb); err != nil {
		return nil, err
	}
	runner := map[string]any{"stage": stage, "args": args, "started_utc": time.Now().UTC(),
		"manifest_sha256": s.ManifestSHA256, "manifest_source": map[bool]string{true: "embedded", false: opt.Manifest}[opt.Manifest == ""]}
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(exe); err == nil {
			_ = writeNew(filepath.Join(dir, "runner.bin"), b)
			runner["runner_sha256"] = sha256Hex(b)
		}
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		runner["runner_build"] = identityOf("runner.bin", "", bi)
	}
	if err := writeJSON(filepath.Join(dir, "session.json"), runner); err != nil {
		return nil, err
	}
	for _, t := range tools {
		if err := s.archiveTool(t); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// archiveTool copies a tool into the session, verifies the copy's identity
// and keeps the copy's path, so the bytes that run are the bytes archived.
func (s *Session) archiveTool(name string) error {
	var src, mainPath, platform string
	switch name {
	case "depmag":
		src, mainPath, platform = s.Opt.Depmag, "github.com/lucaf/depmag/cmd/depmag", s.M.Platform
	case "scopecheck":
		src, mainPath = s.Opt.Scopecheck, "github.com/lucaf/depmag/internal/scopecheck"
	}
	if src == "" || s.Opt.ToolsCommit == "" {
		return fmt.Errorf("-%s and -tools-commit are required for this stage", name)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	dst := filepath.Join(s.Dir, "tools", name)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := writeNew(dst, b); err != nil {
		return err
	}
	if err := os.Chmod(dst, 0o555); err != nil {
		return err
	}
	id, err := identify(dst)
	if err != nil {
		return err
	}
	if err := writeJSON(dst+".identity.json", id); err != nil {
		return err
	}
	// gate:R4 the archived tool is the unmodified build of the stated commit.
	if err := checkTool(id, mainPath, platform, s.Opt.ToolsCommit); err != nil {
		return err
	}
	if name == "depmag" {
		s.Depmag = id
	} else {
		s.Scopecheck = id
	}
	return nil
}

// recordImage archives `docker image inspect` of the registered image; the
// stage refuses to run a container when it fails.
func (s *Session) recordImage() error {
	r := s.Exec.Run(append(s.dockerBase(), "image", "inspect", s.M.Image))
	_ = writeNew(filepath.Join(s.Dir, "image-inspect.json"), r.Stdout)
	_ = writeNew(filepath.Join(s.Dir, "image-inspect.err"), r.Stderr)
	// gate:R5 the registered image is present before anything runs.
	if r.Exit != 0 {
		return fmt.Errorf("docker image inspect %s exited %d: %s%s", s.M.Image, r.Exit, r.Stderr, r.StartError)
	}
	return nil
}

func (s *Session) dockerBase() []string {
	argv := []string{s.Opt.Docker}
	if s.Opt.DockerContext != "" {
		argv = append(argv, "--context", s.Opt.DockerContext)
	}
	return argv
}

func (s *Session) finish(summary any) error {
	return writeJSON(filepath.Join(s.Dir, "session-end.json"), map[string]any{
		"ended_utc": time.Now().UTC(), "summary": summary})
}

func (s *Session) logf(format string, a ...any) {
	if s.Log != nil {
		fmt.Fprintf(s.Log, format+"\n", a...)
	}
}
