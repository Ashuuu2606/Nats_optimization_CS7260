#!/bin/bash
#SBATCH -J shadow-w3
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 05:00:00
#SBATCH -o shadow-w3-%j.out
set -euo pipefail

cd "${SLURM_SUBMIT_DIR:-.}"
export GOTOOLCHAIN=go1.26.9
command -v go >/dev/null || module load go
export SERVER_N=4 CLIENT_N=${CLIENT_N:-8} PLACEMENT=${PLACEMENT:-cross}
if [[ -z ${SERVER_CPUS:-} || -z ${CLIENT_CPUS:-} ]]; then
    eval "$(python3 -I eval/pace/shadow/cpus.py --show)"
fi

driver=eval/pace/shadow/run.py
out=${OUT:-"$PWD/results/shadow-w3-${SLURM_JOB_ID}"}
mkdir -p "$out"
if [[ ! -f "$out/provenance.json" ]]; then
    python3 "$driver" "$out" build
fi
if [[ ! -f "$out/smoke-passed" ]]; then
    python3 "$driver" "$out" dry-run
    python3 "$driver" "$out" smoke --rate "${SMOKE_RATE:-20000}"
    touch "$out/smoke-passed"
fi
if [[ -z ${RATE:-} ]]; then
    if [[ ! -f "$out/pilot-rate.json" ]]; then
        python3 "$driver" "$out" pilot --rate "${PILOT_RATE:-0}"
    fi
    RATE=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["recommended_rate_per_publisher"])' "$out/pilot-rate.json")
fi
if [[ ! -f "$out/qualified-rate.json" ]]; then
    python3 "$driver" "$out" qualify --rate "$RATE"
fi
python3 "$driver" "$out" run --rate "$RATE" --blocks "${BLOCKS:-10}"
python3 eval/pace/shadow/report.py "$out/runs.jsonl" | tee "$out/summary.md"
