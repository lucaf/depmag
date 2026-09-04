package collect

import (
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// --- Fixture workoutside, row 7 (§11) ---------------------------------------
//
// workoutside's go.work names three members: ./app, ./sib, and ../outsider -
// the last OUTSIDE the analysis root (the go.work directory). Run from the
// app member directory. Two assertions: `work` as the target is refused
// before resolution; and the paired positive - explicit member patterns run
// from that same directory - succeeds, naming exactly the two intended
// modules first-party and never reaching the outside member.
//
// Measured, from testdata/workoutside/app: `go list -deps -json ./...
// ../sib/...` reports example.com/wo/app (Match=["./..."]) and
// example.com/wo/sib (Match=["../sib/..."]); example.com/wo/outsider appears
// in no record.
func TestWorkAsTargetIsRefusedInAWorkspaceWithAnOutsideMember(t *testing.T) {
	err := collectErr(t, "workoutside/app", "work")
	wantClass(t, err, ErrReservedTarget, ErrNoMatch, ErrNoModule, ErrUnanchoredTarget)
}

func TestExplicitMemberPatternsExcludeTheOutsideMember(t *testing.T) {
	res := collectFixture(t, "workoutside/app", Options{
		Patterns: []string{"./...", "../sib/..."},
	})

	first := map[string]bool{}
	for _, m := range res.Modules {
		if m.Ownership == model.FirstParty {
			first[string(m.Path)] = true
			if m.DecidedBy != model.ByTarget {
				t.Errorf("%s decided_by = %s, want target", m.Path, m.DecidedBy)
			}
		}
	}
	for _, want := range []string{"example.com/wo/app", "example.com/wo/sib"} {
		if !first[want] {
			t.Errorf("%s is not first-party; modules: %v", want, res.Modules)
		}
	}
	if len(first) != 2 {
		t.Errorf("first-party set = %v, want exactly {example.com/wo/app, example.com/wo/sib}", first)
	}
	for _, m := range res.Modules {
		if m.Path == "example.com/wo/outsider" {
			t.Errorf("the outside member is in modules: %+v; it was never named by a pattern", m)
		}
	}
}
