package reach

import (
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// Observation is what a test sees of the --all-paths computation while it
// runs, outside its result (ADR-0008 AC1): how many times reverse adjacency
// was built, how many times each node's reverse adjacency was processed, and,
// per owner, how many times enumeration read each node's imports.
type Observation struct {
	ReverseBuilt     int
	ReverseProcessed map[model.PackageID]int
	ImportsRead      map[model.ModuleID]map[model.PackageID]int
	Enumerated       []model.ModuleID
}

// Observe watches every Who call until the test ends. fail, if not nil, is
// called once each owner's paths are enumerated, and an error it returns is
// Who's: the injected enumeration failure of AC6.
func Observe(t *testing.T, fail func(root model.ModuleID) error) *Observation {
	t.Helper()
	o := &Observation{
		ReverseProcessed: map[model.PackageID]int{},
		ImportsRead:      map[model.ModuleID]map[model.PackageID]int{},
	}
	observe = &observer{
		reverseBuilt:     func() { o.ReverseBuilt++ },
		reverseProcessed: func(id model.PackageID) { o.ReverseProcessed[id]++ },
		importsRead: func(root model.ModuleID, id model.PackageID) {
			if o.ImportsRead[root] == nil {
				o.ImportsRead[root] = map[model.PackageID]int{}
			}
			o.ImportsRead[root][id]++
		},
		ownerEnumerated: func(root model.ModuleID) error {
			o.Enumerated = append(o.Enumerated, root)
			if fail != nil {
				return fail(root)
			}
			return nil
		},
	}
	t.Cleanup(func() { observe = nil })
	return o
}
