# Updating the feed registry

Explorer, the SDK and the contract answer different questions. Explorer lists what operators publish. The SDK lists what its build understands. The deployed contract accepts only the feed policies compiled into its code. A new Explorer listing cannot update a deployed contract.

## Which feeds are compiled in?

| Profile | Feed IDs | Result |
| --- | --- | --- |
| Crypto prices | ADA/USD, AVAX/USD, AZTEC/USD, BNB/USD, BTC/USD, DOGE/USD, DOT/USD, ETH/USD, LINK/USD, SOL/USD, XRP/USD, ZEC/USD | Unsigned mantissa, scale 8 |
| FX prices | AUD/USD, CAD/USD, CHF/USD, CNY/USD, EUR/USD, GBP/USD, JPY/USD, NZD/USD | USD per unit of the base currency, scale 8 |
| Market sessions | LSE/MARKET_STATUS, NASDAQ/MARKET_STATUS, NYSE/MARKET_STATUS | Session enum |
| Beacons | DRAND/MAINNET, DRAND/QUICKNET | Beacon round and 32 randomness bytes |

There are 25 IDs and four decoder kinds. Crypto and FX share the numeric decoder. Mainnet and Quicknet have different chain checks. See [schema formats](../../oracle/FEEDS.md).

## When do I need a new address?

| Change | Action |
| --- | --- |
| Read another registered feed | Call `forFeed(policy, name)` on the same deployment |
| Refresh a certificate or change the delivery URL | Fetch again; keep the trusted network and operator policy |
| Add a feed, change its scale, schema or aggregation ID | Regenerate both registries, rebuild and deploy the updated consumer |
| Introduce a new value format | Also update the Go encoder, generator, SDK and Noir decoders and tests |
| Change the trusted network, operator set, TTL or maximum observation age | Deploy a new instance with the new constructor parameters |

## Regenerate from the operator definitions

1. Update the [numeric feed definitions](../../oracle/feeds.yaml) or [typed registry](../../oracle/internal/typedfeeds/registry.go). Confirm units, quote direction and source policy.
2. From the repository root, run the commands below. The [generator](../../oracle/cmd/gen-consumer-feeds/main.go) uses local schema encoders. It does not download prices or require signing keys.
3. Review [feeds.nr](../../contracts/aztec/vdi_consumer/vdi_consumer_contract/src/feeds.nr) and [feeds.ts](../../client/aztec-sdk/src/feeds.ts) together. Confirm the IDs, schema hashes, decoder kinds, scales and aggregation IDs. Update feed-count assertions and the catalog above when adding or removing IDs.

```bash
(cd oracle && go run ./cmd/gen-consumer-feeds && go test ./cmd/gen-consumer-feeds)
(cd client/aztec-sdk && npm ci && npm run typecheck && npm test && npm run build)
(cd contracts/aztec/vdi_consumer && aztec compile && aztec test)
aztec codegen contracts/aztec/vdi_consumer/target/vdi_consumer_contract-VdiConsumer.json -o contracts/aztec/vdi_consumer/target/bindings
```

The consistency test fails if either generated file differs from the operator definitions. It does not check an already deployed address. Run [integration tests](../testing.md) against the intended operator configuration before switching clients.

## Move applications safely

Keep a release record containing the Aztec network, address, artifact revision, SDK revision, network descriptor, set ID, public keys, commitment and time bounds. Never include private signing keys. A new instance starts with empty cursors. If rollback across deployments matters, enforce a minimum accepted round for each feed in the application. Preserve claim records separately.

Registry slot numbers are internal and can change when the sorted list changes. Use the full feed ID when querying the contract, never the array index.
