#!/bin/bash
#SBATCH --job-name=partb-targeted
#SBATCH --nodes=1
#SBATCH --exclusive
#SBATCH --time=02:00:00
#SBATCH --output=partb-targeted-%j.out

set -euo pipefail
cd "${SLURM_SUBMIT_DIR:?Submit from the repository root}"
study=${STUDY:-reuse}
output=${PARTB_OUTPUT:-"$PWD/pace-$study-${SLURM_JOB_ID:?Run through Slurm}"}
export SERVER_N=4 CLIENT_N=8 GOTOOLCHAIN=go1.26.9
command -v go >/dev/null || module load go
selector=$(mktemp)
trap 'rm -f "$selector"' EXIT
git show 1d02434a471334baded92726539fe59829581c3b:eval/pace/cpus.py > "$selector"
eval "$(python3 "$selector")"
flags=()
if [[ "${QUICK:-0}" == 1 ]]; then
    flags+=(--quick)
fi
python3 -B eval/part-b/pace_followup.py "$output" --study "$study" \
    --wildcard-pairs "${WILDCARD_PAIRS:-500}" "${flags[@]}"
