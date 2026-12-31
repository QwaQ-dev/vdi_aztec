# VDI (Verifiable Data Infrastructure)

VDI lets an Aztec contract use prices, market status and drand randomness
in a private call. Each operator collects its own observations. The contract
requires three of the five operators to sign the same V2 header. It checks
the signatures and decodes the signed value. Anyone can reuse the current
round while it is fresh. Older rounds cannot replace a newer one.

Read the [security notes](docs/SECURITY.md)
before deploying a contract or configuring keys.

## VDI 0.3.0 · Attestation V2

[What is VDI?](docs/project/overview.md) · [Architecture](docs/project/architecture.md) · [Use cases](docs/project/applications.md) · [Start here](docs/start.md) · [Use Explorer](docs/explorer.md) · [Run the BTC/USD example](docs/integration.md) · [Migrate and check testnet](docs/migration.md) · [Build the website](website/README.md)

## Run a local quorum

From the repository root, use Docker with Compose v2 and Bash. Copy the
environment template only on first setup. Fill in the [provider credentials](oracle/PROVIDERS.md)
before starting the nodes. Missing credentials can leave feeds without data.

```bash
cp -n oracle/.env.example oracle/.env
# Edit oracle/.env locally. Never commit it.
test -f quorum/operator_set.json || bash quorum-init.sh
docker compose -f docker-compose.quorum.yml up -d --build
curl -fsS http://127.0.0.1:18081/ready
curl -fsS http://127.0.0.1:8080/api/v2/overview
```

Open [Explorer](http://127.0.0.1:8080). New data appears after a proposer collects three signatures and Explorer polls it.
The [operator guide](oracle/typed-v2-runtime.md) covers ports, logs, signing
and shutdown. Local keys and the in-process signer are for testing only.

## Documentation

| Task | Guide |
| --- | --- |
| Data flow and verification | [Architecture](docs/feed-architecture.md), [Quorum](docs/QUORUM.md) |
| Go services | [Oracle](oracle/README.md), [Explorer backend](oracle/cmd/backend/README.md) |
| Add a feed or data source | [Feeds](oracle/FEEDS.md), [Providers](oracle/PROVIDERS.md), [Proposals](docs/feed-proposals.md) |
| Integrate an application | [TypeScript SDK](client/typescript/README.md), [Aztec contracts](contracts/README.md) |
| Protocol and API | [Wire specification](spec/attestation-v2.md), [Vectors](spec/v2-vectors.json), [HTTP API](docs/api/v2.md), [OpenAPI](spec/openapi-v2.yaml) |
| Submit a change | [Contributing](CONTRIBUTING.md), [Tests and local E2E](docs/testing.md) |
