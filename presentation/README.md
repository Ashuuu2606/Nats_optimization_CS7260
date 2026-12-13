# Final presentation: slide guide

Build a 17-minute, 17-slide deck (plus 3 backup slides) for a final research
presentation to a senior professor. The talk covers one project in three parts:
cache mechanisms (Part A), cache policy (Part B) and evaluation (Part C).

Everything you need is in this folder:

- `figures/` holds every chart as PNG (300 dpi) and SVG. Use them as they are, or
  redraw them in the deck's style from `data/`, keeping every number.
- `data/` holds the numbers behind each chart as CSV.
- `make_figures.py` regenerates the figures from the CSVs.
- The rest of the repository has the code and the full results:
  `docs/part-a.md`, `results/part-a/*.txt`, `doc/NATS_AB_INTERFACE.md`.
  Part B's findings are in `docs/part-b-findings.md` and Part C's PACE results in
  `results/pace-2026-11-27-followup/README.md`, both on their own branches
  (`part-b-policy`, `part-c-results`).

Use only the numbers in this guide or in `data/`. Do not round them differently,
and do not add claims that are not here.

## Speakers and timing

| Section | Slides | Speaker | Time |
| --- | --- | --- | --- |
| Title, problem and motivation | 1-4 | Ashutosh | 3 min |
| Part A: cache mechanisms | 5-8 | Ashutosh | 4 min |
| Part B: cache policy | 9-12 | Krteyu | 5 min |
| Part C: evaluation | 13-16 | Manit | 4 min |
| Conclusion | 17 | Manit | 1 min |
| Backup | B1-B3 | anyone | not timed |

Team: Ashutosh Bharadwaj, Krteyu Pillai, Manit Kapoor. Course: CS 7260, Georgia Tech.

## Style

- 16:9, white background, generous margins, one idea per slide.
- **The slide title is the takeaway**, written as one plain sentence, for example
  "Stock's cache is slower than no cache in most workloads", not "Motivation".
- At most about 30 words of body text per slide. Prefer a figure, a table or a
  diagram with short labels. No paragraphs.
- Plain, technical language. Short sentences. Avoid filler and hype words
  (novel, robust, leverage, seamless, cutting-edge, honest, limitation).
- Fonts: one clean sans-serif (Inter or Helvetica). Titles about 30 pt, body
  20-24 pt, footnotes 12 pt. Numbers in tables right-aligned.
- Colours, used the same way on every slide and in every figure:
  - Ours (Part A mechanisms): orange `#E8743B`
  - Stock NATS: grey `#9A9A9A`
  - Cache off: blue `#4C78A8`
  - Adaptive policy (Part B): green `#54A24B`
  - Text: near-black `#222222`; secondary text `#666666`
- A small section tag at the top left of each slide (Problem, Part A, Part B,
  Part C, Conclusion) and a slide number at the bottom right.
- A one-line source footnote in grey at the bottom of every results slide
  (machine and data file), as given per slide below.
- No stock photos, icons for decoration, gradients, shadows or emojis.
  Diagrams are flat boxes and arrows in the palette above.
- Ratios are written as "1.9x", throughput as "25.4M msg/s" or "301k req/s".

## Background the deck relies on

NATS is an open-source message broker. Every published message has a subject
(for example `orders.created`), and the server matches it against all
subscriptions, which may use wildcards (`orders.*`, `orders.>`). Matching walks a
trie of subscriptions. To avoid repeating that walk, each account keeps:

- a **shared match cache**: subject to result, up to 1,024 entries, swept down to
  256 when full, protected by one reader-writer lock together with the trie;
- a small **private result cache** in each client connection, which is
  discarded whenever any subscription in the account changes.

Stored misses, sweeps and subscription changes take the write lock; lookups take
the read lock.

---

## Slide 1: Title (Ashutosh, 15 s)

- Title: **Making the NATS subject-match cache work under concurrency**
- Subtitle: Cache mechanisms, an adaptive policy, and an evaluation on Intel Xeon
- Names, course, Fall 2026.
- Clean, no figure.

## Slide 2: How NATS matches a message (Ashutosh, 45 s)

- Title: **Every message is matched against all subscriptions; a shared cache saves the work**
- Diagram (draw it), left to right:
  1. "Publisher" box sends `orders.created`.
  2. "Client's private cache (512 entries)", labelled "discarded on any subscription change".
  3. "Shared match cache (1,024 entries)" with a lock icon labelled "one read-write lock".
  4. "Subscription trie (wildcards * and >)".
  5. "Subscribers" receive the message.
  - Arrows: a hit at step 2 or 3 skips the trie; a miss walks the trie and then stores the result in the shared cache under the write lock.
- Three short labels under the diagram: "Hits take the read lock", "Stores and subscription changes take the write lock", "Full cache: drop down to 256 entries".

## Slide 3: The stock cache often hurts (Ashutosh, 1 min)

- Title: **Stock's cache is slower than no cache in 42 of 71 workloads**
- Figure: `figures/01_stock_cache_effect.png` (stock with its cache relative to the same server with the cache off, 16 workloads).
- Callouts, two or three short lines next to the figure:
  - Publishing with reused subjects: the cache helps (up to 1.67x).
  - Request/reply: the cache halves throughput (0.53x, 0.34x on 16 connections).
  - Subject pools larger than the cache: 0.42x.
- Small inset, from `data/mac_lockfree_hits.csv`: "A stock cache hit costs 8.6 ns on 1 core and 111.5 ns on 8", because every hit takes the shared read lock.
- Footnote: Intel Xeon Gold 6226 (PACE), 10 runs each; median 0.71x over 71 workloads (`data/pace_summary.csv`).

## Slide 4: Problem and questions (Ashutosh, 1 min)

- Title: **Goal: a cache that helps in every workload, and picks itself when it cannot**
- Left: "Why the stock cache loses", four short lines:
  - Every hit contends on one lock.
  - One-time subjects (reply inboxes, JetStream acks) flood the 1,024 entries.
  - Wildcard subscription changes scan the whole cache.
  - Each subscription change discards every client's private cache.
- Right: three numbered questions, one per part:
  1. **Part A.** Which mechanisms remove these costs?
  2. **Part B.** Can a policy choose the right mode per account at runtime?
  3. **Part C.** How do they perform end to end on real hardware?
- Bottom line: "Metrics: throughput and CPU per message. Requirement: never return a stale match."

## Slide 5: Five mechanisms, one per cost (Ashutosh, 1 min)

- Title: **Part A adds five mechanisms, each aimed at one cost**
- Table (cost on the left, mechanism on the right), all opt-in switches:

| Cost in stock | Mechanism | How |
| --- | --- | --- |
| Hits contend on the lock | **Lock-free reads** | Lock-free copy of the cache; hits take no lock |
| One-time subjects flood the cache | **Admission** | Store a subject only on its second miss |
| Wildcard changes scan the cache | **Trie index** | Index of cached subjects; update only matching entries |
| A disconnect drops the whole cache | **Selective invalidation** | Remove only the leaving client's entries |
| A stored miss holds the write lock for the whole match | **Optimistic store** | Match under the read lock, lock only to store |

- One line under the table: "Also: runtime mode switching, per-account counters and a shadow cache for Part B."
- Footnote: `docs/part-a.md`.

## Slide 6: Lock-free reads remove the scaling limit (Ashutosh, 1 min)

- Title: **Lock-free hits get faster with cores; stock hits get 13x slower**
- Two figures side by side:
  - Left: `figures/02_hit_scaling.png` (time per cache hit, 1-8 cores, Apple M4).
  - Right: `figures/03_core_scaling.png` (publishing throughput on PACE, 1-8 server cores).
- Two callouts: "2.3 ns vs 111.5 ns per hit at 8 cores (48x)" and "14.2M vs 5.6M msg/s at 8 cores (2.5x)".
- Footnote: left Apple M4 microbenchmark (`results/part-a/lockfree.txt`); right Intel Xeon, Part C phase 1 (`data/pace_cores.csv`).

## Slide 7: Results against stock NATS (Ashutosh, 1 min)

- Title: **All five mechanisms together: 1.9x stock NATS in the median, up to 4.9x**
- Figure: `figures/04_ours_vs_stock.png` (orange = ours, blue = stock with cache off, both relative to stock).
- Summary table beside or under it (from `data/pace_summary.csv`):

| Comparison over 71 workloads | Median | Faster | Equal (within 2%) | Slower |
| --- | ---: | ---: | ---: | ---: |
| Ours vs stock NATS | 1.92x | 62 | 5 | 4 |
| Ours vs cache off | 1.02x | 32 | 26 | 13 |

- One line: "We lose only when the subject pool is far larger than the cache (16,384 subjects)."
- Footnote: Intel Xeon Gold 6226 (PACE), 10 runs each, Part C phase 2.

## Slide 8: What matters and why (Ashutosh, 1 min)

- Title: **Lock-free reads and admission do most of the work; write-lock time explains the losses**
- Left: `figures/05_ablation.png` (throughput with one mechanism removed, relative to all on; Apple M4).
  - Callouts: "Without lock-free: down to 0.29x", "Without admission: 0.33x with one-time subjects".
- Right: `figures/06_lock_held.png` (cache on vs off against the share of time the write lock is held; colour is hit rate).
  - Callout: "84% hits and still 3.6x slower: the write lock was held 29% of the time (M4)."
  - Callout: "On the Xeon both write-lock time and hit rate separate publishing from request/reply."
- Footnote: `results/part-a/ablation.txt`, `results/part-a/locks.txt`, `results/part-a/pace_replication.txt`.

## Slide 9: Part B, choosing a mode per account (Krteyu, 1 min)

- Title: **Part B: switch each account's cache mode at runtime**
- Diagram (draw it), a loop:
  "Account sublist" -> "snapshot: lookups, hits, stores, wildcard work, evictions, write-lock time" -> "controller decides" -> "apply mode: Off / On / On+dense index / On+trie" -> back to the sublist.
- Three short lines:
  - Opt-in (`NATS_SLC_POLICY=1`); the interface is in `doc/NATS_AB_INTERFACE.md`.
  - The live rule switches between Off and On by hit rate.
  - Idle accounts wait for traffic; `no_sublist_cache` and fixed index settings are respected.
- Krteyu to confirm wording against `docs/part-b-findings.md`.

## Slide 10: A cost model was not enough (Krteyu, 1 min)

- Title: **A calibrated cost model picked the best mode in only 4 of 9 cases**
- Small table: workload, observed winner, predicted winner (from `docs/part-b-findings.md`, "Merged-revision model evaluation"):

| Workload | Observed winners | Predicted | Correct |
| --- | --- | --- | ---: |
| 8 s reuse phases | Trie, Scan, Dense | Trie, Trie, Trie | 1/3 |
| 8 s unique phases | Off, Off, Off | Off, Off, Off | 3/3 |
| Wildcard churn, high reuse | Off, Off, Off | Trie, Trie, Trie | 0/3 |

- One line: "Single-threaded costs miss lock contention between cores, which Part A's write-lock counters now measure."

## Slide 11: Adaptive beats fixed caching, not fixed off (Krteyu, 1.5 min)

- Title: **The adaptive policy gains 15-23% over a fixed cache; a fixed off is still faster**
- Figure: `figures/07_partb_adaptive.png` (alternating phases of 5, 8 and 15 s; throughput without a rate cap).
- Data: `data/partb_pace.csv`.
- One line: "The policy loses time after each phase change before it switches."
- Footnote: Intel Xeon (PACE), 10 runs, Part C phase 2 Part B job.

## Slide 12: Choosing per account does pay (Krteyu, 1.5 min)

- Title: **Choosing per account saves CPU over either global setting**
- Figure: `figures/08_partb_split.png` (two accounts, 400k publishes/s each: one reuse-heavy, one with 50% one-time subjects). The y-axis starts at 1,400 ns; say so on the slide.
- Table:

| Comparison (paired, 10 blocks) | CPU saved | Wins |
| --- | ---: | ---: |
| Split vs global optimized | 1.69% (24.7 ns/publish) | 9 of 10 |
| Split vs global off | 1.54% (22.3 ns/publish) | 9 of 10 |
| Split with duty-cycled observation vs global off | 30.0 ns/publish | 5 of 5 |

- One line: "Observing the accounts with the shadow cache 10% of the time costs about 1 ns per publish."
- Footnote: Apple M4, modes assigned by hand; `docs/part-b-findings.md`.

## Slide 13: How we measured (Manit, 1 min)

- Title: **Part C: 12,530 runs on dedicated Xeon nodes, zero correctness errors**
- Diagram (draw it): one PACE node, two sockets. Socket 1: "NATS server (4 or 8 cores)". Socket 2: "Load generator (8 cores)". Arrow between them labelled "TCP". A small box "correctness probe: subscribe, publish, check no stale result, 100 times/s".
- Bullet list, short:
  - Intel Xeon Gold 6226, 2 x 12 cores, exclusive nodes, server and harness pinned apart.
  - 10 runs per point, 5 s windows, configuration order rotated each run.
  - Same binary for cache on and off.
- Footnote: `results/pace-2026-11-27-followup/README.md` (branch `part-c-results`).

## Slide 14: Workloads (Manit, 1 min)

- Title: **Workloads cover the main ways NATS is used**
- Table:

| NATS usage | Workload | Subjects |
| --- | --- | --- |
| Microservices | Request/reply, mixed traffic | 512 services, unique reply inboxes |
| Event streaming | Publishing, 0-8 subscribers | 512 reused subjects, Zipf 0-1.5 |
| Changing subscriptions | Wildcard, literal and client churn | up to 20k changes/s requested |
| Large or one-time subject sets | 16,384-subject pools, 50% one-time | more than the cache holds |
| Scale | 4, 8, 16 connections; NUMA placement | |

- Footnote: Part C phase 2 plans: matched, zipf, accounts, mixed, conns, NUMA, rrcontrols.

## Slide 15: Results across connections (Manit, 1 min)

- Title: **Ours scales with connections; stock does not**
- Figure: `figures/09_connections.png`.
- Callouts: "Publishing: 25.4M vs 5.2M msg/s at 16 connections (4.9x)"; "Request/reply: ours matches cache off, stock falls to 140k req/s".
- Footnote: Intel Xeon (PACE), 8 server cores, `data/pace_conns.csv`.

## Slide 16: Where the cache should be off (Manit, 1 min)

- Title: **When subjects outnumber the cache, turning it off wins**
- Figure: `figures/10_zipf_pool_size.png` (publishing without subscribers, 512 vs 16,384 subjects).
- Two lines:
  - 512 subjects: ours 2.4x-2.6x stock.
  - 16,384 subjects: ours 0.80x-1.53x stock; cache off up to 2.4x. The policy should switch off here.
- Footnote: Intel Xeon (PACE), `data/pace_zipf.csv`.

## Slide 17: Conclusion (Manit, 1 min)

- Title: **The cache must stay cheap under contention, and turn off when subjects outnumber it**
- Three result lines, each with one number:
  - Part A: 1.9x stock NATS in the median over 71 workloads, up to 4.9x.
  - Part B: choosing per account saves 1.5-1.7% CPU; the live controller does not yet find those choices.
  - Part C: 12,530 runs on Xeon with zero errors; the main Part A results hold on both Apple M4 and Intel Xeon.
- Next step, one line: "Switch an account off when evictions per lookup stay high."
- Link: github.com/Ashuuu2606/Nats_optimization_CS7260

---

## Backup slides

### B1: Why request/reply was slow
- Title: **Request/reply lost throughput because subscription changes wipe private caches**
- Table from `data/mac_reqrep.csv`: stock 475k msg/s with probe vs 567k without; admission 633k; no cache 628k.
- Three lines: "Each change discards every client's private cache", "Requests fall to a shared cache full of one-time reply subjects", "Admission keeps them out: stores fall from 347k/s to 12k/s".
- Footnote: Apple M4, `results/part-a/reqrep.txt`.

### B2: Correctness
- Title: **No stale results in any run**
- Lines: differential test of 200,000 random operations against an uncached reference; concurrency tests under the Go race detector; injected-bug checks for every counting and locking path; the live probe in every PACE run (0 violations).
- Footnote: `docs/part-a.md`, Testing.

### B3: Part A switches
- The full switch table from `docs/part-a.md` (Mechanisms section).

## Data sources

| File | Contents | Origin |
| --- | --- | --- |
| `data/pace_workloads.csv` | Stock, stock with cache off and ours on 16 workloads | Part C phase 2, PACE |
| `data/pace_summary.csv` | Counts and medians over all 71 workloads | Part C phase 2, PACE |
| `data/pace_conns.csv`, `data/pace_zipf.csv` | Connection and subject-pool series | Part C phase 2, PACE |
| `data/pace_lockheld.csv` | Write-lock share, hit rate and cache effect per workload | Part C phase 2, PACE |
| `data/pace_cores.csv` | Throughput by server cores | Part C phase 1, PACE |
| `data/partb_pace.csv` | Part B adaptive vs fixed modes | Part C phase 2, Part B job |
| `data/partb_mac_split.csv` | Per-account split CPU per publish | Part B, Apple M4 |
| `data/mac_lockfree_hits.csv` | Time per cache hit by cores | Part A, Apple M4 |
| `data/mac_ablation.csv` | Throughput with one mechanism removed | Part A, Apple M4 |
| `data/mac_lockheld.csv` | Write-lock share and cache effect, 10 workloads | Part A, Apple M4 |
| `data/mac_reqrep.csv` | Request/reply with and without the probe | Part A, Apple M4 |
