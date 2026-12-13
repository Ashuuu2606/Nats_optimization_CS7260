#!/bin/bash
# Runs a plan of workloads x configurations x repetitions with the harness and
# writes results/part-c/<date>_<host>_<plan>.jsonl (one line per run) and a
# .md with the header (machine, commits, command) and the median tables.
#
#   eval/build.sh                     # once, and after changing the server
#   eval/matrix.sh lockfree           # REPS=10 DUR=10s by default
#   REPS=3 DUR=5s eval/matrix.sh full
#   DRYRUN=1 eval/matrix.sh full      # runs and estimated time only
#
# Repetitions are the outer loop, so slow drift of the machine spreads over
# all configurations instead of biasing one, and the configuration order
# rotates by one each repetition, so no configuration always runs first or
# right after the same neighbour.
#
# Besides the plan's configurations, every plan runs:
#   - parta-off, Part A with every switch off: the baseline for mechanisms,
#     since Part A's struct layout alone changes throughput (docs/part-a.md);
#   - stock-noprobe, stock without the correctness probe, a control for the
#     probe's cost (PROBE_CONTROL=0 to skip);
#   - parta-nocache, Part A's binary with the shared cache off (Part A's Off
#     mode), next to nocache wherever a plan has it, so Off and the caching
#     modes come from the same binary (SAME_BINARY_OFF=0 to skip);
#   - with PROBE_TWINS=rr (the default), a probe-off twin <config>-noprobe of
#     every configuration for request/reply and mixed workloads; all for
#     every workload, 0 for none;
#   - policy, Part B's adaptive policy, if eval/bin/nats-server-policy exists
#     (POLICY=0 to skip). POLICY_ENV=<switches> instead runs the policy as
#     switches of nats-server-parta, as before.
# Before the runs, calibrateMatchCache's costs are recorded per Part A
# configuration (<stem>_calibration.jsonl; CALIBRATE=0 to skip). After them, a
# profiling pass runs each workload and configuration once more with pprof
# (<stem>_pprof/ and <stem>_pprof.jsonl, not part of the results; PPROF=0 to
# skip).
set -euo pipefail
# macOS: keep the machine from idle-sleeping for the whole plan. A run during
# sleep stalls for minutes (seen 2026-11-22: a 5 s run took 9 min).
if [ "$(uname)" = Darwin ] && [ -z "${MATRIX_CAFFEINATED:-}" ] && command -v caffeinate > /dev/null; then
	MATRIX_CAFFEINATED=1 exec caffeinate -i "$0" "$@"
fi
plan=${1:?usage: matrix.sh smoke|headline|lockfree|jsmqtt|full|partA|churn|cores|onetime|phase|matched|conns|accounts|zipf|mixed|rrcontrols}
REPS=${REPS:-10}
DUR=${DUR:-10s}
WARMUP=${WARMUP:-2s}
PROCS=${PROCS:-4}
[[ $REPS =~ ^[0-9]+$ ]] || { echo "REPS must be a number, got '$REPS'" >&2; exit 1; }
for v in "$DUR" "$WARMUP"; do
	[[ $v =~ ^[0-9]+s$ ]] || { echo "DUR and WARMUP must be whole seconds like 10s, got '$v'" >&2; exit 1; }
done
root=$(git rev-parse --show-toplevel)
cd "$root"
B=eval/bin

# name|binary|cache switches|extra harness flags
C_STOCK="stock|$B/nats-server-stock||"
C_STOCK_NOPROBE="stock-noprobe|$B/nats-server-stock||-probe 0"
C_LOCKFREE_NOPROBE="lockfree-noprobe|$B/nats-server-parta|NATS_SLC_LOCKFREE=1|-probe 0"
C_PARTA_OFF="parta-off|$B/nats-server-parta||"
C_NOCACHE="nocache|$B/nats-server-stock||-nocache"
C_PARTA_NOCACHE="parta-nocache|$B/nats-server-parta||-nocache"
C_LOCKFREE="lockfree|$B/nats-server-parta|NATS_SLC_LOCKFREE=1|"
C_ADMIT="admit|$B/nats-server-parta|NATS_SLC_ADMIT=1|"
C_DENSE="dense|$B/nats-server-parta|NATS_SLC_INDEX=dense|"
C_TRIE="trie|$B/nats-server-parta|NATS_SLC_INDEX=trie|"
C_TRIE_SELRB="trie+selrb|$B/nats-server-parta|NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1|"
C_LFU="lfu|$B/nats-server-parta|NATS_SLC_EVICT=lfu|"
C_ADMIT_LOCKFREE="admit+lockfree|$B/nats-server-parta|NATS_SLC_ADMIT=1,NATS_SLC_LOCKFREE=1|"
C_ALL="admit+trie+selrb+lockfree|$B/nats-server-parta|NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1|"
C_ALL_OPTSTORE="admit+trie+selrb+lockfree+optstore|$B/nats-server-parta|NATS_SLC_ADMIT=1,NATS_SLC_INDEX=trie,NATS_SLC_SELRB=1,NATS_SLC_LOCKFREE=1,NATS_SLC_OPTSTORE=1|"

# label|harness flags
W_RR="rr|-traffic reqrep -inflight 32"
W_RR_W1K="rr-wchurn1k|-traffic reqrep -inflight 32 -wchurn 1000"
W_RR_W10K="rr-wchurn10k|-traffic reqrep -inflight 32 -wchurn 10000"
W_RR_L10K="rr-lchurn10k|-traffic reqrep -inflight 32 -lchurn 10000"
W_RR_C500="rr-cchurn500|-traffic reqrep -inflight 32 -cchurn 500"
W_RR_OLD="rr-oldreq|-traffic reqrep -inflight 32 -oldreq"
W_PUB0="pub-nosub|-traffic pub -subs 0"
W_PUB0_L10K="pub-nosub-lchurn10k|-traffic pub -subs 0 -lchurn 10000"
W_PUB8_L10K="pub-8sub-lchurn10k|-traffic pub -subs 8 -lchurn 10000"
W_PUB_OT="pub-onetime50|-traffic pub -subs 0 -onetime 0.5"
W_PUB_HC_W1K="pub-highcard-wchurn1k|-traffic pub -subs 0 -pool 0 -wchurn 1000"
W_JS="js-ack|-traffic js -consumers 4"
W_JS_W1K="js-ack-wchurn1k|-traffic js -consumers 4 -wchurn 1000"
W_JS_FILE="js-ack-file|-traffic js -consumers 4 -jsstorage file"
W_MQTT0="mqtt-qos0|-traffic mqtt -conns 8 -subs 4"
W_MQTT1="mqtt-qos1|-traffic mqtt -conns 32 -subs 4 -mqttqos 1"
W_MQTT0_S="mqtt-qos0-sess200|-traffic mqtt -conns 8 -subs 4 -mqttchurn 200"

case $plan in
smoke)
	REPS=${SMOKE_REPS:-1} DUR=2s WARMUP=1s BURNIN=${BURNIN:-0}
	configs=("$C_STOCK" "$C_LOCKFREE")
	workloads=("$W_RR_W1K" "$W_PUB0") ;;
headline)
	# Part A's headline: four publishers, no subscribers, all cores to the
	# server; stock 14.1M and lockfree 40.9M msgs/s in process. Recorded here
	# end to end, with and without the probe, and with 10k literal churn/s.
	configs=("$C_STOCK" "$C_LOCKFREE" "$C_LOCKFREE_NOPROBE")
	workloads=("headline-pub-nosub|-traffic pub -subs 0 -procs 0"
		"headline-pub-nosub-lchurn10k|-traffic pub -subs 0 -lchurn 10000 -procs 0") ;;
lockfree)
	# Part A's suggestion: NATS_SLC_LOCKFREE against stock on request-reply
	# and churn, with Part A's no-subscriber case as a reference point.
	configs=("$C_STOCK" "$C_PARTA_OFF" "$C_LOCKFREE" "$C_NOCACHE")
	workloads=("$W_RR" "$W_RR_W1K" "$W_RR_W10K" "$W_RR_L10K" "$W_RR_C500" "$W_RR_OLD" "$W_PUB0" "$W_PUB0_L10K" "$W_PUB8_L10K") ;;
full)
	configs=("$C_STOCK" "$C_PARTA_OFF" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_DENSE" "$C_TRIE" "$C_TRIE_SELRB" "$C_LFU" "$C_ADMIT_LOCKFREE" "$C_ALL")
	workloads=("$W_RR" "$W_RR_W1K" "$W_RR_W10K" "$W_RR_C500" "$W_RR_OLD" "$W_PUB0" "$W_PUB0_L10K" "$W_PUB8_L10K" "$W_PUB_OT" "$W_PUB_HC_W1K" "$W_JS" "$W_JS_W1K" "$W_MQTT0" "$W_MQTT1" "$W_MQTT0_S") ;;
jsmqtt)
	configs=("$C_STOCK" "$C_PARTA_OFF" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_TRIE_SELRB")
	workloads=("$W_JS" "$W_JS_W1K" "$W_JS_FILE" "$W_MQTT0" "$W_MQTT1" "$W_MQTT0_S") ;;

# Sweeps. Labels are <family>@<value>, which eval/plot.py draws as one line
# per configuration against the swept value. A -procs or -dur in the
# workload flags overrides PROCS and DUR, since later flags win.
partA)
	# Like-for-like check of Part A's server_churn table: 4 publishers,
	# 0, 1 or 8 subscriber connections, literal churn, all cores to the server.
	configs=("$C_STOCK" "$C_PARTA_OFF" "$C_LOCKFREE")
	workloads=()
	for s in 0 1 8; do for c in 0 1000 10000; do
		workloads+=("partA-sub$s@$c|-traffic pub -subs $s -lchurn $c -procs 0")
	done; done ;;
churn)
	# CHURN_CONNS connections share each churn rate, so the 10k and 20k
	# targets are not capped by one connection (1 = as recorded 2026-11-23).
	# Compare configurations at the applied rate (sub_changes_per_s).
	configs=("$C_STOCK" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_TRIE" "$C_TRIE_SELRB" "$C_ALL")
	workloads=()
	cc="-churnconns ${CHURN_CONNS:-4}"
	for c in 0 100 1000 5000 10000 20000; do
		workloads+=("rr-wchurn@$c|-traffic reqrep -inflight 32 -wchurn $c $cc")
		workloads+=("pub8-wchurnmatch@$c|-traffic pub -subs 8 -wchurn $c -wchurnmatch $cc")
		workloads+=("pub8-lchurn@$c|-traffic pub -subs 8 -lchurn $c $cc")
	done
	for c in 0 50 200 500 1000; do
		workloads+=("rr-cchurn@$c|-traffic reqrep -inflight 32 -cchurn $c")
	done ;;
cores)
	configs=("$C_STOCK" "$C_PARTA_OFF" "$C_NOCACHE" "$C_LOCKFREE")
	workloads=()
	for p in 1 2 4 8; do
		workloads+=("rr-cores@$p|-traffic reqrep -inflight 32 -procs $p")
		workloads+=("pub0-cores@$p|-traffic pub -subs 0 -procs $p")
		workloads+=("pub8-lchurn10k-cores@$p|-traffic pub -subs 8 -lchurn 10000 -procs $p")
	done ;;
onetime)
	configs=("$C_STOCK" "$C_NOCACHE" "$C_ADMIT" "$C_LOCKFREE" "$C_ADMIT_LOCKFREE" "$C_LFU")
	workloads=()
	for f in 0 0.1 0.3 0.5 0.7 0.9; do
		workloads+=("pub0-onetime@$f|-traffic pub -subs 0 -onetime $f")
	done ;;
phase)
	# Steady (A) and hostile (B: churn, new subjects) phases of 5 s with a
	# time series. With POLICY_ENV set (e.g. POLICY_ENV=NATS_SLC_POLICY=1 once
	# Part B lands), the adaptive policy runs as configuration "policy".
	configs=("$C_STOCK" "$C_NOCACHE" "$C_TRIE_SELRB" "$C_ALL")
	workloads=("phase-pub|-traffic pub -subs 4 -wchurn 5000 -cchurn 200 -phase 5s -interval 500ms -dur 40s"
		"phase-rr|-traffic reqrep -inflight 32 -wchurn 5000 -cchurn 200 -phase 5s -interval 500ms -dur 40s") ;;
matched)
	# Efficiency at matched offered load: each base workload at saturation
	# (<base>-sat) and open loop at 50% and 80% of stock's saturation
	# (<base>-load@0.5, @0.8), split over the workload's 4 connections.
	# Compare CPU ns/op only where every configuration carried the offered
	# load (the .md's "Matched offered load" table). Stock's saturation comes
	# from MATCHED_FROM, a result file of the same workloads on the same
	# machine type (default: the newest *_full.jsonl in OUTDIR).
	configs=("$C_STOCK" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_ADMIT_LOCKFREE" "$C_ALL")
	if [ -z "${MATCHED_FROM:-}" ]; then
		MATCHED_FROM=$(ls -t "${OUTDIR:-results/part-c}"/*_full.jsonl 2> /dev/null | grep -v _pprof | head -1 || true)
	fi
	[ -f "${MATCHED_FROM:-}" ] || { echo "matched: set MATCHED_FROM to a result file with stock runs of rr, rr-wchurn1k, pub-nosub, pub-onetime50 and pub-8sub-lchurn10k" >&2; exit 1; }
	echo "matched: stock saturation from $MATCHED_FROM" >&2
	workloads=()
	for base in "$W_RR" "$W_RR_W1K" "$W_PUB0" "$W_PUB_OT" "$W_PUB8_L10K"; do
		IFS='|' read -r label wflags <<< "$base"
		if [ -x "$B/harness" ]; then
			sat=$("$B/harness" median -label "$label" -config "${MATCHED_REF:-stock}" "$MATCHED_FROM")
		else
			sat=100000 # DRYRUN before eval/build.sh: the estimate only
		fi
		workloads+=("$label-sat|$wflags")
		for f in 0.5 0.8; do
			workloads+=("$label-load@$f|$wflags -rate $(awk -v s="$sat" -v f="$f" 'BEGIN { printf "%d", s * f / 4 + 0.5 }')")
		done
	done ;;
conns)
	# More publisher and requester connections with every server core, so
	# the 8-core points are not limited by 4 client connections. Placement
	# is the job's: run once with PLACEMENT=same and once with
	# PLACEMENT=cross (eval/pace/cpus.py), with TAG=same / TAG=cross.
	configs=("$C_STOCK" "$C_NOCACHE" "$C_LOCKFREE")
	workloads=()
	p=${CONNS_PROCS:-8}
	for n in 4 8 16; do
		workloads+=("pub0-conns@$n|-traffic pub -subs 0 -conns $n -procs $p")
		workloads+=("pub8-lchurn10k-conns@$n|-traffic pub -subs 8 -lchurn 10000 -churnconns 4 -conns $n -procs $p")
		workloads+=("rr-conns@$n|-traffic reqrep -inflight 32 -conns $n -procs $p")
	done ;;
accounts)
	# Two accounts at once: A reuse-heavy (pool subjects, 8 subscribers),
	# B request/reply or one-time heavy, against each alone. Churn and the
	# probe run in A. The .md has a per-account table.
	configs=("$C_STOCK" "$C_PARTA_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_ADMIT_LOCKFREE")
	workloads=("acct-reuse+rr|-traffic pub -subs 8 -acctb traffic=reqrep,inflight=32"
		"acct-reuse+onetime90|-traffic pub -subs 8 -acctb traffic=pub,subs=0,onetime=0.9"
		"acct-reuse+rr-ratelimited|-traffic pub -subs 8 -rate 250000 -acctb traffic=reqrep,inflight=32"
		"acct-reuse-alone|-traffic pub -subs 8 -accounts"
		"acct-reuse-alone-ratelimited|-traffic pub -subs 8 -rate 250000 -accounts"
		"acct-rr-alone|-traffic reqrep -inflight 32 -accounts"
		"acct-onetime90-alone|-traffic pub -subs 0 -onetime 0.9 -accounts") ;;
zipf)
	# Zipf subject popularity (exponent 0 = uniform, 1.1, 1.5) over a pool
	# that fits the 1024-entry cache (512) and one that does not (16384).
	# Reuse distances are recorded in a separate pass (REUSE).
	configs=("$C_STOCK" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_LFU" "$C_ADMIT_LOCKFREE")
	workloads=()
	for n in 512 16384; do for z in 0 1.1 1.5; do
		workloads+=("pub0-zipf-pool$n@$z|-traffic pub -subs 0 -pool $n -zipf $z")
		workloads+=("pub8-zipf-pool$n@$z|-traffic pub -subs 8 -pool $n -zipf $z")
		workloads+=("rr-zipf-svc$n@$z|-traffic reqrep -inflight 32 -services $n -zipf $z")
	done; done ;;
rrcontrols)
	# Every request/reply workload of the lockfree, full and churn plans,
	# each configuration next to its probe-off twin (PROBE_TWINS=rr), and
	# churn shared by CHURN_CONNS connections so high targets are reached.
	configs=("$C_STOCK" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_TRIE_SELRB" "$C_ALL")
	cc="-churnconns ${CHURN_CONNS:-4}"
	workloads=("$W_RR" "$W_RR_W1K $cc" "$W_RR_W10K $cc" "$W_RR_L10K $cc" "$W_RR_C500" "$W_RR_OLD")
	for c in 0 100 1000 5000 10000 20000; do
		workloads+=("rr-wchurn@$c|-traffic reqrep -inflight 32 -wchurn $c $cc")
	done
	for c in 0 50 200 500 1000; do
		workloads+=("rr-cchurn@$c|-traffic reqrep -inflight 32 -cchurn $c")
	done ;;
mixed)
	# A microservice account: request/reply on 512 services with Zipf 1.1
	# popularity, plus 40k events/s fanned out to 4 subscribers, with and
	# without client and wildcard churn.
	configs=("$C_STOCK" "$C_NOCACHE" "$C_LOCKFREE" "$C_ADMIT" "$C_ADMIT_LOCKFREE" "$C_TRIE_SELRB" "$C_ALL")
	m="-traffic mixed -inflight 32 -zipf 1.1 -subs 4 -evconns 2 -evrate 20000"
	workloads=("mixed|$m" "mixed-cchurn200|$m -cchurn 200" "mixed-wchurn1k|$m -wchurn 1000 -churnconns 2" "mixed-oldreq|$m -oldreq") ;;
*)
	echo "unknown plan $plan" >&2; exit 1 ;;
esac
# add_config appends a configuration unless one of that name is already in.
add_config() {
	local c
	for c in "${configs[@]}"; do
		[ "${c%%|*}" = "${1%%|*}" ] && return
	done
	configs+=("$1")
}
# Compare optimistic stores with the existing combined configuration, and
# include the new combination in every follow-up matrix plan.
case $plan in
full | churn | phase | matched | conns | accounts | zipf | rrcontrols | mixed)
	add_config "$C_ALL_OPTSTORE" ;;
esac
# The baseline right after stock, then the controls and the policy.
if [ "$plan" != smoke ]; then
	rest=("${configs[@]:1}")
	configs=("${configs[0]}")
	add_config "$C_PARTA_OFF"
	for c in "${rest[@]}"; do add_config "$c"; done
	[ "${PROBE_CONTROL:-1}" = 0 ] || add_config "$C_STOCK_NOPROBE"
	if [ "${SAME_BINARY_OFF:-1}" != 0 ]; then
		for c in "${configs[@]}"; do
			[ "${c%%|*}" = nocache ] && { add_config "$C_PARTA_NOCACHE"; break; }
		done
	fi
fi
if [ -n "${POLICY_ENV:-}" ]; then
	add_config "policy|$B/nats-server-parta|$POLICY_ENV|"
elif [ "${POLICY:-1}" != 0 ] && [ "$plan" != smoke ] && [ -x "$B/nats-server-policy" ]; then
	add_config "policy|$B/nats-server-policy|NATS_SLC_POLICY=1|"
fi
PPROF=${PPROF:-1}
CALIBRATE=${CALIBRATE:-1}
# Reuse distances of the generated subject streams, in a separate pass
# (default on for the plans with skewed or multi-account subject streams).
case $plan in zipf | mixed | accounts) REUSE=${REUSE:-1} ;; *) REUSE=${REUSE:-0} ;; esac

# Probe-off twins: <config>-noprobe for workloads that PROBE_TWINS selects.
PROBE_TWINS=${PROBE_TWINS:-rr}
[ "$plan" != smoke ] || PROBE_TWINS=0
twins_for() { # workload flags -> 0/1
	case $PROBE_TWINS in
	all) return 0 ;;
	rr) [[ " $1 " =~ (-traffic\ (reqrep|mixed)|traffic=(reqrep|mixed)) ]] ;;
	*) return 1 ;;
	esac
}
# wconfigs <workload flags>: the configurations a workload runs, in plan
# order, each probed configuration followed by its twin when selected.
wconfigs() {
	local c name bin env extra seen=" "
	wc=()
	for c in "${configs[@]}"; do
		seen+="${c%%|*} "
	done
	for c in "${configs[@]}"; do
		wc+=("$c")
		IFS='|' read -r name bin env extra <<< "$c"
		if twins_for "$1" && [[ $name != *-noprobe && $extra != *"-probe 0"* && $seen != *" $name-noprobe "* ]]; then
			wc+=("$name-noprobe|$bin|$env|$extra -probe 0")
		fi
	done
}

if [ -n "${DRYRUN:-}" ]; then
	# Estimate: warm-up + window + about 1.5 s of setup per run (windows
	# overridden in workload flags, e.g. the phase plan's -dur 40s, counted).
	secs=0 runs=0 twins=0
	for w in "${workloads[@]}"; do
		d=$(sed -n 's/.*-dur \([0-9]*\)s.*/\1/p' <<< "${w#*|}")
		wconfigs "${w#*|}"
		runs=$(( runs + ${#wc[@]} ))
		twins=$(( twins + ${#wc[@]} - ${#configs[@]} ))
		secs=$(( secs + (2 * (${d:-${DUR%s}} + ${WARMUP%s}) + 3) * ${#wc[@]} ))
	done
	passes=$REPS
	[ "$PPROF" = 0 ] || passes=$((REPS + 1))
	[ "$REUSE" = 0 ] || secs=$(( secs + secs / ${#configs[@]} / 2 ))
	secs=$(( secs / 2 * passes ))
	echo "$plan: ${#configs[@]} configs x ${#workloads[@]} workloads + $twins probe-off twins = $runs per rep x $REPS reps = $(( runs * REPS )) runs (+1 profiling pass: $([ "$PPROF" = 0 ] && echo no || echo yes); reuse pass: $([ "$REUSE" = 0 ] && echo no || echo yes)), about $(( secs / 60 )) min"
	echo "  configs: $(for c in "${configs[@]}"; do printf '%s ' "${c%%|*}"; done)"
	exit 0
fi

for c in "${configs[@]}"; do
	IFS='|' read -r _ b _ <<< "$c"
	for b in "$B/harness" "$b"; do
		[ -x "$b" ] || { echo "missing $b: run eval/build.sh" >&2; exit 1; }
	done
done

# Pinning (Linux): with SERVER_CPUS and CLIENT_CPUS set, every server runs on
# the first -procs CPUs of SERVER_CPUS (all of them for -procs 0) and the
# harness on CLIENT_CPUS, so they never share a core. eval/pace/cpus.sh picks
# the two lists from the node's topology.
RUN=("$B/harness")
PIN=()
if [ -n "${SERVER_CPUS:-}" ] || [ -n "${CLIENT_CPUS:-}" ]; then
	[ -n "${SERVER_CPUS:-}" ] && [ -n "${CLIENT_CPUS:-}" ] || { echo "set both SERVER_CPUS and CLIENT_CPUS" >&2; exit 1; }
	command -v taskset > /dev/null || { echo "pinning needs taskset (Linux)" >&2; exit 1; }
	RUN=(taskset -c "$CLIENT_CPUS" "$B/harness")
	PIN=(-servercpus "$SERVER_CPUS" -clientcpus "$CLIENT_CPUS")
fi

# The first minutes after an idle period ran up to 60% faster on macOS (see
# results/part-c/2026-11-15_AppleM5-10c_lockfree.md), so a discarded
# burn-in precedes the measured runs.
BURNIN=${BURNIN:-60s}
if [ "$BURNIN" != 0 ]; then
	IFS='|' read -r _ wflags <<< "${workloads[0]}"
	IFS='|' read -r _ bin env extra <<< "${configs[0]}"
	echo "burn-in $BURNIN" >&2
	# shellcheck disable=SC2086
	"${RUN[@]}" -bin "$bin" -env "$env" -warmup 0s -dur "$BURNIN" -procs "$PROCS" ${PIN[@]+"${PIN[@]}"} $wflags $extra > /dev/null || true
fi

outdir=${OUTDIR:-results/part-c}
mkdir -p "$outdir"
# Machine description: CPU model, cores, memory and OS, on macOS or Linux.
if [ "$(uname)" = Darwin ]; then
	cpu_model=$(sysctl -n machdep.cpu.brand_string)
	ncpu=$(sysctl -n hw.ncpu)
	machine="$cpu_model, $ncpu cores ($(sysctl -n hw.perflevel0.physicalcpu 2>/dev/null || echo ?) performance + $(sysctl -n hw.perflevel1.physicalcpu 2>/dev/null || echo ?) efficiency), $(sysctl -n hw.memsize | awk '{print $1/2^30}') GiB, macOS $(sw_vers -productVersion)"
else
	cpu_model=$(lscpu | sed -n 's/^Model name: *//p' | head -1)
	ncpu=$(nproc --all)
	machine="$cpu_model, $ncpu CPUs ($(lscpu | sed -n 's/^Socket(s): *//p') sockets, $(lscpu | sed -n 's/^Core(s) per socket: *//p') cores per socket, $(lscpu | sed -n 's/^Thread(s) per core: *//p') threads per core), $(awk '/MemTotal/ {printf "%.0f", $2/2^20}' /proc/meminfo) GiB, $(. /etc/os-release && echo "$PRETTY_NAME"), kernel $(uname -r), host $(hostname -s)${SLURM_JOB_ID:+, Slurm job $SLURM_JOB_ID}"
fi
host=$(tr -d ' ()@' <<< "$cpu_model" | cut -c1-40)-${ncpu}c
# TAG distinguishes runs of one plan under different job settings, e.g.
# TAG=same and TAG=cross for the conns plan's two placements.
stem=$outdir/$(date +%Y-%m-%d)_${host}_${plan}${TAG:+-$TAG}
# Never overwrite an earlier result of the same plan from the same day.
[ -e "$stem.jsonl" ] && stem=${stem}_$(date +%H%M)
out=$stem.jsonl
: > "$out"

# The full machine record next to the results.
{
	echo "# $machine"
	echo "# date: $(date '+%Y-%m-%d %H:%M %Z')"
	echo "# SERVER_CPUS=${SERVER_CPUS:-} CLIENT_CPUS=${CLIENT_CPUS:-} PLACEMENT=${PLACEMENT:-auto}"
	if [ "$(uname)" = Darwin ]; then
		sysctl hw machdep.cpu 2> /dev/null
	else
		uname -a
		lscpu
		command -v numactl > /dev/null && numactl --hardware
		echo "cgroup cpuset: $(cat /sys/fs/cgroup/cpuset.cpus.effective 2> /dev/null || cat /sys/fs/cgroup/cpuset/cpuset.cpus 2> /dev/null || echo ?)"
		echo "own affinity: $(taskset -pc $$ 2> /dev/null)"
		echo "governor: $(cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor 2> /dev/null || echo ?)"
		echo "ulimit -n: $(ulimit -n)"
		env | grep '^SLURM_' | sort || true  # none outside Slurm
	fi
} > "${stem}_machine.txt"

# calibrateMatchCache's costs for the switches of each Part A configuration,
# measured on this machine before the runs.
if [ "$CALIBRATE" != 0 ] && [ -x "$B/server.test" ]; then
	echo "calibrating" >&2
	: > "${stem}_calibration.jsonl"
	for c in "${configs[@]}"; do
		IFS='|' read -r name bin env _ <<< "$c"
		case $bin in *nats-server-stock) continue ;; esac
		# shellcheck disable=SC2046
		cal=("$B/server.test")
		[ -z "${SERVER_CPUS:-}" ] || cal=(taskset -c "$SERVER_CPUS" "$B/server.test")
		raw=$(env -i PATH="$PATH" HOME="$HOME" NATS_SLC_CALIBRATE_RECORD=1 $(tr ',' ' ' <<< "$env") \
			"${cal[@]}" -test.run '^TestCacheCalibrateRecord$' 2> /dev/null) || true
		costs=$(grep -m1 '^{' <<< "$raw" || true)
		[ -n "$costs" ] || { echo "calibration failed for $name" >&2; continue; }
		printf '{"config":"%s","env":"%s","costs_ns":%s}\n' "$name" "$env" "$costs" >> "${stem}_calibration.jsonl"
	done
fi
# The expected trials, for eval/pace/check_results.py: one line per workload
# and configuration.
{
	echo "# reps=$REPS plan=$plan"
	for w in "${workloads[@]}"; do
		wconfigs "${w#*|}"
		for c in "${wc[@]}"; do
			printf '%s\t%s\n' "${w%%|*}" "${c%%|*}"
		done
	done
} > "${stem}_expected.tsv"
total=$(( REPS * ($(wc -l < "${stem}_expected.tsv") - 1) ))
i=0
for rep in $(seq 1 "$REPS"); do
	for w in "${workloads[@]}"; do
		IFS='|' read -r label wflags <<< "$w"
		# This repetition's configuration order: rotated by rep - 1.
		wconfigs "$wflags"
		nc=${#wc[@]}
		order=()
		for k in $(seq 0 $((nc - 1))); do
			order+=("${wc[$(( (k + rep - 1) % nc ))]}")
		done
		for c in "${order[@]}"; do
			IFS='|' read -r name bin env extra <<< "$c"
			i=$((i + 1))
			echo "[$i/$total] rep=$rep $label $name" >&2
			# shellcheck disable=SC2086
			"${RUN[@]}" -bin "$bin" -env "$env" -config "$name" -label "$label" -rep "$rep" \
				-procs "$PROCS" -warmup "$WARMUP" -dur "$DUR" ${PIN[@]+"${PIN[@]}"} $wflags $extra >> "$out" \
				|| echo "run failed: rep=$rep $label $name" >&2
		done
	done
done

# Profiling pass: one more run of each workload and configuration with
# pprof, outside the results since profiling slows the server.
if [ "$PPROF" != 0 ]; then
	mkdir -p "${stem}_pprof"
	: > "${stem}_pprof.jsonl"
	for w in "${workloads[@]}"; do
		IFS='|' read -r label wflags <<< "$w"
		wconfigs "$wflags"
		for c in "${wc[@]}"; do
			IFS='|' read -r name bin env extra <<< "$c"
			echo "[profile] $label $name" >&2
			# shellcheck disable=SC2086
			"${RUN[@]}" -bin "$bin" -env "$env" -config "$name" -label "$label" -rep 0 \
				-procs "$PROCS" -warmup "$WARMUP" -dur "$DUR" -pprof "${stem}_pprof" ${PIN[@]+"${PIN[@]}"} $wflags $extra >> "${stem}_pprof.jsonl" \
				|| echo "profile run failed: $label $name" >&2
		done
	done
fi

# Reuse pass: one run of each workload with -reusedist, outside the results
# since tracking slows the load generator. The subject stream does not
# depend on the server, so the first configuration stands for all.
if [ "$REUSE" != 0 ]; then
	: > "${stem}_reuse.jsonl"
	IFS='|' read -r name bin env extra <<< "${configs[0]}"
	for w in "${workloads[@]}"; do
		IFS='|' read -r label wflags <<< "$w"
		echo "[reuse] $label" >&2
		# shellcheck disable=SC2086
		"${RUN[@]}" -bin "$bin" -env "$env" -config "$name" -label "$label" -rep 0 \
			-procs "$PROCS" -warmup "$WARMUP" -dur "$DUR" -reusedist ${PIN[@]+"${PIN[@]}"} $wflags $extra >> "${stem}_reuse.jsonl" \
			|| echo "reuse run failed: $label" >&2
	done
fi

{
	echo "# Part C: $plan${TAG:+ ($TAG)}"
	echo
	echo "- Date: $(date '+%Y-%m-%d %H:%M %Z')"
	echo "- Machine: $machine (full record: \`${stem}_machine.txt\`)"
	echo "- Binaries: stock $(cat $B/nats-server-stock.commit), parta $(cat $B/nats-server-parta.commit), policy $(cat $B/nats-server-policy.commit 2> /dev/null || echo none), $(GOTOOLCHAIN=${GOTOOLCHAIN:-go1.26.9} go version | cut -d' ' -f3)"
	echo "- Command: \`REPS=$REPS DUR=$DUR WARMUP=$WARMUP PROCS=$PROCS BURNIN=$BURNIN PROBE_TWINS=$PROBE_TWINS${TAG:+ TAG=$TAG}${CHURN_CONNS:+ CHURN_CONNS=$CHURN_CONNS}${MATCHED_FROM:+ MATCHED_FROM=$MATCHED_FROM} eval/matrix.sh $plan\` (harness commit $(git rev-parse --short HEAD))"
	if [ -n "${SERVER_CPUS:-}" ]; then
		echo "- Pinned: server on the first -procs CPUs of $SERVER_CPUS (all of them for -procs 0), harness on $CLIENT_CPUS; GOMAXPROCS = the server's CPU count. Server GOMAXPROCS=$PROCS unless a workload sets -procs. Each run records the CPUs both processes were allowed (\`server_cpus_allowed\`, \`harness_cpus_allowed\`)."
	else
		echo "- Server GOMAXPROCS=$PROCS unless a workload sets -procs (0 = all cores); harness and server share the machine and are not pinned."
	fi
	echo "- Medians over repetitions. Bound (server/client/neither): runs where the server used at least 90% of its cores / the harness used at least 90% of its pinned cores (unpinned: 3 cores) / neither side saturated, usually waiting on a lock. Sub changes/s: subscription inserts + removes the server applied (churn plus the probe's 200/s)."
	echo "- $REPS repetitions; configuration order rotated by one each repetition. Violations = stale-result probe failures + undelivered messages; must be 0."
	[ "$PPROF" = 0 ] || echo "- Profiles (CPU over the window, heap, allocs) from a separate unmeasured pass: \`${stem}_pprof/\`."
	[ ! -s "${stem}_calibration.jsonl" ] || echo "- calibrateMatchCache costs (ns) per configuration: \`${stem}_calibration.jsonl\`."
	[ ! -s "${stem}_reuse.jsonl" ] || echo "- Subject reuse distances from a separate unmeasured pass (\`reuse\` field): \`${stem}_reuse.jsonl\`."
	echo "- Expected trials: \`${stem}_expected.tsv\`."
	"$B/harness" summarize "$out"
} > "$stem.md"
"$B/harness" csv "$out" > "$stem.csv"
if grep -q '"series"' "$out"; then
	"$B/harness" csv -series "$out" > "${stem}_series.csv"
fi
echo "wrote $out, $stem.md and $stem.csv" >&2
