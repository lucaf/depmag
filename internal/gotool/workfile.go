package gotool

// The one text this package reads rather than decodes: go.work syntax as
// `go work edit -print` formats it, for two single-token directives only
// (WorkDirectives, DEFECTS.md D39).

import (
	"regexp"
	"strings"
)

// goVersionRE and toolchainRE are modfile.GoVersionRE and modfile.ToolchainRE,
// the forms the Go command itself accepts for the two directives.
var (
	goVersionRE = regexp.MustCompile(`^([1-9][0-9]*)\.(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*))?([a-z]+[0-9]+)?$`)
	toolchainRE = regexp.MustCompile(`^default$|^go1($|\.)`)
)

// parseWorkDirectives extracts the `go` and `toolchain` directives from go.work
// text as modfile.Format writes it: one top-level `verb arg` line each, with a
// trailing `//` comment preserved. A directive it cannot read as exactly that,
// with an argument of the form the Go command accepts, is reported empty
// rather than guessed at: a block form, a missing or extra argument, a repeated
// directive. A line inside any block is never a directive, so a `use` entry
// named `toolchain` is not read as one.
func parseWorkDirectives(text []byte) ModDirectives {
	var d ModDirectives
	var goSeen, toolchainSeen int
	inBlock := false
	for _, line := range strings.Split(string(text), "\n") {
		f := strings.Fields(line)
		for i, tok := range f {
			if strings.HasPrefix(tok, "//") {
				f = f[:i]
				break
			}
		}
		if len(f) == 0 {
			continue
		}
		if inBlock {
			if len(f) == 1 && f[0] == ")" {
				inBlock = false
			}
			continue
		}
		if f[len(f)-1] == "(" {
			inBlock = true
		}
		switch f[0] {
		case "go":
			goSeen++
			if len(f) == 2 && goVersionRE.MatchString(f[1]) {
				d.Go = f[1]
			}
		case "toolchain":
			toolchainSeen++
			if len(f) == 2 && toolchainRE.MatchString(f[1]) {
				d.Toolchain = f[1]
			}
		}
	}
	if goSeen != 1 {
		d.Go = ""
	}
	if toolchainSeen != 1 {
		d.Toolchain = ""
	}
	return d
}
