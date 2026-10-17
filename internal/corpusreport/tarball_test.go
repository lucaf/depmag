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
