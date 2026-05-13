#!/usr/bin/env bash
set -euo pipefail

echo "==> Building harness..."
make build

echo "==> Running full experiments..."
make experiments-full

echo "==> Running tool comparison..."
make experiments-tools

echo "==> Generating plots and tables..."
make plots

echo "==> Pipeline complete. See results/ for output."
