#!/usr/bin/env bash
# Generates 5 operator keys and quorum/operator_set.json (local testing only).
set -euo pipefail
cd "$(dirname "$0")"

if [ -e quorum/operator_set.json ]; then
  echo "quorum/operator_set.json already exists, not overwriting keys" >&2
  exit 1
fi

# Автоопределение доступа к Docker: обычный сокет -> rootless/podman -> sudo
DOCKER=(docker)
if ! docker info >/dev/null 2>&1; then
  if [ -n "${XDG_RUNTIME_DIR:-}" ] && [ -S "$XDG_RUNTIME_DIR/docker.sock" ] && \
     DOCKER_HOST="unix://$XDG_RUNTIME_DIR/docker.sock" docker info >/dev/null 2>&1; then
    export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/docker.sock"
  elif sudo -n docker info >/dev/null 2>&1 || sudo docker info >/dev/null 2>&1; then
    DOCKER=(sudo docker)
  else
    echo "error: cannot connect to Docker daemon (check docker group, DOCKER_HOST, or sudo)" >&2
    exit 1
  fi
fi

"${DOCKER[@]}" build -t vdi-oracle:local ./oracle
mkdir -p quorum
chmod 700 quorum

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

ops_json="[]"
for i in 1 2 3 4 5; do
  env_file="quorum/node${i}.env"
  tmp_env=$(mktemp "quorum/.node${i}.env.XXXXXX")

  # secret goes to stdout, public key to stderr
  if ! (umask 077 && "${DOCKER[@]}" run --rm vdi-oracle:local genkey >"$tmp_env" 2>"$tmp"); then
    rm -f "$tmp_env"
    cat "$tmp" >&2
    exit 1
  fi

  if [ ! -s "$tmp_env" ]; then
    rm -f "$tmp_env"
    echo "error: empty key output for node $i" >&2
    exit 1
  fi

  chmod 600 "$tmp_env"
  mv "$tmp_env" "$env_file"

  x=$(sed -n 's/^PUBKEY_X=//p' "$tmp" | tr -d '\r')
  y=$(sed -n 's/^PUBKEY_Y=//p' "$tmp" | tr -d '\r')
  if [ -z "$x" ] || [ -z "$y" ]; then
    cat "$tmp" >&2
    echo "error: failed to parse PUBKEY_X/PUBKEY_Y for node $i" >&2
    exit 1
  fi

  if command -v jq >/dev/null 2>&1; then
    ops_json=$(jq --argjson id "$i" --arg x "$x" --arg y "$y" --arg url "http://node${i}:8081" \
      '. + [{id: $id, pk_x: $x, pk_y: $y, url: $url}]' <<<"$ops_json")
  else
    comma=""
    [ "$i" -gt 1 ] && comma=","
    ops_json="${ops_json%]}${comma}{\"id\":${i},\"pk_x\":\"${x}\",\"pk_y\":\"${y}\",\"url\":\"http://node${i}:8081\"}]"
  fi
done

tmp_set=$(mktemp "quorum/.operator_set.json.XXXXXX")
if command -v jq >/dev/null 2>&1; then
  jq -n --argjson operators "$ops_json" \
    '{id: 100, threshold: 3, operators: $operators}' >"$tmp_set"
else
  printf '{\n  "id": 100,\n  "threshold": 3,\n  "operators": %s\n}\n' "$ops_json" >"$tmp_set"
fi

chmod 644 "$tmp_set"
mv "$tmp_set" quorum/operator_set.json

# Если ключи создавались через sudo docker, возвращаем владение текущему пользователю
if [ "${DOCKER[0]}" = "sudo" ] && [ -n "${SUDO_USER:-}" ]; then
  chown -R "$SUDO_USER:$SUDO_USER" quorum
elif [ "${DOCKER[0]}" = "sudo" ]; then
  chown -R "$(id -u):$(id -g)" quorum
fi

echo "done: docker compose -f docker-compose.quorum.yml up -d"