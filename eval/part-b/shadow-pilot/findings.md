# Shadow gate pilot on the Mac

The gate beat unchanged adaptive and both fixed settings in the two measured blocks. The practical headroom criterion was missed: manual beat both fixed modes at both schedules, with savings below 3% against one fixed mode per schedule. The gate and qualification results are distinct. Two individual blocks do not establish repeatability.

- **37+37 s:** The gate saved 12.57 ns/delivery (0.61%) versus unchanged adaptive, and spent five fewer seconds in failed full probes. Its retained probe began about five seconds sooner than baseline.
- **53+53 s:** The gate saved 46.71 ns/delivery (2.37%) versus unchanged adaptive, and spent 12 fewer seconds in failed full probes. Its retained probe began about four seconds sooner than baseline.
- Each arm stayed near 400,000 delivered publishes/s with zero loss. The whole-process CPU includes the shadow sampler. The retained-probe time is the one-second bracket of the probe that kept OnScan until trial end.
- The heavier subscription trie was held fixed across each trial. No cache index was enabled. Unique and twice-used subjects tied on the fixed-selection score because both were limited by the same reuse saving. The runner chose the first-listed unique stream before measuring adaptive. The twice-used stream showed roughly 0.499 stores and evictions per publish and only about 0.04% shared hits with optimized OnScan.
- The candidate passed focused Go 1.26.9 race tests and a live smoke with 399 correctness checks. The screen and both complete pilot blocks finished before the timing cutoff. No repeat fit the cutoff.

Keep the gate opt-in. For a follow-up, repeat the two fixed schedules with the same frozen topology and flags to check whether the measured policy savings and prompt recovery persist. This pilot provides no basis to enable the gate by default.

The exact build, flags, and commands are in [provenance](pilot-provenance.json) and [commands](pilot-commands.txt). The [portable driver instructions](README.md) give the smoke, screen, run and resume commands. Regenerate the tables from the [compact traces](pilot-results.jsonl.gz) and [fixed selection](selection.json):

```sh
python3 eval/part-b/shadow-pilot/summarize.py \
  eval/part-b/shadow-pilot/pilot-results.jsonl.gz \
  eval/part-b/shadow-pilot/selection.json
```

## Fixed-mode screen and paired pilot tables

| Topology / phase | Mode | CPU ns/delivery | Deliveries/s | Loss | Shared lookups/publish | Hit rate | Stores/publish | Evictions/publish |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| plain-reuse | off | 1725.21 | 399989.9 | 0 | 0.3541 | 0.0000% | 0.00000 | 0.00000 |
| plain-reuse | scan | 1609.48 | 399989.2 | 0 | 0.3543 | 99.9322% | 0.00012 | 0.00000 |
| plain-unique | scan | 2315.15 | 399985.9 | 0 | 1.0000 | 0.0000% | 0.01785 | 0.01779 |
| plain-unique | off | 1999.83 | 399990.4 | 0 | 1.0000 | 0.0000% | 0.00000 | 0.00000 |
| plain-twice | off | 2003.51 | 399990.5 | 0 | 1.0000 | 0.0000% | 0.00000 | 0.00000 |
| plain-twice | scan | 2661.63 | 399988.5 | 0 | 1.0000 | 0.0408% | 0.49913 | 0.49905 |
| trie-reuse | scan | 1631.85 | 399990.2 | 0 | 0.3545 | 99.9322% | 0.00012 | 0.00000 |
| trie-reuse | off | 1901.33 | 399989.3 | 0 | 0.3540 | 0.0000% | 0.00000 | 0.00000 |
| trie-unique | off | 2158.96 | 399990.3 | 0 | 1.0000 | 0.0000% | 0.00000 | 0.00000 |
| trie-unique | scan | 2432.16 | 399989.9 | 0 | 1.0000 | 0.0000% | 0.01791 | 0.01780 |
| trie-twice | scan | 2969.78 | 399990.2 | 0 | 1.0000 | 0.0396% | 0.49914 | 0.49899 |
| trie-twice | off | 2225.23 | 399990.2 | 0 | 1.0000 | 0.0000% | 0.00000 | 0.00000 |

| Topology | Hostile phase | Reuse saving from On | Hostile saving from Off | Rank score |
|---|---|---:|---:|---:|
| plain | unique | +115.74 | +315.32 | +115.74 |
| plain | twice | +115.74 | +658.12 | +115.74 |
| trie | unique | +269.48 | +273.20 | +269.48 |
| trie | twice | +269.48 | +744.55 | +269.48 |

Fixed-only selection: {'topology': 'trie', 'hostile': 'unique', 'reuse_gain': 269.48265168689977, 'hostile_gain': 273.1990307279875, 'score': 269.48265168689977, 'issues': []}

### 37+37 s, block 1

| Arm | CPU ns/delivery | Achieved deliveries/s | Loss |
|---|---:|---:|---:|
| off | 2116.15 | 399997.2 | 0 |
| scan | 2086.83 | 399997.6 | 0 |
| manual | 2028.48 | 399997.9 | 0 |
| adaptive | 2053.15 | 399997.9 | 0 |
| shadow | 2040.58 | 399997.8 | 0 |

Manual savings vs Off +87.67 ns (+4.14%) and vs OnScan +58.35 ns (+2.80%).
Gate savings vs baseline adaptive +12.57 ns (+0.61%). Gate savings vs Off +75.58 ns and vs OnScan +46.26 ns.

| Controller | Failed probes begun during hostile traffic | Failed probe seconds during hostile traffic | Retained probe start relative to reuse | Vetoes | Fallbacks |
|---|---:|---:|---|---:|---:|
| adaptive | 3 | 17.00–17.00 | +6.0 to +7.0 s | 0 | 0 |
| shadow | 2 | 12.00–12.00 | +1.0 to +2.0 s | 1 | 3 |

### 53+53 s, block 1

| Arm | CPU ns/delivery | Achieved deliveries/s | Loss |
|---|---:|---:|---:|
| off | 1978.96 | 399997.8 | 0 |
| scan | 2052.89 | 399998.6 | 0 |
| manual | 1930.82 | 399997.6 | 0 |
| adaptive | 1973.28 | 399998.5 | 0 |
| shadow | 1926.57 | 399998.0 | 0 |

Manual savings vs Off +48.14 ns (+2.43%) and vs OnScan +122.07 ns (+5.95%).
Gate savings vs baseline adaptive +46.71 ns (+2.37%). Gate savings vs Off +52.39 ns and vs OnScan +126.32 ns.

| Controller | Failed probes begun during hostile traffic | Failed probe seconds during hostile traffic | Retained probe start relative to reuse | Vetoes | Fallbacks |
|---|---:|---:|---|---:|---:|
| adaptive | 4 | 23.00–23.00 | +4.0 to +5.0 s | 0 | 0 |
| shadow | 2 | 11.00–11.00 | -0.0 to +1.0 s | 4 | 3 |

Qualification met: False
