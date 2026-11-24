#!/bin/bash
# Runs the whole Part C evaluation in sequence: build, the probe check, every
# plan, and the plots. Leave the machine otherwise idle while it runs, and
# start it under nohup so closing the terminal does not interrupt it:
#
#   nohup eval/run_all.sh > results/part-c/run_all.log 2>&1 &
#   REPS=5 eval/run_all.sh                 # fewer repetitions (default 10)
#   PLANS="partA cores" eval/run_all.sh
#   DRYRUN=1 eval/run_all.sh               # estimated time per plan only
set -euo pipefail
export REPS=${REPS:-10} DUR=${DUR:-5s}
root=$(git rev-parse --show-toplevel)
cd "$root"
PLANS=${PLANS:-"headline partA lockfree onetime cores churn phase jsmqtt full"}

if [ -n "${DRYRUN:-}" ]; then
	for p in $PLANS; do eval/matrix.sh "$p"; done
	exit 0
fi
# Marks the start, so the plots cover this run's results even past midnight.
start=$(mktemp)
trap 'rm -f "$start"' EXIT
# SKIP_BUILD=1 uses eval/bin as built by eval/pace/setup.sh, so jobs on
# several nodes can share one build and run at the same time.
if [ "${SKIP_BUILD:-0}" = 1 ]; then
	for b in harness nats-server-stock nats-server-parta; do
		[ -x "eval/bin/$b" ] || { echo "SKIP_BUILD=1 but eval/bin/$b is missing: run eval/build.sh" >&2; exit 1; }
	done
else
	eval/build.sh
	eval/probe_check.sh
fi
for p in $PLANS; do
	echo "=== $p ($(date '+%H:%M'))" >&2
	eval/matrix.sh "$p"
done
# Results only: not the profiling passes or the calibration records.
files=()
while IFS= read -r f; do
	case $f in *_pprof.jsonl | *_calibration.jsonl | *_reuse.jsonl) ;; *) files+=("$f") ;; esac
done < <(find results/part-c -maxdepth 1 -name '*.jsonl' -newer "$start" | sort)
eval/plot.sh "${files[@]}"
echo "done $(date '+%H:%M')" >&2
