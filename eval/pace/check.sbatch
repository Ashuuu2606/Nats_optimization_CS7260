#!/bin/bash
#SBATCH -J partc-check
#SBATCH -N 1
#SBATCH --exclusive
#SBATCH -t 00:10:00
#SBATCH -o eval/pace/logs/check-%j.out
# Short exclusive job that reports whether the node suits the Part C runs.
# Submitted by eval/pace/check.sh from the repository root.
set -uo pipefail
cd "${SLURM_SUBMIT_DIR:-.}"

section() { printf '\n== %s\n' "$1"; }

section "Job"
echo "node: $(hostname -s)  job: ${SLURM_JOB_ID:-?}  partition: ${SLURM_JOB_PARTITION:-?}"
scontrol show job "${SLURM_JOB_ID:-}" 2>/dev/null | grep -oE 'OverSubscribe=[A-Z]+|NumCPUs=[0-9]+|TimeLimit=[^ ]+' | tr '\n' ' '
echo
echo "(OverSubscribe=NO means --exclusive was granted)"

section "CPU"
lscpu | grep -E '^(Model name|Architecture|CPU\(s\)|On-line|Thread|Core|Socket|NUMA node|L3|CPU max MHz)'
echo "governor: $(cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor 2>/dev/null || echo unknown)"
echo "turbo off: $(cat /sys/devices/system/cpu/intel_pstate/no_turbo 2>/dev/null || echo unknown)"
numactl --hardware 2>/dev/null | head -12 || echo "numactl missing"

section "CPUs this job may use"
echo "nproc: $(nproc)  of $(nproc --all)"
echo "affinity: $(taskset -pc $$)"
echo "cgroup cpuset: $(cat /sys/fs/cgroup/cpuset.cpus.effective 2>/dev/null || cat /sys/fs/cgroup/cpuset/cpuset.cpus 2>/dev/null || echo unknown)"

section "Core lists the runs would use"
python3 -I eval/pace/cpus.py --show || echo "cpus.py failed"

section "Pinning test: two processes on disjoint core lists"
eval "$(python3 -I eval/pace/cpus.py 2>/dev/null)" || true
if [ -n "${SERVER_CPUS:-}" ]; then
	taskset -c "$SERVER_CPUS" sleep 5 & a=$!
	taskset -c "$CLIENT_CPUS" sleep 5 & b=$!
	sleep 1
	echo "server-side process: $(grep Cpus_allowed_list /proc/$a/status)  (want $SERVER_CPUS)"
	echo "client-side process: $(grep Cpus_allowed_list /proc/$b/status)  (want $CLIENT_CPUS)"
	wait
fi

section "Limits and tools"
echo "ulimit -n: $(ulimit -n)  (client churn opens many connections; 65536 or more is comfortable)"
echo "memory: $(awk '/MemTotal/ {printf "%.0f GiB", $2/2^20}' /proc/meminfo)"
for c in go git python3 taskset numactl patch; do
	printf '%-8s %s\n' "$c" "$(command -v "$c" || echo MISSING)"
done
GOTOOLCHAIN=go1.26.9 go version 2>&1 | head -1
echo "internet: $(curl -sS -m 5 -o /dev/null -w 'HTTP %{http_code}' https://proxy.golang.org/ 2>&1 | head -1)"

section "Harness binary present (built by eval/pace/setup.sh)?"
ls -l eval/bin/ 2>/dev/null || echo "no eval/bin yet"
