#!/usr/bin/env bash
set -euo pipefail

COLLECTOR="./traces/collector/collector"
OUTPUT="traces/output"

echo "==> Building trace collector..."
go build -o "$COLLECTOR" ./traces/collector/

mkdir -p "$OUTPUT"

BUGS=(
  "races/counter"
  "deadlocks/channel_cycle"
  "deadlocks/lock_order_inversion"
  "livelock/polite_yield"
)

for bug in "${BUGS[@]}"; do
  safe="${bug//\//_}"
  echo "==> Collecting trace for $bug..."
  "$COLLECTOR" --bug "$bug" --output "$OUTPUT/${safe}.trace" || echo "WARN: trace collection failed for $bug"
done

echo "==> Traces written to $OUTPUT/"
echo "==> View with: go tool trace <file>.trace"
