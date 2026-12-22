package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestWhoPackagesThroughRun: --packages answers (§6.4, ADR-0007). On an
// external subject it prints the per-package section and nothing on stderr.
// It selects no subject kind and adds no refusal of its own, so every
// invocation `who` refuses without it is refused with it in exactly the same
// words, with nothing on stdout.
func TestWhoPackagesThroughRun(t *testing.T) {
	inheritNoGoflags(t)
	t.Chdir(fixtureDir(t, "sharedmodule"))

	var out, errb bytes.Buffer
	if got := run([]string{"who", "--packages", "./cmd/app", "corp.example/y"}, &out, &errb); got != exitOK {
		t.Fatalf("exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
	}
	if !strings.Contains(out.String(), "\nPer-package owners\n") {
		t.Errorf("who --packages printed no per-package section:\n%s", out.String())
	}
	if errb.Len() != 0 {
		t.Errorf("a completed `who --packages` wrote to stderr:\n%s", errb.String())
	}

	for _, args := range [][]string{
		{"./cmd/app", "corp.example/a"}, // ambiguous
		{"--module", "--package", "./cmd/app", "corp.example/a"},
		{"./cmd/app", "example.com/absent"},
		{"--package", "./cmd/app", "corp.example/y"}, // a module, not a package
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var wantOut, wantErr, out, errb bytes.Buffer
			want := run(append([]string{"who"}, args...), &wantOut, &wantErr)
			got := run(append([]string{"who", "--packages"}, args...), &out, &errb)
			if want != exitError || got != want {
				t.Fatalf("exit %d with --packages and %d without, want %d both", got, want, exitError)
			}
			if out.Len() != 0 || wantOut.Len() != 0 {
				t.Errorf("a refused invocation printed a result:\n%s%s", wantOut.String(), out.String())
			}
			if errb.String() != wantErr.String() {
				t.Errorf("--packages changed the refusal\nwith:\n%s\nwithout:\n%s", errb.String(), wantErr.String())
			}
		})
	}
}

// TestWhoPackagesChangesNoDocumentAndNoOtherAnswer: `--json` writes the same
// document with or without --packages (§6.4, ADR-0007 J1), on external
// subjects of both kinds and in every test mode, and a subject that is not
// external is answered as without the flag, on the screen and in the
// document. Each pair is compared byte for byte, and must exit 0.
func TestWhoPackagesChangesNoDocumentAndNoOtherAnswer(t *testing.T) {
	inheritNoGoflags(t)
	for _, c := range []struct {
		dir      string
		args     []string
		external bool
	}{
		{"onlyrows/app", []string{"--tests=include", "--module", "./lib", "corp.example/m"}, true},
		{"onlyrows/app", []string{"--tests=only", "--module", "./lib", "corp.example/m"}, true},
		{"onlyrows/app", []string{"--tests=include", "./lib", "corp.example/m/p2"}, true},
		{"onlysurvive", []string{"--tests=only", "--package", "./app", "corp.example/m"}, true},
		{"ownerless/app", []string{"--module", "./cmd/app", "corp.example/e"}, true},
		{"localboundary/app", []string{"--module", "./cmd/app", "example.com/lb/tools"}, false},
		{"localboundary/app", []string{"--package", "./cmd/app", "example.com/lb/tools"}, false},
		{"localboundary/app", []string{"./cmd/app", "example.com/lb/tools"}, false},
		{"localboundary/app", []string{"--module", "./cmd/app", "example.com/lb/app"}, false},
		{"localboundary/app", []string{"./cmd/app", "example.com/lb/app/cmd/app"}, false},
		{"versioned", []string{"./cmd/v", "corp.example/auth"}, false},
		{"mixedlocal", []string{"./cmd/app", "example.com/ml/tools"}, false},
		{"dupimport", []string{"--tests=include", "./cmd/app", "testing"}, false},
		{"dupimport", []string{"--tests=only", "./cmd/app", "testing"}, false},
	} {
		t.Run(c.dir+" "+strings.Join(c.args, " "), func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			outputs := func(flags ...string) string {
				var out, errb bytes.Buffer
				args := append(append([]string{"who"}, flags...), c.args...)
				if got := run(args, &out, &errb); got != exitOK {
					t.Fatalf("%v: exit %d, want %d\nstderr: %s", args, got, exitOK, errb.String())
				}
				if errb.Len() != 0 {
					t.Errorf("%v wrote to stderr:\n%s", args, errb.String())
				}
				return out.String()
			}
			if with, without := outputs("--json", "--packages"), outputs("--json"); with != without {
				t.Errorf("--packages changed the document\nwith:\n%s\nwithout:\n%s", with, without)
			}
			with, without := outputs("--packages"), outputs()
			if c.external {
				if !strings.Contains(with, "\nPer-package owners") || with == without {
					t.Errorf("an external subject's --packages screen has no detail:\n%s", with)
				}
				return
			}
			if with != without {
				t.Errorf("--packages changed a not-third-party answer\nwith:\n%s\nwithout:\n%s", with, without)
			}
		})
	}
}
