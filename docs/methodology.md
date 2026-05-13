# Experimental Methodology

## Design Rationale

### Why These Bugs?

The 15 bugs were selected to cover the four canonical categories of Go concurrency failures: data races, deadlocks, goroutine leaks, and livelocks. Within each category, bugs were chosen to represent both trivial (easy-to-detect) and subtle (hard-to-detect) variants, exercising different aspects of each detection tool.

### Why These Conditions?

- **GOMAXPROCS ∈ {1, 2, 4, 8}**: Lower values reduce scheduling non-determinism; higher values increase it. Many races only manifest under true parallelism (GOMAXPROCS > 1).
- **Goroutines ∈ {2, 4, 8, 16, 32}**: More goroutines increase interleaving probability, pushing detection rates higher at the cost of noise.
- **Iterations ∈ {100, 1000, 10000}**: More iterations give races more opportunities to manifest per run.
- **Race detector ∈ {true, false}**: The primary comparison dimension.

### Why 100 Repetitions per Cell?

100 runs per condition cell is sufficient to report detection rates as percentages with reasonable confidence. A bug detected in 73 of 100 runs is "73% detection rate." No Bayesian modeling is used.

## Reproducibility Notes

All bugs are parameterized via environment variables (`GOROUTINES`, `ITERATIONS`, `GOMAXPROCS`). The harness sets these explicitly for every run, so results are not dependent on shell environment state.

### Intentional Timing Bias

Some races only manifest with extremely low probability under default conditions. To produce usable experiment data (not all-zeros), `buggy.go` files include small `runtime.Gosched()` or `time.Sleep(time.Microsecond)` calls at strategic points to widen the race window. This is documented per-bug in the source and does not change the nature of the bug—it just makes it observable at a useful rate.

This bias is disclosed here so readers understand that detection rates in the results represent detection rates under "maximally observable" conditions, not rates in production code.

## Hardware and OS

Experiments should be run on a dedicated machine (not under load) to minimize timing noise. Document the machine specs in `docs/reproducing.md` before publishing results.

## Known Limitations

1. **Non-determinism**: Race detection is inherently probabilistic. 100 repetitions reduces variance but does not eliminate it.
2. **Synthetic bugs**: All bugs are artificially constructed. Detection rates on real-world code may differ.
3. **Tool versions**: Detection behavior can change across tool versions. Pin versions via `go.sum` and document staticcheck version.
4. **GOMAXPROCS on CI**: CI machines often have fewer cores, which may suppress parallelism-dependent races.
