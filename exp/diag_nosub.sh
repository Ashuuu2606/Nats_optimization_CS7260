#!/bin/bash
# Does turning the cache off beat stock for no-subscriber pools just above the
# cache size, where the hit-rate policy keeps it on?
cd "$(dirname "$0")/.."
for n in 1536 2048 4096; do
  for rep in 0 1 2; do
    for a in STOCK LIVE OFF; do
      ./exp/run1.sh $a nosub-$n $rep -traffic pub -conns 8 -subs 0 -pool $n -warmup 5s -dur 10s >> exp/results/diag_nosub.jsonl
    done
  done
done
