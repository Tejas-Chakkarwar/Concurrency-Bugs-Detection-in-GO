"""Run all analysis scripts. Idempotent."""
import pathlib
import sys
import os

# Ensure analysis/ is on path when run from project root
sys.path.insert(0, str(pathlib.Path(__file__).parent))

import detection_reliability
import tool_comparison
import overhead
import timing

def main():
    # Ensure output dirs exist
    for d in ("results/raw", "results/tables", "results/figures"):
        pathlib.Path(d).mkdir(parents=True, exist_ok=True)

    print("==> Detection reliability...")
    detection_reliability.main()

    print("==> Tool comparison...")
    tool_comparison.main()

    print("==> Overhead analysis...")
    overhead.main()

    print("==> Timing distributions...")
    timing.main()

    print("==> Done. See results/figures/ and results/tables/")


if __name__ == "__main__":
    main()
