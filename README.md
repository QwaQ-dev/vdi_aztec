# VDI for Aztec

**Verifiable external data for private Aztec contracts.**

A Go oracle signs price attestations. A Noir library verifies them inside the contract. The attestation reaches the contract through a PXE capsule and the verified price is used only in private execution. The client and capsule are untrusted: all security-critical checks happen in the circuit.

![Status](https://img.shields.io/badge/status-early%20development-orange)
![Aztec](https://img.shields.io/badge/Aztec-6.0.0-6D28D9)
![License](https://img.shields.io/badge/license-MIT-blue)

> **Not audited. Not for production.**
>
> VDI is an experimental proof of concept. Interfaces and protocol versions may evolve.

---

## Why

Aztec contracts support private and public execution, but they cannot directly call external APIs.

Applications that depend on external data - ETH/USD prices, exchange rates, or Web2 information - need a way to bring that data into a transaction while preserving verifiability.

L1-to-L2 messaging delivers messages between Ethereum and Aztec, but delivery alone does not establish the origin or integrity of the data.

VDI addresses this gap by providing cryptographically verifiable external data for private Aztec contracts.

The design follows the signed open-oracle pattern used by projects such as Pyth and RedStone, building on the Aztec-specific concept described in the 2024 forum post:

[Using capsules for private storage-less open-oracles](https://forum.aztec.network/t/using-capsules-for-private-storage-less-open-oracles/5369)

The goal is to implement this architecture using the current Aztec toolchain, including the off-chain oracle infrastructure.

## Architecture

```mermaid
flowchart LR
    A["External Sources"] --> B["Go Oracle"]
    B --> C["Aggregation and Validation"]
    C --> D["Attestation Signing"]
    D --> E["REST API"]
    E --> F["TypeScript Client"]
    F --> G["Capsule / PXE"]
    G --> H["Noir Verification"]
    H --> I["Aztec Contract"]
```

### Data flow

1. **Collection:** The Go oracle fetches ETH/USD prices from multiple external sources.
2. **Aggregation:** Sources are validated, outliers are filtered, and the median price is calculated.
3. **Attestation:** The oracle encodes the result using the canonical binary format and signs its digest.
4. **Delivery:** A TypeScript client retrieves the signed attestation, wraps it in a `Capsule` (contract address, slot, scope = the sender's account) and attaches it to the transaction with `.with({ capsules })`. The capsule lives for that transaction only.
5. **Verification:** `verify_and_consume_from_capsule` loads the capsule under the caller's scope and verifies the attestation with Noir against the operator key and configuration stored in the contract.
6. **Consumption:** The verified price is returned to the caller as a private value. Public state receives only `(feed_id, round_id, observed_at, valid_until)`, used for freshness and rollback protection. The price itself is never written to public storage.

The client and capsule are untrusted. A malicious client cannot modify the price, change the asset, or bypass signature verification without invalidating the attestation.

### Privacy model

| Data | Where it lives | Visible to |
|---|---|---|
| Payload and signature | Capsule / private inputs | The user and the proof only |
| Price used in private logic | Private execution | The caller (unless your contract publishes it) |
| `feed_id`, `round_id`, `observed_at`, `valid_until` | Public call | Everyone |
| Operator key, `feed_id`, `decimals`, `operator_set_id`, `max_age` | Public immutable config | Everyone (not secret) |

Capsules do not add privacy by themselves: privacy comes from private execution. They give a clean interface (no attestation threaded through the call stack) and storage-less delivery. If a consumer writes the price into public state, it becomes public. The fact that a consume happened is public.

## Attestation Protocol

VDI uses a versioned binary attestation format.

**Current protocol: Attestation v1 (draft).**

The protocol defines:

- Canonical binary encoding.
- Domain separation.
- Poseidon2 digest generation.
- Schnorr signatures over Grumpkin.
- Trusted operator key verification.
- Shared cross-language test vectors.

### Cryptographic scheme

| Component | Specification |
|---|---|
| Encoding | Canonical binary, fixed-width |
| Payload size | 107 bytes |
| Hash | Poseidon2 |
| Curve | Grumpkin |
| Signature | Schnorr |
| Signature library | noir-lang/schnorr v0.4.0 |
| Hash library | noir-lang/poseidon v0.4.0 |
| Field | BN254 |

The signing pipeline:

```text
Attestation Fields
       |
       v
Canonical Binary Encoding
       |
       v
107-byte Payload
       |
       v
31-byte Chunk Packing
       |
       v
Poseidon2 Digest
       |
       v
Schnorr / Grumpkin Signature
       |
       v
Signed Attestation
```

The signature is computed over the canonical binary payload digest, never over a JSON representation.

### Attestation fields

| Field | Type | Description |
|---|---|---|
| version | u8 | Protocol version |
| feed_id | Field | Unique feed identifier |
| value | u128 | Fixed-point price |
| decimals | u8 | Price precision |
| observed_at | u64 | Source observation time |
| issued_at | u64 | Attestation signing time |
| valid_until | u64 | Expiration timestamp |
| round_id | u64 | Monotonic round identifier |
| source_count | u8 | Number of accepted sources |
| spread_bps | u32 | Aggregation spread |
| operator_set_id | u32 | Trusted operator set identifier |

The complete normative specification, including byte offsets, encoding rules, signature construction and test vectors, is maintained in [`spec/`](spec/).

### Test vectors

Shared test vectors ensure identical results across Go and Noir implementations.

They contain:

- Original attestation fields.
- Canonical payload bytes.
- Poseidon2 digest.
- Schnorr signature.
- Test public key.

Generate vectors:

```bash
go run ./oracle/cmd/genvectors > spec/vectors.json
```

Verify Go implementation:

```bash
cd oracle
go test ./internal/attest
```

The Noir verification tests use the same generated vectors.

**Important:** Test private keys are strictly for development and must never be used in production.

| Threat | Protection |
|---|---|
| Forged price | Schnorr signature verification |
| Modified payload | Poseidon2 digest + signature |
| Untrusted operator | Trusted public key from contract state |
| Wrong asset | Expected feed ID check |
| Wrong precision | Decimals validation |
| Expired or stale attestation | `now < valid_until` and `now <= observed_at + max_age` |
| Rollback to an older round | `round_id >= last_round_id` per feed |
| Wrong operator set | Operator set ID validation |
| Missing or poisoned capsule | Everything loaded from the capsule is verified in the circuit; a missing capsule reverts |
| Capsule of another account | The capsule is read under the caller's scope (`msg_sender`) only |

**Rollback protection, not one-shot replay protection.** The same round may be consumed by many users (it is a shared price), and the same attestation can be resubmitted while it is fresh. Only a rollback to an older round is rejected. A consumer that needs a one-shot action (a liquidation, a payout) must track that in its own state.

Freshness is checked against block time, not the operator's wall clock.

A valid signature proves that an authorized operator signed the data. It does not prove that external sources are honest or that the aggregated price is economically correct.

Source diversity, aggregation rules and operator decentralization remain important security requirements.
## Current Status

An end-to-end private price oracle runs on a local Aztec network (Aztec 6.0.0).

- [x] Attestation v1 binary format, shared Go/Noir test vectors
- [x] Go signing (Poseidon2 + Schnorr/Grumpkin), accepted by Noir; modified messages rejected
- [x] Go oracle pipeline: collect → aggregate → sign, REST API (BTC/USD, ETH/USD)
- [x] Three independent sources (CoinGecko, CoinMarketCap, Bybit), median + outlier filter
- [x] Noir verifier with full field validation
- [x] TypeScript SDK (`@vdi-oracle/sdk`)
- [x] Aztec consumer contract: operator key and feed config in contract state (set at deploy, no rotation)
- [x] Capsule delivery (`verify_and_consume_from_capsule`); price kept out of public storage
- [x] Freshness and rollback protection in contract
- [x] End-to-end execution on a local network, including negative cases (tampered payload/signature, wrong feed/decimals/operator set, stale round, missing and poisoned capsule)
- [x] Gate-count measurements
- [ ] Testnet deployment
- [ ] Operator key rotation
- [x] Complete negative suite in Noir for the verifier library

## Measured cost

Gate counts of the private part of one consume transaction (local network, Aztec 6.0.0, `npm run profile`). Gate counts are not proving time.

| Step | Capsule path | Args path |
|---|---|---|
| `Main:verify_and_consume*` (oracle verification) | 17,072 | 18,110 |
| Account entrypoint | 15,777 | 15,777 |
| Protocol kernels (init, reset/tail, hiding) | 201,884 | 201,884 |
| **Total** | **234,733** | **235,771** |

The verification itself adds roughly 17k gates to a transaction whose fixed protocol cost is about 200k. In isolation the digest and signature check cost about 4,540 gates; the rest is contract overhead (config reads, capsule deserialization, enqueuing the public check). Proving time and fees are not measured yet.

## Roadmap

### Phase 1 - Cryptographic foundation

- [x] Define Attestation v1.
- [x] Implement canonical encoding in Go.
- [x] Implement Poseidon2 digest.
- [x] Implement Schnorr signing.
- [x] Cross-check Go signatures against Noir.
- [x] Complete Noir verifier.

### Phase 2 - Oracle infrastructure

- [x] Go oracle foundation.
- [x] Multiple independent price sources.
- [x] Aggregation and outlier filtering.
- [x] REST API for signed attestations.
- [x] Robust feed validation and freshness handling.

### Phase 3 - Aztec integration

- [x] TypeScript client.
- [x] Capsule creation and delivery.
- [x] Noir verification library integration.
- [x] Price consumer contract.
- [x] Local network end-to-end demo.
- [ ] Testnet deployment.

### Phase 4 - Security and decentralization

- [ ] Complete negative test suite.
- [x] Gate-count measurements.
- [ ] Proving time and fee measurements on testnet.
- [ ] Hardened signing implementation.
- [ ] Operator key rotation.
- [ ] Multiple independent operators.
- [ ] 3-of-5 signature quorum.

Future possibilities include L1-to-L2 delivery for public contracts and zkTLS-based data verification.

## Limitations

- **Single operator:** The initial architecture relies on one trusted signer.
- **Two feeds:** BTC/USD and ETH/USD are supported; adding a feed is a config entry.
- **USDT quotes:** Bybit prices are quoted in USDT, so a USDT depeg can skew that source.
- **Private execution:** Capsules are attached to a transaction and consumed in the user's PXE. They are not a general-purpose public data delivery mechanism.
- **Shared price, not one-shot:** The same round can be consumed repeatedly while it is fresh. One-shot actions need their own state in the consumer.
- **Single operator key per deployment:** The key is fixed at deploy time; there is no rotation yet.
- **Args path:** `verify_and_consume` (attestation as arguments) is kept for the transition period and may be removed.
- **External source trust:** Signatures authenticate the operator, not the underlying market data.
- **Signature implementation:** The current Go reference signer is not constant-time and is not production-ready.
- **No audit:** The protocol and implementation have not undergone an independent security audit.

### Run the oracle

Create `oracle/.env` (never commit it) with `COINGECKO_API`, `COINMARKETCAP_API` and `VDI_OPERATOR_SK`. Optional: `VDI_TICK` (default 5m), `VDI_DB`, `VDI_ADDR` (default `:1234`).

```bash
cd oracle
go run ./cmd/reporter     # collect → aggregate → sign → store every VDI_TICK (-once for a single pass)
go run ./cmd/api          # REST API: /health, /v1/feeds, /v1/attestations/{feed}/latest
```

### Compile and test the contract

```bash
cd contracts/vdi_consumer
aztec compile
aztec test
```

### SDK, tests, demo

```bash
cd client/typescript
npm install
npm run codegen           # regenerate contract bindings after recompiling
npm test
npm run test:e2e          # needs the local network and the oracle API
npm run profile           # gate counts, capsule path vs args path
```

The e2e tests default to a development operator key; override it with `VDI_PUBKEY_X` / `VDI_PUBKEY_Y`. On a local network the block timestamp can differ from wall-clock time, so the `max_age` e2e case may not trigger there; freshness boundaries are covered by the Noir tests.

### Use it from a client

```ts
import { VDIClient, checkAttestation, createCapsuleConsumeInteraction } from "@vdi-oracle/sdk";
import { buildAttestationCapsule } from "@vdi-oracle/sdk/capsule";

const att = await client.getLatest("BTC/USD");
checkAttestation(att, { maxAgeSeconds: 600 });

const capsule = buildAttestationCapsule(consumer.address, account.address, att);
const interaction = createCapsuleConsumeInteraction(consumer, capsule);

const { result } = await interaction.simulate({ from: account.address }); // verified price, private
await interaction.send({ from: account.address });
```

Fetch a fresh attestation before each transaction: the oracle publishes every `VDI_TICK`, and a stale attestation is rejected by the contract.

### Use it from your own contract

A consumer stores the operator public key, `feed_id`, `decimals`, `operator_set_id` and `max_age` as public immutables, loads the capsule, calls `vdi_verifier::verify_attestation`, and enqueues a public check for freshness and rollback protection. `contracts/vdi_consumer` is the reference implementation.

### Trusted operator key

A deployment is only as trustworthy as the key it was deployed with. Verify it against the contract's configuration:

| Network | `operator_set_id` | Public key (x, y) |
|---|---|---|
| Testnet | TBD | TBD |

## Repository Structure

```text
vdi_aztec/
├── spec/          # Attestation protocol and shared test vectors
├── oracle/        # Go oracle, aggregation and signing
├── contracts/     # Noir verification library and Aztec contracts
└── client/        # TypeScript client and capsule integration
```

## Feedback

I'm exploring whether verifiable external data infrastructure is useful for Aztec applications.

If you're building on Aztec and need external data in private contracts, I'd be interested in hearing about your use case.

- X: [@q_qwaq](https://x.com/q_qwaq)

## License

MIT
