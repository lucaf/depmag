// The module example.com/mx is ADR-0016's *mixed* layout: each package reaches
// external code by its own set of routes, so that one -overlay,
// which makes the standard library's testing import a package given below,
// separates the origins (§4.8) of the paths no direct root controls.
// No package here is reached from another except where the table says so.
//
//	tools     -> e                       a module of its own, `local` by
//	                                     replace => ./tools
//	mixed     -> tools, testing          no direct root
//	both      -> tools, testing, e
//	twopk     -> tools, testing, e, e/sub
//	tworoots  -> tools, testing, e, g
//	direct    -> testing, e
//	stdlocal  -> testing
//	viaslog   -> testing/slogtest        which imports testing
//	fpdown    -> e/sub
//	shared    -> testing, g, h           h imports g
//	single    -> testing, g
//	twice     -> tools, k                k imports tools
//	behind    -> k
//	inner     -> testing
//	reenter   -> m, inner                m imports inner
//	outer     -> m
//	innerl    -> tools
//	reloc     -> n, innerl               n imports innerl
//	outerl    -> n
//	projret   -> tools, e                its test -> testing, e/sub
//	projmir   -> testing, e/sub          its test -> testing, tools, e
//	projown   -> tools                   its test -> testing
//	projrev   -> testing                 its test -> testing, tools
//	noext     imports nothing
//
// e, e/sub, g, h, k, m and n are corp.example packages: e and e/sub
// are one module and import nothing, and the other modules hold one package
// each. All are vendored and required at a version, since a directory
// replacement would make them `local` and leave nothing external.
//
// Without an overlay testing reaches no external package. The module
// is not a workspace, because an overlay cannot be combined with one.
// assert-tools.json, which no invocation selects unless it passes --config,
// classifies tools first-party.
package mixed

import (
	_ "example.com/mx/tools"
	_ "testing"
)
