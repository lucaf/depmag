// The fixture matrix registry: which tests exercise which row of the
// specification's §11.
//
// §11 says "The matrix must be green before any corpus measurement", and
// nothing connected a row of it to a test, so "green" had no checkable
// meaning. This gives it one, in three conditions:
//
//  1. the rows registered here are exactly the rows of the matrix, in both
//     directions — a row with no entry fails, and an entry naming no row
//     fails;
//  2. every test a row is registered against exists, in the package named;
//  3. `go test ./...` passes — which this test cannot assert about itself,
//     and which `make check` asserts by running it.
//
// A row that no test exercises is on the gap list, not in the registry. The
// matrix is green only when that list is empty.
//
// WHAT THIS CANNOT DO. It proves that a mapping exists and that the tests it
// names exist. It cannot prove that a mapped test exercises its row: that is a
// reading, made once, by whoever registered the mapping, and nothing here
// re-checks it. A green matrix therefore means "every row is registered
// against tests someone read as exercising it", not "the semantics are
// verified". A registration is held to the standard of the §11.2
// correspondence in internal/collect/directroots_test.go: where the mapping is
// not obvious from the row text, the entry says why it holds. Where there was
// doubt, the row went on the gap list with the doubt recorded, because an
// unmapped row costs only a recorded gap and a wrong mapping makes the matrix
// report green over untested semantics.

package docs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A row is keyed by the verbatim text of its first cell, trimmed of the
// spaces around it and otherwise unaltered: markdown is kept as written,
// backticks and bold markers included. Not a line number — the
// specification's lines move, which is why citations_test.go exists — and
// not an ordinal: an insertion renumbers every row below it, and the
// ordinal comments in internal/collect ("row 6 (§11)") already number a
// different list, ADR-0003's required fixtures.
//
// The named fixtures of §11.1 to §11.4 are rows too, keyed by their section
// number ("11.1"), because each states expected values of its own.

// registration is one row's mapping: the tests that together exercise it,
// each package-qualified as "<package directory>:<TestName>" — a bare name
// is not enough, since TestADotDotPrefixedDirectoryIsInsideTheRoot exists in
// both internal/buildctx and internal/ownership. reading says why the tests
// exercise the row where that is not obvious from the row text.
type registration struct {
	tests   []string
	reading string
}

// exitByClass is the reading behind every registration below whose row says
// "exit 2" and whose test asserts a refusal below the CLI. cmd/depmag/main.go
// returns exitError (2) for every error collect.Collect returns, with no
// condition on its class. TestExitCodes drives that branch for two classes
// ("a target matching nothing fails", and an unknown test policy, which
// Collect refuses); that it holds for every class is a
// reading of main.go, not an assertion, and must be read again whenever
// main.go's handling of a Collect error changes. On that reading a test that
// runs the row's own case through collect.Collect and asserts the refusal's
// class asserts the exit code too, and TestExitCodes is listed with it for
// the branch it drives.
//
// The reading is used only where the row's own case runs through Collect. A
// refusal asserted below Collect — by ownership.Discover or ownership.Classify
// on constructed input — is not carried to the CLI by it: a collect.go mutant
// that swallows such a refusal for one class survives the suite, as review
// measured for both the Discover and the Classify return.
const exitByClass = "exit 2: the refusal is asserted by class; cmd/depmag:TestExitCodes drives the Collect-error branch for two classes, and main.go takes it for every class unconditionally (see exitByClass)"

// writtenConfig is the reading behind every registration below whose row needs
// a configuration no fixture carries. The test writes it to a temporary file
// outside the analysis root and passes it as --config to Collect on
// vendorplain ./..., which has no configuration of its own for it to conflict
// with; the repository, `go list` and every stage of Collect are real, and no
// fixture is changed. internal/report's documents() writes its empty
// configuration the same way, for twotargets. A written configuration is test
// input, as a pattern is: it is not a constructed ownership.Input, since
// discovery reads and hashes it.
const writtenConfig = "the configuration is written by the test outside the analysis root and passed as --config on vendorplain ./... (see writtenConfig)"

// registry maps a row to the tests that exercise it, in specification order.
// The mapping is many-to-many: a row may need several tests, and one test may
// serve several rows.
var registry = map[string]registration{
	"no external deps": {tests: []string{
		"internal/report:TestEmptySurfaceIsStatedNotImplied",
		"internal/reach:TestDirectRootsNoExternalEdgesIsNoRoots",
	}, reading: "zero surface is asserted on the screen text only (\"no external package at all\"), which the renderer prints exactly when no external package exists"},
	"one direct root": {tests: []string{
		"internal/collect:TestDirectRootsCollectsEveryEntryEdgeIntoOneModule",
	}},
	"direct + transitive chain": {tests: []string{
		"internal/collect:TestOwnerSetsWalkStopsAtAReEnteredF0Member",
		"internal/collect:TestEdgeRemovalFixtureLosesNothing",
	}, reading: "no dedicated minimal chain: reentry ./cmd/direct asserts R_y = {y, z} and owners(z) = {y}; edgeremoval asserts R_A = {a, c}"},
	"two roots share a transitive": {tests: []string{
		"internal/collect:TestOwnerSetsTwoRootsShareOneTransitivePackage",
		"internal/collect:TestSharedOwnerIdentityIsCheckedAndHolds",
	}},
	"**direct root also reachable through another root**": {tests: []string{
		"internal/collect:TestEdgeRemovalFixtureLosesNothing",
		"internal/reach:TestImpactCutsEntryEdgesNotModuleNodes",
	}},
	"direct root whose downstream surface overlaps another root, but which is not itself retained": {tests: []string{
		"internal/collect:TestEdgeRemovalFixtureLosesNothing",
	}, reading: "on edgeremoval through Collect, root B's downstream surface holds A's packages (S_A^root = {a, c}, RootOwnersAfter(A) = {b}) and B is not retained (RootStillReachable false for B). \"Not counted as co-owned\" names the §14.1 corpus-level count, which no product test owns (Owner's ruling of 2026-09-26: ruling 7)"},
	"direct root retained only via an unresolved local boundary": {tests: []string{
		"internal/collect:TestARootRetainedOnlyAcrossAListedUnresolvedBoundary",
	}, reading: "the per-root value, the row's assertable clause; \"excluded from the co-ownership statistic\" names the §14.1 corpus-level count, which no product test owns (Owner's ruling of 2026-09-26: ruling 7). \"Unresolved\" is a boundary listed in unresolved_local_boundaries (Owner's ruling of 2026-09-26 (second set): Q1). onlyownerless ./lib2 under --tests=include through Collect: the one direct root corp.example/e has root_still_reachable true and no root_owners_after; ownership_complete is false and unresolved_local_boundaries is exactly [example.com/oo/tools]. That the root is retained only across tools, an inference while the row was a gap, is asserted by membership: L_e is [corp.example/e/et], module e has two packages in the graph and one after the cut, the survivor corp.example/e is the one ownerless package, and every package importing it is a package of example.com/oo/tools. onlylocal, whose root also survives through no other root, has no listed boundary and does not serve"},
	"**external module importing first-party code, which imports a further external module**": {tests: []string{
		"internal/collect:TestDirectRootsFrontierRootFixtureExcludesReEnteredModule",
	}, reading: "reentry ./cmd/reentry is the shape (x -> first-party f -> y) and its direct roots are exactly {x}; with one root the per-root LOST sets are disjoint trivially. Registered under Owner's ruling of 2026-09-26: Q5: this row states the invariant, while §11.2 adds explicit values, and §11.2 stays a gap while its impact(X) assertion is absent; gap batch 3 added that assertion and registered §11.2"},
	"local module on the only path to external code": {tests: []string{
		"internal/collect:TestOwnerSetsExternalSurfaceBehindALocalBoundaryIsOwnerless",
		"internal/report:TestWhoPackagesRows",
	}, reading: "the --packages clause: ownerless/app ./cmd/app, `who --packages --module corp.example/e` has the rows corp.example/e and corp.example/e/sub, each stated ownerless, and `--package corp.example/e` its one ownerless row"},
	"local module downstream of a direct root": {tests: []string{
		"internal/collect:TestOwnerSetsLocalModuleDownstreamOfARootIsNotABoundary",
	}},
	"package reachable via a root and via a local boundary": {tests: []string{
		"internal/collect:TestOwnerSetsLocalBoundaryRetainsWhileAttributionIsComplete",
		"internal/report:TestRetainedIsRelabelledOverAnUnresolvedBoundary",
	}, reading: "owned and in S_X^local on localboundary (collect); SHARED not labelled \"through other roots\" on every localboundary screen (report)"},
	"the same external package imported by the target and by a local module the target imports": {tests: []string{
		"internal/collect:TestIdentityGuardRefusesOnLocalBoundaryAndMixedReading",
		"internal/report:TestTheIdentityRefusalOnALocalBoundaryNamesOnlyItsOwnClause",
	}, reading: "localboundary ./cmd/app, the row's shape, through Collect: ownership_complete true, S_E^local = {corp.example/e} on the one direct root's row, the identity not checked, AttributionIncomplete false, RootsRetainingViaLocal exactly {corp.example/e} (collect). On the surface screen rendered from that result, collected by the test itself rather than read off renderTargets: the refusal block is exactly the heading, the S_X^local reason and corp.example/e, the screen nowhere says \"ownership attribution is incomplete\", and attribution reads complete (report). The surviving mutant the gap reason named, internal/report/surface.go's `if id.AttributionIncomplete {` changed to `if id.AttributionIncomplete || len(id.RootsRetainingViaLocal) > 0 {`, line count preserved, measured on 321da48 with this change's tests: it fails the report test and no other"},
	"`impact` under incomplete attribution": {tests: []string{
		"internal/report:TestImpactUnderIncompleteAttributionShowsANonZeroLocalPortionSplit",
		"internal/report:TestImpactUnderIncompleteAttributionRunsAndStatesTheCondition",
	}, reading: "on impactlocal ./cmd/app through Collect, rendered by Impact for its direct root corp.example/x (the first): attribution is incomplete, corp.example/o being ownerless, and x's S_X^local = {corp.example/x/xb} is non-empty beside S_X^root = {corp.example/x/xc}, L_x = {corp.example/x/xa}. \"Runs\" is Impact returning; \"LOST valid\" is L_x asserted as a set and printed as its size, 1; \"retained split shown\" is the retained 2 printed as 1 through another direct root and 1 via an unresolved local boundary, with neither \"Shared packages\" nor the \"through other roots\" wording on the screen; \"condition stated\" is INCOMPLETE with the boundary example.com/il/tools listed. The row does not withdraw §6.3's zero-collapse permission: it is the case where that permission does not apply, §6.3 saying of the collapse \"It may not do so when that set is not empty\", this root's reported S_X^local, so the split is required here (owner's ruling of 2026-10-03, gap batch 6: 1). The second test keeps onlyownerless ./lib2 under --tests=include and only, whose local portion is zero, for runs, LOST valid and condition stated; its split lines pin only the renderer's choice never to collapse. Measured in gap batch 6, line count preserved: internal/report/impact.go printing the \"via an unresolved local boundary\" line only when attribution is complete fails the first test and no other in internal/report; the semantic review of 49cabef had measured it passing every test. Demoted from 5da45d5 after 49cabef, and registered again on the fixture its gap reason named first"},
	"external `who` subject with one root path and one local path": {tests: []string{
		"internal/collect:TestWhoUnownedPathMakesASubjectWithRootOwnersIncomplete",
		"internal/report:TestEveryWhoScreenStatesItsRemovalCondition",
	}, reading: "the localboundary case: one owner and Complete=false (collect); the necessary-but-maybe-insufficient sentence is required of every incomplete subject with owners, localboundary included (report)"},
	"local boundary resolved by config": {tests: []string{
		"internal/collect:TestOwnerSetsExternalAssertionMakesARootAndAnOwner",
	}, reading: "assertedexternal is the ownerless graph with the boundary asserted external: ownership_complete=true, nothing ownerless, the module a root owning its package"},
	"versioned module asserted first-party": {tests: []string{
		"internal/collect:TestAVersionResolvedModuleIsExcludedByAnAssertion",
		"internal/report:TestAVersionedModuleAssertedFirstPartyShowsItsExclusionOnTheScreen",
	}, reading: "versioned ./cmd/v through Collect: corp.example/auth v1.0.0 is first-party by assertion of versioned's own corp.example/* rule, one module and two packages excluded, asserted as figures and as the set behind them, corp.example/auth and corp.example/auth/jwt by membership (collect); on the surface screen rendered from that result, the rule's nonzero exclusion and the distinct total are displayed, read from the result and asserted nonzero first, the external surface reads 0 packages and 0 modules, and corp.example/auth is nowhere on the screen (report). That row's other key closes on the same tests (Owner's ruling of 2026-09-26: Q5). Measured on 5da45d5 with this change's tests, line count preserved: internal/report/report.go's assertions block suppressed whenever the distinct total excludes a package fails the report test and no other"},
	"missing module in cache, offline": {tests: []string{
		"internal/collect:TestOfflineContractPreventsRequests",
		"internal/collect:TestMissingDependencyFailsOfflineWithoutDownloading",
	}, reading: "\"no download attempted\" is asserted by a proxy request counter in TestOfflineContractPreventsRequests, which SKIPS where the sandbox refuses a loopback listener — as the agent sandbox does; there, only the diagnostic and the absence of module-file writes and go.sum are asserted"},
	"`go.mod` requiring a newer toolchain": {tests: []string{
		"internal/collect:TestANewerToolchainIsRefusedNotDownloaded",
		"internal/gotool:TestOfflineContractReachesTheGoCommand",
	}, reading: "newtoolchain, a new fixture whose go.mod says go 1.99, above every toolchain in the check matrix (1.26.3, 1.26.8, 1.27.1), through Collect with the ambient environment set to GOTOOLCHAIN=auto, GOPROXY=off and GONOPROXY=none, so no path is routed direct around the proxy and nothing can reach a network: with downloads permitted the inherited auto stands and the Go command begins downloading go1.99, the control showing what the contract must prevent; on the default path Collect returns no result and the refusal is the local toolchain's own, \"go.mod requires go >= 1.99 (running go <version>; GOTOOLCHAIN=local)\", with no download begun and the diagnostic saying no network access is performed (the first). \"No toolchain download\" is observed as the Go command's own report of beginning one, not by a request counter: a toolchain is fetched as a module, through GOPROXY unless GONOPROXY, or GOPRIVATE in its absence, routes it direct; the test sets the proxy off and GONOPROXY to none, which a GOPRIVATE from the environment or a go env file cannot override, in both runs. GOTOOLCHAIN=local reaching go env (the second). Measured with this change's tests, line count preserved: internal/collect/collect.go appending GOTOOLCHAIN=auto to the go list runner's environment, which go env does not see, fails the first test and no other test in go test ./..."},
	"vendored repository": {tests: []string{
		"internal/collect:TestContextDetection",
		"internal/buildctx:TestContextRendersItselfBackOntoTheGoCommand",
		"internal/collect:TestAVersionResolvedModuleIsExcludedByAnAssertion",
	}, reading: "a vendored repository is detected as vendor mode (collect), vendor mode renders as -mod=vendor (buildctx), and on the vendored versioned fixture a v1.0.0 module resolves with no module cache, which -mod=readonly cannot do (the third)"},
	"`GOFLAGS=-tags=x` with `--tags=y`": {tests: []string{
		"internal/collect:TestConflictNamesBothSources",
	}},
	"`GOFLAGS=-mod=mod` in a vendored repository": {tests: []string{
		"internal/collect:TestAWorkspaceConflictIsNamedByBothSources",
		"internal/collect:TestAVendoredWorkspaceIsAnalysedFromItsVendorDirectory",
		"internal/buildctx:TestVendorIsFollowedAndDisagreementRejected",
	}, reading: "wsvendor is a vendored repository (a `go work vendor` workspace, analysed in vendor mode by the second test); under GOFLAGS=-mod=mod Collect refuses it with DepMag's ConflictError, not the Go command's refusal (the first); the rule itself on a constructed Observed (the third)"},
	"`GOFLAGS=-overlay=...` present": {tests: []string{
		"internal/report:TestAnOverlayIsRecordedByRelativePathAndDigestInBothFormats",
	}, reading: "as the owner reworded the row at 3a00f9a, what one result owes and no comparison; §2.2.1 is the authority on the form, \"recorded by identity (canonical relative path and content digest), never by absolute path\", relative to the analysis root (§2.2, §9.4). On a copy of the committed fixture overlayplain, to which the test writes nothing: vendorplain plus two overlays, ov.json, whose entry is relative to the root, and ovcmdv.json, whose entry is relative to cmd/v, since the Go command takes an overlay's relative entries in its own directory, and the replacement they name, _overlay/main.go, which drops the corp.example/auth/jwt import and lies where ./... does not reach; through Collect under GOFLAGS naming ov.json relative from the root and absolute, and ovcmdv.json relative through .. from cmd/v. The footing is the owner's ruling of 2026-10-09, gap batch 7: 1, which refused this registration's earlier reading: at d233a77 and 4a66a52 the overlay was written by the test, under the owner's direction of 2026-10-08 that a test-written overlay is test input, and the registration extended that, as its author's reading, to a copy holding a written overlay satisfying the owner's ruling of 2026-10-03, gap batch 5: 1, whose bound names the committed fixture plus the configuration. The owner refused the extension: the overlay's bytes were assembled from t.TempDir() paths and the digest asserted was of exactly those bytes, so the identity under test differed on every run and every machine and could not be inspected as a checked-out fixture. The row rests on committed, inspectable input; the refusal invalidated the registration until this repair was verified and accepted (DEFECTS.md D36), and the row stayed registered with no gap added. The digests asserted are literals, each checked against the sha256 of the committed file in the source tree, not the copy. jwt is loaded without the overlay and not with it, so the identity recorded is of an overlay in effect (DEFECTS.md D31). In each spelling the result records the overlay's path from the root, ov.json or ovcmdv.json, and that file's committed digest; the surface, impact and who screens rendered from it each show `overlay: <that path> (<the digest's first 16>)`; the surface, impact and who documents each carry effective_context.overlay with that rel_path and the whole digest; and no screen or document carries the copy's directory, as t.TempDir spelled it or resolved. The row is read with the overlay inside the analysis root: outside it no path is recorded, which §2.2.1 is silent on (D27, open) and which internal/report:TestModfileAndOverlayIdentityIsEmitted pins; \"recorded by relative path\" can hold of nothing but an in-root overlay, and the choice is recorded here rather than made silently (the code review of d233a77). overlayplain rather than vendorplain, which other tests collect on ./..., and rather than twotargets, which reaches no external package and so has no impact or who output; like vendorplain, a plain module in vendor mode, with no go.work in use and no inherited -mod=mod, the two pairs Resolve refuses beside an -overlay (D48, D53). Measured on this change, line count preserved, each mutant run against this test: internal/report/scope.go printing no overlay line fails it, and TestScopeCarriesModfileAndOverlayIdentity; internal/buildctx/buildctx.go's fileRef recording the path as read fails its relative arm; fileRef recording an absolute spelling as spelled, which passed every test at d233a77 (the code review of d233a77), fails its absolute arm; fileRef taking the path relative to the Go command's directory instead of the analysis root, which passed this test at d233a77, fails its .. arm. An in-root overlay named through a symbolic-link spelling of the root is recorded with no path: fileRef takes the path relative to the root lexically, so a spelling through the link climbs out with .., which it drops (both reviews of 4a66a52; fileRef's comment describes a .. crossing a link, not this case), and no test covers it; known and left. Both overlays at the copy's root make their relative paths their base names, so a fileRef recording the base name passes this test and fails internal/buildctx's TestADotDotPrefixedDirectoryIsInsideTheRoot and TestGoFlagsPassesOnTheDigestedFiles on constructed Observed, and internal/collect's TestRelativeGoflagsFilesResolveInTheWorkingDirectory on a module that test writes (both reviews of 4a66a52); a nested path is pinned there and not here; known and left. The overlays' entries are relative, so they match whichever spelling of the root Dir takes; the test passes the resolved root"},
	"results from two toolchain versions": {tests: []string{
		"internal/report:TestTheToolchainVersionIsRecordedInEveryResultInBothFormats",
	}, reading: "as the owner reworded the row at 3a00f9a, what every result owes: the version recorded, in both formats. No test runs two toolchains and none compares two results; comparing needs a prior result, which §15 defers with snapshot diffing, and §2.2.2's rule is left to whoever holds two results (its warning, which nothing issues, is DEFECTS.md D55). \"Every result\" is read over the render matrix: every surface, impact and who screen of every renderTargets target, and every surface, impact and who document documents(), impactDocuments() and whoDocuments() encode. Each screened result's EffectiveToolchain, each screen's `analysed with <version>` and each document's effective_context.toolchain equal `go env GOVERSION` as the test runs it itself, through os/exec and not gotool, under GOTOOLCHAIN=local, which the collection runs every Go command under without --allow-download (gotool.Offline), as every collection here runs, so what is compared against is the toolchain that performed the analysis. No fixture declares a toolchain directive, so a screen or document carrying the declared toolchain where one is declared passes this test (the semantic review of 4a66a52); known and left. Under `go test` that toolchain also built the test binary, so a collection recording runtime.Version() instead passes this test wherever make check and CI run it; the code review of d233a77 measured that mutant failing only with the binary run under another toolchain. Known and left, as is the row's first cell, which still names two toolchains that one test under one toolchain cannot stage (the semantic review of d233a77). Measured, line count preserved, run against this test: internal/report/document.go emitting toolchain as null fails it"},
	"test-only dependency": {tests: []string{
		"internal/collect:TestTestOnlySurfaceIsTheTestLoadMinusTheRuntimeLoad",
	}},
	"dependency imported by both tests and runtime": {tests: []string{
		"internal/collect:TestTestOnlySurfaceIsTheTestLoadMinusTheRuntimeLoad",
	}},
	"root used by both runtime and tests": {tests: []string{
		"internal/collect:TestRootUsedByRuntimeAndTestsKeepsItsProjectedRow",
		"internal/report:TestSurfaceUnderTestsOnlyReportsTheTestOnlySurface",
	}},
	"test-only route passing through a runtime package": {tests: []string{
		"internal/collect:TestWhoTestOnlyRouteThroughARuntimePackageHasNoFalseOwner",
		"internal/report:TestWhoPackagesRows",
		"cmd/depmag:TestWhoAllPathsCases",
		"cmd/depmag:TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline",
		"cmd/depmag:TestWhoAllPathsKeepsTheFlagOffValues",
	}, reading: "\"computed in G_test\" holds because the subject exists only in G_test; the route's shape is guarded before the owner set is asserted. The --packages clause: testmodes ./... under --tests=only, corp.example/tdep as module and as package, has exactly the row corp.example/tdep naming corp.example/tdep alone, not the runtime package's corp.example/x; the projected rows and G_test owner sets are asserted on onlyrows, onlysurvive and testmodes corp.example/both, an owner at count 0 named in no row. The --all-paths clause, through run() with hand-derived paths (ADR-0008 AC2.2, AC3): onlyrows ./lib --module corp.example/m under --tests=only lists a [[a, m/p3]], c [[c, m/p1], [c, m/p3]] and r [[r, m]], r's path through the runtime package r ending at the runtime package m, listed whole, and the same command under --tests=include lists exactly the same paths (TestWhoAllPathsCases' two onlyrows cases); onlysurvive ./app --package corp.example/m under --tests=only, whose projection is empty, keeps m [[m]] and r [[r, m]] at count 0, and less its two added fields equals the committed flag-off capture whobaseline/12.json.stdout with ADR-0010's producer, ADR-0011's target_locations, ADR-0016's ownerless_origins and unowned_path_origins and ADR-0018's tool_tags and gofips140 inserted (the second; the zero counts and the empty distinct_packages by the third); and on the row's own graph, testmodes ./... --module corp.example/tdep under --tests=only, the one owner tdep lists [[tdep]], x no path. Unprojected paths are the G_test paths: each case also equals the flag-off document less the two fields, whose owners are G_test's"},
	"package variant with imports absent from its base": {tests: []string{
		"internal/collect:TestVariantsAreDistinctInTheGraphAndMergedOnlyWhenReported",
	}},
	"high-package / low-module root": {tests: []string{
		"internal/report:TestThePackageRankingDiffersFromTheModuleRanking",
	}, reading: "rankflip ./cmd/app through Collect, attribution complete, two direct roots and no sharing, each root's sets asserted by membership: corp.example/many has R = L = {many, many/m2, many/m3, many/m4}, its affected and fully removed modules both {corp.example/many}; corp.example/fanout has R = L = {fanout, s1, s2}, its affected and fully removed modules both those three; both retained sets are empty. On that one result the ranking by packages lost puts many first and the rankings by modules fully removed and by affected modules put fanout first, and the surface table, whose default order is LOST first (§6.2), lists many above fanout, against path order, under which fanout sorts first. \"Package ranking\" is read as the order by LOST and \"module ranking\" as the order by a module quantity; the rankings reverse under either of §3.5's two module quantities, so the row's invariant, that the two rankings differ, holds as a reversal"},
	"low-lost / high-shared root": {tests: []string{
		"internal/collect:TestEdgeRemovalFixtureLosesNothing",
	}, reading: "registered on the relation, no size (Owner's ruling of 2026-09-26: Q4e): on edgeremoval through Collect root A loses nothing (L_A empty) against its subtree R_A = {a, c}, all of which is retained through B (S_A^root = {a, c})"},
	"partially shrinking module": {tests: []string{
		"internal/collect:TestPartialModuleFixturePinsSection113",
		"internal/report:TestModuleAccountingKeepsBothQuantities",
	}},
	"multiple binaries": {tests: []string{
		"internal/collect:TestDirectRootsFrontierExtendsThroughReEnteredF0Member",
		"internal/collect:TestDirectRootsFrontierRootFixtureExcludesReEnteredModule",
	}, reading: "jointly: reentry has two main packages; ./cmd/direct has roots {x, y} and ./cmd/reentry has {x}. No single test compares the two"},
	"`internal/scopecheck/testdata/scoping` and `ownersq`, as analyzer-produced target and aggregate `surface` documents": {tests: []string{
		"internal/scopecheck:TestEqualCountsOnePairEachWay",
		"internal/scopecheck:TestOwnersOfQDiffersBehindEqualSets",
		"internal/scopecheck:TestUnchangedIsExitZero",
		"internal/scopecheck:TestDocumentedInvocation",
	}, reading: "the tests collect real surface documents from both fixture modules; scoping pins a pair in each direction, an unchanged target and the documented binary's exit statuses; ownersq pins a changed owner set despite equal root and package sets"},
	"local replace inside the analysis root": {tests: []string{
		"internal/collect:TestWhoReadingsOfDifferentClasses",
		"internal/ownership:TestModuleReplacementStaysVersioned",
		"internal/collect:TestFirstPartyClosureStopsAtLocalReplace",
	}, reading: "mixedlocal's go.mod replaces example.com/ml/tools => ./ext/tools, inside the root, and its module reading is asserted local through Collect (the first); the class on a constructed replacement (ownership); a real replace => ./dep kept out of F0 (the third), which is \"never silently first-party\""},
	"local replace to a vendored fork": {tests: []string{
		"internal/report:TestALocalReplaceToAVendoredForkIsListedAsUnclassified",
		"internal/ownership:TestModuleReplacementStaysVersioned",
	}, reading: "the shape of the owner's ruling of 2026-09-26: Q4f, a replace directive pointing at a directory inside the repository that holds a copy of a third-party module, on vendoredfork, a new fixture: github.com/upstream/lib, required at v1.4.0, is replaced => ./third_party/lib, a directory whose go.mod keeps that upstream path; go 1.24 with no vendor/ directory, so module mode reads the replacement from the tree. Through Collect on ./cmd/app the module is local, decided_by replace-local, not external by its version or path; on the surface screen rendered from that result the external counts are zero and the module is in the unclassified-local bucket, \"Unclassified local modules: 1     (not counted above)\", listed with [replace -> ./third_party/lib] (report); the class of directory replacements on constructed input (ownership). Measured with this change's tests, line count preserved: internal/ownership/classify.go's defaultBasis taking replace-local only at an empty or v0.0.0 version, so that a fork carrying its upstream version is external by version, fails the first test, and on constructed input TestDefaultsAreOrdered and TestModuleReplacementStaysVersioned in internal/ownership; no other test that runs a fixture fails"},
	"local replace outside the analysis root": {tests: []string{
		"internal/report:TestALocalReplaceOutsideTheRootIsLocalAndItsPathIsNeverRendered",
		"internal/report:TestDirectoryReplacementShapes",
	}, reading: "replacewithheld ./cmd/app through Collect, whose example.com/rwout is replaced => ../outside, beside the analysis root: the module is local, decided_by replace-local, and its replacement marked outside the root with no rel_dir and no absolute path in the result (the first). \"Never emitted\" on both human screens that name it, surface and who, rendered from that result: neither carries the analysis root or the outside directory, as spelled or resolved, nor ../outside or the home directory, and surface states the directory as withheld (the first); in the §8.4 document path_withheld is true and rel_dir null (the second). Measured on 5da45d5 with this change's tests, line count preserved: internal/report/surface.go's basisOf printing the replacement's path instead of withholding it fails the first test and no other"},
	"`go.work` workspace, target in one module": {tests: []string{
		"internal/collect:TestAWorkspaceTargetInOneModuleMakesOnlyThatModuleFirstParty",
	}, reading: "localboundary ./cmd/app through Collect, in workspace mode: the first-party modules are exactly [example.com/lb/app], and the sibling member example.com/lb/tools, reachable and reported Main=true by the Go command, is local, decided_by workspace-member. The workspace fixture itself is not used: its ./app/... imports nothing, so no sibling is in that graph and \"siblings are local\" would hold of an empty set"},
	"`go.work` workspace, target spanning two modules": {tests: []string{
		"internal/report:TestAWorkspaceTargetSpanningTwoModulesRecordsBoth",
		"internal/collect:TestExplicitMemberPatternsExcludeTheOutsideMember",
		"internal/collect:TestTargetIsSortedAndDeduplicatedAndTheTypedPatternsAreKept",
		"internal/collect:TestTargetSortsInByteOrderNotPathOrder",
		"cmd/depmag:TestSurfaceTakesAMultiPatternTarget",
		"cmd/depmag:TestImpactSuggestsTheTypedMultiPatternTarget",
		"cmd/depmag:TestEveryPrintedCommandRunsAsPromised",
	}, reading: "onlyownerless/app `./... ../tools/...` under --tests=include through Collect, in workspace mode, the explicit-member-pattern spelling of a spanning target (§4.3.1): the modules owning a matched package are exactly example.com/oo/app and example.com/oo/tools, both first-party decided_by target, and no other module is first-party; the third member example.com/oo/tt, reached only from lib_test, is in the graph and local, decided_by workspace-member; and first_party_modules in the §8.4 document rendered from that result is exactly those two, the field in which the gap reason found the set asserted only on versioned (report). \"Set recorded in the result\" therefore holds under either reading of \"the result\": Collect's return value, as the owner's ruling of 2026-09-26 (second set): Q2 reads it, whose first-party modules are asserted exactly, and the emitted record. --tests=include is what puts tt in the graph: measured on a79de0f with this change's test, under exclude tt is absent and the test fails its guard, so \"other members local\" is asserted of a member that is there, which workoutside, whose outsider is absent, could not do. workoutside asserts its own exact first-party pair, example.com/wo/app and example.com/wo/sib, from its app member (collect). TestTargetIsSortedAndDeduplicatedAndTheTypedPatternsAreKept checks on workoutside that reversed and repeated spellings leave matched packages and graph unchanged, sort and deduplicate rendered target strings, and keep the typed patterns in CommandTarget; TestSurfaceTakesAMultiPatternTarget checks the same target identity in byte-identical surface documents. Byte order is discriminated by TestTargetSortsInByteOrderNotPathOrder on byteorder, a pure workspace whose directories a/b, a-b and lib hold the modules example.com/bo/first, example.com/bo/second and example.com/bo/lib, from its root: ./a/b/... ./a-b/..., typed in path-component order, renders through Collect as [./a-b/..., ./a/b/...], the byte order, while path-component order, matched-package order, owning-module order and go.work use order all put ./a/b/... first; its reversal and a repeat give the same matched packages and graph, with both owning modules first-party decided_by target and lib, which first imports, local decided_by workspace-member. The suggested command is asserted through run() by TestImpactSuggestsTheTypedMultiPatternTarget on onlyownerless/app under --tests=include: for each target, corp.example/t is asserted reachable and not a direct root, and impact's redirect records one `who` command carrying the target arguments as typed, order and repeats kept (../tools/... ./... ./...), or as CommandTarget renders an absolute pattern relative to the working directory, then the subject; the printed line is CommandLine of that vector, and the vector runs, exit 0. TestEveryPrintedCommandRunsAsPromised runs every command printed for the printedTargets entry onlyownerless/app ../tools/... ./... ./... in each print context that drives it"},
	"config promotes local → first-party": {tests: []string{
		"internal/collect:TestPromotingALocalModuleLeavesTheExternalSurfaceUnchanged",
		"internal/collect:TestPromotingALocalModuleExcludesNothing",
	}, reading: "ownerless/app ./cmd/app through Collect, once with no configuration, which it has none of, and once with a written --config asserting its local workspace member example.com/ol/tools first-party (the configuration is test input, as the registry's writtenConfig reading has it, on another repository): with the rule, tools is first-party by assertion, the rule in its rules and in applied_rules, the rule excluding 0 modules and 0 packages and the distinct total zero; the external surface, packages and modules by membership, is the same with and without, and is not empty, corp.example/e and corp.example/e/sub. ownerless discriminates where classified cannot: tools is the only path to corp.example/e, so dropping what a promoted module reaches would shrink the surface, while classified reaches no external package and its own configuration cannot be withheld, a different --config conflicting with it (§4.6). Zero packages excluded through Collect on classified as well, whose sibling its own configuration promotes (the second). The row's invariant, \"the external surface is unchanged\", is the one \"an assertion promoting a `local` module\" states, as the owner's ruling of 2026-09-26 (Q4c) read it and the owner's correction of the row now writes it (DEFECTS.md D37); the assertion recorded is the module's rules and applied_rules"},
	"config promotes local → external": {tests: []string{
		"internal/collect:TestOwnerSetsExternalAssertionMakesARootAndAnOwner",
		"internal/collect:TestOwnerSetsExternalSurfaceBehindALocalBoundaryIsOwnerless",
	}, reading: "the same graph with and without the assertion: without it tools is a local boundary; with it tools is external, a direct root, and R_tools holds its package"},
	"config asserts a versioned module first-party": {tests: []string{
		"internal/collect:TestAVersionResolvedModuleIsExcludedByAnAssertion",
		"internal/report:TestAVersionedModuleAssertedFirstPartyShowsItsExclusionOnTheScreen",
	}, reading: "as \"versioned module asserted first-party\", the same row reached from the configuration cluster (Owner's ruling of 2026-09-26: Q5), on the same tests: versioned ./cmd/v through Collect: corp.example/auth v1.0.0 is first-party by assertion of versioned's own corp.example/* rule, one module and two packages excluded, asserted as figures and as the set behind them, corp.example/auth and corp.example/auth/jwt by membership (collect); on the surface screen rendered from that result, the rule's nonzero exclusion and the distinct total are displayed, read from the result and asserted nonzero first, the external surface reads 0 packages and 0 modules, and corp.example/auth is nowhere on the screen (report). That row's other key closes on the same tests (Owner's ruling of 2026-09-26: Q5). Measured on 5da45d5 with this change's tests, line count preserved: internal/report/report.go's assertions block suppressed whenever the distinct total excludes a package fails the report test and no other"},
	"config pattern matches nothing in this target's graph": {tests: []string{
		"internal/collect:TestAnUnmatchedRuleIsRecordedAndNotFatal",
	}},
	"config pattern matches under both `first_party` and `external`": {tests: []string{
		"internal/collect:TestAPatternUnderBothClassesIsRejectedAtDiscoveryThroughCollect",
		"internal/ownership:TestDiscoveredFailuresAreErrors",
	}, reading: writtenConfig + "; corp.example/auth under both first_party and external, one pattern text under both classes (Owner's ruling of 2026-09-26: Q4a): refused at discovery naming the pattern and both classes, with no result, and not as a classification finding, a candidate conflict or containment, or the no-module refusal (collect); the same refusal on a discovered file written to a temporary directory (ownership). The written configuration carries it by the argument of the owner's ruling of 2026-09-27, gap batch 2: 6c, made there for \"the same pattern text twice within a class\": the row rejects the pattern, not the file's provenance, and load validates every pattern whatever the origin. The row's invariant, \"rejected as conflicting\", names no exit code, so none is registered"},
	"config pattern not aligned to a path boundary": {tests: []string{
		"internal/collect:TestAPatternNotAlignedToAPathBoundaryIsRejectedAtDiscovery",
	}, reading: writtenConfig + "; first_party example.com/company*, a trailing partial element: refused at discovery naming the pattern as malformed, with no result, and not as a classification finding, a candidate conflict or containment, or the no-module refusal. Read under §4.6's pattern language: `*` only as the final path element, and a `/*` pattern never matches mid-element, so a trailing partial element is a malformed pattern, which §4.6 makes fatal at discovery as a property of the file alone; the real pipeline is what registers it (Owner's ruling of 2026-09-26: Q1). The written configuration carries it by the argument the owner's ruling of 2026-09-27, gap batch 2: 6c, makes for \"the same pattern text twice within a class\": that row rejects the pattern, not the file's provenance, and validation runs inside load whatever the origin. It holds here for the same reason: §4.6's block \"Fatal at discovery — a property of the file alone\" names two properties, the repeated pattern and the malformed pattern, and this row is the second; §4.6's paragraph on what discovery may reject lists both among the file's properties, beside invalid JSON and a schema violation. internal/ownership's Discover reaches load for an explicit file, a single discovered candidate and a merged one alike, and load's parse validates every pattern before it accepts a configuration; and the test reads neither sources nor path, the only result fields the origin decides, while its message assertion leaves out the error's locator prefix, which the origin also decides. The row's invariant, \"rejected\", names no exit code, so none is registered. exa*mple.com/x and example.com/*/x, asserted on constructed discovery input by internal/ownership's TestDiscoveredFailuresAreErrors, do not end in `*`, so they are refused whether or not the path-boundary rule is enforced and do not discriminate the mutant below. The gap reason's internal/ownership/config.go mutant accepting any trailing `*` passed every test when measured by review at a281614 and again at abb77f3 (relayed from that gap reason). Rebuilt as validPattern's suffix test \"/*\" changed to \"*\", line count preserved, it now dies: measured on 2ceefb8 with this test, `go test ./...` fails this test and no other"},
	"staging-module monorepo": {tests: []string{
		"internal/report:TestAStagingMonorepoNeedsItsConfiguration",
	}, reading: "two new fixtures, one per way a staging module reaches the build, each a root module and four staging modules under its prefix replaced into ./staging/src, two of them importing a vendored corp.example/auth, go 1.24 with a vendor/ directory: stagingmono through the root's replace directives alone, in vendor module mode; and stagingwork, in the shape the owner ruled the row needs (owner's ruling of 2026-10-03, gap batch 5: 2), used by go.work and also named by the root's replace directives, as the corpus pilot's large repository has them, vendored by `go work vendor`, in vendor mode within a workspace; there Go reports each staging module as a main module with no replacement, so the replace directives do not decide which code is built. \"Large\" is every staging module (owner's ruling of 2026-10-03, gap batch 5: 3). Both arms through Collect on ./cmd/app, for each fixture. Without configuration: exactly the four staging modules are local, decided_by replace-local on stagingmono; on stagingwork the class alone is asserted. DepMag records workspace-member there, following Go's report; §4.3's order, target > replace-local > version > workspace-member, would give replace-local if a replace directive Go does not apply counted, found by the code review of 42fa6d7; the owner has ruled that the implementation is right and §4.3 defective for this case, filed as DEFECTS.md D42, and the basis stays unpinned until the specification is edited. The row's invariant needs only the class, which is local either way; ownership_complete is false with no direct root; and the surface screen shows \"Unclassified local modules: 4     (not counted above)\" listing each. With a configuration asserting the prefix first-party, written by the test outside the analysis root and passed as --config (test input, as the registry's writtenConfig reading has it, on another repository): every staging module is first-party, decided_by assertion, and none is local; ownership_complete is true with no unresolved boundary and no ownerless package; the surface's roots are exactly corp.example/auth reaching corp.example/auth and corp.example/auth/jwt; and no unclassified bucket is shown. \"Correct surface\" is read as that: the external packages, every package of a module outside the prefix, are the same two in both arms, owned by a direct root only with the configuration. Measured with this change's tests, line count preserved, each in go test ./...: internal/ownership/classify.go declining a first_party assertion on a module whose default basis is replace-local fails the stagingmono configured arm, and on constructed input TestLocalMayBeAssertedEitherWay in internal/ownership, and no other test; declining it where the default basis is workspace-member fails the stagingwork configured arm and seven tests on other workspace fixtures in internal/collect and internal/report"},
	"`golang.org/x/*`": {tests: []string{
		"internal/report:TestGoXIsCountedExternalAndGroupedSeparately",
	}},
	"a module path adjacent to the group prefix": {tests: []string{
		"internal/report:TestGroupingUsesThePatternBoundary",
		"internal/report:TestGoXIsCountedExternalAndGroupedSeparately",
	}},
	"reverse sole-owned module": {tests: []string{
		"internal/collect:TestWhoSoleOwnedModule",
		"cmd/depmag:TestWhoSoleOwnedCondition",
		"cmd/depmag:TestWhoAllPathsCases",
		"internal/reach:TestAllPathsDoesTheSelectedStrategysWork",
	}, reading: "the clause without --all-paths, through run() with the sentence written from ADR-0017, in TestWhoSoleOwnedCondition: every path from the owner must be eliminated, beside one shortest path, on vendorplain corp.example/auth (two paths), diamond corp.example/y (three paths from one head), sharedmodule corp.example/a (one path) and the package corp.example/y/p1; not on sharedmodule corp.example/y, two owners, nor on an incomplete sole owner; an owned copy of vendorplain with the shown path removed still reaches the module, and one with both imports removed does not. The --all-paths clause, through run() with hand-derived paths (ADR-0008 AC2.4, AC6), in TestWhoAllPathsCases, whose screen comparison replaces only each owner's path block and, where stated, the sole-owned sentence of the flag-off screen, byte for byte: a complete sole owner with more than one listed path prints the sentence that every listed path must be eliminated, on vendorplain corp.example/auth [[auth], [auth/jwt]], partialdepfixed example.com/ext2 (two paths of example.com/ext), diamond corp.example/y as module and as package (three paths of a) and nested corp.example/y (r's [[r/a, y], [r, r/a, y]]); the sole-owned sentence with one listed path, on localdownstream corp.example/e and on testmodes corp.example/x under --tests=include, whose two heads x and x [app.test] are both subject nodes and print alike, so are counted once; and the qualified condition on an incomplete sole owner with two listed paths, an owned copy of whoincomplete whose cmd/app imports only b and tools. Each owner's paths are exactly the stated ones in §8.4's order, and the owners exactly the stated ones, so no other owner's path is listed. The diamond's paths are also asserted where the walk is observed (internal/reach)"},
	"reverse shared module": {tests: []string{
		"internal/collect:TestWhoSharedOwnerFixture",
		"internal/report:TestWhoScreensTakeTheSpecsShapes",
		"internal/report:TestWhoPackagesRows",
		"internal/report:TestWhoPackagesAgreesWithTheDocuments",
		"cmd/depmag:TestWhoAllPathsCases",
		"cmd/depmag:TestWhoAllPathsKeepsTheFlagOffValues",
		"internal/reach:TestAllPathsDoesTheSelectedStrategysWork",
	}, reading: "the --packages clause: sharedmodule ./cmd/app corp.example/y has the rows y/p1 naming a and y/p2 naming b, exactly; root order within a row on whoincomplete corp.example/y (y/p1 naming a then b), an ownerless row in its place between owned rows on onlyrows corp.example/m under --tests=include and --tests=only, its one row under exclude; the union over variants on localvariant corp.example/e; TestWhoPackagesAgreesWithTheDocuments holds every module subject's rows to distinct_packages and to the surface join. The --all-paths clause, through run() with hand-derived paths (ADR-0008 AC2.1, AC5, AC6), each owner's paths exactly and in §8.4's order, the owners exactly the flag-off ones: through another root's head on edgeremoval corp.example/c, b [[b, a, c]] beside a [[a, c]]; through no node of F0 on variantorder ./a/... corp.example/z under --tests=include, x [[x, w, example.com/vo/m, z/a], [x, w, zz.example/k, z/b]], whose first path passes the variant m [a/t.test] of an F0 package and whose second is reached from both of x's heads and listed once, while the routes that re-enter F0 at m or a/t [a/t.test] are not listed; deadf0, where neither r nor s lists a route through the diamond, which reaches y only through F0's f; whoincomplete corp.example/y. Each case's flag-on document less paths_reported and paths equals the flag-off one as a JSON value, so every shortest_path and requires_all_ownership_paths is as without the flag, and each shortest_path is asserted among its owner's paths and as long as the first (TestWhoAllPathsCases); variantorder's x keeps its breadth-first shortest_path [x, w, zz.example/k, z/b] while paths[0] differs, and requires_all_ownership_paths is true on whoincomplete with and without the flag (the second). Paths end at the first subject node: partialdepfixed example.com/ext lists [[ext/p]] though ext/q is also a subject package (the first). internal/reach observes the walk that produces them on deadf0 and variantorder"},
	"reverse package query": {tests: []string{
		"internal/collect:TestWhoPackageQueryIsExactPackageOwnership",
		"internal/report:TestWhoPackagesRows",
	}, reading: "the --packages clause: onlyrows ./lib under --tests=include, --package corp.example/m/p3 has one row naming a and c, not its module's four, and corp.example/m/p2 one ownerless row; onlysurvive ./app under --tests=only, --package corp.example/m has no row while its owners stay listed at 0"},
	"ambiguous module/package subject, at least one reading external": {tests: []string{
		"internal/collect:TestWhoAmbiguousSubjectDemandsAKind",
		"internal/collect:TestWhoReadingsOfDifferentClasses",
		"cmd/depmag:TestWhoMixedClassNamesThroughRun",
	}},
	"`local` `who` subject on a direct root's path": {tests: []string{
		"cmd/depmag:TestWhoAnswersANonExternalSubjectARootPathReaches",
	}},
	"`who` name whose package and module readings are both non-external and differ in class": {tests: []string{
		"cmd/depmag:TestWhoMixedClassNamesThroughRun",
		"internal/collect:TestWhoReadingsOfDifferentClasses",
	}, reading: "the mixedlocal case: exit 0, no suggested command, each reading printed with its class (cmd); SubjectNotExternal with both readings (collect)"},
	"standard-library `who` subject, under `--tests=include` or `--tests=only`": {tests: []string{
		"cmd/depmag:TestWhoAnswersANonExternalSubjectEndToEnd",
		"cmd/depmag:TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions",
		"internal/report:TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions",
	}, reading: "include through run (dupimport testing); only through run and on the screen"},
	"build tags": {tests: []string{
		"internal/collect:TestContextDetection",
		"cmd/depmag:TestToolTagsAreRecordedWithTheFilesTheySelect",
		"cmd/depmag:TestGOFIPS140IsRecordedWithTheFilesItSelects",
	}, reading: "the first clause on the tags fixture (the first). The other two on tooltags ./cmd/app for linux, through run() in both formats, the third-party packages written out and the tool tags compared with the Go command's own list (ADR-0018). The level: GOAMD64=v3 against v1 adds corp.example/level3 and the tool tags amd64.v2 and amd64.v3 and nothing else. The experiment: GOEXPERIMENT=nogreenteagc against unset drops corp.example/greentea and goexperiment.greenteagc and nothing else (the second). The frozen version: GOFIPS140=v1.0.0 against unset adds corp.example/frozen, gofips140 going from off to v1.0.0 with tags and tool_tags equal (the third). \"Together\" has its nearest counterexamples there too: settings that select no other file and leave tool_tags as they were, a level in a GOENV file only and an unknown one among them, and GOFIPS140 values that select the same files and are still recorded as given"},
	"cgo / GOOS-specific dependency": {tests: []string{
		"internal/collect:TestReachabilityFollowsGOOSAndCgo",
		"internal/collect:TestContextDetection",
	}, reading: "both arms, cgo and GOOS being different mechanisms (Owner's ruling of 2026-09-26: Q4d), on contextroots ./cmd/app through Collect, each flag given both values explicitly and the other held fixed, so neither arm rests on the host's defaults: corp.example/l/sub, imported only from app_linux.go, is reached under --goos=linux and not under --goos=darwin; corp.example/n/sub, imported only from nocgo.go (`//go:build !cgo`), is reached under --cgo=0 and not under --cgo=1; each by membership, with the effective GOOS and CGO_ENABLED recorded (the first). Both are third-party packages, which the gap reason's \"the package that changes is runtime/cgo\" said the cgo arm lacked; on the cgo fixture runtime/cgo follows CGO_ENABLED as well (TestContextDetection). Measured on a79de0f with this change's tests, line count preserved: internal/collect/collect.go passing go list the context's environment without its GOOS entry, `runner.With(ctx.Environ()[1:]...)`, fails the first test's GOOS arm and no other test in go test ./...; dropping GOOS inside internal/buildctx/buildctx.go's Environ instead is also caught by internal/buildctx's own TestContextRendersItselfBackOntoTheGoCommand, so it shows nothing about the new test"},
	"absolute paths in `go list` output": {tests: []string{
		"internal/collect:TestNoMachineLocalPathsInOutput",
		"internal/report:TestNoMachineLocalPathInADocument",
		"cmd/depmag:TestDiagnosticsCarryNoMachineLocalPath",
	}, reading: "go list always reports absolute Dir and GOROOT paths, so every fixture is this fixture"},
	"workspace analysed from a directory inside another module": {tests: []string{
		"internal/collect:TestAnalysisRootIsTheWorkspaceRootNotTheEnclosingModule",
	}, reading: "it runs the real toolchain's go env on the real workspace fixture and asserts analysisRoot, the function Collect takes its root from, rather than Collect itself. It skips where GOMOD already names the workspace root; measured running, not skipping, in the agent sandbox"},
	"config at the analysis root only": {tests: []string{
		"internal/collect:TestClassificationAppliesTheDiscoveredConfiguration",
	}},
	"config in the target's owning module only": {tests: []string{
		"internal/collect:TestAConfigInTheOwningModuleOnlyIsSelected",
	}, reading: "cfgmember ./a/... through Collect: member a, whose directory is not the analysis root, carries the only file, and the analysis root none, so \"owning module only\" is told apart from \"analysis root only\" (the shortfall under Owner's ruling of 2026-09-26: Q3). Selected: sources exactly module example.com/cfm/a, path a/.depmag.json, the file's digest. The gap reason's collect.go mutant blanking the Dir of every matched module distinct from the analysis root before Discover, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one; it also fails the four other new tests whose fixtures place a file in a matched module distinct from the analysis root: TestAConfigAtTheRootAndInTheOwningModuleConflicts, TestTwoCandidatesAndAMatchingConfigStillConflict, TestAConfigDifferentFromTheSingleCandidateConflicts and TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath"},
	"config at the analysis root and in the owning module": {tests: []string{
		"internal/collect:TestAConfigAtTheRootAndInTheOwningModuleConflicts",
	}, reading: "cfgroot ./b/... through Collect: the analysis root's file and member b's are two distinct candidates; the conflict names exactly workspace:.depmag.json and module:example.com/cfr/b:.depmag.json, and no result is returned. The gap reason's mutant blanking the Dir of every matched module distinct from the analysis root, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one; it also fails the four other new tests whose fixtures place a file in a matched module distinct from the analysis root: TestAConfigInTheOwningModuleOnlyIsSelected, TestTwoCandidatesAndAMatchingConfigStillConflict, TestAConfigDifferentFromTheSingleCandidateConflicts and TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath. " + exitByClass},
	"config only in a workspace member owning no matched package": {tests: []string{
		"internal/collect:TestAConfigOnlyInAMemberOwningNoMatchedPackageIsNotACandidate",
	}, reading: "cfgmember ./c/... through Collect: c imports member a, which carries a file and owns no matched package; no configuration is selected and the analysis succeeds. The gap reason's collect.go mutant adding reachable workspace members to Discover's MatchedModules, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one. A broader reconstruction, adding them inside matchedModules, also moves the first-party set and is killed by many existing tests, so it is not the one reported"},
	"two candidates plus a matching `--config`": {tests: []string{
		"internal/collect:TestTwoCandidatesAndAMatchingConfigStillConflict",
	}, reading: "cfgroot ./b/... with --config naming member b's own file, through Collect: conflict anyway, naming both discovered candidates, workspace and module example.com/cfr/b, and no result is returned; the row says nothing of --config's locator, so its absence is not asserted. The gap reason's blanking mutant, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one, since with b's candidate gone the conflict is between the analysis root's file and --config instead; it also fails the four other new tests whose fixtures place a file in a matched module distinct from the analysis root: TestAConfigInTheOwningModuleOnlyIsSelected, TestAConfigAtTheRootAndInTheOwningModuleConflicts, TestAConfigDifferentFromTheSingleCandidateConflicts and TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath. " + exitByClass},
	"`--config` missing / unreadable / malformed": {tests: []string{
		"internal/collect:TestAnExplicitConfigMissingUnreadableOrMalformedIsRefusedEachDistinguished",
		"internal/ownership:TestExplicitFailures",
		"cmd/depmag:TestExitCodes",
	}, reading: writtenConfig + ", for the unreadable and malformed cases; the missing case names a file the test never writes, in a directory it owns. Through Collect: missing, unreadable (mode 000, the test's own file, its mode restored on cleanup; that subtest alone is skipped where such a file is still readable, as when running as root) and malformed (not JSON) are each refused with no result, and not as a candidate conflict, containment, a classification finding or the target; \"each distinguished\" is three pairwise distinct diagnostics, each naming --config and carrying its own condition, \"no such file\", \"permission denied\" or \"not a valid configuration\", and neither of the others', each checked as that bare condition (collect). Measured with this test, line count preserved: internal/ownership/config.go's load prefixing every read error with \"no such file, or\" fails it on the unreadable case; missing and a directory on constructed discovery input (ownership). Exit 2: main.go returns exitError for every error Collect returns, the reading exitByClass states, and TestExitCodes drives that branch; measured on a79de0f with a binary built from it, on vendorplain ./..., all three exit 2. The unreadable diagnostic printed the file's absolute path, which is DEFECTS.md D27, until DEFECTS.md D29 was fixed: this file lies outside the analysis root and its read fails, so it is now named by the file name typed and the read error, without the path, which internal/ownership's TestAnUnreadExplicitConfigurationIsNamedByItsFileName asserts and this test does not. An explicit file whose stat or resolution fails before the read is still named with the operating system's error whole, path included. The gap reason's pointer to a locator assertion is kept in DEFECTS.md D29, under *Two pointers*"},
	"discovered config unreadable / a directory / invalid JSON / malformed pattern": {tests: []string{
		"internal/collect:TestADiscoveredConfigThatCannotBeUsedIsRefusedThroughCollect",
		"internal/ownership:TestDiscoveredFailuresAreErrors",
		"internal/ownership:TestADiscoveredConfigThatCannotBeReadIsAnError",
		"cmd/depmag:TestExitCodes",
	}, reading: "a temporary copy of vendorplain with the configuration written into it, the committed fixture plus the configuration, counts as the real repository fixture the rule requires (owner's ruling of 2026-10-03, gap batch 5: 1). vendorplain carries no configuration and ./... on the copy succeeds with none selected; with a .depmag.json added at its module root, which is the analysis root and the root of example.com/vend, the module owning every matched package, discovery finds it as that module's candidate. Through Collect on ./...: unreadable (mode 000, the copy's own file; that subtest alone is skipped where such a file is still readable), a directory, invalid JSON and a malformed pattern are each refused with no result, naming module:example.com/vend:.depmag.json and its own condition, and not as a candidate conflict, containment, a classification finding or the target (collect); the same four, and more, on constructed discovery input (ownership). Never \"no configuration\": with no result returned, nothing proceeds without the file. Exit 2: main.go returns exitError for every error Collect returns, the reading exitByClass states, and TestExitCodes drives that branch; measured with a binary built from efe3f3d's product code on such copies, all four exit 2. Measured with this change's tests, line count preserved: internal/collect/collect.go returning a discovery error only when --config is given or it is a conflict or containment, so that a discovered file failing on its own is dropped, fails the first test's four refusal cases and no other test in go test ./.... The unreadable diagnostic prints an absolute path, DEFECTS.md D27"},
	"discovered candidate resolving outside its own candidate root": {tests: []string{
		"internal/collect:TestACandidateEscapingItsRootIsRejectedBeforeDeduplication",
		"cmd/depmag:TestExitCodes",
	}, reading: exitByClass + "; on copies of cfgescape, a workspace whose members a, b and c each own a package matched by example.com/esc/..., so each module root is a candidate, in that order. As committed, b carries a configuration and a and c none, and Collect selects b's file with sources [module example.com/esc/b] alone. In each of two copies one escaping candidate is written, a symbolic link onto b's file, from a and from c: the committed fixture plus the configuration (owner's ruling of 2026-10-03, gap batch 5: 1). In each, Collect returns no result and a ContainmentError naming that member's candidate, not a candidate conflict. Why the fixture discriminates \"before deduplication\": each link resolves onto the one legitimate candidate, so a deduplication run first would merge it into b's candidate as a second origin of one file. A containment check run after it, on one origin per file, misses c's link if it keeps the first origin and a's if it keeps the last, so with a link on each side either order fails one case; ADR-0001 orders containment first so that an escaping file \"never reaches deduplication, where it could otherwise be silently merged with a legitimate candidate it happens to resolve onto\". Measured in gap batch 6: internal/ownership/config.go's discovered merging a containment-refused candidate whose file resolves onto a survivor, line count preserved, fails the case from c; a discovered deduplicating first and checking containment on the first origin of each file fails the case from c, and on the last origin fails the case from a; each passes every test in internal/ownership, TestContainmentPrecedesDeduplication among them, whose only candidate has nothing to merge into. The one-link form at f3d55fa missed the last-origin order, found by the semantic review of b3d7e21"},
	"`go.work` containing `use .`, analysis root and module root one directory": {tests: []string{
		"internal/collect:TestUseDotIsOneCandidateWithBothOrigins",
	}, reading: "cfgroot ./cmd/app through Collect: go.work holds `use .`, the root module's directory is the analysis root, and its one file is selected with sources exactly workspace then module example.com/cfr, path .depmag.json. The gap reason's collect.go mutant dropping the workspace origin when a matched module's directory is the analysis root, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one"},
	"`--config` different from the single candidate": {tests: []string{
		"internal/collect:TestAConfigDifferentFromTheSingleCandidateConflicts",
	}, reading: "cfgmember ./a/... with --config a written file outside the analysis root, through Collect: the conflict names exactly member a's module locator and a --config locator, and no result is returned. The gap reason's collect.go mutant letting --config silently win over a discovered file, rebuilt as dropping every discovered candidate when --config is given (WorkspaceActive false, MatchedModules nil), line count preserved: it survives every test older than 9c02c85; at 9c02c85 it fails TestAConfigEqualToTheCandidateByRealPathIsAccepted, and at 077489d it fails exactly that test, this one and TestTwoCandidatesAndAMatchingConfigStillConflict. The --config locator was asserted by its prefix alone while DEFECTS.md D29 was open; since its fix it is asserted whole, \"--config config.json\", the file name typed after a space, because neither file is read before the conflict is reported. " + exitByClass},
	"workspace `use` naming a module outside the analysis root": {tests: []string{
		"internal/collect:TestAWorkspaceMemberOutsideTheRootIsACandidateWithNoPath",
	}, reading: "cfgmember ../cfgoutside/... through Collect: go.work uses ../cfgoutside, outside the analysis root, which carries a file; selected with sources exactly module example.com/cfgout, no path in the record or its JSON, and the file's digest. No mutant was named; a collect.go mutant blanking the Dir of matched modules outside the analysis root, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one"},
	"dependency, reachable and not matched, carrying `.depmag.json` in the module cache": {tests: []string{
		"internal/collect:TestADependencyConfigInTheModuleCacheIsNeverACandidate",
	}, reading: "cfgmodcache ./cmd/app through Collect, not vendored: its one dependency, corp.example/cached v1.0.0, is put into a new module cache by the Go command from a file-system proxy the test writes, and Collect then reads it under the offline contract, GOPROXY=off, from that cache. Its file there asserts corp.example/* first-party; no configuration is selected, and the module stays external, decided by version. No mutant was named; a collect.go mutant adding reachable versioned, unreplaced modules with a directory to Discover's MatchedModules, measured on 9c02c85 with the tests of 077489d, line count preserved: it survives every test older than 077489d and fails this one"},
	"`--config` equal to the single candidate by real path": {tests: []string{
		"internal/collect:TestAConfigEqualToTheCandidateByRealPathIsAccepted",
	}, reading: "through Collect on versioned ./..., whose .depmag.json is the single discovered candidate, with --config a symbolic link outside the analysis root naming that file: lexically different, one real path. Accepted, sources exactly module example.com/vend then explicit, path .depmag.json, digest the bytes' sha256. Measured with this test's commit, 9c02c85, line count preserved: an internal/ownership config.go mutant resolving only the --config file's directory, not the file, survives every test older than 9c02c85 and fails this one with a conflict"},
	"`--config` outside the analysis root": {tests: []string{
		"internal/collect:TestAConfigOutsideTheAnalysisRootHasNoPathAndNoOwner",
		"internal/report:TestAConfigurationDeclaringNothingIsEmitted",
	}, reading: "the result record's config, by the owner's ruling of 2026-09-27: B3. The reasons are the owner's, from the ruling text: the invariant names record fields, as the sibling \"workspace `use` naming a module outside the analysis root\" does with `sources`, and \"locators\" in this cluster means how a configuration is identified in the result, which is §4.6's subject, not how it is rendered in a diagnostic. The ruling holds only while the record's digest is not taken over the path: measured at 6cc6dcd, it is the 64-character sha256 of the file's bytes, equal for one file at two paths, while the diagnostic locator `--config:<8 hex>` hashed the real path (DEFECTS.md D29, not this row's). Since D29's fix, an invalid file outside the root is named in diagnostics by the same 64-character digest of its bytes, and one not read, or not readable, by the file name typed. the owner named internal/ownership's config_test.go:320 (the shared digest line) and :119 (length only) as keeping that true; for an explicit file outside the root the collect test here is the guard, asserting the digest equal to the bytes' sha256. versioned's committed .depmag.json given as --config to vendorplain ./..., whose root does not contain it, has no path, sources exactly the explicit one with no owner, the digest the file's sha256, and is applied (collect); the §8.4 document of an empty configuration written outside twotargets has no path, the explicit source with no owner, and a digest (report)"},
	"one configuration, a pattern matching in one target and not another": {tests: []string{
		"internal/collect:TestOneConfigurationMatchesInOneTargetAndNotAnother",
	}, reading: "classified's workspace configuration, one digest for both targets: ./app/cmd/app applies both sibling rules, and ./tools/..., whose graph holds no sibling, succeeds with every declared rule unmatched and none applied"},
	"a module matched by patterns of both classes": {tests: []string{
		"internal/collect:TestAModuleMatchedByBothClassesIsFatalThroughCollect",
		"internal/ownership:TestBothClassesIsFatal",
		"cmd/depmag:TestExitCodes",
	}, reading: writtenConfig + "; first_party corp.example/* and external corp.example/auth: the one both-classes finding, on corp.example/auth with both rules, and no result. " + exitByClass},
	"a target-owning module asserted external": {tests: []string{
		"internal/ownership:TestTargetOwningAssertedExternalIsFatal",
		"internal/collect:TestExternalAssertionOnATargetOwningModuleIsStillFatal",
		"cmd/depmag:TestExitCodes",
	}, reading: exitByClass},
	"a version-resolved module asserted first-party": {tests: []string{
		"internal/ownership:TestVersionedAssertedFirstParty",
		"internal/ownership:TestAppliedRulesIsDerivedFromProvenance",
		"internal/collect:TestAVersionResolvedModuleIsExcludedByAnAssertion",
	}},
	"a version-resolved module asserted external": {tests: []string{
		"internal/collect:TestAVersionResolvedModuleAssertedExternalIsDecidedByTheAssertion",
		"internal/collect:TestEveryBasisAppearsInARealGraph",
	}, reading: writtenConfig + "; both halves of \"class unchanged\" in the first test, by name: corp.example/auth v1.0.0 on vendorplain ./... is external and decided_by version with no configuration, and external, decided_by assertion, the rule in its provenance and in applied_rules, nothing excluded, with external corp.example/auth. The second test shows version produced by a real graph at all"},
	"two distinct same-class rules matching one module": {tests: []string{
		"internal/collect:TestClassificationAppliesTheDiscoveredConfiguration",
		"internal/ownership:TestOverlappingSameClassRulesAreRecordedNotRejected",
	}, reading: "on classified through Collect, the sibling carries both first_party rules in canonical order and one overlapping finding names it with two rules (collect); both in applied_rules and the finding naming both rules on constructed input (ownership)"},
	"the same pattern text twice within a class": {tests: []string{
		"internal/collect:TestTheSamePatternTwiceWithinAClassIsRejectedAtDiscovery",
		"internal/ownership:TestDuplicateIsNotAnOverlapFinding",
	}, reading: writtenConfig + "; corp.example/* twice under first_party: refused naming the duplicate and its class, not as a classification finding, and no result"},
	"a module both version-resolved and locally replaced": {tests: []string{
		"internal/collect:TestAVersionedModuleReplacedLocallyIsDecidedReplaceLocal",
		"internal/report:TestALocalReplaceToAVendoredForkIsListedAsUnclassified",
	}, reading: "matchednotreachable's example.com/dep, looked up by module path: required at v0.0.0, the placeholder version a directory replace carries, and replaced => ./dep; both present, and decided_by replace-local, with no configuration selected (the first). vendoredfork's github.com/upstream/lib through Collect (the second): required at the real version v1.4.0 and replaced => ./third_party/lib, and decided_by replace-local; vendoredfork carries no configuration, so the default order decides it. The second is what a version-sensitive default needs: measured in gap batch 6, line count preserved, internal/ownership/classify.go's defaultBasis taking replace-local only at an empty or v0.0.0 version passes the first and fails the second"},
	"real graphs together exercising every `DecidedBy` value": {tests: []string{
		"internal/collect:TestEveryBasisAppearsInARealGraph",
	}, reading: "four Collect runs - versioned, vendorplain, classified, matchednotreachable - and no reclassification over a hand-built Input: version comes from vendorplain ./..., the vendored module with no configuration, and every module of every run carries a basis"},
	"a module classified by default": {tests: []string{
		"internal/ownership:TestDefaultCarriesNoRules",
		"internal/collect:TestTheSameModuleIsExternalWithoutTheAssertion",
		"internal/report:TestEveryListIsEmittedAndEveryFieldIsPresent",
	}, reading: "in the §8.4 document every module not decided by assertion has exactly module, class, decided_by, version and replace (report)"},
	"several fatal findings at once": {tests: []string{
		"internal/collect:TestSeveralFatalFindingsAreAllReportedInOrderWithNoResult",
		"internal/ownership:TestEveryFatalFindingIsReportedInOrder",
		"cmd/depmag:TestExitCodes",
	}, reading: writtenConfig + "; three findings over two modules, corp.example/auth by both classes and the target-owning example.com/vend by both classes and asserted external, in §9.1.1 order as findings and in the one diagnostic's text, and no result. " + exitByClass},
	"an invalid configuration": {tests: []string{
		"internal/collect:TestAnInvalidConfigurationReturnsNoResult",
		"internal/ownership:TestFatalProducesNoResult",
	}, reading: "\"the result\" is Collect's return value (Owner's ruling of 2026-09-26 (second set): Q2), asserted nil beside the fatal error on the real case, assertedexternal analysed from its tools member (collect); the class alone on constructed input (ownership). A result returned beside the error would carry modules build left unclassified, so asserting that no module is classified would not have caught it"},
	"`applied_rules` against per-module provenance": {tests: []string{
		"internal/collect:TestAppliedRulesAreTheDeclaredRulesInModuleProvenance",
		"internal/ownership:TestAppliedRulesIsDerivedFromProvenance",
	}, reading: "through Collect on four committed configurations - classified, versioned, assertedexternal/app (an external assertion) and testmodes under assert-x.json - and on a written configuration applying both classes, its external rule first in the file (see writtenConfig): applied_rules equals the declared rules found in module provenance, in canonical rule order, first_party before external, and decided_by is assertion exactly where rules are present"},
	"two overlapping `first_party` rules on one versioned module": {tests: []string{
		"internal/collect:TestTwoOverlappingFirstPartyRulesOnOneVersionedModule",
		"internal/ownership:TestExclusionsOverlapAndDoNotSum",
	}, reading: writtenConfig + "; first_party corp.example/* and corp.example/auth on corp.example/auth v1.0.0: each rule 1 module and 2 packages, the distinct total 1 and 2, below the sums, and the set behind it by membership"},
	"an assertion on an already-first-party module": {tests: []string{
		"internal/report:TestFirstPartyModulesAreTheModulesOwningAMatchedPackage",
		"internal/ownership:TestAppliedRulesMayExcludeNothing",
	}, reading: "applied, which §4.6 defines as deciding a module: versioned's target-owning example.com/vend asserted first-party runs through Collect and is decided_by assertion (report); zero packages excluded on constructed input (ownership), beside it"},
	"an assertion promoting a `local` module": {tests: []string{
		"internal/collect:TestPromotingALocalModuleLeavesTheExternalSurfaceUnchanged",
		"internal/collect:TestPromotingALocalModuleExcludesNothing",
	}, reading: "ownerless/app ./cmd/app through Collect, once with no configuration, which it has none of, and once with a written --config asserting its local workspace member example.com/ol/tools first-party (the configuration is test input, as the registry's writtenConfig reading has it, on another repository): with the rule, tools is first-party by assertion, the rule in its rules and in applied_rules, the rule excluding 0 modules and 0 packages and the distinct total zero; the external surface, packages and modules by membership, is the same with and without, and is not empty, corp.example/e and corp.example/e/sub. ownerless discriminates where classified cannot: tools is the only path to corp.example/e, so dropping what a promoted module reaches would shrink the surface, while classified reaches no external package and its own configuration cannot be withheld, a different --config conflicting with it (§4.6). Zero packages excluded through Collect on classified as well, whose sibling its own configuration promotes (the second). The same tests serve \"config promotes local → first-party\" (Owner's ruling of 2026-09-26: Q4c)"},
	"an analysis with no findings and no applied rule": {tests: []string{
		"internal/ownership:TestEmptyListsAreEmittedNotOmitted",
		"internal/collect:TestEmptyClassificationListsAreEmitted",
		"internal/report:TestEveryListIsEmittedAndEveryFieldIsPresent",
	}, reading: "in every §8.4 document, twotargets with no configuration among them, applied_rules, unmatched_rules and overlapping are present and never null (report)"},
	"a configuration declaring nothing": {tests: []string{
		"internal/collect:TestAConfigurationDeclaringNothingIsKept",
		"internal/report:TestAConfigurationDeclaringNothingIsEmitted",
	}, reading: "an empty configuration written outside the analysis root: Collect keeps it, declared_rules non-nil and empty (collect, on vendorplain); the §8.4 document for twotargets carries config with declared_rules [] whatever Result.Config holds (report)"},
	"matched vs depended": {tests: []string{
		"internal/collect:TestMatchedIsNotTheSameAsDepended",
	}},
	"two patterns into different modules": {tests: []string{
		"internal/collect:TestMultiPatternAcrossModulesUnionsTheSeed",
	}, reading: "workspace/app through Collect, ./... and ../sibling/... in both argument orders: matched_packages is exactly the union of what each pattern matches when collected alone, [example.com/ws/app/cmd/app example.com/ws/sibling], in canonical package order (§8), so a lost, added or reordered entry fails; the union is asserted on matched_packages and not on F0, as the owner's ruling of 2026-09-27, gap batch 1: 4b requires to close the row. \"Deduplicated\" is vacuous for two patterns into different modules, whose resolutions are disjoint (the same ruling); deduplication is what \"overlapping patterns\" tests"},
	"overlapping patterns": {tests: []string{
		"internal/collect:TestOverlappingPatternsSeedAPackageOnce",
	}},
	"test-aware seeds over a real `go list` graph, target `./a`": {tests: []string{
		"internal/collect:TestTestAwareSeedsOverARealGoListGraph",
		"internal/collect:TestSeedSignalsAsGoListReportsThem",
	}, reading: "which clause seeds each package follows from its Match, ForTest and DepOnly as go list reports them (the second test) and the seed set (the first)"},
	"the same test-aware fixture, target `./...`": {tests: []string{
		"internal/collect:TestClauseOneIgnoresDepOnly",
		"internal/collect:TestSeedSignalsAsGoListReportsThem",
	}},
	"`all` as the target": {tests: []string{
		"internal/collect:TestReservedNamesAreRefusedAsReservedNames",
		"cmd/depmag:TestExitCodes",
	}, reading: "refused as reserved on versioned through Collect; " + exitByClass + ". The counterfactual clause is not an obligation on a test (Owner's ruling of 2026-09-26: Q2). Its status: measured at aeec316, with \"all\", \"tool\" and \"work\" removed from reservedNames in internal/collect/target.go: `depmag surface all` on versioned exits 0 reporting 2 first-party, 0 external, as the row says — but versioned's own configuration already makes corp.example/auth first-party by assertion, so `./...` there reports 0 external too and the figure does not show `all` enrolling anything. Where it discriminates, measured at ad7671a on vendorplain, which has no configuration: `./...` reports corp.example/auth external, decided_by version, and `all` with the rule removed reports it first-party, decided_by target, 0 external"},
	"`all/`, `all/.`, `all///`, `x/../all`": {tests: []string{
		"internal/collect:TestReservedNamesAreRefusedAsReservedNames",
		"internal/collect:TestACleanedPathToAReservedNameIsUnresolvedNotReserved",
		"cmd/depmag:TestExitCodes",
	}, reading: "all four refused on versioned through Collect with the reserved-name class and not the no-match or no-module class (the first); the paired ./x/../all on the same fixture refused with the no-match class and not the reserved or unanchored one, its diagnostic exactly \"target matches no package: ./x/../all\", which is \"that pattern named\" (the second). \"That pattern\" is read as the paired ./x/../all, the one the row says fails as an unresolved pattern; the reserved diagnostic for the four names their canonical form, all, which the row does not ask about. " + exitByClass},
	"`std/`, `cmd/`, `tool/`, `work/`": {tests: []string{
		"internal/collect:TestReservedNamesAreRefusedAsReservedNames",
	}, reading: "the diagnostic is asserted as the refusal class, and as NOT the zero-match or no-module class — the distinction the row asks for"},
	"`all\\`, `x\\..\\all`, `std\\`": {tests: []string{
		"internal/collect:TestReservedNamesAreRefusedAsReservedNames",
		"internal/collect:TestStageTwoRefusesOnTheReportedMatchValues",
		"cmd/depmag:TestExitCodes",
	}, reading: "end to end, through Collect on versioned, each is refused with the reserved-name class and not the no-match or no-module class (the first), a refusal stage 1 makes, since cleanPattern rewrites backslashes before cleaning, and the row permits it. Stage 2 is pinned directly (the second): on the records `go list` reports for each pattern on versioned, under -mod=vendor and GOWORK=off as the test runs it rather than Collect's own runner, rejectMatchValues refuses each with the reserved-name class, whether or not stage 1 refused first. Measured on 54e7e0b with this change's tests, line count preserved: rejectMatchValues in internal/collect/target.go returning its refusal wrapped as ErrNoMatch instead of the class classify gives fails that test and TestASuffixScanMatchesTheStandardLibraryAndADependencyInOneStroke, and no other; re-measured after the repair that followed 49cabef, it also fails TestStageTwoRefusesEveryIllustratedSpellingInBothOrders, and no other; the test's earlier assertion, err != nil, was satisfied by it. Stage 2 is pinned as a function, not as a step of Collect: measured by both reviews of 49cabef, line count preserved, Collect's call of rejectMatchValues replaced by a call on no records, or by no error, passes every test, since stage 1 refuses every tested spelling first, so none of them reaches stage 2 end to end. " + exitByClass},
	"`x/../...`, `.../`, `.../.`, `...///`": {tests: []string{
		"internal/collect:TestUnanchoredWildcardsAreRefusedOnTheAnchor",
		"cmd/depmag:TestExitCodes",
	}, reading: exitByClass},
	"`tool` as the target": {tests: []string{
		"internal/collect:TestToolIsRefusedWhereCorpExampleKeepsWorking",
		"internal/collect:TestToolAsTargetIsRefusedAsReservedNotAsZeroMatch",
		"cmd/depmag:TestExitCodes",
	}, reading: exitByClass + "; both halves on one fixture, as the owner's rulings of 2026-09-26 (second set): Q3 require, on toolvend, the new fixture the owner ruled on 2026-09-26 would satisfy the row: a `tool` directive naming a replace-local module and a vendor tree holding corp.example/auth, go 1.24, analysed in vendor mode. Through Collect, `tool` is refused as the reserved name, not as matching nothing, though `go list tool` there reports example.com/toolmod/cmd/toolbin; and `corp.example/...` on the same fixture matches exactly corp.example/auth and corp.example/auth/jwt, with corp.example/auth first-party, decided_by target (the first). tooldir's refusal, in its own build context, is beside it (the second). The counterfactual, no obligation on a test (Owner's ruling of 2026-09-26: Q2), measured on toolvend with this change's fixture and tool removed from reservedNames: `depmag surface --json tool` exits 0 with example.com/toolmod first-party, decided_by target. Demoted from its first registration in ad7671a for want of the pairing; DEFECTS.md D36"},
	"`work` in a workspace with a member outside the analysis root": {tests: []string{
		"internal/collect:TestWorkAsTargetIsRefusedInAWorkspaceWithAnOutsideMember",
		"internal/collect:TestExplicitMemberPatternsExcludeTheOutsideMember",
		"cmd/depmag:TestExitCodes",
	}, reading: "refused on workoutside from its app member directory, and the paired explicit member patterns from that directory keep working, both through Collect, so the pairing is on one fixture as ruled (Owner's ruling of 2026-09-26 (second set): Q3); " + exitByClass + ". The counterfactual clause is not an obligation on a test (Owner's ruling of 2026-09-26: Q2). Its status: measured at aeec316, with \"all\", \"tool\" and \"work\" removed from reservedNames in internal/collect/target.go: `depmag surface work` from workoutside/app exits 0 reporting all three members, the outside one included, first-party, decided_by target"},
	"`std`, `cmd`, `main` alone, and `std`/`cmd` among several patterns": {tests: []string{
		"internal/collect:TestReservedNamesAreRefusedAsReservedNames",
		"internal/collect:TestRejectionIsAPropertyOfTheArgumentListNotOfTheSolePattern",
		"cmd/depmag:TestExitCodes",
	}, reading: "through Collect on versioned: std, cmd and main alone (the first), and std and cmd each beside ./cmd/v in both orders (the second), are refused with the reserved-name class and not the no-match or no-module class, and the diagnostic is exactly \"target names a reserved name rather than packages: \" followed by the reserved pattern, so it names that pattern and not its neighbour ./cmd/v. Exact rather than a substring, since \"cmd\" is a substring of \"./cmd/v\". Through the CLI no mixed form could be typed until 0d7d724, while surface took exactly one TARGET. Measured on 54e7e0b with this change's tests, line count preserved: classify in internal/collect/target.go naming the literal \"pattern\" instead of the canonical form fails exactly those two tests and no other. " + exitByClass},
	"every rejected spelling in mixed position": {tests: []string{
		"internal/collect:TestRejectionIsAPropertyOfTheArgumentListNotOfTheSolePattern",
		"internal/collect:TestStageTwoRefusesOnTheReportedMatchValues",
		"internal/collect:TestStageTwoRefusesEveryIllustratedSpellingInBothOrders",
		"cmd/depmag:TestExitCodes",
	}, reading: "every illustrated form, all, tool, work, ..., ...auth, the Clean-equivalent all/ and the backslash all\\, is refused through Collect on versioned with its class in both argument orders beside a valid pattern, ./cmd/v or, for all\\, ./vendor/... ./... (the first); the row's list illustrates the rule and does not exhaust it, and these are its examples. \"Both merge orders required\" is read per illustrated spelling, the stricter of the two readings the semantic review of 49cabef found the row to permit, so every spelling runs in both orders, at both stages. Stage 2 refuses the records `go list` reports for each spelling in both orders (the third): all, work, all/, ... and ...auth beside ./cmd/v on versioned, and tool beside ./cmd/app on tooldir, the fixture with a tool directive, since on versioned tool matches no package and no record carries it, which that test also asserts. Each is refused with its own §2.1 class: §2.1 refuses a rejected spelling \"as a reserved name or as unanchored\", the row derives from §2.1 (owner's ruling of 2026-09-27, gap batch 2, closing round: 2), and its \"as a reserved name\" is read as the reserved spellings' class, ... and ...auth being refused as unanchored wildcards. Every subtest of the third also asserts that the valid neighbour matched a record. As on the backslash row, stage 2 is pinned as a function, not as a step of Collect. tool's stage-2 half was added after the semantic review of 6e6b88a measured it unpinned: a line-preserving mutant of rejectMatchValues accepting tool passed every test at 6e6b88a, and with this test fails its two tooldir subtests and no other test. For all\\ (the second): ./vendor/... ./... 'all\\' puts all LAST on every record carrying it and 'all\\' ./vendor/... ./... puts it FIRST, asserted per record, some record merges it with a valid pattern, and rejectMatchValues refuses each order with the reserved-name class. Measured with go1.27.1: three records carry all in each order, every one merged. The wrong-class mutant of rejectMatchValues recorded on the backslash row fails both orders. " + exitByClass},
	"`./vendor/...` as the target": {tests: []string{
		"internal/collect:TestAnchoredTargetsNamingModulesAreAccepted",
		"internal/collect:TestTheBareVendorFormIsUnresolvedNotRejected",
	}, reading: "exit 0 is asserted as Collect succeeding; run then only renders the surface. Both halves of the pairing run on vendorplain, one fixture as ruled (Owner's ruling of 2026-09-26 (second set): Q3)"},
	"`...` and `...auth`": {tests: []string{
		"internal/collect:TestUnanchoredWildcardsAreRefusedOnTheAnchor",
		"internal/collect:TestASuffixScanMatchesTheStandardLibraryAndADependencyInOneStroke",
		"cmd/depmag:TestExitCodes",
	}, reading: "both refused on the anchor through Collect on versioned, not as no-match or no-module (the first). Collect refuses ...auth at stage 1, before the toolchain resolves it, so what it matches is read where stage 2 reads it: on the records `go list` reports for ...auth on versioned (the second), one standard-library package with no module and an `internal` path element and corp.example/auth at module version v1.0.0 both carry Match [\"...auth\"], and rejectMatchValues refuses them on the anchor. Measured with go1.27.1, the standard-library package is cmd/go/internal/auth; the test asserts it by property, since which internal package ends in auth is the toolchain's. The counterfactual clause about `...` is no obligation on a test (Owner's ruling of 2026-09-26: Q2) and is unmeasured. " + exitByClass},
	"`./a/`, `.//a`, `./b/../a`, `./a/.`, `./a///`, and `./`": {tests: []string{
		"internal/collect:TestPatternNormalisationDoesNotProduceFalseUnresolvedErrors",
		"internal/collect:TestTheDotSpecialCaseResolves",
		"internal/collect:TestTheDotPatternDropsItsPrefixWhereOthersKeepIt",
	}, reading: "every form resolves through Collect, none reported unresolved: the ./a forms on twotargets (the first) and ./ on matchednotreachable/dep, a fixture with a package at its module root (the second). The third asserts the Match values: `go list` in each fixture's directory reports Match exactly [\".\"] for ./ and [\"./cmd/alpha\"] for ./cmd/alpha/, and Collect records target [\".\"] and [\"./cmd/alpha\"], the Match value re-based to the analysis root, which here is the value itself. Two fixtures, because none has a package both at a module root and below it in the same module (measured by the reviews of 49cabef); the row pairs no refusal with a pattern that must keep working, so the second set's Q3 does not apply"},
	"partial zero-match": {tests: []string{
		"internal/collect:TestEveryPatternMustResolve",
	}},
	"a file argument": {tests: []string{
		"internal/collect:TestTargetsWhoseMatchedPackagesOwnNoModuleAreRefusedOnThatAnchor",
		"cmd/depmag:TestAFileArgumentIsRefusedOnItsAnchor",
	}, reading: "`depmag surface ./cmd/v/main.go` run through the binary's run on versioned (the second): exit 2, nothing on stdout, and stderr exactly \"depmag: the target's matched packages own no module: command-line-arguments\", not the no-match diagnostic. \"Naming command-line-arguments and the missing module\" is read as the stdlib-only row's sentence is: it names the synthetic package and states that the package it matched owns no module, there being no module to name. Through Collect the same file argument is refused with the no-module class and not the no-match or reserved class (the first). A fixture's file argument is the row's own case: §4.3.1 defines the case as the synthetic file-argument package, a species and not a path, and the row's ./cmd/depmag/main.go is illustrative (owner's ruling of 2026-10-03, gap batch 6: 2). That ruling moved the row from doubt to partial on its naming clause at 7f73f76, and the second test closes that clause"},
	"stdlib-only target": {tests: []string{
		"internal/collect:TestTargetsWhoseMatchedPackagesOwnNoModuleAreRefusedOnThatAnchor",
		"cmd/depmag:TestAStdlibOnlyTargetIsRefusedOnItsAnchor",
	}, reading: "`depmag surface fmt` run through the binary's run on versioned (the second): exit 2, nothing on stdout, and stderr exactly \"depmag: the target's matched packages own no module: fmt\", not the no-match diagnostic. \"Naming fmt and the missing module\" is read as that sentence: it names fmt and states that the package it matched owns no module, there being no module to name. Through Collect the same pattern is refused with the no-module class and not the no-match or reserved class (the first)"},
	"`--tests=only`": {tests: []string{
		"internal/collect:TestTestsOnlyDoesNotProjectMatchedPackages",
		"internal/report:TestGraphAndIdentityAreNotProjected",
	}},
	"variant identity in emission": {tests: []string{
		"internal/report:TestVariantIdentitySurvivesIntoTheDocument",
	}, reading: "the §8.4 document, not internal/collect:TestVariantIdentitySurvivesEmission, which marshals the Result and says itself that it cannot see the emitter"},
	"shared dep becomes sole-owned after another root changes": {tests: []string{
		"internal/collect:TestASharedDependencyBecomesSoleOwnedWhenAnotherRootChanges",
	}, reading: "owners(p) of a shared dependency shrinking when a different root changes (owner's ruling of 2026-09-27, gap batch 2: 6a, withdrawing gap batch 1: 4a), across two analyses of one repository (gap batch 2: 6b): localvariant/app under --tests=include, ./... with direct roots exactly x and y and Owners[corp.example/e] = {x, y}, then ./cmd/tool with direct root x alone and Owners[corp.example/e] = {x}. e is a root in neither, so the dependency whose owners change is not the root that changes. The sharing is by path, as §4.8's owners(p) is: under ./... node e is owned by x alone and its test variant e [example.com/lv/app/a.test] by y alone, so no single node has two owners, and the node-level CoOwnedPackages of that analysis is 0 while the reported one is 1 (measured by the semantic review of 077489d). A mutant capping every node at one owner therefore passes this test; TestOwnerSetsTwoRootsShareOneTransitivePackage catches it. Between the two analyses the target changes and root y disappears, which gap batch 2: 6b allows. e is also reached through the local module l, so who reports the attribution incomplete in both. No mutant is named by the gap reason this replaces"},
	"a target outside the analysis root, typed from two copies of one repository at different depths": {tests: []string{
		"cmd/depmag:TestOutsideTargetsAndTypedPathsFixture",
	}, reading: "ADR-0011's fixture run 8, the subtest run08, through the binary's run: from T/c1/proj and T/c2/x/y/proj, two copies of one workspace two directories apart, each of a module-cache folder, a replace directory and a workspace member outside both roots exits 0 from both copies with the same label in target (module:corp.example/dep:p, module:example.com/fixdep:., module:example.com/fixlib:.) and target_locations exactly one object holding that label and each copy's own relative path; with target_locations removed the two documents are byte-identical, and the two screens are identical apart from the at line under the label. The row's exceptions are other rows': a target the vendor-refusal row refuses, pinned by ADR-0012's cases registered there, and a target a stop of §9.4 ends, pinned by the tests registered on the three stop rows (ADR-0013). None of this row's targets is in the vendor-refusal row's layout, and none is a package outside its module. None is a `...` pattern, so the cache stop reaches none"},
	"a target outside the analysis root whose rendering climbs to the filesystem root": {tests: []string{
		"cmd/depmag:TestOutsideTargetsAndTypedPathsFixture",
		"internal/collect:TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs",
	}, reading: "ADR-0011's fixture run 9, the subtest run09, through the binary's run: from T/root/cmd, ./app and GOROOT's src/errors typed absolutely exit 0, not refused, with target [./cmd/app std:errors] and target_locations the one object whose relative path climbs every directory of T/root and then spells GOROOT's directory. It is skipped where GOROOT and the temporary directory share their first directory, since the climb then stops short of the filesystem root; so on such a host the row rests on the second test, which renders on fixed paths through renderTarget: climbs to the filesystem root from /home/u/proj and from /a, a GOROOT package labelled std:errors, and ADR-0011's run 13, D33's cross-top-level case, each labelled with its relative path written and none refused. The row's exceptions are other rows': a target the vendor-refusal row refuses, pinned by ADR-0012's cases registered there, and a target a stop of §9.4 ends, pinned by the tests registered on the three stop rows (ADR-0013). None of this row's targets is in the vendor-refusal row's layout, and none is a package outside its module. The first test types no `...` pattern. The second renders `...` patterns among its cases, /opt/x/..., /home/u/outsider/... and run 13's /private/tmp/ws/app/..., through renderTarget on fixed records: the cache stop, which is made on a listing before rendering, is not run by it, and each of those patterns is named as the row \"a `...` pattern outside the analysis root, outside a member's vendor directory\" states"},
	"a pattern spelled as a label, and a folder inside the analysis root named like one": {tests: []string{
		"cmd/depmag:TestOutsideTargetsAndTypedPathsFixture",
	}, reading: "ADR-0011's fixture run 15 and ADR-0012's cases V24, V25 and V35, the subtests run15, vendor24, vendor25 and vendor35, through the binary's run, each exiting 2 with nothing on standard output, which is what the row's third cell states; each case pins its own refusal route. run15, from T/root: surface module:example.com/dep:x, and surface ./module:example.com/dep:p naming a folder of that name holding a package inside the root, each refused by the Go command with invalid char ':'. vendor24, labels typed from the workspace root of ADR-0012's layout one: vendor:example.com/..., module:example.com/dep:... and module:example.com/dep:p/... refused by DepMag as targets that match no package, vendor:... as an unanchored wildcard, and vendor:example.com/dep/p refused by the Go command with invalid char ':'. vendor25, on layout folder, whose folder vendor:example.com holds a package inside the root: ./app/vendor:example.com and ./app/vendor:example.com/... from the workspace root, and ./vendor:example.com and ./vendor:example.com/... from app, each refused by the Go command with invalid char ':'. vendor35, on layout empty, whose folder vendor:example.com holds no Go file: ./app/vendor:example.com/... from the workspace root and ./vendor:example.com/... from app, each refused by DepMag as a target that matches no package. That no other typed pattern records a label is the reading §9.4 states, that a label contains `:` and no import path the toolchain accepts does; the tests pin the spellings the row names"},
	"a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, where a vendor directory it lies in holds, at or below it, itself included, another workspace member's root": {tests: []string{
		"cmd/depmag:TestOutsideTargetsAndTypedPathsFixture",
	}, reading: "ADR-0012's cases V32, V33, V36 to V43, V46, V49, V50 and V52 to V56, the subtests vendor32, vendor33, vendor36 to vendor43, vendor46, vendor49, vendor50 and vendor52 to vendor56, through the binary's run, each in both go.work orders where the layout has an inner member, except V55, in o1 only: o1, the outside member before the inner one, and o2, the inner member first. Refused with D4's diagnostic, exit 2 with nothing on standard output: V32 aaa's ../olib/vendor/example.com/dep/... and ../olib/vendor/example.com/dep/p/...; V33 zzz's same two; V37 pfx; V38 vroot, whose inner member is rooted at the vendor directory itself; V39 beside's ../olib/vendor/example.com/other/..., which never reaches the inner member's directory, and ../olib/vendor/example.com/...; V40 de; each in both orders; and V36 o2, avd's two patterns into the inner member's own vendor directory, in o2. V54, aaa's ../olib/vendor/example.com/dep/... typed with ../olib/... in either argument order, is refused whole, with no result for ../olib/... either; V56, aaa's ../olib/vendor/example.com/dep/... and ../olib/vendor/example.com/dep/p/... typed together, is refused with one diagnostic naming both; each in both orders. D4's diagnostic names every refused pattern and says why each is refused, and never says a refused pattern matches no package. Exit 2 with another diagnostic, before D4 (§9.1.1): V32 aaa's ../olib/vendor/... and ../olib/vendor/example.com/..., target matches no package; V36 o1, the Go command's is not a package listed in vendor/modules.txt; V52, aaa's ../olib/vendor/example.com/dep/... typed with ../olib/vendor/... in either argument order, target matches no package for the second and not D4's diagnostic, since D4 runs once every pattern has passed the zero-match check; V55, avd o1's three patterns in two orders, the second with the first and last swapped, the zero-match line and then the Go command's failure, its go list line exactly once, and not D4's diagnostic; V53's second, ../olib/vendor/... with a missing --config file, target matches no package. V53's first, ../olib/vendor/example.com/dep/... with a missing --config file, is refused with D4's diagnostic, not the configuration's, since D4 runs before configuration discovery. Not refused: V41 gomodx, whose go.mod in the vendor directory is no workspace member's, labels ../olib/vendor/example.com/other/... module:example.com/other:..., and its ../olib/vendor/example.com/dep/p/... is the Go command's refusal; V42 aaa's and V50 pfx's one-directory patterns keep §9.4's import-path rule in both orders; V43 avd's one directory is module:example.com/dep:p in o2 and the Go command's refusal in o1; V46 aaa's ../olib/..., outside the vendor directory, module:example.com/olib:...; V49 novend, not in vendor mode, module:example.com/aaa:... and module:example.com/aaa:p/... in o2 and the Go command's refusal in o1. The registry check sees only the function name; that each subtest named here exists, asserts this and showed PASS, not SKIP, is the final review's to confirm"},
	"a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, where no vendor directory it lies in holds, at or below it, itself included, another workspace member's root": {tests: []string{
		"cmd/depmag:TestOutsideTargetsAndTypedPathsFixture",
		"internal/collect:TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs",
	}, reading: "ADR-0012's cases V1 to V23, V26 to V31, V34, V44, V45, V47, V48 and V51, the subtests vendor01 to vendor23, vendor26 to vendor31, vendor34, vendor44, vendor45, vendor47, vendor48 and vendor51, through the binary's run, on workspaces where the outside member each pattern goes into holds a vendor/ tree holding no other workspace member's root (V28's and V47's vendor tree is inside the analysis root instead), in workspace vendor mode, each asserting target, target_locations and matched_packages exactly, and exit 0 except V21's second pattern, ../olib/vendor/... on a member used through a link, which the Go command refuses, exit 2. V1, V11 and V12 also assert the surface screen's Target section. Where the pattern's path below the vendor directory, read lexically, does not lie at or below the path of the module whose path sorts first among the modules of the packages it matched, the label is vendor: and that path: V1, V11, V13, V17, V20's first pattern (a member under a folder named vendor), V21's first (a member used through a link), V22's one2 vendor/... pair, V27 (a vendor directory that is itself a link) and V34's first (a member nested inside another) vendor:...; V2 vendor:example.com/...; V3 vendor:example.com/d...; V4 vendor:example.com/dep...; V5 vendor:.../p; V12 and V18 vendor:example.com/dep/...; V22's deep2 second pattern vendor:example.com/a/b/...; V44 vendor:... into a second member whose vendor directory holds no member's root; V45 vendor:... where a member root lies inside olib but not in its vendor directory; V48 vendor:... and vendor:example.com/..., reaching a go.mod that is no member's; V51 vendor:... where a member's root lies beside the vendor directory under a name beginning with vendor. Otherwise it is that module's module: label, its folder part read from the same path: V6, V16, V20's second, V29's first and V34's second module:example.com/dep:...; V7 module:example.com/dep:p/...; V8 and V19, a nested vendor directory inside a vendored module, module:example.com/dep:q/vendor/...; V10 module:example.com/dep:... over two modules whose first matched package belongs to the second; V14 module:example.com/dep:sub/... over packages whose first and last belong to the nested module; V15 and V31 module:example.com/dep/sub:..., V31 with a dependency in example.com/dep loaded but not matched; V26 module:example.com/a:b/... over three nested modules; V22's deep2 first pattern module:example.com/a:b/...; V44's, V45's and V51's second patterns module:example.com/dep:...; V22's one2 dep/... pair, one label with two relative paths. Outside the member's vendor directory §9.4's import-path rule stands: V9 module:example.com/olib:x/vendor/..., V30 module:example.com/olib:vendored/..., and V23, on a case-folding file system only, module:example.com/olib:VENDOR/example.com/dep/...; and a pattern naming one directory keeps it inside: V29's second module:example.com/dep:p. V28 and V47: a vendor directory inside the analysis root takes no label, V47 with another member's root in it. V16 to V19 type one directory from the workspace root and, with GOWORK set, from inside the member, and assert the documents byte-identical. V10 against V12 is the row's dependence on what is matched. internal/collect's test holds the fixed-path cases V1, V8 and V12, V23's and V30's comparisons, and the whole-element comparison of the start with the module path, on every host whose path separator is /. The registry check sees only the function names; that each subtest and fixed-path case named here exists, asserts this and showed PASS, not SKIP, is the final review's to confirm. The row's exception since ADR-0013, a stop of §9.4 ending the run, is the stop rows': a pattern this row labels whose matched package the Go command places in a module its import path is not within stops (internal/collect's TestAPatternTheVendorRuleLabelsStopsForAPackageOutsideItsModule and the vendor-labelled patterns of cmd/depmag's TestAPackageAPatternMatchedOutsideItsModuleStops, registered there), and so does one the cache stop ends (the vendor-mode cases of TestAPatternAboveTheModuleCacheThatMatchedADependencyStops). None of the cases named here has such a package or a module cache below its start folder"},
	"a `...` pattern outside the analysis root, outside a member's vendor directory": {tests: []string{
		"cmd/depmag:TestTheStartFoldersOwnPackageNamesThePattern",
		"cmd/depmag:TestWhichRecordsCountForTheStartFoldersOwnPackage",
		"cmd/depmag:TestWhereNoStartingPackageIsReliableAFolderOrTheMemberNames",
		"cmd/depmag:TestTheDotsRouteOnAModuleCacheInsideAMember",
		"cmd/depmag:TestTheDotsRouteThroughLinks",
		"cmd/depmag:TestTheDotsRouteInVendorMode",
		"cmd/depmag:TestTheDotsRouteThroughReplacementsAndNestedMembers",
		"cmd/depmag:TestTheDotsRouteKeepsTheTypedLetterCase",
		"cmd/depmag:TestTheStandardLibrarysSourceFolderThroughALinkNamesAPattern",
		"internal/collect:TestStdCountsAsAPathWhereTwoFoldersHoldAStartFolderAtOneDistance",
		"internal/collect:TestTheSafeguardRejectsAStandardLibraryCandidateWithAPackageBesideIt",
	}, reading: "ADR-0013's naming of a `...` pattern outside the analysis root that the vendor rows do not label, through the binary's run except the two internal/collect tests, each case asserting exit 0 and target exactly, and the first and the third test the matched packages too. The starting folder's own package, for exact folder/... only: TestTheStartFoldersOwnPackageNamesThePattern, in module mode and in vendor mode, where the package is found by its module's reported folder and its path within the module, and through a link; TestWhichRecordsCountForTheStartFoldersOwnPackage, that a copy built for a test and a package another pattern matched do not count; TestWhereNoStartingPackageIsReliableAFolderOrTheMemberNames, the safeguard and its \"or one below it\", two candidates, a pattern that is not exact folder/..., and then the nearest module folder, the first module path in byte order at one distance, and a vendored record with no reported folder giving no match. The folder of the matched module that holds the starting folder, compared as written and through links, and the innermost member as written, the pattern above every matched module's folder included: the five TestTheDotsRoute tests, on a module cache inside a member, through links to the member, the cache and a replacement, in vendor mode, through replacements and nested members, and with the letter case and versions the pattern spells. std: for the standard library's source folder reached through a link: TestTheStandardLibrarysSourceFolderThroughALinkNamesAPattern. On controlled records, which no layout the Go command accepts gives: std counted as a path in the byte-order tie, and the safeguard rejecting a standard-library candidate with a package beside it, the standard library taken as one group. The row's \"unless a stop of §9.4 ends the run\" is the three rows below. Read against ADR-0013's tables by the candidate that implemented it; no mutant was run for this entry beyond those ADR-0013 records"},
	"a filesystem-path pattern outside the analysis root that matched a package the Go command places in a module its import path is not within": {tests: []string{
		"cmd/depmag:TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw",
		"cmd/depmag:TestAPackageAPatternMatchedOutsideItsModuleStops",
		"cmd/depmag:TestTheCacheStopsPlaceAmongTheErrors",
		"cmd/depmag:TestAPackageWithinItsModuleOutsideTheRootIsLabelled",
		"internal/collect:TestAPatternTheVendorRuleLabelsStopsForAPackageOutsideItsModule",
	}, reading: "ADR-0013's stop B, through the binary's run except the internal/collect test, each stop asserted as exit 2 with nothing on standard output and the whole diagnostic: the pattern's position among those typed, the package, the module. A pattern naming one directory, through a vendor directory, the module cache and a replacement: TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw and the one-directory cases of TestAPackageAPatternMatchedOutsideItsModuleStops. A `...` pattern, in every command and test mode, two stopping patterns in typed order, two packages and the first in byte order of import path named, and before a graph-dependent validation finding and after a configuration error: the EDIT cases of the same test. A pattern the vendor row labels: that test's vendor-labelled patterns through the binary, and TestAPatternTheVendorRuleLabelsStopsForAPackageOutsideItsModule on controlled records. Its place after the cache stop where both apply: TestTheCacheStopsPlaceAmongTheErrors. The nearest case that does not stop, a package within its module outside the root: TestAPackageWithinItsModuleOutsideTheRootIsLabelled"},
	"any other listed package the Go command places in a module its import path is not within": {tests: []string{
		"cmd/depmag:TestAnyListedPackageOutsideItsModuleStopsEveryCommand",
		"cmd/depmag:TestBPrimeCoversTheListingWithTests",
		"cmd/depmag:TestAPackageListedOnlyAsATestCopyIsRecognised",
		"cmd/depmag:TestTestProgramsAndExternalTestPackagesAreNotCompared",
		"internal/collect:TestEveryListedPackageIsCheckedOnceOverTheRecordsOfBothListings",
		"internal/collect:TestTheCheckOfEveryListedPackageReadsTheCollectionWithoutTests",
	}, reading: "ADR-0013's stop B′, through the binary's run except the two internal/collect tests. TestAnyListedPackageOutsideItsModuleStopsEveryCommand: a package only imported stops surface in each test mode, impact and who, exit 2 with nothing on standard output and the whole diagnostic, the first package in byte order named, after a validation finding of the configuration and before impact and who resolve their subject; the same commands on the layout as vendored exit 0. TestBPrimeCoversTheListingWithTests: a package the listing with tests alone holds. TestAPackageListedOnlyAsATestCopyIsRecognised: a package listed only as a copy built for a test, named by the package it copies. TestTestProgramsAndExternalTestPackagesAreNotCompared: the generated test program and an external test package do not stop. TestEveryListedPackageIsCheckedOnceOverTheRecordsOfBothListings, on controlled records given to the check itself, with no collection run: over the records of two listings that differ, a package only the second holds is reported, and the first in byte order over both is named. TestTheCheckOfEveryListedPackageReadsTheCollectionWithoutTests, a real collection with --tests=only on the fixture diamond: a record that only the collection without tests hands back stops the run, with the row's diagnostic and not through that load's. That the check is made once, and not in each collection, rests on the first test, whose diagnostic for --tests=only is the check's own, unwrapped"},
	"a filesystem-path pattern containing `...` that the cache stop of §9.4 ends": {tests: []string{
		"cmd/depmag:TestAPatternAboveTheModuleCacheThatMatchedADependencyStops",
		"cmd/depmag:TestTheCacheStopDoesNotReachItsNearestCases",
		"cmd/depmag:TestTheCacheStopsPlaceAmongTheErrors",
		"cmd/depmag:TestTheCacheStopsTwoRemedies",
		"cmd/depmag:TestTheCacheStopOnTheCasesCarriedToTheCodeRound",
		"internal/collect:TestAnEmptyModuleCacheValueStopsNothing",
	}, reading: "ADR-0013's cache stop, through the binary's run except the internal/collect test, each stop asserted as exit 2 with nothing on standard output and the whole diagnostic. The row leaves to §9.4 which patterns the stop ends, its exception in vendor mode and what its diagnostic names, and to §9.1.1 where its check runs; the tests pin those as ADR-0013 reads them. TestAPatternAboveTheModuleCacheThatMatchedADependencyStops: inside and outside the analysis root, module mode and vendor mode, every command and test mode, through links, several patterns and dependencies. TestTheCacheStopDoesNotReachItsNearestCases: the nearest patterns the stop does not end, the vendor-mode exception among them; the comparison by whole path elements has its nearest case in TestTheCacheStopOnTheCasesCarriedToTheCodeRound, a cache folder whose name begins with the start folder's. TestTheCacheStopsPlaceAmongTheErrors: after the Go command's refusals and the vendor refusal, before configuration discovery, with a conflict of records after its message. TestTheCacheStopsTwoRemedies: each remedy of the diagnostic's last line removes the stop. TestTheCacheStopOnTheCasesCarriedToTheCodeRound: the selected version named, the check after each listing, a relative and an unresolvable cache path, and no value for the module cache, which stops nothing, as TestAnEmptyModuleCacheValueStopsNothing pins on the check itself"},
	"11.1": {tests: []string{
		"internal/collect:TestEdgeRemovalFixtureLosesNothing",
		"internal/reach:TestImpactCutsEntryEdgesNotModuleNodes",
	}},
	"11.2": {tests: []string{
		"internal/collect:TestFirstPartyClosureStopsAtExternalEvenWhenItReenters",
		"internal/collect:TestDirectRootsFrontierRootFixtureExcludesReEnteredModule",
		"internal/collect:TestFrontierFixtureImpactLosesTheModulesBeyondTheReEntry",
		"internal/collect:TestWhoFrontierFixture",
	}, reading: "every expected value, on reentry ./cmd/reentry through Collect: F0 = {target}, f excluded although reachable (the first); direct roots exactly {X}, so Y is not a root (the second); impact(X) loses Y and Z, L_x asserted by membership as exactly corp.example/x, y and z, y and z fully removed, and the row balanced (the third); who Z with owners exactly {X}, which is cardinality 1 (the fourth)"},
	"11.3": {tests: []string{
		"internal/collect:TestPartialModuleFixturePinsSection113",
	}},
	"11.4": {tests: []string{
		"internal/collect:TestWhoSharedOwnerFixture",
		"internal/report:TestWhoScreensTakeTheSpecsShapes",
	}},
}

// gaps holds the rows that no test is registered as exercising, each with
// why: absent, partial (what is and is not asserted), or doubtful. A row is
// in exactly one of registry and gaps. A row whose text is ambiguous or no
// longer applicable is here too, with the question it raises: the
// specification is the owner's, and a mapping chosen under one reading would
// report green under the other.
//
// Empty from gap batch 7, which registered the overlay and two-toolchain rows,
// until ADR-0011's acceptance added three rows whose tests landed with its
// implementation, and empty again since that implementation registered them.
// The map stays so that a new row, or a demotion, has somewhere to go.
var gaps = map[string]string{}

// gapBudget is the ratchet. A test has no memory of a previous run, so "the
// gap list may not grow" is asserted against this constant. The check also
// fails while the budget exceeds the list, so a closed gap cannot leave room
// for a new one to arrive unnoticed.
//
// Lowering it — closing gaps by writing the tests they lack — is free, and is
// the deliverable of the step after the one that introduced it. Raising it is
// permitted for two causes only (owner's rulings of 2026-09-26), each in a
// commit whose record names it:
//
//   - a demotion: a registration found wrong, the record naming the demoted
//     row, why its mapping was wrong, and who found it;
//   - a new row: §11 gains a row that is not registered, whatever its gap
//     kind, the record naming the new row and the specification commit that
//     added it. A new row also breaks the key-set equality until this file
//     gains its key, on the gap list, so the raise accompanies that update
//     and never substitutes for it; the failure is loud by design and is not
//     to be worked around. This cause read "a row no test exercises" until
//     the owner's clarification of 2026-10-02 of the second set's Q4,
//     recorded in MATRIX-READINGS.md. Read literally, that admitted only a
//     new row of the gap kind "none", the phrase DEFECTS.md D36 uses for that
//     kind; the clarification widens the cause to any new row that is not
//     registered, and it is stated on registration so that the two senses no
//     longer share words. The owner's wording called the clarification a
//     narrowing; the semantic review of the commit that applied it found that
//     backwards, and the owner accepted the correction.
//
// The check cannot tell either from an erosion: the number is
// machine-protected only against a gap list that outgrows it, and a raise is
// held to these rules by review, not by this test.
const gapBudget = 0

// A matrix header, and the separator row beneath it, as the specification
// spells them. Any other header is a changed table and fails.
const (
	matrixHeading   = "## 11. Fixture matrix"
	matrixHeader    = "| Fixture | Purpose | Expected invariant |"
	matrixSeparator = "|---|---|---|"
)

var namedFixture = regexp.MustCompile(`^### (11\.[0-9]+) `)

// sectionEleven matches a level-2 heading numbered 11 or 11.x however it is
// spaced or punctuated. Such a heading is not the next section: ending §11
// there would drop what follows it unread.
var sectionEleven = regexp.MustCompile(`^##\s+11(?:[^0-9]|$)`)

// testRef is "<package directory relative to the module root>:<TestName>".
var testRef = regexp.MustCompile(`^([a-z0-9_]+(?:/[a-z0-9_]+)*):(Test[A-Za-z0-9_]*)$`)

func TestFixtureMatrixIsRegistered(t *testing.T) {
	root := repoRoot(t)
	rows, problems := matrixRows(readLines(t, root, specPath))
	problems = append(problems, registryProblems(rows, registry, gaps)...)
	problems = append(problems, testRefProblems(root, registry)...)
	problems = append(problems, budgetProblems(len(gaps), gapBudget)...)
	for _, p := range problems {
		t.Error(p)
	}
	t.Logf("§11 fixture matrix: %d rows, %d registered against tests, %d on the gap list (budget %d)",
		len(rows), len(registry), len(gaps), gapBudget)
	if len(gaps) > 0 {
		t.Logf("the matrix is NOT green: %d rows have no registered test, and §11 "+
			"makes a green matrix the precondition of any corpus measurement", len(gaps))
	}
}

// matrixRows reads §11 and returns its row keys in specification order. It
// reports, rather than skips, anything it cannot read as a row: a check that
// silently drops a row it failed to parse fails open.
func matrixRows(lines []string) ([]string, []string) {
	var keys, problems []string
	start := -1
	for i, l := range lines {
		if l == matrixHeading {
			start = i
			break
		}
	}
	if start < 0 {
		return nil, []string{fmt.Sprintf("%s: no %q heading", specPath, matrixHeading)}
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		// A level-2 heading numbered 11 or 11.x is not the next section (see
		// sectionEleven); ending §11 there would drop what follows it unread.
		if strings.HasPrefix(lines[i], "## ") && !sectionEleven.MatchString(lines[i]) {
			end = i
			break
		}
	}

	tables, fenced := 0, false
	for i := start + 1; i < end; i++ {
		l := lines[i]
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		// Every heading in §11 must be a named fixture this reads. Any other
		// form — `### 11.5.`, `#### 11.5`, an unnumbered title — may name a
		// fixture with expected values, and skipping it would drop a row.
		if strings.HasPrefix(trimmed, "#") {
			if m := namedFixture.FindStringSubmatch(l); m != nil {
				keys = append(keys, m[1])
			} else {
				problems = append(problems, fmt.Sprintf("%s:%d: a heading in §11 that is not `### 11.N Title`; the registry cannot key it", specPath, i+1))
			}
			continue
		}
		if !strings.HasPrefix(l, "|") {
			if strings.HasPrefix(trimmed, "|") {
				problems = append(problems, fmt.Sprintf("%s:%d: an indented table line in §11; the registry reads rows that begin with `|`", specPath, i+1))
			}
			continue
		}
		// A table. §11 has exactly one; a second would hold rows this reads
		// under nobody's header, so it is refused rather than guessed at.
		tables++
		if tables > 1 {
			problems = append(problems, fmt.Sprintf("%s:%d: a second table in §11; the registry reads one", specPath, i+1))
		}
		if l != matrixHeader || i+1 >= end || lines[i+1] != matrixSeparator {
			problems = append(problems, fmt.Sprintf("%s:%d: §11 table header is not %q over %q", specPath, i+1, matrixHeader, matrixSeparator))
		}
		i += 2
		for ; i < end && strings.HasPrefix(lines[i], "|"); i++ {
			key, err := firstCell(lines[i])
			if err != "" {
				problems = append(problems, fmt.Sprintf("%s:%d: %s", specPath, i+1, err))
				continue
			}
			keys = append(keys, key)
		}
		// A table ends at a blank line. A line directly after the last row
		// that is not blank — `a | b | c` with no leading pipe, say — is read
		// by GFM as one more row, so it is refused rather than skipped.
		if i < end && strings.TrimSpace(lines[i]) != "" {
			problems = append(problems, fmt.Sprintf("%s:%d: the line after the §11 table's last row is not blank; it may be a row the registry cannot read", specPath, i+1))
		}
		i--
	}
	if fenced {
		problems = append(problems, fmt.Sprintf("%s: unclosed code fence in §11", specPath))
	}
	if tables == 0 {
		problems = append(problems, fmt.Sprintf("%s: no table in §11", specPath))
	}

	// The key must identify its row. A collision is not resolved here: it
	// means the key scheme no longer works, and that is for a person to rule.
	seen := map[string]bool{}
	for _, k := range keys {
		if seen[k] {
			problems = append(problems, fmt.Sprintf("§11 row key %q occurs more than once; first cells no longer identify rows", k))
		}
		seen[k] = true
	}
	return keys, problems
}

// firstCell returns a table row's first cell, after checking that the row
// has exactly the matrix's three cells. An escaped pipe (`\|`) is cell text,
// not a separator: three rows carry one inside a cell.
func firstCell(row string) (string, string) {
	cells := splitCells(row)
	if len(cells) != 5 || strings.TrimSpace(cells[0]) != "" || strings.TrimSpace(cells[4]) != "" {
		return "", fmt.Sprintf("row does not have exactly three cells: %s", excerpt(row))
	}
	key := strings.TrimSpace(cells[1])
	if key == "" {
		return "", "row has an empty first cell"
	}
	return key, ""
}

func splitCells(row string) []string {
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(row); i++ {
		if row[i] == '\\' && i+1 < len(row) && row[i+1] == '|' {
			cell.WriteString(`\|`)
			i++
			continue
		}
		if row[i] == '|' {
			cells = append(cells, cell.String())
			cell.Reset()
			continue
		}
		cell.WriteByte(row[i])
	}
	return append(cells, cell.String())
}

// registryProblems compares the matrix's rows with the registry and the gap
// list, in both directions.
func registryProblems(rows []string, reg map[string]registration, gap map[string]string) []string {
	var problems []string
	isRow := map[string]bool{}
	for _, k := range rows {
		isRow[k] = true
		_, mapped := reg[k]
		_, gapped := gap[k]
		switch {
		case mapped && gapped:
			problems = append(problems, fmt.Sprintf("§11 row %q is both registered and on the gap list", k))
		case !mapped && !gapped:
			problems = append(problems, fmt.Sprintf("§11 row %q is neither registered against a test nor on the gap list", k))
		}
	}
	for _, k := range sortedKeys(reg) {
		if !isRow[k] {
			problems = append(problems, fmt.Sprintf("registry entry %q matches no §11 row", k))
		}
		if len(reg[k].tests) == 0 {
			problems = append(problems, fmt.Sprintf("registry entry %q names no test", k))
		}
	}
	for _, k := range sortedKeys(gap) {
		if !isRow[k] {
			problems = append(problems, fmt.Sprintf("gap entry %q matches no §11 row", k))
		}
		if strings.TrimSpace(gap[k]) == "" {
			problems = append(problems, fmt.Sprintf("gap entry %q does not say why", k))
		}
	}
	return problems
}

// testRefProblems checks that every registered test exists as a top-level
// Test function in a _test.go file of exactly the directory named.
func testRefProblems(root string, reg map[string]registration) []string {
	var problems []string
	defined := map[string]map[string]bool{}
	for _, k := range sortedKeys(reg) {
		seen := map[string]bool{}
		for _, ref := range reg[k].tests {
			if seen[ref] {
				problems = append(problems, fmt.Sprintf("row %q lists %s twice", k, ref))
			}
			seen[ref] = true
			m := testRef.FindStringSubmatch(ref)
			if m == nil {
				problems = append(problems, fmt.Sprintf("row %q: %q is not <package dir>:<TestName>", k, ref))
				continue
			}
			dir, name := m[1], m[2]
			if strings.Contains("/"+dir+"/", "/testdata/") {
				problems = append(problems, fmt.Sprintf("row %q: %s is under testdata, which go test ./... does not run", k, ref))
				continue
			}
			if defined[dir] == nil {
				names, err := testFuncs(filepath.Join(root, filepath.FromSlash(dir)))
				if err != nil {
					// Relative, as every diagnostic here is: an error from the
					// file system or the parser carries the absolute path.
					msg := strings.ReplaceAll(err.Error(), root+string(filepath.Separator), "")
					problems = append(problems, fmt.Sprintf("row %q: %s: %s", k, ref, msg))
					continue
				}
				defined[dir] = names
			}
			if !defined[dir][name] {
				problems = append(problems, fmt.Sprintf("row %q: no func %s in %s/*_test.go", k, name, dir))
			}
		}
	}
	return problems
}

func testFuncs(dir string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				names[fn.Name.Name] = true
			}
		}
	}
	return names, nil
}

func budgetProblems(gapCount, budget int) []string {
	switch {
	case gapCount > budget:
		return []string{fmt.Sprintf("%d rows on the gap list, over the budget of %d: the gap list may not grow", gapCount, budget)}
	case gapCount < budget:
		return []string{fmt.Sprintf("%d rows on the gap list, under the budget of %d: lower gapBudget to %d", gapCount, budget, gapCount)}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// --- the registry check's own teeth ------------------------------------------

func TestMatrixRowsReadsEveryRowAndNamedFixture(t *testing.T) {
	spec := []string{
		"## 10. Before",
		"| not | this | table |",
		matrixHeading,
		"",
		matrixHeader,
		matrixSeparator,
		"| plain | p | e |",
		"| **bold** `code` | p | `a \\| b` |",
		"",
		"### 11.1 Named",
		"```text",
		"| inside a fence | is | not a row |",
		"```",
		"### 11.2 Another",
		"## 110. Not eleven",
		"| nor | this | one |",
	}
	rows, problems := matrixRows(spec)
	if len(problems) > 0 {
		t.Fatalf("problems = %q, want none", problems)
	}
	want := []string{"plain", "**bold** `code`", "11.1", "11.2"}
	if strings.Join(rows, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows = %q, want %q", rows, want)
	}
}

func TestMatrixRowsRefusesWhatItCannotRead(t *testing.T) {
	for _, tc := range []struct {
		name string
		body []string
		want string
	}{
		{"unescaped pipe in a cell", []string{matrixHeader, matrixSeparator, "| a | b | c | d |"}, "exactly three cells"},
		{"empty first cell", []string{matrixHeader, matrixSeparator, "|  | b | c |"}, "empty first cell"},
		{"duplicate key", []string{matrixHeader, matrixSeparator, "| a | b | c |", "| a | d | e |"}, "more than once"},
		{"changed header", []string{"| Fixture | Purpose |", "|---|---|", "| a | b |"}, "header"},
		{"second table", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", matrixHeader, matrixSeparator, "| z | b | c |"}, "second table"},
		{"no table", []string{"prose"}, "no table"},
		{"unpiped row after the table", []string{matrixHeader, matrixSeparator, "| a | b | c |", "new | d | e"}, "not blank"},
		{"indented table line", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", " | new | d | e |"}, "indented table line"},
		{"trailing-dot named fixture", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "### 11.5. New"}, "not `### 11.N Title`"},
		{"deeper named fixture", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "#### 11.5 New"}, "not `### 11.N Title`"},
		{"level-2 named fixture", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "## 11.5 New"}, "not `### 11.N Title`"},
		{"level-2, spaced", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "##  11.5 New"}, "not `### 11.N Title`"},
		{"level-2, bare", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "## 11"}, "not `### 11.N Title`"},
		{"level-2, undotted", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "## 11 New"}, "not `### 11.N Title`"},
		{"unnumbered heading", []string{matrixHeader, matrixSeparator, "| a | b | c |", "", "### Vendor fixture"}, "not `### 11.N Title`"},
	} {
		_, problems := matrixRows(append([]string{matrixHeading}, tc.body...))
		if !strings.Contains(strings.Join(problems, "\n"), tc.want) {
			t.Errorf("%s: problems = %q, want one containing %q", tc.name, problems, tc.want)
		}
	}
}

// Both directions fail: a row added to the matrix with no entry, and an entry
// left behind when its row is reworded or removed.
func TestRegistryFailsInBothDirections(t *testing.T) {
	reg := map[string]registration{"a": {tests: []string{"internal/docs:TestX"}}, "stale": {tests: []string{"internal/docs:TestX"}}}
	gap := map[string]string{"b": "none", "c": "none"}
	got := strings.Join(registryProblems([]string{"a", "b", "c", "new"}, reg, gap), "\n")
	for _, want := range []string{`"new" is neither registered`, `registry entry "stale" matches no`} {
		if !strings.Contains(got, want) {
			t.Errorf("problems = %q, want one containing %q", got, want)
		}
	}
	got = strings.Join(registryProblems([]string{"a"}, map[string]registration{"a": {}}, map[string]string{"a": ""}), "\n")
	for _, want := range []string{"both registered and on the gap list", "names no test", "does not say why"} {
		if !strings.Contains(got, want) {
			t.Errorf("problems = %q, want one containing %q", got, want)
		}
	}
}

func TestRegisteredTestsMustExistInTheNamedPackage(t *testing.T) {
	root := repoRoot(t)
	reg := map[string]registration{
		"right package": {tests: []string{"internal/ownership:TestADotDotPrefixedDirectoryIsInsideTheRoot"}},
		"wrong package": {tests: []string{"internal/docs:TestADotDotPrefixedDirectoryIsInsideTheRoot"}},
		"bare name":     {tests: []string{"TestFixtureMatrixIsRegistered"}},
		"testdata":      {tests: []string{"internal/collect/testdata/testmodes/app:TestExternal"}},
	}
	got := testRefProblems(root, reg)
	joined := strings.Join(got, "\n")
	for _, want := range []string{
		`"wrong package": no func TestADotDotPrefixedDirectoryIsInsideTheRoot in internal/docs`,
		`"bare name": "TestFixtureMatrixIsRegistered" is not`,
		`"testdata": internal/collect/testdata/testmodes/app:TestExternal is under testdata`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("problems = %q, want one containing %q", got, want)
		}
	}
	if strings.Contains(joined, `"right package"`) {
		t.Errorf("problems = %q, want none for the right package", got)
	}
}

func TestGapBudgetIsARatchet(t *testing.T) {
	if p := budgetProblems(3, 3); len(p) != 0 {
		t.Errorf("at budget: %q, want none", p)
	}
	if p := budgetProblems(4, 3); len(p) == 0 {
		t.Error("over budget: no problem, want the gap list refused")
	}
	if p := budgetProblems(2, 3); len(p) == 0 || !strings.Contains(p[0], "lower gapBudget to 2") {
		t.Errorf("under budget: %q, want an instruction to lower it", p)
	}
}
