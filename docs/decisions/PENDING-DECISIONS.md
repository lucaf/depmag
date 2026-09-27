# Pending semantic and acquisition decisions

**Review input only — NOT normative.** `spec/depmag_spec.md` is the normative
specification. An item listed here is not implementable until it has been
resolved and written into the spec.

**Status:** P1–P8, O1, O3, O4 and ADR-0003 are resolved and normative. O4's
specification text — E6–E10 with the three §11 rows — is applied. Five items
remain open: O2, corpus repository selection, now
**partially resolved** — the five pilot repositories are pre-registered and,
by a reversal of 2026-09-25, excluded from the confirmatory corpus; on
2026-09-26 the owner withdrew the mechanical walk and kept two pinned files as
the admissible pool, committed with their derived pool lists, and the twenty
are the owner's to select from that pool — and four product questions,
O5, reverse imports within first-party code, O6, graph-format output, O7,
the domain of `owners(p)`, and O8, the reach of ADR-0001's absolute-path rule
against §9.4's diagnostics clause.

**Not tracked here.** Defects found in the specification after a resolution
was written are filed in `docs/implementation/DEFECTS.md`, not reopened as
items on this list. Three bore on entries below — D7, D8 and D9, routed
through ADR-0004 — and P1's resolution in particular was narrower than its
wording: cross-root `LOST` disjointness was true and proved from the frontier
definition, but **not** by the first-crossing argument §3.4 gave at the time,
which D7 measured false. That gap is closed: ADR-0004 is now Accepted, its six
specification edits are applied at `cd7bf00`, and all three defects are moved
to Fixed in `DEFECTS.md` in the same change that records this note. §3.4 now
proves disjointness by the last-crossing argument ADR-0004 supplies, so the
proof matches the theorem it always supported. This paragraph is kept, rather
than deleted, so a reader who remembers the caveat can see it was resolved and
how, not merely that it vanished.

---

## Resolved

The following were raised by earlier spec reviews and are now settled in the
normative specification, O4 included. They are recorded here so they are not
re-opened.

| ID | Concern | Resolution | Spec |
|---|---|---|---|
| P1 | A path can leave first-party code, traverse an external module, re-enter first-party code, and leave again — making nested roots and overlapping `LOST` sets possible under a broad root definition. | Direct roots are the **first external frontier of the first-party closure `F0`**. Entry edges are `F0 → external` only. Cross-root `LOST` disjointness is proved from that definition, and is false without it. | §2.4, §2.5, §2.6, §3.4 |
| P2 | External code reachable only through an unresolved `local` module has no direct-root owner. | Attribution completeness is defined on owner sets: `ownership_complete` iff every reachable external package has a non-empty frontier-owner set. Ownerless packages and the boundaries on their paths are reported; retained surface is split into `S_X^root` and `S_X^local`; `who` qualifies its removal condition. Corpus admission requires `ownership_complete == true`. | §4.8, §3.4, §6.3, §6.4, §14.4 |
| P3 | `-mod=readonly` does not prove offline behaviour. | Explicit offline contract on the default path: `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. Missing source or toolchain fails with a diagnostic. Downloads only under `--allow-download`. Module mode follows the build context (`-mod=vendor` when vendored). | §9.2, §9.3 |
| P4 | A versioned private module can be organization-owned, so `external` conflates provenance with ownership. | Version resolution is the **default** class, not an unappealable one. An explicit assertion may reclassify a versioned module to `first-party`; no heuristic may. Every assertion that removes external surface is displayed with the surface it removed, and each classification records the rule that decided it. | §2.3, §4.3, §4.3.1, §4.6 |
| P5 | Whether the target-scoped path needs the full active module build list. | It does not. `go list -m all` is off the default path; module attribution comes from `Package.Module` in the target's package records. Targeted module queries only when a field is genuinely absent. | §9.1 |
| P6 | Exact meaning of the three test modes. | `P_test_only = P_test − P_runtime` is a set, not a graph. Every mode analyses a real graph; `only` computes on `G_test` and projects **reported sets** to `P_test_only`. Per-command behaviour defined for `surface`, `impact`, `who`. Synthetic variants stay distinct during analysis and merge only at the reporting boundary. | §10.1, §10.2, §10.3 |

Two further items were raised and resolved during the same reviews:

| ID | Concern | Resolution | Spec |
|---|---|---|---|
| P7 | Go's `Main` flag cannot identify project code: in a `go.work` workspace every member reports `Main=true`. | Default first-party is the set of modules **owning the packages matched by the target**, read from package records, never from `Main`. Multi-module targets record the full first-party set. | §4.3.1 |
| P8 | `GOFLAGS` can carry graph-affecting settings (`-tags`, `-mod`, `-modfile`, `-overlay`) with no precedence rule against CLI flags. | An effective context is resolved by merging CLI flags with the environment and is recorded in full. Graph-affecting inputs that disagree are **rejected** (exit 2), never resolved by precedence. `-modfile` and `-overlay` are recorded by digest. Toolchain difference is a warning, not a hard incompatibility. | §2.2, §2.2.1, §2.2.2 |
| ADR-0003 | The seed of the first-party closure had no representation: §2.4 defined `F0` as *packages reachable from the target*, and the target existed only as `Target []string`. Nothing downstream of §2.4 was implementable. | The target's **matched packages** are the seed. A target names packages by an **anchored** pattern, tested on the reported `Match` value; the five reserved names, `work` and unanchored wildcards are rejected with exit 2. Membership is `Match` non-empty, plus `ForTest`-of-a-matched-package with `¬DepOnly`. Every pattern must resolve; a target whose matched packages own no module is rejected on that anchor. The set enters canonical JSON as `matched_packages`, at variant identity, never projected and never empty. §16 principle 8 and §4.6 gain the qualification that an anchored target naming a module may also move it out of the external surface. | ADR-0003, §2.1, §2.4, §4.3.1, §4.6, §8, §9, §9.1.1, §10.2, §10.3, §11, §16 |
| O1 | Where ownership configuration lives and how it is located. | Candidates are the analysis root plus the roots of modules owning **matched** packages — never reachable dependencies. Containment precedes deduplication; more than one distinct candidate is a conflict. No merging, no precedence. Read once, so digest and parse share bytes. Identified by an ordered `sources` list plus digest, since one file can be reached by several origins and "relative to the analysis root" is undefined for a member outside it. | ADR-0001, §2.2, §4.6, §8, §9.1.1 |

### Withdrawn

One review finding was withdrawn on inspection rather than resolved.

**W1 — module-deletion counterexample.** A review argued that entry-edge
removal and module deletion diverge in `F0 → X → D`, `F0 → B → D`. They do
not: `D` survives through `B` under both operations. The two diverge exactly
when the root itself remains reachable after the cut.

The associated specification change was still made, for a different and valid
reason: a validation statistic must be defined on a value the tool computes
(`RootStillReachable`), not on a counterfactual operation the product does not
implement. Recorded so the counterexample is not reintroduced. See §14.1.

---

### O3 — Can a first-party module be affected or fully removed?

**Decided: no — by the owner, not by an agent.** This was reported as an open
AMBIGUITY through four review rounds, on the reading that §3.5's text left it
undecided and ADR-0004 (Accepted) parked it. The owner ruled that ADR-0004's
A2 edit - applied at `cd7bf00` and now standing as `spec/depmag_spec.md` §3.4
- already settles it, and directed that the ruling be checked rather than
taken. It was, and it holds. The chain is inside the
specification and needs nothing added to it:

- §3.4 defines `L_X = (before - after) ∩ external` and glosses it, at the
  definition site, as "EXTERNAL packages lost when `X`'s entry edges are
  cut"; A2's paragraph beneath states that cutting `X`'s entry edges "can
  also disconnect first-party and `local` packages, and those are not
  third-party surface".
- §3.4 then sets `LOST = |L_X|`, and §5.1 lists `packages lost` among the
  third-party metrics the standard library "contributes to none of".
- §3.5's worked example computes `packages lost from M: 1` and reads
  `M affected: yes` off it, and §3.5's own Terminology line fixes
  `packages lost` as the term. So §3.5's module rollup *is* `L_X` grouped by
  module.

- §8.1 closes the last step structurally rather than by juxtaposition:
  `AffectedModules() []ModuleID // PackagesLost > 0`, under "One source of
  truth per fact. Views are derived, never stored in parallel". A first-party
  module being affected would mean `PackagesLost` counting packages that
  appear in none of `ImpactResult`'s four package-set fields. (A first-party
  package can appear in `EntryEdgesRemoved`, whose tails are in `F0` - that
  field names edges, not surface, so it is not one of the four.)
- §2.3 states the general rule the whole chain sits on: "Only `external`
  contributes to third-party surface."

A first-party module therefore has no packages in `L_X` under any graph, so
`packages lost from M` is zero for it, so it is never affected and never
fully removed. §13.1 step 9's implementation is right.

---

### O4 — `who` on a reachable subject that is not external

**Decided: answered, exit 0, with no number — by the owner, reversing the
refusal the owner first ruled. Applied and closed.** O4 closed when the owner
applied five edits drafted in `docs/implementation/DEFECTS.md` D6, together:
E6 and E7 in §6.4, E8 in §16 (principle 16), E9 in §4.8 and E10 in §11, with
the three §11 rows D6 drafts beside E10. None of E7–E10 is optional:
E6's answer for a non-external subject states no removal condition and
resolves an all-non-external name directly, and without the other four,
§6.4 line 1568, principle 16, §4.8 lines 1255–1256 and §11's rows at 2328 and
2365 — line numbers as they stood before this batch — would each have said
otherwise. D6 records the drafts, the reasons and the
measured output. The three §11 rows D6 drafts beside E10 are part of the
change too: §11 states that fixture semantics are part of the specification
(`spec/depmag_spec.md:2602`), and the specification and the fixtures move as
"one coherent semantic change" (`GOVERNANCE.md:83`). D6 gives the test each row
met and the measurements behind it. A test adopted earlier in the batch — a
case needs a row when everything that catches its wrong rule is about that
case — is recorded there as advisory: it informed the judgement, decides
nothing, and licenses neither a row nor the deletion of any row §11 already
carries. O4 closed on E6–E10 and those three rows together. An earlier revision of this entry said a row did not gate
O4, on the ground that no specification text contradicts E6 without it; that
tested the wrong thing, since a gap in the matrix is not a contradiction in
the prose.

*Governance, a decision for application time.* Both earlier in-place rewrites
of a §16 principle came through an Accepted ADR: ADR-0002 rewrote principle 10
(`877a414`) and ADR-0003 principle 8 (`5b6d4b6`). E8 would instead land from
this pending decision and a draft in D6. When applying E6–E10 the owner
decides whether to promote O4 to an ADR first or to apply the drafts
directly; the drafts are the same either way, and no ADR is drafted here. It
does not settle whether §11 receives the three rows D6 drafts beside E10: an
ADR lists the fixtures it requires **and** the rows land in §11. D6 records
the precedent for that pairing, ADR-0001, ADR-0003 and ADR-0004. If O4 is
promoted, the ADR lists the three and §11 still receives them; if the drafts
are applied directly, the rows land with E10.

*The first ruling, now reversed.* On review of `c6c04ff`
(`candidate/who-reverse-ownership`) the owner kept the candidate's refusal
with exit 2, on these grounds: `owners(p) = { X : p ∈ R_X }` and `R_X` holds
external packages only (§3.4), so such a subject has no owner set at all;
§5.1 puts the standard library outside ownership rankings; exit 0 with "no
owners" would read as "no direct root owns it"; and §4.3.1 refuses a
moduleless target rather than reporting zero.

*Why it is reversed.* §6.4's rules 1 and 2 are "exact reachable package
match" and "exact reachable module match", not reachable external. A
first-party, `local` or standard-library subject matches rule 1 or 2, so a
refusal contradicts the precedence table, and §6.1 defines exit 2 as
"analysis or configuration error", which a well-formed question is not. The
first ruling's real concern, a zero read as "no owner", is met by printing no
number, not by refusing.

*The decision.* `who` exits 0 and prints no number about the subject. The
output states that the subject is reachable, names its class, and says that
`who` answers which third-party dependencies keep something reachable, which
is not a question about this subject: no owner count, no package count, no
zero, nothing readable as a measurement. The screen keeps the scope (§7.6),
the configuration in effect and the findings (§7.7), because an assertion can
be what decided the class; it omits the local bucket and the assertion
figures, which §4.4 places beside counts this screen does not have. Under
`--tests=only` it prints no test-only statement, since `P_runtime` and
`P_test_only` hold external packages only (§10.1).

*The class-before-ambiguity rulings stand*, from review of `043837c` and
`2029d37`, with the new outcome in place of the refusal: a name both of whose
readings are non-external is answered this way directly, as the module when
the two readings share a class and naming each reading's class when they
differ; a name with exactly one external reading is still reported as
ambiguous (exit 2), with a command printed only for that reading; a name with
both readings external is ambiguous in §6.4's ordinary form.

*Machine-readable output: the form is undecided, and belongs to step 16.*
`--json` is refused by name in this build, so nothing is implemented, and E6
no longer drafts a form. A first draft had the result carry "the subject, its
kind and its class"; the owner deleted it, because no such field can be
defined as written. A standard-library package has no class, since §8 allows
exactly three values (`spec/depmag_spec.md:1732`); a name read both as a
package and as a module always has two kinds, and two classes when its
readings differ in class; and for a module the class would duplicate
`Module.Ownership` (`:1743`), against §8.1's "One source of truth per fact"
(`:2002`) and principle 24 (`:3134`). The no-number constraint does not lapse
with the form: E6 says the answer reports no owners, no package count and no
removal condition, and no zero or empty list in their place, and §8.3
requires JSON to expose the same semantic objects the text reporter consumes
(`:2063`). Whatever form step 16 chooses carries no
such field. The refusal above is the step-10 build's; step 16 chose §8.4's
`not_third_party` shape, implemented in MILESTONE-0013: `answer`, `subject`
and `readings`, a reading naming its kind and, for a package, its module; the
payload carries no class and no `subject_kind`.

*Implemented at `8d5506a`.* Measured with a binary built from `a3ef2d5`, each
exiting 0 with its answer on stdout:

```text
localboundary/app  who --module  ./cmd/app example.com/lb/tools        classified `local`
localboundary/app  who --package ./cmd/app example.com/lb/tools        in a module classified `local`
localboundary/app  who --module  ./cmd/app example.com/lb/app          classified `first-party`
localboundary/app  who           ./cmd/app example.com/lb/app/cmd/app  in a module classified `first-party`
dupimport          who --tests=include ./cmd/app testing               a standard-library package
versioned          who ./cmd/v corp.example/auth                       classified `first-party` (by assertion)
mixedlocal         who ./cmd/app example.com/ml/tools                  both readings named
```

`mixedclass`, `who ./cmd/app example.com/app/lib`, still exits 2 as
ambiguous. `TestWhoAnswersANonExternalSubjectEndToEnd` runs the first five
through `run()` and fails on any digit after the Subject heading. Restoring
the refusal, in a scratch copy of `a3ef2d5` with `go test -count=1 ./...`,
fails seven test functions: in `cmd/depmag`,
`TestWhoAnswersANonExternalSubjectEndToEnd`,
`TestWhoAnswersANonExternalSubjectARootPathReaches`,
`TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions`,
`TestWhoMixedClassNamesThroughRun` (its `mixedlocal` subtest) and
`TestWhoAnswersAnAmbiguousNonExternalNameDirectly`; in `internal/report`,
`TestWhoAnswersANonExternalSubjectWithoutANumber` and
`TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions`. A
standard-library subject can only be a package: the standard library has no
module.

---

## Open

The items below are unresolved, and are recorded so a reader is not left
concluding they are settled. A resolution is written into
`spec/depmag_spec.md` (see *Maintenance*).

### O2 — Pilot and corpus repository selection — *partially resolved*

§14.2 requires the pilot to use the corpus target-selection protocol, and
§14.3 requires repository classes and targets to be pre-registered **before**
collection.

This is a human decision by construction: selecting repositories after seeing
results is the specific bias the protocol exists to prevent.

**Resolved — the pilot.** Five repositories covering all four §14.3 classes
are pre-registered in `docs/implementation/PILOT-REGISTRATION.md`, with
targets and selection basis fixed. The class assignments of rows 2–5 were
provisional pending a shape check that reveals no analysis result (this entry
said three; the registration's table marked four). That check is now recorded
there (2026-09-10): every class is resolved — rows 2 and 4 by the owner,
with their §14.3 A evidence now recorded in the registration's row-2 and
row-4 evidence sections — and Prometheus' target list was
corrected from two to four before any measurement.

**Still open — the confirmatory corpus.** The twenty repositories are
unchosen. §14.3's pre-registered composition constrains that set.

*The pilot's five: excluded, by a reversal.* §14.2 clause 4 requires that
"pilot repositories are excluded from the confirmatory corpus, or explicitly
declared as development-set carry-overs and reported separately"
(`spec/depmag_spec.md:2942`), and the registration recorded that choice as
undecided. *Decided by the owner 2026-09-10:* they are carry-overs, reported
separately — clause 4's second option. *Reversed by the owner 2026-09-25:*
they are excluded from the confirmatory corpus — clause 4's first option. The
first decision is kept here so that the ledger shows how it reached the
second, not only where it stands. An earlier draft of the reversal, which the
owner's ruling of 2026-09-25 itself reports, called exclusion "§14.2's second
option"; it is the first. The pilot's standing as
"Not cited as evidence" (`spec/depmag_spec.md:2934`) is §14.2's own line and
holds under either option; it does not decide between them.

*Why it changed: the owner's reason, relayed, with the records it rests on
checked here.* On 2026-09-10 the pilot's role was settled and the
confirmatory set unchosen, so carry-over with separate reporting was cheap.
Since then, in the owner's judgement, the pilot has demonstrably shaped the
tool. The records show what the pilot found. D17, the CLI's refusal of a
multi-pattern target, is recorded as "found by the pilot"
(`docs/implementation/DEFECTS.md:1173`), and the pilot's collection records
the §14.5 statistic as "not computed"
(`docs/implementation/PILOT-OBSERVATIONS.md:464`) because of it. D16 was
measured while the pilot was being registered, on a scratch tree of
Kubernetes' shape, and its record calls the run
"that candidate author's scratch run" (`docs/implementation/DEFECTS.md:1061`);
that D16 counts as the pilot shaping the tool is the owner's statement,
relayed here, not this entry's own measurement. Both defects stand as filed:
D16 ("Filed, not fixed", `docs/implementation/DEFECTS.md:1097`) and D17
("Filed, not fixed", `:1173`). The records show both found and filed, not
fixed. The owner's sentence: re-measuring what was tuned against is a
different cost than it looked when the set was hypothetical.

The two pilot records keep the decision they were written under and carry a
pointer to this reversal beside it: the registration, at
"the five are development-set carry-overs"
(`docs/implementation/PILOT-REGISTRATION.md:987`), and the observations, under
"Development-set carry-over (registration)"
(`docs/implementation/PILOT-OBSERVATIONS.md:674`).

*Decided by the owner 2026-09-25 — the selection basis, and how the twenty are
derived from it.* §14.3 says "Repositories are not selected for producing
dramatic output" (`spec/depmag_spec.md:2985`), so the basis must be independent
of anything DepMag would report. The owner's recall is not; a ranking anyone
can re-derive is. The basis is therefore **a named external ranking, applied in
list order** (superseded for the ranking only on 2026-09-26, when the owner's
verification found no such ranking re-derivable; the fifth rulings below
replace it with two pinned files and a hash draw order, and the sixth withdraw
that order as a selection order and the next-down walk, keeping the pool; of
the four things below, item 1 now reads, on this entry's reading, as the two
sources at their pinned commit SHAs, item 3 survives only as ruling 6's
substitution tie-break, and items 2 and 4 as the sixth rulings restate them),
and it fixes four things before the first name is written, so that none becomes
a judgement call at repository twelve (the second rulings, below, split the
basis into a ranking for order and a rule for classification, and move the
completeness exclusion to after registration; where the resolution exclusion is
checked is this entry's reading there, adopted by the owner in the third
rulings and kept labelled as the entry's):

1. **the ranking and its snapshot date.** Rankings move. The source and the
   date the list was taken are named, so the derivation is reproducible;
2. **the exclusions, applied in list order:** a `go.mod` present; resolves
   under the registered context; reaches `ownership_complete == true`, the
   admission criterion §14.4 states as "no confirmatory observation is
   admitted with `ownership_complete == false`"
   (`spec/depmag_spec.md:3016–3017`). *Read with the second rulings below:*
   completeness is checked per target, after registration, and its failure
   is an admission failure rather than a registration-time exclusion;
3. **an unfilled quota:** when a composition row's top-N does not fill its
   quota, the next repository down the list is taken until it does. A
   substitute chosen from memory is not auditable, and is the failure this
   basis exists to prevent. *Read with the fourth rulings below:* the two
   shape-named rows fill first, in ranking order, and the fill order is part
   of the basis. *Read with the sixth rulings below:* the fill order is a
   completeness check on the finished twenty, not an ordering, and next-down
   survives only as the substitution tie-break;
4. **the rejections are recorded, not only the survivors,** each with what it
   failed on. A repository excluded for not reaching `ownership_complete` is
   itself a finding about how common unresolved local boundaries are in the
   wild, and it is lost if only the twenty are written down. *Read with the
   second rulings below:* the exclusion falls on a target, not a repository,
   and the record is made after registration.

*The division of work, and why it is not a formality.* *Overtaken 2026-09-26 by
the sixth rulings' ruling 4, below: selection is the owner's, from the
committed pool, on the pilot's model.* The owner states the basis. A candidate
applies it and reports the twenty, each with its §14.3 class (A–D), its target
under that class's rule, its selection evidence, and whether it vendors. The
owner approves, and any adjustment the owner makes is recorded with its reason,
so a later reader can judge whether a swap was outcome-driven. Had the owner
picked the names from memory, the pre-registration would be the owner's recall,
at the one point where the specification names the failure, selection "for
producing dramatic output" (`spec/depmag_spec.md:2985`).

*One commit.* *Read with the sixth rulings below: the rule attaches to the
twenty and their evidence, not to the commit of the pool.* The basis and the
list derived from it land in one commit, before any measurement exists — the
owner's words, kept as given. A list derived from a stated basis is auditable;
a list committed after data exists cannot be distinguished from one chosen to
fit it, whatever the commit message says.

*Offline is settled and needs no new decision.* The default path stays under
§9.2's contract, and a repository that does not vendor has its module cache
primed out of band: a network step before the measured run and outside it,
recorded, because a run that silently downloaded would violate the contract
its observation claims. The pilot registered this rule, under
"Offline execution needs a primed module cache."
(`docs/implementation/PILOT-REGISTRATION.md:971`); four of its five rows
needed priming, and the measurements still ran under the default contract.
The corpus registration therefore carries a **priming column**, not a
redefinition of the registered context: per repository, does it vendor, and
if not, when was the cache primed. Those two fields, "only" them, are the
owner's; they are fewer than the pilot's pre-run fact 2 asked for, the priming
"recorded: what was run, when, and against which `GOPROXY`"
(`docs/implementation/PILOT-REGISTRATION.md:1038`), and the pilot did not
record its own: its observations settle that "the priming invocation was not
recorded" (`docs/implementation/PILOT-OBSERVATIONS.md:165–166`). Whether the
column carries the fuller record is noted for the owner, not decided here.

*What the first rulings did not name, and the second rulings of 2026-09-25 that
answered most of it, the third rulings that answered all but the verification,
and the fourth, issued after the hold, that corrected one ruling, withdrew a
premise and reserved a role amendment to the owner.* All four sets are dated
2026-09-25; the second came after the first and after the list below was first
written, and the third after the list had been answered once and its remaining
questions gathered. Each question is kept here in shortened form, so the ledger
shows what was open and how it closed, and its full text as raised is at
`c6f3830`; the answer follows it as *Ruled*. What a ruling leaves open, or what
this entry can only read into it, is marked *Still open* or *This entry's
reading*, and the open points are gathered again at the end.

- **The ranking itself, and its snapshot date.** The first ruling fixes the
  form of the basis. *Ruled 2026-09-25, in two parts:* the basis is a ranking
  for **order** plus a rule for **classification**, because §14.3's seven rows
  are functional categories and no ranking has those rows. Order comes from a
  published, re-derivable ranking of Go repositories, named with its snapshot
  date. The owner names none unverified, since naming a source one has not
  checked is the failure the earlier rulings exist to prevent, and directs
  that such a source be **verified to exist and to be re-derivable before
  anything is built on it**; if none is, that is reported and the owner rules
  the shape, because a curated list with no reproducible source is the
  improvisation this prevents. *Still open: the verification.* It needs
  network access, and in a governed candidate session "subprocess network
  access is off by default" (`GOVERNANCE.md:54`), so it has not been run. What
  is known without it is stated below, as unverified. *Ruled 2026-09-25, third
  rulings:* an archived, dated, publicly fetchable snapshot satisfies
  re-derivability, and a live star-sorted query does not: stars move, so two
  people running it get two lists and the basis stops being auditable, while
  an archived capture is fetched by URL and returns the same rows to anyone.
  Neither the owner nor a candidate can verify that one exists, there being no
  network in either session; the owner checks that. The candidate sources are
  recorded below as unverified, with what re-derivation would mean for each,
  and the record stops there. *Superseded for the ranking only, 2026-09-26:*
  the owner ran that verification and found no archived star ranking of Go
  repositories re-derivable; the archived-snapshot test is kept here, marked
  superseded, and the result and the replacement basis are recorded below.
- **How the ranking's entries map to §14.3's seven composition rows.** "Next
  down the list until it fills" needs a list per row. *Ruled 2026-09-25:*
  classification is by the repository's **own stated purpose, quoted
  verbatim** from its description or its README's first line, recorded per
  repository. Where two rows could fit, the row its own description leads with
  is taken and the alternative recorded. Never the deriver's judgement
  unquoted. *Still open:* two of the seven rows are named by shape rather than
  function, "2   libraries" and "2   multi-binary or monorepo projects"
  (`spec/depmag_spec.md:2981–2982`), and the second rulings classify rows by
  stated purpose and classes A–D by shape. Whether a repository's class feeds
  those two rows, or only its description does, is not stated. Under
  description alone, a class-B or class-D repository whose description leads
  with its function lands in its functional row, and the monorepo row fills
  only from repositories that describe themselves as one. One sentence of the
  precedence ruling bears on it, "A repository's shape decides its row, not
  its prominence"; whether its "row" is a composition row or the class table's
  is not stated, and the precedence bullet below records both readings. *Ruled
  2026-09-25, third rulings:* the class (A–D) decides which target is
  analysed; the repository's stated purpose decides the composition row for
  the five domain-named rows; and for "2   libraries" and "2   multi-binary or
  monorepo projects" (`spec/depmag_spec.md:2981–2982`) shape overrides domain:
  a library goes in the libraries row even if it is an observability library,
  and a monorepo in the monorepo row even if it is a service, because the
  quota exists to guarantee those shapes appear and could go unfilled while
  the shape is present if domain could claim them. The owner states that
  "shape decides its row" was about the class table A–D and did not say so;
  corrected here. *This entry's note, for the owner, not a question the hold
  admits:* read with "multi-binary" meaning class B, every class-B, C or D
  repository can fill only the two shape-named rows, four slots, and the five
  domain-named rows, sixteen slots, fill only from class A; at most two of the
  twenty would then have more than one target, which bears on §14.5's
  multi-target statistic, on per-target admission and on §14.4's
  monorepo-dominance clause. If "multi-binary" was meant as class D alone,
  class B follows stated purpose and the effect is smaller. Recorded, not
  decided. *Ruled 2026-09-25, fourth rulings, as an exception to the hold:*
  shape-wins was too strong as ruled. Corrected: **the shape-named rows fill
  first, in ranking order, until "2   libraries" and "2   multi-binary or
  monorepo projects" are full; after that a repository of any class takes its
  domain row by stated purpose.** The owner confirms the consequence above, in
  these words: "If every class B, C or D repository can only occupy the four
  shape slots, the sixteen domain slots fill from class A alone, and at most
  two of twenty carry more than one target." That leaves §14.5's
  target-scoping statistic with a sample of two, which is not a statistic,
  while §14.4's "Corpus statistics must prevent one monorepo from dominating
  the sample" (`spec/depmag_spec.md:3024`) assumes the opposite problem. In
  the owner's words: "§14.2 has a dominance line too, about a large repository
  skewing the rate; that is a different concern and not this one" (that line
  is "resistant to one large repository dominating",
  `spec/depmag_spec.md:2949`). *This entry's reading:* the consequence the
  owner confirms is stated for "every class B, C or D repository", which puts
  class B in a shape slot, so the alternative reading above, class D alone, is
  closed by it; the owner states no definition, and under the fill order the
  reading decides which repositories fill that row first. *The ruling,
  resuming:* what shape-wins was for survives, a libraries or monorepo quota
  not going unfilled while the shape is present, because filling those rows
  first guarantees it without draining multi-target repositories out of the
  domain rows. The fill order is recorded with the basis, since it is now
  (the sixth rulings make it a completeness check, not an ordering)
  load-bearing. The owner records this as an exception to the hold below:
  issued after "no further rulings on selection until the ranking source is
  verified", it corrects a consequence of a ruling already in the record
  rather than answering a new selection case.
- **What the `ownership_complete` exclusion may run, and when.**
  `ownership_complete` is a value DepMag reports, so applying it before
  registration means running DepMag on each candidate, and that run also
  produces the target's surface. *Ruled 2026-09-25: admission is checked
  after registration, not before.* Running DepMag to filter candidates means
  seeing co-ownership numbers while choosing, the bias §14.3 exists to
  prevent, even though checking admission is not itself measuring an outcome.
  So the twenty are registered from basis and classification alone, then
  measured. A target that cannot be admitted is an **admission failure after
  registration**, recorded with what it failed on, and replaced under the
  first ruling's next-down rule, which is already fixed. That keeps selection
  blind to results and turns the failures into the rejection record the
  first ruling asks for. *This entry's reading, not the ruling's words:* the
  twenty are registered "from basis and classification alone", and the
  basis as first ruled includes "resolves under the registered context", so
  the phrase alone does not place the resolution check. What places it, on
  this reading, is the pilot's own practice: what was checked at
  registration is what can be read from the repository without running the
  Go command or DepMag against it, a `go.mod` present, and
  `main` packages by the grep the pilot's registration used, which said of
  its own count that "Buildability needs `go list` under the effective
  context and a primed module cache, neither of which a shape check may use"
  (`docs/implementation/PILOT-REGISTRATION.md:211–212`). The pilot's
  registration states that "Nothing in this file was produced by running
  `depmag`, `go list`, `go build` or `go env` against the pilot
  repositories" (`docs/implementation/PILOT-REGISTRATION.md:30–31`), and its
  one buildability question was "confirmed with `go list` at collection
  time" (`docs/implementation/PILOT-REGISTRATION.md:319`), the confirmation
  being recorded as "Confirmed **not buildable** under `tags=[]`"
  (`docs/implementation/PILOT-OBSERVATIONS.md:212`). So, on this reading,
  the first ruling's "resolves under the registered context" is, like
  completeness, checked at collection, after registration, and a failure
  there is an admission failure; that keeps cache priming, a network step,
  out of registration too, and the pilot checked resolution the same way,
  at collection, with `go list -deps` under `GOPROXY=off`, "demonstrating
  the caches are primed for fully offline resolution under the registered
  context" (`docs/implementation/PILOT-OBSERVATIONS.md:144–145`). The ruling
  itself moves completeness only and does not mention resolution, and its
  reason, not seeing a DepMag figure, does not reach a `go list` run, which
  reports none. The same reading reaches "buildable": the precedence rule's
  "no buildable `main` at all" and §14.3 B's "all buildable `main` packages"
  (`spec/depmag_spec.md:2969`) cannot be settled by a grep, since a `main`
  whose files are all build-constrained is a `main` by grep and not
  buildable by `go list`, so the class, the target list and the row can
  differ between registration and collection; the pilot met one such case
  and wrote its amendment rule before measuring. So when resolution and
  buildability are checked was open until the third rulings, recorded at the
  end of this bullet. *Still open, and
  raised by the same ruling:* admission is per target, the next-down rule
  replaces a *repository* when a row's quota does not fill, and the first
  ruling's item 4 still speaks of "A repository
  excluded". For a class-B or class-D repository with some targets admitted
  and some not, neither ruling says whether it still fills its row, with a
  replacement taken only when none of its targets is admitted, or whether
  each failed target draws another repository. The two readings can produce
  different twenties. *Also open:* how a replacement made after measurement
  sits with the one-commit rule. The first ruling has the basis and the list
  land in one commit before any measurement exists; the second has a target
  fail admission after measurement and be replaced by the fixed next-down
  rule. This entry reads the replacement as following mechanically from the
  committed snapshot and landing in a later commit together with the failure
  that triggered it, which is what keeps it auditable; the ruling does not
  say so. *Ruled 2026-09-25, third rulings:* a failing target is dropped; a
  repository is replaced only when it contributes no admissible target,
  since the quota counts projects and one target of four failing does not
  cost a slot. The one-commit rule is not broken by a later replacement: it
  governs the registration, basis and derived list before any measurement,
  and a replacement is a post-registration event made by a rule fixed in
  advance, committed separately with its trigger recorded, auditable because
  the rule preceded the data and not because nothing happened after.
  Resolution and buildability are checked at collection: the owner adopts
  the reading above on its ground, the pilot's practice, which keeps
  registration basis-driven and makes every failure the rejection record's
  data rather than an invisible filter, and directs that it stay labelled
  as this entry's reading, adopted rather than restated as the owner's.
- **Whether the `ownership_complete` exclusion applies to a repository or to
  each of its targets.** The ranking's entries are repositories; the criterion
  is per observation, and "One observation per target"
  (`spec/depmag_spec.md:2989`); the pilot's own rule is per target too, "Any
  target whose attribution comes back incomplete is excluded and reported"
  (`docs/implementation/PILOT-REGISTRATION.md:1397–1398`). *Ruled
  2026-09-25: per target, not per repository.* A repository may contribute
  some targets and not others, and the record made after measurement says
  which.
- **Where the pilot's five are recorded when the ranking lists them.** They
  are skipped under the reversal above wherever they appear. *Ruled
  2026-09-25, third rulings:* skip each one and take the next down, and record
  the skip as a rejection with its reason, excluded by the 2026-09-25
  reversal. The rejection record is incomplete if the pilot skips are
  invisible, and how high the pilot's five rank is itself worth knowing.
- **Which context "the registered context" names for the twenty.** The only
  registered context in the records is the pilot's pre-run fact 5, registered
  "for all five rows alike" (`docs/implementation/PILOT-REGISTRATION.md:1108`),
  with go1.27.1 under `GOTOOLCHAIN=local`. *Ruled 2026-09-25: the registered
  context is the default path*, not the pilot's: host `GOOS` and `GOARCH`,
  cgo as the toolchain defaults it, no tags, module mode from the build
  context, `tests=exclude`, toolchain pinned and recorded. Which toolchain
  is pinned is not stated; under `GOTOOLCHAIN=local` it decides which
  candidates fail to resolve, whenever that is checked. The role records the
  build context "before measurement"
  (`ai-governance/roles/corpus-analyst.md:3`), and this entry reads the pin
  as fixed before the list as well, since the registered context is part of
  the basis the first ruling has land in one commit with the list. The
  registration records the values the collection machine actually has, and
  does not restate the owner's list as measured. *Ruled 2026-09-25, third
  rulings:* the toolchain is pinned at the CI matrix's current stable,
  go1.27.1 (`.github/workflows/check.yml:34`, `'1.27.1'  # current stable`),
  and the value is recorded in every observation rather than only in the
  registration. The context list was incomplete: the workspace setting is
  added, §2.2's "workspace mode" (`spec/depmag_spec.md:153`), the line after
  "overlay identity" (`:152`); D16 shows the setting matters for vendored
  repositories, §2.2 makes it part of result identity, and it is recorded per
  observation with the rest.
- **A rule for when C or D takes precedence over A and B.** The pilot's
  registration states an A-versus-B criterion only, and says of the
  precedence rule "Classifying the confirmatory twenty will need one."
  (`docs/implementation/PILOT-REGISTRATION.md:106`). *Ruled 2026-09-25, most
  specific first:* D (monorepo or workspace) over B (multiple binaries) over
  A (one primary executable); C (library) only where there is no buildable
  `main` at all. The ruling closes: "A repository's shape decides its row,
  not its prominence." *Which "row" that sentence means is not stated.* The
  owner uses the word for §14.3's composition rows ("§14.3's seven rows are
  FUNCTIONAL categories") and for the class table ("§14.3's row D"). Read as
  the class table's row, the sentence is about A–D and this bullet; read as
  a composition row, it says shape decides the composition row, which is the
  question left open under classification above, and answers it against
  description. The classification bullet's open point carries this sentence
  for that reason. *Still open:* whether tooling, test, benchmark or example
  `main` packages count as a buildable `main`. The pilot's grpc-go row was
  class C although "The root module still holds 16 `main` directories"
  (`docs/implementation/PILOT-REGISTRATION.md:394`), which the lines after
  it list as benchmark, interop and profiling tools inside the
  `library_aggregate`, and the owner then decided "class C stands"
  (`docs/implementation/PILOT-REGISTRATION.md:648`) with those mains on
  record. Read literally, "no buildable `main` at all" takes such a
  repository out of C and into B, whose target is every buildable `main`;
  where the second rulings' classification would place it was not read here.
  The pilot's rule that tooling mains do not decide the class was the
  registration author's reconstruction, "The owner did not state it as a
  rule" (`docs/implementation/PILOT-REGISTRATION.md:87`), and was written for
  A versus B only. Left to whoever derives the list, this is the judgement
  call at repository twelve that the first ruling exists to prevent. *Ruled
  2026-09-25, third rulings:* a `main` package counts for class purposes
  only if the repository's own documentation presents it as something to
  run; examples, benchmarks, test helpers and internal tooling do not.
  §14.3's row A already sets documentation as the evidence standard,
  "analyze the documented primary binary; record the evidence"
  (`spec/depmag_spec.md:2968`), and the literal reading takes grpc-go out of
  class C, which the owner calls plainly wrong about what grpc-go is. The
  "row" sentence is corrected under classification above: it was about the
  class table.
- **Under what ownership configuration completeness is evaluated.** The pilot
  protocol settles configuration "per repository before measuring"
  (`spec/depmag_spec.md:2940`), §14.3 analyses class D "with ownership
  configuration active" (`spec/depmag_spec.md:2971`), and §14.4 has an
  incomplete target "either resolved by configuration or excluded"
  (`spec/depmag_spec.md:3023–3024`). *Ruled 2026-09-25: configuration is
  permitted, disclosed, and never pooled — a reversal, recorded as one.* The
  owner reports an earlier ruling under which a repository needing a
  configuration counted as an admission failure rather than a configured pass;
  that ruling is not in this ledger and is relayed here. It is reversed
  because it deletes one of §14.4's two options and makes row D unmeasurable:
  §14.3's row D requires configuration by its class rule, and §4.7 says such
  repositories "are analyzed by shipping a reviewable ownership configuration
  alongside the analysis" (`spec/depmag_spec.md:1134`). The guard is
  reproducibility and disclosure, not prohibition, as §14.4 states: "what is
  inadmissible is an assertion nobody else can reproduce"
  (`spec/depmag_spec.md:3022–3023`). So configuration is permitted wherever
  §14.4 permits it, not only in row D; every assertion is recorded with the
  observation in §14.4's `ownership_assertions`; and a configured result is
  reported as configured and never pooled with an unconfigured one, since "Any
  result produced under an ownership assertion is not comparable to one
  produced without" (`spec/depmag_spec.md:1134`). The owner's concern
  survives, in the owner's words, as the reproducibility test, "which is the
  spec's own": an assertion must be derivable from the repository's structure
  by someone else, not invented to make a target pass. *This entry's note:*
  §14.4's own rule, for a configuration outside the analysis root, is that its
  bytes are "committed alongside the analysed repository" or archived and
  checked against a digest (`spec/depmag_spec.md:3019–3021`); that lets
  someone else re-run the analysis and is necessary, and it is not the whole
  of the owner's test, which asks that the assertion itself be derivable from
  the repository. *Still open: when a configuration may be written.* The
  ruling permits configuration and does not state a time. Two things in the
  record point to before measurement: the pilot's rule that "No row may add a
  configuration after measuring"
  (`docs/implementation/PILOT-REGISTRATION.md:1398–1399`), and the
  corpus-analyst role, which records ownership assertions "before measurement"
  (`ai-governance/roles/corpus-analyst.md:3`). Three things in the ruling
  itself point the other way or leave it open: configuration is permitted
  "wherever §14.4 permits it", and §14.4 says "resolved by configuration" of a
  target whose attribution has already come back incomplete
  (`spec/depmag_spec.md:3023–3024`); the reversal's reason is that the earlier
  ruling deleted one of §14.4's two options; and the test is worded against an
  assertion "invented to make a target pass", which presumes a configuration
  written after a result. Under the before-only reading, a configuration is
  registered with the twenty, and a target that comes back incomplete under
  its registered configuration, or with none, is an admission failure and is
  replaced, which for a target whose need was not foreseen at registration is
  the outcome of the ruling the owner reversed. Under the other, a
  configuration may be written after an incomplete result, reproducible from
  the repository's structure and disclosed, and the target re-measured as
  configured. This entry leans to the first, on the role's text; the ruling
  does not choose. *Ruled 2026-09-25, third rulings: a configuration may be
  written after measurement reveals the need.* The owner accepts the
  contradiction recorded above: before-only reproduces the exclusion the owner
  reversed. It rests on reproducibility and disclosure alone, where §14.4
  already put it (the fourth rulings, below, strike its premise and leave it
  resting there): bounded by §14.4's own test, "what is inadmissible is an
  assertion nobody else can reproduce" (`spec/depmag_spec.md:3022–3023`);
  disclosed in `ownership_assertions`; reported as configured and never
  pooled, being "not comparable to one produced without"
  (`spec/depmag_spec.md:1134`); and the record states that the need was
  discovered at collection rather than foreseen, so a reader can see which
  configurations were planned and which were responses. *Ruled 2026-09-25,
  fourth rulings: the ruling stands; its premise was decorative and is
  withdrawn.* As first issued, the ruling carried a premise about what a
  collector sees before writing a configuration, contrasting an attribution
  diagnostic with a co-ownership outcome. This entry noted against it that
  §4.8 has `surface`, when completeness is false, "still runs, still ranks the
  roots it can attribute" (`spec/depmag_spec.md:1289–1290`), so the screen
  shows retained figures beside the diagnostic. The owner agrees with that
  reading, and reports having verified it against §4.8 rather than taken it
  from this entry; that report is the owner's, relayed here, and the citation
  is checked here. The owner's ruling says the premise held for what a
  collector reads from the document and not for what the screen shows, and the
  owner's cover note calls the withdrawn premise false; *this entry's note:*
  it fails for the document too, since §8.4 puts `retained_by_root`
  (`spec/depmag_spec.md:2135–2137`) under `roots` in the same document that
  carries `ownership_complete` (`spec/depmag_spec.md:2077`). *The ruling,
  resuming:* either way the owner struck it: "it was never the guard", and
  "Reproducibility does not depend on what the collector saw." The sentence is
  gone from the ruling above and its withdrawal recorded here, so the record
  shows what changed. *Ruled 2026-09-25, fourth rulings, on the role text:*
  the corpus-analyst role records ownership assertions "before measurement"
  (`ai-governance/roles/corpus-analyst.md:3`), which this entry read as
  pointing to before-only. A ledger entry cannot amend a governance file, and
  this one does not. The owner rules that the role is the owner's to amend and
  will apply the change with the role files; what it needs to say, recorded
  here for that application, is that assertions are recorded **per measurement
  run**, so that a configuration written after a first run is recorded before
  the run it applies to.
- **Whether the fixture-only workspace shapes listed below constrain the
  twenty.** *Ruled 2026-09-25: they do not.* Fixtures pin semantics; the
  corpus measures what is in the wild. Selecting a repository because it
  exercises a fixture shape is selecting for outcome. If the twenty contain
  no workspace, that is a finding about how common workspaces are, and it
  belongs in the results rather than in the selection.
- **How a multi-target repository's per-repository rate is formed.** The
  pilot's observations record four readings and leave the choice unanswered:
  "the confirmatory registration has to fix one reading before collection"
  (`docs/implementation/PILOT-OBSERVATIONS.md:717–718`). *Ruled 2026-09-25:
  already specified, no ruling needed.* §14.2 gives the pooled rate as "Σ
  co-owned roots / Σ total roots" and the per-repository rates as "the
  individual ratios" (`spec/depmag_spec.md:2947–2948`), with the median beside
  them. A repository contributing four targets enters the pooled rate four
  times and the per-repository rates once. §14.4 adds that "Corpus statistics
  must prevent one monorepo from dominating the sample"
  (`spec/depmag_spec.md:3024`); this entry first read the median, which §14.2
  calls "resistant to one large repository dominating"
  (`spec/depmag_spec.md:2949`), as the instrument for that. The fourth
  rulings, under classification above, distinguish the two: §14.2's line is
  about a large repository skewing the rate, and §14.4's clause is a different
  concern. So the median answers §14.2's concern, and what answers §14.4's
  clause is the open collection-time point noted at the end. *This entry's
  reading of §14.2, as directed, not a ruling, and not marked open because the
  owner said it needs none:* the observations record four ways to form a
  multi-target repository's one ratio, "sum across targets", "mean of
  per-target rates" (`docs/implementation/PILOT-OBSERVATIONS.md:608–609`) and
  two over distinct root modules, every one of which enters the repository
  once, so the owner's "once" does not choose among them. Read where the owner
  points, §14.2 gives the pooled rate as a ratio of sums and the
  per-repository rates as "the individual ratios", and the one ratio of a
  repository formed the same way as the pooled one, over the sums of its
  targets' roots, is what "sum across targets" is. That is the reading the
  observations used; they recorded the choice as "the owner's decision"
  (`docs/implementation/PILOT-OBSERVATIONS.md:617`), and the owner has now
  said §14.2 decides it. If the owner reads §14.2 otherwise, this is the
  sentence to correct.

*The ranking source, unverified.* *Overtaken 2026-09-26:* the owner ran the
verification, and its result is recorded below; this paragraph stands as what
was known before it. Nothing below was fetched or checked when this paragraph
was written, on 2026-09-25; each is what a candidate source is understood to
be, stated so the verification has a list to start from and so that no name is
taken as chosen. Everything in this paragraph is this entry's, not a ruling,
except the standard for an archived capture, which is the third ruling's. A
star-ordered GitHub search over Go repositories is re-derivable as a query but
not as a result: the search serves current counts, so a later derivation
returns a different list. An archived, dated capture of such a list, fetchable
by URL, is what the third ruling accepts as re-derivable; whether one exists
for Go repositories is what the owner verifies. A per-star timestamp that the
platform's API is understood to expose would let a past count be approximated,
and a historical archive of platform events would let it be re-derived, each at
a cost in tooling; neither is itself an archived capture fetched by URL, so
whether either meets the third ruling's standard is not decided here, and
neither was checked. A curated list, an "awesome" list among them, has a
reproducible source when kept in version control but is not a ranking, so it
does not give the order the ruling asks for.

*Still open after the third rulings.* Before registration, one thing: whether
an archived, dated, publicly fetchable snapshot of a ranking of Go repositories
exists. The owner verifies it; neither session has network. Everything else
above is ruled, is labelled as this entry's reading and adopted by the owner,
or is an explanatory note labelled as the entry's that asks nothing, except two
readings labelled the entry's that stand for correction if wrong: the reading
of §14.2's multi-target rate, since the owner said §14.2 decides it, and the
reading under classification that "multi-binary" means class B, which under the
fill order decides which repositories fill that row first and rests on the
owner's stated consequence rather than a stated definition. Two collection-time
points, neither a bar to registration, stay noted where they are: the priming
column's fuller record, and what answers §14.4's "Corpus statistics must
prevent one monorepo from dominating the sample" (`spec/depmag_spec.md:3024`),
which the fourth rulings distinguish from the concern the median answers. The
note on the configuration ruling's premise is closed by the fourth rulings,
which withdrew the premise. The corpus-analyst role's "before measurement", as
it bears on ownership assertions, awaits the owner's amendment to per
measurement run, a governance change outside this ledger. If no archived
snapshot exists, whether a per-star timestamp or an event archive meets the
standard instead is part of the shape the owner then rules. *Answered
2026-09-26:* no such snapshot is re-derivable; the owner's verification and its
result are recorded below.

*Hold, by the owner's direction of 2026-09-25.* No further rulings on selection
until the ranking source is verified to exist. In the owner's words: eighteen
rulings have been issued about how to select twenty repositories and none is
named, because the whole procedure rests on one unverified input; if no
re-derivable ranking exists, "ruling 1" says the basis needs a different shape
and most of what sits on it is moot. The owner's "ruling 1" is the ranking
ruling, the second rulings' first, which reserves the shape to the owner; that
gloss is this entry's. The structural finding the owner promoted out of D21's
backlog, that a record cannot be corrected without moving the citations into
it, is filed as D35 in `docs/implementation/DEFECTS.md`; the owner ranks it
above everything else in the third rulings, and calls it the most durable thing
produced in this stretch. *The hold stands after the fourth rulings.* Three
rulings were issued after it. The first, the fill-order correction under
classification above, the owner records as an exception: it corrects a
consequence of a ruling already in the record rather than answering a new
selection case, and the owner directs that this be said, or the next hold means
nothing. The second withdraws a premise and the third concerns a role file;
that neither is a selection case is this entry's reading, since the owner named
only the first as an exception. In the owner's words: "Nothing further on the
corpus until I report back on the ranking source." *Lifted 2026-09-26* by the
owner's verification, recorded below, the source having been checked and found
wanting.

*The verification, run by the owner outside any session, 2026-09-26.* What
follows is the owner's own report of a check the owner ran; this entry
relays it and re-fetched nothing, having no network. The third rulings held
that an archived, dated, publicly fetchable snapshot satisfies
re-derivability and a live star-sorted query does not, and left the
verification to the owner. A capture exists:
`web.archive.org/web/20251224180731/https://github.com/search?o=desc&q=language%3Ago&s=stars&type=Repositories`,
dated 24 December 2025, one of seven captures spanning 14 February 2015 to
24 December 2025; it is fetchable and it renders. It is not the ranking. The
page states "Sort by: Most stars" and "More than 1M results", and its first
five rows are wallix/awless (5k), m3db/m3 (4.9k), monitoror/monitoror
(4.4k), AlecAivazis/survey (4.1k) and greycodee/wechat-backup (3.4k). A
most-stars ordering of Go repositories that opens at 5k has not captured the
ranking; kubernetes/kubernetes alone is an order of magnitude above that
row. The archive captured a degraded render of a JavaScript-built page, and
the six older captures are no more trustworthy. **Result: no archived star
ranking of Go repositories is re-derivable.** This is the verification the
first and third rulings called for. The hold on selection rulings is lifted
by this section, the source having been checked and found wanting.

*Ruled 2026-09-26, fifth rulings: the replacement basis.* *Withdrawn in part
the same day by the sixth rulings, below, on this entry's report of the
derivation, for this reason, the owner's sentence quoted and the cost as ruling
2 states it: "The machinery was bought to stop the owner selecting from memory,
and it costs more than the bias it prevents", the cost being a pool of 3818
repositories neither all Go nor all software and a clone per candidate to walk
it.* Withdrawn: the walk, which is (d)'s order used as a selection order, (e)'s
binding of rows to a source file and its "next down the list" substitution, and
(g)'s application of the exclusions in hash order along that walk. Surviving:
(a) and (b), the pinned files as the pool; (c) as amended by ruling 7's answers
(3)–(7) below, since read as written it keeps `https` only and gives a pool of
3818 rather than the committed 3822; (d) as the definition of the committed
order and, by ruling 6, the substitution tie-break; (f), twenty; (h), the files
committed. Of (g)'s three exclusions: the pilot-five exclusion stands by ruling
4; the `go.mod` check is the owner's at selection by ruling 4 and answer (11),
with its content fixed by answer (2), and the revision is a value the owner
records, not an exclusion; that the `go.mod` check and the revision are no
longer applied as exclusions in hash order is this entry's reading of rulings 2
and 4 together. The third, "already taken for another row", has no fate in the
sixth rulings, and ruling 6's substitution, itself a walk in hash order, meets
it again: whether a candidate already registered in another row is skipped or
moved is not stated, and is recorded as unruled at ruling 6 below. (g)'s
closing sentence, that resolution, buildability and `ownership_complete` are
checked at collection, stands and is restated by ruling 6; (h)'s "the single
commit" now means the pool commit of ruling 3, which is not the commit the
one-commit rule governs. Kept here as ruled, marked, not deleted.

- **(a) Order no longer comes from a ranking.** Two files, pinned at commit
  SHAs, supply the candidate pool; a content hash supplies the order.
- **(b) The sources.** `cncf/landscape`, file `landscape.yml`, and
  `avelino/awesome-go`, file `README.md`, each at a recorded full
  40-character commit SHA. Both are git repositories, and a commit SHA
  returns byte-identical content to anyone, which the owner calls stronger
  re-derivability than the archived capture the third rulings accepted in
  principle. The owner inspected both: `landscape.yml` nests `landscape:`,
  `- category:` with `name:`, `subcategories:`, `- subcategory:` with
  `name:`, `items:`, `- item:` with `name:` and `repo_url:`; awesome-go's
  README carries `## Heading` sections whose entries are
  `- [name](url) - description` bullets.
- **(c) Extraction.** From `landscape.yml`, every `repo_url`. From
  awesome-go, the first link of every bullet under a `##` or `###` heading.
  Keep only `https://github.com/<owner>/<repo>` forms; other hosts are out
  of scope, recorded as out of scope and not as failures. Normalise each to
  `owner/repo`: lowercased, scheme and host stripped, trailing `/` or `.git`
  stripped, any path below `<owner>/<repo>` truncated (awesome-go carries
  `.../tree/main/pkg/machine` forms). A repository appearing more than once,
  within a file or across both, is one candidate.
- **(d) Order.** Ascending by the lowercase hexadecimal SHA-256 of the
  normalised `owner/repo` string with no trailing newline, reproduced by
  `printf '%s' 'owner/repo' | shasum -a 256`. Deterministic, recomputable by
  anyone holding the pinned files, independent of prominence and of
  alphabet. It is not a ranking and is not to be presented as one: it is a
  fixed draw order, chosen over the files' own order because both files are
  alphabetical within their sections, which would select a corpus by first
  letter.
- **(e) Which file feeds which composition row.** §14.3's rows are "3–4
  services / APIs", "3–4 CLI tools", "3–4 controller / operator projects", "2
  observability projects", "2   cloud / infrastructure agents", "2
  libraries" and "2   multi-binary or monorepo projects"
  (`spec/depmag_spec.md:2976–2982`). Neither file can fill all seven (the
  owner's claim, unmeasured, inside a clause the sixth rulings withdrew).
  Bound, so that no row's source becomes a judgement call at repository
  twelve: from `cncf/landscape`, controller / operator, observability, cloud /
  infrastructure agents, and multi-binary or monorepo; from
  `avelino/awesome-go`, services / APIs, CLI tools, and libraries. "Next down
  the list" means next down that row's bound source, in hash order.
- **(f) Corpus size.** The composition's ranges sum to seventeen at the low
  end and twenty at the high end, and O2 has said twenty throughout. Fixed
  at twenty, which takes every 3–4 row to four. The owner records this as a
  decision, not arithmetic: the specification permits seventeen.
- **(g) Registration-time exclusions**, applied in hash order and each
  recorded with its reason: no `go.mod` at the repository's registered
  revision; the repository is one of the pilot's five, excluded by the
  2026-09-25 reversal; or it is already taken for another row. Each
  repository is registered at a full 40-character commit SHA of its own,
  recorded, and that revision is the one analysed. Resolution, buildability
  and `ownership_complete` stay where the second and third rulings put
  them: checked at collection, a failure there an admission failure after
  registration and not a registration-time exclusion.
- **(h) The pinned files are committed.** §14.4 admits an external input
  "only once those bytes are committed alongside the analysed repository,
  or archived with the observation and verified against the recorded
  digest" (`spec/depmag_spec.md:3019–3021`); the owner cites that sentence
  for the precedent it sets, not as authority over list files, since it
  governs ownership configuration, and directs that the distinction be
  recorded. The owner placed the files, untracked, at
  `docs/implementation/corpus-basis/cncf-landscape/landscape.yml` and
  `docs/implementation/corpus-basis/awesome-go/README.md`, with upstream
  repository, upstream commit SHA and SHA-256 digest in
  `docs/implementation/corpus-basis/PINS.txt`, to be staged inside the
  single commit; the filename is the owner's convenience and may be folded
  into the registration document, so long as repository, SHA and digest end
  up recorded beside the bytes. A candidate session has no network, so
  every digest recorded is verified against the bytes present and the
  derivation proceeds from those alone; a disagreeing digest stops the work.
  Do not fetch.

*What stands unchanged, 2026-09-26, as the fifth rulings stated it.* *Read with
the sixth rulings below, which withdrew the source binding and the walk and
made fill-first a completeness check; the one-commit rule attaches to the
twenty and their evidence, not to the pool commit.* The second rulings'
classification stands in full: a row is assigned by the repository's own stated
purpose, quoted verbatim from its description or its README's first line, never
the deriver's judgement unquoted, with the alternative recorded where two rows
could fit; the source binding in (e) decides which pool a row draws from and
does not classify; the class table A–D still decides which target is analysed.
The fourth rulings' fill order stands: the two shape-named rows fill first, in
order, now meaning hash order within each bound source, and after that a
repository of any class takes its domain row by stated purpose. The first
rulings' rejection record stands, and so does the one-commit rule: basis and
derived list land together, before any measurement exists. Superseded, for the
ranking only, and marked so above rather than deleted: the first rulings' "a
named external ranking, applied in list order" and the third rulings'
archived-snapshot test. Everything else in the first and third rulings
survives.

*The derivation, 2026-09-26: what was done from the files alone, and where
it stops.* Both pinned files are present as the owner placed them, and their
digests were verified against the pins with `shasum -a 256` before anything
was derived:

```text
cncf/landscape      landscape.yml
  upstream  97b2e16fdf4147166df9427299998a83991b0958
  sha256    23b2b56cf6cb60d48b7f0923a527ebd9aac1e3418d30ce593ff7739cc8483e9b
avelino/awesome-go  README.md
  upstream  c864898e99a92346012f5d7600c13bbb824e832e
  sha256    5c9265b4dc59bc5f2fed5d8491ce8a3df4a1a24eaa172ec2a79acddc52158da7
```

Both match. The upstream commit SHAs are the owner's record in `PINS.txt`
and cannot be checked without network; the digests are checked here. Rules
(c) and (d) are written as `scripts/derive-corpus.sh`, which as it then stood
carried the two digests (the committed script reads them from `PINS.txt`)
and refuses to run on a file that does not match, and it was run
against the pinned files. Measured, from its output:

```text
URLs extracted                     4330   landscape 1057 repo_url values
                                          (1000 under items, 57 under
                                          additional_repos); awesome-go 3273
                                          first links of bullets
out of scope, each with its reason  426   151 in-page anchors (the table of
                                          contents); 269 not https://github.com
                                          (5 of them http://github.com); 6 with
                                          no repository segment
(source, repository) pairs         3869   landscape 1020, awesome-go 2849
distinct repositories              3818   51 of them in both files
```

The six with no repository segment are `github.com/OpenSDN-io`,
`github.com/CoHDI`, `github.com/tensorflow` and `github.com/opea-project`
from the landscape, and `github.com/go-openapi` and
`github.com/trending?l=go` from awesome-go. One hash was reproduced by hand
as (d) prescribes: `printf '%s' 'openfga/openfga' | shasum -a 256` opens
`00369c501ffc95ad`, and `openfga/openfga` is first in the landscape pool.
The pools, in hash order, open: landscape, `openfga/openfga`,
`infracost/infracost`, `apache/yunikorn-core`, `dart-lang/sdk`,
`pytorch/pytorch`; awesome-go, `rsjethani/secret`, `valyala/fastjson`,
`puerkitobio/goquery`, `mitchellh/packer`, `openfga/openfga`. The pilot's
five sit at landscape 50 and awesome-go 198 (`prometheus/prometheus`),
landscape 135 (`hashicorp/consul`), landscape 657 and awesome-go 1913
(`kubernetes/kubernetes`), awesome-go 1346 (`grpc/grpc-go`); `cli/cli` is in
neither file. Placing them is the one step of the walk the files support.

**Where it stops.** *Overtaken 2026-09-26: the sixth rulings withdrew the walk,
and the pool commit below carries the files this paragraph left untracked.*
Every further step of the walk, for every row, needs the repository itself and
not the pinned files: its stated purpose, quoted from its description or its
README's first line, for the row; its class A–D, for the target; its revision,
a full commit SHA of its own; and whether `go.mod` is present at that revision.
None of that is in the two files, this session has no network, and the ruling
says do not fetch. So no repository is registered, no name is derived, and the
one-commit rule keeps the pinned files, `PINS.txt`, the script and the list for
one later commit made where the repositories can be read. The three files the
owner placed and the script stay untracked in the worktree. Nothing of the
basis is committed here.

*Where the basis leaks: every point at which applying it needed a judgement
the rulings do not fix.* Each names what was met, and where the derivation
had to choose, the choice made and labelled as this entry's.

1. **The stated purpose is not in the pinned files.** Classification quotes
   the repository's own description or README first line. The landscape
   carries 1120 `description:` fields and most awesome-go bullets a
   dash-description, but both are the curators' words, not the repository's.
   Whether either may stand in is not ruled, and this entry did not let it.
   Without it no row can be assigned.
2. **The registered revision.** (g) registers each repository at a commit
   SHA of its own and checks `go.mod` there, but does not say which
   revision: the default branch's head at registration time, a release, or
   something else. The landscape carries nine `branch:` fields, eight on
   items and one on an `additional_repos` entry, which the rule does not
   mention. Both need the repository.
3. **Where `go.mod` must be.** (g) excludes a repository with no `go.mod`
   at its revision, and does not say whether a root `go.mod` is meant or
   one anywhere in the tree. The pilot's shape check counted them anywhere
   outside `vendor/`, `find . -name go.mod`
   (`docs/implementation/PILOT-REGISTRATION.md:190`).
   The two readings differ, by inference and not measured here, for a
   polyglot repository whose Go module sits in a subdirectory and for a
   workspace-rooted repository with `go.work` at the root and modules below
   it, which is class D's shape.
4. **`additional_repos`.** Fifteen landscape items carry an
   `additional_repos:` list, 57 further `- repo_url:` lines and 56 distinct
   repositories. Rule (c) says every `repo_url`; the owner's description of
   the file in (b) names only the one under each item. The script takes
   them, as the rule is written; this entry's reading. It moves the
   landscape pool: `prometheus/prometheus` 48 to 50, `hashicorp/consul` 126
   to 135, `kubernetes/kubernetes` 617 to 657, and puts nine of them in the
   first 130, `nats-io/jetstream-gh-action` at 18 among them. Without them
   the counts above read 4273, 3813, 3763 and 50.
5. **Bullets under `####` headings.** awesome-go has two, "Actual
   middlewares" and "Libraries for creating HTTP middlewares", with 23
   bullets beneath them, 12 and 11. The rule says a bullet under a `##` or
   `###` heading; these are also under a `###` ancestor. The script takes
   them, as under the nearest `##` or `###` above. This entry's reading.
6. **The table of contents.** Under `## Contents`, 151 bullets, 149 of them
   indented and two top-level, link to in-page anchors. The rule says every
   bullet under a `##` heading, so the script extracts them and records each
   out of scope as an in-page anchor; they yield no candidate. Whether the
   rule meant to reach the table of contents is not stated. Only two other
   bullets in the file are indented, `wisp-trading/wisp` and
   `North-web-dev/impersonate-http`, and both read as mis-indented entries
   rather than nested ones; the script takes them. This entry's reading in
   both cases.
7. **`http://github.com` links.** Five awesome-go bullets link with `http`,
   for example `cloudquery/cloudquery` and `bobg/hashsplit`. The rule keeps
   `https://github.com/<owner>/<repo>` forms only, so the script as it then
   stood recorded them out of scope, and none of the five reaches a pool
   through another link, so the rule dropped all five entirely. Probably not
   intended, and not this entry's to fix. *Answered by the sixth rulings,
   (5):* included; the committed script keeps them.
8. **Non-repository GitHub paths.** `github.com/marketplace/actions/...`
   normalises, by the rule as written, to `marketplace/actions`, which is
   not a repository; it stands at awesome-go position 1655. Owner-only
   URLs, five of them, and `github.com/trending?l=go` have no repository
   segment; the rule names no treatment, and the script records them out of
   scope with that reason. This entry's reading, in both cases. The script
   also strips a query string or anchor before splitting the path, which on
   these bytes changes nothing.
9. **Document links truncate to their repository.** A style-guide link into
   `hyperledger/fabric` and a wiki link into `golang/go`, under Style Guides
   and Websites, normalise by (c) to those repositories and enter the pool
   as candidates, at awesome-go 2461 and 1590 in the run this list
   describes, 2464 and 1591 in the committed pool. The rule decides this
   mechanically; it may not be intended.
10. **Renamed repositories.** `mitchellh/packer` (awesome-go 4) and
    `hashicorp/packer` (landscape 54) are, by inference from the names and
    not checked here, one repository under two names, and the "appearing
    more than once ... is one candidate" rule cannot see that without the
    network. Other such pairs are not detectable here.
11. **The landscape pool is not, as understood here, a pool of Go
    repositories.** `dart-lang/sdk`
    and `pytorch/pytorch` sit at positions 4 and 5. By inference, only the
    `go.mod` exclusion removes them, and it needs the repository, so the
    landscape walk will be long and cannot begin here. An operational note
    rather than a gap.
12. **The awesome-go pool is not a pool of software.** Its sections include
    Conferences, E-Books, Gophers, Meetups, Style Guides and Websites.
    awesome-go's curators describe the entry at position 8,
    `lukasz-madon/awesome-remote-job`, as a "Curated list of awesome remote
    jobs"; its own description was not read here. If that is what it is, it
    fits no row by any stated purpose. What happens to a candidate whose
    stated purpose fits none of its source's bound rows is not stated:
    skipped, or something else. The same question arises, by inference,
    for a landscape repository whose stated purpose leads with a row bound
    to awesome-go, and a third case sits beside it: a repository whose
    leading row is bound to the other source while its recorded alternative
    is bound to its own. Whether the alternative may then be taken is not
    stated, and the two answers give different twenties.
13. **A candidate whose only row is full.** Under fill order a candidate
    whose stated purpose fits one row, already full, is presumably passed
    over; the ruling does not say so.
14. **A candidate in both pools, drawn from one.** The 51 repositories in both
    files are one candidate each by (c). Drawn from one pool for a row, the
    same repository recurs in the other pool; (g)'s "already taken for another
    row" covered it while the walk stood. Not a gap then; noted because the
    script keeps both pool entries so the skip is visible. *After the sixth
    rulings:* the walk is withdrawn and the clause has no stated fate, and
    ruling 6's substitution meets the same case; see ruling 6 below, where the
    eighth rulings settle both: a recorded origin pool, and skip, never move.
15. **Replacement under fill-first.** When a shape-row repository fails
    admission at collection, the next repository of that shape in hash order
    may already sit in a domain row. Nothing says whether it moves. Raised by
    a reviewer of the fourth rulings' entry and reported to the owner then;
    recorded in the ledger here for the first time. *Ruled 2026-09-26, eighth
    rulings, at ruling 6 below: skip, never move.*
16. **The `go.mod` exclusion is a network step.** (g) puts it at
    registration, before the list, but a candidate session cannot perform
    it. Either the owner walks the pools with the repositories to hand, or a
    session is given them, as the pilot was given clones.
17. **The upstream commit SHAs in `PINS.txt`** can be checked only by
    fetching. The digests are checked; the SHAs are the owner's record,
    relayed.
18. **Case.** The hash is of the lowercased name, as ruled, so a
    repository's display casing never enters the order. GitHub is understood
    to treat names case-insensitively, not checked here, so this should lose
    nothing. Not a gap.

*The sixth rulings, owner, 2026-09-26, answering this entry's report at
`2f1688f`; and the seventh, the same day, three amendments to a draft of the
sixth.* The seventh reached this ledger before the sixth did, and the sixth as
received already carries the seventh's amendments; both are recorded here,
the seventh's marked where they fall. A reviewer, the owner reports, verified
the report's citations, digests and figures before the sixth were written,
and the owner marks the findings adopted from it as the reviewer's.

1. **The report is accepted, and it changes the basis.** Stopping at the hash
   order was correct: every step past it needs the repositories, and the
   session had neither network nor clones; going further would have meant
   inventing the parts the fifth rulings left open. The leak list is the
   deliverable the owner asked for, and it showed that the derivation cannot
   be completed by a governed session at a proportionate cost and that eleven
   of its steps are unruled. The owner directs that the rulings below be
   recorded as caused by that report: ruling 2 by the pool figures under *The
   derivation* and by the eleven leaks of the report, which ruling 7 below
   maps onto the ledger's longer numbering; ruling 3's pool digests by a
   reviewer's finding on the report; ruling 5 by items 12 and 13 above; ruling
   6 by item 15; ruling 7 by each leak it answers.
2. **Withdrawn: the derivation.** The fifth rulings' walk, hash order as a
   selection order, next-down substitution and rows bound to a source file, is
   withdrawn. Its cost, on the report's figures: a pool of 3818 repositories
   that are "neither all Go nor all software", and a walk requiring a clone
   per candidate to read stated purpose, class, revision and `go.mod`. In the
   owner's words: "The machinery was bought to stop the owner selecting from
   memory, and it costs more than the bias it prevents." The fifth rulings
   stay in the ledger marked withdrawn with this reason. The withdrawal is the
   owner's, on this entry's evidence, and is recorded as the owner's rather
   than as a correction this entry proposed. *Struck from a draft of this
   ruling, by the seventh rulings:* the draft gave, among the reasons, that
   awesome-go is a library list and cannot fill "3–4 services / APIs" while
   the landscape pool fills it easily. The owner strikes it as the owner's own
   reading rather than a measurement, the same shape struck from the previous
   set for the same reason, and here also contradicted by the pinned bytes,
   which carry the heading "## Server Applications"
   (`docs/implementation/corpus-basis/awesome-go/README.md:2568`), in the
   owner's words "the services and APIs row itself". Recorded as struck and
   wrong, not merely unmeasured; the owner never counted awesome-go's service
   entries. What the withdrawal rests on, unchanged and sufficient, is the
   cost above and the unruled steps.
3. **Kept, and promoted: the pinned files as the admissible pool.** A
   repository enters the confirmatory corpus only if it appears in one of
   the two pinned files. That is the constraint carrying the anti-bias
   weight: §14.3's "Repositories are not selected for producing dramatic
   output" (`spec/depmag_spec.md:2985`) forbids selecting for an output, and
   a pool fixed by two curated lists the owner did not write, pinned at
   commit SHAs, bounds the owner's recall to names someone else chose. The
   pool is permissive by design: membership is not an endorsement and
   carries no claim that an entry is Go, is software, or is suitable. **In
   one commit:** the two pinned source files, `PINS.txt`,
   `scripts/derive-corpus.sh`, and the two ordered pools, one file per
   source, hash order, one normalised `owner/repo` per line. The pool files
   did not exist when the ruling was written, so the commit requires one run
   of the script, and that run is the provenance of data the project then
   treats as fixed; its order is fixed so the record cannot be assembled out
   of sequence: (i) verify both source digests against `PINS.txt`, and if
   either disagrees stop, report it and run nothing; (ii) run the script
   once; (iii) write the two pool files; (iv) digest them; (v) append the
   two pool digests and the platform to `PINS.txt`; (vi) commit sources,
   script, pools and `PINS.txt` together. *The pool digests at (v) are a
   reviewer's finding, adopted by the sixth rulings and the seventh's first
   amendment:* the pool is now the whole anti-bias mechanism, its contents
   come from a script tested on these bytes with macOS awk and sed only, and
   a script that silently dropped a section would narrow the pool, bind the
   owner's recall to a smaller list than the record claims, and leave
   nothing to detect it; pinning the pool's own bytes makes that checkable
   by anyone, with no test target. The platform is recorded with them,
   `sw_vers -productVersion` for the version and the awk and sed named as
   the ones macOS ships, since neither reports a version the way GNU's do.
   Two sentences stand beside the digests, in `PINS.txt` and here, so a
   later reader draws the right conclusion from a mismatch: the committed
   pool files are authoritative and selection reads them, the script being
   their provenance and not the source of truth; and BSD and GNU awk and sed
   can differ on identical input, so a digest that fails to reproduce on
   another platform is evidence of platform divergence, not of tampering,
   which is why the platform is recorded at all. Under those two sentences
   the script needs no test under `make check`, and that is why it has none.
   This commit closes the report's last residual risk, the ledger naming
   files no commit carried. It is not the commit the one-commit rule
   governs: that rule attaches to the twenty and their evidence, which do not
   exist yet and are the owner's to produce.
4. **Selection is the owner's, on the pilot's model.** The pilot's five were
   owner-selected and pre-registered, and that stood. The twenty are selected
   the same way, from the pool, and recorded per repository before any
   measurement exists: the name; the full 40-character commit SHA analysed;
   the §14.3 class A–D; the target under that class's rule; the composition
   row; the repository's own stated purpose quoted verbatim; where its
   `go.mod` sits; whether it vendors; and one sentence on why it and not
   another for that row. The fifth rulings' classification form survives
   intact and is now applied by the owner: the quote is the repository's
   own, never the deriver's judgement unquoted, with the alternative recorded
   where two rows could fit. Four of the pilot's five sit in the pools and
   are excluded from selection by the 2026-09-25 reversal; `cli/cli` is in
   neither file and needs no exclusion.
5. **Withdrawn: the source binding.** Any composition row may be filled from
   either file. The binding existed only to keep the next-down walk from
   becoming a judgement call, and there is no walk; that is the whole
   reason, and no claim about what either list contains is offered or
   needed. The fifth rulings' shape-first rule survives as a completeness
   check on the finished twenty, that the two shape-named rows are filled
   and were not left short while the shape was present in the pool, not as
   an ordering.
6. **Kept: hash order, as the substitution tie-break only.** When a registered
   target fails admission at collection, its replacement is the next
   repository in the committed hash order, in the same pool file, whose stated
   purpose or shape supports the same row. *Unruled, found in review:* 51
   repositories are in both pool files, `etcd-io/etcd`, `caddyserver/caddy`
   and `jaegertracing/jaeger` among them, and ruling 4's per-repository record
   has no field for the pool a repository was drawn from; for one of those 51,
   "the same pool file" names two different walks, and which is meant is not
   stated. *Also unruled, found in review:* the next repository in hash order
   whose stated purpose or shape supports the row may already be registered in
   another row; whether it is skipped or moved is not stated, and moving it
   leaves the other row short with no rule to refill it. Nor is it stated what
   happens when no later entry in the same file supports the row. The fifth
   rulings' "already taken for another row" covered this while the walk stood
   and has no stated fate now. The third rulings' rule that a failing target
   is dropped and a repository replaced only when it contributes no admissible
   target is not withdrawn, and this ruling is read with it. *The ruling,
   resuming:* admission failures stay where the second and third rulings put
   them: checked at collection, recorded with what they failed on, after
   registration. This is the one place, the owner says, where the fifth
   rulings were right that improvisation had to be prevented, because a
   substitution happens after results exist. *Ruled 2026-09-26, eighth
   rulings, owner, answering the report at `480c8fd` and closing both points
   above.* (1) **The origin pool is recorded per repository.** Every
   registered repository records exactly one pool file as its origin, and "the
   same pool file" means that recorded origin. For the 51 repositories in both
   pools the owner names one origin at registration and records that the
   repository appears in both; the choice is free, because pool membership is
   identical either way, and it must still be recorded, because the origin
   fixes the substitution path, and fixing it at registration, before any
   result exists, is the point: an origin decided at substitution would be a
   selection decision made with data on the table. The origin is bookkeeping
   about the draw, not a property of the repository, and the record is to say
   so, so that a landscape origin is never read as a claim about what the
   repository is. (2) **Skip, never move.** A next candidate already
   registered in another row is unavailable: skip it and continue. A
   registered repository is never moved between rows, because each row was
   fixed before results existed, moving one out of a filled row after
   collection re-opens that row's selection with results visible and leaves it
   short with no refill rule, while skipping disturbs nothing registered and
   costs only a longer walk. (3) **When the origin file runs out, the ladder
   is fixed.** The walk is a cycle over the origin file's hash order: it
   begins at the position after the failed repository's own and ends when it
   returns there, skipping every entry already registered and every entry
   whose stated purpose or shape does not support the row; wrapping is
   deliberate, since entries passed over earlier were passed over only because
   nothing needed them. If the full cycle yields nothing, the walk continues
   into the other pool file from the top of its hash order under the same two
   skips; the origin file is tried first only to make "next" one determinate
   entry, not because the row belongs to it. If both files are exhausted the
   row cannot be filled from the pool: that is a finding about the pool, not a
   licence to look outside it; the corpus is registered short in that row, and
   the record states the row, the count reached and that both cycles were
   exhausted, a reported failure to meet §14.3's composition and never a
   silent outcome, said explicitly if the short row is one of the two
   shape-named rows, since ruling 5's completeness check is what that quota
   exists for. Nothing in this ladder may be entered before both cycles are
   actually walked, so that "the pool was exhausted" cannot stand as an
   assertion in place of a walk. (4) **The two pool counts reconciled.** The
   owner relays a reviewer's breakdown of 3818 to 3822 and directs that it be
   confirmed, not accepted: plus five, the `http://` links admitted by ruling
   7's answer (5); minus one, `marketplace/actions`, in the pool at position
   1655 under the old rule and out of scope under the reserved-path rule; net
   plus four. *Confirmed here against the committed bytes, without re-running
   the pools:* each of `bobg/hashsplit`, `boot-go/boot`,
   `cloudquery/cloudquery`, `gkampitakis/go-snaps` and `rueian/rueidis` has
   zero `https://github.com` occurrences in the two pinned files (`grep -ic`),
   one `http://` occurrence in awesome-go's README, and one line in the
   committed awesome-go pool, at 2289, 1535, 1989, 2480 and 2017;
   `marketplace/actions` is absent from both committed pools; awesome-go's
   README links to `github.com/marketplace/` three times, and one of the three
   is a bullet's first link, the only extracted URL that normalised to it; its
   old position is recorded in the leak list's item 8 above and follows from
   the committed bytes alone: 1655 entries of the committed awesome-go pool
   hash below `marketplace/actions`, `boot-go/boot`, admitted since, among
   them, so under the old rule it stood 1655th; and 1020 plus 2853 is 3873,
   less the 51 in both files is 3822, the committed pools' `sort -u` count, so
   3818 plus four is 3822. That nothing else changed rests on more than the
   count: the pinned files hold exactly five `http://github.com` occurrences,
   all in the README and each a bullet's first link, and the only first links
   whose first path segment is a reserved name are the `marketplace` one and
   `trending?l=go`, which had no repository segment under either rule; and
   `comm` between the earlier run's retained awesome-go output and the
   committed pool shows exactly the five added and the one removed, with the
   landscape pool byte-identical. All three parts hold. The owner withdraws an
   earlier framing under which a shortfall would have been a script defect,
   which supposed an `http://` link collapsing onto an existing entry; none
   does, and no defect is reported.
7. **The eleven leaks of the report, answered**, in the report's numbering,
   with the ledger's items in brackets. (1) [1] Curator descriptions may not
   stand in for stated purpose; the owner reads the repository. (2) [2, 3] The
   registered revision is the default branch's HEAD at registration, recorded
   as a full SHA; a `go.mod` anywhere outside `vendor/` counts, following the
   pilot's practice; a root `go.work` is class D evidence and never a `go.mod`
   substitute. (3) [4] `additional_repos` are included; a wider pool bounds
   recall no less than a narrow one. (4) [5, 6] Table-of-contents anchors are
   out, naming no repository; `####` bullets and the two mis-indented bullets
   are in, kept labelled (this entry's note: the labels are the ledger's items
   5 and 6, which name the headings and the two bullets, since the pool files
   carry names only). (5) [7] The five `http://` links are included,
   normalised to the same `owner/repo`; dropping them was an artefact of the
   literal rule. (6) [8] `marketplace/actions`, the owner-only URLs and
   `trending?l=go` are out of scope; the entry's reading is now the ruling.
   (7) [9] A document link that truncates to a repository leaves that
   repository in the pool, harmlessly. (8) [10] A renamed repository is one
   repository, registered under the name its current default branch answers
   to; the owner resolves it at selection, with network. (9) [11, 12] Non-Go
   and non-software entries sit in the pool and are never selected; no rule is
   needed once the walk is gone. (10) [13, 15] Answered by rulings 5 and 6: no
   row can be blocked by another, and replacement follows ruling 6 (this
   entry's note: ruling 6 as first issued did not say whether a candidate
   already registered in another row is skipped or moved; the eighth rulings
   at ruling 6 say skip, never move, and item 15 is now answered in full). (11) [16, 17] Those network steps are
   the owner's; the `PINS.txt` source SHAs stay marked relayed, and the pool
   digests this entry computes are not relayed.
8. **Size.** Measured at 1.1M plus 412K, about 1.5 MB; the owner's earlier
   estimate of roughly 3 MB is corrected in the record. No decision changes.

*The run of record, 2026-09-26, in the order ruling 3 fixes.* The script was
first amended for ruling 7's answers, and reads the source digests from
`PINS.txt` rather than carrying them: `http://github.com` links are kept and
normalised like `https`; a GitHub path whose first segment is a reserved,
non-repository name is out of scope with that reason, the list of such names
being this entry's implementation of answer (6), of which `marketplace` and
`trending` occur in these files; the pools are written as one `owner/repo` per
line. Then, in order: (i) both source digests were verified against `PINS.txt`
and matched; (ii) the script ran, twice as disclosed below; (iii) the two pool
files were written to `docs/implementation/corpus-basis/`; (iv) they were
digested; (v) the digests and the platform were appended to `PINS.txt`, with
the two sentences. Measured from that run:

```text
URLs extracted                     4330   landscape 1057, awesome-go 3273
out of scope, each with its reason  422   151 in-page anchors; 264 not a
                                          github.com URL; 5 with no
                                          repository segment; 2 reserved
                                          GitHub paths (marketplace, trending)
(source, repository) pairs         3873   landscape 1020, awesome-go 2853
distinct repositories              3822   51 of them in both files

pool-landscape.txt   1020 lines
  sha256  20279c68878a37fae9dd228a2c42b4dbe5fac5b8000be2cdde00c5bd562623c0
pool-awesome-go.txt  2853 lines
  sha256  adfe18fb4aee0431b9b6ed7ef780700f51c667658fbd29843e8672c7ee3ddccc
platform             macOS 26.5; /usr/bin/awk and /usr/bin/sed as shipped
```

Against the earlier run recorded under *The derivation*: all five
`http://`-linked repositories enter the awesome-go pool, none having been
present by `https`, `boot-go/boot` at line 1535, `cloudquery/cloudquery` at
1989, `rueian/rueidis` at 2017, `bobg/hashsplit` at 2289 and
`gkampitakis/go-snaps` at 2480; `marketplace/actions` leaves it; 2849 plus
five less one is the committed 2853. Pool heads
and the pilot's positions are unchanged: landscape opens `openfga/openfga`,
`infracost/infracost`, `apache/yunikorn-core`, `dart-lang/sdk`,
`pytorch/pytorch`; awesome-go opens `rsjethani/secret`, `valyala/fastjson`,
`puerkitobio/goquery`, `mitchellh/packer`, `openfga/openfga`;
`prometheus/prometheus` at landscape 50 and awesome-go 198, `hashicorp/consul`
at landscape 135, `kubernetes/kubernetes` at landscape 657 and awesome-go 1913,
`grpc/grpc-go` at awesome-go 1346. The run was made twice, the second after a
shell-quoting fault in the standalone step (i) of the first was noticed; the
script's own digest check had run before extraction in both, and the two runs
produced byte-identical pool files, compared with `cmp`; a third run after the
script's comments were edited reproduced them again. The pool digests are this
entry's measurement; the upstream commit SHAs in `PINS.txt` remain the owner's
record, relayed.

*Is the basis finished?* Nothing in the sixth or seventh rulings remained that
a candidate must apply and cannot without the repositories, and the two points
that needed no repository, the origin pool for the 51 repositories in both
files and skip-or-move at a substitution, are ruled by the eighth rulings at
ruling 6 above, with the ladder for an exhausted origin file and the
reconciliation of the pool counts. What needs the repositories is the owner's
by ruling 4 and answers (1), (8) and (11): reading each selected repository's
stated purpose, class, default-branch HEAD, `go.mod` location and vendoring,
resolving renames, and, at a substitution under ruling 6, reading the stated
purpose and shape of each next candidate in hash order. *Closed by the owner,
2026-09-26:* with the eighth rulings recorded the basis is closed, the naming
of the twenty is the owner's, and no part of it is carried further here.

The gates on *collecting* the twenty, as distinct from registering them, are
recorded in the pilot's observations under
"Coverage gaps and gates on the confirmatory corpus"
(`docs/implementation/PILOT-OBSERVATIONS.md:688`): a requirement, by the
owner's decision, that configuration discovery is exercised on a real
repository; a gate, by the owner's decision, on `who` being built; and, as
that record's own inference — "It is not the owner's words"
(`docs/implementation/PILOT-OBSERVATIONS.md:713`) — §14.5 blocked on D17 for
every multi-target repository.

~~**Also open:** no `go.work` repository is in the pilot set, so workspace
geometry stays fixture-only.~~ *Corrected 2026-09-10:* Kubernetes and
Prometheus both carry a `go.work`. The registered build context leaves
`GOWORK` unset for all five rows (pre-run fact 5 of
`docs/implementation/PILOT-REGISTRATION.md`), so the pilot exercises
workspace-active collection on real repositories. It does not exercise
§4.3.1's classification
rule in a way that could fail, because Kubernetes asserts every sibling module
first-party. Still fixture-only: the `local`-sibling case (unless, with a
workspace active, a Prometheus target reaches a workspace member), a pure
workspace root, a target spanning several workspace modules, and the
workspace half of ADR-0003 rule 1. Whether
the confirmatory corpus must cover those is a selection constraint on the
twenty. *Ruled 2026-09-25: it is not; see the fixture-shapes item above.*

**Blocks:** the narrative-band decision that governs corpus design. It no
longer blocks the §14.2 pilot. The pilot was blocked on ADR-0003's
implementation, done at `fe0e850`, and on the recorded shape verification,
now done, and it has since been collected
(`docs/implementation/PILOT-OBSERVATIONS.md`). What remains before the twenty
are registered is, since the sixth rulings of 2026-09-26, the owner's
selection of the twenty from the committed pools, recorded per repository as
ruling 4 lists; the two collection-time points stay under *Still open after
the third rulings*; what else remains before they are collected is in the
pilot's observations.

### O5 — Reverse imports within first-party code — *open*

*Which of my packages import this package of mine?* Users will ask it, and a
`who` pointed at a first-party subject is where they will ask it; under O4
that invocation answers that the question `who` answers is not about the
subject.

As written it is out of scope. §1 scopes DepMag to the third-party surface of
a target, and `who` answers which direct roots keep third-party code
reachable.

What makes it a real question rather than a request to reject: the graph
needed to answer it is already computed. The package import graph is
authoritative (§3.1), and the first-party closure `F0` is part of every
analysis (§2.4).

Recorded as a question, not a plan. No command, flag or output shape is
proposed here, and nothing is implemented. Deciding it would mean deciding
whether §1's scope widens.

### O6 — Graph-format output — *open*

Should DepMag emit a graph in a format external tools can render?

The graphs are already computed. The package import graph is authoritative
(§3.1), `F0` is part of every analysis (§2.4), each direct root's entry edges
are stored explicitly (§2.6), and `who` reads owner sets and one shortest path
per owner off them (§6.4). Emitting one of them in an existing format should
be cheap next to computing it. That is an estimate: nothing has been built to
measure it. Three views are worth drawing: `impact`'s entry edges, `who`'s
ownership set with its paths, and the `F0` frontier.

The question is limited to emitting a format; rendering one is not part of
it. §1.1 lists what DepMag "must not grow into" and closes: "Integrations may consume the output of such tools. DepMag
does not reimplement them." A renderer is not on that list. The sentence is
about the listed tools' output, not DepMag's, so it supports "do not
reimplement a renderer" only by analogy and says nothing either way about
whether DepMag should feed one.

It would come after §13.1 step 16. JSON is the machine-readable surface, and
a graph format should follow from the same semantic objects (§8.3) rather
than be designed before them.

It is ADR-sized. §6 and §8 would have to say what each view contains and at
what granularity: packages or modules, and, under a test-aware load, variant
nodes or the package paths §10.3 reports.

Recorded as a question, not a plan. No format, flag or command is proposed
here, and nothing is implemented.

### O7 — The domain of `owners(p)` in §4.8 — *open*

§4.8 defines the owner set and completeness on it
(`spec/depmag_spec.md:1211` and `:1213`):

```text
owners(p) = { X : p ∈ R_X }

ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅
```

and then, at 1212–1213: "A package with no frontier-root owner is
**ownerless**: every path to it leaves `F0` through an unresolved `local`
module." `R_X` holds external packages only (§3.4,
`spec/depmag_spec.md:421–422`). What the text does not say is which `p` 1207
ranges over. Two readings:

- **Undefined outside external packages.** `owners(p)` exists only for a
  package some `R_X` can contain. A first-party, `local` or standard-library
  package has no owner set at all.
- **Defined, and empty, for every package.** The set-builder can be evaluated
  for any `p`; for a package no `R_X` can contain, it yields `∅`.

1212 is affected either way. Read literally, "a package with no frontier-root
owner" covers every package no `R_X` contains, and its gloss, "every path to
it leaves `F0` through an unresolved `local` module", is false for a package
inside `F0`. So 1212 is in practice about external packages under both
readings; they differ in whether that scope comes from 1207's domain or has
to be read into 1212 separately.

1212's definition of ownerless travels with the question, since the reading
taken decides where its scope comes from. On review of `d6dd741` the
semantic reviewer read a bound on the domain as an improvement and the code
reviewer read the current text as an ambiguity.

*E6 and E7 are worded to survive either reading.* Both drafts, in
`docs/implementation/DEFECTS.md` D6, distinguish a non-external subject by
what an `R_X` can contain, not by the domain of `owners(p)`: no `R_X` can
contain such a subject, so there is no root to list and none over whose `R_X`
a removal condition is stated. Each sentence holds whether `owners(p)` is
undefined there or empty. Earlier drafts said "such a subject has no owner
set" (E6) and "owner sets are defined over external packages only" (E7), and
both took the first reading. A later draft of both said instead that no
direct root owns such a subject "in §4.8's sense"; that asserts something
about §4.8's ownership predicate for a subject §4.8 is not about, and it is
gone as well. The code reviewer of `4ce7016` read E7's commentary, where it
says such a subject has no owner, as taking the second reading, which is the
reverse of the side E6's old sentence took: the two drafts leaned opposite
ways at once. Do not simplify either draft back toward one reading.

*The shipped screen already takes a side.* The non-external `who` answer prints
"Direct-root ownership is defined only for third-party code, so this subject has
no owner set, which is not the same as having no owner."
(`internal/report/who.go:257–261` at `a3ef2d5`, measured there on
`localboundary/app` with `who --module ./cmd/app example.com/lb/tools`). That is
the first reading, in user-visible text. The same reading is in code comments,
`no owner set` (`internal/report/who.go:234–237` and
`internal/reach/who.go:50–51`), which are not printed. Three tests asserted the
printed wording, all written by this candidate at `8d5506a`:
`cmd/depmag/main_test.go`'s non-external answer test,
`internal/report/who_test.go`'s `checkNotThirdParty` and
`cmd/depmag/printed_test.go`'s ambiguous-name test. At `6e4dcf1` each asserts
only the half that does not take a side — "This subject is not third-party code,
so that question is not about it." — so no test now pins a reading. The screen
and the comments are recorded, not changed.

*The rider is deliberately unpinned.* The sentence that takes the side is the
tail, "Direct-root ownership is defined only for third-party code, so this
subject has no owner set, which is not the same as having no owner"
(`internal/report/who.go:263–264`). Measured at `b997118` plus this round's
test changes, with `go test -count=1 ./...`: deleting it leaves the suite
green, and so does replacing it with the other reading, "Its owner set is
empty, which is not the same as having no owner set." Nothing asks for it, and
E6 asks for nothing like it, so pinning it would either change nothing or
impose a requirement with no specification behind it — which is the kind of
ruling-below-the-specification D6 stays open for. It stays unpinned until O7
is answered; then the sentence has a ground and a pin, or it goes. (An earlier
note said an exact-substring pin would not catch rewording within a reading.
It would. What it could not do is survive the flip: an assertion that both
readings pass is a pin on the reading-neutral tail, which is a wording pin,
not a semantic one. Moot, and recorded so it is not re-derived.)

Not decided. Deciding it means choosing a reading and saying so in §4.8. E6
and E7 are worded to need no change either way. What the decision does reach
is the screen sentence and the comments above, which state the first reading
and would have to be rewritten if the second were chosen; whether anything
else follows is part of the decision, not settled here.

### O8 — How far ADR-0001's absolute-path rule reaches, and what §9.4's diagnostics clause allows — *open*

ADR-0001 states "An absolute path never appears in output, on any path,
success or failure"
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:215`). §9.4
says of a `replace` target it displays without a path that "the path appears
only in diagnostics" (`spec/depmag_spec.md:2427`). Two questions:

- **How far the rule reaches.** It sits among the configuration locators, and
  it says "on any path". Read as covering all output, it does not hold today:
  `DEFECTS.md` D26 puts an absolute path into output, as D1 did before its
  absolute half.
- **What §9.4's clause does.** Read as permitting that path in a diagnostic, it
  conflicts with the rule read as covering all output. Read as a limit — the
  path nowhere but diagnostics — it does not, and printing it nowhere satisfies
  both.

Neither is settled. The §9.4 reword proposed with D25 keeps the clause
verbatim, and the ADR-0001 amendment proposed with it records the conflict, so
that neither edit settles either question.

**Partly answered** by the owner's ruling on `DEFECTS.md` D30: a suggested
command carries no absolute path, because a command is output on any reading
and the rule admits no exception for exit 0. §9.4 states it, in its paragraph
on a suggested command's target. That settles one case only. It does not
settle whether the rule reaches a diagnostic, nor whether it reaches canonical
output beyond the fields §9.4 already governs: `DEFECTS.md` D26 and D27 wait
on those, and this answer does not touch them. (D29 records that it does not
depend on O8.)

---

## Rulings on the §11 fixture matrix, 2026-09-27

The owner's rulings of 2026-09-27 on §11's rows were, until this entry,
recorded only in the gap reasons and readings of the matrix registry
(`internal/docs/matrix_test.go`) and in `DEFECTS.md` D29. A ruling whose text
exists only in test strings is not a decision record, so they are gathered
here, where a reader looks. The registry, D36 and D29 keep their references.

The reason is discoverability, not drift. Measured at `a012e72` by grep over
the registry file: 43 references by §-section, 10 by defect number (nine
written `DEFECTS.md Dn`, one a bare D29), 29 "ruling of 2026-…" references
(25 to rulings of 2026-09-26, 4 to rulings of 2026-09-27), no specification
line citation, one `path:N` citation (config_test.go:320) and one bare `:N`
continuation (:119). Sections, defect numbers and ruling identifiers do not
move when lines do; line citations do, and those were the 36 that produced
the citation check. The registry's exposure outside that check is therefore
one line citation and one continuation.

**How a ruling is cited (gap batch 2: 1).** By its identifier, the date and
the ruling's label, as the registry's 29 references already are: "owner's
ruling of 2026-09-27, gap batch 1: 4b". Never by a line of this file. No Go
file is scanned as a citing file, so a line citation from the registry into
this file would drift unnoticed, and it would turn stable references into
fragile ones.

**Deferred, and recorded rather than done.** Extending the citation check to
scan Go files as citing files is the same shape of change as D21's bounded
enforcement: the bound is stated where the check declares its enforced files,
and the remainder is D21's backlog. It gets its own round. At `a012e72` the
exposure it would close in the registry is the one line citation and one
continuation counted above. That is small, which argues for deferring it.

**Not moved here.** The §11 rulings of 2026-09-26 (Q1 to Q6 and ruling 7 of
the first set, Q1 to Q4 of the second) are cited by label from the registry,
the commit messages and D36, which defines the labels; their text is recorded
nowhere else in the repository either. This entry does not reconstruct them.
The rulings of 2026-09-26 on O2 above are a different set. The rulings of
2026-09-27 on D39 are recorded in D39.

Unlike the items above, these rulings need no specification text: they
decide how §11's rows are read and tested. The *Maintenance* rule for
resolved items does not apply to them.

### Gap batch 1: rulings 4a, 4b and 4c

Given on the report of gap batch 1 (`09e919f`). Only these three of that set
are cited by the registry.

- **4a — withdrawn; see gap batch 2: 6a below.** "Another root changes" in
  §11's "shared dep becomes sole-owned after another root changes" means
  `impact`'s post-removal graph, not a second graph: cutting entry edges is
  the change this tool models (§3.3), `root_owners_after` shrinking to a
  single owner is the row's cardinality claim, and a fixture pair differing in
  one root would be a comparison the product never performs.
- **4b.** "Deduplicated" is vacuous for "two patterns into different
  modules", whose resolutions are disjoint. The row's content is the union and
  canonical order; deduplication is what the overlapping-patterns row tests.
  Closing the row requires the union asserted on `matched_packages`, not on
  F0.
- **4c.** In "`std`, `cmd`, `main` alone, and `std`/`cmd` among several
  patterns", "the mixed forms succeed today" is a dated observation about an
  earlier binary, and is false now. The wording question it leaves is filed as
  D40.

### B3: "`--config` outside the analysis root" is the record's config

Ruled on the semantic review of `09e919f`, whose finding was labelled B3, and
applied in `6cc6dcd`. The row means the result record's `config`, not the
diagnostic locator: its invariant names record fields, as its sibling
"workspace `use` naming a module outside the analysis root" identifies by
`sources`, and "locators" in that cluster of rows means how a configuration is
identified in the result, §4.6's subject. The ruling holds while the record's
digest is the sha256 of the bytes and not of the path; D29 records what keeps
that true. The registry cited it as "the owner's ruling of 2026-09-27", with
no label; it now cites it as "2026-09-27: B3".

### D29: no §11 home, a specification observation, two pointers

Ruled on the semantic review of `6cc6dcd`, applied in `617fcb1`, and recorded
in `DEFECTS.md` D29 under *No §11 home*, which is the text of record. In
brief: the home D29 was given in "config at the analysis root and in the
owning module" is withdrawn, since that row's conflict is between two
discovered candidates and never renders the `--config` locator; the missing
row is recorded as an observation for the owner, with no wording proposed;
and two rows are named as places the locator is observable, neither an
obligation.

### Gap batch 2: 6a to 6e

Given by the owner in the brief that opened gap batch 2, cut from `a012e72`.
Where the brief's own facts were measured and found wrong, the entry says
so in parentheses or in its own sentence; those corrections are the
record's, not the owner's.

- **6a — ruling 4a is withdrawn.** It is wrong on the model. The field it
  relied on is defined as
  "{ Y ≠ X : ∃ p ∈ after, module(p) = X, Y ∈ owners(p) }"
  (`internal/model/model.go:319–332`), and the quantifier module(p) = X
  confines it to the removed root's own packages. It cannot express a third
  module owned by {X, Y} before a cut and by {Y} after. The row's reading is
  the one 4a rejected: a shared dependency's own owner set shrinking when a
  different root changes. The deciding word is "another": under 4a's reading
  the root that changes is the dependency itself, which is not another root.
  The quantity that expresses the row is owners(p), which `who`'s ownership
  cardinality reports and `CoOwnedPackages` counts. Ruling 4a was made from
  §11's prose without opening the field's contract, and the formula settles
  it in one line. The owner records the error as the owner's.
- **6b — 4a's objection and the replacing reading, reconciled.** 4a rejected
  "a fixture pair differing in one root" as inventing a comparison the
  product never performs, while the reading that replaces it has a test
  compare two analyses. The objection was to inventing a second repository,
  not to comparing two analyses of one. DepMag emits no post-cut owner map, so
  any test of a change in cardinality must observe two states: the
  two-analysis comparison is forced by the row, not chosen. owners(p) is
  assertable per analysis: "Owners is owners(p) = { X : p ∈ R_X } (§4.8), keyed
  by package" (`internal/model/model.go:215`), and by underlying path in the
  collection's reported sets, "Owners is owners(p) (§4.8) by underlying path"
  (`internal/collect/reported.go:109`).
- **6c — the written-configuration limit of gap batch 1.** Six of the twelve
  rows batch 1 closed rest on a configuration the test writes outside the
  analysis root and passes as `--config` on `vendorplain ./...` (the
  registry's `writtenConfig` reading, and "a configuration declaring
  nothing"); a seventh, "`applied_rules` against per-module provenance", runs
  one such configuration beside four committed ones. A mutant treating
  explicit configurations differently from discovered ones would survive for
  those six. That is legitimate: eleven of the twelve rows are about a
  configuration's content or its emission — classification, transitions,
  derived views, default order, quantification, atomicity twice, zero match,
  emission, locators, enum completeness — and `load` in `internal/ownership`
  takes the digest and the declared rules from the bytes it reads, whatever
  the origin; only `sources` and `path` come from the origin. (The brief said
  `load` produces the same `ConfigRef` whatever the origin; measured, it does
  not, and the two origin-dependent fields are named here instead.) The twelfth,
  "the same pattern text twice within a class", reads "discovery", but it
  rejects the duplicate pattern, not the file's provenance, and validation
  runs inside `load` whatever the origin. The origin-sensitive mutant is
  caught by the rows whose subject is the origin, most of which are gap
  batch 2's. The brief said all of them were gaps after batch 1; two were
  not, found by the semantic review of `077489d`: "config at the analysis
  root only", registered before batch 1, and "`--config` outside the
  analysis root", closed by batch 1, whose invariant is `sources` and
  `path`. Batch 1 did not settle that a configuration means the same
  whatever its origin.
- **6d — the `std`/`cmd` wording question is filed**, as D40, without
  waiting for a measurement; a measurement is recorded there.
- **6e — D36's shared-scratch finding, third occurrence and resolution.**
  Recorded in D36.

---

## Maintenance

When an item here is resolved:

1. write the resolution into `spec/depmag_spec.md`;
2. move the item to **Resolved** in the same change, with its spec sections.

A pending list that outlives its resolutions is worse than no list: it tells
the next session to distrust settled semantics.

Every insertion into this file moves the line citations into it below the
insertion point, from every record that cites it, and each must be rebased in
the same change. D35 in `docs/implementation/DEFECTS.md` records that property
of the record system, with the measurement of what one correction costs; read
it before amending an entry here.
