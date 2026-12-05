#!/bin/bash
# Round 2: recheck nosub-896, threshold sensitivity, and the continuous shadow.
cd "$(dirname "$0")/.."
f=exp/results/round2.jsonl
block() { # label "arms" reps args...
  local label=$1; local -a A=($2); local reps=$3; shift 3; local n=${#A[@]}
  for ((rep = 0; rep < reps; rep++)); do for ((i = 0; i < n; i++)); do
    local a=${A[$(( (i + rep) % n ))]}
    grep -q "\"label\":\"$label\",\"config\":\"$a\",\"rep\":$rep," $f 2>/dev/null && continue
    ./exp/run1.sh $a $label $rep "$@" >> $f
    echo "$(date +%T) $label $a $rep" >> exp/progress2.log
  done; done
}
W="-warmup 5s -dur 20s"
# 1. The one 0/3 result: same code path in both arms, so expect a tie.
block nosub-896 "STOCK LIVE TUNED" 6 -traffic pub -conns 8 -subs 0 -pool 896 $W
# 2. Threshold sensitivity near the break-even, and a control.
S="STOCK LIVE T70 TUNED T80"
for n in 1152 1280 1536; do block nosub-$n "$S" 3 -traffic pub -conns 8 -subs 0 -pool $n $W; done
block nosub-zipf1.1-2048 "$S" 3 -traffic pub -conns 8 -subs 0 -pool 2048 -zipf 1.1 $W
block nosub-zipf1.1-16384 "$S" 3 -traffic pub -conns 8 -subs 0 -pool 16384 -zipf 1.1 $W
block nosub-zipf1.3-8192 "$S" 3 -traffic pub -conns 8 -subs 0 -pool 8192 -zipf 1.3 $W
block churn-2048 "$S" 3 -traffic pub -conns 8 -subs 8 -lchurn 500 -pool 2048 $W
# 3. Continuous shadow: no regression on throughput workloads, then W3.
for p in 20s 60s; do block phase$p-896 "TUNED FAST" 3 -traffic pub -conns 8 -subs 8 -pool 896 -phase $p -warmup 2s -dur 120s; done
block churn-4096 "TUNED FAST" 3 -traffic pub -conns 8 -subs 8 -lchurn 500 -pool 4096 $W
block wchurnmatch500-896 "TUNED FAST" 3 -traffic pub -conns 8 -subs 8 -wchurn 500 -wchurnmatch -pool 896 $W
python3 exp/w3.py exp/results/w3-round2.jsonl 5 ADAPT GATE-ABORT TUNED FAST >> exp/progress2.log 2>&1
echo "$(date +%T) DONE" >> exp/progress2.log
