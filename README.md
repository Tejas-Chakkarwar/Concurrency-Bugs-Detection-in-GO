# Concurrency Bugs in Go: An Empirical Study

A reproducible empirical study of Go concurrency bugs for CS259.

## Overview

This project provides:
- **A bug zoo**: 15 intentionally buggy Go programs across 4 concurrency bug categories (data races, deadlocks, goroutine leaks, livelocks), each with multiple fix variants.
- **An experiment harness**: Automated runner that sweeps conditions (GOMAXPROCS, goroutine count, iteration count) and records detection results across 100 repetitions per cell.
- **Multi-tool comparison**: Go race detector, go-deadlock, go vet, staticcheck, and timeout-based detection — all compared on the same bug corpus.
- **Analysis pipeline**: Python scripts that turn JSONL results into paper-ready heatmaps, tool-comparison matrices, and overhead charts.

## Quick Start

```bash
# 1. Install dependencies (Go 1.22+, Python 3.10+)
make bootstrap

# 2. Run tests
make test

# 3. Run a quick experiment (~5 min)
make experiments-quick

# 4. Generate plots
make plots
```

Results land in `results/figures/` (PNG + PDF) and `results/tables/` (CSV + Markdown).

## Directory Layout

```
bugs/          Bug zoo: races, deadlocks, leaks, livelock
harness/       Experiment runner (Go)
tools/         Detection tool adapters
traces/        Runtime trace collection and analysis
analysis/      Python analysis scripts
results/       Output (gitignored)
scripts/       Shell helpers
docs/          Methodology, catalog, reproduction guide
```

See `docs/reproducing.md` for a step-by-step guide on a fresh machine.

## Bug Categories

| Category | Count | Examples |
|---|---|---|
| Data races | 6 | counter, map access, slice append |
| Deadlocks | 5 | lock-order inversion, channel cycle |
| Goroutine leaks | 3 | blocked receive, context ignored |
| Livelock | 1 | polite yield |

## Citation

```bibtex
@misc{chakkarwar2026concurrency,
  title  = {Detecting and Diagnosing Concurrency Bugs in Go: An Empirical Study},
  author = {Tejas Chakkarwar},
  year   = {2026},
  note   = {CS259 Term Project}
}
```
