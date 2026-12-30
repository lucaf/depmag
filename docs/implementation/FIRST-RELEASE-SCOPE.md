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
  The corpus conclusion says its continuation decision "does not declare the
  product complete or ready for a public release"
  ([the conclusion](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-CONCLUSION.md#what-stays-conditional)).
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
| Configuration files | §4.6's `.depmag.json`, read strictly: an unknown key is refused (`dec.DisallowUnknownFields()`, `internal/ownership/config.go:337` at `1fda486`). A file written for a later release may therefore be refused by an earlier one. The file carries no version field. |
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
`TestWhoDefaultOutputMatchesTheBaseline`
(`cmd/depmag/whobaseline_test.go:33` at `1fda486`).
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
  "Nothing else is emitted" (`spec/depmag_spec.md:2360` at `1fda486`). The envelope has no
  DepMag version field, and the implementation's `envelope` type has none.
- `effective_context` holds graph-affecting inputs (§2.2), among them
  `toolchain`. That is the Go toolchain that ran the analysis, not the DepMag
  release that produced the output.
- `schema_version` is the constant `SchemaVersion = 1`
  (`internal/report/document.go:24`). §8.4 says "It says what shape a
  document has, and never that two results are comparable"
  (`spec/depmag_spec.md:2224–2225` at `1fda486`).
- The screen prints `analysed with <go version>`. Again, that is the invoked
  toolchain.
- The CLI has no version command or flag. §6.1's grammar has three commands.
  By reading the dispatcher, not by a run, `depmag --version` is refused as
  "is a flag, not a command", exit 2.
- The Go toolchain embeds build information in the binary, and
  `go version -m <binary>` reads it. The repository's corpus tooling, since
  removed, identified a DepMag executable by its SHA-256 and this build
  information, including `vcs.revision`
  ([`identityOf`](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/internal/corpusownership/session.go#L67)).
  That tooling was internal and did not reach a user.

Distinctions this proposal keeps:

- The application's version is not `schema_version`, which describes
  document shape.
- Different DepMag releases may produce different graphs or results for
  otherwise identical supplied inputs and `effective_context`. ADR-0006
  records such a case: results produced before and after it "can have
  identical §8.4 identity fields while reporting different answers"
  (`docs/decisions/ADR-0006-package-loads-without-pgo.md:#`).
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
(`internal/gotool/gotool.go:140` at `1fda486`), from an import, not the target. D62's is
`"matched no packages",` (`internal/gotool/gotool.go:138` at `1fda486`), printed for
`./empty/...` beside `./broken`, whose own load fails on a missing module.
`probeUnresolved` then puts every failing per-pattern probe among the
unmatched (`case err != nil || len(raw) == 0:`,
`internal/collect/target.go:477` at `1fda486`). D62 records, relayed from its review on
go1.27.1 under `--tests=include`: `./broken` alone exits 2 with the Go
command's load failure; `./empty/... ./broken` exits 2 with
`target matches no package: ./empty/... ./broken`; adding `./cmd/...` gives
that line, then D60's conflict, at `d2c7584`. The semantic review of
`962b2a6` reports, relayed, that D51's single-pattern case exits 2 through
the fallback taken when every pattern fails: `probeUnresolved` returns nil
(`if len(bad) == len(patterns) {`, `internal/collect/target.go:490` at `1fda486`) and the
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
user error" (`internal/collect/reported.go:198` at `1fda486`). A correction is not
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

Each row is registered with no gap (`gapBudget = 0` at `7d939d4`). The local row's test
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
(`spec/depmag_spec.md:215–216` at `1fda486`), "but it is never silently ignored". §8.4
restates it: "a toolchain difference is a warning, never silently ignored"
(`spec/depmag_spec.md:2219–2220` at `1fda486`). D55 records that DepMag compares no two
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
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:215` at `7d939d4`). O8
asks how far that rule reaches and what §9.4's diagnostics clause allows,
and records that, "Read as covering all output, it does not hold today"
([O8](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o8--how-far-adr-0001s-absolute-path-rule-reaches-and-what-94s-diagnostics-clause-allows--resolved-21-46-84-94-11-and-16)), naming D26.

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
(`go build -o depmag ./cmd/depmag`, `README.md:#`). It documents no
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
no pattern is established as matching nothing) are under
[D51](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d51--an-import-missing-from-std-is-reported-as-a-target-matching-no-package),
[D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d62--beside-a-pattern-matching-nothing-a-pattern-whose-load-failed-otherwise-is-reported-as-matching-nothing) and
[D65](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d65--a-package-failing-under-a-users-overlay-is-reported-as-a-target-matching-no-package).

*Withdrawn.* The earlier, unmerged repair on
`candidate/d51-d62-classifier-fix-20261107` (frozen at `a35f68e`) is not
carried, nor are the requirements and owner dispositions recorded only by
its briefs, on the owner's brief of 2026-11-08.

*Undecided.* Whether the fix gates the release (decision 8). Whether a
nested module's literal directory, a missing import path of the main
module, or `./...` from a pure go.work root, each beside a pattern matching
nothing, is a pattern to be named under §4.3.1. How a zero-match beside an
offline failure meets §9.2. Conflict recovery outside the existing gate, a
proposal. Each is recorded under [D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d62--beside-a-pattern-matching-nothing-a-pattern-whose-load-failed-otherwise-is-reported-as-matching-nothing).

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
under [D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d62--beside-a-pattern-matching-nothing-a-pattern-whose-load-failed-otherwise-is-reported-as-matching-nothing).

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
are under [D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d62--beside-a-pattern-matching-nothing-a-pattern-whose-load-failed-otherwise-is-reported-as-matching-nothing).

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
establish, and the evidence limits, are under
[D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d62--beside-a-pattern-matching-nothing-a-pattern-whose-load-failed-otherwise-is-reported-as-matching-nothing).

## Decisions, 2026-11-09: revised first-release scope

Added after the sections above, which are left as written: the proposal,
its acceptance table, its numbered decisions and the dated sections of
2026-11-08. Relayed from the owner's brief of 2026-11-09, which withdrew an
earlier brief of the same day; nothing from that brief is carried, and in
particular not its producer deferral, its conditional exclusion of D55, its
exclusion of scaffolding or its deferral of D61 and D37.

This section records owner decisions and the work they require. It amends
no specification text, Accepted ADR or governance file, and it does not
itself amend normative authority: where a decision needs an amendment, the
amendment is listed below as work still to do, and until it is accepted
the current text stays binding. Nothing here establishes that any
requirement is met. Two words are used strictly: *superseded*, for a
proposal the owner rejected, and *answered*, for a pending owner choice now
made. A question recorded above as pending was pending; answering it does
not make that record false.

Citations into the specification and code are pinned at `4e0b476`, this
record's starting commit, which was `main` when the section was written.

### Owner decisions

**Decision 1, the identifier.** Not taken by this brief. `v0.1.0` remains
provisional until the release-identifier check (decision 9 below). The 0.x
policy text quoted under *Compatibility policy* is not adopted by this
record. Its "CLI, JSON and configuration interfaces may change between
releases" meets decision 3's exit-code and screen-meaning policy, and how
the release notes word the two together is not decided here.

**Decision 2, producer identification: required for `v0.1.0`.** Outputs
must identify the DepMag that produced them. The producer information is
informational and not part of a result's identity: different producer
versions must not, by themselves, make results incomparable. Producer
information also does not establish comparability. This record does not
decide the field's name, whether it
changes `schema_version`, the exact value for an untagged build, or which
formats carry it.

**Decision 3, support and terminal policy.**

- *Supported platforms:* macOS, Linux and Windows WSL. Native Windows is
  not selected, as §15.1 states: "Native Windows is not a supported host"
  (`spec/depmag_spec.md:3429–3430` at `4e0b476`). The selection is the
  owner's and is not narrowed to the environments verified so far; what is
  verified is under *Verification gaps* below.
- *Exit codes:* the documented semantics of §6.1 are preserved. §6.1
  defines them, and this record does not: `0  analysis completed` and
  `2  analysis or configuration error`, with "DepMag issues no verdicts, so
  it has no failure exit code." (`spec/depmag_spec.md:1411–1418` at
  `4e0b476`).
- *Screens:* the documented meaning of each screen is stable.
- *Bytes:* the exact bytes of terminal output are not publicly promised.
- *Internal checks:* the regression checks described under *Terminal
  output* stay in force, among them condition D's baseline.

**Decision 4, D55: interpretation settled.** §2.2.2's toolchain rule, a
difference reported "rather than a hard incompatibility"
(`spec/depmag_spec.md:215–217` at `4e0b476`), binds whoever holds two
results, not DepMag. DepMag records the toolchain honestly and compares
nothing. No comparison command or diff feature is requested. This is the
owner's ruling. The specification did not say it when this decision was
made; the owner's `84af988` has since added the clarification to §2.2.2,
as row 10 of *The twenty acceptance rows* records. D55 is neither deferred
nor excluded by this decision.

**Decision 5, scaffolding: amend the requirement (C).** §4.6 requires that
"`depmag` must be able to scaffold a starting configuration"
(`spec/depmag_spec.md:860–862` at `4e0b476`). The owner chooses to amend
that requirement, not to meet it or to exclude it from the release. The
owner's rationale: configuration already accepts patterns, so one user
rule can classify many modules. No scaffolding implementation is
requested, and no scaffolding defect is filed. The requirement stayed
normative until its amendment was accepted; ADR-0009, accepted in the
owner's `a82519f`, removed it from §4.6, as row 11 records. This decision is
separate from the completed milestone's discovery disposition, "Configuration discovery on a real repository." (`docs/implementation/COMPLETION-SCOPE.md:#`),
which concerns discovery on the corpus and says nothing of scaffolding.

**Decision 7a, D61: investigate, decide and implement.** The proposed
deferral is rejected. The work investigates, the owner decides, and the
accepted answer is implemented. Neither analysis nor refusal of the layout
is presumed, and the work is not limited to the diagnostic.

**Decision 7b, D37: apply the remaining §11 text.** The proposed deferral
is rejected. What remained was specification text, since applied in the
owner's `0393107` (row 9); no behaviour change is requested.

**Decision 8, the accepted correction.** The D51/D62/D65 bounded repair
already accepted on `main` is this release's correction work. No further
classifier repair is added to the release gate.

**Decision 9, README status.** The drafted status wording in the acceptance
table's README status row is adopted as a template. `v0.1.0` stays
provisional until the identifier check, and the later README task writes
the confirmed identifier. README is not edited by this record.

**Not decided by this brief:** decision 6 (O8) and decision 10 (the future
authorizations). See *Unresolved questions* and *Authorizations not
granted*.

### Superseded and answered

*Superseded* (proposals the owner rejected):

- The *Compatibility policy* table's row "Producing-release
  identification", "Outputs do not name their producer", by decision 2.
- The *Proposal for `v0.1.0`* under *Identifying the producing release*,
  that outputs carry no embedded producer identifier and that embedded
  producer identification is not proposed for this release, by decision 2.
- In the acceptance table's row "Producer provenance, not embedded", the
  evidence requiring "Release notes stating that outputs do not name their
  producer", by decision 2. The release notes will not say that.
- The *Compatibility policy* table's row "Human-readable terminal output",
  insofar as it says "No public compatibility guarantee", by decision 3.
  Its "no byte-for-byte promise between releases" agrees with decision 3
  and stands.
- Under *Terminal output*, "The public policy is that terminal output has
  no compatibility guarantee", by decision 3; and, read with it, that
  section's "the public terminal output carries no promise". Its account of
  the internal checks stands.
- The *Compatibility policy* table's row "CLI invocations and flags", whose
  clause "A later 0.x release may add, rename or remove them" takes in
  §6.1's grammar, flags and exit codes. Decision 3 supersedes that clause
  insofar as it permits changing the documented exit-code semantics. The
  grammar and flags may still change in a later 0.x release, each change
  listed in its notes, as the row says; that permission does not override
  decision 3's exit-code and screen-meaning policy. The row is left as
  written and is read this way.
- *D61: proposed for explicit deferral, as a known limitation*, by
  decision 7a.
- *D37: proposed for explicit deferral, as a stated limit*, for its §11
  text, by decision 7b, together with that paragraph's "neither blocks the
  release" as it applies to the §11 text.
- In the acceptance table's optional row, the item "Embedded producer
  identification", by decision 2. Its other items are not affected.
- In the acceptance table's row "Supported-environment selection", the
  evidence condition "The owner's selection, within the tested evidence",
  by decision 3, insofar as it would confine the selection to tested
  environments: the selection includes WSL, which is not tested. The
  row's "verified by stage A" stands.

*Answered* (pending owner choices now made):

- The *Compatibility policy* table's row "Toolchains and platforms",
  "Pending owner selection", by decision 3.
- Under *Tested environments*, the paragraph beginning "The supported
  environment is the owner's selection", by decision 3. Its other content
  stands: the selected environments still need the clean-install
  verification of stage A; §15.1 still requires a POSIX host and excludes
  native Windows; WSL is still not tested; and O9 is still open. Selecting
  WSL does not establish that it has been tested and does not answer O9.
- *Identifying the producing release*'s "**Pending owner decision.**", by
  decision 2.
- Decision questions 2, 3, 4, 5, 7, 8 and 9 under *Owner decisions this
  proposal needs*. Question 4's "then A, B or C if it binds DepMag" does not
  arise, since the ruling is that it does not. Question 5 is answered C,
  with no defect filed. Question 1 is open as to the identifier; question 10
  is not answered; question 6, O8, was answered later, by ADR-0011 (row 12).
- The dated sections' "Whether the fix gates the release (decision 8)", by
  decision 8.

### Required amendments and implementation, in order

These are workstreams in the order the owner set, not promises of one
commit or one session each. Each follows the applicable semantic workflow
and its owner acceptance boundary; a Proposed ADR or specification text is
not accepted until the owner accepts it.

1. **Scaffolding amendment (decision 5).**
   - A short ADR.
   - *Text requiring amendment*, read at `4e0b476`:
     - §16 principle 9's first clause, "Heuristics may suggest an ownership
       class" (`spec/depmag_spec.md:3461` at `4e0b476`): the permission to
       suggest is removed. This is the load-bearing principle change.
       Deleting that clause and keeping the next word for word would leave
       "may decide one" with no antecedent, since "one" refers to "an
       ownership class". The owner's intended wording for the surviving
       clause, for the future amendment, is: "Only the target-owning module,
       a version resolution, or an explicit user assertion may decide an
       ownership class." It keeps the same three deciders and repairs the
       grammar.
     - §4.6's scaffolding bullet, "must be able to scaffold a starting
       configuration" (`spec/depmag_spec.md:860–862` at `4e0b476`):
       removed.
     - §4.5's scaffolding-output wording, that a heuristic may "propose" "a
       classification in configuration scaffolding output"
       (`spec/depmag_spec.md:822` at `4e0b476`): reworded under the owner's
       no-guess decision, so that a heuristic neither proposes nor assigns
       a classification. The owner directed that §4.5's reasoning be
       preserved. The brief relayed to this record does not quote that
       reasoning. §4.5's only stated reasoning is its second paragraph,
       "The difference between a suggestion a user accepted and an inference the tool made"
       (`spec/depmag_spec.md:824` at `4e0b476`), and whether that is the
       reasoning meant is for the owner to confirm.
     - §13.1 step 4a, "ownership classification (target-owning modules, assertions, scaffolding)"
       (`spec/depmag_spec.md:2973` at `4e0b476`), verified at source. Its
       item "scaffolding" names the step the removed bullet requires, and is
       removed with it.
   - *Text requiring consistency review*, not listed for amendment:
     - §4.5's own heading, "Heuristics suggest; they do not decide"
       (`spec/depmag_spec.md:820` at `4e0b476`), and its second paragraph's
       "a suggestion a user accepted". Both state or presume the permission
       principle 9 loses. The brief scopes §4.5's change to its
       scaffolding-output wording. Whether the heading and that paragraph
       changed with it was a dependency for the owner; ADR-0009, in the
       owner's `a82519f`, replaced §4.5 whole, heading included (row 11).
     - §4.6's versioned-module bullet, which admits the target case "by §16
       principle 9" so "that this sentence and principle 8 do not contradict
       it at two sites" (`spec/depmag_spec.md:850–856` at `4e0b476`). It
       relies on principle 9's decider list, which is preserved, so it stays
       consistent. Its "**no heuristic may do it**" agrees with the
       amendment.
     - Accepted ADR-0002's "decide no ownership, so principle 9 is intact"
       (`docs/decisions/ADR-0002-classification-contract.md:#`). It relies
       on principle 9's decider rule, which survives; a consistency check,
       not a site for amendment.
   - *Dependency, Accepted ADR-0003, since resolved:* it quotes the clause,
     "Heuristics may suggest an ownership class", that the amendment
     removed. Whether that quotation stands as historical rationale or a
     normative dependency requires amending ADR-0003 was the amendment's to
     settle; ADR-0009 kept it as history, with a note in ADR-0003, row 11.
     This record decides none of it and authorizes no edit of ADR-0003.
   - *Authority left unchanged:*
     - principle 8's prohibition, "provenance must not be promoted to
       authorship by a version resolution or a heuristic"
       (`spec/depmag_spec.md:3458–3459` at `4e0b476`);
     - principle 9's decider rule, "only the target-owning module, a version resolution, or an explicit user assertion may decide one"
       (`spec/depmag_spec.md:3461–3462` at `4e0b476`): its rule is
       preserved, the same three deciders, though not every word, since
       its "one" becomes "an ownership class" as above;
     - principle 9's `Main` sentence, "Go's `Main` flag never decides one",
       unchanged (`spec/depmag_spec.md:3462–3463` at `4e0b476`);
     - principle 11, "An unclassified `local` bucket is reported beside the counts it is excluded from."
       (`spec/depmag_spec.md:3467` at `4e0b476`);
     - §4.4, "`local` exists to be seen" (`spec/depmag_spec.md:802` at
       `4e0b476`).
   - The amendment distinguishes a heuristic assignment from applying the
     user's explicit configuration. A pattern such as `example.com/company/*`
     is a user rule, not §4.5's "shared path prefix" heuristic, and the
     amendment must not be readable as prohibiting it. Any wording that
     cannot be settled without changing how configuration is applied is
     reported to the owner, not resolved by inference.
   - Outside the specification, the scaffolding mentions are this record's
     own and [D25's survey](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d25--94-and-22-disagree-about-which-replaced-directories-are-shown-with-a-path), both historical. Found by
     `grep -rn -i scaffold` over the repository, excluding `.git` and the
     corpus basis, and a case-insensitive search of the specification for
     "heuristic" and "suggest", which also finds principle 8's line.
   - The implementation is inspected for existing heuristic-proposal
     behaviour. Read for this record at `4e0b476`, not a complete
     inspection: no command or flag scaffolds a configuration, and
     `surface`'s list of unclassified local modules gives each one's
     provenance (`[go.work]`, `[replace -> …]` or `[unclassified]`) and
     "Classify these in .depmag.json to include or exclude them."
     (`internal/report/surface.go:238` at `4e0b476`), with no suggested
     class.
2. **D55 specification clarification (decision 4).**
   - Clarify §2.2.2 by naming who applies the rule.
   - Check §8.4's restatement, "where a toolchain difference is a warning,
     never silently ignored but not a hard incompatibility"
     (`spec/depmag_spec.md:2219–2221` at `4e0b476`), for consistency.
   - A related site, for that check: §14.6's checker, which compares two
     completed documents "outside the analyzer", already issues the
     warning, "while a toolchain difference produces a warning"
     (`spec/depmag_spec.md:3389–3391` at `4e0b476`); it holds two results.
   - The release notes tell users to compare the recorded toolchain.
   - D55's entry, "and nothing reports one"
     ([D55](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d55--222-says-a-toolchain-difference-is-reported-as-a-warning-and-nothing-reports-one)), records that the warning "waits
     on a decision §15 has deferred". Its status is updated when the
     clarification is accepted, not here.
3. **D37's §11 text (decision 7b).** Read at source:
   "An invariant wrong for its case." ([D37](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L5930))
   and "Observations: two keys over one row." ([D37](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L5939)).
   The work:
   - the local-to-first-party row's invariant, "promoted modules leave
     external surface" (`spec/depmag_spec.md:2787` at `4e0b476`), where a
     `local` module was never on that surface; the owner reads it as the
     local-promotion quantification row's "the external surface is
     unchanged" (`spec/depmag_spec.md:2836` at `4e0b476`);
   - the two duplicate-key observations: the versioned-module assertion
     rows (`spec/depmag_spec.md:2763` at `4e0b476` and `:2789` at `4e0b476`), and the
     local-promotion rows (`spec/depmag_spec.md:2787` at `4e0b476` and `:2836` at
     `4e0b476`).

   Specification text only; the entry records each row as registered and
   asks for no behaviour change. The source agrees with this
   characterization. D36's mapped-not-exercised coverage limit, which the
   same acceptance row names, is not part of decision 7b.

   One mechanical dependency, confirmed at source and not done here. The
   §11 registry keys a row by "the verbatim text of its first cell"
   (`internal/docs/matrix_test.go:45` at `4e0b476`), and `registryProblems`
   compares the matrix's rows with the registry "in both directions"
   (`internal/docs/matrix_test.go:782–783` at `4e0b476`). So if the §11 text
   merges a duplicate-key pair, or otherwise changes a row's first cell,
   the registry entry changes in the same commit. That is test maintenance,
   not a behaviour change. Rewording only a row's invariant cell changes no
   key.
4. **Producer identification (decision 2).**
   - A short ADR.
   - The §8.4 amendment permitting the field. §8.4 currently closes with
     "Nothing else is emitted" (`spec/depmag_spec.md:2360` at `4e0b476`).
   - The implementation of the field.
   - A defined representation for an untagged build, accounting for the
     `(devel)` stamp. The source of that statement is this file's original
     proposal, under *Identifying the producing release*: "A build
     reporting `(devel)` carries build information; that is not missing
     information." It is conditional, and it was not measured there or by
     this record. It does not establish that a current untagged build
     reports `(devel)`. The producer workstream establishes the values each
     build route actually stamps.
   - Reconciliation of the JSON expectations the field affects and of the
     Accepted ADRs' preservation obligations that apply. Among them:
     ADR-0007's "C6. Defaults unchanged." (`docs/decisions/ADR-0007-who-packages.md:#`)
     and ADR-0008's "S12. Defaults unchanged." (`docs/decisions/ADR-0008-who-all-paths.md:#`),
     which state default screens and documents byte for byte, and condition
     D's baseline, which compares JSON byte for byte
     (`TestWhoDefaultOutputMatchesTheBaseline`, `cmd/depmag/whobaseline_test.go:33` at `4e0b476`).
     How each is reconciled is for the ADR, not this record.
   - Historical baseline captures and their provenance stay as historical
     evidence, `cmd/depmag/testdata/whobaseline` among them, as
     *Preservation expectations* says. Wholesale regeneration is not the
     preservation strategy.

   It precedes D61 so that the JSON expectations D61's work introduces can
   carry the producer field.
5. **D61: investigation, decision and implementation (decision 7a).** Read
   at source, "A layout a user can write is refused"
   ([D61](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d61--a-layout-a-user-can-write-is-refused-as-internal-invariant-violated-not-a-user-error)). The investigation answers:
   - whether one package path can legitimately belong to two modules;
   - whether a layout `go test` rejects should be analysed;
   - if it is refused, which diagnostic and error class are correct.

   The owner then decides, and the accepted answer is implemented.

O8's assessment and the owner's later ruling on it proceed independently of
this order.

After the required decisions and work, in this order:

1. release notes;
2. README installation and first-use documentation;
3. README status, written with the confirmed identifier;
4. the final release-preparation commit;
5. stage A on that exact SHA, on each selected platform, disclosing the
   verification gaps that remain; no prerequisite is waived silently;
6. final-tip `make check` and CI;
7. tag publication, separately authorized (stage B);
8. stage C.

A tracked change after stage A makes a new SHA, which needs the
corresponding verification again.

### Completed work

- *The D51/D62 investigation.* Delivered by the repair work, as *Outcome,
  2026-11-08* records: one cause, and a fix that changes only the
  diagnostic of failed targets.
- *The bounded correction, accepted.* The repair `704e630` (D51, D62,
  D65), its records `40592e8`, the D62 reporting correction `d651ffa`, and
  the records `b8ea33d`, `6631b43` and
  `4e0b4762fb831a7d3f4c439666dce4569b9a944f` are all ancestors of `main`,
  checked on 2026-11-09 with `git merge-base --is-ancestor <commit> main`
  for each of the six. The acceptance itself is owner-reported: the owner
  reports accepting `4e0b476` and pushing it, with CI green afterwards. The
  dated sections above,
  and the D51 and D62 entries, say "not accepted on `main`": that was
  the repair's state when they were written, and it has since changed.
  Kept open, separately, and
  not added to the gate by this record:
  - the residual §9.2 interpretation, "The open question, restated."
    ([D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2453));
  - the three pattern classifications, "Classifications kept open, failures now shown"
    ([D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2325));
  - the conflict-recovery proposal, "conflict recovery outside the `NoMatch` gate"
    ([D62](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2244)).

  Whether a later answer to any of them bears on the release is not
  decided here.

### Verification gaps

- *Linux.* CI is `ubuntu-latest` on Go 1.26.3, 1.26.8 and 1.27.1. Its green
  results are owner-reported. The acceptance table records the report at
  `1fda486`, which stands as written. The owner has since reported CI
  green after accepting and pushing `4e0b476`. Both are owner reports;
  this record inspected no Actions metadata. Current CI does not verify
  future release commits. The runner's architecture is not established.
- *macOS.* Local darwin/arm64 session measurements only, among them the
  whobaseline captures, D61's and D62's. No macOS CI, and no other macOS
  architecture.
- *WSL.* Not verified. O9 is open. This is a disclosed gap in a selected
  platform, not a narrower selection.
- *Toolchains.* None beyond the three CI versions, and no binary built by
  one toolchain invoking another.
- *Installation.* No clean-environment verification (stage A) is recorded
  on any platform.
- *Producer stamp.* "What an untagged build stamps is not measured" no
  longer holds on a macOS host. ADR-0010 measured "What each locally available build route stamps"
  (`docs/decisions/ADR-0010-producer-identification.md:459` at `863321f`), most routes on go1.27.1 only and some also on go1.26.3 and go1.26.8. Its unmeasured routes include Linux hosts and a tree inside a Mercurial, Subversion or Fossil work tree.

### Unresolved questions

- O8, both questions, "How far ADR-0001's absolute-path rule reaches, and what §9.4's diagnostics clause allows"
  ([O8](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o8--how-far-adr-0001s-absolute-path-rule-reaches-and-what-94s-diagnostics-clause-allows--resolved-21-46-84-94-11-and-16)). Answered since by ADR-0011,
  accepted in `e6cc524` (row 12); this record adopts no assessment of it.
- O9, WSL's Windows-drive mount.
- The residual §9.2 interpretation, the three pattern classifications and
  the conflict-recovery proposal, above.
- D61's three questions, above: the owner ruled on them on 2026-11-24 (row 8).
- The producer field's name, its `schema_version` treatment, its untagged
  value and its format coverage: answered by ADR-0010 (row 3).
- The scaffolding amendment's wording dependencies: the reasoning §4.5
  retains, whether §4.5's heading and second paragraph change with its
  scaffolding-output wording, and the line between a heuristic and the
  user's pattern. Each is answered by ADR-0009 (row 11).
- Whether ADR-0003's quotation of principle 9's removed clause stands as
  historical rationale or needs an ADR amendment, above: answered by ADR-0009, which keeps it as history, with a note in ADR-0003 (row 11).
- The 0.x policy text, and how the release notes treat the provenance the
  proposal asked users to keep, now that outputs name their producer.
- D36's mapped-not-exercised coverage limit, how the release notes state
  it.

### Authorizations not granted

None of the future authorizations under *Installation and first-use
verification* is granted: the release-identifier check; acquiring the
dependencies and environments for stages A and C, among them macOS and WSL
environments; pushing `main` for final-tip CI; publishing the tag (stage
B); retrieving the published source (stage C). Nor is acceptance of any
ADR or specification amendment listed above.

### The twenty acceptance rows

One disposition per row of *Proposed acceptance conditions*, in the table's
order. Each requirement is quoted as the table writes it; the table itself
is unchanged.

| # | Kind | Requirement, as written | Disposition |
|---|---|---|---|
| 1 | P | "Version `v0.1.0` and the 0.x policy" | Pending. The identifier stays provisional until the identifier check, which is not authorized; the 0.x policy text is not adopted by this record. *2026-12-21:* answered. The owner confirmed `v0.1.0` after the identifier check (row 2) and decided the 0.x policy, as decision 1's dated note words it. |
| 2 | V | "Release-identifier check" | Pending; not authorized. Precedes the identifier's confirmation and the final release-preparation commit. *2026-12-21:* done, relayed from the owner, its raw output not available: on 2026-12-19 GitHub showed no `v0.1.0` tag, and the Go module proxy and the checksum database both returned 404 for `github.com/lucaf/depmag@v0.1.0`. |
| 3 | P | "Producer provenance, not embedded" | Superseded by decision 2: producer identification is required for `v0.1.0`, informational and outside result identity. Workstream 4 is done, *inspected* at `863321f`. The ADR: ADR-0010, accepted in the owner's `e025f2f`. The §8.4 amendment: `e025f2f`, which adds `producer` to §8.4's envelope and §7.6's screen line, "Every result also reports its producer (§8.4), in both formats" (`spec/depmag_spec.md:1826` at `863321f`). The untagged representation: `e025f2f`'s mapping, the stamped version verbatim, "`(devel)` included" (`spec/depmag_spec.md:2235` at `863321f`), with what each local build route stamps measured in ADR-0010 on a macOS host only. The field: `ad60d94` (`internal/report/producer.go`, `cmd/depmag/producer.go`), its tests repaired in `72d0c95`, `faa89cb`, `677d683`, `7f07075` and `25235af`. The reconciliation: `e025f2f` amends ADR-0007's C6 and annotates ADR-0008's S10, S12, AC3 and AC7; `ad60d94` inserts the producer into condition D's expectations before comparing, and the whobaseline captures keep their bytes, only their README changing since `4e0b476`. Moved to row 13: the release notes will not state that outputs do not name their producer; they say what ADR-0010 asks of them, "**The release notes,** later: what `producer` reports, with the limit" (`docs/decisions/ADR-0010-producer-identification.md:2677` at `863321f`), a replaced build's missing version, `go run`'s `(devel)` and the `GOPROXY=off` pseudo-version among it; and the provenance the evidence column asks them to list, whose treatment *Unresolved questions* keeps open. Moved to row 16: stage A's recording of producer provenance. |
| 4 | P | "Terminal output carries no public guarantee" | Superseded by decision 3's narrower policy: §6.1's exit-code semantics preserved, each screen's documented meaning stable, exact bytes not publicly promised, internal regression checks in force. |
| 5 | P | "Supported-environment selection" | Answered by decision 3: macOS, Linux and Windows WSL; native Windows not selected. Its condition "within the tested evidence" is superseded. Verified only as under *Verification gaps*; WSL unverified, O9 open. Stage A verifies each selected platform. *2026-12-22:* for `v0.1.0` it verified Linux and macOS; it was not run on WSL (row 16). |
| 6 | I | "D51 and D62: a shared cause or not" | Completed: investigation delivered, one cause. |
| 7 | F or D | "D51 and D62 correction" | Completed: the bounded D51/D62/D65 correction is accepted on `main` and is this release's correction work (decision 8). The residual §9.2 interpretation, the three pattern classifications and the conflict-recovery proposal stay open, outside this row. |
| 8 | D | "D61" | Superseded as a deferral by decision 7a: investigate, decide, implement (workstream 5). All three are done, *inspected* at `863321f`. Investigated: D61's reproductions in [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d61--a-layout-a-user-can-write-is-refused-as-internal-invariant-violated-not-a-user-error), `9722dd5` to `d04c0c0`, each changing only that file. Decided: the owner's ruling of 2026-11-24, relayed and recorded under D61 by `e976653`: keep the refusal, implementation-only, with a message that calls the layout neither a user error nor an internal invariant. Implemented: `e976653` replaces the guard's "internal invariant violated (not a user error)" with a message saying that this "is a layout DepMag's reporting cannot represent" (`internal/collect/reported.go:200` at `863321f`), in `reportingView`, and adds `cmd/depmag/sharedpath_test.go`'s four refusal tests and one control; `783a4c5` repairs how a test writes `xtmainq`'s vendored package, and `7129a06` corrects the comment that explains it. Those tests were run on go1.27.1, darwin/arm64, only, as D61 records. No part of this row remains. The ruling accepts that layouts the Go command builds and tests stay refused under `include` and `only`, among them `xtbuild`, `xtws`, `xtmainq` and `xtmainws`, and leaves re-keying for a later ADR; whether row 13's known limitations list those layouts is not decided here. D61 is under *Fixed* in [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d61--a-layout-a-user-can-write-is-refused-as-internal-invariant-violated-not-a-user-error), moved there on the owner's decision of 2026-11-30. |
| 9 | D | "D37's §11 text, and mapped-not-exercised coverage" | §11 text: superseded as a deferral; required by decision 7b (workstream 3); done, *inspected* at `863321f`. The owner's `0393107` replaced the local-to-first-party row's invariant, whose last cell reads "the external surface is unchanged; assertion recorded" (`spec/depmag_spec.md:2807` at `863321f`), and recorded under D37 the owner's ruling that both keys of each duplicate-key pair stay. No first cell or registry key changed; only that row's reading in `internal/docs/matrix_test.go` was rewritten. D37 is under *Fixed* in [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d37--seven-11-rows-were-filed-as-overtaken-contradicted-wrong-or-duplicated-as-written), moved there on the owner's decision of 2026-11-30. Mapped-not-exercised coverage: not addressed by decision 7b; a recorded limit, unchanged. How the release notes state it is row 13's, as *Unresolved questions* lists. |
| 10 | P | "D55" | Answered by decision 4: binds whoever holds two results. Required before the tag: the §2.2.2 clarification and the §8.4 check (workstream 2). *Inspected* at `863321f`. Done: the §2.2.2 clarification, the owner's `84af988`, "the warning is applied by whoever holds two results" (`spec/depmag_spec.md:218` at `863321f`), with D55's resolution note; D55 is under *Fixed* in [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d55--222-says-a-toolchain-difference-is-reported-as-a-warning-and-nothing-reports-one), moved there on the owner's decision of 2026-11-30. Done: the §8.4 check. `84af988` leaves §8.4's restatement as it was. That restatement names §2.2.2 as a section that rules comparability, "the sections that rule it are" (`spec/depmag_spec.md:2221` at `863321f`), and restates the warning, "difference is a warning, never silently ignored but not a hard" (`spec/depmag_spec.md:2223` at `863321f`). The owner ruled on 2026-11-30 that the check is done, on the advisor's reading at `28f28c1` that §2.2.2, "The analyzer records the toolchain in each result and compares no two results" (`spec/depmag_spec.md:218` at `28f28c1`), and §8.4, "difference is a warning, never silently ignored but not a hard" (`spec/depmag_spec.md:2223` at `28f28c1`), agree; the reading covers lines 215–218 and 2221–2224 at that commit. Moved to row 13: the release-notes instruction to compare the recorded toolchain. |
| 11 | P | "§4.6 scaffolding" | Answered by decision 5: amend (C), no defect filed, no implementation. Required before the tag: workstream 1, now done, *inspected* at `863321f`. ADR-0009 was accepted in the owner's `a82519f`, which also removed §4.6's scaffolding bullet, replaced §4.5 whole, heading included, removed "scaffolding" from §13.1 step 4a, restated principle 9 as "Only the target-owning module, a version resolution, or an explicit user assertion may decide an ownership class." (`spec/depmag_spec.md:3481–3482` at `863321f`), and added ADR-0003's historical note. `spec/depmag_spec.md` contains no "scaffold". The implementation needs no change, by ADR-0009's audit, which read the code at `7b933f7`: "No production change follows, and none is proposed." (`docs/decisions/ADR-0009-no-heuristic-suggestion.md:411` at `863321f`). No part of this row remains. |
| 12 | P | "ADR-0001's absolute-path rule (O8)" | Answered by ADR-0011, accepted in the owner's `e6cc524`: results show a folder of this machine only relatively, and a target typed as a folder outside the analysis root is recorded by a label with its relative path beside it. ADR-0012, accepted in the owner's `1ba25f7`, labels a `...` pattern into an outside workspace member's vendor directory in vendor mode, and refuses one where a vendor directory it lies in holds another member's root. Done, *inspected* at `863321f` (A). The code: `2e92658` and `65db023` for ADR-0011, `d11baf9` and `d710554` for ADR-0012. The fixture test: `TestOutsideTargetsAndTypedPathsFixture` (`cmd/depmag/outsidetarget_test.go:41` at `863321f`), runs 1 to 24 and ADR-0012's cases `vendor01` to `vendor56`. Some subtests skip on a stated host condition: run07, run09, vendor23 and run 13's end-to-end half, which D1 records as skipped "as in every governed session". The registration: `2e92658` registers the three §11 rows ADR-0011's acceptance put on the gap list, and `1ba25f7` registers ADR-0012's two new rows, leaving the gap list empty and `gapBudget = 0` (`internal/docs/matrix_test.go:630` at `863321f`). D1 is under *Fixed* in [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d1--absolute-path-reaches-the-canonical-target-field). No part of this row remains. |
| 13 | F | "Release notes: changes, known limitations, unmet requirements under B, the compatibility policy, and the provenance to keep" | Still required, after the workstreams. Changed in content: no statement that outputs do not name their producer; the decision 3 policy; the instruction to compare the recorded toolchain. No B exclusion is selected by this brief. *2026-12-21:* written, `docs/RELEASE-NOTES-v0.1.0.md`, on the owner's decisions of 2026-12-19 to 2026-12-21: what DepMag does; known limitations, led by those that can change results, undermine comparisons or stop a valid Go workflow, with [DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md) for the rest; the 0.x policy of decision 1's dated note; what `producer` reports and its limit, as ADR-0010 asks; the provenance to keep, as *Unresolved questions* now records; the instruction to compare the recorded toolchain; D36's limit; and that no requirement is excluded under B, by the owner. Not yet reviewed in a tagged tree. |
| 14 | F | "README install and first-use section" | Still required. *2026-12-21, before publication:* written in `README.md`, route C by the owner's decision: clone and build at the tag, Go 1.26.3 or later from `go.mod`'s `go` directive, and `go install` shown as optional and marked unverified until stage C runs it; a first-use example run with the built binary outside the checkout, offline, from an empty module cache. Stage A has not run it. *2026-12-21, after publication:* stage A ran the first-use example on Linux and macOS, and stage C on Linux from the published tag, each with both runs exit 0, offline as well, relayed; `RELEASE-VERIFICATION-v0.1.0.md`. `go install` was checked to install and launch only. *2026-12-22:* a newly installed binary has since run the first-use example, online and offline, relayed; see *Note of 2026-12-22*. |
| 15 | P | "README status wording" | Answered by decision 9: the drafted wording is the template; the README task writes the confirmed identifier. README unchanged here. *2026-12-21:* written in `README.md` with the confirmed identifier `v0.1.0`. *2026-12-22:* so the label the table above quotes as the current state, "Status: early implementation.", has been replaced. |
| 16 | V | "Prepublication verification (stage A)" | Still required, on the exact final release-preparation SHA, for each selected platform, disclosing remaining gaps. Not authorized. *2026-12-21:* done on `996b44b`, relayed, for Linux and macOS; `RELEASE-VERIFICATION-v0.1.0.md` holds the evidence and its gaps. WSL was not verified: the owner decided on 2026-12-21 to publish `v0.1.0` without it, no WSL environment being available, and may run it later. *2026-12-22:* that none was available is a circumstance, not part of the decision. |
| 17 | V | "Final-tip verification" | Still required. Current CI does not verify future release commits. *2026-12-21:* done at `996b44b`. `make check`: the acceptance gate ran it unpiped, as `make -C "$VERIFY_WT" check` (`ai-governance/scripts/accept.sh:251–252` at `996b44b`), in a fresh detached worktree of `996b44b` with full history, a worktree of this repository and not a separate clone, and accepted the candidate rel3 at that SHA, which it does only if `make check` passes. CI: green at `996b44b` on Go 1.26.3, 1.26.8 and 1.27.1, reported by the owner, relayed. No raw output kept. *2026-12-22:* that the gate ran and accepted `996b44b` is relayed too; only what the script does was read here. "Current CI does not verify future release commits" was true when written and held until CI ran at `996b44b`. |
| 18 | P | "Tag and publication (stage B)" | Pending; a separate owner authorization, not granted. *2026-12-21:* done. The tag `v0.1.0` was published with the owner's authorization; stage C checked out the published tag at `996b44b`, relayed; `RELEASE-VERIFICATION-v0.1.0.md`. |
| 19 | V | "Postpublication verification (stage C)" | Pending; after publication; not authorized. *2026-12-21:* done, relayed, on Linux, from the published tag; `RELEASE-VERIFICATION-v0.1.0.md`, with the `go install` check's limit. *2026-12-22:* a follow-up check went further; see *Note of 2026-12-22*. |
| 20 | O | "Embedded producer identification or a version command; a verified `go install` path; prebuilt binaries; release automation; macOS CI; the default-selected-path marker" | Split. Embedded producer identification: superseded, now required (row 3, workstream 4). The rest stay optional and are not release gates: a version command, a verified `go install` path, prebuilt binaries, release automation, macOS CI and the default-selected-path marker. A version command is not required by decision 2. *2026-12-22:* that the rest stay optional is the reading of the candidate that wrote this row, not an owner decision. For `v0.2.0` the owner's brief of 2026-12-22 keeps `go install` optional. |

Rows 3 and 8 to 12, and the sentences elsewhere in this record that stated
their status, were updated on 2026-11-30 after a check against `main` at
`863321f0bc53b60007dea47b7834af66c1b1c806`, the commit their dispositions
call *inspected*. Each part a disposition calls done was checked in the
files the named commit changed, and each named commit is an ancestor of
`863321f` (`git merge-base --is-ancestor`). Two parts name no settling
commit: row 10's §8.4 check, not found done, and row 12's D1 placement,
read in
[DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d1--absolute-path-reaches-the-canonical-target-field). The other rows were not checked again. The owner
has since ruled row 10's §8.4 check done, as row 10 records, and the same
day's decision moved D37, D55 and D61 to *Fixed*.

## Notes of 2026-12-21

Added on the owner's decisions of 2026-12-19 to 2026-12-21. The text they
annotate is kept as written. Rows 1, 2 and 13 to 15 carry their notes in
the table; the others are here, so that no line above them moves.

- **Decision 1.** Answered. The owner confirmed the identifier `v0.1.0`
  after the release-identifier check (row 2), and decided the 0.x policy:
  exit codes and the documented meaning of each screen stay stable; terminal
  formatting may change; CLI flags, JSON output and the configuration format
  may change between 0.x releases. That wording, not the one quoted under
  *Compatibility policy*, is the one `docs/RELEASE-NOTES-v0.1.0.md` carries.
- **Unresolved questions, the 0.x policy text and the provenance users
  keep.** Answered by the owner: the policy as in the note on decision 1;
  and the release notes ask users to keep the full report, with its producer
  and recorded Go toolchain, and, when they need to identify the exact
  executable, the binary's SHA-256 beside it, because ADR-0010 measured two
  binaries with identical build metadata and different SHA-256 checksums.
  The source commit, a clean tree and `go version -m` are for release
  verification, not for users.
- **Unresolved questions, D36's coverage limit.** Answered by the owner:
  stated plainly, that the fixture registry checks that each §11 row maps to
  an existing test or a documented gap, and that a passing check does not
  show that each test exercises its row.
- **The `internal/ownership/config.go` citation** under *Compatibility
  policy* was read at `1fda486` and is now pinned there; at `dfd94df` the
  line it names is 454.

## Notes after publication, 2026-12-21

Added on the owner's decisions of 2026-12-21, after `v0.1.0` was
published. The text they annotate is kept as written; rows 14 and 16 to 19
carry their notes in the table. The evidence is in
`RELEASE-VERIFICATION-v0.1.0.md`, relayed. *Corrected 2026-12-22:* except row
17's, the gate run and CI, which that record does not hold; row 17 says what
is known of it.

- **Authorizations not granted.** Each future authorization under
  *Installation and first-use verification* was since granted by the owner
  and used: the release-identifier check (row 2); acquiring the
  environments for stages A and C; pushing `main` for final-tip CI (row
  17); publishing the tag (row 18); and retrieving the published source
  (row 19). Acquiring a WSL environment was not used: none was available.
- **Verification gaps, *Installation*.** "No clean-environment
  verification (stage A) is recorded on any platform" no longer holds:
  stage A is recorded for Linux, on linux/arm64 in a container, and for
  macOS, on darwin/arm64. *WSL* stays as written: not verified, by the
  owner's decision of 2026-12-21, and O9 open. *Corrected 2026-12-22:* it was
  not verified because no WSL environment was available; the owner's decision
  was to publish without it.
- **`go install`.** Checked on 2026-12-21 to install and launch on
  linux/arm64 only. That is not the separate verification plan *Proposal:
  distribution method* asks before the route is advertised as supported,
  and row 20's "a verified `go install` path" stays optional. *Corrected
  2026-12-22:* that it stays optional was the recording candidate's reading,
  not an owner decision; row 20 has the owner's later one.

## Note of 2026-12-22

The text it annotates is kept as written; rows 14 and 19 point here.

- **`go install`.** On 2026-12-22, on linux/arm64, a binary installed with
  `go install github.com/lucaf/depmag/cmd/depmag@v0.1.0` ran the README's
  first-use example and analysed fzf, both online and offline, relayed; the
  evidence is in `RELEASE-VERIFICATION-v0.1.0.md`. This record names no
  approved verification plan for the route, which *Proposal: distribution
  method* asks for before it is advertised as supported, so the README still
  calls it optional. Row 20 is unchanged. *Later the same day:* row 20 has
  since been given a note, for `v0.2.0`.

## Notes of 2026-12-22, for the release v0.2.0

The text they annotate is kept as written. Rows 5, 14 to 17 and 20 carry
their notes in the table. Four edits were made in place: row 14's two notes
of 2026-12-21 now say which came before publication and which after, row 17's
citation of `accept.sh` quotes the line it cites, row 14's note of 2026-12-22
says which binary ran the example, and two citations of code
are pinned at `1fda486`.

- **Lines that no longer hold.** Each was true when written:
  - under *Installation and first-use verification*, "no clean-environment
    verification is recorded", and under *Verification gaps*, "No
    clean-environment verification (stage A) is recorded on any platform":
    stage A has since been recorded for Linux and macOS;
  - under *Verification gaps*, "Current CI does not verify future release
    commits": CI has since run on `v0.1.0`'s commit (row 17).
- **The identifier `v0.2.0`.** The owner decided that the next release is
  `v0.2.0`. *Relayed*, from the owner's brief: on 2026-12-22 the owner checked
  the tags the canonical repository advertises, only `v0.1.0`, and the public
  Go proxy's version list for `github.com/lucaf/depmag`, only `v0.1.0`; found
  no `v0.2.0` entry; and confirmed `v0.2.0` on that evidence. The checksum
  database, which *Proposal: the release-identifier check* also names, was
  not queried.
- **`go install` for `v0.2.0`** stays optional, by the same brief. What was
  observed of the route is for `v0.1.0` only.

## Notes of 2026-12-23

Added on the owner's decision of 2026-12-23, after `v0.2.0` was published.
The text they annotate is kept as written, the table's rows included.
`RELEASE-VERIFICATION-v0.2.0.md` holds what was verified for `v0.2.0`, the
source of each fact, and what was not verified. Every result for `v0.2.0`
named below is taken from it. The one result for `v0.1.0` named below, stage
A on darwin/arm64, is taken from row 16 and from
`RELEASE-VERIFICATION-v0.1.0.md`, which row 16 names.

- **Lines that no longer describe the evidence.** Each held when written:
  - under *Notes of 2026-12-22, for the release v0.2.0*, "What was observed
    of the route is for `v0.1.0` only"
    (`docs/implementation/FIRST-RELEASE-SCOPE.md:1189-1190` at `3f0065e`):
    `go install` was since checked at `v0.2.0`, on linux/arm64 and on
    linux/amd64 under emulation;
  - under *Tested environments*, "Not covered: other Linux architectures, a
    binary built by one toolchain invoking another, intervening or later Go
    versions, and other hosts", and under *Verification gaps*, "no binary
    built by one toolchain invoking another": `v0.2.0` was built and run on
    linux/arm64, on linux/amd64 under emulation and on darwin/arm64; and on
    linux/arm64 a binary built with go1.27.1 analysed with go1.26.3. No
    other pair of versions was run, and not the reverse direction.
    Intervening and later Go versions, and every other host, are still not
    covered;
  - under *Verification gaps*, "Local darwin/arm64 session measurements
    only": stage A ran on darwin/arm64 for `v0.1.0` (row 16), and stages A
    and C ran there for `v0.2.0`. There is still no macOS CI and no other
    macOS architecture.
- **Rows 14, 16, 17 and 19** give results for `v0.1.0` only. For `v0.2.0`,
  `RELEASE-VERIFICATION-v0.2.0.md` has the first-use example (row 14), stage
  A (row 16), what is known of the final-tip checks (row 17), and stage C
  (row 19). For row 17: the owner reported CI green before the tag
  (relayed). That this CI run was on `3f0065e`, and that `make check`
  therefore passed on it, is inferred from that report, the reflog of `main`
  and the workflow. `make check` also passed on `3f0065e` in a local run
  made after the tag, at the second attempt. The available evidence contains
  no acceptance-gate run for `3f0065e`.
- **`go install`** stays optional. *Proposal: distribution method* asks for
  an approved verification plan before the route is advertised as supported.
  No such plan exists (relayed), and the checks of the route named above are
  not one.
- **WSL** is still not verified, and O9 is open.

## Notes of 2026-12-26, for the release v0.3.0

Added by the candidate that prepares `v0.3.0`, on the owner's brief of
2026-12-26. The text they annotate is kept as written, the table's rows
included. The decisions below are *relayed* from that brief. When these notes
were written no stage had run for `v0.3.0`: they record what was decided, not
what was verified.

- **The identifier is `v0.3.0`.** The owner reports that it is unused. The
  brief does not say how that was checked, and this candidate did not check it.
- **The platforms.** Stages A and C will run on linux/arm64, in a container,
  and on darwin/arm64.
- **WSL is not verified for `v0.3.0`**, and O9 stays open.
- **The distribution stays as proposed:** a source release built from a
  checkout of the tag, with no prebuilt binaries (*Proposal: distribution
  method*). For `v0.3.0` that is the route the README and the release notes
  give. What was checked of `go install` is for `v0.2.0`
  (`RELEASE-VERIFICATION-v0.2.0.md`), and they say so.
- **The README is restructured in this candidate**, for a first-time reader.
  Its longer examples are now in `docs/EXAMPLES.md`, the pilot and the corpus in
  `docs/VALIDATION.md`, and the rest of what left it in `docs/USER-MANUAL.md`,
  `docs/ARCHITECTURE.md`, `docs/RELEASE-NOTES-v0.3.0.md` and
  `docs/decisions/README.md`. A line of this record that quotes the README
  describes the README of its date.
- **The order.** This candidate covers steps 1 to 4 of the order this record
  gives after the required decisions and work: the release notes, the README's
  installation and first-use documentation, its status, and the
  release-preparation commit. Stage A, the final-tip checks, the tag and stage C
  follow it, each as that order says.
