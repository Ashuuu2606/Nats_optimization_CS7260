# Policy follow-up: fewer wasted probes and a calibrated off threshold

Branch `policy-probe`, from Krteyu's `part-b-shadow-pilot` (f7e47f9f). Apple M4
MacBook Air, server on 4 cores, load generator on the same machine, AC power.
Results: `results/summary.txt` (regenerate with `python3 analyze.py`).

New opt-in switches, all off by default (defaults behave as before):

- `NATS_SLC_POLICY_ABORT=1` ends a probe once an interval with at least four
  cache fills of lookups shows hits below the off threshold.
- `NATS_SLC_POLICY_OFF_BELOW`, `NATS_SLC_POLICY_KEEP_ABOVE` replace the 5% and
  20% hit-rate thresholds. The shadow gate vetoes against the off threshold.
  TUNED uses 0.75 and 0.85, from `results/calib.jsonl`.

Runs:

- `calib.sh` (run from the Part A experiment tree with its arms): cache on vs off
  over 16 workloads. The cache paid only above about 85% hits.
- `w3.py`: Krteyu's W3, 8 arms, 5 paired blocks at 640,000 msg/s. Block 1 ran
  while the laptop recharged from 2% after a low-power sleep and is excluded.
  Runs made on a draining battery before that are in `results/battery/`.
- `tput.sh`: uncapped throughput, stock vs LIVE vs TUNED vs fixed Off, 25
  workloads, 3 rotated blocks, 20 s windows (120 s for the phase tests).

Correction (Dec 8): the continuous shadow (FAST) is not free. Where the cache
stays off at high lookup rates it costs 4 to 9% throughput against TUNED in
12 of 12 blocks (`results/fastcost.jsonl`, `fastcost.sh`): it hashes every
lookup while the cache is off. Round 2 checked it only on lower-rate
workloads. TUNED is the recommended arm; FAST trades that cost for a 1 s
return after reuse resumes (1.2% less CPU than ADAPT on W3).

These runs were made on branch `exp/policy-probe`, from a top-level `exp/` folder. On `main` they live here, and the scripts run from this folder.
