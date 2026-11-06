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

*Proposal.* The first public release is **`v0.1.0`**, a Git tag on the
accepted commit that carries the last release-preparation change. `v0` keeps
the module path unchanged; a `v2` or later tag would need a `/v2` path
suffix, and `v1.0.0` would assert the stability below declines to promise.
The number is the owner's to choose. This record has no earlier numbering to
follow.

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
commands or formats. O7 changes one unpinned screen sentence. None of them
changes a boundary above, and none blocks the release.

- **O9, WSL's Windows-drive mount.** It bears on the supported-environment
  statement. The release can say that a checkout on the Windows side is not
  tested, without deciding O9.
- **O8, path policy.** It bears on any claim that output carries no
  machine-local path. The release makes no such general claim. It lists as
  known limitations the entries `COMPLETION-SCOPE.md` names under *O8 and the
  path-policy entries* (D26's leak half, D27, D34 and D49), and D1's stated
  limit.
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
That test compares the exit status, stdout and stderr of 36 `who`
invocations byte for byte: 18 cases, each in text and in JSON. The expected
bytes were captured from a binary built at `46452cc`, as
`cmd/depmag/testdata/whobaseline/README.md` records, and only the invoked
toolchain's version is substituted. So the owner's relayed description,
that condition D pins default terminal output byte for byte, holds for
default `who` output on those fixtures and flags. It does not hold for every
screen. `surface` and `impact` screens, and other `who` cases, are covered
by other tests, such as `expectedScreen`, `printed_test.go` and
`TestReadmeQuotesRealOutput`, not by condition D's baseline.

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
and whether two results are comparable. Identifying the producer would not,
by itself, make two results comparable. Comparability is §2.2.2's
graph-affecting inputs, and open defects already weaken it: D43 (a
graph-changing `GOFLAGS` entry is dropped without record), D44 (an overlay
digest does not determine the program) and D55 (no toolchain-difference
warning is issued, below). The producer is one
more input to record beside them.

**Option 1: outputs identify their producer.** The work this needs:

- A §8.4 amendment to admit a producer field past "Nothing else is emitted",
  naming its value for a tagged build and for an untagged one (for example a
  `(devel)` build). It would sit in the envelope, not in `effective_context`:
  it does not change the graph, which is ADR-0008's S10 reasoning for not
  putting `paths_reported` there. The amendment would also say whether the
  field is part of a result's identity; the proposal is that it is not.
- A `schema_version` decision. The in-repository readers refuse any version
  but 1 (ADR-0005), and an always-present field is not one of S10's
  conditional additions.
- A §7.6 decision on whether the screen prints the producer.
- Implementation in `internal/report`, and a way to set the value for builds
  made with `go install` and with `go build`.
- Expectations affected: every non-empty stdout in condition D's baseline if
  the line or field is in default output. Accepted ADR-0007's C6, as amended
  at ADR-0008's adoption, says that without `--packages` and `--all-paths`
  "every screen and document is byte-identical to `3c0f22a`'s". Also the
  document and screen tests, and possibly the README's marked blocks. The
  historical capture cannot honestly contain the new field. Amending C6, or
  changing how condition D compares (for example by dropping exactly the new
  field before comparison), changes an Accepted ADR's obligation and needs
  the owner's decision.

**Option 2: outputs stay non-self-identifying.** The policy states that
documents and screens do not name the DepMag release that produced them, and
that a user who retains or compares outputs records the release separately.
The mechanism already exists: `go version -m "$(command -v depmag)"`,
plus the binary's SHA-256 where the build information is missing. The
release notes would say this. No CLI, specification or expectation change
is needed.

**Recommendation: Option 2 for `v0.1.0`.** Its cost is that a retained
document cannot be traced to its producer from its own contents. Its
limitation is that `go version -m` reports what the build stamped. The Go
toolchain is expected to stamp `v0.1.0` for `go install …@v0.1.0`, and a VCS
version or pseudo-version for a build in a clean checkout, but no version
for a build from an archive with no `.git`. That is expected from the
toolchain's documented behaviour; it was not measured here, and the smoke
test below measures it. Option 1 can follow in a later 0.x release through
the route above. **Pending owner decision.**

## Proposed release work

**D51 and D62: a bounded investigation before any fix is specified.**
*Interpretation, not established.* Both entries describe a load failure
reported as `target matches no package`. Both reach the same path:
`NoMatch()` classifies the whole invocation's stderr by substring
(`"is not in std",`, `internal/gotool/gotool.go:140`), and `probeUnresolved`
puts every failing per-pattern probe among the unmatched
(`case err != nil || len(raw) == 0:`, `internal/collect/target.go:477`).
Whether that is one cause is what the investigation would establish. On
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

**D61: explicitly deferred, as a known limitation.** *Proposal.* Under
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

**D37: explicitly deferred, as a stated limit.** *Inspected.* Three of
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

**D55: an owner decision, not optional by default.** *Inspected.* §2.2.2
says a toolchain difference "is reported as a **warning**". Nothing reports
one: DepMag never holds two results. §15 defers snapshots and diffing, and
the owner's `3a00f9a` left the rule "to be applied by whoever holds two
results". It did not change the sentence describing a warning the tool
issues. So a current requirement is unimplemented. Two routes are open to
the owner:

- amend §2.2.2's sentence through the specification route;
- list it in the release notes as an unimplemented requirement, deferred
  with §15's snapshots.

The release must not simply leave it unmentioned.

**One more item: configuration scaffolding.** *Inspected.* §4.6 says
"`depmag` must be able to scaffold a starting configuration"
(`spec/depmag_spec.md:860`). §13.1 step 4a names scaffolding. §6.1's grammar
has no such command, and the CLI dispatches only `surface`, `impact` and
`who`. A search for "scaffold" in `DEFECTS.md`, `PENDING-DECISIONS.md`,
`COMPLETION-SCOPE.md`, `CARRIED-FINDINGS.md` and the milestone records found
no filing of it as unimplemented. It bears on the promise that known
limitations are documented.

*Proposal.* The owner files it and chooses whether it is implemented,
explicitly deferred, or amended away.

Fixing the defects above would not show that every answer DepMag gives is
correct, or that every failure exits 2. The release notes list open defects
as known limitations. They do not certify their absence.

## Supported environment

*Proposal*, stating only what is tested:

- **Building DepMag:** Go 1.26.3 or later, the `go` directive. §9 says this
  "is a floor on the toolchain that builds DepMag, not on the toolchain
  DepMag invokes".
- **Invoked toolchains tested:** Go 1.26.3, 1.26.8 and 1.27.1, by the Linux
  CI matrix in `.github/workflows/check.yml`. A minimum invoked toolchain is
  not established. Build-context simulation, such as `--goos=linux` on
  another host, is not evidence of support for that host.
- **Hosts:** Linux, as CI runs it. The architecture of the `ubuntu-latest`
  runner is not recorded in the workflow. The session measurements this
  record cites, among them condition D's captures and D61's and D62's, were
  taken on darwin/arm64, not by CI; a release would describe such evidence
  as session evidence. §15.1 requires a POSIX host and excludes native
  Windows. WSL is not tested, and O9 is open.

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

*Proposal: distribution method.* Distribute as a source tag, installed with
`go install github.com/lucaf/depmag/cmd/depmag@v0.1.0`. Building from a
checkout of the tag is the documented alternative. No prebuilt binaries and
no release automation for `v0.1.0`.

**Smoke test.** Run on a fresh Linux environment that has only a Go
toolchain installed: an empty `GOPATH`, module cache and build cache, a new
`HOME`, and no DepMag checkout. Run it on each Go version the release
claims, at least 1.26.3 and 1.27.1, with `GOTOOLCHAIN=local` throughout.
Minimum evidence:

| Step | Evidence |
|---|---|
| Environment | OS release, architecture, `go version`, and `go env GOOS GOARCH GOPROXY GOFLAGS GOTOOLCHAIN`. |
| Acquisition (authorized network) | The `go install …@v0.1.0` command and its exit status. The hosts contacted. The module cache afterwards should hold only DepMag's module, since it requires none. |
| Locating the binary | `command -v depmag`, or the path under `go env GOBIN` or `$(go env GOPATH)/bin`, and whether that directory is on `PATH`. |
| Producer version (Option 2) | `go version -m` on the installed binary, showing `github.com/lucaf/depmag v0.1.0`, and its SHA-256. For a build from a checkout of the tag, the same, to record what that build reports. |
| Invocation outside a checkout | From a directory outside any module: `depmag` with no arguments prints usage and exits 2, and `depmag surface -h` prints the flags. |
| First use | The first-use example the release README will document, run from outside the source tree. A module zip omits directories holding their own `go.mod` (expected; verified by the test), so the release's README would give a self-contained example: a small vendored module the user writes, or a fixture copied from a checkout of the tag. The test records the exit status and compares the output with the README's quotation. |
| Offline after acquisition | The first-use example rerun with the network disabled: exit 0 and the same output. A target whose dependencies are missing from the cache should exit 2 with §9.2's diagnostic naming what is missing. |

*Proposal.* Before the tag is published, rehearse with a disposable clone
of the release candidate, cloned from the local repository and built
outside the development checkout; that needs no network. The rehearsal
matters because the public module proxy and checksum database cache a
requested version permanently.

**Authorization needed.** Each of these is outside this task and outside a
governed session's default:

- pushing the tag;
- the first `go install …@v0.1.0`, which contacts `proxy.golang.org` and
  `sum.golang.org` (or GitHub under `GOPROXY=direct`), and makes the version
  public and fixed;
- cloning from GitHub;
- installing the Go toolchains and any container image used for the clean
  environment.

## Preservation expectations

*Proposal.* A future change to diagnostics, behaviour or producer
identification names the existing expectations it actually affects. It then:

- keeps the historical baseline captures and their provenance as they are,
  `cmd/depmag/testdata/whobaseline` among them;
- changes only the expectations for behaviour it intends to change, and says
  why each changed;
- keeps the checks that catch unintended output changes;
- follows the authority decision any change to an existing preservation
  obligation needs, such as ADR-0007's C6 and condition D, or ADR-0008's S12.

Golden files are not regenerated wholesale. No old baseline is described as
containing behaviour introduced after it was captured. The public
compatibility policy and internal regression acceptance are different
commitments: the first promises users nothing about terminal bytes; the
second still requires every intended output change to be identified, and
every unintended one caught.

## Proposed acceptance conditions

None of these is accepted. Kinds: **F** required work, a fix or a required
document; **I** an investigation before a fix can be specified; **P** a
release-policy decision; **D** explicitly deferred; **O** an optional
enhancement; **V** verification.

| Kind | Requirement | Evidence needed | Current state | Next task or owner decision |
|---|---|---|---|---|
| P | Version `v0.1.0` and the 0.x policy | The owner's acceptance of this record | Proposed | Owner decision |
| P | Producing-release identification | Option 1: §8.4/ADR decisions, implementation, and the expectations above changed under authority. Option 2: release notes stating that outputs are not self-identifying, and the smoke test showing `go version -m` reporting `v0.1.0` | No producer in any output; no version command | Owner chooses the option |
| P | Terminal output carries no public guarantee | Policy text in the release notes | Proposed; internal checks unchanged | Owner decision |
| P | Supported-environment statement | Text limited to what was tested | Linux CI on three Go versions | Owner decision |
| I | D51 and D62: a shared cause or not | The per-input record in *Proposed release work* | Mechanism read, not measured; D51 has no recorded exit status | A bounded investigation task |
| F or D | D51 and D62 correction | A fix with its regression tests, or the owner's deferral listed in the notes | Open | Owner, after the investigation |
| D | D61 | A known-limitations entry | Open, deferred 2026-10-29 | Owner confirms the deferral for the release |
| D | D37's §11 text, and mapped-not-exercised coverage | A stated limit; optionally the owner's §11 commit | One row and two observations open | Owner decision |
| P | D55 | A §2.2.2 amendment, or a notes entry deferring it with §15 | Unimplemented requirement | Owner decision |
| P | §4.6 scaffolding | A filed entry and its disposition | Not filed, as found here | Owner decision |
| F | Release notes: changes, known limitations, the compatibility policy, and how to record the version | A reviewed notes file | None exists | A records task after the decisions above |
| F | README install and first-use section | Documented `go install`, a self-contained first-use example, offline behaviour, version recording | Checkout build only | A documentation task |
| P | README status wording | The owner's edit of the status label | "Status: early implementation." | Owner. Suggested: "**Status: 0.x pre-release.** First public release `v0.1.0`; interfaces may change before 1.0.0; see the release notes for known limitations." |
| V | Clean-environment smoke test | The table in *Installation and first-use verification* | Not recorded | Authorized run, after the tag is rehearsed |
| V | Final-tip verification | After the last release-preparation commit: `make check` unpiped on a clean history-bearing clone of the tip, and Linux CI green on Go 1.26.3, 1.26.8 and 1.27.1 for that exact SHA | Owner reports CI green at `1fda486`, which is not the final release tip | Run at the final tip |
| P | Tag and publication | The owner pushes the tag on the accepted final tip | No tag | Owner action |
| O | A producer field or a version command (Option 1); prebuilt binaries; release automation; macOS CI; the default-selected-path marker | — | Not proposed for `v0.1.0` | Later 0.x releases |

## Owner decisions this proposal needs

1. The version, `v0.1.0` or another, and the 0.x policy text.
2. Producing-release identification: Option 1 or Option 2.
3. The terminal-output policy, and the supported-environment statement.
4. The dispositions for D55, scaffolding, D61 and D37's §11 text.
5. Whether a D51/D62 fix gates the release, decided after the investigation.
6. The README status wording.

*Proposal.* Once decisions 1 to 4 are made, the first task is the bounded
D51/D62 investigation. It changes no code, and needs no network access
beyond toolchains already installed.
