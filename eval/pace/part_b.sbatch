#!/bin/bash
#SBATCH -J partb-run
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 06:00:00
#SBATCH -o eval/pace/logs/partb-%j.out
# Krteyu's eval/part-b/run.py on an exclusive node, pinned through
# eval/pace/part_b_pinned.py. Submit from the Part C repository root after
# eval/pace/setup.sh, which checks out part-b-policy in PARTB_DIR:
#
#   sbatch eval/pace/part_b.sbatch
#   sbatch --export=ALL,REPEATS=10 eval/pace/part_b.sbatch
#   sbatch -t 16:00:00 --export=ALL,REPEATS=10,PARTB_RATE=0 eval/pace/part_b.sbatch
#                       # 10 repeats without the 800k msgs/s cap (about 3.3x
#                       # the 3-repeat run's time)
#
# Output: results/part-b-pace/<date>-<jobid>/ (run.py's runs.jsonl, per-run
# JSON and logs, plus pinning.json).
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-.}"
root=$(pwd)
export GOTOOLCHAIN=go1.26.9
command -v go > /dev/null || module load go 2> /dev/null || true

partb=${PARTB_DIR:-$root/../nats-part-b}
[ -f "$partb/eval/part-b/run.py" ] || { echo "no Part B checkout at $partb: run eval/pace/setup.sh" >&2; exit 1; }

echo "node $(hostname -s), job ${SLURM_JOB_ID:-?}, $(lscpu | sed -n 's/^Model name: *//p' | head -1)"
eval "$(python3 -I eval/pace/cpus.py)"
echo "server CPUs: $SERVER_CPUS  harness CPUs: $CLIENT_CPUS"
ulimit -n "$(ulimit -Hn)" 2> /dev/null || true

mkdir -p results/part-b-pace
out=results/part-b-pace/$(date +%Y-%m-%d)-${SLURM_JOB_ID:-local}${PARTB_RATE:+-rate$PARTB_RATE}
echo "repeats ${REPEATS:-3}, rate per connection ${PARTB_RATE:-run.py default (200000)}"
python3 eval/pace/part_b_pinned.py "$partb/eval/part-b/run.py" "$root/$out" --repeats "${REPEATS:-3}"
echo "wrote $out"
