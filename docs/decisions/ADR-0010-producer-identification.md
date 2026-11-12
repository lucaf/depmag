# ADR-0010 — Producer identification in every result

**Status:** Proposed
**Date:** 2026-11-12

Drafted against `03931079cdeb3343fa703ca3734d6d223cf020a0`, `main` when it
was written; every citation below without another pin is read there. This
record proposes. It amends no specification text, Accepted ADR, test,
fixture or recorded output, and accepting it onto `main` as a Proposed record
accepts none of its semantics.

Sources are marked as they are used: *measured* (run in this candidate's
session, with the command given), *inspected* (read in the repository or in
the Go toolchain's source), *deduced*, *relayed* (with its source) and
*proposal*.

## Decision question

Decision 2 of `FIRST-RELEASE-SCOPE.md` requires that outputs identify the
DepMag that produced them, and leaves four design choices open. What is the
field's name and representation, what value does each build route produce,
which commands and formats carry it, does it change `schema_version`, and how
are the existing preservation obligations reconciled with outputs that now
carry it?

## The owner's decision

Quoted verbatim from `docs/implementation/FIRST-RELEASE-SCOPE.md`, lines 654
to 661 at `0393107`, reproducible with
`git show 03931079cdeb3343fa703ca3734d6d223cf020a0:docs/implementation/FIRST-RELEASE-SCOPE.md | sed -n '654,661p'`
(sha256 of those eight lines:
`8363c2dae00d6eddc7795de553f038c24a34b3dea2b00cb078b5566ce7281c92`):

```text
**Decision 2, producer identification: required for `v0.1.0`.** Outputs
must identify the DepMag that produced them. The producer information is
informational and not part of a result's identity: different producer
versions must not, by themselves, make results incomparable. Producer
information also does not establish comparability. This record does not
decide the field's name, whether it
changes `schema_version`, the exact value for an untagged build, or which
formats carry it.
```

**Settled by the owner, and not reopened here:**

- producer identification is required for `v0.1.0`;
- outputs must identify the DepMag that produced them;
- producer information is informational and outside a result's identity;
- different producer versions must not, by themselves, make results
  incomparable;
- producer information does not establish comparability;
- the workstream precedes D61, so that D61's JSON expectations carry the
  field: "It precedes D61 so that the JSON expectations D61's work introduces can"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:947`);
- O8 is independent of the workstream order: "O8's assessment and the owner's later ruling on it proceed independently of"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:958`);
- no version command is required: "A version command is not required by
  decision 2." (`docs/implementation/FIRST-RELEASE-SCOPE.md:1082`).

**Left open by the owner, and proposed below, not decided:** the field's
name; whether it changes `schema_version`; the exact value for an untagged
build; which formats carry it.

This record adds no comparison command and does not reopen D55's ruling, now
in §2.2.2: "The analyzer records the toolchain in each result"
(`spec/depmag_spec.md:218`). The producer is kept apart from two other
versions a result already concerns: the Go toolchain that ran the analysis,
recorded as `effective_context.toolchain`, and the versions of the analysed
modules, recorded on each module record.

## Governing sources

*Inspected* at `0393107`:

- §8.4's envelope, "A document is one envelope and exactly one payload."
  (`spec/depmag_spec.md:2189`), which lists the envelope's members and has
  no producer;
- §8.4's identity, "A result's identity is its `target`, `effective_context`, `matched_packages`,"
  (`spec/depmag_spec.md:2211`), followed by `first_party_modules` and the
  configuration's `digest`;
- §8.4's `schema_version`, which is never a statement of comparability:
  "It says what shape a document has, and never that two results are"
  (`spec/depmag_spec.md:2220`);
- §8.4's null rule, "value is `null`, not omitted"
  (`spec/depmag_spec.md:2226`);
- §8.4's closing sentence, "Nothing else is emitted"
  (`spec/depmag_spec.md:2356`). It closes the lists before it: the envelope,
  the payloads and their records;
- §2.2's list of graph-affecting inputs, which ends with "Go toolchain version"
  (`spec/depmag_spec.md:155`), and §2.2.2's rule over them, "Two results are comparable only when every graph-affecting input above"
  (`spec/depmag_spec.md:212`);
- §7.6, "Target and **effective** build context (§2.2.1) appear in every output format,"
  (`spec/depmag_spec.md:1823`), and principle 25 (`spec/depmag_spec.md:3484`);
- principle 27, "Canonical output contains no machine-local paths."
  (`spec/depmag_spec.md:3498`), and principle 33, "Unknown is preferable to a misleading value."
  (`spec/depmag_spec.md:3507`);
- §14.6's checker, which refuses differing "graph-affecting context inputs (§2.2.2), while a toolchain difference"
  (`spec/depmag_spec.md:3386`) produces a warning;
- §6.1's grammar of three commands and its exit codes, "DepMag issues no verdicts, so it has no failure exit code."
  (`spec/depmag_spec.md:1414`);
- Accepted ADR-0005's checker contract, which names the fields it reads and
  then "Every other field is ignored."
  (`docs/decisions/ADR-0005-corpus-sample-unit.md:714–715`);
- Accepted ADR-0006, which records why a producer matters: results before
  and after it "can have identical §8.4 identity fields while reporting different answers"
  (`docs/decisions/ADR-0006-package-loads-without-pgo.md:186–187`);
- Accepted ADR-0007's C6 and condition D, Accepted ADR-0008's S10, S12 and
  AC7, and Accepted ADR-0009's expectation of the producer field, each read
  under *Preservation obligations* below.

## Forcing constraint

§8.4 is a closed list. Its envelope names its members, and "Nothing else is
emitted" (`spec/depmag_spec.md:2356`) follows. Decision 2 cannot be met by
implementation alone: the envelope must be amended to name the field. And
every byte-exact expectation of a successful result changes when the field is
added, so the field cannot be added without reconciling Accepted ADRs that
pin default output byte for byte.

## Facts and policy

| Kind | Statement |
|---|---|
| Policy, settled | Decision 2, quoted above. |
| Fact, measured | What each locally available build route stamps (*Offline build audit*). |
| Fact, measured | A build of a tagged commit can stamp a pseudo-version instead of the tag, depending on the machine's module cache (F9, T1 below). |
| Fact, inspected | Three in-repository readers refuse a `schema_version` other than 1 and ignore unknown top-level members (*Readers*). |
| Fact, measured | The §14.6 checker at `0393107` reads two documents that differ only in an added `producer` member as comparable, and still refuses equal-producer documents whose context differs (S1–S4). |
| Proposal | The field's name, representation, values, formats, `schema_version` treatment, normative text and reconciliation below. |
| Owner decision still required | Each item under *Owner decisions required*. |

## Offline build audit

### Routes enumerated from the repository

*Inspected* at `0393107`. These are every route by which a DepMag program is
built that the repository's instructions, automation or implementation name:

| Route | Source |
|---|---|
| Checkout build, the documented route | "go build -o depmag ./cmd/depmag" (`README.md:288`); FIRST-RELEASE-SCOPE's proposed distribution is "built by the documented command from a checkout of that tag" |
| Baseline capture builds | `go build -trimpath` from `git archive` output, in `cmd/depmag/testdata/whobaseline/README.md`; from a checkout, in `cmd/depmag/testdata/heuristiccues/README.md` |
| The heuristiccues test's build | `go build -buildvcs=false`, run by `exec.Command` (`cmd/depmag/heuristiccues_test.go:270`) |
| Test binaries | `go test ./...`, run by `make check` and by CI ("- run: make check", `.github/workflows/check.yml:45`); `run()` is called in-process, for example "got := run(inv.Args, &stdout, &stderr)" (`cmd/depmag/whobaseline_test.go:92`) |
| Corpus end-to-end cross build | `go build -o … ./cmd/depmag` for linux/amd64 with cgo off, run by `runCmd` (`internal/corpusownership/e2e_test.go:121`) |
| Installation from the module proxy | `go install …@v0.1.0`, named in FIRST-RELEASE-SCOPE as not advertised |

No build route in the repository passes `-ldflags`, and no DepMag output
carries build information: `debug.ReadBuildInfo` and `debug/buildinfo` are
read only by internal corpus tooling and tests, for example `identityOf`
(`internal/corpusownership/session.go:67`) and the heuristiccues test's log
line.

### Method

*Measured* on 2026-11-12, darwin/arm64, git 2.50.1, offline. Toolchains:
go1.27.1 on `PATH`, and go1.26.3 and go1.26.8 invoked by absolute path from
their existing local installations. No toolchain or module was downloaded.

Each measurement ran in an owned scratch clone of this repository
(`git clone --no-local`, then `git checkout 03931079cdeb3343fa703ca3734d6d223cf020a0`),
never in the repository itself. Its environment:

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-modcacherw \
GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/modcache/ID
```

with a fresh, empty `GOMODCACHE` for each measurement ID unless the row says
otherwise. The build command was run from the stated directory:

```sh
GO build -o SCRATCH/bin/ID ./cmd/depmag            # or the variant the row names
GO version -m SCRATCH/bin/ID                      # read back with the same toolchain
```

Before each build the procedure recorded `git rev-parse HEAD`,
`git describe --tags --always --dirty`, `git tag --points-at HEAD`,
`git rev-parse --is-shallow-repository` and
`git status --porcelain=v1 --untracked-files=all`.

**Scratch tags.** `v0.1.0` was created only in owned scratch clones, as a
lightweight tag (`git tag v0.1.0 0393107…`) and, in a second clone, an
annotated one. The repository itself has no tag (`git tag -l` prints
nothing; `git for-each-ref refs/tags` lists none). A scratch-tagged checkout
build is labelled as such and does not establish the module-proxy route.

### Measurements

All rows: source revision `03931079cdeb3343fa703ca3734d6d223cf020a0` unless
stated, `vcs.revision` equal to the source revision where present, and
`vcs.time=2026-11-12T13:50:04Z` where present.

| ID | Route and checkout state | Toolchain | Flags or env beyond the method | Stamped `mod` version | `vcs.revision` | `vcs.modified` |
|---|---|---|---|---|---|---|
| F1 | Untagged full clone, clean | go1.27.1, go1.26.3, go1.26.8 | — | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| F2 | Scratch-tagged (lightweight) full clone, clean | go1.27.1, go1.26.3, go1.26.8 | — | `v0.1.0` | yes | `false` |
| F2t | as F2 | go1.27.1 | `-trimpath` | `v0.1.0` | yes | `false` |
| F2a | Scratch-tagged (annotated) full clone, clean | go1.27.1 | — | `v0.1.0` | yes | `false` |
| F6 | `git clone --depth 1 --branch v0.1.0` of the annotated scratch clone | go1.27.1 | — | `v0.1.0` | yes | `false` |
| G3 | Linked worktree (`git worktree add --detach … v0.1.0`) of the scratch-tagged clone | go1.27.1 | — | `v0.1.0` | yes | `false` |
| F7 | Scratch-tagged, one tracked file modified | go1.27.1 | — | `v0.1.0+dirty` | yes | `true` |
| T4 | Scratch-tagged, one untracked file only | go1.27.1 | shared module cache | `v0.0.0-20261112135004-03931079cdeb+dirty` | yes | `true` |
| F8 | Scratch-tagged clone plus one empty commit after the tag | go1.27.1 | — | `v0.1.1-0.20261112151218-86b5ffc3cfec` | the new commit | `false` |
| F9a | Untagged clone, built first into a cache | go1.27.1 | one cache for F9a and F9b | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| F9b | The same clone after `git tag v0.1.0`, same cache as F9a | go1.27.1 | as F9a | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| T1 | Scratch-tagged clone, the machine's shared module cache | go1.27.1, go1.26.3, go1.26.8 | shared module cache | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| F3 | Scratch-tagged clone, from `cmd/depmag` | go1.27.1 | `go build -buildvcs=false -o … .` | `(devel)` | absent | absent |
| G5 | Scratch-tagged clone | go1.27.1 | `GOFLAGS="-modcacherw -buildvcs=false"` | `(devel)` | absent | absent |
| G1 | `git archive 0393107 \| tar -x`, no `.git` (the whobaseline capture procedure) | go1.27.1 | with and without `-trimpath` | `(devel)` | absent | absent |
| G2 | `git archive v0.1.0 \| tar -x` of the scratch tag | go1.27.1 | — | `(devel)` | absent | absent |
| G4 | Scratch-tagged clone, `PATH` holding only the toolchain's `bin` (no git) | go1.27.1 | — | `(devel)` | absent | absent |
| F4 | `go test -c -o … ./cmd/depmag`, scratch-tagged clone | go1.27.1, go1.26.3, go1.26.8 | — | `(devel)` | absent | absent |
| R11 | Untagged clone, cross build | go1.27.1 | `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`, shared module cache | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |

Notes on the rows, each *measured* in the same runs:

- The test binary's `path` line reads `github.com/lucaf/depmag/cmd/depmag.test`
  under go1.27.1 and `github.com/lucaf/depmag/cmd/depmag` under go1.26.3 and
  go1.26.8; its `mod` line is `(devel)` under all three.
- G4's procedure log shows "no repository" for that directory because the
  logging helper's own `git` calls also lacked `git`; the directory is the
  scratch-tagged clone, recorded with `git` available in the preceding rows.
  G4 also stamps `CGO_ENABLED=0`, since no C compiler was on that `PATH`.
- T4 and T1 used the shared module cache, which is why T4 carries the
  pseudo-version (see F9); F7 shows the tag-based form in a fresh cache.
- *Prototype P1, scratch only, not repository code:* a test file added to a
  scratch clone of the scratch-tagged commit printed `debug.ReadBuildInfo()`
  from inside `go test -count=1 -run TestZZPrototypeBuildInfo -v ./cmd/depmag`.
  Under go1.27.1 and go1.26.3: `ok=true`, `Main.Version="(devel)"`, no `vcs.*`
  setting. So the build information a running test sees is `(devel)` with no
  revision, on the scratch-tagged commit as on any other.

### Source inspection

*Inspected* in go1.27.1's source, `$(go env GOROOT)/src`:

- `cmd/go/internal/load/pkg.go`, around line 2643: the main module's version
  is taken from `repo.Stat(ctx, st.Revision)` on the local repository, with
  `+dirty` appended when the VCS status reports uncommitted changes; where no
  version is found, `Main.Version` stays `(devel)`.
- `cmd/go/internal/modfetch/cache.go`, line 486: a revision lookup falls back to
  `readDiskStatByHash`, which takes a pseudo-version already cached under
  `GOMODCACHE` for the same 12-hex commit prefix ("A given commit hash may map
  to more than one pseudo-version"). This is the mechanism F9b and T1 show.
- `runtime/debug/mod.go`: "The information is available only in binaries
  built with module support." So `debug.ReadBuildInfo` can return no build
  information at all. No measured route produced that case.

*Inspected* in the machine's shared module cache, read only:
`cache/download/github.com/lucaf/depmag/@v/` holds
`v0.0.0-20261112135004-03931079cdeb.info`, written at 14:51 local time on
2026-11-12, before this audit's first build, and a `v0.1.0.info` dated
2026-11-06 naming `df3072068666a4fdd046810b773bdc0e9e6a1cfb`, the commit
"Propose the first public release's scope and versioning". The origin of
neither entry was established. `TestBuiltRunnerEndToEnd` builds a throwaway
module also named `github.com/lucaf/depmag` from fresh temporary commits,
building it with `runCmd` (`internal/corpusownership/e2e_test.go:121`),
which can add entries under
that path but not one for a real commit's hash. The `v0.1.0.info` entry is
not evidence that any tag was published, and neither entry is used for
anything here. FIRST-RELEASE-SCOPE already keeps that cache
out of resolving the identifier: "The shared local module cache is"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:51`) not used for it.

### Deductions

- *Deduced from F1.* The conditional statement in FIRST-RELEASE-SCOPE's
  original proposal, that a build stamping `(devel)` carries build
  information, whose sentence begins "A build reporting"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:182`), does not describe a
  current checkout build: a clean, untagged checkout build stamps a
  pseudo-version on all three toolchains. `(devel)` is what a build stamps
  when it recorded no VCS state (F3, G1, G2, G4, G5, F4).
- *Deduced from F9b and T1.* `Main.Version` is not a reliable release
  identifier on a developer machine: the same tagged, clean commit stamps
  `v0.1.0` in a fresh cache and a pseudo-version in a cache that already saw
  the commit untagged. `vcs.revision` and `vcs.modified` were the same in
  both. FIRST-RELEASE-SCOPE's stage A requires a fresh environment with "its
  own isolated `GOPATH`, module cache and build cache"; by F2, F2t, F2a, F6
  and G3, a clean checkout of a tag built there stamps the tag. Conversely,
  by F9, any VCS-stamped build of the release commit on a machine before the
  tag exists makes a later build of the tag on that machine, with the same
  module cache, stamp the pseudo-version.
- *Deduced from G1 and G2.* A source tree without `.git`, such as an
  archive of the tag, stamps `(devel)`: the release's own source, built
  without its repository, does not name the release.
- *Deduced from F4 and P1.* Every in-process test sees `(devel)` and no
  revision, so a producer read from the running binary does not change
  between commits in tests.

### Unmeasured routes

| Route | Missing prerequisite |
|---|---|
| `go install github.com/lucaf/depmag/cmd/depmag@v0.1.0` from the module proxy | Network access and a published tag; neither is authorized. A scratch-tagged checkout build does not establish this route. |
| A forge-generated source archive of a tag | Network access and a published tag. G2 is a local `git archive`, not a forge download. |
| Linux and WSL hosts | Neither host is available to this session. |
| Toolchains other than go1.26.3, go1.26.8 and go1.27.1 | Not installed locally. |
| A binary with no build information (`ReadBuildInfo` not ok) | No repository route produces one; the case is known only from source inspection. |

### Relayed

None of the values above is relayed. The repository's earlier statements on
what builds stamp (FIRST-RELEASE-SCOPE's conditional, and its *Verification
gaps* line "What an untagged build stamps is not measured"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:1020`)) are superseded as facts by
the measurements here, not by any record's authority.

## Readers of the documents

*Inspected* at `0393107`:

- `internal/scopecheck` refuses another version, "const schemaVersion = 1"
  (`internal/scopecheck/compare.go:18`), and decodes with the standard
  decoder, which ignores members it does not name.
- `internal/corpusownership` refuses another version, "schema_version is not 1"
  (`internal/corpusownership/document.go:123`), ignores unknown top-level
  members, and refuses an unknown member of `effective_context`: its
  `contextKeys` (`internal/corpusownership/document.go:74`) is the full key
  set.
- `internal/corpusreport` refuses another version, "schema_version is %d, not 1"
  (`internal/corpusreport/evidence.go:581`), and its key-spelling check for a
  document allows unknown keys: `unknownAllowed` is true in its call of
  `exactKeysOf` (`internal/corpusreport/evidence.go:340`).
- ADR-0005's checker contract already says every field it does not name is
  ignored.

*Measured* with the checker built from `0393107` (`go build -o SCRATCH/scopecheck ./internal/scopecheck`)
on two `surface --json --cgo=0 ./cmd/app` documents of
`internal/collect/testdata/edgeremoval`, one with `--goos=linux --goarch=amd64`
and one with `--goos=darwin --goarch=arm64`, written by a binary built from
the same commit; a `producer` member was then inserted after
`schema_version` by a scratch script. Each exit status was read from an
unpiped run:

| ID | Documents | Exit | Output |
|---|---|---|---|
| S1 | linux, no producer, against itself | 0 | `verdict unchanged` |
| S2 | linux with `{v0.1.0, 0393107…, false}` against linux with `{(devel), null, null}` | 0 | `verdict unchanged`; no line names the producer |
| S3 | linux and darwin, both with `{v0.1.0, 0393107…, false}` | 2 | "the two documents' effective_context differ in goarch, goos" |
| S4 | linux and darwin, no producer (control) | 2 | the same refusal |

So the checker already satisfies decision 2 for an added top-level member;
what is proposed below is coverage that keeps it so.

## Decision (proposal)

### P-A. Name and representation

The envelope gains one member, `producer`, an object with exactly three
members in this order:

```json
"producer": {
  "version": "v0.1.0",
  "revision": "03931079cdeb3343fa703ca3734d6d223cf020a0",
  "modified": false
}
```

- `version`: the main module's version as the build stamped it
  (`debug.BuildInfo.Main.Version`), verbatim, `(devel)` included; `null`
  where the build information is unavailable or the stamp is empty.
- `revision`: the build's `vcs.revision` setting, verbatim; `null` where the
  build recorded none.
- `modified`: the build's `vcs.modified` setting as a boolean; `null` where
  the build recorded none.

The object is always present; its members are `null`, not omitted, where
there is no value, under §8.4's existing rule. It carries no path: not
`BuildInfo.Path`, not module directories and not build settings such as
`-ldflags`, which could hold a machine-local path (principle 27). It is not
the build toolchain's `GoVersion` and not `effective_context.toolchain`.

*Why an object, and why the revision.* By F9b and T1 the stamped version of
a tagged commit can be a pseudo-version, while the revision and the modified
flag were exact on every route that recorded VCS state. A reader who needs
to know which source produced a result checks `revision`; `version` says
what the build reported, which is what decision 2 asks to be identified,
and is not relied on to prove which release was built.

*Why verbatim.* The program does not interpret the stamp, as it does not
interpret the toolchain it records. `(devel)` is the Go command's own
statement that the build recorded no version, so it is not a misleading
value under principle 33. The alternative of mapping it to `null` is listed
for the owner (*Owner decisions required*, OC3).

*Position.* Second in the envelope, after `schema_version`, so every
document carries it at one place and a reader can find the producer before
the result.

### P-B. Values, route by route

From the measurements, with the proposal's mapping applied:

| Build | `version` | `revision` | `modified` | Rows |
|---|---|---|---|---|
| Release: clean checkout of the tag, fresh module cache | `"v0.1.0"` | the tag's commit | `false` | F2, F2t, F2a, F6, G3 |
| Release commit, module cache that already saw it untagged | the pseudo-version | the tag's commit | `false` | F9b, T1 |
| Clean untagged checkout | `"v0.0.0-<time>-<12 hex>"`, or `"v0.1.1-0.<time>-<12 hex>"` after a tag | the commit | `false` | F1, F8, R11 |
| Tracked change or untracked file | the above with `+dirty` | the commit | `true` | F7, T4 |
| No VCS state: `-buildvcs=false`, a tree without `.git`, no `git` on `PATH`, a test binary | `"(devel)"` | `null` | `null` | F3, G5, G1, G2, G4, F4, P1 |
| No build information | `null` | `null` | `null` | none; source inspection only |
| `go install …@v0.1.0` from the proxy | unmeasured | unmeasured | unmeasured | — |

### P-C. Which commands and formats carry it

- **Every successful result, in both formats.** The `surface`, `impact` and
  `who` documents carry it through the envelope, so both `who` shapes and
  every flag combination do. Every successful screen of the three commands
  carries one line, indented, directly below the title line:

  ```text
  DepMag who — corp.example/auth
    produced by depmag v0.1.0, revision 03931079cdeb3343fa703ca3734d6d223cf020a0

  Target
  ```

  `, modified` is appended where `modified` is true; the revision clause is
  left out where `revision` is null; `version` prints as stamped, and as
  `(no version recorded)` where it is null. Below the title and indented, the
  line is not a heading, so the heading-order checks,
  `nonExternalHeadings` (`internal/report/who_test.go:198`) and
  `whoNonExternalHeadings` (`cmd/depmag/main_test.go:751`), are
  unaffected, and it is not inside the *Build context* block, which holds
  §2.2's inputs.
- **Not carried:** the standard error of a run that exits 2, usage text, and
  `-h`. A run that exits 2 has no result and, with `--json`, writes no
  document (§8.4).
- **No new command or flag.** §6.1 is unchanged; `depmag --version` stays
  "is a flag, not a command" (`cmd/depmag/main.go:78`).

The narrower alternative, documents only, is listed as OC4. It leaves
screens without a producer, which decision 2's "Outputs must identify the
DepMag that produced them" does not obviously permit; the owner left "which
formats carry it" open, so it remains the owner's choice.

### P-D. `schema_version` stays 1

- The three in-repository readers refuse any other version and ignore an
  unknown top-level member, so version 1 with an added member is read by all
  of them unchanged (*Readers*, S2); version 2 would make each refuse every
  new document until changed, and would need ADR-0005's "which must be 1"
  amended.
- ADR-0008's S10 kept version 1 while `--all-paths` added members, so an
  added member under version 1 has precedent.
- A version-1 document may lack `producer`: every document written before
  the change, the committed baselines among them. No reader requires it.
  That is the cost of this choice, and it is stated, not hidden: version 1
  then names two envelope shapes, one with and one without `producer`.

### P-E. Outside identity and comparability

The proposed §8.4 text states it at the field's definition: `producer` is not
part of a result's identity, a difference in it does not by itself make two
results incomparable, and equality in it does not make them comparable.
§2.2.2 is not amended. Its rule is over §2.2's graph-affecting inputs, of
which the producer is not one, and D55's assignment of the toolchain warning
to whoever holds two results is untouched.

### P-F. How tests hold the producer value fixed

- **The program reads its own build information once,** in `cmd/depmag`, and
  passes the value to the renderers as an explicit parameter. Renderers do
  not read build information.
- **Renderer tests pass explicit values** (`internal/report`): released,
  pseudo-version, dirty, `(devel)` and unavailable. These are inputs to a
  function, not a claim about how the test binary was built.
- **In-process tests** (`run()`) see the test binary's real build
  information. By F4 and P1 that is `(devel)` with no revision on every
  commit, so unrelated commits do not change it.
- **Byte-exact tests do not hard-code the value.** They read it
  independently, `debug.ReadBuildInfo` for `run()` and
  `debug/buildinfo.ReadFile` for a built child, and put it into the
  expectation, as the toolchain version already is. If a later toolchain
  stamped test binaries, the expectations would follow without edits.
- **No stamping in tests.** No `-ldflags -X`, no test hook that overrides a
  built binary's own value, and no fabricated release version on any built
  program. Normal builds keep exactly what the Go command stamped.

## Proposed normative text

The block below is the proposal's only normative text. Line numbers in its
*Current* excerpts are at `0393107`. It is extracted and hashed with:

```sh
sed -n '/^<!-- BEGIN ADR-0010 PROPOSED TEXT -->$/,/^<!-- END ADR-0010 PROPOSED TEXT -->$/p' \
  docs/decisions/ADR-0010-producer-identification.md | shasum -a 256
```

<!-- BEGIN ADR-0010 PROPOSED TEXT -->

**N1. §8.4, the envelope's members.**

*Current*, from the paragraph at line 2189: "The envelope carries what every
result carries: `schema_version`, `target`, `effective_context` (§2.2.1,
§7.6), ..."

*Proposed*: "The envelope carries what every result carries:
`schema_version`, `producer` (below), `target`, `effective_context` (§2.2.1,
§7.6), ..." The rest of the sentence is unchanged.

**N2. §8.4, a new paragraph directly after the paragraph that ends "and
never that two results are comparable." (line 2221).**

*Proposed*:

`producer` names the DepMag build that wrote the document, as the Go
toolchain stamped it into that build: `version`, the main module's version
as stamped, `(devel)` included; `revision`, the commit the build recorded;
and `modified`, whether the build recorded uncommitted changes. `version`
and `revision` are strings and `modified` a boolean, each `null` where the
build recorded none. The stamp says how the program was built; it does not
prove which release was built. `producer` is informational. It is not part
of a result's identity: different producer versions do not, by themselves,
make two results incomparable, and equal producer information does not make
them comparable. It is neither `effective_context.toolchain`, the Go
toolchain that ran the analysis, nor the version of an analysed module.

**N3. §7.6, appended to its paragraph (lines 1823–1825).**

*Proposed*: "Every result also names the DepMag build that produced it, in
both formats: the document's `producer` (§8.4), and one line on the screen.
The producer is not part of a result's scope or identity."

**Not amended, and why.**

- §8.4's "Nothing else is emitted" (line 2356): it closes the lists, and N1
  puts `producer` in the envelope's list.
- §8.4's null rule (line 2226): `producer` is always present and its members
  are `null`, not omitted, under the rule as it stands.
- §2.2, §2.2.2 and principle 25: the producer is not a graph-affecting
  input, and nothing in them is changed.
- §6.1: no command or flag is added.
- §11: no row is proposed.

<!-- END ADR-0010 PROPOSED TEXT -->

Hash of the block, by the command above, on the committed file:
`35ddb3ba5db28ea2bd67064b69ceb06bc5204cacf74877790ed4000637f6571d`.

*Line count.* N1 to N3 add text to the specification. At adoption the owner
either joins each addition onto existing lines so that no line moves, as the
D55 clarification did (`84af988`), or rebases the enforced records'
specification citations below the insertion in the same change, as
ADR-0009's adoption did. `internal/docs`'s citation check fails on drift
either way.

## Preservation obligations

For each: what it protects, what the producer changes, and the proposed
reconciliation. None is weakened, and no changed byte is called unchanged.
Historical captures keep their bytes and their provenance.

### ADR-0007, "C6. Defaults unchanged."

*Inspected.* "**C6. Defaults unchanged.** Without `--packages` and without"
(`docs/decisions/ADR-0007-who-packages.md:481`), continuing
"`--all-paths`, every screen and document is byte-identical to `3c0f22a`'s."
(`docs/decisions/ADR-0007-who-packages.md:482`).

- *Protects:* that `--packages`, and since ADR-0008 `--all-paths`, change
  nothing in default `who` output.
- *What the producer changes:* every default `who` document gains the
  `producer` member and every default `who` screen gains the producer line,
  so neither is byte-identical to `3c0f22a`'s. C6 is then literally false.
- *Reconciliation, an owner authority change:* amend C6 at this record's
  adoption, in the form ADR-0008 used, "*Amended at ADR-0008's adoption*",
  with the accepted wording kept as historical. Proposed wording: "Without
  `--packages` and without `--all-paths`, every screen and document is
  byte-identical to `3c0f22a`'s, except for the producer identification
  ADR-0010 adds to every result: the document's `producer` member and the
  screen's producer line, where ADR-0010 places them. Nothing else differs."
- *Unaffected:* C1/J1's "`who --json --packages` writes the same canonical
  document as `who --json`, byte for byte", and the non-external cases'
  with-and-without-flag comparisons, since both sides carry the same
  producer.
- *Route:* the owner edits Accepted ADR-0007 in the adoption change. Not
  done in this candidate.

### ADR-0008, "S12. Defaults unchanged.", with S10 and AC7

*Inspected.* "**S12. Defaults unchanged.** Without `--all-paths`, every screen and"
(`docs/decisions/ADR-0008-who-all-paths.md:554`), ending "document is
unchanged, byte for byte." S10 says the same of documents, "**S10. JSON.** `schema_version` stays 1 and default documents keep their"
(`docs/decisions/ADR-0008-who-all-paths.md:537`) bytes. AC7 requires that
`TestWhoDefaultOutputMatchesTheBaseline` "passes with its expected files untouched"
(`docs/decisions/ADR-0008-who-all-paths.md:1508–1509`), with the
comparison the baseline's, "with the toolchain version substituted as"
(`docs/decisions/ADR-0008-who-all-paths.md:1549`) the README describes.

- *Protects:* that `--all-paths` changes nothing in default output, and AC7's
  pin of two sole-owner cases.
- *What the producer changes:* default screens and documents, as under C6.
  AC7's expected files stay untouched under this proposal; its comparison
  gains one declared insertion beside the toolchain substitution.
- *Reconciliation, an owner authority change:* annotate S10, S12 and AC7 at
  this record's adoption with the same exception as C6, and AC7's comparison
  with "and the producer inserted as ADR-0010 describes". S10's "`schema_version`
  stays 1" is unchanged, and agrees with P-D.
- *Route:* the owner edits Accepted ADR-0008 in the adoption change. Not
  done in this candidate.

### Condition D's byte-for-byte baseline

*Inspected.* The governing source is ADR-0007's *Owner acceptance*,
*Implementation acceptance conditions*, condition D, which asks for an
"executable comparison that detects an unintended change to default"
(`docs/decisions/ADR-0007-who-packages.md:107–111`) output, from
independently obtained baseline output or another concrete mechanism, and
adds that expected output generated only by the new implementation is not
baseline evidence. Condition D does not itself require bytes or JSON. The byte-for-byte
comparison, JSON included, is the mechanism the implementation chose under
it, "`internal/collect/testdata` and compares exit status, stdout and stderr byte"
(`cmd/depmag/testdata/whobaseline/README.md:5`) for byte, implemented as
`TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag/whobaseline_test.go:33`).
FIRST-RELEASE-SCOPE's workstream 4 names it in the same way.

- *Protects:* detection of any unintended change to default `who` output,
  from bytes no build under test produced.
- *What the producer changes:* 17 of the 18 cases exit 0, and each gains the
  producer in its document and, under P-C, in its screen. Case 08 exits 2 in
  both formats, writes only standard error, and does not change.
- *Reconciliation, no authority change:* keep the mechanism and the files. The
  test still compares the whole of the program's stdout and stderr byte for
  byte. On the expected side, after the existing `{{GOVERSION}}` substitution,
  it inserts the producer once: the member directly after the document's
  `"schema_version": 1,` line, or the line directly after the screen's
  title. The value is read from the test binary's own build information by
  the test, not by the renderer. The insertion refuses a capture that already
  carries a producer, or that does not open as expected. Every other byte is
  the `46452cc` capture. Condition D is still met: the comparison still
  detects an unintended change, the baseline is still independent, and the
  inserted bytes are fixed by this record's text and an independent read,
  not by the implementation under test.
- *Prototype P2, scratch only, not repository code, JSON only:* in a scratch
  clone of `0393107`, a prototype emitting the `producer` member and a
  prototype insertion in this test. With all 36 expected files untouched
  (`git status` empty under `cmd/depmag/testdata`):
  - with the insertion, `go test -count=1 -run TestWhoDefaultOutputMatchesTheBaseline ./cmd/depmag`
    exits 0;
  - without the insertion, as a control, it exits 1, with 17 failing JSON
    cases;
  - three mutants of the prototype each exit 1 with 17 failing JSON cases:
    the member placed after `target`; an unrelated change,
    `ownerless_external_packages` plus one; and `version` taken from the
    build toolchain's `GoVersion`.

  P2 establishes that a declared insertion leaves the comparison able to
  catch those three changes, with the captures unedited. It does not cover
  the screen line, and it is not an implementation.

### The who-baseline captures and their provenance

*Inspected.* The expected bytes come from a binary built from `46452cc`,
"They were printed by a" (`cmd/depmag/testdata/whobaseline/README.md:8`);
nothing else is substituted, "Nothing else is substituted, and the"
(`cmd/depmag/testdata/whobaseline/README.md:34`); and an expected file is not
edited to agree with a newer build, "Do not edit an expected file to agree with a newer"
(`cmd/depmag/testdata/whobaseline/README.md:71`).

- *Reconciliation:* the 36 files and `cases.json` are not edited or
  regenerated, and the README's capture and measurement sections are kept as
  written. "Nothing else is substituted" stops being true of the test, so the
  implementation appends a dated section to the README describing the
  insertion and the reason, instead of rewriting the old text. This is a
  change to test documentation, not to authority.

### ADR-0009 and the heuristiccues recordings A2, B2 and C2

*Inspected.* ADR-0009's *Implementation notes* say the producer "field would change the recorded documents A2, B2 and C2"
(`docs/decisions/ADR-0009-no-heuristic-suggestion.md:1029`), and continue "of `heuristiccues`, and the `who` baseline's, so those files would be updated"
(`docs/decisions/ADR-0009-no-heuristic-suggestion.md:1030`) deliberately in
this workstream. ADR-0009's own adoption note says "The rest of this record was written while it was `Proposed`, and reads"
(`docs/decisions/ADR-0009-no-heuristic-suggestion.md:59`) accordingly: the
adopted text is its amendments A to D, so the sentence is a forecast, not a
requirement. The recordings come from `7b933f7`, "The bytes were printed by a binary built from"
(`cmd/depmag/testdata/heuristiccues/README.md:31`), and the README permits a
deliberate change, "or a deliberate one, which changes the file in the commit that makes it and"
(`cmd/depmag/testdata/heuristiccues/README.md:95`) says why.

- *Protects:* the whole output of a real built program, child-process
  streams included, on the fixture whose cues ADR-0009 concerns.
- *What the producer changes:* the three documents A2, B2 and C2 gain the
  member, and, under P-C, the seven screens gain the line. The test builds
  its program with `-buildvcs=false`, so by F3 the value is `(devel)`, `null`,
  `null`. The test already reads that program's build information
  (`buildinfo.ReadFile(bin)`, `cmd/depmag/heuristiccues_test.go:112`).
- *Reconciliation, recommended (H1):* the same declared insertion as the
  who baseline, with the value read by `buildinfo.ReadFile` from the built
  child. The ten recorded files stay as captured, and the README's
  provenance stays true. This departs from ADR-0009's forecast, and the
  owner may annotate ADR-0009 at adoption to say so (OC6).
- *Alternative (H2):* update the ten files deliberately, as the README
  permits, with a new capture record. The files would then be captured from
  the implementation under test, mixing two provenances in one directory.

### Other affected expectations found at source

*Inspected* at `0393107`; each is a hand-written expectation, updated for
the stated reason at implementation:

- `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload`'s "envelopeKeys := []string{"
  (`internal/report/document_test.go:242`), the closed top-level key set,
  gains `producer`.
- `TestEveryListIsEmittedAndEveryFieldIsPresent`
  (`internal/report/document_test.go:283`) gains the producer's exact key
  set.
- *Unaffected, by inspection:* the heading-order lists, under P-C's
  placement; `README.md`'s marked quotations, whose excerpts do not include
  the title or scope lines; `cmd/depmag/json_test.go`, which checks presence
  and absence of other keys; the toolchain check's
  `analysed with` (`internal/report/contextidentity_test.go:266`); the
  three readers, which ignore an unknown top-level member; `internal/corpusreport`'s
  `TestDocumentFieldNamesAreTheSpecifications`, which lists only fields the
  report reads.
- *Not in the repository:* corpus collection evidence kept outside the tree
  holds version-1 documents with no producer. Nothing proposed here rewrites
  it, and since no reader requires `producer`, it stays readable. It was not
  inspected for this record.

## Fixtures and coverage

### Existing, reused

- the who baseline (`cmd/depmag/testdata/whobaseline`, 36 invocations of
  `run()`) and heuristiccues (10 invocations of a built child);
- `internal/report`'s render matrix, whose `documents()`, `impactDocuments()`
  and `whoDocuments()` encode every command's documents, with the "every
  result" pattern the toolchain check uses;
- `internal/scopecheck`'s tests, which already refuse a document by editing
  one field ("another schema version", `edit(...)`) and compare fixture
  documents;
- `cmd/depmag/json_test.go`'s success and exit-2 cases.

No new fixture tree is needed, and no registration in `printedTargets`,
`impactTargets` or `fixtureTargets` is proposed.

### Proposed, planned and not implemented

1. **The mapping.** A table test of the build-information mapping, one row
   per audit case: `v0.1.0` with a revision and `false`; an untagged
   pseudo-version; a post-tag pseudo-version; `+dirty` with `true`;
   `(devel)` with no `vcs.*`; an empty `Main.Version`; no build information;
   and a revision without `vcs.modified`. One row has a `GoVersion` unlike
   `Main.Version`, so a mapping that reads the build toolchain fails.
2. **Different producers alone change nothing else.** In `internal/report`,
   one `collect.Result` rendered with two different producers: the two
   documents are byte-identical once the `producer` member is removed, their
   identity fields are byte-identical, and the two screens differ only in
   the producer line. In `internal/scopecheck`, S2 as a test: documents that
   differ only in `producer` give exit 0 and `unchanged`, and no output line
   names the producer.
3. **Equal producers make nothing comparable.** In `internal/scopecheck`,
   documents with equal `producer` and differing GOOS give exit 2 (S3 as a
   test). With equal `producer` and differing `effective_context.toolchain`
   the toolchain warning is still printed. With equal `producer` and
   differing configuration digests, the refusal still holds.
4. **The field and value appear where intended.** Every document of the
   render matrix carries `producer` second, with exactly its three members,
   equal to the injected value; every screen carries exactly one producer
   line, directly below its title, equal to it; no exit-2 run of
   `json_test.go`'s cases writes a producer to stderr. Through the binary,
   heuristiccues compares against `buildinfo.ReadFile`'s value, and the who
   baseline against the test binary's own.
5. **Controlled value.** The who-baseline and heuristiccues insertions, with
   their refusals of a capture that already has a producer or opens
   differently. The renderers take the producer as a parameter, so no
   `internal/report` expectation depends on how its test binary was built.

*Optional:* a built child run under a second toolchain on `PATH`, showing
`producer` unchanged while `effective_context.toolchain` changes. The
heuristiccues README already records multi-toolchain runs of its captures.

## Alternatives considered

### Name

- **`producer`** (proposed): decision 2's own word.
- **`depmag_version`** or **`version`**: a bare version invites reading it
  as `schema_version`'s sibling, and leaves no place for the revision.
- **Inside `effective_context`:** not proposed. §2.2's list is the
  graph-affecting inputs that make identity, and `internal/corpusownership`
  refuses an unknown `effective_context` key.

### Representation

- **Object of `version`, `revision`, `modified`** (proposed).
- **One string, such as `"depmag v0.1.0"`:** shorter, and loses the revision,
  which by F9b is the reliable part.
- **The whole build information, settings included:** more than decision 2
  asks for, and some settings can carry machine-local paths.
- **Adding the build toolchain (`GoVersion`):** not proposed; it is a third
  Go version beside the analysis toolchain and the declared one, and makes
  the distinction this record keeps harder to read.

### `(devel)`

- **Verbatim** (proposed).
- **`null`:** treats "no version recorded" as no value. Consumers would not
  need to know Go's placeholder, and could no longer tell it from a binary
  with no build information.

### Formats

- **Every successful result, both formats** (proposed).
- **Documents only:** fewer changed expectations; screens would not identify
  their producer.
- **A new *Producer* heading block:** clearer, and it changes the heading
  lists that hold the `not_third_party` screen's shape.

### `schema_version`

- **Stay at 1** (proposed).
- **Go to 2:** states the new shape, and makes all three in-repository
  readers refuse new documents, so it needs ADR-0005 amended and every
  reader changed in the same release.

### Reconciling baselines

- **Declared insertion, files untouched** (proposed).
- **Regenerate the files:** rejected by the brief and by FIRST-RELEASE-SCOPE:
  "Golden files are not regenerated wholesale."
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:439`).
- **Strip `producer` from the program's output before comparing:** it alters
  the output under test, which both READMEs say is never done, and leaves
  the producer bytes unchecked.

## Consequences

### Positive

- Every result names its producer, and a reader can check the revision.
- The readers, ADR-0005's checker contract and §2.2.2 are unchanged.
- The historical captures stay historical.

### Negative / tradeoffs

- `version` reports what the build stamped. By F9b it can be a
  pseudo-version for a clean build of a tag, and by G1 and G2 `(devel)` for
  the tag's own source built without its repository. The release notes need
  to say so, and to name the revision as the reliable part.
- Version 1 covers documents with and without `producer`.
- Two Accepted ADRs need annotation at adoption.
- Every byte-exact expectation of a successful result gains one insertion
  step.

### Compatibility / migration

A consumer that ignores unknown members reads new documents unchanged. A
consumer that requires a fixed key set, as this repository's own key-set
tests do, sees one more member.

## Specification impact

- §8.4: N1 and N2.
- §7.6: N3.
- Checked for consistency and not amended: §2.2, §2.2.2, §6.1, §8.4's
  "Nothing else is emitted" and its null rule, §11, §14.6, principles 25,
  27 and 33.

## Owner decisions required

Recommendations are marked; none of them is decided by this record.

- **OC1. Name:** `producer` (recommended).
- **OC2. Representation:** the three-member object (recommended), or one of
  the alternatives.
- **OC3. The untagged and no-VCS values:** stamped values verbatim, so an
  untagged build reports its pseudo-version and a build with no VCS state
  `(devel)` (recommended), or `(devel)` as `null`, in which case N2's
  "`(devel)` included" changes with it.
- **OC4. Formats:** every successful result in both formats (recommended),
  or documents only. And whether exit-2 diagnostics stay without it
  (recommended).
- **OC5. `schema_version`:** stays 1 (recommended).
- **OC6. Reconciliation:** the declared insertion for the who baseline and,
  as H1, for heuristiccues (recommended), or H2 for heuristiccues; and
  whether ADR-0009 is annotated.
- **OC7. Authority amendments:** the C6 wording, and the S10, S12 and AC7
  annotations, at adoption, as one change with N1 to N3 and this record's
  status.
- **OC8. Line count:** joined lines or rebased citations.
- **OC9. The text:** N1 to N3 as proposed, or as the owner revises them.

## Implementation and adoption dependencies

1. **Recording this Proposed record.** Through `ai-governance/scripts/accept.sh`
   with this candidate's branch and full tip SHA, once no blocking review
   finding is open. That accepts no semantics.
2. **The semantic decision.** The owner's choices above, then one change on
   `main`: this record's status set to Accepted with a dated adoption note;
   N1 to N3 applied to `spec/depmag_spec.md`; ADR-0007's C6 and ADR-0008's
   S10, S12 and AC7 annotated; optionally ADR-0009 annotated; the enforced
   records' citations handled as OC8 chooses.
3. **Implementation,** on a fresh candidate from that `main`:
   - `cmd/depmag` reads its build information once and passes it to the
     renderers; the envelope and each screen carry it;
   - the coverage under *Proposed*, items 1 to 5;
   - the who-baseline and heuristiccues insertions, with a dated section
     appended to each README;
   - the two key-set tests extended.

   No fixture registration, no dependency and no module-file change is
   needed.
4. **Then D61,** whose JSON expectations carry the producer, as the owner
   ordered.
5. **The release notes,** later: what `producer` reports, that `revision`
   is the reliable part, and that a tag's commit can stamp a pseudo-version
   on a machine whose module cache already holds it.

Implementation begins only after the owner explicitly accepts the semantic
decision. O8 proceeds independently.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.
