#!/bin/sh
# Shared Claude/Codex completion hook.
set -eu

# A Stop hook that blocks asks the client to continue, and the next turn ends
# in this hook again. Both clients report whether the turn was already
# continued by a Stop hook; when it was, report the failure and let the turn
# end instead of demanding another pass that will fail the same way.
# Matched with a pattern rather than two literal spellings: the exact JSON
# spacing is not a contract, and a false negative here is an unbounded loop.
EVENT=$(cat 2>/dev/null || true)
CONTINUED=0
if printf '%s' "$EVENT" | grep -Eq '"stop_hook_active"[[:space:]]*:[[:space:]]*true'; then
    CONTINUED=1
fi

# Git resolves its geometry from the environment before the filesystem, and a
# client passes its environment to hooks unchanged. The guard unsets these in
# its own process, which cleans the guard's view and leaves this script
# resolving $ROOT from whatever it inherited - so the unset has to happen here
# too, before anything below reads the repository.
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE \
      GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES \
      GIT_CEILING_DIRECTORIES 2>/dev/null || true

# The guard runs before $ROOT is resolved: if it refuses, $ROOT is never
# needed, and resolving first would mean running git somewhere unverified.
#
# Its status is consumed, never propagated. `block()` ends in exit 2, which
# denies a call in PreToolUse and means "do not stop" in Stop - a bare
# invocation under `set -eu` would ask the client to continue, land here
# again, and loop. Its stderr is not swallowed: the guard distinguishes about
# ten refusal reasons and writes a good message for each, so this script says
# nothing over the top of it.
GUARD=$(dirname "$0")/guard-worktree.sh
if ! "$GUARD" >/dev/null; then
    if [ "${DEPMAG_GOVERNED:-}" != 1 ]; then
        # No marker: this session never came from the launcher, so the
        # PreToolUse guard refused every mutating call and there is nothing
        # to verify.
        echo "Not a governed candidate; skipping verification." >&2
        exit 0
    fi
    # Marker present, geometry refused: the session was governed and may have
    # mutated. This is reachable in ordinary work - the guard passes before
    # `git checkout --detach`, so HEAD detaches and only Stop sees it.
    # Skipping here would report success for a session that was never
    # verified, which is the fail-open pattern the enforcement script exists
    # to remove.
    if [ "$CONTINUED" = 1 ]; then
        printf '{"continue":false,"stopReason":"candidate geometry is broken"}\n'
        exit 0
    fi
    echo "The boundary guard refused this session; see above." >&2
    exit 2
fi

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || {
    echo "Cannot locate the DepMag worktree for verification." >&2
    exit 2
}

# The hook runs the checks that do not execute candidate code, not the whole
# canonical command. A hook is a separate process outside the sandbox, and no
# per-hook sandbox setting exists, so running `go test` here would execute
# candidate-authored code on the host once per turn. Measured on Claude Code
# 2.1.259: the identical _test.go writes spec/ and GOVERNANCE.md from this
# hook and is refused when the agent runs it through the Bash tool. Codex is
# documented the same way and expected to behave the same; that was not
# measured here.
#
# What is given up is early warning for an honest agent that skips its own
# tests. The tests still run: inside the sandbox whenever the agent runs
# them, and in full at the acceptance gate before main moves.
#
# This costs 8-10s warm, essentially all of it check-governance; the Go tests
# were cached to 0s and removing them changes that by about 2%. Latency is
# not the reason for this shape.
if ! make -C "$ROOT" check-nonexec >&2; then
    if [ "$CONTINUED" = 1 ]; then
        echo "the checks are still failing; stopping rather than continuing again." >&2
        printf '{"continue":false,"stopReason":"the completion checks are still failing"}\n'
        exit 0
    fi
    echo "the completion checks failed; the candidate is not complete." >&2
    exit 2
fi

# Codex requires JSON on stdout at exit 0; an empty object is a no-op to both.
printf '{}\n'
exit 0
