# Reproducing the Experiments

Follow these steps on a fresh machine to go from zero to plots.

## Prerequisites

- Go 1.22 or later: https://go.dev/dl/
- Python 3.10 or later
- pip3

## Steps

### 1. Clone the repository

```bash
git clone https://github.com/tejaschakkarwar/concurrency-bug-study.git
cd concurrency-bug-study
```

### 2. Bootstrap dependencies

```bash
make bootstrap
```

This installs:
- Go module dependencies (`go mod tidy`)
- `staticcheck` Go tool
- Python packages: pandas, matplotlib, seaborn, numpy, scipy

### 3. Verify tests pass

```bash
make test
```

All unit tests should pass with no race reports.

### 4. Run experiments

**Quick run (~5 min, for sanity check):**
```bash
make experiments-quick
```

**Full run (~1-2 hrs, for paper results):**
```bash
make experiments-full
```

Results are written to `results/raw/` as `.jsonl` files.

### 5. Run tool comparison

```bash
make experiments-tools
```

### 6. Generate plots and tables

```bash
make plots
```

Outputs:
- `results/figures/detection_heatmap.{png,pdf}`
- `results/figures/tool_matrix.{png,pdf}`
- `results/figures/overhead.{png,pdf}`
- `results/figures/timing.{png,pdf}`
- `results/tables/*.{csv,md}`

## Expected Runtime

| Step | Time |
|---|---|
| bootstrap | 2-5 min |
| test | < 1 min |
| experiments-quick | ~5 min |
| experiments-full | 1-2 hrs |
| plots | < 1 min |

## Troubleshooting

- **`staticcheck: command not found`**: Run `go install honnef.co/go/tools/cmd/staticcheck@latest` and ensure `$GOPATH/bin` is on your `$PATH`.
- **Race not triggering**: Try increasing `GOROUTINES` or `ITERATIONS` env vars.
- **Deadlock timeout**: Increase `timeout_seconds` in the config YAML.
