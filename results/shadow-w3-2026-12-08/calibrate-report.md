| Workload | Hit rate (on) | On / Off | Wins |
|---|---:|---:|---:|
| nosub-896 | 1.00 | 3.88x | 3/3 |
| churn-896 | 1.00 | 1.49x | 3/3 |
| steady-896 | 1.00 | 1.12x | 3/3 |
| wchurnmatch500-896 | 0.99 | 1.45x | 3/3 |
| nosub-zipf1.3-8192 | 0.89 | 0.87x | 0/3 |
| nosub-1152 | 0.87 | 1.19x | 3/3 |
| nosub-zipf1.1-2048 | 0.86 | 0.80x | 0/3 |
| nosub-zipf1.1-16384 | 0.72 | 0.62x | 0/3 |
| nosub-1280 | 0.67 | 0.59x | 0/3 |
| nosub-1536 | 0.48 | 0.42x | 0/3 |
| nosub-2048 | 0.35 | 0.40x | 0/3 |
| churn-2048 | 0.34 | 0.37x | 0/3 |
| steady-2048 | 0.32 | 0.34x | 0/3 |
| nosub-4096 | 0.17 | 0.33x | 0/3 |
| churn-4096 | 0.17 | 0.33x | 0/3 |
| nosub-16384 | 0.04 | 0.39x | 0/3 |
| churn-16384 | 0.04 | 0.29x | 0/3 |

On wins below the highest losing hit rate in nosub-1152; check these before trusting the suggestion.

On loses up to 0.89 hits and wins from 0.99. Suggested: --off-below 0.92 --keep-above 0.98
