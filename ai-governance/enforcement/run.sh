#!/bin/sh
# Runs each client's realisation and fails only when none could be measured.
#
# A check that reports success having measured nothing is the pattern these
# scripts exist to remove. Measuring one client and saying so is not that,
# provided "not installed" can never be read as "held" - which is why the
# summary is written here, in one place, rather than by each realisation.
set -eu

here=$(dirname "$0")
measured=0
for client in codex claude; do
    if "$here/$client.sh"; then
        measured=$((measured + 1))
    else
        status=$?
        [ "$status" = 3 ] || exit "$status"
        echo "    $client: not installed - not measured, and not held"
    fi
done
[ "$measured" -gt 0 ] || {
    echo "enforcement: no supported client is installed, so nothing could be measured" >&2
    exit 1
}
