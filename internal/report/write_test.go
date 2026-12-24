package report

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

// countingWriter counts its Write calls, and reports short fewer bytes than
// each was given, and no error.
type countingWriter struct {
	short, calls int
	got          bytes.Buffer
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.calls++
	w.got.Write(p[:len(p)-w.short])
	return len(p) - w.short, nil
}

// §6.1: a result is written in full when standard output accepted every byte.
// A writer that takes fewer and reports no error did not, and nothing more is
// written to it; one that takes them all is the nearest counterexample. No
// *os.File gives such a count, so no run of the program shows this.
func TestAShortWriteWithoutAnErrorIsAnError(t *testing.T) {
	const result = "a result\n"
	for _, c := range []struct {
		short int
		want  error
	}{{1, io.ErrShortWrite}, {len(result), io.ErrShortWrite}, {0, nil}} {
		w := &countingWriter{short: c.short}
		if err := writeResult(w, []byte(result)); !errors.Is(err, c.want) {
			t.Errorf("%d bytes not taken: error %v, want %v", c.short, err, c.want)
		}
		if want := result[:len(result)-c.short]; w.got.String() != want {
			t.Errorf("%d bytes not taken: written %q, want %q", c.short, w.got.String(), want)
		}
		if w.calls != 1 {
			t.Errorf("%d bytes not taken: %d Write calls, want exactly 1", c.short, w.calls)
		}
	}
}
