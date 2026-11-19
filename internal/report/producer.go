package report

import "strings"

// Producer is §8.4's `producer`: the build information the Go toolchain
// recorded in the DepMag program that writes a result (ADR-0010). Each
// member is nil where the build recorded none, and is then written as
// `null`, never omitted, under §8.4's null rule.
//
// It is the program's, passed to every renderer by cmd/depmag, which reads
// it from its own build information once. Nothing in this package reads
// build information, so a renderer writes exactly the value it is given.
//
// It is informational, outside a result's identity and comparability
// (§8.4), and it is neither effective_context.toolchain nor the version of
// an analysed module.
type Producer struct {
	Version  *string `json:"version"`
	Revision *string `json:"revision"`
	Modified *bool   `json:"modified"`
}

// line is §7.6's producer line, the line directly below every screen's
// title: `  produced by DepMag VERSION`, then `, revision REVISION` where
// the revision is not null and `, modified` where modified is true, with
// `(version not reported)` for a null version. The product name is the
// title's `DepMag`, which the printed-command guard does not read as a
// command.
func (p Producer) line() string {
	var b strings.Builder
	b.WriteString("  produced by DepMag ")
	if p.Version != nil {
		b.WriteString(*p.Version)
	} else {
		b.WriteString("(version not reported)")
	}
	if p.Revision != nil {
		b.WriteString(", revision " + *p.Revision)
	}
	if p.Modified != nil && *p.Modified {
		b.WriteString(", modified")
	}
	return b.String()
}
