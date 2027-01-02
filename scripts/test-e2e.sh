#!/usr/bin/env bash
# Exercise an existing local quorum, never rotate keys or reset its databases.
set -euo pipefail
cd "$(dirname "$0")/.."
ports=(18081 18082 18083 18084 18085)
if [[ ${VDI_ALTARE:-0} == 1 ]]; then ports=(9081 9082 9083 9084 9085); fi
for port in "${ports[@]}"; do
  curl -fsS --max-time 5 "http://127.0.0.1:$port/ready" >/dev/null
done
curl -fsS --max-time 15 'http://127.0.0.1:8080/api/v2/overview?refresh=1' >/dev/null
(cd client/aztec-sdk && npm run typecheck && npm test && npm run build)
(cd website/frontend && VITE_API_URL=http://127.0.0.1:8080 npm run build && node e2e/explorer.mjs && npm test && npm run test:live && ./node_modules/.bin/vitest run tests/consumer.test.js)
(cd contracts/aztec/vdi_consumer && aztec compile)

# Use a fresh clock: Aztec local-network advances L1 time after each tx.
TMPDIR="$(mktemp -d)"
export TMPDIR
log="$TMPDIR/network.log"
setsid aztec start --local-network --port 18090 >"$log" 2>&1 &
network=$!
cleanup() {
  kill -TERM -- "-$network" 2>/dev/null || true
  wait "$network" 2>/dev/null || true
  rm -rf -- "$TMPDIR"
}
trap cleanup EXIT
for i in {1..120}; do
  if ! kill -0 "$network" 2>/dev/null; then
    tail -15 "$log" >&2
    exit 1
  fi
  if grep -q 'Server listening on port 18090' "$log" && curl -fsS --max-time 2 http://127.0.0.1:18090/status >/dev/null; then
    LOG_LEVEL=error node client/aztec-sdk/tests/e2e/live.mjs
    echo "VDI live E2E passed"
    exit 0
  fi
  sleep 1
done
echo "Aztec local-network startup timed out" >&2
exit 1
