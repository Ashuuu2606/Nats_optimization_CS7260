#!/bin/bash
# Uncapped throughput of stock, the deployed policy (LIVE), the tuned policy and
# fixed Off, 3 blocks with the arm order rotated each block. Resumable.
cd "$(dirname "$0")/.."
f=exp/results/tput.jsonl; mkdir -p exp/results
A=(STOCK LIVE TUNED OFF)
W="-warmup 5s -dur 20s"
block() { # label args...
  local label=$1; shift
  for rep in 0 1 2; do for i in 0 1 2 3; do
    local a=${A[$(( (i + rep) % 4 ))]}
    grep -q "\"label\":\"$label\",\"config\":\"$a\",\"rep\":$rep," $f 2>/dev/null && continue
    ./exp/run1.sh $a $label $rep "$@" >> $f
    echo "$(date +%T) $label $a $rep" >> exp/progress.log
  done; done
}
for n in 896 1152 1280 1536 2048 4096 16384; do block nosub-$n -traffic pub -conns 8 -subs 0 -pool $n $W; done
block nosub-zipf1.1-2048 -traffic pub -conns 8 -subs 0 -pool 2048 -zipf 1.1 $W
block nosub-zipf1.1-16384 -traffic pub -conns 8 -subs 0 -pool 16384 -zipf 1.1 $W
block nosub-zipf1.3-8192 -traffic pub -conns 8 -subs 0 -pool 8192 -zipf 1.3 $W
for n in 512 896 2048 4096 16384; do block churn-$n -traffic pub -conns 8 -subs 8 -lchurn 500 -pool $n $W; done
block steady-896 -traffic pub -conns 8 -subs 8 -pool 896 $W
block steady-2048 -traffic pub -conns 8 -subs 8 -pool 2048 $W
block wchurnmatch500-896 -traffic pub -conns 8 -subs 8 -wchurn 500 -wchurnmatch -pool 896 $W
block wchurnmatch2000-896 -traffic pub -conns 8 -subs 8 -wchurn 2000 -wchurnmatch -pool 896 $W
block nosub-2048-c4 -traffic pub -conns 4 -subs 0 -pool 2048 $W
block nosub-2048-c16 -traffic pub -conns 16 -subs 0 -pool 2048 $W
block reqrep -traffic reqrep -inflight 32 $W
block reqrep-lchurn200 -traffic reqrep -inflight 32 -lchurn 200 $W
for p in 20s 60s; do block phase$p-896 -traffic pub -conns 8 -subs 8 -pool 896 -phase $p -warmup 2s -dur 120s; done
echo "$(date +%T) DONE" >> exp/progress.log
