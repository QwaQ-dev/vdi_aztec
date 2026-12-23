# Quorum end-to-end test

Run from `client/typescript`:

```bash
npm install
npm run codegen # requires the pinned Aztec 6.0.0 CLI
npm run test:e2e
```

Defaults: Aztec testnet (`https://aztec-testnet.drpc.org`), public VDI API (`https://vdi-aztec.go.altare.global/`), sponsored fees, and the operator set imported from `oracle/altare.operator_set.json`.

| Environment variable | Default |
|---|---|
| `AZTEC_NODE_URL` | `https://aztec-testnet.drpc.org` |
| `VDI_API_URL` | `https://vdi-aztec.go.altare.global/` |
| `VDI_MAX_AGE` | `900` seconds |
| `VDI_OPERATOR_SET_COMMITMENT` | commitment of the Altare operator set |

The test imports the operator-set JSON from the repository. To test another set, change that import and provide its matching commitment. The test deploys one consumer for BTC/USD and ETH/USD, consumes one fresh BTC round twice, and then consumes ETH.

The repository pins Aztec 6.0.0, while the current Aztec Testnet documentation lists 6.1.0. This version mismatch has not been validated here. Align the Noir pin, JS lockfile and network version, then rerun the test before claiming testnet compatibility. This is a testnet integration check, not a local-network fallback and not a production deployment procedure.


## Custom Consumer / Noir verifier

The E2E test exercises the reference `vdi_consumer_quorum`. Your own Aztec contract can use the same SDK transport while importing `vdi_verifier` from Git in its `Nargo.toml`: `vdi_verifier = { git = "https://github.com/QwaQ-dev/vdi_aztec", tag = "v0.2.1", directory = "contracts/vdi_verifier" }`. The custom contract must implement its own Capsule layout, expected feed/operator-set configuration, freshness and replay policy. See `contracts/vdi_verifier/README.md` and the website Noir API Reference.
