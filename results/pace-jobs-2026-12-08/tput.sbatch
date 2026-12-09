#!/bin/bash
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 16:00:00
set -euo pipefail
cd "$SLURM_SUBMIT_DIR"
export CLIENT_N=8 PLACEMENT=cross   # SERVER_N comes from --export
eval "$(python3 -I eval/pace/shadow/cpus.py --show)"
s=eval/pace/shadow/sweep.py
python3 $s "$OUT" tput --off-below 0.92 --keep-above 0.98
python3 $s "$OUT" tput-report | tee "$OUT/tput-report-p$SERVER_N.md"
