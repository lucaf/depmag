#!/bin/sh
# Clone the five pilot repositories at their registered commits.
#
#   scripts/clone-pilot.sh DIR
#
# The corpus lives outside this repository: the pinned SHA is what makes the
# pilot reproducible, not the bytes. The table below must match the one in
# docs/implementation/PILOT-REGISTRATION.md. Each repository is fetched at depth
# 1, by SHA, and refused unless HEAD is exactly that commit afterwards.
#
# This performs network access. It is the acquisition step, not the measured
# run, and it primes nothing: module caches for the repositories that do not
# vendor are a separate step recorded in the registration.
set -eu

if [ $# -ne 1 ]; then
	echo "usage: $0 DIR" >&2
	exit 2
fi
dest=$1
mkdir -p "$dest"

while read -r name url sha; do
	dir=$dest/$name
	if [ -e "$dir" ]; then
		echo "clone-pilot: $dir already exists; refusing to reuse it" >&2
		exit 1
	fi
	git init -q "$dir" </dev/null
	git -C "$dir" remote add origin "$url" </dev/null
	if ! git -C "$dir" fetch -q --depth 1 origin "$sha" </dev/null ||
		! git -C "$dir" checkout -q --detach FETCH_HEAD </dev/null; then
		echo "clone-pilot: fetching $name at $sha failed; rerun with an empty DIR" >&2
		exit 1
	fi
	got=$(git -C "$dir" rev-parse HEAD </dev/null)
	if [ "$got" != "$sha" ]; then
		echo "clone-pilot: $name is at $got, registered $sha; rerun with an empty DIR" >&2
		exit 1
	fi
	echo "$name $sha"
done <<EOF
kubernetes https://github.com/kubernetes/kubernetes.git 8a1ebaa4eb27b6ba1cbfab00fd927cd7ea230606
consul https://github.com/hashicorp/consul.git c115f1d08666ccd319ffda35f28adea5e162b7ab
prometheus https://github.com/prometheus/prometheus.git 5a078d9d2e0b9a8342cdd56585306904a409511f
cli https://github.com/cli/cli.git cebba8ca6c71e85a6bbac445de411690802298ac
grpc-go https://github.com/grpc/grpc-go.git d2c52f09240164947994c73e544b697a878cee3c
EOF
