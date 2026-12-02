#!/bin/bash
# Track B, workload W3: one switch from unique subjects (hostile half) to
# repeated subjects (reuse half), 8 publishers, one svc.> subscriber, no churn,
# no reconnect at the boundary. Compares STOCK, LIVE, SAME-ON and FULL on
# server CPU per delivered message at a matched offered rate.
#
#   eval/stockb/build.sh                  # once: binaries + eval/bin/BUILD.txt
#   eval/stockb/w3.sh smoke               # ~1 min: every arm, 10 s each
#   eval/stockb/w3.sh verify              # each arm's real server env + LIVE switches
#   eval/stockb/w3.sh sat                 # uncapped, short phases: sustainable rates
#   RATE=<per-conn> eval/stockb/w3.sh pilot   # PLAIN-DIAG, full W3: shared reach
#   RATE=<per-conn> eval/stockb/w3.sh blocks  # timed paired blocks (resumable)
#   RATE=<per-conn> eval/stockb/w3.sh probe   # correctness replay, probe on
#   python3 eval/stockb/analyze.py $OUT   # tables
#
# Environment: OUT (results dir), RATE (msgs/s per publisher connection; 8
# connections), POOL (896), BLOCKS (3), FIRST_BLOCK (1), PHASE (45s),
# WARMUP (2s), GAP (seconds idle between runs, 5), ARMS (space-separated).
# Blocks already recorded as complete in $OUT/blocks.jsonl are skipped, so
# rerunning the same command resumes.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
cd "$root"
mode=${1:?usage: w3.sh smoke|verify|sat|pilot|blocks|probe}
OUT=${OUT:-results/stock-b-mba}
B=eval/bin
POOL=${POOL:-896}
BLOCKS=${BLOCKS:-3}
FIRST_BLOCK=${FIRST_BLOCK:-1}
PHASE=${PHASE:-45s}
WARMUP=${WARMUP:-2s}
GAP=${GAP:-5}
CONNS=8
mkdir -p "$OUT/logs"
[ -f "$B/BUILD.txt" ] || { echo "run eval/stockb/build.sh first" >&2; exit 1; }
cp "$B/BUILD.txt" "$OUT/BUILD.txt"

# Arms: name -> binary and switches. The harness strips every NATS_SLC_*
# variable from the inherited environment and passes only these.
FIVE="NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1"
FOUR="NATS_SLC_ADMIT=1,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1"
arm_bin() { case $1 in STOCK) echo "$B/nats-server-stock" ;; *) echo "$B/nats-server-integrated" ;; esac; }
arm_env() {
	case $1 in
	STOCK | PLAIN-DIAG) echo "" ;;
	FULL) echo "$FIVE" ;;
	LIVE) echo "$FOUR,NATS_SLC_POLICY=1" ;;
	SAME-ON) echo "$FOUR" ;;
	*) echo "unknown arm $1" >&2; exit 1 ;;
	esac
}
TIMED_ARMS=(STOCK LIVE SAME-ON FULL)
if [ -n "${ARMS:-}" ]; then read -r -a TIMED_ARMS <<< "$ARMS"; fi

# W3's traffic, identical in every arm.
w3_flags() { # phase dur
	echo "-traffic pub -conns $CONNS -subs 1 -pool $POOL -order cyclic -uniq seq -phase $1 -phasefirst B -dur $2 -warmup $WARMUP -payload 16 -procs 4 -interval 1s"
}

done_already() { # file block arm
	[ -f "$1" ] && python3 - "$1" "$2" "$3" << 'EOF'
import json, sys
f, block, arm = sys.argv[1], int(sys.argv[2]), sys.argv[3]
for line in open(f):
    r = json.loads(line)
    if r.get("block") == block and r.get("arm") == arm and r.get("complete"):
        sys.exit(0)
sys.exit(1)
EOF
}

# run_one <file> <mode> <block> <arm> <position> <seed> <harness flags...>
run_one() {
	local file=$1 m=$2 block=$3 arm=$4 pos=$5 seed=$6
	shift 6
	local log="$OUT/logs/${m}_b${block}_${arm}.log"
	local cmd=("$B/harness" -bin "$(arm_bin "$arm")" -env "$(arm_env "$arm")" -config "$arm" -label "w3-$m"
		-rep "$block" -seed "$seed" -log "$log" "$@")
	pgrep -f "^$B/nats-server" > /dev/null && { echo "a nats-server from $B is still running" >&2; exit 1; }
	echo "$(date +%H:%M:%S) $m block $block pos $pos $arm seed $seed"
	local out rc=0
	out=$(env -u GOMAXPROCS "${cmd[@]}") || rc=$?
	python3 - "$file" "$m" "$block" "$arm" "$pos" "$seed" "$rc" "$log" "$(printf '%q ' "${cmd[@]}")" "$out" << 'EOF'
import json, re, sys
f, m, block, arm, pos, seed, rc, log, cmd, out = sys.argv[1:11]
row = {"mode": m, "block": int(block), "arm": arm, "position": int(pos), "seed": int(seed),
       "exit": int(rc), "cmd": cmd, "log": log}
try:
    row["result"] = json.loads(out.strip().splitlines()[-1])
    row["complete"] = int(rc) == 0
except Exception as e:
    row["complete"] = False
    row["error"] = f"no result: {e}"
# Policy mode switches, from the server log.
sw = []
try:
    for line in open(log):
        mm = re.search(r"\] (\S+ \S+) \[INF\] Match cache policy for account \"([^\"]+)\": (\w+) -> (\w+) \((.*)\)", line)
        if mm:
            sw.append({"ts": mm.group(1), "account": mm.group(2), "from": mm.group(3), "to": mm.group(4), "reason": mm.group(5)})
        elif "Match cache policy" in line:
            sw.append({"line": line.strip()})
except FileNotFoundError:
    pass
row["policy_log"] = sw
with open(f, "a") as fh:
    fh.write(json.dumps(row) + "\n")
print(f"   -> exit {rc}, complete {row['complete']}, policy log lines {len(sw)}")
EOF
	sleep "$GAP"
}

need_rate() { [ -n "${RATE:-}" ] || { echo "set RATE (msgs/s per publisher connection; $CONNS connections)" >&2; exit 1; }; }

case $mode in
smoke)
	for arm in PLAIN-DIAG "${TIMED_ARMS[@]}"; do
		run_one "$OUT/smoke.jsonl" smoke 0 "$arm" 0 7 $(w3_flags 5s 10s) -probe 0
	done
	;;
verify)
	# Reads each arm's server environment while it runs (macOS ps -E), so the
	# record shows the switches the process really had, then checks LIVE's
	# log for policy switches.
	for arm in PLAIN-DIAG "${TIMED_ARMS[@]}"; do
		(
			for _ in $(seq 1 50); do
				pid=$(pgrep -f "^$B/nats-server" | head -1 || true)
				if [ -n "$pid" ]; then
					env_seen=$(ps -E -ww -o command= -p "$pid" | tr ' ' '\n' | grep '^NATS_SLC_' | sort | paste -sd, - || true)
					echo "{\"arm\": \"$arm\", \"pid\": $pid, \"bin\": \"$(ps -o comm= -p "$pid")\", \"server_env\": \"$env_seen\"}" >> "$OUT/verify_env.jsonl"
					break
				fi
				sleep 0.2
			done
		) &
		run_one "$OUT/verify.jsonl" verify 0 "$arm" 0 7 $(w3_flags 8s 16s) -probe 0
		wait
	done
	cat "$OUT/verify_env.jsonl"
	;;
sat)
	# Uncapped publishers, short phases, to find each arm's sustainable
	# delivered rate in each half. Two rounds in rotated order.
	for round in 1 2; do
		arms=("${TIMED_ARMS[@]}")
		n=${#arms[@]}
		for k in $(seq 0 $((n - 1))); do
			arm=${arms[$(((k + round) % n))]}
			done_already "$OUT/sat.jsonl" "$round" "$arm" && continue
			run_one "$OUT/sat.jsonl" sat "$round" "$arm" "$k" $((500 + round)) $(w3_flags 15s 30s) -probe 0
		done
	done
	;;
pilot)
	need_rate
	done_already "$OUT/pilot.jsonl" "$POOL" PLAIN-DIAG ||
		run_one "$OUT/pilot.jsonl" pilot "$POOL" PLAIN-DIAG 0 900 $(w3_flags "$PHASE" 90s) -rate "$RATE" -probe 0
	;;
blocks)
	need_rate
	n=${#TIMED_ARMS[@]}
	for block in $(seq "$FIRST_BLOCK" $((FIRST_BLOCK + BLOCKS - 1))); do
		seed=$((1000 + block))
		for k in $(seq 0 $((n - 1))); do
			arm=${TIMED_ARMS[$(((k + block) % n))]}
			if done_already "$OUT/blocks.jsonl" "$block" "$arm"; then
				echo "block $block $arm already complete, skipping"
				continue
			fi
			run_one "$OUT/blocks.jsonl" blocks "$block" "$arm" "$k" "$seed" $(w3_flags "$PHASE" 90s) -rate "$RATE" -probe 0
		done
	done
	echo "resume or extend: OUT=$OUT RATE=$RATE BLOCKS=<n> FIRST_BLOCK=<next> eval/stockb/w3.sh blocks"
	;;
probe)
	need_rate
	for arm in LIVE "${TIMED_ARMS[@]}"; do
		[ "$arm" = LIVE ] && done_already "$OUT/probe.jsonl" 0 LIVE && continue
		done_already "$OUT/probe.jsonl" 0 "$arm" && continue
		run_one "$OUT/probe.jsonl" probe 0 "$arm" 0 2000 $(w3_flags "$PHASE" 90s) -rate "$RATE" -probe 100
	done
	;;
*)
	echo "unknown mode $mode" >&2
	exit 1
	;;
esac
