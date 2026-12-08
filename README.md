# VDI for Aztec

**Verifiable external data for private Aztec contracts.**
A Go oracle signs price attestations. A Noir library verifies them inside the contract. Nothing is trusted except the operator's key and the contract's own checks.

![status](https://img.shields.io/badge/status-early%20development-orange)
![aztec](https://img.shields.io/badge/Aztec-6.0.0-6D28D9)
![license](https://img.shields.io/badge/license-MIT-blue)

> **Not audited. Not for production.** This is a proof of concept built in the open. Interfaces and the attestation format will change.

---

## Why

Aztec contracts can run private and public logic, but they cannot call an API. A DeFi app that needs the ETH/USD price, an FX rate or the result of a Web2 request has to get that data from somewhere, and the contract must be able to check that it is real.

L1 to L2 messaging delivers messages between Ethereum and Aztec, but it does not prove where the data came from. VDI targets that gap: it proves **origin and integrity**, not just delivery.

The pattern is not new. Signed "open-oracle" data pulled into a transaction is how Pyth and RedStone work, and an Aztec-specific sketch exists in
[Using capsules for private storage-less open-oracles](https://forum.aztec.network/t/using-capsules-for-private-storage-less-open-oracles/5369) (2024).
This project is an open implementation of that idea on the current Aztec toolchain, including the off-chain side.

## How it works

```mermaid
flowchart LR
    A["Binance / Coinbase / Kraken"] --> B["Go Oracle<br/>collect, validate, median, sign"]
    B --> C["Signed attestation<br/>(REST API)"]
    C --> D["TypeScript client<br/>(untrusted)"]
    D --> E["Capsule<br/>(PXE storage)"]
    E --> F["Noir verification<br/>(constrained)"]
    F --> G["Aztec contract<br/>uses the price"]
```

1. The **Go oracle** fetches ETH/USD from several exchanges, checks the spread, takes the median and signs a canonically encoded attestation.
2. A **TypeScript client** fetches the attestation and places it in a capsule of the consuming contract.
3. The contract reads it with `capsules::load` and **verifies everything in Noir**: signature, trusted operator key, asset, decimals, freshness.

The client is not trusted. Capsule operations are unconstrained, so every check that matters happens inside the contract.

## Attestation format (draft)

```json
{
  "version": 1,
  "asset": "ETH-USD",
  "value": "320000000000",
  "decimals": 8,
  "observed_at": 1796640000,
  "issued_at": 1796640003,
  "valid_until": 1796640060,
  "round_id": 10042,
  "source_count": 3,
  "operator_set_id": 1,
  "signature": "0x..."
}
```

This is an example, not a specification. The signature is computed over a **canonical binary encoding**, never over a JSON string, so that Go, TypeScript and Noir agree byte for byte. The encoding and shared test vectors will live in [`spec/`](spec/).

## Security goals

The contract must reject:

| Attack | Expected result |
|---|---|
| Forged price | rejected |
| Modified signature | rejected |
| Expired attestation | rejected |
| Replayed old round | rejected |
| Wrong asset, decimals or network | rejected |
| Key that is not a trusted operator | rejected |

A signature proves where data came from, not that the price is true. Honest sources, independent operators and transparent aggregation rules are still required. See [Limitations](#limitations).

## Status and roadmap

First milestone: **Go oracle → signed attestation → client → capsule → Noir verification → Aztec contract**, running on a local network.

- [x] Toolchain installed, local network running
- [ ] Attestation spec v0.1 and test vectors
- [ ] Go oracle: adapters, median, validation
- [ ] Signing in Go
- [ ] Noir contract: field checks (asset, decimals, value, expiry)
- [ ] Signature verification in Noir, cross-checked against Go test vectors
- [ ] Trusted operator key and domain separation
- [ ] Freshness checks and REST API
- [ ] End-to-end run on a local network
- [ ] Negative tests for the attacks above

Later, only if there is demand: multiple operators (2-of-3 quorum), L1 to L2 delivery for public contracts, zkTLS for Web2 data.

## Getting started

Prerequisites: Linux or macOS, Node.js 24.15+, Docker, and the Aztec toolchain **6.0.0**.

```bash
# install the toolchain
VERSION=6.0.0 bash -i <(curl -sL https://install.aztec.network)

# start a local network (keep this terminal open)
aztec start --local-network
```

Build and run instructions for the oracle, the contract and the client will appear here as each part lands.

## Repository layout (planned)

```
spec/        attestation format and test vectors
oracle/      Go service (adapters, aggregation, signing, API)
contracts/   Noir contracts and the verification library
client/      TypeScript client and end-to-end script
```

## Limitations

- One operator and one asset (ETH/USD) at the start. A single trusted signer is a single point of trust.
- Capsules live in the user's PXE, so they serve private execution. Public contracts need another delivery path (for example L1→L2), which is not built yet.
- Signature scheme and its proving cost in Noir are not yet measured.
- Not audited.

## Dev log

**Day 1.** Installed Linux, set up an Aztec local network, and read the [Contract Tutorials](ttps://docs.aztec.network/developers/docs/tutorials/contract_tutorials/)

## Feedback

I'm checking whether this is useful for Aztec apps. If you build on Aztec and need external data, tell me what data and how fresh:

- X: _[My X](https://x.com/q_qwaq)_

## License

MIT