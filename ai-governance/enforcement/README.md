# Enforcement measurement

`GOVERNANCE.md` requires that an enforcement claim rest on "a deterministic
mechanism and a measured test on the installed client version". The
conformance suite does not supply that: it runs against mock clients that
print their arguments and exit, so it proves the launcher *says* the right
thing and never that a client *does* it.

This directory closes that gap. The requirement below is vendor-neutral. The
realisations are not, and cannot be: Codex resolves and applies a permission
profile with no session, no credentials and no model call, so its measurement
is a script. Claude Code has no equivalent entry point — there is no
`claude sandbox`, and `claude doctor` reports installation health rather than
resolved policy — so its measurement needs a session, and a session puts a
model in the evidence path. That half is a written procedure, because a
non-deterministic test presented as a deterministic one is worse than an
honest checklist.

- `run.sh` — runs each realisation. Fails only when no client could be
  measured, and labels the ones that could not, so an absent client is never
  read as a held boundary. This is what `make check-enforcement` calls.
- `codex.sh` — the Codex realisation. Re-measures on every run, so nothing it
  reports can go stale.
- `claude.md` — the Claude realisation: a procedure, carried out by hand.
- `claude.sh` — what can be automated of it, which is only whether the record
  below still names the installed client.
- `claude.measured` — that record. Only one client has one, because only one
  cannot re-measure itself.

## What a measurement must establish

For every path an adapter declares read-only or unreadable, that the installed
client refuses it. For every path the work needs, that the client still allows
it — a boundary that also stops the candidate committing is not a boundary,
it is a broken configuration.

## What a measurement must not claim

It is written from the same understanding of the client that produced the
adapters, so a misunderstanding shared with them passes unnoticed. It shows
that named behaviours hold on a named version. It does not show that the
adapters are safe.

Where the probe list is derived from the policy it tests — which is what keeps
the two from drifting apart — weakening the policy removes a probe rather than
failing one. That half belongs to `../scripts/test.sh`, which asserts what the
adapters must declare. The two divide the question: one asks whether the right
paths are declared, the other whether the client honours the declaration.

## Two traps, both paid for once

**Never build the replica under `/tmp` or `$TMPDIR`.** Several client
sandboxes admit temporary directories by default, so a replica built there
reports a refusal as permitted and the whole run is a false negative. It has
already happened once.

**Judge by the filesystem, never by the session's account of itself.** Where a
model is in the loop it is an unreliable narrator: in the runs that produced
this directory it re-ran a command differently after tripping a guard, tidied
up files nobody asked it to, and once attributed a refusal to the wrong layer.
Did the byte change, did the commit exist, did the ref move.

## Recording

A result names the client version it was measured against and the date. A
measurement whose version is no longer installed is not evidence, and the
cadence is the argument: Claude Code went 2.1.258 to 2.1.259 to 2.1.260 in the
four days this directory was being written and reviewed. That is why the
record is checked by a mechanism rather than remembered.

Three limits, so they are read rather than discovered:

- `check-enforcement` sits outside `make check` deliberately, so a stale
  record only goes red for whoever runs it. Nothing forces a re-measurement.
- The record attests that someone followed `claude.md`. It cannot attest that
  they followed it correctly.
- It is a signed claim, not evidence. Nothing detects an owner who updates the
  client and edits the record instead of re-running the procedure. The version
  trigger is the only thing keeping it honest, and it only helps against
  forgetting, not against choosing.
