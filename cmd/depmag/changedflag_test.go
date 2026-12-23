package main

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// DEFECTS.md D72: -changed in GOFLAGS is a flag of `go env`, DepMag's first
// Go command, and made it print neither GOMOD nor GOWORK, so DepMag said that
// it was not inside a module. It is an entry DepMag does not know: §2.2.1
// drops it and warns of it, wherever it is set and in each form that turns it
// on, and it changes no answer; -changed=false, which turns it off, always
// did so. twotargets and workspace reach no external
// package, so `impact` has no direct root to answer about there: it exits 2
// as it does with an empty GOFLAGS, in the same bytes and with no warning,
// and the modules and the workspace that have one follow them.
func TestAnInheritedChangedFlagIsDroppedAndWarnedOf(t *testing.T) {
	for _, c := range []struct {
		dir, gowork string
		args        [][]string
	}{
		{"twotargets", "off", [][]string{
			{"surface", "./cmd/alpha"},
			{"impact", "./cmd/alpha", "example.com/twotargets"},
			{"who", "./cmd/alpha", "example.com/twotargets"},
			// Another target is asked of a second `go env`, for its CGO_ENABLED.
			{"surface", "--goos=plan9", "--goarch=386", "./cmd/alpha"},
		}},
		{"workspace/app", "", [][]string{
			{"surface", "./cmd/app"},
			{"impact", "./cmd/app", "example.com/ws/app"},
			{"who", "./cmd/app", "example.com/ws/app"},
		}},
		{"testmodes", "off", [][]string{
			{"impact", "./app", "corp.example/aaa"},
			{"who", "--module", "./app", "corp.example/aaa"},
		}},
		{"localboundary/app", "", [][]string{
			{"impact", "./cmd/app", "corp.example/e"},
			{"who", "--module", "./cmd/app", "corp.example/e"},
		}},
	} {
		t.Run(c.dir, func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			var runs [][]string
			for _, args := range c.args {
				runs = append(runs, args, slices.Insert(slices.Clone(args), 1, "--json"))
			}
			setGoEnv(t, "", "off", c.gowork, "")
			want := map[string]ran{}
			for _, args := range runs {
				r := runAll(args)
				refused := args[0] == "impact" && (c.dir == "twotargets" || c.dir == "workspace/app")
				if refused != (r.code == exitError) || r.code == exitOK && r.stderr != "" {
					t.Fatalf("fixture broken: with an empty GOFLAGS, depmag %q: exit %d, stderr %q", args, r.code, r.stderr)
				}
				if r.code == exitOK {
					r.stderr = warned("-changed")
				}
				want[strings.Join(args, " ")] = r
			}
			for _, entry := range []string{"-changed", "--changed", "-changed=true", "-changed=false"} {
				goenv := filepath.Join(t.TempDir(), "goenv")
				writeFile(t, goenv, "GOFLAGS="+entry+"\n")
				for _, set := range []struct{ process, goenv string }{{entry, "off"}, {"", goenv}} {
					setGoEnv(t, set.process, set.goenv, c.gowork, entry)
					for _, args := range runs {
						if got := runAll(args); got != want[strings.Join(args, " ")] {
							t.Errorf("%s, in a GOENV file %v, depmag %q:\ngot  %+v\nwant %+v",
								entry, set.process == "", args, got, want[strings.Join(args, " ")])
						}
					}
				}
			}
		})
	}
}

// ran is what one run did, all of it.
type ran struct {
	code           int
	stdout, stderr string
}

func runAll(args []string) ran {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return ran{code, out.String(), errb.String()}
}

// D72's nearest cases. -changed hides no refusal: beside an entry §2.2.1
// refuses, or one that is not a flag, the run ends as it does under that entry
// alone, with that entry's diagnostic. An entry that makes `go env` itself
// fail still ends the run with the Go command's own message, with -changed
// beside it or not.
func TestAnInheritedChangedFlagHidesNoRefusal(t *testing.T) {
	t.Chdir(fixtureDir(t, "twotargets"))
	args := []string{"surface", "./cmd/alpha"}
	for _, c := range []struct{ alone, says string }{
		{"-race", "GOFLAGS"},
		{"notaflag", `GOFLAGS entry "notaflag"`},
		{"-mod", `GOFLAGS entry "-mod"`},
		{"-C=/tmp", "depmag: go env -json: go: invalid value \"/tmp\" for flag -C"},
		{"-u", "depmag: go env -json: go: cannot use -json with -u\n"},
	} {
		// The Go command's own refusals leave no effective GOFLAGS to check.
		setGoEnv(t, "", "off", "off", "")
		var got []ran
		for _, goflags := range []string{c.alone, "-changed " + c.alone, c.alone + " -changed=true"} {
			t.Setenv("GOFLAGS", goflags)
			got = append(got, runAll(args))
		}
		if got[0].code != exitError || got[0].stdout != "" || !strings.Contains(got[0].stderr, c.says) {
			t.Errorf("GOFLAGS=%q: %+v; want exit %d, nothing on stdout, and %q", c.alone, got[0], exitError, c.says)
		}
		for i, g := range got[1:] {
			if g != got[0] {
				t.Errorf("%s with -changed, arrangement %d:\ngot  %+v\nwant %+v", c.alone, i, g, got[0])
			}
		}
	}
}
