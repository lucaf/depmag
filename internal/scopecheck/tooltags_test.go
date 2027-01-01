package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
)

// edited is a surface document with its toolchain, tool tags and GOFIPS140
// set as a case states them: a nil member is absent from the document.
type edited struct {
	toolchain string
	toolTags  any
	fips      any
}

// TestToolTagsAndGOFIPS140FollowComparability is ADR-0018's rule for the two
// fields, S3 (§2.2.2), on edited documents. Every pair that compares gives the
// standard output the checker gave before the fields were added, and every
// refusal gives none.
func TestToolTagsAndGOFIPS140FollowComparability(t *testing.T) {
	const (
		one, two = "go1.26.3", "go1.26.8"
		green    = "goexperiment.greenteagc"
		jsonv2   = "goexperiment.jsonv2"
	)
	target := readFile(t, surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{}))
	aggregate := readFile(t, surfaceFile(t, "testdata/scoping", []string{"./..."}, buildctx.Flags{}))
	file := func(body string, e edited) string {
		return mutate(t, body, func(doc map[string]any) {
			c := doc["effective_context"].(map[string]any)
			c["toolchain"] = e.toolchain
			for key, v := range map[string]any{"tool_tags": e.toolTags, "gofips140": e.fips} {
				if _, ok := c[key]; !ok {
					t.Fatalf("the document has no %s to edit", key)
				}
				if c[key] = v; v == nil {
					delete(c, key)
				}
			}
		})
	}
	list := func(tags ...string) any {
		out := []any{}
		for _, tag := range tags {
			out = append(out, tag)
		}
		return out
	}
	toolchains := func(a, b string) string {
		if a == b {
			return ""
		}
		return fmt.Sprintf("scopecheck: warning: the documents' toolchains differ, %q and %q; "+
			"§2.2.2 reports this as a warning, not an incompatibility\n", a, b)
	}
	// What the checker printed for these two documents before ADR-0018, with
	// the toolchains each case gives them.
	before := func(a, b string) string {
		return "target\t[\"./cmd/u\"]\naggregate\t[\"./...\"]\n" +
			"ownership_complete\ttarget=true\taggregate=true\n" +
			"toolchain\ttarget=" + a + "\taggregate=" + b + "\n" +
			"retaining_via_local\ttarget=0\taggregate=0\n" +
			"pairs\ttarget=5\taggregate=5\nverdict\tunchanged\n"
	}

	type pair struct {
		name    string
		t, a    edited
		second  []string // the tags a second warning names, by document; nil for no second warning
		refusal string   // what the refusal names; "" where the two compare
	}
	var cases []pair
	// Under one toolchain and under two.
	for _, second := range []string{one, two} {
		by := "one toolchain, "
		if second != one {
			by = "two toolchains, "
		}
		add := func(name string, tt, at, tf, af any, refusal string) {
			cases = append(cases, pair{name: by + name, t: edited{one, tt, tf}, a: edited{second, at, af}, refusal: refusal})
		}
		add("equal lists", list("amd64.v1", green), list("amd64.v1", green), "off", "off", "")
		add("no tool tags", list(), list(), "off", "off", "")
		add("an amd64. tag more", list("amd64.v1"), list("amd64.v1", "amd64.v2"), "off", "off", "tool_tags")
		add("an amd64. tag beside an experiment", list("amd64.v1", green), list("amd64.v1", "amd64.v2"), "off", "off", "tool_tags")
		add("an experiment beside an amd64. tag", list("amd64.v1", "amd64.v2"), list("amd64.v1", green), "off", "off", "tool_tags")
		add("no tool tags against an amd64. tag", list(), list("amd64.v1"), "off", "off", "tool_tags")
		add("tool tags absent from the target, [] in the aggregate", nil, list(), "off", "off", "tool_tags (not reported by the target document)")
		add("tool tags absent from the aggregate, [] in the target", list(), nil, "off", "off", "tool_tags (not reported by the aggregate document)")
		add("tool tags absent from the target, an experiment in the aggregate", nil, list("goexperiment.x"), "off", "off", "tool_tags (not reported by the target document)")
		add("tool tags absent from the aggregate, an experiment in the target", list("goexperiment.x"), nil, "off", "off", "tool_tags (not reported by the aggregate document)")
		add("tool tags absent from both", nil, nil, "off", "off", "")

		add("v1.0.0 twice", list(green), list(green), "v1.0.0", "v1.0.0", "")
		add("off against v1.0.0", list(green), list(green), "off", "v1.0.0", "gofips140")
		add("off against latest", list(green), list(green), "off", "latest", "gofips140")
		add("certified against v1.0.0", list(green), list(green), "certified", "v1.0.0", "gofips140")
		add("GOFIPS140 absent from the target, off in the aggregate", list(green), list(green), nil, "off", "gofips140 (not reported by the target document)")
		add("GOFIPS140 absent from the aggregate, off in the target", list(green), list(green), "off", nil, "gofips140 (not reported by the aggregate document)")
		add("GOFIPS140 absent from both", list(green), list(green), nil, nil, "")
		add("both absent from both", nil, nil, nil, nil, "")
		add("both absent from the target", nil, list(), nil, "off",
			"gofips140 (not reported by the target document), tool_tags (not reported by the target document)")

		// A difference in experiments alone: refused under one toolchain, a
		// second warning under two, and never a cover for another difference.
		for _, d := range []struct {
			name   string
			tt, at any
			second []string
		}{
			{"[] against an experiment", list(), list(green), []string{green + " in the aggregate document only"}},
			{"an experiment against []", list(green), list(), []string{green + " in the target document only"}},
			// go1.26.3 against go1.26.8 with nogreenteagc: the same defaults, and one switched off.
			{"an experiment switched off", list("amd64.v1", green), list("amd64.v1"), []string{green + " in the target document only"}},
			{"an experiment on each side", list("amd64.v1", green), list("amd64.v1", jsonv2),
				[]string{green + " in the target document only", jsonv2 + " in the aggregate document only"}},
		} {
			if second == one {
				add(d.name, d.tt, d.at, "off", "off", "tool_tags")
			} else {
				cases = append(cases, pair{name: by + d.name, t: edited{one, d.tt, "off"}, a: edited{second, d.at, "off"}, second: d.second},
					pair{name: by + d.name + ", v1.0.0 twice", t: edited{one, d.tt, "v1.0.0"}, a: edited{second, d.at, "v1.0.0"}, second: d.second})
			}
			for _, f := range [][2]string{{"off", "v1.0.0"}, {"off", "latest"}, {"certified", "v1.0.0"}} {
				refusal := "gofips140"
				if second == one {
					refusal = "gofips140, tool_tags"
				}
				add(d.name+", "+f[0]+" against "+f[1], d.tt, d.at, f[0], f[1], refusal)
			}
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, out, errs := check(t, file(target, c.t), file(aggregate, c.a))
			if c.refusal != "" {
				if want := "effective_context differ in " + c.refusal + ";"; code != exitError || out != "" || !strings.Contains(errs, want) ||
					strings.Contains(errs, "warning") {
					t.Fatalf("exit %d, stdout %q, stderr %q; want exit 2, no stdout, no warning and %q", code, out, errs, want)
				}
				return
			}
			if want := before(c.t.toolchain, c.a.toolchain); code != exitUnchanged || out != want {
				t.Errorf("exit %d, stdout:\n%s\nwant exit 0 and:\n%s", code, out, want)
			}
			rest, ok := strings.CutPrefix(errs, toolchains(c.t.toolchain, c.a.toolchain))
			if !ok {
				t.Fatalf("stderr %q does not begin with today's toolchain warning", errs)
			}
			if c.second == nil {
				if rest != "" {
					t.Errorf("stderr has more than today's: %q", rest)
				}
				return
			}
			if want := "scopecheck: warning: the documents' Go experiments differ, " + strings.Join(c.second, "; ") + "; "; !strings.HasPrefix(rest, want) ||
				strings.Count(rest, "\n") != 1 || !strings.HasSuffix(rest, "\n") {
				t.Errorf("the second warning is %q, want one line beginning %q", rest, want)
			}
		})
	}
}
