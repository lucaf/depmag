# Corpus ownership collection procedure (§14.4)

**Status: prepared, not run.** This record and `internal/corpusownership`
prepare the owner-run collection of `depmag surface --json` documents for
the preflight-passing targets, the ownership review and configured reruns,
admission validation, and the repository aggregates as diagnostics. No
corpus analysis was run in preparing them, no observation has been admitted,
and nothing here reports a corpus result. Every command below is the
owner's to run.

## Prerequisites, from the records

- O10 is resolved: `docs/decisions/PENDING-DECISIONS.md`, heading "O10 —
  Whether §14.4's corpus admission adopts ADR-0004 rule 3's second clause —
  Resolved (§14.4)", records the owner's ruling of 2026-10-16 to "Retain the
  existing ownership admission condition and reject adding a requirement
  that every `S_X^local` be empty". §14.4 now reads "A non-empty `S_X^local`
  does not by itself bar an otherwise admissible target with complete
  ownership".
- Package coverage passed for the aggregates: `CORPUS-COLLECTION.md`,
  "All seventeen application repositories with conforming aggregates have
  passed package coverage: the seven from 2026-10-15 and the ten above.
  Cert-manager retains its explicit §14.5 exception."
- Target preflight is closed: `CORPUS-COLLECTION.md`, "Forty-eight target
  patterns across twenty repositories passed target preflight", with Rook's
  `MATCH (supplement)` row and containerd's row 22 `DROPPED (unbuildable)`.

Governing text: §2.2 (build context), §§4.3–4.8 (classification,
configuration, discovery and identification, local boundaries), §8 and §8.4
(the document), §14 (validation protocol); ADR-0001 (configuration
discovery) and ADR-0005 (sampling unit and the target-scoping checker).

## The manifest

`internal/corpusownership/manifest.json` is embedded in the runner. It holds:

- one entry per accepted row of `CORPUS-COLLECTION.md`'s target table, by
  its row number: repository, working directory, pattern, expected module
  set and repository-relative `go.mod` location;
- per repository: the full pin, §14.3 class, registration section, and the
  registered effective context in the document's representation (`cgo` a
  boolean for `CGO_ENABLED=1`, `tags` `[]` for none, `modfile` and
  `overlay` `null`, `workspace` the member module paths, `tests`
  `"exclude"`, `toolchain` `"go1.27.1"`);
- the seventeen aggregate commands with the coverage archive and SHA-256
  that established each, cert-manager's exception in place of an
  aggregate, and none for the two class C libraries, whose target is
  already `./...`;
- Rook's disposable copy, with the three file hashes the collection record
  lists;
- external-secrets' ownership ruling of 2026-10-13, as its `go.mod` groups
  and count.

The count, 48, is what the accepted dispositions currently yield. It is not
a quota: `records_test.go` derives the expected rows from the records each
time `make check` runs and compares membership.

**The manifest is fixed before stage 1.** Every attempt records the
SHA-256 of the whole manifest it was planned from, and admission (G1)
reads an attempt only under that same manifest. This whole-manifest binding
is the chosen evidence policy, kept deliberately: changing the manifest's
bytes, for any row, requires collection under the new manifest rather than
silently reusing attempts made under the old one. There is no row-level
binding. §14.4's provision for "a recorded pre-measurement amendment to the
registration" belongs to the preflight, before measurement; it does not
authorise changing frozen registered expectations during collection, and
the expected sets froze "when the corpus-wide preflight closes".

### Fidelity under `make check`

`internal/corpusownership/records_test.go` parses the records and compares:

| Check | Expected side, read from | Test |
|---|---|---|
| Rows, row for row by number: repository, working directory, pattern, module set, `go.mod` location | `CORPUS-COLLECTION.md`, the table under "Target preflight" with columns No. … Command | `TestManifestMatchesCollectionRecord` |
| Full pins | the table under "Session checkouts" with columns Repository, `HEAD` equals the registered SHA, … | same |
| Expected module sets, by working directory and pattern; §14.3 class | `CORPUS-REGISTRATION.md`, each repository's Target(s) table and "Ruling 4's items" | `TestManifestMatchesRegistration` |
| Effective contexts | the registration's measured values, ruled policy table and per-repository workspace and module-mode table; etcd's members from its module inventory | same |
| Image, platform, container environment | registration digest; collection record's offline settings and coverage round 2's explicit platform, cgo, `GOENV=off`, empty `GOFLAGS` and `GOWORK` | `TestManifestContainerEnvironment` |
| Aggregates and evidence; cert-manager exception | the two coverage sections' tables, archive names and SHA-256s, and stated patterns; §14.5 | `TestManifestAggregates` |
| Disposable copy | the supplement row and the record's hash table | `TestManifestDisposableCopy` |
| external-secrets ruling | the registration's ruling text and module inventory groups | `TestManifestOwnershipRuling` |

Tables are found by the heading they sit under and their exact columns;
a missing or ambiguous table, a malformed row or an unrecognised
disposition fails. `MATCH` and `MATCH (supplement)` admit a row,
`DROPPED (unbuildable)` excludes it, and anything else — including the
superseded raw statuses `LOAD-ERROR` and `SETUP-SUSPECT` — is an error.
Controlled-table tests (`TestParserOnControlledRecord`,
`TestFidelityRejectsIndependentChanges`, `TestParserRejectsMalformedRecords`,
`TestRegistrationCheckRejectsChanges`) carry their own expected rows and do
not read the manifest's constants.

## Evidence store

One append-only directory, `$STORE` below. Attempt and configuration
directories are created exclusively, and every file the runner writes is
written once (`writeNew`, `O_EXCL`, mode 0444); nothing is rewritten or
replaced. The files under an attempt's `container/` are written by Rook's
copy wrapper inside the container, once per attempt.

```text
sessions/<UTC>-<stage>-<pid>/  runner.bin (the runner's own bytes), manifest.json,
                               session.json (argv, UTC, manifest SHA-256, runner
                               build identity), tools/ (archived depmag and
                               scopecheck, their identity), image-inspect.json,
                               the stage's report, session-end.json
attempts/<target>/<NNN>/       one target analysis: command.json, stdout,
                               stderr, exit, discovered-N.depmag.json,
                               container/ (Rook), attempt.json
aggregates/<repo>/<NNN>/       one aggregate analysis, the same files
configs/<sha256>/              config.json (the bytes), evidence.json,
                               record.json
comparisons/<target>/<NNN>/    one scopecheck run: stdout, stderr, exit,
                               comparison.json
```

A target is named `<repository>-<row>`, for example `etcd-01` or
`external-secrets-34`. An attempt's `attempt.json` is written last, so a
directory without it is an interrupted attempt and remains as evidence.
Every attempt lists every earlier attempt of its subject in
`previous_attempts`; a later attempt is refused without `-reason`.
Admission reads the latest attempt and reports the earlier ones.

## Owner commands

Run on the collection host, from a clean checkout of the DepMag commit that
contains this runner, with Go 1.27.1. The build reads no network.

```sh
DEPMAG_SRC=/path/to/clean/depmag/checkout
COLLECT_ROOT=${COLLECT_ROOT:-$HOME/depmag-collection}
COMMIT=$(git -C "$DEPMAG_SRC" rev-parse HEAD)
test -z "$(git -C "$DEPMAG_SRC" status --porcelain)"
BIN=$COLLECT_ROOT/bin/$COMMIT
STORE=$COLLECT_ROOT/ownership
mkdir -p "$BIN"
cd "$DEPMAG_SRC"
GOTOOLCHAIN=local GOPROXY=off GOFLAGS= go build -o "$BIN/corpusownership" ./internal/corpusownership
GOTOOLCHAIN=local GOPROXY=off GOFLAGS= go build -o "$BIN/scopecheck" ./internal/scopecheck
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOFLAGS= \
    go build -o "$BIN/depmag-linux-amd64" ./cmd/depmag
go version -m "$BIN/corpusownership" "$BIN/scopecheck" "$BIN/depmag-linux-amd64"
shasum -a 256 "$BIN"/*

R=$BIN/corpusownership
# Arrays, so that zsh and bash both pass each flag as its own argument.
C=(-store "$STORE" -checkouts "$COLLECT_ROOT/checkouts" -tools-commit "$COMMIT")
D=("${C[@]}" -cache "$COLLECT_ROOT/gomodcache" -depmag "$BIN/depmag-linux-amd64" -docker-context colima)
```

Each stage copies the tools it uses into its session, verifies that each
copy was built from `$COMMIT` with `vcs.modified=false` (depmag also for
`linux/amd64`), records its SHA-256 and build information, and runs the
copy. `go run` is never used: it reports every non-zero status as 1.

1. **Initial collection** — `"$R" collect "${D[@]}"` (all targets) or
   `"$R" collect "${D[@]}" -targets etcd-01,etcd-02`.
2. **Initial aggregates** — `"$R" aggregate "${D[@]}"` (all seventeen) or
   `-repos etcd`.
3. **Ownership review** — `"$R" review -store "$STORE" -checkouts "$COLLECT_ROOT/checkouts"`.
4. **Archive a configuration** — `"$R" configure -store "$STORE" -checkouts
   "$COLLECT_ROOT/checkouts" -repo <repo> -file <config.json> -evidence
   <evidence.json>`; it prints the configuration's SHA-256.
5. **Configured reruns** — `"$R" collect "${D[@]}" -targets <ids> -config <sha256>
   -reason "<why>"` and `"$R" aggregate "${D[@]}" -repos <repo> -config <sha256>
   -reason "<why>"`.
6. **Admission** — `"$R" admit -store "$STORE" -tools-commit "$COMMIT"
   [-exclusions <file>]`.
7. **Comparison** — `"$R" compare -store "$STORE" -tools-commit "$COMMIT"
   -scopecheck "$BIN/scopecheck"`.
8. **Final archive** — `"$R" pack -store "$STORE" -out
   "$COLLECT_ROOT/runs/ownership-$(date -u +%Y%m%dT%H%M%SZ).tar.gz"`; it
   prints the archive's SHA-256 and writes it beside the archive.

`collect` exits 1 when any attempt produced no usable document or its
configuration check failed, and `aggregate` when any attempt produced no
usable document; the attempt is kept either way. Exit 2 means the stage
stopped: before any attempt (a missing flag, an unverified tool, a missing
image), or part-way, when a later target is refused (for example, it has
earlier attempts and no `-reason` was given), in which case the attempts
made before it remain. A stage names targets explicitly with `-targets`;
after a partial run, list the targets not yet attempted. `-manifest` replaces the embedded
manifest and exists for the tests; owner runs omit it, and each session
records which manifest it used by SHA-256.

## Stage 1: initial collection

Per target, the runner:

1. reads the checkout's `HEAD` and `git --no-optional-locks status
   --porcelain --ignored`; anything but the pin and an empty status, and
   nothing is run;
2. looks for configuration where §4.6 would: `.depmag.json` at the analysis
   root when a workspace is in effect, and at the root of each module the
   registration expects to own a matched package. A file found there is
   archived with its digest and locator. Absence of `--config` is not
   absence of configuration;
3. runs, in the registered image by digest:

   ```text
   docker [--context colima] run --rm --pull=never --platform linux/amd64 --network none
     -e GOOS=linux -e GOARCH=amd64 -e CGO_ENABLED=1 -e GOENV=off -e GOFLAGS= -e GOWORK=
     -e GOTOOLCHAIN=local -e GOPROXY=off -e GONOPROXY=none -e GOSUMDB=off
     -v CHECKOUT:/src/REPO:ro -v GOMODCACHE:/go/pkg/mod -v DEPMAG:/opt/depmag/depmag:ro
     -w /src/REPO/WORKDIR IMAGE /opt/depmag/depmag surface --json --tests=exclude PATTERN
   ```

   `--tests=exclude` is stated before the pattern, not inherited. The
   module cache is writable, as in the preflight, for Go's locks and
   metadata; no download is possible with `--network none` and
   `GOPROXY=off`. Rook runs in a disposable copy (below);
4. keeps stdout, stderr and the real exit status, whatever they are, and
   re-reads the checkout afterwards.

An exit other than 0 is preserved as such: §8.4, "`--json` writes one
document, and only when the command exits 0". A zero exit with output that
is not one complete surface document is recorded as malformed. Neither is
overwritten; a later attempt states its reason and refers to it.

**Rook.** As the collection record's diagnostic and coverage round 2 did,
the read-only checkout is copied without `.git` into `/work/rook` inside the
container, and the analysis runs there because its load writes
`go.work.sum`. The wrapper hashes `go.work`, `go.mod` and `pkg/apis/go.mod`
before and after and the runner compares them with the record's hashes; it
also requires the copy's `go.sum` files to hash the same before and after,
and depmag's own exit status to equal the container's. The wrapper's exact
bytes are `copyScript` in `run.go` and are recorded in each attempt's
`command.json`; its output directory is `/out`, passed explicitly as `-e OUT=/out` and
overridable only so that `TestCopyScriptRuns` and
`TestCopyScriptSeesChangesInTheCopy` can run those bytes with bash on a
controlled tree. The checkout itself is never written.

## Stage 2: ownership review and configured reruns

`review` reports, for each target's and aggregate's latest attempt, its
outcome, `ownership_complete`, the unresolved local boundaries, every
`local` module with its `decided_by` and replacement directory, and, per
boundary, what an assertion would need. It writes `review.json` in its
session. It does not invent assertions, infer ownership from a path prefix,
or replace a repository.

**What the runner may draft.** Only where a recorded owner ruling covers a
reached module, within the ruling's stated scope. The one such ruling is
external-secrets' of 2026-10-13: the sixty-one modules of the `apis`,
`runtime`, provider and generator groups, each "classified `first-party`
through an explicit, recorded assertion" when collection shows it reached,
and "not … `e2e` or the two `hack/` modules". The runner resolves the
groups at the pin from the git object store, refuses to continue if they do
not hold exactly sixty-one modules, and drafts a configuration asserting,
by exact module path, only those of them that an unconfigured attempt of the
repository's targets or aggregate shows as `local`. Each assertion carries
two lines read at the pin: the module's own `module` directive and the
root `go.mod`'s `replace` of it. The draft is `origin: "response"`, names
the attempts that triggered it — target or aggregate — and goes to
`sessions/<…>/drafts/`. An aggregate attempt showing a module reached does
not establish that any target reaches it; it is named as the trigger for
what it is. The draft is not used until the owner archives it.

**Everything else is the owner's decision.** The registration's other
anticipated assertions (etcd, argo-cd, gatekeeper, loki, rook and others)
are anticipations, "the need is not established", and are not approved
assertions. For each unresolved boundary the review names the module, why
it is `local`, and the registration section to read. The owner decides,
and writes the evidence: a configuration must be reproducible from the
repository's structure, supported by named lines at the pin, and disclosed.
A boundary the owner cannot resolve is excluded by the owner (stage 3), not
guessed at.

**Evidence file.** `configure` reads:

```json
{
  "repository": "<repository>",
  "origin": "planned | response",
  "triggered_by": ["<repository>-<row>/<NNN>"],
  "authority": "the owner's ruling or decision, cited",
  "assertions": [
    {"class": "first_party", "pattern": "<exact module path>",
     "evidence": [{"path": "<file at the pin>", "line": 1, "text": "<that line, exactly>"}]}
  ]
}
```

It refuses the file unless it parses as depmag's discovery parses a §4.6
configuration (unknown keys, a pattern outside §4.6's language and a
repeated pattern refused), every declared rule has
evidence and no evidence names an undeclared rule, every cited line reads
exactly as quoted at the pin (`git show PIN:path`), a response names
triggering attempts that exist in the store, and an authority is stated.
It then archives the exact bytes under their SHA-256 with the evidence, once:
the same bytes are never archived again, and archived bytes are never
replaced. `planned` and `response` keep apart configurations decided before
results and those written because a result revealed the need, as the
owner's ruling of 2026-09-25 requires; a response always names its trigger.

**Configured rerun.** `collect -config <sha256>` mounts
`configs/<sha256>/config.json` read-only at a path outside the analysis root
and passes `--config` to it. The document must then report exactly one,
`explicit`, source, `config.digest` equal to the archived bytes' SHA-256,
and `config.declared_rules` equal to the rules parsed from those bytes in
§8's canonical order. A mismatch fails that run; the bytes stay as archived.

**`ownership_assertions` (§14.4).** Raw documents have no such field. The
observation's `ownership_assertions` is derived from the configuration bytes
the run used, once the runner has shown that the document's
`config.declared_rules` are those bytes' rules: one string per rule, in
§8's canonical rule order (every `first_party` rule, then every `external`
rule, each in array order), written `"<pattern> -> <class>"` with the class
as the file spells it, as §14.4's example `"k8s.io/api -> first_party"`
does. The observation keeps `declared_rules` and `classification.applied_rules`
separately, with each asserted module's `decided_by` and `rules`. §8's
*Derived views* names `config.declared_rules` and
`classification.applied_rules`; `TestEmittedSchemaHasTheDerivedViews` checks
both names in §8 and in a document depmag emits for the configured
`versioned` fixture before the runner relies on them.

A configuration that declares no rules is still a configuration: the
observation is `configured: true` with its digest, and `ownership_assertions`
is `[]`. No configuration is `configured: false` with `configuration: null`.
§4.7: "Any result produced under an ownership assertion is not comparable
to one produced without"; configured and unconfigured observations are
reported separately and never pooled.

## Stage 3: admission

`admit` evaluates every target's latest attempt and writes `admission.json`
and `admission.tsv`. The statuses are distinct:

| Status | Meaning |
|---|---|
| `evidence_failure` | the attempt's own evidence does not hold (G1–G4) |
| `execution_failure` | no usable document (G5) |
| `identity_mismatch` | the document is not of the registered target and context (G6) |
| `configuration_unverified` | the configuration cannot be reproduced or is not the bytes used (G7, G8) |
| `unresolved_ownership` | complete except for ownership; under review, not excluded (G9) |
| `eligible` | every automated gate passed |
| `final_exclusion` | the owner's recorded exclusion of a non-eligible attempt |

### Automated admission gates

| Gate | Authority | Input evidence | Failure | Test |
|---|---|---|---|---|
| G1 attempt complete, planned from this manifest | role contracts: a measured claim "must name what was run" | `attempt.json`, manifest SHA-256 | `evidence_failure`; `execution_failure` when there is no attempt at all | `TestEvidenceGates` (another manifest, interrupted attempt), `TestNoAttemptIsAnExecutionFailure` |
| G2 depmag is the verified build of `-tools-commit` | same | the attempt's depmag identity | `evidence_failure` | `TestEvidenceGates` (depmag of another commit), `TestEmptyToolIdentityIsRefused` |
| G3 checkout at its pin and clean, before and after | §14.4, resolution "at that target's pinned revision"; registration, "The twenty revisions are fixed at the full SHAs" | host `rev-parse`, `status --porcelain --ignored` | `evidence_failure` | `TestCheckoutNotCleanAtPin` |
| G4 Rook's copy analysed the recorded files unchanged | collection record, Rook's supplement and coverage round 2 | copy hashes, `go.sum` hashes, depmag's exit in the copy | `evidence_failure` | `TestEvidenceGates` (copy cases), `TestCopyWrapperThatDidNotRunDepmag`, `TestCopyExitStatusMustAgree`, `TestCopyInvocation`, `TestCopyScriptRuns`, `TestCopyScriptSeesChangesInTheCopy` |
| G5 exit 0 and one well-formed surface document | §8.4, "`--json` writes one document, and only when the command exits 0" | exit, stdout | `execution_failure` | `TestExecutionFailures` |
| G6 `target`, `effective_context`, `first_party_modules` equal the registration | §14.4, "An observation is admissible only where its `target`, its `effective_context` and its `first_party_modules` each equal what the registration fixed" | the document; manifest | `identity_mismatch` | `TestIdentityMismatches`, `TestRenderTarget`, `TestAnalysisRootOfAWorkspace` |
| G7 the document's configuration is the bytes the run used | §14.4, "archived with the observation and verified against the recorded digest"; §4.6, "its digest and its parse use the same bytes" | `config`, archived or discovered bytes | `configuration_unverified` | `TestConfigurationDiscovery`, `TestDiscoveryInAWorkspaceMember`, `TestConfiguredRerun`, `TestConfigurationTampering`, `TestConfiguredRunSourcesAndDiscovery`, `TestRegistrationIsNotRunIdentity` |
| G8 those bytes are reproducible | §14.4, "what is inadmissible is an assertion nobody else can reproduce" | `configs/<sha256>/` or the discovered copy | `configuration_unverified` | `TestConfigurationTampering`, `TestConfigurationDiscovery`, `TestConfiguredRunSourcesAndDiscovery` |
| G9 `ownership_complete` | §14.4, "no confirmatory observation is admitted with `ownership_complete == false`" | the document | `unresolved_ownership` | `TestIncompleteOwnershipIsUnderReview`, `TestConfiguredRerun` |

G6 compares `target` as §9.4 renders it (each pattern re-based to the
analysis root, sorted), every registered context key — GOOS, GOARCH, cgo,
tags, module mode, modfile, overlay, workspace members, `tests` and the
toolchain — and the first-party set. It does not compare `matched_packages`
("`matched_packages` is not registered and is not compared") or the
directives `declared_go` and `declared_toolchain`, which are not registered
values. A document whose `effective_context` carries any other key is
refused as malformed: an unknown key may be a graph-affecting input.

**Registration check is not result identity.** §8.4's result identity
includes `matched_packages` and the configuration's digest; the registration
fixed neither, and the manifest invents no frozen value for them. The
configuration digest is checked only against the exact bytes the same run
used (G7, G8). `TestRegistrationIsNotRunIdentity` pins this: two runs under
two configurations both pass G6, and a document of one configuration
attributed to a run of the other fails G7.

**Not a gate.** A non-empty target-side `S_X^local` does not bar admission
(§14.4, after O10). The observation records `roots_retaining_via_local` and
`section_3_4_identity_checked` (false when any root retains via a local
boundary or ownership is incomplete): §14.1's co-ownership statistic counts
retention through another root only, §3.4's identity is asserted only with
complete ownership and every `S_X^local` empty, and §14.6 leaves a
comparison unscored only for incomplete ownership on either side or
aggregate-side `S_X^local`. `TestTargetSideLocalRetentionIsAdmissible`; `TestUnconfiguredAssertionsAreAnEmptyList` pins `[]` for no configuration.

### Human judgements

Not machine-checked, and kept apart from the gates: whether a configuration's
evidence establishes ownership; whether an anticipated assertion is
approved; whether an unresolved target is excluded; whether and how to
acquire missing module data. The runner checks only that a decision is
recorded with its evidence. A final exclusion is the owner's file:

```json
[{"target": "loki-36", "attempt": "loki-36/002", "reason": "…", "decided_by": "owner", "date": "YYYY-MM-DD"}]
```

It must name the latest attempt and cannot exclude an eligible one, and it
needs a reason, the owner and a date (`TestExclusionChecks`).

`admission.json` carries the §14.4 observation fields for every attempt
that passes G1–G5, so the owner can see what a non-eligible attempt reported;
only an `eligible` one is an admitted observation. `repository_kind` is the
§14.3 class letter; `target_kind` and `selection_basis` are read from the
registration section the observation names.

An initial `unresolved_ownership` is not an exclusion: §14.4, "A target whose
attribution is incomplete is either resolved by configuration or excluded,
never partially counted."

## Stage 4: aggregates, diagnostics only

§14.5: "The aggregate is a diagnostic, not an admitted observation: §14.4's
target admission gate does not apply to it, and its status does not change
the admissibility of that repository's targets." `aggregate` runs the
recorded command for each of the seventeen (etcd's
`./server/... ./etcdctl/... ./etcdutl/...` from its workspace root; `./...`
from the root for the others; Rook in its copy) exactly as a target is run,
and `admit` never reads an aggregate. Cert-manager has none (§14.5's
exception); viper and testify are class C and have none.

**Offline acquisition failures.** Package-inventory coverage PASS does not
establish that a full DepMag analysis loads its dependency closure offline.
The collection record reports `go mod download -json all` for seventeen
repositories and a production graph load for flannel; neither replaces a
successful aggregate analysis. An aggregate (or target) attempt is
classified `cache_gap` only when its stderr carries the Go command's
diagnostic `module lookup disabled by GOPROXY=off`, with each
`module@version` the diagnostic names; the exact command, stderr and exit
status are archived. Any other failure, including a non-zero exit alone,
depmag's own offline hint alone, `missing go.sum entry`, and any
container-start failure (exit 125–127), is an `execution_failure` requiring
inspection. A cache gap is not an attribution finding, an admission
exclusion or a checker verdict, and changes no target's admission
(`TestAggregateFailuresLeaveTargetsAlone`).

Additional priming is a separate owner decision. The runner enables no
download, relaxes no offline setting, alters no source or module state, and
turns no failed aggregate into an exception. A rerun of an aggregate whose
latest attempt under the same configuration was a cache gap is refused
unless it names the owner's acquisition evidence
(`-acquisition-evidence FILE`), which is archived with the new attempt; the
new attempt also lists the failed one.

## Stage 5: comparison

`compare` evaluates admission, and for each eligible target pairs it with
the latest aggregate attempt run under the same configuration — none with
none, an archived digest with the same digest — by the runner's own record
of what it mounted, not by reading the documents. Whether the two documents
are comparable is scopecheck's decision; the runner does not reimplement
it. The runner checks only the aggregate against what was fixed for it: the
aggregate command's rendered `target`, the registered context, the
in-scope modules, its checkout and copy evidence, its configuration bytes,
and that it was planned from the same manifest and produced by the verified
depmag of `-tools-commit`, as a target's attempt must be. Without such an aggregate, the comparison is recorded `unavailable`
with the reason (no aggregate under this configuration, cache gap,
execution failure), never borrowed from another configuration.

Matching configuration identity is required of each compared
target/aggregate pair, not of every target in a repository. Different
targets of one repository may run under different configurations, provided
each has an aggregate run under the same digest as itself. One
configuration shared by a repository's targets and its aggregate is
permitted, not required. A shared configuration can leave rules unmatched in
a particular target; they remain declared rules, are reported as the
document's `findings.unmatched_rules`, and are kept apart from that target's
`classification.applied_rules`.

The archived scopecheck runs as
`scopecheck TARGET-ATTEMPT/stdout AGGREGATE-ATTEMPT/stdout`. Its stdout,
stderr, warnings and real exit status are archived. 0 is `unchanged`, 1
`changed` and 3 `unscored`, each only when the output's last line states
the same verdict; 2 is `refused` only with empty stdout and a stderr whose every line is
scopecheck's own `scopecheck: ` diagnostic and none a warning (scopecheck
warns only after every refusal check has passed); anything else, a runtime
panic or abort included, is `checker_failure`. A refusal is never an `unchanged` verdict (§14.6,
"These refusals make no comparison; they do not produce a negative
result"). `TestScopecheckStatusesPropagate` runs the built scopecheck on
documents depmag wrote for scopecheck's `scoping` fixture and obtains all
four; `TestScopecheckOutputIsPreserved` covers warnings and inconsistent
output.

Beside every application comparison — single-target and multi-target
repositories alike — the §14.5 ratio is recorded as `aggregate/target`
external packages, the count §8.4 defines. This implements §14.6: "The
§14.5 ratio is reported beside a scored comparison but is not its test." It
changes neither admission nor scopecheck's verdict. Where it is undefined it
is recorded as N/A with its reason: aggregate ownership incomplete
(excluded from the denominator), zero aggregate surface, or zero target
surface. Cert-manager is `undefined` under its exception, class C
`not_applicable`, and a missing aggregate `unavailable`. Nothing is
manufactured where no appropriate aggregate exists.

## Automated evidence gates

Beyond admission, these refuse or mark evidence the procedure depends on.

| Gate | Authority | Failure | Test |
|---|---|---|---|
| R1 nothing runs on a checkout not clean at its pin | collection record's setup and preflight practice | attempt not run | `TestCheckoutNotCleanAtPin` |
| R2 a later attempt states its reason and lists earlier ones | brief: incomplete results are not silently overwritten | stage refused | `TestReruns`, `TestEveryEarlierAttemptIsListed`, `TestBuiltRunnerEndToEnd` |
| R3 a rerun after a cache gap names acquisition evidence | brief: later reruns refer to the failure and the owner's evidence | stage refused | `TestAggregateFailuresLeaveTargetsAlone`, `TestMissingAcquisitionEvidenceLeavesNoAttempt` |
| R4 each tool is the unmodified build of `-tools-commit` | role contracts: name what was run | stage refused | `TestBuiltRunnerEndToEnd`, `TestToolsCheckedBeforeUse` |
| R5 the registered image is present | registration: the image by digest | stage refused | `TestImageMustBeInspectable` |
| R6 configuration and evidence checks (repository, origin, trigger, authority, rule coverage, lines at pin, parse) | §14.4 reproducibility; owner ruling of 2026-09-25 on planned and response configurations | not archived | `TestConfigureRefuses`, `TestConfigurationParseMatchesDepmag` |
| R7 archived bytes are archived once and still hash to their name | §14.4, "verified against the recorded digest" | refused; G8 | `TestConfigurationTampering` |
| R8 cache gap only on the offline-lookup diagnostic, never a container failure | brief: a non-zero exit alone does not prove a cache gap | `execution_failure` | `TestCacheGapClassification`, `TestContainerStartFailuresAreNotCacheGaps` |
| R9 the aggregate's producer, evidence, configuration and identity hold | §14.5, coverage "against the in-scope set" | comparison `unavailable` | `TestAggregateEvidenceChecks`, `TestAggregateDiagnosticStates`, `TestAggregateFromAnotherProducer`, `TestAggregateClauses`, `TestAggregateWithDiscoveredConfiguration`, `TestEmptyToolIdentityIsRefused` |
| R10 scopecheck's status and output agree | ADR-0005 implementation notes | `checker_failure` | `TestScopecheckOutputIsPreserved`, `TestScopecheckPanicAfterAWarning`, `TestScopecheckStatusesPropagate` |
| R11 a ruling covers only its groups' modules, at its count, with replace evidence | registration's external-secrets ruling | review stops | `TestReviewAppliesTheRulingWithinItsScope`, `TestReviewStopsWhenTheRulingsCountDiffers`, `TestReviewNeedsTheReplaceLine` |
| R12, R13 Rook's wrapper ran depmag; recorded files and `go.sum` unchanged | collection record | G4 | `TestCopyWrapperThatDidNotRunDepmag`, `TestEvidenceGates` |
| R14 `effective_context` has exactly the schema's keys | §2.2, the inputs that "belong to the result identity" | malformed | `TestEmittedSchemaHasTheDerivedViews` |
| R15, R16 the archive is new and outside the store, compared by file identity after resolving links; evidence files are written once | brief: preserve evidence | refused | `TestPackRefusesItsOwnStore`, `TestPackRefusesAnAliasOfItsStore`, `TestPackRefusesALinkBelowItsStore`, `TestPackNeverOverwrites`, `TestPackLeavesNothingWhenItFails`, `TestPackRemovesAPartialArchive`, `TestPackCleansItsPath`, `TestPackArchivesOnlyAStoreDirectory`, `TestWriteNewRefusesAnExistingFile`, `TestBuiltRunnerEndToEnd` |

### Reporting invariants

Not admission gates: these say what a report carries beside a result.

| Invariant | Authority | Test |
|---|---|---|
| The §14.5 ratio, `aggregate/target` external packages, is reported beside every application comparison, single-target included; zero target or aggregate surface and incomplete aggregate ownership give N/A with the reason, cert-manager `undefined`, class C `not_applicable` | §14.6, "The §14.5 ratio is reported beside a scored comparison but is not its test"; §14.5's N/A cases | `TestRatioBesideEveryApplicationComparison`, `TestRatio` |

Each gate is marked `// gate:` in the code, so that a single-gate bypass
can be applied to a scratch copy and `go test -count=1
./internal/corpusownership/` run against it. The results of such runs are
review evidence for a candidate and are not recorded here.

## Handoff and later evidence

After stages 1 and 2 the owner reads `review.json` and any drafts, decides
each unresolved boundary, archives configurations with `configure`, and
reruns the affected targets and aggregates with `-config` and `-reason`.
Each rerun lists every earlier attempt; each configuration names its
trigger. After admission and comparison, `pack` produces the archive whose
SHA-256 identifies the evidence. A later session reads the same store, so
every later attempt refers to the earlier ones by ID.

## Residual risks

- No test runs real docker, colima or the copy wrapper under the image's
  GNU tools; the tests substitute the executor, and the built runner is
  driven end to end with a fake docker.
- Two runner invocations against one store at once are not locked against
  each other, and could each make an attempt that does not list the other.
  Run one stage at a time.
- The evidence carries absolute host paths: the argv, the session's
  arguments and the binaries. The archive is owner evidence, not canonical
  output.
- The runner archives its own bytes and build information but does not
  require its own build to be `-tools-commit`; the owner builds it with the
  tools, as above.
- §14.5's coverage of each target's packages by its aggregate rests on the
  coverage records; the runner does not re-check it.
- A scopecheck stdout write failure with no warning before it would be
  labelled `refused` rather than `checker_failure`; both are non-verdicts,
  the stderr is kept, and the runner captures stdout in memory, where that
  write does not fail.
- `pack` keeps its archive out of the store by comparing file identity
  (device and inode) after resolving links; on a file system whose inode
  numbers are not stable that comparison would not hold.

## Not decided here

- The registration's anticipated assertions other than external-secrets'
  ruling are not approved assertions. Each needs the owner's decision with
  evidence when collection shows the need.
- Additional module-cache priming, if an aggregate shows a cache gap, is a
  separate owner-run acquisition decision.
- Reporting rates, medians and the per-repository §14.6 boolean are the
  report's, after admission; the runner computes no rate.

## Dispositions under the repair brief of 2026-10-16

These were open questions in this record. They are settled as follows by
the owner-authorised repair brief of 2026-10-16, which instructs the procedure; none is a new
normative decision or an earlier ruling.

- External-secrets may produce aggregate-triggered drafts within the
  existing sixty-one-module ruling of 2026-10-13. The triggering analysis
  stays identified in the draft's `triggered_by`. An aggregate showing reach
  does not establish that a target reaches the same module. The owner still
  archives the draft with `configure` before it is used.
- `ownership_assertions` records the declared rules. Applied rules
  (`classification.applied_rules`) and per-module assertion provenance
  (`modules_decided_by_assertion`) are kept separately, so an unmatched
  declaration and an applied assertion remain distinguishable.
- Single-target ratios implement the existing §14.6 requirement quoted
  under Stage 5; they are reported, not newly decided.
- Configuration pairing is per compared pair, and the manifest is bound
  whole and fixed before stage 1, both as stated above.
