#!/bin/bash
# Cost of the continuous shadow where the cache stays off at high lookup rates.
cd "$(dirname "$0")/.."
f=exp/results/fastcost.jsonl
W="-warmup 5s -dur 20s"
for rep in 0 1 2; do
  for wl in "nosub-2048 -pool 2048 -subs 0" "nosub-4096 -pool 4096 -subs 0" "nosub-16384 -pool 16384 -subs 0" "churn-2048 -pool 2048 -subs 8 -lchurn 500"; do
    set -- $wl; label=$1; shift
    A=(TUNED FAST); [ $((rep % 2)) = 1 ] && A=(FAST TUNED)
    for a in "${A[@]}"; do ./exp/run1.sh $a $label $rep -traffic pub -conns 8 "$@" $W >> $f; done
  done
done
