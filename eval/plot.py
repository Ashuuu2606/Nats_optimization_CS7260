"""Plots Part C results (harness JSON lines) as PNGs for the report.

    eval/plot.sh results/part-c/<file>.jsonl [...]      # writes results/part-c/plots/

Per input file, depending on its labels:
  - sweeps (labels "<family>@<value>"): throughput, and p99 latency for
    round-trip traffic, against the swept value, one line per configuration;
  - phase runs (time series): throughput over time, phase B shaded;
  - everything else: heatmaps of median throughput relative to stock and to
    parta-off (Part A with every switch off, the baseline for mechanisms),
    workloads x configurations.
Medians over repetitions throughout; sweeps shade the 95% confidence interval
of the median where there are at least 6 repetitions. Each configuration keeps one color and
line style in every plot.
"""
import collections
import json
import os
import statistics
import sys

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402
from matplotlib.colors import LinearSegmentedColormap, TwoSlopeNorm  # noqa: E402

# Chart chrome and ink (reference palette, light mode).
SURFACE = "#fcfcfb"
INK = "#0b0b0b"
INK_2 = "#52514c"
GRID = "#e1e0d9"
NEUTRAL = "#8a8983"

# Categorical slots in fixed order; configuration -> (color, line style).
# Variants share their base configuration's hue with a different dash, so
# identity never rests on color alone and never needs a ninth hue.
S = ["#2a78d6", "#eb6834", "#1baf7a", "#eda100", "#e87ba4", "#008300", "#6250d6", "#e34948"]
STYLE = {
    "stock": (INK, "-"),
    "stock-noprobe": (INK, "--"),
    "nocache": (NEUTRAL, "--"),
    "lockfree": (S[0], "-"),
    "admit+lockfree": (S[0], "--"),
    "lockfree-noprobe": (S[0], ":"),
    "admit": (S[1], "-"),
    "trie": (S[2], "-"),
    "dense": (S[2], ":"),
    "trie+selrb": (S[3], "-"),
    "admit+trie+selrb+lockfree": (S[4], "-"),
    "lfu": (S[5], "-"),
    "parta-off": (S[6], "-"),
    "policy": (S[7], "-"),
}


def median_ci(v):
    """Distribution-free confidence interval of at least 95% for the median
    (order statistics k and n+1-k), as in the harness summary; None below 6
    values."""
    n = len(v)
    k, cum, p = 0, 0.0, 0.5 ** n
    for i in range(n):
        if cum + p > 0.025:
            break
        cum += p
        k = i + 1
        p = p * (n - i) / (i + 1)
    if k < 1:
        return None
    s = sorted(v)
    return s[k - 1], s[n - k]


def style(config):
    return STYLE.get(config, (NEUTRAL, ":"))


def throughput(r):
    a = r["args"]
    t = a.get("traffic")
    if t in ("reqrep", "mixed"):
        return r["reqs_per_s"], "requests/s"
    if t == "js" or (t == "mqtt" and a.get("mqttqos") == "1"):
        return r["reqs_per_s"], "acknowledged publishes/s"
    if r.get("accounts"):
        return r["accounts"][0]["throughput"], "account A messages in/s"
    return r["in_msgs_per_s"], "messages in/s"


def has_latency(r):
    a = r["args"]
    return a.get("traffic") in ("reqrep", "mixed", "js") or (a.get("traffic") == "mqtt" and a.get("mqttqos") == "1")


def human(x, _=None):
    for div, suf in ((1e6, "M"), (1e3, "k")):
        if abs(x) >= div:
            return ("%.1f" % (x / div)).rstrip("0").rstrip(".") + suf
    return "%g" % x


def setup(ax, title, ylabel, xlabel=None):
    ax.set_facecolor(SURFACE)
    ax.set_title(title, loc="left", fontsize=10, color=INK)
    ax.set_ylabel(ylabel, color=INK_2, fontsize=9)
    if xlabel:
        ax.set_xlabel(xlabel, color=INK_2, fontsize=9)
    ax.grid(True, axis="y", color=GRID, linewidth=0.8)
    ax.set_axisbelow(True)
    for side in ("top", "right"):
        ax.spines[side].set_visible(False)
    for side in ("left", "bottom"):
        ax.spines[side].set_color(GRID)
    ax.tick_params(colors=INK_2, labelsize=8)
    ax.yaxis.set_major_formatter(matplotlib.ticker.FuncFormatter(human))


def order(configs):
    known = list(STYLE)
    return sorted(configs, key=lambda c: known.index(c) if c in known else len(known))


def line(ax, xs, ys, config):
    color, dash = style(config)
    ax.plot(xs, ys, color=color, linestyle=dash, linewidth=2, marker="o", markersize=4,
            markeredgecolor=SURFACE, markeredgewidth=1, label=config, zorder=3)
    return (xs[-1], ys[-1], config)


def direct_labels(ax, ends, min_gap_px=11):
    """Labels line ends, spreading labels apart vertically so they never
    overlap; the legend still carries every identity."""
    fig = ax.figure
    fig.canvas.draw()
    to_px = ax.transData.transform
    pts = sorted(((to_px((x, y))[1], x, y, name) for x, y, name in ends), key=lambda p: p[0])
    placed = []
    for py, x, y, name in pts:
        if placed and py - placed[-1] < min_gap_px:
            py = placed[-1] + min_gap_px
        placed.append(py)
        dy = py - to_px((x, y))[1]
        ax.annotate(name, (x, y), xytext=(6, dy), textcoords="offset points",
                    fontsize=8, color=INK_2, va="center")


def sweep_plots(runs, stem, outdir, written):
    fams = collections.defaultdict(lambda: collections.defaultdict(lambda: collections.defaultdict(list)))
    lat = {}
    unit = {}
    for r in runs:
        fam, val = r["label"].split("@", 1)
        thr, u = throughput(r)
        fams[fam][r["config"]][float(val)].append((thr, r["lat_p99_us"]))
        lat[fam], unit[fam] = has_latency(r), u
    for fam, by_cfg in fams.items():
        panels = 2 if lat[fam] else 1
        fig, axes = plt.subplots(1, panels, figsize=(6.2 * panels, 3.8), facecolor=SURFACE, squeeze=False)
        axes = axes[0]
        xs_all = sorted({x for c in by_cfg.values() for x in c})
        configs = order(by_cfg)
        ends = [[] for _ in axes]
        for c in configs:
            xs = sorted(by_cfg[c])
            ends[0].append(line(axes[0], xs, [statistics.median(v[0] for v in by_cfg[c][x]) for x in xs], c))
            cis = [median_ci([v[0] for v in by_cfg[c][x]]) for x in xs]
            if all(cis):
                axes[0].fill_between(xs, [lo for lo, _ in cis], [hi for _, hi in cis],
                                     color=style(c)[0], alpha=0.12, linewidth=0, zorder=2)
            if lat[fam]:
                ends[1].append(line(axes[1], xs, [statistics.median(v[1] for v in by_cfg[c][x]) for x in xs], c))
        xlabel = sweep_xlabel(fam)
        setup(axes[0], "%s: throughput" % fam, unit[fam], xlabel)
        if lat[fam]:
            setup(axes[1], "%s: p99 latency" % fam, "microseconds", xlabel)
        for ax in axes:
            if xs_all and max(xs_all) / max(min(x for x in xs_all if x > 0) if any(x > 0 for x in xs_all) else 1, 1e-9) >= 50:
                ax.set_xscale("symlog", linthresh=max(min(x for x in xs_all if x > 0), 1))
            ax.set_xticks(xs_all)
            ax.xaxis.set_major_formatter(matplotlib.ticker.FuncFormatter(human))
            ax.set_ylim(bottom=0)
        axes[-1].legend(frameon=False, fontsize=8, loc="center left", bbox_to_anchor=(1.02, 0.5))
        fig.tight_layout()
        if panels > 1:
            fig.subplots_adjust(wspace=0.38)  # room for the left panel's end labels
        if len(configs) <= 4:  # direct labels only for a few series
            for ax, e in zip(axes, ends):
                direct_labels(ax, e)
        path = os.path.join(outdir, "%s_%s.png" % (stem, fam))
        fig.savefig(path, dpi=160, facecolor=SURFACE)
        plt.close(fig)
        written.append(path)


def sweep_xlabel(fam):
    if "cores" in fam:
        return "server cores (GOMAXPROCS)"
    if "onetime" in fam:
        return "fraction of messages to one-time subjects"
    if "cchurn" in fam:
        return "client connects + disconnects per second"
    if "partA" in fam:
        return "literal subscribe+unsubscribe pairs per second"
    if "churn" in fam:
        return "subscribe+unsubscribe pairs per second"
    return fam.split("-")[-1]


def phase_plots(runs, stem, outdir, written):
    by_label = collections.defaultdict(lambda: collections.defaultdict(list))
    for r in runs:
        by_label[r["label"]][r["config"]].append(r)
    for lab, by_cfg in by_label.items():
        fig, ax = plt.subplots(figsize=(10, 3.8), facecolor=SURFACE)
        unit = None
        bands = None
        for c in order(by_cfg):
            reps = by_cfg[c]
            n = min(len(r["series"]) for r in reps)
            ts = [reps[0]["series"][i]["t"] for i in range(n)]
            ys = []
            for i in range(n):
                vals = []
                for r in reps:
                    s = r["series"][i]
                    v, unit = throughput({"args": r["args"], "reqs_per_s": s["reqs_per_s"],
                                          "pubs_per_s": s["pubs_per_s"], "in_msgs_per_s": s["in_msgs_per_s"]})
                    vals.append(v)
                ys.append(statistics.median(vals))
            color, dash = style(c)
            ax.plot(ts, ys, color=color, linestyle=dash, linewidth=2, label=c, zorder=3)
            if bands is None:
                bands = phase_bands(go_seconds(reps[0]["args"]["phase"]), ts[-1] if ts else 0)
        for a, b in bands or []:
            ax.axvspan(a, b, color=GRID, alpha=0.6, linewidth=0, zorder=1)
        setup(ax, "%s: throughput over time (shaded: phase B, churn and new subjects)" % lab, unit, "seconds")
        ax.set_ylim(bottom=0)
        ax.legend(frameon=False, fontsize=8, loc="center left", bbox_to_anchor=(1.01, 0.5))
        fig.tight_layout()
        path = os.path.join(outdir, "%s_%s.png" % (stem, lab))
        fig.savefig(path, dpi=160, facecolor=SURFACE)
        plt.close(fig)
        written.append(path)


def go_seconds(d):
    """Parses a Go duration like 5s, 500ms or 1m30s."""
    total, num = 0.0, ""
    units = {"h": 3600, "m": 60, "s": 1, "ms": 1e-3, "us": 1e-6, "µs": 1e-6, "ns": 1e-9}
    i = 0
    while i < len(d):
        if d[i].isdigit() or d[i] == ".":
            num += d[i]
            i += 1
            continue
        u = d[i:i + 2] if d[i:i + 2] in units else d[i]
        total += float(num) * units[u]
        num, i = "", i + len(u)
    return total


def phase_bands(length, end):
    # The harness starts phase A at the start of the window and flips every
    # `length` seconds, so B occupies [L, 2L), [3L, 4L), ...
    bands, t = [], length
    while length > 0 and t < end:
        bands.append((t, min(t + length, end)))
        t += 2 * length
    return bands


def heatmap(runs, stem, outdir, written, base_cfg="stock"):
    med = collections.defaultdict(list)
    labels, configs = [], []
    for r in runs:
        med[(r["label"], r["config"])].append(throughput(r)[0])
        if r["label"] not in labels:
            labels.append(r["label"])
        if r["config"] not in configs:
            configs.append(r["config"])
    if base_cfg not in configs:
        return
    configs = [c for c in order(configs) if c != base_cfg]
    grid = []
    for lab in labels:
        base = statistics.median(med[(lab, base_cfg)]) if med[(lab, base_cfg)] else None
        grid.append([statistics.median(med[(lab, c)]) / base if base and med[(lab, c)] else float("nan") for c in configs])
    finite = [v for row in grid for v in row if v == v]
    lo, hi = min(finite + [0.99]), max(finite + [1.01])
    # Diverging: orange (worse than the base) -> neutral gray at 1.0 -> blue (better).
    cmap = LinearSegmentedColormap.from_list("div", ["#c2410c", "#f4c9b4", "#efeeea", "#b7d3f6", "#1c5cab"])
    norm = TwoSlopeNorm(vmin=min(lo, 0.5), vcenter=1.0, vmax=max(hi, 1.5))
    fig, ax = plt.subplots(figsize=(max(6.5, 2.0 + 1.05 * len(configs)), 1.2 + 0.42 * len(labels)), facecolor=SURFACE)
    ax.imshow(grid, cmap=cmap, norm=norm, aspect="auto")
    for i, row in enumerate(grid):
        for j, v in enumerate(row):
            if v == v:
                ax.text(j, i, "%.2f" % v, ha="center", va="center", fontsize=8,
                        color="#ffffff" if (v > 2.2 or v < 0.6) else INK)
    ax.set_xticks(range(len(configs)))
    ax.set_xticklabels(configs, rotation=30, ha="right", fontsize=8, color=INK_2)
    ax.set_yticks(range(len(labels)))
    ax.set_yticklabels(labels, fontsize=8, color=INK_2)
    ax.set_xticks([x - 0.5 for x in range(1, len(configs))], minor=True)
    ax.set_yticks([y - 0.5 for y in range(1, len(labels))], minor=True)
    ax.grid(which="minor", color=SURFACE, linewidth=2)
    ax.tick_params(which="both", length=0)
    for s in ax.spines.values():
        s.set_visible(False)
    ax.set_title("Median throughput relative to %s\n1.00 = %s, blue = faster, orange = slower" % (base_cfg, base_cfg),
                 loc="left", fontsize=10, color=INK)
    fig.tight_layout()
    path = os.path.join(outdir, "%s_vs_%s.png" % (stem, base_cfg))
    fig.savefig(path, dpi=160, facecolor=SURFACE)
    plt.close(fig)
    written.append(path)


def main(files):
    written = []
    for f in files:
        runs = []
        with open(f) as fh:
            for ln in fh:
                try:
                    r = json.loads(ln)
                except ValueError:
                    continue
                if r.get("label"):
                    runs.append(r)
        if not runs:
            continue
        outdir = os.path.join(os.path.dirname(f) or ".", "plots")
        os.makedirs(outdir, exist_ok=True)
        stem = os.path.splitext(os.path.basename(f))[0]
        sweeps = [r for r in runs if "@" in r["label"]]
        phases = [r for r in runs if "@" not in r["label"] and r.get("series")]
        rest = [r for r in runs if "@" not in r["label"] and not r.get("series")]
        if sweeps:
            sweep_plots(sweeps, stem, outdir, written)
        if phases:
            phase_plots(phases, stem, outdir, written)
        if rest:
            heatmap(rest, stem, outdir, written)
            heatmap(rest, stem, outdir, written, "parta-off")
    for p in written:
        print(p)


if __name__ == "__main__":
    main(sys.argv[1:])
