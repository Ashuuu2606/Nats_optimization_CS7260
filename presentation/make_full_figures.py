"""Draw the full-system figures (mechanisms plus policy against stock).

    python3 presentation/make_full_figures.py

Reads presentation/data/full_*.csv and writes PNG and SVG files to
presentation/figures/, in the style and palette of make_figures.py.
"""
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

from make_figures import DARK, OURS, STOCK, rows, save

FULL = "#F3B48C"      # mechanisms, cache always on
NOADMIT = "#EE9563"   # ours without admission
POOLS = [512, 896, 1536, 2048, 4096, 16384]


def w3_cpu():
    r = rows("full_w3_cpu.csv")
    fig, ax = plt.subplots(figsize=(12, 5.6))
    y = [5.2, 4.2, 3.2, 1.6, 0.6]
    colors = [OURS, FULL, FULL, OURS, OURS]
    for yi, x, c in zip(y, r, colors):
        blocks = [float(x[k]) for k in ("b1", "b2", "b3")]
        med = float(x["median"])
        ax.barh(yi, med, height=0.62, color=c)
        ax.scatter(blocks, [yi] * 3, s=46, color=DARK, zorder=3)
        ax.text(max(max(blocks), med, 0) + 1.0, yi, f"{med:+.1f}%".replace("+-", "-"), va="center",
                fontsize=17, fontweight="bold", color=DARK)
    ax.set_yticks(y)
    ax.set_yticklabels([x["row"] for x in r])
    ax.axvline(0, color="#555555", lw=1.2)
    ax.set_xlim(-6, 40)
    ax.set_ylim(0, 5.8)
    ax.set_xticks([0, 10, 20, 30])
    ax.set_xticklabels(["0%", "10%", "20%", "30%"])
    ax.set_xlabel("Server CPU per delivered message, saving vs stock")
    ax.grid(axis="y", visible=False)
    ax.text(39.5, 2.4, "dots = the 3 paired blocks", ha="right", va="center", fontsize=14, color="#666666")
    save(fig, "11_full_w3_cpu")


def policy_timeline():
    r = rows("full_policy_timeline.csv")
    t = [float(x["t_s"]) for x in r] + [90.0]
    on = [1 if x["mode"] == "on" else 0 for x in r]
    fig, ax = plt.subplots(figsize=(12, 4.0))
    ax.axvspan(0, 45, color="#F4F4F4", zorder=0)
    ax.step(t, on + [on[-1]], where="post", color=OURS, lw=3.5)
    ax.set_yticks([0, 1])
    ax.set_yticklabels(["Cache off", "Cache on"])
    ax.set_ylim(-0.35, 1.75)
    ax.set_xlim(0, 90)
    ax.set_xticks([0, 15, 30, 45, 60, 75, 90])
    ax.set_xlabel("Seconds into the run")
    ax.grid(axis="y", visible=False)
    ax.text(22.5, 1.55, "every subject new", ha="center", fontsize=16, color=DARK)
    ax.text(67.5, 1.55, "896 subjects repeat", ha="center", fontsize=16, color=DARK)
    ax.text(22.5, 1.3, "tries the cache for about 6 s, then turns it off again", ha="center", fontsize=14, color="#666666")
    ax.text(67.5, 1.3, "stays on", ha="center", fontsize=14, color="#666666")
    save(fig, "12_full_policy_timeline")


def sweep(kind, name, ylim):
    r = [x for x in rows("full_subject_sweep.csv") if x["workload"] == kind]
    ours = [float(x["ours_ratio"]) for x in r]
    full = [float(x["full_ratio"]) for x in r]
    fig, ax = plt.subplots(figsize=(12, 5.6))
    ax.axhline(1, color="#555555", lw=1.5)
    ax.axvline(1024, color="#AAAAAA", lw=1.2, ls="--")
    ax.text(1080, ylim[1] * 0.97, "shared cache:\n1,024 entries", va="top", fontsize=14, color="#666666")
    ax.plot(POOLS, full, "o-", color=FULL, lw=3, ms=9, label="All five mechanisms, always on")
    ax.plot(POOLS, ours, "o-", color=OURS, lw=3.5, ms=10, label="Ours (mechanisms + policy)")
    for p, v in zip(POOLS, ours):
        if v < 1:  # below the always-on line, clear of both lines
            ax.text(p, 0.36, f"{v:.2f}x", ha="center", fontsize=15, color=OURS, fontweight="bold")
            continue
        ax.annotate(f"{v:.2f}x", (p, v), textcoords="offset points", xytext=(0, 14), ha="center",
                    fontsize=15, color=OURS, fontweight="bold")
    ax.text(25000, 1.03, "stock", ha="right", va="bottom", fontsize=15, color="#555555")
    ax.set_xscale("log", base=2)
    ax.set_xticks(POOLS)
    ax.set_xticklabels([f"{p:,}" for p in POOLS])
    ax.minorticks_off()
    ax.set_xlim(420, 26000)
    ax.set_ylim(*ylim)
    ax.set_xlabel("Distinct subjects published")
    ax.set_ylabel("Throughput relative to stock")
    ax.legend(loc="lower right" if kind == "churn" else "upper right")
    save(fig, name)


def churn_rate():
    r = rows("full_churn_rate.csv")
    fig, ax = plt.subplots(figsize=(12, 5.6))
    x = np.arange(3)
    w = 0.36
    for k, (kind, color, label) in enumerate((("literal", FULL, "Literal subjects"),
                                             ("wildcard", OURS, "Wildcards matching the traffic"))):
        v = [float(e["ours_ratio"]) for e in r if e["kind"] == kind]
        xs = x + (k - 0.5) * w
        ax.bar(xs, v, width=w, color="white" if kind == "literal" else OURS, edgecolor=OURS, lw=2,
               hatch="//" if kind == "literal" else None, label=label)
        for xi, vi in zip(xs, v):
            ax.text(xi, vi + 0.06, f"{vi:.2f}x", ha="center", fontsize=16, color=DARK,
                    fontweight="bold" if vi > 2 else "normal")
    ax.axhline(1, color="#555555", lw=1.5)
    ax.text(2.82, 1.03, "stock", ha="right", va="bottom", fontsize=15, color="#555555")
    ax.set_xticks(x)
    ax.set_xticklabels(["100", "500", "2,000"])
    ax.set_xlim(-0.6, 2.85)
    ax.set_ylim(0, 3.9)
    ax.set_xlabel("Subscribe and unsubscribe pairs per second")
    ax.set_ylabel("Ours, throughput relative to stock")
    ax.grid(axis="x", visible=False)
    ax.legend(loc="upper left")
    save(fig, "14_full_churn_rate")


def phases():
    r = rows("full_phases.csv")
    cfgs = (("stock", STOCK, "Stock"), ("full", FULL, "All five mechanisms, always on"),
            ("ours_noadmit", NOADMIT, "Ours without admission"), ("ours", OURS, "Ours (mechanisms + policy)"))
    fig, ax = plt.subplots(figsize=(12, 5.6))
    x = np.arange(len(r))
    w = 0.2
    for k, (key, color, label) in enumerate(cfgs):
        v = [float(e[key]) for e in r]
        xs = x + (k - 1.5) * w
        ax.bar(xs, v, width=w, color=color, label=label)
        for xi, vi in zip(xs, v):
            ax.text(xi, vi + 0.025, f"{vi:.2f}x", ha="center", fontsize=15, color=DARK,
                    fontweight="bold" if key == "ours" else "normal")
    ax.set_xticks(x)
    ax.set_xticklabels([f"switches every {e['phase']}" for e in r])
    ax.set_ylim(0, 1.95)
    ax.set_ylabel("Throughput relative to stock")
    ax.grid(axis="x", visible=False)
    ax.legend(loc="upper center", ncol=2, bbox_to_anchor=(0.5, 1.02))
    save(fig, "15_full_phases")


def ablation():
    r = rows("full_ablation.csv")
    cols = ["no-lockfree", "no-admit", "no-optstore", "no-selrb"]
    labels = ["without\nlock-free", "without\nadmission", "without\noptim. store", "without\nselective inv."]
    m = np.array([[float(x[c]) for c in cols] for x in r])
    fig, ax = plt.subplots(figsize=(11, 4.0))
    cmap = matplotlib.colors.LinearSegmentedColormap.from_list("loss", ["#A8471B", OURS, "#FBE3D6", "#FFFFFF"])
    ax.imshow(np.minimum(m, 1), cmap=cmap, vmin=0.25, vmax=1, aspect="auto")
    ax.set_xticks(range(len(cols)))
    ax.set_xticklabels(labels)
    ax.set_yticks(range(len(r)))
    ax.set_yticklabels([x["workload"] for x in r])
    ax.grid(False)
    for i in range(m.shape[0]):
        for j in range(m.shape[1]):
            ax.text(j, i, f"{m[i, j]:.2f}", ha="center", va="center", fontsize=16,
                    color="white" if m[i, j] < 0.6 else DARK, fontweight="bold" if m[i, j] < 0.9 else "normal")
    ax.set_title("Throughput relative to ours with everything on (1.00 = no loss)", fontsize=16, loc="left", pad=12)
    save(fig, "17_full_ablation")


if __name__ == "__main__":
    w3_cpu()
    policy_timeline()
    sweep("churn", "13_full_subjects_churn", (0, 2.4))
    sweep("nosub", "16_full_subjects_nosub", (0, 3.0))
    churn_rate()
    phases()
    ablation()
