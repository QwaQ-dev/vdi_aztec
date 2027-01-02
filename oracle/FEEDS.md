# Feed registry and schemas

[feeds.yaml](feeds.yaml) defines numeric feeds. The [default registry](internal/typedfeeds/registry.go)
adds market status and drand. Query `GET /v2/feeds` for the deployed
registry; a definition is not proof that a fresh certificate exists.

| Schema v1 | Feed IDs | Signed CBOR | Aggregation |
| --- | --- | --- | --- |
| uint | Crypto and FX pairs from YAML | Map with unsigned scale and unsigned 64-bit value | 1, median with deviation filtering |
| market_status | NYSE, NASDAQ, LSE followed by /MARKET_STATUS | One text enum | 0 |
| drand_beacon | DRAND/MAINNET, DRAND/QUICKNET | Map with round, randomness, chain_hash, signature, previous_signature and verified | 0 |

For numeric pairs, divide the mantissa by 10 raised to scale. EUR/USD
means USD per EUR; JPY/USD means USD per JPY. Preserve the quote currency.
Use integer arithmetic rather than a JavaScript number for the mantissa.

Market values are `pre_market`, `open`, `post_market`, `closed`, `halted`
or `unknown`. A missing FX response is not a signed unknown or closed
status. For drand, peers independently select the scheduled beacon at the UTC slot boundary minus five seconds. Observed time is the beacon publication time, not HTTP retrieval time. The [Go client](internal/typedfeeds/drand.go)
verifies BLS; the [consumer](../contracts/aztec/vdi_consumer/README.md) checks
the signed metadata and randomness, not BLS itself.

## Add a numeric pair

1. Start from a similar entry in [feeds.yaml](feeds.yaml). Choose a unique
   ID, group, decimal scale and exact provider symbols. Check pair direction.
2. Set min_sources, max_age and max_deviation_pct for observation policy.
   Peer agreement on a proposed value is a separate check. Review the
   [registry](internal/typedfeeds/registry.go) for tolerance defaults.
3. Confirm the [adapters](PROVIDERS.md) can deliver enough independent,
   timely observations. Keep credentials outside YAML.
4. From this directory run `go test ./internal/config ./internal/aggregator ./internal/typedfeeds`.
   Apply matching definitions to all operators. Check the feed definition
   and a new certificate through [the API](../docs/api/v2.md).

5. For Aztec support, [regenerate and test the Noir and SDK registries](../docs/project/registry.md) and deploy the updated consumer. The current instance cannot acquire a new ID by polling Explorer.

## Add a new schema

Define semantics in [v2.go](internal/typedfeeds/v2.go), register the handler
and implement peer validation. Test deterministic CBOR and rejection cases.
Extend the SDK decoder and Noir consumer together; a new schema does not
automatically become supported by deployed consumers. Pin the new schema
hash and review value and manifest sizes before deployment.

## When to call a feed live

Catalog categories and planned examples are not an operator registry.
A [proposal](../docs/feed-proposals.md) is a request for review, not a
commitment to ship. Before marking a feed live, document its identity,
units, schema and source independence; check data licensing and redistribution
terms; test normalization, stale data and source failures; and confirm that
fresh certificates can be fetched, verified and monitored. A planned stock,
ETF, commodity or real-world feed should not be advertised as available
solely because an adapter can fetch its data.
