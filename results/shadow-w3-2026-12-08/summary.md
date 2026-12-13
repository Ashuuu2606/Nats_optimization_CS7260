| Rate check | Arm | Per-publisher cap | Unique delivered/s | Reuse delivered/s | Shared lookups/delivery U/R | Shared hit rate U/R | Status |
|---|---|---:|---:|---:|---|---|---|
| pilot | stock | 0 | 566209 | 1187913 | N/A | N/A | valid |
| pilot | off | 0 | 1300422 | 1348131 | 1.0000/0.7384 | 0.00%/0.00% | valid |
| pilot | scan | 0 | 1060200 | 1376091 | 1.0000/0.7388 | 0.00%/85.60% | valid |
| pilot | manual | 0 | 1316323 | 1391011 | 1.0000/0.7365 | 0.00%/86.75% | valid |
| pilot | adaptive | 0 | 1209592 | 1429767 | 0.9999/0.7346 | 0.00%/68.17% | valid |
| pilot | shadow | 0 | 1257682 | 1408636 | 1.0000/0.7377 | 0.00%/67.96% | valid |
| qualify | stock | 49543 | 396342 | 396343 | N/A | N/A | valid |
| qualify | off | 49543 | 396343 | 396346 | 1.0000/0.7099 | 0.00%/0.00% | valid |
| qualify | scan | 49543 | 396362 | 396326 | 1.0000/0.7092 | 0.00%/99.94% | valid |
| qualify | manual | 49543 | 396344 | 396362 | 1.0000/0.7097 | 0.00%/99.97% | valid |
| qualify | adaptive | 49543 | 396328 | 396352 | 1.0000/0.7096 | 0.00%/68.12% | valid |
| qualify | shadow | 49543 | 396344 | 396326 | 0.9999/0.7102 | 0.00%/68.13% | valid |

| Block | Stock | Off | OnScan | Manual | Adaptive | Shadow | Delivery/s range | Loss | Status |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 1 | 3565.74 | 3132.38 | 3171.01 | 2984.32 | 3099.54 | 3053.62 | 396339.4–396345.2 | 0 | valid |
| 2 | 3557.09 | 3121.12 | 3170.77 | 2973.92 | 3062.81 | 3076.86 | 396339.7–396344.3 | 0 | valid |
| 3 | 3562.99 | 3141.30 | 3158.39 | 2996.63 | 3088.90 | 3046.85 | 396339.4–396346.5 | 0 | valid |
| 4 | 3563.79 | 3136.19 | 3192.05 | 2980.39 | 3052.96 | 3030.30 | 396339.6–396346.3 | 0 | valid |
| 5 | 3566.62 | 3121.96 | 3182.76 | 2978.97 | 3061.96 | 3049.67 | 396339.7–396348.7 | 0 | valid |
| 6 | 3557.35 | 3149.22 | 3169.03 | 2991.10 | 3077.94 | 3077.43 | 396339.3–396343.9 | 0 | valid |
| 7 | 3538.58 | 3127.00 | 3192.06 | 2972.29 | 3065.68 | 3064.23 | 396339.8–396347.4 | 0 | valid |
| 8 | 3547.74 | 3151.74 | 3159.28 | 2991.88 | 3105.41 | 3067.32 | 396339.8–396344.1 | 0 | valid |
| 9 | 3550.08 | 3128.16 | 3208.00 | 2983.14 | 3073.62 | 3061.69 | 396339.7–396344.1 | 0 | valid |
| 10 | 3569.96 | 3132.62 | 3179.75 | 2982.91 | 3069.14 | 3046.26 | 396339.9–396346.4 | 0 | valid |

| Phase | Arm | Median ns/delivery | Shared lookups/publish | Hits/shared lookup |
|---|---|---:|---:|---:|
| Unique | stock | 4461.78 | N/A | N/A |
| Unique | off | 3327.22 | 1.0000 | 0.0000% |
| Unique | scan | 3730.23 | 1.0000 | 0.0000% |
| Unique | manual | 3333.01 | 1.0000 | 0.0000% |
| Unique | adaptive | 3502.53 | 1.0000 | 0.0000% |
| Unique | shadow | 3444.36 | 1.0000 | 0.0000% |
| Reuse | stock | 2657.62 | N/A | N/A |
| Reuse | off | 2937.96 | 0.7092 | 0.0000% |
| Reuse | scan | 2622.28 | 0.7091 | 99.9758% |
| Reuse | manual | 2634.06 | 0.7089 | 99.9833% |
| Reuse | adaptive | 2637.45 | 0.7088 | 99.9761% |
| Reuse | shadow | 2675.87 | 0.7092 | 86.6456% |

Unique paired Off minus OnScan: -400.12, -408.19, -375.50, -407.66, -407.45, -387.74, -410.47, -372.27, -436.56, -408.28 ns/delivery.

Reuse paired Off minus OnScan: +322.92, +308.94, +341.38, +295.98, +285.91, +348.19, +280.36, +357.20, +276.93, +314.04 ns/delivery.

| Candidate vs baseline | Median ns saved | Median paired savings | Paired ns range | Paired % range | Wins | 95% block bootstrap interval, % |
|---|---:|---:|---|---|---:|---|
| manual vs off | +148.89 | +4.75% | +142.99 to +159.86 | +4.58% to +5.07% | 10/10 | +4.64% to +4.97% |
| manual vs scan | +196.84 | +6.20% | +161.76 to +224.85 | +5.12% to +7.01% | 10/10 | +5.61% to +6.64% |
| adaptive vs off | +59.16 | +1.90% | +32.85 to +83.24 | +1.05% to +2.65% | 10/10 | +1.61% to +2.11% |
| adaptive vs scan | +109.28 | +3.44% | +53.88 to +139.10 | +1.71% to +4.36% | 10/10 | +2.25% to +3.99% |
| adaptive vs manual | -89.68 | -3.01% | -115.21 to -72.57 | -3.86% to -2.43% | 0/10 | -3.44% to -2.84% |
| shadow vs off | +75.53 | +2.42% | +44.25 to +105.89 | +1.42% to +3.38% | 10/10 | +2.12% to +2.84% |
| shadow vs scan | +122.61 | +3.85% | +91.60 to +161.75 | +2.89% to +5.07% | 10/10 | +2.96% to +4.37% |
| shadow vs manual | -73.08 | -2.45% | -102.94 to -49.91 | -3.46% to -1.67% | 0/10 | -2.89% to -2.00% |
| shadow vs adaptive | +17.47 | +0.57% | -14.05 to +45.92 | -0.46% to +1.48% | 9/10 | +0.05% to +1.23% |
| shadow vs stock | +500.25 | +14.06% | +474.35 to +533.49 | +13.41% to +14.97% | 10/10 | +13.50% to +14.58% |

- manual beat both fixed arms in 10/10 blocks.
- adaptive beat both fixed arms in 10/10 blocks.
- shadow beat both fixed arms in 10/10 blocks.
- Share of summed manual savings vs off: adaptive 38.8%, gate 51.0%.
- Share of summed manual savings vs scan: adaptive 52.6%, gate 62.1%.
- Gate vs adaptive paired savings: +1.48%, -0.46%, +1.36%, +0.74%, +0.40%, +0.02%, +0.05%, +1.23%, +0.39%, +0.75%
- Gate vs adaptive during unique: median +56.44 ns/delivery (+43.02 to +86.20), 10/10 wins.
- Gate vs adaptive during reuse: median -22.16 ns/delivery (-71.16 to +27.60), 3/10 wins.

| Block | Adaptive failed probes / seconds | Gate failed probes / seconds | Adaptive retained probe offset | Gate retained probe offset | Gate vetoes |
|---|---:|---:|---:|---:|---:|
| 1 | 4 / 20.05 s | 2 / 10.05 s | +7.95 s | +7.95 s | 4 |
| 2 | 3 / 17.00 s | 2 / 11.05 s | -3.05 s | +6.95 s | 4 |
| 3 | 3 / 17.00 s | 2 / 11.00 s | -0.05 s | +5.95 s | 4 |
| 4 | 3 / 16.00 s | 1 / 6.00 s | -2.05 s | -2.05 s | 4 |
| 5 | 3 / 17.00 s | 2 / 9.05 s | -3.05 s | +7.95 s | 4 |
| 6 | 3 / 17.00 s | 2 / 10.05 s | -2.05 s | +7.95 s | 4 |
| 7 | 3 / 16.00 s | 2 / 9.05 s | -2.05 s | +6.95 s | 4 |
| 8 | 4 / 20.05 s | 2 / 10.05 s | +6.95 s | +6.95 s | 4 |
| 9 | 4 / 21.05 s | 2 / 10.05 s | +7.95 s | +8.95 s | 4 |
| 10 | 3 / 17.00 s | 1 / 5.00 s | -1.05 s | -3.05 s | 4 |
