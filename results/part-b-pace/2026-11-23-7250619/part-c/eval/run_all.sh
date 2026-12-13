#!/bin/bash
# Runs the whole Part C evaluation in sequence: build, the probe check, every
# plan, and the plots. Leave the machine otherwise idle while it runs.
#
#   eval/run_all.sh                    # REPS=3 DUR=5s: about 4 hours
#   REPS=5 DUR=10s eval/run_all.sh     # about 9 hours
#   PLANS="partA cores" eval/run_all.sh
set -euo pipefail
export REPS=${REPS:-3} DUR=${DUR:-5s}
root=$(git rev-parse --show-toplevel)
cd "$root"
PLANS=${PLANS:-"partA lockfree onetime cores churn phase jsmqtt full"}

eval/build.sh
eval/probe_check.sh
for p in $PLANS; do
	echo "=== $p ($(date '+%H:%M'))" >&2
	eval/matrix.sh "$p"
done
eval/plot.sh results/part-c/"$(date +%Y-%m-%d)"_*.jsonl
echo "done $(date '+%H:%M')" >&2
