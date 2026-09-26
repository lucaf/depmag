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
// are guarded against here, not expected.
//
// Only lines at column 0 are read. modfile.Format writes every top-level
// statement there and indents every block entry with a tab (a comment line
// before a block's `)` and a blank line are the only lines inside a block it
// leaves at column 0, and neither carries a directive), so a `use` entry named
// `toolchain` is never read as a directive. The block
// structure is not rebuilt from the text, because `-print` does not keep it
// parseable: it writes a `use` path that is exactly `(` or `)` unquoted,
// measured on Go 1.27.1, which the Go command then reads as a block delimiter.
func parseWorkDirectives(text []byte) ModDirectives {
	var d ModDirectives
	var goSeen, toolchainSeen int
	for _, line := range strings.Split(string(text), "\n") {
		if line == "" || strings.ContainsRune(" \t\r", rune(line[0])) {
			continue
		}
		f := workTokens(line)
		if len(f) == 0 {
			continue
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
// holds, so a `use` path containing ` //` does not start a comment; `(` and
// `)` are tokens of their own; and an unquoted token ends at ASCII whitespace,
// at any of the punctuation modfile's isIdent excludes, or at `//`. Under the
// column-0 rule only the comment cut decides an outcome: `-print` keeps a
// source comment verbatim, as in `go 1.25 // g`. The rest is defence.
func workTokens(line string) []string {
	var toks []string
	for i := 0; i < len(line); {
		switch c := line[i]; {
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case strings.HasPrefix(line[i:], "//"):
			return toks
		case strings.ContainsRune("()[]{},", rune(c)):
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
			for j < len(line) && !strings.ContainsRune(" \t\r()[]{},", rune(line[j])) && !strings.HasPrefix(line[j:], "//") {
				j++
			}
			toks = append(toks, line[i:j])
			i = j
		}
	}
	return toks
}
