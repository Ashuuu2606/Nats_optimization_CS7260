#!/bin/bash
# Builds the binaries the harness compares, into eval/bin/:
#   nats-server-stock   from STOCK_REF (default main: stock nats-server at 64dda80)
#   nats-server-parta   from the current working tree (Part A switches, all off by default)
#   nats-server-policy  Part B's policy: POLICY_REF (default origin/part-b-policy) with
#                       POLICY_MERGE (default origin/part-a-mechanisms) merged in, so it
#                       runs on the same Part A code; POLICY_REF= skips it
#   server.test         the server's test binary, for recording calibrateMatchCache's costs
#   harness             the load generator
# Each server binary gets a .commit file naming the source commit.
set -euo pipefail
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.26.9}
root=$(git rev-parse --show-toplevel)
cd "$root"
mkdir -p eval/bin
stock_ref=${STOCK_REF:-main}
policy_ref=${POLICY_REF-origin/part-b-policy}
policy_merge=${POLICY_MERGE:-origin/part-a-mechanisms}

go build -o eval/bin/harness ./eval/harness
go build -o eval/bin/nats-server-parta .
go test -c -o eval/bin/server.test ./server
desc=$(git rev-parse --short HEAD)
git diff --quiet HEAD -- server/ main.go || desc="$desc+dirty"
echo "$desc" > eval/bin/nats-server-parta.commit

wt=$(mktemp -d)
git worktree add -q --detach "$wt" "$stock_ref"
(cd "$wt" && go build -o "$root/eval/bin/nats-server-stock" .)
git -C "$wt" rev-parse --short HEAD > eval/bin/nats-server-stock.commit
git worktree remove --force "$wt"

rm -f eval/bin/nats-server-policy eval/bin/nats-server-policy.commit
if [ -n "$policy_ref" ]; then
	wt=$(mktemp -d)
	git worktree add -q --detach "$wt" "$policy_ref"
	# Merged in the worktree only, without committing.
	if ! git -C "$wt" merge -q --no-commit --no-ff "$policy_merge" > /dev/null 2>&1; then
		git -C "$wt" merge --abort 2> /dev/null || true
		git worktree remove --force "$wt"
		echo "merging $policy_merge into $policy_ref failed; build without the policy with POLICY_REF=" >&2
		exit 1
	fi
	(cd "$wt" && go build -o "$root/eval/bin/nats-server-policy" .)
	echo "$(git rev-parse --short "$policy_ref")+$(git rev-parse --short "$policy_merge")" > eval/bin/nats-server-policy.commit
	git -C "$wt" merge --abort 2> /dev/null || true
	git worktree remove --force "$wt"
fi

echo "stock: $(cat eval/bin/nats-server-stock.commit)  parta: $(cat eval/bin/nats-server-parta.commit)  policy: $(cat eval/bin/nats-server-policy.commit 2> /dev/null || echo none)  $(go version)"
