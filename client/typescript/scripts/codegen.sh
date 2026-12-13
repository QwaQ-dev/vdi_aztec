#!/usr/bin/env bash
# Recompile the consumer contract and refresh the bindings the SDK ships.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
OUT="$ROOT/client/typescript/src/generated"

cd "$ROOT/contracts/vdi_consumer"
aztec compile
aztec codegen target -o "$OUT"
# The binding imports the artifact JSON from its own folder.
cp target/vdi_consumer_contract-Main.json "$OUT/"

echo "Updated: $OUT"
ls -la "$OUT"