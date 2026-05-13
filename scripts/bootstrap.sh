#!/usr/bin/env bash
set -euo pipefail

echo "==> Checking Go version..."
go version

echo "==> Running go mod tidy..."
go mod tidy

echo "==> Installing staticcheck..."
go install honnef.co/go/tools/cmd/staticcheck@latest

echo "==> Checking Python version..."
python3 --version

echo "==> Installing Python dependencies..."
pip3 install -r analysis/requirements.txt

echo "==> Creating results directories..."
mkdir -p results/raw results/tables results/figures traces/output

echo "==> Bootstrap complete."
