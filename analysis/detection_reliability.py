"""Detection reliability heatmap and table: bugs × conditions."""
import pathlib
import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns

from load import load_results
from style import apply_style, PALETTE

RESULTS_DIR = pathlib.Path("results/raw")
TABLES_DIR = pathlib.Path("results/tables")
FIGURES_DIR = pathlib.Path("results/figures")


def main():
    apply_style()
    df = load_results(RESULTS_DIR)
    if df.empty:
        print("No results found in", RESULTS_DIR)
        return

    # Filter to buggy variants with race detector enabled
    mask = (df["variant"] == "buggy") & (df.get("condition_race_detector", False) == True)
    df_buggy = df[mask].copy()

    if df_buggy.empty:
        print("No buggy+race_detector rows found.")
        return

    # Compute detection rate per (bug_id, gomaxprocs, goroutines).
    # A run counts as "detected" if the race detector fired, the bug printed
    # its BUG_TRIGGERED marker, OR the runtime detected a deadlock.
    df_buggy["detected"] = (
        df_buggy["result_race_detected"]
        | df_buggy["result_triggered_marker"]
        | df_buggy["result_deadlocked"]
    )
    df_buggy["condition_label"] = (
        "P" + df_buggy["condition_gomaxprocs"].astype(str)
        + "/G" + df_buggy["condition_goroutines"].astype(str)
    )

    pivot = df_buggy.groupby(["bug_id", "condition_label"])["detected"].mean().unstack(fill_value=0)

    TABLES_DIR.mkdir(parents=True, exist_ok=True)
    FIGURES_DIR.mkdir(parents=True, exist_ok=True)

    # Save table
    pivot.to_csv(TABLES_DIR / "detection_rate.csv")
    pivot.to_markdown(TABLES_DIR / "detection_rate.md")

    # Heatmap
    fig, ax = plt.subplots(figsize=(max(10, len(pivot.columns)), max(5, len(pivot) * 0.5)))
    sns.heatmap(
        pivot, ax=ax, vmin=0, vmax=1, cmap="YlOrRd",
        linewidths=0.5, annot=True, fmt=".0%",
        cbar_kws={"label": "Detection Rate"}
    )
    ax.set_title("Bug Detection Rate by Condition (race detector, buggy variants)")
    ax.set_xlabel("Condition (GOMAXPROCS / Goroutines)")
    ax.set_ylabel("Bug ID")
    plt.tight_layout()
    fig.savefig(FIGURES_DIR / "detection_heatmap.png")
    fig.savefig(FIGURES_DIR / "detection_heatmap.pdf")
    plt.close(fig)
    print("Saved detection_heatmap.{png,pdf} and detection_rate.{csv,md}")


if __name__ == "__main__":
    main()
