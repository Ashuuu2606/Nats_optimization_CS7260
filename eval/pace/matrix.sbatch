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
# REPS, DUR, PROCS, PPROF, POLICY etc. pass through as for eval/run_all.sh;
# PLACEMENT and TAG as for eval/pace/cpus.py and eval/matrix.sh. NUMA=1 runs
# the conns plan at both placements (eval/pace/followup.sh numa).
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-.}"
export GOTOOLCHAIN=go1.26.9
command -v go > /dev/null || module load go 2> /dev/null || true

echo "node $(hostname -s), job ${SLURM_JOB_ID:-?}, $(lscpu | sed -n 's/^Model name: *//p' | head -1)"
python3 -I eval/pace/cpus.py --show | grep '^#'

# Many client connections under churn.
ulimit -n "$(ulimit -Hn)" 2> /dev/null || true

if [ "${NUMA:-0}" = 1 ]; then
	# NUMA placement: the conns plan with 4 server and 8 harness cores, the
	# harness on the server's NUMA node (TAG=same4) and on another one
	# (TAG=cross4). Needs a node with 12 cores per NUMA node.
	for placement in same cross; do
		export PLACEMENT=$placement SERVER_N=4 CLIENT_N=8
		eval "$(python3 -I eval/pace/cpus.py)"
		echo "PLACEMENT=$placement server CPUs: $SERVER_CPUS  harness CPUs: $CLIENT_CPUS"
		PLANS=conns TAG=${placement}4 CONNS_PROCS=4 eval/run_all.sh
		# The second pass reuses this pass's build.
		export SKIP_BUILD=1
	done
	exit 0
fi

eval "$(python3 -I eval/pace/cpus.py)"
echo "server CPUs: $SERVER_CPUS  harness CPUs: $CLIENT_CPUS"

# Results go to results/part-c as on a laptop; the machine name in each file
# name and the _machine.txt record tell the PACE runs apart.
eval/run_all.sh
