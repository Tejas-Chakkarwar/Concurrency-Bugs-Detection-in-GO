"""Race detector overhead: bar chart of mean runtime with/without -race."""
import pathlib
import pandas as pd
import matplotlib.pyplot as plt
import numpy as np

from load import load_results
from style import apply_style

RESULTS_DIR = pathlib.Path("results/raw")
TABLES_DIR = pathlib.Path("results/tables")
FIGURES_DIR = pathlib.Path("results/figures")


def main():
    apply_style()
    df = load_results(RESULTS_DIR)
    if df.empty:
        print("No results found.")
        return

    TABLES_DIR.mkdir(parents=True, exist_ok=True)
    FIGURES_DIR.mkdir(parents=True, exist_ok=True)

    # Compare mean duration with/without race detector
    grouped = df.groupby(["bug_id", "condition_race_detector"])["result_duration_ms"]
    stats = grouped.agg(["mean", "std"]).reset_index()

    on = stats[stats["condition_race_detector"] == True].set_index("bug_id")
    off = stats[stats["condition_race_detector"] == False].set_index("bug_id")

    bugs = sorted(on.index.union(off.index))
    x = np.arange(len(bugs))
    width = 0.35

    fig, ax = plt.subplots(figsize=(max(8, len(bugs) * 0.8), 5))
    ax.bar(x - width/2, [off["mean"].get(b, 0) for b in bugs],
           width, yerr=[off["std"].get(b, 0) for b in bugs],
           label="Without -race", color="#4878CF", capsize=4)
    ax.bar(x + width/2, [on["mean"].get(b, 0) for b in bugs],
           width, yerr=[on["std"].get(b, 0) for b in bugs],
           label="With -race", color="#D65F5F", capsize=4)

    ax.set_xticks(x)
    ax.set_xticklabels(bugs, rotation=45, ha="right")
    ax.set_ylabel("Mean Runtime (ms)")
    ax.set_title("Race Detector Overhead per Bug")
    ax.legend()
    plt.tight_layout()
    fig.savefig(FIGURES_DIR / "overhead.png")
    fig.savefig(FIGURES_DIR / "overhead.pdf")
    plt.close(fig)

    # Save CSV
    stats.to_csv(TABLES_DIR / "overhead.csv", index=False)
    print("Saved overhead.{png,pdf} and overhead.csv")


if __name__ == "__main__":
    main()
