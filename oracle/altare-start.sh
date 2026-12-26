#!/bin/sh
# Runs 5 quorum nodes + the Explorer (API and website) on one machine (testing only).
# Needs VDI_SK_1..VDI_SK_5 and the API keys in the environment. Run ./build.sh first.
set -eu
cd "$(dirname "$0")"
PORT="${PORT:-8080}"
WEB=../website/frontend/dist
[ -x .altare/app ] && [ -x .altare/explorer ] && [ -f "$WEB/index.html" ] || {
  echo "not built, run ./build.sh" >&2; exit 1; }
mkdir -p data
pids=""
trap 'kill $pids 2>/dev/null || true' EXIT
trap 'exit 0' INT TERM

for i in 1 2 3 4 5; do
  eval "sk=\${VDI_SK_$i:?VDI_SK_$i is not set}"
  # nodes listen on localhost only; the outside world talks to the explorer
  VDI_OPERATOR_SK="$sk" ./.altare/app -id "$i" -set altare.operator_set.json \
    -listen "127.0.0.1:908$i" -db "data/node$i.db" -tick 10m -ttl 40m &
  pids="$pids $!"
done

# the explorer must not inherit the signing keys
env -u VDI_SK_1 -u VDI_SK_2 -u VDI_SK_3 -u VDI_SK_4 -u VDI_SK_5 -u VDI_OPERATOR_SK \
  ./.altare/explorer -operator-set altare.operator_set.json -listen ":$PORT" \
  -db data/explorer.db -tick 10m -static "$WEB" -trust-proxy &
pids="$pids $!"

# if any process dies, stop everything so the supervisor restarts it all
while :; do
  for p in $pids; do kill -0 "$p" 2>/dev/null || exit 1; done
  sleep 5
done
