## Saturation (uncapped publishers, 15 s unique then 15 s reuse)

| arm | round | unique half in msgs/s | reuse half in msgs/s | undelivered | server CPU % | harness CPU % | bound |
|---|---|---|---|---|---|---|---|
| STOCK | 1 | 921,139 | 2,438,994 | 0 | 276 | 141 | neither |
| STOCK | 2 | 916,779 | 2,212,601 | 0 | 274 | 138 | neither |
| LIVE | 1 | 2,045,221 | 2,572,363 | 0 | 306 | 142 | neither |
| LIVE | 2 | 1,749,118 | 2,291,125 | 0 | 311 | 142 | neither |
| SAME-ON | 1 | 1,585,460 | 2,535,174 | 0 | 304 | 138 | neither |
| SAME-ON | 2 | 1,600,900 | 2,484,965 | 0 | 307 | 140 | neither |
| FULL | 1 | 1,643,368 | 2,423,364 | 0 | 306 | 139 | neither |
| FULL | 2 | 1,586,533 | 2,340,641 | 0 | 303 | 137 | neither |

Slowest arm/half: STOCK at a median 918,959 msgs/s. 70% of it: RATE=80000 per connection, 640,000 msgs/s total.


