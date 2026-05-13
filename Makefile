.PHONY: test experiments-quick experiments-full plots clean traces bootstrap

RUNNER_BIN := ./harness/cmd/runner/runner
CATALOG_BIN := ./harness/cmd/catalog/catalog

# Build the harness binaries
build:
	go build -o $(RUNNER_BIN) ./harness/cmd/runner/
	go build -o $(CATALOG_BIN) ./harness/cmd/catalog/

# Run all unit tests (no experiments, no external deps required)
test:
	go test ./bugs/... ./harness/...

# Quick sanity run (~5 min)
experiments-quick: build
	$(RUNNER_BIN) --config harness/configs/quick.yaml --output results/raw/

# Full experiment run (~1-2 hrs)
experiments-full: build
	$(RUNNER_BIN) --config harness/configs/full.yaml --output results/raw/

# Multi-tool detection pass
experiments-tools: build
	$(RUNNER_BIN) --config harness/configs/full.yaml --mode tools --output results/raw/

# Generate all plots and tables from results
plots:
	python3 analysis/generate_all.py

# Capture runtime traces for selected bugs
traces:
	bash scripts/collect_traces.sh

# Regenerate bug_catalog.md from manifests
catalog: build
	$(CATALOG_BIN) --bugs bugs/ --output docs/bug_catalog.md

# Install dependencies
bootstrap:
	bash scripts/bootstrap.sh

# Remove build artifacts and results
clean:
	rm -f $(RUNNER_BIN) $(CATALOG_BIN)
	rm -rf results/raw/* results/tables/* results/figures/* traces/output/*
