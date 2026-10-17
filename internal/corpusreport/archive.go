package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Evidence is the archived evidence store, read from the archive after its
// digest is verified over the whole file, and never extracted. Paths are store-relative: the archive's one
// top-level directory, the store, is stripped.
//
// Reused from candidate/corpus-report at e6793a69 after inspection
// (CORPUS-REPORT-PLAN.md §5, row C6); the layout reader is what that
// branch's reviews required kept tested.
type Evidence struct {
	// SHA256 is the archive's own digest, computed over the bytes read.
	SHA256 string
	// Top is the archive's top-level directory, the store's base name.
	Top string
	// Files holds every regular file's bytes except the executables and the
	// surface documents, which are kept only as their digest and their
	// parse.
	Files map[string][]byte
	// Digest is every regular file's SHA-256.
	Digest map[string]string
	// Docs is each attempt's or aggregate's stdout parsed as a surface
	// document; DocErr says why one did not parse.
	Docs   map[string]*Doc
	DocErr map[string]error
	// Dirs is every directory the archive lists.
	Dirs map[string]bool
}

// readArchive verifies the archive's digest over the whole file before
// parsing any of it, then reads it. Nothing is written anywhere.
func readArchive(name, want string) (*Evidence, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, refuse("archive", "open", "%v", err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, refuse("archive", "read", "%v", err)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if sum != want {
		return nil, refuse("archive", "digest", "archive SHA-256 is %s, expected %s", sum, want)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, refuse("archive", "read", "%v", err)
	}
	ev, err := readStore(f)
	if err != nil {
		return nil, err
	}
	ev.SHA256 = sum
	return ev, nil
}

// readStore reads a gzipped tar of one evidence store.
func readStore(r io.Reader) (*Evidence, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, refuse("archive", "gzip", "%v", err)
	}
	tr := tar.NewReader(gz)
	ev := &Evidence{Files: map[string][]byte{}, Digest: map[string]string{}, Docs: map[string]*Doc{},
		DocErr: map[string]error{}, Dirs: map[string]bool{}}
	// under is every path some member already listed lies beneath, so that
	// a file is refused wherever a directory is implied, in either order.
	under := map[string]bool{}
	fileAbove := func(rel string) string {
		for d := path.Dir(rel); d != "." && d != "/"; d = path.Dir(d) {
			if _, isFile := ev.Digest[d]; isFile {
				return d
			}
		}
		return ""
	}
	note := func(rel string) {
		for d := path.Dir(rel); d != "." && d != "/"; d = path.Dir(d) {
			under[d] = true
		}
	}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, refuse("archive", "tar", "%v", err)
		}
		if !utf8.ValidString(hdr.Name) || strings.IndexFunc(hdr.Name, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
			return nil, refuse("archive", "name-bytes", "archive member %q has a name the runner never writes", hdr.Name)
		}
		if path.IsAbs(hdr.Name) {
			return nil, refuse("archive", "absolute", "archive member %q is an absolute path", hdr.Name)
		}
		for _, elem := range strings.Split(strings.TrimSuffix(hdr.Name, "/"), "/") {
			if elem == ".." {
				return nil, refuse("archive", "parent", "archive member %q has a parent-directory element", hdr.Name)
			}
			if elem == "" || elem == "." {
				return nil, refuse("archive", "empty-element", "archive member %q has an empty or self element", hdr.Name)
			}
		}
		clean := path.Clean(hdr.Name)
		top, rel, _ := strings.Cut(clean, "/")
		if ev.Top == "" {
			ev.Top = top
		}
		if top != ev.Top {
			return nil, refuse("archive", "two-tops", "archive has two top-level directories, %s and %s", ev.Top, top)
		}
		if hdr.Typeflag == tar.TypeDir {
			if ev.Dirs[rel] {
				return nil, refuse("archive", "duplicate", "archive lists directory %s twice", rel)
			}
			if _, isFile := ev.Digest[rel]; isFile {
				return nil, refuse("archive", "file-and-directory", "archive lists %s as a file and as a directory", rel)
			}
			if d := fileAbove(rel); d != "" {
				return nil, refuse("archive", "file-and-directory", "archive lists %s as a file and as a directory", d)
			}
			ev.Dirs[rel] = true
			note(rel)
			continue
		}
		// The store is written by the runner as directories and files; a
		// link or device in it is not something it wrote.
		if hdr.Typeflag != tar.TypeReg {
			return nil, refuse("archive", "not-regular", "archive member %q is not a regular file or directory", hdr.Name)
		}
		if rel == "" {
			return nil, refuse("archive", "top-file", "archive member %q is a file at the top, not under the store", hdr.Name)
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, refuse("archive", "read", "%v", err)
		}
		sum := sha256.Sum256(b)
		if _, dup := ev.Digest[rel]; dup {
			return nil, refuse("archive", "duplicate", "archive lists %s twice", rel)
		}
		if ev.Dirs[rel] || under[rel] {
			return nil, refuse("archive", "file-and-directory", "archive lists %s as a file and as a directory", rel)
		}
		if d := fileAbove(rel); d != "" {
			return nil, refuse("archive", "file-and-directory", "archive lists %s as a file and as a directory", d)
		}
		ev.Digest[rel] = hex.EncodeToString(sum[:])
		note(rel)
		switch {
		case isDocument(rel):
			if !utf8.Valid(b) {
				return nil, refuse("archive", "utf8", "archive member %s holds bytes that are not UTF-8", rel)
			}
			d, err := parseDoc(b)
			if err != nil {
				ev.DocErr[rel] = err
			} else {
				ev.Docs[rel] = d
			}
		case path.Base(rel) == "runner.bin" || path.Dir(rel) != "." && path.Base(path.Dir(rel)) == "tools" && !strings.HasSuffix(rel, ".json"):
			// Executables: their digest is what is checked.
		case notDecoded(rel):
			// Bytes the report keeps and never decodes: a build's standard
			// error and the disposable copy's files are listed by layout
			// (store-layout) and read as nothing else.
			ev.Files[rel] = b
		default:
			// Every other member is a text record the runner wrote; bytes
			// that are not UTF-8 would be silently replaced on decoding.
			if !utf8.Valid(b) {
				return nil, refuse("archive", "utf8", "archive member %s holds bytes that are not UTF-8", rel)
			}
			ev.Files[rel] = b
		}
	}
	if ev.Top == "" {
		return nil, refuse("archive", "empty", "archive is empty")
	}
	return ev, nil
}

// notDecoded is a member the report never reads as text: an attempt's or
// an aggregate's standard error, and the files under its container/.
func notDecoded(rel string) bool {
	parts := strings.Split(rel, "/")
	if len(parts) < 4 || parts[0] != "attempts" && parts[0] != "aggregates" {
		return false
	}
	return len(parts) == 4 && parts[3] == "stderr" || len(parts) == 5 && parts[3] == "container"
}

// isDocument is an attempt's or an aggregate's stdout.
func isDocument(rel string) bool {
	parts := strings.Split(rel, "/")
	return len(parts) == 4 && (parts[0] == "attempts" || parts[0] == "aggregates") && parts[3] == "stdout"
}

// subjects lists the subjects under a kind directory, sorted.
func (ev *Evidence) subjects(kind string) []string {
	set := map[string]bool{}
	for d := range ev.Dirs {
		parts := strings.Split(d, "/")
		if len(parts) >= 2 && parts[0] == kind {
			set[parts[1]] = true
		}
	}
	for f := range ev.Digest {
		parts := strings.Split(f, "/")
		if len(parts) >= 3 && parts[0] == kind {
			set[parts[1]] = true
		}
	}
	return sortedSet(set)
}

// entries lists the names directly under a subject's directory, sorted:
// every name a numbered record directory could have, canonical or not.
func (ev *Evidence) entries(kind, subject string) []string {
	set := map[string]bool{}
	prefix := kind + "/" + subject + "/"
	add := func(p string) {
		if rest, ok := strings.CutPrefix(p, prefix); ok {
			n, _, _ := strings.Cut(rest, "/")
			set[n] = true
		}
	}
	for d := range ev.Dirs {
		add(d)
	}
	for f := range ev.Digest {
		add(f)
	}
	return sortedSet(set)
}

// isDir says whether an entry under a subject is a directory: listed as
// one, or the parent of some member.
func (ev *Evidence) isDir(rel string) bool {
	if ev.Dirs[rel] {
		return true
	}
	prefix := rel + "/"
	for f := range ev.Digest {
		if strings.HasPrefix(f, prefix) {
			return true
		}
	}
	for d := range ev.Dirs {
		if strings.HasPrefix(d, prefix) {
			return true
		}
	}
	return false
}

// recordNumber reads a numbered record directory's name as the runner
// writes it, fmt.Sprintf("%03d", n) for n from 1: decimal digits, at least
// three, with no zero padding beyond three. A longer number is canonical
// when it has no leading zero. It returns the number, or the condition by
// which the name is not one the runner emits.
func recordNumber(name string) (int, string) {
	if name == "" || strings.Trim(name, "0123456789") != "" {
		return 0, "malformed"
	}
	n, err := strconv.Atoi(name)
	if err != nil || n < 1 || fmt.Sprintf("%03d", n) != name {
		return 0, "non-canonical"
	}
	return n, ""
}

// numbered lists a subject's numbered record directories, in order. Only
// names the runner emits are listed; badNumbers reports the others.
func (ev *Evidence) numbered(kind, subject string) []string {
	var ns []int
	for _, name := range ev.entries(kind, subject) {
		if n, cond := recordNumber(name); cond == "" && ev.isDir(kind+"/"+subject+"/"+name) {
			ns = append(ns, n)
		}
	}
	sort.Ints(ns)
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = fmt.Sprintf("%s/%03d", subject, n)
	}
	return out
}

// badNumbers lists the names under a subject's directory that are not
// numbered record directories as the runner emits them, each with its
// condition: malformed, not decimal digits; aliased, digits naming a
// number whose canonical name is also present; non-canonical, any other
// spelling the runner does not write, zero among them; file, a canonical
// name that is a file where a record directory is expected.
func (ev *Evidence) badNumbers(kind, subject string) [][2]string {
	names := ev.entries(kind, subject)
	present := map[string]bool{}
	for _, n := range names {
		present[n] = true
	}
	var out [][2]string
	for _, name := range names {
		_, cond := recordNumber(name)
		if cond == "" {
			if !ev.isDir(kind + "/" + subject + "/" + name) {
				out = append(out, [2]string{name, "file"})
			}
			continue
		}
		if cond == "non-canonical" {
			if n, err := strconv.Atoi(name); err == nil && n >= 1 && present[fmt.Sprintf("%03d", n)] {
				cond = "aliased"
			}
		}
		out = append(out, [2]string{name, cond})
	}
	return out
}

// sessions lists the session directories, in name order. A name carries
// its session's start to the second only, so name order is not start
// order within one second; the sessions block orders by the recorded
// start time (byStart).
func (ev *Evidence) sessions() []string {
	return ev.subjects("sessions")
}

func sortedSet(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
