#!/bin/sh
# Builds the node, the explorer backend and the frontend. Run after every git pull.
set -eu
cd "$(dirname "$0")"
mkdir -p .altare
CGO_ENABLED=0 go build -o .altare/app ./cmd/vdi-node
CGO_ENABLED=0 go build -o .altare/explorer ./cmd/backend
cd ../website/frontend
npm ci
npm run build
