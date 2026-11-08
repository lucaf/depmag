# First public release: scope and versioning

**Status:** Proposed. Written 2026-11-06 against
`1fda48626247b0ee5e83b94a3192671db4db2cb9`, `main` when it was written.

This is a proposal for the owner. It amends no specification, Accepted ADR,
governance file or earlier record, and it decides no product question.
Accepting it would adopt it as the plan for the first release. That would not
publish a release, and would not establish that any requirement below is met:
each row of *Proposed acceptance conditions* says what evidence is still owed.

Sources are marked as they are used: *inspected* (read in the repository at
the commit above), *owner report* (relayed through the owner's brief of
2026-11-06), *interpretation* and *proposal*.

## Starting point

- *Inspected.* No local tag exists (`git tag -l` prints nothing), and no
  record under `docs/` or `spec/` proposes a release number or a versioning
  policy. Tags on the remote were not inspected; that needs network access.
  `CORPUS-CONCLUSION.md` says its continuation decision "does not declare the
  product complete or ready for a public release"
  (`docs/implementation/CORPUS-CONCLUSION.md:78`).
- *Inspected.* The module path is `github.com/lucaf/depmag`, its `go`
  directive is `1.26.3`, it requires no module, and there is no `go.sum`.
- *Owner report.* The completion milestone recorded in `COMPLETION-SCOPE.md`
  is closed, and all three CI jobs are green on the commit above. Its
  exclusions placed entries relative to that milestone. They are not release
  decisions, and this proposal does not treat them as such.

## Release identity

*Proposal, provisional.* The first public release is **`v0.1.0`**, an
immutable Git tag on the accepted commit that carries the last
release-preparation change. `v0` keeps the module path unchanged; a `v2` or
later tag would need a `/v2` path suffix, and `v1.0.0` would assert the
stability below declines to promise. The number is the owner's to choose.
It stays provisional: no local tag was found, and no remote source was
checked. Its presence here is neither publication nor confirmation that it
is available.

*Proposal: the release-identifier check.* A bounded, owner-authorized
network check of two sources: the tags the canonical repository advertises,
and any existing record of the module at that version in the public Go
module proxy and checksum database. It shows only what those sources hold
when checked, not absence from every cache or service. It runs before the
owner confirms the identifier, before the final release-preparation commit
writes it into the tree, and before the final prepublication build and CI.
If a checked source already records the version, or the result is
inconclusive, the evidence goes back to the owner before anything proceeds.
Nothing published is deleted or replaced. The shared local module cache is
not used to resolve the identifier.

## Compatibility policy

*Proposal*, for the release notes and the README:

> DepMag is initially released as 0.x. CLI, JSON and configuration
> interfaces may change between releases. Changes and known limitations will
> be documented; no long-term interface compatibility is promised before
> 1.0.0.

0.x does not relax any current requirement. A release is still held to the
specification and Accepted ADRs, its documented behaviour, and its
correctness. The policy says only that a later release may change an
interface, and that it must say so when it does.

| Surface | Proposed 0.x boundary |
|---|---|
| CLI invocations and flags | §6.1's grammar, flags and exit codes (0 analysed, 2 error) as the release ships them. A later 0.x release may add, rename or remove them; each change is listed in its notes. A new named flag need not invalidate an existing positional form. |
| JSON documents | §8.4's documents under `schema_version` 1, as adopted. JSON is the intended machine-readable format, but it is not stable under 0.x: a release may change a document, and its notes say how. `schema_version` describes document shape. It is not the application's version, and it never says that two results are comparable (§8.4). |
| Configuration files | §4.6's `.depmag.json`, read strictly: an unknown key is refused (`dec.DisallowUnknownFields()`, `internal/ownership/config.go:337`). A file written for a later release may therefore be refused by an earlier one. The file carries no version field. |
| Human-readable terminal output | No public compatibility guarantee. It is not a machine-readable interface and has no byte-for-byte promise between releases. See *Terminal output*. |
| Toolchains and platforms | Pending owner selection; see *Tested environments*. |
| Producing-release identification | Outputs do not name their producer; see *Identifying the producing release*. |

### Questions that bear on these boundaries

*Interpretation.* Only questions that would change a promise above are
listed. O5 (first-party reverse imports) and O6 (graph output) would add
commands or formats. O7 asks which packages §4.8's `owners(p)` is defined
over; it reaches at least one screen sentence and some comments, and leaves
open whether more follows. No boundary above promises what O5, O6 or O7
would settle, so none of them blocks the release.

- **O9, WSL's Windows-drive mount.** It bears on the supported-environment
  statement. The release can say that a checkout on the Windows side is not
  tested, without deciding O9.
- **O8, path policy.** It is an owner release decision, set out under
  *ADR-0001's absolute-path rule (O8)* below. Not advertising a path
  guarantee does not remove the rule.
- **ADR-0007's J2 and ADR-0008's S10.** These show that `schema_version` 1
  already admits conditional fields. ADR-0008's S10 keeps it at 1 while
  `--all-paths` adds `paths_reported` and `paths`, and states their presence
  rules. ADR-0007's J2 was not selected; it records that such a field "raises
  a `schema_version` question" and does not decide it. So a conditional field
  does not by itself need a new version. A future field is a question for its
  own decision, through §8.4 and an ADR.

## Terminal output

*Proposal.* The public policy is that terminal output has no compatibility
guarantee.

*Inspected.* Internal preservation is a separate commitment, and this policy
leaves it as it is. ADR-0007's condition D requires "an executable comparison
that detects an unintended change to default output". It is implemented as
`TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag/whobaseline_test.go:33`).
That test compares exit status, stdout and stderr byte for byte, in text and
in JSON, for condition D's original cases and for two cases ADR-0008's AC7
added: default output for a complete sole owner with several paths. The
expected bytes were captured from a binary built at `46452cc`, as
`cmd/depmag/testdata/whobaseline/README.md` records, and only the invoked
toolchain's version is substituted. So the owner's relayed description,
that condition D pins default terminal output byte for byte, holds for
default `who` output on those fixtures and flags. It does not hold for every
screen; other output is not covered by this baseline. The baseline tests a
subset of ADR-0007 C6's and ADR-0008 S12's byte-preservation obligations
and does not define their scope.

These checks guard against regressions. They stay in force under the public
policy. They are not made disposable by the fact that the public terminal
output carries no promise.

## Identifying the producing release

*Inspected.* What the outputs carry today:

- The §8.4 envelope lists `schema_version`, `target`, `effective_context`,
  `config`, `classification`, `findings`, `matched_packages`,
  `first_party_modules`, `modules` and §4.8's three fields. §8.4 closes with
  "Nothing else is emitted" (`spec/depmag_spec.md:2360`). The envelope has no
  DepMag version field, and the implementation's `envelope` type has none.
- `effective_context` holds graph-affecting inputs (§2.2), among them
  `toolchain`. That is the Go toolchain that ran the analysis, not the DepMag
  release that produced the output.
- `schema_version` is the constant `SchemaVersion = 1`
  (`internal/report/document.go:24`). §8.4 says "It says what shape a
  document has, and never that two results are comparable"
  (`spec/depmag_spec.md:2224–2225`).
- The screen prints `analysed with <go version>`. Again, that is the invoked
  toolchain.
- The CLI has no version command or flag. §6.1's grammar has three commands.
  By reading the dispatcher, not by a run, `depmag --version` is refused as
  "is a flag, not a command", exit 2.
- The Go toolchain embeds build information in the binary, and
  `go version -m <binary>` reads it. The repository's corpus tooling already
  identifies a DepMag executable by its SHA-256 and this build information,
  including `vcs.revision`
  (`identityOf`, `internal/corpusownership/session.go:67`).
  That tooling is internal and does not reach a user.

Distinctions this proposal keeps:

- The application's version is not `schema_version`, which describes
  document shape.
- Different DepMag releases may produce different graphs or results for
  otherwise identical supplied inputs and `effective_context`. ADR-0006
  records such a case: results produced before and after it "can have
  identical §8.4 identity fields while reporting different answers"
  (`docs/decisions/ADR-0006-package-loads-without-pgo.md:186–187`).
- Identifying the producer would not by itself establish comparability.
  Whether the producer belongs to a result's identity is not decided here.

*Proposal for `v0.1.0`.* Outputs carry no embedded producer identifier, and
users retain producer provenance separately. Embedded producer
identification is not proposed for this release. Choosing it would require a
separate authority and implementation proposal before release scope could be
finalized.

Current authority and preservation obligations remain binding unless changed
through their proper route. Internal test changes do not amend that
authority.

The provenance the release notes would ask users to keep:

- primary: the exact source commit, evidence that the tree was clean when
  built (`git status --porcelain` empty), and the binary's SHA-256;
- supplementary: `go version <binary>` and `go version -m <binary>`.

The supplementary output reports what the build stamped; it does not prove
which release was built, and is not relied on to name one. A build reporting
`(devel)` carries build information; that is not missing information.
**Pending owner decision.**

## Proposed release work

**D51 and D62: a bounded investigation before any fix is specified.**
*Interpretation, not established.* Both entries describe a load failure
reported as `target matches no package`. `NoMatch()` classifies the whole
invocation's stderr by substring. D51's trigger is `"is not in std",`
(`internal/gotool/gotool.go:140`), from an import, not the target. D62's is
`"matched no packages",` (`internal/gotool/gotool.go:138`), printed for
`./empty/...` beside `./broken`, whose own load fails on a missing module.
`probeUnresolved` then puts every failing per-pattern probe among the
unmatched (`case err != nil || len(raw) == 0:`,
`internal/collect/target.go:477`). D62 records, relayed from its review on
go1.27.1 under `--tests=include`: `./broken` alone exits 2 with the Go
command's load failure; `./empty/... ./broken` exits 2 with
`target matches no package: ./empty/... ./broken`; adding `./cmd/...` gives
that line, then D60's conflict, at `d2c7584`. The semantic review of
`962b2a6` reports, relayed, that D51's single-pattern case exits 2 through
the fallback taken when every pattern fails: `probeUnresolved` returns nil
(`if len(bad) == len(patterns) {`, `internal/collect/target.go:490`) and the
caller names every pattern. By the semantic review of `98f253d`'s reading,
relayed and not run, D62's second row reaches the same fallback. So a change
confined to `probeUnresolved` is not assumed sufficient. Whether D51 and D62
share one cause is what the investigation would establish. On each input
below, and on the three CI toolchains, it would record:

- the failure condition and the Go command's own stderr and exit status;
- DepMag's diagnostic and exit status (D51's entry records the diagnostic
  but no exit status);
- whether the target pattern matched packages, as distinct from whether the
  package load failed;
- which error wins when several apply, D62's third row among them, where a
  conflict follows the zero-match line;
- whether a correction changes only the diagnostic, or also what is
  collected or which inputs succeed. For example, `"is not in std"` may also
  be what classifies a genuine non-matching std-like pattern.

The inputs are D51's tree, D62's `dotbroken` rows, and D62's unmeasured
`exclude` and `only` modes. The fix, and any authority question it raises,
would be proposed after the investigation, not before. Any diagnostic fix
must check the preservation obligations and expectations it affects,
including stderr cases; condition D's baseline holds only some of them.

*Proposal, D62's disposition.* D62 was deferred beyond the completion
milestone on 2026-10-29. That deferral is left as it was recorded, and it
does not settle the release. The investigation is in the release gate,
because, by D51's and D62's accounts, an ordinary user mistake, such as
an import missing from std, is reported as a target matching nothing.
Whether the fix also gates the release is the owner's decision once the
investigation has shown what the fix changes.

**D61: proposed for explicit deferral, as a known limitation.**
*Proposal.* Its exclusion from the completed milestone does not settle the
release; the owner decides. Under
`--tests=include` and `only`, the layout fails closed: exit 2, no result.
The entry relays reviews that measured `go test` failing on that layout
with an import cycle. The defect is the false claim that it is "not a
user error" (`internal/collect/reported.go:198`). A correction is not
necessarily a message change. If the guard is relaxed so that the layout
succeeds, that changes behaviour. Before implementation, the work would
need to settle:

- whether §10.3's merge by underlying path may hold one path in two modules;
- whether a layout `go test` rejects should be analysed at all;
- if it is refused, what diagnostic and class are correct.

The reproduction to rerun is the entry's `xtpath` tree, `surface --json`
under all three modes on `./p` and `./...`, with `go list -deps -test` and
`go test` as controls, on Linux and the CI toolchains. That reproduction was
not run for this proposal. The release notes would name the layout and the
misleading wording.

**D37: proposed for explicit deferral, as a stated limit.** *Inspected.*
Three of
D37's rows were applied at `47610fe`. Three items remain:

- the local-to-first-party row's wrong invariant, "promoted modules leave
  external surface";
- the two duplicate-key observations.

Each row is registered with no gap (`gapBudget = 0`). The local row's test
reads the owner's corrected invariant, ruling Q4c in `MATRIX-READINGS.md`.
What remains is §11 text, the owner's to correct. There is also a broader
confidence gap that `COMPLETION-SCOPE.md` records: D36's check proves that a
row maps to tests, not that the mapped tests exercise it.

*Interpretation and proposal.* Neither gap changes shipped behaviour, so
neither blocks the release. Both are listed as limits. The owner may apply
the §11 text before the tag, as a specification commit.

**Unimplemented requirements: one proposed framework.** For each current
requirement that the release would not meet, the owner chooses:

- **A.** Meet the requirement before release.
- **B.** Explicitly exclude its implementation from this release, recording
  that the requirement remains unmet and that the release does not claim
  full specification conformance.
- **C.** Amend the requirement through the appropriate authority route.

A release-scope exclusion (B) is not an amendment, a discharge or evidence
of conformance. Whether a defect is filed is a separate owner decision under
each choice. This record files, implements and amends nothing.

**D55, §2.2.2's toolchain warning.** *Inspected.* §2.2.2: "A difference is
reported as a **warning** rather than a hard incompatibility"
(`spec/depmag_spec.md:215–216`), "but it is never silently ignored". §8.4
restates it: "a toolchain difference is a warning, never silently ignored"
(`spec/depmag_spec.md:2219–2220`). D55 records that DepMag compares no two
results and issues no such warning; each result records
`effective_context.toolchain`. The owner's `3a00f9a` reworded §11's two
comparability rows because they "described behaviour the specification has
decided not to build yet", and said §2.2.2's rule "stays where it is, to be
applied by whoever holds two results". D55 says the warning "waits on a
decision §15 has deferred".

*Interpretation, for the owner first.* The passive sentence does not say who
reports the warning: DepMag, or whoever compares two results. If it binds
DepMag, A, B and C apply; A needs a comparison facility, which §15 defers
and §6.1 does not name. If the owner rules that it binds whoever compares,
that ruling goes through the specification route, and the release notes
tell users to compare `effective_context.toolchain`. This record decides
neither.

**§4.6 configuration scaffolding.** *Inspected at `1fda486`.* In
`spec/depmag_spec.md`, §4.6 *Configuration*, its *Rules* list, lines
860–862: "`depmag` must be able to scaffold a starting configuration
listing every `local` module with a suggested class and the evidence behind
the suggestion". It is worded "must", in the normative specification, present
since `7b40d43`. §4.5 lets a heuristic "propose" a classification "in
configuration scaffolding output", and §13.1 step 4a lists scaffolding. The
CLI dispatches only `surface`, `impact` and `who`, the commands §6.1 names.
The nearest output is `surface`'s list of unclassified local modules with
each one's basis and "Classify these in .depmag.json to include or exclude
them." (`localBucket`, `internal/report/surface.go`), with no suggested class
and no configuration written. A search of the defect and pending-decision
records for "scaffold" found no defect entry or disposition for it.

*Interpretation.* A current requirement, unimplemented by this reading, with
no recorded disposition. A, B and C apply. A would add a command or flag,
which needs §6.1 amended first. Whether `surface`'s list partly meets it is
for the owner.

**ADR-0001's absolute-path rule (O8).** *Inspected.* Accepted ADR-0001
states "An absolute path never appears in output, on any path, success or
failure."
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:215`). O8
asks how far that rule reaches and what §9.4's diagnostics clause allows,
and records that, "Read as covering all output, it does not hold today"
(`docs/decisions/PENDING-DECISIONS.md:1854`), naming D26.

*Proposal.* The owner first rules, through O8, whether current behaviour
leaves the requirement unmet. If it does, A, B or C applies as for any other
current requirement. A public compatibility policy that promises nothing
about paths does not discharge an Accepted ADR's rule. This record answers
neither O8 question and adds no exception. The completion milestone's
treatment of O8, under *O8 and the path-policy entries* in
`COMPLETION-SCOPE.md`, stays as recorded; it does not decide the release.

Fixing the defects above would not show that every answer DepMag gives is
correct, or that every failure exits 2. The release notes list open defects
as known limitations. They do not certify their absence.

## Tested environments

*Established evidence only.*

- CI: `ubuntu-latest`, by `.github/workflows/check.yml`, on Go 1.26.3,
  1.26.8 and 1.27.1; green results are owner-reported. In those jobs the same
  toolchain built DepMag and was invoked by it.
- The runner's architecture is not established here.
- Not covered: other Linux architectures, a binary built by one toolchain
  invoking another, intervening or later Go versions, and other hosts.
  Build-context settings such as `--goos=linux` change the analysed graph,
  not the host.
- The session measurements this record cites were not taken by CI; the
  whobaseline captures, D61 and D62 record darwin/arm64.

*Pending.* The supported environment is the owner's selection, and needs
the clean-install verification below. §15.1 requires a POSIX host and
excludes native Windows; WSL is not tested, and O9 is open.

## Installation and first-use verification

*Inspected.* README documents one path, a build inside a checkout
(`go build -o depmag ./cmd/depmag`, `README.md:288`). It documents no
install from a release and no first-use example for a binary outside the
checkout. Its marked examples run in fixture directories of the source
tree. Its `cli/cli` example needs a clone and a populated module cache.
Three things should be kept apart:

- a build inside an established development checkout, which `make check`
  and CI exercise;
- an installation from the release;
- invoking the installed binary from outside any checkout.

The established gap is narrower than "never tested": no clean-environment
verification is recorded.

*Proposal: distribution method.* A source release identified by an
immutable tag, built by the documented command from a checkout of that tag.
No prebuilt binaries and no release automation. `go install …@v0.1.0` is not
advertised as a supported path unless a separate verification plan for that
exact path is approved and completed.

**A. Before publication.** On a fresh environment of each selected kind:
its own isolated `GOPATH`, module cache and build cache, a new `HOME`, git
and the Go toolchain installed, `GOTOOLCHAIN=local` throughout, a defined
acquisition procedure, and a fresh checkout of the exact proposed release
commit. No metadata from a shared cache is reused. This validates the
checkout-and-build route. It is not a module-zip or `go install` rehearsal.

| Step | Evidence |
|---|---|
| Environment | OS release, architecture, `go version`, `git --version`, and `go env GOOS GOARCH GOPROXY GOFLAGS GOTOOLCHAIN`. |
| Acquisition | How the commit reached the environment, and `git rev-parse HEAD` equal to the proposed commit. |
| Build | The documented build command and its exit status. |
| Producer provenance | The commit, `git status --porcelain` output, the binary's SHA-256; supplementary `go version <binary>` and `go version -m <binary>`. |
| Invocation outside the checkout | From a directory outside any module: `depmag` with no arguments prints usage and exits 2. `depmag surface -h` is expected to exit 2 with the flags on stderr: by reading, `fs.Parse` returns an error for `-h` and `run` returns 2. |
| First use | The self-contained first-use example the release README will document, run from outside the source tree, its exit status, and its output compared with the README's quotation. |
| Offline | The first-use example rerun with the network disabled: exit 0 and the same output. A target whose dependencies are missing from the cache exits 2 with §9.2's diagnostic naming what is missing. |

**B. Publication.** After A and the other prepublication requirements pass,
the owner separately authorizes pushing the tag. The push uses the confirmed
identifier and refuses to overwrite an existing tag. A public tag is not a
reversible test fixture.

**C. After publication.** Retrieve the published tag in an environment with
independently isolated caches and follow the documented source-build
instructions, recording the same evidence as in A. If it fails, the failure
is reported to the owner, and the published tag is not moved or replaced.
Any corrective release needs a new version and the owner's authorization.

**Future authorizations**, distinct, and none granted by this record:

- the release-identifier check, before the identifier is confirmed;
- acquiring the dependencies and environments for stages A and C;
- pushing `main` for final-tip CI, separately from the tag;
- publishing the tag (stage B);
- retrieving the published source for verification (stage C).

## Preservation expectations

*Proposal.* A future change to diagnostics, behaviour or producer
identification names the existing expectations it actually affects. It then:

- keeps the historical baseline captures and their provenance as they are,
  `cmd/depmag/testdata/whobaseline` among them;
- changes only the expectations for behaviour it intends to change, and says
  why each changed;
- keeps the checks that catch unintended output changes;
- leaves current authority and preservation obligations binding unless
  they are changed through their proper route; an internal test change does
  not amend them.

Golden files are not regenerated wholesale. No old baseline is described as
containing behaviour introduced after it was captured. The public
compatibility policy and internal regression acceptance are different
commitments: the first promises users nothing about terminal bytes; the
second still requires every intended output change to be identified, and
every unintended one caught.

## Proposed acceptance conditions

None of these is accepted. Kinds: **F** required work, a fix or a required
document; **I** an investigation before a fix can be specified; **P** a
release-policy decision; **D** proposed for explicit deferral; **O** an optional
enhancement; **V** verification.

| Kind | Requirement | Evidence needed | Current state | Next task or owner decision |
|---|---|---|---|---|
| P | Version `v0.1.0` and the 0.x policy | The owner's acceptance of this record | Proposed; identifier provisional | Owner decision |
| V | Release-identifier check | The check's result for the canonical repository's tags and the public module proxy and checksum database, returned to the owner | Not run | Authorized check, before the identifier is confirmed and before the final release-preparation commit |
| P | Producer provenance, not embedded | Release notes stating that outputs do not name their producer and listing the provenance to keep; stage A recording it | No producer in any output; no version command | Owner decision |
| P | Terminal output carries no public guarantee | Policy text in the release notes | Proposed; internal checks unchanged | Owner decision |
| P | Supported-environment selection | The owner's selection, within the tested evidence, verified by stage A | `ubuntu-latest` CI on three Go versions, owner-reported green | Owner decision |
| I | D51 and D62: a shared cause or not | The per-input record in *Proposed release work* | Mechanism read; D51's exit 2 relayed from review | A bounded investigation task |
| F or D | D51 and D62 correction | A fix with its regression tests, or the owner's deferral listed in the notes | Open | Owner, after the investigation |
| D | D61 | A known-limitations entry | Open, deferred 2026-10-29 | Owner confirms the deferral for the release |
| D | D37's §11 text, and mapped-not-exercised coverage | A stated limit; optionally the owner's §11 commit | One row and two observations open | Owner decision |
| P | D55 | The interpretation ruling, then A, B or C where it binds DepMag; whether to file anything | No warning is issued; the reading is open | Owner decision |
| P | §4.6 scaffolding | A, B or C; whether to file a defect | Unimplemented by reading; no recorded disposition found | Owner decision |
| P | ADR-0001's absolute-path rule (O8) | The owner's O8 ruling on whether it is unmet; then A, B or C | O8 open | Owner decision |
| F | Release notes: changes, known limitations, unmet requirements under B, the compatibility policy, and the provenance to keep | A reviewed notes file in the tagged tree | None exists | A records task after the decisions above |
| F | README install and first-use section | The source-checkout build of the tag, a self-contained first-use example, offline behaviour, provenance recording | Checkout build only | A documentation task |
| P | README status wording | The owner's edit of the status label | "Status: early implementation." | Owner. Suggested: "**Status: 0.x pre-release.** First public release `v0.1.0`; interfaces may change before 1.0.0; see the release notes for known limitations." |
| V | Prepublication verification (stage A) | The table in *Installation and first-use verification*, on the exact proposed commit | Not recorded | Authorized run before publication |
| V | Final-tip verification | After the last release-preparation commit: `make check` unpiped on a clean history-bearing clone of the tip, and Linux CI green on Go 1.26.3, 1.26.8 and 1.27.1 for that exact SHA | Owner reports CI green at `1fda486`, which is not the final release tip | Run at the final tip |
| P | Tag and publication (stage B) | The owner's explicit authorization, after the identifier check, stage A and the final-tip verification pass; the confirmed identifier, with no existing tag overwritten | No local tag | Owner action |
| V | Postpublication verification (stage C) | Stage A's evidence from the published tag, with isolated caches; a failure reported to the owner, the tag not moved | — | After publication |
| O | Embedded producer identification or a version command; a verified `go install` path; prebuilt binaries; release automation; macOS CI; the default-selected-path marker | A separate proposal for each | Not proposed for `v0.1.0` | Later 0.x releases |

## Owner decisions this proposal needs

1. The version, `v0.1.0` or another, confirmed only after the
   release-identifier check, and the 0.x policy text.
2. Whether outputs stay without an embedded producer identifier for this
   release, with provenance kept separately.
3. The terminal-output policy, and the supported environment.
4. D55: who the warning binds; then A, B or C if it binds DepMag; and
   whether to file anything.
5. Scaffolding: A, B or C, and whether to file a defect.
6. O8: whether ADR-0001's absolute-path rule is unmet; if so, A, B or C.
7. Whether D61 and D37's §11 text are deferred for the release.
8. Whether a D51/D62 fix gates the release, decided after the investigation.
9. The README status wording.
10. Each future authorization listed under *Installation and first-use
   verification*.

*Proposal.* Once decisions 2 to 7 are made, the first task is the bounded
D51/D62 investigation. It changes no code, and needs no network access
beyond toolchains already installed.

## Outcome, 2026-11-08: the D51/D62 repair

Added after the proposal above, which is left as written. Nothing here
accepts the proposal, decides decision 8, or adds anything to the release
gate.

*Repaired, on a candidate, not accepted on `main`.* D51, D62 and D65 are
repaired in `704e630aea81fadd91517fff74642d82d850e62e` on
`candidate/d51-d62-minimal-fix-20261108`. The investigation the I row asked
for was answered by that work: D51 and D62 share one cause, the three
coupled sites of the per-pattern probe (a failed load counted as matching
nothing, the all-failed result discarded, and every pattern then named),
and the fix changes only the diagnostic of failed targets, not what is
collected or which inputs succeed. The measurements, tests and the owner's
instruction for the replacement diagnostic (the original Go failure where
no pattern is established as matching nothing) are in `DEFECTS.md` under
D51, D62 and D65.

*Withdrawn.* The earlier, unmerged repair on
`candidate/d51-d62-classifier-fix-20261107` (frozen at `a35f68e`) is not
carried, nor are the requirements and owner dispositions recorded only by
its briefs, on the owner's brief of 2026-11-08.

*Undecided.* Whether the fix gates the release (decision 8). Whether a
nested module's literal directory, a missing import path of the main
module, or `./...` from a pure go.work root, each beside a pattern matching
nothing, is a pattern to be named under §4.3.1. How a zero-match beside an
offline failure meets §9.2. Conflict recovery outside the existing gate, a
proposal. Each is recorded under D62 in `DEFECTS.md`.

## Correction, 2026-11-08: a failure beside a pattern matching nothing

Added after the outcome above, which it corrects in part; the proposal and
that outcome are left as written. Nothing here decides decision 8 or adds
anything to the release gate.

*Superseded.* The outcome's "Undecided" sentence, "How a zero-match beside
an offline failure meets §9.2", was wrong to file that as undecided: at
`40592e8` the mixed diagnostic dropped the target's failed load, so for
`./empty/... ./broken` with `./broken`'s module uncached, offline, nothing
named the missing module, which fails §9.2. That was a defect.

*Repaired, on the candidate, not accepted on `main`.* In
`d651ffa62a2b0171b0a95c4498da82b755650793`, where some pattern is
established as matching nothing and another pattern's load failed without
establishing anything, DepMag reports the zero-match line, then the
target's original Go failure once, then any conflict. That meets §9.2 for
the case above: the failure names the module and carries the offline note.
§9.2 is the requirement; reporting the original failure in every such mixed
case, and the order, are the owner's instruction of 2026-11-08, recorded
under D62 in `DEFECTS.md`.

*Still open.* §9.2 is not met where the zero-match is a failing form
(`./nosuch`, `./empty`, `./nosuch/...`) beside the uncached module: the
combined failure then names no module (recorded under D62). The
classifications stay open: `./...` from a pure go.work root, a nested
module's literal directory, and a missing main-module import path, whose
failures are now shown but which are not named as matching nothing.
Whether the fix gates the release (decision 8) and the conflict-recovery
proposal are unchanged.

## Clarification, 2026-11-08: the residual §9.2 case

Added after the correction above, which it corrects in part. The proposal,
the outcome and that correction are left as written. Nothing here decides
decision 8, O8 or any open pattern classification, or adds anything to the
release gate.

*Superseded.* The correction's "the combined failure then names no module"
is wrong. For `./nosuch`, `./empty` or `./nosuch/...` beside the uncached
module, the Go command's combined failure contains `go: downloading
example.com/x v1.0.0`, which names the module. What the captures show
missing is a statement that its source is unavailable. The Go command
reports only the pattern's own error. DepMag's offline note is absent too.
The probe of `./broken`, which DepMag runs on that route, does report it
(`module lookup disabled by GOPROXY=off`), and the bounded repair does not
carry a probe's error. That is an implementation limit. Whether the
resulting diagnostic meets §9.2's "a clear diagnostic naming what is
missing" is left open, not decided either way. The evidence and its limits
are under D62 in `DEFECTS.md`.

*Unchanged.* `./empty/... ./broken` is the case the correction repairs. The
combined failure itself states the unavailable source there, and DepMag now
reports it with the offline note.

## Correction after the review of 6631b43, 2026-11-08: the open §9.2 question

Added after the clarification above, which it corrects in part. The
proposal, the outcome, the correction and the clarification are left as
written. Nothing here decides the §9.2 interpretation, decision 8, O8 or any
pattern classification, or adds anything to the release gate.

*Superseded, both explicitly.* In the correction of 2026-11-08, under
*Still open*:

- the premise "the combined failure then names no module" is false: the Go
  command's combined failure contains `go: downloading example.com/x
  v1.0.0`;
- the conclusion "§9.2 is not met where the zero-match is a failing form
  (`./nosuch`, `./empty`, `./nosuch/...`) beside the uncached module" is
  withdrawn. Whether that case meets §9.2 is open, as restated below.

The clarification above already called the premise wrong. Its own wording
of the open question ("Whether the resulting diagnostic meets §9.2's ...")
is superseded by the restatement here.

*The open question.* For the residual literal and wildcard-error cases
(`./nosuch`, `./empty` or `./nosuch/...` beside `./broken`), the module is
named in a progress line, but the recorded combined output contains no
explanation that its source is unavailable. Whether the resulting diagnostic
clearly communicates what is missing, as §9.2 requires, remains unresolved.

*Case B, qualified.* The correction's "That meets §9.2 for the case above:
the failure names the module and carries the offline note" stands, read with
this:

- case B also names `example.com/x` only in the downloading line;
- what distinguishes it is the further explanation that module lookup is
  disabled, `broken/b.go:3:8: module lookup disabled by GOPROXY=off`, with
  DepMag's offline note;
- §9.2 requires neither that phrase nor the note by name.

The current code's output for case B rests on test assertions that check
that wording, not on a preserved complete diagnostic. What those tests
establish, and the evidence limits, are under D62 in `DEFECTS.md`.
