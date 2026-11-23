#!/bin/bash
#SBATCH -J parta-bench
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 03:00:00
#SBATCH -o eval/pace/logs/bench-%j.out
# Part A's BenchmarkCacheServerChurn on an exclusive node, with the command
# of results/part-a/server_churn.txt. Separate-process mode starts a child
# server on SERVER_CPUS and keeps publishers, subscribers and churn on
# CLIENT_CPUS. Every child reports its actual affinity before timing starts.
#
#   sbatch eval/pace/bench.sbatch
set -euo pipefail
cd "${SLURM_SUBMIT_DIR:-.}"
export GOTOOLCHAIN=go1.26.9
command -v go > /dev/null || module load go 2> /dev/null || true

eval "$(python3 -I eval/pace/cpus.py)"
n=$(python3 -c "import sys; print(sum(int(b or a) - int(a) + 1 for a, _, b in (p.partition('-') for p in sys.argv[1].split(','))))" "$CLIENT_CPUS")
out=results/part-a/server_churn_pace-${SLURM_JOB_ID:-local}
mkdir -p results/part-a
bench_binary=$(mktemp "${TMPDIR:-/tmp}/cache-server-churn.XXXXXX")
trap 'rm -f "$bench_binary"' EXIT
go test -c -o "$bench_binary" ./server/
{
	echo "# BenchmarkCacheServerChurn on PACE"
	echo "# Date:     $(date '+%Y-%m-%d %H:%M %Z')"
	echo "# Machine:  $(lscpu | sed -n 's/^Model name: *//p' | head -1), node $(hostname -s), job ${SLURM_JOB_ID:-?}"
	echo "# Commit:   $(git rev-parse --short HEAD)$(git diff --quiet HEAD -- server/ || echo +dirty)"
	echo "# Pinned:   server on $SERVER_CPUS; clients on $CLIENT_CPUS, client GOMAXPROCS=$n; server GOMAXPROCS equals its pinned CPU count"
	echo "# Mode:     separate processes; config=stock is Part A with switches off, as in the original benchmark"
	echo "# Build:    go test -c -o <test-binary> ./server/"
	echo "# Command:  NATS_CACHE_BENCH_PROCESS=1 SERVER_CPUS=$SERVER_CPUS CLIENT_CPUS=$CLIENT_CPUS GOMAXPROCS=$n taskset -c $CLIENT_CPUS <test-binary> -test.run '^$' -test.bench BenchmarkCacheServerChurn -test.benchtime=2000000x -test.count=10 -test.timeout=0"
	echo
} > "${out}_raw.txt"
NATS_CACHE_BENCH_PROCESS=1 GOMAXPROCS=$n taskset -c "$CLIENT_CPUS" "$bench_binary" \
	-test.run '^$' -test.bench BenchmarkCacheServerChurn \
	-test.benchtime=2000000x -test.count=10 -test.timeout=0 2>&1 | tee -a "${out}_raw.txt"
echo "wrote ${out}_raw.txt (summarize with: benchstat -col /config ${out}_raw.txt)"
