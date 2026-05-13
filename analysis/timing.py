"""Time-to-detection distributions: box/violin plots."""
import pathlib
import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns

from load import load_tool_results
from style import apply_style

RESULTS_DIR = pathlib.Path("results/raw")
FIGURES_DIR = pathlib.Path("results/figures")


def main():
    apply_style()
    df = load_tool_results(RESULTS_DIR)
    if df.empty:
        print("No tool results found.")
        return

    FIGURES_DIR.mkdir(parents=True, exist_ok=True)

    detected = df[df["detected"] == True].copy()
    if detected.empty:
        print("No detected events to plot.")
        return

    fig, ax = plt.subplots(figsize=(10, 5))
    sns.violinplot(data=detected, x="bug_id", y="detection_time_ms", hue="tool",
                   ax=ax, inner="quartile", palette="colorblind")
    ax.set_xticklabels(ax.get_xticklabels(), rotation=45, ha="right")
    ax.set_ylabel("Time to Detection (ms)")
    ax.set_xlabel("Bug ID")
    ax.set_title("Time-to-Detection by Bug and Tool")
    plt.tight_layout()
    fig.savefig(FIGURES_DIR / "timing.png")
    fig.savefig(FIGURES_DIR / "timing.pdf")
    plt.close(fig)
    print("Saved timing.{png,pdf}")


if __name__ == "__main__":
    main()
