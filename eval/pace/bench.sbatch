#!/bin/bash
#SBATCH -J parta-bench
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 03:00:00
#SBATCH -o eval/pace/logs/bench-%j.out
# Part A's BenchmarkCacheServerChurn on an exclusive node, with the command
# of results/part-a/server_churn.txt. The benchmark runs the server and its
# clients in one process, so they cannot be pinned apart; the process is
# pinned to the matrix's server and harness cores together (one thread per
# physical core, one NUMA node where possible), with GOMAXPROCS to match.
#
#   sbatch eval/pace/bench.sbatch
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-.}"
export GOTOOLCHAIN=go1.26.9
command -v go > /dev/null || module load go 2> /dev/null || true

eval "$(python3 -I eval/pace/cpus.py)"
cpus="$SERVER_CPUS,$CLIENT_CPUS"
n=$(python3 -c "import sys; print(sum(int(b or a) - int(a) + 1 for a, _, b in (p.partition('-') for p in sys.argv[1].split(','))))" "$cpus")
out=results/part-a/server_churn_pace-${SLURM_JOB_ID:-local}
mkdir -p results/part-a
{
	echo "# BenchmarkCacheServerChurn on PACE"
	echo "# Date:     $(date '+%Y-%m-%d %H:%M %Z')"
	echo "# Machine:  $(lscpu | sed -n 's/^Model name: *//p' | head -1), node $(hostname -s), job ${SLURM_JOB_ID:-?}"
	echo "# Commit:   $(git rev-parse --short HEAD)$(git diff --quiet HEAD -- server/ || echo +dirty)"
	echo "# Pinned:   taskset -c $cpus, GOMAXPROCS=$n (server and clients share these cores)"
	echo "# Command:  GOMAXPROCS=$n taskset -c $cpus go test ./server/ -run XXX -bench BenchmarkCacheServerChurn -benchtime=2000000x -count=10"
	echo
} > "${out}_raw.txt"
GOMAXPROCS=$n taskset -c "$cpus" go test ./server/ -run XXX -bench BenchmarkCacheServerChurn \
	-benchtime=2000000x -count=10 | tee -a "${out}_raw.txt"
echo "wrote ${out}_raw.txt (summarize with: benchstat -col /config ${out}_raw.txt)"
