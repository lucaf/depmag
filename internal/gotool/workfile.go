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
// directive. The Go command refuses each of those before printing, so they
// are guarded against here, not expected. A line inside any block is never a
// directive, so a `use` entry named `toolchain` is not read as one.
func parseWorkDirectives(text []byte) ModDirectives {
	var d ModDirectives
	var goSeen, toolchainSeen int
	inBlock := false
	for _, line := range strings.Split(string(text), "\n") {
		f := workTokens(line)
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

// workTokens splits one line of go.work text into tokens as modfile's lexer
// does, dropping a `//` comment: a quoted string is one token whatever it
// holds, so a `use` path containing ` ( //` neither opens a block nor starts a
// comment; `(` and `)` are tokens of their own; and an unquoted token ends at
// whitespace, a parenthesis or `//`.
func workTokens(line string) []string {
	var toks []string
	for i := 0; i < len(line); {
		switch c := line[i]; {
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case strings.HasPrefix(line[i:], "//"):
			return toks
		case c == '(' || c == ')':
			toks = append(toks, line[i:i+1])
			i++
		case c == '"' || c == '`':
			j := i + 1
			for j < len(line) && line[j] != c {
				if c == '"' && line[j] == '\\' {
					j++
				}
				j++
			}
			j = min(j+1, len(line))
			toks = append(toks, line[i:j])
			i = j
		default:
			j := i
			for j < len(line) && !strings.ContainsRune(" \t\r()", rune(line[j])) && !strings.HasPrefix(line[j:], "//") {
				j++
			}
			toks = append(toks, line[i:j])
			i = j
		}
	}
	return toks
}
