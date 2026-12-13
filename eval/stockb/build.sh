#!/bin/bash
# Track B builds: STOCK from upstream and the integrated build (Part A + Part B
# policy), each from a pinned commit in its own temporary worktree, plus the
# harness from this branch. Writes eval/bin/ and eval/bin/BUILD.txt with the
# commits, toolchain and binary hashes.
#
#   eval/stockb/build.sh
#
# The pinned commits can be overridden with STOCK_SHA / INTEGRATED_SHA.
set -euo pipefail
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.26.9}
STOCK_SHA=${STOCK_SHA:-64dda80fdd87b41b2afcdc5faf5d846db6c189b0}
INTEGRATED_SHA=${INTEGRATED_SHA:-8135d59a56fe05ace0492afe50c2044d07b02355}
PARTA_SHA=df9044811529b4f5987ca37062bb095d5d2cfe44

root=$(git rev-parse --show-toplevel)
cd "$root"
mkdir -p eval/bin
git cat-file -e "$STOCK_SHA^{commit}" 2> /dev/null || git fetch -q origin
git cat-file -e "$INTEGRATED_SHA^{commit}" || { echo "missing $INTEGRATED_SHA; git fetch origin part-b-policy" >&2; exit 1; }
git merge-base --is-ancestor "$PARTA_SHA" "$INTEGRATED_SHA" || { echo "$INTEGRATED_SHA does not contain Part A $PARTA_SHA" >&2; exit 1; }

build_at() { # sha out
	local wt
	wt=$(mktemp -d)
	git worktree add -q --detach "$wt" "$1"
	if ! git -C "$wt" diff --quiet HEAD; then
		echo "worktree at $1 is dirty" >&2
		exit 1
	fi
	(cd "$wt" && go build -o "$root/eval/bin/$2" .)
	git worktree remove --force "$wt"
}

build_at "$STOCK_SHA" nats-server-stock
build_at "$INTEGRATED_SHA" nats-server-integrated
go build -o eval/bin/harness ./eval/harness

harness_sha=$(git rev-parse HEAD)
git diff --quiet HEAD -- eval/harness || harness_sha="$harness_sha+dirty"
{
	echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "host: $(hostname -s) $(sysctl -n machdep.cpu.brand_string 2> /dev/null) $(sysctl -n hw.ncpu 2> /dev/null) cpus $(sw_vers -productVersion 2> /dev/null)"
	echo "toolchain: $(go version)"
	echo "build: go build -o <bin> . (default release options, no -race, no -trimpath)"
	echo "stock_sha: $STOCK_SHA"
	echo "integrated_sha: $INTEGRATED_SHA (contains Part A $PARTA_SHA)"
	echo "harness_sha: $harness_sha"
	for b in nats-server-stock nats-server-integrated harness; do
		echo "sha256 $b: $(shasum -a 256 eval/bin/$b | cut -d' ' -f1)"
	done
} | tee eval/bin/BUILD.txt
