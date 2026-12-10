# VDI for Aztec

**Verifiable external data for private Aztec contracts.**

A Go oracle signs price attestations. A Noir library verifies them inside the contract. The client and capsule are untrusted: all security-critical checks happen on-chain.

![Status](https://img.shields.io/badge/status-early%20development-orange)
![Aztec](https://img.shields.io/badge/Aztec-6.0.0-6D28D9)
![License](https://img.shields.io/badge/license-MIT-blue)

> **Not audited. Not for production.**
>
> VDI is an experimental proof of concept. Interfaces and protocol versions may evolve.

---

## Why

Aztec contracts support private and public execution, but they cannot directly call external APIs.

Applications that depend on external data -  ETH/USD prices, exchange rates, or Web2 information -  need a way to bring that data into a transaction while preserving verifiability.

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
4. **Delivery:** A TypeScript client retrieves the signed attestation and places it into a contract capsule.
5. **Verification:** The Aztec contract loads the capsule and verifies the attestation using Noir.
6. **Consumption:** The contract uses the verified price in its application logic.

The client and capsule are untrusted. A malicious client cannot modify the price, change the asset, or bypass signature verification without invalidating the attestation.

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

## Security Model

VDI separates data delivery from data verification.

The contract must independently verify all security-critical properties.

| Threat | Protection |
|---|---|
| Forged price | Schnorr signature verification |
| Modified payload | Poseidon2 digest + signature |
| Untrusted operator | Trusted public key from contract state |
| Wrong asset | Expected feed ID check |
| Wrong precision | Decimals validation |
| Expired attestation | Timestamp validation |
| Replayed round | Monotonic round ID |
| Wrong operator set | Operator set ID validation |

A valid signature proves that an authorized operator signed the data. It does not prove that external sources are honest or that the aggregated price is economically correct.

Source diversity, aggregation rules and operator decentralization remain important security requirements.

## Current Status

The first milestone is an end-to-end private price oracle running on a local Aztec network.

- [x] Aztec 6.0.0 toolchain installed
- [x] Local network setup
- [x] Attestation v1 binary format
- [x] Shared Go/Noir test vectors
- [x] Go signing implementation
- [x] Poseidon2 digest generation
- [x] Schnorr/Grumpkin signature compatibility with Noir
- [x] Valid Go-generated signature accepted by Noir
- [x] Modified signed message rejected by Noir
- [x] Go oracle pipeline: collect → aggregate → sign (BTC/USD, ETH/USD)
- [x] Three independent sources (CoinGecko, CoinMarketCap, Bybit), median + outlier filter
- [x] Signed attestation JSON from the reporter, self-verified before output
- [x] Noir payload encoding and Poseidon2 digest match the Go vectors
- [ ] Complete Noir field validation
- [ ] Trusted operator key management in contract state
- [ ] Complete freshness and replay protection in contract
- [ ] TypeScript client
- [ ] Capsule integration
- [ ] Aztec consumer contract
- [ ] Full end-to-end execution
- [ ] Complete negative security test suite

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
- [ ] REST API for signed attestations.
- [ ] Robust feed validation and freshness handling.

### Phase 3 - Aztec integration

- [ ] TypeScript client.
- [ ] Capsule creation and delivery.
- [ ] Noir verification library integration.
- [ ] Price consumer contract.
- [ ] Local network end-to-end demo.

### Phase 4 - Security and decentralization

- [ ] Negative test suite.
- [ ] Gas / proving cost measurements.
- [ ] Hardened signing implementation.
- [ ] Multiple independent operators.
- [ ] 3-of-5 signature quorum.

Future possibilities include L1-to-L2 delivery for public contracts and zkTLS-based data verification.

## Limitations

- **Single operator:** The initial architecture relies on one trusted signer.
- **Two feeds:** BTC/USD and ETH/USD are supported; adding a feed is a config entry.
- **USDT quotes:** Bybit prices are quoted in USDT, so a USDT depeg can skew that source.
- **Private execution:** Capsules are stored in the user's PXE. They are not a general-purpose public data delivery mechanism.
- **External source trust:** Signatures authenticate the operator, not the underlying market data.
- **Signature implementation:** The current Go reference signer is not constant-time and is not production-ready.
- **No audit:** The protocol and implementation have not undergone an independent security audit.

## Getting Started

### Prerequisites

- Linux or macOS
- Node.js 24.15+
- Docker
- Aztec toolchain 6.0.0
- Go 1.27.5

### Install Aztec

```bash
VERSION=6.0.0 bash -i <(curl -sL https://install.aztec.network)
```

### Start local network

```bash
aztec start --local-network
```

Keep the local network running while developing and testing contracts.

Build and execution instructions for the oracle, contracts and client will be added as their integration is completed.

## Repository Structure

```text
vdi_aztec/
├── spec/          # Attestation protocol and shared test vectors
├── oracle/        # Go oracle, aggregation and signing
├── contracts/     # Noir verification library and Aztec contracts
└── client/        # TypeScript client and capsule integration
```

## Development Log

Development progress and technical decisions are documented through repository commits and project updates.

### 2026-12-10 - Aggregator and attestation
Linked the Go aggregator to the attestation encoder. The reporter now collects quotes from three
providers, aggregates them, and emits a signed attestation per feed (payload, Poseidon2 digest,
Schnorr signature). `round_id` is `issued_at`, kept strictly increasing per feed in-process.
Next: signature verification in the Noir contract, then the REST API and TS client.

## Feedback

I'm exploring whether verifiable external data infrastructure is useful for Aztec applications.

If you're building on Aztec and need external data in private contracts, I'd be interested in hearing about your use case.

- X: [@q_qwaq](https://x.com/q_qwaq)

## License

MIT
