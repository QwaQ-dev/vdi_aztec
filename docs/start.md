# Start here

[Read via PXE Capsules](project/capsules.md) · [One address for all feeds](project/multi-feed.md)

New to the project? Read [What is VDI?](project/overview.md), [why it exists](project/why.md) and [how it works](project/architecture.md).

VDI gives an Aztec application a signed answer to a question such as “How many USD is one BTC worth?” Three of five operators must sign the same V2 header. Explorer shows the result. Your contract checks the signatures and reads the value from the bytes they committed to.

| I want to… | Start with |
| --- | --- |
| Try the SDK without a server | [Run a frozen example](offline.md) |
| Inspect a price without a wallet | [Use Explorer](explorer.md) |
| Fetch BTC/USD and simulate a private call | [Node.js to Aztec](integration.md) |
| Run five operators on one machine | [Local setup](../README.md#run-a-local-quorum) |
| Upgrade an existing application | [V2 migration and testnet checks](migration.md) |

## One contract for 25 feeds

Use one consumer address for prices, market sessions and both drand chains. Select a feed with `forFeed(policy, "BTC/USD")`. The contract checks the expected ID and signed schema together, then advances only that feed’s cursor. [Read different types on one instance](project/multi-feed.md).

## Read one certificate

Use a running local stack. For a remote deployment, replace the origin only after checking that the overview returns V2 JSON. No wallet, provider token or signing key is needed to read Explorer.

```bash
export VDI=http://127.0.0.1:8080
curl -fsS "$VDI/api/v2/overview"
curl -fsS "$VDI/api/v2/feeds/BTC/USD"
curl -fsS "$VDI/api/v2/attestations/BTC/USD/latest"
```

Look for `feedId`, `roundId`, `observedAt` and `validUntil`. The response also carries the base64 header, certificate and CBOR artifacts. A feed definition without a certificate means there is nothing to consume yet.

## Which version do I need?

VDI 0.3.0 uses **Attestation V2**, the **0.3.0 TypeScript SDK** and the **Aztec 6.2.0** consumer. A feed can still have schema version 1. That number describes the shape of its value, not the protocol.

Explorer and the SDK are useful for inspection. Neither a green badge nor a preview replaces contract verification. Read the [security limits](SECURITY.md) before using testnet keys.
