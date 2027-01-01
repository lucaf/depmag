package gotool

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// toolTagsFormat is the template of the command §9 reads the tool tags with.
const toolTagsFormat = "{{context.ToolTags}}"

// ToolTags returns the tool tags (§2.2.1) of the build context this Runner's
// commands have: the build tags the Go command sets from the architecture
// level and the Go experiments, without duplicates, in ascending byte order.
// Never nil: a build can have none.
//
// `go list -m` names no module and loads no package, so it takes no -pgo, and
// run adds -tags and the checksum overlay to it as to every `go list`.
func (r *Runner) ToolTags() ([]string, error) {
	out, err := r.run("list", "-m", "-f", toolTagsFormat)
	if err != nil {
		return nil, err
	}
	return parseToolTags(string(out))
}

// parseToolTags reads what `go list -m -f '{{context.ToolTags}}'` prints: a
// line for each main module, of which a workspace has one per member, each
// the list as fmt prints a []string, `[a b]`. The lines must be equal (§9),
// and anything else is an error: one list read out of such output could be
// another build's.
func parseToolTags(out string) ([]string, error) {
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	tags := []string{}
	for _, line := range lines {
		body, opened := strings.CutPrefix(line, "[")
		body, closed := strings.CutSuffix(body, "]")
		if !opened || !closed {
			return nil, notToolTags(line)
		}
		if body == "" {
			continue
		}
		for tag := range strings.SplitSeq(body, " ") {
			if !validTag(tag) {
				return nil, notToolTags(line)
			}
			tags = append(tags, tag)
		}
	}
	for _, line := range lines[1:] {
		if line != lines[0] {
			return nil, fmt.Errorf("go list -m -f '%s' printed different lists of tool tags, %s and %s; "+
				"one build has one list, so the result could not say which it was made with",
				toolTagsFormat, lines[0], line)
		}
	}
	slices.Sort(tags)
	return slices.Compact(tags), nil
}

func notToolTags(line string) error {
	return fmt.Errorf("go list -m -f '%s' printed %q, which is not a list of build tags",
		toolTagsFormat, line)
}

// validTag reports whether tag is written as a build tag is, by the rule of
// go/build/constraint: letters, digits, underscores and dots.
func validTag(tag string) bool {
	return tag != "" && !strings.ContainsFunc(tag, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.'
	})
}
