package main

import (
	"runtime/debug"
	"sync"

	"github.com/lucaf/depmag/internal/report"
)

// programProducer is this program's producer (§8.4, ADR-0010), mapped from
// its own build information, which it reads once. It is what every renderer
// is given; no renderer reads build information itself.
var programProducer = sync.OnceValue(func() report.Producer {
	return producerOf(debug.ReadBuildInfo())
})

// producerOf maps build information to §8.4's `producer` (ADR-0010 N2, P-A).
//
//   - version is Main.Version verbatim, `(devel)` included; nil where there
//     is no build information, the stamp is empty, or Main.Replace is set:
//     a replaced module's build records the version the main module
//     requires, which is not reported as DepMag's.
//   - revision is the vcs.revision setting verbatim; nil where the build
//     recorded none. It is never read off a version's commit suffix.
//   - modified is the vcs.modified setting; nil where the build recorded
//     none, or recorded a value that is neither "true" nor "false".
//
// Nothing else is read: no path, no other setting and not the build
// toolchain's GoVersion. What the build recorded is not proof that the
// compiled source is the named revision or release (§8.4).
func producerOf(info *debug.BuildInfo, ok bool) report.Producer {
	var p report.Producer
	if !ok || info == nil {
		return p
	}
	if v := info.Main.Version; v != "" && info.Main.Replace == nil {
		p.Version = &v
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev := s.Value
			p.Revision = &rev
		case "vcs.modified":
			switch s.Value {
			case "true", "false":
				m := s.Value == "true"
				p.Modified = &m
			}
		}
	}
	return p
}
