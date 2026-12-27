//go:build unix

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A file in the working directory is read for the hint only if it is a regular
// one: a pipe would hold the run until something wrote to it.
func TestAPipeInTheWorkingDirectoryIsNotReadForTheHint(t *testing.T) {
	root := configured(t)
	pipe := filepath.Join(root, "cmd", "v", "c.json")
	if err := syscall.Mkfifo(pipe, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Dir(pipe))
	var got int
	var out, stderr string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got, out, stderr = drRuns([]string{"surface", "--config", "c.json", "."})
	}()
	select {
	case <-done:
	case <-time.After(time.Minute):
		// Opened both ways and closed, the pipe lets the reader go.
		if f, err := os.OpenFile(pipe, os.O_RDWR, 0); err == nil {
			f.Close()
		}
		t.Fatal("the run waits for the pipe")
	}
	if want := "depmag: --config:c.json: no such file\n"; got != exitError || out != "" || stderr != want {
		t.Errorf("exit %d, stdout %q, stderr\n%s\nwant exit %d, no output, and\n%s", got, out, stderr, exitError, want)
	}
}
