# ADR-0009 — No heuristic ownership suggestion, and no scaffolding requirement

**Status:** Accepted
**Date:** 2026-11-09

## Owner acceptance

*Adopted on 2026-11-11.* The owner accepts this record in the change that
sets its status and applies amendments A to D to `spec/depmag_spec.md`.

- **Adopted text.** A to D of the block under *Proposed specification text*
  are applied exactly as reviewed, and the specification goes from 3512 to
  3508 lines. The block is kept byte for byte, so its hash,
  `ee6791f3c4dbff6b52f322d0c91c12eb49f42d3acc1795398b8d4e0b06cf871d`, still
  identifies the reviewed proposal, row E included. Its "Current" excerpts
  and the line numbers it gives describe the specification at
  `7b933f7b988a4e804f48f7d96f579db1d7af2a0f`, before adoption, not the
  current text.
- **The owner's choices.**
  - A to D are adopted. Row E is declined: §11 gains no row, and the matrix
    registry and its gap budget are unchanged.
  - ADR-0003 receives alternative 2's historical note, after its first
    quotation of principle 9. Both quotations are kept as written.
  - The optional §4.5 sentence on configuration patterns is declined.
  - Principle 9 keeps the reviewed wrapping, and its `Main` line is
    byte-identical.
  - D25 in `DEFECTS.md` is annotated with a dated note.
  - "Their evidence" means the reason a module is `local` that DepMag already
    reports: the bracketed basis beside each module in the bucket on the
    screen, and `decided_by` in the document. No obligation to output cue
    evidence is added.
- **Also in this change.** The index row reads Accepted. The specification
  citations in the enforced records that cite lines below the removed bullet
  are rebased four lines up, their quotations unchanged.
- **Resolved.** Every passage below that describes a choice as pending or as
  the owner's to make was written while this record was `Proposed`, and this
  note resolves it: *What "their evidence" can mean*, *ADR-0003's quotations
  of principle 9*, *Alternative D*, row E, D25 and the wording the reviews
  raised under *Implementation notes*, and the choices under *Acceptance*.

**Before adoption.** The executable coverage was introduced in `a511fdf` and
accepted at `2789d9596985e0bbf65ada953aa6456a9429ba99`, which corrected its
test comment and capture record. The Proposed record reached `main` at
`41786b882d1aec4e486ea4f92fd0d4e12bba3d3b`, which also deleted a clause from
the comment of `cmd/depmag/heuristiccues_test.go` and changed none of its
code.

**Corrected at adoption,** after the reviews of the Proposed record:

- the history of the coverage, which it said was accepted in `a511fdf`;
- the attribution of the D14 quotation and of the owner's disposition;
- the reason given for filing no defect on the depth of a `/*` pattern;
- an unsupported count in *Required fixtures*, deleted;
- the standard-library measurements, now kept apart from the owner's
  acceptance;
- the `who` instruction, now attributed to `who`'s output;
- one label that called a command's result *inspected*.

The rest of this record was written while it was `Proposed`, and reads
accordingly.

Drafted by an agent on `candidate/scaffolding-adr-20261109`, from
`7b933f7b988a4e804f48f7d96f579db1d7af2a0f`, which was `main` when it was
written. `Proposed` is the only status an agent may assign; only the owner
accepts (`GOVERNANCE.md`, *Authority*). This record amends nothing. Until the
owner accepts it and applies the specification text below, the current text
binds, §4.6's scaffolding requirement included.

*Revised on 2026-11-10,* in the same candidate. Three reviews of
`f098ed0f0bb8cdfd200165f670d7c178c51c2d98` found that the fixture's
assertions covered bounded blocks only, so a suggestion printed elsewhere on
the screen or on stderr passed them. The fixture design, the claims about
existing coverage, two audit sentences and the adoption route are rewritten,
and the decision index gains this record's row. The proposed specification
text is byte-identical to that commit's, and so is its hash.

*Revised on 2026-11-11,* in the same candidate, after the owner merged `main`
at `2789d9596985e0bbf65ada953aa6456a9429ba99` into it as
`f10656e1ff689e8c3dd5c5c5144e17274221d71a`. That `main` carries the
executable coverage this record had planned on paper, introduced in
`a511fdf` and accepted at `2789d95`. The paper test design, its
expected-output hashes, its synthetic validation and the appendix of
expected screens are
replaced by references to that implementation under *Required fixtures*, and
the adoption plan is restated for coverage that already exists. The proposed
specification text and its hash are unchanged.

Sources are marked where they are used: *inspected* (read at `7b933f7`, or at
`2789d95` where that is named), *measured* (the command or file is named, with
the date and the commit it ran against), *relayed* (the source is named),
*interpretation* and *proposal*. A measurement dated 2026-11-09 or 2026-11-10
was made in this candidate's earlier sessions and was not re-run in this
revision unless it says so. Each line citation names the commit it describes,
`7b933f7` or `2789d95`. The
citation check reads a specification citation at the tip whatever its pin
("A specification citation is always read" (`docs/implementation/DEFECTS.md:1624` at `7b933f7`)),
so the pins on specification citations here are for the reader. The
specification is the same at `2789d95` as at `7b933f7`.

## Decision question

Should DepMag lose both its obligation and its permission to suggest an
ownership class? Under the proposal no heuristic proposes or assigns a class,
an unclassified `local` module is reported with the reason it is local, and a
module is classified only by the deciders §16 principle 9 names: the
target-owning module, a version resolution with its qualifications, or an
explicit user assertion.

## Context

### The owner's decision

*Relayed* from the first-release record, decision 5: "The owner chooses to amend that requirement, not to meet it or to exclude it from the release."
(`docs/implementation/FIRST-RELEASE-SCOPE.md:692–693` at `7b933f7`). The
rationale: "configuration already accepts patterns, so one user rule can classify many modules"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:694–695` at `7b933f7`). Meanwhile
"The current requirement stays normative until its amendment is accepted"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:696–697` at `7b933f7`).

*Relayed* from the owner's brief of 2026-11-09 for this candidate:

- DepMag must not propose or assign a classification by heuristic. It reports
  unclassified local modules with their evidence, and the user decides through
  explicit configuration.
- Preserved: classification by the target-owning module, the version-resolution
  rule and its qualifications, explicit user configuration, and the distinction
  between provenance and authorship.
- "No guessing" does not prohibit applying explicit user configuration.
- §4.5 is replaced whole, heading included, and expresses only the surviving
  rationale. This supersedes the earlier direction the release record notes,
  "The owner directed that §4.5's reasoning be"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:812–813` at `7b933f7`) preserved.
- No production change is expected, and the expectation is to be checked.

*Relayed* from the owner's brief of 2026-11-10 for this revision: the
proposed specification text, the owner's decision and its preserved
invariants stay unchanged; every planned successful invocation of the fixture
requires exit status 0, empty stderr and its complete expected stdout; the
runs carry `--goos=linux --goarch=amd64 --cgo=0`; and the invoked toolchain's
version is the only intended placeholder.

*Relayed* from the owner's brief of 2026-11-11 for this revision: the
executable fixture is accepted on `main`; this record references it in place
of its own design; and the semantic decision, the proposed specification text
and every owner choice below stay as they were.

### What "their evidence" can mean

*Inspected.* What DepMag reports today as the reason a module is `local`:

- on the screen, a bracketed basis beside each module, as §4.4's example
  shows it: "github.com/vendor/lib [replace -> ./third_party/lib]"
  (`spec/depmag_spec.md:813` at `7b933f7`). `basisOf`
  (`internal/report/surface.go:260` at `7b933f7`) renders `[go.work]`,
  `[replace -> ./<directory>]` or
  `[replace -> a directory outside the analysis root]`;
- in the document, `decided_by`, whose two `local` values
  "say WHY the module stayed in the unresolved local set"
  (`spec/depmag_spec.md:1874` at `7b933f7`), beside §8.4's `replace` record.

*Interpretation.* This record reads "their evidence" as that reason, which
the screen and the document already carry, and adds no output. A broader
reading would report the cues themselves, such as a shared path prefix or an
in-tree directory. The only current text requiring anything like that is the
bullet this record removes, where
"the evidence behind the suggestion" (`spec/depmag_spec.md:861–862` at `7b933f7`)
serves a suggested class. Keeping cue evidence without the suggestion would
be a new output obligation, which neither of the owner's briefs makes. Which
reading is intended is the owner's to confirm, and *Acceptance* lists it.

### The text that would change

*Inspected.* §4.6 requires that DepMag "must be able to scaffold a starting configuration"
(`spec/depmag_spec.md:860` at `7b933f7`), listing every `local` module
"with a suggested class and the evidence behind the suggestion"
(`spec/depmag_spec.md:861–862` at `7b933f7`).

*Inspected.* §4.5's heading is "Heuristics suggest; they do not decide"
(`spec/depmag_spec.md:820` at `7b933f7`). Its body says a heuristic
"may propose a classification in configuration scaffolding output"
(`spec/depmag_spec.md:822` at `7b933f7`), and justifies the line it draws with
"The difference between a suggestion a user accepted and an inference the tool made"
(`spec/depmag_spec.md:824` at `7b933f7`).

*Inspected.* §13.1 lists "ownership classification (target-owning modules, assertions, scaffolding)"
(`spec/depmag_spec.md:2973` at `7b933f7`), and §16 principle 9 begins
"Heuristics may suggest an ownership class" (`spec/depmag_spec.md:3461` at `7b933f7`).

## Minimal counterexample or motivating case

```text
heuristiccues: target ./cmd/app in module corp.example/svc   (on main, 2789d95)

module                   cue a guessing tool could read          class today  decided_by
corp.example/libs/kit    corp.example/ domain; dir ./libs/kit     local        replace-local
corp.example/libs/wire   corp.example/ domain; dir ./libs/wire    local        replace-local
github.com/upstream/lib  upstream path and v1.4.0; ./third_party  local        replace-local
corp.example/platform    corp.example/ domain; resolved v1.3.0    external     version
corp.example/svc         owns the matched package                 first-party  target

Current text: §4.6 requires a scaffold listing kit, wire and lib, each with a
suggested class; §4.5 and principle 9 permit a heuristic to propose one.
Current behaviour (recorded, under Required fixtures): no command scaffolds,
and no screen or document proposes a class.
Proposed text: no class is proposed or assigned on any of these cues. One user
rule, corp.example/libs/*, classifies kit and wire; lib stays listed, with its
reason, until the user classifies it.
```

The forcing constraint is a "must" that nothing implements, and the owner's
choice to change the text rather than the code.

## Decision

*Proposal.*

1. DepMag neither proposes nor assigns an ownership class on the basis of a
   heuristic inference about ownership. §4.6's obligation to scaffold a
   starting configuration with suggested classes is removed, and so is the
   permission, in §4.5 and §16 principle 9, for a heuristic to propose a class.
2. An unclassified `local` module stays reported beside the counts it is
   excluded from, with the reason it is `local`. This decision adds nothing to
   the screen or the document.
3. The deciders are unchanged: the target-owning module, a version resolution
   with its qualifications, and an explicit user assertion. Configuration,
   `/*` patterns included, applies exactly as it does today.

The facts this rests on are inspected and measured below: the analyzer
proposes no class and applies no heuristic, and one pattern classifies many
modules. The policy, that DepMag never guesses and the user decides, is the
owner's.

## Source audit

### Method

*Measured* on 2026-11-09 at `7b933f7`. A search returning no match is not evidence of
absence, so the implementation conclusion rests on the paths read in full,
listed under *Implementation*, and the searches only located occurrences.

```sh
grep -n -i -E 'scaffold|suggest|propos|heuristic|guess|starting configuration|evidence behind|plausib|auditable' spec/depmag_spec.md
grep -n -i -E '\binfer|inference|evidence|classify these|unclassified|recommend|\bhint|auto-?classif|starting|template' spec/depmag_spec.md
grep -n -i -o -E 'suggest[a-z]*|propos[a-z]*|infer[a-z]*|plausib[a-z]*' spec/depmag_spec.md
grep -n -i -E 'scaffold|suggest|propos[ea]|heuristic' docs/decisions/ADR-000*.md
git grep -n -i -E 'scaffold|suggest|propos|heuristic|guess|recommend|starting config|evidence' -- '*.go' ':!**/testdata/**'
git grep -n -i -E 'scaffold|heuristic|suggested class' -- README.md docs/ ':!docs/decisions/ADR-000*'
git grep -n -E '"[^"]*(first_party|first-party|\bexternal\b)[^"]*"' -- 'internal/report/*.go' 'cmd/depmag/*.go' 'internal/collect/*.go' 'internal/ownership/*.go' ':!*_test.go'
git grep -n -E 'classified `' -- 'internal/report/*.go' ':!*_test.go'
```

### The specification

*Inspected.* Every relevant occurrence, and every line the third command
returns for "suggest", "propose", "infer" or "plausible".

| Site | Text at `7b933f7` | Kind | Disposition |
|---|---|---|---|
| §4.5 heading | "Heuristics suggest; they do not decide" (`spec/depmag_spec.md:820` at `7b933f7`) | active normative | replaced, C |
| §4.5 first paragraph | "may propose a classification in configuration scaffolding output" (`spec/depmag_spec.md:822` at `7b933f7`) | active normative, a permission | replaced, C |
| §4.5 second paragraph | "a suggestion a user accepted" (`spec/depmag_spec.md:824` at `7b933f7`) | active normative, the removed model's rationale | replaced, C |
| §4.6 *Rules* | "must be able to scaffold a starting configuration" (`spec/depmag_spec.md:860–862` at `7b933f7`), with the bullet's "suggested class" and "suggestion" | active normative, an obligation | removed, B |
| §13.1 step 4a | "ownership classification (target-owning modules, assertions, scaffolding)" (`spec/depmag_spec.md:2973` at `7b933f7`) | active normative, implementation order | item removed, D |
| §16 principle 9 | "Heuristics may suggest an ownership class" (`spec/depmag_spec.md:3461` at `7b933f7`) | active normative, a permission | clause removed, A |
| §4.6 versioned-module bullet | "no heuristic may do it" (`spec/depmag_spec.md:853` at `7b933f7`) | active normative, a prohibition | unchanged; agrees |
| §4.6, end | "Never assume `same domain == first-party`" (`spec/depmag_spec.md:1155` at `7b933f7`) | active normative, a prohibition | unchanged; agrees |
| §4.3 | "Only the first two rows are decided by inference." (`spec/depmag_spec.md:654` at `7b933f7`) | active normative | unchanged; the new §4.5 is limited to heuristic inference so as not to contradict it |
| §4.3 | "No inference may." (`spec/depmag_spec.md:669` at `7b933f7`) | active normative | unchanged; agrees |
| §4.3, *Defaults are ordered* | "the analysis rather than an inference" (`spec/depmag_spec.md:683` at `7b933f7`) | active normative | unchanged; agrees: the target row is a fact, not an inference |
| §16 principle 8 | "provenance must not be promoted to authorship by a version resolution or a heuristic" (`spec/depmag_spec.md:3458–3460` at `7b933f7`), and "instruction, not inference" | active normative | unchanged; its "is principle 9's case" stays true |
| §8, `DecidedBy` | "Principle 9 is intact" (`spec/depmag_spec.md:1875` at `7b933f7`) | active normative, a cross-reference | unchanged; it rests on the deciders, which survive |
| §4.4 | "Classify these in .depmag.json to include or exclude them." (`spec/depmag_spec.md:815` at `7b933f7`) | reporting instruction; names no class | unchanged |
| §4.7 | "shipping a reviewable ownership configuration alongside the analysis" (`spec/depmag_spec.md:1161` at `7b933f7`) | active normative | unchanged; it is the owner's rationale |
| §6.4 | "with near candidates if cheap to compute" (`spec/depmag_spec.md:1560` at `7b933f7`) | unrelated: subject names | unchanged |
| §6.4 | "Subject kind is never inferred from path shape or slash count." (`spec/depmag_spec.md:1602` at `7b933f7`) | unrelated: subject kind | unchanged |
| §9.4 | "The typed arguments are retained for a suggested command." (`spec/depmag_spec.md:2570` at `7b933f7`) | unrelated: a printed command | unchanged |
| §9.4 | "A suggested command's target" (`spec/depmag_spec.md:2572` at `7b933f7`) | unrelated: a printed command | unchanged |
| §11 | "the suggested command keeps the typed arguments" (`spec/depmag_spec.md:2786` at `7b933f7`) | unrelated: a printed command | unchanged |
| §14.3 | "Among plausible classes, prefer D, then B, then A." (`spec/depmag_spec.md:3134` at `7b933f7`) | unrelated: corpus target classes | unchanged |
| §14.3 | "for choosing it over each other plausible class" (`spec/depmag_spec.md:3163–3164` at `7b933f7`) | unrelated: corpus target classes | unchanged |

§11's three "ownership inference" rows, from "local replace inside the analysis root"
(`spec/depmag_spec.md:2782` at `7b933f7`) to the workspace row ending
"siblings are `local` despite `Main=true`" (`spec/depmag_spec.md:2785` at `7b933f7`),
protect the half of §4.5 that survives, that no cue assigns a class. No row
mentions scaffolding or a suggested class.

### Accepted ADRs

*Inspected.*

| Record | Text at `7b933f7` | Kind | Disposition |
|---|---|---|---|
| ADR-0003, first passage | "Heuristics may suggest an ownership class" (`docs/decisions/ADR-0003-matched-packages.md:611` at `7b933f7`) | historical quotation of principle 9 | see *ADR-0003's quotations* |
| ADR-0003, *Specification impact* | "or an explicit user assertion may decide" (`docs/decisions/ADR-0003-matched-packages.md:976` at `7b933f7`) | historical quotation, prefaced "As written" | see *ADR-0003's quotations* |
| ADR-0003 | "already covered by principle 9" (`docs/decisions/ADR-0003-matched-packages.md:636–637` at `7b933f7`) | cross-reference to the deciders | survives |
| ADR-0003 | "is the part both sentences are really defending" (`docs/decisions/ADR-0003-matched-packages.md:1040` at `7b933f7`), of §4.6's "no heuristic may do it" | historical explanation | survives; agrees |
| ADR-0002 | "decide no ownership, so principle 9 is intact" (`docs/decisions/ADR-0002-classification-contract.md:435` at `7b933f7`) | cross-reference to the deciders | survives; consistent |

ADR-0001 has no occurrence. ADR-0004 to ADR-0008 use "proposed" only for
their own process.

*ADR-0002, checked for consistency.* Its contract decides every module by
the order "target > replace-local > version > workspace-member"
(`docs/decisions/ADR-0002-classification-contract.md:178` at `7b933f7`), then
lets an admitted assertion move it. No heuristic appears in it, and its claim
that the two `local` bases leave principle 9 intact needs only the deciders.
It needs no change.

### Records

*Inspected.* Records are not authority, and none is edited here.

- The first-release record holds decision 5 and its workstream, "A short ADR."
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:793` at `7b933f7`). Its
  scaffolding mentions are planning and history.
- `DEFECTS.md` D25 describes "§4.5's scaffolding heuristic, which may"
  (`docs/implementation/DEFECTS.md:9864` at `7b933f7`) propose a class. That is
  history: D25 surveyed where the old "repository" wording sat. See
  *Implementation notes* for what its citation does after the amendment.
- The completion milestone's "Configuration discovery on a real repository."
  (`docs/implementation/COMPLETION-SCOPE.md:25` at `7b933f7`) disposition
  concerns discovery on the corpus. Scaffolding is not discovery, and that
  disposition is separate and unchanged, as the release record also says:
  "which concerns discovery on the corpus and says nothing of scaffolding"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:700` at `7b933f7`).
- The pending-decision register's resolved P4 says
  "An explicit assertion may reclassify a versioned module to `first-party`; no heuristic may."
  (`docs/decisions/PENDING-DECISIONS.md:65` at `7b933f7`), which agrees with
  the amendment.
- `CORPUS-REGISTRATION.md`'s "proposed class B" and similar are §14.3's
  target classes: unrelated.

### Implementation

*Inspected.* `internal/ownership/classify.go` and
`internal/corpusownership/review.go` were read whole. The other paths were
read at the functions named below, each whole, and found by following the
classification result from collection to every screen and document that
prints it:

- **Commands.** The dispatcher's table has three entries, `surface`, `impact`
  and `who`, the first described as "rank direct roots by marginal package surface"
  (`cmd/depmag/main.go:54` at `7b933f7`), and §6.1's grammar names the same
  three. No command or flag scaffolds a configuration. The `who`
  disambiguation commands are the unrelated "suggested command" of §9.4:
  *measured* on 2026-11-09 with a build of `7b933f7`, in the default context,
  `depmag who ./cmd/app corp.example/platform` on that day's scratch copy of
  the fixture, whose target was then a `main` package, exits 2, the name
  being both a package and a module, and prints two such commands.
- **Rules.** `parse` (`internal/ownership/config.go:335` at `7b933f7`) builds
  every rule from the file's `first_party` and `external` arrays, after
  "dec.DisallowUnknownFields()" (`internal/ownership/config.go:337` at `7b933f7`).
  No rule comes from anywhere else.
- **Classification.** `defaultBasis` (`internal/ownership/classify.go:291` at `7b933f7`)
  decides a module's default from four facts only: it owns a matched package,
  it has a local replacement, it has a version, or it is a workspace main
  module. An assertion applies only where `MatchesPattern`
  (`internal/ownership/classify.go:467` at `7b933f7`), an exact path or a
  terminal `/*` prefix, matches a rule the configuration declares, setting
  "m.DecidedBy = ByAssertion" (`internal/ownership/classify.go:251` at `7b933f7`).
  Collection passes nothing else: "class, err := ownership.Classify(ownership.Input{"
  (`internal/collect/collect.go:439` at `7b933f7`) is called with the modules,
  packages, matched set, workspace flag and declared rules.
- **Directory test.** The inside-the-analysis-root test, "r.RelDir = filepath.ToSlash(rel)"
  (`internal/collect/collect.go:843` at `7b933f7`), only chooses between showing a
  relative path and withholding it (§9.4). Both cases stay `local`.
- **Screens.** `localBucket` (`internal/report/surface.go:216` at `7b933f7`)
  prints every `local` module with `basisOf` (`internal/report/surface.go:260` at `7b933f7`),
  which renders `[go.work]` or `[replace -> …]`, then
  "Classify these in .depmag.json to include or exclude them."
  (`internal/report/surface.go:238` at `7b933f7`). A `local` `who` subject gets
  "Its ownership is not established. Classify it in .depmag.json to"
  (`internal/report/who.go:278` at `7b933f7`) include or exclude it. Both
  instructions are generic and name no class. The bucket is printed on the
  `surface` and `impact` screens and in `who`'s answer for an external
  subject, `localBucket(w, r)` (`internal/report/who.go:123` at `7b933f7`).
  `who`'s answer for a subject that is not external prints none: *inspected*
  in the recorded `A3.stdout`, `B3.stdout` and `B4.stdout` at `2789d95`.
- **Where a class is named.** *Inspected,* from the last two commands under
  *Method*, every hit read: the outputs that name a particular module's class
  print the class classification recorded for that module. They are `who`'s
  answer, "it is a module of this target's graph, classified `%s`"
  (`internal/report/who.go:308` at `7b933f7`), with its package and
  two-reading forms beside it, and `impact`'s refusal of a subject that is not
  a direct root, "It is a module of this target's graph, classified `%s`, and `impact`"
  (`internal/report/impact.go:442` at `7b933f7`) and
  "The collection does carry a module %s, classified `%s`."
  (`internal/report/impact.go:468` at `7b933f7`). `classCounts`
  (`internal/report/report.go:65` at `7b933f7`) prints only how many modules
  fell into each class. *Inspected* at `2789d95`: every class the fixture's
  ten recorded outputs state is the class that module has under that
  configuration, and the executable test under *Required fixtures* holds
  each output byte for byte.
- **Documents.** `moduleDoc` (`internal/report/document.go:136` at `7b933f7`)
  carries module, class, decided_by, rules, version and replace, and nothing else.
- **Unrelated prefix use.** `near` (`internal/reach/who.go:348` at `7b933f7`)
  lists reachable names related to an unmatched `who` subject. It concerns
  subject names, not ownership.
- **Outside the analyzer.** The corpus runner is "the owner's runner for corpus collection"
  (`internal/corpusownership/corpusownership.go:1` at `7b933f7`), a separate
  program. Its review stage "invents no assertion"
  (`internal/corpusownership/review.go:49` at `7b933f7`): it drafts, by exact
  module path, only assertions that a recorded owner ruling covers, scoped by
  go.mod groups and "never by a shared path prefix"
  (`internal/corpusownership/review.go:152` at `7b933f7`). That applies an
  explicit owner decision, not a heuristic.

*Conclusion.* The analyzer proposes no ownership class and assigns none from
a heuristic cue. The amendment removes an unimplemented requirement and a
permission nothing uses. No production change follows, and none is proposed.

*Limits.* This is a reading of the listed paths and one fixture's recorded
output. It does not prove that no code anywhere computes a heuristic. No
session of this candidate ran mutation testing; the one mutation result cited
here is relayed, under *Required fixtures*.

## Amendment map

*Proposal.* The text is under *Proposed specification text*.

| Site | Change | Dependencies checked |
|---|---|---|
| A. §16 principle 9 | The first clause goes. The decider sentence is restated, "one" becoming "an ownership class", so that it keeps an antecedent. | Its `Main` sentence keeps every byte, and its last line is untouched. Principle 8's "is principle 9's case" and §8's "Principle 9 is intact" rest on the deciders, which are the same three. |
| B. §4.6 *Rules* | The scaffolding bullet goes, with the blank line before it, the only blank line inside the list. | The bullets either side, including the versioned-module bullet and its "no heuristic may do it", are untouched. Outside A, C and D, no text refers to scaffolding. |
| C. §4.5 | Heading and body are replaced. The body states only the surviving rationale and its consequence, in two paragraphs, so the section keeps five lines. | It is limited to heuristic inference about ownership, because §4.3 calls its first two rows decided "by inference". It prohibits proposing or assigning a class on that basis and no other computation. |
| D. §13.1 step 4a | "scaffolding" goes from the list. | Nothing else in §13 names scaffolding. §13.3's "ownership classification, pattern language, assertions" (`spec/depmag_spec.md:3009` at `7b933f7`) has no such item. |
| E. §11 | One new row for the committed fixture. This is the owner's choice: without it the test can be registered under existing rows or left unregistered, and the matrix states no "nothing proposed" invariant. | See *Implementation notes*. |

No other site needs amendment, and the audit found no missing product
decision. The choices the owner keeps are listed under *Acceptance*.

## Preserved provisions

*Proposal.* Unchanged by this record:

- §16 principle 8, from "Version resolution establishes provenance, not authorship."
  (`spec/depmag_spec.md:3447` at `7b933f7`) to its last line.
- Principle 9's deciders, "the target-owning module, a version resolution, or an explicit user"
  (`spec/depmag_spec.md:3461–3462` at `7b933f7`) assertion, word for word. The
  only edits are the capital "Only" and "an ownership class" in place of "one".
- Principle 9's `Main` sentence, "flag never decides one — in a workspace every member is"
  (`spec/depmag_spec.md:3463` at `7b933f7`) `Main`, byte for byte.
- Principle 11, "An unclassified `local` bucket is reported beside the counts it is excluded from."
  (`spec/depmag_spec.md:3467` at `7b933f7`).
- §4.4's visible bucket, "`local` exists to be seen." (`spec/depmag_spec.md:802` at `7b933f7`),
  with its example and its rule beside the count.
- Application of explicit configuration: §4.3's row "module matched by explicit configuration"
  (`spec/depmag_spec.md:652` at `7b933f7`), the transitions table, and §4.6's
  pattern language and quantified exclusions.
- The version-resolution rule and its qualifications: §2.3, §4.3's
  "Version resolution is provenance, not authorship." (`spec/depmag_spec.md:657` at `7b933f7`)
  and §4.6's versioned-module bullet.
- The completion milestone's discovery disposition, and §4.6's discovery
  rules, which concern which file speaks and not what a module is.

## Proposed specification text

*Proposal.* The amendment text is the block between the two marker lines
below. Its SHA-256 is:

```text
ee6791f3c4dbff6b52f322d0c91c12eb49f42d3acc1795398b8d4e0b06cf871d
```

That is 74 lines, from the opening four-backtick `text` fence to the closing
four-backtick fence. The block and its hash are unchanged since
`f098ed0f0bb8cdfd200165f670d7c178c51c2d98`.

**What is hashed.** Every line strictly between the begin marker line and the
end marker line, each with its newline, the last included. The marker lines
are excluded; the fence lines inside them are included.

**The command,** run from the repository root. A marker matches only as a
whole line, so the command, which names the markers inside longer lines, does
not match itself. Unless the file has exactly one begin line before exactly
one end line, it prints nothing on standard output and exits 1.

```sh
python3 -I -c '
import hashlib, sys
B = b"<!-- adr-0009-proposed-spec:begin -->"
E = b"<!-- adr-0009-proposed-spec:end -->"
ls = open(sys.argv[1], "rb").read().split(b"\n")
b = [i for i, l in enumerate(ls) if l == B]
e = [i for i, l in enumerate(ls) if l == E]
if len(b) != 1 or len(e) != 1 or b[0] > e[0]:
    sys.exit("ADR-0009: need exactly one begin line before exactly one end line")
print(hashlib.sha256(b"".join(l + b"\n" for l in ls[b[0] + 1:e[0]])).hexdigest())
' docs/decisions/ADR-0009-no-heuristic-suggestion.md
```

<!-- adr-0009-proposed-spec:begin -->
````text
Amendments to spec/depmag_spec.md at 7b933f7b988a4e804f48f7d96f579db1d7af2a0f.
Each quotes the current text and gives its replacement in full. Line numbers
are that commit's.

A. §16 principle 9, lines 3461-3463.

Current:

9. Heuristics may suggest an ownership class; only the target-owning module,
   a version resolution, or an explicit user assertion may decide one. Go's
   `Main` flag never decides one — in a workspace every member is `Main`.

Proposed:

9. Only the target-owning module, a version resolution, or an explicit user
   assertion may decide an ownership class. Go's
   `Main` flag never decides one — in a workspace every member is `Main`.

B. §4.6, Rules, lines 859-862: the blank line and the bullet are removed and
nothing replaces them.

Current:

- every assertion that *removes* code from the external surface must be
  visible in output, together with how much it removed, quantified as below;

- `depmag` must be able to scaffold a starting configuration listing every
  `local` module with a suggested class and the evidence behind the
  suggestion;
- configuration is JSON. No YAML or TOML dependency is introduced.

Proposed:

- every assertion that *removes* code from the external surface must be
  visible in output, together with how much it removed, quantified as below;
- configuration is JSON. No YAML or TOML dependency is introduced.

C. §4.5, lines 820-824: heading and body replaced.

Current:

### 4.5 Heuristics suggest; they do not decide

A heuristic — shared path prefix, directory inside the analysis root, module absent from any proxy — may **propose** a classification in configuration scaffolding output. It may not apply one.

The difference between a suggestion a user accepted and an inference the tool made is the difference between an auditable number and a merely plausible one.

Proposed:

### 4.5 Heuristics neither propose nor assign a class

A heuristic inference about ownership, such as one drawn from a shared path prefix, a directory inside the analysis root or a module's absence from any proxy, supplies plausibility rather than an authoritative classification.

DepMag therefore neither proposes nor assigns an ownership class on that basis.

D. §13.1, line 2973.

Current:

 4a. ownership classification (target-owning modules, assertions, scaffolding)

Proposed:

 4a. ownership classification (target-owning modules, assertions)

E. §11, one row inserted after line 2786, the row whose first cell is
"`go.work` workspace, target spanning two modules". Applied only if the owner
chooses the row.

Proposed:

| modules carrying heuristic ownership cues | no heuristic classification | no class proposed or assigned on a cue: each `local` one listed unclassified with the reason it is local, a versioned one external by its version; an explicit pattern classifies exactly the modules it matches |
````
<!-- adr-0009-proposed-spec:end -->

*Measured* on 2026-11-09. Applied to `spec/depmag_spec.md` at `7b933f7` by exact
replacement, each current text found exactly once, A to D shorten the file
from 3512 lines to 3508, and E adds one. Only B changes a line count.
Measured with `diff -u` on the result: principle 9's third line is unchanged.

## ADR-0003's quotations of principle 9

*Inspected.* Two passages quote principle 9.

1. The section "The spec contradicted itself here, and the owner has now resolved it"
   (`docs/decisions/ADR-0003-matched-packages.md:597` at `7b933f7`) calls itself
   "Retained as the record of why the qualification exists"
   (`docs/decisions/ADR-0003-matched-packages.md:599` at `7b933f7`). It
   blockquotes principle 9, emphasis added: "Heuristics may suggest an ownership class"
   (`docs/decisions/ADR-0003-matched-packages.md:611` at `7b933f7`). Beside it,
   it blockquotes principle 8 as it read before ADR-0003 qualified it:
   "explicit assertion may move a versioned module out of the external"
   (`docs/decisions/ADR-0003-matched-packages.md:608` at `7b933f7`). §16 no
   longer has that wording.
2. Its *Specification impact* item for principle 8 prefaces its quotation of
   the deciders with "As written" (`docs/decisions/ADR-0003-matched-packages.md:974` at `7b933f7`),
   and quotes "or an explicit user assertion may decide"
   (`docs/decisions/ADR-0003-matched-packages.md:976` at `7b933f7`) one.

*Interpretation.*

- Both are historical quotations of the specification as it then stood.
  Neither is an operative requirement. A quotation stays a true statement of
  what the text said when the quoted text later changes.
- ADR-0003 uses principle 9 only for its deciders, as in
  "Principle 9 names the target-owning module as a legitimate decider"
  (`docs/decisions/ADR-0003-matched-packages.md:615` at `7b933f7`). The one
  cross-reference that depends on current wording, "already covered by principle 9"
  (`docs/decisions/ADR-0003-matched-packages.md:636–637` at `7b933f7`), also
  depends only on the deciders. Both stay true, because principle 9 keeps the
  target-owning module among them.
- *Measured* on 2026-11-09 at `7b933f7`, and re-run on 2026-11-11 at
  `f10656e`: the citation check's report counts no specification citation in
  ADR-0003, so the amendment moves no citation there.
- ADR-0003 already keeps principle 8's superseded wording as history in the
  same passage. Leaving principle 9's follows that precedent.

*Recommendation (proposal):* alternative 1. Neither outcome is accepted by
this record.

1. **Leave ADR-0003 unchanged (recommended).** Authority: the specification
   outranks Accepted ADRs (`GOVERNANCE.md`, *Authority*), so after the
   amendment §16's text governs. "Accepted ADRs explain why."
   (`docs/decisions/README.md:3` at `7b933f7`), and ADR-0003's explanation does
   not use the removed clause. This record, once Accepted, records the change
   and names both passages. Cost: a reader of ADR-0003 alone sees the old
   clause with no pointer to its removal.
2. **An owner-applied note in ADR-0003.** One paragraph inserted after line
   613, the end of the principle 9 blockquote, and nothing else changed. A
   candidate cannot make it: the gate refuses with
   "An accepted decision is changed by the owner directly, outside this gate."
   (`ai-governance/scripts/accept.sh:125` at `7b933f7`). The owner amended
   Accepted ADR-0007 in ADR-0008's adoption commit, `ee74901`, the precedent
   for applying it with the adoption of this record. Proposed text, with the
   adoption date filled in:

   ```text
   *Note added on the adoption of ADR-0009 (YYYY-MM-DD).* The quotation of
   principle 9 above is its text when this record was written. ADR-0009
   removed its first clause, "Heuristics may suggest an ownership class", and
   restated the rest as "Only the target-owning module, a version resolution,
   or an explicit user assertion may decide an ownership class." The deciders
   this record relies on are unchanged.
   ```

   The *Specification impact* quotation needs no note: "As written" already
   dates it.
3. **Rewrite the quotations to the current text.** Not recommended. ADR-0003
   would then misstate what the specification said when its decision was
   taken, and consistency would demand the same of its principle 8 quotation.
   The authority is again the owner's alone.

## Alternatives considered

### Alternative A — implement scaffolding

Meets §4.6 as written. It needs a command or flag, so §6.1's grammar, which
names only `surface`, `impact` and `who`, would be amended first. Rejected by
the owner's decision 5.

### Alternative B — exclude the requirement from the first release

Leaves a "must" unmet and unchanged in the normative text. Rejected by the
owner's decision 5.

### Alternative C — remove the obligation, keep the permission

Removes only §4.6's bullet. §4.5 and principle 9 would still permit a
suggestion that nothing asks for, keeping the suggest-then-accept model the
owner removed. Not proposed.

### Alternative D — other wordings of §4.5

- *One paragraph.* The rationale and the consequence joined into one sentence
  and one paragraph, ", so DepMag neither proposes nor assigns", shorten §4.5
  by two lines and move §4.6's first 34 lines. *Measured* on 2026-11-09, in
  the scratch clone of `7b933f7` described under *Implementation notes*: 222
  enforced citations then
  fail, against 217 for the proposed layout.
- *A sentence on configuration patterns.* "Applying the user's explicit
  configuration (§4.6) is not a heuristic: a pattern such as
  `example.com/company/*` is the user's assertion even though it matches by
  prefix." Not proposed, because the owner directed §4.5 to express only the
  surviving rationale. The line is already drawn: principle 9 and §4.3's last
  row name an explicit assertion as a decider, §4.6 defines the `/*` form, and
  the proposed §4.5 prohibits only a class drawn from a heuristic inference.
  If the owner wants the line restated in §4.5, this sentence is the wording.
- *No examples of cues.* The examples stay because they are the
  specification's only list of what counts as a heuristic, and the fixture
  uses them. "such as" marks the list as illustrative.

## Consequences

### Positive

- The specification no longer requires output that nothing produces.
- Principle 9 states only what decides a class.
- Every class traces to a decider recorded in `decided_by`, with no
  suggested-but-unapplied class beside it.

### Negative / tradeoffs

- A user with many `local` modules writes the configuration by hand. Patterns
  limit the cost: one `/*` rule classifies two modules in the committed
  fixture's case B, and four in `stagingmono` (`TestAStagingMonorepoNeedsItsConfiguration`,
  `internal/report/document_test.go:1288` at `7b933f7`).
- Line numbers below §4.6's removed bullet move, so the adoption commit
  repairs enforced citations. The measured count is under *Implementation
  notes*.

### Compatibility / migration

- *Inference* from the audit, which finds no production change: no command,
  flag, screen line or document field changes, `schema_version` included. No
  configuration changes meaning, and nothing migrates. The fixture's
  recorded outputs, captured from `7b933f7` and passing on `main` at
  `2789d95`, need no change for the amendment. They also hold the current
  behaviour of two open defects, D14 and D19, described under *Required
  fixtures*, which the amendment neither describes nor changes.
- The first-release record's scaffolding row is met only when the amendment
  is accepted and applied, not when this record is.

## Specification impact

- §4.5: heading and body replaced (C).
- §4.6: the scaffolding bullet removed (B).
- §13.1: step 4a's "scaffolding" removed (D).
- §16 principle 9: first clause removed, decider sentence restated (A).
- §11: one row added, if the owner chooses it (E).

## Required fixtures

### `heuristiccues`, on `main`

*Inspected* at `2789d95`. The coverage this record had planned was built by a
separate candidate and accepted before this record: the fixture, its recorded
outputs and its test were introduced in `a511fdf`, and accepted at `2789d95`,
which corrected the test's comment and the capture record. The
implementation and its data are the reference, and this record does not
restate them:

- the fixture, `internal/collect/testdata/heuristiccues`, whose package
  comment draws its graph and cues, with its two configurations
  `ownership-libs.json` (`corp.example/libs/*`) and `ownership-domain.json`
  (`corp.example/*`);
- the recorded outputs `A1.stdout` to `C2.stdout` and their `README.md` under
  `cmd/depmag/testdata/heuristiccues`, which give each invocation's arguments,
  the capture from a build of `7b933f7`, and the measurements behind the one
  substitution;
- `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` (`cmd/depmag/heuristiccues_test.go:105` at `2789d95`)
  and `TestDirectChildOutputReachesItsAssertion` (`cmd/depmag/heuristiccues_test.go:198` at `2789d95`);
- three registrations, each the entry "heuristiccues" on an existing line: in
  `impactTargets`, "heuristiccues" (`internal/collect/impact_test.go:405` at `2789d95`);
  in `printedTargets`, "heuristiccues" (`cmd/depmag/printed_test.go:58` at `2789d95`);
  and in `internal/corpusreport`'s `fixtureTargets`, "heuristiccues"
  (`internal/corpusreport/retention_test.go:140` at `2789d95`), which
  `TestFixtureTargetsAreTheImpactMatrix` holds equal to `impactTargets`.

### What the executable coverage establishes

*Inspected* in the test at `2789d95`:

- **A real subprocess.** `depmag` is built once for the host, and each of the
  ten invocations runs it as a child process from the fixture's root.
- **Whole outputs.** For every invocation the exit status is 0, stderr is
  empty, and stdout equals the recorded file byte for byte, screens and
  documents alike.
- **Controlled context and one placeholder.** Every invocation carries
  `--goos=linux --goarch=amd64 --cgo=0`, and `GOFLAGS`, `GOOS`, `GOARCH` and
  `CGO_ENABLED` are removed from the child's environment. Each recorded file
  holds `{{GOVERSION}}` exactly once, replaced by `go env GOVERSION` under
  `GOTOOLCHAIN=local`; nothing else is substituted.
- **A library target.** No package in the fixture imports the standard
  library, and the target is not a `main` package, so no standard-library
  package is loaded: the three `surface` screens print
  "stdlib packages loaded: 0" and no document holds a standard record.
  *Relayed* from the README's measurements of 2026-11-11, on darwin/arm64
  against builds of `7b933f7`: under go1.26.3, go1.26.8 and go1.27.1 the ten
  outputs differ in the version field alone, while a `main` target loads 30
  standard-library packages, one of whose records differs between go1.26 and
  go1.27. The README leaves the Linux bytes to CI. Those are the README's
  measurements, not the owner's. The owner accepted this coverage, library
  target included, at `2789d95`, which closes the standard-library question
  this record had left open, with no second placeholder.
- **The explicit-configuration cases.** A passes no configuration, and
  discovery, which reads only `.depmag.json`, finds none. B and C pass
  `ownership-libs.json` and `ownership-domain.json` with `--config`. As
  recorded in A2, B2 and C2: under B kit and wire are `first-party` by
  `assertion` and no other module moves; under C kit, wire, platform and svc
  are `first-party` by `assertion`; lib is `local`, `replace-local`, in all
  three.
- **The fixture's tree.** Every entry's type, permissions and path, and every
  file's SHA-256, are the same after each invocation as before it.
- **The child's own streams.** `TestDirectChildOutputReachesItsAssertion`
  runs the test binary as `depmag` with one line written straight to its own
  stdout, then to its own stderr, through the same capture and assertions.
  Each is rejected by its own assertion and by no other.

*Inspected* in the test comment at `2789d95`:
"B1 and C1 include the current behaviour recorded as open D14 in"
(`cmd/depmag/heuristiccues_test.go:75` at `2789d95`) `DEFECTS.md`, the
one-row assertion block printed without the overlap caveat §4.6 states
unconditionally, and A3 and B3 include the wording recorded as open D19,
which calls a `local` subject "not third-party code". Repairing either
updates the affected recorded files. *Relayed* from the message of
`2789d95`, which reports the owner's resolution of the fixture review of
`a511fdf`: the recorded files stay a baseline of current behaviour, D14 and
D19 included, and both product resolutions stay open. B4 is not among them:
its subject is first-party, where D19 says the stronger wording holds.
Neither defect concerns a proposed class, and this record changes neither.

*Note added by the commit that applies the owner's decision of 2026-12-19 on
DEFECTS.md D14.* D14 is resolved by amending §4.6, not the output: the overlap
caveat is required only where two or more per-rule rows are shown, so B1 and
C1, with one row each, stay as recorded. "Repairing either updates the
affected recorded files" no longer holds for D14; it still holds for D19.

### The depth of a `/*` pattern

*Inspected* at `2789d95`. §4.6's pattern language makes a `/*` pattern match
"a module path equal to the prefix, or beginning with" the prefix followed by
`/`, at any depth, and `MatchesPattern` (`internal/ownership/classify.go:467` at `2789d95`)
implements it as a prefix test. In the fixture, B's `corp.example/libs/*`
matches kit and wire one path element below its prefix. C's `corp.example/*`
matches platform and svc one element below, and kit and wire two below, so C
is the case that holds the pattern's depth: C2 records kit and wire
`first-party` by `assertion` under `corp.example/*`, and C1's bucket lists lib
alone. *Interpretation:* a `/*` limited to one element would leave kit and
wire `local` and change both recorded outputs.

*Relayed* from the semantic review of `2789d95`, through the owner's brief of
2026-11-11, and not measured in any session of this candidate: a mutation
restricting `/*` to one level passed `internal/ownership` and
`internal/collect`, while C1 and C2 rejected it. The accepted CLI test
catches that mutation, so this record files no defect.

### What it does not establish

- the output of an invocation the fixture does not run: another context,
  `--tests=include`, `who` on wire or platform, `impact` under B or C, or
  `who` or `impact` with `--json`;
- a heuristic acting only on a cue the fixture lacks: workspace membership,
  which existing tests below cover, or proxy availability, which the offline
  default cannot observe;
- a new command or output mode;
- that each recorded class is the one the specification decides. The files
  were captured, not derived; that they agree with §4.3 and §4.6 is this
  record's inspection, under *Source audit* and above;
- the absence of heuristic code anywhere, which no fixture can show.

### Existing tests reused

*Inspected* at `7b933f7`. The *measured* statements below come from these
commands, run in the worktree on 2026-11-10:

```sh
grep -l 'Unclassified local modules' cmd/depmag/testdata/whobaseline/*.stdout
grep -l 'Its ownership is not established' cmd/depmag/testdata/whobaseline/*.stdout
grep -l 'stdlib packages loaded' cmd/depmag/testdata/whobaseline/*
ls cmd/depmag/testdata internal/report/testdata
```

- `TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag/whobaseline_test.go:33` at `7b933f7`)
  compares exit status, stdout and stderr byte for byte for 36 `who`
  invocations on existing fixtures, under the same flags and the same
  placeholder. *Measured* by the first two commands: the bucket appears in
  seven of its text cases, 02, 03, 04, 05, 09, 13 and 15, and a `local`
  subject's answer in case 14. So it pins the bucket's complete text, and
  everything around it, on those `who` screens, and every case's stderr. It
  pins no `surface` or `impact` screen and no `surface` document, and nothing
  on this fixture's cues. At `7b933f7` it was the guard closest to the
  whole-output comparison `heuristiccues` now makes.
- `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload` (`internal/report/document_test.go:241` at `7b933f7`)
  holds the top-level keys of each document `documents` builds to §8.4's list,
  plus `surface`, plus `config` where one was selected. A top-level member
  added there fails it. This fixture is not among those documents.
- `TestEveryListIsEmittedAndEveryFieldIsPresent` (`internal/report/document_test.go:283` at `7b933f7`)
  holds every nested record of those documents to its key set, a module
  record to exactly `moduleKeys` (`internal/report/document_test.go:294` at `7b933f7`)
  plus `rules` under assertion.
- `TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom` (`internal/report/render_test.go:725` at `7b933f7`)
  checks, on every screen of the render matrix, that the bucket is present,
  says it is not counted, and names each `local` module. It checks by
  containment, so text added beside the bucket passes it.
- `TestWhoAnswersANonExternalSubjectEndToEnd` (`cmd/depmag/main_test.go:535` at `7b933f7`)
  answers subjects that are not external, `local` ones on `localboundary`
  among them, and fails with
  "an answered subject writes to stderr" (`cmd/depmag/main_test.go:560` at `7b933f7`)
  when one writes there.
- `TestWhoReadingsOfDifferentClasses` (`internal/collect/who_test.go:226` at `7b933f7`)
  reads the module `example.com/app/lib v1.0.0` on `mixedclass` as external.
  It is versioned under the target module's own path, `example.com/app`, so a
  versioned module under the target's own domain is already pinned there.
- `TestALocalReplaceToAVendoredForkIsListedAsUnclassified` (`internal/report/render_test.go:838` at `7b933f7`):
  an upstream path and real version replaced inside the tree stays `local`,
  listed with its replacement and the instruction.
- `TestAStagingMonorepoNeedsItsConfiguration` (`internal/report/document_test.go:1288` at `7b933f7`):
  four modules under the target module's own prefix, in the tree, are `local`
  without configuration, and one `/*` rule makes all four first-party.
- `TestAWorkspaceTargetInOneModuleMakesOnlyThatModuleFirstParty` (`internal/collect/firstparty_test.go:449` at `7b933f7`):
  a sibling sharing the target module's prefix and reported `Main=true` stays
  `local`, decided `workspace-member`.
- `TestFirstPartyClosureStopsAtLocalReplace` (`internal/collect/firstparty_test.go:251` at `7b933f7`),
  `TestDefaultsAreOrdered` (`internal/ownership/classify_test.go:149` at `7b933f7`)
  and `TestModuleReplacementStaysVersioned` (`internal/ownership/contract_test.go:21` at `7b933f7`):
  the default order and the replacement classes.
- `TestAVersionResolvedModuleIsExcludedByAnAssertion` (`internal/collect/versioned_test.go:19` at `7b933f7`)
  and `TestTheSameModuleIsExternalWithoutTheAssertion` (`internal/collect/versioned_test.go:66` at `7b933f7`):
  provenance against authorship, with and without the assertion.
- `TestEveryBasisAppearsInARealGraph` (`internal/collect/versioned_test.go:140` at `7b933f7`):
  all five `decided_by` values occur over real graphs.

*Measured* by the last command, on 2026-11-10 at `7b933f7`:
`cmd/depmag/testdata` held only the `whobaseline` directory, and
`internal/report` had no `testdata` directory. The record found no other
committed byte-exact output baseline then, so no committed expectation of a
complete `surface` or `impact` screen, or of a `surface` document. `main` at
`2789d95` adds `cmd/depmag/testdata/heuristiccues`, above. None of the tests
in this list runs this fixture's combination of cues, and none shows that no
heuristic exists elsewhere.

## Implementation notes

**Production code: none.** *Inspected*, as under *Source audit*.

**Matrix registry.** *Inspected* in `internal/docs/matrix_test.go` at
`7b933f7`:

- a row is keyed by "the verbatim text of its first cell"
  (`internal/docs/matrix_test.go:45` at `7b933f7`);
- each row is either registered against tests or on the gap list, never
  both, and a row that is neither fails with
  "is neither registered against a test nor on the gap list"
  (`internal/docs/matrix_test.go:795` at `7b933f7`);
- `testRefProblems`
  "checks that every registered test exists as a top-level"
  (`internal/docs/matrix_test.go:817` at `7b933f7`) Test function, in the
  package named;
- the gap list's length must equal `const gapBudget = 0`
  (`internal/docs/matrix_test.go:613` at `7b933f7`), and `budgetProblems`
  (`internal/docs/matrix_test.go:882` at `7b933f7`) fails it either way;
- raising the budget is "permitted for two causes only"
  (`internal/docs/matrix_test.go:590` at `7b933f7`): a demotion, or
  "a new row: §11 gains a row that is not registered"
  (`internal/docs/matrix_test.go:595` at `7b933f7`), each in a commit whose
  record names it.

A to D change no row, so they need no registry change. Row E needs its key in
the commit that adds it. *Measured* on 2026-11-09 against `7b933f7`: with E
applied and no registry change, `TestFixtureMatrixIsRegistered` fails on that
message; without E it passes, at 117 rows. *Inspected* at `2789d95`: an
entry whose row does not exist fails as well, an entry
"left behind when its row is reworded or removed" (`internal/docs/matrix_test.go:962` at `2789d95`).

**Row E and its registration.** *Proposal.* The routes this record listed
before assumed the coverage was still to be written. It is on `main`, so
adoption needs no gap-list entry, no change to the gap budget and no later
fixture candidate, and the record's earlier claim that one route needed them
no longer applies. If the owner chooses row E, the commit that adds it to §11
also adds its entry to the registry in `internal/docs/matrix_test.go`, keyed
by the row's first cell, "modules carrying heuristic ownership cues", and
naming `cmd/depmag:TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`.
Neither half can land alone: the row without the entry, and the entry without
the row, each fail the registry. The row is specification text, which only
the owner applies, so the entry is in the owner's commit; a candidate can
prepare its text. Choices inside the entry are the owner's:

- whether it also names `cmd/depmag:TestDirectChildOutputReachesItsAssertion`,
  which checks the first test's capture rather than the row;
- its reading, which the registry requires where the mapping is not obvious
  from the row text. Here the test holds recorded current output, not a
  derivation, and its bytes also carry open D14 and D19, which a repair of
  either would change without changing the registration.

If the owner declines E, the matrix needs nothing. Registering the test under
existing rows is optional, a reading the registry requires to be justified
"where the mapping is not obvious from the row text, the entry says why it holds"
(`internal/docs/matrix_test.go:24–25` at `7b933f7`).

**Citation maintenance.** *Measured* on 2026-11-09 in a full-history scratch
clone of `7b933f7`, with the amended specification copied in and
`go test -count=1 -v -run 'TestSpecificationCitationsAreTrue$|TestFixtureMatrixIsRegistered$' ./internal/docs/`.
The proposed text is unchanged since, so the figures stand. *Measured* on
2026-11-11: `git diff 7b933f7 2789d95 -- spec docs` prints nothing, so,
by inference and not re-measured, they hold for `main` at `2789d95` too. The unchanged
specification passes. The amended one fails the citation test on enforced
specification citations, every one citing a line below the removed bullet:

| Enforced record | A–D | A–E |
|---|---:|---:|
| `docs/decisions/PENDING-DECISIONS.md` | 51 | 52 |
| `docs/implementation/CORPUS-REGISTRATION.md` | 79 | 79 |
| `docs/implementation/CORPUS-RESULTS.md` | 32 | 32 |
| `docs/implementation/DEFECTS.md` | 54 | 55 |
| `docs/implementation/MATRIX-READINGS.md` | 1 | 1 |
| total | 217 | 219 |

The acceptance commit repairs them, as ADR-0008's adoption commit, `ee74901`,
did for its own amendment. Under A to D, report-only drift also appears,
failing nothing: ADR-0005 gains 22 reported problems, the first-release record
19, `CORPUS-REPORT-PLAN.md` 21, `MILESTONE-0006.md` 3, `MILESTONE-0011.md` 3,
`MILESTONE-0012.md` 2 and `CARRIED-FINDINGS.md` 1. ADR-0005 is Accepted, so
any repair there is the owner's. This record's own specification citations
describe the text it replaces, so after acceptance the report lists 34 of
them, under A to D and under A to E alike: *measured* in the same clone on
2026-11-10.

D25's citation of §4.5's line 822 still passes, because its paragraph names
§4.5 and line 822 stays in §4.5. Its sentence would then describe a
permission the specification no longer has, with no failure to show it.
Whether to annotate it is the owner's choice at acceptance.

**Decision index.** *Inspected:* "The index lists every record, whatever its status."
(`docs/decisions/README.md:12` at `7b933f7`), and each earlier Proposed ADR
was committed with its row. This revision adds this record's row, with
status Proposed:

```text
| [ADR-0009](ADR-0009-no-heuristic-suggestion.md) | No heuristic ownership suggestion, and no scaffolding requirement | Proposed |
```

**Wording the reviews raised inside the hashed text.** *Relayed* from the
reviews of `f098ed0`. Row E's "a versioned one external by its version" can
be read as covering `github.com/upstream/lib`, which is versioned and
`local`, or the asserted platform of case C. Principle 9's second proposed
line is a short wrap, kept so that its third line stays byte-identical.
Neither is changed here: either change alters the block and its hash, and
needs a fresh review of the new text. Both are listed for the owner.

*Inspected* against the recorded outputs at `2789d95`, and found to need no
change: row E's "each `local` one listed unclassified with the reason it is
local" holds of the bucket, on A1, A4, B1 and C1. The `who` answers for a
`local` subject, A3 and B3, state its class and `who`'s instruction to
classify it in `.depmag.json`, but no reason, which agrees with the row only
if "listed" means the bucket, as *Decision* item 2 reads it. A reading that every output shows the reason
would not hold of them. This too is listed for the owner.

**Other first-release workstreams.** Workstream 3 rewords two §11 rows and
merges duplicate keys, neither of which is row E. Workstream 4 amends §8.4's
"Nothing else is emitted" (`spec/depmag_spec.md:2360` at `7b933f7`) for a
producer field. That field would change the recorded documents A2, B2 and C2
of `heuristiccues`, and the `who` baseline's, so those files would be updated
deliberately in that workstream.

*Annotated at ADR-0010's adoption.* The forecast is not what was adopted.
ADR-0010 places the producer in §8.4's envelope and §7.6 and leaves "Nothing
else is emitted" as it was. Its owner selected the declared insertion for
these files: the `heuristiccues` recordings and the `who` baseline's files are
kept as captured, with their provenance, and the tests are to insert the
producer into the expectation before comparing. The comparisons this concerns
are all ten `heuristiccues` recordings, the seven screens as well as A2, B2
and C2, and the `who` baseline's. That reconciliation is part of ADR-0010's
implementation, which is outstanding.

*Annotated at ADR-0010's adoption.* The account of sources says the citation
check reads a specification citation at the tip whatever its pin, so that the
pins on this record's specification citations are for the reader. That was
true when it was written and stopped being true with the check accepted at
`4a5664a`: "A pinned specification citation is checked against that commit's
text and that commit's section index" (`docs/implementation/DEFECTS.md:1628–1629`
at `4a5664a`). This record's specification citations are all pinned to
`7b933f7`, and are now read there. This record is not among the check's
enforced records, so what the check finds in it is reported, not failed.

## Acceptance

The workflow separates five acts. Each is listed with what it needs. Their
order follows the workflow, and none is promised a number of owner steps.

1. **Accepting this Proposed record.** Taking this candidate through
   `ai-governance/scripts/accept.sh`, with the branch and the full tip SHA,
   once no blocking finding is open, puts this record and its index row on
   `main`. It accepts no semantics, amends no specification, and leaves
   §4.6's scaffolding requirement binding.
2. **Accepting the semantic decision.** The owner's explicit approval,
   recorded as this record's status set to Accepted with a dated adoption
   note. The owner makes that edit directly: the gate refuses a candidate that
   does, with "Only the owner accepts a decision, directly and outside this gate."
   (`ai-governance/scripts/accept.sh:137` at `7b933f7`).
3. **Applying the specification and any Accepted-ADR change,** in the same
   change as act 2:
   "If accepted, update the normative spec in the same semantic change."
   (`ai-governance/workflows/new-adr.md:5` at `7b933f7`), and
   "A decision becomes `Accepted` only by explicit human approval, together with the corresponding normative update to the specification."
   (`docs/decisions/README.md:7–8` at `7b933f7`). The gate refuses a
   specification change from a candidate,
   "apply governance changes directly as the owner"
   (`ai-governance/scripts/accept.sh:43` at `7b933f7`), and an edit of an
   Accepted ADR, such as ADR-0003's optional note:
   "An accepted decision is changed by the owner directly, outside this gate."
   (`ai-governance/scripts/accept.sh:125` at `7b933f7`). The same commit
   repairs the enforced citations the text moves and makes the registry
   change row E needs, or the checks fail at that commit.
4. **Fixture, test and registry coverage: integrated.** It is on `main` at
   `2789d95`, introduced in `a511fdf` with its three registrations and
   accepted at `2789d95`, before this record. What remains is row E's
   registry entry, if the owner chooses the row, in the commit of acts 2 and
   3, as *Implementation notes* describes.
5. **Production implementation: none needed.** The audit found nothing to
   change. Were a later finding to show behaviour contrary to the accepted
   text, it would be a separate implementation candidate under the workflow's
   "implement the smallest code change that satisfies them."
   (`GOVERNANCE.md:84` at `7b933f7`).

**Choices to settle before the semantic decision is accepted,** because each
changes what the commit of acts 2 and 3 carries:

- whether to add row E; if so, whether to reword it, and which tests and
  reading its registry entry carries;
- the optional §4.5 sentence on patterns, and any reflow of principle 9.
  Each changes the hashed text and needs a fresh review of it;
- ADR-0003's treatment. Only alternative 2 adds to that commit;
- the intended meaning of "their evidence". A meaning broader than the
  reason a module is `local` would need new text and its review.

**A choice that blocks nothing:** D25's annotation, which is record
maintenance at any time. None of the choices prevents act 1.

**Verification criteria:**

- the hash matches;
- the changed sections read as proposed;
- `make check` passes unpiped on a clean, full-history clone of each commit;
- the registry: row E, if added, registered in its own commit, and the gap
  budget still zero;
- `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput` and
  `TestDirectChildOutputReachesItsAssertion` pass with their recorded files
  unchanged;
- no production file changes.

**Owner choices this record leaves open:** row E, its wording and its
registry entry; ADR-0003's treatment; the optional §4.5 sentence; any reflow
of principle 9; D25's annotation; and the meaning of "their evidence".

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.

## Note — the recorded outputs after the owner's decisions of 2026-12-19 on D23 and D19

Added by the commit that applies the owner's decisions of 2026-12-19 on
DEFECTS.md D23 and D19. *Required fixtures*, under *What the executable
coverage establishes*, records that the recorded files stay a baseline of
current behaviour, D19 included, and that repairing D19 updates the affected
recorded files. It has: A3 and B3, whose subjects are
`local`, now carry the wording that decision chose. A1 and B1 changed too,
on D23, which this record does not mention: their table's overlap statement
names `AFF`. A4, B4, C1 and the documents A2, B2 and C2 are unchanged. The
fixture's README states which lines changed. The `who` baseline's case 14,
which this record names as a `local` subject's answer, was edited on D19
likewise; the comparison is otherwise as described.

## Note — the `who` baseline after the owner's decision of 2026-12-22 on D71

Added by the commit that applies the owner's decision of 2026-12-22 on
DEFECTS.md D71. The annotation made at ADR-0010's adoption to *Other
first-release workstreams* says the `who` baseline's files are kept as
captured, and the note above excepts case 14. Cases 10 and 11 are now
excepted too: lines 47 and 50 of `10.text.stdout` and line 40 of
`11.text.stdout` were edited on that decision, which writes a displayed
target ending in "." in double quotes where a sentence ends with it. The
baseline's README states which lines changed. No `heuristiccues` file was
edited on D71.

## Note — the recorded outputs' comparisons since ADR-0011

Added by the commit that applies the owner's patch for the release `v0.2.0`.
The first note above ends "the comparison is otherwise as described". Since
ADR-0011 the comparison also inserts `"target_locations": [],` into each
expected document, directly after its `target` member, beside the producer
insertion. The expected files were not edited for it.
`cmd/depmag/testdata/whobaseline/README.md`, *The target_locations insertion
(2026-11-27, ADR-0011)*, gives the rule. The comparison of the three
`heuristiccues` documents, A2, B2 and C2, makes the same insertion.

## Note — the recorded documents' comparisons since ADR-0016

Once ADR-0016 is implemented, every document carries `ownerless_origins`, and
each `surface` row `retained_origins`. The comparisons of the recorded documents
then insert both, as they insert `target_locations`. No recording of
`heuristiccues` is edited, and no screen there changes. Of the `who` baseline,
the implementation of ADR-0016 edits lines of cases 09 and 15, as ADR-0007's
exception for ADR-0016 says.

The annotation made at ADR-0010's adoption to *Other first-release workstreams*
says that the `who` baseline's files are kept as captured. Beside those lines and
the ones the notes above except, the implementation of ADR-0016 corrects the
"about" text of the baseline's `cases.json`, on the owner's decision, and no other
member of that file.

## Note — the removal condition of a sole owner since ADR-0017

Once ADR-0017 is implemented, the removal condition of a complete result with
one owner is excepted, and nothing else: its two lines in cases 01, 07, 11, 17
and 18 of the `who` baseline are edited, and that baseline's README is their
provenance. The statements above that other expected files are as captured, or
that the capture is their provenance, do not hold of these lines.

## Amended by ADR-0018

Once ADR-0018 is implemented, every document carries `tool_tags` and `gofips140`
and every screen a line for each, and nothing else changes: the comparisons
insert them, and no recorded file is edited.
