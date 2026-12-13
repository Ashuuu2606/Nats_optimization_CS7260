#!/bin/bash
#SBATCH -J w3-extra
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 05:00:00
set -euo pipefail
cd "$SLURM_SUBMIT_DIR"
export SERVER_N=4 CLIENT_N=8 PLACEMENT=cross
eval "$(python3 -I eval/pace/shadow/cpus.py --show)"
d=eval/pace/shadow/run.py
X="--extra-arms tuned,fast --off-below 0.92 --keep-above 0.98"
python3 $d "$OUT" dry-run $X
python3 $d "$OUT" smoke --rate 20000 $X
touch "$OUT/smoke-passed"
python3 $d "$OUT" pilot --rate 0 $X
RATE=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["recommended_rate_per_publisher"])' "$OUT/pilot-rate.json")
python3 $d "$OUT" qualify --rate "$RATE" $X
python3 $d "$OUT" run --rate "$RATE" --blocks 10 $X
module load python/3.11.9
python3 eval/pace/shadow/report.py "$OUT/runs.jsonl" | tee "$OUT/summary.md"
