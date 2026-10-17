package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"sort"
	"strings"
	"testing"
)

// tarballWithNames writes the fixture's store as an archive, with the named
// members written under other names.
func tarballWithNames(t *testing.T, f *fixture, rename map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	var names []string
	for n := range f.files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b := f.files[n]
		name := "store/" + n
		if r, ok := rename[n]; ok {
			name = r
		}
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o444, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// tarEntry is one extra member written after the store's files: a name
// under the archive's root, its type, and its bytes.
type tarEntry struct {
	name string
	typ  byte
	body []byte
}

// tarballWith writes the store with extra members after its files.
func tarballWith(t *testing.T, f *fixture, extra ...tarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	var names []string
	for n := range f.files {
		names = append(names, n)
	}
	sort.Strings(names)
	write := func(name string, typ byte, b []byte) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o444, Size: int64(len(b)), Typeflag: typ}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range names {
		write("store/"+n, tar.TypeReg, f.files[n])
	}
	for _, e := range extra {
		write(e.name, e.typ, e.body)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// gzipped compresses raw bytes, so that a gzip stream that is not a tar
// can be offered as the archive.
func gzipped(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(b); err != nil {
		t.Fatal(err)
	}
	gz.Close()
	return buf.Bytes()
}

// tarballDuplicate writes the store with one member listed twice.
func tarballDuplicate(t *testing.T, f *fixture, dup string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	var names []string
	for n := range f.files {
		names = append(names, n)
	}
	sort.Strings(names)
	names = append(names, dup)
	for _, n := range names {
		b := f.files[n]
		if err := tw.WriteHeader(&tar.Header{Name: "store/" + n, Mode: 0o444, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// TestStoreLayoutAcceptsWhatTheRunnerWrites: the runner's own layout with
// Rook's disposable-copy files reads with no finding, and bytes the report
// never decodes, an attempt's standard error, need not be UTF-8.
func TestStoreLayoutAcceptsWhatTheRunnerWrites(t *testing.T) {
	f := newFixture()
	for _, n := range []string{"depmag-exit", "generated-go.work.sum", "gosum-after.sha256", "gosum-before.sha256", "integrity-after.sha256", "integrity-before.sha256"} {
		f.files["attempts/alpha-01/001/container/"+n] = []byte("x\n")
	}
	f.files["attempts/alpha-01/001/stderr"] = []byte("go: \xff\n")
	if b := f.build(t); len(b.Findings) != 0 {
		t.Errorf("the runner's layout has findings:\n%s", findingsOf(b))
	}
}

// TestStrayDirectoryIsAFinding (fixture review F8): a directory where the
// runner makes none is reported and never read; one where it does is not.
func TestStrayDirectoryIsAFinding(t *testing.T) {
	f := newFixture()
	for _, c := range []struct {
		dir   string
		stray bool
	}{
		{"store/notes/", true}, {"store/configs/" + fxDigest + "/sub/", true}, {"store/comparisons/alpha-01/001/sub/", true},
		{"store/attempts/beta-02/001/container/", true}, {"store/attempts/alpha-01/001/container/", false}, {"store/sessions/" + sAdmit + "/drafts/", false},
	} {
		tarball := tarballWith(t, f, tarEntry{c.dir, tar.TypeDir, nil})
		ev, err := readStore(bytes.NewReader(tarball))
		if err != nil {
			t.Fatalf("%s: %v", c.dir, err)
		}
		ev.SHA256 = sha256Hex(tarball)
		b, err := build(ev, f.options())
		if err != nil {
			t.Fatalf("%s: %v", c.dir, err)
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(c.dir, "store/"), "/")
		if got := hasFinding(b, "store-layout", "unexpected-directory", rel); got != c.stray {
			t.Errorf("%s: a stray-directory finding %t, want %t:\n%s", c.dir, got, c.stray, findingsOf(b))
		}
	}
}
