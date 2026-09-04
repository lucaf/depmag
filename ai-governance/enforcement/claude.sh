#!/bin/sh
# The Claude realisation of the enforcement measurement.
#
# Claude Code exposes no way to exercise its sandbox without a session, so the
# measurement is a written procedure - claude.md - carried out by hand. What
# can be automated is whether that measurement still refers to the client that
# is installed. This is that, and nothing more: it does not re-measure, and it
# cannot tell whether the procedure was followed correctly.
set -eu

die() { echo "enforcement/claude: $*" >&2; exit 1; }
RECORD=$(dirname "$0")/claude.measured

# Presence is asked of the system, never inferred from the version output.
# Deriving both from one signal would let a client whose version output stops
# being recognisable fall into the absent case and pass as "not measured".
# Absent is not a failure here; run.sh decides what to do with 3.
command -v claude >/dev/null 2>&1 || exit 3

[ -f "$RECORD" ] || \
    die "no measurement is recorded; run claude.md and record the result"

# Exactly one line, or a refusal. A record that cannot be read is not a record
# with a default value.
field() {
    _v=$(sed -n "s/^$1:[[:space:]]*\\([^[:space:]].*[^[:space:]]\\)[[:space:]]*\$/\\1/p" "$RECORD")
    [ "$(printf '%s' "$_v" | grep -c .)" = 1 ] || return 1
    printf '%s' "$_v"
}
recorded=$(field version) || die "the record does not carry exactly one version"
when=$(field date) || die "the record does not carry exactly one date"
# The date is not the trigger, but a decorative field is still a claim.
case "$when" in
    [0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]) ;;
    *) die "the recorded date '$when' is not YYYY-MM-DD" ;;
esac

installed=$(claude --version 2>/dev/null | awk '{print $1}')
case "$installed" in
    [0-9]*) ;;
    *) die "the installed Claude Code version cannot be read; refusing rather than guessing" ;;
esac

[ "$installed" = "$recorded" ] || die "measured on $recorded, installed is $installed;
  re-run ai-governance/enforcement/claude.md and record what it shows"

echo "OK  enforcement: Claude Code $recorded measured $when, still the installed version"
