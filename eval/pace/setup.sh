#!/bin/bash
# One-time setup on a PACE login node, from the repository root. Compute nodes
# may have no internet, so everything that downloads happens here: Go 1.26.9,
# the Go modules, matplotlib for the plots. Then it builds the binaries and
# checks out Part B for Krteyu's eval/part-b/run.py.
#
#   eval/pace/setup.sh
#   PARTB_DIR=~/scratch/nats-part-b eval/pace/setup.sh
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root"
export GOTOOLCHAIN=go1.26.9

if ! command -v go > /dev/null; then
	# PACE provides Go as a module on most clusters.
	module load go 2> /dev/null || true
fi
command -v go > /dev/null || {
	echo "no go: load a Go module (module avail go) or install Go 1.21+ in ~/go-sdk and put its bin on PATH" >&2
	exit 1
}
echo "go: $(go version)"   # downloads the 1.26.9 toolchain on first use

git fetch -q origin
go mod download
mkdir -p eval/pace/logs results/part-c

eval/build.sh

# Plot environment (eval/plot.sh creates it on first use; do it now, online).
if [ ! -x eval/.venv/bin/python ]; then
	python3 -m venv eval/.venv
	eval/.venv/bin/pip install -q matplotlib
fi

# Part B: a separate checkout of part-b-policy, since run.py builds the
# integrated server from the checkout it lives in.
partb=${PARTB_DIR:-$root/../nats-part-b}
if [ ! -d "$partb" ]; then
	git worktree add -q --detach "$partb" origin/part-b-policy
else
	git -C "$partb" checkout -q --detach origin/part-b-policy
fi
(cd "$partb" && go mod download)
echo "Part B checkout: $partb at $(git -C "$partb" rev-parse --short HEAD)"

echo
echo "Next: eval/pace/check.sh (if not done), then submit the runs; see eval/pace/README.md."
