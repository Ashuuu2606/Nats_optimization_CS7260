#!/bin/bash
#SBATCH -J partc-matrix
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 12:00:00
#SBATCH -o eval/pace/logs/matrix-%j.out
# The Part C matrix on an exclusive node, server and harness pinned to
# separate physical cores (eval/pace/cpus.py). Submit from the repository
# root after eval/pace/setup.sh; set the time to the DRYRUN estimate plus a
# margin, within the cluster's limit:
#
#   sbatch -t 12:00:00 --export=ALL,PLANS="headline partA lockfree onetime cores phase jsmqtt" eval/pace/matrix.sbatch
#   sbatch -t 12:00:00 --export=ALL,PLANS="churn full" eval/pace/matrix.sbatch
#   DRYRUN=1 PLANS="churn full" eval/run_all.sh     # estimate first (on the login node)
#
# REPS, DUR, PROCS, PPROF, POLICY etc. pass through as for eval/run_all.sh.
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-.}"
export GOTOOLCHAIN=go1.26.9
command -v go > /dev/null || module load go 2> /dev/null || true

echo "node $(hostname -s), job ${SLURM_JOB_ID:-?}, $(lscpu | sed -n 's/^Model name: *//p' | head -1)"
python3 -I eval/pace/cpus.py --show | grep '^#'
eval "$(python3 -I eval/pace/cpus.py)"
echo "server CPUs: $SERVER_CPUS  harness CPUs: $CLIENT_CPUS"

# Many client connections under churn.
ulimit -n "$(ulimit -Hn)" 2> /dev/null || true

# Results go to results/part-c as on a laptop; the machine name in each file
# name and the _machine.txt record tell the PACE runs apart.
eval/run_all.sh
