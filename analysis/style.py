"""Shared matplotlib style for all analysis plots."""
import matplotlib.pyplot as plt
import matplotlib as mpl

def apply_style():
    """Apply consistent paper-ready style to all plots."""
    mpl.rcParams.update({
        "figure.dpi": 150,
        "figure.figsize": (8, 5),
        "font.family": "sans-serif",
        "font.size": 11,
        "axes.titlesize": 13,
        "axes.labelsize": 12,
        "xtick.labelsize": 10,
        "ytick.labelsize": 10,
        "legend.fontsize": 10,
        "lines.linewidth": 1.5,
        "axes.spines.top": False,
        "axes.spines.right": False,
        "axes.grid": True,
        "grid.alpha": 0.3,
        "savefig.bbox": "tight",
        "savefig.dpi": 150,
    })

PALETTE = "colorblind"
