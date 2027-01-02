#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
command -v nargo >/dev/null || { echo 'ERROR: nargo missing (install pinned Noir toolchain)' >&2; exit 127; }
command -v go >/dev/null || { echo 'ERROR: Go missing' >&2; exit 127; }

printf 'Go: '; go version
printf 'Nargo: '; nargo --version

echo '== Go V2 reference vectors =='
(cd "$ROOT/oracle" && go test ./internal/attestv2 ./internal/typedfeeds)
echo '== Noir V2 unit tests =='
(cd "$ROOT/contracts/aztec/vdi_verifier" && nargo test)
echo '== Noir V2 compile =='
(cd "$ROOT/contracts/aztec/vdi_verifier" && nargo compile)
echo '== Cross-check complete (tests + compile succeeded) =='
