#!/bin/sh
# Shared Claude/Codex PreToolUse guard. It judges geometry, never shell text.
set -eu

# Git resolves its geometry from the environment before the filesystem, so an
# inherited GIT_DIR makes any directory answer as the candidate. The client
# passes its environment to hooks unchanged, and a shell descended from a Git
# hook exports these routinely.
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE \
      GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES \
      GIT_CEILING_DIRECTORIES 2>/dev/null || true

block() {
    echo "Refused: ${1:-this session is not a launched candidate worktree}." >&2
    echo "Governed mutations run only inside a candidate worktree started by" >&2
    echo "ai-governance/scripts/launch.sh. Run Git recovery commands in your own" >&2
    echo "shell, outside the session." >&2
    exit 2
}

# The launcher exports these before starting the client. A session without
# them did not come from the launcher and does not carry the runtime
# main-checkout protections, so it is refused rather than left looking
# governed while running weaker.
[ "${DEPMAG_GOVERNED:-}" = 1 ] || block "no governed-session marker"
command -v git >/dev/null 2>&1 || block "git is not available"

physical_dir() {
    (cd "$1" 2>/dev/null && pwd -P)
}

WORK_GIT=$(git rev-parse --absolute-git-dir 2>/dev/null) || block "not inside a Git repository"
COMMON_DIR=$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || block "cannot resolve the Git directory"
WORK_GIT=$(physical_dir "$WORK_GIT") || block "cannot resolve the Git directory"
COMMON_DIR=$(physical_dir "$COMMON_DIR") || block "cannot resolve the Git directory"
[ -n "$WORK_GIT" ] && [ -n "$COMMON_DIR" ] || block "cannot resolve the Git directory"

# In the main checkout the per-worktree git dir equals the common git dir.
[ "$WORK_GIT" != "$COMMON_DIR" ] || block "this is the main checkout"

# A candidate branch in some other repository is not this repository's
# candidate. The launcher binds the repository it verified.
BOUND=${DEPMAG_COMMON_DIR:-}
[ -n "$BOUND" ] || block "no repository binding"
BOUND=$(physical_dir "$BOUND") || block "the bound repository is unresolvable"
[ "$COMMON_DIR" = "$BOUND" ] || block "this belongs to a different repository"

# Being able to name a worktree's administrative directory is not the same as
# being one: a two-line .git file pointing at it satisfies every check above
# from any directory. Require the registration to point back here.
[ "$(git rev-parse --is-inside-git-dir 2>/dev/null)" = false ] || block "this is inside the Git directory"
case "$WORK_GIT" in
    "$COMMON_DIR"/worktrees/*) ;;
    *) block "this is not a linked worktree of the bound repository" ;;
esac
TOP=$(git rev-parse --show-toplevel 2>/dev/null) || block "no working tree"
TOP=$(physical_dir "$TOP") || block "no working tree"
LINK=$(cat "$WORK_GIT/gitdir" 2>/dev/null) || block "the worktree is not registered"
LINK=$(physical_dir "$(dirname "$LINK")") || block "the worktree registration is stale"
[ "$LINK" = "$TOP" ] || block "the worktree registration names a different directory"

BRANCH=$(git symbolic-ref --quiet --short HEAD 2>/dev/null) || \
    block "HEAD is detached; restore it with: git checkout candidate/<name>"
case "$BRANCH" in
    candidate/*) ;;
    *) block "branch '$BRANCH' is not a candidate branch" ;;
esac

exit 0
