# VDI contracts

> Experimental and unaudited.

| Package | What it is |
|---|---|
| `vdi_verifier` | Noir library: payload decoding, Schnorr/Grumpkin, 3-of-5 quorum verification (`verify_quorum_attestation`) |
| `vdi_consumer_quorum` | **Reference consumer**, used by the TypeScript SDK ([details](vdi_consumer_quorum/README.md)) |
| `vdi_consumer` | Legacy single-signer consumer (111-Field capsule, slot 1). Still compiles, no SDK support |

The signed object is a canonical 107-byte payload: see [`../spec/attestation-v1.md`](../spec/attestation-v1.md). Vectors: `../spec/vectors.json`, `../spec/quorum_vector.json`.

The quorum consumer serves BTC/USD and ETH/USD. Both consumers accept `round_id >= last`: a fresh round can be reused, an older one is rejected.

## Build and test

Use the versions in `../versions.md`.

```bash
cd contracts/vdi_verifier && nargo test
cd ../vdi_consumer_quorum && aztec compile && aztec test
cd ../../client/typescript && npm run codegen && npm test
```


## Reuse the verifier in another repository

`vdi_verifier` is a standalone Noir library. External contracts should use the pinned Nargo Git dependency `vdi_verifier = { git = "https://github.com/QwaQ-dev/vdi_aztec", tag = "v0.2.1", directory = "contracts/vdi_verifier" }`. The reference quorum consumer uses a local `path` dependency only because it lives in this monorepo. See [`vdi_verifier/README.md`](vdi_verifier/README.md).
