"""Figure 6 — Multi-Tool Detection Matrix."""
import matplotlib.pyplot as plt
import matplotlib.patches as patches
import numpy as np
import pathlib

FIGURES_DIR = pathlib.Path("results/figures")
FIGURES_DIR.mkdir(parents=True, exist_ok=True)

bugs = [
    "deadlocks/channel_cycle",
    "deadlocks/channel_unbuf_mismatch",
    "deadlocks/cond_missed_signal",
    "deadlocks/lock_order_inversion",
    "deadlocks/rwmutex_upgrade",
    "leaks/blocked_receive",
    "leaks/context_ignored",
    "leaks/timer_not_stopped",
    "livelock/polite_yield",
    "races/counter",
    "races/double_check",
    "races/map_access",
    "races/slice_append",
    "races/struct_field",
    "races/visibility_flag",
]
tools = ["Race\nDet.", "go-\ndeadlock", "go\nvet", "static-\ncheck", "Time-\nout"]

# 1 = genuine detection, 0.5 = timeout fallback (go-deadlock using timeout internally), 0 = none
detection = [
    [1, 0.5, 0, 0, 1],   # channel_cycle
    [1, 0.5, 0, 0, 1],   # channel_unbuffered_mismatch
    [1, 0,   0, 0, 1],   # cond_missed_signal
    [1, 1,   0, 0, 1],   # lock_order_inversion
    [1, 1,   0, 0, 1],   # rwmutex_upgrade
    [0, 0,   0, 0, 0],   # leaks/blocked_receive
    [0, 0,   0, 0, 0],   # leaks/context_ignored
    [0, 0,   0, 0, 0],   # leaks/timer_not_stopped
    [0, 0,   0, 0, 0],   # livelock/polite_yield
    [1, 0,   0, 0, 0],   # races/counter
    [1, 0,   0, 0, 0],   # races/double_check
    [1, 0,   0, 0, 0],   # races/map_access
    [1, 0,   0, 0, 0],   # races/slice_append
    [1, 0,   0, 0, 0],   # races/struct_field
    [1, 0,   0, 0, 0],   # races/visibility_flag
]

colors_map = {1: '#2ca02c', 0.5: '#ff7f0e', 0: '#d62728'}
symbols   = {1: '✓',        0.5: '✓(T)',    0: '✗'}

n_bugs  = len(bugs)
n_tools = len(tools)

fig, ax = plt.subplots(figsize=(8, 8))

for i, row in enumerate(detection):
    for j, val in enumerate(row):
        ax.add_patch(patches.Rectangle(
            (j, n_bugs - 1 - i), 1, 1,
            facecolor=colors_map[val], alpha=0.65,
            edgecolor='black', linewidth=0.5))
        ax.text(j + 0.5, n_bugs - 1 - i + 0.5, symbols[val],
                ha='center', va='center', fontsize=13, fontweight='bold',
                color='white' if val == 0 else 'black')

# Bold red border around the 4-row blind spot (rows 5–8 in data = leaks + livelock)
# In plot coords these are rows (n_bugs-9) through (n_bugs-6) from bottom
blind_bottom = n_bugs - 9   # = 6
blind_height = 4
ax.add_patch(patches.FancyBboxPatch(
    (0, blind_bottom), n_tools, blind_height,
    boxstyle="square,pad=0.05",
    fill=False, edgecolor='darkred', linewidth=3))
ax.text(n_tools + 0.15, blind_bottom + blind_height / 2,
        "NO TOOL\nDETECTS",
        rotation=0, fontweight='bold', color='darkred',
        va='center', ha='left', fontsize=10)

# Totals row at bottom
totals_y = -0.75
totals = ["11/15", "2/15\n(+2T)", "0/15", "0/15", "5/15"]
for j, t in enumerate(totals):
    ax.text(j + 0.5, totals_y, t,
            ha='center', va='center', fontweight='bold', fontsize=9)
ax.text(-0.08, totals_y, "Total:",
        ha='right', va='center', fontweight='bold', fontsize=9)
ax.axhline(y=0, color='black', lw=1.2, linestyle='-')

# Axes
ax.set_xlim(-0.1, n_tools + 2.2)
ax.set_ylim(-1.3, n_bugs)
ax.set_xticks(np.arange(n_tools) + 0.5)
ax.set_xticklabels(tools, fontsize=9, ha='center', va='bottom')
ax.set_yticks(np.arange(n_bugs) + 0.5)
ax.set_yticklabels(list(reversed(bugs)), fontsize=8.5)
ax.xaxis.tick_top()
ax.xaxis.set_label_position('top')
ax.set_title("Multi-Tool Detection Matrix — 4 of 15 Bugs Evade All Tools",
             fontsize=10, pad=48)

# Category separator lines
# bugs list order: deadlocks 0-4, leaks 5-7, livelock 8, races 9-14
# In y-coords (bottom=0, top=14): deadlocks occupy y=10-14, leaks y=6-9, livelock y=5, races y=0-4
ax.axhline(y=n_bugs - 5,  color='black', lw=1.5)   # after deadlocks
ax.axhline(y=n_bugs - 9,  color='black', lw=1.5)   # after leaks+livelock

# Category labels in figure coordinates (outside plot area, left margin)
# Fig height maps: top of axes ≈ 0.93, bottom ≈ 0.10 in figure coords
# deadlocks = top 5/15 rows → fig y ≈ 0.72–0.93 → centre 0.82
# leaks+livelock = next 4/15 rows → fig y ≈ 0.48–0.72 → centre 0.60
# races = bottom 6/15 rows → fig y ≈ 0.10–0.48 → centre 0.29
fig.text(0.01, 0.82, "DEAD-\nLOCKS", rotation=90, fontweight='bold', fontsize=8,
         va='center', ha='center', color='#333333')
fig.text(0.01, 0.60, "LEAKS /\nLIVE", rotation=90, fontweight='bold', fontsize=8,
         va='center', ha='center', color='#333333')
fig.text(0.01, 0.29, "RACES", rotation=90, fontweight='bold', fontsize=8,
         va='center', ha='center', color='#333333')

# Legend
legend_elements = [
    patches.Patch(facecolor='#2ca02c', alpha=0.65, edgecolor='black',
                  label='✓  Genuine detection'),
    patches.Patch(facecolor='#ff7f0e', alpha=0.65, edgecolor='black',
                  label='✓(T)  Timeout-based detection'),
    patches.Patch(facecolor='#d62728', alpha=0.65, edgecolor='black',
                  label='✗  Not detected'),
]
ax.legend(handles=legend_elements, loc='lower right',
          bbox_to_anchor=(1.0, -0.22), fontsize=8.5, framealpha=0.9)

plt.tight_layout()
fig.savefig(FIGURES_DIR / "fig6_tool_matrix.pdf", dpi=300, bbox_inches='tight')
fig.savefig(FIGURES_DIR / "fig6_tool_matrix.png", dpi=300, bbox_inches='tight')
plt.close(fig)
print("Saved fig6_tool_matrix.{pdf,png} to", FIGURES_DIR)
