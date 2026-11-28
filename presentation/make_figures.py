"""Draw the presentation figures from presentation/data/*.csv.

    python3 presentation/make_figures.py

Needs matplotlib. Writes PNG and SVG files to presentation/figures/.
"""
import csv
import os

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

HERE = os.path.dirname(os.path.abspath(__file__))
DATA, OUT = os.path.join(HERE, "data"), os.path.join(HERE, "figures")

STOCK, OFF, OURS, POLICY, DARK = "#9A9A9A", "#4C78A8", "#E8743B", "#54A24B", "#222222"
plt.rcParams.update({
    "font.family": "Helvetica Neue", "font.size": 18, "axes.titlesize": 19,
    "axes.labelsize": 18, "xtick.labelsize": 16, "ytick.labelsize": 16,
    "legend.fontsize": 16, "legend.frameon": False, "axes.spines.top": False,
    "axes.spines.right": False, "axes.edgecolor": "#555555", "axes.grid": True,
    "grid.color": "#E6E6E6", "grid.linewidth": 0.8, "axes.axisbelow": True,
    "figure.dpi": 100, "savefig.dpi": 300, "savefig.bbox": "tight",
})


# The ten workloads shown on the motivation and results slides, in order.
SHOWN = [
    "Publish, no subscribers, 16 conns",
    "Publish, 512 subjects (Zipf 1.1)",
    "Publish, 8 subs + 10k sub changes/s",
    "Request/reply",
    "Request/reply + 1k wildcard changes/s",
    "Request/reply, 16 conns",
    "Mixed microservice traffic",
    "Publish, 50% one-time subjects",
    "Request/reply, 16,384 services",
    "Publish, 16,384 subjects (uniform)",
]


def rows(name):
    with open(os.path.join(DATA, name)) as f:
        return list(csv.DictReader(f))


def save(fig, name):
    for ext in ("png", "svg"):
        fig.savefig(os.path.join(OUT, f"{name}.{ext}"), facecolor="white")
    plt.close(fig)


def millions(x, _):
    if x >= 1e6:
        return f"{x / 1e6:.1f}".rstrip("0").rstrip(".") + "M"
    return f"{x / 1e3:.0f}k"


def stock_cache_effect():
    """Stock's own cache against stock with the cache off, per workload."""
    by = {x["workload"]: x for x in rows("pace_workloads.csv")}
    r = [by[n] for n in SHOWN]
    names = [x["workload"] for x in r][::-1]
    effect = [1 / float(x["stock_off_vs_stock"]) for x in r][::-1]
    fig, ax = plt.subplots(figsize=(11, 7))
    colors = [OFF if e < 1 else STOCK for e in effect]
    ax.barh(names, effect, color=colors, height=0.65)
    ax.axvline(1, color=DARK, lw=1.2)
    ax.set_xscale("log")
    ax.set_xticks([0.33, 0.5, 1, 2])
    ax.set_xticklabels(["0.33x", "0.5x", "1x", "2x"])
    ax.set_xlabel("Stock NATS with its cache vs. with the cache off (log scale)")
    ax.xaxis.set_minor_formatter(matplotlib.ticker.NullFormatter())
    ax.set_xlim(0.3, 2.2)
    for i, e in enumerate(effect):
        ax.text(e * 1.03, i, f"{e:.2f}x", va="center", ha="left", fontsize=15)
    ax.text(0.97, len(effect) - 0.3, "cache helps", ha="right", va="bottom", fontsize=16, color="#555555", transform=ax.get_yaxis_transform())
    ax.text(0.03, len(effect) - 0.3, "cache hurts", ha="left", va="bottom", fontsize=16, color=OFF, transform=ax.get_yaxis_transform())
    ax.grid(axis="y", visible=False)
    save(fig, "01_stock_cache_effect")


def hit_scaling():
    r = rows("mac_lockfree_hits.csv")
    cores = [int(x["cores"]) for x in r]
    fig, ax = plt.subplots(figsize=(8, 5.5))
    ax.plot(cores, [float(x["stock_ns_per_hit"]) for x in r], "o-", color=STOCK, lw=3, ms=9, label="Stock")
    ax.plot(cores, [float(x["lockfree_ns_per_hit"]) for x in r], "o-", color=OURS, lw=3, ms=9, label="Ours (lock-free reads)")
    ax.set_yscale("log")
    ax.set_xticks(cores)
    ax.set_xlabel("Cores doing lookups")
    ax.set_ylabel("Time per cache hit (ns, log scale)")
    ax.set_yticks([2, 5, 10, 20, 50, 100])
    ax.set_yticklabels(["2", "5", "10", "20", "50", "100"])
    ax.yaxis.set_minor_formatter(matplotlib.ticker.NullFormatter())
    ax.set_ylim(1.5, 160)
    for x in r:
        c = int(x["cores"])
        st, lf = float(x["stock_ns_per_hit"]), float(x["lockfree_ns_per_hit"])
        up, down = (0, 10), (0, -20)
        ax.annotate(f"{st:g}", (c, st), textcoords="offset points", xytext=down if st < lf else up, ha="center", fontsize=15, color="#555555")
        ax.annotate(f"{lf:g}", (c, lf), textcoords="offset points", xytext=up if st < lf else down, ha="center", fontsize=15, color=OURS)
    ax.legend(loc="center right")
    save(fig, "02_hit_scaling")


def core_scaling():
    r = rows("pace_cores.csv")
    fig, ax = plt.subplots(figsize=(8, 5.5))
    for cfg, color, label in (("lockfree", OURS, "Ours (lock-free reads)"), ("stock", STOCK, "Stock"), ("nocache", OFF, "Stock, cache off")):
        pts = sorted((int(x["cores"]), float(x["msgs_per_s"])) for x in r if x["config"] == cfg)
        ax.plot([p[0] for p in pts], [p[1] for p in pts], "o-", color=color, lw=3, ms=9, label=label)
    ax.set_xticks([1, 2, 4, 8])
    ax.set_xlabel("Server cores")
    ax.set_ylabel("Messages/s (publishing, no subscribers)")
    ax.yaxis.set_major_formatter(matplotlib.ticker.FuncFormatter(millions))
    ax.legend(loc="center right", bbox_to_anchor=(1.0, 0.62))
    ax.set_xlim(0.6, 9.2)
    for y, label in ((14.2e6, "14.2M"), (5.6e6, "5.6M"), (3.3e6, "3.3M")):
        ax.annotate(label, (8, y), textcoords="offset points", xytext=(10, 0), va="center", fontsize=15)
    save(fig, "03_core_scaling")


def ours_vs_stock():
    by = {x["workload"]: x for x in rows("pace_workloads.csv")}
    r = [by[n] for n in SHOWN]
    names = [x["workload"] for x in r][::-1]
    off = [float(x["stock_off_vs_stock"]) for x in r][::-1]
    ours = [float(x["ours_vs_stock"]) for x in r][::-1]
    y = np.arange(len(names))
    fig, ax = plt.subplots(figsize=(11.5, 7.5))
    ax.barh(y + 0.2, ours, height=0.38, color=OURS, label="Ours (all five mechanisms)")
    ax.barh(y - 0.2, off, height=0.38, color=OFF, label="Stock, cache off")
    ax.axvline(1, color=DARK, lw=1.2)
    ax.set_yticks(y)
    ax.set_yticklabels(names)
    ax.set_xlabel("Throughput relative to stock NATS (stock = 1x)")
    ax.set_xlim(0, 5.5)
    for i, v in enumerate(ours):
        ax.text(v + 0.05, i + 0.2, f"{v:.2f}x", va="center", fontsize=15, color=OURS, fontweight="bold")
    ax.grid(axis="y", visible=False)
    ax.legend(loc="lower right")
    save(fig, "04_ours_vs_stock")


def ablation():
    r = rows("mac_ablation.csv")
    cols = ["no-lockfree", "no-admit", "no-trie", "no-optstore", "no-selrb", "nocache"]
    labels = ["without\nlock-free", "without\nadmission", "without\ntrie", "without\noptim. store", "without\nselective inv.", "cache\noff"]
    m = np.array([[float(x[c]) for c in cols] for x in r])
    fig, ax = plt.subplots(figsize=(12, 5.2))
    cmap = matplotlib.colors.LinearSegmentedColormap.from_list("loss", ["#A8471B", OURS, "#FBE3D6", "#FFFFFF"])
    im = ax.imshow(np.minimum(m, 1), cmap=cmap, vmin=0.25, vmax=1, aspect="auto")
    ax.set_xticks(range(len(cols)))
    ax.set_xticklabels(labels)
    ax.set_yticks(range(len(r)))
    ax.set_yticklabels([x["workload"] for x in r])
    ax.grid(False)
    for i in range(m.shape[0]):
        for j in range(m.shape[1]):
            ax.text(j, i, f"{m[i, j]:.2f}", ha="center", va="center", fontsize=16,
                    color="white" if m[i, j] < 0.6 else DARK, fontweight="bold" if m[i, j] < 0.9 else "normal")
    ax.axvline(len(cols) - 1.5, color="#555555", lw=2)
    ax.set_title("Throughput relative to all mechanisms on (1.00 = no loss)", fontsize=16, loc="left", pad=12)
    save(fig, "05_ablation")


def lock_held():
    mac, pace = rows("mac_lockheld.csv"), rows("pace_lockheld.csv")
    fig, axes = plt.subplots(1, 2, figsize=(13, 5.2), sharey=True)
    for ax, data, title in ((axes[0], mac, "Apple M4, 10 workloads"), (axes[1], pace, "Intel Xeon (PACE), 71 workloads")):
        held = [100 * float(x["held_share"]) for x in data]
        eff = [float(x["cache_vs_nocache"]) for x in data]
        hit = [float(x["hit_rate"]) for x in data]
        cmap = matplotlib.colors.LinearSegmentedColormap.from_list("hits", ["#4C78A8", "#D9D9D9", OURS])
        sc = ax.scatter(held, eff, c=hit, cmap=cmap, vmin=0, vmax=1, s=90, edgecolor="#333333", linewidth=0.5)
        ax.axhline(1, color=DARK, lw=1)
        ax.set_yscale("log")
        ax.set_yticks([0.25, 0.5, 1, 2])
        ax.set_yticklabels(["0.25x", "0.5x", "1x", "2x"])
        ax.yaxis.set_minor_formatter(matplotlib.ticker.NullFormatter())
        ax.set_xlabel("Share of time the write lock is held (%)")
        ax.set_title(title)
    axes[0].set_ylabel("Cache on vs. cache off")
    cb = fig.colorbar(sc, ax=axes, fraction=0.025, pad=0.02)
    cb.set_label("Cache hit rate")
    save(fig, "06_lock_held")


def partb_pace():
    r = rows("partb_pace.csv")
    sched = ["phase-5", "phase-8", "phase-15"]
    cfgs = [("stock", STOCK, "Stock"), ("integrated-scan", "#C9C9C9", "Fixed cache on"), ("adaptive", POLICY, "Adaptive policy"), ("off", OFF, "Fixed cache off")]
    val = {(x["schedule"], x["config"]): float(x["in_msgs_per_s"]) for x in r}
    fig, ax = plt.subplots(figsize=(11, 6))
    w = 0.2
    for i, (c, color, label) in enumerate(cfgs):
        ys = [val[(s, c)] for s in sched]
        bars = ax.bar(np.arange(3) + (i - 1.5) * w, ys, width=w, color=color, label=label)
        for b, v in zip(bars, ys):
            ax.text(b.get_x() + b.get_width() / 2, v + 1.5e4, f"{v / 1e6:.2f}M", ha="center", fontsize=13)
    ax.set_xticks(range(3))
    ax.set_xticklabels(["phases of 5 s", "phases of 8 s", "phases of 15 s"])
    ax.set_ylabel("Messages/s (no rate cap)")
    ax.set_ylim(0, 1.4e6)
    ax.yaxis.set_major_formatter(matplotlib.ticker.FuncFormatter(lambda x, _: f"{x / 1e6:.1f}M"))
    ax.legend(ncol=2, loc="upper center", bbox_to_anchor=(0.5, 1.2))
    ax.grid(axis="x", visible=False)
    save(fig, "07_partb_adaptive")


def partb_split():
    r = [x for x in rows("partb_mac_split.csv") if x["study"] == "four-arm"]
    labels = {"A": "Off for\nboth", "C": "3 mechanisms\nfor both", "B": "Split\n4 mech. / off", "D": "Split\n3 mech. / off"}
    order = ["C", "A", "B", "D"]
    v = {x["arm"]: float(x["cpu_ns_per_publish"]) for x in r}
    fig, ax = plt.subplots(figsize=(10, 5.8))
    colors = [STOCK, OFF, "#F2B48F", OURS]
    bars = ax.bar([labels[a] for a in order], [v[a] for a in order], color=colors, width=0.6)
    for b, a in zip(bars, order):
        ax.text(b.get_x() + b.get_width() / 2, v[a] + 1, f"{v[a]:,.0f}", ha="center", fontsize=16)
    ax.set_ylim(1400, 1470)
    ax.set_ylabel("Server CPU per publish (ns, lower is better)")
    ax.text(0.99, 0.97, "axis starts at 1,400 ns", transform=ax.transAxes, ha="right", va="top", fontsize=14, color="#777777")
    ax.grid(axis="x", visible=False)
    save(fig, "08_partb_split")


def conns():
    r = rows("pace_conns.csv")
    titles = {"pub0-conns": "Publishing, no subscribers", "rr-conns": "Request/reply", "pub8-lchurn10k-conns": "8 subscribers, 10k changes/s"}
    fig, axes = plt.subplots(1, 3, figsize=(16, 5.2))
    for ax, (w, title) in zip(axes, titles.items()):
        d = [x for x in r if x["workload"] == w]
        n = [int(x["conns"]) for x in d]
        for k, color, label in (("ours", OURS, "Ours"), ("stock", STOCK, "Stock"), ("stock_cache_off", OFF, "Stock, cache off")):
            ax.plot(n, [float(x[k]) for x in d], "o-", color=color, lw=3, ms=8, label=label)
        ax.set_xticks(n)
        ax.set_xlabel("Client connections")
        ax.set_title(title)
        ax.yaxis.set_major_formatter(matplotlib.ticker.FuncFormatter(millions))
        ax.set_ylim(bottom=0)
    axes[0].set_ylabel("Throughput (msg/s or req/s)")
    axes[0].legend(loc="center right")
    save(fig, "09_connections")


def zipf():
    r = [x for x in rows("pace_zipf.csv") if x["workload"] == "pub0"]
    labels = [f"Zipf {x['zipf']}" for x in r]
    stock = np.array([float(x["stock"]) for x in r])
    fig, ax = plt.subplots(figsize=(13, 5.8))
    w = 0.27
    x = np.arange(len(r))
    for i, (k, color, label) in enumerate((("stock", STOCK, "Stock"), ("stock_cache_off", OFF, "Stock, cache off"), ("ours", OURS, "Ours"))):
        ax.bar(x + (i - 1) * w, np.array([float(y[k]) for y in r]) / stock, width=w, color=color, label=label)
    ax.axhline(1, color=DARK, lw=1)
    ax.set_xticks(x)
    ax.set_xticklabels(labels)
    ax.set_ylabel("Throughput relative to stock")
    ax.axvline(2.5, color="#BBBBBB", lw=1, ls="--")
    ax.text(1, 2.85, "512 subjects: fit in the cache", ha="center", fontsize=16, color="#555555")
    ax.text(4, 2.85, "16,384 subjects: 16x the cache", ha="center", fontsize=16, color="#555555")
    ax.set_ylim(0, 3.0)
    ax.legend(loc="upper center", ncol=3, bbox_to_anchor=(0.5, 1.15))
    ax.grid(axis="x", visible=False)
    save(fig, "10_zipf_pool_size")


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    for f in (stock_cache_effect, hit_scaling, core_scaling, ours_vs_stock, ablation, lock_held, partb_pace, partb_split, conns, zipf):
        f()
