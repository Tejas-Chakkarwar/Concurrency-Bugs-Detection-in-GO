"""Figure 7 — Race Detector Overhead (horizontal bar, log scale)."""
import matplotlib.pyplot as plt
import matplotlib.patches as mpatches
import numpy as np
import pathlib

FIGURES_DIR = pathlib.Path("results/figures")
FIGURES_DIR.mkdir(parents=True, exist_ok=True)

# Sorted descending by overhead
data = [
    ("races/counter",                  147.7, "race"),
    ("races/slice_append",             103.7, "race"),
    ("races/struct_field",              97.7, "race"),
    ("races/map_access",                49.6, "race"),
    ("leaks/timer_not_stopped",         27.5, "leak"),
    ("races/double_check",              27.4, "race"),
    ("races/visibility_flag",           23.5, "race"),
    ("leaks/context_ignored",            4.8, "leak"),
    ("livelock/polite_yield",            4.8, "livelock"),
    ("leaks/blocked_receive",            4.7, "leak"),
    ("deadlocks/channel_cycle",          1.1, "deadlock"),
    ("deadlocks/channel_unbuf_mismatch", 1.1, "deadlock"),
    ("deadlocks/cond_missed_signal",     1.1, "deadlock"),
    ("deadlocks/lock_order_inversion",   1.1, "deadlock"),
    ("deadlocks/rwmutex_upgrade",        1.1, "deadlock"),
]

colors_map = {
    "race":     "#1f77b4",
    "deadlock": "#d62728",
    "leak":     "#ff7f0e",
    "livelock": "#9467bd",
}

labels     = [x[0] for x in data]
values     = [x[1] for x in data]
bar_colors = [colors_map[x[2]] for x in data]

fig, ax = plt.subplots(figsize=(7, 6))
y_pos = np.arange(len(labels))

bars = ax.barh(y_pos, values, color=bar_colors, edgecolor='black', linewidth=0.5)
ax.set_yticks(y_pos)
ax.set_yticklabels(labels, fontsize=9)
ax.invert_yaxis()

ax.set_xscale('log')
ax.set_xlim(0.9, 400)
ax.set_xticks([1, 5, 10, 50, 100, 150, 200])
ax.set_xticklabels(['1×', '5×', '10×', '50×', '100×', '150×', '200×'], fontsize=9)
ax.set_xlabel("Overhead Multiplier (log scale)", fontsize=10)
ax.set_title("Race Detector Runtime Overhead by Bug", fontsize=11)

# Value labels at end of each bar
for bar, val in zip(bars, values):
    ax.text(val * 1.08, bar.get_y() + bar.get_height() / 2,
            f'{val}×', va='center', fontsize=8.5)

# Reference line at 10× (Go docs claim 5–10×)
ax.axvline(x=10, linestyle='--', color='gray', linewidth=1.2, zorder=0)
ax.text(10.3, -0.6, "Go docs: 5–10×", fontsize=8.5, color='gray', va='top')

# Grid for readability
ax.xaxis.grid(True, which='both', linestyle=':', linewidth=0.6, color='lightgray')
ax.set_axisbelow(True)

# Legend
legend_elements = [
    mpatches.Patch(facecolor=c, edgecolor='black', label=k.capitalize())
    for k, c in colors_map.items()
]
ax.legend(handles=legend_elements, loc='lower right', title="Bug category",
          fontsize=9, title_fontsize=9)

plt.tight_layout()
fig.savefig(FIGURES_DIR / "fig7_overhead.pdf", dpi=300, bbox_inches='tight')
fig.savefig(FIGURES_DIR / "fig7_overhead.png", dpi=300, bbox_inches='tight')
plt.close(fig)
print("Saved fig7_overhead.{pdf,png} to", FIGURES_DIR)
