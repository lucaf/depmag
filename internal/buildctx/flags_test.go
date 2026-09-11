package buildctx

import (
	"reflect"
	"testing"
)

// TestFlagsRoundTrip: Context.Flags is the inverse of Resolve's flag half.
// Resolving the flags it returns, against the same environment, yields the
// same context - which is what lets a command the tool prints reproduce the
// context of the result it was printed in.
//
// The GOFLAGS case is resolved a second time WITHOUT GOFLAGS: tags that came
// from the environment are carried explicitly, so the printed command does
// not depend on the environment still supplying them.
func TestFlagsRoundTrip(t *testing.T) {
	base := Observed{GOOS: "darwin", GOARCH: "arm64", CGOEnabled: "1"}
	for _, c := range []struct {
		name string
		f    Flags
		o    func(Observed) Observed
	}{
		{"defaults", Flags{}, func(o Observed) Observed { return o }},
		{"every flag", Flags{GOOS: "linux", GOARCH: "amd64", CGO: "0", Tags: "b,a", Tests: "include"},
			func(o Observed) Observed { return o }},
		{"explicit environment", Flags{}, func(o Observed) Observed {
			o.ExplicitGOOS, o.GOOS, o.ExplicitCGOEnabled, o.CGOEnabled = "windows", "windows", "0", "0"
			return o
		}},
		{"vendored", Flags{Tests: "only"}, func(o Observed) Observed { o.VendorPresent = true; return o }},
		{"GOFLAGS tags", Flags{}, func(o Observed) Observed { o.GOFLAGS = "-tags=gated -v"; return o }},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := c.o(base)
			first, err := Resolve(c.f, o)
			if err != nil {
				t.Fatal(err)
			}
			again, err := Resolve(first.Flags(), o)
			if err != nil {
				t.Fatalf("the context's own flags conflict with the environment it came from: %v", err)
			}
			if !reflect.DeepEqual(first, again) {
				t.Errorf("round trip changed the context:\n first %+v\n again %+v", first, again)
			}
			if o.GOFLAGS != "" {
				o.GOFLAGS = ""
				bare, err := Resolve(first.Flags(), o)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(first, bare) {
					t.Errorf("tags from GOFLAGS are not carried by the flags:\n first %+v\n bare  %+v", first, bare)
				}
			}
		})
	}
}
