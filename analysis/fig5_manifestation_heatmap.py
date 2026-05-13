"""Figure 5 — Bug Manifestation Heatmap."""
import seaborn as sns
import matplotlib.pyplot as plt
import matplotlib.patches as mpatches
import pandas as pd
import pathlib

FIGURES_DIR = pathlib.Path("results/figures")
FIGURES_DIR.mkdir(parents=True, exist_ok=True)

data = [
    ["deadlocks/channel_cycle",               100, 100, 100, 100],
    ["deadlocks/channel_unbuf_mismatch",      100, 100, 100, 100],
    ["deadlocks/cond_missed_signal",          100, 100, 100, 100],
    ["deadlocks/lock_order_inversion",        100, 100, 100, 100],
    ["deadlocks/rwmutex_upgrade",             100, 100, 100, 100],
    ["leaks/blocked_receive *",               100, 100, 100, 100],
    ["leaks/context_ignored *",                50,  50,  50,  50],
    ["leaks/timer_not_stopped *",             100, 100, 100, 100],
    ["livelock/polite_yield *",               100, 100, 100, 100],
    ["races/counter",                         100, 100, 100, 100],
    ["races/double_check",                    100, 100, 100, 100],
    ["races/map_access",                      100,  98, 100, 100],
    ["races/slice_append",                    100, 100, 100, 100],
    ["races/struct_field",                     67,  67,  67,  67],
    ["races/visibility_flag",                 100, 100,  99, 100],
]

df = pd.DataFrame(data, columns=["Bug", "P=1", "P=2", "P=4", "P=8"]).set_index("Bug")

fig, ax = plt.subplots(figsize=(6, 7))

sns.heatmap(df, annot=True, fmt="d", cmap="YlOrRd", vmin=0, vmax=100,
            cbar_kws={"label": "Manifestation %"}, linewidths=0.5, ax=ax)

ax.set_title("Bug Manifestation by GOMAXPROCS (20 reps/cell)", fontsize=11, pad=12)
ax.set_ylabel("")

# Hatch the marker-only rows (asterisked: indices 5,6,7,8)
for row_idx in [5, 6, 7, 8]:
    for col_idx in range(4):
        ax.add_patch(plt.Rectangle((col_idx, row_idx), 1, 1,
                                   fill=False, hatch='///',
                                   edgecolor='gray', lw=0))

# Category separator lines
ax.axhline(y=5, color='black', lw=2)   # deadlocks | leaks
ax.axhline(y=9, color='black', lw=2)   # leaks+livelock | races

# Category labels on left margin
fig.text(0.02, 0.80, "DEADLOCKS", rotation=90, fontweight='bold', fontsize=9, va='center')
fig.text(0.02, 0.55, "LEAKS",     rotation=90, fontweight='bold', fontsize=9, va='center')
fig.text(0.02, 0.43, "LIVE",      rotation=90, fontweight='bold', fontsize=9, va='center')
fig.text(0.02, 0.22, "RACES",     rotation=90, fontweight='bold', fontsize=9, va='center')

# Legend for hatching
hatch_patch = mpatches.Patch(facecolor='white', hatch='///',
                              edgecolor='gray', label='Marker-only (no tool detects)')
ax.legend(handles=[hatch_patch], loc='upper right',
          bbox_to_anchor=(1.0, -0.04), fontsize=8)

plt.tight_layout(rect=[0.07, 0, 1, 1])
fig.savefig(FIGURES_DIR / "fig5_manifestation_heatmap.pdf", dpi=300, bbox_inches='tight')
fig.savefig(FIGURES_DIR / "fig5_manifestation_heatmap.png", dpi=300, bbox_inches='tight')
plt.close(fig)
print("Saved fig5_manifestation_heatmap.{pdf,png} to", FIGURES_DIR)
