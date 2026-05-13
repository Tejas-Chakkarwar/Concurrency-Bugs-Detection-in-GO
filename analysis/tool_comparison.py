"""Tool comparison matrix: bugs × tools."""
import pathlib
import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns

from load import load_tool_results
from style import apply_style

RESULTS_DIR = pathlib.Path("results/raw")
TABLES_DIR = pathlib.Path("results/tables")
FIGURES_DIR = pathlib.Path("results/figures")


def main():
    apply_style()
    df = load_tool_results(RESULTS_DIR)
    if df.empty:
        print("No tool results found.")
        return

    TABLES_DIR.mkdir(parents=True, exist_ok=True)
    FIGURES_DIR.mkdir(parents=True, exist_ok=True)

    pivot = df.pivot_table(index="bug_id", columns="tool", values="detected", aggfunc="max")

    # Markdown table
    pivot.to_markdown(TABLES_DIR / "tool_matrix.md")
    pivot.to_csv(TABLES_DIR / "tool_matrix.csv")

    # Heatmap (binary)
    fig, ax = plt.subplots(figsize=(max(8, len(pivot.columns) * 1.5), max(5, len(pivot) * 0.5)))
    sns.heatmap(
        pivot.astype(float), ax=ax, vmin=0, vmax=1, cmap="RdYlGn",
        linewidths=0.5, annot=True, fmt=".0f",
        cbar_kws={"label": "Detected (1=yes, 0=no)"}
    )
    ax.set_title("Tool Detection Matrix")
    ax.set_xlabel("Tool")
    ax.set_ylabel("Bug ID")
    plt.tight_layout()
    fig.savefig(FIGURES_DIR / "tool_matrix.png")
    fig.savefig(FIGURES_DIR / "tool_matrix.pdf")
    plt.close(fig)
    print("Saved tool_matrix.{png,pdf,csv,md}")


if __name__ == "__main__":
    main()
