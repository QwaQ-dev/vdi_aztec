#!/bin/sh
# One-host test deployment. Run from a persistent checkout.
set -eu
cd "$(dirname "$0")"
umask 077
dir=data/altare-15m-set200
web=../website/frontend/dist
port=${PORT:-8080}
[ -x .altare/app ] && [ -x .altare/explorer ] || { echo 'Build both Go binaries first' >&2; exit 1; }
mkdir -p data
exec 9>data/altare.lock
flock -n 9 || { echo 'Altare already running' >&2; exit 1; }
[ ! -f .env ] || chmod 600 .env
./.altare/app -altare-init
setfile=$dir/operator_set.json
pids=""
cleanup() {
  trap - EXIT INT TERM
  for p in $pids; do kill -TERM "$p" 2>/dev/null || :; done
  for p in $pids; do wait "$p" 2>/dev/null || :; done
}
trap cleanup EXIT
trap 'exit 0' INT TERM
for i in 1 2 3 4 5; do
  VDI_ALIGNED_FX=1 TWELVE_DATA_KEY_SLOT="$i" TWELVE_DATA_USAGE_FILE="$dir/usage$i.json" TWELVE_DATA_REFRESH=15m \
    ./.altare/app -local-reference-signer -id "$i" -set "$setfile" \
    -listen "127.0.0.1:908$i" -db "$dir/node$i.db" -tick 15m -ttl 40m -peer-timeout 25s &
  pids="$pids $!"
done
unset VDI_SK_1 VDI_SK_2 VDI_SK_3 VDI_SK_4 VDI_SK_5 VDI_OPERATOR_SK
# A clean Go-only checkout has no dist. Keep the API usable on hosts
# without Node, and never pass the signing environment to npm scripts.
if [ ! -f "$web/index.html" ] && command -v npm >/dev/null 2>&1 && [ -f ../website/frontend/package-lock.json ]; then
  (cd ../website/frontend && env -i HOME="$HOME" PATH="$PATH" sh -ec '
    if [ ! -x node_modules/.bin/vite ]; then npm ci --no-audit --no-fund; fi
    VITE_API_URL=/ npm run build
  ') || echo 'Frontend build failed; continuing with API' >&2
fi
set -- -operator-set "$setfile" -listen "${VDI_BIND:-}:$port" -db "$dir/explorer.db" -tick 15m
if [ -f "$web/index.html" ]; then
  set -- "$@" -static "$web"
else
  echo 'No frontend dist: API only. Build website/frontend for the UI.' >&2
fi
[ "${VDI_TRUST_PROXY:-0}" != 1 ] || set -- "$@" -trust-proxy
./.altare/explorer "$@" &
pids="$pids $!"
echo "VDI 3/5, UTC :00/:15/:30/:45, Explorer :$port, registry $setfile"
while :; do
  for p in $pids; do kill -0 "$p" 2>/dev/null || exit 1; done
  sleep 2
done
