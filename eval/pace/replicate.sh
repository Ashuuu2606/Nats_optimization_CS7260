#!/bin/bash
# Run on a PACE login node: prepare dependencies and submit the four jobs.
# --dry-run (or DRYRUN=1) prints the commands without fetching/building/submitting.
set -euo pipefail

usage() {
	cat <<'EOF'
Usage: eval/pace/replicate.sh [--dry-run]

Sets up ../nats-part-b and submits the benchmark, two matrix groups, and Part B.
The second matrix group waits for the first to succeed. Run from a PACE login
node; preparation must finish before disconnecting SSH.

Optional environment settings:
  PARTITION, ACCOUNT, QOS       Slurm allocation settings (cluster defaults otherwise)
  PARTB_DIR                    Part B checkout (default: ../nats-part-b)
  GO_MODULE                    Module to load if go is absent (default: go)
  MATRIX_FIRST_TIME             Default 11:00:00
  MATRIX_SECOND_TIME            Default 13:00:00
  PARTB_TIME, BENCH_TIME         Default 06:00:00 and 03:00:00
  REPS, DUR, REPEATS            Default 10, 5s, 3 (matrix reps/window, Part B reps)
  STOCK_REF, POLICY_REF, POLICY_MERGE, PARTB_REF
                               Source refs; resolved to commits before setup
EOF
}
dry_run=${DRYRUN:-}
case ${1:-} in
	--dry-run) dry_run=1 ;;
	-h|--help) usage; exit 0 ;;
	"") ;;
	*) usage >&2; exit 1 ;;
esac
[ "$#" -le 1 ] || { usage >&2; exit 1; }

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
root=$(git -C "$here" rev-parse --show-toplevel)
cd "$root"
root=$(pwd -P)
export GOTOOLCHAIN=go1.26.9
export REPS=${REPS:-10} DUR=${DUR:-5s} WARMUP=${WARMUP:-2s} PROCS=${PROCS:-4}
export REPEATS=${REPEATS:-3} BURNIN=${BURNIN:-60s}
export PPROF=${PPROF:-1} CALIBRATE=${CALIBRATE:-1} PROBE_CONTROL=1 POLICY=1
export SERVER_N=${SERVER_N:-8} CLIENT_N=${CLIENT_N:-8}
export STOCK_REF=${STOCK_REF:-64dda80}
export POLICY_REF=${POLICY_REF:-origin/part-b-policy}
export POLICY_MERGE=${POLICY_MERGE:-origin/part-a-mechanisms}
export PARTB_REF=${PARTB_REF:-$POLICY_REF}
export PARTB_DIR=${PARTB_DIR:-$root/../nats-part-b}
case $PARTB_DIR in /*) ;; *) PARTB_DIR=$root/$PARTB_DIR ;; esac
# A leftover debug environment must not turn a real job into a dry run or
# replace the policy with unrelated switches.
unset DRYRUN POLICY_ENV PLANS

for value in "$REPS" "$REPEATS" "$SERVER_N" "$CLIENT_N"; do
	[[ $value =~ ^[1-9][0-9]*$ ]] || { echo "repetitions and core counts must be positive integers" >&2; exit 1; }
done
[[ $PROCS =~ ^(0|[1-9][0-9]*)$ ]] && [ "$PROCS" -le "$SERVER_N" ] && [ "$SERVER_N" -ge 8 ] || {
	echo "the cores plan needs SERVER_N >= 8; PROCS must be between 0 and SERVER_N" >&2; exit 1;
}
[[ $DUR =~ ^[1-9][0-9]*s$ ]] && [[ $WARMUP =~ ^[0-9]+s$ ]] || {
	echo "DUR and WARMUP must be whole seconds, e.g. DUR=5s WARMUP=2s" >&2; exit 1;
}
for value in "$PPROF" "$CALIBRATE"; do
	[[ $value =~ ^[01]$ ]] || { echo "PPROF and CALIBRATE must be 0 or 1" >&2; exit 1; }
done

first_plans="headline partA lockfree onetime cores phase jsmqtt"
second_plans="churn full"
first_time=${MATRIX_FIRST_TIME:-11:00:00}
second_time=${MATRIX_SECOND_TIME:-13:00:00}
partb_time=${PARTB_TIME:-06:00:00}
bench_time=${BENCH_TIME:-03:00:00}
slurm=(--chdir="$root" --export=ALL --exclusive --nodes=1)
[ -z "${PARTITION:-}" ] || slurm+=(--partition="$PARTITION")
[ -z "${ACCOUNT:-}" ] || slurm+=(--account="$ACCOUNT")
[ -z "${QOS:-}" ] || slurm+=(--qos="$QOS")

print_command() { printf '%q ' "$@"; printf '\n'; }
if [ -n "$dry_run" ]; then
	echo "Setup: load Go if needed, fetch refs, freeze their commits, then run eval/pace/setup.sh."
	echo "Part B checkout: $PARTB_DIR"
	echo "Matrix: REPS=$REPS DUR=$DUR WARMUP=$WARMUP PROCS=$PROCS PPROF=$PPROF CALIBRATE=$CALIBRATE"
	echo "Part B: REPEATS=$REPEATS; server/client core pools: $SERVER_N/$CLIENT_N"
	print_command env PLANS= sbatch --parsable "${slurm[@]}" --time="$bench_time" "$here/bench.sbatch"
	print_command env PLANS="$first_plans" sbatch --parsable "${slurm[@]}" --time="$first_time" "$here/matrix.sbatch"
	print_command env PLANS="$second_plans" sbatch --parsable "${slurm[@]}" --time="$second_time" --dependency=afterok:FIRST_MATRIX_JOB_ID "$here/matrix.sbatch"
	print_command env PLANS= sbatch --parsable "${slurm[@]}" --time="$partb_time" "$here/part_b.sbatch"
	exit 0
fi

for tool in sbatch squeue python3; do
	command -v "$tool" > /dev/null || { echo "missing $tool: run this on a PACE login node" >&2; exit 1; }
done
# Check this checkout only: independent experiments in another clone can run.
active=$(squeue --noheader --user="${USER:?}" --name=parta-bench,partc-matrix,partb-run --format='%i|%Z|%j')
while IFS='|' read -r job workdir name; do
	if [ -n "$job" ] && [ -d "$workdir" ]; then
		workdir=$(cd "$workdir" && pwd -P)
	fi
	if [ -n "$job" ] && [ "$workdir" = "$root" ]; then
		echo "job $job ($name) is still active in $root; wait before rebuilding its binaries" >&2
		exit 1
	fi
done <<< "$active"
if [ -n "$(git status --porcelain -- server/ main.go go.mod go.sum eval/harness/ \
	eval/build.sh eval/matrix.sh eval/run_all.sh eval/plot.py eval/plot.sh)" ]; then
	echo "measurement source has uncommitted changes; commit them before reproducing measurements" >&2
	exit 1
fi

record_dir=$root/eval/pace/logs/replicate-$(date +%Y%m%d-%H%M%S)-$$
mkdir -p "$record_dir"
job_record=$record_dir/jobs.tsv
printf 'role\tjob_id\tlog\tdependency\n' > "$job_record"
on_exit() {
	local status=$?
	if [ "$status" -ne 0 ]; then
		echo "Launch stopped. Setup and submission records: $record_dir" >&2
		cat "$job_record" >&2
	fi
}
trap on_exit EXIT

# Check resource requests before downloading/building or submitting any jobs.
for spec in "bench|$bench_time|bench.sbatch" "matrix-first|$first_time|matrix.sbatch" \
	"matrix-second|$second_time|matrix.sbatch" "part-b|$partb_time|part_b.sbatch"; do
	IFS='|' read -r role limit script <<< "$spec"
	sbatch --test-only "${slurm[@]}" --time="$limit" "$here/$script" 2>&1 | tee "$record_dir/$role-preflight.log"
done
if ! command -v go > /dev/null; then
	module load "${GO_MODULE:-go}" || { echo "load a Go module (module spider go), then rerun" >&2; exit 1; }
fi
command -v go > /dev/null || { echo "Go is still unavailable after loading its module" >&2; exit 1; }

git fetch -q origin
for key in STOCK_REF POLICY_REF POLICY_MERGE PARTB_REF; do
	ref=${!key}
	commit=$(git rev-parse --verify "$ref^{commit}")
	printf -v "$key" '%s' "$commit"
done
# Compute jobs inherit commit hashes, so later fetches cannot change their builds.
export PACE_SKIP_FETCH=1
"$here/setup.sh" 2>&1 | tee "$record_dir/setup.log"
PARTB_DIR=$(cd "$PARTB_DIR" && pwd -P)

python3 - "$record_dir/run.json" "$root" "$first_time" "$second_time" "$partb_time" "$bench_time" <<'PY'
import json, os, subprocess, sys
from pathlib import Path
keys = ("GOTOOLCHAIN", "STOCK_REF", "POLICY_REF", "POLICY_MERGE", "PARTB_REF", "PARTB_DIR",
        "REPS", "DUR", "WARMUP", "PROCS", "REPEATS", "BURNIN", "PPROF", "CALIBRATE",
        "PROBE_CONTROL", "POLICY", "SERVER_N", "CLIENT_N")
record = {"source_commit": subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip(),
          "source_dir": sys.argv[2], "settings": {k: os.environ[k] for k in keys},
          "time_limits": dict(zip(("matrix_first", "matrix_second", "part_b", "benchmark"), sys.argv[3:]))}
Path(sys.argv[1]).write_text(json.dumps(record, indent=2) + "\n")
PY

submit() {
	local role=$1 limit=$2 script=$3 plans=$4 dependency=${5:-} raw id log
	local args=(--parsable "${slurm[@]}" --time="$limit")
	[ -z "$dependency" ] || args+=(--dependency="$dependency")
	if ! env PLANS="$plans" sbatch "${args[@]}" "$here/$script" > "$record_dir/$role-submission.txt"; then
		echo "$role submission failed" >&2
		return 1
	fi
	raw=$(cat "$record_dir/$role-submission.txt")
	id=${raw%%;*}
	[[ $id =~ ^[0-9]+$ ]] || { echo "unexpected sbatch reply: $raw" >&2; return 1; }
	case $role in bench) log=bench ;; part-b) log=partb ;; *) log=matrix ;; esac
	printf '%s\t%s\t%s\t%s\n' "$role" "$id" "$here/logs/$log-$id.out" "$dependency" >> "$job_record"
	echo "$role submitted as $id" >&2
	printf '%s\n' "$id"
}
bench_job=$(submit bench "$bench_time" bench.sbatch "")
first_job=$(submit matrix-first "$first_time" matrix.sbatch "$first_plans")
second_job=$(submit matrix-second "$second_time" matrix.sbatch "$second_plans" "afterok:$first_job")
partb_job=$(submit part-b "$partb_time" part_b.sbatch "")
echo "All four jobs submitted. You can disconnect from SSH."
cat "$job_record"
echo "Versions and settings: $record_dir/run.json"
echo "Check status: squeue -j $bench_job,$first_job,$second_job,$partb_job"
