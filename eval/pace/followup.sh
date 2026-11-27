#!/bin/bash
# Run on a PACE login node: build once, then submit the follow-up experiments
# to the 2026-11-23 run as independent jobs that share that build.
# --dry-run (or DRYRUN=1) prints the commands without building/submitting.
set -euo pipefail

usage() {
	cat <<'EOF'
Usage: eval/pace/followup.sh [--dry-run] [job ...]

Jobs (default: all):
  matched     CPU per operation at 50% and 80% of stock's saturation, next to
              saturation runs (stock's saturation from MATCHED_FROM)
  zipf        Zipf subject popularity, pools of 512 and 16384, with reuse
              distances
  accmix      two accounts at once (reuse-heavy + request/reply or one-time
              heavy) and the mixed microservice workload
  conns8      4, 8 and 16 client connections with 8 server cores
  numa        the conns plan at 4 server and 8 client cores, once on the same
              NUMA node and once across nodes
  rrcontrols  every request/reply workload with a probe-off twin per
              configuration, churn spread over CHURN_CONNS connections
  partb       Part B's attribution study, 10 repeats, without the 800k cap

All matrix plans include parta-nocache (Off from Part A's binary) wherever
they have nocache, and probe-off twins for request/reply and mixed traffic.

Optional environment settings:
  PARTITION, ACCOUNT, QOS       Slurm allocation settings
  REPS, DUR, WARMUP             Default 10, 5s, 2s
  PARTB_REPEATS, PARTB_RATE     Default 10, 0 (0 = no rate cap)
  CHURN_CONNS                   Default 4
  MATCHED_FROM                  Default the recorded 2026-11-23 full plan
  <JOB>_TIME                    Time limits, e.g. MATCHED_TIME=08:00:00
  STOCK_REF, POLICY_REF, POLICY_MERGE, PARTB_REF
                                Default stock from 2026-11-23, policy/Part B
                                8135d59a, Part A merge df904481
EOF
}
dry_run=${DRYRUN:-}
jobs=()
for arg in "$@"; do
	case $arg in
	--dry-run) dry_run=1 ;;
	-h | --help) usage; exit 0 ;;
	matched | zipf | accmix | conns8 | numa | rrcontrols | partb) jobs+=("$arg") ;;
	*) usage >&2; exit 1 ;;
	esac
done
[ "${#jobs[@]}" -gt 0 ] || jobs=(matched zipf accmix conns8 numa rrcontrols partb)

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
root=$(git -C "$here" rev-parse --show-toplevel)
cd "$root"
root=$(pwd -P)
unset DRYRUN POLICY_ENV PLANS TAG PLACEMENT
export GOTOOLCHAIN=go1.26.9
export REPS=${REPS:-10} DUR=${DUR:-5s} WARMUP=${WARMUP:-2s} PROCS=4 BURNIN=${BURNIN:-60s}
export PPROF=${PPROF:-1} CALIBRATE=${CALIBRATE:-1} PROBE_CONTROL=1 POLICY=1 PROBE_TWINS=rr
export CHURN_CONNS=${CHURN_CONNS:-4} SKIP_BUILD=1
export MATCHED_FROM=${MATCHED_FROM:-results/part-c/2026-11-23_IntelRXeonRGold6226CPU2.70GHz-24c_full.jsonl}
export REPEATS=${PARTB_REPEATS:-10} PARTB_RATE=${PARTB_RATE:-0}
export STOCK_REF=${STOCK_REF:-865fba20886603c031ce8eaff6ab82771c21033e}
export POLICY_REF=${POLICY_REF:-8135d59a56fe05ace0492afe50c2044d07b02355}
export POLICY_MERGE=${POLICY_MERGE:-df9044811529b4f5987ca37062bb095d5d2cfe44}
export PARTB_REF=${PARTB_REF:-$POLICY_REF}
export PARTB_DIR=${PARTB_DIR:-$root/../nats-part-b}
[ -f "$MATCHED_FROM" ] || { echo "MATCHED_FROM not found: $MATCHED_FROM" >&2; exit 1; }

# job|script|time|environment for the job
spec() {
	case $1 in
	matched) echo "matrix.sbatch|${MATCHED_TIME:-08:00:00}|PLANS=matched SERVER_N=8 CLIENT_N=8" ;;
	zipf) echo "matrix.sbatch|${ZIPF_TIME:-10:00:00}|PLANS=zipf SERVER_N=8 CLIENT_N=8" ;;
	accmix) echo "matrix.sbatch|${ACCMIX_TIME:-07:00:00}|PLANS=accounts,mixed SERVER_N=8 CLIENT_N=8" ;;
	conns8) echo "matrix.sbatch|${CONNS8_TIME:-04:00:00}|PLANS=conns SERVER_N=8 CLIENT_N=8 CONNS_PROCS=8" ;;
	numa) echo "matrix.sbatch|${NUMA_TIME:-07:00:00}|NUMA=1" ;;
	rrcontrols) echo "matrix.sbatch|${RRCONTROLS_TIME:-11:00:00}|PLANS=rrcontrols SERVER_N=8 CLIENT_N=8" ;;
	partb) echo "part_b.sbatch|${PARTB_TIME:-04:00:00}|SERVER_N=8 CLIENT_N=8" ;;
	esac
}
slurm=(--chdir="$root" --export=ALL --exclusive --nodes=1)
[ -z "${PARTITION:-}" ] || slurm+=(--partition="$PARTITION")
[ -z "${ACCOUNT:-}" ] || slurm+=(--account="$ACCOUNT")
[ -z "${QOS:-}" ] || slurm+=(--qos="$QOS")

if [ -n "$dry_run" ]; then
	echo "Setup: eval/pace/setup.sh with STOCK_REF=$STOCK_REF POLICY_REF=$POLICY_REF POLICY_MERGE=$POLICY_MERGE"
	echo "Matrix: REPS=$REPS DUR=$DUR WARMUP=$WARMUP PROBE_TWINS=rr CHURN_CONNS=$CHURN_CONNS MATCHED_FROM=$MATCHED_FROM"
	echo "Part B: PARTB_REF=$PARTB_REF REPEATS=$REPEATS PARTB_RATE=$PARTB_RATE"
	for j in "${jobs[@]}"; do
		IFS='|' read -r script limit envs <<< "$(spec "$j")"
		printf 'env %s sbatch --parsable %s --time=%s %s\n' "$envs" "${slurm[*]}" "$limit" "$here/$script"
	done
	exit 0
fi

for tool in sbatch python3; do
	command -v "$tool" > /dev/null || { echo "missing $tool: run this on a PACE login node" >&2; exit 1; }
done
if [ -n "$(git status --porcelain -- server/ main.go go.mod go.sum eval/harness/ \
	eval/build.sh eval/matrix.sh eval/run_all.sh eval/plot.py eval/plot.sh eval/pace/)" ]; then
	echo "measurement source has uncommitted changes; commit them first" >&2
	exit 1
fi
active=$(squeue --noheader --user="${USER:?}" --name=partc-matrix,partb-run --format='%i|%Z' || true)
while IFS='|' read -r job workdir; do
	if [ -n "$job" ] && [ -d "$workdir" ] && [ "$(cd "$workdir" && pwd -P)" = "$root" ]; then
		echo "job $job is still active in $root; wait before rebuilding eval/bin" >&2
		exit 1
	fi
done <<< "$active"

record_dir=$root/eval/pace/logs/followup-$(date +%Y%m%d-%H%M%S)-$$
mkdir -p "$record_dir"
for j in "${jobs[@]}"; do
	IFS='|' read -r script limit _ <<< "$(spec "$j")"
	sbatch --test-only "${slurm[@]}" --time="$limit" "$here/$script" 2>&1 | tee "$record_dir/$j-preflight.log"
done

# One build for every job: the matrix jobs run with SKIP_BUILD=1.
for key in STOCK_REF POLICY_REF POLICY_MERGE PARTB_REF; do
	git rev-parse --verify -q "${!key}^{commit}" > /dev/null || git fetch -q origin
done
export PACE_SKIP_FETCH=1
# setup.sh builds eval/bin. The probe check is not rerun: it loads the
# machine, and the probe is unchanged since the recorded run.
"$here/setup.sh" 2>&1 | tee "$record_dir/setup.log"
printf '{"source_commit": "%s", "reps": "%s", "dur": "%s", "partb_repeats": "%s", "partb_rate": "%s", "churn_conns": "%s", "matched_from": "%s", "stock": "%s", "policy": "%s", "policy_merge": "%s", "partb": "%s"}\n' \
	"$(git rev-parse HEAD)" "$REPS" "$DUR" "$REPEATS" "$PARTB_RATE" "$CHURN_CONNS" "$MATCHED_FROM" \
	"$STOCK_REF" "$POLICY_REF" "$POLICY_MERGE" "$PARTB_REF" > "$record_dir/run.json"

printf 'job\tid\n' > "$record_dir/jobs.tsv"
for j in "${jobs[@]}"; do
	IFS='|' read -r script limit envs <<< "$(spec "$j")"
	# Plan lists are written with commas so the settings split on spaces.
	envarr=()
	for kv in $envs; do
		envarr+=("${kv//,/ }")
	done
	id=$(env "${envarr[@]}" sbatch --parsable "${slurm[@]}" --time="$limit" "$here/$script")
	printf '%s\t%s\n' "$j" "${id%%;*}" | tee -a "$record_dir/jobs.tsv"
done
echo "Submitted. Records: $record_dir"
