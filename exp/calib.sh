#!/bin/bash
# Where does the cache pay? The same workloads with the cache always on
# (SAME-ON, which reports hit and store counters) and with it off.
cd "$(dirname "$0")/.."
W="-warmup 5s -dur 10s"
f=exp/results/calib.jsonl
run() { # label args...
  local label=$1; shift
  for rep in 0 1; do for a in SAME-ON OFF; do
    grep -q "\"label\":\"$label\",\"config\":\"$a\",\"rep\":$rep," $f 2>/dev/null && continue
    ./exp/run1.sh $a $label $rep "$@" $W >> $f
  done; done
}
for n in 896 1152 1280 1536 2048 4096 16384; do run nosub-$n -traffic pub -conns 8 -subs 0 -pool $n; done
run nosub-zipf1.1-2048 -traffic pub -conns 8 -subs 0 -pool 2048 -zipf 1.1
run nosub-zipf1.1-16384 -traffic pub -conns 8 -subs 0 -pool 16384 -zipf 1.1
run nosub-zipf0.8-4096 -traffic pub -conns 8 -subs 0 -pool 4096 -zipf 0.8
for n in 896 2048 4096 16384; do run churn-$n -traffic pub -conns 8 -subs 8 -lchurn 500 -pool $n; done
run wchurnmatch500-896 -traffic pub -conns 8 -subs 8 -wchurn 500 -wchurnmatch -pool 896
run steady-896 -traffic pub -conns 8 -subs 8 -pool 896
run steady-2048 -traffic pub -conns 8 -subs 8 -pool 2048
