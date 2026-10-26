package buildctx

import (
	"errors"
	"testing"
)

// PENDING-DECISIONS.md O14 and DEFECTS.md D59 at Resolve: the cgo setting is
// --cgo, else a process CGO_ENABLED of exactly 0 or 1, else the Go command's
// selection for the resolved target. CGOFor is asked only when the flags
// change the observed target and nothing else decides, and its answer, not
// the observed one, is the setting. A process value outside 0 and 1 is no
// assertion: it neither decides nor conflicts with a flag.
func TestTheCgoSettingFollowsTheGoCommandForTheResolvedTarget(t *testing.T) {
	for _, c := range []struct {
		name               string
		flags              Flags
		explicit, observed string
		selects            string // CGOFor's answer; "" where it must not be asked
		want, conflict     bool
	}{
		{name: "observed target, no flag", observed: "1", want: true},
		{name: "cross GOOS asks", flags: Flags{GOOS: "linux"}, observed: "1", selects: "0", want: false},
		{name: "cross GOARCH asks", flags: Flags{GOARCH: "amd64"}, observed: "1", selects: "0", want: false},
		{name: "back to native asks", flags: Flags{GOOS: "darwin"}, observed: "0", selects: "1", want: true},
		{name: "--goos equal to the observed target does not ask", flags: Flags{GOOS: "ios"}, observed: "1", want: true},
		{name: "unhonoured value follows the observed selection", explicit: "yes", observed: "1", want: true},
		{name: "unhonoured value, cross target asks", flags: Flags{GOOS: "linux"}, explicit: "yes", observed: "1", selects: "0", want: false},
		{name: "process 1 decides without asking", flags: Flags{GOOS: "linux"}, explicit: "1", observed: "1", want: true},
		{name: "process 0 decides without asking", flags: Flags{GOOS: "linux"}, explicit: "0", observed: "0", want: false},
		{name: "--cgo decides without asking", flags: Flags{GOOS: "linux", CGO: "1"}, observed: "1", want: true},
		{name: "--cgo=1 beside yes", flags: Flags{CGO: "1"}, explicit: "yes", observed: "0", want: true},
		{name: "--cgo=0 beside yes", flags: Flags{CGO: "0"}, explicit: "yes", observed: "1", want: false},
		{name: "--cgo=0 beside true", flags: Flags{CGO: "0"}, explicit: "true", observed: "1", want: false},
		{name: "--cgo=0 beside 01", flags: Flags{CGO: "0"}, explicit: "01", observed: "1", want: false},
		{name: "--cgo=0 beside 1", flags: Flags{CGO: "0"}, explicit: "1", observed: "1", conflict: true},
		{name: "--cgo=1 beside 0", flags: Flags{CGO: "1"}, explicit: "0", observed: "0", conflict: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			asked := 0
			o := Observed{GOOS: "ios", GOARCH: "arm64", CGOEnabled: c.observed, ExplicitCGOEnabled: c.explicit,
				CGOFor: func(goos, goarch string) (string, error) {
					asked++
					if c.selects == "" {
						t.Errorf("CGOFor(%s, %s) asked", goos, goarch)
					}
					return c.selects, nil
				}}
			got, err := Resolve(c.flags, o)
			var conflict *ConflictError
			switch {
			case c.conflict:
				if !errors.As(err, &conflict) || conflict.A != (Source{"--cgo", c.flags.CGO}) || conflict.B != (Source{"environment", c.explicit}) {
					t.Errorf("%v, want a conflict naming both", err)
				}
			case err != nil || got.CGOEnabled != c.want:
				t.Errorf("cgo %v, %v; want %v", got.CGOEnabled, err, c.want)
			}
			if wantAsked := map[bool]int{true: 1, false: 0}[c.selects != ""]; asked != wantAsked {
				t.Errorf("CGOFor asked %d time(s), want %d", asked, wantAsked)
			}
		})
	}
}

// A failed selection for the resolved target is the error Resolve returns.
func TestAFailedCgoSelectionForTheResolvedTargetIsReturned(t *testing.T) {
	failed := errors.New("unsupported GOOS/GOARCH pair plan9/arm64")
	_, err := Resolve(Flags{GOOS: "plan9"}, Observed{GOOS: "darwin", GOARCH: "arm64", CGOEnabled: "1",
		CGOFor: func(string, string) (string, error) { return "", failed }})
	if !errors.Is(err, failed) {
		t.Errorf("%v, want %v", err, failed)
	}
}
