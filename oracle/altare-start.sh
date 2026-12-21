#!/bin/sh
# Runs all 5 quorum nodes inside one app (testing only).
# Needs VDI_SK_1..VDI_SK_5 and the API keys in the environment.
set -eu
PORT="${PORT:-8080}"
mkdir -p data
pids=""
trap 'kill $pids 2>/dev/null || true' EXIT
trap 'exit 0' INT TERM

for i in 1 2 3 4 5; do
  eval "sk=\${VDI_SK_$i:?VDI_SK_$i is not set}"
  # only node 1 exposes the public API, on the platform port
  public=""
  [ "$i" = 1 ] && public="-public :$PORT"
  VDI_OPERATOR_SK="$sk" ./.altare/app -id "$i" -set altare.operator_set.json \
    -listen "127.0.0.1:908$i" $public -db "data/node$i.db" -tick 10m -ttl 40m &
  pids="$pids $!"
done

# if any node dies, stop everything so the platform restarts the app
while :; do
  for p in $pids; do kill -0 "$p" 2>/dev/null || exit 1; done
  sleep 5
done