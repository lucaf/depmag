# ADR-0010 — Producer identification in every result

**Status:** Accepted
**Date:** 2026-11-12

## Owner acceptance

*Adopted in the owner's commit that sets this status.* The owner accepts
this record in that commit, which also applies N1 to N4 to
`spec/depmag_spec.md`.

- **Adopted text.** N1 to N4 of the block under *Proposed normative text*
  are applied exactly as reviewed, with the rebasing placement: N3's
  sentences extend §7.6's paragraph on lines of their own; N1 inserts
  `producer` (below) into the envelope sentence and splits one of its
  lines; N4's sentences extend the identity paragraph on lines of their own;
  and N2 is a new paragraph after it. No other line of the specification
  changes, and it goes from 3508 to 3532 lines. The block is kept byte for
  byte, so its hash,
  `beae09db3121571731afe6a030501728876768495b98379552d1cc5e6cb2bee0`, still
  identifies the reviewed proposal. Its "Current" excerpts and the line
  numbers it gives describe the specification at `0393107`, which this
  adoption amends, not the current text. So does every citation in this
  record without another pin, as the paragraph after this note says.
- **The owner's selections.**
  - OC1: the name `producer`.
  - OC2: the three-member object, `version`, `revision` and `modified`, as
    P-A gives it.
  - OC3: the stamped values verbatim, under N2's mapping: an untagged build
    reports its pseudo-version, and a `(devel)` stamp `(devel)`.
  - OC4: every successful result carries it, in both formats: the
    document's `producer`, and the screen line in N3's wording and
    placement. The standard error of a run that exits 2 does not.
  - OC5: `schema_version` stays 1, with N4: a version-1 document without
    `producer` is not malformed.
  - OC6: the declared insertion, H1 for `heuristiccues` included. The
    captured files keep their bytes and their provenance, and the tests are
    to insert the producer into the expectation before comparing. ADR-0009's
    forecast that those files would be updated is annotated with this
    reconciliation.
  - OC7: ADR-0007's C6 is amended in the wording proposed under *ADR-0007,
    read in full*, and ADR-0008's S10, S12, AC3 and AC7 are annotated. So
    are the optional restatements: ADR-0007's C6 summaries and its
    *Acceptance plan*'s *Preservation*, and ADR-0008's *JSON shape*
    compatibility line and *Consequences*. The items for V2 only are not
    made: ADR-0005's checker contract and the "stays 1" of ADR-0007's C1
    and ADR-0008's S10 are unchanged.
  - OC8: rebased citations, with the specification's paragraphs kept as
    paragraphs. The same choice applies to the current code citations the
    implementation's edit moves, with the same exceptions for pinned and
    historical citations.
  - OC9: N1 to N4 as proposed.
  - OC10: a replaced build reports `version` `null` and nothing more; N2's
    rules give the other members.
  - OC11: item 5's test fails, naming the missing prerequisite, where `git`
    is absent or the checkout is not a git repository; it is not skipped.
    The untracked-file precondition, settled earlier, also fails, neither
    skipping nor reporting success.
- **Also in this change.** The index row reads Accepted. ADR-0007, ADR-0008
  and ADR-0009 carry the amendments and annotations above, each marked as
  made at ADR-0010's adoption. ADR-0009 also carries one on its account of
  sources: the citation check accepted at `4a5664a` reads a pinned
  specification citation at its commit, so that record's pins are no longer
  for the reader only. The records' specification citations are maintained.
  Each current citation is set to its passage in the amended specification,
  both where the amendment moves it and where it no longer pointed at its
  passage before the amendment; those edits change line numbers only. Five
  citations whose quotation and claim describe an earlier specification,
  two in MILESTONE-0009, two in MILESTONE-0011 and one in DEFECTS, are
  pinned to a commit whose text they describe, with the line number their
  passage has there; their quotations and claims are kept. Citations already
  pinned to a commit, this record's own citations, which are read at
  `0393107`, and numbers quoted as history are kept as written. Item 2 of
  *Implementation and adoption dependencies* names the enforced records'
  citations only and a dated note; the owner directed both differently,
  every record's current citations and a note tied to this commit rather
  than to a date.
- **Resolved.** Every passage below that describes a choice as open,
  recommended or the owner's to make was written while this record was
  `Proposed`, and this note resolves it: among them the next paragraph's "This
  record proposes" and its statement that the record amends no specification
  text or Accepted ADR, which this change does, the recommendations and
  alternatives of P-A to P-D, *Dependence on unmade choices* under *Coverage*,
  *Alternatives considered*, *Owner decisions required*, and items 1 and 2 of
  *Implementation and adoption dependencies*. The revision history and the
  measurements are kept as written.
- **Adopted, not implemented.** This change applies the design to the
  specification and the Accepted records only. It changes no production
  code, test, fixture or recorded output, and the program on `main` reports
  no producer yet. The implementation, item 3 of *Implementation and adoption
  dependencies*, follows on a fresh candidate, and then D61. The coverage
  under *Proposed, planned and not implemented* is still planned.

Drafted against `03931079cdeb3343fa703ca3734d6d223cf020a0`, `main` when it
was written; every citation below without another pin is read there. This
record proposes. It amends no specification text, Accepted ADR, test,
fixture or recorded output, and accepting it onto `main` as a Proposed record
accepts none of its semantics.

**Revision 2.** Revision 1 is the commit
`cb41a89504a3f8b453a435e0453aef64ad755b59`; its proposed-text hash,
`35ddb3ba5db28ea2bd67064b69ceb06bc5204cacf74877790ed4000637f6571d`,
identifies that revision's block. This revision repairs the blocking
findings of revision 1's code, fixture and semantic reviews: the screen line
read as a printed command; ADR-0008's AC3 left out of the reconciliation;
`schema_version`'s shape sentence left unaddressed; the cache behaviour
stated beyond `GOPROXY=off`; a false statement about what the test suite
writes to the module cache; and planned coverage that could not catch a
null-tolerant checker, a renderer ignoring its value or a constant
`(devel)`. Revision 1's measurements are kept, with their provenance and
scope; revision 2's new measurements are labelled *revision 2*.

**Revision 3.** Revision 2 is the commit
`ebb3b6f340961560be674f4a006a98cc0cb06505`; its proposed-text hash,
`bc6e1fb6c9e761ce845e1b9e54c33ea1293280b2e2bc2463f827b27173652e69`,
identifies that revision's block. Revision 2's code, fixture and semantic
reviews each found all eight of revision 1's blocking findings repaired.
Between them they found four new ones, one by the code review, one by the
semantic review and two by the fixture review, which revision 3 repairs: the
renderer test depended on
the test binary's own stamp, which is not fixed; the replaced-dependency
route was missing, and the mapping reported another module's required
version as DepMag's; no checker case had a producer on one side only; and no
check reached the `not_third_party` screen's line. Measurements of revision 3
are labelled *revision 3*; the earlier ones keep their conditions and
provenance.

**Revision 4.** Revision 3 is the commit
`8c413a4583de42e80c4768273265fa33dd3e25f3`; its proposed-text hash,
`3f2d9ff784b7fb09e3c98ce6061ac7cacd8878b48b38a9904a69cacf23df50be`,
identifies that revision's block. Revision 3's reviews each found all twelve
earlier blocking findings repaired. Between them they found two new ones,
which this revision repairs: no planned check rendered a null `version`
(found by all three reviews), and an older commit's archive, extracted into
a directory that a clone's `.gitignore` ignores and built there, records
build information identical to the clone's own build's (EN-archive and
EN-genuine, *The limit of build metadata*; found by the semantic review).
Measurements of revision 4
are labelled *revision 4*.

**Revision 5.** Revision 4 is the commit
`05a5187af199c87d93e67f3c8623c65bffe063cb`; its proposed-text block, hash
`beae09db3121571731afe6a030501728876768495b98379552d1cc5e6cb2bee0`, is kept
byte-identical in this revision. Revision 4's code and fixture reviews found
no blocking finding; its semantic review found two, which this revision
repairs: a table row and table column that generalized what an enclosing
repository's build records, with no case where `(devel)` comes with recorded
VCS state (S5-1), repaired by deleting the generalization and adding that
case; and deductions that treated `Main.Version`
as identifying the code built when no replacement is set (S5-2).
Measurements of revision 5 are labelled *revision 5*.

**Revision 6.** Revision 5 is the commit
`a5acc5b0bf2ffeb6ff61cc88f2642cc0b112323a`; the proposed-text block is kept
byte-identical. Revision 5's reviews found S5-1 and S5-2 repaired; between
them they found two further gaps in the planned coverage, which this
revision repairs: item 3 supplied no `(devel)` producer with a revision
(F6-1, fixture review), and item 1 had no `(devel)` row with `vcs.modified`
true (R6-1, semantic review). By the owner's ruling for this record, the
planned coverage states inputs and expected results only; which mutants a
prototype of it rejects is kept in each revision's frozen evidence, not in
this record. Measurements of revision 6 are labelled *revision 6*.

**Revision 7.** Revision 6 is the commit
`1544499f8a67432eb50c58d6ff25a40ec85fd3ec`; the proposed-text block is kept
byte-identical. Revision 6's reviews raised no blocking finding. By the
owner's direction for this record, every finding they raised is repaired
here, and none is deferred to implementation. In the planned coverage:
item 3 gains four supplied producers, `{(devel), null, null}`, the untagged
pseudo-version, `+dirty` and EO's `(devel)` with a revision, and states each
expected document block and screen line as bytes; item 1 states every row's
expected result and keeps a `null` apart from an empty string; items 3 and 4
state P-A's member order and compare the bytes written; item 7, a replaced
build run end to end, is added; and items 1, 3 and 7 state what OC3, OC4
and OC10 would change. In the record: measurements relayed or paraphrased
are re-measured with their commands (S1–S4, Q1, Q3, EO, EOM, the reader's
build); routes measurable offline on this host are measured (*Offline
routes, revision 7*); and wording the reviews found loose is bounded. The
`(devel)`-with-VCS route row the reviews asked for in P-B is not added, by
the owner's ruling. Measurements of revision 7 are labelled *revision 7*.
Each revision's frozen evidence, including which mutants a prototype
rejects, is a temporary tree in the candidate's own machine-local scratch
directory, outside the repository; nothing in this record depends on it
surviving.

**Revision 8.** Revision 7 is the commit
`7903906e8b88a6f788daed4a7e19cfd047da81ad`; the proposed-text block is kept
byte-identical. Revision 7's code, fixture and semantic reviews found
G-6, G-7, P-12 and R-1 only partly closed, and raised further findings,
none blocking; this revision repairs all of them, none deferred. Item 7
now reaches the implementation step, and P-F names it. P8's coverage is
stated as what it held; prototype P9 adds item 4's render-matrix and exit-2
checks and item 6's refusals, and its run selects all four of item 6's
tests. A released version with no revision, IN's `{v0.1.0, null, null}`,
joins items 1, 3 and 6. The dependence on unmade choices is stated once,
for every item and every choice that changes an expected result. Item 7's
`go.mod` takes the checkout's own `go` line and a quoted path. Item 2
states each case's outputs, and item 4 its exit-2 inputs. The heuristiccues
flag's reason, P-B's `(devel)` and test-binary rows, the source-inspection
note on build information, the per-route module caches and the labels of
two facts are corrected. Routes measurable offline that revision 7 left
out are measured: `go run` and `go install` from a checkout, untagged and
scratch-tagged (CR, TR, CI); the outer repository with no root `go.mod`
(ON), which replaces a relayed statement; and the routes on go1.26.3 and
go1.26.8. The scratch tag, ON and the older-toolchain runs are by the
owner's authorization of 2026-11-13, given after the reviews' own attempts
at them were refused by the session's permission check. Measurements of
revision 8 are labelled *revision 8*.

**Revision 9.** Revision 8 is the commit
`80b54e049c46190b3de7f47e5779d7e26e61b3b3`; the proposed-text block is kept
byte-identical. Revision 8's reviews found its repairs of the dependence on
unmade choices, of the checkout routes, of item 5's inputs and of the
older-toolchain routes incomplete, and raised further findings, none
blocking; this revision repairs all of them, none deferred. Revision 8 said
more than it ran: its header named `go install` from a scratch-tagged
checkout, and its older-toolchain paragraph screen lines for CR and TR and
outputs for EO and EOM, none of which was produced. Revision 9 measures
them (TI, and the CR, TR, EO and EOM rows on go1.26.3 and go1.26.8),
withdraws that paragraph, and states `go run`'s dependence on
`-buildvcs`, measured (CRV, TRV, CRG). The dependence on unmade choices now
covers OC6 and the items revision 8 left out. Item 5 names its fixture and
six invocations; item 4's matrix is rendered under EOM's filled producer as
well as the all-null one; item 3 gains the empty stamp's producer, with a
null version and a revision. Prototype P10 carries items 1, 3, 4, 5, 6 and
7. By the owner's authorizations of 2026-11-13: (a) the tagged `go install`
from a checkout on all three toolchains, (b) the untagged one on go1.26.3
and go1.26.8, and (c) RN on go1.26.3 and go1.26.8 from an owned local file
proxy. Every other revision-9 measurement, the untagged `go install` on
go1.27.1 among them, is under the owner's standing authorization of the
same day for offline route measurements, whose conditions it states. Measurements of revision 9 are
labelled *revision 9*.

**Revision 10.** Revision 9 is the commit
`1a7e566da49bc3ea9d657d9369244f57ded24a1a`; the proposed-text block is kept
byte-identical. Revision 9's reviews raised no blocking finding. By the
owner's direction for this round, the findings judged worth fixing are
repaired: the dependence on OC3, OC4, OC6 and OC9 is completed; item 4's
filled matrix producer is F7's, which no choice of OC3 changes; item 1's
VCS rows carry `vcs.time` in the toolchain's order; item 6's refused
screen carries a producer line other than the one it would insert; item
2's digest case states its inputs and result; item 5's `+dirty` is
asserted; and the deduction about replaced builds no longer implies that
the stamp reflects the compiled code. Of the rest, those whose repair is
a correction of wording to what the frozen evidence shows are repaired,
with the listings behind four claims frozen (`listings.log`) and RN's build
information read on go1.27.1. Prototype P11 carries the changed items. No
finding of revision 9's reviews is deferred. Measurements of
revision 10 are labelled *revision 10*.

**Revision 11.** Revision 10 is the commit
`a58b0261c197de104802961594f17e84af332c3f`; the proposed-text block is kept
byte-identical. Revision 10's reviews raised no blocking finding; this
revision repairs every finding they raised, none deferred. The one about
revision 10's mutant runs sharing a module cache is repaired by giving each of revision 11's mutant runs its own. Item 1 gains a replacement by a module version
(RS), and item 4's exit-2 clause gains usage text, `-h` and the
`--version` refusal; H2's consequences are stated where H2 is defined and
in OC6; the replaced-build deduction states what build information does
carry, the module zip's hash; IN-off and RN-off are re-run under the
owner's standing authorization, replacing revision 8's, and the claim that
their refusal does not depend on the cache's seeding is marked *inspected*
with its source; revision 10's go1.27.1 RN run is attributed with its own
paths. Prototype P12 carries the changed items. Measurements of revision 11
are labelled *revision 11*.

**Revision 12.** Revision 11 is the commit
`a89e5e80385edbb42427e0eedb41c550eddc9652`; the proposed-text block is kept
byte-identical. Revision 11's reviews raised no blocking finding; this
revision repairs every finding they raised, none deferred, and, by the
owner's direction, two the code review named without raising: an
inherited `GOWORK` and the suite's offline contract in items 5's and 7's
child builds. Items 5 and 7 now give their git commands, builds and runs
the inherited environment plus `gotool.Offline`, `GOWORK=off` and no user
or system git configuration, and item 5 checks that its untracked file
shows before it builds; P-A and P-B state the git-configuration condition
on "modified"; the replaced-build note states when a module sum is
recorded and that it is not a check of the files compiled, measured; item
4's three usage runs state a non-empty standard error; the OC4 bullet
leaves the reach of its alternative over usage text, `-h` and `--version`
to that choice; H2's capture values are bounded by OC3; a revision-8
measurement regains its label and two placeholders are defined at first
use; and several labels and references are corrected. IN-off and the usage
runs are re-run with their working directory and clone status logged.
Prototype P13 carries the changed items. Measurements of revision 12 are
labelled *revision 12*.

**Revision 13.** Revision 12 is the commit
`d48e455ac3217412cb543286a0f583a15d8b9a40`; the proposed-text block is kept
byte-identical. Revision 12's reviews raised no blocking finding; this
revision repairs every finding they raised, none deferred. By the owner's
decision of this round, item 5's git-configuration handling is kept: the
claims that configuration "cannot" hide the untracked file and that the
precondition names the cause are deleted, and item 5 states which
configuration files its settings exclude, that other sources are not
excluded, and only its precondition. Item 1 gains a pseudo-version row
with no settings, item 6 an agreement input with full VCS settings, and
item 4 requires a non-empty standard error of all ten analysis runs and
the first lines of its three usage runs. The system-configuration half of
P-A is measured; the `safe.directory` interaction is stated as unmeasured,
with its missing prerequisite. Item 7's environment, the OC3 and OC4
dependences, the module-sum wording, labels, placeholders and quoted
commands are corrected. Five of revision 12's version readings whose own
command carried no `GOTOOLCHAIN=local`, `sumcheck.log`'s two
`go version -m` and `routes12.log`'s three `go version`, are replaced by
readings under it (`p9-readings.log`), the original logs kept;
`p13-validate.log`'s opening `go version` is not replaced. Prototype P14 carries the changed items. Measurements of revision 13
are labelled *revision 13*.

**Revision 14.** Revision 13 is the commit
`146d67827730521da73f49deaddad4801202191a`; the proposed-text block is kept
byte-identical. This revision repairs the findings of revision 13's
reviews. By the owner's decisions of this round, item 5's test fails,
neither skipping nor reporting success, where its untracked file is not
listed, which settles that part of OC11, and item 7 runs `impact` and
`who --module` beside `surface`, in both formats. Statements about the
scopes in which git honours `safe.directory`, the prerequisite for a
checkout owned by another user, the host's git binaries, configuration
sources not excluded, the global-configuration measurement, the
`--version` refusal under OC4 and the version readings replaced in
revision 13 are corrected or deleted. Prototype P15 carries the changed
items. Measurements of revision 14 are labelled *revision 14*.

**Revision 15.** Revision 14 is the commit
`e536c99c5b1e1ab4696bc2dcad08ff1e45a940df`; the proposed-text block is kept
byte-identical. This revision repairs the findings of revision 14's
reviews: the inference about how git treats a checkout owned by another
user is deleted, leaving that case unmeasured with its prerequisite; the
version reading revision 13 did not replace is named; and a revision-7
prototype entry is bounded to the item 7 of its time. No prototype or
measurement changes.

**Revision 16.** Revision 15 is the commit
`ce48f02f64e96d9221ca820164a0580c7d9412f2`; the proposed-text block is kept
byte-identical. This revision corrects two descriptions from revision
15's re-checks: revision 15's header, as above, and which part of revision
12's version readings lacked `GOTOOLCHAIN=local`, their own commands. No
prototype or measurement changes.

**Revision 17.** Revision 16 is the commit
`b478bae44e774ec93eff309b8884f9c00474c5ba`; the proposed-text block is kept
byte-identical. Revision 16's header names the re-checks its corrections
came from. No prototype or measurement changes.

Sources are marked as they are used: *measured* (run in this candidate's
session, with the command given), *inspected* (read in the repository or in
the Go toolchain's source), *deduced*, *inferred* (a conclusion about a
process not run), *relayed* (with its source) and *proposal*.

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
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:#`);
- O8 is independent of the workstream order: "O8's assessment and the owner's later ruling on it proceed independently of"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:#`);
- no version command is required: "A version command is not required by
  decision 2." (`docs/implementation/FIRST-RELEASE-SCOPE.md:#`).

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
- §8.4's `schema_version`, "`schema_version` is one integer for the whole document, whatever the"
  (`spec/depmag_spec.md:2219`) command, which continues "It says what shape a document has, and never that two results are"
  (`spec/depmag_spec.md:2220`) comparable;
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
  (`docs/decisions/ADR-0005-corpus-sample-unit.md:#`);
- Accepted ADR-0006, which records why a producer matters: results before
  and after it "can have identical §8.4 identity fields while reporting different answers"
  (`docs/decisions/ADR-0006-package-loads-without-pgo.md:#`);
- Accepted ADR-0007 and ADR-0008, read in full for this revision, and
  Accepted ADR-0009's expectation of the producer field, each under
  *Preservation obligations* below.

## Forcing constraint

§8.4 is a closed list. Its envelope names its members, and "Nothing else is
emitted" (`spec/depmag_spec.md:2356`) follows. Decision 2 cannot be met by
implementation alone: the envelope must be amended to name the field. Every
byte-exact or value-exact expectation of a successful result changes when
the field is added, so the field cannot be added without reconciling
Accepted ADRs that pin default output, and without deciding what
`schema_version` 1 then means.

## Facts and policy

| Kind | Statement |
|---|---|
| Policy, settled | Decision 2, quoted above. |
| Fact, measured | What each locally available build route stamps (*Offline build audit*). |
| Fact, measured | Under `GOPROXY=off`, a build of a tagged commit stamps a pseudo-version instead of the tag when the module cache already holds that commit's pseudo-version (F9, T1, M2, M4b); with `GOPROXY` set to an empty owned `file://` directory it stamps the tag from the same cache (M3, M4c). The default proxy setting is unmeasured. |
| Fact, measured | A reproduction of the repository-root build `TestBuiltRunnerEndToEnd` makes writes the commit's pseudo-version into the module cache (M1), and so does `make check` itself, run on `0393107` with a fresh cache and `GOPROXY=off` on go1.27.1, go1.26.3 and go1.26.8 (MC, revision 9). |
| Fact, measured | Built from another module under a local `replace`, the program records the version that module requires as `Main.Version`, the replacement in `Main.Replace`, and no `vcs.*` settings (RD1–RD3, revision 3). |
| Fact, measured | Installed, built as a dependency, vendored or used as a tool at `v0.1.0` from an owned `file://` proxy, the program records `Main.Version` `v0.1.0` and no `vcs.*` settings (IN, DP, VN, TL, revision 7); run with `go run …@v0.1.0` it records and writes the same, its build information read on go1.26.3 and go1.26.8 (revision 9) and on go1.27.1 (revision 10), all from an owned local file proxy (RN). Under a replacement by another module path or version it also records `Main.Replace` (RF, RS). A DepMag build with `runtime.modinfo` blanked carries no module or setting, and writes the all-null producer; that `debug.ReadBuildInfo` then returns not ok was measured on a one-file program built in GOPATH mode with the same `-ldflags` (NI). |
| Fact, measured | With `-buildvcs` unset, `go run ./cmd/depmag` from a checkout, tagged or not, records no VCS state and writes `(devel)`; with `-buildvcs=true` it stamps as `go build` does; `go install ./cmd/depmag` from the same checkouts stamps the scratch tag or the pseudo-version and the commit (CR, TR, CRV, TRV, CRG, CI, TI, revision 9). An outer repository with no root `go.mod`, with DepMag's source committed below it, stamps `(devel)` with that repository's commit (ON, revision 8). Every route measured on go1.27.1 and also run on go1.26.3 and go1.26.8 gives the same mapping outcome there (revisions 8 and 9), the commits a stamp names aside, which differ where a run created or built a different commit (WI, ON). |
| Fact, inspected | Three in-repository readers refuse a `schema_version` other than 1 and ignore unknown top-level members (*Readers*). |
| Fact, measured | The §14.6 checker at `0393107` reads documents that differ only in an added `producer` member as comparable, including a pair where only one carries the member, and refuses equal-producer documents whose context differs (S1–S4, S2n, S2a, S2ad, S3n, S5). |
| Fact, measured | Which existing tests a prototype of the proposal fails, before and after the proposed reconciliation (*Affected expectations, measured*). |
| Proposal | The field's name, representation, values, formats, `schema_version` treatment, normative text, reconciliation and coverage below. |
| Owner decision still required | Each item under *Owner decisions required*. |

## Offline build audit

### Routes enumerated from the repository

*Inspected* at `0393107`. These are the routes by which the repository's
instructions, automation or implementation build a DepMag program:

| Route | Source | Measured as |
|---|---|---|
| Checkout build, the documented route | "go build -o depmag ./cmd/depmag" (`README.md:#`); FIRST-RELEASE-SCOPE's proposed distribution is "built by the documented command from a checkout of that tag" | F1, F2, F2a, F6, G3, F7, T4, M5, F8, F9 |
| Baseline capture builds | `go build -trimpath` from `git archive` output, in `cmd/depmag/testdata/whobaseline/README.md`; from a checkout, in `cmd/depmag/testdata/heuristiccues/README.md` | G1, F2t |
| The heuristiccues test's build | `go build -buildvcs=false`, run by `exec.Command` (`cmd/depmag/heuristiccues_test.go:270`) | F3 |
| Test binaries | `go test ./...`, run by `make check` and by CI ("- run: make check", `.github/workflows/check.yml:45`); `run()` is called in-process, for example "got := run(inv.Args, &stdout, &stderr)" (`cmd/depmag/whobaseline_test.go:92`) | F4 |
| The corpus cross build, documented | `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOFLAGS= \` then `go build -o "$BIN/depmag-linux-amd64" ./cmd/depmag` (`docs/implementation/CORPUS-OWNERSHIP.md:141–142`) | R11 |
| Installation from the module proxy | `go install …@v0.1.0`, named in FIRST-RELEASE-SCOPE as not advertised | IN and RN against an owned `file://` proxy (revision 7); the public proxy unmeasured |
| Built as a dependency of another module, under a local `replace` | not named by the repository; added in revision 3, because any module that requires DepMag can build its program this way, offline, with a `replace` to a local checkout | RD1–RD4 |

*Corrected in revision 2.* Revision 1 cited the end-to-end test's build through
`runCmd` (`internal/corpusownership/e2e_test.go:121`) as the corpus cross
build. That line builds a stub, written by the test with `func main() {}`
(`internal/corpusownership/e2e_test.go:118`), in a throwaway module, not
DepMag. The documented route is the one above, and R11 is that route's
command. The test's own builds are under *What the test suite writes to the
module cache*.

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
never in the repository itself. Here and throughout, `SCRATCH` stands for
the scratch directory of the revision a measurement is labelled with. The
rows marked F, G, M and P ran with:

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-modcacherw \
GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/modcache/ID
```

with a fresh, empty `GOMODCACHE` for each measurement ID unless the row says
otherwise, and M3, M4 and M4c with `GOPROXY=file://SCRATCH/emptyproxy`, an
empty owned directory, in place of `off`. The rows marked R and T are
revision 1's first passes: `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`,
empty `GOFLAGS`, the default `GOCACHE` and the machine's shared module cache.
The build command was run from the stated directory:

```sh
GO build -o SCRATCH/bin/ID ./cmd/depmag            # or the variant the row names
GO version -m SCRATCH/bin/ID                      # read back with the same toolchain
```

Before each build the procedure recorded `git rev-parse HEAD`,
`git describe --tags --always --dirty`, `git tag --points-at HEAD`,
`git rev-parse --is-shallow-repository` and
`git status --porcelain=v1 --untracked-files=all`.

**Scratch tags.** `v0.1.0` was created only in owned scratch clones, as a
lightweight tag (`git tag v0.1.0 03931079cdeb3343fa703ca3734d6d223cf020a0`) and, in another clone, an
annotated one. The repository itself has no tag (`git tag -l` prints
nothing; `git for-each-ref refs/tags` lists none). A scratch-tagged checkout
build is labelled as such and does not establish the module-proxy route.

### Measurements

All rows: source revision `03931079cdeb3343fa703ca3734d6d223cf020a0` unless
stated, and `vcs.revision` equal to the source revision where present. Where
present, `vcs.time` is `2026-11-12T13:50:04Z`, except F8's, which is
`2026-11-12T15:12:18Z`.

| ID | Route and checkout state | Toolchain | Flags, env or cache beyond the method | Stamped `mod` version | `vcs.revision` | `vcs.modified` |
|---|---|---|---|---|---|---|
| F1 | Untagged full clone, clean | go1.27.1, go1.26.3, go1.26.8 | — | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| F2 | Scratch-tagged (lightweight) full clone, clean | go1.27.1, go1.26.3, go1.26.8 | — | `v0.1.0` | yes | `false` |
| F2t | as F2 | go1.27.1 | `-trimpath` | `v0.1.0` | yes | `false` |
| F2a | Scratch-tagged (annotated) full clone, clean | go1.27.1 | — | `v0.1.0` | yes | `false` |
| F6 | `git clone --depth 1 --branch v0.1.0` of the annotated scratch clone | go1.27.1 | — | `v0.1.0` | yes | `false` |
| G3 | Linked worktree (`git worktree add --detach … v0.1.0`) of the scratch-tagged clone | go1.27.1 | — | `v0.1.0` | yes | `false` |
| F7 | Scratch-tagged, one tracked file modified | go1.27.1 | — | `v0.1.0+dirty` | yes | `true` |
| M5 | Scratch-tagged, one untracked file only (revision 2) | go1.27.1 | — | `v0.1.0+dirty` | yes | `true` |
| T4 | Scratch-tagged, one untracked file only | go1.27.1 | R/T settings, shared cache | `v0.0.0-20261112135004-03931079cdeb+dirty` | yes | `true` |
| F8 | Scratch-tagged clone plus one empty commit after the tag | go1.27.1 | — | `v0.1.1-0.20261112151218-86b5ffc3cfec` | the new commit | `false` |
| F9a | Untagged clone, built first into a cache | go1.27.1 | one cache for F9a and F9b | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| F9b | The same clone after `git tag v0.1.0`, same cache as F9a | go1.27.1 | as F9a | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| T1 | Scratch-tagged clone | go1.27.1, go1.26.3, go1.26.8 | R/T settings, shared cache | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| M1 | Untagged clone, `go build -o … ./internal/corpusownership` from the root, as `TestBuiltRunnerEndToEnd` does (revision 2) | go1.27.1 | also `GONOPROXY=none`; fresh cache | (not read; the cache then holds `v0.0.0-20261112135004-03931079cdeb.info`) | — | — |
| M2 | M1's clone, then scratch-tagged, `./cmd/depmag` (revision 2) | go1.27.1 | M1's cache | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| M3 | as M2 (revision 2) | go1.27.1 | M1's cache, `GOPROXY=file://<empty owned dir>` | `v0.1.0` | yes | `false` |
| M4 | Untagged clone (revision 2) | go1.27.1 | fresh cache, `GOPROXY=file://<empty owned dir>`; the cache then holds `v0.0.0-20261112135004-03931079cdeb.info` | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| M4b | M4's clone, then scratch-tagged (revision 2) | go1.27.1 | M4's cache, `GOPROXY=off` | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |
| M4c | as M4b (revision 2) | go1.27.1 | M4's cache, `GOPROXY=file://<empty owned dir>` | `v0.1.0` | yes | `false` |
| F3 | Scratch-tagged clone, from `cmd/depmag` | go1.27.1 | `go build -buildvcs=false -o … .` | `(devel)` | absent | absent |
| G5 | Scratch-tagged clone | go1.27.1 | `GOFLAGS="-modcacherw -buildvcs=false"` | `(devel)` | absent | absent |
| G1 | `git archive 0393107 \| tar -x` into a directory outside any version-control work tree Go recognizes (the whobaseline capture procedure, so placed) | go1.27.1 | with and without `-trimpath` | `(devel)` | absent | absent |
| G2 | `git archive v0.1.0 \| tar -x` of the scratch tag | go1.27.1 | — | `(devel)` | absent | absent |
| G4 | Scratch-tagged clone, `PATH` holding only the toolchain's `bin` (no git) | go1.27.1 | — | `(devel)` | absent | absent |
| F4 | `go test -c -o … ./cmd/depmag`, scratch-tagged clone | go1.27.1, go1.26.3, go1.26.8 | `-buildvcs` not set | `(devel)` | absent | absent |
| R11 | Untagged clone, the documented corpus cross build | go1.27.1 | `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`, R/T settings, shared cache | `v0.0.0-20261112135004-03931079cdeb` | yes | `false` |

Notes on the rows:

- *Measured:* G4's procedure log shows "no repository" for that directory
  because the logging helper's own `git` calls also lacked `git`; the
  directory is the scratch-tagged clone, recorded with `git` available in
  the preceding rows. G4 also stamps `CGO_ENABLED=0`, since no C compiler
  was on that `PATH`.
- *Deduced:* T4 carries the pseudo-version because its shared cache held the
  commit's pseudo-version, as in F9 and M2. M5 measures the same checkout
  state in a fresh cache and stamps the tag-based form.

### Source inspection

*Inspected* in each measured toolchain's source, `$(go env GOROOT)/src`:

- `cmd/go/internal/load/pkg.go`, the call `repo.Stat(ctx, st.Revision)`
  (line 2644 in go1.27.1, 2599 in go1.26.3 and go1.26.8): the main module's
  version is taken from that lookup on the local repository, with `+dirty`
  appended when the VCS status reports uncommitted changes; where no
  version is found, `Main.Version` stays `(devel)`.
- `cmd/go/internal/modfetch/cache.go`, `cachingRepo.Stat`: it first reads a
  cached entry for the revision, then asks the repository and writes what it
  resolves under that version's name (lines 252–270 in go1.27.1).
- The same file's by-hash fallback, `readDiskStatByHash`, which takes a
  pseudo-version already cached for the same 12-hex commit prefix, is
  guarded by `if cfg.GOPROXY == "off" {` (line 485 in go1.27.1, 483 in
  go1.26.3 and go1.26.8), with the comment "Fall back to this resolution
  scheme only if the GOPROXY setting prohibits us from resolving upstream
  tags."
- `runtime/debug/mod.go`: `ReadBuildInfo` returns no build information
  when the linker's module-information string is short,
  `data := modinfo(); if len(data) < 32 { return nil, false }` (lines
  21–23 in go1.27.1). Its doc comment says "The information is available
  only in binaries built with module support", but a GOPATH-mode build
  still carries build information with an empty main module (GP, revision
  7). The not-ok case was produced only deliberately, by blanking that
  string (NI, revision 7).

*Inspected* in the machine's shared module cache, read only, on 2026-11-12:
`cache/download/github.com/lucaf/depmag/@v/` holds, among others,

- `v0.0.0-20261112135004-03931079cdeb.info`, written at 14:51 local time,
  before revision 1's first build;
- `v0.0.0-20261112152947-cb41a89504a3.info`, revision 1's tip, written at
  16:31, after that commit's time of 16:29:47 and while revision 1's
  `make check` was running;
- `v0.1.1-0.20261112151009-ca8f9d4c79ac.info`, written at 16:10 by
  revision 1's own T5 pass, for a commit that exists only in a scratch
  clone;
- `v0.1.0.info`, dated 2026-11-06, naming
  `df3072068666a4fdd046810b773bdc0e9e6a1cfb`, the commit "Propose the first
  public release's scope and versioning".

Who wrote the 14:51 and 2026-11-06 entries was not established. None of the
entries is evidence that any tag was published, and none is used for
anything here. FIRST-RELEASE-SCOPE already keeps that cache out of resolving
the identifier: "The shared local module cache is"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:#`) not used for it.

### What the test suite writes to the module cache

*Corrected in revision 2.* Revision 1 said `TestBuiltRunnerEndToEnd` could
add entries under the module path "but not one for a real commit's hash".
That was false.

- *What the test source establishes.* The test takes the repository root
  as `root`, through `filepath.Abs`
  (`internal/corpusownership/e2e_test.go:101`), and builds the real module
  from it with `runCmd` (`internal/corpusownership/e2e_test.go:106`), with
  `gotool.NewRunner`'s environment, which appends `"GOPROXY=off",`
  (`internal/gotool/gotool.go:58`) to the inherited one, `GOMODCACHE`
  included. It also builds the stub module named `github.com/lucaf/depmag`
  from a temporary commit. Three other tests build main packages of the real
  module from the checkout with VCS stamping: `compare_test.go`'s scopecheck
  build, its `exec.Command` (`internal/corpusownership/compare_test.go:50`),
  under the same runner; and, with the inherited environment,
  `warnings_test.go`'s `exec.Command` (`internal/corpusreport/warnings_test.go:168`)
  and `committed_test.go`'s `exec.Command`
  (`internal/corpusreport/committed_test.go:246`).
- *What was measured.* M1: the repository-root build of
  `./internal/corpusownership`, under `GOPROXY=off` and a fresh cache, wrote
  `v0.0.0-20261112135004-03931079cdeb.info`. M4: an untagged build under a
  non-`off` `GOPROXY` wrote the same entry. M2 and M4b: a later scratch-tagged
  build with that cache under `GOPROXY=off` stamped the pseudo-version. M3
  and M4c: the same build under `GOPROXY=file://<empty owned dir>` stamped
  `v0.1.0`. The test itself was not run in revision 2. Revision 1's code
  review reported running it with an empty cache and finding that entry,
  *relayed*.
- *Measured, revision 7: MC.* In an owned clone of `0393107`, status empty
  before and after, `make check` was run once as
  `GOMODCACHE=SCRATCH/routes/mc/makecheck GOTOOLCHAIN=local GOFLAGS=-count=1 DEPMAG_COLLECT_ROOT="$HOME/depmag-collection" make check`,
  with a fresh, empty `GOMODCACHE` and `git` on `PATH`, and exited 0. Its
  module cache then held two entries under
  `cache/download/github.com/lucaf/depmag/@v/`:
  `v0.0.0-20261112135004-03931079cdeb.info`, whose `Origin.Hash` is
  `03931079cdeb3343fa703ca3734d6d223cf020a0`, the tested commit; and
  `v0.0.0-20261113090740-396a94f3c288.info`, for a commit that exists in
  none of the measured clones, consistent with the temporary commit
  `TestBuiltRunnerEndToEnd` makes for its stub,
  "commit := gitCommitAll(t, tools)"
  (`internal/corpusownership/e2e_test.go:119`). So `make check` writes the
  tested commit's pseudo-version into the module cache of its environment.
- *Measured, revision 9: MC with `GOPROXY=off`, on go1.27.1, go1.26.3 and
  go1.26.8.* Revision 7's MC and revision 8's runs of it on the older
  toolchains set no `GOPROXY`, so they inherited this host's default,
  `https://proxy.golang.org,direct`; their caches hold only DepMag's own
  two entries and the empty toolchain lock described below (revision 10's
  frozen listing, `listings.log`), so nothing was fetched, but
  revision 9 runs MC again on all three toolchains with `GOPROXY=off`, and
  those runs replace them. Each ran in a new owned clone of `0393107`,
  status empty before and after, with a fresh `GOMODCACHE`
  (`SCRATCH/routes/mc/mc-VERSION`) and that toolchain's `bin` first on
  `PATH`; the Makefile runs "GO ?= go" (`Makefile:10`), and under that
  `PATH` `go version` printed `go version go1.27.1 darwin/arm64`,
  `go version go1.26.3 darwin/arm64` and `go version go1.26.8 darwin/arm64`
  and `go env GOPROXY` printed `off`. The command was
  `env PATH=BIN:$PATH GOPROXY=off GOMODCACHE=SCRATCH/routes/mc/mc-VERSION GOTOOLCHAIN=local GOFLAGS=-count=1 DEPMAG_COLLECT_ROOT="$HOME/depmag-collection" make check`.
  Each exited 0, ending "OK  make check". Each cache then held, under
  `cache/download/github.com/lucaf/depmag/@v/`, the tested commit's
  `v0.0.0-20261112135004-03931079cdeb.info` and one entry for another
  commit, `2ed8ead6632946b59cba9b569ff6144eff7b4f67`,
  `03a8a5a5c38d0ff260ae1775dcb480cdcd703d3a` and
  `9f11411a2ead1f6d2b85a2464fc57870c9266805` respectively, consistent with
  that run's temporary stub commit: the frozen check finds none of the
  three in its clone, in the base clone, in P10 or in the worktree. Besides
  them each cache holds only an empty
  `golang.org/toolchain/@v/v0.0.1-go1.99.0.darwin-arm64.lock` (every file
  of each cache, with its size, in revision 10's frozen `listings.log`),
  consistent
  with the suite's test that the Go command "sets out to download go1.99"
  (`internal/collect/offline_test.go:127`) and is refused; nothing was
  downloaded.
- *What is inferred, not run.* The acceptance gate runs
  `make -C "$VERIFY_WT" check` (`ai-governance/scripts/accept.sh:252`) in the
  owner's environment, so by MC it would do the same for every commit it
  accepts, the release commit included, before that commit can be tagged.
  The gate itself was not run (*Unmeasured routes*). The 16:31 entry for
  revision 1's tip is consistent with this; that entry's writer was not
  identified by measurement.

### Deductions

- *Deduced from F1.* The conditional statement in FIRST-RELEASE-SCOPE's
  original proposal, that a build stamping `(devel)` carries build
  information, whose sentence begins "A build reporting"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:#`, "is not relied on to name one. A build reporting"), does not describe a
  current checkout build: a clean, untagged checkout build stamps a
  pseudo-version on all three toolchains. F3, G1, G2, G4 and G5 recorded no
  VCS state and stamped `(devel)`.
- *Deduced from F9b, T1, M2 and M4b, and limited to `GOPROXY=off`.* A
  clean build of a tagged commit stamps the pseudo-version when the module
  cache already holds that commit's pseudo-version, and the tag in a fresh
  cache (F2). `vcs.revision` and `vcs.modified` were the same either way.
  With `make check` writing that entry (MC), a build of the
  release tag under `GOPROXY=off`, with the module cache of an environment
  that verified the release commit, would stamp the pseudo-version.
- *Deduced from source, and measured only with `GOPROXY=file://<empty owned dir>`.*
  Under any `GOPROXY` other than `off` the by-hash fallback is not taken, so
  the tag is stamped from the same cache (M3, M4c). That the default
  setting, `https://proxy.golang.org,direct`, behaves the same is a reading
  of the source guard, which compares with `off` alone; it was not measured.
- *Deduced from F2, F2t, F2a, F6 and G3.* FIRST-RELEASE-SCOPE's stage A
  requires a fresh environment with "its own isolated `GOPATH`, module cache
  and build cache"; a clean checkout of a tag built in a fresh cache stamps
  the tag.
- *Deduced from G1 and G2.* A source tree built outside any version-control
  work tree, such as an archive of the tag extracted there, stamps
  `(devel)`. *Inspected, revision 7:* the Go command looks for the work
  trees of four systems, `vcsList` holding `vcsHg`, `vcsGit`, `vcsSvn` and
  `vcsFossil` (go1.27.1 `cmd/go/internal/vcs/vcs.go`, lines 120–125), whose
  roots it recognizes by `.hg`, `.git`, `.svn`, `.fslckout` or `_FOSSIL_`
  (lines 150–315); neither G1's nor G2's directory, nor any directory above
  them, holds one. A tree inside a Mercurial, Subversion or Fossil work tree
  is unmeasured (*Unmeasured routes*). For trees
  built inside another repository's work tree, see *The limit of build
  metadata*, below.

### The replaced-dependency route

*Measured, revision 3*, offline, in owned scratch clones. A scratch module
`example.com/user` has a `go.mod` with `require github.com/lucaf/depmag VERSION`
and `replace github.com/lucaf/depmag => ../CLONE`, and builds the program
with `go build -o … github.com/lucaf/depmag/cmd/depmag` from its own
directory. The build information was read with `go version -m` and,
independently of any producer mapping, with a scratch reader that prints
`debug/buildinfo.ReadFile`'s `GoVersion`, `Path`, `Main.Path`,
`Main.Version`, `Main.Sum`, `Main.Replace` and `vcs.*` settings. *Revision 7*
rebuilt the reader, a single-file `main` package of module
`example.com/readbi` with no requirements, from its own directory with
`env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-modcacherw GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/readbi go build -o SCRATCH/readbi.bin .`,
and every revision-7 reading below uses that build. This route is distinct from building
the repository as the main module, from a scratch-tagged checkout, from an
archive and from installing a published version.

| ID | `require` | Replacement checkout | Toolchain | `Main.Version` | `Main.Replace` | `vcs.*` |
|---|---|---|---|---|---|---|
| RD1 | `v0.1.0` | untagged clone of `0393107`, clean | go1.27.1, go1.26.3 | `v0.1.0` | `{Path: "../dsrc", Version: "(devel)"}` | none |
| RD2 | `v0.1.0` | scratch-tagged `v0.1.0` clone of `0393107`, clean | go1.27.1 | `v0.1.0` | `{Path: "../dsrc-tag", Version: "(devel)"}` | none |
| RD3 | `v1.0.0` | as RD1 | go1.27.1 | `v1.0.0` | `{Path: "../dsrc", Version: "(devel)"}` | none |

In every row `Main.Path` is `github.com/lucaf/depmag` and `Main.Sum` is
empty. For contrast, the main-module builds F1, F2 and F3, read with the same
reader, record `Main.Replace` as null.

*Inspected* in go1.27.1's `cmd/go/internal/load/pkg.go`: the main package's
module record is taken from the module containing it,
`main = *debugModFromModinfo(p.Module)` (line 2399), so `Main.Version` is the
version of DepMag in the building module's build, and a replacement is
recorded beside it. In RD1–RD3 nothing else requires DepMag, so that
version is the one the building module requires, N2's word. VCS settings are not stamped for such a build; the
comment beside the check reads "main modules in a workspace, but local
replacements don't count" (line 2534).

Under a replacement `Main.Version` is, in RD1–RD3, the version the
building module requires, `v1.0.0` included (RD3), whether or not the replacement
checkout carries a tag (RD2). `Main.Replace.Path` is a filesystem path as
the building module wrote it, which can be machine-local (principle 27).

*Measured, revision 3, prototypes:* RD4 builds two scratch prototypes of the
proposal as the replaced dependency, `require v0.1.0`. Revision 2's P3, which
reads `Main.Version` alone, writes `"producer": {"version": "v0.1.0",
"revision": null, "modified": null}` and the screen line
`  produced by DepMag v0.1.0` for code that is not that release. Revision 3's
P4, with the mapping repaired as P-A states, writes
`{"version": null, "revision": null, "modified": null}` and, in revision 3's
wording since replaced, `  produced by DepMag (no version recorded)`.
*Measured, revision 4:* RD5 builds prototype P5, with N3's present wording,
the same way: `{"version": null, "revision": null, "modified": null}` and
`  produced by DepMag (version not reported)`.

### The limit of build metadata

*Measured, revision 4*, reproducing the semantic review of revision 3 in
owned scratch, go1.27.1, offline. In a scratch clone of `0393107` with a
scratch tag `v0.1.0`, the archived source of the older commit `46452cc` was
extracted into `build/base`, a directory the clone's `.gitignore` ignores
("build/"), so the clone's `git status --porcelain=v1 --untracked-files=all`
stayed empty. Each tree was built with `go build -trimpath -o … ./cmd/depmag`
and a fresh module cache:

| ID | Source compiled | Built in | `Main.Version` | `vcs.revision` | `vcs.modified` | `go version -m` |
|---|---|---|---|---|---|---|
| EN-genuine | `0393107`, the clone's own tree | the clone's root | `v0.1.0` | `03931079cdeb3343fa703ca3734d6d223cf020a0` | `false` | — |
| EN-archive | `46452cc`'s archive | `build/base`, ignored, inside the clone | `v0.1.0` | `03931079cdeb3343fa703ca3734d6d223cf020a0` | `false` | identical to EN-genuine's (`diff` exit 0, 14 lines) |
| EN-archive-nonignored | `46452cc`'s archive | a non-ignored directory inside the clone | `v0.1.0+dirty` | `03931079cdeb3343fa703ca3734d6d223cf020a0` | `true` | — |

The two binaries differ (their sha256 differ), and so does their behaviour:
in `vendorplain`, `who --packages --module ./cmd/v corp.example/auth` exits 0
with EN-genuine and exits 2 with EN-archive, "--packages is not available
in this build.", as `46452cc` did. The Go command finds the repository by
walking up from the working directory,
`repoDir, vcsCmd, err = vcs.FromDir(base.Cwd(), "")` (go1.27.1
`cmd/go/internal/load/pkg.go`, line 2564, *inspected*), and ignored files are not
reported as changes. *Measured, revision 8* (ON), by the owner's
authorization of 2026-11-13, offline, go1.27.1, in owned scratch: a new git
repository whose root holds only `third/`, with no `go.mod` at its root,
and P9's `git archive 38572afd0b7abfce9d123f964d6a8dd11947bc66` extracted
into `third/` and committed, as the repository's one commit
`4ab9ab46f505fd48fff6ba68c15883d9c50c6121`, status empty. Built in
`third/` with
`env GOPROXY=off GOFLAGS=-modcacherw GOMODCACHE=SCRATCH/routes/a/mc-ON go build -o SCRATCH/routes/a/bin-ON ./cmd/depmag`
(also `GOTOOLCHAIN=local GOSUMDB=off`, a fresh module cache), the program
records `Main.Version` `(devel)`, `vcs.revision`
`4ab9ab46f505fd48fff6ba68c15883d9c50c6121`, the outer repository's commit,
and `vcs.modified` `false`. Run in `third/internal/collect/testdata/edgeremoval`,
it writes `{"version": "(devel)", "revision": "4ab9ab46f505fd48fff6ba68c15883d9c50c6121", "modified": false}`
and `  produced by DepMag (devel), revision 4ab9ab46f505fd48fff6ba68c15883d9c50c6121`.
This replaces revision 3's relayed statement of the same layout, which it
confirms.

*Measured, revision 5*, offline, go1.27.1, in owned scratch: EO. A new
repository whose root `go.mod` declares `module example.com/other`, with
`third/` in its `.gitignore`, one commit, and the archive of prototype P5
(`ea432e2`) extracted into `third/`; its status stayed empty. Built with
`go build -o … ./cmd/depmag` in `third/` and a fresh module cache, the
program records `Main.Version` `(devel)`, `vcs.revision`
`ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894`, the outer repository's commit,
and `vcs.modified` `false`. Its document's `producer` is
`{"version": "(devel)", "revision": "ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894", "modified": false}`
and its screen's line
`  produced by DepMag (devel), revision ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894`.
So a `(devel)` version can come with recorded VCS state, here a commit of
another module's repository.

*Measured, revision 6*, offline, go1.27.1, in owned scratch: EOM, EO's layout
in a new outer repository with one untracked file in that repository's work
tree, built from the archive of prototype P6 (`cc0dac6`) in the ignored
`third/` with a fresh module cache. The program records `Main.Version`
`(devel)`, `vcs.revision` `69e5dca867362ed9785dc451aa8815b2bfa3dcb3`, the outer repository's commit,
and `vcs.modified` `true`, with no `+dirty` suffix on the version. Its
document's `producer` is `{"version": "(devel)", "revision": "69e5dca867362ed9785dc451aa8815b2bfa3dcb3",
"modified": true}` and its screen's line
`  produced by DepMag (devel), revision 69e5dca867362ed9785dc451aa8815b2bfa3dcb3, modified`.

*Re-measured, revision 7,* with the commands logged verbatim, in the same
two outer repositories, unchanged since (EO's status still empty; EOM's still
only `?? untracked-outer.txt`). Each program was built in its `third/` with

```sh
env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/ID \
  GOFLAGS=-modcacherw go build -o SCRATCH/bin/ID ./cmd/depmag
```

with `ID` `EO` or `EOM` and a fresh module cache for each, and run in
`third/internal/collect/testdata/edgeremoval` as
`SCRATCH/bin/ID surface --json --goos=linux --goarch=amd64 --cgo=0 ./cmd/app`
and as `SCRATCH/bin/ID surface --goos=linux --goarch=amd64 --cgo=0 ./cmd/app`.
The reader, the documents' `producer` members and the screens' second lines
gave the values above for both, unchanged.

So three things are distinct: the source that was compiled, the repository
state the build embedded, and the producer information derived from that
metadata. **Reported build metadata is not proof that the compiled source
corresponds to the named repository revision or release.** Nothing in the
build information separates EN-genuine from EN-archive, so no mapping of
those fields can. N2 states this boundary; this record does not propose
source verification.

### Offline routes, revision 7

*Measured, revision 7,* go1.27.1, darwin/arm64, offline, in owned scratch,
`SCRATCH` standing for the round's directory. Each command was logged
verbatim with its exit status, and each program was then run, unpiped, in
`internal/collect/testdata/edgeremoval` as
`surface --json --goos=linux --goarch=amd64 --cgo=0 ./cmd/app` and as
`surface --goos=linux --goarch=amd64 --cgo=0 ./cmd/app`, each exiting 0.
The program built is prototype P8 (`6499b12d550b0d26ea7049e655cc594a4241b8a8`),
so its outputs show the proposed mapping applied. Every build except GP's
ran with
`GOTOOLCHAIN=local GOFLAGS=-modcacherw GOCACHE=SCRATCH/gocache GOSUMDB=off`.
Each route had its own module cache, empty before its first command:
`SCRATCH/routes/mc/ID` with `ID` `inst`, `run`, `dep`, `vend`, `tool`,
`fork` and `samever` for IN, RN, DP, VN, TL, RF and RS, and `SCRATCH/mc/NI`
for NI; RN's four `go run` invocations shared `mc/run`, the first of them
filling it. WO and WI shared `SCRATCH/routes/mc/ws`, WO first; under
`GOPROXY=off` a shared cache is what turns a tag into a pseudo-version
(F9b), but neither build involves a tag, and after both the cache held only
WI's `v0.0.0-20261113085440-6499b12d550b.info` (the whole cache listed in
revision 10's frozen `listings.log`). GP ran in GOPATH mode,
with `GOFLAGS=` and no module cache.

*The owned proxy.* The routes that fetch a module version use
`GOPROXY=file://SCRATCH/routes/proxy`, a directory written for this
measurement, not a published module. It serves `github.com/lucaf/depmag` at
`v0.1.0` and `v0.1.1`, and `example.com/fork` at `v0.2.0`, each zip holding
P8's 440 tracked files that lie in no nested module (130 nested modules
left out, as a module zip leaves them out), each `.mod` P8's `go.mod`
(`module github.com/lucaf/depmag`, no requirements). The `v0.1.0` zip's
SHA-256 is `d1a6815866ad5826e05785e0998e3669dbceb5c5487e42e972928b80170a7c26`.
A proxy built from a scratch tree is not the public module proxy, and does
not establish what a published tag would serve.

| ID | Route | Command (from the directory named) | `Main.Version` | `Main.Replace` | `vcs.*` | `producer` | Screen line |
|---|---|---|---|---|---|---|---|
| IN | `go install …@version` | `GOPROXY=file://SCRATCH/routes/proxy GOBIN=SCRATCH/routes/bin-inst go install github.com/lucaf/depmag/cmd/depmag@v0.1.0` | `v0.1.0` | none | none | `{"version": "v0.1.0", "revision": null, "modified": null}` | `  produced by DepMag v0.1.0` |
| RN | `go run …@version` | `GOPROXY=file://SCRATCH/routes/proxy go run github.com/lucaf/depmag/cmd/depmag@v0.1.0 surface …`, from `edgeremoval` | not read | not read | not read | as IN | as IN |
| DP | A dependency of another module | in `example.com/user`, `require github.com/lucaf/depmag v0.1.0`: `go mod download github.com/lucaf/depmag`, then `go build -o SCRATCH/routes/bin-dep github.com/lucaf/depmag/cmd/depmag` | `v0.1.0` | none | none | as IN | as IN |
| VN | Vendored in another module | the same module with a `tools.go` importing `github.com/lucaf/depmag/cmd/depmag`: `go mod tidy`, `go mod vendor`, then `GOPROXY=off go build -mod=vendor -o … github.com/lucaf/depmag/cmd/depmag` | `v0.1.0`, `Main.Sum` empty | none | none | as IN | as IN |
| TL | The `tool` directive | in a new `example.com/user`: `go get -tool github.com/lucaf/depmag/cmd/depmag@v0.1.0`, then `go tool -n depmag` for the program `go tool` runs, and, separately, `GOPROXY=off go build -o … github.com/lucaf/depmag/cmd/depmag` | `v0.1.0`, both programs | none | none | as IN, both programs | as IN |
| RF | Replacement by another module path | `require github.com/lucaf/depmag v0.1.0` and `replace github.com/lucaf/depmag => example.com/fork v0.2.0`: `go mod download all`, then `go build -o … github.com/lucaf/depmag/cmd/depmag` | `v0.1.0` | `{Path: "example.com/fork", Version: "v0.2.0"}`, with its sum | none | `{"version": null, "revision": null, "modified": null}` | `  produced by DepMag (version not reported)` |
| RS | Same-path version replacement | `replace github.com/lucaf/depmag v0.1.0 => github.com/lucaf/depmag v0.1.1`, then as RF | `v0.1.0` | `{Path: "github.com/lucaf/depmag", Version: "v0.1.1"}`, with its sum | none | as RF | as RF |
| WO | `go.work`, from outside the checkout | a directory that is no work tree, holding `go.work` (`go 1.26.3`, `use ./wclone`) and a clone of P8 as `wclone`: `GOPROXY=off go build -o … github.com/lucaf/depmag/cmd/depmag` there | `(devel)` | none | none | `{"version": "(devel)", "revision": null, "modified": null}` | `  produced by DepMag (devel)` |
| WI | `go.work`, inside the checkout | the same clone, with `go.work` (`go 1.26.3`, `use .`) at its root, which the repository's `.gitignore` ignores (`/go.work`), status empty: `GOPROXY=off go build -o … ./cmd/depmag` | `v0.0.0-20261113085440-6499b12d550b` | none | `vcs.revision` `6499b12d550b0d26ea7049e655cc594a4241b8a8`, `vcs.modified` `false` | `{"version": "v0.0.0-20261113085440-6499b12d550b", "revision": "6499b12d550b0d26ea7049e655cc594a4241b8a8", "modified": false}` | `  produced by DepMag v0.0.0-20261113085440-6499b12d550b, revision 6499b12d550b0d26ea7049e655cc594a4241b8a8` |
| GP | GOPATH mode | P8's `git archive HEAD` extracted under `SCRATCH/routes/gopath/src/github.com/lucaf/depmag`: `env GO111MODULE=off GOPATH=SCRATCH/routes/gopath GOFLAGS= GOPROXY=off go build -o … ./cmd/depmag` | `""`, `Main.Path` `""` | none | none | `{"version": null, "revision": null, "modified": null}` | `  produced by DepMag (version not reported)` |
| NI | No build information | from P8's clone: `GOPROXY=off go build -ldflags=-X=runtime.modinfo= -o … ./cmd/depmag` | `""`, `Path` `""` | none | none | `{"version": null, "revision": null, "modified": null}` | `  produced by DepMag (version not reported)` |

Notes on the rows:

- `go version -m` of IN, DP and TL shows the `mod` line with the zip's
  `h1:` sum; VN's has none. RN's build information was not read in
  revision 7; its outputs are IN's. `go run` keeps the program it builds in
  the build cache (`a1.CacheExecutable = true`, go1.27.1
  `cmd/go/internal/run/run.go`, line 175, *inspected*), and revisions 9 and
  10 read RN's through the reader (*Checkout routes and the older
  toolchains*).
- WO stamps no VCS state because the directory the build runs from lies in
  no work tree, although the module it builds is a clone: the Go command
  finds the repository from the working directory (*The limit of build
  metadata*). WI, run from the clone's root, stamps the clone's commit.
- GP, a build without module support, still carries build information:
  `Path` set and an empty main module. *Revision 7* also built the base
  commit `0393107` this way, with the same reading (`Main.Path` and
  `Main.Version` empty, no `vcs.*` settings), and a one-file GOPATH-mode
  program calling `debug.ReadBuildInfo` printed `ok=true`, with
  `Main.Path` and `Main.Version` empty.
- NI blanks the linker's `runtime.modinfo` string. The same one-file
  program, built in GOPATH mode with `go build -ldflags=-X=runtime.modinfo= …`,
  printed `ok=false`: `debug.ReadBuildInfo` returned no build information.
  For DepMag the reader found no module or setting, and the program wrote
  the all-null producer. No build route in the repository passes
  `-ldflags`; NI is the case item 1's "no build information" row stands
  for, produced deliberately.
- RF and RS record `Main.Replace`, so the mapping reports no version, as
  for RD1–RD5. The reason is N2's ground, not a measured mismatch: the owned
  proxy serves the same P8 tree as `v0.1.0`, `v0.1.1` and the fork's
  `v0.2.0`, so in RS the required version's code is byte-identical to the
  code compiled. What RD1–RD3, RF and RS measure is that under a
  replacement `Main.Version` is the required version. That this holds
  whatever is compiled is *deduced*, not measured. *Inspected* in go1.27.1
  `cmd/go/internal/load/pkg.go`: the record is built from the module as
  the build resolved it, `main = *debugModFromModinfo(p.Module)` (line
  2399), whose version is the module's version in the build,
  `version := mi.Version` (line 2381), not anything read from the files
  compiled. The record can name the module zip that was downloaded: a
  module with no replacement of its own, a version, and the build not in
  vendor mode, `} else if mi.Version != "" && cfg.BuildMod != "vendor" {`
  (line 2391), gets `dm.Sum = modfetch.Sum(…)` (line 2392), the zip's hash
  "if present in the download cache" (`cmd/go/internal/modfetch/fetch.go`,
  lines 876–877): the content of the module cache's `ziphash` file for
  that version, `data, err := lockedfile.Read(ziphash)` (line 888), kept
  if it is a well-formed sum (lines 892–894). A replaced module's record
  holds the replacement's record, `dm.Replace = debugModFromModinfo(mi.Replace)`
  (line 2390), and so that replacement's sum where it has one: RF's and
  RS's `Main.Replace` sum, as IN's `Main.Sum` for an unreplaced install.
  VN, built in vendor mode, records none, nor does a checkout build, whose
  main module's version is stamped only after the record is built,
  `info.Main.Version = vers` (line 2658), WI's `Main.Sum` having been
  measured empty (revision 7), nor a directory replacement (RD1–RD3). The
  sum is what the module cache recorded for the zip, not a check of the
  files compiled. *Measured, revision 12*
  (`sumcheck.log`), offline in owned scratch: a module requiring
  `github.com/lucaf/depmag v0.1.0`, its fresh cache filled from `R7PROXY`
  (here and below, revision 7's owned proxy directory,
  `SCRATCH7/routes/proxy`, `SCRATCHn` being revision *n*'s scratch
  directory),
  built `github.com/lucaf/depmag/cmd/depmag` under `GOPROXY=off`; the
  module's `cmd/depmag/main.go` in that cache was then edited and the
  program built again. The commands, each with
  `GOTOOLCHAIN=local GOSUMDB=off GOFLAGS=-modcacherw GOCACHE=SCRATCH12/sumcheck/gocache GOMODCACHE=SCRATCH12/sumcheck/mc`,
  were `GOPROXY=file://R7PROXY go mod download github.com/lucaf/depmag` and
  `GOPROXY=off go build -o SCRATCH12/sumcheck/bin-genuine github.com/lucaf/depmag/cmd/depmag`
  in `SCRATCH12/sumcheck/user`; then
  `sed -i '' 's/is a flag, not a command/ALTERED IN THE MODULE CACHE/'`
  on `SCRATCH12/sumcheck/mc/github.com/lucaf/depmag@v0.1.0/cmd/depmag/main.go`;
  then the same build to `SCRATCH12/sumcheck/bin-altered`, each binary read
  with `go version -m`, and `GOPROXY=off go mod verify`. Revision 13
  re-read both binaries with `go version -m` under
  `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` (`p9-readings.log`), as
  revision 12's reading command carried no environment settings of its
  own. The two `go version -m` outputs are identical apart
  from the binary's path on their first line, both
  `mod github.com/lucaf/depmag v0.1.0 h1:vorHS1HwAkMfvv36aiXX6dHOin3+yl6ad0R9xlynyWw=`,
  while the binaries differ (SHA-256
  `df10f72dedde9b1e76191b8539f9d9a1a9b1deaf42219bd28b2a7460c656c0db` and
  `7ba1d5391966254a2988e605bcd90226707eabe7ae93124cbbe34d255d7698a3`) and so
  does their output for `--version`; `go mod verify` reports "dir has been
  modified". In RD3 the required `v1.0.0` names no code at all.

### Checkout routes and the older toolchains, revisions 8 to 12

*What revision 8 ran, and what revision 9 replaces.* Revision 8 ran IN,
DP, VN, TL, RF and RS on go1.26.3 and go1.26.8 under the owner's
authorization of 2026-11-13, whose condition was "no network:
GOPROXY=off". DP, VN, TL, RF and RS filled their fresh caches with
`go mod download` from revision 7's owned `file://` proxy before building
under `GOPROXY=off`; revision 9 runs them again under the owner's later
standing authorization, which allows `GOPROXY=file://<owned proxy dir>`
alone with `GOSUMDB=off`, and those runs replace revision 8's. Revision 8's
paragraph on the remaining routes on the older toolchains claimed screen
lines for CR and TR and outputs for EO and EOM that were never produced;
revision 9 measures them, below, and that paragraph is withdrawn. Revision
8's WO, WI, GP, NI and ON runs on the older toolchains did run each program
for its document and its screen, and are kept: they give the values of
the go1.27.1 rows, WI stamping its clone's commit of P9,
`v0.0.0-20261113101956-38572afd0b7a`, GP built in GOPATH mode with no
module cache, and ON stamping that run's own new outer commit,
`5be40f6d0dc02bc93b9f9c1410af75164f6473ea` (go1.26.3) and
`de908e0db545ca0355dfb700da344c939e4d6e79` (go1.26.8).

*IN under `GOPROXY=off`, revisions 11 and 12.* Revision 8's runs of IN-off
were seeded with `GOPROXY=file://…` under an authorization whose condition
was `GOPROXY=off`; revision 11 ran them again under the owner's standing
authorization, which allows that seeding (`routes11.log`), and revision 12
once more from an empty owned working directory recorded with `pwd` and
`ls -A` on each logged line (`routes12.log`); those runs replace revision
8's. On go1.27.1, go1.26.3 and go1.26.8, in `SCRATCH12/routes/goVERSION/wd`,
a fresh cache (`SCRATCH12/routes/goVERSION/mc-INoff`) is filled with
`go mod download github.com/lucaf/depmag@v0.1.0` under
`GOPROXY=file://R7PROXY` alone and `GOSUMDB=off`, and then
`GOPROXY=off GOBIN=SCRATCH12/routes/goVERSION/bin-INoff go install github.com/lucaf/depmag/cmd/depmag@v0.1.0`
exits 1 on each, in both revisions, with "go: github.com/lucaf/depmag/cmd/depmag@v0.1.0:
loading deprecation for github.com/lucaf/depmag: module lookup disabled by
GOPROXY=off", installing nothing.

*IN from an owned local file proxy, revision 8, kept.* By the owner's
separate authorization, IN on go1.26.3 and go1.26.8 is an *install from an
owned local file proxy*:
`env GOTOOLCHAIN=local GOSUMDB=off GOPROXY=file://R7PROXY GOFLAGS=-modcacherw GOMODCACHE=SCRATCH8/routes/a/goVERSION/mc-IN-fp GOBIN=… GO install github.com/lucaf/depmag/cmd/depmag@v0.1.0`,
with `GOPROXY` naming that directory and nothing else. On both it records
`Main.Version` `v0.1.0` with the zip's `Main.Sum` and no `vcs.*` settings,
and writes `{"version": "v0.1.0", "revision": null, "modified": null}` and
`  produced by DepMag v0.1.0`. `R7PROXY`, defined above, is revision 7's
owned proxy directory, `SCRATCH7/routes/proxy`; revision 9 re-hashed its
`v0.1.0` zip before use
(`d1a6815866ad5826e05785e0998e3669dbceb5c5487e42e972928b80170a7c26`). It
serves P8's tree, so every program built from it is P8's, whose production
code is P5's like every prototype's since. Installing from the public proxy
stays unmeasured (*Unmeasured routes*).

*Measured, revision 9,* except RN's go1.27.1 run, which is revision 10's as
its row states, offline. The tagged `go install` (TI) on all three
toolchains, the untagged one (CI) on go1.26.3 and go1.26.8, and RN on those
two ran under the owner's authorizations (a), (b) and (c) of 2026-11-13;
every other row under the owner's standing authorization of the same day.
Both sets of conditions: owned scratch clones only, scratch tags only there;
`GOTOOLCHAIN=local` with the installed go1.27.1, go1.26.3 and go1.26.8;
`GOSUMDB=off`; `GOPROXY=off`, or `GOPROXY=file://R7PROXY` alone where a
module version is fetched; a fresh owned module cache per measurement,
named in its command (`SCRATCH9/routes/a/goVERSION/mc-ID`, with `-json` and
`-screen` suffixes for the two runs of each `go run` route); `GOBIN` an owned
directory for every `go install`. In this section `SCRATCHn` is revision
*n*'s scratch directory, and `SCRATCH` elsewhere is the directory of the
revision a measurement is labelled with. The checkout routes build P10
(`20f804894d70034369e0a7f2dae9424a83297162`) from two owned clones per
toolchain, one untagged (`git tag --points-at HEAD` empty) and one carrying
the lightweight scratch tag `v0.1.0`, both with an empty status before and
after. `go run` is run through `go run -exec SCRATCH9/execread.sh`, a
helper in the round directory that records the built program's build
information with the reader and then runs the program, so `go run` keeps
no build directory of its own. The only build directory at the scratch
root at the end of revision 9's route runs was `go-build2879210506`
(`routes9.log`, its last command), created 2026-11-12 18:29, the day
before (revision 10's frozen `listings.log`). A `go run` of the checkout runs
`surface --json --goos=linux --goarch=amd64 --cgo=0 ./cmd/depmag` and
`surface --goos=linux --goarch=amd64 --cgo=0 ./cmd/depmag` from the clone's
root, each with its own fresh cache; the other programs run in
`internal/collect/testdata/edgeremoval` with `./cmd/app`. Every route gives
the same values on all three toolchains, `GoVersion` aside:

| ID | Route | Command, from the directory named | `Main.Version` | `vcs.*` | `producer` | Screen line |
|---|---|---|---|---|---|---|
| CR | `go run` from an untagged checkout, `-buildvcs` unset | the clone's root: `GOPROXY=off go run -exec SCRATCH9/execread.sh ./cmd/depmag surface --json …` and the screen form | `(devel)` | none | `{"version": "(devel)", "revision": null, "modified": null}` | `  produced by DepMag (devel)` |
| TR | `go run` from the scratch-tagged checkout, `-buildvcs` unset | as CR, in the tagged clone | `(devel)` | none | as CR | as CR |
| CRV | `go run -buildvcs=true` from the untagged checkout | as CR with `-buildvcs=true` | `v0.0.0-20261113120539-20f804894d70` | `vcs.revision` `20f804894d70034369e0a7f2dae9424a83297162`, `vcs.modified` `false` | `{"version": "v0.0.0-20261113120539-20f804894d70", "revision": "20f804894d70034369e0a7f2dae9424a83297162", "modified": false}` | `  produced by DepMag v0.0.0-20261113120539-20f804894d70, revision 20f804894d70034369e0a7f2dae9424a83297162` |
| TRV | `go run -buildvcs=true` from the scratch-tagged checkout | as TR with `-buildvcs=true` | `v0.1.0` | as CRV | `{"version": "v0.1.0", "revision": "20f804894d70034369e0a7f2dae9424a83297162", "modified": false}` | `  produced by DepMag v0.1.0, revision 20f804894d70034369e0a7f2dae9424a83297162` |
| CRG | `go run` with `GOFLAGS='-modcacherw -buildvcs=true'`, untagged | as CR, document only, each with its own fresh cache | as CRV | as CRV | as CRV | not run |
| CI | `go install` from the untagged checkout | the clone's root: `GOPROXY=off GOBIN=SCRATCH9/routes/a/goVERSION/bin-CI go install ./cmd/depmag` | as CRV | as CRV | as CRV | as CRV |
| TI | `go install` from the scratch-tagged checkout | as CI, in the tagged clone, `GOBIN=…/bin-TI` | `v0.1.0` | as CRV | as TRV | as TRV |
| EO, EOM | revision 5's and 6's layouts, go1.26.3 and go1.26.8 | `third/` of each outer repository: `GOPROXY=off go build -o … ./cmd/depmag`, then both forms | `(devel)` | EO `ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894`, `false`; EOM `69e5dca867362ed9785dc451aa8815b2bfa3dcb3`, `true` | as on go1.27.1 (*The limit of build metadata*) | as on go1.27.1 |
| DP, VN, TL, RF, RS | as revision 7's rows, go1.26.3 and go1.26.8 | each fresh cache filled with `go mod download` under `GOPROXY=file://R7PROXY` alone, then every build under `GOPROXY=off`; TL's program is the path `go tool -n depmag` printed, logged, and is the only TL program built on these toolchains | as revision 7's rows; TL's one program `v0.1.0` | none | as revision 7's rows | as revision 7's rows |
| RN | `go run …@v0.1.0`, go1.26.3 and go1.26.8, and go1.27.1 (revision 10: logged in `rn127.log`, under the owner's standing authorization, with revision 10's byte-identical copy `SCRATCH10/execread.sh` and its own fresh caches `SCRATCH10/mc/RN-json` and `SCRATCH10/mc/RN-screen`), *from an owned local file proxy* | `edgeremoval`: `GOPROXY=file://R7PROXY go run -exec SCRATCH9/execread.sh github.com/lucaf/depmag/cmd/depmag@v0.1.0 surface --json …` and the screen form | `v0.1.0` | none | `{"version": "v0.1.0", "revision": null, "modified": null}` | `  produced by DepMag v0.1.0` |
| RN-off | RN under `GOPROXY=off`, go1.27.1, its cache filled first | `go mod download` under `GOPROXY=file://R7PROXY` alone, then `GOPROXY=off go run github.com/lucaf/depmag/cmd/depmag@v0.1.0 surface --json …`, without `-exec` | — | — | exit 1, "loading deprecation for github.com/lucaf/depmag: module lookup disabled by GOPROXY=off" | — |

EO's and EOM's source trees, hashed before and after the builds with
`find . -path ./.git -prune -o -type f -print | LC_ALL=C sort | xargs shasum -a 256 | shasum -a 256`,
gave `c86fa58c1c18548dac4659651eec94f274e7a69030f515d97de6b7040869f950` and
`75f689430ed415c5293a5e40653fe889cd779051b95978ae5a88a97d15a5c034` both
times, and their outer repositories' status was unchanged (EO's empty,
EOM's `?? untracked-outer.txt`). RN-off on go1.26.3 and go1.26.8 is
revision 11's, replacing revision 8's for the same reason as IN-off: the
same seeding under the standing authorization, then
`GOPROXY=off go run github.com/lucaf/depmag/cmd/depmag@v0.1.0 surface --json …`
in `edgeremoval`, exiting 1 with the same refusal on both
(`routes11.log`). That the refusal does not depend on how the cache was
filled is *inspected*, not measured, in go1.27.1: `go run` and
`go install` at a version load the package outside any module
(`PackagesAndErrorsOutsideModule`), which checks the module's
deprecation, `modload.CheckDeprecation` (`cmd/go/internal/load/pkg.go`,
line 3447); that asks for the latest version,
`queryLatestVersionIgnoringRetractions` (`cmd/go/internal/modload/modfile.go`,
line 321), and the repository lookup under the proxy setting `off`
returns `errRepo{path, errProxyOff}` (`cmd/go/internal/modfetch/repo.go`,
line 272), whose message is the one measured, "module lookup disabled by
GOPROXY=off" (line 294).

*Inspected* in go1.27.1: `go run` loads its package with
`pkgOpts := load.PackageOpts{MainOnly: true}` (`cmd/go/internal/run/run.go`,
line 104), without `AutoVCS`, while `go build` and `go install` set
`AutoVCS: true` (`cmd/go/internal/work/build.go`, lines 472 and 701). The
setting decides: under `-buildvcs=true`, `wantVCS = true` (line 2549 of
`cmd/go/internal/load/pkg.go`); under the default `auto`,
`wantVCS = autoVCS && !p.IsTestOnly()` (line 2551). So a `go run` of a
checkout with `-buildvcs` unset records no VCS state and, with no version
derived from VCS, `(devel)`, tagged or not (CR, TR); with `-buildvcs=true`,
on the command line or in `GOFLAGS`, it stamps as `go build` does (CRV,
TRV, CRG). The checkout rows of P-B describe `go build` and `go install`,
and `go run` where `-buildvcs=true` is set.

### Unmeasured routes

Each route below needs something this host or this session's authorization
does not provide; each is stated as unmeasured, with that prerequisite.

| Route | Missing prerequisite |
|---|---|
| `go install github.com/lucaf/depmag/cmd/depmag@v0.1.0` and `go run …@v0.1.0` from the public module proxy | Network access and a published tag; neither is authorized. IN and RN measure the same commands against an owned `file://` proxy, which does not establish what the public proxy would serve. |
| A tagged build with the default `GOPROXY`, `https://proxy.golang.org,direct` | The setting names a network service; the offline authorization measured `off` and owned `file://` directories only. |
| A forge-generated source archive of a tag | Network access and a published tag. G2 is a local `git archive`, not a forge download. |
| Linux hosts | No Linux host is available to this session. `docker`, `lima`, `limactl`, `colima` and `utmctl` are installed on this macOS host (`command -v`, frozen in revision 9's routes log), but starting a container or virtual machine uses resources this candidate does not own and may need an image from the network; the prerequisite is the owner's authorization to start a Linux guest with an image already available offline. WSL does not apply to a macOS host. |
| Toolchains other than go1.26.3, go1.26.8 and go1.27.1 | Not installed locally, and installing one needs the network. |
| A tree inside a Mercurial, Subversion or Fossil work tree | `hg`, `svn` and `fossil` are not installed (`command -v` finds none of them; revision 8's `fs-checks.log` and revision 9's routes log), and installing one needs the network. |
| `accept.sh` itself writing the cache | Running the acceptance gate is outside this candidate's authorization. It runs `make -C "$VERIFY_WT" check` (`ai-governance/scripts/accept.sh:252`), whose effect on a fresh cache MC measures (*What the test suite writes to the module cache*). |

### Relayed

The values in the tables are this session's measurements. Statements
relayed from the reviews are marked where they are used. The repository's earlier statements on what
builds stamp (FIRST-RELEASE-SCOPE's conditional, and its *Verification gaps*
line "What an untagged build stamps is not measured"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:#`)) are superseded as facts
by the measurements here, not by any record's authority.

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

*Measured* with the checker built from `0393107`
(`go build -o SCRATCH/scopecheck ./internal/scopecheck`) on two
`surface --json --cgo=0 ./cmd/app` documents of
`internal/collect/testdata/edgeremoval`, one with
`--goos=linux --goarch=amd64` and one with `--goos=darwin --goarch=arm64`,
written by a binary built from the same commit. A `producer` member was then
inserted after `schema_version` by a scratch script. Each exit status was
read from an unpiped run. S1–S4 were first measured in revision 1, which
kept only S1's and S2's outputs. *Revision 7* re-measured all four on
revision 1's documents, with the checker rebuilt from `0393107` by
`env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-modcacherw GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/sc go build -o SCRATCH/bin/scopecheck-base ./internal/scopecheck`
in an owned clone, each run as `SCRATCH/bin/scopecheck-base TARGET AGGREGATE`
with its standard output and standard error kept: exit 0, 0, 2 and 2, with
the outputs in the table. S2n, S3n and S5 are revision 2's, and S2a and
S2ad revision 3's, each kept with their exit statuses.

| ID | Documents | Exit | Output |
|---|---|---|---|
| S1 | linux, no producer, against itself | 0 | `verdict unchanged` |
| S2 | linux with `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` against linux with `{(devel), null, null}` | 0 | `verdict unchanged`; no line names the producer |
| S2n | linux with `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` against linux with `{v0.1.1-0.20261112151218-86b5ffc3cfec, 86b5ffc3cfec8f0f5cd8b07de2f8aa2fbb3d1b0f, true}` | 0 | `verdict unchanged`; no line names the producer |
| S3 | linux and darwin, both with `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` | 2 | on standard error, "scopecheck: the two documents' effective_context differ in goarch, goos; a comparison across contexts would mix a context change with the scope change it measures, so none is made" (revision 7) |
| S3n | as S3 (revision 2) | 2 | the same refusal |
| S4 | linux and darwin, no producer (control) | 2 | the same refusal, word for word (revision 7) |
| S5 | linux with `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` against the same with `effective_context.toolchain` set to `go1.26.3` | 0 | `verdict unchanged`, with the toolchain warning on standard error |
| S2a | linux with `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` against linux with no `producer` member, in both orders | 0 | `verdict unchanged` |
| S2ad | linux with `{(devel), null, null}` against linux with no `producer` member, in both orders | 0 | `verdict unchanged` |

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

- `version`: the DepMag module's version as the build stamped it
  (`debug.BuildInfo.Main.Version`), verbatim, `(devel)` included; `null`
  where the build information is unavailable, the stamp is empty, or
  `Main.Replace` is set.
- `revision`: the build's `vcs.revision` setting, verbatim; `null` where the
  build recorded none.
- `modified`: the build's `vcs.modified` setting as a boolean; `null` where
  the build recorded none. It is true where the build recorded its tree as
  modified, an untracked file alone included (M5, T4), under git's default
  status configuration. Git configuration that hides untracked files,
  such as `status.showUntrackedFiles=no`, makes the same tree record
  `false`: *measured* for global configuration, staged in owned files
  named by `GIT_CONFIG_GLOBAL` (revision 12), and for system
  configuration, staged in an owned file named by `GIT_CONFIG_SYSTEM`
  (revision 13), both under item 5.

The object is always present; its members are `null`, not omitted, where
there is no value, under §8.4's existing rule. It carries no path: not
`BuildInfo.Path`, not `Main.Replace.Path`, not module directories and not
build settings such as
`-ldflags`, which could hold a machine-local path (principle 27). It is not
the build toolchain's `GoVersion` and not `effective_context.toolchain`.

*Why an object, and why the revision.* Under `GOPROXY=off` the stamped
version of a tagged commit can be a pseudo-version (F9b, T1, M2, M4b) while
the build recorded the tag's commit as `vcs.revision`; a single version
string would lose that. Like the version, the revision is what the build
recorded, subject to *The limit of build metadata*.

*Why `null` under a replacement* (revision 3). N2 gives the ground: where
DepMag was built as a replaced module of another module's build, the version
that build requires is not reported as DepMag's (RD1–RD5). The mapping reads `Main.Version`, the presence of `Main.Replace`
and the `vcs.revision` and `vcs.modified` settings, and nothing else; it never
reports `Main.Replace.Path`. The rule turns on `Main.Replace` alone: a build
with no VCS settings and no replacement, such as an archive build, keeps its
stamp verbatim. Whether the document should also say that a replacement was
built is an owner choice (OC10).

*Why verbatim.* The program does not interpret the stamp, as it does not
interpret the toolchain it records. `(devel)` is the Go command's own
value where it derived no module version, so it is not a misleading
value under principle 33. The alternative of mapping it to `null` is listed
for the owner (OC3).

*Position.* Second in the envelope, after `schema_version`, so every
document carries it at one place and a reader can find the producer before
the result.

### P-B. Values, route by route

From the measurements, with the proposal's mapping applied:

| Build | `version` | `revision` | `modified` | Rows |
|---|---|---|---|---|
| Release: clean checkout of the tag, fresh module cache, `go build` or `go install` | `"v0.1.0"` | the tag's commit | `false` | F2, F2t, F2a, F6, G3, TI |
| Release commit, `GOPROXY=off`, a module cache that already holds the commit's pseudo-version | the pseudo-version | the tag's commit | `false` | F9b, T1, M2, M4b |
| Release commit, that cache, `GOPROXY` an empty owned `file://` directory | `"v0.1.0"` | the tag's commit | `false` | M3, M4c |
| Clean untagged checkout, `go build` or `go install` | `"v0.0.0-<time>-<12 hex>"`, or `"v0.1.1-0.<time>-<12 hex>"` after a tag | the commit | `false` | F1, F8, R11, WI, CI |
| `go run ./cmd/depmag` from a clean checkout, tagged or not, `-buildvcs` unset | `"(devel)"` | `null` | `null` | CR, TR |
| `go run -buildvcs=true ./cmd/depmag`, or with `-buildvcs=true` in `GOFLAGS`, from a clean checkout | the tag, or the pseudo-version | the commit | `false` | TRV, CRV, CRG |
| Tracked change, or an untracked file, under git's default status configuration | the above with `+dirty` | the commit | `true` | F7, M5, T4 |
| `-buildvcs=false`, a tree outside any version-control work tree, no `git` on `PATH`, or a build run from a working directory outside any work tree while the module it builds is a clone (a `go.work` outside the checkout), with no VCS settings recorded | `"(devel)"` | `null` | `null` | F3, G5, G1, G2, G4, WO |
| A test binary built by `go test` without `-buildvcs`, the producer that in-process tests calling `run()` see | `"(devel)"` | `null` | `null` | F4; P9's `go test -c` of `./internal/report` (revision 8) |
| Installed or run at a version, or built as another module's dependency or tool, vendored or not, from an owned `file://` proxy | `"v0.1.0"` | `null` | `null` | IN, RN, DP, VN, TL |
| Built as another module's dependency under a `replace`: a local directory, another module path, or another version of the same path | `null` | `null` | `null` | RD1–RD4, RF, RS |
| No build information, or an empty main module (GOPATH mode) | `null` | `null` | `null` | NI, GP |
| Default `GOPROXY`; `go install …@v0.1.0` from the public proxy | unmeasured | unmeasured | unmeasured | — |

### P-C. Which commands and formats carry it

- **Every successful result, in both formats.** The `surface`, `impact` and
  `who` documents carry it through the envelope, so both `who` shapes and
  every flag combination do. Every successful screen of the three commands,
  the `not_third_party` answer's included, carries one line, indented,
  directly below its title line. The wording is normative and is N3's, in
  the block below; this is an example of it:

  ```text
  DepMag who — corp.example/auth
    produced by DepMag v0.1.0, revision 03931079cdeb3343fa703ca3734d6d223cf020a0

  Target
  ```

  The wording depends on the printed-command guard below, which is why it
  is normative rather than illustrative.
- **Why `DepMag`, not `depmag`.** *Repaired in revision 2.* Revision 1's
  wording, `produced by depmag …`, is read as a printed command.
  `printedCommand` (`cmd/depmag/printed_test.go:27`) matches a lower-case
  `depmag ` after whitespace, and its comment says a match whose first word
  "is not a declared subcommand fails the test instead of being skipped."
  (`cmd/depmag/printed_test.go:26`). The same comment says the product name
  does not match: "not match, and neither does the"
  (`cmd/depmag/printed_test.go:23`) title's `DepMag`. The proposed wording
  uses the title's spelling, so no exemption is needed and the guard keeps
  its full force.
  - *Measured by revision 1's code and fixture reviews, relayed:* with
    `  produced by depmag (devel)` below each title, three tests fail:
    `TestEveryPrintedCommandRunsAsPromised` (`cmd/depmag/printed_test.go:175`),
    `TestWhoMixedClassNamesThroughRun` (`cmd/depmag/printed_test.go:300`) and
    `TestWhoAnswersAnAmbiguousNonExternalNameDirectly`
    (`cmd/depmag/printed_test.go:410`); with `DepMag`, all pass.
  - *Measured, revision 2, prototype P3:* with `DepMag`, the full suite
    fails none of the tests that read printed commands (*Affected
    expectations, measured*), and a prototype check finds no command in the
    line for a released, a pseudo-version, a `(devel)` and a null version,
    while the guard still reads the lower-case form as one.
  - The other readers of printed commands see no screen title:
    `TestCaveatIsNotACommand` (`cmd/depmag/printed_test.go:398`) reads the
    caveat alone; `TestAPrintedCommandRunsWhereItWasTyped`
    (`cmd/depmag/printed_test.go:555`), and the two other callers of
    `printedCommands` (`cmd/depmag/impactredirect_test.go:212`) and
    `printedCommands` (`cmd/depmag/multipattern_test.go:444`), read runs
    that exit 2 or their standard error.
- **Placement.** Below the title and indented, the line is not a heading, so
  the heading-order checks, `nonExternalHeadings`
  (`internal/report/who_test.go:198`) and `whoNonExternalHeadings`
  (`cmd/depmag/main_test.go:751`), are unaffected, and it is not inside the
  *Build context* block, which holds §2.2's inputs.
- **Not carried:** the standard error of a run that exits 2, usage text, and
  `-h`. A run that exits 2 has no result and, with `--json`, writes no
  document (§8.4).
- **No new command or flag.** §6.1 is unchanged; `depmag --version` stays
  "is a flag, not a command" (`cmd/depmag/main.go:78`).

The narrower alternative, documents only, is listed as OC4. It leaves
screens without a producer, which decision 2's "Outputs must identify the
DepMag that produced them" does not obviously permit; the owner left "which
formats carry it" open, so it remains the owner's choice.

### P-D. `schema_version`: recommendation and alternatives

*Repaired in revision 2.* Revision 1 kept version 1 and said it would then
name two envelope shapes, without addressing §8.4's "It says what shape a
document has". That is a contradiction, not a choice, so this revision makes
the reading explicit.

**What the authority says.** §8.4: "`schema_version` is one integer for the
whole document, whatever the" command, and "It says what shape a document
has, and never that two results are" comparable
(`spec/depmag_spec.md:2219–2221`). ADR-0007's J2 analysed an always-emitted
member and found that "J2a and J2b would each put two `owners` shapes under version 1 unless the"
(`docs/decisions/ADR-0007-who-packages.md:599`) version changed. ADR-0008's
S10 kept version 1 for a conditional member, reasoning that "Under version 1 the owners payload already has shapes told apart by a"
(`docs/decisions/ADR-0008-who-all-paths.md:631`) discriminator, stated where
it applies. `producer` has no such discriminator in the document: version-1
documents with and without it are told apart only by whether it is present.

**Recommendation: version 1, with §8.4 saying what it means (N4).** Version
1 is the shape this section states, `producer` included. N4 adds that a
version-1 document without `producer` has the earlier version-1 shape and is
not malformed, and that a reader of version 1 does not require `producer`.
The rule reads only what the document shows, the presence of the member, so
applying it never depends on knowing when or by which build a document was
written. This makes the shape sentence true by saying what "version 1"
covers, instead of leaving it to be read two ways.

- *Why:* no release has been published, so every document without a
  producer is a repository artefact: the committed baselines and the corpus
  evidence kept outside the tree. All three readers already read both
  (*Readers*), ADR-0005 needs no amendment, and the baselines need one
  declared insertion and no version substitution.
- *Consequences for readers:* none. `internal/scopecheck`,
  `internal/corpusownership` and `internal/corpusreport` keep refusing any
  version but 1 and ignore `producer`. N4 makes their tolerance of an
  absent `producer` normative rather than incidental.
- *Consequences for tests:* the closed top-level key set of
  `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload` gains `producer`; the
  tests asserting version 1 stay as they are; the baselines' insertion is
  under *Preservation obligations*.
- *Cost:* the number alone does not tell a document with `producer` from
  one without; presence does. N4 says so.

**Alternative V2: version 2 for every document.**

- *Scope:* every document of every command carries 2; documents written
  before carry 1.
- *Documents:* the shape sentence holds without qualification for new
  documents.
- *Readers:* all three refuse 2 today, so each must accept 2, and, to keep
  reading the corpus evidence, 1 as well; ADR-0005's checker contract, whose
  `schema_version` "must be 1", needs an owner amendment; ADR-0007's C1 and
  ADR-0008's S10, which say version "stays 1", need annotation.
- *Tests:* every test asserting version 1 changes, and
  `internal/scopecheck`'s refusal case "another schema version", which uses
  2 as the refused value, needs another value.
- *Preservation:* every baseline comparison needs a second declared change,
  `1` to `2`, beside the producer insertion, and AC3's value comparison the
  same.

**Alternative V1-strict: version 1 includes `producer`, and a document
without it is malformed.** Not recommended. The committed baselines and the
corpus evidence would become malformed version-1 documents, and the readers'
acceptance of them would contradict §8.4 instead of following it.

The choice is the owner's (OC5). Recording this revision does not select it.

### P-E. Outside identity and comparability

The proposed §8.4 text states it at the field's definition: `producer` is not
part of a result's identity, a difference in it does not by itself make two
results incomparable, and equality in it does not make them comparable.
§2.2.2 is not amended. Its rule is over §2.2's graph-affecting inputs, of
which the producer is not one, and D55's assignment of the toolchain warning
to whoever holds two results is untouched. Because the producer is outside
identity, §8.4's join may combine documents from different producers, as
ADR-0006 already showed documents of one identity can come from builds that
answer differently.

### P-F. How tests hold the producer value fixed

Rendering a supplied value and acquiring the real one are tested apart.

- **Acquisition.** The program reads its own build information once, in
  `cmd/depmag`, and passes the value to the renderers as an explicit
  parameter. Renderers do not read build information. The mapping from build
  information is tested as a function on constructed inputs (*Coverage*,
  item 1), and its use by the program on two real built children whose
  build information the test reads independently: one built from a clone
  with VCS state recorded (item 5), and one built as a replaced dependency
  (item 7).
- **Rendering.** Renderer tests supply distinct producer values, one with
  every member null, and assert that each output follows its input
  (item 3). Nothing in them depends on how the test binary itself was built.
- **Byte-exact tests do not hard-code the value.** They read it independently,
  `debug.ReadBuildInfo` for `run()` and `debug/buildinfo.ReadFile` for a built
  child, by a mapping the test restates and not by the program's, and put it
  into the expectation, as the toolchain version already is. Whatever the
  build of the running test stamps, the expectation follows it, so unrelated
  commits do not change the expected files.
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

**N2. §8.4, after the paragraph at lines 2211–2221 and after N4.**

*Proposed*:

`producer` reports the build information the Go toolchain recorded in the
DepMag program that wrote the document: `version`, the DepMag module's
version as recorded, `(devel)` included; `revision`, the commit the build
recorded; and `modified`, whether the build recorded its tree as modified.
`version` and `revision` are strings and `modified` a boolean, each `null`
where the build recorded none. Where DepMag was built as a replaced module
of another module's build, `version` is `null`: the version that build
requires is not reported as DepMag's. This metadata is not proof that the
compiled source corresponds to the named revision or release. `producer` is
informational. It
is not part of a result's identity: different producer versions do not, by
themselves, make two results incomparable, and producer information does
not establish comparability. It is neither `effective_context.toolchain`,
the Go toolchain that ran the analysis, nor the version of an analysed
module.

**N3. §7.6, appended to its paragraph (lines 1823–1825).**

*Proposed*: "Every result also reports its producer (§8.4), in both
formats: the document's `producer`, and on every screen the line directly
below its title, `  produced by DepMag VERSION`, followed by
`, revision REVISION` where `revision` is not null and by `, modified`
where `modified` is true, with VERSION the `version` or, where it is null,
`(version not reported)`. The producer is not part of a result's scope or
identity."

**N4. §8.4, appended to the paragraph at lines 2211–2221.**

*Proposed*: "Version 1 is the shape this section states. A version-1
document without `producer` has the earlier shape of version 1 and is not
malformed, and a reader of version 1 does not require `producer`."

N4 belongs to OC5's recommended choice. Under alternative V2 it is replaced
by the version change; under V1-strict it is omitted.

**Placement and line count.** As written, N1 lengthens a wrapped sentence
at line 2189, N3 and N4 extend the paragraphs at lines 1823–1825 and
2211–2221, and N2 adds a paragraph, with its blank line. Each moves every
line below it unless joined onto existing lines, so the enforced records'
specification citations below line 1823 are rebased in the adoption change.
Under OC8's joined-lines option, N1, N3 and N4 are joined onto the lines
they extend, and N2's sentences are appended, after N4's, to the last line
of the paragraph at lines 2211–2221, so that no line moves.

**Not amended, and why.**

- §8.4's "Nothing else is emitted" (line 2356): it closes the lists, and N1
  puts `producer` in the envelope's list.
- §8.4's null rule (line 2226): `producer` is always present and its members
  are `null`, not omitted, under the rule as it stands.
- §2.2, §2.2.2 and principle 25: the producer is not a graph-affecting
  input, and nothing in them is changed.
- §6.1: no command or flag is added.
- §6.2 to §6.4's example screens: they illustrate each screen's shape, and
  N3 states the producer line once for every screen.
- §11: no row is proposed.

<!-- END ADR-0010 PROPOSED TEXT -->

Hash of the block, by the command above, on the committed file:
`beae09db3121571731afe6a030501728876768495b98379552d1cc5e6cb2bee0`. Revision 3's block hashed to
`3f2d9ff784b7fb09e3c98ce6061ac7cacd8878b48b38a9904a69cacf23df50be`, revision
2's to `bc6e1fb6c9e761ce845e1b9e54c33ea1293280b2e2bc2463f827b27173652e69`, and
revision 1's to
`35ddb3ba5db28ea2bd67064b69ceb06bc5204cacf74877790ed4000637f6571d`.

*Line count.* The block's *Placement and line count* gives the two forms.
Joining additions onto existing lines has precedent in the D55 clarification
(`84af988`); rebasing the enforced records' citations in the adoption change
has precedent in ADR-0009's adoption. `internal/docs`'s citation check fails
on drift either way.

## Preservation obligations

For each: what it protects, what the producer changes, the proposed
reconciliation, and whether an owner amendment to an Accepted ADR is
required. None is weakened, and no changed byte is called unchanged.
Historical captures keep their bytes and their provenance.

The one reconciliation used throughout is a **declared insertion** into the
historical expectation: the `producer` member directly after a document's
`"schema_version": 1,` line, or the producer line directly after a screen's
title, with the value read independently of the program. A capture that
already carries a producer, or that does not open as expected, fails the
insertion. Every other byte, or every other value, is the capture's.

### ADR-0007, read in full

| Passage | Protects | Effect of the producer | Reconciliation | Owner amendment? |
|---|---|---|---|---|
| "**C6. Defaults unchanged.** Without `--packages` and without" (`docs/decisions/ADR-0007-who-packages.md:481`), continuing "`--all-paths`, every screen and document is byte-identical to `3c0f22a`'s." (`docs/decisions/ADR-0007-who-packages.md:482`) | that the two flags change nothing in default `who` output | every default `who` screen and document gains the producer, so neither is byte-identical to `3c0f22a`'s | amend at adoption, in the form ADR-0008 used, "*Amended at ADR-0008's adoption*", keeping the accepted wording as historical. Proposed: "Without `--packages` and without `--all-paths`, every screen and document is byte-identical to `3c0f22a`'s, except for the producer identification ADR-0010 adds to every result: the document's `producer` member and the screen's producer line, where ADR-0010 places them." The exception bounds the guarantee to the invocations C6 already covers; it adds no claim about others. | yes |
| Condition D, "**D. Preservation (N4).** The implementation chooses and documents an" (`docs/decisions/ADR-0007-who-packages.md:107`) | detection of an unintended change to default output from independent baseline output | see *Condition D's byte-for-byte baseline* | the declared insertion | no |
| C1, "document as `who --json`, byte for byte. No field is added," (`docs/decisions/ADR-0007-who-packages.md:432`) | that `--packages` changes no document | none: both documents carry the same producer; "No field is added" concerns `--packages` | none | no |
| C3, "`not_third_party` answer is unchanged in terminal and JSON output, exit 0." (`docs/decisions/ADR-0007-who-packages.md:457`) | that `--packages` leaves that answer as it is | none: compared with the same build's answer without the flag | none | no |
| J2, "J2a and J2b would each put two `owners` shapes under version 1 unless the" (`docs/decisions/ADR-0007-who-packages.md:599`) version changed | analysis of a rejected alternative | the same question for `producer` | answered by P-D and N4 | no |
| The C6 summaries, "Without `--packages`, nothing changes (C6)." (`docs/decisions/ADR-0007-who-packages.md:747`), and "The existing `Test-only` paragraph is unchanged (C6)." (`docs/decisions/ADR-0007-who-packages.md:770`), and *Compatibility*'s "Without `--packages`, outputs do not change (C6)." | restate C6 | the same as C6, and ADR-0007 already says they "do not override C6" | follow C6's amendment; optionally annotated | no, beyond C6 |
| The authority assessment's "**`schema_version`.** Unchanged." (`docs/decisions/ADR-0007-who-packages.md:964`) | `--packages`' own effect | none: it concerns `--packages` | none | no |
| The acceptance plan's *Preservation*, "Default text unchanged: for every target in `printedTargets`, in every" (`docs/decisions/ADR-0007-who-packages.md:1151`) mode, and "J1: for the same targets and modes, `who --json --packages` is" (`docs/decisions/ADR-0007-who-packages.md:1153`) byte-identical to `who --json` and to `3c0f22a`'s | planning guidance, which ADR-0007 itself calls non-normative and superseded by condition D | the comparisons with `3c0f22a`'s output would differ by the producer | none: condition D governs; optionally annotated | no |
| The acceptance plan's non-external cases, "terminal output with `--packages` is byte-identical to the output without" (`docs/decisions/ADR-0007-who-packages.md:1145`) it | flag isolation | none: same-build comparisons | none | no |

### ADR-0008, read in full

| Passage | Protects | Effect of the producer | Reconciliation | Owner amendment? |
|---|---|---|---|---|
| "**S12. Defaults unchanged.** Without `--all-paths`, every screen and" (`docs/decisions/ADR-0008-who-all-paths.md:554`) document is unchanged | that `--all-paths` changes no default output | default output gains the producer | annotate with C6's exception | yes |
| "**S10. JSON.** `schema_version` stays 1 and default documents keep their" (`docs/decisions/ADR-0008-who-all-paths.md:537`) bytes | the same, for documents, and version 1 for `--all-paths` | default documents gain the member; "stays 1" holds under OC5's recommendation and fails under V2 | annotate "keep their bytes" with C6's exception; under V2 also "stays 1" | yes |
| AC3, "every other field equals the flag-off document," (`docs/decisions/ADR-0008-who-all-paths.md:1357`) `whobaseline/12.json.stdout`, with the toolchain substituted as the baseline README describes | that `--all-paths` under `--tests=only` keeps every other field's value, against a historical capture | the flag-on document carries `producer`; the capture does not. *Measured* (prototype P3): `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` fails | the declared insertion into the capture before it is decoded, with the test binary's own producer; not removal of `producer` from the program's document, which would leave the member unchecked | yes: annotate AC3's comparison as AC7's |
| AC7, `TestWhoDefaultOutputMatchesTheBaseline` "passes with its expected files untouched" (`docs/decisions/ADR-0008-who-all-paths.md:1508–1509`), compared "with the toolchain version substituted as" (`docs/decisions/ADR-0008-who-all-paths.md:1549`) the README describes | the pin of two sole-owner cases | the files stay untouched; the comparison gains the insertion | annotate "and the producer inserted as ADR-0010 describes" | yes |
| AC4, "**Exact values.** On every AC case with owners, the flag-on document with" (`docs/decisions/ADR-0008-who-all-paths.md:1370`) the two fields removed equals the flag-off document, and the screen comparison | flag isolation | none: both documents come from the same build and carry the same producer | none | no |
| *JSON shape*, "**Exact values** (S10). For otherwise identical invocations, removing" (`docs/decisions/ADR-0008-who-all-paths.md:590`) the two fields | the same | none | none | no |
| *JSON shape*'s compatibility, "Default documents keep their bytes (S12), so no reader of a default" (`docs/decisions/ADR-0008-who-all-paths.md:618`) document sees a change | reader compatibility of `--all-paths` | literally false once default documents carry `producer` | annotate as historical, with ADR-0010's own reader analysis (*Readers*) | annotation, owner's choice |
| *JSON shape*'s "Under version 1 the owners payload already has shapes told apart by a" (`docs/decisions/ADR-0008-who-all-paths.md:631`) discriminator | the version-1 reading for a conditional member | none directly; P-D relies on it as precedent and states why `producer` differs | none | no |
| *Alternatives*, "**`paths` on every document.** Not selected: default documents would" (`docs/decisions/ADR-0008-who-all-paths.md:1712`) change | ADR-0008's reason for not adding an always-present member | the producer is such a member; the reason belonged to `--all-paths`, whose decision kept defaults, and does not bind another decision | none | no |
| *Consequences*, "The default screen and document do not change." (`docs/decisions/ADR-0008-who-all-paths.md:1726`), and "Default output is unchanged (S12)." (`docs/decisions/ADR-0008-who-all-paths.md:1740`) | restate S12 | false after the producer | follow S12's annotation | annotation, owner's choice |

### Condition D's byte-for-byte baseline

*Inspected.* The governing source is ADR-0007's *Owner acceptance*,
*Implementation acceptance conditions*, condition D, which asks for an
"executable comparison that detects an unintended change to default"
(`docs/decisions/ADR-0007-who-packages.md:107–111`) output, from
independently obtained baseline output or another concrete mechanism. It
adds that expected output generated only by the new implementation is not
baseline evidence, and that "The JSON with-and-without-flag and non-external
cases stay explicit." Condition D does not itself require bytes or JSON. The
byte-for-byte comparison, JSON included, is the mechanism the implementation
chose under it, "`internal/collect/testdata` and compares exit status, stdout and stderr byte"
(`cmd/depmag/testdata/whobaseline/README.md:#`) for byte, implemented as
`TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag/whobaseline_test.go:33`).

- *Protects:* detection of any unintended change to default `who` output,
  from bytes no build under test produced.
- *What the producer changes:* 17 of the 18 cases exit 0, and each gains the
  producer in its document and in its screen. Case 08 exits 2 in both
  formats, writes only standard error, and does not change.
- *Reconciliation, no authority change:* keep the mechanism and the files,
  and apply the declared insertion after the existing `{{GOVERSION}}`
  substitution, with the value read from the test binary's own build
  information by the test. Condition D is still met: the comparison still
  detects an unintended change, the baseline is still independent, and the
  inserted bytes are fixed by this record's text and an independent read,
  not by the implementation under test. Its with-and-without-flag and
  non-external cases are same-build comparisons and stay as they are.
- *Prototype P2, revision 1, scratch only, JSON only:* with all 36 expected
  files untouched, the insertion passed.
- *Prototype P3, revision 2, scratch only, both formats:* the same
  insertion, for documents and screens, passes with the files untouched
  (*Affected expectations, measured*).

### The who-baseline captures and their provenance

*Inspected.* The expected bytes come from a binary built from `46452cc`,
"They were printed by a" (`cmd/depmag/testdata/whobaseline/README.md:#`);
nothing else is substituted, "Nothing else is substituted, and the"
(`cmd/depmag/testdata/whobaseline/README.md:#`); and an expected file is not
edited to agree with a newer build, "Do not edit an expected file to agree with a newer"
(`cmd/depmag/testdata/whobaseline/README.md:#`).

- *Reconciliation:* the 36 files and `cases.json` are not edited or
  regenerated, and the README's capture and measurement sections are kept as
  written. "Nothing else is substituted" stops being true of the test, so the
  implementation appends a dated section to the README describing the
  insertion and the reason, instead of rewriting the old text. This is a
  change to test documentation, not to authority.

### ADR-0009 and the heuristiccues recordings

*Inspected.* ADR-0009's *Implementation notes* say the producer "field would change the recorded documents A2, B2 and C2"
(`docs/decisions/ADR-0009-no-heuristic-suggestion.md:#`), and continue "of `heuristiccues`, and the `who` baseline's, so those files would be updated"
(`docs/decisions/ADR-0009-no-heuristic-suggestion.md:#`) deliberately in
this workstream. ADR-0009's own adoption note says "The rest of this record was written while it was `Proposed`, and reads"
(`docs/decisions/ADR-0009-no-heuristic-suggestion.md:#`) accordingly: the
adopted text is its amendments A to D, so the sentence is a forecast, not a
requirement. The recordings come from `7b933f7`, "The bytes were printed by a binary built from"
(`cmd/depmag/testdata/heuristiccues/README.md:#`), and the README permits a
deliberate change, "or a deliberate one, which changes the file in the commit that makes it and"
(`cmd/depmag/testdata/heuristiccues/README.md:#`) says why.

- *Protects:* the whole output of a real built program, child-process
  streams included, on the fixture whose cues ADR-0009 concerns.
- *What the producer changes:* all ten recordings: the documents A2, B2 and
  C2 gain the member and the seven screens the line. *Measured* (prototype
  P3): all ten subtests of `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`
  fail, and so does `TestDirectChildOutputReachesItsAssertion`
  (`cmd/depmag/heuristiccues_test.go:196`), which runs the test binary itself
  as the child against A1's recording.
- *Reconciliation, recommended (H1):* the declared insertion, with the
  value read by `buildinfo.ReadFile` from the child that ran: the built
  program for the first test and the test binary for the second. The ten
  files stay as captured, and the README's provenance stays true. This
  departs from ADR-0009's forecast for both the heuristiccues files and the
  who baseline's; the owner may annotate ADR-0009 at adoption to say so
  (OC6). No amendment is required, since the forecast is not normative.
- *Alternative (H2):* update the ten files deliberately, as the README
  permits, with a new capture record. The files would then be captured from
  the implementation under test, mixing two provenances in one directory.
  Two consequences follow, stated under *Dependence on unmade choices*
  (OC6): the new captures must carry the producer the first test's child
  writes, `{(devel), null, null}` and `  produced by DepMag (devel)` under
  OC3's recommended option (under its alternative, `{null, null, null}` and
  `  produced by DepMag (version not reported)`), since
  that child is built with `-buildvcs=false` (F3), whereas the README's
  documented capture build from a checkout, "go build -trimpath -o depmag ./cmd/depmag"
  (`cmd/depmag/testdata/heuristiccues/README.md:#`),
  records the checkout's VCS state (F2t); and the second test, whose child
  is the test binary, must still put that binary's producer in place of
  the captured one.
- *The build flag.* The test builds with `-buildvcs=false`, so its child is
  `(devel)`, `null`, `null` on every commit (F3). The flag controls only that
  built child, whose value the first test inserts; the second test runs the
  test binary, whose value it reads in the same way. The flag stays. Without
  it the default `-buildvcs=auto` applies: where no `git` is on `PATH` the
  build still succeeds and records no VCS state (G4; go1.27.1
  `cmd/go/internal/load/pkg.go`, "\"-buildvcs=auto\" means that we should
  silently drop the VCS metadata.", line 2580, *inspected*), so the flag is not what
  spares the test a `git` prerequisite in that case. What the flag does
  prevent is narrower, for example: an inherited `GOFLAGS=-buildvcs=true`
  making the child's build fail where `git` is absent (*deduced*: Q3
  measures the failure with `-buildvcs=true` on the command line, and Q1
  that the command line and `GOFLAGS` set the same setting); and the
  child's build failing where `git` is present but finding or reading the
  repository fails (the same file, `setVCSError(err)` after each of three
  `vcs.FromDir` calls, lines 2566, 2593 and 2605, and after
  `vcsCmd.Status`, line 2620, *inspected*). The
  value the test checks is the one read from the child, whatever it is, so
  the flag does not weaken the check; a child that records VCS state is
  item 5's case. The comment's first half, "No VCS stamp: the program
  prints none" (`cmd/depmag/heuristiccues_test.go:269`), becomes false and
  changes with the implementation.

### Affected expectations, measured

*Measured, revision 2, prototype P3* (scratch only, not repository code; see
*Coverage*): the proposal with N1's member and P-C's line, in a scratch
clone of `0393107`, run with
`GOTOOLCHAIN=local GOFLAGS=-count=1 DEPMAG_COLLECT_ROOT="$HOME/depmag-collection" go test ./...`
and an owned module cache, status read from an unpiped run.

*Before reconciliation*, exit 1, exactly these failing:

- `TestWhoDefaultOutputMatchesTheBaseline`: 34 of its 36 subtests, every
  invocation that exits 0;
- `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`: all ten subtests;
- `TestDirectChildOutputReachesItsAssertion`: both subtests;
- `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline` (AC3);
- `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload`
  (`internal/report/document_test.go:241`): the closed top-level key set;
- `TestSpecificationCitationsAreTrue`: in P3's edit, twelve code citations in the
  enforced records drift, because the line the prototype writes moves lines
  below it in `internal/report/who.go`, `surface.go`, `impact.go` and
  `cmd/depmag/main.go`. They are `docs/decisions/PENDING-DECISIONS.md`'s
  citations at its lines 1813 and 1826, and `docs/implementation/DEFECTS.md`'s
  at its lines 1396, 1397, 1457, 1464, 1924, 6862, 8447, 8932, 9045 and 9153.
  That is the prototype's set. The implementation's set is whatever
  `TestSpecificationCitationsAreTrue` reports for its own edit, which,
  passing the producer as a parameter, changes the files differently; it
  keeps those lines where they are or rebases those citations in the same
  commit.

No test that reads printed commands fails, and no other package fails.

*After the declared insertion* in the first four tests and `producer` added
to the key set, and with the prototype's coverage tests added, at the
scratch commit `71f7e8ee67825d17a5be8b6ed30de2062e0a21f0`: exit 1, with
`TestSpecificationCitationsAreTrue` the only failing test, for the same
twelve citations, which the prototype does not rebase. Every other package
passes. *Measured, revision 3:* the same full run on
prototype P4, at its scratch commit
`5c4141f87a2b9a304407f07a0c8bd99540f7eb89`, gives the same result: exit 1,
with `TestSpecificationCitationsAreTrue` the only failing test, for the same
twelve citations.

### Stale comments and records at implementation

Each becomes false or stale with the proposal and changes in the
implementation, not here:

- the heuristiccues build's comment "No VCS stamp: the program prints none, and the build then needs no git."
  (`cmd/depmag/heuristiccues_test.go:269`), above;
- the heuristiccues test's comment "so the version is compared in place. Nothing the program prints is"
  (`cmd/depmag/heuristiccues_test.go:93`) rewritten, and its README's
  "still compared in place. Nothing else is substituted, and the program's"
  (`cmd/depmag/testdata/heuristiccues/README.md:#`) output is never altered;
- the who baseline test's comment "under: the version is compared in place, and nothing in this build's output"
  (`cmd/depmag/whobaseline_test.go:25`) is rewritten, and its README's
  "Nothing else is substituted";
- the AC3 test's comment and its comparison, which decodes the capture as
  "baseline := decodeValue"
  (`cmd/depmag/allpaths_test.go:494`) and compares it with
  `withoutAllPaths` (`cmd/depmag/allpaths_test.go:513`);
- the §11 registry's reading for the test-only route row, which says the
  document "less its two added fields equals the committed flag-off capture whobaseline/12.json.stdout"
  (`internal/docs/matrix_test.go:201`): prose in the registry, changed with
  the test it describes;
- the code citations that drift with the implementation's edit, above.

### Other expectations, inspected and unaffected

The heading-order lists, under P-C's placement; `README.md`'s marked
quotations, whose excerpts do not include the title or scope lines;
`cmd/depmag/json_test.go`, which checks presence and absence of other keys;
the toolchain check's `analysed with`
(`internal/report/contextidentity_test.go:266`); the three readers;
`internal/corpusreport`'s `TestDocumentFieldNamesAreTheSpecifications`,
which lists only fields the report reads. P3's full run agrees.

*Not in the repository:* corpus collection evidence kept outside the tree
holds version-1 documents with no producer. Nothing proposed here rewrites
it, and under N4 it stays a valid version-1 document. It was not inspected
for this record.

## Coverage

### Existing, reused

- the who baseline (`cmd/depmag/testdata/whobaseline`, 36 invocations of
  `run()`, case 08 pinning exit-2 standard error in both formats) and
  heuristiccues (10 invocations of a built child);
- `internal/report`'s render matrix, `documents()`, `impactDocuments()` and
  `whoDocuments()`, with the "every result" pattern the toolchain check uses;
- `internal/reach`'s and `cmd/depmag`'s `--packages` and `--all-paths` tests,
  which render each option;
- `internal/scopecheck`'s tests, whose fixtures and refusal cases are
  reused, among them the toolchain-warning and configuration-digest cases;
- `cmd/depmag/json_test.go`'s success and exit-2 cases.

No new fixture tree is needed, and no registration in `printedTargets`,
`impactTargets` or `fixtureTargets` is proposed.

### Proposed, planned and not implemented

Each item states its inputs and expected results, and the rule they hold.

*Dependence on unmade choices.*
Every expected result below is stated for the recommended options: OC1's
name `producer`, OC2's three-member object, OC3's verbatim values, OC4's
line on every successful result in N3's wording and no producer on exit 2,
OC5's version 1 with N4, OC6's declared insertion (H1), OC9's text as
proposed, OC10's `null` with nothing more, and OC11's failing test. Another
choice changes them as follows; OC7 and OC8 change no expected result.

- *OC1:* another name changes the member's name wherever an item's input or
  expected result is a document: item 2's input documents and items 3, 4,
  5, 6 and 7. Item 1's expected values are the bare object and do not
  change.
- *OC2 and OC10:* another representation, or OC10's fourth member, changes
  the expected encoding in every row of item 1 and every block of items 3,
  4, 6 and 7, item 5's comparison of the document's member with the
  mapping, and the producers item 2's documents carry and item 3 supplies.
  Under OC10's member every row of item 1 expects it, RD1's and RS's with
  the value that tells a replaced build and every other row's with the value that
  does not.
- *OC3:* `(devel)` as `null` changes item 1's F3, EO and EOM rows and item
  3's rows, as those items state; item 3 then supplies eight producers, not
  nine, and item 4's guard tests eight screen lines. Item 2's
  `{(devel), null, null}` documents (S2, S2ad) then carry
  `{null, null, null}`, and their expected results are unchanged. Item 4's
  matrix producers, F7's and the all-null one, carry no `(devel)` and do
  not change. Under H2 (OC6) the re-captured heuristiccues files then carry
  the all-null producer, as stated at H2. Item 6's restated mapping then
  gives `version` `null` for its two `(devel)` inputs, as the program's
  mapping does.
- *OC4:* the documents-only option removes the screen line, so every
  expected screen line in items 3, 5, 6 and 7 goes, item 4 expects no
  producer line on any screen, and item 4's printed-command guard has no
  line to test; item 6's insertion then has no screen form, so its two
  screen refusals and its well-formed screen go with it. Item 3's five
  screen renderings then name no producer and no longer differ from one
  producer to another, so its requirement that outputs differ holds for
  its five documents only; and under H2 (OC6) the re-captured
  heuristiccues screens carry no producer line. Whether exit-2
  diagnostics stay without the producer is OC4's too, and the ten
  analysis runs of item 4's exit-2 clause follow it. Usage text and `-h`
  are listed in P-C's *Not carried* apart from exit-2 diagnostics; whether
  carrying the producer in exit-2 diagnostics would reach them as well is
  part of that choice, and item 4's two runs of them follow whatever it
  decides. The `--version` refusal's standard error is a diagnostic,
  "is a flag, not a command; flags follow the command"
  (`cmd/depmag/main.go:78`), followed by the top-level usage text,
  `usage(stderr)` (`cmd/depmag/main.go:82`); each part follows its
  corresponding choice. Were
  exit-2 diagnostics to carry the producer, case 08's
  expected standard error would no longer equal its historical captures
  (`08.text.stderr`, `08.json.stderr`), which stay as captured,
  and item 6's declared insertion, which places the producer only after a
  document's `schema_version` or a screen's title, has no form for it.
- *OC5:* V2 changes the `"schema_version": 1` bytes items 3, 4 and 7 expect;
  in item 6 every baseline comparison then needs the second declared change
  P-D names, `1` to `2`, beside the producer insertion; and item 2 changes as
  it states. V1-strict changes item 2 as it states.
- *OC6:* under H2 the heuristiccues files are re-captured with a producer.
  `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` then compares its
  child's output with the new captures and no longer uses the declared
  insertion, which would refuse a capture that already carries a producer;
  its child is built with `-buildvcs=false`, so its producer is the same on
  every build (F3). `TestDirectChildOutputReachesItsAssertion` runs the test
  binary itself, whose producer differs with `-buildvcs` (*The test
  binary's own build*, below), so a re-captured A1 cannot fix its
  expectation: under H2 that test must still read the test binary's
  producer and put it into the expectation, as P-F requires, in place of
  the one A1 was captured with. That is part of what H2 decides. Item 6's
  insertion then covers the who baseline and AC3. Annotating ADR-0009
  changes no expected result.
- *OC9:* a revised N1 to N4 changes what each item takes from it: N1's
  member and position the opening bytes of items 3, 4 and 7 and item 6's
  insertion point; N2's mapping item 1's rows, item 5's expected document
  and line, item 6's restated mapping and item 7; N3's wording every
  expected screen line; N4 item 2.
- *OC11:* item 5's behaviour without `git`, as it states. Its untracked-file
  precondition is not OC11's any more: the owner has decided that the test
  fails there.

1. **The mapping** (acquisition, as a function). A table test of the mapping
   from build information, one row per case. Each row's expected result is
   the producer as the document encodes it, members in P-A's order, so a
   `null` is told from an empty string. Every row with build information
   has `GoVersion` `go1.27.1`, which no row's `Main.Version` equals; the
   None row has no build information at all. Where a row names no `Path`
   or `Main.Path`, `Main.Path` is `github.com/lucaf/depmag`.

   Every row whose settings name `vcs.revision` carries, in the order the
   toolchain records them, `vcs` `git`, `vcs.revision`, `vcs.time` and
   `vcs.modified`, as every measured build with VCS state does; so a
   mapping that reads another setting as the revision is told apart.

   | Row | `Main.Version` | Settings and replacement | Expected |
   |---|---|---|---|
   | F2 | `v0.1.0` | `vcs.revision` `03931079cdeb3343fa703ca3734d6d223cf020a0`, `vcs.time` `2026-11-12T13:50:04Z`, `vcs.modified` `false` | `{"version":"v0.1.0","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}` |
   | F1 | `v0.0.0-20261112135004-03931079cdeb` | as F2 | `{"version":"v0.0.0-20261112135004-03931079cdeb","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}` |
   | F7 | `v0.1.0+dirty` | `vcs.revision` and `vcs.time` as F2, `vcs.modified` `true` | `{"version":"v0.1.0+dirty","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":true}` |
   | IN | `v0.1.0`, `Main.Sum` `h1:vorHS1HwAkMfvv36aiXX6dHOin3+yl6ad0R9xlynyWw=` | none | `{"version":"v0.1.0","revision":null,"modified":null}` |
   | Pseudo-version, no settings (a supplied input; no measured route produced it) | `v0.0.0-20261112135004-03931079cdeb` | none | `{"version":"v0.0.0-20261112135004-03931079cdeb","revision":null,"modified":null}`: `revision` is `null`, not taken from the version's commit suffix |
   | F3 | `(devel)` | none | `{"version":"(devel)","revision":null,"modified":null}` |
   | EO | `(devel)` | `vcs.revision` `ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894`, `vcs.time` `2026-11-12T22:40:26Z`, `vcs.modified` `false` | `{"version":"(devel)","revision":"ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894","modified":false}` |
   | EOM | `(devel)` | `vcs.revision` `69e5dca867362ed9785dc451aa8815b2bfa3dcb3`, `vcs.time` `2026-11-13T00:29:29Z`, `vcs.modified` `true` | `{"version":"(devel)","revision":"69e5dca867362ed9785dc451aa8815b2bfa3dcb3","modified":true}`; `modified` comes from `vcs.modified`, and the version has no `+dirty` suffix |
   | Empty stamp | `""` | as F2 | `{"version":null,"revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}` |
   | GP | `""`, `Main.Path` `""`, `Path` `github.com/lucaf/depmag/cmd/depmag` | none | `{"version":null,"revision":null,"modified":null}` |
   | None | no build information | — | `{"version":null,"revision":null,"modified":null}` |
   | RD1 | `v0.1.0` | `Main.Replace` `{Path: "../dsrc", Version: "(devel)"}`, no settings | `{"version":null,"revision":null,"modified":null}` |
   | RS | `v0.1.0` | `Main.Replace` `{Path: "github.com/lucaf/depmag", Version: "v0.1.1", Sum: "h1:9Jgarbi71Yk85elRnA+rWQApFqbni7WnuhgyAJzvaV8="}`, no settings, as revision 7's RS build recorded | `{"version":null,"revision":null,"modified":null}`: a replacement by a module version, not only by a directory, reports no version, and neither the replacement's version nor the required one is reported |

   Under OC3's alternative the F3, EO and EOM rows expect `version` `null`
   with their other members unchanged; for OC2 and OC10, see *Dependence on
   unmade choices* above. Rule: the producer is the build information,
   mapped as P-A states.
2. **Producer outside comparability, in the checker** (`internal/scopecheck`).
   The expected results are those of OC5's recommended option, under which
   N4 makes a version-1 document without `producer` valid. Under V2, S2a and
   S2ad pair a version-1 document with a version-2 one, and their results
   are V2's to set; the other cases pair documents of one version and keep
   these expectations. Under V1-strict, S1, S2a and S2ad include a document
   without `producer`, which is malformed and refused; the other cases keep
   these expectations.

   *The outputs, every case* (revision 8, from the frozen runs of S1–S4,
   S2n, S3n, S5, S2a and S2ad on the checker built from `0393107`). In each
   exit-0 case standard output is the checker's seven-line report, `target`,
   `aggregate`, `ownership_complete`, `toolchain`, `retaining_via_local`,
   `pairs` and `verdict\tunchanged` (`\t` a tab), byte-identical to S1's, which has no
   producer on either side; S5's differs from it only in its `toolchain`
   line, `toolchain\ttarget=go1.27.1\taggregate=go1.26.3`. Standard error is
   empty in every exit-0 case except S5's, which is the one line
   `scopecheck: warning: the documents' toolchains differ, "go1.27.1" and "go1.26.3"; §2.2.2 reports this as a warning, not an incompatibility`.
   S3n's standard output is empty and its standard error is byte-identical
   to S4's, the refusal quoted under *Readers of the documents*, which names
   the differing context keys and no other reason. No line of either stream,
   in any case, names the producer or any of its members.
   - *S2n:* identical except `producer`, filled on both sides and differing in
     every member, `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` against
     `{v0.1.1-0.20261112151218-86b5ffc3cfec, 86b5ffc3cfec8f0f5cd8b07de2f8aa2fbb3d1b0f, true}`. Expected exit 0, `unchanged`, no line
     naming the producer. Rule: different producer information does not by
     itself make results incomparable.
   - *S2a, both orders:* identical except that one document has
     `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` and the other has no `producer` member; and
     *S2ad, both orders:* the same with `{(devel), null, null}` against no
     member. Expected exit 0, `unchanged`. Rule: under N4 a version-1 document
     without `producer` is compared like any other, so the absence of the
     member on one side is not a difference.
   - *S2:* `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` against `{(devel), null, null}`, and
     *S1*, neither side with the member. Expected exit 0. Kept apart from
     S2n and S2a because they test null members and a pair without the
     member, not a comparison of two values or of presence.
   - *S3n:* equal filled producers, differing GOOS and GOARCH. Expected exit 2.
     Rule: producer information does not establish comparability.
   - *S5:* equal producers, differing `effective_context.toolchain`.
     Expected exit 0 with the toolchain warning. Rule: an equal producer does
     not silence §2.2.2's warning.
   - *Digest:* `TestConfigurationIdentityIsCompared`'s case "different
     digests": `internal/scopecheck/testdata/scoping`, the target `./cmd/u`
     with the configuration `{"ownership":{}}` and the aggregate `./...`
     with `{"ownership": {}}`, both documents carrying
     `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}`. Expected
     exit 2, no standard output, and standard error containing
     "configuration digests differ" (`internal/scopecheck/scopecheck_test.go:737`).
     Rule: an equal producer does not override a configuration difference.

   The checker tests' document helpers supply
   `{v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}` on both sides
   of every existing case, so the existing toolchain-warning and digest
   cases become equal-producer cases with no new test.
3. **The renderer follows the value it is given** (rendering). One
   `collect.Result` is rendered with each of nine supplied producers.
   Nothing in the test depends on the test binary's own build. The result is
   `edgeremoval`'s target `./cmd/app`, collected as the render matrix
   collects it, and it is rendered ten ways: the surface screen and
   document; `impact` of `corp.example/a`, screen and document; `who` of the
   module `corp.example/c`, screen and document; `who --packages
   --all-paths` of `corp.example/c` as a screen; `who --all-paths` of
   `corp.example/c` as a document; and the `not_third_party` answer, which
   has its own title, `who` of the target's own module `example.com/er`,
   screen and document. Every document opens with the bytes
   `{\n  "schema_version": 1,\n` followed directly by the producer block
   below, compared as written, not after decoding, and names `producer`
   once. Every screen's second line, the line directly below its title, is
   the line below, and the screen names the producer once.

   | Producer | Document block (each member on its own line, two-space indent within the object) | Screen line |
   |---|---|---|
   | F2 | `"version": "v0.1.0"`, `"revision": "03931079cdeb3343fa703ca3734d6d223cf020a0"`, `"modified": false` | `  produced by DepMag v0.1.0, revision 03931079cdeb3343fa703ca3734d6d223cf020a0` |
   | EOM | `"version": "(devel)"`, `"revision": "69e5dca867362ed9785dc451aa8815b2bfa3dcb3"`, `"modified": true` | `  produced by DepMag (devel), revision 69e5dca867362ed9785dc451aa8815b2bfa3dcb3, modified` |
   | All null | `"version": null`, `"revision": null`, `"modified": null` | `  produced by DepMag (version not reported)` |
   | F3 | `"version": "(devel)"`, `"revision": null`, `"modified": null` | `  produced by DepMag (devel)` |
   | F1 | `"version": "v0.0.0-20261112135004-03931079cdeb"`, `"revision": "03931079cdeb3343fa703ca3734d6d223cf020a0"`, `"modified": false` | `  produced by DepMag v0.0.0-20261112135004-03931079cdeb, revision 03931079cdeb3343fa703ca3734d6d223cf020a0` |
   | F7 | `"version": "v0.1.0+dirty"`, `"revision": "03931079cdeb3343fa703ca3734d6d223cf020a0"`, `"modified": true` | `  produced by DepMag v0.1.0+dirty, revision 03931079cdeb3343fa703ca3734d6d223cf020a0, modified` |
   | EO | `"version": "(devel)"`, `"revision": "ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894"`, `"modified": false` | `  produced by DepMag (devel), revision ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894` |
   | IN | `"version": "v0.1.0"`, `"revision": null`, `"modified": null` | `  produced by DepMag v0.1.0` |
   | Empty stamp | `"version": null`, `"revision": "03931079cdeb3343fa703ca3734d6d223cf020a0"`, `"modified": false` | `  produced by DepMag (version not reported), revision 03931079cdeb3343fa703ca3734d6d223cf020a0` |

   The F2 block, as written, is

   ```text
     "producer": {
       "version": "v0.1.0",
       "revision": "03931079cdeb3343fa703ca3734d6d223cf020a0",
       "modified": false
     },
   ```

   and every other block has the same shape with its own values; `null` is
   written as `null` and never omitted. For each output, the nine
   producers' outputs differ from each other, and with the block or the line
   removed they are byte-identical. Under OC3's alternative no producer has
   the version `(devel)`: the EO and EOM rows then supply `version` `null`
   with their other members, their expected block and line follow N3, and
   F3's row, then the all-null row, is dropped. For OC1, OC2, OC4, OC5, OC9
   and OC10, see *Dependence on unmade choices* above. Rule: the producer is the program's,
   passed in, and changes nothing else.
4. **The field and the line are where the proposal puts them.**
   - *The render matrix.* Every document `internal/report`'s `documents()`,
     `impactDocuments()` and `whoDocuments()` encode opens with the bytes
     `{\n  "schema_version": 1,\n` followed directly by the producer block,
     its three members in P-A's order, `version`, `revision`, `modified`,
     written as item 3 writes them, and names `producer` once. Every screen
     of `screens()` has, as its second line, directly below its title line,
     item 3's line for the same producer, and names the producer once. The
     matrix is rendered twice, afresh each time: once with F7's producer,
     `{v0.1.0+dirty, 03931079cdeb3343fa703ca3734d6d223cf020a0, true}`, every
     member filled, unlike the test binary's own value and unaffected by
     OC3, expecting F7's block and line from item 3; and once with every
     member null, expecting
     the all-null block and `  produced by DepMag (version not reported)`.
   - *Exit 2.* The five exit-2 invocations of
     `TestJSONWritesOneDocumentOnlyOnSuccess`, run in `partialmodule` in both
     formats (`surface ./cmd/nosuch`; `impact ./cmd/app corp.example/y`;
     `impact ./cmd/app corp.example/nosuch`;
     `who ./cmd/app corp.example/nosuch`;
     `who --module ./cmd/app corp.example/y/p1`, each with and without
     `--json`), ten runs, exit 2 with nothing on standard output and a
     standard error that is not empty and names no producer, neither
     `produced by DepMag` nor `"producer"`.
     So do three runs that never reach a command's analysis: `depmag` with
     no arguments (top-level usage text), `depmag surface -h` (a command's
     usage text) and `depmag --version` (refused as "is a flag, not a
     command", P-C), each expected to exit 2 with nothing on standard
     output and a standard error that names no producer and whose first
     line is, respectively, `usage: depmag <command> [flags] ARGS`,
     `usage: depmag surface [flags] TARGET` and
     `depmag: "--version" is a flag, not a command; flags follow the command`.
     P11 showed those first lines (revision 11, `usage-check.log`), P13 again
     with its clone's status logged (revision 12, `routes12.log`), and P14's
     test asserts them (revision 13).
     The who baseline's case 08, which exits 2 in both formats and writes
     only standard error, compared byte for byte with `08.text.stderr` and
     `08.json.stderr`, does not change (*The who-baseline captures and
     their provenance*).
   - *The printed-command guard.* None of item 3's nine screen lines is
     read as a printed command, while `  produced by depmag (devel)`, the
     lower-case form, still is.
5. **A real built program reports its own build information** (acquisition,
   end to end). The test clones the checkout into a directory it owns, adds
   one untracked file, and builds `./cmd/depmag` there with
   `go build -buildvcs=true`. A clone holds the checkout's committed HEAD, so
   the child is built from that commit, not from uncommitted changes in the
   working tree. The acceptance gate runs `make check` in a worktree it
   creates, "worktree add --detach"
   (`ai-governance/scripts/accept.sh:251`), at the approved tip, so there
   the checkout is that commit. The flag on the command line overrides an
   inherited `GOFLAGS=-buildvcs=false` (Q1, *measured, revision 7*, below),
   so an inherited setting cannot turn the child into a `(devel)` build.
   The untracked file is `untracked-by-test.txt`. The child is run in the
   clone's `internal/collect/testdata/edgeremoval`, in the context
   `--goos=linux --goarch=amd64 --cgo=0` with the target `./cmd/app`, six
   times: `surface`, `impact` of `corp.example/a` and `who --module` of
   `corp.example/c` (the subject names both a package and a module, so the
   kind is given, as item 3's rendering gives it), each once with `--json`
   and once without, flags before the target.

   *The child's environment.* Every git command the test runs, the child's
   build and the child's runs get the inherited environment plus three
   groups of settings, appended last so that they win ("If Env contains duplicate
   environment keys, only the last value in the slice for each duplicate
   key is used", go1.27.1 `os/exec/exec.go`, lines 166–167, *inspected*):
   - the suite's offline contract, "var Offline = []string{"
     (`internal/gotool/gotool.go:57`), whose four entries are `GOPROXY=off`,
     `GONOPROXY=none`, `GOSUMDB=off` and `GOTOOLCHAIN=local` (lines 58–61),
     as `buildDepmag` already appends it to its child build,
     "cmd.Env = append(append(slices.Clone(env), gotool.Offline...),"
     (`cmd/depmag/heuristiccues_test.go:272`);
   - `GOWORK=off`: under an inherited workspace that uses the checkout,
     item 5's build fails and item 7's builds a workspace module with no
     replacement (*measured, revision 12*, below);
   - `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_CONFIG_NOSYSTEM=1`, which keep
     git from reading the user's global and the system configuration files.
     The Go command reads the tree's status with `"status --porcelain"`
     (`cmd/go/internal/vcs/vcs.go`, line 231, go1.27.1, *inspected*).

   *The precondition.* Before building, the test runs `git status
   --porcelain` in the clone, under that environment. The untracked file
   must be listed, as `?? untracked-by-test.txt`, before the test proceeds;
   otherwise the test fails at that precondition, neither skipping nor
   reporting success, and its failure reports that the file is not
   visible as untracked, without identifying why (the owner's decision,
   which settles this part of OC11). The test then asserts:
   - the child recorded `vcs.revision` equal to the clone's
     `git rev-parse HEAD`, and `vcs.modified` `true`, matching the clone's
     untracked file;
   - each of the three documents' `producer` equals the mapping of
     `buildinfo.ReadFile` on the child, read by the test: `version` the
     child's stamp, which the test requires to end `+dirty` (Q1, M5),
     `revision` that HEAD and
     `modified` `true`;
   - each of the three screens' second line is
     `  produced by DepMag VERSION, revision REVISION, modified`, with that
     version and revision, N3's wording for that value.

   *Prerequisites,* stated rather than worked around: `git` on `PATH`, a
   checkout that is a git repository, which the clone needs, and a `git`
   that honours `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM`, as this
   host's git 2.50.1 does (*measured, revisions 12 and 13*, below). Other git
   versions are unmeasured; installing one needs the network. A checkout
   owned by another user is unmeasured: measuring it needs the ability or
   authorization to act as another user, which this session does not
   have. Without `git` a `-buildvcs=true` build fails (Q3, below). Whether the test then fails,
   naming the missing prerequisite, or is skipped with that reason, as
   `TestBuiltRunnerEndToEnd` is skipped without `git`, is OC11. No skip is
   used for an inherited `-buildvcs` setting. Rule: the producer information
   reaches the built program, on its document and its screen.

   *Measured, revision 12* (`hostile.log`), go1.27.1, offline: item 5's and
   item 7's prototype tests run with a hostile outer environment, each run
   with its own fresh module cache, on P13 (the child environment above)
   and on P12 (inherited environment only). With
   `GIT_CONFIG_GLOBAL` naming a file holding `status.showUntrackedFiles = no`,
   and again one holding `core.excludesFile` naming a file that lists
   `*.txt`, P13's item 5 passes and P12's fails, its child recording
   "vcs.modified "false"". With `GOWORK` naming a `go.work` that uses the
   prototype's own checkout, P13's items 5 and 7 pass, while P12's item 5
   build exits 1 and its item 7 build records "Version:(devel)" with no
   `Replace`, so its precondition fails. Each run was, in the prototype's
   clone, `env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=SCRATCH12/gocache HOSTILE GOMODCACHE=SCRATCH12/mc/ID GOFLAGS=-modcacherw go test -count=1 -v -run '^TestProtoBuiltChildReportsItsBuild$' ./cmd/depmag`,
   with `HOSTILE` one of `GIT_CONFIG_GLOBAL=SCRATCH12/hostile-untracked.gitconfig`
   and `GIT_CONFIG_GLOBAL=SCRATCH12/hostile-excludes.gitconfig`; and, for
   `GOWORK=SCRATCH12/ws-ID/go.work`, the same with
   `-run '^(TestProtoBuiltChildReportsItsBuild|TestProtoReplacedBuildEndToEnd)$'`.

   *Measured, revision 13* (`system-config.log`), git 2.50.1 and go1.27.1,
   offline, with system configuration staged in an owned file holding
   `status.showUntrackedFiles = no` and named by `GIT_CONFIG_SYSTEM`, no
   real git configuration being touched. In a scratch repository with one
   commit and an untracked `untracked-by-test.txt`, under
   `GIT_CONFIG_GLOBAL=/dev/null`: `git status --porcelain` lists
   `?? untracked-by-test.txt` with no system file named; lists nothing with
   `GIT_CONFIG_SYSTEM=SCRATCH13/hostile-system.gitconfig`; and lists it again
   with `GIT_CONFIG_NOSYSTEM=1` added. Item 5's prototype test, run as above
   with `GIT_CONFIG_SYSTEM=SCRATCH13/hostile-system.gitconfig`, passes on
   P14 and fails on P12, whose child records "vcs.modified "false"".

   *Measured, revision 7,* go1.27.1, offline, in an owned clone of
   `0393107` with one untracked file, `untracked-by-test.txt`, and a fresh
   module cache, `SCRATCH` standing for the round's owned directory. Q1,
   run from the clone's root:

   ```sh
   env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/Q1 \
     GOFLAGS="-modcacherw -buildvcs=false" go build -buildvcs=true -o SCRATCH/bin/Q1 ./cmd/depmag
   ```

   records `Main.Version` `v0.0.0-20261112135004-03931079cdeb+dirty`,
   `vcs.revision` `03931079cdeb3343fa703ca3734d6d223cf020a0` and
   `vcs.modified` `true`, read with the scratch reader described under
   *The replaced-dependency route*. Q3, the same clone:

   ```sh
   env PATH=/opt/homebrew/Cellar/go/1.27.1/libexec/bin GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
     GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/Q3 GOFLAGS=-modcacherw \
     /opt/homebrew/Cellar/go/1.27.1/libexec/bin/go build -buildvcs=true -o SCRATCH/bin/Q3 ./cmd/depmag
   ```

   exits 1, writing "go: missing Git command. See https://go.dev/s/gogetcmd"
   and "error obtaining VCS status: exec: "git": executable file not found in $PATH".
6. **Controlled value in the baselines.** The declared insertion in the who
   baseline, AC3 and both heuristiccues tests, with its refusals of a
   capture that already has a producer or opens differently. The
   insertion's mapping, restated in the test, keeps a `null` apart from an
   empty string, and agrees with the program's mapping, member by member, on
   eight inputs: no build information; an empty `Main.Version` with no
   settings; an empty `Main.Version` with `vcs.revision`
   `03931079cdeb3343fa703ca3734d6d223cf020a0` and `vcs.modified` `false`;
   `(devel)` with no settings; `(devel)` with `vcs.revision`
   `69e5dca867362ed9785dc451aa8815b2bfa3dcb3` and `vcs.modified` `true`; RD1
   (`Main.Version` `v0.1.0`, `Main.Replace`
   `{Path: "../dsrc", Version: "(devel)"}`); and IN (`Main.Version` `v0.1.0`,
   `Main.Sum` `h1:vorHS1HwAkMfvv36aiXX6dHOin3+yl6ad0R9xlynyWw=`, no
   settings); and F1's values with their settings in the toolchain's order,
   `Main.Version` `v0.0.0-20261112135004-03931079cdeb`, `vcs` `git`,
   `vcs.revision` `03931079cdeb3343fa703ca3734d6d223cf020a0`, `vcs.time`
   `2026-11-12T13:50:04Z` and `vcs.modified` `false`, for which the
   insertion's mapping must also give `revision`
   `03931079cdeb3343fa703ca3734d6d223cf020a0`. Its refusals are tested with the producer `{v0.1.0, null,
   null}` on four captures, each written here with `\n` for a newline:
   `{\n  "schema_version": 1,\n  "producer": {}\n}\n` and
   `DepMag surface\n  produced by DepMag (devel)\n`, whose line differs from
   the one the insertion would write, each refused as already
   carrying a producer; `{\n  "target": [],\n  "schema_version": 1\n}\n`,
   refused as not opening with `schema_version`; and
   `Surface of ./cmd/app\n`, refused as not opening with its title. The
   well-formed screen `DepMag surface\nrest\n` becomes
   `DepMag surface\n  produced by DepMag v0.1.0\nrest\n`.
7. **A replaced build reports no producer value** (acquisition, end to
   end). A module the test writes into a directory it owns, with the
   `go.mod`

   ```text
   module example.com/user

   GO-DIRECTIVE

   require github.com/lucaf/depmag v0.1.0

   replace github.com/lucaf/depmag => "CHECKOUT"
   ```

   where `GO-DIRECTIVE` is the checkout's own `go` line, read from its
   `go.mod` (`go 1.26.3` at `0393107`), so that raising the repository's
   `go` directive does not make the build fail for a reason unrelated to the
   producer, and `"CHECKOUT"` is the checkout's absolute path written as a
   quoted `go.mod` string, so that a path holding a space still parses,
   builds the program with
   `go build -o BIN github.com/lucaf/depmag/cmd/depmag` from that
   directory, the build and the program's runs getting item 5's child
   environment, all three groups of settings; item 7 runs no git command,
   so only `gotool.Offline` and `GOWORK=off` bear on it. The test first
   requires `buildinfo.ReadFile` on `BIN` to give
   `Main.Version` `v0.1.0` and a non-nil `Main.Replace`, so that it tests
   the replaced build it names. It then runs `BIN`, in
   `internal/collect/testdata/edgeremoval`, in the context
   `--goos=linux --goarch=amd64 --cgo=0` with the target `./cmd/app`, six
   times: `surface`, `impact` of `corp.example/a` and `who --module` of
   `corp.example/c`, each once with `--json` and once without, flags before
   the target. Expected: each document opens with
   `{\n  "schema_version": 1,\n  "producer": {\n    "version": null,\n    "revision": null,\n    "modified": null\n  },\n`,
   and each screen's second line is
   `  produced by DepMag (version not reported)`. The build needs no `git`
   and no network, since the replacement is a local directory and DepMag
   requires no module. For OC1, OC2, OC4, OC5, OC9 and OC10, see
   *Dependence on unmade choices* above. Rule: what reaches the built program under a
   replacement is no version, not the version another module requires.

*Optional:* a built child run under a second toolchain on `PATH`, showing
`producer` unchanged while `effective_context.toolchain` changes.

### Prototype validation, scratch only

None of this is committed coverage. Each prototype is a scratch stand-in for
the design above, and its limits are stated. Which wrong implementations
each prototype rejects is kept in that revision's frozen evidence, a
temporary machine-local scratch tree, not here.

- **Prototypes.** P3 (revision 2) implements N1 and P-C in a scratch clone
  of `0393107`, passing the producer through a package-level setter in place
  of the proposed parameter. P4 (revision 3), committed as
  `5c4141f87a2b9a304407f07a0c8bd99540f7eb89`, adds the mapping as P-A states,
  a renderer test with no dependency on the test binary, the
  `not_third_party` case and item 1's table. P5 (revision 4), committed as
  `ea432e2cc2fff8e780aaeb196f444ce5697e2214`, adds the all-null supplied
  producer and N3's present wording. P6 (revision 5), committed as
  `cc0dac6a113d2bb3e97364ee0fa4a1a730d73c06`, adds item 1's EO row. P7
  (revision 6), committed as `c65ec4c890dc1b28795cc2703ae1e05fa4422de3`, has
  revision 6's inputs for items 1 and 3. P8 (revision 7), committed as
  `6499b12d550b0d26ea7049e655cc594a4241b8a8` on P7, has revision 7's
  inputs for items 1, 3 and 7, item 4's printed-command guard and item 6's
  mapping agreement; it does not have item 4's render-matrix and exit-2
  checks or item 6's refusals. P9 (revision 8), committed as
  `38572afd0b7abfce9d123f964d6a8dd11947bc66` on P8, added them, with item
  4's matrix checked only against the producer then set, all null. P10
  (revision 9), committed as `fdfa299ab6f8c512b773317bfb40c5b7e0732739` on
  P9 (through `20f804894d70034369e0a7f2dae9424a83297162`,
  `b01ab16a68fc2861c724fee454d1b5843b04f425` and
  `928189e8b8c382f0941c5b4097754343a5707f96`, scratch commits of the same
  round), had the inputs and
  expected results revision 9 stated for items 1, 3, 4, 5, 6 and 7, in nine
  tests: `TestProtoProducerOfMapping` (item 1),
  `TestProtoRendererFollowsSuppliedProducer` (item 3, nine producers),
  `TestProtoMatrixCarriesTheProducerInPlace` (item 4's render matrix,
  rendered afresh under EOM's producer and under the all-null one),
  `TestProtoExitTwoWritesNoProducer` (item 4's exit-2 clause),
  `TestProtoProducerLineIsNotACommand` (item 4's guard),
  `TestProtoBuiltChildReportsItsBuild` (item 5),
  `TestProtoInsertionMappingAgrees` and `TestProtoInsertionRefuses`
  (item 6), and `TestProtoReplacedBuildEndToEnd` (item 7). The declared
  insertion itself runs in the who baseline's, AC3's and both heuristiccues
  tests (item 6), and the who baseline's case 08 runs there unchanged, its
  two exit-2 invocations inserting nothing. P10's production code is P5's.
  Limit: a setter, not a parameter; item 3 renders one fixture's result;
  item 2's checker cases are not part of P10, their outputs being the
  checker runs under *Readers of the documents*.
- **Items 1, 3, 4, 6 and 7, revision 9.** On `20f8048`, with
  `GOTOOLCHAIN=local GOPROXY=off GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/P10`,
  each of these passes, exiting 0, under `GOFLAGS=-modcacherw` and again
  under `GOFLAGS="-modcacherw -buildvcs=true"`:
  `go test -count=1 -run Proto -v ./internal/report ./cmd/depmag`, the
  render-matrix test checking 48 surface, 50 impact and 164 `who`
  documents and 156 screens under each of its two producers;
  `go test -count=1 ./internal/report`; and
  `go test -count=1 -v -run 'Proto|Baseline|HeuristicCues|DirectChild|JSON|Json|PrintedCommand' ./cmd/depmag`,
  whose selection, listed by `go test -list` with the same pattern, holds
  all four of item 6's tests, `TestWhoDefaultOutputMatchesTheBaseline`,
  `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline`,
  `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` and
  `TestDirectChildOutputReachesItsAssertion`. (Revision 7's pattern,
  `'Proto|WhoBaseline|Heuristic|JSON|Json|PrintedCommand'`, selected only the
  third of those four.)
- **Item 5, revision 9.** On P10's tip, `fdfa299`,
  `go test -count=1 -v -run '^TestProtoBuiltChildReportsItsBuild$' ./cmd/depmag`
  passes, exit 0, under `GOFLAGS=-modcacherw` and under
  `GOFLAGS='-modcacherw -buildvcs=false'`, the second showing that an
  inherited `-buildvcs=false` does not turn the child into a `(devel)`
  build; and `go test -count=1 -run Proto -v ./internal/report ./cmd/depmag`
  passes there under both settings of revision 9's other runs. P10's two
  intermediate commits failed this test for defects of the test itself,
  `who` of `corp.example/c` without `--module` (exit 2, the subject being
  ambiguous) and a slice of the `surface` invocation out of range, both
  kept in the round's log.
- **P11 and its validation, revision 10.** P11, committed as
  `bfefdbf634511c1573f3505efa7068a5edb268b1` on P10, changes only P10's
  tests: item 1's VCS rows carry `vcs.time`; item 4's matrix is rendered
  under F7's producer and the all-null one; item 6's refused screen
  carries `  produced by DepMag (devel)`; and item 5 requires the child's
  stamp to end `+dirty`. Its production code is still P5's. Every `go test`
  command below carries its environment on the logged line,
  `env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=SCRATCH/gocache GOMODCACHE=SCRATCH/mc/ID`,
  with a fresh named cache for each (`p11-validate.log`, run by the frozen
  `run10.sh`); revision 9's P10 records of `go test -list` and of item 5,
  which did not show their environment, are replaced by these. Each exits
  0: `go test -list` with the pattern below, naming all four of item 6's
  tests; and, under `GOFLAGS=-modcacherw` and again under
  `GOFLAGS='-modcacherw -buildvcs=true'`,
  `go test -count=1 -run Proto -v ./internal/report ./cmd/depmag` (the
  matrix checking 48 surface, 50 impact and 164 `who` documents and 156
  screens under each of its two producers),
  `go test -count=1 ./internal/report` and
  `go test -count=1 -v -run 'Proto|Baseline|HeuristicCues|DirectChild|JSON|Json|PrintedCommand' ./cmd/depmag`;
  and `go test -count=1 -v -run '^TestProtoBuiltChildReportsItsBuild$' ./cmd/depmag`
  under `GOFLAGS='-modcacherw -buildvcs=false'`. The who baseline's 36
  cases pass in each of the two pattern runs, case 08 among them. `go test -c`
  of `./internal/report` stamps `(devel)` with no `vcs.*` settings under the
  first setting, and `v0.0.0-20261113133841-bfefdbf63451` with `vcs.revision`
  `bfefdbf634511c1573f3505efa7068a5edb268b1`, `vcs.time`
  `2026-11-13T13:38:41Z` and `vcs.modified=false` under the second.
- **P12 and its validation, revision 11.** P12, committed as
  `1ebcedafa63803ee2a1871adddb0399872506bac` on P11, changes only P11's
  tests: item 1 gains the RS row, and item 4's exit-2 test gains `depmag`
  with no arguments, `depmag surface -h` and `depmag --version`. Its
  production code is still P5's. The same runs as P11's, except its two
  `go test -c` readings, which P12 did not repeat, each with its own
  fresh module cache named on its logged line (`p12-validate.log`, run by
  the frozen `run11.sh`), each exit 0: `go test -list` with the pattern
  above, naming all four of item 6's tests; under `GOFLAGS=-modcacherw` and
  under `GOFLAGS='-modcacherw -buildvcs=true'`, the Proto run, the whole
  `./internal/report` package and the pattern run of `./cmd/depmag`, the who
  baseline's 36 cases passing in each pattern run; and item 5's test under
  `GOFLAGS='-modcacherw -buildvcs=false'`. As far as items 1, 3, 4, 5, 6 and
  7 go, P12 had them as revision 11 stated (P13, below, carries revision
  12's changes to items 5 and 7). P11's entry and validation, above,
  stand for what P12 keeps unchanged.
- **P13 and its validation, revision 12.** P13, committed as
  `8aa07d3aae6a245ccf4b29093502469014f36374` on P12, changes only items 5's
  and 7's tests: their git commands, child builds and child runs get the
  child environment item 5 states, and item 5 checks its precondition
  before building. Its production code is still P5's. Each of these exits 0,
  each with its own fresh module cache named on its logged line, the
  working directory logged by `pwd` (`p13-validate.log`, run by the frozen
  `run12.sh`): `go test -list` with the pattern above, naming all four of
  item 6's tests; under `GOFLAGS=-modcacherw` and under
  `GOFLAGS='-modcacherw -buildvcs=true'`, the Proto run (the matrix
  checking 48 surface, 50 impact and 164 `who` documents and 156 screens
  under each of its two producers), the whole `./internal/report` package,
  the pattern run of `./cmd/depmag` (the who baseline's 36 cases passing in
  each) and `go test -c` of `./internal/report`, which stamps `(devel)` with
  no `vcs.*` settings under the first and
  `v0.0.0-20261113171306-8aa07d3aae6a` with `vcs.revision`
  `8aa07d3aae6a245ccf4b29093502469014f36374`, `vcs.time`
  `2026-11-13T17:13:06Z` and `vcs.modified=false` under the second; and item
  5's test under `GOFLAGS='-modcacherw -buildvcs=false'`. P13 had items 1,
  3, 4, 5, 6 and 7 as revision 12 stated them.
- **P14 and its validation, revision 13.** P14, committed as
  `81d4215634bb9f51ecd0d197177862e05334eb9f` on P13, changes only P13's
  tests: item 1 gains the pseudo-version row with no settings, item 6 its
  eighth agreement input with F1's full settings and the expected
  revision, and item 4's three usage runs assert their first lines. Its
  production code is still P5's. The same runs as P13's, each exit 0 with
  its own fresh module cache, every Go command, `go version` included,
  carrying `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` on its logged line
  (`p14-validate.log`, run by the frozen `run13.sh`): `go test -list`
  naming all four of item 6's tests; under `GOFLAGS=-modcacherw` and under
  `GOFLAGS='-modcacherw -buildvcs=true'`, the Proto run (the matrix
  checking 48 surface, 50 impact and 164 `who` documents and 156 screens
  under each of its two producers), the whole `./internal/report` package,
  the pattern run of `./cmd/depmag` (the who baseline's 36 cases passing in
  each) and `go test -c` of `./internal/report`, which stamps `(devel)` with
  no `vcs.*` settings under the first and
  `v0.0.0-20261113214319-81d4215634bb` with `vcs.revision`
  `81d4215634bb9f51ecd0d197177862e05334eb9f`, `vcs.time`
  `2026-11-13T21:43:19Z` and `vcs.modified=false` under the second; and item
  5's test under `GOFLAGS='-modcacherw -buildvcs=false'`. As far as items 1,
  3, 4, 5, 6 and 7 go, P14 had them as revision 13 stated; P11's to P13's
  entries, above, stand for what P14 keeps unchanged.
- **P15 and its validation, revision 14.** P15, committed as
  `6cdb4cdbbb6bff0ae0a1b76ebf80d1b0123a29a2` on P14, changes only P14's
  tests: item 7's test runs `surface`, `impact` of `corp.example/a` and
  `who --module` of `corp.example/c`, each with and without `--json`, and
  two prototype comments, on item 5's precondition and on the child
  environment, are corrected. Its production code is still P5's. The same
  runs as P14's, each exit 0 with its own fresh module cache, every Go
  command carrying `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` on its
  logged line (`p15-validate.log`, run by `run14.sh`): `go test -list`
  naming all four of item 6's tests; under `GOFLAGS=-modcacherw` and under
  `GOFLAGS='-modcacherw -buildvcs=true'`, the Proto run (the matrix
  checking 48 surface, 50 impact and 164 `who` documents and 156 screens
  under each of its two producers), the whole `./internal/report` package,
  the pattern run of `./cmd/depmag` (the who baseline's 36 cases passing in
  each) and `go test -c` of `./internal/report`, which stamps `(devel)` with
  no `vcs.*` settings under the first and
  `v0.0.0-20261113233522-6cdb4cdbbb6b` with `vcs.revision`
  `6cdb4cdbbb6bff0ae0a1b76ebf80d1b0123a29a2`, `vcs.time`
  `2026-11-13T23:35:22Z` and `vcs.modified=false` under the second; and item
  5's test under `GOFLAGS='-modcacherw -buildvcs=false'`. As far as items 1,
  3, 4, 5, 6 and 7 go, P15 has them as stated above; P11's to P14's
  entries, above, stand for what P15 keeps unchanged.
- **The test binary's own build, revision 8.** Nothing in items 1, 3 and 4
  reads it, and it differs between the two settings: on P9, `go test -c` of
  `./internal/report` stamps `(devel)` with no `vcs.*` settings under the
  first, and `v0.0.0-20261113101956-38572afd0b7a` with `vcs.revision`
  `38572afd0b7abfce9d123f964d6a8dd11947bc66` and `vcs.modified=false` under
  the second, each read with `go version -m`.
- **Item 7 from a path holding a space, revision 8.** A clone of P9 under
  `SCRATCH/space dir/proto9` passes `TestProtoReplacedBuildEndToEnd`, exit 0;
  the same test with the path written unquoted fails at `go build` with
  "go: errors parsing go.mod:" and "malformed module path", exit 1.
- **Item 5, revision 3.** P4's commit, cloned, with one untracked file,
  built with `-buildvcs=true` under `GOFLAGS=-buildvcs=false` and
  `GOPROXY=off`, stamped `v0.0.0-20261112203936-5c4141f87a2b+dirty`, its
  revision and `modified` true. On `edgeremoval`, its document's `producer`
  and its `surface` screen's line both matched, by a scratch check. Limit: a
  shell script stands in for the Go test.
- **The replaced dependency (P-A), revisions 3, 4 and 7.** RD4 and RD5,
  above: P3 names `v0.1.0`; P4 and P5 report no version. In revision 7,
  `TestProtoReplacedBuildEndToEnd` builds P8 as revision 7's item 7 stated and passes,
  and RF and RS (*Offline routes, revision 7*) build P8 under a module
  replacement, with the same result.
- **Scratch validation beyond the plan, revision 5.** In EO's layout, P6's
  built program wrote the `producer` and screen line given under *The limit
  of build metadata*, matching its own build information by a scratch
  check. This script is not one of the planned items; item 1 and item 3
  carry the `(devel)` cases into the plan.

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
- **One string, such as `"DepMag v0.1.0"`:** shorter, and loses the revision.
- **The whole build information, settings included:** more than decision 2
  asks for, and some settings can carry machine-local paths.
- **Adding the build toolchain (`GoVersion`):** not proposed; it is a third
  Go version beside the analysis toolchain and the declared one, and makes
  the distinction this record keeps harder to read.

### A replaced build

- **`version` `null` where `Main.Replace` is set** (proposed).
- **`Main.Version` verbatim:** revision 2's mapping; it names the version the
  building module requires, `v1.0.0` included (RD3), as DepMag's.
- **`Main.Replace.Version`:** for a local replacement it is `(devel)` (RD1);
  for a module replacement it is the replacement's version, `v0.2.0` of
  another path (RF) or `v0.1.1` of the same one (RS), neither of which is a
  DepMag release by that fact.
- **`null` for every build without VCS settings:** not proposed. It would also
  blank an archive build's `(devel)` (G1, G2) and the stamped `v0.1.0` of an
  install or dependency build from a proxy (IN, RN, DP, VN, TL, measured
  against an owned proxy). Those stamps follow whatever the proxy served,
  as the owned proxy's scratch tree shows, and are subject to *The limit of
  build metadata* like every other value; nothing measured makes them less
  reliable than a stamp with VCS settings, and the rule needs only
  `Main.Replace`.

### `(devel)`

- **Verbatim** (proposed).
- **`null`:** treats "no version" as no value. Consumers would not
  need to know Go's placeholder. A `(devel)` build with no VCS settings,
  `{(devel), null, null}` under the proposal (F3, F4, G1, G2, G4, G5, WO, CR, TR), would
  then write `{null, null, null}`, as a binary with no build information,
  an empty main module (GP) and a replaced build (RD1) do, and could no
  longer be told from them; a `(devel)` build with recorded VCS state (EO,
  EOM) would keep its `revision` and `modified`.

### Formats and wording

- **Every successful result, both formats, `produced by DepMag …`**
  (proposed).
- **`produced by depmag …`:** revision 1's wording; read as a printed
  command, and it would need the guard narrowed. Rejected.
- **Documents only:** fewer changed expectations; screens would not identify
  their producer.
- **A new *Producer* heading block:** clearer, and it changes the heading
  lists that hold the `not_third_party` screen's shape.

### `schema_version`

See P-D: version 1 with N4 (recommended), version 2, and version 1 strict.

### Reconciling baselines

- **Declared insertion, files untouched** (proposed).
- **Regenerate the files:** rejected by the brief and by FIRST-RELEASE-SCOPE:
  "Golden files are not regenerated wholesale."
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:#`).
- **Strip `producer` from the program's output before comparing:** it alters
  the output under test, which both READMEs say is never done, and leaves
  the producer bytes unchecked.

## Consequences

### Positive

- Every result reports its producer, in both formats.
- The readers, ADR-0005's checker contract and §2.2.2 are unchanged.
- The historical captures stay historical.

### Negative / tradeoffs

- `version` reports what the build stamped. Under `GOPROXY=off` it can be a
  pseudo-version for a clean build of a tag whose commit the module cache
  already saw, which by the inference above includes every commit the
  acceptance gate verified on that machine; and by G1 and G2 it is
  `(devel)` for the tag's own source built outside any repository. The
  release notes need to say so.
- The limit stated under *The limit of build metadata* applies to every
  route.
- A build of DepMag as a replaced dependency reports no version (RD4, RD5, RF, RS)
  and records no revision.
- Under OC5's recommendation, version 1 names two envelope shapes, told
  apart by the presence of `producer`, and N4 says so.
- Accepted ADR-0007 and ADR-0008 need annotation at adoption.
- Every byte-exact expectation of a successful result gains one insertion
  step, and the implementation must keep or rebase the code citations its
  edit moves (twelve in prototype P3).

### Compatibility / migration

A consumer that ignores unknown members reads new documents unchanged. A
consumer that requires a fixed key set, as this repository's own key-set
tests do, sees one more member.

## Specification impact

- §8.4: N1, N2 and N4.
- §7.6: N3.
- Checked for consistency and not amended: §2.2, §2.2.2, §6.1, §6.2 to
  §6.4's examples, §8.4's "Nothing else is emitted" and its null rule, §11,
  §14.6, principles 25, 27 and 33.

## Owner decisions required

Recommendations are marked; none of them is decided by this record.

- **OC1. Name:** `producer` (recommended).
- **OC2. Representation:** the three-member object (recommended), or one of
  the alternatives.
- **OC3. The untagged and `(devel)` values:** stamped values verbatim, so an
  untagged build reports its pseudo-version and a `(devel)` stamp `(devel)`
  (recommended), or `(devel)` as `null`, in which case N2's
  "`(devel)` included" changes with it.
- **OC4. Formats and wording:** every successful result in both formats,
  with N3's line (recommended), or documents only; and whether exit-2
  diagnostics stay without it (recommended).
- **OC5. `schema_version`:** version 1 with N4 (recommended), version 2, or
  version 1 strict, each with the consequences under P-D.
- **OC6. Reconciliation:** the declared insertion for the who baseline, AC3
  and, as H1, heuristiccues (recommended), or H2 for heuristiccues, with
  the two consequences stated at H2; and whether ADR-0009 is annotated.
- **OC7. Authority amendments:** ADR-0007's C6 wording; ADR-0008's S10,
  S12, AC3 and AC7 annotations; optionally the restatements listed in the
  two tables (ADR-0007's C6 summaries and acceptance-plan *Preservation*,
  ADR-0008's *JSON shape* compatibility line and *Consequences*); under V2
  also ADR-0005's checker contract and the "stays 1" of ADR-0007's C1 and
  ADR-0008's S10. All at adoption, as one change with N1 to N4 and this
  record's status.
- **OC8. Line count:** joined lines or rebased citations, for the
  specification at adoption (see the block's *Placement and line count*), and
  for the code citations the implementation's edit moves.
- **OC9. The text:** N1 to N4 as proposed, or as the owner revises them.
- **OC10. A replaced build** (revision 3): `version` `null` and nothing more
  (recommended), or a further member saying that a replacement was built,
  such as a boolean `replaced`, which never carries the replacement's path.
  The second tells a replaced build from one with no build information; it
  adds a fourth member, changing OC2's representation.
- **OC11. Item 5's prerequisites** (revision 3): where `git` is absent or the
  checkout is not a git repository, the test fails, naming the missing
  prerequisite (recommended, since CI and the acceptance gate run in
  repositories), or is skipped with that reason, as `TestBuiltRunnerEndToEnd`
  is without `git`. One part is settled by the owner: where the untracked
  file is not listed, the test fails at that precondition (item 5).

## Implementation and adoption dependencies

1. **Recording this Proposed record.** Through `ai-governance/scripts/accept.sh`
   with this candidate's branch and full tip SHA, once no blocking review
   finding is open. That accepts no semantics.
2. **The semantic decision.** The owner's choices above, then one change on
   `main`: this record's status set to Accepted with a dated adoption note;
   N1 to N4, as chosen, applied to `spec/depmag_spec.md`; the amendments of
   OC7; the enforced records' specification citations handled as OC8
   chooses.
3. **Implementation,** on a fresh candidate from that `main`:
   - `cmd/depmag` reads its build information once and passes it to the
     renderers; the envelope and each screen carry it;
   - the coverage under *Proposed*, items 1 to 7;
   - the declared insertion in `TestWhoDefaultOutputMatchesTheBaseline`,
     `TestWhoAllPathsUnderTestsOnlyAgainstTheBaseline`,
     `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` and
     `TestDirectChildOutputReachesItsAssertion`, with a dated section
     appended to each baseline README;
   - `producer` added to the closed top-level key set of
     `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload`;
   - the stale comments and the registry reading listed above;
   - the code citations its edit moves, kept or rebased.

   No fixture registration, no dependency and no module-file change is
   needed.
4. **Then D61,** whose JSON expectations carry the producer, as the owner
   ordered.
5. **The release notes,** later: what `producer` reports, with the limit
   stated under *The limit of build metadata*; that a build as a replaced
   dependency
   reports no version; that `go run ./cmd/depmag` from a checkout, with
   `-buildvcs` unset, records no VCS state and reports `(devel)`, tagged or
   not, while with `-buildvcs=true` it stamps as `go build` does (CR, TR,
   CRV, TRV); and that, under `GOPROXY=off`, a build of
   the tag on a machine whose module cache already holds the commit's
   pseudo-version stamps the pseudo-version.

Implementation begins only after the owner explicitly accepts the semantic
decision. O8 proceeds independently.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.

## Note — recorded files edited on the owner's decisions of 2026-12-19 on D23 and D19

Added by the commit that applies the owner's decisions of 2026-12-19 on
DEFECTS.md D23 and D19. *The who-baseline captures and their provenance*
says the 36 files and `cases.json` are not edited or regenerated, and the
reconciliation chosen for the `heuristiccues` recordings keeps the ten files
as captured with their README's provenance true. On those decisions, lines
of five files were edited: `whobaseline/14.text.stdout` and the recordings
A3 and B3, on D19, and the recordings A1 and B1, on D23. Each README records
the edit in a dated section, which is now the provenance of those lines; the
capture remains the provenance of every other line. The declared insertion
is unchanged.

## Note — recorded files edited on the owner's decision of 2026-12-22 on D71

Added by the commit that applies the owner's decision of 2026-12-22 on
DEFECTS.md D71. *The who-baseline captures and their provenance* says the 36
files and `cases.json` are not edited or regenerated. On that decision, three
lines of two files were edited: lines 47 and 50 of
`whobaseline/10.text.stdout` and line 40 of `whobaseline/11.text.stdout`. No
`heuristiccues` recording was. The baseline's README records the edit in a
dated section, which is now the provenance of those lines; the note above
gives the provenance of the lines it names, and the capture remains the
provenance of every other line. The declared insertion is unchanged.

## Note — `go install` under the default `GOPROXY`, observed on 2026-12-22

Added by the commit that applies the owner's patch for the release `v0.2.0`.
This record calls the route `go install …@v0.1.0` from the public module proxy
unmeasured: in the route table of the *Offline build audit*, in the paragraph
on the owned proxy that ends "stays unmeasured", in *Unmeasured routes*, and in
the last row of P-B's table. That was so when it was accepted. `v0.1.0` has since
been installed under the default `GOPROXY`. What was observed on 2026-12-22 is
relayed here, as `docs/implementation/RELEASE-VERIFICATION-v0.1.0.md`,
*Follow-up, 2026-12-22*, records it:

- `go install github.com/lucaf/depmag/cmd/depmag@v0.1.0`, on linux/arm64 with
  go1.27.1, under the default `GOPROXY`: install exit 0;
- `go version -m` of the installed binary: `github.com/lucaf/depmag v0.1.0`,
  with the module hash `h1:+SlTx7MXas51PQedcEpGbs8turnzzs7RXI+f1vdjnJU=`;
- the screens say "produced by DepMag v0.1.0".

The record does not give the value of `GOPROXY`, or say whether the proxy or
the `direct` fallback served the module. It does not cover any other platform,
or the missing-dependency case with the installed binary. It does not cover
`go run …@v0.1.0` from the public proxy either, which stays unmeasured. No
decision of this record changes.

## Note — inserted fields since ADR-0016

Once ADR-0016 is implemented, the comparisons this record describes insert the
fields ADR-0016 adds beside `producer`. Nothing about the producer changes.

*The who-baseline captures and their provenance* says the 36 files and
`cases.json` are not edited or regenerated. On the owner's decision, the
implementation of ADR-0016 edits lines 18, 27 and 28 of
`whobaseline/09.text.stdout` and lines 28, 37 and 38 of
`whobaseline/15.text.stdout`. The baseline's README then records the edit in a
dated section, which is from then on the provenance of those lines. The notes
above give the provenance of the lines they name, and the capture remains the
provenance of every other line. No `heuristiccues` recording is edited for it.

In `cases.json` that implementation corrects one member, also on the owner's
decision: the "about" text, which says that the output is "as the baseline build
printed it" and is untrue of the edited lines. Every other member stays as it is,
and nothing is regenerated. The README's dated section records this edit too.

## Note — recorded files edited for ADR-0017

Once ADR-0017 is implemented, the removal condition of a complete result with
one owner is excepted, and nothing else: its two lines in cases 01, 07, 11, 17
and 18 of the `who` baseline are edited, and that baseline's README is their
provenance. The statements above that other expected files are as captured, or
that the capture is their provenance, do not hold of these lines.

## Amended by ADR-0018

Once ADR-0018 is implemented, every document carries `tool_tags` and `gofips140`
and every screen a line for each, and nothing else changes: the comparisons
insert them, and no recorded file is edited.
