#!/bin/bash
# Waits for the saturation runs, sets RATE by the predeclared rule (70% of the
# slowest arm's sustainable rate in either half), then runs pilot, blocks and
# the correctness replay, and writes the summary.
set -uo pipefail
cd /Users/manitkapoor/projects/nats-stock-b
export OUT=results/stock-b-2026-12-02-mba
while pgrep -f "eval/stockb/w3.sh sat" > /dev/null; do sleep 5; done
sleep 5
python3 eval/stockb/analyze.py $OUT > $OUT/sat_summary.md
RATE=$(grep -o "RATE=[0-9]*" $OUT/sat_summary.md | head -1 | cut -d= -f2)
if [ -z "$RATE" ] || [ "$RATE" -le 0 ]; then echo "no RATE from sat runs; stopping"; exit 1; fi
if grep -q "failed" $OUT/sat_summary.md; then echo "a sat run failed; stopping"; exit 1; fi
export RATE
echo "$(date +%H:%M:%S) RATE=$RATE per connection ($((8 * RATE)) msgs/s total)"
eval/stockb/w3.sh pilot || exit 1
BLOCKS=3 eval/stockb/w3.sh blocks || exit 1
eval/stockb/w3.sh probe || exit 1
python3 eval/stockb/analyze.py $OUT --md $OUT/summary.md > /dev/null
echo "$(date +%H:%M:%S) ALL DONE"
