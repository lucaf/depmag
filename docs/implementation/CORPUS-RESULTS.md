# Corpus results (§14)

**This record has left active work.** Its existing citations are read at
`cb7d4ca9b63eecfcd250a5a71e95da65748d02cc`, tagged `archive/records-cb7d4ca`;
one that names another commit is read at that commit. None is checked or
rebased after that tag.

**Status: generated from the owner's archived collection, offline; not a
continuation decision.** Every calculated result and every numerical
conclusion in this record is in a generated block, delimited
`<!-- generated: NAME -->` … `<!-- end: NAME -->`, produced by one
command, `internal/corpusreport`, from one archive verified by its SHA-256
and from the committed manifest. `make check` regenerates every block and
every derived table from the committed base tables and compares the
committed rendering byte for byte (*Reproduction*). The text between the
blocks is authored: it names the method and its sources and interprets, and
it states no figure of its own. Regeneration verifies the rendering of the
generated figures; it verifies nothing about the meaning of this prose,
which the reviews read for factual accuracy
(`docs/implementation/CORPUS-REPORT-PLAN.md:#`, "Regeneration is never
claimed to verify the meaning of English prose"). Whether to continue is
the owner's decision under §14.6; this record reports the measurements that
decision reads and names the ones it lacks.

The verification boundary is the one the plan fixes: what the command
reads, validates, calculates and generates, and what remains manual or
relayed (`docs/implementation/CORPUS-REPORT-PLAN.md:#`, "The verified
surface is exactly this list"). It does not claim exhaustive verification
and it does not limit what a reviewer may find.

## Evidence

The archive is `ownership-20261016T164700Z.tar.gz`, the member `runs/` of
the owner's collection directory as `CORPUS-COLLECTION.md` names it
(`COLLECT_ROOT`), relayed by the owner's brief of 2026-10-16 with its
expected SHA-256, the tools commit
`09bfd0ffa32431d9c381cb6374277794c3d75a56`, and the admission and comparison
session names. Each relayed identity is checked by the command against the
archive's bytes; the digests below are computed from those bytes, not
measured by hand. Archived evidence is named throughout by the archive's
name, its SHA-256 and the archive-relative member path; no machine-local
path enters this record or the tables.

<!-- generated: evidence -->
| Item | Value | How it was measured |
|---|---|---|
| Archive SHA-256 | `0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4` | the command's digest of the bytes it read; `archive.tsv` |
| Manifest SHA-256 | `0330947b02c2c31887f10ef6af53933b309b1f63461e071159e53ff0622c1c78` | the committed `internal/corpusownership/manifest.json`; every archived session's copy hashes to it (`sessions.tsv`, `manifest_ok`) |
| Runner digests | `1ca18c75cad95883195a4e5c6e6f22c5de3b053a2953e50ece180b29a6843b02` | computed from `runner.bin` in every session, 32 sessions; `tools.tsv` |
| depmag digests | `720a629707dbe6811bd5859c74fee8c080878e39a537796eadac37e90d9829b0` | computed from `tools/depmag` in every session that archives one, 19 sessions; `tools.tsv` |
| scopecheck digests | `451c09285f57b99389a8125d78f5bc7046e6ec1cacefca8f1937bbe71a5d2b13` | computed from `tools/scopecheck` in every session that archives one, 1 session; `tools.tsv` |
| Admission session | 20261016T164124Z-admit-86858 | the archive's `admit` sessions, `sessions.tsv` |
| Comparison session | 20261016T164347Z-compare-87421 | the archive's `compare` sessions, `sessions.tsv` |
| Sessions | 32: 10 collect, 9 aggregate, 2 review, 9 configure, 1 admit, 1 compare | `sessions.tsv` |
| Findings | 0 | `findings.tsv` |
<!-- end: evidence -->

**Manual observation, made at the repair of 254b408 and not used in any
figure.** These are facts about this archive, measured by hand, and not
guarantees about every input the command might accept. The method, which a
reader can repeat: after `shasum -a 256` gave the expected digest, the
archive was read in memory with Python's `tarfile`, nothing extracted, and
every member was taken in archive order. Each name was tested for a byte
below 0x20 or 0x7f, for an empty, `.` or `..` element, and against every
earlier name for one path listed both as a file and as a directory. Each
member the command decodes was decoded as UTF-8, and each JSON member was
parsed with a hook refusing an object key named twice or twice up to case.
Each member and each directory was held to check 3's layout of where the
runner writes. For Rook, the one repository with a disposable copy, the
`copy_integrity` of each `attempt.json` was compared with the committed
manifest's `integrity_files`. Results: no name, structure, encoding, key or
layout problem; `attempts/rook-35/001`, `attempts/rook-35/002`,
`aggregates/rook/001` and `aggregates/rook/002` each record `before` and
`after` equal to the populated `integrity_files`, `go.work`, `go.mod` and
`pkg/apis/go.mod`, with `ok` true. The command's own checks report no
finding on this archive (*Findings*). What they hold on every run is what
their tests exercise; they do not decode an attempt's standard error, the
files under Rook's `container/` or `command.json`, which are held to the
layout only, and they accept any member under a session directory, which
is read only by the names the command looks up.

Every archived executable, by bytes and by its identity file (check 1 of
the plan): the runner of every session, the `depmag` of every collect and
aggregate session, the `scopecheck` of the compare session. The retained
record's hand measurements of the same digests with `tar -xzOf … |
shasum -a 256` were an identified cross-check of these values and are not
their source.

<!-- generated: tools -->
| Tool | SHA-256 of the archived bytes | Main path | Platform | VCS revision | Modified | Sessions | Bytes and identity verified |
|---|---|---|---|---|---|---|---|
| depmag | `720a629707dbe6811bd5859c74fee8c080878e39a537796eadac37e90d9829b0` | github.com/lucaf/depmag/cmd/depmag | linux/amd64 | `09bfd0ffa32431d9c381cb6374277794c3d75a56` | false | 19 | yes |
| runner | `1ca18c75cad95883195a4e5c6e6f22c5de3b053a2953e50ece180b29a6843b02` | github.com/lucaf/depmag/internal/corpusownership | darwin/arm64 | `09bfd0ffa32431d9c381cb6374277794c3d75a56` | false | 32 | yes |
| scopecheck | `451c09285f57b99389a8125d78f5bc7046e6ec1cacefca8f1937bbe71a5d2b13` | github.com/lucaf/depmag/internal/scopecheck | darwin/arm64 | `09bfd0ffa32431d9c381cb6374277794c3d75a56` | false | 1 | yes |
<!-- end: tools -->

<!-- generated: sessions -->
| Stage | Sessions | Names, in order of their recorded start time |
|---|---|---|
| collect | 10 | 20261016T144950Z-collect-76348, 20261016T163127Z-collect-85035, 20261016T163158Z-collect-85088, 20261016T163250Z-collect-85266, 20261016T163316Z-collect-85401, 20261016T163424Z-collect-85548, 20261016T163451Z-collect-85645, 20261016T163624Z-collect-85835, 20261016T163712Z-collect-85900, 20261016T163746Z-collect-85981 |
| aggregate | 9 | 20261016T145716Z-aggregate-77366, 20261016T163152Z-aggregate-85074, 20261016T163225Z-aggregate-85175, 20261016T163301Z-aggregate-85311, 20261016T163405Z-aggregate-85522, 20261016T163604Z-aggregate-85786, 20261016T163653Z-aggregate-85874, 20261016T163734Z-aggregate-85933, 20261016T163817Z-aggregate-86043 |
| review | 2 | 20261016T150126Z-review-77600, 20261016T163835Z-review-86068 |
| configure | 9 | 20261016T163125Z-configure-84853, 20261016T163126Z-configure-84873, 20261016T163126Z-configure-84889, 20261016T163126Z-configure-84902, 20261016T163126Z-configure-84918, 20261016T163126Z-configure-84933, 20261016T163126Z-configure-84949, 20261016T163127Z-configure-85022, 20261016T163127Z-configure-85032 |
| admit | 1 | 20261016T164124Z-admit-86858 |
| compare | 1 | 20261016T164347Z-compare-87421 |
<!-- end: sessions -->

## Reproduction

From the DepMag module root, with `COLLECT_ROOT` the owner's collection
directory as `CORPUS-COLLECTION.md` uses it and `BIN` any path for the
program:

```sh
go build -o "$BIN" ./internal/corpusreport
"$BIN" -archive "$COLLECT_ROOT/runs/ownership-20261016T164700Z.tar.gz" \
    -sha256 0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4 \
    -tools-commit 09bfd0ffa32431d9c381cb6374277794c3d75a56 \
    -admission-session 20261016T164124Z-admit-86858 \
    -comparison-session 20261016T164347Z-compare-87421 \
    -out docs/implementation/corpus-data \
    -record docs/implementation/CORPUS-RESULTS.md
"$BIN" -check
"$BIN" -check -archive "$COLLECT_ROOT/runs/ownership-20261016T164700Z.tar.gz" \
    -sha256 0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4 \
    -tools-commit 09bfd0ffa32431d9c381cb6374277794c3d75a56 \
    -admission-session 20261016T164124Z-admit-86858 \
    -comparison-session 20261016T164347Z-compare-87421
```

The first command reads the whole archive file once to verify its SHA-256
and, only if it matches, reads the file a second time, member by member,
without extracting it. It stops with exit 2 and writes nothing if the digest
differs, if a member's name or the store's layout is one the reader refuses,
if any record cannot be read as what it must be, or if the manifest's
targets do not correspond one to one with the collection record's rows of
the same repository, which leaves a target no row to be accounted in. It
runs every check
before it selects any calculation's inputs (*Membership and admission*).
The base tables it is about to write are read back from their encoded bytes
under the complete contract: every column typed, enumerations closed, the
absent value `-` admitted only where the schema says, each table's
cross-cell invariants and the references between tables; tables that break
it stop the command the same way, and the derivation and every block are
computed from what was read back. Each table is written through a temporary
file renamed into place; a table that cannot be written stops the command
with exit 2, naming the tables already written, and a record that cannot be
written after the tables were is reported so, also exit 2. Otherwise the
command exits 0 with no finding and 1 with findings, listed in
`findings.tsv` and in the *Findings* block below. An unscored, unavailable,
refused, not validated or undefined comparison is an outcome in
`comparisons.tsv`, not an exit status. The second command needs no archive
and writes nothing: it reads the committed base tables under the same
contract, holds `membership.tsv`'s sample cells to the committed records
they are read from (each row's number, target, repository and collection
disposition to `CORPUS-COLLECTION.md`, whether the manifest lists it to the
committed manifest, read by the same strict reader as the archive's, and
`archive.tsv`'s manifest digest to that manifest's), regenerates the derived
tables and every generated block from them alone, and compares them with
the committed files: exit 0 if equal, 1 naming each difference, 2 on a
refusal. Without the archive that is what it checks, and no more: the
contract types every cell and holds each table's cross-cell invariants;
the sample cells are held to the two committed records as above; the base
tables' references to one another hold (`crossReferences`); and the
derived tables and every generated block are regenerated from the
committed base tables and compared with the committed ones, so that they
follow from those tables under the documented contracts and references.
The references that bind `membership.tsv` to the inventory,
`attempts.tsv`, are these: every target attempt the inventory lists is of a
target of the manifest; a target of the manifest's `unreadable_attempts`
is the number of its attempts listed unreadable, and its `readable` is
true exactly where there is none, a target with no attempt included; where
a row is readable, its `attempts` and its counts by purpose
(`initial_attempts`, `rerun_attempts`, `configured_attempts`,
`other_purpose_attempts`, and `configured_first` and `configured_reruns`,
configured first meaning that its numerically first attempt is configured)
are those of its target attempts listed, so that a readable row the
manifest does not hold, none of whose attempts the inventory lists, counts
none; an unreadable row's counts are absent, as the contract requires; a
target of the manifest accounted `unreadable: attempt … (see findings)`,
the one accounting in the column's closed vocabulary that names
unreadable attempts, names exactly the attempts listed unreadable of it,
in numeric order; its latest attempt is the numerically greatest listed,
and is named where the target has an attempt and every one is listed
readable; a row the manifest does not hold counts no unreadable attempt
and names no latest attempt. A cell that no cross-cell invariant,
reference or record binds is held to its column type alone:
`checker_records` is one, reconciled with nothing without the archive.
Likewise the cause a `not counted: …` accounting gives is held only to
the causes the vocabulary admits, and is not reconstructed from the
evidence without the archive. The vocabulary has no
`not counted: unreadable attempt …`, a form the generator never wrote: it
accounts a target with an unreadable attempt `unreadable: …` before it
renders any cause. *Provenance: that form's removal follows a direction
relayed through the owner's session brief dated 2026-10-23 and received
2026-10-23; not a committed record of the owner's own words, and not a
specification amendment or an ADR.* The generate command computes its
counts from the archived
records; reading the tables back without the archive recomputes nothing
from those records, and holds a count only to the committed tables, where
a reference names one. The inventory is itself a committed table, and none
of this authenticates it: tables edited consistently with one another and
with the records would pass. *Provenance: which of `membership.tsv`'s
attempt cells are held to the inventory (the attempts, the counts by
purpose, the unreadable accounting's attempts, and a readable row the
manifest does not hold having none), and that the checks and their limits
are stated here in place of a general statement of consistency, follow a
scope direction relayed through the owner's session brief dated
2026-10-23 and received 2026-10-23; not a committed record of the owner's
own words, and not a specification amendment or an ADR. The references'
definitions and this wording are the implementation's.* The generate
command holds the tables it is about to write to the same records and
references. The third does the same and regenerates the base tables from
the archive as well; only it checks the tables against the authenticated
archive. Measured on 2026-10-23 with the program as committed beside this
record, after `shasum -a 256` gave the expected digest for the archive: the
first command exited 0 with no finding; the second and third exited 0.

What `make check` enforces depends on whether `DEPMAG_COLLECT_ROOT` is set.
Unset, `TestCommittedRecordFollowsFromCommittedTables` runs the second
command's check, `TestDocumentedReproduction` builds the program and runs
the check this block documents, and the archive-backed test is skipped and
says so. Set, `TestCommittedTablesFollowFromTheArchive` runs the third
command against `runs/ownership-20261016T164700Z.tar.gz` under that
directory and requires every committed table and block byte for byte, and
`TestConfigurationAuthorityEvidence` reads the configuration evidence files
(*Configuration*); an absent archive, an archive whose SHA-256 differs, or
a non-zero exit fails the test and never skips it
(`TestArchiveComparisonFailsClosed`, `TestArchiveTestFailsWithoutItsArchive`).

## Membership and admission

Registration identity is read from the committed
`internal/corpusownership/manifest.json`, the registration's machine form,
which the fidelity tests of `internal/corpusownership/records_test.go`
hold to the collection record and the registration row for row
(`TestManifestMatchesCollectionRecord`, `TestManifestMatchesRegistration`,
`TestManifestAggregates`); the command verifies that every archived
session's manifest hashes to the committed one (the *Evidence* block,
`manifest_ok` in `sessions.tsv`). The collection record's target table is
read for its row numbers, repositories and dispositions only, so that the
rows the manifest lacks are listed with their disposition and the accepted
rows are held to be exactly the manifest's; the registration's summary
table is read for each repository's composition row and origin pool only,
two descriptive attributes the strata are reported by. No target, context,
module set or pin is read from either record.

§14.4 requires that "Preflight-passing patterns and admitted observations
are counted separately and reported side by side"
(`spec/depmag_spec.md:3611–3612`), and "no confirmatory observation is
admitted with `ownership_complete == false`" (`:3596–3597`). The counts:

<!-- generated: membership-counts -->
| Quantity | Count | Members |
|---|---|---|
| Registered: rows of the collection record's target table | 49 | all rows |
| Rows disposed `DROPPED (unbuildable)` | 1 | containerd-22 |
| Rows disposed `MATCH` | 47 | etcd-01, etcd-02, etcd-03, fzf-04, restic-05, viper-06, testify-07, containerd-08, containerd-09, containerd-10, containerd-11, containerd-12, containerd-13, containerd-14, containerd-15, containerd-16, containerd-17, containerd-18, containerd-19, containerd-20, containerd-21, caddy-23, goreleaser-24, nats-server-25, flannel-26, flannel-27, argo-cd-28, gitea-29, helm-30, gatekeeper-31, gatekeeper-32, external-secrets-33, external-secrets-34, loki-36, loki-37, loki-38, loki-39, nomad-40, nomad-41, nomad-42, nomad-43, nomad-44, cert-manager-45, cert-manager-46, cert-manager-47, jaeger-48, jaeger-49 |
| Rows disposed `MATCH (supplement)` | 1 | rook-35 |
| Preflight-passing: the rows not dropped | 48 | the record's accepted rows |
| Targets in the manifest | 48 | the rows `in_archived_manifest` |
| Admission `eligible` | 48 | etcd-01, etcd-02, etcd-03, fzf-04, restic-05, viper-06, testify-07, containerd-08, containerd-09, containerd-10, containerd-11, containerd-12, containerd-13, containerd-14, containerd-15, containerd-16, containerd-17, containerd-18, containerd-19, containerd-20, containerd-21, caddy-23, goreleaser-24, nats-server-25, flannel-26, flannel-27, argo-cd-28, gitea-29, helm-30, gatekeeper-31, gatekeeper-32, external-secrets-33, external-secrets-34, rook-35, loki-36, loki-37, loki-38, loki-39, nomad-40, nomad-41, nomad-42, nomad-43, nomad-44, cert-manager-45, cert-manager-46, cert-manager-47, jaeger-48, jaeger-49 |
| Not admitted, the records giving different statuses, none eligible | 0 | none |
| Not admitted, the comparison session giving another recognised reason (informational, no finding) | 0 | none |
| Runner-admitted: admission `eligible` on every record | 48 | every one accounted below, validated or not |
| Runner-admitted with no established admitted attempt | 0 | none |
| Admission undetermined: counted neither admitted nor not admitted | 0 | none |
| Outside the sample, with admission records | 0 | none |
| Validated and counted (target rows) | 48 | `targets.tsv` |
| Runner-admitted, not validated | 0 | none |
| Validated application targets, repositories | 46, 18 | argo-cd, caddy, cert-manager, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook |
| Validated class C targets, repositories | 2, 2 | testify, viper |
<!-- end: membership-counts -->

<!-- generated: preflight-and-admitted -->
| Repository | Class | Preflight-passing targets: the collection record's accepted rows (`registration.tsv`) | Runner-admitted targets: in the sample, admission `eligible` on every record (`membership.tsv`) | Targets in the sample whose admission is undetermined (`membership.tsv`) | Validated targets: counted (`targets.tsv`) |
|---|---|---|---|---|---|
| argo-cd | D | 1 | 1 | 0 | 1 |
| caddy | A | 1 | 1 | 0 | 1 |
| cert-manager | D | 3 | 3 | 0 | 3 |
| containerd | B | 14 | 14 | 0 | 14 |
| etcd | D | 3 | 3 | 0 | 3 |
| external-secrets | D | 2 | 2 | 0 | 2 |
| flannel | B | 2 | 2 | 0 | 2 |
| fzf | A | 1 | 1 | 0 | 1 |
| gatekeeper | D | 2 | 2 | 0 | 2 |
| gitea | A | 1 | 1 | 0 | 1 |
| goreleaser | A | 1 | 1 | 0 | 1 |
| helm | A | 1 | 1 | 0 | 1 |
| jaeger | D | 2 | 2 | 0 | 2 |
| loki | D | 4 | 4 | 0 | 4 |
| nats-server | A | 1 | 1 | 0 | 1 |
| nomad | B | 5 | 5 | 0 | 5 |
| restic | A | 1 | 1 | 0 | 1 |
| rook | A | 1 | 1 | 0 | 1 |
| testify | C | 1 | 1 | 0 | 1 |
| viper | C | 1 | 1 | 0 | 1 |

Registered repositories with no established admitted target: none. Of them, with a target whose admission is undetermined, so that whether they are observations is not established: none.

Repositories with more runner-admitted targets than preflight-passing rows, an integrity contradiction the findings report: none.
<!-- end: preflight-and-admitted -->

The admissibility identity of §14.4, "An observation is admissible only
where its `target`, its `effective_context` and its `first_party_modules`
each equal what the registration fixed" (`spec/depmag_spec.md:3647–3649`),
is re-checked by the command for every admitted document and not taken
from the runner's admission: the document's `target` must equal the
registered pattern rendered from its analysis root, which follows the
accepted runner's rule, the registered workspace root where a workspace is
in effect and otherwise the main module's root, the directory of the
target's one registered `go.mod`, which is not necessarily the working
directory (`internal/corpusownership/manifest.go:245–253`, "analysisRoot");
its `effective_context` must equal the registered context key by key with
no key beyond schema version 1's; its `first_party_modules` must equal the
registered expected set. The document is the admitted attempt's only where
the admission assessment establishes both that the runner admitted the
target and which attempt it admitted (*Configuration*, and
`membership.tsv`, `admission_state` and `admitted_attempt`); a target
without a validated attempt has no admitted attempt anything reads. Three
facts are kept apart, each read from its own evidence, and the accounting
column renders them without deciding any. Whether a row is in the reporting
sample is its collection disposition and the manifest's: a row the record
dropped and the manifest leaves out is outside it, whatever admission
records name it (they are findings, `admission-extra`, and the
*membership-counts* block lists such rows apart from the admitted ones). A
row the record dropped that the manifest includes is a contradiction,
reported (`manifest-includes-dropped`) and accounted in the sample. A row
the record accepted that the manifest lacks has its admission
undetermined, whatever stray `admission.json` or `admission.tsv` records
claim, and the conflicting evidence is retained and reported.
*Provenance of the preceding sentence alone: a reporting direction relayed
through the owner's session brief dated 2026-10-22 and received
2026-10-22; not a committed record of the owner's own words, and not a
specification amendment or an ADR.* The rest of this paragraph is how the
command implements it, with the repairs its reviews asked for, and is the
record's, not the direction. Such a row is an expected target missing from
the manifest (`manifest-lacks-row`), in the intended population, so that no
repository figure is computed as though its exclusion were established.
The admission session runs over the manifest's targets, so admission
records naming the row are stray, reported (`admission-extra`,
`admission-tsv`) and kept, and establish neither admission nor rejection;
what each claims is disclosed in its finding, by file and attempt
(`admission-extra` names both files' records; `admission-tsv`, `unknown`, a
row of a target `admission.json` does not list), and none is read as the
target's admission. The row is accounted `admission undetermined: the
manifest lacks it`. Only the manifest's targets have attempts in the
inventory, `attempts.tsv`: an attempt the store holds for a row the
manifest does not hold, this one or a dropped row, is a finding
(`store-subject`) and is never read. Such a row therefore counts no
unreadable attempt (`unreadable_attempts` 0) and names no latest attempt,
and its `readable` is false where the store holds such an attempt: the
false says that an attempt of the row was not read, the zero that the
inventory records none of its attempts as unreadable. The zero does not
establish that no stray attempt exists, or that one was readable. Where
its `readable` is true, the generator found no attempt of it in the store,
and it counts none (`attempts` 0). A
comparison disposition for such a row is reported with what it claims
(`comparison-extra`), is disclosed in that finding only, and gives the row
no `comparison_admission`.

Whether the runner admitted a target, and which attempt, is the admission
assessment (*Configuration*). Whether the attempts of a target of the
manifest are readable is check 4's, and on read-back `membership.tsv`'s
`unreadable_attempts` and `readable` are held to `attempts.tsv`, as are,
where it is readable, its attempt counts by purpose and, where it is
accounted `unreadable: …`, the attempts that accounting names; an
unreadable attempt is accounted as such whatever the admission state, which
keeps its status. For an established non-admission the command checks,
whatever its readability, its accounting or its number of dispositions,
that the store holds no checker record for it (`accounting-not-admitted`,
`records`), and that it has a disposition, one finding where it has none
(`no-disposition`), which is the comparison session's record of no
comparison. For a status other than eligible the
runner writes the outcome and the ratio and neither a checker record nor a
scopecheck exit (`internal/corpusownership/compare.go:147–150`, "if
ad.Status != statusEligible {"), so a disposition naming either, or
scopecheck warnings, is a finding (`disposition-run`), as are an outcome
other than the one its status gives and a ratio other than the runner's.
Its aggregate field, which nothing reads for a target not admitted, is not
checked.

A target `comparisons.json` gives more than one disposition has none read
as its disposition: whichever comes first and however many there are, none
is selected, and the duplicate is that comparison's finding
(`comparison-dup`), which discloses each disposition's admission and
outcome. Nothing else is read from them: no checker record any of them
names, no reassessment and no `comparison_admission`, and for a target not
admitted none of the disposition's own checks above. An admitted target's
comparison outcome is the one it has with no disposition: `not_validated`
without a validated surface; `not_applicable` for a class C target and
`undefined` under cert-manager's §14.5 exception, outcomes the class
decides without reading a disposition, neither of them an authentication
failure; `unavailable` with no available aggregate; and otherwise
`unauthenticated`, since no checker record was read. Its admission,
surface and configuration use stand, as do other targets' comparisons.

The comparison session genuinely reassesses admission, and another
recognised reason than the admission records give, one other than
eligible, is disclosed as information and is no finding.
*Provenance of the preceding sentence alone: a reporting direction relayed
through the owner's session brief dated 2026-10-22 and received
2026-10-22; not a committed record of the owner's own words, and not a
specification amendment or an ADR.* How the command implements it is the
record's. The comparison session
reassesses each target with a fresh admission and without the owner's
exclusions (`internal/corpusownership/compare.go:244`, "c, err :=
s.compareTarget(s.admitTarget(t))"),
so it never gives `final_exclusion`, which only the exclusions set
(`internal/corpusownership/admit.go:317`, "ads[i].Status = statusExcluded"):
a disposition giving `final_exclusion`, `eligible` or a status the runner
does not write is a contradiction reported against the comparison
(`comparison-admission`). A disposition giving another recognised reason
than the admission session's is disclosed, in `membership.tsv`'s
`comparison_admission` and in the *membership-counts* block beside the
admission records' agreed reason, and is no vote on the admission
assessment; where the admission records differ in reason there is no
agreed one to set beside it, and the counts disclose nothing; the column
still gives the comparison session's status.

Every admitted observation
is also held, field for field, to the document it was admitted from; every attempt in the store is
held to its own record as check 4 lists it, its tool, checkout, copy
integrity, exit and previous attempts, while the files under Rook's
`container/` are held to the layout only, not compared with the record; and
every admitted document has complete ownership.

**Validation before selection.** Every check runs before any input is
selected, so that a finding discovered late, in the session, configuration
or comparison checks, leaves nothing that depends on it counted. A finding
makes the evidence its check is about not an input, and through it exactly
the calculations that read that evidence. A target's surface, and with it
its co-ownership figures, depends on its admission, its admitted attempt,
the session that ran it and the configuration that attempt mounted; its
comparison depends on that surface, the aggregate paired under its
configuration, the comparison session and its own checker record. A target
whose surface a finding touches is not counted: no target row and no
co-ownership figure reads it. It stays in the accounting as runner-admitted,
with the comparison outcome `not_validated`, and the membership table names
the cause, such as `not counted: findings on its admitted attempt …`. A
comparison's finding takes out that comparison alone; an aggregate's, only
the comparisons paired with it under that one configuration; a finding on a
session or a configuration that no admitted target depends on takes out
nothing; a statistical finding, such as a band disagreement, invalidates no
input. The four populations stay distinct in the counts above: the
registered rows, the preflight-passing rows, the runner-admitted targets,
and the validated targets counted. The findings are in the *Findings*
block.

<!-- generated: membership -->
| Row | Target | Record disposition | In manifest | Attempts, by purpose | Latest attempt | Admission | Admitted attempt | Checker records | Accounting |
|---|---|---|---|---|---|---|---|---|---|
| 1 | etcd-01 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | etcd-01/002 | eligible | etcd-01/002 | 1 | compared: one checker run |
| 2 | etcd-02 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | etcd-02/002 | eligible | etcd-02/002 | 1 | compared: one checker run |
| 3 | etcd-03 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | etcd-03/002 | eligible | etcd-03/002 | 1 | compared: one checker run |
| 4 | fzf-04 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | fzf-04/001 | eligible | fzf-04/001 | 1 | compared: one checker run |
| 5 | restic-05 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | restic-05/001 | eligible | restic-05/001 | 1 | compared: one checker run |
| 6 | viper-06 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | viper-06/001 | eligible | viper-06/001 | 0 | no checker run: class C, outside §14.6's application comparison |
| 7 | testify-07 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | testify-07/001 | eligible | testify-07/001 | 0 | no checker run: class C, outside §14.6's application comparison |
| 8 | containerd-08 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-08/001 | eligible | containerd-08/001 | 1 | compared: one checker run |
| 9 | containerd-09 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-09/001 | eligible | containerd-09/001 | 1 | compared: one checker run |
| 10 | containerd-10 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-10/001 | eligible | containerd-10/001 | 1 | compared: one checker run |
| 11 | containerd-11 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-11/001 | eligible | containerd-11/001 | 1 | compared: one checker run |
| 12 | containerd-12 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-12/001 | eligible | containerd-12/001 | 1 | compared: one checker run |
| 13 | containerd-13 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-13/001 | eligible | containerd-13/001 | 1 | compared: one checker run |
| 14 | containerd-14 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-14/001 | eligible | containerd-14/001 | 1 | compared: one checker run |
| 15 | containerd-15 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-15/001 | eligible | containerd-15/001 | 1 | compared: one checker run |
| 16 | containerd-16 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-16/001 | eligible | containerd-16/001 | 1 | compared: one checker run |
| 17 | containerd-17 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-17/001 | eligible | containerd-17/001 | 1 | compared: one checker run |
| 18 | containerd-18 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-18/001 | eligible | containerd-18/001 | 1 | compared: one checker run |
| 19 | containerd-19 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-19/001 | eligible | containerd-19/001 | 1 | compared: one checker run |
| 20 | containerd-20 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-20/001 | eligible | containerd-20/001 | 1 | compared: one checker run |
| 21 | containerd-21 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | containerd-21/001 | eligible | containerd-21/001 | 1 | compared: one checker run |
| 22 | containerd-22 | DROPPED (unbuildable) | no | 0: 0 initial, 0 rerun, 0 configured (0 first, 0 reruns) | - | - | - | 0 | not collected: DROPPED (unbuildable) in the collection record |
| 23 | caddy-23 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | caddy-23/001 | eligible | caddy-23/001 | 1 | compared: one checker run |
| 24 | goreleaser-24 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | goreleaser-24/001 | eligible | goreleaser-24/001 | 1 | compared: one checker run |
| 25 | nats-server-25 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | nats-server-25/001 | eligible | nats-server-25/001 | 1 | compared: one checker run |
| 26 | flannel-26 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | flannel-26/001 | eligible | flannel-26/001 | 1 | compared: one checker run |
| 27 | flannel-27 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | flannel-27/001 | eligible | flannel-27/001 | 1 | compared: one checker run |
| 28 | argo-cd-28 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | argo-cd-28/002 | eligible | argo-cd-28/002 | 1 | compared: one checker run |
| 29 | gitea-29 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | gitea-29/001 | eligible | gitea-29/001 | 1 | compared: one checker run |
| 30 | helm-30 | MATCH | yes | 1: 1 initial, 0 rerun, 0 configured (0 first, 0 reruns) | helm-30/001 | eligible | helm-30/001 | 1 | compared: one checker run |
| 31 | gatekeeper-31 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | gatekeeper-31/002 | eligible | gatekeeper-31/002 | 1 | compared: one checker run |
| 32 | gatekeeper-32 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | gatekeeper-32/002 | eligible | gatekeeper-32/002 | 1 | compared: one checker run |
| 33 | external-secrets-33 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | external-secrets-33/002 | eligible | external-secrets-33/002 | 1 | compared: one checker run |
| 34 | external-secrets-34 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | external-secrets-34/002 | eligible | external-secrets-34/002 | 1 | compared: one checker run |
| 35 | rook-35 | MATCH (supplement) | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | rook-35/002 | eligible | rook-35/002 | 1 | compared: one checker run |
| 36 | loki-36 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | loki-36/002 | eligible | loki-36/002 | 1 | compared: one checker run |
| 37 | loki-37 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | loki-37/002 | eligible | loki-37/002 | 1 | compared: one checker run |
| 38 | loki-38 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | loki-38/002 | eligible | loki-38/002 | 1 | compared: one checker run |
| 39 | loki-39 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | loki-39/002 | eligible | loki-39/002 | 1 | compared: one checker run |
| 40 | nomad-40 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | nomad-40/002 | eligible | nomad-40/002 | 1 | compared: one checker run |
| 41 | nomad-41 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | nomad-41/002 | eligible | nomad-41/002 | 1 | compared: one checker run |
| 42 | nomad-42 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | nomad-42/002 | eligible | nomad-42/002 | 1 | compared: one checker run |
| 43 | nomad-43 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | nomad-43/002 | eligible | nomad-43/002 | 1 | compared: one checker run |
| 44 | nomad-44 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | nomad-44/002 | eligible | nomad-44/002 | 1 | compared: one checker run |
| 45 | cert-manager-45 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | cert-manager-45/002 | eligible | cert-manager-45/002 | 0 | no checker run: cert-manager's §14.5 exception |
| 46 | cert-manager-46 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | cert-manager-46/002 | eligible | cert-manager-46/002 | 0 | no checker run: cert-manager's §14.5 exception |
| 47 | cert-manager-47 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | cert-manager-47/002 | eligible | cert-manager-47/002 | 0 | no checker run: cert-manager's §14.5 exception |
| 48 | jaeger-48 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | jaeger-48/002 | eligible | jaeger-48/002 | 1 | compared: one checker run |
| 49 | jaeger-49 | MATCH | yes | 2: 1 initial, 0 rerun, 1 configured (0 first, 1 reruns) | jaeger-49/002 | eligible | jaeger-49/002 | 1 | compared: one checker run |
<!-- end: membership -->

**Attempts, by purpose.** Every attempt in the store, target and aggregate,
admitted or not, is listed in `attempts.tsv` with its purpose: one of the
runner's three, or `other`, whose verbatim value the purpose finding
carries.
The runner's purposes are three, `initial`, `rerun` and `configured`
(`internal/corpusownership/store.go:158`, "initial | rerun | configured"),
and the command accounts for all three: an attempt of purpose `configured`
that is its subject's first is a configured first attempt, not a rerun; one
after the first is a configured rerun; any other purpose is a finding; and
per subject the three counts must sum to the attempt count. Each attempt's
`previous_attempts` is held to the store's earlier records of its subject,
the runner's rule that "Every attempt lists every earlier attempt of its
subject" (`docs/implementation/CORPUS-OWNERSHIP.md:#`); the retained
record's hand reading of those lists was a cross-check of this computed
column.

<!-- generated: attempt-purposes -->
| Kind | Attempts | `initial` | `rerun` | `configured` | configured, first of its subject | configured reruns | other purpose | contradicting their directory |
|---|---|---|---|---|---|---|---|---|
| target | 71 | 48 | 0 | 23 | 0 | 23 | 0 | 0 |
| aggregate | 25 | 17 | 0 | 8 | 0 | 8 | 0 | 0 |
<!-- end: attempt-purposes -->

## Comparisons and checker runs

The runner's disposition of every admitted target is in `comparisons.json`;
the store holds one checker record for each target the dispositions name a
record for and none for any other. Each checker run is authenticated by the
command: the program that ran is the compare session's archived
`scopecheck`, the unmodified build of the tools commit whose bytes hash to
its recorded identity; its two inputs are the admitted target's document and
the aggregate paired under that target's configuration; its exit status, the
last line of its output and both records of its outcome agree; its standard
error is exactly the warnings its two input documents give, each line as
`scopecheck` prints it, and the warnings the runner recorded are those lines;
and its standard output is, byte for byte, the record set
ADR-0005 fixes, recomputed from the two archived documents, with the
verdict §14.6 gives them. Where the paired aggregate is validated, the
recorded ratio is held to the one the two documents give; with no validated
aggregate no ratio is computed and none is compared. The verdict counted
is the one the exit status gives, read
only from a run that authenticates in every one of these respects, as
ADR-0005 has it, "A corpus report reads the verdict from the exit status"
(`docs/decisions/ADR-0005-corpus-sample-unit.md:#`). Every comparison row
has an explicit outcome. A run that authenticates gives one of the three
verdicts or, where the runner recorded one, `refused` (exit 2, no output,
and a standard error of `scopecheck`'s own non-warning diagnostics) or
`checker_failure`, each an authenticated record that no comparison was
made. Which of these a run is follows from its exit status, output and
standard error as the accepted runner decides it: a verdict where the exit
is a verdict's and the last line is that verdict's, a refusal at exit 2 with
no output and only `scopecheck`'s own non-warning diagnostics, and otherwise
a checker failure, which the runner records as `checker_failure: exit N `
followed by the process's start error, empty for a process that started
(`internal/corpusownership/compare.go`, `compareTarget`, and
`internal/corpusownership/store.go`, `execReal`). Both recorded outcomes are
held to that classification: a verdict exit alone establishes no verdict, a
recorded checker failure is never read as one, and one whose output gives
a verdict does not authenticate. A run that does not authenticate, or a comparison any check finds
against, is `unauthenticated`: it yields no verdict, and its repository is
never scored from it and never counted as unchanged, while the target's own
surface is still counted. An aggregate any check finds against pairs with
nothing, and the comparisons paired with it under its configuration are
`unavailable`; an aggregate of the same repository under another
configuration is unaffected. A target whose surface is not counted has the
outcome `not_validated`; a target with no validated admitted attempt has no
admitted attempt to hold its run's target input to, and its run is not read.
Class C targets have `not_applicable`, and cert-manager's `undefined`.

**Warnings.** §14.6 says of the checker that "a toolchain difference
produces a warning" (`spec/depmag_spec.md:3737–3738`), and a warning alone
does not fail a run. The two documents give the warning the run must
print; what `comparisons.tsv` discloses in `checker_warnings`, and the
*authentication* block below counts, is what the checker did print, read
from the archived standard error and verified against that expectation and
against the warnings the runner recorded, on an authenticated record only.
It is a JSON array of the warnings, so that no separator can meet a
warning's own text. Any other byte on standard error fails the run, and a
failed run's diagnostic is its finding, never a disclosed warning; a
warning that verifies on a run failing another check is not disclosed
either. The block counts the runs that carry a verified warning and the
warnings they carry apart, since a run may carry more than one. The registration fixes the
toolchain in each repository's registered context, so under this protocol
a pair whose documents differ in toolchain has a document outside its
registered context, which check 6 or check 10 rejects on its own; a warned
comparison can authenticate and still not count. This archive has no
warned run.

<!-- generated: comparison-dispositions -->
| Outcome | Targets | Members |
|---|---|---|
| `changed` | 40 | etcd-01, etcd-02, etcd-03, restic-05, containerd-08, containerd-09, containerd-10, containerd-11, containerd-12, containerd-13, containerd-14, containerd-15, containerd-16, containerd-17, containerd-18, containerd-19, containerd-20, containerd-21, goreleaser-24, flannel-26, flannel-27, argo-cd-28, gitea-29, helm-30, gatekeeper-31, gatekeeper-32, external-secrets-33, external-secrets-34, rook-35, loki-36, loki-37, loki-38, loki-39, nomad-40, nomad-41, nomad-42, nomad-43, nomad-44, jaeger-48, jaeger-49 |
| `unchanged` | 3 | fzf-04, caddy-23, nats-server-25 |
| `unscored` | 0 | none |
| `refused` | 0 | none |
| `checker_failure` | 0 | none |
| `unauthenticated` | 0 | none |
| `unavailable` | 0 | none |
| `not_validated` | 0 | none |
| `not_applicable` | 2 | viper-06, testify-07 |
| `undefined` | 3 | cert-manager-45, cert-manager-46, cert-manager-47 |
<!-- end: comparison-dispositions -->

<!-- generated: authentication -->
| Quantity | Count | Members |
|---|---|---|
| Checker runs recorded | 43 | targets with a checker record |
| Checker runs authenticated | 43 | `comparisons.tsv`, `authenticated` yes: a verdict, a refusal or a checker failure |
| Checker runs not authenticated | 0 | none |
| Comparisons needing a checker run with none recorded | 0 | none |
| Checker runs carrying a verified warning | 0 | none |
| Verified warnings those runs carry | 0 | none |
| Attempts in the store | 96 | `attempts.tsv` |
| Attempts whose own evidence verifies | 96 | readable; tool, checkout, copy, exit file and `previous_attempts` ok |
| Attempts whose own evidence does not verify | 0 | none |
<!-- end: authentication -->

Equal external surfaces do not establish unchanged attribution, and §14.6
says so: "Equal root sets and equal reachable-package sets do not establish
equal relations" (`spec/depmag_spec.md:3719–3720`). The targets whose
ratio is exactly one are listed with their verdict and the pairs present on
one side only, and the changed targets are split by the direction of their
difference:

<!-- generated: ratio-one -->
| Target | Ratio | Verdict | Pairs only in the target | Pairs only in the aggregate |
|---|---|---|---|---|
| fzf-04 | 8/8 | unchanged | 0 | 0 |
| caddy-23 | 745/745 | unchanged | 0 | 0 |
| nats-server-25 | 24/24 | unchanged | 0 | 0 |
| flannel-26 | 510/510 | changed | 0 | 2 |
| external-secrets-33 | 1334/1334 | changed | 0 | 2 |

Changed targets whose differing pairs are all in the aggregate only: 39: etcd-01, etcd-02, etcd-03, restic-05, containerd-09, containerd-10, containerd-11, containerd-12, containerd-13, containerd-14, containerd-15, containerd-16, containerd-17, containerd-18, containerd-19, containerd-20, containerd-21, goreleaser-24, flannel-26, flannel-27, argo-cd-28, gitea-29, helm-30, gatekeeper-31, gatekeeper-32, external-secrets-33, external-secrets-34, rook-35, loki-36, loki-37, loki-38, loki-39, nomad-40, nomad-41, nomad-42, nomad-43, nomad-44, jaeger-48, jaeger-49. Changed targets with a pair present only in the target: 1: containerd-08.
<!-- end: ratio-one -->

## Configuration

Configured and unconfigured results are kept apart. §4.7: "Any result
produced under an ownership assertion is not comparable to one produced
without" (`spec/depmag_spec.md:1318`); the runner's procedure states the
same for the corpus, "configured and unconfigured observations are
reported separately and never pooled"
(`docs/implementation/CORPUS-OWNERSHIP.md:#`). "Configured" means a
configuration was in effect for the admitted attempt, whether or not it
declares a rule, as the runner's procedure fixes it: "A configuration that
declares no rules is still a configuration"
(`docs/implementation/CORPUS-OWNERSHIP.md:#`). Gatekeeper's and Jaeger's
empty configurations therefore count as configured, because the checks
below verify their archived bytes, their digests and their actual use by
each admitted attempt; their policies declare zero rules, and use does not
require an applied assertion. The owner's approval of those two empty
configurations is the one the archive relays (*Authority*, below); this
record adds no ruling of its own. A repository is configured, unconfigured
or mixed by each runner-admitted target's validated configuration use: what
its admitted attempt mounted, as its record, its document and the archived
bytes establish it. The use is established only on positive evidence.
The admission is assessed first, from every admission.json entry and
admission.tsv row of the target, two facts kept apart. Whether the runner
admitted it: admitted where every record gives eligible, not admitted where
each gives a status the runner writes and none is eligible, and
undetermined where there is no admission.json entry, a record gives a
status the runner does not write (each raw status is an `admission-status`
finding, and the literal status `ambiguous` is one of them), or the records
disagree on whether it is eligible, either way; no file and neither the
first nor the last entry is preferred. Which attempt it admitted, only for
an admitted target: one admission.json entry naming one of its own
attempts, archived, and one admission.tsv row naming it alike, the store's
latest with the earlier ones listed. Two entries, or a repeated row even
when its cells agree, leave an admitted target with no established attempt,
whichever comes first; it stays admitted and in the accounting, and supplies
no measurement and no configuration use. Check 8's mount checks then ran on
the established attempt and its document, which they do for every such
target before and apart from the surface checks, and found nothing; and
nothing is found against the attempt, the sessions that ran it and archived
its configuration, the configuration, or the admission as a whole. A target
whose admission is undetermined is counted in no admitted figure: its
repository's rate is unavailable and its configuration presence unknown,
with it named, rather than computed without it; its repository's boolean is
unscored with it named, unless a validated comparison of another admitted
target is changed, which establishes changed; and a repository whose only
targets are undetermined is an observation of no stratum (*Corpus figures*).
Each finding affects the target it concerns; other targets' selections
stand. The assessment, the selections, the populations and every figure do
not depend on the order of admission.json entries or admission.tsv rows; the
order of one target's findings in `findings.tsv` can follow the input's. A target whose surface
checks stopped early is no exception, so an unarchived or unreported
configuration never establishes "configured", and a verified configuration
is not lost to an unrelated surface finding. The runner's admission
observation is not that evidence: a finding against the observation alone,
or against admission.tsv's `configured` and `gates` cells, which restate
it, leaves the use established. Where the use is not established, the target is named and the
repository is unknown, in neither homogeneous group (`membership.tsv`,
`configured`; `repositories.tsv`, `configuration_unknown_targets`). A
configuration present under `configs/` is evidence of nothing until an
attempt names it: the last column of the first table
below counts the admitted targets whose attempt mounted each one, and the
command verifies, for every such attempt, that the archived bytes hash to
the digest, that the document reports that digest and declares exactly the
rules parsed from those bytes in §8's canonical order, and that the applied
and unmatched rules partition the declared ones, rule identity by rule
identity: each declared rule once, in one part, and no other rule. A count
of rules is never taken for that partition.

<!-- generated: configs -->
| Digest | Repository | Origin | Declared rules | Bytes | Canonical policy | Authority text, relayed in the archive and not authenticated | Admitted targets using it |
|---|---|---|---|---|---|---|---|
| 15dbbfbc2ccc | argo-cd | response | 1 | 105 | `{"ownership":{"first_party":["github.com/argoproj/argo-cd/gitops-engine/v3"]}}` | in `configs.tsv`, `authority_text` | 1: argo-cd-28 |
| 56844d419e08 | gatekeeper | response | 0 | 22 | `{"ownership":{}}` | in `configs.tsv`, `authority_text` | 2: gatekeeper-31, gatekeeper-32 |
| 6a3d88258019 | loki | response | 1 | 93 | `{"ownership":{"first_party":["github.com/grafana/loki/pkg/push"]}}` | in `configs.tsv`, `authority_text` | 4: loki-36, loki-37, loki-38, loki-39 |
| 865bcf4bf6a1 | cert-manager | response | 1 | 97 | `{"ownership":{"first_party":["github.com/cert-manager/cert-manager"]}}` | in `configs.tsv`, `authority_text` | 3: cert-manager-45, cert-manager-46, cert-manager-47 |
| a17d396283ca | jaeger | response | 0 | 24 | `{"ownership":{}}` | in `configs.tsv`, `authority_text` | 2: jaeger-48, jaeger-49 |
| ada8f4a0e9c6 | rook | response | 1 | 90 | `{"ownership":{"first_party":["github.com/rook/rook/pkg/apis"]}}` | in `configs.tsv`, `authority_text` | 1: rook-35 |
| b10430378d69 | nomad | response | 2 | 136 | `{"ownership":{"first_party":["github.com/hashicorp/nomad/api","github.com/hashicorp/nomad/jobspec2"]}}` | in `configs.tsv`, `authority_text` | 5: nomad-40, nomad-41, nomad-42, nomad-43, nomad-44 |
| c5983c85521a | etcd | response | 5 | 224 | `{"ownership":{"first_party":["go.etcd.io/etcd/api/v3","go.etcd.io/etcd/client/pkg/v3","go.etcd.io/etcd/client/v3","go.etcd.io/etcd/pkg/v3","go.etcd.io/etcd/server/v3"]}}` | in `configs.tsv`, `authority_text` | 3: etcd-01, etcd-02, etcd-03 |
| e64e683376af | external-secrets | response | 26 | 1996 | 26 rules; in full in configs.tsv | in `configs.tsv`, `authority_text` | 2: external-secrets-33, external-secrets-34 |
<!-- end: configs -->

<!-- generated: configured -->
| Target | Configuration | Bytes verified | Declared rules | `ownership_assertions` | Applied rules | Modules decided by assertion | Unmatched declarations |
|---|---|---|---|---|---|---|---|
| etcd-01 | c5983c85521a | yes | 5 | 5 | 5 | 5 | none |
| etcd-02 | c5983c85521a | yes | 5 | 5 | 4 | 4 | go.etcd.io/etcd/server/v3 -> first_party |
| etcd-03 | c5983c85521a | yes | 5 | 5 | 5 | 5 | none |
| argo-cd-28 | 15dbbfbc2ccc | yes | 1 | 1 | 1 | 1 | none |
| gatekeeper-31 | 56844d419e08 | yes | 0 | 0 | 0 | 0 | none |
| gatekeeper-32 | 56844d419e08 | yes | 0 | 0 | 0 | 0 | none |
| external-secrets-33 | e64e683376af | yes | 26 | 26 | 26 | 26 | none |
| external-secrets-34 | e64e683376af | yes | 26 | 26 | 2 | 2 | 24 declarations; listed in configurations.tsv |
| rook-35 | ada8f4a0e9c6 | yes | 1 | 1 | 1 | 1 | none |
| loki-36 | 6a3d88258019 | yes | 1 | 1 | 1 | 1 | none |
| loki-37 | 6a3d88258019 | yes | 1 | 1 | 1 | 1 | none |
| loki-38 | 6a3d88258019 | yes | 1 | 1 | 1 | 1 | none |
| loki-39 | 6a3d88258019 | yes | 1 | 1 | 1 | 1 | none |
| nomad-40 | b10430378d69 | yes | 2 | 2 | 2 | 2 | none |
| nomad-41 | b10430378d69 | yes | 2 | 2 | 1 | 1 | github.com/hashicorp/nomad/jobspec2 -> first_party |
| nomad-42 | b10430378d69 | yes | 2 | 2 | 0 | 0 | github.com/hashicorp/nomad/api -> first_party; github.com/hashicorp/nomad/jobspec2 -> first_party |
| nomad-43 | b10430378d69 | yes | 2 | 2 | 0 | 0 | github.com/hashicorp/nomad/api -> first_party; github.com/hashicorp/nomad/jobspec2 -> first_party |
| nomad-44 | b10430378d69 | yes | 2 | 2 | 0 | 0 | github.com/hashicorp/nomad/api -> first_party; github.com/hashicorp/nomad/jobspec2 -> first_party |
| cert-manager-45 | 865bcf4bf6a1 | yes | 1 | 1 | 1 | 1 | none |
| cert-manager-46 | 865bcf4bf6a1 | yes | 1 | 1 | 1 | 1 | none |
| cert-manager-47 | 865bcf4bf6a1 | yes | 1 | 1 | 1 | 1 | none |
| jaeger-48 | a17d396283ca | yes | 0 | 0 | 0 | 0 | none |
| jaeger-49 | a17d396283ca | yes | 0 | 0 | 0 | 0 | none |
<!-- end: configured -->

**Class D, by membership.** §14.3 analyses class D "with ownership
configuration active" (`spec/depmag_spec.md:3479`). The class D
repositories are listed by name from the manifest's class letters, not
counted, and for each of their admitted targets the command requires that
the admitted attempt ran under a configuration whose bytes are archived and
verified. The check runs beside the mount checks, before any surface check
can leave the target early, and the block gives each admitted class D
target its result: met, not met (a `class-d` finding), or not established
wherever the target's admission is undetermined or its configuration use is
not established, whether no validated admitted attempt and document exist or
a finding on what the use depends on leaves it so; not established is never
read as configuration absent, and a target whose admission is undetermined
is listed, never left out. No check assumes one configuration per
repository, and a repository whose targets used different digests is named
as such.

<!-- generated: class-d -->
Class D repositories, by membership from the manifest's class letters: 7: argo-cd, cert-manager, etcd, external-secrets, gatekeeper, jaeger, loki.

| Repository | Target | Admitted attempt | Configured | Configuration digest | Bytes archived under the digest | Check 9, a verified configuration active | Counted |
|---|---|---|---|---|---|---|---|
| etcd | etcd-01 | etcd-01/002 | yes | c5983c85521a | yes | met: a verified configuration was active | yes |
| etcd | etcd-02 | etcd-02/002 | yes | c5983c85521a | yes | met: a verified configuration was active | yes |
| etcd | etcd-03 | etcd-03/002 | yes | c5983c85521a | yes | met: a verified configuration was active | yes |
| argo-cd | argo-cd-28 | argo-cd-28/002 | yes | 15dbbfbc2ccc | yes | met: a verified configuration was active | yes |
| gatekeeper | gatekeeper-31 | gatekeeper-31/002 | yes | 56844d419e08 | yes | met: a verified configuration was active | yes |
| gatekeeper | gatekeeper-32 | gatekeeper-32/002 | yes | 56844d419e08 | yes | met: a verified configuration was active | yes |
| external-secrets | external-secrets-33 | external-secrets-33/002 | yes | e64e683376af | yes | met: a verified configuration was active | yes |
| external-secrets | external-secrets-34 | external-secrets-34/002 | yes | e64e683376af | yes | met: a verified configuration was active | yes |
| loki | loki-36 | loki-36/002 | yes | 6a3d88258019 | yes | met: a verified configuration was active | yes |
| loki | loki-37 | loki-37/002 | yes | 6a3d88258019 | yes | met: a verified configuration was active | yes |
| loki | loki-38 | loki-38/002 | yes | 6a3d88258019 | yes | met: a verified configuration was active | yes |
| loki | loki-39 | loki-39/002 | yes | 6a3d88258019 | yes | met: a verified configuration was active | yes |
| cert-manager | cert-manager-45 | cert-manager-45/002 | yes | 865bcf4bf6a1 | yes | met: a verified configuration was active | yes |
| cert-manager | cert-manager-46 | cert-manager-46/002 | yes | 865bcf4bf6a1 | yes | met: a verified configuration was active | yes |
| cert-manager | cert-manager-47 | cert-manager-47/002 | yes | 865bcf4bf6a1 | yes | met: a verified configuration was active | yes |
| jaeger | jaeger-48 | jaeger-48/002 | yes | a17d396283ca | yes | met: a verified configuration was active | yes |
| jaeger | jaeger-49 | jaeger-49/002 | yes | a17d396283ca | yes | met: a verified configuration was active | yes |

Class D repositories whose admitted targets used more than one configuration digest: none.
<!-- end: class-d -->

**Why each configured rerun was made.** The archived `purpose` and `reason`
of every configured attempt are reproduced, not rewritten, and each
configured rerun is set beside its subject's initial attempt: whether that
attempt's ownership was complete, how many unresolved local boundaries it
had, and how many modules it classified `local`. The *measurement signal*
column is read from those three values; whether the repository is class D
is read from the manifest. The archived `reason` is the same two-sentence
text for every configured attempt (the second table below); it names class D
policy
as the ground for the empty Gatekeeper and Jaeger configurations, and for
the other configured reruns it does not say which of the two grounds
applied, which is not decided here: a class D repository is configured
under §14.3 whatever its initial attempt showed. For a rerun with neither a
measurement signal nor a class D requirement, the archive records which
targets each configured collect session ran, as its flags in `sessions.tsv`,
and not who chose them or why.

<!-- generated: configured-reruns -->
| Kind | Subject | Class | Configured rerun | Configuration | Initial attempt | Initial `ownership_complete` | Initial `unresolved_local_boundaries` | Initial `local` modules | Measurement signal | Class D |
|---|---|---|---|---|---|---|---|---|---|---|
| target | etcd-01 | D | etcd-01/002 | c5983c85521a | etcd-01/001 | false | 3 | 4 | ownership incomplete | yes |
| target | etcd-02 | D | etcd-02/002 | c5983c85521a | etcd-02/001 | false | 2 | 4 | ownership incomplete | yes |
| target | etcd-03 | D | etcd-03/002 | c5983c85521a | etcd-03/001 | false | 3 | 5 | ownership incomplete | yes |
| target | argo-cd-28 | D | argo-cd-28/002 | 15dbbfbc2ccc | argo-cd-28/001 | false | 1 | 1 | ownership incomplete | yes |
| target | gatekeeper-31 | D | gatekeeper-31/002 | 56844d419e08 | gatekeeper-31/001 | true | 0 | 0 | none | yes |
| target | gatekeeper-32 | D | gatekeeper-32/002 | 56844d419e08 | gatekeeper-32/001 | true | 0 | 0 | none | yes |
| target | external-secrets-33 | D | external-secrets-33/002 | e64e683376af | external-secrets-33/001 | false | 15 | 26 | ownership incomplete | yes |
| target | external-secrets-34 | D | external-secrets-34/002 | e64e683376af | external-secrets-34/001 | false | 2 | 2 | ownership incomplete | yes |
| target | rook-35 | A | rook-35/002 | ada8f4a0e9c6 | rook-35/001 | false | 1 | 1 | ownership incomplete | no |
| target | loki-36 | D | loki-36/002 | 6a3d88258019 | loki-36/001 | true | 0 | 1 | local module reached | yes |
| target | loki-37 | D | loki-37/002 | 6a3d88258019 | loki-37/001 | true | 0 | 1 | local module reached | yes |
| target | loki-38 | D | loki-38/002 | 6a3d88258019 | loki-38/001 | true | 0 | 1 | local module reached | yes |
| target | loki-39 | D | loki-39/002 | 6a3d88258019 | loki-39/001 | true | 0 | 1 | local module reached | yes |
| target | nomad-40 | B | nomad-40/002 | b10430378d69 | nomad-40/001 | false | 1 | 2 | ownership incomplete | no |
| target | nomad-41 | B | nomad-41/002 | b10430378d69 | nomad-41/001 | false | 1 | 1 | ownership incomplete | no |
| target | nomad-42 | B | nomad-42/002 | b10430378d69 | nomad-42/001 | true | 0 | 0 | none | no |
| target | nomad-43 | B | nomad-43/002 | b10430378d69 | nomad-43/001 | true | 0 | 0 | none | no |
| target | nomad-44 | B | nomad-44/002 | b10430378d69 | nomad-44/001 | true | 0 | 0 | none | no |
| target | cert-manager-45 | D | cert-manager-45/002 | 865bcf4bf6a1 | cert-manager-45/001 | false | 1 | 1 | ownership incomplete | yes |
| target | cert-manager-46 | D | cert-manager-46/002 | 865bcf4bf6a1 | cert-manager-46/001 | false | 1 | 1 | ownership incomplete | yes |
| target | cert-manager-47 | D | cert-manager-47/002 | 865bcf4bf6a1 | cert-manager-47/001 | false | 1 | 1 | ownership incomplete | yes |
| target | jaeger-48 | D | jaeger-48/002 | a17d396283ca | jaeger-48/001 | true | 0 | 0 | none | yes |
| target | jaeger-49 | D | jaeger-49/002 | a17d396283ca | jaeger-49/001 | true | 0 | 0 | none | yes |
| aggregate | etcd | D | etcd/002 | c5983c85521a | etcd/001 | false | 3 | 4 | ownership incomplete | yes |
| aggregate | argo-cd | D | argo-cd/002 | 15dbbfbc2ccc | argo-cd/001 | false | 1 | 1 | ownership incomplete | yes |
| aggregate | gatekeeper | D | gatekeeper/002 | 56844d419e08 | gatekeeper/001 | true | 0 | 0 | none | yes |
| aggregate | external-secrets | D | external-secrets/002 | e64e683376af | external-secrets/001 | false | 15 | 26 | ownership incomplete | yes |
| aggregate | rook | A | rook/002 | ada8f4a0e9c6 | rook/001 | false | 1 | 1 | ownership incomplete | no |
| aggregate | loki | D | loki/002 | 6a3d88258019 | loki/001 | true | 0 | 1 | local module reached | yes |
| aggregate | nomad | B | nomad/002 | b10430378d69 | nomad/001 | false | 1 | 2 | ownership incomplete | no |
| aggregate | jaeger | D | jaeger/002 | a17d396283ca | jaeger/001 | true | 0 | 0 | none | yes |
<!-- end: configured-reruns -->

<!-- generated: rerun-reasons -->
| Configured attempts | `reason`, verbatim |
|---|---|
| 31 | `Owner-approved ownership configuration following initial review; preserve all initial attempts. Empty Gatekeeper/Jaeger configurations satisfy class D active-configuration policy.` |
<!-- end: rerun-reasons -->

**Authority.** The evidence files state their authority in words. The
archive supplies no structured category, and the command derives nothing
from those words: `configs.tsv` carries each verbatim, as `authority_text`,
with each host path in it reduced to its base name, and the first table of
this section points to it. Matching words in that text would authenticate
no approval, and nothing here does so. What follows is a manual reading of
the archived text, labelled as such:

- **Read in a committed record.** External-secrets' configuration cites the
  owner's ruling of 2026-10-13 in the registration, under the heading
  "Ownership configuration — authorship **Ruled by the owner**
  (2026-10-13); need not established"
  (`docs/implementation/CORPUS-REGISTRATION.md:#`), which "decides
  authorship, not reach". `TestConfigurationAuthorityEvidence` reads that
  evidence file from the archive, when the archive is present, and requires
  its `authority` to quote the heading's text before its semicolon, emphasis
  aside, and the registration still to carry the whole heading; that holds
  this description to the archived text and authenticates nothing.
- **Relayed from the owner's conversation of 2026-10-16.** The other
  configurations rest on an approval the owner gave in the session
  conversation of 2026-10-16, after reviewing a decisions file outside the
  repository. The archived evidence is, for each, the member
  `ownership/configs/<digest>/evidence.json` of the archive
  `ownership-20261016T164700Z.tar.gz`, SHA-256 in the *Evidence* block, in
  its `authority` field, which says of itself that it "is not a citation to
  a committed owner brief". No committed owner-authored approval exists for
  them, and this record does not supply one. The relay is recorded here with
  its archived evidence, the convention the registration follows for
  rulings that reached it through session briefs, of which it says "they are
  not read from a committed record of the owner's own words"
  (`docs/implementation/CORPUS-REGISTRATION.md:#`).

**Manual observation, not used in any figure.** Read by hand from the
`modules` of `attempts/etcd-01/001/stdout` and `attempts/etcd-01/002/stdout`
in the archive: in etcd-01 the server rule applies to the target's own
module, whose class is first-party in the unconfigured attempt as well, but
whose `decided_by` there is `target` and in the configured attempt is
`assertion`. The class was unchanged; the provenance changed. Read by hand
in the same way from the `modules` of `attempts/external-secrets-33/001/stdout`,
`attempts/external-secrets-34/001/stdout` and
`aggregates/external-secrets/001/stdout`: external-secrets' declarations
are the modules those three unconfigured documents record as `local`.
Neither observation enters a generated table.

## Per-target results

**Retention, §14.1.** A root is retained when, after its entry edges are
cut, a package of its module is still reachable, and the statistic
separates the two causes: "Only the first counts as co-ownership"
(`spec/depmag_spec.md:3412`). A `surface` document does not carry §3.3's
`root_still_reachable` or `root_owners_after`, so retention is derived from
the owner sets it does carry, §8.4's `owners(p)` "as the roots whose
`reachable_packages` contain `p`" (`spec/depmag_spec.md:2577–2578`): a root
is retained *through another root* exactly when another root's
`reachable_packages` hold a package of the root's own module; *only via a
local boundary* exactly when, with ownership complete, the root's own
`retained_via_local` holds a package of its module and no other root's reach
does; *not retained* otherwise. The equivalence's proof, under its stated
assumption of complete ownership, is in `internal/corpusreport/retention.go`,
and it is tested where the analyzer's own values exist: on every
complete-ownership fixture target of `internal/collect`'s impact matrix, each
root's derived class equals the class read off that root's
`RootOwnersAfter` and `RootStillReachable`, whose definition reads
"RootStillReachable ⟺ ∃ p ∈ after with module(p) = X"
(`internal/model/model.go:427`), root by root
(`TestRetentionAgreesWithImpact`). This is a derivation from values the
documents carry, not a direct `impact` measurement on these targets, and
no `impact` payload was read. The weaker reading, a root's own
`retained_by_root` holding a package of its module, is shown in
`targets.tsv` for comparison and nothing is computed from it.

<!-- generated: retention-counts -->
| Quantity | Value | Members |
|---|---|---|
| Validated targets | 48 | `targets.tsv` |
| With `ownership_complete` true | 48 | every validated target, by check 7 |
| With a root whose `S_X^local` is non-empty | 0 | none |
| Roots retained only via a local boundary (Σ) | 0 | `retained_only_via_local` |
| Zero-root targets | 2 | containerd-13, flannel-27 |
| Targets where the weaker `retained_by_root` reading counts fewer co-owned roots | 20 | etcd-01, restic-05, containerd-08, containerd-12, caddy-23, flannel-26, gatekeeper-31, external-secrets-33, loki-36, loki-37, loki-39, nomad-40, nomad-42, nomad-43, nomad-44, cert-manager-45, cert-manager-46, cert-manager-47, jaeger-48, jaeger-49 |
<!-- end: retention-counts -->

A target with no direct root is admitted, contributes to neither side of a
pooled ratio and has no rate of its own; with no root it has no external
package surface, so its §14.5 ratio is N/A, reported as a zero target
surface unless an aggregate condition takes precedence (*§14.5*); its §14.6
verdict can still be scored, which §14.6 provides for: "A ratio of `N/A`
from zero external surface can accompany a scored `changed` or `unchanged`
verdict" (`spec/depmag_spec.md:3728–3730`). The local-only cause is
exercised end to end on a synthetic store whose one root is retained only
via a local boundary and is counted in its repository's and its stratum's
denominator and in neither numerator (`TestLocalOnlyRetentionEndToEnd`).

<!-- generated: targets -->
| Target | Class | Configured | External packages | External modules | Direct roots | Retained through another root | Retained only via local | Not retained | §14.6 verdict | §14.5 ratio (aggregate/target) |
|---|---|---|---|---|---|---|---|---|---|---|
| etcd-01 | D | yes, c5983c85521a | 263 | 55 | 34 | 12 | 0 | 22 | changed | 296/263 = 1.1255 |
| etcd-02 | D | yes, c5983c85521a | 159 | 30 | 15 | 3 | 0 | 12 | changed | 296/159 = 1.8616 |
| etcd-03 | D | yes, c5983c85521a | 221 | 47 | 22 | 6 | 0 | 16 | changed | 296/221 = 1.3394 |
| fzf-04 | A | no | 8 | 6 | 6 | 1 | 0 | 5 | unchanged | 8/8 = 1.0000 |
| restic-05 | A | no | 602 | 85 | 30 | 12 | 0 | 18 | changed | 638/602 = 1.0598 |
| viper-06 | C | no | 28 | 11 | 9 | 1 | 0 | 8 | not_applicable | not_applicable: class C |
| testify-07 | C | no | 2 | 2 | 2 | 0 | 0 | 2 | not_applicable | not_applicable: class C |
| containerd-08 | B | no | 555 | 124 | 75 | 31 | 0 | 44 | changed | 581/555 = 1.0468 |
| containerd-09 | B | no | 287 | 67 | 42 | 18 | 0 | 24 | changed | 581/287 = 2.0244 |
| containerd-10 | B | no | 242 | 53 | 33 | 13 | 0 | 20 | changed | 581/242 = 2.4008 |
| containerd-11 | B | no | 170 | 31 | 20 | 11 | 0 | 9 | changed | 581/170 = 3.4176 |
| containerd-12 | B | no | 312 | 79 | 48 | 21 | 0 | 27 | changed | 581/312 = 1.8622 |
| containerd-13 | B | no | 0 | 0 | 0 | 0 | 0 | 0 | changed | N/A: target has zero external package surface |
| containerd-14 | B | no | 34 | 1 | 1 | 0 | 0 | 1 | changed | 581/34 = 17.0882 |
| containerd-15 | B | no | 30 | 2 | 1 | 0 | 0 | 1 | changed | 581/30 = 19.3667 |
| containerd-16 | B | no | 141 | 23 | 14 | 6 | 0 | 8 | changed | 581/141 = 4.1206 |
| containerd-17 | B | no | 142 | 23 | 14 | 6 | 0 | 8 | changed | 581/142 = 4.0915 |
| containerd-18 | B | no | 60 | 9 | 2 | 0 | 0 | 2 | changed | 581/60 = 9.6833 |
| containerd-19 | B | no | 184 | 34 | 25 | 13 | 0 | 12 | changed | 581/184 = 3.1576 |
| containerd-20 | B | no | 4 | 3 | 1 | 0 | 0 | 1 | changed | 581/4 = 145.2500 |
| containerd-21 | B | no | 73 | 20 | 18 | 7 | 0 | 11 | changed | 581/73 = 7.9589 |
| caddy-23 | A | no | 745 | 159 | 52 | 30 | 0 | 22 | unchanged | 745/745 = 1.0000 |
| goreleaser-24 | A | no | 1449 | 322 | 51 | 26 | 0 | 25 | changed | 1496/1449 = 1.0324 |
| nats-server-25 | A | no | 24 | 9 | 8 | 2 | 0 | 6 | unchanged | 24/24 = 1.0000 |
| flannel-26 | B | no | 510 | 74 | 23 | 9 | 0 | 14 | changed | 510/510 = 1.0000 |
| flannel-27 | B | no | 0 | 0 | 0 | 0 | 0 | 0 | changed | N/A: target has zero external package surface |
| argo-cd-28 | D | yes, 15dbbfbc2ccc | 1862 | 272 | 124 | 73 | 0 | 51 | changed | 1894/1862 = 1.0172 |
| gitea-29 | A | no | 715 | 209 | 93 | 36 | 0 | 57 | changed | 733/715 = 1.0252 |
| helm-30 | A | no | 897 | 120 | 39 | 20 | 0 | 19 | changed | 1195/897 = 1.3322 |
| gatekeeper-31 | D | yes, 56844d419e08 | 1300 | 129 | 37 | 26 | 0 | 11 | changed | 1357/1300 = 1.0438 |
| gatekeeper-32 | D | yes, 56844d419e08 | 1089 | 106 | 24 | 17 | 0 | 7 | changed | 1357/1089 = 1.2461 |
| external-secrets-33 | D | yes, e64e683376af | 1334 | 208 | 69 | 35 | 0 | 34 | changed | 1334/1334 = 1.0000 |
| external-secrets-34 | D | yes, e64e683376af | 607 | 77 | 18 | 7 | 0 | 11 | changed | 1334/607 = 2.1977 |
| rook-35 | A | yes, ada8f4a0e9c6 | 991 | 152 | 43 | 20 | 0 | 23 | changed | 1087/991 = 1.0969 |
| loki-36 | D | yes, 6a3d88258019 | 1494 | 326 | 109 | 63 | 0 | 46 | changed | 1574/1494 = 1.0535 |
| loki-37 | D | yes, 6a3d88258019 | 1496 | 328 | 110 | 63 | 0 | 47 | changed | 1574/1496 = 1.0521 |
| loki-38 | D | yes, 6a3d88258019 | 604 | 160 | 49 | 25 | 0 | 24 | changed | 1574/604 = 2.6060 |
| loki-39 | D | yes, 6a3d88258019 | 1392 | 308 | 90 | 54 | 0 | 36 | changed | 1574/1392 = 1.1307 |
| nomad-40 | B | yes, b10430378d69 | 1259 | 311 | 128 | 65 | 0 | 63 | changed | 1260/1259 = 1.0008 |
| nomad-41 | B | yes, b10430378d69 | 6 | 5 | 5 | 0 | 0 | 5 | changed | 1260/6 = 210.0000 |
| nomad-42 | B | yes, b10430378d69 | 390 | 133 | 64 | 31 | 0 | 33 | changed | 1260/390 = 3.2308 |
| nomad-43 | B | yes, b10430378d69 | 301 | 102 | 48 | 24 | 0 | 24 | changed | 1260/301 = 4.1860 |
| nomad-44 | B | yes, b10430378d69 | 309 | 104 | 51 | 26 | 0 | 25 | changed | 1260/309 = 4.0777 |
| cert-manager-45 | D | yes, 865bcf4bf6a1 | 1252 | 173 | 40 | 19 | 0 | 21 | undefined | undefined: §14.5 exception |
| cert-manager-46 | D | yes, 865bcf4bf6a1 | 853 | 93 | 16 | 12 | 0 | 4 | undefined | undefined: §14.5 exception |
| cert-manager-47 | D | yes, 865bcf4bf6a1 | 644 | 74 | 16 | 11 | 0 | 5 | undefined | undefined: §14.5 exception |
| jaeger-48 | D | yes, a17d396283ca | 2241 | 329 | 95 | 52 | 0 | 43 | changed | 2255/2241 = 1.0062 |
| jaeger-49 | D | yes, a17d396283ca | 1574 | 175 | 50 | 30 | 0 | 20 | changed | 2255/1574 = 1.4327 |
<!-- end: targets -->

## Repository aggregates

The aggregate is a §14.5 diagnostic, "not an admitted observation"
(`spec/depmag_spec.md:3675`): none is counted among the admitted targets.
For each application repository with a registered aggregate command, the
aggregate paired with each of its targets is the latest aggregate attempt
under that target's configuration; its document's `target` is the
registered command rendered from the same analysis root rule as the
targets', which the command holds to the main module root of each of the
repository's targets where no workspace is in effect; its context is the
registered one; its `first_party_modules` is the union of its targets'
expected sets; its `ownership_complete` and the roots retaining via a local
boundary are recorded beside its figures, since an incomplete aggregate
makes its ratios N/A and its comparison unscored. The repositories with an
aggregate are listed by membership, from the manifest and from the store,
and the two lists compared. Cert-manager has none under §14.5's explicit
exception; the class C repositories have none.

<!-- generated: aggregates -->
| Repository | Aggregate status | Attempt | Configuration | Ownership complete | Roots retaining via local | External packages | Direct roots |
|---|---|---|---|---|---|---|---|
| etcd | available | etcd/002 | c5983c85521a | true | 0 | 296 | 38 |
| fzf | available | fzf/001 | none | true | 0 | 8 | 6 |
| restic | available | restic/001 | none | true | 0 | 638 | 31 |
| viper | not_applicable | - | none | - | - | - | - |
| testify | not_applicable | - | none | - | - | - | - |
| containerd | available | containerd/001 | none | true | 0 | 581 | 81 |
| caddy | available | caddy/001 | none | true | 0 | 745 | 52 |
| goreleaser | available | goreleaser/001 | none | true | 0 | 1496 | 54 |
| nats-server | available | nats-server/001 | none | true | 0 | 24 | 8 |
| flannel | available | flannel/001 | none | true | 0 | 510 | 24 |
| argo-cd | available | argo-cd/002 | 15dbbfbc2ccc | true | 0 | 1894 | 127 |
| gitea | available | gitea/001 | none | true | 0 | 733 | 96 |
| helm | available | helm/001 | none | true | 0 | 1195 | 42 |
| gatekeeper | available | gatekeeper/002 | 56844d419e08 | true | 0 | 1357 | 44 |
| external-secrets | available | external-secrets/002 | e64e683376af | true | 0 | 1334 | 69 |
| rook | available | rook/002 | ada8f4a0e9c6 | true | 0 | 1087 | 45 |
| loki | available | loki/002 | 6a3d88258019 | true | 0 | 1574 | 126 |
| nomad | available | nomad/002 | b10430378d69 | true | 0 | 1260 | 128 |
| cert-manager | undefined | - | 865bcf4bf6a1 | - | - | - | - |
| jaeger | available | jaeger/002 | a17d396283ca | true | 0 | 2255 | 113 |
<!-- end: aggregates -->

<!-- generated: available-aggregates -->
- Repositories whose registration names an aggregate command: 17: argo-cd, caddy, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook.
- Repositories whose paired aggregate is available in the store: 17: argo-cd, caddy, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook.
- Comparison by membership: the two lists are equal.
- Available aggregates with incomplete ownership: none; with a root retaining via a local boundary: none.
<!-- end: available-aggregates -->

## Per-repository results

A repository's rate is §14.2's: "A repository's rate is the pooled ratio
over its admitted targets" (`spec/depmag_spec.md:3460`), its co-owned roots
over its direct roots summed over its targets, never a mean of target
rates; a repository all of whose admitted targets have no roots "remains
listed as admitted with rate `N/A`; it is excluded from the rate median's
denominator and is never scored 0%" (`:3463–3464`). Both are accounted over
every target the runner admitted, not over the targets this command could
validate: where an admitted target is not validated, the repository's rate
is unavailable, naming the target, and is in neither the median nor the
pooled rate, rather than a full rate computed from fewer targets. Target
scoping is ADR-0005's per-repository boolean over every admitted target:
changed where at least one validated comparison is changed, whatever another
admitted target lacks; unchanged only where every admitted target has a
validated comparison scored unchanged; otherwise unscored, naming each
admitted target that lacks one and what it lacks, excluded from the
criterion's denominator and never counted as unchanged. A target whose
admission is undetermined is not an admitted target: it prevents unchanged,
named as lacking, and never erases a changed comparison of another.
`repositories.tsv`'s `targets_compared` counts the repository's
runner-admitted targets the boolean is read over, validated or not and with
a comparison row or without one; the column's name does not mean that each
was compared. Where the boolean is unscored, its reason names each of them
that lacks a scored comparison; where it is changed, one validated
comparison scored changed established it, and the others are not named
whatever they lack. `targets_scored` is those with a validated scored
comparison, and `targets_changed` those changed: the boolean is changed
exactly where `targets_changed` is at least one. A target whose admission is undetermined
is in none of the three. Where the boolean is not read, a §14.5 exception or
class C, all three are 0, which is no measured zero, and the *repositories*
block gives no count beside the boolean. It is not the ratio,
since "The boolean is a separate quantity, and an N/A ratio does not make it
N/A" (`docs/decisions/ADR-0005-corpus-sample-unit.md:#`).

The column of §14.5 ratio medians and ranges is a **descriptive
presentation, not a specification requirement**: the median of the
repository's defined target ratios and their range, the range's ends given
as aggregate/target counts, with the defined and undefined counts. ADR-0005
mentions a summary without defining one, and §14.5's phrase "the
repository has no §14.5 ratio summary" (`spec/depmag_spec.md:3682`)
presupposes one; any normative definition is the owner's (*Findings*).

<!-- generated: repositories -->
| Repository | Class | Composition row | Configuration | Admitted / validated / preflight-passing targets | Zero-root targets | Direct roots (Σ), validated targets | Co-owned (Σ) | Retained only via local (Σ) | Repository rate | Target scoping | Descriptive presentation: median and range of §14.5 ratios | Ratios defined / undefined |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| argo-cd | D | multi-binary or monorepo | configured | 1 / 1 / 1 | 0 | 124 | 73 | 0 | 73/124 = 58.87% | changed (1 of 1 admitted targets changed) | median 1.0172, from argo-cd-28 1894/1862; range 1894/1862 to 1894/1862 | 1 / 0 |
| caddy | A | services / APIs | unconfigured | 1 / 1 / 1 | 0 | 52 | 30 | 0 | 30/52 = 57.69% | unchanged (0 of 1 admitted targets changed) | median 1.0000, from caddy-23 745/745; range 745/745 to 745/745 | 1 / 0 |
| cert-manager | D | controller / operator | configured | 3 / 3 / 3 | 0 | 72 | 42 | 0 | 42/72 = 58.33% | undefined: §14.5 exception | undefined: §14.5 exception; no aggregate ratio | 0 / 3 |
| containerd | B | multi-binary or monorepo | unconfigured | 14 / 14 / 14 | 1 | 294 | 126 | 0 | 126/294 = 42.86% | changed (14 of 14 admitted targets changed) | median 4.0915, from containerd-17 581/142; range 581/555 to 581/4 | 13 / 1 |
| etcd | D | services / APIs | configured | 3 / 3 / 3 | 0 | 71 | 21 | 0 | 21/71 = 29.58% | changed (3 of 3 admitted targets changed) | median 1.3394, from etcd-03 296/221; range 296/263 to 296/159 | 3 / 0 |
| external-secrets | D | controller / operator | configured | 2 / 2 / 2 | 0 | 87 | 42 | 0 | 42/87 = 48.28% | changed (2 of 2 admitted targets changed) | median 1.5988, from external-secrets-33 1334/1334; external-secrets-34 1334/607; range 1334/1334 to 1334/607 | 2 / 0 |
| flannel | B | cloud / infrastructure agents | unconfigured | 2 / 2 / 2 | 1 | 23 | 9 | 0 | 9/23 = 39.13% | changed (2 of 2 admitted targets changed) | median 1.0000, from flannel-26 510/510; range 510/510 to 510/510 | 1 / 1 |
| fzf | A | CLI tools | unconfigured | 1 / 1 / 1 | 0 | 6 | 1 | 0 | 1/6 = 16.67% | unchanged (0 of 1 admitted targets changed) | median 1.0000, from fzf-04 8/8; range 8/8 to 8/8 | 1 / 0 |
| gatekeeper | D | controller / operator | configured | 2 / 2 / 2 | 0 | 61 | 43 | 0 | 43/61 = 70.49% | changed (2 of 2 admitted targets changed) | median 1.1450, from gatekeeper-31 1357/1300; gatekeeper-32 1357/1089; range 1357/1300 to 1357/1089 | 2 / 0 |
| gitea | A | services / APIs | unconfigured | 1 / 1 / 1 | 0 | 93 | 36 | 0 | 36/93 = 38.71% | changed (1 of 1 admitted targets changed) | median 1.0252, from gitea-29 733/715; range 733/715 to 733/715 | 1 / 0 |
| goreleaser | A | CLI tools | unconfigured | 1 / 1 / 1 | 0 | 51 | 26 | 0 | 26/51 = 50.98% | changed (1 of 1 admitted targets changed) | median 1.0324, from goreleaser-24 1496/1449; range 1496/1449 to 1496/1449 | 1 / 0 |
| helm | A | CLI tools | unconfigured | 1 / 1 / 1 | 0 | 39 | 20 | 0 | 20/39 = 51.28% | changed (1 of 1 admitted targets changed) | median 1.3322, from helm-30 1195/897; range 1195/897 to 1195/897 | 1 / 0 |
| jaeger | D | observability | configured | 2 / 2 / 2 | 0 | 145 | 82 | 0 | 82/145 = 56.55% | changed (2 of 2 admitted targets changed) | median 1.2195, from jaeger-48 2255/2241; jaeger-49 2255/1574; range 2255/2241 to 2255/1574 | 2 / 0 |
| loki | D | observability | configured | 4 / 4 / 4 | 0 | 358 | 205 | 0 | 205/358 = 57.26% | changed (4 of 4 admitted targets changed) | median 1.0921, from loki-36 1574/1494; loki-39 1574/1392; range 1574/1496 to 1574/604 | 4 / 0 |
| nats-server | A | services / APIs | unconfigured | 1 / 1 / 1 | 0 | 8 | 2 | 0 | 2/8 = 25.00% | unchanged (0 of 1 admitted targets changed) | median 1.0000, from nats-server-25 24/24; range 24/24 to 24/24 | 1 / 0 |
| nomad | B | cloud / infrastructure agents | configured | 5 / 5 / 5 | 0 | 296 | 146 | 0 | 146/296 = 49.32% | changed (5 of 5 admitted targets changed) | median 4.0777, from nomad-44 1260/309; range 1260/1259 to 1260/6 | 5 / 0 |
| restic | A | CLI tools | unconfigured | 1 / 1 / 1 | 0 | 30 | 12 | 0 | 12/30 = 40.00% | changed (1 of 1 admitted targets changed) | median 1.0598, from restic-05 638/602; range 638/602 to 638/602 | 1 / 0 |
| rook | A | controller / operator | configured | 1 / 1 / 1 | 0 | 43 | 20 | 0 | 20/43 = 46.51% | changed (1 of 1 admitted targets changed) | median 1.0969, from rook-35 1087/991; range 1087/991 to 1087/991 | 1 / 0 |
| testify | C | libraries | unconfigured | 1 / 1 / 1 | 0 | 2 | 0 | 0 | 0/2 = 0.00% | not_applicable: class C | not_applicable: class C | 0 / 0 |
| viper | C | libraries | unconfigured | 1 / 1 / 1 | 0 | 9 | 1 | 0 | 1/9 = 11.11% | not_applicable: class C | not_applicable: class C | 0 / 0 |

Repositories with the descriptive median-and-range presentation: 17: argo-cd, caddy, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook; without: 3: cert-manager, testify, viper.
<!-- end: repositories -->

## Corpus figures

The repository is the unit: each figure below counts each repository once,
whatever its target count, "one data point per repository, whatever its
target count, and only where it retains an admitted target"
(`spec/depmag_spec.md:3608–3610`). Class C is reported apart from the
applications. Every rate's denominator is drawn from the admitted
repositories of its stratum with the rate defined, their number for a
median and their direct roots for the pooled root-level rate, and the
repositories excluded as undefined are named. Beside each denominator stand the stratum's admitted
repositories and targets and the preflight-passing repositories and
patterns of the population it is drawn from, as ADR-0005 has it, "Every
denominator states the admitted count beside the preflight-passing count"
(`docs/decisions/ADR-0005-corpus-sample-unit.md:#`): that population is the
stratum itself for the application set, a class, a composition row and
class C, and the application set, class or row it is part of for a
configuration group or part, since configuration presence is read from
admitted attempts and is not defined for a pattern that was not admitted.
Every collected pattern of this archive was admitted, so the two counts are
equal wherever the population is the stratum itself, the application set,
each class, each composition row and class C. For a configuration group or
part, its admitted counts are its own members' and its preflight-passing
counts are those of the population it is part of, labelled so, since which
configuration group a pattern belongs to was not known before admission;
the two differ here for every such group, none of which holds its whole
population, and would agree for one that did. Both are given, and neither replaces the denominator §14.2
requires. Each figure gives its own denominator beside them, named and
generated apart: for a median, the repositories with a defined rate, the
subgroup's admitted repositories and the identified parent population's
preflight-passing repositories; none stands for another, and a subgroup's
admitted count over its parent's preflight count is no admission rate.
*Provenance of the preceding sentence, and of keeping the parent
population's counts labelled as above: an owner direction relayed through
this session on 2026-10-22; not a committed record of the owner's own
words, and not a specification amendment or an ADR.* How each figure names
its denominator is the record's: a median gives the repositories with a
defined rate ("over N with a defined rate"); the pooled root-level rate,
a ratio of roots, gives its own denominator, the direct roots of those
repositories, beside its fraction ("of R direct roots over N with a
defined rate" in *two-readings*, the roots in *criteria*, and the
definition in the *strata* heading, whose rate-defined column gives the
repositories); the target-scoping criterion gives the repositories with a
scored boolean. A repository whose rate is unavailable adds no root to the
pooled rate, and one with no root has none to add. Two rules of the specification apply to small groups, and each
is applied on its own. §14.4: "Groups smaller than four repositories are
descriptive" (`spec/depmag_spec.md:3618`); every such group's bands are
labelled *descriptive* in the tables and blocks below, by the group's
number of repositories. §14.2: "Sensitivity is leave-one-repository-out
within each figure's eligible stratum. Where fewer than four repositories
have the quantity defined, the check reports `N/A` with the stratum's size"
(`:3466–3468`); it is applied by the number of repositories for which the
rate is defined, and the cell gives that number and the stratum's size. The
origin pool "is not an outcome stratum" (`:3619`). Every median is the conventional one, the
middle value of an odd count and the arithmetic mean of the two middle
values of an even count; each is computed and banded from unrounded values
and rounded only where printed, and the observation or observations it is
read from are named with their exact values. The bands are §14.2's,
"< 10%" rare, "10% – 25%" inconclusive, "> 25%" common
(`spec/depmag_spec.md:3448–3450`), both boundaries belonging to the
inconclusive band; and "Pooled and median disagreeing is itself a finding"
(`:3443`), which the strata table reports per stratum; it is a statistical
finding about the figures and invalidates no input. The separated reading
is labelled by its operational definition, configuration present or
absent. A stratum whose repositories are some configured and some
unconfigured is labelled split and also reported in its configured and
unconfigured parts, each a stratum with its own floor; one with a mixed or
unknown repository is labelled not homogeneous, naming that repository and
its reason, and that repository is in neither part; the summary under the
table names each such stratum's repositories in neither part and why. A repository whose admitted targets are some configured and
some unconfigured is itself mixed: it is one repository observation, of the
combined reading, and under the separated reading it is in neither the
configured nor the unconfigured group, because assigning it to either would
pool configured and unconfigured results within that group, and splitting
it would make two observations of one repository. A mixed repository with
an admitted target whose use is not established names that target too:
its mixture is demonstrated and what remains unknown is kept. It is named as
excluded in both groups' criteria, and any figure combining its configured
and unconfigured results is subject to the open question below. The strata
table still gives the mixed, and the unknown, application repositories a
row each, with figures: those rows are diagnostics of the combined reading,
conditional on it and labelled so, and not separated groups. This archive
has no such repository (the *two-readings* block). A registered repository
with no admitted target is listed in the registration, the accounting and
`repositories.tsv`, and is a member of no stratum: §14.4 makes the
repository a data point "only where it retains an admitted target"
(`spec/depmag_spec.md:3609–3610`), so it adds to no group's size, no
descriptive label and no configuration part. A repository whose only
targets' admission is undetermined is a member of no stratum either, since
whether it is an observation is not established: it is named beside each
stratum of its registered population (the strata table's *Admission
undetermined* column), in the *two-readings* and *scoping-denominators*
blocks, and in every criterion's exclusions. A repository with an admitted
target whose rate is unavailable or N/A stays a member, listed undefined
with its reason. This archive has no repository without an admitted target
(the *preflight-and-admitted* block). The leave-one-repository-out values,
per repository left out and with their middle rates, are in
`sensitivity.tsv`.

<!-- generated: strata -->
| Stratum | Configuration | Repositories | Admitted beside preflight-passing (ADR-0005, point 4) | Admission undetermined, in no group | Rate defined / undefined | Median per-repository rate (band), from its middle rate(s) | Pooled root-level rate: co-owned over the direct roots of the repositories with a defined rate (band) | Band disagreement | Leave-one-repository-out |
|---|---|---|---|---|---|---|---|---|---|
| application | split: configured application; unconfigured application | 18 | 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing | none | 18 / 0 | 48.80% (common), from external-secrets 42/87; nomad 146/296 | 936/1853 = 50.51% (common) | no | median 48.28% to 49.32% (common); pooled 48.90% to 51.96% (common) |
| class A | split: class A, configured; class A, unconfigured | 8 | 8 repositories and 8 targets admitted, and 8 repositories and 8 targets preflight-passing | none | 8 / 0 | 43.26% (common), from restic 12/30; rook 20/43 | 147/322 = 45.65% (common) | no | median 40.00% to 46.51% (common); pooled 43.33% to 48.47% (common) |
| class A, configured | configured part of class A | 1 | 1 repository and 1 target admitted, and 8 repositories and 8 targets preflight-passing of class A, the population it is drawn from | none | 1 / 0 | 46.51% (common, descriptive), from rook 20/43 | 20/43 = 46.51% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| class A, unconfigured | unconfigured part of class A | 7 | 7 repositories and 7 targets admitted, and 8 repositories and 8 targets preflight-passing of class A, the population it is drawn from | none | 7 / 0 | 40.00% (common), from restic 12/30 | 127/279 = 45.52% (common) | no | median 39.35% to 45.49% (common); pooled 42.73% to 48.92% (common) |
| class B | split: class B, configured; class B, unconfigured | 3 | 3 repositories and 21 targets admitted, and 3 repositories and 21 targets preflight-passing | none | 3 / 0 | 42.86% (common, descriptive), from containerd 126/294 | 281/613 = 45.84% (common, descriptive) | no | N/A: 3 repositories with a defined rate in a stratum of 3 |
| class B, configured | configured part of class B | 1 | 1 repository and 5 targets admitted, and 3 repositories and 21 targets preflight-passing of class B, the population it is drawn from | none | 1 / 0 | 49.32% (common, descriptive), from nomad 146/296 | 146/296 = 49.32% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| class B, unconfigured | unconfigured part of class B | 2 | 2 repositories and 16 targets admitted, and 3 repositories and 21 targets preflight-passing of class B, the population it is drawn from | none | 2 / 0 | 40.99% (common, descriptive), from flannel 9/23; containerd 126/294 | 135/317 = 42.59% (common, descriptive) | no | N/A: 2 repositories with a defined rate in a stratum of 2 |
| class D | homogeneous: configuration present | 7 | 7 repositories and 17 targets admitted, and 7 repositories and 17 targets preflight-passing | none | 7 / 0 | 57.26% (common), from loki 205/358 | 508/918 = 55.34% (common) | no | median 56.91% to 57.80% (common); pooled 54.11% to 57.50% (common) |
| row: CLI tools | homogeneous: configuration absent | 4 | 4 repositories and 4 targets admitted, and 4 repositories and 4 targets preflight-passing | none | 4 / 0 | 45.49% (common), from restic 12/30; goreleaser 26/51 | 59/126 = 46.83% (common) | no | median 40.00% to 50.98% (common); pooled 44.00% to 48.96% (common) |
| row: cloud / infrastructure agents | split: row: cloud / infrastructure agents, configured; row: cloud / infrastructure agents, unconfigured | 2 | 2 repositories and 7 targets admitted, and 2 repositories and 7 targets preflight-passing | none | 2 / 0 | 44.23% (common, descriptive), from flannel 9/23; nomad 146/296 | 155/319 = 48.59% (common, descriptive) | no | N/A: 2 repositories with a defined rate in a stratum of 2 |
| row: cloud / infrastructure agents, configured | configured part of row: cloud / infrastructure agents | 1 | 1 repository and 5 targets admitted, and 2 repositories and 7 targets preflight-passing of row: cloud / infrastructure agents, the population it is drawn from | none | 1 / 0 | 49.32% (common, descriptive), from nomad 146/296 | 146/296 = 49.32% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| row: cloud / infrastructure agents, unconfigured | unconfigured part of row: cloud / infrastructure agents | 1 | 1 repository and 2 targets admitted, and 2 repositories and 7 targets preflight-passing of row: cloud / infrastructure agents, the population it is drawn from | none | 1 / 0 | 39.13% (common, descriptive), from flannel 9/23 | 9/23 = 39.13% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| row: controller / operator | homogeneous: configuration present | 4 | 4 repositories and 8 targets admitted, and 4 repositories and 8 targets preflight-passing | none | 4 / 0 | 53.30% (common), from external-secrets 42/87; cert-manager 42/72 | 147/263 = 55.89% (common) | no | median 48.28% to 58.33% (common); pooled 51.49% to 59.66% (common) |
| row: multi-binary or monorepo | split: row: multi-binary or monorepo, configured; row: multi-binary or monorepo, unconfigured | 2 | 2 repositories and 15 targets admitted, and 2 repositories and 15 targets preflight-passing | none | 2 / 0 | 50.86% (common, descriptive), from containerd 126/294; argo-cd 73/124 | 199/418 = 47.61% (common, descriptive) | no | N/A: 2 repositories with a defined rate in a stratum of 2 |
| row: multi-binary or monorepo, configured | configured part of row: multi-binary or monorepo | 1 | 1 repository and 1 target admitted, and 2 repositories and 15 targets preflight-passing of row: multi-binary or monorepo, the population it is drawn from | none | 1 / 0 | 58.87% (common, descriptive), from argo-cd 73/124 | 73/124 = 58.87% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| row: multi-binary or monorepo, unconfigured | unconfigured part of row: multi-binary or monorepo | 1 | 1 repository and 14 targets admitted, and 2 repositories and 15 targets preflight-passing of row: multi-binary or monorepo, the population it is drawn from | none | 1 / 0 | 42.86% (common, descriptive), from containerd 126/294 | 126/294 = 42.86% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| row: observability | homogeneous: configuration present | 2 | 2 repositories and 6 targets admitted, and 2 repositories and 6 targets preflight-passing | none | 2 / 0 | 56.91% (common, descriptive), from jaeger 82/145; loki 205/358 | 287/503 = 57.06% (common, descriptive) | no | N/A: 2 repositories with a defined rate in a stratum of 2 |
| row: services / APIs | split: row: services / APIs, configured; row: services / APIs, unconfigured | 4 | 4 repositories and 6 targets admitted, and 4 repositories and 6 targets preflight-passing | none | 4 / 0 | 34.14% (common), from etcd 21/71; gitea 36/93 | 89/224 = 39.73% (common) | no | median 29.58% to 38.71% (common); pooled 34.30% to 44.44% (common) |
| row: services / APIs, configured | configured part of row: services / APIs | 1 | 1 repository and 3 targets admitted, and 4 repositories and 6 targets preflight-passing of row: services / APIs, the population it is drawn from | none | 1 / 0 | 29.58% (common, descriptive), from etcd 21/71 | 21/71 = 29.58% (common, descriptive) | no | N/A: 1 repository with a defined rate in a stratum of 1 |
| row: services / APIs, unconfigured | unconfigured part of row: services / APIs | 3 | 3 repositories and 3 targets admitted, and 4 repositories and 6 targets preflight-passing of row: services / APIs, the population it is drawn from | none | 3 / 0 | 38.71% (common, descriptive), from gitea 36/93 | 68/153 = 44.44% (common, descriptive) | no | N/A: 3 repositories with a defined rate in a stratum of 3 |
| configured application | homogeneous: configuration present | 9 | 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from | none | 9 / 0 | 56.55% (common), from jaeger 82/145 | 674/1257 = 53.62% (common) | no | median 52.94% to 56.91% (common); pooled 52.17% to 55.06% (common) |
| unconfigured application | homogeneous: configuration absent | 9 | 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from | none | 9 / 0 | 40.00% (common), from restic 12/30 | 262/596 = 43.96% (common) | no | median 39.57% to 41.43% (common); pooled 42.65% to 45.03% (common) |
| class C | homogeneous: configuration absent | 2 | 2 repositories and 2 targets admitted, and 2 repositories and 2 targets preflight-passing | none | 2 / 0 | 5.56% (rare, descriptive), from testify 0/2; viper 1/9 | 1/11 = 9.09% (rare, descriptive) | no | N/A: 2 repositories with a defined rate in a stratum of 2 |

Configuration presence, the separated reading's operational split: a configured repository's admitted targets all have a verified configuration present, an unconfigured one's all have none. Split strata, each also reported in its configured and unconfigured parts: 6: application; class A; class B; row: cloud / infrastructure agents; row: multi-binary or monorepo; row: services / APIs. Homogeneous strata: 7: class D; row: CLI tools; row: controller / operator; row: observability; configured application; unconfigured application; class C. Strata not homogeneous, each with its repositories in neither part and why: 0: none. Combined-reading diagnostics, the application repositories in neither part grouped by why, conditional on the combined reading and not separated groups: 0: none. Strata whose median and pooled bands disagree: none.

Descriptive groups, smaller than four repositories, whose bands are descriptive under §14.4: 14: class A, configured; class B; class B, configured; class B, unconfigured; row: cloud / infrastructure agents; row: cloud / infrastructure agents, configured; row: cloud / infrastructure agents, unconfigured; row: multi-binary or monorepo; row: multi-binary or monorepo, configured; row: multi-binary or monorepo, unconfigured; row: observability; row: services / APIs, configured; row: services / APIs, unconfigured; class C. Leave-one-repository-out is N/A, under §14.2, in each group where fewer than four repositories have a defined rate; the column gives that number.
<!-- end: strata -->

**Open: may one figure combine configured and unconfigured repositories?**
§14.2 names the band "read off the median per-repository rate over admitted
application repositories with a defined rate"
(`spec/depmag_spec.md:3454–3456`), which here spans configured and
unconfigured repositories. An earlier owner ruling keeps configured and
unconfigured results apart: the ruling of 2026-09-25, recorded in the
decisions ledger as "configuration is permitted, disclosed, and never
pooled" (`docs/decisions/PENDING-DECISIONS.md:#`), together with §4.7 and
the runner's procedure quoted under *Configuration*. The question reaches
every combined figure, not only the median: the combined pooled root-level
rate is a sum of roots across both
kinds, which no argument about medians justifies, and the combined
leave-one-out ranges and the combined §14.6 proportion inherit the same
question. It is not resolved here, and no figure in this record has
unconditional authority: each is given under both readings, in one table,
with no combined headline anywhere. The separated reading is kept only as a
conditional one, defined operationally by configuration presence: a
repository whose admitted targets all ran with a verified configuration
present, and one whose targets all ran with none. That definition does not
settle §4.7's comparability, which speaks of results "produced under an
ownership assertion"; a configuration declaring no rule asserts nothing,
which is the open question 5 under *Findings*, and the reading block names
those repositories as a disclosure, not as a group. It names a
configuration only where its verified bytes parse as one and declare no
rule: bytes that do not parse (`configs.tsv`, `parses_as_configuration`)
declare nothing that was read, which is no evidence of an empty policy. The method was fixed
before the figures were seen and is not chosen because the observed bands
agree. §14.2's "ownership configuration is settled per repository before
measuring" (`spec/depmag_spec.md:3431`) fixes when each repository's
configuration is decided, not that every repository's must be the same, and
nothing here infers the second from it.
*Provenance of three things only, that the question stays conditional,
that both readings are kept with no unconditional headline, and that
"settled per repository" is not read as identical configuration states:
an owner direction relayed through this session on 2026-10-22; not a
committed record of the owner's own words, and not a specification
amendment or an ADR. The rest of this paragraph is the record's.*

<!-- generated: two-readings -->
| Figure | If one figure may span both kinds (§14.2 as written) | If configuration present and configuration absent stay apart (conditional; the ruling of 2026-09-25 read as configuration presence) |
|---|---|---|
| Median per-repository co-ownership rate, band | 48.80% over 18 with a defined rate (beside 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing), *common*, from external-secrets 42/87; nomad 146/296 | configured: 56.55% over 9 with a defined rate (beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from), *common*, from jaeger 82/145; unconfigured: 40.00% over 9 with a defined rate (beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from), *common*, from restic 12/30 |
| Pooled root-level rate, band | 936/1853 = 50.51% of 1853 direct roots over 18 with a defined rate (beside 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing), *common* | configured: 674/1257 = 53.62% of 1257 direct roots over 9 with a defined rate (beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from), *common*; unconfigured: 262/596 = 43.96% of 596 direct roots over 9 with a defined rate (beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from), *common* |
| Median, leave-one-repository-out | 48.28% to 49.32%, bands common | configured: 52.94% to 56.91%, bands common; unconfigured: 39.57% to 41.43%, bands common |
| Pooled, leave-one-repository-out | 48.90% to 51.96%, bands common | configured: 52.17% to 55.06%, bands common; unconfigured: 42.65% to 45.03%, bands common |
| Target scoping changes attribution | 14 of 17 changed; denominator 17 admitted repositories with a scored boolean, beside 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing; excluded 1: cert-manager (undefined: §14.5 exception) | configured: 8 of 8 changed; denominator 8 admitted repositories with a scored boolean, beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from; excluded 1: cert-manager (undefined: §14.5 exception); unconfigured: 6 of 9 changed; denominator 9 admitted repositories with a scored boolean, beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from; excluded 0 |

Application repositories in neither the configured nor the unconfigured part: none. A repository in neither part is one repository observation of the combined reading and in neither group of the separated one; the *strata* block's mixed and unknown application rows, where there are any, are combined-reading diagnostics of such repositories, conditional on that reading, not separated groups.

Application repositories with no established admitted target and a target whose admission is undetermined, observations of neither reading and named beside both: none.

Repositories whose admitted targets ran under a verified configuration declaring no rule, disclosed and not grouped apart: gatekeeper (configured), jaeger (configured).
<!-- end: two-readings -->

**Interpretation, separately.** Under the separated reading the configured
and unconfigured groups differ in class as well as in configuration: the
class D repositories are all configured (the *class-d* block), so a
difference between the two groups' figures is not attributable to
configuration alone. This is an interpretation; nothing is computed from
it.

## §14.5, the target-scoping statistic

The ratio is aggregate/target external packages, §8.4's count: "This
quantifies the error introduced by flat repository-level attribution"
(`spec/depmag_spec.md:3662`). It is reported beside every scored comparison,
single-target application repositories included (the per-target table), and
it is a surface statistic, "not the §14.6 test of changed attribution"
(`:3663–3664`). Its N/A cases are §14.5's: an aggregate with incomplete
ownership, "the aggregate's ratios are `N/A` and excluded from their
reported denominator, with the exclusion disclosed"
(`spec/depmag_spec.md:3678–3679`); a target with zero external package
surface, which "has ratio `N/A`" (`:3680–3681`); an aggregate with zero
external package surface, "all its ratios are `N/A` and the repository has
no §14.5 ratio summary" (`:3681–3682`). Where more than one holds, the
plan's precedence names one reason: incomplete ownership, then a zero
aggregate surface, then a zero target surface
(`docs/implementation/CORPUS-REPORT-PLAN.md:#`, "the §14.5 ratio with its
N/A cases taken in this precedence"). That is not the order in which §14.5
states the last two; it decides only which reason is printed, never whether
the ratio is defined.
Cert-manager's target surfaces are reported in the per-target table; its
aggregate ratio and §14.6 comparison are undefined under §14.5's exception,
it is excluded from both denominators, and it is not counted as unchanged.

<!-- generated: na-ratios -->
| Ratio status | Targets | Members |
|---|---|---|
| N/A: target has zero external package surface | 2 | containerd-13, flannel-27 |
| not_applicable: class C | 2 | viper-06, testify-07 |
| undefined: §14.5 exception | 3 | cert-manager-45, cert-manager-46, cert-manager-47 |
<!-- end: na-ratios -->

## §14.6 continuation criteria

"Continue if any of these remain common across real repositories"
(`spec/depmag_spec.md:3704`). The measured criteria are given under both
readings of the open question above, each with its own denominator and its
exclusions by name, as §14.4 requires, "Each application prevalence rate and
each §14.6 criterion states its own denominator" (`spec/depmag_spec.md:3615–3616`).
The other criteria are not evaluated, and the table says what each lacks.

<!-- generated: criteria -->
| Criterion | Status | Measured, one figure spanning both kinds | Measured, configured and unconfigured apart | Denominator; excluded |
|---|---|---|---|---|
| package ranking differs materially from module ranking | not evaluated | — | — | no ranking comparison was computed, and "materially" has no operational definition |
| edge-removal impact differs from subtree size | not evaluated | — | — | no subtree size was measured; the surface documents carry no subtree figure |
| a direct root is also reachable transitively | measured | median 48.80%, *common*; pooled 936/1853 = 50.51% of 1853 direct roots, *common* | configured: median 56.55%, *common*; pooled 674/1257 = 53.62% of 1257 direct roots, *common*; unconfigured: median 40.00%, *common*; pooled 262/596 = 43.96% of 596 direct roots, *common* | all: 18 admitted repositories with a defined rate, beside 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing; excluded 0; configured: 9 admitted repositories with a defined rate, beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from; excluded 0; unconfigured: 9 admitted repositories with a defined rate, beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from; excluded 0 |
| target scoping changes attribution | measured; "common" not evaluated | 14 of 17 changed | configured: 8 of 8 changed; unconfigured: 6 of 9 changed | all: 17 admitted repositories with a scored boolean, beside 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing; excluded 1: cert-manager (undefined: §14.5 exception); configured: 8 admitted repositories with a scored boolean, beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from; excluded 1: cert-manager (undefined: §14.5 exception); unconfigured: 9 admitted repositories with a scored boolean, beside 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from; excluded 0 |
| absolute package surface is surprising | not evaluated | — | — | no operational definition of "surprising", and no decision-value measurement |
| shared ownership changes removal conclusions | not evaluated | — | — | no removal-conclusion comparison was computed |
| reverse ownership accelerates dependency tracing | not evaluated | — | — | no timing or task measurement exists |
<!-- end: criteria -->

The target-scoping row's three named denominators, by membership under
each reading: the application repositories, those outside the §14.5
exception, and those with a scored boolean, which is the criterion's
denominator.

<!-- generated: scoping-denominators -->
| Reading | Application repositories | Admitted beside preflight-passing (ADR-0005, point 4) | Outside the §14.5 exception | With a scored boolean | Changed | In neither homogeneous part | Admission undetermined, in no group |
|---|---|---|---|---|---|---|---|
| all | 18: argo-cd, caddy, cert-manager, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook | 18 repositories and 46 targets admitted, and 18 repositories and 46 targets preflight-passing | 17: argo-cd, caddy, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook | 17: argo-cd, caddy, containerd, etcd, external-secrets, flannel, fzf, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nats-server, nomad, restic, rook | 14: argo-cd, containerd, etcd, external-secrets, flannel, gatekeeper, gitea, goreleaser, helm, jaeger, loki, nomad, restic, rook | none: the combined reading has every application repository | 0: none |
| configured | 9: argo-cd, cert-manager, etcd, external-secrets, gatekeeper, jaeger, loki, nomad, rook | 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from | 8: argo-cd, etcd, external-secrets, gatekeeper, jaeger, loki, nomad, rook | 8: argo-cd, etcd, external-secrets, gatekeeper, jaeger, loki, nomad, rook | 8: argo-cd, etcd, external-secrets, gatekeeper, jaeger, loki, nomad, rook | 0: none | 0: none |
| unconfigured | 9: caddy, containerd, flannel, fzf, gitea, goreleaser, helm, nats-server, restic | 9 repositories and 23 targets admitted, and 18 repositories and 46 targets preflight-passing of application, the population it is drawn from | 9: caddy, containerd, flannel, fzf, gitea, goreleaser, helm, nats-server, restic | 9: caddy, containerd, flannel, fzf, gitea, goreleaser, helm, nats-server, restic | 6: containerd, flannel, gitea, goreleaser, helm, restic | 0: none | 0: none |
<!-- end: scoping-denominators -->

**What the measured rows are not.** The co-ownership row is §14.2's band
reading of the co-ownership rate, the one quantity §14.2's bands are written
for; that a *common* band satisfies the criterion's "common" is the reading
§14.2's band labels suggest, not a ruling. For target scoping ADR-0005 fixes
the per-repository test and the denominator rule, and says of the share that
it does not decide "what share of repositories makes a §14.6 criterion"
(`docs/decisions/ADR-0005-corpus-sample-unit.md:#`) common: the
proportions are reported, and no threshold is applied to them. The
reconsideration conditions A and B, and "target scoping rarely changes
conclusions", are not evaluated: they need the same missing measurements and
a definition of "conclusions". Nothing here makes the continuation decision.

## Findings

<!-- generated: findings -->
Input validation: no finding; `findings.tsv` is empty.

Statistical findings, which invalidate no observation: no stratum's median and pooled bands disagree.
<!-- end: findings -->

The block separates the two kinds of finding. An input-validation finding
is a check's, in `findings.tsv`, and takes out what depends on its evidence.
A statistical finding is the figures' own, §14.2's "Pooled and median
disagreeing is itself a finding", computed per stratum in the *strata*
block; it invalidates no observation.

The normative questions this record meets are the owner's, listed here as
open and resolved by none of it:

1. **The combined application figures (AMBIGUITY).** §14.2 names one median
   over all admitted application repositories; the ruling of 2026-09-25 and
   §4.7 keep configured and unconfigured results apart. Every combined figure
   is given under both readings and none has unconditional authority. A
   repository whose admitted targets were of both kinds would be one
   observation in the combined reading and in neither group of the
   separated one; any figure combining its results would meet the same
   question, the strata table's mixed and unknown application rows among
   them, which are combined-reading diagnostics.
2. **The §14.5 "ratio summary" (AMBIGUITY).** ADR-0005 mentions a summary
   without defining one. The median and range shown are a descriptive
   presentation, labelled so in the column header and here; the per-target
   ratios stand either way.
3. **What share makes a §14.6 criterion common (AMBIGUITY).** ADR-0005
   does not say; the proportions are reported without a threshold.
4. **Relayed approvals.** The configurations other than external-secrets'
   rest on an approval relayed from the owner's conversation of 2026-10-16,
   recorded in the archived evidence files; no committed owner-authored
   approval exists for them.
5. **Zero-rule configurations under the separated reading (AMBIGUITY).**
   The unresolved question is how a verified configuration declaring no rule
   should be treated under the separated interpretation. That it is a
   configuration for the class D requirement stands; that is not reopened:
   a verified empty policy satisfies §14.3's "with ownership configuration
   active" (`spec/depmag_spec.md:3479`), an owner direction relayed through
   this session on 2026-10-22, which leaves its statistical grouping
   unresolved.
   The separation's stated ground, §4.7's "Any result produced under an
   ownership assertion is not comparable to one produced without"
   (`spec/depmag_spec.md:1318`), turns on assertions, and a zero-rule
   configuration makes none. Two readings are possible, each conditional.
   Under configuration presence, such a repository is in the configured
   group; the separated figures are computed under that reading, labelled
   "configuration present or absent", as one conditional reading and not as
   the owner's choice between the two. Under assertion, it would be in the
   unconfigured group, and both groups' membership, medians, pooled rates,
   leave-one-out ranges and target-scoping counts would change; the combined
   reading would not. Which applies is the owner's, and it is not decided by
   this record or by what the bands show; the *two-readings* block names the
   repositories concerned. Grouping by rules actually applied, a third
   possibility, is a different method again: a configuration declaring
   rules may apply none.

## What this record does not do

It does not claim exhaustive verification, and it does not claim that a
condition the plan's boundary does not list is absent. Not verified here:
that the registration's module scope is what each aggregate wildcard
listed (§14.5's package coverage check is the owner-run record in
`CORPUS-COLLECTION.md`); that the runner's admission gates ran correctly
beyond what the command re-derives from the archived documents; anything
about the registered repositories beyond their archived documents. It
changes no frozen expectation, no archived file, no configuration and no
method; it admits nothing the archived admission did not, and it declines
to count only a target whose surface depends on evidence a check here finds
against, which the *Findings* block lists, keeping every runner-admitted
target in the accounting; it reports no aggregate as an observation; and it
draws no continuation conclusion.

One portability property is not measured. `-check` compares bytes, and the
tables and this record are written with LF line endings. A checkout that
rewrites line endings, for example Git configured to convert them, would
make every committed table and block differ from its regeneration and
`-check` fail, though nothing in the results changed. No such failure has
been reproduced; §15.1 says "DepMag requires a POSIX host"
(`spec/depmag_spec.md:3776`), and the repository sets no line-ending
attribute for these files.
