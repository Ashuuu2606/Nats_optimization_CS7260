#!/bin/bash
# Overnight: W3 paired blocks first, then the throughput sweep.
cd "$(dirname "$0")"
python3 w3.py results/w3.jsonl 5 STOCK OFF ON ADAPT GATE ABORT GATE-ABORT TUNED >> progress.log 2>&1
./exp/tput.sh
