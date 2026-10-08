#!/bin/sh
# Human-side launcher shared by Claude Code and Codex.
set -eu

die() { echo "launch: $*" >&2; exit 1; }

# `git worktree add` runs post-checkout from the shared hooks directory, as
# the owner and outside any sandbox. The acceptance gate disables hooks for
# the same reason; so does this.
git() { command git -c core.hooksPath=/dev/null "$@"; }
usage() {
    echo "usage: $0 <claude|codex> [--resume] [name] [-- client-args...]" >&2
    exit 1
}

[ $# -ge 1 ] || usage
CLIENT=$1
shift
case "$CLIENT" in claude|codex) ;; *) usage ;; esac

MODE=new
NAME=
if [ "${1:-}" = "--resume" ]; then
    MODE=resume
    shift
fi
if [ $# -gt 0 ] && [ "$1" != "--" ]; then
    NAME=$1
    shift
fi
case "${1:-}" in
    --resume) die "--resume must come before the candidate name" ;;
esac
if [ "${1:-}" = "--" ]; then shift; fi

# An inherited GIT_DIR would redirect every git call below, and assigning to
# that name would keep it exported.
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE \
      GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES \
      GIT_CEILING_DIRECTORIES 2>/dev/null || true

command -v git >/dev/null 2>&1 || die "git not found"
command -v "$CLIENT" >/dev/null 2>&1 || die "$CLIENT not found"

if [ "$CLIENT" = codex ]; then
    # A user-level `sandbox_mode` was refused here, on the belief that its
    # presence in any loaded config discards the permission profile and drops
    # the session to `workspace-write` with none of the carve-outs. Measured
    # on Codex CLI 0.149.1: it does not. With the project trusted, the
    # resolved profile is byte-identical whether the user config sets
    # `sandbox_mode = "workspace-write"`, sets `danger-full-access`, adds a
    # `writable_roots` entry outside the workspace, or sets nothing at all —
    # the authority paths stay pinned read-only in every case, and the
    # foreign writable root never enters the resolved roots. Documented
    # precedence agrees: trusted project configuration outranks user
    # configuration. The refusal is gone; it blocked a supported client for a
    # mechanism that is not there.
    #
    # What keeps the fallback safe is not that check. A profile that cannot
    # be resolved is an error rather than a silent downgrade — Codex exits
    # reporting the missing `[permissions]` table — and with no user-level
    # `sandbox_mode` at all the default is `read-only`. Neither path depends
    # on the user's file being restrictive.
    #
    # Hook sources are a different matter and are still refused: the trust
    # bypass below is not scoped to this repository, and Codex loads hooks
    # from every layer rather than letting a higher one replace a lower.
    for f in "${CODEX_HOME:-$HOME/.codex}/config.toml" /etc/codex/config.toml; do
        [ -f "$f" ] || continue
        if grep -Eq '^[[:space:]]*\[\[?hooks' "$f"; then
            die "$f defines hooks, which the launcher does not vet; remove them or launch without the trust bypass"
        fi
    done
    [ ! -e "${CODEX_HOME:-$HOME/.codex}/hooks.json" ] || \
        die "user-level hooks.json is not vetted by this launcher; remove it or launch without the trust bypass"
fi

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || die "not in a Git repository"
ROOT=$(cd "$ROOT" && pwd -P)
MAIN_GIT=$(git -C "$ROOT" rev-parse --absolute-git-dir)
COMMON_DIR=$(git -C "$ROOT" rev-parse --path-format=absolute --git-common-dir)
[ "$MAIN_GIT" = "$COMMON_DIR" ] || die "run this from the main checkout"
[ "$(git -C "$ROOT" symbolic-ref --quiet --short HEAD)" = main ] || die "main checkout is not on main"
[ -z "$(git -C "$ROOT" status --porcelain)" ] || die "main checkout is not clean"

if [ -z "$NAME" ]; then
    [ "$MODE" = new ] || die "--resume requires a name"
    NAME=$(date '+%Y%m%d-%H%M%S')
fi
case "$NAME" in *[!A-Za-z0-9._-]*) die "invalid candidate name: $NAME" ;; esac
# A forgotten `--` would otherwise turn a client flag into the candidate name
# and hand the flag's value to the client as a bare argument.
case "$NAME" in -*) die "candidate name must not begin with '-': $NAME" ;; esac

WORKTREE_BASE=$ROOT.worktrees
BRANCH=candidate/$NAME
MAIN_SHA=$(git -C "$ROOT" rev-parse refs/heads/main)

# Checks that need no worktree run first, and the creation below installs a
# cleanup trap for the rest, so a refusal never leaves a half-made candidate
# whose leftovers the retry would report instead of the cause.
#
# Both paths are interpolated into client configuration strings, and the Edit
# rule is a gitignore-style pattern, so glob metacharacters would silently
# change what it matches.
# Tested one character at a time against a quoted variable: a bracket
# expression cannot express this portably, because an unescaped `)` inside it
# terminates the case pattern and a `]` closes the bracket early.
for ch in '\' '"' "'" '(' ')' '[' ']' '*' '?'; do
    case "$ROOT$COMMON_DIR" in
        *"$ch"*) die "repository path contains an unsupported character: $ch" ;;
    esac
done

mkdir -p "$WORKTREE_BASE"
WORKTREE_BASE=$(cd "$WORKTREE_BASE" && pwd -P) || die "cannot resolve $WORKTREE_BASE"
DIR=$WORKTREE_BASE/$NAME
case "$WORKTREE_BASE/" in "$ROOT/"*) die "candidate worktrees must be outside the main checkout" ;; esac

if [ "$MODE" = new ]; then
    [ ! -e "$DIR" ] || die "$DIR already exists"
    ! git -C "$ROOT" show-ref --verify --quiet "refs/heads/$BRANCH" || die "$BRANCH already exists"
    # Checks below this point can still refuse. Leaving a half-made candidate
    # behind would make the retry report the leftovers instead of the cause.
    trap 'git -C "$ROOT" worktree remove --force "$DIR" >/dev/null 2>&1 || true
          git -C "$ROOT" branch -D "$BRANCH" >/dev/null 2>&1 || true' EXIT
    git -C "$ROOT" worktree add "$DIR" -b "$BRANCH" "$MAIN_SHA" >&2
elif [ ! -d "$DIR" ]; then
    # The branch is the candidate; the directory is only a view of it. Losing
    # the directory must not strand the work or burn the name.
    git -C "$ROOT" show-ref --verify --quiet "refs/heads/$BRANCH" || \
        die "no candidate worktree and no branch named $BRANCH"
    git -C "$ROOT" worktree prune
    git -C "$ROOT" worktree add "$DIR" "$BRANCH" >&2
fi

WORK_GIT=$(git -C "$DIR" rev-parse --absolute-git-dir 2>/dev/null) || die "candidate is not a worktree"
WORK_COMMON=$(git -C "$DIR" rev-parse --path-format=absolute --git-common-dir)
[ "$WORK_GIT" != "$WORK_COMMON" ] || die "candidate is not a linked worktree"
[ "$WORK_COMMON" = "$COMMON_DIR" ] || die "candidate belongs to another repository"
[ "$(git -C "$DIR" symbolic-ref --quiet --short HEAD)" = "$BRANCH" ] || die "candidate branch mismatch"
git -C "$ROOT" merge-base --is-ancestor refs/heads/main "$BRANCH" || die "candidate does not contain current main"

AUTHORITY_PATHS="GOVERNANCE.md AGENTS.md CLAUDE.md .gitignore .mcp.json ai-governance .claude .codex Makefile .github spec go.mod go.sum go.work go.work.sum vendor"
git -C "$ROOT" diff --quiet refs/heads/main "$BRANCH" -- $AUTHORITY_PATHS || die "candidate changed governance authority"
[ -z "$(git -C "$DIR" status --porcelain -- $AUTHORITY_PATHS)" ] || die "candidate has local governance changes"
# An untracked .codex/hooks.json or .claude/agents file is a live hook/config
# source that no diff can see. `status` would see it, but it honours exclude
# rules, and the shared .git/info/exclude is writable from a candidate. Ask
# for the untracked list without the exclude rules applied.
[ -z "$(git -C "$DIR" ls-files --others -- $AUTHORITY_PATHS)" ] || die "candidate has untracked governance files"

# packed-refs is write-denied to governed sessions below, so automatic
# repacking triggered from inside a candidate would fail mid-session.
# Repacking and maintenance stay human operations in this clone.
git -C "$ROOT" config gc.auto 0

# The project MCP config intentionally uses the portable command `gopls`.
# Make the standard Go bin directory available to either client without
# changing the user's shell configuration.
#
# The build and module caches are resolved here too. `make check` cannot run
# without writing them, and they sit outside the workspace, so a profile that
# only opens workspace roots and temp directories leaves the canonical
# verification command unable to run.
GO_CACHE=
GO_MODCACHE=
if command -v go >/dev/null 2>&1; then
    GO_PATH=$(go env GOPATH 2>/dev/null || true)
    [ -z "$GO_PATH" ] || PATH=$PATH:$GO_PATH/bin
    export PATH
    GO_CACHE=$(go env GOCACHE 2>/dev/null || true)
    GO_MODCACHE=$(go env GOMODCACHE 2>/dev/null || true)
else
    die "go not found; make check cannot run in the candidate"
fi
# These are interpolated into client configuration too, and a value parsed as
# configuration could otherwise introduce keys rather than a path.
for ch in '\' '"' "'" '(' ')' '[' ']' '*' '?' '='; do
    case "$GO_CACHE$GO_MODCACHE$HOME" in
        *"$ch"*) die "an interpolated path contains an unsupported character: $ch" ;;
    esac
done

# Credential stores a governed candidate has no reason to read. Codex grants
# `:root` read through `:workspace` and, unlike Claude Code, carries no
# built-in protection for these: measured, a candidate listed ~/.ssh and read
# ~/.codex/auth.json. Writes were bounded on both clients from the start;
# reads were bounded on neither, and on Codex not at all.
#
# `$HOME` cannot be written into `.codex/config.toml`, which is why this is
# built here rather than declared in the adapter. The Claude side needs no
# equivalent: its settings express the same list with a `~/` prefix.
CREDENTIAL_PATHS=".codex .claude .claude.json .ssh .aws .config/gh .docker/config.json .netrc"

cd "$DIR"

# The worktree guard requires these. A session started without the launcher
# does not carry the runtime main-checkout protections below, so the guard
# refuses mutations there instead of degrading silently, and it authorizes a
# candidate only in the repository the launcher actually verified. Tool
# subprocesses cannot forge them: hooks read the client's own environment, not
# the shell state of a command the agent ran.
DEPMAG_GOVERNED=1
DEPMAG_COMMON_DIR=$COMMON_DIR
export DEPMAG_GOVERNED DEPMAG_COMMON_DIR

# Under the user cache, not the system temp root: a sandboxed session cannot
# write there, whatever TMPDIR names. allowWrite in .claude/settings.json
# names this path; DEPMAG_TMP_ROOT redirects it, which is how the governance
# suite contains what a launch creates inside its own tree. Keep it short:
# macOS's sun_path limit is 104 bytes for a socket under TMPDIR.
DEPMAG_TMP="${DEPMAG_TMP_ROOT:-$HOME/.cache/depmag}/$(basename "$DIR")"
mkdir -p "$DEPMAG_TMP"
TMPDIR=$DEPMAG_TMP
GOTMPDIR=$DEPMAG_TMP
export TMPDIR GOTMPDIR

case "$CLIENT" in
    codex)
        # The main checkout is read-only, but the shared Git directory lives
        # inside it and a linked worktree commits through that directory. A
        # blanket read rule on the repository therefore stops `git commit`.
        # More specific entries override broader ones, so the Git directory is
        # reopened for writing and the files that must not move are pinned
        # back to read inside it. The worktree's own Git directory is named
        # explicitly: a workspace root's `.git` is protected read-only, and
        # for a linked worktree that protection follows the pointer file to
        # the resolved path, which is deeper than the rule above.
        FS="\"$ROOT\"=\"read\",\"$COMMON_DIR\"=\"write\",\"$WORK_GIT\"=\"write\""
        FS="$FS,\"$COMMON_DIR/refs/heads/main\"=\"read\""
        FS="$FS,\"$COMMON_DIR/packed-refs\"=\"read\""
        FS="$FS,\"$COMMON_DIR/config\"=\"read\""
        FS="$FS,\"$COMMON_DIR/hooks\"=\"read\""
        FS="$FS,\"$COMMON_DIR/info/exclude\"=\"read\""
        # HEAD and index are the MAIN checkout's own; a linked worktree uses
        # the copies inside its own Git directory, which stays writable above.
        # Writing these re-points or dirties the main checkout. The acceptance
        # gate refuses both, so this is depth rather than the only stop.
        # `objects/info/alternates` redirects object lookup to a chosen store,
        # and only that one file is pinned: `objects/` itself must stay
        # writable or the candidate cannot commit.
        FS="$FS,\"$COMMON_DIR/HEAD\"=\"read\""
        FS="$FS,\"$COMMON_DIR/index\"=\"read\""
        FS="$FS,\"$COMMON_DIR/objects/info/alternates\"=\"read\""
        # Denied last: a later, more specific entry wins, and these all sit
        # outside every workspace root the profile opened.
        for cred in $CREDENTIAL_PATHS; do
            FS="$FS,\"$HOME/$cred\"=\"none\""
        done
        # Build and module caches sit outside every workspace root.
        [ -z "$GO_CACHE" ] || FS="$FS,\"$GO_CACHE\"=\"write\""
        [ -z "$GO_MODCACHE" ] || FS="$FS,\"$GO_MODCACHE\"=\"write\""
        # Session-only trust, supplied after proving that the candidate's
        # hook/config sources match accepted main.
        exec codex --cd "$DIR" \
            --dangerously-bypass-hook-trust \
            -c "projects={\"$DIR\"={trust_level=\"trusted\"}}" \
            -c 'permissions.depmag_runtime.extends="depmag"' \
            -c "permissions.depmag_runtime.filesystem={$FS}" \
            -c 'default_permissions="depmag_runtime"' \
            "$@"
        ;;
    claude)
        # Sandbox filesystem paths and permission-rule paths use DIFFERENT
        # conventions: a sandbox path is a plain absolute path, while an Edit
        # rule needs // for absolute because a single slash there is relative
        # to the settings source. Both appear below, spelled accordingly.
        #
        # The main checkout is not the working directory, so sandboxed
        # commands cannot write it already. Denying the repository outright
        # would also cover the shared Git directory it contains, and a deny
        # takes precedence over an allow — including the built-in allowance
        # that lets a linked worktree commit. Measured: moving the rule below
        # into this JSON as a `permissions.deny` entry does exactly that, and
        # `git commit` in the candidate fails on `index.lock`. So the denies
        # here name individual paths; `.git/config` and `.git/hooks` are
        # already denied by the sandbox itself. The built-in editing tools are
        # not sandboxed at all, which is what the Edit rule below covers.
        #
        # HEAD and index are the MAIN checkout's own; the candidate uses the
        # copies inside its own Git directory. Only the single `alternates`
        # file is denied, never `objects/`, which the candidate must write.
        RUNTIME_SETTINGS=$(printf '{"sandbox":{"filesystem":{"denyWrite":["%s/refs/heads/main","%s/packed-refs","%s/info/exclude","%s/HEAD","%s/index","%s/objects/info/alternates"]}}}' \
            "$COMMON_DIR" "$COMMON_DIR" "$COMMON_DIR" "$COMMON_DIR" "$COMMON_DIR" "$COMMON_DIR")
        MAIN_EDIT_RULE=Edit\(/${ROOT}/\*\*\)
        # `--disallowedTools` is variadic, so it must not be the last option
        # before "$@": a bare client argument — a prompt — is collected into
        # the rule list instead of reaching the client, which then exits
        # reporting each word as an unknown tool name. Another option
        # terminates the list. `--settings` takes exactly one value, so the
        # client arguments after it are parsed as the client's own.
        # The Chrome integration is another tool-level egress path, and the
        # client offers an explicit switch for it. Passed rather than left
        # unset: a capability that is off because nobody turned it on is not
        # a decision, which is the same reason WebSearch is denied by name.
        exec claude \
            --no-chrome \
            --disallowedTools "$MAIN_EDIT_RULE" \
            --setting-sources project \
            --settings "$RUNTIME_SETTINGS" \
            "$@"
        ;;
esac
