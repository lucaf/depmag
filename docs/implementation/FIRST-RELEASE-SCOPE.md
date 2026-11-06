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
stability below declines to promise. The number is the owner's to choose. No
local tag was found and remote tags were not checked, so this record does
not establish that the name is unused.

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
| Toolchains and platforms | See *Supported environment*. Support is claimed only where it has been tested. |
| Producing-release identification | Pending owner decision; see *Identifying the producing release*. |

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
- **O8, path policy.** O8 asks how far ADR-0001's absolute-path rule
  reaches and what §9.4's diagnostics clause allows. It bears on any claim
  that output carries no machine-local path, and the release makes no such
  general claim. The known limitations would name the cases O8 records: the
  open D26 leak half and D27, D34 and D49; D1's stated limit; and the
  absolute paths passed through by the owner's ruling of 2026-10-07 (D31's
  `-modfile` and `-overlay` paths and echoes, and the refusals naming an
  entry in D45 and D46).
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
screen; other output is not covered by this baseline.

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

Five things should be kept apart: the DepMag release or build, the Go
toolchain version, `schema_version`, the graph-affecting effective context,
and whether two results are comparable.

- Different DepMag releases may produce different graphs or results for
  otherwise identical supplied inputs and an identical `effective_context`.
  §2.2's list of graph-affecting inputs does not name the producer.
  *Relayed, not checked here:* the semantic review of `df30720` gives
  ADR-0006's change, which added `-pgo=off` to every package load, as such a
  case.
- `schema_version` does not establish that results from two releases are
  comparable; §8.4 says it never establishes comparability.
- Identifying the producer would not by itself establish comparability.
  Open defects already weaken comparability within one release: D43 (a
  graph-changing `GOFLAGS` entry is dropped without record) and D44 (an
  overlay digest does not determine the program).

Whether the producer belongs to a result's identity, or to comparability, is
not settled here, under either option.

**Option 1: outputs identify their producer.** Authority changes the owner
would make before an implementation could claim conformance:

- §8.4, to admit a producer field past "Nothing else is emitted", with its
  value for a tagged and an untagged build, and where it sits. Placing it in
  `effective_context` is not assumed.
- The identity and comparability question above.
- A `schema_version` decision. The in-repository readers refuse any version
  but 1 (ADR-0005), and an always-present field is not one of ADR-0008 S10's
  conditional additions.
- §7.6, if the screen is to print the producer.
- The byte-preservation obligations, if the field or line appears in output
  they protect. Neither names a command, and both are decided in records
  about `who`:
  - ADR-0007's C6, as amended at ADR-0008's adoption: "Without `--packages`
    and without `--all-paths`, every screen and document is byte-identical
    to `3c0f22a`'s."
  - ADR-0008's S12: "Without `--all-paths`, every screen and document is
    unchanged, byte for byte."

  A producer field in default output breaches both as written, so both
  would need the owner's amendment. ADR-0008's AC7 also requires
  `TestWhoDefaultOutputMatchesTheBaseline` to pass "with its expected files
  untouched", which is an acceptance condition of that ADR's
  implementation.

Test changes, separate from those authority changes:

- Condition D leaves the comparison mechanism to the implementation ("The
  implementation chooses and documents an executable comparison"). Adjusting
  that mechanism, for example comparing with exactly the new field removed,
  is a test change. It neither amends nor satisfies C6 or S12.
- The historical captures under `cmd/depmag/testdata/whobaseline` and their
  provenance stay as they are; they cannot contain the new field.
- The document and screen tests, and possibly the README's marked blocks,
  change only where the field or line is intended.

None of these changes is made by this record.

**Option 2: outputs stay non-self-identifying.** The policy states that
documents and screens do not name the DepMag release that produced them, and
that a user who retains or compares outputs keeps the producer's provenance
separately. The release notes would ask for:

- the exact source commit built, and whether the source tree was clean;
- the Go toolchain that built the binary (`go version`);
- the binary's SHA-256;
- as supplementary build information, the output of `go version -m` on the
  binary.

`go version -m` reports what the build stamped. It is not assumed to give a
release version. A build from an archive with no `.git` carries build
information whose main-module version is `(devel)`, which is not the same
as missing build information. Both reviews of `df30720` measured `(devel)`
for such a build, a pseudo-version for an untagged clean clone, and the tag
for a clone at a tag (relayed). No CLI, specification or expectation change
is needed.

**Recommendation: Option 2 for the proposed first release.** Its cost is
that a retained document cannot be traced to its producer from its own
contents; users must keep that provenance themselves. Option 1 can follow in
a later 0.x release through the route above. **Pending owner decision.**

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
that line, then D60's conflict, at `d2c7584`. Whether D51 and D62 share one
cause is what the investigation would establish. On
each input below, and on the three CI toolchains, it would record:

- the failure condition and the Go command's own stderr and exit status;
- DepMag's diagnostic and exit status (D51 does not record its exit status);
- whether the target pattern matched packages, as distinct from whether the
  package load failed;
- which error wins when several apply, D62's third row among them, where a
  conflict follows the zero-match line;
- whether a correction changes only the diagnostic, or also what is
  collected or which inputs succeed. For example, `"is not in std"` may also
  be what classifies a genuine non-matching std-like pattern.

The inputs are D51's tree, D62's `dotbroken` rows, and D62's unmeasured
`exclude` and `only` modes. The fix, and any authority question it raises,
would be proposed after the investigation, not before.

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

**D55: an owner decision on what §2.2.2 requires.** *Inspected.* §2.2.2:
"A difference is reported as a **warning** rather than a hard
incompatibility" (`spec/depmag_spec.md:215–216`), "but it is never silently
ignored". §8.4 restates it: "a toolchain difference is a warning, never
silently ignored" (`spec/depmag_spec.md:2219–2220`). DepMag produces one
result and compares it with nothing, so it issues no such warning (D55);
each result records `effective_context.toolchain`. The owner's `3a00f9a`
reworded §11's two comparability rows because they "described behaviour the
specification has decided not to build yet", comparing two results needing
§15's deferred "snapshots and snapshot diffing", and said §2.2.2's rule
"stays where it is, to be applied by whoever holds two results". D55 says
the warning "waits on a decision §15 has deferred".

*Interpretation.* The passive sentence does not say who reports the
warning. The owner's choices:

1. **The requirement binds DepMag.** Supported by the sentence read as a
   duty of the tool, and by `buildctx.Context`'s comment, "a difference is
   reported rather than treated as incompatible". Consequence: a comparison
   facility must be implemented before the release, which needs §15's
   deferral lifted and a command §6.1 does not name.
2. **The owner clarifies that it binds whoever compares two results.**
   Supported by `3a00f9a`'s "to be applied by whoever holds two results".
   Consequence: a specification clarification of §2.2.2 (and §8.4's
   restatement), and release notes telling users to compare
   `effective_context.toolchain` themselves.
3. **The owner explicitly defers or amends it** through the specification
   route, alongside §15's snapshots. Supported by `3a00f9a`'s "decided not
   to build yet" and D55's "waits on". Consequence: a specification change,
   and the release notes listing the warning as not provided.

This record chooses none of them and does not count the obligation as met.

**Configuration scaffolding.** *Inspected.* Among §4.6's rules: "`depmag`
must be able to scaffold a starting configuration listing every `local`
module with a suggested class and the evidence behind the suggestion"
(`spec/depmag_spec.md:860–862`). §4.5 lets a heuristic "propose" a
classification "in configuration scaffolding output", and §13.1 step 4a
lists scaffolding. The CLI dispatches only `surface`, `impact` and `who`,
the commands §6.1 names. The nearest existing output is `surface`'s list of
unclassified local modules with each one's basis, followed by "Classify these
in .depmag.json to include or exclude them." (`localBucket`,
`internal/report/surface.go`). It gives no suggested class and writes no
configuration. A search of `docs/` and `internal/` and `cmd/` for "scaffold"
and "starting configuration" found no defect entry, pending decision or
other disposition; the one record hit, in `DEFECTS.md`'s survey of
"the repository" wording, concerns §4.5's sentence, not its implementation.

*Interpretation.* This is a current unimplemented requirement with no
recorded disposition. Whether `surface`'s list partly meets it is for the
owner. The release choices:

1. **Implement before release.** A new command or flag needs §6.1 amended
   (and an ADR, since it is a CLI decision), then implementation and tests.
2. **Explicitly defer.** The owner files the defect and records the
   deferral; the release notes list it as not provided. The "must" stays in
   §4.6 until amended.
3. **Amend it away**, through the specification route (§4.6, §4.5, §13.1).

This record files nothing and waives nothing.

Fixing the defects above would not show that every answer DepMag gives is
correct, or that every failure exits 2. The release notes list open defects
as known limitations. They do not certify their absence.

## Supported environment

*Inspected: observed test coverage.*

- Linux CI, `.github/workflows/check.yml`, runs `make check` on Go 1.26.3,
  1.26.8 and 1.27.1, the same toolchain building and invoked. The runner's
  architecture is not recorded in the workflow.
- §9 states that the `go` directive, 1.26.3, "is a floor on the toolchain
  that builds DepMag, not on the toolchain DepMag invokes". That is a
  requirement for building, not tested coverage of later versions. A minimum
  invoked toolchain is not established.
- The session measurements this record cites, among them condition D's
  captures and D61's and D62's, were taken on darwin/arm64, not by CI.
- Build-context settings, such as `--goos=linux` on another host, change the
  analysed graph, not the host; they are not evidence that DepMag runs on
  that platform.

*Proposal: support policy.* The release claims Linux with Go 1.26.3, 1.26.8
and 1.27.1, and no other version or platform. It states that darwin/arm64
was used in development, not tested by CI. §15.1 requires a POSIX host and
excludes native Windows; WSL is not tested, and O9 is open.

*Still required:* the clean-install verification below, on the claimed
versions.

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

**A. Before publication.** On a fresh Linux environment, once per claimed Go
version: an empty `GOPATH`, module cache and build cache, a new `HOME`, git
and the Go toolchain installed, `GOTOOLCHAIN=local` throughout, and a fresh
checkout of the exact proposed release commit. This validates the
checkout-and-build route. It is not a module-zip or `go install` rehearsal.

| Step | Evidence |
|---|---|
| Environment | OS release, architecture, `go version`, `git --version`, and `go env GOOS GOARCH GOPROXY GOFLAGS GOTOOLCHAIN`. |
| Acquisition | How the commit reached the environment, and `git rev-parse HEAD` equal to the proposed commit. |
| Build | The documented build command and its exit status; the module cache stays empty, since DepMag requires no module (expected, to be observed). |
| Producer provenance (Option 2) | The commit, `git status --porcelain` output (empty for a clean tree), `go version`, the binary's SHA-256, and `go version -m` output. |
| Invocation outside the checkout | From a directory outside any module: `depmag` with no arguments prints usage and exits 2. `depmag surface -h` is expected to exit 2 with the flags on stderr: by reading, `fs.Parse` returns an error for `-h` and `run` returns 2 (both reviews of `df30720` measured 2, relayed). |
| First use | The self-contained first-use example the release README will document, run from outside the source tree, its exit status, and its output compared with the README's quotation. |
| Offline | The first-use example rerun with the network disabled: exit 0 and the same output. A target whose dependencies are missing from the cache exits 2 with §9.2's diagnostic naming what is missing. |

**B. Owner publication decision.** After A and the other prepublication
requirements pass, the owner explicitly authorizes pushing the tag. A public
tag is not a reversible test fixture: once pushed, others may fetch it, and
the Go module proxy and checksum database may record it.

**C. After publication.** Retrieve the published tag and follow the
documented source installation instructions, recording the same evidence as
in A. If it fails, the failure is recorded and the release notes say so; the
published tag and its contents are not moved or replaced. A correction ships
as a new release, such as `v0.1.1`.

**Authorization needed**, none of it performed here:

- installing the Go toolchains, git and any container or VM image for the
  clean environment;
- transferring the proposed commit into that environment, and any push
  this requires;
- pushing the tag (stage B);
- fetching the published tag from GitHub (stage C);
- any `go install …@v0.1.0` verification, which would contact
  `proxy.golang.org` and `sum.golang.org`, only under a separately approved
  plan.

## Preservation expectations

*Proposal.* A future change to diagnostics, behaviour or producer
identification names the existing expectations it actually affects. It then:

- keeps the historical baseline captures and their provenance as they are,
  `cmd/depmag/testdata/whobaseline` among them;
- changes only the expectations for behaviour it intends to change, and says
  why each changed;
- keeps the checks that catch unintended output changes;
- obtains the owner's authority change before it breaches a normative
  preservation obligation, such as ADR-0007's C6 or ADR-0008's S12.
  Changing the comparison mechanism alone neither amends nor satisfies one.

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
| P | Version `v0.1.0` and the 0.x policy | The owner's acceptance of this record | Proposed | Owner decision |
| P | Producing-release identification | Option 1: the owner's §8.4, identity, `schema_version`, C6 and S12 decisions before implementation, then the implementation and tests. Option 2: release notes stating that outputs are not self-identifying and listing the provenance to keep, and stage A recording it | No producer in any output; no version command | Owner chooses the option |
| P | Terminal output carries no public guarantee | Policy text in the release notes | Proposed; internal checks unchanged | Owner decision |
| P | Supported-environment statement | Text naming Linux with Go 1.26.3, 1.26.8 and 1.27.1 only | Linux CI on those three versions | Owner decision |
| I | D51 and D62: a shared cause or not | The per-input record in *Proposed release work* | Mechanism read, not measured; D51 has no recorded exit status | A bounded investigation task |
| F or D | D51 and D62 correction | A fix with its regression tests, or the owner's deferral listed in the notes | Open | Owner, after the investigation |
| D | D61 | A known-limitations entry | Open, deferred 2026-10-29 | Owner confirms the deferral for the release |
| D | D37's §11 text, and mapped-not-exercised coverage | A stated limit; optionally the owner's §11 commit | One row and two observations open | Owner decision |
| P | D55 | One of the three choices, with its consequence: implementation, a clarification, or a deferral or amendment | No warning is issued; the reading is open | Owner decision |
| P | §4.6 scaffolding | A filed defect and one of the three choices: implement, defer, or amend | Unimplemented; no recorded disposition found | Owner decision |
| F | Release notes: changes, known limitations, the compatibility policy, and how to record the version | A reviewed notes file | None exists | A records task after the decisions above |
| F | README install and first-use section | The source-checkout build of the tag, a self-contained first-use example, offline behaviour, provenance recording | Checkout build only | A documentation task |
| P | README status wording | The owner's edit of the status label | "Status: early implementation." | Owner. Suggested: "**Status: 0.x pre-release.** First public release `v0.1.0`; interfaces may change before 1.0.0; see the release notes for known limitations." |
| V | Prepublication verification (stage A) | The table in *Installation and first-use verification*, on the exact proposed commit | Not recorded | Authorized run before publication |
| V | Final-tip verification | After the last release-preparation commit: `make check` unpiped on a clean history-bearing clone of the tip, and Linux CI green on Go 1.26.3, 1.26.8 and 1.27.1 for that exact SHA | Owner reports CI green at `1fda486`, which is not the final release tip | Run at the final tip |
| P | Tag and publication (stage B) | The owner's explicit authorization, after stage A and the final-tip verification pass | No local tag | Owner action |
| V | Postpublication verification (stage C) | Stage A's evidence from the published tag; a failure recorded and fixed in a new release, never by moving the tag | — | After publication |
| O | A producer field or a version command (Option 1); a verified `go install` path; prebuilt binaries; release automation; macOS CI; the default-selected-path marker | — | Not proposed for `v0.1.0` | Later 0.x releases |

## Owner decisions this proposal needs

1. The version, `v0.1.0` or another, and the 0.x policy text.
2. Producing-release identification: Option 1 or Option 2.
3. The terminal-output policy, and the supported-environment statement.
4. D55: which of the three readings governs.
5. Scaffolding: whether to file it, and whether to implement, defer or amend.
6. Whether D61 and D37's §11 text are deferred for the release.
7. Whether a D51/D62 fix gates the release, decided after the investigation.
8. The README status wording.
9. Authorization for stage A's environment acquisition, and later for
   stage B's tag push.

*Proposal.* Once decisions 1 to 6 are made, the first task is the bounded
D51/D62 investigation. It changes no code, and needs no network access
beyond toolchains already installed.
