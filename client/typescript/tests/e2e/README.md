# End-to-end scenario

Runs the whole chain: oracle API -> SDK -> Noir consumer on a live Aztec network.

```bash
# terminal 1: local Aztec network (toolchain 6.0.0)
aztec start --local-network

# terminal 2: Go oracle with the REST API (at least two feeds, e.g. BTC/USD and ETH/USD)
#   (start it however you normally do; default expected at http://localhost:1234)

# terminal 3
cd client/typescript
npm run test:e2e
```

| Case | Expected |
| --- | --- |
| valid attestation | accepted |
| same round again | rejected (replay) |
| newer round, then the older one | newer accepted, older rejected |
| price byte flipped, signature kept | rejected |
| valid_until extended, signature kept | rejected |
| one signature bit flipped | rejected |
| attestation of another feed | rejected (wrong asset) |
| control: untouched attestation on the same consumer | accepted |
| consumer deployed with other decimals / operator set | rejected |
| consumer with max_age = 1 | rejected (too old) |
| round older than its TTL (needs `VDI_OLD_ROUND`) | rejected (expired) |

Each rejection prints the node's reason (`[e2e] ... -> rejected: ...`). Once you have seen the real
messages, pin them in `expectRejected` so a case cannot pass for the wrong reason.

The "newer round" case waits for the oracle to publish a new round
(`VDI_NEW_ROUND_TIMEOUT_S`, default 120).

## Price-usage scenario

`price-usage.e2e.test.ts` checks that a verified attestation becomes readable on-chain state:
`get_price`, `get_price_observed_at`, `get_fresh_price` and `get_quote`. It needs the contract with those
getters, so recompile and regenerate the bindings first:

```bash
(cd ../../contracts/vdi_consumer && aztec compile)
npm run codegen
npm run test:e2e
```

## Scope

This scenario covers the single-signature path. The 3-of-5 quorum works off-chain but is not covered here; see `QUORUM.md`.
