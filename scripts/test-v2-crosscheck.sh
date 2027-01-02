#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
command -v go >/dev/null || { echo "ERROR: Go toolchain is required" >&2; exit 1; }
command -v nargo >/dev/null || { echo "ERROR: nargo is required; Noir suite not run" >&2; exit 1; }

echo "== Go V2 reference + shared vectors =="
(cd "$ROOT/oracle" && go test ./internal/attestv2 ./internal/typedfeeds)
echo "== Noir V2 verifier =="
(cd "$ROOT/contracts/aztec/vdi_verifier" && nargo test)
echo "== Aztec V2 consumer =="
(cd "$ROOT/contracts/aztec/vdi_consumer" && aztec test)
echo "== VDI V2 Go/Noir cross-check suites passed =="
