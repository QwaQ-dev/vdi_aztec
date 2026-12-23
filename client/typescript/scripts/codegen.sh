#!/usr/bin/env bash
# Compile the quorum consumer and generate the binding shipped by the SDK.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
OUT="$ROOT/client/typescript/src/generated"
rm -rf "$OUT"
mkdir -p "$OUT"
cd "$ROOT/contracts/vdi_consumer_quorum"
aztec compile
aztec codegen target -o "$OUT"
cp target/vdi_consumer_quorum_contract-VdiQuorumConsumer.json "$OUT/"
echo "Updated quorum binding: $OUT"
