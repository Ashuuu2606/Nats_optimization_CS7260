#!/bin/bash
# Builds the binaries the harness compares, into eval/bin/:
#   nats-server-stock  from STOCK_REF (default main: stock nats-server at 64dda80)
#   nats-server-parta  from the current working tree (Part A switches, all off by default)
#   harness            the load generator
# Each binary gets a .commit file naming the source commit.
set -euo pipefail
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.26.9}
root=$(git rev-parse --show-toplevel)
cd "$root"
mkdir -p eval/bin
stock_ref=${STOCK_REF:-main}

go build -o eval/bin/harness ./eval/harness
go build -o eval/bin/nats-server-parta .
desc=$(git rev-parse --short HEAD)
git diff --quiet HEAD -- server/ main.go || desc="$desc+dirty"
echo "$desc" > eval/bin/nats-server-parta.commit

wt=$(mktemp -d)
git worktree add -q --detach "$wt" "$stock_ref"
(cd "$wt" && go build -o "$root/eval/bin/nats-server-stock" .)
git -C "$wt" rev-parse --short HEAD > eval/bin/nats-server-stock.commit
git worktree remove --force "$wt"

echo "stock: $(cat eval/bin/nats-server-stock.commit)  parta: $(cat eval/bin/nats-server-parta.commit)  $(go version)"
