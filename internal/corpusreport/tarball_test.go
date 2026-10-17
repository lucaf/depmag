package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"sort"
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
