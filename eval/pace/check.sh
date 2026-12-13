#!/bin/bash
# Checks whether PACE offers what the Part C runs need, from a login node:
#
#   eval/pace/check.sh                # report, then submit a 10-minute exclusive test job
#   eval/pace/check.sh --no-submit    # report only
#   PARTITION=<name> eval/pace/check.sh
#
# The job (eval/pace/check.sbatch) writes eval/pace/logs/check-<jobid>.out:
# whether --exclusive was granted, the CPU model and layout, whether pinning
# works, and the core lists the runs would use.
set -uo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root"

section() { printf '\n== %s\n' "$1"; }

section "Login node"
echo "host: $(hostname -f 2>/dev/null || hostname)"
echo "user: $USER"

section "Slurm partitions (name, time limit, CPUs/node, memory MB, features, nodes)"
sinfo -o "%.18P %.12l %.6c %.8m %.30f %.6D %N" 2>&1 | head -40

section "Your accounts and QOS (time limits per job live here on PACE)"
sacctmgr -nP show assoc where user="$USER" format=account,partition,qos 2>&1 | head -20
sacctmgr -nP show qos format=name,maxwall,maxtrespu,maxjobspu 2>&1 | head -20

section "Can a job ask for --exclusive? (dry run; nothing is submitted)"
sbatch --test-only --exclusive -N1 -t 00:10:00 ${PARTITION:+-p "$PARTITION"} --wrap true 2>&1 | head -3
for t in 08:00:00 12:00:00 24:00:00; do
	printf '%s exclusive: ' "$t"
	sbatch --test-only --exclusive -N1 -t "$t" ${PARTITION:+-p "$PARTITION"} --wrap true 2>&1 | head -1
done

section "Tools"
for c in go git python3 taskset numactl lscpu patch; do
	printf '%-8s %s\n' "$c" "$(command -v "$c" || echo MISSING)"
done
go version 2>&1 | head -1
module -t avail go 2>&1 | grep -i '^go' | head -5 || true
GOTOOLCHAIN=go1.26.9 go version 2>&1 | head -1

section "Internet from the login node (needed once, to fetch Go 1.26.9 and modules)"
curl -sS -m 10 -o /dev/null -w 'proxy.golang.org: HTTP %{http_code}\n' https://proxy.golang.org/ 2>&1 | head -1

if [ "${1:-}" != --no-submit ]; then
	section "Submitting the exclusive test job"
	mkdir -p eval/pace/logs
	sbatch ${PARTITION:+-p "$PARTITION"} eval/pace/check.sbatch
	echo "When it finishes: cat eval/pace/logs/check-<jobid>.out"
fi
