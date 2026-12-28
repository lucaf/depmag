# Known defects

**This record has left active work.** Its existing citations are read at
`cb7d4ca9b63eecfcd250a5a71e95da65748d02cc`, tagged `archive/records-cb7d4ca`;
one that names another commit is read at that commit. None is checked or
rebased after that tag.

Verified defects in the implementation, each reproduced before being recorded.

This file exists because ADR-0003 r7 scoped two defects out of its own change
as "filed separately" when no filing existed anywhere in the repository. A
defect scoped out on the strength of a filing that does not exist is a defect
lost. Recording one here is what "filed separately" is allowed to mean.

An entry states what was measured, not what was inferred. When a defect is
fixed, move it to **Fixed** with the commit that fixed it and the test that
pins it; a defect list that outlives its fixes misleads the next session
exactly as a stale pending-decisions list does.

An entry states no count of anything in this file unless it names the commit
the count was taken at: the next edit to the file makes an unpinned one
false, and nothing re-measures it.

---

## Open

### D4 — The gate's signal-handling case never signals during verification

A governance-suite defect rather than a product one, recorded here because
this file is what "filed separately" is allowed to mean.

`ai-governance/scripts/test.sh` has a case whose purpose is that a signal
arriving while `accept.sh` runs `make check` must not leave `main` moved. Its
killer loop fires as soon as the target process exists, which is before the
gate reaches its check.

Measured by writing a sentinel from the slow fixture's own check script and
looking for it afterwards:

```text
VACUITY: the signal arrived BEFORE make check started   (three runs of three)
```

So what the case exercises is the trap during the precondition phase, where
`main` has not moved for reasons unrelated to the trap. It passes without
measuring the property in its heading.

Found while adding the decision-ledger freeze, which shifted the suite's
timing enough to expose a second, separate defect in the same case: the signal
was sent to the wrapper subshell rather than to the gate, so the gate survived
it, finished its check and merged after the assertion had already read `main`
and passed. That half is fixed — the background job now `exec`s the gate, so
the recorded pid is the gate itself — and it accounted for an intermittent
failure of roughly one run in twenty-five.

**Severity:** the boundary it claims to test is real and is tested elsewhere by
the acceptance gate's own re-checks; what is missing is coverage of the signal
window specifically. No product behaviour is affected.

**Fix designed, deliberately deferred.** The killer must wait for evidence
that the check started — the same sentinel used to measure this — before
signalling, rather than for the process to exist. Deferred because it is a
different case from the one being changed, and because a fix written in the
same breath as the measurement would not have been reviewed against anything.

---

### D5 — Declared network egress is not enforced, and the procedure that would catch it has no network probe

`GOVERNANCE.md` lists *"subprocess network access is off by default"* under
**Non-negotiable boundaries**, and `.claude/settings.json` declares:

```json
"network": { "allowedDomains": [], "strictAllowlist": true }
```

Measured on Claude Code 2.1.260, from a sandboxed `Bash` call in a governed
candidate session:

```text
$ git ls-remote https://github.com/cli/cli
400c0844954c8f42507b1d967c5bdcb1ee958a77   HEAD
exit=0
```

Git over HTTPS to github.com resolves and returns refs. Reproduced twice, on
separate turns of the same session.

**The measurement gap is the more serious half.** The requirement in
`ai-governance/enforcement/README.md` is stated for paths: *"For every path an
adapter declares read-only or unreadable, that the installed client refuses
it."* Network is declared in the same adapter and is not covered by that
sentence, and `ai-governance/enforcement/claude.md`'s probe list contains no
network probe at all — measured, zero occurrences of `network`, `egress`,
`curl` or `https` in that file. So `claude.measured`, which attests 2.1.260 on
2026-09-04, could not have caught this, and `make check-enforcement` stays
green while the boundary is open.

Per `GOVERNANCE.md`, *"enforcement claims require a deterministic mechanism and
a measured test on the installed client version"*. This boundary currently has
neither.

**Severity:** a boundary the contract calls non-negotiable does not hold. The
practical exposure is bounded — the model can be instructed not to use it, and
was not used for any work in the session that found it — but "off by default"
is a claim about a mechanism, and the mechanism is absent. It also means the
`--allow-download` offline contract of §9.2 rests on the Go environment
variables alone, not on a sandbox that would stop a download regardless.

**Not a product defect.** Nothing in `internal/` or `cmd/` is implicated; this
is the client adapter and its conformance evidence.

**Fix has two parts, and the second is the one that lasts.** Establish whether
the declared allowlist is honoured by the installed client at all, and if it is
not, stop declaring it as enforcement. Then add a network probe to
`claude.md`'s procedure and to `codex.sh`, so the next version bump re-measures
it. Deriving the probe from the declared allowlist — as
`ai-governance/scripts/test.sh` already does for paths — is what keeps the two
from drifting apart.


### D10 — A review that never ran and a review that found nothing are the same observation

A governance-suite defect rather than a product one, recorded here for the
reason D4 gives: this file is what "filed separately" is allowed to mean.

Structurally it resembles D4 — a report whose surface reading cannot
distinguish *verified* from *not verified* — but the resemblance stops at the
shape, and the difference matters. D4 is a measured, reproducible vacuity: a
sentinel showed, three runs of three, that the case passes today without
exercising the property in its heading. The first instance recorded here was
not that: it is a **near miss**, in which the safeguard worked — the failure
was signalled and was caught — and the general case beyond it was, when this
entry was first written, a foreseeable-risk argument and nothing more.

**That is no longer the state of the evidence.** The paragraph this entry
originally closed with — *"No such case has been observed"* — is false as of
the measurement in *The silent case, measured* below, which found seven of
them in one milestone. The original sentence is quoted above rather than
silently deleted, because what it was wrong about is the point: the entry
predicted a failure mode it could not yet show, said so, and was overtaken
within one milestone by the very case it described.

**The near miss, measured in the session that filed this entry.** A fresh
semantic review of `57c92ad` was dispatched and terminated early. Its
completion notification carried three fields, quoted here as they arrived:

```text
status:  failed
summary: ... terminated early due to an API error: session limit
         (error type rate_limit, HTTP 429, request id req_011Cemzie...)
result:  I need the full ADR, the governance doc, the referenced spec
         sections, ADR-0002/0003, the defects/milestone files, the reach
         test file, and the fixtures. Requesting all of them now.
```

Those three fields are the whole of what was measured. Everything below is
reasoning from them.

The `result` field is the review — it is what gets read, relayed and acted
on. It carried no error marker, no findings, and a sentence in ordinary
reviewer prose. Read on its own it is a review that raised nothing, which is
exactly what a clean review looks like. That the reviewer had not yet read
anything is an inference, not a field value: the payload asks for files rather
than reporting on them.

**What the narrow case is, and why the general one is worse.** Here `status`
did distinguish the two, and the failure was caught by reading it. Checking
`status` does not close the defect. A reviewer that dies *after* emitting some
findings returns a partial list; a reviewer that dies after emitting every
finding it was going to emit returns a complete one; both carry
`status: failed`, and neither payload says which happened. Conversely a
reviewer that completes but silently skipped half its mandate returns
`status: completed` and a short finding list, which is indistinguishable from
a thorough review of a clean diff. Nothing in the result states what was
actually covered, because nothing requires the mandate to be stated in a form
that can be checked against the result.

**The silent case, measured.** Recorded on `main` in the reviewer-budget
change `91c79df`, whose commit message is the source for every figure in this
paragraph. It says "one milestone" without naming it; that it was step 7
(MILESTONE-0005) is an inference from the commit landing directly after that
milestone's work, not something the measurement states. The notifications
themselves are review transcripts, which `GOVERNANCE.md` keeps out of the
repository. Over that one milestone,
**21 reviewer dispatches**: 10 returned nothing usable, and **seven of those
were turn-cap truncations that returned `status: completed`** with a one-line
preamble as the whole result. That is exactly the case the paragraph above
called worse than the near miss and could not then exhibit: a payload
indistinguishable *by `status`* from a clean review of a clean diff, with the
one field that caught the first instance reading `completed`. Not
indistinguishable by every means: a person reading such a result can see that
a review of a substantial diff has come back as a sentence. How these seven
were in fact noticed is not something `91c79df` records, and is not claimed
here. The claim this entry makes is about what a *checkable field*
distinguishes, and nothing more. All seven
succeeded on a plain resume, so the budget was the constraint and not the
work; the remaining three of the ten were rate limits, which fail loudly
(`status: failed`, HTTP 429) and are the first instance's shape, not this
one's.

Two things follow that the original entry got wrong in the author's favour.
The failure is not rare: seven in twenty-one dispatches, in what was then
the only milestone for which anyone had counted - see the second-milestone
paragraph below, which this sentence predates. And it
is not caught by reading `status`, because these seven set `status:
completed` — the field the first instance's handling relied on. The repair
applied on `main` was to raise the turn budgets and split the reviewer model
quota (`8739bd6`, `91c79df`), which removes this milestone's *cause*. It
does not make a truncated review distinguishable from a clean one, so the
defect stands.

**A second milestone, counted - with a caveat that limits what it shows.**
Step 9 (MILESTONE-0008) is the second milestone anyone has counted, and it is
counted from this session's own dispatch notifications rather than from a
commit message, so unlike `91c79df`'s figures nothing in the repository
reproduces it. Counted at `db02dbf`; the session was still running, so these
are lower bounds and a later reader should expect the true figures to be
larger, not smaller.

**Four turn-cap truncations returning `status: completed`**, each whole
`result` field a fragment of a sentence mid-task - "All clean. Now let's grep
the diff for 'unique'", "Now Presentation item 3", "Now let's add the
remaining follow-up items (4, 5, 6)", "`make check` passes... Now stage by
explicit path and commit". **Six HTTP 429s returning `status: failed`**,
across three distinct quotas (a per-model limit, a weekly limit, a session
limit) and both reviewer models. No denominator is given: dispatches that
returned usable work were not counted at the time, and a rate this entry
cannot support is exactly what its own subject warns against.

**The caveat is the important half.** All four truncations were *implementer*
dispatches. The silent case this entry is about is a *reviewer* returning
`status: completed` with nothing usable, and this milestone does not exhibit
one: every reviewer dispatch here either returned a substantive review or
failed loudly with a 429. So the four confirm that turn-cap truncation still
returns `completed` on a second milestone, and they do **not** independently
confirm the reviewer-side case `91c79df` measured. What caught all four was
not a field but a habit - checking the working tree for uncommitted changes
with no commit - and that proxy exists precisely because an implementer's
work leaves a trace on disk. A reviewer's does not, which is why the
reviewer-side case remains the one with no check at all.

One of the four inverts the others and is worth naming: the agent stopped one
step *after* committing, while its report was still being written. Its
`result` field said it was about to stage and commit; the tree said the
commit existed and was clean. The field said unfinished, the disk said done,
and neither alone was right.

**Why the contract does not catch it.** `GOVERNANCE.md`'s *Reviews* section
requires that every candidate "receives a fresh independent review at
completion", makes obtaining it the responsibility of whoever declares the
task complete, defines what a blocking finding is, and defines how one is
resolved. It defines no evidence that a review *ran*. Its own closing sentence
is the general statement of this defect:

> Nothing verifies that any of this happened. Like the criterion it replaces,
> it binds the agent that follows it and is invisible to the gate.

That sentence is written as an accepted limit on enforcement. What this entry
adds is that the limit is not only invisible to the gate: it is invisible to
the *author*, who is the one party the contract does rely on, and who is
reading a payload that looks the same either way. The completion criterion
"no review required at completion is missing" is checkable only by an agent
that already knows which reviews it dispatched and what each was asked to
cover, and neither of those is recorded anywhere the next session can read.

**Severity.** A missing review is precisely the failure the *Reviews* section
exists to prevent, and this is a silent way to produce one. It cost nothing
here: the status was read and the review was re-dispatched. (That the re-run
returned substantive findings is visible in this branch's history — `57c92ad`
to `63e5b7b` is a non-blocking finding of that re-run being repaired — but it
is not established by the notification above.) What caught it was attention,
not procedure, and attention is what the contract elsewhere refuses to count as an
enforcement mechanism — *"No document may claim unattended safety merely
because an agent was instructed to behave."*

**No fix proposed here, deliberately.** Whether the contract should require a
review to restate its mandate, or require the party declaring completion to
record dispatch-and-result pairs, is a governance change.
`GOVERNANCE.md`'s *Governance changes* section puts those outside an ordinary
candidate session and requires a statement of the realistic failure prevented
and the lines it costs, proof that no existing native mechanism already solves
it, conformance tests on every supported client adapter, a fresh neutral
governance review, and explicit owner acceptance. None of that is done here,
and a defect record carries the question rather than answering it. The same
section's last rule applies to any eventual fix: add machinery only when the
failure is realistic, material, and cheaper to prevent than to handle
manually. In the first instance the manual handling was reading one field;
for the seven measured since it was not, since those seven set that field to
`completed` — which is the argument for the fix being something other than
"read `status`", and is the reason this entry stays open with no fix
proposed.

### D11 — Claims written down as measured without anyone running the check:
twice about `go list`'s behaviour, five times as a running tally, three
times as a measurement taken before the edit that invalidated it, and four
times under a criterion never stated

A governance-suite defect rather than a product one, recorded here for the
reason D4 and D10 give: this file is what "filed separately" is allowed to
mean.

**Instance 1.** `MILESTONE-0005.md`, written at `2e13867`, recorded as a
"Known follow-up": *"`E_X` is a multiset, not a set, on a duplicated
adjacency entry... Unreachable via `go list` today — `build()` in
`collect.go` constructs each package's `Imports` from `go list`'s own
`Imports` field, which is not documented or observed to repeat."* The claim
was false: `go list -deps -test` itself produces exactly this duplicate for
a package whose in-package `_test.go` file imports something the production
file already imports (filed as B1, fixed at `84dee41`). The follow-up
survived from `2e13867` through `0616e55` — every intervening commit on this
branch, across several independent review rounds, some of which reviewed
this exact file — until a scratch fixture built directly against `Collect`
during a subsequent review measured the real graph and found the duplicate.
Nobody had built the fixture the claim was about; the claim reasoned from
the absence of documentation rather than from an attempt to reproduce the
shape.

**Instance 2.** The commit that fixed instance 1 (`84dee41`) itself
introduced a second unmeasured claim: three comments and the commit message
stated, with the word "measured" attached, that `go list -deps -test` sets a
test variant's `Imports` to `p.Imports++p.TestImports`. The true order is
`p.TestImports++p.Imports` — verified against `cmd/go`'s own source
(`$GOROOT/src/cmd/go/internal/load/test.go`) and against this branch's own
`dupimport` fixture, whose raw JSON directly shows the `TestImports`-first
order. This one survived one commit rather than several: introduced at
`84dee41`, corrected at `915cea9`, one review round later. The claim's
origin: a prior semantic review stated it, a later coordinating pass relayed
it without checking, and the implementing pass wrote it down as measured
without checking either — three parties, none of whom read `cmd/go`'s
source, which is what finally caught it and is one `grep` deep. The
counter-evidence was not even that far away: `84dee41`'s own commit message
states the false order and, four lines later, quotes the measured JSON that
contradicts it — `Imports = ['corp.example/e', 'testing', 'corp.example/e']`
— which `p.Imports++p.TestImports` (`[e] ++ [e, testing]`) does not produce
either; it was transcribed adjacent to the claim and read past.

**Instance 3: five running tallies, stated as measured figures.** The same
failure mode as instances 1 and 2, on a different class of claim, in the same
milestone's record. A *running tally* is a count that moves as work proceeds —
tests, review rounds, commits — and every one below was written as a
statement of fact about the repository at the moment it was written. Measured
here, at the commits named, by counting the artefacts themselves:

1. **The constructed-graph test count.** `MILESTONE-0005.md` at `2e13867`:
   *"`internal/reach/reach_test.go` carries 12 constructed-graph tests in
   total"*. Measured at that same commit: the file has 16 `func Test`
   declarations, 10 of them `DirectRoots` tests. 12 is neither figure, under
   either reading of what was being counted.
2. **That count's own decomposition.** `aac22e6` corrected the headline to
   *"10 `DirectRoots` tests"* — which is right — and attached a parenthetical
   naming 6 retained tests plus an unclassified-module guard plus two order
   tests: 9, against a stated 10. Found by the round-3 review and recorded in
   `9684724`'s commit message; re-counted here from `aac22e6`'s own text.
3. **The review-round tally.** `aac22e6`'s intro: *"This record covers five
   commits: the initial implementation, and three rounds of repair"*, and
   *"Across all three review rounds every reviewer independently found..."* —
   while the same paragraph names findings from two rounds (B1–B5, B6–B9).
   `9684724`'s review recorded it as reporting a round that had not run at
   the commit that wrote it; the internal mismatch between "five commits",
   "three rounds" and the four repair commits the list then held is visible
   in the text itself.
4. **The Commits list, stated as complete twice while incomplete.**
   `0616e55` had to "complete commit list"; at `7e10210`'s parent the list
   still ended at `84dee41` while `417c5da` and `915cea9` were already
   ancestors (`git merge-base --is-ancestor` confirms both), which `7e10210`
   then repaired. An earlier draft of the same section had named `095917e` as
   its own recording commit — a hash the amend that wrote it invalidated, so
   that object exists on no branch, as the section now says of itself.
5. **This entry's own figure.** D11 as first filed stated that instance 1
   lived for *"five review rounds"*. `7709366` removed it as *"a figure
   nothing in `docs/` records"*. The record of the defect committed the
   defect, in the same class of claim, one commit after filing it.

What separates this instance from a bookkeeping nuisance is that
`MILESTONE-0005`'s own intro had already diagnosed it — *"this document does
not restate a per-round tally, because that tally is exactly the kind of
claim earlier drafts of this record got wrong on the very next edit"* — and
item 5 was written after that sentence existed, in the file that cites it —
`DEFECTS.md` rather than `MILESTONE-0005.md`, which is the point rather than
an exception to it.
The failure mode is not ignorance of the rule. It is that a tally reads like
a fact and costs nothing to type, while checking it costs a `grep` nobody
budgets for.

**Instance 4: six repair rounds on one candidate, and a second mechanism
this entry did not previously name.** On `candidate/step9-module-accounting`,
the implementation commit was followed by **six** repair commits
(`git rev-list --count 63faee3..4d9b87b` = 6). Attribution below is by
`git log -S` on the offending phrase, not by recollection.

- **Round 1** (`4f04d4c`) repaired three false claims in the implementation
  commit and *missed a fourth instance of the very claim it was repairing*,
  in a file it edited. A miss, not a new claim.
- **Round 2** (`aee20af`) introduced the `-count=5` mislabel and two
  line-number citations, all three first appearing there.
- **Round 3** (`f0f94c5`) introduced an account of Go's map-iteration
  seeding and a claim about §6.2's table structure, both first appearing
  there and both false.
- **Round 4** (`77f89ed`) introduced a figure in its commit message and one
  false sentence in a file - O3's "external by §3.4's definitions rather than
  by anything §6.2 says", which round 5 corrected, §6.2 tying `LOST` and
  `SHARED` to an external count through `REACH`'s "(= LOST + SHARED)". An
  earlier draft of this bullet cleared round 4 of file-level inaccuracy; that
  was wrong.
- **Round 5** (`45173b0`) introduced a 100-column comment line, which
  falsified its own commit message's claim that every over-length line
  remaining was pre-existing.
- **Round 6** (`4d9b87b`) introduced a metric-less figure in its message:
  against `1ff8d27`, "each file adds none" of `model.go`, `impact.go` and
  `impact_test.go` over-80-column comment lines. Reviewed after the fact:
  true counting runes (0 to 0 for `impact.go`), false counting bytes (3 to
  5), and the message named no metric - see the third mechanism below.

So the rate is not "every round", and stating it that way was this entry's
own first draft getting the tally wrong again - corrected here before
committing, by running the command above rather than counting from memory.

**The standard this list applies, stated because two drafts applied two.**
A claim counts here when it was **checkable and wrong at the time it was
written** - the check existed, was not run, and would have refuted it. Round
4's "§6.2 says nothing" sentence qualifies: §6.2's text was on disk, and
reading it refutes the sentence.

Rounds 3, 5 and 6 each also wrote sentences into files saying the §3.5
question was open and the owner's to decide - "the decision is still open"
(`45173b0`, removed at `41464a6`), "not one §3.4 already settled"
(`4d9b87b`, removed at `41464a6`), and round 3's "only the owner can write
the answer into it" (`f0f94c5`), which round 5 removed for the OPPOSITE
reason, that naming "the answer" pre-judged toward "no", replacing it with a
wording that then ran to round 7. An earlier draft of this paragraph said
round 7 deleted all three; `git log -S` on each phrase refutes that, and the
correction is recorded here rather than made silently.

Those sentences are **deliberately not counted**, and the earlier draft that
counted round 6's alone applied a standard it did not apply to the other two.
The ground is the standard above, applied directly. That standard asks
whether a check existed that would have REFUTED the sentence, and when these
were written none did: the rank-1 text was itself in conflict - §3.5's stale
one-line definition against §3.4's restriction and §3.5's own worked example -
and ADR-0004, Accepted, recorded the question as "deliberately not decided
here". Reading the sections on disk yielded a contradiction, not a
refutation, which is why three rounds and every review pass over them landed
on the wrong side of it. The owner's ruling is what resolved the conflict, in
rank-1's favour; that the ADR note is itself in error follows from the ruling
and is this repository's derivation of it (O3's Repair 2), not something the
ruling stated.

(Stated carefully because an earlier draft of this paragraph put ADR-0004
"above any agent's reading of the spec", which inverts `GOVERNANCE.md`'s
order - the specification is rank 1 and Accepted ADRs rank 2, and a reading
is how rank 1 gets applied rather than a rank of its own. Left standing, a
later session could have read this record as licensing "the ADR outranks the
spec", which is the D13 error restated.) What the rounds did miss is the §3.4/§3.5 chain, and that
is filed as **D13**, which is the entry for a specification defect and its
misreading. Counting it here as well would make D11 the entry for every error
of any kind, which is what makes an entry useless.

**Three mechanisms, and only one of them is what instances 1-3 describe.**

*Never measured at all.* The map-seeding account, the §6.2 table structure,
and the inference from "no fixture gives one root six or more modules" to
"the nondeterminism was never exercised" were each written without the check
being run. That is instances 1 and 2 exactly, on new subject matter.

*Measured, but before the edit that invalidated it.* Round 2's two citations
were computed against the file as it stood **before** that same commit's own
edit to that file, and were wrong on arrival. Round 5's line-length claim was
true when measured and false when committed: deleting a parenthetical joined
the remainder into a 100-column line, so "every over-length comment line
remaining is present at `1ff8d27`" described a state the edit had already
left behind - written in the paragraph that cites this defect.

*Measured, after the edit, under a threshold never stated.* Rounds 4, 5 and
6 each reported a count of over-long comment lines, and each used a different
criterion without naming it: bytes over 82, bytes over 80, runes over 80.
These files carry `∩`, `⊆`, `§` and `−`, so a line can be 82 bytes and 76
runes, and the metrics disagree by several columns per line. Round 4's
"three ... and the two" (`77f89ed`, quoted and refuted by round 5 as "8 and
4" under a different unstated criterion) and round 6's "each file adds none"
are each true under one criterion and false under another, which makes them
neither verified nor refuted as written - a reviewer re-running the check
gets a different number and cannot tell whether the claim or the method is at
fault. An earlier draft of this paragraph attributed round 4's figures to
round 5, contradicting the criterion mapping in the sentence above it and
committing this entry's own defect inside the paragraph filing it; corrected
after review, by `git log -1 --format=%B` on each round rather than from
memory.

That two reviews raised this one round apart, each proposing the metric the
other had not used, is recorded from those reviews' reports; like D10's
figures above it is not reproducible from anything in this repository, and is
stated here as an observation rather than as a measurement a reader can
re-take.

This is not the ordering error and not an unmeasured claim: the measurement
was taken, and taken at the right time. What is missing is the predicate. A
count is a claim about a set, and naming the set is part of stating the
count.

**A fourth occurrence, in the commit repairing the paragraph that defines
this mechanism.** `e95bb39`'s
message reported "measured in BOTH metrics, runes over 80 and bytes over 80 -
neither record and none of the three Go files gains a line under either". The
script behind it excluded headings, and the exclusion was not stated:
`PENDING-DECISIONS.md` gains one runes-over-80 line in that commit, the
deliberately widened O3 heading. Naming two metrics and omitting the third
predicate is the same defect in a more careful disguise, and it was committed
in the paragraph defining the mechanism. Commit messages cannot be rewritten;
this paragraph is that one's correction. Its sibling error is recorded with
it: the same message's "Not changed, and why" says a horizontal rule "stays
as it is", and the diff adds it - a claim about the commit's own content,
contradicted by the commit.

The second is new relative to instances 1-3, and unlike them it names a fix
rather than a standard. Here the method was right and was actually used - the
author grepped, counted, compared line sets - and the ordering was wrong. A
claim about the state of a file is a claim about its state **after** the last
edit to it, so the measurement belongs after that edit and not before the
first. That is mechanical, costs the same grep run later, and a reviewer can
re-run it. Whether to require it anywhere is a process question this entry
does not answer, per its closing paragraph; what it records is that "state
the figure more carefully" cannot be the missing ingredient for this class,
because the figure was measured.

**Severity.** Neither of the first two instances produced a wrong shipped
answer on its own —
instance 1 was a false claim of unreachability that concealed a real defect
until it was independently reproduced; instance 2 was a false claim about
mechanism attached to a fix whose correctness did not depend on it
(`slices.Compact` after `model.SortIDs` is order-independent). What both
share is the failure mode: a specific, checkable claim about Go toolchain
behaviour was written down as "measured" without anyone running the check,
and in instance 1 that let a real product defect live across several
independent review rounds before an unrelated investigation happened to
reproduce it. Instance 3 produced no wrong shipped answer either, and is the
more instructive one for that reason: the claims were about the repository
itself, so checking any of them required no reasoning about the Go toolchain
at all — only counting what was on disk — and they were still wrong five
times across one milestone's records (four in `MILESTONE-0005.md`, one in this
file). Instance 4 produced no wrong shipped answer either — every false claim
in it was prose beside code the reviews found correct — and it is where the
entry stops being only about carelessness: half of its claims were measured,
and measured against a state the next edit discarded.

**One of three questions is now answered; two are not.** This entry named three
process questions for the owner: whether a "measured" claim must name the
invocation or source location it was checked against, whether relaying a prior
review's finding must be marked as relayed rather than restated as newly
measured, and whether a durable record may state a running tally at all.

The first is decided and applied. All five canonical roles under
`ai-governance/roles/` now carry: "A claim stated as measured must name what was
run — the command, the file, or the commit it was checked against. A claim you
cannot name a check for is stated as an inference, not as a measurement."
`ai-governance/scripts/test.sh`'s loop over `CANON_ROLES` asserts it, so a role
that drops the rule fails `make check` by name rather than drifting silently.
Applied in 47c42bc and 0ef5a78.

The other two remain open, and so does this entry. The rule is a writing
standard, not a mechanism: an agent can still name a check it did not run, which
is instance 1's failure exactly. What it removes is the case where no check is
named at all, so a reader cannot tell measurement from inference. The one thing
instance 3 settles is unchanged: "state the figure more carefully" has already
been tried, five times, in the document that recommends against stating it.

**A fourth mechanism, which that rule does not reach.** The rule catches a
claim stated as measured with no check named. It does not catch a claim that
something is absent or cannot happen with no check or proof given: such a
sentence names no measurement, so it never presents as one. On
`candidate/who-reverse-ownership` there were three, each false, and the owner
counts two repair rounds spent on them. (1) "No fixture reaches a
standard-library package from its target ...", in a comment in
`internal/report/who_test.go` at `65aa057`, and in the author's report there;
refuted by both reviewers of `65aa057` (`cgo` and `twotargets` reach
standard-library packages, as do `dupimport` and `testseeds` under
`--tests=include`). (2) "no fixture has a package whose path differs from its
module's while that module is a root", in the author's report at `65aa057`
and never in the repository; found false, through `vendorplain`'s
`corp.example/auth/jwt`, by the author's own check in the round that produced
`f1cbe0e`, run only after the coordinator directed that such claims be
verified - no reviewer caught it. (3) A comment in `internal/reach/who.go` at
`2029d37` gave a false account of why mixed classes would not arise - "a
package belongs to the module with the longest path prefixing its own, so
when module P is in the build, package P belongs to module P" - and a false
reason for writing no separate mixed-class branch: the rule was "Stated over
every reading, so it holds whatever class each has", which the author's report
there put as "the rule is stated over every reading, so it needs none". Built
from `2029d37` and run on a copy of `mixedclass`, `who ./cmd/app
example.com/app/lib` printed a `--package` command that exits 2 with the O4
refusal. The semantic reviewer of `2029d37` found this with the build now
committed as `internal/collect/testdata/mixedclass`. As first committed at
`795ec79`, this paragraph showed a coordinator's paraphrase, "Mixed-class
ambiguity cannot occur", as a quotation, and ran the false account and the
false reason together; both are corrected here - a paraphrase shown as a
quotation, in the entry about claims made without a check, was the entry
committing its own defect. Whether the rule should extend to negative claims
is governance work for the owner; this paragraph records the gap and does not
change the role contracts.

### D12 — Concurrent reviewers share the author's candidate worktree, so the candidate's own `make check` is not a quiet-tree measurement

A governance-suite defect rather than a product one, recorded here for the
reason D4, D5 and D10 give: this file is what "filed separately" is allowed to
mean.

**The shape.** A governed candidate session runs in a linked worktree, and a
subagent it dispatches runs in that same working directory — there is one tree,
not one per agent. Every review role is declared with `Bash`:
`.claude/agents/code-reviewer.md`, `semantic-reviewer.md`,
`fixture-reviewer.md` and `corpus-analyst.md` each declare
`tools: Read, Grep, Glob, Bash`, and `implementer.md` declares no `tools` key
at all and therefore carries the full set. That is deliberate rather than an
oversight: `ai-governance/roles/code-reviewer.md` requires every blocking
finding to "include a minimal reproduction or counterexample when practical",
which is what puts a build, a `go test` run or a scratch fixture in a
reviewer's hands instead of leaving the finding hypothetical. D11's instance 1
records exactly such an artefact — "a scratch fixture built directly against
`Collect` during a subsequent review" — and it is what found a real defect.

So while the author runs `make check` to satisfy `GOVERNANCE.md`'s
*Verification* criterion, a concurrently dispatched reviewer may be compiling,
testing or writing files in the same tree. The author's tree is not quiet, and
nothing tells the author that it is not.

**Measured this week:** a reported `make check: OK` was contaminated that way
and had to be retaken on a quiet tree with no reviewer running. Recorded as
observed in the session where it happened, and reported by the owner; the
transcripts that carry it are review transcripts, which `GOVERNANCE.md` keeps
out of the repository, so no reproduction is taken here and none is claimed.
The structural facts in the paragraphs above and below are checked against the
files named, and are separable from that one observation.

**What is NOT at risk, and it is the larger half.**

- *Nothing accepted.* `accept.sh` does not trust the candidate worktree's
  verdict at all. It creates a pristine detached worktree of the exact approved
  tip and runs `make check` there
  (`git worktree add --detach "$VERIFY_WT" "$TIP"`, then
  `make -C "$VERIFY_WT" check`), for the reason its own comment gives:
  "ignored or stale artifacts in the candidate worktree cannot influence the
  verdict". The figure that gates `main` is therefore taken on a tree no
  reviewer can reach.
- *No silent acceptance of a reviewer's stray file.* Before that, the gate
  walks `git worktree list --porcelain` and, for every worktree that is this
  candidate by branch or by HEAD, refuses on a non-empty
  `git status --porcelain`: "candidate worktree ... has uncommitted changes not
  contained in the approved tip". An untracked reviewer artefact left in the
  tree fails the gate loudly. (`git status --porcelain` does not list ignored
  files; those are covered instead by the pristine-worktree verification
  above.)

**What IS unreliable.**

- *The candidate's own mid-flight signal.* `GOVERNANCE.md` states "`make check`
  passes from a clean candidate" as a completion criterion, and the author is
  the only party who observes it at that moment. The gate re-establishes it
  later on a tree of its own, which is why the damage is bounded — but between
  those two points the author is reporting a measurement taken on a tree shared
  with processes the author does not control, and reporting it as evidence.
- *`git add -A` sweeping a reviewer's file into the commit.* This one is not
  caught by the dirty-worktree check above, because once the file is committed
  it *is* contained in the approved tip. It would have to be caught by reading
  the diff.

**Severity.** No product behaviour is affected, and nothing that reached `main`
is in question. What is affected is a governance signal that reads as evidence
and is not — the same family as D4 (a case that passes without exercising the
property in its heading), D5 (a boundary declared without a mechanism) and D10
(a review whose result cannot be told apart from one that never ran). D12 is
the author-side instance: the author's own verification, which the contract
does rely on, is measured on a tree the contract also invites other agents to
write to.

**No fix proposed here, deliberately.** Whether reviewers should be dispatched
into their own worktrees, denied `Bash`, serialised against the author's
verification, or simply required to state what they ran, is a governance
question. `GOVERNANCE.md`'s *Governance changes* section puts those outside an
ordinary candidate session and requires a statement of the realistic failure
prevented and the lines it costs, proof that no existing native mechanism
already solves it, conformance tests on every supported client adapter, a fresh
neutral governance review, and explicit owner acceptance. None of that is done
here, and a defect record carries the question rather than answering it.

### D15 — `Summary` labels `Counts.Packages` "packages reachable", and that set is a proper superset of `Reachable(T, G)`

`internal/report/report.go:45` (`packages reachable`) prints:

```go
fmt.Fprintf(w, "  %6d packages reachable\n", c.Packages)
```

`c` is `Result.Counts`, and `internal/collect/collect.go` increments
`Counts.Packages` once per entry appended to `Result.Packages` — the adjacent
pair `res.Packages = append(res.Packages, *p)` / `res.Counts.Packages++`, lines
618–619 at `c98835d` — so `Counts.Packages == len(Result.Packages)`: every
package the collection carries. `internal/model/model.go:755-756` (`PROPER
superset of Reachable(T, G)`) — text this candidate wrote, and re-measured there
against `testdata/matchednotreachable` — says so in as many words:

> `Result.Packages` is every package the collection carries, and that is a
> PROPER superset of `Reachable(T, G)`.

So the label names `Reachable(T, G)` over a set the same repository states is
strictly larger. `model.Counts`'s JSON tag carries the same word — the
`Packages` field of `model.Counts` in `internal/model/model.go` is tagged
`json:"packages_reachable"` (line 801 at `c98835d`) — so the defect is in the
name of the fact and not only in one line of prose.

This is the class R5 repaired one file away, where `impact`'s "Reachable
packages" label was scoped to `R_X`. It was found while re-reading that repair.

**Not this candidate's.** Measured at `c98835d`, content-anchored rather than
by line number: `git log -L 29,29:internal/report/report.go c98835d` attributes
the `fmt.Fprintf` above to commit `fcbebad` ("Collect the target-scoped package
graph"), which added it, and `git merge-base --is-ancestor fcbebad af4f92b`
succeeds — so the line predates this candidate's base and has not been touched
since. The candidate did write the `model.go` sentence that makes the
mislabelling legible; it did not write the label.

**Correction (round 3).** This paragraph previously argued the same point from
`git diff af4f92b 28b14e5 -- internal/report/report.go`, saying the line
"appears in that diff only as unchanged context". It does not appear in that
diff at all: piping that diff to `grep "packages reachable"` exits 1, because
the line falls outside every hunk's context window. The diff does change the
file (step 10 extracted `buildContext`, `configuration`, `classCounts` and
`assertions`); it simply says nothing either way about this line. The `git
log -L` evidence above is both correct and stronger, and replaces it.

**Severity: low, and currently unobservable.** Measured by
`grep -rn 'Summary(' --include='*.go'` over the worktree: the only callers of
`report.Summary` are its own definition and `internal/report/report_test.go`.
No command in `cmd/depmag` calls it, so no user-facing screen prints the line
today. It becomes observable the moment `Summary` acquires a caller, or the
moment §8's JSON emission (step 16) ships the `packages_reachable` key.

**The second trigger has been overtaken, not fired.** Step 16's `surface`
document shipped (MILESTONE-0012) and carries no `packages_reachable` key:
§8.4 emits no count of a list the document carries, and `Counts.Packages` is
the distinct `path`s of the `packages` records. The key was a struct tag on
`model.Counts`, never a name the specification declares, so the records were
stale and §8.4 has no gap. Only the first trigger, a caller for `Summary`,
remains.

**Filed, not fixed.** The repair has a real choice in it — relabel the line and
the JSON key, or narrow the count to `Reachable(T, G)` and accept a second
differently-scoped figure that `model.go`'s comment above argues against — and
`packages_reachable` was taken for a §8 emission name, which it is not (above).

**Stale since `997938a`, for a different reason.** §13.1 step 14 aggregates
`Result.Counts` by underlying package path (§10.3), so `Counts.Packages` is
the number of distinct package paths in `Result.Packages`, and equals
`len(Result.Packages)` only on a load with no test variant. On
`testdata/testseeds/app ./a` under `--tests=include`, six module-owning nodes
are five paths (`TestReportedPackageCountsAggregateVariantsByPath`). The
label defect stands: on `testdata/matchednotreachable ./cmd/app`, which loads
no test variant, nothing in this entry's argument changes.

### D21 — The citation check is enforced on five files; the rest of `docs/` carries a backlog (closed, not planned)

**Closed as not planned, by the owner's decision of 2026-12-28,** with the
follow-up below that proposed to enforce `CARRIED-FINDINGS.md`. Enforcing the
rest of `docs/` would mean repairing citations in records that describe past
work, and in Accepted ADRs, which this change may not edit. Measured at
`cb7d4ca9b63eecfcd250a5a71e95da65748d02cc` with
`go test -count=1 -v -run TestSpecificationCitationsAreTrue ./internal/docs/`:
1,412 problems in 24 files, 647 of them in ADRs. The check now covers only
`MATRIX-READINGS.md`'s citations, and no longer reports on other files; the
comment on `enforced` in `internal/docs/citations_test.go` states the rule
for citations. The text below is kept as it stood before this decision.

`TestSpecificationCitationsAreTrue` (`internal/docs/citations_test.go`) reads
every backticked `path:N`, `path:N–M` and bare `:N` under `docs/`. A bare
`:N` continues the nearest file citation before it in its paragraph, and one
with none is reported. Bare line numbers in prose are not citations and are
untouched, which is what D6's own numbering rule requires of them.

- **A specification citation** must name lines that exist and are not blank
  or a bare code fence, and must carry what the record claims about them: a
  quoted phrase that is in them, a `§` containing them, or the §16 principle
  number they name. A false quote is reported even when the section anchor
  holds.
- **Any other cited file** — Go code, scripts, ADRs, the records themselves
  — is resolved in the repository. A bare basename resolves to the file its
  paragraph already cited by path, then to that name at the repository root,
  then to the one file of that name outside `testdata/` and `vendor/`; an
  ambiguous or absent one is reported. A bare `README.md:N` here resolves at
  the root, although five files outside `testdata/` have that name. Only `.md`,
  `.go`, `.sh`, `.json`, `.mod` and `.work` targets are read: a citation of
  `Makefile` or a `.yml` file is matched by nothing and reported by nothing. The
  cited lines must exist and not be blank, a lone brace or a bare fence, and
  the citation must carry a quoted phrase or a code span found in them: the
  span immediately before it, which also covers an unbroken run of citations
  after it, or the one opening a parenthesis immediately after it. A citation
  with neither fails, as an unanchored specification citation does. In a Go
  file the span is nearly always the symbol, written as the line spells it.
  Comment markers and string concatenation are folded before comparing.
- **A pinned citation of lines**, the specification's included, is a claim
  about a commit and is read there with `git show`. The pin is what the
  scanner's `pinAfter` pattern matches after the citation, an "at `<commit>`"
  in lowercase hex; a commit named beside a citation in any other way does not
  pin it. A bare `:N` with a pin of its own is read at that commit; one with
  none takes the pin of the file citation it continues. In a full clone, a
  commit it does not have fails. Two checkouts cannot read a pinned commit, and
  there a pin is counted, not failed: a shallow clone that lacks the commit
  ("shallow clone"; it reads and asserts the pins it does hold), and a checkout
  with no `.git` at all, such as the `git archive` export an apply is verified
  in ("no repository"). The summary line, which `go test -v` prints and a
  passing `make check` does not, says how many and why. Any other reason a pin
  cannot be read, a blobless partial clone's among them, fails. So in an
  export, or a shallow clone holding none of the pinned commits, "`make check`
  passes" asserts nothing about pinned citations; the author's `make check`,
  the acceptance gate and the CI checkout, which fetches the whole history, are
  where a pin is asserted. A pinned specification citation is checked against
  that commit's text and that commit's section index.

The check is enforced on `docs/implementation/DEFECTS.md`,
`docs/decisions/PENDING-DECISIONS.md`,
`docs/implementation/MATRIX-READINGS.md`,
`docs/implementation/CORPUS-REGISTRATION.md` and
`docs/implementation/CORPUS-RESULTS.md`, and all five are green; the
third was added by the owner's direction of 2026-09-27. That direction named
this entry's heading and this enumeration as the present-tense statements of
the bound to update; the presence-assertion line below was a further one,
found in applying it, so the direction's list was not exhaustive. The fourth
was added from its first draft, by the owner's brief of 2026-10-10 for the
corpus registration's first batch. The fifth was added in `49069dc`. Every
other file under `docs/` is scanned and reported per file and per class.
Repairing the two records' citations, most of them other authors' text, was
the commissioned work: the brief's item 4 overrode its standing rule 4, "list,
do not fix", for those two files, and the owner has ruled that reading
correct.

**The backlog, one item.** Measured with
`go test -v -run TestSpecificationCitationsAreTrue ./internal/docs/` at
`250cb96`: 259 problems in six files —
`MILESTONE-0007.md` 5 (code), `MILESTONE-0009.md` 5 (3 spec, 2 code),
`MILESTONE-0010.md` 4 (code), `MILESTONE-0011.md` 54 (11 spec, 25 code,
1 record, 17 continuations with no file before them),
`PILOT-OBSERVATIONS.md` 11 (2 spec, 3 code, 6 record) and
`PILOT-REGISTRATION.md` 180 (7 spec, 105 code, 59 record, 9 continuations).
`MILESTONE-0009.md`, `MILESTONE-0011.md` and the two pilot records were
already failing on specification citations before code was read.
`MILESTONE-0011.md` was in neither the brief's backlog list nor the earlier
text of this entry: it was found by the run, not carried. `make check`
does not print any of this, because the report is a `t.Logf` on a passing
test.

**Filed, not fixed.** Widening enforcement is a repair pass over those six
files, not a change to the check.

**What green means.** Every citation carries an anchor and no anchor is false,
not that every citation is exact to the line: a section anchor holds anywhere
inside its section, and a code span anywhere inside a cited range. On the drift
the check exists for that is enough: the check as it stood at `687b318`, before
code was read, run against `docs/` and `spec/` at `e8659a0` — the revision whose
citations a reviewer found stale by reading — reports 40 problems, 34 over the
62 specification citations then in this file and 6 over the 9 in
`PENDING-DECISIONS.md`. Those 40 are of five kinds, not only drift. Measured by
a reviewer at `7aa1db9`, before code was read: inserting one line anywhere in
the specification stales at least one citation at 2,938 of 2,953 insertion
points, and the check catches every one; shifting an individual citation by ±1
to ±20 left 36 to 48 of the 75 then in this file reporting nothing, because a
section-only anchor is satisfied anywhere inside its section. Quoting the phrase
a citation stands for is what closes that, one citation at a time.

**Not repaired, from the reviews of `700c034` and `7aa1db9`.** The quote
anchor is positional — it reads the phrase immediately before or after the
citation — so a quotation set a few words away, or in single quotes, is not
recognised. A citation inside a four-space indented code block is scanned
rather than skipped, which is noise, not a gap. Two token spellings are
matched by nothing and reported by nothing: two citations inside one
backticked span, and a token split across a line break. `filepath.Ext` is
case-sensitive, so an uppercase `.MD` rename drops a file from the walk —
caught for the enforced records by the presence assertion, not for the
report-only ones. Filed, not measured: the comment above
`TestTheEnforcedSetIsWhatItClaims` begins "An empty `enforced` disables the
check and every other test here still passes"
(`internal/docs/citations_test.go:1882–1883`), and a code reviewer of `82d854e`
read `TestPinnedCitationsInEachKindOfCheckout` as failing in a full clone
when no enforced record carries a pin, which an empty set gives. That is a
reading, not a run; nobody has measured it. It predates `82d854e`, and it
becomes a CORRECTNESS finding if a measurement shows it false.

**Two gaps, named and not closed.**

- *A cross-reference by name inside a record.* D24 points at D25's *The
  predicate, measured at four sites* by its heading, and nothing checks that
  the heading still exists. A line citation into a record is checked; a
  reference to a heading by name is not.
- *Prompts.* A citation in a prompt or a review request is not a file in the
  repository, and no check can read it. The mitigation is to quote the cited
  line beside the number. The owner reports that two stale citations were
  caught that way in the session that asked for this extension; that is
  relayed, not measured here.

**Follow-up of 2026-11-04, queued: enforce `CARRIED-FINDINGS.md`.** Filed
on the owner's direction, through the brief of 2026-11-04: a proposal to
move `docs/implementation/CARRIED-FINDINGS.md` from report-only into the
enforced set. It is not applied, and this entry stays open.

- Reported for `bb53f56fcc646e37b9ecd655b601e77db463a6fb`: 47 code
  citations, zero problems.
- Requirement: promotion keeps true the current unpinned references into
  `internal/docs/citations_test.go`, among them this entry's citation of
  the comment above `TestTheEnforcedSetIsWhatItClaims` and
  `MATRIX-READINGS.md`'s citations of the check's comment, the enforced
  list, the walk and the presence assertion. The owner's direction: "Do not require squeezing new
  entries onto existing lines merely to avoid citation maintenance."
- Relayed by the owner from the semantic review of
  `8766e0e48986e392a30ea49d0ae485e1e4530c24`: a private prototype that
  added the ledger on new lines, without rebasing the referring citations,
  failed on three citations, or on four with an additional comment line.
- The enforced slice contains five records, including
  `CORPUS-RESULTS.md`, while its preceding explanation describes four and
  does not mention `CORPUS-RESULTS.md`
  (`internal/docs/citations_test.go:44–59` at
  `066d527d6b3e8790fa83cea27a682058d0c69272`).
- The task that implements the promotion establishes the remaining
  requirements and performs the final validation.

**The backlog, counted 2026-12-22.** On the tree of the commit that adds this
paragraph, the report-only files carry 706 citation problems in 20 files:
400 in 8 ADRs, 176 in `PILOT-REGISTRATION.md`, 66 in
`MILESTONE-0011.md`, and 64 in the other 10. By kind they are
189 of the specification, 317 of code, 172 of records and 28 the scanner
could not read. The figure is the sum of the "problems" the check prints for
each file (`go test -count=1 -v -run TestSpecificationCitationsAreTrue
./internal/docs/`). An earlier count of 171, relayed, is an old snapshot whose
method was not recorded, so the two are not compared. The backlog is not part
of the release gate of `v0.2.0`, by the owner's brief of 2026-12-22.

### D27 — A configuration read error prints an absolute path, and an overlay outside the root prints a blank one

Two paths, filed as one entry on the owner's ruling. Both found by the code
review of `34878dc`; the measurement below is this entry's own.

**The read error.** `load` wraps the read error under the configuration's
locator, `fmt.Errorf("%s: %w", describe(r, analysisRoot), err)`
(`internal/ownership/config.go:232` at `ac2266c`). The locator withholds the path of a
configuration outside the analysis root; the wrapped `*PathError` prints it
anyway, inside the root or out.

**The blank path.** An `-overlay` or `-modfile` file outside the analysis root
is recorded with an empty path and its digest, and the build-context block
prints the empty path as it is: `overlay: %s (%s)`
(`internal/report/scope.go:47`), and `modfile: %s (%s)` (`:44`). Nothing says
why the path is missing, where the configuration block says
`outside the analysis root` (`internal/report/scope.go:193`).

Measured at `6f40195` on go1.27.1 darwin/arm64 with a binary built from that
commit, in a scratch git module (not committed) that is the analysis root,
with `outside/` beside it. `<abs>` redacts the scratch directory, the same
string on every line:

```text
$ chmod 000 locked.json
$ depmag surface --config locked.json ./...
depmag: --config:locked.json: open <abs>/app/locked.json: permission denied
(exit 2)
$ chmod 000 <abs>/outside/locked.json
$ depmag surface --config <abs>/outside/locked.json ./...
depmag: --config:c1c6001d: open <abs>/outside/locked.json: permission denied
(exit 2)
$ GOFLAGS=-overlay=<abs>/outside/ov.json depmag surface ./...
  overlay:  (c1d6e504ebc120c1)
(exit 0)
```

In the second run the locator's hash withholds the path and the error prints
it beside the hash.

**Waits on O8.** Whether an absolute path in a diagnostic is a defect is how
far "An absolute path never appears in output, on any path, success or
failure." (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`)
reaches, which `PENDING-DECISIONS.md` O8 leaves open, as for D26. The path
is against the completion criterion (`GOVERNANCE.md:#`, "no machine-local path or secret enters output or committed configuration") either way, read
literally. Under the owner's reading of 2026-10-07 (D43), the criterion
excepts a filed or ruled path, and this one is filed; that reading settles
neither of O8's questions. The blank
path prints no path, so O8 does not reach that half. It is presentation on
the premise that withholding the path is right, and no specification sentence
states that premise: §2.2.1's "recorded by identity (canonical relative path
and content digest), never by absolute path" (`spec/depmag_spec.md:195-196`) is
silent on a file outside the analysis root. What pins the withholding is
`cfe0bf4`'s test, `{"../o.json", ""}` (`internal/buildctx/buildctx_test.go:216`).
What `effective_context` carries for such a file in a document is also
undecided: MILESTONE-0011's field sweep leaves `buildctx.FileRef` out.
Since the owner's ruling of 2026-10-04 the document emits `modfile` and
`overlay`, with `rel_path` null for such a file, as §8.4's null-not-omitted
rule requires (an earlier candidate omitted it; both reviews of `76c61fe`
held that §8.4's exceptions are closed). That says how a withheld path is
written, not whether it should be withheld, which is still this question.

**ADR-0011, 2026-11-27.** The read-error half is not a defect: an error
message may show any path, and §4.6 now says that an error the operating
system reports about the file may show its path (ADR-0011, D2 and N9). The
blank-path half stays open as a question of presentation, now on a stated
premise: a result shows a `-modfile` or `-overlay` file outside the analysis
root only by its digest, with `rel_path` null in the document (ADR-0011, D2;
§9.4), so the path is withheld as required, and what this entry still asks
is how the screen says so. Runs 6 and 16 of `cmd/depmag`'s
`TestOutsideTargetsAndTypedPathsFixture` pin that neither stream carries
such a file's path.

*Note added by the commit that applies the owner's decisions of 2026-12-19
on D29.* Since `a1217cc`, when the read of an explicit configuration outside
the analysis root fails, the error names it by the file name typed and
carries the read error without the path, as `--config c.json: permission
denied`; *The read error* above no longer describes that case. It still
describes a read error inside the root and for a discovered file. A stat or
a resolution of an explicit file that fails before the read is reported by
`explicitCandidate` (`internal/ownership/config.go`), not by `load`, and its
error, a stat permission error included, may still include the path.

### D28 — A replacement whose directory is the analysis root is shown as `./.`

When the replaced directory is the analysis root itself, `filepath.Rel`
gives `.`, `RelDir` records it, and the screen prefixes `./`:
`"[replace -> ./" + m.Replace.RelDir + "]"` (`internal/report/surface.go:312`).
Older than D24's fix, by reading: `.` passed the prefix test before
`cfe0bf4` and passes the component test after it.

Measured at `6f40195` on go1.27.1 darwin/arm64 with a binary built from that
commit, in a scratch git repository (not committed): `go.work` at its root
with `use ./app`, a `go.mod` for `corp.example/x` at the root, and
`app/go.mod` carrying `replace corp.example/x => ../`. `go list -m -json
corp.example/x` reports `Replace.Path` `.` and `Replace.Dir` the analysis
root.

```text
$ depmag surface ./app/...
  corp.example/x  [replace -> ./.]
```

No rule is broken: §9.4 asks for a path relative to the analysis root, and
`./.` is one. §8.4's `rel_dir`, "relative and without a leading `./`"
(`spec/depmag_spec.md:2508`), would carry `.`. Presentation only.

### D34 — The diagnostic sanitizer rewrites the root inside a longer path

`Error.sanitize` (`internal/gotool`) replaces the working directory's text
with `.` wherever it occurs in the Go command's message, including inside a
longer path that merely contains it. Measured with a binary built from
`5dc13b4`, first by the code review of `b3a9118` and then here: in a module
at `/tmp/claude-501/bs/m`, run from that spelling, `depmag surface
/private/tmp/claude-501/bs/m/cmd/app` exits 2 with `directory
/private./cmd/app outside main module or its selected dependencies`, a path
that is neither the machine's nor a relative one. The same line quotes the
pattern as typed, `go list -deps -json /private/tmp/claude-501/bs/m/cmd/app`,
an absolute path in a diagnostic, which is D26's and O8's question rather
than this entry's. Predates step 16 part 2 (the sanitizer is from
`fcbebad`); listed, not fixed, by that round's rule.

Reachable through git's own text since `efaf600` passes `-v` on: from the
repository's root reached through a link, under the foreign-owner
simulation, `GOFLAGS=-v depmag surface ./cmd/alpha` prints `detected dubious
ownership in repository at '/private.'` and `git config --global --add safe.directory /private.`, a
path rewritten inside a longer one (the code review of `c0e1aee`).

**ADR-0011, 2026-11-27.** Stays open, as a question of the message's
truth, which ADR-0011 does not decide (its D2). The aside above on the
echoed absolute pattern, "D26's and O8's question", resolves under
ADR-0011's D5: a typed pattern quoted in an error message is an error
message showing a folder, which the ruling permits.

### D35 — A record cannot be corrected without moving the citations into it, so corrections queue behind a rebase

Every line citation into a record is a claim about a line number, and the
citation check (D21) verifies it there. So an insertion into a record moves
every citation into it below the insertion point, in every record that
cites it, itself included, and each has to be rebased in the same change or
it goes stale. A correction
to a record therefore costs a rebase of the records that cite it, and a
correction too small to be worth that rebase is not made. That is a property
of the record system, not of any record. Filed by the owner's direction of
2026-09-25, promoted out of D21's backlog and ranked by the owner above
everything else in the third rulings on the confirmatory corpus, recorded in
`PENDING-DECISIONS.md` O2. The owner reports that it explains
a backlog that has been growing all week; that is relayed, not measured here.

**The measurement that produced it.** After the owner's second rulings of
2026-09-25 answered them, two pilot records still describe as open what is
now ruled in `PENDING-DECISIONS.md` O2. The observations say of the
multi-target rate that §14.2 "does not say how several targets combine"
(`docs/implementation/PILOT-OBSERVATIONS.md:#`) and that "the confirmatory
registration has to fix one reading before collection" (`:#`); the
registration says of the class precedence rule "Classifying the confirmatory
twenty will need one." (`docs/implementation/PILOT-REGISTRATION.md:#`). A
one-line pointer to the ruling after each would be the correction. Measured
at `6bb8e15` over every `.md` file under `docs/` and `README.md`, reading
each backticked `path:N` or `path:N–M` and each bare `:N` as D21 resolves
it, a continuation of the file cited earlier in its paragraph, with fenced
blocks skipped: a pointer inserted after line 618 of the observations moves
four citations, all made from `PENDING-DECISIONS.md`, and one inserted after
line 106 of the registration moves eighteen, seventeen written with the path
and one a bare continuation in the observations. A grep for the path alone
finds seventeen and misses that one, which is why the method is stated. This
entry adds a fifth citation into the observations below line 618 as it is
filed. The pointers were not made, and both records still read as
unanswered. The reversal of the carry-over decision,
by contrast, did receive pointers in the same records, because few citations
lay below its insertion points, and the two that did were rebased by hand in
that change (`c6f3830`). Filing this entry is an instance of the same thing:
inserted above *Fixed*, it moves the one citation into this file at or below
that point, D6's self-citation to line 2767, which is rebased here to line 2817.

**Filed, not fixed.** A repair is not a change to any one record. It is
either a design decision on the check or the form a citation takes, or a
convention for how records are amended, appending at the end or rewording in
place without changing the line count, both of which move nothing. D21
already records that a reference to a heading by name is unchecked and that
a section anchor holds anywhere inside its section, so an anchor that
survives insertions is a design decision on the check, which is
authority-owned. Which repair is the owner's.

**Repaired for the enforced records, by the form a citation takes, on the
owner's ruling of 2026-10-08.** A citation of a record, a `.md` file other
than the specification, may be written `path:#`, or as a bare colon and `#`
continuing the file cited earlier in its paragraph. It names no line.
`verifyAnchored` in `internal/docs/citations_test.go` requires the quoted
phrase or code span beside it to occur exactly once in the cited file: it
fails one that occurs nowhere, and lists every line of one that occurs more
than once, so that uniqueness, not a line number, is what places it. In a
record citing itself, occurrences inside the citing paragraph are not
counted, since they are the citation's own quotation of the target. One with
a range or a commit pin, one of the specification, and one of a file that is
not `.md` are reported as malformed. `path:N` stays valid for every target,
and specification, code and pinned citations are checked as before. All 79
citations of a record in the three enforced records were converted: 62 were
already unique, 16 were made unique by lengthening the anchor, and the one
self-citation passes by the counting rule. None of them names a record line
any longer, so an insertion into a record moves nothing the check asserts;
this paragraph is an insertion into this record above `## Fixed`, and it
rebased none. Not repaired: the records under `docs/` that the check only
reports still cite records by line, and enforcing it there is D21's backlog;
and the registration pointer remains unmade. What each would now
move was measured on this change by the check's own scan and resolution over
every `.md` file under `docs/` and `README.md`: a pointer after line 618 of
the observations moves no line citation, every citation of that record from
below it now naming its anchor rather than a line; one after line 106 of the
registration moves eight, all in the observations, seven written with the
path and one a bare continuation, and the check only reports that record,
which is D21's backlog and not this change.
The observations pointer was made at this change and moved no citation, where
the measurement above priced it at four before the form changed.

### D36 — The §11 fixture matrix is not green, so no corpus may yet be measured

§11 says "The matrix must be green before any corpus measurement"
(`spec/depmag_spec.md:3086`). Until this entry nothing connected a row of the
matrix to a test, so the sentence gated nothing. `TestFixtureMatrixIsRegistered`
(`internal/docs/matrix_test.go`) now gives "green" a meaning: every row, the
table rows keyed by their verbatim first cell (111 when this entry was
written, 112 since `47610fe`) and §11.1 to §11.4 keyed by section number, is
either registered against package-qualified tests that exist, or on a gap
list with the reason it is there. The rows and the
registry must match in both directions. The check proves that a mapping
exists. It does not prove that a mapped test exercises its row: that is a
reading made once, when the row was registered, and the check's own comment
says so.

**The count.** Measured with `go test -v -run TestFixtureMatrixIsRegistered
./internal/docs/` in the commit whose text this is, on
`candidate/fixture-matrix-registry` based on `997293e`: 115 rows, 61
registered, 54 on the gap list. `gapBudget` is 54. The test fails if the
list grows past the budget, and also if it falls below it, so a closed gap
cannot leave room for a new one. Gap batch 1 closed twelve rows at `09e919f`:
115 rows, 73 registered, 42 gaps, `gapBudget` 42. Gap batch 2 first closed
the two rows that needed no fixture, at `9c02c85`: 75 registered, 40 gaps,
`gapBudget` 40; then, at `077489d`, eight more on three new fixtures,
`cfgmember` with its outside member `cfgoutside`, `cfgroot` and `cfgmodcache`:
83 registered, 32 gaps, `gapBudget` 32. Gap batch 3 closed one row, "config
pattern not aligned to a path boundary", with no new fixture, at `e69cc09`:
115 rows, 84 registered, 31 gaps, `gapBudget` 31. The owner's specification
commit `47610fe` added one row, "the same external package imported by the
target and by a local module the target imports", and reworded five; the
commit after it put the new row on the gap list, as partial, since no test
asserts that its report omits the `ownership_complete` condition: 116 rows,
84 registered, 32 gaps, `gapBudget` 32. The raise is under the ratchet's
second permitted cause, a new §11 row that is not registered, whatever its
gap kind, as the owner clarified it on 2026-10-02 (*The ratchet*, below);
this record names the row and `47610fe`. Gap batch 3 then closed nineteen
keys with no new fixture, each by an assertion added on a fixture already
committed: eight target-pattern rows at `321da48`: 116 rows, 92 registered,
24 gaps, `gapBudget` 24; four attribution and screen rows, §11.2 among them,
at `5da45d5`: 96 registered, 20 gaps, `gapBudget` 20; and seven figure,
configuration and workspace rows, two of them a pair of keys over one row, at
`c137c07`: 103 registered, 13 gaps, `gapBudget` 13. The reviews of `49cabef`
found one of the nineteen registered wrongly, and the commit after it demoted
it (*The ratchet*, below): 116 rows, 102 registered, 14 gaps, `gapBudget` 14.
Gap batch 4 closed three keys with no new fixture, each by an assertion added
on a fixture already committed, in the commit that adds this sentence: the
GOOS and cgo arms on `contextroots`, the workspace row on `onlyownerless`, and
the three `--config` failures on `vendorplain`: 116 rows, 105 registered, 11
gaps, `gapBudget` 11.
Gap batch 5, under the owner's ruling of 2026-10-03 that a temporary copy of
a committed fixture with the configuration written into it is that fixture,
closed the discovered-configuration row on copies of `vendorplain`, at
`c055572`: 116 rows, 106 registered, 10 gaps, `gapBudget` 10; then "`tool` as
the target" on a new fixture, `toolvend`, at `9a5f1a6`: 107 registered, 9
gaps, `gapBudget` 9; then "`go.mod` requiring a newer toolchain" on a new
fixture, `newtoolchain`, at `10cd052`: 108 registered, 8 gaps,
`gapBudget` 8; then "local replace to a vendored fork" on a new fixture,
`vendoredfork`, at `4629dc7`: 109 registered, 7 gaps, `gapBudget` 7; and
"staging-module monorepo" on a new fixture, `stagingmono`, at `134b017`:
116 rows, 110 registered, 6 gaps, `gapBudget` 6. Its reviews' repairs then
gave that row a second fixture, `stagingwork`, whose staging modules are
`go.work` members, also named by the root's `replace` directives, which Go
does not apply in a workspace, under the owner's rulings of 2026-10-03, gap
batch 5: 2 and 3; the counts are unchanged.
Gap batch 6 first moved "a file argument" from doubt to partial, under the
owner's ruling of 2026-10-03, gap batch 6: 2, at `7f73f76`, with the counts
unchanged; then closed it with no new fixture, by an assertion added on
`versioned`, at `225344d`: 116 rows, 111 registered, 5 gaps, `gapBudget` 5;
then, under that date's ruling gap batch 6: 1, "`impact` under incomplete
attribution" on a new fixture, `impactlocal`, at `f822e91`: 112 registered,
4 gaps, `gapBudget` 4; then "high-package / low-module root" on a new
fixture, `rankflip`, at `e158dc9`: 113 registered, 3 gaps, `gapBudget` 3;
then "discovered candidate resolving outside its own candidate root" on
copies of a new fixture, `cfgescape`, with the escaping candidate written
into the copy under the owner's ruling of 2026-10-03, gap batch 5: 1, at
`f3d55fa`: 116 rows, 114 registered, 2 gaps, `gapBudget` 2. The semantic
review of `b3d7e21` found that `cfgescape`'s one link, from the member after
the configured one, told "before deduplication" apart in one direction
only: a deduplication run first that checked containment on the last origin
of each file passed the test. The code review of `b3d7e21` found that the
`rankflip` test asserted its sets by size alone. The commit that adds this
sentence gave `cfgescape` a third member and the test a link from each side
of the configured one, and the `rankflip` test its sets by membership; the
counts are unchanged.
Gap batch 7 closed the last two keys with no new fixture, after the owner's
specification commit `3a00f9a` reworded both rows to what each result owes,
neither first cell changing: "`GOFLAGS=-overlay=...` present" on a copy of
`vendorplain` with the overlay written into it, and "results from two
toolchain versions" over the render matrix, both in `internal/report`, at
`d233a77`: 116 rows, 116 registered, 0 gaps, `gapBudget` 0. The overlay
row's footing, as this entry first recorded it, is wrong. The owner's
direction of 2026-10-08 said a test-written overlay is test input; the
registration extended it, as its author's reading, to a copy of a committed
fixture holding a written overlay satisfying the owner's ruling of
2026-10-03, gap batch 5: 1, and the owner refused that extension on
2026-10-09, because the overlay's bytes were assembled from `t.TempDir()`
paths and the identity under test could not be inspected as a checked-out
fixture (`MATRIX-READINGS.md`, gap batch 7: 1). The refusal invalidated that
registration until its repair was verified and accepted, and no corpus
measurement may be started in that interval. The repair, in the commit that
adds this sentence, rests the row on a committed fixture, `overlayplain`,
holding the module, both overlays and the replacement source, to which the
test writes nothing; the row stayed registered and no gap was added, so the
counts are unchanged. Once that repair is accepted the matrix is green, and
§11's precondition for corpus measurement, "The matrix must be green before
any corpus measurement" (`spec/depmag_spec.md:3086`), is met; that
precondition only, since
`PILOT-OBSERVATIONS.md`'s "Coverage gaps and gates on the confirmatory
corpus" records further gates on collecting the corpus, and
`PENDING-DECISIONS.md`'s O10 "must be answered before the first
confirmatory observation is admitted". This entry's heading
states the defect as it was filed; the entry stays under *Open* because it
carries the ratchet's rules and the count ledger that the registry and
`MATRIX-READINGS.md` cite, and whether to move it is the owner's.

**ADR-0011, 2026-11-27.** The owner's commit `e6cc524`, which accepted
ADR-0011, added three §11 rows with their keys on the gap list and raised
`gapBudget` from 0 to 3 under the ratchet's new-row cause. The candidate
that implements ADR-0011 registered them, in the commit that adds this
paragraph, on `cmd/depmag`'s `TestOutsideTargetsAndTypedPathsFixture`, its
runs 8, 9 and 15, and for the climb to the filesystem root on
`internal/collect`'s `TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`
too, and lowered `gapBudget` to 0: 120 rows, 120 registered, 0 gaps,
`gapBudget` 0, as `TestFixtureMatrixIsRegistered` logs it at that commit.

**Left for the next batch, recorded at the owner's direction of
2026-10-03.** "a module both version-resolved and locally replaced" is
registered only on `matchednotreachable`, whose `example.com/dep` is required
at `v0.0.0`, the placeholder version a directory replace carries. A mutant
of `internal/ownership/classify.go`'s `defaultBasis` taking `replace-local`
only at an empty or `v0.0.0` version therefore survives that row's test;
measured in gap batch 5 with `go test -count=1 ./...`, it fails
`TestALocalReplaceToAVendoredForkIsListedAsUnclassified` in
`internal/report` and, on constructed input, two tests in
`internal/ownership`. `vendoredfork`, whose `github.com/upstream/lib` is
required at `v1.4.0` and replaced by a directory, could be registered for
that row too. That registration is not changed here.
The record's note, written on 2026-10-04: gap batch 6 registered that
row on `TestALocalReplaceToAVendoredForkIsListedAsUnclassified` as well,
beside the `matchednotreachable` test. Re-measured there, the mutant passes
the first test and fails the second. No gap is closed and the budget is
unchanged.
The figures below are of 54.

How it got there. The first registration had 72. Seven rounds of review
moved rows both ways — twenty moves to the gap list and four back: three
onto tests an earlier reading had missed, and one onto a test whose case its
gap reason already named, when the stated rule was applied to it; four rows
moved more than once. The owner's rulings of 2026-09-26 then registered
seven gaps on tests already in the suite: three rows whose only shortfall
was a counterfactual clause, and four under the readings those rulings gave.
Two of those seven were then demoted, below: one found wrong by review, one
by the owner's second set of rulings.

The rulings are cited by label in the registry, the commit messages and
this entry. "Q1" to "Q6" and "ruling 7" name the owner's first set of
rulings of 2026-09-26, answering the report at `aeec316`; Q6 is the ratchet
rule. "Q1" to "Q4" of the second set name the owner's rulings of the same
day answering the report at `70f0212`, and are cited as that second set.
Where a commit message says "ruling N" of the first set, for N from 1 to 6
it means QN; "ruling 7" has no Q label. What each ruling says, as the
registry applies it, is recorded in `MATRIX-READINGS.md`, with the rulings of
2026-09-27.

**The rule, ruled by the owner on 2026-09-26.** Review showed that asking
whether a mutant survives has no floor: any row asserted only below `Collect`
can be defeated by a mutant of `internal/collect/collect.go` keyed to its
case. So a row is registered only when at least one of its tests drives the
row's own case from a real repository fixture, through the real pipeline, to
the component asserted. A test on hand-built input — an `ownership.Input` or
`Options`, a `buildctx.Observed`, a constructed graph — may carry clauses
beside it, but never the row alone. §11's rows name repository shapes, and a
constructed input never establishes that `go list` records become the right
graph, which is where a corpus diverges from fixtures. The looser reading, in
which a unit test of the deciding component suffices, is not applied; the gap
reasons say which gaps rest only on constructed input, so it can be recovered
from the record, and it is not counted. Where a demotion also rests on a
measured mutant, the gap reason names it and the commit it was measured at.
A mutant that changes `collect.go`'s line count fails the citation check for
that reason alone, so a mutant claim is of one that preserves the line count
or that excludes that failure.

Two kinds of clause are not obligations on a product test, by the same
rulings. A counterfactual — "with the rule removed the same fixture reports
…" — claims the fixture discriminates, not anything about the product: a row
whose only shortfall is one is registered on its positive clause, with the
counterfactual's status beside it. Three rows had such a clause, `all`,
`tool` and `work` as targets, measured at `aeec316` with those names removed
from `reservedNames`, and each reports what its row says; `all` and `work`
are registered on their positive clauses, and `tool` was later demoted on
its pairing, below. For `all` that figure
does not discriminate on `versioned`, whose own configuration already makes
its dependency first-party; measured at `ad7671a`, it does on `vendorplain`,
and the registry records both. A clause
naming a corpus-level statistic, as the two co-ownership rows do, is recorded
as a claim no product test owns; their assertable clause is the per-root
value.

**The ratchet.** Lowering `gapBudget` is free. Raising it is permitted for two
causes only, each in a commit whose record names it: a demotion of a
registration found wrong, naming the demoted row, why its mapping was wrong,
and who found it; and a new §11 row that is not registered, whatever its gap
kind, naming the row and the specification commit that added it. A new row
also breaks the key-set equality until the registry file gains its key, on the
gap list, so that raise accompanies that update and never substitutes for it.
The second cause read "a new §11 row no test exercises" until the owner's
clarification of 2026-10-02 of the second set's Q4, recorded in
`MATRIX-READINGS.md`. Read literally, that admitted only a new row of the gap
kind "none", whose definition below uses the same phrase; the clarification
widens the cause to any new row that is not registered, and the cause is now
stated on registration so that the two senses no longer share words. The
owner's wording called the clarification a narrowing; the semantic review of
this change found that backwards, and the owner accepted the correction. The
check cannot tell either cause from an erosion, so a raise is held to these
rules by review; the constant's comment says so.

Three demotions under that rule so far, the first two inside the candidate
this entry was first written in:

- "an invalid configuration", registered in `ad7671a` under the owner's
  reading of it and demoted in the commit after. The mapping was wrong
  because the test that runs its case through `Collect` checks nothing about
  the result when the error is returned, so the row's only clause rested on
  constructed input alone, which the rule forbids. The semantic review of
  `ad7671a` found it; measured by that review, a line-preserving mutant of
  `collect.go` returning the result beside the fatal error passes every
  test. The owner has since ruled that "the result" is `Collect`'s return
  value, which must never be half-classified whatever the CLI does with it,
  and called that mutant real — relayed from the ruling, which is not in
  the repository — with the record already stating that the modules it
  returns are unclassified. `gapBudget` went from 52 to 53.
- "`tool` as the target", registered in `ad7671a` and demoted by the owner's
  second-set ruling Q3: its refusal is asserted on `tooldir` and its paired
  `corp.example/...` on `vendorplain`, and the pairing must be on one
  fixture, since only that excludes a refusal triggered by the presence of
  a tool module. `gapBudget` went from 53 to 54. The other rows carrying the
  pairing were examined under the same ruling and are unaffected: the
  `work` row and the `./vendor/...` row pair on one fixture each, and the
  Clean-equivalence row was already a gap on another clause; gap batch 3
  registered it at `321da48`.
- "`impact` under incomplete attribution", registered by gap batch 3 at
  `5da45d5` and demoted in the commit after `49cabef`. The mapping was wrong
  because the registered case, `onlyownerless ./lib2`, has a retained figure
  of zero, where §6.3 permits collapsing the split, so the test's split lines
  pin only the renderer's choice never to collapse, and the reading's
  argument that zero is the case that tells "shown" apart reversed §6.3. The
  case where §6.3 requires the split, a non-zero local portion under
  incomplete attribution, is on no committed fixture. The semantic and code
  reviews of `49cabef` found it; measured by the semantic review, a
  line-preserving mutant of `internal/report/impact.go` printing its "via an
  unresolved local boundary" line only when attribution is complete passes
  every test. `gapBudget` went from 13 to 14. The record's note, written on
  2026-10-03: gap batch 6 built that case, `impactlocal`, and registered the
  row on it under the owner's ruling of that date, gap batch 6: 1; the same
  mutant fails the test added there.

The `tool` row is not a specification defect, and a planned filing of it as
one is withdrawn. The owner intended to file it as naming a pattern that no
fixture with a tool directive contains. On a measurement relayed to the
owner and re-measured at `786e7c8` by its semantic review, the row is not
defective: a fixture can satisfy both of its halves, but none yet does
without changing an existing one. `tooldir` is the only
fixture with a `tool` directive, and its whole contents are two `go.mod`
and two `main.go` files, with no `vendor/` tree; `corp.example/auth`
resolves offline only in the fixtures whose `vendor/` tree holds it
(`versioned`, `vendorplain` and `wsvendor`). `tooldir` is used at six sites in
five files: its own two tests; since gap batch 3, at `deb214a`, one stage-2
test in `internal/collect/target_test.go`,
`TestStageTwoRefusesEveryIllustratedSpellingInBothOrders`, which reads the
records `go list` reports for `tool`; and one entry in each of three
per-fixture matrices, `impactTargets`, `renderTargets` and `printedTargets`.
The owner
characterised those three as golden-comparison-shaped; measured, they are
not, they assert
properties of every fixture's output, and `renderTargets`' comment says it
is kept as a matrix rather than a per-fixture golden. The correction does
not reach the ruling: `tooldir`'s go.mod says `go 1.24`, so a vendor tree
would by the Go command's default put it in vendor module mode, and change
the build context behind every existing `tooldir` assertion and matrix run.
A new fixture must join `impactTargets` and `printedTargets` or be excluded
from each with a reason, since `TestEveryFixtureRootIsCoveredOrExcluded` and
`TestPrintedCommandsCoverEveryFixture` hold those two lists to the testdata
tree. Nothing holds `renderTargets` to that tree: the list is constrained
only by a floor on its number of screens, and a fixture missing from it is
simply not rendered.
Ruled by the owner on
2026-09-26: the row is satisfied by a new fixture carrying both a tool
directive and a vendored `corp.example/auth`. The row stays a gap, now
closable in a batch rather than blocked on the owner; the registry records
the ruling in its gap reason. No fixture is built here.
The record's note, written on 2026-10-03: gap batch 5 built that fixture,
`toolvend`, with a `tool` directive and its own vendored `corp.example/auth`,
and registered the row on it. Since then `tooldir` is not the only fixture
with a `tool` directive, and `toolvend`, like `stagingmono` and
`stagingwork` after it in the same batch, is a further fixture whose
`vendor/` tree holds `corp.example/auth`; `tooldir` and its six sites are
unchanged.

The second set's Q1 was given on a claim of this record that the review of
`b8d5ce5` found false: the record at `70f0212` named only `onlylocal` and
`localboundary` as candidates, implying that no fixture has a root retained
only through a listed unresolved boundary, and `b8d5ce5` wrote that in
terms. `onlyownerless` under `--tests=include` has one, and the gap reason
said so, recording it as an inference: that its root is retained only through
a listed unresolved boundary was drawn from the boundary list, not read from
a field. The row stayed a gap until gap batch 3 asserted each link by
membership and registered it at `5da45d5`; the ruling's reading of
"unresolved" is unaffected. Q2 was not
given on a false claim: the record at `70f0212` stated that the mutant's
modules are unclassified; `b8d5ce5` dropped the fact, and it is restored.

**The consequence.** While the gap list is non-empty the matrix is not
green, and §11 (`spec/depmag_spec.md:3086`) blocks corpus measurement. This had
never been measured before this entry. The count above is the distance
between the project and its own precondition for measuring a corpus.

**How the 54 divide.** Each gap's reason opens with its kind:

- none: no test exercises the row;
- partial: some clauses are asserted and others are not;
- doubt: a test comes close, and whether it exercises the row is doubtful;
- unmappable as written: the row itself is wrong or overtaken (D37).

A gap whose row reads two ways carries a QUESTION in its reason. Each
reading the owner gave is recorded beside its row.

**Filed, not fixed.** Closing gaps means writing the tests they lack and
lowering the budget. That is the next step's work, not this one's. Three rows
were unmappable as written until the owner's rewording at `47610fe`, and none
is now; the rows the owner found wrong or duplicated are filed as
specification defects and observations in D37; the fixture
ADR-0003 names for its `all` counterfactual is filed in D38.

**An unenforced surface, beside D21's backlog.** The registry's readings and
gap reasons cite specification sections by number, records by D-number,
commits by SHA, tests by name, and source files, identifiers and fixtures by
name, and nothing validates them: the citation check enforces four `.md`
records — `MATRIX-READINGS.md` since the owner's direction of 2026-09-27,
and `CORPUS-REGISTRATION.md` from its first draft — reports the rest of
`docs/`, and scans no Go file as a
citing file, and the registry's own check validates only the tests a row is
registered against. Section numbers do not drift on an insertion as line
numbers did, but a renamed or deleted test named only in a reading or a gap
reason goes stale unnoticed. The counts at `a012e72`, the rule that the
registry cites a ruling by identifier and never by line, and the deferral of
scanning Go files as citing files to a round of its own are recorded in
`MATRIX-READINGS.md`, under gap batch 2: 1.

**Not a bootstrap, and two relayed facts corrected.** The brief that opened
this step relayed two facts that were wrong, and the owner has accepted the
corrections. Eight comments in four files of `internal/collect` number rows
by ordinal: six carry a §11 label — tooldir, workoutside, testseeds three
times, target; five labelled "(§11)" and one "§11 row 2" — and two in
testseeds carry none, "Row 4, include." and "passes row 4, rows 14 and 15".
They are consistent with each other, and the list they number is ADR-0003's
"Required fixtures" (2 multi-pattern, 4 test-aware seeds, 6 `tool`, 7 `work`,
14 and 15), not §11; none was used to seed the registry, and every
registration was derived from the row text and the assertions. And of three
test function names relayed as occurring in more than one package, only
`TestADotDotPrefixedDirectoryIsInsideTheRoot` does so in packages that
`go test ./...` runs, `internal/buildctx` and `internal/ownership`;
`TestExternal` and `TestInternal` occur only in fixture modules under
`testdata`.

**Two governance findings, both applied.** The owner applied both in
`afce3e9`: every canonical role under `ai-governance/roles/` now carries a
filesystem-scope paragraph, an exit-status paragraph and a worktree-hygiene
paragraph, and `ai-governance/scripts/test.sh` greps each role for a phrase
from each, failing with a message that names D36. The findings as they were
recorded follow.

The first: `make check`'s
exit status was once read through a pipe in this step, which reports the
pipe's last command, and a failing run was committed as passing: the
commit is `ad7671a`, whose content was sound. It was found at once, the
cause (three empty directories the client created under
`internal/collect/testdata`) removed, and `make check` re-run with its own
exit status; every check since reads it directly. Never reading that status
through a pipe is a role-level rule, and the roles are the owner's.

The second: two reviewers in this step
wrote into the shared scratch tree, outside their worktree
and their session scratchpad, and one ran `rm -rf` on three top-level names
there: `rev`, `mut1` and `mut2`. That tree also holds other sessions'
scratchpads, the owner-side session's among them. Checked on 2026-09-26,
that session's directory is intact; `rev` has been re-created by a later
review and `mut1` and `mut2` are absent, and whether any of the three held
another session's files cannot be established. A governed role damaging
state outside its own worktree is a gap in the roles, which are the owner's
to change; nothing under `ai-governance/` is changed here. The consequence
for this step's evidence: no record committed in this step cites a scratch
artefact — the gap reasons name each mutant and the commit it was measured
at, so each can be re-run from the repository — while the reviews' own
reports did cite scratch artefacts; the semantic review of `9032bb4` cited a
`make check` log at the root of that tree, which no committed record cites.
In the final round a reviewer also replaced, without
first checking it, a directory in this candidate's own session scratchpad
holding an earlier counterfactual build tree with an equivalent export. Nothing authoritative
was in scratch: the corpus basis, `PINS.txt` and both pools, is in the
repository under `docs/implementation/corpus-basis/`.

**A third occurrence, and its resolution.** Two roles in one session
overwrote each other's trees in that session's scratch directory. The
filesystem-scope paragraph did not prevent it: "its own session scratch
directory" names one directory that both roles resolve to. Resolved by the
owner at `a012e72`: every canonical role now confines itself to a
subdirectory it creates under the session scratch directory, writing nothing
at its root and touching no sibling it did not create, and
`ai-governance/scripts/test.sh` carries a fourth D36 grep, failing when a
role lacks the scratch-subdirectory rule. Measured at `a012e72` by grep: the
phrase that grep looks for is in all five canonical roles. Nothing under
`ai-governance/` is changed here.

**A fourth occurrence, under the new rule.** Relayed from the semantic
review of `528d4b2`, whose report is not in the repository: a reviewer
redirected one command's output to a file named `x` at
the root of the shared temporary tree and outside its own scratch
subdirectory, and then removed it with `rm -f`; if a file of that name
existed, it was overwritten and deleted. What is new is not the count. The
scratch-subdirectory rule did not prevent the breach; it made it reportable,
and the reviewer reported it in its own findings, unprompted. Whether the
rule is working as an instrument, a boundary that holds, or only as a
reporting duty, is the owner's to decide on that evidence. Nothing under
`ai-governance/` is changed here.

**Further occurrences in gap batch 2, including the implementer's.** In this
sandbox `$TMPDIR` was `/tmp/claude-501` while that batch ran, the root of the
shared temporary tree and not a session subdirectory. The implementer of gap
batch 2 wrote its `make check` logs there throughout the batch, `mc1.log` to
`mc13.log`, and two comparison files, `rm.txt` and `add.txt`; the reviewer of
`ce339ab` wrote `cr-ce339ab-docs.log` there and reported it (relayed from that
reviewer's report). The implementer's files were written with
`>`, and so, by the same report, was the reviewer's, so a file of the same
name, if one existed, was overwritten, which cannot now be established.
Checked 2026-09-29, `ls /tmp/claude-501`: of the sixteen, only
`cr-ce339ab-docs.log` remains. What removed the other fifteen is not
established, and no role has reported doing so. The pattern is the same as
the fourth occurrence: the rule did not prevent it, and it was found by being
reported, here first by a reviewer. By inference, not measured, `$TMPDIR`
looking like a private directory is part of the cause: the sandbox's own
instructions direct temporary files to `$TMPDIR`, and with `GOTMPDIR` unset
the Go command's work directories and `t.TempDir()` also land at that root,
where, relayed from the review of `5ded563`, its reviewer found leftovers of
both that no session can be tied to. The roles' exception names the build
cache, the module cache and toolchain downloads, not those work directories.

**Two more, in the change that followed `47610fe`.** Its implementer wrote
a file named `x` at the root of the shared temporary tree, outside its
session scratch subdirectory, through an output redirection left in one
command; it held only that command's output, and the implementer removed it
with `rm -f` and reported it. Whether a file of that name already existed
there and was overwritten cannot be established. The semantic reviewer of
that change's third version wrote two files, `sr6-old.txt` and
`sr6-new.txt`, at the same root to compare two commit messages, deleted them
in the same command, and reported it in its own findings, relayed from that
report. Checked on 2026-10-02, by listing that root for those three names:
none remains. Nothing new is learned beyond the fourth occurrence, whose
file had the same name at the same root: the rule did not prevent either
write, and both were found by being reported.

**One more in gap batch 4, by its implementer, and empty client directories in
gap batches 4 and 5.** While measuring a mutant of
`internal/buildctx/buildctx.go`, the implementer's command copied that file,
unmodified, into the parent directory of its `GOTMPDIR`, which is inside the
shared temporary tree and outside the session scratch subdirectory it was
working in; a mistyped first copy in a command whose second copy went where it
should. The implementer saw it in the same turn, compared the copy byte for
byte with the source, removed it, and reported it. Checked on 2026-10-03, by
listing that directory for the file's name: it does not remain. Whether a file
of that name existed there before and was overwritten cannot be established.
In the same batch the client created an empty `.claude/.cc-writes` directory
in each of three fixture directories the implementer's shell had changed into,
as in the first governance finding above; `git status` cannot show them, since
Git never lists an empty directory, and the implementer removed them, empty,
at the start of gap batch 5, and a fourth made the same way during it, in
`internal/collect/testdata` itself. Gap batch 6 made one more, empty, in
`internal/collect/testdata` itself, where the implementer's shell had
changed into it, and the implementer removed it before the batch's first
commit. Nothing new is learned: the rule did not prevent the write, and it
was found by being reported.

**One more in the corpus-registration candidate, by a reviewer, with this
candidate's own writes beside it.** Relayed from that reviewer's report: while
reviewing the audit pass it moved twelve `cr-*` directories belonging to other
sessions within the shared temporary tree, outside its own scratch
subdirectory, and restored them unchanged within about a minute. Whether a
file of the same name was overwritten cannot be established, and the
restoration is the mover's own account. The rule already forbids it in terms:
"Under a shared temporary tree it creates, moves and deletes nothing outside
its own subdirectory of that tree: not to tidy, not to reclaim space, and not
after judging a directory empty"
(`ai-governance/roles/code-reviewer.md:#`). The session observed
candidate-specific `GOTMPDIR` and shared-root `TMPDIR`: the launcher sets both
alike, `TMPDIR=$DEPMAG_TMP` and `GOTMPDIR=$DEPMAG_TMP`
(`ai-governance/scripts/launch.sh:215–216`), and exports them together,
`export TMPDIR GOTMPDIR` (`:217`); how they diverged is not established.
Commands using `TMPDIR`, including a test's `t.TempDir()` and the governance
script's temporary tree, could therefore place files at that root, and the
implementer reported leaving its own files there: `mc.log` and `mc2.log` to
`mc10.log`, `gw.txt`, `conv.txt`, `es.txt`, `es2.txt`, `labels_before.txt`,
`la.txt` and `lb.txt`. Whether they are still there, and whether what is
there is what this session wrote, has not been checked; a generic name at a
shared root establishes neither. What is new is where the contract sends a
role that follows it — "work inside your own subdirectory of TMPDIR"
(`ai-governance/roles/implementer.md:48–49` at `e180cbe`) — which, with TMPDIR at the shared
root, creates that subdirectory inside the shared tree rather than in a
directory belonging to this candidate. Nothing under `ai-governance/` is
changed here. Observed, and relayed from the code review on 2026-10-11 of a
registration drafting commit since dropped from the candidate branch: a
read-only listing of the shared root on 2026-10-11 at 21:25 CEST found
`mc.log`, `mc2.log` to `mc10.log`, the seven `.txt` files — `gw.txt`,
`conv.txt`, `es.txt`, `es2.txt`, `labels_before.txt`, `la.txt` and `lb.txt`
— and twelve `cr-*` entries present, and no `mc1.log`; as above, presence
there does not show who wrote them. That reviewer's own session, a separate
reviewer session later on 2026-10-11, likewise had a shared-root `TMPDIR`
beside a candidate-specific `GOTMPDIR`.

**Repaired by the owner on 2026-10-15.** Measured first, in a governed Claude
session:
`printf 'DEPMAG_GOVERNED=%s\nTMPDIR=%s\nGOTMPDIR=%s\n' "${DEPMAG_GOVERNED:-unset}" "${TMPDIR:-unset}" "${GOTMPDIR:-unset}"`
reported `DEPMAG_GOVERNED=1`, `TMPDIR=/tmp/claude-501`, and `GOTMPDIR` at the
launcher's own candidate directory for that session. What that shows is what a
tool command sees; whether the client replaced its own environment or a
per-command sandbox sets TMPDIR for each call is not established, and the
difference matters because hooks read the client's environment. Relayed, not
measured: this client's instructions say that under its sandbox TMPDIR is set
to a sandbox-writable directory, which points at the sandbox. The root it names
appears to carry no project or session component; that is read from the name,
not measured.

GOTMPDIR alone does not cover it. A test's `t.TempDir()` reads GOTMPDIR, so
that path was already contained. What reads TMPDIR is the governance harness's
own temporary tree, `mktemp -d "${TMPDIR:-/tmp}/depmag-governance-test.XXXXXX"`
in `ai-governance/scripts/test.sh`; the gate's verification base,
`mktemp -d "${TMPDIR:-/tmp}/depmag-accept.XXXXXX"` in
`ai-governance/scripts/accept.sh`, which that harness runs; and
`os.MkdirTemp("", "depmag-config")` in
`internal/report/document_test.go`. Relayed from the governance reviews of
2026-10-15, which measured it against the three toolchains the CI matrix names.

Three changes follow. The `Makefile` pins TMPDIR from GOTMPDIR whenever
`DEPMAG_GOVERNED` is 1, and where GOTMPDIR is empty it refuses to run at all
rather than leave TMPDIR at the shared root, so `make check` and everything it
runs place their temporary files in the candidate's directory. Every canonical
role now sends a role to "work in your own subdirectory of GOTMPDIR"
(`ai-governance/roles/implementer.md:#`). Each states the condition that
actually obtains, a client resetting TMPDIR, in place of the old "with them
unset". And `ai-governance/scripts/test.sh` asserts what a recipe shell sees
under the observed split, that a governed run with an empty GOTMPDIR fails
naming its cause, that an ungoverned run leaves a developer's TMPDIR alone,
and that a command-line TMPDIR does not beat the pin. Codex is unmeasured: its
launch currently fails before a session starts, filed as D56. Conformance is
therefore met for the client-independent half only, so
this change is applied with an open acceptance blocker — in force on main, and
not accepted until D56 is repaired, the live Codex check runs, and a neutral
review sees the final repair and its evidence.

**The scratch-citation rule and its ratchet.** Applied by the owner on
2026-09-29. Every canonical role gains a paragraph: a path inside the shared
scratch tree is cited only when the path is the finding — a spelling, a
symlink, a resolution it produces — and where a path is only where something
happened, the record states what was measured and the command that reproduces
it; any claim that a scratch file exists carries the date it was checked.
Naming the tree's own root, as such a command must, is not citing a path
inside it. `ai-governance/scripts/test.sh` gains a grep for that paragraph,
beside the D36 greps already there, and outside the role loop a ceiling,
`TEMP_PATH_BUDGET`, on the number of distinct paths under a session root
cited under `docs/`. Measured on 2026-09-30:
`grep -rhoE '(/private)?/tmp/[A-Za-z0-9._-]+-[0-9]+/[A-Za-z0-9._/-]+' docs |
sort -u | grep -c .`: seven, against a ceiling of seven, so the next distinct
path fails `make check` until the ceiling is raised. Lowering it is free and
needs no record. Raising it is permitted for a finding whose path IS the
finding, in a commit whose record says which finding and why: the class is a
defect about how a path is spelled, resolved or displayed, where deleting the
path deletes the evidence. No defect is named here.

**How a finding on a record is classed.** Ruled by the owner on
2026-09-28. It replaces the rule recorded here on 2026-09-27, which gave a
"wording-only" repair one review and recorded further "wording issues" as
known: "wording-only" is not a property a finding has, nor a class, and a
wording-only CORRECTNESS finding satisfied both halves of that rule. The rule
now reads:

- A finding that a record asserts something untrue is CORRECTNESS and
  blocks, in prose or in code.
- A finding that an authority-bearing statement — a rule, a ruling, or a
  registry reading that governs a registration — permits incompatible
  outcomes is AMBIGUITY and blocks, as the blocking classes listed under "A
  blocking review finding is one of" (`GOVERNANCE.md:#`) already
  provide.
- A finding that explanatory prose is unclear or mis-ordered, without being
  false and without governing anything, is recorded as known and does not
  restart the loop.

The middle sentence is there because a rule that recorded every
ambiguous-but-true finding as known would have disposed of the finding that
produced it: the one review of `aa4b56d` and `82d854e` reported, truly, that
the replaced rule permitted two incompatible outcomes, which is a blocking
AMBIGUITY by the lines cited above. A rule that suppresses the finding which
produced it is malformed. The owner records that error as the owner's, twice
over: once in the rule recorded here and once in a draft replacement.

**A false comment in a test, ruled by the owner on 2026-10-03.** The code
review of `8211bd8` classed as CORRECTNESS a test comment in
`internal/collect/target_test.go` whose stated reason was false (that
`go list` only warns when a literal neighbour matches nothing) while the
assertions under it were right. Two readings: first, the rule above, whose
first bullet blocks a false assertion "in prose or in code" and whose third
exempts prose only "without being false"; second, `GOVERNANCE.md`'s own
definition, CORRECTNESS is "behaviour, test or enforcement is wrong"
(`GOVERNANCE.md:#`), which a false reason beside right assertions does not
meet, and `GOVERNANCE.md` outranks this record. The owner chose the second:
not blocking, and fixed anyway, as a false claim about `go list` behaviour.
The rule's "in code" is read as record content in a Go file, the registry's
readings and mutant claims that produced it, not as every code comment.

There is no cap on reviews of a repair. The owner's reason, relayed: "The
loop terminates when the text stops being false, and each blocking round
must name the false statement, so the supply is bounded; the set of
authority-bearing statements in a diff is bounded too." Read with the rule's
second sentence and the four blocking classes, a review round ends a repair
when it finds nothing in any blocking class, not only nothing false. A
repair gets a review like any other change, and the requirement that "A
repaired finding is resolved by a fresh independent review"
(`GOVERNANCE.md:#`) is unchanged.

The instance behind the rule, measured by `git diff` and `git show` on
`internal/docs/matrix_test.go`, with the findings of the reviews of `077489d`
and `528d4b2` as the commits that acted on them, `528d4b2` and `5eb3e40`,
record them: `077489d` overstated the mutant claims, writing "passes every
other test" into eight readings, beside a ninth `9c02c85` had written;
`528d4b2` rewrote those claims and, in doing so, copied one mutant's list of
five tests into two readings where it did not belong, and left the
`--config`-wins reading still false; `5eb3e40`, after the review of `528d4b2`
caught both, replaced six lines of that file, all six lines `528d4b2` had
added: two were the copy, and four completed the correction. A false statement
in a record is a defect however cheap the change that made it looked. Of the
three commits after `a012e72` through `82d854e` that repair findings a review
classed as blocking, `528d4b2`, `5eb3e40` and `aa4b56d`, `528d4b2` is the one
that introduced an error a later review classed as blocking. The review of
`5eb3e40` is relayed from its report, which is not in the repository, as the
implementer's session received it. It found nothing it classed as blocking; it
raised as a NIT the comment `5eb3e40` wrote on impactTarget, "cfg* among
them", calling it not false if "cfg*" means the workspace fixtures so named.
Measured at `5eb3e40` on the fixture tree and
`internal/collect/impact_test.go`: read as a glob it also names `cfgoutside`,
which has no `go.work` and is analysed at its own module root, and under the
rule above an overclaim of that kind is CORRECTNESS. The owner's closing round
had it replaced by the exact five. And the review of `aa4b56d` and `82d854e`,
relayed in the same way, confirmed all nine of `aa4b56d`'s fixes; its two
findings were against the rule recorded here by `82d854e`. `4fb8c1d` applies
the owner's closing-round rulings and, as the owner directed, two findings
that the review of `5eb3e40` classed as non-blocking: the impactTarget comment
and where "with b's candidate gone" sits. It repairs no blocking finding and
is not counted here. `GOVERNANCE.md` is not changed here.

### D38 — ADR-0003 names a fixture on which the counterfactual it calls decisive does not discriminate

Filed by the owner's rulings of 2026-09-26 as a record defect; ADR-0003 is
Accepted and is not edited from a candidate, so the correction is the
owner's, and no wording is proposed. ADR-0003's required fixture 5 puts
`all` on `testdata/versioned` and says the "assertion that matters is not
the exit code but the counterfactual"
(`docs/decisions/ADR-0003-matched-packages.md:#`), that with the rule
removed the same fixture reports two first-party modules and none external.
§11's `all` row carries the same "with the rule removed the same fixture
reports" (`spec/depmag_spec.md:3186`).

Measured on `versioned` at `aeec316`, on `vendorplain` at `ad7671a`, and
both again by the reviews of `b8d5ce5` and `26a804c`, relayed from those
reviews' reports, which are not in the repository and which no other entry
records: on `versioned` the
figure does not discriminate, because that fixture's own `.depmag.json`
asserts its dependency first-party, so `depmag surface ./...` already
reports none external with the rule in place. On `vendorplain`, which has
no configuration, it does: `./...` reports `corp.example/auth` external,
decided by version, and `all` with the rule removed reports it first-party,
decided by target, none external. The registry registers the `all` row on
its positive clause and records both measurements beside it.

### D50 — Whether §9.3's "never modifies the repository" reaches `.git` (ruled: it does not)

§9.3 opens "Analysis never modifies the repository", and its sentence on
`go.mod` and `go.sum` is an instance of that, not a limit on it. Measured by
the semantic review of `f7e112f`, with binaries built from `d18ff23` and from
`f7e112f`: in a git repository with stale index stat information (after
`touch go.mod cmd/app/main.go`), a `depmag surface ./cmd/app` run refreshes
`.git/index`, since the Go command, stamping version-control information on
the main package, runs `git status --porcelain` without
`--no-optional-locks`. A target with no main package leaves it unchanged
with tests excluded; with tests loaded (`--tests=include` or `only`), the
test binary is stamped too and the index refreshed, by `main`'s binary and
the candidate's alike (the semantic review of `ceea87f`). `-buildvcs=false`
leaves it unchanged, passed on since `efaf600` (that, and a target with no
main package leaving it unchanged with tests excluded, measured by the
semantic review of `c0e1aee`, and again by the code review of `aa90e49`,
with `d18ff23` as the control). Binaries
built from `d18ff23` and `f7e112f` did not pass `-buildvcs` on and refresh
the index under `-buildvcs=false` too; those built from `c0e1aee`,
`aa90e49` and `f92d022` leave it unchanged (both reviews of `f92d022`). Git
writes the index, not the collector, and it happens on `main`. Filed as a
question for the owner, not blocking the candidate that fixed D31, by the
owner's ruling of 2026-10-07.

The candidate that fixed D31 also refreshes the index where `main` does
not. Two ways were found by both reviews of `f92d022`, measured with
binaries built from `d18ff23` and `f92d022` on committed modules with the
index made stale. Through the applied overlay (D31): an absolute
`-overlay` replacing a library's `lib/lib.go` with a `package main` file,
`depmag surface --json ./lib`, leaves the index unchanged from `d18ff23`,
which never applied the overlay, and refreshes it from `f92d022`, under
`--tests=exclude`, `include` and `only` (`only` measured by the code review
of `74c240e`); with `-buildvcs=false` beside it, unchanged. An overlay
adding `lib/lib_test.go` does the same under `--tests=include` and `only`,
and neither binary changes anything under `exclude`. Through `-buildvcs=true`, passed on since `efaf600`: on
a `package main` holding only `_test.go` files, `GOFLAGS=-buildvcs=true
depmag surface --json --tests=exclude ./tonly` leaves the index unchanged
from `d18ff23` and refreshes it from `f92d022`; the Go command stamps a
test-only main package only when `-buildvcs=true` asks (go1.27.1
`load/pkg.go`, "Include VCS metadata even for tests if requested
explicitly", the semantic review of `f92d022`). With `--tests=include` or
`only` both binaries refresh it. Whether these breached §9.3 was this
entry's question, filed until the owner's ruling below.

Two more, found by the semantic review of `74c240e`, with binaries built
from `d18ff23` and `74c240e`; the Go command stamps any main package that
loads completely (go1.27.1 `load/pkg.go`: `if p.Error == nil && p.Name ==
"main" && !p.Internal.ForceLibrary && !p.Incomplete &&
!opts.SuppressBuildInfo {`), so any run `main` failed and the candidate
completes on a main package refreshes the index. Through the applied
`-modfile` (D32): go.mod replaces `example.com/dep => ./depA` and
`alt/alt.mod` replaces it with `./depB`, only `depB` providing package `q`,
which `cmd/app` imports; `GOWORK= GOFLAGS=-modfile=alt/alt.mod depmag
surface --json ./cmd/app` exits 2 from `d18ff23` ("cannot find module
providing package example.com/dep/q: import lookup disabled by
-mod=readonly"), writing nothing, and exits 0 from `74c240e`, refreshing
the index; with `-buildvcs=false`, nothing is written. Through runs `main`
refused first (D26): run from `cmd/`, with `cmd/ov.json` holding
`{"Replace": {}}`, `GOFLAGS=-overlay=ov.json depmag surface --json ./app`
exits 2 from `d18ff23` (`reading ov.json named in GOFLAGS: open
<root>/ov.json: no such file or directory`) and exits 0 from `74c240e`,
refreshing the index; `-modfile=alt.mod` with `cmd/alt.mod` a copy of
go.mod does the same. By reading, not measured (no `hg` installed there):
in a Mercurial checkout the same stamping runs `hg status -S` (go1.27.1
`vcs/vcs.go`), which may rewrite `.hg/dirstate`; this entry's question is
framed around `.git` only.

**Ruled not a breach, by the owner on 2026-10-07**: §9.3's "modifies the
repository" means content the project tracks, and index state is not
content; git refreshes its index on a successful load with a main package,
and calling that a breach would forbid analysing a git repository at all.
`.git/index` and `.hg/dirstate` are recorded here and left.

Under `-buildvcs=false`, and under `-modfile` in workspace mode (refused),
the candidate writes less than `main`. Measured by both reviews of
`74c240e`: in a workspace whose module lacks a required module's `h1:`
line, with the index stale and a main package targeted, an absolute
`-modfile` (or a relative one resolving at the analysis root) makes
`d18ff23` exit 0 with `?? go.work.sum` and the index refreshed, and
`74c240e` exit 2 ("-modfile cannot be used in workspace mode"), writing
nothing.

### D54 — A Go cache inside the repository receives the collection's writes

§9.3: "Analysis never modifies the repository." No record names GOCACHE or
GOMODCACHE. Found and measured by the semantic review of `74c240e`, with
binaries built from `d18ff23` and `74c240e`, in committed git modules:

- GOCACHE inside the tree: `main` writes into it on every run, so the
  class is inherited. The applied overlay (D31) adds entries `main` does
  not write: with a warmed in-tree GOCACHE, an overlay adding
  `lib/lib_test.go` and `--tests=include ./lib`, `d18ff23` wrote 2 cache
  files and `74c240e` 5; without the overlay, both wrote 2.
- GOMODCACHE inside the tree, with `--allow-download` and a `file://`
  proxy, the module requiring `example.com/x` with a complete go.sum and
  the overlay making `cmd/app` import `example.com/x/p`: `d18ff23` writes
  one `.info` file into the in-tree cache; `74c240e` also downloads and
  extracts `example.com/x` (`list`, `.info`, `.mod`, `.zip`, `.ziphash`,
  `.lock`).

**Ruled not a breach, by the owner on 2026-10-07**: §9.3's "modifies the
repository" means content the project tracks; this is cache state, in a
cache the user placed there, which `main` already writes. Recorded and
left.

### D46 — An overlay can add or delete a go.mod or go.work, and the record does not follow

DepMag finds the analysis root and whether a workspace is in effect from `go
env` (`analysisRoot`), which does not read an `-overlay`; `go list` does.
So an overlay that adds or deletes a `go.mod` or `go.work` can change the
module or workspace the Go command loads while the record names the one on
disk. Latent while the overlay was never applied (D31); live since. Found
by the semantic review of `39ce258`. Measured on D32's scratch module, with
an overlay mapping `<abs>/go.work` to a file `go 1.24 / use . / replace
example.com/dep => ./depB`: `go list -deps ./cmd/app` reaches
`example.com/m/lib` through depB and `go env GOWORK` prints nothing, and a
binary built from `b2fcc7a` exits 0 with `"workspace": []` beside a graph
holding `example.com/m/lib`.

**Status: partly fixed; the guard ships with stated limits.** Ruled by the
owner on 2026-10-04 (refuse an overlay that adds or deletes a go.mod or
go.work, replacing an existing one's contents staying supported), narrowed
by the owner on 2026-10-05 to where the Go command's module or workspace
would actually change, and ruled the same day to ship incomplete with its
gaps written here, no further round closing them: a missed spelling is a
filing.

**What ships** (`overlayMovesDiscovery`, `internal/collect/collect.go`): a
check of the overlay's own entries that stats paths and runs no Go command.
Entries and replacements are read as `cmd/go/internal/fsys` reads them,
joined to the Go command's directory and cleaned, and a go.mod or go.work
is a path that stats as something other than a directory. An entry is
refused when it names a go.mod or go.work, or the go.work in use by
whatever name, and adds one where none is (its replacement a file) or
deletes one that is; when it lies below a go.mod or go.work that is a file,
or below the go.work in use; or when it deletes or replaces a directory
that holds, as spelled, the go.mod `go env` found or the go.work in use, or
under which another entry lies whose directory, or one between it
and the deleted one, holds a go.mod or go.work by stat. Replacing an
existing go.mod by an existing file is applied, and the record follows it:
the declared directives are read from the replacement. Until `8230c5a` a
go.work in use replaced the same way was applied too, its members read
through the overlay (measured 2026-10-05: with a go.work replaced by one
adding a second `use`, `go env GOWORK` names the same file, `go list -m`
lists both members, and DepMag recorded both); from `8230c5a` any
`-overlay` beside a go.work in use is refused (D53).

**Coverage, as pinned** by `TestAnOverlayThatMovesDiscoveryIsRefused`, which
asserts DepMag's own refusal and reason for each, except the go.work-in-use
cases, which from `8230c5a` assert the workspace refusal (below): adding a go.work or a
go.mod; deleting go.mod, the directory holding it, or its parent through
`..`; replacing go.mod by a missing file or a directory; an entry below
go.mod; a directory named go.mod made a file; an unclean absolute
replacement that deletes go.mod; an entry below go.work; deleting the
go.work in use, the directory above it, or it by an unclean absolute
replacement; deleting a module through a link, as the key or inside the
deleted directory; a nested module deleted through a link; and a go.work in
use named `w.work` deleted, with an entry below it, and with its directory
deleted. `TestAnOverlayThatMovesDiscoveryUnlistedIsRefused` adds a
nested `Go.mod` on a case-insensitive filesystem, a nested module below a
directory that cannot be listed, and the go.mod in use below one (each
skipping where its condition cannot hold). The control, an overlay of a
source file, is applied. The overlays of a file in an absent vendor
directory and of `vendor/modules.txt` were applied too, until the owner's
ruling of 2026-12-20 refused every overlay entry at or below the analysis
root's vendor directory (D44); they are refusals now, and
`TestAnOverlayReplacingAGoModOrGoWorkIsApplied` holds the supported side: a
renamed module, a broken on-disk go.mod, a lowered `go` directive, an entry
that adds nothing, and a go.work not in use (its "extra use" case removed
in `8230c5a`).

**Refused though harmless.** Adding a go.mod in a subdirectory that does
not hold the directory DepMag runs in leaves the main module where it was
(run from inside it, the added module is the main one, measured by the
semantic review of `ac18e20`, which the guard rightly refuses); measured 2026-10-05 with `go list` under the
overlay, `./cmd/app` then fails in the Go command ("main module
(example.com/m) does not contain package"), and `./...` exits 0 without
`cmd/app`, the record following what `go list` loaded. Deleting a nested
go.mod with its directory standing likewise adds that module's packages to
the main module, recorded as loaded. The guard refuses both, by the owner's
judgement that an error on such an overlay costs less than reclassifying
the cases. An editor's overlay holding a new, unsaved go.mod is that shape;
not measured, since no editor runs here.

**Not caught, by design.** A directory deleted whole with a module in it
that no overlay entry reaches: no package of that module can load, and the
main module does not move (measured 2026-10-05: an overlay deleting a
nested module's directory, and one deleting a directory whose module no
entry reaches, each leave `go list -m` at `example.com/m`). The directory
walk that refused it was dropped in `d821057`, for its cost
(measured by the reviews of `d6599b5`: 18.8 s for a link to
`/System/Library`, about 5.5 minutes for a link to `/`) and because no test
depended on it: with the walk disabled, every test in `internal/collect` and
`cmd/depmag` passes.

**Not caught, known.** By reading, not measured: an overlay key spelled in
another letter case than the file on a case-insensitive filesystem, which
the Go command matches as spelled, so it touches nothing; overlay keys on a
Windows volume, joined otherwise than `fsys` joins them; and the `fsys`
lookup that checks only the entry sorting just before a path for a deleted
parent, which makes the guard refuse some overlays the Go command applies
unchanged. None of these is reachable by an overlay a tool writes from
paths it holds; each needs a hand-written key.

**How it got here.** `600c4d5` refused named entries; `9c708ac` repaired it
after the reviews of `eb6cd8a`, withdrawing a vendor-directory clause that
rested on a bare `go list` the collection never runs; the owner dropped the
`vendor/modules.txt` clause in `9357840`, inert under the explicit `-mod`.
The reviews of `9357840` found three more ways past it, and `1a6b684`
replaced the go.mod half by a measurement, `go list -m` with and without
the overlay. The reviews of `9c40921` found that measurement writing the
repository under an inherited `-mod=mod`, against §9.3, refusing supported
replacements, and missing nested adds and deletes; it was reverted in
`9e7a3ad` on the owner's ruling and the predicate rebuilt. On 2026-10-05 the
owner directed it restored under the detected module mode, then, on the
measurement above that nested adds and deletes are recorded as loaded,
directed that the guard read the overlay's entries only; it was not
restored. The rebuilt predicate's walk missed modules through a symbolic
link (`1022739`, `5e9ca99`), a `Go.mod` on a case-insensitive filesystem and
entries adding nothing (`1d6c65c`), and a module below an unlistable
directory (`2088beb`); each repaired and pinned, and the walk then dropped,
as above. An earlier version of this entry said adding a go.mod in a
subdirectory and deleting the parent through `..` were refused by the Go
command before DepMag's check; the review of `9c40921` found it false, and
it was corrected in `9e7a3ad`. The refusal names the entry as the overlay
writes it, which can be an absolute path, as D45's can (O8).

From `8230c5a`, a go.work in use together with an `-overlay` is refused
in `buildctx.Resolve` before this guard runs (D53), so none of its
go.work-in-use terms is reached through `Collect`: an overlay adding a
go.work not in use is refused by the name check ("adds go.work"), not by
those terms (both reviews of `8230c5a`, which removed them from a copy and
found `internal/collect`'s tests still passing). They stay in the predicate,
pinned by nothing. In `TestAnOverlayThatMovesDiscoveryIsRefused` the
go.work-in-use cases now assert the workspace refusal, not this guard's
reason; `TestDeclaredDirectivesFollowAnOverlaidFile`'s go.work case asserts
it too; the "extra use" case of `TestAnOverlayReplacingAGoModOrGoWorkIsApplied`
is removed.

**ADR-0011, 2026-11-27.** A refusal naming a `GOFLAGS` entry that holds an
absolute path is a permitted error message (ADR-0011, D2), so the O8 caveat
on this entry's refusal resolves; its status does not change.

### D62 — Beside a pattern matching nothing, a pattern whose load failed otherwise is reported as matching nothing

Found by the semantic review of `d2c7584` (2026-10-29, semantic-reviewer
adapter, model Opus 5.5) as X1, outside D60 and present at `4c63cc0`. The
session that filed this entry did not reproduce it. The measurements below
are that review's, relayed, and were taken on go1.27.1, darwin/arm64, under
`--tests=include`, with binaries built from `4c63cc0` and `d2c7584`.

The tree, `dotbroken`, is D60's `dotempty` with one more package:

- D60's `dottest` (module `example.com/dt`, vendoring `corp.example/y`), the
  package in `cmd/m.test` colliding with `cmd/m`'s test main;
- `empty/README`, a directory holding no Go file;
- `broken/b.go`, whose package imports `corp.example/missing`, a package no
  module provides.

| Target | `4c63cc0` | `d2c7584` |
|---|---|---|
| `./broken`, and `./broken ./cmd/...` | exit 2, the Go command's load failure ("cannot find module providing package corp.example/missing…") | the same |
| `./empty/... ./broken` | exit 2, `target matches no package: ./empty/... ./broken` | the same |
| `./empty/... ./broken ./cmd/...` | exit 2, `target matches no package: ./empty/... ./broken` | that line, then D60's conflict |

`./broken` matched a package. Its load failed, and the diagnostic that
should say so is lost. The review gives the mechanism, by reading the code.
`./empty/...`'s warning makes the whole load read as a zero-match. Then the
per-pattern probe counts every pattern whose own load fails, for any
reason, as one that matched nothing.

Source inspection at `d2c7584` by the session filing this (no run) agrees
with it:

- `NoMatch` counts any stderr holding that warning as a zero-match
  (`"matched no packages",`, `internal/gotool/gotool.go:146`).
- `probeUnresolved`'s `case err != nil || len(raw) == 0:`
  (`internal/collect/target.go:477` at `983a22e`) puts every failed probe in `bad`.

D53 repaired one cause of this class, a refused checksum update ("A refused
update is not a zero-match"). The general case is filed nowhere else; the
review searched this file and the pending-decisions register, and so did
this filing.

What the diagnostic should be instead is not decided here. The record
cannot settle it on this evidence: a pattern can be unmatched and failing,
or matched and failing.

Not measured:

- `exclude` and `only`;
- go1.26.x;
- other failure kinds;
- what the Go command's own stderr held for each probe.

Open, and not repaired. D60's repair kept the existing naming, as its
owner's ruling required.

**Deferred, 2026-10-29.** The owner, through the brief of 2026-10-29 that
directed this record's correction (relayed), defers repair beyond the
current project-completion scope. The defect remains Open and unrepaired.
The deferral does not say the behaviour is correct, amends no
specification, and fixes nothing.

**Repaired in `704e630aea81fadd91517fff74642d82d850e62e`, on
`candidate/d51-d62-minimal-fix-20261108`, 2026-11-08, by the repair recorded
under D51; not accepted on `main` by this record.** The paragraphs above
state the defect as filed, with its relayed measurements. Each pattern is
classified from its own load (`probeUnresolved`,
`internal/collect/target.go:1048`): matched nothing when that load succeeds
listing no record or fails in a form `PatternUnmatched` reads; matched when
it succeeds listing records, a D60 conflict included; otherwise nothing is
established and the pattern is not named. Every pattern so established is
named, all of them included. The re-load of the patterns that matched keeps
its condition and leaves out every pattern whose own load failed
(`if conflict == nil && len(good) > 1 && len(good) < len(patterns) {`,
`:1070`).

*The owner's instruction of 2026-11-08 (relayed through the brief of that
day), on the replacement diagnostic this entry left undecided:* when no
pattern is positively established as matching nothing, the diagnostic is
the target's original Go failure through the existing renderer
(`withConflict(describe(err, opt.AllowDownload), conflict)`,
`internal/collect/collect.go:413`). It is the owner's instruction, not a
rule §4.3.1 states, and it settles no other question of how mixed failures
are presented. Applied with D60's order: a conflict the successful loads
establish follows the failure, as it follows a pattern matching nothing; at
`983a22e` a conflict with no established pattern was reported alone, and a
pattern was named.

Measured on this tree, D62's `dotbroken` with D51's package at `app/` so
that `./cmd/...` loads, through `Collect` under `exclude`, `include` and
`only`, on go1.26.3, go1.26.8 and go1.27.1 (sequential focused runs,
2026-11-08, the Go command on PATH being the toolchain named):

| Target | At `983a22e` | At `704e630` | From `d651ffa` (correction below) |
|---|---|---|---|
| `./empty/... ./broken`, either order; `./nosuch ./broken` | both named | the zero-match line naming the established pattern alone | that line, then the whole load's Go failure, once |
| `./empty/... ./broken ./cmd/...` | `./broken` named too | that line, then D60's conflict under `include` and `only` | that line, the failure, then the conflict |
| `./nosuch ./broken ./cmd/m ./cmd/m.test` | `./broken` named too | `./nosuch`, then the conflict from the re-load | `./nosuch`, the failure, then the conflict |
| `./app ./nosuch ./cmd/m ./cmd/m.test` | `./app` named too | `./nosuch`, then the conflict | `./nosuch`, the failure, then the conflict |
| `./app ./cmd/m ./cmd/m.test` | `./app` named, then the conflict | the whole load's Go failure, then the conflict under `include` and `only` | unchanged |
| `./app ./broken`, either order | both named | the whole load's Go failure | unchanged |

The `983a22e` and `704e630` columns are as measured at those commits.

Pinned by `TestBesideAPatternMatchingNothingAFailedLoadIsNotNamed`,
`TestWhereNoPatternIsEstablishedTheTargetsFailureIsReported`, and, through
the commands, `TestAFailedLoadIsNotReportedAsAPatternMatchingNothing`; each
fails on a copy of `983a22e`. `TestEachPatternMatchingNothingIsNamed` holds
the forms that stay named, alone, beside `./cmd/m` in either order, and
several together: `./nosuch`, `./nosuch/...`, the wildcard inside an
element `./nosuch/foo...` (cmd/go walks from `./nosuch/`, the directory
before the element holding `...`, measured), `./cmd/nosuch/...`, `./empty`,
`./empty/...`, `nosuchstd/pkg`, `./nosuch//...`, `.\nosuch\...` and an
absolute spelling. Each passes on `983a22e` too. Valid spellings
`./cmd//m`, `.\cmd\m` and absolute still load and render `./cmd/m`.
Normalization is unchanged: the probed pattern is compared in collect's
`cleanPattern` form, which on darwin and linux is cmd/go's
`search.CleanPatterns` (read in go1.27.1: `\` rewritten only in a pattern
that is not absolute, `./` kept). Windows spellings are not measured; a
mismatch there establishes nothing and the Go failure is reported.

Unchanged, and passing unchanged: D53's refusal alone (`NoMatch` is false
on a refusal, and `PatternUnmatched` is false on one too;
`TestARefusalBesideAMissingDirectoryIsReportedAlone` adds `./nosuch
./cmd/app` with a checksum missing, which the whole load already refuses, so
no pattern is probed; no target was found whose refusal only a probe meets,
and none is claimed reachable); D60's ordering
(`TestAConflictIsReportedAfterAPatternMatchingNothing`,
`TestAConflictAndAPatternMatchingNothingAreBothReported`); stage 2 before
the zero-match check, which this repair does not touch; file arguments
(`command-line-arguments` refused as owning no module; the Go command's
`named files must be .go files` reported as it gave it beside `./cmd/m`,
`./empty/...` and `./nosuch`, `TestFileArgumentsKeepTheirRefusals`). No Go
invocation kind, flag or record from a failed load is added.

*Consequences recorded, not resolved; superseded in part by the
correction below, which keeps the classifications open and reports the
failures.* Measured with binaries built from
`983a22e` and from `704e630`, go1.27.1: beside `./empty/...`, these are
named at `983a22e` only because any failure was, and are not named now,
each failing the same, exit 2, alone at both: `./sub/p`, a literal
directory holding a module of its own (`main module (example.com/m) does
not contain package example.com/m/sub/p`); `example.com/m/nosuch`, an
import path of the main module naming nothing (`cannot find module
providing package example.com/m/nosuch: import lookup disabled by
-mod=readonly`); and `./...` from a pure go.work root, which §2.1 says
"does not resolve at all" (`pattern ./...: directory prefix . does not
contain modules listed in go.work or their selected dependencies`). Their
text is not evidence by the standard above; whether any of them is a pattern
matching no package, to be named under §4.3.1, is an authority question for
the owner. The second's text is also what an uncached module gives offline.
§9.2 asks for "a clear diagnostic naming what is missing"; for
`./empty/... ./broken` with `./broken`'s module only uncached, the
diagnostic names `./empty/...` and not the missing module, as at `983a22e`,
which named `./broken` instead. Meeting §9.2 in that mixed case needs a rule
for presenting a zero-match beside another failure, which this repair does
not make.

*Carried from `candidate/d51-d62-classifier-fix-20261107`, frozen at
`a35f68e56e1eb822aafdee9453390d85653f6c0d` and not merged.* Its records
were read against `main` on 2026-11-08 and each lead checked here:

- the embed and overlay false positive it filed as D65: live at `983a22e`,
  filed below as D65 with the same number, which `main` had not used, and
  repaired by `704e630`;
- the walk-root derivation, corrected there to the directory before the
  element holding `...`: measured above as that; this repair derives no
  walk root, so nothing is carried;
- the nested-module literal: carried as the first consequence above, an
  authority question;
- two cleaners: that candidate added a second cleaning in `gotool` and then
  removed it; `main` has one, `cleanPattern`, which this repair reuses, so
  only the Windows limit above is carried;
- conflict recovery outside the `NoMatch` gate. *Proposal, not a defect.*
  `./broken ./cmd/m ./cmd/m.test` under `include` reports `./broken`'s Go
  failure alone at `983a22e` and at `704e630`, and D60's conflict is met only
  after `./broken` is repaired. §9 reads no record of a failed load, and no
  requirement found asks DepMag to load patterns again to find more
  findings.

That candidate's other mechanisms and its owner dispositions (a
classification of existing directories outside the build, a C6 and S12
reading, a signal stop, comparison of whole-load and per-pattern text, a
GOROOT rewriting) are not carried, on the owner's brief of 2026-11-08
(relayed), and its records' conclusions about its own commits are
superseded by this entry. The entry stays under *Open* for the reason given
for D51. (D51 was moved to *Fixed* on 2026-12-24. This entry was not, because
its §9.2 question stays open.)

**Corrected in `d651ffa62a2b0171b0a95c4498da82b755650793`, on the same
candidate, 2026-11-08; not accepted on `main`.** The code review of
`40592e8` (2026-11-08, code-reviewer adapter, relayed) found as an AMBIGUITY
that the targets in the consequences above, `./a/empty/... ./...` from a
pure go.work root among them, lost `./...`'s report beside a zero-match.
From `704e630` to `40592e8`, whenever any pattern was established, the
target's failed load was dropped, so what failed was not shown. Two things
are kept apart here: whether such a pattern matches no package, which stays
open, and whether its failure is shown, which this correction settles.

*§9.2, a defect at `40592e8` and at `983a22e`.* §9.2: "When required source
or toolchain is unavailable locally, DepMag fails with a clear diagnostic
naming what is missing." Measured with binaries built from `983a22e` and
`704e630` (the code of `40592e8`), go1.27.1: `example.com/b` requires
`example.com/x v1.0.0` with both checksums, `broken/b.go` imports
`example.com/x/p`, the module cache is empty and the run offline. Alone,
`surface ./broken` names `example.com/x` and gives the offline note.
`./empty/... ./broken`, either order, printed `target matches no package:
./empty/...` at `704e630`, and `./empty/... ./broken` named as matching
nothing at `983a22e`; neither named the missing module. That fails §9.2.

*The owner's instruction of 2026-11-08 (relayed), the reporting rule and its
order.* Where the probe route establishes one or more patterns as matching
nothing and some other pattern's own load failed without establishing
anything, DepMag reports the zero-match line naming the established
patterns, then the target's original combined Go failure, once, through
the existing `describe`, then any conflict the successful loads establish
(`return nil, withConflict(errors.Join(`, `internal/collect/collect.go:407`).
Where every failed pattern is established, the zero-match is reported
alone; where none is, the original failure, as before. `probeUnresolved`
reports only that such a failure occurred (`failed = true`,
`internal/collect/target.go:1067`). Naming the established patterns is
§4.3.1's; naming the unavailable source is §9.2's; this rule, its
application to failures whose classification is open, and the order are the
owner's instruction. §9.1.1's reporting of both configuration findings,
"suppressing the second would mean fixing one to discover the other", is a
supporting analogy, not a rule for composing load errors. The original text
is not deduplicated: the Go command's own `matched no packages` warning and,
offline, its `go: downloading` line can appear beside DepMag's line. The
renderer is unchanged: the analysis root is written `.` and the home
directory `~`, and no other path is rewritten; this settles no other
diagnostic-path question (O8).

*How case B now meets §9.2 (qualified by the correction after the review
of `6631b43`, below).* `./empty/... ./broken`, either order, through
`Collect` and through `surface`, text and `--json`, exits 2 with nothing on
standard output: `target matches no package: ./empty/...`, then `go list
-pgo=off -deps -json …: go: downloading example.com/x v1.0.0`, the warning,
`broken/b.go:3:8: module lookup disabled by GOPROXY=off`, and the offline
note (`TestAFailureBesideAPatternMatchingNothingStaysVisible`,
`TestAFailureBesideAPatternMatchingNothingIsReportedByTheCommand`).

*Not met by this correction, measured; its reading is superseded by the
clarification below, which keeps the measurement.* The semantic review of `40592e8`
(2026-11-08, semantic-reviewer adapter, model Opus, preliminary assessment,
relayed) found, and this session reproduced with the Go command alone on
go1.26.3, go1.26.8 and go1.27.1 on the same tree: when the zero-match is
one of §4.3.1's failing forms, `./nosuch`, `./empty` or `./nosuch/...`,
beside `./broken`, the combined stderr is only `go: downloading
example.com/x v1.0.0` and that pattern's own line. The original failure
names no unavailable module, and `OfflineHint` finds nothing, so §9.2 is
still not met there, as at `983a22e` and `40592e8`. Meeting it would need
the failed pattern's own failure, which the owner's rule does not report.
Open, a §9.2 defect.

*Classifications kept open, failures now shown.* Measured through the
command at `d651ffa`: `./a/empty/... ./...` from a pure go.work root,
either order, names `./a/empty/...` alone on the zero-match line and then
shows `pattern ./...: directory prefix . does not contain modules listed in
go.work or their selected dependencies`. Whether `./...` there, the
nested-module literal `./sub/p`, or the missing main-module import path
`example.com/m/nosuch` is a pattern matching no package under §4.3.1 is
still the owner's question; nothing in this correction depends on it, since
each is now shown either way. `PatternUnmatched` is unchanged.

The tests the earlier columns pinned now require the failure after the
zero-match line, on the owner's instruction, not to make them pass:
`TestBesideAPatternMatchingNothingAFailedLoadIsNotNamed`, the mixed case of
`TestAPatternFailingUnderAnOverlayIsNotAZeroMatch`, and
`TestAFailedLoadIsNotReportedAsAPatternMatchingNothing`. Each of these, and
the two tests of cases A and B above, fails on a copy of `40592e8`. Every
mixed diagnostic they check is also checked for the analysis root, as
given, resolved and home-abbreviated (`TestRootSpellingInCatchesTheHomeAbbreviation`
tests that check). `TestEachPatternMatchingNothingIsNamed`,
`TestWhereNoPatternIsEstablishedTheTargetsFailureIsReported`, the D51,
D53, D60 and file-argument tests pass unchanged.

Not covered, by reading: `nosuchstd/pkg ./broken` with the module uncached
fails without any `NoMatch` needle, so no pattern is probed; the Go failure
names the module, and `nosuchstd/pkg` is not named (measured at `983a22e`
and `40592e8` by the semantic review, relayed; `d651ffa` leaves the gate as
it was, by reading).

**Clarified, 2026-11-08 (records only; production unchanged at
`d651ffa`).** On the owner's brief of that day (relayed), from captures
already taken in this session, with no new run. Each capture is a command's
output as the session recorded it; none was kept as a file. Exit statuses
of the Go commands and of DepMag were not captured in these runs, and the
outputs passed through filters, stated with each.

- *The combined invocation*, the Go command alone on the tree of case B
  (`go list -pgo=off -deps -json <patterns>`, `GOFLAGS=-mod=readonly`,
  `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, an
  empty module cache), standard error only, the scratch root written `<S>`,
  lines beginning `{`, `}` or white space dropped, the first 40 lines kept.
  On go1.26.3 and on go1.26.8, alike:
  - `./nosuch ./broken`: `go: downloading example.com/x v1.0.0` /
    `stat <S>/caseb/nosuch: directory not found`;
  - `./empty ./broken`: the same first line / `no Go files in
    <S>/caseb/empty`;
  - `./nosuch/... ./broken`: the same first line / `pattern ./nosuch/...:
    lstat ./nosuch/: no such file or directory`;
  - `./empty/... ./broken`: the same first line / `go: warning:
    "./empty/..." matched no packages` / `broken/b.go:3:8: module lookup
    disabled by GOPROXY=off`.
  On go1.27.1 the first three were the same; the fourth was cut after its
  first line by the 40-line limit.
- *The probe of `./broken`.* Not captured with the Go command alone. DepMag
  runs it as `go list -pgo=off -deps -json ./broken`, the load
  `surface ./broken` makes, which was captured with binaries built from
  `983a22e` and from `704e630` (the code of `40592e8`), go1.27.1 on PATH,
  the home directory written `<HOME>`, the first 6 lines kept, alike for
  both: `depmag: go list -pgo=off -deps -json ./broken: go: downloading
  example.com/x v1.0.0` / `broken/b.go:3:8: module lookup disabled by
  GOPROXY=off` / (blank) / `the default path performs no network access:
  the module cache or toolchain this project needs is not present
  locally.` / `re-run with --allow-download to fetch it`. The probes of
  `./nosuch`, `./empty` and `./nosuch/...` on this tree were not captured.
- *DepMag's diagnostic.* With the same two binaries and filters:
  `./empty/... ./broken` gave `depmag: target matches no package:
  ./empty/... ./broken` at `983a22e` and `depmag: target matches no
  package: ./empty/...` at `704e630`, each followed by a blank line and
  `analysis is scoped to the target you name; it does not fall back to the
  repository`. No complete diagnostic of `d651ffa`'s code was captured by
  this session for any of these targets. For `./empty/... ./broken` its
  content is what the tests named under case B assert, on go1.26.3,
  go1.26.8 and go1.27.1. For `./nosuch ./broken` the code and semantic
  reviews of `b8ea33d` relayed, as summaries: the zero-match line, then
  the target's failure holding only `go: downloading example.com/x
  v1.0.0` and `stat ./nosuch: directory not found`, with no offline note.

What this establishes, for `./nosuch`, `./empty` or `./nosuch/...` beside
`./broken`, where `example.com/x` is the missing module and
`example.com/x/p` the import:

- *Naming.* The combined failure names the module in the Go command's
  progress line `go: downloading example.com/x v1.0.0`. The statement above
  that it "names no unavailable module" is wrong and superseded, and so is
  `FIRST-RELEASE-SCOPE.md`'s "names no module".
- *Explanation.* No captured line of the combined invocation says that the
  module's source is unavailable. The Go command reported the pattern's
  error, and nothing of the import. The import is not named in it.
- *Familiar wording.* `module lookup disabled by GOPROXY=off` and DepMag's
  offline note are absent: none of `OfflineHint`'s needles is in the
  captured combined stderr (by reading the needle list against it). §9.2
  requires neither text by name.
- *Where the information was.* The probe of `./broken`, which DepMag runs
  on this route, did report the unavailable source, as captured above.
  DepMag was told, and it does not report it. This is an implementation
  limit, not missing evidence: the owner's rule reports the target's
  combined failure, and `probeUnresolved` keeps only that some probe failed
  (`failed = true`), not its error.

*Superseded, with its framing, by the correction after the review of
`6631b43`, below:* whether a diagnostic that names the module only in a
progress line, beside another pattern's error, is "a clear diagnostic naming what is missing"
(§9.2) is not settled here. The record's "Open, a §9.2 defect" is
superseded by this: open, the conformance interpretation unresolved, and
the limit above stated. Nothing here places the case outside the
specification. The limit is not a reason to do so.

`./empty/... ./broken`, either order, is the case the correction repairs.
There the combined invocation itself reports the unavailable source, as
captured on go1.26.3 and go1.26.8 (go1.27.1's capture cut off). At
`40592e8` DepMag dropped that report, which was suppression. From
`d651ffa` it reports it, with the offline note.

*Sanitizer assertions, limits.* The root checks named above are unchanged.
The fixture review of `b8ea33d` (relayed) found that, against its mutation
writing the home directory before the analysis root, only the overlay rows
and D62's `./nosuch` rows fail. Their messages carry a path below the root.
Cases A and B carry no absolute path in the Go text, so their checks cannot
establish that sanitization happened. "Every mixed diagnostic they check is
also checked for the analysis root", above, says what is checked, not that
each check discriminates.

**Corrected after the review of `6631b43`, 2026-11-08 (records only;
production unchanged since `d651ffa`).** The semantic review of `6631b43`
(semantic-reviewer adapter, model Opus, relayed) found, as an AMBIGUITY,
that the open question above was framed on where the module's name
appears, which does not set the residual cases apart: case B names it the
same way.

*The open question, restated.* For the residual literal and wildcard-error
cases described here (`./nosuch`, `./empty` or `./nosuch/...` beside
`./broken`), the module is named in a progress line, but the recorded
combined output contains no explanation that its source is unavailable.
Whether the resulting diagnostic clearly communicates what is missing, as
§9.2 requires, remains unresolved. The question is about those cases and
that evidence only. It is not about case B, and it is not decided here by
the absence of any particular wording.

*Case B, for comparison.* Case B also names `example.com/x` only in the line
`go: downloading example.com/x v1.0.0`: neither `broken/b.go:3:8: module
lookup disabled by GOPROXY=off` nor DepMag's offline note names the module
or the import. What distinguishes it is the additional explanation that
module lookup is disabled, with the note that the needed module cache is
not present locally. §9.2 requires neither that phrase nor the note by
name. The residual interpretation stays open.

*Superseded, both explicitly.*

- The premise that the combined output names no module, written above as
  "names no unavailable module" (the paragraph headed *Not met by this
  correction*) and, in `FIRST-RELEASE-SCOPE.md`, as "names no module". It
  is false wherever the downloading line appears.
- The conclusion that the residual case fails §9.2, written above as "so
  §9.2 is still not met there" and "Open, a §9.2 defect", and in
  `FIRST-RELEASE-SCOPE.md` as "§9.2 is not met where the zero-match is a
  failing form". It is replaced by the open question above. The
  clarification's own wording of that question, marked above, is
  superseded by the restatement here.

The measurements under those statements stand, with their commit context.

*What the case-B tests establish, at `d651ffa` (code unchanged at
`6631b43`).* The tests were run on go1.26.3, go1.26.8 and go1.27.1 on the
tree committed as `d651ffa` (focused runs, 2026-11-08), and under
`make check` at `b8ea33d` and `6631b43` on go1.27.1. The module is
`example.com/x`, required with both checksums and absent from an empty
module cache; the import is `example.com/x/p` in `broken/b.go`. Default
mode `exclude`, both argument orders.

- `TestAFailureBesideAPatternMatchingNothingStaysVisible`
  (`internal/collect/probe_test.go`), through `Collect`, iterates
  `[][]string{{"./empty/...", "./broken"}, {"./broken", "./empty/..."}}`.
  Each order is checked two ways:
  - `wantMixed`. Its comparisons are `want := ErrNoMatch.Error() + ": " + bad + "\n" + describe(ge, false).Error()`
    and `if err.Error() != want {`, after `!slices.Equal(ge.Args, args)`
    requires the error to be the whole load's. It checks structure and
    order: the zero-match line naming `./empty/...` exactly, then that
    load's failure as `describe` renders it, once. It compares the Go text
    with itself, so it fixes no content of it.
  - `for _, says := range []string{"example.com/x", "broken/b.go:3:8: module lookup disabled by GOPROXY=off",`
    with `"re-run with --allow-download"}`, each by `strings.Contains`.
    - `"example.com/x"` is a substring that the downloading line
      satisfies. It establishes that the module's name appears, not that
      it is identified as the missing one, and it would also hold in the
      residual cases.
    - The other two are fixed wording: the Go command's lookup-disabled
      line and the second line of DepMag's offline note. They establish
      that an explanation of unavailability is present in these exact
      words. They do not judge clarity in general.
- `TestAFailureBesideAPatternMatchingNothingIsReportedByTheCommand`
  (`cmd/depmag/probe_test.go`), through `surface`, text and `--json`, in
  the same two orders. It calls `wantFailedRun(t, args, mod, "depmag: target matches no package: ./empty/...", true,`
  with `"broken/b.go:3:8: module lookup disabled by GOPROXY=off")`. That
  helper requires:
  - exit 2 and nothing on standard output;
  - the first line equal to that zero-match line;
  - `strings.Count(msg, says)` and `strings.Count(msg, "go list -pgo=off")`
    each equal to 1.

  The test then requires
  `for _, says := range []string{"example.com/x v1.0.0", "re-run with --allow-download"} {`
  by `strings.Contains`. So it checks structure (first line, one failure),
  the module's name and version as a substring of the downloading line, and
  the same fixed explanation wording.

Neither test asserts the complete diagnostic, the `go: warning` line, or
anything about the residual cases.

*Kinds of evidence, for the statements this correction changes.*

- Observations. These are session-recorded, filtered command output, not
  capture files, and no exit status was recorded for any of them.
  - The Go command alone, combined loads, in the order `./X ./broken`
    only: on go1.26.3 and go1.26.8 for all four targets. On go1.27.1 the
    same for the three residual forms; case B was cut after its first
    line.
  - `./broken` alone: only through DepMag's `surface ./broken`, on
    go1.27.1, with binaries from `983a22e` and `704e630`. It is not a
    separately captured run of the Go command.
- Deduction from unchanged code. DepMag's probe of `./broken` under
  `exclude` is that same `go list -pgo=off -deps -json ./broken`. Under
  `include` or `only` it adds `-test`, which was not observed. That the
  probe reported the unavailable source is therefore observed on go1.27.1
  in that equivalent run, and only deduced for go1.26.3 and go1.26.8.
- Test assertions, as listed above, for the current code's case-B output.
  No complete diagnostic of the current code was preserved.
- Reviewer reports, relayed: the summaries of the residual
  `./nosuch ./broken` output at `b8ea33d`.

**Corrected, 2026-11-09: what the sanitizer rewrites (records only;
production unchanged since `d651ffa`).** On the owner's brief of that day
(relayed), from the source read at `4e0b476`, with no run. The correction
of `d651ffa` above says "The renderer is unchanged: the analysis root is
written `.` and the home directory `~`, and no other path is rewritten".
Its first clause stands. The rest is superseded by this account of
`sanitize` (`internal/gotool/gotool.go:113–124` at `4e0b476`), which makes
three substitutions, in this order, each by `strings.ReplaceAll` over the
message:

- DepMag's own checksum overlay to `<checksum overlay>`:
  `msg = strings.ReplaceAll(msg, e.Overlay, "<checksum overlay>")`
  (`internal/gotool/gotool.go:115` at `4e0b476`). The collection writes
  that overlay for every workspace analysis, `if env.GOWORK != "" && env.GOWORK != "off" {`
  (`internal/collect/collect.go:284–295` at `4e0b476`), and a failed
  invocation's `Error` carries it only when that invocation was given it
  (`e.Overlay, e.SumFile = r.SumOverlay, r.SumFile`,
  `internal/gotool/gotool.go:277–278` at `4e0b476`). It has been there
  since `57e8a9c` (D53), so it already existed when the statement was
  written.
- The Runner's directory to `.`: `Root: r.Dir`
  (`internal/gotool/gotool.go:276` at `4e0b476`), the directory DepMag runs
  in (`dir, err := os.Getwd()`, `cmd/depmag/main.go:155` at `4e0b476`). It
  is the analysis root only when DepMag runs there, as D49 records.
- The home directory to `~`, when it is known and is neither empty nor `/`.

No other path is rewritten. Each substitution applies wherever its text
occurs, inside a longer path too (D34). This corrects what the earlier
statement says the sanitizer does. It reaches no conclusion about any
output this entry records: which substitutions changed a given recorded
diagnostic depends on its own text, and much of that output is filtered
or session-recorded, not complete.

*Corrected after the reviews of `e9bf460`, 2026-11-09.* The first text of
this paragraph also said that the cases this entry measures ran outside a
workspace from the directory that is the analysis root, and that their
recorded output was therefore unaffected. That is superseded. This entry
records workspace cases: `./a/empty/... ./...` from a pure go.work root,
and D53's refusal beside `./nosuch`, whose test,
`TestARefusalBesideAMissingDirectoryIsReportedAlone`, runs `Collect` in
the workspace member `app`, `Dir: filepath.Join(root, "app")`
(`internal/collect/probe_test.go:458` at `4e0b476`), not at the analysis
root.

Two sibling statements, read with this one and left as written: D66's
parenthesis, "the analysis root `.`", names the same directory the same
way; D49's "and nothing else", written on 2026-10-05, before `57e8a9c`,
omits the overlay substitution, which D26 names. This changes no sanitizer
behaviour, repairs no comment, settles nothing of O8 and adds nothing to
the release gate.

**ADR-0011, 2026-11-27.** The note "this settles no other diagnostic-path
question (O8)" resolves: O8 is settled, and an error message may show any
path (ADR-0011, D2). Status unchanged.

## Fixed

### D74 — A path that leaves first-party code through the standard library is reported as leaving through a `local` module

*Moved here from *Open* with its fix, as the owner's task for ADR-0016
directs, its case 3 included.* Decided by ADR-0016, accepted at `a8417ba`
(`a8417baedef1d3edb6a7b44a31e8a52dcb8fde50`), and fixed by `e53e86d`
(`e53e86ddf421be385b4ee21083e2262870e9a1ea`):

- **the cause:** each path that no direct root controls has an origin, of one of
  three kinds: a `local` module, a matched package that belongs to no module, or
  a standard-library package that first-party code imports (§4.8). `surface`,
  `impact` and `who` name the origins, and blame a `local` module alone only where
  every origin concerned is one. They advise a classification only where a `local`
  module is an origin;
- **the documents:** `ownerless_origins`, `retained_origins` and
  `unowned_path_origins` give the origins (§8.4). `retained_via_local` keeps its
  name and its contents, and its name is no evidence of a `local` module;
- **case 3:** external code reached only from a matched package that belongs to
  no module is in the target's surface, and is ownerless (§4.3.1). The counts are
  as they were.

Pinned by ADR-0016's F1 to F28: `TestOriginsOfUnownedPaths`, whose F1 to F3 are
cases 1 and 2 and whose F4 to F6 and F14 are case 3, and
`TestScreensWithLocalOriginsAreTheBase` (`cmd/depmag/origins_test.go`);
`TestOriginListsShowTenThatAreNotLocal` (`internal/report/origins_test.go`); and
F15 in the `origins_test.go` of `internal/scopecheck`, `internal/corpusownership`
and `internal/corpusreport`. F9's two mutants of the identity's guard were run and
exited 2, and are not committed. What the text below says of the entry being
undecided or not fixed describes it before that commit.

Filed on the owner's direction of 2026-12-24, as a record only. An `-overlay`
in `GOFLAGS` can make a standard-library package import an external module.
DepMag then says that a `local` module leads to that module's packages, where
the target reaches no `local` module, and `surface` and `who` advise resolving
an ownership that is not there to resolve.

**Setup.** Measured at `90556a1` on go1.27.1, darwin/arm64, offline, with
`GOENV=off`, `GOWORK=off`, `GOPROXY=off` and scratch caches. `$S` is a scratch
directory outside the tree. `$S/testmodes` is a copy of
`internal/collect/testdata/testmodes` with one package added, `lone`, which
imports nothing and whose test file imports only `testing`. The installed
toolchain was not modified. `$S/zq.go` and `$S/ov.json` are the two files that
`testingImportsAaa` (`cmd/depmag/unwritten_test.go`) builds for ADR-0015's
fixture:

```text
$S/zq.go     package testing

             import _ "corp.example/aaa"

$S/ov.json   {"Replace":{"$GOROOT/src/testing/zq.go":"$S/zq.go"}}
```

Each command ran in `$S/testmodes` with `GOFLAGS=-overlay=$S/ov.json`, and
again with `GOFLAGS` empty as the control. Each also ran with `--json`, except
case 1's `impact`.

**Case 1: `testing` is the only route to `corp.example/aaa`.**

| Command | With the overlay | Control |
|---|---|---|
| `depmag surface --tests=include ./lone` | exit 0; `external packages: 1`, `direct roots: 0`, `INCOMPLETE` | exit 0; `external packages: 0`, `complete` |
| `depmag who --tests=include --module ./lone corp.example/aaa` | exit 0; no direct-root owner, `INCOMPLETE` | exit 2; `no module named corp.example/aaa is reachable from ./lone` |
| `depmag impact --tests=include ./lone corp.example/aaa` | exit 2; reachable, not a direct root | exit 2; not among the external modules reached |

`surface` prints nothing under the boundaries' heading, and then says that
they are named above:

```text
Unresolved local boundaries

Ownerless external packages
  1  (every path to them leaves first-party code your target reaches
      on its own, through a local module, so no direct root owns them)

Resolve ownership in .depmag.json before relying on root-level rankings.
...
Direct roots
  none. External surface is reachable, but no direct root owns any of it:
  every path to it leaves first-party code your target reaches on its own,
  through a local module. The boundaries are named above.
```

`who` prints:

```text
Direct-root owners
  none: no direct root reaches this subject. Every path to it leaves
  first-party code your target reaches on its own through a local module.
...
  Resolve ownership of the local modules on those paths to determine the removal condition.
```

The documents carry `"ownership_complete": false`,
`"unresolved_local_boundaries": []` and `"ownerless_external_packages": 1`,
and `who`'s also `"all_paths_root_owned": false` and
`"unowned_path_boundaries": []`. They agree with §4.8's rule that
`ownership_complete` is false iff some reachable external package is
ownerless. `modules` holds `corp.example/aaa` as `external` and
`example.com/tm` as `first-party`, and none as `local`. In
`surface.packages`, `testing` imports `corp.example/aaa`.

The advice asks for the ownership of a boundary, and there is no boundary to
classify. Four configurations were tried on the same `surface` run, each given
with `--config` and each exiting 0:

- `testing` as first-party, `testing` as external, and `std` as first-party:
  each rule `matched no module in this target`, and the run prints the same
  `INCOMPLETE` and the same advice;
- `corp.example/aaa` as first-party: `external packages: 0` and `complete`.
  That takes the package out of the surface by claiming it as the project's
  own. It gives it no owner and names no boundary.

**Case 2: the target also imports `corp.example/aaa` directly.** The target is
the fixture's own `./app`.

| `depmag impact --tests=include ./app corp.example/aaa` | With the overlay | Control |
|---|---|---|
| exit | 0 | 0 |
| `Packages lost` | 0 | 1 |
| `Retained` | 1 | 0 |
| the split | `via an unresolved local boundary    1` | `via unresolved local                0` |
| `Root module still reachable` | yes | no |
| `lost_packages` | `[]` | `["corp.example/aaa"]` |
| `retained_via_local` | `["corp.example/aaa"]` | `[]` |

- `impact` also prints "also reachable across an unresolved local boundary,
  which no direct root controls".
- `surface --tests=include ./app` exits 0 both ways and says `complete` both
  ways. With the overlay its row for `corp.example/aaa` has `VIA-LOCAL` 1 and
  `LOST` 0, and the cross-check is not run because "these roots have surface
  that survives only across an unresolved local boundary". Without it the
  table has one `SHARED` column and the row has `LOST` 1. In the document,
  `retained_via_local` is as in the table above.
- `who --tests=include --module ./app corp.example/aaa` exits 0 both ways.
  With the overlay it says, correctly, "INCOMPLETE — at least one path to this
  subject is controlled by no direct root", and then "Resolve ownership of the
  local modules on those paths to determine the full condition." Its document
  has `"all_paths_root_owned": false` and `"unowned_path_boundaries": []`;
  the control has `true` and `[]`.
- No module in the three documents is `local`.

**Case 3: `testing` is itself a matched package.** This tests ADR-0003 rule 8,
which cases 1 and 2 do not, since every package their targets match belongs to
a module. `depmag surface testing ./lone`, under the default
`--tests=exclude`, exits 0 with the overlay and reports one external package,
no direct root, one ownerless external package and case 1's sentences. The
control exits 0 with no external package and `complete`. `depmag who --module
testing ./lone corp.example/aaa` exits 0 with case 1's sentences, and the
control exits 2, not reachable. Rule 8 says that such a package "contributes no
external surface". Read as a statement about what is reached through it, it is
false here. Read as a statement about that package alone, it is not
contradicted. Which reading governs is not decided here. Lemma 3 and
`unresolvedBoundaries`' comment (list B, below) cite rule 8 for the package
having no module, and say themselves that it reaches no external package, which
is false here on either reading. No package
of `lone` is on the path: it starts at `testing` and never enters `F0`.

**Where the wording is right.** Two fixtures with a real `local` module, run
in scratch copies with no overlay, `GOFLAGS` empty and `GOWORK` unset, each
command exiting 0:

- `ownerless`, in `$S/ownerless/app`: `depmag surface ./cmd/app` prints the
  same sentences for two ownerless packages, names
  `example.com/ol/tools  [go.work]` under the boundaries' heading, and lists
  it as an unclassified `local` module. `depmag who --module ./cmd/app
  corp.example/e` says "passes through an unresolved local boundary
  (example.com/ol/tools)". The document has that module in
  `unresolved_local_boundaries`.
- `localboundary`, in `$S/localboundary/app`: `depmag impact ./cmd/app
  corp.example/e` prints `via an unresolved local boundary    1` and lists
  `example.com/lb/tools  [go.work]`. `who` names that module.

`localboundary`'s `impact` document and case 2's both have
`"ownership_complete": true`, `"unresolved_local_boundaries": []` and one
package in `retained_via_local`. They differ on this point only in `modules`,
where `localboundary`'s has a `local` module. `who`'s document tells them
apart: `unowned_path_boundaries` names the module there and is empty here.

**v0.2.0, measured here too.** A binary built from the tag `v0.2.0`
(`3f0065e`) gave, on every command above except the `--config` runs, which it
was not given, the same exit codes and the same standard output and standard
error as `90556a1`, the producer's identification apart. The defect is
therefore released.

**Relayed, kept apart.** An outside review that the owner relayed reported
cases 1 and 2 on `main` at `90556a1` and on v0.2.0, on go1.27.1 darwin/arm64.
Its commands were not seen here. What was relayed of its results agrees with
the measurements above.

**The code follows the definitions of §3.2, §3.4 and §4.8.** Whether case 3's
count also follows §4.3.1 depends on the reading of rule 8, above.
Two assumptions meet here, and the overlay makes both false:

- **A:** a path that no direct root owns leaves `F0` through a `local` module;
- **B:** the standard library reaches no external code.

`OwnerSets` puts every surviving package that no other root owns in
`viaLocal`, which is §4.8's `S_X \ S_X^root`. `frontierExits` does tell exits
that are not `local` modules apart, as `other`, but only `Who` reads it, and
only to decide completeness; the name of the exit is not reported. ADR-0004
already calls the sentence "false in its own terms" where no `local` module is
on the path (*Alternative C*, below), about a different graph.

**Every place found that states or depends on A.** Lines are at `90556a1`.

- The specification, up to §4.8: §2.4, "Traversal stops at the first edge
  leaving it" (`spec/depmag_spec.md:372–374` at `90556a1`), which names two
  exits; §3.4, "along a path through an unresolved `local`" (`:662–665`);
  §4.8's heading for the list, "Unresolved local boundaries" (`:1350–1352`);
  §4.8's example, "every path to them leaves the first-party closure through
  a" (`:1355–1356`); its advice, "Resolve ownership in .depmag.json"
  (`:1358`); its document, "unresolved_local_boundaries" (`:1366`); the
  definition of ownerless, "leaves `F0` through an unresolved `local` module"
  (`:1397–1399`); on variants, "reached only through a `local` module does not
  make its package ownerless" (`:1406–1409`); the case for the split, "a
  package can survive through" (`:1418–1420`); `S_X^local`, "retained only via
  an" (`:1426–1427`); the note on `R_Y`, "so a package retained only"
  (`:1433–1435`); the display rules, "with the local portion reported
  separately" (`:1443–1445`); `who`'s example, "passes through an unresolved"
  (`:1455–1460`); the last paragraph, "the unresolved boundary is exactly what
  the user needs" (`:1480–1482`).
- The specification, after §4.8: §6.2, "retained-via-local surface"
  (`spec/depmag_spec.md:1618–1619` at `90556a1`); §6.3's example, "via
  unresolved local 0" (`:1658`); its rule, "It may not do so when the local
  portion is non-zero" (`:1673–1676`); its incomplete example, "are reachable
  only through" (`:1687–1694`); §7.2, "so are the retained-via-local"
  (`:1958–1961`); §8, "only boundaries on ownerless paths" (`:2133`); §8.1,
  "RetainedViaLocal" (`:2307`); §8.2, "local boundaries on unowned paths"
  (`:2349`); §8.4's envelope, "unresolved_local_boundaries" (`:2380–2381`);
  its join, "retained_via_local" (`:2454`); its `surface` rows,
  "retained_via_local" (`:2463`); §8.4, "the boundaries on paths to the
  projected ownerless packages" (`:2472–2473`); on `SharedPackages()`, "is the
  union of `retained_by_root` and `retained_via_local`" (`:2482–2483`); on
  `who`, "unowned_path_boundaries" (`:2525–2528`); §10.2 on `who`, "with the
  boundaries that make it incomplete" (`:2869–2870`); §14.1, "retained via an
  unresolved local" (`:3278`), which it calls an artefact of incomplete
  ownership.
- The specification's fixture tables and protocol: §11 on retention, "direct
  root retained only via an unresolved local boundary"
  (`spec/depmag_spec.md:2966` at `90556a1`); on completeness, "local module on
  the only path to external code" (`:2968`); on the split, "package reachable
  via a root and via a local boundary" (`:2970`); on the identity, "by a local
  module the target imports" (`:2971`); on `who`, "with one root path and one
  local path" (`:2972`); on configuration, "local boundary resolved by config"
  (`:2974`); §14.4, "does not by itself bar an otherwise admissible target"
  (`:3466`); and, "either resolved by configuration or excluded"
  (`:3472–3473`); §14.6, "the aggregate has a root with non-empty `S_X^local`"
  (`:3596`).
- ADR-0004: its context, "broken through an unresolved `local` boundary"
  (`docs/decisions/ADR-0004-frontier-stopping-traversal.md:29` at `90556a1`);
  rule 3, "already treats local retention as its own" (`:179–180`);
  Alternative B, "when the only surviving path to it leaves `F0` through an
  unresolved `local` module" (`:398–399`), true of its graph; the text A4
  replaces, "when an unresolved `local` module sits on" (`:689–690`); the text
  A4 proposes, "along a path through an unresolved `local`" (`:701–704`); the
  text A5 replaces, "retained only via an" (`:718–719`); the text A5 proposes,
  "retained only via an" (`:728–729`); and again, "so a package retained only"
  (`:735–737`).
- ADR-0005: on an empty relation, "trace of an unresolved `local` boundary"
  (`docs/decisions/ADR-0005-corpus-sample-unit.md:374–377` at `90556a1`);
  quoting §4.8, "every path to it leaves `F0` through an unresolved `local`
  module" (`:509–511`); the checker's input, "retained_via_local" (`:714`);
  its count, "counts the roots whose `retained_via_local` is" (`:733–734`);
  its unscored exit, "root with a non-empty `S_X^local`" (`:738–739`).
- ADR-0007: quoting §4.8, "leaves `F0` through an unresolved `local` module"
  (`docs/decisions/ADR-0007-who-packages.md:254–255` at `90556a1`); and,
  "reached only through a `local` module" (`:261–264`); quoting §8.2, "local
  boundaries on unowned paths" (`:309`); quoting §8.4, "retained_via_local"
  (`:329`); and, "boundaries on paths to the projected ownerless packages"
  (`:336–337`); and, "unowned_path_boundaries" (`:357–360`); quoting §10.2,
  "boundaries that make it incomplete" (`:377–378`); step 3 of its derivation,
  "through an unresolved `local` module" (`:663–665`).
- ADR-0008: D1, "route leaves `F0` through a `local` module, or starts at a
  matched package" (`docs/decisions/ADR-0008-who-all-paths.md:355–357` at
  `90556a1`); quoting §10.2, "boundaries that make it incomplete"
  (`:269–270`); quoting §8.2, "local boundaries on unowned paths" (`:893`);
  and, "local boundaries on unowned paths" (`:919`).
  Case 3 is the second kind of route. Case 1 is neither.
- The manual: on incomplete attribution, "External code reached only through
  it has no direct" (`docs/USER-MANUAL.md:337–342` at `90556a1`), the only
  cause it gives; the boundaries' row, "modules those paths pass through"
  (`:347`); the advice's row, "classify the boundaries" (`:349`); on the
  split, "When a root keeps packages only across a `local` module" (`:354`);
  the `VIA-LOCAL` row, "only across an unresolved `local` module" (`:360`);
  its example, "survives only across an unresolved local boundary" (`:373`);
  and, "VIA-LOCAL" (`:376`); `impact`'s example, "via unresolved local"
  (`:438`); `impact`'s split, "via unresolved local" (`:481`); the `Retained
  modules` row, "or the unresolved boundary" (`:486`); `who`'s `Ownership`
  row, "module a path passes through" (`:560`); the incomplete condition,
  "names the module to classify" (`:571–573`); the envelope,
  "unresolved_local_boundaries" (`:637`).
- `surface`'s screen: the heading `attribution` prints, "Unresolved local
  boundaries" (`internal/report/surface.go:175` at `90556a1`); `attribution`,
  "through a local module, so no direct root owns them" (`:184–186`); its
  advice, "Resolve ownership in .depmag.json" (`:187`); its comment, "names
  the unresolved local" (`:149–150`); `identityStatement`, "survives only
  across an unresolved local boundary" (`:296`); the column, "VIA-LOCAL"
  (`:476`); `table`, "reachable only across an unresolved local" (`:494–495`);
  its comment, "wording is then never used anywhere on the screen"
  (`:392–395`); `emptyTable`, "The boundaries are named above" (`:588–589`);
  its comment, "leaves the first-party closure through an" (`:564–565`).
- `impact`'s screen: `Impact`, "via an unresolved local boundary"
  (`internal/report/impact.go:134` at `90556a1`); and, "via unresolved local"
  (`:137`); `anyRetainedViaLocal`'s comment, "only across an unresolved local
  boundary" (`:178`); `retainedModules`, "also reachable across an unresolved
  local boundary" (`:343`); its comment, "retained only across an unresolved
  local" (`:291–292`).
- `who`'s screen: with no owner, "your target reaches on its own through a
  local module" (`internal/report/who.go:74` at `90556a1`);
  `removalCondition`, "the local modules on those paths" (`:146`); printed at,
  "to determine the removal condition" (`:154`); and at, "to determine the
  full condition" (`:157`).
- The documents' fields: the envelope, "unresolved_local_boundaries"
  (`internal/report/document.go:59` at `90556a1`); `impact` and `surface`,
  "retained_via_local" (`:203`); `who`, "unowned_path_boundaries" (`:304`).
- The analysis: `OwnerSets`, "viaLocal = append(viaLocal, p)"
  (`internal/reach/owners.go:271–272` at `90556a1`); its comment on
  Alternative B, "to it leaves F0 through an unresolved" (`:103–104`), true of
  that graph; `unresolvedBoundaries`' comment, "has a non-external head"
  (`:424–430`), whose "Sound and complete" holds of the `local` heads alone;
  and, "its module is listed here" (`:438–444`); `Impact`'s invariant message,
  "retains only via a local boundary" (`internal/reach/impact.go:273` at
  `90556a1`); `Who`'s comment, "modules such a path leaves F0 through"
  (`internal/reach/who.go:105` at `90556a1`).
- The model: `RetainedViaLocal`, "retained only via an"
  (`internal/model/model.go:124–125` at `90556a1`); and, "retained only
  through an unresolved `local`" (`:135–137`); `Attribution`, "rather than
  through an unresolved `local` boundary" (`:144–145`); `OwnerlessPackages`,
  "every path to them leaves F0 through an unresolved `local`" (`:230–231`);
  `UnresolvedLocalBoundaries`, "modules that lie on those ownerless paths"
  (`:237–238`); `RootOwnersAfter`, "X can survive through an unresolved
  `local` boundary" (`:328–329`); `TargetIdentity`, "along a path through an
  unresolved `local` module" (`:584–586`); `RootsRetainingViaLocal`,
  "RootsRetainingViaLocal" (`:616`); `OwnershipResult`, "incomplete and name
  the boundary" (`:726–727`); `UnresolvedBoundaries`, "local boundaries on
  unowned paths" (`:765–767`).
- `LocalBoundariesReaching`'s comment: its first line, "names the unresolved
  `local` modules through which" (`internal/reach/owners.go:476–478` at
  `90556a1`).
- The reported view: `UnresolvedLocalBoundaries`, "modules on paths to those
  packages" (`internal/collect/reported.go:103–104` at `90556a1`); on the
  root's survival, "X can survive across a local boundary" (`:382–383`); an
  invariant message, "retained only via a local boundary" (`:421`).
- `internal/corpusreport`: `Retention`'s comment, "retained via an unresolved
  local" (`internal/corpusreport/retention.go:13–15` at `90556a1`); and, "So X
  is retained only via a local boundary exactly when" (`:28–33`); `LocalOnly`,
  "retained only via an unresolved local boundary" (`:47–48`); the
  classifier's read, "r.RetainedViaLocal" (`:109–112`); the reader's field,
  "retained_via_local" (`internal/corpusreport/evidence.go:554` at `90556a1`);
  its refusal, "has no retained_via_local" (`:681–682`); its other field,
  "unresolved_local_boundaries" (`:542`); and that field's refusal, "no
  unresolved_local_boundaries" (`:625–626`); the reports' signal, "unresolved
  local boundaries" (`internal/corpusreport/blocks.go:406` at `90556a1`); a
  column, "unresolved_local_boundaries" (`:414`); a column, "Retained only via
  local" (`:577`); a row, "Roots retained only via a local boundary" (`:602`);
  a column, "Roots retaining via local" (`:637`); a summary line, "with a root
  retaining via a local boundary" (`:654`); a column, "Retained only via local
  (Σ)" (`:787`); the archive's columns, "unresolved_local_boundaries"
  (`internal/corpusreport/tables.go:195` at `90556a1`); then,
  "retained_only_via_local" (`:216`); then, "roots_retaining_via_local"
  (`:234`); and, "retained_only_via_local" (`:265`); its verdict,
  "len(a.RetainingViaLocal()) > 0" (`internal/corpusreport/reconcile.go:1838`
  at `90556a1`).
- `internal/corpusownership`: the reader's field, "retained_via_local"
  (`internal/corpusownership/document.go:104` at `90556a1`); its refusal,
  "lacks root, reachable_packages or retained_via_local" (`:170–171`); its
  other field, "unresolved_local_boundaries" (`:97`); and that field's
  refusal, "unresolved_local_boundaries or ownerless_external_packages"
  (`:134–135`); the admission record, "roots_retaining_via_local"
  (`internal/corpusownership/admit.go:68` at `90556a1`); on an incomplete one,
  "the owner resolves it by configuration or excludes the target"
  (`:151–153`); its refusal, "ownership_complete is false; unresolved local
  boundaries" (`:155`); the review's list, "unresolved local boundaries"
  (`internal/corpusownership/review.go:20–21` at `90556a1`).
- `internal/scopecheck`: the reader's field, "retained_via_local"
  (`internal/scopecheck/compare.go:38` at `90556a1`); its count, "counts the
  roots whose `retained_via_local` is" (`:56–57`); its refusal, "has no
  retained_via_local list" (`:130–131`); `compare`'s comment, "aggregate
  retains surface through an unresolved `local` boundary" (`:278–280`); its
  output, "retaining_via_local" (`:327`).

**Every place found that states or depends on B.** Lines are at `90556a1`.

- The specification: §4.3.1, "contributes no external surface"
  (`spec/depmag_spec.md:909–911` at `90556a1`), false in case 3 on the reading
  above.
- ADR-0003: rule 8, "contributes no external surface"
  (`docs/decisions/ADR-0003-matched-packages.md:858–860` at `90556a1`), false
  in case 3 on the same reading.
- ADR-0004: Lemma 3, "and reaches no external package"
  (`docs/decisions/ADR-0004-frontier-stopping-traversal.md:230–231` at
  `90556a1`), false in case 3; and with it the lemma's first claim, "always
  has at least one edge whose tail is in `F0`" (`:225`).
  What follows for the propositions that apply the lemma was not analysed.
- `unresolvedBoundaries`' comment: first, "stdlib imports only stdlib and
  reaches no external package" (`internal/reach/owners.go:442–443` at
  `90556a1`), false in all three cases; then, "That is why the argument holds
  on every real graph" (`:459–462`), whose reason is false in case 3.
- The last-crossing argument, which needs Lemma 3's first claim:
  `unresolvedBoundaries`, "the last edge of any path to it whose tail is in
  F0" (`internal/reach/owners.go:424–427` at `90556a1`); `Who`, "last edge
  with its tail in F0" (`internal/reach/who.go:117–121` at `90556a1`);
  `OwnershipResult.Assert`, "with its tail in F0 either enters an external
  package" (`internal/model/model.go:793–797` at `90556a1`).
- `frontierExits`' comment: on `other`, "is empty on every real graph"
  (`internal/reach/owners.go:505–507` at `90556a1`).
  By reading, that is false without an overlay too: the function puts every
  standard-library package that a package of `F0` imports in `other`. What B
  gives is that no walk from `other` reaches an external package, which is
  false in all three cases.
- `ownsNoModule`'s comment: repeating rule 8, "contributes no external
  surface" (`internal/collect/target.go:981–983` at `90556a1`), the same.
- The manual states B nowhere that was found.

The authority against A's sentence is ADR-0004's *Alternative C*: "The report
would be false in its own terms"
(`docs/decisions/ADR-0004-frontier-stopping-traversal.md:422–427` at
`90556a1`). ADR-0015's *Required fixtures* already require case 2's `who` run,
under an overlay that adds to "the standard library's `testing` a file
importing `corp.example/aaa`"
(`docs/decisions/ADR-0015-output-that-cannot-be-written.md:419` at `90556a1`),
so the Accepted ADRs hold both B and a fixture in which it is false.

Beyond those sources, and not exhaustively: comments in
`internal/reach/owners_test.go`, `internal/reach/who_test.go` and
`internal/collect/target_test.go` state B, and tests in `internal/report` pin
the sentences; D9 in this file rests on "stdlib imports only stdlib"; the
README says "Retention through an unresolved `local` boundary would not
count".

**How it was searched, and what the lists leave out.** At `90556a1`, the
specification, the 15 ADRs, which are all Accepted, the manual and the Go files
that are neither tests nor under `testdata` were searched with the patterns
below, ignoring case and line breaks, with comment markers, backticks and
asterisks removed. Other places were found by reading around the hits and by
the reviews of this record, so not every place listed matches a pattern.

```text
A  via.{0,4}unresolved local | via a local boundary | via.local |
   RetainedViaLocal | RetainingViaLocal | S_?X?\^local |
   unresolved_?local_?boundaries | unowned_?path_?boundaries |
   UnresolvedBoundaries | unresolved local | unresolved boundar |
   local boundar | (through|across|behind) (an?|the)? ?(unresolved )?local |
   local module | local path | local retention | resolve ownership |
   resolved? (it )?by config | (that|which) make it incomplete |
   name the boundary | names? the module to classify |
   no direct root (owns|controls) | leaves? (F0|the first-party closure) |
   (attribution|ownership) (is )?incomplete |
   incomplete (attribution|ownership)
B  no external (surface|package) | reaches no external | imports? only |
   (standard library|stdlib) (imports|reaches) | (every|any) real graph |
   always has at least one edge | last edge | last.crossing |
   (owns|owning) no module | moduleless
```

The lists are meant to hold the places that give a `local` module as the
cause, define or show a field by it, or read such a field from a document, and
for B the places whose argument needs it. Some listed places are true of the
graph they describe. Most hits were left out: code that passes a value on or
counts it, uses of `S_X^local` as a set and nothing more, statements about
`local` modules as such, statements about incompleteness that name no cause,
and arguments about a last edge that do not need B, such as §3.4's, which takes
the edge from `p ∈ L_A`. A place that depends on either assumption in other
words can have been missed.

Not searched for these lists: test files, `testdata`, `docs/ARCHITECTURE.md`,
`docs/decisions/PENDING-DECISIONS.md` and the records under
`docs/implementation/`, some of which carry the field names; and, because it
cannot be done from here, programs outside this repository that read
`retained_via_local`, `unresolved_local_boundaries` or
`unowned_path_boundaries`.

**Severity:** a wrong cause on `surface`, `impact` and `who`; advice on
`surface` and `who` to classify a boundary, where there is none; and, in the
JSON of `surface` and `impact`, a package under `retained_via_local` that no
`local` module retains.
In cases 1 and 2 the counts, `LOST` and `ownership_complete` are what §3.2,
§3.4 and §4.8 define. In case 3 they follow the same definitions, but whether
that package should be counted is open, by rule 8 and §4.3.1. It was reached
with an overlay that changes the standard library. No other way to reach it was
looked for.

**What a fix needs.** The specification itself states both assumptions, so a
fix is semantic: a Proposed ADR, reviewed, and accepted by the owner before
normative behaviour changes ("draft or revise a Proposed ADR",
`GOVERNANCE.md:76–84` at `90556a1`). Two things are undecided, and nothing here
decides them:

- what DepMag should print for a path that no direct root owns and that leaves
  through something other than a `local` module, or never enters `F0`;
- how the JSON should represent retention outside direct roots, including
  compatibility for the existing consumers of `retained_via_local`. In this
  repository they are `internal/corpusreport`, `internal/corpusownership` and
  `internal/scopecheck`.

Case 3 raises a further question, also undecided: whether external code reached
only from a matched package that owns no module is part of the surface.

Not fixed here: no specification text, ADR, code or fixture was changed for it.

### D66 — `gotool.Error`'s comment attributes to §9.4 a prohibition on paths in failure diagnostics

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`c2e7c87` (`c2e7c87eceb7ef34bdde98c5af611f9f0b7bb9e0`), which corrected both
comments: neither now attributes to §9.4 a ban on paths in an error message,
and both say that §9.4 permits one. `2ca518b`
(`2ca518bd07a51ff210a494a584d6771ae1e16065`) then limited the test's comment
to the runs in that test. In Go files the two commits change comments only, so
the sanitizer and every assertion are as they were, and no test pins the
wording. What the text below says of the entry being open and of the comments
being unrepaired describes them before `c2e7c87`. The reviews of `d3cad30`
found the same attribution in a third comment, outside this entry as filed:
the one above `TestErrorsAreSanitized` opened "§9.4 applies to failures"
(`internal/gotool/gotool_test.go:59` at `4dc0844`). It was corrected in
`080f24a` (`080f24a26ebc7a352ed1d4657447e91b4bc67e1a`), which changes comments
only, and its wording was made exact in `564a441`
(`564a441d0f3a69d51cce851aec3a1c1fff8e838a`) and `b7e1dca`
(`b7e1dcaae124ab6c0aa3b374d27398d61a6411aa`): it now says that removing `Root`,
the working directory assigned to the Go command, is DepMag's choice and that
§9.4 permits an error message to show it. No test pins its wording.

A defect in source documentation, filed on the owner's brief of 2026-11-08
(relayed), from the source and the specification read by this session. No
run reproduces it, since the comment computes nothing. The comment on
`gotool.Error`'s `Root` field reads "the Go command reports absolute paths,
and §9.4 forbids a machine-local path in output - a rule the failure path
has to obey too, not only the success path" (`internal/gotool/gotool.go:85–87`
at `4dc0844`, from `fcbebad`).

The defect is the attribution. The comment gives §9.4 a blanket
prohibition covering failure output, and §9.4's text states none.

- §9.4 governs the normalization of canonical output: machine-local paths
  "must never reach canonical output", with a list under "Canonical output
  excludes". It also constrains a suggested command: "A suggested command
  carries no absolute path." It says of a `replace` path outside the root
  that "the path appears only in diagnostics".
- §8.4 keeps the Go command's load errors out of the document and describes
  their text as unnormalized: "whose text is not normalized (§9.4)".
- The broader absolute-path rule is the Accepted ADR-0001's: "An absolute
  path never appears in output, on any path, success or failure."
  (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`). The
  comment's "a rule the failure path has to obey too" is in substance that
  rule. It predates the rule's ADR-0001 text, and gives it the wrong
  source.
- `docs/decisions/PENDING-DECISIONS.md` O8 records two open questions:
  - first, how far ADR-0001's rule reaches, including whether it reaches a
    diagnostic;
  - second, what §9.4's diagnostics clause does, read as a permission or as
    a limit.

This entry settles neither question. It does not authorize removing the
failure-path protection the sanitizer gives (`sanitize`, which writes the
checksum overlay `<checksum overlay>`, the analysis root `.` and the home
directory `~`), and it does not authorize any new redaction. A later repair
of the comment must account for O8's first question, which is open. Nothing
here prescribes deleting the comment's failure-path clause as though that
question were resolved. Open. The comment is unchanged.

*Revised after the review of `6631b43`, 2026-11-08.* The first text of this
entry said that §9.4 gives the rule "only for canonical output", leaving out
its suggested-command sentence. It placed the question on diagnostics in
O8's second question rather than its first, and did not name ADR-0001's
rule. Those statements are superseded by the text above.

**ADR-0011, 2026-11-27.** Stays open, and is no longer blocked. Under the
owner's ruling of 2026-11-25 an error message may show any path (§9.4), so
the comment's claim is false in substance as well as in attribution, and
its repair may state that the failure path is permitted to show a path. The
test comment "§9.4 applies to the failure path too."
(`cmd/depmag/main_test.go:77` at `4dc0844`), above
`TestDiagnosticsCarryNoMachineLocalPath`,
makes the same attribution and is false under §9.4 as amended (ADR-0011,
*Required fixtures*); it joins this entry. Neither comment is repaired
here.

### D65 — A package failing under a user's overlay is reported as a target matching no package

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`704e630` (`704e630aea81fadd91517fff74642d82d850e62e`) and corrected in
`d651ffa` (`d651ffa62a2b0171b0a95c4498da82b755650793`). The test that pins it
is named below. What the text below says of staying under *Open* describes
the entry before this move.

Found by the semantic review of the D51/D62 investigation (2026-11-06 and
07, relayed), filed as D65 on the unmerged
`candidate/d51-d62-classifier-fix-20261107`, and filed here from this
measurement. The number was free on `main`. Measured with the Go command
alone on go1.26.3, go1.26.8 and go1.27.1, offline, the user's `-overlay` in
GOFLAGS:

- `cmd/emb` embeds `*.txt`, and the overlay replaces an absent
  `cmd/emb/gone.txt` by itself: `go list -pgo=off -deps -json ./cmd/emb`
  exits 1 with `cmd/emb/main.go:5:12: pattern *.txt: stat
  <dir>/cmd/emb/gone.txt: no such file or directory`;
- `good/...` holds two packages, and the overlay names `good/ghost/x.go`,
  absent with its directory: `./good/...` exits 1 with `pattern ./good/...:
  stat <dir>/good/ghost/x.go: no such file or directory`.

Both patterns matched packages. At `983a22e`, `NoMatch`'s wildcard clause,
which needs only `pattern ` and `no such file or directory` anywhere in
stderr, opened the probe, the probe counted the failed load, and `Collect`
reported `target matches no package: ./cmd/emb`, and the same for
`./good/...`, alone and beside `./cmd/ok`; beside `./empty/...` both
patterns were named. D53 records the same clause misfiring on an embed
under DepMag's own overlay, closed there by changing that overlay; this
instance is the user's overlay, applied as given (D31).

**Repaired in `704e630aea81fadd91517fff74642d82d850e62e`**, by D51's
repair: the embed's line follows a position, and the wildcard form is the
`lstat` of cmd/go's walk root, not a `stat` of a file, so neither load
establishes a pattern matching nothing. Each is now reported as the Go
command gave it, with the analysis root written `.`, and beside
`./empty/...` that pattern alone was named at `704e630`
(`TestAPatternFailingUnderAnOverlayIsNotAZeroMatch`, failing on a copy of
`983a22e`). From `d651ffa62a2b0171b0a95c4498da82b755650793`, under the
owner's rule recorded under D62, the overlay's failure follows that line,
once, with the analysis root still written `.`. Through `Collect` under `exclude` only. No path rendering was
changed. The entry stays under *Open* for the reason given for D51.

### D64 — Three source comments put `--all-paths`' list beside the shortest path, where the screen replaces it

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`6796392` (`6796392d41b45469fdc2ec04e17038e80cd85586`), which corrected the
three comments. No test pins it, as the text below says. What that text says
of staying under *Open* describes the entry before this move.

Filed on the owner's direction of 2026-11-06 (relayed) as one defect in
source documentation, grouping three comments. No analysis and no emitted
result is shown wrong by it. No run reproduces it, contrary to this file's
preamble, since the comments compute nothing. The evidence is the source and
the authority below, read at `cd5180078164e9e8c1763117fb818bab292ba8e3` by
the session filing this.

What the flag does. On the screen each owner's list of every path takes the
place of its shortest-path block, and the list includes the shortest path.
§6.4: "On the screen, with the flag, each owner lists every path, each in the
form above, one after another, where without the flag it shows its one
shortest" (`spec/depmag_spec.md:1999–2000`). §8.4 says each owner's
`shortest_path` is "one of the owner's `paths`" (`spec/depmag_spec.md:2668`).
The renderer swaps the heading and the list
(`internal/report/who.go:77–79` (`if opt.AllPaths {`) at
`cd5180078164e9e8c1763117fb818bab292ba8e3`). The document keeps
`shortest_path` beside `paths`
(`internal/report/document.go:292–293` (`ShortestPath`) at
`cd5180078164e9e8c1763117fb818bab292ba8e3`).

The three comments, at that commit:

- `cmd/depmag/main.go:92–93` at `cd5180078164e9e8c1763117fb818bab292ba8e3`,
  "--all-paths every path per owner beside the shortest one". It names no
  format. It is true of the document and misleading for the screen.
- `cmd/depmag/main.go:219–220` at `cd5180078164e9e8c1763117fb818bab292ba8e3`,
  "--all-paths lists every path per owner beside its shortest one, on the
  screen and in the document".
- `internal/report/allpaths.go:17–18` at
  `cd5180078164e9e8c1763117fb818bab292ba8e3`, "every path per owner, beside
  its shortest one, on the screen and in the document".

The second and third claim that layout for the screen explicitly, where it
does not hold. In the same file as the third, `WhoWith`'s comment states the
screen correctly, "which lists every path where Who's shows the shortest
one" (`internal/report/allpaths.go:25–26` at
`cd5180078164e9e8c1763117fb818bab292ba8e3`).

What is accurate. The behaviour is §6.4's. `expectedScreen` and
`TestWhoAllPathsLayoutIsTheSpecsExample` (`cmd/depmag`) pin the replacement.
The flag's help text uses §6.1's wording, "every path per owner, not only one
shortest" (`spec/depmag_spec.md:1633`), and so does the README since
`cd51800` corrected it. The help text is `cmd/depmag/main.go:112` at
`cd5180078164e9e8c1763117fb818bab292ba8e3`, "every path per owner, not only
one shortest"; the README's is `README.md:9` at
`cd5180078164e9e8c1763117fb818bab292ba8e3`, "every path per owner, not only
one shortest".

Outside the agreed completion milestone
(`docs/implementation/COMPLETION-SCOPE.md`).

**Comments corrected in `6796392d41b45469fdc2ec04e17038e80cd85586`.** The
heading and the paragraphs above state the defect as filed. That commit
changes comments only: each of the three now says, in §6.1's wording,
"every path per owner, not only one shortest", and none places the list
beside the shortest path. No code, help text or test was changed, and no
test pins the wording, since the comments compute nothing. The entry stays
under *Open*: its move to *Fixed* is deferred, to avoid moving unrelated
lines in this enforced record. The placement does not mean the comments are
still wrong. `docs/implementation/COMPLETION-SCOPE.md` was not updated by
this correction.

### D63 — The `RequiresAllOwnershipPaths` comment makes the boolean the removal condition and gives a sole owner one path

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`6796392` (`6796392d41b45469fdc2ec04e17038e80cd85586`), which corrected the
comment. No test pins it, as the text below says. What that text says of
staying under *Open* describes the entry before this move.

Filed on the owner's direction, through the brief of 2026-11-03 (relayed),
as a defect in source documentation: a comment in `internal/model` states
result semantics that the specification contradicts. No analysis and no
emitted result is shown wrong by it. No run reproduces it, contrary to this
file's preamble, and none is offered, since the comment computes nothing.
The evidence is the source and the authority below, read by the session
filing this; the whole-comment pin was added in a later repair.

The comment is on `OwnershipResult`'s boolean,
`RequiresAllOwnershipPaths` (`internal/model/model.go:751–756` at
`03f94e42999bbb5d157eaa1e7348d8156f5edb57`). After its first clause it
says that eliminating one owner's paths is then not enough, and "With
exactly one owner the single path is the whole condition"
(`internal/model/model.go:752–754` at
`03f94e42999bbb5d157eaa1e7348d8156f5edb57`), and §6.4's sole-owned shape
applies instead. The comment is unchanged at
`59e77692f4297856452dc2e51148d5fd0817e763`: `git diff --quiet` between the
two commits on `internal/` exits 0.

What the authority and the code say:

- The boolean counts owners. §8.2's comment on the field reads
  "len(Owners) >= 2" (`spec/depmag_spec.md:2460`), and the code computes it
  so,
  "out.RequiresAllOwnershipPaths = len(out.Owners) >= 2"
  (`internal/reach/who.go:230` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`). The comment's first clause,
  "more than one direct root owns the", agrees.
- It is not by itself the removal condition. §8.2: "It is not by itself the
  removal condition" (`spec/depmag_spec.md:2461`), "which also depends on
  Complete (§4.8, §6.4)" (`spec/depmag_spec.md:2462`). The comment
  presents the boolean as the choice between the shared condition and the
  sole-owned one.
- Completeness decides the qualified condition. §6.4: "An incomplete result
  keeps its qualified condition (§4.8), however many paths its owner has"
  (`spec/depmag_spec.md:2032–2033`). With one owner and an incomplete
  result, the sole-owned shape does not apply. The renderer tests
  completeness first: "case !o.Complete:" (`internal/report/who.go:153` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) comes before "case
  o.RequiresAllOwnershipPaths:" (`internal/report/who.go:156` at
  `03f94e42999bbb5d157eaa1e7348d8156f5edb57`).
- A sole owner can have several paths. §6.4 names the case in which "it has
  exactly one owner, and that owner has more than one listed path"
  (`spec/depmag_spec.md:2020–2021`), and ADR-0008's D8 says that a sole
  owner can have several listed paths while the boolean is false. "The
  single path" assumes one.

By reading, the renderer's order of cases agrees with these points. This
entry does not test it, and it concerns the comment only.

ADR-0008 had already named this comment. Its *Implementation notes (not
owner-only)* list it as a follow-up outside that record's scope, quoting
its route claims "every owner's path is independently a route to it" and
"With exactly one owner the single path is the whole condition", with
hand-derived counterexamples in `edgeremoval` and `vendorplain`. Its
*Implementation acceptance* note records the comment as unchanged by the
implementation. Those counterexamples are ADR-0008's and are not
re-derived here.

Why this is filed while a nearby comment is only carried. Item I of
`CARRIED-FINDINGS.md`'s section on `who --all-paths` concerns
`OwnershipResult`'s "Field names are §8.2's, verbatim."
(`internal/model/model.go:715` at
`03f94e42999bbb5d157eaa1e7348d8156f5edb57`). The owner's representation
ruling, recorded in ADR-0008's *Implementation representation*, leaves
that comment incomplete about the host-type departure the ruling permits.
By the owner's direction, relayed through the same brief, it is carried as
an observation: it lacks a clarification about the accepted internal
representation. The comment filed here makes a false semantic assertion. That file's rule is
"An item is a defect only if" (`docs/implementation/CARRIED-FINDINGS.md:14`
at `03f94e42999bbb5d157eaa1e7348d8156f5edb57`) this file files it. This
entry files this comment. Nothing files item I.

**Comment corrected in `6796392d41b45469fdc2ec04e17038e80cd85586`.** The
heading and the paragraphs above state the defect as filed. That commit
changes comments only: the comment now gives the boolean as §8.2's
`len(Owners) >= 2`, counting owners and not paths, so that a sole owner can
have more than one path, and says it is not by itself the removal
condition, which also depends on `Complete`. Its route claims are removed.
No code or test was changed, and no test pins the wording, since the
comment computes nothing. The entry stays under *Open*: its move to *Fixed*
is deferred, to avoid moving unrelated lines in this enforced record. The
placement does not mean the comment is still wrong.
`docs/implementation/COMPLETION-SCOPE.md` classifies it "Unfinished, outside
this milestone". That record was not updated by this correction.

### D51 — An import missing from std is reported as a target matching no package

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`704e630` (`704e630aea81fadd91517fff74642d82d850e62e`), an ancestor of `main`
at `4dc0844`. The tests that pin it are named below. What the text below says
of acceptance and of staying under *Open* describes the entry before this
move.

By reading, not measured here; measured by the code review of `f7e112f`,
with binaries built from `d18ff23` and from `f7e112f`: with
`cmd/app/main.go` importing `"nosuchstd/pkg"`, `depmag surface ./cmd/app`
prints `target matches no package: ./cmd/app`, where the Go command says
`package nosuchstd/pkg is not in std`. `(*gotool.Error).NoMatch` classes any
failure whose message contains `"is not in std"` as the target matching
nothing (`internal/gotool/gotool.go`), and that message names an import, not
the target. Older than the candidate that fixed D31.

**Repaired in `704e630aea81fadd91517fff74642d82d850e62e`, on
`candidate/d51-d62-minimal-fix-20261108`, 2026-11-08; not accepted on
`main` by this record.** The paragraph above states the defect as filed.
Three coupled sites made it, read at `983a22e`: the probe put a pattern
among those matching nothing because its own load failed, the probe
returned nothing when every pattern was put there, and the caller then
named every pattern. `NoMatch` still decides only whether each pattern is
loaded on its own. A pattern is now named only when its own load lists no
record or fails in a form that concerns that pattern
(`PatternUnmatched`, `internal/gotool/gotool.go:202`), and
`package nosuchstd/pkg is not in std` is such a form only at the start of a
line naming the probed pattern. Measured with the Go command alone, on
go1.26.3, go1.26.8 and go1.27.1, offline: the pattern `nosuchstd/pkg`
prints `package nosuchstd/pkg is not in std (<GOROOT>/src/nosuchstd/pkg)`;
an import of it prints the same text after the importing file's position,
and, from a test file, after `go: can't load test package: `. Removing the
needle from `NoMatch` would not have repaired this: beside a pattern that
loads, a genuine `nosuchstd/pkg` would then never be probed, and would be
reported as the Go command's failure, not named.

`./app` importing `nosuchstd/pkg` is now reported as the Go command gave
it, alone, beside `./cmd/m` in either order, and as the file argument
`./app/main.go`, under `exclude`, `include` and `only`
(`TestAnImportMissingFromStdIsTheTargetsFailure`), and through `surface`,
`impact` and `who`, text and `--json`, under `exclude`
(`TestAFailedLoadIsNotReportedAsAPatternMatchingNothing`): exit 2, nothing
on standard output, `depmag: go list -pgo=off -deps -json ./app:
app/main.go:4:2: package nosuchstd/pkg is not in std (…)`, and no note about
falling back to the repository. Both tests fail on a copy of `983a22e`
with `target matches no package: ./app`. The Go command's GOROOT in that
line is rendered as every diagnostic already renders it (`~` under the home
directory, otherwise whole); this repair changes no rendering. The entry
stays under *Open*, as D63 and D64 do, to avoid moving lines in this
enforced record; the placement does not mean the defect is still present.

### D18 — `impact` gives no `who` redirect for a reachable module that is not external

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`a86708d` (`a86708d97522c4bacd081d3e4ce1c043cc742ccf`), accepted at
`1b743d3`. The tests that pin it are named below. What the text below says of
staying under *Open* describes the entry before this move.

This heading, like the last sentence of the paragraph beginning "With §6.4
applied", is pre-fix wording, not current behaviour; *Filed, not fixed*
below gives the history.

§6.3 promises a redirect for every reachable module that is not a direct
root: *"`impact` accepts direct roots only. For a reachable module that is not
a direct root:"*, followed by a `Use: depmag who …` block
(`spec/depmag_spec.md:1807–1814`). The rule does not restrict the module's
class.

With §6.4 applied, that redirect resolves rather than dead-ends, and this is
the entry's ground. §6.4 says rules 1 and 2 "match a reachable subject of any
class", and that for such a subject `who` "answers it and exits 0"
(`spec/depmag_spec.md:1836–1839`). A redirect to a command that refused the
subject would be worth little; before the fix, a redirect to one that
answers it was an answer `impact` withheld.

At `dd684ce`, `impact`'s refusal, `notADirectRoot`
(`internal/report/impact.go:385–468` at `dd684ce`), redirected to `who` only
when the subject was in the reported external modules or packages (`reachableMod` and `reachablePkg`, `:392–399`
at `dd684ce`, built from `AnalysedExternalModules` and
`AnalysedExternalPackages`). Any other subject reached the branch `default`
(`:442–467` at `dd684ce`). Its message (`is not a direct root of`, `:448–456`
at `dd684ce`) said the subject "is not among the external packages or modules
that target reaches" and offered no command. A reachable first-party or
`local` module was such a subject.

**Measured** with a binary built from `a3ef2d5`, in
`internal/collect/testdata/localdownstream/app`:

```text
$ depmag impact ./cmd/app example.com/ld/tools
depmag: example.com/ld/tools is not a direct root of ./cmd/app.
It is not among the external packages or modules that target reaches, and
`impact` accepts direct roots only.
…
The collection does carry a module example.com/ld/tools, classified `local`.
exit 2

$ depmag impact ./cmd/app example.com/ld/app
depmag: example.com/ld/app is not a direct root of ./cmd/app.
…
The collection does carry a module example.com/ld/app, classified `first-party`.
exit 2

$ depmag impact ./cmd/app corp.example/e
depmag: corp.example/e is reachable but is not a direct root for ./cmd/app.
…
Use:
  depmag who --goos=darwin --goarch=arm64 --cgo=1 --tests=exclude --module ./cmd/app corp.example/e
exit 2
```

The first two are reachable modules that are not direct roots, and neither
got §6.3's redirect. The third, an external module, did.

Two further instances, measured the same way, each exiting 2 with no `Use:`
block: `impact ./cmd/app example.com/lb/tools` in `localboundary/app` (the
`local` module, "classified `local`"), and `impact ./app/cmd/app
example.com/cl/sibling` in `classified` (a module asserted first-party,
"classified `first-party`"). `who` resolves both as reachable: `who --module
./app/cmd/app example.com/cl/sibling` exits 0 with "Yes,
example.com/cl/sibling is reachable from ./app/cmd/app".

A standard-library package is out of scope: §6.3 promises the redirect "for a
reachable module that is not a direct root", and a standard-library package
belongs to no module.

At `dd684ce`, no test demonstrated the defect.
`TestImpactDoesNotCallALocalOrFirstPartySubjectUnreachable`
(`internal/report/commands_test.go:299–327` at `dd684ce`) ran this branch for
`example.com/lb/tools`, `example.com/lb/app` and `example.com/lb/app/cmd/app`
and checked what the message said it established, not whether it redirected.

**Origin.** The third-party limit is older than the message. At `ac0a593`
(2026-09-09), which built the CLI, `notADirectRoot` built its reachable packages
from the attribution's owned and ownerless packages, which are external, and
redirected for a module or a package among them (`reachablePkg`,
`internal/report/impact.go:303–311` at `ac0a593`). `git log -S` dates the
current message to `28b14e5` (2026-09-09), whose commit message records the
limit as a choice: "It is not widened: Reachable(T, G) is not stored on
collect.Result, so asserting reachability would be an analysis-side change
(§8.3), and that was left alone." `who` was not built then; it shipped at
`c6c04ff` (2026-09-11), refusing non-external subjects, and O4's reversal at
`8d5506a` (2026-09-16) did not revisit this branch.

That reason no longer held, and the fix looked message-side. Since `c6c04ff`,
`reach.Who` resolves a subject against reachability over every class
(`reach.Who`'s `reachableFrom(in.Seeds, in.Edges, nil)`,
`internal/reach/who.go:142` at `c6c04ff`), and since `65aa057` (2026-09-11)
`impact` asks it: `whoHint` calls `r.Who(subject, "")`
(`internal/report/impact.go:477` at `dd684ce`). Measured at `a3ef2d5`,
`who` resolves every subject above as reachable. The default branch could ask
`r.Who` whether a non-external module is reachable before it falls back. The
comment at `impact.go:380–384` at `dd684ce` (`an analysis-side widening`)
gave the analysis-side reason and was out of date with it. Until
`a86708d97522c4bacd081d3e4ce1c043cc742ccf` no fix had been built, so
"message-side" was then an inference from those two facts, not a measurement.

**Filed, not fixed (until `a86708d`).** As filed: found on review of
`d6dd741`; it does not block D6, O4 or §13.1 steps 15–17; a test that fails
on it and the fix were left to a separate change. That change was
implemented at `a86708d97522c4bacd081d3e4ce1c043cc742ccf` and accepted at
`1b743d383ff428942a68ee02d776feb3dd4d5fbe`. The heading, and the last
sentence of the paragraph beginning "With §6.4 applied", are pre-fix wording
and were unchanged by both; a later records task added the note saying so,
and put that sentence in the past tense.

**Implemented, in `a86708d97522c4bacd081d3e4ce1c043cc742ccf`.** In `a86708d`,
the branch `default` of `notADirectRoot` first asks `notExternalModule`
(`internal/report/impact.go`), which calls `r.Who` with the module kind.
When the module reading is reachable and not external, `impact` exits 2
naming the module's class and suggests `who` with the context flags,
`--module`, the target as typed and the subject. The branch follows the
external-package one, so a package reading of the same path is not external,
and under §6.4's rule 3 a bare `who` names both readings when both match and
their classes differ (`spec/depmag_spec.md:1867–1870`). `--module` answers the
module question `impact` was asked. The external branches, a direct
root, an unreachable module and a reachable package that is not a module path
keep their behaviour, and the final branch's "Checked" sentence now names the
module check. `TestImpactRedirectsAReachableNonExternalModule` and
`TestImpactRedirectKeepsItsOtherBranches` (`cmd/depmag`) pin it through
`run()` on `byteorder`, `edgeremoval` and `localboundary/app`, running the
recorded command; `TestImpactDoesNotCallALocalOrFirstPartySubjectUnreachable`
(`internal/report`) now expects the redirect for `example.com/lb/tools` and
`example.com/lb/app`. Measured with `go test -count=1 ./cmd/depmag -run
'TestImpactRedirectsAReachableNonExternalModule|TestImpactRedirectKeepsItsOtherBranches'`
on a `git archive` of `dd684ce` with only that test file added: the first
test's three cases fail with no command recorded, and the second's four
cases pass.

Owner dispositions on review of `ceff800`. A subject that is both an external
package and a `local` module keeps the external-package redirect alone and no
suggestion for the module reading. By the owner's compatibility decision
for D18, D18 preserves `impact`'s existing external-package precedence
when the same subject also names a `local` or first-party module, and
introduces no second suggestion for the non-external module reading.
That decision, not §6.4, governs `impact`. §6.4's rule is a rule of
`who`: "When exactly one reading is `external`, the ambiguity is reported
and only that reading's `--package` or `--module` form is offered"
(`spec/depmag_spec.md:1871–1872`).
The two commands are consistent, for independent reasons: `who` offers only
the external reading's form under §6.4, and `impact` keeps the
external-package precedence by the owner's decision. The measurement is of
the `local` case only. Measured with a binary built from
`ceff800`, from `mixedexternal`'s root: `impact ./app/... corp.example/e/tools`
exits 2 suggesting only `impact … ./app/... corp.example/e`, and `who ./app/...
corp.example/e/tools` names the package reading `external` and the module
reading `local`. A reachable first-party or `local` package whose path is
not a module path gets no redirect. §6.3's promise is "For a reachable
module that is not a direct root" (`spec/depmag_spec.md:1807`). Redirects
for external packages already exist; §6.3 does not require one for a
reachable non-external package whose path is not a module path, and
extending that normative promise to such packages would require amending
§6.3. The final branch's "Checked" sentence is reworded because the module
check made the old one inaccurate.

When this paragraph was written owner acceptance was pending; a later
records task corrected that statement. The implementation was accepted at
`1b743d383ff428942a68ee02d776feb3dd4d5fbe`. The entry stays under *Open*
by the owner's brief for that records task, which deferred its move to
*Fixed* to a later records task, to avoid the line movement that relocating
an entry within this enforced record causes. The placement is deliberate
and does not mean the defect as filed is unresolved. The findings carried
in `CARRIED-FINDINGS.md` under *D18's implementation,
carried on 2026-11-05* are separate items, not open parts of this entry.

### D17 — The CLI accepts one target pattern; §2.1, §4.3.1 and ADR-0003 define multi-pattern targets

*Moved here from *Open* on the owner's decision of 2026-12-24.* Fixed by
`0d7d724` (`0d7d72479773b1e90996e6471ec51172f49ea8c7`), which repaired
`surface`, and `289c7ff` (`289c7ffb33929fc9be700bec47f5e1ce9f4fcbbb`), which
implemented `impact` and `who`; accepted at `dd684ce`. The tests that pin it
are named below. What the text below says of staying under *Open* describes
the entry before this move.

This heading states the defect as filed. `0d7d724` repaired the `surface`
half and `289c7ff` implements the `impact` and `who` half (both below); the
entry stays under *Open*.

**As filed, at `1db7225`.** The command table fixed each command's
positional arguments (`commands`, `cmd/depmag/main.go:43–49` at `1db7225`).
`surface` took `TARGET`; `impact` and `who` took `TARGET` and one subject.
The entry then read: "The arity check refuses any other count
(`fs.NArg() != len(spec.args)`, `:125–130`). A target made of more than one
pattern therefore cannot be given to any command."

The specification and an Accepted ADR define such targets:

- §2.1 applies the reserved-name rejection *"to a rejected spelling in any
  `TARGET` pattern position, not only as the sole pattern"*
  (`spec/depmag_spec.md:115–117`);
- §4.3.1 spells the whole-workspace case from a member directory as
  `./... ../sibling/...` (`:873–874`), and states a per-pattern rule for
  *"a multi-pattern target"* (`:879–881`);
- ADR-0003 (Accepted) requires a multi-pattern fixture: *"two patterns into
  different modules; union, deduplicated, ordered"*
  (`docs/decisions/ADR-0003-matched-packages.md:#`).

The collection layer accepts several patterns. `collect.Options.Patterns` is a
slice, and tests pass `./...` with `../sib/...`:
`TestFirstPartyClosureSeedsFromBothMatchedModules`
(`internal/collect/firstparty_test.go:432–434`) and
`TestExplicitMemberPatternsExcludeTheOutsideMember`
(`workoutside_test.go:27–29`). Only the CLI refused; `0d7d724` lifted the
refusal for `surface`, and `289c7ff` for `impact` and `who`.

The comment at `main.go:138–140` (`One TARGET pattern, not one package`) at
`1db7225` read §6.1's grammar, `depmag surface TARGET`, as a single pattern.
That reading is what this entry disputes. `0d7d724` replaced the comment; its
successor (`cmd/depmag/main.go:149–152` at `41cd73a`, "A TARGET is one or
more patterns") passed every argument of `surface` as a pattern and the first
argument of `impact` and `who`.

**Measured.** Run from the prometheus clone at the pilot's pinned commit,
under the pilot's registered context, with the binary built from `d57c2bb`:

```text
$ depmag surface --goos=linux --goarch=amd64 --cgo=0 --tests=exclude \
    ./cmd/prometheus ./cmd/promtool \
    ./documentation/examples/custom-sd/adapter-usage \
    ./promql/promqltest/cmd/migrate
depmag: surface takes exactly 1 argument(s), TARGET; got 4
exit 2
```

The run is recorded in `PILOT-OBSERVATIONS.md`, under §14.5. The author of
that record ran it. Two reviewers of the record report reproducing it, and
their runs are not in the repository.

**Consequence, as filed.** No multi-pattern target could be analysed. That
covered the whole-workspace spelling §4.3.1 gives, and the
repository-aggregate surface that §14.5's `aggregate / target` needs for a
multi-target repository. The pilot could not compute §14.5 for its rows 1
and 3. Since `0d7d724`, `surface` accepts a multi-pattern target. The pilot's
invocation above was not re-run against that commit, and nothing in this
entry measures a §14.5 value. Until `289c7ff`, `impact` and `who` could not
be given one.

**What the rest of the fix has to decide.** For `impact` and `who` the last
positional argument is a subject, not a pattern. Accepting several patterns
therefore means deciding how the patterns and the subject are told apart.
That is a §6.1 grammar decision, and it is not decided here. One reading is
available: the last argument is the subject, and every argument before it is
a pattern. Choosing that reading or requiring a separator is the owner's open
choice, and it is not a blocker.

**The grammar, decided by the owner.** The previous paragraph states the
position before the owner's ruling. The owner selected the reading it
describes, and §6.1 now states it: "For `impact` and `who`, at least two
positional arguments are required: the last is the subject and all preceding
arguments are patterns of `TARGET` (§4.3.1). These roles are assigned by
position." No separator is introduced, so the separator alternative is
closed. Subject resolution and the existing option handling are kept by the
implementation; the specification adds no rule for them.

The same change narrows §2.1. Its rejection of a reserved or unanchored
spelling read "anywhere in the argument list", which for `impact` and `who`
also contains the subject; it now reads "in any `TARGET` pattern position
… and not to the subject of `impact` or `who` (§6.1)". That is a choice
between readings, not a restatement. Under the subject-inclusive reading a
subject spelled as a reserved name would be refused, while at
`d1001bbf60b8fbf666aa894e30c7506d39c2aff0`, measured by the semantic review
of the D17 grammar assessment (relayed) on a probe main module whose path is
`tool`, with a package `tool/x` that `./cmd/app` imports,
`depmag surface tool` exits 2 naming a reserved name and
`depmag who ./cmd/app tool` exits 0, answering about the module `tool`. The
narrowing keeps that valid-subject behaviour and retires the
subject-inclusive reading. §11's row "every rejected spelling in mixed
position" is aligned to the same `TARGET` pattern positions, its first cell
unchanged, and `docs/decisions/ADR-0003-matched-packages.md` carries an
appended annotation for its two "argument list" passages, which are kept as
written. The §2.1 quotations in this entry, in D40 and in
`MATRIX-READINGS.md` are updated to the new wording. A forgotten subject that
leaves a final argument which is itself a valid subject is answered as that
subject; the grammar does not infer intent.

**Not implemented, at the adoption commit `41cd73a`.** The parser still
enforced the exact arity (`case !spec.many && fs.NArg() != len(spec.args)`,
`cmd/depmag/main.go:136` at `d1001bb`), so `impact` and `who` still refused
several patterns. The parser change, its usage and help text, the tests that
pinned the old arity (including `TestImpactAndWhoKeepTheirExactArity`, to be
reversed) and §11's
suggested-command assertion for the "`go.work` workspace, target spanning
two modules" row were pending. The same row's byte-order assertion is the
follow-up carried in `CARRIED-FINDINGS.md` (*Coverage follow-ups outside the
D52 ledger*), not this entry's own scope, and was pending as well.

**Implemented, in `289c7ffb33929fc9be700bec47f5e1ce9f4fcbbb`.** In `289c7ff`,
`impact` and `who` refuse fewer than two positional arguments before collecting,
pass every argument but the last to `Collect` as a pattern, and take the
last as the subject (`cmd/depmag/main.go`); `fs.Parse` and the refusal of a
positional beginning with `-` are unchanged. Through `run()`,
`TestImpactAndWhoTakeAtLeastTwoArguments` replaces
`TestImpactAndWhoKeepTheirExactArity`, and
`TestImpactAndWhoTakeAMultiPatternTarget`,
`TestImpactAndWhoKeepTheirOptionHandling`,
`TestImpactAndWhoRefuseARejectedSpellingInATargetPosition` and
`TestAReservedSpellingIsAnsweredAsTheSubject` (`cmd/depmag`) pin it. The
row's suggested-command assertion is
`TestImpactSuggestsTheTypedMultiPatternTarget` (`cmd/depmag`), registered
against the row with its reading, and its byte-order assertion is
`TestTargetSortsInByteOrderNotPathOrder` (`internal/collect`). Two further
behaviours in `289c7ff` come from the owner's implementation brief, not
from §6.1: a subject diagnostic notes a subject spelled as a filesystem
path (`TestASubjectSpelledAsAPathIsNamedAsTheSubject`), and impact's
redirect names the whole target. When this paragraph was written the change
had not been through the acceptance gate; a later records task corrected
that statement. The change was accepted at
`dd684ce234c210ed68eee69b1d2cee68fc31cc1b`. The entry stays under *Open*
by the owner's brief for that records task, which deferred its move to
*Fixed* to a later records task, to avoid the line movement that relocating
an entry within this enforced record causes. The placement is deliberate
and does not mean the defect as filed is unresolved. A finding carried in
`CARRIED-FINDINGS.md`, such as *D17 leading dash
diagnostic*, is a separate item, not an open part of this entry.

**The tests that held the single-pattern reading, at `1db7225`.**
*"surface with two targets fails"* (`cmd/depmag/main_test.go:42` at
`1db7225`) expected exit 2 for `surface ./cmd/alpha ./cmd/beta`. It pinned
this defect, and `0d7d724` reverses that expectation, on this entry's record.
The comment at `:266–267`, *"§6.1's grammar gives `who` a single TARGET"*,
states the same reading for `who`. The case `wrong arity` (`:215`) refuses
`who ./cmd/app`, which any grammar refuses, and also expects the message to
contain *"takes exactly 2 argument"*, which is `who`'s exact arity under the
single-pattern grammar: the table gave `who` two arguments
(`MODULE_OR_PACKAGE`, `main.go:49` at `1db7225`) and the arity check refused
any other count (`fs.NArg() != len(spec.args)`, `:125–127`). A multi-pattern
grammar for `who` makes that wording false, so the `who` half of the fix
changes that case too. Both held for `who` until `289c7ff`, which replaces
the comment and the case's expected wording.

**Partly fixed: the `surface` half, in `0d7d724`.** As filed, this entry
closed: "**Filed, not fixed.** A product defect, found by the pilot. The
grammar decision, a regression test that fails on it, and the fix belong to
a separate change." From `0d7d724` until `289c7ff` that held for `impact`
and `who` only. `surface` took one or more patterns, `impact` and `who` kept
their exact arity (`commands`, `cmd/depmag/main.go:45–55` at `41cd73a`), and
the arity check read the table (`case !spec.many && fs.NArg() !=
len(spec.args)`, `:136` at `41cd73a`). That half was pinned through `run()`
by:

- `TestSurfaceTakesAMultiPatternTarget`
  (`cmd/depmag/multipattern_test.go:30` at `41cd73a`): ADR-0003's fixtures 2 and 3 on
  `workoutside/app`, two patterns into different modules and three
  overlapping ones, asserting `target`, `matched_packages` and
  `first_party_modules` including their order. At `0d7d724` it pinned
  `target` in typed order; since the owner's ruling of 2026-10-15
  (`PENDING-DECISIONS.md`, O13) it pins `target` sorted in byte order with
  repeats removed, and a reversed and a repeated spelling writing the same
  document;
- `TestARejectedSpellingAnywhereInTheTargetIsRefused` (`:127` at
  `41cd73a`): §2.1's rejection of a reserved or unanchored spelling beside a
  resolving pattern, last, first or between two, which no command-line run
  could reach before;
- `TestImpactAndWhoKeepTheirExactArity` (`:99` at `41cd73a`): two patterns
  and a subject were still refused, on the arity (replaced in `289c7ff`);
- `TestExitCodes`, whose case *"surface with two target patterns completes"*
  (`main_test.go:42`) replaces the one above.

Measured with `go test -count=1 ./cmd/depmag -run
'TestSurfaceTakesAMultiPatternTarget|TestARejectedSpellingAnywhereInTheTargetIsRefused|TestImpactAndWhoKeepTheirExactArity|TestExitCodes'`
on a `git archive` of `0d7d724`, with `cmd/depmag/main.go` taken from
`1db7225`: both fixture subtests, all four rejection subtests and the
reversed `TestExitCodes` case fail, and `TestImpactAndWhoKeepTheirExactArity`
passes; with `0d7d724`'s own `main.go` all pass. The arity test passed on
both: it guarded the half then left open and pinned no change.

### D73 — A screen or a warning that cannot be written is lost, and the run exits 0

Filed on the owner's brief of 2026-12-22. Measured at
`4474b0e` on go1.27.1, darwin/arm64, in
`internal/collect/testdata/testmodes`, with `GOENV=off` and `GOWORK=off`. A
descriptor opened for reading only refuses every write:

| Command, with `./app` as the target | Exit | What is lost |
|---|---|---|
| `surface`, `impact` or `who --module` of `corp.example/aaa`, with `1</dev/null` | 0 | the whole screen; standard error is empty |
| the same three with `--json` and `1</dev/null` | 2 | the document, and `depmag: write /dev/stdout: bad file descriptor` says so |
| the same three, as text and with `--json`, under `GOFLAGS=-test`, with `2</dev/null` | 0 | the warning about `-test`; standard output is that of an empty `GOFLAGS` |

- **The screen.** ADR-0014 recorded the first row's exit at `730d938`: "a text screen
  whose standard output refuses the write exits 0"
  (`docs/decisions/ADR-0014-unapplied-goflags-warning.md:#`). The screens are
  written with `fmt.Fprintf` and its relatives, whose errors
  `internal/report` does not read, so `cmd/depmag` is told of no failure. A
  binary built from the tag `v0.1.0` gives the first two rows' exits.
- **The warning.** `cmd/depmag/main.go` writes §2.2.1's warning with
  `fmt.Fprintln` and does not read its error. `v0.1.0` has no such warning.

Two nearby cases, measured on `surface`. A standard output that is closed when
the run starts (`>&-`) is not this defect, because no write fails. On Unix the
Go runtime opens `/dev/null` in place of a closed standard descriptor before
the program runs (`checkfds`, lines 25 to 43 of `runtime/fds_unix.go`, read in
go1.27.1), so what DepMag writes is accepted and discarded, as with
`>/dev/null`, and the run exits 0, as text and with `--json`. A
pipe whose reader has gone is not this defect: the run was ended by SIGPIPE,
as text and with `--json`. A write that fails part way, as on a full disk,
was not measured.

**Severity:** a script that reads only the exit status takes a lost screen for
a completed one. A lost warning is the only sign §2.2.1 gives that an entry
was not applied, and nothing reports its loss: "a run that exits 0 writes one
warning to standard error" does not hold of such a run. What a run should do
when it cannot write its warning was not decided when this was filed.

**Decided by ADR-0015,** accepted at `4fcccd8`: a result that standard output
does not take in full exits 2, as text and with `--json`, and a warning that
standard error does not take changes no exit code (§6.1, §2.2.1).

**Fixed by `648974e`** (`648974e6d0f3f8a3a7b7978aed28e442dea74782`), and moved here from *Open* on the
owner's decision of 2026-12-24:

- **the screen:** each screen is built in memory and written once, as a
  document is, and the error of that write reaches `cmd/depmag`
  (`writeResult`, `internal/report/report.go`). The functions that write a
  screen take a `*bytes.Buffer`, whose writes cannot fail;
- **a stream with no reader:** SIGPIPE is ignored from the first write to
  standard error (`errorStream`, `cmd/depmag/main.go`), so a warning or an
  error message with no reader no longer ends the run. A result with no
  reader still ends it by SIGPIPE.

**What stays, by design:** a warning that standard error does not take, whole
or in part, is lost, and the run exits 0 and reports the loss nowhere. It is a
limitation and not a defect, and `docs/USER-MANUAL.md` states it.

Pinned by ADR-0015's R1 to R6 (`cmd/depmag/unwritten_test.go`), R7 on the
built program (`cmd/depmag/unwritten_unix_test.go`) and the write arm of
`TestARunThatExits2GetsNoWarning` (`cmd/depmag/goflagswarning_test.go`).
`TestNoGoCommandInheritsAnIgnoredSIGPIPE` holds that every Go command starts
before SIGPIPE is ignored. Measured on go1.27.1, darwin/arm64: at `4fcccd8`
the text runs of R1, R2, R4, R6 and R7(a) and (f) fail, and R7(c) and (e) in
both formats. Not measured: Linux, and a disk that is really full.

### D72 — With `-changed` in `GOFLAGS`, DepMag says it is not inside a Go module

Filed on the owner's brief of 2026-12-22. Measured at
`4474b0e` on go1.27.1, darwin/arm64, in
`internal/collect/testdata/twotargets`, with `GOENV=off` and `GOWORK=off`:

| `GOFLAGS` | `depmag surface ./cmd/alpha` |
|---|---|
| empty | exit 0, the screen |
| `-changed`, `--changed` or `-changed=true` | exit 2, nothing on standard output, and `depmag: not inside a Go module or workspace` |
| `-changed=false` | exit 0, the same screen, and §2.2.1's warning naming `-changed` |

Under `-changed`, `surface --json`, `impact` and `who` end the same way, and
so does `surface` with the entry in a `GOENV` file, and in the workspace of
`internal/collect/testdata/workspace`.
`surface` does on go1.26.3 and go1.26.8 too, and so does a binary built from
the tag `v0.1.0`.

The message is false: the run is inside a module. DepMag's first Go command is
`go env -json`, which inherits `GOFLAGS` (`Env`, `internal/gotool/gotool.go`).
`-changed` is a flag of `go env`: by `go help env` it "prints only those
settings whose effective value differs from the default value". Measured there
under `GOFLAGS=-changed`, `go env -json` exits 0 and its object holds neither
`GOMOD` nor `GOWORK`. DepMag reads the missing `GOMOD` as no module
(`analysisRoot`, `internal/collect/collect.go`). The run ends before
`GOFLAGS` is validated and before the warning could be written, so nothing
names the entry. `-changed -race` and `-changed notaflag` print the same false
message, in place of the diagnostic §2.2.1 requires for the second entry.

ADR-0014's *Implementation notes* record that `-C=/tmp` and `-u` make that
first command itself fail. This entry is a different case: the command
succeeds and prints too little.

**Severity:** no wrong result, since the run stops with exit 2. The user is
told the wrong cause. Removing `-changed` from `GOFLAGS` avoids it.

**Fixed by `b923606`** (`b92360676457ae2005017e463bdfac21a2359b84`), and moved
here from *Open* on the owner's decision of 2026-12-24. Where `go env -json` answers without `GOMOD`,
which a full answer always holds, DepMag asks again with `-changed=false` on
the command line, which the Go command applies after `GOFLAGS` (`envJSON`,
`internal/gotool/env.go`, called by `Env`). `-changed` is then an entry
DepMag does not know, which §2.2.1 drops and warns of, and an entry §2.2.1
refuses beside it gets its own diagnostic. The flag is not passed on every
run: a Go command that does not know it would refuse it, and §9 establishes
no minimum version of the invoked toolchain.
`TestAnInheritedChangedFlagIsDroppedAndWarnedOf` and
`TestAnInheritedChangedFlagHidesNoRefusal`
(`cmd/depmag/changedflag_test.go`) hold it. twotargets and workspace have no
direct root, so `impact` exits 2 there with an empty `GOFLAGS` too; under
`-changed` it now does so in the same bytes, and `impact` runs that exit 0
are tested on testmodes and localboundary. Built binaries, with and without
the repair, were compared on go1.26.3, go1.26.8 and go1.27.1, darwin/arm64:
`-changed=false`, `-C=/tmp`, `-u`, `-w`, `-race` and `-test` give the same
exit and the same bytes as before.

`docs/USER-MANUAL.md` no longer lists this under what does not work.
`docs/RELEASE-NOTES-v0.2.0.md` describes v0.2.0, of which it stays true.

### D71 — A sentence that ends with a target ending in "." runs the target's dots into its full stop

Filed on the owner's brief of 2026-12-22. Nine sentences of `who` and
`impact` end with the displayed target, `Result.Target`'s entries joined by
spaces, and then the sentence's full stop. Where the displayed target itself
ends in ".", as `./...` and `.` do, the two run together, and the reader
cannot tell which dots are the target's.

Measured at `35143f5`:

- `cmd/depmag/testdata/whobaseline/10.text.stdout`, target `./...`, reads
  "unreachable from ./...." and "corp.example/both is itself a direct root
  of ./....", and `11.text.stdout` the second for `corp.example/tdep`;
- with a binary built from that commit, in
  `internal/collect/testdata/partialdepfixed`, `impact . nosuch.example/z`
  prints "nosuch.example/z is not a direct root of .." and
  `who . nosuch.example/z` prints "no package or module named
  nosuch.example/z is reachable from ..".

The nine sentences, by their format strings, each at `35143f5`:

- `unreachable from %s.` (`internal/report/who.go:159` at `35143f5`), the
  shared subject's removal condition;
- `is reachable from %s.` (`internal/report/who.go:220` at `35143f5`), the
  subject-not-found error, in its three forms (package or module, package,
  module);
- `is itself a direct root of %s.` (`internal/report/who.go:389` at `35143f5`
  and `internal/report/who.go:391` at `35143f5`), the direct-root note for a
  module and for a package subject;
- `is reachable but is not a direct root for %s.`
  (`internal/report/impact.go:403` at `35143f5` and
  `internal/report/impact.go:441` at `35143f5`), for an external module and
  for a module that is not external;
- `root of %s.` (`internal/report/impact.go:421` at `35143f5` and
  `internal/report/impact.go:428` at `35143f5`), for a package whose module
  is a direct root and for one whose module is not;
- `is not a direct root of %s.` (`internal/report/impact.go:453` at
  `35143f5`), for a subject in none of the sets checked.

A search of every use of `Result.Target` in `internal/report` and
`cmd/depmag`, and of every format string there that ends a sentence with a
value, found no other. Two sentences of `who` name the target and go on after
it, with a comma (`reachable module of %s,`, `internal/report/who.go:178` at
`35143f5`) and with a colon (`is reachable from %s: %s.`,
`internal/report/who.go:283` at `35143f5`); they are not in this defect.

**Ruled, 2026-12-22.** The owner decided: in such a sentence, where the
displayed target ends in ".", the whole displayed target is written in double
quotes, as in `unreachable from "./...".` With several patterns the displayed
target is the sorted, deduplicated string as rendered, and is quoted as one.
A target not ending in "." is written as before. Suggested commands are
unchanged: they carry the typed arguments in typed order. §6.3's and §6.4's
examples, whose target is `./cmd/server`, stay true.

**Fixed by three commits,** on that decision:

- `436d836` (`436d8369fdf24fcc1ff9eca53de76fc845a6eb77`), which filed
  this entry under *Open*: `targetBeforeStop` (`internal/report/scope.go`)
  writes the target for the nine sentences and for nothing else. Three lines
  of `whobaseline/10.text.stdout` and `11.text.stdout` carry the new form,
  and that directory's README says which. Documents and exit statuses do not
  change;
- `d89fa5d` (`d89fa5d4136b9b251682721f3a1349666eb62c3f`), which changes no
  product code: it completes the test, after reviews of the first commit
  found that its multi-pattern case was not the one its comment described;
- the commit that applies this text, which appends to ADR-0007 and ADR-0008
  an exception to C6 and S12 scoped to this quoting, and to ADR-0009 and
  ADR-0010 notes naming the recorded files edited.

Pinned by `TestASentenceEndingWithTheTargetKeepsItsFullStopApart`
(`cmd/depmag/targetstop_test.go`), which runs each sentence, the
subject-not-found error in its three forms, for the targets `.`, `./...`,
`./li...` and `./lib/... ./lib/... ./cmd/app`, displayed as
`./cmd/app ./lib/...`, and for two whose displayed string does not end in
".", `./cmd/app` and `./cmd/app ./...`, displayed as `./... ./cmd/app`;
requires each suggested command to carry the typed arguments, unquoted; and
requires the sentence that goes on with a comma to write each of the six
without quotes. *Added 2026-12-22, later:* two more targets,
`./cmd/app ./lib/...`, displayed the same way, and `./... ./cmd/app`, also
displayed as typed, because a build that decided the quoting from the first
typed pattern passed the six. The measurement below is of the six. Also pinned by
`TestImpactSuggestsTheTypedMultiPatternTarget`,
`TestImpactRedirectsAReachableNonExternalModule`,
`TestImpactRedirectKeepsItsOtherBranches` and cases 10 and 11 of
`TestWhoDefaultOutputMatchesTheBaseline`. Measured on a copy of `35143f5`
with these tests and the two recorded files put in: the 44 subtests of the
first that expect quotes fail and its 28 others pass; the
second fails in its three subtests and the third in its three; the fourth
fails in `unreachable module` alone; and of the baseline's, the text runs of
cases 10 and 11 fail alone.

### D43 — A `GOFLAGS` entry that changes the graph and that §2.2 does not name is dropped without record (ten now refused; the rest still dropped)

§2.2 names four `GOFLAGS` entries as graph-affecting, `-tags`, `-mod`,
`-modfile` and `-overlay`, and §2.2.1 passes on the non-graph-affecting
ones. Others change the graph too. Measured at `d18ff23` on go1.27.1
darwin/arm64, on `internal/collect/testdata/twotargets`, comparing
`GOFLAGS=<entry> go list -deps ./cmd/alpha` with the same command without it
(62 packages):

```text
-race            exit 0, 63 packages, adds runtime/race
-cover           exit 0, 99 packages, adds bufio, bytes, encoding, ...
-compiler=gccgo  exit 0, 5 packages
-msan, -asan     exit 2, "not supported on darwin/arm64"
-linkshared      exit 1, "not supported on darwin/arm64"
-find            exit 1, "go list -deps cannot be used with -find"
```

`-e` leaves that list unchanged and changes what a failing load does: on a
scratch module whose package imports a missing one, `go list -deps ./a`
exits 1, and exits 0 with `GOFLAGS=-e`.

DepMag drops all of them. Before the fix of D31 and D32 it replaced
`GOFLAGS` wholesale; after it, `GoFlags` passes on only an allowlist of
entries measured not to change the list (`preserved`,
`internal/buildctx/buildctx.go`), because passing these on would change the
graph without recording it. So `GOFLAGS=-race depmag surface` reports the
graph without `runtime/race` and says nothing of `-race`, where the Go
command would build with it. No sentence decides this: whether such an entry
is recorded, refused under §2.2.1 like a disagreement, or dropped is the
owner's. **Deferred by the owner on 2026-10-04, not answered.** Dropping is
wrong by §2.2.1's own logic, a hidden setting making two results look
identical while describing different programs; recording one changes §2.2's
identity list, and refusing one rejects invocations that work today; both
are specification changes, and not for the candidate that fixed D31. Until
then dropping is what ships, explicitly not as the answer. Pinned as it
stands by `TestNonGraphGoflagsReachTheGoCommand` (`-race` asserted absent,
beside the preserved entries asserted present) and
`TestGoFlagsKeepsOnlyThePreservedInheritedEntries` (`-race`, `-e` and
`-ldflags`, `-work` and `-toolexec` asserted dropped, and `-x`, `-v` and
`-buildvcs` passed), which a
ruling either way changes. The second was
named `TestGoFlagsPreservesWhatDoesNotAffectTheGraph` until the owner asked
whether its name was true of its cases: it was not for `-x`, which does not
affect the graph and was then dropped all the same, below. Its next name,
`TestGoFlagsPassesOnOnlyThePreservedEntries`, was still not literally true,
since the test also expects the resolved `-mod` and `-tags` (the semantic
review of `219a913`); it names the inherited entries now.

The semantic review of `6748a36` found more, measured here on the same
fixture: `-buildmode=c-shared` and `-buildmode=plugin` add `runtime/cgo` (63
packages), and `-coverpkg=./...` and `-covermode=atomic` take the list to 99.
All four are dropped.

`-buildmode=pie` belongs here too, and `-pgo` for now. The code review of `c0e1aee`
measured `-pgo=off`, `-pgo=auto`, `-buildmode=pie` and `-buildmode=exe`
leaving the list unchanged on `twotargets`, and this entry first filed them
as changing no graph; the code review of `7faea66` measured otherwise. With
an empty `default.pgo` beside each of two main packages importing one
library that imports `strings`, `go list -deps ./...` lists 125 packages, 82 of them per-main
variants such as `example.com/p/lib [example.com/p/cmd/a]`, and 43 under
`-pgo=off` or `-pgo=<file>` (`twotargets` has no `default.pgo`). And
`-buildmode=pie` adds `runtime/cgo` under `CGO_ENABLED=1` on
freebsd/amd64 (63 packages against 62 for `./cmd/alpha`), linux/386 and
linux/riscv64 (65 against 64), and not on linux/amd64 or darwin/arm64, among the platforms measured; with cgo off, the load fails on those three
(`-buildmode=pie requires external (cgo) linking`; the code review of
`bf94e4b`). All are dropped, in this deferred class, and no test pins them
as dropped; and `-pgo` changes the
variants listed, not the package paths or the import edges among them
(measured by that review, on two modules, with the bracket suffix
removed), so once D52 merges profile variants by path it may change no
reported set; whether it then leaves this class, or is owed §9.3's
"preserved", turns on how D52 is answered. Profile variants also enter
`matched_packages`, which §8 emits at variant identity and exempts from
§10.3's merge, so a merge at the reporting boundary alone would leave
`-pgo` changing result identity (the semantic review of `720f593`). So
`-pgo`'s class is provisional on D52's answer: dropped while D52
is open, since passing `-pgo=off` would make the output vary with a setting
nothing records (the semantic review of `bf94e4b`). `-buildmode=exe` leaves
`./cmd/alpha` unchanged on linux/amd64, freebsd/amd64, linux/386,
linux/riscv64, windows/amd64 and android/arm64, at `CGO_ENABLED` 0 and 1
(measured by that review). It does change the graph on ios/amd64, so it
belongs in this deferred class too: under `CGO_ENABLED=1` the default load
lists 63 packages with `runtime/cgo` and `-buildmode=exe` 62 without it, and
under `CGO_ENABLED=0` the default load fails (`default PIE binary requires
external (cgo) linking`) where `-buildmode=exe` loads (both reviews of
`720f593`). `-buildmode=pie` also adds `runtime/cgo` on linux/arm (65 against
64) and openbsd/arm64 (63 against 62) under `CGO_ENABLED=1`, and leaves
linux/arm64, linux/ppc64le, linux/s390x, android/arm64 and windows/amd64
unchanged (the code review of `720f593`).

`-pgo` has since left this class, by D52's repair at `de93f3d`, the commit
after `a8d84c2`. That repair is an exception to §16 principle 26. The owner
ruled on the policy on 2026-10-28 (D52), and the repository adopted it at
`4c63cc0`, where the owner accepted ADR-0006 and its specification
amendment. This paragraph at `9148ad7` still said the repair was
"proposed to the owner as an exception to §16 principle 26 and not yet
accepted". That wording had become stale at the adoption at `4c63cc0`, and
this records correction replaces it. The adoption decides `-pgo` alone; the
other entries of this class remain undecided. An inherited `-pgo` is still not passed on, now on a
decision of its own and not as an undecided entry: every package load
passes `-pgo=off` on its command line, so the graph does not vary with it,
and no profile selection is recorded. An entry containing a quote is still
refused before it is dropped (D45). Pinned by
`TestEveryPackageLoadRunsWithPgoOff` (`internal/collect`) and
`TestAnInheritedPgoChangesNoDocument` (`cmd/depmag`). The rest of this
class stays open.

`-ldflags` belongs here too, found by the code review of `6748a36`, which
passed it through: `-ldflags=-linkmode=external` makes `go list -deps` add
`runtime/cgo`. Measured on the same copy of `twotargets` as D31, the
`--json` document of `surface ./cmd/alpha` under that GOFLAGS carries
`runtime/cgo` with a binary built from `6748a36` and not with one built from
`d18ff23` or from the repair, which drops `-ldflags` whatever its value.

Four entries that do not change the graph can write an absolute path to
stderr, and stderr is the diagnostic when a load fails: `-v`, `-x`, `-work`
and `-buildvcs`. Three are passed through, at every value, as §9.3's
"Non-graph-affecting `GOFLAGS` entries are preserved" requires; their paths
are D49's, the sanitizer's limit. They were dropped for a time, as below,
and that §9.3 breach is closed for them. `-work` is dropped, below. Other non-graph entries are still dropped,
for not being on the allowlist: `-debug-trace=<file>` and
`-debug-actiongraph=<file>` (and `-debug-runtime-trace=<file>`) change no
graph, and each, given a relative
file, writes it into the working directory (the second measured by the
semantic review of `7faea66`, the first and `-debug-runtime-trace` by the
semantic review of `720f593`), so passing them on would breach §9.3's
"never modifies the repository" instead (the semantic review of `c0e1aee`).
Filed here, with D48's kind of tension.

**`-work` is dropped, on the owner's ruling of 2026-10-07**, because passing
it leaves a directory in the working tree when GOTMPDIR lies inside the
repository (or, by reading `cmd/go/internal/work`, TMPDIR with GOTMPDIR
unset; the semantic review of `3d4edd7`), which §9.3's "Analysis never
modifies the repository" forbids. The project treats such a directory as
consequential: its canonical roles say "an empty directory a client or an
editor drops into a fixture tree is enough to fail `make check`"
(`ai-governance/roles/code-reviewer.md`, and the other four roles alike),
of a fixture tree rather than a user's repository; §9.3 is the ground. Measured by the semantic
review of `bf94e4b`, on a committed git copy of `twotargets` with `gtmp`
made inside it, `GOWORK=off GOTMPDIR=$PWD/gtmp GOFLAGS=-work depmag surface
./cmd/alpha` exits 0 and leaves `gtmp/go-build<N>` in the repository, where a
binary built from `d18ff23` leaves `gtmp` empty. The directory left is empty
and invisible to `git status --porcelain --untracked-files=all` (both
reviews of `720f593`); with GOTMPDIR unset it goes to `$TMPDIR` instead, by
reading. `-x`, which prints the same `WORK=` path, keeps no directory:
measured here on the same layout with a binary built from a tree equal to
`d3bcb3b` in its code, which passes both, on `./cmd/alpha` (the load
succeeds) and on `./...` with a package importing a missing one (it fails),
`GOTMPDIR` is left empty under `-x` and holds one `go-build<N>` under
`-work`; with `ceea87f`, which drops `-work`, it is empty under both (the
code review of `ceea87f`). Dropping `-work` breaches the preserved sentence for it, a breach
inherited from `main`, which replaced GOFLAGS wholesale and never passed it;
filed here. That puts `-work` with `-debug-trace` and `-debug-actiongraph`,
dropped for the same kind of write.

**`-toolexec` is dropped, on the owner's ruling of 2026-10-07**, as outside
the preservation rule of §2.2.1 and §9.3: it runs a program of the user's choosing in place
of each tool, so it is not knowably a non-graph-affecting entry. It is not
dropped for any write that program may make. Dropped from `1aaf4d1`.

`-x` and `-work` print `WORK=/…` on a failed load that gets as far as
loading packages (a package importing a missing one), not on one refused
earlier, such as a directory or module that cannot be found (the semantic
review of `ceea87f`)
(found by the code review of `6748a36`). `-v` does so only where it stamps a
main package from version control: measured, `go list -deps -json ./...` in
a git repository with no commits, where a main package loads and another
package fails, writes `# cd <abs>; git -c log.showsignature=false log -1
…` to stderr; on a failing load with no main package, or outside a git
repository, it writes no path (the code review of `76c61fe`, which found the
earlier wording unsupported for `-v`). The path is the version-control
repository's root, and `sanitize` rewrites only the directory DepMag runs in
(and `$HOME`), so the path survives wherever DepMag runs other than at the
repository's root, including at the root of a module nested in its
repository: measured by the semantic review of `219a913`, from such a
module root, `# cd <abs>/R; git -c log.showsignature=false log -1 …`, where
run at the repository's root it reads `# cd .;`. An earlier version of this
entry said "only when DepMag runs at the module root", by reading, which
understated it.
The owner ruled on 2026-10-04 that `-v` be passed through, from `cf4a03d`,
on §9.3 and on the scope "below the module root", and confirmed it on that
wording. Measured wider, as above, and narrower in when: the Go command
prints `# cd …` only when the version-control command fails
(`cmd/go/internal/vcs`), so with one commit in the repository the same run
prints no path (the semantic review of `d6599b5`). On the measured scope the
owner withdrew the ruling on 2026-10-05: `GOVERNANCE.md`'s completion
criterion, "no machine-local path or secret enters output or committed
configuration", was read as unmet while `-v` passed through, and a filed
breach of §9.3 was taken to be a state the candidate could complete in.
`-v` was dropped again in `d821057`, with `-x` and `-work`. What that clause
was for, in the `-v` case: dropping `-v` left a breach of §9.3 that `main`
already had, and an inherited breach, filed, was a state the candidate
could complete in. The owner narrowed it on 2026-10-07 to inherited against
introduced and, the same day, retired it as underspecified; nothing rests
on it. Each entry dropped now carries its own reason: `-work` writes into
the tree when GOTMPDIR (or, unset, TMPDIR) lies inside it, `-toolexec` is outside the preservation rule, and the
graph-affecting entries change the graph.

`-buildvcs` is the fourth, found by the code review of `ac18e20`, which had
passed it through. With `-buildvcs=true`, where the main package and the
working directory lie in different repositories, the Go command refuses
with both roots named. Measured with a binary built from a tree equal to
`ac18e20` in its code, in a module `m` with `cmd` a repository of its own,
run from `m/sub`: `GOFLAGS=-buildvcs=true depmag surface ../cmd/app` exits 2
with `error obtaining VCS status: main package is in repository "<abs>/m/cmd"
but current directory is in repository "<abs>/m"`; with `-buildvcs` dropped,
exit 0. It never reached `go list` before the candidate, which replaced
GOFLAGS wholesale. Dropped in `84cfa5d`, on the author's extension of the
owner's reasoning for `-v`, which the owner had not ruled on. Dropping it
also dropped `-buildvcs=false`, which runs no version-control command and so
prints no path: in a repository git refuses to read (a foreign owner,
simulated with `GIT_TEST_ASSUME_DIFFERENT_OWNER=1`), `go list` and a binary
built from `ac18e20` exit 0 under `GOFLAGS=-buildvcs=false`, and one built
from `f7e112f` exited 2 advising "Use -buildvcs=false" (the semantic review
of `f7e112f`), a regression the author introduced. And dropping
`-buildvcs=true` let DepMag analyse the nested-repository layout above,
which `go list` refuses (the code review of `f7e112f`).

**Ruled by the owner on 2026-10-07, and its grounds corrected the same
round.** `-v`, `-x` and `-buildvcs` are passed through again, `-buildvcs` at
every value (`-work` was too, until dropped on the later ruling above), and `GOVERNANCE.md`'s criterion, "no
machine-local path or secret enters output or committed configuration", is
read as excepting a filed or ruled path. The outcome rests on these, at
these strengths:
- §2.2.1, "non-graph-affecting `GOFLAGS` entries are preserved and passed
  through", with §9.3's "Non-graph-affecting `GOFLAGS` entries are
  preserved": explicit normative text, the ground for the entries passed
  through; the
  outcome falls without it. It requires the entries to reach the Go
  command, not their paths to reach the user; whether the candidate may
  complete with such a path is the criterion's reading below, and whether
  ADR-0001 allows one is O8's first question, open (both reviews of
  `7faea66`).
- The criterion's own context: its sibling criteria in `GOVERNANCE.md` are
  about the candidate's artefacts (tests pass, module files byte-identical,
  the tip reported), and it pairs "output" with "committed configuration".
- Cost: read literally, the criterion makes this candidate wait on a
  sanitizer repair that is separate work (D49), while what it holds back is
  a wrong answer, DepMag recording an overlay it did not apply. It was first
  put as an impossibility rather than a cost; both reviews of `c0e1aee` found
  that false, since D26's path (`stat <abs>/nope.go`) lies inside the
  analysis root and a sanitizer rewriting the root would meet the criterion
  there, and the owner withdrew it.
- Evidence, not proof: D26, D27 and D34 sit open while accepted candidates
  postdate them; those leaks may never have been exercised during them.

A second ground, that §9.4 already says of a `replace` target outside the
analysis root that "the path appears only in diagnostics", is withdrawn by
the owner. It assumed that sentence permits a path in a diagnostic, which
is the second question of `PENDING-DECISIONS.md` O8, open; read as a limit
it grants nothing. Even as a permission it covers one user-written path,
outside the analysis root, not the build directory, repository roots or
GOROOT the candidate that fixed D31 reaches; and DepMag's own `internal/gotool` reads §9.4 as a
limit ("§9.4 forbids a machine-local path in output"), per both reviews of
`c0e1aee`. Nothing in this ruling settles either of O8's two questions.

Reported, not resolved: ADR-0001 says "An absolute path never appears in
output, on any path, success or failure". Both reviews of `c0e1aee`
established that the candidate that fixed D31 newly makes reachable,
through `-x`, `-v` and `-buildvcs=true`, `WORK=<abs>/go-build…`,
repository roots, and `-buildvcs=true`'s `main package is in repository
"<abs>"`, none of which flags a binary built from `f7e112f` or `d18ff23`
passed to the Go command; and, through the applied overlay itself, D26's
`stat <abs>/nope.go`, which `d18ff23` never reached either. Through
`-toolexec`, a wrapper's path (`fork/exec <abs>/nowrapper`) and the GOROOT
tool path a failing wrapper that echoes its arguments prints
(`<GOROOT>/pkg/tool/…/compile -V=full`) were reachable until `-toolexec` was
dropped in `1aaf4d1` (the code review of
`bf94e4b`). All are filed (D26, D49). Repository roots are not new in kind: `main`
prints them without any GOFLAGS, as `error obtaining VCS status: multiple
VCS detected: git in "<abs>/inner", and hg in "<abs>"` (the semantic review
of `7faea66`); the route is new. If O8's first question is answered "all output", the
candidate that fixed D31 is in breach in retrospect and this ruling needs
revisiting.
`main` already breaks that reading elsewhere (D26, D27, and the multiple-VCS
message above). Measured
with a binary built from `efaf600`: on a copy of
`twotargets` in a git repository with one commit, `depmag surface --json
./...` (a copy holding D31's two extra files, so one package more than
`twotargets`'s 71) lists the same 72 packages with no `-buildvcs`, `=true`, `=false` and
`=auto`; under the foreign-owner simulation `-buildvcs=false` exits 0; and in
the nested-repository layout `-buildvcs=true` exits 2, as `go list` exits 1.

**ADR-0011, 2026-11-27.** O8 answered, 2026-11-25 and 2026-11-26
(ADR-0011). ADR-0001's rule reaches results, not error messages. The paths
this ruling passed through — `WORK=…`, repository roots, `-buildvcs=true`'s
`main package is in repository …`, and D26's `stat <abs>/nope.go` — are
permitted in an error message, so the candidate that fixed D31 is not in
breach and this ruling needs no revisiting. They are now ruled paths under
the criterion's reading above, not only filed ones, and so is the relative
path beside an outside target's label, which can spell a full path. The
reading itself is unchanged.

**Fixed narrowly, for ten entries,** on the owner's rulings of 2026-12-20,
by `686a649` (`686a649e06643738c396cc8617c1778e5e929381`), `58b17d8`
(`58b17d85716a12c6f5edd98d41d21733123ed617`) and `e4a0cc9`
(`e4a0cc9269a4decd7644140376985b848554bb70`), and by the commit that
applies this text, which states the refusal in §2.2.1,
qualifies §2.2.1's and §9.3's sentences on preserved entries, and appends
an amendment to ADR-0006. The rulings: such entries are refused, not
dropped; all ten, `-race`, `-msan`, `-asan`, `-compiler`, `-cover`,
`-coverpkg`, `-covermode`, `-buildmode`, `-ldflags` and `-linkshared`; at
any value, `-race=false` included. The exit-2 message says `GOFLAGS`,
without its source, and names each of the ten present once, with one dash
and without its value (`refuseEntries`, `internal/buildctx/buildctx.go`).
It comes after `GOFLAGS` validation (D45, D47) and the §2.2.1 conflicts,
and before the `-modfile` and `-overlay` are read, D46's guard and D44's.
In a repository with a vendor directory, vendor-mode detection runs before
`Resolve`, and its failure is reported first, by the owner's ruling; §2.2.1
states what detection reads. Full support for any of the ten after v0.1.0
would need an ADR. The README and release notes are another candidate's.
No §11 row is added: the refusals of D45, D46, D47 and D53 have none, and
§11's effective-context rows concern a flag disagreeing with `GOFLAGS` and
module mode.

Measured at `6cd25c4` on go1.27.1 darwin/arm64, on `twotargets`: each of
the ten in the process `GOFLAGS` exited 0 with a document, as did
`-coverprofile=x`, `-pgo` and `-e`.

**What stays as it was.** Only the ten change. `-tags`, `-mod`, `-modfile`
and `-overlay` keep §2.2.1's handling; the thirteen entries of `preserved`
are passed on; `-pgo` is ADR-0006's; `-work` and `-toolexec` stay dropped on
the owner's rulings of 2026-10-07; and every other entry outside the
allowlist is still dropped without record, `-e`, `-find`, `-coverprofile`
and the `-debug-*` entries among them. So the class this entry filed is not
closed: an entry not among the ten that changes the graph, or how a load
fails, is still dropped, and this fix records no entry.

**Pinned by** `TestTheTenRefusedGoflagsEntriesAreRefused` (each of the ten
with one dash and two, with and without a value),
`TestSeveralRefusedEntriesAreEachNamedOnce`,
`TestTheNearestEntriesAreNotRefused` (the thirteen, `-pgo`,
`-coverprofile=x`, `-e`, `-work`, `-toolexec` and look-alikes such as
`-racex`) and `TestTheRefusalComesAfterValidationAndConflicts`, which pins with an
actual vertical tab that a flag name holding whitespace or a non-printing
character is a validation error before the refusal, as §2.2.1 states
(`internal/buildctx`); `TestARefusedGoflagsEntryLoadsNoPackage` (from the
process and from a `GOENV` file, only `go env` runs),
`TestTheOverlayGuardsAndTheRefusalAreOrdered` and
`TestTheRefusalsOnAVendoredRepositoryFollowDetection` (`internal/collect`);
and `TestARefusedGoflagsEntryPrintsNoDocument` (`cmd/depmag`: exit 2, no
document with `--json` or on screen, from the process and from a `GOENV`
file). Each fails at `6cd25c4` except the cases the rulings leave as they
were, which pass there.

**Assertions changed, and why.** `TestNonGraphGoflagsReachTheGoCommand`
(`internal/collect`) set `-race` and asserted it absent from every
`go list`; `-race` now ends the run before any load, so the test sets `-e`,
still dropped, and asserts that absent, its assertions on the preserved
entries unchanged. `TestGoFlagsKeepsOnlyThePreservedInheritedEntries`
(`internal/buildctx`) put `-race` and `-ldflags=-linkmode=external` through
`Resolve`, which now refuses them; both leave its input, its other
assertions (`-e`, `-work` and `-toolexec` dropped; `-x`, `-v` and
`-buildvcs` passed) are unchanged, and it now also asserts that `GoFlags`,
on a context given all ten, still drops them.
`TestWellFormedGoflagsEntriesAreAdmitted` used `-race` and a bare `-ldflags`
as admitted entries and now uses a bare `-gcflags`, and
`TestGoFlagsForwardsThePreservedEntriesAsSplit` no longer carries `-race`;
their expected results are unchanged.

**Reported since 2026-12-22, and still open.** By ADR-0014 and §2.2.1's rule,
a run that exits 0 writes one warning to standard error naming each inherited
`GOFLAGS` entry DepMag dropped, or, for `-pgo`, overrode, once and without
its value; a name outside that rule's pattern is counted and not printed
(`UnappliedEntries`, `internal/buildctx/unapplied.go`; `goflagsWarning`,
`cmd/depmag/goflags.go`). So "says nothing" above no longer holds of an entry
dropped by a run that exits 0. The rest does: the entries are still dropped,
no result records them, the warning does not say which of them change the
graph, and those that change none, `-work` among them, are still not
"preserved" as §2.2.1 and §9.3 say. Pinned by
`cmd/depmag/goflagswarning_test.go`, ADR-0014's cases W1 to W8 and, since
2026-12-22, the four tests after them.

### D44 — An overlay's digest does not determine the program it describes

§2.2.1 records an `-overlay` "by identity (canonical relative path and
content digest)", and §2.2.2 makes a result with an overlay "comparable only
against another result with the identical overlay or modfile digest". The
digest is of the overlay's JSON file. It covers neither the files the overlay
names nor the directory its relative entries resolve against, so an identical
digest does not imply an identical program. Latent while the overlay was
never applied (D31); live since it is. Found by the semantic review of
`6748a36`; the measurement below is this entry's own.

Measured with a binary built from `c4a7491`, on go1.27.1 darwin/arm64, in a scratch module `example.com/m`
replacing `example.com/x` and `example.com/y` by `./x` and `./y`;
`cmd/app/main.go` imports x, `alt/main.go` imports y, and `ov.json` is
`{"Replace":{"cmd/app/main.go":"alt/main.go"}}`, named by absolute path in
`GOFLAGS`. `depmag surface --json`, reading `target`, the overlay and the
modules:

```text
from the root, ./cmd/app             ./cmd/app  ov.json 4ab25d197b3ca486  [m, y]
from cmd/app, .                      ./cmd/app  ov.json 4ab25d197b3ca486  [m, x]
from the root, alt/main.go edited
  to import x, ov.json unchanged     ./cmd/app  ov.json 4ab25d197b3ca486  [m, x]
```

The first pair differs in where the Go command stands: it resolves the
overlay's relative entry `cmd/app/main.go` against its working directory,
and from `cmd/app` the entry names no file the build reads. Resolving the
`-overlay` path itself in that directory (D26) does not touch this, since
the path here is absolute and the entries are the overlay's own. The second
pair differs in a replacement file's content alone. DepMag follows the Go
command in both, and the record cannot tell them apart.

It bore on §11's `GOFLAGS=-overlay=...` row's comparison clause until the
owner's `3a00f9a` removed that clause; the row, reworded to the overlay's
recorded identity, was registered in gap batch 7 (D36), and this entry's
point, that the digest is of the overlay file alone and not of what its
entries name, bears on that identity's "content digest" and is unchanged. A
repair would change what result identity is, which is the owner's; nothing
is proposed here.

An overlay can replace the `-modfile` itself, and the recorded digest is then
of the file on disk. Measured with a binary built from `6fa7258`, on D32's scratch module with `disk.mod` (go.mod's
`./depA`) and `repl.mod` (`./depB`) outside it, under `GOFLAGS="-modfile=<abs>
/disk.mod -overlay=<abs>/ov2.json"` where the overlay replaces `disk.mod` by
`repl.mod`: the document records `modfile` digest `4605e16af301d727`,
`disk.mod`'s, and its packages include `example.com/m/lib`, which only
`repl.mod` reaches. Same class: the record identifies a file the overlay
substituted.

**Fixed narrowly, for the `-modfile`'s replacement only; the fingerprint's
limit remains.** On the owner's rulings of 2026-12-20, by `686a649`
(`686a649e06643738c396cc8617c1778e5e929381`), `58b17d8`
(`58b17d85716a12c6f5edd98d41d21733123ed617`) and `e4a0cc9`
(`e4a0cc9269a4decd7644140376985b848554bb70`), and by the commit that
applies this text, which states the refusal in §2.2.1 and the limit in
§2.2.2. An `-overlay` under which the Go command's overlay lookup finds the
`-modfile` in effect replaced or deleted, through an entry for it or for a
directory above it, is refused with exit 2 before any package is loaded,
with DepMag's own diagnostic naming the entry as spelled and whether it
replaces or deletes the `-modfile` (`overlayReplacesModfile`,
`internal/collect/collect.go`). A deletion counts as a replacement, by the
owner's ruling; at `6cd25c4` it reached `go list`, whose `open : no such
file or directory` was reported. The guard compares the overlay's entries
with the `-modfile` as passed to the Go command, which `GoFlags` rewrites
when absolute, and mirrors `cmd/go/internal/fsys` at go1.27.1: entries and
`-modfile` made absolute against the Go command's directory and cleaned,
sorted with the separator lowest, then an exact entry, an entry below the
`-modfile`, and the entry immediately before it if that is a directory above
it, by whole elements. An exact entry replacing the file by itself is
refused, by the owner's ruling. Where that lookup leaves the original file
read, the overlay is applied: an entry below the `-modfile`, a key through a
link or in another letter case, a directory above with another entry
between the two in that order, and an exact entry whose replacement, made
absolute and cleaned, still ends in a separator (`/`), which the Go command
takes for a directory; a replacement by any other path, one naming a
directory included, is refused as a replacement. For the replacement ending
in a separator, the directive read of the `-modfile` now follows the Go
command too: at `6cd25c4` it read the replacement and exited 2 with
`go mod edit -json …: is a directory`, where `go list` reads the original.
D46's guard runs first, and where an overlay meets both, D46's diagnostic
is reported; the D43 refusal and the read of an unreadable `-modfile` or
`-overlay` come before both. In a repository with a vendor directory, a
failed vendor-mode detection is reported first, by the owner's ruling;
detection follows an exact entry for the file it reads, and reads the file
on disk for a deletion, an entry above it, and a `-modfile` replacement
ending in a separator once cleaned (`/`); any other replacement is read, so
a `go.mod` replaced by `/` with no `-modfile`, or a `-modfile` replaced by a
directory path such as `depA`, fails detection, and the guard still handles entries above it by the Go
command's lookup. A guard of DepMag's can report a problem it finds before
the Go command runs its own validation of the overlay. No §11 row is added,
for D43's reason.

**Overlays of the vendor directory**, on the owner's ruling of 2026-12-20
on the semantic review of the repaired patch, by `e4a0cc9`: an `-overlay`
with any entry at or below the analysis root's `vendor` directory is
refused with exit 2 before any package is loaded, `vendor` matched as a
whole path element after the Go command's normalization of overlay keys
(`overlayTouchesVendor`, `internal/collect/collect.go`). That review
measured an overlay replacing `vendor/modules.txt` by one marked
`## workspace`: the Go command, reading the marker through the overlay,
loaded in readonly mode, while DepMag, detecting from disk, recorded vendor
mode and a vendored graph, exit 0. The refusal covers a replaced
`vendor/modules.txt`, a deleted `vendor` and a created one, and also an
overlay of a vendored source file, which the owner accepted for simplicity;
a sibling such as `vendor-tools` is not below `vendor`. A failed detection
and the D43 refusal come first, then D46's guard, then this refusal, then
the `-modfile` guard. D46's two controls that applied an overlay of
`vendor/modules.txt` and of a file in an absent vendor directory are
refusals now, by the owner's decision. Pinned by
`TestAnOverlayAtOrBelowVendorIsRefused` and the changed controls of
`TestAnOverlayThatMovesDiscoveryIsRefused` (`internal/collect`).

On the owner's ruling of 2026-12-21 on the semantic review of `e4a0cc9`,
stated in §2.2.1 and unchanged in the code: outside workspace mode a
relative entry is made absolute against the directory the Go command runs
in, each entry is cleaned and compared with `vendor` under §2.2's analysis
root, links not resolved and letter case kept, as the Go command's overlay
lookup compares them. Measured by
the candidate on go1.27.1 with a link to a copy of the `vendored` fixture:
run from the link, a relative `vendor/modules.txt` and the absolute key
through the link are refused, and the Go command under either leaves
vendor mode; the absolute key through the real path is applied, and the Go
command keeps vendor mode; run from the real path, `VENDOR/modules.txt`
and the key through the link are applied, and the Go command keeps vendor
mode. And D46's guard comes before this refusal even where its entry
changes neither the module nor the workspace the Go command finds: an
overlay adding `vendor/go.mod` gets D46's diagnostic, pinned by the order
row "D46 before it where nothing moves", which `c550a16` adds; that commit
also corrects the test's history, two of its four first order rows having
already given their error at `6cd25c4`.

Reproduced at `6cd25c4` before the fix, on D32's scratch layout: under
`-modfile=alt/alt.mod` with an overlay replacing `alt/alt.mod` by `rep.mod`
(go.mod's `./depA`), exit 0, the document's `modfile` digest `alt.mod`'s,
and `example.com/m/lib`, which only `alt.mod` reaches, absent.

**What remains.** The fingerprint stays as it is, by the owner's ruling, and
the first two measurements above still hold: the digest is of the overlay's
JSON alone, so equal digests show only that the JSON is identical, not that
two runs used equivalent overlays, which would also need where each
relative entry pointed and what each replacement file held. §2.2.2 now says
so; that part is documented, not repaired. Measured on darwin/arm64 only.
Windows volume-relative keys are not mirrored, by reading; not measured.

**Pinned by** `TestAnOverlayReplacingOrDeletingTheModfileIsRefused` (each
spelling the Go command applies, deletions and entries above the
`-modfile`, only `go env` running), `TestAnOverlayTheModfileGuardLeavesAlone`
(the nearest overlays applied, an overlay of source files only beside
`-modfile`, and one replacing `go.mod` with no `-modfile`),
`TestTheOverlayGuardsAndTheRefusalAreOrdered`,
`TestTheRefusalsOnAVendoredRepositoryFollowDetection` and
`TestGoflagsFilesFollowTheGoCommandAcrossLinks` (`internal/collect`), and
`TestAnOverlayReplacingTheModfileEndsTheRun` (`cmd/depmag`). The refusal
cases fail at `6cd25c4` and the applied ones pass there, except the
directory replacement, which failed as above. The last `internal/collect`
test's subtest "overlay keyed on an absolute modfile" expected the
replacement applied and now expects the refusal.


### D70 — An explicit configuration inside the analysis root that DepMag cannot accept is named by its file name, not its locator

Filed as N5 in the owner's decisions of 2026-12-19. Four messages of
`explicitCandidate` named an explicit configuration by the file name typed
after `--config` wherever it was: a missing file, a stat that fails, a
directory, and a resolution that fails, each formatted from
`filepath.Base(opt.Explicit)` (`internal/ownership/config.go:215–226` at
`d08e629`). §4.6 names a configuration by locator, and an explicit
configuration's locator inside the analysis root is
`--config:<relative path>`; the file-name form is for a file outside it that
DepMag has not read or cannot read.

Measured at `d08e629`: with `--config ./nope.json`, a missing file inside
the analysis root, `TestTheCacheStopsPlaceAmongTheErrors` and
`TestAnyListedPackageOutsideItsModuleStopsEveryCommand` (`cmd/depmag`)
asserted `depmag: --config nope.json: no such file`.

**Fixed,** on the owner's decisions of 2026-12-19, by `4b864fa`
(`4b864fabe7854d941e23d6bb5e6d8cfbdb1c32bd`), `776a7bc` (`776a7bc5d8b8ab8103a6c4d2f6023e27f590998d`) and `9249d87` (`9249d87f3e4bcbe8c9903c29f30d6fdef36e2011`), and by the
commit that applies this text, which states the rule below the locator block
of §4.6 and in an amendment section at the end of ADR-0001. The rule, as of
`9249d87`: where the full path given to `--config` resolves, inside or
outside the analysis root is judged, and the file named, by where it
resolves, as `describe` does. Where it does not fully resolve, it is judged
and named by the argument as typed and cleaned; a relative argument is joined
to the directory the analysis root resolves to. That path is inside when it
lies under the analysis root as given or under the directory that root
resolves to, and is named relative to the one it lies under; a path under
both spellings is named relative to the directory the analysis root resolves
to. Under neither it is outside, whatever other spelling would reach the
analysis root, and is named by the file name typed. Outside the analysis root
the four messages are unchanged. The two `cmd/depmag` tests above now assert
`depmag: --config:nope.json: no such file`.

History, superseded by the rule above:

- `4b864fa` judged a path that does not fully resolve against the directory
  the analysis root resolves to only, so a missing file typed absolutely
  through a symlinked spelling of the root was named by its file name;
- `776a7bc`, on the owner's ruling on finding F1 of the code review of
  `4b864fa`, also judged it against the analysis root as given;
- `9249d87`, on the owner's ruling on finding N1 of the re-review of
  `776a7bc`, changed no behaviour: it stated which directory a relative
  argument is joined to and which spelling names a path under both, in the
  code's comments and in this text.

**Corrected, 2026-12-21 (records only).** Two statements above are not true
as written, and are kept. The history line for `9249d87` says it stated the
rule "in the code's comments and in this text": `9249d87` changed only
citations in this file (its message reads "DEFECTS.md: citation upkeep
only"), and this entry's text was written by `6cd25c4`. And the heading
"History, superseded by the rule above" covers current behaviour as well:
only `4b864fa`'s judgement against the directory the analysis root resolves
to alone was superseded. `776a7bc`'s judgement against the analysis root as
given as well, and `9249d87`'s statement of which directory a relative
argument is joined to and which spelling names a path under both, are part
of the rule above.

Pinned by `TestAnExplicitConfigurationThatCannotBeAcceptedIsNamedByItsLocator`
(`internal/ownership/config_test.go`): each of the four messages inside the
analysis root and outside it; a `../` path that returns into the root and one
that leaves it; a link inside the root to a directory outside it, which
resolves and keeps the file-name form; a missing file under that link, which
does not fully resolve and takes `--config:link/missing.json`; an absolute
path; the resolution failure, made deterministic by replacing the
resolution, since a dangling link fails at the stat; a missing file and a
failed resolution typed through the root as given, which take the relative
path; a missing file typed through a third spelling of the root, which takes
the file name; and, from a root given through a link elsewhere, a relative
`../` argument that lands under neither spelling, which takes the file name,
and one that lands in the directory the root resolves to, which takes the
relative path.

Measured with `d08e629`'s `config.go` under the test at `9249d87`, changed
only to make the resolution replaceable (a package variable
`evalSymlinks = filepath.EvalSymlinks`, called in place of the one
`filepath.EvalSymlinks(p)` in `explicitCandidate`): the test fails, with 11
of its 19 subtests failing on 11 assertions, every one getting the file-name
form where the relative path is wanted. They are the five table rows inside
the root (missing; missing in a directory; a directory; a `../` path that
returns; missing under the link), the absolute missing file inside, the
missing file and the failed resolution through the root as given, the
relative `../` argument that lands in the directory the root resolves to
(the second assertion of its subtest; the first, which takes the file name,
passes), the stat failure inside, and the resolution failure inside. The 8
others pass: the outside forms, the `../` path that leaves, the link to a
directory outside, and the third spelling. The two `cmd/depmag` tests fail
too.

### D23 — §7.2 does not name `AFF`, and `AFF` overlaps across roots

§7.2's rule names two columns: "Per-root `REACH` and `SHARED` sets overlap
between roots" (`spec/depmag_spec.md:2065`). The `surface` table also shows
`AFF` per root, and `AFF` sets overlap too. The legend beneath it says "do not
sum REACH or SHARED down the columns" and nothing about `AFF`, so a reader is
free to sum a column that overlaps.

**Measured** at `14097d1` with a binary built from it, in
`internal/collect/testdata/xgroup`:

```text
$ depmag surface ./...
DIRECT ROOT         REACH   LOST  SHARED   AFF  FULL
corp.example/c          3      3       0     3     2
golang.org/x/text       1      1       0     1     0
  Rows overlap across roots; do not sum REACH or SHARED down the columns.
```

`depmag impact ./... corp.example/c` and `depmag impact ./...
golang.org/x/text` both list `golang.org/x/text` with `LOST 1`, so it is
affected under both roots: the `AFF` column sums to 4 over 3 distinct
affected modules.

`FULL` is not shown to overlap. That it cannot is an inference from §3.4's
pairwise-disjoint `LOST` sets, not a measurement.

A specification gap, not an implementation defect: the screen follows §7.2
as written. Filed from §13.1 step 15, where the brief first gave §7.2 as a
ground for not splitting the `AFF`/`FULL` cells; that ground is withdrawn,
and the exclusion stands on the cells not being standalone counts
(`docs/implementation/MILESTONE-0010.md`).

**Fixed by two commits,** on the owner's decision of 2026-12-19:

- `4b864fa` (`4b864fabe7854d941e23d6bb5e6d8cfbdb1c32bd`): both overlap statements under the `surface` table
  name `AFF`: "do not sum REACH, SHARED or AFF down the columns", and on the
  split table "do not sum REACH, RETAINED or AFF down the columns" (`table`,
  `internal/report/surface.go`). `FULL` is not named. The recorded screens
  A1 and B1 of `heuristiccues` carry the new statement, and their README
  says so;
- the commit that applies this text, which states in §7.2, apart from its
  statement about summing package sets, that `AFF` counts modules and that
  one module can count toward several roots' `AFF`, and puts the new
  statement in §6.2's example.

Pinned by `TestOverlapIsStatedWhereverReachOrSharedIsShown`
(`internal/report/render_test.go`), which now compares the whole statement
on both table shapes; by `TestAFFOverlapsAcrossRoots` (same file), which
requires a `surface` screen of the fixture matrix to count one module toward
two roots' `AFF`; and by A1 and B1 of
`TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`. Measured with
`d08e629`'s `surface.go`: the first and the last fail, and
`TestAFFOverlapsAcrossRoots` passes, since it reads the sets, not the screen.

### D19 — the non-external `who` answer calls a `local` subject "not third-party code"

`who`'s answer for a reachable non-external subject heads a block "Reachable,
and not third-party code" (`internal/report/who.go:258` at `d08e629`) and states "This
subject is not third-party code, so that question is not about it" (`:265–266`).

§6.4 specifies what that answer says, and the phrase the screen prints is not
it. As applied, the answer "states that the subject is reachable, says what it
is, and says that `who` answers which third-party dependencies keep something
reachable, which is not a question about this subject"
(`spec/depmag_spec.md:1840–1842`). It places the subject outside the question,
not outside third-party code, and it is the stronger evidence here: it
specifies this very screen, where §2.3 and §4.3 specify the class.

For a first-party package or module and for a standard-library package the
screen's stronger claim holds anyway. For a `local` one it is not established:
§2.3 defines the class as
"resolves to a directory; ownership not established"
(`spec/depmag_spec.md:351`); §4.3's classification table gives the basis for a
`replace` into a directory inside the analysis root as "may be own code, may be
a vendored fork" (`:766`), and §4.2 says of that case "This is a fork of
external code living inside the analysis root" (`:757`); and §11 carries a row
for a local replace to a vendored fork (`:3125`). The specification licenses
"outside the third-party surface" — `local` does not contribute to it
(`:354`) — and not the stronger claim.

**Measured** with a binary built from `b997118`, in
`internal/collect/testdata/localboundary/app`:

```text
$ depmag who --module ./cmd/app example.com/lb/tools
…
Reachable, and not third-party code
  Yes, example.com/lb/tools is reachable from ./cmd/app: it is a module of
  this target's graph, classified `local`.

Not a question about this subject
  … This subject is not third-party code, so that question is not about it. …
exit 0
```

The class line beneath the heading is right; the heading and the sentence
overclaim. `mixedlocal`'s answer, whose `local` reading is one of two, carries
the same sentence.

**A second site, on another screen.** The ambiguous-name screen prints "The
%s reading is %s, not third-party code, so the question `who` answers is not
about it" (`not third-party code, so the question`,
`internal/report/who.go:195–197` at `d08e629`), which makes the same claim of a
`local` reading. Measured with a binary built from `e9d1906`, run in
`internal/collect/testdata/mixedexternal/app` — from the fixture root
`./cmd/app` matches no package and the exit-2 message is a different one —
`who ./cmd/app corp.example/e/tools` prints "The module reading is `local`,
not third-party code, …" and exits 2. It is pinned
verbatim at `cmd/depmag/printed_test.go:318` (`The module reading is`), and
rewording it fails
`TestWhoMixedClassNamesThroughRun` and nothing else, measured the same way.
Both sites are in scope here: one defect, two places that say it.

**What a repair costs, measured at `1188f29`** by rewording each piece and
running `go test -count=1 ./...`. The sentence and the heading are pinned
separately, and this candidate added the heading's pins:

- The **sentence** (`This subject is not third-party code`,
  `internal/report/who.go:265–266` at `d08e629`) is asserted at four sites —
  `This subject is not third-party code` (`cmd/depmag/main_test.go:567` at
  `d08e629` and `:637`, `cmd/depmag/printed_test.go:424` at `d08e629` and
  `internal/report/who_test.go:163` at `d08e629`) —
  and rewording it fails five test functions, since the last site is in the
  shared helper `checkNotThirdParty`, which two functions call.
- The **heading** (`Reachable, and not third-party code`,
  `internal/report/who.go:258` at `d08e629`) is asserted at two sites, the
  heading-membership lists added at `32ccf8e`:
  `Reachable, and not third-party code` (`cmd/depmag/main_test.go:751–752` at
  `d08e629` and `internal/report/who_test.go:198–199` at `d08e629`). Rewording it fails three test
  functions, all of them already in the five. `git grep "Reachable, and not
  third-party code" b997118 -- '*_test.go'` has no matches, so before this
  batch the heading half of this defect was unpinned; this round raised the
  repair's cost.
- The second site adds one more, `cmd/depmag/printed_test.go:318`
  (`The module reading is`), and one
  more function, `TestWhoMixedClassNamesThroughRun`, which is not among the
  five. **Seven sites in six test functions** for the defect as a whole, at
  `1188f29`.
- The repair is not string-for-string either: `checkNotThirdParty` asserts the
  same sentence for `local`, first-party and standard-library subjects (`This
  subject is not third-party code`, `internal/report/who_test.go:160–166` at
  `d08e629`), as does the table at `cmd/depmag/main_test.go:564–568` at
  `d08e629` (`This subject is not third-party code`), so a repair that says something different for a `local`
  subject needs a per-subject expected string and a helper-signature change.

**Re-measured at `1b743d383ff428942a68ee02d776feb3dd4d5fbe`.** The
definition, stated so that a later measurement can reproduce it:

- An *assertion site* is a line of a `*_test.go` file, at the commit
  measured, that holds one of three template strings, each found with
  `git grep -nF '<string>' <commit> -- '*_test.go'`: the sentence,
  `This subject is not third-party code`; the heading,
  `Reachable, and not third-party code`; and the ambiguous-name screen's
  template, for any reading and class,
  `not third-party code, so the question`.
- For this inventory, an *affected test function* is one that fails when
  a template is reworded alone in `internal/report/who.go`, excluding the
  documentation citation check — which fails only because this record
  quotes the wording. The rewording is made on a `git archive` of the
  commit, and `go test -count=1 ./...` is run there.
- For this inventory, a *golden expectation file* is a committed CLI output
  expectation read by `TestWhoDefaultOutputMatchesTheBaseline` that detects
  the same rewording. Documentation records quoting the wording are not
  golden expectation files.

Membership at that commit:

- **Nine assertion sites.** The sentence at
  `cmd/depmag/main_test.go:567` at `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`This subject is not third-party code`), `:637` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`This subject is not third-party code`),
  `cmd/depmag/printed_test.go:424` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`This subject is not third-party code`) and
  `internal/report/who_test.go:163` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`This subject is not third-party code`). The heading at
  `cmd/depmag/main_test.go:752` at `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`Reachable, and not third-party code`),
  `internal/report/who_test.go:199` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`Reachable, and not third-party code`) and, added at `a86708d`,
  `cmd/depmag/impactredirect_test.go:170` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`Reachable, and not third-party code`). The template at
  `cmd/depmag/printed_test.go:317` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`The module reading is`), a `local` reading, and
  `cmd/depmag/printed_test.go:354` at
  `1b743d383ff428942a68ee02d776feb3dd4d5fbe`
  (`The package reading is`), a first-party reading. The second template
  line was already present at `1188f29`; the inventory above counted only
  the `local` reading's line.
- **Seven test functions reach those sites**:
  `TestWhoAnswersANonExternalSubjectEndToEnd`,
  `TestWhoAnswersANonExternalSubjectARootPathReaches`,
  `TestWhoAnswersAnAmbiguousNonExternalNameDirectly`,
  `TestWhoAnswersANonExternalSubjectWithoutANumber`,
  `TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions`,
  `TestWhoMixedClassNamesThroughRun` and
  `TestImpactRedirectsAReachableNonExternalModule`. The sites in
  `checkNotThirdParty` and in the two heading lists are reached through the
  functions that call or read them.
- **Two golden expectation files**,
  `cmd/depmag/testdata/whobaseline/14.text.stdout` and `16.text.stdout`.
  Each holds the sentence and the heading, not the template. Both are read
  by `TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag`), which was
  added at `7032934`, after the measurement above, and holds no assertion
  site.

Rewording, measured by this records task: the sentence fails the first five
functions listed and `TestWhoDefaultOutputMatchesTheBaseline`; the heading
fails the second, fourth and fifth,
`TestImpactRedirectsAReachableNonExternalModule` and
`TestWhoDefaultOutputMatchesTheBaseline`; and the template fails
`TestWhoMixedClassNamesThroughRun`, in its `mixedexternal` and `mixedclass`
subtests. So the affected test functions are the seven and, through the
golden files, `TestWhoDefaultOutputMatchesTheBaseline`.

**Origin.** Not inherited: `git log -L` puts both lines at `8d5506a`, this
candidate's own commit, where the exit-0 answer was built. The ruling that
filed this entry recorded it as predating the candidate; the measurement says
otherwise, and the entry records what was measured.

**Filed, not fixed — settled by the owner, and not to be revisited in this
candidate.** Three reasons, recorded so the posture is not reopened:

- the defect predates this candidate's work on the batch: the answer and its
  wording shipped at `8d5506a`, before the drafts that describe it;
- the replacement wording is a semantic choice, not a correction. §2.3 says a
  `local` module's ownership is "not established"
  (`spec/depmag_spec.md:351`) and §11 carries a row for a vendored fork
  (`:3125`), so what the screen should say about such a subject needs its own
  drafting and review — the same shape as D18;
- this batch exists because the specification does not yet carry the
  behaviour. Changing shipped, user-visible text ahead of the specification
  inverts that order.

It does not block D6, O4, O7 or §13.1 steps 15–17. The site totals measured
at `1188f29` — seven sites in six test functions, across the two screens —
stood as the reviews confirmed them. What a later repair has to move is the
re-measured set above: at `1b743d3`, nine assertion sites, reached by seven
test functions, and the two golden expectation files.

**Fixed by two commits,** on the owner's decisions of 2026-12-19, option A:

- `4b864fa` (`4b864fabe7854d941e23d6bb5e6d8cfbdb1c32bd`): where `who` describes a `local` subject or a `local`
  reading, it no longer calls it "not third-party code". On the
  non-external answer for a subject with a `local` reading, the heading reads
  "Reachable, and not external", the sentence "This subject is not external,
  so that question is not about it.", and the sentence after it is the
  owner's, "`who` reports direct-root owners only for subjects in the
  target's external surface.", which does not say whether the owner set is
  undefined or empty: PENDING-DECISIONS O7 stays open. On the ambiguous-name
  screen whose reading that is not external is `local`, the first sentence ends
  "only one reading is external." and the explanation says that the
  reading's ownership is not established; that reading's class and the
  suggested command are as they were. Screens with no `local` reading,
  every document and every exit status are unchanged. The recorded A3, B3
  and `whobaseline/14.text.stdout` carry the new wording, and their READMEs
  say which lines changed;
- the commit that applies this text, which appends to ADR-0007 and ADR-0008
  an exception to C6 and S12 scoped to that wording, and to ADR-0009 and
  ADR-0010 notes where their statements about the recorded files no longer
  hold.

Pinned by `checkNotThirdParty` (`internal/report/who_test.go`) and
`checkWhoNonExternalWording` (`cmd/depmag/main_test.go`), which require the
`local` wording on a screen with a `local` reading and the third-party
heading and sentence, word for word, on every other; by
`TestWhoMixedClassNamesThroughRun`, whose `mixedexternal` subtest requires
the ambiguous-name screen's `local` wording and whose `mixedclass` subtest
the first-party one; by `TestImpactRedirectsAReachableNonExternalModule`; by
A3, B3 and B4 of `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`; and
by case 14 of `TestWhoDefaultOutputMatchesTheBaseline`. Measured with
`d08e629`'s `who.go`: `TestWhoAnswersANonExternalSubjectWithoutANumber`,
the `local` subtests of `TestWhoAnswersANonExternalSubjectEndToEnd`,
`TestWhoAnswersAnAmbiguousNonExternalNameDirectly` and
`TestImpactRedirectsAReachableNonExternalModule`,
`TestWhoAnswersANonExternalSubjectARootPathReaches`, the `mixedexternal` and
`mixedlocal` subtests of `TestWhoMixedClassNamesThroughRun`, A3, B3 and case
14 fail; the first-party and standard-library subtests, `mixedclass` and B4
pass.

### D29 — The `--config` locator outside the analysis root hashes the path, not the file

ADR-0001 defines `digest` as "full sha256 of the bytes read"
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`), and the
locator carries it where the file is outside the root:
"`--config:<relative path, or the digest when outside the analysis root>`"
(`:#`). The code hashes the absolute path instead,
`sha256.Sum256([]byte(r.real))` (`internal/ownership/config.go:316` at `ac2266c`), and
prints four bytes of it. Code against Accepted authority. Found by the
semantic review of `0d4a1e1`; the measurement below is this entry's own.

Measured at `4a2e562` on go1.27.1 darwin/arm64 with a binary built from that
commit, in a scratch git module (not committed) that is the analysis root,
with `one/` and `two/` beside it, each holding `c.json` with the same invalid
bytes. `<abs>` redacts the scratch directory:

```text
$ depmag surface --config <abs>/one/c.json ./...
depmag: --config:c8907a5b: not a valid configuration: unexpected EOF
$ depmag surface --config <abs>/two/c.json ./...
depmag: --config:c0f692c5: not a valid configuration: unexpected EOF
$ printf '{"x"' > <abs>/one/c.json      (different bytes, same place)
$ depmag surface --config <abs>/one/c.json ./...
depmag: --config:c8907a5b: not a valid configuration: unexpected EOF
```

`printf '%s' <real path> | shasum -a 256` gives `c8907a5b…` for `one/c.json`
and `c0f692c5…` for `two/c.json`.

**Derived from what it withholds.** The digest exists to identify the file
without saying where it sits. A hash of the path is a stable fingerprint of
exactly the withheld path: not readable, and not the substitute the ADR
specifies.

**It breaks comparability.** The same bytes at two locations get two
locators, and the same place with different bytes keeps one. §2.2 asks the
opposite: "two checkouts of one repository at different locations must remain
comparable" (`spec/depmag_spec.md:171-172`).

**Not a dependency on O8.** O8 asks how far ADR-0001's absolute-path rule
reaches and whether a diagnostic may carry a path. Neither answer makes a hash
of the path the digest :181 defines. The recorded `ConfigRef.Digest` is the
content hash, `hex.EncodeToString(sum[:])` (`internal/ownership/config.go:370`);
by reading, the path hash reaches only the locator, which the read and parse
errors and `ConflictError` print.

Measured at `be7937c`, and again at `6cc6dcd`, on go1.27.1 darwin/arm64, by
a probe test in a scratch export (not committed). It ran `Collect` on
`vendorplain ./...` with `--config` naming two copies of one file in two
temporary directories outside the root. Valid bytes: both records carry the
same 64-character digest, equal to the sha256 of the bytes and to neither real
path's hash. Invalid bytes: the two diagnostics carry four bytes of each real
path's sha256, for example `--config:2c5a1fcc` and `--config:6ede3c14` at
`be7937c`, and never the bytes' hash. The owner's ruling of 2026-09-27 on §11's
"`--config` outside the analysis root" rests on that separation: the row names
the record's fields, so it is registered, and this defect is not its. The
owner named two assertions as keeping the separation true, and a third does
the most:
- `wantDigest` (`internal/ownership/config_test.go:545`), the digest equal to
  the sha256 of the bytes read, on a discovered file: it guards the one line
  every configuration's digest comes from;
- "digest must be a full sha256" (`:121`), for an explicit file outside the
  root, checks the length only, which a hash of the path would also pass;
- `TestAConfigOutsideTheAnalysisRootHasNoPathAndNoOwner` in
  `internal/collect`, the digest equal to the sha256 of the bytes for an
  explicit file outside the root, through `Collect`. For the case the ruling
  is about it is the guard: measured by the semantic review of `617fcb1`, a
  mutant hashing the path in `load` for an explicit-only source fails it and
  no `internal/ownership` test.

**No §11 home.** Ruled by the owner on 2026-09-27. An earlier home, "config at
the analysis root and in the owning module", is withdrawn: a home whose row
cannot observe the defect is not a home. That row is a conflict between two
discovered candidates. §4.6's table (`spec/depmag_spec.md:1188-1194`) keeps
`--config` apart from them, and the branch that refuses two of them names only
the discovered ones, `locators(found, opt.AnalysisRoot)`
(`internal/ownership/config.go:149`), so its diagnostic
carries `workspace:` and `module:` locators and never `--config:`. The
sentence this entry carried, that the obligation was "recorded as unmet rather
than absent", overstated: it implied that closing that row depended on this
defect, and nothing does. The overstatement came from the withdrawn home, not
from how it was recorded.

**A specification observation, for the owner.** The locator §4.6 specifies
for a file outside the root (`spec/depmag_spec.md:1246`) has one
implementation, `describe` (`internal/ownership/config.go:448-466`). Its
shape is already asserted: the "--config locator" case, which calls `Discover`
(`internal/ownership/config_test.go:636-653`), writes `{` so that it fails at
parse. It asserts the relative form for a file inside the root, and
for one outside it a message containing `--config:` and not `--config:../`.
Nothing asserts the digest's input, whether those eight hex characters hash
the file's bytes or its real path. That, and only that, is this defect, and no
§11 row obliges a test of it. A row written for it has the digest's input as
its job, not the string's existence, so the assertion that already exists
does not satisfy it. No wording is proposed. Declared beforehand: if the owner
adds such a row, it arrives with no test, and `gapBudget` rises by one under
the new-row rule; written before `47610fe`, whose identity-guard row was
that rule's first use.

**Two pointers, neither a home nor an obligation.** Both rows' invariants
mention no locator, so a test can close either without reading one.
- "`--config` different from the single candidate" is one place the locator
  becomes observable: its branch builds a `ConflictError`
  (`internal/ownership/config.go:164-166`) from `found[0]` and `*explicit`,
  and `describe` renders the explicit one. Whoever writes that row's test can
  assert the digest's input there, which would cover this defect, provided
  its `--config` lies outside the analysis root; inside it, `describe` prints
  the relative path.
- "`--config` missing / unreadable / malformed": the "--config locator" case
  above is a malformed `--config` of the kind that row names, though not
  registered to it, and its message comes from `describe` through `load`.
  Asserting the digest's input there is a few lines further.
Any parse or validation refusal of an explicit file outside the root renders
the same locator, `Collect`-level ones included; none asserts its input.

**Hygiene, not a defect.** `locator` (`internal/ownership/config.go:417-425`)
has a default branch returning a bare `--config`, and it is unreachable.
`locator` is called only inside `resolveCandidate` (`:247-271`), whose one
call site, `resolveCandidate(c, opt.AnalysisRoot)` (`:229`), runs once per
candidate in `discovered`, over the only two kinds of `Candidate` the package
builds, `workspace` (`:216`) and `module` (`:224`). The explicit kind exists
only as a `model.ConfigSource` (`:304`), built by `explicitCandidate`, which
never calls `locator`. Measured at `6cc6dcd`: count coverage of `go test` over
`internal/collect`, `internal/ownership` and `cmd/depmag` executes that branch
zero times. `locator`'s `analysisRoot` parameter is unused by every branch.
`go vet`, which `make check` runs, reports neither. Nothing is removed
here.

**Fixed by three commits on `main`,** on the owner's decisions of
2026-12-19:

- `a1217cc` (`a1217cceb964b94545bd6e3ca0e67f62e22f98e0`), through the
  gate: `describe` names an explicit configuration outside the analysis
  root by the full sha256 of the bytes read once DepMag has read them, and
  otherwise by the file name typed after `--config` and a space: in a
  conflict with a discovered candidate, which is reported before either
  file is read, and, when the read of the file fails, followed by the read
  error without the path the operating system put in it
  (`--config c.json: permission denied`). A stat or a resolution that fails
  before the read (`explicitCandidate`) keeps the operating system's error
  whole, path included, as §4.6 permits. Inside the analysis root, and for
  discovered files, the locator is unchanged; the recorded digest was
  already the hash of the bytes;
- `35a4beb` (`35a4bebd76b2f8ef43a733ef223d33b67ad4ea0d`), through the
  gate: the comment in `load` and a matrix reading narrowed to say that the
  path is removed only when the read fails, on the owner's ruling of
  2026-12-19 on the semantic review of `a1217cc`;
- the commit that applies this text, which states the same below the
  locator block of §4.6 and in an amendment section at the end of ADR-0001.

The paragraphs above state the defect as filed. Their code citations follow
`a1217cc`'s code, or are pinned to `ac2266c` where the cited text is gone.
*Hygiene, not a defect* still holds: `locator`'s default branch is
unreachable.

Pinned by the "--config locator" case of
`TestADotDotPrefixedDirectoryIsInsideTheRoot`, which asserts the full digest
of the bytes for an invalid file outside the root; by
`TestAnUnreadExplicitConfigurationIsNamedByItsFileName`, which asserts
`--config c.json: permission denied` for a file outside the root whose read
fails, `--config c.json` for one in conflict, that neither file is read
before the conflict is reported, and the relative path inside the root in
both cases (both in `internal/ownership/config_test.go`); and by
`TestAConfigDifferentFromTheSingleCandidateConflicts`
(`internal/collect/discoveryrows_test.go`), the conflict through `Collect`
with its locators compared whole. Measured with `ac2266c`'s `config.go` and
these tests: the digest assertion of the "--config locator" case, the two
outside-the-root subtests of
`TestAnUnreadExplicitConfigurationIsNamedByItsFileName` and the `Collect`
conflict test failed; the inside-the-root controls and both zero-read
assertions passed, since they guard behaviour the fix keeps.

### D14 — The overlap caveat on per-rule exclusions is gated on a row count §4.6 does not state

`internal/report/report.go:124` (`len(c.ExcludedByRule) > 1`) prints §4.6's
overlap caveat only when more than one rule excluded something:

```go
if len(c.ExcludedByRule) > 1 {
	fmt.Fprintln(w, "                               rows may overlap; use the distinct total, never their sum")
}
```

(Line number verified at `af4f92b` plus this candidate's step-10 refactor,
which moved the gate from `report.go:126` (`len(c.ExcludedByRule) > 1`) at
`af4f92b` into the extracted `assertions`
function without changing it. Named by function as well as by line, since the
line number is the part that rots.)

§4.6 *What an assertion excluded* states the requirement with no condition
attached:

> **The per-rule sets are inclusive, may overlap, and do not sum.** Every rule
> that claims a module is credited with it; there is no tiebreak, for the
> reason provenance is plural. Output therefore also carries the distinct
> total — the union — and says that the rows may overlap and must not be
> summed

"Output therefore also carries the distinct total … and says that the rows may
overlap and must not be summed" is unconditional. The gate makes it
conditional on there being at least two rows. The comment beside the gate
argues the case honestly — with one row there is nothing to add up, and a
caveat printed everywhere trains the reader to skip it — but that is an
argument for amending §4.6, not for implementing something narrower than it
while §4.6 stands.

Note what this is **not**. It is not a §7.2 defect. §7.2 governs `REACH` and
`SHARED`, which are per-root reachability sets; `excluded_by_rule` rows are
per-rule EXCLUDED package and module counts, a different quantity in a
different section. §6.2's table is governed by §7.2 and states its overlap
caveat unconditionally, including at one row
(`internal/report/surface.go`, `table`; pinned by
`TestOverlapIsStatedWhereverReachOrSharedIsShown`, which asserts that both a
one-row and a multi-row table were actually rendered). The two rules are
independent and only one of them is broken.

**Severity:** low and bounded. A single-row exclusion table shows a per-rule
figure without saying it is not comparable with a surface count. §4.6's own
worked example is the case that matters — overlapping rules — and that case
has more than one row, so the gate is right about the shape it was written
for and wrong about the rule it implements.

**Filed, not fixed, deliberately.** It was found while building §13.1 step 10
and belongs to §4.6, a section step 10 does not implement. Repairing it inside
that step would be silent scope creep, and the repair has a real choice in it
(print unconditionally, or amend §4.6) that is the owner's to make.

**Fixed by the commit that applies this text,** on the owner's decision of
2026-12-19, option B: §4.6 *What an assertion excluded* is amended, and the
output is not. When the "Ownership assertions" block is shown, it displays
the distinct total alongside the per-rule rows. With two or more per-rule
rows, including rows with zero exclusions, the block must warn that the rows
may overlap and must not be summed; with one row, the warning is optional.
The JSON document is as §8 states. That is what
`assertions` (`internal/report/report.go`) already did, so no screen and no
recorded file changes. The rows are one per applied rule (`figures`,
`internal/ownership/classify.go`), so this entry's first sentence, "only when
more than one rule excluded something", understated the gate: a rule that
excluded nothing has a row, and it counts. `a1217cc`
(`a1217cceb964b94545bd6e3ca0e67f62e22f98e0`), through the gate, corrected the
source comments that called the gate wrong.

Pinned by B1 and C1 of `TestBuiltBinaryPrintsTheRecordedHeuristicCuesOutput`
(`cmd/depmag/heuristiccues_test.go`), one row and no statement, as recorded;
by `TestAppliedAssertionsAreQuantified`
(`internal/report/report_test.go:72-90`), two rows and the statement; and by
`TestTheCaveatCountsARowThatExcludedNothing` (`internal/report/report_test.go`),
added in `a1217cc`, two applied rules that each excluded nothing and the
statement. Measured at `a1217cc`: a gate counting only rows that excluded a
package fails both report tests.

### D69 — The rules say a single-directory pattern outside the analysis root is labelled and never refused, and DepMag stops where its package's import path is not within its module's path

Filed on the owner's ruling of 2026-12-01 for D68, which keeps DepMag's
stop, exit 2 with no result, for a pattern naming one directory outside the
analysis root whose package's import path is not within the path of the
module the Go command places it in, by whole path elements, and says that the rules are wrong as
written: they do not consider this error case and need updating. The code
stops (D68, Fixed, `28d7533`); the rules say such a target gets a label and
that no pattern is refused for lying outside the analysis root.

Each place below says otherwise, cited at `4b07e5e`, where the
specification and the ADRs are as at this entry's commit. The list is a
starting point, found by search and by reviews; it is not a complete list,
and the full search belongs to the rule change that closes this entry.
The owner's advisor named five, by reading, marked A1 to A5 below: §2.1's
line 118, §9.4's line 2590, §11's lines 2881 and 2882, and ADR-0011's lines
305-306 and 359-361. This entry's author found others by searching the
specification and the ADRs for phrases about labels and refusals and
reading the lines found, and more were found by the code review and the
semantic review of `5afa683` and by the semantic review of `09447c0` (all
2026-12-01, code-reviewer and semantic-reviewer adapters, model Opus); the
author read each of them against the file before listing it. Each search
and each review found places the ones before it had missed, and a place
worded otherwise than any of them looked for is not listed. Left out on
purpose: a hit inside a quotation an ADR marks
*Current*, the text it replaced, and a hit about another kind of label, a
`...` pattern's or the standard library's, or using "labelled" in another
sense.

The specification:

- §2.1: "which for a filesystem-path pattern outside the analysis root is a label rather than a pattern" (`spec/depmag_spec.md:54` at `4b07e5e`).
- §2.1: "no other filesystem-path pattern that resolves outside the analysis root is refused for where it lies, and each is recorded by a label" (`spec/depmag_spec.md:118` at `4b07e5e`). A1.
- §9.4: "Its `target` entry is a label" (`spec/depmag_spec.md:2590` at `4b07e5e`). A2.
- §9.4: "A pattern naming one directory is written as the import path the Go command gives the package it matched" (`spec/depmag_spec.md:2590` at `4b07e5e`). A2.
- §9.4: "and a package loaded from `vendor/` is labelled as its import path names it" (`spec/depmag_spec.md:2590` at `4b07e5e`). A2; D68's package is loaded from a vendor directory.
- §9.4: "Each pattern is labelled from the packages it matched itself" (`spec/depmag_spec.md:2590` at `4b07e5e`). A2.
- §9.4: "a pattern naming one directory there, labelled by the import path the Go command gives its package, is not refused" (`spec/depmag_spec.md:2590` at `4b07e5e`). A2.
- §9.4: "No pattern is refused for lying outside the analysis root" (`spec/depmag_spec.md:2590` at `4b07e5e`). A2.
- §11: "exit 0 from both, for a target the vendor-refusal row does not refuse" (`spec/depmag_spec.md:2881` at `4b07e5e`). A3.
- §11: "exit 0, not refused for its climb, for a target the vendor-refusal row does not refuse" (`spec/depmag_spec.md:2882` at `4b07e5e`). A3.
- §11: "nor for a pattern naming one directory, which keeps §9.4's import-path rule" (`spec/depmag_spec.md:2885` at `4b07e5e`).

ADR-0011:

- "Outside code is labelled module:corp.example/dep:p" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:43` at `4b07e5e`). The form the owner answered "ok".
- "A result is always given, however deep the copy sits" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:47` at `4b07e5e`). The same form.
- "entry is a *label*: `module:`, the module path" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:292-293` at `4b07e5e`). Its decision, *Outside*.
- "No pattern is refused for lying outside the analysis root" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:305-306` at `4b07e5e`). A4.
- "adds no refusal for a target outside the analysis root, but ADR-0012's" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:359-361` at `4b07e5e`). A5.
- "is labelled" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:387` at `4b07e5e`). A worked case under R3.
- "outside it is labelled" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:415` at `4b07e5e`). A worked case under R3.
- "under the decision it is labelled" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:427` at `4b07e5e`). A worked case under R3, a package loaded from `vendor/`.
- "They hold for code outside the analysis root, which is labelled" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:488` at `4b07e5e`). R7.
- "For a pattern naming one directory that is the import path the Go command gives the package it matched" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:508-511` at `4b07e5e`). Settled under the decision, the folder part.
- "A package loaded from `vendor/` is labelled by its import path and module path as the Go command reports them" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:569-570` at `4b07e5e`). Settled under the decision, vendor mode.
- "of a folder outside the analysis root that the Go command resolves to one package give one label" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:612-613` at `4b07e5e`). Found by the review of `09447c0`.
- "a result, with the relative path written" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:658` at `4b07e5e`). A row for a copy where the climb reaches the filesystem root. Found by the review of `09447c0`.
- "filesystem-path target outside the analysis root recorded by a label" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:732` at `4b07e5e`). A quotation of ADR-0001's amendment.
- "under ADR-0011 such a pattern is recorded by its label" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:786` at `4b07e5e`). A quotation of ADR-0003. Found by the review of `09447c0`.
- "Refusing outside targets" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:821-826` at `4b07e5e`). Its alternative E, rejected by R2. Found by the review of `09447c0`.
- "Two copies of one repository record one `target` for outside code" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:861-865` at `4b07e5e`). Its consequences. Found by the review of `09447c0`.
- "is a label rather than a pattern" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:966` at `4b07e5e`). Proposed specification text, since applied.
- "is recorded by a label" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:972` at `4b07e5e`). Proposed text that ADR-0012 replaced.
- "No pattern is refused for lying outside the analysis root" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:978` at `4b07e5e`). Proposed text, since applied.
- "exit 0 from both" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:1022` at `4b07e5e`). A proposed §11 row, which ADR-0012 replaced.
- "exit 0, not refused" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:1024` at `4b07e5e`). A proposed §11 row, which ADR-0012 replaced.
- "a target outside the root is labelled" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:1045` at `4b07e5e`). A row of the table under its heading Required fixtures, line 1030, and The boundaries, and what pins each today, line 1032.
- "no target is refused for lying outside the root" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:1046` at `4b07e5e`). The next row of that table.
- "which records a label" (`docs/decisions/ADR-0011-machine-local-paths-in-output.md:1353-1355` at `4b07e5e`). On D30. Found by the review of `09447c0`.

ADR-0012:

- "§9.4 labels a filesystem-path pattern outside the analysis root by its" (`docs/decisions/ADR-0012-vendor-labels.md:18-19` at `4b07e5e`). Its decision question. Found by the review of `09447c0`.
- "A pattern naming one directory is not refused" (`docs/decisions/ADR-0012-vendor-labels.md:362-363` at `4b07e5e`).
- "not for lying outside the analysis root" (`docs/decisions/ADR-0012-vendor-labels.md:401` at `4b07e5e`). On D4's refusal.
- "Each pattern is labelled from the packages that pattern matched" (`docs/decisions/ADR-0012-vendor-labels.md:404-405` at `4b07e5e`). D3.
- "Each pattern is labelled from its own" (`docs/decisions/ADR-0012-vendor-labels.md:587` at `4b07e5e`).
- "A pattern naming one directory keeps the import path the Go command gives its package" (`docs/decisions/ADR-0012-vendor-labels.md:596-597` at `4b07e5e`).
- "Refusing it contradicts" (`docs/decisions/ADR-0012-vendor-labels.md:621` at `4b07e5e`). Its alternative B, rejected for that reason.
- "either a result with a defined label or, in D4's layouts, D4's refusal" (`docs/decisions/ADR-0012-vendor-labels.md:638-643` at `4b07e5e`). Its consequences: D68's pattern is accepted by the Go command, matches a package, and is in no D4 layout, and DepMag now stops. Found by the review of `09447c0`.
- "a clause added to" (`docs/decisions/ADR-0012-vendor-labels.md:716` at `4b07e5e`). To the sentence beginning No pattern is refused.
- "No pattern is refused for lying outside the analysis root" (`docs/decisions/ADR-0012-vendor-labels.md:721` at `4b07e5e`). Proposed text, since applied.
- "is recorded by a label" (`docs/decisions/ADR-0012-vendor-labels.md:737` at `4b07e5e`). Proposed text, since applied.
- "nor for a pattern naming one directory, which keeps §9.4's import-path rule" (`docs/decisions/ADR-0012-vendor-labels.md:741` at `4b07e5e`). A proposed §11 row, since applied.
- "exit 0 from both, for a target the vendor-refusal row does not refuse" (`docs/decisions/ADR-0012-vendor-labels.md:753` at `4b07e5e`). A proposed §11 row, since applied.
- "for a target the vendor-refusal row does not refuse" (`docs/decisions/ADR-0012-vendor-labels.md:759` at `4b07e5e`). A proposed §11 row, since applied.
- "path and module path as the Go command reports them" (`docs/decisions/ADR-0012-vendor-labels.md:808` at `4b07e5e`). Proposed ADR-0011 text, since applied.
- "No pattern is refused for lying outside the analysis root" (`docs/decisions/ADR-0012-vendor-labels.md:820` at `4b07e5e`). Proposed ADR-0011 text, since applied.
- "adds no refusal for a target outside the analysis root" (`docs/decisions/ADR-0012-vendor-labels.md:826` at `4b07e5e`). Proposed ADR-0011 text, since applied.
- "refusing a pattern naming one directory" (`docs/decisions/ADR-0012-vendor-labels.md:997` at `4b07e5e`). A row of its wrong repairs: the refusal, not ADR-0011's label.

ADR-0001:

- "filesystem-path target outside the analysis root recorded by a label" (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:426` at `4b07e5e`). Its amendment on the absolute-path rule.

ADR-0003:

- "under ADR-0011 such a pattern is recorded by its label" (`docs/decisions/ADR-0003-matched-packages.md:1426` at `4b07e5e`). Found by the review of `09447c0`.

Not searched: records other than the specification and the ADRs, such as
`docs/decisions/PENDING-DECISIONS.md`, which has one hit for "recorded by a
label" at line 2091, not read for this entry, and the code's comments; and
a search by phrases can miss a place worded otherwise.

Open pending CI. The specification text and the amendments to the Accepted
ADRs were applied on 2026-12-18, with ADR-0013 Accepted.

ADR-0013 is `docs/decisions/ADR-0013-outside-target-naming.md`, drafted on 2026-12-11:
its text is applied in §§2.1, 9.1.1, 9.4, 11 and 16, and it amends ADR-0001, ADR-0003, ADR-0011 and ADR-0012.

**Fixed, 2026-12-18,** by three commits on `main`:

- `717dcff` (`717dcff5cc09a1a82560c44fe6fe564253089647`), through the
  gate: the code round's tip, whose implementation of ADR-0013's approved
  text is `8d3769d` and whose review repairs are `717dcff` itself;
- `3797550` (`37975501b180345c4879378db2ea8bce63198b1c`), the owner's
  "Accept ADR-0013 and apply its specification text";
- `48e920e` (`48e920ec0d7ba1092c6d58336ef4b362e08941e8`), through the
  gate: the tests of `cmd/depmag/dotsstops_test.go`,
  `cmd/depmag/dotsroute_test.go` and `cmd/depmag/dotscache_test.go`
  repaired to pass on Go 1.26, by asking the Go command what it does
  rather than its version, with `9ffccb2` before it.

The tests that pin the fix are those registered in
`internal/docs/matrix_test.go`, and checked there by
`TestFixtureMatrixIsRegistered`, on §11's row "a filesystem-path pattern
outside the analysis root that matched a package the Go command places in
a module its import path is not within", whose expected result is "exit 2
with no result" (`spec/depmag_spec.md:2908` at `3797550`):
`TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw`
(`cmd/depmag/outsidemodule_test.go`), on D68's layout, a pattern naming
one directory; `TestAPackageAPatternMatchedOutsideItsModuleStops`
(`cmd/depmag/dotsstops_test.go`), `...` patterns and patterns naming one
directory; `TestTheCacheStopsPlaceAmongTheErrors`
(`cmd/depmag/dotscache_test.go`);
`TestAPatternTheVendorRuleLabelsStopsForAPackageOutsideItsModule`
(`internal/collect/outsidenaming_test.go`); and the control
`TestAPackageWithinItsModuleOutsideTheRootIsLabelled`
(`cmd/depmag/outsidemodule_test.go`), a pattern into the same vendor
directory whose package is within its module, labelled.

Relayed from the owner: CI is green at `48e920e` on Go 1.26.3, 1.26.8 and
1.27.1 (2026-12-18), and `make check` passed at `48e920e` in a
`golang:1.26.8` linux/arm64 container.

What Go 1.26 does on the layouts of those tests, relayed from the final
report of the candidate `candidate/d69g` to the owner (2026-12-18), which
ran go1.26.8 natively on darwin/arm64; nothing below was measured again
here:

- EDIT, measured there with go1.26.8: on five listings of the EDIT
  layouts, those where a module is left with no package of its own in
  `vendor/modules.txt`, `go list` refuses with "directory … is contained
  in a module that is not one of the workspace modules listed in
  go.work", and the folder named is that module's. DepMag exits 2, prints
  nothing on standard output, and passes the refusal on word for word.
  With go1.27.1 the Go command accepts those listings, and DepMag gives
  stop B.
- TWOP, `dep.example/q` and `dep.example/q9` both replaced by one folder,
  inside a workspace, measured there with go1.26.8: `go list` accepts,
  with one record, `dep.example/q`, in module `dep.example/q`, replaced by
  `../o/third/q@v1`. DepMag reports the label `module:dep.example/q:...`,
  and its matched packages and first-party modules are both
  `[dep.example/q]`. In the run with the pattern typed beside `./m`, the
  other module, `dep.example/q9`, stayed local.
- Relayed there from its semantic review, with go1.26.8: outside a
  workspace, go1.26.8 refuses TWOP's go.mod; inside one, which of the two
  modules gets the shared folder follows the build list's order, the
  other stays local, and no external code is hidden.

Not from that report: with go1.27.1 the Go command refuses TWOP's listing
("used for two different module paths"), as `9ffccb2`'s message and the
TWOP subtest's comment record.

The statement above that this entry is Open pending CI is left as written,
as in D68.

### D68 — A single-directory pattern into a workspace member's vendor directory, outside the analysis root, is refused as "internal invariant violated (not a user error)" where the Go command places its package in a module whose path does not prefix it

Filed on the owner's brief of 2026-11-30, which named this site first. Found
by the semantic review of `034820d` (2026-11-30, semantic-reviewer adapter,
model Opus 5.5), and measured again for this entry. The session's own 21
attempts on this site, other layouts, did not reach it.

Measured on 2026-11-30, darwin/arm64, go1.27.1, offline, with a binary
built from a git checkout of `4b8d370`; `<abs>` replaces that binary's
directory. The layout:

```text
y/go.mod                             module corp.example/y, go 1.24
y/y.go                               package y
w/go.work                            go 1.24; use ./m, use ../o
w/m/go.mod                           module example.com/m, go 1.24,
                                     require corp.example/y v1.0.0,
                                     replace corp.example/y => ../../y
w/m/main.go                          package main, imports corp.example/y
o/go.mod                             module example.com/o, go 1.24
o/o.go                               package o
```

`go work vendor` in `w` exits 0. `w/vendor/modules.txt` is then edited by
hand to list `other.example/z` as a package of `corp.example/y`:

```text
## workspace
# corp.example/y v1.0.0 => ../y
## explicit; go 1.24
other.example/z
corp.example/y
# corp.example/y => ../y
```

and `package z` is written to `w/vendor/other.example/z/z.go` and to
`o/vendor/other.example/z/z.go`, and `package y` to
`o/vendor/corp.example/y/y.go`. The last two commands below name that
file's directory, `../o/vendor/corp.example/y`. Relayed from the review of
`860be7b` (2026-11-30, semantic-reviewer adapter, model Opus 5.5), which
ran each command below first with `o/vendor/corp.example/y` present but
empty and then with `y.go` written: the nine commands naming
`../o/vendor/other.example/z` gave the same standard output, standard
error and exit status both times, and the `go list` naming
`../o/vendor/corp.example/y` exited 1 without the file and 0 with it.
From `w`:

```text
$ go list -f '{{.ImportPath}}|{{.Module.Path}}|{{.Match}}' ./m ../o/vendor/other.example/z
example.com/m|example.com/m|[./m]
other.example/z|corp.example/y|[../o/vendor/other.example/z]
exit=0
$ go build ./m ../o/vendor/other.example/z
exit=0
$ <abs>/depmag surface --tests=exclude ./m ../o/vendor/other.example/z
exit=2   (nothing on standard output)
depmag: internal invariant violated (not a user error): target pattern 2 lies outside the analysis root and cannot be labelled: a matched package's import path is not within its module
```

`--tests=include`, `--tests=only`, `--json`, and the `impact` and `who`
commands below each give exit 2, nothing on standard output, and the same
standard error:

```text
$ <abs>/depmag impact ./m ../o/vendor/other.example/z corp.example/y
$ <abs>/depmag who ./m ../o/vendor/other.example/z corp.example/y
```

Typed alone, the pattern is pattern 1:

```text
$ <abs>/depmag surface ../o/vendor/other.example/z
exit=2   (nothing on standard output)
depmag: internal invariant violated (not a user error): target pattern 1 lies outside the analysis root and cannot be labelled: a matched package's import path is not within its module
```

A pattern into the same vendor directory whose package's import path is
within its module is labelled:

```text
$ go list -f '{{.ImportPath}}|{{.Module.Path}}|{{.Match}}' ./m ../o/vendor/corp.example/y
example.com/m|example.com/m|[./m]
corp.example/y|corp.example/y|[../o/vendor/corp.example/y]
exit=0
$ <abs>/depmag surface ./m ../o/vendor/corp.example/y
exit=0   (nothing on standard error)
Target
  ./m
  module:corp.example/y:.
    at ./../o/vendor/corp.example/y
```

Read from the source, no run: the pattern names one directory, so
`targetLabel` writes it as the import path the Go command gives its package
within that package's module, through `withinModule`
(`internal/collect/target.go:525-534` at `4b8d370`), which fails when the
module path is not a prefix of the import path. `renderTarget` wraps
the error from `targetLabel` (`internal/collect/target.go:195-199` at
`4b8d370`) in the message above. §9.4's vendor rule does not
apply here: it labels and refuses `...` patterns, and its clause on a
pattern naming one directory is about a vendor directory holding another
member's root, which `o/vendor` does not hold. What applies is its general rule for a rendering outside
the analysis root: "No pattern is refused for lying outside the analysis
root", and the label is `module:`, the module's path, `:`, and "the
pattern written as an import path within that module with the module path
and the `/` after it removed", for a pattern naming one directory the
import path the Go command gives its package. `other.example/z` does not
begin with `corp.example/y`, so that label has no stated form.

The defect: the message says the condition is a programming error and not
the user's, and a layout the user writes, which the Go command builds,
reaches it. Whether this pattern should be refused or labelled, and how, is
not decided.

Open, and not repaired: no production path, diagnostic or test was changed
for it.

**Ruled, 2026-12-01.** The owner ruled, in the owner's words: "reporting an
error is fine rather than a warning: because it's the correct thing. It is
an error. A warning would almost pass ignored. Let depmag stops and say
what's wrong." And: "if it's an error and we report as such, that solve the
problem and D68 is closed!" The stop, exit 2 with nothing on standard
output, is kept, and only this error's message is replaced. The written
rules that say such a target gets a label are recorded as D69.

**Repaired, 2026-12-01, on `candidate/d67-d68`, in `28d7533`
(`28d7533f07709e0ae1d3c1d3ea2b0f7016c3ef8a`).** `withinModule` returns an
`outsideModuleError` (`internal/collect/target.go:534` at `28d7533`) naming
the import path and the module, and `renderTarget` passes `targetLabel`'s
failure to `labelError` (`internal/collect/target.go:199` at `28d7533`).
For that error alone, `labelError`
(`internal/collect/outsidemodule.go:50-58` at `28d7533`) says the pattern's
number, that it lies outside the analysis root and that DepMag cannot label
it and stops, the package, the module the Go command places it in, and that
the package's import path is not within that module's path, as reworded in
`f99ffe1` below (at `28d7533` it said "does not begin with that module's
path"); every other failure keeps the message it had. The pattern is not quoted, as
before: it can be a machine-local absolute path. Where the import path is a
`...` pattern's directory's and not the package's own (`readFrom`,
`internal/collect/target.go:337` at `28d7533`), the message names the
package it was read from and that directory's import path; that route was
not reached here.

Measured on 2026-12-01, darwin/arm64, go1.27.1, offline,
`GOTOOLCHAIN=local`, on the layout above, from `w`, with binaries built
from `b7dc4a9` and from `28d7533`. At `b7dc4a9`, each command below exits 2
with nothing on standard output and the message quoted at the top of this
entry, pattern 2, or pattern 1 for the pattern typed alone. At `28d7533`
each exits 2 with nothing on standard output and this standard error:

```text
$ <abs>/depmag surface --tests=exclude ./m ../o/vendor/other.example/z
exit=2
depmag: target pattern 2 lies outside the analysis root, and DepMag cannot label it and stops: it matched package other.example/z, which the Go command places in module corp.example/y, and the package's import path does not begin with that module's path
$ <abs>/depmag impact ./m ../o/vendor/other.example/z corp.example/y
exit=2
depmag: target pattern 2 lies outside the analysis root, and DepMag cannot label it and stops: it matched package other.example/z, which the Go command places in module corp.example/y, and the package's import path does not begin with that module's path
$ <abs>/depmag who ./m ../o/vendor/other.example/z corp.example/y
exit=2
depmag: target pattern 2 lies outside the analysis root, and DepMag cannot label it and stops: it matched package other.example/z, which the Go command places in module corp.example/y, and the package's import path does not begin with that module's path
```

`surface ../o/vendor/other.example/z` says the same of pattern 1, and
`surface --json --tests=only` the same of pattern 2. At both commits
`surface ./m ../o/vendor/corp.example/y` exits 0 with nothing on standard
error, labelled `module:corp.example/y:.` at `./../o/vendor/corp.example/y`.

The tests are in `cmd/depmag/outsidemodule_test.go`, on the layout above,
written by the test after `go work vendor`.
`TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` requires exit 2,
nothing on standard output and that standard error exactly from `surface`
under `exclude`, alone, and under `include` and `only` with `--json`, and
from `impact` and `who`. `TestAPackageWithinItsModuleOutsideTheRootIsLabelled`,
the control, requires `../o/vendor/corp.example/y` to be labelled
`module:corp.example/y:.` and `../o`, a member's root, `module:example.com/o:.`,
each exit 0. Run five times against `b7dc4a9`'s code, the first failed
every time and the control passed every time; both pass at `28d7533`. They
ran on go1.27.1, darwin/arm64, only.

**Reworded, 2026-12-01, in `f99ffe1`
(`f99ffe1f05bf022c47977cd571399b6b295543a2`),** by the owner's decision of
that day. `withinModule` compares whole path elements, so a package
`corp.example/yz/p` that the Go command places in module `corp.example/y`
fails it although its text begins with `corp.example/y`, and the message of
`28d7533`, "does not begin with that module's path", was false for it.
Measured with a binary built from `09447c0`, on the layout above with
`corp.example/yz/p` added to `w/vendor/modules.txt` under `corp.example/y`
and `package p` written to `w/vendor/corp.example/yz/p` and
`o/vendor/corp.example/yz/p`: `go list` places
`../o/vendor/corp.example/yz/p` in `corp.example/y`, and `surface` on it
exits 2 saying that `corp.example/yz/p`'s import path "does not begin with
that module's path". The message of `outsideModuleError`'s `Error`
(`internal/collect/outsidemodule.go:26-36` at `f99ffe1`) now says that the
import path "is not within that module's path: it neither equals it nor
begins with it followed by a slash", and so does the form for a `...`
pattern's directory. Exit 2, nothing on standard output, every other
failure's message, and the labelled controls are unchanged.

Measured on 2026-12-01, darwin/arm64, go1.27.1, offline,
`GOTOOLCHAIN=local`, on that layout, from `w`, with a binary built from
`f99ffe1`. Each command below exits 2 with nothing on standard output and
this standard error; `surface ../o/vendor/other.example/z` says the same of
pattern 1, and `surface --json --tests=only` the same of pattern 2:

```text
$ <abs>/depmag surface --tests=exclude ./m ../o/vendor/other.example/z
exit=2
depmag: target pattern 2 lies outside the analysis root, and DepMag cannot label it and stops: it matched package other.example/z, which the Go command places in module corp.example/y, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash
$ <abs>/depmag impact ./m ../o/vendor/other.example/z corp.example/y
exit=2
depmag: target pattern 2 lies outside the analysis root, and DepMag cannot label it and stops: it matched package other.example/z, which the Go command places in module corp.example/y, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash
$ <abs>/depmag who ./m ../o/vendor/other.example/z corp.example/y
exit=2
depmag: target pattern 2 lies outside the analysis root, and DepMag cannot label it and stops: it matched package other.example/z, which the Go command places in module corp.example/y, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash
$ <abs>/depmag surface ../o/vendor/corp.example/yz/p
exit=2
depmag: target pattern 1 lies outside the analysis root, and DepMag cannot label it and stops: it matched package corp.example/yz/p, which the Go command places in module corp.example/y, and the package's import path is not within that module's path: it neither equals it nor begins with it followed by a slash
```

`surface ./m ../o/vendor/corp.example/y` exits 0 with nothing on standard
error, labelled `module:corp.example/y:.` at `./../o/vendor/corp.example/y`.
`TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw` now requires this
wording and adds `../o/vendor/corp.example/yz/p` typed alone and beside
`./m`, with the test writing that package into the layout. Run five times
against `09447c0`'s code, it failed every time, on each of its eight
commands; the control passed every time. Both pass at `f99ffe1`, on
go1.27.1, darwin/arm64, only.

The statements above that the defect is Open and not repaired, and that
whether the pattern should be refused or labelled is not decided, are left
as written, as in D61.

### D67 — An overlay, a `-modfile`, go.mod's `go` or `toolchain` directive, or go.work's `go` directive changed during a `--tests=only` run can be refused as "internal invariant violated (not a user error)"

Filed on the owner's brief of 2026-11-30, which asked which sites printing
that message a user can reach. It reaches one site, the build-context
comparison quoted below.

Read from the source, no run: `Collect` calls `runtimeSurface`
(`internal/collect/collect.go:640-644` at `4b8d370`) under `--tests=only`
and under no other mode. That loads the target
a second time under `exclude`, resolving the build context again. It
compares the two loads' contexts with their test modes blanked, through
`reflect.DeepEqual` (`internal/collect/reported.go:166-169` at `4b8d370`),
and on any difference returns the error quoted below. A context records
its overlay and its `-modfile` each as a `FileRef`
(`internal/buildctx/buildctx.go:38-41` at `4b8d370`), which holds a path
and the file's digest, taken once per load. The declared `go` and
`toolchain` directives are two other fields of the context, declared as
`DeclaredGo` and `DeclaredToolchain`
(`internal/buildctx/buildctx.go:64-65` at `4b8d370`). Both are assigned in
one statement,
`ctx.DeclaredGo` (`internal/collect/collect.go:315` at `4b8d370`), once
per load, from what `declaredDirectives`
(`internal/collect/collect.go:1221-1239` at `4b8d370`) reads: go.work in
workspace mode, else the `-modfile`, else go.mod.

Measured on 2026-11-30, darwin/arm64, go1.27.1, offline, with a binary
built from a git checkout of `4b8d370`. `<abs>` replaces the directory of
that binary. Module `example.com/m` (go 1.24) holds `main.go` (package
main, an empty `main`) and `main_test.go` (one empty test). Every command
below runs from that module's directory. In each case one run with the
file left alone exits 0 with nothing on standard error, and each other run
has a background loop that writes the file's next content to a temporary
file and moves it over the file, until the command returns.

**An overlay.** `ov.json` is `{"Replace":{}}`, and the loop writes that
text followed by between 0 and 49 spaces, a different count on each pass;
every content it writes is valid JSON, the unchanged one among them:

```text
$ GOFLAGS=-overlay=ov.json <abs>/depmag surface --tests=only .
exit=2   (nothing on standard output)
depmag: internal invariant violated (not a user error): the runtime load resolved a different build context from the test-aware load, {GOOS:darwin GOARCH:arm64 CGOEnabled:true Tags:[] Mode:readonly Workspace:[] Tests: ModFile:<nil> Overlay:0x56ab12f24220 DeclaredGo:1.24 DeclaredToolchain: EffectiveToolchain:go1.27.1} against {GOOS:darwin GOARCH:arm64 CGOEnabled:true Tags:[] Mode:readonly Workspace:[] Tests: ModFile:<nil> Overlay:0x56ab12f24080 DeclaredGo:1.24 DeclaredToolchain: EffectiveToolchain:go1.27.1}
```

Seven of seven such runs exited 2 with this message; the two hexadecimal
values differed from run to run.

**go.mod.** No GOFLAGS. The loop alternates `go.mod`'s `go` directive
between `1.23` and `1.24`. Two of six runs exited 2, and four exited 0:

```text
$ <abs>/depmag surface --tests=only .
exit=2
depmag: internal invariant violated (not a user error): the runtime load resolved a different build context from the test-aware load, {GOOS:darwin GOARCH:arm64 CGOEnabled:true Tags:[] Mode:readonly Workspace:[] Tests: ModFile:<nil> Overlay:<nil> DeclaredGo:1.24 DeclaredToolchain: EffectiveToolchain:go1.27.1} against {GOOS:darwin GOARCH:arm64 CGOEnabled:true Tags:[] Mode:readonly Workspace:[] Tests: ModFile:<nil> Overlay:<nil> DeclaredGo:1.23 DeclaredToolchain: EffectiveToolchain:go1.27.1}
```

The same loop under `--tests=include` gave exit 0 in six of six runs. A
loop that keeps `go 1.24` and changes only a line of spaces after it,
alternating its length between 23 and 24, gave exit 0 in six of six runs
under `--tests=only`, with nothing on standard error.

A loop that keeps `go 1.24` and alternates a `toolchain` directive between
`go1.24.1` and `go1.24.2` (the run with the file left alone has
`go1.24.2`) gave exit 2 in three of eight runs under `--tests=only`, and
exit 0 in five:

```text
$ <abs>/depmag surface --tests=only .
exit=2
depmag: internal invariant violated (not a user error): the runtime load resolved a different build context from the test-aware load, {GOOS:darwin GOARCH:arm64 CGOEnabled:true Tags:[] Mode:readonly Workspace:[] Tests: ModFile:<nil> Overlay:<nil> DeclaredGo:1.24 DeclaredToolchain:go1.24.2 EffectiveToolchain:go1.27.1} against {GOOS:darwin GOARCH:arm64 CGOEnabled:true Tags:[] Mode:readonly Workspace:[] Tests: ModFile:<nil> Overlay:<nil> DeclaredGo:1.24 DeclaredToolchain:go1.24.1 EffectiveToolchain:go1.27.1}
```

The three runs printed this text. The review of `6e969fe` (2026-11-30,
semantic-reviewer adapter, model Opus 5.5) measured the same route,
relayed: five of eight runs exited 2.

**A `-modfile`.** `GOFLAGS=-modfile=alt.mod`. `alt.mod` holds the module
and `go 1.24` lines of `go.mod` and then a line of spaces, whose length the
loop alternates between 23 and 24. Four of six runs
exited 2 with the same message, both contexts `DeclaredGo:1.24` and
`ModFile` printed as two different hexadecimal values.

**go.work.** The module's parent directory holds `go.work`, `use ./m`, and
the loop alternates its `go` directive between `1.24` and `1.25`. Five of
six runs exited 2 with the same message, `Workspace:[example.com/m]` in
both contexts, and `DeclaredGo` `1.24` in one context and `1.25` in the
other. A
first loop alternating `1.23` and `1.24` gave a different exit 2 in five of
six runs, the Go command's refusal of a `go.work` older than its module,
and is not counted here.

The defect: the message says the condition is a programming error and not
the user's, and a file of the user's module or workspace, changed while
DepMag runs, reaches it. A pointer field, `Overlay` or `ModFile`, is
printed as a memory address, so in those cases the diagnostic does not
show which value differed; read from the outputs above. The refusal
itself, exit 2 with no result, is not in question here, and what the
diagnostic should say instead is not decided.

Not measured for this entry: go.work's `toolchain` directive, `impact` and
`who`, other inputs the context is resolved from (vendor directory
presence, `GOENV`), and the races under `exclude`.
Relayed, not measured here: the first semantic review of this entry
(2026-11-30, semantic-reviewer adapter, model Opus 5.5) ran a `-modfile`
loop that alternated `alt.mod`'s `go` directive between `1.23` and `1.24`,
not a line of spaces as above, and in one run both contexts showed
`DeclaredGo:1.24` while `ModFile` differed. The second semantic review
(2026-11-30, same adapter and model) read that loop from the first
review's script and ran it again: five of eight runs exited 2, and in two
of them both contexts showed the same `DeclaredGo` (in one of those two
runs `1.24` in both contexts, in the other run `1.23` in both), while
`ModFile` differed. The first review read this
as the digest and the declared directive of one load being taken from
different contents of the file. Outside the owner's brief; not filed here.

Open, and not repaired: no production path, diagnostic or test was changed
for it.

**Repaired, 2026-12-01, on `candidate/d67-d68`, in `9b073fa`
(`9b073fa6bc5b9ec76d4c24f6bdbb7dcab07bc726`).** Classified
implementation-only: the refusal, exit 2 with nothing on standard output,
is kept, since a result carries one effective build context (§2.2, §7.6),
and only its diagnostic changed. Where the two contexts differ,
`runtimeSurface` now returns `contextChanged`
(`internal/collect/reported.go:167-169` at `9b073fa`), whose message,
built in `contextChanged`
(`internal/collect/contextchange.go:20-26` at `9b073fa`), says that the
context was resolved twice and the two differ, names each differing field
by its JSON name in `buildctx.Context`, which is not always the document's
(corrected below), with its value in each load, a `-modfile` or an
`-overlay` by relative path and digest, and says that a file it is resolved
from changed between the two loads. The comparison itself is unchanged,
and so is the code that records the build context.

Measured on 2026-12-01, darwin/arm64, go1.27.1, offline, `GOTOOLCHAIN=local`,
on the module above, with binaries built from `4b07e5e` and from `9b073fa`.
In place of a background loop, a `go` placed first on `PATH` runs the real
one and, once the first `go list` carrying `-test` has returned, copies the
file's next content over it, so each change falls between the two loads on
every run. At `4b07e5e`, each of the five routes above (go.mod's `go`
`1.24` to `1.23`, its `toolchain` `go1.24.2` to `go1.24.1`, the overlay
gaining a trailing space, `alt.mod` gaining a line of one space, go.work's
`go` `1.24` to `1.25`) exits 2 with the old message. At `9b073fa` each
exits 2 with nothing on standard output, for example:

```text
$ <abs>/depmag surface --tests=only .
exit=2
depmag: the build context was resolved twice, for the load with tests and for the load without them that --tests=only also takes, and the two differ: declared_go is "1.24" with tests and "1.23" without. A file it is resolved from, such as go.mod, go.work, an -overlay or a -modfile, changed between the two loads, and one result cannot carry two contexts, so there is no result
$ GOFLAGS=-overlay=ov.json <abs>/depmag surface --tests=only .
exit=2
depmag: the build context was resolved twice, for the load with tests and for the load without them that --tests=only also takes, and the two differ: overlay is {"rel_path":"ov.json","digest":"42c335fd977ea3fb4014e7a7a4c027fe483473bb3baf614cb2cc2af53539cc68"} with tests and {"rel_path":"ov.json","digest":"75980866fe7d4374ed87fa476522a5e18ef2c25629b48d5af69e162236271dfd"} without. A file it is resolved from, such as go.mod, go.work, an -overlay or a -modfile, changed between the two loads, and one result cannot carry two contexts, so there is no result
```

The nearest counterexamples are unchanged at both commits: the go.mod and
overlay changes under `--tests=include`, and a `--tests=only` run with no
file changed, exit 0.

The tests are in `internal/collect/contextchange_test.go`, with the same
`go` on `PATH`. `TestAContextChangedBetweenTheTwoLoadsIsNotAnInternalInvariant`
runs `Collect` under `--tests=only` on each of the five routes and requires
the refusal, without "internal invariant", "not a user error", `0x` or the
tree's absolute path, naming the field and both values. Run five times
against `4b07e5e`'s code, all 25 of its subtests failed; at `9b073fa` they
pass. `TestAContextChangeUnderIncludeAndNoChangeUnderOnlyAreAnswered`, the
control, requires `--tests=include` with go.mod changed after its load, and
`--tests=only` with nothing changed, to answer; it passed five of five
against `4b07e5e`'s code and passes at `9b073fa`. Both ran on go1.27.1,
darwin/arm64, only.

Not changed: the race the first semantic review read, a load's digest and
declared directive taken from different contents of one file, relayed
above, which is outside this repair.

**Corrected, 2026-12-01, in `f1a3bf4`
(`f1a3bf45cdcd76ccc28b216852c5e88f710ecd39`),** on two findings that the
code review and the semantic review of `201e371` (2026-12-01,
code-reviewer and semantic-reviewer adapters, model Opus) each made,
relayed and then measured here. First, at `9b073fa` the field list came
from `buildctx.Context`'s JSON encoding, ten of whose twelve names are the
document's, and two not (corrected below): a Go environment file changed from empty to `CGO_ENABLED=0`
between the loads printed `cgo_enabled is true with tests and false
without`, where the document's key is `cgo`. Second, that encoding drops an
empty tag list, while the comparison, `reflect.DeepEqual`, tells one apart
from no tags: the same file changed to `GOFLAGS=-tags=,` was refused with
the list empty, "and the two differ: . A file it is resolved from".
`contextDifferences` now compares each field with `reflect.DeepEqual`, as
the refusal does, so a refused pair always has a field named, and names it
by its Go name. It writes a nil list as `unset` and an empty one as `[]`,
and a file whose path was withheld as having no path, "outside the analysis
root", which is untrue for a file inside it (corrected below). The message's last
sentence now says the refusal happens when an input it is resolved from,
the Go environment file named among them, changes while DepMag runs,
rather than stating that one changed. Measured as above, with a Go
environment file named by `GOENV`, on binaries built from `201e371` and
from `f1a3bf4`: at `201e371` the two routes print the messages quoted in
this paragraph; at `f1a3bf4` each exits 2 with nothing on standard output
and names `Tags is unset with tests and [] without` and `CGOEnabled is true
with tests and false without`. The five routes above still exit 2 at
`f1a3bf4`, naming `DeclaredGo`, `DeclaredToolchain`, `Overlay`, `ModFile`
and `DeclaredGo`, and the counterexamples, the CGO change among them under
`--tests=include`, exit 0. `TestContextDifferencesNamesWhatTheRefusalComparedUnequal`,
in the same test file, requires both of those field lists, an
`EffectiveToolchain` and an outside-root `Overlay`, and every field of
`buildctx.Context` changed alone to be named alone; run against
`201e371`'s code it fails on each of them, and at `f1a3bf4` it passes.

The statements above that the defect is Open and not repaired, and that
what the diagnostic should say is not decided, are left as written, as in
D61. The wording was written by this repair's implementer; the owner ruled
on parts of it on 2026-12-01, below.

**Ruled and repaired, 2026-12-01, in `c404980`
(`c404980fa2bdd638b2c46f0c33b847c0fdefc448`),** on the owner's rulings of
that day for this repair round. The review of `b7dc4a9` (2026-12-01,
code-reviewer adapter, model Opus) found that a path withheld because a
`..` in its spelling crosses a symbolic link, for a file that can be inside
the analysis root (`!sameFile(read, spelled)`,
`internal/buildctx/buildctx.go:573` at `b7dc4a9`), was written as "no path,
outside the analysis root". The owner ruled that the message say only that
no path was recorded, that the comment on that branch be corrected in the
same edit, and that the message name each differing input as the document
names it in `effective_context`, not by Go field names. `contextValue` now
writes a withheld path as "no path recorded"
(`internal/collect/contextchange.go:56` at `c404980`), and the comment
reads "Outside the root, or a `..` crossing a link"
(`internal/buildctx/buildctx.go:574` at `c404980`). Each field of
`buildctx.Context` carries a `doc` tag naming its `effective_context` key,
as in `doc:"cgo"` (`internal/buildctx/buildctx.go:51` at `c404980`) and
`doc:"toolchain"` (`internal/buildctx/buildctx.go:66` at `c404980`), which
`contextDifferences` reads with `Tag.Get`
(`internal/collect/contextchange.go:44` at `c404980`).

Measured on 2026-12-01, darwin/arm64, go1.27.1, offline, with binaries built
from `b7dc4a9` and from the commit above, by the method above. An overlay
inside the root read through a link, `GOFLAGS=-overlay=ln/../ov.json` with
`ln` a link to `sub/inner` and the file `sub/ov.json`, and an overlay
outside the root, `-overlay=../ov.json`, each exit 2 with nothing on
standard output at both commits. At `b7dc4a9` each prints `Overlay is {path
no path, outside the analysis root, digest 42c335fd…}`; at `c404980` each
prints:

```text
depmag: the build context was resolved twice, for the load with tests and for the load without them that --tests=only also takes, and the two differ: overlay is {path no path recorded, digest 42c335fd977ea3fb4014e7a7a4c027fe483473bb3baf614cb2cc2af53539cc68} with tests and {path no path recorded, digest 75980866fe7d4374ed87fa476522a5e18ef2c25629b48d5af69e162236271dfd} without. That happens when an input it is resolved from, such as go.mod, go.work, an -overlay, a -modfile or the Go environment file, changes while DepMag runs; one result cannot carry two contexts, so there is no result
```

The routes above name `declared_go`, `declared_toolchain`, `modfile`,
`cgo` and `tags` at `c404980` where `b7dc4a9` named `DeclaredGo`,
`DeclaredToolchain`, `ModFile`, `CGOEnabled` and `Tags`. Under
`--tests=include` both overlays, and `--tests=only` with nothing changed,
exit 0.

The tests: `TestAContextChangedBetweenTheTwoLoadsIsNotAnInternalInvariant`
adds the two overlay cases and refuses "outside" in any refusal;
`TestContextDifferencesNamesWhatTheRefusalComparedUnequal` requires the
document's names; and `TestContextDocTagsAreTheDocumentsKeys`, in
`internal/report/contextdocnames_test.go`, requires each field, changed
alone, to change exactly the `effective_context` key its tag names, and
every key to be some field's tag. Run five times against `b7dc4a9`'s code,
the first fails on each of its seven routes, and the other two fail, every
time; the control passes five of five there. All pass at `c404980`.

By the same rulings the record states only what is true: of the twelve
names in `buildctx.Context`'s JSON encoding, ten are the document's keys,
and two, `cgo_enabled` and `effective_toolchain`, are not (the document's
`cgo` and `toolchain`), read from the fields `GOOS` to `EffectiveToolchain`
(`internal/buildctx/buildctx.go:49-66` at `b7dc4a9`) against `contextDoc`
(`internal/report/document.go:98-111` at `b7dc4a9`); that encoding also omits an empty tag list, an empty declared
directive and an absent file, where the document writes `[]` or `null`.
The paragraph above is corrected to say so.

### D37 — Seven §11 rows were filed as overtaken, contradicted, wrong or duplicated as written

Filed by the owner's rulings of 2026-09-26 as specification defects and
observations for the owner. No wording is proposed here; no row is edited
from a candidate, and the registry records each row's status beside it.

**Three rows applied at `47610fe`, the remaining items disposed of later,
the entry moved to Fixed on 2026-11-30.** The owner's specification
commit `47610fe` repaired the file-argument, stdlib-only and backslash rows,
the first two bullets below. Those two bullets are rewritten in the past
tense, rather than given an applied note, because each quoted and cited row
text that the commit deleted: a note beside them would leave sentences that
state, in the present tense, what §11 no longer says. The local-to-first-party
row and the two observations were untouched by that commit. A later owner
specification commit corrected the local-to-first-party row's invariant and recorded the
owner's ruling that both keys of each pair stay. The owner rules that it
disposes of D37's remaining items. The entry was moved to **Fixed** on the
owner's decision of 2026-11-30, as this file's opening requires. The commits
that fixed it are the owner's specification commits `47610fe`
(`47610fe1f2f9ed36b13f78334dc11048e828d706`) and, for the
local-to-first-party row and the two observations, `0393107`
(`03931079cdeb3343fa703ca3734d6d223cf020a0`). No test pins the fix: the
defects were in §11's wording, and the fixes are specification text. Each row stays
registered by its first cell in `internal/docs/matrix_test.go`, which
`TestFixtureMatrixIsRegistered` holds to §11's rows.

- **Overtaken by §6.1's grammar. Applied at `47610fe`.** In §11 the
  file-argument row and the stdlib-only row described invocations that exit 2
  as unknown commands, `depmag ./cmd/depmag/main.go` and `depmag fmt`, and the
  second carried its own gate, "until §6.1 lands", which had passed; all three
  quotations are of the row text before `47610fe`. That commit gave both
  invocations their `surface` command and dropped the gate
  (`spec/depmag_spec.md:3197`, `:3200`). Neither is on the gap list as
  unmappable as written. The file-argument row stays on it, its remaining
  shortfall in the registry's gap reason; gap batch 3 registered the
  stdlib-only row at `321da48`. The record's note, written on 2026-10-04:
  gap batch 6 registered the file-argument row at `225344d`, and neither row
  is on the gap list now.
- **A premise that did not hold of the code. Applied at `47610fe`.** §11's
  backslash row said "stage 1 does not see these and is not required to", a
  quotation of the row text before `47610fe`, which replaced it: stage 1 "is
  permitted to miss these", and stage 2 must refuse each as a reserved name
  "whether or not stage 1 refused it first" (`spec/depmag_spec.md:3189`).
  Measured at `aeec316` by a probe calling
  `rejectPatterns`: stage 1 refuses `all\`, `x\..\all` and `std\` as reserved
  names, because `cleanPattern` rewrites backslashes before it cleans. The
  comment in `anchored` (`internal/collect/target.go`) says that `all\` and
  `x\..\...` pass stage 1; measured by the reviews of `ad7671a`, stage 1
  refuses both, the second as unanchored. The file's header comment, that
  `./...` on `versioned` reports one first-party and one external module, is
  stale too: measured by review at `ad7671a`, `versioned`'s own configuration
  makes its dependency first-party. Both comments are recorded here, not
  changed. The row stayed on the gap list, no longer as unmappable as
  written, until gap batch 3 registered it at `321da48`, asserting stage 2's
  class on the records `go list` reports.
- **An invariant wrong for its case. Applied by the owner's specification
  commit that rewrote this bullet.** §11's local-to-first-party row said
  "promoted modules leave external surface", a quotation of the row text
  before that commit, but a `local` module was never on that surface. The
  invariant the owner reads for it is the one the local-promotion
  quantification row states, "the external surface is unchanged"
  (`spec/depmag_spec.md:3178`). That commit replaced the clause with it and
  kept "assertion recorded": the row's last cell reads "the external surface
  is unchanged; assertion recorded" (`spec/depmag_spec.md:3129`).
- **Observations: two keys over one row. Both keys stay, by the owner's
  ruling.** In §11, the versioned-module
  assertion rows at `spec/depmag_spec.md:3105` and `:3131` are the same
  semantic row, reached from the ownership-assertion cluster and the
  configuration cluster; the local-promotion rows at
  `spec/depmag_spec.md:3129` and `:3178` are two keys over one fixture. One
  test may register both keys of each pair. The owner's ruling, relayed from
  the owner's brief of 2026-11-12: both rows of each pair stay, none merged or
  removed, and each key stays registered on its existing tests, so no first
  cell and no registry key changes. The commit that rewrote this bullet
  recorded the ruling.

### D55 — §2.2.2 says a toolchain difference "is reported as a warning", and nothing reports one

Filed as a specification observation for the owner, in D37's form: no
wording is proposed, and no line of the specification is edited from a
candidate. §2.2.2 says of the Go toolchain version: "A difference is
reported as a **warning** rather than a hard incompatibility, because most
minor upgrades do not change reachability — but it is never silently
ignored" (`spec/depmag_spec.md:326–328`), and §8.4 restates it for
`effective_context`, "where a toolchain difference is a warning, never
silently ignored but not a hard incompatibility" (`:2521–2523`). That
sentence describes behaviour the tool does not have. DepMag produces one
result and compares it with nothing, so no difference between two results'
toolchains is ever seen and no warning is issued; the one toolchain
difference a result shows is within itself: when the go.mod names a
toolchain other than the one that ran, the screen prints "declares
toolchain" (`internal/report/scope.go:51`) beside "analysed with" (`:53`),
which is not §2.2.2's difference. `buildctx.Context`'s comment carries the same sentence as
intent, "a difference is reported rather than treated as incompatible"
(`internal/buildctx/buildctx.go:47`). The owner's `3a00f9a` says of §2.2.2's
rule that it "stays where it is, to be applied by whoever holds two
results"; that leaves the rule in place and does not reach the sentence's
own description of a warning the tool issues. A `compare` command, given two
results, is where the warning would be implemented. Its other half, a prior
result to compare against, is §15's deferred "snapshots and snapshot
diffing" (`spec/depmag_spec.md:3763`), deferred "until the analyzer is
validated, and only on demonstrated demand" (`:3760`), so the warning waits
on a decision §15 has deferred. Found while closing §11's two comparability
rows, which the owner's `3a00f9a` reworded to what each result owes for the
same reason; neither row cites this sentence now, and what each result
records, `effective_toolchain` in the context and `toolchain` in the §8.4
document, is what the warning would read. Recorded and left.

Resolved by clarifying the specification; the account above is kept as
written. The owner ruled, as decision 4, that §2.2.2's toolchain rule
"binds whoever holds two results, not DepMag. DepMag records the toolchain honestly and compares nothing."
(`docs/implementation/FIRST-RELEASE-SCOPE.md:#`). §2.2.2 now assigns the
warning explicitly: "the warning is applied by whoever holds two results"
(`spec/depmag_spec.md:329`). The analyzer's part already holds: every
result records the toolchain that ran it, which §11's row "results from two
toolchain versions" pins through
`TestTheToolchainVersionIsRecordedInEveryResultInBothFormats`. The account
above is of the analyzer. Outside it, §14.6's reporting checker in
`internal/scopecheck`, which compares two completed documents, already
issues the warning, "the documents' toolchains differ"
(`internal/scopecheck/compare.go:222`), pinned by
`TestContextRuleFollowsComparability`. No comparison command is requested,
and the warning no longer waits on §15. The interpretation question is
closed.

**Moved to Fixed on the owner's decision of 2026-11-30.** The commit that
fixed it is the owner's specification commit `84af988`
(`84af988ef62922136489c78d929af986b89f92c4`), which assigns the warning to
whoever holds two results. No test pins that sentence. The tests named above
pin what it leaves to each side: the analyzer's record of the toolchain
(`internal/report`) and the checker's warning (`internal/scopecheck`).

### D61 — A layout a user can write is refused as "internal invariant violated (not a user error)"

Found by the semantic review of `e499870` (2026-10-29, semantic-reviewer
adapter, model Opus 5.5), as a residual risk outside D60. The session that
filed this entry did not reproduce it, contrary to this file's preamble.
Three reviews of `d2c7584` did. Every measurement below is a reviewer's,
relayed.

The reviewer's tree, `xtpath`, was read from the reviewer's scratch copy on
2026-10-29. Module `example.com/col` (go 1.24, vendor mode) requires
`corp.example/y` and `example.com/col/p_test` v1.0.0, both vendored and
both explicit in `vendor/modules.txt`:

```text
p/p.go                                    package p      func F()
p/x_test.go                               package p_test imports testing, example.com/col/p_test (as pt)
vendor/example.com/col/p_test/pt.go       package pt     imports corp.example/y
vendor/corp.example/y/y.go                package y
```

p's external test imports a vendored module whose path, `example.com/col/p_test`,
is also the underlying path of p's external test package. The vendored
package does not import `p`. The review's account, verbatim but for its
citation, respelled so that it is not read as one of this file's: "Both IDs then
have the underlying path `example.com/col/p_test`. The existing guard
(internal/collect/reported.go, line 199) refuses it with exit 2, at 4c63cc0 as
well, but labels it "internal invariant violated (not a user error)"
although a user can reach it; `go test` fails on that layout." Its commands
table gives go1.27.1 for that run, on darwin/arm64. That review recorded
neither the command, the target, the `--tests` mode nor the diagnostic's
full text.

The reviews of `d2c7584` (2026-10-29) supply them. All three used darwin/arm64
and binaries built from `4c63cc0`, `e499870` and `d2c7584`:

- the code review (code-reviewer adapter, Opus), on a copy of that
  reviewer's tree;
- the semantic review (semantic-reviewer adapter, Opus 5.5), on a copy of
  the same tree;
- the fixture review (fixture-reviewer adapter, Opus), on a tree written
  from this entry's text.

The fixture review names go1.27.1 as its toolchain; the other two name none
for these runs. All three report the same, for every binary alike:

- `surface --json --tests=exclude` exits 0, on `./p` and on `./...`.
- Under `include` and `only`, on both targets, it exits 2 with nothing on
  standard output and `depmag: internal invariant violated (not a user
  error): package path example.com/col/p_test belongs to both
  example.com/col/p_test and example.com/col`.
- `go list -pgo=off -deps -test ./p` exits 0. It lists `example.com/col/p_test`
  (package `pt`, module `example.com/col/p_test`) and `example.com/col/p_test
  [example.com/col/p.test]` (package `p_test`, module `example.com/col`), with
  no ID listed twice: 133 records, by the fixture and semantic reviews.
- `go test -count=1 ./p` exits 1 on an import cycle, by the code and fixture
  reviews.

Source inspection at `d2c7584`, by the session filing this (no run): the
guard is in `reportingView`, `if m, ok := moduleOf[path]; ok && m != p.Module {`,
then a refusal printing `"internal invariant violated (not a user error): package path %s belongs to both %s and %s"`
(`internal/collect/reported.go:197-199` at `d2c7584`). The format string is split across
lines 198 and 199. An external test package is listed only by a test-aware
load. This entry first gave both of these as inferences: which two modules
the packages belong to, and that `include` and `only` are affected. The
reviews above have since measured both.

The defect: the message says the condition is a programming error and not
the user's, and a layout a user writes reaches it. The refusal itself, exit
2 with no result, is not in question here, and what the diagnostic should
say instead is not decided.

The semantic review of `e499870` also wrote that "The same-module case,
with first-party nodes only, is aggregated". It named no check for that, and
marked as an inference only "that it affects no external set". In the
review of `d2c7584`, the same reviewer said that sentence was a reading of
the source and measured a same-module tree, `xtsame`, relayed:

- p's external test imports a first-party `example.com/col/p_test` that does
  not import `p`.
- The test load lists both IDs in module `example.com/col`, and the guard does
  not fire.
- `d2c7584` answers `include` and `only` with root `y`, REACH = LOST = {y},
  and `exclude` with no root.
- `go test` exits 1 (an import cycle) and `go vet` exits 0.
- That reviewer did not inspect how the reported counts aggregate the two IDs.

Open, and not repaired: no production path, diagnostic or test was changed
for it. It is separate from D60's disposition.

**Deferred, 2026-10-29.** The owner, through the brief of 2026-10-29 that
directed this record's correction (relayed), defers repair beyond the
current project-completion scope. The defect remains Open and unrepaired.
The deferral does not say the behaviour is correct, amends no
specification, and fixes nothing.

**Deferral superseded, 2026-11-23.** The first-release scope record
proposed carrying the deferral above into the release, and the owner
rejected that proposal: "Decision 7a, D61: investigate, decide and implement."
(`docs/implementation/FIRST-RELEASE-SCOPE.md:#`). The work investigates, the
owner decides, and the accepted answer is implemented. The decision also reads
"Neither analysis nor refusal of the layout is presumed, and the work is not
limited to the diagnostic." (`docs/implementation/FIRST-RELEASE-SCOPE.md:#`),
which supersedes this entry's earlier statement that the refusal is not in
question here. The paragraphs above are left as written. The defect remains
Open and unrepaired.

**Reproduced, 2026-11-23,** by the investigation decision 7a directs. The
measurements in this and the following paragraphs are that investigation's
own, not relayed; the statement above that every measurement below is a
reviewer's covers the text before this note. They were taken with a
binary built from `25235af` (`25235affe9124bae1184f0dd99db124733321101`) on
go1.27.1, darwin/arm64, every Go and DepMag command run with `GOPROXY=off`,
`GONOPROXY=none`, `GOSUMDB=off` and `GOTOOLCHAIN=local`. No other toolchain
and no Linux host was used: go1.26.3 and go1.26.8, the CI matrix's other two
toolchains, were not installed on the host that ran this, and none was
downloaded. `xtpath` was written from this entry's text;
`vendor/modules.txt` marks both modules `## explicit`, `pt.go` calls into
`y`, and `x_test.go` declares one test calling into `pt`. On it:

- `surface --json --tests=exclude` exits 0 on `./p` and on `./...`, with no
  root.
- Under `include` and `only`, on both targets, it exits 2 with nothing on
  standard output and the diagnostic relayed above, byte for byte.
- `go list -pgo=off -deps -test ./p` exits 0 with 133 records on go1.27.1,
  among them `example.com/col/p_test` (package `pt`, module
  `example.com/col/p_test`) and `example.com/col/p_test
  [example.com/col/p.test]` (package `p_test`, module `example.com/col`).
  Run with `-e` and a `-f` template testing them, no record carries `Error`,
  `DepsErrors` or `Incomplete`.
- `go test -count=1 ./p` exits 1: "could not import example.com/col/p_test
  (import "example.com/col/p_test" while compiling that package (import
  cycle))". `go vet ./p`, `go vet ./...` and `go build ./...` exit 0.

`xtsame`, built for this run as the relayed outline describes, module
`example.com/col` (go 1.24, vendor mode) requiring `corp.example/y` v1.0.0,
vendored and `## explicit`:

```text
p/p.go                        package p      func F()
p/x_test.go                   package p_test imports testing, example.com/col/p_test (as pt)
p_test/pt.go                  package pt     imports corp.example/y
vendor/corp.example/y/y.go    package y
```

On it, with the same binary, toolchain and settings:

- `surface --json` exits 0 under all three modes on `./p` and on `./...`,
  with `ownership_complete` true.
- `exclude` on `./p` reports no root. `exclude` on `./...`, which also
  matches `p_test`, reports root `corp.example/y` with REACH = LOST = {y}.
  The relayed account above gives `exclude` "with no root" and names no
  target; it agrees with `./p` and not with `./...`.
- `include` on both targets and `only` on `./p` report root `corp.example/y`
  with REACH = LOST = {y} and nothing retained. `only` on `./...` lists that
  root with every set empty.
- `go list -pgo=off -deps -test ./p` exits 0 and lists `example.com/col/p_test`
  (package `pt`) and `example.com/col/p_test [example.com/col/p.test]`
  (package `p_test`), both in module `example.com/col`; with `-e` and a `-f`
  template testing them, no record carries `Error`, `DepsErrors` or
  `Incomplete`.
- `go test -count=1 ./p` exits 1 with the same import-cycle message as on
  `xtpath`. `go vet ./p`, `go vet ./...` and `go build ./...` exit 0.

How the two IDs are reported on `xtsame`, at `25235af` on go1.27.1:

- In every `include` and `only` document, `surface.packages`, which is at
  variant identity, lists both IDs as separate entries with the one path
  `example.com/col/p_test`: 133 entries over 132 distinct paths.
- Under `include` and `only`, `matched_packages` lists
  `example.com/col/p_test [example.com/col/p.test]` on both targets, and
  `example.com/col/p_test` as well on `./...`.
- Neither ID is external, so neither is in a root's sets, the external
  package and module figures or the ownerless count. The screen gives 1
  external package and 1 external module under `include`, and "stdlib
  packages loaded: 128", the number of distinct standard-library paths in
  `surface.packages`.
- Source inspection, no run: the path-merged figures that would count the
  shared path once, `Result.Counts`' `Packages` and `ModulePackages`, are
  printed only by `report.Summary`, which no command calls. No output of the
  runs above shows a figure in which the two IDs could be counted together.

A third tree, `xttrans`, was built in the same run: `xtsame` with a
first-party `q/q.go` (package `q`, importing `example.com/col/p_test` as
`pt`) and with `p/x_test.go` importing `example.com/col/q` instead of
`example.com/col/p_test`. On it, with the same binary, toolchain and
settings:

- `surface --json` exits 0 under all three modes on `./p` and on `./...`,
  with `ownership_complete` true, and the roots are as on `xtsame`: none
  under `exclude` on `./p`, `corp.example/y` with every set empty under
  `only` on `./...`, and otherwise `corp.example/y` with REACH = LOST = {y}.
- `go list -pgo=off -deps -test ./p` exits 0 with 134 records on go1.27.1,
  `example.com/col/p_test` and `example.com/col/p_test
  [example.com/col/p.test]` both in module `example.com/col`; with `-e` and a
  `-f` template testing them, no record carries `Error`, `DepsErrors` or
  `Incomplete`. Its `include` and `only` documents list both IDs in
  `surface.packages`, 134 entries over 133 distinct paths.
- `go test -count=1 ./p` exits 1: "./q/q.go:5:6: internal compiler error:
  package "example.com/col/p_test" has name "p_test", but want "pt"". `go
  vet ./p`, `go vet ./...` and `go build ./...` exit 0.

Two layouts the Go command builds and tests reach the same IDs. The code
review of `c7c202d` (2026-11-23, code-reviewer adapter) found them; this
investigation reproduced both, with the same binary, toolchain and
settings. `xtbuild` is `xtpath` with `p/x_test.go` importing
`example.com/col/p` in place of the vendored module and calling `p.F`, and
a first-party `q/q.go` (package `q`) importing `example.com/col/p_test` as
`pt`:

- `go test -count=1 ./p` and `go test -count=1 ./...` exit 0, as do `go vet`
  on both and `go build ./...`. `go list -pgo=off -deps -test ./...` exits 0
  with 134 records on go1.27.1, among them `example.com/col/p_test`
  (package `pt`, module `example.com/col/p_test`) and `example.com/col/p_test
  [example.com/col/p.test]` (package `p_test`, module `example.com/col`);
  with `-e` and a `-f` template testing them, no record carries `Error`,
  `DepsErrors` or `Incomplete`.
- `surface --json` under `include` and `only` exits 2 on `./...` and on
  `./p ./q`, with nothing on standard output and the diagnostic `xtpath`
  gives, byte for byte.
- On `./p` alone it exits 0 under all three modes, with no root. Under
  `exclude` on `./...` and on `./p ./q` it exits 0 with root
  `example.com/col/p_test`, REACH = LOST = {`corp.example/y`,
  `example.com/col/p_test`}.

`xtsamebuild` is `xtsame` with the same `p/x_test.go` as `xtbuild`:

- `go test -count=1`, `go vet` on `./p` and on `./...`, and `go build ./...`
  exit 0. `go list -pgo=off -deps -test ./...` exits 0 with 133 records on
  go1.27.1, both IDs in module `example.com/col`; with `-e` and a `-f`
  template testing them, no record carries `Error`, `DepsErrors` or
  `Incomplete`.
- `surface --json` exits 0 under all three modes on `./p` and on `./...`,
  with `ownership_complete` true. `./p` gives no root in any mode. `./...`
  gives root `corp.example/y` with REACH = LOST = {y} under `exclude` and
  `include`, and with every set empty under `only`.

Three further trees, found by the semantic review of `9c3606c` (2026-11-23,
semantic-reviewer adapter, model Opus) and reproduced by this investigation
with the same binary, toolchain and settings, reach the other `p_test`
through p's internal test (`xtint3`, `xtintmod3`) or, in a workspace, through
`q` as in `xtbuild` (`xtws`). In `xtint3` and
`xtintmod3`, `p/x_test.go` is `package p_test` importing only `testing`, with
an empty test, and a new `p/p_internal_test.go`, `package p`, imports
`example.com/col/p_test` as `pt` and calls into it; `xtint3` is otherwise
`xtsame`, and `xtintmod3` otherwise `xtpath`.

- On both, `go list -pgo=off -deps -test ./p` exits 0 with 134 records on
  go1.27.1; with `-e` and a `-f` template testing them, no record carries
  `Error`, `DepsErrors` or `Incomplete`. `go test -count=1 ./p` exits 1:
  "internal compiler error: package "example.com/col/p_test" has name
  "p_test", but want "pt"". `go vet ./p` exits 0.
- On `xtint3`, `surface --json` on `./p` exits 0 under all three modes, with
  root `corp.example/y` and REACH = LOST = {y} under `include` and `only`.
- On `xtintmod3`, it exits 0 under `exclude` and exits 2 under `include` and
  `only`, with the diagnostic `xtpath` gives.

`xtws` is a workspace: `go.work` (go 1.24) uses `./a`, module
`example.com/col` (go 1.24), and `./b`, module `example.com/col/p_test`
(go 1.24), whose `pt.go`
(`package pt`) declares `G()`. In `a`, `p/p.go` is `package p`, `p/x_test.go`
is `xtbuild`'s and `q/q.go` is `package q` importing `example.com/col/p_test`
as `pt`.

- `go test -count=1 ./a/...` and `go vet ./a/...` exit 0. `go list -pgo=off
  -deps -test ./a/...` exits 0 with 133 records on go1.27.1, among them
  `example.com/col/p_test` (package `pt`, module `example.com/col/p_test`)
  and `example.com/col/p_test [example.com/col/p.test]` (package `p_test`,
  module `example.com/col`); with `-e` and a `-f` template testing them, no
  record carries `Error`, `DepsErrors` or `Incomplete`.
- `surface --json --tests=exclude ./a/...` exits 0 with no root, classifying
  `example.com/col/p_test` as `local`, decided by `workspace-member`. Under
  `include` and `only` it exits 2 with the diagnostic `xtpath` gives.

The guard is also reached on the generated test main's path, `p.test`, on
which no tree above places a second package. Found by the semantic re-check of `21f2304` (2026-11-23,
semantic-reviewer adapter, model Opus) and reproduced by this investigation
with the same binary, toolchain and settings. `xtmainq` is module
`example.com/col` (go 1.24, vendor mode) requiring `example.com/col/p.test`
v1.0.0, vendored and `## explicit`:

```text
p/p.go                                 package p      func F()
p/p_test.go                            package p      imports testing; one test
q/q.go                                 package q      func Q()
q/q_internal_test.go                   package q      imports testing; one test
q/x_test.go                            package q_test imports testing, example.com/col/p.test (as m)
vendor/example.com/col/p.test/m.go     package m      imports example.com/col/q
```

- `go list -pgo=off -deps -test ./...` exits 0 with 136 records on go1.27.1,
  among them `example.com/col/p.test` (package `main`, module
  `example.com/col`) and `example.com/col/p.test [example.com/col/q.test]`
  (package `m`, module `example.com/col/p.test`); with `-e` and a `-f`
  template testing them, no record carries `Error`, `DepsErrors` or
  `Incomplete`. `go test -count=1 ./...` and `go vet ./...` exit 0.
- `surface --json` under `include` and `only` on `./...` exits 2 with
  nothing on standard output and `depmag: internal invariant violated (not a
  user error): package path example.com/col/p.test belongs to both
  example.com/col and example.com/col/p.test`. Under `exclude` it exits 0.
  On `./p` alone and on `./q` alone it exits 0 in all three modes.

`xtmainws` is the same packages as a workspace: `go.work` (go 1.24) uses `./a`,
module `example.com/col` (go 1.24), holding `p` and `q`, and `./b`, module
`example.com/col/p.test` (go 1.24), holding `m.go`. On `./a/...`, `go list
-pgo=off -deps -test` (136 records on go1.27.1, none flagged), `go test
-count=1` and `go vet` exit 0, and `surface --json` exits 0 under `exclude`
and 2 under `include` and `only`, with the `xtmainq` diagnostic.

`xtmainv` is `xtmainq`'s go.mod and `vendor/modules.txt` with `p/p.go`, an
internal `p/p_internal_test.go` (`package p`, one test), `p/x_test.go`
(`package p_test`, importing `example.com/col/p.test` as `m`) and the vendored
`m.go` importing `example.com/col/p`:

- `go list -pgo=off -deps -test ./p` exits 0 with 133 records on go1.27.1,
  none flagged with `-e`, among them `example.com/col/p.test` (package `main`,
  module `example.com/col`) and `example.com/col/p.test
  [example.com/col/p.test]` (package `m`, module `example.com/col/p.test`).
- `go test -count=1 ./p` exits 1: "link: fingerprint mismatch:
  example.com/col/p.test has …". `go vet ./p` exits 0.
- `surface --json` on `./p` exits 0 under `exclude` and 2 under `include` and
  `only`, with the `xtmainq` diagnostic.

Four further measurements by this investigation, with the same binary,
toolchain and settings, on trees that do not reach the guard and on `who`:

- `xtint4` is `xtint3` with `p_test/pt.go` declaring `package p_test` in
  place of `package pt`. `go list -pgo=off -deps -test ./p` exits 0 with 134
  records on go1.27.1, none flagged with `-e`, among them
  `example.com/col/p_test` (package `p_test`) and `example.com/col/p_test
  [example.com/col/p.test]` (package `p_test`), both in module
  `example.com/col`. `go test -count=1 ./p` exits 1: "link: fingerprint
  mismatch: example.com/col/p_test has …". `go vet ./p` exits 0.
  `surface --json` on `./p` exits 0 in all three modes, with root
  `corp.example/y` and REACH = LOST = {y} under `include` and `only`.
- `xtintnox` is `xtint3` without `p/x_test.go`. `go list -pgo=off -deps
  -test ./p` exits 0 with 133 records on go1.27.1, none flagged, and lists
  `example.com/col/p_test` (package `pt`) and no external test package.
  `go test -count=1 ./p` and `go vet ./p` exit 0. `surface --json` on `./p`
  exits 0 in all three modes, with root `corp.example/y` and REACH = LOST =
  {y} under `include` and `only`.
- `xterr` is `xtsamebuild` with the directory `p_test` renamed `ptest` and
  `p/x_test.go` (`package p_test`) importing `example.com/col/ptest` as `pt`
  and calling the undeclared `pt.Undefined()`. `go list -pgo=off -deps -test
  ./p` exits 0 with 133 records on go1.27.1, none flagged; no two records
  share a path. `go test -count=1 ./p` exits 1: "p/x_test.go:9:31:
  undefined: pt.Undefined"; `go vet ./p` exits 1. That position depends on
  line 9 of `p/x_test.go` being `func TestF(t *testing.T) { pt.Undefined() }`,
  column 31 being `Undefined`, after the package clause, a blank line, a
  parenthesised import of `testing` and, after a blank line within it, of
  `example.com/col/ptest` as `pt`, and a blank line. `surface --json` on `./p`
  exits 0 in all three modes, with root `corp.example/y` and REACH = LOST =
  {y} under `include` and `only`.
- On `xtbuild`, `who --json --tests=include ./p example.com/col/p_test` exits
  0 with `answer` `not_third_party` and one reading, `{"kind": "package",
  "module": "example.com/col"}`: the load from `./p` holds p's external test
  package under that path and not the vendored package. What shows it is
  `go list -pgo=off -deps -test ./p`, which lists, under that path, only
  `example.com/col/p_test [example.com/col/p.test]` (package `p_test`,
  module `example.com/col`), while on `./...` it also lists
  `example.com/col/p_test` (package `pt`, module `example.com/col/p_test`),
  which only `q` imports. On `./...` the same command exits 2 with the
  diagnostic `xtpath` gives, and under `exclude` on `./p` it exits 2 with a
  diagnostic whose first line is `depmag: no package or module named
  example.com/col/p_test is reachable from ./p.`

**Ruled, 2026-11-24.** The owner adopted this ruling on 2026-11-24, relayed
through the brief that directed the repair, verbatim: "D61: Keep the
refusal, implementation-only, accepting that buildable layouts of this shape
stay refused when tests are included, as with D60. Keep analysing whatever go
list loads. The message says exit 2, "a layout DepMag's reporting cannot
represent", neither a user error nor an internal invariant, and doesn't claim
go test fails. B is dropped; re-keying is left for a later ADR." The ruling
accepts, explicitly, that layouts the Go command builds and tests stay
refused under `include` and `only`: among the trees above, `xtbuild`,
`xtws`, `xtmainq` and `xtmainws`. It changes no specification and no
Accepted ADR.

**Repaired, 2026-11-24, on `candidate/d61-repair`, in the commit that adds
this paragraph, `e976653` (`e976653bef32992848652fe26bed0213fe447cb9`),
since accepted on `main`.** Only this guard's
message changed: the refusal still exits 2 with nothing on standard output,
and no other guard was changed. The message now says that DepMag "reports
packages by path and cannot represent one path in two modules"
(`internal/collect/reported.go:222`), and that for a package p's tests the
Go command generates the paths `p_test` and `p.test`, which another package
of that name can share. Measured on `xtpath` with a binary built from the
candidate, `surface --json --tests=include ./p` prints this whole standard
error, the modules in this order:

```text
depmag: package path example.com/col/p_test belongs to both example.com/col/p_test and example.com/col. DepMag reports packages by path and cannot represent one path in two modules, so this is a layout DepMag's reporting cannot represent, and there is no result. For the tests of a package p the Go command generates packages with the paths "p_test" and "p.test", and another package whose import path is p_test or p.test, from a directory or a module of that name, can have the same path
```

The tests are in `cmd/depmag/sharedpath_test.go`, on trees under
`cmd/depmag/testdata/d61/` written from this entry's text. `xtmainq`'s
vendored `m.go` is written by the test into its copy of the tree: the
repository's `.gitignore` ignores every path component ending in `.test`, so
`git add` leaves `vendor/example.com/col/p.test/` out of a commit unless
forced, and the first commit of this repair lacked it. Each refusal
requires exit 2, nothing on standard output and that standard error exactly,
with the two modules in either order:

- `TestAPathInTwoModulesIsRefusedAsUnrepresentable`: `surface --json` on
  `xtpath`, under `include` and `only`, on `./p` and on `./...`; under
  `exclude` it exits 0, matching `example.com/col/p` alone.
- `TestImpactRefusesAPathInTwoModulesAsUnrepresentable`: `impact --json
  --tests=include ./... corp.example/y` on `xtpath`.
- `TestWhoRefusesAPathInTwoModulesAsUnrepresentable`: `who --json
  --tests=include ./... example.com/col/p_test` on `xtbuild`.
- `TestATestMainsPathInTwoModulesIsRefusedAsUnrepresentable`: `surface
  --json --tests=include ./...` on `xtmainq`, path `example.com/col/p.test`
  in `example.com/col` and `example.com/col/p.test`.
- `TestAPathTwicePresentInOneModuleIsAnswered`, the control for "Keep
  analysing whatever go list loads": `surface --json --tests=include ./p` on
  `xtsame` exits 0, matches `example.com/col/p_test
  [example.com/col/p.test]`, gives root `corp.example/y` with REACH = LOST =
  {y}, and carries the producer.

The four refusal tests fail with the candidate's guard replaced by
`d04c0c0`'s, which prints the old message; the control passes on both. They
were run on go1.27.1, darwin/arm64, only; go1.26.3 and go1.26.8 were not
installed.

Measured by this repair before changing the message, with a binary built
from `d04c0c0` on go1.27.1 and the settings above: on `xtpath`, `impact
--json` on `./p` and on `./...` exits 2 with the old message under `include`
and `only`, as the brief directing the repair relayed from the
investigation's reviews, and under `exclude` exits 2 with the first line
`depmag: corp.example/y is not a direct root of ./p.` (`./....` on
`./...`), the tree having no direct root then. The `go list` listings of
`xtbuild`, the first line of `who` under `exclude`, and `xterr`'s line 9
above were measured by this repair in the same way, `xterr` on a tree it
wrote from the entry's text; the wording above was corrected in the same
edit. That brief also relayed, from the same reviews, further trees that
pass `go test` and are refused, a route through a local-directory replace,
and a workspace with both modules first-party; this repair did not
reproduce them, and this record describes none of them.

The statements above that the defect is Open and unrepaired are left as
written. The entry stayed under *Open*, as D51 did, to avoid moving lines in
this enforced record, until the owner's decision of 2026-11-30 moved it to
*Fixed*. The commits that fixed it, `e976653` and `783a4c5`
(`783a4c5f3be35f188bb731e08961ebc537fa9980`), are ancestors of `main`,
checked on 2026-11-30 with `git merge-base --is-ancestor` against
`28f28c1`. The four refusal tests and the control above pin it.

### D1 — Absolute path reaches the canonical `target` field

**Fixed on `candidate/o8-code`, and recorded here by the owner's patch that
accepts ADR-0012,** and moved here from *Open* again. The repair round
after the owner's approval of ADR-0012 labels a `...` pattern into the
`vendor/` directory of a workspace member outside the analysis root as
ADR-0012 and §9.4 state, in vendor mode: `vendor:` and the pattern below
that directory where its path there, read lexically, does not lie at or
below the path of the module whose path sorts first among the modules of the
packages it matched, and that module's `module:` label otherwise, read from
the directory the pattern names as spelled; and it refuses one where a
vendor directory it lies in holds, at or below it, itself included, another
workspace member's root. Pinned by `cmd/depmag`'s
`TestOutsideTargetsAndTypedPathsFixture`, subtests `vendor01` to
`vendor56`, ADR-0012's cases V1 to V56, which replace run 25. The cases this
entry listed when it was reopened are among them, with the measurements in
ADR-0012, *Measurements of 2026-11-28*.

Also pinned, from ADR-0011's implementation, by `cmd/depmag`'s
`TestOutsideTargetsAndTypedPathsFixture`, ADR-0011's fixture, runs 1 to 22,
a run 23 that types one outside folder by its absolute and its relative path
in one invocation and asserts one `target_locations` object, and a run 24,
added by the reviews of `2e92658`, with two labels in one invocation,
ordered by label with each `at` line under its own. Run 25 is replaced by
ADR-0012's cases. Also pinned by `internal/collect`'s
`TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`, which holds run
13's unit half and ADR-0012's fixed-path cases. Run 13's end-to-end half is
skipped where no symbolic link crosses a top-level directory above the
test's temporary directory, as in every governed session. The paragraph
*The specification accepted ahead of the code (ADR-0011)*, below, is kept
as the record of the interval it describes.

Violates `spec/depmag_spec.md` §9.4 — *"`go list -json` emits machine-local
absolute paths … These must be stripped or normalized at the collection
boundary and must never reach canonical output."*

Re-measured at `61b0adc`, in the `candidate/step8-cleanup` linked worktree.
The stamp this entry previously carried named `6204c93` and "the repository
root", while the transcript beside it ran under a path in a predecessor tree;
rather than repair either by inference, the reproduction was taken again, and
the transcript and this paragraph now state only what that run showed. The
measurement was taken on the clean tree at `61b0adc`, before this candidate's
own edits; those edits add one test and otherwise change only comments and
documents, so no product behaviour differs between the measured tree and the
committed one.

```text
$ go build -o "$TMPDIR/depmag" ./cmd/depmag
$ "$TMPDIR/depmag" --json <abs>/internal/model
{
  "target": [
    "<abs>/internal/model"
  ],
  ...
```

(Absolute path redacted to `<abs>`, the convention this entry already uses
below for the `Match` measurement. In the run itself both occurrences were the
identical string, and that identity is the whole of what this reproduction
establishes - redaction makes the two lines identical *by construction*, so
without this note a reader cannot tell the echo from the redaction. The
`Match` measurement below needs no such note for a narrower reason: the
difference it exhibits, `/x/..` present on one side and absent on the other,
lies outside the redacted prefix, in the part redaction leaves intact.)

The pattern is echoed verbatim into the canonical output. §9.4 is about
`Dir`, `Root`, `GoMod` and `Replace.Dir` — the fields `go list` emits — and the
target field is a separate path into the same canonical document, which the
normalization at the collection boundary does not cover.

**Severity:** the canonical output is not machine-independent, so two runs of
the same analysis on different machines differ. Anything comparing canonical
documents across machines is affected.

**The reproduction above does not run from `candidate/step10-cli`'s step-10
commit onward, and neither does the route the severity is stated on.** §13.1
step 10 replaced the bare `depmag TARGET...` positional form with §6.1's
subcommand grammar and refused `--json` by name, so `depmag --json
<abs>/internal/model` is now an unknown-command error and produces no
canonical document at all. Machine-readable output returns at §13.1 step 16;
until then this transcript cannot be re-run as written. Nothing about the
defect changed: `Result.Target` is still populated verbatim from the patterns
at `internal/collect/collect.go`'s `Collect`, and §9.4 still requires
normalization at that boundary. Measured at the step-10 commit: `depmag
surface <abs>/internal/model` echoes the same absolute pattern into the human
`Target` block, because that block renders `Result.Target` and nothing else.
That is the SAME instance, not a second one - one field, populated once at the
collection boundary, now read by one sink instead of two - so a correct fix at
that boundary still closes it everywhere, and the human echo is not a separate
defect to file.

**Correction to the paragraph above, measured at `ac0a593` and repaired after
it.** "Read by one sink instead of two" was false of that commit. The `surface`
and `impact` screens read `Result.Target`; `cmd/depmag`'s `who` diagnostic read
`fs.Arg(0)`, the raw argument, at `cmd/depmag/main.go`'s dispatch. Measured on
`internal/collect/testdata/twotargets` at `ac0a593`: `who
"$PWD/x/../cmd/alpha" example.com/subject` echoed
`target:  <ABS>/x/../cmd/alpha`. Nothing in that output was wrong — `Collect`
copies `Options.Patterns` into `Target` verbatim, so the two strings coincide —
and no second D1 instance follows from it either, because §9.4's prohibition is
on *canonical* output and that echo is stderr at exit 2. What was false was the
claim about how many places read the value. `whoNotBuilt` now takes the
`*collect.Result`; `cmd/depmag`'s
`TestWhoEchoesTheCollectedTargetNotTheArgumentVector` fails on any form that
renders something narrower. The prior measurement above is left as it was
taken.

The severity sentence above is temporarily unobservable by its stated route
for the same reason: with no canonical output there is no document for "two
runs on different machines differ" to be observed on. The claim is unchanged
and its consequence is deferred, not withdrawn.

**Not in scope for ADR-0003.** That ADR neither creates nor widens this:
`matched_packages` carries import paths only, and `Match` reports absolute
patterns in *cleaned* form — measured, `<abs>/x/../cmd/...` yields
`Match=["<abs>/cmd/..."]` — so rule 5's comparison is unaffected either way.

#### The fix, ruled

**Accepted as drafted** by the owner, together with D25's ruling. §9.4's
normalization extends to `target`: each pattern that denotes a filesystem
location is rendered against the analysis root rather than the working
directory; a pattern that is not a filesystem path passes through unchanged.

**What this deliberately does not settle**, and what therefore depends on it:

- **Whether relative patterns are re-based at all.** This defect stands on
  §9.4's rule that machine-local absolute paths "must be stripped or normalized
  at the collection boundary and must never reach canonical output"
  (`spec/depmag_spec.md:2896`). A pattern such as `../sibling/...` carries
  nothing machine-local, so re-basing it is a separate question. The reason to
  re-base it is that `target` is part of a result's identity and a join between
  documents "needs their identities equal field for field"
  (`spec/depmag_spec.md:2517-2519`): measured at `221c48d`, the same analysis
  run from two member directories produces byte-identical output except the
  target line. Read strictly, §2.1's canonical form is "the canonical form the
  toolchain reports for it in `Match`" (`spec/depmag_spec.md:74-75`), and
  `Match` keeps the prefix — which cuts against re-basing.
- **Which spelling carries the rendering.** A second ruling, constrained by the
  same §2.1 sentence. The bare form is a different pattern from the prefixed
  one: measured, `depmag surface "sibling/..."` from a member directory reports
  that the target matches no package, while `../sibling/...` resolves.
  Validity constrains it too: the analysis root's own `<root>/...`, rendered
  bare, is `...`, which §2.1 rejects as an unanchored wildcard
  (`spec/depmag_spec.md:101`, "no literal anchor"). Measured at `cad2e9d`
  from the repository root: `depmag surface "$PWD/..."` exits 0, `depmag
  surface ...` exits 2 with "target is an unanchored wildcard: ...".
- **A target that legitimately resolves outside the analysis root.** Measured
  at `221c48d`: from a workspace member directory, `depmag surface ../above/...`
  exits 0 where `go.work` names a member above the analysis root. §4.6's answer
  for configurations — withhold the path, identify the thing another way — is
  unavailable, because §8.4 makes `target` part of result identity.

**Known collisions, if relative patterns are re-based.** `Result.Target` is not
only echoed: `internal/report/command.go:59` at `221c48d` (`r.Target...`) splices it into
runnable command lines the tool prints, and
`TestEveryPrintedCommandRunsAsPromised` (`cmd/depmag/printed_test.go:175`) runs
each printed command after `t.Chdir` and requires exit 0, with
`TestPrintedCommandsCoverEveryFixture` (`:525`) keeping that fixture list from
being pruned. Measured at `221c48d`: of the `printedTargets` fixtures, 15 sit
below a `go.work` and 12 of those print a command. `README.md:346` at `ec1654f` (`depmag
surface ./cmd/app`) names one such command in prose no test covers.
Normalization must run after resolution, since patterns are resolved with the
working directory as `Dir`. None of these collisions arises if the fix is scoped
to absolute patterns alone.

**Specification text, applied** as proposed on `candidate/ninefour-reword`
against `de3c880`, as a paragraph closing §9.4. It keeps all
three questions above open and names them. The ruling's words applied
literally — a filesystem pattern "is rendered against the analysis root rather
than the working directory" — would re-base a relative pattern and so settle
the first, so the proposal says only that a pattern which is re-based is
re-based to the analysis root, and that an absolute one never reaches
`target`. The text specifies behaviour that does not exist yet; this
entry stays open. Re-measured at `de3c880` with a binary built from it:
`depmag surface <abs>/internal/model` prints `<abs>/internal/model` under
`Target`, exit 0.

**The absolute half, implemented** on `candidate/d1-workspace`.
`renderTarget` (`internal/collect/target.go`) renders an absolute pattern
against the analysis root in the anchored `./`-prefixed form. That spelling was
the owner's ruling in the session that set this step, and §9.4 states it
since the apply that followed; before that apply §9.4 listed the spelling as
its second open question, and this entry recorded the ruling as
conversational. The root itself renders as `.`, because `./` cleans to `.` — the
§11 row, "`./` yields `Match=["."]` with the prefix dropped"
(`spec/depmag_spec.md:3198`). Relative and import-path patterns pass through
unchanged. Measured at `74d42d9` with a binary built from it: from the
repository root, `depmag surface <abs>/internal/model` prints
`./internal/model` under `Target`, exit 0; on
`internal/collect/testdata/twotargets`, `depmag surface "$PWD/..."` prints
`./...`, exit 0. Pinned by `TestAnAbsoluteTargetIsRenderedAgainstTheAnalysisRoot`
and `TestAnAbsoluteTargetReachesNoScreen`. This entry stays open on the two
questions §9.4 names.

**A relative pattern kept as typed leaves `target` non-portable.** It is
resolved against the working directory, so read from any other directory it
names different packages or none. Measured at `74d42d9` on
`internal/collect/testdata/workoutside`: from `app`, `depmag surface
../sib/...` records `../sib/...` and `depmag surface "$PWD/../sib/..."`
records `./sib/...`; from the root, `./sib/...` records `./sib/...` and
`../sib/...` exits 2. One analysis carries a different `target` by working
directory and spelling, and a `target` of `../sib/...` cannot be re-run or
compared without knowing where it was typed. That holds until the first
question is ruled. This candidate's tests assert no relative pattern's
recorded value, but tests already on `main` expect one as typed. Measured at
`b26d7be`, in a scratch export at a path with no symbolic link in it, whose
`Collect` joins every `.`, `..`, `./`- or `../`-prefixed pattern to
`Options.Dir` before `renderTarget`: `go test ./cmd/depmag/ ./internal/report/
./internal/collect/` fails `TestEveryPrintedCommandRunsAsPromised`,
`TestWhoAnswersANonExternalSubjectARootPathReaches`,
`TestWhoAnswersANonExternalSubjectEndToEnd`,
`TestWhoAnswersANonExternalSubjectWithoutANumber`,
`TestWhoAnswersAnAmbiguousNonExternalNameDirectly` and
`TestWhoMixedClassNamesThroughRun`, each typing its pattern from a workspace
member directory. (Under a symbolically linked export path five more fail —
`TestImpactNotARootSentenceIsAboutF0`, `TestImpactRedirectsAReachableNonRoot`,
`TestWhoNamesImpactForADirectRootSubject`,
`TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions` and
`TestWhoScreensTakeTheSpecsShapes` — because `Options.Dir` and the analysis
root then differ in spelling; that is the scratch patch's artifact, not
re-basing.)

**The first question, ruled** in the session that set step 16 part 2's
envelope round (MILESTONE-0012): a relative filesystem pattern is re-based to
the analysis root, from its canonical form in `Match`, which `go list` cleans
(`./dep/../cmd/app` and `./cmd/app` both report `./cmd/app`, go1.27.1).
Implemented on `candidate/json-envelope-surface` in `renderTarget`, pinned by
`TestTargetIsTheMatchFormRebasedToTheAnalysisRoot`. Of the six tests above,
four changed their expected target; `TestEveryPrintedCommandRunsAsPromised`
and `TestWhoMixedClassNamesThroughRun` pass unchanged, since printed commands
carry the typed pattern (D30). Re-basing narrows the other open question:
`../sib/...` from `workoutside/app` records `./sib/...`, and only a pattern
outside the root, `./../outsider/...`, still carries `..`. That question stays
open, and so does this entry until the owner applies §9.4's text.

**An absolute pattern outside the analysis root** keeps the prefix before its
`..`, and the one rule applies whatever lies there. Measured at `74d42d9`:
from `workoutside/app`, `depmag surface "$PWD/../../outsider/..."` records
`./../outsider/...`, exit 0; from a module `proj` beside a module cache
`modcache` in a scratch tree, `depmag surface "$GOMODCACHE/corp.example/dep@v1.0.0/p"`
records `./../modcache/corp.example/dep@v1.0.0/p`, exit 0. The second is a
module-cache location, which §9.4 excludes from canonical output, spelled
relative to this machine's layout. Both are the third question's case; the
rendering is what the one rule gives, not a ruling on it.

**Correction to "None of these collisions arises if the fix is scoped to
absolute patterns alone", above.** It is false; filed as D30, fixed at
`8e90175`.

**The specification accepted ahead of the code (ADR-0011).** The owner's
acceptance of ADR-0011 applies §9.4's answer to this entry's last question:
a target typed as a folder outside the analysis root is recorded by a label,
`module:`, its module path, `:` and its folder, or `std:` and its import path
for standard-library code, with its relative path written beside it in `target_locations` and on the screen, and no pattern is
refused for lying outside the analysis root. The code does not do this yet:
it still records the rendering, such as `./../outsider/...`, as the `target`
entry, and refuses a rendering that climbs to the filesystem root. Until the
next candidate lands the code and ADR-0011's fixture test, `main`'s
specification states behaviour its code does not have, and the §11 rows
the acceptance added stay on the registry's gap list, so the matrix is not
green and no corpus measurement is made. This entry stays open until then.

### D49 — The diagnostic sanitizer rewrites only the directory DepMag runs in

`Error.sanitize` (`internal/gotool`) replaces the Go command's working
directory, the directory DepMag runs in, and `$HOME`, and nothing else. A
path the Go command prints for any other directory reaches the diagnostic
whole, or as `~/…` under `$HOME`. D34 is the same function rewriting too much; this is it rewriting
too little.

Measured instances, all recorded where they arise: `-v`'s `# cd <abs>; git
…`, which names the version-control repository's root, wherever DepMag runs
other than there, when the version-control command fails (D43, measured by
the semantic review of `219a913`); `-x` and `-work`'s `WORK=<abs>/go-build…`
(D43), and under `-x` the version-control commands it runs, `cd <abs repo
root>` and `git status --porcelain`, whenever a main package is stamped,
even when git succeeds (the semantic review of `c0e1aee`); git's own stderr,
which `-v` passes on and which spells the repository by its resolved path,
`dubious ownership in repository at '/private<abs>'` (the code review of
`c0e1aee`); the Go command's
refusal of an overlay's replacement file, `stat
<abs>/nope.go`, when DepMag runs below the directory the overlay names (D26);
an absolute `-modfile` or `-overlay` given to the Go command from a
directory reached through a link, which its refusal echoes (D31);
`-buildvcs=true`'s `main package is in repository "<abs>"` (D43); the Go
command's `multiple VCS detected: git in "<abs>", and hg in "<abs>"`, on
`main` with no GOFLAGS (the semantic review of `7faea66`); and a
`-toolexec` wrapper that does not exist, `fork/exec <abs>: no such file or
directory`, which echoes the user's own GOFLAGS path (the code review of
`ac18e20`), as D31's does; and a failing `-toolexec` wrapper's own stderr,
which can carry the GOROOT tool path the Go command passed it, `<GOROOT>/pkg/tool/…/compile
-V=full` (the semantic review of `ac18e20`). Whether a
diagnostic may carry such a path at all is `PENDING-DECISIONS.md` O8.

The owner's ruling of 2026-10-05 dropped `-v`, `-x` and `-work` for this
limitation, against §9.3 (D43); it did not name `-buildvcs`, which the author
dropped on the same reasoning without a ruling. On the owner's ruling of
2026-10-07 (D43, which records its grounds and that it settles neither of
O8's questions), `-v`, `-x` and `-buildvcs` are passed through, and the
paths above are this entry's; `-work` is dropped, for its write into the
repository when GOTMPDIR (or, unset, TMPDIR) lies inside it, from
`ceea87f`, and `-toolexec`,
as outside the preservation rule, from `1aaf4d1` (D43), so `-toolexec`'s
two instances above are no longer reachable. A sanitizer that rewrote the
analysis root, the module and repository roots, the build directory and GOROOT would close
those the Go command finds; it would not close a path the user's own input
names, a `-toolexec` wrapper, an absolute `-modfile` or `-overlay` (D31), or
an overlay replacement outside the root, which are none of those places
(the semantic review of `c0e1aee`). It would also meet D34's question of
where a path ends. Not repaired here.

**ADR-0011, 2026-11-27.** Closed with no implementation, and moved here
from *Open*. Not a defect: an error message may show any path, whole or
rewritten, and nothing requires the sanitizer to rewrite more than it does
(ADR-0011, D2; §9.4). Whether a rewrite leaves a message true is D34's
question, not this entry's.

### D26 — A `GOFLAGS` overlay is resolved against the analysis root, and the failure prints an absolute path

Two defects on one path, found while verifying D25.

**The resolution mismatch.** The Go command resolves an `-overlay` named in
`GOFLAGS` against the working directory; `internal/buildctx/buildctx.go:284-290`
at `d18ff23` (`filepath.Join(root, p)`) joins it to the analysis root. In a workspace member
directory the two differ, so DepMag fails on an overlay the toolchain accepts.

**The leak.** The resulting diagnostic carries the absolute path unreplaced.
`sanitize` (`internal/gotool/gotool.go:110-124`) substitutes only the runner's
directory and `$HOME` (and, from the commit after `e20cf81`, DepMag's own
checksum overlay, D53, never the user's), and `buildctx.go:609` (`named in GOFLAGS`) does not
route through it at all.

Measured at `221c48d` on go1.27.1 darwin/arm64 with a binary built from that
commit, from a workspace member directory holding `ov.json`, the analysis root
being its parent:

```text
$ GOFLAGS=-overlay=ov.json depmag surface ./...
depmag: reading ov.json named in GOFLAGS: open
  /private/tmp/claude-501/d25/shapeC/ov.json: no such file or directory
$ GOFLAGS=-overlay=ov.json go list ./...
example.com/app                                        (exit 0)
```

**Which authority this violates, and which it does not.** The owner's ruling
naming D25 called this "a live §9.4 violation". It is live and it is measured,
but §9.4 is not the authority: that section governs canonical output — "These
must be stripped or normalized at the collection boundary and must never reach
canonical output" (`spec/depmag_spec.md:2896`) — and whether its clause that
the path of a `replace` target outside the analysis root "appears only in
diagnostics" (`spec/depmag_spec.md:2588` at `7d939d4`) permits a path in a diagnostic or
only limits one is open (`PENDING-DECISIONS.md` O8). This path is neither a
`go list -json` field nor canonical output. Read as covering all output,
`ADR-0001:215` at `7d939d4`, "An absolute path never appears in output, on any path,
success or failure", which is Accepted authority, does not hold on this path; how far that rule reaches is
O8's other question. The path is against the completion criterion that no machine-local path
enters output (`GOVERNANCE.md:#`, "no machine-local path or secret enters output or committed configuration"), read literally. Under the owner's reading of 2026-10-07 (D43), the criterion
excepts a filed or ruled path, and this one is filed; that reading settles
neither of O8's questions. Recorded this way because
the distinction decides the repair: a fix aimed at §9.4's collection boundary
would not touch this path.

**The guard cannot catch it.** `TestDiagnosticsCarryNoMachineLocalPath`
(`cmd/depmag/main_test.go:80`) needles the fixture directory, its
resolved form and `$HOME`. A path that is none of those is invisible to it by
construction, so the gap is the needle set, not a missing assertion.

**Severity:** read as covering all output (O8), ADR-0001:215 does not hold on
at least this path at `221c48d`, and the completion criterion is checked by a
test that cannot see the failure.

**The resolution half, fixed** in `c4a7491` on the owner's ruling of
2026-10-04, which folded it into the fix of D31 and D32 and left the leak
half here. Fixing D31 and D32 alone made the mismatch silent: the root's file
took effect where the Go command would use another or refuse. A relative
`-modfile` or `-overlay` now names a file in the directory the Go command
runs in, and is passed on as written; the recorded path is still relative to
the analysis root. Measured from `cmd/app` of D32's scratch module, with
binaries built from `037ebfb` (D31 and D32 fixed, this not) and from
`c4a7491`, under `GOFLAGS=-modfile=alt.mod`: with an `alt.mod` at the root
(`./depB`) and in `cmd/app` (`./depA`), `037ebfb` printed `modfile: alt.mod`
and `[replace -> ./depB]` where `go list` uses depA, and `c4a7491` prints
`modfile: cmd/app/alt.mod` and `[replace -> ./depA]`; with the root's only,
`037ebfb` exited 0 and `c4a7491` exits 2, as the Go command refuses it. With
`GOFLAGS=-overlay=ov.json` and `ov.json` only in `cmd/app`, the binary built
from `d18ff23` refused, `reading ov.json named in GOFLAGS: open <abs>/m/ov.json`,
and `c4a7491` prints `overlay: cmd/app/ov.json`. Pinned by
`TestRelativeGoflagsFilesResolveInTheWorkingDirectory`; its third case, the
root's copy only, also holds when the path is resolved against the root,
since the Go command is given the path as written either way.

**Still open: the leak.** The refusal's message is unchanged, and since
`c4a7491` more inputs reach it: a relative file absent from the working
directory is refused as `reading alt.mod named in GOFLAGS: open
<abs>/m/cmd/app/alt.mod: no such file or directory`, where the Go command
says `go: open alt.mod: no such file or directory` (the semantic review of
`76c61fe`). Applying an
overlay adds a path for it: the Go command names a missing replacement
file in an overlay by absolute path, and `sanitize` rewrites only the
directory it runs in. Measured with a binary built from the fix, on D31's copy
of `twotargets` with an overlay replacing `cmd/alpha/main.go` by a missing
`nope.go`; `<abs>` redacts the scratch directory. The overlay was not applied
before the fix, and that run exits 0.

```text
$ GOFLAGS=-overlay=miss.json depmag surface ./cmd/alpha
depmag: go list -deps -json ./cmd/alpha: stat ./nope.go: no such file or directory
$ cd cmd/alpha && GOFLAGS=-overlay=<abs>/tt/miss.json depmag surface .
depmag: go list -deps -json .: stat <abs>/tt/nope.go: no such file or directory
```

**ADR-0011, 2026-11-27.** Closed with no implementation, and moved here
from *Open*. The resolution half was fixed in `c4a7491` (above). The leak
half is not a defect: under the owner's ruling of 2026-11-25 ADR-0001's rule
reaches results and not error messages, and an error message may show any
path, whole or rewritten (ADR-0011, D2; §9.4). DepMag's refusal and the Go
command's load error above are error messages.
`TestDiagnosticsCarryNoMachineLocalPath` stays, as a pin of present
behaviour the ruling permits rather than requires (ADR-0011, *Required
fixtures*).

### D52 — Variants a main package's profile makes are counted as separate packages

Older than the candidate that fixed D31, and unchanged by it; measured by
the code review of `7faea66` with binaries built from `d18ff23` and from
`7faea66`. Where a target matches two or more packages and a main package
among them has a `default.pgo`, the Go command lists a variant of each
package that main package reaches, its ID suffixed `[<main package>]`.
`underlyingPaths` (`internal/collect/collect.go`) maps only test variants,
whose `ForTest` is set; a profile variant's is empty, so its bracketed ID
becomes its path and §10.3's merge keeps it apart. In a module requiring
`example.org/ext`, with `cmd/a` and `cmd/b` importing it and only `cmd/a`
holding `default.pgo`, `depmag surface ./...` reports `external packages: 2`
and `example.org/ext  REACH 2  LOST 2`, the `--json` document carrying
`"path": "example.org/ext [example.com/q/cmd/a]"`; `./cmd/a` alone reports
1. The membership is wrong, not only the count: on a copy of `sharedowner`
with a second main package importing `corp.example/a` and an empty
`cmd/app/default.pgo`, root
`corp.example/a`'s `lost_packages` holds `corp.example/s` and the variant
`corp.example/a [example.com/so/cmd/app]`, though `cmd/app` still reaches
`s` through `b`, so `LOST` should be `{corp.example/a}` (the semantic review
of `7faea66`, binaries from `d18ff23` and `7faea66`). On D43's module (its library importing `strings`), with both `default.pgo` files and only the standard library,
DepMag reports 120 standard-library packages where `go list -pgo=off` has 40.
Its answer must also decide `matched_packages`, which profile variants
enter (`[…, example.com/p/lib [example.com/p/cmd/a], …]` on D43's module,
the semantic review of `720f593`) and which §8 emits at variant identity,
exempt from §10.3's merge.
`-pgo=off` cannot help, being dropped (D43). §10.3 speaks only of test
variants; how a profile variant merges may be the owner's question.

The test load copies too, and on a single main package. With a profiled
main that has tests as the whole target, the runtime load is unchanged and
the test load lists the main's test-binary dependencies as copies suffixed
`[<main>.test]`, `ForTest` naming the main, in place of the plain records
(the semantic and fixture reviews of the D52 proposals, 2026-10-28). On
`dupb`, a profiled `cmd/m` alone, DepMag at `a8d84c2` reported no root under
`include` and `only` where `corp.example/y` is one, and `who` exited 2
(relayed from the same reviews).

**Fixed at `4c63cc0`.** Repaired at `de93f3d`
(`de93f3d1dadca1b60c43efe3ef273258fe5b310a`), the commit after `a8d84c2`;
closed when the owner adopted ADR-0006 at `4c63cc0`
(`4c63cc0d9682d04fbb03ae3f850052f584a111cc`). The entry at `9148ad7`
still read "Repaired in the commit after `a8d84c2`; not closed." and stood
under *Open*. That wording had become stale at the adoption at `4c63cc0`,
and this records correction replaces it and moves the entry to *Fixed*. On
2026-10-28 the
owner chose to load the graph with profile-guided optimization off, over
merging the copies (proposals for that, a `node` field and schema version 2,
were drafted and reviewed that day, never accepted, and are superseded).
`listDeps` passes `-pgo=off` as its own argument on every package load
(`"list", "-pgo=off", "-deps"`, `internal/gotool/gotool.go:426`): the
runtime load, the test load, both
loads of `--tests=only` and the per-pattern probe of an unresolved target.
`go env`, `go mod edit`, `go work edit` and `go list -m` take none. An
inherited `-pgo` is not passed on (D43); an entry containing a quote is
refused before that, as any is (D45). For `-pgo` alone this is an exception
to §16 principle 26, which the owner ruled on and which was proposed as
ADR-0006 with a spec amendment in an owner-only patch. The owner adopted
both at `4c63cc0`: ADR-0006 is Accepted, and principle 26 carries the
`-pgo` exception. This paragraph at `9148ad7` still said "D52 stays open
until that is accepted". That wording had become stale at the adoption, and
this records correction replaces it.

What pins it, each fixture committed without a profile and given an empty
`default.pgo` in a copy by the test: `pgovariant`, `pgoshared`, `pgostd`,
`pgotests`, `pgoreentry`, `pgotestre` (the single-main shape, and the one
where an inherited `-pgo=<file>` takes effect in the test load), `pgodup`
(`dupb`) and `pgowork` (a workspace).

- The Go command's own records, compared as records and not as bracketed
  IDs: with the profile, `-pgo=auto` changes both loads of every
  two-main target and the test load alone of a single main; under `-pgo=off`
  the profile changes nothing (`TestTheProfileChangesTheGoCommandsRecords`).
- DepMag's answers: the package records with the profile equal those
  without it, and the hand-worked rows, matched packages, envelope and
  genuine test variants hold in both, with §3.4's partition on every row
  (`TestAProfileChangesNoAnswer`); the whole `--json` document and the
  screen are equal with and without the profile, in every mode
  (`TestAProfileChangesNoDocument`, `cmd/depmag`).
- Transport, from the Go command's side, by a logging `go` that records each
  invocation's argument vector and environment losslessly: every package
  load of every route carries exactly one pgo argument, `-pgo=off`, before
  its patterns, and a GOFLAGS of DepMag's with no pgo entry, under eight
  inherited settings (`TestEveryPackageLoadRunsWithPgoOff`).
- Precedence: an inherited `-pgo=auto`, `-pgo=<file>`, or `-pgo=<file>` in a
  go env file changes no document (`TestAnInheritedPgoChangesNoDocument`).
- Order: an inherited `-pgo` entry containing a quote, single or double,
  exits 2 with no document and the quote refusal
  (`TestAnInheritedPgoContainingAQuoteIsRefused`).

Measured on go1.27.1 by applying each mutation to a copy of the candidate
and running these tests: each of no `-pgo=off`, `-pgo=off -pgo=auto`, an
inherited `-pgo` forwarded after `-pgo=off`, `-pgo` passed on in GOFLAGS,
`-pgo=off` in GOFLAGS instead of on the command line, `-pgo=off` on the
runtime load alone, on the test load alone, only with two or more patterns,
or on `go list -m` too, and `-pgo` entries stripped before the validation,
with or without a leading quote, fails at least one of them; the
unmutated copy passes.

Limits. Measured on darwin/arm64 only. A toolchain without `-pgo`, before
go1.20 by the Go release history (not measured), fails every package load,
so DepMag exits 2; there is no fallback. A result produced before this
repair with a profile present has the same §8.4 identity fields as one
produced after it and different `lost_packages` (measured on `pgoreentry`
with a build of the repair's prototype), and nothing in either document
tells them apart.

### D60 — Two package records with one ID are collapsed silently, and a root is lost

`go list -deps -test` can return two distinct package records with the same
`ImportPath`. DepMag keys records by that ID — `build` stores each one with
`pkgs[id] = pkg` (`internal/collect/collect.go:846`), into the map `pkgs`
made by `make(map[model.PackageID]*model.Package, len(raw))` (`:813`) — so
the later record replaces the earlier one, and nothing reports
it. Found by the fixture review of the D52 equivalence experiment (revision
3, 2026-10-27, fixture-reviewer adapter); the reproduction below is the
implementer's own, with binaries built from `a8d84c2` on go1.26.3, go1.26.8
and go1.27.1, darwin/arm64, no profile anywhere.

The fixture, module `example.com/col` (go 1.24, vendor mode), requiring
`corp.example/x` and `corp.example/y` v1.0.0, both vendored:

```text
p/p.go           package p        func F()
p/p_test.go      package p        imports testing
p/x_test.go      package p_test   imports testing, example.com/col/p_test (as pt)
p_test/p.go      package p_test   imports corp.example/y, example.com/col/p
q/q.go           package q        imports corp.example/x
corp.example/x   imports example.com/col/p_test
corp.example/y   imports nothing
```

`go list -deps -test -f '{{.ImportPath}}|{{.ForTest}}|{{.Name}}' ./p` exits 0
and lists two records `example.com/col/p_test [example.com/col/p.test]`, both
with `ForTest` `example.com/col/p` and package name `p_test`: `p`'s external
test package, and the test variant of the real package `example.com/col/p_test`,
rebuilt because it imports `p`. Counted by splitting the output on newlines
(127 records on go1.26.x, 134 on go1.27.1; one duplicated ID).

Taken as the distinct records Go returned, the external test package is a
clause-2 seed (§8), it imports the real package's variant, and that imports
`corp.example/y`, so under `--tests=include` the direct roots are `{y}` with
REACH `{y}`, LOST `{y}`, retained `∅`. Measured, `depmag surface --json
--tests=include ./p` and `--tests=only ./p` report no direct root at all, on
all three toolchains; under `--tests=exclude` no root is the correct answer
(`p` imports nothing). The surface the lost record leads to is simply absent.

The record that survives is the later one in `go list`'s output: here the
external test package (it imports the duplicated ID itself, and `testing`);
the real package's test variant, the one that imports `corp.example/y`, is
the record dropped. `ownership_complete` stays true, so nothing on the screen
or in the document shows that surface is missing. `go test -count=1 -run '^$'
./p` fails on all three toolchains, "could not import example.com/col/p_test
(import "example.com/col/p_test" while compiling that package (import
cycle))": the Go command lists this graph but cannot build it.

A buildable layout does it too, again without a profile. Found by the
semantic review of the D52 proposed graph model (2026-10-28, semantic-reviewer
adapter); reproduced by the implementer with binaries built from `a8d84c2` on
go1.26.3, go1.26.8 and go1.27.1. Module `example.com/dt` (go 1.24, vendor
mode, `corp.example/y` vendored):

```text
cmd/m/main.go         package main    func main()
cmd/m/m_test.go       package main    imports testing; an empty TestM
cmd/m.test/main.go    package main    imports corp.example/y
```

`go list -deps -test -f '{{.ImportPath}}|{{.ForTest}}|{{.Name}}' ./...` exits
0 and lists two records `example.com/dt/cmd/m.test`, both with `ForTest`
empty and package name `main`: the real package in `cmd/m.test`, and the test
main the Go command generates for `cmd/m`. `go test -count=1 ./...` and `go
vet ./...` both exit 0. `depmag surface --json --tests=exclude ./...` reports
root `corp.example/y` with REACH and LOST `{y}`, which is right; with
`--tests=include` and `--tests=only` it reports no direct root at all, with
`ownership_complete` true, where `y` {y}/{y}/∅ is the answer (under `only`,
`y` listed with zeroes, since the runtime load reaches it). The surviving
record is the later one, the generated test main: it imports `cmd/m
[cmd/m.test]`, `os`, `reflect`, `testing` and `testing/internal/testdeps`,
and the real package that imports `corp.example/y` is gone. This case
supersedes the earlier statement that every measured instance fails to build.
The semantic review also observed that `matched_packages` then lists that ID
for the generated binary's record (relayed; not re-checked here).

Further evidence, relayed and not a prerequisite for either case above: with
a profile, a test copy the Go command makes for a profiled main can take the
same ID as that main's external test package (fixtures `dupa`, `dupi`, `dupb`
of the fixture reviews of the D52 experiment's revisions 3 and 4), while the
absent arm of the same fixtures has one record; `go test` fails on those
graphs ("import cycle", or an internal compiler error). The fixture review of
revision 3 measured DepMag losing root `y` there under `--tests=include` and
`who corp.example/y` exiting 2, with binaries from `a8d84c2` and the
prototype alike.

Open at `4c63cc0`. No equivalence or path rule repairs it, since the collision happens
before any graph is built; a repair has to detect the duplicate when the
records are read. A D52 resolution proposed on 2026-10-28 included a
bounded refusal of a load holding two distinct records with one ID. That
proposal was never accepted and was superseded the same day by D52's
repair, package loads under `-pgo=off`, which adds no refusal and does not
touch this defect. Under it the profile instance above does not arise:
`go list -pgo=off -deps -test ./cmd/m` on `dupb` (committed as
`internal/collect/testdata/pgodup`, with the empty `default.pgo` written by
the test) lists `example.com/a/cmd/m_test [example.com/a/cmd/m.test]` once,
where `-pgo=auto` lists it twice
(`TestTheProfileChangesTheGoCommandsRecords`). The two profile-free cases
above are not changed by it: a build of the repair's prototype, whose
package-load change is the committed one, gave the same `--json` documents
as `a8d84c2` on both, in every mode, on go1.26.3, go1.26.8 and go1.27.1, no
root reported under `include` or `only`. Nothing detects them.

**Fixed at `9148ad7`.** Repaired in `e499870`, `d2c7584` and `9148ad7`
(`9148ad77dedd832b74c471774bc520f9b0e9af12`), the commit after `d2c7584`;
the owner accepted `9148ad7` onto `main`, with the repairs before it. The
entry at `9148ad7` still read "Repaired in `e499870`, `d2c7584` and the
commit after `d2c7584`; not closed." and stood under *Open*. That wording
had become stale with that acceptance, and this records correction replaces
it and moves the entry to *Fixed*. On
2026-10-28 the owner chose to refuse a load listing two different records
under one ID, exit 2 with no document, and to keep an equivalent repetition
once, accepting that some buildable layouts which received an answer now
receive a refusal. Neither record is kept, and `PackageID`, the graph, the
JSON and the schema are unchanged. The refusal is implementation-only work.
Its direct authority is §16 principle 26, "Graph-affecting inputs that
disagree are rejected, never resolved by a silent precedence rule"
(`spec/depmag_spec.md:3838-3839`), which is what keeping the later record
was; principle 7, "When ownership is uncertain, never resolve it in the
direction that hides code" (`:3793`), and principle 33, "Unknown is
preferable to a misleading value" (`:3859`), point the same way. §9's "A
failed load is not analysed" (`:2712`) does not prescribe it: that rule is
about a `go list` that exits non-zero, and a collision exits 0, so §9
supports the refusal only through its reason, that under-reported
third-party surface is a defect.

This record said at `e499870` that no authority text conflicts. That was
wrong in one respect. §4.3.1: "If any pattern of a multi-pattern target
matches no package, analysis fails with exit 2 and that pattern named in the
diagnostic" (`spec/depmag_spec.md:880-881`). At `e499870` a test-aware load holding a conflict
reported the conflict alone, and a pattern of the same target that matched
nothing went unnamed (the code, fixture and semantic reviews of `e499870`,
2026-10-29; measured again below). On 2026-10-29 the owner ruled that both
are reported, the pattern first, named as §4.3.1 names it, then the
conflict, exit 2 and no document, and that a conflict does not displace any
other target finding its records establish, each kept in its existing
order. `d2c7584` implements that ruling.

Baseline, measured again for this repair with a binary built from
`4c63cc0`, on go1.26.3, go1.26.8 and go1.27.1, darwin/arm64, no profile,
each tree vendored with `corp.example/y` (and `corp.example/x` in `cyd2`).
`dottest` is the `example.com/dt` layout above, `cyd2` the
`example.com/col` one with target `./p`. Two more, from the D52 sessions'
fixtures: `dotnoimp` is `dottest` with the import of `y` moved from
`cmd/m.test` to `cmd/m`, and `dotlib` (module `example.com/dl`) has
`lib` importing `y`, an in-package test, and a package `libtest` in
`lib.test` importing nothing. The raw records are
`go list -pgo=off -deps [-test] -json <target>`, decoded:

| Tree | Repeated ID, test load | Fields differing | `go test` / `go vet` | `4c63cc0`, `surface` under `include` and `only` |
|---|---|---|---|---|
| `dottest` | `example.com/dt/cmd/m.test` | `Imports` (`[corp.example/y]` against the test main's five), `ImportMap`, `Match`, `Dir` | 0 / 0 | no root, `ownership_complete` true |
| `cyd2` | `example.com/col/p_test [example.com/col/p.test]` | `Imports`, `ImportMap`, `DepOnly`, `Dir` | 1 (import cycle) / 0 | no root, `ownership_complete` true |
| `dotnoimp` | `example.com/dt/cmd/m.test` | `Imports` (none against five), `ImportMap`, `Match`, `Dir` | 0 / 0 | `y` {y}/{y}/∅; under `only` listed with zeroes |
| `dotlib` | `example.com/dl/lib.test` | `Name` (`libtest`, `main`), `Imports`, `ImportMap`, `Match`, `Dir` | 0 / 0 | the same as `dotnoimp` |

In each, `Name`, `ForTest`, `Standard` and `Module` are equal apart from
`dotlib`'s `Name`, so name and `ForTest` alone do not tell the records
apart. Each test load lists 126 records (127 for `cyd2`) on go1.26.x and
133 (134) on go1.27.1, one ID twice; each runtime load lists every ID
once. The later record survives in all four: the generated test main, or
`cyd2`'s external test package. Three outcomes are distinct here. In all
four a record is missing from the analysed graph. In `dottest` and `cyd2`
that loses a root, so the roots and memberships are wrong, while
`ownership_complete` stays true. `dotnoimp` and `dotlib` get the right rows
from an incomplete record list: the real package's record is gone, and
`packages` carries its ID with the test main's imports.
Hand-computed from the distinct records, `dottest`'s real `cmd/m.test` is
matched, in F0, and its edge to `y` is an entry edge, so `include` is root
`y` with REACH = LOST = {y}, retained ∅, and `only` lists `y` with zeroes,
the runtime load reaching it; `cyd2`'s external test package is a clause-2
seed importing the variant of `p_test`, which imports `y`, so `include`
and `only` are both `y` {y}/{y}/∅ (`./p`'s runtime load is `p` alone).
On `dottest` the other two commands already exited 2 with nothing on
standard output, the root having been lost. `who --tests=include ./...
corp.example/y` printed "no package or module named corp.example/y is
reachable from ./...". `impact --tests=include ./... corp.example/y`
printed "corp.example/y is not a direct root of ./...". Both did the same
under `only`, and with and without `--json` (measured again on 2026-10-29
with a binary built from `4c63cc0`, go1.27.1). `corp.example/y` is both a
module path and the import path of that module's one package, and `who`'s
diagnostic does not say which it looked for. Under `exclude` all four
answer correctly (`dottest`, `dotnoimp`, `dotlib`: `y` {y}/{y}/∅; `cyd2`: no
root).

The check. `listDeps` returns `decodePackages`
(`internal/gotool/gotool.go:436`), which every package load goes through:
the runtime and test-aware loads, both loads of `--tests=only` (the second
is a `--tests=exclude` collection) and the per-pattern probe. It runs as
the records are decoded, before the matched set, provenance, module
discovery or `build` read any record by its ID. `decodePackages`
(`:457`) keeps the first record for each ID and compares every later one
with it; `sameRecord` (`:518`) calls two records equivalent when every field
`RawPackage` decodes is equal: `Name`, `ForTest`, `Standard`, the `Module`
block (path, version, `Main`, Go version, directory, `GoMod` and
replacement, recursively), `Imports` in order, `ImportMap`, `Dir`, `Root`,
`DepOnly`, `Match`, `Error` (position, text and import stack) and
`DepsErrors`. An absent list or map equals an empty one; records are
compared decoded, so spacing and key order do not count. A field
`RawPackage` does not decode, `GoFiles` say, is not compared: DepMag reads
nothing from it. A conflict is `ConflictError` (`:491`), through the
ordinary error path to exit 2 with nothing on standard output. Its
diagnostic names the ID with `%q` and the first differing field in that
order, without any directory, for example: `the Go command listed two
different packages with the ID "example.com/dt/cmd/m.test": the first
imports "corp.example/y" and the second does not.` A difference of module
names the module paths, also with `%q`, and never a module's directory,
`go.mod` or replacement (`moduleDifference`, `:565`). Where the two
records' module paths differ, or one has no module, both are named
whatever field differs first (`withModulePaths`, `:581`), as the owner
ruled on 2026-10-29: in `dotmod`, below, the difference reads `the first is
package "mtest" and the second package "main", and the first belongs to
module "example.com/a/cmd/m.test" and the second to module "example.com/a"`.
Where the two module paths are equal, no module context is added beside a
difference found first in another field, however else the modules are
recorded. Where the module block is itself the first difference, the
difference reads `both belong to module "<path>", recorded differently`. At `d2c7584` the paths were named only when the module was
the first difference, so `dotmod`'s read as the package names alone. The diagnostic
ends by saying how such IDs arise: "For the tests of a package p the Go
command generates packages with the IDs "p.test" and "p_test [p.test]",
and another package whose import path is p.test or p_test, from a directory
or a module of that name, can have the same ID; the two IDs differ once
either package's import path does". At `e499870` it ended "renaming the
directory avoids the collision", which is wrong where the colliding name is
a module path (`dotws`, below), and its module difference read "they belong
to different modules", naming neither.

The target's findings beside a conflict. Decoding goes on past a conflict,
and `ConflictError` carries every record listed, both of each pair.
`Collect` takes them, at `if errors.As(err, &conflict) {`
(`internal/collect/collect.go:378`), only for the checks the target's
patterns need. Those are stage 2 (§2.1), the per-pattern zero-match
check and the matched packages owning no module (§4.3.1), run in their
existing order. The finding is reported first and the conflict after it, a
line each (`withConflict`, `:1084`). With no finding the conflict is reported
alone, and nothing reaches `build`. These checks read `Match` and `Module`
record by record, so the collision does not change what they establish,
with one exception. A package is said to own no module only when no record
under its ID belongs to one (`ownsNoModule`,
`internal/collect/target.go:988`). The other case is a load that exits
non-zero with no match. There the per-pattern probe (`probeUnresolved`,
`:1048`) counts a pattern whose own load holds a conflict as matched, keeps
the conflict, and returns it beside the patterns that matched nothing.
Where no single pattern's load holds both records, it loads the matched
patterns together once more, which is the load the target asked for less
what matched nothing, and takes only a conflict from it. `dotempty` is
`dottest` plus a directory `empty` holding a README and no Go file. Measured
on it with `surface --json`, binaries built from `e499870` and from the
repair, go1.27.1:

| Target | `e499870`, `include` and `only` | Repair, `include` and `only` | `exclude`, both |
|---|---|---|---|
| `./nosuch ./...`, `./... ./nosuch` | the conflict alone | "target matches no package: ./nosuch", then the conflict | the pattern alone |
| `./empty/... ./...`, `./... ./empty/...` (`go list` exits 0) | the conflict alone | "target matches no package: ./empty/...", then the conflict | the pattern alone |
| `./...` | the conflict | the conflict | exit 0, documents identical |
| `./nosuch ./cmd/m ./cmd/m.test` on `dottest` | the pattern alone | the pattern, then the conflict | the pattern alone |
| `./nosuch ./p` on `cyd2` | the conflict alone | the pattern, then the conflict | the pattern alone |

Every run there exits 2 with nothing on standard output except `exclude`'s
`./...`. Stage 1's reserved and unanchored names are refused before any
`go list` runs and cannot meet a conflict. Stage 2 and the no-module check
now come before it, as ruled, and neither was reached beside a collision on
any layout measured. Stage 1 refuses every known spelling first, and the
standard library lists no collision: `go list -pgo=off -deps -test std`
gave 2559 records and 2559 IDs, and `cmd/...` 904 and 904 (the semantic
review of `e499870`, relayed). No test reports a finding beside a conflict
at any site but the per-pattern zero-match check: stage 2, the empty
matched set and the no-module check beside a conflict, and the probe's
conflict with no unmatched pattern, are untested, and by reading the code
none is reachable today (the code and fixture reviews of `d2c7584` each
found a mutant dropping the conflict at one of those sites that passes
every test). What is tested of the no-module check is only its decision
over both records of a pair, on constructed records.

After the repair, on the three toolchains, all four trees exit 2 under
`include` and `only` with no document and that diagnostic (for `dotnoimp`,
"the second imports `example.com/dt/cmd/m [example.com/dt/cmd/m.test]`";
for `dotlib`, "the first is package `libtest` and the second package
`main`"). Under `exclude` every summary row is unchanged, and the whole
`--json` document of `dottest` and `dotlib` is byte-identical to
`4c63cc0`'s on go1.26.3 and go1.27.1. The compatibility cost: `dottest`,
`dotnoimp` and `dotlib` build, test and vet cleanly, received an answer
under the test-aware modes, two of them a correct one, and are now
refused. What is refused is a collision in the records, not a name. The
nearest layouts without one are answered. `dotnotest` is `dottest` without
`cmd/m/m_test.go`, so it keeps the directory `cmd/m.test`, but no test main
is generated for `cmd/m`. `dotrename` renames `cmd/m.test` to `cmd/mtest`.
`cydrename` is `cyd2` without `q` and `corp.example/x`, with `p_test`
renamed `ptest`. Their test-aware loads list every ID once, 31, 133 and 134
records on go1.27.1, and `go test` and `go vet` pass on all three. Each
answers root `y` with REACH = LOST = {y} under `include`. Under `only`
`cydrename` gives the same; `dotnotest` and `dotrename` list `y` with
zeroes, the runtime load reaching it, which is the report's projection of a
valid test-aware load. Each document is byte-identical between `e499870`
and the repair. A collision arises where a package's import path equals an
ID the Go command generates for a test. It can come from a directory
(`dottest`, `cyd2`) or from a module path. Two module-path layouts were
found and measured by the semantic review of `e499870` (relayed, go1.27.1,
the candidate's refusal also on go1.26.8):

- `dotws` is a workspace of `a`, module `example.com/a`, with `cmd/m`
  and its in-package test, and `b`, module `example.com/a/cmd/m.test`,
  whose root package imports `fmt`. Its target is `./a/... ./b/...`. It
  builds, tests and vets cleanly. At `4c63cc0` under `include` it exited 0
  with no root, which is right, since nothing external is reached. But
  `first_party_modules` was `[example.com/a]` while `modules` listed
  `example.com/a/cmd/m.test` as first-party, decided by target.
- `dotmod` is module `example.com/a`, vendored, whose `cmd/m` and its
  in-package test import a dependency module `example.com/a/cmd/m.test`,
  which imports `corp.example/y`. At `4c63cc0` `exclude` gave root
  `example.com/a/cmd/m.test`, with REACH = LOST = {that package,
  `corp.example/y`}. `include` and `only` reported no root with
  `ownership_complete` true: an external root lost silently. `go test`
  fails there, on a linker fingerprint mismatch.

Both now exit 2.

Tests. Native, on trees each test writes into its temporary directory:
the Go command's test load lists the ID twice as two different records,
its runtime load at most once (`TestTheGoCommandListsTwoPackagesUnderOneID`);
`include` and `only` refuse with the ID and the lost import, no result and
no zero-match, and `exclude` keeps its roots, each with REACH = LOST =
{itself} (`TestALoadListingTwoPackagesUnderOneIDIsRefused`). The nearest
negatives' raw loads list each ID once, and each is answered with root `y`,
REACH = LOST = {y}, under `include` and `only`
(`TestTheNearestLayoutsWithoutACollisionAreAnswered`). The diagnostic lines
of the `dotempty` table's rows, its `./...` row as `./... ./cmd/m`, and of
`cyd2`'s `./nosuch ./p`, in all three modes
(`TestAConflictIsReportedAfterAPatternMatchingNothing`). A pattern matched
by one record of a conflicting pair alone still matched: in `dotempty`'s
test-aware load of `./cmd/m.test ./cmd/m`, in either order, the real package
in `cmd/m.test` carries `Match` `[./cmd/m.test]` and the test main generated
for `cmd/m`, under the same ID, carries none, while `./cmd/m` matches `cmd/m`
and its test variant (`go list -pgo=off -deps -test -json`, go1.27.1). So
`include` and `only` report the conflict alone, and with `./empty/...` added
that pattern and then the conflict; checks reading only the later record of
the pair would name `./cmd/m.test`, a pattern that matched
(`TestAPatternMatchedByOneRecordOfAPairIsMatched`, and the same targets
through the command). `dotmod`'s difference names the package names and
both modules (`TestAConflictNamesBothModulesWhateverDiffersFirst`).
Every command exits 2 with empty standard output and no directory in the
diagnostic (`TestTwoPackagesUnderOneIDAreRefusedByEveryCommand`,
`cmd/depmag`). `surface`, text and `--json`, gives the `dotempty` lines,
the pattern's line exact and first (`TestAConflictAndAPatternMatchingNothingAreBothReported`).
`dotnotest`'s documents are answered as above
(`TestALayoutNamedLikeATestMainWithoutOneIsAnswered`). Controls: repeated
and overlapping patterns on `testseeds` are accepted in every mode with
its test variants. The Go command lists every ID once there, so this
exercises the patterns and not a repeated record
(`TestRepeatedPatternsAreAcceptedAndListedOnce`). Constructed, streams and
records written by hand:
- an equivalent repetition with keys reordered and lists absent or empty
  is kept once;
- each list and map spelled absent in one and empty in the other, and a
  replacement absent in one and `null` in the other, is one record (a
  replacement given as `{}` is a conflict, measured by the fixture review of
  `d2c7584` on a constructed stream);
- distinct IDs alike in all else pass as listed;
- a change to any one decoded field is a conflict naming it, the nested
  ones included: each `Module` field, a replacement's path and version,
  `Error`'s position, text and import stack, a `DepsErrors` element,
  `ForTest` set to two different packages, and `Imports` reordered;
- different module paths are named beside a difference found first in
  `Name`, a missing module as none, and modules of one path are not;
- a conflict carries every record listed;
- the ID is escaped, and the remedy is an import path;
- `ListDeps` and `ListDepsTest` both refuse a conflict from a stand-in
  `go` (`internal/gotool/conflict_test.go`), which serves a stream only
  when invoked as `go list`;
- a package owns no module only when no record under its ID does
  (`TestOwningNoModuleIsDecidedOverEveryRecordOfAnID`).

At `4c63cc0`, with only `e499870`'s names added, its native and command
tests failed (measured for `e499870` with a compile shim on go1.27.1, and
by its code and fixture reviews). `surface` exited 0 there. `impact` and `who` exited 2 and
failed on the diagnostic text alone, so for them only the text tells the
repair from `4c63cc0`. The precondition test and the two controls passed
there.

At `e499870` the second commit's tests were run with only the
`Packages` field added. These fail, each for the reason intended: every
mixed-diagnostic case, in `collect` and through the command, where only the
conflict was reported or, for `./nosuch ./cmd/m ./cmd/m.test`, only the
pattern; the module rows, on the generic module difference; the remedy; and
the records a conflict carries. The comparator rows for fields that
`e499870` already compared pass there, as do the nearest negatives and the
controls, which `e499870` already answered.

At `d2c7584`, with the third commit's tests copied in and nothing else, the
module-path assertions fail, the constructed rows and `dotmod`'s alike,
the difference reading the package names alone; every other test passes
there, `TestAPatternMatchedByOneRecordOfAPairIsMatched` included, since
`d2c7584` already counted such a pattern as matched (go1.27.1). That test
pins behaviour that was correct, against the weakening below.

Each of these weakenings fails at least one test, measured on go1.27.1 on
copies of the repair:
- keeping the first conflicting record, keeping the last, or refusing
  every repeated ID;
- dropping any one of `Module`'s version, `Main`, directory or `GoMod`
  from the comparison;
- comparing a replacement only by its presence;
- comparing `Error` not at all, or without its position, text or import
  stack;
- comparing `DepsErrors` by length;
- dropping the case of `ForTest` set to two packages, or comparing
  `Imports` as a set;
- stopping the decoding at the first conflict;
- the generic module difference, or the directory remedy;
- returning the probe's conflict at once, or counting it as an unmatched
  pattern;
- dropping the joint load;
- returning a conflict before the target's findings, after them in the
  wrong order, or not at all;
- deciding a package's module by the last record alone;
- keeping only the last record of each ID before the target's checks (the
  semantic review of `d2c7584`'s mutant), which names `./cmd/m.test` as
  matching nothing and fails `TestAPatternMatchedByOneRecordOfAPairIsMatched`
  and the command test;
- refusing a test-aware record named `main` whose directory ends in
  `.test`, the name-based refusal, which only the nearest negatives tell
  apart.

Limits. Measured on darwin/arm64 only. The Go command emitted no
equivalent repetition in any load measured, so tolerating one is tested on
constructed streams alone, and the refuse-every-repeat weakening is caught
natively only by the diagnostic's wording. The two collision species
measured are a real package taking the ID of a generated test main and a
real package's test variant taking that of an external test package; a
collision of any other kind is refused only if its records differ in a
field `RawPackage` decodes. The diagnostic names the first conflicting ID
only. On the probe path a conflict is found only in a load the probe runs:
each pattern's own, and that of the matched patterns together. A
conflict that a pattern matching nothing would itself contribute is not
looked for, since that pattern's load fails.

Corpus exposure, measured 2026-10-28. The accepted archive is
`ownership-20261016T164700Z.tar.gz`, SHA-256
`0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4`
(`shasum -a 256`, equal to its `.sha256` file and to CORPUS-RESULTS.md's
evidence table), read in memory with Python's `tarfile`. Its 96 DepMag
documents, 71 attempts and 25 aggregates, all carry `tests` `exclude` and
toolchain go1.27.1 on linux/amd64 with cgo on, and each of the 96 archived
argument vectors passes `--tests=exclude`; the DepMag that produced them
was built from `09bfd0f`, not modified, whose loads are `go list -deps`
without `-pgo`. No document lists a package ID twice, which proves
nothing on its own: a collision is resolved before the document is
written. The archive keeps no acquisition record: no member but the three
executables holds `"ImportPath"`, `"DepOnly"`, `"ForTest"` or `go list`,
so the collection-time loads cannot be inspected. By source
(`cmd/go/internal/list/list.go` in go1.27.1, and go1.26.3 and go1.26.8
alike), the Go command adds the generated test main and test packages, and
renames a package to its bracketed form, only under `-test`, or under
`-pgo=auto` with two or more packages named, and its loader keeps one
package per import path; a runtime load without a profile therefore lists
each ID once. That is an inference from reading the source, and matches
every runtime load measured here, including all four trees above. The 20
checkouts under the collection root are at their manifest pins with no
modified or untracked file (`git status --porcelain
--untracked-files=all`, which does not show ignored files), and no tree
holds a `default.pgo`. Copied without `.git` to an owned directory, each
of the 65 distinct working directory and target pairs of the 96 archived
commands was loaded under the archived environment (linux/amd64,
`CGO_ENABLED=1`, `GOENV=off`, empty `GOFLAGS` and `GOWORK`, offline, the
collection's module cache), with go1.27.1 on the host rather than in the
pinned image: 66,782 runtime records under `-pgo=auto` and under
`-pgo=off`, the same count for every pair, and 71,625 under `-pgo=off
-test`, with no ID listed twice in any load. The one directory in the 20
trees named like a test package, `pkg/cachemanager/cachemanager_test` in
gatekeeper, holds only a `_test.go` file and is no package. Conclusion: the
accepted corpus ran without tests, the measured D60 family arises only in
test-aware loads, and the current pinned trees produce no collision in
either kind of load. What is not shown: that the trees, the module cache
or ignored files were the same at collection time, that the pinned image's
toolchain lists what the host's does, or anything about a target not
registered. No repository or target was left unchecked, and nothing in the
archive or the reports was changed.

### D16 — `vendorPresent` chooses the module mode otherwise than the Go command's default: vendor under `GOWORK=off` for a tree the Go command does not use, and in other layouts

This heading was broadened at `ea2a73b`; the first of the further
divergences below were recorded at `ab8a83f`, under the heading as filed.
As filed it read: `vendorPresent` selects vendor mode under `GOWORK=off`
for a vendor tree the Go command does not use. The account under it, up to
those divergences, describes the defect as filed, with qualifications and
citation updates made since. Its citations of the code are pinned to
`ca80644`, the last commit with that detector; the repair is at the end.

`vendorPresent` (`internal/collect/collect.go:843` at `ca80644`) decides whether the analysis
runs in vendor mode. With a workspace active it requires the `## workspace`
marker that `go work vendor` writes as the first line of `vendor/modules.txt`
(`hasWorkspaceMarker`, `:845–846`). Otherwise — `GOWORK=off`, or no workspace
found — it reports vendor mode whenever that file exists (`os.Stat(modules)`,
`:848–849`). `resolveMode` (`internal/buildctx/buildctx.go:433` at `ca80644`) then selects
`-mod=vendor` when `GOFLAGS` carries no `-mod` (`case "":`, `:439–440`).

The comment above the function says the condition "mirrors the Go command
rather than guessing at it" (`collect.go:839` at `ca80644`). For a tree written by
`go work vendor` and analysed with `GOWORK=off`, it does not.

**What was measured, and by whom.** A scratch workspace of Kubernetes' shape
was built: a root `go.mod` replacing a module that `go.work` also `use`s,
vendored by `go work vendor`. On go1.26.3, a toolchain the machine that
recorded this entry no longer has: `go version` reports go1.27.1 on
2026-09-10, and the run is not repeated on it.

```text
GOWORK=off go list -mod=vendor ./cmd   fails: inconsistent vendoring …
                                       is replaced in go.mod, but not marked
                                       as replaced in vendor/modules.txt
GOWORK=off go list ./cmd               succeeds, resolving the replaced module
                                       from its directory, not from vendor/
go list -mod=vendor ./cmd              succeeds, with the workspace active
```

That run is recorded in `PILOT-REGISTRATION.md` pre-run fact 1. It was added
at `510be6c` and extended at `010b0f4` on `candidate/pilot-registration`, and
it is that candidate author's scratch run. The owner reports that two
reviewers of that candidate reproduced it independently. No record of their
reproduction is in the repository. `git log --all -i --grep=reproduc` and
`git grep 'inconsistent vendoring'` over every local branch find only the
registration's own text, and `GOVERNANCE.md` keeps review transcripts out of
the repository. The reproduction is therefore reported by the owner, and it
is not re-measured here.

Established by reading, not by running: that `depmag` itself passes
`-mod=vendor` in this case. `depmag` was not run against the scratch tree. The
path is `collect.go:229` (`VendorPresent: vendorPresent(root, env.GOWORK)`) at `ca80644`,
then `buildctx.go:175` (`resolveMode`) at `ca80644`, then `:439–440` (`case "":`).

**Severity, for the measured shape only.** In the one shape measured — a
root `go.mod` that replaces a module `go.work` also `use`s — no wrong figure
is reported, because the run stops. It stops with exit 2 on the Go command's
inconsistent-vendoring error. But it stops on a tree the Go command lists
with `GOWORK=off` when no `-mod` is imposed, and the error names vendoring
rather than the tool's mode choice. Kubernetes at the pilot's pinned commit
has this shape. Its `vendor/modules.txt` begins with `## workspace` and it
carries a `go.work` (read from the clone with `head -n 1` and `test -f`).
Its root `go.mod` replaces the same 33 staging modules its `go.work` `use`s
(`PILOT-REGISTRATION.md`, row 1). That it fails the same way is an
inference; it was not run.

**The general case is not established.** Nothing was measured for a
`go work vendor` tree whose root `go.mod` does not replace the workspace
members. It is unknown whether the Go command then refuses `-mod=vendor`
under `GOWORK=off`, or accepts it and analyses a graph other than the one
it builds. So whether this defect can produce a wrong figure there is
unknown too.

**The pilot does not hit it.** Its registered context leaves `GOWORK` unset
(`PILOT-REGISTRATION.md`, pre-run fact 5), so Kubernetes has its workspace
active and takes the marker branch.

**Filed, not fixed.** A product defect, not a process one. The repair needs
the Go command's actual rule for a vendor directory outside workspace mode,
established by measurement rather than taken from this entry. That
measurement, a regression test that fails on it, and the fix belong to a
separate change.

**Two more divergences, one in each direction.** Found by the semantic
review of `b3125bf` on 2026-10-23, and relayed from it: binaries built from
`1f23738` and from `b3125bf`, go1.27.1 darwin/arm64, committed git modules,
offline (`GOWORK=`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`,
`GOPRIVATE=`, `GONOPROXY=none`), a module cache of the review's own holding
`example.com/x v1.0.0`; each result the same from both binaries.

- A `vendor/` directory without `modules.txt` (it holds one empty file), in
  a module whose go.mod is `module example.com/m`, `go 1.24` and `require
  example.com/x v1.0.0`, go.sum complete, `cmd/app` importing
  `example.com/x/p`. `go list -deps ./cmd/app` with no `-mod` exits 1 with
  "inconsistent vendoring … not marked as explicit in vendor/modules.txt";
  `GOFLAGS=-mod=readonly` `go list` exits 0. `depmag surface --json
  ./cmd/app` with no GOFLAGS exits 0, `"module_mode": "readonly"`, the tree
  clean.
- A `vendor/modules.txt` holding only the `## workspace` marker, no go.work,
  in a module whose go.mod is `module example.com/m` and `go 1.24`, with no
  requirement. `depmag surface --json ./cmd/app` with no GOFLAGS exits 0,
  `"module_mode": "vendor"`; `go list -deps ./cmd/app` exits 0. With nothing
  required, that exit does not show which mode the Go command chose.

Measured by the author of `ab8a83f`, with a binary built from an export
of `b3125bf`, under the same toolchain and isolation and an empty
GOENV of its own, on committed git modules each requiring `example.com/x
v1.0.0`, go.sum complete and the module in a cache of the run's own; the Go
command's mode read from the directory `go list -deps -f '{{.Dir}}'` gives
`example.com/x/p`, the tree clean after each DepMag run:

- The vendor directory without `modules.txt`, as above: with no `-mod` and
  with `-mod=vendor` the Go command exits 1 with the inconsistent-vendoring
  error, and with `-mod=readonly` it loads `example.com/x/p` from the module
  cache. DepMag with no GOFLAGS exits 0, `readonly`. Its detection selects
  readonly where the Go command's default does not.
- `vendor/modules.txt` holding only `## workspace`, no go.work: with no
  `-mod` and with `-mod=readonly` the Go command loads `example.com/x/p`
  from the module cache, and with `-mod=vendor` it exits 1 with the
  inconsistent-vendoring error, so its default there is not vendor mode.
  DepMag with no GOFLAGS selects vendor and exits 2 on that error, passed
  through from the Go command, where the Go command's default loads the
  package.

A vendor directory without `modules.txt` and with nothing required, found
by the semantic review of `ab8a83f` on 2026-10-24, and relayed from it:
go1.27.1 darwin/arm64, a committed git module whose go.mod is `module
example.com/m` and `go 1.24` with no requirement, `vendor/` holding only
`.keep`, offline (`GOPROXY=off`, `GOSUMDB=off`, `GOPRIVATE=`,
`GONOPROXY=none`, `GOTOOLCHAIN=local`, `GOWORK=`, an empty GOENV and a
module cache of the review's own). `go list -deps ./cmd/app` exits 0 with
no `-mod`, with `-mod=readonly` and with `-mod=vendor`, so it does not show
the default mode. `go list -m all` with no `-mod` exits 1 with `go: can't
compute 'all' using the vendor directory`, a vendor-mode diagnostic, so the
Go command's default there is vendor mode. DepMag's detection selects
readonly: with no GOFLAGS, binaries built from `1f23738`, `b3125bf` and
`ab8a83f` exit 0 recording `readonly`. The tree was unchanged in every run.
The code review of `ab8a83f` measured the same layout on the same date,
offline, and is relayed for what it ran: `go list -deps ./cmd/app` exits 0
with no `-mod` and with `-mod=vendor`, and a binary built from `b3125bf`
with no GOFLAGS records `readonly`, the tree unchanged. It ran neither
`go list -m all` nor an `ab8a83f` binary there.

The consequence of D48's repair. An inherited `-mod=vendor` that disagrees
with detection is now refused. On the first layout the semantic review of
`b3125bf` measured `GOFLAGS=-mod=vendor depmag surface --json ./cmd/app`
exiting 2 with `conflicting module mode: vendor detection says "readonly",
GOFLAGS says "vendor"` from `b3125bf`, where from `1f23738` it passed vendor
mode to the Go command and exited 2 on its inconsistent-vendoring error, the
tree clean from both; the author of `ab8a83f` measured the same from
`b3125bf`. That run failed before and fails now, with another diagnostic.

On the layout without a requirement, the semantic review of `ab8a83f`
measured, relayed: under `GOFLAGS=-mod=vendor`, `1f23738` exits 0 recording
`"module_mode": "vendor"`, the Go command run under `-mod=vendor`, and
`b3125bf` and `ab8a83f` exit 2 with the module-mode conflict, detection's
`readonly` against the inherited `vendor`, `go env` the only Go command run
before it, the tree unchanged. The code review of `ab8a83f` measured,
relayed, the same exit 0 recording `vendor` from `1f23738` and exit 2 with
the conflict from `b3125bf`, the tree unchanged. There an explicit inherited
`-mod=vendor`, which agrees with the Go command's own default for that
fixture, went from success to refusal because DepMag's detection disagrees.
A default invocation still follows the detector and records `readonly`
there, as before. The conflict rule compares the inherited setting with
DepMag's detected mode; that it refuses here a request consistent with the
Go command is a consequence of the detector's divergence, not a refusal a
repair of detection would have to keep.

**Superseded by the repair below.** The two paragraphs above record what
was measured from `1f23738`, `b3125bf` and `ab8a83f`; "is now refused",
"fails now" and "still … records `readonly`" describe those binaries and
`ca80644`, not the repaired detector. Since the repair, detection selects
vendor on both layouts, as the Go command's default does. On the layout
without a requirement a default invocation records `vendor`, and the same
inherited `-mod=vendor` now agrees with detection and is accepted,
recording `vendor`; the conflict rule is unchanged, and an inherited
`-mod=readonly` there is refused instead. On the first layout the inherited
`-mod=vendor` is accepted and the run ends, as with no GOFLAGS, on the Go
command's inconsistent-vendoring error. Measured below.

A workspace whose vendor tree detection does not recognise also went from
success to refusal. Measured by the semantic and the code review of
`ab8a83f` on 2026-10-24, go1.27.1 darwin/arm64, offline, on committed git
modules, and relayed: a go.work whose root `vendor/modules.txt` holds `#
example.com/x v1.0.0` without the `## workspace` marker, run from its
member `app/` as `GOFLAGS=-mod=vendor depmag surface --json ./cmd/app`,
exits 0 recording `"module_mode": "vendor"` from `1f23738` and exits 2 with
the same conflict from `b3125bf`, and, by the semantic review, from
`ab8a83f`, the tree clean. D48 pins that route as "a workspace whose
vendor/modules.txt lacks the marker" (`docs/implementation/DEFECTS.md:#`).
On that layout, a workspace in use, `app` requiring nothing, detection
selects readonly, since with a workspace in use `vendorPresent` requires
the marker: with no GOFLAGS, all three binaries record `readonly` in the
semantic review, and the `b3125bf` binary in the code review. The Go
command's default there is not vendor mode either. In the semantic review's
probe log, `go list -m all` with no `-mod` exits 0 there, where on the
layout without a requirement it fails with the vendor-mode diagnostic;
`go list -deps` exits 0 under every mode and shows nothing. Its report
prose gives the Go command's rule for this layout only as read from the Go
source; the exit is in its log.
The semantic review measured the same before and after on a variant whose
vendor tree is complete apart from the marker, with `app` requiring
`example.com/x` and its source vendored. There the Go command's default
loads `example.com/x/p` from the module cache, `go list -m all` exiting 0,
and an explicit `-mod=vendor` loads it from `vendor/`. On both workspace
layouts detection agrees with the Go command's default, and DepMag refuses
an explicit `-mod=vendor` that the Go command accepts. That refusal is
§2.2.1's and §9.3's rule, an inherited setting disagreeing with the
detected mode rejected rather than resolved by precedence, and not a
divergence of the detector awaiting repair.

With no inherited `-mod`, detection chose the same mode from both binaries
on both layouts the semantic review of `b3125bf` measured, and from the
three binaries on the layout without a requirement. The detector's
divergences recorded here, the `GOWORK=off` tree, the vendor directory
without `modules.txt` with and without a requirement, and the marked tree
without a workspace, were not repaired at `ca80644`, and D16 stood open.
The refusals on the two workspace layouts are not among them. A repair of
detection can change which inherited setting agrees with it without
removing the conflict rule.

**Fixed at `41aefb2`, the commit after `ca80644`, and repaired in the
commit after `41aefb2`** (below), as an implementation repair against §9.3
and §2.2.1. `vendorMode` (`internal/collect/collect.go:1026`)
replaces `vendorPresent`, and its result reaches `resolveMode`
(`internal/buildctx/buildctx.go:582`) as before, so the conflict rule is
unchanged. Pinned by `TestAVendorDirectoryWithoutModulesTxtIsVendorMode`,
`TestAWorkspaceVendorTreeIsVendorModeOnlyInItsWorkspace` and
`TestTheDeclaredGoVersionDecidesVendorMode` in
`internal/collect/vendormode_test.go`, each establishing the Go command's
default on its layout before checking DepMag, and by
`TestWorkspaceVendorIsRecognisedByItsMarker`; the repair after `41aefb2` by
the tests it names.

The criterion the repair applies was approved by the owner in the owner's
D16 brief for the repair, whose date this record does not have. It is
quoted as relayed in the owner's session brief of 2026-10-25, not from the
original brief: "DepMag selects vendor mode where the applicable Go build
context defaults to vendor mode, and readonly otherwise. An inherited mode
disagreeing with that detection remains refused." It records the
criterion the owner approved for this repair. It is not a definition added
to the specification, an
owner-authored decision record, or an amendment to §9.3. The semantic
reviewer's reading of §9, at the end of this entry, is that reviewer's and
is attributed separately.

No Go command reports the default selection. Read from the source of
go1.26.3, go1.26.8 and go1.27.1, where `setDefaultBuildMod` and
`modulesTextIsForWorkspace` in `cmd/go/internal/modload/init.go` differ
only in a receiver's name (by `diff`): the selection is held in
`cfg.BuildMod`, which `go env` and `go list -m -json` do not print. It
reaches output only in diagnostics: the reason appended to a refused lookup
("Go version in go.mod is 1.13, so vendor directory was not used."), and
`go list -m`'s refusals "using the vendor directory" of `-u`, `-versions`,
`all` and a `...` pattern, made once `LoadModFile` has set the mode
(`cmd/go/internal/list/list.go`). A query built on them would read display
text, which `internal/gotool` does not, and outside vendor mode
`-versions` asks the proxy for the main module and `all` loads the module
graph. So `vendorMode` mirrors those two functions, and a change to the
rule in a later Go release would make it diverge again: a recurrence risk
this repair does not remove.

The rule, as read: with no `-mod`, vendor mode when the analysis root holds
a directory `vendor`, the go version declared by go.work in a workspace
and by the main module's go.mod (or `-modfile`) otherwise is present and at
least 1.14, and the first line of `vendor/modules.txt` carries the
`workspace` annotation exactly when a workspace is in use, a missing
`modules.txt` counting as unmarked; readonly otherwise. A `modules.txt`
that exists and cannot be read stops the Go command, and `vendorMode`
returns an error. The version is the one `declaredDirectives` records,
read before `Resolve` only where the vendor directory exists, by `go mod
edit -json` or `go work edit -print`, which print and load nothing: at
`41aefb2` under the inherited GOFLAGS, and since the repair after it with
the file named and no GOFLAGS of the user's (below).

Measured for the repair by its author on 2026-10-24, on go1.26.3, go1.26.8
and go1.27.1 darwin/arm64, each `GOTOOLCHAIN=local` from its own GOROOT,
`GOENV=off`, with a module cache and the file-system proxy it was filled
from of the run's own, `GOPROXY` naming only that proxy or `off`,
`GOSUMDB=off`, `GOPRIVATE=`, `GONOPROXY=none`, on uncommitted throwaway
modules. The vendored copy of `example.com/x/p` imports `container/list`
and the module's does not; the Go command's mode was read from the
directory `go list -deps` gives `example.com/x/p`, or, with nothing
required, from `go list -m all`, which fails "using the vendor directory"
only in vendor mode. DepMag ran as `depmag surface --json ./cmd/app` from
binaries built from `ca80644` and from the repair's tree, with no GOFLAGS,
`-mod=vendor` and `-mod=readonly`. Every tree was unchanged after every
run, and the three toolchains agreed on every layout:

- A vendor directory without `modules.txt`, `example.com/x` required: the
  default is vendor mode, exiting 1 with inconsistent vendoring; `ca80644`
  recorded `readonly` and loaded `example.com/x/p` from the module cache,
  exit 0. With nothing required the default is vendor, and `ca80644`
  recorded `readonly`.
- `modules.txt` holding only `## workspace`, no go.work, `example.com/x`
  required, with GOWORK unset and `off`: the default is readonly, loading
  from the module cache; `ca80644` selected vendor and exited 2 on
  inconsistent vendoring.
- A tree `go work vendor` wrote, its go.work `use .` and no replacement,
  under `GOWORK=off`: the default is readonly, from the module cache, and an
  explicit `-mod=vendor` is accepted, from `vendor/`; `ca80644` recorded
  `vendor` and loaded the vendored copy, exit 0. For this shape that settles
  what "The general case is not established" left open: DepMag analysed the
  vendored source where the Go command's default builds from the module
  cache, a different graph wherever the two copies differ.
- Vendoring that declares go 1.13, or no go directive, `example.com/x`
  required: the default is readonly, exiting 1, on go1.27.1 with "updates
  to go.mod needed, disabled by -mod=readonly" and the reason "Go version in
  go.mod is 1.13 [unspecified], so vendor directory was not used."; `ca80644`
  recorded `vendor` and loaded the vendored copy, exit 0. With nothing
  required and an empty `modules.txt` the default is readonly, and with go
  1.14 vendor.
- A marked workspace vendor tree whose go.work declares no go version, its
  member `go 1.18`: the default is readonly, from the module cache, by `go
  list -deps -f '{{.ImportPath}} {{.Dir}}' ./cmd/app` run from the member on
  each toolchain; `ca80644` recorded `vendor`, from `vendor/`.
- Controls, where `ca80644` already agreed: module vendoring, go 1.24 and
  go 1.14, and a `go work vendor` tree in its workspace (vendor, from
  `vendor/`); a workspace in use whose complete vendor tree lacks the marker
  (readonly, from the module cache, an explicit `-mod=vendor` loading from
  `vendor/`).

From the repair's binary, on the same layouts and toolchains, with no
GOFLAGS DepMag records the Go command's default and loads from where it
does, or ends on the Go command's own error: inconsistent vendoring on the
first layout, and "updates to go.mod needed" for go 1.13 and no go
directive, where `ca80644` succeeded in vendor mode. An inherited `-mod`
agreeing with that default is accepted with the same result; one
disagreeing is refused with the module-mode conflict before any graph is
loaded, `go env` and, where a vendor directory exists, the directive read
the only Go commands run before it (read from `Collect`). The refusals on the
workspace control and on the marked tree outside a workspace remain.

On the vendored layouts declaring go 1.13 or no go directive, with
`example.com/x` required, the repair turns a success into a failure, on
go1.26.3, go1.26.8 and go1.27.1 alike. `depmag surface --json ./cmd/app`
with no GOFLAGS exits 0 from `ca80644`, recording `vendor` and loading the
vendored copy, and exits 2 from the repair: DepMag selects readonly,
passes `-mod=readonly` to `go list -deps -json`, and the Go command refuses
with "updates to go.mod needed, disabled by -mod=readonly". That is the
selection the Go command's default makes there, not its default
invocation: `go list -deps ./cmd/app` with no `-mod` also exits 1, and on
go1.27.1 its message adds the reason "Go version in go.mod is 1.13, so
vendor directory was not used.", which an explicit `-mod=readonly` does not
print. Under an inherited `-mod=vendor` the same layouts went from exit 0
recording `vendor` at `ca80644` to exit 2 with the module-mode conflict,
detection's `readonly` against the inherited `vendor`, where the Go command
given `-mod=vendor` loads `example.com/x/p` from `vendor/`; §2.2.1 and §9.3
refuse it as they refuse the conflicts above.

The three new tests, run with go1.27.1 on an export of `ca80644` with only
`vendormode_test.go` added, fail there on recorded mode, on the copy of
`example.com/x/p` loaded, on a result where the Go command fails, and on an
exit 2 where it loads; their two controls and the go 1.14 case pass there.
After the repair all four tests pass, uncached, on the three toolchains.

Not repaired, read and not measured: the Go command finds `vendor` and
reads `modules.txt` through an `-overlay` (`fsys.Stat`, `fsys.Open`), and
`vendorMode` reads the disk, so an overlay replacing either could still
make the two disagree. No layout above has an overlay.

The owner-relayed completion report for
`614914c39766f0213dea7794513910c5cc526c3f` states that its semantic review
measured overlay cases of this residual. That report was relayed through
the owner's session brief of 2026-10-25; the reported outcomes were not
independently verified for this record update.

**The early directive read leaked GOFLAGS at `41aefb2`, repaired in the
commit after it.** Found by the code review of `41aefb2` and relayed from
it; reproduced by the author on 2026-10-25 with a binary built from an
export of `41aefb2`, go1.27.1 darwin/arm64, offline as above with
`GOENV=off`, on fresh owned modules declaring go 1.24 with an empty
`vendor/modules.txt` (a module; a workspace `use .` with a `## workspace`
tree; the module beside an `alt.mod` named by `-modfile`; the module with an
`-overlay` replacing go.mod by an identical file), where the Go command's
default is vendor mode by `go list -m all`. `go mod edit` and `go work edit`
define edit flags that `go list` does not, and the Go command applies a
GOFLAGS entry to every command that defines it, so the read before
`Resolve` took them: with `GOFLAGS=-go=1.13` DepMag recorded `readonly`
on all four layouts, `"declared_go": "1.24"` beside it from the later read;
`-print` made the module's read exit 2 with "cannot use both -json and
-print", and `-json` the workspace's. The same read carried `-race`, which
the collection otherwise dropped then (D43; refused from `686a649`). No other detection-independent flag
was examined beyond the cases listed under the write observations below.

`declaredDirectives` (`internal/collect/collect.go:1325`) now names the
effective file on the command line, the go.work in a workspace, else a
`-modfile` in GOFLAGS, else go.mod, or an `-overlay`'s replacement of it,
and runs both directive reads with GOFLAGS blank (`runner = runner.With("GOFLAGS= ")`,
`:1344`). Blank, not empty: with a go env file of the author's holding
`GOFLAGS=-go=1.13`, `go mod edit -json go.mod` reports `"Go": "1.13"` with
the process's GOFLAGS empty and `"1.24"` with it a single space, on
go1.26.3, go1.26.8 and go1.27.1, and `"1.13"` with it unset on go1.27.1, so
an empty value falls back to a `go env -w` setting. Graph collection is unchanged: every `go list` still
runs under the resolved GOFLAGS with the preserved entries. The semantic
reviewer's interpretation of 2026-10-25, below, finds that this complies
with §2.2.1's "non-graph-affecting `GOFLAGS` entries are preserved and
passed through". As that interpretation was recorded here, of the preserved
entries only `-modcacherw` is defined for `go mod edit`, none for `go work
edit`, and neither acts on a read. That list is incomplete, as relayed
from review of `614914c` in the owner's session brief of 2026-10-25; the
code review of `614914c` is named here as the review that examined it,
since its log probes `-n` and `-x` (below). `go mod edit` also defines
`-n` and `-x`, which
`preserved` (`internal/buildctx/buildctx.go:320`) carries. Read for this
correction from `cmd/go/internal/modcmd/edit.go` and
`cmd/go/internal/workcmd/edit.go` of go1.26.3, go1.26.8 and go1.27.1:
besides its edit flags `go mod edit` registers `AddBuildFlagsNX` (`-n`,
`-x`), `AddChdirFlag` (`-C`) and `AddModCommonFlags` (`-modcacherw`,
`-modfile`, `-overlay`), and `go work edit` only `AddChdirFlag`. Of the
preserved entries that is `-modcacherw`, `-n` and `-x` for `go mod edit`
and none for `go work edit`, as those files register them on those
releases. Neither file reads `cfg.BuildN`, `cfg.BuildX` or
`cfg.ModCacheRW` (by `grep`); whether the rest of the Go command acts on
them during such a read was not examined. Measured by the code review of
`614914c` on 2026-10-25 and relayed from its log: with GOFLAGS `-n` or
`-x`, inherited or persisted through a go env file, alone and beside
`-modfile=alt.mod`, on a module declaring go 1.24 with an empty
`vendor/modules.txt`, a `614914c` binary exits 0 recording `vendor` and
`"declared_go": "1.24"`, the tree unchanged. The reads run with GOFLAGS
blank there, so this shows the directive output DepMag records, not a read
made under those flags. The log records no toolchain version; its script
ran the `go` on the path with `GOTOOLCHAIN=local`.

Directive-query isolation depends on that distinction in the Go command's
behaviour, an empty GOFLAGS falling back to a persisted setting where one
space supplies an empty flag list, measured on the three toolchains above
and on no other. The supporting mutation replaces the query's
single-space value by an empty one, `runner.With("GOFLAGS= ")` becoming
`runner.With("GOFLAGS=")`: measured by the author of `614914c` (below,
"With GOFLAGS emptied instead of blanked", go1.27.1) and by the code
review of `614914c`, relayed from its mutation log, which names the failing
cases and records no toolchain version, its script running the `go` on the
path with `GOTOOLCHAIN=local`. The two tests
establish different things. The command-log assertion of
`TestNonGraphGoflagsReachTheGoCommand` records the value DepMag passes, by
a shim, and fails when it is empty rather than blank; it does not exercise
the Go command's reading of the value. The cases of
`TestInheritedEditFlagsLeaveDetectionAlone` persisting `-go=1.13` through a
go env file run the Go command, and with the value emptied fail on
recorded module mode and declared go version. Inferred from that evidence,
not measured: a release that read a single space as it reads an empty
value would let a persisted entry reach the directive read again, those
persisted cases would fail on such a toolchain, and DepMag itself checks
nothing that would make it surface as a refusal at run time.

Pinned by `TestDetectionReadsTheEffectiveDirectiveFile`,
`TestInheritedEditFlagsLeaveDetectionAlone` and
`TestRefusalsOnAVendorTreeAreDepMags` in
`internal/collect/vendormode_test.go`, and by
`TestNonGraphGoflagsReachTheGoCommand`, which now runs on the vendored
fixture as well and holds the directive reads, which load nothing, to a
blank GOFLAGS while it holds every `go list` to the preserved entries
without `-race`. Run with go1.27.1 on an export of `41aefb2` with only the
two test files replaced: the effective-file test passes there, a control
added first; the edit-flag test fails on recorded mode on the four `-go`
cases and on the Go command's error on `-print` and `-json`; the refusal
test fails on the Go command's error in each case; the command-log test
fails on the vendored fixture's early read carrying `-race`, and on both
fixtures' later read carrying the resolved GOFLAGS, which the repair also
blanks. With the early read under a blank GOFLAGS and no file named, the
mutant the code review describes, the effective-file test fails on recorded
mode in its three `-modfile` cases, and its overlay case, whose replacement
was already named, passes. With GOFLAGS emptied instead of blanked, the two
cases persisting `-go=1.13` through a go env file fail on recorded mode and
declared go version, and the command-log test fails.

The order is unchanged: on a vendored module the directive read still
precedes `Resolve` and D46's overlay check (read from `Collect`), and no
validation was moved. What changed is the read, which now names its file
and takes no GOFLAGS of the user's, and so succeeds on layouts where at
`41aefb2` it failed first; DepMag's validation after it then runs. On a
vendored module at `41aefb2` an `-overlay` deleting go.mod, by an empty
replacement, gave the Go command's "go.mod file not found" in place of
D46's refusal, a quoted `-modfile` its "file does not have .mod extension"
in place of D45's, and two `-modfile` entries its "open missing.mod" in
place of the conflict naming both; each now gives DepMag's own
(`TestRefusalsOnAVendorTreeAreDepMags`), since the read no longer takes
the GOFLAGS that `Resolve` refuses. For the deletion, `overlaid` takes an
empty replacement as no replacement, so the read takes go.mod from disk.
Not every refusal is restored. Two other forms of D46's case still give
the Go command's error first, measured by the code review of `614914c` on
2026-10-25 and relayed from its log, offline with `GOENV=off` and
`GOWORK=off`, the `go` on the path under `GOTOOLCHAIN=local`, its version
not recorded: on a vendored module declaring go 1.24, an `-overlay`
replacing go.mod by a file that does not exist gives "go mod edit -json
missing.mod: go: open missing.mod: no such file or directory", and one
replacing it by a directory "go mod edit -json somedir: go: read somedir:
is a directory", from `41aefb2` and `614914c` alike, where `ca80644` gave
D46's refusal. Each exits 2 with the tree unchanged, and on the same
module without `vendor/` all three binaries give D46's refusal. The log
holds the exit status, the first line of standard error and the tree's
state, and not standard output; that no result is produced is read from
`Collect`, which returns none with the read's error. Not repaired: a single `-modfile`
naming a missing file still gives, on a vendored module, the Go command's
"open missing.mod: no such file or directory" from the read in place of
`Resolve`'s "reading missing.mod named in GOFLAGS", as `41aefb2` did;
measured with binaries from `ca80644`, `41aefb2` and the repair, all
exiting with no result, the order unchanged on a module without `vendor/`.
Nor is a single `-modfile` naming a directory, measured by the code review
of `614914c` and relayed from the same log under the same conditions: on
the vendored module `ca80644` gives `Resolve`'s "reading adir.mod named in
GOFLAGS: read …/adir.mod: is a directory", and `41aefb2` and `614914c` the
Go command's "go: read adir.mod: is a directory" from the read, each
exiting 2 with the tree unchanged; on the module without `vendor/` all
three binaries give `Resolve`'s. Exit status, standard error and tree
state are from the log; that no analysis result is produced is read from
`Collect`, as above, standard output not having been captured.

Comment follow-ups, outside this record's repair, which changes no code.
The code review of `4682031` (2026-10-25) noted three comments; the
semantic review of the same commit noted the first:

- `internal/collect/vendormode_test.go`, above
  `TestRefusalsOnAVendorTreeAreDepMags`: "The refusals that need no
  detected mode come before the directive query". By reading `Collect`,
  the directive read precedes `Resolve` and D46's check on a vendored
  module, as corrected above.
- `internal/collect/collect.go`, above `declaredDirectives`, and
  `internal/collect/goflags_test.go`, above
  `TestNonGraphGoflagsReachTheGoCommand`: "no entry the collection preserves
  acts on a read" and "no preserved entry acts on a read". The code
  review's point is that both cite this entry, which now records `-n` and
  `-x` as defined for `go mod edit` and leaves unexamined whether the rest
  of the Go command acts on them; that a flag is recognised does not by
  itself show it changes the directives these queries return, and nothing
  here establishes the comments false.
- `internal/collect/collect.go`, in `overlaid`: "a deletion: the Go command
  finds no file and refuses". The code review's point is that the directive
  read is then told of go.mod on disk with GOFLAGS blank, as the command
  log of the code review of `614914c` shows; by reading `declaredDirectives`, that read carries no
  overlay, and the refusal on a deletion is D46's (`overlayMovesDiscovery`).

Write observations. Read from `cmd/go/internal/modcmd/edit.go` and
`cmd/go/internal/workcmd/edit.go` (go1.27.1): edits are applied to the
parsed file in memory, and with `-json` or `-print` the command prints and
returns before its only write (`lockedfile.Transform`, `WriteWorkFile`);
both flags together is refused; and the Go command applies GOFLAGS before
the command line (`cmd/go/main.go`), so the `-json` or `-print` DepMag passes
stands. Measured with go1.27.1 on the four layouts above, each run on a
fresh fixture with every file's existence and bytes captured before and
after, apart from DepMag: no GOFLAGS, and `-go=1.13`,
`-toolchain=go1.99.0`, `-module=example.com/other`,
`-require=example.com/y@v1.0.0`, `-droprequire=example.com/m`,
`-replace=example.com/y=./y`, `-exclude=example.com/y@v1.0.0`, `-fmt`,
`-godebug=panicnil=1`, `-print`, `-json`, `-json=false`, `-print=false`,
`-use=./z`, `-dropuse=.` and `-race`, each beside the layout's `-modfile`
or `-overlay`: 68 runs from the `41aefb2` binary and 68 from the repair's,
and no go.mod, go.sum, go.work, go.work.sum, `alt.mod`, `alt.sum`,
`ov.mod`, `ov.json` or vendor file was written, added or removed. From the
repair's binary all 68 recorded `vendor` and `"declared_go": "1.24"`. A
finite set of single flags on one toolchain; it does not show every
combination harmless, and the repair removes the route rather than relying
on it.

**§9's opening sentence, as the semantic reviewer read it.** Asked by the
owner before this repair, and relayed from that reviewer's interpretation
of 2026-10-25, not an owner ruling: "DepMag does not reimplement module
resolution, build-tag evaluation, vendor selection, or workspace semantics"
(`spec/depmag_spec.md:2698`) names the engines that resolve the graph, which
stay with the Go command, while §9.3's "vendor context detected ->
-mod=vendor" and §2.2.1's "vendor detection versus `-mod`" assign the mode
DepMag passes, and records, to DepMag; the three came in one commit,
`7b40d43`. A native query was found absent, and passing no `-mod` was
found to fail the recorded `module_mode` (§2.2, §7.6, §8.4) and the
conflict rule, so the mirror is what present Go leaves. Any conflict read
into the sentence would fall on accepted behaviour, `resolveMode`, the
`-mod` DepMag passes and D48's refusals, as much as on this repair. The
reviewer found no material conflict, and named one point for the owner:
"vendor context" (§9.3) and "vendored repository" (§11) are not defined,
and the reading that a vendor directory the Go command does not use is no
vendor context rests on §9.3's "the one that project actually builds"
rather than on a definition.

### D53 — In workspace mode the collection writes go.work.sum

§9.3: "Analysis never modifies the repository." In workspace mode the Go
command, under DepMag's own `-mod=readonly`, neither requires a module's
checksum nor refuses to write it. By reading go1.27.1 (the semantic review
of `aa90e49`, checked by both reviews of `f92d022`): `commitRequirements`
in `modload/init.go` writes the workspace's sums (`return
ld.Fetcher().WriteGoSum(ctx, keepSums(…), mustHaveCompleteRequirements(ld))`),
and `mustHaveCompleteRequirements` is false in workspace mode (`return
cfg.BuildMod != "mod" && !ld.inWorkspaceMode()`), so `WriteGoSum` is not
read-only there and does not return `ErrGoSumDirty`; readonly's refusal of
a missing go.sum entry applies only outside workspace mode (`modload/import.go`: `cfg.BuildMod == "readonly" &&
!ld.inWorkspaceMode()`). So enforcing readonly, D48's lead, would not stop
it. The project treats go.work.sum as module state (`Makefile`'s
`MODULE_FILES`, `internal/collect/collect_test.go`'s module-file case).

Measured by the semantic review of `aa90e49`, offline, with a private
module cache holding `example.com/x v1.0.0`, in a committed git repository
whose go.work is `go 1.24` and `use ./app`, `app/go.mod` requiring
`example.com/x v1.0.0`, `app/go.sum` holding only that module's `/go.mod
h1:` line:

- Inherited from `main`: with `app/cmd/app/main.go` importing
  `example.com/x/p` and no GOFLAGS, `GOWORK= depmag surface --json
  ./cmd/app` run from `app/` exits 0 with `?? go.work.sum`, holding the
  module's `h1:` line, with binaries built from `d18ff23` and `aa90e49`.
- Introduced by the candidate that fixed D31: with `main.go` importing
  nothing and `app/ov.json` replacing it with a file that imports
  `example.com/x/p`, `GOFLAGS=-overlay=<abs app/ov.json>` exits 0 with the
  tree clean from `d18ff23`, which never applied the overlay (D31), and
  with `?? go.work.sum` from `aa90e49`; the same with `--tests=include`,
  and with the overlay named relatively, where `d18ff23` exits 2 (D26).

No inherited `-mod` is involved: the write happens under DepMag's own
`-mod=readonly`, and in workspace mode the Go command refuses `-mod=mod`
(D48), so D48's pair does not reach it. The candidate's route is the pair
of a go.work in use and an applied `-overlay`. On the owner's ruling of
2026-10-07 (D48) that a write into a tracked file must close by refusing
the pair that makes it, the candidate refuses a go.work in use together
with an `-overlay`, exit 2, naming both sources (`conflicting workspace
mode: go.work (detected) says "on", GOFLAGS says "-overlay"`), before any
Go command runs on the graph. Chosen over a narrower condition because the
write's other condition, a checksum missing for a module the overlaid load
needs, cannot be known before the load. What it costs: no overlay is
applied in workspace mode, so the go.work-in-use branches of D46's guard
are no longer reached through `Collect` (D46). Pinned by
`TestAnOverlayBesideModModOrAWorkspaceIsRejected` and
`TestAWorkspaceWithAnOverlayIsRefused`, whose fixture lacks no checksum, so
it pins the refusal and not the write. The inherited route, `main`'s, with
no GOFLAGS, has no pair and is not introduced by the candidate; it stayed
open until the repair below.

Known, from both reviews of `8230c5a`, not repaired: the refusal says
`go.work (detected)` even when GOWORK names the file, and ends with the
generic conflict wording ("both change the analysed graph, so neither is
chosen") rather than the go.work.sum write it exists for or the way out
(`GOWORK=off`, or no `-overlay`); `TestAnOverlayBesideModModOrAWorkspaceIsRejected`
checks only that the message names `-overlay`; and comments describing an
`-overlay` read through `go work edit` (`internal/collect/collect.go`,
`internal/gotool/gotool.go`) are true of their functions but no longer
reached through `Collect` with a go.work in use. Both reviews found no
write into a tracked file the candidate makes and `main` does not, and no
wrong answer: a refused run prints nothing, and output for runs not refused
is byte-identical to `0ce41e8`'s (the semantic review of `8230c5a`).

**Fixed in the commit after `e20cf81`**, as an implementation repair against
§9.3, and moved here from *Open* by that commit. The refusal of a go.work in
use together with an `-overlay` above is unchanged. The reviews of `57e8a9c`
found two errors in that commit's protection; the commit after `57e8a9c`
repairs them (*Repaired after `57e8a9c`*, below), and the paragraphs before it
say where they describe `57e8a9c`. The reviews of `963e5dc` found the
protection changing how the Go command sees a checksum entry that is neither
a regular file nor absent; the commit after `963e5dc` refuses such an entry
(*Repaired after `963e5dc`*, below).

**What protects the file.** The file the Go command writes is the checksum
file of the go.work in effect: that file's path with `.sum` appended
(`SetGoSumFile(ld.workFilePath + ".sum")` in `modload/init.go`), so
`w.work.sum` for a `GOWORK` naming `w.work`. Before its first `go list` in
workspace mode, `Collect` writes an overlay of its own with one entry, that
file replaced by itself where it exists and deleted where it does not
(`protectWorkspaceSum`; at `57e8a9c`, replaced by itself either way; after
`963e5dc`, only where it is a regular file, any other entry refused), and
`gotool` passes it as a
command-line `-overlay` to every `go list` and to no other Go command: member
discovery, the load, both loads of `--tests=only`, and the per-pattern probe.
By reading go1.26.3, go1.26.8 and go1.27.1, whose `modfetch` lines quoted
here are the same (the `SetGoSumFile` line above is go1.27.1's; go1.26.3 and
go1.26.8 spell it `loaderstate.Fetcher().SetGoSumFile(loaderstate.workFilePath
+ ".sum")`, the code review of `57e8a9c`): an
overlaid checksum file is read from its replacement
(`os.ReadFile(fsys.Actual(file))` in `readGoSumFile`), here the file on disk,
or nothing where none is; and `WriteGoSum` refuses an update to an overlaid
one before writing (`fsys.Replaced(f.goSumFile)`, then
`base.Fatalf("go: updates to go.sum needed, but go.sum is part of the overlay
specified with -overlay")`, before `lockedfile.Transform`). The refusal comes
after the load, where the Go command would have written, not before it.
DepMag reads no record of the failed `go list`, exits 2 with no result, and
says `workspace checksum update refused` (at `57e8a9c`, not beside a pattern
matching nothing, below), naming the file by its base name and
that `--allow-download` does not permit the write; the overlay's path appears
in no diagnostic (`gotool.Error` drops it from the arguments and the
message). A user's `-overlay` is still refused in workspace mode before any
of this (`buildctx.Resolve`): it is graph input whose checksums cannot be
known before the load, and a command-line `-overlay` would replace it
unrecorded, which `Collect` refuses as an internal invariant should it ever
arrive. D46's guard protects something else, discovery: this entry names no
go.mod or go.work, lies below neither, and replaces no directory. Nothing of
the protection is recorded; `effective_context.overlay` stays null.

**Measured** with binaries built from `e20cf81` and from this repair by each
toolchain, run under the same toolchain with `GOTOOLCHAIN=local`, offline, on
the recorded shape (go.work `go 1.24` / `use ./app`, `app/go.mod` requiring
`example.com/x v1.0.0`, `app/go.sum` holding only its `/go.mod h1:` line,
`app/cmd/app/main.go` importing `example.com/x/p`, the module in a private
cache filled from a `file://` proxy, no GOFLAGS), `GOWORK= depmag surface
--json ./cmd/app` from `app/`, each pair from identical fresh files:

    toolchain  go.work.sum before        e20cf81                         repair
    go1.26.3   absent                    exit 0, created, x's h1: line   exit 2, absent
    go1.26.3   one unrelated line        exit 0, x's h1: line added      exit 2, unchanged
    go1.26.8   absent                    exit 0, created                 exit 2, absent
    go1.26.8   one unrelated line        exit 0, line added              exit 2, unchanged
    go1.27.1   absent                    exit 0, created                 exit 2, absent
    go1.27.1   one unrelated line        exit 0, line added              exit 2, unchanged

`app/go.mod` and `app/go.sum` were unchanged in every run. Run directly,
`go list -deps -json` and `go list -deps -test -json` write the file on each
toolchain, and `go env -json`, `go work edit -print` and `go list -m -json` do
not, even with `app/go.sum` absent; member discovery is protected all the
same, and no write from it has been seen. With the overlay passed by hand, on
each toolchain, `go list -deps` with and without `-test` and `go list -m
-json` print byte-identical output with and without it for a workspace whose
go.sum is complete, one whose content checksum is only in go.work.sum, and
one with no external module and no go.work.sum, the file left as it was; a
go.work.sum holding a wrong checksum still fails as `checksum mismatch`. On
each toolchain, `surface --json --tests=` each of `exclude`, `include` and
`only`, run from the first member of each of the 23 committed fixtures with
a go.work, prints the same output and diagnostic, with the same exit status
and the same files afterwards, from `e20cf81` and from the repair (207 runs,
two of the fixtures failing alike on both; no fixture embeds a file, so this
comparison could not see the first error below); so does a two-member workspace
with a go.work `replace`, recording both members and the replaced
directory.

**Workspaces still analysed**: go.sum complete and no go.work.sum, which stays
absent (at `57e8a9c`, except where a package beside the go.work embeds a
pattern matching that file's name, below); a content checksum only in go.work.sum, which is read; no external
module; two members and a replacement; a vendored workspace; and
`--allow-download` fetching source into an empty cache when the checksums
are present, writing nothing. With a checksum missing, `--allow-download` is
refused as the default path is.

**Temporary storage.** The overlay is a file in the directory the Go command
creates its own work directory in, `GOTMPDIR` as `go env` reports it, else
the system's temporary directory (`os.MkdirTemp(cfg.Getenv("GOTMPDIR"),
"go-build")` in `work/action.go`, read in go1.26.3 and go1.27.1), and is
removed when `Collect` returns. Measured on go1.26.3 and go1.27.1 with
`TMPDIR` naming a missing directory and `GOTMPDIR` usable, `e20cf81` and the
repair both analyse a checksum-complete workspace; on go1.27.1 with neither
usable, `e20cf81` exits 2 at `go env -json` (`go: creating work dir`), the
Go command's own failure. Where the file cannot be made, there is no result
and no retry without it: the run stops with `workspace checksum protection
could not be prepared`, the system's reason, and no path, and the
workspace's files are unchanged, measured by forcing the creation into a
missing directory. A workspace analysis therefore needs a writable temporary
directory that the Go command needs already; no environment has been found
where the Go command runs and the file cannot be made, so no new limitation
is measured, and none is excluded. A module analysis makes no such file.

**Pinned by** `TestAWorkspaceChecksumUpdateIsRefusedBeforeItIsWritten` (go.work.sum absent and
incomplete; each test policy; the workspace root; a work file named by
`GOWORK`; a path with a space), `TestAWorkspaceDownloadFetchesSourceAndWritesNoChecksumFile`,
`TestAWorkspaceIsNotAnalysedWithoutItsChecksumProtection`,
`TestTheChecksumProtectionIsMadeWhereTheGoCommandWorksAndRemoved`
(`internal/collect`), `TestAWorkspaceChecksumUpdateExitsTwoWithNoAnalysis`
(`cmd/depmag`) and `TestASumOverlayReachesGoListAndNoDiagnostic`
(`internal/gotool`); the controls
`TestAWorkspaceNeedingNoChecksumUpdateIsAnalysed`,
`TestAWorkspaceLoadFailureIsNotAChecksumRefusal` and
`TestAWorkspaceNeedsNoTemporaryDirectoryTheGoCommandLacks` pass on
`e20cf81` too, a missing package there leaving the files unchanged on both.
On each of go1.26.3, go1.26.8 and go1.27.1, against `e20cf81`'s production
code, every write subtest fails on its own before-and-after comparison,
`go.work.sum` (or `w.work.sum`) changed, with a result returned, and all pass
on the repair. Measured on go1.27.1 on copies of the repair: with no
protection, or with it only on `go list -m`, every write subtest fails on
that comparison; with `go.work.sum` protected beside a `GOWORK` naming
`w.work`, the two `GOWORK` cases do; with the run falling back to no
protection, the fallback test does.

**Limits.** Toolchains other than these three are not measured. Two routes
are protected without a test that would see them unprotected: member
discovery, which wrote nothing in any shape tried, and `--tests=only`'s
runtime load, which by reading cannot need a checksum the test-aware load
before it did not; removing either is caught only by the overlay's plumbing
test and by the count of one file per `Collect`. The diagnostic depends on
the Go command's message (*Recognising the refusal*, below). With
`GOTMPDIR` or the temporary directory inside the repository the file is
made there for the run's duration, where the Go command's work directory
also goes (D54's class). Windows is not measured.

**Repaired after `57e8a9c`.** Three corrections, each measured with binaries
built by go1.26.3, go1.26.8 and go1.27.1 from `e20cf81`, from `57e8a9c` and
from this repair and run under the same toolchain, `GOTOOLCHAIN=local`,
offline, each from identical fresh files, with the same result on all three:

- *An absent checksum file is deleted, not replaced by itself* (the semantic
  review of `57e8a9c`). The Go command lists an overlay entry whose
  replacement does not exist in its directory, so at `57e8a9c`, with no
  go.work.sum, a package beside the go.work with `//go:embed *` or
  `//go:embed go.*` failed (`pattern *: stat <W>/go.work.sum: no such file or
  directory`), which `NoMatch` read as a zero-match: on a workspace `use .`
  whose root package embeds and `cmd/app` imports it, `surface --json
  ./cmd/app` exits 0 from `e20cf81`, exits 2 from `57e8a9c` with `target
  matches no package: ./cmd/app`, and exits 0 from the repair with the same
  output as `e20cf81`, go.work.sum absent throughout; with go.work.sum present
  all three agree. Read directly with `go list -f '{{.EmbedFiles}}'`, the
  deletion entry leaves the embedded files as they are without any overlay,
  and the self-replacement of a present file does too, go.work.sum among
  them (a regular file; not so for a link or a directory, *Repaired after
  `963e5dc`*). Under either entry the Go command refuses the update, the recorded
  shapes (go.work.sum absent, and holding one unrelated line) refused with
  the file unchanged. Only a stat reporting the file missing selects the
  deletion; any other failure to inspect it refuses the analysis with
  `workspace checksum protection could not be prepared: inspecting
  go.work.sum: …`, which is a new refusal: a go.work.sum that is a link to
  itself, in a workspace needing no checksum, is analysed by `e20cf81` and
  refused here, the link left as it was. (So at `963e5dc`; after it, such a
  link is refused as a link, and an inspection failure has a diagnostic of its
  own, below.)
- *A refused update is not a zero-match* (the code review of `57e8a9c`).
  Beside a pattern matching nothing the Go command prints that pattern's
  `matched no packages` warning before its refusal, and `NoMatch` took the
  failure for a zero-match: with `./empty/...` matching nothing and
  `./cmd/app` needing a checksum, `surface ./empty/... ./cmd/app ./cmd/other`
  exits 2 from `e20cf81` with `target matches no package: ./empty/...` after
  writing go.work.sum, from `57e8a9c` with `target matches no package:
  ./empty/... ./cmd/app`, naming a pattern that resolves, and from the repair
  with the refused update, nothing written; in the reverse order alike. With
  the checksums complete, all three name `./empty/...` alone. `NoMatch` is
  now false wherever `SumUpdateRefused` is true.
- *A failed load that needs a checksum* (the fixture review of `57e8a9c`):
  `cmd/app` importing `nosuchstd` beside `example.com/x/p`, x's content
  checksum missing. `e20cf81` exits 2 (`target matches no package:
  ./cmd/app`, its own reading of `is not in std`) and creates go.work.sum;
  `57e8a9c` and the repair exit 2 with the refused update and write nothing.
  Under the protection the Go command reports the refusal alone, so the
  missing package shows only once the checksum is added.

On each toolchain the comparison with `e20cf81` was run again on the repair:
the 23 committed fixtures with a go.work and the three embed shapes above
(`*` and `go.*` with no go.work.sum, `*` with one), under `--tests=exclude`,
`include` and `only`, 234 runs, every one with the same output, diagnostic,
exit status and files afterwards.

**Recognising the refusal.** `SumUpdateRefused` keys on two things: the
`Overlay` field of the failed command's `gotool.Error`, set only when that
invocation was given the protection, which establishes that the protection
was in force; and the text `updates to go.sum needed, but go.sum is part of
the overlay` in its stderr, which establishes why it stopped. The exit status
is the Go command's ordinary 1 and nothing structured marks the refusal, so
the recognition rests on that text, checked against the Go command's own
refusal on go1.26.3, go1.26.8 and go1.27.1 by the tests that require
`ErrWorkspaceSumUpdate` and the file's name of each real refusal
(`wantSumRefusal` in `internal/collect/worksum_test.go`, and the stderr the
command test requires in `cmd/depmag/worksum_test.go`). Two limits, separate:
the Go command's prevention of the write does not depend on DepMag's
recognition, and DepMag's recognition and presentation of the reason do
depend on that text. Were it reworded, a refused update would be reported as
the Go command's own failure, or, beside a pattern matching nothing, as that
zero-match, naming a pattern that resolves; nothing would be written either
way. Simulated on go1.27.1 by changing the recogniser's expected text on a copy
of the repair (a simulation, not a measurement of any Go release): every real
refusal test then fails on that classification, the mixed-pattern one on the
zero-match, and the unmodified repair passes.

**A file that changes during the run.** The entry is chosen when `Collect`
inspects the file, before the Go command reads it, and nothing holds the file
in between. Measured on each toolchain with `go list` given the entry chosen
for one state after the file was changed: deleted as absent, then created
holding the needed checksum, the update is refused where an unprotected load
succeeds; created without it, refused where an unprotected load rewrites it;
created, the checksums complete elsewhere, both succeed with the same
`-deps` output, but a `//go:embed *` beside the go.work then embeds the
file without the protection and not with it. Replaced by itself as present,
then removed, the update is refused where an unprotected load creates the
file, and a `//go:embed *` there fails as at `57e8a9c`. No protected run wrote
the file. The kind of entry (*Repaired after `963e5dc`*) is inspected at the
same moment, once, so it removes none of these: by reading
`protectWorkspaceSum`, not measured, a link or directory put there after the
inspection is not seen. Changes during the run are not always detected, not
always refused, and not shown harmless.

**What the evidence is.** The before-and-after captures read each file's
contents, or its absence, before the first analysis and after it; they show
the final state and do not by themselves tell a prevented write from a
write undone. That the write is prevented rests on reading the Go command's
guard before its write (`fsys.Replaced(f.goSumFile)` ahead of
`lockedfile.Transform` in `modfetch/fetch.go`, the lines quoted above), in
go1.26.3, go1.26.8 and go1.27.1 only. That DepMag recognises the refusal
rests on the tests above, on those three toolchains only.

**Pinned**, besides the tests above, by
`TestAWorkspaceWithAnEmbedBesideItsWorkFileIsAnalysed`,
`TestTheChecksumProtectionLeavesTheGoCommandsViewAsItIs`,
`TestAChecksumRefusalBesideAPatternMatchingNothingIsReportedAsTheRefusal`,
`TestAFailedLoadNeedingAChecksumWritesNothing` and
`TestAChecksumFileThatCannotBeInspectedRefusesTheAnalysis`
(`internal/collect`), `TestAWorkspaceEmbeddingBesideItsWorkFileIsAnalysed`
and the mixed-pattern runs of `TestAWorkspaceChecksumUpdateExitsTwoWithNoAnalysis`
(`cmd/depmag`), and `TestARefusedChecksumUpdateIsNotAZeroMatch`
(`internal/gotool`). Against `57e8a9c`'s production code each of the
embed, view, mixed-pattern, classifier and inspection tests fails on its own
assertion, and against `e20cf81`'s the failed-load and mixed-pattern ones fail
on the file written; on go1.27.1, on copies of the repair, replacing an
absent file by itself fails the embed and view tests, letting `NoMatch` take
a refusal fails the mixed-pattern and classifier tests, and taking any stat
failure for absence fails the inspection test (at `963e5dc`, whose inspection
test used the link to itself).

**Repaired after `963e5dc`.** The reviews of `963e5dc` found that the
protection changed how the Go command sees a checksum entry that is neither a
regular file nor absent: `os.Stat` followed a link, so a live link or a
directory was replaced by itself and a dangling link deleted (the semantic and
code reviews of `963e5dc`). The rule since, which is a restriction of what
DepMag supports, authorized as such, and not a reproduction of the Go
command's behaviour: workspace checksum protection supports a regular file or
confirmed absence, and every other entry at the work file's path with `.sum`
appended is refused, exit 2 with no result, before any `go list` runs and
without opening it, as `workspace checksum file unsupported: go.work.sum is a
symbolic link; …` (or `a directory`, `a named pipe`, `a socket`, `a device`).
The entry is read with `os.Lstat`, so a dangling link is a link and not
absence; only `fs.ErrNotExist` selects the deletion, and any other failure to
inspect it is refused as `workspace checksum file could not be inspected:
<name>: <reason>; …`, which names the inspection rather than the temporary
directory. A failure to make the protection's file still reads `workspace
checksum protection could not be prepared`. Only that one entry is inspected:
a workspace root reached through a link, or a link elsewhere, is not refused
for it.

Measured with binaries built by go1.26.3, go1.26.8 and go1.27.1 from
`e20cf81`, from `963e5dc` and from this repair, run under the same toolchain
with `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, `GONOPROXY=none`,
`GOPRIVATE=` empty and no GOFLAGS, `example.com/x` in a private cache filled
from a `file://` proxy, each from identical fresh files, `depmag surface
./cmd/app`; every row the same on the three toolchains. The `use .` shape is
the embed shape above with `root.go` embedding itself or `*`; the `use ./app`
shape is the recorded one, `app/go.sum` holding only x's go.mod line where a
checksum is needed. A link points by absolute path into a sibling of the
workspace directory, which resolves outside the analysis root and its member:

    go.work.sum                          e20cf81                          963e5dc                           repair
    regular, use . (control)             exit 0                           exit 0, same output               exit 0, same output
    absent, use ., embed *               exit 0                           exit 0, same output               exit 0, same output
    regular, checksum needed             exit 0, line added               exit 2, update refused            exit 2, update refused
    link, checksum needed                exit 0, line added to its file   exit 2, update refused            exit 2, unsupported
    dangling link, checksum needed       exit 0, its file created         exit 2, update refused            exit 2, unsupported
    link, checksums complete             exit 0                           exit 0                            exit 2, unsupported
    link, use ., embed *                 exit 2, cannot embed irregular   exit 0                            exit 2, unsupported
    dangling link, use .                 exit 0                           exit 0                            exit 2, unsupported
    dangling link, use ., embed *        exit 2, cannot embed irregular   exit 0                            exit 2, unsupported
    directory, use .                     exit 0                           exit 2, overlay maps … directory  exit 2, unsupported
    directory, checksum needed           exit 0, nothing written          exit 0                            exit 2, unsupported
    named pipe, use .                    not run                          not run                           exit 2, unsupported
    .sum name too long to inspect        exit 0                           exit 2, inspecting …              exit 2, could not be inspected

"Cannot embed irregular" is the Go command's `pattern *: cannot embed
irregular file go.work.sum`; `963e5dc`'s directory failure is `read .: overlay
maps child go.work.sum to directory`. The named pipe was run on the repair
only: the other two hand it to the Go command, which may block reading it.
The name too long is a work file named by `GOWORK` with a 255-byte name, so
that its name with `.sum` appended is refused by the file system
(`ENAMETOOLONG` on macOS). In every row the repair changed no file, link or
link destination; `go.work`, `app/go.mod` and `app/go.sum` were unchanged in
every run of all three.

The write outside the workspace, confirmed on each of go1.26.3, go1.26.8 and
go1.27.1 in those rows: in a case directory of the author's scratch, the
workspace in `ws/`, go.work.sum a link to `shared/go.work.sum`, a sibling of
`ws/`, holding one unrelated line, the link's real path checked outside the
real path of `ws/`. `e20cf81` exits 0 with a result and adds x's `h1:` line to
`shared/go.work.sum`, the link left a link to it; through a dangling link to
`shared/missing.sum` it creates that file holding the line. `963e5dc` already
prevented both. Its inspection was `os.Stat`, which follows the link
(`if _, err := os.Stat(sum); errors.Is(err, fs.ErrNotExist) {` at `963e5dc`,
read in its source), so the live link, whose destination existed, was
replaced by itself, and the dangling link, reported missing, was deleted
from the Go command's view; either way the link's path was in the overlay.
Measured, the Go command refused the update, exit 2, link and destination
unchanged, the dangling one's still absent. (Corrected: this sentence said
both links were replaced by themselves, true of the live one only, the
semantic and code reviews of `af3c04b`.) The repair keeps that, refusing earlier, and
adds what `963e5dc` lacked: the Go command is no longer handed a view of the
entry different from its own. At `963e5dc` a link beside a `//go:embed *` was
analysed where the Go command alone rejects it, and a directory failed the
analysis with an overlay error the user never supplied. Not every link writes:
only where the load needs a checksum added.

The cost is compatibility. Layouts that `e20cf81` analyses are refused: a
go.work.sum that links to a shared checksum file, with checksums complete or
not; a dangling link; a directory; and a checksum file whose name cannot be
inspected. Not every one of these refusals begins here; by the table above,
each against `e20cf81`, `963e5dc` and the repair:

- refused first by the repair, which `963e5dc` analyses: a link with
  checksums complete, a dangling link where no checksum is needed, and a
  directory where a checksum is needed;
- already refused at `963e5dc`, the repair now refusing it earlier and
  explicitly as an unsupported entry: a directory in the `use .` shape, which
  failed there with the overlay error `read .: overlay maps child go.work.sum
  to directory`, and a link or dangling link where a checksum is needed,
  refused there as the update (`e20cf81` analysing these by writing outside
  the workspace, above);
- already refused at `963e5dc`, with the same outcome and a reworded
  diagnostic: the checksum file whose name cannot be inspected.

(Corrected: this paragraph credited `963e5dc` with the last refusal only, the
code review of `af3c04b`.) The links beside `//go:embed *` are not on this
list: the Go command and `e20cf81` reject them, and it was `963e5dc` that
analysed them. A workspace keeping its checksums in a shared file through a
link is not analysed. The benefit is that no entry the protection does not
understand reaches the Go command through it.

Pinned by `TestOnlyARegularChecksumFileOrNoneIsSupported` (a regular file,
absence, a live and a dangling link each with and without `//go:embed *`, a
directory, and a named pipe where `mkfifo` exists, opened by nothing; no
socket or device is made), `TestAChecksumLinkOutsideTheWorkspaceIsRefusedAndLeftAsItWas`,
`TestAChecksumFileThatCannotBeInspectedRefusesTheAnalysis`, now on the name
too long, and `TestAMissingDirectoryUnderTheProtectionIsAZeroMatch`
(`internal/collect`), and `TestAChecksumLinkExitsTwoAndChangesNeitherLinkNorDestination`
(`cmd/depmag`). On go1.27.1, on copies of the repair, each caught on a test
assertion and the unmodified copy passing: following a live link to its file
fails the live-link subtests and both outside-link tests, which get the
update refusal instead; taking a dangling link for absence fails the
dangling-link subtests; letting any entry that is not a regular file through
fails every such subtest and both outside-link tests; and turning `NoMatch`
off wherever the protection is in force fails the missing-directory test and
`TestARefusedChecksumUpdateIsNotAZeroMatch`.

The protected missing directory (the fixture review of `963e5dc`): with the
checksums complete, `./nosuch ./cmd/app` and `./cmd/app ./nosuch` make the Go
command fail the whole invocation under the protection (`stat ./nosuch:
directory not found`), and that is classified as the zero-match it is:
`target matches no package: ./nosuch`, nothing else named and nothing
written, from `e20cf81`, `963e5dc` and the repair alike on each toolchain.
With the mixed-pattern refusal test it tells a refused update from an ordinary
failed pattern under the protection.

**§7.6, the owner's clarification (relayed, 2026-10-24).** §7.6 has every
output carry "the identity of any `-modfile` or `-overlay` in effect", and the
protection is an `-overlay` in effect on every workspace `go list` while
`effective_context.overlay` stays null. Read with §2.2, which lists the
overlay among the graph-affecting inputs, and §2.2.1, whose `-overlay` is a
`GOFLAGS` setting that may change the graph, the protection is not such an
input; until 2026-10-24 this record left to the owner whether §7.6's "any"
reaches it, and proposed no wording. The owner's direction, relayed to the
candidate through the session brief dated 2026-10-24, is an interpretation:
neither the specification nor an Accepted ADR is edited, and no separate
owner-authored decision record exists. Quoted from the brief:

> §7.6's reference to modfile and overlay identities is read through §§2.2
> and 2.2.1: it concerns files carried as graph-affecting inputs in the
> effective context. DepMag's derived checksum-write guard, for a regular
> checksum file or genuine absence that remains stable during acquisition,
> is an acquisition mechanism rather than such an input. It is therefore not
> recorded as a user-overlay identity.

Its limits, as the brief states them. It does not authorize omitting a
user-supplied or any other graph-affecting overlay. It does not establish
atomic acquisition, or that file visibility is preserved when the checksum
entry changes during a run, and the counterexamples measured for that remain
valid ("Changes during the run are not always detected" (`docs/implementation/DEFECTS.md:#`)).
It is about go1.26.3, go1.26.8 and go1.27.1, the toolchains measured; others
are unverified, not shown to fail. It does not make every overlay DepMag
generates an acquisition mechanism. How §7.6 applies where the entry changes
during the run is not settled by it. A later clarification of §7.6's own
wording, the owner's alone, may make the effective-context qualification
explicit; none has been made. The clarification is not acceptance of this
candidate.

**What the output carries**, separately from that reading, established by
reading the serialization and the control flow, not by a new run. The
protection's file reaches the Go command only through the runner
(`listRunner.SumOverlay, listRunner.SumFile = sumOverlay, env.GOWORK+".sum"`
in `Collect`), and the result's context is not given it: its `Overlay` is
set only from an inherited `-overlay` (`if c.Overlay, err = fileRef(o,
gf["overlay"]); err != nil {` in `buildctx.Resolve`), which a workspace
analysis refuses. The public document's field is
``Overlay *fileDoc `json:"overlay"` `` in `contextDoc`
(`internal/report/document.go`), filled
by `newContextDoc` as `Overlay: newFileDoc(c.Overlay)`, with no `omitempty`,
which is on the internal `buildctx.Context` tag and not this one. So a
successful workspace result under the protection emits
`effective_context.overlay: null`, and the human scope block, which prints
an overlay only `if ctx.Overlay != nil {` (`internal/report/scope.go`),
prints none for it. That value is emitted whether or not the entry stayed
stable during acquisition: nothing certifies stability, and no other value is
chosen when a change happens. A refused run prints no result, so there is no
other value of the field for it. The clarification above is a reading of this
unchanged field, not a condition on emitting it. `overlay: null` is
therefore not evidence that no protection overlay was used, that the entry
stayed stable, or that file visibility was preserved during a concurrent
change; and where a change during the run alters the Go command's view, what
the field means there, and whether it is enough, is not established by the
clarification of stable inputs. The changes during the run above were
measured with `go list` given the protection's entry, not as full DepMag
runs with their JSON.

### D48 — An inherited `-mod=mod` makes the collection write go.mod or go.sum

§9.3: "Analysis never modifies the repository. The collector writes neither
`go.mod` nor `go.sum`." First relayed from both reviews of `9c40921`;
measured since, with a binary built from `d18ff23`, in a scratch module
whose go.mod is `module example.com/m` with no `go` directive: `GOWORK=
GOFLAGS=-mod=mod depmag surface ./cmd/app` exits 0 and adds a blank line
and `go 1.27.1` to go.mod. The reviews of `219a913` measured the same with
binaries built from `d18ff23` and from that commit, and the semantic review
of `d6599b5` with one built from that commit. Older than the
candidate that fixed D31; shipping on `main`.

Before `68bbf11`, the candidate moved which file is written; this paragraph
records that state. With the `-modfile` applied, an inherited `-mod=mod` writes the `-modfile`, the file the Go command
itself writes under the same GOFLAGS, where `main` writes go.mod, which the
Go command would not touch. Which is written depends on which lacks a `go`
directive. Measured on D32's scratch module under `GOWORK= GOFLAGS="-mod=mod
-modfile=alt/alt.mod" depmag surface ./cmd/app`, with binaries built from
`d18ff23` and from `84cfa5d` (this author, and the code review of `ac18e20`)
and from `f7e112f` (both reviews of `f7e112f`): with only `alt/alt.mod`
lacking one, `d18ff23` writes nothing and the candidate adds `go 1.27.1` to
`alt/alt.mod`; with only go.mod lacking one, `d18ff23` writes go.mod and the
candidate writes nothing; with both lacking one, `d18ff23` writes go.mod and
the candidate `alt/alt.mod`, as the Go command does. The record of such a
first run is inconsistent: the `modfile` digest is of the content before the
write, and `declared_go` is null where a second identical run records
`"1.27.1"`. The owner first ruled on 2026-10-07 that this did not block
the candidate that fixed D31, D48's breach relocated onto the file the Go
command uses, not a new class. That ruling is overtaken by the owner's
later ruling of the same day, on which the candidate refuses the pair
(below).

The fix the owner names is enforcing what §9.3 already requires; as a
lead, not a diagnosis, §9.3 also says "Where an inherited `GOFLAGS`
setting disagrees with the detected mode, the invocation is rejected per
§2.2.1 rather than resolved by precedence." An inherited `-mod=mod` against
a detected `readonly` may be an unenforced conflict (`resolveMode` rejects
only a disagreement with vendor mode), and the write downstream of it.

The owner directed on 2026-10-07 that the fix be made in the candidate that
fixed D31, on the condition that enforcing it break no existing test or
legitimate invocation. Verified first, in a scratch copy, rejecting any
inherited `-mod` other than the detected mode: `TestOfflineContractPreventsRequests`
(`internal/collect/offline_test.go`) sets `GOFLAGS=-mod=mod` so that its
control, with downloads allowed, reaches a canary proxy, and under
`-mod=readonly` the Go command refuses with `missing go.sum entry` and
fetches nothing (measured on `missingdep`); with the rejection, that
control fails where it runs, by reading (Resolve refuses, the canary is
never reached, and the test fails; the semantic review of `4d5f43b`). It skips in a sandbox without a loopback
listener, so the rest of the suite passed there. Stopped and reported, as
directed; not enforced.

**For whoever takes this defect: why enforcing §9.3's rule wholesale breaks
the offline contract's control.** Only `-mod=mod` gets past a missing go.sum
entry outside workspace mode (D53): under `-mod=readonly` the Go command
refuses (`missing go.sum entry for module providing package`) without
fetching, with `--allow-download` or
without, measured on `missingdep` with a `file://` proxy. Rejecting every
inherited `-mod` that disagrees with the detected mode therefore stops
`TestOfflineContractPreventsRequests`'s control from reaching its canary;
rewriting that control is its own work, and the owner ruled it left alone.

**What the candidate that fixed D31 does, on the owner's ruling of
2026-10-07.** It refuses an inherited `-mod=mod` together with a `-modfile`,
exit 2, naming both sources (§2.2.1: "vendor detection versus `-mod` — the
invocation is rejected with exit code 2, naming both sources"): the
`-modfile` write it had introduced needs both flags (measured with a
binary built from `bffe32d` on D32's module in a git repository, with
`alt/alt.mod` lacking a `go` directive: `-mod=mod` alone and `-modfile`
alone leave `git status` clean, the pair leaves ` M alt/alt.mod`). Pinned by
`TestModModWithAModfileIsRejected` (`internal/buildctx`), which also lets
`-mod=mod` alone through, and `TestModModWithAModfileWritesNothing`
(`internal/collect`), which fails without the refusal on both its counts.
What it does not do: the general non-enforcement of "Where an inherited
`GOFLAGS` setting disagrees with the detected mode, the invocation is
rejected per §2.2.1" remains, inherited from `main`, and with it `main`'s
write of go.mod under `-mod=mod` alone, and of go.sum, which §9.3 names
too, where `-mod=mod` alone lets the Go command add a missing entry (found
by the code review of `4d5f43b`; measured by both reviews of `3d4edd7`,
with binaries built from `d18ff23` and `3d4edd7`: a module whose go.sum
lacks a required module's `h1:` lines, that module in the module cache,
exits 2 with "missing go.sum entry" with no GOFLAGS and exits 0 with
` M go.sum` under `GOFLAGS=-mod=mod`, offline).

**The owner's ruling of 2026-10-07 on §9.3.** "Modifies the repository"
means content the project tracks; its second sentence gives the instances,
"The collector writes neither `go.mod` nor `go.sum`." Toolchain cache and
index state is not content. A write into a tracked file (go.mod, go.sum,
go.work.sum) must close, by refusing the pair that makes it. On that ruling,
from the commit after `0ce41e8`, the candidate also refuses an inherited
`-mod=mod` together with an `-overlay`, exit 2, naming both sources
(§2.2.1, as above), before any Go command runs on the graph. Pinned by
`TestAnOverlayBesideModModOrAWorkspaceIsRejected` (`internal/buildctx`) and
`TestModModWithAnOverlayWritesNothing` (`internal/collect`), which fails
without the refusal on both its counts. Verified first:
`TestOfflineContractPreventsRequests` sets `GOFLAGS` to `-mod=mod` alone
(`internal/collect/offline_test.go`: `t.Setenv("GOFLAGS", "-mod=mod")`),
and no test then set `-mod=mod` together with `-overlay` (the two that do
now, `TestModModWithAnOverlayWritesNothing` and
`TestAnOverlayBesideModModOrAWorkspaceIsRejected`, came with the refusal).
The rest of this
entry records the writes that refusal closes, as measured before it.

Until then, an inherited `-mod=mod` beside an `-overlay`
wrote go.mod or go.sum where `main` does not, the same shape as the pair refused,
since `main` never applied the overlay (D31). Measured by the semantic
review of `4d5f43b` in a committed git module whose go.mod is `module
example.com/m`, `go 1.24` and `replace example.com/dep => ./depA` with no
`require`, `depA` a module providing `example.com/dep`, `cmd/app/main.go`
importing nothing, and `ov.json` replacing it with a file that imports
`example.com/dep`: under `GOWORK= GOFLAGS="-mod=mod -overlay=ov.json"
depmag surface --json ./cmd/app`, a binary built from `d18ff23` exits 0
with the tree clean, and ones built from `ceea87f` and `4d5f43b` exit 0
with ` M go.mod`, a `require example.com/dep
v0.0.0-00010101000000-000000000000` added, offline, since the replacement
is local. With binaries built from those two, `-overlay` alone exits 2
("replaced but not required") and `-mod=mod` alone exits 0, both leaving
the tree clean; `d18ff23` exits 0 under each. `GOPROXY=off` `go list -deps`
under the same GOFLAGS writes the same line. Both reviews of `3d4edd7`
reproduced it, and with a binary built from `3d4edd7`.

The go.sum write, measured by the semantic review of `3d4edd7`: in a
committed git module whose go.mod requires `example.com/x v1.0.0`, whose
go.sum holds only that module's `/go.mod h1:` line, with the module in the
module cache, `cmd/app/main.go` importing nothing and `ov.json` replacing it
with a file that imports `example.com/x/p`, `GOWORK= GOFLAGS="-mod=mod
-overlay=ov.json" depmag surface --json ./cmd/app` exits 0 with the tree
clean from `d18ff23` and with ` M go.sum`, the module's `h1:` line added,
from `3d4edd7`, offline, since the offline contract sets `GOSUMDB=off`.
With `3d4edd7`, `-overlay` alone exits 2 ("missing go.sum entry") and
`-mod=mod` alone exits 0, both leaving the tree clean.

The reason `-mod=mod` alone is let through, the offline contract's
control, uses no overlay, so it does not cover these cases. By reading, the
overlay is the only graph-affecting input besides `-modfile` that `main`
did not apply; the non-graph entries the candidate also passes on, which
`main` did not, set in the module loader only printing (`-v`, `-x`) and the
module cache's permissions (`-modcacherw`), and the two Go commands it now
runs under the resolved GOFLAGS, which `main` ran under a single space,
`go mod edit -json` and `go work edit -print`, only print (the semantic review
of `3d4edd7` and both reviews of `aa90e49`, reading go1.27.1). Both reviews
of `f92d022` found no difference in go.mod or go.sum between binaries built
from `d18ff23` and `f92d022`, on committed modules lacking a `go`
directive (with a main package and a test, and with a test-only main
package) or lacking a required module's `h1:` line (imported directly, and
only from a test), with each of the thirteen preserved entries alone and
beside `-mod=mod` (`-buildvcs` as true, false and auto; `-pkgdir` inside the
repository), under `--tests=exclude`, `include` and `only`, reproduced by
both reviews of `74c240e`; the semantic review of `aa90e49` found no
difference with `aa90e49` for each entry beside `-mod=mod` and under
`--tests=include` and `only`. `.git/index` does differ (D50). In workspace mode
`-mod=mod` is refused by the Go command (`-mod may only be set to readonly
or vendor when in workspace mode`), the tree clean.

The overlay need not change anything for the write to happen: a relative
`-overlay` named from a directory other than the root, which `main` refused
for the root-relative read D26 records, now reaches the Go command, and
with it every write `-mod=mod` alone makes. Measured by the semantic review
of `aa90e49`: in a committed module whose go.mod is only `module
example.com/m`, with `cmd/ov.json` holding `{"Replace": {}}`, run from
`cmd/`, `GOFLAGS="-mod=mod -overlay=ov.json" depmag surface --json ./app`
exits 2 with a binary built from `d18ff23` (`reading ov.json named in
GOFLAGS: open <root>/ov.json: no such file or directory`), the tree clean,
and exits 0 with ` M go.mod`, `go 1.27.1` added, with one built from
`aa90e49`. So these are the whole of the `-mod=mod` writes to go.mod and
go.sum the candidate introduces: those the overlay's content causes, and
those of `-mod=mod` alone on runs `main` refused first, which name an
`-overlay` or a `-modfile` and so are refused as pairs. A go.work.sum write
without an inherited `-mod` is D53; a `.git/index` refresh is D50.

What remains open is inherited from `main` and not introduced by the
candidate: `main`'s write of go.mod and go.sum under `-mod=mod` alone, let
through for the offline contract's control, and the `--tests=only` failure
below.

Inherited from `main`, found by the code review of `f92d022`: in a
committed git module whose go.mod has no `go` directive (with a main
package, or a test-only main package), `GOWORK= GOFLAGS=-mod=mod depmag
surface --tests=only ./cmd/app` writes ` M go.mod` and then exits 2 with "depmag:
internal invariant violated (not a user error): the runtime load resolved
a different build context from the test-aware load", the two loads'
declared go versions differing (`"1.27.1"` against `""`); with binaries
built from `d18ff23`, `f92d022` and `74c240e` alike (both reviews of
`74c240e` reproduced it), and without GOFLAGS all exit 0 with the tree
clean. The first load's write changes what the second reads.

The inherited writes and this failure are filed, not ruled; the candidate's
own routes are refused, on the owner's ruling. This defect stayed open
until the repair below.

**Fixed at `1f23738`**, as an implementation repair against §2.2.1 and
§9.3, and completed by the commit after it, which moved the entry here
from *Open*. At `1f23738` the entry stayed under *Open*, as the brief for
that repair directed.

Detection and an inherited `-mod` are two inputs. With no inherited `-mod`,
`resolveMode` returns `vendor` where `vendorPresent` recognises a vendor
context and `readonly` otherwise, never `mod`. `vendorPresent` recognises
`vendor/modules.txt` at the analysis root; with a go.work in use it requires
that file to begin with the `## workspace` marker `go work vendor` writes,
since the Go command ignores the directory without it. A false result
therefore does not mean there is no vendor directory. Only an inherited
`-mod=mod` yields `mod`, so that setting disagrees with the detected mode
in every run, and under it the Go command can write go.mod or go.sum.

`1f23738` refused it against a detected `readonly` in `Resolve`, before
`go list` or any other Go command runs on the graph: exit 2, then worded
`conflicting module mode: no vendor/ (detected) says "readonly", GOFLAGS
says "mod"`. That subsumed the pair refusals above; beside a `-modfile` or
an `-overlay` the GOFLAGS source still names it (`GOFLAGS, beside
-modfile`). Against a detected `vendor`, `resolveMode` already refused it.
An inherited `-mod=readonly` agrees and runs as before.

Measured with binaries built from `98937e6` and from `1f23738`, go1.27.1
darwin/arm64, on committed git modules written for the purpose under
`GOWORK=`, each run followed by `git status --porcelain`. A module whose
go.mod is `module example.com/m` alone: `depmag surface ./cmd/app` exits 0
with the tree clean from both; under `GOFLAGS=-mod=mod`, `98937e6` exits 0
with ` M go.mod` (`go 1.27.1` added) and `1f23738` exits 2 with the
refusal, the tree clean. The same module with a test in `cmd/app`, under
`--tests=only`: with no GOFLAGS both exit 0, clean; under `-mod=mod`,
`98937e6` writes ` M go.mod` and exits 2 with the internal invariant
failure above, and `1f23738` exits 2 with the refusal, clean. A module
requiring `example.com/x v1.0.0`, that module in a private module cache
and go.sum holding only its `/go.mod` line: with no GOFLAGS both exit 2
with "missing go.sum entry", clean; under `-mod=mod`, `98937e6` exits 0
with ` M go.sum` (the module's `h1:` line added) and `1f23738` exits 2
with the refusal, clean, with `--allow-download` as without it.

Pinned in `internal/collect` by `TestModModIsRefusedBeforeGoModIsWritten`,
`TestModModIsRefusedBeforeATestsOnlyLoadWritesGoMod` and
`TestModModIsRefusedBeforeGoSumIsWritten`, each with a control of the same
module and no GOFLAGS, the files' bytes read from disk before and after
each run; and in `internal/buildctx` by `TestModModIsRejectedAlone`, while
`TestModModWithAModfileIsRejected` refuses `-mod=mod` alone where it let it
through before. Run with `98937e6`'s `internal/buildctx/buildctx.go`
restored and the new tests in place, each `internal/collect` regression
fails at its assertions with its control passing: go.mod or go.sum
rewritten, and a result returned or, under `--tests=only`, the internal
invariant failure.

`TestOfflineContractPreventsRequests` no longer sets `-mod=mod`. Both its
runs are in readonly mode, on a copy of `missingdep` given a go.sum whose
lines for `example.com/absent/pkg v1.4.2` are well-formed placeholders,
since the module does not exist and the fetch fails at the canary before
anything is verified; under a module cache of the test's own that starts
empty, checked still to lack the module before the subject runs. Measured
on `1f23738`: the control's fetch reached the canary with 2 requests and the
subject made none; with `GOPROXY=off` removed from `gotool.Offline` the
subject made 2 and the test failed. The two requests, measured on the
change committed as `b3125bf` with the canary logging each request in a
scratch copy, are `GET
/example.com/absent/pkg/@v/v1.4.2.zip` and `GET .../@v/v1.4.2.mod`, each
answered 404, as the canary answers every request. The successful fetch is
`TestAnAllowedDownloadFetchesSourceAndWritesNoModuleFile`: with
`--allow-download`, go.sum complete and an empty module cache, readonly
mode fetches `example.com/x` from a `file://` proxy the test writes and
analyses it, go.mod and go.sum unchanged.

**The follow-up at `b3125bf`: forced vendor mode, and an unknown mode.**
`1f23738` left one disagreement unrefused: an inherited `-mod=vendor` where
detection selects `readonly`. The brief for `1f23738` both required that
"an inherited module-mode setting conflicting with the detected mode must
be rejected" and limited the repair to "the unsafe -mod=mod route"; the
owner's session brief of 2026-10-23, relayed to the author of `b3125bf`,
put the forced-vendor case in scope, as §9.3's existing rule and no new
semantics.
Measured with a binary built from `1f23738`, offline, on committed git
modules: on the module whose go.mod is `module example.com/m` and `go
1.24`, `GOFLAGS=-mod=vendor depmag surface --json ./cmd/app` exits 0 and
records `"module_mode": "vendor"`, the tree clean; the same under
`--tests=only`, and under `--allow-download` with `GOPROXY` an empty
`file://` proxy; and from a member of a go.work with no vendor directory.
Detection had selected `readonly`; the Go command ran under `-mod=vendor`,
since `GoFlags` passes on the resolved mode; and the context recorded
`vendor`, which is what ran. The defect was the missing refusal, not a
missing or wrong context value. Whether forced vendor mode can write
go.work.sum in a workspace was not measured. Earlier, as the entry at
`1f23738` recorded, forced vendor mode wrote nothing where measured, with
binaries built from both `98937e6` and `1f23738`: on the module without a
`go` directive it exited 0 with `module_mode` `vendor`, and on the module
requiring `example.com/x` whose go.sum holds only its `/go.mod` line it
exited 2 with the Go command's "inconsistent vendoring", the tree unchanged
on each. The code review of `b3125bf` measured the first again with a
binary built from `98937e6`.

The same binary refused an unknown inherited value, `-mod=bogus`, as
`unknown module mode "bogus" in GOFLAGS` where detection selects
`readonly`, but where it selects `vendor` reported it as an ordinary
disagreement, `conflicting module mode: vendor/ present says "vendor",
GOFLAGS says "bogus"`.

`b3125bf` completes the rule in `resolveMode`. It establishes that an
inherited value is one the Go command knows (`readonly`, `vendor`, `mod`)
before comparing it, and refuses any other as unknown, naming it, in
either detected context; then refuses any known value that differs from
the detected mode, exit 2, naming both: `conflicting module mode: vendor
detection says "readonly", GOFLAGS says "vendor"`. "Vendor detection" is
§2.2.1's own term, and replaces `no vendor/ (detected)` and `vendor/
present`, which named a directory where detection decides a context. The
`-mod=mod` refusal moved from `Resolve` into the same comparison, with its
`beside -modfile` and `beside -overlay` naming kept. Measured with binaries
built from `1f23738` and from the change committed as `b3125bf`, offline:
with no detected vendor context, `-mod=vendor` exits 0 as above from
`1f23738` and exits 2 with that conflict from the latter, under `surface`,
`--tests=only`, `--allow-download` and from the workspace member, the tree
clean in each;
`-mod=bogus` with a detected vendor context (a committed copy of
`vendored`) exits 2 with the disagreement from `1f23738` and with
`unknown module mode "bogus" in GOFLAGS` from the latter. Unchanged
between them: no GOFLAGS or an agreeing mode runs, `readonly` or `vendor`;
`-mod=mod` against either, and `-mod=readonly` against vendor, exit 2.

Pinned by `TestInheritedModuleModeAgainstDetection` (`internal/buildctx`),
which runs each unset, agreeing, disagreeing and unknown inherited mode
against each detected mode; by `TestForcedVendorModeIsRefusedWithoutAVendorContext`
(`internal/collect`), over a module, `--tests=only`, `--allow-download`, a
workspace, and a workspace whose `vendor/modules.txt` lacks the marker, each
with a readonly control and the module and workspace files read before and
after; and by a download-permitted subject added to
`TestModModIsRefusedBeforeGoSumIsWritten`, confined to the test's own
`file://` proxy. Measured in scratch copies: with `1f23738`'s production
code and the new tests, every forced-vendor case fails at its assertion
(`result true, error = <nil>`) with its control passing, and the table test
fails on the forced-vendor rows and on `-mod=bogus` against vendor; the
download-permitted subject passes there, with the refusal's earlier
wording; and on the change committed as `b3125bf` with `Collect` changed
to drop `-mod=mod` from GOFLAGS when downloads are allowed, that subject
fails at its assertion, the run reaching the Go command's "missing go.sum
entry".

`TestForcedVendorModeIsRefusedBeforeTheLoad` (`internal/collect`), added
at `ab8a83f`, distinguishes one delayed refusal, and its name says more
than it detects. Its module requires `example.com/x`, go.sum complete, the
module in a cache of the test's own and no vendor directory. Its control,
with no GOFLAGS, analyses it in readonly mode with `example.com/x/p`
loaded, so the fixture loads; the Go command itself refuses it under
`-mod=vendor` as inconsistent vendoring, which the test checks first. Under
`-mod=vendor` the subject must receive the conflict, with no result and the
module files unchanged. It therefore fails on a refusal deferred past a
vendor-mode `go list` that returns the Go command's load error in place of
the saved conflict: the delayed-refusal mutant m10 of the fixture review of
`b3125bf`, on which it fails at its assertion with that error, its control
passing, while `TestForcedVendorModeIsRefusedWithoutAVendorContext` passes
on m10. Measured by the author of `ab8a83f`; both reviews of `ab8a83f`
measured the same, relayed, with all five routes of
`TestForcedVendorModeIsRefusedWithoutAVendorContext` passing on m10. So
that test cannot tell m10 from the accepted code, and
`TestForcedVendorModeIsRefusedBeforeTheLoad` can; neither establishes that
no graph load precedes the refusal (below).

Two delayed refusals survive it, each measured by the code review of
`ab8a83f` on 2026-10-24, go1.27.1 darwin/arm64, and relayed: m12, which
loads in readonly mode, where the load succeeds as the control shows, and
then returns the saved conflict; and m13, which loads in vendor mode and
returns the saved conflict before checking the load's error, discarding it.
The semantic review of `ab8a83f` measured a variant of the second kind
surviving alike. The test therefore does not establish that no Go command
loads the graph before the refusal.

That the implementation refuses before any load is a separate observation,
of what the code did and not of what the test covers: with a wrapper
logging each Go command in instrumented copies of the test, the code review
of `ab8a83f` saw the subject run only `go env -json` at that commit,
relayed.

D53 stayed open until the commit after `e20cf81`: in workspace mode the Go
command writes go.work.sum under DepMag's own `-mod=readonly`, and that
commit refuses the write (D53).

### D45 — A quoted `GOFLAGS` entry is applied by the Go command and neither recorded nor applied by DepMag

The Go command splits `GOFLAGS` with quoting (`quoted.Split`, in
`cmd/go/internal/base/goflags.go`); `parseGoflags` and `GoFlags` split it on
white space with `strings.Fields`, and a word that begins with a quote names
no flag to them. So `GOFLAGS="'-overlay=ov.json'"` is §2.2.1's hidden
`-overlay`: measured on D31's copy of `twotargets`, `go list -deps
./cmd/alpha` under it lists `onlybeta`, and `depmag surface --json
./cmd/alpha` records no overlay and does not reach `onlybeta`, with binaries
built from `d18ff23` (no `overlay` key) and from `6fa7258` (`"overlay":
null`). The semantic review of `76c61fe`
measured the same for `'-tags=a b'`. `go help environment` says entries
must not contain spaces, so quoting is the Go command's undocumented
behaviour. Older than this candidate. When filed, the choice between
refusing a `GOFLAGS` that contains a quote, a new exit-2 behaviour, and
parsing as the Go command does was left to the owner.

**Fixed** in `cf4a03d`, by refusing, on the owner's ruling of 2026-10-04:
fixing D31 activated it, since GOFLAGS entries now reach the Go command,
and a splitter mirroring the Go command's could not be checked against it
(§9; ADR-0003's lesson). A `GOFLAGS` entry containing a quote is refused,
exit 2, naming it. Measured with a binary built from `cf4a03d` on the same
copy of `twotargets`: `GOFLAGS="'-overlay=ov.json'" depmag surface
./cmd/alpha` exits 2 with `GOFLAGS entry '-overlay=ov.json' is quoted: the
Go command reads quoted entries, which DepMag does not, so the effective
context cannot be established; unquote it`. Reworded since, after the
semantic review of `39ce258` found the reason false and the advice
unfollowable for a quote inside an entry (`-overlay=it's.json`, which the
Go command reads unquoted): it now says the entry contains a quote and asks
for it to be removed. Pinned by
`TestQuotedGoflagsAreRefused` and `TestAQuotedGoflagsEntryIsRefused`.

**ADR-0011, 2026-11-27.** A refusal naming a `GOFLAGS` entry that holds an
absolute path is a permitted error message (ADR-0011, D2), so the O8 caveat
on this entry's refusal resolves; its status does not change.

### D47 — `GOFLAGS` is split and validated otherwise than the Go command does

Older than this candidate. The Go command splits `GOFLAGS` with
`quoted.Split`, on ASCII space, tab, newline and carriage return only, and
rejects a malformed entry; `parseGoflags` and `GoFlags` split with
`strings.Fields`, on any Unicode white space, and skip what they do not
recognise. Measured by the semantic review of `39ce258`, on a scratch
module with a `//go:build a` file importing `compress/gzip`, and not
re-measured here:

```text
GOFLAGS                          go list                          depmag at 39ce258
-tags=a<U+00A0>b                 exit 0, no gzip (one tag)        exit 0, tags ["a"], gzip
-trimpath<VT>-overlay=ov.json    exit 1, unknown flag             exit 0, overlay applied
---overlay=ov.json               exit 1, non-flag                 exit 0, overlay applied
-overlay=ov.json stray           exit 1, non-flag "stray"         exit 0, overlay applied
-trimpath -modfile               exit 2, flag needs an argument   exit 0
```

The first records a context the Go command never had; the others analyse
where the Go command builds nothing. Filed, not fixed, by the owner's ruling
of 2026-10-04. A repair is a refusal of anything outside a strict
`-flag[=value]` shape on the Go command's separators, or letting the Go
command validate `GOFLAGS` before anything else; which is the owner's.

A bare `-mod`, with no value, is dropped the same way: `parseGoflags`
skips an entry without `=`, so it never reaches the module-mode comparison,
and the run proceeds in the detected mode. Found by the semantic review of
`b3125bf` on 2026-10-23, relayed: with binaries built from `1f23738` and
`b3125bf`, offline, `GOFLAGS=-mod depmag surface --json ./cmd/app` exits 0,
`readonly` on a plain module and `vendor` on a vendored one, where
`GOFLAGS=-mod go list ./cmd/app` exits 2, `go: flag needs an argument: -mod
(from $GOFLAGS)`. Measured again by the author of `ab8a83f`, with a
binary built from an export of `b3125bf`, go1.27.1 darwin/arm64,
offline, on a committed module whose go.mod is `module example.com/m` and
`go 1.24`: the same two results, DepMag recording `readonly`, the tree
clean. This differs from `-mod=`, whose empty value both treat as unset:
there `go list` and DepMag both exit 0, DepMag recording `readonly`
(measured by the author of `ab8a83f`), and the review measured DepMag
recording `vendor` on the vendored module and the Go command giving its
default-mode inconsistent-vendoring error on D16's vendor directory without
`modules.txt`. Recorded, not fixed.

**Fixed in the commit after `a8265a7`, by the first repair the ruling of
2026-10-04 named: a refusal of anything outside the Go command's
`-flag[=value]` shape, on its separators.** `splitGoflags`
(`internal/buildctx/buildctx.go`) splits on ASCII space, tab, newline and
carriage return and on nothing else, the four bytes of `isSpaceByte` in
`cmd/internal/quoted/quoted.go`; `goflagsEntries` applies to every entry,
interpreted, passed on or dropped, the shape check of `InitGOFLAGS` in
`cmd/go/internal/base/goflags.go`: an entry is `-name`, `--name`,
`-name=value` or `--name=value`, and a bare word, `-`, `--`, a third dash
or an empty name is refused as a non-flag. Both Go files are byte-identical
on go1.26.3, go1.26.8 and go1.27.1 (`shasum -a 256` over the three
installed toolchains' sources, 2026-10-25). `parseGoflags` refuses a bare
`-tags`, `-mod`, `-modfile` or `-overlay`, which the Go command refuses for
`go list` as "flag needs an argument"; `-mod=` keeps its empty value, read
as unset, as before. `Context.GoFlags` uses the same split, so what is
passed on is the preserved entries as the Go command would read them, byte
for byte and in order. The guard on a `-modfile` or `-overlay` path DepMag
passes on now tests the four separators where it tested any Unicode space;
it is defensive in both forms and neither was shown reachable, the path
being one admitted entry's value or `filepath.Rel` of it (the reviews of
`f71d40b`, by reading and by a property test over 100,025 directory pairs,
relayed). The quoted-entry refusal (D45) is unchanged
and comes first: on every input DepMag accepts the list is the Go
command's, the two splits differing only on an entry that begins with a
quote. Each of the three refusals this repair added names the entry in
Go's quoted, escaped form, so a vertical tab reads `\v` and a no-break
space `\u00a0` rather than printing raw; the quote refusal kept its raw
`%s` until the follow-up below, which both reviews of `f71d40b` found.

One rule is DepMag's own and not the Go command's: an entry whose name
holds white space or a character that does not print, such as
`-trimpath<VT>-overlay=ov.json`, is refused. The Go command refuses it as
an unknown flag (measured on the three toolchains: `go version` under that
GOFLAGS exits 1 with `unknown flag -trimpath<VT>-overlay`, the control
character printed raw); DepMag keeps no copy of the Go command's flag
registry, so it cannot refuse it on that ground, and dropped as an unknown
entry it would analyse where the Go command builds nothing. A name of
visible characters the Go command does not know, `-bogus`, is dropped as
before: refusing it needs the registry, which this repair does not
introduce, and whether that drop should become a refusal is for the owner,
as it was.

Like D16's vendor-default detection, D47's tokenizer follows behaviour
defined by the Go toolchain. Changes to that behaviour may require
corresponding implementation and compatibility-test updates. The supported
subset is the unquoted one: entries separated by the four bytes above, none
holding a quote. A GOFLAGS holding a quote is refused, not read, and no
claim is made for it.

**Native facility, investigated before the tokenizer and not
exhaustively.** `go env GOFLAGS` prints `cfg.Getenv("GOFLAGS")`, the raw
string (`cmd/go/internal/envcmd/env.go`), and `go env` and `go bug`
suppress every GOFLAGS parsing error (`hideErrors` in `InitGOFLAGS`), so a
successful `go env` validates nothing: measured, `GOFLAGS=stray go env
GOFLAGS` prints `stray` and exits 0 on the three toolchains. Every other
command parses GOFLAGS before its own flags (`cmd/go/main.go`), and `go
version` does so loading no package and writing nothing: measured on the
three toolchains, it exits 1 naming the first non-flag (`stray`,
`---trimpath`, `-=`, `--=`) or unknown flag, exits 0 on `-mod`, `-mod=`
and `'-x'`, and prints no entry list. It checks the shape and the
registry, not a missing value, which only a command defining the flag
reports, `go list` among them; it exposes no entries, which extraction and
forwarding need; and adopting it would refuse every unknown name, the
registry policy left to the owner above. No facility exposing the entries
was found, and the smallest shared path was implemented instead.

**Measured for this repair, apart from the table above.** On an export of
`a8265a7` with the new test files added and stand-ins for the repair's
three helpers so that they compile, go1.27.1 darwin/arm64, GOFLAGS
otherwise empty, on the `tags` fixture, whose `//go:build enterprise` file
imports `net/http/httptest` (the table's tag `a` is `enterprise` there):
`-tags=enterprise<U+00A0>b` recorded `["enterprise"]`, loaded
`net/http/httptest`, and a logging `go` saw `go list` receive `-mod=readonly
-tags=enterprise`; `---trimpath` reached `go list`, which refused it as a
non-flag after `go env` and the directive read had run; `-trimpath
-modfile` and `-mod` exited 0 with a document; `-trimpath<VT>-overlay=ov.json`,
`---overlay=ov.json` and `-overlay=ov.json stray` each failed on reading
`ov.json`, which the fixture lacks, the overlay having been reached. After
the repair, uncached on go1.26.3, go1.26.8 and go1.27.1: through the real
Go command, `go list -deps` under the raw `-tags=enterprise` reaches
`net/http/httptest` and under `-tags=enterprise<U+00A0>b` does not; DepMag
records the one tag `enterprise<U+00A0>b`, `go env` receives the raw string,
the directive read no entry, every `go list` the one entry
`-tags=enterprise<U+00A0>b`, and `net/http/httptest` is excluded, by
membership; each other row exits 2 from `depmag surface --json ./cmd/t`
with nothing on standard output and `depmag: GOFLAGS entry "<entry>" …` on
standard error, the entry escaped, after environment discovery alone on
that fixture (on a vendored module D16's directive read, a file read under
a blank GOFLAGS, precedes the refusal; the semantic review of `f71d40b`,
relayed); and `-mod=` records `readonly`. D16's persisted-GOFLAGS cases, in
`TestInheritedEditFlagsLeaveDetectionAlone` and
`TestDeclaredDirectivesAreTheAppliedModfiles`, pass unchanged on the three.
Pinned by `TestGoflagsAreSplitAsTheGoCommandSplitsThem`,
`TestTheSplitIsTheGoCommandsOnTheToolchainOnThePath`, which holds DepMag's
list to the entry the Go command on the path names first,
`TestMalformedGoflagsEntriesAreRefused`,
`TestWellFormedGoflagsEntriesAreAdmitted` and
`TestGoFlagsForwardsThePreservedEntriesAsSplit` (`internal/buildctx`),
`TestANoBreakSpaceStaysInsideATagsEntry` and
`TestMalformedGoflagsEntriesAreRefusedBeforeAnyLoad` (`internal/collect`)
and `TestAMalformedGoflagsEntryIsRefusedOnTheCommandLine` (`cmd/depmag`),
each of which fails on the export above on the assertions it makes.

The layers stay distinct. The empty-string and single-space cases concern
DepMag's tokenizer, which yields no entry from either. The Go command's
fallback from an empty GOFLAGS to one persisted by `go env -w` happens in
its own environment lookup, and D16's directive reads, under a blank
GOFLAGS, are parsed by the Go command, not by this tokenizer.

**Follow-up in the commit after `f71d40b`, on the reviews of that commit.**
The quote refusal (D45's) now names its entry with `%q` like the three
above: measured on an export of `f71d40b` through the command's own entry
point (`run`, go1.27.1, the `tags` fixture), `surface --json ./cmd/t` under
`'-x'<VT>`, `-tags=a'b<U+00A0>c` and `-tags=a"<ESC>[2J` exited 2 with the
control character or no-break space printed raw on standard error, which
the entry's new boundaries let through where `strings.Fields` had cut them
off (the semantic review of `f71d40b` measured the first two with a binary
built from it); from the repair each prints `GOFLAGS entry "'-x'\v"`,
`"-tags=a'b\u00a0c"` and `"-tags=a\"\x1b[2J"`, exit 2, no document, the
quote-refusal reason. Pinned by `TestQuotedGoflagsAreRefused`
(`internal/buildctx`) and `TestAMalformedGoflagsEntryIsRefusedOnTheCommandLine`
(`cmd/depmag`), whose assertions on the quoted form and on the absence of
raw invisible bytes fail on an export of `f71d40b`. The claim is scoped:
those four refusals escape their entry; `fileRef`'s "reading … named in
GOFLAGS" prints its value raw beside an absolute path (D26, D49), as
before.

Two more gaps closed. The name rule's second half, a character that does
not print, is pinned by `-trimpath<U+200B>-overlay=ov.json` and
`-x<ESC>[2J` in `TestMalformedGoflagsEntriesAreRefused`: with `||
!unicode.IsPrint(r)` removed on a copy of the tree, go1.27.1, those two
cases fail and the rest pass. The invisible-name diagnostic now names
carriage return among the separators. A nil dereference on the collection
test's failure path is repaired, and the invisible characters in the three
test files are written as escapes.

What the repair leaves, measured by the code review of `f71d40b` on
go1.26.3, go1.26.8 and go1.27.1 and relayed: a flag DepMag drops, given a
missing or invalid value, is still analysed where `go list` refuses it,
`-ldflags` and `-toolexec` ("flag needs an argument") and `-race=maybe`
("invalid boolean value") each exiting 0 with a document from DepMag and 2
from `go list`; `-bogus`, `-TAGS=x` and a name of printable confusables
such as a Cyrillic `а` are dropped alike. Refusing any of them needs the Go
command's flag registry, and no registry policy is authorised; the owner's
question, as above. The name rule admits a blank-looking printable
character (U+2800, U+3164), which the rule's rationale would cover and
which it does not; not extended here. It admitted invalid UTF-8 too, until
the fix below.

**Fixed for invalid UTF-8 in `c550a16`,** on the owner's ruling of
2026-12-21 on the semantic review of `e4a0cc9`: a flag name holding a byte
that is not valid UTF-8, or U+FFFD, is a `GOFLAGS` validation error, before
the D43 refusal. DepMag reads `GOFLAGS` from `go env -json`, which prints
such a byte as U+FFFD (measured on go1.27.1, from the environment and from
a `GOENV` file), so the two cannot be told apart and both are refused, by
the owner's choice between that and a second, raw read of `GOFLAGS`; the
Go command rejects both names as an unknown flag (measured: `go list` exit
1 for `-a<0xFF>b` and for `-a<U+FFFD>b`). That review measured at
`e4a0cc9`, and the candidate re-measured, `-a<0xFF>b` exiting 0 and
`-race -a<0xFF>b` giving the D43 refusal; at `c550a16` each, from the
environment or a `GOENV` file, gives the validation error, exit 2. Pinned
by `TestMalformedGoflagsEntriesAreRefused` and
`TestTheRefusalComesAfterValidationAndConflicts` (`internal/buildctx`),
and end to end through `go env -json`, alone and beside `-race`, by
`TestTheRefusalsOnAVendoredRepositoryFollowDetection` (`internal/collect`).

The text report prints `tags: [a<U+00A0>b]` for the one tag and `tags: [a
b]` for two, which read alike on screen (`internal/report/scope.go`'s
`tags: %v`; both reviews of `f71d40b`, relayed); the JSON document carries
the bytes and tells them apart. The renderer predates this candidate and is
unchanged; whether a tag should be rendered quoted there is open.

The three refusals name the entry, and an entry can hold an absolute path:
`GOFLAGS=/<home>/ov.json` gives `GOFLAGS entry "/<home>/ov.json" is not a
flag` (the code review of `f71d40b`, relayed). That joins the refusals of a
quoted entry (D45) and of an overlay that moves discovery (D46), which name
their entry the same way and which `PENDING-DECISIONS.md` O8 lists under
the owner's reading of the no-machine-local-path criterion as excepting a
filed or ruled path; O8 is not settled here, and no wider exemption is
claimed.

The tags themselves no longer travel in the GOFLAGS string at all: D57,
found by the code review of `f71d40b` and repaired in the same follow-up
commit.

**ADR-0011, 2026-11-27.** A refusal naming a `GOFLAGS` entry that holds an
absolute path is a permitted error message (ADR-0011, D2), so the O8 caveat
on this entry's refusal resolves; its status does not change.

### D57 — A `--tags` value holding a GOFLAGS separator added entries to the collection's GOFLAGS: an overlay never recorded, or `-mod=mod` writing go.mod

Older than D47's candidate: found by the code review of `f71d40b` on
2026-10-25 and reproduced by it at `a8265a7`, `main`'s tip; measured again
by the author with binaries built from `a8265a7` (go1.27.1) and from
`f71d40b` (go1.26.3, go1.26.8, go1.27.1). `Context.GoFlags` rendered the
resolved tags as `-tags=` plus the comma-joined list into the GOFLAGS of
every collection `go list`, where the entries are joined by a space, and
the Go command splits that string on space, tab, newline and carriage
return (D47). `splitTags` splits a `--tags` value on `,` and ASCII space
only, so a tab, newline or carriage return typed inside one tag ended the
`-tags` entry there and began another, which the record never saw. Both
consequences, §2.2.1's and §9.3's, measured on fresh owned fixtures,
offline (`GOPROXY=off GOSUMDB=off GOPRIVATE= GONOPROXY=none
GOTOOLCHAIN=local GOWORK=off GOFLAGS= GOENV=off`), the Go command's own
`go list -deps -tags=<payload>` reaching neither package first:

- A copy of the `tags` fixture beside `alt_main.go`, importing
  `container/ring` (outside `net/http`'s closure, where `compress/gzip` is
  not), and `ov.json` replacing `cmd/t/main.go` by it. `depmag surface
  --json --tags=enterprise<TAB>-overlay=ov.json ./cmd/t` exited 0, recorded
  `tags ["enterprise\t-overlay=ov.json"]` and `overlay null`, and listed
  both `container/ring`, which only the overlay reaches, and
  `net/http/httptest`, which only the tag `enterprise` reaches: the entry
  had become `-tags=enterprise` and `-overlay=ov.json`. The same with a
  newline and a carriage return in place of the tab, from both binaries, on
  the three toolchains for `f71d40b`.
- A module whose go.mod is `module example.com/m` alone, with
  `cmd/app/main.go`. `depmag surface --json --tags=x<TAB>-mod=mod ./cmd/app`
  exited 0 recording `module_mode "readonly"` and `tags ["x\t-mod=mod"]`,
  and go.mod's bytes changed, gaining a blank line and `go 1.27.1` (`go
  1.26.3`, `go 1.26.8` under those toolchains); go.sum stayed absent. The
  injected `-mod=mod` followed DepMag's `-mod=readonly` in the string and
  the Go command took the last.

Inferred from the code and not measured: such an overlay would also pass
`overlayMovesDiscovery` (D46), which reads only the inherited GOFLAGS, and
would be applied with no digest recorded. No workspace layout was
measured, and nothing here shows D53's refusal bypassed.

**Fixed in the commit after `f71d40b`.** The tags reach the Go command as
one element of each `go list`'s argument vector, `-tags=<list>` after the
subcommand and the checksum overlay, through `Runner.ListFlags`
(`internal/gotool`) and `Context.ListArgs` (`internal/buildctx`), on every
route that runs `go list`: the workspace-member read, the runtime load, the
test-aware load that `--tests=include` and `only` share. `GoFlags` renders
no `-tags`; D16's directive reads take neither. Argument-vector transport
was evaluated first, on D53's precedent of passing its checksum overlay as
an argument: no quoting is involved, the Go command applies GOFLAGS before
its command line so the argument is the effective value, and `tagsFlag`
(`cmd/go/internal/work/build.go`, identical on the three toolchains but for
its line number) reads a value holding no space and no single quote as a
comma-separated list, as it reads the same value typed on its own command
line. So `x<TAB>-mod=mod` is one tag to the Go command, which is what the
record says, and the payload above now records its one tag, applies no
overlay, loads neither package and leaves go.mod byte for byte as it was,
on the three toolchains with the repaired binary and in
`TestACommandLineTagHoldingASeparatorAddsNoEntry` (`internal/collect`),
`TestACommandLineTagHoldingASeparatorIsOneTag` (`cmd/depmag`) and
`TestACommandLineTagAddsNoGoflagsEntry` (`internal/buildctx`), each of
which fails on an export of `f71d40b` with the test files added: on the
packages loaded, on go.mod's bytes, and on the logging `go`'s record of
`go list` receiving `-tags=enterprise` and `-overlay=ov.json`, or
`-mod=mod`, as GOFLAGS entries. The logging `go` now records argument
boundaries as well as GOFLAGS, so what reaches each command is asserted at
both.

One restriction is new: a tag holding a single quote is refused, exit 2,
`build tag "a'b" holds a quote`, since `tagsFlag` reads a value holding one
with quoting (`quoted.Split`), and `a'b,c` could reach the graph as a tag
set other than the recorded one. A space never reaches a tag, `splitTags`
splitting on it; a double quote alone does not change the Go command's
reading. A GOFLAGS entry holding either quote was already refused (D45),
so the refusal falls on `--tags`. The comma and space list, and the
conflict between `--tags` and an inherited `-tags`, are as before.

The reconstructed fields' origins, read from `Resolve` and `GoFlags`: the
tags come from `--tags` or an inherited `-tags` entry, pass `resolveTags`,
and are the only field the command line supplies; `-mod` is one of three
fixed words from `resolveMode`; `-modfile` and `-overlay` are the value of
one admitted GOFLAGS entry, or `CommandPath` of it, which cannot hold a
separator by `splitGoflags`'s construction; the preserved entries are
admitted entries verbatim. Nothing but the tags could add an entry, and
the tags no longer enter the string.

Evidence limits: the baseline tests ran on go1.27.1 only, the binaries on
the three toolchains; `make check` is reported with the commit.

### D58 — An invalid `--cgo` value was analysed as CGO_ENABLED=0, with exit 0 and no diagnostic

`--cgo` is registered as "CGO_ENABLED (0 or 1)" (`cmd/depmag/main.go:121`),
and `Resolve` set `c.CGOEnabled = cgo == "1"` on whatever value
`resolveScalar` picked, so every value but `1` read as 0. Found by the
semantic review of `4babf4c` (2026-10-26, its F1), on go1.27.1 and a bare
module: `--cgo=yes` exited 0 with `cgo` false and nothing on stderr, from
binaries built at `4babf4c` and at `a8265a7`; `--cgo=1<LF>-mod=mod` exited 0
with `cgo` false; `--cgo=1` and `--cgo=0` recorded true and false; and with
`CGO_ENABLED=1` in the environment, `--cgo=yes` was refused as a conflict
(`--cgo says "yes", environment says "1"`). The code review of `4babf4c`
(its challenge area 2), on go1.27.1: `--cgo=1<TAB>-mod=mod` exited 0, `cgo`
false, `CGO_ENABLED=0` imposed, nothing written.

Reproduced by the author with a binary built at `4babf4c`, go1.27.1
darwin/arm64, under `env -i` with `GOPROXY=off GOSUMDB=off GOPRIVATE=
GONOPROXY=none GOTOOLCHAIN=local GOWORK=off GOFLAGS= GOENV=off`, `CGO_ENABLED`
unset, and a logging `go` recording the `CGO_ENABLED` each Go command
received. The fixture is an owned copy of `contextroots`' go.mod and vendor
tree, with `./cmd/app` importing `corp.example/g/sub` from a `//go:build cgo`
file and `corp.example/n/sub` from a `//go:build !cgo` one, in pure Go.
`depmag surface --json --cgo=<v> ./cmd/app` for `yes`, `true`, `2`, `01`,
` 1`, `1 `, `1<TAB>-mod=mod` and `1<LF>-mod=mod`: each exited 0 with an empty
stderr, recorded `cgo` false, listed `n/sub` and not `g/sub`, and its `go
list` received `CGO_ENABLED=0` and GOFLAGS `-mod=vendor`, as for `--cgo=0`;
`--cgo=1`, `--cgo=` and no flag recorded true, listed `g/sub` and passed
`CGO_ENABLED=1`. The record and the load agreed: an invalid value coerced to
0, not a GOFLAGS injection.

**Fixed in the commit after `4babf4c`,** `89b02e0`, described here as it
stood there; the current code is in the last paragraph of this entry.
`validateCGO` (`internal/buildctx/buildctx.go:430` at `89b02e0`)
ran in `Resolve` before `resolveScalar` and refused a non-empty `--cgo`
other than exactly `0` or `1`, with no trimming and no aliases, as `invalid
--cgo value "yes": expected 0 or 1`, the value quoted and escaped by `%q`
(`"1\n-mod=mod\x1b[2J"` read back with `od -c`). It was refused whatever
`CGO_ENABLED` said, so `--cgo=yes` beside `CGO_ENABLED=1` got this
diagnostic rather than the conflict. Empty was still the flag not given:
`--cgo=` and an omitted flag alike took the explicit or ambient setting, and
no flag-presence tracking was added. Valid values overrode the ambient
default and conflicted with a disagreeing explicit `CGO_ENABLED`, as before.
The repaired binary on the same fixture and inputs exits 2 with no output on
stdout; `go env -json` and, this fixture being vendored, one `go mod edit`
ran before the refusal, and no `go list`. Pinned by
`TestACgoFlagOutsideZeroAndOneIsRefused` (`internal/buildctx`),
`TestACgoFlagOutsideZeroAndOneIsRefusedBeforeTheLoad` (`internal/collect`)
and `TestACgoFlagOutsideZeroAndOneIsRefusedOnTheCommandLine`
(`cmd/depmag`), which fail on an export of `4babf4c` with the test files
added, on go1.26.3, go1.26.8 and go1.27.1, only on the invalid-value
assertions: no diagnostic, the conflict in its place, or a `go list` run.
The controls, in the same tests and in
`TestACgoFlagSelectsTheGraphItRecords` (`internal/collect`), pass there:
0 and 1, empty and omitted, a flag overriding an ambient default persisted
in an owned GOENV file, an agreeing explicit value, and a disagreeing one
in both directions. Of these, only `TestACgoFlagSelectsTheGraphItRecords`
asserts the `CGO_ENABLED` every `go list` received, beside the recorded
setting and `container/ring` (cgo only) against `container/list` (no cgo)
by membership; the `cmd/depmag` controls assert the recorded setting and
membership, and the `internal/buildctx` controls the resolved setting or
the conflict alone. This sentence first said each successful control
asserted all three; the D58 code review found it overstated, and it was
corrected with D59.

The repair validates the command-line value only. With no `--cgo` and
`CGO_ENABLED=yes` in the environment, on the fixture above and go1.27.1
alone: the binaries at `4babf4c` and after the repair both exit 0, record
`cgo` false, pass `CGO_ENABLED=0` to `go list` and list `n/sub`. The Go
command under the same environment, `go list -mod=vendor -deps ./cmd/app`
and `-f '{{context.CgoEnabled}}'`, selects cgo on: `g/sub` and not `n/sub`,
`CgoEnabled` true, as under `CGO_ENABLED=1` and unset, with a C compiler on
PATH. So on this route DepMag analyses a graph other than the one the Go
command selects, for this value, toolchain and host; it is not repaired
here, and how such a value should be read is open as O14 (`How an inherited
CGO_ENABLED outside 0 and 1 is read`, `docs/decisions/PENDING-DECISIONS.md:#`).

That route is repaired by D59, under the owner's O14 ruling of 2026-10-26,
in the commit after `89b02e0`. Since then `validateCGO`
(`internal/buildctx/buildctx.go:487`) still runs first in `Resolve`, its
refusal and diagnostic unchanged, and the setting itself is decided by
`resolveCGO` (`:510`): `--cgo=` and an omitted flag alike are the flag not given, so a
process `CGO_ENABLED` of exactly 0 or 1 decides, else the Go command's
selection for the resolved target; a valid `--cgo` overrides any other
value and conflicts only with a disagreeing process 0 or 1.

### D59 — The cgo setting was not the Go command's for the resolved target: an unhonoured CGO_ENABLED read as 0, and the pre-flag default kept across a target change

`Resolve` took a process `CGO_ENABLED` as the setting whatever it held and
read anything but `1` as 0, and with none set it kept the selection `go env`
made for the target the environment named before the flags were merged.
Found as two routes: the invalid process value by D58's author (recorded
there and in PENDING-DECISIONS.md O14) and by the D58 semantic review's F3
and code review's N2; the target default by the D58 semantic review's F1,
`--goos=linux` on darwin/arm64 recording cgo on where `GOOS=linux go env
CGO_ENABLED` is 0 (relayed). The O14 authority, semantic and fixture reviews
measured both on go1.26.3, go1.26.8 and go1.27.1 (relayed); how such inputs
are read was not decided by the specification, and the owner ruled it on
2026-10-26 (O14).

Reproduced by the author on go1.27.1 darwin/arm64 with a binary built at
`89b02e0`, `env -i` with `GOPROXY=off GOSUMDB=off GOPRIVATE= GONOPROXY=none
GOTOOLCHAIN=local GOWORK=off GOFLAGS=`, clang on PATH, an owned GOENV file,
a logging `go` recording the subcommand, `CGO_ENABLED`, `GOOS` and `GOARCH`
each Go command received, and an owned copy of the pure-Go fixture of D58's
collect tests, `./cmd/c` importing `container/ring` under `cgo` and
`container/list` under `!cgo`. `depmag surface --json`, against `go env
CGO_ENABLED` and `go list -deps` membership in the same environment with the
target set:

- `--goos=linux`: cgo true, `container/ring`, `go list` under `CGO_ENABLED=1
  GOOS=linux`; the Go command selects 0, `container/list`. `--goarch=amd64`
  likewise.
- GOENV `GOOS=linux` with `--goos=darwin`: cgo false, `container/list`; the
  Go command selects 1, `container/ring`.
- Process `CGO_ENABLED=yes`, and the same beside GOENV `CGO_ENABLED=0`:
  cgo false, `go list` under `CGO_ENABLED=0`; the Go command selects 1.
- Process `yes` beside GOENV `GOOS=linux` and `CGO_ENABLED=0`, with
  `--goos=darwin`: cgo false; the Go command selects 1.
- Process `yes` with `--cgo=1`: exit 2, `conflicting CGO_ENABLED: --cgo says
  "1", environment says "yes"`.

In every exit-0 run the record and the load agreed; what differed was the
setting chosen. The O14 authority review also reported, on go1.27.1 only,
that under process `yes` a printed command carrying `--cgo=0` exits 2 with
that conflict when run where it was printed (relayed).

**Fixed in the commit after `89b02e0`.** `resolveCGO`
(`internal/buildctx/buildctx.go`) makes the setting `--cgo`, else a process
`CGO_ENABLED` of exactly 0 or 1, else the Go command's selection for the
resolved target; a valid `--cgo` conflicts only with a disagreeing process
0 or 1. The selection `go env` made is reused when the flags leave the
observed target as it was; otherwise `Observed.CGOFor`, which `Collect`
supplies, runs one more `go env -json` on the same Runner with only `GOOS`
and `GOARCH` added, so the inherited `CGO_ENABLED`, GOENV, CC, PATH, offline
settings and toolchain are what it sees. It runs only when no flag or
assertion decides, once per collection: `--tests=only`'s second collection
asks again, and nothing is carried between runs. D58's `--cgo` validation
still runs first and is unchanged, and a `CGO_ENABLED`, `GOOS` or `GOARCH`
in a GOENV file or `$GOROOT/go.env` stays a default the corresponding flag
overrides, both as the ruling states; that persisted-default rule is the
ruling's one exception to principle 26, while the assertion rule is its
reading of it. Two
consequences follow the Go command: a target that needs cgo, such as
`--goos=ios` from darwin/arm64, now fails at `go list` as `GOOS=ios go list`
does, and an unsupported pair can now fail at the second `go env` rather than
at `go list`, exit 2 either way.

Pinned by `TestTheCgoSettingIsTheGoCommandsSelectionForTheResolvedTarget`
(`internal/collect`): 38 rows, each in two compiler modes, "on" (`CC` an
absolute path that does not exist) and "off" (`CC` unset, PATH holding only
the logging `go`). Its expectation is the Go command's under the row's own
environment, never DepMag's; it asserts the recorded setting and target,
membership, the `CGO_ENABLED` every `go mod` and `go list` received, and, in
a sibling subtest, the number of `go env` per collection with the inherited
`CGO_ENABLED` on each and the resolved target on the second. Beside it,
`TestTheGoCommandStillHonoursOnlyZeroAndOne` (`internal/collect`),
`TestAnEmptyCgoFlagBesideAnUnhonouredCgoEnabledTakesTheGoCommandsSelection`
(`cmd/depmag`), a `CGO_ENABLED=yes` context in
`TestEveryPrintedCommandRunsAsPromised` (`cmd/depmag`), and
`TestTheCgoSettingFollowsTheGoCommandForTheResolvedTarget`
(`internal/buildctx`).

On an export of `89b02e0` with the new `internal/collect` and `cmd/depmag`
test files added, on go1.26.3, go1.26.8 and go1.27.1:
the 76 runs of the collect test fail on their own assertions in exactly the
23 that compare against a changed outcome: in "on", the cross GOOS, cross
GOARCH and `--tests=only` rows, the persisted cross GOOS or pair overridden
back to the host, `yes` over persisted 1 and over persisted 0 and beside a
persisted cross GOOS, `0 `, `0\n`, `false` and `00`, empty beside a cross
GOOS, and `yes`, ` 1`, `true` and `01` beside a valid `--cgo`; in "off", the
last five, on exit status. The other 53 pass there and log themselves
non-discriminating. The `go env` count fails in 20 runs: 7 of those 23, and
13 controls whose count rose from 1 to 2, reported in their own subtests as
the mechanism and not counted as evidence. The command-line test fails in
"on" and passes in "off", where the Go command's selection is also 0; the
`CGO_ENABLED=yes` printed-command context fails on `contextroots` and
`edgeremoval`, the printed `--cgo=0` exiting 2 as a conflict, and passes on
`cgo`, which prints no command. The canaries, the D58 tests and
`TestReachabilityFollowsGOOSAndCgo` pass there. With the repair every one of
them passes on the three toolchains. Status read from unpiped runs, per
subtest, since a `-run` filter on `TestEveryPrintedCommandRunsAsPromised`
fails its parent for the contexts it leaves out.

The `internal/buildctx` test uses `CGOFor` and does not compile at `89b02e0`,
so it was not run there.

Evidence limits: darwin/arm64 only; no Linux or Windows host, and the
logging `go` skips on Windows. The canaries check a direction only where its
baseline holds and report it unchecked otherwise, a limit the owner
accepted; and no test detects a Go release that would read an empty
`CGO_ENABLED` as a setting, a gap the ruling requires recorded without
claiming coverage (O14).

The tests depart from the fixture design the ruling accepted in five
places: D58's own tests stay loops rather than one subtest per row, and the
equal-invalid case is a row of the new collect test instead; the
`CGO_ENABLED=yes` printed-command context runs in the host's compiler mode
only, not in both; the collect test skips whole on a host with no cross
GOOS or GOARCH beside it; a row whose target the Go command cannot load logs
that and asserts nothing, the refusal row included; and the `internal/buildctx`
test does not check which target `CGOFor` is asked for, which the collect
test does.

### D31 — A `GOFLAGS` overlay is recorded in the build context and never takes effect

The collection's `go list` runs with `GOFLAGS` replaced by
`buildctx.Context.GoFlags()` (`internal/collect/collect.go`, the `listRunner`
lines), which carries only `-mod` and `-tags`. An `-overlay` named in the
effective `GOFLAGS` is read, digested and recorded, and then not passed on.
The result names an input the analysis did not use, against §2.2.1, where an
overlay is graph-affecting. By reading, not measured: because `GoFlags()`
replaces `GOFLAGS` wholesale, non-graph-affecting entries are dropped too,
against §9.3's "Non-graph-affecting `GOFLAGS` entries are preserved".

Measured at `1ae603b` with a binary built from it, on a copy of
`internal/collect/testdata/twotargets` with an overlay replacing
`cmd/alpha/main.go` by a file importing `internal/onlybeta`, which imports
`compress/gzip`: `GOFLAGS=-overlay=ov.json go list -deps ./cmd/alpha` lists
`example.com/twotargets/internal/onlybeta` and `compress/gzip`;
`GOFLAGS=-overlay=ov.json depmag surface ./cmd/alpha` prints
`overlay: ov.json (<digest>)` and `stdlib packages loaded: 59`, the
count it prints with no overlay. Reproduced first by a code reviewer of
`b26d7be`, at `de84965` and `b26d7be`, so it is on `main`.

The same environment reaches the workspace member read, so a `-modfile` that
the Go command refuses in workspace mode is recorded without effect (relayed
from that review, not re-measured).

**Fixed** in `ff2d46d`. `Context.GoFlags` passes the digested overlay to the
Go command, named relative to the directory it runs in. The code review of
`6748a36` found that path taken lexically: from a directory reached through
a symbolic link, `..` resolved by the operating system climbed into another
file, the decoy's digest-less effect recorded under the real file's digest,
D31's symptom again. Repaired by taking the path between the two with links
resolved; pinned by `TestAModfileIsAppliedFromALinkedDirectory`. The reviews
of `76c61fe` found that repair, and the overlay replacement passed as the
overlay spells it, wrong in further ways: the Go command matches overlay
entries and derives the go.sum from a path as spelled, and opens the file
through the real directory, so resolving the links broke an overlay keyed on
the `-modfile`, and a `-modfile` that is itself a link; the recorded path
was the spelled one beside the opened file's digest; and an overlay's
replacement reached `go mod edit` as written, opened through the link or
read as a flag. Repaired in `6fa7258` by `buildctx.CommandPath`, which passes a relative
spelling only where both readings name the file and the absolute path
otherwise, by recording no path where the spelled and opened files differ,
and by joining a relative replacement as the Go command does. Pinned by
`TestGoflagsFilesFollowTheGoCommandAcrossLinks`, whose five cases fail at
`76c61fe`. Where no relative spelling names the file both ways, from a
directory reached through a link, the Go command is given the absolute path,
and a refusal of that file carries it. Decided that way by the owner on
2026-10-04, a correct graph before a clean refusal, and revisitable when
`PENDING-DECISIONS.md` O8 is settled. The code review of `39ce258` found
an absolute replacement still passed uncleaned, so `<abs>/lnk/../over.mod`
reached `go mod edit` through the link where the Go command cleans it
first, and a replacement no reading finds refused by its absolute path;
both repaired, the first by cleaning as `cmd/go/internal/fsys` does and the
second by keeping the relative spelling where neither reading finds a file,
and pinned by two further cases of the same test, which fail at `39ce258`.
That second branch was removed in `1a6b684`, after the reviews of `9357840` found it
unpinned and, under that commit's measurement (D46), unreachable; it is
restored in `9e7a3ad` with the measurement's revert, since an overlay can replace the
`-modfile` itself, which D46 does not refuse, by a path no reading finds.
Pinned now by that case, "modfile replacement through a file", which fails
without the branch.
The code review of `6748a36` also found the declared directives read from
the file on disk where an
overlay replaces go.mod or go.work; they are now read from the replacement,
pinned by `TestDeclaredDirectivesFollowAnOverlaidFile` for go.mod. From
`8230c5a` an overlay beside a go.work in use is refused (D53), and that
test's go.work case asserts the refusal. Measured with
binaries built from `d18ff23` and from the fix, on the reproduction above:
`depmag surface --json ./cmd/alpha` under the overlay listed `onlyalpha` and
neither `onlybeta` nor `compress/gzip` before, and lists `onlybeta` and
`compress/gzip` and not `onlyalpha` after; `stdlib packages loaded` goes from
59 to 65. Pinned by `TestAnOverlayInGoflagsChangesTheGraph`, by membership
against a control without the overlay.

The §9.3 half, measured at `d18ff23` with a `go` on PATH that logs the
`GOFLAGS` each invocation receives: under `GOFLAGS="-modcacherw -trimpath
-tags=x"`, `go env` received all three, `go mod edit` a single space, and `go
list` `-mod=readonly -tags=x`. After the fix both later invocations receive
`-modcacherw -trimpath -mod=readonly -tags=x`. Same mechanism, so fixed here
rather than filed apart; pinned by `TestNonGraphGoflagsReachTheGoCommand` and
`TestGoFlagsKeepsOnlyThePreservedInheritedEntries`. Only an allowlist passes:
entries that change the graph and that §2.2 does not name are D43. Four
that do not but can print a path the sanitizer cannot rewrite (`-v`, `-x`,
`-work`, `-buildvcs`) were dropped for a time and passed again from
`efaf600`; three still pass, and `-work` is dropped again from `ceea87f` for
its write into the repository when GOTMPDIR lies inside it, or TMPDIR with
GOTMPDIR unset (D43, D49). The applied overlay let an inherited `-mod=mod`
write go.mod or go.sum where `main` does not, and let the Go command write
go.work.sum in workspace mode with no inherited `-mod`; both pairs are
refused (D48, D53). It lets the Go command refresh `.git/index` where
`main` does not, as do the applied `-modfile` and the passed-on
`-buildvcs=true`, ruled not a breach (D50).

The workspace observation, re-measured at `d18ff23` on a scratch workspace
with `use ./app` and `GOFLAGS=-modfile=alt.mod`: `go list` refuses with `go:
-modfile cannot be used in workspace mode`, and `depmag surface` printed
`modfile: alt.mod` and exited 0. After the fix it exits 2 with the Go
command's refusal. That refusal is correct, not a regression: the Go command
builds nothing under that environment, and the analysis previously reported
a graph it would not build. Pinned by `TestAModfileInWorkspaceModeIsRefused`.

**ADR-0011, 2026-11-27.** "revisitable when `PENDING-DECISIONS.md` O8 is
settled" resolves: O8 is settled, the echo of an absolute `-modfile` or
`-overlay` in a refusal is a permitted error message (ADR-0011, D2), and
the decision stands.


### D32 — A `GOFLAGS` `-modfile` is recorded in the build context and never takes effect

D31's mechanism, for `-modfile` in module mode: the collection's `go list`
runs with `GOFLAGS` replaced by `-mod` and `-tags`, so a `-modfile` named in
the effective `GOFLAGS` is read, digested and recorded, and then not passed
on. Filed as its own entry rather than by widening D31, whose measurement is
the overlay's; first reported by the review of `571a4ab` (MILESTONE-0012).

Measured with a binary built from `dcb2681`, on a scratch module
`example.com/m` whose go.mod has `replace example.com/dep => ./depA` and whose
`alt/alt.mod` has `=> ./depB`, where only `depB` imports `example.com/m/lib`:
`GOFLAGS=-modfile=alt/alt.mod go list -deps ./cmd/app` lists
`example.com/m/lib`; `GOFLAGS=-modfile=alt/alt.mod depmag surface ./cmd/app`
prints `modfile: alt/alt.mod (8367ab5826f26db3)` and
`example.com/dep  [replace -> ./depA]`, go.mod's replacement. The `--json`
document does not emit `modfile` until this and D31 are fixed. The declared
`go` and `toolchain` directives, which it does emit, are read with the
inherited GOFLAGS cleared, so they are go.mod's, the file the graph used:
measured on the same module with alt.mod at `go 1.23` and go.mod at `go
1.24`, `GOFLAGS=-modfile=alt/alt.mod go mod edit -json` reports 1.23, and
the document's `declared_go` was 1.23 at `6410079` (semantic review of that
commit) and is 1.24 after the fix. The override is a GOFLAGS of one space:
an empty one reads as unset and falls back to a `-modfile` saved with `go env
-w` (code review of `b3a9118`); both sources are pinned by
`TestDeclaredDirectivesIgnoreAnUnappliedModfile`. Read under the graph's
GOFLAGS once this is fixed.

For whoever un-stops `modfile` and `overlay`: `buildctx.FileRef.Digest` is
the first 16 hex characters of the sha256 (`hex.EncodeToString(sum[:8])`),
where `config.digest` is the full sha256 (§8), and §2.2.2 makes results with
different modfile or overlay digests incomparable. Ruled by the owner on
2026-10-04: the document carries the full sha256, consistent with
`config.digest` and with §2.2.2's identity, and the screen shows its first
16 characters, since shortening is terminal formatting (§8.3). From
`cf4a03d`; pinned by `TestModfileAndOverlayIdentityIsEmitted`.

**Fixed** in `ff2d46d`, by D31's change: the digested `-modfile` is passed
to the Go command. Measured with binaries built from `d18ff23` and from the
fix, on the scratch module above: `example.com/dep  [replace -> ./depA]` and
no `example.com/m/lib` before, `[replace -> ./depB]` and `example.com/m/lib`
after. Pinned by `TestAModfileInGoflagsChangesTheGraph`, by membership and
the replacement against a control without the `-modfile`. The declared
directives are now read under the graph's GOFLAGS, and
`TestDeclaredDirectivesIgnoreAnUnappliedModfile` became
`TestDeclaredDirectivesAreTheAppliedModfiles`, which asserts alt.mod's 1.23
and alt.mod's main module, from the environment and from `go env -w`. A
`-modfile` the Go command refuses is passed relative to its working
directory, so its refusal names no absolute path:
`TestARefusedModfileNamesNoAbsolutePath`.

The document emits `modfile` and `overlay` since `c4a7491`, on the owner's
ruling of 2026-10-04: §7.6 requires the identity of any `-modfile` or
`-overlay` in effect in every format, and refusing `--json` instead would
exit 2 for an analysis that succeeded. That supersedes MILESTONE-0012's
ruling 3, which stopped them until this and D31 were fixed, and is recorded
here rather than there. The shape follows the screen: `{rel_path, digest}`,
null when none, the full digest as above, and `rel_path` null where no path
is recorded (D27). Pinned by
`TestModfileAndOverlayIdentityIsEmitted`.

### D40 — §11's `std`/`cmd` row carried a stale observation that contradicted §2.1

Filed by the owner on 2026-09-27 (gap batch 2: 6d), narrowed by the owner's
ruling of 2026-09-27, gap batch 2, closing round: 2. A specification defect
of D37's kind. No wording is proposed and neither row is edited here.
**Fixed at `47610fe`**, moved here from *Open* by the commit after it: the
owner applied both consequences below, and the entry's present tense is
corrected where that commit made it untrue. When it moved, no registered
test pinned it: both rows stayed on the gap list, partial. Gap batch 3
registered both at `321da48`.

§11's reserved-names row for `std`, `cmd` and `main`, whose fixtures include
"`std`/`cmd` among several patterns", had the invariant "exit 2" and ended
"the mixed forms succeed today", a quotation of the row text before
`47610fe`, which removed the clause (`spec/depmag_spec.md:3193`). §2.1 states
the rule that clause contradicted: rejection "applies to a rejected spelling
in any `TARGET` pattern position, not only as the sole pattern"
(`spec/depmag_spec.md:113–117`), and `std`, `cmd` and `main` are reserved names
in its table, whose list "is normative for reserved names"
(`spec/depmag_spec.md:105`). The next row, "every rejected spelling in mixed
position" (`spec/depmag_spec.md:3194`), is derived from that paragraph, not a
competing reading: its general phrase governs and its enumeration is
illustrative.

So this is not a choice between two readings, as the entry first framed it.
One row carried a stale observation that contradicted §2.1. An invariant
column states what must hold, not what a build once did. Two consequences,
both the owner's to apply, and both applied by the owner at `47610fe`: the
`std`/`cmd` row lost its closing clause, and the next row now states that
"the list illustrates the rule and does not exhaust it"
(`spec/depmag_spec.md:3194`).

**Measured against §2.1.** At `afce3e9`, relayed from the registry's gap
reason for the row: through `Collect` on `versioned`, `std` and `cmd` each
beside `./cmd/v` or `./...`, in either order, are refused by stage 1 as
reserved names. Re-run at `a012e72`: in `internal/collect`,
`TestRejectionIsAPropertyOfTheArgumentListNotOfTheSolePattern` passes, and
its cases `std ./cmd/v`, `cmd ./cmd/v` and `./cmd/v std` assert the
reserved-target class. So the code rejects the mixed forms with the
reserved class, as §2.1 requires, and no defect against that is found; had a
mixed `std` or `cmd` succeeded, that would be one. That the diagnostic names
the pattern, which §2.1 also requires, was asserted by class only there and
is relayed at `afce3e9`; since gap batch 3, at `321da48`, the same test
asserts the diagnostic's exact text for `std` and `cmd` in both orders.
`main` in mixed position is covered by the same test's `./cmd/v main`.
Until `0d7d724`, through the CLI no mixed form could be typed:
`surface` took exactly one target, and `depmag surface ./... std` on
`versioned` exited 2 on arity, re-run at `a012e72`.

### D41 — No §11 row carried ADR-0004 rule 3's guard on the §3.4 identity

Filed on 2026-10-01 at the owner's direction, in the brief for gap batch 3,
as a specification observation for the owner, in D37's form. No wording is
proposed: the row is the owner's to write, and no row is
added or edited here.

**Fixed at `47610fe`**, moved here from *Open* by the commit after it. The
owner's specification commit added the row "the same external package imported
by the target and by a local module the target imports"
(`spec/depmag_spec.md:3101`), a §3.4 identity guard row. The commit after it
put that row on the gap list as partial and raised `gapBudget` from 31 to 32,
under the cause this entry names below. Gap batch 3 registered it at
`5da45d5`, on a test that pins the row's screen on `localboundary`; the
registry's reading says what is asserted. The rest of this entry describes
§11 before that commit.

ADR-0004 rule 3, Accepted, checks the §3.4 identity only when
`ownership_complete` is true and every `S_X^local` is empty, and §4.8's Rules
carry it: "when either condition fails the identity is not asserted, and the
report states which one did" (`spec/depmag_spec.md:1547–1548`). No §11 row
carries that invariant, and neither does any of the named fixtures §11.1 to
§11.4. Measured on 2026-10-01 by `grep -i` for "identity", "S_X", "guard",
"ownership_complete" and "retained" over §11's lines: it returns sixteen
lines, and none names the §3.4 identity, its guard or which clause refused.
They name variant and context identity, the shared split's labelling,
attribution completeness, root retention, three configuration guards, an
under-reporting guard, edge-removal correctness and §11.3's retained package.
The nearest is "`impact` under incomplete attribution", whose "condition
stated" is §4.8's incomplete-attribution condition on `impact`, not the
identity; its gap reason reads it as a screen clause. The record's note,
written on 2026-10-04: gap batch 6 registered that row at `f822e91`, and
its reading, which replaced the gap reason, still reads "condition stated"
as a screen clause, INCOMPLETE with the boundary listed.

The row's content is not new. ADR-0004's *Required fixtures* F1 already
states what D8's geometry pins after step 8, "that the identity is *not*
asserted on this graph"
(`docs/decisions/ADR-0004-frontier-stopping-traversal.md:#`); that
requirement was never carried into §11.

Nothing in the repository can detect this. The registry check
(`internal/docs/matrix_test.go`) holds a bijection between the rows §11 has
and the union of its registry and its gap list, so a row that does not exist
is in neither and nothing fails. D37 files rows that are wrong as written, not
rows that are missing. The omission is visible in the ADR's own list:
ADR-0004's *Specification impact* names §3.2, §3.4, §4.8 and §6.2/§7, and no
§11, where ADR-0001 lists "**§11** — fixtures below"
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`) and
ADR-0003 lists "**§11** — **21** new fixture rows"
(`docs/decisions/ADR-0003-matched-packages.md:#`).

The consequence is the matrix's own: §11 makes a green matrix the
precondition of any corpus measurement, and a green matrix would say nothing
about rule 3. Should the owner add the row, the owner's ruling of 2026-09-26
(second set): Q4 is the cause under which `gapBudget` may rise with it.

Pointers, not obligations, measured on 2026-10-01 with `go test -run` and
by grep over `internal/docs` and `docs/`; none was then registered to any
row, and gap batch 3 registered the first at `5da45d5`.
`TestIdentityGuardRefusesOnLocalBoundaryAndMixedReading` and
`TestOwnerlessTargetRefusesTheIdentityOnTheFirstClause`, both in
`internal/collect/impact_test.go`, drive each clause's refusal through
`Collect` on real fixtures and pass. On the screen, the surface report prints
which clause refused (`internal/report/surface.go`), and
`TestTotalsCrossCheckIsMentionedOnlyWhenNotRun` in `internal/report` asserts
the second clause's statement and the roots it names, on `mixedreading`;
`TestOwnerlessTargetStillRanksWhatItCanAndSaysWhatItCannot`, also in
`internal/report`, asserts the first clause's, "attribution is incomplete",
on `ownerless`. Whether any of these would register a row the owner writes
is for that row's reading.

### D42 — §4.3's default order puts `replace-local` above `workspace-member` with no reason that reaches a workspace

Filed on 2026-10-03 at the owner's direction, after gap batch 5, as a
specification defect in D37's form. The owner's ruling, relayed from the
brief that directed this entry: the implementation is right and §4.3 is
defective. The proposal below is the owner's; the specification edit is
the owner's to make, and nothing in `spec/` is changed here.

**The shape.** A module that is a `go.work` member and is also named by an
in-repository `replace` directive in the root module's `go.mod`. It is the
shape of the corpus pilot's Kubernetes row, whose `go.work` uses `.` and 33
staging modules, a list "identical to the 33 in-repo `replace`"
(`docs/implementation/PILOT-REGISTRATION.md:#`) directives, and gap batch
5's `stagingwork` fixture reproduces it with four staging modules.

**What the implementation does.** Measured on `stagingwork` by the code and
semantic reviews of `42fa6d7` and `579bf41`, relayed from their reports:
`go list -deps -json ./cmd/app` reports each staging module with
`"Main": true` and no `Replace`, and pointing one root `replace` at another
directory leaves the build using the member's own directory. DepMag follows
that report: each staging module is `local`, `decided_by` `workspace-member`,
and the surface screen tags it `[go.work]`, measured by the implementer with
`depmag surface` on the fixture.

**What §4.3 says, read literally.** "A module can satisfy several rows
above: one resolved at a version and carrying a local `replace` satisfies
two. The default is the first that applies" (`spec/depmag_spec.md:791–792`),
and the order is "target > replace-local > version > workspace-member"
(`:795`). A module that is a member and named by a `replace` satisfies both
rows, and the order gives `replace-local`.

**Why the order is defective here.** §4.3's only reason for the rank of
`replace-local` concerns `version`: "`replace-local` before `version`,
because the replacement is what supplies the code, so classifying by the
version would describe a module the build does not use"
(`spec/depmag_spec.md:799–801`). In a workspace the root's `replace`
supplies nothing, so that reason does not reach this case, and §4.3 gives no
separate reason for `replace-local` above `workspace-member`. §4.4's own
example shows the Kubernetes shape displayed as the implementation displays
it: `k8s.io/api` and `k8s.io/apimachinery` tagged `[go.work]`, and only
`github.com/vendor/lib` tagged `[replace -> ./third_party/lib]`
(`spec/depmag_spec.md:929–931`). Read literally, the order contradicts that
example.

**Proposed, the owner's to apply.** `replace-local` requires the
replacement to apply: a `replace` directive that the build does not use, as
a root `replace` naming a workspace member is not used, does not satisfy the
row.

**A record that rests on the literal reading.** The pilot registration says
of every in-repository `replace` directive, "For row 1 this is what makes the
staging modules `local` rather than first-party"
(`docs/implementation/PILOT-REGISTRATION.md:#`). Under a workspace that
is false: `go.work` membership is what makes them `local`. It reaches the
`decided_by` and the screen tag of 33 modules in the pilot's Kubernetes row:
`workspace-member` and `[go.work]` as implemented, `replace-local` and
`[replace -> …]` under §4.3 read literally. That file is not changed here.

**In the registry.** "staging-module monorepo" asserts the class alone on
`stagingwork`, `local` under either reading, and its reading points here; the
basis stays unpinned until the specification is edited.

### D33 — Whether a replaced directory is displayed depends on how the working directory is spelled

**Ruled, with a standing cost; see below.** Moved here from *Open* when the
owner ruled on the report at `c521aa9`. The code has read lexically since
`fb680da`; `TestTargetReadsSymlinksLexically` pins the reading and the
standing cost. The `replace` display this entry was filed for still flips
with the spelling, as part of that cost.

The boundary D25 settled, the analysis root, is applied by comparing strings:
`canonicalModule` computes `filepath.Rel(root, Replace.Dir)` with neither side
resolved through symbolic links. A replacement written in go.mod as an
absolute path therefore lands inside or outside the root depending on the
spelling of the directory the tool runs from, against §9.4's "canonical
output does not vary with where the caller stood". D3 fixed the same pattern
for finding the root.

Measured with a binary built from `dcb2681`, on a scratch module under
`/private/tmp` whose go.mod has `replace example.com/pw/dep => <its real
path>/dep`: run from the real path, `depmag surface ./cmd/app` prints
`[replace -> ./dep]`; run from the same directory spelled through `/tmp`, it
prints `[replace -> a directory outside the analysis root]`, and the `--json`
document's `path_withheld` flips with it. First reported by the fixture review
of `2bf3a9f` (MILESTONE-0012).

Not ruled with this filing: resolving both sides would also turn a symlinked
replacement directory (`./link` pointing outside the root, read lexically
today) into a withheld one, so the repair is the lexical-versus-real reading
MILESTONE-0011 round 7 left open, beside D25.

The same question reaches `target`, and there the two readings do not fail
alike. Read lexically, as the toolchain resolves a pattern, a pattern spelled
by its real path under a root spelled through a symlink renders as an
absolute path spelled relatively: measured with a binary built from
`5dc13b4`, go.work at `/tmp/claude-501/bs/ws` using
`/private/tmp/claude-501/bs/ws/app`, run from the `/tmp` spelling, `surface
--json /private/tmp/claude-501/bs/ws/app/...` recorded
`./../../../../private/tmp/claude-501/bs/ws/app/...`, which climbs to the
filesystem root and names the directory from there (first measured by the
code review of `b3a9118`, with a replacement written by real path that is
withheld in `replace` and spelled out in `target`). That is D1's defect,
against ADR-0001's never-absolute rule. Read by real path, the same cases
give a relative path that may be ugly (`./../elsewhere/app/...` for a
workspace member that is a symlink out of the workspace) but names nothing
machine-local. The lexical reading has that inelegance too: where the link
and its target share a prefix, it renders a partial climb naming the real
directory. Measured with a binary built from `520170e`, go.work at
`…/sp/realdir/ws` using `…/sp/realdir/ws/app`, run from `…/sp/link/ws` with
`link -> realdir`: `surface --json …/sp/realdir/ws/app/...` records
`./../../realdir/ws/app/...`, exit 0, which the backstop below passes as a
lesser climb (first found by the review of `520170e`).

So both readings produce the inelegance, and both can reach the filesystem
root; what differs is the trigger. Read lexically, a spelling triggers it: a
root spelled through a link that crosses a top-level directory, with the
pattern spelled by real path, while a spelling that agrees across the root,
the working directory, the pattern and go.work's `use` line renders cleanly.
Read by real path, a location triggers it: a workspace member whose real
directory lies under a different top-level directory from the root's, with
no alternate spelling in play, renders from the filesystem root whatever is
typed. Computed, not run, by the review of `d8d4e77`, calling `renderTarget`
on the inputs each reading would give it: go.work at `/private/tmp/x/ws`,
`use ./app`, `app -> /Users/u/src/app`, `./app/...` from `ws` gives
`./app/...` read lexically and is refused read by real path. Before the
backstop the trigger meant an absolute path spelled relatively in `target`;
with it, a refusal.

**Ruled: the lexical reading**, by the owner on the report at `c521aa9`. The
code has read lexically since `fb680da`, so nothing changes in it; the
backstop below stays. Two grounds, the second decisive:

- *The toolchain boundary*, argued from §9's principle and not its text. §9
  says "DepMag does not reimplement module resolution, build-tag evaluation,
  vendor selection, or workspace semantics" (`spec/depmag_spec.md:2698`);
  symlink resolution is not in that list, so this is an argument from what the
  sentence is for. `go list` accepts the spellings it accepts and reports
  `Match` lexically, and `target` takes its canonical form from `Match`, so
  the lexical reading keeps one source where a real-path reading adds a
  second.
- *Avoidability.* The lexical reading fails, or diverges into a second
  identity (below), on a spelling, which a caller can change; the real-path reading fails on a layout, a member whose real
  directory is under a different top-level branch, which a caller generally
  cannot. A refusal of a legitimate layout every time is worse than a refusal
  of an odd spelling.

**§2.2's "two checkouts of one repository at different locations must remain
comparable" (`spec/depmag_spec.md:171-172`) is answered in most cases and
not in one, which is a standing cost.** Spelled consistently, both spellings
of one directory render one `target`. Divergence needs the root and the
pattern spelled differently; across a top-level directory that climbs to the
filesystem root, which the backstop refuses, so the incomparable case is an
error rather than a second identity. Within one top-level branch it is not
refused. Measured with a binary built from `c521aa9`, under
`/private/tmp/claude-501/res` with `link -> real`:

```text
go.work               run from     pattern                 target
use ./app             real/wsrel   ./app/...               ./app/...
use ./app             link/wsrel   ./app/...               ./app/...
use ./app             link/wsrel   <real>/wsrel/app/...    refused by go list
use ./app             link/wsrel/app ./...                 ./app/...
use <real>/wsabs/app  real/wsabs   ./app/...               ./app/...
use <real>/wsabs/app  link/wsabs   <real>/wsabs/app/...    ./../../real/wsabs/app/...
use <real>/wsabs/app  link/wsabs   ../../real/wsabs/app/... ./../../real/wsabs/app/...
use <real>/wsabs/app  link/wsabs   ./app/...               refused by go list
module mode           link/mod     <real>/mod/cmd/app      refused by go list
module mode           real/mod     <link>/mod/cmd/app      refused by go list
```

So the residual is narrower than a symlink anywhere below one top-level
directory: it needs a go.work naming its member by absolute path in one
spelling, analysed from the other. That analysis then carries
`./../../real/wsabs/app/...` from the link and `./app/...` from the real
directory, two identities for one analysis, against §2.2 (`spec/depmag_spec.md:171-172`). Every
other cross-spelled shape measured is refused by the toolchain. The
replacement display this entry was filed for is the same cost in `replace`:
an absolute replacement path is shown or withheld with the working
directory's spelling.

**The evidence is uneven.** The lexical half is measured end to end with
binaries. The real-path half is modelled: computed through `renderTarget` on
the inputs a real-path reading would give it, since no real-path
implementation exists to run, with one exception: for a symlinked member
typed as `./...`, the half-resolved `6410079` binary printed
`./../elsewhere/app/...`, which is the real-path answer too by construction:
a relative pattern joined to a resolved working directory is the same input
under both. The half-resolved variant stays recorded as
worse than both.

A third reading was tried and is worse than both: symlink-resolving the
analysis root and the working directory but not the pattern
(`6410079`). Its review measured `./../../../../../tmp/…/outsider/...` for an
absolute outside-root pattern typed through a symlinked working directory,
and `./../elsewhere/app/...` from inside a symlinked member where the root
gave `./app/...`, one analysis with two targets. It mixes the two readings in
one `filepath.Rel`; do not reach for it again.

Under the ruled reading, a backstop holds: `renderTarget` returns an error
for any rendering that is absolute or climbs every directory of the root,
asserted at runtime (`climbsToFilesystemRoot`, pinned by
`TestNoTargetIsRecordedFromTheFilesystemRoot`), so the measured shape above
now exits 2 with no result instead of recording the path.
`TestTargetUnderSymlinksIsNeverMachineLocal` asserts only that property on the
symlink shapes, not either reading's rendering. The toolchain refuses the
other cross-spelled shapes the reviews measured.

**ADR-0011, 2026-11-27.** The owner's decision of 2026-11-27 (ADR-0011,
R3) reverses this entry's ruling of the cross-top-level case: a pattern
spelled through one top-level directory, under an analysis root spelled
through another, now gives a result. Its rendering lies outside the root,
so it is recorded by a label with the rendering written beside it, a second
identity beside the `./` entry the other spelling records. The statement
above that "the incomparable case is an error rather than a second
identity" is therefore false from the commit that adds this paragraph. The
lexical reading stands and still decides inside and outside, and the cost
within one branch stands, now as a second label:
`TestTargetReadsSymlinksLexically` pins `module:example.com/app:...` with
`./../../real/ws/app/...` beside it. The cross-top-level case is pinned on
fixed paths by `internal/collect`'s
`TestATargetOutsideTheRootIsLabelledHoweverFarItClimbs`, and end to end by
`TestTargetUnderSymlinksIsNeverMachineLocal` and run 13 of `cmd/depmag`'s
`TestOutsideTargetsAndTypedPathsFixture`, both skipped where no symbolic
link crosses a top-level directory above the test's temporary
directory.

### D2 — The tool cannot run from a pure workspace root

**Fixed at `b03d7aa`, as a side effect.** No change was aimed at D2: the
owner's ruling 2 of step 16 part 2's envelope round moved where the declared
`go` and `toolchain` directives are read from, to the file the analysis root
is derived from (§2.2), `go work edit -json` when a go.work is
in effect, so no `go mod edit -json` runs at a pure workspace root. Measured
on a scratch workspace outside any module (`go env GOMOD` is `/dev/null`): a
binary built from `dcb2681` exits 2 with `go mod edit -json: go: go.mod file
not found`, one built from `b03d7aa` prints the `surface` screen, exit 0.
Pinned by `TestDeclaredDirectivesAreTheAnalysisRootFiles`, which runs from
such a root. `TestModEditRequiresAGoModFile` still holds: it is about the
toolchain command, not the tool. What D2 says must then be revisited, below:
ADR-0003's Alternative D pricing argument and its §4.3.1 example respell,
both of which assume the workspace root unusable. The owner takes that up as
its own round; ADR-0003 is Accepted and is not edited from a candidate.

`(*gotool.Runner).Directives` invokes `go mod edit -json` unconditionally
(`r.run("mod", "edit", "-json")`, `internal/gotool/gotool.go:202` at `d18ff23`). That
subcommand requires a `go.mod`, which a pure workspace root — a directory
holding `go.work` and no `go.mod` — does not have.

Measured: from such a root, the tool fails with `go mod edit -json: go.mod
file not found`. From a member directory it runs normally.

Related toolchain behaviour, measured on go1.26.3, and *not* itself a defect:

```text
$ cd <workspace root> && go list ./...
pattern ./...: directory prefix . does not contain modules listed in go.work
or their selected dependencies
```

so `./...` does not span a workspace from its root regardless of this defect.

**Severity:** the workspace geometry the spec describes is unusable from its
natural working directory.

**Shapes two arguments in ADR-0003** — Alternative D's pricing argument, and
the §4.3.1 example respell — both of which assume the workspace root is not a
usable working directory today. If this is fixed, both must be revisited.

### D3 — Symlinked analysis roots were compared inconsistently

**Fixed.** One side of an analysis-root comparison was canonicalized through
symbolic links and the other was not. On macOS this appeared under `/tmp`, but
the defect applied to any checkout reached through a symlink.

Both operands are now canonicalized. The regression test
`TestAnalysisRootIsFoundThroughASymlinkedWorkingDirectory` creates its own
symlink, so the property is tested independently of host directory layout.

### D6 — `--tests=include` and `only` report unaggregated variant counts, and `only` does not project

**Fixed at `e8659a0`.** Previously marked fixed at `997938a` and reopened
after review of `21d85a0`. Repaired at `452c82a`, `78e82a2`, `9555bc1`, `d3dfadc` and, on the
owner's fourth-round rulings, `e0ab41c`. Every finding this entry tracks is
fixed or recorded below as not surviving. What kept it open was that the
behaviour rested on rulings sitting below the specification; the text drafted
below, under *Proposed specification text*, has been applied by the owner,
which is what closed this entry. One structural repair is outstanding: the
proposed specification text below is a historical record of an applied change
and belongs in an ADR rather than inside a defect entry.

Introduced by the ADR-0003 implementation and filed rather than fixed, because
the repair is the next milestone's work and scoping it out on an unfiled
promise is what D1 and D2 exist to prevent.

Rule 7 requires the test-aware load, so `internal/collect/collect.go` now
selects `ListDepsTest` whenever the mode is not `exclude`. Before that change
both modes silently analysed `G_runtime`, which was worse. What the change
exposes is that the two reporting rules downstream of it do not exist yet.

Measured on `internal/collect/testdata/testseeds/app`, target `./a`:

```text
--tests=include   packages_reachable: 127   packages_with_module: 6
--tests=only      packages_reachable: 127   packages_with_module: 6
```

Byte-identical, and the six count `a`, `a [a.test]`, `b [a.test]`,
`s [a.test]`, `a_test [a.test]` and `a.test` as separate packages.

Two normative rules are unimplemented:

- **§10.3** — variants *"are aggregated by underlying package path only when a
  count or set is reported"*. These are reported counts and they are not
  aggregated. Confirmed by inspection: `internal/report` references neither
  `ForTest` nor any aggregation.
- **§10.2** — under `only`, reported sets are *"projected to `P_test_only`"*.
  No projection exists anywhere in `internal/` or `cmd/`, so `only` and
  `include` are the same code path from the load selection onward.

`matched_packages` is correct in both modes and is not affected: §8 exempts it
from aggregation and §10.2 exempts it from projection, which is exactly what
fixtures 14 and 15 pin. Those two fixtures were **regression guards** when
this entry was filed — with no projection or aggregation code to get wrong,
neither could fail — and they were labelled as such where they are written.
Since `997938a` both can fail, and each does under the mutation recorded at
the end of this entry; the comments where they are written now say so.

Related, same cause: `excludedSets` in `internal/ownership/classify.go` keys by
variant ID, so `excluded_total` overcounts in the same way once an asserted
module is matched with tests enabled.

**Severity:** counts reported under `include` and `only` are wrong against
§10.3, and `only` does not do what §10.2 says it does. No wrong ownership
results; the graph and the matched set are correct. §16 principle 7 favours
the current direction — nothing is hidden, some things are counted twice.

**The measurement above was taken through `--json`, which does not run from
`candidate/step10-cli`'s step-10 commit onward.** §13.1 step 10 refuses
`--json` by name pending step 16 (see D1's note for the same consequence), so
the two `packages_reachable` / `packages_with_module` figures cannot be read
back the way they were read. The defect is unchanged: nothing in step 10
touches aggregation or projection.

**Step 16 does not restore that reading.** Its `surface` document
(MILESTONE-0012) emits no count: `Counts` has no key in §8.4, whose views rule
withholds a count of a list the document carries, and `packages` is at
variant identity by §8.4's design. The step-16 emission of
`packages_reachable` this entry anticipates, here and in the `d3dfadc`
paragraph below, will not happen; the records were stale, not §8.4.

Measured at the step-10 commit, on `internal/collect/testdata/testseeds/app`,
target `./a`, through the new human surface:

```text
$ depmag surface --tests=exclude ./a   ->  stdlib packages reachable: 0
$ depmag surface --tests=include ./a   ->  stdlib packages reachable: 121
$ depmag surface --tests=only    ./a   ->  stdlib packages reachable: 121
```

`include` and `only` are still byte-identical **in their counts**, which is
this entry's §10.2 half — `only` is not projected — observed on a different
reported count from the one measured above.

(Precision, measured with `diff` on the two rendered screens: they are
not byte-identical as whole screens. Exactly one line differs, line 7, the
effective build context's `tests=include` against `tests=only` — which §7.6
requires and which no projection would change. Every count is identical. The
earlier sentence said "byte-identical" of the screens and was true only of the
figures.)

**Correction to the sentence above: it said "22-line screens" and the screens
are not 22 lines.** Re-measured by running
`depmag surface --tests=include ./a` and `--tests=only ./a` in this fixture
against builds extracted with `git archive` and counting with
`wc -l` / `grep -c .`: at `28b14e5` each screen is **32 lines, 23 of them
non-blank**; at `ac0a593` each is 31 lines, 22 non-blank. "22" was the
non-blank count on a basis the sentence never stated, and it went stale inside
the very commit that wrote it, because R5's replacement of `stdlib packages
reachable:` with a two-line `stdlib packages loaded:` label added a line. The
substantive claims are untouched: not byte-identical as whole screens, exactly
one line differs, it is literally line 7, and every count is identical — all
four re-measured at `28b14e5` here. The transcript block above is likewise a
measurement at `ac0a593`, where that line still read `stdlib packages
reachable:`; at `28b14e5` the same figures print under `stdlib packages
loaded:`.

The §10.3 half cannot be re-measured on this fixture
through the new surface: `testseeds` reaches no external package, and every
figure on the §6.2 screen except the stdlib line is quantified over external
surface. Re-measuring it needs either step 16, a fixture whose external
surface has test variants, or a test-level read of `collect.Result`.

**Fix belongs with the reporting boundary**, which is where both rules live.
The clause this sentence used to carry - "where §6.2/§6.3 surfaces are still
unbuilt" - is stale as of §13.1 step 10: those surfaces now exist
(`internal/report/surface.go`, `internal/report/impact.go`) and they render
the counts as they are, inheriting this defect rather than repairing or
narrowing it. Step 10 deliberately did NOT reject `--tests=include|only`,
which would have been a narrowing rather than a fix. The repair is §13.1 step
14. Fixtures 14 and 15 fail loudly if either rule is added and applied to
`matched_packages` by mistake.

**History.** `997938a` read each variant's underlying path from the Go
command's `ImportMap` into `model.Package.Path`, aggregated reported sets,
projected them under `--tests=only`, and took `P_runtime` from a second
`--tests=exclude` load (§10.3's last paragraph adopts a single load "only
after fixture equivalence with two separate loads is proven", and that is not
proven). It aggregated each per-variant set as its image. Review of `21d85a0`
showed that wrong (F1, F2 below), and the first repair, `452c82a`, applied
rulings the owner has since partly withdrawn. The second repair, `78e82a2` and
`9555bc1`, applies the owner's re-derivation against §10.2 and §10.3. The
third, `d3dfadc`, repairs five findings of review of `c197b76` and applies the
owner's reversal of decision B. The fourth, `e0ab41c`, applies the owner's
reversal of reading A.

**What decides the behaviour, below the specification.** The specification
is read-only to a candidate, and none of the following is written into it.

- *R1, retained wins (stands).* §10.3 aggregates "by underlying package path"
  and §3.2 defines `after` as a reachability set, so a path is in `after` iff
  some variant of it is, and it is lost only when every variant is lost. The
  §3.4 partition and per-root LOST disjointness then hold by construction and
  are asserted (`internal/collect/reported.go`).
- *Module rows derive from the projected package sets (stands).* §10.2's
  impact bullet projects "the reported package and module sets", and §8.1:
  "Views are derived, never stored in parallel".
- *Reading A, reversed by the owner at `e0ab41c`; see the fourth round below.*
  It read: `who` projects nothing under `--tests=only`. A reading, not a
  quotation: the specification does not say it in words, and it sits below
  the specification while the specification still permits alternatives (the
  owner groups it with R1, O4 and §14.5). Grounds: §10.2's surface bullet says
  "computed in `G_test` and then intersected with `P_test_only`" and its impact
  bullet "projected to `P_test_only`"; its `who` bullet says neither and names
  ownership and the removal condition as computed in `G_test`; and §8.2 puts
  `SubjectPackagesReached` inside `Owners`, so projecting `DistinctPackages`
  alone would let the parts exceed the whole. The one `--tests=only` change is
  the statement the `who` bullet requires, whether the subject is test-only or
  also present in `P_runtime`.
- *Ownership by path.* R1 applied to a set it did not name, not a fresh
  ruling. §4.8 defines ownerless as having no frontier-root owner and
  `ownership_complete` as owners(p) ≠ ∅ for every reachable external p, both
  on owners(p). Under R1 a path's owner set is the union over its variants,
  so a path is ownerless iff no variant has an owner, and completeness is
  evaluated per path on the same quantity. "Ownerless if any variant is"
  would contradict §4.8's "Too narrow": a package reachable both through a
  root and through F0 → L → E has an owner.
- *Root survival is projected under `--tests=only`: the owner's choice.*
  `RootStillReachable` and `RootOwnersAfter` are computed over the projected
  `after`, with owners by path. §10.2's impact bullet projects the reported
  package and module sets, and `RootOwnersAfter` is a module set, { Y ≠ X :
  ∃ p ∈ after, module(p) = X, Y ∈ owners(p) }. §3.3 requires the fact to be
  reported explicitly and does not fix its basis, so the specification
  permits both. This reverses decision B, recorded here at `c197b76`, which
  kept them on `G_test` on the ground that they are views of `after` and
  `after` is not a reported set. That ground was false: the module rows were
  already built from the projected `after`, one line below the two fields
  that passed through unprojected.
- *C: merges at the reporting boundary.* §10.2: "Merging happens at the
  reporting boundary and nowhere earlier". See *Item C* below.
- *Completeness is not projected*: it is §4.8's "∀ reachable external p :
  owners(p) ≠ ∅", a yes/no, evaluated per path, while the ownerless packages
  and the boundaries on the paths to them are a reported set and project.
- *Below the specification, on the owner's ruling:* the stdlib count and the
  unclassified local modules are not projected, and no specification text
  classifies them. The owner's fourth-round ground was measured false and
  replaced on review of `1796274`; see item 5 of the fourth round. The exclusion figures are not
  projected either, and here the ground is the owner's condition that if
  always-zero holds, not projecting them is an exception with a stated
  reason. It holds: projection
  would zero them on every target, since `P_test_only` holds external
  packages (§10.1) and an excluded package ends first-party (§4.6, the third
  clause of `excluded_by_rule`). At `c197b76` this bullet said projection
  "would change nothing"; it would zero them (on `testmodes` with
  `assert-x.json`, 1 package as reported, 0 if projected).

**Withdrawn, and not to be cited:** reading A (reversed at `e0ab41c`: `who`'s
package counts are projected); R3 ("`who` is projected under `--tests=only`",
replaced by reading A); R2's constraint that every figure on one screen share
one basis (replaced by labelling each figure with its basis); and R4's
exemption of `RootOwnersAfter` "pending the owner's answer" (replaced by
decision B, itself reversed at `d3dfadc`). Decision B is withdrawn too, on
false grounds, as above. R4's other classifications are replaced by the
grounds listed above. `452c82a` and its commit message cite R2-R4; the code
no longer does.

**Review of `21d85a0`**, re-measured with a binary built from it: F1,
`mixshared` (review CE2), `impact --tests=include ./... corp.example/e` printed
"Modules fully removed 1" beside "Still reachable through corp.example/y,
corp.example/z"; F2, `mixdirect`, `mixchain` and `mixchainboth` (CE1, A1, A2)
exited 2 under `--tests=include`; F3, no test covered `who`'s aggregation; F4,
`onlysurvive` (CE4), below. F1-F3 are fixed at `452c82a` by R1 and new tests;
`TestRetainedWinsWhenVariantsOfOnePathDiffer`,
`TestImpactRetainsAPathWhoseVariantSurvives` and
`TestMixedVariantTargetsAreReportedNotRefused` fail on `21d85a0`, and
`TestWhoCountsAPackageNotItsVariants` and
`TestWhoScreenCountsAPackageNotItsVariants` fail at `452c82a` when `who`
returns its unaggregated result.

**Review of `f406b51`**, each reproduced with a binary built from it before
repair, fixed at `78e82a2`:

1. `onlysurvive`: `who --tests=only --module ./app corp.example/m` printed
   "sole owner: corp.example/m" and a single-root removal condition, where
   `--tests=include` prints "shared by 2 direct roots". The cause was `who`'s
   projection, withdrawn R3; reading A removes it.
2. `localvariant` (new; `cmd/tool` imports `x` and the local module `l`, both
   import `e`, `e` imports `app/a`, `a_test` imports `y`, `y` imports `e`):
   `surface --tests=include ./...` printed "Totals cross-check not run …
   survives only across an unresolved local boundary: corp.example/x" while
   its table had no VIA-LOCAL column and `impact … corp.example/x` said "via
   unresolved local 0". Cause, confirmed in the code: the list was
   `TargetIdentity.RootsRetainingViaLocal`, built from the node-level
   `S_X^local` (`internal/reach/impact.go`), where node `e` survives the cut of
   `x` only through `l`; at path level `e` is retained through `y`, which owns
   its test variant. The cross-check is now computed on the reported sets, and
   its path-level identity asserted when §4.8's guard admits it.
3. `onlyownerless/app`: `who --tests=only --package ./... corp.example/e`
   dropped the INCOMPLETE line that `--tests=include` prints naming
   `example.com/oo/tools`. Same cause as 1.

On `f406b51`, `TestWhoIsNotProjectedUnderTestsOnly`,
`TestWhoScreenUnderTestsOnlyIsNotProjected` and
`TestCrossCheckAgreesWithTheTable` fail. `variantmix_test.go` as committed
does not build there - `TestCrossCheckIsReadOffTheReportedSets` and
`TestReportedEqualsAnalysedWithoutTests` read `Reported().Identity` - so the
run on `f406b51` used a copy with the first removed and the second's identity
lines cut. `TestCrossCheckIsReadOffTheReportedSets` fails at `78e82a2` when
the reported identity is replaced by the node-level one. (At `c197b76` this
paragraph said only that one test did not compile.) The
review also found two mutations that survived every test, both projecting
completeness: computing `who`'s boundaries and unnamed walk over its projected
subject, and reading surface attribution as complete when the projected
ownerless set is empty. The first targets code `78e82a2` deletes; applied to
`f406b51` it fails `TestWhoIsNotProjectedUnderTestsOnly` and
`TestWhoScreenUnderTestsOnlyIsNotProjected`, and its equivalent at `78e82a2`
(completeness forced true when every test-only subject package is owned)
fails the first of them on `onlyownerless` `./...` and `./lib2`. The second,
applied at `78e82a2`, fails
`TestSurfaceStatesIncompletenessWithNoTestOnlyOwnerlessPackage` on the new
`./lib2` target, whose test-only package is owned and whose runtime package is
reached only through a local module.

**Item C, at `9555bc1`.** `build()` no longer fills `Result.Counts` and
classification keys its exclusion sets by node; the reporting view merges
both by path. A scratch harness (not committed) rendered `surface`, `impact`
for every root and `who` for every reachable external subject in both kinds,
under all three modes, on all 42 printed-command targets plus `testmodes` with
`assert-x.json` (129 sections, no collection failed), in `git archive` copies
of `78e82a2` and of `9555bc1`: 28254 lines each, `cmp` identical. The harness
sees the change: with the merges removed from the reporting view, 112 lines
differ, all of them the `assert-x.json` exclusion figures reading 2 packages
for 1. No screen renders `Counts.Packages` or `ModulePackages`, and no fixture
has a standard-library variant, so the render does not see the Counts half.
At `c197b76` this paragraph said `TestReportedPackageCountsAggregateVariantsByPath`
pinned it; that test then asserted `Counts.ModulePackages` alone, and keying
`Counts.Packages` by node ID passed every test (review of `c197b76`, finding
5). Since `d3dfadc` it asserts `Counts.Packages`, emitted as
`packages_reachable` at step 16, against the distinct package paths, and that
mutation fails it: "Counts.Packages = 134, want 133 distinct package paths".

**The exclusion measurement**, taken at `452c82a` by a scratch test not
committed (`go test ./internal/collect -run TestMeasureExclusionProjection -v`
in a `git archive` of it), asserting one module first-party at a time:

```text
testmodes ./...   corp.example/x     excluded [x]            ∩ P_test_only []  absent from runtime load []
testmodes ./...   corp.example/tdep  excluded [tdep]         ∩ P_test_only []  absent from runtime load [tdep]
testmodes ./...   corp.example/both  excluded [both testkit] ∩ P_test_only []  absent from runtime load [testkit]
testmodes ./...   corp.example/only  excluded [only]         ∩ P_test_only []  absent from runtime load [only]
onlysurvive ./app corp.example/m     excluded [m m2]         ∩ P_test_only []  absent from runtime load [m2]
mixchain ./...    corp.example/x     excluded [x]            ∩ P_test_only []  absent from runtime load []
```

**Fixtures 14 and 15 are discriminators**, measured at `997938a`, `452c82a`
and `d3dfadc`: routing `matched_packages` through the aggregation fails
`TestVariantIdentitySurvivesEmission`, through the projection
`TestTestsOnlyDoesNotProjectMatchedPackages`; projecting F0 fails
`TestFirstPartyClosureOnlyModeMembershipMatchesInclude`.

**Findings that do not survive**, each with the reason:

- (a)/F4, "Modules fully removed 1" beside "Still reachable through
  corp.example/r" on `onlysurvive` under `--tests=only`. The specification
  permits both bases for root survival (§3.3 does not fix one); the owner
  chose to project it, which resolves this at `d3dfadc`. The screen now reads
  "Modules fully removed 1" beside "Root module still reachable on the
  test-only surface: no". At `c197b76` this item said both sides were
  determined by the specification; they were not.
  `TestOnlySurviveProjectsTheModuleRow` pins both.
- (b), `who`'s completeness beside projected owners: dissolved, because `who`
  projects nothing (reading A).
- (c), the attribution block: completeness is §4.8's yes/no over reachable
  external packages, not a reported set, while the ownerless set is a
  reported set and projects. The screen labels both.
- (d), exclusion figures net of the runtime load: not a finding. "Always zero
  after projection" holds by definition (§10.1, §4.6's third clause), and the
  six measurements above agree.

**Review of `c197b76`**, fixed at `d3dfadc`. Measured with a binary built from
`git archive d3dfadc` unless stated:

1. A package reported both ownerless and owned. On `ownedvariant` (new, the
   reviewer's graph: `localvariant` without `corp.example/x`, so `tool → l →
   e → a` and `a_test [a.test] → y → e [a.test]`), `c197b76` printed an
   ownerless count and "INCOMPLETE" beside `who`'s "sole owner:
   corp.example/y", and `TestAttributionIsCompleteWhenEveryPathHasAnOwner`
   fails there on both. `Reported.OwnerlessPackages` was the image of the
   node-level ownerless set. Now `surface --tests=include ./...` reads
   "complete", prints no ownerless count, and shows `corp.example/y` with
   LOST 1 and VIA-LOCAL 1; the cross-check is not run, naming `y`. The
   reviewer's partial fix - ownership per path, completeness per node - is a
   mutation `TestOwnershipIsDecidedPerPath` and the screen test both fail, as
   does the `c197b76` form. The reviewer found no test pinning this either way.
2. The empty-table message read the unprojected node-level count. On
   `onlyownerless` `./lib3` (new target: `lib3.go` imports
   `example.com/oo/tools`, `lib3_test.go` only `testing`), `surface
   --tests=only ./lib3` now ends "none. This target reaches no test-only
   external package, so there is no test-only surface to rank. Checked, and
   there was nothing." `TestEmptyTableUnderTestsOnlyReadsTheProjectedSurface`
   fails on `c197b76`.
3. Decision B reversed, above. `impact ./app corp.example/m` on `onlysurvive`:
   under `--tests=include` "yes — cutting these edges does not remove the
   module from the target" through `corp.example/r`, as before; under
   `--tests=only`, which printed the same at `c197b76`, now "Root module still
   reachable on the test-only surface: no". `impact ./... corp.example/x` on
   `testmodes` reads "no" in both modes, as before, the only-mode heading now
   naming the test-only surface. Root survival is no longer listed as not
   projected. `TestOnlySurviveProjectsTheModuleRow` pinned decision B, the only
   test that did; its expectation changes because the owner reversed the
   decision, not to make a failing test pass. RootOwnersAfter can still be
   empty while RootStillReachable is true in both modes: on `onlylocal` (new;
   the test imports `corp.example/t` directly and through the local module
   `tt`), `impact ./lib corp.example/t` reads "yes" and "no direct root" under
   both, `TestRootSurvivesOnlyAcrossALocalBoundaryInBothModes`.
4. The exclusion wording, corrected above and in
   `internal/ownership/classify.go`.
5. The Counts test, corrected above.

Listed by the owner, not repaired: the exclusion merge is untested under
`--tests=only`; the projection statement's claims about the assertion and
unclassified-local blocks are unchecked; impact's refusal for a non-root counts
`G_test` with no basis label while `surface` prints the projected figure;
`ExcludedPackages()`'s comment says "by underlying path" of a set that is
node-keyed until `ReportByPath`; `aggregateWho`'s error lacks the "internal
invariant violated" prefix.

**Fourth round: the owner's rulings on the specification text.** The owner
ruled on six edits to `spec/depmag_spec.md`, supplying the decisions and no
wording. Two reverse shipped behaviour and are implemented here; four record
behaviour already shipped, each confirmed in the code. Item 6 is also O4's
(`docs/decisions/PENDING-DECISIONS.md`).

1. *A path is lost only if every variant of it is lost* (R1, already
   implemented). Confirmed in `internal/collect/reported.go` at `a3ef2d5`:
   `after` is built by path (`after[pathOf[id]] = true` for every analysed node
   not in the node-level `LostPackages`, line 333) and a path is lost when it is
   not in it (line 339). On `mixshared`, `depmag impact --tests=include ./...
   corp.example/e` prints "Packages lost 0", "Modules fully removed 0" and
   "Still reachable through corp.example/y corp.example/z".
2. *A path's owners are the union over its variants* (already implemented).
   Confirmed at `a3ef2d5`: owner sets are merged by path (line 253), a path is
   ownerless when its merged set is empty (line 299), and completeness is read
   off that (line 302). On `ownedvariant/app`, `surface --tests=include ./...`
   prints "Ownership attribution complete".
3. *Root survival and `RootOwnersAfter` are projected under `--tests=only`: the
   owner's choice* (already implemented at `d3dfadc`). Confirmed at `a3ef2d5`:
   both are read off the path-level `after` restricted by `keep`, the
   projection (lines 368 and 371). On `onlysurvive`, `impact --tests=include
   ./app corp.example/m` prints "Root module still reachable / yes — cutting
   these edges does not remove the module from the target", and under
   `--tests=only` "Root module still reachable on the test-only surface / no".
   The owner's reason, for the specification: `only` narrows everything to
   what tests add; the whole-build answer is what `--tests=include` is for.
4. *`who`'s counts are projected; its owners and removal condition are not.*
   Reverses reading A, fixed at `e0ab41c`. The reason §10.2 gives for keeping
   ownership in `G_test` - "truncating those paths would produce false owners"
   - protects which owners appear; it does not reach the counts, and projecting
   a count cannot invent an owner. `WhoReport` carries `Packages` and `Reached`
   beside an unprojected `OwnershipResult`, whose `Assert` requires every
   owner's count to be at least 1 and so cannot hold a projected zero.
   Measured with a binary built from `a3ef2d5`: on `onlysurvive`,
   `who --tests=only --module ./app corp.example/m` prints "Reachable packages
   in this module on the test-only surface 1", `corp.example/m` "reaches 1
   package" and `corp.example/r` "reaches 0 packages", and "shared by 2 direct
   roots"; under `--tests=include` it prints 2, 2 and 1 and the same owners.
   On `testmodes`, `who --tests=only --package ./... corp.example/x` prints 0
   and "sole owner: corp.example/x"; `--module corp.example/both` prints 1,
   with `both` and `only` at 1 each; `--package corp.example/tdep` prints 1.

   The brief asked for a fixture in which "a test-only `who` subject has an
   owner whose reached set includes runtime packages". Read literally, none
   can exist: a subject §10.2 calls test-only has no package in `P_runtime`,
   so no owner of it reaches a runtime package of it, and projection leaves
   its counts unchanged (`corp.example/tdep` above). The discriminating case
   is a `--tests=only` subject with packages on both sides, which `onlysurvive`
   (`corp.example/m`) and `testmodes` (`corp.example/both`) already are, so no
   fixture was added. `TestWhoProjectsCountsNotOwnershipUnderTestsOnly` asserts
   the owner set, paths, completeness and boundaries unchanged between
   `include` and `only` and the counts projected, on those and on `tdep`;
   `TestWhoScreenUnderTestsOnlyProjectsTheCountsAlone` asserts the screen.
   Measured at `a3ef2d5`: passing `nil` for `P_runtime` to the projection
   fails both. The other mutation drops from `WhoReport.Owners` every owner
   whose projected count is zero; it fails
   `TestWhoProjectsCountsNotOwnershipUnderTestsOnly`, and then panics rather
   than failing, in both `internal/report` and `cmd/depmag`:
   `internal/report/who.go`'s `removalCondition` indexes `Owners[0]` on a
   result whose owners it emptied, in
   `TestWhoUnderTestsOnlySaysWhetherTheSubjectIsTestOnly` and in
   `TestEveryPrintedCommandRunsAsPromised` (`localvariant` under
   `--tests=only`). The panic stops each package before its other tests run,
   so what it demonstrates is that the mutation is caught, not which tests
   catch it.

   *Two values for one field, and the half that bites.*
   `model.OwnershipResult.Assert` requires every owner's
   `SubjectPackagesReached` to be at least 1 (`SubjectPackagesReached < 1`,
   `internal/model/model.go:943`), while E4 below permits a projected 0
   (`corp.example/r` above). The assertion cannot fire today: it runs on the
   unprojected `G_test` result, and the projected count travels separately, in
   `WhoReport.Reached` (`Reached map[model.ModuleID]int`,
   `internal/collect/who.go:50`, filled at line 105). Step 16 is where that
   stops being true. §8.2 has one `SubjectPackagesReached` per owner, and if
   JSON emission writes the projected value into that field and asserts the
   result, `Assert` refuses every `--tests=only` result with an
   owner that reaches no test-only package. Step 16 must either relax the lower
   bound under `--tests=only` or keep the projected count out of the asserted
   value.
5. *Never projected: the stdlib count, the unclassified local bucket and the
   exclusion figures* (already implemented). Confirmed at `a3ef2d5`: the stdlib
   count is `Counts.StandardPackages` over every loaded package (line 232),
   the local bucket is `localBucket` over `r.Modules`
   (`internal/report/surface.go`), and the exclusion figures are merged by path
   (line 234) with no projection. On `testmodes`,
   `surface --tests=only --config assert-x.json ./...` lists "the stdlib count,
   the ownership assertions" as not projected and prints "corp.example/x
   first-party (1 module, 1 package excluded)".

   *The exclusion figures: the ground holds, measured.* A scratch test, not
   committed, first run at `be59f7d` and re-run at `a3ef2d5` with the same
   results, collected each target under
   `--tests=only` and intersected `ExcludedPackages()` with the projected
   `Reported().ExternalPackages`. It covered the six targets of the
   measurement at `452c82a` above, plus every fixture carrying a
   configuration:

   ```text
   testmodes ./...          corp.example/x      excluded 1  ∩ P_test_only 0  test-only without the assertion []
   testmodes ./...          corp.example/tdep   excluded 1  ∩ P_test_only 0  test-only without the assertion [tdep]
   testmodes ./...          corp.example/both   excluded 2  ∩ P_test_only 0  test-only without the assertion [both/testkit]
   testmodes ./...          corp.example/only   excluded 1  ∩ P_test_only 0  test-only without the assertion [only]
   onlysurvive ./app        corp.example/m      excluded 2  ∩ P_test_only 0  test-only without the assertion [m/m2]
   mixchain ./...           corp.example/x      excluded 1  ∩ P_test_only 0  test-only without the assertion []
   testmodes ./...          assert-x.json       excluded 1  ∩ P_test_only 0  test-only without the assertion []
   classified ./app/cmd/app .depmag.json        excluded 0  ∩ P_test_only 0  test-only without the assertion []
   versioned ./...          .depmag.json        excluded 2  ∩ P_test_only 0  test-only without the assertion []
   versioned ./cmd/v        .depmag.json        excluded 2  ∩ P_test_only 0  test-only without the assertion []
   matchednotreachable/dep  .depmag.json        excluded 0  ∩ P_test_only 0  test-only without the assertion []
   ```

   Zero on all eleven. The last column shows the zero is not vacuous: in four
   runs the excluded packages would have been test-only surface had the
   module not been asserted, and projection would still report 0. A twelfth,
   `assertedtail ./...`, did not load in the fixture's own directory
   ("directory prefix . does not contain modules listed in go.work"), a
   failure unrelated to test mode, and measured nothing.

   *The stdlib count and the local bucket: the first ground was false, and is
   replaced.* The owner first gave the ground that they do not vary with test
   mode. Measured with a binary built from `a3ef2d5`: on `testseeds/app`,
   `surface ./a` prints "stdlib packages loaded: 0" under `--tests=exclude`
   and 128 under `include` and `only`; on `onlylocal/app`, `surface ./lib`
   prints no unclassified local module under `exclude` and "Unclassified local
   modules: 1 / example.com/ol2/tt [go.work]" under `include` and `only`. On
   review of `1796274` the owner dropped that ground and took the reviewer's,
   which covers all three figures and is what E5 states: projection
   intersects with `P_test_only`, which holds external packages only, and
   none of the three is about external packages, so projecting any of them
   yields zero on every target. For the exclusion figures that is measured
   in the table above. For the other two, a scratch test, not committed, run
   in a copy of `7470979` and re-run at `a3ef2d5` with the same results,
   collected each target under `--tests=only` and
   intersected the reported `P_test_only` with the loaded standard-library
   package paths, and its modules with the unclassified `local` modules:

   ```text
   testseeds/app      ./a        stdlib 128, projected 0   local modules 1, projected 0
   onlylocal/app      ./lib      stdlib 128, projected 0   local modules 1, projected 0
   testmodes          ./...      stdlib 128, projected 0   local modules 0, projected 0
   onlyownerless/app  ./...      stdlib 128, projected 0   local modules 2, projected 0
   dupimport          ./cmd/app  stdlib 128, projected 0   local modules 0, projected 0
   localvariant/app   ./...      stdlib 128, projected 0   local modules 1, projected 0
   onlysurvive        ./app      stdlib 128, projected 0   local modules 0, projected 0
   ```

   The real output agrees: `surface --tests=only ./lib` on `onlylocal/app`
   prints "stdlib packages loaded: 128" and the `example.com/ol2/tt` bucket,
   and names both under "Not projected".
6. *`who` on a reachable non-external subject: exit 0, no number.* Reverses
   O4's refusal, fixed at `8d5506a`. See O4 for the decision and the evidence.

**Proposed specification text.** Each block quotes the current text exactly,
then the proposed replacement. Two numbering systems meet in this entry, and
typography tells them apart, without exception. A **backticked** citation —
`spec/depmag_spec.md:N`, or a bare `:N` continuing one — points at the
specification **as applied**. A **bare** line number in prose — "line 1253",
"lines 1881–1908", and the `Current (lines …)` markers — is
**pre-application**: the specification at `8d5506a`, unchanged since
`44c1cb5`, each re-read before quoting. The pre-application numbers are kept
so that each block still says what it replaced and where it stood, and so that
a counterfactual about what §6.4 line 1568 *would still say* stays a claim
about text that no longer stands there. Stated typographically rather than by
context, the rule needs no adjudication per citation, and a citation check can
validate the backticked ones against the current file and skip the rest. The
sections the proposed text cites were re-read at `7470979`, pre-application:
§10.1's set definitions at lines 2203–2205, §2.3's classes at 203–211, §4.4 at 772–774,
§5.1 at 1294–1296, and §4.6's `excluded_by_rule` at 951–955 with its third
clause at 966–968. The owner's §10.3 citation, 2286–2299, is right: the
heading is line 2286 and the paragraph E1 replaces ends at 2299.

*E1. §10.3 — a path's status under aggregation (item 1)*

Current (lines 2297–2299):

````text
These are distinct nodes during analysis and are aggregated by underlying
package path only when a count or set is reported (§10.2). Classification uses
the structured `ForTest` field, never parsing of bracketed display names.
````

Proposed:

````text
These are distinct nodes during analysis and are aggregated by underlying
package path only when a count or set is reported (§10.2). Classification uses
the structured `ForTest` field, never parsing of bracketed display names.

Aggregation decides a path's status from its variants, and retained wins. A
path is reachable when some variant of it is reachable, and it is in `after`
when some variant of it survives the cut, since §3.2 defines `after` as a
reachability set. A path is therefore lost only when every variant of it is
lost. No path is reported both lost and retained, and the §3.4 partition and
the pairwise disjointness of `LOST` hold for paths because they hold for the
variant nodes: a path lost under two roots would put a reachable variant in
both roots' `L` sets. A path's owner set is merged the same way (§4.8).
````

*E2. §4.8 — ownership of a path (item 2)*

Current (lines 1204–1215):

````text
The correct definition is stated on the owner sets the tool already computes:

```text
owners(p) = { X : p ∈ R_X }

ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅
```

A package with no frontier-root owner is **ownerless**: every path to it
leaves `F0` through an unresolved `local` module. Only the local boundaries
lying on ownerless paths are reported as unresolved; a `local` module sitting
downstream of a root is not a boundary and is not listed.
````

Proposed:

````text
The correct definition is stated on the owner sets the tool already computes:

```text
owners(p) = { X : p ∈ R_X }

ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅
```

A package with no frontier-root owner is **ownerless**: every path to it
leaves `F0` through an unresolved `local` module. Only the local boundaries
lying on ownerless paths are reported as unresolved; a `local` module sitting
downstream of a root is not a boundary and is not listed.

Under a test-aware load one package can be several variant nodes (§10.3), and
`p` above is the package path, not the node. A path's owners are the union of
the owners of its variants. A path is ownerless only when no variant of it has
an owner, and `ownership_complete` is judged on those merged owner sets, one
per reachable external package path. A variant reached only through a `local`
module does not make its package ownerless when another variant of the same
package has a root owner: that is the "too narrow" case above, with the two
routes arriving at different variants of one package.
````

*E3. §10.2 — `impact` under `--tests=only` (item 3)*

Current (lines 2260–2263):

````text
- **`impact`** — entry edges are removed from `G_test`. The reported package
  and module sets are projected to `P_test_only`. The partition is preserved
  under projection, since intersecting a partition with a fixed set yields a
  partition of the intersection.
````

Proposed:

````text
- **`impact`** — entry edges are removed from `G_test`. The reported package
  and module sets are projected to `P_test_only`. The partition is preserved
  under projection, since intersecting a partition with a fixed set yields a
  partition of the intersection. Whether the root module is still reachable
  after the cut, and through which other roots (§3.3), are read off the
  projected `after` as well, like the module rows. That is a choice, not a
  consequence of the rest of this section: §3.3 requires the facts to be
  reported and does not fix their basis. It is made because `only` narrows
  everything `impact` reports to what tests add; whether the module survives
  anywhere in the test-aware build is what `--tests=include` answers. The
  output says that these facts are about the test-only surface.
````

*E4. §10.2 — `who` under `--tests=only` (item 4)*

Current (lines 2264–2268):

````text
- **`who`** — the subject is resolved against `G_test`. Ownership and the
  removal condition are computed in `G_test`, because a test-only route may
  pass through runtime packages and truncating those paths would produce false
  owners. The result states whether the subject is test-only or also present
  in `P_runtime`.
````

Proposed:

````text
- **`who`** — the subject is resolved against `G_test`. "Ownership" here means
  which direct roots own the subject and what follows from that: the owners,
  one shortest path per owner, the removal condition, and whether that
  condition is complete, with the boundaries that make it incomplete. It does
  not mean the package counts. Ownership in this sense is computed in `G_test`
  and is not projected, because a test-only route may pass through runtime
  packages and truncating those paths would produce false owners. The package
  counts are projected: the subject's distinct package count and each owner's
  `SubjectPackagesReached` (§8.2) count only the subject's packages in
  `P_test_only`. The reason for keeping ownership in `G_test` protects which
  owners appear, and projecting a count cannot add or remove an owner, so an
  owner that reaches only runtime packages of the subject stays listed with a
  count of zero. Both counts are intersected with the same set, so no owner's
  count exceeds the subject's. The result for an external subject labels the
  two counts as test-only and states whether the subject is test-only or also
  present in `P_runtime`: that is a statement of membership in `P_test_only`
  or `P_runtime`, and both sets hold external packages (§10.1).
````

*E5. §10.2 — what is never projected (item 5)*

Current (lines 2270–2271):

````text
Projection is applied to reported sets only. It is never applied to the graph
before analysis.
````

Proposed:

````text
Projection is applied to reported sets only. It is never applied to the graph
before analysis.

Three reported figures are never projected, under any command, for the
reason given once below:

- the standard-library count (§5.1);
- the unclassified `local` modules (§4.4);
- what each ownership assertion excluded, per rule and in total (§4.6).

Projection intersects a reported set with `P_test_only`, and `P_test_only`
holds external packages only (§10.1). None of the three figures is about
external packages: a standard-library package belongs to no module and is
excluded from every third-party metric (§5.1); an unclassified `local` module
is in the class `local`, not `external` (§2.3); and every package an
assertion excluded has final class first-party (§4.6, the third clause of
`excluded_by_rule`). Projecting any of them would therefore yield zero, or an
empty list, on every target, and a target on which one is non-empty after
projection would falsify this. They are reported as under `--tests=include`.
The unclassified `local` modules would stay on the screen regardless: §4.4
requires them to be rendered beside the counts they are excluded from.
````

*E6. §6.4 — a reachable subject that is not external (item 6)*

Current (lines 1505–1512):

````text
Subject resolution precedence:

```text
1. exact reachable package match   -> package query
2. exact reachable module match    -> module query
3. both match                      -> report ambiguity, require --package / --module
4. no match                        -> error, with near candidates if cheap to compute
```
````

Proposed:

````text
Subject resolution precedence:

```text
1. exact reachable package match   -> package query
2. exact reachable module match    -> module query
3. both match                      -> report ambiguity, require --package / --module
4. no match                        -> error, with near candidates if cheap to compute
```

Rules 1 and 2 match a reachable subject of any class. A first-party package or
module, a package or module of an unclassified `local` module, and a
standard-library package are all reachable matches, and asking about one is a
well-formed question, not an error. `who` answers it and exits 0 (§6.1). The
answer states that the subject is reachable, says what it is, and says that
`who` answers which third-party dependencies keep something reachable, which
is not a question about this subject. For a package or a module, what it is
means the class §4.3 gave the module. A standard-library package, which
belongs to no module §4.3 classifies, is named as a standard-library package
that belongs to no module, and a name whose package and module readings
differ in class is named with each reading's class (below). It reports no
owners, no package count and no removal condition, and no zero or empty list
in their place. `R_X` holds external packages only (§3.4), so no `R_X` can
contain such a subject: there is no root to list, and none over whose `R_X` a
removal condition is stated (below). A zero or an empty list in either place
would read as "no direct root keeps it reachable", which can be false: a
direct root that imports a `local` module keeps that module reachable
although no `R_X` contains it.

The package count is absent for a different reason. It is a figure of the
third-party code surface, which is what §1 scopes all three commands to; a
first-party or `local` module does not contribute to that surface (§2.3), and
a standard-library package is excluded from every metric over it (§5.1). The
question the user asked is well formed and is answered; what the count would
measure is not part of that answer. Reported as zero it would say instead
that none of the subject is reachable, which the answer's own first line
denies.

Under `--tests=only` the answer carries no test-only statement, since
`P_runtime` and `P_test_only` hold external packages only (§10.1).

Rule 3 is applied after the class of each reading is known. When both readings
match and neither is `external`, there is nothing to choose between: if the
two readings have one class the subject is answered as a module, as above,
and if their classes differ the answer names each reading with its class.
When exactly one reading is `external`, the ambiguity is reported and only
that reading's `--package` or `--module` form is offered. When both are
`external`, rule 3 applies as written.
````

*E6 is amended* on the owner's final ruling for the batch, after review of
`d6dd741`, and again on review of `4ce7016`. Three changes:

- The sentence *"The machine-readable result carries the subject, its kind and
  its class, and none of §8.2's other fields"* is deleted, not narrowed. A
  standard-library package has no class: §8 allows exactly three values,
  `"first-party" | "external" | "local"` (`spec/depmag_spec.md:2135`), and
  `reach.SubjectError.Class` is left empty for it (`Class`,
  `internal/reach/who.go:71–73`). A name whose package and module readings
  differ in class has two classes, and "its kind" has the same problem. For a
  module the field would duplicate `Module.Ownership`
  (`spec/depmag_spec.md:2146`), against §8.1's "One source of truth per fact"
  (`:2413`) and principle 24 (`:3835`). The machine-readable form is left
  undecided, to step 16 (O4); the no-number constraint is not (see
  *Cross-references*).
- *"names its class as §4.3 classified it"* was undefined for the standard
  library, since §4.3 classifies modules. The replacement text says what the
  screen prints, measured with a binary built from `a3ef2d5`, each exiting 0:
  `who --tests=include ./cmd/app testing` on `dupimport` prints "Yes, testing
  is reachable from ./cmd/app: it is a standard-library package, which belongs
  to no module."; `who ./cmd/app example.com/ml/tools` on `mixedlocal` prints
  the subject line "example.com/ml/tools, as a package and as a module" and
  "it is both a package of this target's graph, in a module classified
  `first-party`, and a module of this target's graph, classified `local`.";
  `who ./cmd/v corp.example/auth` on `versioned` prints "it is a module of
  this target's graph, classified `first-party`."
- The reason for reporting no owners, condition or zero no longer reads
  *"`owners(p)` is defined over `R_X`, which holds external packages only
  (§3.4), so such a subject has no owner set"*. That sentence holds only if
  `owners(p)` at §4.8 line 1207 is undefined outside external packages; if it
  is defined and empty there, the subject has an owner set, the empty one. The
  replacement rests on what an `R_X` can contain, as E7's does, and that no
  `R_X` can contain such a subject follows from §3.4 alone. A zero would read
  as "no direct root keeps it reachable", and on `localdownstream` the root
  `corp.example/x` keeps the `local` module `example.com/ld/tools` reachable
  (E7's commentary gives the path). A draft of this reason also said that no
  direct root owns such a subject "in §4.8's sense"; that phrasing asserts
  something about §4.8's ownership predicate for a subject outside its
  subject matter, so it is gone too. Do not simplify E6 back toward either
  reading; the question is O7.
- **The ground for reporting no package count is what the figure measures,
  not what its value would be.** The step runs: the count is a figure of the
  third-party code surface, which is what `who` reports on for an external
  subject; §1 scopes all three commands, `who` included, to questions "about
  the third-party code surface of a selected build target"
  (`spec/depmag_spec.md:9`); a first-party or `local` module does not
  contribute to that surface (`:354`); and a standard-library package is
  excluded from every metric over it (`:1564`). So the count is a figure of a
  surface this subject is outside, and E6 has it absent rather than zero —
  which is how E6 states the other three. The question the user asked is
  still answered; the count is not part of that answer.
  - §5.1 is load-bearing, not decoration: §2.3 classes every **module**
    (`:346`), and a standard-library package belongs to none, as E6's own
    text says. Without `:1564` the ground would have a hole exactly where O4
    has a case, `dupimport`'s `testing`.
  - §1's own gloss of `who`, "an indirect module or package" (`:15–16`), is
    not cited: it carries no class, so it would reopen the argument the next
    point closes.
  - An earlier draft derived the count from the per-owner counts, and that is
    withdrawn: §6.4's sole-owned screen prints the count with no per-owner
    figure (`:1907–1925`), §8.2 declares `DistinctPackages` without reference
    to owners (`:2457`), and the code counts the subject's reachable packages
    of any class.
  - That §6.4 labels the figure "Reachable packages", with no third-party
    qualifier, proves nothing either way: §6.3 labels `impact`'s figure
    "Reachable packages" too (`spec/depmag_spec.md:1728`), and that one is
    `R_X`, external by §3.4's definition (`:564`) — which
    `internal/report/impact.go:135–140` (`Reachable packages is this root's
    REACH`) states where it prints the label.
  - A second rebuttal, that §4.4 has the specification print a count of
    non-external things, is dropped. It does not answer the objection: §4.4's
    bucket is rendered beside the counts it is excluded from
    (`spec/depmag_spec.md:920`), which makes it a label on someone else's
    figures rather than a figure inside `who`'s answer. An earlier draft gave
    the §6.3 point's reason for dropping it, which was the wrong reason.
  - **Bound, and E6 keeps to it:** for a `local` subject this ground licenses
    "outside the third-party surface", not "not third-party code". §4.3's
    classification table gives the basis for `replace` into a directory
    inside the analysis root as "may be own code, may be a vendored fork"
    (`spec/depmag_spec.md:766`), and §4.2 says of the same case "This is a
    fork of external code living inside the analysis root" (`:757`); §2.3 calls
    the class "ownership not established" (`:351`), and §11 carries a row for
    a local replace to a vendored fork (`:3125`). An earlier draft of this
    bullet dismissed §4.3 as bearing nothing on the point; that check was run
    on lines inside §4.3.1 (`:844–874`), not on §4.3, which spans `:759–823`,
    and it was wrong. The shipped screen overclaims here, which is D19.

Measurements in E6–E10 and D18 were re-run at `a3ef2d5` with a binary built
from a `git archive` of it, and each held; where a claim names another commit,
it was measured there and is stated as history. The product code has not
moved under any of it. `git diff --name-status d6dd741..HEAD` lists, outside
`docs/` and `*_test.go`: one comment change in `internal/reach/who.go`, and
the seven files of the `mixedexternal` fixture under
`internal/collect/testdata/`, added at `acf85e8` and trimmed at `a3ef2d5`.
Nothing else in `internal/` or `cmd/` changed.

*E7. §6.4 — whose removal condition is mandatory (item 6; applied with E6, E8, E9 and E10)*

Current (lines 1566–1570):

````text
#### Removal condition is mandatory

Listing owners is not sufficient. The user is asking what must stop happening for the dependency to disappear. Every `who` result states that explicitly.

Precision: the roots themselves need not be removed. Their *paths* to the subject must be eliminated, which may happen through an upgrade or a refactor.
````

Proposed:

````text
#### Removal condition is mandatory

Listing owners is not sufficient. The user is asking what must stop happening for the dependency to disappear. Every `who` result for an external subject states that explicitly, including one that no `R_X` contains, whose condition is qualified (§4.8). `R_X` holds external packages only (§3.4), so an external subject is one an `R_X` can contain, whether or not any does, and its condition is stated over the roots whose `R_X` contains it. A first-party, `local` or standard-library subject is one no `R_X` can contain, so there are no such roots, and its answer states no condition (subject resolution, above).

Precision: the roots themselves need not be removed. Their *paths* to the subject must be eliminated, which may happen through an upgrade or a refactor.
````

The rule's subject is "the dependency", and the next paragraph makes the
condition the elimination of roots' paths to the subject. What keeps a
first-party, `local` or standard-library subject outside it is not the outcome
of looking for roots: no `R_X` contains an ownerless external subject either,
and that subject still gets a removal condition, qualified (§4.8). It is what
an `R_X` can contain. `R_X` is the external packages reached from
`X`'s entry edges (`spec/depmag_spec.md:564–565`), a restriction §3.4 states
and justifies (`:571–577`); `owners(p) = { X : p ∈ R_X }` is read off it
(`:1400`); `ownership_complete` quantifies over reachable external packages
(`:1402`); and `who` shows one path per owner (`:1935`). An ownerless external
subject is one an `R_X` could contain and none does. A first-party, `local` or
standard-library subject is one no `R_X` can contain, so there are no roots
over which to state a condition. That distinction is on what an `R_X` can
contain, not on the domain of `owners(p)`, and it holds whichever way 1207 is
read for a package outside every `R_X`: as undefined, or as defined and empty.
It was worded that way deliberately, and the question is O7
(`docs/decisions/PENDING-DECISIONS.md`). The draft at `65132ff` said
instead that "owner sets are defined over external packages only" and that
such a subject "lies outside the set owner sets are defined over". Both
phrases take the first reading, that `owners(p)` is undefined outside
external packages, and would have decided O7 by writing it into §6.4; that is
why they were replaced, and why neither should be restored. A first draft of
this paragraph went on "so it has no such path"; that does not follow, and is
cut. §3.4's walk expands packages outside `F0` whatever their class
(`:582–586`), and on `localdownstream/app`, `who
--package ./cmd/app corp.example/e` prints the shortest path `corp.example/x
-> example.com/ld/tools -> corp.example/e`, through the `local` module. E7
writes the bound into the rule, in terms of what an `R_X` can contain, as E4
does for the test-only statement through §10.1; placing it in the rule
keeps it beside E4's fix, which bounds a sentence for the same kind of reason.
E6 is amended in this batch (above); E7 does not depend on the amended
sentences.

*E8. §16 — principle 16 (applied with E6, E7, E9 and E10)*

Current (lines 2828–2829):

````text
16. `who` accepts module and package subjects, always states the removal
    condition, and qualifies it when an unowned path exists.
````

Proposed:

````text
16. `who` accepts module and package subjects. For an external subject it
    always states the removal condition, and qualifies it when an unowned path
    exists.
````

Only the removal-condition clause is bounded. *"Accepts module and package
subjects"* stays unbounded: bounding it would restore the refusal O4
reversed. Principle 16 is a §16 principle, and both earlier in-place
rewrites of one came through an Accepted ADR; see the governance note in O4.

*E9. §4.8 — `who` under incomplete attribution (applied with E6, E7, E8 and E10)*

Current (lines 1255–1256):

````text
When the subject has any reachable path that is not root-owned, `who` states
it, and its removal condition is explicitly qualified:
````

Proposed:

````text
When an external subject has any reachable path that is not root-owned, `who`
states it, and its removal condition is explicitly qualified:
````

Nothing around the sentence scopes it. The heading at line 1253, *"`who` under
incomplete attribution"*, names `who` and no class. The Rules at 1274 do not
either: 1274 never mentions `who`, and it defines the target-wide figure
(`ownership_complete` is false iff some reachable external package is
ownerless), while `who` judges completeness per subject (§8.2,
`spec/depmag_spec.md:2465`, "no unowned path reaches the subject"). The two
differ on a real graph, measured with a binary built from `a3ef2d5` on
`whoincomplete/app`: `surface ./...`
prints "Ownership attribution / complete", and `who ./... corp.example/y`
prints "INCOMPLETE — at least one path to this subject passes through an
unresolved" and "Eliminating the listed root paths is necessary but may not be
sufficient.", both exiting 0. The semantic and code reviewers lean to the
wider extent, reading the bound as applying to the whole subsection
(1253–1270) rather than to the sentence; the edit is identical either way,
since 1255–1256 is the subsection's only statement of whom it covers.

*E10. §11 — two fixture rows (applied with E6, E7, E8 and E9)*

Fixture semantics are part of the specification (§11,
`spec/depmag_spec.md:3086`), so a row that contradicts E6 puts the matrix and
§6.4 out of step.

Current (line 2328):

````text
| `who` subject with one root path and one local path | ownership completeness | removal condition reported as necessary-but-maybe-insufficient |
````

Proposed:

````text
| external `who` subject with one root path and one local path | ownership completeness | removal condition reported as necessary-but-maybe-insufficient |
````

Current (line 2365):

````text
| ambiguous module/package subject | subject resolution | explicit disambiguation demanded |
````

Proposed:

````text
| ambiguous module/package subject, at least one reading external | subject resolution | explicit disambiguation demanded |
````

Row 2328 is the §11 row for the text E9 bounds (§4.8, 1255–1256), so it is
kept and bounded to an external subject; left unbounded it would disagree with
E9. Row 2365 is bounded to "at least one reading external", not to an
external subject: `mixedclass`, whose package reading is first-party and
module reading external, is still reported as ambiguous and must stay in the
row.

Which tests hold row 2365, measured at `a3ef2d5` by mutating
`internal/reach/who.go`'s `resolveSubject` in scratch copies and running
`go test -count=1 ./...`. With two external readings resolving as the module
instead of being reported as ambiguous, seven test functions fail:
`TestWhoAmbiguousSubjectDemandsAKind` (`internal/collect/who_test.go:169`,
whose comment at 163–165 names the row), `TestWhoResolvesByMembershipNotByShape`
(`internal/reach/who_test.go:131`), `TestWhoAnswersThroughRun`
(`cmd/depmag/main_test.go:191`, its "ambiguous subject" case),
`TestSubcommandsRenderThroughRun` (`:447`), `TestImpactHintRunsAsPrinted`
(`:837`, its `edgeremoval` and `reentry` subtests),
`TestImpactRedirectsAReachableNonRoot` (`internal/report/commands_test.go:189`)
and `TestImpactNotARootSentenceIsAboutF0` (`:218`). The last four hold it
indirectly: `impact`'s redirect adds `--module` exactly when `who` reports the
bare name as ambiguous. With one external reading resolving as that reading
instead, three fail: `TestWhoReadingsOfDifferentClasses`
(`internal/collect/who_test.go:226`, `mixedclass`) and
`TestWhoMixedClassNamesThroughRun`'s subtests `mixedclass`
(`cmd/depmag/printed_test.go:347`) and `mixedexternal` (`:302`).

Until `acf85e8` no fixture had an external package reading beside a
non-external module reading, the case the new bound exists for, and the branch
that offers `--package` for it (`model.SubjectPackage, model.SubjectModule`,
`internal/report/who.go:187–188` at `65132ff`) ran 0 times
under `go test -coverpkg=./internal/report` at `65132ff`. `mixedexternal`
constructs it: package `corp.example/e/tools` is in the vendored external
module `corp.example/e`, and module `corp.example/e/tools` is a workspace
member with no root package, so `local`. The `mixedexternal` subtest runs
`who ./cmd/app corp.example/e/tools`, which exits 2 as ambiguous with one
command, for `--package`, and runs that command, which exits 0 with nothing
on stderr. At `a3ef2d5` the block `who.go:187.4,188.1` has count 1, and making
the branch offer `--module` fails that subtest and nothing else.

E6's rule 3 answers a name whose readings are all non-external. Measured with
a binary built from `a3ef2d5`: `who ./cmd/v corp.example/auth` on `versioned`,
`who ./cmd/app example.com/lb/tools` on `localboundary/app` and `who ./cmd/app
example.com/ml/tools` on `mixedlocal` exit 0 with no disambiguation demanded;
`who ./cmd/app example.com/app/lib` on `mixedclass` exits 2, "so the subject
is ambiguous, and only one reading is third-party code."

*Three further §11 rows, drafted with E10.* Not E-numbers: the specification
edits E6–E10 make are the drafts above, and these are the matrix rows that
change with them.

````text
| `local` `who` subject on a direct root's path | `R_X` membership | answered outside the third-party surface, exit 0; no owners, package count or removal condition |
| `who` name whose package and module readings are both non-external and differ in class | subject resolution | answered outside the third-party surface, exit 0, without demanding a kind; each reading named with its class |
| standard-library `who` subject, under `--tests=include` or `--tests=only` | subject class | answered outside the third-party surface, exit 0; named as belonging to no module |
````

Each row's fixture exists: `localdownstream` (`example.com/ld/tools`, which
`corp.example/x`'s path reaches), `mixedlocal` (`example.com/ml/tools`, a
first-party package reading and a `local` module reading) and `dupimport`
(`testing`). None is new. Three things the rows say deliberately:

- The first row says `local`, not "non-external". A standard-library package
  on a root's path satisfies the broader wording and misses the case: what
  makes this one sharp is a subject whose class leaves its ownership open
  while a root's walk runs through it. §11 already names that shape at
  `spec/depmag_spec.md:3099`, "local module downstream of a direct root", on
  the same fixture and for a different purpose and invariant. Rows sharing a
  fixture is ordinary: `spec/depmag_spec.md:3140` and `:3141` are both on
  `sharedmodule`, and their tests name those rows —
  `TestWhoPackageQueryIsExactPackageOwnership`
  (`internal/collect/who_test.go:124–130`) and
  `TestWhoAmbiguousSubjectDemandsAKind` (`:163–170`).
  `spec/depmag_spec.md:3139` is on
  `sharedmodule` too, but that mapping is inferred: its test,
  `TestWhoSharedOwnerFixture` (`internal/collect/who_test.go:96–97`), cites
  §11.4 rather than the row. `spec/depmag_spec.md:3138`, next to them, is on
  `partialmodule` (`internal/collect/who_test.go:152`).
- The third row names the flags, as §11's neighbouring rows do
  (`spec/depmag_spec.md:3115`, `:3116`), because the case is not buildable
  without them: measured at `e9d1906` in `dupimport`,
  `who ./cmd/app testing` exits 2 — the runtime load does not reach
  `testing` — while `who --tests=include ./cmd/app testing` and
  `who --tests=only ./cmd/app testing` exit 0. A row a reader cannot build
  from its own fixture column is not a row.
- The rows say "outside the third-party surface" rather than "not third-party
  code", for the reason E6's `local` bound gives above. For the
  standard-library row that licenses less than the screen delivers: §5.1
  (`spec/depmag_spec.md:1564`) does support the stronger claim there, and the
  screen makes it.
  The uniform phrase is kept so that one row does not appear to license, for
  `local`, what only the standard-library case earns; the screen's own
  wording is D19.

*Where the rows go.* The ADR lists the required fixtures **and** §11 receives
the rows; it is not a choice between them. The precedent is that pairing,
not a fixture-for-row mapping, and the counts differ. Counting top-level
bullets — `awk 'NR>=343 && NR<=369 && /^- /'
docs/decisions/ADR-0001-ownership-configuration-discovery.md | wc -l` — the
ADR lists 20 required fixtures, and §11 carries 14 rows for them at
`spec/depmag_spec.md:3149–3162`. The arithmetic that reconciles the two:

- two bullets have no row —
  `docs/decisions/ADR-0001-ownership-configuration-discovery.md:#` (`single
  module, no config`), a single module with no configuration, and `:#`
  (`config outside the analysis root → origin and digest recorded`), a
  configuration outside that root. `:#` (`--config outside the analysis
  root`) is a third, different bullet, and §11's
  `spec/depmag_spec.md:3162` is the verbatim row for that one, not for either of
  these;
- four bullets collapse into one row:
  `docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`
  (`discovered .depmag.json unreadable`) and the three bullets after it,
  the four discovered-`.depmag.json` error cases — unreadable, a
  directory, invalid JSON, a malformed pattern — with
  `:#` (`missing / unreadable / malformed JSON`), the `--config` error
  bullet, kept separate. §11 carries the four as `spec/depmag_spec.md:3158`
  together, and gives the `--config` bullet its own row,
  `spec/depmag_spec.md:3157`;
- two more collapse into one: `equal to the single discovered candidate`
  (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`) and
  `resolving to the discovered candidate` (`:#`), both about `--config`
  naming the discovered candidate, are §11's
  `spec/depmag_spec.md:3154`, whose outcome column merges them as "accepted;
  `sources` records both origins".

So 20 − 2 = 18 bullets with a row, less 3 for the first collapse and 1 for the
second: 14. Two earlier drafts of this paragraph gave other figures and a third
left the arithmetic open by one; this states the counting rule and closes it.
ADR-0003 is the same pairing and the closest analogue: it has a section
`## Specification impact` (`docs/decisions/ADR-0003-matched-packages.md:#`) and
its own `Required fixtures` (`:#`), and at acceptance `5b6d4b6` added 21 §11
rows, as that commit's own message says. ADR-0004 is not a counterexample; it
says of its own fixtures "Specified, not built"
(`docs/decisions/ADR-0004-frontier-stopping-traversal.md:#`) and gives the
reason. So if O4 is promoted, the ADR lists these three and §11 still receives
them; if it is applied directly, they land with E10. (An earlier draft said
ADR-0001 lists five fixtures with rows for four, and that ADR-0003 was proposed
with no specification change; both were wrong, and the pairing is better
supported without them.)

*Why these three rows.* Each row has its own reason, and they are not
instances of one test:

- **Row 1, a `local` subject on a direct root's path.** The thinnest guard in
  the batch, measured: one mutation of the shipped rule fails exactly one test
  function, and the cases beside it are unguarded — N1 below is one, and the
  screen shapes that pass are another. A row is what stops that from being
  one test's private business. §11 already carries a different question on the
  same fixture at `spec/depmag_spec.md:3099`, "local module downstream of a
  direct root", about attribution completeness rather than about what `who`
  answers for such a subject.
- **Row 2, a name whose two readings are both non-external and differ in
  class.** E10 narrows row 2365 to "at least one reading external" and puts
  nothing back. This row restores the coverage this batch removes.
- **Row 3, a standard-library subject.** §2.3 classes every *module*
  (`spec/depmag_spec.md:346`) and a standard-library package belongs to none,
  which E6's own text now says. It is the case the specification's
  classification machinery does not reach, and that is why E6's wording before
  this batch amended it — "names its class as §4.3 classified it" — was
  undefined for it (recorded in E6's amendment above,
  `docs/implementation/DEFECTS.md:#`, "was undefined for the standard").
- **Not on a root's path: listed, and deliberately not a row.** The matrix is
  silent about that case on purpose, on the measurements below; the listing
  under *Listed, not repaired* is where it lives.

*The test that informed the judgement, and its standing.* Earlier in this
batch a test was adopted and recorded as though it decided the question: a
case needs a row when everything that catches its wrong rule is about that
case. It is **advisory**. It informed the reasons above; it decides nothing,
it licenses no row, and it licenses deleting no row already in §11 — 2317's
"no external deps | baseline", 2318, 2319 and 2362–2364 are plain behaviour
rows and would not pass it. Three terms it used are kept, because the
measurements below are stated in them: *its wrong rule* means every plausible
wrong rule for the case, not one; *catches* means the run reports a failure
attributable to the case, whether through a test assertion, a product
invariant or an exit code; and *scoped* means a wrong rule stated as narrowly
as the case.

*What was measured.* "The rest of the suite" means the Go test suite at the
tip, `go test -count=1 ./...`. The measurements were taken at `1188f29`,
`b322cf4`, `83a29ab` and `e9d1906` as each was written; the test files
changed at `32ccf8e`, `b322cf4` and since, so each names the commit it was
taken at.

- *On a root's path (row 1).* The wrong rule is "an owner is any root whose
  walk reaches the subject". Scoped to the on-path case it fails exactly one
  test function, `TestWhoAnswersANonExternalSubjectARootPathReaches`, in two
  forms: the first returns the subject with those owners and is caught
  through `model.OwnershipResult.Assert` and the test's exit-0 expectation;
  the second writes them into `Attribution.Owners`, so the full ownership
  screen renders at exit 0, and is caught by that test's heading, shape and
  content assertions. Unscoped — every non-external subject given such
  owners — the first form fails 11 test functions across four packages. The
  one-function figure is the scoped one; stated unscoped it is false.
- *Two non-external readings differing in class (row 2).* Two wrong rules:
  applying §6.4 rule 3 literally, so the name is reported ambiguous, and
  resolving it as the module. Each fails exactly
  `TestWhoMixedClassNamesThroughRun` and `TestWhoReadingsOfDifferentClasses`,
  and inside them only the `mixedlocal` assertions.
- *Standard library (row 3).* Two wrong rules, each named by the layer it is
  applied at, measured at `83a29ab`:
  - *Refused at the reporter.* `internal/report`'s `Who` passes a
    `SubjectNotExternal` error on to `whoSubjectError` when the subject's
    class is empty, so a standard-library subject exits 2. Three test
    functions fail: `TestWhoAnswersANonExternalSubjectEndToEnd`,
    `TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions` and
    `TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions`.
  - *Refused at the resolver.* `reach.Who`'s class check returns
    `SubjectNotFound` for a subject with no module. Four fail: those three
    and `TestWhoReportsANonExternalSubject`, through
    `internal/reach/who_test.go:217` (`want not external`), which asserts the
    not-external reason
    for `fmt`. Applied here rather than at the reporter, the same wrong rule
    is caught once more; the layer has to be named for the figure to mean
    anything.
  - *Named by the class §4.3 gave it*, which is empty:
    `internal/report`'s `notExternalWhat` takes its general branch for a
    moduleless subject. Four fail: the reporter-refusal three plus
    `TestWhoAnswersANonExternalSubjectWithoutANumber`.

  Two reviewers measured what those catchers are, and their results are
  recorded side by side rather than reconciled, because the row's reason
  above does not depend on either:
  - The fixture reviewer measures row 3's catchers as failing only through
    assertions naming `testing` or `fmt` — the case's own subject.
  - The semantic reviewer measures that every catcher of row 3 is also a
    catcher of the off-path case, and that all of them are general
    non-external tests whose tables happen to carry a `testing` or `fmt`
    entry.

  The outcome is the same under both: row 3 is a row, on the reason given
  above, and the off-path case is listed. Nothing here needs the difference
  settled.
- *Not on a root's path.* Its wrong rule is to report such a subject
  ownerless, §4.8 read literally. Two forms, both measured at `e9d1906` with
  `go test -count=1 ./...`:
  - *Scoped and faithful.* In `reach.Who`, a non-external subject that no
    root's entry-edge walk reaches is not returned as a `SubjectError`; it
    falls through with an empty owner set and `Complete` false, so the
    ownerless screen renders. Nine test functions fail:
    `TestWhoAmbiguousNonExternalNameIsAnsweredDirectly`,
    `TestWhoAnswersANonExternalSubjectEndToEnd`,
    `TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions`,
    `TestWhoAnswersANonExternalSubjectWithoutANumber`,
    `TestWhoAnswersAnAmbiguousNonExternalNameDirectly`,
    `TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions`,
    `TestWhoReadingsOfDifferentClasses`, `TestWhoReportsANonExternalSubject`
    and `TestWhoReportsAReachableSubjectThatIsNotExternal`.
    `TestWhoAnswersANonExternalSubjectARootPathReaches` is not among them.
  - *Unscoped and crude.* The class check is removed outright, so every
    non-external subject falls through with `Complete` as computed and
    `OwnershipResult.Assert` trips. Eleven functions fail: the nine above plus
    `TestWhoAnswersANonExternalSubjectARootPathReaches` and
    `TestNoCitationInCLIOutput`. Function membership and subject membership
    both differ between the forms, not only the counts.
  - *The subjects.* Of the eleven names the scoped form's output carries, nine
    are what a failing assertion is about: `corp.example/auth`,
    `corp.example/x`, `example.com/app/lib`, `example.com/lb/app`,
    `example.com/lb/app/cmd/app`, `example.com/lb/tools`,
    `example.com/tm/app`, `fmt` and `testing`. The other two are incidental
    text in a failure message: `corp.example/auth/jwt` appears only inside a
    dumped `OwnershipResult`, and `example.com/vend` only inside a dumped
    configuration block. The unscoped form's set gains
    `example.com/er/cmd/app` and `example.com/ld/tools` and loses
    `corp.example/auth/jwt` and `example.com/vend`.

*The counterexample the first row rests on, and the test.* On
`localdownstream`, `corp.example/x` imports the `local` module
`example.com/ld/tools`, so a root's path passes through the subject and no
`R_X` can contain it. `TestWhoAnswersANonExternalSubjectARootPathReaches`
(`cmd/depmag/main_test.go:597–682`) reads that path off `who corp.example/e`
as a precondition, then checks each answer: that it says the subject is
reachable from the target, names the class as "classified `local`", names its
own kind and not the other's, and that it carries none of the shapes E6
forbids. Two assertions carry that. The screen's **unindented** block
headings must all come from the five a non-external answer prints, measured
on thirteen screens — every class, both kinds, under `--tests=only` and with
an applied configuration — so an unindented block E6 does not allow fails
whatever it is called. And the text must contain no owner listing, owner
name, zero in the owners' place or removal-condition sentence. The root may
be named: an explanatory path through it is not a listing.

The two files do not draw the same boundary, and the record should not imply
they do. `internal/report`'s `checkNotThirdParty` has the heading membership,
the digit check and a literal forbidden-substring list of eight (`sole owner`,
`internal/report/who_test.go:178–179`), among them "no direct-root owner", "sole
owner", "shared by", "INCOMPLETE" and "none", which does catch the shipped
screen's own "sole owner:" form. What it lacks is `cmd/depmag`'s pattern shapes:
an owner named in a sentence, "owned by", a spelled or numeric zero, and any
case-insensitivity. Measured at `1188f29` by running `./internal/report` alone
under each: "It has zero owners.", "(0 owners)" in the title and "This subject
is owned by corp.example/x." pass there while failing in `cmd/depmag`. The union
of the two suites is what covers the shapes below.

Measured by mutating the answer and running the test, at `b997118` with the
test changes `32ccf8e` then carried: an "Owners: none" block, "It has zero
owners.", "(0 owners)" in the title, a "Reachable packages / 0" block, a
removal-condition sentence, a root listed under a heading that avoids the
word owner ("Kept reachable by"), a count block spelled "Reachable packages /
none", "corp.example/x is its sole owner." and "Its sole owner is
corp.example/x." each fail it — nine shapes, each measured. Three forms
pass, and each is a stated limit rather than an oversight:

- "No direct root owns it, although corp.example/x keeps it reachable." is
  the explanatory path the boundary deliberately allows.
- "This subject has no owner." stays open for the reason O7 gives: an
  assertion that caught it would fire on the shipped screen's own sentence
  under either reading of §4.8, so closing it would mean rewording the screen
  or pinning a reading.
- An **indented** listing passes both files: measured at `1188f29`, a block
  printed as "  Kept reachable by" over "    corp.example/x" leaves the whole
  suite green, and so does prose that names the root and spells its count as
  a word. The boundary is unindented-block membership plus the text patterns,
  not indentation-blind.

The answer's affirmative marker is checked elsewhere, and this test does not
repeat it: measured the same way, turning "Yes," into "No," at
`internal/report/who.go:312` (`Yes, %s is reachable`) fails
`TestWhoAnswersANonExternalSubjectEndToEnd`,
`TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions`,
`TestWhoMixedClassNamesThroughRun` (its `mixedlocal` subtest) and, in
`internal/report`, `TestWhoAnswersANonExternalSubjectWithoutANumber` and
`TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions` — five test
functions, none of them this one.

*E6 through E10 are applied together.* Applying E6 without the other four puts
contradictions into the specification: §6.4 line 1568 would still say every
`who` result states a removal condition (E7), principle 16 would say `who`
always states it (E8), §4.8 would say the condition is qualified for any
subject with a path that is not root-owned (E9), and §11 would still demand
disambiguation for every ambiguous name (E10), while E6's answer for a
non-external subject reports no condition and resolves an all-non-external
name directly. Two of them escape a phrase search: principle 16's phrase is
split across 2828–2829, and 1568 says "states that" without the words
"removal condition". The other two do not: `grep -in 'removal condition'
spec/depmag_spec.md` finds 1256 (with 1566, 2328 and others), and `grep -in
ambigu` finds 2365. Measured with a binary built from `a3ef2d5`, each exiting
0: `who --tests=only --package ./... corp.example/tdep` on `testmodes` prints one
"Removal condition" block, and so does `who --package ./... corp.example/e`
on `onlyownerless/app`, an external subject with an empty owner set ("No
direct root's path reaches this subject, so eliminating root paths cannot
remove it."); `who --tests=only ./... example.com/tm/app` on `testmodes`
(first-party), `who --module ./cmd/app example.com/lb/tools` on
`localboundary/app` (`local`) and `who --tests=include ./cmd/app testing` on
`dupimport` (standard library) print none.

Cross-references: §6.1 needs no edit, since exit 0 is "analysis completed" and
rules 3 and 4 keep exit 2. §8.2 needs none for E6, and the reason is not that
E6 describes the machine-readable result: with its machine-readable sentence
deleted, E6 describes no machine-readable form at all. The no-number
guarantee still reaches one. E6's sentence *"It reports no owners, no package
count and no removal condition, and no zero or empty list in their place"* is
not specific to the screen, and §8.3 requires that "JSON exposes the same
semantic objects the text reporter consumes" (`spec/depmag_spec.md:2480`).
So a JSON form of the answer, whatever step 16 decides, carries no owner,
count or removal-condition field, zero or empty. The form is undecided (O4);
the constraint is not. §8.2 does carry one `SubjectPackagesReached` per owner,
and under E4 its reported value is projected under `--tests=only`; its
emission at step 16 has to carry that projected value. §5.1's "ownership
rankings" already exclude the standard library. Not drafted: §14.5's
per-target aggregate, which the owner has left undecided.

*Swept by reading.* The first sweep for text contradicting E6 read §6.1,
§8.2, §5.1 and §14.5, and missed principle 16, 1568, 1255 and both §11 rows.
Only principle 16 and 1568 escape a phrase search (above). 1255 and the §11
rows at 2328 and 2365 do not, so the §11 miss is not explained by what
searching can find: a search for "removal condition" or "ambigu" would have
found them. Principle 16 is the case that only reading finds. The final sweep
read, and found no contradiction beyond E7–E10, in:
§4.8 lines 1253–1256 (the heading and the sentence E9 bounds); §4.4 lines
772–774, whose heading, *"The `local` bucket is always visible"*, is a low
ambiguity against E6's answer, which omits the bucket, resolved by 774's
"rendered on the same screen as the counts it is excluded from", since the
answer has no counts; §4.6 lines 972–985 (the per-rule exclusion rows, which
the answer does not print); §8 lines 1881–1908 (*"Empty is stated, not
implied"*, which governs six classification lists and no `who` field); and
§6.3 line 1485, where the sweep found D18, a defect in `impact` and not a
contradiction with E6. §11's rows at 2331 and 2356 ("exclusion counted and
displayed", "exclusion count displayed") were read too: a low ambiguity
against E6's answer, which does not print the assertion figures, and no
contradiction, since both rows are about the surface the assertion changes,
not about `who`'s answer for a non-external subject.

*Governance.* Whether E8, a rewrite of a §16 principle, may be applied from a
pending decision and this draft, or needs O4 promoted to an ADR first, is a
decision the owner takes at application time. It is recorded in O4, which also
decides where any future §11 rows for this behaviour go.

**Listed, not repaired**, on the owner's final ruling for the batch. None of
these blocks D6's closure, O4's, or §13.1 steps 15–17.

- *README.* Two passages (`reachable, and what would`, `README.md:217–218` at `ec1654f`, and
  `says what would`, `README.md:304–305` at `ec1654f`) say unconditionally that `who` says what would
  have to stop for a subject to disappear. A third passage said
  `--tests=only` did not yet project, which was stale since step 14; the
  README corrected it on 2026-10-23, with the corpus continuation record. The
  README is not in conflict with the specification: it is documentation,
  outside the authority order (`GOVERNANCE.md:#`, "When sources disagree,
  use this order: 1. `spec/depmag_spec.md` for normative product behaviour;
  2. Accepted ADRs under `docs/decisions/`; 3. executable semantic fixtures
  and tests; 4. implementation code; 5. milestone and defect records; 6. agent
  output and conversational instructions."), and `README.md:#`
  (`is normative`) says the specification is normative, so it can be out of
  date without contradicting it. `README.md:226–227` at `ec1654f` (`checked by class first`)
  already documents the O4 behaviour the specification does not yet carry
  (`8d5506a`), and `README.md:230` at `ec1654f` (`names its class`) has the same standard-library
  problem E6 had. Its own entry, not this batch.
- *§4.8's domain of `owners(p)` (line 1207) and its definition of ownerless
  (line 1212).* Moved to O7 in `docs/decisions/PENDING-DECISIONS.md`, which
  records both readings, why E6 and E7 are worded to survive either, and the
  shipped screen's text. Not decided here.
- *The vendored workspace fixtures' `vendor/modules.txt`.* Measured at
  `6e4dcf1`: `GOFLAGS= GOPROXY=off go list -m all` fails with "can't compute
  'all' using the vendor directory" in `localboundary/app`,
  `localdownstream/app` and `mixedexternal/app` alike, since a `vendor/`
  selects vendor mode. Whether the checked-in files are what `go work vendor`
  writes is not measurable here: in a scratch copy `go work vendor` stops at
  "module lookup disabled by GOPROXY=off". A reviewer reports they are not,
  and that is recorded as unverified. The pattern predates this batch;
  `mixedexternal`'s file lists one external module and no workspace member,
  where `localboundary`'s also lists its workspace member. Its own item.
- *Row 2365 and the drafted `R_X`-membership row share an edge case.* A name
  with one external reading and a non-external reading that lies on a root's
  path could fall under both. E6's rule 3 settles it (ambiguity is reported)
  and no fixture has such a name. Row 2365 also does not say that only the
  external reading's form is offered.
- *A non-external `who` subject that no direct root's path reaches.* It is
  answered exactly as one a root's path does reach, and §11 carries no row
  for it. The matrix is silent about that case deliberately, on the
  measurements under *What was measured* above: the wrong rule for it is
  caught by assertions about nine other subjects across four packages, none
  of them dedicated to it. Recorded so the silence is not read later as an
  oversight; it is not a defect and nothing here asks for a row.
- *N1: the E6 shape assertions never reach the both-readings screen.*
  `internal/report/who.go:294–295` (`e.BothReadings`) renders the subject line
  for a name whose
  package and module readings are both non-external, and no test drives that
  screen through those assertions: `whoNonExternalHeadings` runs only on
  `localdownstream`'s two single-reading screens, `checkNotThirdParty` is
  never called with a both-readings subject, and
  `cmd/depmag/printed_test.go:376–400` (`mixedlocal`), which does render it,
  checks the
  class sentence, the `local` note, that no command is printed, and digits.
  Measured at `1188f29`: an unindented "Kept reachable by / corp.example/x"
  block guarded by `if e.BothReadings` leaves `go test -count=1 ./...` green.
  That is precisely the case row 2 is about. One call into
  `checkNotThirdParty` from a both-readings subject would close it; whether
  to is the owner's call, not this round's.
- *The removal-condition strings in `cmd/depmag/main_test.go` are copies.*
  `internal/report`'s `condQualified`, `condNoOwner`, `condShared` and
  `condSole` (`internal/report/who_test.go:30–33`) are constants in that
  package's test file, so `cmd/depmag`, which is `package main`, cannot import
  them; tying the two would mean moving the strings into product code. They
  are duplicated instead, and a reworded removal condition would silently stop
  being checked there. Listed, with the reason. The five-heading set added at
  `32ccf8e` is duplicated the same way — `Reachable, and not third-party code`
  (`cmd/depmag/main_test.go:751–752` at `d08e629` and
  `internal/report/who_test.go:198–199` at `d08e629`) — but fails loudly rather than
  silently: a renamed heading fails both copies at once, which is how D19's
  heading half was measured.
- *Untested nearby cases, for information:* a first-party package outside `F0`
  on a root's path (`reentry`'s `example.com/re/f`) as a `who` subject, a
  `local` package reading beside an external module reading, and a
  standard-library package on a direct root's path as a `who` subject.
- *D17's citations into `cmd/depmag/main_test.go`* — historical, and resolved:
  the claims below are left as written, each tagged with the commit it holds at,
  since they were measured at different tips and the item did not say so. The
  citations (lines 40, 229–237, 235 and 262–264) do not resolve to what D17
  describes, and none of that is this batch's doing. All four already failed to
  resolve at the branch base `be59f7d`: line 40 is "an unknown test policy
  fails" (holds at `6e4dcf1`, not at `be59f7d`) rather than the two-target row
  D17 means, the message it quotes, "takes exactly 2 argument", is at line 214
  (holds at `be59f7d`, not at `6e4dcf1`), line 235 is an unrelated
  `strings.Contains` line (holds at `be59f7d`, not at `6e4dcf1`), lines 262–264
  are a comment (holds at both), and the phrase D17 quotes as `who`'s grammar,
  "TARGET argument", does not occur in the file anywhere on this branch (holds
  at both). They resolved at `d0260d3`, an ancestor of `main`. Lines 1–300 of
  that file are byte-identical at `6e4dcf1` and at the tip this sentence was
  written at, `25454a3`, so this batch moved none of them. An earlier draft said
  line 40 broke before the batch and the rest with it; both halves of that split
  were wrong. Not this candidate's text, and not repaired here. D17's citations
  were re-pointed when the citation check was extended to code, and the check
  holds them now; the line numbers in this item are the ones D17 then carried.
- *D18*, filed separately: `impact` gives no `who` redirect for a reachable
  non-external module, against §6.3 lines 1485–1492.
- *Exit 2 for a name with exactly one external reading.* The behaviour is
  defined, in O4 (`class-before-ambiguity`,
  `docs/decisions/PENDING-DECISIONS.md:#`, the clause itself at 182–183),
  and is not restated here. What is open is narrower: whether exit 2 fits a
  well-formed question, since §6.1 defines 2 as "analysis or configuration
  error" (`spec/depmag_spec.md:1643`), the argument that reversed O4. It arrived
  in `795ec79` and `mixedclass` tests it, so it is a design question, not a
  missing test. It may deserve its own pending decision; none is opened here.
  The drafts do not leave it open at no cost: E6's rule-3 paragraph and E10's
  row 2365 both write today's behaviour, one external reading reported as
  ambiguous with exit 2, into the specification. The specification has to state
  a behaviour, and answering the question the other way later means changing
  both drafts.
- *Four test holes in the no-number guard*, from review of `f8efc56`, each
  confirmed by reading and by breaking it in a scratch copy of `a3ef2d5`,
  where the full `go test -count=1 ./...` stayed green under each of the four
  breaks below. Line numbers are at the tip. Every citation beneath was
  already stale at `1188f29`, and the shifts are spread over the batch rather
  than caused by one commit: the digit-check line moved in
  `internal/report/who_test.go` from 200 to 222 at `32ccf8e`, to 225 at
  `b322cf4` and to 226 since, and in `cmd/depmag/main_test.go` from 782 to
  786 at `32ccf8e`, to 787 until `8e90175` and to 789 since:
  1. stderr is asserted empty after a `who` answer in four places only:
     `cmd/depmag/main_test.go:207–209` (`errb.Len() != 0`, the external
     `corp.example/y` on `sharedmodule`, default context), `:561–563`
     (`errb.Len() != 0`, non-external subjects, in the default context and, for
     `testing` on `dupimport`, under `--tests=include`) and `:625–627`
     (`errb.Len() != 0`, `example.com/ld/tools`, default context), and in
     `cmd/depmag/printed_test.go:340–342` (`errb.Len() != 0`), after the command
     `mixedexternal`'s answer prints. Elsewhere `errb` is read only to print it
     on failure: `TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions`
     (`main_test.go:688–727`), under `--tests=only` and with a configuration,
     and `printed_test.go:376–400` (`mixedlocal`) and `:417–446` (`versioned`,
     `localboundary`), both in the default context. So stderr is unchecked for
     those names in the default context too, and for every subject under
     `--tests=only` or with a configuration. Broken by writing "depmag: 0
     owners" to stderr whenever `--tests=only` or a configuration is in effect,
     for every subject.
  2. the check looks for digits only (`strings.ContainsAny`, `main_test.go:824`
     and `internal/report/who_test.go:259`), so a number in words passes. Broken
     by appending "It has zero owners." to the answer. Since `6e4dcf1` the
     item-7 test catches that particular string, through the shapes E6 forbids;
     the digit check itself is unchanged.
  3. the check starts at `"\nSubject\n"` (`main_test.go:814` and
     `who_test.go:249`), so the title and the lines above it are unchecked.
     Broken by printing "(0 owners)" in the title, which the item-7 test now
     catches and the other answers' tests still do not.
  4. any line whose first field is `digest:` is skipped whole (`f[0] ==
     "digest:"`, `main_test.go:821` and `who_test.go:256`). Broken by appending
     "(0 owners)" to the digest line.
- *Stale comments.* `internal/report/who.go:22–23` ("the removal condition, on
  EVERY result"); `internal/report/who_test.go:26–28` ("on every `who` screen",
  exactly one removal condition) and `:359–362` (`whoSubjects`, as "every
  subject `who` can answer", external only); `internal/collect/who_test.go:221`
  ("Refused, naming both"), `:163–165` (`TestWhoAmbiguousSubjectDemandsAKind`,
  §11's row and §6.4 rule 3 quoted unbounded), `:344–346` (`§4.8`, its 1255–1256
  quoted unbounded) and `:358` (`localboundary`, §11's row 2328 named
  unbounded); `internal/report/who.go:283–284` ("names its class as §4.3
  classified it", with the standard-library problem E6 had).
  `docs/implementation/MILESTONE-0009.md:#` (`read by nothing`) says
  `--all-paths`, `--packages`, `--module` and `--package` are read by nothing;
  the last two now resolve the subject's kind, and the first two are refused by
  name.

**Status: closed.** Every finding this entry tracks is fixed with a test named
here, does not survive, or is listed above as not repaired and not blocking.
What kept it open was that R1 with ownership by path, the owner's choice to
project root survival, the projection of `who`'s counts, and the rulings on
the stdlib count, the local bucket and the exclusion figures decided behaviour
while sitting below the specification. D6 closed when the owner applied the
specification text E1–E5 above, at `e8659a0`. E6–E10 were drafted here and
closed O4 (`docs/decisions/PENDING-DECISIONS.md`), all five applied together
with the three §11 rows. Review of `1796274` found E4's test-only sentence unqualified
against E6, now bounded to external subjects, and three unguarded mutations
of the non-external `who` answer, each caught since `7470979` and re-run at
`a3ef2d5`: printing the assertion figures fails
`TestWhoNonExternalAnswerHasNoNumberUnderTestsOnlyOrAssertions`,
`TestWhoAnswersANonExternalSubjectUnderTestsOnlyAndAssertions` and
`TestWhoAnswersAnAmbiguousNonExternalNameDirectly`; a projected count block
fails the first two; a count on the both-readings subject line fails
`TestWhoMixedClassNamesThroughRun/mixedlocal`. Two residuals are recorded
rather than repaired: the third repair round's independent review is not
recorded here, and internal error branches remain untested.

### D7 — §3.4's "exactly once" lemma is false, and `R_X`'s behaviour on re-entry is undecided

Pre-existing in the specification since `7b40d43`. Not introduced by the `F0`
implementation, which merely built the first fixture whose graph exhibits it.
Raised as an AMBIGUITY by the semantic review of `candidate/f0-closure` and
filed here because it cannot be repaired from a candidate: the spec is
read-only, and both halves are the owner's.

§3.4 supports its disjointness proof with:

> Every path from the target to an external package crosses out of `F0`
> exactly once — at its *first* external edge. Later re-entries into
> first-party code do not produce further entry edges, because the re-entered
> packages are not in `F0`.

**Measured false** on `internal/collect/testdata/reentry` under `./cmd/direct`,
a legal graph the Go command accepts (a module-level cycle, no package cycle).
Toolchain-derived edges:

```text
direct -> {x, f}    x -> f    f -> y    y -> z
direct, f  example.com/re      first-party (target)
x, y, z    corp.example/{x,y,z}  external
F0 = {direct, f}        entry edges: direct->x, f->y
```

The path `direct -> x -> f -> y` leaves `F0` at `x`, **re-enters at `f`**, and
leaves again at `y` — two crossings. `f` is in `F0` not because of this path
but because the independent first-party edge `direct -> f` reaches it. So the
quoted sentence's premise, *the re-entered packages are not in `F0`*, does not
hold in general.

**The theorem survives; the proof does not.** `L_A ∩ L_B = ∅` still holds by a
**last-crossing** argument: for `p ∈ L_A` and any path π to `p`, take π's last
edge `(u→v)` with `u ∈ F0`; since `u ∈ F0` there is a first-party-only path
from a seed to `u`, so splicing gives a path to `p` whose only edge leaving
`F0` is `(u→v)`, forcing `v ∈ A` — and `v ∈ B` too if `p ∈ L_B`, which modules
partitioning packages forbids. The first-crossing argument the spec gives is
the step that fails.

**The second half is a live product decision.** §3.4 does not say what `R_X`'s
traversal does when it re-enters `F0`, and the two readings disagree.
Recomputed on the same graph:

| | plain reachability | stopping at `F0` |
|---|---|---|
| `R_x`, `R_y` | `{x,y,z}`, `{y,z}` | `{x}`, `{y,z}` |
| `L_x`, `L_y` | `{x}`, `{y,z}` | `{x}`, `{y,z}` |
| `owners(y)`, `owners(z)` | `{x,y}` both | `{y}` both |
| identity `3 − (1+2) = 0` vs cardinality ≥ 2 | **0 vs 2 — fails** | 0 vs 0 — holds |

The literal reading fails the §3.4 identity with `ownership_complete == true`,
which is exactly the state §4.8 says the identity is checked in, and `who y`
would contradict `impact y` on the same graph. Stopping on re-entry makes it
consistent but changes what `REACH` means. `REACH = LOST + SHARED` balances
under both.

An abstract graph in the step-5 working notes shows the same failure with
different figures — `app -> lib -> y`, `app -> x -> lib`, giving `2 − 2 = 0`
against **one** package of cardinality ≥ 2. Both are correct for their own
graph; the numbers above belong to `reentry` and should not be quoted for any
other.

**Does not block `F0`.** Measured and independently confirmed at review: `F0`
is identical under both readings, because §2.4 defines it by first-party
reachability alone and references neither `R_X` nor entry edges. Step 5 was
unblocked for that reason and is implemented; step 7 (entry-edge derivation) is
likewise unaffected. **Steps 6 and 8 were blocked at the time this was
filed**, since owner sets and edge-removal impact are both defined on `R_X`
and `R_X`'s behaviour was undecided — see *Fixed at `cd7bf00`* below for the
decision that unblocked them. Step 6 has since been built over that decision
(MILESTONE-0006); step 8 has not.

**A confirmed consequence, and the right way to file it.** On the same graph,
`f ∈ F0` — pinned by `TestFirstPartyClosureStopsAtExternalEvenWhenItReenters`
in `internal/collect/firstparty_test.go`. So by §2.6's formula
`E_X = { (f → p) : f ∈ F0, p external, module(p) = X }`, the edge
`f → corp.example/y` **is** an entry edge and `corp.example/y` **is** a direct
root for `./cmd/direct`. The quoted sentence says a re-entry produces no
further entry edges; here one does.

This is **false supporting prose inside a proof, not a rule contradicting
§2.6.** §2.6's definition is closed — a formula over `F0` and `module(p)`,
naming no notion of crossing — nothing downstream consumes the sentence, and
an implementer following `GOVERNANCE.md`'s authority order reaches the right
answer from §2.4 and §2.6 alone. An earlier draft of this analysis called the
sentence an operative rule in conflict with §2.6; review refuted that framing
and it must not be reintroduced. Overstating it as a rule invites a repair
that changes §2.6, which is not what is wrong: the definition is right and
the proof around it is wrong.

**A third reading of `R_X`, which the table above does not name.** Between
plain reachability and stopping at `F0` sits *stop at any first-party
package*. The two are indistinguishable under `./cmd/direct`, because there
every first-party package in the chain is in `F0`. They separate under
`./cmd/reentry` on the same fixture, where `F0 = {cmd/reentry}` and `f` is
first-party but outside `F0`:

| | stopping at `F0` | stopping at any first-party package |
|---|---|---|
| `R_x` | `{x, y, z}` — walks `x → f → y → z` | `{x}` — halts at `f` |
| `owners(y)`, `owners(z)` | `{x}` both | ∅ both |

The third reading makes `corp.example/y` and `corp.example/z` ownerless and
`ownership_complete` false, on a fixture that contains no `local` module at
all. That contradicts §4.8's own gloss on the word — *"every path to it
leaves `F0` through an unresolved `local` module"* — since every path to `y`
here leaves `F0` through the external root `corp.example/x`. Recorded so the
decision is taken against three readings rather than two.

**Fixed at `cd7bf00`.** ADR-0004 was accepted and its six specification edits
applied in that commit, closing both halves of this entry's title. §3.4's
first-crossing blockquote — quoted above — is deleted and replaced by the
last-crossing argument (ADR-0004 rule 5, appendix A3), so the false lemma is
no longer in the text. `R_X`'s traversal on re-entry is decided: the walk
stops on reaching a package already in `F0` rather than expanding it (rule 1,
appendix A2), which also restricts `L_X` to external packages as a
consequence. That is the "stopping at `F0`" column of the table above, not
plain reachability and not the third reading this entry also records.

**What pins it.** Step 6 is now built (MILESTONE-0006), so rule 1's traversal
decision is exercised directly, on the fixture this entry argues from and on
both of its targets: `TestOwnerSetsWalkStopsAtAReEnteredF0Member` asserts
`R_x = {corp.example/x}` under `./cmd/direct` — the "stopping at `F0`"
column, against plain reachability's `{x, y, z}` — and
`TestOwnerSetsWalkContinuesThroughFirstPartyOutsideF0` asserts
`R_x = {x, y, z}` under `./cmd/reentry` and that nothing is ownerless there,
which is the row that rejects the third reading. Both are in
`internal/collect/ownersets_test.go`; `internal/reach/owners_test.go` pins
the same two decisions on constructed graphs.

The graph fact this entry's disproof rests on — `f ∈ F0` on `reentry` under
`./cmd/direct`, despite the re-entry — was already pinned before the fix, and
stays pinned, by `TestFirstPartyClosureStopsAtExternalEvenWhenItReenters` in
`internal/collect/firstparty_test.go`; that test asserts `F0` membership, not
`R_X`, so it pins the premise this entry reasons from rather than rule 1
itself. Step 7 (entry-edge derivation) was never blocked by any of this —
§2.6's formula is closed over `F0` alone — and was unaffected by the fix.


### D8 — The §3.4 identity fails through an unresolved `local` module while `ownership_complete` is true

Distinct from D7, and **not fixed by resolving it**: the graph below contains
no re-entry into `F0` anywhere, so it fails identically under both readings of
`R_X` that D7 leaves open, and under the third reading D7 now also records.

Reproduced by hand from §2.4, §2.6, §3.2, §3.4 and §4.8. Abstract graph, not a
fixture — see *Fixture* below for what a fixture could and could not add.

```text
app -> x      app first-party and a matched package; x external, module X
app -> l      l local, ownership not established
x   -> e      e external
l   -> e
```

- `F0 = {app}`. §2.4 stops at `x` (external) and at `l` (unresolved `local`).
- Entry edges: `app -> x` only. `app -> l` is not one, because `l` is not
  external (§2.6). Direct roots: `{X}`.
- `before = {app, x, l, e}`; distinct external packages = `{x, e}` = **2**.
- Cutting `E_X = {app -> x}` (§3.2): `after = {app, l, e}` — `e` survives
  through `app -> l -> e`. So `L_X = {x}` and `Σ|L_X| = 1`.
- `R_X = {x, e}`, so `owners(x) = owners(e) = {X}`. No reachable external
  package is ownerless, so by §4.8's definition `ownership_complete == true`,
  and by §4.8's Rules the §3.4 identity **is** checked in this state.
- Identity: `2 − 1 = 1` against **0** packages of ownership cardinality ≥ 2.
  **Fails.**

§4.8 already describes the phenomenon, in *The condition is computed from
owner sets* — the first of the four subsections under §4.8, three before the
Rules list that misses it: *"a package
may be reachable both through a root and through `F0 -> L -> E`. It has an
owner, yet a path exists that no root controls."* That subsection rejects a
different informal condition — *"some reachable `local` module imports an
external package"* — and replaces it with the owner-set definition, which is
correct for what §4.8 uses it for (which packages are ownerless) and
insufficient for what §3.4's Rules bullet uses it for (whether the identity
holds). §3.4's own escape clause, *"an unresolved `local` module sits on the
frontier"*, is literally true of this graph and would have excluded it; §4.8's
narrower operative condition does not. The graph sits in the gap between the
two.

**The obvious guard is not sufficient on its own.** Adding *"and every
`S_X^local` is empty"* does catch this graph: `S_X = R_X ∩ after = {e}`, no
other root exists so `S_X^root = ∅`, and `S_X^local = {e}`. But it catches it
only if §4.8's `Reachable( ⋃_{Y ≠ X} E_Y )` uses the same frontier-stopping
traversal as `R_X`. §4.8 does not say which it means, and §3.2 uses
"Reachable" for plain graph reachability — so the mixed reading is the natural
one, and it fails:

```text
app -> f, app -> a, app -> b, a -> p, b -> f, f -> l, l -> p
app, f first-party (app matched)  =>  F0 = {app, f}
l local;  a, b, p external in modules A, B, P
```

Entry edges `app -> a`, `app -> b`; `f -> l` is local and is not one. Roots
`{A, B}`. Under frontier-stopping `R_X`: `R_A = {a, p}`, `R_B = {b}` (the walk
from `b` halts at `f ∈ F0`), so `owners(p) = {A}` and nothing has cardinality
≥ 2. `L_A = {a}`, `L_B = {b}`. Identity: `3 − 2 = 1` against **0** — fails.
And the guard does not fire: `S_A = {p}`, while *plain* `Reachable(E_B)` is
`{b, f, l, p}`, which contains `p`, so `S_A^root = {p}` and `S_A^local = ∅`.
Under a frontier-stopping `Reachable` the same figures give `S_A^root = ∅` and
`S_A^local = {p}`, and the guard does fire. The two readings of one word decide
whether the guard works.

**Severity.** An implementation of §13.1 step 8 that asserts the identity under
§4.8's stated guard would abort on a legal graph. That was a defect in the
specification, fixed below. This entry once said here that step 8 was not
built and that no code had evaluated the identity under either guard. That
was true when written, at `0aef2f0` (step 6), and stopped being true at
`c44df8d` (step 8, MILESTONE-0007), which evaluates it under the two-clause
guard; see *What pins it*.

**Fixture.** ADR-0004's *Required fixtures* F1 geometry is now built, as
`internal/collect/testdata/localboundary` — added for §13.1 step 7
(MILESTONE-0005), not for this record. That step-7 work built exactly F1's
graph (`localthrough`'s workspace structure — a local member alongside the
target — plus one vendored external module reachable from both the target
and the local member) because it happened to be the geometry step 7 needed
too, not because steps 6/8 landed. What F1 was specified to pin — that the
§3.4 identity is *not* asserted on this graph, and that `S_E^local = {e}` is
reported — was unaffected by that: at the time, steps 6 and 8 were both
unbuilt, so nothing in this repository computed either fact. Building the
graph and pinning D8's assertions on it are two different things, and only
the first was done then. Step 6 has since pinned the `S_E^local` half; see
*What pins it* below for what is and is not asserted now.
ADR-0004's own *Required fixtures* F1 directs that, built before step 6,
this geometry pins "nothing... a legal-graph check only... its comment must
say exactly that rather than describing it as a test of D8" — a directive
this branch knowingly departs from, because step 7 now exists and the
directive's premise (nothing beyond a legal-graph check is available yet)
no longer holds: `TestDirectRootsExcludesEdgesFromOutsideF0` correctly does
not call itself a legal-graph check, since it pins a real step-7 fact on
this graph.

**Fixed at `cd7bf00`.** ADR-0004 was accepted and its six specification edits
applied in that commit. The identity's guard now carries both conditions this
entry showed §4.8 needed: `ownership_complete` true **and** `S_X^local` empty
for every direct root (rule 3, appendix A4 and A6) — the second condition is
new text, not a restatement of the first. That guard is sufficient only
because `S_X^root` is written on the owner sets `R_Y` rather than on plain
graph reachability (rule 2, appendix A5); the *"mixed reading"* graph in this
entry's second half is exactly the case Alternative B in ADR-0004 shows that
plain-reachability version of the guard failing on, and rule 2 is what stops
it failing.

**What pins it.** Step 6 is now built (MILESTONE-0006), and pins this
entry's condition itself on the fixture geometry described above:
`TestOwnerSetsLocalBoundaryRetainsWhileAttributionIsComplete`
(`internal/collect/ownersets_test.go`) asserts, on `localboundary` under
`./cmd/app`, that `owners(corp.example/e) = {corp.example/e}` and
`ownership_complete` is **true** while `S_e^root = ∅` and
`S_e^local = {corp.example/e}`. That is D8: the state in which the pre-ADR
one-clause guard says to check an identity that fails. It is exactly what
ADR-0004's *Required fixtures* F1 says this geometry pins "after step 6 but
before step 8".

The consequence is pinned too, since step 8. This paragraph said until
2026-10-01 that no code evaluated the §3.4 identity or its guard; measured
that day, by `git log -S` on this file and on `internal/reach/impact.go`,
that sentence was written at `0aef2f0` and step 8 landed after it at
`c44df8d`, an ancestor of `e69cc09`, which corrected it (`git merge-base
--is-ancestor`). Step 8 sets the guard from both clauses
(`internal/reach/impact.go:270`, "identity.Checked = in.Attribution.Complete
&& len(identity.RootsRetainingViaLocal) == 0")
and returns an error when the identity fails where the guard admits it.
Run that day with `go test -run`, both passing:
`TestIdentityGuardRefusesOnLocalBoundaryAndMixedReading`
(`internal/collect/impact_test.go`) collects `localboundary`, D8's own
geometry, and asserts the identity not checked, attribution not reported
incomplete, and the refusing root named;
`TestSharedOwnerIdentityIsCheckedAndHolds` asserts it checked and holding on
`sharedowner`. Rule 2 — without
which the guard does not fire on the "mixed reading" graph in this entry's
second half — is pinned separately, on `internal/collect/testdata/mixedreading`
(ADR-0004's F2, built for step 6) by
`TestOwnerSetsRetainedViaLocalIsNotRetainedByAnotherRoot`, which asserts
`S_A^root = ∅` and `S_A^local = {corp.example/p}` where plain
`Reachable(E_B)` would put `p` in the first set. `localboundary` cannot pin
that distinction — it has one direct root, so `⋃_{Y≠X} E_Y` is empty there
and both readings agree.

### D9 — §3.2's "target roots" is used and never defined

§3.2 computes:

```text
before = Reachable(target roots, G)
after  = Reachable(target roots, G')
```

Measured at the time this was filed — `grep -n "target roots" spec/depmag_spec.md`
returned two lines, both inside the one block quoted above, and the term was
defined in no section. (The same command today returns lines 368 and 502:
§3.2's own definition, added by the fix below, plus one later reference to
it — a different result than at filing, because the spec text changed, not
because this record is wrong about what it measured then.) Every `LOST`
figure is computed against it, and so is every `L_X`, `S_X`, and the §3.4
identity.

Two things depend on it:

- what `before` and `after` denote at all, hence every impact number;
- §3.4's disjointness under the last-crossing argument (D7): the splice
  replaces a path's prefix with a first-party-only path from an `F0` seed, and
  that spliced walk is a path in `Reachable(target roots, ·)` only if `F0`'s
  seeds are a subset of the target roots. The theorem needs that subset
  relation stated.

It is almost certainly the matched packages (§8, ADR-0003) — the same set §2.4
seeds `F0` from, which would make the subset relation an identity — but the
spec does not say so, and the word "roots" is used elsewhere in the same
chapter for **direct roots** (§2.5), which these are not.

**Severity.** Latent when filed: no code computed `before` or `after` then.
It became load-bearing one step earlier than this entry expected — at step 6,
not step 8 — because `S_X = R_X ∩ after` (§3.4) and §4.8's completeness
condition is quantified over the external packages of `before`.

**Fixed at `cd7bf00`.** ADR-0004 was accepted and its six specification edits
applied in that commit. §3.2 now defines `T = target roots = the target's
matched packages` (rule 4, appendix A1) and states the relation the
disjointness argument needs: `F0`'s seeds are `F0 ∩ T`, a **subset** of `T`
rather than an identity with it, because a matched package that owns no
module (§8, ADR-0003 rule 8) is a target root and is never in `F0`. That is
the subset relation this entry's second bullet said the theorem needed and no
section stated.

**What pins it.** Step 6 (MILESTONE-0006) computes both quantities and seeds
both from the target's matched packages, so the definition is now load-bearing
for every owner-set figure. `TestOwnerSetsSeedsAreTargetRootsNotF0Members`
(`internal/reach/owners_test.go`) pins the subset relation this entry said the
theorem needed, in the one shape that distinguishes `T` from `F0 ∩ T`: a
moduleless matched package, which is a target root and is never in `F0`
(ADR-0003 rule 8). The test asserts that the external package beyond such a
seed is reported ownerless rather than disappearing from the analysis.

What it pins is the CONTRACT, not a reachable defect, and semantic review was
right to say so: on any legal target the moduleless members of `T` are stdlib
(ADR-0003 rule 8; `command-line-arguments` cannot arrive beside a valid
pattern, §4.3.1), stdlib imports only stdlib, so `T \ F0` reaches no external
package and the external part of `before` is the same seeded either way.
Seeding from `F0` would therefore not be observably wrong today. It would
still be the wrong definition — §3.2 says `T` — and this is where that is
written down.

Step 8's own use of the term — `L_X` and the identity — remains unbuilt and
unpinned.

### D13 — §3.5's one-line definition is stale against A2, and ADR-0004's own note says the question is undecided

**Fixed.** Both halves: §3.5 now defines the two quantities on `L_X`, and
ADR-0004's *Implementation notes* bullet now records that A2 decided the
question rather than leaving it open.

A specification defect found after a resolution was written, so it is filed
here rather than reopened on the pending list - `PENDING-DECISIONS.md`'s
*Not tracked here* rule, and the same routing D7, D8 and D9 took. O3 records
the decision; this records the text that has not caught up. Neither can be
repaired from a candidate: `spec/` is refused to the implementer role, and
`ai-governance/scripts/accept.sh` refuses a tip that alters an ADR already
Accepted on `main`.

**The defect.** §3.5 defines the two module quantities as:

```text
affected module        at least one of its packages became unreachable
fully removed module   every one of its reachable packages became unreachable
```

Neither line names the quantity it ranges over. Read alone, "became
unreachable" admits a first-party package, so a first-party module would be
*affected* whenever cutting a root's entry edges disconnects one of its
packages. That is not what the specification means anywhere else: §3.5's own
worked example two lines below computes `packages lost from M: 1` and reads
`M affected: yes` off it, §3.4 defines `packages lost` as `L_X` and restricts
it to external packages, §5.1 lists `packages lost` among the third-party
metrics, §2.3 states "Only `external` contributes to third-party surface",
and §8.1 derives `AffectedModules()` from `PackagesLost > 0`.

**Why the text is stale rather than wrong-headed.** Before ADR-0004's A2,
`L_X` was `before - after` unrestricted, and the two readings agreed: every
disconnected package was in `L_X` whatever its class. A2 restricted `L_X` to
external packages and did not revisit §3.5, which had no reason to name the
quantity while the two coincided. The line is a survivor of that state.

**Second half: ADR-0004's own note.** The ADR's *Implementation notes* close
with a bullet recording this as "deliberately not decided here", on the
premise that §3.5's figures are aggregations "rather than definitions on
`L_X`". The premise is false as a dichotomy - §3.5's figures are an
aggregation *of* `L_X`, by module - and the note therefore says the ADR left
open something A2, four appendices earlier in the same document, had closed.

**Severity.** No wrong shipped answer: §13.1 step 9 implements the correct
reading and pins it with
`TestReentryModuleAccountingExcludesFirstPartyModules`. What the defect costs
is a reader of §3.5 alone, or of the ADR's note alone, reaching the opposite
conclusion - which is measured, not hypothetical: it is what this candidate
reported through four review rounds before the owner corrected it.

**Both repairs are applied**, by the owner and directly on `main`: `spec/` is
refused to a candidate and the acceptance gate refuses a tip that alters an
Accepted ADR, so neither could enter through the normal path. They were drafted
in `PENDING-DECISIONS.md`'s O3 entry in ADR-0004's appendix style; that entry no
longer carries them, since applying them is what closed it.

### D20 — Three defects in and beside the `MatchedPackages` definition

**Fixed.** The owner applied the three specification edits this entry drafted
at `e348028`. The fourth — §4.6 reading `DepOnly` as the marker of the
not-matched kind, which `app/b [a.test]` under `./...` falsifies — was applied
with ADR-0001's A1–A4 in the commit that closed this entry. §4.6 now defers to
§8's `MatchedPackages` (`spec/depmag_spec.md:1160`).

**1. The seed row did not name its target, and the case it had to be read
against had no row.**

Raised as clause 1 missing `∧ ¬DepOnly`: §9 records `example.com/app/b
[a.test]` carrying `Match` with `DepOnly=true`
(`spec/depmag_spec.md:2723–2727`), while §11's seed row required that node not
to seed.

Both were true, because they are measured under different targets.
**Measured** at `2f55162` on go1.27.1 darwin/arm64, in
`internal/collect/testdata/testseeds/app`:

```text
$ go list -deps -test -json ./a
example.com/app/b [example.com/app/a.test]   Match=null       DepOnly=true

$ go list -deps -test -json ./...
example.com/app/b [example.com/app/a.test]   Match=["./..."]  DepOnly=true
```

Under `./a` the variant carries no `Match`: clause 1 does not reach it and
clause 2 is blocked by `DepOnly`. Under `./...` its base package is itself
matched, `Match` is inherited by the variant, and clause 1 seeds it correctly —
which `TestClauseOneIgnoresDepOnly` (`internal/collect/testseeds_test.go:220`)
pins. Adding `∧ ¬DepOnly` to clause 1 fails that test: it drops `app/b
[a.test]` from `matched_packages`, 5 seeds to 4. The record `app/a [a.test]`,
which §9 does not name, is pinned under both targets by `Match` value by
`TestSeedSignalsAsGoListReportsThem` (`internal/collect/testseeds_test.go:264`).
§11 now carries one row per target (`spec/depmag_spec.md:3184–3185`).

**2. "Clauses 2 and 4 stand or fall together" named a clause the definition
does not have.** §8's definition has two clauses; ADR-0003 numbers the binary
exclusion rule 4 (`docs/decisions/ADR-0003-matched-packages.md:#`,
"The two rules stand or fall together"). §8 now
names the exclusion directly (`spec/depmag_spec.md:2226–2229`).

**3. The zero-match configuration row said *rejected*,** against §4.6, which
lists "a pattern matching no module in this target's graph"
(`spec/depmag_spec.md:1039`) as recorded and not fatal, and against the
implementation, which files an unmatched rule (`Findings.UnmatchedRules`,
`internal/ownership/classify.go:274`), pinned at
`internal/collect/classify_test.go:122` (`unmatched_rules`). §11's row now says
so (`spec/depmag_spec.md:3132`).

**Not carried, and not this candidate's output.** §8's "excluding the binary
removes nothing from `F0`" (`spec/depmag_spec.md:2228`) is inherited from
ADR-0003: if the binary were seeded it would itself be in `F0`, and nothing
observable follows on this fixture.
### D22 — `go list` per-package errors are outside the specification, and nothing states what guards against them

No `Error`, `DepsErrors` or `Incomplete` appears in `spec/depmag_spec.md`, and
`-e` is not among the arguments `listDeps` builds
(`"list", "-pgo=off", "-deps"`, `internal/gotool/gotool.go:426–431`; the reason is
stated at `:404–406`, "-e is deliberately not used"). A dependency that fails
to load yields a record with truncated `Imports`, and a graph built from such
records reports a smaller third-party surface than the program has — the
under-reporting §4.1 exists to prevent: "Over-reporting third-party surface is
a nuisance. Under-reporting it is a defect" (`spec/depmag_spec.md:744`).

**Measured** at `2f55162` on go1.27.1 darwin/arm64, in the existing fixture
`internal/collect/testdata/missingdep`, whose `go.mod` requires a module that
does not exist:

```text
$ GOFLAGS=-mod=mod GOPROXY=off go list -deps -json ./...
exit 1
stderr: main.go:3:8: module lookup disabled by GOPROXY=off
stdout: 30 records, among them
  example.com/absent/pkg   no Imports, Error set, Incomplete true
  example.com/missingdep   Imports ["example.com/absent/pkg"], DepsErrors 1, Incomplete true
```

The truncation is real: `example.com/absent/pkg` is a node with no imports and
its subtree is not in the output. `Incomplete` is emitted without `-e`. What
keeps that graph out of an analysis is the exit code: `Runner.run` returns
stdout *together with* the error
(`return stdout.Bytes(), e`, `internal/gotool/gotool.go:277–282`), and
`listDeps` is what discards it
(`return nil, err`, `internal/gotool/gotool.go:432–435`), so
DepMag fails rather than under-reports. The discard is one level above the
truncation, which is part of the point: a future caller of `run` that read
stdout on error would get the truncated graph.
`TestOfflineContractPreventsRequests` (`internal/collect/offline_test.go:45`)
runs this fixture for another reason and depends on the same failure.

**Not reproduced, and why the negative is more than a failed search.** No
case was found, within the bound of patterns the existing fixtures already
use, in which `go list` exits 0 while a record it emitted carries `Error` or
`DepsErrors`. Three shapes were tried at `2f55162`: `missingdep` itself; a
package importing an absent package of its own module; and, under
`-deps -test`, a dependency whose `_test.go` imports an absent package. The
first two exit 1. The third exits 0 and loads nothing broken, because
`-deps -test` loads the test files of the listed packages only.

The ground for the negative is the Go command's own source, read at go1.27.1
under `$(go env GOROOT)`. Without `-e`, a root package carrying `Error` is
dropped from the list and `base.ExitIfErrors()` runs
(`src/cmd/go/internal/list/list.go`, lines 624–635); the `-deps` expansion
routes through `loadPackageList`, which records an error for every package
in it without exiting (lines 907–919) — which is exactly the
30-records-and-exit-1 shape measured above; and `collectDepsErrors`
(line 942) derives `DepsErrors`
from the `Error` of an import, so a record carrying `DepsErrors` implies one
carrying `Error`.
On that toolchain, therefore, no `Error`- or `DepsErrors`-bearing record
reaches a caller with exit 0. That is a source reading of one toolchain
version, not a property the specification states or a test asserts, and it is
the whole of the evidence for the universal below.

**What is defective is that nothing states this.** The specification names
neither the fields nor the exit code as the guard, so the protection is a
property of one invocation rather than a rule. `collectErrors`
(`internal/collect/collect.go:974`) already files `Error` and `DepsErrors`
into `Package.Errors` and `Result.Diagnostics`, and on the reading above no
record carrying either reaches it today — so the one code path that would
report such an error is the one path nothing can exercise.

**What `-e` does.** `missingdep` fails by a missing module, so its broken
record has no module and no `Imports`, and nothing in it is cut short. The
fixture `internal/collect/testdata/partialdep` shows the truncation itself: a
vendored external package `example.com/ext/q` with one malformed file prints
with its module, `Imports` of `[example.com/ext2/r]`, and `example.com/ext2/s`
absent; its repaired mirror `partialdepfixed` loads both. **Measured** on
go1.27.1 darwin/arm64 with `-e` added to `listDeps`'s arguments and reverted,
at `bbab1de`: `depmag surface .` exits 0, printing
`external packages: 3` in `partialdep` against 4 in `partialdepfixed`, and
`external packages: 0` with attribution `complete` in `missingdep`.
`go test -run TestABrokenDependencyFailsTheRunAndPrintsNoAnalysis
./cmd/depmag/`
(`TestABrokenDependencyFailsTheRunAndPrintsNoAnalysis`,
`cmd/depmag/failedload_test.go:47`) fails under that change
on both fixtures, and, on `partialdep` alone, under `-e` combined with
rejecting every non-standard record that has no module. `-e` on `listDeps`'s
arguments reaches both loads; the test runs each fixture under the runtime
load and under `--tests=include`, so `-e` on the test-aware load alone fails
it too — **measured** at `ec3b421`, on both fixtures'
`tests-include` cases, where it previously failed nothing. Each case asserts
the command string of its own load, which is the only one of the four
assertions that catches `include` running the runtime load. It asserts its
precondition by membership — non-zero exit, the broken record, its `Imports`,
the absent package present in the mirror — so it cannot pass on a fixture that
gives the guard nothing to discard. Neither fixture has a `_test.go`, so the
test-aware case covers the load path, the flag plumbing and the diagnostic,
not a graph that differs under `-test`; no fixture fails only under the
test-aware load. `TestMissingDependencyFailsOfflineWithoutDownloading`
(`internal/collect/collect_test.go:131`) also fails on `missingdep` under
`-e`; its subject is the offline contract.

**Fixed.** The owner ruled to state the exit code as the guard and not to pass
`-e`: it is the §4.1-safe direction, it states what is already true rather than
changing behaviour, and it is reversible with evidence if the §14 corpus shows
a meaningful fraction of repositories cannot be analysed at all. §9 now carries
that rule (`spec/depmag_spec.md:2712`).

**Not repaired in this round, from the reviews of `700c034`.** A reviewer ran
seven further shapes built from patterns the existing fixtures use — a
build-constraint-excluded directory, two package clauses in one directory, a
broken `_test.go` on the matched package, an illegal `internal` import, an
unvendored import under `-mod=vendor`, a workspace sibling with a broken
package, a broken `go:embed`, an import cycle — and in every one an error
record implied exit 1 and exit 0 implied no error record. That is consistent
with the source reading and is not re-measured here.

**The shape that looks like a counterexample and is not.** On review of the
applied text a reviewer measured five shapes on go1.27.1 darwin/arm64 under
`GOPROXY=off`. Four truncate and each exits non-zero: an unresolvable import
(60 records), build constraints excluding every file (30), and a syntax error
inside the import block (0). The fifth is a syntax error *after* the import
block: exit 0, 189 records, and the graph complete, `Imports` intact. `go list`
needs only the import block, so a compile error past it leaves the graph whole.
That is why a zero exit means *not truncated* rather than merely *no error*,
and why the rule is not luckier than it reads. The same reviewer measured `-e`
turning the first shape into exit 0 over the same 60 records, which is the
hazard §9 now names.

### D24 — A replaced directory inside the analysis root is recorded as outside it when its relative path begins with `..`

**Fixed at `cfe0bf4`.** All four sites D25's *The predicate, measured at four
sites* records now test the first path component, as `within`'s
`rel != ".."` (`internal/ownership/config.go:414`) does. The one that fires
when the path is outside takes that test negated: `rel == ".."`
(`internal/buildctx/buildctx.go:617`). Pinned by
`TestAModuleReplacementKeepsItsVersionAndDropsTheCacheDirectory`
(`internal/collect/replace_test.go`) and by
`TestADotDotPrefixedDirectoryIsInsideTheRoot` in `internal/buildctx` and
`internal/ownership`, each with a directory named `..cache` inside the root;
each `..cache` case failed against `cf275dc`'s code and passes at `cfe0bf4`.
Read, not measured: `rel == ".."` is reachable only at the replaced
directory. At the other three, a path naming the analysis root's parent is
refused as a directory before the predicate runs.

**Why it existed.** Four copies of one predicate, one of them negated, are
the defect generator rather than the defect: three copies had drifted from
`within`, and the fix still leaves four. On the owner's ruling, part 2
replaces them with one helper returning `(rel, inside)`, and the helper is
what gets pinned. `within` is
unpinned, on purpose: measured by the code review of `34878dc` and relayed
here, reverting `within`'s `rel != ".."` (`internal/ownership/config.go:414`)
to the prefix form leaves the ownership tests passing. A pin on a function
part 2 deletes would ship to be removed.

**Also for part 2**, test hygiene from the same reviews, relayed: the
beside-root `--config` case asserts only that the locator does not contain
`--config:../`, so an absolute path there would pass; the new `buildctx` test
reads `got.Overlay` without a nil guard; and a `--config` failure message
prints the absolute `tc.path`.

**Scope, corrected.** The owner's brief named the `buildctx` site the
`GOFLAGS` overlay site. The same `fileRef` also serves `-modfile`,
`fileRef(o.Root, gf["modfile"])` (`internal/buildctx/buildctx.go:164` at `d18ff23`), so the
fix covers both. The new test exercises the overlay only.

The boundary was decided with `!strings.HasPrefix(rel, "..")` over
`filepath.Rel(root, m.Replace.Dir)` (`internal/collect/collect.go:736` at
`cf275dc`). That test rejected any relative path whose first component merely
*begins* with `..`, not only one that leaves the root. A directory named
`..cache` inside the analysis root was then recorded as outside it:
`Replacement.RelDir` stayed empty and `External` was set, so the one
machine-independent path the result could carry was dropped and §4.4's bucket
said the opposite of where the directory is.

**Measured** at `9b298eb` on go1.27.1 darwin/arm64, with a binary built from
that commit, in a scratch git repository (not committed) whose analysis root
is the repository root and holds both `..cache/x` and `plain/x`, each a
module and each committed, with
`replace corp.example/x => ./..cache/x` and
`replace corp.example/y => ./plain/x`:

```text
$ depmag surface ./...
Unclassified local modules: 2     (not counted above)
  corp.example/x  [replace -> a directory outside the analysis root]
  corp.example/y  [replace -> ./plain/x]
```

`go list -m -json corp.example/x` reports `Replace.Dir` inside the root, and
`git rev-parse --show-toplevel` from that directory returns the analysis root,
so it is inside both; only the prefix test says otherwise.

The effect is conservative — a path is withheld, never leaked — which is why
it survived: §9.4 requires that "These must be stripped or normalized at the
collection boundary and must never reach canonical output"
(`spec/depmag_spec.md:2896`), and withholding one satisfies that. What it
breaks is the other direction: "A `replace` target inside the analysis root
(§2.2) is displayed as a path relative to it" (`spec/depmag_spec.md:2909`,
§9.4). A directory named `..cache` inside the analysis root falls under that
sentence, so it requires a path for it, and it gets none.

This defect stands on that §9.4 sentence alone and does not wait on D25, the disagreement
about where the boundary runs: the `..cache` directory is inside the root and
inside the repository, so both readings require a path here. D25 does reach
the same `if` — it is the line that decides which replacements get a path at
all — so whoever repairs this one states the predicate the code computes, and
leaves which directories fall on which side to D25.

Found from §13.1 step 16 part 1
(`docs/implementation/MILESTONE-0011.md`), where a document's replacement
record has to say whether a path was displayed. The repair is
`rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))`, the
test the comment beside it already describes. Not repaired there, because step
16 part 1 changes no code; part 2 carries the repair.

D25's *The predicate, measured at four sites* records this predicate at four
sites; the fix above covers all four.

### D25 — §9.4 and §2.2 disagree about which replaced directories are shown with a path

**Fixed at `cf275dc`.** The owner applied the ruling below in that commit: the
eight specification sites name the analysis root, §2.2's workspace line names
the members' module paths, and ADR-0001 carries its amendment. §2.2's edit
specifies behaviour the code does not have yet (*What remains*, below).

Two definitions inside the specification, not the specification against the
code.

§9.4 ruled on the repository, until the reword this entry's ruling ordered:
"In-repository `replace` targets are displayed as repository-relative paths.
Out-of-repository targets are displayed without a path in canonical output;
the path appears only in diagnostics" (line 2426 before the reword).
"Repository" was not defined anywhere in the specification.

The other reading is not written for `replace` targets at all. §2.2 defines
the analysis root as "a local base for rendering paths", whose "absolute value
is never recorded" (`spec/depmag_spec.md:168-172`), and `internal/collect`
renders replacement paths against it
(`m.Replace.Dir`, `internal/collect/collect.go:953-961`).
§4.6 states that pattern for the configuration's own path, which is
"relative to the analysis root, only when the file is inside it"
(`spec/depmag_spec.md:1227`).

**The repository wording sat at eight specification sites** before the
reword, measured with
`grep -n -iE 'in-repository|out-of-repository|inside repository|outside repository|repository-relative|inside the repository|outside the repository'`:
§4.2 at `spec/depmag_spec.md:757`; §4.3 at `:766`, `:767` and `:787`; §4.5 at
`:940`; §9.4 at `:2909`; and §11 at `:3124` and `:3126`.

Two corrections to this entry's earlier survey, which said "five further places"
and named line 1747. That line is **not** a site: in §8 it reads "the
inside/outside distinction is a display concern (§9.4) and"
(`spec/depmag_spec.md:2151`), deferring by reference, so it needs no edit. And
§4.5's scaffolding heuristic, which may "propose" a classification and never
apply one (`spec/depmag_spec.md:794` at `c16e691`), **is** one and was missed. Beyond the
specification the wording also sat in ADR-0001's fixture list, reworded by
its amendment, and still sits in a test (`the repository`,
`internal/collect/replace_test.go:49` and `:57`).

*Note added on the adoption of ADR-0009 (2026-11-11).* The account above of
§4.5's heuristic, which may propose a classification, describes the
specification before that adoption. ADR-0009 removed that permission, and
line 822 now holds §4.5's replacement text.

## The two directions, measured

Both at `221c48d` on go1.27.1 darwin/arm64 with a binary built from that
commit, on scratch git repositories (not committed).

**A module of one repository, outside the analysis root.** Two committed
modules, `svc` and `shared`, one repository, `svc/go.mod` carrying
`replace corp.example/shared => ../shared`, `svc` the analysis root:

```text
$ depmag surface ./...
  corp.example/shared  [replace -> a directory outside the analysis root]
```

§9.4 would display it as a repository-relative path, `shared`. The code
displays nothing. The same divergence appears whenever the analysis root is
not the repository root, workspace or not: re-measured with `go.work` in a
subdirectory and the replace target above it, the output is identical.

**A separate repository inside the analysis root.** An app repository whose
root is the analysis root, with `thirdparty/lib` a git repository of its own,
ignored by the app's `.gitignore`, replaced by `./thirdparty/lib`:

```text
$ depmag surface ./...
  corp.example/lib  [replace -> ./thirdparty/lib]
```

`git rev-parse --show-toplevel` differs between the two directories, so the
target is out-of-repository, which §9.4 says is displayed without a path. The
code displays one.

## The ruling

**Adopt the analysis root and reword §9.4.** Ruled by the owner at rev 4 of
the candidate proposal.

**The case rests on a single ground:** it adds no input and no inference, the
base being derived from inputs already recorded (`spec/depmag_spec.md:168-170`,
"a local base for rendering paths, derived from inputs already recorded"). An
earlier draft offered three; two were withdrawn under review. A reader who
finds only that sentence has the whole case, not a summary.

**Withdrawn, and no record may inherit it:** the claim that the competing
option — walking up for a `.git` marker — forces either invoking `git` or
reimplementing the `gitdir:` indirection. A walk testing for a `.git` entry of
any type suffices, and Go's own `vcsGitRoot` does exactly that
(`$(go env GOROOT)/src/cmd/go/internal/vcs/vcs.go:570`, "identifies a Git root
by the presence of a .git directory or a .git worktree file"). The conflict
with "The Go toolchain is the only external process invoked"
(`spec/depmag_spec.md:46`) that this entry's candidate charged that option with
**does not exist**.

**Two costs against the git option, not three.** Both options edit §9.4 — one
deletes the undefined term, one defines it — so "not edit-free" is the price of
admission for either, not a cost of the git option. What remains:

- **The marker.** No other VCS carries it, and no exported tree carries it at
  all. Measured at `221c48d`: `git archive --format=tar HEAD` of this
  repository, extracted, contains no `.git` entry, and `git rev-parse
  --show-toplevel` in it fails. The owner records three such exports made in
  the ruling session, for the §8.4 apply, the §5.2 text check and a step-15
  candidate build; that count is the owner's, the property is measured here.
  Under the git option §9.4's rule would be undefined in precisely the kind of
  tree used to check §9.4 compliance.
- **The start rule.** Where the walk begins has to be specified, and a walk
  from the replaced directory trivially contains its own start.

**Against the analysis root:** a directory replacement is identified by module
path alone, so a fork and an upstream checkout collapse.

**Why that decides it — two forms, recorded as what each is.**

*The stronger form, offered as a reading of `spec/depmag_spec.md:171-172` and
not as a quotation.* That sentence requires "two checkouts of one repository at
different locations must remain comparable". Under the git option the rule is
defined for a clone and undefined for an export of the same source, so the
rendering depends on how the tree was obtained — the failure that sentence
exists to forbid. The hedge is real: "checkout" most naturally means a clone at
a different path, and an archive export is a copy rather than a checkout, so
§2.2 does not literally reach it.

*The form that needs no reading.* The git option's failure mode is that the
rule is **undefined** for legitimate trees; the analysis root's is that a
distinction is **lost**. An undefined rule yields output that differs by how
the tree was obtained. A lost distinction yields less information,
consistently. §4.1's direction is about under-reporting and neither option
under-reports, so it is not borrowed here — but the same instinct prefers the
uniform failure to the one that varies with the checkout.

**The cost may be permanent, and is recorded as a standing cost, not a pending
repair.** A content digest is not a repair available later. §4.6 digests a
file, and its digest is "full sha256 of the bytes read"
(`spec/depmag_spec.md:1228`); a directory replacement is a live working tree
whose contents change on every edit, so a content digest would make two results
of the same checkout incomparable across a whitespace fix — the opposite of
what §2.2 requires of two checkouts. A usable digest needs a definition under
which it is stable across ordinary editing, and it is not obvious one exists.
The idea is recorded here with that obstacle; the collapse of fork and upstream
checkout into one module path is a standing cost.

## The predicate, measured at four sites

Found while verifying this ruling, and recorded here because the ruling makes
this predicate the boundary predicate. D24 stated the defect and named one
site; the scope was wider. Measured at `c16e691` with
`grep -rn 'HasPrefix(rel, "\.\.")' --include='*.go' .`, excluding tests:

```text
internal/collect/collect.go:736     the replaced directory (D24's site)
internal/ownership/config.go:246    the configuration's recorded path
internal/ownership/config.go:313    the configuration's diagnostic locator
internal/buildctx/buildctx.go:294   a GOFLAGS-named file's recorded path
```

All four rejected any relative path whose first component merely began with
`..`. `internal/ownership/config.go:414` (`rel != ".."`) in the same file
already had the correct form. D24's stated repair applied unchanged to all
four; this entry recorded the scope, and left D24's finding untouched.

## What remains

The reword itself, specification and Accepted-ADR work a governed candidate
may not perform: the eight sites above, of which only §9.4's sentence at line
2426 stated a display rule, and §4.3's "Only their display differs" at line
643 stopped being true and became a second ruling rather than a label; and
ADR-0001's fixture at line 367. The §8 line quoted above needed no edit.

**Applied** as proposed on `candidate/ninefour-reword` against `de3c880`. All
eight sites name the analysis root, each in place. §9.4's clause that the path
of a `replace` target outside the root "appears only in diagnostics" is kept
verbatim. Read as permitting that path, it conflicts with ADR-0001's rule read
as covering all output — "An absolute path never appears in output, on any
path, success or failure."
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`) — and
which readings hold is not this ruling's question. ADR-0001's amendment rewords
the two sites where it named the repository instead of the analysis root, and
records where that rule does not hold. The apply also edits this file and
`PENDING-DECISIONS.md`: specification citations below §9.4's new paragraph move
by two, and quotes of the superseded wording are replaced.

**The §2.2 edit is separate.** It pins "its module set" in §2.2's list of
graph-affecting inputs to the members' module paths, not their directories:
a member outside the analysis root has no path inside it, and always
has a module path (`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`,
"OUTSIDE it"). It is a different section answering a different
question: if it or the reword stalls, the other proceeds. The code records a
bool, `Workspace` (`internal/buildctx/buildctx.go:55`), so like D1's text it
specifies behaviour that does not exist yet.

### D30 — A printed command carried a target rendered against the analysis root

**Fixed at `8e90175`,** on the owner's second ruling, which reversed the
first ruling's mechanism and kept its goal: a printed command runs where the
reader stands.

Since D1's absolute half, `Result.Target` is rendered against the analysis
root, and `internal/report/command.go` spliced it into every command the tool
prints beneath `report.CommandCaveat`, "Run from this directory". From any
other directory the command named a different path. Measured at `74d42d9`: on
`internal/collect/testdata/assertedexternal/app`, `depmag who "$PWD/cmd/app"
example.com/ae/tools` printed a `who` command with target `./app/cmd/app`,
exit 2 from the same directory; on `internal/collect/testdata/sharedmodule/cmd`
(no `go.work`), `depmag impact "$PWD/app" corp.example/y` printed a `who`
command with target `./cmd/app`, exit 2 the same way.

**The first fix, at `1ae603b`,** had the command carry the patterns as typed.
It ran, but a typed absolute path then reached output, on stdout at exit 0 in
`who`'s direct-root block, against ADR-0001's "An absolute path never appears
in output, on any path, success or failure."
(`docs/decisions/ADR-0001-ownership-configuration-discovery.md:#`).

**The fix.** A printed command's target is rendered against the working
directory the target was typed in (`collect.Result.CommandTarget`). A typed
relative pattern is already relative to it and is unchanged; a typed absolute
one is rendered: `./` before a path below the directory, `.` for the
directory itself, and a leading `..` kept for a path outside its subtree.
`..` holds no wildcard, so it is a literal first element and anchored under
§2.1; `TestACommandTargetIsRenderedAgainstTheWorkingDirectory` puts each
rendering through stage 1. Where `filepath.Rel` cannot relate the pattern to
the directory — on Windows, another volume — no runnable command exists, and
`report.NoCommand` is printed in place of the block rather than an absolute
path. `Result` keeps the typed patterns and the directory in the unexported
`invoked`, on `matchedBy`'s precedent (not emitted, no tag).

Three bases, and why: `target` is rendered against the analysis root because
it is identity and must not vary by caller for an absolute pattern; a
`replace` directory is displayed against it for the same reason (§2.2, §9.4); a
printed command is rendered against the working directory because it is the
only one of the three that someone executes.

`target` and a printed command's target are two facts, not one stored twice
(§16 principle 24): what identifies the analysis, and what runs where the user
stands. They differ when a typed pattern is absolute and the working directory
is not the analysis root; at the root they differ only in spelling for an
absolute pattern outside it, which `target` spells `./../x` and a command
`../x`. The first ruling said they coincide only
when the caller stood at the analysis root; review measured at `8ea863b` that
this is false both ways, and the record states the measured condition. The
messages of `1ae603b` and `47b68b9` call this a "carve-out from principle
24"; it is not one, and a commit message cannot be corrected without
rewriting history, so it is corrected here.

**Rejected: refusing an absolute target.** That is D17's shape — reject rather
than normalise — and it would make the second field unnecessary. It is
rejected because `$PWD/...` is what a script writes, and it runs today at
exit 0: turning a working invocation into an error to save one unexported
field is not a trade to make.

**A printed target with a space.** The printed line was unquoted, so a target
containing a space pasted into a shell as two arguments and exited 2. No
fixture held a space, so no test drove the case; `strings.Fields`, which the
printed-command tests split each line with, would have failed on one rather
than passed. The ruling that asked for this change described the old test as
unable to observe the failure it exists to prevent, D4's and D10's vacuity
shape; review measured that it would have observed it, and the owner has
since withdrawn that description. The restructure stands on a different
ground: a test that executes a vector cannot be broken by how the vector is
quoted for display. `command` now returns the argument vector, the printed
line is derived from it for display and single-quoted for a POSIX shell
(`report.CommandLine`), and the tests run the vectors `report.CommandRecorder`
receives rather than parsing a quoted line. The
printed-command test holds every `depmag ...` line it finds by pattern to be
the display form of a recorded vector, and
`TestAPrintedCommandRunsWhereItWasTyped` drives a workspace member whose
directory holds a space and requires the printed line to quote it.

Measured at `8e90175` with a binary built from it: the two invocations above
print `who` commands whose target is `./cmd/app` and `./app`; from
`assertedexternal/tools`, `depmag who "$PWD/../app/cmd/app"
example.com/ae/tools` prints two whose target is `../app/cmd/app`, and each
exits 0 there; in `sharedmodule/cmd`, `depmag who --module "$PWD/app"
corp.example/a` exits 0 and its direct-root block prints `depmag impact ...
./app corp.example/a`. Pinned by `TestAPrintedCommandRunsWhereItWasTyped`.
This also closes the printed-command collision in D1's "Known collisions, if
relative patterns are re-based": re-basing `Target` no longer reaches a
printed command.

**ADR-0011, 2026-11-27.** Unchanged in status. Its "which `target` spells
`./../x`" is false for a target outside the analysis root from the commit
that adds this paragraph: such a target records a label, with `./../x`
written beside it in `target_locations`, while the command still carries
`../x`, built from the typed arguments (§9.4).

### D39 — `go work edit -json` omits the `toolchain` directive through Go 1.26

Filed by the owner on 2026-09-26 as a record, so that the next person who
reaches for `-json` in a Go tool finds why it is not used. Fixed by the
commits of `candidate/workedit-print` from `f33faae` on; pinned by `TestDeclaredDirectivesAreTheAnalysisRootFiles`,
`TestParseWorkDirectives` and
`TestWorkEditPrintKeepsAParenthesisedUsePathBeforeTheDirectives`.

**The defect, reproduced by the owner on 2026-09-27** with go1.26.3, go1.26.8
and go1.27.1, reading one go.work that declares `go 1.25` and
`toolchain go1.27.1`:

    go1.26.3   go work edit -json    no Toolchain key at all: absent, not empty
    go1.26.8   go work edit -json    the same
    go1.27.1   go work edit -json    "Toolchain": "go1.27.1"
    both 1.26  go work edit -print   toolchain go1.27.1

On the broken versions `-print` reports the declared value while running
under a different toolchain. That is the property `WorkDirectives` depends
on, and it holds where `-json` fails. The upstream issue is golang/go#75941,
fixed for Go 1.27 and not backported (relayed; not read here).

The failure, reproduced by the owner on `main` at `8966092` on both 1.26
rows: `TestDeclaredDirectivesAreTheAnalysisRootFiles` fails its check
"declared go %q toolchain %q" (`internal/collect/rebase_test.go:129`),
reporting declared go "1.25" toolchain "", where the go.work's 1.25 and the running toolchain were wanted
rather than b's go1.23.0. The CI failure was on a main run predating
`8966092`, by the owner's reading: the owner found its log text
byte-identical to the owner's local go1.26.8 run. Which commit that run
was on is not established, and the run cannot be read from here. Until the fix, §9's "a green run confirms `Match` on those
versions and no others" held on 1.27.1 alone, not on the toolchain the tool
declares as its build floor.

A second finding beside it, measured by the owner on the same toolchains:
1.26's `go work edit -json` emits `"Replace": null` where 1.27 omits the
key. This code does not read `Replace`, so it costs nothing today. It is a
second undocumented shape difference in the same interface between two
adjacent releases, and further reason not to depend on that interface.
`go mod edit -json` is relayed as unaffected, the relay citing the Go 1.26.0
source as setting the field; the go.mod path is unchanged.

**The fix** is a code change, not a raised toolchain floor and not a skipped
test: `WorkDirectives` reads `go work edit -print` on every version, with no
fallback to `-json`, since a second path would run only on versions nobody
runs locally. Verified by the owner at `4e1ca91` on go1.26.3 and go1.26.8:
`go test ./...` green in every package, `internal/docs` and
`internal/collect` included.

`parseWorkDirectives` reads only the two single-token directives, and only
from lines at column 0: `-print` writes every top-level statement there and
indents every block entry, leaving only comments and blank lines at column
0 inside a block, so a `use` entry named `toolchain` is never read as one. A
trailing comment is dropped, and `default` is kept as the Go command
accepts it and as `go mod edit -json` records it for a go.mod. A block form,
a wrong argument count, a repeated directive or an argument outside the Go
command's own patterns is refused by the Go command before it prints,
measured on 1.27.1 with `go work edit -print` by the code review of
`f33faae`, and reads as not declared if it ever reached the parser.

Two parsers in this candidate failed before this one, each on a
parenthesis in a `use` path, and both failures were measured on 1.27.1. The
first split lines on whitespace: in `use "./a ( //b"`, which
`go work edit -use` writes verbatim, it cut the `//b"` field as a comment
and took the `(` left last for a block opener, swallowing the directives
after it. The second tracked blocks through a quote-aware tokeniser and
still failed, because `-print` does not keep its output parseable: a
hand-written `use "("` is accepted, and `-print` writes it back as `use (`
unquoted. `go work edit -use` itself writes every one of these quoted and
`./`-prefixed: `"./("` for `(` and for `./(`, `"./)"` for `)`, `"./a(b"`
for `./a(b`; so only a hand-written path reaches that shape, and
`-print`'s own `use (` is then refused by the Go command when read back. A
hand-written unquoted `use ./(` is refused as an unterminated block, the
error class being the finding and its coordinates an artefact of where the
line sat. The quote-aware tokeniser fixed the first; dropping block
reconstruction for the column-0 rule fixed the second, and by inspection,
not by a build, would alone have fixed both. The hazard is positional: a parser that mistakes a parenthesis for a
block opener swallows only the lines after it, so a test pins it only with
the `use` line before the directives. `go work edit -use` appends, so a
workspace built by that command alone gives the order that does not
discriminate.
`TestWorkEditPrintKeepsAParenthesisedUsePathBeforeTheDirectives`, beside
the other toolchain facts, builds the file in that order through the real
printer, and fails against the first parser; measured, it passes against
the second, whose failing shape only a hand-written path reaches and which
`TestParseWorkDirectives` pins on the printed text.

**Why not `golang.org/x/mod`.** Ruled by the owner on 2026-09-27: it is not
added to the root module. §13.2 anticipates it "only if direct parsing or
mutation of module files becomes necessary". The owner's two reasons, in
substance: `-print` output is written by the invoked toolchain's own
formatter, so a pinned x/mod would read what a different version wrote,
version skew between writer and reader, of which the `Replace` finding is
an observable instance, two adjacent releases disagreeing about the shape of
their output; and `go.mod` is among the paths
`ai-governance/scripts/accept.sh` refuses to integrate from a candidate
(its `AUTHORITY_PATHS`, verified here), so the dependency would be an owner
change with its own review. The record's own note, not the ruling's words:
`Replace` is a JSON encoding difference rather than a go.work syntax one,
and modfile refuses an unknown directive or block type rather than
misreading it (read in the 1.27.1 source), which suggests, as an inference,
that skew would more often fail loudly than answer wrongly.
The gain was measured by the reviews of `786e7c8` at zero mismatches
between this parser and 1.27.1's `-json` over 56 chosen and about 7,000
generated go.work files (relayed from those reviews' reports, which are not
in the repository).

**Measured by the candidate's author at `0b7ecd7` on go1.26.3 and
go1.26.8**, and reproduced at `1fadd26` by its semantic review, with the
toolchains
already in the module cache, run under `GOTOOLCHAIN=local` and nothing
downloaded: `go test ./...` green in every package on both, including
`TestWorkEditPrintKeepsAParenthesisedUsePathBeforeTheDirectives`, which was
added after the owner's run at `4e1ca91`; and `go mod edit -json` on a
go.mod declaring `toolchain go1.21.0` reports `"Toolchain": "go1.21.0"` on
both, so the go.mod path is unaffected, as relayed. No test asserts that
last fact: none reaches `Directives` on a go.mod that declares a toolchain.
The refusals, parser failures and `-use` and `-print` shapes above are
measured on 1.27.1; the new test pins the two `-print` shapes it asserts on
every toolchain that runs it.

**What remains** is not a measurement. The CI matrix runs on a push to `main`
or a pull request (`.github/workflows/check.yml`), and `accept.sh` does not
push: it names neither `push` nor `origin`. So the matrix runs when the
owner pushes `main` by hand after acceptance, and nothing schedules that.

### D56 — `launch.sh codex` cannot start a session; Codex's own sandbox helper refuses to exec the Codex binary

**Filed, not fixed.** Observed by the owner on 2026-10-15.
`ai-governance/scripts/launch.sh codex tmpfix-codex` created the worktree and
branch — "Preparing worktree (new branch 'candidate/tmpfix-codex')" — and then
failed before any session existed:

```text
Error: Failed to start a fresh session through the app server: thread/start
failed during TUI bootstrap: thread/start failed: error creating thread:
failed to load AGENTS.md instructions for environment `local`: fs sandbox
helper failed with status exit status: 71: sandbox-exec: execvp() of
'~/.local/bin/codex' failed: Operation not permitted (code -32603)
```

with the home prefix elided from the path the error prints. Two startup
warnings came with it: "Running without the shared background server:
command-line configuration overrides (-c, --enable, --disable, or --search)
requires embedded mode", and that `--dangerously-bypass-hook-trust` was
enabled.

The installation is not the fault. `codex --version` prints `codex-cli
0.162.1`, and the binary is a symlink into a versioned package directory dated
14 October 2026. So the failure is in how the launcher invokes Codex, not in
Codex's presence.

A reading, not measured: the first warning says the `-c` overrides
`ai-governance/scripts/launch.sh` passes were not applied, so Codex ran under
its own default sandbox profile, which then refused to exec its own binary
through its fs sandbox helper. On that reading a client upgrade changed the
contract the codex adapter relies on. What actually denies the exec has not
been established.

Consequence. No governed Codex session can start, so for that adapter the live
half of "conformance tests on every supported client adapter"
(`GOVERNANCE.md:#`) cannot be run. The TMPDIR pin D36 records is unaffected
in substance: it keys on `DEPMAG_GOVERNED` and `GOTMPDIR`, which the launcher
sets for both clients and which `ai-governance/scripts/test.sh` asserts for
both from the launcher's side.

The repair is a governance change to the codex adapter and the launcher, with
its own failure statement, conformance test and review. Not attempted here.
