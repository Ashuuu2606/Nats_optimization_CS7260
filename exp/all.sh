#!/bin/bash
# Runs tests 1, 1b, 2 and 3 in order. Each workload runs 3 blocks; within a
# block every arm runs once, in an order rotated by one each block. One JSON
# row per run is appended to exp/results/<test>.jsonl as it finishes.
cd "$(dirname "$0")/.."
W="-warmup 5s -dur 10s"
block() { # block <file> <label> "<arms>" <harness args...>
  local f=$1 label=$2; local -a arms=($3); shift 3
  local n=${#arms[@]}
  for rep in 0 1 2; do
    for ((i = 0; i < n; i++)); do
      local a=${arms[$(( (i + rep) % n ))]}
      if grep -q "\"label\":\"$label\",\"config\":\"$a\",\"rep\":$rep," "exp/results/$f.jsonl" 2>/dev/null; then continue; fi
      ./exp/run1.sh "$a" "$label" "$rep" "$@" >> "exp/results/$f.jsonl"
      echo "$(date +%T) $f $label $a rep$rep" >> exp/progress.log
    done
  done
}
A3="STOCK FULL LIVE"

# Test 1: subject-count sweep, with subscription churn and with no subscribers.
for n in 512 896 1536 2048 4096 16384; do
  block t1 "churn-$n" "$A3" -traffic pub -conns 8 -subs 8 -lchurn 500 -pool $n $W
  block t1 "nosub-$n" "$A3" -traffic pub -conns 8 -subs 0 -pool $n $W
done
for n in 2048 16384; do
  block t1 "nosub-zipf1.1-$n" "$A3" -traffic pub -conns 8 -subs 0 -pool $n -zipf 1.1 $W
done
block t1 "churn-zipf1.1-2048" "$A3" -traffic pub -conns 8 -subs 8 -lchurn 500 -pool 2048 -zipf 1.1 $W
block t1 "steady-896" "$A3" -traffic pub -conns 8 -subs 8 -pool 896 $W

# Test 1b: churn rate, literal and matching wildcard.
for r in 100 2000; do
  block t1b "lchurn$r-896" "$A3" -traffic pub -conns 8 -subs 8 -lchurn $r -pool 896 $W
done
for r in 100 500 2000; do
  block t1b "wchurnmatch$r-896" "$A3" -traffic pub -conns 8 -subs 8 -wchurn $r -wchurnmatch -pool 896 $W
done

# Test 2: workloads that switch between reused and new subjects many times.
for p in 20s 60s; do
  block t2 "phase$p-896" "STOCK FULL LIVE LIVE-noadmit" -traffic pub -conns 8 -subs 8 -pool 896 -phase $p -warmup 2s -dur 120s
done

# Test 3: ablation with the policy on.
AB="LIVE LIVE-noadmit LIVE-no-lockfree LIVE-no-optstore LIVE-no-selrb"
block t3 "churn-896" "$AB" -traffic pub -conns 8 -subs 8 -lchurn 500 -pool 896 $W
block t3 "wchurnmatch500-896" "$AB" -traffic pub -conns 8 -subs 8 -wchurn 500 -wchurnmatch -pool 896 $W
block t3 "nosub-896" "$AB" -traffic pub -conns 8 -subs 0 -pool 896 $W
echo "$(date +%T) DONE" >> exp/progress.log
