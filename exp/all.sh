#!/bin/bash
# Overnight: W3 paired blocks first, then the throughput sweep.
cd "$(dirname "$0")/.."
python3 exp/w3.py exp/results/w3.jsonl 5 STOCK OFF ON ADAPT GATE ABORT GATE-ABORT TUNED >> exp/progress.log 2>&1
./exp/tput.sh
