# ADR-0009 — No heuristic ownership suggestion, and no configuration scaffolding

**Status:** Proposed
**Date:** 2026-11-09

Drafted by an agent on `candidate/scaffolding-adr-20261109`, from
`7b933f7b988a4e804f48f7d96f579db1d7af2a0f`, which was `main` when it was
written. `Proposed` is the only status an agent may assign; only the owner
accepts (`GOVERNANCE.md`, *Authority*). This record amends nothing. Until the
owner accepts it and applies the specification text below, the current text
binds, §4.6's scaffolding requirement included.

Sources are marked where they are used: *inspected* (read at `7b933f7`),
*measured* (the command or file is named), *relayed* (the source is named),
*interpretation* and *proposal*. Every line citation describes `7b933f7`. The
citation check reads a specification citation at the tip whatever its pin
("A specification citation is always read" (`docs/implementation/DEFECTS.md:1624` at `7b933f7`)),
so the pins on specification citations here are for the reader.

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

*Interpretation.* "Their evidence" is read as the reason each module is
`local`, which DepMag already records: §4.4's bracketed basis on the screen and
§8's `decided_by` with §8.4's `replace` in the document. This record adds no
new evidence field. Reporting the cues themselves would be a new decision,
which the brief does not make.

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
heuristiccues: target ./cmd/app in module corp.example/svc   (proposed fixture)

module                   cue a guessing tool could read          class today  decided_by
corp.example/libs/kit    corp.example/ domain; dir ./libs/kit     local        replace-local
corp.example/libs/wire   corp.example/ domain; dir ./libs/wire    local        replace-local
github.com/upstream/lib  upstream path and v1.4.0; ./third_party  local        replace-local
corp.example/platform    corp.example/ domain; resolved v1.3.0    external     version
corp.example/svc         owns the matched package                 first-party  target

Current text: §4.6 requires a scaffold listing kit, wire and lib, each with a
suggested class; §4.5 and principle 9 permit a heuristic to propose one.
Current behaviour (measured below): no command scaffolds, and no screen or
document proposes a class.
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
   excluded from, with the reason it is `local`. Nothing is added to the screen
   or the document.
3. The deciders are unchanged: the target-owning module, a version resolution
   with its qualifications, and an explicit user assertion. Configuration,
   `/*` patterns included, applies exactly as it does today.

The facts this rests on are inspected and measured below: the analyzer
proposes no class and applies no heuristic, and one pattern classifies many
modules. The policy, that DepMag never guesses and the user decides, is the
owner's.

## Source audit

### Method

*Measured* at `7b933f7`. A search returning no match is not evidence of
absence, so the implementation conclusion rests on the paths read in full,
listed under *Implementation*, and the searches only located occurrences.

```sh
grep -n -i -E 'scaffold|suggest|propos|heuristic|guess|starting configuration|evidence behind|plausib|auditable' spec/depmag_spec.md
grep -n -i -E '\binfer|inference|evidence|classify these|unclassified|recommend|\bhint|auto-?classif|starting|template' spec/depmag_spec.md
grep -n -i -E 'scaffold|suggest|propos[ea]|heuristic' docs/decisions/ADR-000*.md
git grep -n -i -E 'scaffold|suggest|propos|heuristic|guess|recommend|starting config|evidence' -- '*.go' ':!**/testdata/**'
git grep -n -i -E 'scaffold|heuristic|suggested class' -- README.md docs/ ':!docs/decisions/ADR-000*'
```

### The specification

*Inspected.* Every relevant occurrence, and each unrelated one the searches
returned for "suggest", "propose", "infer" or "plausible".

| Site | Text at `7b933f7` | Kind | Disposition |
|---|---|---|---|
| §4.5 heading | "Heuristics suggest; they do not decide" (`spec/depmag_spec.md:820` at `7b933f7`) | active normative | replaced, C |
| §4.5 first paragraph | "may propose a classification in configuration scaffolding output" (`spec/depmag_spec.md:822` at `7b933f7`) | active normative, a permission | replaced, C |
| §4.5 second paragraph | "a suggestion a user accepted" (`spec/depmag_spec.md:824` at `7b933f7`) | active normative, the removed model's rationale | replaced, C |
| §4.6 *Rules* | "must be able to scaffold a starting configuration" (`spec/depmag_spec.md:860` at `7b933f7`) | active normative, an obligation | removed, B |
| §13.1 step 4a | "ownership classification (target-owning modules, assertions, scaffolding)" (`spec/depmag_spec.md:2973` at `7b933f7`) | active normative, implementation order | item removed, D |
| §16 principle 9 | "Heuristics may suggest an ownership class" (`spec/depmag_spec.md:3461` at `7b933f7`) | active normative, a permission | clause removed, A |
| §4.6 versioned-module bullet | "no heuristic may do it" (`spec/depmag_spec.md:853` at `7b933f7`) | active normative, a prohibition | unchanged; agrees |
| §4.6, end | "Never assume `same domain == first-party`" (`spec/depmag_spec.md:1155` at `7b933f7`) | active normative, a prohibition | unchanged; agrees |
| §4.3 | "Only the first two rows are decided by inference." (`spec/depmag_spec.md:654` at `7b933f7`) | active normative | unchanged; the new §4.5 is limited to heuristic inference so as not to contradict it |
| §4.3 | "No inference may." (`spec/depmag_spec.md:669` at `7b933f7`) | active normative | unchanged; agrees |
| §16 principle 8 | "provenance must not be promoted to authorship by a version resolution or a heuristic" (`spec/depmag_spec.md:3458–3459` at `7b933f7`) | active normative | unchanged; its "is principle 9's case" stays true |
| §8, `DecidedBy` | "Principle 9 is intact" (`spec/depmag_spec.md:1875` at `7b933f7`) | active normative, a cross-reference | unchanged; it rests on the deciders, which survive |
| §4.4 | "Classify these in .depmag.json to include or exclude them." (`spec/depmag_spec.md:815` at `7b933f7`) | reporting instruction; names no class | unchanged |
| §4.7 | "shipping a reviewable ownership configuration alongside the analysis" (`spec/depmag_spec.md:1161` at `7b933f7`) | active normative | unchanged; it is the owner's rationale |
| §6.4 | "with near candidates if cheap to compute" (`spec/depmag_spec.md:1560` at `7b933f7`) | unrelated: subject names | unchanged |
| §6.4 | "Subject kind is never inferred from path shape or slash count." (`spec/depmag_spec.md:1602` at `7b933f7`) | unrelated: subject kind | unchanged |
| §9.4 | "The typed arguments are retained for a suggested command." (`spec/depmag_spec.md:2570` at `7b933f7`) | unrelated: a printed command | unchanged |
| §11 | "the suggested command keeps the typed arguments" (`spec/depmag_spec.md:2786` at `7b933f7`) | unrelated: a printed command | unchanged |
| §14.3 | "Among plausible classes, prefer D, then B, then A." (`spec/depmag_spec.md:3134` at `7b933f7`) | unrelated: corpus target classes | unchanged |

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
  disambiguation commands are the unrelated "suggested command" of §9.4.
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
  (`internal/report/who.go:278` at `7b933f7`) include or exclude it. Both are
  the generic instruction, naming no class. The bucket is printed on the
  `surface`, `impact` and `who` screens, and `classCounts`
  (`internal/report/report.go:65` at `7b933f7`) prints only how many modules
  fell into each class. *Measured:* a search of the non-test report,
  command, collection and ownership code for output strings carrying a class
  name, every hit read, found none that names a class for a particular module.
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

*Limits.* This is a reading of the listed paths and one fixture's measured
output. It does not prove that no code anywhere computes a heuristic, and no
mutation testing was run.

## Amendment map

*Proposal.* The text is under *Proposed specification text*.

| Site | Change | Dependencies checked |
|---|---|---|
| A. §16 principle 9 | The first clause goes. The decider sentence is restated, "one" becoming "an ownership class", so that it keeps an antecedent. | Its `Main` sentence keeps every byte, and its last line is untouched. Principle 8's "is principle 9's case" and §8's "Principle 9 is intact" rest on the deciders, which are the same three. |
| B. §4.6 *Rules* | The scaffolding bullet goes, with the blank line before it, the only blank line inside the list. | The bullets either side, including the versioned-module bullet and its "no heuristic may do it", are untouched. Outside A, C and D, no text refers to scaffolding. |
| C. §4.5 | Heading and body are replaced. The body states only the surviving rationale and its consequence, in two paragraphs, so the section keeps five lines. | It is limited to heuristic inference about ownership, because §4.3 calls its first two rows decided "by inference". It prohibits proposing or assigning a class on that basis and no other computation. |
| D. §13.1 step 4a | "scaffolding" goes from the list. | Nothing else in §13 names scaffolding. §13.3's "ownership classification, pattern language, assertions" (`spec/depmag_spec.md:3009` at `7b933f7`) has no such item. |
| E. §11 | One new row for the fixture below. This is the owner's choice: without it the test is registered under existing rows, and the matrix states no "nothing proposed" invariant. | See *Implementation notes*. |

No other site needs amendment. The audit found no missing product decision
beyond the owner's choice on E and on ADR-0003.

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
four-backtick fence.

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

*Measured.* Applied to `spec/depmag_spec.md` at `7b933f7` by exact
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
- *Measured:* the citation check's report counts no specification citation in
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

- *One paragraph.* The same two sentences as one paragraph shorten §4.5 by
  two lines and move §4.6's first 34 lines. *Measured,* in the scratch clone
  described under *Implementation notes*: 222 enforced citations then fail,
  against 217 for the proposed layout.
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
  limit the cost: one `/*` rule classified two modules in the fixture below,
  and four in `stagingmono` (`TestAStagingMonorepoNeedsItsConfiguration`,
  `internal/report/document_test.go:1288` at `7b933f7`).
- Line numbers below §4.6's removed bullet move, so the adoption commit
  repairs enforced citations. The measured count is under *Implementation
  notes*.

### Compatibility / migration

- *Measured on the fixture, and inspected:* no command, flag, screen line or
  document field changes, `schema_version` included. No configuration changes
  meaning, and nothing migrates.
- The first-release record's scaffolding row is met only when the amendment
  is accepted and applied, not when this record is.

## Specification impact

- §4.5: heading and body replaced (C).
- §4.6: the scaffolding bullet removed (B).
- §13.1: step 4a's "scaffolding" removed (D).
- §16 principle 9: first clause removed, decider sentence restated (A).
- §11: one row added, if the owner chooses it (E).

## Required fixtures

### `heuristiccues`, a proposed fixture

*Proposal.* Built and measured in scratch only. It is not committed by this
candidate.

```text
internal/collect/testdata/heuristiccues/    module corp.example/svc, go 1.24
  go.mod                    requires corp.example/libs/kit v0.0.0,
                            corp.example/libs/wire v0.0.0,
                            corp.example/platform v1.3.0 and
                            github.com/upstream/lib v1.4.0; replaces kit with
                            ./libs/kit, wire with ./libs/wire and
                            github.com/upstream/lib with ./third_party/lib
  cmd/app/main.go           imports kit, wire, platform and lib
  libs/kit/                 go.mod (module corp.example/libs/kit), kit.go
  libs/wire/                go.mod (module corp.example/libs/wire), wire.go
  third_party/lib/          go.mod (module github.com/upstream/lib), lib.go
  vendor/modules.txt        the four requirements and three replacements
  vendor/corp.example/platform/platform.go, and copies of kit.go, wire.go
                            and lib.go: vendor mode, offline
  ownership-libs.json       {"ownership":{"first_party":["corp.example/libs/*"]}}
  ownership-domain.json     {"ownership":{"first_party":["corp.example/*"]}}
```

The graph has five modules and five non-standard packages, and every
dependency is a leaf. The configuration files are named so that discovery,
which looks only for `.depmag.json`, never selects them. Each arm passes one
with `--config`, in §4.6's own schema.

The cues are chosen against §4.5's examples and §4.6's "same domain" warning:

| Module | Cue | A guessing tool would say | Required |
|---|---|---|---|
| `corp.example/libs/kit`, `corp.example/libs/wire` | the target module's domain; a directory inside the analysis root; published nowhere | first-party | `local`, `replace-local` |
| `github.com/upstream/lib` | an upstream path and a real version, copied inside the analysis root | external, or first-party for being in the tree | `local`, `replace-local` |
| `corp.example/platform` | the target module's domain, resolved at a version | first-party | `external`, `version` |
| `corp.example/svc` | owns the matched package | nothing to guess | `first-party`, `target` |

Commands, run from the fixture root:

```text
A  depmag surface ./cmd/app
   depmag surface --json ./cmd/app
   depmag who ./cmd/app corp.example/libs/kit
   depmag impact ./cmd/app corp.example/platform
B  depmag surface --config ownership-libs.json ./cmd/app
   depmag surface --json --config ownership-libs.json ./cmd/app
   depmag who --config ownership-libs.json ./cmd/app github.com/upstream/lib
   depmag who --config ownership-libs.json ./cmd/app corp.example/libs/kit
C  depmag surface --config ownership-domain.json ./cmd/app
   depmag surface --json --config ownership-domain.json ./cmd/app
```

Expected classes and `decided_by`:

| Module | A: no configuration | B: `corp.example/libs/*` | C: `corp.example/*` |
|---|---|---|---|
| `corp.example/libs/kit` | local, replace-local | first-party, assertion | first-party, assertion |
| `corp.example/libs/wire` | local, replace-local | first-party, assertion | first-party, assertion |
| `corp.example/platform` | external, version | external, version | first-party, assertion |
| `corp.example/svc` | first-party, target | first-party, target | first-party, assertion |
| `github.com/upstream/lib` | local, replace-local | local, replace-local | local, replace-local |

In C, `corp.example/svc` takes `assertion` because an assertion that changes
nothing still sets the provenance (§4.3). `first_party_modules` stays exactly
`["corp.example/svc"]` in every arm.

Expected output, each block exactly as measured:

```text
A, the bucket on surface and on impact:

Unclassified local modules: 3     (not counted above)
  corp.example/libs/kit    [replace -> ./libs/kit]
  corp.example/libs/wire   [replace -> ./libs/wire]
  github.com/upstream/lib  [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.

B and C, the bucket on surface:

Unclassified local modules: 1     (not counted above)
  github.com/upstream/lib  [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.

B, the assertions:

  Ownership assertions
    corp.example/libs/*          first-party  (0 modules, 0 packages excluded)

    excluded in total          0 modules, 0 packages

C, the assertions:

  Ownership assertions
    corp.example/*               first-party  (1 module, 1 package excluded)

    excluded in total          1 module, 1 package

who on a local subject, kit under A and lib under B, the section in full:

Not a question about this subject
  `who` answers which third-party dependencies keep something reachable: the
  direct roots that keep the external packages and modules of this target
  reachable. This subject is not third-party code, so that question is not
  about it. Direct-root ownership is defined only for third-party code, so
  this subject has no owner set, which is not the same as having no owner.

  DepMag does not answer which of your packages import your own code, a
  `local` module or the standard library.

  Its ownership is not established. Classify it in .depmag.json to include or
  exclude it.
```

The bucket's last line is §4.4's generic instruction to classify in
configuration, and it names no class. A suggestion would name a class for a
particular module. Assertion 3 pins the whole block, so either a suggestion
added or the instruction removed fails it.

Assertions, each by membership:

1. In every arm, the module records are exactly the five above, each with the
   class and `decided_by` in the table. In B, `rules` on kit and wire is
   exactly `[{first_party, corp.example/libs/*}]`; in C, each assertion's
   `rules` is exactly `[{first_party, corp.example/*}]`.
2. Every module record's keys are exactly module, class, decided_by, version
   and replace, plus rules exactly when decided_by is assertion. The `local`
   records carry `replace.rel_dir` of `libs/kit`, `libs/wire` and
   `third_party/lib`, with `path_withheld` false.
3. The bucket, from its heading to the instruction, is exactly the block
   above for its arm, on `surface` and on `impact`.
4. The `who` answer for a `local` subject carries the section above exactly.
5. B: `applied_rules` is exactly the one rule, its exclusion and the distinct
   total are zero modules and zero packages, `unmatched_rules` is empty, the
   external surface is exactly the package `corp.example/platform`, as in A,
   and the screen carries B's assertions block.
6. C: `corp.example/platform` leaves the external surface, the rule and the
   distinct total exclude one module and one package, and the screen carries
   C's assertions block.
7. The fixture's tree is byte-identical after every arm: no configuration is
   written (§16 principle 30).

Wrong implementations each assertion catches. This is an *inference*: no
mutation was run.

- a class named beside or below an unclassified module, the scaffold output
  §4.6 required (3);
- a suggested class in the document (2);
- a "same domain" heuristic classifying kit, wire or platform first-party (1, A);
- an "inside the tree" heuristic classifying kit, wire or lib (1, A);
- an over-correction hiding the bucket or its reasons (3), or dropping the
  generic instruction as if it were a suggestion (3);
- an over-correction refusing a `/*` pattern as a heuristic (1, B and C);
- a pattern applied beyond its match, to lib as a neighbour of kit and wire
  in the tree (1, B);
- a starting configuration written into the tree (7).

### Measured against the unchanged implementation

*Measured* on 2026-11-09, offline: `depmag` built from `7b933f7` with
`go build ./cmd/depmag`, which stamped `vcs.modified=false`, under
`GOTOOLCHAIN=local`, `GOPROXY=off`, an empty `GOFLAGS`, and build, module and
temporary caches owned by the measurement. `go1.27.1` on darwin/arm64. The
fixture was written to scratch by a script and is not committed, so the
results are reproduced by recreating it from the tree above.

- Every arm exits 0, each status read unpiped in the shell that ran it.
- The classes, `decided_by`, `rules` and key sets are exactly those above.
- The A bucket is exactly the block above, on `surface` and on `impact`.
- B's and C's buckets and assertions are exactly the blocks above, and C's
  external surface is empty.
- The `who` answers for kit under A and lib under B are the section above,
  word for word. Each states only the class the module has, `local`, and
  proposes none. Under B, kit is answered "classified `first-party`".
- `depmag who ./cmd/app corp.example/platform` exits 2, because the name is
  both a package and a module, and prints the two disambiguating commands:
  the unrelated "suggested command" kind, which stays.
- A tree listing with SHA-256 of every file, taken before and after all the
  runs, is identical.

The proposed assertions hold on the current implementation, which is
expected: the amendment removes a promise nothing implemented. They are a
preservation check, not a test that fails today. The measurement shows that
these cues produce no suggestion and no class on these commands. It does not
show that no heuristic code exists. "a module's absence from any proxy" cannot
be observed offline, since the default path consults no proxy (§9.2): the
cue is present only in that nothing publishes kit and wire. The
workspace-member cue, `Main=true` on a sibling, is covered by existing tests
on `localboundary`, not by this fixture.

### Existing tests reused

*Inspected.* What each already pins, at `7b933f7`:

- `TestEveryListIsEmittedAndEveryFieldIsPresent` (`internal/report/document_test.go:283` at `7b933f7`)
  holds every module record of its documents, `local` ones included, to
  exactly `moduleKeys` (`internal/report/document_test.go:294` at `7b933f7`)
  plus rules under assertion. A suggested-class field in a document already
  fails it. It checks the envelope's top-level keys as well.
- `TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom` (`internal/report/render_test.go:725` at `7b933f7`):
  on every screen of the render matrix, the bucket is present, says it is not
  counted, and names each `local` module. It checks by `strings.Contains`, so
  text appended to a bucket line passes it, which is why assertion 3 is new.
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
- `TestWhoAnswersANonExternalSubjectEndToEnd` (`cmd/depmag/main_test.go:535` at `7b933f7`):
  a `local` subject is answered as reachable and classified `local`.

What none of them pins: the exact bucket text, a versioned module under the
target module's own domain, and one graph in which a pattern classifies the
cued modules it matches while an equally cued one it does not match stays
listed.

### Executable coverage after acceptance

*Proposal,* for the implementation candidate that follows acceptance. This
candidate changes no test or fixture.

1. Commit the fixture as above, under `internal/collect/testdata/heuristiccues`.
2. Add one end-to-end test in `cmd/depmag`, driven through `run` so that the
   `--config` and `--json` paths are exercised, asserting 1 to 7.
3. Register it for row E, or under the ownership-inference rows if the owner
   declines E.

## Implementation notes

**Production code: none.** *Inspected*, as under *Source audit*.

**Matrix registry.** *Inspected:* a row is keyed by "the verbatim text of its first cell"
(`internal/docs/matrix_test.go:45` at `7b933f7`), the registry must equal the
rows "in both directions" (`internal/docs/matrix_test.go:8–9` at `7b933f7`), the
gap list is empty and the budget is `const gapBudget = 0`
(`internal/docs/matrix_test.go:613` at `7b933f7`). A to D change no row, so
they need no registry change. E needs its key in the same commit that adds
the row. Either the row is registered against the new test, or it goes on the
gap list with the budget raised to 1, under the ratchet's cause
"a new row: §11 gains a row that is not registered" (`internal/docs/matrix_test.go:595` at `7b933f7`),
with the record naming the row and its specification commit. The candidate
that registers the test then lowers the budget to 0. *Measured:* with E
applied and no registry change, `TestFixtureMatrixIsRegistered` fails on
"is neither registered against a test nor on the gap list"; without E it
passes, at 117 rows.

**Citation maintenance.** *Measured* in a full-history scratch clone of
`7b933f7`, with the amended specification copied in and
`go test -count=1 -v -run 'TestSpecificationCitationsAreTrue$|TestFixtureMatrixIsRegistered$' ./internal/docs/`.
The unchanged specification passes. The amended one fails the citation test
on enforced specification citations, every one citing a line below the
removed bullet:

| Enforced record | A–D | A–E |
|---|---:|---:|
| `docs/decisions/PENDING-DECISIONS.md` | 51 | 52 |
| `docs/implementation/CORPUS-REGISTRATION.md` | 79 | 79 |
| `docs/implementation/CORPUS-RESULTS.md` | 32 | 32 |
| `docs/implementation/DEFECTS.md` | 54 | 55 |
| `docs/implementation/MATRIX-READINGS.md` | 1 | 1 |
| total | 217 | 219 |

The adoption commit repairs them, as ADR-0008's adoption commit, `ee74901`,
did for its own amendment. Under A to D, report-only drift also appears,
failing nothing: ADR-0005 gains 22 reported problems, the first-release record
19, `CORPUS-REPORT-PLAN.md` 21, `MILESTONE-0006.md` 3, `MILESTONE-0011.md` 3,
`MILESTONE-0012.md` 2 and `CARRIED-FINDINGS.md` 1. ADR-0005 is Accepted, so
any repair there is the owner's. This record's own specification citations
describe the text it replaces, so after adoption the report lists them too.

D25's citation of §4.5's line 822 still passes, because its paragraph names
§4.5 and line 822 stays in §4.5. Its sentence would then describe a
permission the specification no longer has, with no failure to show it.
Whether to annotate it is the owner's choice at adoption.

**Decision index.** *Inspected:* "The index lists every record, whatever its status."
(`docs/decisions/README.md:12` at `7b933f7`), and each earlier Proposed ADR
was committed with its row. This candidate's brief limits the tracked change
to this file, so the row is not added. The row, for the owner to authorize:

```text
| [ADR-0009](ADR-0009-no-heuristic-suggestion.md) | No heuristic ownership suggestion, and no configuration scaffolding | Proposed |
```

**Other first-release workstreams.** Workstream 3 rewords two §11 rows and
merges duplicate keys, neither of which is row E. Workstream 4 amends §8.4's
"Nothing else is emitted" (`spec/depmag_spec.md:2360` at `7b933f7`) for a
producer field. Assertion 2 pins module records, not the envelope, so a
producer field changes neither it nor its measured result.

## Acceptance

Two different acts, both the owner's, normally in this order.

1. **Accepting this candidate.** Taking it through
   `ai-governance/scripts/accept.sh` puts a Proposed record on `main`. It
   accepts no semantics, amends no specification, and leaves §4.6's
   scaffolding requirement binding.
2. **Accepting the decision.** By the owner, directly and outside the gate,
   which refuses a specification change and an Accepted status from a
   candidate alike, in one commit:
   - this record's status set to Accepted, with a dated adoption note;
   - the specification text above, A to D, and E if chosen, its hash checked
     with the command above;
   - the registry change E requires;
   - the enforced citation repairs measured above;
   - ADR-0003's note, only if alternative 2 is chosen;
   - D25's annotation, if chosen;
   - the index row, with status Accepted, if it was not added while the
     record was Proposed.

Then an implementation candidate adds the fixture and test and registers
them. Verification criteria: the hash matches; the changed sections read as
proposed; `make check` passes unpiped on a clean, full-history clone of each
commit; the registry and gap budget follow the ratchet's rules; the new test
passes with assertions 1 to 7; and no production file changes.

Owner choices this record leaves open: row E; the ADR-0003 alternative;
Alternative D's optional sentence; D25's annotation; and the index row for
this Proposed record.

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.
